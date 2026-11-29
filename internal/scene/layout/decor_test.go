package layout

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// allFurniture is every kind, in table order.
var allFurniture = []FurnitureKind{
	Couch, Pantry, PhoneBooth, StandingDesk, VendingMachine, Printer, MeetingSofa, MeetingChair,
	PlantFicus, PlantTall, PlantFlower, PlantSucculent, Whiteboard, Tv, Bookshelf, BulletinBoard,
	ExitSign, MeetingScreen, MeetingSofaBody, MeetingTable, FloorLamp, LoungeSideTable,
	KitchenIsland, IslandStand, SnackShelf, Desk, FishTank, DeskChair, FilingCabinet,
}

var allFacings = []art.Facing{art.North, art.South, art.East, art.West}

type dir struct{ dx, dy int }

var (
	dirN = dir{0, -1}
	dirS = dir{0, 1}
	dirE = dir{1, 0}
	dirW = dir{-1, 0}
)

func TestRepelsPlantsIsExactlyTheSolidNonWaypointBodies(t *testing.T) {
	for _, k := range []FurnitureKind{FishTank, MeetingSofaBody, MeetingTable, KitchenIsland, FloorLamp, LoungeSideTable} {
		if !RepelsPlants(worldtest.Office().Pack, k) {
			t.Errorf("kind %d is a solid body, it must repel plants", k)
		}
	}
	n := 0
	for _, k := range allFurniture {
		if RepelsPlants(worldtest.Office().Pack, k) {
			n++
		}
	}
	if n != 6 {
		t.Errorf("exactly six kinds repel, a new true must be deliberate: got %d", n)
	}
}

func allowed(sides ApproachSides, facing art.Facing) []dir {
	var out []dir
	for _, d := range []dir{dirN, dirS, dirE, dirW} {
		if sides.Allows(facing, d.dx, d.dy) {
			out = append(out, d)
		}
	}
	return out
}

func sameDirs(a, b []dir) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

func TestAllAllowsEverySideForAnyFacing(t *testing.T) {
	for _, f := range allFacings {
		if got := allowed(Def(worldtest.Office().Pack, Pantry).Approach, f); !sameDirs(got, []dir{dirN, dirS, dirE, dirW}) {
			t.Errorf("facing %d: %v", f, got)
		}
	}
	if all := Def(worldtest.Office().Pack, Pantry).Approach; all.Allows(art.South, 1, 1) || all.Allows(art.South, 0, 0) {
		t.Error("a non-unit direction is never allowed")
	}
}

func TestSeatFacingSouthAllowsFrontAndSidesNotBack(t *testing.T) {
	if got := allowed(Def(worldtest.Office().Pack, Couch).Approach, art.South); !sameDirs(got, []dir{dirS, dirE, dirW}) {
		t.Errorf("got %v", got)
	}
}

func TestSeatFacingNorthRotatesToExcludeTheSouthBack(t *testing.T) {
	if got := allowed(Def(worldtest.Office().Pack, Couch).Approach, art.North); !sameDirs(got, []dir{dirN, dirE, dirW}) {
		t.Errorf("got %v", got)
	}
}

func TestDeskExcludesItsSouthFront(t *testing.T) {
	if got := allowed(Def(worldtest.Office().Pack, Desk).Approach, art.South); !sameDirs(got, []dir{dirN, dirE, dirW}) {
		t.Errorf("got %v", got)
	}
	noEast := Def(worldtest.Office().Pack, Desk).Approach
	noEast.E = false
	if got := allowed(noEast, art.South); !sameDirs(got, []dir{dirN, dirW}) {
		t.Errorf("got %v", got)
	}
}

func TestRotationIsABijectionOnSides(t *testing.T) {
	for _, f := range allFacings {
		for _, one := range []dir{dirN, dirS, dirE, dirW} {
			sides := ApproachSides{N: one == dirN, S: one == dirS, E: one == dirE, W: one == dirW}
			if n := len(allowed(sides, f)); n != 1 {
				t.Errorf("facing %d, side %v must rotate to exactly one side, got %d", f, one, n)
			}
		}
	}
}

func TestRotationOfEachFacing(t *testing.T) {
	// Canonical set: only the south front.
	s := ApproachSides{S: true}
	want := map[art.Facing]ApproachSides{
		art.South: {S: true},
		art.North: {N: true},
		art.East:  {E: true},
		art.West:  {W: true},
	}
	for _, f := range allFacings {
		if got := s.Rotated(f); got != want[f] {
			t.Errorf("facing %d: got %+v, want %+v", f, got, want[f])
		}
	}
}

func TestTheDeskRowUsesTheDeskApproachPolicy(t *testing.T) {
	if Def(worldtest.Office().Pack, Desk).Approach != (ApproachSides{N: true, E: true, W: true}) {
		t.Error("desk is approached from the north and sides, never across its front")
	}
}

func TestGroundAlignStaysInsideTheVisualAndFollowsTheDeclaredIntent(t *testing.T) {
	for _, kind := range allFurniture {
		def := Def(worldtest.Office().Pack, kind)
		if !def.HasFootprint {
			continue // no static ground
		}
		fp := def.Footprint
		dx := def.GroundX.Offset(def.Visual.W, fp.W)
		dy := def.GroundY.Offset(def.Visual.H, fp.H)
		if dx+fp.W > def.Visual.W || dy+fp.H > def.Visual.H {
			t.Errorf("kind %d: blocked rect must not poke past the visual box", kind)
		}
		centerException := kind == MeetingSofaBody || kind == FloorLamp
		if def.Visual.H > fp.H && !centerException && def.GroundY != GroundEnd {
			t.Errorf("kind %d: an overhang row must south-anchor unless documented", kind)
		}
		if def.GroundX != GroundCenter {
			t.Errorf("kind %d: first non-Center GroundX, update the field doc", kind)
		}
	}
}

func TestGroundAlignOffsets(t *testing.T) {
	// Center is floor(v/2) - floor(f/2), not floor((v-f)/2): they differ at opposite parity.
	if got := GroundCenter.Offset(12, 9); got != 2 {
		t.Errorf("floor lamp: got %d", got)
	}
	if got := GroundStart.Offset(12, 9); got != 0 {
		t.Errorf("start: got %d", got)
	}
	if got := GroundEnd.Offset(12, 9); got != 3 {
		t.Errorf("end: got %d", got)
	}
}

func TestFurnitureDefInvariantsHoldForEveryRow(t *testing.T) {
	if len(allFurniture) != 29 || int(FurnitureKindCount) != 29 {
		t.Fatalf("Furniture variant added or removed, update the list (and this count): %d, %d", len(allFurniture), FurnitureKindCount)
	}
	for i, f := range allFurniture {
		if int(f) != i {
			t.Fatalf("kind %d listed at %d", f, i)
		}
	}
	for _, f := range allFurniture {
		d := Def(worldtest.Office().Pack, f)
		if d.Dwell != DwellDecor && d.Dwell.RangeMS <= 0 {
			t.Errorf("kind %d: half-broken dwell %+v", f, d.Dwell)
		}
		if d.HasFootprint && (d.Footprint.W > d.Visual.W || d.Footprint.H > d.Visual.H) {
			t.Errorf("kind %d: footprint %v exceeds visual %v", f, d.Footprint, d.Visual)
		}
		expectOccupancy(t, f, d)
		expectPlantPot(t, f, d)
	}
}

// expectOccupancy checks that f's row d occupies, and is exclusive, exactly where
// its kind is.
func expectOccupancy(t *testing.T, f FurnitureKind, d FurnitureDef) {
	t.Helper()
	expectOccupies := slices.Contains([]FurnitureKind{Couch, MeetingSofa, MeetingChair, IslandStand, Desk}, f)
	if d.OccupiesPos != expectOccupies {
		t.Errorf("kind %d: occupies_pos", f)
	}
	expectExclusive := expectOccupies || f == PhoneBooth || f == StandingDesk
	if d.Exclusive != expectExclusive {
		t.Errorf("kind %d: exclusive", f)
	}
	if d.OccupiesPos && !d.Exclusive {
		t.Errorf("kind %d: occupies_pos implies exclusive", f)
	}
	if slices.Contains([]FurnitureKind{MeetingSofa, MeetingChair, IslandStand}, f) && d.HasFootprint {
		t.Errorf("kind %d: seat row must carry no footprint", f)
	}
}

// expectPlantPot checks the pot of f's row d, where it is a plant's.
func expectPlantPot(t *testing.T, f FurnitureKind, d FurnitureDef) {
	t.Helper()
	shared := f == PlantFicus || f == PlantTall
	narrow := f == PlantFlower || f == PlantSucculent
	if shared && (!d.HasFootprint || d.Footprint != Def(worldtest.Office().Pack, PlantFicus).Footprint) {
		t.Errorf("kind %d: plant ground footprint", f)
	}
	if narrow && (!d.HasFootprint || d.Footprint.W >= Def(worldtest.Office().Pack, PlantFicus).Footprint.W) {
		t.Errorf("kind %d: de-shared plant must be narrower than the ficus's", f)
	}
	if shared || narrow {
		if !d.HasFootprint {
			t.Fatalf("kind %d: plant has a pot footprint", f)
		}
		if d.Visual.H <= d.Footprint.H {
			t.Errorf("kind %d: plant must overhang its pot to occlude (visual.h %d > footprint.h %d)", f, d.Visual.H, d.Footprint.H)
		}
	}
}

// Goroutines asking at once for the table of a pack none has asked for are
// given one table, as each pack's layouts are parsed once (blueprint.bundled).
func TestAPacksTableIsBuiltOnceWhoeverAsks(t *testing.T) {
	for range 20 {
		pack, err := art.LoadPack(assets.FS, "themes/office")
		if err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		got := make([]*catalogTable, 32)
		var wg sync.WaitGroup
		for i := range got {
			wg.Go(func() {
				<-start
				got[i] = table(pack)
			})
		}
		close(start)
		wg.Wait()
		tables.Delete(pack)
		for i, tab := range got {
			if tab != got[0] {
				t.Fatalf("goroutine %d was given another table than goroutine 0's", i)
			}
		}
	}
}

// The values the reference table carries, spot-checked row by row where a typo
// would not trip an invariant.
func TestFurnitureTableValues(t *testing.T) {
	type row struct {
		kind      FurnitureKind
		pad       int
		fp        Size
		hasFp     bool
		visual    Size
		dwell     DwellWindow
		gx, gy    GroundAlign
		occupies  bool
		exclusive bool
	}
	rows := []row{
		{Couch, 1, Size{8, 7}, true, Size{8, 7}, DwellWindow{20000, 20000}, GroundCenter, GroundCenter, true, true},
		{Pantry, 1, Size{32, 3}, true, Size{32, 10}, DwellWindow{10000, 8000}, GroundCenter, GroundEnd, false, false},
		{PhoneBooth, 1, Size{7, 3}, true, Size{7, 15}, DwellWindow{8000, 22000}, GroundCenter, GroundEnd, false, true},
		{StandingDesk, 1, Size{8, 3}, true, Size{8, 8}, DwellWindow{8000, 22000}, GroundCenter, GroundEnd, false, true},
		{VendingMachine, 1, Size{7, 3}, true, Size{7, 13}, DwellWindow{4000, 4000}, GroundCenter, GroundEnd, false, false},
		{Printer, 1, Size{7, 3}, true, Size{7, 8}, DwellWindow{4000, 4000}, GroundCenter, GroundEnd, false, false},
		{MeetingSofa, 1, Size{}, false, Size{}, DwellWindow{20000, 20000}, GroundCenter, GroundCenter, true, true},
		{MeetingChair, 1, Size{}, false, Size{7, 7}, DwellWindow{20000, 20000}, GroundCenter, GroundCenter, true, true},
		{PlantFicus, 1, Size{6, 3}, true, Size{6, 7}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{PlantTall, 1, Size{6, 3}, true, Size{6, 10}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{PlantFlower, 1, Size{2, 2}, true, Size{6, 6}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{PlantSucculent, 1, Size{3, 2}, true, Size{5, 4}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{Whiteboard, 1, Size{10, 3}, true, Size{14, 11}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{Tv, 1, Size{6, 2}, true, Size{10, 10}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{Bookshelf, 1, Size{8, 3}, true, Size{8, 12}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{BulletinBoard, 1, Size{}, false, Size{10, 6}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{ExitSign, 1, Size{}, false, Size{5, 3}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{DeskChair, 1, Size{}, false, Size{8, 5}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{FilingCabinet, 1, Size{}, false, Size{4, 6}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{MeetingScreen, 1, Size{14, 3}, true, Size{14, 12}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{MeetingSofaBody, 2, Size{16, 3}, true, Size{20, 7}, DwellDecor, GroundCenter, GroundCenter, false, false},
		{MeetingTable, 2, Size{11, 5}, true, Size{11, 5}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{KitchenIsland, 2, Size{20, 5}, true, Size{20, 7}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{IslandStand, 1, Size{}, false, Size{}, DwellWindow{9000, 9000}, GroundCenter, GroundCenter, true, true},
		{SnackShelf, 1, Size{7, 2}, true, Size{7, 10}, DwellWindow{5000, 5000}, GroundCenter, GroundEnd, false, false},
		{FloorLamp, 1, Size{2, 9}, true, Size{4, 12}, DwellDecor, GroundCenter, GroundCenter, false, false},
		{LoungeSideTable, 1, Size{7, 4}, true, Size{7, 4}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{FishTank, 1, Size{14, 3}, true, Size{14, 11}, DwellDecor, GroundCenter, GroundEnd, false, false},
		{Desk, 2, Size{14, 2}, true, Size{14, 8}, DwellWindow{15000, 15000}, GroundCenter, GroundEnd, true, true},
	}
	if len(rows) != len(allFurniture) {
		t.Fatalf("%d rows for %d kinds", len(rows), len(allFurniture))
	}
	for _, r := range rows {
		d := Def(worldtest.Office().Pack, r.kind)
		got := row{r.kind, d.Pad, d.Footprint, d.HasFootprint, d.Visual, d.Dwell, d.GroundX, d.GroundY, d.OccupiesPos, d.Exclusive}
		if got != r {
			t.Errorf("kind %d:\n got  %+v\n want %+v", r.kind, got, r)
		}
	}
	if DeskGroundW(worldtest.Office().Pack) != 14 || DeskGroundH(worldtest.Office().Pack) != 8 {
		t.Errorf("desk ground %dx%d, want 14x8", DeskGroundW(worldtest.Office().Pack), DeskGroundH(worldtest.Office().Pack))
	}
	if got := Def(worldtest.Office().Pack, Desk).StandClearance(); got != 3 {
		t.Errorf("stand clearance %d", got)
	}
}

func TestApproachSidesOfTheSeatRows(t *testing.T) {
	for _, k := range []FurnitureKind{Couch, MeetingSofa, MeetingChair} {
		if Def(worldtest.Office().Pack, k).Approach != (ApproachSides{S: true, E: true, W: true}) {
			t.Errorf("kind %d", k)
		}
	}
	if Def(worldtest.Office().Pack, IslandStand).Approach != (ApproachSides{N: true, E: true, W: true}) {
		t.Error("island stand takes the bar approach")
	}
	for _, k := range []FurnitureKind{Pantry, PhoneBooth, SnackShelf, Whiteboard} {
		if Def(worldtest.Office().Pack, k).Approach != (ApproachSides{true, true, true, true}) {
			t.Errorf("kind %d", k)
		}
	}
}

func TestRolesMapOntoTheirFurnitureAndPieces(t *testing.T) {
	for _, c := range []struct {
		got, want FurnitureKind
	}{
		{WallBookshelf.Kind(), Bookshelf},
		{WallWhiteboard.Kind(), Whiteboard},
		{PlantKindFlower.Kind(), PlantFlower},
		{PodTv.Kind(), Tv},
		{PodPlantTall.Kind(), PlantTall},
	} {
		if c.got != c.want {
			t.Errorf("got %d, want %d", c.got, c.want)
		}
	}
	if len(PodDecors) != 5 {
		t.Errorf("%d pod decors", len(PodDecors))
	}
	if PodTv.Piece() != art.TvStand || PlantKindFicus.Piece() != art.Plant || WallExitSign.Piece() != art.ExitSign {
		t.Error("piece mapping")
	}
	if catalogEntry(worldtest.Office().Pack, CatalogName(PodPhoneBooth.Kind())).DwellMS == ([2]int{}) {
		t.Error("phone booth is a waypoint")
	}
	if catalogEntry(worldtest.Office().Pack, CatalogName(PodTv.Kind())).DwellMS != ([2]int{}) {
		t.Error("tv is pure decor")
	}
	if !WallBookshelf.StandsOnFloor(worldtest.Office().Pack) || WallBulletinBoard.StandsOnFloor(worldtest.Office().Pack) {
		t.Error("only a wall decor with a footprint stands on the floor")
	}
}

func TestPointSeedPackingIsFrozen(t *testing.T) {
	if got, want := pointSeed(Point{X: 13, Y: 5}, 3), uint64(10)<<32|5; got != want {
		t.Errorf("got %#x, want %#x", got, want)
	}
}

func TestSeatCentreNudgeStaysWithinTwoPixelsOfTheDeskMiddle(t *testing.T) {
	inner := Bounds{X: 4, Y: 0, W: 200, H: 100}
	seen := map[int]bool{}
	for x := 4; x < 200; x += 3 {
		for y := 10; y < 90; y += 7 {
			desk := Point{x, y}
			c := seatCenterX(worldtest.Office().Pack, desk, inner)
			off := c - (x + Def(worldtest.Office().Pack, Desk).Visual.W/2)
			if off < -2 || off > 2 {
				t.Fatalf("desk %v: nudge %d out of range", desk, off)
			}
			seen[off] = true
		}
	}
	if len(seen) != 5 {
		t.Errorf("only %d of the 5 nudges occur", len(seen))
	}
}

// A north-facing seat lies no higher than a walker's sprite top, or its seated
// sprite's top-left would clamp and land off its chair. The office's room keeps
// it there, its seat on the walking row, and the pack refuses a room whose
// seat lies higher.
func TestANorthSitterLandsOnItsChair(t *testing.T) {
	if room := officeRoom(); room.DeskWalkYOffBack != room.WalkingYOff {
		t.Errorf("the office's north seat is %d rows south of its desk, want the walking row, %d",
			room.DeskWalkYOffBack, room.WalkingYOff)
	}
	_, err := officePackWhere(t, "desk_walk_y_off_back = 12 ", "desk_walk_y_off_back = 11 ")
	if err == nil || !strings.Contains(err.Error(), "desk_walk_y_off_back 11 is less than walking_y_off 12") {
		t.Errorf("a pack seating a north sitter above its chair loads, or is refused for something else: %v", err)
	}
}

func TestDeskWalkAnchorAndSeatRow(t *testing.T) {
	desk := Point{X: 30, Y: 40}
	inner := Bounds{X: 0, Y: 0, W: 200, H: 100}
	if got := DeskSeatRow(officeRoom(), desk, art.North); got != 40+WalkingYOff {
		t.Errorf("north: %d", got)
	}
	for _, f := range []art.Facing{art.South, art.East, art.West} {
		if got := DeskSeatRow(officeRoom(), desk, f); got != 40+DeskWalkYOff {
			t.Errorf("facing %d: %d", f, got)
		}
	}
	a := DeskWalkAnchorFacing(worldtest.Office().Pack, desk, art.South, inner)
	if a.X != seatCenterX(worldtest.Office().Pack, desk, inner) || a.Y != 44 {
		t.Errorf("anchor %v", a)
	}
}

func TestSeatedFootCell(t *testing.T) {
	pos := Point{X: 50, Y: 60}
	piece := func(k FurnitureKind) *art.Furniture { return catalogEntry(worldtest.Office().Pack, CatalogName(k)) }
	for _, k := range []FurnitureKind{Couch, MeetingSofa, MeetingChair} {
		got, ok := seatedFootCell(officeRoom(), piece(k), pos)
		if !ok || got != (Point{50, 65}) {
			t.Errorf("kind %d: %v %v", k, got, ok)
		}
	}
	if got, ok := seatedFootCell(officeRoom(), piece(IslandStand), pos); !ok || got != pos {
		t.Errorf("island stand: %v %v", got, ok)
	}
	if _, ok := seatedFootCell(officeRoom(), piece(PhoneBooth), pos); ok {
		t.Error("an obstacle has no seated foot cell")
	}
	if got := SeatedSortRow(officeRoom(), pos); got != 62 {
		t.Errorf("seated sort row %d", got)
	}
}

func TestTheOfficeRoomHoldsTodaysLayoutSpacings(t *testing.T) {
	room := officeRoom()
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"SeatNudgePx", room.SeatNudgePx, 2},
		{"ChairBackTopDY", room.ChairBackTopDY, 6},
		{"MeetingChairTableDX", room.MeetingChairTableDX, 9},
		{"PodDecorBaseDY", room.PodDecorBaseDY, 4},
	} {
		if c.got != c.want {
			t.Errorf("Room.%s is %d, want %d", c.name, c.got, c.want)
		}
	}
}

// The nudge's reach is the room's: with none, a seat is its desk's middle.
func TestTheSeatNudgeComesFromTheRoom(t *testing.T) {
	pack, err := officePackWhere(t, "seat_nudge_px = 2 ", "seat_nudge_px = 0 ")
	if err != nil {
		t.Fatal(err)
	}
	inner := Bounds{X: 4, Y: 0, W: 200, H: 100}
	for seed := range 50 {
		desk := Point{4 + seed*3, 10 + seed*7}
		want := desk.X + Def(pack, Desk).Visual.W/2
		if got := seatCenterX(pack, desk, inner); got != want {
			t.Fatalf("desk %v: seat at %d, want the un-nudged %d", desk, got, want)
		}
	}
}
