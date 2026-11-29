package text

import (
	"image"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

var area80 = image.Rect(0, 0, 80, 24)

func lineText(line []CardSpan) string {
	var b strings.Builder
	for _, s := range line {
		b.WriteString(s.Text)
	}
	return b.String()
}

func linesText(c Card) []string {
	out := make([]string, len(c.Lines))
	for i, l := range c.Lines {
		out[i] = lineText(l)
	}
	return out
}

func checkWidths(t *testing.T, c Card) {
	t.Helper()
	for i, l := range c.Lines {
		if n := Cells(lineText(l)); n != c.W {
			t.Errorf("line %d is %d cells, want %d: %q", i, n, c.W, lineText(l))
		}
	}
}

func boxRows() []CardRow {
	th := cardTheme()
	dim := CardSpan{Text: "z", Ink: th.UI.TooltipDim}
	return []CardRow{
		{Part: PartHeading, Left: []CardSpan{{Text: "ab", Ink: th.UI.TooltipTitle, Bold: true}}, Right: &dim},
		{Part: PartRule},
		{Part: PartState, Left: []CardSpan{{Text: "0123456789", Ink: th.UI.TooltipText}}},
	}
}

func plainRow(part CardPart, text string) CardRow {
	return CardRow{Part: part, Left: []CardSpan{{Text: text, Ink: cardTheme().UI.TooltipText}}}
}

// tooltip.rs:505 a_card_lays_its_rows_out_in_padded_cells.
func TestACardLaysItsRowsOutInPaddedCells(t *testing.T) {
	th := cardTheme()
	c := LayCard(boxRows(), CardAnchor{10, 18, 5}, area80, th)
	want := []string{
		strings.Repeat(" ", 20),
		" ab" + strings.Repeat(" ", 15) + "z ",
		" " + strings.Repeat("\u2500", 18) + " ",
		" 0123456789" + strings.Repeat(" ", 9),
		strings.Repeat(" ", 20),
	}
	if c.W != 20 || !slices.Equal(linesText(c), want) {
		t.Fatalf("W %d, lines %q, want %q", c.W, linesText(c), want)
	}
	checkWidths(t, c)
	if c.Bg != th.UI.TooltipBg {
		t.Errorf("Bg %v", c.Bg)
	}
	if ab := c.Lines[1][1]; ab.Text != "ab" || !ab.Bold {
		t.Errorf("the title is %+v", ab)
	}
	if rule := c.Lines[2][1]; rule.Ink != th.UI.TooltipDim {
		t.Errorf("the rule is %+v", rule)
	}
}

// tooltip.rs:642 a_card_is_never_narrower_than_its_minimum.
func TestACardIsNeverNarrowerThanItsMinimum(t *testing.T) {
	c := LayCard([]CardRow{plainRow(PartState, "hi")}, CardAnchor{10, 18, 5}, area80, cardTheme())
	if c.W != 20 {
		t.Errorf("W %d", c.W)
	}
}

func TestACardIsAtMost44CellsWide(t *testing.T) {
	c := LayCard([]CardRow{plainRow(PartPrompt, strings.Repeat("x", 60))}, CardAnchor{10, 18, 5}, area80, cardTheme())
	want := " " + strings.Repeat("x", 41) + "\u2026" + " "
	if c.W != 44 || lineText(c.Lines[1]) != want {
		t.Errorf("W %d, line %q", c.W, lineText(c.Lines[1]))
	}
}

// tooltip.rs:656 a_card_flips_off_the_areas_edges, anchored to the figure.
func TestACardOpensBesideItsFigureAndFlips(t *testing.T) {
	th := cardTheme()
	for _, tc := range []struct {
		name string
		area image.Rectangle
		at   CardAnchor
		want image.Point
		axis string
	}{
		{"right", area80, CardAnchor{10, 18, 5}, image.Pt(19, 5), "xy"},
		{"flipped", area80, CardAnchor{60, 68, 5}, image.Pt(39, 5), "x"},
		{"pressed", image.Rect(0, 0, 30, 24), CardAnchor{10, 18, 5}, image.Pt(10, 5), "x"},
		{"shifted up", area80, CardAnchor{10, 18, 22}, image.Pt(19, 19), "y"},
		{"under the top", image.Rect(0, 3, 80, 24), CardAnchor{10, 18, 1}, image.Pt(19, 3), "y"},
	} {
		c := LayCard(boxRows(), tc.at, tc.area, th)
		if strings.Contains(tc.axis, "x") && c.At.X != tc.want.X || strings.Contains(tc.axis, "y") && c.At.Y != tc.want.Y {
			t.Errorf("%s: At %v, want %v", tc.name, c.At, tc.want)
		}
	}
}

func TestACardShedsRowsInOrder(t *testing.T) {
	order := []CardPart{
		PartHeading, PartRule, PartState, PartDetail, PartUnder, PartTask, PartPrompt, PartMachine,
		PartFolder, PartModel, PartStats,
	}
	names := map[CardPart]string{
		PartHeading: "heading", PartRule: "rule", PartState: "state", PartDetail: "detail", PartUnder: "under",
		PartTask: "task", PartPrompt: "prompt", PartMachine: "machine", PartFolder: "folder", PartModel: "model",
		PartStats: "stats",
	}
	rows := make([]CardRow, 0, len(order)+3)
	for _, p := range order {
		rows = append(rows, plainRow(p, names[p]))
	}
	rows = append(rows, plainRow(PartSubagents, "sub1"), plainRow(PartSubagents, "sub2"), plainRow(PartSubagents, "sub3"))
	// without drops the named rows, in the order they sit on the card.
	without := func(drop ...string) []string {
		var out []string
		for _, p := range order {
			if !slices.Contains(drop, names[p]) {
				out = append(out, names[p])
			}
		}
		return out
	}
	all := without()
	for _, tc := range []struct {
		h    int
		want []string
	}{
		{16, append(slices.Clone(all), "sub1", "sub2", "sub3")},
		{15, all},
		{13, all},
		{12, without("stats")},
		{11, without("stats", "model")},
		{10, without("stats", "model", "folder")},
		{9, without("stats", "model", "folder", "prompt")},
		{8, without("stats", "model", "folder", "prompt", "task")},
		{7, without("stats", "model", "folder", "prompt", "task", "under")},
		{6, without("stats", "model", "folder", "prompt", "task", "under", "machine")},
		{5, without("stats", "model", "folder", "prompt", "task", "under", "machine", "detail")},
		{4, without("stats", "model", "folder", "prompt", "task", "under", "machine", "detail")},
	} {
		c := LayCard(rows, CardAnchor{10, 18, 0}, image.Rect(0, 0, 80, tc.h), cardTheme())
		var got []string
		for _, l := range linesText(c)[1 : len(c.Lines)-1] {
			if strings.Contains(l, "\u2500") {
				got = append(got, "rule")
			} else {
				got = append(got, strings.TrimSpace(l))
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("h %d: kept %q, want %q", tc.h, got, tc.want)
		}
		if tc.h == 4 && c.At.Y != 0 {
			t.Errorf("h 4: At.Y %d", c.At.Y)
		}
	}
}

// A card keeps its side of the figure as its width follows its content: the
// edge next to the figure (or the area's edge) stays in its column.
func TestACardKeepsItsSideAsItsWidthChanges(t *testing.T) {
	th := cardTheme()
	narrow := []CardRow{plainRow(PartState, strings.Repeat("x", 18))} // W 20
	wide := []CardRow{plainRow(PartState, strings.Repeat("x", 32))}   // W 34
	for _, tc := range []struct {
		name string
		area image.Rectangle
		at   CardAnchor
		edge func(Card) int // the column of the edge next to the figure
	}{
		{"right", area80, CardAnchor{10, 18, 5}, func(c Card) int { return c.At.X }},
		{"left", area80, CardAnchor{50, 58, 5}, func(c Card) int { return c.At.X + c.W }},
		{"pressed", image.Rect(0, 0, 40, 24), CardAnchor{10, 30, 5}, func(c Card) int { return c.At.X + c.W }},
	} {
		a := LayCard(narrow, tc.at, tc.area, th)
		b := LayCard(wide, tc.at, tc.area, th)
		if a.W != 20 || b.W != 34 {
			t.Fatalf("%s: widths %d and %d", tc.name, a.W, b.W)
		}
		onRight := func(c Card) bool { return c.At.X >= tc.at.Right }
		if onRight(a) != onRight(b) {
			t.Errorf("%s: the card changed sides: %v w%d, %v w%d", tc.name, a.At, a.W, b.At, b.W)
		}
		if tc.edge(a) != tc.edge(b) {
			t.Errorf("%s: the edge moved from %d to %d", tc.name, tc.edge(a), tc.edge(b))
		}
	}
}

func TestANarrowAreaCutsTheText(t *testing.T) {
	th := cardTheme()
	c := LayCard([]CardRow{plainRow(PartPrompt, strings.Repeat("x", 40))}, CardAnchor{10, 18, 5}, image.Rect(0, 0, 30, 24), th)
	if want := " " + strings.Repeat("x", 27) + "\u2026" + " "; c.W != 30 || lineText(c.Lines[1]) != want {
		t.Errorf("W %d, line %q", c.W, lineText(c.Lines[1]))
	}

	tail := CardSpan{Text: "\u00b7a3f2", Ink: th.UI.TooltipDim}
	head := CardRow{
		Part: PartHeading,
		Left: []CardSpan{
			{Text: "[cc]", Ink: th.UI.TooltipText},
			{Text: " cc\u00b7api-gateway-service-long", Ink: th.UI.TooltipTitle, Bold: true},
		},
		Right: &tail,
	}
	five := plainRow(PartState, "12345")
	c = LayCard([]CardRow{head, five}, CardAnchor{10, 18, 5}, area80, th)
	if got := lineText(c.Lines[1]); got != " [cc] cc\u00b7api-gateway-service-long  \u00b7a3f2 " {
		t.Errorf("wide heading %q", got)
	}
	c = LayCard([]CardRow{head, five}, CardAnchor{10, 18, 5}, image.Rect(0, 0, 20, 24), th)
	if got := lineText(c.Lines[1]); got != " [cc] cc\u00b7ap\u2026  \u00b7a3f2 " {
		t.Errorf("cut heading %q", got)
	}
	if cut := c.Lines[1][2]; !cut.Bold || cut.Text != " cc\u00b7ap" {
		t.Errorf("the cut kept the title's bold: %+v", c.Lines[1])
	}
	checkWidths(t, c)
	for _, rows := range [][]CardRow{{head, five}, {five}} {
		c = LayCard(rows, CardAnchor{10, 18, 5}, image.Rect(0, 0, 15, 24), th)
		if c.W != 20 || c.At.X != 0 {
			t.Errorf("W %d At %v", c.W, c.At)
		}
		checkWidths(t, c)
	}
}

// Review Focus 2: a cut never splits a wide cluster.
func TestAWideClusterIsNeverSplitByACut(t *testing.T) {
	th := cardTheme()
	for _, tc := range []struct{ text, want string }{
		{"a" + strings.Repeat(han, 25), " a" + strings.Repeat(han, 20) + "\u2026" + " "},
		{strings.Repeat(han, 25), " " + strings.Repeat(han, 20) + "\u2026" + "  "},
	} {
		c := LayCard([]CardRow{plainRow(PartPrompt, tc.text)}, CardAnchor{10, 18, 5}, area80, th)
		if got := lineText(c.Lines[1]); got != tc.want {
			t.Errorf("%q cut to %q, want %q", tc.text, got, tc.want)
		}
		checkWidths(t, c)
	}
}

func TestALongPromptIsCutToTheCard(t *testing.T) {
	s := paneSlot()
	// The row is "\u203a " plus the prompt in 42 cells, cut at 41: 39 cells of the
	// prompt stay, and the first Han cluster starts at cell 38 of it, so the cut
	// lands inside it and drops it.
	prompt := strings.Repeat("ab", 19) + strings.Repeat(han, 10) + strings.Repeat("cd", 10) + strings.Repeat("e", 10)
	s.Prompt = &prompt
	th := cardTheme()
	c := LayCard(CardRows(s, officeOf(s), th, cardNow), CardAnchor{10, 18, 0}, image.Rect(0, 0, 80, 40), th)
	if c.W != 44 {
		t.Fatalf("W %d", c.W)
	}
	checkWidths(t, c)
	var line string
	for _, l := range linesText(c) {
		if strings.HasPrefix(l, " \u203a") {
			line = l
		}
	}
	if want := " \u203a " + strings.Repeat("ab", 19) + "\u2026  "; line != want {
		t.Errorf("the prompt line is %q, want %q", line, want)
	}
}

func TestFigureAnchorIgnoresTheBreath(t *testing.T) {
	label := layout.Point{X: 54, Y: 24}
	for _, b := range []image.Rectangle{image.Rect(50, 23, 58, 35), image.Rect(50, 22, 58, 34)} {
		if got := FigureAnchor(b, label); got != (CardAnchor{50, 58, 12}) {
			t.Errorf("%v: %+v", b, got)
		}
	}
}

func TestCardAreaIsTheTextAreaInsideThePicture(t *testing.T) {
	for _, tc := range []struct {
		within     layout.Bounds
		cols, rows int
		want       image.Rectangle
	}{
		{layout.Bounds{W: 65535, H: 65535}, 140, 42, image.Rect(0, 0, 140, 42)},
		{layout.Bounds{X: 3, Y: 5, W: 100, H: 60}, 140, 42, image.Rect(3, 3, 103, 32)},
		{layout.Bounds{W: 65535, H: 65535}, 55, 23, image.Rect(0, 0, 55, 23)},
	} {
		if got := CardArea(tc.within, tc.cols, tc.rows); got != tc.want {
			t.Errorf("%+v: %v, want %v", tc.within, got, tc.want)
		}
	}
}
