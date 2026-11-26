package art

import "strings"

// Piece is one thing a pack draws: a character pose, a piece of furniture or a
// fixture, or a creature. A pack ships each, and its manifest keys it by Name.
type Piece int

const (
	Seated Piece = iota
	Typing
	Standing
	Walking
	WalkingBack
	SeatedSleeping
	SeatedSleepingAlt
	HoldingCoffee
	BackCouch
	WalkingCoffee
	SideSeated
	SeatedBack
	TypingBack
	Desk
	DeskNorth
	DeskFront
	FilingCabinet
	Plant
	PlantTall
	PlantFlower
	PlantSucculent
	ChristmasTree
	ChristmasTreeShort
	Poinsettia
	Presents
	FloorLamp
	Door
	MeetingSofa
	MeetingSofaNorth
	MeetingScreen
	Pantry
	PantrySmall
	Whiteboard
	Bookshelf
	SnackShelf
	TvStand
	PhoneBooth
	StandingDesk
	BulletinBoard
	ExitSign
	DeskChair
	DeskCup
	TokenTower
	TokenSheet
	VendingMachine
	Printer
	MeetingTable
	KitchenIsland
	SideTable
	WaterCooler
	PantryBin
	FishTank
	CoatRack
	NoticeBoard
	WallClock
	MeetingChair
	CatWalk
	CatSit
	CatSleep
	DogWalk
	DogSit
	DogSleep
	LobsterWalk
	LobsterRest
)

// PieceCount is the number of pieces; every Piece is below it.
const PieceCount = Piece(len(pieceNames))

var pieceNames = [...]string{
	"seated",
	"typing",
	"standing",
	"walking",
	"walking_back",
	"seated_sleeping",
	"seated_sleeping_alt",
	"holding_coffee",
	"back_couch",
	"walking_coffee",
	"side_seated",
	"seated_back",
	"typing_back",
	"desk",
	"desk_north",
	"desk_front",
	"filing_cabinet",
	"plant",
	"plant_tall",
	"plant_flower",
	"plant_succulent",
	"christmas_tree",
	"christmas_tree_short",
	"poinsettia",
	"presents",
	"floor_lamp",
	"door",
	"meeting_sofa",
	"meeting_sofa_north",
	"meeting_screen",
	"pantry",
	"pantry_small",
	"whiteboard",
	"bookshelf",
	"snack_shelf",
	"tv_stand",
	"phone_booth",
	"standing_desk",
	"bulletin_board",
	"exit_sign",
	"desk_chair",
	"desk_cup",
	"token_tower",
	"token_sheet",
	"vending_machine",
	"printer",
	"meeting_table",
	"kitchen_island",
	"side_table",
	"water_cooler",
	"pantry_bin",
	"fish_tank",
	"coat_rack",
	"notice_board",
	"wall_clock",
	"meeting_chair",
	"cat_walk",
	"cat_sit",
	"cat_sleep",
	"dog_walk",
	"dog_sit",
	"dog_sleep",
	"lobster_walk",
	"lobster_rest",
}

// Name is its key in the manifest's [animations].
func (p Piece) Name() string { return pieceNames[p] }

// pieceNamed is the piece name keys, if it keys one.
func pieceNamed(name string) (Piece, bool) {
	for i := range pieceNames {
		if pieceNames[i] == name {
			return Piece(i), true
		}
	}
	return 0, false
}

// walkPieces are the pieces a walker steps by the ground they cover: their
// frames advance by distance, so each needs a stride.
var walkPieces = [...]Piece{Walking, WalkingBack, WalkingCoffee, CatWalk, DogWalk, LobsterWalk}

// walkStride reports whether p is a walk, and so needs a stride.
func (p Piece) walkStride() bool {
	for _, w := range walkPieces {
		if w == p {
			return true
		}
	}
	return false
}

// minFrames is the fewest frames p is drawn in: an animation that never moves
// is not one.
func (p Piece) minFrames() int {
	switch p { //nolint:exhaustive // the reference's own match ends in _ => 1
	case Door:
		return 3
	case Typing, Walking, WalkingBack, CatWalk, DogWalk, LobsterWalk, ChristmasTree, ChristmasTreeShort:
		return 2
	}
	return 1
}

// parseKey is the piece a manifest key names, whether it is a density variant of
// one (`desk@4x`), and whether it names any. A variant is legal by derivation:
// its base must be a piece. `1x` is no variant, and neither is a density past 64.
func parseKey(key string) (Piece, bool, bool) {
	if base, density, cut := strings.CutLast(key, "@"); cut {
		if !isDensity(density) {
			return 0, false, false
		}
		p, ok := pieceNamed(base)
		return p, true, ok
	}
	p, ok := pieceNamed(key)
	return p, false, ok
}

// isDensity reports whether s is `<N>x`, N from 2 to 64, in plain digits with
// no leading zero.
func isDensity(s string) bool {
	digits, ok := strings.CutSuffix(s, "x")
	if !ok || digits == "" || digits[0] == '0' || len(digits) > 2 {
		return false
	}
	n := 0
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
		n = n*10 + int(c-'0')
	}
	return n >= 2 && n <= 64
}
