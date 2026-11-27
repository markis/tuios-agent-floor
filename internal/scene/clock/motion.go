// Package clock is the office's time: how much of it moves (Motion), the beat
// each ambient loop steps on, and the local hour. Time is always a parameter;
// nothing here reads the wall clock or the system zone.
package clock

import (
	"time"
)

// Motion is how much of the office moves. Each tier steps the loops that only
// make it look alive (a flicker, a twinkle) on its own clock.
type Motion int

const (
	// Full steps every loop each FullTick.
	Full Motion = iota
	// Calm steps every loop at a quarter of Full's pace: each CalmTick it steps
	// one Full tick, so a loop plays Full's very sequence, slower, and none
	// aliases on the slower repaint.
	Calm
	// Still moves no loop and flashes no lightning: each holds its first frame.
	Still
)

// Motions is every tier.
var Motions = [...]Motion{Full, Calm, Still}

func (m Motion) String() string {
	switch m {
	case Full:
		return "Full"
	case Calm:
		return "Calm"
	case Still:
	}
	return "Still"
}

// FullTickMS and CalmTickMS are how often a Full and a Calm loop step, in ms.
const (
	FullTickMS = 125
	CalmTickMS = 500
)

// FullTick and CalmTick are FullTickMS and CalmTickMS as durations.
const (
	FullTick = FullTickMS * time.Millisecond
	CalmTick = CalmTickMS * time.Millisecond
)

// HourMS is one hour in ms.
const HourMS = 3_600_000

// EpochMS is the milliseconds from the Unix epoch to t, floored; 0 before it.
func EpochMS(t time.Time) uint64 {
	if ms := t.UnixMilli(); ms > 0 {
		return uint64(ms)
	}
	return 0
}

// Pace is the wall-clock ms per ms of loop time; false at rest.
func (m Motion) Pace() (uint64, bool) {
	switch m {
	case Full:
		return 1, true
	case Calm:
		return CalmTickMS / FullTickMS, true
	case Still:
	}
	return 0, false
}

// Beat is the clock every ambient loop reads instead of the wall clock, so two
// instants on one beat paint the same frame.
type Beat struct {
	loopMS uint64
	moving bool
	pace   uint64
}

// Beat is the tier's ambient clock at now, a function of now alone so a frame
// is too: Full's is the instant floored to its tick, Calm's that many repaints
// of Full ticks.
func (m Motion) Beat(now time.Time) Beat {
	pace, ok := m.Pace()
	if !ok {
		return Beat{pace: 1}
	}
	return Beat{loopMS: loopTime(now, pace), moving: true, pace: pace}
}

// BeatAtMS is a beat at exactly ms of loop time on Full's pace, off any
// tier's tick.
func BeatAtMS(ms uint64) Beat { return Beat{loopMS: ms, moving: true, pace: 1} }

// MS is the milliseconds of loop time on the beat; 0 at rest, where every loop
// holds its first frame.
func (b Beat) MS() uint64 { return b.loopMS }

// IsRest is whether nothing moves.
func (b Beat) IsRest() bool { return !b.moving }

// Motion is the tier the beat is of: Still at rest, Calm on Calm's pace, else
// Full.
func (b Beat) Motion() Motion {
	switch {
	case !b.moving:
		return Still
	case b.pace == CalmTickMS/FullTickMS:
		return Calm
	}
	return Full
}

// WallMS is the wall-clock ms loop time loopMS plays at, where what keeps real
// time (the weather) is read.
func (b Beat) WallMS(loopMS uint64) uint64 {
	if hi := ^uint64(0) / max(b.pace, 1); loopMS > hi {
		return ^uint64(0)
	}
	return loopMS * b.pace
}

// loopTime is loop time at wall for a tier pace wall ms to the loop ms: whole
// Full ticks, one each pace of them.
func loopTime(wall time.Time, pace uint64) uint64 {
	return EpochMS(wall) / (FullTickMS * pace) * FullTickMS
}

// UntilNextBeat is how long after wall this tier's beat next turns; false at
// rest, which never turns.
func (m Motion) UntilNextBeat(wall time.Time) (time.Duration, bool) {
	pace, ok := m.Pace()
	if !ok {
		return 0, false
	}
	period := FullTickMS * pace
	turn := (EpochMS(wall)/period + 1) * period
	return max(time.UnixMilli(int64(turn)).Sub(wall), 0), true //nolint:gosec // within a beat of wall's own int64 ms
}

// Timing is an instant, and the Beat its ambient loops read at it.
type Timing struct {
	Now  time.Time
	Beat Beat
}

// Timing is now and its Beat.
func (m Motion) Timing(now time.Time) Timing {
	return Timing{Now: now, Beat: m.Beat(now)}
}

// FlashSchedule is when a flash that comes in buckets runs: one run of Phases
// phases a bucket of PeriodMS, each phase PhaseMS, starting at an offset drawn
// per bucket that leaves the run and GapMS of dark after it inside the bucket,
// on a phase boundary so each phase holds whole beats.
type FlashSchedule struct {
	PeriodMS, PhaseMS, Phases, GapMS uint64
}

// PhotosensitivePhaseMinMS is the least any phase of a flash, or the dark
// between, lasts in loop time.
const PhotosensitivePhaseMinMS = 100

// PhotosensitiveFlashesPerSecond is the most flashes WCAG 2.3.1 allows in any
// one second.
const PhotosensitiveFlashesPerSecond = 3

// Floored is s held to the photosensitive floor: each phase and the gap at
// least PhotosensitivePhaseMinMS, and room in each bucket for its run and gap.
// It panics otherwise, so a schedule kept in a package variable fails on start.
func (s FlashSchedule) Floored() FlashSchedule {
	if s.PhaseMS < PhotosensitivePhaseMinMS || s.GapMS < PhotosensitivePhaseMinMS ||
		s.RunMS()+s.GapMS > s.PeriodMS {
		panic("clock: flash schedule below the photosensitive floor")
	}
	return s
}

// RunMS is how long a run's phases last together.
func (s FlashSchedule) RunMS() uint64 { return s.Phases * s.PhaseMS }

// Bucket is the bucket loop time ms falls in.
func (s FlashSchedule) Bucket(ms uint64) uint64 { return ms / s.PeriodMS }

// Starts is how many phase boundaries a run may start a bucket at, leaving the
// run and the gap inside it.
func (s FlashSchedule) Starts() uint64 {
	return (s.PeriodMS-s.RunMS()-s.GapMS)/s.PhaseMS + 1
}

// Start is when bucket's run starts, in loop ms: one of its Starts, picked by
// draw, each alike.
func (s FlashSchedule) Start(bucket, draw uint64) uint64 {
	return bucket*s.PeriodMS + draw%s.Starts()*s.PhaseMS
}

// Phase is which of the run's phases loop time ms is in, its run starting at
// start; false before or after it.
func (s FlashSchedule) Phase(ms, start uint64) (int, bool) {
	if ms < start {
		return 0, false
	}
	i := (ms - start) / s.PhaseMS
	return int(i), i < s.Phases //nolint:gosec // a loop time in phases, far below an int's end
}

// Sample is a level, a share of full, at a wall ms.
type Sample struct {
	MS    uint64
	Level float32
}

// flashMinChange is the least change of a level, as a share of full, that
// counts toward a flash: WCAG's general flash threshold.
const flashMinChange = 0.1

// MostFlashesInASecond is the most flashes in any one second of samples, each
// in time order: a flash is a pair of opposing changes, each at least
// flashMinChange, and a run of changes one way is one change.
func MostFlashesInASecond(samples []Sample) int {
	const secondMS = 1000
	if len(samples) == 0 {
		return 0
	}
	type turn struct {
		ms uint64
		up bool
	}
	settled := samples[0].Level
	var turns []turn
	for _, s := range samples[1:] {
		d := s.Level - settled
		if d < 0 {
			d = -d
		}
		if d < flashMinChange {
			continue
		}
		up := s.Level > settled
		settled = s.Level
		if len(turns) == 0 || turns[len(turns)-1].up != up {
			turns = append(turns, turn{s.MS, up})
		}
	}
	first, most := 0, 0
	for last := range turns {
		for turns[last].ms-turns[first].ms >= secondMS {
			first++
		}
		most = max(most, (last-first+1+1)/2)
	}
	return most
}
