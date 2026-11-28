package theme

import (
	"fmt"
	"reflect"
	"testing"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/pix"
)

func TestUnknownThemeReturnsNone(t *testing.T) {
	if ByName("doesnotexist") != nil {
		t.Fatal("ByName of an unknown theme must be nil")
	}
}

func TestByNameFindsEveryTheme(t *testing.T) {
	want := []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}
	if len(All()) != len(want) {
		t.Fatalf("len(All) = %d, want %d", len(All()), len(want))
	}
	for i, name := range want {
		if All()[i].Name != name || ByName(name) != All()[i] {
			t.Errorf("All[%d] = %q, want %q found by ByName", i, All()[i].Name, name)
		}
	}
}

func TestDarkThemesMarkedDark(t *testing.T) {
	if ByName("normal").Kind != Light {
		t.Error("normal must be Light")
	}
	for _, name := range []string{"cyberpunk", "dracula", "tokyo-night", "gruvbox", "catppuccin"} {
		if ByName(name).Kind != Dark {
			t.Errorf("%s must be Dark", name)
		}
	}
}

func TestSunAndMoonReadWarmAndCoolForEveryTheme(t *testing.T) {
	for _, th := range All() {
		l := th.Lighting
		if l.SunCore.R <= l.SunCore.B {
			t.Errorf("%s: sun_core %v should read warm (r > b)", th.Name, l.SunCore)
		}
		if l.MoonCore.B <= l.MoonCore.R {
			t.Errorf("%s: moon_core %v should read cool (b > r)", th.Name, l.MoonCore)
		}
	}
}

func TestTokenPaperIsLegibleOnTheDeskForEveryTheme(t *testing.T) {
	const minPaperMargin = 0.15
	for _, th := range All() {
		f := th.Furniture
		if float64(f.Paper.Lightness()) < float64(f.WoodTop.Lightness())+minPaperMargin {
			t.Errorf("%s: paper must read bright against the desk wood", th.Name)
		}
		if f.Paper == f.PaperShade {
			t.Errorf("%s: ream banding needs two distinct paper tones", th.Name)
		}
	}
}

func TestNormalThemeSurface(t *testing.T) {
	n := All()[0]
	if n.Surface.Wall != (pix.RGB{R: 56, G: 56, B: 70}) {
		t.Errorf("normal wall = %v", n.Surface.Wall)
	}
	if n.Surface.CarpetBase != (pix.RGB{R: 150, G: 110, B: 72}) {
		t.Errorf("normal carpet_base = %v", n.Surface.CarpetBase)
	}
}

func TestNoThemeHasAZeroWall(t *testing.T) {
	for _, th := range All() {
		if th.Surface.Wall == (pix.RGB{}) {
			t.Errorf("%s: wall is zero", th.Name)
		}
	}
}

// zeroAllowed lists the leaves whose Rust value really is zero (Light is the
// zero Kind; normal is the only light theme).
var zeroAllowed = map[string]bool{
	"normal.Kind": true,
}

// TestNoGeneratedFieldIsLeftZero walks every theme: a leaf (string, number,
// RGB) at its zero value is a field the generator dropped, unless the Rust
// source really holds zero there and zeroAllowed says so.
func TestNoGeneratedFieldIsLeftZero(t *testing.T) {
	rgb := reflect.TypeFor[pix.RGB]()
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		switch {
		case v.Type() == rgb:
			if v.IsZero() && !zeroAllowed[path] {
				t.Errorf("%s is zero", path)
			}
		case v.Kind() == reflect.Struct:
			for i := range v.NumField() {
				walk(path+"."+v.Type().Field(i).Name, v.Field(i))
			}
		case v.Kind() == reflect.Array:
			for i := range v.Len() {
				walk(fmt.Sprintf("%s[%d]", path, i), v.Index(i))
			}
		default:
			if v.IsZero() && !zeroAllowed[path] {
				t.Errorf("%s is zero", path)
			}
		}
	}
	for _, th := range All() {
		v := reflect.ValueOf(*th)
		for i := range v.NumField() {
			walk(th.Name+"."+v.Type().Field(i).Name, v.Field(i))
		}
	}
}

func TestEachToolKindHasItsGlowInEveryTheme(t *testing.T) {
	for _, th := range All() {
		g := &th.ToolGlow
		for kind, want := range map[agent.ToolKind]pix.RGB{
			agent.ToolEdit:     g.Edit,
			agent.ToolRead:     g.Read,
			agent.ToolBash:     g.Bash,
			agent.ToolTask:     g.Agent,
			agent.ToolSearch:   g.Grep,
			agent.ToolOther:    g.Default,
			agent.ToolKind(-1): g.Default,
			agent.ToolKind(99): g.Default,
		} {
			if got := g.ForKind(kind); got != want {
				t.Errorf("%s: kind %d glows %v, want %v", th.Name, kind, got, want)
			}
		}
	}
}

func TestByPrefixAcceptsEveryRegisteredLabelPrefix(t *testing.T) {
	for _, th := range All() {
		for _, c := range []struct {
			source, prefix string
			want           pix.RGB
		}{
			{"claude-code", "cc", th.Source.ClaudeCode},
			{"opencode", "oc", th.Source.Opencode},
		} {
			if got := agent.LabelPrefix(c.source); got != c.prefix {
				t.Errorf("%s is labeled %q, want %q", c.source, got, c.prefix)
			}
			if got, ok := th.Source.ByPrefix(c.prefix); !ok || got != c.want {
				t.Errorf("%s: %q is %v, %v, want %v", th.Name, c.prefix, got, ok, c.want)
			}
		}
	}
}

// A source this office does not read has no hue, though the themes hold one.
func TestByPrefixHasNoHueForAnUnknownOne(t *testing.T) {
	for _, th := range All() {
		for _, p := range []string{"", "c", "CC", "cc·", " cc", "claude-code", "zz", "cx", "jc"} {
			if got, ok := th.Source.ByPrefix(p); ok || got != (pix.RGB{}) {
				t.Errorf("%s: %q is %v, %v", th.Name, p, got, ok)
			}
		}
	}
}

// A theme's part names a variant's color as the variant's file spells it: its
// table and its key. A list of colors, a table, the header and a misspelling
// name none.
func TestAColorIsNamedByItsTableAndKey(t *testing.T) {
	th := ByName("dracula")
	for field, want := range map[string]pix.RGB{
		"ui.neon_brand":      th.UI.NeonBrand,
		"ui.neon_alert":      th.UI.NeonAlert,
		"office.clock_hand":  th.Office.ClockHand,
		"surface.wall":       th.Surface.Wall,
		"lighting.day_sky_a": th.Lighting.DaySkyA,
	} {
		got, ok := th.Color(field)
		if !ok || got != want {
			t.Errorf("Color(%q) = %v, %v; want %v", field, got, ok, want)
		}
		if !IsColor(field) {
			t.Errorf("IsColor(%q) is false", field)
		}
	}
	for _, field := range []string{
		"", "ui", "neon_brand", "ui.neon_brand.x", "ui.Neon_Brand", "office.city_lit_windows",
		"office.city_lit_windows[0]", "display_name", "kind", "name", ".neon_brand", "ui.",
	} {
		if _, ok := th.Color(field); ok || IsColor(field) {
			t.Errorf("%q names a color", field)
		}
	}
}
