package art_test

import (
	"testing"

	"tuios-office/internal/scene/art"

	// The packages the program and snap link that read the catalog or the pack:
	// the layouts, the layout builder, the engine and the terminal office. Each
	// is initialized, with everything it imports, before this package's
	// variables are.
	_ "tuios-office/internal/scene"
	_ "tuios-office/internal/scene/blueprint"
	_ "tuios-office/internal/scene/layout"
	_ "tuios-office/internal/tui"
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

// The office pack is parsed the first time it is asked for, once, and every
// caller is given that one pack, so a process that draws the office holds one.
func TestTheBundledPackIsParsedOnceAndShared(t *testing.T) {
	first := art.Bundled()
	loads := art.PackLoads()
	if again := art.Bundled(); again != first {
		t.Error("a second call parsed another pack")
	}
	if n := art.PackLoads(); n != loads {
		t.Errorf("a second call ran LoadPack %d more times", n-loads)
	}
	cat := art.BundledFurniture()
	if len(cat) != len(first.Catalog()) {
		t.Fatalf("BundledFurniture has %d entries, the pack's catalog %d", len(cat), len(first.Catalog()))
	}
	for name, e := range first.Catalog() {
		if cat[name] != e {
			t.Errorf("BundledFurniture's %s is not the bundled pack's own entry", name)
		}
	}
}
