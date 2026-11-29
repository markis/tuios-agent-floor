package layout_test

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
)

// layouttest cannot import this package's test files, so it restates the
// sweep's panes; this holds the restatement to the sweep.
func TestTheSweepPanesLayouttestExportsAreTheSweeps(t *testing.T) {
	golden, sweep := layout.GoldenPanes(), layout.SweepPanes()
	if !slices.Equal(layouttest.GoldenPanes(), golden) || !slices.Equal(layouttest.SweepPanes(), sweep) {
		t.Errorf("layouttest's golden or sweep panes differ from the golden records' own")
	}
	full := slices.Concat(golden, sweep)
	if got := layouttest.FullPanes(); !slices.Equal(got, full) {
		t.Errorf("layouttest.FullPanes has %d panes, the sweep's golden and sweep viewports %d, or they differ", len(got), len(full))
	}
	short := slices.Clone(golden)
	for i, v := range sweep {
		if i%5 == 0 {
			short = append(short, v)
		}
	}
	if got := layouttest.ShortPanes(); !slices.Equal(got, short) {
		t.Errorf("layouttest.ShortPanes has %d panes, the lift sweep's short form %d, or they differ", len(got), len(short))
	}
}
