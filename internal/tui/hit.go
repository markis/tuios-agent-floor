package tui

import (
	"image"
	"slices"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/text"
)

// hitTest is the agent whose badge or figure f has over the cell (col, row), if one is.
// The badges are over the figures, and the last drawn of either is over the rest. A badge
// covers the cells its line takes, as the painter lays it out; a figure covers the cell where
// bounds says it holds the pixel of either half of it: a cell is one pixel wide and two tall.
func hitTest(f *scene.Frame, bounds func(figure.Placement) image.Rectangle, col, row int) (agent.ID, bool) {
	for _, b := range slices.Backward(f.Text.Badges) {
		width := text.Cells(text.BadgeMarker) + text.Cells(b.Name.Glyphs())
		c, r, cells := text.LineAt(b.At, text.Over, width, f.Text.Within)
		if r == row && col >= c && col < c+cells {
			return b.Agent, true
		}
	}
	for _, p := range slices.Backward(f.Placements) {
		box := bounds(p)
		if image.Pt(col, 2*row).In(box) || image.Pt(col, 2*row+1).In(box) {
			return p.ID, true
		}
	}
	return 0, false
}
