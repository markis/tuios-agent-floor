package paint

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
)

// standIn paints a box, the pieces of one test told apart by their color.
func standIn(row int, l layer, box layout.Bounds, c pix.RGB) drawable {
	return drawable{row: row, layer: l, paint: func(_ *Context, buf *pix.Buffer) {
		for y := box.Y; y < box.Bottom(); y++ {
			for x := box.X; x < box.Right(); x++ {
				buf.Put(x, y, c)
			}
		}
	}}
}

// Fixtures are painted in SortRow order: of two overlapping stand-ins the one
// on the larger row wins, whatever the queue's order.
func TestTheLargerSortRowPaintsOnTop(t *testing.T) {
	near, far := pix.RGB{R: 200}, pix.RGB{B: 200}
	a := standIn(20, underFigures, layout.Bounds{X: 2, Y: 2, W: 6, H: 6}, near)
	b := standIn(10, underFigures, layout.Bounds{X: 4, Y: 4, W: 6, H: 6}, far)
	for _, queue := range [][]drawable{{a, b}, {b, a}} {
		buf := pix.NewBuffer(12, 12, blank)
		sortDrawables(queue)
		for _, d := range queue {
			d.paint(nil, buf)
		}
		if buf.At(5, 5) != near || buf.At(9, 9) != far || buf.At(2, 2) != near {
			t.Errorf("overlap %v, want the larger row's %v", buf.At(5, 5), near)
		}
	}
}

// Two fixtures of an office stand over each other by their rows in the frame:
// a desk and the plant south of it, moved onto it.
func TestAFixtureSouthOfAnotherCoversIt(t *testing.T) {
	ctx := alone(t, normal(), 0, deskLights(t, layout.Point{X: 20, Y: 20}, art.South, 0))
	desk := deskAt(layout.Point{X: 20, Y: 20}, art.South)
	table := &layout.Fixture{
		Kind: layout.FixtureSideTable, At: layout.Point{X: 27, Y: 24}, Furniture: layout.CatalogName(layout.LoungeSideTable),
	}
	for _, c := range []struct {
		deskRow, tableRow int
		wood              bool
	}{{28, 30, true}, {30, 28, false}} {
		queue := []drawable{fixtureDrawable(table), fixtureDrawable(desk)}
		queue[0].row, queue[1].row = c.tableRow, c.deskRow
		sortDrawables(queue)
		buf := pix.NewBuffer(60, 60, blank)
		for _, d := range queue {
			d.paint(ctx, buf)
		}
		if got := buf.At(27, 23) == normal().Furniture.Magazine; got != c.wood {
			t.Errorf("desk row %d, table row %d: the table on top is %v", c.deskRow, c.tableRow, got)
		}
	}
}

func TestDrawablesSortAscendingByRowThenLayerKeepingTiesInQueueOrder(t *testing.T) {
	colors := []pix.RGB{{R: 1}, {R: 2}, {R: 3}, {R: 4}, {R: 5}}
	box := layout.Bounds{W: 1, H: 1}
	queue := []drawable{
		standIn(30, underFigures, box, colors[4]),
		standIn(10, overFigures, box, colors[2]),
		standIn(10, underFigures, box, colors[0]),
		standIn(10, underFigures, box, colors[1]),
		standIn(20, underFigures, box, colors[3]),
	}
	sortDrawables(queue)
	got := make([]pix.RGB, 0, len(queue))
	for _, d := range queue {
		buf := pix.NewBuffer(1, 1, black)
		d.paint(nil, buf)
		got = append(got, buf.At(0, 0))
	}
	if !slices.Equal(got, colors) {
		t.Errorf("painted in the order %v, want %v", got, colors)
	}
}

// Every band of every room wall is queued, over a figure on its own row.
func TestEveryRoomWallBandIsQueued(t *testing.T) {
	s := office(t, 240, 160)
	queue := queueRoomWalls(s, normal(), officeGlass())
	i := 0
	for _, p := range s.WallPieces {
		for _, b := range p.SortBands() {
			if queue[i].row != b.Depth || queue[i].layer != overFigures {
				t.Errorf("band %d at row %d layer %d, want row %d", i, queue[i].row, queue[i].layer, b.Depth)
			}
			i++
		}
	}
	if i == 0 || i != len(queue) {
		t.Errorf("%d queued of %d bands", len(queue), i)
	}
}

func TestBlitCenteredLandsTopLeftAtPosMinusHalfSize(t *testing.T) {
	// The 3x2 frame's ODD width pins the FLOOR division.
	marker := art.Pixel{C: pix.RGB{R: 9, G: 8, B: 7}, Opaque: true}
	f := art.NewFrame(3, 2, []art.Pixel{marker, marker, marker, marker, marker, marker})
	buf := pix.NewBuffer(20, 20, black)
	blitCentred(f, layout.Point{X: 10, Y: 10}, buf)
	if got, _ := paintedBox(buf, black); got != (layout.Bounds{X: 9, Y: 9, W: 3, H: 2}) {
		t.Errorf("painted %+v", got)
	}
}

func TestBlitFlippedTurnsTheFrameUpsideDown(t *testing.T) {
	a, b := art.Pixel{C: pix.RGB{R: 1}, Opaque: true}, art.Pixel{C: pix.RGB{G: 2}, Opaque: true}
	f := art.NewFrame(2, 3, []art.Pixel{a, a, {}, b, b, {}})
	buf := pix.NewBuffer(6, 6, blank)
	blitCentredFlipped(f, layout.Point{X: 2, Y: 2}, buf)
	for _, c := range []struct {
		x, y int
		want pix.RGB
	}{{1, 1, b.C}, {2, 1, blank}, {1, 2, blank}, {2, 2, b.C}, {1, 3, a.C}, {2, 3, a.C}} {
		if got := buf.At(c.x, c.y); got != c.want {
			t.Errorf("(%d,%d) is %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// behind is what lies behind the glass in its tests.
var behind = pix.RGB{R: 220, G: 40, B: 40}

// run is an E-W wall 40 units long.
func run() layout.WallPiece {
	return layout.WallPiece{Axis: layout.Horizontal, Line: 20, Start: 0, End: 39}
}

func TestAPaneIsWhatIsBehindItAFewStopsLighter(t *testing.T) {
	g := newGlass(run(), normal(), officeGlass())
	if got, want := g.over(behind, 3, 5), behind.Ramp(3); got != want {
		t.Errorf("a pane is %v, want %v", got, want)
	}
	v := newGlass(layout.WallPiece{Axis: layout.Vertical, Start: 0, End: 39, North: 0, South: 39}, normal(), officeGlass())
	if got, want := v.over(behind, 2, 3), behind.Ramp(4); got != want {
		t.Errorf("edge-on a pane is %v, want a stop denser, %v", got, want)
	}
}

func TestTheFrameIsTheThemesWhateverIsBehindIt(t *testing.T) {
	g, other := newGlass(run(), normal(), officeGlass()), pix.RGB{R: 10, G: 200, B: 90}
	trim := normal().Office.RoomWallTrimLight
	rim := pix.RGB{R: lifted(trim.R, 125), G: lifted(trim.G, 135), B: lifted(trim.B, 124)}
	post := pix.RGB{R: lifted(trim.R, 18), G: lifted(trim.G, 52), B: lifted(trim.B, 86)}
	depth := run().Visual().Size.H
	for _, c := range []struct {
		dx, dy int
		want   pix.RGB
		what   string
	}{{3, 0, rim, "rim"}, {10, 5, post, "mullion"}, {3, depth - 1, post, "sill"}} {
		a, b := g.over(behind, c.dx, c.dy), g.over(other, c.dx, c.dy)
		if a != c.want || b != c.want {
			t.Errorf("the %s is %v and %v, want %v", c.what, a, b, c.want)
		}
	}
}

// lifted is v plus by, saturating.
func lifted(v, by uint8) uint8 { return uint8(min(int(v)+int(by), 255)) }

func TestAFaceOnPaneCatchesAGlintInItsTopCorner(t *testing.T) {
	g := newGlass(run(), normal(), officeGlass())
	rim := g.over(behind, 3, 0)
	// five cells in along plus across, and two more
	for _, p := range [][2]int{{4, 1}, {1, 4}, {6, 1}, {14, 1}, {12, 5}} {
		if got := g.over(behind, p[0], p[1]); got != rim {
			t.Errorf("(%d,%d) is %v, no glint", p[0], p[1], got)
		}
	}
	for _, p := range [][2]int{{5, 1}, {3, 1}, {7, 1}} {
		if got := g.over(behind, p[0], p[1]); got != behind.Ramp(3) {
			t.Errorf("(%d,%d) is %v: a stroke is one cell wide", p[0], p[1], got)
		}
	}
}

func TestAnEdgeOnRunCatchesNoGlint(t *testing.T) {
	p := layout.WallPiece{Axis: layout.Vertical, Start: 0, End: 39, North: 0, South: 39}
	g := newGlass(p, normal(), officeGlass())
	rim := g.over(behind, 0, 3)
	for along := range 40 {
		for across := 1; across < p.Visual().Size.W; across++ {
			if g.over(behind, across, along) == rim {
				t.Errorf("a glint at (%d, %d)", across, along)
			}
		}
	}
}

func TestAMullionKeepsTwoUnitsClearOfEveryJambAndJoint(t *testing.T) {
	const margin = 2
	met := 0
	for _, s := range offices(t) {
		for _, p := range s.WallPieces {
			run := p.ClearRun()
			for _, post := range newGlass(p, normal(), officeGlass()).posts {
				met++
				if run.Start+margin > post || post+margin >= run.End {
					t.Errorf("%dx%d: %+v's post %d in %v", s.BufW, s.BufH, p, post, run)
				}
			}
		}
	}
	if met == 0 {
		t.Error("the sweep met no mullion")
	}
}

// paintWhole paints all of p, which its bands add up to.
func paintWhole(buf *pix.Buffer, p layout.WallPiece) {
	for _, d := range queueRoomWalls(&layout.Scene{WallPieces: []layout.WallPiece{p}}, normal(), officeGlass()) {
		d.paint(nil, buf)
	}
}

// The glass is endpoint-INCLUSIVE, so each jamb must COVER its cut end, or a
// 1px glass sliver survives between post and opening.
func TestVDoorJambsSitFlushOnBothCutEnds(t *testing.T) {
	buf := pix.NewBuffer(20, 60, carpetTan)
	paintWhole(buf, layout.WallPiece{Axis: layout.Vertical, Line: 5, Start: 10, End: 24, North: 10, South: 24, JambEnd: true})
	paintWhole(buf, layout.WallPiece{Axis: layout.Vertical, Line: 5, Start: 38, End: 52, North: 38, South: 52, JambStart: true})
	for _, y := range []int{23, 24, 38, 39} {
		if got := buf.At(5, y); got != normal().Office.RoomWallTrimDark {
			t.Errorf("row %d is %v, not jamb", y, got)
		}
	}
	for y := 25; y < 38; y++ {
		if buf.At(5, y) != carpetTan {
			t.Errorf("row %d is the OPENING", y)
		}
	}
}

func TestHDoorJambsSitFlushOnBothCutEnds(t *testing.T) {
	buf := pix.NewBuffer(60, 30, carpetTan)
	paintWhole(buf, layout.WallPiece{Axis: layout.Horizontal, Line: 20, Start: 5, End: 19, JambEnd: true})
	paintWhole(buf, layout.WallPiece{Axis: layout.Horizontal, Line: 20, Start: 33, End: 47, JambStart: true})
	for _, x := range []int{18, 19, 33, 34} {
		if got := buf.At(x, 20); got != normal().Office.RoomWallTrimDark {
			t.Errorf("column %d is %v, not jamb", x, got)
		}
	}
	for x := 20; x < 33; x++ {
		if buf.At(x, 20) != carpetTan {
			t.Errorf("column %d is the OPENING", x)
		}
	}
}

// A wall in bands is the wall whole: the glass is laid from the wall's own top,
// so its rhythm runs on across them.
func TestAWallsBandsAddUpToItsGlass(t *testing.T) {
	p := layout.WallPiece{Axis: layout.Vertical, Line: 5, Start: 3, End: 52, North: 3, South: 52}
	buf, want := pix.NewBuffer(20, 60, carpetTan), pix.NewBuffer(20, 60, carpetTan)
	paintWhole(buf, p)
	g := newGlass(p, normal(), officeGlass())
	for dy := range 50 {
		for dx := range layout.WallThickV {
			want.Put(5+dx, 3+dy, g.over(carpetTan, dx, dy))
		}
	}
	expectEqual(t, "banded", buf, want)
}

// A band paints its own rows alone, its jambs' included: the rest of the wall
// sorts elsewhere.
func TestABandPaintsOnlyItsRows(t *testing.T) {
	p := layout.WallPiece{Axis: layout.Vertical, Line: 5, Start: 3, End: 22, North: 3, South: 22, JambStart: true, JambEnd: true}
	bands := p.SortBands()
	for i, d := range queueRoomWalls(&layout.Scene{WallPieces: []layout.WallPiece{p}}, normal(), officeGlass()) {
		buf := pix.NewBuffer(20, 40, carpetTan)
		d.paint(nil, buf)
		rows := bands[i].Rows
		if got, ok := paintedBox(buf, carpetTan); !ok || got != (layout.Bounds{X: 5, Y: rows.Start, W: layout.WallThickV, H: rows.Len()}) {
			t.Errorf("band %v painted %+v", rows, got)
		}
	}
}

func TestGlassWallsClampAtTheBuffersEdge(t *testing.T) {
	buf := pix.NewBuffer(40, 16, black)
	paintWhole(buf, layout.WallPiece{Axis: layout.Horizontal, Line: 15, Start: 0, End: 39})
	if _, ok := paintedBox(buf, black); !ok {
		t.Error("in-bounds glass rows should still paint")
	}
	buf = pix.NewBuffer(12, 40, black)
	paintWhole(buf, layout.WallPiece{Axis: layout.Vertical, Line: 11, Start: 5, End: 20, North: 5, South: 20})
	if got, ok := paintedBox(buf, black); !ok || got.X != 11 {
		t.Errorf("the in-bounds glass column should paint, painted %+v", got)
	}
}
