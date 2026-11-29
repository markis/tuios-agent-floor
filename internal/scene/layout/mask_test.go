package layout

import (
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

// bareObstacles is an empty w by h floor: a test sets only the pieces it
// stamps.
func bareObstacles(w, h int) maskObstacles {
	return maskObstacles{
		pack:      worldtest.Office().Pack,
		bufW:      w,
		bufH:      h,
		inner:     Bounds{0, 0, w, h},
		topMargin: WallBandToTopMargin,
	}
}

// firstWalkableEast is the first column east of from on row y that the mask
// leaves walkable, scanning from a blocked from.
func firstWalkableEast(t *testing.T, m *Mask, from, y int) int {
	t.Helper()
	if m.Walkable(from, y) {
		t.Fatalf("(%d, %d): the piece blocks its own column", from, y)
	}
	x := from
	for x < m.Width() && !m.Walkable(x, y) {
		x++
	}
	return x
}

func TestVerticalWallBlocksItsWholeVisualWidthInTheMask(t *testing.T) {
	l := mustCompute(t, Full(200, 130), new(8), 0)
	for _, piece := range l.WallPieces {
		if piece.Axis != Vertical {
			continue
		}
		fp := piece.footprint()
		y := fp.TL.Y + fp.Size.H/2 // deep in the wall body, clear of any north overhang
		for dx := range WallThickV {
			if l.Walkable.Walkable(fp.TL.X+dx, y) {
				t.Errorf("visual column %d must be blocked (no feet-in-wall)", fp.TL.X+dx)
			}
		}
		return
	}
	t.Error("a vertical wall")
}

// The fixture is a phone booth: a 6-wide sprite 12 tall over a 3-row ground
// base.
func TestOverhangFootprintSouthAnchoredLeavesTheOverhangWalkable(t *testing.T) {
	b := newOpen(40, 40)
	pos := Point{20, 20}
	r := groundRect(PivotCenter, pos, Size{6, 3}, Size{6, 12}, GroundCenter, GroundEnd)
	b.MarkBlocked(r.TL.X, r.TL.Y, r.Size.W, r.Size.H, 0)
	mask := b.Freeze()
	south := SortRowAt(PivotCenter, pos, 12)
	for dy := range 3 {
		if mask.Walkable(pos.X, south-dy) {
			t.Errorf("base row %d must be blocked", south-dy)
		}
	}
	if !mask.Walkable(pos.X, south-4) {
		t.Error("overhang region north of the base must stay walkable (walker parks here)")
	}
	if !mask.Walkable(pos.X, pos.Y-5) {
		t.Error("sprite-top region must stay walkable")
	}
}

// Top-left anchored, and its ground footprint is the WHEEL SPAN at sprite cols
// 2 and 11, hence the probe offsets.
func TestWallDecorWhiteboardFootprintCentersUnderTheWiderSprite(t *testing.T) {
	pos := Point{40, 30}
	obs := bareObstacles(120, 96)
	obs.topMargin = 20
	obs.wallDecor = []WallDecorItem{{WallWhiteboard, pos}}
	mask := buildWalkableMask(&obs)
	base := pos.Y + Def(worldtest.Office().Pack, Whiteboard).Visual.H - 1
	for _, c := range []struct {
		name string
		dx   int
		open bool
	}{
		{"west wheel column", 2, false},
		{"east wheel column", 11, false},
		{"bare floor west of the wheels", 0, true},
		{"floor east of the wheels and pad", 13, true},
	} {
		if got := mask.Walkable(pos.X+c.dx, base); got != c.open {
			t.Errorf("%s: walkable %v, want %v", c.name, got, c.open)
		}
	}
}

// The fixture is a flat box: visual is the footprint (a table).
func TestFlatBoxFootprintIsCenteredNotSouthAnchored(t *testing.T) {
	b := newOpen(40, 40)
	pos := Point{20, 20}
	r := groundRect(PivotCenter, pos, Size{4, 6}, Size{4, 6}, GroundCenter, GroundCenter)
	b.MarkBlocked(r.TL.X, r.TL.Y, r.Size.W, r.Size.H, 0)
	mask := b.Freeze()
	if mask.Walkable(pos.X, pos.Y) {
		t.Error("center blocked")
	}
	if mask.Walkable(pos.X, pos.Y-2) {
		t.Error("north of center blocked (not a south strip)")
	}
}
