package light

import (
	"testing"

	"tuios-office/internal/scene/layout"
)

// under is the one-row ground strip of a solid w wide from x on row base, as
// the fixture roster gives it.
func under(x, w, base int) layout.Bounds { return layout.Bounds{X: x, Y: base, W: w, H: 1} }

func TestAContactShadowIsCentredUnderItsSolidAndFlatterThanWide(t *testing.T) {
	for _, c := range [][2]int{{10, 8}, {10, 7}} {
		x, w := c[0], c[1]
		ct := contactUnder(under(x, w, 30))
		mid := float32(x) + float32(w)/2
		if got, ok := ct.falloff(mid, 30); !ok || got != 1 {
			t.Errorf("w %d: under the middle %v %v, want full", w, got, ok)
		}
		off := float32(w)/2 + contactReach - 0.25
		west, okW := ct.falloff(mid-off, 30)
		east, okE := ct.falloff(mid+off, 30)
		if !okW || !okE || west != east {
			t.Errorf("w %d: west %v/%v east %v/%v: not as wide each way, or short of the sides", w, west, okW, east, okE)
		}
		r := ct.reach()
		if r.x1-(x+w) != x-r.x0 {
			t.Errorf("w %d: bounds %d..%d lean", w, r.x0, r.x1)
		}
		if ct.halfH*2 >= w+2*contactReach {
			t.Errorf("w %d: it does not lie flat", w)
		}
	}
}

// Where two shadows overlap, the cell takes the deeper, never their sum, and
// every cell a shadow reaches is lit, at its own coordinates.
func TestOverlappingShadowsKeepTheDeeperAtEachCell(t *testing.T) {
	a, b := under(2, 6, 5), under(4, 6, 5)
	ca, cb := contactUnder(a), contactUnder(b)
	grid := ContactShadows([]layout.Bounds{a, b})
	deeper := func(x, y int) float32 {
		var d float32
		for _, c := range []contact{ca, cb} {
			if f, ok := c.falloff(float32(x)+0.5, float32(y)+0.5); ok {
				d = max(d, f)
			}
		}
		return d
	}
	reached, listed := 0, 0
	for y := range 40 {
		for x := range 40 {
			got, _ := grid.Get(x, y)
			if want := deeper(x, y); got != want {
				t.Fatalf("(%d,%d) depth %v, want %v", x, y, got, want)
			}
			if deeper(x, y) > 0 {
				reached++
			}
			if got > 0 {
				listed++
			}
		}
	}
	if reached == 0 || listed != reached {
		t.Errorf("%d cells reached, %d listed", reached, listed)
	}
}

func TestNightSoftensAShadow(t *testing.T) {
	if !(ShadowStrength(1) < ShadowStrength(0)) {
		t.Error("night did not soften the shadow")
	}
	if ShadowStrength(1) <= 0 {
		t.Error("a lamp still casts one")
	}
}

func TestTheShadowCacheRebuildsOnlyForNewContacts(t *testing.T) {
	a := []layout.Bounds{under(5, 10, 10)}
	b := []layout.Bounds{under(5, 10, 10), under(30, 6, 20)}
	same := func(x, y *[]float32) bool {
		if len(*x) != len(*y) {
			return false
		}
		for i := range *x {
			if (*x)[i] != (*y)[i] {
				return false
			}
		}
		return true
	}
	var cache ShadowCache
	for _, c := range [][]layout.Bounds{a, b} {
		got, want := cache.Shadows(c).Cells(), ContactShadows(c).Cells()
		if !same(&got, &want) {
			t.Errorf("cache differs from a fresh build for %d contacts", len(c))
		}
	}
	kept := cache.Shadows(b)
	if cache.Shadows(append([]layout.Bounds(nil), b...)) != kept {
		t.Error("the same contacts rebuilt")
	}
	if cache.Shadows(a) == kept {
		t.Error("new contacts kept the old shadows")
	}
	if g := cache.Shadows(nil); g.W() != 0 || g.H() != 0 {
		t.Errorf("no contacts, no shadow: %dx%d", g.W(), g.H())
	}
}

func TestEveryFixtureContactCastsAShadowUnderItsSouthEdge(t *testing.T) {
	s, ok := layout.Compute(layout.Full(192, 80), nil, 0)
	if !ok {
		t.Fatal("must lay out")
	}
	var contacts []layout.Bounds
	for _, f := range s.Fixtures() {
		if f.HasContact {
			contacts = append(contacts, f.Contact)
		}
	}
	grid := ContactShadows(contacts)
	for _, c := range contacts {
		cx := c.X + c.W/2
		if d, _ := grid.Get(cx, c.Y); d <= 0 {
			t.Errorf("no shadow under %+v", c)
		}
	}
}
