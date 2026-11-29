package paint

import (
	"testing"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// painters of one box each, filling it edge to edge.
func TestFurniturePaintersFillExactlyTheirRectAuthority(t *testing.T) {
	th := normal()
	big := layout.Bounds{X: 4, Y: 4, W: 44, H: 44}
	pantry := layout.PantryRoom{Bounds: big, CounterSize: layout.Size{W: 20, H: 8}}
	bin, ok1 := pantry.TrashBinRect(worldtest.Office().Pack)
	cooler, ok2 := pantry.WaterCoolerRect(worldtest.Office().Pack)
	mat, ok3 := layout.MeetingRoom{Bounds: big}.DoormatRect()
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("bin, cooler and mat must fit")
	}
	for _, c := range []struct {
		what  string
		box   layout.Bounds
		paint func(*pix.Buffer)
	}{
		{"trash bin", bin, func(b *pix.Buffer) { paintTrashBin(b, bin, officeFurniture()) }},
		{"doormat", mat, func(b *pix.Buffer) { paintDoormat(b, mat, th) }},
		{"water cooler", cooler, func(b *pix.Buffer) { paintWaterCooler(b, cooler, clock.BeatAtMS(0), th, officeFurniture()) }},
		{"notice board", big, func(b *pix.Buffer) { paintNoticeBoard(b, big, th) }},
		{"rug", big, func(b *pix.Buffer) { paintAreaRug(b, big, th) }},
	} {
		buf := pix.NewBuffer(120, 80, blank)
		c.paint(buf)
		if got, ok := paintedBox(buf, blank); !ok || got != c.box {
			t.Errorf("%s paints %+v, want %+v", c.what, got, c.box)
		}
		for y := c.box.Y; y < c.box.Bottom(); y++ {
			for x := c.box.X; x < c.box.Right(); x++ {
				if buf.At(x, y) == blank {
					t.Fatalf("%s leaves (%d,%d) bare", c.what, x, y)
				}
			}
		}
	}
}

// Pieces near the buffer's corners are clipped, not wrapped.
func TestFurnitureCornerClipDoesNotPanic(t *testing.T) {
	th := normal()
	buf := pix.NewBuffer(40, 40, black)
	paintAreaRug(buf, layout.Bounds{X: 35, Y: 36, W: 10, H: 8}, th)
	paintSideTable(buf, layout.Point{X: 1, Y: 1}, layout.Def(worldtest.Office().Pack, layout.LoungeSideTable).Visual, th)
	paintKitchenIsland(buf, layout.Point{X: 1, Y: 1}, layout.Def(worldtest.Office().Pack, layout.KitchenIsland).Visual, th)
	paintCoatRack(buf, layout.Point{X: 0, Y: 35}, th)
	paintFishTank(buf, layout.Point{X: 39, Y: 39}, layout.Def(worldtest.Office().Pack, layout.FishTank).Visual, clock.BeatAtMS(0), th)
	paintMeetingChair(buf, chairBoxAt(layout.Point{X: 39, Y: 39}), true, th, officeFurniture())
	if buf.At(39, 39) == black || buf.At(0, 0) == black {
		t.Error("the in-bounds part of a clipped piece paints nothing")
	}
}

// The rug's three rings, outside in.
func TestARugIsBordered(t *testing.T) {
	f, buf := normal().Furniture, pix.NewBuffer(30, 20, blank)
	paintAreaRug(buf, layout.Bounds{X: 2, Y: 3, W: 22, H: 7}, normal())
	for i, want := range []pix.RGB{f.RugTrim, f.RugAccent, f.RugField} {
		for _, p := range [][2]int{{2 + i, 6}, {23 - i, 6}, {12, 3 + i}, {12, 9 - i}} {
			if got := buf.At(p[0], p[1]); got != want {
				t.Errorf("ring %d at %v is %v, want %v", i, p, got, want)
			}
		}
	}
}

func TestASideTableHoldsItsMagazine(t *testing.T) {
	f, buf := normal().Furniture, pix.NewBuffer(30, 20, blank)
	paintSideTable(buf, layout.Point{X: 10, Y: 10}, layout.Def(worldtest.Office().Pack, layout.LoungeSideTable).Visual, normal())
	for y, row := range []string{"TTTTTTT", "TTMMMTT", "TTmmmTT", "ttttttt"} {
		for x, ch := range row {
			want := map[rune]pix.RGB{'T': f.WoodTop, 't': f.WoodTrim, 'M': f.Magazine, 'm': f.MagazineTrim}[ch]
			if got := buf.At(7+x, 8+y); got != want {
				t.Errorf("(%d,%d) is %v, want %c", x, y, got, ch)
			}
		}
	}
}

func TestAKitchenIslandOverhangsItsCabinet(t *testing.T) {
	th := normal()
	f, buf := th.Furniture, pix.NewBuffer(40, 20, blank)
	paintKitchenIsland(buf, layout.Point{X: 15, Y: 10}, layout.Def(worldtest.Office().Pack, layout.KitchenIsland).Visual, th)
	d := th.Appliance.VendingDrinks
	for y, row := range []string{
		".TT01TTTTTTTTTT2TTT.",
		"TTTTTTTTTTTTTTTTTTTT",
		".BBBBBBBBBSBBBBBBBB.",
		".BBBBBBBSBSBSBBBBBB.",
		".BBBBBBBBBSBBBBBBBB.",
		".BBBBBBBBBSBBBBBBBB.",
		".SSSSSSSSSSSSSSSSSS.",
	} {
		for x, ch := range row {
			want := map[rune]pix.RGB{'.': blank, 'T': f.WoodTop, 'B': f.WoodTrim, 'S': f.ChairTrim, '0': d[0], '1': d[1], '2': d[2]}[ch]
			if got := buf.At(5+x, 7+y); got != want {
				t.Errorf("(%d,%d) is %v, want %c", x, y, got, ch)
			}
		}
	}
}

func TestFishTankPaintsWaterFishAndCabinetFromTheFurnitureRow(t *testing.T) {
	th := normal()
	buf := pix.NewBuffer(60, 40, carpetTan)
	pos := layout.Point{X: 30, Y: 20}
	vis := layout.Def(worldtest.Office().Pack, layout.FishTank).Visual
	paintFishTank(buf, pos, vis, clock.Full.Beat(atMS(1_234_567)), th)
	x0, y0 := pos.X-vis.W/2, pos.Y-vis.H/2
	f := th.Furniture
	for _, c := range []struct {
		dx, dy int
		want   pix.RGB
		what   string
	}{
		{0, 0, th.Office.RoomWallTrimDark, "the lid row"},
		{7, 2, f.TankWater, "the water's body"},
		{7, 1, f.TankWaterLine, "the lit surface row under the lid"},
		{3, 9, f.WoodTop, "the cabinet row"},
		{7, 9, f.WoodTrim, "the cabinet's seam"},
		{3, 10, f.WoodTrim, "the cabinet's base"},
		{4, 7, f.WoodTrim, "the gravel, even columns"},
		{5, 7, f.WoodTop, "the gravel, odd columns"},
	} {
		if got := buf.At(x0+c.dx, y0+c.dy); got != c.want {
			t.Errorf("%s is %v, want %v", c.what, got, c.want)
		}
	}
	lane := func(dy int, color pix.RGB) int {
		n := 0
		for dx := 1; dx < vis.W-1; dx++ {
			if buf.At(x0+dx, y0+dy) == color {
				n++
			}
		}
		return n
	}
	if lane(3, f.TankFish) == 0 {
		t.Error("no fish patrols the upper lane")
	}
	if lane(5, f.TankFishAlt) == 0 {
		t.Error("no alt fish patrols the lower lane")
	}
	for _, p := range [][2]int{{2, 5}, {2, 6}, {2, 7}, {3, 6}} {
		if got := buf.At(x0+p[0], y0+p[1]); got != f.TankPlant {
			t.Errorf("the plant sprig at %v is %v", p, got)
		}
	}
}

// Each fish patrols its whole lane and back, the glass never breached, and the
// bubble climbs from the gravel to the surface.
func TestTheFishPatrolTheirLanes(t *testing.T) {
	th := normal()
	f, vis := th.Furniture, layout.Def(worldtest.Office().Pack, layout.FishTank).Visual
	starts, rises := map[int]bool{}, map[int]bool{}
	for step := range uint64(400) {
		buf := pix.NewBuffer(vis.W, vis.H, blank)
		paintFishTank(buf, layout.Point{X: vis.W / 2, Y: vis.H / 2}, vis, clock.BeatAtMS(step*clock.FullTickMS), th)
		n := 0
		for dx := 1; dx < vis.W-1; dx++ {
			if buf.At(dx, 3) == f.TankFish {
				if n == 0 {
					starts[dx] = true
				}
				n++
			}
		}
		// the bubble, painted later, may cover a fish's cell
		if n < 2 || n > 3 {
			t.Fatalf("step %d: a fish %d long", step, n)
		}
		if buf.At(0, 3) != th.Office.RoomWallTrimDark || buf.At(vis.W-1, 3) != th.Office.RoomWallTrimDark {
			t.Fatalf("step %d: a fish breached the glass", step)
		}
		for dy := 2; dy < vis.H-4; dy++ {
			if buf.At(vis.W-3, dy) == f.TankWaterLine {
				rises[dy] = true
			}
		}
	}
	expectAltFishPatrol(t, th)
	if !starts[1] || !starts[vis.W-4] {
		t.Errorf("the fish starts at %v, not from end to end", starts)
	}
	if len(rises) != vis.H-6 {
		t.Errorf("the bubble rests on rows %v, want %d of them", rises, vis.H-6)
	}
}

// expectAltFishPatrol checks that the second fish starts its patrol seven columns
// along, and turns at the end.
func expectAltFishPatrol(t *testing.T, th *theme.Theme) {
	t.Helper()
	f, vis := th.Furniture, layout.Def(worldtest.Office().Pack, layout.FishTank).Visual
	for step, want := range map[uint64]int{0: 8, 2: 10, 3: 9} {
		buf := pix.NewBuffer(vis.W, vis.H, blank)
		paintFishTank(buf, layout.Point{X: vis.W / 2, Y: vis.H / 2}, vis, clock.BeatAtMS(step*4*clock.FullTickMS), th)
		if buf.At(want, 5) != f.TankFishAlt || buf.At(want-1, 5) == f.TankFishAlt {
			t.Errorf("step %d: the alt fish does not start at column %d", step, want)
		}
	}
}

func TestMeetingChairsPaintWithBackrestsTowardTheTableEnds(t *testing.T) {
	f, pos, fabric := normal().Furniture, layout.Point{X: 20, Y: 10}, officeFurniture()
	west, east := pix.NewBuffer(40, 20, carpetTan), pix.NewBuffer(40, 20, carpetTan)
	paintMeetingChair(west, chairBoxAt(pos), true, normal(), officeFurniture())
	paintMeetingChair(east, chairBoxAt(pos), false, normal(), officeFurniture())
	for y, row := range []string{"B......", "BLLLLL.", "BFFFFF.", "BFFFFF.", "BFFFFF.", ".B...B.", ".B...B."} {
		for x, ch := range row {
			want := map[rune]pix.RGB{'.': carpetTan, 'B': f.ChairTrim, 'L': fabric.MeetingFabricLit, 'F': fabric.MeetingFabric}[ch]
			if got := west.At(pos.X-3+x, pos.Y-3+y); got != want {
				t.Errorf("west-backed (%d,%d) is %v, want %c", x, y, got, ch)
			}
			if got := east.At(pos.X+3-x, pos.Y-3+y); got != want {
				t.Errorf("east-backed (%d,%d) is %v, want %c", 6-x, y, got, ch)
			}
		}
	}
}

func TestMeetingChairFabricMatchesTheSofaSpritePalette(t *testing.T) {
	for key, want := range map[rune]pix.RGB{'C': officeFurniture().MeetingFabric, 'G': officeFurniture().MeetingFabricLit} {
		if px, ok := testPack(t).Palette().Get(key); !ok || px.C != want {
			t.Errorf("sofa %q is %v, the chair's %v", key, px.C, want)
		}
	}
}

// The coat rack's catalog painter draws it over its box, pinned by its pole as
// today's roster pins it or by its box's corner as a built floor does.
func TestACoatRackIsDrawnOverItsBoxHoweverItIsPinned(t *testing.T) {
	pole := layout.Point{X: 10, Y: 2}
	box := layout.CoatRackRectAt(worldtest.Office().Pack, pole)
	ctx := &Context{Theme: normal(), Parts: officeParts(), Signals: officeSignals()}
	for _, at := range []layout.Point{pole, {X: box.X, Y: box.Y}} {
		buf := pix.NewBuffer(32, 16, blank)
		painters["coat_rack"](ctx, buf, &layout.Fixture{At: at, Pivot: layout.PivotTopLeft, Visual: box, Furniture: "coat_rack"})
		if got, ok := paintedBox(buf, blank); !ok || got != box {
			t.Errorf("pinned at %v: painted %+v, want its box %+v", at, got, box)
		}
	}
}

func TestACoatRackFillsExactlyItsBounds(t *testing.T) {
	buf := pix.NewBuffer(32, 16, blank)
	pos := layout.Point{X: 10, Y: 2}
	paintCoatRack(buf, pos, normal())
	if got, ok := paintedBox(buf, blank); !ok || got != layout.CoatRackRectAt(worldtest.Office().Pack, pos) {
		t.Errorf("painted %+v, want %+v", got, layout.CoatRackRectAt(worldtest.Office().Pack, pos))
	}
	f, c := normal().Furniture, normal().Appliance.Coats
	for y, row := range []string{"..P..", "00P..", "00P..", "..P11", "..P11", "22P..", "22P..", "..P..", "..P..", "..P..", "..P..", ".TTT."} {
		for x, ch := range row {
			want := map[rune]pix.RGB{'.': blank, 'P': f.WoodTrim, 'T': f.WoodTop, '0': c[0], '1': c[1], '2': c[2]}[ch]
			if got := buf.At(8+x, 2+y); got != want {
				t.Errorf("(%d,%d) is %v, want %c", x, y, got, ch)
			}
		}
	}
}

func TestWaterCoolerGlugsARisingBubble(t *testing.T) {
	pantry := layout.PantryRoom{Bounds: layout.Bounds{X: 4, Y: 4, W: 30, H: 40}, CounterSize: layout.Size{W: 20, H: 8}}
	box, ok := pantry.WaterCoolerRect(worldtest.Office().Pack)
	if !ok {
		t.Fatal("the cooler must fit")
	}
	render := func(ms int64) *pix.Buffer {
		buf := pix.NewBuffer(60, 60, blank)
		paintWaterCooler(buf, box, clock.Full.Beat(atMS(ms)), normal(), officeFurniture())
		return buf
	}
	bubble := normal().Furniture.TankWaterLine
	if got := render(100).At(box.X+1, box.Y+1); got != bubble {
		t.Errorf("the bubble starts low in the bottle: %v", got)
	}
	if got := render(500).At(box.X+1, box.Y); got != bubble {
		t.Errorf("the bubble rises a row: %v", got)
	}
	rest := render(1_500)
	if rest.At(box.X+1, box.Y) == bubble || rest.At(box.X+1, box.Y+1) == bubble {
		t.Error("a bubble in the rest of the cycle")
	}
	if got := rest.At(box.X, box.Y+3); got != normal().Office.BuildingLight {
		t.Errorf("the body under the bottle is %v", got)
	}
}

// chairBoxAt is the box of a meeting chair centered on at, as the catalog sizes it.
func chairBoxAt(at layout.Point) layout.Bounds {
	size := layout.Def(worldtest.Office().Pack, layout.MeetingChair).Visual
	tl := layout.AnchoredTopLeft(layout.PivotCenter, at, size.W, size.H)
	return layout.Bounds{X: tl.X, Y: tl.Y, W: size.W, H: size.H}
}
