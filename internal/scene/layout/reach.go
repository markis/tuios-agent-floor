package layout

import "tuios-agent-floor/internal/scene/pix"

// seedSnapCells is how far (in coarse cells) to snap a blocked seed to the
// nearest walkable coarse cell, mirroring the router's start-snap so a seed
// sitting on a blocked pixel (a door on a wall edge, a desk) still lands in
// the right component.
const seedSnapCells = 3

// ReachSet is the set of coarse cells reachable (by CoarseGraph.Neighbors
// steps) from a seed: the agent's connected walkable component. Built once per
// layout from a known in-component seed (the door, or a home desk).
type ReachSet struct {
	// grid is coarse-cell reachability over the mask's CellDims.
	grid *pix.Grid[bool]
	// origin is the mask's GridOrigin.
	origin Point
}

// ReachFromMask is the coarse BFS over Neighbors from seed's cell, snapped to
// the nearest walkable cell when seed lands on a blocked one. An
// empty or degenerate mask yields an all-unreachable set.
func ReachFromMask(m *Mask, seed Point) *ReachSet {
	dims := CellDims(m)
	cellW, cellH := dims.W, dims.H
	origin := GridOrigin(m)
	grid := pix.NewGrid(cellW, cellH, false)
	r := &ReachSet{grid: grid, origin: origin}
	if cellW == 0 || cellH == 0 {
		return r
	}
	start, ok := Snap(m, SnapCell(m, seed), cellW, cellH, seedSnapCells)
	if !ok {
		return r
	}
	grid.Set(start.X, start.Y, true)
	queue := []Cell{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, n := range m.coarse.Neighbors(c) {
			if !getOr(grid, n.Cell.X, n.Cell.Y, false) {
				grid.Set(n.Cell.X, n.Cell.Y, true)
				queue = append(queue, n.Cell)
			}
		}
	}
	return r
}

// Reaches reports whether the coarse cell containing pixel p is in the
// reachable component; out of bounds or blocked is false.
//
// It is conservative at cell boundaries (a walkable pixel in a coarse cell
// whose largest walk piece is under coarseCellWalkableMin reads unreachable),
// but never a false positive: Reaches(p) implies A* can route to p.
func (r *ReachSet) Reaches(p Point) bool {
	c, ok := CellHolding(r.origin, p)
	return ok && getOr(r.grid, c.X, c.Y, false)
}
