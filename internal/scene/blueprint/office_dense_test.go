package blueprint

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// denseOffice is today's dense office, floor 4, as a chain of drawings:
// office-dense and its fallbacks.
const denseOffice = "office-dense"

// denseFloor is the floor whose office the chain draws.
const denseFloor = 4

// denseDrawings is each drawing of the chain, in its order, and the pane, in
// pixels, today's office was written at for it. Floor 4 has two meeting rooms
// and a left column 22% of the width on a floor box 80 rows tall or more (113
// pixels on a bare pane), and one room, the pantry and 28% below, so the chain
// is two offices: the two-room drawings first, all drawn 113 tall or more, and
// the one-room drawings after them, all drawn under 113. A pane takes the
// first drawing that fits it, and the smallest two-room drawing, 55x113, is
// the narrowest pane's with an 80-row floor, so a pane 113 tall or more fits
// a two-room drawing before any one-room one, and a shorter pane fits none.
//
// The two-room widths are where floor 4 gains its second, third, fourth and
// fifth desk column at 22% (59, 98, 126, 165) and the smallest pane's; the
// widest tiles its pods across, east of the fish tank, so it serves every
// wider pane. Their heights: 113, the first with two rooms; 121, the first at
// or above 120, where the couch-to-desk gap gains a row, which tiles the fifth
// and sixth desk rows down; and 166, the sixth desk row's, which tiles the
// seventh down, so that each tile's range holds one threshold for each cut.
// The one-room drawings are drawn at the standard office's panes under 113.
var denseDrawings = []struct {
	name string
	w, h int
}{
	{"office-dense", 165, 166},
	{"office-dense-2", 126, 166},
	{"office-dense-3", 98, 166},
	{"office-dense-4", 59, 166},
	{"office-dense-5", 55, 166},
	{"office-dense-6", 165, 121},
	{"office-dense-7", 126, 121},
	{"office-dense-8", 98, 121},
	{"office-dense-9", 59, 121},
	{"office-dense-10", 55, 121},
	{"office-dense-11", 165, 113},
	{"office-dense-12", 126, 113},
	{"office-dense-13", 98, 113},
	{"office-dense-14", 59, 113},
	{"office-dense-15", 55, 113},
	{"office-dense-16", 137, 89},
	{"office-dense-17", 106, 89},
	{"office-dense-18", 64, 89},
	{"office-dense-19", 55, 89},
	{"office-dense-20", 137, 65},
	{"office-dense-21", 106, 65},
	{"office-dense-22", 137, 57},
	{"office-dense-23", 106, 57},
	{"office-dense-24", 64, 57},
	{"office-dense-25", 55, 57},
	{"office-dense-26", 137, 45},
	{"office-dense-27", 106, 45},
	{"office-dense-28", 64, 45},
	{"office-dense-29", 55, 45},
}

// The closeness the dense office reached on floor 4 over the short sweep
// (layouttest.ShortPanes), on 2026-11-28. A higher number is welcome: raise
// the constant with it.
const (
	denseSameDeskCount        = 130 // of 131 floor-panes, today's desk count
	denseSameLane             = 131 // today's lane
	denseIdenticalOrFurniture = 9   // identical, or different only in furniture and stops
)

func TestTheDenseOfficeBuildsWhereverTodaysDoes(t *testing.T) {
	// The short sweep, and the smallest pane today's office lays out on, which
	// the chain's last drawing must fit whatever the sweep holds.
	least := layout.MinSize(worldtest.Office().Pack)
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, v := range panes {
		if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(denseFloor)); !ok {
			continue
		}
		if _, ok := Scene(worldtest.Office().Pack, denseOffice, v, denseFloor, nil); !ok {
			t.Errorf("%s gives no office at %+v, where today's floor %d lays out", denseOffice, v, denseFloor)
		}
	}
}

// meetingDoors is how many doors an office has in north-south walls. On floor
// 4 that is its meeting rooms: each has a door in its east wall, and the
// pantry's door is in its north wall. An office a file builds has no
// MeetingRooms of its own to count, but it has its walls.
func meetingDoors(s *layout.Scene) int {
	n := 0
	for _, p := range s.WallPieces {
		if p.Axis == layout.Vertical && p.JambEnd {
			n++
		}
	}
	return n
}

// Floor 4 has two meeting rooms on panes 113 pixels tall and taller and one
// below, and the chain takes the first drawing that fits: its two-room
// drawings come first, so a two-room drawing must never serve a pane under 113
// tall, nor a one-room drawing a taller pane.
func TestTheDenseOfficeHasTodaysRooms(t *testing.T) {
	least := layout.MinSize(worldtest.Office().Pack)
	panes := append(layouttest.ShortPanes(), layout.Full(least.W, least.H))
	for _, d := range denseDrawings {
		panes = append(panes, layout.Full(d.w, d.h))
	}
	for _, v := range panes {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(denseFloor))
		if !ok {
			continue
		}
		if n := meetingDoors(today); n != len(today.MeetingRooms) {
			t.Fatalf("premise: today's floor %d at %+v has %d meeting rooms and %d doors in north-south walls",
				denseFloor, v, len(today.MeetingRooms), n)
		}
		got, ok := Scene(worldtest.Office().Pack, denseOffice, v, denseFloor, nil)
		if !ok {
			continue // TestTheDenseOfficeBuildsWhereverTodaysDoes says so
		}
		if n := meetingDoors(got); n != len(today.MeetingRooms) {
			t.Errorf("%s at %+v has %d meeting rooms; today's floor %d has %d",
				denseOffice, v, n, denseFloor, len(today.MeetingRooms))
		}
	}
}

func TestTheDenseOfficeIsExactWhereItWasDrawn(t *testing.T) {
	for _, d := range denseDrawings {
		v := layout.Full(d.w, d.h)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(denseFloor))
		if !ok {
			t.Fatalf("premise: today's floor %d does not lay out at %dx%d", denseFloor, d.w, d.h)
		}
		for _, name := range []string{d.name, denseOffice} {
			got, ok := Scene(worldtest.Office().Pack, name, v, denseFloor, nil)
			if !ok {
				t.Errorf("%s gives no office at %dx%d, where it was drawn", name, d.w, d.h)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %dx%d differs from today's floor %d in %d ways, the first %s: want %s, got %s",
					name, d.w, d.h, denseFloor, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheDenseOfficeIsThisClose(t *testing.T) {
	panes := layouttest.ShortPanes()
	c := Measure(worldtest.Office().Pack, denseOffice, []int{denseFloor}, panes, todaysOffice)
	if c.Unbuilt != 0 {
		t.Errorf("%s gives no office on %d of %d floor-panes", denseOffice, c.Unbuilt, c.Panes)
	}
	same, lane := 0, 0
	for _, v := range panes {
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(denseFloor))
		if !ok {
			continue
		}
		got, ok := Scene(worldtest.Office().Pack, denseOffice, v, denseFloor, nil)
		if !ok {
			continue
		}
		if len(got.HomeDesks) == len(today.HomeDesks) {
			same++
		}
		if got.Lane == today.Lane {
			lane++
		}
	}
	if same < denseSameDeskCount {
		t.Errorf("today's desk count on %d of %d floor-panes; it was %d", same, c.Panes, denseSameDeskCount)
	}
	if lane < denseSameLane {
		t.Errorf("today's lane on %d of %d floor-panes; it was %d", lane, c.Panes, denseSameLane)
	}
	near := c.Identical + c.FurnitureOnly + c.StopsDiffer // the desks, lane, zones, walls and lamps today's
	if near < denseIdenticalOrFurniture {
		t.Errorf("identical or different only in furniture and stops on %d of %d floor-panes; it was %d",
			near, c.Panes, denseIdenticalOrFurniture)
	}
	if same > denseSameDeskCount || lane > denseSameLane || near > denseIdenticalOrFurniture {
		t.Logf("closer than recorded: today's desk count on %d, today's lane on %d, "+
			"identical or furniture and stops only on %d; raise the constants", same, lane, near)
	}
}
