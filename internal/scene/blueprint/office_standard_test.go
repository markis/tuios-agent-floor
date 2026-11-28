package blueprint

import (
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
)

// standardOffice is today's standard office, floor 0, as a chain of drawings:
// office-standard and its fallbacks.
const standardOffice = "office-standard"

// standardDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. The widths are where today's
// floor 0 gains its second, third and fourth desk column (and the smallest
// pane's); the widest drawing tiles its pods across, so it serves every wider
// pane. The heights are the smallest pane's (one desk row), the second desk
// row's, the meeting trio's, the third desk row's (the first height whose pods
// can tile down below the meeting room's doormat) and the first above where
// the meeting room gives rows to the pantry, which tiles the fourth row down.
var standardDrawings = []struct {
	name string
	w, h int
}{
	{"office-standard", 137, 121},
	{"office-standard-2", 106, 121},
	{"office-standard-3", 64, 121},
	{"office-standard-4", 55, 121},
	{"office-standard-5", 137, 89},
	{"office-standard-6", 106, 89},
	{"office-standard-7", 64, 89},
	{"office-standard-8", 55, 89},
	{"office-standard-9", 137, 65},
	{"office-standard-10", 106, 65},
	{"office-standard-11", 137, 57},
	{"office-standard-12", 106, 57},
	{"office-standard-13", 64, 57},
	{"office-standard-14", 55, 57},
	{"office-standard-15", 137, 45},
	{"office-standard-16", 106, 45},
	{"office-standard-17", 64, 45},
	{"office-standard-18", 55, 45},
}

// The closeness the standard office reached on floor 0 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	standardSameDeskCount        = 126 // of 131 floor-panes, today's desk count
	standardIdenticalOrFurniture = 7   // identical, or different only in furniture
)

func TestTheStandardOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize()
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(v, nil, layout.FloorSeed(0)); !ok {
			continue
		}
		if _, ok := Scene(standardOffice, v, 0, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 0 lays out", standardOffice, v)
		}
	}
}

func TestTheStandardOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range standardDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(v, nil, layout.FloorSeed(0))
		if !ok {
			t.Fatalf("premise: today's floor 0 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, standardOffice} {
			got, ok := Scene(name, v, 0, nil)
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
	c := Measure(standardOffice, []int{0}, panes)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", standardOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(v, nil, layout.FloorSeed(0))
		if !ok {
			continue
		}
		if got, ok := Scene(standardOffice, v, 0, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < standardSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, standardSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly
	if near < standardIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture on %d of %d floor-panes; it was %d", near, c.Panes, standardIdenticalOrFurniture)
	}
	if same > standardSameDeskCount || near > standardIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture only on %d; raise the constants", same, near)
	}
}
