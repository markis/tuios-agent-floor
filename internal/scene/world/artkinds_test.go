package world

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/internal/scene/rng"
)

// spriteOf is a one-frame sprite of rows, each a row of palette keys with no
// spaces between them, as a .sprite file writes it.
func spriteOf(rows ...string) []byte {
	var b strings.Builder
	b.WriteString("@frame 0\n")
	for _, r := range rows {
		b.WriteString(strings.Join(strings.Split(r, ""), " "))
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// box is a w by h sprite's rows: H round its edge, fill inside.
func box(w, h int, fill string) []string {
	rows := make([]string, h)
	for y := range rows {
		if y == 0 || y == h-1 {
			rows[y] = strings.Repeat("H", w)
			continue
		}
		rows[y] = "H" + strings.Repeat(fill, w-2) + "H"
	}
	return rows
}

// artPack is a pack.toml naming art sprite files, each a [sprites] art of its
// own name.
func artPack(names ...string) []byte {
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "[sprites.%s]\nframes = [\"%s.sprite\"]\nframe_ms = 600\n\n", n, n)
	}
	return []byte(b.String())
}

// skyView is a sky with the office's values.
const skyView = `[parts.view]
kind = "sky"
sky_bands = 4
blaze_min = 0.05
blaze_share = 0.35
blaze = "#ffa03c"
blaze_lean = [0.4, 0.25, 0.1]
sun_tint = "#fff6e0"
horizon_at = 0.7
night_ground_dim = 0.45
daylight_ground_lift = 0.22
object_wash_share = 0.55
star_min = 0.15
ground_tint_share = 0.15
twilight_share = 0.5
star_color = "#ffffff"
star_alpha_max = 0.55
star_sparsity = 47
star_cycle_base_beats = 16
star_cycle_span_beats = 24
star_twinkle_shown = 7
star_twinkle_phases = 10
disc_radius = 5.0
glow_radius = 3.0
glow_alpha = 0.55
horizon_frac = 0.55
arc_rise_frac = 0.80
min_disc_vis = 0.08
horizon_fade = 0.1
moon_shadow = "#1e2234"
cloud_day = ["#fffbf2", "#e7ebf3", "#b0bdd6"]
cloud_sunset = ["#ffc292", "#dea8a8", "#7a6492"]
cloud_night = ["#b2bcd6", "#424a62", "#222638"]
city_glow = "#684a3e"
city_glow_step = 0.16
glow_night = 0.5
glow_grain = 9.0
glow_share = 0.5
cloud_sky_mix = [0.55, 0.25, 0.0]

[parts.view.ground_tints]
clear = "#fffcf0"
rain = "#bec8dc"
storm = "#8c91a5"
snow = "#dce6fa"
fog = "#e4e5e9"
overcast = "#d2d2d7"
windy = "#f8f8f5"
smog = "#d7c8a5"
`

// artFile is a theme on the office that draws every part an art kind can
// from its own pack's art, and looks out on a sky with no city.
const artFile = `base = "office"
variants = ["day"]

[parts.floor]
kind = "tiles"
sprite = "planks"

[parts.wall]
kind = "tiles"
sprite = "plaster"

[parts.window]
kind = "sprite"
sprite = "arch"

[parts.sign]
kind = "sprite"
sprite = "board"
ink = "ui.neon_brand"
alert_ink = "ui.neon_alert"

[parts.clock]
kind = "sprite-hands"
sprite = "brass"
hand = "office.clock_hand"
hour_reach = 1
minute_reach = 2
diagonal_minute_reach = 1

` + skyView

// artFS is the office with the theme art beside it: artFile, its pack's art
// (the office's room's sizes: a 22-wide window, a 30x8 sign and a 7x7 clock)
// and its one variant.
func artFS(tb testing.TB) fstest.MapFS {
	tb.Helper()
	fsys := officeFS(tb)
	files := map[string][]byte{
		"theme.toml":             []byte(artFile),
		"pack.toml":              artPack("planks", "plaster", "arch", "board", "brass"),
		"sprites/planks.sprite":  spriteOf("HK", "KH"),
		"sprites/plaster.sprite": spriteOf("HHH", "KKK", "SSS"),
		"sprites/arch.sprite":    spriteOf(box(5, 5, ".")...),
		"sprites/board.sprite":   spriteOf(box(30, 8, "K")...),
		"sprites/brass.sprite":   spriteOf(box(7, 7, "K")...),
		"variants/day.toml":      fsys["themes/office/variants/normal.toml"].Data,
	}
	for name, data := range files {
		fsys["themes/art/"+name] = &fstest.MapFile{Data: data}
	}
	return fsys
}

func TestEachArtKindLoads(t *testing.T) {
	w, err := testLoader(artFS(t)).load("art")
	if err != nil {
		t.Fatal(err)
	}
	p := &w.Parts
	kinds := map[string]string{
		"floor": p.Floor.Kind, "wall": p.Wall.Kind, "window": p.Window.Kind,
		"view": p.View.Kind, "sign": p.Sign.Kind, "clock": p.Clock.Kind,
	}
	want := map[string]string{
		"floor": "tiles", "wall": "tiles", "window": "sprite", "view": "sky", "sign": "sprite", "clock": "sprite-hands",
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("kinds %v, want %v", kinds, want)
	}
	values := []any{p.Floor.Tiles, p.Wall.Tiles, p.Window.Sprite, p.Sign.Sprite, p.Clock.SpriteHands}
	wantValues := []any{
		&Tiles{"planks"}, &Tiles{"plaster"}, &SpriteWindow{"arch"},
		&SpriteSign{"board", "ui.neon_brand", "ui.neon_alert"},
		&SpriteHands{Sprite: "brass", Hand: "office.clock_hand", Hands: Hands{1, 2, 1}},
	}
	if !reflect.DeepEqual(values, wantValues) {
		t.Errorf("values %+v, want %+v", values, wantValues)
	}
	if p.Floor.Speckle != nil || p.Wall.Band != nil || p.Window.Frame != nil || p.View.CitySky != nil ||
		p.Sign.Neon != nil || p.Clock.Dial != nil {
		t.Error("a part holds the values of a kind it is not")
	}
	office, err := testLoader(artFS(t)).load("office")
	if err != nil {
		t.Fatal(err)
	}
	if p.View.TheSky() != p.View.Sky || *p.View.Sky != office.Parts.View.CitySky.Sky {
		t.Error("a sky of the office's values is not the office's city-sky's sky")
	}
	if office.Parts.View.TheSky() != &office.Parts.View.CitySky.Sky {
		t.Error("a city-sky's sky is not its own")
	}
}

// What is wrong with an art kind's art is refused as the theme loads, at the
// line that names it: art the pack lacks, art of the wrong size, a tile with a
// hole and an ink that is no color.
func TestAnArtKindsArtIsCheckedAsTheThemeLoads(t *testing.T) {
	const file = "themes/art/theme.toml"
	for _, c := range []struct {
		name     string
		old, new string // an edit of artFile
		sprite   string // a sprite file to write over, with data
		data     []byte
		want     error
		line     string // the line of artFile the error names
	}{
		{name: "a floor the pack lacks", old: `sprite = "planks"`, new: `sprite = "parquet"`, want: errArt, line: `sprite = "planks"`},
		{name: "a wall the pack lacks", old: `sprite = "plaster"`, new: `sprite = "stucco"`, want: errArt, line: `sprite = "plaster"`},
		{name: "a window the pack lacks", old: `sprite = "arch"`, new: `sprite = "oriel"`, want: errArt, line: `sprite = "arch"`},
		{name: "a sign the pack lacks", old: `sprite = "board"`, new: `sprite = "plaque"`, want: errArt, line: `sprite = "board"`},
		{name: "a clock the pack lacks", old: `sprite = "brass"`, new: `sprite = "sundial"`, want: errArt, line: `sprite = "brass"`},
		{name: "a floor tile with a hole", sprite: "planks", data: spriteOf("HK", "K."), want: errArt, line: `sprite = "planks"`},
		{
			name: "a wall tile with a hole", sprite: "plaster", data: spriteOf("HHH", "K.K", "SSS"),
			want: errArt, line: `sprite = "plaster"`,
		},
		{
			name: "a window wider than the room's narrowest", sprite: "arch", data: spriteOf(box(23, 5, ".")...),
			want: errArt, line: `sprite = "arch"`,
		},
		{
			name: "a sign narrower than the room's panel", sprite: "board", data: spriteOf(box(29, 8, "K")...),
			want: errArt, line: `sprite = "board"`,
		},
		{
			name: "a sign shorter than the room's panel", sprite: "board", data: spriteOf(box(30, 7, "K")...),
			want: errArt, line: `sprite = "board"`,
		},
		{
			name: "a clock smaller than the room's", sprite: "brass", data: spriteOf(box(7, 6, "K")...),
			want: errArt, line: `sprite = "brass"`,
		},
		{
			name: "a clock wider than the room's", sprite: "brass", data: spriteOf(box(8, 7, "K")...),
			want: errArt, line: `sprite = "brass"`,
		},
		{
			name: "an ink that is no color", old: `ink = "ui.neon_brand"`, new: `ink = "ui.neon"`,
			want: errInvalid, line: `ink = "ui.neon_brand"`,
		},
		{
			name: "an alert ink that is a list", old: `alert_ink = "ui.neon_alert"`, new: `alert_ink = "office.city_lit_windows"`,
			want: errInvalid, line: `alert_ink = "ui.neon_alert"`,
		},
		{
			name: "a hand that is no color", old: `hand = "office.clock_hand"`, new: `hand = "clock_hand"`,
			want: errInvalid, line: `hand = "office.clock_hand"`,
		},
		{name: "a clock with no hands", old: "hour_reach = 1\n", new: "", want: errMissing, line: "[parts.clock]"},
		{
			name: "a sky with a city's key", old: "sky_bands = 4", new: "lit_day_pct = 4\nsky_bands = 4",
			want: errUnknownKey, line: "sky_bands = 4",
		},
		{name: "a sky missing a key", old: "star_min = 0.15\n", new: "", want: errMissing, line: "[parts.view]"},
		{
			name: "a sky that twinkles more than it can", old: "star_twinkle_shown = 7", new: "star_twinkle_shown = 11",
			want: errInvalid, line: "star_twinkle_shown = 7",
		},
	} {
		fsys := artFS(t)
		if c.old != "" {
			if !strings.Contains(artFile, c.old) {
				t.Errorf("%s: the art theme holds no %q", c.name, c.old)
				continue
			}
			fsys["themes/art/theme.toml"] = &fstest.MapFile{Data: []byte(strings.Replace(artFile, c.old, c.new, 1))}
		}
		if c.sprite != "" {
			fsys["themes/art/sprites/"+c.sprite+".sprite"] = &fstest.MapFile{Data: c.data}
		}
		w, err := testLoader(fsys).load("art")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != file || !errors.Is(err, c.want):
			t.Errorf("%s: got %v, want %q in %s", c.name, err, c.want, file)
		case we.Line != lineIn(artFile, c.line):
			t.Errorf("%s: got %v, want line %d", c.name, err, lineIn(artFile, c.line))
		}
	}
}

// Nothing in an art kind's theme.toml panics its load: hostile values for each
// kind, and mutations of the whole file.
func TestAnArtThemeNeverPanics(t *testing.T) {
	const file = "themes/art/theme.toml"
	load := func(name, src string) bool {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("%s: Load panicked: %v", name, r)
			}
		}()
		fsys := artFS(t)
		fsys[file] = &fstest.MapFile{Data: []byte(src)}
		w, err := testLoader(fsys).load("art")
		if err == nil {
			return w != nil
		}
		var we *Error
		if !errors.As(err, &we) || we.Line < 1 || we.File != file {
			t.Errorf("%s: %v names no line of the theme's file", name, err)
		}
		return false
	}
	if !load("the art theme", artFile) {
		t.Fatal("the art theme does not load")
	}
	for _, c := range []struct{ old, new string }{
		{`sprite = "planks"`, `sprite = ""`},
		{`sprite = "planks"`, `sprite = "../planks"`},
		{`sprite = "planks"`, `sprite = 3`},
		{`sprite = "planks"`, `sprite = ["planks"]`},
		{`sprite = "plaster"`, `sprite = { a = 1 }`},
		{`sprite = "arch"`, `sprite = "a/b"`},
		{`sprite = "board"`, `sprite = "desk"`},
		{`sprite = "brass"`, `sprite = "plant"`},
		{`ink = "ui.neon_brand"`, `ink = ""`},
		{`ink = "ui.neon_brand"`, "ink = \"ui.\xff\""},
		{`alert_ink = "ui.neon_alert"`, `alert_ink = 1`},
		{`hand = "office.clock_hand"`, `hand = "office"`},
		{"hour_reach = 1", "hour_reach = -1"},
		{"minute_reach = 2", "minute_reach = 100000"},
		{"diagonal_minute_reach = 1", "diagonal_minute_reach = 1.5"},
		{`kind = "sky"`, `kind = "city-sky"`},
		{`kind = "sprite-hands"`, `kind = "dial"`},
		{`kind = "sprite"` + "\nsprite = \"board\"", `kind = "neon"` + "\nsprite = \"board\""},
		{"horizon_at = 0.7", "horizon_at = 0.0"},
		{"sky_bands = 4", "sky_bands = 1"},
		{"star_min = 0.15", "star_min = 1.0"},
	} {
		if !strings.Contains(artFile, c.old) {
			t.Errorf("the art theme holds no %q", c.old)
			continue
		}
		if load(c.new, strings.Replace(artFile, c.old, c.new, 1)) {
			t.Errorf("%s: loaded", c.new)
		}
	}
	loaded := 0
	for seed := range uint64(300) {
		if load(fmt.Sprintf("seed %d", seed), mutate(artFile, rng.NewStream(seed))) {
			loaded++
		}
	}
	t.Logf("%d of 300 mutations of the art theme load", loaded)
	if loaded < 3 || loaded > 297 {
		t.Errorf("%d of 300 mutations load: the mutations reach too little of the loader", loaded)
	}
}
