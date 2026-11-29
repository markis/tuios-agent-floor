package tui

import (
	"fmt"
	"image"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/world/worldtest"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func TestNoticeLines(t *testing.T) {
	cases := []struct {
		name       string
		cols, rows int
		need       image.Point
		want       []string
	}{
		{"full", 60, 20, image.Pt(120, 30), []string{"terminal too small", "needs 120x30, this is 60x20"}},
		{"short", 12, 5, image.Pt(120, 30), []string{"too small", "120x30 min"}},
		// The long line, 26 cells, fits 26 columns and not 25.
		{"just full", 26, 5, image.Pt(120, 30), []string{"terminal too small", "needs 120x30, this is 26x5"}},
		{"just short", 25, 5, image.Pt(120, 30), []string{"too small", "120x30 min"}},
	}
	for _, c := range cases {
		if got := noticeLines(c.cols, c.rows, c.need); !slices.Equal(got, c.want) {
			t.Errorf("%s: noticeLines = %q, want %q", c.name, got, c.want)
		}
	}
}

// smallFooter is a footer of two inks.
var smallFooter = []text.Span{{Text: " 2 ", Ink: normal.UI.LabelIdle}, {Text: "[q]uit", Ink: normal.UI.LabelWarn}}

// tooSmall paints the frame of a terminal too small for an office of 120x30, with
// smallFooter and the notice in tooltip_dim.
func tooSmall(int, int, time.Time) Frame {
	return Frame{Need: image.Pt(120, 30), Footer: smallFooter, NoticeInk: normal.UI.TooltipDim}
}

// rowOf is row y of s, cols cells wide.
func rowOf(s tcell.Screen, y, cols int) string { return strings.Join(cells(s, y, 0, cols), "") }

// rowsAre checks every row of a cols x rows s: those in want read as it says,
// the others blank.
func rowsAre(t *testing.T, what string, s tcell.Screen, cols, rows int, want map[int]string) {
	t.Helper()
	for y := range rows {
		w, ok := want[y]
		if !ok {
			w = strings.Repeat(" ", cols)
		}
		if got := rowOf(s, y, cols); got != w {
			t.Errorf("%s: row %d reads %q, want %q", what, y, got, w)
		}
	}
}

// centered is line on a row cols wide, as the notice centers it.
func centered(line string, cols int) string {
	left := (cols - len(line)) / 2
	return strings.Repeat(" ", left) + line + strings.Repeat(" ", cols-left-len(line))
}

// A terminal too small for an office keeps its footer, and the notice is written
// over the blank office in tooltip_dim, each line centered, from row (rows-1)/2.
func TestATooSmallFrameKeepsItsFooterUnderTheNotice(t *testing.T) {
	s, _ := newTestScreen(t, 60, 21, screenOptions()...)
	NewApp(s, tooSmall, newClock().now).paint()
	rowsAre(t, "60x21", s, 60, 21, map[int]string{
		10: strings.Repeat(" ", 21) + "terminal too small" + strings.Repeat(" ", 21),
		11: strings.Repeat(" ", 16) + "needs 120x30, this is 60x21" + strings.Repeat(" ", 17),
		20: " 2 [q]uit" + strings.Repeat(" ", 51),
	})
	for _, at := range []image.Point{{21, 10}, {38, 10}, {16, 11}, {42, 11}} {
		if _, st, _ := s.Get(at.X, at.Y); fg(st) != normal.UI.TooltipDim || st.GetBackground() != color.Default {
			t.Errorf("notice cell %v is in %v on %v, want %v on the terminal's own", at, fg(st), st.GetBackground(), normal.UI.TooltipDim)
		}
	}
	if _, st, _ := s.Get(1, 20); fg(st) != normal.UI.LabelIdle {
		t.Errorf("the footer's count is in %v", fg(st))
	}
	if _, st, _ := s.Get(3, 20); fg(st) != normal.UI.LabelWarn {
		t.Errorf("the footer's keys are in %v", fg(st))
	}
}

// The notice never covers the footer row and never runs off the screen: a line on
// the footer row, below it, or wider than the screen is left out.
func TestTheNoticeKeepsOffTheFooterRowAndOffTheEdges(t *testing.T) {
	head, footer := centered("terminal too small", 60), " 2 [q]uit"+strings.Repeat(" ", 51)
	for _, tc := range []struct {
		cols, rows int
		want       map[int]string
	}{
		{60, 4, map[int]string{1: head, 2: centered("needs 120x30, this is 60x4", 60), 3: footer}},
		{60, 3, map[int]string{1: head, 2: footer}},
		{60, 2, map[int]string{0: head, 1: footer}},
		{60, 1, map[int]string{0: footer}},
		{9, 10, map[int]string{4: "too small", 9: " 2 [q]uit"}},
		{8, 10, map[int]string{9: " 2 [q]ui"}},
	} {
		s, _ := newTestScreen(t, tc.cols, tc.rows, screenOptions()...)
		NewApp(s, tooSmall, newClock().now).paint()
		rowsAre(t, fmt.Sprintf("%dx%d", tc.cols, tc.rows), s, tc.cols, tc.rows, tc.want)
	}
}

// rowWriter reports its own size and keeps what is written on each row.
type rowWriter struct {
	tcell.Screen
	cols, rows int
	written    map[int]string
}

func (r *rowWriter) Size() (int, int) { return r.cols, r.rows } //nolint:gocritic // tcell.Screen's signature

func (r *rowWriter) Put(x, y int, str string, st tcell.Style) (string, int) { //nolint:gocritic // tcell.Screen's signature
	if str != " " {
		r.written[y] += str
	}
	return r.Screen.Put(x, y, str, st)
}

// On a terminal taller than the painted part, the notice stands between its top
// and the footer, which is on the painted part's last row, not on the terminal's.
func TestATallTerminalsNoticeStandsOverItsFooter(t *testing.T) {
	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	s := &rowWriter{Screen: inner, cols: 40, rows: 900, written: map[int]string{}}
	NewApp(s, tooSmall, newClock().now).paint()
	if want := map[int]string{199: "terminaltoosmall", 200: "needs120x30,thisis40x900", 399: "2[q]uit"}; !maps.Equal(s.written, want) {
		t.Errorf("rows written %v, want %v", s.written, want)
	}
}

// A too-small frame is written again when its footer or its ink changes, and only
// then.
func TestATooSmallFrameIsWrittenAgainOnlyWhenItChanges(t *testing.T) {
	inner, _ := newTestScreen(t, 40, 12, screenOptions()...)
	rs := &recordingScreen{Screen: inner}
	f := tooSmall(0, 0, time.Time{})
	f.Footer = slices.Clone(smallFooter)
	a := NewApp(rs, func(int, int, time.Time) Frame { return f }, newClock().now)
	a.paint()
	puts := rs.count("Put")
	a.paint()
	if rs.count("Put") != puts {
		t.Fatal("an unchanged notice was written again")
	}
	f.Footer[0].Text = " 3 "
	a.paint()
	if got := rowOf(inner, 11, 40); got != " 3 [q]uit"+strings.Repeat(" ", 31) {
		t.Errorf("the changed footer reads %q", got)
	}
	f.NoticeInk = normal.UI.LabelWarn
	a.paint()
	if _, st, _ := inner.Get(11, 5); fg(st) != normal.UI.LabelWarn {
		t.Errorf("the notice is in %v after its ink changed", fg(st))
	}
}

// Once an office fits again, it takes the notice's place, footer and all.
func TestTheOfficeTakesTheNoticesPlace(t *testing.T) {
	s, _ := newTestScreen(t, 60, 21, screenOptions()...)
	small := true
	a := NewApp(s, func(c, r int, now time.Time) Frame {
		if small {
			return tooSmall(c, r, now)
		}
		return Frame{Pixels: picture(c, r), Footer: []text.Span{{Text: " 4 "}}, OK: true}
	}, newClock().now)
	a.paint()
	small = false
	a.paint()
	if got := rowOf(s, 10, 60); got != strings.Repeat(halfBlock, 60) {
		t.Errorf("the office's row 10 reads %q", got)
	}
	if got := rowOf(s, 20, 60); got != " 4 "+strings.Repeat(" ", 57) {
		t.Errorf("the footer reads %q", got)
	}
}

// t0 is the instant the office ports draw at.
var t0 = time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

// footed is the office of an empty floor with the footer of the ground floor of
// office, with the App's keys.
func footed(t *testing.T, office *agent.Scene) Painter {
	t.Helper()
	paint := testPainter(t, normal, clock.Still)
	return func(cols, rows int, now time.Time) Frame {
		f := paint(cols, rows, now)
		f.Footer = scene.FooterOf(&scene.Input{Theme: normal, Agents: office}, cols, "", FooterKeys, FooterShortKeys, FooterAlertKeys)
		return f
	}
}

// onScreen paints p's frame on a cols x rows terminal.
func onScreen(t *testing.T, p Painter, cols, rows int) tcell.Screen {
	t.Helper()
	s, _ := newTestScreen(t, cols, rows, screenOptions()...)
	NewApp(s, p, func() time.Time { return t0 }).paint()
	return s
}

// idleAt is an idle agent at desk index of floor fl.
func idleAt(key string, fl, index int) *agent.Slot {
	return &agent.Slot{
		ID: agent.FromParts("claude-code", key), Source: "claude-code", State: agent.IdleActivity(),
		CreatedAt: t0, Desk: &agent.FloorDesk{Floor: fl, Index: index},
	}
}

// officeOf holds slots, sixteen desks a floor.
func officeOf(slots ...*agent.Slot) *agent.Scene {
	s := agent.UniformScene(16)
	for _, sl := range slots {
		s.Agents[sl.ID] = sl
	}
	return s
}

// The footer of the ground floor of two names its floor and the building's count.
func TestFooterShowsFloorIndicatorOnMultiFloor(t *testing.T) {
	s := onScreen(t, footed(t, officeOf(idleAt("n0", 0, 0), idleAt("n1", 1, 0))), 120, 40)
	if got, want := rowOf(s, 39, 120), " 1/2 · ○1 I "+strings.Repeat(" ", 62)+" F1/2 [↑↓] [tab]pick [enter]go [p]ause [q]uit "; got != want {
		t.Errorf("the footer reads\n%q, want\n%q", got, want)
	}
}

func TestFooterShowsAgentCount(t *testing.T) {
	edit := "Edit"
	typist := idleAt("f0", 0, 0)
	typist.State = agent.RunningActivity(&agent.ToolUse{Detail: &edit, Kind: agent.ToolKindFromDisplay(edit)})
	s := onScreen(t, footed(t, officeOf(typist, idleAt("f1", 0, 1), idleAt("f2", 0, 2))), 140, 44)
	keys := " [tab]pick [enter]go [p]ause [q]uit "
	if got, want := rowOf(s, 43, 140), " 3 · ●1 R · ○2 I · Edit×1 "+strings.Repeat(" ", 98-20)+keys; got != want {
		t.Errorf("the footer reads\n%q, want\n%q", got, want)
	}
}

func TestTooSmallTerminalReturnsNoLayoutNoPanic(t *testing.T) {
	p := footed(t, officeOf(idleAt("sm", 0, 0)))
	if f := p(15, 8-FooterRows, t0); f.OK || f.Pixels != nil {
		t.Errorf("15x8 is drawn: ok %v", f.OK)
	}
	onScreen(t, p, 15, 8)
}

// A refusal says why: the wide form names both sizes, and a terminal too narrow
// for it is still told what it needs. The footer stays under it.
func TestATerminalUnderTheLayoutMinimumSaysWhyItIsNotDrawing(t *testing.T) {
	need := Need(worldtest.Office().Pack, "")
	p := footed(t, officeOf(idleAt("sm", 0, 0)))
	long := fmt.Sprintf("needs %dx%d, this is %dx%d", need.X, need.Y, need.X, need.Y-1)
	short := fmt.Sprintf("%dx%d min", need.X, need.Y)
	for _, tc := range []struct {
		cols, rows int
		lines      [2]string
		footer     string
	}{
		{need.X, need.Y - 1, [2]string{"terminal too small", long}, " 1 · ○1 I " + strings.Repeat(" ", need.X-46) + FooterKeys},
		{15, 8, [2]string{"too small", short}, strings.Repeat(" ", 7) + " [q]uit "},
	} {
		s := onScreen(t, p, tc.cols, tc.rows)
		top := (tc.rows - 1) / 2
		rowsAre(t, fmt.Sprintf("%dx%d", tc.cols, tc.rows), s, tc.cols, tc.rows, map[int]string{
			top: centered(tc.lines[0], tc.cols), top + 1: centered(tc.lines[1], tc.cols), tc.rows - 1: tc.footer,
		})
	}
}

// sizeNamed is the first size a cols x rows s names, read as the notice writes it.
func sizeNamed(s tcell.Screen, cols, rows int) (image.Point, bool) {
	var named image.Point
	for y := range rows {
		for word := range strings.FieldsSeq(rowOf(s, y, cols)) {
			if n, _ := fmt.Sscanf(strings.TrimSuffix(word, ","), "%dx%d", &named.X, &named.Y); n == 2 {
				return named, true
			}
		}
	}
	return image.Point{}, false
}

// The size the notice names lays out an office with a desk, and one row or one
// column less does not.
func TestTheSizeTheTooSmallNoticeNamesIsOneThatSeatsSomeone(t *testing.T) {
	need := Need(worldtest.Office().Pack, "")
	p := footed(t, officeOf(idleAt("sm", 0, 0)))
	named, ok := sizeNamed(onScreen(t, p, need.X, need.Y-1), need.X, need.Y-1)
	if !ok {
		t.Fatal("the notice names no size")
	}
	if f := p(named.X, named.Y-FooterRows, t0); !f.OK {
		t.Fatalf("the notice asks for %v, which is not drawn", named)
	}
	l, ok := blueprint.Scene(worldtest.Office().Pack, "", layout.Full(named.X, (named.Y-FooterRows)*2), 0, nil)
	if !ok || len(l.HomeDesks) == 0 {
		t.Errorf("the notice asks for %v, which seats nobody", named)
	}
	for _, short := range []image.Point{{named.X, named.Y - 1}, {named.X - 1, named.Y}} {
		if f := p(short.X, short.Y-FooterRows, t0); f.OK {
			t.Errorf("%v, a row or a column under what the notice asks, is drawn", short)
		}
	}
}

// The notice names the size the chosen layout needs, blueprint.MinSize's in
// cells: at it the layout's office is drawn, and a row or a column less it is
// not. The office drawn, and the desks it seats, are that layout's.
func TestTheTooSmallNoticeNamesTheChosenLayoutsSize(t *testing.T) {
	pane, ok := blueprint.MinSize(worldtest.Office().Pack, "open-floor")
	if !ok {
		t.Fatal("blueprint.MinSize(open-floor) is none")
	}
	least := pane.Size
	need := image.Pt(max(least.W, 20), max((least.H+1)/2, 12)+FooterRows)
	if got := Need(worldtest.Office().Pack, "open-floor"); got != need {
		t.Errorf("Need(open-floor) = %v; want %v, the cells of its %v", got, need, least)
	}
	if need == Need(worldtest.Office().Pack, "") {
		t.Fatalf("premise: open-floor needs what the office with no layout chosen does, %v", need)
	}
	o := liveOffice(t, Live{Layout: "open-floor"})
	for _, short := range []image.Point{{need.X, need.Y - 1}, {need.X - 1, need.Y}} {
		if f := o.Paint(short.X, short.Y-FooterRows, t0); f.OK || f.Need != need {
			t.Errorf("%v: drawn %v, the notice names %v; want not drawn and %v", short, f.OK, f.Need, need)
		}
	}
	if f := o.Paint(need.X, need.Y-FooterRows, t0); !f.OK {
		t.Errorf("exactly %v is not drawn", need)
	}
	open := o.Paint(168, 58, t0)
	none := liveOffice(t, Live{}).Paint(168, 58, t0)
	if !open.OK || !none.OK || slices.Equal(open.Pixels.Pix(), none.Pixels.Pix()) {
		t.Errorf("open-floor at 168x59: drawn %v, and the office with no layout chosen %v; want two offices", open.OK, none.OK)
	}
	boot, want := liveOffice(t, Live{Layout: "open-floor"}).Boot(168, 59), Capacities(worldtest.Office().Pack, 168, 59, 0, "open-floor")
	if boot != want || boot == Capacities(worldtest.Office().Pack, 168, 59, 0, "") {
		t.Errorf("open-floor at 168x59 seats %v; want %v, not the office with no layout chosen's", boot, want)
	}
}

// An office whose live chooses no layout is laid out by its theme's
// (World.Layout): it needs, draws and seats what that layout does. One that
// chooses a layout is laid out by it.
func TestTheThemesLayoutIsTheOfficesWhereNoneIsChosen(t *testing.T) {
	open := *worldtest.Office()
	open.Layout = "open-floor"
	theirs := NewOffice(&open, normal, clock.Still, Live{})
	chosen := liveOffice(t, Live{Layout: "open-floor"})
	if theirs.need != chosen.need || theirs.need == liveOffice(t, Live{}).need {
		t.Errorf("a theme of open-floor needs %v; want %v, open-floor's, not the office's", theirs.need, chosen.need)
	}
	a, b := theirs.Paint(168, 58, t0), chosen.Paint(168, 58, t0)
	if !a.OK || !b.OK || !slices.Equal(a.Pixels.Pix(), b.Pixels.Pix()) {
		t.Errorf("a theme of open-floor at 168x59: drawn %v, open-floor chosen %v; want the same office", a.OK, b.OK)
	}
	if got, want := theirs.Boot(168, 59), chosen.Boot(168, 59); got != want {
		t.Errorf("a theme of open-floor seats %v; want open-floor's %v", got, want)
	}
	over := NewOffice(&open, normal, clock.Still, Live{Layout: "office"})
	if over.need != liveOffice(t, Live{}).need {
		t.Errorf("layout office over a theme of open-floor needs %v; want the office's", over.need)
	}
}

func TestATerminalThatFitsShowsNoTooSmallNotice(t *testing.T) {
	p := footed(t, officeOf(idleAt("ok", 0, 0)))
	if f := p(100, 40-FooterRows, t0); !f.OK {
		t.Fatal("100x40 is not drawn")
	}
	s := onScreen(t, p, 100, 40)
	for y := range 40 {
		if row := rowOf(s, y, 100); strings.Contains(row, "too small") {
			t.Errorf("row %d of a terminal that fits reads %q", y, row)
		}
	}
}

// Wide enough for a scene but under the layout's width, the frame is refused, and
// the footer is all that is drawn under the notice.
func TestLayoutComputeNoneBailsToFooterOnly(t *testing.T) {
	need := Need(worldtest.Office().Pack, "")
	p := footed(t, officeOf(idleAt("lc", 0, 0)))
	if f := p(28, 40-FooterRows, t0); f.OK {
		t.Fatal("28x40 is drawn")
	}
	rowsAre(t, "28x40", onScreen(t, p, 28, 40), 28, 40, map[int]string{
		19: centered("terminal too small", 28),
		20: centered(fmt.Sprintf("needs %dx%d, this is 28x40", need.X, need.Y), 28),
		39: " 1 · ○1 I " + "  " + " [p]ause [q]uit ",
	})
}
