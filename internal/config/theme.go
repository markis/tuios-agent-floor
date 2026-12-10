package config

import (
	"slices"
	"strings"

	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Theme is a theme and one of its variants, as the file's `theme` key and the --theme flag name
// them: "<theme>/<variant>", or "<theme>" for the theme in its first variant.
type Theme struct {
	// Name is the theme's, one of world.Names; "" is none chosen.
	Name string
	// Variant is one of the theme's variants (world.VariantNames), or "" for its first.
	Variant string
}

// DefaultTheme is the theme where neither the file nor the flag names one, drawn in its first
// variant.
const DefaultTheme = "hawkthorne"

// legacyTheme is the theme a bare variant name names: the office, where the variants were before
// themes were directories. It stays the office whatever DefaultTheme is.
const legacyTheme = "office"

// ParseTheme is the theme and variant that name spells exactly: "<theme>/<variant>", or a theme
// alone. A name that is no theme but is a variant of the office theme is that variant of the
// office, as the names of the themes were before themes were directories: "dracula" is
// "office/dracula". It reads the names of the themes and their variants, and parses none of them
// (world.Names, world.VariantNames). False for a theme or a variant there is not.
func ParseTheme(name string) (Theme, bool) {
	th, variant, paired := strings.Cut(name, "/")
	switch {
	case paired:
		if slices.Contains(world.VariantNames(th), variant) {
			return Theme{Name: th, Variant: variant}, true
		}
	case slices.Contains(world.Names(), name):
		return Theme{Name: name}, true
	case slices.Contains(world.VariantNames(legacyTheme), name):
		return Theme{Name: legacyTheme, Variant: name}, true
	}
	return Theme{}, false
}

// ThemeNames is every variant of every theme, spelled as ParseTheme reads it: "office/dracula".
// Like ParseTheme, it parses nothing.
func ThemeNames() []string {
	var out []string
	for _, th := range world.Names() {
		for _, v := range world.VariantNames(th) {
			out = append(out, th+"/"+v)
		}
	}
	return out
}

// String is t spelled as ParseTheme reads it.
func (t Theme) String() string {
	if t.Variant == "" {
		return t.Name
	}
	return t.Name + "/" + t.Variant
}

// Of is the variant of w, the theme loaded, that t chooses: the one t names, else w's first. False
// where w is another theme than t's, or has no such variant.
func (t Theme) Of(w *world.World) (*theme.Theme, bool) {
	switch {
	case w == nil || w.Name != t.Name:
		return nil, false
	case t.Variant == "":
		if len(w.Variants) == 0 {
			return nil, false
		}
		return w.Variants[0], true
	}
	return w.Variant(t.Variant)
}
