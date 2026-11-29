package tui

import (
	"image"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/text"
)

// Where a cell is over a figure or a badge: the last drawn, badges first.

// boxes is the rectangle each placement's Piece names as its Frame number, in pixels: the id is
// the rectangle's by Desk.
func boxOf(rects map[int]image.Rectangle) func(figure.Placement) image.Rectangle {
	return func(p figure.Placement) image.Rectangle { return rects[p.Desk] }
}

func TestHitTestPrefersTheLastDrawn(t *testing.T) {
	a, b, c := agent.ID(1), agent.ID(2), agent.ID(3)
	f := &scene.Frame{Placements: []figure.Placement{{ID: a, Desk: 0}, {ID: b, Desk: 1}}}
	bounds := boxOf(map[int]image.Rectangle{0: image.Rect(0, 0, 6, 8), 1: image.Rect(4, 2, 10, 10)})
	if id, ok := hitTest(f, bounds, 5, 1); !ok || id != b {
		t.Errorf("where two overlap: %v %v, want the second", id, ok)
	}
	if id, ok := hitTest(f, bounds, 1, 1); !ok || id != a {
		t.Errorf("over the first only: %v %v", id, ok)
	}
	if _, ok := hitTest(f, bounds, 12, 1); ok {
		t.Error("empty floor hits")
	}
	// A figure of pixel row 3 alone is in cell row 1, by the bottom half of it.
	f = &scene.Frame{Placements: []figure.Placement{{ID: c, Desk: 0}}}
	bounds = boxOf(map[int]image.Rectangle{0: image.Rect(0, 3, 4, 4)})
	if id, ok := hitTest(f, bounds, 2, 1); !ok || id != c {
		t.Errorf("the bottom half of a cell: %v %v", id, ok)
	}
	if _, ok := hitTest(f, bounds, 2, 0); ok {
		t.Error("a cell above the figure hits")
	}
	if _, ok := hitTest(f, bounds, 2, 2); ok {
		t.Error("a cell below the figure hits")
	}
}

func TestHitTestBadgesComeFirst(t *testing.T) {
	a, b := agent.ID(1), agent.ID(2)
	within := layout.Bounds{X: 0, Y: 0, W: 100, H: 100}
	badge := func(id agent.ID, at layout.Point, name string) text.Badge {
		return text.Badge{Agent: id, At: at, Name: text.Span{Text: name}}
	}
	f := &scene.Frame{
		Placements: []figure.Placement{{ID: a, Desk: 0}},
		Text: text.Layer{Within: within, Badges: []text.Badge{
			badge(b, layout.Point{X: 20, Y: 10}, "bob"), badge(a, layout.Point{X: 20, Y: 10}, "amy"),
		}},
	}
	// The badge's cells, as the painter lays them out.
	col, row, cells := text.LineAt(f.Text.Badges[0].At, text.Over, text.Cells(text.BadgeMarker)+text.Cells("bob"), within)
	if cells == 0 {
		t.Fatal("the badge covers no cell")
	}
	bounds := boxOf(map[int]image.Rectangle{0: image.Rect(col, 2*row, col+cells, 2*row+2)})
	f.Placements = append(f.Placements, figure.Placement{ID: agent.ID(9), Desk: 0})
	if id, ok := hitTest(f, bounds, col, row); !ok || id != a {
		t.Errorf("a badge over a figure and a badge: %v %v, want the last badge's agent", id, ok)
	}
	f.Text.Badges = f.Text.Badges[:1]
	if id, ok := hitTest(f, bounds, col+cells-1, row); !ok || id != b {
		t.Errorf("a badge over a figure: %v %v, want the badge's agent", id, ok)
	}
	if id, ok := hitTest(f, boxOf(nil), col+cells, row); ok {
		t.Errorf("one cell past the badge hits %v", id)
	}
}
