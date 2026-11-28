package blueprint

import (
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
)

// loungeOffice is today's lounge office, floor 3, as a chain of drawings:
// office-lounge and its fallbacks.
const loungeOffice = "office-lounge"

// loungeDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's floor 3 was written at for it. The widths are where today's
// floor 3 gains its second, third and fourth desk column (59, 98, 126), the
// smallest pane's 55, and 165, where its pantry counter becomes the large one
// and a fifth desk column appears; the drawings at 126 (from height 121) and
// 165 tile their pods across, so each serves every wider pane. The heights are
// the smallest pane's (one desk row), the second desk row's, the third's (88)
// and the first above where the fourth row's drawing can be exact (121, below
// the printer's 128), which tiles its rows down.
var loungeDrawings = []struct {
	name string
	w, h int
}{
	{"office-lounge", 126, 121},
	{"office-lounge-2", 98, 121},
	{"office-lounge-3", 59, 121},
	{"office-lounge-4", 55, 121},
	{"office-lounge-5", 165, 88},
	{"office-lounge-6", 126, 88},
	{"office-lounge-7", 98, 88},
	{"office-lounge-8", 59, 88},
	{"office-lounge-9", 55, 88},
	{"office-lounge-10", 165, 57},
	{"office-lounge-11", 126, 57},
	{"office-lounge-12", 98, 57},
	{"office-lounge-13", 59, 57},
	{"office-lounge-14", 55, 57},
	{"office-lounge-15", 165, 45},
	{"office-lounge-16", 126, 45},
	{"office-lounge-17", 98, 45},
	{"office-lounge-18", 59, 45},
	{"office-lounge-19", 55, 45},
}

// The closeness the lounge office reached on floor 3 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	loungeSameDeskCount        = 126 // of 131 floor-panes, today's desk count
	loungeIdenticalOrFurniture = 5   // identical, or different only in furniture
)

func TestTheLoungeOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize()
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(v, nil, layout.FloorSeed(3)); !ok {
			continue
		}
		if _, ok := Scene(loungeOffice, v, 3, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 3 lays out", loungeOffice, v)
		}
	}
}

func TestTheLoungeOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range loungeDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(v, nil, layout.FloorSeed(3))
		if !ok {
			t.Fatalf("premise: today's floor 3 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, loungeOffice} {
			got, ok := Scene(name, v, 3, nil)
			if !ok {
				t.Errorf("%s gives no office at %dx%d, where it was drawn", name, d.w, d.h)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %dx%d differs from today's floor 3 in %d ways, the first %s: want %s, got %s",
					name, d.w, d.h, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheLoungeOfficeIsThisClose(t *testing.T) {
	panes := layouttest.ShortPanes()
	c := Measure(loungeOffice, []int{3}, panes)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", loungeOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(v, nil, layout.FloorSeed(3))
		if !ok {
			continue
		}
		if got, ok := Scene(loungeOffice, v, 3, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < loungeSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, loungeSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly
	if near < loungeIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture on %d of %d floor-panes; it was %d", near, c.Panes, loungeIdenticalOrFurniture)
	}
	if same > loungeSameDeskCount || near > loungeIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture only on %d; raise the constants", same, near)
	}
}
