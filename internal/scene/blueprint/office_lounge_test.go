package blueprint

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// loungeOffice is today's lounge office, floor 3, as a chain of drawings:
// office-lounge and its fallbacks.
const loungeOffice = "office-lounge"

// loungeDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's floor 3 was written at for it. The widths are where today's
// floor 3 gains its second, third and fourth desk column (59, 98, 126), the
// smallest pane's 55, and 165, where its pantry counter becomes the large one
// and a fifth desk column appears; the drawings at 165 tile their pods across,
// so each serves every wider pane. The heights are the smallest pane's (one
// desk row), the second desk row's (57), the third's (88), 121, whose range
// holds the fifth row's threshold (146) and not the sixth's, and 166, the
// sixth row's, whose range holds the seventh's (208) alone. Each drawing's
// lane is a tenth of
// the floor and its pieces are numbered in today's order.
var loungeDrawings = []struct {
	name string
	w, h int
}{
	{"office-lounge", 165, 166},
	{"office-lounge-2", 126, 166},
	{"office-lounge-3", 98, 166},
	{"office-lounge-4", 59, 166},
	{"office-lounge-5", 55, 166},
	{"office-lounge-6", 165, 121},
	{"office-lounge-7", 126, 121},
	{"office-lounge-8", 98, 121},
	{"office-lounge-9", 59, 121},
	{"office-lounge-10", 55, 121},
	{"office-lounge-11", 165, 88},
	{"office-lounge-12", 126, 88},
	{"office-lounge-13", 98, 88},
	{"office-lounge-14", 59, 88},
	{"office-lounge-15", 55, 88},
	{"office-lounge-16", 165, 57},
	{"office-lounge-17", 126, 57},
	{"office-lounge-18", 98, 57},
	{"office-lounge-19", 59, 57},
	{"office-lounge-20", 55, 57},
	{"office-lounge-21", 165, 45},
	{"office-lounge-22", 126, 45},
	{"office-lounge-23", 98, 45},
	{"office-lounge-24", 59, 45},
	{"office-lounge-25", 55, 45},
}

// The closeness the lounge office reached on floor 3 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	loungeSameDeskCount        = 131 // of 131 floor-panes, today's desk count
	loungeIdenticalOrFurniture = 6   // identical, or different only in furniture and stops
)

func TestTheLoungeOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize(worldtest.Office().Pack)
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(3)); !ok {
			continue
		}
		if _, ok := Scene(worldtest.Office().Pack, loungeOffice, v, 3, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor 3 lays out", loungeOffice, v)
		}
	}
}

func TestTheLoungeOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range loungeDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(3))
		if !ok {
			t.Fatalf("premise: today's floor 3 does not lay out at %dx%d", d.w, d.h)
		}
		for _, name := range []string{d.name, loungeOffice} {
			got, ok := Scene(worldtest.Office().Pack, name, v, 3, nil)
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
	c := Measure(worldtest.Office().Pack, loungeOffice, []int{3}, panes, todaysOffice)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", loungeOffice, c.Unbuilt, c.Panes)
	}
	same := 0
	for _, v := range panes {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(3))
		if !ok {
			continue
		}
		if got, ok := Scene(worldtest.Office().Pack, loungeOffice, v, 3, nil); ok && len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
	}
	if same < loungeSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, loungeSameDeskCount)
	}
	near := c.Identical + c.FurnitureOnly + c.StopsDiffer // the desks, lane, zones, walls and lamps today's
	if near < loungeIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture and stops on %d of %d floor-panes; it was %d",
			near, c.Panes, loungeIdenticalOrFurniture)
	}
	if same > loungeSameDeskCount || near > loungeIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, identical or furniture and stops only on %d; raise the constants", same, near)
	}
}
