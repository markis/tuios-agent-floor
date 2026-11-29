package theme_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/theme"

	// The packages the program and snap link that name the palettes: the
	// config, which reads a theme's name; the terminal office, and through it
	// the engine, the painters, the layouts and the themes. Each is
	// initialized, with everything it imports, before this package's
	// variables are.
	_ "tuios-agent-floor/internal/config"
	_ "tuios-agent-floor/internal/scene/world"
	_ "tuios-agent-floor/internal/tui"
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
