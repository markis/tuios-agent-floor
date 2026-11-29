package layout

import "tuios-agent-floor/internal/scene/pix"

// MaskBuilder is a Mask while its obstacles are stamped. Stamping ends at
// Freeze: every route and reach query reads the coarse graph the finished
// pixels define, so it is built once, from pixels nothing stamps again.
type MaskBuilder struct {
	open   *pix.Grid[bool]
	routed Bounds
}

// NewMaskBuilder is a fully-open width by height mask whose coarse grid tiles
// routed.
func NewMaskBuilder(width, height int, routed Bounds) *MaskBuilder {
	return &MaskBuilder{open: pix.NewGrid(width, height, true), routed: routed}
}

// MarkBlocked marks a rect, with pad extra pixels on each side, as blocked.
// Out-of-bounds pixels are clipped, so the caller doesn't bounds-check.
func (b *MaskBuilder) MarkBlocked(x, y, w, h, pad int) {
	b.fill(max(x-pad, 0), min(x+w+pad, b.open.W()), max(y-pad, 0), min(y+h+pad, b.open.H()), false)
}

// fill sets every pixel of columns x0 to x1-1 and rows y0 to y1-1.
func (b *MaskBuilder) fill(x0, x1, y0, y1 int, open bool) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			b.open.Set(x, y, open)
		}
	}
}

// Freeze ends stamping and builds the coarse graph.
func (b *MaskBuilder) Freeze() *Mask {
	return &Mask{open: b.open, routed: b.routed, coarse: newCoarseGraph(b.open, b.routed)}
}

// Mask is the static obstacle mask over a width by height canvas (true is open
// floor, false an obstacle), frozen with the graph of its coarse routing grid.
type Mask struct {
	open *pix.Grid[bool]
	// routed is the office's routed area, so its routing cells stand where its
	// floor does whatever insets frame it.
	routed Bounds
	coarse *CoarseGraph
}

// Routed is the area the coarse routing grid tiles.
func (m *Mask) Routed() Bounds { return m.routed }

// Coarse is the graph over the coarse routing grid.
func (m *Mask) Coarse() *CoarseGraph { return m.coarse }

// Width is the canvas width in pixels.
func (m *Mask) Width() int { return m.open.W() }

// Height is the canvas height in pixels.
func (m *Mask) Height() int { return m.open.H() }

// Walkable is the O(1) walkability lookup. Out-of-bounds queries are false so
// routers can probe near the edges without bounds checks.
func (m *Mask) Walkable(x, y int) bool { return isOpen(m.open, x, y) }

func isOpen(open *pix.Grid[bool], x, y int) bool {
	v, _ := open.Get(x, y)
	return v
}
