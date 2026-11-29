package blueprint

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The second round of fixed additions: the lane's height as a share of the
// floor's, pieces ordered by number across panels, until on a piece or a
// finish, and from on a finish.

// laneText is one panel 60 wide and 40 tall, row 0 stretching: work over its
// first 32 rows, the lane over its last 8, a desk, and a trash bin in the
// lane's third row. share is what the @lane line says after the region.
func laneText(share string) string {
	return strings.Replace(sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 40),
		regions:   []drawing{{fill{'w', 0, 0, 60, 32}, fill{'l', 0, 32, 60, 40}}},
		furniture: []drawing{{at('D', 2, 2), at('b', 40, 34)}},
	}), "@lane lane\n", "@lane lane"+share+"\n", 1)
}

// regionBox is fl's region called name, failing t where it has none.
func regionBox(t *testing.T, fl *layout.Floor, name string) layout.Bounds {
	t.Helper()
	for _, r := range fl.Regions {
		if r.Name == name {
			return r.Bounds
		}
	}
	t.Fatalf("no region %s among %+v", name, fl.Regions)
	return layout.Bounds{}
}

func TestALaneTakesItsShareOfTheFloor(t *testing.T) {
	// @lane lane 10%: the lane is floor(H*10/100) rows of a floor H tall, never
	// fewer than its 8 drawn rows, at the floor's foot; the rows it gains come
	// out of the stretch above it, and the bin in it keeps its 6 rows from the
	// foot.
	f := layoutOf(t, laneText(" 10%"))
	for h := 40; h <= 200; h++ {
		fl, box := resolve(t, f, paneFor(t, layout.Size{W: 60, H: h}))
		want := max(h*10/100, 8)
		lane, work := regionBox(t, fl, "lane"), regionBox(t, fl, "work")
		if lane.H != want || lane.Y != box.Y+h-want || work.H != h-want || fl.Pieces[0].At.Y != box.Y+h-6 {
			t.Errorf("floor %d tall: lane %+v, work %+v, bin at row %d; want a lane %d tall at the foot, the bin 6 rows above it",
				h, lane, work, fl.Pieces[0].At.Y-box.Y, want)
		}
	}
	plain := layoutOf(t, laneText(""))
	if fl, _ := resolve(t, plain, paneFor(t, layout.Size{W: 60, H: 200})); regionBox(t, fl, "lane").H != 8 {
		t.Error("premise: a lane with no share is not its drawn 8 rows")
	}
	// At 50% the lane's share leaves the other rows their 32 from a floor 63
	// tall, where the lane is 31: MinSize is 63, and 62 is too small.
	half := layoutOf(t, laneText(" 50%"))
	if least := half.MinSize(); least.H != 63 {
		t.Errorf("MinSize %+v, want 63 tall", least)
	}
	if _, err := half.Resolve(paneFor(t, layout.Size{W: 60, H: 63}), nil); err != nil {
		t.Errorf("at 63 tall: %v", err)
	}
	if _, err := half.Resolve(paneFor(t, layout.Size{W: 60, H: 62}), nil); !errors.Is(err, errTooSmall) {
		t.Errorf("at 62 tall: %v, want too small", err)
	}
}

// standardTextsWithoutTheShare is every office-standard layout's text, by
// name, its @lane line's share of the floor taken off.
func standardTextsWithoutTheShare(t *testing.T) map[string]string {
	t.Helper()
	entries, err := fs.ReadDir(assets.FS, "layouts")
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".layout")
		if !ok || !strings.HasPrefix(name, "office-standard") {
			continue
		}
		b, err := fs.ReadFile(assets.FS, "layouts/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Replace(string(b), "@lane lane 10%\n", "@lane lane\n", 1)
		// The exact drawings at the reference panes are one-panel files with
		// a plain lane: they are today's office as it is at those panes.
		if text == string(b) && strings.Contains(name, "-ref-") {
			texts[name] = text
			continue
		}
		if text == string(b) {
			t.Fatalf("premise: %s has no line @lane lane 10%%", name)
		}
		texts[name] = text
	}
	if len(texts) == 0 {
		t.Fatal("premise: no office-standard layout")
	}
	return texts
}

func TestTheStandardOfficesLaneIsTodaysWithAShare(t *testing.T) {
	// Today's lane is max(floor(usable*10/100), 8) rows of a floor usable
	// rows tall. The office-standard drawings, each lane drawn 8 rows with
	// @lane lane 10%, have today's lane at every short-sweep pane they lay
	// out; the same drawings without the share do not.
	s, err := load(standardTextsWithoutTheShare(t), worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	fits, wrongWithout := 0, 0
	for _, v := range layouttest.ShortPanes() {
		sc, ok := Scene(worldtest.Office().Pack, "office-standard", v, 0, nil)
		if !ok {
			continue
		}
		fits++
		today, _ := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if sc.Lane != today.Lane {
			t.Errorf("%+v: the lane is %+v, today's %+v", v.Size, sc.Lane, today.Lane)
		}
		if without, ok := s.scene("office-standard", v, nil); ok && without.Lane != today.Lane {
			wrongWithout++
		}
	}
	t.Logf("the lane is today's on all %d short-sweep panes the drawings lay out; without the share it is wrong on %d", fits, wrongWithout)
	if fits == 0 || wrongWithout == 0 {
		t.Errorf("premise: %d panes laid out, %d wrong without the share", fits, wrongWithout)
	}
}

// numberedText is two panels, west and east, 30 wide and 40 tall each, the
// lane at their foot: water coolers and trash bins placed by numbered lines
// across both, a desk placed by an unnumbered line, and a bin in west's
// furniture layer, numbered by none. head is the directives before the
// panels.
func numberedText(head string, numbered bool) string {
	n := func(k int) string {
		if numbered {
			return fmt.Sprintf(" %d", k)
		}
		return ""
	}
	lane := drawing{fill{'l', 0, 34, 30, 40}}
	east := panelText("east", pad("1", 30), pad("1", 40), lane, "@place c 20 2"+n(3), "@place b 5 20"+n(1), "@place D 8 10")
	west := panelText("west", pad("1", 30), pad("1", 40), lane, "@place c 2 3"+n(2), "@place b 10 10"+n(4),
		layerFurniture, drawing{at('b', 20, 25)})
	return laidText(head, "lbcD.", east+west)
}

func TestPiecesComeInTheirNumberedOrder(t *testing.T) {
	// @pieces numbered: the pieces placed by numbered @place lines come in the
	// order of their numbers, whatever panel each stands in; those in a
	// furniture layer come after, as written.
	v := paneFor(t, layout.Size{W: 60, H: 40})
	fl, box := resolve(t, layoutOf(t, numberedText("@frame columns west:1 east:1\n@pieces numbered\n", true)), v)
	wantPieces(t, fl, box, "trash_bin(35,20)", "water_cooler(2,3)", "water_cooler(50,2)", "trash_bin(10,10)", "trash_bin(20,25)")
	// Without it, the pieces come block by block, panel by panel as written.
	fl, box = resolve(t, layoutOf(t, numberedText("@frame columns west:1 east:1\n", false)), v)
	wantPieces(t, fl, box, "water_cooler(50,2)", "trash_bin(35,20)", "water_cooler(2,3)", "trash_bin(10,10)", "trash_bin(20,25)")
}

// splitInTwo is text, a one-panel file Write wrote of a floor w wide, as two
// panels side by side: west, the first floor(w*pct/100) columns, and east,
// the rest, sharing the floor by @frame columns west:<pct>% east:1. Each
// regions layer's rows and each @place line go to the panel their columns
// stand in; west's last column stretches. Where numbered, the file takes
// @pieces numbered and each piece's @place line its place in Write's order.
func splitInTwo(t *testing.T, text string, w, pct int, numbered bool) string {
	t.Helper()
	cut := w * pct / 100
	head, body, ok := strings.Cut(text, "\n@panel floor\n")
	if !ok {
		t.Fatal("premise: the written file has no panel floor")
	}
	desks := map[rune]bool{}
	for line := range strings.SplitSeq(head, "\n") {
		if c, size := utf8.DecodeRuneInString(strings.TrimLeft(line, " ")); strings.HasPrefix(line, "  ") &&
			strings.HasPrefix(strings.TrimSpace(strings.TrimLeft(line, " ")[size:]), "desk ") {
			desks[c] = true
		}
	}
	frame := fmt.Sprintf("@frame columns west:%d%% east:1\n", pct)
	if numbered {
		frame += "@pieces numbered\n"
	}
	head = strings.Replace(head, "@legend\n", frame+"@legend\n", 1)
	var west, east strings.Builder
	west.WriteString("@panel west\n")
	east.WriteString("@panel east\n")
	piece := 0
	for line := range strings.SplitSeq(body, "\n") {
		switch {
		case strings.HasPrefix(line, "@cols"):
			marks := strings.TrimSpace(strings.TrimPrefix(line, "@cols"))
			fmt.Fprintf(&west, "@cols  %s1\n", marks[:cut-1])
			fmt.Fprintf(&east, "@cols  %s\n", marks[cut:])
		case strings.HasPrefix(line, "@layer"), line == "":
			west.WriteString(line + "\n")
			east.WriteString(line + "\n")
		case strings.HasPrefix(line, "@place"):
			var c rune
			var col, row int
			if _, err := fmt.Sscanf(line, "@place %c %d %d", &c, &col, &row); err != nil {
				t.Fatalf("premise: %q: %v", line, err)
			}
			to, at := &west, col
			if col >= cut {
				to, at = &east, col-cut
			}
			number := ""
			if numbered && !desks[c] {
				piece++
				number = fmt.Sprintf(" %d", piece)
			}
			fmt.Fprintf(to, "@place %c %d %d%s\n", c, at, row, number)
		default:
			cells := []rune(line[3:])
			fmt.Fprintf(&west, "%s%s\n", line[:3], string(cells[:cut]))
			fmt.Fprintf(&east, "%s%s\n", line[:3], string(cells[cut:]))
		}
	}
	return head + "\n" + west.String() + east.String()
}

func TestATwoPanelWrittenFloorReadsBack(t *testing.T) {
	// Today's floor 0 written by Write and split in two panels at its left
	// column, 28%, builds into today's office with @pieces numbered: from 128
	// tall today's stops alternate between the left column and the band.
	// Without it the pieces come panel by panel, and the office differs.
	for _, v := range []layout.Viewport{layout.Full(168, 130), layout.Full(226, 148)} {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			t.Fatalf("premise: today's floor 0 lays out at %+v", v.Size)
		}
		text, err := Write("gen", layout.Lift(today))
		if err != nil {
			t.Fatal(err)
		}
		box, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v)
		for _, numbered := range []bool{true, false} {
			split := splitInTwo(t, text, box.W, 28, numbered)
			built, err := layout.Build(readBack(t, "gen", split, v, nil))
			if err != nil {
				t.Fatalf("%+v: Build: %v", v.Size, err)
			}
			d := layout.Differences(today, built)
			switch {
			case numbered && len(d) > 0:
				t.Errorf("%+v, @pieces numbered: the office differs from today's: %s: want %s, got %s", v.Size, d[0].Part, d[0].Want, d[0].Got)
			case !numbered && len(d) == 0:
				t.Errorf("premise: %+v without @pieces numbered is today's office, so the test shows nothing", v.Size)
			}
		}
	}
}

// rangeText is one panel 60 wide and 30 tall, a desk and the lane, with a
// printer that stands from 75 wide until 108 (q), one that stands until 60
// tall (k), and a rug from 69 wide until 108 (y).
func rangeText() string {
	text := sketched("", sketch{
		name: "main", cols: pad("1", 60), rows: pad("1", 30),
		regions:   []drawing{{fill{'l', 0, 24, 60, 30}}, {fill{'y', 30, 2, 40, 8}}},
		furniture: []drawing{{at('D', 2, 2), at('q', 40, 12), at('k', 50, 16)}},
	})
	return withLegend(text, "  q  printer from 75x0 until 108x0", "  k  printer until 0x60", "  y  finish area_rug from 69x0 until 108x0")
}

func TestUntilEndsARange(t *testing.T) {
	// until <w>x<h>: a piece or a finish stands only where the floor box is
	// narrower than w or shorter than h; a 0 never ends it. from A until B
	// reads as a range: from a floor at least A until one at least B.
	f := layoutOf(t, rangeText())
	for _, c := range []struct {
		box        layout.Size
		q, k, rugs bool
	}{
		{layout.Size{W: 68, H: 40}, false, true, false},
		{layout.Size{W: 69, H: 40}, false, true, true},
		{layout.Size{W: 74, H: 40}, false, true, true},
		{layout.Size{W: 75, H: 40}, true, true, true},
		{layout.Size{W: 107, H: 59}, true, true, true},
		{layout.Size{W: 107, H: 60}, true, false, true},
		{layout.Size{W: 108, H: 40}, false, true, false},
	} {
		fl, _ := resolve(t, f, paneFor(t, c.box))
		var names []string
		for _, p := range fl.Pieces {
			names = append(names, fmt.Sprintf("%s(%d)", p.Piece.Name, p.At.X-fl.Desks[0].At.X+2))
		}
		q, k := slices.Contains(names, "printer(40)"), slices.Contains(names, "printer(50)")
		if q != c.q || k != c.k || (len(fl.Finishes) == 1) != c.rugs {
			t.Errorf("floor box %+v: pieces %v, %d finishes; want q %v, k %v, the rug %v", c.box, names, len(fl.Finishes), c.q, c.k, c.rugs)
		}
	}
}

func TestWhatIsWrongWithTheSecondRoundsWordsNamesItsLine(t *testing.T) {
	plain := plainText(t)
	after := func(text, line string, add ...string) string {
		return strings.Replace(text, line+"\n", line+"\n"+strings.Join(add, "\n")+"\n", 1)
	}
	lastLegend := "  r  finish runner"
	side := "@panel side\n@cols  1\n@layer regions\n1  .\n@layer furniture\n1  .\n"
	// laneText with the lane's fourth row, row 35, a stretch row in both its
	// layers, the regions layer's row marked by a comment.
	lines := strings.Split(laneText(" 10%"), "\n")
	regionsAt := -1
	for i, l := range lines {
		if l == "@layer regions" && regionsAt < 0 {
			regionsAt = i
		}
	}
	for i, l := range lines {
		if strings.HasPrefix(l, "@layer") {
			lines[i+1+35] = "2" + lines[i+1+35][1:]
		}
	}
	lines[regionsAt+1+35] += "  # the stretch lane row"
	rowLine, stretchLane := lines[regionsAt+1+35], strings.Join(lines, "\n")

	for _, c := range []struct {
		name, src, line, want string
	}{
		// the lane's share
		{"a lane share of 0", strings.Replace(plain, "@lane lane", "@lane lane 0%", 1), "@lane", "@lane's share is a percent from 1 to 99"},
		{"a lane share of 100", strings.Replace(plain, "@lane lane", "@lane lane 100%", 1), "@lane", "@lane's share is a percent from 1 to 99"},
		{
			"a lane share with no %", strings.Replace(plain, "@lane lane", "@lane lane 10", 1), "@lane",
			"@lane's share is a percent from 1 to 99",
		},
		{"a lane share and a word more", strings.Replace(plain, "@lane lane", "@lane lane 10% 8", 1), "@lane", "@lane takes one region"},
		{
			"a lane share over a stretch row", stretchLane, rowLine,
			"row 35 of panel main draws the lane, so with @lane's share it is fixed",
		},
		{
			"a lane share over stacked panels", strings.Replace(plain, "@lane lane", "@lane lane 10%", 1) + side + "@frame rows main:1 side:1\n",
			"@lane", "@lane's share grows the lane in panels side by side, and @frame stacks them",
		},
		{
			"a lane share over one stacked panel", strings.Replace(plain, "@lane lane", "@lane lane 10%", 1) + "@frame rows main:1\n",
			"@lane", "@lane's share grows the lane in panels side by side, and @frame stacks them",
		},

		// pieces numbered
		{
			"@pieces twice", after(plain, "@lane lane", "@pieces numbered", "@pieces numbered # again"), "@pieces numbered # again",
			"@pieces comes once",
		},
		{"@pieces with no word", after(plain, "@lane lane", "@pieces"), "@pieces", "@pieces takes numbered"},
		{"@pieces with another word", after(plain, "@lane lane", "@pieces written"), "@pieces", `@pieces "written" is not numbered`},
		{"a numbered @place with no @pieces numbered", after(plain, "@cols  "+plainCols, "@place p 40 46 3"), "@place", "needs @pieces numbered"},
		{
			"a piece's @place with no number", after(after(plain, "@lane lane", "@pieces numbered"), "@cols  "+plainCols, "@place p 40 46"),
			"@place", "with @pieces numbered, a piece's @place line carries its number",
		},
		{
			"a desk's @place with a number", after(after(plain, "@lane lane", "@pieces numbered"), "@cols  "+plainCols, "@place D 30 20 1"),
			"@place", "a desk's @place line takes no number",
		},
		{
			"a number of 0", after(after(plain, "@lane lane", "@pieces numbered"), "@cols  "+plainCols, "@place p 40 46 0"),
			"@place", "@place's number is from 1 to 16384",
		},
		{
			"a number past 16384", after(after(plain, "@lane lane", "@pieces numbered"), "@cols  "+plainCols, "@place p 40 46 16385"),
			"@place", "@place's number is from 1 to 16384",
		},
		{
			"a number given twice",
			after(after(plain, "@lane lane", "@pieces numbered"), "@cols  "+plainCols, "@place p 40 46 7", "@place v 60 46 7 # again"),
			"@place v 60 46 7", "number 7 is given twice",
		},

		// until, and from and until on a finish
		{"until with no size", after(plain, lastLegend, "  z  printer until"), "  z", "until takes <w>x<h>, each from 0 to 1024"},
		{"until with one number", after(plain, lastLegend, "  z  printer until 120"), "  z", "until takes <w>x<h>"},
		{"until past 1024", after(plain, lastLegend, "  z  printer until 1025x0"), "  z", "until takes <w>x<h>"},
		{"until 0x0", after(plain, lastLegend, "  z  printer until 0x0"), "  z", "until 0x0 is never"},
		{"until twice", after(plain, lastLegend, "  z  printer until 10x10 until 20x20"), "  z", "each once"},
		{"until on a desk", after(plain, lastLegend, "  z  desk south until 100x50"), "  z", "a desk takes no from or until"},
		{
			"until no further than from", after(plain, lastLegend, "  z  printer from 108x0 until 75x0"), "  z",
			"until 75x0 is not past from 108x0",
		},
		{"a finish's from with no size", after(plain, lastLegend, "  z  finish area_rug from"), "  z", "from takes <w>x<h>"},
		{"a finish's until with one number", after(plain, lastLegend, "  z  finish area_rug until 70"), "  z", "until takes <w>x<h>"},
		{"a finish's until 0x0", after(plain, lastLegend, "  z  finish area_rug until 0x0"), "  z", "until 0x0 is never"},
		{"a finish's from twice", after(plain, lastLegend, "  z  finish area_rug from 10x10 from 20x20"), "  z", "a finish is finish <entry>"},
		{
			"a finish's until no further than from", after(plain, lastLegend, "  z  finish area_rug until 70x0 from 80x0"), "  z",
			"until 70x0 is not past from 80x0",
		},
	} {
		_, err := Parse(layoutNameOf(c.src), []byte(c.src), worldtest.Office().Pack)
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
}

// secondRoundText is a file that uses each of the second round's words: a
// lane 10 percent of the floor's height; pieces numbered across two panels;
// a printer from 40 tall until 300 wide, a trash bin until 200 wide, and a
// rug from 80 wide until 300. It is called second-round, lays out from a floor
// 70 by 40, and places its furniture by line, so that a mutation of a
// never-panic test has lines to land on that leave it a file.
func secondRoundText(t *testing.T) string {
	t.Helper()
	rows := pad("1", 40)
	west := panelText("west", pad("1", 30), rows, drawing{fill{'l', 0, 34, 30, 40}}, drawing{fill{'y', 4, 26, 14, 31}},
		"@place c 2 3 2", "@place k 20 20 4")
	east := panelText("east", strings.Repeat("=", 39)+"1", rows, drawing{fill{'l', 0, 34, 40, 40}},
		"@place D 4 4", "@place q 30 22 1", "@place b 10 26 3", "@place q 20 12 5")
	text := laidText("@frame columns west:1 east:1\n@pieces numbered\n", "lbcD.", west+east)
	text = strings.Replace(strings.Replace(text, "@lane lane\n", "@lane lane 10%\n", 1), "@layout test", "@layout second-round", 1)
	text = withLegend(text, "  q  printer from 0x40 until 300x0", "  k  trash_bin until 200x0", "  y  finish area_rug from 80x0 until 300x0")
	for _, w := range []string{"@lane lane 10%", "@pieces numbered", " until ", "finish area_rug from"} {
		if !strings.Contains(text, w) {
			t.Fatalf("premise: the second round's corpus uses no %q", w)
		}
	}
	return text
}

func TestTheSecondRoundsCorpusLaysOut(t *testing.T) {
	f, err := Parse("second-round", []byte(secondRoundText(t)), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	if least := f.MinSize(); least != (layout.Size{W: 70, H: 40}) {
		t.Errorf("MinSize %+v, want 70x40", least)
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
}
