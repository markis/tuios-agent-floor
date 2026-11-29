package scene

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// todaysPlacement is layout.Compute and the placement code and values only it
// reaches, as the linker names them: the original, procedural office, which the
// program never runs since the office files became the office with no layout
// chosen. The last eight were once computed as the package started, which
// linked them whether or not anything laid today's office out.
var todaysPlacement = []string{
	"Compute", "MinSize", "newFloorPlan", "computePodDesks", "computePodDecor", "computeWaypoints",
	"placeLounge", "placeWallDecor", "plantCandidates", "settlePlants", "deriveRoomWalls",
	"placeTrio", "placeKitchenIsland", "placeSnackShelf", "buildWalkableMask", "seatsADesk",
	"minLayoutW", "minLayoutH", "seatDX", "DeskGroundW", "DeskGroundH", "deskBandMinW", "deskBandMinH", "compactCounter",
}

// The program, and snap, which draws the office as it does, link none of today's
// office: it is the tests' yardstick and the developer commands' (layoutgen,
// layoutdiff), not a part of what ships. Each is built and its symbols read with
// go tool nm; the check holds itself to a symbol the program does link.
func TestTheProgramLinksNoneOfTodaysOffice(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go toolchain to build the program with")
	}
	dir := t.TempDir()
	for _, cmd := range []string{"tuios-agent-floor", "snap"} {
		bin := filepath.Join(dir, cmd)
		if out, err := exec.Command(gobin, "build", "-o", bin, "tuios-agent-floor/cmd/"+cmd).CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", cmd, err, out)
		}
		out, err := exec.Command(gobin, "tool", "nm", bin).Output()
		if err != nil {
			t.Fatalf("go tool nm %s: %v", cmd, err)
		}
		linked := func(name string) bool {
			return regexp.MustCompile(`(?m) ` + regexp.QuoteMeta(layoutImport+"."+name) + `(\.|$)`).Match(out)
		}
		if !linked("Build") {
			t.Fatalf("premise: %s links no layout.Build, so the symbols were not read", cmd)
		}
		for _, name := range todaysPlacement {
			if linked(name) {
				t.Errorf("%s links layout.%s, today's office", cmd, name)
			}
		}
	}
}
