package layout

import (
	"errors"
	"fmt"

	"tuios-office/internal/scene/art"
)

// Placed is one catalog piece standing on a floor.
type Placed struct {
	Piece *art.Furniture
	At    Point // where its pivot stands: its center or its top-left, as the entry says
	// Facing is the way the piece faces. Its zero value is North: set South for a
	// piece that has no back, or it is invalid.
	Facing art.Facing
	// Optional is the rank a piece drops at while the office is sealed: 0 never
	// drops; rank 1 drops first, then 2, and so on.
	Optional int
	// OnWall hangs the piece on the north wall: At.Y is ignored and its foot
	// stands on the wall's last row.
	OnWall bool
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
	Doors  []int      // each a percent along the edge, 0..100
}

// Finish is a flat area drawn under everything: a rug, a mat, the runner.
type Finish struct {
	Piece  *art.Furniture // an entry with the area trait
	Bounds Bounds
}

// Floor is one floor at one pane size, as a layout resolves to it.
type Floor struct {
	Viewport Viewport
	Desks    []HomeDesk
	Pieces   []Placed
	Regions  []Region
	Walls    []WallEdge
	Finishes []Finish
	Blocked  []Bounds // floor nobody walks on that is no wall and no piece
	Lane     string   // the region that is the lane
	MaxDesks *int     // the cap on desks; nil seats every desk
}

var facingNames = map[art.Facing]string{art.North: "north", art.South: "south", art.East: "east", art.West: "west"}

// What can be wrong with a floor.
var (
	errFloorViewport   = errors.New("viewport seats no office")
	errFloorNoDesks    = errors.New("floor has no desk")
	errFloorOutside    = errors.New("lies outside the floor")
	errFloorNilPiece   = errors.New("has no catalog entry")
	errFloorFacing     = errors.New("must face south: a piece with no seats, desk or back view has no other side")
	errFloorRegionName = errors.New("region needs a name no other region has")
	errFloorRegionBox  = errors.New("region box is empty")
	errFloorNoRegion   = errors.New("names no region")
	errFloorDoor       = errors.New("door is not a percent from 0 to 100")
	errFloorSideTwice  = errors.New("region has two walls on one side")
	errFloorNotArea    = errors.New("finish piece has no area trait")
	errFloorThreshold  = errors.New("covers the door's threshold")
	errFloorSeatShared = errors.New("shares a seat cell")
)

// Check reports what is wrong with f before anything is built from it, the first
// problem in the order of the rules; nil where nothing is. It never panics.
func (f *Floor) Check() error {
	inner, ok := f.Viewport.Inner()
	if !ok {
		return fmt.Errorf("%w: %dx%d with insets %+v leaves no inner area",
			errFloorViewport, f.Viewport.Size.W, f.Viewport.Size.H, f.Viewport.Insets)
	}
	topMargin := topMarginOf(f.Viewport.Size.H, inner.Y)
	dw, ok := doorOf(topMargin, inner)
	if !ok || topMargin >= inner.Bottom() {
		return fmt.Errorf("%w: %dx%d has no floor below its wall",
			errFloorViewport, f.Viewport.Size.W, f.Viewport.Size.H)
	}
	floor := Bounds{inner.X, topMargin, inner.W, inner.Bottom() - topMargin}

	if err := f.checkDesks(floor); err != nil {
		return err
	}
	if err := f.checkPieces(inner, floor); err != nil {
		return err
	}
	if err := f.checkRegions(floor); err != nil {
		return err
	}
	if err := f.checkFinishes(floor); err != nil {
		return err
	}
	if err := f.checkThreshold(dw.threshold); err != nil {
		return err
	}
	return f.checkSeats()
}

func (f *Floor) checkDesks(floor Bounds) error {
	if len(f.Desks) == 0 {
		return errFloorNoDesks
	}
	visual := defOf(catalogEntry("desk")).Visual
	for i, d := range f.Desks {
		if box := boxed(d.At, visual); !floor.hasInside(box) {
			return fmt.Errorf("desk %d at (%d,%d): %w", i, d.At.X, d.At.Y, errFloorOutside)
		}
	}
	return nil
}

func (f *Floor) checkPieces(inner, floor Bounds) error {
	for i, p := range f.Pieces {
		if p.Piece == nil {
			return fmt.Errorf("piece %d: %w", i, errFloorNilPiece)
		}
		box := p.visualBox()
		if p.OnWall {
			if box.X < inner.X || box.Right() > inner.Right() {
				return fmt.Errorf("piece %d %s at column %d: %w", i, p.Piece.Name, p.At.X, errFloorOutside)
			}
		} else if !floor.hasInside(box) {
			return fmt.Errorf("piece %d %s at (%d,%d): %w", i, p.Piece.Name, p.At.X, p.At.Y, errFloorOutside)
		}
		if p.Facing != art.South && len(p.Piece.Seats) == 0 &&
			!p.Piece.Has(art.TraitDesk) && !p.Piece.Has(art.TraitFlipBack) {
			return fmt.Errorf("piece %d %s: facing %s; %w", i, p.Piece.Name, facingNames[p.Facing], errFloorFacing)
		}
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
	type side struct {
		region string
		side   art.Facing
	}
	sides := map[side]bool{}
	for _, w := range f.Walls {
		if !names[w.Region] {
			return fmt.Errorf("wall on region %q: %w", w.Region, errFloorNoRegion)
		}
		for _, d := range w.Doors {
			if d < 0 || d > 100 {
				return fmt.Errorf("wall on region %q: door at %d: %w", w.Region, d, errFloorDoor)
			}
		}
		k := side{w.Region, w.Side}
		if sides[k] {
			return fmt.Errorf("wall on region %q: %w", w.Region, errFloorSideTwice)
		}
		sides[k] = true
	}
	return nil
}

func (f *Floor) checkFinishes(floor Bounds) error {
	for i, fin := range f.Finishes {
		switch {
		case fin.Piece == nil:
			return fmt.Errorf("finish %d at (%d,%d): %w", i, fin.Bounds.X, fin.Bounds.Y, errFloorNilPiece)
		case !fin.Piece.Has(art.TraitArea):
			return fmt.Errorf("finish %d %s: %w", i, fin.Piece.Name, errFloorNotArea)
		case !floor.hasInside(fin.Bounds):
			return fmt.Errorf("finish %d %s: %w", i, fin.Piece.Name, errFloorOutside)
		}
	}
	return nil
}

// checkThreshold finds what covers the door's threshold cell.
func (f *Floor) checkThreshold(threshold Point) error {
	cell := Bounds{threshold.X, threshold.Y, 1, 1}
	for i, p := range f.Pieces {
		if p.OnWall {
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
	desk := defOf(catalogEntry("desk"))
	for i, d := range f.Desks {
		if g, ok := desk.groundRect(PivotTopLeft, d.At); ok && padded(Bounds{g.TL.X, g.TL.Y, g.Size.W, g.Size.H}, desk.Pad).Overlaps(cell) {
			return fmt.Errorf("desk %d: %w (%d,%d)", i, errFloorThreshold, threshold.X, threshold.Y)
		}
	}
	return nil
}

// checkSeats finds two exclusive seats on one cell.
func (f *Floor) checkSeats() error {
	owner := map[Point]int{}
	for i, p := range f.Pieces {
		if p.Piece == nil {
			continue
		}
		entry, cells := p.seatCells()
		if entry == nil || !entry.Exclusive {
			continue
		}
		for _, c := range cells {
			if j, taken := owner[c]; taken && j == i {
				return fmt.Errorf("piece %d has two seats on one cell: %w: %s at (%d,%d)", i, errFloorSeatShared, entry.Name, c.X, c.Y)
			} else if taken {
				return fmt.Errorf("pieces %d and %d: %w: %s at (%d,%d)", j, i, errFloorSeatShared, entry.Name, c.X, c.Y)
			}
			owner[c] = i
		}
	}
	return nil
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

// seatCells is the entry an agent rests at on the piece and the cells it does
// so on: the piece's seats turned to its facing, or its own cell where it has no
// seats but is a stop. Nil where nobody rests on it.
func (p Placed) seatCells() (*art.Furniture, []Point) {
	if len(p.Piece.Seats) == 0 {
		if p.Piece.DwellMS == [2]int{} {
			return nil, nil
		}
		return p.Piece, []Point{p.At}
	}
	entry := art.BundledFurniture()[p.Piece.Seat]
	if entry == nil {
		entry = p.Piece
	}
	cells := make([]Point, len(p.Piece.Seats))
	for i, s := range p.Piece.Seats {
		t := turnSeat(s, p.Facing)
		cells[i] = Point{p.At.X + t.DX, p.At.Y + t.DY}
	}
	return entry, cells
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
