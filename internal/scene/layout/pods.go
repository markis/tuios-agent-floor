package layout

import (
	"math"
	"slices"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/rng"
)

// deskBandMinW is the band width that seats ONE desk: the two terms
// computePodDesks' x-clamp compares, the first pod's aisle half and the desk's
// blocked GROUND width (side cabinets included, so NOT the room's desk_w).
func deskBandMinW(pack *art.Pack) int { return InterPodAisleX/2 + DeskGroundW(pack) }

// deskBandMinH is the Y twin, less the y-clamp's third term, the couch's gap,
// which seatsADesk adds.
func deskBandMinH(pack *art.Pack) int { return InterPodAisleY/2 + DeskGroundH(pack) }

// podGrid is the PodSide-square pod lattice over the cubicle band.
type podGrid struct {
	band             Bounds
	cols, rows       int
	strideX, strideY int
	couchToDeskExtra int
}

// podOrigin is the NW origin (top-left of the first desk) of pod (c, r) within
// the cubicle band.
func (g podGrid) podOrigin(c, r int) Point {
	return Point{
		g.band.X + InterPodAisleX/2 + c*g.strideX,
		g.band.Y + InterPodAisleY/2 + g.couchToDeskExtra + r*g.strideY,
	}
}

// interPodYBands is the full-width y-bands BETWEEN consecutive pod rows,
// north-to-south: the only floor a free-standing piece may stand on. NOT "every
// pod-free strip": the north margin and south remainder hold the lounge and the
// door's approach.
func (g podGrid) interPodYBands(pack *art.Pack) []Span {
	// NOT strideY-InterPodAisleY: that prices the SLOT, and a desk's blocked ground
	// runs to DeskGroundH below its corner, so the overhang rows look free.
	podH := (PodSide-1)*(DeskH+IntraPodGapY) + DeskGroundH(pack)
	var bands []Span
	for r := range g.rows - 1 {
		top := g.podOrigin(0, r).Y
		if b := (Span{top + podH, top + g.strideY}); !b.Empty() {
			bands = append(bands, b)
		}
	}
	return bands
}

// snapInterPodGroundY is the top row for a ground strip h px tall, centered in
// the inter-pod aisle nearest desired; false when no aisle can hold it. Centered,
// not flush: flush against a pod the strip piles all its clearance on one side
// and can seal the lane.
func (g podGrid) snapInterPodGroundY(pack *art.Pack, desired, h int) (int, bool) {
	best, bestDist, found := Span{}, 0, false
	for _, b := range g.interPodYBands(pack) {
		if b.Len() < h {
			continue
		}
		if dist := abs(b.Start + b.Len()/2 - desired); !found || dist < bestDist {
			best, bestDist, found = b, dist, true
		}
	}
	if !found {
		return 0, false
	}
	return best.Start + (best.Len()-h)/2, true
}

// podRowFacing is which way a desk on pod row r seats its occupant: a pod's two
// rows face EACH OTHER across the inner gap. A partial bottom row is the next
// pod's row 0.
func podRowFacing(r int) art.Facing {
	if r == 0 {
		return art.South
	}
	return art.North
}

// computePodDesks places the pod grid's desks: full pods, partial columns at the
// right edge, a partial row at the bottom edge. maxDesks caps them; nil fills the
// band.
func computePodDesks(pack *art.Pack, maxDesks *int, grid podGrid) []HomeDesk { //nolint:gocyclo // follows the reference's compute_pod_desks
	n := math.MaxInt
	if maxDesks != nil {
		n = *maxDesks
	}
	// Ground, not slot, on BOTH axes: a walk-behind desk's blocked ground runs
	// DeskGroundH/W past its Point, and the slot dims let it spill past the band.
	deskYMax := max(grid.band.Bottom()-DeskGroundH(pack), 0)
	// cols floors at 1, so a narrow band's forced pod puts its 2nd desk column past
	// the edge: an invisible desk whose walk anchor sits outside the mask.
	deskXMax := max(grid.band.Right()-DeskGroundW(pack), 0)
	// The pods' pitch is the room's desk slot width, not its ground.
	deskW := pack.Room().DeskW
	var desks []HomeDesk
	// push reports whether the cap is reached.
	push := func(x, y int, facing art.Facing) bool {
		if len(desks) >= n || y > deskYMax || x > deskXMax {
			return len(desks) >= n
		}
		desks = append(desks, HomeDesk{Point{x, y}, facing})
		return false
	}

	fullPods := func() {
		for podR := range grid.rows {
			for podC := range grid.cols {
				o := grid.podOrigin(podC, podR)
				for r := range PodSide {
					for c := range PodSide {
						if push(o.X+c*(deskW+IntraPodGapX), o.Y+r*(DeskH+IntraPodGapY), podRowFacing(r)) {
							return
						}
					}
				}
			}
		}
	}
	fullPods()

	// Partial right-edge columns CONTINUE the pod lattice, so spacing never jumps.
	partialColX := func(i int) int {
		return grid.podOrigin(grid.cols+i/PodSide, 0).X + (i%PodSide)*(deskW+IntraPodGapX)
	}
	// PodSide at most: a further column would need a residual wider than the stride
	// already consumed.
	partialCols := 0
	for partialCols < PodSide && partialColX(partialCols) <= deskXMax {
		partialCols++
	}
	partialColumns := func() {
		for podR := range grid.rows {
			y := grid.podOrigin(0, podR).Y
			for r := range PodSide {
				for i := range partialCols {
					if push(partialColX(i), y+r*(DeskH+IntraPodGapY), podRowFacing(r)) {
						return
					}
				}
			}
		}
	}
	partialColumns()

	// The Y twin: the row IS the first row of the pod row past the last, so the
	// rhythm holds.
	partialY := grid.podOrigin(0, grid.rows).Y
	partialRow := func() {
		for podC := range grid.cols {
			x := grid.podOrigin(podC, 0).X
			for c := range PodSide {
				if push(x+c*(deskW+IntraPodGapX), partialY, podRowFacing(0)) {
					return
				}
			}
		}
		for i := range partialCols {
			if push(partialColX(i), partialY, podRowFacing(0)) {
				return
			}
		}
	}
	if partialY <= deskYMax {
		partialRow()
	}
	return desks
}

// decorForSlot is the kind for aisle slot slotIdx. Each pass deals a FRESH
// permutation of PodDecors (a fixed cyclic order lets one slot's kind tell you
// the next), rotated past a collision with the previous pass's last kind, because
// two identical pieces in neighboring aisles is the failure a user sees first.
// Path-dependent, so passes are re-walked.
func decorForSlot(floorSeed uint64, slotIdx int) PodDecor {
	n := len(PodDecors)
	shuffled := func(pass uint64) []PodDecor {
		bag := slices.Clone(PodDecors)
		z := floorSeed ^ pass
		for i := n - 1; i >= 1; i-- {
			z = rng.SplitMix64(z)
			j := rng.Spread(z, i+1)
			bag[i], bag[j] = bag[j], bag[i]
		}
		return bag
	}
	bag := shuffled(0)
	for pass := 1; pass <= slotIdx/n; pass++ {
		prevTail := bag[n-1]
		bag = shuffled(uint64(pass))
		if first := bag[0]; first == prevTail {
			copy(bag, bag[1:])
			bag[n-1] = first
		}
	}
	return bag[slotIdx%n]
}

// podDecorBaseDY is the rows from an aisle slot's center down to the row every
// piece in it stands on, so a taller piece grows north rather than out of its
// aisle.
const podDecorBaseDY = 4

// computePodDecor places decor items in the aisles between desk pods, clear of
// every rect in deskArt.
func computePodDecor(pack *art.Pack, grid podGrid, floorSeed uint64, deskArt []Rect) []PodDecorItem {
	podW := grid.strideX - InterPodAisleX
	podH := grid.strideY - InterPodAisleY
	// A slot center past the band's edge would promote a phone booth or standing
	// desk to a waypoint, sending idle agents to invisible furniture; and the LAST
	// POD ROW's can sit close enough to the bottom that a tall centered visual
	// crosses into the cubicle aisle and blocks its cells.
	bandRight, bandBottom := grid.band.Right(), grid.band.Bottom()
	var items []PodDecorItem
	slotIdx := 0
	// pushSlot slides its piece by across steps over its aisle, never along it into
	// a crossing, to the nearest spot the desks' art leaves room for; art wider than
	// the aisle drops it. The kind cycle advances even when the slot drops, so
	// survivors keep the kinds they'd have on a wider floor.
	pushSlot := func(x, slotY int, across Point) {
		kind := decorForSlot(floorSeed, slotIdx)
		slotIdx++
		vis := Def(pack, kind.Kind()).Visual
		center := Point{x, CentreYStandingOn(slotY+podDecorBaseDY, vis.H)}
		reach := across.X*InterPodAisleX/2 + across.Y*InterPodAisleY/2
		at, ok := nearestClear(center, across, reach, vis, deskArt)
		if !ok {
			return
		}
		// Same centered-blit math the painter uses.
		if max(at.X-vis.W/2, 0)+vis.W > bandRight || max(at.Y-vis.H/2, 0)+vis.H > bandBottom {
			return
		}
		items = append(items, PodDecorItem{kind, at})
	}
	for podR := range grid.rows {
		for podC := range grid.cols - 1 {
			o := grid.podOrigin(podC, podR)
			pushSlot(o.X+podW+InterPodAisleX/2, o.Y+podH/2, Point{1, 0})
		}
	}
	for podR := range grid.rows - 1 {
		for podC := range grid.cols {
			o := grid.podOrigin(podC, podR)
			pushSlot(o.X+podW/2, o.Y+podH+InterPodAisleY/2, Point{0, 1})
		}
	}
	return items
}

// nearestClear is the spot nearest center, up to reach steps of across either
// way and the positive way first, where art vis big stands clear of every rect
// in taken.
func nearestClear(center, across Point, reach int, vis Size, taken []Rect) (Point, bool) {
	spot := func(d int) Point {
		return Point{max(center.X+d*across.X, 0), max(center.Y+d*across.Y, 0)}
	}
	clearAt := func(at Point) bool {
		piece := Rect{AnchoredTopLeft(PivotCenter, at, vis.W, vis.H), vis}
		return !slices.ContainsFunc(taken, func(r Rect) bool { return rectsOverlap(piece, r) })
	}
	if at := spot(0); clearAt(at) {
		return at, true
	}
	for d := 1; d <= reach; d++ {
		for _, step := range [2]int{d, -d} {
			if at := spot(step); clearAt(at) {
				return at, true
			}
		}
	}
	return Point{}, false
}

// Boxes of what stands at the home desks, which the layout clears before any
// scene holds them.

// deskHasCabinet reports whether desk i stands a filing cabinet beside it.
func deskHasCabinet(i int) bool { return i%2 == 0 }

// filingCabinetBox is the box of desk i's filing cabinet, one clear column west
// of the desk at desk; false for a desk without one, or whose cabinet would run
// past floorEnd, the row past the floor's last.
func filingCabinetBox(pack *art.Pack, desk Point, i, floorEnd int) (Bounds, bool) {
	cab := Def(pack, FilingCabinet).Visual
	if !deskHasCabinet(i) || desk.Y+cab.H > floorEnd {
		return Bounds{}, false
	}
	return boxed(Point{max(desk.X-(cab.W+1), 0), desk.Y}, cab), true
}

// deskBoxes is each home desk's filing cabinet, then the desk, on a floor ending
// at row floorEnd.
func deskBoxes(pack *art.Pack, desks []Point, floorEnd int) []Bounds {
	var boxes []Bounds
	for i, at := range desks {
		if cab, ok := filingCabinetBox(pack, at, i, floorEnd); ok {
			boxes = append(boxes, cab)
		}
		boxes = append(boxes, boxed(at, DeskFurnitureDef(pack).Visual))
	}
	return boxes
}

// deskChairBox is the box of the task chair at desk; false for a desk that does
// not face north: a viewer-facing occupant sits behind their desk, in front of
// their chair.
func deskChairBox(pack *art.Pack, desk HomeDesk, inner Bounds) (Bounds, bool) {
	// The backrest crosses the occupant's lower torso deliberately: clearing the
	// sprite would leave a detached slab at their feet.
	const chairBackTopDY = 6
	if desk.Facing != art.North {
		return Bounds{}, false
	}
	chair := Def(pack, DeskChair).Visual
	seat := DeskWalkAnchorFacing(pack, desk.At, desk.Facing, inner)
	return boxed(Point{max(seat.X-chair.W/2, 0), desk.At.Y + chairBackTopDY}, chair), true
}

// podDecorBox is the box a pod decor item's art covers.
func podDecorBox(pack *art.Pack, item PodDecorItem) Bounds {
	return centered(item.Pos, Def(pack, item.Kind.Kind()).Visual)
}

// asRect is a box as the top-left-and-size rect rectsOverlap takes.
func asRect(b Bounds) Rect { return Rect{Point{b.X, b.Y}, Size{b.W, b.H}} }
