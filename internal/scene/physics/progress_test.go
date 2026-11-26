package physics

import (
	"math"
	"slices"
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/rng"
)

type pt = layout.Point

// physics.rs:421 of_rounds_down.
func TestLegOfRoundsDown(t *testing.T) {
	if LegOf(1, 3) != 333 || LegOf(2, 3) != 666 {
		t.Errorf("1/3 = %d, 2/3 = %d", LegOf(1, 3), LegOf(2, 3))
	}
}

// physics.rs:427 of_is_done_from_the_total_on.
func TestLegOfIsDoneFromTheTotalOn(t *testing.T) {
	for _, c := range [][2]uint64{{3, 3}, {5, 3}, {0, 0}} {
		if got := LegOf(c[0], c[1]); got != LegDone {
			t.Errorf("%d/%d = %d", c[0], c[1], got)
		}
	}
}

// physics.rs:449 of_survives_a_total_the_scale_would_overflow.
func TestLegOfSurvivesATotalTheScaleWouldOverflow(t *testing.T) {
	if LegOf(math.MaxUint64-1, math.MaxUint64) >= LegDone {
		t.Error("overflowed to done")
	}
}

// physics.rs:438 nearest_saturates_what_is_not_a_ratio.
func TestLegNearestSaturatesWhatIsNotARatio(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, c := range []struct {
		name        string
		done, total float32
		want        LegProgress
	}{
		{"NaN", nan, 1, LegZero},
		{"0/0", 0, 0, LegZero},
		{"negative", -1, 4, LegZero},
		{"infinite", inf, 1, LegDone},
		{"x/0", 1, 0, LegDone},
	} {
		if got := LegNearest(c.done, c.total); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// physics.rs:454 segment_pixels_are_every_position_a_walk_lands_on.
func TestSegmentPixelsAreEveryPositionAWalkLandsOn(t *testing.T) {
	for _, l := range [][2]pt{
		{{X: 3, Y: 5}, {X: 6, Y: 7}},
		{{X: 20, Y: 4}, {X: 13, Y: 15}},
		{{X: 8, Y: 8}, {X: 8, Y: 1}},
		{{X: 2, Y: 2}, {X: 2, Y: 2}},
		{{X: 0, Y: 3}, {X: 2500, Y: 4}},
	} {
		var walked []pt
		for s := range uint16(Scale + 1) {
			walked = append(walked, walkingPosition(l[0], l[1], s))
		}
		walked = slices.Compact(walked)
		got := slices.Collect(SegmentPixels(l[0], l[1]))
		if !slices.Equal(got, walked) {
			t.Errorf("%v->%v: got %d pixels, want %d", l[0], l[1], len(got), len(walked))
		}
	}
}

// physics.rs:505 the_walk_stays_inside_its_endpoints (proptest, as 2000 draws).
func TestTheWalkStaysInsideItsEndpoints(t *testing.T) {
	for i := range uint64(2000) {
		d := func(k uint64) int { return int(rng.Draw(i, k) % 65536) }
		from, to := pt{X: d(1), Y: d(2)}, pt{X: d(3), Y: d(4)}
		s := uint16(rng.Draw(i, 5) % (Scale + 1))
		p := walkingPosition(from, to, s)
		if p.X < min(from.X, to.X) || p.X > max(from.X, to.X) ||
			p.Y < min(from.Y, to.Y) || p.Y > max(from.Y, to.Y) {
			t.Fatalf("%v->%v at %d left its box: %v", from, to, s, p)
		}
	}
}

// pathfind/tests.rs:655 octile_cost_is_the_shared_diag_straight_formula.
func TestOctileCostIsTheSharedFormula(t *testing.T) {
	if OctileCost(3, 5) != 62 || OctileCost(3, 5) != OctileCost(5, 3) {
		t.Errorf("(3,5) = %d", OctileCost(3, 5))
	}
	if OctileCost(0, 4) != 40 || OctileCost(4, 4) != 56 {
		t.Errorf("(0,4) = %d, (4,4) = %d", OctileCost(0, 4), OctileCost(4, 4))
	}
	if d := OctileDistance(pt{X: 2, Y: 7}, pt{X: 9, Y: 3}); d != OctileCost(7, 4) || d != 86 {
		t.Errorf("distance %d", d)
	}
}

// walk/tests.rs:22-47 path_len_empty_is_zero, path_len_single_point_is_zero,
// path_len_diagonal_segment, path_len_multi_segment_sums.
func TestOctilePathLen(t *testing.T) {
	for _, c := range []struct {
		path []pt
		want uint32
	}{
		{nil, 0},
		{[]pt{{X: 10, Y: 20}}, 0},
		{[]pt{{}, {X: 3, Y: 3}}, 42},
		{[]pt{{}, {X: 4}, {X: 4, Y: 3}}, 70},
	} {
		if got := OctilePathLen(c.path); got != c.want {
			t.Errorf("%v: %d, want %d", c.path, got, c.want)
		}
	}
}

// pose/tests.rs:1959 on_route_starts_and_ends_where_the_leg_does.
func TestOnRouteStartsAndEndsWhereTheLegDoes(t *testing.T) {
	a, b, c := pt{X: 10, Y: 10}, pt{X: 30, Y: 10}, pt{X: 30, Y: 30}
	path := []pt{a, b, c}
	s := OnRoute(path, LegZero)
	if s.At() != a || walkedOf(s) != 0 {
		t.Errorf("start at %v walked %d", s.At(), walkedOf(s))
	}
	e := OnRoute(path, LegDone)
	if e.From() != b || e.To() != c || e.At() != c || walkedOf(e) != 400 {
		t.Errorf("end %v->%v at %v walked %d", e.From(), e.To(), e.At(), walkedOf(e))
	}
}

// pose/tests.rs:1980 on_route_never_walks_back.
func TestOnRouteNeverWalksBack(t *testing.T) {
	path := []pt{{X: 10, Y: 10}, {X: 30, Y: 10}, {X: 50, Y: 30}, {X: 50, Y: 60}}
	var lastTravelled uint32
	var lastIndex int
	for q := range uint64(65) {
		s := OnRoute(path, LegOf(q, 64))
		idx := slices.Index(path, s.From())
		if idx < 0 {
			t.Fatalf("step %d: segment starts off the route", q)
		}
		if walkedOf(s) < lastTravelled || idx < lastIndex {
			t.Fatalf("step %d: walked back", q)
		}
		lastTravelled, lastIndex = walkedOf(s), idx
	}
}

func TestStraightSegment(t *testing.T) {
	a, b := pt{X: 0, Y: 0}, pt{X: 10, Y: 0}
	s := Straight(a, b, LegOf(1, 2))
	if s.At() != (pt{X: 5}) || walkedOf(s) != 50 || s != Straight(a, b, LegOf(1, 2)) {
		t.Errorf("straight: at %v walked %d", s.At(), walkedOf(s))
	}
}

// walkedOf reads the segment's distance walked behind a name the misspell linter accepts.
func walkedOf(s Segment) uint32 { return s.Travelled() } //nolint:misspell // the name the plan fixes
