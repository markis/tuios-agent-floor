package config_test

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// todaysNames are the six themes there were before themes were directories:
// each is now a variant of the office theme.
var todaysNames = []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}

// A config written before themes were directories keeps working: each of
// today's names is that variant of the office theme.
func TestAnOldThemeNameIsAnOfficeVariant(t *testing.T) {
	for _, name := range todaysNames {
		c, w := load(t, "theme = \""+name+"\"\n")
		want := config.Theme{Name: "office", Variant: name}
		if c.Theme != want || len(w) != 0 {
			t.Errorf("theme = %q: %+v, warnings %q; want %+v and none", name, c.Theme, w, want)
		}
		if got := c.Theme.String(); got != "office/"+name {
			t.Errorf("theme = %q is spelled %q, want office/%s", name, got, name)
		}
	}
}

// A theme is chosen with one of its variants, "<theme>/<variant>", or alone,
// in its first variant.
func TestAThemeAndVariantAreChosenTogether(t *testing.T) {
	for spelled, want := range map[string]config.Theme{
		"office":             {Name: "office"},
		"office/dracula":     {Name: "office", Variant: "dracula"},
		"office/tokyo-night": {Name: "office", Variant: "tokyo-night"},
		"office/normal":      {Name: "office", Variant: "normal"},
	} {
		c, w := load(t, "theme = \""+spelled+"\"\n")
		if c.Theme != want || len(w) != 0 {
			t.Errorf("theme = %q: %+v, warnings %q; want %+v and none", spelled, c.Theme, w, want)
		}
		if got, ok := config.ParseTheme(spelled); got != want || !ok {
			t.Errorf("ParseTheme(%q) = %+v, %v; want %+v", spelled, got, ok, want)
		}
		if got := want.String(); got != spelled {
			t.Errorf("%+v is spelled %q, want %q", want, got, spelled)
		}
	}
}

// The choices there are, as the flag's usage lists them, are every variant of
// every theme, each spelled "<theme>/<variant>" and read back as itself.
func TestTheChoicesAreEveryThemesVariants(t *testing.T) {
	names := config.ThemeNames()
	var want []string
	for _, th := range world.Names() {
		for _, v := range world.VariantNames(th) {
			want = append(want, th+"/"+v)
		}
	}
	if !slices.Equal(names, want) || len(names) < len(todaysNames) {
		t.Errorf("ThemeNames() = %q, want %q", names, want)
	}
	for _, name := range todaysNames {
		if !slices.Contains(names, "office/"+name) {
			t.Errorf("ThemeNames() lacks office/%s", name)
		}
	}
	for _, name := range names {
		if th, ok := config.ParseTheme(name); !ok || th.String() != name {
			t.Errorf("ParseTheme(%q) = %+v, %v; want it read back as itself", name, th, ok)
		}
	}
}

// A theme or variant there is not is a warning, as an unknown theme was, and
// the default is drawn.
func TestAnUnknownVariantWarns(t *testing.T) {
	for _, spelled := range []string{
		"office/nope", "nope/dracula", "nope", "not-a-theme", "office/", "/dracula", "/", "office/dracula/x",
		"Office/dracula", "office/Dracula", "Dracula", " dracula", "dracula ", "office /dracula", "../office", "",
	} {
		c, w := load(t, "theme = \""+spelled+"\"\n")
		wantOneWarning(t, w, "unknown theme \""+spelled+"\" in config — ignoring (falling back to the default)")
		if c.Theme != (config.Theme{}) {
			t.Errorf("theme = %q: Theme = %+v, want it unset", spelled, c.Theme)
		}
		if th, ok := config.ParseTheme(spelled); ok {
			t.Errorf("ParseTheme(%q) = %+v, want no theme", spelled, th)
		}
	}
}

// The variant a choice draws is the loaded theme's: the one it names, else the
// theme's first. A variant the theme has not, and a theme that is another's,
// are none.
func TestAChoiceIsAVariantOfTheLoadedTheme(t *testing.T) {
	w := worldtest.Office()
	for choice, want := range map[config.Theme]string{
		{Name: "office"}:                     w.Variants[0].Name,
		{Name: "office", Variant: "normal"}:  "normal",
		{Name: "office", Variant: "gruvbox"}: "gruvbox",
	} {
		th, ok := choice.Of(w)
		if v, _ := w.Variant(want); !ok || th != v {
			t.Errorf("%+v: %v, %v; want the theme's own %s", choice, th, ok, want)
		}
	}
	if w.Variants[0].Name != "normal" {
		t.Errorf("the office's first variant is %s, want normal: the colors of a config that names none", w.Variants[0].Name)
	}
	for _, choice := range []config.Theme{{Name: "office", Variant: "nope"}, {Name: "other"}, {Name: "other", Variant: "normal"}, {}} {
		if th, ok := choice.Of(w); ok || th != nil {
			t.Errorf("%+v: %v, %v; want none", choice, th, ok)
		}
	}
}
