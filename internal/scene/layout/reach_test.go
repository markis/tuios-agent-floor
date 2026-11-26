package layout

import "testing"

func TestOpenFieldReachesEverywhere(t *testing.T) {
	m := newOpen(64, 64).Freeze()
	r := ReachFromMask(m, Point{4, 4})
	for _, p := range []Point{{4, 4}, {60, 60}, {32, 8}, {0, 32}, {32, 0}} {
		if !r.Reaches(p) {
			t.Errorf("%v must be reachable", p)
		}
	}
}

func TestWalledPocketIsUnreachableButMainIsReachable(t *testing.T) {
	b := newOpen(64, 64)
	b.MarkBlocked(28, 0, 8, 64, 0)
	r := ReachFromMask(b.Freeze(), Point{8, 32})
	if !r.Reaches(Point{8, 32}) || !r.Reaches(Point{20, 50}) {
		t.Error("seed side reachable")
	}
	if r.Reaches(Point{50, 32}) {
		t.Error("walled-off pocket must be unreachable")
	}
}

func TestBlockedSeedSnapsIntoTheComponent(t *testing.T) {
	b := newOpen(64, 64)
	b.MarkBlocked(30, 0, 4, 64, 0)
	r := ReachFromMask(b.Freeze(), Point{31, 32}) // on the wall
	if !r.Reaches(Point{8, 32}) && !r.Reaches(Point{56, 32}) {
		t.Error("a blocked seed must snap into SOME component, not vanish")
	}
}

func TestSeedInFullyBlockedPocketSnapsToNothing(t *testing.T) {
	// The blocked pocket must extend at least SeedSnapCells+1 coarse cells past
	// the seed cell in every direction, so every cell the snap scan probes is
	// blocked and Snap returns nothing.
	b := newOpen(64, 64)
	b.MarkBlocked(0, 0, 40, 40, 0)
	r := ReachFromMask(b.Freeze(), Point{8, 8})
	if r.Reaches(Point{8, 8}) {
		t.Error("seed cell is blocked")
	}
	if r.Reaches(Point{50, 50}) {
		t.Error("open area never seeded")
	}
	for cy := range r.grid.H() {
		for cx := range r.grid.W() {
			if r.Reaches(Point{cx * CoarseCellSize, cy * CoarseCellSize}) {
				t.Fatalf("no-snap seed must yield an all-unreachable set, cell (%d, %d) is reachable", cx, cy)
			}
		}
	}
}

func TestCornerSeedRingScanHandlesNegativeCoords(t *testing.T) {
	// The seed's cell is at the grid corner, so the snap ring scan walks to
	// negative cell coords before finding a walkable cell a few rings out.
	b := newOpen(64, 64)
	b.MarkBlocked(0, 0, 8, 8, 0)
	r := ReachFromMask(b.Freeze(), Point{1, 1}) // cell (0,0)
	if !r.Reaches(Point{40, 40}) {
		t.Error("a corner-blocked seed must snap into the open field")
	}
}

func TestSubCellMaskYieldsEmptyReachset(t *testing.T) {
	// Width 3 is narrower than CoarseCellSize, so the cell width collapses to 0.
	r := ReachFromMask(newOpen(3, 64).Freeze(), Point{0, 0})
	if r.Reaches(Point{0, 0}) {
		t.Error("nothing is reachable")
	}
	if r.grid.W() != 0 {
		t.Errorf("degenerate mask has a 0-width cell grid, got %d", r.grid.W())
	}
}

func TestReachesIsFalseOutOfBounds(t *testing.T) {
	r := ReachFromMask(newOpen(64, 64).Freeze(), Point{4, 4})
	if r.Reaches(Point{9999, 9999}) {
		t.Error("OOB cell must be unreachable")
	}
}
