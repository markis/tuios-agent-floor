package layout

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The seeds and widths of the reference's placement sweep the tests here reuse
// (layout/placement_sweep.rs).
const (
	sweepSeeds = 12
	// narrowBandMaxW is the widest of the narrow band, which starts at minLayoutW.
	narrowBandMaxW = 76
)

func TestComputeNeverPanics(t *testing.T) {
	t.Parallel()
	for w := 0; w <= 420; w += stride(7, 35) {
		for h := 0; h <= 260; h += stride(5, 20) {
			for seed := range uint64(4) {
				if s, ok := Compute(worldtest.Office().Pack, Full(w, h), nil, seed); ok && len(s.HomeDesks) == 0 {
					t.Fatalf("%dx%d seed %d: office without desks", w, h, seed)
				}
			}
		}
	}
}

func TestComputeLaysOutAnOfficeThatFitsAndRefusesOneThatDoesNot(t *testing.T) {
	if s, ok := Compute(worldtest.Office().Pack, Full(192, 64), nil, 0); !ok || len(s.HomeDesks) == 0 {
		t.Error("192x64 must lay out at least one desk")
	}
	if _, ok := Compute(worldtest.Office().Pack, Full(10, 10), nil, 0); ok {
		t.Error("10x10 must not lay out")
	}
}

func TestComputeIsDeterministic(t *testing.T) {
	for _, size := range []Size{{192, 64}, {240, 160}, {96, 70}, {320, 180}} {
		for seed := range uint64(5) {
			a := mustCompute(t, Full(size.W, size.H), nil, seed)
			b := mustCompute(t, Full(size.W, size.H), nil, seed)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%v seed %d: two offices differ", size, seed)
			}
		}
	}
}

func TestMinSizeIsTheSmallestViewportThatLaysOut(t *testing.T) {
	if got := MinSize(worldtest.Office().Pack); got != (Size{minLayoutW(worldtest.Office().Pack), minLayoutH(worldtest.Office().Pack)}) {
		t.Errorf("got %v", got)
	}
	// The width floor must hold the wall the sign stood on and the door's slot east of it.
	room := worldtest.Office().Pack.Room()
	if got, want := minLayoutW(worldtest.Office().Pack), signWallW+room.WindowW+room.WindowEdgeMargin; got < want {
		t.Errorf("least width %d under the sign's wall and the door's %d", got, want)
	}
}

// Floors 0..5 lay out five distinct offices: a seed collision here makes
// adjacent floors look identical (layout_golden.rs,
// floor_variant_hash_gives_unique_layouts_per_floor).
func TestFloorVariantHashGivesUniqueLayoutsPerFloor(t *testing.T) {
	seen := make([]*Scene, 0, 5)
	for floor := range 5 {
		l := mustCompute(t, Full(192, 160), new(4), FloorSeed(floor))
		for i, o := range seen {
			if reflect.DeepEqual(o.MeetingRooms, l.MeetingRooms) &&
				reflect.DeepEqual(o.Pantry, l.Pantry) &&
				reflect.DeepEqual(o.HomeDesks, l.HomeDesks) {
				t.Errorf("floors %d and %d lay out alike", i, floor)
			}
		}
		seen = append(seen, l)
	}
}

func TestFloorSeedIsTheFloorTimesTheGoldenGamma(t *testing.T) {
	gamma := uint64(0x9e3779b97f4a7c15)
	for floor, want := range []uint64{0, gamma, 2 * gamma, 3 * gamma} {
		if got := FloorSeed(floor); got != want {
			t.Errorf("floor %d: %#x, want %#x", floor, got, want)
		}
	}
}

// Every variant stands a side room west of the divider, so the whiteboard,
// which hangs by it, needs no gate of its own (the reference checks it at
// compile time).
func TestEveryFloorVariantStandsASideRoom(t *testing.T) {
	for _, v := range floorVariants {
		if !v.hasMeeting() && !v.hasPantryBase() {
			t.Errorf("variant %d has no side room", v)
		}
	}
}

// The lounge is kept exactly while its padded ground ends at or west of the
// door threshold's column: the scan finds the width where the east edge meets
// the column, which is kept, and the width below it, which is dropped.
func TestTheLoungeIsKeptIffItsEastGroundReachesNoFurtherThanTheThreshold(t *testing.T) {
	pack := worldtest.Office().Pack
	type row struct {
		w, east, threshold int
		kept, hasEast      bool
	}
	h := 160
	for seed := range uint64(sweepSeeds) {
		var scan []row
		for w := minLayoutW(pack); w <= narrowBandMaxW; w++ {
			l := mustCompute(t, Full(w, h), nil, seed)
			inner, _ := Full(w, h).Inner()
			plan := newFloorPlan(pack, inner, h, seed)
			east, hasEast := loungeEastGround(pack, couchPos(pack, plan.podGrid.band, plan.topMargin, plan.loungeWestClear))
			scan = append(scan, row{w, east, l.DoorThreshold.X, l.Lounge != nil, hasEast})
		}
		exact := -1
		for i, r := range scan {
			if want := !r.hasEast || r.east <= r.threshold; r.kept != want {
				t.Errorf("%dx%d seed %d: kept %v, east ground %d, threshold %d", r.w, h, seed, r.kept, r.east, r.threshold)
			}
			if exact < 0 && r.kept && r.hasEast && r.east == r.threshold {
				exact = i
			}
		}
		if exact < 0 {
			t.Fatalf("seed %d: no width meets the threshold exactly", seed)
		}
		if exact == 0 {
			t.Fatalf("seed %d: the width below %d falls outside the band", seed, scan[exact].w)
		}
		if below := scan[exact-1]; below.kept || !below.hasEast || below.east <= below.threshold {
			t.Errorf("seed %d: the width below the exact fit must drop the lounge for crossing the threshold: %+v", seed, below)
		}
	}
}

// The couch/door gate reads the column past the lamp's ground AS THE MASK
// STAMPS IT, so it drops the lounge exactly when the lamp would block the
// threshold.
func TestTheLampsEastGroundIsTheColumnPastItsStampedGround(t *testing.T) {
	flanks := loungeFlanksOf(worldtest.Office().Pack, 60)
	lamp := Point{flanks.lampX, 50}
	obs := bareObstacles(160, 96)
	obs.topMargin = 20
	obs.floorLamp = &lamp
	mask := buildWalkableMask(&obs)
	want := firstWalkableEast(t, mask, lamp.X, lamp.Y)
	if got, ok := flanks.eastGround(worldtest.Office().Pack); !ok || got != want {
		t.Errorf("got %d %v, want %d", got, ok, want)
	}
}

// The same pin for the east seat: the gate's column is the first one the mask
// leaves walkable past the couch's seats.
func TestTheCouchsEastGroundIsTheColumnPastItsStampedSeats(t *testing.T) {
	pack := worldtest.Office().Pack
	couch := Point{60, 50}
	obs := bareObstacles(160, 96)
	obs.topMargin = 20
	for _, dx := range seatDX(pack) {
		obs.waypoints = append(obs.waypoints, Waypoint{Pos: Point{couch.X + dx, couch.Y}, Piece: catalogEntry(pack, CatalogName(Couch))})
	}
	mask := buildWalkableMask(&obs)
	want := firstWalkableEast(t, mask, obs.waypoints[len(obs.waypoints)-1].Pos.X, couch.Y)
	if got, ok := couchEastGround(pack, couch); !ok || got != want {
		t.Errorf("got %d %v, want %d", got, ok, want)
	}
}

// An aisle too short or too narrow for a vending machine has none, so the
// printer keeps off nothing there.
func TestAVendingMachineStandsOnlyWhereItsAisleFits(t *testing.T) {
	bareOffice := Bounds{0, 0, u16Max, u16Max}
	stands := func(h, w int) bool {
		_, ok := vendingSpot(worldtest.Office().Pack, Bounds{0, 100, w, h}, 0, 0, nil, bareOffice)
		return ok
	}
	wide := vendingMinAisleW + 1
	if !stands(vendingMinAisleH, wide) {
		t.Error("the least aisle must hold one")
	}
	if stands(vendingMinAisleH-1, wide) {
		t.Error("an aisle too short")
	}
	if stands(vendingMinAisleH, vendingMinAisleW) {
		t.Error("an aisle too narrow")
	}
}

func TestADegradedDenseFloorReadsTheStandardColumnPercent(t *testing.T) {
	degraded := floorGeometry{variant: floorDense}
	if degraded.midXPct() != floorStandard.midXPct() {
		t.Error("a too-short Dense floor degrades to the Standard geometry")
	}
	if !degraded.hasPantry() {
		t.Error("a too-short Dense floor gains a pantry")
	}
	dual := floorGeometry{variant: floorDense, hasDualMeeting: true}
	if dual.midXPct() != floorDense.midXPct() {
		t.Error("a Dense floor that KEEPS both meeting rooms keeps its own column")
	}
	if dual.hasPantry() {
		t.Error("a Dense floor that keeps both meeting rooms has no pantry")
	}
}

// Neither floor carries a SAFETY MARGIN: it catches a floor set too HIGH, which
// on the width axis nothing else can.
func TestNeitherFloorCarriesASafetyMargin(t *testing.T) {
	pack := worldtest.Office().Pack
	room := pack.Room()
	if under := minLayoutW(pack) - 1; bandW(under, widestMidXPct()) >= deskBandMinW(pack) &&
		under >= signWallW+room.WindowW+room.WindowEdgeMargin {
		t.Errorf("the width floor is not tight: %d px still clears the band and the wall", under)
	}
	if under := minLayoutH(pack) - 1; seatsADesk(pack, Bounds{H: under}, under) {
		t.Errorf("the height floor is not tight: %d px still seats a desk", under)
	}
}

// The top margin is WallDepthPct of the canvas, the top inset counting toward
// it, until the inset leaves less than minWallDepth below it: then the top
// margin stands that minimum below the inset.
func TestATopInsetDeeperThanTheWallsSharePinsTheTopMarginAtItsMinimum(t *testing.T) {
	size := Size{150, 218}
	share := Pct(size.H, WallDepthPct)
	var shared, pinned int
	for top := 0; top <= size.H/2; top++ {
		l := mustCompute(t, Viewport{Size: size, Insets: Insets{Top: top}}, nil, 0)
		if top+minWallDepth(officeRoom()) < share {
			if l.TopMargin != share {
				t.Errorf("top %d: the top margin leaves its row: %d, want %d", top, l.TopMargin, share)
			}
			shared++
			continue
		}
		if got := l.TopMargin - l.Inner.Y; got != minWallDepth(officeRoom()) {
			t.Errorf("top %d: margin %d below the inset, want %d", top, got, minWallDepth(officeRoom()))
		}
		pinned++
	}
	if shared == 0 || pinned == 0 {
		t.Errorf("%d on the share, %d pinned", shared, pinned)
	}
}

// A deep top inset pins the top margin and a deep bottom one cuts the floor
// short, so the band below the top margin is short, or gone, while the couch's
// gap follows the floor's south edge: the size gate admits exactly the offices
// whose plan seats a desk.
func TestTheSizeGateAdmitsExactlyTheOfficesThatSeatADesk(t *testing.T) {
	size := Size{150, 240}
	var admitted, refused int
	for inset := range size.H {
		for _, insets := range []Insets{{Top: inset}, {Bottom: inset}} {
			v := Viewport{Size: size, Insets: insets}
			if l, ok := Compute(worldtest.Office().Pack, v, nil, 0); ok {
				if len(l.HomeDesks) == 0 {
					t.Errorf("%+v: a deskless office", insets)
				}
				admitted++
				continue
			}
			refused++
			inner, ok := v.Inner()
			if !ok {
				t.Fatalf("%+v: an area inside the insets", insets)
			}
			if topMarginOf(officeRoom(), size.H, inner.Y) < inner.Bottom() {
				plan := newFloorPlan(worldtest.Office().Pack, inner, size.H, 0)
				if n := len(computePodDesks(worldtest.Office().Pack, nil, plan.podGrid)); n != 0 {
					t.Errorf("%+v: a refused office its plan seats %d at", insets, n)
				}
			}
		}
	}
	if admitted == 0 || refused == 0 {
		t.Errorf("%d admitted, %d refused", admitted, refused)
	}
}

// A top inset that leaves less than the wall's minimum below it on the tallest
// canvas refuses the office rather than overflowing the top margin.
func TestATopInsetAtTheCanvasEdgeIsRefused(t *testing.T) {
	v := Viewport{Size: Size{150, u16Max}, Insets: Insets{Top: u16Max - 1}}
	if _, ok := Compute(worldtest.Office().Pack, v, nil, 0); ok {
		t.Error("must be refused")
	}
}

// Two top insets, 29 and 16, over a bottom of 22: a top inset moves only the
// sky, so the top margin stays on its row, every desk keeps its spot and its
// facing, and the floor's reach is the same, the routing grid tiling from the
// floor's origin.
func TestATopInsetChangeKeepsTheFloorWhereItStands(t *testing.T) {
	at := func(top int) *Scene {
		return mustCompute(t, Viewport{Size: Size{150, 218}, Insets: Insets{Top: top, Bottom: 22}}, nil, 0)
	}
	demo, paired := at(29), at(16)
	if demo.TopMargin != paired.TopMargin {
		t.Errorf("the top margin moved: %d, %d", demo.TopMargin, paired.TopMargin)
	}
	if !reflect.DeepEqual(demo.HomeDesks, paired.HomeDesks) {
		t.Errorf("the desks moved:\n%v\n%v", demo.HomeDesks, paired.HomeDesks)
	}
	for y := demo.TopMargin; y < demo.Inner.Bottom(); y++ {
		for x := demo.Inner.X; x < demo.Inner.Right(); x++ {
			if p := (Point{x, y}); demo.Reachable.Reaches(p) != paired.Reachable.Reaches(p) {
				t.Fatalf("the floor's reach moved at %v", p)
			}
		}
	}
}

// Only this tells seed 11's open plan from a lounge, whose shape it shares.
func TestTheOpenPlanGoldensSeedIsTheOpenPlan(t *testing.T) {
	if got := floorVariantOf(11); got != floorOpenPlan {
		t.Errorf("got variant %d", got)
	}
}

// Today's smallest office is what it was before its gate was solved on each call
// rather than as the package starts: 55 by 45 pixels, and on every bare pane up
// to past the sweep's largest the gate lets through exactly those at least that
// large.
func TestTodaysSmallestOfficeIsWhatItWas(t *testing.T) {
	if got := MinSize(worldtest.Office().Pack); got != (Size{55, 45}) {
		t.Errorf("MinSize() = %v; it was 55x45", got)
	}
	for w := 1; w <= 330; w++ {
		for h := 1; h <= 230; h++ {
			if _, ok := officeArea(worldtest.Office().Pack, Full(w, h)); ok != (w >= 55 && h >= 45) {
				t.Errorf("%dx%d: the gate says %v; it said %v", w, h, ok, !ok)
			}
		}
	}
}

// todaysEntries are today's office's entry points, which compute.go declares:
// the office itself and the smallest pane it lays out on.
var todaysEntries = map[string]bool{"Compute": true, "MinSize": true}

// No non-test file of layout calls today's office: Build, Lift and Differences
// take the floor or scene they work on from their caller, so nothing the program
// runs lays today's office out. compute.go only declares the two. No file is
// exempt as today's own: nothing in layout needs to call them, and most files
// that hold today's placement code (compute.go, pods.go, rooms.go, walls.go,
// mask.go) hold code the program runs too.
func TestNothingInLayoutCallsTodaysOffice(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	declared := 0
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		decls := map[*ast.Ident]bool{}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && todaysEntries[fn.Name.Name] {
				decls[fn.Name] = true
				declared++
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && todaysEntries[id.Name] && !decls[id] {
				t.Errorf("%s names %s, today's office", p, id.Name)
			}
			return true
		})
	}
	if declared != len(todaysEntries) {
		t.Fatalf("premise: found %d of the declarations of %v", declared, todaysEntries)
	}
}
