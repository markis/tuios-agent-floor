package blueprint

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// openPlanOffice is today's open-plan office, floor 2, as a chain of drawings:
// office-open-plan and its fallbacks.
const openPlanOffice = "office-open-plan"

// openPlanDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. The widths are where today's
// floor 2 gains its second, third and fourth desk column (and the smallest
// pane's 55); the widest, 120, tiles its pods across. The heights are the
// smallest pane's (one desk row), the second desk row's (57), the third's
// (88), the first above the fourth's (121) and 166, where the sixth begins and
// the printer and the vending machine are in. Each is written with
// cmd/layoutgen --px or blueprint.Write, and numbers its pieces across its two
// panels (@pieces numbered), which lets a drawing that holds both the pantry
// counter and a pod-decor stop be exact where it was drawn.
var openPlanDrawings = []struct {
	name string
	w, h int
}{
	{"office-open-plan", 120, 166},
	{"office-open-plan-2", 93, 166},
	{"office-open-plan-3", 57, 166},
	{"office-open-plan-4", 55, 166},
	{"office-open-plan-5", 120, 121},
	{"office-open-plan-6", 93, 121},
	{"office-open-plan-7", 57, 121},
	{"office-open-plan-8", 55, 121},
	{"office-open-plan-9", 120, 88},
	{"office-open-plan-10", 93, 88},
	{"office-open-plan-11", 57, 88},
	{"office-open-plan-12", 55, 88},
	{"office-open-plan-13", 120, 57},
	{"office-open-plan-14", 93, 57},
	{"office-open-plan-15", 57, 57},
	{"office-open-plan-16", 55, 57},
	{"office-open-plan-17", 120, 45},
	{"office-open-plan-18", 93, 45},
	{"office-open-plan-19", 57, 45},
	{"office-open-plan-20", 55, 45},
}

// The closeness the open-plan office reached on floor 2 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	openPlanSameDeskCount        = 130 // of 131 floor-panes, today's desk count
	openPlanIdenticalOrFurniture = 3   // identical, or different only in furniture and stops
)

func TestTheOpenPlanOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize(worldtest.Office().Pack)
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(2)); !ok {
			continue
		}
		if _, ok := Scene(worldtest.Office().Pack, openPlanOffice, v, 2, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 2 lays out", openPlanOffice, v)
		}
	}
}

func TestTheOpenPlanOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range openPlanDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(2))
		if !ok {
			t.Fatalf("premise: today's floor 2 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, openPlanOffice} {
			got, ok := Scene(worldtest.Office().Pack, name, v, 2, nil)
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
	c := Measure(worldtest.Office().Pack, openPlanOffice, []int{2}, panes, todaysOffice)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", openPlanOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(2))
		if !ok {
			continue
		}
		if got, ok := Scene(worldtest.Office().Pack, openPlanOffice, v, 2, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < openPlanSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, openPlanSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly + c.StopsDiffer // the desks, lane, zones, walls and lamps today's
	if near < openPlanIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture and stops on %d of %d floor-panes; it was %d",
			near, c.Panes, openPlanIdenticalOrFurniture)
	}
	if same > openPlanSameDeskCount || near > openPlanIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture and stops only on %d; raise the constants", same, near)
	}
}
