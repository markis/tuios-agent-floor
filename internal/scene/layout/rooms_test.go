package layout

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// Every way offTheCounter resolves, each on an office whose cooler or bin takes
// it, the slides on both sides of the fit.
func TestOffTheCounterResolvesEachWay(t *testing.T) {
	counter := func(x, y int) *Bounds {
		return &Bounds{x, y, compactCounter(worldtest.Office().Pack).W, compactCounter(worldtest.Office().Pack).H}
	}
	cooler := func(x, y int) Bounds {
		return Bounds{x, y, waterCooler(worldtest.Office().Pack).W, waterCooler(worldtest.Office().Pack).H}
	}
	bin := func(x, y int) Bounds { return Bounds{x, y, 4, 5} }
	const refused = -1
	for _, c := range []struct {
		w, h    int
		seed    uint64
		counter *Bounds // nil where the room has none
		piece   Bounds  // the piece's own box
		x       int     // the column it ends at
	}{
		// A room narrower than the counter has none.
		{55, 72, 0, nil, cooler(8, 52), 8},
		// Clear of it, its base on the row above the counter's top.
		{60, 89, 2, counter(0, 72), cooler(14, 63), 14},
		// West of its center, the floor west of it exactly the bin's width.
		{72, 61, 2, counter(4, 48), bin(3, 47), 0},
		// One column short.
		{69, 61, 2, counter(3, 48), bin(3, 47), refused},
		// East of it, the floor east of it exactly the cooler's width.
		{95, 72, 2, counter(9, 57), cooler(26, 52), 29},
		// One column short.
		{89, 72, 2, counter(8, 57), cooler(24, 52), refused},
	} {
		p := mustCompute(t, Full(c.w, c.h), nil, c.seed).Pantry
		if p == nil {
			t.Fatalf("%dx%d seed %d: a pantry", c.w, c.h, c.seed)
		}
		got, ok := p.CounterRect(worldtest.Office().Pack)
		if ok != (c.counter != nil) || ok && got != *c.counter {
			t.Errorf("%dx%d seed %d: counter %v %v", c.w, c.h, c.seed, got, ok)
		}
		slid, ok := p.offTheCounter(worldtest.Office().Pack, c.piece)
		if c.x == refused {
			if ok {
				t.Errorf("%dx%d seed %d: must refuse, got %v", c.w, c.h, c.seed, slid)
			}
			continue
		}
		want := c.piece
		want.X = c.x
		if !ok || slid != want {
			t.Errorf("%dx%d seed %d: got %v %v, want %v", c.w, c.h, c.seed, slid, ok, want)
		}
	}
}

// The premise of offTheCounter's one check per side, and the bin that check
// keeps inside a room off the office's west edge.
func TestTheCounterAndTheBinSlidOffItKeepToTheRoomsColumns(t *testing.T) {
	for _, counterSize := range []Size{compactCounter(worldtest.Office().Pack), largeCounter(worldtest.Office().Pack)} {
		for _, x := range []int{0, 7} {
			for width := 0; width <= 2*largeCounter(worldtest.Office().Pack).W; width++ {
				p := PantryRoom{Bounds: Bounds{x, 0, width, 40}, CounterSize: counterSize}
				c, ok := p.CounterRect(worldtest.Office().Pack)
				if ok != (width > counterSize.W) {
					t.Errorf("%v: counter %v", p.Bounds, ok)
				}
				if !ok {
					continue
				}
				inColumns := func(b Bounds) bool { return x <= b.X && b.Right() <= x+width }
				if !inColumns(c) {
					t.Errorf("%v outside %v", c, p.Bounds)
				}
				if bin, ok := p.TrashBinRect(worldtest.Office().Pack); ok && (!inColumns(bin) || bin.Overlaps(c)) {
					t.Errorf("%v vs %v in %v", bin, c, p.Bounds)
				}
			}
		}
	}
}

func TestAMeetingRugReachesNoFurtherThanTheTableIsFromTheFloorEnd(t *testing.T) {
	trio := MeetingTrio{Sofas: [2]Point{{40, 50}, {40, 90}}, Table: Point{40, 70}}
	for _, c := range []struct {
		name            string
		groundEnd, want int
	}{
		{"held to the table's distance from the ground's end", 96, 96 - 70 + meetingRugOverhang},
		{"sofa to sofa where the floor allows", 200, 90 - 50 + meetingRugOverhang},
		{"nearer the edge than the overhang", 70 + meetingRugOverhang/2, meetingRugOverhang/2 + meetingRugOverhang},
	} {
		if got := trio.Rug(c.groundEnd).H; got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// The rug the couch stands on runs south of it and ends by the first desk row
// (no reference test reads it in this package).
func TestTheLoungeRugEndsByTheDesks(t *testing.T) {
	l := Lounge{CouchCenter: Point{60, 30}}
	if got, want := l.Rug(100), (Bounds{60 - 11, 33 - 3, 22, 7}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := l.Rug(35); got.Bottom() != 35 {
		t.Errorf("a close desk row pulls it north: %v", got)
	}
}

func TestThePantryCounterPieceFollowsItsWidth(t *testing.T) {
	if got := PantryCounterPiece(worldtest.Office().Pack, compactCounter(worldtest.Office().Pack).W); got != pantryCounterPieces[0] {
		t.Errorf("compact: %v", got)
	}
	if got := PantryCounterPiece(worldtest.Office().Pack, largeCounter(worldtest.Office().Pack).W); got != pantryCounterPieces[1] {
		t.Errorf("large: %v", got)
	}
}

func TestKitchenIslandPlacesOnRoomyPantriesAndRefusesSmall(t *testing.T) {
	l := mustCompute(t, Full(240, 160), nil, 2)
	if l.Pantry == nil || l.Pantry.KitchenIsland == nil {
		t.Fatal("84-wide Senior pantry hosts the island")
	}
	island, pr := *l.Pantry.KitchenIsland, l.Pantry.Bounds
	if island.X < pr.X || island.X >= pr.Right() {
		t.Errorf("island %v outside pantry %v", island, pr)
	}
	stands := waypointsOf(l, IslandStand)
	if len(stands) != 4 {
		t.Fatalf("E + W flanks + 2 bartenders, got %d stands", len(stands))
	}
	var bartenders []Point
	for _, s := range stands {
		if s.Pos.X < pr.X || s.Pos.X >= pr.Right() || s.Pos.Y < pr.Y {
			t.Errorf("stand %v must stay in the pantry", s.Pos)
		}
		if s.Facing == art.South {
			bartenders = append(bartenders, s.Pos)
		}
	}
	slices.SortFunc(bartenders, func(a, b Point) int { return a.X - b.X })
	quarter := Def(worldtest.Office().Pack, KitchenIsland).Visual.W / 4
	want := []Point{{island.X - quarter, island.Y}, {island.X + quarter, island.Y}}
	if !slices.Equal(bartenders, want) {
		t.Errorf("two South-facing bartender slots at the island's quarter points: got %v, want %v", bartenders, want)
	}
	// Small Standard floor: a 26-wide pantry, under the 42 the island, stands and
	// clearances need.
	s := mustCompute(t, Full(96, 70), nil, 0)
	if s.Pantry == nil || s.Pantry.KitchenIsland != nil {
		t.Error("26-wide pantry refuses the island")
	}
	if len(waypointsOf(s, IslandStand)) != 0 {
		t.Error("no island, no island stands")
	}
}

func TestMeetingRoomDonatesSurplusHeightToThePantry(t *testing.T) {
	// The drift guard pinning the pantry's content height to the island's real
	// clamps: if either side changes alone, the island vanishes here.
	l := mustCompute(t, Full(215, 98), nil, 0)
	if l.Pantry == nil || l.Pantry.KitchenIsland == nil {
		t.Fatal("island must place on the short floor after the height transfer")
	}
	if len(waypointsOf(l, SnackShelf)) == 0 {
		t.Error("snack shelf must place too (its y-bound is the island's)")
	}
	mr, ok := l.meetingRoomBounds(0)
	if !ok {
		t.Fatal("meeting room")
	}
	if pr := l.Pantry.Bounds; mr.H >= pr.H {
		t.Errorf("the surplus flowed south: meeting %d, pantry %d", mr.H, pr.H)
	}
	tall := mustCompute(t, Full(240, 160), nil, 0)
	tmr, ok := tall.meetingRoomBounds(0)
	if !ok || tall.Pantry == nil {
		t.Fatal("meeting room and pantry")
	}
	if usable := tmr.H + tall.Pantry.Bounds.H; tmr.H != usable/2 {
		t.Errorf("tall floors keep the old half-split exactly: %d of %d", tmr.H, usable)
	}
	short := mustCompute(t, Full(215, 87), nil, 0)
	if short.Pantry == nil || short.Pantry.KitchenIsland != nil {
		t.Fatal("below the donation floor the pantry stays starved (no forced cram)")
	}
	smr, ok := short.meetingRoomBounds(0)
	if !ok {
		t.Fatal("meeting room")
	}
	if want := (smr.H + short.Pantry.Bounds.H) / 2; smr.H != want {
		t.Errorf("below the floor the half-split stands: %d, want %d", smr.H, want)
	}
}

func TestIslandBartendersApproachFromBehindNeverThroughTheFront(t *testing.T) {
	// 240x160 is the roomy tall floor; 215x98 the donated content-fit floor where
	// the island sits at its single valid y (the tightest lane).
	exercised := false
	for _, size := range []Size{{240, 160}, {215, 98}} {
		for seed := range uint64(5) {
			l := mustCompute(t, Full(size.W, size.H), nil, seed)
			if l.Pantry == nil || l.Pantry.KitchenIsland == nil {
				continue
			}
			island := *l.Pantry.KitchenIsland
			exercised = true
			origin := l.HomeDesks[0].At
			for _, wp := range waypointsOf(l, IslandStand) {
				if wp.Facing != art.South {
					continue
				}
				a := l.Approach(&wp, origin)
				if a == wp.Pos {
					t.Errorf("%v seed %d: bartender slot has no approach", size, seed)
				}
				if a.Y > island.Y {
					t.Errorf("%v seed %d: approach %v is south of the island center, the glide would cross the counter's front face", size, seed, a)
				}
			}
		}
	}
	if !exercised {
		t.Error("no size/seed hosted the island, the test lost its teeth")
	}
}

func TestSnackShelfHugsTheWestWallAndRefusesNarrowRooms(t *testing.T) {
	l := mustCompute(t, Full(240, 160), nil, 2)
	if l.Pantry == nil {
		t.Fatal("pantry")
	}
	shelves := waypointsOf(l, SnackShelf)
	if len(shelves) == 0 {
		t.Fatal("roomy pantry hosts the shelf")
	}
	if got, want := shelves[0].Pos.X, l.Pantry.Bounds.X+1+Def(worldtest.Office().Pack, SnackShelf).Visual.W/2; got != want {
		t.Errorf("west-wall hug: %d, want %d", got, want)
	}
	// Seed 11 at the narrowest buffer leaves the pantry under the shelf's width
	// gate: the gate is a property of size AND seed, not of size alone.
	s := mustCompute(t, Full(minLayoutW(worldtest.Office().Pack), 100), nil, 11)
	if len(waypointsOf(s, SnackShelf)) != 0 {
		t.Error("a pantry under the shelf's width gate must refuse it")
	}
}

// On fitted rooms up to about 40 wide the rack's coats would overprint the east
// chair body and its sitter; bare rooms and roomy floors keep it.
func TestCoatRackYieldsToTheEastChairInNarrowFittedRooms(t *testing.T) {
	narrow := mustCompute(t, Full(120, 160), new(testDefaultDesks), 0).MeetingRooms[0]
	if narrow.Trio == nil {
		t.Fatal("120x160 hosts a fitted room")
	}
	if pos, ok := narrow.CoatRackPos(worldtest.Office().Pack); ok {
		t.Errorf("narrow fitted room drops the rack instead of interpenetrating the chair: %v", pos)
	}
	roomy := mustCompute(t, Full(192, 160), new(testDefaultDesks), 0).MeetingRooms[0]
	if _, ok := roomy.CoatRackPos(worldtest.Office().Pack); !ok {
		t.Error("roomy fitted room keeps the rack")
	}
}

func TestARoomTooShortForTheRackDropsIt(t *testing.T) {
	room := MeetingRoom{Bounds: Bounds{0, 0, 30, 4}}
	if pos, ok := room.CoatRackPos(worldtest.Office().Pack); ok {
		t.Errorf("got %v", pos)
	}
}

// The expected boxes ARE the pixels the water cooler, trash bin and doormat
// painters draw.
func TestPantryAndMeetingProceduralRectsMatchThePaintedGeometry(t *testing.T) {
	pantry := PantryRoom{Bounds: Bounds{10, 20, 40, 40}, CounterSize: Size{20, 8}}
	if got, ok := pantry.WaterCoolerRect(worldtest.Office().Pack); !ok || got != (Bounds{10 + 40 - 7, 20 + 6, 4, 9}) {
		t.Errorf("water cooler %v %v", got, ok)
	}
	if got, ok := pantry.TrashBinRect(worldtest.Office().Pack); !ok || got != (Bounds{10 + 3, 20 + 40 - 14, 4, 5}) {
		t.Errorf("trash bin %v %v", got, ok)
	}
	meeting := MeetingRoom{Bounds: Bounds{100, 30, 44, 40}}
	if got, ok := meeting.DoormatRect(); !ok || got != (Bounds{100 + 44 + 1, 30 + 40/2 - 2, 4, 5}) {
		t.Errorf("doormat %v %v", got, ok)
	}
	// A too-small room has none, so the hit-test's box vanishes in lockstep with
	// the sprite.
	tinyPantry := PantryRoom{Bounds: Bounds{0, 0, 10, 10}, CounterSize: Size{20, 8}}
	if got, ok := tinyPantry.WaterCoolerRect(worldtest.Office().Pack); ok {
		t.Errorf("tiny pantry's cooler %v", got)
	}
	if got, ok := tinyPantry.TrashBinRect(worldtest.Office().Pack); ok {
		t.Errorf("tiny pantry's bin %v", got)
	}
	tinyMeeting := MeetingRoom{Bounds: Bounds{0, 0, 10, 40}}
	if got, ok := tinyMeeting.DoormatRect(); ok {
		t.Errorf("tiny meeting room's doormat %v", got)
	}
}

func TestSofaEastDrainEdgeReadsThePlacedSofaAndIsNoneWhenBare(t *testing.T) {
	bounds := Bounds{10, 10, 40, 60}
	trio := placeTrio(worldtest.Office().Pack, bounds, false)
	room := MeetingRoom{Bounds: bounds, Trio: &trio}
	// placeTrio centers the sofa on the room's mid-column.
	if trio.Sofas[0].X != bounds.X+bounds.W/2 {
		t.Errorf("sofa at %v", trio.Sofas[0])
	}
	obs := bareObstacles(80, 100)
	obs.meetingRooms = []MeetingRoom{room}
	mask := buildWalkableMask(&obs)
	want := firstWalkableEast(t, mask, trio.Sofas[0].X, trio.Sofas[0].Y)
	if got, ok := room.sofaEastDrainEdge(worldtest.Office().Pack); !ok || got != want {
		t.Errorf("drain edge %d %v, want %d", got, ok, want)
	}
	bare := MeetingRoom{Bounds: bounds}
	if got, ok := bare.sofaEastDrainEdge(worldtest.Office().Pack); ok {
		t.Errorf("a bare room drains nothing, got %d", got)
	}
}

// A coat rack's base is the last row of its art: CoatRackBaseDY rows under the
// pole top, one short of the coat_rack entry's height.
func TestACoatRacksBaseIsItsArtsLastRow(t *testing.T) {
	if got, want := CoatRackBaseDY+1, visualOf(worldtest.Office().Pack, coatRackEntry).H; got != want {
		t.Errorf("CoatRackBaseDY+1 is %d, the coat_rack entry is %d rows tall", got, want)
	}
}
