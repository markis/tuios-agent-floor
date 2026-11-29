package art

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"tuios-agent-floor/internal/agent"
)

// Room is the room a pack's theme draws: the north wall and its windows, the
// sign, the door and the clock hung on it, the notice board, and where a figure
// stands and sits at a desk. [room] in pack.toml holds one key for each field,
// its name in snake_case. Every value is in buffer pixels (a column, or a
// half-block row) unless its name says otherwise.
type Room struct {
	// The wall band.
	WallBandToTopMargin int // carpet apron rows under the wall band, above the floor's top margin
	TrimH               int // rows the band's trim takes at its foot
	WallDepthPct        int // the wall's depth, in percent of the viewport's height

	// The windows, in slots along the wall.
	WindowTop        int // the windows' top frame row; the wall rows above it stand bare
	WindowW          int // a window's narrowest width, frame included
	PostW            int // the frame post between two window slots
	FirstWindowX     int // the first window's left edge
	WindowEdgeMargin int // the wall east of the door's slot
	FrameW           int // a window's outer frame, on every side

	// The neon sign: its offset from the north-west corner inside the insets,
	// its outer size, and the frame lit on every side.
	NeonPanelX      int
	NeonPanelY      int
	NeonPanelW      int
	NeonPanelH      int
	NeonPanelBorder int

	// The elevator door, which stands in the last window's slot, and what
	// hangs over it.
	ElevatorW                int
	ElevatorH                int
	DoorThresholdClearancePx int // how far south of the floor line a figure enters
	FloorIndicatorRows       int // the rows the floor indicator writes across, over the door

	// The wall clock's face, and its top row from the north edge inside the
	// insets.
	ClockW int
	ClockH int
	ClockY int

	// The notice board.
	NoticeBoardSill int // rows from the board's foot up off the band's trim
	NoticeBoardGap  int // clear columns the board keeps from its neighbors

	// A figure, and where it stands and sits at a desk.
	DeskWalkYOff        int // a south-facing seat's row, south of its desk's top-left
	DeskWalkYOffBack    int // a north-facing seat's row, south of its desk's top-left
	WalkingYOff         int // a walker's sprite top, north of where it stands: its height
	SeatRenderYOff      int // a back-view sitter's sprite top, north of its seat
	SeatedZOff          int // how far south of their seat a sitter on seated furniture sorts
	ScreenGlassColStart int // the first column of the north desk's screen glass, on its art
	ScreenGlassColEnd   int // the last column of that glass
	CharacterSpriteW    int // a character's sprite, where no frame of the pack is at hand, and the widest the loader lets a figure's frame be
	CharacterSpriteH    int // its height, the same way: the tallest the loader lets a figure's frame be
	DeskW               int // a desk's body width in slot units, the pods' pitch

	// Layout spacings.
	SeatNudgePx         int // half the span of a desk's seeded seat nudge: a seat sits within this many columns of its desk's middle
	ChairBackTopDY      int // rows from a north-facing desk's top down to its task chair's backrest top
	MeetingChairTableDX int // columns from a meeting table's center to each head-of-table chair, mirrored
	PodDecorBaseDY      int // rows from an aisle slot's center down to the row its decor stands on
}

// NeonPanelInnerW is the sign's dark interior's width, the board's usable
// text width: its outer width less its border on either side.
func (r *Room) NeonPanelInnerW() int { return r.NeonPanelW - 2*r.NeonPanelBorder }

// NeonPanelInnerH is the sign's dark interior's height.
func (r *Room) NeonPanelInnerH() int { return r.NeonPanelH - 2*r.NeonPanelBorder }

// NeonDoorWallW is the narrowest wall whose door's slot stands clear of the
// neon: the sign, and the door's slot east of it.
func (r *Room) NeonDoorWallW() int {
	return r.NeonPanelX + r.NeonPanelW + r.WindowW + r.WindowEdgeMargin
}

// BadgeCells is a badge's width in cells, its marker included: its desk's
// width, and the cells a badge may run past it.
func (r *Room) BadgeCells() int { return r.DeskW + badgeOverhang }

// Room is the room's geometry, from the manifest's [room]: the pack's own, which
// every office laid out from it reads. Never mutate it.
func (k *Pack) Room() *Room { return &k.room }

// badgeOverhang is the cells a badge may run past its desk's width.
const badgeOverhang = 4

// maxRoomPx is the most a value of [room] may be: far past any room a terminal
// shows, and small enough that sums and products of a few stay far from
// overflowing.
const maxRoomPx = 1 << 10

// What can be wrong with [room].
var (
	errRoomKey     = errors.New("has an unknown key")
	errRoomMissing = errors.New("is missing")
	errRoomRange   = errors.New("is not from")
	errRoomBorder  = errors.New("leaves the")
	errRoomDoor    = errors.New("is wider than window_w")
	errRoomGlass   = errors.New("is before screen_glass_col_start")
	errRoomSeat    = errors.New("is less than walking_y_off")
	errRoomBadge   = errors.New("makes a badge")
)

// manifestError is what is wrong on a line of a pack's manifest.
type manifestError struct {
	file string
	line int
	err  error
}

func (e *manifestError) Error() string { return fmt.Sprintf("%s:%d: %v", e.file, e.line, e.err) }

func (e *manifestError) Unwrap() error { return e.err }

// tableError is err, about key in the manifest's [table], or about the table
// itself where key is "": loadPack finds its line (manifestLine).
type tableError struct {
	table, key string
	err        error
}

func (e *tableError) Error() string { return e.err.Error() }

func (e *tableError) Unwrap() error { return e.err }

// inTable is err, about key in [table].
func inTable(table, key string, err error) error {
	return &tableError{table: table, key: key, err: err}
}

// roomKey is a key of [room]: the field it sets, and the least and the most it
// may be.
type roomKey struct {
	name     string
	field    *int
	min, max int
}

// keys are r's keys, each setting its field of r, in the order [room] lists
// them.
func (r *Room) keys() []roomKey {
	const px, pct = maxRoomPx, 100
	return []roomKey{
		{"wall_band_to_top_margin", &r.WallBandToTopMargin, 0, px},
		{"trim_h", &r.TrimH, 0, px},
		{"wall_depth_pct", &r.WallDepthPct, 0, pct},
		{"window_top", &r.WindowTop, 0, px},
		{"window_w", &r.WindowW, 1, px},
		{"post_w", &r.PostW, 0, px},
		{"first_window_x", &r.FirstWindowX, 0, px},
		{"window_edge_margin", &r.WindowEdgeMargin, 0, px},
		{"frame_w", &r.FrameW, 0, px},
		{"neon_panel_x", &r.NeonPanelX, 0, px},
		{"neon_panel_y", &r.NeonPanelY, 0, px},
		{"neon_panel_w", &r.NeonPanelW, 1, px},
		{"neon_panel_h", &r.NeonPanelH, 1, px},
		{"neon_panel_border", &r.NeonPanelBorder, 0, px},
		{"elevator_w", &r.ElevatorW, 1, px},
		{"elevator_h", &r.ElevatorH, 1, px},
		{"door_threshold_clearance_px", &r.DoorThresholdClearancePx, 0, px},
		{"floor_indicator_rows", &r.FloorIndicatorRows, 1, px},
		{"clock_w", &r.ClockW, 1, px},
		{"clock_h", &r.ClockH, 1, px},
		{"clock_y", &r.ClockY, 0, px},
		{"notice_board_sill", &r.NoticeBoardSill, 0, px},
		{"notice_board_gap", &r.NoticeBoardGap, 0, px},
		{"desk_walk_y_off", &r.DeskWalkYOff, 0, px},
		{"desk_walk_y_off_back", &r.DeskWalkYOffBack, 0, px},
		{"walking_y_off", &r.WalkingYOff, 0, px},
		{"seat_render_y_off", &r.SeatRenderYOff, 0, px},
		{"seated_z_off", &r.SeatedZOff, 0, px},
		{"screen_glass_col_start", &r.ScreenGlassColStart, 0, px},
		{"screen_glass_col_end", &r.ScreenGlassColEnd, 0, px},
		{"character_sprite_w", &r.CharacterSpriteW, 1, px},
		{"character_sprite_h", &r.CharacterSpriteH, 1, px},
		{"desk_w", &r.DeskW, 1, px},
		{"seat_nudge_px", &r.SeatNudgePx, 0, px},
		{"chair_back_top_dy", &r.ChairBackTopDY, 0, px},
		{"meeting_chair_table_dx", &r.MeetingChairTableDX, 0, px},
		{"pod_decor_base_dy", &r.PodDecorBaseDY, 0, px},
	}
}

// buildRoomOver is the room [room] sets, over base's (nil for none): values are
// its keys as the decode read them from src, the text of the manifest file. A
// key is required only where there is no base to take it from, and each error
// names the line it is about: the key's, or the table's for a key it lacks (the
// first line where there is no table).
func buildRoomOver(base *Room, file, src string, values map[string]int) (Room, error) {
	var r Room
	if base != nil {
		r = *base
	}
	keys := r.keys()
	at := func(key string, err error) error {
		return &manifestError{file: file, line: manifestLine(src, "room", key), err: err}
	}
	for _, name := range sortedKeys(values) {
		if !slices.ContainsFunc(keys, func(k roomKey) bool { return k.name == name }) {
			return Room{}, at(name, fmt.Errorf("[room] %w %q", errRoomKey, name))
		}
	}
	for _, k := range keys {
		v, ok := values[k.name]
		if !ok && base != nil {
			continue
		}
		if !ok {
			return Room{}, at("", fmt.Errorf("[room] %w %s", errRoomMissing, k.name))
		}
		if v < k.min || v > k.max {
			return Room{}, at(k.name, fmt.Errorf("[room] %s %d %w %d to %d", k.name, v, errRoomRange, k.min, k.max))
		}
		*k.field = v
	}
	if key, err := r.check(); err != nil {
		return Room{}, at(key, err)
	}
	return r, nil
}

// check is the first of r's values that disagrees with another, and why.
func (r *Room) check() (string, error) {
	switch {
	case 2*r.NeonPanelBorder >= min(r.NeonPanelW, r.NeonPanelH):
		return "neon_panel_border", fmt.Errorf("[room] neon_panel_border %d %w %dx%d sign no dark interior",
			r.NeonPanelBorder, errRoomBorder, r.NeonPanelW, r.NeonPanelH)
	case r.ElevatorW > r.WindowW:
		return "elevator_w", fmt.Errorf("[room] elevator_w %d %w %d: the door stands in a window's slot",
			r.ElevatorW, errRoomDoor, r.WindowW)
	case r.ScreenGlassColEnd < r.ScreenGlassColStart:
		return "screen_glass_col_end", fmt.Errorf("[room] screen_glass_col_end %d %w %d",
			r.ScreenGlassColEnd, errRoomGlass, r.ScreenGlassColStart)
	case r.DeskWalkYOffBack < r.WalkingYOff:
		// the seated sprite's top-left would clamp and land off its chair
		return "desk_walk_y_off_back", fmt.Errorf("[room] desk_walk_y_off_back %d %w %d: a north-facing sitter would land off its chair",
			r.DeskWalkYOffBack, errRoomSeat, r.WalkingYOff)
	case r.BadgeCells() >= agent.MaxFieldChars:
		// A decoded label ends in an ellipsis only past agent.MaxFieldChars
		// chars, and a badge keeps no more chars than cells: a badge under
		// that never shows the mark.
		return "desk_w", fmt.Errorf("[room] desk_w %d %w %d cells wide, and it must be under agent.MaxFieldChars (%d), "+
			"or a cut name shows its ellipsis", r.DeskW, errRoomBadge, r.BadgeCells(), agent.MaxFieldChars)
	}
	return "", nil
}

// manifestLine is the line of src that sets key in [table], or that opens
// [table] where key is "" or no line sets it, or else the first table under
// it ([animations] is only its [animations.<piece>]); 1 where src has none.
// A key or a part of a table's name may be quoted: "e" is e, and
// [buildings."curtain@4x"] is buildings.curtain@4x.
func manifestLine(src, table, key string) int {
	n, _ := keyLine(src, table, key)
	return n
}

// keyLine is manifestLine, and whether a line of src sets key.
func keyLine(src, table, key string) (int, bool) {
	cur, tableAt, underAt, n := "", 0, 0, 0
	for l := range strings.Lines(src) {
		n++
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			cur = tableName(l)
			switch {
			case cur == table && tableAt == 0:
				tableAt = n
			case strings.HasPrefix(cur, table+".") && underAt == 0:
				underAt = n
			}
			continue
		}
		if k, ok := keyOf(l); ok && key != "" && cur == table && k == key {
			return n, true
		}
	}
	return max(cmp.Or(tableAt, underAt), 1), false
}

// tableName is the name of the table the header line l opens, each part of
// it unquoted: [a."b.c"] is a.b.c. The name ends at the first ']' outside
// quotes, before any comment after it.
func tableName(l string) string {
	var (
		parts  []string
		part   strings.Builder
		quoted bool
	)
	for _, r := range strings.TrimLeft(l, "[") {
		switch {
		case r == '"':
			quoted = !quoted
		case quoted:
			part.WriteRune(r)
		case r == '.' || r == ']':
			parts = append(parts, strings.TrimSpace(part.String()))
			part.Reset()
			if r == ']' {
				return strings.Join(parts, ".")
			}
		default:
			part.WriteRune(r)
		}
	}
	return strings.Join(append(parts, strings.TrimSpace(part.String())), ".")
}

// keyOf is the key the line l sets, unquoted ("e" and 'e' are e); false for
// a line that sets none.
func keyOf(l string) (string, bool) {
	for _, quote := range []string{`"`, `'`} {
		if rest, ok := strings.CutPrefix(l, quote); ok {
			k, after, closed := strings.Cut(rest, quote)
			return k, closed && strings.HasPrefix(strings.TrimSpace(after), "=")
		}
	}
	k, _, ok := strings.Cut(l, "=")
	return strings.TrimSpace(k), ok
}
