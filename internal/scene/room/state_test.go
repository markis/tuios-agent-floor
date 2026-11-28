package room

import (
	"math"
	"testing"
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/rng"
	"tuios-office/internal/scene/tally"
	"tuios-office/internal/scene/world/worldtest"
)

// crew is who is on a floor.
type crew struct {
	counts   tally.Counts
	occupied bool
}

func crewOf(running, requiresAction, idle int) crew {
	c := countsOf(running, requiresAction, idle)
	return crew{c, c.Total > 0}
}

var (
	nobody  = crewOf(0, 0, 0)
	waiting = crewOf(2, 1, 4)
	working = crewOf(2, 0, 4)
	resting = crewOf(0, 0, 4)
	// leaving is only agents on their way out, who are on the floor all the same.
	leaving = crew{tally.Counts{Exiting: 2, Total: 2}, true}
	crews   = []crew{nobody, waiting, working, resting, leaving}
)

type lit struct {
	indoor float32
	neon   light.NeonLevels
}

// step steps s at now on m's beat.
func step(s *State, c crew, m clock.Motion, now time.Time) lit {
	p := worldtest.Office()
	indoor, neon := s.Step(&p.Parts.Sign, &p.Parts.Light, &p.Signals, c.counts, c.occupied, m.Timing(now), now)
	return lit{indoor, neon}
}

// run steps s as a live painter does for d from at, and gives its last light and
// the instant after.
func run(s *State, c crew, m clock.Motion, at time.Time, d time.Duration) (lit, time.Time) {
	var last lit
	for range int(d / paintFrame) {
		at = at.Add(paintFrame)
		last = step(s, c, m, at)
	}
	return last, at
}

// steady is l without the catch of a starved tube.
func (l lit) steady() lit {
	if l.neon == light.NeonFlash {
		l.neon = light.NeonVacant
	}
	return l
}

func settled(c crew, m clock.Motion, now time.Time) lit {
	p := worldtest.Office()
	indoor, neon := Settled(&p.Parts.Sign, &p.Parts.Light, &p.Signals, c.counts, c.occupied, m.Timing(now))
	return lit{indoor, neon}
}

func TestSettledIsTheLightAFloorFadesTo(t *testing.T) {
	for _, tc := range []struct {
		crew crew
		want lit
	}{
		{nobody, lit{0.10, light.NeonVacant}},
		{waiting, lit{1, light.NeonAlert}},
		{working, lit{1, light.NeonRunning}},
		{resting, lit{1, light.NeonCalm}},
		{leaving, lit{1, light.NeonCalm}},
		// whoever is on it, a floor that is told vacant is
		{crew{waiting.counts, false}, lit{0.10, light.NeonVacant}},
	} {
		for _, m := range clock.Motions {
			// in a flash, on a beat, and at times no office is open
			for _, now := range append([]time.Time{inCycle(flashes[0][0]), inCycle(0)}, farOff...) {
				if got := settled(tc.crew, m, now); got != tc.want {
					t.Errorf("%+v, %v at %v: %+v, want %+v", tc.crew, m, now, got, tc.want)
				}
			}
		}
	}
}

// A fresh office is lit, its sign that of whoever is in it, and an empty one dims
// once its debounce has run out; each ends as a still shows it.
func TestAFreshFloorIsLitAndFadesToItsSettledLight(t *testing.T) {
	for _, m := range clock.Motions {
		for _, c := range crews {
			var s State
			first := step(&s, c, m, t0)
			want := settled(c, m, t0)
			if c == nobody {
				want = lit{1, light.NeonCalm}
			}
			if first != want {
				t.Errorf("%v, %+v: its first frame is %+v, want %+v", m, c, first, want)
			}
			if l, _ := run(&s, c, m, t0, heldFor-paintFrame); l != want {
				t.Errorf("%v, %+v: within the debounce it is %+v, want %+v", m, c, l, want)
			}
			l, _ := run(&s, c, m, t0.Add(heldFor-paintFrame), 10*time.Second)
			if want := settled(c, m, t0); l.steady() != want {
				t.Errorf("%v, %+v: it fades to %+v, want %+v", m, c, l, want)
			}
		}
	}
}

// Still holds the stutter and nothing else: lamps and sign fade on it as on Full.
func TestLightsFadeAtEveryMotionAlike(t *testing.T) {
	var states [len(clock.Motions)]State
	at := t0
	for i, c := range []crew{working, nobody, resting, nobody, waiting, working, nobody} {
		for range int((2*time.Second + time.Duration(i)*time.Second) / paintFrame) {
			at = at.Add(paintFrame)
			var shown [len(clock.Motions)]lit
			for k, m := range clock.Motions {
				shown[k] = step(&states[k], c, m, at)
				if m == clock.Still && shown[k].neon == light.NeonFlash {
					t.Fatalf("a flash at rest, %v", at)
				}
			}
			for k := range shown {
				if shown[k].steady() != shown[0].steady() {
					t.Fatalf("%v: %v shows %+v, Full %+v", at, clock.Motions[k], shown[k], shown[0])
				}
			}
		}
	}
}

// Port of S/pixel_painter/tests.rs: the sign is handed the room's verdict, not its
// level, which trails it: a gap between transcripts does not starve the sign of a
// room that once dimmed.
func TestSimStepKeepsTheSignLitThroughAGapInARoomThatOnceDimmed(t *testing.T) {
	var s State
	l, at := run(&s, nobody, clock.Full, t0, 3*heldFor)
	if l.neon != light.NeonVacant && l.neon != light.NeonFlash {
		t.Fatalf("the room does not dim: %+v", l)
	}
	_, at = run(&s, working, clock.Full, at, time.Minute)
	if l, _ = run(&s, nobody, clock.Full, at, heldFor/2); l.neon != light.NeonCalm || l.indoor != 1 {
		t.Errorf("a lit room in a gap: %+v", l)
	}
	// Nor does one it is still rising from.
	_, at = run(&s, nobody, clock.Full, at, 4*heldFor)
	if l, at = run(&s, working, clock.Full, at, signFade+2*paintFrame); l.indoor == 1 || l.neon != light.NeonRunning {
		t.Fatalf("it has risen already, or not lit its sign: %+v", l)
	}
	if l, _ = run(&s, nobody, clock.Full, at, signFade+2*paintFrame); l.neon != light.NeonCalm {
		t.Errorf("a room that rises, in a gap: %+v", l)
	}
}

// Port of S/floor/tests.rs an_offline_floor_dims_as_an_emptied_one_does, of which
// only this is left: whether a floor is vacant is told, not counted.
func TestAFloorToldVacantDimsWhoeverIsOnIt(t *testing.T) {
	var full, empty State
	at := t0
	for range int(3 * heldFor / paintFrame) {
		at = at.Add(paintFrame)
		a := step(&full, crew{countsOf(0, 0, 3), false}, clock.Full, at)
		if b := step(&empty, nobody, clock.Full, at); a != b {
			t.Fatalf("%v: %+v, and emptied %+v", at, a, b)
		}
	}
	if l := step(&full, nobody, clock.Full, at); l.indoor != dimTo {
		t.Errorf("it is at %v", l.indoor)
	}
}

// The last agent walking out of a room keeps it lit and its sign calm; the room
// starts its debounce once they are gone.
func TestARoomIsLitUntilItsLastAgentIsGone(t *testing.T) {
	var s State
	_, at := run(&s, working, clock.Full, t0, 10*time.Second)
	l, at := run(&s, leaving, clock.Full, at, time.Minute)
	if l != (lit{1, light.NeonCalm}) {
		t.Errorf("as they leave: %+v", l)
	}
	if l, at = run(&s, nobody, clock.Full, at, heldFor-paintFrame); l != (lit{1, light.NeonCalm}) {
		t.Errorf("once they are gone: %+v", l)
	}
	if l, _ = run(&s, nobody, clock.Full, at, heldFor); l.steady() != (lit{dimTo, light.NeonVacant}) {
		t.Errorf("10 s on: %+v", l)
	}
}

// A gap of 10 hours, as of a laptop that slept, shows the light of the time after
// it at once.
func TestAGapOfTenHoursShowsTheLightAtOnce(t *testing.T) {
	const gap = 10 * time.Hour
	for _, before := range crews {
		for _, after := range crews {
			for _, into := range []time.Duration{0, time.Second, heldFor + time.Second, time.Minute} {
				var s State
				_, at := run(&s, before, clock.Full, t0, into)
				got := step(&s, after, clock.Full, at.Add(gap))
				want := settled(after, clock.Full, t0)
				// A floor last seen occupied, or never, is found vacant just now.
				if !after.occupied && (before.occupied || into == 0) {
					want = lit{1, light.NeonCalm}
				}
				if got != want {
					t.Errorf("%+v for %v, then %+v: %+v, want %+v", before, into, after, got, want)
				}
			}
		}
	}
}

// farOff are instants no office is open at, and one that is like any other.
var farOff = []time.Time{
	{},
	time.Unix(0, 0), time.Unix(-1, 0), time.Unix(-1_000_000, 0), time.Unix(math.MaxInt32, 0), t0,
	time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC),
}

// wildClock is the next instant after at of a clock that does what it likes.
func wildClock(r *rng.Stream, at time.Time) time.Time {
	switch r.Draw() % 12 {
	case 0:
		return at.Add(-time.Duration(r.Draw() % uint64(10*time.Hour)))
	case 1:
		return at.Add(time.Duration(r.Draw() % uint64(10*time.Hour)))
	case 2:
		return at.Add(-time.Duration(r.Draw() % uint64(3*time.Second)))
	case 3:
		return at.Add(time.Duration(r.Draw() % uint64(3*time.Second)))
	case 4:
		return farOff[r.Draw()%uint64(len(farOff))]
	case 5:
		return at
	}
	return at.Add(paintFrame)
}

// Whatever the clock does, the light stays in its band, and a clock that then runs
// as a clock does brings the floor to its settled light in the time it always
// takes, its sign never flashing more than three times a second on the way.
func TestNoClockLeavesAFloorStuckOrFlickering(t *testing.T) {
	for seed := range uint64(300) {
		r := rng.NewStream(seed)
		var s State
		at := t0
		if seed%3 == 0 {
			at = time.Time{}
		}
		c := crews[r.Draw()%uint64(len(crews))]
		for range r.Draw() % 200 {
			at = wildClock(r, at)
			if r.Draw()%10 == 0 {
				c = crews[r.Draw()%uint64(len(crews))]
			}
			l := step(&s, c, clock.Motions[r.Draw()%3], at)
			if !(l.indoor >= dimTo && l.indoor <= 1) || !(l.neon.Alert >= 0 && l.neon.Alert <= 1) ||
				!(l.neon.Power >= light.NeonVacant.Power && l.neon.Power <= 1) {
				t.Fatalf("seed %d: %+v", seed, l)
			}
		}
		samples := make([]clock.Sample, int((heldFor+6*time.Second)/paintFrame))
		for i := range samples {
			at = at.Add(paintFrame)
			samples[i] = clock.Sample{MS: uint64(i) * 33, Level: step(&s, c, clock.Full, at).neon.Power}
		}
		if most := clock.MostFlashesInASecond(samples); most > clock.PhotosensitiveFlashesPerSecond {
			t.Errorf("seed %d: %d flashes in a second", seed, most)
		}
		if l, want := step(&s, c, clock.Full, at).steady(), settled(c, clock.Full, at); l != want {
			t.Errorf("seed %d: it is left at %+v, want %+v", seed, l, want)
		}
	}
}

// Whatever the clock does, a vacant floor only ever dims and an occupied one only
// ever brightens: neither goes back on it, so neither flickers.
func TestNoClockMakesASteadyFloorsLightTurn(t *testing.T) {
	for seed := range uint64(300) {
		r := rng.NewStream(seed)
		var s State
		_, at := run(&s, working, clock.Full, t0, time.Second)
		if seed%2 == 0 {
			_, at = run(&s, nobody, clock.Full, at, heldFor+time.Duration(r.Draw()%uint64(3*time.Second)))
		}
		for _, c := range []crew{nobody, resting, nobody} {
			last := step(&s, c, clock.Full, at)
			rises := false
			for range 300 {
				at = wildClock(r, at)
				l := step(&s, c, clock.Full, at).steady()
				// A floor emptied as it rises goes on rising until its debounce ends.
				rises = rises || l.indoor < last.indoor
				if c == nobody && rises && (l.indoor > last.indoor || l.neon.Power > last.neon.Power) {
					t.Fatalf("seed %d: a vacant floor brightens from %+v to %+v", seed, last, l)
				}
				if c.occupied && l.indoor < last.indoor {
					t.Fatalf("seed %d: an occupied floor dims from %+v to %+v", seed, last, l)
				}
				last = l
			}
		}
	}
}

// The state steps on the now it is given; of the timing it takes the beat alone.
func TestTheStateGoesByTheNowItIsGiven(t *testing.T) {
	var a, b State
	for i := range 400 {
		now := t0.Add(paintFrame * time.Duration(i))
		odd := clock.Timing{Now: now.Add(time.Duration(i) * time.Hour), Beat: clock.Full.Beat(now)}
		p := worldtest.Office()
		indoor, neon := a.Step(&p.Parts.Sign, &p.Parts.Light, &p.Signals, nobody.counts, false, odd, now)
		if want := step(&b, nobody, clock.Full, now); (lit{indoor, neon}) != want {
			t.Fatalf("frame %d: %v %+v, want %+v", i, indoor, neon, want)
		}
	}
}
