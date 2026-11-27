package layout

import "tuios-office/internal/scene/art"

// Per-furniture approach geometry: where does an agent stand when it visits a
// waypoint? The waypoint's pos is the furniture's geometric CENTER, which for
// obstacle furniture is a blocked cell; standPoint resolves the walkable cell
// just off the footprint, on the side nearest the agent's home desk.

// standScan is how far past half the furniture plus its stand clearance to keep
// probing for a walkable cell before giving up on a side.
const standScan = 4

// cardinalDirs are the four cardinal unit axes (N, S, W, E). Their order breaks
// ties on distance.
var cardinalDirs = [4]Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

func squaredDistance(a, b Point) int {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}

// obstacleFootprint is the ground footprint the walkable mask stamps for a
// waypoint; false for slots that add no obstacle. The pantry is special-cased:
// its counter scales with the terminal's width, so it is no static table row.
func obstacleFootprint(kind waypointKind, pantryCounterSize Size) (Size, bool) {
	if kind == pantryWaypoint {
		return pantryCounterSize, true
	}
	def := Def(kind.Kind())
	return def.Footprint, def.HasFootprint
}

// standPoint is where an agent stands to use the furniture of kind centered at
// pos: a seat (OccupiesPos) its own pos, OBSTACLE furniture the walk goal
// approachPoint returns (else the sprite pops onto a different face on
// arrival), the "no valid approach" sentinel pos included.
func standPoint(
	kind waypointKind, pos Point, pantryCounterSize Size, mask *Mask, origin Point, facing art.Facing, reachable *ReachSet,
) Point {
	// approachPoint would return the off-side approach cell, not the seat.
	if Def(kind.Kind()).OccupiesPos {
		return pos
	}
	return approachPoint(kind.Kind(), pos, facing, pantryCounterSize, mask, origin, reachable)
}

// seatApproachScan is standScan's twin for a seat: its body (a sofa) is wider
// than an appliance footprint, so its side approach cells sit farther out.
const seatApproachScan = 14

// firstReachableOnSide is the first ROUTABLE walkable cell scanning (dx, dy)
// from origin; false when that side offers none within seatApproachScan.
//
// It steps DEEPER through the contiguous walkable run past a coarse-rejected
// EDGE cell (a back-row desk's gap edge is walkable yet rejected by the reach
// set, and dropping the whole side there loses a real approach). Once inside
// the run the first blocked pixel STOPS the scan, so it can never hop a SECOND
// obstacle onto a far strip, which would resurrect a back-side approach.
func firstReachableOnSide(mask *Mask, reachable *ReachSet, origin Point, dx, dy int) (Point, bool) {
	entered := false
	for dist := 1; dist <= seatApproachScan; dist++ {
		c := Point{origin.X + dx*dist, origin.Y + dy*dist}
		if c.X < 0 || c.Y < 0 {
			break
		}
		if mask.Walkable(c.X, c.Y) {
			entered = true
			if reachable.Reaches(c) {
				return c, true
			}
		} else if entered {
			break
		}
	}
	return Point{}, false
}

// approachClearanceExtent is the extent approachPoint scans past for obstacle
// furniture: the VISUAL (whole sprite), so the approach cell lands clear of
// everything drawn, NOT the mask footprint, a shallow south strip that would
// pull the user INSIDE the sprite. False for kinds with no ground footprint.
//
// The half-extent derived from this assumes PivotCenter placement.
func approachClearanceExtent(kind FurnitureKind, pantryCounterSize Size) (Size, bool) {
	if kind == Pantry {
		return pantryCounterSize, true
	}
	def := Def(kind)
	return def.Visual, def.HasFootprint
}

// approachPoint is the walkable, ROUTABLE cell a route goes to when an agent at
// origin visits furniture kind at pos. It honors the furniture's allowed
// approach sides, rotated by facing, AND the coarse grid's reachability, so a
// route never targets a walled-off cell.
//
//   - OccupiesPos seat or desk: an allowed-side reachable cell adjacent to the
//     seat, nearest origin. The back (excluded) side is never scanned.
//   - obstacle: the first reachable cell past the sprite on the allowed side
//     nearest origin.
//
// It returns the blocked pos as a "no valid approach" sentinel when no allowed
// reachable side exists; callers MUST treat it as "skip this furniture", as
// routing to pos would let the router snap onto the back.
func approachPoint(
	kind FurnitureKind, pos Point, facing art.Facing, pantryCounterSize Size, mask *Mask, origin Point, reachable *ReachSet,
) Point {
	def := Def(kind)
	best, found, bestD2 := pos, false, 0
	consider := func(c Point) {
		if d2 := squaredDistance(c, origin); !found || d2 < bestD2 {
			best, found, bestD2 = c, true, d2
		}
	}
	if def.OccupiesPos {
		for _, d := range cardinalDirs {
			if !def.Approach.Allows(facing, d.X, d.Y) {
				continue
			}
			if c, ok := firstReachableOnSide(mask, reachable, pos, d.X, d.Y); ok {
				consider(c)
			}
		}
		return best
	}
	extent, ok := approachClearanceExtent(kind, pantryCounterSize)
	if !ok {
		return pos
	}
	for _, d := range cardinalDirs {
		if !def.Approach.Allows(facing, d.X, d.Y) {
			continue
		}
		half := extent.H / 2
		if d.X != 0 {
			half = extent.W / 2
		}
		if c, ok := firstReachablePast(mask, reachable, pos, d, half+def.StandClearance()); ok {
			consider(c)
		}
	}
	return best
}

// firstReachablePast is the first walkable cell scanning d from pos, from cells
// out; false where that cell is not ROUTABLE, or standScan steps find none.
func firstReachablePast(mask *Mask, reachable *ReachSet, pos, d Point, from int) (Point, bool) {
	for step := 0; step <= standScan; step++ {
		dist := from + step
		c := Point{pos.X + d.X*dist, pos.Y + d.Y*dist}
		if c.X < 0 || c.Y < 0 {
			break
		}
		if mask.Walkable(c.X, c.Y) {
			return c, reachable.Reaches(c)
		}
	}
	return Point{}, false
}
