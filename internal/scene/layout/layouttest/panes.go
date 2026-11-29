package layouttest

import (
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The sweep's grid, as the layout package's own sweep tests walk it: every
// gridStepW-th width from the smallest an office lays out at to gridMaxW,
// crossed with every gridStepH-th height from the smallest to gridMaxH. A test
// in package layout holds these to its own sweep, so they cannot drift.
const (
	gridStepW, gridMaxW = 7, 320
	gridStepH, gridMaxH = 11, 220
	shortStride         = 5
)

// GoldenPanes is the nine panes the golden records cover, in their order.
func GoldenPanes() []layout.Viewport {
	least := layout.MinSize(worldtest.Office().Pack)
	return []layout.Viewport{
		layout.Full(100, 80),
		layout.Full(168, 116),
		layout.Full(226, 150),
		layout.Full(192, 158),
		layout.Full(300, 200),
		layout.Full(least.W, least.H),
		{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
		layout.Full(100, 78),
		layout.Full(226, 148),
	}
}

// SweepPanes is the sweep's grid, then the two sizes off it the sweep holds too
// (75x80 and 96x45), each if the grid lacks it: the panes of the sweep's golden
// records, in their order.
func SweepPanes() []layout.Viewport {
	least := layout.MinSize(worldtest.Office().Pack)
	var vs []layout.Viewport
	onGrid := map[layout.Size]bool{}
	for w := least.W; w <= gridMaxW; w += gridStepW {
		for h := least.H; h <= gridMaxH; h += gridStepH {
			vs = append(vs, layout.Full(w, h))
			onGrid[layout.Size{W: w, H: h}] = true
		}
	}
	for _, size := range []layout.Size{{W: 75, H: 80}, {W: 96, H: 45}} {
		if !onGrid[size] {
			vs = append(vs, layout.Full(size.W, size.H))
		}
	}
	return vs
}

// FullPanes is the bare panes of the 4A lift sweep's full form: the golden
// panes, then every pane of the sweep's grid and its two extras.
func FullPanes() []layout.Viewport {
	return append(GoldenPanes(), SweepPanes()...)
}

// ShortPanes is the bare panes of the lift sweep's short form: the golden
// panes, then every fifth pane of the sweep's.
func ShortPanes() []layout.Viewport {
	vs := GoldenPanes()
	for i, v := range SweepPanes() {
		if i%shortStride == 0 {
			vs = append(vs, v)
		}
	}
	return vs
}
