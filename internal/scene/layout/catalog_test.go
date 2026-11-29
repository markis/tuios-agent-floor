package layout

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func TestEveryKindHasItsCatalogEntry(t *testing.T) {
	cat := worldtest.Office().Pack.Catalog()
	seen := map[string]FurnitureKind{}
	for kind := range FurnitureKindCount {
		name := CatalogName(kind)
		if _, ok := cat[name]; !ok {
			t.Errorf("kind %d: the catalog has no entry %q", kind, name)
		}
		if other, dup := seen[name]; dup {
			t.Errorf("kinds %d and %d share the entry %q", other, kind, name)
		}
		seen[name] = kind
	}
}

// Every catalog entry is some kind's, or one the office lays by its name, or
// one drawn from [sprites] art, which only a layout file places (blueprint holds
// each to a built-in layout that does).
func TestNoCatalogEntryIsAStray(t *testing.T) {
	known := map[string]bool{}
	for _, name := range catalogNames {
		known[name] = true
	}
	for _, name := range []string{
		areaRugEntry, doormatEntry, runnerEntry, waterCoolerEntry, trashBinEntry,
		coatRackEntry, noticeBoardEntry, whiteboardWallEntry, loungeCouchEntry, pantryCounterSmallEntry,
	} {
		known[name] = true
	}
	for name, e := range worldtest.Office().Pack.Catalog() {
		if !known[name] && !e.HasSprite {
			t.Errorf("the catalog entry %q is no kind's and no named entry", name)
		}
	}
}

// The wall whiteboard is the aisle's whiteboard pinned by its corner and still:
// the same sprite and numbers, no loop.
func TestTheWallWhiteboardIsTheAislesHungStill(t *testing.T) {
	cat := worldtest.Office().Pack.Catalog()
	aisle, wall := cat[CatalogName(Whiteboard)], cat[whiteboardWallEntry]
	if wall == nil {
		t.Fatalf("the catalog has no entry %q", whiteboardWallEntry)
	}
	if wall.Sprite != aisle.Sprite || defOf(wall) != defOf(aisle) {
		t.Errorf("the wall whiteboard is %+v, the aisle's %+v", wall, aisle)
	}
	if wall.Pivot != "top_left" || aisle.Pivot != "center" {
		t.Errorf("pivots: wall %q, aisle %q", wall.Pivot, aisle.Pivot)
	}
	if wall.Has(art.TraitLoop) || !aisle.Has(art.TraitLoop) {
		t.Errorf("loop: wall %v, aisle %v", wall.Has(art.TraitLoop), aisle.Has(art.TraitLoop))
	}
}

// Every fixture with a catalog entry is pinned as the entry's pivot says.
func TestAFixtureIsPinnedAsItsEntrySays(t *testing.T) {
	pivots := map[string]Pivot{"center": PivotCenter, "top_left": PivotTopLeft}
	cat := worldtest.Office().Pack.Catalog()
	wrong := map[string]string{}
	for _, wh := range [][2]int{{226, 150}, {100, 80}} {
		for floor := range 5 {
			s := mustCompute(t, Full(wh[0], wh[1]), nil, FloorSeed(floor))
			for _, f := range s.Fixtures() {
				e, ok := cat[f.Furniture]
				if f.Furniture == "" || !ok {
					continue // paint's TestEveryFixtureButTheEnginesNamesItsPiece reports a stray name
				}
				if want, ok := pivots[e.Pivot]; (!ok || f.Pivot != want) && wrong[e.Name] == "" {
					wrong[e.Name] = fmt.Sprintf("%dx%d floor %d: fixture kind %d is pinned %d, its entry says %q",
						wh[0], wh[1], floor, f.Kind, f.Pivot, e.Pivot)
				}
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(wrong)) {
		t.Errorf("%s: %s", name, wrong[name])
	}
}

func TestTheCatalogSaysWhatTheTableSays(t *testing.T) {
	cat := worldtest.Office().Pack.Catalog()
	for kind := range FurnitureKindCount {
		name := CatalogName(kind)
		f, ok := cat[name]
		if !ok {
			continue // the test above reports it
		}
		if got, want := defOf(f), legacyDefs[kind]; got != want {
			t.Errorf("%s: catalog says %+v, the frozen table says %+v", name, got, want)
		}
		if got, want := f.Has(art.TraitPlantRepel), legacyRepels[kind]; got != want {
			t.Errorf("%s: plant_repel is %v, the frozen table says %v", name, got, want)
		}
	}
}

// legacyDefs is the furniture table as it stood when it was a Go switch,
// frozen as plain numbers: the one sanctioned restatement of the catalog.
var legacyDefs = [FurnitureKindCount]FurnitureDef{
	Couch: {
		Pad:          1,
		Footprint:    Size{8, 7},
		Visual:       Size{8, 7},
		HasFootprint: true,
		OccupiesPos:  true,
		Exclusive:    true,
		Dwell:        DwellWindow{20000, 20000},
		Approach:     ApproachSides{N: false, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	Pantry: {
		Pad:          1,
		Footprint:    Size{32, 3},
		Visual:       Size{32, 10},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{10000, 8000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	PhoneBooth: {
		Pad:          1,
		Footprint:    Size{7, 3},
		Visual:       Size{7, 15},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    true,
		Dwell:        DwellWindow{8000, 22000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	StandingDesk: {
		Pad:          1,
		Footprint:    Size{8, 3},
		Visual:       Size{8, 8},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    true,
		Dwell:        DwellWindow{8000, 22000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	VendingMachine: {
		Pad:          1,
		Footprint:    Size{7, 3},
		Visual:       Size{7, 13},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{4000, 4000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	Printer: {
		Pad:          1,
		Footprint:    Size{7, 3},
		Visual:       Size{7, 8},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{4000, 4000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	MeetingSofa: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{0, 0},
		HasFootprint: false,
		OccupiesPos:  true,
		Exclusive:    true,
		Dwell:        DwellWindow{20000, 20000},
		Approach:     ApproachSides{N: false, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	MeetingChair: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{7, 7},
		HasFootprint: false,
		OccupiesPos:  true,
		Exclusive:    true,
		Dwell:        DwellWindow{20000, 20000},
		Approach:     ApproachSides{N: false, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	PlantFicus: {
		Pad:          1,
		Footprint:    Size{6, 3},
		Visual:       Size{6, 7},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	PlantTall: {
		Pad:          1,
		Footprint:    Size{6, 3},
		Visual:       Size{6, 10},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	PlantFlower: {
		Pad:          1,
		Footprint:    Size{2, 2},
		Visual:       Size{6, 6},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	PlantSucculent: {
		Pad:          1,
		Footprint:    Size{3, 2},
		Visual:       Size{5, 4},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	Whiteboard: {
		Pad:          1,
		Footprint:    Size{10, 3},
		Visual:       Size{14, 11},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	Tv: {
		Pad:          1,
		Footprint:    Size{6, 2},
		Visual:       Size{10, 10},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	Bookshelf: {
		Pad:          1,
		Footprint:    Size{8, 3},
		Visual:       Size{8, 12},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	BulletinBoard: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{10, 6},
		HasFootprint: false,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	ExitSign: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{5, 3},
		HasFootprint: false,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	MeetingScreen: {
		Pad:          1,
		Footprint:    Size{14, 3},
		Visual:       Size{14, 12},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	MeetingSofaBody: {
		Pad:          2,
		Footprint:    Size{16, 3},
		Visual:       Size{20, 7},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	MeetingTable: {
		Pad:          2,
		Footprint:    Size{11, 5},
		Visual:       Size{11, 5},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	FloorLamp: {
		Pad:          1,
		Footprint:    Size{2, 9},
		Visual:       Size{4, 12},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	LoungeSideTable: {
		Pad:          1,
		Footprint:    Size{7, 4},
		Visual:       Size{7, 4},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	KitchenIsland: {
		Pad:          2,
		Footprint:    Size{20, 5},
		Visual:       Size{20, 7},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	IslandStand: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{0, 0},
		HasFootprint: false,
		OccupiesPos:  true,
		Exclusive:    true,
		Dwell:        DwellWindow{9000, 9000},
		Approach:     ApproachSides{N: true, S: false, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
	},

	SnackShelf: {
		Pad:          1,
		Footprint:    Size{7, 2},
		Visual:       Size{7, 10},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{5000, 5000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	Desk: {
		Pad:          2,
		Footprint:    Size{14, 2},
		Visual:       Size{14, 8},
		HasFootprint: true,
		OccupiesPos:  true,
		Exclusive:    true,
		Dwell:        DwellWindow{15000, 15000},
		Approach:     ApproachSides{N: true, S: false, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	FishTank: {
		Pad:          1,
		Footprint:    Size{14, 3},
		Visual:       Size{14, 11},
		HasFootprint: true,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	DeskChair: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{8, 5},
		HasFootprint: false,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},

	FilingCabinet: {
		Pad:          1,
		Footprint:    Size{0, 0},
		Visual:       Size{4, 6},
		HasFootprint: false,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{0, 0},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundEnd,
	},
}

var legacyRepels = [FurnitureKindCount]bool{
	MeetingSofaBody: true,
	MeetingTable:    true,
	FloorLamp:       true,
	LoungeSideTable: true,
	KitchenIsland:   true,
	FishTank:        true,
}

func TestDefIsTheCatalogs(t *testing.T) {
	for kind := range FurnitureKindCount {
		if got, want := Def(worldtest.Office().Pack, kind), legacyDefs[kind]; got != want {
			t.Errorf("kind %d: Def is %+v, want %+v", kind, got, want)
		}
		if got, want := RepelsPlants(worldtest.Office().Pack, kind), legacyRepels[kind]; got != want {
			t.Errorf("kind %d: RepelsPlants is %v, want %v", kind, got, want)
		}
	}
}

func TestTheSeatsAreTheCatalogs(t *testing.T) {
	pack := worldtest.Office().Pack
	if seatDX(pack) != [3]int{-6, 0, 6} {
		t.Errorf("seatDX() = %v, want [-6 0 6]", seatDX(pack))
	}

	island, stands := placeKitchenIsland(pack, Bounds{0, 40, 60, 60}, largeCounter(pack))
	if island == nil {
		t.Fatal("the island was refused")
	}
	stand := pack.Catalog()["island_stand"]
	want := []Waypoint{
		{Pos: Point{island.X - 13, island.Y}, Facing: art.East, Piece: stand},
		{Pos: Point{island.X + 13, island.Y}, Facing: art.West, Piece: stand},
		{Pos: Point{island.X - 5, island.Y}, Facing: art.South, Piece: stand},
		{Pos: Point{island.X + 5, island.Y}, Facing: art.South, Piece: stand},
	}
	if !slices.Equal(stands, want) {
		t.Errorf("stands = %v, want %v", stands, want)
	}

	if got, cat := seatsOf(pack, KitchenIsland), pack.Catalog()["kitchen_island"].Seats; !slices.Equal(got, cat) {
		t.Errorf("seatsOf(KitchenIsland) = %v, the catalog has %v", got, cat)
	}
}

func TestTheLoungeCouchIsTheSofaWithItsOwnSeats(t *testing.T) {
	c := worldtest.Office().Pack.Catalog()
	lounge, sofa := c[loungeCouchEntry], c["meeting_sofa"]
	if lounge == nil || sofa == nil {
		t.Fatalf("lounge couch %v, meeting sofa %v", lounge, sofa)
	}
	// Everything but its name and seats is the sofa's.
	l, m := *lounge, *sofa
	l.Name, l.Seat, l.Seats, m.Name, m.Seat, m.Seats = "", "", nil, "", "", nil
	if !reflect.DeepEqual(l, m) {
		t.Errorf("the lounge couch is %+v, the sofa %+v", l, m)
	}
	if lounge.Seat != "couch_seat" || sofa.Seat != "meeting_sofa_seat" || c["kitchen_island"].Seat != "island_stand" {
		t.Errorf("seat entries: lounge %q, sofa %q, island %q", lounge.Seat, sofa.Seat, c["kitchen_island"].Seat)
	}
	if got := seatEntryOf(worldtest.Office().Pack, loungeCouchEntry); got != c["couch_seat"] {
		t.Errorf("seatEntryOf(lounge couch) = %v", got)
	}
	// As the sofa's: a seat's facing is its sitter's on a body facing South. The
	// lounge places its couch facing North.
	want := []art.Seat{{DX: -6, Facing: art.South}, {Facing: art.South}, {DX: 6, Facing: art.South}}
	if !slices.Equal(lounge.Seats, want) {
		t.Errorf("lounge seats %v, want %v", lounge.Seats, want)
	}
	for i, seat := range lounge.Seats {
		if seat.DX != seatDX(worldtest.Office().Pack)[i] {
			t.Errorf("lounge seat %d at dx %d, the sofas' seatDX() %d", i, seat.DX, seatDX(worldtest.Office().Pack)[i])
		}
	}
}

func TestTheLoungesFixtureIsTheLoungeCouch(t *testing.T) {
	for floor := range 5 {
		s := mustCompute(t, Full(226, 150), nil, FloorSeed(floor))
		for _, f := range s.Fixtures() {
			if f.Kind == FixtureLoungeCouch && f.Furniture != loungeCouchEntry {
				t.Errorf("floor %d: the lounge couch is %q", floor, f.Furniture)
			}
		}
	}
}
