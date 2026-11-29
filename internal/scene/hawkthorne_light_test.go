package scene

import (
	"testing"

	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
)

// Each span of the deep table has its lamp at its candle: the lamp is on the
// span's joint columns, at its flame's column and within two rows of its
// flame, and not on its base row. It checks where the lamp is, not what its
// light paints: the halo is painted on the floor, where the table covers it
// (docs/FOLLOW-UPS.md).
func TestTheDeepTablesLampIsAtItsCandle(t *testing.T) {
	const (
		span      = "study_table_deep_span"
		flameCol  = 3 // the span's `light` mark, in both frames
		flameRow  = 1
		jointCols = 6
	)
	w := hawkthorneWorld(t)
	sc, ok := blueprint.Scene(w.Pack, "hawkthorne", layout.Full(168, 2*(59-1)), 0, nil)
	if !ok {
		t.Fatal("the hawkthorne layout does not fit a 168x59 pane")
	}
	spans := 0
	for _, f := range sc.Fixtures() {
		if f.Furniture != span {
			continue
		}
		spans++
		box := f.Visual
		base := box.Y + box.H - 1
		found := false
		for _, l := range sc.Lamps {
			if l.X < box.X || l.X >= box.X+jointCols || l.Y < box.Y || l.Y > base {
				continue
			}
			found = true
			if l.Y == base {
				t.Errorf("span at %v: its lamp %v is on its base row %d", box, l, base)
			}
			if l.X != box.X+flameCol || l.Y < box.Y+flameRow-2 || l.Y > box.Y+flameRow+2 {
				t.Errorf("span at %v: its lamp %v is not on its flame at (%d, %d)", box, l, box.X+flameCol, box.Y+flameRow)
			}
		}
		if !found {
			t.Errorf("span at %v has no lamp within its visual", box)
		}
	}
	if spans == 0 {
		t.Fatal("the hawkthorne office at 168x59 has no deep table span")
	}
}
