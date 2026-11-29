package blueprint

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The legend words and directives a lifted floor needs: sort-south, band and
// sorted on pieces and finishes; @desks, @apron and @place.

// laidText is a test layout called "test" whose body, one or more panels, is
// written out as given: the legend's lines for the characters named in chars,
// the lane, head, then the body.
func laidText(head, chars, body string) string {
	var b strings.Builder
	b.WriteString("@layout test\n")
	for _, line := range strings.SplitAfter(testLegend, "\n") {
		if c, _ := utf8.DecodeRuneInString(strings.TrimLeft(line, " ")); line != "" && (c == '@' || strings.ContainsRune(chars, c)) {
			b.WriteString(line)
		}
	}
	b.WriteString("@lane lane\n" + head + body)
	return b.String()
}

// panelText is a panel's text: its name and marks, then each part in turn, a
// drawing (a regions layer, then furniture layers after the first drawing
// marked furniture) or a line written as is.
func panelText(name, cols, rows string, parts ...any) string {
	s := sketch{name: name, cols: cols, rows: rows}
	var b strings.Builder
	fmt.Fprintf(&b, "@panel %s\n@cols  %s\n", name, cols)
	kind := layerRegions
	for _, p := range parts {
		switch p := p.(type) {
		case string:
			if p == layerFurniture || p == layerRegions {
				kind = p
				continue
			}
			b.WriteString(p + "\n")
		case drawing:
			s.layer(&b, kind, p, map[rune]bool{})
		}
	}
	return b.String()
}

func TestAPiecesAndAFinishsWordsReachTheFloor(t *testing.T) {
	f := layoutOf(t, sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 60, 30}}, {fill{'s', 2, 2, 12, 8}, fill{'L', 30, 2, 40, 8}}},
		furniture: []drawing{{at('n', 20, 0), at('D', 2, 12), at('S', 30, 14)}},
	}))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 30}))
	if len(fl.Pieces) != 2 {
		t.Fatalf("pieces %+v, want the notice board and the couch", fl.Pieces)
	}
	if board := fl.Pieces[0]; board.Piece.Name != "notice_board" || !board.OnBand || board.OnWall || board.At.X != box.X+20 {
		t.Errorf("the board: %+v, want a notice board on the band at column %d", board, box.X+20)
	}
	if couch := fl.Pieces[1]; couch.Piece.Name != "lounge_couch" || !couch.SortSouth || couch.Facing != art.North {
		t.Errorf("the couch: %+v, want a lounge couch facing north that sorts south", couch)
	}
	rug := worldtest.Office().Pack.Catalog()["area_rug"]
	want := []layout.Finish{
		{Piece: rug, Bounds: moved(box, layout.Bounds{X: 2, Y: 2, W: 10, H: 6})[0], Sorted: true},
		{Piece: rug, Bounds: moved(box, layout.Bounds{X: 30, Y: 2, W: 10, H: 6})[0], Sorted: true, Lead: 2},
	}
	if !reflect.DeepEqual(fl.Finishes, want) {
		t.Errorf("finishes %+v, want %+v", fl.Finishes, want)
	}
}

func TestTheNewWordsAreMeanings(t *testing.T) {
	entry := worldtest.Office().Pack.Catalog()
	for _, c := range []struct {
		words string
		want  Meaning
	}{
		{"lounge_couch north sort-south", Meaning{Kind: Piece, Entry: entry["lounge_couch"], Facing: art.North, SortSouth: true}},
		{"notice_board band optional 2", Meaning{Kind: Piece, Entry: entry["notice_board"], Facing: art.South, OnBand: true, Optional: 2}},
		{"finish area_rug sorted", Meaning{Kind: Finish, Entry: entry["area_rug"], Sorted: true}},
		{"finish area_rug sorted 0", Meaning{Kind: Finish, Entry: entry["area_rug"], Sorted: true}},
		{"finish doormat sorted 99", Meaning{Kind: Finish, Entry: entry["doormat"], Sorted: true, Lead: 99}},
	} {
		m, err := meaningOf(worldtest.Office().Pack, strings.Fields(c.words))
		if err != nil || m != c.want {
			t.Errorf("%q: %+v, %v; want %+v", c.words, m, err, c.want)
		}
	}
}

func TestDesksAreNumberedByPositionUnlessAsWritten(t *testing.T) {
	panel := sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 40),
		regions:   []drawing{{fill{'l', 0, 34, 60, 40}}},
		furniture: []drawing{{at('D', 30, 20)}, {at('D', 2, 2)}},
	}
	v := paneFor(t, layout.Size{W: 60, H: 40})
	for _, c := range []struct {
		head string
		want []layout.Point
	}{
		{"", []layout.Point{{X: 2, Y: 2}, {X: 30, Y: 20}}},
		{"@desks drawn\n", []layout.Point{{X: 2, Y: 2}, {X: 30, Y: 20}}},
		{"@desks written\n", []layout.Point{{X: 30, Y: 20}, {X: 2, Y: 2}}},
	} {
		fl, box := resolve(t, layoutOf(t, sketched(c.head, panel)), v)
		wantDesks(t, fl, box, c.want...)
	}
}

func TestAPlaceStandsWhereItsCellWould(t *testing.T) {
	// A piece placed by a line lands, and copies, as one drawn in that cell of
	// a furniture layer: in a fixed, a stretch and a tile column, crossed with a
	// fixed, a stretch and a tile row.
	const cols, rows = "==1==tttt=====================================", "==1==ttt==========================="
	lane := drawing{fill{'l', 0, 30, len(cols), len(rows)}}
	v := paneFor(t, layout.Size{W: len(cols) + 11, H: len(rows) + 9})
	for _, col := range []int{0, 2, 6, 20} {
		for _, row := range []int{0, 2, 6, 20} {
			cell := drawing{at('b', col, row)}
			const desk = "@place D 25 20"
			drawn := layoutOf(t, laidText("", "lbD.", panelText("main", cols, rows, lane, desk, layerFurniture, cell)))
			placed := layoutOf(t, laidText("", "lbD.", panelText("main", cols, rows, lane, desk, fmt.Sprintf("@place b %d %d", col, row))))
			want, _ := resolve(t, drawn, v)
			got, _ := resolve(t, placed, v)
			if !reflect.DeepEqual(got.Pieces, want.Pieces) {
				t.Errorf("column %d, row %d: placed %+v, drawn %+v", col, row, got.Pieces, want.Pieces)
			}
		}
	}
}

func TestFurnitureComesInTheOrderWritten(t *testing.T) {
	// Each furniture layer is one block, its pieces top to bottom then left to
	// right, and each @place line one; blocks come as written, panel by panel
	// in the order the panels are written, whatever the frame's order.
	lane := drawing{fill{'l', 0, 34, 30, 40}}
	east := panelText("east", pad("1", 30), pad("1", 40), lane,
		"@place c 20 2", layerFurniture, drawing{at('b', 5, 20), at('c', 10, 20)}, "@place b 1 1")
	west := panelText("west", pad("1", 30), pad("1", 40), lane, layerFurniture, drawing{at('c', 2, 3), at('D', 10, 10)})
	f := layoutOf(t, laidText("@frame columns west:1 east:1\n", "lbcD.", east+west))
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 40}))
	wantPieces(t, fl, box, "water_cooler(50,2)", "trash_bin(35,20)", "water_cooler(40,20)", "trash_bin(31,1)", "water_cooler(2,3)")
}

func TestDesksPlacedAsWrittenKeepTheirLines(t *testing.T) {
	body := panelText("main", pad("1", 60), pad("1", 40), drawing{fill{'l', 0, 34, 60, 40}},
		"@place D 30 20", "@place D 2 2", "@place d 40 4")
	v := paneFor(t, layout.Size{W: 60, H: 40})
	fl, box := resolve(t, layoutOf(t, laidText("@desks written\n", "lDd.", body)), v)
	wantDesks(t, fl, box, layout.Point{X: 30, Y: 20}, layout.Point{X: 2, Y: 2}, layout.Point{X: 40, Y: 4})
	if fl.Desks[2].Facing != art.North {
		t.Errorf("the third desk faces %d, want north", fl.Desks[2].Facing)
	}
	fl, box = resolve(t, layoutOf(t, laidText("", "lDd.", body)), v)
	wantDesks(t, fl, box, layout.Point{X: 2, Y: 2}, layout.Point{X: 40, Y: 4}, layout.Point{X: 30, Y: 20})
}

// apronPanel is a panel 60 wide and 34 tall, its first four rows the apron's:
// a bookshelf on the wall, a plant whose middle is on the apron's last row,
// blocked floor from the apron down onto the floor, a desk, the lane at the
// foot. more are drawn into its regions layer.
func apronPanel(more ...fill) string {
	regions := append(drawing{fill{'l', 0, 28, 60, 34}, fill{'x', 25, 2, 35, 7}}, more...)
	furniture := drawing{at('B', 5, 0), at('p', 12, 3), at('D', 2, 12)}
	return panelText("main", pad("1", 60), "===="+pad("1", 30), regions, layerFurniture, furniture)
}

func TestTheApronIsDrawnAboveTheFloor(t *testing.T) {
	f := layoutOf(t, laidText("@apron\n", "lxBpD.", apronPanel()))
	if want := (layout.Size{W: 60, H: 30}); f.MinSize() != want {
		t.Errorf("MinSize %v, want %v: the apron's rows are above the floor", f.MinSize(), want)
	}
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 30}))
	top := box.Y - worldtest.Office().Pack.Room().WallBandToTopMargin
	wantDesks(t, fl, box, layout.Point{X: 2, Y: 8})
	if want := moved(box, layout.Bounds{X: 25, Y: -2, W: 10, H: 5}); !reflect.DeepEqual(fl.Blocked, want) {
		t.Errorf("blocked %v, want %v, reaching two rows onto the apron", fl.Blocked, want)
	}
	if want := moved(box, layout.Bounds{X: 0, Y: 24, W: 60, H: 6}); fl.Regions[0].Bounds != want[0] {
		t.Errorf("the lane %v, want %v", fl.Regions[0].Bounds, want[0])
	}
	shelf, plant := fl.Pieces[0], fl.Pieces[1]
	if !shelf.OnWall || shelf.At != (layout.Point{X: box.X + 5, Y: top}) {
		t.Errorf("the shelf %+v, want on the wall at column %d, the grid's first row", shelf, box.X+5)
	}
	if plant.At != (layout.Point{X: box.X + 12, Y: box.Y - 1}) {
		t.Errorf("the plant stands at %v, want (%d,%d), a row above the floor", plant.At, box.X+12, box.Y-1)
	}
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 60, H: 29}), nil); !errors.Is(err, errTooSmall) ||
		!strings.Contains(err.Error(), "60x29") || !strings.Contains(err.Error(), "60x30") {
		t.Errorf("a floor a row short: %v, want too small, 60x29 under 60x30", err)
	}
}

func TestARegionOnTheApronIsRefused(t *testing.T) {
	f := layoutOf(t, laidText("@apron\n", "lxBpDw.", apronPanel(fill{'w', 10, 2, 30, 10})))
	if _, err := f.Resolve(paneFor(t, layout.Size{W: 60, H: 30}), nil); err == nil || !strings.Contains(err.Error(), `region "work"`) {
		t.Errorf("a region on the apron: %v, want it refused", err)
	}
}

func TestStackedPanelsGiveTheApronToTheFirst(t *testing.T) {
	// Stacked, the first panel the frame names holds the apron; the next one's
	// rows are floor from its first, so it may start with a stretch row.
	top := panelText("top", pad("1", 60), "====1=========", drawing{fill{'w', 0, 4, 60, 14}}, layerFurniture, drawing{at('p', 20, 3)})
	bottom := panelText("bottom", pad("1", 60), "1"+pad("", 19), drawing{fill{'l', 0, 14, 60, 20}}, layerFurniture, drawing{at('D', 2, 2)})
	f := layoutOf(t, laidText("@apron\n@frame rows top:1 bottom:1\n", "lwpD.", top+bottom))
	if want := (layout.Size{W: 60, H: 30}); f.MinSize() != want {
		t.Errorf("MinSize %v, want %v", f.MinSize(), want)
	}
	fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: 30}))
	wantDesks(t, fl, box, layout.Point{X: 2, Y: 12})
	wantRegions(t, fl, box, "lane{0 24 60 6}", "work{0 0 60 10}")
	if p := fl.Pieces[0]; p.At.Y != box.Y-1 {
		t.Errorf("the plant stands on row %d, want %d", p.At.Y, box.Y-1)
	}
}
