package theme_test

import (
	"testing"

	"tuios-office/internal/scene/theme"

	// The packages the program and snap link that name the palettes: the
	// config, which reads a theme's name; the terminal office, and through it
	// the engine, the painters, the layouts and the themes. Each is
	// initialized, with everything it imports, before this package's
	// variables are.
	_ "tuios-office/internal/config"
	_ "tuios-office/internal/scene/world"
	_ "tuios-office/internal/tui"
)

// parsesAtInit is how many palettes were parsed while the test binary started,
// before any test ran: by theme's package initializers and those of every
// package imported above.
var parsesAtInit = theme.Parses()

// Nothing parses a palette as the program starts: a palette is parsed when an
// office is drawn (world.Load), never in the --dock or --open processes, which
// link the same packages and draw none.
func TestNothingParsesAPaletteAtInit(t *testing.T) {
	if parsesAtInit != 0 {
		t.Errorf("%d palettes were parsed as the packages started; want none until an office is drawn", parsesAtInit)
	}
}

// The office's variants are parsed the first time they are asked for, once,
// and every caller is given the same ones.
func TestTheVariantsAreParsedOnceAndShared(t *testing.T) {
	first := theme.All()
	parses := theme.Parses()
	if parses < int64(len(first)) {
		t.Errorf("All() gave %d variants after %d parses", len(first), parses)
	}
	again := theme.All()
	if len(again) != len(first) || len(first) == 0 || &again[0] != &first[0] {
		t.Error("a second call gave other variants")
	}
	if theme.ByName(first[0].Name) != first[0] {
		t.Errorf("ByName(%q) is not All()'s", first[0].Name)
	}
	if n := theme.Parses(); n != parses {
		t.Errorf("asking again parsed %d more palettes", n-parses)
	}
}
