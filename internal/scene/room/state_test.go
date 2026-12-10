package room

import (
	"math"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// crew is who is on a floor.
type crew struct {
	counts   tally.Counts
	occupied bool
}

func countsOf(running, requiresAction, idle int) tally.Counts {
	return tally.Counts{
		Running: running, RequiresAction: requiresAction, Idle: idle,
		Total: running + requiresAction + idle,
	}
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

// lit is the room's light of one frame.
type lit struct{ indoor float32 }

// step steps s at now.
func step(s *State, c crew, now time.Time) lit {
	return lit{s.Step(&worldtest.Office().Parts.Light, c.occupied, now)}
}

// run steps s as a live painter does for d from at, and gives its last light and
// the instant after.
func run(s *State, c crew, at time.Time, d time.Duration) (lit, time.Time) {
	var last lit
	for range int(d / paintFrame) {
		at = at.Add(paintFrame)
		last = step(s, c, at)
	}
	return last, at
}

func settled(c crew, now time.Time) lit {
	return lit{Settled(&worldtest.Office().Parts.Light, c.occupied, clock.Full.Timing(now))}
}

func TestSettledIsTheLightAFloorFadesTo(t *testing.T) {
	for _, tc := range []struct {
		crew crew
		want lit
	}{
		{nobody, lit{dimTo}},
		{waiting, lit{1}},
		{working, lit{1}},
		{resting, lit{1}},
		{leaving, lit{1}},
		// whoever is on it, a floor that is told vacant is
		{crew{waiting.counts, false}, lit{dimTo}},
	} {
		// at times no office is open
		for _, now := range append(farOff, t0) {
			if got := settled(tc.crew, now); got != tc.want {
				t.Errorf("%+v at %v: %+v, want %+v", tc.crew, now, got, tc.want)
			}
		}
	}
}

// A fresh office is lit, and an empty one dims once its debounce has run out; each
// ends as a still shows it.
func TestAFreshFloorIsLitAndFadesToItsSettledLight(t *testing.T) {
	for _, c := range crews {
		var s State
		first := step(&s, c, t0)
		if first != (lit{1}) {
			t.Errorf("%+v: its first frame is %+v, want a lit floor", c, first)
		}
		if l, _ := run(&s, c, t0, heldFor-paintFrame); l != (lit{1}) {
			t.Errorf("%+v: within the debounce it is %+v, want a lit floor", c, l)
		}
		l, _ := run(&s, c, t0.Add(heldFor-paintFrame), 10*time.Second)
		if want := settled(c, t0); l != want {
			t.Errorf("%+v: it fades to %+v, want %+v", c, l, want)
		}
	}
}

// Port of S/floor/tests.rs an_offline_floor_dims_as_an_emptied_one_does, of which
// only this is left: whether a floor is vacant is told, not counted.
func TestAFloorToldVacantDimsWhoeverIsOnIt(t *testing.T) {
	var full, empty State
	at := t0
	for range int(3 * heldFor / paintFrame) {
		at = at.Add(paintFrame)
		a := step(&full, crew{countsOf(0, 0, 3), false}, at)
		if b := step(&empty, nobody, at); a != b {
			t.Fatalf("%v: %+v, and emptied %+v", at, a, b)
		}
	}
	if l := step(&full, nobody, at); l.indoor != dimTo {
		t.Errorf("it is at %v", l.indoor)
	}
}

// The last agent walking out of a room keeps it lit; the room starts its debounce
// once they are gone.
func TestARoomIsLitUntilItsLastAgentIsGone(t *testing.T) {
	var s State
	_, at := run(&s, working, t0, 10*time.Second)
	l, at := run(&s, leaving, at, time.Minute)
	if l != (lit{1}) {
		t.Errorf("as they leave: %+v", l)
	}
	if l, at = run(&s, nobody, at, heldFor-paintFrame); l != (lit{1}) {
		t.Errorf("once they are gone: %+v", l)
	}
	if l, _ = run(&s, nobody, at, heldFor); l != (lit{dimTo}) {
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
				_, at := run(&s, before, t0, into)
				got := step(&s, after, at.Add(gap))
				want := settled(after, t0)
				// A floor last seen occupied, or never, is found vacant just now.
				if !after.occupied && (before.occupied || into == 0) {
					want = lit{1}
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
// takes.
func TestNoClockLeavesAFloorStuck(t *testing.T) {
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
			if l := step(&s, c, at); !(l.indoor >= dimTo && l.indoor <= 1) {
				t.Fatalf("seed %d: %+v", seed, l)
			}
		}
		for range int((heldFor + 6*time.Second) / paintFrame) {
			at = at.Add(paintFrame)
			step(&s, c, at)
		}
		if l, want := step(&s, c, at), settled(c, at); l != want {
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
		_, at := run(&s, working, t0, time.Second)
		if seed%2 == 0 {
			_, at = run(&s, nobody, at, heldFor+time.Duration(r.Draw()%uint64(3*time.Second)))
		}
		for _, c := range []crew{nobody, resting, nobody} {
			last := step(&s, c, at)
			rises := false
			for range 300 {
				at = wildClock(r, at)
				l := step(&s, c, at)
				// A floor emptied as it rises goes on rising until its debounce ends.
				rises = rises || l.indoor < last.indoor
				if c == nobody && rises && l.indoor > last.indoor {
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

// The state steps on the now it is given: the same passing of time, a hundred
// days later, fades exactly the same way.
func TestTheStateGoesByTheNowItIsGiven(t *testing.T) {
	const shift = 100 * 24 * time.Hour
	var a, b State
	for i := range 400 {
		now := t0.Add(paintFrame * time.Duration(i))
		got := lit{a.Step(&worldtest.Office().Parts.Light, false, now)}
		want := lit{b.Step(&worldtest.Office().Parts.Light, false, now.Add(shift))}
		if got != want {
			t.Fatalf("frame %d: %+v, want %+v", i, got, want)
		}
	}
}
