package floor

import (
	"math"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The office a 192x80 terminal shows, its last row the footer's.
const (
	sweepW = 192
	sweepH = 158
)

// terminal is the office a cols x rows terminal shows: two pixels a row, the last
// row the footer's (tui/renderer.rs scene_buf_size).
func terminal(cols, rows int) layout.Viewport {
	return layout.Full(cols, 2*max(rows-1, 0))
}

// desksAt is the desks of floor's office on v with no layout chosen, the layout
// office's, computed on its own.
func desksAt(v layout.Viewport, floor int) int {
	s, ok := blueprint.Scene(worldtest.Office().Pack, blueprint.Office, v, floor, nil)
	if !ok {
		return 0
	}
	return len(s.HomeDesks)
}

// every is n on every floor.
func every(n int) [agent.MaxFloors]int {
	var caps [agent.MaxFloors]int
	for i := range caps {
		caps[i] = n
	}
	return caps
}

func TestCapacityForNormalTerminal(t *testing.T) {
	if got := Capacities(worldtest.Office().Pack, terminal(192, 48), 0, ""); got[0] <= 0 {
		t.Errorf("got %v", got)
	}
}

func TestCapacityForSmallTerminal(t *testing.T) {
	if got := Capacities(worldtest.Office().Pack, terminal(80, 35), 0, ""); got[0] <= 0 {
		t.Errorf("80x35 should fit at least one desk, got %v", got)
	}
}

func TestCapacityForTinyTerminalReturnsZero(t *testing.T) {
	if got := Capacities(worldtest.Office().Pack, terminal(10, 10), 0, ""); got != every(0) {
		t.Errorf("got %v", got)
	}
}

func TestCapacityForZeroRowsReturnsZero(t *testing.T) {
	if got := Capacities(worldtest.Office().Pack, terminal(192, 0), 0, ""); got != every(0) {
		t.Errorf("got %v", got)
	}
}

// The least office the notice advertises seats someone on every floor, and one
// row or column less seats nobody.
func TestTheAdvertisedMinimumSeatsSomeoneThroughTheBootCapacityPath(t *testing.T) {
	least := leastPane(t)
	rows := (least.H + 1) / 2
	for floor, n := range Capacities(worldtest.Office().Pack, terminal(least.W, rows+1), 0, "") {
		if n <= 0 {
			t.Errorf("the advertised minimum %dx%d seats no one on floor %d", least.W, rows+1, floor)
		}
	}
	for _, v := range []layout.Viewport{terminal(least.W-1, rows+1), terminal(least.W, rows)} {
		if got := Capacities(worldtest.Office().Pack, v, 0, ""); got != every(0) {
			t.Errorf("%v is under the minimum, got %v", v.Size, got)
		}
	}
}

func TestCapacityMatchesRendererFormula(t *testing.T) {
	s, ok := blueprint.Scene(worldtest.Office().Pack, blueprint.Office, layout.Full(160, 98), 0, nil)
	if !ok {
		t.Fatal("160x50 cells lay out")
	}
	if got, want := Capacities(worldtest.Office().Pack, terminal(160, 50), 0, "")[0], len(s.HomeDesks); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestSeedCanProduceDistinctCapacities(t *testing.T) {
	for _, cols := range []int{120, 140, 160, 180, 200, 220, 240} {
		for _, rows := range []int{30, 36, 40, 48, 56, 64} {
			if caps := Capacities(worldtest.Office().Pack, terminal(cols, rows), 0, ""); caps != every(caps[0]) {
				return
			}
		}
	}
	t.Error("no terminal size in the swept range gives two floors different capacities")
}

// The interactive half of resolve_boot_caps: the cap takes desks from every
// floor, and none leaves them as measured.
func TestResolveBootCapsHeadlessHonorsCapUnclampedInteractiveClamps(t *testing.T) {
	measured := Capacities(worldtest.Office().Pack, terminal(192, 48), 0, "")
	for floor, n := range measured {
		if n <= 4 {
			t.Fatalf("floor %d seats %d, want more than 4", floor, n)
		}
	}
	if got := Capacities(worldtest.Office().Pack, terminal(192, 48), 4, ""); got != every(4) {
		t.Errorf("got %v", got)
	}
	// A cap nobody can mean is no cap.
	for _, most := range []int{-1, math.MinInt} {
		if got := Capacities(worldtest.Office().Pack, terminal(192, 48), most, ""); got != measured {
			t.Errorf("most %d: got %v, want %v", most, got, measured)
		}
	}
}

func TestFloorCapacitiesUsesEachFloorSeed(t *testing.T) {
	got := Capacities(worldtest.Office().Pack, terminal(192, 48), 0, "")
	for floor, n := range got {
		if want := desksAt(terminal(192, 48), floor); n != want {
			t.Errorf("floor %d: %d, want %d", floor, n, want)
		}
	}
	if got == every(got[0]) {
		t.Error("premise: the floors of this size differ, so the seeds are told apart")
	}
}

func TestExplicitCapClampsToLayoutCapacityNotAbove(t *testing.T) {
	base := Capacities(worldtest.Office().Pack, terminal(192, 48), 0, "")
	most := 0
	for _, n := range base {
		most = max(most, n)
	}
	if got := Capacities(worldtest.Office().Pack, terminal(192, 48), most+100, ""); got != base {
		t.Errorf("a cap above the layout must not add desks: %v, want %v", got, base)
	}
	if got := Capacities(worldtest.Office().Pack, terminal(192, 48), 1, ""); got != every(1) {
		t.Errorf("got %v", got)
	}
	if got := Capacities(worldtest.Office().Pack, terminal(192, 48), math.MaxInt, ""); got != base {
		t.Errorf("got %v, want %v", got, base)
	}
}

// A cap between two floors' own desks takes only from the floor with more.
func TestACapTakesOnlyFromTheFloorsOverIt(t *testing.T) {
	base := Capacities(worldtest.Office().Pack, terminal(192, 48), 0, "")
	least, most := base[0], base[0]
	for _, n := range base {
		least, most = min(least, n), max(most, n)
	}
	if least == most {
		t.Fatalf("premise: the floors differ, got %v", base)
	}
	for floor, n := range Capacities(worldtest.Office().Pack, terminal(192, 48), least, "") {
		if n != min(base[floor], least) {
			t.Errorf("floor %d: %d, want %d", floor, n, min(base[floor], least))
		}
	}
	for floor, n := range Capacities(worldtest.Office().Pack, terminal(192, 48), most-1, "") {
		if n != min(base[floor], most-1) {
			t.Errorf("floor %d: %d, want %d", floor, n, min(base[floor], most-1))
		}
	}
}

func TestFloorCapacityClampsToZeroOnATooSmallBuffer(t *testing.T) {
	if got := Capacities(worldtest.Office().Pack, layout.Full(3, 3), 0, ""); got != every(0) {
		t.Errorf("got %v", got)
	}
	if got := Capacities(worldtest.Office().Pack, layout.Full(192, 160), 0, ""); got[0] <= 0 {
		t.Errorf("got %v", got)
	}
}

// Under top and side insets a floor seats what the bare canvas of its width
// does, a top inset moving only the sky, and an area narrower than the minimum
// seats no one, though the whole viewport would.
func TestFloorCapacityUnderTopAndSideInsetsSeatsWhatTheBareCanvasDoes(t *testing.T) {
	pack := worldtest.Office().Pack
	in := layout.Insets{Top: 9, Right: 7, Left: 5}
	inside := func(w, h int) layout.Viewport {
		return layout.Viewport{Size: layout.Size{W: w + in.Left + in.Right, H: h + in.Top + in.Bottom}, Insets: in}
	}
	office := inside(192, 160)
	got, want := Capacities(pack, office, 0, ""), Capacities(pack, layout.Full(192, office.Size.H), 0, "")
	if got != want || got[0] == 0 {
		t.Errorf("got %v, want %v", got, want)
	}
	least := leastPane(t)
	under := inside(least.W-1, least.H)
	if got := Capacities(pack, under, 0, ""); got != every(0) {
		t.Errorf("got %v", got)
	}
	if got := Capacities(pack, layout.Full(under.Size.W, under.Size.H), 0, ""); got[0] <= 0 {
		t.Errorf("the whole viewport seats someone, got %v", got)
	}
}

// The sizes the brief names, in pixels: no office, no office, and two with one,
// each floor what its own layout has.
func TestCapacitiesOfFourSizes(t *testing.T) {
	for _, tc := range []struct {
		w, h   int
		office bool
	}{{1, 1, false}, {20, 12, false}, {226, 148, true}, {1000, 800, true}} {
		v := layout.Full(tc.w, tc.h)
		for floor, n := range Capacities(worldtest.Office().Pack, v, 0, "") {
			if want := desksAt(v, floor); n != want || (n > 0) != tc.office {
				t.Errorf("%dx%d floor %d: %d desks, want %d (an office: %v)", tc.w, tc.h, floor, n, want, tc.office)
			}
		}
	}
}

// A viewport no painter draws seats no one, whatever the layout would make of it.
// Today's office (layout.Compute) panicked under an inset below 0 (the first four
// did) and did not end on a size no screen has.
func TestAViewportNoPainterDrawsSeatsNoOne(t *testing.T) {
	inset := func(w, h, top, right, bottom, left int) layout.Viewport {
		return layout.Viewport{
			Size:   layout.Size{W: w, H: h},
			Insets: layout.Insets{Top: top, Right: right, Bottom: bottom, Left: left},
		}
	}
	for _, v := range []layout.Viewport{
		inset(212, 322, -72, -112, -132, -7),
		inset(34, 276, -69, -106, -124, -93),
		inset(40, 204, -50, 29, 15, -119),
		inset(8, 87, 30, 45, -135, -137),
		inset(226, 148, -1, 0, 0, 0),
		inset(226, 148, 0, -1, 0, 0),
		inset(226, 148, 0, 0, -1, 0),
		inset(226, 148, 0, 0, 0, -1),
		inset(226, 148, math.MinInt, math.MinInt, math.MinInt, math.MinInt),
		inset(226, 148, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt),
		inset(math.MinInt, math.MinInt, 1, 1, 1, 1),
		// Less the inset, these wrap around to a side as long as an int is.
		inset(math.MinInt, 148, 0, 0, 0, 1),
		inset(226, math.MinInt, 1, 0, 0, 0),
		layout.Full(math.MaxInt, math.MaxInt),
		layout.Full(1<<32, 1<<32),
		layout.Full(math.MaxInt, 60),
		layout.Full(60, math.MaxInt),
		layout.Full(65_535, 65_535),
		layout.Full(1025, 1024),
		layout.Full(0, 0),
		layout.Full(226, 0),
		layout.Full(0, 148),
		layout.Full(-226, -148),
		layout.Full(-1, 1),
	} {
		if got := Capacities(worldtest.Office().Pack, v, 0, ""); got != every(0) {
			t.Errorf("%+v: got %v", v, got)
		}
	}
}

// The bound is on the area, so a screen as large as the app lets one be is drawn,
// however thin, and one past it is not.
func TestTheLargestViewportAPainterDraws(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		want bool
	}{
		{1000, 800, true},
		{1024, 1024, true},
		{1025, 1024, false},
		{1024, 1025, false},
		{1 << 14, 64, true},
		{1<<14 + 1, 64, false},
		{64, 1 << 14, true},
		{64, 1<<14 + 1, false},
		{1 << 20, 1, true},
		{1, 1 << 20, true},
	} {
		if got := drawable(layout.Full(tc.w, tc.h)); got != tc.want {
			t.Errorf("%dx%d: %v, want %v", tc.w, tc.h, got, tc.want)
		}
	}
	// No side of one reaches past what a layout's coordinates hold, where it lays
	// out: those are two bytes in the reference, and layout.Pct wraps there.
	least := leastPane(t)
	if w, h := maxPixels/least.H, maxPixels/least.W; max(w, h) > math.MaxUint16 {
		t.Errorf("an office may be %d wide or %d tall", w, h)
	}
}

// No office of a screen's size panics, insets and all, and the floors of one
// screen lay out together: the size gate knows no seed.
func TestCapacitiesNeverPanic(t *testing.T) {
	offices, refused := 0, 0
	for _, w := range []int{1, 55, 56, 90, 168, 420} {
		for _, h := range []int{1, 57, 80, 116, 260} {
			for _, in := range []layout.Insets{{}, {Top: 12, Right: 3, Bottom: 5, Left: 9}, {Top: h, Left: w}, {Bottom: h / 4}} {
				v := layout.Viewport{Size: layout.Size{W: w, H: h}, Insets: in}
				caps := Capacities(worldtest.Office().Pack, v, 0, "")
				if caps[0] > 0 {
					offices++
				} else {
					refused++
				}
				for floor, n := range caps {
					if n < 0 || (n == 0) != (caps[0] == 0) {
						t.Errorf("%+v: floor %d of %v", v, floor, caps)
					}
				}
			}
		}
	}
	if offices == 0 || refused == 0 {
		t.Errorf("%d offices, %d refused", offices, refused)
	}
}

// A shrunk terminal lowers what the agents are seated against, which re-seats
// whoever it displaces.
func TestAShrunkTerminalLowersThePublishedCapacity(t *testing.T) {
	var sweep Sweep
	caps, _ := sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH), 0, "")
	big, small := caps[0], desksAt(layout.Full(sweepW/2, sweepH), 0)
	if small >= big || small <= 0 {
		t.Fatalf("premise: %d to %d", big, small)
	}
	if caps, _ = sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW/2, sweepH), 0, ""); caps[0] != small {
		t.Errorf("got %d, want %d", caps[0], small)
	}
}

func TestARepeatFrameServesTheMemoInsteadOfRecomputing(t *testing.T) {
	pack := worldtest.Office().Pack
	var sweep Sweep
	first, fresh := sweep.Capacities(pack, layout.Full(sweepW, sweepH), 0, "")
	if !fresh {
		t.Error("the first frame computes")
	}
	again, fresh := sweep.Capacities(pack, layout.Full(sweepW, sweepH), 0, "")
	if fresh {
		t.Error("an unchanged frame must skip the whole sweep")
	}
	if again != first {
		t.Errorf("the memo serves %v, want %v", again, first)
	}
	if allocs := testing.AllocsPerRun(10, func() { sweep.Capacities(pack, layout.Full(sweepW, sweepH), 0, "") }); allocs != 0 {
		t.Errorf("an unchanged frame allocates %v times", allocs)
	}
}

func TestAResizeOrANewCapRecomputes(t *testing.T) {
	var sweep Sweep
	sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH), 0, "")
	if _, fresh := sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH-2), 0, ""); !fresh {
		t.Error("a resize recomputes")
	}
	if _, fresh := sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH-2), 4, ""); !fresh {
		t.Error("a different desk cap recomputes")
	}
	inset := layout.Viewport{Size: layout.Size{W: sweepW, H: sweepH - 2}, Insets: layout.Insets{Bottom: 2}}
	if _, fresh := sweep.Capacities(worldtest.Office().Pack, inset, 4, ""); !fresh {
		t.Error("an inset recomputes")
	}
}

// The first frame of a screen too small for an office, which is the zero value
// of what a Sweep remembers, computes too.
func TestAnEmptyFirstFrameComputes(t *testing.T) {
	var sweep Sweep
	if caps, fresh := sweep.Capacities(worldtest.Office().Pack, layout.Viewport{}, 0, ""); !fresh || caps != every(0) {
		t.Errorf("got %v, fresh %v", caps, fresh)
	}
	if _, fresh := sweep.Capacities(worldtest.Office().Pack, layout.Viewport{}, 0, ""); fresh {
		t.Error("the second does not")
	}
}

func TestPublishedCapacitiesAreThePerFloorAutoCapacityClampedByTheCap(t *testing.T) {
	var sweep Sweep
	caps, _ := sweep.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH), 0, "")
	for floor, n := range caps {
		if want := desksAt(layout.Full(sweepW, sweepH), floor); n != want || n <= 0 {
			t.Errorf("floor %d: %d, want %d and someone seated", floor, n, want)
		}
	}
	var capped Sweep
	if caps, _ := capped.Capacities(worldtest.Office().Pack, layout.Full(sweepW, sweepH), 3, ""); caps != every(3) {
		t.Errorf("got %v, want 3 on every floor", caps)
	}
}

func BenchmarkCapacities(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		if caps := Capacities(worldtest.Office().Pack, layout.Full(226, 148), 0, ""); caps[0] == 0 {
			b.Fatal("no office")
		}
	}
}

// A floor seats as many as the chosen layout's office of it has desks, at most
// the cap; and a Sweep computes again when only the layout changes.
func TestCapacitiesAreTheChosenLayouts(t *testing.T) {
	pack := worldtest.Office().Pack
	if err := blueprint.Load(pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	v := layout.Full(sweepW, sweepH)
	for _, most := range []int{0, 3} {
		for floor, n := range Capacities(pack, v, most, "open-floor") {
			s, ok := blueprint.Scene(pack, "open-floor", v, floor, nil)
			if !ok {
				t.Fatalf("open-floor does not lay out at %v", v.Size)
			}
			want := len(s.HomeDesks)
			if most > 0 {
				want = min(want, most)
			}
			if n != want {
				t.Errorf("cap %d, floor %d: %d desks, want %d", most, floor, n, want)
			}
		}
	}
	if got := Capacities(pack, layout.Full(40, 30), 0, "open-floor"); got != every(0) {
		t.Errorf("open-floor at 40x30 seats %v", got)
	}
	if got := Capacities(pack, v, 0, "nope"); got != every(0) {
		t.Errorf("a layout there is not seats %v", got)
	}
	var sweep Sweep
	office, _ := sweep.Capacities(pack, v, 0, "")
	open, fresh := sweep.Capacities(pack, v, 0, "open-floor")
	if !fresh || open != Capacities(pack, v, 0, "open-floor") {
		t.Errorf("another layout: %v, fresh %v; want open-floor's %v, computed", open, fresh, Capacities(pack, v, 0, "open-floor"))
	}
	if open == office {
		t.Errorf("premise: open-floor and the office with no layout chosen both seat %v", open)
	}
	if again, fresh := sweep.Capacities(pack, v, 0, ""); !fresh || again != office {
		t.Errorf("no layout chosen again: %v, fresh %v; want %v, computed", again, fresh, office)
	}
}

// With no layout chosen, a floor at each of the three reference panes seats as
// many desks as today's office did there, capped or not: there each office
// file's desk count is today's, on every floor of the building.
func TestNoLayoutChosenSeatsTodaysDeskCountsAtTheReferencePanes(t *testing.T) {
	for _, v := range []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148)} {
		for _, most := range []int{0, 3} {
			for floor, n := range Capacities(worldtest.Office().Pack, v, most, "") {
				today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
				if !ok {
					t.Fatalf("%dx%d floor %d: premise: today's office lays out", v.Size.W, v.Size.H, floor)
				}
				want := len(today.HomeDesks)
				if most > 0 {
					want = min(want, most)
				}
				if n != want {
					t.Errorf("%dx%d floor %d, cap %d: %d desks; today's office seated %d", v.Size.W, v.Size.H, floor, most, n, want)
				}
			}
		}
	}
}

// leastPane is the size of the smallest pane the office with no layout chosen
// lays out on (blueprint.MinSize), failing t where it has none.
func leastPane(t *testing.T) layout.Size {
	t.Helper()
	v, ok := blueprint.MinSize(worldtest.Office().Pack, "")
	if !ok {
		t.Fatal(`blueprint.MinSize("") is none`)
	}
	return v.Size
}
