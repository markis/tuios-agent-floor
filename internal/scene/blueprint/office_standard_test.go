package blueprint

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// standardOffice is today's standard office, floor 0, as a chain of drawings:
// office-standard and its fallbacks.
const standardOffice = "office-standard"

// standardDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. The widths are where today's
// floor 0 gains its second, third and fourth desk column (and the smallest
// pane's); the widest drawing tiles its pods across, so it serves every wider
// pane. The heights: the smallest pane's (one desk row); the second desk row;
// the meeting trio; the third desk row (the first height whose pods can tile
// down below the meeting room's doormat), at 89 and, where the meeting room
// gives rows to the pantry by the compact counter's rule, 91; the fourth desk
// row once the room stops giving them, 115 with the large counter and 121 with
// the compact; and the sixth desk row, 166, which tiles the seventh down.
var standardDrawings = []struct {
	name string
	w, h int
}{
	{"office-standard", 137, 166},
	{"office-standard-2", 106, 166},
	{"office-standard-3", 64, 166},
	{"office-standard-4", 55, 166},
	{"office-standard-5", 137, 115},
	{"office-standard-6", 106, 121},
	{"office-standard-7", 64, 121},
	{"office-standard-8", 55, 121},
	{"office-standard-9", 137, 89},
	{"office-standard-10", 106, 91},
	{"office-standard-11", 64, 91},
	{"office-standard-12", 55, 91},
	{"office-standard-13", 106, 89},
	{"office-standard-14", 64, 89},
	{"office-standard-15", 55, 89},
	{"office-standard-16", 137, 65},
	{"office-standard-17", 106, 65},
	{"office-standard-18", 137, 57},
	{"office-standard-19", 106, 57},
	{"office-standard-20", 64, 57},
	{"office-standard-21", 55, 57},
	{"office-standard-22", 137, 45},
	{"office-standard-23", 106, 45},
	{"office-standard-24", 64, 45},
	{"office-standard-25", 55, 45},
}

// The closeness the standard office reached on floor 0 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	standardSameDeskCount        = 128 // of 131 floor-panes, today's desk count
	standardIdenticalOrFurniture = 10  // identical, or different only in furniture and stops
)

func TestTheStandardOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize(worldtest.Office().Pack)
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0)); !ok {
			continue
		}
		if _, ok := Scene(worldtest.Office().Pack, standardOffice, v, 0, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 0 lays out", standardOffice, v)
		}
	}
}

func TestTheStandardOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range standardDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			t.Fatalf("premise: today's floor 0 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, standardOffice} {
			got, ok := Scene(worldtest.Office().Pack, name, v, 0, nil)
			if !ok {
				t.Errorf("%s gives no office at %dx%d, where it was drawn", name, d.w, d.h)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %dx%d differs from today's floor 0 in %d ways, the first %s: want %s, got %s",
					name, d.w, d.h, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheStandardOfficeIsThisClose(t *testing.T) {
	panes := layouttest.ShortPanes()
	c := Measure(worldtest.Office().Pack, standardOffice, []int{0}, panes, todaysOffice)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", standardOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			continue
		}
		if got, ok := Scene(worldtest.Office().Pack, standardOffice, v, 0, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < standardSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, standardSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly + c.StopsDiffer // the desks, lane, zones, walls and lamps today's
	if near < standardIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture and stops on %d of %d floor-panes; it was %d",
			near, c.Panes, standardIdenticalOrFurniture)
	}
	if same > standardSameDeskCount || near > standardIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture and stops only on %d; raise the constants", same, near)
	}
}
