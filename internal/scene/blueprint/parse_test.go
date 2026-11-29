package blueprint

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The marks plain.layout writes: its @cols and its rows' marks, top to bottom.
const (
	plainCols = "===========================1======tttttttttttttttttttttt2==========================================="
	plainRows = "=========1============================2==========="
)

// plainText is testdata/plain.layout, a valid file of one panel.
func plainText(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("testdata/plain.layout")
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

// marks is what a mark string writes: '=' fixed, a digit a stretch of its
// weight, 't' a tile.
func marks(s string) []Mark {
	out := make([]Mark, 0, len(s))
	for _, c := range s {
		switch c {
		case '=':
			out = append(out, Mark{Kind: Fixed})
		case 't':
			out = append(out, Mark{Kind: Tile})
		default:
			out = append(out, Mark{Kind: Stretch, Weight: int(c - '0')})
		}
	}
	return out
}

func TestAPlainFileParses(t *testing.T) {
	src := plainText(t)
	f, err := Parse("plain", []byte(src), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "plain" || f.Lane != "lane" || f.Fallback != "" {
		t.Errorf("name %q, lane %q, fallback %q; want plain, lane and none", f.Name, f.Lane, f.Fallback)
	}
	if len(f.Panels) != 1 || f.Panels[0].Name != "main" {
		t.Fatalf("panels %+v, want one called main", f.Panels)
	}
	wantPlainPanel(t, src, &f.Panels[0])

	cat := worldtest.Office().Pack.Catalog()
	want := map[rune]Meaning{
		'.': {Kind: Floor},
		'x': {Kind: Blocked},
		'D': {Kind: Piece, Entry: cat["desk"], Facing: art.South, Desk: true},
		'd': {Kind: Piece, Entry: cat["desk"], Facing: art.North, Desk: true},
		'C': {Kind: Piece, Entry: cat["lounge_couch"], Facing: art.North},
		'λ': {Kind: Piece, Entry: cat["floor_lamp"], Facing: art.South},
		'p': {Kind: Piece, Entry: cat["printer"], Facing: art.South},
		'v': {Kind: Piece, Entry: cat["vending_machine"], Facing: art.South},
		'P': {Kind: Piece, Entry: cat["plant"], Facing: art.South, Optional: 1},
		'B': {Kind: Piece, Entry: cat["bookshelf"], Facing: art.South, OnWall: true},
		'a': {Kind: Region, Region: "lounge", Gather: true, Wander: 3},
		'f': {Kind: Region, Region: "work", Wander: 2},
		'l': {Kind: Region, Region: "lane"},
		'r': {Kind: Finish, Entry: cat["runner"]},
	}
	if !reflect.DeepEqual(f.Legend, want) {
		t.Errorf("legend %+v,\nwant %+v", f.Legend, want)
	}
	if order := []rune(".xDdCλpvPBaflr"); !slices.Equal(f.Order, order) {
		t.Errorf("legend order %q, want %q", string(f.Order), string(order))
	}
	if w := []Wall{{Region: "lounge", Side: art.East, Door: 50, HasDoor: true}}; !reflect.DeepEqual(f.Walls, w) {
		t.Errorf("walls %+v, want %+v", f.Walls, w)
	}
	if fr := (Frame{Panels: []string{"main"}, Weights: []int{1}}); !reflect.DeepEqual(f.Frame, fr) {
		t.Errorf("frame %+v, want %+v", f.Frame, fr)
	}
}

// wantPlainPanel holds p to plain.layout's one panel, whose text is src: its
// marks; two regions layers, then a furniture layer, each as large as the
// marks and starting on its first row's line; a desk where it is drawn.
func wantPlainPanel(t *testing.T, src string, p *Panel) {
	t.Helper()
	if !reflect.DeepEqual(p.Cols, marks(plainCols)) {
		t.Errorf("cols %v, want %v", p.Cols, marks(plainCols))
	}
	if !reflect.DeepEqual(p.Rows, marks(plainRows)) {
		t.Errorf("rows %v, want %v", p.Rows, marks(plainRows))
	}
	if len(p.Layers) != 3 {
		t.Fatalf("%d layers, want 3", len(p.Layers))
	}
	lines := strings.Split(src, "\n")
	for i, g := range p.Layers {
		if g.Furniture != (i == 2) {
			t.Errorf("layer %d: furniture %t, want two regions layers, then furniture", i, g.Furniture)
		}
		if len(g.Cells) != len(p.Rows) {
			t.Fatalf("layer %d: %d rows, want %d", i, len(g.Cells), len(p.Rows))
		}
		for r, row := range g.Cells {
			if len(row) != len(p.Cols) {
				t.Fatalf("layer %d row %d: %d cells, want %d", i, r, len(row), len(p.Cols))
			}
		}
		if first := plainRows[:1] + "  " + string(g.Cells[0]); lines[g.Line-1] != first {
			t.Errorf("layer %d: line %d is %q, not its first row", i, g.Line, lines[g.Line-1])
		}
	}
	if c := p.Layers[2].Cells[10][38]; c != 'D' {
		t.Errorf("the furniture layer's row 10, column 38 is %q, want the first desk", c)
	}
}

func TestCRLFIsRead(t *testing.T) {
	src := plainText(t)
	want, err := Parse("plain", []byte(src), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse("plain", []byte(strings.ReplaceAll(src, "\n", "\r\n")), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("the file with \\r\\n line endings reads differently")
	}
}

func TestAByteOrderMarkIsSkipped(t *testing.T) {
	src := plainText(t)
	want, err := Parse("plain", []byte(src), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse("plain", []byte("\ufeff"+src), worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("a file that starts with a byte-order mark: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("the file with a byte-order mark reads differently")
	}
}

// TestWhatALayoutFileIgnores edits plain.layout in ways that change nothing:
// trailing spaces, comments, blank lines between blocks. A comment line in the
// legend is still a comment, unless it reads as a legend line for '#'.
func TestWhatALayoutFileIgnores(t *testing.T) {
	src := plainText(t)
	want, err := Parse("plain", []byte(src), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		src   string
		moved bool // lines are added, so grids start on later lines
	}{
		{"trailing spaces", strings.ReplaceAll(src, "\n", "   \n"), false},
		{"a comment after every line", strings.ReplaceAll(src, "\n", " # a note\n"), false},
		{"a comment line in the legend", strings.Replace(src, "@legend\n", "@legend\n  # the desks come in facing pairs\n", 1), true},
		{"a comment touching its '#' in the legend", strings.Replace(src, "@legend\n", "@legend\n  #floor is walkable\n", 1), true},
		{"blank lines in the legend", strings.Replace(src, "@legend\n", "@legend\n\n\n", 1), true},
		{"a blank line before a grid's first row", strings.Replace(src, "@layer furniture\n", "@layer furniture\n\n", 1), true},
	} {
		got, err := Parse("plain", []byte(c.src), worldtest.Office().Pack)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if c.moved {
			got, want = lineless(got), lineless(want)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the file reads differently", c.name)
		}
	}
}

// lineless is a copy of f with no grid's first line recorded.
func lineless(f *File) *File {
	g := *f
	g.Panels = make([]Panel, len(f.Panels))
	for i, p := range f.Panels {
		p.Layers = slices.Clone(p.Layers)
		for k := range p.Layers {
			p.Layers[k].Line = 0
		}
		g.Panels[i] = p
	}
	return &g
}

// layoutLines finds lines in an edited copy of plain.layout. Each method
// fails the test where the line it looks for is missing.
type layoutLines struct{ t *testing.T }

// at is the index of the first line that starts with prefix.
func (l layoutLines) at(lines []string, prefix string) int {
	l.t.Helper()
	for i, s := range lines {
		if strings.HasPrefix(s, prefix) {
			return i
		}
	}
	l.t.Fatalf("plain.layout has no line starting %q", prefix)
	return 0
}

// row is the index of row r of the layer'th @layer, counting layers from 1.
func (l layoutLines) row(lines []string, layer, r int) int {
	l.t.Helper()
	n := 0
	for i, s := range lines {
		if strings.HasPrefix(s, "@layer") {
			n++
			if n == layer {
				return i + 1 + r
			}
		}
	}
	l.t.Fatalf("plain.layout has no layer %d", layer)
	return 0
}

// setCell is a grid row with the cell in column col set to c.
func setCell(row string, col int, c rune) string {
	cells := []rune(strings.TrimLeft(row[1:], " "))
	cells[col] = c
	return row[:len(row)-len(strings.TrimLeft(row[1:], " "))] + string(cells)
}

func TestWhatIsWrongWithAFileNamesItsLine(t *testing.T) {
	l := layoutLines{t}
	type edit = func([]string) []string
	type at = func([]string) int
	// The edits.
	swap := func(prefix, with string) edit {
		return func(ls []string) []string { ls[l.at(ls, prefix)] = with; return ls }
	}
	put := func(after string, text ...string) edit {
		return func(ls []string) []string {
			i := l.at(ls, after) + 1
			return append(ls[:i], append(text, ls[i:]...)...)
		}
	}
	cut := func(prefix string) edit {
		return func(ls []string) []string { i := l.at(ls, prefix); return append(ls[:i], ls[i+1:]...) }
	}
	cutFrom := func(from, to string) edit { // to "" cuts to the end
		return func(ls []string) []string {
			i, j := l.at(ls, from), len(ls)
			if to != "" {
				j = l.at(ls, to)
			}
			return append(ls[:i], ls[j:]...)
		}
	}
	add := func(text ...string) edit { return func(ls []string) []string { return append(ls, text...) } }
	both := func(edits ...edit) edit {
		return func(ls []string) []string {
			for _, e := range edits {
				ls = e(ls)
			}
			return ls
		}
	}
	cell := func(layer, r, col int, c rune) edit {
		return func(ls []string) []string { i := l.row(ls, layer, r); ls[i] = setCell(ls[i], col, c); return ls }
	}
	rowWith := func(layer, r int, fix func(string) string) edit {
		return func(ls []string) []string { i := l.row(ls, layer, r); ls[i] = fix(ls[i]); return ls }
	}
	// The lines a fault is named on, in the edited text.
	on := func(prefix string) at { return func(ls []string) int { return l.at(ls, prefix) + 1 } }
	next := func(prefix string, k int) at { return func(ls []string) int { return l.at(ls, prefix) + 1 + k } }
	onRow := func(layer, r int) at { return func(ls []string) int { return l.row(ls, layer, r) + 1 } }
	last := func(ls []string) int { return len(ls) }
	first := func([]string) int { return 1 }

	side := []string{"@panel side", "@cols  1", "@layer regions", "1  .", "@layer furniture", "1  ."}
	const (
		lastLegend  = "  r  finish runner"
		hashChar    = "'#' starts a comment and can't be a legend character"
		deskMarks   = "a desk is not wall, band, optional or sort-south"
		finishWords = "a finish is finish <entry> [sorted [<lead>]]"
		leadRange   = "sorted takes a lead from 0 to 99"
		placeWords  = "@place takes a legend character, a column and a row"
	)
	side6 := []string{
		"@panel side", "@cols  1", "@layer regions", "=  .", "1  .", "=  .", "=  .", "=  .", "1  .",
		"@layer furniture", "=  .", "1  .", "=  .", "=  .", "=  .", "1  .",
	}
	apron := put("@lane", "@apron")
	colsLine := "@cols  " + plainCols

	for _, c := range []struct {
		name string
		edit edit
		at   at
		want string
	}{
		// @layout
		{"no @layout", cut("@layout"), first, "no @layout"},
		{"@layout naming another file", swap("@layout", "@layout other"), on("@layout"), `"other" is not the file's name, "plain"`},
		{"@layout with an uppercase name", swap("@layout", "@layout Plain"), on("@layout"), "lowercase letters, digits and '-'"},
		{"@layout with an underscore", swap("@layout", "@layout plain_1"), on("@layout"), "lowercase letters, digits and '-'"},
		{"@layout with no name", swap("@layout", "@layout"), on("@layout"), "@layout takes one name"},

		// directives
		{"an unknown directive", put("@lane", "@door 3"), on("@door"), `unknown directive "@door"`},
		{"@layout twice", put("@lane", "@layout plain"), next("@lane", 1), "@layout comes once"},
		{"@lane twice", put("@lane", "@lane lane"), next("@lane", 1), "@lane comes once"},
		{"@fallback twice", put("@lane", "@fallback a", "@fallback b"), next("@lane", 2), "@fallback comes once"},
		{"@frame twice", add("@frame columns main:1", "@frame columns main:1"), last, "@frame comes once"},
		{"@legend twice", put("@lane", "@legend"), next("@lane", 1), "@legend comes once"},
		{"a line in no block", put("@lane", "hello"), on("hello"), "is not a directive"},
		{"@cols outside a panel", put("@lane", "@cols  =1="), next("@lane", 1), "@cols belongs to a @panel"},
		{"@layer outside a panel", put("@lane", "@layer regions"), next("@lane", 1), "@layer belongs to a @panel"},
		{"@desks twice", put("@lane", "@desks drawn", "@desks written"), next("@lane", 2), "@desks comes once"},
		{
			"@desks neither drawn nor written", put("@lane", "@desks sideways"), next("@lane", 1),
			`@desks "sideways" is not drawn, written or pods`,
		},
		{
			"@desks layers, a word it does not take", put("@lane", "@desks layers"), next("@lane", 1),
			`@desks "layers" is not drawn, written or pods`,
		},
		{"@desks with no word", put("@lane", "@desks"), next("@lane", 1), "@desks takes drawn, written or pods"},
		{"@desks with two words", put("@lane", "@desks drawn written"), next("@lane", 1), "@desks takes drawn, written or pods"},
		{"@apron twice", put("@lane", "@apron", "@apron"), next("@lane", 2), "@apron comes once"},
		{"@apron with a word", put("@lane", "@apron 4"), next("@lane", 1), "@apron takes nothing"},
		{"@place outside a panel", put("@lane", "@place D 1 1"), next("@lane", 1), "@place belongs to a @panel"},
		{"@place before @cols", put("@panel", "@place D 1 1"), on("@panel"), "panel main has no @cols"},
		{"@place with two words", put("@cols", "@place D 1"), next("@cols", 1), placeWords},
		{"@place of two characters", put("@cols", "@place DD 1 1"), next("@cols", 1), placeWords},
		{"@place at a column that is no number", put("@cols", "@place D x 1"), next("@cols", 1), placeWords},

		// the legend
		{"a legend character of two", put(lastLegend, "  zz floor"), on("  zz"), "<char> <meaning>"},
		{"a legend character with no meaning", put(lastLegend, "  z"), next(lastLegend, 1), "<char> <meaning>"},
		{"a character given twice", put(lastLegend, "  D  printer"), next(lastLegend, 1), "'D' is given twice"},
		{"a character that is a space", put(lastLegend, "  \u3000  floor"), next(lastLegend, 1), "but a space"},
		{"a character that is '@'", put(lastLegend, "  @  floor"), next(lastLegend, 1), "'@': a legend character"},
		{"a character that is not printable", put(lastLegend, "  \u200b  floor"), next(lastLegend, 1), "printable"},
		{"a character that is '#', standing for floor", put(lastLegend, "  #  floor"), next(lastLegend, 1), hashChar},
		{"a character that is '#', standing for a region", put(lastLegend, "  #  region hall"), next(lastLegend, 1), hashChar},
		{"a character that is '#', standing for an entry", put(lastLegend, "\t#\tprinter wall"), next(lastLegend, 1), hashChar},
		{"floor with a word after it", put(lastLegend, "  z  floor wet"), on("  z"), "<char> <meaning>"},
		{"an entry the catalog lacks", put(lastLegend, "  z  sofa_bed"), on("  z"), `no entry "sofa_bed"`},
		{"a facing word it doesn't know", swap("  C", "  C  lounge_couch up"), on("  C"), `"up" is not a facing`},
		{"a facing given twice", put(lastLegend, "  z  printer north south"), on("  z"), "each once"},
		{"optional without a rank", put(lastLegend, "  z  plant optional"), on("  z"), "optional takes a rank from 1 to 9"},
		{"optional 0", put(lastLegend, "  z  plant optional 0"), on("  z"), "optional takes a rank from 1 to 9"},
		{"optional 10", put(lastLegend, "  z  plant optional 10"), on("  z"), "optional takes a rank from 1 to 9"},
		{"wander without a share", put(lastLegend, "  z  region hall wander"), on("  z"), "wander takes a share from 1 to 1000"},
		{"wander 0", put(lastLegend, "  z  region hall wander 0"), on("  z"), "wander takes a share from 1 to 1000"},
		{"wander 1001", put(lastLegend, "  z  region hall wander 1001"), on("  z"), "wander takes a share from 1 to 1000"},
		{"a region with no name", put(lastLegend, "  z  region"), on("  z"), "region <name> [gather] [wander <share>]"},
		{"a region name with a control byte", put(lastLegend, "  z  region a\x01b"), on("  z"), `region "a\x01b" holds a control character`},
		{"a region name with DEL", put(lastLegend, "  z  region a\x7fb"), on("  z"), `region "a\x7fb" holds a control character`},
		{
			"a region name with an invisible character", put(lastLegend, "  z  region a\u200bb"), on("  z"),
			`region "a\u200bb" holds a control character`,
		},
		{"gather twice", put(lastLegend, "  z  region hall gather gather"), on("  z"), //nolint:dupword // a word given twice on purpose
			"region <name> [gather] [wander <share>]"},
		{"a finish without the area trait", put(lastLegend, "  z  finish printer"), on("  z"), "printer has no area trait"},
		{"a finish the catalog lacks", put(lastLegend, "  z  finish carpet"), on("  z"), `no entry "carpet"`},
		{"a desk facing east", put(lastLegend, "  z  desk east"), on("  z"), "a desk faces north or south"},
		{"a desk facing west", put(lastLegend, "  z  desk west"), on("  z"), "a desk faces north or south"},
		{"a desk on the wall", put(lastLegend, "  z  desk wall"), on("  z"), deskMarks},
		{"an optional desk", put(lastLegend, "  z  desk optional 1"), on("  z"), deskMarks},
		{"two regions with one name", put(lastLegend, "  z  region lounge"), on("  z"), `two regions are called "lounge"`},
		{"a couch seat on its own", put(lastLegend, "  z  couch_seat"), on("  z"), "couch_seat is a seat"},
		{"a sofa seat on its own", put(lastLegend, "  z  meeting_sofa_seat"), on("  z"), "meeting_sofa_seat is a seat"},
		{"an island stand on its own", put(lastLegend, "  z  island_stand"), on("  z"), "island_stand is a seat"},
		{"decor facing north", put(lastLegend, "  z  plant north"), on("  z"), "plant faces south"},
		{"decor facing east", put(lastLegend, "  z  floor_lamp east"), on("  z"), "floor_lamp faces south"},
		{"a stop on the wall", put(lastLegend, "  z  printer wall"), on("  z"), "printer is a stop or has seats"},
		{"a body on the wall", put(lastLegend, "  z  lounge_couch wall"), on("  z"), "lounge_couch is a stop or has seats"},
		{"an area as a piece", put(lastLegend, "  z  runner"), on("  z"), "runner is an area"},
		{"a rug as a piece", put(lastLegend, "  z  area_rug"), on("  z"), "area_rug is an area"},
		{"sort-south on decor", put(lastLegend, "  z  plant sort-south"), on("  z"), "plant sorts south of its sitters, and nobody sits on it"},
		{"sort-south on a stop nobody sits on", put(lastLegend, "  z  printer sort-south"), on("  z"), "printer sorts south of its sitters"},
		{"sort-south twice", put(lastLegend, "  z  lounge_couch sort-south sort-south"), on("  z"), "each once"}, //nolint:dupword // on purpose
		{"band and wall together", put(lastLegend, "  z  notice_board band wall"), on("  z"), "notice_board hangs on the wall or on the band"},
		{"band twice", put(lastLegend, "  z  notice_board band band"), on("  z"), "each once"}, //nolint:dupword // a word given twice on purpose
		{"a stop on the band", put(lastLegend, "  z  printer band"), on("  z"), "printer is a stop or has seats, so it can't hang on the band"},
		{"a body on the band", put(lastLegend, "  z  lounge_couch band"), on("  z"), "lounge_couch is a stop or has seats, so it can't hang"},
		{"a desk on the band", put(lastLegend, "  z  desk band"), on("  z"), deskMarks},
		{"a desk sorting south", put(lastLegend, "  z  desk sort-south"), on("  z"), deskMarks},
		{"a finish's word that is not sorted", put(lastLegend, "  z  finish area_rug flat"), on("  z"), finishWords},
		{"a sorted finish's lead that is no number", put(lastLegend, "  z  finish area_rug sorted two"), on("  z"), leadRange},
		{"a sorted finish's lead past 99", put(lastLegend, "  z  finish area_rug sorted 100"), on("  z"), leadRange},
		{"a word after a sorted finish's lead", put(lastLegend, "  z  finish area_rug sorted 2 3"), on("  z"), finishWords},

		// @lane and @wall
		{"no @lane", cut("@lane"), on("@layout"), "no @lane"},
		{"@lane naming no region", swap("@lane", "@lane hall"), on("@lane"), `@lane "hall" names no region`},
		{"@lane with no region", swap("@lane", "@lane"), on("@lane"), "@lane takes one region"},
		{"@wall naming no region", swap("@wall", "@wall hall east door 50"), on("@wall"), `@wall "hall" names no region`},
		{"@wall on an unknown side", swap("@wall", "@wall lounge up door 50"), on("@wall"), `"up" is not north, south, east or west`},
		{"@wall with a door past 100", swap("@wall", "@wall lounge east door 101"), on("@wall"), "door takes a percent from 0 to 100"},
		{"@wall with a door below 0", swap("@wall", "@wall lounge east door -1"), on("@wall"), "door takes a percent from 0 to 100"},
		{"@wall with a door and no percent", swap("@wall", "@wall lounge east door"), on("@wall"), "door takes a percent from 0 to 100"},
		{"@wall with no side", swap("@wall", "@wall lounge"), on("@wall"), "@wall takes a region, a side and maybe door <percent>"},

		// panels
		{"no panel", cutFrom("@panel", ""), on("@layout"), "no @panel"},
		{"a panel with no @cols", cut("@cols"), on("@panel"), "panel main has no @cols"},
		{"a panel with no regions layer", cutFrom("@layer regions", "@layer furniture"), on("@panel"), "panel main has no regions layer"},
		{"a panel with no furniture layer", cutFrom("@layer furniture", ""), on("@panel"), "panel main has no furniture layer and no @place"},
		{"two panels with one name", add("@panel main"), last, `two panels are called "main"`},
		{"@cols twice in a panel", put("@cols", "@cols  =1="), next("@cols", 1), "@cols comes once a panel"},
		{"an unknown layer", swap("@layer furniture", "@layer walls"), on("@layer walls"), "@layer takes regions or furniture"},
		{"a layer with no rows", put("@cols", "@layer regions"), next("@cols", 1), "has no rows"},
		{
			"a @cols mark that is none", swap("@cols", strings.Replace(colsLine, "t", "x", 1)), on("@cols"),
			`mark 'x' is not '=', '1'-'9', 't' or 'T'`,
		},
		{
			"a row mark that is none", rowWith(1, 0, func(s string) string { return "x" + s[1:] }), onRow(1, 0),
			`mark 'x' is not '=', '1'-'9', 't' or 'T'`,
		},
		{
			"columns with no stretch mark", swap("@cols", strings.NewReplacer("1", "=", "2", "=").Replace(colsLine)), on("@cols"),
			"no stretch mark",
		},
		{"rows with no stretch mark", func(ls []string) []string {
			for layer := 1; layer <= 3; layer++ {
				for _, r := range []int{9, 38} {
					i := l.row(ls, layer, r)
					ls[i] = "=" + ls[i][1:]
				}
			}
			return ls
		}, onRow(1, 0), "no stretch mark"},

		// grid rows
		{"a row a cell short", rowWith(3, 5, func(s string) string { return s[:len(s)-1] }), onRow(3, 5), "99 cells, not the 100 @cols gives"},
		{"a row with no space after its mark", rowWith(3, 7, func(s string) string { return s[:1] + s[3:] }), onRow(3, 7), "<mark> <cells>"},
		{"a grid with a row fewer", func(ls []string) []string {
			i := l.row(ls, 3, 49)
			return append(ls[:i], ls[i+1:]...)
		}, onRow(3, 0), "49 rows, not the 50"},
		{"a grid with a row more", func(ls []string) []string {
			i := l.row(ls, 3, 49) + 1
			return append(ls[:i], append([]string{"=  " + strings.Repeat(".", 100)}, ls[i:]...)...)
		}, onRow(3, 0), "51 rows, not the 50"},
		{"grids with different row marks", rowWith(2, 9, func(s string) string { return "3" + s[1:] }), onRow(2, 9), "row mark '3' is not '1'"},
		{"a tab between mark and cells", rowWith(3, 3, func(s string) string { return s[:1] + "\t" + s[3:] }), onRow(3, 3), "tab"},
		{"a tab among the cells", cell(3, 3, 50, '\t'), onRow(3, 3), "tab"},
		{"a cell not in the legend", cell(3, 20, 50, 'Z'), onRow(3, 20), "'Z' at column 50 is not in the legend"},
		{"a space among the cells", cell(3, 20, 50, ' '), onRow(3, 20), "' ' at column 50 is not in the legend"},

		// what goes in which layer
		{"a piece in a regions layer", cell(1, 20, 50, 'D'), onRow(1, 20), "'D' at column 50 is a piece"},
		{"a region in the furniture layer", cell(3, 20, 50, 'a'), onRow(3, 20), "'a' at column 50 is a region"},
		{"a finish in the furniture layer", cell(3, 20, 50, 'r'), onRow(3, 20), "'r' at column 50 is a finish"},
		{"blocked floor in the furniture layer", cell(3, 20, 50, 'x'), onRow(3, 20), "'x' at column 50 is blocked floor"},
		{"a wall piece below the first row", cell(3, 5, 50, 'B'), onRow(3, 5), "'B' at column 50 hangs on the wall"},
		{
			"a band piece below the first row", both(put(lastLegend, "  z  notice_board band"), cell(3, 5, 50, 'z')), onRow(3, 5),
			"'z' at column 50 hangs on the band, so it stands in the furniture layer's first row",
		},

		// @place
		{"@place of a character not in the legend", put("@cols", "@place Z 1 1"), next("@cols", 1), "@place 'Z' is not in the legend"},
		{"@place of a region", put("@cols", "@place a 1 1"), next("@cols", 1), "@place 'a' is a region: @place places a piece or a desk"},
		{"@place of floor", put("@cols", "@place . 1 1"), next("@cols", 1), "@place '.' is floor: @place places a piece or a desk"},
		{
			"@place past the last column", put("@cols", "@place D 100 1"), next("@cols", 1),
			"@place 'D' at column 100, row 1 is outside the panel's 100 columns by 50 rows",
		},
		{"@place past the last row", put("@cols", "@place D 1 50"), next("@cols", 1), "is outside the panel's 100 columns by 50 rows"},
		{
			"@place of a wall piece below the first row", put("@cols", "@place B 5 3"), next("@cols", 1),
			"@place 'B' at column 5, row 3 hangs on the wall, so it stands in the furniture layer's first row",
		},
		{
			"@place of a band piece below the first row", both(put(lastLegend, "  z  notice_board band"), put("@cols", "@place z 5 3")),
			next("@cols", 1), "@place 'z' at column 5, row 3 hangs on the band",
		},

		// @apron
		{
			"@apron over a panel of no more rows than the apron's", both(apron, add(append(side, "@frame columns main:1 side:1")...)),
			on("@panel side"), "with @apron, panel side needs more than the apron's 4 rows: it has 1",
		},
		{
			"@apron over a stretching row", both(apron, add(append(side6, "@frame columns main:1 side:1")...)),
			next("@panel side", 4), "with @apron, panel side's first 4 rows are the apron's, fixed: row 1 is '1'",
		},
		{
			"@apron over stacked panels, the first too short", both(apron, add(append(side, "@frame rows side:1 main:1")...)),
			on("@panel side"), "panel side needs more than the apron's 4 rows",
		},

		// regions
		{"a region with a hole", cell(1, 20, 10, '.'), onRow(1, 20), `region "lounge" in panel main is not one filled rectangle`},
		{"a region in two pieces", cell(2, 0, 50, 'l'), onRow(1, 0), `region "lane" in panel main is not one filled rectangle`},

		// finishes
		{"a finish with a hole", cell(2, 43, 50, '.'), onRow(2, 43), "finish 'r' (runner) in panel main is not one filled rectangle"},
		{"a finish in two pieces", cell(2, 10, 50, 'r'), onRow(2, 10), "finish 'r' (runner) in panel main is not one filled rectangle"},

		// what the legend names and no grid draws
		{"a piece no grid draws", put(lastLegend, "  z  printer"), on("  z"), "'z' is in the legend and no grid draws it"},
		{"a region no grid draws", put(lastLegend, "  z  region hall"), on("  z"), "'z' is in the legend and no grid draws it"},
		{"a finish no grid draws", put(lastLegend, "  z  finish area_rug"), on("  z"), "'z' is in the legend and no grid draws it"},
		{"a piece whose one cell is gone", cell(3, 0, 62, '.'), on("  B"), "'B' is in the legend and no grid draws it"},

		// @frame
		{"a @frame naming a panel twice", add(append(side, "@frame columns main:1 side:1 main:2")...), last, `@frame names "main" twice`},
		{"a @frame naming no panel", add("@frame columns main:1 nope:1"), last, `@frame names "nope", which is no panel`},
		{"a @frame leaving a panel out", add(append(side, "@frame columns main:1")...), last, `@frame leaves out panel "side"`},
		{"a @frame weight of 0", add("@frame columns main:0"), last, "a weight from 1 to 9"},
		{"a @frame weight of 10", add("@frame columns main:10"), last, "a weight from 1 to 9"},
		{"a @frame panel with no weight", add("@frame columns main"), last, "a weight from 1 to 9"},
		{"a @frame neither columns nor rows", add("@frame sideways main:1"), last, "@frame takes columns or rows"},
		{"two panels with no @frame", add(side...), on("@layout"), "2 panels need a @frame"},

		// the whole file
		{"a file over 256 KiB", add("# " + strings.Repeat("x", 256<<10)), first, "over 256 KiB"},
		{"a file that is not UTF-8", put(lastLegend, "  \xff  floor"), next(lastLegend, 1), "not UTF-8"},
	} {
		lines := c.edit(strings.Split(plainText(t), "\n"))
		_, err := Parse("plain", []byte(strings.Join(lines, "\n")), worldtest.Office().Pack)
		var le *LineError
		switch {
		case err == nil:
			t.Errorf("%s: parsed", c.name)
		case !errors.As(err, &le):
			t.Errorf("%s: %v is no *LineError", c.name, err)
		case le.Line != c.at(lines) || !strings.Contains(err.Error(), c.want):
			t.Errorf("%s: %v (line %d), want %q on line %d", c.name, err, le.Line, c.want, c.at(lines))
		}
	}
}

func TestAnApronStackedIsTheFirstPanels(t *testing.T) {
	// Stacked, only the first panel the frame names holds the apron: a panel
	// below it may be short, and start with a stretch row.
	side := "@panel side\n@cols  1\n@layer regions\n1  .\n@layer furniture\n1  .\n"
	text := strings.Replace(plainText(t), "@lane lane\n", "@lane lane\n@apron\n", 1) + side + "@frame rows main:1 side:1\n"
	f, err := Parse("plain", []byte(text), worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Apron {
		t.Error("the file has no apron")
	}
}

func TestAPanelMayPlaceWithNoFurnitureLayer(t *testing.T) {
	text := laidText("", "lD.", panelText("main", pad("1", 60), pad("1", 40), drawing{fill{'l', 0, 34, 60, 40}}, "@place D 2 2"))
	f := layoutOf(t, text)
	want := []Place{{Char: 'D', Col: 2, Row: 2, After: 1, Line: strings.Count(text, "\n")}}
	if got := f.Panels[0].Places; !reflect.DeepEqual(got, want) {
		t.Errorf("places %+v, want %+v", got, want)
	}
}

func TestFloorAndBlockedNeedNotBeDrawn(t *testing.T) {
	// floor and blocked floor are the format's own meanings: a file need not
	// use either.
	text := strings.Replace(plainText(t), "  r  finish runner", "  r  finish runner\n  y  blocked\n  z  floor", 1)
	if _, err := Parse("plain", []byte(text), worldtest.Office().Pack); err != nil {
		t.Errorf("a legend with floor and blocked characters no grid draws: %v", err)
	}
}

// TestAPieceTheFloorCannotPlaceIsRefused holds the facing rule to the entries
// the bundled catalog lacks: no decor there has flip_back, so a hand-made one
// stands in.
func TestAPieceTheFloorCannotPlaceIsRefused(t *testing.T) {
	decor := &art.Furniture{Name: "screen"}
	flipping := &art.Furniture{Name: "sofa", Traits: []art.Trait{art.TraitFlipBack}}
	stop := &art.Furniture{Name: "kiosk", DwellMS: [2]int{1000, 0}, HasPiece: true}
	for _, c := range []struct {
		entry  *art.Furniture
		facing art.Facing
		ok     bool
	}{
		{decor, art.South, true},
		{decor, art.North, false},
		{decor, art.West, false},
		{flipping, art.South, true},
		{flipping, art.North, true},
		{flipping, art.East, false},
		{flipping, art.West, false},
		{stop, art.East, true},
		{stop, art.West, true},
	} {
		err := pieceFault(worldtest.Office().Pack, &Meaning{Kind: Piece, Entry: c.entry, Facing: c.facing})
		if (err == nil) != c.ok {
			t.Errorf("%s facing %d: %v, want ok %t", c.entry.Name, c.facing, err, c.ok)
		}
	}
}

func TestParseNeverPanics(t *testing.T) {
	plain := plainText(t)
	for _, c := range []struct{ name, src string }{
		{"empty", ""},
		{"@", "@"},
		{"@layout", "@layout"},
		{"a 300 KiB file", plain + strings.Repeat("# filler\n", 300<<10/9)},
		{"invalid UTF-8", "@layout plain\n\xff\xfe\n@legend\n  \xc3  floor\n"},
		{"a grid of only marks", "@layout plain\n@legend\n  .  floor\n  l  region lane\n@lane lane\n" +
			"@panel main\n@cols  1\n@layer regions\n1\n1\n@layer furniture\n1\n1\n"},
		{"marks and nothing else", "@layout plain\n@panel main\n@cols\n@layer regions\n=\n@layer furniture\nt\n"},
	} {
		mustNotPanic(t, c.name, "plain", c.src)
	}
	for seed := range uint64(500) {
		mustNotPanic(t, fmt.Sprintf("seed %d", seed), "plain", mutate(plain, rng.NewStream(seed)))
	}
	// Parse stops at a text's first error, so a corpus none of whose mutations
	// parse would test only the lines before that error.
	for _, text := range newSyntaxTexts(t) {
		parsed := 0
		for seed := range uint64(500) {
			if mustNotPanic(t, fmt.Sprintf("%s mutated by seed %d", text.name, seed), text.name, mutate(text.src, rng.NewStream(seed))) {
				parsed++
			}
		}
		t.Logf("%d of 500 mutations of %s parse", parsed, text.name)
		if parsed < 5 {
			t.Errorf("only %d of 500 mutations of %s parse", parsed, text.name)
		}
	}
}

// syntaxText is a layout file a never-panic test mutates: its name and text.
type syntaxText struct{ name, src string }

// newSyntax is the directives and legend words the format gained for lifted
// floors, which plain.layout uses none of.
var newSyntax = []string{"@apron", "@place", "@desks", " band", " sort-south", " sorted"}

// newSyntaxTexts is the never-panic tests' second corpus: today's floor 0 at
// 168x116, lifted and written, which uses all of newSyntax (it fails t where
// it does not); the guide's nook; a file that uses each of the format's five
// additions (additionsText); and one that uses each of the second round's
// words (secondRoundText).
func newSyntaxTexts(t *testing.T) []syntaxText {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(168, 116), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("today's floor 0 does not lay out at 168x116")
	}
	written, err := Write("lifted", layout.Lift(s))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range newSyntax {
		if !strings.Contains(written, w) {
			t.Errorf("premise: the written floor uses no %q", w)
		}
	}
	return []syntaxText{
		{"lifted", written}, {"nook", theGuidesFile(t, "nook")}, {"additions", additionsText(t)}, {"second-round", secondRoundText(t)},
	}
}

// mustNotPanic parses src as the file called file, failing the test where
// Parse panics or returns an error that names no line, and reports whether it
// parsed.
func mustNotPanic(t *testing.T, name, file, src string) bool {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: Parse panicked: %v", name, r)
		}
	}()
	_, err := Parse(file, []byte(src), worldtest.Office().Pack)
	var le *LineError
	if err != nil && (!errors.As(err, &le) || le.Line < 1) {
		t.Errorf("%s: %v names no line", name, err)
	}
	return err == nil
}

// flips are what mutate writes over a character: legend characters, marks (a
// tile's cut among them), the format's punctuation (a frame's percent among
// it), whitespace, a wide rune and a byte that is no UTF-8.
var flips = []string{
	"D", "d", "a", "l", "r", "x", ".", "B", "=", "t", "T", "1", "9", "0", "@", "#", ":", "%", "-", " ", "\t", "\r", "λ", "\xff",
}

// mutate is src with one to three random edits drawn from s: a line deleted,
// duplicated or scrambled, or a character flipped.
func mutate(src string, s *rng.Stream) string {
	lines := strings.Split(src, "\n")
	for range 1 + rng.Spread(s.Draw(), 3) {
		i := rng.Spread(s.Draw(), len(lines))
		switch rng.Spread(s.Draw(), 4) {
		case 0:
			lines = append(lines[:i], lines[i+1:]...)
		case 1:
			lines = append(lines[:i+1], lines[i:]...)
		case 2:
			rs := []rune(lines[i])
			for k := len(rs) - 1; k > 0; k-- {
				j := rng.Spread(s.Draw(), k+1)
				rs[k], rs[j] = rs[j], rs[k]
			}
			lines[i] = string(rs)
		default:
			if rs := []rune(lines[i]); len(rs) > 0 {
				k := rng.Spread(s.Draw(), len(rs))
				lines[i] = string(rs[:k]) + flips[rng.Spread(s.Draw(), len(flips))] + string(rs[k+1:])
			}
		}
		if len(lines) == 0 {
			lines = []string{""}
		}
	}
	return strings.Join(lines, "\n")
}
