package layout

// Walkable-mask construction: stamps every obstacle into a MaskBuilder and
// freezes it into the Mask routes run over.

// stampGround stamps a furniture footprint, offset inside its VISUAL box by the
// row's GroundAlign per axis, with the row's Pad. A footprint-less piece
// (wall-hung decor) stamps nothing.
func stampGround(mask *MaskBuilder, def FurnitureDef, pivot Pivot, pos Point) {
	if r, ok := def.groundRect(pivot, pos); ok {
		markRect(mask, r, def.Pad)
	}
}

func markRect(mask *MaskBuilder, r Rect, pad int) {
	mask.MarkBlocked(r.TL.X, r.TL.Y, r.Size.W, r.Size.H, pad)
}

// groundRect is the ONE ground-geometry formula: the blocked rect of a piece's
// footprint fp, declared relative to its VISUAL box. The pad is deliberately NOT
// part of it: it is routing slack, not the object.
func groundRect(pivot Pivot, pos Point, fp, visual Size, groundX, groundY GroundAlign) Rect {
	tl := AnchoredTopLeft(pivot, pos, visual.W, visual.H)
	return Rect{
		TL:   Point{tl.X + groundX.Offset(visual.W, fp.W), tl.Y + groundY.Offset(visual.H, fp.H)},
		Size: fp,
	}
}

// groundRectOf is the blocked ground rect for an EXPLICIT footprint, placed
// with this def's visual box and ground aligns.
func (d FurnitureDef) groundRectOf(pivot Pivot, pos Point, fp Size) Rect {
	return groundRect(pivot, pos, fp, d.Visual, d.GroundX, d.GroundY)
}

// groundRect is the blocked ground rect from this def's OWN footprint; false
// when the piece has none (wall-hung decor, the runtime-sized pantry counter).
func (d FurnitureDef) groundRect(pivot Pivot, pos Point) (Rect, bool) {
	if !d.HasFootprint {
		return Rect{}, false
	}
	return d.groundRectOf(pivot, pos, d.Footprint), true
}

// eastOfPaddedGround is the first column the mask leaves walkable east of this
// piece's ground (its Pad included); false for a piece with no footprint, which
// the mask doesn't block.
func (d FurnitureDef) eastOfPaddedGround(pivot Pivot, pos Point) (int, bool) {
	r, ok := d.groundRect(pivot, pos)
	if !ok {
		return 0, false
	}
	return r.TL.X + r.Size.W + d.Pad, true
}

// pantryGroundRect is the pantry counter's blocked-ground rect, the
// RUNTIME-sized twin of groundRect: a shallow strip anchored to the sprite base.
func pantryGroundRect(pos Point, counter Size) Rect {
	strip := Size{counter.W, min(PantryFootprintDepth, counter.H)}
	return groundRect(PivotCenter, pos, strip, counter, GroundCenter, GroundEnd)
}

// wallRoutingMarginX is the WEST-only routing clearance stamped onto a vertical
// wall's footprint (NOT part of the physical footprint). The coarse 4x4 router
// can't see a barrier thinner than a cell: a bare WallThickV at a 2-mod-4
// offset splits into two cells at exactly the walkable threshold, so a route
// threads through. It is stamped toward the WEST (room side) so the east,
// band-facing mask edge stays flush with the visual.
const wallRoutingMarginX = 1

// baseboardH is the rows along the floor's south edge nothing walks on.
const baseboardH = 3

// maskObstacles is the placed-piece inventory the mask stamps.
type maskObstacles struct {
	bufW, bufH int
	// inner is the area inside the insets, the only one walked on.
	inner             Bounds
	topMargin         int
	homeDesks         []Point
	meetingRooms      []MeetingRoom
	kitchenIsland     *Point
	waypoints         []Waypoint
	plants            []PlantItem
	floorLamp         *Point
	loungeSideTable   *Point
	fishTank          *Point
	wallDecor         []WallDecorItem
	podDecor          []PodDecorItem
	wallPieces        []WallPiece
	pantryCounterSize Size
}

func buildWalkableMask(obs *maskObstacles) *Mask {
	bufW, bufH, inner := obs.bufW, obs.bufH, obs.inner
	mask := NewMaskBuilder(bufW, bufH, RoutedArea(inner, obs.topMargin))

	// Nothing walks under an inset; the wall band below covers the north one.
	east, south := inner.Right(), inner.Bottom()
	mask.MarkBlocked(0, 0, inner.X, bufH, 0)
	mask.MarkBlocked(east, 0, bufW-east, bufH, 0)
	mask.MarkBlocked(0, south, bufW, bufH-south, 0)

	// To the WALL VISUAL bottom, not the full top margin: the rows between are
	// carpet apron, and blocking them pushed the walkable boundary south of the
	// visible wall base.
	mask.MarkBlocked(0, 0, bufW, WallBandH(obs.topMargin), 0)
	mask.MarkBlocked(0, max(south-baseboardH, 0), bufW, baseboardH, 0)

	// Both axes block their FULL footprint; only the router clearance is
	// asymmetric: horizontal faces already fill a routing cell top to bottom,
	// while vertical walls are thinner and take wallRoutingMarginX westward.
	for _, piece := range obs.wallPieces {
		fp := piece.footprint()
		west, east := wallRoutingMarginX, 0
		if piece.Axis == Horizontal {
			// A post a door leaves at a run's end is as thin to the router as a bare
			// vertical wall, so it widens to one, away from its door.
			west, east = max(WallThickV-fp.Size.W, 0), 0
			if piece.JambStart {
				west, east = 0, west
			}
		}
		x := max(fp.TL.X-west, 0)
		mask.MarkBlocked(x, fp.TL.Y, fp.Size.W+(fp.TL.X-x)+east, fp.Size.H, 0)
	}

	// WALK-BEHIND: the footprint is a shallow south strip at the sprite base, so
	// the monitor overhangs NORTH and a walker behind it is occluded by the desk's
	// own y-sorted sprite. Stamped top-left: the desk's pos IS its NW corner.
	for _, desk := range obs.homeDesks {
		stampGround(mask, DeskFurnitureDef(), PivotTopLeft, desk)
	}

	for _, room := range obs.meetingRooms {
		if room.Trio == nil {
			continue
		}
		for _, sofa := range room.Trio.Sofas {
			stampGround(mask, Def(MeetingSofaBody), PivotCenter, sofa)
		}
		stampGround(mask, Def(MeetingTable), PivotCenter, room.Trio.Table)
	}

	stampAt := func(kind FurnitureKind, pos *Point) {
		if pos != nil {
			stampGround(mask, Def(kind), PivotCenter, *pos)
		}
	}
	stampAt(KitchenIsland, obs.kitchenIsland)

	for _, wp := range obs.waypoints {
		// Meeting slots have none: they sit on sofa and table furniture already
		// stamped above.
		fp, ok := obstacleFootprint(wp.kind, obs.pantryCounterSize)
		if !ok {
			continue
		}
		def := Def(wp.kind.Kind())
		if wp.kind == pantryWaypoint {
			// Only the SOUTH base sits on the floor. standPoint uses the FULL visual
			// instead, so the USER parks clear of the whole counter.
			markRect(mask, pantryGroundRect(wp.Pos, fp), def.Pad)
			continue
		}
		markRect(mask, def.groundRectOf(PivotCenter, wp.Pos, fp), def.Pad)
	}

	for _, p := range obs.plants {
		stampGround(mask, Def(p.Kind.Kind()), PivotCenter, p.Pos)
	}

	stampAt(FloorLamp, obs.floorLamp)
	stampAt(LoungeSideTable, obs.loungeSideTable)
	stampAt(FishTank, obs.fishTank)

	for _, d := range obs.wallDecor {
		stampGround(mask, Def(d.Kind.Kind()), PivotTopLeft, d.Pos)
	}

	// The phone booth and standing desk double-block as waypoints too, which
	// changes nothing.
	for _, d := range obs.podDecor {
		stampGround(mask, Def(d.Kind.Kind()), PivotCenter, d.Pos)
	}

	return mask.Freeze()
}
