package layout

import (
	"errors"
	"fmt"
	"slices"

	"tuios-agent-floor/internal/scene/art"
)

// What a built office shows and where its idle agents amble: its fixtures, its
// lamps, its wander zones and its lane, and the check that the Scene holds what
// its readers rely on.

// What a Scene's readers rely on that it can lack.
var (
	errSceneNoPiece = errors.New("has no catalog piece")
	errSceneNoPose  = errors.New("has no pose an agent can be shown in")
	errSceneNoZone  = errors.New("give the amble no share to roll")
	errSceneNoMask  = errors.New("no walkable mask")
	errSceneNoReach = errors.New("no reach set")
	errSceneNoLane  = errors.New("lane is empty")
)

// wanderZonesOf is where idle agents amble on a floor: each region with a share
// above 0, in region order, with that share; the whole floor where none has one.
func wanderZonesOf(regions []Region, floor Bounds) []WanderZone {
	var zones []WanderZone
	for _, r := range regions {
		if r.Wander > 0 {
			zones = append(zones, WanderZone{r.Bounds, r.Wander})
		}
	}
	if len(zones) == 0 {
		return []WanderZone{{floor, 1}}
	}
	return zones
}

// lampsOf is where each light piece among pieces throws its light from, in
// order, on a floor whose first row is topMargin: its column and the row its art
// stands on, or, for a piece whose art marks its flame (art.Furniture.LightAt),
// that point of its art. A desk is no piece (Check): its own lamp lights it alone.
func lampsOf(room *art.Room, pieces []Placed, topMargin int) []Point {
	var lamps []Point
	for _, p := range pieces {
		if !p.Piece.Has(art.TraitLight) {
			continue
		}
		at := p.standsAt(room, topMargin)
		if p.Piece.HasLightAt {
			tl := AnchoredTopLeft(pivotOf(p.Piece), at, p.Piece.Visual.X, p.Piece.Visual.Y)
			lamps = append(lamps, Point{tl.X + p.Piece.LightAt.X, tl.Y + p.Piece.LightAt.Y})
			continue
		}
		lamps = append(lamps, Point{at.X, SortRowAt(pivotOf(p.Piece), at, p.Piece.Visual.Y)})
	}
	return lamps
}

// builtFixtures is the fixtures of s, an office Build made with finishes and
// the pieces kept: the engine's own (the neon sign, the clock, the door and the
// exit sign over it), the finishes, the desks and the pieces, in that order.
func builtFixtures(s *Scene, finishes []Finish, kept []Placed) []Fixture {
	out := s.signAndClock()
	out = append(out, s.doorFixture())
	if sign, ok := s.exitSign(); ok {
		out = append(out, sign)
	}
	for _, fin := range finishes {
		out = append(out, fin.fixture())
	}
	desks := homeDeskFixtures(s.pack, s.HomeDesks, s.Inner.Bottom())
	desks = append(desks, deskChairFixtures(s.pack, s.HomeDesks, s.Inner)...)
	for i := range desks {
		desks[i].castsShadow()
	}
	out = append(out, desks...)
	// stop is the index of the piece's first waypoint: stopsOf takes each kept
	// piece's rests in this order.
	stop := 0
	for _, p := range kept {
		if f, ok := p.fixture(s.pack, s.TopMargin, stop); ok {
			out = append(out, f)
		}
		stop += len(p.rests(s.pack, s.TopMargin))
	}
	return out
}

// fixture is the finish as the painter draws it: lying flat under everything,
// or where it is sorted, among the pieces at its top row less its lead, under
// the figures it ties with, as today's rugs are. Either way it casts nothing.
func (fin Finish) fixture() Fixture {
	f := backdropFixture(FixturePiece, fin.Piece.Name, fin.Bounds)
	if fin.Sorted {
		f.Backdrop, f.SortRow = false, fin.Bounds.Y-fin.Lead
	}
	return *f
}

// exitSign is the exit sign the engine hangs over s's door, where today's
// roster hangs it (ExitSignPos, placeWallDecor) and drawn as it draws it: false
// where the band has no room for it over the door's floor indicator, or where
// it would cross the neon sign. It hangs on the wall, casting no shadow.
func (s *Scene) exitSign() (Fixture, bool) {
	pos, ok := ExitSignPos(s.pack, s.Door, s.Inner.Y)
	size := Def(s.pack, ExitSign).Visual
	box := boxed(pos, size)
	if !ok || s.BoardPanel().Overlaps(box) {
		return Fixture{}, false
	}
	return Fixture{
		Kind: FixturePiece, At: pos, Pivot: PivotTopLeft, Visual: box, SortRow: SortRowAt(PivotTopLeft, pos, size.H),
		Piece: art.ExitSign, HasPiece: true, Furniture: CatalogName(ExitSign),
	}, true
}

// fixture is the piece as the painter draws it, standing where standsAt puts it
// on a floor whose first row is topMargin, its stop the waypoint at index
// waypoint where it is one; false for a piece with no art. A body draws once,
// its seats nothing.
//
// It sorts at the row its art's south edge stands on, or where an agent sits on
// it, at its sitters' row, as today's meeting chairs and sofas do; a seat we see
// the back of then hides its sitter. One that sorts south (SortSouth) keeps its
// art's south row and its sitters over it, as today's lounge couch does, flipped
// all the same where we see its back. It casts a shadow where it stands on the
// floor, as today's roster has it: anything but an area piece, which lies flat,
// a piece hung on the wall with no footprint to reach the floor, and a piece
// hung on the band, high off it.
func (p Placed) fixture(pack *art.Pack, topMargin, waypoint int) (Fixture, bool) {
	e := p.Piece
	if !e.HasArt() {
		return Fixture{}, false
	}
	pivot, at, size := pivotOf(e), p.standsAt(pack.Room(), topMargin), Size{e.Visual.X, e.Visual.Y}
	f := Fixture{
		Kind: FixturePiece, At: at, Pivot: pivot, Visual: boxed(AnchoredTopLeft(pivot, at, size.W, size.H), size),
		SortRow: SortRowAt(pivot, at, size.H), Piece: e.Piece, HasPiece: e.HasPiece, Furniture: e.Name, Facing: p.Facing,
	}
	if sitsOn(pack, e) && !p.SortSouth {
		f.SortRow = SeatedSortRow(pack.Room(), at)
	}
	if p.Facing == art.North && e.Has(art.TraitFlipBack) {
		f.Flipped = true
		if !p.SortSouth {
			f.Tie = FixtureOver
		}
	}
	if len(e.Seats) == 0 && e.DwellMS != ([2]int{}) {
		f.Waypoint = waypoint
	}
	if !e.Has(art.TraitArea) && !p.OnBand && (!p.OnWall || e.HasFootprint) {
		f.castsShadow()
	}
	return f, true
}

// sitsOn reports whether an agent resting at e sits at seat height, as the
// figure seats one (pose sit or side): on e itself where it is a stop, on its
// seats, an entry of pack's catalog, where it is a body.
func sitsOn(pack *art.Pack, e *art.Furniture) bool {
	rest := e
	if len(e.Seats) > 0 {
		rest = pack.Catalog()[e.Seat]
	}
	if rest == nil || rest.DwellMS == ([2]int{}) {
		return false
	}
	return rest.Pose == art.PoseSit || rest.Pose == art.PoseSide
}

// checkContract reports the first thing s lacks that its readers rely on: a
// waypoint with no piece, which chitchat, figure and walk read unguarded, or
// whose piece's pose the figure cannot show, which it panics on; no wander
// zone, or zones whose shares sum to 0 or less, which the amble's roll divides
// by; no walkable mask or reach set, which every walk reads; an empty lane, the
// router's preferred zone and the amble's last resort. Nil where it lacks none.
func (s *Scene) checkContract() error {
	for i := range s.Waypoints {
		w := &s.Waypoints[i]
		switch {
		case w.Piece == nil:
			return fmt.Errorf("waypoint %d at (%d,%d) %w", i, w.Pos.X, w.Pos.Y, errSceneNoPiece)
		case !slices.Contains(restPoses, w.Piece.Pose):
			return fmt.Errorf("waypoint %d at (%d,%d) %w: %s's is %q", i, w.Pos.X, w.Pos.Y, errSceneNoPose, w.Piece.Name, w.Piece.Pose)
		}
	}
	total := 0
	for _, z := range s.WanderZones {
		total += z.Weight
	}
	if total <= 0 {
		return fmt.Errorf("%d wander zones sharing %d %w", len(s.WanderZones), total, errSceneNoZone)
	}
	switch {
	case s.Walkable == nil:
		return errSceneNoMask
	case s.Reachable == nil:
		return errSceneNoReach
	case s.Lane.W <= 0 || s.Lane.H <= 0:
		return fmt.Errorf("%w: %v", errSceneNoLane, s.Lane)
	}
	return nil
}
