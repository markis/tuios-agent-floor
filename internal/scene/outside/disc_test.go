package outside

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/sky"
)

// discWall is celestial.rs's test wall: columns 0..96, a band 40 tall.
func discWall() Wall {
	return Wall{Room: officeRoom(), Span: layout.Span{Start: 0, End: 96}, BandH: 40}
}

func clearSky(now time.Time) sky.Sky { return sky.At(clock.Full.Timing(now), sky.Clear) }

// visAt is the disc's visibility at now, 0 with no disc.
func visAt(now time.Time) float32 {
	s := clearSky(now)
	if d, ok := discOf(&s, officeView().TheSky(), discWall()); ok {
		return d.vis
	}
	return 0
}

// celestial.rs:516 a_discs_visibility_never_pops_minute_by_minute (Clear only).
func TestADiscsVisibilityNeverPopsMinuteByMinute(t *testing.T) {
	const maxStep = 0.25
	for day := range 30 {
		start := onDay(day, 0)
		prev := visAt(start)
		for m := 1; m < 24*60; m++ {
			next := visAt(start.Add(time.Duration(m) * time.Minute))
			if d := next - prev; d > maxStep || d < -maxStep {
				t.Fatalf("day %d %02d:%02d: %v -> %v", day, m/60, m%60, prev, next)
			}
			prev = next
		}
	}
}

// celestial.rs:547 a_suns_disc_fades_monotonically_toward_the_horizon.
func TestASunsDiscFadesMonotonicallyTowardTheHorizon(t *testing.T) {
	vis := func(h, m int) float32 {
		return visAt(atHour(h).Add(time.Duration(m) * time.Minute))
	}
	if v := vis(5, 0); v != 0 {
		t.Errorf("vis at 5:00 = %v", v)
	}
	if v := vis(20, 0); v != 0 {
		t.Errorf("vis at 20:00 = %v", v)
	}
	if v := vis(5, 10); v <= 0 || v >= 1 {
		t.Errorf("ten minutes after sunrise the disc is partly faded: %v", v)
	}
	morning, evening := make([]float32, 0, 181), make([]float32, 0, 181)
	for m := range 181 {
		morning = append(morning, vis(5, m))
		evening = append(evening, vis(17, m))
	}
	if !slices.IsSorted(morning) {
		t.Errorf("morning not non-decreasing: %v", morning)
	}
	slices.Reverse(evening)
	if !slices.IsSorted(evening) {
		t.Errorf("evening not non-increasing: %v", evening)
	}
}

// celestial.rs:570 a_moon_shows_only_when_up_and_fades_in_after_dusk.
func TestAMoonShowsOnlyWhenUpAndFadesInAfterDusk(t *testing.T) {
	skyAt := func(d, h int) sky.Sky { return clearSky(onDay(d, h)) }
	findDay := func(ok func(phase float32) bool) int {
		for d := 1; d <= 31; d++ {
			s := skyAt(d, 23)
			if ok(s.MoonPhase()) {
				return d
			}
		}
		t.Fatal("no such moon in days 1 to 31")
		return 0
	}
	newMoon := findDay(func(p float32) bool { return p < 0.05 })
	s := skyAt(newMoon, 23)
	if _, ok := discOf(&s, officeView().TheSky(), discWall()); ok {
		t.Error("a new moon is down at 23:00")
	}
	full := findDay(func(p float32) bool { return p > 0.95 })
	dusk := clearSky(onDay(full, 20).Add(20 * time.Minute))
	late := skyAt(full, 23)
	dd, ok1 := discOf(&dusk, officeView().TheSky(), discWall())
	ld, ok2 := discOf(&late, officeView().TheSky(), discWall())
	if !ok1 || !ok2 {
		t.Fatalf("a full moon is up at dusk (%v) and late (%v)", ok1, ok2)
	}
	if dd.vis >= ld.vis {
		t.Errorf("%v at dusk vs %v at 23:00", dd.vis, ld.vis)
	}
}

func TestADiscsPartsFollowItsPhase(t *testing.T) {
	v := officeView().CitySky
	d := disc{cx: 10, cy: 10, r: v.DiscRadius, vis: 1, litFrac: 1, litRight: true, glow: v.GlowRadius, glowAlpha: v.GlowAlpha}
	if p, _ := d.at(10, 10); p != partLit {
		t.Errorf("a full disc's center is %v", p)
	}
	if p, f := d.at(10+v.DiscRadius+1.5, 10); p != partHalo || f <= 0 || f >= 1 {
		t.Errorf("past the limb: %v %v", p, f)
	}
	if p, _ := d.at(10+v.DiscRadius+v.GlowRadius+1, 10); p != partNone {
		t.Errorf("beyond the glow is %v", p)
	}
	d.litFrac = 0.25
	if p, _ := d.at(14, 10); p != partLit {
		t.Errorf("a waxing crescent's right limb is %v", p)
	}
	if p, _ := d.at(6, 10); p != partDark {
		t.Errorf("a waxing crescent's left limb is %v", p)
	}
	d.litRight = false
	if p, _ := d.at(6, 10); p != partLit {
		t.Errorf("a waning crescent's left limb is %v", p)
	}
	if got, want := d.haloPeak(), float32(0.55*0.25); got != want {
		t.Errorf("haloPeak %v, want %v", got, want)
	}
}
