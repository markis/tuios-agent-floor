package blueprint

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The records of the office the program shows with no layout chosen, the office
// files (Scene("")), kept as layout's floors.golden and floors-sweep.golden keep
// today's office, the yardstick: office-floors.golden holds one SHA-256 of
// layouttest.Digest per pane and floor over the golden panes;
// office-floors-sweep.golden one SHA-256 per pane, over its ten floors' digests,
// over the sweep's panes. The lines are the yardstick's keys and form, so the
// two records compare line by line.
var updateOfficeFloors = flag.Bool("update-office-floors", false,
	"rewrite testdata/office-floors.golden and testdata/office-floors-sweep.golden")

const (
	officeFloorsGolden      = "testdata/office-floors.golden"
	officeFloorsSweepGolden = "testdata/office-floors-sweep.golden"
	officeFloors            = 10
)

func TestTheOfficeWithNoLayoutChosenIsTheRecordedOne(t *testing.T) {
	var lines []string
	for _, v := range layouttest.GoldenPanes() {
		for floor := range officeFloors {
			key := fmt.Sprintf("%v floor %d", v, floor)
			s, ok := Scene(worldtest.Office().Pack, "", v, floor, nil)
			if !ok {
				lines = append(lines, key+" none")
				continue
			}
			lines = append(lines, fmt.Sprintf("%s %x", key, sha256.Sum256([]byte(layouttest.Digest(s)))))
		}
	}
	checkOfficeFloors(t, officeFloorsGolden, lines)
}

func TestTheOfficeWithNoLayoutChosenAcrossTheSweepIsTheRecordedOne(t *testing.T) {
	panes := layouttest.SweepPanes()
	lines := make([]string, 0, len(panes))
	for _, v := range panes {
		var all strings.Builder
		for floor := range officeFloors {
			d := "none\n"
			if s, ok := Scene(worldtest.Office().Pack, "", v, floor, nil); ok {
				d = layouttest.Digest(s)
			}
			fmt.Fprintf(&all, "floor %d\n%s", floor, d)
		}
		lines = append(lines, fmt.Sprintf("%v %x", v, sha256.Sum256([]byte(all.String()))))
	}
	checkOfficeFloors(t, officeFloorsSweepGolden, lines)
}

// checkOfficeFloors holds lines, one "<key> <hash>" each, to the record at
// path, or rewrites the record under -update-office-floors.
func checkOfficeFloors(t *testing.T, path string, lines []string) {
	t.Helper()
	got := strings.Join(lines, "\n") + "\n"
	if *updateOfficeFloors {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no record %s (write it once with -update-office-floors): %v", path, err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(lines) {
		t.Fatalf("%s has %d lines; the office with no layout chosen gives %d", path, len(want), len(lines))
	}
	for i, l := range lines {
		if l != want[i] {
			t.Errorf("%s line %d: the office with no layout chosen has changed:\n got  %s\n want %s", path, i+1, l, want[i])
		}
	}
}
