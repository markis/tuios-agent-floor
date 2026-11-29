package text

import (
	"image"
	"slices"
	"strings"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
)

// The card's box, in cells.
const (
	cardPad        = 1  // tooltip.rs:171
	cardHeadingGap = 2  // tooltip.rs:173
	MinCardCells   = 20 // tooltip.rs:175
	maxCardInner   = 42
	cardGap        = 1
	cardRule       = "\u2500" // tooltip.rs:177
)

// shedOrder is the parts a card drops, first to last, while its rows do not fit.
var shedOrder = [...]CardPart{
	PartSubagents, PartStats, PartModel, PartFolder, PartPrompt, PartTask, PartUnder, PartMachine, PartDetail,
}

// CardAnchor is a figure's columns [Left, Right) and its head's cell row.
type CardAnchor struct{ Left, Right, Head int }

// FigureAnchor is the anchor of a figure in bounds whose label point is label.
// The head row is the label's, which the breath does not move.
func FigureAnchor(bounds image.Rectangle, label layout.Point) CardAnchor {
	return CardAnchor{Left: bounds.Min.X, Right: bounds.Max.X, Head: max(label.Y, 0) / layout.CellRows}
}

// CardArea is the cells wholly inside within and inside [0, cols) x [0, rows).
func CardArea(within layout.Bounds, cols, rows int) image.Rectangle {
	in := cellsInside(within)
	return image.Rect(0, 0, cols, rows).Intersect(image.Rect(in[0].Start, in[1].Start, in[0].End, in[1].End))
}

// Card is a laid-out card: At the cell of its top-left (column, row), each line
// exactly W cells, padding included, on Bg.
type Card struct {
	At    image.Point
	W     int
	Lines [][]CardSpan
	Bg    pix.RGB
}

// Equal reports whether c and o are the same card; two nil cards are.
func (c *Card) Equal(o *Card) bool {
	if c == nil || o == nil {
		return c == o
	}
	if c.At != o.At || c.W != o.W || c.Bg != o.Bg || len(c.Lines) != len(o.Lines) {
		return false
	}
	for i := range c.Lines {
		if !slices.Equal(c.Lines[i], o.Lines[i]) {
			return false
		}
	}
	return true
}

// Clone is a copy of c that shares nothing with it; nil clones to nil.
func (c *Card) Clone() *Card {
	if c == nil {
		return nil
	}
	d := *c
	d.Lines = make([][]CardSpan, len(c.Lines))
	for i, l := range c.Lines {
		d.Lines[i] = append([]CardSpan(nil), l...)
	}
	return &d
}

// LayCard is rows laid out in a box beside the figure at, kept to area: rows
// that do not fit are shed in shedOrder, text is cut to the box's width, and
// the box is set right of the figure, else left of it, else pressed to the
// area's right edge.
func LayCard(rows []CardRow, at CardAnchor, area image.Rectangle, th *theme.Theme) Card {
	rows = shed(rows, area.Dy())
	w := cardWidth(rows, area)
	ui := &th.UI
	inner := w - 2*cardPad
	blank := []CardSpan{{Text: strings.Repeat(" ", w), Ink: ui.TooltipText}}
	lines := make([][]CardSpan, 0, len(rows)+2)
	lines = append(lines, blank)
	for _, r := range rows {
		lines = append(lines, cardLine(r, inner, ui))
	}
	lines = append(lines, blank)

	x := cardX(at, w, area)
	y := max(min(at.Head, area.Max.Y-len(lines)), area.Min.Y)
	return Card{At: image.Pt(x, y), W: w, Lines: lines, Bg: ui.TooltipBg}
}

// shed drops whole parts, in shedOrder, while rows and padding are taller than height.
func shed(rows []CardRow, height int) []CardRow {
	for _, part := range shedOrder {
		if len(rows)+2*cardPad <= height {
			break
		}
		kept := make([]CardRow, 0, len(rows))
		for _, r := range rows {
			if r.Part != part {
				kept = append(kept, r)
			}
		}
		rows = kept
	}
	return rows
}

func spansCells(spans []CardSpan) int {
	n := 0
	for _, s := range spans {
		n += Cells(s.Text)
	}
	return n
}

func cardWidth(rows []CardRow, area image.Rectangle) int {
	natural := 0
	for _, r := range rows {
		if r.Part == PartRule {
			continue
		}
		n := spansCells(r.Left)
		if r.Part == PartHeading && r.Right != nil {
			n += cardHeadingGap + Cells(r.Right.Text)
		}
		natural = max(natural, n)
	}
	w := max(min(natural, maxCardInner)+2*cardPad, MinCardCells)
	return min(w, max(area.Dx(), MinCardCells)) // tooltip.rs place(): w.min(area.w).max(MIN_CARD_W)
}

// cutSpans is spans whole when they fit budget cells, else their first budget-1
// cells by whole clusters, then an ellipsis in the ink of the span the cut fell in.
func cutSpans(spans []CardSpan, budget int) []CardSpan {
	if spansCells(spans) <= budget {
		return spans
	}
	if budget < 1 {
		return nil
	}
	left := budget - 1
	var out []CardSpan
	for _, s := range spans {
		if n := Cells(s.Text); n <= left {
			out = append(out, s)
			left -= n
			continue
		}
		if head := takeSpan(s.Text, left); head != "" {
			out = append(out, CardSpan{Text: head, Ink: s.Ink, Bold: s.Bold})
		}
		return append(out, CardSpan{Text: cardEllipsis, Ink: s.Ink, Bold: s.Bold})
	}
	return out
}

func cardLine(r CardRow, inner int, ui *theme.UIColors) []CardSpan {
	pad := func(n int) CardSpan { return CardSpan{Text: strings.Repeat(" ", max(n, 0)), Ink: ui.TooltipText} }
	if r.Part == PartRule {
		return []CardSpan{pad(cardPad), {Text: strings.Repeat(cardRule, inner), Ink: ui.TooltipDim}, pad(cardPad)}
	}
	budget, right := inner, 0
	if r.Part == PartHeading && r.Right != nil {
		right = Cells(r.Right.Text)
		budget = inner - cardHeadingGap - right
	}
	left := cutSpans(r.Left, budget)
	line := append([]CardSpan{pad(cardPad)}, left...)
	line = append(line, pad(inner-spansCells(left)-right))
	if r.Part == PartHeading && r.Right != nil {
		line = append(line, *r.Right)
	}
	return append(line, pad(cardPad))
}

// cardX is the card's column. The side is chosen by the widest the card can be
// in area, so it does not flip as its width follows its content; the card is
// then placed by its actual width, keeping the edge next to the figure (or the
// area's right edge) in place.
func cardX(at CardAnchor, w int, area image.Rectangle) int {
	sideW := min(maxCardInner+2*cardPad, max(area.Dx(), MinCardCells))
	if at.Right+cardGap+sideW <= area.Max.X {
		return at.Right + cardGap
	}
	if at.Left-cardGap-sideW >= area.Min.X {
		return at.Left - cardGap - w
	}
	return max(area.Min.X, area.Max.X-w)
}
