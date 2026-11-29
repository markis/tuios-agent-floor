package tui

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/world/worldtest"

	"github.com/gdamore/tcell/v3"
)

// The card of the lit agent: which one, where it sits, what a press under it does, and how it is written.

// paneAt is an idle pane at desk of the ground floor with a prompt and a model.
func paneAt(key string, desk int) *agent.Slot {
	s := idleAt(key, 0, desk)
	s.Cwd = "/home/u/" + key
	s.Label = agent.Label{Text: agent.JoinLabel("cc", key), Provenance: agent.ProvCwdDerived}
	s.Prompt = new("fix the flaky test")
	s.Model = new("opus")
	s.StateStartedAt = t0.Add(-4 * time.Minute)
	return s
}

// cardText is the text of each line of c.
func cardText(c *text.Card) []string {
	out := make([]string, len(c.Lines))
	for i, l := range c.Lines {
		var b strings.Builder
		for _, sp := range l {
			b.WriteString(sp.Text)
		}
		out[i] = b.String()
	}
	return out
}

// inCard reports whether cell p lies in the box of c.
func inCard(c *text.Card, p image.Point) bool {
	return p.In(image.Rectangle{Min: c.At, Max: c.At.Add(image.Pt(c.W, len(c.Lines)))})
}

func paintOf(o *Office, at time.Time) Frame { return o.Paint(testCols, testRows, at) }

func TestTheLitAgentHasACard(t *testing.T) {
	scn := threeAtDesks()
	for _, key := range []string{"a", "b", "c"} {
		s := scn.Agents[idOf(key)]
		s.Cwd, s.Prompt = "/home/u/"+key, new("fix the flaky test")
	}
	o := liveOffice(t, showing(&scn))
	if f := paintOf(o, t0); f.Text.Card != nil {
		t.Fatal("a card with nothing lit")
	}
	heading := func(f Frame) string {
		t.Helper()
		if f.Text.Card == nil {
			t.Fatal("no card")
		}
		return cardText(f.Text.Card)[1]
	}
	tail := func(key string) string { return text.SuffixOf(idOf(key)).Tail() + " " }
	paintOf(o, t0)
	o.Pick(PickNext)
	// the first pick of the floor is b, at desk 0
	if got := heading(paintOf(o, t0)); !strings.HasSuffix(got, tail("b")) {
		t.Errorf("picked heading %q, want it to end %q", got, tail("b"))
	}
	c := cellOver(t, o, idOf("a"))
	o.Point(c.X, c.Y, false)
	if got := heading(paintOf(o, t0)); !strings.HasSuffix(got, tail("a")) {
		t.Errorf("hovered heading %q, want it to end %q", got, tail("a"))
	}
	o.Point(0, 0, false)
	if got := heading(paintOf(o, t0)); !strings.HasSuffix(got, tail("b")) {
		t.Errorf("heading after the pointer left %q, want it to end %q", got, tail("b"))
	}
	o.Pick(PickClear)
	if f := paintOf(o, t0); f.Text.Card != nil {
		t.Error("a card after the pick was cleared")
	}
}

func TestAHoveredCardAndAPickedOneSitTogether(t *testing.T) {
	scn := officeOf(paneAt("a", 2), paneAt("b", 0), paneAt("c", 1))
	o := liveOffice(t, showing(&scn))
	paintOf(o, t0)
	o.Pick(PickNext)
	p := paintOf(o, t0).Text.Card.Clone()
	c := cellOver(t, o, idOf("b"))
	o.Point(c.X, c.Y, false)
	h := paintOf(o, t0).Text.Card
	if p == nil || h == nil || p.At != h.At || !p.Equal(h) {
		t.Errorf("picked card %+v, hovered card %+v", p, h)
	}
}

// placementOf is id's placement in the last frame.
func placementOf(t *testing.T, o *Office, id agent.ID) figure.Placement {
	t.Helper()
	for _, p := range o.hit.Placements {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("%v is not on the floor", id)
	return figure.Placement{}
}

func TestTheCardSitsBesideItsFigure(t *testing.T) {
	scn := officeOf(paneAt("a", 0), paneAt("b", 1))
	o := liveOffice(t, showing(&scn))
	paintOf(o, t0)
	o.Pick(PickNext)
	f := paintOf(o, t0)
	id := idOf("a")
	if o.picked != id {
		t.Fatalf("premise: a is picked, got %v", o.picked)
	}
	c := f.Text.Card
	if c == nil {
		t.Fatal("no card")
	}
	p := placementOf(t, o, id)
	r := o.e.FigureBounds(p)
	if c.At.X != r.Max.X+1 || c.At.Y != p.LabelAnchor.Y/2 {
		t.Errorf("card at %v, want (%d,%d)", c.At, r.Max.X+1, p.LabelAnchor.Y/2)
	}
	for y := r.Min.Y / 2; y <= (r.Max.Y-1)/2; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if inCard(c, image.Pt(x, y)) {
				t.Fatalf("the card covers the figure's cell (%d,%d)", x, y)
			}
		}
	}
	b := badgeOf(&f.Text, id)
	col, row, n := text.LineAt(b.At, text.Over, text.Cells(text.BadgeMarker)+text.Cells(b.Name.Glyphs()), f.Text.Within)
	for x := col; x < col+n; x++ {
		if inCard(c, image.Pt(x, row)) {
			t.Fatalf("the card covers the badge's cell (%d,%d)", x, row)
		}
	}
}

func TestTheCardFollowsAWalker(t *testing.T) {
	leaver := paneAt("leaver", 0)
	leaver.ExitingAt = new(t0)
	scn := officeOf(leaver)
	o := liveOffice(t, showing(&scn))
	o.m = clock.Full
	paintOf(o, t0.Add(time.Second))
	o.Pick(PickNext)
	var ats []image.Point
	for i := 1; i <= 12; i++ {
		f := paintOf(o, t0.Add(time.Duration(i)*500*time.Millisecond))
		if len(o.hit.Placements) == 0 || f.Text.Card == nil {
			continue
		}
		c := f.Text.Card
		p := o.hit.Placements[0]
		r := o.e.FigureBounds(p)
		if c.At.X != r.Max.X+1 && c.At.X+c.W != r.Min.X-1 {
			t.Errorf("frame %d: card at %v wide %d, figure columns [%d,%d)", i, c.At, c.W, r.Min.X, r.Max.X)
		}
		if want := text.FigureAnchor(r, p.LabelAnchor).Head; c.At.Y != want && c.At.Y+len(c.Lines) <= testRows {
			t.Errorf("frame %d: card row %d, want %d", i, c.At.Y, want)
		}
		ats = append(ats, c.At)
	}
	if len(ats) < 2 || !slices.ContainsFunc(ats, func(a image.Point) bool { return a != ats[0] }) {
		t.Errorf("the card never moved over %d frames: %v", len(ats), ats)
	}
}

func TestTheCardFollowsTheNewestScene(t *testing.T) {
	scn := officeOf(paneAt("a", 2), paneAt("b", 0))
	o := liveOffice(t, showing(&scn))
	paintOf(o, t0)
	o.Pick(PickNext)
	paintOf(o, t0)
	b := paneAt("b", 0)
	b.Prompt = new("ship it")
	scn = officeOf(paneAt("a", 2), b)
	c := paintOf(o, t0).Text.Card
	if c == nil {
		t.Fatal("no card")
	}
	want := " \u203a ship it" + strings.Repeat(" ", c.W-len(" \u203a ship it")+2)
	if !slices.Contains(cardText(c), want) {
		t.Errorf("card %q lacks %q", cardText(c), want)
	}
}

func TestAGoneAgentDropsItsCard(t *testing.T) {
	scn := officeOf(paneAt("a", 2), paneAt("b", 0))
	o := liveOffice(t, showing(&scn))
	paintOf(o, t0)
	o.Pick(PickNext)
	if paintOf(o, t0).Text.Card == nil {
		t.Fatal("premise: b has a card")
	}
	scn = officeOf(paneAt("a", 2))
	if c := paintOf(o, t0).Text.Card; c != nil {
		t.Errorf("a card for an agent that is gone: %q", cardText(c))
	}
}

func TestTheCardIsTheSameUnderStillAndFull(t *testing.T) {
	scn := officeOf(paneAt("a", 2), paneAt("b", 0), paneAt("c", 1))
	cards := make([]*text.Card, 0, 2)
	for _, m := range []clock.Motion{clock.Still, clock.Full} {
		o := liveOffice(t, showing(&scn))
		o.m = m
		paintOf(o, t0)
		o.Pick(PickNext)
		cards = append(cards, paintOf(o, t0).Text.Card)
	}
	if cards[0] == nil || !cards[0].Equal(cards[1]) {
		t.Errorf("Still's card %+v, Full's %+v", cards[0], cards[1])
	}
}

func TestAPressUnderTheCardGoesToTheFigure(t *testing.T) {
	scn := officeOf(paneAt("a", 0), paneAt("b", 1))
	var went []agent.ID
	o := liveOffice(t, goer(&scn, &went))
	paintOf(o, t0)
	o.Pick(PickNext)
	c := paintOf(o, t0).Text.Card
	if o.picked != idOf("a") || c == nil {
		t.Fatalf("premise: a picked with a card, got %v, %v", o.picked, c)
	}
	covered := 0
	for _, key := range []string{"a", "b"} {
		cell := cellOver(t, o, idOf(key))
		if !inCard(c, cell) {
			if key == "b" {
				t.Fatal("premise: b's figure lies under a's card")
			}
			continue
		}
		covered++
		went = nil
		o.Point(cell.X, cell.Y, true)
		if !slices.Equal(went, []agent.ID{idOf(key)}) {
			t.Errorf("a press under the card at %v goes to %v, want %v", cell, went, idOf(key))
		}
		paintOf(o, t0)
	}
	if covered == 0 {
		t.Fatal("no figure under the card")
	}
}

func TestAPressOnAFigureUnderItsOwnCardGoesToIt(t *testing.T) {
	a := paneAt("a", 0)
	a.Prompt = new(strings.Repeat("word ", 12)[:60])
	scn := officeOf(a)
	var went []agent.ID
	o := liveOffice(t, goer(&scn, &went))
	need := Need(worldtest.Office().Pack, "")
	cols, rows := need.X, need.Y-FooterRows
	o.Paint(cols, rows, t0)
	o.Pick(PickNext)
	c := o.Paint(cols, rows, t0).Text.Card
	if c == nil || c.W != 44 {
		t.Fatalf("premise: a 44-wide card, got %+v", c)
	}
	cell := cellOver(t, o, a.ID)
	if !inCard(c, cell) {
		t.Fatalf("premise: the card at %v wide %d holds %v", c.At, c.W, cell)
	}
	o.Point(cell.X, cell.Y, true)
	if !slices.Equal(went, []agent.ID{a.ID}) {
		t.Errorf("a press there goes to %v, want a", went)
	}
}

// cardOf is a w x h card on the theme's background: a blank line, then the title in bold, then blanks.
func cardOf(at image.Point, w, h int) *text.Card {
	blank := []text.CardSpan{{Text: strings.Repeat(" ", w), Ink: normal.UI.TooltipText}}
	c := &text.Card{At: at, W: w, Bg: normal.UI.TooltipBg}
	for i := range h {
		line := blank
		if i == 1 {
			line = []text.CardSpan{
				{Text: " ", Ink: normal.UI.TooltipText},
				{Text: "TITLE", Ink: normal.UI.TooltipTitle, Bold: true},
				{Text: strings.Repeat(" ", w-6), Ink: normal.UI.TooltipText},
			}
		}
		c.Lines = append(c.Lines, line)
	}
	return c
}

func TestTheCardIsWrittenLastAndFilled(t *testing.T) {
	at := layout.Point{X: 20, Y: 8}
	ink := normal.UI.TooltipText
	l := text.Layer{
		Badges:  []text.Badge{badge(at, "badgebadge")},
		Bubbles: []text.Run{{At: layout.Point{X: 12, Y: 8}, Align: text.Left, Spans: []text.Span{{Text: "bubble", Ink: ink}}}},
		Signs:   []text.Run{{At: layout.Point{X: 12, Y: 10}, Align: text.Left, Spans: []text.Span{{Text: "sign", Ink: ink}}}},
		Card:    cardOf(image.Pt(10, 3), 20, 4),
		Within:  openArea,
	}
	s, _ := overPicture(t, 40, 10, &l)
	for y := 3; y < 7; y++ {
		for x := 10; x < 30; x++ {
			str, st, _ := s.Get(x, y)
			if rgbOf(st.GetBackground()) != normal.UI.TooltipBg {
				t.Errorf("cell (%d,%d) has background %v", x, y, rgbOf(st.GetBackground()))
			}
			if want := l.Card.Lines[y-3][0].Text[:1]; y != 4 && str != want {
				t.Errorf("cell (%d,%d) shows %q, want the card's blank", x, y, str)
			}
		}
	}
	if got := strings.Join(cells(s, 4, 11, 5), ""); got != "TITLE" {
		t.Fatalf("the title reads %q", got)
	}
	for x := 11; x < 16; x++ {
		if _, st, _ := s.Get(x, 4); st.GetAttributes()&tcell.AttrBold == 0 {
			t.Errorf("title cell %d is not bold", x)
		}
	}
}

func TestACardIsCutAtThePanesEdges(t *testing.T) {
	const cols, rows = 30, 10
	l := text.Layer{Card: cardOf(image.Pt(cols-5, rows-2), 20, 6), Within: openArea}
	s, _ := overPicture(t, cols, rows, &l)
	for _, p := range written(s) {
		if p.X >= cols || p.Y >= rows {
			t.Errorf("a cell written at %v", p)
		}
	}
	for x := range cols {
		if _, st, _ := s.Get(x, rows); rgbOf(st.GetBackground()) == normal.UI.TooltipBg {
			t.Errorf("the footer row has the card's background at %d", x)
		}
	}
	for y := rows - 2; y < rows; y++ {
		for x := cols - 5; x < cols; x++ {
			if _, st, _ := s.Get(x, y); rgbOf(st.GetBackground()) != normal.UI.TooltipBg {
				t.Errorf("visible card cell (%d,%d) has background %v", x, y, rgbOf(st.GetBackground()))
			}
		}
	}
}

func TestNothingUnsafeReachesTheCard(t *testing.T) {
	s := paneAt("x", 0)
	s.Prompt = new("a\x1b[2Jb\u202ec")
	s.Cwd = "/x/\x07y"
	s.State = agent.RunningActivity(&agent.ToolUse{
		Detail: new("Bash"), Kind: agent.ToolKindFromDisplay("Bash"), Target: new("go\ttest"),
	})
	scn := officeOf(s)
	o := liveOffice(t, showing(&scn))
	paintOf(o, t0)
	o.Pick(PickNext)
	f := paintOf(o, t0)
	if f.Text.Card == nil {
		t.Fatal("no card")
	}
	scr, _ := newTestScreen(t, testCols, testRows+FooterRows, screenOptions()...)
	Flush(scr, f.Pixels, testRows)
	paintText(scr, &f.Text, f.Pixels, testCols, testRows)
	n := 0
	for _, p := range written(scr) {
		str, _, _ := scr.Get(p.X, p.Y)
		for _, r := range str {
			n++
			if neverShown(r) {
				t.Errorf("cell %v holds %U", p, r)
			}
		}
	}
	if n == 0 {
		t.Error("nothing written")
	}
}
