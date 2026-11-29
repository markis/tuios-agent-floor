package tui

import (
	"fmt"
	"image"
	"slices"
	"unicode/utf8"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"

	"github.com/gdamore/tcell/v3"
)

// noticeLines is the message shown when the terminal is smaller than need
// (the smallest whole terminal, footer included). cols and rows are the
// terminal's size. A terminal too narrow for the long line gets the short wording.
func noticeLines(cols, rows int, need image.Point) []string {
	long := fmt.Sprintf("needs %dx%d, this is %dx%d", need.X, need.Y, cols, rows)
	if utf8.RuneCountInString(long) <= cols {
		return []string{"terminal too small", long}
	}
	return []string{"too small", fmt.Sprintf("%dx%d min", need.X, need.Y)}
}

// shownNotice is a too-small frame as the App painted it.
type shownNotice struct {
	lines      []string
	cols, rows int
	ink        pix.RGB
	footer     []text.Span
}

func (n *shownNotice) sameAs(o *shownNotice) bool {
	return slices.Equal(n.lines, o.lines) && n.cols == o.cols && n.rows == o.rows && n.ink == o.ink && slices.Equal(n.footer, o.footer)
}

// paintTooSmall paints f, the frame of a cols x termRows terminal too small for an
// office, of which w x h cells are painted: its footer on row h-1, then the notice
// over the blank office, last, as the reference's footer-only frame. The notice
// names the terminal's own size and is centered on its width, from halfway down to
// the footer row: on a terminal taller than the painted part, the footer is not on
// its last row.
func (a *App) paintTooSmall(f *Frame, cols, termRows, w, h int) {
	n := &shownNotice{lines: noticeLines(cols, termRows, f.Need), cols: cols, rows: termRows, ink: f.NoticeInk, footer: f.Footer}
	if a.notice != nil && a.notice.sameAs(n) {
		return
	}
	a.s.Clear()
	paintFooter(a.s, f.Footer, w, h)
	paintNotice(a.s, n.lines, n.ink, cols, (h-FooterRows)/2, h-FooterRows)
	a.s.Show()
	n.footer = slices.Clone(n.footer)
	a.last = nil
	a.notice = n
}

// paintNotice writes lines in ink, one a row from row top down, each centered on a
// row cols wide. A line wider than that, or on the footer row or under it, is left
// out: the footer stays whole.
func paintNotice(s tcell.Screen, lines []string, ink pix.RGB, cols, top, footerRow int) {
	st := tcell.StyleDefault.Foreground(rgbColor(ink))
	for i, line := range lines {
		width, y := utf8.RuneCountInString(line), top+i
		if width > cols || y >= footerRow {
			continue
		}
		x := (cols - width) / 2
		for _, r := range line {
			s.Put(x, y, string(r), st)
			x++
		}
	}
}
