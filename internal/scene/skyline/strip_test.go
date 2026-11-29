package skyline

import (
	"image"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// testZone is the one zone the tests read: +5:45, neither UTC nor a whole hour
// (sky/helpers_test.go).
var testZone = time.FixedZone("test", 5*3600+45*60)

// dayZero is day 0 for every helper: a day no holiday touches.
var dayZero = time.Date(2026, 1, 2, 0, 0, 0, 0, testZone)

func atHour(h int) time.Time { return dayZero.Add(time.Duration(h) * time.Hour) }

func normal() *theme.Theme { return worldtest.Variant("normal") }

// tonesAt is the clear sky's tones at now under th and the office theme's view.
func tonesAt(th *theme.Theme, now time.Time) sky.Tones {
	parts := &worldtest.Office().Parts
	return sky.ResolveTones(sky.At(clock.Full.Timing(now), sky.Clear), th, &parts.View, &parts.Light)
}

// tip is where a building's light sits on its art: the first row that draws a
// pixel, and in it the drawn column nearest the middle, the first on a tie.
func tip(t *testing.T, b *art.Building) image.Point {
	t.Helper()
	f := b.Art.FrameAt(0)
	for y := range f.H() {
		best := -1
		for x := range f.W() {
			if px, _ := f.Get(x, y); px.Opaque && (best < 0 || abs(x-f.W()/2) < abs(best-f.W()/2)) {
				best = x
			}
		}
		if best >= 0 {
			return image.Pt(best, y)
		}
	}
	t.Fatalf("%s draws nothing", b.Name)
	return image.Point{}
}

func abs(v int) int { return max(v, -v) }

// skyline.rs:870 aviation_lights_sit_only_on_rooftops_and_blink, without the
// blink: at the rest beat a light holds.
func TestALightSitsOnATallestNearTowersTip(t *testing.T) {
	pack, th := bundled(t), normal()
	const runW, glassH = 400, 24
	tones := tonesAt(th, atHour(23))
	beacon := colorsOf(officeView().CitySky, Near, &tones, th).beacon
	strip := Draw(pack, runW, glassH, 0, &tones, th)
	tallest := 0
	for _, b := range pack.Buildings() {
		if _, h := b.Size(); b.StandsIn(art.NearPlane) {
			tallest = max(tallest, h)
		}
	}
	stands := Stands(pack, officeView(), runW, glassH, 0)
	lights := 0
	for gy := range glassH {
		for x := range runW {
			if c, ok := strip.At(x, gy); !ok || c != beacon {
				continue
			}
			lights++
			onATip := false
			for i := range stands {
				s := &stands[i]
				if s.Plane != Near || s.Building == nil {
					continue
				}
				if _, h := s.Building.Size(); h < tallest {
					continue
				}
				p := tip(t, s.Building)
				onATip = onATip || image.Pt(s.X+p.X, s.Top+p.Y) == image.Pt(x, gy)
			}
			if !onATip {
				t.Errorf("a light at (%d, %d) on no tallest near tower's tip", x, gy)
			}
		}
	}
	if lights == 0 {
		t.Error("no tower carries a light")
	}
}

// The city is drawn at the rest beat: one Full beat later it is the same
// (decision 2).
func TestTheCityIsTheSameAtEveryBeat(t *testing.T) {
	pack, th := bundled(t), normal()
	now := atHour(23)
	a, b := tonesAt(th, now), tonesAt(th, now.Add(clock.FullTick))
	if a != b {
		t.Fatalf("premise: the tones change in a beat: %+v, %+v", a, b)
	}
	one, two := Draw(pack, 140, 24, 0, &a, th), Draw(pack, 140, 24, 0, &b, th)
	for gy := range 24 {
		for x := range 140 {
			c1, ok1 := one.At(x, gy)
			c2, ok2 := two.At(x, gy)
			if c1 != c2 || ok1 != ok2 {
				t.Fatalf("(%d, %d): %v %v, then %v %v", x, gy, c1, ok1, c2, ok2)
			}
		}
	}
}

// skyline.rs:383 PlaneColours::of.
func TestAPlanesColorsAreTheHoursBuildingToneHazed(t *testing.T) {
	th := normal()
	tones := tonesAt(th, atHour(23))
	tone := th.Office.BuildingLight.Mix(th.Office.BuildingDark, tones.Darkness)
	if got, want := colorsOf(officeView().CitySky, Near, &tones, th).facade, tone.Mix(tones.GlassHorizon, 0); got != want {
		t.Errorf("near facade %v, want %v", got, want)
	}
	if got, want := colorsOf(officeView().CitySky, Far, &tones, th).facade, tone.Ramp(2).Mix(tones.GlassHorizon, 0.5); got != want {
		t.Errorf("far facade %v, want %v", got, want)
	}
}

func TestTheCacheLaysTheCityOutOncePerSize(t *testing.T) {
	pack, th := bundled(t), normal()
	noon, dusk := tonesAt(th, atHour(12)), tonesAt(th, atHour(18))
	in := Input{Pack: pack, RunW: 120, GlassH: 20, Tones: &noon, Theme: th, View: officeView()}
	var c Cache
	first := c.Strip(&in)
	if again := c.Strip(&in); again != first {
		t.Error("the same input drew a second strip")
	}
	same := noon
	in.Tones = &same
	if again := c.Strip(&in); again != first {
		t.Error("equal tones drew a second strip")
	}
	a := c.stands
	in.Tones = &dusk
	if again := c.Strip(&in); again == first {
		t.Error("dusk's tones kept noon's strip")
	}
	if b := c.stands; len(b) == 0 || &a[0] != &b[0] {
		t.Error("a new hour laid the city out anew")
	}
	if want := Draw(pack, 120, 20, 0, &dusk, th); !slices.Equal(c.Strip(&in).px, want.px) {
		t.Error("the cached strip is not the one Draw draws")
	}
	in.RunW = 140
	c.Strip(&in)
	b := c.stands
	if len(b) == 0 || &a[0] == &b[0] {
		t.Error("another run kept the old layout")
	}
	in.View = viewWhere(func(v *world.CitySky) { v.WestJitter = 64 })
	c.Strip(&in)
	if d := c.stands; len(d) == 0 || &b[0] == &d[0] {
		t.Error("another view kept the old layout")
	}
}

func TestAStripReadsNothingOffItsEdges(t *testing.T) {
	th := normal()
	tones := tonesAt(th, atHour(12))
	const w, h = 60, 20
	s := Draw(bundled(t), w, h, 0, &tones, th)
	drawn := 0
	for gy := range h {
		for x := range w {
			if _, ok := s.At(x, gy); ok {
				drawn++
			}
		}
		for _, x := range []int{-1, w} {
			if _, ok := s.At(x, gy); ok {
				t.Errorf("At(%d, %d) is ok, off the strip", x, gy)
			}
		}
	}
	for x := range w {
		for _, gy := range []int{-1, h} {
			if _, ok := s.At(x, gy); ok {
				t.Errorf("At(%d, %d) is ok, off the strip", x, gy)
			}
		}
	}
	if drawn == 0 {
		t.Error("the strip draws no city")
	}
	var none *Strip
	if _, ok := none.At(0, 0); ok {
		t.Error("a nil strip shows a city")
	}
}

// Draw is pack's city in the office theme's view across a run runW wide behind
// a glass glassH tall, seen from altitude, in the colors of tones under th
// (skyline.rs:452, at 1x). Tests of this package and of skyline_test draw by
// it; production draws by Cache.
func Draw(pack *art.Pack, runW, glassH int, altitude float32, tones *sky.Tones, th *theme.Theme) *Strip {
	view := officeView()
	l := lookOf(view.CitySky, tones, th)
	return draw(pack, Stands(pack, view, runW, glassH, altitude), runW, glassH, &l)
}
