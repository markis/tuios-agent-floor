package layout

// What a painter or a host reads to lay its chrome over an office: the sign and
// the floor indicator its chrome keeps clear of, and the glass the sky shows
// through.

// The wall's hung pieces, in px, as the reference's roster.rs gives them. The
// neon sign's offset from the north-west corner inside the insets and its
// outer size come first, then the clock face; NeonDoorWallW follows.
const (
	NeonPanelX = 1
	NeonPanelY = 1
	// NeonPanelW is the sign's outer width. A pixel column is a terminal cell
	// column in the half-block flush, so it is a cell width too.
	NeonPanelW = 30
	NeonPanelH = 8
	// NeonPanelBorder is the frame thickness the painter lights on every side;
	// the interior below derives from it, so it matches the pixels left dark.
	NeonPanelBorder = 1
	// NeonPanelInnerW is the dark interior's width, the board's usable text width.
	NeonPanelInnerW = NeonPanelW - 2*NeonPanelBorder
	// NeonPanelInnerH is the dark interior's height.
	NeonPanelInnerH = NeonPanelH - 2*NeonPanelBorder

	// clockW and clockH are the wall clock's face; clockY is its top row from
	// the north edge inside the insets.
	clockW = 7
	clockH = 7
	clockY = 1

	// NeonDoorWallW is the narrowest wall whose door's slot stands clear of the
	// neon.
	NeonDoorWallW = NeonPanelX + NeonPanelW + doorSlotEast
)

var clockSize = Size{clockW, clockH}

// neonPanel is the neon sign's outer box.
func neonPanel(inner Bounds) Bounds {
	return Bounds{inner.X + NeonPanelX, inner.Y + NeonPanelY, NeonPanelW, NeonPanelH}
}

// BoardPanel is the wall sign's outer box, its glowing frame included, which a
// host's chrome keeps clear of.
func (s *Scene) BoardPanel() Bounds { return neonPanel(s.Inner) }

// TextArea is the area the world text keeps to: Inner, open to the largest
// coordinate past a side no inset covers, where text runs on into the host's own
// margin.
func (s *Scene) TextArea() Bounds {
	area := s.Inner
	if area.Right() == s.BufW {
		area.W = maxCoord - area.X
	}
	if area.Bottom() == s.BufH {
		area.H = maxCoord - area.Y
	}
	return area
}

// FloorIndicator is the cell over the elevator door that the floor indicator
// writes its text across: the door's columns on the two rows of the cell above
// its own.
func (s *Scene) FloorIndicator() Bounds {
	door := s.DoorRect()
	rows := FloorIndicatorRows(door.Y, s.Inner.Y)
	return Bounds{door.X, rows.Start, door.W, rows.Len()}
}

// WindowPanes is the glass of each window the north wall shows, left to right,
// in buffer pixels: the box inside the frame, its mullion and transom included.
// The sky shows through it.
func (s *Scene) WindowPanes() []Bounds {
	rows := WindowRows(s.WallBandH())
	bays := s.WindowBays()
	panes := make([]Bounds, 0, len(bays))
	for _, bay := range bays {
		panes = append(panes, bay.GlassBox(rows))
	}
	return panes
}
