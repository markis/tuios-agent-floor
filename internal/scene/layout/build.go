package layout

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"tuios-agent-floor/internal/scene/art"
)

// Building an office from a Floor: its desks, its walls, the stops its pieces
// give, the mask they block and the guard that keeps every cell and desk in
// reach of the door.

// What can stop a valid floor from being an office.
var (
	errFloorCutOff        = errors.New("cut off from the door")
	errFloorThresholdWall = errors.New("is no floor: a wall or the baseboard covers it")
)

// floorBuild is what every mask of one floor shares, whatever optional pieces
// it keeps.
type floorBuild struct {
	pack       *art.Pack
	bufW, bufH int
	inner      Bounds
	topMargin  int
	desks      []Point
	walls      []WallPiece
	blocked    []Bounds
}

// Build is the office of f. It returns an error where f is not a valid floor,
// or where no way of dropping its optional pieces leaves every walkable cell
// and every desk reachable from the door.
func Build(f *Floor) (*Scene, error) {
	if err := f.Check(); err != nil {
		return nil, err
	}
	room := f.Pack.Room()
	inner, _ := f.Viewport.Inner()
	topMargin := topMarginOf(room, f.Viewport.Size.H, inner.Y)
	dw, _ := doorOf(room, topMargin, inner)
	threshold := dw.threshold

	desks := f.homeDesks()
	b := &floorBuild{
		pack:      f.Pack,
		bufW:      f.Viewport.Size.W,
		bufH:      f.Viewport.Size.H,
		inner:     inner,
		topMargin: topMargin,
		desks:     make([]Point, len(desks)),
		blocked:   f.Blocked,
	}
	for i, d := range desks {
		b.desks[i] = d.At
	}
	b.walls = f.resolvedWalls(inner, topMargin, b.bufH)

	// Check keeps every piece, desk and blocked box off the threshold, so only a
	// wall or the floor's edge covers it, and no drop opens it. Pieces give way
	// before the seal is judged, so it is judged on the floor that is built.
	kept := f.clearOfTheSign(inner, topMargin, dw.door)
	kept = giveWay(f.Pack, kept, b.desks, topMargin)
	mask := b.mask(kept)
	if !mask.Walkable(threshold.X, threshold.Y) {
		return nil, fmt.Errorf("the door's threshold (%d,%d) %w", threshold.X, threshold.Y, errFloorThresholdWall)
	}
	reach, seal := connectedReach(f.Pack, mask, threshold, b.desks, inner)
	ranks := optionalRanks(kept)
	for _, rank := range ranks {
		if reach != nil {
			break
		}
		kept = slices.DeleteFunc(slices.Clone(kept), func(p Placed) bool { return p.Optional == rank })
		mask = b.mask(kept)
		reach, seal = connectedReach(f.Pack, mask, threshold, b.desks, inner)
	}
	if reach == nil {
		return nil, seal.err(f.Pack, desks, inner, len(ranks) > 0)
	}
	kept = clearOfTheWall(room, kept, topMargin)

	demoteWalledNorthDesks(f.Pack, desks, inner, mask, reach)
	s := &Scene{
		pack:          f.Pack,
		BufW:          b.bufW,
		BufH:          b.bufH,
		Inner:         inner,
		TopMargin:     topMargin,
		Door:          dw.door,
		DoorThreshold: threshold,
		HomeDesks:     desks,
		Waypoints:     stopsOf(f.Pack, kept, topMargin, f.Regions),
		WallPieces:    b.walls,
		WanderZones:   wanderZonesOf(f.Regions, floorArea(inner, topMargin)),
		Lamps:         lampsOf(room, kept, topMargin),
		Lane:          f.regionBounds()[f.Lane],
		Walkable:      mask,
		Reachable:     reach,
	}
	s.built = builtFixtures(s, f.Finishes, kept)
	if err := s.checkContract(); err != nil {
		return nil, fmt.Errorf("the built office fails its readers: %w", err)
	}
	return s, nil
}

// homeDesks is f's desks in order, cut to MaxDesks, which Check holds at 1 or
// more.
func (f *Floor) homeDesks() []HomeDesk {
	n := len(f.Desks)
	if f.MaxDesks != nil {
		n = min(n, *f.MaxDesks)
	}
	return slices.Clone(f.Desks[:n])
}

// resolvedWalls is f's wall edges as the office's wall pieces: each a run
// along its side of its region, its door cut, run on to the canvas's edge where
// it meets the floor's, as Compute's room walls are.
func (f *Floor) resolvedWalls(inner Bounds, topMargin, canvasH int) []WallPiece {
	bounds := f.regionBounds()
	requests := make([]wallRequest, 0, len(f.Walls))
	for _, w := range f.Walls {
		run, _ := edgeOf(bounds[w.Region], w.Side)
		// A clone: the resolver appends to a merged run's doors.
		requests = append(requests, wallRequest{run: run, doors: slices.Clone(w.Doors)})
	}
	walls, doorways := resolveWalls(requests)
	reachCanvasEdge(walls, inner, canvasH)
	return wallPieces(f.Pack.Room(), walls, doorways, topMargin)
}

// clearOfTheSign is f's pieces but each on the wall or the band whose art would
// cross the neon sign's panel, the elevator door's box or the exit sign's,
// dropped before anything is built from it, as today's wall decor is
// (placeWallDecor) for the sign and today's notice boards keep clear of all
// three. A band too short to hang a piece under the sign drops it.
func (f *Floor) clearOfTheSign(inner Bounds, topMargin int, door Point) []Placed {
	room := f.Pack.Room()
	covered := []Bounds{neonPanel(room, inner), DoorRect(room, door)}
	if pos, ok := ExitSignPos(f.Pack, door, inner.Y); ok {
		covered = append(covered, boxed(pos, Def(f.Pack, ExitSign).Visual))
	}
	return slices.DeleteFunc(slices.Clone(f.Pieces), func(p Placed) bool {
		if !p.OnWall && !p.OnBand {
			return false
		}
		hung := p
		hung.At = p.standsAt(room, topMargin)
		box := hung.visualBox()
		return slices.ContainsFunc(covered, func(c Bounds) bool { return c.Overlaps(box) })
	})
}

// clearOfTheWall is pieces but each on the band whose art, with a column clear
// each side, would cross the art of a piece kept on the wall, dropped, as
// today's notice boards keep clear of its wall decor (takenFromBoards). A piece
// on the band stands on no floor, so dropping it opens and closes no way.
func clearOfTheWall(room *art.Room, pieces []Placed, topMargin int) []Placed {
	var wall []Bounds
	for _, p := range pieces {
		if p.OnWall {
			hung := p
			hung.At = p.standsAt(room, topMargin)
			wall = append(wall, hung.visualBox())
		}
	}
	return slices.DeleteFunc(slices.Clone(pieces), func(p Placed) bool {
		if !p.OnBand {
			return false
		}
		hung := p
		hung.At = p.standsAt(room, topMargin)
		return slices.ContainsFunc(wall, hung.visualBox().Widened(room.NoticeBoardGap).Overlaps)
	})
}

// giveWay is pieces, in their order, less each optional piece whose footprint
// would share ground with a piece that stays, on a floor whose first row is
// topMargin with desks at desks. Such a piece is dropped whole, as the seal
// drops one: its art, its footprint and its place to rest.
//
// Ground is a footprint, where the mask stamps it (standsAt): two pieces share
// it where their footprint boxes overlap. Neither art nor pad counts. A piece's
// art over another's base is a piece standing in front of it, which the y-sort
// draws as it should, and pad is routing slack, not the object (groundRect):
// pieces whose footprints only touch, or whose pads overlap, stand close
// together as their drawing means them to. So a piece with no footprint stands
// on no ground, and a piece on the band stands on no floor: neither gives way
// nor makes another give way.
//
// A desk stays, and so does every piece with no rank: it never gives way, even
// to another such piece. The pieces are weighed one by one from the strongest:
// those with no rank, then the highest rank, and of one rank the earlier in
// pieces' order. An optional piece stays unless it would stand on a desk or on
// a stronger piece that stays, so a piece that gave way makes nothing else give
// way: of two optional pieces on one ground the lower rank gives way, and of
// two of one rank the later. Nothing here ranges over a map, so the same floor
// gives the same office.
//
// The seal (Build) then drops whole ranks, lowest first, so it never drops a
// stronger piece and keeps a weaker one: where it drops a piece that made
// another give way, that one would have gone with it. The office is the one in
// which each optional piece gives way only to pieces still in it at the end.
// Run first, giveWay lets the seal judge the floor that is built: a piece that
// gives way seals nothing.
func giveWay(pack *art.Pack, pieces []Placed, desks []Point, topMargin int) []Placed {
	var stays []Bounds
	for _, d := range desks {
		if g, ok := DeskFurnitureDef(pack).groundRect(PivotTopLeft, d); ok {
			stays = append(stays, boxed(g.TL, g.Size))
		}
	}
	// strength is a piece's place in the weighing: no rank weighs most, then
	// the higher rank.
	strength := func(p Placed) int {
		if p.Optional <= 0 {
			return math.MaxInt
		}
		return p.Optional
	}
	order := make([]int, len(pieces))
	for i := range order {
		order[i] = i
	}
	// Stable: of one strength, the earlier piece is weighed first.
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(strength(pieces[j]), strength(pieces[i])) })
	dropped := make([]bool, len(pieces))
	for _, i := range order {
		p := pieces[i]
		if p.OnBand {
			continue
		}
		g, ok := defOf(p.Piece).groundRect(pivotOf(p.Piece), p.standsAt(pack.Room(), topMargin))
		if !ok {
			continue
		}
		ground := boxed(g.TL, g.Size)
		if p.Optional > 0 && slices.ContainsFunc(stays, ground.Overlaps) {
			dropped[i] = true
			continue
		}
		stays = append(stays, ground)
	}
	out := make([]Placed, 0, len(pieces))
	for i, p := range pieces {
		if !dropped[i] {
			out = append(out, p)
		}
	}
	return out
}

// optionalRanks is the ranks pieces drop at, lowest first. Only a rank above 0
// drops.
func optionalRanks(pieces []Placed) []int {
	var ranks []int
	for _, p := range pieces {
		if p.Optional > 0 && !slices.Contains(ranks, p.Optional) {
			ranks = append(ranks, p.Optional)
		}
	}
	slices.Sort(ranks)
	return ranks
}

// stopsOf is the waypoints pieces give on a floor whose first row is topMargin,
// in piece order. A stop whose piece chats, standing in a gathering region,
// joins that region's group: its index among the gathering regions, the first
// where they overlap.
func stopsOf(pack *art.Pack, pieces []Placed, topMargin int, regions []Region) []Waypoint {
	var gathers []Bounds
	for _, r := range regions {
		if r.Gather {
			gathers = append(gathers, r.Bounds)
		}
	}
	var waypoints []Waypoint
	for _, p := range pieces {
		for _, w := range p.rests(pack, topMargin) {
			if w.Piece.Chat != art.ChatNone {
				if g := slices.IndexFunc(gathers, func(b Bounds) bool { return b.Contains(w.Pos) }); g >= 0 {
					w.Group, w.HasGroup = g, true
				}
			}
			waypoints = append(waypoints, w)
		}
	}
	return waypoints
}

// err says what cuts the floor of desks off from its door: how many walkable
// cells and the first, or else the first desk, by its South seat, which the
// guard asks for. dropped says every optional piece was dropped first.
func (s floorSeal) err(pack *art.Pack, desks []HomeDesk, inner Bounds, dropped bool) error {
	tail := ""
	if dropped {
		tail = ", with every optional piece dropped"
	}
	if len(s.cells) > 0 {
		c := s.cells[0]
		return fmt.Errorf("%d walkable cells are %w, the first at (%d,%d)%s", len(s.cells), errFloorCutOff, c.X, c.Y, tail)
	}
	d := desks[s.desk].At
	seat := DeskWalkAnchorFacing(pack, d, art.South, inner)
	return fmt.Errorf("desk %d at (%d,%d) is %w: its seat (%d,%d) has no approach%s",
		s.desk, d.X, d.Y, errFloorCutOff, seat.X, seat.Y, tail)
}
