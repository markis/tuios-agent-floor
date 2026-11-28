package layout

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"tuios-office/internal/scene/art"
)

// Placed is one catalog piece standing on a floor.
type Placed struct {
	Piece *art.Furniture
	At    Point // where its pivot stands: its center or its top-left, as the entry says
	// Facing is the way the piece faces. A stop (its entry has a nonzero dwell)
	// or a body (its entry has seats) faces any of the four ways. Any other piece
	// faces South, or North too where its entry has flip_back. The zero value is
	// North: set South for such a piece, or it is invalid.
	Facing art.Facing
	// Optional is the rank a piece drops at while the office is sealed: 0 never
	// drops; rank 1 drops first, then 2, and so on.
	Optional int
	// OnWall hangs the piece on the north wall: At.Y is ignored and its foot
	// stands on the wall's last row.
	OnWall bool
	// OnBand hangs the piece on the window band, its foot the room's notice
	// board sill above the band's last row, as today's notice boards hang: At.Y
	// is ignored. No stop or body hangs there, nor a piece on the wall.
	OnBand bool
	// SortSouth sorts a piece agents sit on at its art's south row, under the
	// figures it ties with there, as today's lounge couch does; unset, it sorts
	// at its sitters' row, over them where we see its back. Only a piece
	// someone sits on may set it.
	SortSouth bool
}

// Region is a named box of the floor.
type Region struct {
	Name   string
	Bounds Bounds
	Gather bool // every chatting stop inside forms one chat group
	Wander int  // its share of the amble; 0 is no wander zone
}

// WallEdge is one walled edge of a region, with the doors in it.
type WallEdge struct {
	Region string
	Side   art.Facing // North, South, East or West
	// Doors are each a percent along the edge, 0..100. A wall cuts one door at
	// most today; edges of two regions that are one wall share it, so a door
	// written on both is that one door.
	Doors []int
}

// Finish is a flat area: a rug, a mat, the runner. It is drawn under everything
// unless it is sorted.
type Finish struct {
	Piece  *art.Furniture // an entry with the area trait
	Bounds Bounds
	// Sorted lays the finish among the pieces, sorting at its top row less Lead,
	// under the figures it ties with there, as today's rugs do: a piece sorting
	// north of that row paints under it, one south of it over it. Unset, it lies
	// flat under everything, in finish order.
	Sorted bool
	// Lead is how many rows north of its top row a sorted finish sorts at, as
	// today's lounge rug sorts under its couch: 0 or more, and 0 unless Sorted.
	Lead int
}

// Floor is one floor at one pane size, as a layout resolves to it.
type Floor struct {
	// Pack is the pack whose catalog the pieces and finishes name: each Piece is
	// one of its entries.
	Pack     *art.Pack
	Viewport Viewport
	Desks    []HomeDesk
	Pieces   []Placed
	Regions  []Region
	Walls    []WallEdge
	Finishes []Finish
	Blocked  []Bounds // floor nobody walks on that is no wall and no piece
	Lane     string   // the region that is the lane
	MaxDesks *int     // the cap on desks, 1 or more; nil seats every desk
}

var facingNames = map[art.Facing]string{art.North: "north", art.South: "south", art.East: "east", art.West: "west"}

// facingName is f's name: north, south, east or west, or "facing 7" for a value
// that is none of the four.
func facingName(f art.Facing) string {
	if name, ok := facingNames[f]; ok {
		return name
	}
	return fmt.Sprintf("facing %d", f)
}

// What can be wrong with a floor.
var (
	errFloorNil        = errors.New("no floor: it is nil")
	errFloorNoPack     = errors.New("floor has no pack: its pieces are a pack's catalog entries")
	errFloorPackEntry  = errors.New("is an entry every office lays out, and the floor's pack's catalog lacks it")
	errFloorViewport   = errors.New("viewport seats no office")
	errFloorNoDesks    = errors.New("floor has no desk")
	errFloorDeskCap    = errors.New("a desk cap of 0 or fewer seats no one, and a layout must seat someone")
	errFloorOutside    = errors.New("lies outside the floor")
	errFloorAboveFloor = errors.New("a piece stands on the floor, the row its art stands on the top margin or below")
	errFloorNilPiece   = errors.New("has no catalog entry")
	errFloorNotCatalog = errors.New("is not the catalog's own entry: name one of the floor's pack's")
	errFloorFacing     = errors.New("a stop or a piece with seats faces north, south, east or west; " +
		"any other piece south, or north too where its entry has flip_back")
	errFloorDesk       = errors.New("a desk is seated through Desks, not placed as a piece")
	errFloorBareSeat   = errors.New("is a stop with no art of its own: a seat is placed through its body")
	errFloorRestOff    = errors.New("lies outside the floor, where no agent can rest")
	errFloorDeskFacing = errors.New("a desk faces north or south: the guard and the seat's approach know no other")
	errFloorPose       = errors.New("is none of the poses an agent rests in: sit, side, stand, stand_side, hold_coffee")
	errFloorRegionName = errors.New("region needs a name no other region has")
	errFloorRegionBox  = errors.New("region box is empty")
	errFloorNoRegion   = errors.New("names no region")
	errFloorDoor       = errors.New("door is not a percent from 0 to 100")
	errFloorDoors      = errors.New("one door a wall is all the office cuts today")
	errFloorWallSide   = errors.New("is not north, south, east or west")
	errFloorSideTwice  = errors.New("region has two walls on one side")
	errFloorWallsCross = errors.New("without being one wall: one's solid run would cover the other's door")
	errFloorSeatEntry  = errors.New("names no catalog entry")
	errFloorNotArea    = errors.New("finish piece has no area trait")
	errFloorFinishBox  = errors.New("finish box is empty: it needs a width and a height")
	errFloorThreshold  = errors.New("covers the door's threshold")
	errFloorSeatShared = errors.New("shares a seat cell")
	errFloorSortSouth  = errors.New("sorts at its art's south row under its sitters, and nobody sits on it")
	errFloorBandWall   = errors.New("hangs on the wall or on the band, not both")
	errFloorBandRest   = errors.New("a stop or a body hangs on no band: agents rest on the floor")
	errFloorBandShort  = errors.New("the band is too short to hang it above its sill")
	errFloorLeadFlat   = errors.New("lies flat: only a sorted finish has a lead")
	errFloorLeadBelow  = errors.New("a sorted finish sorts at its top row or north of it, not south")
)

// Check reports what is wrong with f before anything is built from it: the first
// problem found, nil where there is none. It never panics, a nil f included.
//
// It looks in this order, and reports the first problem of the first subject
// that has one: the pack, there being one and its catalog holding the entry of
// every FurnitureKind, which an office lays out by itself; the viewport; the desks, there being one and the cap seating
// someone, then desk by desk, each on the floor and facing North or South; the
// pieces, piece by piece, every rule for one piece before the next (an entry, the
// catalog's own, no desk, no seat placed alone, where it stands, its facing, a
// sitter for it to sort south of, its rests' poses, its rests on the floor); the
// regions, region by region, then the lane; the walls, edge by edge; the
// finishes, finish by finish (an entry, the catalog's own, an area, a box on
// the floor, a lead only where sorted and none below 0); the threshold, under
// the pieces, then the blocked boxes, then the desks; and last two exclusive
// rests on one cell, piece by piece.
func (f *Floor) Check() error {
	if f == nil {
		return errFloorNil
	}
	if f.Pack == nil {
		return errFloorNoPack
	}
	if name, ok := lackedEntry(f.Pack); ok {
		return fmt.Errorf("pack: %s %w", name, errFloorPackEntry)
	}
	o, err := officeOn(f.Pack.Room(), f.Viewport)
	if err != nil {
		return err
	}
	floor := floorArea(o.inner, o.topMargin)

	if err := f.checkDesks(floor); err != nil {
		return err
	}
	if err := f.checkPieces(o.inner, o.topMargin); err != nil {
		return err
	}
	if err := f.checkRegions(floor); err != nil {
		return err
	}
	if err := f.checkFinishes(floor); err != nil {
		return err
	}
	if err := f.checkThreshold(o.door.threshold); err != nil {
		return err
	}
	return f.checkSeats(o.topMargin)
}

// lackedEntry is the first FurnitureKind's entry, in kind order, that pack's
// catalog lacks; false where it lacks none. Build reads every kind's entry
// (Def), and a desk's in Check.
func lackedEntry(pack *art.Pack) (string, bool) {
	cat := pack.Catalog()
	for kind := range FurnitureKindCount {
		if cat[CatalogName(kind)] == nil {
			return CatalogName(kind), true
		}
	}
	return "", false
}

// office is where an office stands on a viewport: its inner area, the top
// margin its floor starts at and its door.
type office struct {
	inner     Bounds
	topMargin int
	door      doorway
}

// officeOn is where an office of room stands on v, or why v seats none: its
// insets leave no inner area, or its wall holds no door, or no floor lies below
// it.
func officeOn(room *art.Room, v Viewport) (office, error) {
	inner, ok := v.Inner()
	if !ok {
		return office{}, fmt.Errorf("%w: %dx%d with insets %+v leaves no inner area",
			errFloorViewport, v.Size.W, v.Size.H, v.Insets)
	}
	topMargin := topMarginOf(room, v.Size.H, inner.Y)
	dw, ok := doorOf(room, topMargin, inner)
	if !ok || topMargin >= inner.Bottom() {
		return office{}, fmt.Errorf("%w: %dx%d has no floor below its wall", errFloorViewport, v.Size.W, v.Size.H)
	}
	return office{inner, topMargin, dw}, nil
}

// FloorBoxIn is the box a floor's pieces stand in on v in room: its inner
// area below the top margin, the floor Check holds a Floor's desks, regions and
// finishes to. It is false where v seats no office, as Check finds it.
func FloorBoxIn(room *art.Room, v Viewport) (Bounds, bool) {
	o, err := officeOn(room, v)
	if err != nil {
		return Bounds{}, false
	}
	return floorArea(o.inner, o.topMargin), true
}

// FloorBox is FloorBoxIn the office theme's room, for the callers that have no
// pack to read a room from yet. It goes when they do (Task 7b): nothing in
// layout calls it.
func FloorBox(v Viewport) (Bounds, bool) { return FloorBoxIn(art.Bundled().Room(), v) }

func (f *Floor) checkDesks(floor Bounds) error {
	if len(f.Desks) == 0 {
		return errFloorNoDesks
	}
	if f.MaxDesks != nil && *f.MaxDesks <= 0 {
		return fmt.Errorf("MaxDesks %d: %w", *f.MaxDesks, errFloorDeskCap)
	}
	visual := defOf(catalogEntry(f.Pack, "desk")).Visual
	for i, d := range f.Desks {
		if box := boxed(d.At, visual); !floor.hasInside(box) {
			return fmt.Errorf("desk %d at (%d,%d): %w", i, d.At.X, d.At.Y, errFloorOutside)
		}
		if d.Facing != art.North && d.Facing != art.South {
			return fmt.Errorf("desk %d at (%d,%d): %s is no way it can face; %w", i, d.At.X, d.At.Y, facingName(d.Facing), errFloorDeskFacing)
		}
	}
	return nil
}

func (f *Floor) checkPieces(inner Bounds, topMargin int) error {
	floor := floorArea(inner, topMargin)
	for i, p := range f.Pieces {
		if err := p.checkEntry(f.Pack, i); err != nil {
			return err
		}
		if err := p.checkStanding(f.Pack.Room(), i, inner, topMargin); err != nil {
			return err
		}
		if err := p.checkFacing(i); err != nil {
			return err
		}
		if p.SortSouth && !sitsOn(f.Pack, p.Piece) {
			return fmt.Errorf("piece %d %s: %w", i, p.Piece.Name, errFloorSortSouth)
		}
		if err := checkRests(f.Pack, i, p.Piece); err != nil {
			return err
		}
		for k, r := range p.rests(f.Pack, topMargin) {
			if !floor.Contains(r.Pos) {
				return fmt.Errorf("piece %d %s: rest %d at (%d,%d) %w", i, p.Piece.Name, k, r.Pos.X, r.Pos.Y, errFloorRestOff)
			}
		}
	}
	return nil
}

// checkEntry finds what is wrong with p's entry, piece i: none, one not the
// catalog's own, a desk, or a seat with no art of its own.
func (p Placed) checkEntry(pack *art.Pack, i int) error {
	e := p.Piece
	switch {
	case e == nil:
		return fmt.Errorf("piece %d: %w", i, errFloorNilPiece)
	case !isCatalogs(pack, e):
		return fmt.Errorf("piece %d %s: %w", i, e.Name, errFloorNotCatalog)
	case e.Has(art.TraitDesk):
		return fmt.Errorf("piece %d %s: %w", i, e.Name, errFloorDesk)
	case e.DwellMS != ([2]int{}) && len(e.Seats) == 0 && !e.HasArt():
		return fmt.Errorf("piece %d %s: %w", i, e.Name, errFloorBareSeat)
	}
	return nil
}

// checkFacing finds a way p, piece i, cannot face. A stop (a nonzero dwell)
// or a body (seats) faces any of the four ways. Any other piece, decor, faces
// South, its only side, or North too where its entry has flip_back, its back.
func (p Placed) checkFacing(i int) error {
	e := p.Piece
	var ok bool
	switch _, named := facingNames[p.Facing]; {
	case e.DwellMS != ([2]int{}) || len(e.Seats) > 0:
		ok = named
	case e.Has(art.TraitFlipBack):
		ok = p.Facing == art.South || p.Facing == art.North
	default:
		ok = p.Facing == art.South
	}
	if !ok {
		return fmt.Errorf("piece %d %s: %s is no way it can face; %w", i, e.Name, facingName(p.Facing), errFloorFacing)
	}
	return nil
}

// checkStanding finds what is wrong with where p, piece i, stands in an office
// of room whose inner area is inner and whose floor starts on row topMargin. A
// piece on the wall keeps to the inner area's columns. One on the band does
// too, and is no stop or body, on no wall, on a band deep enough to hang it
// (checkBand).
// Any other keeps its art inside the inner area and stands on the floor: the
// row its art stands on, its south row, is the top margin or below. Its art may
// reach up onto the apron above, as today's fish tank and floor lamp do.
func (p Placed) checkStanding(room *art.Room, i int, inner Bounds, topMargin int) error {
	if p.OnBand {
		return p.checkBand(room, i, inner, topMargin)
	}
	box := p.visualBox()
	if p.OnWall {
		if box.X < inner.X || box.Right() > inner.Right() {
			return fmt.Errorf("piece %d %s at column %d: %w", i, p.Piece.Name, p.At.X, errFloorOutside)
		}
		return nil
	}
	if !inner.hasInside(box) {
		return fmt.Errorf("piece %d %s at (%d,%d): %w", i, p.Piece.Name, p.At.X, p.At.Y, errFloorOutside)
	}
	if south := box.Y + max(box.H, 1) - 1; south < topMargin {
		return fmt.Errorf("piece %d %s at (%d,%d): its art stands on row %d, above the floor's first, %d: %w",
			i, p.Piece.Name, p.At.X, p.At.Y, south, topMargin, errFloorAboveFloor)
	}
	return nil
}

// checkBand finds what is wrong with p, piece i, hung on the band of an office
// of room whose inner area is inner and whose floor starts on row topMargin: on
// the wall too, a stop or a body, its art off the inner area's columns, or a
// band too short to hang it.
func (p Placed) checkBand(room *art.Room, i int, inner Bounds, topMargin int) error {
	e := p.Piece
	box := p.visualBox()
	switch {
	case p.OnWall:
		return fmt.Errorf("piece %d %s: %w", i, e.Name, errFloorBandWall)
	case len(e.Seats) > 0 || e.DwellMS != ([2]int{}):
		return fmt.Errorf("piece %d %s: %w", i, e.Name, errFloorBandRest)
	case box.X < inner.X || box.Right() > inner.Right():
		return fmt.Errorf("piece %d %s at column %d: %w", i, e.Name, p.At.X, errFloorOutside)
	}
	if y, ok := bandTop(room, topMargin, e.Visual.Y); !ok {
		return fmt.Errorf("piece %d %s, %d tall, from row %d: %w", i, e.Name, e.Visual.Y, y, errFloorBandShort)
	}
	return nil
}

// bandTop is the row the art of a piece h tall hung on the band starts on, on
// a floor of room whose first row is topMargin: its foot the room's notice
// board sill above the band's last row, as today's notice boards hang. False
// where that row would be above the canvas's first, as today hangs no board
// there.
func bandTop(room *art.Room, topMargin, h int) (int, bool) {
	y := WallBandH(room, topMargin) - room.NoticeBoardSill - h
	return y, y >= 0
}

// isCatalogs reports whether e is pack's catalog's own entry, the one paint
// draws by its name, and not one like it.
func isCatalogs(pack *art.Pack, e *art.Furniture) bool { return pack.Catalog()[e.Name] == e }

// restPoses is every pose the figure shows an agent resting in.
var restPoses = []art.Pose{art.PoseSit, art.PoseSide, art.PoseStand, art.PoseStandSide, art.PoseHoldCoffee}

// checkRests finds what keeps an agent from resting at e, piece i: a body's
// seat entry pack's catalog lacks, or a rest whose pose the figure cannot show,
// the body's seat entry's or a stop's own.
func checkRests(pack *art.Pack, i int, e *art.Furniture) error {
	if len(e.Seats) == 0 {
		if e.DwellMS != ([2]int{}) && !slices.Contains(restPoses, e.Pose) {
			return fmt.Errorf("piece %d %s: pose %q %w", i, e.Name, e.Pose, errFloorPose)
		}
		return nil
	}
	seat := pack.Catalog()[e.Seat]
	if seat == nil {
		return fmt.Errorf("piece %d %s: seat %q %w", i, e.Name, e.Seat, errFloorSeatEntry)
	}
	if !slices.Contains(restPoses, seat.Pose) {
		return fmt.Errorf("piece %d %s: seat %s: pose %q %w", i, e.Name, seat.Name, seat.Pose, errFloorPose)
	}
	return nil
}

func (f *Floor) checkRegions(floor Bounds) error {
	names := map[string]bool{}
	for _, r := range f.Regions {
		if r.Name == "" || names[r.Name] {
			return fmt.Errorf("region %q: %w", r.Name, errFloorRegionName)
		}
		names[r.Name] = true
		if r.Bounds.W <= 0 || r.Bounds.H <= 0 {
			return fmt.Errorf("region %q: %w", r.Name, errFloorRegionBox)
		}
		if !floor.hasInside(r.Bounds) {
			return fmt.Errorf("region %q: %w", r.Name, errFloorOutside)
		}
	}
	if !names[f.Lane] {
		return fmt.Errorf("lane %q: %w", f.Lane, errFloorNoRegion)
	}
	return f.checkWalls()
}

// checkWalls finds a wall edge that names no region or side, a door off its
// edge, and a wall that would cut more than its one door: an edge listing two,
// or two edges that are one wall between them.
func (f *Floor) checkWalls() error {
	bounds := f.regionBounds()
	type side struct {
		region string
		side   art.Facing
	}
	sides := map[side]bool{}
	// run is one wall the edges resolve to: its distinct door positions, and the
	// first edge that gave it one (-1 before any).
	type run struct {
		doors []int
		edge  int
	}
	runs := map[WallSegment]*run{}
	// edges is each edge's run so far, by its index into f.Walls.
	edges := make([]WallSegment, 0, len(f.Walls))
	for i, w := range f.Walls {
		b, ok := bounds[w.Region]
		if !ok {
			return fmt.Errorf("wall on region %q: %w", w.Region, errFloorNoRegion)
		}
		seg, ok := edgeOf(b, w.Side)
		if !ok {
			return fmt.Errorf("wall on region %q: side %d %w", w.Region, w.Side, errFloorWallSide)
		}
		for _, d := range w.Doors {
			if d < 0 || d > 100 {
				return fmt.Errorf("wall on region %q: door at %d: %w", w.Region, d, errFloorDoor)
			}
		}
		doors := slices.Compact(slices.Sorted(slices.Values(w.Doors)))
		if len(doors) > 1 {
			return fmt.Errorf("wall on region %q %s: %d doors; %w", w.Region, facingName(w.Side), len(doors), errFloorDoors)
		}
		k := side{w.Region, w.Side}
		if sides[k] {
			return fmt.Errorf("wall on region %q: %w", w.Region, errFloorSideTwice)
		}
		sides[k] = true
		if j := slices.IndexFunc(edges, func(o WallSegment) bool { return crosses(o, seg) }); j >= 0 {
			o := f.Walls[j]
			return fmt.Errorf("walls on regions %q %s and %q %s overlap on %s %d %w",
				o.Region, facingName(o.Side), w.Region, facingName(w.Side), lineName(seg.Axis), seg.Line, errFloorWallsCross)
		}
		edges = append(edges, seg)
		r := runs[seg]
		if r == nil {
			r = &run{edge: -1}
			runs[seg] = r
		}
		for _, d := range doors {
			if slices.Contains(r.doors, d) {
				continue
			}
			if r.edge >= 0 {
				o := f.Walls[r.edge]
				return fmt.Errorf("walls on regions %q %s and %q %s are one wall with %d doors; %w",
					o.Region, facingName(o.Side), w.Region, facingName(w.Side), len(r.doors)+1, errFloorDoors)
			}
			r.doors, r.edge = append(r.doors, d), i
		}
	}
	return nil
}

// crosses reports whether runs a and b lie on one line and share more than the
// one cell where two runs meet end to end, without being one run.
func crosses(a, b WallSegment) bool {
	return a != b && a.Axis == b.Axis && a.Line == b.Line && min(a.End, b.End) > max(a.Start, b.Start)
}

// lineName is what a run along axis lies on: a row or a column.
func lineName(axis Axis) string {
	if axis == Horizontal {
		return "row"
	}
	return "column"
}

// regionBounds is each region's box by its name.
func (f *Floor) regionBounds() map[string]Bounds {
	bounds := make(map[string]Bounds, len(f.Regions))
	for _, r := range f.Regions {
		bounds[r.Name] = r.Bounds
	}
	return bounds
}

func (f *Floor) checkFinishes(floor Bounds) error {
	for i, fin := range f.Finishes {
		switch {
		case fin.Piece == nil:
			return fmt.Errorf("finish %d at (%d,%d): %w", i, fin.Bounds.X, fin.Bounds.Y, errFloorNilPiece)
		case !isCatalogs(f.Pack, fin.Piece):
			return fmt.Errorf("finish %d %s: %w", i, fin.Piece.Name, errFloorNotCatalog)
		case !fin.Piece.Has(art.TraitArea):
			return fmt.Errorf("finish %d %s: %w", i, fin.Piece.Name, errFloorNotArea)
		case fin.Bounds.W <= 0 || fin.Bounds.H <= 0:
			return fmt.Errorf("finish %d %s: %v %w", i, fin.Piece.Name, fin.Bounds, errFloorFinishBox)
		case !floor.hasInside(fin.Bounds):
			return fmt.Errorf("finish %d %s: %w", i, fin.Piece.Name, errFloorOutside)
		case fin.Lead != 0 && !fin.Sorted:
			return fmt.Errorf("finish %d %s: lead %d: %w", i, fin.Piece.Name, fin.Lead, errFloorLeadFlat)
		case fin.Lead < 0:
			return fmt.Errorf("finish %d %s: lead %d: %w", i, fin.Piece.Name, fin.Lead, errFloorLeadBelow)
		}
	}
	return nil
}

// checkThreshold finds what covers the door's threshold cell.
func (f *Floor) checkThreshold(threshold Point) error {
	cell := Bounds{threshold.X, threshold.Y, 1, 1}
	for i, p := range f.Pieces {
		if p.OnWall || p.OnBand {
			continue
		}
		if g, ok := p.paddedGround(); ok && g.Overlaps(cell) {
			return fmt.Errorf("piece %d %s: %w (%d,%d)", i, p.Piece.Name, errFloorThreshold, threshold.X, threshold.Y)
		}
	}
	for i, b := range f.Blocked {
		if b.Overlaps(cell) {
			return fmt.Errorf("blocked box %d: %w (%d,%d)", i, errFloorThreshold, threshold.X, threshold.Y)
		}
	}
	desk := defOf(catalogEntry(f.Pack, "desk"))
	for i, d := range f.Desks {
		if g, ok := desk.groundRect(PivotTopLeft, d.At); ok && padded(Bounds{g.TL.X, g.TL.Y, g.Size.W, g.Size.H}, desk.Pad).Overlaps(cell) {
			return fmt.Errorf("desk %d: %w (%d,%d)", i, errFloorThreshold, threshold.X, threshold.Y)
		}
	}
	return nil
}

// checkSeats finds two exclusive seats on one cell. It runs after checkPieces,
// so every seat's entry is in the catalog.
func (f *Floor) checkSeats(topMargin int) error {
	owner := map[Point]int{}
	for i, p := range f.Pieces {
		if p.Piece == nil {
			continue
		}
		for _, r := range p.rests(f.Pack, topMargin) {
			if !r.Piece.Exclusive {
				continue
			}
			c := r.Pos
			if j, taken := owner[c]; taken && j == i {
				return fmt.Errorf("piece %d has two seats on one cell: %w: %s at (%d,%d)", i, errFloorSeatShared, r.Piece.Name, c.X, c.Y)
			} else if taken {
				return fmt.Errorf("pieces %d and %d: %w: %s at (%d,%d)", j, i, errFloorSeatShared, r.Piece.Name, c.X, c.Y)
			}
			owner[c] = i
		}
	}
	return nil
}

// floorArea is the floor of an office whose inner area is inner: all of it
// below the top margin.
func floorArea(inner Bounds, topMargin int) Bounds {
	return Bounds{inner.X, topMargin, inner.W, inner.Bottom() - topMargin}
}

// hasInside reports whether the box lies within b. A box with no size counts as
// the one cell at its corner.
func (b Bounds) hasInside(box Bounds) bool {
	box.W, box.H = max(box.W, 1), max(box.H, 1)
	return box.X >= b.X && box.Y >= b.Y && box.Right() <= b.Right() && box.Bottom() <= b.Bottom()
}

func padded(b Bounds, pad int) Bounds {
	return Bounds{b.X - pad, b.Y - pad, b.W + 2*pad, b.H + 2*pad}
}

func pivotOf(f *art.Furniture) Pivot {
	if f.Pivot == "top_left" {
		return PivotTopLeft
	}
	return PivotCenter
}

// visualBox is the box the piece's art covers.
func (p Placed) visualBox() Bounds {
	w, h := p.Piece.Visual.X, p.Piece.Visual.Y
	if pivotOf(p.Piece) == PivotTopLeft {
		return Bounds{p.At.X, p.At.Y, w, h}
	}
	return Bounds{p.At.X - w/2, p.At.Y - h/2, w, h}
}

// paddedGround is the ground the piece blocks, its pad included; false for a
// piece with no footprint.
func (p Placed) paddedGround() (Bounds, bool) {
	def := defOf(p.Piece)
	g, ok := def.groundRect(pivotOf(p.Piece), p.At)
	if !ok {
		return Bounds{}, false
	}
	return padded(Bounds{g.TL.X, g.TL.Y, g.Size.W, g.Size.H}, def.Pad), true
}

// standsAt is where the piece's pivot stands on a floor of room whose first
// row is topMargin: At, or for a piece on the wall At's column and the row that puts
// its art's last row on the wall's, the row above the floor, and for one on the
// band At's column and the row bandTop hangs its art from.
func (p Placed) standsAt(room *art.Room, topMargin int) Point {
	if !p.OnWall && !p.OnBand {
		return p.At
	}
	h := p.Piece.Visual.Y
	y := topMargin - h
	if p.OnBand {
		y, _ = bandTop(room, topMargin, h)
	}
	if pivotOf(p.Piece) == PivotCenter {
		y += h / 2
	}
	return Point{p.At.X, y}
}

// rests is the waypoints an agent rests at on the piece, on a floor whose first
// row is topMargin: one a seat, at the entry its seat key names in pack's
// catalog, the seats
// turned to the piece's facing and in turnedSeats's order (the catalog's facing
// South, west to east turned any other way); or,
// where it has no seats but is a stop, one at the middle of its art, facing as
// it does, at its own entry. None where nobody rests on it. A seat whose entry
// the catalog lacks has a nil Piece, which Check refuses.
//
// A stop's waypoint is its art's middle whatever its pivot, as the approach
// scans out from a waypoint to past its art's half-size: a counter pinned by
// its corner is visited from beside it, not from on it.
func (p Placed) rests(pack *art.Pack, topMargin int) []Waypoint {
	at := p.standsAt(pack.Room(), topMargin)
	if len(p.Piece.Seats) == 0 {
		if p.Piece.DwellMS == [2]int{} {
			return nil
		}
		standing := p
		standing.At = at
		box := standing.visualBox()
		return []Waypoint{{Pos: Point{box.X + box.W/2, box.Y + box.H/2}, Facing: p.Facing, Piece: p.Piece}}
	}
	entry := pack.Catalog()[p.Piece.Seat]
	seats := turnedSeats(p.Piece.Seats, p.Facing)
	rests := make([]Waypoint, len(seats))
	for i, t := range seats {
		rests[i] = Waypoint{Pos: Point{at.X + t.DX, at.Y + t.DY}, Facing: t.Facing, Piece: entry}
	}
	return rests
}

// turnedSeats is a body's seats once it faces facing. Facing South, the way the
// catalog writes them, they are the catalog's, in its order: a kitchen island's
// stands come out east and west of it, then its quarter points, as today's do.
// Turned North, East or West (turnSeat), they are taken in the order of where
// they end up, west to east, and north to south where two share a column: a
// couch facing North, as today's lounge does, gives its seats left, middle,
// right, as one facing South does.
func turnedSeats(seats []art.Seat, facing art.Facing) []art.Seat {
	turned := make([]art.Seat, len(seats))
	for i, s := range seats {
		turned[i] = turnSeat(s, facing)
	}
	if facing == art.South {
		return turned
	}
	slices.SortStableFunc(turned, func(a, b art.Seat) int {
		return cmp.Or(cmp.Compare(a.DX, b.DX), cmp.Compare(a.DY, b.DY))
	})
	return turned
}

// The way a seat faces once its body is turned: each map takes the facing the
// catalog gives for a body facing South.
var (
	turnedHalf = map[art.Facing]art.Facing{art.North: art.South, art.South: art.North, art.East: art.West, art.West: art.East}
	turnedEast = map[art.Facing]art.Facing{art.North: art.West, art.South: art.East, art.East: art.North, art.West: art.South}
	turnedWest = map[art.Facing]art.Facing{art.North: art.East, art.South: art.West, art.East: art.South, art.West: art.North}
)

// turnSeat is the seat for a body facing facing: the catalog
// gives them for one facing South. North turns them half a turn, East and West a
// quarter.
func turnSeat(s art.Seat, facing art.Facing) art.Seat {
	switch facing {
	case art.North:
		return art.Seat{DX: -s.DX, DY: -s.DY, Facing: turnedHalf[s.Facing]}
	case art.East:
		return art.Seat{DX: s.DY, DY: -s.DX, Facing: turnedEast[s.Facing]}
	case art.West:
		return art.Seat{DX: -s.DY, DY: s.DX, Facing: turnedWest[s.Facing]}
	case art.South:
	}
	return s
}
