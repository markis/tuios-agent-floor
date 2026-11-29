package blueprint

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// plainFile is testdata/plain.layout, parsed.
func plainFile(t *testing.T) *File {
	t.Helper()
	f, err := Parse("plain", []byte(plainText(t)), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// layoutOf is text, a test's layout called "test", parsed.
func layoutOf(t *testing.T, text string) *File {
	t.Helper()
	f, err := Parse("test", []byte(text), worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("%v, in\n%s", err, text)
	}
	return f
}

// paneFor is the bare pane whose floor box is size, found by search: as wide as
// the box, and as tall as gives the box's height (a floor gains no row or one
// with each row of pane).
func paneFor(t *testing.T, size layout.Size) layout.Viewport {
	t.Helper()
	for h := size.H; h <= 4*size.H+64; h++ {
		v := layout.Full(size.W, h)
		if box, ok := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v); ok && box.W == size.W && box.H == size.H {
			return v
		}
	}
	t.Fatalf("no bare pane has a floor box of %dx%d", size.W, size.H)
	return layout.Viewport{}
}

// resolve is f at v, failing t where it doesn't resolve, and v's floor box.
func resolve(t *testing.T, f *File, v layout.Viewport) (*layout.Floor, layout.Bounds) {
	t.Helper()
	fl, err := f.Resolve(v, nil)
	if err != nil {
		t.Fatalf("%dx%d: %v", v.Size.W, v.Size.H, err)
	}
	box, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v)
	return fl, box
}

// fill is c over columns x0 to x1-1 and rows y0 to y1-1 of a sketch's layer.
type fill struct {
	c              rune
	x0, y0, x1, y1 int
}

// at is c in one cell.
func at(c rune, x, y int) fill { return fill{c, x, y, x + 1, y + 1} }

// drawing is one layer of a sketch: each cell the character of the last fill
// that covers it, '.' where none does.
type drawing []fill

func (d drawing) cell(col, row int) rune {
	c := '.'
	for _, f := range d {
		if col >= f.x0 && col < f.x1 && row >= f.y0 && row < f.y1 {
			c = f.c
		}
	}
	return c
}

// sketch is one panel of a test's layout, drawn in code: its marks, then its
// regions layers and its furniture layers, in order.
type sketch struct {
	name               string
	cols, rows         string
	regions, furniture []drawing
}

// text is the panel's text, each character it draws marked in drawn.
func (s *sketch) text(drawn map[rune]bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@panel %s\n@cols  %s\n", s.name, s.cols)
	for _, d := range s.regions {
		s.layer(&b, layerRegions, d, drawn)
	}
	for _, d := range s.furniture {
		s.layer(&b, layerFurniture, d, drawn)
	}
	return b.String()
}

func (s *sketch) layer(b *strings.Builder, kind string, d drawing, drawn map[rune]bool) {
	fmt.Fprintf(b, "@layer %s\n", kind)
	for r, m := range []rune(s.rows) {
		b.WriteRune(m)
		b.WriteString("  ")
		for col := range len(s.cols) {
			c := d.cell(col, r)
			drawn[c] = true
			b.WriteRune(c)
		}
		b.WriteByte('\n')
	}
}

// testLegend is the legend test layouts take their lines from, each the lines
// of the characters it draws. Its regions are written lane, work, nook and its
// finishes runner, area_rug, an order the tests' drawings don't follow.
const testLegend = `@legend
  .  floor
  x  blocked
  D  desk south
  d  desk north
  c  water_cooler
  b  trash_bin
  p  plant optional 1
  V  vending_machine
  C  lounge_couch north
  B  bookshelf wall
  l  region lane
  w  region work wander 2
  v  region nook gather
  r  finish runner
  u  finish area_rug
  S  lounge_couch north sort-south
  n  notice_board band
  s  finish area_rug sorted
  L  finish area_rug sorted 2
`

// sketched is a test layout's text: the legend's lines for the characters the
// panels draw, the lane, head (a @frame or @walls, or nothing), then the
// panels.
func sketched(head string, panels ...sketch) string {
	drawn := map[rune]bool{}
	var grids strings.Builder
	for i := range panels {
		grids.WriteString(panels[i].text(drawn))
	}
	var b strings.Builder
	b.WriteString("@layout test\n")
	for _, line := range strings.SplitAfter(testLegend, "\n") {
		if c, _ := utf8.DecodeRuneInString(strings.TrimLeft(line, " ")); line != "" && (c == '@' || drawn[c]) {
			b.WriteString(line)
		}
	}
	b.WriteString("@lane lane\n" + head + grids.String())
	return b.String()
}

// pad is marks with fixed marks after them, n in all.
func pad(marks string, n int) string { return marks + strings.Repeat("=", n-len(marks)) }

// wantPieces fails t unless fl's pieces are those given, in order, each
// written entry(x,y), the point from the floor box's corner.
func wantPieces(t *testing.T, fl *layout.Floor, box layout.Bounds, want ...string) {
	t.Helper()
	got := make([]string, 0, len(fl.Pieces))
	for _, p := range fl.Pieces {
		got = append(got, fmt.Sprintf("%s(%d,%d)", p.Piece.Name, p.At.X-box.X, p.At.Y-box.Y))
	}
	if !slices.Equal(got, want) {
		t.Errorf("pieces %v, want %v", got, want)
	}
}

// wantDesks fails t unless fl's desks stand at the points given, from the
// floor box's corner, in order.
func wantDesks(t *testing.T, fl *layout.Floor, box layout.Bounds, want ...layout.Point) {
	t.Helper()
	got := make([]layout.Point, len(fl.Desks))
	for i, d := range fl.Desks {
		got[i] = layout.Point{X: d.At.X - box.X, Y: d.At.Y - box.Y}
	}
	if !slices.Equal(got, want) {
		t.Errorf("desks at %v, want %v", got, want)
	}
}

// wantRegions fails t unless fl's regions are those given, in order, each
// written name{x y w h}, the box from the floor box's corner.
func wantRegions(t *testing.T, fl *layout.Floor, box layout.Bounds, want ...string) {
	t.Helper()
	got := make([]string, 0, len(fl.Regions))
	for _, r := range fl.Regions {
		b := r.Bounds
		got = append(got, fmt.Sprintf("%s{%d %d %d %d}", r.Name, b.X-box.X, b.Y-box.Y, b.W, b.H))
	}
	if !slices.Equal(got, want) {
		t.Errorf("regions %v, want %v", got, want)
	}
}

// moved is boxes moved from the floor box's corner to the floor's.
func moved(box layout.Bounds, boxes ...layout.Bounds) []layout.Bounds {
	out := make([]layout.Bounds, len(boxes))
	for i, b := range boxes {
		out[i] = layout.Bounds{X: box.X + b.X, Y: box.Y + b.Y, W: b.W, H: b.H}
	}
	return out
}

// drawnFurniture is the desks and pieces f's one panel draws, each at its
// drawn cell from box's corner, in the order its rows and columns are drawn.
func drawnFurniture(f *File, box layout.Bounds) ([]layout.HomeDesk, []layout.Placed) {
	var desks []layout.HomeDesk
	var pieces []layout.Placed
	for _, g := range f.Panels[0].Layers {
		for r, row := range g.Cells {
			for c, ch := range row {
				m := f.Legend[ch]
				cell := layout.Point{X: box.X + c, Y: box.Y + r}
				switch {
				case !g.Furniture || m.Kind != Piece:
				case m.Desk:
					desks = append(desks, layout.HomeDesk{At: cell, Facing: m.Facing})
				default:
					pieces = append(pieces, layout.Placed{Piece: m.Entry, At: cell, Facing: m.Facing, Optional: m.Optional, OnWall: m.OnWall})
				}
			}
		}
	}
	return desks, pieces
}

func TestAFileAtItsDrawnSizeIsAsDrawn(t *testing.T) {
	f := plainFile(t)
	if got := f.MinSize(); got != (layout.Size{W: 100, H: 50}) {
		t.Fatalf("plain's MinSize is %+v, want its drawing's 100x50", got)
	}
	v := paneFor(t, f.MinSize())
	if v != layout.Full(100, 71) {
		t.Errorf("the pane whose floor box is plain's drawing is %+v, want Full(100, 71)", v)
	}
	fl, box := resolve(t, f, v)

	// Every desk and piece where it is drawn, desks in row-major order, pieces
	// top to bottom and left to right.
	desks, pieces := drawnFurniture(f, box)
	if len(desks) != 4 || len(pieces) != 6 {
		t.Fatalf("plain draws %d desks and %d pieces, want 4 and 6", len(desks), len(pieces))
	}
	if !reflect.DeepEqual(fl.Desks, desks) {
		t.Errorf("desks %+v, want %+v", fl.Desks, desks)
	}
	if !reflect.DeepEqual(fl.Pieces, pieces) {
		t.Errorf("pieces %+v, want %+v", fl.Pieces, pieces)
	}

	// Every region its drawn box, in the legend's order, its gathering and its
	// share as the legend gives them.
	want := []layout.Region{
		{Name: "lounge", Bounds: layout.Bounds{X: box.X, Y: box.Y, W: 30, H: 39}, Gather: true, Wander: 3},
		{Name: "work", Bounds: layout.Bounds{X: box.X + 30, Y: box.Y, W: 70, H: 39}, Wander: 2},
		{Name: "lane", Bounds: layout.Bounds{X: box.X, Y: box.Y + 39, W: 100, H: 11}},
	}
	if !reflect.DeepEqual(fl.Regions, want) {
		t.Errorf("regions %+v, want %+v", fl.Regions, want)
	}
	runner := layout.Finish{Piece: worldtest.Office().Pack.Catalog()["runner"], Bounds: moved(box, layout.Bounds{X: 2, Y: 42, W: 96, H: 5})[0]}
	if want := []layout.Finish{runner}; !reflect.DeepEqual(fl.Finishes, want) {
		t.Errorf("finishes %+v, want %+v", fl.Finishes, want)
	}
	if want := moved(box, layout.Bounds{X: 0, Y: 34, W: 4, H: 5}); !reflect.DeepEqual(fl.Blocked, want) {
		t.Errorf("blocked %+v, want %+v", fl.Blocked, want)
	}
	if want := []layout.WallEdge{{Region: "lounge", Side: art.East, Doors: []int{50}}}; !reflect.DeepEqual(fl.Walls, want) {
		t.Errorf("walls %+v, want %+v", fl.Walls, want)
	}
	if fl.Viewport != v || fl.Lane != "lane" || fl.MaxDesks != nil {
		t.Errorf("viewport %+v, lane %q, cap %v; want %+v, lane, none", fl.Viewport, fl.Lane, fl.MaxDesks, v)
	}
}

func TestStretchSharesTheExtraByWeight(t *testing.T) {
	// cols "=12=" with 7 extra: floor(7*1/3) = 2 and floor(7*2/3) = 4, and the one pixel left
	// over goes to the first stretch mark. So the '1' column is 1+3 = 4 wide, the '2' column
	// 1+4 = 5 wide, and each fixed column 1. Fixed columns pad the drawing to 40, so its
	// floor, 47 wide, has room for the door.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=12", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'w', 1, 0, 4, 6}, fill{'v', 2, 6, 3, 10}, fill{'l', 0, 24, 40, 30}}},
		furniture: []drawing{{at('c', 2, 12), at('b', 3, 12), at('D', 20, 14)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 47, H: 30}))
	// A piece anchored in the '2' column stays at that column's first copy; the
	// fixed column after it starts 1 + 4 + 5 in.
	wantPieces(t, fl, box, "water_cooler(5,12)", "trash_bin(10,12)")
	wantDesks(t, fl, box, layout.Point{X: 27, Y: 14})
	// A region across the '2' column grows by its share: work spans the '1', the
	// '2' and a fixed column, nook the '2' alone. Regions come in the legend's
	// order, not the order they are drawn in.
	wantRegions(t, fl, box,
		"lane{0 24 47 6}",
		"work{1 0 10 6}",
		"nook{5 6 5 4}")
	if fl.Regions[1].Wander != 2 || !fl.Regions[2].Gather {
		t.Errorf("work's share %d, nook gathers %v; want 2 and true, as the legend gives", fl.Regions[1].Wander, fl.Regions[2].Gather)
	}
}

func TestTilesTakeWholeCopiesFirst(t *testing.T) {
	// cols "=tt1=" with 5 extra: the tile takes 2 more copies (4 px), the stretch mark 1.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=tt1", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 40, 30}}},
		furniture: []drawing{{at('D', 10, 8), at('D', 1, 14), at('D', 20, 14), at('b', 4, 24)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 45, H: 30}))
	// A desk anchored in the tile appears 3 times, 2 px apart; desks are
	// numbered top to bottom, then left to right.
	wantDesks(t, fl, box,
		layout.Point{X: 15, Y: 8},
		layout.Point{X: 1, Y: 14}, layout.Point{X: 3, Y: 14}, layout.Point{X: 5, Y: 14},
		layout.Point{X: 25, Y: 14})
	// The column after the stretch mark starts 1 + 3*2 + 2 in.
	wantPieces(t, fl, box, "trash_bin(9,24)")

	// Two tiles "=tt=ttt1": with 6 extra they take turns: first +1 copy (2), second +1 (3), then
	// the first's next copy (2) doesn't fit the 1 left: stretch gets 1.
	f = layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=tt=ttt1", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 40, 30}}},
		furniture: []drawing{{at('D', 1, 14), at('D', 4, 14), at('b', 8, 24)}},
	}))
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 46, H: 30}))
	wantDesks(t, fl, box,
		layout.Point{X: 1, Y: 14}, layout.Point{X: 3, Y: 14}, layout.Point{X: 6, Y: 14}, layout.Point{X: 9, Y: 14})
	wantPieces(t, fl, box, "trash_bin(14,24)")

	// A tile whose next copy doesn't fit is passed over, and the round goes on:
	// "=ttttt=tt1" with 9 extra: the first +1 (5), the second +1 (2), the first
	// doesn't fit the 2 left, the second takes it. The stretch gets nothing.
	f = layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=ttttt=tt1", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 40, 30}}},
		furniture: []drawing{{at('D', 7, 14), at('b', 9, 24)}},
	}))
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 49, H: 30}))
	wantDesks(t, fl, box, layout.Point{X: 12, Y: 14}, layout.Point{X: 14, Y: 14}, layout.Point{X: 16, Y: 14})
	wantPieces(t, fl, box, "trash_bin(18,24)")
}

func TestTilesTakeTurnsAtTheirCopies(t *testing.T) {
	for _, c := range []struct {
		tiles []int
		extra int
		want  []int
	}{
		{nil, 7, nil},
		{[]int{2}, 5, []int{3}},
		{[]int{4}, 3, []int{1}},
		{[]int{1}, 1000, []int{1001}},
		{[]int{2, 3}, 6, []int{2, 2}},
		{[]int{5, 2}, 9, []int{2, 3}},
		// Round one: the first +1 (2 left), the second doesn't fit and is passed
		// over, the third +1 (1 left). Round two: only the third fits, +1.
		{[]int{2, 3, 1}, 4, []int{2, 1, 3}},
	} {
		if got := takeCopies(c.tiles, c.extra); !slices.Equal(got, c.want) {
			t.Errorf("tiles %v sharing %d take %v copies, want %v", c.tiles, c.extra, got, c.want)
		}
	}
}

func TestRowsStretchAsColumnsDo(t *testing.T) {
	// rows "=12=" with 7 extra: the '1' row is 4 tall, the '2' row 5.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("=12", 30),
		regions:   []drawing{{fill{'w', 0, 1, 6, 4}, fill{'v', 6, 2, 10, 3}, fill{'l', 0, 24, 60, 30}}},
		furniture: []drawing{{at('c', 12, 2), at('b', 12, 3), at('D', 20, 12)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 37}))
	wantPieces(t, fl, box, "water_cooler(12,5)", "trash_bin(12,10)")
	wantDesks(t, fl, box, layout.Point{X: 20, Y: 19})
	wantRegions(t, fl, box,
		"lane{0 31 60 6}",
		"work{0 1 6 10}",
		"nook{6 5 4 5}")

	// rows "=tt1=" with 5 extra: a desk in the tile appears 3 times, 2 rows apart,
	// numbered top to bottom, then left to right.
	f = layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("=tt1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 60, 30}}},
		furniture: []drawing{{at('D', 2, 1), at('D', 20, 1), at('D', 2, 12), at('b', 10, 4)}},
	}))
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 60, H: 35}))
	wantDesks(t, fl, box,
		layout.Point{X: 2, Y: 1}, layout.Point{X: 20, Y: 1},
		layout.Point{X: 2, Y: 3}, layout.Point{X: 20, Y: 3},
		layout.Point{X: 2, Y: 5}, layout.Point{X: 20, Y: 5},
		layout.Point{X: 2, Y: 17})
	wantPieces(t, fl, box, "trash_bin(10,9)")

	// rows "=tt=ttt1" with 6 extra: each tile one more copy, the stretch 1.
	f = layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("=tt=ttt1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 60, 30}}},
		furniture: []drawing{{at('D', 2, 1), at('D', 20, 4), at('b', 10, 8)}},
	}))
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 60, H: 36}))
	wantDesks(t, fl, box,
		layout.Point{X: 2, Y: 1}, layout.Point{X: 2, Y: 3}, layout.Point{X: 20, Y: 6}, layout.Point{X: 20, Y: 9})
	wantPieces(t, fl, box, "trash_bin(10,14)")
}

func TestATileOnBothAxesIsCopiedBothWays(t *testing.T) {
	// A 16-column tile and a 10-row tile, each with room for 2 more copies: a
	// desk where they cross is copied 3 times 3. A piece in the column tile and a
	// fixed row is copied along the row; one in the row tile and a fixed column
	// down the column. Two pieces in one tile row come out by where their copies
	// land, left to right, not by where they are drawn.
	cols := pad("="+strings.Repeat("t", 16)+"1", 60)
	rows := pad("="+strings.Repeat("t", 10)+"1", 40)
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: cols, rows: rows,
		regions:   []drawing{{fill{'l', 0, 35, 60, 40}}},
		furniture: []drawing{{at('D', 1, 1), at('b', 40, 2), at('b', 2, 30), at('c', 6, 30)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 92, H: 60}))
	want := make([]layout.Point, 0, 9)
	for _, y := range []int{1, 11, 21} {
		for _, x := range []int{1, 17, 33} {
			want = append(want, layout.Point{X: x, Y: y})
		}
	}
	wantDesks(t, fl, box, want...)
	wantPieces(t, fl, box,
		"trash_bin(72,2)", "trash_bin(72,12)", "trash_bin(72,22)",
		"trash_bin(2,50)", "water_cooler(6,50)", "trash_bin(18,50)", "water_cooler(22,50)", "trash_bin(34,50)", "water_cooler(38,50)")
}

func TestPiecesComeLayerByLayerThenTopToBottom(t *testing.T) {
	// The second furniture layer's pieces come after the first's, wherever they
	// stand; within a layer, top to bottom, then left to right.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 30),
		regions: []drawing{{fill{'l', 0, 24, 60, 30}}},
		furniture: []drawing{
			{at('b', 30, 20), at('c', 10, 20), at('D', 2, 10)},
			{at('c', 5, 2), at('b', 40, 2)},
		},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 30}))
	wantPieces(t, fl, box, "water_cooler(10,20)", "trash_bin(30,20)", "water_cooler(5,2)", "trash_bin(40,2)")
}

func TestPanelsShareTheFloor(t *testing.T) {
	// @frame columns west:1 main:3, panels 10 and 20 wide, floor 50 wide: west 10+5, main 20+15.
	// Each panel's stretch column is its last, so main starts where west ends.
	west := sketch{
		name: "west", cols: pad("", 9) + "1", rows: pad("1", 30),
		regions:   []drawing{{fill{'w', 5, 0, 10, 25}, fill{'l', 0, 25, 10, 30}}},
		furniture: []drawing{{at('D', 0, 10)}},
	}
	main := sketch{
		name: "main", cols: pad("", 19) + "1", rows: pad("1", 30),
		regions:   []drawing{{fill{'w', 0, 0, 5, 25}, fill{'l', 0, 25, 20, 30}}},
		furniture: []drawing{{at('c', 0, 15), at('b', 18, 15)}},
	}
	frame := "@frame columns west:1 main:3\n"
	f := layoutOf(t, sketched(frame, west, main))
	if got := f.MinSize(); got != (layout.Size{W: 30, H: 30}) {
		t.Errorf("MinSize %+v, want 30x30: the panels' widths summed, the tallest's height", got)
	}
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 50, H: 30}))
	wantPieces(t, fl, box, "water_cooler(15,15)", "trash_bin(33,15)")
	wantDesks(t, fl, box, layout.Point{X: 0, Y: 10})
	// A region drawn across both panels comes out one rectangle: west's columns
	// 5 to 9 are 5..14 once its last column takes its 5, main's 0 to 4 are 15..19.
	wantRegions(t, fl, box,
		"lane{0 25 50 5}",
		"work{5 0 15 25}")

	// A region in west rows 0-4 and main rows 0-6 is not a rectangle: an error naming it.
	west.regions = append(west.regions, drawing{fill{'v', 0, 0, 10, 5}})
	main.regions = append(main.regions, drawing{fill{'v', 0, 0, 20, 7}})
	f = layoutOf(t, sketched(frame, west, main))
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 50, H: 30}), nil); err == nil || !strings.Contains(err.Error(), `"nook"`) {
		t.Errorf("a region of two boxes across panels: %v, want an error naming nook", err)
	}

	// @frame rows stacks them, each the floor's full width: 41 rows share 6
	// extra, 3 each.
	top := sketch{
		name: "top", cols: pad("1", 30), rows: pad("1", 15),
		regions: []drawing{{fill{'w', 0, 0, 30, 15}}}, furniture: []drawing{{at('b', 1, 2)}},
	}
	bottom := sketch{
		name: "bottom", cols: pad("", 39) + "1", rows: pad("1", 20),
		regions:   []drawing{{fill{'l', 0, 15, 40, 20}}},
		furniture: []drawing{{at('D', 2, 2), at('b', 38, 2)}},
	}
	f = layoutOf(t, sketched("@frame rows top:1 bottom:1\n", top, bottom))
	if got := f.MinSize(); got != (layout.Size{W: 40, H: 35}) {
		t.Errorf("MinSize %+v, want 40x35: the widest panel's width, the heights summed", got)
	}
	fl, box = resolve(t, f, paneFor(t, layout.Size{W: 60, H: 41}))
	wantRegions(t, fl, box,
		"lane{0 36 60 5}",
		"work{0 0 60 18}")
	// Each panel's row 0 is its stretch row, 3 taller: top's row 2 lands at 4 + 1,
	// bottom's at 18 + 4 + 1.
	wantPieces(t, fl, box, "trash_bin(31,5)", "trash_bin(38,23)")
	wantDesks(t, fl, box, layout.Point{X: 2, Y: 23})

	// Across a stacked frame each panel stretches its own way: a region over the
	// stretch column of one and only fixed columns of the other is no rectangle.
	top.regions = append(top.regions, drawing{fill{'v', 0, 0, 5, 15}})
	bottom.regions = append(bottom.regions, drawing{fill{'v', 0, 0, 5, 5}})
	f = layoutOf(t, sketched("@frame rows top:1 bottom:1\n", top, bottom))
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 60, H: 41}), nil); err == nil || !strings.Contains(err.Error(), `"nook"`) {
		t.Errorf("a region stretched one way in one panel and not in the other: %v, want an error naming nook", err)
	}
}

func TestARegionATileCutsIsAnError(t *testing.T) {
	// work covers the tile's first column but not its second: at the drawn size
	// it is a rectangle, and once the tile is copied it has holes.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=tt1", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'w', 0, 0, 2, 10}, fill{'l', 0, 24, 40, 30}}},
		furniture: []drawing{{at('D', 10, 12)}},
	}))
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 40, H: 30}), nil); err != nil {
		t.Errorf("at its drawn size: %v", err)
	}
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 44, H: 30}), nil); err == nil || !strings.Contains(err.Error(), `"work"`) {
		t.Errorf("a region a tile's copies leave holes in: %v, want an error naming work", err)
	}
}

func TestAFinishIsTheBoxOfItsCells(t *testing.T) {
	// A finish grows with its columns and rows, one Finish a character, in the
	// legend's order.
	s := sketch{
		name: "main", cols: pad("==1", 60), rows: pad("==1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 60, 30}}, {fill{'u', 1, 1, 6, 6}, fill{'r', 0, 25, 60, 28}}},
		furniture: []drawing{{at('D', 20, 10)}},
	}
	f := layoutOf(t, sketched("", s))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 64, H: 33}))
	cat := worldtest.Office().Pack.Catalog()
	want := []layout.Finish{
		{Piece: cat["runner"], Bounds: moved(box, layout.Bounds{X: 0, Y: 28, W: 64, H: 3})[0]},
		{Piece: cat["area_rug"], Bounds: moved(box, layout.Bounds{X: 1, Y: 1, W: 9, H: 8})[0]},
	}
	if !reflect.DeepEqual(fl.Finishes, want) {
		t.Errorf("finishes %+v, want %+v", fl.Finishes, want)
	}

	// A rug over half of a tile is a rectangle as drawn, which is all Parse can
	// see, and has holes once the tile is copied: an error naming its entry.
	f = layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=tt1", 40), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 40, 30}}, {fill{'u', 0, 0, 2, 10}}},
		furniture: []drawing{{at('D', 10, 12)}},
	}))
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 44, H: 30}), nil); err == nil || !strings.Contains(err.Error(), "area_rug") {
		t.Errorf("a rug a tile's copies leave holes in: %v, want an error naming area_rug", err)
	}
}

func TestBlockedCellsAreFewBoxes(t *testing.T) {
	// cols "==1==ttt" and rows "==1" with 10 extra each: the tile takes 3 more
	// copies, the stretch column 1; the stretch row all 10. A block across the
	// stretch column and row is one box; an L is two; the tile's middle column
	// is one box a copy; the whole tile, copies side by side, one box.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("==1==ttt", 60), rows: pad("==1", 40),
		regions: []drawing{
			{fill{'l', 0, 35, 60, 40}},
			{
				fill{'x', 0, 0, 5, 5},
				fill{'x', 30, 10, 40, 12},
				fill{'x', 30, 12, 34, 16},
				fill{'x', 6, 20, 7, 22},
				fill{'x', 5, 25, 8, 27},
			},
		},
		furniture: []drawing{{at('D', 20, 28)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 70, H: 50}))
	want := moved(box,
		layout.Bounds{X: 0, Y: 0, W: 6, H: 15},
		layout.Bounds{X: 40, Y: 20, W: 10, H: 2},
		layout.Bounds{X: 40, Y: 22, W: 4, H: 4},
		layout.Bounds{X: 7, Y: 30, W: 1, H: 2}, layout.Bounds{X: 10, Y: 30, W: 1, H: 2},
		layout.Bounds{X: 13, Y: 30, W: 1, H: 2}, layout.Bounds{X: 16, Y: 30, W: 1, H: 2},
		layout.Bounds{X: 6, Y: 35, W: 12, H: 2},
	)
	if !reflect.DeepEqual(fl.Blocked, want) {
		t.Errorf("blocked %+v, want %+v", fl.Blocked, want)
	}

	// plain's blocked patch, at the largest pane, is still one box, grown by its
	// stretch row's share.
	plain := plainFile(t)
	fl, box = resolve(t, plain, layout.Full(320, 220))
	if len(fl.Blocked) != 1 || fl.Blocked[0].X != box.X || fl.Blocked[0].W != 4 || fl.Blocked[0].H <= 5 {
		t.Errorf("plain at 320x220 blocks %+v, want one box 4 wide and taller than 5", fl.Blocked)
	}
}

func TestAFloorCarriesTheFilesWallsAndTheCap(t *testing.T) {
	// Walls in the file's order, a door a one-element slice, none an empty one;
	// the lane the file's; the cap the argument.
	s := sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 30),
		regions:   []drawing{{fill{'w', 0, 10, 20, 20}, fill{'v', 30, 10, 50, 20}, fill{'l', 0, 24, 60, 30}}},
		furniture: []drawing{{at('D', 2, 11)}},
	}
	f := layoutOf(t, sketched("@wall work south\n@wall nook east door 30\n", s))
	two := 2
	fl, err := f.Resolve(paneFor(t, layout.Size{W: 60, H: 30}), &two)
	if err != nil {
		t.Fatal(err)
	}
	want := []layout.WallEdge{{Region: "work", Side: art.South}, {Region: "nook", Side: art.East, Doors: []int{30}}}
	if !reflect.DeepEqual(fl.Walls, want) {
		t.Errorf("walls %+v, want %+v", fl.Walls, want)
	}
	if fl.MaxDesks != &two || fl.Lane != "lane" {
		t.Errorf("cap %v, lane %q; want the argument and lane", fl.MaxDesks, fl.Lane)
	}
}

func TestAPaneTooSmallIsAnError(t *testing.T) {
	f := plainFile(t)
	for _, c := range []struct {
		v           layout.Viewport
		floor, want string
	}{
		{paneFor(t, layout.Size{W: 99, H: 50}), "99x50", "100x50"},
		{paneFor(t, layout.Size{W: 100, H: 49}), "100x49", "100x50"},
	} {
		fl, err := f.Resolve(c.v, nil)
		if fl != nil || !errors.Is(err, errTooSmall) || !strings.Contains(err.Error(), c.floor) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: a floor %v, error %v; want only an error, holding %s and %s", c.v, fl != nil, err, c.floor, c.want)
		}
	}
	if _, err := f.Resolve(layout.Full(20, 20), nil); err == nil {
		t.Error("a pane that seats no office resolved")
	}
}

// plainPanes is the panes the sweep resolves plain at: from the least pane
// its drawing fits, widths by 7 and heights by 11 up to 320x220, each row of
// widths in order; then the three reference sizes, a framed pane and an odd one.
func plainPanes(least layout.Viewport) [][]layout.Viewport {
	var rows [][]layout.Viewport
	for h := least.Size.H; h <= 220; h += 11 {
		var row []layout.Viewport
		for w := least.Size.W; w <= 320; w += 7 {
			row = append(row, layout.Full(w, h))
		}
		rows = append(rows, row)
	}
	framed := layout.Viewport{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}}
	for _, v := range []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), framed, layout.Full(163, 97)} {
		rows = append(rows, []layout.Viewport{v})
	}
	return rows
}

func TestResolveGivesWhatBuildTakes(t *testing.T) {
	f := plainFile(t)
	built := 0
	for _, row := range plainPanes(paneFor(t, f.MinSize())) {
		desks := 0
		for _, v := range row {
			fl, err := f.Resolve(v, nil)
			if err != nil {
				t.Errorf("%+v: %v", v, err)
				continue
			}
			s, err := layout.Build(fl)
			if err != nil {
				t.Errorf("%+v: Build: %v", v, err)
				continue
			}
			built++
			if len(s.HomeDesks) < desks {
				t.Errorf("%+v seats %d desks, fewer than the %d of the narrower pane", v, len(s.HomeDesks), desks)
			}
			desks = len(s.HomeDesks)
		}
	}
	if built != 453 {
		t.Errorf("%d panes built, want all 453", built)
	}
}

// brokenFiles is plain edited into Files Parse would refuse, each named.
var brokenFiles = map[string]func(f *File){
	"nil grids":             func(f *File) { f.Panels[0].Layers[0].Cells = nil },
	"a nil row":             func(f *File) { f.Panels[0].Layers[2].Cells[7] = nil },
	"a ragged row":          func(f *File) { f.Panels[0].Layers[1].Cells[3] = f.Panels[0].Layers[1].Cells[3][:10] },
	"a panel with no marks": func(f *File) { f.Panels[0].Cols = nil },
	"a panel with no rows":  func(f *File) { f.Panels[0].Rows = nil },
	"zero weights": func(f *File) {
		for _, m := range []*[]Mark{&f.Panels[0].Cols, &f.Panels[0].Rows} {
			for i := range *m {
				if (*m)[i].Kind == Stretch {
					(*m)[i].Weight = 0
				}
			}
		}
	},
	"a negative weight":       func(f *File) { f.Panels[0].Cols[27].Weight = -4 },
	"a mark of no kind":       func(f *File) { f.Panels[0].Rows[3].Kind = 7 },
	"no stretch mark":         func(f *File) { f.Panels[0].Cols = marks(strings.Repeat("=", 100)) },
	"no panels":               func(f *File) { f.Panels = nil },
	"a frame of no panels":    func(f *File) { f.Frame = Frame{} },
	"a frame naming no panel": func(f *File) { f.Frame.Panels = []string{"elsewhere"} },
	"a frame without weights": func(f *File) { f.Frame.Weights = nil },
	"a frame weight of 0":     func(f *File) { f.Frame.Weights = []int{0} },
	"a frame weight of 10":    func(f *File) { f.Frame.Weights = []int{10} },
	"a stretch weight of 10":  func(f *File) { f.Panels[0].Cols[27].Weight = 10 },
	"a panel framed twice": func(f *File) {
		f.Panels = append(f.Panels, f.Panels[0])
		f.Frame = Frame{Panels: []string{"main", "main"}, Weights: []int{1, 1}}
	},
	"a cell not in the legend":    func(f *File) { f.Panels[0].Layers[2].Cells[5][5] = '?' },
	"no legend":                   func(f *File) { f.Legend, f.Order = nil, nil },
	"a meaning of no kind":        func(f *File) { f.Legend['.'] = Meaning{Kind: 9} },
	"a piece with no entry":       func(f *File) { f.Legend['p'] = Meaning{Kind: Piece, Facing: art.South} },
	"a finish with no entry":      func(f *File) { f.Legend['r'] = Meaning{Kind: Finish} },
	"a piece in a regions layer":  func(f *File) { f.Panels[0].Layers[0].Cells[5][5] = 'p' },
	"a region in a furniture one": func(f *File) { f.Panels[0].Layers[2].Cells[5][5] = 'a' },
}

// wrappingWeights is four panels, 79 columns in all, each with a one-pixel
// tile over a blocked column, framed by weights whose sum wraps round to 1.
// Unchecked, on a floor whose extra is 1 more than a multiple of 4 (100 and
// 320 wide both are), a panel takes a share of 2^62 and its tile as many
// copies.
func wrappingWeights(t *testing.T) *File {
	t.Helper()
	panel := func(name string, w int) sketch {
		return sketch{
			name: name, cols: pad("=t1", w), rows: pad("1", 30),
			regions:   []drawing{{fill{'x', 1, 0, 2, 3}, fill{'l', 0, 24, w, 30}}},
			furniture: []drawing{{at('D', 3, 10)}},
		}
	}
	f := layoutOf(t, sketched("@frame columns a:1 b:1 c:1 d:1\n", panel("a", 19), panel("b", 20), panel("c", 20), panel("d", 20)))
	f.Frame.Weights = []int{1 << 62, 1 << 62, 1 << 62, 1<<62 + 1}
	return f
}

// resolveWithin is f.Resolve(v, nil), given limit to finish. It runs on a
// goroutine of its own, so a hang fails t rather than the test binary, and a
// panic fails t with its stack.
func resolveWithin(t *testing.T, f *File, v layout.Viewport, limit time.Duration) (*layout.Floor, error) {
	t.Helper()
	type result struct {
		fl     *layout.Floor
		err    error
		panics string
	}
	done := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- result{panics: fmt.Sprintf("%v\n%s", r, debug.Stack())}
			}
		}()
		fl, err := f.Resolve(v, nil)
		done <- result{fl: fl, err: err}
	}()
	var r result
	select {
	case r = <-done:
	case <-time.After(limit):
		t.Fatalf("%+v: Resolve still runs after %v", v, limit)
	}
	if r.panics != "" {
		t.Fatalf("%+v: Resolve panicked: %s", v, r.panics)
	}
	return r.fl, r.err
}

func TestAFileParseWouldRefuseIsAnError(t *testing.T) {
	var none *File
	if fl, err := none.Resolve(layout.Full(226, 148), nil); fl != nil || err == nil {
		t.Errorf("a nil File: a floor %v, error %v; want only an error", fl != nil, err)
	}
	files := map[string]func(t *testing.T) *File{"frame weights whose sum wraps round": wrappingWeights}
	for name, edit := range brokenFiles {
		files[name] = func(t *testing.T) *File {
			t.Helper()
			f := plainFile(t)
			edit(f)
			return f
		}
	}
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			f := file(t)
			for _, v := range []layout.Viewport{layout.Full(100, 71), layout.Full(320, 220)} {
				if fl, err := resolveWithin(t, f, v, 2*time.Second); fl != nil || err == nil {
					t.Errorf("%+v: resolved to a floor", v)
				}
			}
		})
	}
}

func TestAPaneTooLargeIsAnError(t *testing.T) {
	// A terminal is at most 1000 by 400 cells, a pane 1000 by 800 pixels: a
	// floor box over 1024 on a side is refused.
	f := plainFile(t)
	if _, err := f.Resolve(layout.Full(1024, 800), nil); err != nil {
		t.Errorf("at 1024x800: %v", err)
	}
	for _, v := range []layout.Viewport{layout.Full(1025, 800), layout.Full(800, 1500)} {
		if fl, err := f.Resolve(v, nil); fl != nil || !errors.Is(err, errTooLarge) {
			t.Errorf("%+v, a floor box over 1024 on a side: a floor %v, error %v; want it refused", v, fl != nil, err)
		}
	}
}

func TestTilesCopyingTooManyBlockedBoxesIsAnError(t *testing.T) {
	// A two-pixel tile on each axis with a blocked cell where they cross: at
	// 1000x800 it would be 471 times 261 boxes, one a copy, and Resolve refuses.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=tt1", 60), rows: pad("=tt1", 40),
		regions:   []drawing{{fill{'l', 0, 35, 60, 40}}, {at('x', 1, 1)}},
		furniture: []drawing{{at('D', 20, 10)}},
	}))
	fl, err := resolveWithin(t, f, layout.Full(1000, 800), 2*time.Second)
	if fl != nil || err == nil || !strings.Contains(err.Error(), "blocked boxes") {
		t.Errorf("a blocked cell copied 122931 times: a floor %v, error %v; want an error", fl != nil, err)
	}
}

func TestTilesCopyingTooManyPiecesIsAnError(t *testing.T) {
	// A one-pixel tile on each axis with a desk where they cross: at 320x220 it
	// would copy the desk 261 times 115, and Resolve refuses before it does.
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("=t1", 60), rows: pad("=t1", 40),
		regions:   []drawing{{fill{'l', 0, 35, 60, 40}}},
		furniture: []drawing{{at('D', 1, 1)}},
	}))
	start := time.Now()
	fl, err := f.Resolve(layout.Full(320, 220), nil)
	if fl != nil || !errors.Is(err, errTooMany) {
		t.Errorf("a desk copied 30015 times: a floor %v, error %v; want an error", fl != nil, err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("refusing it took %v", took)
	}
}

// randomViewports is the panes TestResolveNeverPanics resolves each random
// layout at.
var randomViewports = []layout.Viewport{
	layout.Full(100, 78),
	layout.Full(168, 116),
	layout.Full(226, 148),
	layout.Full(320, 220),
	{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
}

// randomMarks is n marks drawn from s, a stretch mark among them, and no tile
// across any of the edges given (an edge is the line a box starts at or ends
// before): a tile a region's edge cuts would leave holes in it once copied.
func randomMarks(s *rng.Stream, n int, edges ...int) string {
	const pool = "========1234tttt"
	b := make([]byte, n)
	for i := range b {
		b[i] = pool[rng.Spread(s.Draw(), len(pool))]
	}
	for _, e := range edges {
		if e > 0 && e < n && b[e-1] == 't' && b[e] == 't' {
			b[e] = '='
		}
	}
	b[rng.Spread(s.Draw(), n)] = byte('1' + rng.Spread(s.Draw(), 9))
	return string(b)
}

// randomCutMarks is randomMarks with its tiles made one run, 3 to 12 long,
// cut after one or two of its marks: a tile that ends part-way where what is
// left after its whole copies reaches a cut. Where the run would cross an edge
// there is no tile.
func randomCutMarks(s *rng.Stream, n int, edges ...int) string {
	b := []byte(strings.ReplaceAll(randomMarks(s, n, edges...), "t", "="))
	length := min(3+rng.Spread(s.Draw(), 10), n-1)
	start := rng.Spread(s.Draw(), n-length+1)
	cuts := []int{rng.Spread(s.Draw(), length-1), rng.Spread(s.Draw(), length-1)}
	if slices.ContainsFunc(edges, func(e int) bool { return e > start && e < start+length }) {
		return string(b)
	}
	for o := range length {
		b[start+o] = 't'
	}
	for _, o := range cuts[:1+rng.Spread(s.Draw(), 2)] {
		b[start+o] = 'T'
	}
	if !bytes.ContainsAny(b, "123456789") {
		outside := start + length
		if outside == n {
			outside = start - 1
		}
		b[outside] = '1'
	}
	return string(b)
}

// randomBox is c over a box drawn from s within w by h.
func randomBox(s *rng.Stream, c rune, w, h int) fill {
	x, y := rng.Spread(s.Draw(), w), rng.Spread(s.Draw(), h)
	return fill{c, x, y, x + 1 + rng.Spread(s.Draw(), w-x), y + 1 + rng.Spread(s.Draw(), h-y)}
}

// randomPanel is a panel w by h drawn from s: a lane from row lane to its foot
// (none where lane is h); where room is a region's character, a room above
// the lane and, for work, a rug; a blocked patch; a desk and a few more
// pieces, now and then one on the wall. Its row marks are rows, or ones drawn
// by marks where rows is "", as are its columns'.
func randomPanel(s *rng.Stream, marks markDraw, name string, w, h, lane int, rows string, room rune) sketch {
	regions, second := drawing{}, drawing{randomBox(s, 'x', w, h)}
	var colEdges, rowEdges []int
	if lane < h {
		regions = append(regions, fill{'l', 0, lane, w, h})
		rowEdges = append(rowEdges, lane)
	}
	if room != 0 && lane > 0 {
		box := randomBox(s, room, w, lane)
		regions = append(regions, box)
		colEdges, rowEdges = append(colEdges, box.x0, box.x1), append(rowEdges, box.y0, box.y1)
	}
	if room == 'w' {
		rug := randomBox(s, 'u', w, h)
		second = append(second, rug)
		colEdges, rowEdges = append(colEdges, rug.x0, rug.x1), append(rowEdges, rug.y0, rug.y1)
	}
	if rows == "" {
		rows = marks(s, h, rowEdges...)
	}
	const pieces = "DDdcbpVC"
	furniture := drawing{at('D', rng.Spread(s.Draw(), max(w-14, 1)), rng.Spread(s.Draw(), max(h-8, 1)))}
	for range rng.Spread(s.Draw(), 8) {
		c := rune(pieces[rng.Spread(s.Draw(), len(pieces))])
		furniture = append(furniture, at(c, rng.Spread(s.Draw(), w), rng.Spread(s.Draw(), h)))
	}
	if rng.Spread(s.Draw(), 3) == 0 {
		furniture = append(furniture, at('B', rng.Spread(s.Draw(), w), 0))
	}
	return sketch{
		name: name, cols: marks(s, w, colEdges...), rows: rows,
		regions: []drawing{regions, second}, furniture: []drawing{furniture},
	}
}

// markDraw draws n marks from s, no tile across the edges given: randomMarks
// or randomCutMarks.
type markDraw func(s *rng.Stream, n int, edges ...int) string

// randomLayout is a layout drawn from s that looks valid, its marks drawn by
// marks: one panel; or two side by side, sharing their row marks and the lane;
// or two stacked, the lane along the lower one's foot.
func randomLayout(s *rng.Stream, marks markDraw) string {
	w, h := 20+rng.Spread(s.Draw(), 100), 16+rng.Spread(s.Draw(), 50)
	lane := h - 3 - rng.Spread(s.Draw(), 6)
	weights := fmt.Sprintf("a:%d b:%d\n", 1+rng.Spread(s.Draw(), 9), 1+rng.Spread(s.Draw(), 9))
	switch rng.Spread(s.Draw(), 4) {
	case 0:
		a := randomPanel(s, marks, "a", w, h, lane, "", 'w')
		b := randomPanel(s, marks, "b", 20+rng.Spread(s.Draw(), 60), h, lane, a.rows, 0)
		return sketched("@frame columns "+weights, a, b)
	case 1:
		a := randomPanel(s, marks, "a", w, h, h, "", 'w')
		bh := 16 + rng.Spread(s.Draw(), 30)
		b := randomPanel(s, marks, "b", 20+rng.Spread(s.Draw(), 100), bh, bh-3-rng.Spread(s.Draw(), 6), "", 'v')
		return sketched("@frame rows "+weights, a, b)
	}
	return sketched("", randomPanel(s, marks, "main", w, h, lane, "", 'w'))
}

// fuzzCounts is how far TestResolveNeverPanics's random layouts get.
type fuzzCounts struct{ parsed, resolved, built int }

// run parses src, the file called file, then resolves and builds it at each of
// randomViewports, counting how far it gets, all under recover: a panic fails
// t, naming what (the seed it was drawn or mutated by), the step and the pane.
func (c *fuzzCounts) run(t *testing.T, what, file, src string) {
	t.Helper()
	step, v := "Parse", layout.Viewport{}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s, %s at %+v: panicked: %v\n%s", what, step, v, r, debug.Stack())
		}
	}()
	f, err := Parse(file, []byte(src), worldtest.Office().Pack)
	if err != nil {
		return
	}
	c.parsed++
	for _, v = range randomViewports {
		step = "Resolve"
		fl, err := f.Resolve(v, nil)
		if (fl == nil) == (err == nil) {
			t.Errorf("%s at %+v: Resolve gave a floor %v and error %v, want one of the two", what, v, fl != nil, err)
		}
		if err != nil {
			continue
		}
		c.resolved++
		step = "Build"
		if _, err := layout.Build(fl); err == nil {
			c.built++
		}
	}
}

func TestResolveNeverPanics(t *testing.T) {
	var c fuzzCounts
	for seed := range uint64(300) {
		c.run(t, fmt.Sprintf("seed %d", seed), "test", randomLayout(rng.NewStream(seed), randomMarks))
	}
	t.Logf("of 300 random layouts %d parse; of their %d resolves %d succeed and %d build",
		c.parsed, c.parsed*len(randomViewports), c.resolved, c.built)
	// A fuzz test that never gets past Parse, or past Resolve, tests nothing.
	if c.parsed < 150 || c.built < c.parsed*len(randomViewports)/5 {
		t.Errorf("too few random layouts get through to Build to test it")
	}
	// Random layouts whose tiles end part-way: one cut tile an axis.
	var cut fuzzCounts
	for seed := range uint64(300) {
		cut.run(t, fmt.Sprintf("cut seed %d", seed), "test", randomLayout(rng.NewStream(seed), randomCutMarks))
	}
	t.Logf("of 300 random layouts with cut tiles %d parse; of their %d resolves %d succeed and %d build",
		cut.parsed, cut.parsed*len(randomViewports), cut.resolved, cut.built)
	if cut.parsed < 150 || cut.built < cut.parsed*len(randomViewports)/5 {
		t.Errorf("too few random layouts with cut tiles get through to Build to test it")
	}
	for _, text := range newSyntaxTexts(t) {
		var m fuzzCounts
		for seed := range uint64(500) {
			m.run(t, fmt.Sprintf("%s mutated by seed %d", text.name, seed), text.name, mutate(text.src, rng.NewStream(seed)))
		}
		t.Logf("of 500 mutations of %s %d parse; of their %d resolves %d succeed and %d build",
			text.name, m.parsed, m.parsed*len(randomViewports), m.resolved, m.built)
		if m.parsed < 5 || m.built == 0 {
			t.Errorf("too few mutations of %s get through to Build to test it", text.name)
		}
	}
	// An @exact drawing is chosen when the layouts are loaded together, so the
	// additions' corpus is loaded with its target and laid out by Scene too.
	loaded := 0
	for seed := range uint64(500) {
		if exactNeverPanics(t, fmt.Sprintf("additions mutated by seed %d", seed), mutate(additionsText(t), rng.NewStream(seed))) {
			loaded++
		}
	}
	t.Logf("of 500 mutations of additions %d load with their @exact target", loaded)
	if loaded < 5 {
		t.Errorf("only %d of 500 mutations of additions load", loaded)
	}
}

// median is the median of n timings of run.
func median(n int, run func()) time.Duration {
	times := make([]time.Duration, n)
	for i := range times {
		start := time.Now()
		run()
		times[i] = time.Since(start)
	}
	slices.Sort(times)
	return times[n/2]
}

func TestResolveIsAsFastAsCompute(t *testing.T) {
	f := plainFile(t)
	v := layout.Full(226, 148)
	file := median(50, func() {
		fl, err := f.Resolve(v, nil)
		if err == nil {
			_, err = layout.Build(fl)
		}
		if err != nil {
			t.Fatal(err)
		}
	})
	today := median(50, func() {
		if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0)); !ok {
			t.Fatal("today's office doesn't lay out at 226x148")
		}
	})
	t.Logf("at 226x148, the median Resolve and Build of plain takes %v, today's Compute %v", file, today)
	if file > 2*today {
		t.Errorf("plain resolves and builds in %v, over twice today's Compute's %v", file, today)
	}
}
