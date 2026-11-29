package room

import (
	"math"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// office is the office theme's sign, light and signals, as Step hands them on.
var office = parts{
	sign:    worldtest.Office().Parts.Sign.Neon,
	lit:     worldtest.Office().Parts.Light.Falloff,
	signals: &worldtest.Office().Signals,
}

// The office sign's moods.
var (
	neonAlert   = light.NeonLevels(office.sign.Alert)
	neonRunning = light.NeonLevels(office.sign.Running)
	neonCalm    = light.NeonLevels(office.sign.Calm)
	neonVacant  = light.NeonLevels(office.sign.Vacant)
	neonFlash   = light.NeonLevels(office.sign.Flash)
)

const (
	roomLit    = false
	roomDimmed = true
	// cycleMS is a starved tube's stutter cycle.
	cycleMS = 5000
)

// flashes are the flash windows of a stutter cycle, [start, end) ms, written out.
var flashes = [][2]uint64{{1875, 2000}, {2125, 2250}, {2375, 2500}, {4125, 4250}}

func inFlash(loopMS uint64) bool {
	for _, w := range flashes {
		if at := loopMS % cycleMS; at >= w[0] && at < w[1] {
			return true
		}
	}
	return false
}

func countsOf(running, requiresAction, idle int) tally.Counts {
	return tally.Counts{Running: running, RequiresAction: requiresAction, Idle: idle, Total: running + requiresAction + idle}
}

func moodOf(running, requiresAction, idle int) tally.Mood {
	return tally.MoodOf(countsOf(running, requiresAction, idle))
}

// full ticks n at now, at Full's pace.
func full(n *neon, mood tally.Mood, dimmed bool, now time.Time) light.NeonLevels {
	return n.tick(office, mood, dimmed, clock.Full.Beat(now), now)
}

// Ports of S/floor/tests.rs.

func TestNeonFirstTickSnapsToItsTarget(t *testing.T) {
	for _, tc := range []struct {
		mood   tally.Mood
		dimmed bool
		want   light.NeonLevels
	}{
		{moodOf(2, 1, 0), roomLit, neonAlert},
		{moodOf(2, 0, 3), roomLit, neonRunning},
		{moodOf(0, 0, 3), roomLit, neonCalm},
		{moodOf(0, 0, 0), roomDimmed, neonVacant},
		{moodOf(0, 0, 0), roomLit, neonCalm},
		{moodOf(2, 1, 0), roomDimmed, neonVacant},
	} {
		var n neon
		if got := full(&n, tc.mood, tc.dimmed, t0); got != tc.want {
			t.Errorf("%+v, dimmed %v: %+v, want %+v", tc.mood, tc.dimmed, got, tc.want)
		}
	}
}

func TestNeonEasesIntoANewMoodAndLandsOnIt(t *testing.T) {
	var n neon
	alert := moodOf(2, 1, 0)
	full(&n, moodOf(2, 0, 0), roomLit, t0)
	changed := t0.Add(paintFrame)
	if got := full(&n, alert, roomLit, changed); got != neonRunning {
		t.Errorf("the frame of the change shows %+v", got)
	}
	mid := full(&n, alert, roomLit, changed.Add(signFade/2))
	if mid.Alert <= neonRunning.Alert || mid.Alert >= neonAlert.Alert {
		t.Errorf("midway it shows %+v", mid)
	}
	if late := full(&n, alert, roomLit, changed.Add(signFade*3/4)); late == neonAlert {
		t.Error("late in the fade it has landed")
	}
	if got := full(&n, alert, roomLit, changed.Add(signFade)); got != neonAlert {
		t.Errorf("it lands on %+v", got)
	}
}

func TestNeonSnapsWhenItsLastLightIsOlderThanAFade(t *testing.T) {
	calm, running := moodOf(0, 0, 1), moodOf(3, 0, 0)
	for gap, want := range map[time.Duration]light.NeonLevels{
		signFade:                        neonCalm, // fades
		signFade + time.Millisecond - 1: neonCalm, // in whole ms
		signFade + time.Millisecond:     neonRunning,
		10 * time.Hour:                  neonRunning,
		math.MaxInt64:                   neonRunning,
	} {
		var n neon
		full(&n, calm, roomLit, t0)
		if got := full(&n, running, roomLit, t0.Add(gap)); got != want {
			t.Errorf("after %v: %+v, want %+v", gap, got, want)
		}
	}
}

func TestNeonIgnoresACountChangeWithinAMood(t *testing.T) {
	var n neon
	full(&n, moodOf(0, 2, 0), roomLit, t0)
	if got := full(&n, moodOf(0, 3, 0), roomLit, t0.Add(paintFrame)); got != neonAlert {
		t.Errorf("%+v", got)
	}
	// Nor does one start a fade over.
	full(&n, moodOf(1, 0, 0), roomLit, t0.Add(paintFrame))
	full(&n, moodOf(2, 0, 0), roomLit, t0.Add(paintFrame+signFade/2))
	if got := full(&n, moodOf(3, 0, 0), roomLit, t0.Add(paintFrame+signFade)); got != neonRunning {
		t.Errorf("a count that changes as it fades: %+v", got)
	}
}

func TestNeonReversingMidFadeStartsFromTheCurrentLight(t *testing.T) {
	var n neon
	calm, alert := moodOf(0, 0, 3), moodOf(0, 1, 3)
	full(&n, calm, roomLit, t0)
	full(&n, alert, roomLit, t0)
	half := t0.Add(signFade / 2)
	mid := full(&n, alert, roomLit, half)
	if mid == neonCalm || mid == neonAlert {
		t.Fatalf("midway it shows %+v", mid)
	}
	if got := full(&n, calm, roomLit, half); got != mid {
		t.Errorf("the reversal shows %+v, want %+v", got, mid)
	}
	// And from there, frame by frame, a whole fade of its own: neither from the mood
	// it turned from nor from the one it turns to.
	last := mid
	for i := 1; ; i++ {
		since := paintFrame * time.Duration(i)
		got := full(&n, calm, roomLit, half.Add(since))
		if since >= signFade {
			if got != neonCalm {
				t.Errorf("the reversal lands on %+v", got)
			}
			break
		}
		at := cubicAt(since)
		want := light.NeonLevels{Alert: mid.Alert * (1 - at), Power: mid.Power + (neonCalm.Power-mid.Power)*at}
		if !near(got.Alert, want.Alert, 1e-6) || !near(got.Power, want.Power, 1e-6) || got.Alert > last.Alert {
			t.Fatalf("%v into the reversal it shows %+v after %+v, want %+v", since, got, last, want)
		}
		last = got
	}
}

// cubicAt is how far a fade has come in d, in whole ms, written out.
func cubicAt(d time.Duration) float32 {
	t := float64(d.Milliseconds()) / 1600
	if t < 0.5 {
		return float32(4 * t * t * t)
	}
	u := 2 - 2*t
	return float32(1 - u*u*u/2)
}

func TestNeonHoldsOnABackwardClock(t *testing.T) {
	var n neon
	at := t0.Add(5 * time.Second)
	full(&n, moodOf(2, 0, 0), roomLit, at)
	full(&n, moodOf(0, 0, 3), roomLit, at)
	if got := full(&n, moodOf(0, 0, 3), roomLit, t0.Add(time.Second)); got != neonRunning {
		t.Errorf("%+v", got)
	}
}

// inCycle is the instant ms into the stutter cycle that contains t0.
func inCycle(ms uint64) time.Time {
	base := clock.EpochMS(t0)
	return time.UnixMilli(int64(base - base%cycleMS + ms))
}

// starvedCycle is a starved sign ticked every step, in ms, across one whole
// stutter cycle: what it shows by the ms.
func starvedCycle(step uint64) map[uint64]light.NeonLevels {
	var n neon
	shown := map[uint64]light.NeonLevels{}
	for at := uint64(0); at < cycleMS; at += step {
		shown[at] = full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(at))
	}
	return shown
}

func TestNeonAStarvedTubeFlashesInsideItsWindowsAndOnlyThere(t *testing.T) {
	for at, got := range starvedCycle(1) {
		want := neonVacant
		if inFlash(at) {
			want = neonFlash
		}
		if got != want {
			t.Errorf("at %d ms: %+v, want %+v", at, got, want)
		}
	}
}

// Calm plays every loop slower, the stutter too.
func TestNeonAStarvedTubeStuttersAtTheCalmPace(t *testing.T) {
	var n neon
	flashed := 0
	for i := range uint64(cycleMS/clock.FullTickMS + 1) {
		at := inCycle(i * clock.CalmTickMS)
		if n.tick(office, moodOf(0, 0, 0), roomDimmed, clock.Calm.Beat(at), at) == neonFlash {
			flashed++
		}
	}
	if flashed != len(flashes) {
		t.Errorf("%d flashes in a cycle at Calm, want %d", flashed, len(flashes))
	}
}

// On every tier that moves, painted as it is live, a starved tube catches on
// exactly the frames whose loop time lies in a window, and each catch and each dark
// between lasts the photosensitive floor in loop time, across the cycle's wrap too.
func TestNeonAStarvedTubeHoldsEachFlashAndDarkTheFloor(t *testing.T) {
	const cycles = 2
	type run struct {
		lit bool
		ms  uint64
	}
	for _, m := range clock.Motions {
		pace, moves := m.Pace()
		if !moves {
			continue
		}
		var n neon
		var runs []run
		span := time.Duration(cycles*cycleMS*pace) * time.Millisecond
		for i := range int(span / paintFrame) {
			at := inCycle(0).Add(paintFrame * time.Duration(i))
			beat := m.Beat(at)
			lit := n.tick(office, moodOf(0, 0, 0), roomDimmed, beat, at) == neonFlash
			// The first frame has no step to be drawn across.
			if i > 0 && lit != inFlash(beat.MS()) {
				t.Errorf("%v at %d ms of loop time: flash %v", m, beat.MS(), lit)
			}
			if len(runs) == 0 || runs[len(runs)-1].lit != lit {
				runs = append(runs, run{lit, beat.MS()})
			}
		}
		if len(runs) < 2*cycles*len(flashes) {
			t.Fatalf("%v has %d runs", m, len(runs))
		}
		// The first run opens with the frames, not with a catch or a dark.
		for i := 2; i < len(runs); i++ {
			if d := runs[i].ms - runs[i-1].ms; d < clock.PhotosensitivePhaseMinMS {
				t.Errorf("%v: %d ms in %v", m, d, runs)
			}
		}
	}
}

// Of the light alone: nothing here holds a frame for a catch, so nothing is
// recorded.
func TestNeonRecordsTheCatchItDraws(t *testing.T) {
	var n neon
	for _, tc := range []struct {
		at   uint64
		want light.NeonLevels
	}{
		{flashes[0][0] - clock.FullTickMS, neonVacant},
		{flashes[0][0], neonFlash},
		{flashes[0][1], neonVacant},
	} {
		if got := full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(tc.at)); got != tc.want {
			t.Errorf("at %d ms: %+v, want %+v", tc.at, got, tc.want)
		}
	}
}

// On every tier, painted as it is live, a starved tube flashes at most three times
// in any second of wall time.
func TestNeonAStarvedTubeFlashesAtMostThreeTimesASecond(t *testing.T) {
	const cycles = 2
	for _, m := range clock.Motions {
		pace, moves := m.Pace()
		if !moves {
			pace = 1
		}
		var n neon
		var samples []clock.Sample
		span := time.Duration(cycles*cycleMS*pace) * time.Millisecond
		for i := range int(span / paintFrame) {
			since := paintFrame * time.Duration(i)
			at := inCycle(0).Add(since)
			s := clock.Sample{MS: uint64(since.Milliseconds())}
			if n.tick(office, moodOf(0, 0, 0), roomDimmed, m.Beat(at), at) == neonFlash {
				s.Level = 1
			}
			samples = append(samples, s)
		}
		most := clock.MostFlashesInASecond(samples)
		if most > clock.PhotosensitiveFlashesPerSecond || (most > 0) != moves {
			t.Errorf("%v: %d flashes in a second", m, most)
		}
	}
}

// At rest a starved tube holds steady: no flash, for the photosensitive.
func TestNeonAStarvedTubeNeverFlashesAtRest(t *testing.T) {
	var n neon
	for at := uint64(0); at < cycleMS; at += 10 {
		now := inCycle(at)
		if got := n.tick(office, moodOf(0, 0, 0), roomDimmed, clock.Still.Beat(now), now); got != neonVacant {
			t.Errorf("at %d ms: %+v", at, got)
		}
	}
}

// A painter that steps further than a flash cannot draw it: a still, of one tick,
// gets the steady tube, never a held flash.
func TestNeonAPainterSlowerThanAFlashNeverShowsOne(t *testing.T) {
	const shortest, slower = 125, 250
	for at, got := range starvedCycle(slower) {
		if got != neonVacant {
			t.Errorf("at %d ms, ticked every %d: %+v", at, slower, got)
		}
	}
	flashed := false
	for _, got := range starvedCycle(shortest) {
		flashed = flashed || got == neonFlash
	}
	if !flashed {
		t.Error("a painter that steps a flash at a time draws none")
	}
	var n neon
	if got := full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(flashes[0][0])); got != neonVacant {
		t.Errorf("a still's single tick: %+v", got)
	}
}

func TestNeonNeverFlashesWhileLitOrWhileStillCoastingDown(t *testing.T) {
	flashAt := inCycle(flashes[0][0])
	var lit neon
	full(&lit, moodOf(0, 0, 3), roomLit, flashAt.Add(-paintFrame))
	if got := full(&lit, moodOf(0, 0, 3), roomLit, flashAt); got != neonCalm {
		t.Errorf("lit: %+v", got)
	}
	var coasting neon
	now := flashAt.Add(-signFade / 2)
	full(&coasting, moodOf(2, 0, 0), roomLit, now.Add(-paintFrame))
	last := full(&coasting, moodOf(0, 0, 0), roomDimmed, now)
	for now.Before(flashAt) {
		now = now.Add(paintFrame)
		last = full(&coasting, moodOf(0, 0, 0), roomDimmed, now)
	}
	if last == neonFlash || last.Power <= neonVacant.Power {
		t.Errorf("coasting down: %+v", last)
	}
}

// Every stutter bound sits on a whole Full tick, so that the beat neither skips a
// flash nor stretches one, and every flash, and the dark up to the next (the
// cycle's first, past its end), lasts at least the photosensitive floor.
func TestEveryStutterBoundSitsOnAWholeTick(t *testing.T) {
	sign := office.sign
	stutterMS := wholeMS(sign.StutterMS)
	if len(sign.StutterFlashesMS) != len(flashes) || stutterMS != cycleMS {
		t.Fatalf("%d flashes in %d ms", len(sign.StutterFlashesMS), stutterMS)
	}
	stutterFlashesMS := make([][2]uint64, len(sign.StutterFlashesMS))
	for i, w := range sign.StutterFlashesMS {
		stutterFlashesMS[i] = [2]uint64{wholeMS(w[0]), wholeMS(w[1])}
	}
	shortest := stutterMS
	for i, w := range stutterFlashesMS {
		shortest = min(shortest, w[1]-w[0])
		if w != flashes[i] {
			t.Errorf("flash %d is %v, want %v", i, w, flashes[i])
		}
		next := stutterFlashesMS[0][0] + stutterMS
		if i+1 < len(stutterFlashesMS) {
			next = stutterFlashesMS[i+1][0]
		}
		if w[0]%clock.FullTickMS != 0 || w[1]%clock.FullTickMS != 0 {
			t.Errorf("flash %d is off the beat", i)
		}
		if w[1]-w[0] < clock.PhotosensitivePhaseMinMS || next-w[1] < clock.PhotosensitivePhaseMinMS {
			t.Errorf("flash %d or its dark is too short", i)
		}
	}
	if got := shortestFlashMS(sign); got != shortest {
		t.Errorf("the shortest flash is %d ms, not %d", shortest, got)
	}
}

// What the reference's tests leave open.

// The fade is an ease in and out, cubic, over 1600 ms: alert and power alike.
func TestTheFadeIsACubicEase(t *testing.T) {
	const early = 4 * 799 * 799 * 799 / (1600.0 * 1600 * 1600)
	for ms, at := range map[int]float64{
		0: 0, 1: 4 / (1600.0 * 1600 * 1600), 400: 0.0625, 799: early, 800: 0.5, 801: 1 - early, 1200: 0.9375, 1599: 1, 1600: 1,
	} {
		var n neon
		full(&n, moodOf(0, 0, 1), roomLit, t0)
		full(&n, moodOf(0, 1, 1), roomLit, t0)
		got := full(&n, moodOf(0, 1, 1), roomLit, t0.Add(time.Duration(ms)*time.Millisecond))
		if !near(got.Alert, float32(at), 1e-6) || !near(got.Power, float32(0.62+0.38*at), 1e-6) {
			t.Errorf("at %d ms: %+v, want %v of the way", ms, got, at)
		}
		if ms == 1600 && got != neonAlert {
			t.Errorf("it lands on %+v", got)
		}
	}
}

// A fade lands on its mood exactly, whatever it came from, and not a moment before:
// a tube that has landed on starved is told from one near it by that.
func TestAFadeLandsOnItsMoodExactly(t *testing.T) {
	type room struct {
		mood   tally.Mood
		dimmed bool
		want   light.NeonLevels
	}
	rooms := []room{
		{moodOf(0, 1, 0), roomLit, neonAlert},
		{moodOf(1, 0, 0), roomLit, neonRunning},
		{moodOf(0, 0, 1), roomLit, neonCalm},
		{moodOf(0, 0, 0), roomDimmed, neonVacant},
	}
	for _, a := range rooms {
		for _, b := range rooms {
			for _, c := range rooms {
				for _, met := range []time.Duration{0, signFade / 3, signFade / 2, signFade * 4 / 5, signFade} {
					if b == c {
						continue
					}
					var n neon
					full(&n, a.mood, a.dimmed, t0)
					full(&n, b.mood, b.dimmed, t0)
					at := t0.Add(met)
					full(&n, c.mood, c.dimmed, at)
					full(&n, c.mood, c.dimmed, at.Add(signFade*3/4))
					if got := full(&n, c.mood, c.dimmed, at.Add(signFade)); got != c.want {
						t.Errorf("%+v, %+v for %v, then %+v: it lands on %+v", a.want, b.want, met, c.want, got)
					}
				}
			}
		}
	}
}

// Painted at any rate that has recent light to ease from, a fade is at one instant
// at one place.
func TestAFadeIsTheSameHoweverOftenItIsPainted(t *testing.T) {
	at := func(steps int) light.NeonLevels {
		var n neon
		full(&n, moodOf(0, 0, 1), roomLit, t0)
		full(&n, moodOf(0, 1, 1), roomLit, t0)
		var got light.NeonLevels
		for i := range steps {
			got = full(&n, moodOf(0, 1, 1), roomLit, t0.Add(signFade*5/8*time.Duration(i+1)/time.Duration(steps)))
		}
		return got
	}
	want := at(1)
	for _, steps := range []int{2, 3, 30, 1000} {
		if got := at(steps); got != want {
			t.Errorf("in %d steps: %+v, want %+v", steps, got, want)
		}
	}
}

// A clock set back, however far, holds a sign for the one frame that sees it: a
// fade goes on from where it was, and one that has landed stays there, where going
// by the instant it began would bring the mood before it back until the clock
// caught up.
func TestAClockSetBackHoldsASignForNoLongerThanAFrame(t *testing.T) {
	calm, alert := moodOf(0, 0, 1), moodOf(0, 1, 1)
	for _, back := range setBack {
		t.Run(back.String(), func(t *testing.T) {
			var n neon
			at := t0
			full(&n, calm, roomLit, at)
			full(&n, alert, roomLit, at)
			at = at.Add(signFade / 2)
			mid := full(&n, alert, roomLit, at)
			at = at.Add(-back)
			if got := full(&n, alert, roomLit, at); got != mid {
				t.Errorf("mid-fade it shows %+v, want %+v", got, mid)
			}
			at = at.Add(signFade / 2)
			if got := full(&n, alert, roomLit, at); got != neonAlert {
				t.Errorf("the fade does not go on: %+v", got)
			}
			at = at.Add(-back)
			for range 100 {
				if got := full(&n, alert, roomLit, at); got != neonAlert {
					t.Fatalf("landed, it shows %+v", got)
				}
				at = at.Add(paintFrame)
			}
		})
	}
}

// A step of the clock into a flash, forward from before it or back from after it or
// from a cycle or more on, draws no catch on the frame it lands on: a step longer
// than a flash is drawn across by no painter. The next frame, on the same beat, has
// no step at all, and draws it.
func TestNoCatchIsDrawnAcrossAStepOfTheClock(t *testing.T) {
	for _, from := range []uint64{0, 1500, 2625, 3000, 4999, cycleMS + flashes[0][0], 3 * cycleMS} {
		var n neon
		full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(from))
		if got := full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(flashes[0][0])); got != neonVacant {
			t.Errorf("from %d ms: %+v", from, got)
		}
		// The next frame, of the same beat, has no step at all.
		if got := full(&n, moodOf(0, 0, 0), roomDimmed, inCycle(flashes[0][0]).Add(paintFrame)); got != neonFlash {
			t.Errorf("from %d ms, a frame on: %+v", from, got)
		}
	}
}

// A sign stutters only in a room that is dimmed: a theme whose calm light equals
// its vacant light shows no flash in a lit, calm room.
func TestNeonACalmSignAsDimAsAVacantOneDoesNotStutterInALitRoom(t *testing.T) {
	sign := *office.sign
	sign.Calm = sign.Vacant
	calm := parts{sign: &sign, lit: office.lit, signals: office.signals}
	var n neon
	for at := uint64(0); at < cycleMS; at += 25 {
		now := inCycle(at)
		if got := n.tick(calm, moodOf(0, 0, 3), roomLit, clock.Full.Beat(now), now); got == light.NeonLevels(sign.Flash) {
			t.Fatalf("a lit, calm room flashes at %d ms", at)
		}
	}
}
