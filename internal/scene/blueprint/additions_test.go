package blueprint

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The five fixed additions to the format: a panel's share as a percent, a tile
// that may end part-way, a piece that needs room, desks numbered tile copy by
// tile copy, and a drawing for one exact pane.

// withLegend is text with lines added to its legend, first.
func withLegend(text string, lines ...string) string {
	return strings.Replace(text, "@legend\n", "@legend\n"+strings.Join(lines, "\n")+"\n", 1)
}

// regionWidth is the width of fl's region called name, failing t where it has
// none.
func regionWidth(t *testing.T, fl *layout.Floor, name string) int {
	t.Helper()
	for _, r := range fl.Regions {
		if r.Name == name {
			return r.Bounds.W
		}
	}
	t.Fatalf("no region %s among %+v", name, fl.Regions)
	return 0
}

// percentText is two panels side by side, 30 rows tall, sharing the floor by
// frame: west, westW wide, holding the nook; main, mainW wide, a desk at its
// column 2, west of its stretch column. The lane runs along both.
func percentText(frame string, westW, mainW int) string {
	rows := pad("1", 30)
	west := sketch{
		name: "west", cols: pad("1", westW), rows: rows,
		regions: []drawing{{fill{'v', 0, 0, westW, 24}, fill{'l', 0, 24, westW, 30}}}, furniture: []drawing{{}},
	}
	main := sketch{
		name: "main", cols: pad(strings.Repeat("=", 20)+"1", mainW), rows: rows,
		regions: []drawing{{fill{'w', 0, 0, mainW, 24}, fill{'l', 0, 24, mainW, 30}}}, furniture: []drawing{{at('D', 2, 2)}},
	}
	return sketched("@frame columns "+frame+"\n", west, main)
}

// wantMinSizeWidth fails t unless f's MinSize is w wide, f resolves at the
// pane whose floor box is that wide, and is too small one pixel narrower.
func wantMinSizeWidth(t *testing.T, f *File, w int) {
	t.Helper()
	least := f.MinSize()
	if least.W != w {
		t.Errorf("MinSize %+v, want %d wide", least, w)
	}
	if _, err := f.Resolve(paneFor(t, least), nil); err != nil {
		t.Errorf("at its MinSize %+v: %v", least, err)
	}
	if _, err := f.Resolve(paneFor(t, layout.Size{W: least.W - 1, H: least.H}), nil); !errors.Is(err, errTooSmall) {
		t.Errorf("a pixel narrower than its MinSize %+v: %v, want too small", least, err)
	}
}

func TestAPanelTakesItsPercent(t *testing.T) {
	f := layoutOf(t, percentText("west:28% main:1", 10, 40))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 226, H: 30}))
	if west := regionWidth(t, fl, "nook"); west != 63 || fl.Desks[0].At.X-box.X != 63+2 {
		t.Errorf("on a floor 226 wide the west panel is %d wide and main's desk at %d; want floor(226*28/100) = 63, and 65",
			west, fl.Desks[0].At.X-box.X)
	}
	for w := 55; w <= 320; w++ {
		fl, box := resolve(t, f, paneFor(t, layout.Size{W: w, H: 30}))
		west := regionWidth(t, fl, "nook")
		if west != w*28/100 || fl.Desks[0].At.X-box.X != west+2 || regionWidth(t, fl, "lane") != w {
			t.Errorf("width %d: west %d, main's desk at %d, lane %d; want west %d, the rest main's", w,
				west, fl.Desks[0].At.X-box.X, regionWidth(t, fl, "lane"), w*28/100)
		}
	}
	// West's share holds its 10 columns from 36, main's 40 from 55 - 15.
	wantMinSizeWidth(t, f, 55)

	// Drawn wider than its percent, 20 columns, west fits from 72, where
	// floor(72*28/100) is 20; at 71 it is 19, and the pane is too small.
	wide := layoutOf(t, percentText("west:28% main:1", 20, 40))
	wantMinSizeWidth(t, wide, 72)
	if _, err := wide.Resolve(paneFor(t, layout.Size{W: 55, H: 30}), nil); !errors.Is(err, errTooSmall) {
		t.Errorf("west drawn 20 wide on a floor 55 wide, its share 15: %v, want too small", err)
	}
}

func TestPercentPanelsFitFromTheirMinSizeOn(t *testing.T) {
	// a:30% b:29% c:1, drawn 10, 10 and 40 wide. What c is left is not
	// monotone in the width: at 95 it is 95-28-27 = 40, at 94 94-28-27 = 39, at
	// 93 93-27-26 = 40 again. MinSize is where every width from it on fits, and
	// a narrower floor is too small, 93 among them.
	a := sketch{
		name: "a", cols: pad("1", 10), rows: pad("1", 30),
		regions: []drawing{{fill{'v', 0, 0, 10, 24}, fill{'l', 0, 24, 10, 30}}}, furniture: []drawing{{}},
	}
	b := a
	b.name = "b"
	c := sketch{
		name: "c", cols: pad("1", 40), rows: pad("1", 30),
		regions: []drawing{{fill{'w', 0, 0, 40, 24}, fill{'l', 0, 24, 40, 30}}}, furniture: []drawing{{at('D', 2, 2)}},
	}
	b.regions = []drawing{{fill{'u', 0, 0, 10, 24}, fill{'l', 0, 24, 10, 30}}}
	f := layoutOf(t, sketched("@frame columns a:30% b:29% c:1\n", a, b, c))
	wantMinSizeWidth(t, f, 95)
	for w := 95; w <= 320; w++ {
		if _, err := f.Resolve(paneFor(t, layout.Size{W: w, H: 30}), nil); err != nil {
			t.Errorf("width %d, past MinSize: %v", w, err)
		}
	}
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 93, H: 30}), nil); !errors.Is(err, errTooSmall) {
		t.Errorf("width 93, under MinSize though its shares hold: %v, want too small", err)
	}
}

// partWay is a panel 40 wide and 40 tall, cols as given: a desk in the tile's
// first column and one in its fifth, a trash bin in fixed column 20, a rug over
// the tile's columns alone, the lane at its foot.
func partWay(cols string) string {
	return sketched("", sketch{
		name: "main", cols: cols, rows: pad("1", 40),
		regions: []drawing{
			{fill{'w', 0, 0, 40, 34}, fill{'l', 0, 34, 40, 40}},
			{fill{'u', 1, 26, 6, 32}},
		},
		furniture: []drawing{{at('D', 1, 2), at('D', 5, 16), at('b', 20, 28)}},
	})
}

// rugWidth is the width of fl's one finish.
func rugWidth(t *testing.T, fl *layout.Floor) int {
	t.Helper()
	if len(fl.Finishes) != 1 {
		t.Fatalf("finishes %+v, want the rug", fl.Finishes)
	}
	return fl.Finishes[0].Bounds.W
}

func TestATileEndsPartWay(t *testing.T) {
	// cols "=ttTtt1=...": a tile of 5 columns cut after its third. With 8
	// extra, one whole copy (5) leaves 3, and a partial copy of 3 columns
	// follows the whole ones: the desk in the tile's first column is in it, the
	// one in its fifth is not, and the stretch column gets nothing.
	f := layoutOf(t, partWay(pad("=ttTtt1", 40)))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 48, H: 40}))
	wantDesks(t, fl, box, layout.Point{X: 1, Y: 2}, layout.Point{X: 6, Y: 2}, layout.Point{X: 11, Y: 2},
		layout.Point{X: 5, Y: 16}, layout.Point{X: 10, Y: 16})
	wantPieces(t, fl, box, "trash_bin(28,28)")
	if got := rugWidth(t, fl); got != 13 {
		t.Errorf("the rug over the tile is %d wide, want 13: two whole copies and the partial one", got)
	}
	// With 7 extra, the 2 left after the whole copy are short of the cut's 3:
	// no partial copy, and the 2 go to the stretch column.
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 47, H: 40}))
	wantDesks(t, fl, box, layout.Point{X: 1, Y: 2}, layout.Point{X: 6, Y: 2}, layout.Point{X: 5, Y: 16}, layout.Point{X: 10, Y: 16})
	wantPieces(t, fl, box, "trash_bin(27,28)")
	if got := rugWidth(t, fl); got != 10 {
		t.Errorf("the rug over the tile is %d wide, want 10: two whole copies", got)
	}
}

func TestAPartialCopyEndsAtTheFurthestCutThatFits(t *testing.T) {
	// "=tTtTt1": cuts after the tile's second and fourth columns. What is left
	// after the whole copies, 1, 3 and 4, gives no partial copy, one of 2, and
	// one of 4.
	f := layoutOf(t, partWay(pad("=tTtTt1", 40)))
	for _, c := range []struct{ w, rug int }{{46, 10}, {48, 12}, {49, 14}} {
		fl, _ := resolve(t, f, paneFor(t, layout.Size{W: c.w, H: 40}))
		if got := rugWidth(t, fl); got != c.rug {
			t.Errorf("width %d: the rug over the tile is %d wide, want %d", c.w, got, c.rug)
		}
	}
}

func TestATileOfOnlyCutsIsATile(t *testing.T) {
	cuts, tiles := layoutOf(t, partWay(pad("=TTTTT1", 40))), layoutOf(t, partWay(pad("=ttttt1", 40)))
	for w := 40; w <= 60; w++ {
		v := paneFor(t, layout.Size{W: w, H: 40})
		got, _ := resolve(t, cuts, v)
		want, _ := resolve(t, tiles, v)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("width %d: a tile of T marks resolves to %+v, a tile of t to %+v", w, got, want)
		}
	}
}

func TestATileEndsPartWayOnBothAxes(t *testing.T) {
	// The same cut tile across the columns and down the rows, 8 extra on each:
	// the bin in the tile's first column and row is copied at 1, 6 and 11 on
	// each axis, partial copies with the rest; the cooler @placed in the
	// tile's second column and a fixed row, at 2, 7 and 12.
	marks := pad("=ttTtt1", 40)
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: marks, rows: marks,
		regions:   []drawing{{fill{'w', 0, 0, 40, 34}, fill{'l', 0, 34, 40, 40}}},
		furniture: []drawing{{at('b', 1, 1), at('D', 20, 20), at('c', 2, 20)}},
	}))
	placed := layoutOf(t, laidText("", "lwbDc.", panelText("main", marks, marks,
		drawing{fill{'w', 0, 0, 40, 34}, fill{'l', 0, 34, 40, 40}},
		layerFurniture, drawing{at('b', 1, 1), at('D', 20, 20)}, "@place c 2 20")))
	v := paneFor(t, layout.Size{W: 48, H: 48})
	fl, box := resolve(t, f, v)
	want := make([]string, 0, 12)
	for _, y := range []int{1, 6, 11} {
		for _, x := range []int{1, 6, 11} {
			want = append(want, fmt.Sprintf("trash_bin(%d,%d)", x, y))
		}
	}
	want = append(want, "water_cooler(2,28)", "water_cooler(7,28)", "water_cooler(12,28)")
	wantPieces(t, fl, box, want...)
	got, _ := resolve(t, placed, v)
	if !reflect.DeepEqual(slices.Sorted(slices.Values(pieceNames(got, box))), slices.Sorted(slices.Values(want))) {
		t.Errorf("@placed: pieces %v, want those drawn, %v", pieceNames(got, box), want)
	}
}

// pieceNames is fl's pieces, each written entry(x,y) from box's corner.
func pieceNames(fl *layout.Floor, box layout.Bounds) []string {
	names := make([]string, 0, len(fl.Pieces))
	for _, p := range fl.Pieces {
		names = append(names, fmt.Sprintf("%s(%d,%d)", p.Piece.Name, p.At.X-box.X, p.At.Y-box.Y))
	}
	return names
}

// roomText is a panel 60 wide and 30 tall, a desk, the lane, a tile of 10
// columns from column 30; in the tile, and in a fixed column, a printer that
// needs a floor 120 by 60, where room is true. On a floor 120 wide the tile
// has 7 copies, on one 200 wide 15.
func roomText(room bool) string {
	furniture := drawing{at('D', 2, 2)}
	if room {
		furniture = append(furniture, at('q', 33, 10), at('q', 50, 16))
	}
	text := sketched("", sketch{
		name: "main", cols: pad("1", 30) + "tttttttttt" + strings.Repeat("=", 20), rows: pad("1", 30),
		regions: []drawing{{fill{'l', 0, 24, 60, 30}}}, furniture: []drawing{furniture},
	})
	if room {
		text = withLegend(text, "  q  printer from 120x60")
	}
	return text
}

func TestAPieceNeedsRoom(t *testing.T) {
	f := layoutOf(t, roomText(true))
	for _, c := range []struct {
		box      layout.Size
		printers int
	}{
		{layout.Size{W: 119, H: 80}, 0},
		{layout.Size{W: 130, H: 59}, 0},
		{layout.Size{W: 120, H: 60}, 7 + 1},
		{layout.Size{W: 200, H: 100}, 15 + 1},
	} {
		fl, _ := resolve(t, f, paneFor(t, c.box))
		n := 0
		for _, p := range fl.Pieces {
			if p.Piece.Name == "printer" {
				n++
			}
		}
		if n != c.printers {
			t.Errorf("floor box %+v: %d printers, want %d", c.box, n, c.printers)
		}
	}
	// Left out, the printers leave nothing behind: the floor is the one a file
	// without them makes, and so is the office built from it.
	v := paneFor(t, layout.Size{W: 119, H: 80})
	got, _ := resolve(t, f, v)
	want, _ := resolve(t, layoutOf(t, roomText(false)), v)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the floor without room for the printers:\n%+v\nwant the floor of a file without them:\n%+v", got, want)
	}
	built, err := layout.Build(got)
	if err != nil {
		t.Fatal(err)
	}
	bare, err := layout.Build(want)
	if err != nil {
		t.Fatal(err)
	}
	if layouttest.Digest(built) != layouttest.Digest(bare) {
		t.Error("the office without room for the printers is not the office of a file without them")
	}
	for _, w := range built.Waypoints {
		if w.Piece.Name == "printer" {
			t.Errorf("a printer's waypoint at %+v", w)
		}
	}
}

func TestAPiecesRoomIsTheFloorsWithoutTheApron(t *testing.T) {
	// With @apron the grids are 34 rows tall and the floor 30: a printer that
	// needs a floor 60 by 30 stands on the pane whose floor box is 60x30, and
	// one that needs 60 by 31 does not, though the grids reach 34.
	for _, c := range []struct {
		from     string
		printers int
	}{{"60x30", 1}, {"60x31", 0}} {
		text := withLegend(laidText("@apron\n", "lxBpD.", apronPanel()+"@place q 40 20\n"), "  q  printer from "+c.from)
		fl, _ := resolve(t, layoutOf(t, text), paneFor(t, layout.Size{W: 60, H: 30}))
		n := 0
		for _, p := range fl.Pieces {
			if p.Piece.Name == "printer" {
				n++
			}
		}
		if n != c.printers {
			t.Errorf("from %s on a floor box 60x30 under a 4-row apron: %d printers, want %d", c.from, n, c.printers)
		}
	}
}

// latticeText is a file of one panel, the floor box of v, whose desks are
// today's pod lattice for floor 0 there, drawn from today's desks band. Its pod
// tile is 52 columns by 36 rows, a south desk at its (1, 1) and (23, 1) and a
// north desk at (1, 13) and (23, 13), so pods stand 52 and 36 apart, desk
// columns 22 apart and desk rows 12. The tile starts a column and a row before
// the band's first desk, so that, with the stretch column and row after it,
// whole copies fall where today counts whole pods along the columns (a pod
// whose 52 columns fit in the band past its first 10) and part-copies where
// today's desks are: cut after 14 columns, where a desk's ground fits, and
// after 36, the pod's second desk column too; after 8 rows, a desk row's
// ground, and after 20, the pod's second desk row. Below the band, the lane
// rows are fixed. order is its @desks word. False where the band is too small
// for a copy of the tile, as today forces a pod there.
func latticeText(t *testing.T, v layout.Viewport, order string) (string, bool) {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
	if !ok {
		return "", false
	}
	box, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v)
	band, first := s.CubicleBand, s.HomeDesks[0].At
	x0, y0 := first.X-box.X-1, first.Y-box.Y-1
	foot := box.Y + box.H - band.Y - band.H
	if band.Y != box.Y || band.X+band.W != box.X+box.W || x0+53 > box.W || y0+37+foot > box.H {
		return "", false
	}
	cols := strings.Repeat("=", x0) + strings.Repeat("t", 13) + "T" + strings.Repeat("t", 21) + "T" + strings.Repeat("t", 16) + "1"
	rows := strings.Repeat("=", y0) + strings.Repeat("t", 7) + "T" + strings.Repeat("t", 11) + "T" + strings.Repeat("t", 16) + "1" +
		strings.Repeat("=", foot)
	dw, dh := len(cols), len(rows)
	return sketched("@desks "+order+"\n", sketch{
		name: "band", cols: cols, rows: rows,
		regions: []drawing{{fill{'w', 0, 0, dw, dh - foot}, fill{'l', 0, dh - foot, dw, dh}}},
		furniture: []drawing{{
			at('D', x0+1, y0+1), at('D', x0+23, y0+1), at('d', x0+1, y0+13), at('d', x0+23, y0+13),
		}},
	}), true
}

// latticeOrders is a file's desks and today's on one pane.
type latticeOrders struct{ file, today []layout.HomeDesk }

// latticeDesks is the desks of latticeText for v, and today's there.
func latticeDesks(t *testing.T, v layout.Viewport, order string) latticeOrders {
	t.Helper()
	text, ok := latticeText(t, v, order)
	if !ok {
		t.Fatalf("premise: no lattice file at %+v", v.Size)
	}
	fl, _ := resolve(t, layoutOf(t, text), v)
	s, _ := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
	return latticeOrders{fl.Desks, s.HomeDesks}
}

// reordered is desks in the order of the indexes given.
func reordered(desks []layout.HomeDesk, order []int) []layout.HomeDesk {
	out := make([]layout.HomeDesk, len(order))
	for i, k := range order {
		out[i] = desks[k]
	}
	return out
}

// span is the indexes from a to b-1.
func span(a, b int) []int {
	out := make([]int, 0, b-a)
	for i := a; i < b; i++ {
		out = append(out, i)
	}
	return out
}

func TestDesksAreNumberedPodByPod(t *testing.T) {
	// @desks pods numbers whole pods and the row at the foot first, then the
	// part-pods at the east edge, their corner last: today's order, index for
	// index, on floor 0 at each pane. "rows left" is the band's rows past the
	// last whole pod's 36: a foot row stands at 8 or more, and today counts it
	// with the pod rows above it at 9 or more.
	for _, c := range []struct {
		v     layout.Viewport
		desks int
		what  string
	}{
		{layout.Full(240, 140), 24, "3 by 2 whole pods"},
		{layout.Full(190, 82), 10, "2 whole pods and a half pod, one pod row"},
		{layout.Full(190, 140), 20, "a half pod east of two pod rows"},
		{layout.Full(190, 199), 30, "a half pod east of three pod rows"},
		{layout.Full(226, 140), 24, "a part-pod of both desk columns east of two pod rows"},
		{layout.Full(240, 150), 30, "a foot row of south desks, 10 rows left, no part-pod at the east edge"},
		{layout.Full(240, 88), 18, "a foot row of south desks, 8 rows left, no part-pod at the east edge"},
		{layout.Full(190, 148), 25, "a half pod and a foot row of south desks, 9 rows left"},
		{layout.Full(190, 106), 20, "a half pod and a foot row of both desk rows, 20 rows left"},
	} {
		d := latticeDesks(t, c.v, "pods")
		if len(d.today) != c.desks {
			t.Fatalf("premise: %+v, %s, has %d desks today, want %d", c.v.Size, c.what, len(d.today), c.desks)
		}
		if !reflect.DeepEqual(d.file, d.today) {
			t.Errorf("%+v, %s: @desks pods gives %+v, want today's %+v", c.v.Size, c.what, d.file, d.today)
		}
	}
	if d := latticeDesks(t, layout.Full(240, 140), "drawn"); reflect.DeepEqual(d.file, d.today) {
		t.Error("premise: @desks drawn numbers the pods as today does, so the test shows nothing")
	}
}

// The accepted difference. Today numbers a foot row of south desks as a part
// row of its own, after the part-pods at the east edge, where exactly the 8
// rows its desks need are left past the last whole pod (at 9 or more it counts
// the row with the pods above it); @desks pods numbers the foot row in place,
// before the part-pods. Over the short sweep's panes for floor 0
// (TestDesksPodByPodDifferOnlyWhereAccepted) the lattice file is drawn at 95
// of 131, seats today's desks at each, and numbers them otherwise at 1 (1%):
// the framed 226x150, the one drawn pane with exactly 8 rows left. The sweep
// steps the height by 11; 190x88 and 190x208, pinned here, are off it.
func TestDesksPodByPodDifferWhereTodayCountsAPartRow(t *testing.T) {
	for _, c := range []struct {
		v     layout.Viewport
		desks int
		order []int // today's indexes, in the file's order
	}{
		// One pod row: today numbers the half pod 8-9, the foot row 10-13, its
		// corner 14; the file the foot row first, then 8-9, then 14.
		{layout.Full(190, 88), 15, slices.Concat(span(0, 8), span(10, 14), span(8, 10), []int{14})},
		// Three pod rows: today the half pods 24-29, the foot row 30-33, the
		// corner 34; the file 30-33, then 24-29, then 34.
		{layout.Full(190, 208), 35, slices.Concat(span(0, 24), span(30, 34), span(24, 30), []int{34})},
	} {
		d := latticeDesks(t, c.v, "pods")
		if len(d.today) != c.desks {
			t.Fatalf("premise: today seats %d desks at %+v, want %d", len(d.today), c.v.Size, c.desks)
		}
		if want := reordered(d.today, c.order); !reflect.DeepEqual(d.file, want) {
			t.Errorf("@desks pods at %+v gives %+v, want today's in the order %v, %+v", c.v.Size, d.file, c.order, want)
		}
	}
}

func TestDesksPodByPodDifferOnlyWhereAccepted(t *testing.T) {
	// Over the short sweep's panes for floor 0, the lattice file seats today's
	// desks, and numbers them otherwise exactly where the accepted difference
	// is: a part-pod at the east edge (14 or more columns past the whole pods),
	// and a foot row today numbers as a part-row (exactly 8 rows past them).
	drawn, differ := 0, 0
	byPlace := func(a, b layout.HomeDesk) int {
		return cmp.Or(cmp.Compare(a.At.Y, b.At.Y), cmp.Compare(a.At.X, b.At.X))
	}
	for _, v := range layouttest.ShortPanes() {
		text, ok := latticeText(t, v, "pods")
		if !ok {
			continue
		}
		drawn++
		fl, _ := resolve(t, layoutOf(t, text), v)
		s, _ := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !slices.Equal(slices.SortedFunc(slices.Values(fl.Desks), byPlace), slices.SortedFunc(slices.Values(s.HomeDesks), byPlace)) {
			t.Errorf("%+v: the lattice file seats %d desks, today %d, not at the same places", v.Size, len(fl.Desks), len(s.HomeDesks))
			continue
		}
		band, first := s.CubicleBand, s.HomeDesks[0].At
		rows, cols := (band.Y+band.H-first.Y)%36, (band.X+band.W-first.X)%52
		same, accepted := slices.Equal(fl.Desks, s.HomeDesks), cols >= 14 && rows == 8
		if !same {
			differ++
		}
		if same == accepted {
			t.Errorf("%+v, %d columns and %d rows past the whole pods: the orders agree %v, want %v", v.Size, cols, rows, same, !accepted)
		}
	}
	t.Logf("over %d short-sweep panes, the lattice file is drawn at %d; its desk order differs from today's at %d (%.0f%%)",
		len(layouttest.ShortPanes()), drawn, differ, 100*float64(differ)/float64(max(drawn, 1)))
	if drawn == 0 {
		t.Error("the lattice file is drawn at no pane of the sweep")
	}
}

func TestDesksOutsideATileComeAfter(t *testing.T) {
	// With @desks pods, a desk in no tile comes after every tiled desk, and
	// those in no tile as written; a tile on one axis has copies across the
	// panel on the other.
	body := panelText("main", pad("1", 20)+"tttttttttttttttttttt"+strings.Repeat("=", 30), pad("1", 40),
		drawing{fill{'l', 0, 34, 70, 40}}, layerFurniture, drawing{at('D', 2, 2), at('D', 22, 14)}, "@place D 50 20", "@place D 2 20")
	v := paneFor(t, layout.Size{W: 90, H: 40})
	fl, box := resolve(t, layoutOf(t, laidText("@desks pods\n", "lD.", body)), v)
	wantDesks(t, fl, box, layout.Point{X: 22, Y: 14}, layout.Point{X: 42, Y: 14},
		layout.Point{X: 2, Y: 2}, layout.Point{X: 70, Y: 20}, layout.Point{X: 2, Y: 20})
}

// withExact is text with lines added after its @lane line.
func withExact(text string, lines ...string) string {
	return strings.Replace(text, "@lane lane\n", "@lane lane\n"+strings.Join(lines, "\n")+"\n", 1)
}

// sealedText is plain called name, the lounge walled in with no door: it
// resolves, and Build refuses it.
func sealedText(t *testing.T, name string) string {
	t.Helper()
	return strings.Replace(layoutText(t, name, ""), "@wall lounge east door 50", "@wall lounge east\n@wall lounge south", 1)
}

func TestAnExactPaneUsesItsOwnDrawing(t *testing.T) {
	s, err := load(map[string]string{
		"big":     withExact(layoutText(t, "big", ""), "@exact 168x86 exact-a"),
		"exact-a": openFloorText(t, "exact-a"),
	}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	own := func(name string, v layout.Viewport) *layout.Scene {
		t.Helper()
		sc, ok := built(s.files[name], v, nil)
		if !ok {
			t.Fatalf("%s has no office at %+v", name, v.Size)
		}
		return sc
	}
	exact := paneFor(t, layout.Size{W: 168, H: 86})
	if sc, ok := s.scene("big", exact, nil); !ok || !sameOffice(sc, own("exact-a", exact)) || sameOffice(sc, own("big", exact)) {
		t.Errorf("big at %+v, whose floor box is 168x86: ok %v; want exact-a's office", exact.Size, ok)
	}
	wider := layout.Full(exact.Size.W+1, exact.Size.H)
	if sc, ok := s.scene("big", wider, nil); !ok || !sameOffice(sc, own("big", wider)) || sameOffice(sc, own("exact-a", wider)) {
		t.Errorf("big at %+v, a pixel wider: ok %v; want its own office", wider.Size, ok)
	}

	// An exact drawing Build refuses there passes on to the layout's own.
	s, err = load(map[string]string{
		"big":    withExact(layoutText(t, "big", ""), "@exact 168x86 sealed"),
		"sealed": sealedText(t, "sealed"),
	}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if sc, ok := s.scene("big", exact, nil); !ok || !sameOffice(sc, own("big", exact)) {
		t.Errorf("big at %+v, its exact drawing sealed: ok %v; want its own office", exact.Size, ok)
	}
}

func TestWhatIsWrongWithTheNewWordsNamesItsLine(t *testing.T) {
	plain := plainText(t)
	side := func(name string) string {
		return fmt.Sprintf("@panel %s\n@cols  1\n@layer regions\n1  .\n@layer furniture\n1  .\n", name)
	}
	after := func(text, line string, add ...string) string {
		return strings.Replace(text, line+"\n", line+"\n"+strings.Join(add, "\n")+"\n", 1)
	}
	colsLine := "@cols  " + plainCols
	untiled := strings.Replace(plain, colsLine, "@cols  "+strings.ReplaceAll(plainCols, "t", "="), 1)
	rowCut := "@panel side\n@cols  1\n@layer regions\n=  .\nt  .\nT  .  # the cut\n1  .\n@layer furniture\n=  .\nt  .\nT  .\n1  .\n"
	lastLegend := "  r  finish runner"

	for _, c := range []struct {
		name, src, line, want string
	}{
		// a panel's percent
		{"a percent of 0", plain + side("side") + "@frame columns main:1 side:0%\n", "@frame", "needs a percent from 1 to 99"},
		{"a percent of 100", plain + side("side") + "@frame columns main:1 side:100%\n", "@frame", "needs a percent from 1 to 99"},
		{"a percent with no number", plain + side("side") + "@frame columns main:1 side:%\n", "@frame", "needs a percent from 1 to 99"},
		{
			"percents summing to 100", plain + side("side") + side("side2") + "@frame columns main:1 side:60% side2:40%\n", "@frame",
			"@frame's percents sum to 100, which leaves the panels with a weight no room",
		},
		{"every panel a percent", plain + side("side") + "@frame columns main:50% side:20%\n", "@frame", "every panel a percent"},

		// a tile that ends part-way
		{
			"a cut that ends its tile run", strings.Replace(plain, colsLine, "@cols  "+plainCols[:55]+"T"+plainCols[56:], 1), "@cols",
			"mark 'T' at column 55 ends its tile",
		},
		{"a row cut that ends its tile run", plain + rowCut + "@frame columns main:1 side:1\n", "T  .  # the cut", "row mark 'T' ends its tile"},

		// a piece that needs room
		{"from with no size", after(plain, lastLegend, "  z  printer from"), "  z", "from takes <w>x<h>, each from 0 to 1024"},
		{"from with one number", after(plain, lastLegend, "  z  printer from 120"), "  z", "from takes <w>x<h>"},
		{"from with no height", after(plain, lastLegend, "  z  printer from 120x"), "  z", "from takes <w>x<h>"},
		{"from past 1024", after(plain, lastLegend, "  z  printer from 1025x10"), "  z", "from takes <w>x<h>"},
		{"from below 0", after(plain, lastLegend, "  z  printer from -1x10"), "  z", "from takes <w>x<h>"},
		{"from on a desk", after(plain, lastLegend, "  z  desk south from 100x50"), "  z", "a desk takes no from"},
		{"from twice", after(plain, lastLegend, "  z  printer from 10x10 from 20x20"), "  z", "each once"},

		// desks pod by pod
		{
			"@desks pods with no tile", after(untiled, "@lane lane", "@desks pods"), "@desks",
			"@desks pods numbers the desks tile copy by tile copy",
		},

		// a drawing for one pane
		{"@exact with no layout", after(plain, "@lane lane", "@exact 168x86"), "@exact", "@exact takes a floor box's <w>x<h> and a layout"},
		{"@exact with a size of one number", after(plain, "@lane lane", "@exact 168 big"), "@exact", "@exact's floor box is <w>x<h>"},
		{
			"@exact with a size of 0", after(plain, "@lane lane", "@exact 0x86 big"), "@exact",
			"@exact's floor box is <w>x<h>, each from 1 to 1024",
		},
		{"@exact past 1024", after(plain, "@lane lane", "@exact 168x1025 big"), "@exact", "@exact's floor box is <w>x<h>"},
		{"@exact naming no layout's name", after(plain, "@lane lane", "@exact 168x86 Big"), "@exact", "lowercase letters, digits and '-'"},
		{
			"two @exact lines for one size", after(plain, "@lane lane", "@exact 168x86 a", "@exact 168x86 b # again"), "@exact 168x86 b",
			"two @exact lines name 168x86",
		},
	} {
		_, err := Parse("plain", []byte(c.src), worldtest.Office().Pack)
		var le *LineError
		at := slices.IndexFunc(strings.Split(c.src, "\n"), func(l string) bool { return strings.HasPrefix(l, c.line) }) + 1
		switch {
		case err == nil:
			t.Errorf("%s: parsed", c.name)
		case !errors.As(err, &le):
			t.Errorf("%s: %v is no *LineError", c.name, err)
		case le.Line != at || !strings.Contains(err.Error(), c.want):
			t.Errorf("%s: %v (line %d), want %q on line %d", c.name, err, le.Line, c.want, at)
		}
	}

	exactAt := strings.Count(strings.Split(withExact(layoutText(t, "big", ""), "@exact"), "@exact")[0], "\n") + 1
	for _, c := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			"an @exact naming no layout",
			map[string]string{"big": withExact(layoutText(t, "big", ""), "@exact 168x86 nope")},
			[]string{"layout big", `@exact 168x86 names "nope", which is no layout`},
		},
		{"an @exact target with an @exact of its own", map[string]string{
			"big":  withExact(layoutText(t, "big", ""), "@exact 168x86 mid"),
			"mid":  withExact(layoutText(t, "mid", ""), "@exact 170x90 leaf"),
			"leaf": openFloorText(t, "leaf"),
		}, []string{"layout big", `@exact 168x86 names "mid", which is no leaf`}},
		{"an @exact target with a fallback", map[string]string{
			"big":  withExact(layoutText(t, "big", ""), "@exact 168x86 mid"),
			"mid":  layoutText(t, "mid", "leaf"),
			"leaf": openFloorText(t, "leaf"),
		}, []string{"layout big", `@exact 168x86 names "mid", which is no leaf`}},
	} {
		_, err := load(c.files, worldtest.Office().Pack)
		var le *LineError
		switch {
		case err == nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &le) || le.Line != exactAt:
			t.Errorf("%s: %v names no line %d", c.name, err, exactAt)
		}
		for _, w := range c.want {
			if err != nil && !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %v lacks %q", c.name, err, w)
			}
		}
	}
}

// An @exact drawing larger than its floor box, in the pack's room, is a fault
// of the file against the pack: the file is set aside, the rest load, and
// Check names its line.
func TestAnExactDrawingLargerThanItsFloorBoxSetsItsFileAside(t *testing.T) {
	exactAt := strings.Count(strings.Split(withExact(layoutText(t, "big", ""), "@exact"), "@exact")[0], "\n") + 1
	s, err := load(map[string]string{
		"big": withExact(layoutText(t, "big", ""), "@exact 99x86 tgt"),
		"tgt": layoutText(t, "tgt", ""),
	}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load = %v; want big set aside and the rest loaded", err)
	}
	err = s.check("big")
	if le, ok := errors.AsType[*LineError](err); !ok || le.Line != exactAt {
		t.Errorf("check(big) = %v; want it to name line %d", err, exactAt)
	}
	for _, w := range []string{"layout big", `@exact 99x86 names "tgt", whose smallest floor, 100x50, is larger than the floor box`} {
		if err == nil || !strings.Contains(err.Error(), w) {
			t.Errorf("check(big) = %v; want it to say %q", err, w)
		}
	}
	if err := s.check("tgt"); err != nil {
		t.Errorf("check(tgt) = %v; want nil", err)
	}
}

// additionsText is a file that uses every addition: a west panel of 25
// percent of the width; a main panel whose desk tile, cut on both axes, ends
// part-way; printers that need a floor 120 by 60, one in the tile; desks
// numbered pod by pod, one in no tile; and an @exact drawing for 168x82,
// exact-target. It is called additions, and lays out from a floor 80 by 33.
// Its furniture is placed by line, so that a mutation of a never-panic test
// has lines to land on that leave it a file.
func additionsText(t *testing.T) string {
	t.Helper()
	west := panelText("west", pad("1", 20), "1"+strings.Repeat("=", 9),
		drawing{fill{'v', 0, 0, 20, 4}, fill{'l', 0, 4, 20, 10}}, "@place c 3 0")
	main := panelText("main", "=="+strings.Repeat("t", 19)+"T"+strings.Repeat("t", 4)+"1"+strings.Repeat("=", 33),
		"=="+strings.Repeat("t", 8)+"T"+strings.Repeat("t", 7)+"1"+strings.Repeat("=", 14),
		drawing{fill{'w', 0, 0, 60, 27}, fill{'l', 0, 27, 60, 33}},
		"@place D 8 2", "@place q 12 12", "@place D 36 19", "@place b 50 20", "@place q 45 22")
	text := laidText("@frame columns west:25% main:1\n@desks pods\n@exact 168x82 exact-target\n", "lwvDbc.", west+main)
	text = withLegend(strings.Replace(text, "@layout test", "@layout additions", 1), "  q  printer from 120x60")
	for _, w := range []string{":25%", "T", " from ", "@desks pods", "@exact "} {
		if !strings.Contains(text, w) {
			t.Fatalf("premise: the additions' corpus uses no %q", w)
		}
	}
	return text
}

func TestTheAdditionsCorpusLaysOut(t *testing.T) {
	f, err := Parse("additions", []byte(additionsText(t)), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	if least := f.MinSize(); least != (layout.Size{W: 80, H: 33}) {
		t.Errorf("MinSize %+v, want 80x33", least)
	}
	for _, v := range randomViewports {
		fl, resolveErr := f.Resolve(v, nil)
		if resolveErr != nil {
			t.Errorf("%+v: %v", v.Size, resolveErr)
			continue
		}
		if _, buildErr := layout.Build(fl); buildErr != nil {
			t.Errorf("%+v: Build: %v", v.Size, buildErr)
		}
	}
	s, err := load(map[string]string{"additions": additionsText(t), "exact-target": openFloorText(t, "exact-target")}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, ok := s.scene("additions", layout.Full(168, 116), nil); !ok {
		t.Error("no office at 168x116, the exact pane")
	}
}

// exactNeverPanics loads src, the file called additions, with exact-target,
// the drawing its @exact line names, and lays it out by Scene at each of
// randomViewports and at the exact pane, failing t where any of it panics. It
// reports whether src loaded.
func exactNeverPanics(t *testing.T, what, src string) bool {
	t.Helper()
	step, v := "load", layout.Viewport{}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s, %s at %+v: panicked: %v\n%s", what, step, v, r, debug.Stack())
		}
	}()
	s, err := load(map[string]string{"additions": src, "exact-target": openFloorText(t, "exact-target")}, worldtest.Office().Pack)
	if err != nil {
		return false
	}
	step = "Scene"
	for _, v = range append(slices.Clone(randomViewports), layout.Full(168, 116)) {
		s.scene("additions", v, nil)
	}
	return true
}
