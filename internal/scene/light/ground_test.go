package light

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// A theme's shadows are its own: their strength by day and by night, and how
// far and how flat a contact shadow lies.
func TestAThemesShadowsAreItsOwn(t *testing.T) {
	fall := *officeLight().Falloff
	fall.NoonShadow, fall.NightShadowLoss = 0.7, 0.2
	fall.ContactReach, fall.ContactFlatten, fall.ContactHalfHMin, fall.ContactHalfHMax = 3, 1, 1, 9
	lit := &world.Light{Kind: "falloff", Falloff: &fall}
	if got := ShadowStrength(lit, 0); got != 0.7 {
		t.Errorf("at noon %v", got)
	}
	if got, want := ShadowStrength(lit, 1), float32(0.7)-float32(0.2); got != want {
		t.Errorf("at night %v, want %v", got, want)
	}
	// 4 wide and 3 past each side is a pool 10 wide, half as deep either side.
	if c := contactUnder(&fall, under(10, 4, 30)); c.halfW2 != 10 || c.halfH != 5 {
		t.Errorf("contact %+v", c)
	}
	fall.ContactHalfHMax = 2
	if c := contactUnder(&fall, under(10, 4, 30)); c.halfH != 2 {
		t.Errorf("contact %+v past its most", c)
	}
	if grid := ContactShadows(lit, []layout.Bounds{under(10, 4, 30)}); grid.W() != 17 {
		t.Errorf("a pool reaching 3 past a solid ending at 14 is %d wide", grid.W())
	}
}

// under is the one-row ground strip of a solid w wide from x on row base, as
// the fixture roster gives it.
func under(x, w, base int) layout.Bounds { return layout.Bounds{X: x, Y: base, W: w, H: 1} }

func TestAContactShadowIsCentredUnderItsSolidAndFlatterThanWide(t *testing.T) {
	for _, c := range [][2]int{{10, 8}, {10, 7}} {
		x, w := c[0], c[1]
		ct := contactUnder(officeLight().Falloff, under(x, w, 30))
		mid := float32(x) + float32(w)/2
		if got, ok := ct.falloff(mid, 30); !ok || got != 1 {
			t.Errorf("w %d: under the middle %v %v, want full", w, got, ok)
		}
		reach := officeLight().Falloff.ContactReach
		off := float32(w)/2 + float32(reach) - 0.25
		west, okW := ct.falloff(mid-off, 30)
		east, okE := ct.falloff(mid+off, 30)
		if !okW || !okE || west != east {
			t.Errorf("w %d: west %v/%v east %v/%v: not as wide each way, or short of the sides", w, west, okW, east, okE)
		}
		r := ct.reach()
		if r.x1-(x+w) != x-r.x0 {
			t.Errorf("w %d: bounds %d..%d lean", w, r.x0, r.x1)
		}
		if ct.halfH*2 >= w+2*reach {
			t.Errorf("w %d: it does not lie flat", w)
		}
	}
}

// Where two shadows overlap, the cell takes the deeper, never their sum, and
// every cell a shadow reaches is lit, at its own coordinates.
func TestOverlappingShadowsKeepTheDeeperAtEachCell(t *testing.T) {
	a, b := under(2, 6, 5), under(4, 6, 5)
	ca, cb := contactUnder(officeLight().Falloff, a), contactUnder(officeLight().Falloff, b)
	grid := ContactShadows(officeLight(), []layout.Bounds{a, b})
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
	lit := officeLight()
	if !(ShadowStrength(lit, 1) < ShadowStrength(lit, 0)) {
		t.Error("night did not soften the shadow")
	}
	if ShadowStrength(lit, 1) <= 0 {
		t.Error("a lamp still casts one")
	}
}

func TestEveryFixtureContactCastsAShadowUnderItsSouthEdge(t *testing.T) {
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 80), nil, 0)
	if !ok {
		t.Fatal("must lay out")
	}
	var contacts []layout.Bounds
	for _, f := range s.Fixtures() {
		if f.HasContact {
			contacts = append(contacts, f.Contact)
		}
	}
	grid := ContactShadows(officeLight(), contacts)
	for _, c := range contacts {
		cx := c.X + c.W/2
		if d, _ := grid.Get(cx, c.Y); d <= 0 {
			t.Errorf("no shadow under %+v", c)
		}
	}
}
