package blueprint

import (
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// packWhere is the office pack with from written as to in its manifest, its
// layouts' parse, if any, dropped when t ends.
func packWhere(t *testing.T, from, to string) *art.Pack {
	t.Helper()
	p, err := layouttest.OfficePackWhere(from, to)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sets.Delete(p) })
	return p
}

// The apron is as many rows as the room of the pack a file is parsed with puts
// between the wall band and the floor: a file that draws it holds that many
// fixed rows above its floor.
func TestTheApronIsAsDeepAsThePacksRoomSays(t *testing.T) {
	deep := packWhere(t, "wall_band_to_top_margin = 4", "wall_band_to_top_margin = 6")
	panel := panelText("main", pad("1", 60), "======"+pad("1", 28), drawing{fill{'l', 0, 28, 60, 34}}, layerFurniture, drawing{at('D', 2, 12)})
	text := []byte(laidText("@apron\n", "lD.", panel))
	office, err := Parse("test", text, worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse("test", text, deep)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := f.MinSize(), (layout.Size{W: 60, H: 28}); got != want || office.MinSize().H != 30 {
		t.Errorf("a 34-row panel's floor is %v over the deeper apron and %v over the office's; want %v and 60x30",
			got, office.MinSize(), want)
	}

	// The office's apron is four rows, which the panel's fifth, its stretch row,
	// is below.
	text = []byte(laidText("@apron\n", "lxBpD.", apronPanel()))
	if _, err = Parse("test", text, worldtest.Office().Pack); err != nil {
		t.Fatal(err)
	}
	_, err = Parse("test", text, deep)
	const want = "with @apron, panel main's first 6 rows are the apron's, fixed: row 4 is '1'"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a panel whose fifth row stretches, over a six-row apron: %v; want %q", err, want)
	}
}

// A file is laid out on the floor box of the room of the pack it was parsed
// with, and written back in it.
func TestAFileIsLaidOutInThePacksRoom(t *testing.T) {
	deep := packWhere(t, "wall_depth_pct = 30", "wall_depth_pct = 40")
	v := layout.Full(80, 100)
	officeBox, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v)
	box, ok := layout.FloorBoxIn(deep.Room(), v)
	if !ok || box.Y <= officeBox.Y {
		t.Fatalf("premise: the deeper wall's floor box %+v starts below the office's %+v", box, officeBox)
	}
	// The last column and row stretch, so the desk keeps to the box's corner.
	panel := panelText("main", pad("", 39)+"1", pad("", 19)+"1", drawing{fill{'l', 0, 14, 40, 20}}, layerFurniture, drawing{at('D', 2, 2)})
	f, err := Parse("test", []byte(laidText("", "lD.", panel)), deep)
	if err != nil {
		t.Fatal(err)
	}
	fl, err := f.Resolve(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantDesks(t, fl, box, layout.Point{X: 2, Y: 2})
	if _, err := Write("deep", fl); err != nil {
		t.Errorf("the floor laid out in the deeper room does not write back: %v", err)
	}

	// Tall enough a floor that the wall's depth is its share of the pane, and
	// not the least a wall can be.
	size := layout.Size{W: 60, H: 100}
	pane := paneOf(deep.Room(), size)
	if b, ok := layout.FloorBoxIn(deep.Room(), layout.Full(pane.W, pane.H)); !ok || b.W < size.W || b.H < size.H {
		t.Errorf("the deeper room's pane for a 60x100 floor, %v, holds a floor box of %+v", pane, b)
	}
	if office := paneOf(worldtest.Office().Pack.Room(), size); pane.H <= office.H {
		t.Errorf("the deeper room's pane for a 60x100 floor is %v, the office's %v; want it taller", pane, office)
	}
}
