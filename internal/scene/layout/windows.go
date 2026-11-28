package layout

import "tuios-office/internal/scene/art"

// The north wall's floor-to-ceiling windows: where each one stands, in the
// layout's own units, so every painter tiles the same windows and the elevator
// door stands in the last one's slot, on their bottom line.
//
// Each function says which reference function (layout/windows.rs unless
// noted) it ports. Where the reference returns an iterator this returns a
// slice in the same order.
//
// The sizes are the room's (art.Room): window_w, a window's narrowest width,
// frame included, which the wall left over widens, so the skyline detail reads
// the same on every terminal; post_w, the frame post between two slots;
// first_window_x, the first window's left edge, which the neon sign hangs in
// front of; window_edge_margin, the wall east of the door's slot; window_top,
// the windows' top frame row; frame_w, a window's outer frame on every side;
// and trim_h, the rows the band's trim takes at its foot.

// transomPct is where a window's transom crosses it, in percent of its height
// from the top: the office room's transom_pct, which WindowFrame reads until
// the window part carries it (Task 8a).
const transomPct = 70

// WindowBay is one window on the north wall.
type WindowBay struct {
	// X is the window's left edge.
	X int
	// W is the window's width, frame included.
	W int
	// Idx is the window's place in the run, counted from the west.
	Idx int
	// frame is how thick its outer frame is, on every side: its room's.
	frame int
}

// CenterX is the window's middle column, its center mullion (WindowFrame).
func (b WindowBay) CenterX() int { return b.X + b.W/2 }

// Span is the columns the window spans, frame included.
func (b WindowBay) Span() Span { return Span{b.X, b.X + b.W} }

// Panes is the glass columns of its two panes, west then east of the center
// mullion (WindowBay::panes).
func (b WindowBay) Panes() [2]Span {
	mullion := b.CenterX()
	return [2]Span{
		{b.X + b.frame, mullion},
		{mullion + 1, b.Span().End - b.frame},
	}
}

// GlassBox is the glass inside its outer frame over the window rows, its
// mullion and transom included (WindowBay::glass_box): all but its top and
// bottom frame rows (GlassRows). An inverted row span has no height, as the
// reference's saturating_sub gives.
func (b WindowBay) GlassBox(rows Span) Bounds {
	return Bounds{
		X: b.X + b.frame,
		Y: rows.Start + b.frame,
		W: max(b.W-2*b.frame, 0),
		H: max(max(rows.End-rows.Start, 0)-2*b.frame, 0),
	}
}

// doorSlotEast is how far west of the wall's east end room's door slot
// starts: a window's width, and the wall east of it.
func doorSlotEast(room *art.Room) int { return room.WindowW + room.WindowEdgeMargin }

// doorSlotX is the door's slot's left edge on a wall of room spanning the
// columns span: flush with its east margin. False where the wall is too narrow
// to hold it.
func doorSlotX(room *art.Room, span Span) (int, bool) {
	x := span.End - doorSlotEast(room)
	return x, x >= 0 && x >= span.Start
}

// WindowSlots is every window slot a wall of room spanning the columns span
// fits, left to right, ending in the door's, window_w wide: as many windows as
// fit west of it with a post_w post east of each, widened evenly by the wall
// left over, the easternmost taking the columns that don't divide
// (window_slots).
func WindowSlots(room *art.Room, span Span) []WindowBay {
	windowW, postW := room.WindowW, room.PostW
	first := span.Start + room.FirstWindowX
	door, hasDoor := doorSlotX(room, span)
	hasDoor = hasDoor && door >= first
	west := 0
	if hasDoor {
		west = door - first
	}
	windows := west / (windowW + postW)
	spare := west - windows*(windowW+postW)
	narrow := windows - spare%max(windows, 1)
	var out []WindowBay
	x := first
	for idx := range windows {
		w := windowW + spare/windows
		if idx >= narrow {
			w++
		}
		out = append(out, WindowBay{x, w, idx, room.FrameW})
		x += w + postW
	}
	if hasDoor {
		out = append(out, WindowBay{door, windowW, windows, room.FrameW})
	}
	return out
}

// WindowBays is the windows a wall of room spanning the columns span shows,
// left to right: every slot less those door overlaps, whose glass would
// otherwise show through the elevator's frame (window_bays).
func WindowBays(room *art.Room, span, door Span) []WindowBay {
	var out []WindowBay
	for _, b := range WindowSlots(room, span) {
		if b.X >= door.End || b.Span().End <= door.Start {
			out = append(out, b)
		}
	}
	return out
}

// WindowRun is the columns from the first slot's left edge to the last one's
// right, the door's included; the first window alone when none fits
// (window_run).
func WindowRun(room *art.Room, span Span) Span {
	slots := WindowSlots(room, span)
	if len(slots) == 0 {
		x := span.Start + room.FirstWindowX
		return Span{x, x + room.WindowW}
	}
	return Span{slots[0].X, slots[len(slots)-1].Span().End}
}

// WindowPosts is the frame posts between neighboring window slots, left to
// right (window_posts).
func WindowPosts(room *art.Room, span Span) []Span {
	slots := WindowSlots(room, span)
	var out []Span
	for i := 0; i+1 < len(slots); i++ {
		out = append(out, Span{slots[i].Span().End, slots[i+1].X})
	}
	return out
}

// WallSpan is the columns the north wall's windows tile: those inside the
// insets, so its door stands there too (wall_span).
func WallSpan(inner Bounds) Span { return Span{inner.X, inner.Right()} }

// DoorX is the elevator door's left column on a wall of room spanning the
// columns span: centered in the door's slot, which stands even where no window
// run fits west of it (door_x). Like the reference it panics on a wall with no
// room for the slot, which no layout that fits has.
func DoorX(room *art.Room, span Span) int {
	x, ok := doorSlotX(room, span)
	if !ok {
		panic("layout: every wall that lays out holds the door's slot")
	}
	return x + (room.WindowW-room.ElevatorW)/2
}

// DoorRect is the box room's elevator door's art covers when its top-left
// cell is door (SceneLayout::door_rect).
func DoorRect(room *art.Room, door Point) Bounds {
	return Bounds{door.X, door.Y, room.ElevatorW, room.ElevatorH}
}

// WallTrimRow is the wall band's trim row, where the band meets the floor
// (wall_trim_row): room's trim takes the band's last trim_h rows.
func WallTrimRow(room *art.Room, bandH int) int { return max(bandH-room.TrimH, 0) }

// WindowRows is the rows a window spans on a wall band bandH tall, frame
// included: from room's window top down to the band's trim row, so a taller
// terminal gets taller glass (window_rows).
func WindowRows(room *art.Room, bandH int) Span {
	return Span{room.WindowTop, max(WallTrimRow(room, bandH), room.WindowTop)}
}

// GlassRows is the glass rows of a window windowH tall: all but its top and
// bottom frame rows, room's frame deep (glass_rows).
func GlassRows(room *art.Room, windowH int) int { return max(windowH-2*room.FrameW, 0) }

// WindowFrame reports whether the cell (dx, dy) of a window size big is its
// frame, which no glass shows through: its edge, room's frame wide, its center
// mullion or its transom (window_frame).
func WindowFrame(room *art.Room, dx, dy int, size Size) bool {
	w, h, frameW := size.W, size.H, room.FrameW
	return dx < frameW ||
		dx+frameW >= w ||
		dy < frameW ||
		dy+frameW >= h ||
		dx == w/2 ||
		dy == h*transomPct/100
}
