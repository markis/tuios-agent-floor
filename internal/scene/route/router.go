// Package route is the office's pathfinding: A* over the layout's coarse
// routing grid, the route cache, and the smoothing that turns a cell path into
// a polyline of open-floor segments. It ports pixtuoid's pathfind module.
package route

import (
	"slices"

	"tuios-office/internal/scene/layout"
)

// MaxSnapRadius is how many rings the start and goal snap probe for a walkable
// coarse cell (pathfind/mod.rs:143 MAX_SNAP_RADIUS).
const MaxSnapRadius = 12

// PathCacheCap is how many routes the cache holds before an insert clears it
// (pathfind/mod.rs:45 PATH_CACHE_CAP, :83-86).
const PathCacheCap = 512

// Router routes a walker over a mask (pathfind/mod.rs:28-37 trait Router).
type Router interface {
	// Route is the polyline that starts at from and ends at to, coming in
	// from aim's side where it can.
	Route(m *layout.Mask, from, to, aim layout.Point) []layout.Point
	// NewLayout drops every cached route and sets the preferred zone.
	NewLayout(zone layout.Bounds)
}

type routeKey struct{ from, to, aim layout.Point }

// AStar is the Router over the coarse grid, with its route cache
// (pathfind/mod.rs:45-96 AStarRouter).
type AStar struct {
	paths     map[routeKey][]layout.Point
	preferred *layout.Bounds
}

// NewAStar is a router with an empty cache and no preferred zone.
func NewAStar() *AStar {
	return &AStar{paths: make(map[routeKey][]layout.Point)}
}

// len is the number of cached routes (pathfind/mod.rs:61-65).
func (r *AStar) len() int { return len(r.paths) }

// Route is cached by (from, to, aim). Only a new layout changes a pair's route,
// so a pair the layout cannot route caches its straight line like any route
// (pathfind/mod.rs:75-88).
func (r *AStar) Route(m *layout.Mask, from, to, aim layout.Point) []layout.Point {
	key := routeKey{from, to, aim}
	if p, ok := r.paths[key]; ok {
		return slices.Clone(p)
	}
	path, ok := FindPath(m, r.preferred, from, to, aim)
	if !ok {
		path = []layout.Point{from, to}
	}
	r.paths[key] = slices.Clone(path)
	if len(r.paths) > PathCacheCap {
		clear(r.paths)
	}
	return path
}

// NewLayout clears the cache, which was routed over the last layout's mask, and
// keeps zone as the preferred one (pathfind/mod.rs:90-95).
func (r *AStar) NewLayout(zone layout.Bounds) {
	clear(r.paths)
	r.preferred = &zone
}
