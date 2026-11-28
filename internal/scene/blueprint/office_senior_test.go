package blueprint

import (
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
)

// seniorOffice is today's senior office, floor 1, as a chain of drawings:
// office-senior and its fallbacks.
const seniorOffice = "office-senior"

// seniorDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. The widths are where today's
// floor 1 gains its second, third and fourth desk column (and the smallest
// pane's), at the pixel where the whole pod can first tile across (151 wide
// holds the same 98-column band as floor 0 does at 137); the widest drawing
// tiles its pods across, so it serves every wider pane. The heights are the
// smallest pane's (one desk row), the second desk row's, the meeting trio's,
// the third desk row's (the first height whose pods can tile down below the
// meeting room's doormat) and the first above where the meeting room gives rows
// to the pantry, which tiles the fourth row down. There is no 55-wide drawing at
// 65 tall: floor 1 has no trio below 86 wide, so the 57-tall one serves it.
var seniorDrawings = []struct {
	name string
	w, h int
}{
	{"office-senior", 151, 121},
	{"office-senior-2", 117, 121},
	{"office-senior-3", 71, 121},
	{"office-senior-4", 55, 121},
	{"office-senior-5", 151, 89},
	{"office-senior-6", 117, 89},
	{"office-senior-7", 71, 89},
	{"office-senior-8", 55, 89},
	{"office-senior-9", 151, 65},
	{"office-senior-10", 117, 65},
	{"office-senior-11", 71, 65},
	{"office-senior-12", 151, 57},
	{"office-senior-13", 117, 57},
	{"office-senior-14", 71, 57},
	{"office-senior-15", 55, 57},
	{"office-senior-16", 151, 45},
	{"office-senior-17", 117, 45},
	{"office-senior-18", 71, 45},
	{"office-senior-19", 55, 45},
}

// The closeness the senior office reached on floor 1 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	seniorSameDeskCount        = 126 // of 131 floor-panes, today's desk count
	seniorIdenticalOrFurniture = 9   // identical, or different only in furniture
)

func TestTheSeniorOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize()
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(v, nil, layout.FloorSeed(1)); !ok {
			continue
		}
		if _, ok := Scene(seniorOffice, v, 1, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 1 lays out", seniorOffice, v)
		}
	}
}

func TestTheSeniorOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range seniorDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(v, nil, layout.FloorSeed(1))
		if !ok {
			t.Fatalf("premise: today's floor 1 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, seniorOffice} {
			got, ok := Scene(name, v, 1, nil)
			if !ok {
				t.Errorf("%s gives no office at %dx%d, where it was drawn", name, d.w, d.h)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %dx%d differs from today's floor 1 in %d ways, the first %s: want %s, got %s",
					name, d.w, d.h, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheSeniorOfficeIsThisClose(t *testing.T) {
	panes := layouttest.ShortPanes()
	c := Measure(seniorOffice, []int{1}, panes)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", seniorOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(v, nil, layout.FloorSeed(1))
		if !ok {
			continue
		}
		if got, ok := Scene(seniorOffice, v, 1, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < seniorSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, seniorSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly
	if near < seniorIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture on %d of %d floor-panes; it was %d", near, c.Panes, seniorIdenticalOrFurniture)
	}
	if same > seniorSameDeskCount || near > seniorIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture only on %d; raise the constants", same, near)
	}
}
