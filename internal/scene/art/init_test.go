package art_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/art"

	// The packages the program and snap link that read the catalog or the pack:
	// the layouts, the layout builder, the engine and the terminal office. Each
	// is initialized, with everything it imports, before this package's
	// variables are.
	_ "tuios-agent-floor/internal/scene"
	_ "tuios-agent-floor/internal/scene/blueprint"
	_ "tuios-agent-floor/internal/scene/layout"
	_ "tuios-agent-floor/internal/tui"
)

// loadsAtInit is how many packs were parsed while the test binary started,
// before any test ran: by art's package initializers and those of every
// package imported above.
var loadsAtInit = art.PackLoads()

// Nothing parses a pack as the program starts: a pack is parsed when an office
// is drawn, never in the --dock or --open processes, which link the same
// packages and draw none.
func TestNothingParsesThePackAtInit(t *testing.T) {
	if loadsAtInit != 0 {
		t.Errorf("%d packs were parsed as the packages started; want none until an office is drawn", loadsAtInit)
	}
}
