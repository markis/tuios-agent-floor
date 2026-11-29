package tui

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// framed is a frame of a cols x rows scene with a badge, a board line and a footer.
func framed(cols, rows int) Frame {
	return Frame{
		Pixels: picture(cols, rows),
		Text: text.Layer{
			Badges: []text.Badge{badge(layout.Point{X: 10, Y: 8}, "cc")},
			Signs:  []text.Run{run(layout.Point{X: 2, Y: 0}, text.Left, ink("tuios-agent-floor"))},
			Within: openArea,
		},
		Footer: []text.Span{{Text: " 3 ", Ink: normal.UI.LabelIdle}, {Text: "[q]uit", Ink: normal.UI.LabelIdle}},
		OK:     true,
	}
}

// A frame that differs from the one on screen only in its text, a badge, a column
// of the board or the footer, reaches the screen; one that differs in nothing is
// not written again.
func TestAFrameThatDiffersOnlyInTextReachesTheScreen(t *testing.T) {
	inner, mt := newTestScreen(t, 30, 6, screenOptions()...)
	rs := &recordingScreen{Screen: inner}
	f := framed(30, 5)
	a := NewApp(rs, func(int, int, time.Time) Frame { return f }, newClock().now)
	a.paint()
	row := func(y int) string { return strings.Join(shown(mt, y, 30), "") }
	if !strings.Contains(row(3), "\u25cfcc") || !strings.HasPrefix(row(0)[len(halfBlock)*2:], "tuios-agent-floor") ||
		!strings.HasPrefix(row(5), " 3 [q]uit ") {
		t.Fatalf("first frame shows %q, %q and %q", row(0), row(3), row(5))
	}
	puts := rs.count("Put")
	a.paint()
	if rs.count("Put") != puts {
		t.Fatal("an unchanged frame was written again")
	}
	for _, tc := range []struct {
		name   string
		change func()
		row    int
		want   string
	}{
		{"a badge", func() { f.Text.Badges[0].Name.Text = "cd" }, 3, "\u25cfcd"},
		{"a board column", func() { f.Text.Signs[0].Spans[0].Text = "boardE" }, 0, "boardE"},
		{"the footer", func() { f.Footer[0].Text = " 4 " }, 5, " 4 [q]uit"},
	} {
		tc.change()
		a.paint()
		if !strings.Contains(row(tc.row), tc.want) {
			t.Errorf("%s changed and row %d shows %q", tc.name, tc.row, row(tc.row))
		}
	}
}

// Pause freezes the time handed to the painter, nothing else: the painter brings
// the scene it has, and what it brings while paused is painted.
func TestAPausedAppPaintsNewScenesAtAFrozenTime(t *testing.T) {
	s, mt := newTestScreen(t, 30, 6, screenOptions()...)
	clk := newClock()
	scene := 1 // what the source has, which the painter reads as it paints
	var times []time.Time
	a := NewApp(s, func(cols, rows int, now time.Time) Frame {
		times = append(times, now)
		f := framed(cols, rows)
		f.Text.Badges[0].Name.Text = "agent" + strconv.Itoa(scene)
		f.Footer = []text.Span{{Text: " " + strconv.Itoa(scene) + " "}}
		return f
	}, clk.now)
	a.paint()
	if _, err := a.handleKey(context.Background(), tcell.NewEventKey(tcell.KeyRune, "p", tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	frozen := clk.now()
	clk.advance(time.Hour)
	scene = 2
	a.paint()
	if !times[len(times)-1].Equal(frozen) {
		t.Errorf("the painter saw %v while paused, want %v", times[len(times)-1], frozen)
	}
	if row := strings.Join(shown(mt, 3, 30), ""); !strings.Contains(row, "agent2") {
		t.Errorf("paused, the new scene's badge is not shown: %q", row)
	}
	if row := strings.Join(shown(mt, 5, 30), ""); !strings.HasPrefix(row, " 2 ") {
		t.Errorf("paused, the new scene's footer is not shown: %q", row)
	}
	if _, err := a.handleKey(context.Background(), tcell.NewEventKey(tcell.KeyRune, "p", tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	a.paint()
	if !times[len(times)-1].Equal(clk.now()) {
		t.Errorf("resumed, the painter saw %v, want %v", times[len(times)-1], clk.now())
	}
}

// Text aimed at the footer row or past it is cut at the scene's last row: the
// footer row holds the footer alone.
func TestTextNeverReachesTheFooterRow(t *testing.T) {
	s, _ := newTestScreen(t, 30, 6, screenOptions()...)
	f := framed(30, 5)
	f.Footer = nil
	f.Text = text.Layer{
		Badges: []text.Badge{badge(layout.Point{X: 10, Y: 12}, "below"), badge(layout.Point{X: 20, Y: 13}, "under")},
		Signs: []text.Run{
			run(layout.Point{X: 0, Y: 10}, text.Left, ink("footer row")),
			run(layout.Point{X: 0, Y: 20}, text.Left, ink("far below")),
			run(layout.Point{X: 0, Y: 9}, text.Left, ink("last row")),
		},
		Within: openArea,
	}
	a := NewApp(s, func(int, int, time.Time) Frame { return f }, newClock().now)
	a.paint()
	if got := strings.Join(cells(s, 4, 0, 8), ""); got != "last row" {
		t.Errorf("the scene's last row reads %q", got)
	}
	for x := range 30 {
		if str, st, _ := s.Get(x, 5); str != " " || st != tcell.StyleDefault {
			t.Fatalf("footer cell %d holds %q in %v", x, str, st)
		}
	}
	f.Footer = []text.Span{{Text: " 0 ", Ink: normal.UI.LabelIdle}}
	a.paint()
	if got := strings.Join(cells(s, 5, 0, 30), ""); got != " 0 "+strings.Repeat(" ", 27) {
		t.Errorf("the footer row reads %q", got)
	}
}

// The footer row is the terminal's own background, as the reference's: its spans
// set their ink alone, and the rest of the row is blank.
func TestTheFooterRowHasTheTerminalsOwnBackground(t *testing.T) {
	s, _ := newTestScreen(t, 60, 30, screenOptions()...)
	ink := pix.RGB{R: 160, G: 160, B: 160}
	a := NewApp(s, func(c, r int, _ time.Time) Frame {
		return Frame{Pixels: pix.NewBuffer(c, r*2, pix.RGB{R: 200, G: 200, B: 200}), Footer: []text.Span{{Text: " 5 ", Ink: ink}}, OK: true}
	}, time.Now)
	a.paint()
	for x := range 60 {
		str, st, _ := s.Get(x, 29)
		if st.GetBackground() != color.Default {
			t.Fatalf("footer cell %d has background %v", x, st.GetBackground())
		}
		if x == 1 && (str != "5" || fg(st) != ink) {
			t.Errorf("footer cell 1 holds %q in %v", str, fg(st))
		}
	}
}

// Footer spans are set from the row's first cell, cut at its last by whole
// clusters: a wide one that would cross the edge leaves the cell blank.
func TestTheFooterIsCutAtTheEdgeByWholeClusters(t *testing.T) {
	s, _ := newTestScreen(t, 6, 13, screenOptions()...)
	a := NewApp(s, func(c, r int, _ time.Time) Frame {
		return Frame{Pixels: picture(c, r), Footer: []text.Span{{Text: "ab"}, {Text: "\u0007c\u6f22"}, {Text: "\u6f22x"}}, OK: true}
	}, time.Now)
	a.paint()
	if got := strings.Join(cells(s, 12, 0, 6), "|"); got != "a|b|c|\u6f22| | " {
		t.Errorf("footer reads %s", got)
	}
}
