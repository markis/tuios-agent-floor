package layout

import (
	"slices"
	"testing"

	"tuios-office/internal/scene/art"
)

func TestEveryKindHasItsCatalogEntry(t *testing.T) {
	cat := art.BundledFurniture()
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

func TestTheCatalogSaysWhatTheTableSays(t *testing.T) {
	cat := art.BundledFurniture()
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
		Footprint:    Size{0, 0},
		Visual:       Size{0, 0},
		HasFootprint: false,
		OccupiesPos:  false,
		Exclusive:    false,
		Dwell:        DwellWindow{10000, 8000},
		Approach:     ApproachSides{N: true, S: true, E: true, W: true},
		GroundX:      GroundCenter,
		GroundY:      GroundCenter,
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
		if got, want := Def(kind), legacyDefs[kind]; got != want {
			t.Errorf("kind %d: Def is %+v, want %+v", kind, got, want)
		}
		if got, want := RepelsPlants(kind), legacyRepels[kind]; got != want {
			t.Errorf("kind %d: RepelsPlants is %v, want %v", kind, got, want)
		}
	}
}

func TestTheSeatsAreTheCatalogs(t *testing.T) {
	if seatDX != [3]int{-6, 0, 6} {
		t.Errorf("seatDX = %v, want [-6 0 6]", seatDX)
	}

	island, stands := placeKitchenIsland(Bounds{0, 40, 60, 60}, largeCounter)
	if island == nil {
		t.Fatal("the island was refused")
	}
	want := []Waypoint{
		{Pos: Point{island.X - 13, island.Y}, Kind: IslandWaypoint, Facing: art.East},
		{Pos: Point{island.X + 13, island.Y}, Kind: IslandWaypoint, Facing: art.West},
		{Pos: Point{island.X - 5, island.Y}, Kind: IslandWaypoint, Facing: art.South},
		{Pos: Point{island.X + 5, island.Y}, Kind: IslandWaypoint, Facing: art.South},
	}
	if !slices.Equal(stands, want) {
		t.Errorf("stands = %v, want %v", stands, want)
	}

	if got, cat := seatsOf(KitchenIsland), art.BundledFurniture()["kitchen_island"].Seats; !slices.Equal(got, cat) {
		t.Errorf("seatsOf(KitchenIsland) = %v, the catalog has %v", got, cat)
	}
}
