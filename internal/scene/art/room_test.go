package art

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
)

// fillerRoom is a [room] of today's values, which filledManifest carries.
const fillerRoom = `[room]
wall_band_to_top_margin = 4
trim_h = 1
wall_depth_pct = 30
window_top = 1
window_w = 22
post_w = 3
first_window_x = 3
window_edge_margin = 2
frame_w = 1
neon_panel_x = 1
neon_panel_y = 1
neon_panel_w = 30
neon_panel_h = 8
neon_panel_border = 1
elevator_w = 16
elevator_h = 14
door_threshold_clearance_px = 4
floor_indicator_rows = 2
clock_w = 7
clock_h = 7
clock_y = 1
notice_board_sill = 2
notice_board_gap = 1
desk_walk_y_off = 4
desk_walk_y_off_back = 12
walking_y_off = 12
seat_render_y_off = 7
seated_z_off = 2
screen_glass_col_start = 4
screen_glass_col_end = 9
character_sprite_w = 8
character_sprite_h = 12
desk_w = 10
seat_nudge_px = 2
chair_back_top_dy = 6
meeting_chair_table_dx = 9
pod_decor_base_dy = 4
`

// lineIn is the 1-based line of src that holds want, 0 where none does.
func lineIn(src, want string) int {
	for i, l := range strings.Split(src, "\n") {
		if l == want {
			return i + 1
		}
	}
	return 0
}

// A pack is a directory: its manifest, and the frame files it names in sprites/.
func TestAPackLoadsFromItsDirectory(t *testing.T) {
	m, files := filledManifest("")
	fsys := fstest.MapFS{"themes/x/pack.toml": {Data: []byte(m)}}
	for name, src := range files {
		fsys["themes/x/sprites/"+name] = &fstest.MapFile{Data: []byte(src)}
	}
	pack, err := LoadPack(fsys, "themes/x")
	if err != nil {
		t.Fatal(err)
	}
	if got := pack.Room().WindowW; got != 22 {
		t.Errorf("window_w is %d, want 22", got)
	}
	if _, err := LoadPack(fsys, "themes/y"); err == nil || !strings.Contains(err.Error(), "themes/y/pack.toml") {
		t.Errorf("a directory with no manifest: got %v", err)
	}
	// a frame file beside the manifest, not in sprites/, is none of the pack's
	fsys["themes/x/filler.sprite"] = fsys["themes/x/sprites/filler.sprite"]
	delete(fsys, "themes/x/sprites/filler.sprite")
	var missing *missingFrameError
	if _, err := LoadPack(fsys, "themes/x"); !errors.As(err, &missing) || missing.file != "filler.sprite" {
		t.Errorf("a frame outside sprites/: got %v", err)
	}
}

// A frame file is named by its plain name: a path would reach out of sprites/.
func TestAFrameNamedByAPathIsRefused(t *testing.T) {
	for _, name := range []string{"../pack.toml", "sub/filler.sprite", "..", "", `a\b.sprite`} {
		m, files := filledManifest("[sprites.lamp]\nframes = [" + fmt.Sprintf("%q", name) + "]\nframe_ms = 1\n")
		fsys := fstest.MapFS{"t/pack.toml": {Data: []byte(m)}, "t/sprites/sub/filler.sprite": {Data: []byte(files["filler.sprite"])}}
		for n, src := range files {
			fsys["t/sprites/"+n] = &fstest.MapFile{Data: []byte(src)}
		}
		_, err := LoadPack(fsys, "t")
		if !errors.Is(err, errFrameName) {
			t.Errorf("frame %q: got %v", name, err)
		}
	}
}

// Every field of Room has the key in [room] its name spells, and each key sets
// a field of its own.
func TestEveryRoomFieldHasItsKey(t *testing.T) {
	var r Room
	keys := r.keys()
	if n := reflect.TypeFor[Room]().NumField(); len(keys) != n {
		t.Fatalf("[room] has %d keys, Room %d fields", len(keys), n)
	}
	for i, k := range keys {
		*k.field = i + 1
	}
	v := reflect.ValueOf(r)
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		at := int(v.Field(i).Int()) - 1
		if at < 0 {
			t.Errorf("no key sets Room.%s", name)
			continue
		}
		if key := keys[at].name; strings.ReplaceAll(key, "_", "") != strings.ToLower(name) {
			t.Errorf("Room.%s is set by %q", name, key)
		}
	}
}

// The room's derived values follow the values they come from.
func TestTheRoomDerivesItsSizes(t *testing.T) {
	m, files := filledManifest("")
	m = strings.Replace(m, "neon_panel_w = 30\n", "neon_panel_w = 40\n", 1)
	m = strings.Replace(m, "neon_panel_border = 1\n", "neon_panel_border = 2\n", 1)
	m = strings.Replace(m, "desk_w = 10\n", "desk_w = 12\n", 1)
	pack, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err != nil {
		t.Fatal(err)
	}
	r := pack.Room()
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"NeonPanelInnerW", r.NeonPanelInnerW(), 36},
		{"NeonPanelInnerH", r.NeonPanelInnerH(), 4},
		{"NeonDoorWallW", r.NeonDoorWallW(), 1 + 40 + 22 + 2},
		{"BadgeCells", r.BadgeCells(), 12 + 4},
	} {
		if c.got != c.want {
			t.Errorf("%s is %d, want %d", c.name, c.got, c.want)
		}
	}
}

// What can be wrong with [room], each with its own error, on the line that is
// wrong.
func TestWhatIsWrongWithARoomNamesItsLine(t *testing.T) {
	tests := []struct {
		name, from, to string
		// line is the text of the line the error names
		line string
		want error
		says string
	}{
		{"an unknown key", "trim_h = 1\n", "trim_h = 1\ntrim = 1\n", "trim = 1", errRoomKey, `[room] has an unknown key "trim"`},
		{"a missing key", "trim_h = 1\n", "", "[room]", errRoomMissing, "[room] is missing trim_h"},
		{"a negative value", "frame_w = 1\n", "frame_w = -1\n", "frame_w = -1", errRoomRange, "[room] frame_w -1 is not from 0 to 1024"},
		{"a size of nothing", "window_w = 22\n", "window_w = 0\n", "window_w = 0", errRoomRange, "[room] window_w 0 is not from 1 to 1024"},
		{
			"a size past any room", "elevator_h = 14\n", "elevator_h = 1025\n", "elevator_h = 1025", errRoomRange,
			"[room] elevator_h 1025 is not from 1 to 1024",
		},
		{
			"a percent past the whole", "wall_depth_pct = 30\n", "wall_depth_pct = 101\n", "wall_depth_pct = 101", errRoomRange,
			"[room] wall_depth_pct 101 is not from 0 to 100",
		},
		{
			"a border that fills the sign", "neon_panel_border = 1\n", "neon_panel_border = 4\n", "neon_panel_border = 4", errRoomBorder,
			"[room] neon_panel_border 4 leaves the 30x8 sign no dark interior",
		},
		{
			"a door wider than its window", "elevator_w = 16\n", "elevator_w = 23\n", "elevator_w = 23", errRoomDoor,
			"[room] elevator_w 23 is wider than window_w 22",
		},
		{
			"glass that ends before it starts", "screen_glass_col_end = 9\n", "screen_glass_col_end = 3\n", "screen_glass_col_end = 3", errRoomGlass,
			"[room] screen_glass_col_end 3 is before screen_glass_col_start 4",
		},
		{
			"a north seat above a walker's offset", "desk_walk_y_off_back = 12\n", "desk_walk_y_off_back = 11\n", "desk_walk_y_off_back = 11",
			errRoomSeat, "[room] desk_walk_y_off_back 11 is less than walking_y_off 12",
		},
		{
			"a desk whose badge outgrows a name", "desk_w = 10\n", "desk_w = 76\n", "desk_w = 76", errRoomBadge,
			fmt.Sprintf("[room] desk_w 76 makes a badge 80 cells wide, and it must be under agent.MaxFieldChars (%d)", agent.MaxFieldChars),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, files := filledManifest("")
			edited := strings.Replace(m, tc.from, tc.to, 1)
			if edited == m {
				t.Fatalf("the manifest holds no %q", tc.from)
			}
			err := loadErr(t, edited, files)
			if !errors.Is(err, tc.want) {
				t.Errorf("got %v; want %v", err, tc.want)
			}
			line := lineIn(edited, tc.line)
			if want := fmt.Sprintf("%s:%d: %s", manifestName, line, tc.says); line == 0 || !strings.HasPrefix(err.Error(), want) {
				t.Errorf("got %q; want it to start %q", err, want)
			}
		})
	}
}

// A pack with no [room] names the first key it lacks, on the first line.
func TestAPackWithoutARoomIsRefused(t *testing.T) {
	m, files := filledManifest("")
	err := loadErr(t, strings.Replace(m, fillerRoom, "", 1), files)
	if want := manifestName + ":1: [room] is missing wall_band_to_top_margin"; !errors.Is(err, errRoomMissing) || err.Error() != want {
		t.Errorf("got %v; want %s", err, want)
	}
}

// Each limit holds at its edge: the widest desk a badge allows, the thickest
// border, the widest door and the narrowest glass. The filler's north seat is
// already the least, at walking_y_off.
func TestARoomAtItsLimitsLoads(t *testing.T) {
	m, files := filledManifest("")
	m = strings.Replace(m, "desk_w = 10\n", fmt.Sprintf("desk_w = %d\n", agent.MaxFieldChars-badgeOverhang-1), 1)
	m = strings.Replace(m, "neon_panel_border = 1\n", "neon_panel_border = 3\n", 1)
	m = strings.Replace(m, "elevator_w = 16\n", "elevator_w = 22\n", 1)
	m = strings.Replace(m, "screen_glass_col_end = 9\n", "screen_glass_col_end = 4\n", 1)
	if _, err := loadPackOver(nil, manifestName, m, lookupIn(files)); err != nil {
		t.Fatal(err)
	}
}

// A value that is no whole number is refused by the decode, and the error
// names its line.
func TestARoomValueThatIsNoWholeNumberNamesItsLine(t *testing.T) {
	m, files := filledManifest("")
	for _, c := range []struct{ from, to, line string }{
		{"window_w = 22\n", "window_w = \"22\"\n", `window_w = "22"`},
		{"window_w = 22\n", "window_w = 22.5\n", "window_w = 22.5"},
		{"desk_w = 10\n", "desk_w = 10\n[room.more]\nx = 1\n", "[room.more]"},
	} {
		edited := strings.Replace(m, c.from, c.to, 1)
		err := loadErr(t, edited, files)
		want := fmt.Sprintf("%s:%d: ", manifestName, lineIn(edited, c.line))
		if !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: got %v; want it to hold %q", c.line, err, want)
		}
	}
}

// An error's line is found past what may surround a key: a comment after its
// table's name, spaces round it, a comment after its value. A key no line sets
// names its table's line, and a table src lacks the first line.
func TestManifestLineFindsAKeysLine(t *testing.T) {
	const src = "[palette]\nx = 1\n[room] # after [city]\n  x   =  2 # x = 3\n[[more]]\nx = 4\n"
	for _, c := range []struct {
		table, key string
		want       int
	}{
		{"room", "x", 4}, {"room", "y", 3}, {"room", "", 3}, {"palette", "x", 2}, {"more", "x", 6}, {"city", "x", 1},
	} {
		if got := manifestLine(src, c.table, c.key); got != c.want {
			t.Errorf("[%s] %q is on line %d, want %d", c.table, c.key, got, c.want)
		}
	}
}

// roomSection is the bundled manifest's [room], up to the next table or the end.
func roomSection(t *testing.T) string {
	t.Helper()
	b, err := fs.ReadFile(assets.FS, officeDir+"/"+manifestName)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	start := strings.Index(src, "\n[room]\n")
	if start < 0 {
		t.Fatal("the bundled manifest has no [room]")
	}
	section := src[start+1:]
	if end := strings.Index(section, "\n["); end >= 0 {
		section = section[:end+1]
	}
	return section
}

// Nothing a [room] says panics the load: hostile tables, and the bundled
// [room] mangled byte by byte.
func TestAMangledRoomNeverPanics(t *testing.T) {
	m, files := filledManifest("")
	if !strings.Contains(m, fillerRoom) {
		t.Fatal("the filled manifest holds no filler room to replace")
	}
	// at the top, where a key is no table's
	roomless := strings.Replace(m, fillerRoom, "", 1)
	for _, room := range []string{
		"", "[room]", "room = 1", "room = []", "[[room]]\nwindow_w = 1", "[room]\nwindow_w = 9223372036854775807",
		"[room]\nwindow_w = -9223372036854775808", "[room]\nwindow_w = 1e300", "[room]\nwindow_w = []",
		"[room]\nwindow_w = {}", "[room.window_w]", "[room]\n\"\" = 1", "[room]\n\xff = 1", "[room]\nwindow_w = 1\nwindow_w = 2",
		strings.Repeat("[room]\n", 50), "[room]\n" + strings.Repeat("a = 1\n", 1000),
	} {
		if _, err := loadPackOver(nil, manifestName, room+"\n"+roomless, lookupIn(files)); err == nil {
			t.Errorf("hostile [room] %q loaded", room)
		}
	}
	section := roomSection(t)
	rng := rand.New(rand.NewPCG(3, 4))
	loaded := 0
	for range 500 {
		b := []byte(section)
		for range 1 + rng.IntN(3) {
			i := rng.IntN(len(b))
			switch rng.IntN(3) {
			case 0:
				b[i] = byte(rng.IntN(256))
			case 1:
				b = append(b[:i], b[i+1:]...)
			default:
				b = append(b[:i], append([]byte{"#[]=\"-.\n0123456789"[rng.IntN(17)]}, b[i:]...)...)
			}
		}
		if _, err := loadPackOver(nil, manifestName, strings.Replace(m, fillerRoom, string(b), 1), lookupIn(files)); err == nil {
			loaded++
		}
	}
	// mangled rooms none of which load would test only the decode
	t.Logf("%d of 500 mangled rooms load", loaded)
	if loaded < 5 {
		t.Errorf("only %d of 500 mangled rooms load", loaded)
	}
}
