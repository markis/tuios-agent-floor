package route

import (
	"math"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
)

// Preferred-zone discount: a step into a cell in the zone costs 7/10 of its
// base, a bias and not a constraint (pathfind/mod.rs:186-187).
const (
	zoneCostNum = 7
	zoneCostDen = 10
)

// node is an open-set entry. seq is the order it was pushed in; it settles the
// ties f and g leave (a fixed total order, not Rust's BinaryHeap pop order).
type node struct {
	f, g uint32
	cell layout.Cell
	seq  uint64
}

func (a node) before(b node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	if a.g != b.g {
		return a.g < b.g
	}
	return a.seq < b.seq
}

// openSet is a binary min-heap of nodes: smallest f, then smallest g, then the
// earliest pushed (pathfind/mod.rs:98-115 orders by f then g).
type openSet struct {
	nodes []node
	next  uint64
}

func (h *openSet) push(n node) {
	n.seq = h.next
	h.next++
	h.nodes = append(h.nodes, n)
	i := len(h.nodes) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !h.nodes[i].before(h.nodes[parent]) {
			break
		}
		h.nodes[i], h.nodes[parent] = h.nodes[parent], h.nodes[i]
		i = parent
	}
}

func (h *openSet) pop() (node, bool) {
	n := len(h.nodes)
	if n == 0 {
		return node{}, false
	}
	top := h.nodes[0]
	h.nodes[0] = h.nodes[n-1]
	h.nodes = h.nodes[:n-1]
	n--
	i := 0
	for {
		l, r, least := 2*i+1, 2*i+2, i
		if l < n && h.nodes[l].before(h.nodes[least]) {
			least = l
		}
		if r < n && h.nodes[r].before(h.nodes[least]) {
			least = r
		}
		if least == i {
			break
		}
		h.nodes[i], h.nodes[least] = h.nodes[least], h.nodes[i]
		i = least
	}
	return top, true
}

// heuristic ignores the preferred-zone discount, so a zone-biased route is not
// guaranteed shortest (pathfind/mod.rs:118-122).
func heuristic(a, b layout.Cell) uint32 {
	return physics.OctileDistance(layout.Point(a), layout.Point(b))
}

// cellInZone is whether the center of cell c lies in zone; false without a zone
// (pathfind/mod.rs:125-130).
func cellInZone(m *layout.Mask, zone *layout.Bounds, c layout.Cell) bool {
	return zone != nil && zone.Contains(layout.CellCenter(m, c.X, c.Y))
}

// FindPath runs A* on the mask's coarse grid and smooths the result to a
// polyline between its two endpoints (pathfind/mod.rs:150-173). It is false when
// the start or the goal has no walkable cell in snap range or no route joins
// them; a grid with no cells is the straight line (:157-159).
func FindPath(m *layout.Mask, preferred *layout.Bounds, from, to, aim layout.Point) ([]layout.Point, bool) {
	dims := layout.CellDims(m)
	if dims.W == 0 || dims.H == 0 {
		return []layout.Point{from, to}, true
	}
	cellNear := func(p layout.Point) (layout.Cell, bool) {
		return layout.Snap(m, layout.SnapCell(m, p), dims.W, dims.H, MaxSnapRadius)
	}
	start, ok := cellNear(from)
	if !ok {
		return nil, false
	}
	// aim's cell stands in for to's own only where A* reaches it and the last
	// step, from that cell's anchor to to, stays on open floor.
	aimed, aimedOK := cellNear(aim)
	if aimedOK {
		a := layout.CellAnchor(m, aimed.X, aimed.Y)
		aimedOK = segmentClear(m, a, to)
	}
	if aimedOK {
		if via, found := aStar(m, preferred, start, aimed); found {
			return reconstruct(m, via, dims.W, aimed, from, to), true
		}
	}
	goal, ok := cellNear(to)
	if !ok || (aimedOK && goal == aimed) {
		return nil, false // aimed's search just failed
	}
	cameFrom, ok := aStar(m, preferred, start, goal)
	if !ok {
		return nil, false
	}
	return reconstruct(m, cameFrom, dims.W, goal, from, to), true
}

// aStar is the cell each cell on the way from start to goal was reached from,
// as an index y*width+x (-1 for none), or false when goal is out of reach
// (pathfind/mod.rs:179-232). Cells whose center is in preferred step cheaper.
func aStar(m *layout.Mask, preferred *layout.Bounds, start, goal layout.Cell) ([]int, bool) {
	dims := layout.CellDims(m)
	cameFrom := make([]int, dims.W*dims.H)
	g := make([]uint32, dims.W*dims.H)
	for i := range cameFrom {
		cameFrom[i], g[i] = -1, math.MaxUint32
	}
	idx := func(c layout.Cell) int { return c.Y*dims.W + c.X }
	g[idx(start)] = 0
	var open openSet
	open.push(node{f: heuristic(start, goal), cell: start})
	for {
		cur, ok := open.pop()
		if !ok {
			return nil, false
		}
		if cur.cell == goal {
			return cameFrom, true
		}
		if cur.g > g[idx(cur.cell)] {
			continue
		}
		for _, s := range m.Coarse().Neighbors(cur.cell) {
			step := physics.OctileStraightCost
			if s.Diagonal {
				step = physics.OctileDiagonalCost
			}
			if cellInZone(m, preferred, s.Cell) {
				step = step * zoneCostNum / zoneCostDen
			}
			tentative := cur.g + step
			if n := idx(s.Cell); tentative < g[n] {
				cameFrom[n], g[n] = idx(cur.cell), tentative
				open.push(node{f: tentative + heuristic(s.Cell, goal), g: tentative, cell: s.Cell})
			}
		}
	}
}

// PointInWalkableCell is whether the coarse routing cell holding p is walkable,
// the predicate A* expands on. A position can fail the per-pixel mask (an
// obstacle's pad band) yet stand in a walkable cell (pathfind/mod.rs:239-241).
func PointInWalkableCell(m *layout.Mask, p layout.Point) bool {
	c, ok := layout.CellHolding(layout.GridOrigin(m), p)
	return ok && layout.CellWalkable(m, c.X, c.Y)
}
