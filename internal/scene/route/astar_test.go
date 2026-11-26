package route

import (
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
)

type pt = layout.Point

func openMask(w, h int) *layout.Mask {
	return layout.NewMaskBuilder(w, h, layout.Bounds{W: w, H: h}).Freeze()
}

func l160(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(layout.Full(160, 200), new(4), 0)
	if !ok {
		t.Fatal("160x200 must lay out")
	}
	return s
}

// offsetField is an open mask whose coarse grid tiles from a corner off the
// canvas's, off the cell pitch on both axes (pathfind/tests.rs:430 offset_field).
func offsetField() *layout.Mask {
	return layout.NewMaskBuilder(64, 64, layout.Bounds{X: 5, Y: 3, W: 48, H: 48}).Freeze()
}

// Replaces pathfind/tests.rs's heap-order test: the order is a fixed total one
// (controller ruling), not Rust's BinaryHeap pop order.
func TestTiesPopInInsertionOrder(t *testing.T) {
	var h openSet
	for x := range 4 {
		h.push(node{f: 5, g: 1, cell: layout.Cell{X: x}})
	}
	for want := range 4 {
		n, ok := h.pop()
		if !ok || n.cell.X != want {
			t.Fatalf("pop %d gave %+v ok=%v", want, n, ok)
		}
	}
	if _, ok := h.pop(); ok {
		t.Error("an empty set popped a node")
	}

	// Lower f first, then equal f and lower g, whatever the push order.
	h = openSet{}
	h.push(node{f: 5, g: 3, cell: layout.Cell{X: 0}})
	h.push(node{f: 5, g: 1, cell: layout.Cell{X: 1}})
	h.push(node{f: 4, g: 4, cell: layout.Cell{X: 2}})
	h.push(node{f: 5, g: 2, cell: layout.Cell{X: 3}})
	for i, want := range []int{2, 1, 3, 0} {
		if n, _ := h.pop(); n.cell.X != want {
			t.Errorf("pop %d gave cell %d, want %d", i, n.cell.X, want)
		}
	}
}

// pathfind/tests.rs:10 straight_line_when_unobstructed.
func TestAStraightLineWhenUnobstructed(t *testing.T) {
	l := l160(t)
	from := pt{X: l.Corridor.X + 10, Y: l.Corridor.Y + 2}
	to := pt{X: l.Corridor.X + 60, Y: l.Corridor.Y + 2}
	path, ok := FindPath(l.Walkable, nil, from, to, to)
	if !ok || len(path) < 2 || path[0] != from || path[len(path)-1] != to {
		t.Errorf("path %v ok=%v", path, ok)
	}
}

// pathfind/tests.rs:69 routes_around_meeting_room_wall.
func TestRoutesAroundTheMeetingRoomWall(t *testing.T) {
	l := l160(t)
	var pantry pt
	found := false
	for _, w := range l.Waypoints {
		if w.Kind == layout.PantryWaypoint {
			pantry, found = w.Pos, true
			break
		}
	}
	if !found {
		t.Fatal("no pantry waypoint")
	}
	path, ok := FindPath(l.Walkable, nil, l.HomeDesks[0].At, pantry, pantry)
	if !ok || len(path) < 3 {
		t.Errorf("expected a routed path, got %v ok=%v", path, ok)
	}
}

// pathfind/tests.rs:83 vertical_wall_is_impassable_except_through_the_door.
func TestAVerticalWallIsImpassableExceptThroughTheDoor(t *testing.T) {
	l := l160(t)
	var wall layout.WallSegment
	found := false
	for _, w := range l.RoomWalls {
		if w.Axis == layout.Vertical {
			wall, found = w, true
			break
		}
	}
	if !found {
		t.Fatal("layout has no vertical wall")
	}
	y := wall.Start + 3
	from, to := pt{X: wall.Line - 12, Y: y}, pt{X: wall.Line + 12, Y: y}
	path, ok := FindPath(l.Walkable, nil, from, to, to)
	if !ok {
		t.Fatal("rooms stay connected through the door gap")
	}
	direct, routed := physics.OctileDistance(from, to), physics.OctilePathLen(path)
	if routed <= direct*2 {
		t.Errorf("expected a detour (routed %d vs direct %d): %v", routed, direct, path)
	}
}

type wanderCase struct{ w, h int }

var sweepSizes = []wanderCase{{96, 70}, {128, 80}, {160, 120}, {192, 160}, {240, 160}}

// pathfind/tests.rs:128 every_wander_waypoint_is_routable_on_the_coarse_grid.
func TestEveryWanderWaypointIsRoutableOnTheCoarseGrid(t *testing.T) {
	for _, c := range sweepSizes {
		for seed := range uint64(5) {
			l, ok := layout.Compute(layout.Full(c.w, c.h), new(layout.ClassicOfficeDesks), seed)
			if !ok {
				continue
			}
			for _, wp := range l.Waypoints {
				if _, ok := FindPath(l.Walkable, nil, l.DoorThreshold, wp.Pos, wp.Pos); !ok {
					t.Errorf("seed %d %dx%d: %v at %v is unreachable", seed, c.w, c.h, wp.Kind, wp.Pos)
				}
			}
		}
	}
}

// pathfind/tests.rs:162 every_approach_point_is_routable_from_its_home_desk.
func TestEveryApproachPointIsRoutableFromItsHomeDesk(t *testing.T) {
	for _, c := range sweepSizes {
		for seed := range uint64(5) {
			l, ok := layout.Compute(layout.Full(c.w, c.h), new(layout.ClassicOfficeDesks), seed)
			if !ok {
				continue
			}
			for _, desk := range l.HomeDesks {
				for _, wp := range l.Waypoints {
					a := l.ApproachPoint(wp.Kind.Kind(), wp.Pos, desk.At, wp.Facing)
					if a == wp.Pos {
						continue
					}
					if _, ok := FindPath(l.Walkable, nil, desk.At, a, a); !ok {
						t.Errorf("%dx%d seed %d: %v approach %v unroutable from desk %v", c.w, c.h, seed, wp.Kind, a, desk.At)
					}
				}
			}
		}
	}
}

// pathfind/tests.rs:211 reachset_never_claims_an_unroutable_cell.
func TestTheReachSetNeverClaimsAnUnroutableCell(t *testing.T) {
	for _, c := range []wanderCase{{160, 120}, {200, 80}, {96, 70}} {
		for seed := range uint64(3) {
			l, ok := layout.Compute(layout.Full(c.w, c.h), new(layout.ClassicOfficeDesks), seed)
			if !ok {
				continue
			}
			for y := 0; y < l.BufH; y += 8 {
				for x := 0; x < l.BufW; x += 8 {
					p := pt{X: x, Y: y}
					if !l.Reachable.Reaches(p) {
						continue
					}
					if _, ok := FindPath(l.Walkable, nil, l.DoorThreshold, p, p); !ok {
						t.Errorf("%dx%d seed %d: reach set claims %v but it does not route", c.w, c.h, seed, p)
					}
				}
			}
		}
	}
}

// pathfind/tests.rs:411 heuristic_straight_horizontal, :416 heuristic_diagonal_uses_octile.
func TestHeuristic(t *testing.T) {
	if got := heuristic(layout.Cell{X: 5, Y: 5}, layout.Cell{X: 8, Y: 5}); got != 30 {
		t.Errorf("straight = %d, want 30", got)
	}
	if got := heuristic(layout.Cell{}, layout.Cell{X: 2, Y: 2}); got != 28 {
		t.Errorf("diagonal = %d, want 28", got)
	}
}

// pathfind/tests.rs:480 cell_in_zone_false_when_none, :489, :515 and :533.
func TestCellInZone(t *testing.T) {
	f := offsetField()
	cell := func(x, y int) layout.Cell { return layout.Cell{X: x, Y: y} }
	if cellInZone(f, nil, cell(5, 5)) {
		t.Error("a nil zone holds a cell")
	}
	zx := layout.Bounds{W: layout.CellCenter(f, 2, 1).X, H: 40}
	if cellInZone(f, &zx, cell(2, 1)) {
		t.Error("the far x edge is exclusive")
	}
	zy := layout.Bounds{W: 40, H: layout.CellCenter(f, 1, 2).Y}
	if cellInZone(f, &zy, cell(1, 2)) {
		t.Error("the far y edge is exclusive")
	}
	in := layout.CellCenter(f, 1, 1)
	one := layout.Bounds{W: in.X + 1, H: in.Y + 1}
	if cellInZone(f, &one, cell(20, 1)) || cellInZone(f, &one, cell(1, 20)) {
		t.Error("outside on one axis only is outside")
	}
	near := layout.Bounds{X: in.X, Y: in.Y, W: 40, H: 40}
	if !cellInZone(f, &near, cell(1, 1)) {
		t.Error("the near edges are inclusive")
	}
}

// pathfind/tests.rs:546 find_path_returns_none_when_target_completely_surrounded.
func TestFindPathFailsWhenTheTargetIsSurrounded(t *testing.T) {
	b := layout.NewMaskBuilder(200, 200, layout.Bounds{W: 200, H: 200})
	b.MarkBlocked(48, 48, 104, 104, 0)
	to := pt{X: 100, Y: 100}
	if path, ok := FindPath(b.Freeze(), nil, pt{X: 4, Y: 4}, to, to); ok {
		t.Errorf("a surrounded target routed: %v", path)
	}
}

// pathfind/tests.rs:594 degenerate_grid_returns_fallbacks.
func TestADegenerateGridFallsBack(t *testing.T) {
	m := openMask(3, 3)
	a, b := pt{}, pt{X: 2, Y: 2}
	path, ok := FindPath(m, nil, a, b, b)
	if !ok || len(path) != 2 || path[0] != a || path[1] != b {
		t.Errorf("got %v ok=%v", path, ok)
	}
	if PointInWalkableCell(m, a) {
		t.Error("a degenerate grid has a walkable cell")
	}
}

// pathfind/tests.rs:636 find_path_none_when_two_regions_split_by_a_full_wall.
func TestFindPathFailsAcrossAFullWall(t *testing.T) {
	b := layout.NewMaskBuilder(80, 40, layout.Bounds{W: 80, H: 40})
	b.MarkBlocked(36, 0, 8, 40, 0)
	m := b.Freeze()
	from, to := pt{X: 10, Y: 20}, pt{X: 70, Y: 20}
	if !PointInWalkableCell(m, from) || !PointInWalkableCell(m, to) {
		t.Fatal("premise: both ends stand in walkable cells")
	}
	if path, ok := FindPath(m, nil, from, to, to); ok {
		t.Errorf("routed across a full wall: %v", path)
	}
}

// pathfind/tests.rs:737 a_route_through_a_one_pixel_gap_stays_on_open_floor.
func TestARouteThroughAOnePixelGapStaysOnOpenFloor(t *testing.T) {
	l, ok := layout.Compute(layout.Full(127, 45), nil, 0)
	if !ok {
		t.Fatal("127x45 must lay out")
	}
	from, to := pt{X: 55, Y: 31}, pt{X: 33, Y: 39}
	path, ok := FindPath(l.Walkable, nil, from, to, to)
	if !ok {
		t.Fatal("must route")
	}
	for i := 0; i+1 < len(path); i++ {
		for p := range physics.SegmentPixels(path[i], path[i+1]) {
			if !l.Walkable.Walkable(p.X, p.Y) {
				t.Errorf("segment %v-%v crosses blocked %v: %v", path[i], path[i+1], p, path)
			}
		}
	}
}

// pathfind/tests.rs:753 a_route_comes_in_toward_its_aim_only_where_its_end_stays_on_open_floor.
func TestARouteComesInTowardItsAimOnlyWhereItsEndStaysOnOpenFloor(t *testing.T) {
	from, to, aim := pt{X: 2, Y: 30}, pt{X: 30, Y: 30}, pt{X: 30, Y: 50}
	open := openMask(64, 64)
	r := NewAStar()
	aimed := r.Route(open, from, to, aim)
	plain := r.Route(open, from, to, to)
	if aimed[len(aimed)-1] != to {
		t.Errorf("aimed route ends %v", aimed)
	}
	if !slicesAnyBelow(aimed, to.Y) {
		t.Errorf("the way in comes from the aim's side: %v", aimed)
	}
	if len(plain) != 2 || plain[0] != from || plain[1] != to {
		t.Errorf("plain leg = %v", plain)
	}

	b := layout.NewMaskBuilder(64, 64, layout.Bounds{W: 64, H: 64})
	b.MarkBlocked(16, 36, 32, 8, 0)
	walled := b.Freeze()
	withAim, _ := FindPath(walled, nil, from, to, aim)
	without, _ := FindPath(walled, nil, from, to, to)
	if !samePath(withAim, without) {
		t.Errorf("an aim across a wall routed %v, plain %v", withAim, without)
	}
}

// pathfind/tests.rs:784 an_aim_a_wall_rings_off_from_the_router_routes_as_the_plain_leg.
func TestAnAimAWallRingsOffRoutesAsThePlainLeg(t *testing.T) {
	from, to, aim := pt{X: 2, Y: 30}, pt{X: 30, Y: 30}, pt{X: 30, Y: 50}
	b := layout.NewMaskBuilder(64, 64, layout.Bounds{W: 64, H: 64})
	for _, r := range [][4]int{{24, 44, 6, 4}, {31, 44, 5, 4}, {24, 48, 4, 8}, {32, 48, 4, 8}, {24, 52, 12, 4}} {
		b.MarkBlocked(r[0], r[1], r[2], r[3], 0)
	}
	ring := b.Freeze()
	plain, ok := FindPath(ring, nil, from, to, to)
	if !ok {
		t.Fatal("premise: to routes")
	}
	aimed, _ := FindPath(ring, nil, from, to, aim)
	if !samePath(aimed, plain) {
		t.Errorf("a wall ringing the aim's cell off: %v vs %v", aimed, plain)
	}
}

func slicesAnyBelow(path []pt, y int) bool {
	for _, p := range path {
		if p.Y > y {
			return true
		}
	}
	return false
}

func samePath(a, b []pt) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
