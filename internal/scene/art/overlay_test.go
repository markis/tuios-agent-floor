package art

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// overPack loads the test theme "over" from testdata/themes over the embedded
// office pack.
func overPack(t *testing.T) packPair {
	t.Helper()
	base := bundled(t)
	over, err := LoadPackOver(base, os.DirFS("testdata/themes"), "over")
	if err != nil {
		t.Fatal(err)
	}
	return packPair{over, base}
}

// packPair is a theme's pack and the one it builds on.
type packPair struct{ over, base *Pack }

func mustFurniture(p *Pack, name string) *Furniture {
	f, _ := p.Furniture(name)
	return f
}

// A theme's pack replaces what it names and is its base's in all the rest.
func TestAThemesPackBuildsOnItsBase(t *testing.T) {
	pp := overPack(t)
	over, base := pp.over, pp.base
	if got := over.Theme(); got != "over" {
		t.Errorf("Theme() = %q; want over", got)
	}
	checkOverPieces(t, over, base)
	checkOverPalette(t, over, base)
	checkOverSprites(t, over, base)
	checkOverCatalog(t, over, base)
	if !reflect.DeepEqual(over.buildings, base.buildings) || over.cityKeys != base.cityKeys {
		t.Error("the city is not the base's")
	}
	if _, ok := base.Palette().IndexOf('F'); ok || *base.Room() == *over.Room() {
		t.Error("loading over the base changed it")
	}
}

// desk is the theme's own, every other piece the base's, the same art.
func checkOverPieces(t *testing.T, over, base *Pack) {
	t.Helper()
	if over.Piece(Desk) == base.Piece(Desk) {
		t.Error("the theme's desk is the base's art")
	}
	for p := range PieceCount {
		if p != Desk && over.Piece(p) != base.Piece(p) {
			t.Errorf("%s is not the base's", p.Name())
		}
	}
	if over.DeskMark(South, "cup") != base.DeskMark(South, "cup") {
		t.Error("the replaced desk lost its cup mark")
	}
}

// the base's keys keep their indices, and the theme adds one.
func checkOverPalette(t *testing.T, over, base *Pack) {
	t.Helper()
	if _, ok := base.Palette().IndexOf('F'); ok {
		t.Fatal("the office defines F: the test theme would clash")
	}
	if _, ok := over.Palette().IndexOf('F'); !ok {
		t.Error("the theme's palette key is missing")
	}
	want := base.Palette().Resolved()
	if got := over.Palette().Resolved(); !reflect.DeepEqual(got[:len(want)], want) {
		t.Error("a base key changed its color or index")
	}
}

// the theme's own sprite, and one read from the base's sprites/.
func checkOverSprites(t *testing.T, over, base *Pack) {
	t.Helper()
	if over.Sprite("stool") == nil {
		t.Error("the theme's stool is missing")
	}
	if over.Sprite("keepsake") == nil {
		t.Error("a frame file the base alone has was not read")
	}
	for _, n := range []string{"keepsake", "stool"} {
		if base.Sprite(n) != nil {
			t.Errorf("the base gained sprite %s", n)
		}
	}
}

// an entry replaces whole, the rest are the base's.
func checkOverCatalog(t *testing.T, over, base *Pack) {
	t.Helper()
	shelf, was := mustFurniture(over, "bookshelf"), mustFurniture(base, "bookshelf")
	if shelf == nil || was == nil || shelf.Footprint.Y != was.Footprint.Y+1 {
		t.Errorf("bookshelf %+v, was %+v: the entry was not replaced", shelf, was)
	}
	for _, n := range base.FurnitureNames() {
		if n != "bookshelf" && mustFurniture(over, n) != mustFurniture(base, n) {
			t.Errorf("entry %s is not the base's", n)
		}
	}
	if mustFurniture(over, "stool") == nil {
		t.Error("the theme's entry is missing")
	}
}

// A theme's palette adds keys: one the base defines, as a color or a ramp, is
// an error naming both files and both lines.
func TestARedefinedPaletteKeyIsAnError(t *testing.T) {
	base := bundled(t)
	type clash struct{ manifest, key, in, baseLine string }
	const fF = "[palette]\n\"F\" = \"#000000\"\n"
	for name, c := range map[string]clash{
		"a color":           {"[palette]\n\"H\" = \"#000000\"\n", "H", "x/pack.toml:2", "themes/office/pack.toml:3"},
		"a ramp as a color": {"# note\n\n[palette]\n\"h\" = \"#000000\"\n", "h", "x/pack.toml:4", "themes/office/pack.toml:159"},
		"a color as a ramp": {fF + "[ramps]\n\"S\" = { of = \"F\", level = 1 }\n", "S", "x/pack.toml:4", "themes/office/pack.toml:4"},
		"a ramp as a ramp":  {fF + "[ramps]\n\"Y\" = { of = \"F\", level = 1 }\n", "Y", "x/pack.toml:4", "themes/office/pack.toml:160"},
	} {
		_, err := loadPackOver(base, "x/pack.toml", c.manifest, nil)
		if err == nil {
			t.Errorf("%s: loaded", name)
			continue
		}
		for _, want := range []string{c.in, c.baseLine, `"` + c.key + `"`} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v; want it to name %s", name, err, want)
			}
		}
	}
	// a key of a theme in between is a base's too
	mid, err := loadPackOver(base, "x/pack.toml", "[palette]\n\"F\" = \"#ff00ff\"\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = loadPackOver(mid, "y/pack.toml", "\n[palette]\n\"F\" = \"#000000\"\n", nil)
	if err == nil || !strings.Contains(err.Error(), "y/pack.toml:3") || !strings.Contains(err.Error(), "x/pack.toml:2") {
		t.Errorf("a key of the middle theme: %v", err)
	}
	// and a ramp may step from a color the base defines, not from a ramp
	p, err := loadPackOver(base, "x/pack.toml", "[ramps]\n\"F\" = { of = \"S\", level = 2 }\n", nil)
	if err != nil {
		t.Fatalf("a ramp of a base color: %v", err)
	}
	if _, ok := p.Palette().Get('F'); !ok {
		t.Error("the ramp does not resolve")
	}
	if _, err := loadPackOver(base, "x/pack.toml", "[ramps]\n\"F\" = { of = \"h\", level = 2 }\n", nil); err == nil {
		t.Error("a ramp of a base ramp loaded")
	}
}

// A theme's palette that both redefines a base's key and is too full is told
// of the key it redefines: its fix would change the count.
func TestARedefinedKeyIsNamedBeforeAPaletteTooFull(t *testing.T) {
	var full strings.Builder
	full.WriteString("[palette]\n\"H\" = \"#000000\"\n")
	for i := range PaletteCapacity {
		fmt.Fprintf(&full, "\"%c\" = \"#010203\"\n", crowdedKey(i))
	}
	if _, err := loadPackOver(bundled(t), "x/pack.toml", full.String(), nil); err == nil ||
		!errors.Is(err, errKeyRedefined) || !strings.Contains(err.Error(), "x/pack.toml:2") {
		t.Errorf("a redefined key in a palette too full: %v; want the redefinition at x/pack.toml:2", err)
	}
}

// A [room] key of a theme's sets its own field; the others are the base's.
func TestARoomKeyReplacesOnlyItself(t *testing.T) {
	pp := overPack(t)
	over, base := pp.over, pp.base
	a, b := reflect.ValueOf(*over.Room()), reflect.ValueOf(*base.Room())
	for i := range a.NumField() {
		name := a.Type().Field(i).Name
		same := a.Field(i).Int() == b.Field(i).Int()
		if (name == "ClockY") == same {
			t.Errorf("%s: theme %d, base %d", name, a.Field(i).Int(), b.Field(i).Int())
		}
	}
	if over.Room().ClockY != 9 {
		t.Errorf("clock_y = %d; want 9", over.Room().ClockY)
	}
	// a value is checked where it is read, against the whole room
	for name, c := range map[string]struct{ room, want string }{
		"out of range": {"[room]\nclock_w = 0\n", "x/pack.toml:2"},
		"unknown":      {"\n[room]\nnope = 1\n", "x/pack.toml:3"},
		"disagrees":    {"[room]\nwindow_w = 1\n", "x/pack.toml:1"},
	} {
		_, err := loadPackOver(base, "x/pack.toml", c.room, nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want an error at %s", name, err, c.want)
		}
	}
}

// A frame is read from the theme's own sprites/, then from its base's, and an
// error names a frame neither has.
func TestAnOverlayReadsFramesOwnFirstThenTheBases(t *testing.T) {
	base := bundled(t)
	fsys := fstest.MapFS{
		"t/pack.toml": {Data: []byte("[sprites.a]\nframes = [\"own.sprite\"]\nframe_ms = 1\n" +
			"[sprites.b]\nframes = [\"bookshelf.sprite\"]\nframe_ms = 1\n")},
		"t/sprites/own.sprite":       {Data: []byte("@frame 0\nH\n")},
		"t/sprites/bookshelf.sprite": {Data: []byte("@frame 0\nH K\nS H\n")},
	}
	p, err := LoadPackOver(base, fsys, "t")
	if err != nil {
		t.Fatal(err)
	}
	if w := p.Sprite("b").FrameAt(0).W(); w != 2 {
		t.Errorf("sprite b is %d wide; want the theme's own bookshelf.sprite, 2", w)
	}
	bad := fstest.MapFS{"t/pack.toml": {Data: []byte("[sprites.a]\nframes = [\"nowhere.sprite\"]\nframe_ms = 1\n")}}
	if _, err := LoadPackOver(base, bad, "t"); err == nil || !strings.Contains(err.Error(), "nowhere.sprite") {
		t.Errorf("a frame nobody has: %v", err)
	}
	if _, err := LoadPackOver(base, fstest.MapFS{}, "t"); err == nil {
		t.Error("a theme with no manifest loaded")
	}
}

// Nothing an overlay manifest says panics the load: hostile tables, and the
// test theme's own manifest mangled byte by byte.
func TestAMangledOverlayNeverPanics(t *testing.T) {
	base := bundled(t)
	src, err := os.ReadFile("testdata/themes/over/pack.toml")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, n := range []string{"desk.sprite", "stool.sprite"} {
		b, err := os.ReadFile("testdata/themes/over/sprites/" + n)
		if err != nil {
			t.Fatal(err)
		}
		files[n] = string(b)
	}
	read := lookupIn(files)
	if _, err := loadPackOver(base, "t/pack.toml", string(src), read); err != nil {
		t.Fatalf("the unmangled theme does not load: %v", err)
	}
	for _, m := range []string{
		"", "[palette]", "palette = 1", "[palette]\n\"\" = \"#000000\"", "[palette]\n\"H\" = 1", "[ramps]\n\"F\" = {}",
		"[ramps]\n\"F\" = { of = \"\", level = 1 }", "[ramps]\n\"H\" = { of = \"H\", level = 1 }",
		"[room]\nclock_y = 9223372036854775807", "[room]\nclock_y = []", "[furniture]\nx = 1", "[furniture.bookshelf]",
		"[furniture.x]\nsprite = \"nope\"", "[animations.desk]", "[animations.nope]\nframes = [\"desk.sprite\"]\nframe_ms = 1",
		"[city]\nwall = \"F\"", "[buildings.a]\nsprite = \"desk.sprite\"\nplanes = [\"mid\"]", "[sprites.\"\"]",
		strings.Repeat("[room]\n", 50), "[palette]\n" + strings.Repeat("\"a\" = \"#000000\"\n", 100), "\xff\xfe",
	} {
		_, _ = loadPackOver(base, "t/pack.toml", m, read)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	loaded := 0
	for range 1000 {
		b := bytes.Clone(src)
		for range 1 + rng.IntN(2) {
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
		if _, err := loadPackOver(base, "t/pack.toml", string(b), read); err == nil {
			loaded++
		}
	}
	t.Logf("%d of 1000 mangled overlays load", loaded)
	if loaded < 1 {
		t.Errorf("none of 1000 mangled overlays load (%d)", loaded)
	}
}

// Every mistake in a theme's pack over its base names the file it is in and
// the line it is on: the overlay's manifest, its own frame file, or the
// base's frame file it read where it has none of its own; and a base's entry
// that seats at an entry the overlay replaced names the replacement's line.
func TestEveryMistakeInAnOverlayNamesItsFileAndLine(t *testing.T) {
	var crowded strings.Builder
	crowded.WriteString("\n[palette]\n")
	for i := range PaletteCapacity {
		fmt.Fprintf(&crowded, "\"%c\" = \"#010203\"\n", crowdedKey(i))
	}
	const (
		manifest = "t/" + manifestName
		own      = "t/" + spritesDir + "/own.sprite"
		keepsake = officeDir + "/" + spritesDir + "/keepsake.sprite"
	)
	for _, c := range []struct {
		name, manifest string
		// named and line are the file and line the error starts with:
		// the manifest where named is "".
		named string
		line  int
	}{
		{name: "not TOML", manifest: "[palette]\n\"F\" = \"#ff00ff\" x\n", line: 2},
		{name: "a malformed color", manifest: "[palette]\n\"F\" = \"#ff00f\"\n", line: 2},
		{name: "a palette key of two characters", manifest: "\n[palette]\n\"FF\" = \"#ff00ff\"\n", line: 3},
		{name: "a palette too full over its base", manifest: crowded.String(), line: 2},
		{name: "a ramp of a base's ramp", manifest: "[ramps]\n\"F\" = { of = \"h\", level = 2 }\n", line: 2},
		{name: "a ramp of level 0", manifest: "\n[ramps]\n\"F\" = { of = \"S\", level = 0 }\n", line: 3},
		{name: "an animation of no piece", manifest: "\n[animations.nope]\nframes = [\"own.sprite\"]\nframe_ms = 1\n", line: 2},
		{name: "a sprite with no frame time", manifest: "\n[sprites.a]\nframes = [\"own.sprite\"]\n", line: 2},
		{name: "a frame file nobody has", manifest: "[sprites.a]\nframes = [\"gone.sprite\"]\nframe_ms = 1\n", line: 2},
		{
			name: "a bad pixel in its own frame file", manifest: "[sprites.a]\nframes = [\"bad.sprite\"]\nframe_ms = 1\n",
			named: "t/sprites/bad.sprite", line: 2,
		},
		{
			name: "a bad pixel in a frame file only its base has", manifest: "[sprites.a]\nframes = [\"keepsake.sprite\"]\nframe_ms = 1\n",
			named: keepsake, line: 2,
		},
		{name: "a desk with no cup", manifest: "\n[animations.desk]\nframes = [\"cupless.sprite\"]\nframe_ms = 600\n", line: 3},
		{name: "an unknown material", manifest: "[city]\nglow = \"+\"\n", line: 2},
		{name: "a building in no plane", manifest: "[buildings.a]\nsprite = \"own.sprite\"\nplanes = []\n", line: 3},
		{name: "an unknown furniture key", manifest: "[furniture.stool]\nsprite = \"desk\"\nroom = 1\n", line: 3},
		{name: "an unknown painter", manifest: "\n[furniture.stool]\npainter = \"trash_can\"\n", line: 3},
		{
			name: "a base's seat at an entry it replaced", manifest: "# no dwell\n\n[furniture.couch_seat]\nsprite = \"desk\"\nvisual = [1, 1]\n",
			line: 3,
		},
		{
			name: "a meeting sofa of two seats",
			manifest: "\n[furniture.meeting_sofa]\nsprite = \"desk\"\nvisual = [1, 1]\nseat = \"meeting_sofa_seat\"\n" +
				"seats = [\n  { dx = -3, dy = 0, facing = \"south\" },\n  { dx = 3, dy = 0, facing = \"south\" },\n]\n",
			line: 6,
		},
	} {
		fsys := officePackFS(t)
		fsys[keepsake] = &fstest.MapFile{Data: []byte("@frame 0\nQQ\n")}
		base, err := LoadPack(fsys, officeDir)
		if err != nil {
			t.Fatal(err)
		}
		desk := string(fsys[officeDir+"/"+spritesDir+"/desk.sprite"].Data)
		fsys[manifest] = &fstest.MapFile{Data: []byte(c.manifest)}
		fsys[own] = &fstest.MapFile{Data: []byte("@frame 0\nH\n")}
		fsys["t/sprites/bad.sprite"] = &fstest.MapFile{Data: []byte("@frame 0\nQQ\n")}
		fsys["t/sprites/cupless.sprite"] = &fstest.MapFile{Data: []byte(strings.Replace(desk, "@mark cup 2 2\n", "", 1))}
		named := cmp.Or(c.named, manifest)
		want := fmt.Sprintf("%s:%d: ", named, c.line)
		pack, err := LoadPackOver(base, fsys, "t")
		switch {
		case err == nil || pack != nil:
			t.Errorf("%s: loaded", c.name)
		case !strings.HasPrefix(err.Error(), want):
			t.Errorf("%s: got %q, want it to start %q", c.name, err, want)
		}
	}
}

// The layout seats three across from the meeting sofa's seats and panics on any
// other count, so the pack refuses one at load, and names the entry's seats.
func TestAMeetingSofaWithoutThreeSeatsIsALoadError(t *testing.T) {
	fsys := officePackFS(t)
	base, err := LoadPack(fsys, officeDir)
	if err != nil {
		t.Fatal(err)
	}
	fsys["t/"+manifestName] = &fstest.MapFile{Data: []byte("[furniture.meeting_sofa]\nsprite = \"desk\"\nvisual = [1, 1]\n" +
		"seat = \"meeting_sofa_seat\"\nseats = [{ dx = 0, dy = 0, facing = \"south\" }, { dx = 4, dy = 0, facing = \"south\" }]\n")}
	pack, err := LoadPackOver(base, fsys, "t")
	if err == nil || pack != nil {
		t.Fatalf("loaded: %v", err)
	}
	const want = "t/" + manifestName + ":5: [furniture.meeting_sofa] is the meeting sofa and must have 3 seats, not 2"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
}
