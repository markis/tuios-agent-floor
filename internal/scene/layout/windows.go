package layout

// The north wall's floor-to-ceiling windows: where each one stands, in the
// layout's own units, so every painter tiles the same windows and the elevator
// door stands in the last one's slot, on their bottom line.
//
// Each function says which reference function (layout/windows.rs unless
// noted) it ports. Where the reference returns an iterator this returns a
// slice in the same order.

// WindowW is a window's narrowest width, frame included: the wall left over
// widens them all, so the skyline detail reads the same on every terminal.
const WindowW = 22

// postW is the frame post between two window slots.
const postW = 3

// firstWindowX is the first window's left edge; the neon sign hangs in front
// of it.
const firstWindowX = 3

// doorInset is the door's inset from its slot's west edge, centring it in the
// slot.
const doorInset = (WindowW - ElevatorW) / 2

// windowEdgeMargin is the wall east of the door's slot.
const windowEdgeMargin = 2

// doorSlotEast is how far west of the wall's east end the door's slot starts.
const doorSlotEast = WindowW + windowEdgeMargin

// WindowTop is the windows' top frame row; one wall row stands above it.
const WindowTop = 1

// frameW is how thick a window's outer frame is, on every side.
const frameW = 1

// TrimH is the rows the wall band's trim takes at its foot.
const TrimH = 1

// transomPct is where a window's transom crosses it, in percent of its height
// from the top.
const transomPct = 70

// WindowBay is one window on the north wall.
type WindowBay struct {
	// X is the window's left edge.
	X int
	// W is the window's width, frame included.
	W int
	// Idx is the window's place in the run, counted from the west.
	Idx int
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
		{b.X + frameW, mullion},
		{mullion + 1, b.Span().End - frameW},
	}
}

// GlassBox is the glass inside its outer frame over the window rows, its
// mullion and transom included (WindowBay::glass_box). An inverted row span
// has no height, as the reference's saturating_sub gives.
func (b WindowBay) GlassBox(rows Span) Bounds {
	return Bounds{
		X: b.X + frameW,
		Y: rows.Start + frameW,
		W: max(b.W-2*frameW, 0),
		H: GlassRows(max(rows.End-rows.Start, 0)),
	}
}

// doorSlotX is the door's slot's left edge on a wall spanning the columns
// span: flush with its east margin. False where the wall is too narrow to hold
// it.
func doorSlotX(span Span) (int, bool) {
	x := span.End - doorSlotEast
	return x, x >= 0 && x >= span.Start
}

// WindowSlots is every window slot a wall spanning the columns span fits, left
// to right, ending in the door's, WindowW wide: as many windows as fit west of
// it with a postW post east of each, widened evenly by the wall left over, the
// easternmost taking the columns that don't divide (window_slots).
func WindowSlots(span Span) []WindowBay {
	first := span.Start + firstWindowX
	door, hasDoor := doorSlotX(span)
	hasDoor = hasDoor && door >= first
	west := 0
	if hasDoor {
		west = door - first
	}
	windows := west / (WindowW + postW)
	spare := west - windows*(WindowW+postW)
	narrow := windows - spare%max(windows, 1)
	var out []WindowBay
	x := first
	for idx := range windows {
		w := WindowW + spare/windows
		if idx >= narrow {
			w++
		}
		out = append(out, WindowBay{x, w, idx})
		x += w + postW
	}
	if hasDoor {
		out = append(out, WindowBay{door, WindowW, windows})
	}
	return out
}

// WindowBays is the windows a wall spanning the columns span shows, left to
// right: every slot less those door overlaps, whose glass would otherwise show
// through the elevator's frame (window_bays).
func WindowBays(span, door Span) []WindowBay {
	var out []WindowBay
	for _, b := range WindowSlots(span) {
		if b.X >= door.End || b.Span().End <= door.Start {
			out = append(out, b)
		}
	}
	return out
}

// WindowRun is the columns from the first slot's left edge to the last one's
// right, the door's included; the first window alone when none fits
// (window_run).
func WindowRun(span Span) Span {
	slots := WindowSlots(span)
	if len(slots) == 0 {
		x := span.Start + firstWindowX
		return Span{x, x + WindowW}
	}
	return Span{slots[0].X, slots[len(slots)-1].Span().End}
}

// WindowPosts is the frame posts between neighboring window slots, left to
// right (window_posts).
func WindowPosts(span Span) []Span {
	slots := WindowSlots(span)
	var out []Span
	for i := 0; i+1 < len(slots); i++ {
		out = append(out, Span{slots[i].Span().End, slots[i+1].X})
	}
	return out
}

// WallSpan is the columns the north wall's windows tile: those inside the
// insets, so its door stands there too (wall_span).
func WallSpan(inner Bounds) Span { return Span{inner.X, inner.Right()} }

// DoorX is the elevator door's left column on a wall spanning the columns
// span: centered in the door's slot, which stands even where no window run fits
// west of it (door_x). Like the reference it panics on a wall with no room for
// the slot, which no layout that fits has.
func DoorX(span Span) int {
	x, ok := doorSlotX(span)
	if !ok {
		panic("layout: every wall that lays out holds the door's slot")
	}
	return x + doorInset
}

// DoorRect is the box the elevator door's art covers when its top-left cell is
// door (SceneLayout::door_rect).
func DoorRect(door Point) Bounds {
	return Bounds{door.X, door.Y, ElevatorW, ElevatorH}
}

// WallTrimRow is the wall band's trim row, where the band meets the floor
// (wall_trim_row).
func WallTrimRow(bandH int) int { return max(bandH-TrimH, 0) }

// WindowRows is the rows a window spans on a wall band bandH tall, frame
// included: from WindowTop down to the band's trim row, so a taller terminal
// gets taller glass (window_rows).
func WindowRows(bandH int) Span {
	return Span{WindowTop, max(WallTrimRow(bandH), WindowTop)}
}

// GlassRows is the glass rows of a window windowH tall: all but its top and
// bottom frame rows (glass_rows).
func GlassRows(windowH int) int { return max(windowH-2*frameW, 0) }

// WindowFrame reports whether the cell (dx, dy) of a window size big is its
// frame, which no glass shows through: its edge, its center mullion or its
// transom (window_frame).
func WindowFrame(dx, dy int, size Size) bool {
	w, h := size.W, size.H
	return dx < frameW ||
		dx+frameW >= w ||
		dy < frameW ||
		dy+frameW >= h ||
		dx == w/2 ||
		dy == h*transomPct/100
}
