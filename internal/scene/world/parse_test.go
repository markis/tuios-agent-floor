package world

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/internal/scene/rng"
)

// mustLoadOrRefuse loads the office with src for its theme.toml, failing the
// test where Load panics or returns an error that names no line of that file,
// and reports whether it loaded.
func mustLoadOrRefuse(t *testing.T, name, src string) bool {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: Load panicked: %v", name, r)
		}
	}()
	fsys := officeFS(t)
	fsys["themes/office/theme.toml"] = &fstest.MapFile{Data: []byte(src)}
	w, err := testLoader(fsys).load("office")
	if err == nil {
		if w == nil {
			t.Errorf("%s: no world and no error", name)
		}
		return true
	}
	var we *Error
	if !errors.As(err, &we) || we.Line < 1 || we.File != "themes/office/theme.toml" {
		t.Errorf("%s: %v names no line of the theme's file", name, err)
	}
	return false
}

func TestLoadNeverPanics(t *testing.T) {
	src := officeFile(t)
	for _, c := range []struct{ name, src string }{
		{"empty", ""},
		{"a NUL", "\x00"},
		{"an open table", "["},
		{"a closing array of tables", "]]"},
		{"a key with no value", "layout = "},
		{"invalid UTF-8", "layout = \"\xff\xfe\"\n"},
		{"parts as a number", "parts = 1"},
		{"parts as an array of tables", "[[parts]]\nfloor = 1"},
		{"a part as an array", "[parts]\nfloor = [1, 2]"},
		{"a kind as a table", "[parts.floor]\nkind = { a = 1 }"},
		{"a kind as an array", "[parts.floor]\nkind = [\"speckle\"]"},
		{"figures as a string", "figures = \"x\""},
		{"signals as an array", "signals = [true]"},
		{"a base as a number", "base = 3"},
		{"a base as a path", "base = \"/etc\""},
		{"a base as an empty name", "base = \"\""},
		{"variants as a table", "variants = { a = 1 }"},
		{"variants holding a table", "variants = [{ a = 1 }]"},
		{"a date", "layout = 1979-05-27T07:32:00Z"},
		{"a hundred tables", strings.Repeat("[a]\n", 100)},
		{"deep arrays", "layout = " + strings.Repeat("[", 500) + strings.Repeat("]", 500)},
		{"deep tables", "layout = " + strings.Repeat("{a=", 200) + "1" + strings.Repeat("}", 200)},
	} {
		if mustLoadOrRefuse(t, c.name, c.src) {
			t.Errorf("%s: loaded", c.name)
		}
	}
	if !mustLoadOrRefuse(t, "a 300 KiB file", src+strings.Repeat("# filler\n", 300<<10/9)) {
		t.Error("the office's theme.toml with 300 KiB of comments does not load")
	}
	// A value hostile to the painter that reads it, each in the office's own
	// file: so that the line before it parses, each must be refused for itself.
	for _, c := range []struct{ old, new string }{
		{"period = 17", "period = -17"},
		{"period = 17", "period = 1e400"},
		{"mix = [73, 151, 11, 37]", "mix = [73, 151, 11, 37, 99]"},
		{"mix = [73, 151, 11, 37]", "mix = [[73], 151, 11, 37]"},
		{"sky_bands = 4", "sky_bands = 1"},
		{"sky_bands = 4", "sky_bands = 100000"},
		{"star_sparsity = 47", "star_sparsity = 0"},
		{"glow_radius = 3.0", "glow_radius = 0.0"},
		{"horizon_fade = 0.1", "horizon_fade = -inf"},
		{"falloff_tones = 3", "falloff_tones = 0"},
		{"seam = 0.3", "seam = 0.0"},
		{"mullion_stride = 10", "mullion_stride = 0"},
		{"runner_lattice_stride = 10", "runner_lattice_stride = 0"},
		{"steam_puffs = 3", "steam_puffs = 0"},
		{"steam_cycle_ms = 1800", "steam_cycle_ms = 0"},
		{"stutter_ms = 5000", "stutter_ms = 0"},
		{"breath_ms = 6000", "breath_ms = 0"},
		{"blink_off_in = 12", "blink_off_in = 0"},
		{"beacon_in = 2", "beacon_in = 0"},
		{"west_jitter = 4", "west_jitter = 0"},
		{"contact_flatten = 3", "contact_flatten = 0"},
		{"glow_grain = 9.0", "glow_grain = 0.0"},
		{"star_cycle_span_beats = 24", "star_cycle_span_beats = 0"},
		{"star_twinkle_phases = 10", "star_twinkle_phases = 0"},
		{"star_cycle_base_beats = 16", "star_cycle_base_beats = 0"},
		{"horizon_at = 0.7", "horizon_at = 0.0"},
		{"star_min = 0.15", "star_min = 1.0"},
		{"twilight_share = 0.5", "twilight_share = 1.5"},
		{"material_stops = { shade = -1,", "material_stops = { shade = -100,"},
		{"cloud_sky_mix = [0.55, 0.25, 0.0]", "cloud_sky_mix = [0.55, 0.25, 2.0]"},
		{"bayer = [[0, 8, 2, 10]", "bayer = [[0, 8, 2, 99]"},
		{"rim_lift = [125, 135, 124]", "rim_lift = [125, 135, 256]"},
		{"hour_reach = 1", "hour_reach = 100000"},
		{"contact_half_h_min = 2", "contact_half_h_min = 4"},
		{`"..RRR..",`, `"",`},
		{`shirt = "B"`, `shirt = "BB"`},
		{`seated = "seated"`, `seated = "../seated"`},
		// each art kind, in place of the office's: its values missing, or its
		// art none of the office pack's
		{`kind = "speckle"`, `kind = "tiles"`},
		{"[parts.wall]\nkind = \"band\"", "[parts.wall]\nkind = \"tiles\"\nsprite = \"nowhere\""},
		{"kind = \"frame\"\ntransom_pct = 70", "kind = \"sprite\"\nsprite = \"nowhere\""},
		{`kind = "city-sky"`, `kind = "sky"`},
		{`kind = "neon"`, `kind = "sprite"`},
		{`kind = "dial"`, `kind = "sprite-hands"`},
	} {
		if !strings.Contains(src, c.old) {
			t.Errorf("the office's theme.toml holds no %q", c.old)
			continue
		}
		if mustLoadOrRefuse(t, c.new, strings.Replace(src, c.old, c.new, 1)) {
			t.Errorf("%s: loaded", c.new)
		}
	}
	loaded := 0
	for seed := range uint64(500) {
		if mustLoadOrRefuse(t, fmt.Sprintf("seed %d", seed), mutate(src, rng.NewStream(seed))) {
			loaded++
		}
	}
	t.Logf("%d of 500 mutations of the office's theme.toml load", loaded)
	if loaded < 5 || loaded > 495 {
		t.Errorf("%d of 500 mutations load: the mutations reach too little of the loader", loaded)
	}
}

// flips are what mutate writes over a character: TOML's punctuation, digits,
// letters, whitespace, a wide rune and a byte that is no UTF-8.
var flips = []string{
	"=", "[", "]", "{", "}", "\"", "'", ",", ".", "#", "-", "+", "0", "1", "9", "e", "x", "_", " ", "\t", "λ", "\xff",
}

// mutate is src with one to three random edits drawn from s: a line deleted,
// duplicated or scrambled, or a character flipped.
func mutate(src string, s *rng.Stream) string {
	lines := strings.Split(src, "\n")
	for range 1 + rng.Spread(s.Draw(), 3) {
		i := rng.Spread(s.Draw(), len(lines))
		switch rng.Spread(s.Draw(), 4) {
		case 0:
			lines = append(lines[:i], lines[i+1:]...)
		case 1:
			lines = append(lines[:i+1], lines[i:]...)
		case 2:
			rs := []rune(lines[i])
			for k := len(rs) - 1; k > 0; k-- {
				j := rng.Spread(s.Draw(), k+1)
				rs[k], rs[j] = rs[j], rs[k]
			}
			lines[i] = string(rs)
		default:
			if rs := []rune(lines[i]); len(rs) > 0 {
				k := rng.Spread(s.Draw(), len(rs))
				lines[i] = string(rs[:k]) + flips[rng.Spread(s.Draw(), len(flips))] + string(rs[k+1:])
			}
		}
		if len(lines) == 0 {
			lines = []string{""}
		}
	}
	return strings.Join(lines, "\n")
}

func TestSnakeSpellsAFieldsKey(t *testing.T) {
	for in, want := range map[string]string{
		"Period": "period", "LightCodes": "light_codes", "StutterFlashesMS": "stutter_flashes_ms",
		"ContactHalfHMin": "contact_half_h_min", "BlockHPct": "block_h_pct", "MonitorHaloW": "monitor_halo_w",
	} {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
}
