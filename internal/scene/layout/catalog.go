package layout

import "tuios-agent-floor/internal/scene/art"

// catalogNames is the catalog entry of each kind.
var catalogNames = [FurnitureKindCount]string{
	Couch:           "couch_seat",
	Pantry:          "pantry_counter",
	PhoneBooth:      "phone_booth",
	StandingDesk:    "standing_desk",
	VendingMachine:  "vending_machine",
	Printer:         "printer",
	MeetingSofa:     "meeting_sofa_seat",
	MeetingChair:    "meeting_chair",
	PlantFicus:      "plant",
	PlantTall:       "plant_tall",
	PlantFlower:     "plant_flower",
	PlantSucculent:  "plant_succulent",
	Whiteboard:      "whiteboard",
	Tv:              "tv_stand",
	Bookshelf:       "bookshelf",
	BulletinBoard:   "bulletin_board",
	ExitSign:        "exit_sign",
	MeetingScreen:   "meeting_screen",
	MeetingSofaBody: "meeting_sofa",
	MeetingTable:    "meeting_table",
	FloorLamp:       "floor_lamp",
	LoungeSideTable: "side_table",
	KitchenIsland:   "kitchen_island",
	IslandStand:     "island_stand",
	SnackShelf:      "snack_shelf",
	Desk:            "desk",
	FishTank:        "fish_tank",
	DeskChair:       "desk_chair",
	FilingCabinet:   "filing_cabinet",
}

// CatalogName is the catalog entry of kind.
func CatalogName(kind FurnitureKind) string { return catalogNames[kind] }

// grounds maps a catalog ground word to its alignment.
var grounds = map[string]GroundAlign{
	"start":  GroundStart,
	"center": GroundCenter,
	"end":    GroundEnd,
}

// defOf is the FurnitureDef entry f describes.
func defOf(f *art.Furniture) FurnitureDef {
	return FurnitureDef{
		Pad:          f.Pad,
		Footprint:    Size{f.Footprint.X, f.Footprint.Y},
		Visual:       Size{f.Visual.X, f.Visual.Y},
		HasFootprint: f.HasFootprint,
		OccupiesPos:  f.Occupies,
		Exclusive:    f.Exclusive,
		Dwell:        DwellWindow{BaseMS: f.DwellMS[0], RangeMS: f.DwellMS[1]},
		Approach: ApproachSides{
			N: hasSide(f.Approach, 'N'), S: hasSide(f.Approach, 'S'),
			E: hasSide(f.Approach, 'E'), W: hasSide(f.Approach, 'W'),
		},
		GroundX: grounds[f.GroundX],
		GroundY: grounds[f.GroundY],
	}
}

// hasSide reports whether the approach string names side.
func hasSide(approach string, side byte) bool {
	for i := range len(approach) {
		if approach[i] == side {
			return true
		}
	}
	return false
}

// seatsOf is the seats pack's catalog gives kind's entry.
func seatsOf(pack *art.Pack, kind FurnitureKind) []art.Seat {
	return pack.Catalog()[CatalogName(kind)].Seats
}

// The catalog entries no FurnitureKind names: pieces the office lays by
// itself, each drawn by a built-in painter.
const (
	areaRugEntry     = "area_rug"
	doormatEntry     = "doormat"
	runnerEntry      = "runner"
	waterCoolerEntry = "water_cooler"
	trashBinEntry    = "trash_bin"
	coatRackEntry    = "coat_rack"
	noticeBoardEntry = "notice_board"
)

// whiteboardWallEntry is the whiteboard hung as wall decor: the Whiteboard
// kind's sprite and numbers, pinned by its corner rather than its center, and
// still.
const whiteboardWallEntry = "whiteboard_wall"

// loungeCouchEntry is the lounge's couch: the meeting sofa with seats facing
// the window.
const loungeCouchEntry = "lounge_couch"

// pantryCounterSmallEntry is the compact pantry counter, the Pantry kind's
// entry at the size a pantry too narrow for the large one stands.
const pantryCounterSmallEntry = "pantry_counter_small"

// catalogEntry is the entry called name in pack's catalog.
func catalogEntry(pack *art.Pack, name string) *art.Furniture {
	f, ok := pack.Catalog()[name]
	if !ok {
		panic("layout: the catalog has no entry for " + name)
	}
	return f
}

// seatEntryOf is the entry an agent rests at on the body called name, in pack's
// catalog.
func seatEntryOf(pack *art.Pack, name string) *art.Furniture {
	cat := pack.Catalog()
	return cat[cat[name].Seat]
}

// visualOf is the visual size pack's catalog gives the entry called name.
func visualOf(pack *art.Pack, name string) Size {
	f := catalogEntry(pack, name)
	return Size{f.Visual.X, f.Visual.Y}
}

// flipsBack reports whether kind's piece is drawn mirrored where we see its
// back: pack's catalog gives its entry the flip_back trait.
func flipsBack(pack *art.Pack, kind FurnitureKind) bool {
	return pack.Catalog()[CatalogName(kind)].Has(art.TraitFlipBack)
}
