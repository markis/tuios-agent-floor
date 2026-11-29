package layout

import "tuios-agent-floor/internal/scene/art"

// What a painter or a host reads to lay its chrome over an office: the sign and
// the floor indicator its chrome keeps clear of, and the glass the sky shows
// through.
//
// The wall's hung pieces are the room's (art.Room), as the reference's roster.rs
// gives them: the neon sign's offset from the north-west corner inside the
// insets, its outer size and the frame the painter lights on every side, whose
// interior is the board's text box; and the clock's face, and its top row from
// the north edge inside the insets.

// neonPanel is room's neon sign's outer box on the area inner.
func neonPanel(room *art.Room, inner Bounds) Bounds {
	return Bounds{inner.X + room.NeonPanelX, inner.Y + room.NeonPanelY, room.NeonPanelW, room.NeonPanelH}
}

// BoardPanel is the wall sign's outer box, its glowing frame included, which a
// host's chrome keeps clear of.
func (s *Scene) BoardPanel() Bounds { return neonPanel(s.Room(), s.Inner) }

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
// writes its text across: the door's columns on the room's indicator rows over
// it.
func (s *Scene) FloorIndicator() Bounds {
	door := s.DoorRect()
	rows := FloorIndicatorRows(s.Room(), door.Y, s.Inner.Y)
	return Bounds{door.X, rows.Start, door.W, rows.Len()}
}

// WindowPanes is the glass of each window the north wall shows, left to right,
// in buffer pixels: the box inside the frame, its mullion and transom included.
// The sky shows through it.
func (s *Scene) WindowPanes() []Bounds {
	rows := WindowRows(s.Room(), s.WallBandH())
	bays := s.WindowBays()
	panes := make([]Bounds, 0, len(bays))
	for _, bay := range bays {
		panes = append(panes, bay.GlassBox(rows))
	}
	return panes
}
