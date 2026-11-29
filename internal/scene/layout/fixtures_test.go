package layout

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The tests of the reference's layout/roster/tests.rs, less those about hover
// labels (a plant hovers as its stand-in) and the Layer mapping of a Tie, which
// belong to the painter slices.

// kindKeys is every roster kind's census key.
var kindKeys = map[FixtureKind]string{
	FixtureDesk:          "Desk",
	FixtureFilingCabinet: "FilingCabinet",
	FixtureDeskChair:     "DeskChair",
	FixtureStation:       "Station",
	FixturePlant:         "Plant",
	FixturePod:           "Pod",
	FixtureWall:          "Wall",
	FixtureMeetingRug:    "MeetingRug",
	FixtureMeetingSofa:   "MeetingSofa",
	FixtureMeetingTable:  "MeetingTable",
	FixtureMeetingChair:  "MeetingChair",
	FixtureCoatRack:      "CoatRack",
	FixtureDoormat:       "Doormat",
	FixtureNoticeBoard:   "NoticeBoard",
	FixtureLoungeRug:     "LoungeRug",
	FixtureLoungeCouch:   "LoungeCouch",
	FixtureSideTable:     "SideTable",
	FixtureFloorLamp:     "FloorLamp",
	FixtureFishTank:      "FishTank",
	FixtureKitchenIsland: "KitchenIsland",
	FixturePantryMat:     "PantryMat",
	FixtureIslandMat:     "IslandMat",
	FixtureWaterCooler:   "WaterCooler",
	FixtureTrashBin:      "TrashBin",
	FixtureDoor:          "Door",
	FixtureRunner:        "Runner",
	FixtureNeonSign:      "NeonSign",
	FixtureClock:         "Clock",
}

// kindKey is k's census key: a new kind panics here until it has one.
func kindKey(k FixtureKind) string {
	key, ok := kindKeys[k]
	if !ok {
		panic(fmt.Sprintf("kindKey: unknown fixture kind %d", k))
	}
	return key
}

// everyKindKey is every kind's census key: TestEveryFixtureKindIsPlacedOnSomeOffice
// fails on a kind placed but missing here.
var everyKindKey = []string{
	"Desk", "FilingCabinet", "DeskChair", "Station", "Plant", "Pod", "Wall",
	"MeetingRug", "MeetingSofa", "MeetingTable", "MeetingChair", "CoatRack",
	"Doormat", "NoticeBoard", "LoungeRug", "LoungeCouch", "SideTable", "FloorLamp",
	"FishTank", "KitchenIsland", "PantryMat", "IslandMat", "WaterCooler",
	"TrashBin", "Door", "Runner", "NeonSign", "Clock",
}

// offices is sizes by seeds that between them place every fixture kind.
func offices(tb testing.TB) []*Scene {
	tb.Helper()
	var out []*Scene
	for _, wh := range [][2]int{{96, 60}, {160, 120}, {192, 158}, {240, 160}, {320, 180}} {
		for seed := range uint64(12) {
			if s, ok := Compute(worldtest.Office().Pack, Full(wh[0], wh[1]), nil, seed); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

const censusSeeds = 4

// censusScene is one laid-out census office and the seed that made it.
type censusScene struct {
	seed uint64
	s    *Scene
}

func census(tb testing.TB) []censusScene {
	tb.Helper()
	out := make([]censusScene, 0, len(censusSizes())*censusSeeds)
	for _, sz := range censusSizes() {
		for seed := range uint64(censusSeeds) {
			s, ok := Compute(worldtest.Office().Pack, Full(sz.W, sz.H), nil, seed)
			if !ok {
				tb.Fatalf("%dx%d seed %d: a census size lays out", sz.W, sz.H, seed)
			}
			out = append(out, censusScene{seed, s})
		}
	}
	return out
}

// censusGridStep is the width and height step of censusGrid: off every room and
// pod module, so the grid crosses each size band at shifting offsets.
const censusGridStep = 11

// censusGrid is every censusGridStep-th size from the floors up to the census's
// largest, at censusSeeds and every floor's seed; every third of those sizes
// each way in a coarse sweep.
func censusGrid(tb testing.TB) []censusScene {
	tb.Helper()
	widest, tallest := 0, 0
	for _, sz := range censusSizes() {
		widest, tallest = max(widest, sz.W), max(tallest, sz.H)
	}
	var seeds []uint64
	for seed := range uint64(censusSeeds) {
		seeds = append(seeds, seed)
	}
	for f := range maxFloors {
		if seed := FloorSeed(f); !slices.Contains(seeds, seed) {
			seeds = append(seeds, seed)
		}
	}
	var out []censusScene
	step := stride(censusGridStep, 3*censusGridStep)
	for w := minLayoutW(worldtest.Office().Pack); w <= widest; w += step {
		for h := minLayoutH(worldtest.Office().Pack); h <= tallest; h += step {
			for _, seed := range seeds {
				s, ok := Compute(worldtest.Office().Pack, Full(w, h), nil, seed)
				if !ok {
					tb.Fatalf("%dx%d seed %d: refused above the floors", w, h, seed)
				}
				out = append(out, censusScene{seed, s})
			}
		}
	}
	return out
}

func isExitSign(s *Scene, f *Fixture) bool {
	return f.Kind == FixtureWall && s.WallDecor[f.Item].Kind == WallExitSign
}

func fixtureOf(t *testing.T, s *Scene, kind FixtureKind) Fixture {
	t.Helper()
	fs := s.Fixtures()
	for i := range fs {
		if fs[i].Kind == kind {
			return fs[i]
		}
	}
	t.Fatalf("%dx%d: no %s fixture", s.BufW, s.BufH, kindKey(kind))
	return Fixture{}
}

// depthCmp orders two fixtures as the painter does: backdrop under everything
// sorted, then by row, then by tie.
func depthCmp(a, b *Fixture) int {
	switch {
	case a.Backdrop && b.Backdrop:
		return 0
	case a.Backdrop:
		return -1
	case b.Backdrop:
		return 1
	case a.SortRow != b.SortRow:
		return a.SortRow - b.SortRow
	}
	return int(a.Tie) - int(b.Tie)
}

// fixtureAt is the index of the fixture hovering cell points at: the topmost
// whose art covers any of it, the one painted last there, by depth and then
// roster order.
func fixtureAt(fs []Fixture, cell Bounds) (int, bool) {
	best, found := 0, false
	for i := range fs {
		if !cell.Overlaps(fs[i].Visual) {
			continue
		}
		if !found || depthCmp(&fs[i], &fs[best]) >= 0 {
			best, found = i, true
		}
	}
	return best, found
}

func TestEveryFixtureKindIsPlacedOnSomeOffice(t *testing.T) {
	seen := map[string]bool{}
	stations := map[Station]bool{}
	for _, s := range offices(t) {
		for _, f := range s.Fixtures() {
			seen[kindKey(f.Kind)] = true
			if f.Kind == FixtureStation {
				stations[f.Station] = true
			}
		}
	}
	for key := range seen {
		if !slices.Contains(everyKindKey, key) {
			t.Errorf("%s is placed but missing from this census's list: add it to it", key)
		}
	}
	for _, key := range everyKindKey {
		if !seen[key] {
			t.Errorf("no office places a %s", key)
		}
	}
	if len(stations) != 4 {
		t.Errorf("every station kind: %v", stations)
	}
}

func TestBackdropFixturesComeFirst(t *testing.T) {
	s := mustCompute(t, Full(192, 158), nil, 0)
	fs := s.Fixtures()
	firstSorted := slices.IndexFunc(fs, func(f Fixture) bool { return !f.Backdrop })
	if firstSorted < 0 {
		t.Fatal("no sorted fixture")
	}
	for i, f := range fs {
		if f.Backdrop != (i < firstSorted) {
			t.Fatalf("fixture %d (%s) breaks backdrop-first order", i, kindKey(f.Kind))
		}
	}
}

// The cooler and the bin stand on the floor, so a walker in front of one paints
// over it and one behind it is hidden.
func TestThePantryUprightsSortAtTheirSouthRow(t *testing.T) {
	s := mustCompute(t, Full(192, 158), nil, 0)
	if s.Pantry == nil {
		t.Fatal("a pantry")
	}
	cooler, coolerOK := s.Pantry.WaterCoolerRect(worldtest.Office().Pack)
	bin, binOK := s.Pantry.TrashBinRect(worldtest.Office().Pack)
	for _, c := range []struct {
		kind FixtureKind
		rect Bounds
		ok   bool
	}{{FixtureWaterCooler, cooler, coolerOK}, {FixtureTrashBin, bin, binOK}} {
		if !c.ok {
			t.Fatalf("%s fits this pantry", kindKey(c.kind))
		}
		f := fixtureOf(t, s, c.kind)
		if f.Visual != c.rect {
			t.Errorf("%s: visual %v, want %v", kindKey(c.kind), f.Visual, c.rect)
		}
		if f.Backdrop || f.SortRow != c.rect.Y+c.rect.H-1 || f.Tie != FigureOver {
			t.Errorf("%s: sorts at %d tie %d, want %d", kindKey(c.kind), f.SortRow, f.Tie, c.rect.Y+c.rect.H-1)
		}
	}
}

// Where two fixtures overlap, the one painted over the other answers: a
// back-turned desk's chair sorts past the desk and covers its front edge.
func TestFixtureAtNamesTheTopmost(t *testing.T) {
	s := mustCompute(t, Full(160, 200), new(16), 0)
	fs := s.Fixtures()
	ci := slices.IndexFunc(fs, func(f Fixture) bool { return f.Kind == FixtureDeskChair })
	if ci < 0 {
		t.Fatal("a back-turned desk")
	}
	chair := fs[ci]
	di := slices.IndexFunc(fs, func(f Fixture) bool { return f.Kind == FixtureDesk && f.Desk == chair.Desk })
	if di < 0 {
		t.Fatal("its desk")
	}
	desk := fs[di]
	if depthCmp(&chair, &desk) <= 0 {
		t.Error("the chair paints over the desk")
	}
	cell := Bounds{chair.Visual.X + chair.Visual.W/2, chair.Visual.Y, 1, 1}
	if cell.Y >= desk.Visual.Bottom() {
		t.Error("the cell is not inside the desk too")
	}
	if got, ok := fixtureAt(fs, cell); !ok || got != ci {
		t.Errorf("fixtureAt = %d, %v; want the chair %d", got, ok, ci)
	}
}

// Hover reaches every fixture that shows anywhere: all but those a
// later-painted fixture's box covers whole.
func TestFixtureAtReachesEveryFixtureNotPaintedOver(t *testing.T) {
	for _, c := range []struct {
		w, h int
		seed uint64
	}{{160, 200, 0}, {160, 200, 3}, {240, 160, 5}} {
		s, ok := Compute(worldtest.Office().Pack, Full(c.w, c.h), new(16), c.seed)
		if !ok {
			continue
		}
		fs := s.Fixtures()
		reached := map[int]bool{}
		for y := 0; y < s.BufH; y += 2 {
			for x := range s.BufW {
				if i, ok := fixtureAt(fs, Bounds{x, y, 1, 2}); ok {
					reached[i] = true
				}
			}
		}
		for i, f := range fs {
			if !paintedOver(fs, i) && !reached[i] {
				t.Errorf("%dx%d: %s %v is never reached", s.BufW, s.BufH, kindKey(f.Kind), f.Visual)
			}
		}
	}
}

// paintedOver reports whether a fixture painted after fs[i] covers it whole.
func paintedOver(fs []Fixture, i int) bool {
	within := func(inner, outer Bounds) bool {
		return inner.X >= outer.X && inner.Y >= outer.Y &&
			inner.Right() <= outer.Right() && inner.Bottom() <= outer.Bottom()
	}
	f := &fs[i]
	for j := range fs {
		g := &fs[j]
		if (depthCmp(g, f) > 0 || (depthCmp(g, f) == 0 && j > i)) && within(f.Visual, g.Visual) {
			return true
		}
	}
	return false
}

func TestOnlyANorthFacingDeskStandsAChair(t *testing.T) {
	bare := Bounds{W: maxCoord, H: maxCoord}
	desk := HomeDesk{At: Point{40, 30}, Facing: art.North}
	if _, ok := deskChairBox(worldtest.Office().Pack, desk, bare); !ok {
		t.Error("a north-facing desk stands a chair")
	}
	for _, facing := range []art.Facing{art.South, art.East, art.West} {
		desk.Facing = facing
		if _, ok := deskChairBox(worldtest.Office().Pack, desk, bare); ok {
			t.Errorf("facing %v stands a chair", facing)
		}
	}
}

func TestTheCoffeeMachineFollowsTheCounterSize(t *testing.T) {
	pack := worldtest.Office().Pack
	s := mustCompute(t, Full(160, 200), new(4), 0)
	if s.Pantry == nil {
		t.Fatal("a pantry")
	}
	for _, w := range []int{PantryCounterLargeW(pack), 20} {
		s.Pantry.CounterSize.W = w
		counter, ok := s.Pantry.CounterRect(pack)
		if !ok {
			t.Fatalf("%d: a counter", w)
		}
		cols := coffeeMachineCols(pack, w)
		want := counter
		want.X, want.W = counter.X+cols.Start, cols.End-cols.Start
		if got, ok := s.CoffeeMachine(); !ok || got != want {
			t.Errorf("%d: coffee machine %v, %v; want %v", w, got, ok, want)
		}
	}
	if coffeeMachineCols(pack, PantryCounterLargeW(pack)) == coffeeMachineCols(pack, 20) {
		t.Error("the two counters share a coffee machine")
	}
	s.Pantry = nil
	if _, ok := s.CoffeeMachine(); ok {
		t.Error("no pantry, no coffee machine")
	}
}

// A meeting room's notice board hangs on the band, the north wall the viewer
// sees: inside its room's columns, under the band's last row.
func TestANoticeBoardHangsOnTheBandInsideItsRoom(t *testing.T) {
	hung := 0
	for _, s := range offices(t) {
		for room, r := range s.MeetingRooms {
			board, ok := s.noticeBoardRect(room)
			if !ok {
				continue
			}
			hung++
			b := r.Bounds
			if board.X <= b.X || board.Right() >= b.Right() {
				t.Errorf("%v in %v", board, b)
			}
			if board.Bottom() > s.WallBandH() {
				t.Errorf("%v leaves the band", board)
			}
		}
	}
	if hung == 0 {
		t.Error("no office hangs a notice board")
	}
}

// A standing fixture's shadow is centered under its whole art box, on the row
// under it: a desk's side cabinets included, not just its surface (#906).
func TestAStandingFixtureCastsItsShadowUnderItsWholeBox(t *testing.T) {
	desks := 0
	for _, s := range offices(t) {
		for _, f := range s.Fixtures() {
			if !f.HasContact {
				continue
			}
			if f.Backdrop {
				t.Errorf("%s lies flat", kindKey(f.Kind))
			}
			v := f.Visual
			want := Bounds{v.X, v.Bottom(), v.W, 1}
			if f.Contact != want {
				t.Errorf("%s: contact %v, want %v", kindKey(f.Kind), f.Contact, want)
			}
			if f.Kind == FixtureDesk {
				desks++
			}
		}
	}
	if desks == 0 {
		t.Error("the sweep saw no desk")
	}
}

// Which fixtures stand on the floor and which lie flat or hang.
func TestOnlyFixturesStandingOnTheFloorCastAShadow(t *testing.T) {
	s := mustCompute(t, Full(192, 158), nil, 0)
	flat := []FixtureKind{
		FixtureMeetingRug, FixtureDoormat, FixtureNoticeBoard, FixtureLoungeRug,
		FixturePantryMat, FixtureIslandMat, FixtureDoor, FixtureRunner, FixtureNeonSign, FixtureClock,
	}
	standing := []FixtureKind{
		FixtureDesk, FixtureFilingCabinet, FixtureDeskChair, FixtureStation,
		FixturePlant, FixturePod, FixtureMeetingSofa, FixtureMeetingTable, FixtureMeetingChair,
		FixtureCoatRack, FixtureLoungeCouch, FixtureSideTable, FixtureFloorLamp, FixtureFishTank,
		FixtureKitchenIsland, FixtureWaterCooler, FixtureTrashBin,
	}
	for _, f := range s.Fixtures() {
		switch {
		case slices.Contains(flat, f.Kind):
			if f.HasContact {
				t.Errorf("%s casts a shadow", kindKey(f.Kind))
			}
		case slices.Contains(standing, f.Kind):
			if !f.HasContact {
				t.Errorf("%s casts none", kindKey(f.Kind))
			}
		case f.Kind == FixtureWall:
			if want := s.WallDecor[f.Item].Kind.StandsOnFloor(worldtest.Office().Pack); f.HasContact != want {
				t.Errorf("wall decor %d: contact %v, want %v", f.Item, f.HasContact, want)
			}
		default:
			t.Errorf("%s is in neither list", kindKey(f.Kind))
		}
	}
}

func TestTheDoorIsCentredInTheLastWindowSlot(t *testing.T) {
	for _, c := range census(t) {
		s := c.s
		at := fmt.Sprintf("%dx%d", s.BufW, s.BufH)
		door := s.DoorRect()
		if f := fixtureOf(t, s, FixtureDoor); f.Visual != door {
			t.Errorf("%s: door fixture %v, want %v", at, f.Visual, door)
		}
		slots := WindowSlots(officeRoom(), s.WallSpan())
		if len(slots) == 0 {
			if door.X != DoorX(officeRoom(), s.WallSpan()) {
				t.Errorf("%s: door x %d", at, door.X)
			}
			continue
		}
		slot := slots[len(slots)-1]
		if slot.X >= door.X || door.Right() >= slot.Span().End {
			t.Errorf("%s: door %v outside slot %v", at, door, slot)
		}
		if door.X-slot.X != slot.Span().End-door.Right() {
			t.Errorf("%s: not centered in its slot", at)
		}
		if len(s.WindowBays())+1 != len(slots) {
			t.Errorf("%s: %d bays for %d slots", at, len(s.WindowBays()), len(slots))
		}
		for _, b := range s.WindowBays() {
			if b.Span().End > door.X && door.Right() > b.X {
				t.Errorf("%s: a window under the door", at)
			}
		}
	}
}

func TestTheExitSignHangsCentredOverTheDoorIndicatorBelowTheWindowHead(t *testing.T) {
	met := 0
	scenes := offices(t)
	for _, c := range census(t) {
		scenes = append(scenes, c.s)
	}
	for _, s := range scenes {
		at := fmt.Sprintf("%dx%d", s.BufW, s.BufH)
		for _, f := range s.Fixtures() {
			if !isExitSign(s, &f) {
				continue
			}
			met++
			sign, door := f.Visual, s.DoorRect()
			west, east := sign.X-door.X, door.Right()-sign.Right()
			if d := west - east; d < -1 || d > 1 {
				t.Errorf("%s: %v not centered over %v", at, sign, door)
			}
			if sign.Bottom() > FloorIndicatorRows(officeRoom(), door.Y, s.Inner.Y).Start {
				t.Errorf("%s: %v not above %v and its floor indicator", at, sign, door)
			}
			if sign.Y < WindowRows(officeRoom(), s.WallBandH()).Start {
				t.Errorf("%s: %v over the ceiling", at, sign)
			}
		}
	}
	if met == 0 {
		t.Error("the sweep met no exit sign")
	}
}

func TestANoticeBoardHangsWithinOnePane(t *testing.T) {
	met := 0
	scenes := offices(t)
	for _, c := range census(t) {
		scenes = append(scenes, c.s)
	}
	for _, s := range scenes {
		for _, f := range s.Fixtures() {
			if f.Kind != FixtureNoticeBoard {
				continue
			}
			met++
			b := f.Visual
			inPane := false
			for _, bay := range s.WindowBays() {
				for _, p := range bay.Panes() {
					inPane = inPane || (p.Start <= b.X && b.Right() <= p.End)
				}
			}
			if !inPane {
				t.Errorf("%dx%d: %v straddles a frame", s.BufW, s.BufH, b)
			}
		}
	}
	if met == 0 {
		t.Error("the sweep met no notice board")
	}
}

// The sizes whose meeting room hung a board before it snapped to a pane, but
// 140x80, whose room's north wall has no free pane.
func TestSnappingToAPaneKeepsTheNoticeBoard(t *testing.T) {
	for _, wh := range [][2]int{{160, 96}, {192, 108}, {200, 120}, {240, 144}, {320, 180}} {
		s := mustCompute(t, Full(wh[0], wh[1]), nil, 0)
		if !slices.ContainsFunc(s.Fixtures(), func(f Fixture) bool { return f.Kind == FixtureNoticeBoard }) {
			t.Errorf("%dx%d: no notice board", wh[0], wh[1])
		}
	}
}

func TestTheClockHangsCentredOnAWindowPost(t *testing.T) {
	met := 0
	for _, c := range census(t) {
		s := c.s
		at := fmt.Sprintf("%dx%d", s.BufW, s.BufH)
		var clock *Fixture
		fs := s.Fixtures()
		for i := range fs {
			if fs[i].Kind == FixtureClock {
				clock = &fs[i]
			}
		}
		if clock == nil {
			if n := len(WindowPosts(officeRoom(), s.WallSpan())); n > 1 {
				t.Errorf("%s: no clock, though a post stands clear of the neon", at)
			}
			continue
		}
		met++
		center := clock.Visual.X + clock.Visual.W/2
		onPost := false
		for _, p := range WindowPosts(officeRoom(), s.WallSpan()) {
			onPost = onPost || (p.Start+p.End)/2 == center
		}
		if !onPost {
			t.Errorf("%s: %v off every post", at, clock.Visual)
		}
	}
	if met == 0 {
		t.Error("the census met no clock")
	}
}

// The board is the sign the painter draws less the frame it lights, wherever
// the insets hang the sign.
func TestTheBoardIsTheNeonSignsInterior(t *testing.T) {
	insets := Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}
	for _, v := range []Viewport{Full(240, 144), {Size: Size{240, 144}, Insets: insets}} {
		s := mustCompute(t, v, nil, 0)
		sign := fixtureOf(t, s, FixtureNeonSign).Visual
		board, b := s.Board(), NeonPanelBorder
		got := [4]int{board.X, board.Y, board.Right(), board.Bottom()}
		want := [4]int{sign.X + b, sign.Y + b, sign.Right() - b, sign.Bottom() - b}
		if got != want {
			t.Errorf("%+v: board edges %v, want %v", v, got, want)
		}
	}
}

// overlapKey is kindKey, with a pod decor by its own kind: a phone booth and a
// whiteboard overlap their neighbors differently.
func overlapKey(s *Scene, f *Fixture) string {
	if f.Kind != FixturePod {
		return kindKey(f.Kind)
	}
	switch s.PodDecor[f.Item].Kind {
	case PodPlantTall:
		return "PlantTall"
	case PodWhiteboard:
		return "Whiteboard"
	case PodTv:
		return "Tv"
	case PodPhoneBooth:
		return "PhoneBooth"
	case PodStandingDesk:
		return "StandingDesk"
	}
	panic("overlapKey: unknown pod decor")
}

type keyPair struct{ a, b string }

// overlapByDesign is the overlapKey pairs whose art overlaps by design, each in
// key order, with the most a depth occlusion may cover where the overlap is one.
var overlapByDesign = []struct {
	pair keyPair
	most *Size
}{
	// deskChairBox's backrest crosses its desk.
	{keyPair{"Desk", "DeskChair"}, nil},
	// islandBarMat shows only a sliver past the island.
	{keyPair{"IslandMat", "KitchenIsland"}, nil},
	// A short floor's first desk row (a desk and its filing cabinet) or its phone
	// booth hides the foot of the lamp behind it, whose ground already starts at
	// the band's top.
	{keyPair{"Desk", "FloorLamp"}, nil},
	{keyPair{"FilingCabinet", "FloorLamp"}, &Size{4, 1}},
	{keyPair{"FloorLamp", "PhoneBooth"}, &Size{4, 2}},
	// On a short floor the phone booth's top hides the far corner of the lounge
	// rug behind it.
	{keyPair{"LoungeRug", "PhoneBooth"}, &Size{7, 1}},
	// A rug under what stands on it.
	{keyPair{"LoungeCouch", "LoungeRug"}, nil},
	{keyPair{"MeetingChair", "MeetingRug"}, nil},
	{keyPair{"MeetingRug", "MeetingSofa"}, nil},
	{keyPair{"MeetingRug", "MeetingTable"}, nil},
	// One composed meeting set: in a compact room each piece's art overlaps the
	// edge of the one behind it.
	{keyPair{"MeetingChair", "MeetingSofa"}, nil},
	{keyPair{"MeetingSofa", "MeetingTable"}, nil},
}

// overlapDefects is the overlapKey pairs still overlapping where they should
// not, each in key order: a fix deletes its entry.
var overlapDefects = []keyPair{}

// Two fixtures' art overlaps only as a listed pair, and each listed pair still
// occurs; a corridor appliance's art never lands on a workstation. One test, so
// the census and its grid, which both checks read, are laid out once.
func TestFixturesOverlapOnlyByDesignAndApplianceArtSparesEveryWorkstation(t *testing.T) {
	t.Parallel()
	listed := map[keyPair]bool{}
	for _, e := range overlapByDesign {
		listed[e.pair] = true
	}
	for _, p := range overlapDefects {
		listed[p] = true
	}
	met := map[keyPair]bool{}
	scenes := append(census(t), censusGrid(t)...)
	stray, onWorkstations := make([]string, 0, len(scenes)), make([]string, 0, len(scenes))
	placed := 0
	for _, c := range scenes {
		stray = append(stray, unlistedOverlaps(c.s, listed, met)...)
		onWorkstations = append(onWorkstations, applianceArtOnWorkstations(c.s, c.seed, &placed)...)
	}
	for _, s := range offices(t) {
		stray = append(stray, unlistedOverlaps(s, listed, met)...)
	}
	onWorkstations = append(onWorkstations, tallAislesKeepApplianceArtOffWorkstations(t, &placed)...)
	var neverMet []keyPair
	for p := range listed {
		if !met[p] {
			neverMet = append(neverMet, p)
		}
	}
	var failures []string
	if len(stray) > 0 {
		failures = append(failures, "art overlapping unlisted:\n"+strings.Join(stray, "\n"))
	}
	if len(neverMet) > 0 {
		failures = append(failures, fmt.Sprintf("listed but never met, so delete the entry: %v", neverMet))
	}
	if placed == 0 {
		failures = append(failures, "no appliance was placed, so this pins nothing")
	}
	if len(onWorkstations) > 0 {
		failures = append(failures, "appliance art on a workstation:\n"+strings.Join(onWorkstations, "\n"))
	}
	if len(failures) > 0 {
		t.Error(strings.Join(failures, "\n\n"))
	}
}

// unlistedOverlaps is each overlap of two of s's fixtures' art, but one standing
// on the corridor's runner, that listed lacks or that covers more than its
// bound, described; each other one goes into met.
func unlistedOverlaps(s *Scene, listed, met map[keyPair]bool) []string {
	bound := func(p keyPair) *Size {
		for _, e := range overlapByDesign {
			if e.pair == p {
				return e.most
			}
		}
		return nil
	}
	// The corridor's floor: whatever stands in the corridor stands on it.
	onRunner := func(f, g *Fixture) bool { return f.Kind == FixtureRunner && g.HasContact }
	var stray []string
	fs := s.Fixtures()
	for i := range fs {
		a, after := &fs[i], fs[i+1:]
		for j := range after {
			b := &after[j]
			if !a.Visual.Overlaps(b.Visual) || onRunner(a, b) || onRunner(b, a) {
				continue
			}
			x, y := overlapKey(s, a), overlapKey(s, b)
			pair := keyPair{min(x, y), max(x, y)}
			covered := Size{
				min(a.Visual.Right(), b.Visual.Right()) - max(a.Visual.X, b.Visual.X),
				min(a.Visual.Bottom(), b.Visual.Bottom()) - max(a.Visual.Y, b.Visual.Y),
			}
			most := bound(pair)
			within := most == nil || (covered.W <= most.W && covered.H <= most.H)
			if listed[pair] && within {
				met[pair] = true
			} else {
				stray = append(stray, fmt.Sprintf("%dx%d: %s %v over %s %v",
					s.BufW, s.BufH, kindKey(a.Kind), a.Visual, kindKey(b.Kind), b.Visual))
			}
		}
	}
	return stray
}

func TestNoMeetingFurnitureOrPlantBlocksADoorway(t *testing.T) {
	scenes := offices(t)
	for _, c := range census(t) {
		scenes = append(scenes, c.s)
	}
	obstructive := []FixtureKind{
		FixtureMeetingRug, FixtureMeetingSofa, FixtureMeetingTable, FixtureMeetingChair, FixturePlant,
	}
	met := 0
	for _, s := range scenes {
		for _, d := range s.Doorways {
			met++
			// The cut ends are the jambs' own cells, so the opening lies between.
			var opening Bounds
			if d.Start.Y == d.End.Y {
				opening = Bounds{d.Start.X + 1, d.Start.Y - wallH.cap, d.End.X - d.Start.X - 1, wallH.cap + wallH.thickness}
			} else {
				opening = Bounds{d.Start.X, d.Start.Y + 1, WallThickV, d.End.Y - d.Start.Y - 1}
			}
			for _, f := range s.Fixtures() {
				if slices.Contains(obstructive, f.Kind) && f.Visual.Overlaps(opening) {
					t.Errorf("%dx%d: %s %v in the doorway %v", s.BufW, s.BufH, kindKey(f.Kind), f.Visual, opening)
				}
			}
		}
	}
	if met == 0 {
		t.Error("the sweep met no doorway")
	}
}

var appliances = []Station{StationVendingMachine, StationPrinter}

type applianceArt struct {
	station Station
	art     Bounds
}

// applianceArtAndWorkstations is s's corridor appliances' art, and its
// workstations: each desk, its filing cabinet, its chair and its sitter.
func applianceArtAndWorkstations(s *Scene) ([]applianceArt, []Bounds) {
	var arts []applianceArt
	var work []Bounds
	workstation := []FixtureKind{FixtureDesk, FixtureFilingCabinet, FixtureDeskChair}
	fs := s.Fixtures()
	for i := range fs {
		f := &fs[i]
		if f.Kind == FixtureStation && slices.Contains(appliances, f.Station) {
			arts = append(arts, applianceArt{f.Station, f.Visual})
		}
		if slices.Contains(workstation, f.Kind) {
			work = append(work, f.Visual)
		}
	}
	for _, d := range s.HomeDesks {
		// The desk sitter keeps the upright top-left: their seat cell is the walk
		// anchor the arrival settles on.
		seat := DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, d.Facing, s.Inner)
		work = append(work, Bounds{max(seat.X-CharacterSpriteW/2, 0), max(seat.Y-WalkingYOff, 0), CharacterSpriteW, CharacterSpriteH})
	}
	return arts, work
}

// applianceArtOnWorkstations is each of s's corridor appliances whose art, which
// overhangs north of its aisle (invariant #6), lands on a workstation,
// described, placed counting the appliances.
func applianceArtOnWorkstations(s *Scene, seed uint64, placed *int) []string {
	arts, work := applianceArtAndWorkstations(s)
	*placed += len(arts)
	var out []string
	for _, a := range arts {
		for _, ws := range work {
			if a.art.Overlaps(ws) {
				out = append(out, fmt.Sprintf("%dx%d seed %d aisle %v: %v art %v on %v",
					s.BufW, s.BufH, seed, s.CubicleAisle, a.station, a.art, ws))
			}
		}
	}
	return out
}

type rowSpan struct{ y, h int }

type aisleRows struct {
	aisle      rowSpan
	appliances string
	work       string
}

// rowsOf is the rows an office's appliances and workstations take.
func rowsOf(s *Scene) aisleRows {
	arts, work := applianceArtAndWorkstations(s)
	a := make([]string, 0, len(arts))
	for _, x := range arts {
		a = append(a, fmt.Sprintf("%d:%d:%d", x.station, x.art.Y, x.art.H))
	}
	w := make([]string, 0, len(work))
	for _, b := range work {
		w = append(w, fmt.Sprintf("%d:%d", b.Y, b.H))
	}
	slices.Sort(w)
	return aisleRows{rowSpan{s.CubicleAisle.Y, s.CubicleAisle.H}, strings.Join(a, ","), strings.Join(slices.Compact(w), ",")}
}

// The tall aisles' sweep: its widths, one between, and its seeds.
const (
	tallNarrowest = 96
	tallWidest    = 320
	tallMidWidth  = 208
	tallSeeds     = 3
)

// tallCorners are the width and seed of the two offices every height lays out.
var tallCorners = [][2]int{{tallNarrowest, 0}, {tallWidest, tallSeeds - 1}}

func layOutTall(t *testing.T, w, h, seed int) *Scene {
	t.Helper()
	s, ok := Compute(worldtest.Office().Pack, Full(w, h), nil, uint64(seed))
	if !ok {
		t.Fatalf("%dx%d seed %d lays out", w, h, seed)
	}
	return s
}

// rowsApart reports whether s places every appliance, and none on a row a
// workstation takes. One it didn't place has rows it can't vouch for.
func rowsApart(s *Scene) bool {
	arts, work := applianceArtAndWorkstations(s)
	for _, kind := range appliances {
		if !slices.ContainsFunc(arts, func(a applianceArt) bool { return a.station == kind }) {
			return false
		}
	}
	for _, a := range arts {
		for _, ws := range work {
			if a.art.Y < ws.Bottom() && ws.Y < a.art.Bottom() {
				return false
			}
		}
	}
	return true
}

// tallAislesKeepApplianceArtOffWorkstations is applianceArtOnWorkstations over
// the tall aisles. Art can only overlap a workstation it shares a row with, and
// the height alone fixes every row. So a tall-aisle height whose rows never meet
// is checked once per width; every other tall height sweeps all widths by seeds.
func tallAislesKeepApplianceArtOffWorkstations(t *testing.T, placed *int) []string {
	t.Helper()
	tallLo, tallHi := 10, 14
	var out []string
	tallSeen := map[int]bool{}
	for h := 90; h <= 240; h += stride(1, 3) { // every tall aisle height is met either way
		probe := layOutTall(t, tallCorners[0][0], h, tallCorners[0][1])
		far := layOutTall(t, tallCorners[1][0], h, tallCorners[1][1])
		probeRows, farRows := rowsOf(probe), rowsOf(far)
		if probeRows.aisle != farRows.aisle {
			out = append(out, fmt.Sprintf("%d: the aisle is the height's alone, but %v != %v", h, probeRows.aisle, farRows.aisle))
		}
		if aisleH := probe.CubicleAisle.H; aisleH < tallLo || aisleH > tallHi {
			continue
		}
		tallSeen[probe.CubicleAisle.H] = true
		apart := rowsApart(probe)
		if apart && probeRows != farRows {
			out = append(out, fmt.Sprintf("%d: rows are the height's alone, but %v != %v", h, probeRows, farRows))
		}
		out = append(out, tallWidths(t, h, probeRows, apart, placed)...)
		for i, s := range []*Scene{probe, far} {
			out = append(out, applianceArtOnWorkstations(s, uint64(tallCorners[i][1]), placed)...)
		}
	}
	for h := tallLo; h <= tallHi; h++ {
		if !tallSeen[h] {
			out = append(out, fmt.Sprintf("the sweep must reach every tall aisle, saw %v", tallSeen))
			break
		}
	}
	return out
}

// tallWidths is applianceArtOnWorkstations over the widths of a tall aisle's
// height but its corners: by every seed unless its rows are apart.
func tallWidths(t *testing.T, h int, rows aisleRows, apart bool, placed *int) []string {
	t.Helper()
	sampled := func(w, seed int) bool {
		return !apart || seed == 0 || (w == tallMidWidth && seed == 1)
	}
	isCorner := func(w, seed int) bool {
		return slices.Contains(tallCorners, [2]int{w, seed})
	}
	var out []string
	for w := tallNarrowest; w <= tallWidest; w += stride(8, 56) { // both reach tallMidWidth and tallWidest
		for seed := range tallSeeds {
			if isCorner(w, seed) || !sampled(w, seed) {
				continue
			}
			s := layOutTall(t, w, h, seed)
			if r := rowsOf(s); apart && r != rows {
				out = append(out, fmt.Sprintf("%dx%d seed %d: rows are the height's alone, but %v != %v", w, h, seed, r, rows))
			}
			out = append(out, applianceArtOnWorkstations(s, uint64(seed), placed)...)
		}
	}
	return out
}

// The pantry's entry mat lies inside the pantry's columns: a mat past them lies
// under the room's wall. The pantry is narrowest on the narrowest floors, so one
// censusGridStep of widths from the floor, at every height (every fifth in a
// coarse sweep).
func TestThePantryMatKeepsToThePantrysColumns(t *testing.T) {
	t.Parallel()
	tallest := 0
	for _, sz := range censusSizes() {
		tallest = max(tallest, sz.H)
	}
	met := 0
	for w := minLayoutW(worldtest.Office().Pack); w < minLayoutW(worldtest.Office().Pack)+censusGridStep; w++ {
		for h := minLayoutH(worldtest.Office().Pack); h <= tallest; h += stride(1, 5) {
			for seed := range uint64(censusSeeds) {
				s, ok := Compute(worldtest.Office().Pack, Full(w, h), nil, seed)
				if !ok {
					t.Fatalf("%dx%d seed %d: refused above the floors", w, h, seed)
				}
				mat, ok := s.pantryEntryMat()
				if !ok || s.Pantry == nil {
					continue
				}
				met++
				if b := s.Pantry.Bounds; mat.X < b.X || mat.Right() > b.Right() {
					t.Errorf("%dx%d seed %d: %v in %v", w, h, seed, mat, b)
				}
			}
		}
	}
	if met == 0 {
		t.Error("the census met no pantry mat")
	}
}

// A desk sorts on the row just south of its art: a walker whose feet stand there
// paints over it, and one whose feet are on its last row, behind it, paints
// under it.
func TestADeskSortsBetweenAWalkerBehindItAndOneInFront(t *testing.T) {
	var desk Fixture
	for _, f := range deskFixtures(worldtest.Office().Pack, []Point{{40, 40}}, maxCoord) {
		if f.Kind == FixtureDesk {
			desk = f
		}
	}
	if desk.Backdrop || desk.Tie != FigureOver {
		t.Fatalf("a desk sorts under a figure tied with it: %+v", desk)
	}
	// A walker's row is their feet's row; at an equal row a figure tied with a
	// FigureOver fixture paints over it.
	walkerOver := func(feetY int) bool {
		row := max(feetY-WalkingYOff, 0) + WalkingYOff
		return row > desk.SortRow || (row == desk.SortRow && desk.Tie == FigureOver)
	}
	south := desk.Visual.Bottom()
	if !walkerOver(south) {
		t.Error("a walker in front of the desk is under it")
	}
	if walkerOver(south - 1) {
		t.Error("a walker behind the desk is over it")
	}
}

// deskBoxes is the filing cabinets and desks the layout clears before any scene
// holds them, so the roster must list exactly those boxes in that order.
func TestTheRosterListsEveryBoxTheLayoutClearedForDesks(t *testing.T) {
	for _, s := range offices(t) {
		var points []Point
		for _, d := range s.HomeDesks {
			points = append(points, d.At)
		}
		var got []Bounds
		for _, f := range s.Fixtures() {
			if f.Kind == FixtureFilingCabinet || f.Kind == FixtureDesk {
				got = append(got, f.Visual)
			}
		}
		if want := deskBoxes(worldtest.Office().Pack, points, s.Inner.Bottom()); !slices.Equal(got, want) {
			t.Fatalf("%dx%d: desk fixtures %v, deskBoxes %v", s.BufW, s.BufH, got, want)
		}
	}
}

// Every fixture joins its piece: the visible chrome has art, the flat ones none.
func TestFixturesCarryTheirPieceAndPivot(t *testing.T) {
	flat := []FixtureKind{
		FixtureMeetingRug, FixtureLoungeRug, FixtureDoormat, FixturePantryMat, FixtureIslandMat, FixtureRunner, FixtureNeonSign,
	}
	s := mustCompute(t, Full(192, 158), nil, 0)
	for _, f := range s.Fixtures() {
		isFlat := slices.Contains(flat, f.Kind)
		if isFlat && f.HasPiece {
			t.Errorf("%s is painted without a piece", kindKey(f.Kind))
		}
		if !isFlat && !f.HasPiece {
			t.Errorf("%s has no piece", kindKey(f.Kind))
		}
		if f.Kind == FixturePlant {
			p := s.Plants[f.Item]
			expectPlaced(t, &f, p.Kind.Piece(), p.Pos, PivotCenter)
		}
		if f.Kind == FixtureWall {
			w := s.WallDecor[f.Item]
			expectPlaced(t, &f, w.Kind.Piece(), w.Pos, PivotTopLeft)
		}
	}
	s = mustCompute(t, Full(160, 200), new(16), 0)
	chair := fixtureOf(t, s, FixtureMeetingChair)
	if wp := s.Waypoints[chair.Waypoint]; !isA(wp, MeetingChair) || chair.Facing != wp.Facing || chair.At != wp.Pos {
		t.Errorf("a meeting chair names its waypoint, its facing and its place: %+v", chair)
	}
}

func expectPlaced(t *testing.T, f *Fixture, p art.Piece, at Point, pivot Pivot) {
	t.Helper()
	if !f.HasPiece || f.Piece != p || f.At != at || f.Pivot != pivot {
		t.Errorf("%s %d: %+v", kindKey(f.Kind), f.Item, f)
	}
}

// compute.rs: At its minimum the wall holds every piece it hangs above its trim
// row, the floor indicator over the door included, and its tallest piece needs
// every one of those rows: the minimum is that piece, with no row to spare. A
// short office stands its wall at the minimum.
func TestTheWallsMinimumHoldsItsTallestPieceWithNoRowToSpare(t *testing.T) {
	clocks := 0
	for _, w := range []int{minLayoutW(worldtest.Office().Pack), 96} {
		s := mustCompute(t, Full(w, 60), nil, 0)
		if s.TopMargin != minWallDepth(officeRoom()) {
			t.Errorf("%d: the wall stands at %d, not its minimum %d", w, s.TopMargin, minWallDepth(officeRoom()))
		}
		trim := WallTrimRow(officeRoom(), s.WallBandH())
		var hung []Bounds
		for _, f := range s.Fixtures() {
			if f.Kind == FixtureNeonSign || f.Kind == FixtureClock {
				if f.Kind == FixtureClock {
					clocks++
				}
				hung = append(hung, f.Visual)
			}
		}
		for _, p := range hung {
			if p.Bottom() > trim {
				t.Errorf("%d: %v reaches the trim row %d", w, p, trim)
			}
		}
		window := WindowRows(officeRoom(), s.WallBandH())
		if window.Len() < ElevatorH {
			t.Errorf("%d: the door's window %v is shorter than the door", w, window)
		}
		door := s.DoorRect()
		indicator := FloorIndicatorRows(officeRoom(), door.Y, s.Inner.Y)
		if indicator.Start < s.Inner.Y || indicator.End > door.Y {
			t.Errorf("%d: the floor indicator %v leaves the wall over the door at %d", w, indicator, door.Y)
		}
		tallest := window.Start + ElevatorH
		for _, p := range hung {
			tallest = max(tallest, p.Bottom())
		}
		if tallest != trim {
			t.Errorf("%d: the minimum spares a row: tallest %d, trim %d", w, tallest, trim)
		}
	}
	if clocks == 0 {
		t.Error("no office here hangs a clock to hold")
	}
}

// rooms/meeting.rs: dual-meeting floors (160x120, 192x158, 240x160) stack a room
// by the south edge, whose last rows the corridor shares.
func TestEveryMeetingRugEndsBeforeTheRunner(t *testing.T) {
	southRooms := 0
	for _, wh := range [][2]int{{96, 60}, {160, 96}, {160, 120}, {192, 158}, {240, 144}, {240, 160}, {320, 180}} {
		for seed := range uint64(8) {
			s, ok := Compute(worldtest.Office().Pack, Full(wh[0], wh[1]), nil, seed)
			if !ok {
				continue
			}
			groundEnd := s.Corridor.Y
			for _, f := range s.Fixtures() {
				if f.Kind != FixtureMeetingRug {
					continue
				}
				if s.MeetingRooms[f.Room].Bounds.Bottom() > groundEnd {
					southRooms++
				}
				if f.Visual.Bottom() > groundEnd {
					t.Errorf("%dx%d seed %d: %v past %d", wh[0], wh[1], seed, f.Visual, groundEnd)
				}
			}
		}
	}
	if southRooms == 0 {
		t.Error("no meeting room reaches the corridor")
	}
}
