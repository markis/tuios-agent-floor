package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/world/worldtest"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// openArea is the text area of an office no chrome covers.
var openArea = layout.Bounds{W: 65535, H: 65535}

var (
	normal = worldtest.Variant("normal")
	wall   = pix.RGB{R: 90, G: 80, B: 70}
	ground = pix.RGB{R: 30, G: 40, B: 50}
)

// picture is a cols x 2*rows buffer whose top pixel of each cell is wall and whose
// bottom one is ground, so a cell's half-block is told apart from both.
func picture(cols, rows int) *pix.Buffer {
	buf := pix.NewBuffer(cols, 2*rows, wall)
	for y := 1; y < 2*rows; y += 2 {
		for x := range cols {
			buf.Put(x, y, ground)
		}
	}
	return buf
}

// overPicture paints l over the picture of a cols x rows scene on a screen with a
// footer row below it, and shows it.
func overPicture(t *testing.T, cols, rows int, l *text.Layer) (tcell.Screen, vt.MockTerm) {
	t.Helper()
	s, mt := newTestScreen(t, cols, rows+FooterRows, screenOptions()...)
	px := picture(cols, rows)
	Flush(s, px, rows)
	paintText(s, l, px, cols, rows)
	s.Show()
	return s, mt
}

// onBlank paints l alone on a blank cols x rows scene: every cell it writes differs
// from a blank one.
func onBlank(t *testing.T, cols, rows int, l *text.Layer) tcell.Screen {
	t.Helper()
	s, _ := newTestScreen(t, cols, rows, screenOptions()...)
	paintText(s, l, picture(cols, rows), cols, rows)
	return s
}

// written is every cell of s that is not blank, row by row, a wide cluster's
// second cell too.
func written(s tcell.Screen) []layout.Point {
	var out []layout.Point
	cols, rows := s.Size()
	for y := range rows {
		for x := 0; x < cols; x++ {
			if str, st, w := s.Get(x, y); str != " " || st != tcell.StyleDefault {
				for i := range w {
					out = append(out, layout.Point{X: x + i, Y: y})
				}
				x += w - 1
			}
		}
	}
	return out
}

// cells is the cells from x0 on of row y, a cell's string each.
func cells(s tcell.Screen, y, x0, n int) []string {
	out := make([]string, n)
	for i := range n {
		out[i], _, _ = s.Get(x0+i, y)
	}
	return out
}

// shown is the row y of what the terminal shows, the cell a wide cluster covers
// left out.
func shown(mt vt.MockTerm, y, cols int) []string {
	var out []string
	for x := 0; x < cols; x++ {
		c := mt.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)})
		if c.C == "" {
			c.C = " "
		}
		out = append(out, c.C)
		if c.W > 1 {
			x += c.W - 1
		}
	}
	return out
}

func badge(at layout.Point, name string) text.Badge {
	return text.Badge{
		Agent: 1, At: at, Marker: normal.Source.ClaudeCode,
		Name: text.Span{Text: name, Ink: normal.UI.LabelIdle}, Plate: normal.UI.TooltipBg,
	}
}

func run(at layout.Point, align text.Align, spans ...text.Span) text.Run {
	return text.Run{At: at, Align: align, Spans: spans}
}

func ink(s string) text.Span { return text.Span{Text: s, Ink: normal.UI.TooltipDim} }

func plated(r text.Run, c pix.RGB) text.Run { r.Plate = &c; return r }

func fg(st tcell.Style) pix.RGB { return rgbOf(st.GetForeground()) }

// The one width rule is the cells a line takes on the terminal, one grapheme
// cluster at a time. Each of the reference's strings takes the cells the reference
// counts; tcell's buffer takes each cluster the text layer writes whole, in the
// cells Clusters gives it; and the terminal, tcell's own emulator, draws them in
// those cells, so the cell after them is where it was counted.
func TestEveryWidthIsTheCellsTheBufferWrites(t *testing.T) {
	reference := []struct {
		text  string
		cells int
	}{
		{"[q]uit", 6},
		{"\u6f22\u5b57", 4},
		{"a\u0301", 1},
		{"\u2764\ufe0f", 2},
		{"\U0001f469\u200d\U0001f4bb", 2},
		{"\u0644\u0627", 2},
		{"cc\u00b7\U0001f99e", 5},
		{"a\u0007b", 2},
		{"\uff76\uff9e", 2},
		{"\uff8a\uff9f", 2},
		{"\uff9e", 1},
	}
	extra := []string{
		"\u200dab", "\u202eab\u202c", "a\u200bb", "\ufe0f", "e\u0301\u0301", "\uff76\uff9e\uff9ex", "\u25cf\u25b2\u25b3\u25bc\u25bd\u26a0",
	}
	texts := make([]string, 0, len(extra)+len(reference))
	texts = append(texts, extra...)
	for _, tc := range reference {
		if n := text.Cells(tc.text); n != tc.cells {
			t.Errorf("Cells(%q) = %d, the reference counts %d", tc.text, n, tc.cells)
		}
		texts = append(texts, tc.text)
	}
	for _, str := range texts {
		s, mt := newTestScreen(t, 20, 1, screenOptions()...)
		x := 0
		for c, n := range text.Clusters(str) {
			left, w := s.Put(x, 0, c, tcell.StyleDefault)
			if _, _, held := s.Get(x, 0); left != "" || w != n || held != n {
				t.Errorf("%q: cluster %q of %d cells is written in %d, held in %d, %q left", str, c, n, w, held, left)
			}
			x += w
		}
		s.Put(x, 0, "|", tcell.StyleDefault)
		s.Show()
		if after := mt.GetCell(vt.Coord{X: vt.Col(x)}).C; after != "|" {
			t.Errorf("%q: the terminal draws it in other cells than %d, which holds %q", str, x, after)
		}
	}
}

// A halfwidth sound mark in a badge's name is drawn in the cell it is counted in,
// so every cell after the badge stays in place on the terminal.
func TestASoundMarkInABadgeLeavesTheCellsAfterItInPlace(t *testing.T) {
	for _, name := range []string{"\uff76\uff9e", "\uff8a\uff9f", "a\uff9e\uff9f"} {
		f := Frame{
			Pixels: picture(12, 1),
			Text:   text.Layer{Badges: []text.Badge{badge(layout.Point{X: 3, Y: 2}, name)}, Within: openArea},
			OK:     true,
		}
		s, mt := newTestScreen(t, 12, 2, screenOptions()...)
		NewApp(s, func(int, int, time.Time) Frame { return f }, newClock().now).paint()
		w := 1 + text.Cells(name)
		for x := 3 - w/2 + w; x < 12; x++ {
			if got, want := mt.GetCell(vt.Coord{X: vt.Col(x)}).C, cells(s, 0, x, 1)[0]; got != want {
				t.Errorf("badge %q: the terminal shows %q at column %d, the cell holds %q", name, got, x, want)
			}
		}
	}
}

// The board's lines land on the neon sign's interior, a cell row each: the brand
// leading L1, the mood on L2, the context on L3. The lines are the reference test's
// own (its star and gateway chip are not ours); the board's model is Task 11's.
func TestTheBoardRunsLandOnTheSignsInterior(t *testing.T) {
	office, ok := layout.Compute(worldtest.Office().Pack, layout.Full(120, 88), nil, 0)
	if !ok {
		t.Fatal("120x88 does not lay out")
	}
	board := office.Board()
	line := func(n int) layout.Point { return layout.Point{X: board.X, Y: board.Y + n*layout.CellRows} }
	lamp := func(i text.Icon, c pix.RGB) text.Span { return text.Span{Icon: i, Ink: c} }
	brand := run(line(0), text.Left, text.Span{Text: "tuios-agent-floor", Ink: normal.UI.NeonBrand})
	brand.Bold = true
	l := text.Layer{
		Signs: []text.Run{
			brand,
			run(line(1), text.Left,
				lamp(text.Alert, normal.UI.LabelRequiresAction), ink("1 req"), ink("  "),
				lamp(text.Running, normal.UI.LabelRunning), ink("2 run"), ink("  "),
				lamp(text.Idle, normal.UI.LabelIdle), ink("1 idle")),
			run(line(2), text.Left, ink("up <1m")),
		},
		Within: office.TextArea(),
	}
	s, _ := overPicture(t, 120, 44, &l)
	row := func(n int) string { return strings.Join(cells(s, board.Y/2+n, board.X, board.W), "") }
	if l1 := row(0); !strings.HasPrefix(l1, "tuios-agent-floor") {
		t.Errorf("the brand does not lead L1: %q", l1)
	}
	if l2 := row(1); !strings.HasPrefix(l2, "\u25b21 req  \u25cf2 run  \u25cb1 idle") {
		t.Errorf("the mood is not L2: %q", l2)
	}
	if l3 := row(2); !strings.HasPrefix(l3, "up <1m") {
		t.Errorf("the context is not L3: %q", l3)
	}
}

// World text paints in exactly the cells LineAt gives its line: a badge centers on
// its anchor in the cell row LabelGap rows over it, whichever row its anchor falls
// on, and every sign, the padded indicator too, in its own.
func TestWorldTextPaintsWhereLineAtPutsIt(t *testing.T) {
	for _, tc := range []struct{ y, row int }{{9, 3}, {10, 4}} {
		const w = 1 + 7 // the marker and the name
		l := text.Layer{Badges: []text.Badge{badge(layout.Point{X: 40, Y: tc.y}, "cc\u00b7repo")}, Within: openArea}
		var want []layout.Point
		for x := 40 - w/2; x < 40-w/2+w; x++ {
			want = append(want, layout.Point{X: x, Y: tc.row})
		}
		if got := written(onBlank(t, 120, 44, &l)); !slices.Equal(got, want) {
			t.Errorf("a badge at y %d writes %v, want %v", tc.y, got, want)
		}
	}
	indicator := plated(run(layout.Point{X: 60, Y: 30}, text.Center,
		text.Span{Icon: text.Up}, ink(" F2 "), text.Span{Icon: text.NoDown}), normal.UI.TooltipBg)
	indicator.Bold = true
	for _, r := range []text.Run{
		run(layout.Point{X: 2, Y: 2}, text.Left, ink("tuios-agent-floor")),
		run(layout.Point{X: 2, Y: 4}, text.Left, text.Span{Icon: text.Running}, ink("4 run")),
		run(layout.Point{X: 30, Y: 3}, text.Right, ink("up 2h5m")),
		run(layout.Point{X: 70, Y: 41}, text.Over, ink("a wide \u6f22 one")),
		indicator,
	} {
		width := 0
		for _, sp := range r.Spans {
			width += text.Cells(sp.Glyphs())
		}
		if r.Plate != nil {
			width += 2
		}
		col, row, n := text.LineAt(r.At, r.Align, width, openArea)
		var want []layout.Point
		for x := col; x < col+n; x++ {
			want = append(want, layout.Point{X: x, Y: row})
		}
		l := text.Layer{Signs: []text.Run{r}, Within: openArea}
		if got := written(onBlank(t, 120, 44, &l)); !slices.Equal(got, want) {
			t.Errorf("%q writes %v, want %v", r.Spans, got, want)
		}
	}
}

// The floor indicator centers on its anchor by display columns, not bytes, padded a
// cell each side on its plate, bold.
func TestTheIndicatorCentresByDisplayColumnsOnItsPlate(t *testing.T) {
	at := layout.Point{X: 28, Y: 8}
	r := plated(run(at, text.Center,
		text.Span{Icon: text.NoUp, Ink: normal.UI.TooltipDim},
		text.Span{Text: " F1 ", Ink: normal.UI.NeonBrand},
		text.Span{Icon: text.NoDown, Ink: normal.UI.TooltipDim}), normal.UI.TooltipBg)
	r.Bold = true
	l := text.Layer{Signs: []text.Run{r}, Within: openArea}
	s, _ := overPicture(t, 80, 30, &l)
	var on []int
	for x := range 80 {
		if _, st, _ := s.Get(x, at.Y/2); rgbOf(st.GetBackground()) == normal.UI.TooltipBg {
			on = append(on, x)
		}
	}
	padded := " \u25b3 F1 \u25bd "
	if len(on) != text.Cells(padded) || on[0] != at.X-len(on)/2 {
		t.Fatalf("plate on columns %v, want %d from %d", on, text.Cells(padded), at.X-text.Cells(padded)/2)
	}
	if got := strings.Join(cells(s, at.Y/2, on[0], len(on)), ""); got != padded {
		t.Errorf("indicator reads %q, want %q", got, padded)
	}
	for _, x := range on[1 : len(on)-1] {
		if _, st, _ := s.Get(x, at.Y/2); st.GetAttributes()&tcell.AttrBold == 0 {
			t.Errorf("indicator cell %d is not bold", x)
		}
	}
}

// A badge sits on its plate: every cell of its text takes the plate's color as its
// background; its marker in the marker's ink, its name in the name's, not bold.
func TestABadgeSitsOnItsPlate(t *testing.T) {
	b := badge(layout.Point{X: 20, Y: 8}, "cc\u00b7repo")
	b.Plate = pix.RGB{R: 1, G: 2, B: 3}
	l := text.Layer{Badges: []text.Badge{b}, Within: openArea}
	s, _ := overPicture(t, 40, 10, &l)
	const left, row = 20 - 8/2, 3
	if got := strings.Join(cells(s, row, left, 8), ""); got != "\u25cfcc\u00b7repo" {
		t.Fatalf("badge reads %q", got)
	}
	for x := left; x < left+8; x++ {
		_, st, _ := s.Get(x, row)
		if rgbOf(st.GetBackground()) != b.Plate || st.GetAttributes()&tcell.AttrBold != 0 {
			t.Errorf("badge cell %d: background %v, bold %v", x, rgbOf(st.GetBackground()), st.GetAttributes()&tcell.AttrBold != 0)
		}
	}
	for _, x := range []int{left - 1, left + 8} {
		if str, _, _ := s.Get(x, row); str != halfBlock {
			t.Errorf("cell %d beside the badge holds %q", x, str)
		}
	}
}

// A badge's text centers on its anchor, the sprite's top-center.
func TestABadgeCentresItsTextOnTheAnchor(t *testing.T) {
	anchor := layout.Point{X: 20, Y: 8}
	l := text.Layer{Badges: []text.Badge{badge(anchor, "abcdefgh")}, Within: openArea}
	got := written(onBlank(t, 40, 10, &l))
	if width := 1 + 8; len(got) == 0 || got[0] != (layout.Point{X: anchor.X - width/2, Y: 3}) {
		t.Fatalf("badge starts at %v", got)
	}
}

// The badge paints the inks it is given: the marker in the source's hue, the name
// in its state's tone, in every one of them.
func TestABadgePaintsTheModelsInk(t *testing.T) {
	for _, inks := range [][2]pix.RGB{
		{normal.Source.ClaudeCode, normal.UI.LabelRunning},
		{normal.Source.Opencode, normal.UI.LabelRequiresAction},
		{normal.Source.ClaudeCode, normal.UI.LabelIdle},
		{normal.Source.Opencode, normal.UI.LabelExiting},
	} {
		b := badge(layout.Point{X: 20, Y: 8}, "cc\u00b7repo")
		b.Marker, b.Name.Ink = inks[0], inks[1]
		l := text.Layer{Badges: []text.Badge{b}, Within: openArea}
		s, _ := overPicture(t, 40, 10, &l)
		_, marker, _ := s.Get(16, 3)
		_, name, _ := s.Get(20, 3)
		if fg(marker) != inks[0] || fg(name) != inks[1] {
			t.Errorf("marker %v and name %v, want %v and %v", fg(marker), fg(name), inks[0], inks[1])
		}
	}
}

// Board text has no plate: each cell keeps its background, the bottom pixel of its
// half-block, and takes the run's ink; the brand is bold, the rest not.
func TestBoardTextKeepsEachCellsBackground(t *testing.T) {
	brand := run(layout.Point{X: 2, Y: 2}, text.Left, text.Span{Text: "pix", Ink: normal.UI.NeonBrand})
	brand.Bold = true
	l := text.Layer{Signs: []text.Run{brand, run(layout.Point{X: 2, Y: 4}, text.Left, ink("up"))}, Within: openArea}
	s, _ := overPicture(t, 20, 6, &l)
	for _, tc := range []struct {
		x, y int
		str  string
		ink  pix.RGB
		bold bool
	}{{2, 1, "p", normal.UI.NeonBrand, true}, {4, 1, "x", normal.UI.NeonBrand, true}, {3, 2, "p", normal.UI.TooltipDim, false}} {
		str, st, _ := s.Get(tc.x, tc.y)
		if str != tc.str || fg(st) != tc.ink || rgbOf(st.GetBackground()) != ground || (st.GetAttributes()&tcell.AttrBold != 0) != tc.bold {
			t.Errorf("cell (%d, %d): %q in %v on %v, bold %v",
				tc.x, tc.y, str, fg(st), rgbOf(st.GetBackground()), st.GetAttributes()&tcell.AttrBold != 0)
		}
	}
}

// A wide cluster takes two cells on the terminal and the next starts after it.
func TestAWideClusterTakesTwoCells(t *testing.T) {
	l := text.Layer{Signs: []text.Run{run(layout.Point{}, text.Left, ink("a\u6f22b"))}, Within: openArea}
	_, mt := overPicture(t, 5, 1, &l)
	if got := strings.Join(shown(mt, 0, 5), "|"); got != "a|\u6f22|b|"+halfBlock {
		t.Fatalf("row shows %s", got)
	}
}

// A wide cluster that would cross the scene's right edge is dropped, and its cell
// keeps the picture; so is one at the last column of a wider terminal's scene.
func TestAWideCharacterAtTheLastColumnIsDropped(t *testing.T) {
	l := text.Layer{Signs: []text.Run{run(layout.Point{X: 1}, text.Left, ink("a\u6f22"))}, Within: openArea}
	s, mt := overPicture(t, 3, 1, &l)
	if got := strings.Join(shown(mt, 0, 3), "|"); got != halfBlock+"|a|"+halfBlock {
		t.Fatalf("row shows %s", got)
	}
	if _, st, _ := s.Get(2, 0); fg(st) != wall || rgbOf(st.GetBackground()) != ground {
		t.Errorf("the last cell is not the picture's: %v on %v", fg(st), rgbOf(st.GetBackground()))
	}
	// The cut is the scene's, not the line's: a narrow cluster after it is not set
	// in the cell left.
	l.Signs[0] = run(layout.Point{X: 1}, text.Left, ink("a\u6f22b"))
	if _, mt := overPicture(t, 3, 1, &l); strings.Join(shown(mt, 0, 3), "|") != halfBlock+"|a|"+halfBlock {
		t.Errorf("a cluster after the dropped one was set: %s", strings.Join(shown(mt, 0, 3), "|"))
	}
}

// What would land off the scene lands nowhere: below its last row, past its last
// column, or a line nothing of which is kept.
func TestWritesOffTheSceneLandNowhere(t *testing.T) {
	l := text.Layer{
		Badges: []text.Badge{badge(layout.Point{X: 5, Y: 30}, "far")},
		Signs:  []text.Run{run(layout.Point{X: 40, Y: 2}, text.Left, ink("right")), run(layout.Point{X: 3, Y: 12}, text.Left, ink("down"))},
		Within: openArea,
	}
	s, _ := overPicture(t, 20, 6, &l)
	for y := range 6 + FooterRows {
		for x := range 20 {
			if str, _, _ := s.Get(x, y); (y < 6) != (str == halfBlock) || (y >= 6 && str != " ") {
				t.Errorf("cell (%d, %d) holds %q", x, y, str)
			}
		}
	}
}

// Nothing that is not display-safe reaches a cell: a control character, a bidi
// control or a joiner left in front take no cell and the letters around them are
// set side by side; right-to-left letters are set in reading order, a cell each.
func TestNothingUnsafeReachesACell(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"a control character", "a\u0007b\u001b[2Jc", []string{"a", "b", "[", "2", "J", "c"}},
		{"a joiner first", "\u200dab", []string{"a", "b"}},
		{"an override", "\u202eab\u202c", []string{"a", "b"}},
		{"right to left", "\u0644\u0627", []string{"\u0644", "\u0627"}},
	} {
		l := text.Layer{Signs: []text.Run{run(layout.Point{X: 1, Y: 2}, text.Left, ink(tc.text))}, Within: openArea}
		s, _ := overPicture(t, 12, 3, &l)
		got := cells(s, 1, 1, len(tc.want)+1)
		if strings.Join(got[:len(tc.want)], "|") != strings.Join(tc.want, "|") || got[len(tc.want)] != halfBlock {
			t.Errorf("%s: row reads %q, want %q then the picture", tc.name, got, tc.want)
		}
		for x := range 12 {
			for y := range 3 {
				if str, _, _ := s.Get(x, y); strings.ContainsFunc(str, neverShown) {
					t.Errorf("%s: cell (%d, %d) holds %q", tc.name, x, y, str)
				}
			}
		}
	}
}

// neverShown reports whether r is one of the characters the test above writes
// that must never reach a cell: a control, an override or a joiner.
func neverShown(r rune) bool { return r < ' ' || (r >= 0x202a && r <= 0x202e) || r == 0x200d }

// Badges paint in order, a later one over an earlier one whole: where the later one
// starts on the second cell of an earlier wide cluster, that cluster goes and its
// first cell shows the picture again.
func TestABadgeOverAnother(t *testing.T) {
	l := text.Layer{Badges: []text.Badge{badge(layout.Point{X: 10, Y: 8}, "aaaa"), badge(layout.Point{X: 12, Y: 8}, "bb")}, Within: openArea}
	_, mt := overPicture(t, 20, 6, &l)
	if got := strings.Join(shown(mt, 3, 20)[7:15], "|"); got != halfBlock+"|\u25cf|a|a|\u25cf|b|b|"+halfBlock {
		t.Errorf("narrow badges show %s", got)
	}
	l.Badges = []text.Badge{badge(layout.Point{X: 10, Y: 8}, "\u6f22"), badge(layout.Point{X: 12, Y: 8}, "b")}
	s, mt := overPicture(t, 20, 6, &l)
	if got := strings.Join(shown(mt, 3, 20)[8:14], "|"); got != halfBlock+"|\u25cf|"+halfBlock+"|\u25cf|b|"+halfBlock {
		t.Errorf("a badge over a wide name shows %s", got)
	}
	if _, st, _ := s.Get(10, 3); fg(st) != wall || rgbOf(st.GetBackground()) != ground {
		t.Errorf("the uncovered cell is not the picture's: %v on %v", fg(st), rgbOf(st.GetBackground()))
	}
	// A later narrow cluster on the first cell of a wide one leaves its second to the
	// picture.
	l.Badges = []text.Badge{badge(layout.Point{X: 10, Y: 8}, "\u6f22"), badge(layout.Point{X: 10, Y: 8}, "")}
	_, mt = overPicture(t, 20, 6, &l)
	if got := strings.Join(shown(mt, 3, 20)[8:13], "|"); got != halfBlock+"|\u25cf|\u25cf|"+halfBlock+"|"+halfBlock {
		t.Errorf("a marker on a wide name's first cell shows %s", got)
	}
	// So does a sign over a sign, at the scene's first column too.
	l = text.Layer{
		Signs:  []text.Run{run(layout.Point{}, text.Left, ink("\u6f22")), run(layout.Point{X: 1}, text.Left, ink("b"))},
		Within: openArea,
	}
	_, mt = overPicture(t, 4, 2, &l)
	if got := strings.Join(shown(mt, 0, 4), "|"); got != halfBlock+"|b|"+halfBlock+"|"+halfBlock {
		t.Errorf("a sign over a wide one at the first column shows %s", got)
	}
}

// Text lands only on cells the picture covers: a painter's buffer smaller than its
// area leaves the cells past it unwritten, so no text could linger there.
func TestTextKeepsToThePicture(t *testing.T) {
	s, _ := newTestScreen(t, 20, 6, screenOptions()...)
	l := text.Layer{
		Signs:  []text.Run{run(layout.Point{X: 8}, text.Left, ink("abcd")), run(layout.Point{Y: 6}, text.Left, ink("low"))},
		Within: openArea,
	}
	paintText(s, &l, picture(10, 2), 20, 6)
	if got := written(s); !slices.Equal(got, []layout.Point{{X: 8}, {X: 9}}) {
		t.Errorf("text written to %v, want the two cells left of the picture's edge", got)
	}
}

// A run wider than the screen is cut at the scene's edge by whole clusters, and no
// text is written past a terminal's painted area however large it says it is.
func TestARunWiderThanTheScreenIsCutAtItsEdge(t *testing.T) {
	long := strings.Repeat("abcdefghij", 3)
	l := text.Layer{Signs: []text.Run{run(layout.Point{X: 0, Y: 4}, text.Left, ink(long))}, Within: openArea}
	s, _ := overPicture(t, 20, 4, &l)
	if got := strings.Join(cells(s, 2, 0, 20), ""); got != long[:20] {
		t.Errorf("row reads %q", got)
	}

	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	huge := &cellRecorder{Screen: inner, cols: 2000, rows: 500}
	wide := text.Layer{
		Signs: []text.Run{
			run(layout.Point{X: 900, Y: 20}, text.Left, ink(strings.Repeat("x", 300))),
			run(layout.Point{Y: 900}, text.Left, ink("below")),
		},
		Within: openArea,
	}
	a := NewApp(huge, func(cols, rows int, _ time.Time) Frame {
		return Frame{Pixels: pix.NewBuffer(cols, 2*rows, wall), Text: wide, OK: true}
	}, newClock().now)
	a.paint()
	if huge.maxX != 999 || huge.maxY != 399 {
		t.Errorf("cells written out to column %d, row %d, want 999 and 399", huge.maxX, huge.maxY)
	}
}

// display/text.rs:254-263 text_paint_order: the badges, then the bubbles, then the
// signs. A bubble on a badge's own cells shows its text there, a sign on the
// bubble's shows the sign's.
func TestBubblesAreWrittenBetweenBadgesAndSigns(t *testing.T) {
	at := layout.Point{X: 20, Y: 10}
	bubble := plated(run(at, text.Over, text.Span{Text: "hello", Ink: normal.UI.TooltipText}), normal.UI.TooltipBg)
	sign := run(at, text.Over, text.Span{Text: "SS", Ink: normal.UI.TooltipDim})
	l := text.Layer{
		Badges:  []text.Badge{badge(at, "wider-name")},
		Bubbles: []text.Run{bubble},
		Within:  openArea,
	}
	col, row, n := text.LineAt(at, text.Over, 7, openArea)
	s, _ := overPicture(t, 40, 8, &l)
	if got := strings.Join(cells(s, row, col, n), ""); got != " hello " {
		t.Errorf("the bubble over the badge shows %q", got)
	}
	if got := strings.Join(cells(s, row, col+n, 2), ""); got != "me" {
		t.Errorf("the badge past the bubble shows %q, want its name's tail", got)
	}
	l.Signs = []text.Run{sign}
	s, _ = overPicture(t, 40, 8, &l)
	scol, _, sn := text.LineAt(at, text.Over, 2, openArea)
	if got := strings.Join(cells(s, row, scol, sn), ""); got != "SS" {
		t.Errorf("the sign over the bubble shows %q", got)
	}
	if got := strings.Join(cells(s, row, col, n), ""); !strings.HasPrefix(got, " h") || !strings.HasSuffix(got, "lo ") {
		t.Errorf("the bubble beside the sign shows %q", got)
	}
}
