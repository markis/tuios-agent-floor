package scene

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// edited is fsys with the file called name holding data.
type edited struct {
	fs.FS
	name string
	data []byte
}

func (e edited) Open(name string) (fs.File, error) {
	if name == e.name {
		return fstest.MapFS{name: {Data: e.data}}.Open(name)
	}
	return e.FS.Open(name)
}

// officePackWhere is the office theme's pack with the text from of its manifest
// written as to: a theme like the office's but for that one value.
func officePackWhere(t *testing.T, from, to string) *art.Pack {
	t.Helper()
	const manifest = "themes/office/pack.toml"
	src, err := fs.ReadFile(assets.FS, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(src, []byte(from)) != 1 {
		t.Fatalf("the office pack does not say %q once", from)
	}
	pack, err := art.LoadPack(edited{assets.FS, manifest, bytes.Replace(src, []byte(from), []byte(to), 1)}, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

// onPack is f with its pieces and finishes named in pack's catalog: the same
// floor, laid out in another theme.
func onPack(f *layout.Floor, pack *art.Pack) *layout.Floor {
	c := *f
	c.Pack = pack
	c.Pieces = slices.Clone(f.Pieces)
	for i := range c.Pieces {
		c.Pieces[i].Piece = pack.Catalog()[c.Pieces[i].Piece.Name]
	}
	c.Finishes = slices.Clone(f.Finishes)
	for i := range c.Finishes {
		c.Finishes[i].Piece = pack.Catalog()[c.Finishes[i].Piece.Name]
	}
	return &c
}

// todaysFloor is today's office on v as a floor, laid out from the office pack.
func todaysFloor(t *testing.T, v layout.Viewport) *layout.Floor {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
	if !ok {
		t.Fatalf("today's office does not lay out on %+v", v.Size)
	}
	return layout.Lift(s)
}

// clockOf is the clock hung on s's wall; false where none hangs.
func clockOf(s *layout.Scene) (layout.Bounds, bool) {
	fixtures := s.Fixtures()
	for i := range fixtures {
		if fixtures[i].Kind == layout.FixtureClock {
			return fixtures[i].Visual, true
		}
	}
	return layout.Bounds{}, false
}

// A theme whose sign is 40 wide, not 30, moves what hangs beside it: the clock
// leaves the window post the sign now covers for the next one clear of it, and
// the board fits its text to the wider interior.
func TestAWiderSignMovesWhatHangsBesideIt(t *testing.T) {
	wide := officePackWhere(t, "neon_panel_w = 30\n", "neon_panel_w = 40\n")
	if got := wide.Room().NeonPanelW; got != 40 {
		t.Fatalf("the test pack's sign is %d wide, want 40", got)
	}

	// 96 wide: two windows west of the door's slot, the post between them at
	// columns 34 to 36 and the next at 69 to 71, by the door. The office hangs
	// its clock on the first, the post nearer the wall's middle.
	v := layout.Full(96, 80)
	office, err := layout.Build(todaysFloor(t, v))
	if err != nil {
		t.Fatal(err)
	}
	wider, err := layout.Build(onPack(todaysFloor(t, v), wide))
	if err != nil {
		t.Fatalf("the wider sign's office: %v", err)
	}
	if got := wider.BoardPanel().W; got != 40 {
		t.Errorf("the wider sign's panel is %d wide, want 40", got)
	}
	clock, ok := clockOf(office)
	if !ok || clock.X != 32 {
		t.Fatalf("the office's clock is %+v (%v), want it at column 32 on the first post", clock, ok)
	}
	moved, ok := clockOf(wider)
	switch {
	case !ok:
		t.Error("the wider sign's office hangs no clock, and the post by the door is clear of the sign")
	case moved.X < wider.BoardPanel().Right():
		t.Errorf("the clock at %+v hangs under the sign %+v", moved, wider.BoardPanel())
	case moved.X != 67:
		t.Errorf("the clock is at column %d, want 67 on the post by the door", moved.X)
	}

	// The board's third line: "up 10h0m  F1/3" and then the day's count, 30
	// cells in all, which the office's 28-cell interior drops and a 38-cell one
	// keeps.
	here := seated("a", 0, editing())
	here.CreatedAt = nightfall.Add(-10 * time.Hour)
	upstairs := seated("b", 0, editing())
	upstairs.Desk = &agent.FloorDesk{Floor: 2}
	all := peopled(here, upstairs)
	all.Today = &agent.Today{ToolCalls: 999}
	floor := floorOnly(all, 0)
	floor.Today = all.Today
	in := live(0, nightfall, all)
	context := func(s *layout.Scene) string {
		signs := textOf(in, &paint.Context{Scene: s, Agents: floor}, nil, nil).Signs
		if len(signs) < 3 {
			t.Fatalf("the signs are %+v", signs)
		}
		return lineOf(&signs[2])
	}
	if got := context(office); strings.Contains(got, "999") {
		t.Errorf("the office's board keeps the day's count, %q, which overruns its 28 cells", got)
	}
	if got := context(wider); !strings.Contains(got, "999 tool calls") {
		t.Errorf("the wider sign's board drops the day's count, %q, which fits its 38 cells", got)
	}
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
