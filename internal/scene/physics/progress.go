package physics

import (
	"iter"
	"math"
	"math/bits"

	"tuios-office/internal/scene/layout"
)

// Scale is the number of steps from one end of a leg, or of a segment, to the
// other (physics.rs:216 SCALE).
const Scale = 1000

// LegProgress is how far along a walk leg, from LegZero to LegDone: the whole
// walk one profile times (physics.rs:233 LegProgress).
type LegProgress uint16

// The ends of a leg (physics.rs:240-241).
const (
	LegZero LegProgress = 0
	LegDone LegProgress = Scale
)

// steps is done of total in steps, rounded down; all of them from done >= total
// on, a zero total included (physics.rs:221-227).
func steps(done, total uint64) uint16 {
	if done >= total {
		return Scale
	}
	// done < total, so the high word is below total and the quotient below Scale.
	hi, lo := bits.Mul64(done, Scale)
	q, _ := bits.Div64(hi, lo, total)
	return uint16(q) //nolint:gosec // q < Scale: done < total keeps the quotient below Scale
}

// LegOf is done of total as a LegProgress, rounded down (physics.rs:246 of).
func LegOf(done, total uint64) LegProgress { return LegProgress(steps(done, total)) }

// LegNearest is done of total to the nearest step (physics.rs:252-254): a ratio
// below zero or NaN (0/0 too) is LegZero, one past one or infinite is LegDone.
func LegNearest(done, total float32) LegProgress {
	r := math.Round(float64(float32(float32(Scale)*done) / total))
	switch {
	case r != r || r <= 0:
		return LegZero
	case r >= Scale:
		return LegDone
	}
	return LegProgress(r)
}

// walkingPosition is the linear interpolation along from -> to at t of Scale,
// per axis, with Go's integer division truncating toward zero as the
// reference's does (physics.rs:280-288).
func walkingPosition(from, to layout.Point, t uint16) layout.Point {
	return layout.Point{
		X: from.X + (to.X-from.X)*int(t)/Scale,
		Y: from.Y + (to.Y-from.Y)*int(t)/Scale,
	}
}

// axisSteps yields, for one axis offset d, the progress at which that axis's
// truncated offset steps: ceil(k*Scale/d) for k in 1..=d (physics.rs:296-300).
type axisSteps struct{ k, d int }

func (a *axisSteps) peek() (int, bool) {
	if a.k > a.d {
		return 0, false
	}
	return (a.k*Scale + a.d - 1) / a.d, true
}

// advance drops every step at or before t.
func (a *axisSteps) advance(t int) {
	for {
		if s, ok := a.peek(); !ok || s > t {
			return
		}
		a.k++
	}
}

// SegmentPixels yields every pixel walkingPosition lands on along from -> to,
// in walk order, each once: the progress values where either axis's truncated
// offset steps (physics.rs:292-314). It is lazy, so a caller can stop early.
func SegmentPixels(from, to layout.Point) iter.Seq[layout.Point] {
	return func(yield func(layout.Point) bool) {
		xs := axisSteps{k: 1, d: abs(to.X - from.X)}
		ys := axisSteps{k: 1, d: abs(to.Y - from.Y)}
		t := 0
		for {
			xs.advance(t)
			ys.advance(t)
			if !yield(walkingPosition(from, to, uint16(t))) {
				return
			}
			sx, okx := xs.peek()
			sy, oky := ys.peek()
			switch {
			case okx && oky:
				t = min(sx, sy)
			case okx:
				t = sx
			case oky:
				t = sy
			default:
				return
			}
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// distanceAt is the distance t along a leg length long, rounded down
// (physics.rs:318-321).
func distanceAt(t LegProgress, length uint32) uint32 {
	return uint32(uint64(t) * uint64(length) / Scale) //nolint:gosec // t <= Scale, so the result is at most length
}

// The octile step costs: integers, so A* needs no floats (physics.rs:326-327).
const (
	OctileStraightCost uint32 = 10
	OctileDiagonalCost uint32 = 14
)

// OctileCost is the octile distance for deltas (dx, dy): the one formula the
// A* heuristic and OctileDistance share (physics.rs:331-333).
func OctileCost(dx, dy uint32) uint32 {
	return OctileDiagonalCost*min(dx, dy) + OctileStraightCost*(max(dx, dy)-min(dx, dy))
}

// OctileDistance is the octile distance between two pixels (physics.rs:335-339).
func OctileDistance(a, b layout.Point) uint32 {
	return OctileCost(uint32(abs(a.X-b.X)), uint32(abs(a.Y-b.Y))) //nolint:gosec // layout pixels are far below 2^32
}

// OctilePathLen is the octile length of a polyline; 0 below two points
// (physics.rs:343-348).
func OctilePathLen(path []layout.Point) uint32 {
	var sum uint32
	for i := 1; i < len(path); i++ {
		sum += OctileDistance(path[i-1], path[i])
	}
	return sum
}

// Segment is where a walker is on a polyline: the segment it is on and how far
// through it, by cumulative octile distance (physics.rs:359-376). Only Straight
// and OnRoute build one.
type Segment struct {
	from, to layout.Point
	progress uint16
	walked   uint32
}

// Straight is the segment a leg is drawn on when no route bends it: the one
// between its own ends (physics.rs:368-375).
func Straight(from, to layout.Point, t LegProgress) Segment {
	return Segment{
		from:     from,
		to:       to,
		progress: uint16(t),
		walked:   distanceAt(t, OctileDistance(from, to)),
	}
}

// OnRoute is t of the whole leg along path (two or more points), its last
// segment taking the end (physics.rs:379-396).
func OnRoute(path []layout.Point, t LegProgress) Segment {
	walked := distanceAt(t, OctilePathLen(path))
	var acc uint32
	i := 0
	for i+2 < len(path) && acc+OctileDistance(path[i], path[i+1]) < walked {
		acc += OctileDistance(path[i], path[i+1])
		i++
	}
	from, to := path[i], path[i+1]
	return Segment{
		from:     from,
		to:       to,
		progress: steps(uint64(walked-acc), uint64(OctileDistance(from, to))),
		walked:   walked,
	}
}

// At is the point the walker stands on (physics.rs:399-401).
func (s Segment) At() layout.Point { return walkingPosition(s.from, s.to, s.progress) }

// From is the segment's start.
func (s Segment) From() layout.Point { return s.from }

// To is the segment's end.
func (s Segment) To() layout.Point { return s.to }

// The method named by the plan: how far into the whole leg the walker is, in octile units.
func (s Segment) Travelled() uint32 { return s.walked } //nolint:misspell // the name the plan fixes; the reference's is travelled
