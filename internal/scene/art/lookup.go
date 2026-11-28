package art

// Pack keys the pack's own reading goes by. The keys a theme recolors the art
// in are its furniture part's (world.RecolourFurniture), which the painter
// reads.
const (
	// DeskBulbKey is a desk lamp's bulb, which glows of its own at any hour.
	DeskBulbKey = '9'
	// ClockFaceKey is the wall clock's face, inside its rim.
	ClockFaceKey = 'ц'
)

// Named is the art name names: the piece it keys, or else the [sprites] art of
// that name; nil for neither.
func (k *Pack) Named(name string) *Sprite {
	if p, ok := pieceNamed(name); ok {
		return k.pieces[p]
	}
	return k.sprites[name]
}

// Facing is the way a seat's occupant looks.
type Facing int

// The four ways a seat faces.
const (
	North Facing = iota
	South
	East
	West
)

// deskBezelRaise is how far the monitor bezel stands proud of the desk back,
// above the desk's own row.
const deskBezelRaise = 1

// desk is which desk art a seat faces: only a back-turned seat needs its own,
// since its occupant y-sorts in front and covers the screen.
type desk int

const (
	deskSouth desk = iota // for a seat facing south, east or west
	deskNorth             // for a seat facing north
)

func deskFor(f Facing) desk {
	if f == North {
		return deskNorth
	}
	return deskSouth
}

func (d desk) piece() Piece {
	if d == deskNorth {
		return DeskNorth
	}
	return Desk
}

// bulbCell is the cell, from s's top-left, that the middle of its first
// frame's DeskBulbKey pixels lies in; false for art that draws no bulb.
func bulbCell(s *Sprite) (point, bool) {
	bulb, has := s.palette.IndexOf(DeskBulbKey)
	if !has {
		return point{}, false
	}
	f := s.indexed[0]
	n, sx, sy := 0, 0, 0
	for i, k := range f.idx {
		if int(k) == bulb {
			n++
			sx += i % f.w
			sy += i / f.w
		}
	}
	if n == 0 {
		return point{}, false
	}
	// a pixel's middle, sum/n + 1/2, floored to its cell
	return point{x: (2*sx + n) / (2 * n), y: (2*sy + n) / (2 * n)}, true
}

// drawsFace reports whether dial draws its face (ClockFaceKey) along its middle
// row.
func drawsFace(dial *Sprite) bool {
	face, ok := dial.palette.IndexOf(ClockFaceKey)
	if !ok {
		return false
	}
	f := dial.indexed[0]
	for _, k := range f.idx[f.h/2*f.w : (f.h/2+1)*f.w] {
		if int(k) == face {
			return true
		}
	}
	return false
}
