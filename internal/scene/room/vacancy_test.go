package room

import (
	"math"
	"testing"
	"time"
)

// What a floor's light goes by, written out.
const (
	dimTo      float32 = 0.10
	heldFor            = 5000 * time.Millisecond
	easeTau            = 800 * time.Millisecond
	signFade           = 1600 * time.Millisecond
	paintFrame         = time.Second / 30
	// paintStep is paintFrame in whole ms, for a clock of whole ms.
	paintStep = 33 * time.Millisecond
)

// t0 is an instant like any other: 1,000,000 s past the epoch.
var t0 = time.Unix(1_000_000, 0)

func near(a, b, by float32) bool { return float32(math.Abs(float64(a-b))) < by }

// emptied is a floor with nobody on it, painted every step from t0 for that long,
// and the instant after.
func emptied(d, step time.Duration) (*vacancy, time.Time) {
	var v vacancy
	at := t0
	for ; at.Before(t0.Add(d)); at = at.Add(step) {
		v.tick(office, true, at)
	}
	return &v, at
}

// Ports of S/floor/tests.rs.

func TestLightSteadyStatePopulated(t *testing.T) {
	var v vacancy
	for at := time.Duration(0); at < 2*heldFor; at += paintStep {
		if l := v.tick(office, false, t0.Add(at)); l != 1 {
			t.Fatalf("%v in, a populated floor is at %v", at, l)
		}
	}
}

func TestLightHoldsDuringDebounceWindow(t *testing.T) {
	var v vacancy
	v.tick(office, true, t0)
	if l := v.tick(office, true, t0.Add(heldFor-time.Millisecond)); l != 1 {
		t.Errorf("the light dropped to %v before its debounce ran out", l)
	}
}

func TestLightEasesTowardMinAfterDebounce(t *testing.T) {
	var v vacancy
	v.tick(office, true, t0)
	v.tick(office, true, t0.Add(heldFor-time.Millisecond))
	l := v.tick(office, true, t0.Add(heldFor+easeTau))
	if l >= 0.95 || l <= dimTo {
		t.Errorf("one time constant past the debounce it is at %v", l)
	}
	// What is left of 0.9 after one time constant, over the 0.10 it ends on.
	if want := float32(0.1 + 0.9*math.Exp(-1)); !near(l, want, 1e-6) {
		t.Errorf("one time constant past the debounce it is at %v, want %v", l, want)
	}
}

func TestLightConvergesToMinWhenEmptyLongEnough(t *testing.T) {
	v, _ := emptied(heldFor+10*easeTau, paintStep)
	if v.level != dimTo {
		t.Errorf("it ends at %v, want %v", v.level, dimTo)
	}
}

func TestLightRisesBackWhenRepopulated(t *testing.T) {
	v, at := emptied(heldFor+10*easeTau, paintStep)
	if v.level >= 0.2 {
		t.Fatalf("it dims to %v", v.level)
	}
	first := v.tick(office, false, at)
	for end := at.Add(4 * easeTau); at.Before(end); at = at.Add(paintStep) {
		v.tick(office, false, at)
	}
	if first != dimTo || v.level <= 0.95 {
		t.Errorf("it rises from %v to %v", first, v.level)
	}
}

func TestLightResetsVacantSinceWhenRepopulated(t *testing.T) {
	var v vacancy
	v.tick(office, true, t0)
	v.tick(office, false, t0.Add(heldFor-time.Millisecond))
	v.tick(office, true, t0.Add(heldFor))
	if l := v.tick(office, true, t0.Add(2*heldFor-time.Millisecond)); l != 1 {
		t.Errorf("the second debounce did not start over: %v", l)
	}
	v.tick(office, true, t0.Add(2*heldFor))
	if !v.dimmed() {
		t.Error("the second debounce did not run out")
	}
}

// The ease starts at the debounce's end however long before it the floor was last
// painted.
func TestLightEasesFromTheDebouncesEndHoweverLongSinceDrawn(t *testing.T) {
	ends := t0.Add(heldFor)
	drawnBefore := func(d time.Duration) float32 {
		var v vacancy
		v.tick(office, true, t0)
		v.tick(office, true, ends.Add(-d))
		return v.tick(office, true, ends.Add(time.Millisecond))
	}
	want := drawnBefore(paintFrame)
	if want >= 1 || want < 0.99 {
		t.Errorf("a millisecond past the debounce it is at %v", want)
	}
	for _, d := range []time.Duration{125 * time.Millisecond, time.Second, heldFor} {
		if got := drawnBefore(d); got != want {
			t.Errorf("painted %v before: %v, want %v", d, got, want)
		}
	}
}

// A floor refilled within its sign's fade of its last frame eases up from there;
// one nobody painted for longer has nothing to ease from.
func TestLightEasesOnARefillWithinTheSignsFadeAndSnapsPastIt(t *testing.T) {
	refilledAfter := func(gap time.Duration) float32 {
		var v vacancy
		v.tick(office, true, t0)
		dimmed := t0.Add(heldFor + 6*easeTau)
		v.tick(office, true, dimmed)
		if !v.dimmed() {
			t.Fatal("the floor does not dim")
		}
		return v.tick(office, false, dimmed.Add(gap))
	}
	for gap, want := range map[time.Duration]float32{
		0: dimTo, signFade - time.Millisecond: dimTo, signFade: dimTo, signFade + time.Millisecond: 1, 10 * time.Hour: 1,
		// in whole ms
		signFade + time.Millisecond - 1: dimTo,
	} {
		if got := refilledAfter(gap); got != want {
			t.Errorf("refilled after %v: %v, want %v", gap, got, want)
		}
	}
}

func TestLightLargeDtDoesNotOvershootOrNan(t *testing.T) {
	for _, gap := range []time.Duration{heldFor + easeTau, 10 * time.Hour, math.MaxInt64} {
		var v vacancy
		v.tick(office, true, t0)
		if l := v.tick(office, true, t0.Add(gap)); !(l >= dimTo && l < 1) {
			t.Errorf("after %v it is at %v", gap, l)
		}
	}
}

func TestLightBackwardClockJumpDoesNotMoveLevel(t *testing.T) {
	var v vacancy
	before := v.tick(office, false, t0)
	if l := v.tick(office, true, t0.Add(-500*time.Millisecond)); l != before {
		t.Errorf("a clock set back moved it from %v to %v", before, l)
	}
}

func TestLightSnapToVacantForcesMinLevel(t *testing.T) {
	var v vacancy
	v.snap(office.lit)
	if v.level != dimTo {
		t.Errorf("it is at %v", v.level)
	}
}

// A still's one tick after the snap still judges the floor vacant.
func TestLightSnapToVacantSurvivesItsFirstTickAndReadsDimmed(t *testing.T) {
	var v vacancy
	v.snap(office.lit)
	if !v.dimmed() {
		t.Error("it is not dimmed")
	}
	if l := v.tick(office, true, t0); l != dimTo || !v.dimmed() {
		t.Errorf("its first tick has it at %v, dimmed %v", l, v.dimmed())
	}
	v.tick(office, false, t0.Add(paintFrame))
	if v.dimmed() {
		t.Error("a populated floor is dimmed")
	}
	// One that is populated by its first frame has nothing to ease up from.
	v.snap(office.lit)
	if l := v.tick(office, false, t0); l != 1 || v.dimmed() {
		t.Errorf("populated by its first frame: %v, dimmed %v", l, v.dimmed())
	}
}

func TestLightIsDimmedExactlyOnceTheDebounceRunsOut(t *testing.T) {
	for _, steps := range []int{1, 2, 7} {
		var v vacancy
		v.tick(office, true, t0)
		for i := range steps {
			v.tick(office, true, t0.Add(heldFor*time.Duration(i)/time.Duration(steps)))
		}
		v.tick(office, true, t0.Add(heldFor-1))
		if v.dimmed() {
			t.Error("dimmed a nanosecond early")
		}
		if l := v.tick(office, true, t0.Add(heldFor)); !v.dimmed() || l != 1 {
			t.Errorf("at the debounce's end: dimmed %v, at %v", v.dimmed(), l)
		}
	}
}

// What the reference's tests leave open.

// A floor's first frame is of full light whoever is on it, and counts from itself.
func TestAFloorsFirstFrameIsLit(t *testing.T) {
	for _, now := range []time.Time{{}, t0, time.Unix(-1, 0), time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)} {
		for _, vacant := range []bool{true, false} {
			var v vacancy
			if l := v.tick(office, vacant, now); l != 1 || v.dimmed() {
				t.Errorf("%v, vacant %v: %v, dimmed %v", now, vacant, l, v.dimmed())
			}
			if l := v.tick(office, vacant, now.Add(heldFor-1)); l != 1 {
				t.Errorf("%v, vacant %v: %v within its debounce", now, vacant, l)
			}
		}
	}
}

// The ease is the reference's, frame by frame: an exponential of 800 ms in whole
// ms of each step, that lands within one part in 255 of its end.
func TestTheEaseIsAnExponentialThatLands(t *testing.T) {
	v, at := emptied(heldFor, time.Millisecond)
	if v.level != 1 {
		t.Fatalf("it is at %v as the debounce ends", v.level)
	}
	want, frames := float32(1), 0
	for ; v.level != dimTo; at = at.Add(paintStep) {
		frames++
		if frames > 1000 {
			t.Fatal("it never lands")
		}
		v.tick(office, true, at)
		// from t0+heldFor on, but the first of them, which is that instant
		if frames > 1 {
			want += (dimTo - want) * (1 - float32(math.Exp(-33.0/800)))
		}
		if v.level == dimTo {
			if want-dimTo >= 1.0/255 {
				t.Errorf("it lands from %v", want)
			}
		} else if !near(v.level, want, 1e-5) {
			t.Fatalf("frame %d is at %v, want %v", frames, v.level, want)
		}
	}
	// 800 ms * ln(0.9*255) is 4.35 s, of 33 ms frames.
	if frames < 130 || frames > 136 {
		t.Errorf("it lands in %d frames", frames)
	}
}

// Emptied again while it still rises, a floor goes on rising until its new
// debounce has run out.
func TestAFloorEmptiedAsItRisesGoesOnRisingThroughItsDebounce(t *testing.T) {
	v, at := emptied(heldFor+10*easeTau, paintStep)
	for range 10 {
		v.tick(office, false, at)
		at = at.Add(paintStep)
	}
	rising := v.level
	if rising <= dimTo || rising >= 0.9 {
		t.Fatalf("it has risen to %v", rising)
	}
	for end := at.Add(heldFor); at.Before(end); at = at.Add(paintStep) {
		l := v.tick(office, true, at)
		if l < rising || v.dimmed() {
			t.Fatalf("it fell from %v to %v, dimmed %v", rising, l, v.dimmed())
		}
		rising = l
	}
	if rising != 1 {
		t.Errorf("it rose to %v", rising)
	}
	for end := at.Add(10 * easeTau); at.Before(end); at = at.Add(paintStep) {
		v.tick(office, true, at)
	}
	if v.level != dimTo {
		t.Errorf("it dims to %v", v.level)
	}
}

// setBack is how far a clock is set back: a hair to as far as a Duration goes.
var setBack = []time.Duration{1, time.Second, time.Hour, 24 * 365 * time.Hour, math.MaxInt64}

// A clock set back, however far, stops a floor's light for the one frame that sees
// it and no longer. What is left of a debounce runs on: it neither starts over nor
// waits for the clock.
func TestAClockSetBackLeavesADebounceToRunOn(t *testing.T) {
	for _, back := range setBack {
		t.Run(back.String(), func(t *testing.T) {
			v, next := emptied(heldFor/2, paintStep)
			last := next.Add(-paintStep)
			at, left := last.Add(-back), heldFor-last.Sub(t0)
			if l := v.tick(office, true, at); l != 1 || v.dimmed() {
				t.Fatalf("as it is set back: %v, dimmed %v", l, v.dimmed())
			}
			v.tick(office, true, at.Add(left-1))
			if v.dimmed() {
				t.Error("it dims early")
			}
			v.tick(office, true, at.Add(left))
			if !v.dimmed() {
				t.Error("it does not dim")
			}
		})
	}
}

// An ease goes on from where it was, either way.
func TestAClockSetBackLeavesAnEaseToGoOn(t *testing.T) {
	for _, back := range setBack {
		t.Run(back.String(), func(t *testing.T) {
			v, _ := emptied(heldFor+easeTau, paintStep)
			easedBy := float32(1 - math.Exp(-1)) // a time constant's share of the way
			at := v.last
			for _, tc := range []struct {
				vacant bool
				target float32
			}{{true, dimTo}, {false, 1}} {
				was := v.level
				at = at.Add(-back)
				if l := v.tick(office, tc.vacant, at); l != was || v.dimmed() != tc.vacant {
					t.Errorf("as it is set back, easing to %v: %v from %v, dimmed %v", tc.target, l, was, v.dimmed())
				}
				at = at.Add(easeTau)
				if l, want := v.tick(office, tc.vacant, at), was+(tc.target-was)*easedBy; !near(l, want, 1e-5) {
					t.Errorf("it goes on from %v to %v, want %v", was, l, want)
				}
			}
		})
	}
}

// A floor that is dim stays so, where going by the instant it was vacant from would
// light it until the clock caught up.
func TestAClockSetBackLeavesADimFloorDim(t *testing.T) {
	for _, back := range setBack {
		t.Run(back.String(), func(t *testing.T) {
			v, _ := emptied(heldFor+10*easeTau, paintStep)
			at := v.last.Add(-back)
			for range 300 {
				if l := v.tick(office, true, at); l != dimTo || !v.dimmed() {
					t.Fatalf("it is at %v, dimmed %v", l, v.dimmed())
				}
				at = at.Add(paintStep)
			}
		})
	}
}
