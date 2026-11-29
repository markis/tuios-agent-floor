package blueprint

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

var updatePlainFloors = flag.Bool("update-plain-floors", false, "rewrite testdata/plain-floors.golden")

// plainFloorsGolden holds a line for each of pinnedPlainPanes: the pane and a SHA-256
// of floorText of plain.layout resolved there, or of its error. It was written
// before the format learnt `%`, `T`, `from`, `@desks pods` and `@exact`.
const plainFloorsGolden = "testdata/plain-floors.golden"

// pinnedPlainPanes is the 20 panes plain.layout's floors are pinned at: its smallest,
// the three reference panes, and others that copy its tile and stretch its
// marks by different amounts, one too small.
var pinnedPlainPanes = []layout.Viewport{
	layout.Full(100, 71), layout.Full(100, 78), layout.Full(113, 90), layout.Full(128, 100),
	layout.Full(140, 116), layout.Full(150, 130), layout.Full(168, 116), layout.Full(168, 150),
	layout.Full(180, 95), layout.Full(200, 160), layout.Full(226, 148), layout.Full(240, 180),
	layout.Full(260, 120), layout.Full(280, 200), layout.Full(300, 200), layout.Full(320, 220),
	layout.Full(320, 71), layout.Full(105, 220), layout.Full(190, 140), layout.Full(99, 71),
}

// floorText is every field of fl a line at a time, the pieces' and the
// finishes' entries by name.
func floorText(fl *layout.Floor) string {
	var b strings.Builder
	fmt.Fprintf(&b, "viewport %+v\n", fl.Viewport)
	for _, d := range fl.Desks {
		fmt.Fprintf(&b, "desk %+v\n", d)
	}
	for _, p := range fl.Pieces {
		fmt.Fprintf(&b, "piece %s at %+v facing %d optional %d wall %v band %v sort-south %v\n",
			p.Piece.Name, p.At, p.Facing, p.Optional, p.OnWall, p.OnBand, p.SortSouth)
	}
	for _, r := range fl.Regions {
		fmt.Fprintf(&b, "region %+v\n", r)
	}
	for _, w := range fl.Walls {
		fmt.Fprintf(&b, "wall %+v\n", w)
	}
	for _, f := range fl.Finishes {
		fmt.Fprintf(&b, "finish %s %+v sorted %v lead %d\n", f.Piece.Name, f.Bounds, f.Sorted, f.Lead)
	}
	for _, x := range fl.Blocked {
		fmt.Fprintf(&b, "blocked %+v\n", x)
	}
	fmt.Fprintf(&b, "lane %q cap %v\n", fl.Lane, fl.MaxDesks)
	return b.String()
}

// A file that uses none of the format's additions resolves exactly as it did
// before they were made: plain.layout's floors at 20 panes are those recorded
// then. open-floor's pinned office (TestTheOpenFloorsOfficeIsPinned) holds the
// same for the built-in layout.
func TestAFileWithoutTheNewWordsIsUnchanged(t *testing.T) {
	f := plainFile(t)
	lines := make([]string, 0, len(pinnedPlainPanes))
	for _, v := range pinnedPlainPanes {
		var text string
		if fl, err := f.Resolve(v, nil); err != nil {
			text = "error " + err.Error()
		} else {
			text = floorText(fl)
		}
		lines = append(lines, fmt.Sprintf("%dx%d %x", v.Size.W, v.Size.H, sha256.Sum256([]byte(text))))
	}
	got := strings.Join(lines, "\n") + "\n"
	if *updatePlainFloors {
		if err := os.WriteFile(plainFloorsGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(plainFloorsGolden)
	if err != nil {
		t.Fatalf("no record %s: %v", plainFloorsGolden, err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(lines) {
		t.Fatalf("%s has %d lines; plain's panes give %d", plainFloorsGolden, len(want), len(lines))
	}
	for i, l := range lines {
		if l != want[i] {
			t.Errorf("plain's floor has changed:\n got  %s\n want %s", l, want[i])
		}
	}
}
