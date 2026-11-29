package text

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func laidOut(t *testing.T, v layout.Viewport) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
	if !ok {
		t.Fatalf("%+v does not lay out", v)
	}
	return s
}

// The indicator's arrow is hollow and dim where no floor is its way: both lit
// between floors, the down arrow out on the ground floor, the up one on the top.
func TestAnArrowWithNoFloorItsWayIsDim(t *testing.T) {
	s := laidOut(t, layout.Full(160, 96))
	type arrow struct {
		icon Icon
		ink  pix.RGB
	}
	arrows := func(index, floors int) []arrow {
		var out []arrow
		for _, sp := range Indicator(s, Place{Index: index, Floors: floors}, normal).Spans {
			if sp.Icon != NoIcon {
				out = append(out, arrow{sp.Icon, sp.Ink})
			}
		}
		return out
	}
	lit, dim := normal.UI.NeonBrand, normal.UI.TooltipDim
	for _, tc := range []struct {
		index, floors int
		want          []arrow
	}{
		{1, 3, []arrow{{Up, lit}, {Down, lit}}},
		{0, 3, []arrow{{Up, lit}, {NoDown, dim}}},
		{2, 3, []arrow{{NoUp, dim}, {Down, lit}}},
		{0, 1, []arrow{{NoUp, dim}, {NoDown, dim}}},
	} {
		if got := arrows(tc.index, tc.floors); !slices.Equal(got, tc.want) {
			t.Errorf("floor %d of %d: %+v, want %+v", tc.index, tc.floors, got, tc.want)
		}
	}
}

// The indicator names its floor between the arrows, bold on the badge plate,
// centered over the door in the whole cell row above it: padded a cell each side,
// it covers the middle of the door's columns and no more.
func TestTheIndicatorNamesItsFloorOverTheDoor(t *testing.T) {
	inset := layout.Viewport{Size: layout.Size{W: 160, H: 96}, Insets: layout.Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}}
	for _, v := range []layout.Viewport{layout.Full(160, 96), layout.Full(120, 88), inset} {
		s := laidOut(t, v)
		for _, tc := range []struct {
			place Place
			text  string
		}{{Place{Floors: 1}, "△ F1 ▽"}, {Place{Index: 9, Floors: 10}, "△ F10 ▼"}} {
			r := Indicator(s, tc.place, normal)
			line := spansText(r.Spans)
			if line != tc.text {
				t.Errorf("%+v: reads %q, want %q", tc.place, line, tc.text)
			}
			if !r.Bold || r.Plate == nil || *r.Plate != normal.UI.TooltipBg || r.Align != Center {
				t.Errorf("%+v: bold %v, plate %v, align %d", tc.place, r.Bold, r.Plate, r.Align)
			}
			if r.Spans[1].Ink != normal.UI.NeonBrand {
				t.Errorf("%+v: the floor's name is in %v", tc.place, r.Spans[1].Ink)
			}
			cell := s.FloorIndicator()
			if r.At != (layout.Point{X: s.Door.X + officeRoom().ElevatorW/2, Y: cell.Y}) {
				t.Errorf("%+v at %v, door %v", tc.place, r.At, s.Door)
			}
			// Under an odd inset the cell row its point is in is cut by the inset, and
			// the line moves down a row to the first wholly inside.
			w, wantRow := Cells(line)+2, max(cell.Y/layout.CellRows, (s.Inner.Y+1)/layout.CellRows)
			col, row, cells := LineAt(r.At, r.Align, w, s.TextArea())
			if row != wantRow || cells != w || col < cell.X || col+cells > cell.Right() {
				t.Errorf("%+v: (%d, %d) %d cells, off the door's cell %+v", tc.place, col, row, cells, cell)
			}
		}
	}
}

// The signs are the board's lines, then the indicator, over every badge.
func TestTheSignsAreTheBoardThenTheIndicator(t *testing.T) {
	s := laidOut(t, layout.Full(160, 96))
	place := Place{Index: 1, Floors: 3}
	b := BuildBoard(tally.Counts{Idle: 1, Total: 1}, 0, place, "", epochBeat(0), officeBoardW())
	signs := Signs(&b, s, place, normal)
	runs := b.Runs(normal, s.Board())
	if len(signs) != len(runs)+1 {
		t.Fatalf("%d signs", len(signs))
	}
	for i := range runs {
		if !signs[i].Equal(&runs[i]) {
			t.Errorf("sign %d is %+v, want %+v", i, signs[i], runs[i])
		}
	}
	if ind := Indicator(s, place, normal); !signs[len(runs)].Equal(&ind) {
		t.Errorf("the last sign is %+v, want the indicator", signs[len(runs)])
	}
}
