package route

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

// pathfind/tests.rs:318 router_serves_the_cached_path_instead_of_re_running_astar.
func TestTheRouterServesTheCachedPath(t *testing.T) {
	l := l160(t)
	r := NewAStar()
	from, to := pt{X: 30, Y: 80}, pt{X: 30, Y: 120}
	first := r.Route(l.Walkable, from, to, to)
	if len(first) <= 2 {
		t.Fatalf("the fixture must corner, else a hit equals the fallback: %v", first)
	}
	w, h := l.Walkable.Width(), l.Walkable.Height()
	b := layout.NewMaskBuilder(w, h, l.Walkable.Routed())
	b.MarkBlocked(0, 0, w, h, 0)
	if second := r.Route(b.Freeze(), from, to, to); !samePath(second, first) {
		t.Errorf("a repeat leg re-routed: %v vs %v", second, first)
	}
}

// pathfind/tests.rs:341 path_cache_is_bounded_and_still_routes_after_the_clear.
func TestThePathCacheIsBoundedAndStillRoutesAfterTheClear(t *testing.T) {
	m := openMask(400, 400)
	r := NewAStar()
	from := pt{X: 10, Y: 50}
	for i := range PathCacheCap + 100 {
		to := pt{X: 8 + i%90*4, Y: 8 + i/90*4}
		r.Route(m, from, to, to)
		if cached(r) > PathCacheCap {
			t.Fatalf("%d entries after %d routes", cached(r), i+1)
		}
	}
	to := pt{X: 90, Y: 50}
	if got := r.Route(m, from, to, to); len(got) != 2 || got[0] != from || got[1] != to {
		t.Errorf("post-clear route = %v", got)
	}
}

func TestNewLayoutClearsTheCacheAndKeepsTheZone(t *testing.T) {
	m := openMask(64, 64)
	r := NewAStar()
	from, to := pt{X: 2, Y: 2}, pt{X: 50, Y: 50}
	r.Route(m, from, to, to)
	if cached(r) != 1 {
		t.Fatalf("cache holds %d", cached(r))
	}
	zone := layout.Bounds{X: 4, Y: 4, W: 20, H: 20}
	r.NewLayout(zone)
	if cached(r) != 0 {
		t.Errorf("NewLayout left %d routes", cached(r))
	}
	if r.preferred == nil || *r.preferred != zone {
		t.Errorf("zone = %v", r.preferred)
	}
}

func TestRouteFallsBackToTheStraightLineAndCachesIt(t *testing.T) {
	b := layout.NewMaskBuilder(80, 40, layout.Bounds{W: 80, H: 40})
	b.MarkBlocked(36, 0, 8, 40, 0)
	r := NewAStar()
	from, to := pt{X: 10, Y: 20}, pt{X: 70, Y: 20}
	for range 2 {
		if got := r.Route(b.Freeze(), from, to, to); len(got) != 2 || got[0] != from || got[1] != to {
			t.Errorf("fallback = %v", got)
		}
	}
	if cached(r) != 1 {
		t.Errorf("cache holds %d", cached(r))
	}
}

// Route hands out copies, so a caller's edits never poison the cache.
func TestRouteReturnsACopy(t *testing.T) {
	m := openMask(64, 64)
	r := NewAStar()
	from, to := pt{X: 2, Y: 2}, pt{X: 50, Y: 50}
	r.Route(m, from, to, to)[0] = pt{X: 99, Y: 99}
	if got := r.Route(m, from, to, to); got[0] != from {
		t.Errorf("cache was edited: %v", got)
	}
}

// pathfind/tests.rs:374 snap_to_walkable_returns_cell_when_already_walkable.
func TestSnapReturnsACellAlreadyWalkable(t *testing.T) {
	l := l160(t)
	m := l.Walkable
	dims := layout.CellDims(m)
	c := l.Corridor
	cell, ok := layout.CellHolding(layout.GridOrigin(m), pt{X: c.X + c.W/2, Y: c.Y + c.H/2})
	if !ok {
		t.Fatal("the corridor is off the grid")
	}
	if got, ok := layout.Snap(m, cell, dims.W, dims.H, MaxSnapRadius); !ok || got != cell {
		t.Errorf("snap = %v ok=%v, want %v", got, ok, cell)
	}
}

// pathfind/tests.rs:389 snap_to_walkable_finds_nearby_cell_when_blocked.
func TestSnapFindsANearbyCellWhenBlocked(t *testing.T) {
	l := l160(t)
	m := l.Walkable
	dims := layout.CellDims(m)
	origin := layout.GridOrigin(m)
	wall, ok := layout.CellHolding(origin, pt{X: origin.X, Y: l.WallBandH() - 1})
	if !ok || layout.CellWalkable(m, wall.X, wall.Y) {
		t.Fatalf("premise: the wall-band cell %v must be blocked", wall)
	}
	if got, ok := layout.Snap(m, wall, dims.W, dims.H, MaxSnapRadius); !ok || got == wall {
		t.Errorf("snap = %v ok=%v", got, ok)
	}
}

// pathfind/tests.rs:611 snap_to_walkable_skips_out_of_bounds_corner_*.
func TestSnapSkipsOutOfBoundsCornerNeighbours(t *testing.T) {
	b := layout.NewMaskBuilder(40, 40, layout.Bounds{W: 40, H: 40})
	dims := layout.CellDims(b.Freeze())
	b.MarkBlocked((dims.W-1)*layout.CoarseCellSize, (dims.H-1)*layout.CoarseCellSize, layout.CoarseCellSize, layout.CoarseCellSize, 0)
	m := b.Freeze()
	if _, ok := layout.Snap(m, layout.Cell{X: dims.W - 1, Y: dims.H - 1}, dims.W, dims.H, MaxSnapRadius); !ok {
		t.Error("snap from the corner found no interior cell")
	}
}

// cached is the number of routes r holds.
func cached(r *AStar) int { return len(r.paths) }
