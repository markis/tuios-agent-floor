package tui

import (
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/text"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// piece is a stretch of a line in one style.
type piece struct {
	text  string
	style tcell.Style
}

// paintText sets l over the half-blocks of the scene, the cols x rows cells at the
// screen's top-left that pixels shows: the badges, the later over the earlier, then
// the bubbles, then the signs over them. Each line lands in the cells text.LineAt gives it and is cut
// at the scene's edge, so no text reaches the footer row or a cell the picture does
// not cover.
func paintText(s tcell.Screen, l *text.Layer, pixels *pix.Buffer, cols, rows int) {
	w := textWriter{s: s, pixels: pixels, cols: min(cols, pixels.W()), rows: min(rows, pixels.H()/2)}
	for i := range l.Badges {
		w.line(badgeLine(&l.Badges[i]), l.Badges[i].At, text.Over, l.Within)
	}
	for i := range l.Bubbles {
		w.line(runLine(&l.Bubbles[i]), l.Bubbles[i].At, l.Bubbles[i].Align, l.Within)
	}
	for i := range l.Signs {
		w.line(runLine(&l.Signs[i]), l.Signs[i].At, l.Signs[i].Align, l.Within)
	}
}

// badgeLine is b as a terminal writes it: its marker then its name, in their inks
// on its plate.
func badgeLine(b *text.Badge) []piece {
	plate := tcell.StyleDefault.Background(rgbColor(b.Plate))
	return []piece{
		{text.BadgeMarker, plate.Foreground(rgbColor(b.Marker))},
		{b.Name.Glyphs(), plate.Foreground(rgbColor(b.Name.Ink))},
	}
}

// runLine is r as a terminal writes it: its spans in their inks, padded a cell each
// side on its plate if it has one. With none, each cell keeps its background, the
// bottom pixel of its half-block.
func runLine(r *text.Run) []piece {
	base := tcell.StyleDefault.Background(color.None)
	if r.Plate != nil {
		base = base.Background(rgbColor(*r.Plate))
	}
	line := make([]piece, 0, len(r.Spans)+2)
	if r.Plate != nil {
		line = append(line, piece{" ", base})
	}
	for _, span := range r.Spans {
		line = append(line, piece{span.Glyphs(), base.Foreground(rgbColor(span.Ink)).Bold(r.Bold)})
	}
	if r.Plate != nil {
		line = append(line, piece{" ", base})
	}
	return line
}

// textWriter writes lines into the cols x rows cells of a scene over pixels.
type textWriter struct {
	s          tcell.Screen
	pixels     *pix.Buffer
	cols, rows int
}

// line writes line where text.LineAt puts it.
func (w *textWriter) line(line []piece, at layout.Point, align text.Align, within layout.Bounds) {
	width := 0
	for _, p := range line {
		width += text.Cells(p.text)
	}
	col, row, cells := text.LineAt(at, align, width, within)
	if row >= w.rows {
		return
	}
	putPieces(line, col, min(col+cells, w.cols), func(x int, cluster string, st tcell.Style) {
		w.put(x, row, cluster, st)
	})
}

// put writes cluster at (x, y). A wide cluster left of it, which it would cut in
// two, goes and gives its cell back to the picture: a later line is over an
// earlier one whole.
func (w *textWriter) put(x, y int, cluster string, st tcell.Style) {
	if x > 0 {
		if _, _, cells := w.s.Get(x-1, y); cells > 1 {
			w.s.Put(x-1, y, halfBlock, pixelStyle(w.pixels, x-1, y))
		}
	}
	w.s.Put(x, y, cluster, st)
}

// putPieces hands put each cluster of line that fits from column x before end, at
// its column: the line is cut at end by whole clusters.
func putPieces(line []piece, x, end int, put func(x int, cluster string, st tcell.Style)) {
	for _, p := range line {
		for cluster, cells := range text.Clusters(p.text) {
			if x+cells > end {
				return
			}
			put(x, cluster, p.style)
			x += cells
		}
	}
}

// paintFooter writes spans along the footer row of a cols x termRows terminal, from
// its first cell, cut at its last by whole clusters, on the terminal's own
// background; the rest of the row is blank.
func paintFooter(s tcell.Screen, spans []text.Span, cols, termRows int) {
	y := termRows - FooterRows
	for x := range cols {
		s.Put(x, y, " ", tcell.StyleDefault)
	}
	line := make([]piece, len(spans))
	for i, span := range spans {
		line[i] = piece{span.Glyphs(), tcell.StyleDefault.Foreground(rgbColor(span.Ink))}
	}
	putPieces(line, 0, cols, func(x int, cluster string, st tcell.Style) { s.Put(x, y, cluster, st) })
}
