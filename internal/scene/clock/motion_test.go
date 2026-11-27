package clock

import (
	"testing"
	"time"
)

func at(ms int64) time.Time { return time.UnixMilli(ms) }

func TestTheBeatTurnsWhenUntilNextBeatSays(t *testing.T) {
	base := at(1_700_000_000_123)
	for _, motion := range []Motion{Full, Calm} {
		for _, off := range []int64{0, 1, 62, 124, 125, 499, 777} {
			wall := base.Add(time.Duration(off) * time.Millisecond)
			until, ok := motion.UntilNextBeat(wall)
			if !ok {
				t.Fatalf("%v: a moving tier turns", motion)
			}
			turn := wall.Add(until)
			if motion.Beat(wall) != motion.Beat(turn.Add(-time.Millisecond)) {
				t.Errorf("%v turned before %dms + %v", motion, off, until)
			}
			if motion.Beat(wall) == motion.Beat(turn) {
				t.Errorf("%v held past %dms + %v", motion, off, until)
			}
		}
	}
	if _, ok := Still.UntilNextBeat(base); ok {
		t.Error("Still never turns")
	}
}

func TestEachMovingTierStepsItsLoopsOnceATick(t *testing.T) {
	const t0 = 1_700_000_000_000
	tiers := []struct {
		motion Motion
		tick   int64
	}{{Full, FullTickMS}, {Calm, CalmTickMS}}
	for _, c := range tiers {
		beat := func(ms int64) Beat { return c.motion.Beat(at(t0 + ms)) }
		if beat(0) != beat(c.tick-1) {
			t.Errorf("%v moved inside a tick", c.motion)
		}
		if beat(c.tick-1) == beat(c.tick) {
			t.Errorf("%v held past its tick", c.motion)
		}
	}
}

func TestCalmPlaysEveryWholeTickLoopWithoutAliasing(t *testing.T) {
	const t0 = 1_700_000_000_000
	for ticks := int64(1); ticks <= 10; ticks++ {
		period := uint64(ticks * FullTickMS)
		frames := map[uint64]bool{}
		for repaint := int64(0); repaint <= ticks; repaint++ {
			frames[Calm.Beat(at(t0+repaint*CalmTickMS)).MS()/period%2] = true
		}
		if len(frames) != 2 {
			t.Errorf("a %d ms two-frame loop aliased", period)
		}
	}
	step := func(n int64) uint64 { return Calm.Beat(at(t0 + n*CalmTickMS)).MS() }
	if step(1)-step(0) != FullTickMS {
		t.Error("Calm does not advance one Full tick a repaint")
	}
}

func TestStillRestsAtEveryInstant(t *testing.T) {
	beat := func(ms int64) Beat { return Still.Beat(at(ms)) }
	if !beat(0).IsRest() {
		t.Error("Still is not at rest")
	}
	if beat(1_700_000_000_000) != beat(1_700_003_600_000) {
		t.Error("Still's beat moves")
	}
	if beat(0).MS() != 0 {
		t.Error("a loop at rest does not hold its first frame")
	}
}

func TestTimingIsTheInstantAndItsBeat(t *testing.T) {
	now := at(1_700_000_000_123)
	for _, m := range []Motion{Full, Calm, Still} {
		if got := m.Timing(now); got.Now != now || got.Beat != m.Beat(now) {
			t.Errorf("%v: %+v", m, got)
		}
	}
}

// square is flashes square flashes, one each periodMS: up at its start, down
// halfway through.
func square(flashes, periodMS uint64) []Sample {
	out := make([]Sample, 1, 1+2*flashes)
	for k := range flashes {
		start := 1 + k*periodMS
		out = append(out, Sample{start, 1}, Sample{start + periodMS/2, 0})
	}
	return out
}

func TestAFlashIsARiseAndAFallOfATenthOrMore(t *testing.T) {
	pulse := func(level float32) int {
		return MostFlashesInASecond([]Sample{{0, 0}, {100, level}, {200, 0}})
	}
	if got := pulse(0.10); got != 1 {
		t.Errorf("0.10 gave %d flashes", got)
	}
	if got := pulse(0.09); got != 0 {
		t.Errorf("0.09 gave %d flashes", got)
	}
}

func TestFlashesAreCountedInAnyOneSecond(t *testing.T) {
	if got := MostFlashesInASecond(square(4, 350)); got != 3 {
		t.Errorf("spread flashes: %d", got)
	}
	if got := MostFlashesInASecond(square(4, 200)); got != 4 {
		t.Errorf("crowded flashes: %d", got)
	}
}

func TestASlowRampIsOneChange(t *testing.T) {
	const steps = 10
	step := float32(2 * flashMinChange / steps)
	var s []Sample
	for i := uint64(0); i <= steps; i++ {
		s = append(s, Sample{i * 20, step * float32(i)})
	}
	for i := uint64(1); i <= steps; i++ {
		s = append(s, Sample{(steps + i) * 20, step * float32(steps-i)})
	}
	if got := MostFlashesInASecond(s); got != 1 {
		t.Errorf("a slow ramp is %d flashes", got)
	}
}

func TestARunOfChangesOneWayIsOneChange(t *testing.T) {
	s := []Sample{{0, 0}, {20, 0.5}, {40, 1}, {60, 0.5}, {80, 0}}
	if got := MostFlashesInASecond(s); got != 1 {
		t.Errorf("%d flashes", got)
	}
}

func TestFlashScheduleStartsOnAPhaseBoundaryInsideItsBucket(t *testing.T) {
	s := FlashSchedule{PeriodMS: 15000, PhaseMS: 125, Phases: 3, GapMS: 1000}.Floored()
	if got := s.RunMS(); got != 375 {
		t.Errorf("run %d", got)
	}
	if got, want := s.Starts(), uint64((15000-375-1000)/125+1); got != want {
		t.Errorf("starts %d, want %d", got, want)
	}
	for draw := range uint64(500) {
		start := s.Start(3, draw)
		if start < 3*15000 || start+s.RunMS()+s.GapMS > 4*15000 || (start-3*15000)%125 != 0 {
			t.Fatalf("draw %d starts at %d", draw, start)
		}
	}
	if p, ok := s.Phase(130, 0); !ok || p != 1 {
		t.Errorf("phase %d %v", p, ok)
	}
	if _, ok := s.Phase(375, 0); ok {
		t.Error("a phase after the run")
	}
	if _, ok := s.Phase(5, 10); ok {
		t.Error("a phase before the run")
	}
}

// A beat tells the tier it is of back: Still at rest, Calm on Calm's pace, and
// Full on Full's, a beat off any tier's tick included.
func TestABeatKnowsItsTier(t *testing.T) {
	nightfall := time.Date(2026, 1, 2, 23, 0, 0, 0, time.UTC)
	for _, m := range Motions {
		if got := m.Beat(nightfall).Motion(); got != m {
			t.Errorf("%v's beat is of %v", m, got)
		}
	}
	if got := BeatAtMS(7).Motion(); got != Full {
		t.Errorf("a beat at 7 ms is of %v, want Full", got)
	}
}
