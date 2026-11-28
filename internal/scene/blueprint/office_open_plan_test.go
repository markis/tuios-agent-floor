package blueprint

import (
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
)

// openPlanOffice is today's open-plan office, floor 2, as a chain of drawings:
// office-open-plan and its fallbacks.
const openPlanOffice = "office-open-plan"

// openPlanDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. The widths are where today's
// floor 2 gains its second, third and fourth desk column (and the smallest
// pane's 55). Where the left column is 21 wide or more (from 117 pixels) it
// holds the pantry counter, and from three desk rows (88 pixels tall) a phone
// booth stands after the counter in today's order of stops, between two stops
// in the left column; no two panels of a file can write that order, so no
// drawing is exact there. The drawings that tile their pods across (120 wide)
// are therefore drawn below 88 pixels tall, and every taller drawing is 93 wide
// or less. The heights are the smallest pane's (one desk row), the second desk
// row's, the third's (the first height whose pods can tile down below the
// window strip) and the first above where the fourth begins, below the printer.
var openPlanDrawings = []struct {
	name string
	w, h int
}{
	{"office-open-plan", 93, 121},
	{"office-open-plan-2", 57, 121},
	{"office-open-plan-3", 55, 121},
	{"office-open-plan-4", 93, 89},
	{"office-open-plan-5", 57, 89},
	{"office-open-plan-6", 55, 89},
	{"office-open-plan-7", 120, 57},
	{"office-open-plan-8", 93, 57},
	{"office-open-plan-9", 57, 57},
	{"office-open-plan-10", 55, 57},
	{"office-open-plan-11", 120, 45},
	{"office-open-plan-12", 93, 45},
	{"office-open-plan-13", 57, 45},
	{"office-open-plan-14", 55, 45},
}

// The closeness the open-plan office reached on floor 2 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	openPlanSameDeskCount        = 57 // of 131 floor-panes, today's desk count
	openPlanIdenticalOrFurniture = 3  // identical, or different only in furniture
)

func TestTheOpenPlanOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize()
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(v, nil, layout.FloorSeed(2)); !ok {
			continue
		}
		if _, ok := Scene(openPlanOffice, v, 2, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 2 lays out", openPlanOffice, v)
		}
	}
}

func TestTheOpenPlanOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range openPlanDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(v, nil, layout.FloorSeed(2))
		if !ok {
			t.Fatalf("premise: today's floor 2 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, openPlanOffice} {
			got, ok := Scene(name, v, 2, nil)
			if !ok {
				t.Errorf("%s gives no office at %dx%d, where it was drawn", name, d.w, d.h)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %dx%d differs from today's floor 2 in %d ways, the first %s: want %s, got %s",
					name, d.w, d.h, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheOpenPlanOfficeIsThisClose(t *testing.T) {
	panes := layouttest.ShortPanes()
	c := Measure(openPlanOffice, []int{2}, panes)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", openPlanOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(v, nil, layout.FloorSeed(2))
		if !ok {
			continue
		}
		if got, ok := Scene(openPlanOffice, v, 2, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < openPlanSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, openPlanSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly
	if near < openPlanIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture on %d of %d floor-panes; it was %d", near, c.Panes, openPlanIdenticalOrFurniture)
	}
	if same > openPlanSameDeskCount || near > openPlanIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture only on %d; raise the constants", same, near)
	}
}
