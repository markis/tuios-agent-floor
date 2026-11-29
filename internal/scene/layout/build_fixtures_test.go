package layout

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func TestABuiltFloorsLaneAndZones(t *testing.T) {
	f := plainFloor(t)
	s := mustBuild(t, f)
	if want := f.Regions[1].Bounds; s.Lane != want {
		t.Errorf("lane %v, want the lane region's %v", s.Lane, want)
	}
	if want := []WanderZone{{f.Regions[0].Bounds, 1}}; !slices.Equal(s.WanderZones, want) {
		t.Errorf("wander zones %v, want the one wandering region's %v", s.WanderZones, want)
	}

	f = plainFloor(t)
	f.Regions[0].Wander = 0
	s = mustBuild(t, f)
	top := plainTop(f)
	whole := Bounds{s.Inner.X, top, s.Inner.W, s.Inner.Bottom() - top}
	if want := []WanderZone{{whole, 1}}; !slices.Equal(s.WanderZones, want) {
		t.Errorf("with no region wandering, wander zones %v, want the whole floor %v", s.WanderZones, want)
	}

	// A region between them with a share below 0 is no zone.
	f = plainFloor(t)
	f.Regions = []Region{
		{Name: "floor", Bounds: f.Regions[0].Bounds, Wander: 3},
		{Name: "nook", Bounds: Bounds{0, 40, 20, 10}, Wander: -2},
		{Name: "lane", Bounds: f.Regions[1].Bounds, Wander: 7},
	}
	s = mustBuild(t, f)
	if want := []WanderZone{{f.Regions[0].Bounds, 3}, {f.Regions[2].Bounds, 7}}; !slices.Equal(s.WanderZones, want) {
		t.Errorf("wander zones %v, want %v", s.WanderZones, want)
	}
}

func TestABuiltFloorsLampsAreItsLightPieces(t *testing.T) {
	// plainFloor's four desks each have a lamp of their own, which lights its
	// desk alone: none is in Lamps.
	f := plainFloor(t)
	if s := mustBuild(t, f); len(s.HomeDesks) != 4 || len(s.Lamps) != 0 {
		t.Errorf("plainFloor's %d desks give lamps %v, want none", len(s.HomeDesks), s.Lamps)
	}

	lamp := catalogPiece(t, "floor_lamp")
	f.Pieces = append(f.Pieces,
		Placed{Piece: lamp, At: Point{90, 40}, Facing: art.South},
		Placed{Piece: lamp, At: Point{50, 66}, Facing: art.South},
	)
	h := lamp.Visual.Y
	s := mustBuild(t, f)
	want := []Point{
		{90, SortRowAt(PivotCenter, Point{90, 40}, h)},
		{50, SortRowAt(PivotCenter, Point{50, 66}, h)},
	}
	if !slices.Equal(s.Lamps, want) {
		t.Errorf("lamps %v, want %v", s.Lamps, want)
	}

	// The ring seals the couch at rank 2: rank 1 drops first, the first lamp
	// with it, and then the ring.
	f.Pieces[3].Optional = 1
	f.Pieces = append(f.Pieces, plantRing(t, 2)...)
	s = mustBuild(t, f)
	if kept := want[1:]; !slices.Equal(s.Lamps, kept) {
		t.Errorf("with the first lamp dropped, lamps %v, want %v", s.Lamps, kept)
	}
}

// fixtureNames is the Furniture of each of fixtures, in order.
func fixtureNames(fixtures []Fixture) []string {
	names := make([]string, len(fixtures))
	for i := range fixtures {
		names[i] = fixtures[i].Furniture
	}
	return names
}

// fixturesOf is the fixtures named name.
func fixturesOf(fixtures []Fixture, name string) []Fixture {
	var out []Fixture
	for i := range fixtures {
		if fixtures[i].Furniture == name {
			out = append(out, fixtures[i])
		}
	}
	return out
}

func TestABuiltFloorsFixtures(t *testing.T) {
	f := plainFloor(t)
	s := mustBuild(t, f)
	fixtures := s.Fixtures()

	want := []string{
		"", "", "", "exit_sign",
		"filing_cabinet", "desk", "desk", "filing_cabinet", "desk", "desk",
		"lounge_couch", "printer", "plant",
	}
	if got := fixtureNames(fixtures); !slices.Equal(got, want) {
		t.Fatalf("fixtures %q, want %q", got, want)
	}
	for i, kind := range []FixtureKind{FixtureNeonSign, FixtureClock, FixtureDoor, FixturePiece} {
		if fixtures[i].Kind != kind {
			t.Errorf("fixture %d is kind %d, want %d", i, fixtures[i].Kind, kind)
		}
	}

	// The couch faces North and has flip_back: we see its back, which hides
	// whoever sits on it. It draws once; its seats draw nothing.
	couch, seats := fixturesOf(fixtures, "lounge_couch"), fixturesOf(fixtures, "couch_seat")
	if len(couch) != 1 || len(seats) != 0 {
		t.Fatalf("%d couch fixtures and %d seat fixtures, want one and none", len(couch), len(seats))
	}
	if !couch[0].Flipped || couch[0].Tie != FixtureOver {
		t.Errorf("couch flipped %t tie %d, want flipped and FixtureOver", couch[0].Flipped, couch[0].Tie)
	}

	wantPrinter(t, s, f.Pieces[1].At)
	wantEntriesPivots(t, fixtures)

	// The ring seals the couch at rank 2, so the plant at rank 1 drops too.
	f.Pieces = append(f.Pieces, plantRing(t, 2)...)
	if got := fixturesOf(mustBuild(t, f).Fixtures(), "plant"); len(got) != 0 {
		t.Errorf("dropped plants have fixtures: %v", got)
	}
}

// wantPrinter fails t unless s's printer, placed at at, is drawn there by its
// entry's 7x8 visual, sorted on its south row, as the stop it is, casting its
// shadow on the row under it.
func wantPrinter(t *testing.T, s *Scene, at Point) {
	t.Helper()
	printer := fixturesOf(s.Fixtures(), "printer")[0]
	stop := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Piece.Name == "printer" })
	if printer.Waypoint != stop {
		t.Errorf("printer's waypoint %d, want %d", printer.Waypoint, stop)
	}
	box := centered(at, Size{7, 8})
	if printer.At != at || printer.Visual != box || printer.SortRow != box.Bottom()-1 {
		t.Errorf("printer at %v visual %v row %d, want at %v visual %v row %d",
			printer.At, printer.Visual, printer.SortRow, at, box, box.Bottom()-1)
	}
	if !printer.HasContact || printer.Contact != (Bounds{box.X, box.Bottom(), box.W, 1}) {
		t.Errorf("printer's contact %v (%t), want the row under its art", printer.Contact, printer.HasContact)
	}
}

// wantEntriesPivots fails t where a fixture naming a catalog entry names one
// the catalog lacks, or is pinned otherwise than its entry says.
func wantEntriesPivots(t *testing.T, fixtures []Fixture) {
	t.Helper()
	cat := worldtest.Office().Pack.Catalog()
	for i := range fixtures {
		fx := &fixtures[i]
		if fx.Furniture == "" {
			continue
		}
		if e, ok := cat[fx.Furniture]; !ok {
			t.Errorf("fixture %d names %q, which the catalog lacks", i, fx.Furniture)
		} else if fx.Pivot != pivotOf(e) {
			t.Errorf("fixture %d %s pivot %d, want its entry's %d", i, fx.Furniture, fx.Pivot, pivotOf(e))
		}
	}
}

// dressedFloor is plainFloor with a rug and the lane's runner, a bookshelf and a
// notice board on the wall, a meeting sofa facing south, and its second desk
// facing north.
func dressedFloor(t *testing.T) *Floor {
	t.Helper()
	f := plainFloor(t)
	f.Finishes = []Finish{
		{Piece: catalogPiece(t, "area_rug"), Bounds: Bounds{19, 36, 22, 7}},
		{Piece: catalogPiece(t, "runner"), Bounds: f.Regions[1].Bounds},
	}
	f.Pieces = append(f.Pieces,
		Placed{Piece: catalogPiece(t, "bookshelf"), At: Point{70, 60}, Facing: art.South, OnWall: true},
		Placed{Piece: catalogPiece(t, "notice_board"), At: Point{90, 0}, Facing: art.South, OnWall: true},
		Placed{Piece: catalogPiece(t, "meeting_sofa"), At: Point{80, 70}, Facing: art.South},
	)
	f.Desks[1].Facing = art.North
	return f
}

func TestABuiltFloorsFinishesLieFlatAfterTheEnginesOwn(t *testing.T) {
	f := dressedFloor(t)
	fixtures := mustBuild(t, f).Fixtures()
	// The neon sign, the clock, the door and the exit sign over it.
	const engines = 4
	for i, fin := range f.Finishes {
		got := fixtures[engines+i]
		if got.Kind != FixturePiece || !got.Backdrop || got.Visual != fin.Bounds || got.Furniture != fin.Piece.Name || got.HasContact {
			t.Errorf("finish %d's fixture %+v, want a backdrop %s over %v casting nothing", i, got, fin.Piece.Name, fin.Bounds)
		}
	}
}

// A sorted finish lies among the pieces, as today's rugs do: it sorts at its top
// row less its lead, under the figures it ties with, still casting nothing and
// listed where the finishes are. One that is not sorted lies flat as before.
func TestASortedFinishSortsAmongThePieces(t *testing.T) {
	f := dressedFloor(t)
	rug := f.Finishes[0]
	fixtureOf := func(f *Floor) Fixture {
		t.Helper()
		fixtures := mustBuild(t, f).Fixtures()
		i := slices.IndexFunc(fixtures, func(x Fixture) bool { return x.Furniture == rug.Piece.Name && x.Visual == rug.Bounds })
		if i < 0 {
			t.Fatalf("no fixture of the rug over %v: %q", rug.Bounds, fixtureNames(fixtures))
		}
		if fixtures[i+1].Furniture != "runner" {
			t.Errorf("the rug's fixture is not followed by the runner's, the next finish: %q", fixtureNames(fixtures))
		}
		return fixtures[i]
	}
	flat := fixtureOf(f)
	if !flat.Backdrop {
		t.Fatalf("premise: an unsorted rug lies flat: %+v", flat)
	}
	f.Finishes[0].Sorted = true
	sorted := fixtureOf(f)
	if sorted.Backdrop || sorted.SortRow != rug.Bounds.Y || sorted.Tie != FigureOver {
		t.Errorf("a sorted rug: backdrop %t, row %d, tie %d; want sorted at its top row %d, under figures",
			sorted.Backdrop, sorted.SortRow, sorted.Tie, rug.Bounds.Y)
	}
	f.Finishes[0].Lead = 2
	led := fixtureOf(f)
	if led.Backdrop || led.SortRow != rug.Bounds.Y-2 {
		t.Errorf("a rug sorted with a lead of 2: backdrop %t, row %d; want sorted at row %d", led.Backdrop, led.SortRow, rug.Bounds.Y-2)
	}
	led.Backdrop, led.SortRow = flat.Backdrop, flat.SortRow
	if led != flat {
		t.Errorf("sorting the rug changed more than its row and its lying flat:\n%+v\nwant\n%+v", led, flat)
	}
}

func TestABuiltFloorsDesksAreTodaysWithTheirShadows(t *testing.T) {
	s := mustBuild(t, dressedFloor(t))
	fixtures := s.Fixtures()
	// The north desk's chair sorts at its sitter's row, over them.
	chairs := fixturesOf(fixtures, "desk_chair")
	if len(chairs) != 1 || chairs[0].Desk != 1 || chairs[0].Tie != FixtureOver ||
		chairs[0].SortRow != DeskSeatRow(officeRoom(), s.HomeDesks[1].At, art.North) {
		t.Errorf("desk chairs %+v, want desk 1's, at its seat row, over its sitter", chairs)
	}
	if desk := fixturesOf(fixtures, "desk")[1]; desk.Desk != 1 || desk.Facing != art.North {
		t.Errorf("desk 1's fixture is desk %d facing %d, want facing north", desk.Desk, desk.Facing)
	}
	for _, name := range []string{"desk", "filing_cabinet", "desk_chair"} {
		for _, fx := range fixturesOf(fixtures, name) {
			if !fx.HasContact {
				t.Errorf("desk %d's %s casts no shadow", fx.Desk, name)
			}
		}
	}
}

func TestABuiltPieceOnTheWallStandsOnItsFoot(t *testing.T) {
	f := dressedFloor(t)
	top := plainTop(f)
	fixtures := mustBuild(t, f).Fixtures()
	// A bookshelf stands on the wall's last row and on the floor under it.
	shelf := fixturesOf(fixtures, "bookshelf")[0]
	if shelf.At != (Point{70, top - 12}) || shelf.Visual.Bottom() != top || shelf.SortRow != top-1 || shelf.Backdrop || !shelf.HasContact {
		t.Errorf("the bookshelf at %v visual %v row %d backdrop %t contact %t, want its art ending on row %d, sorted and casting",
			shelf.At, shelf.Visual, shelf.SortRow, shelf.Backdrop, shelf.HasContact, top-1)
	}
	// A notice board hung there casts no shadow.
	if board := fixturesOf(fixtures, "notice_board")[0]; board.HasContact || board.Visual.Bottom() != top {
		t.Errorf("the notice board's visual %v contact %t, want it hung on the wall's last row, casting nothing", board.Visual, board.HasContact)
	}
}

// A piece on the band hangs with its art's foot NoticeBoardSill rows above the
// band's last row, where today's notice boards hang, whatever its At.Y says. It
// sorts at its art's south row, casts no shadow and changes nothing on the
// floor.
func TestAPieceOnTheBandHangsAboveItsSill(t *testing.T) {
	f := plainFloor(t)
	plain := mustBuild(t, f)
	board := catalogPiece(t, "notice_board")
	f.Pieces = append(f.Pieces, Placed{Piece: board, At: Point{90, 70}, Facing: art.South, OnBand: true})
	s := mustBuild(t, f)
	// Today's: y = WallBandH - (NoticeBoardSill + its height), row 16 of a
	// 120x90 pane, whose band ends on row 22.
	top := s.WallBandH() - (NoticeBoardSill + board.Visual.Y)
	if top != 16 {
		t.Fatalf("premise: a board on a 120x90 pane's band hangs from row %d, not 16", top)
	}
	boards := fixturesOf(s.Fixtures(), "notice_board")
	want := Bounds{90, top, board.Visual.X, board.Visual.Y}
	if len(boards) != 1 {
		t.Fatalf("notice board fixtures %+v, want one", boards)
	}
	if got := boards[0]; got.At != (Point{90, top}) || got.Visual != want || got.SortRow != want.Bottom()-1 ||
		got.Tie != FigureOver || got.Backdrop || got.HasContact {
		t.Errorf("the board on the band: %+v\nwant over %v, sorting at row %d, casting nothing", got, want, want.Bottom()-1)
	}
	if maskGrid(s) != maskGrid(plain) || !slices.Equal(s.Waypoints, plain.Waypoints) {
		t.Error("a board on the band changed the floor's mask or its stops")
	}
}

// A piece on the band whose art would cross the elevator door drops before
// anything is built from it, as a piece on the wall does; one clear of it stays.
// On a 120x100 pane the band ends on row 25 and the door stands on rows 12 to
// 25: a board hangs on rows 19 to 23.
func TestAPieceOnTheBandOverTheDoorDrops(t *testing.T) {
	v := Full(120, 100)
	board := catalogPiece(t, "notice_board")
	plain := mustBuild(t, floorOn(t, v))
	door := DoorRect(officeRoom(), plain.Door)
	f := floorOn(t, v)
	f.Pieces = []Placed{{Piece: board, At: Point{door.X + 2, 0}, Facing: art.South, OnBand: true}}
	hung := f.Pieces[0]
	hung.At = hung.standsAt(officeRoom(), plain.TopMargin)
	if !door.Overlaps(hung.visualBox()) {
		t.Fatalf("premise: the board %v misses the door %v", hung.visualBox(), door)
	}
	if got := fixturesOf(mustBuild(t, f).Fixtures(), "notice_board"); len(got) != 0 {
		t.Errorf("a board on the band across the door: fixtures %+v, want none", got)
	}
	f.Pieces[0].At.X = 40
	if got := fixturesOf(mustBuild(t, f).Fixtures(), "notice_board"); len(got) != 1 {
		t.Errorf("a board on the band clear of the door: fixtures %+v, want one", got)
	}
}

// A piece on the band whose art would come within a column of a piece kept on
// the wall drops, as today's notice boards keep clear of its wall decor; one a
// column clear of it stays, and the wall piece stays either way.
func TestAPieceOnTheBandBesideAWallPieceDrops(t *testing.T) {
	v := Full(120, 100)
	plain := mustBuild(t, floorOn(t, v))
	hungBox := func(p Placed) Bounds {
		p.At = p.standsAt(officeRoom(), plain.TopMargin)
		return p.visualBox()
	}
	screen := Placed{Piece: catalogPiece(t, "meeting_screen"), At: Point{20, 0}, Facing: art.South, OnWall: true}
	wall := hungBox(screen)
	for _, gap := range []int{0, 1} {
		board := Placed{Piece: catalogPiece(t, "notice_board"), Facing: art.South, OnBand: true}
		board.At.X = wall.Right() + gap - hungBox(board).X
		if got := hungBox(board); got.X != wall.Right()+gap || !got.SharesColumns(Bounds{0, 0, v.Size.W, 1}) {
			t.Fatalf("premise: the board's art %v is not %d columns east of the screen's %v", got, gap, wall)
		}
		f := floorOn(t, v)
		f.Pieces = []Placed{screen, board}
		s := mustBuild(t, f)
		if got := fixturesOf(s.Fixtures(), "meeting_screen"); len(got) != 1 {
			t.Fatalf("premise: the screen on the wall at %v: fixtures %+v, want one", wall, got)
		}
		if got, want := len(fixturesOf(s.Fixtures(), "notice_board")), min(gap, 1); got != want {
			t.Errorf("a board on the band %d columns clear of a screen on the wall: %d boards, want %d", gap, got, want)
		}
	}
}

// A couch facing the windows sorts at its sitters' row and hides them, its back
// to us; one that sorts south sorts at its art's south row, as today's lounge
// couch does, still flipped, with its sitters over it at a tie.
func TestACouchSortingSouthSortsAtItsArtsSouthRow(t *testing.T) {
	f := plainFloor(t)
	couch := f.Pieces[0]
	at, h := couch.At, couch.Piece.Visual.Y
	if couch.Piece.Name != "lounge_couch" || couch.Facing != art.North {
		t.Fatalf("premise: piece 0 is a couch facing north, not %s facing %s", couch.Piece.Name, facingName(couch.Facing))
	}
	plain := fixturesOf(mustBuild(t, f).Fixtures(), "lounge_couch")[0]
	if plain.SortRow != SeatedSortRow(officeRoom(), at) || plain.Tie != FixtureOver || !plain.Flipped {
		t.Errorf("a couch facing north sorts at %d tie %d flipped %t, want its sitters' row %d, over them, flipped",
			plain.SortRow, plain.Tie, plain.Flipped, SeatedSortRow(officeRoom(), at))
	}
	f.Pieces[0].SortSouth = true
	south := fixturesOf(mustBuild(t, f).Fixtures(), "lounge_couch")[0]
	if row := SortRowAt(PivotCenter, at, h); south.SortRow != row || south.Tie != FigureOver || !south.Flipped {
		t.Errorf("a couch sorting south sorts at %d tie %d flipped %t, want its art's south row %d, under its sitters, flipped",
			south.SortRow, south.Tie, south.Flipped, row)
	}
	if south.SortRow == plain.SortRow {
		t.Error("premise: the couch's south row is its sitters'")
	}
	south.SortRow, south.Tie = plain.SortRow, plain.Tie
	if south != plain {
		t.Errorf("sorting south changed more than the couch's row and tie:\n%+v\nwant\n%+v", south, plain)
	}
}

func TestABuiltSofaFacingSouthShowsItsSitters(t *testing.T) {
	sofa := fixturesOf(mustBuild(t, dressedFloor(t)).Fixtures(), "meeting_sofa")[0]
	if row := SeatedSortRow(officeRoom(), Point{80, 70}); sofa.SortRow != row || sofa.Tie != FigureOver || sofa.Flipped {
		t.Errorf("the sofa sorts at %d tie %d flipped %t, want its sitters' row %d, under them, unflipped",
			sofa.SortRow, sofa.Tie, sofa.Flipped, row)
	}
}

func TestABuiltScenesContractNamesWhatItLacks(t *testing.T) {
	if err := mustBuild(t, plainFloor(t)).checkContract(); err != nil {
		t.Fatalf("a built floor breaks its readers' contract: %v", err)
	}
	zones := func(weights ...int) func(*Scene) {
		return func(s *Scene) {
			s.WanderZones = nil
			for _, w := range weights {
				s.WanderZones = append(s.WanderZones, WanderZone{s.Inner, w})
			}
		}
	}
	for _, tc := range []struct {
		name  string
		spoil func(*Scene)
		is    error
		want  string
	}{
		{"a waypoint with no piece", func(s *Scene) { s.Waypoints[3].Piece = nil }, errSceneNoPiece, "waypoint 3 at (60,84)"},
		{"a waypoint with no pose", func(s *Scene) {
			idle := *s.Waypoints[3].Piece
			idle.Pose = ""
			s.Waypoints[3].Piece = &idle
		}, errSceneNoPose, "waypoint 3 at (60,84)"},
		{"no wander zone", zones(), errSceneNoZone, "0 wander zones"},
		{"zones with no share", zones(0, 0), errSceneNoZone, "2 wander zones sharing 0"},
		{"zones whose shares sum below 0", zones(4, -6), errSceneNoZone, "sharing -2"},
		{"no mask", func(s *Scene) { s.Walkable = nil }, errSceneNoMask, "mask"},
		{"no reach set", func(s *Scene) { s.Reachable = nil }, errSceneNoReach, "reach"},
		{"no lane", func(s *Scene) { s.Lane = Bounds{} }, errSceneNoLane, "lane"},
		{"a lane with no rows", func(s *Scene) { s.Lane.H = 0 }, errSceneNoLane, "lane"},
		// The first that fails is the one named.
		{"no piece and no mask", func(s *Scene) { s.Waypoints[0].Piece, s.Walkable = nil, nil }, errSceneNoPiece, "waypoint 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := mustBuild(t, plainFloor(t))
			tc.spoil(s)
			err := s.checkContract()
			if !errors.Is(err, tc.is) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q naming %q", err, tc.is, tc.want)
			}
		})
	}
}

// todaysPieces is the roster's kinds whose fixture is one catalog piece at one
// point, as a Floor places one.
var todaysPieces = map[FixtureKind]bool{
	FixtureStation: true, FixturePlant: true, FixturePod: true, FixtureWall: true, FixtureMeetingSofa: true,
	FixtureMeetingTable: true, FixtureMeetingChair: true, FixtureSideTable: true, FixtureFloorLamp: true,
	FixtureFishTank: true, FixtureKitchenIsland: true, FixtureWaterCooler: true, FixtureTrashBin: true,
	FixtureCoatRack: true,
}

// asPlaced is today's fixture want as a Floor places its piece, on a floor whose
// first row is topMargin; false for a wall decor hung higher than a piece on the
// wall stands (the exit sign).
func asPlaced(want *Fixture, topMargin int) (Placed, bool) {
	e := worldtest.Office().Pack.Catalog()[want.Furniture]
	p := Placed{Piece: e, At: want.At, Facing: art.South}
	switch {
	case want.Kind == FixtureMeetingChair:
		p.Facing = want.Facing
	case want.Flipped:
		p.Facing = art.North
	}
	if pivotOf(e) == PivotTopLeft {
		// Today's counter is pinned by its center and its coat rack by its pole.
		p.At = want.TopLeft()
	}
	if want.Kind == FixtureWall && want.Visual.Y < topMargin {
		p.OnWall = true
		return p, want.Visual.Bottom() == topMargin
	}
	return p, true
}

// drawing is what paint reads of a fixture of entry e to draw and sort it: At
// only where it pins the art by its center (a corner-pinned piece draws from
// its box), Facing only for the meeting chair's painter, Piece only for the
// steam, as a catalog piece's art is its entry's, and Waypoint only where stop
// says it is a stop paint asks after.
type drawing struct {
	at                            Point
	pivot                         Pivot
	visual, contact               Bounds
	sortRow, waypoint             int
	tie                           Tie
	backdrop, flipped, hasContact bool
	furniture                     string
	facing                        art.Facing
	piece                         art.Piece
}

func drawingOf(f *Fixture, e *art.Furniture, stop bool) drawing {
	d := drawing{
		pivot: f.Pivot, visual: f.Visual, contact: f.Contact, sortRow: f.SortRow, tie: f.Tie,
		backdrop: f.Backdrop, flipped: f.Flipped, hasContact: f.HasContact, furniture: f.Furniture,
	}
	if stop {
		d.waypoint = f.Waypoint
	}
	if f.Pivot == PivotCenter {
		d.at = f.At
	}
	if e.Painter == "meeting_chair" {
		d.facing = f.Facing
	}
	if e.Has(art.TraitSteam) {
		d.piece = f.Piece
	}
	return d
}

// Each piece today's roster places is drawn, sorted, tied, flipped and shadowed
// as the same entry is placed on a built floor at the same point. Today's lounge
// couch is the exception: it sorts a row lower under its sitters with them on
// top at a tie, which orders it against every figure as the built couch, at its
// sitters' row and on top at a tie, is ordered.
func TestABuiltPieceIsDrawnAsTodaysRosterDrawsIt(t *testing.T) {
	met := map[FixtureKind]bool{}
	for _, v := range []Viewport{Full(192, 160), Full(226, 150), Full(300, 200)} {
		for floor := range goldenFloors {
			s := mustCompute(t, v, nil, FloorSeed(floor))
			for _, want := range s.Fixtures() {
				if !todaysPieces[want.Kind] {
					continue
				}
				p, ok := asPlaced(&want, s.TopMargin)
				if !ok {
					continue
				}
				met[want.Kind] = true
				// A station's and a chair's fixture name their stop, found here by
				// where it is.
				stop := want.Kind == FixtureStation || want.Kind == FixtureMeetingChair
				index := -1
				if stop {
					index = slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Piece.Name == want.Furniture && w.Pos == want.At })
					if index < 0 {
						t.Errorf("%v floor %d: no %s stop at %v", v, floor, want.Furniture, want.At)
					}
				}
				got, ok := p.fixture(worldtest.Office().Pack, s.TopMargin, index)
				if !ok || drawingOf(&got, p.Piece, stop) != drawingOf(&want, p.Piece, stop) {
					t.Errorf("%v floor %d: built %s (%t)\n%+v\ntoday's\n%+v", v, floor, want.Furniture, ok, got, want)
				}
			}
		}
	}
	for kind := range todaysPieces {
		if !met[kind] {
			t.Errorf("no floor places a fixture of kind %d", kind)
		}
	}
}

// A stop is visited from beside its art, whichever way its entry pins it: its
// waypoint is the middle of its box, which the approach scans out from.
func TestAStopIsVisitedOffItsBoxHoweverItIsPinned(t *testing.T) {
	f := plainFloor(t)
	corner := Point{40, 62}
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "pantry_counter"), At: corner, Facing: art.South})
	s := mustBuild(t, f)
	for _, tc := range []struct {
		name string
		box  Bounds
	}{
		{"pantry_counter", Bounds{corner.X, corner.Y, 32, 10}},
		{"printer", centered(f.Pieces[1].At, Size{7, 8})},
	} {
		i := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Piece.Name == tc.name })
		w := &s.Waypoints[i]
		if mid := (Point{tc.box.X + tc.box.W/2, tc.box.Y + tc.box.H/2}); w.Pos != mid {
			t.Errorf("%s's stop at %v, want its box's middle %v", tc.name, w.Pos, mid)
		}
		for d, desk := range s.HomeDesks {
			a := s.Approach(w, desk.At)
			if a == w.Pos || !s.Walkable.Walkable(a.X, a.Y) || tc.box.Contains(a) {
				t.Errorf("%s from desk %d: approach %v, want a walkable cell off its box %v", tc.name, d, a, tc.box)
			}
			if st := s.Stand(w, desk.At); st != a {
				t.Errorf("%s from desk %d: stand %v, approach %v", tc.name, d, st, a)
			}
		}
		// The fixture stays pinned as its entry says, and names the stop.
		fx := fixturesOf(s.Fixtures(), tc.name)[0]
		if fx.Visual != tc.box || fx.Waypoint != i {
			t.Errorf("%s's fixture over %v naming stop %d, want over %v naming %d", tc.name, fx.Visual, fx.Waypoint, tc.box, i)
		}
	}
	if fx := fixturesOf(s.Fixtures(), "pantry_counter")[0]; fx.At != corner {
		t.Errorf("the counter's fixture at %v, want its corner %v", fx.At, corner)
	}
}

// todaysChair is a meeting chair of today's office whose sitter faces facing:
// its waypoint and its fixture.
func todaysChair(t *testing.T, facing art.Facing) (Waypoint, Fixture) {
	t.Helper()
	for floor := range goldenFloors {
		s := mustCompute(t, Full(226, 150), nil, FloorSeed(floor))
		fixtures := s.Fixtures()
		for i := range fixtures {
			if fx := &fixtures[i]; fx.Kind == FixtureMeetingChair && s.Waypoints[fx.Waypoint].Facing == facing {
				return s.Waypoints[fx.Waypoint], *fx
			}
		}
	}
	t.Fatalf("premise: no floor at 226x150 has a meeting chair facing %s", facingName(facing))
	return Waypoint{}, Fixture{}
}

// moved is f drawn d further on: its anchor, its boxes and its sort row.
func moved(f *Fixture, d Point) Fixture {
	m := *f
	m.At = Point{f.At.X + d.X, f.At.Y + d.Y}
	m.Visual.X, m.Visual.Y = f.Visual.X+d.X, f.Visual.Y+d.Y
	m.Contact.X, m.Contact.Y = f.Contact.X+d.X, f.Contact.Y+d.Y
	m.SortRow += d.Y
	return m
}

// A meeting chair placed facing East or West is today's chair facing that way:
// its sitter faces as today's does, and its fixture faces so too, which puts the
// painter's backrest on the side away from the table.
func TestABuiltMeetingChairFacesAsTodaysDoes(t *testing.T) {
	for _, tc := range []struct {
		facing art.Facing
		at     Point
	}{{art.East, Point{80, 62}}, {art.West, Point{95, 62}}} {
		today, todayFx := todaysChair(t, tc.facing)
		f := plainFloor(t)
		f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "meeting_chair"), At: tc.at, Facing: tc.facing})
		s := mustBuild(t, f)

		i := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Piece.Name == "meeting_chair" })
		if i < 0 {
			t.Fatalf("a chair facing %s is no stop", facingName(tc.facing))
		}
		if w := s.Waypoints[i]; w.Pos != tc.at || w.Facing != today.Facing || w.Piece != today.Piece {
			t.Errorf("a chair facing %s: stop at %v facing %s at %s, want at %v facing %s at %s as today's",
				facingName(tc.facing), w.Pos, facingName(w.Facing), w.Piece.Name, tc.at, facingName(today.Facing), today.Piece.Name)
		}
		chair := fixturesOf(s.Fixtures(), "meeting_chair")
		if len(chair) != 1 || chair[0].Waypoint != i {
			t.Fatalf("a chair facing %s: fixtures %+v, want one naming stop %d", facingName(tc.facing), chair, i)
		}
		want := moved(&todayFx, Point{tc.at.X - todayFx.At.X, tc.at.Y - todayFx.At.Y})
		e := catalogPiece(t, "meeting_chair")
		if got := chair[0]; got.Facing != tc.facing || drawingOf(&got, e, false) != drawingOf(&want, e, false) {
			t.Errorf("a chair facing %s draws\n%+v\nwant today's\n%+v", facingName(tc.facing), got, want)
		}
	}
}

// floorOn is a bare valid floor on vp, at least 112 wide: the floor wandering,
// a lane on its last 12 rows, and four desks facing South ten rows into it.
func floorOn(t *testing.T, vp Viewport) *Floor {
	t.Helper()
	inner, _ := vp.Inner()
	top := topMarginOf(officeRoom(), vp.Size.H, inner.Y)
	floor := floorArea(inner, top)
	f := &Floor{
		Pack:     worldtest.Office().Pack,
		Viewport: vp,
		Regions: []Region{
			{Name: "floor", Bounds: floor, Wander: 1},
			{Name: "lane", Bounds: Bounds{floor.X, floor.Bottom() - 12, floor.W, 12}},
		},
		Lane: "lane",
	}
	for i := range 4 {
		f.Desks = append(f.Desks, HomeDesk{At: Point{inner.X + 6 + 26*i, top + 10}, Facing: art.South})
	}
	if err := f.Check(); err != nil {
		t.Fatalf("the bare floor on %v: %v", vp, err)
	}
	return f
}

// exitSigns is the exit sign fixtures of fixtures.
func exitSigns(fixtures []Fixture) []Fixture { return fixturesOf(fixtures, CatalogName(ExitSign)) }

// The engine hangs the exit sign over a built floor's door as it does over
// today's: where today's roster has one, at the same place and drawn the same,
// straight after the door; where it has none, none.
func TestABuiltFloorHangsTheExitSignAsTodaysDoes(t *testing.T) {
	absent := 0
	for _, v := range []Viewport{
		Full(120, 90), Full(100, 80), Full(226, 150), Full(120, 60), Full(168, 59),
		{Size: Size{120, 90}, Insets: Insets{Top: 3, Left: 2}},
	} {
		today := exitSigns(mustCompute(t, v, nil, 0).Fixtures())
		fixtures := mustBuild(t, floorOn(t, v)).Fixtures()
		built := exitSigns(fixtures)
		if len(built) != len(today) {
			t.Errorf("%v: %d exit signs built, %d today", v, len(built), len(today))
			continue
		}
		if len(today) == 0 {
			absent++
			continue
		}
		e := catalogPiece(t, "exit_sign")
		got, want := built[0], today[0]
		if got.Kind != FixturePiece || drawingOf(&got, e, false) != drawingOf(&want, e, false) || got.Piece != want.Piece {
			t.Errorf("%v: the built exit sign\n%+v\ntoday's\n%+v", v, got, want)
		}
		door := slices.IndexFunc(fixtures, func(f Fixture) bool { return f.Kind == FixtureDoor })
		if door+1 >= len(fixtures) || fixtures[door+1].Furniture != CatalogName(ExitSign) {
			t.Errorf("%v: the exit sign does not follow the door: %q", v, fixtureNames(fixtures))
		}
	}
	if absent == 0 {
		t.Error("premise: no size leaves the exit sign out")
	}
}

// A door so far west that the exit sign over it would cross the neon sign has
// none, as today's wall decor drops there.
func TestNoExitSignHangsOverTheNeonSign(t *testing.T) {
	s := &Scene{pack: worldtest.Office().Pack, Inner: Bounds{0, 0, 120, 90}, Door: Point{5, 9}}
	pos, ok := ExitSignPos(worldtest.Office().Pack, s.Door, s.Inner.Y)
	if !ok || !s.BoardPanel().Overlaps(boxed(pos, Def(worldtest.Office().Pack, ExitSign).Visual)) {
		t.Fatalf("premise: the sign at %v (%t) does not cross the neon sign %v", pos, ok, s.BoardPanel())
	}
	if f, ok := s.exitSign(); ok {
		t.Errorf("an exit sign over the neon sign: %+v", f)
	}
	s.Door = Point{60, 9}
	if _, ok := s.exitSign(); !ok {
		t.Error("no exit sign over a door clear of the neon sign")
	}
}

// A piece on the wall whose art would cross the neon sign's panel drops before
// anything is built from it, as today's wall decor does: no ground, no stop and
// no fixture. On a 120x60 pane the wall's last row is 19, so a bookshelf stands
// on rows 8 to 19, and the panel's last row is 8.
func TestAPieceOnTheWallUnderTheNeonSignDrops(t *testing.T) {
	v := Full(120, 60)
	shelf := catalogPiece(t, "bookshelf")
	plain := mustBuild(t, floorOn(t, v))
	f := floorOn(t, v)
	f.Pieces = []Placed{
		{Piece: shelf, At: Point{10, 0}, Facing: art.South, OnWall: true},
		{Piece: shelf, At: Point{60, 0}, Facing: art.South, OnWall: true},
	}
	s := mustBuild(t, f)
	if under := (Bounds{10, 8, 8, 12}); !s.BoardPanel().Overlaps(under) {
		t.Fatalf("premise: the first shelf %v does not cross the neon sign %v", under, s.BoardPanel())
	}
	shelves := fixturesOf(s.Fixtures(), "bookshelf")
	if len(shelves) != 1 || shelves[0].At.X != 60 {
		t.Errorf("bookshelf fixtures %+v, want only the one at column 60", shelves)
	}
	if !slices.Equal(s.Waypoints, plain.Waypoints) {
		t.Errorf("waypoints %v, want the bare floor's %v", s.Waypoints, plain.Waypoints)
	}
	f.Pieces = f.Pieces[1:]
	kept := mustBuild(t, f)
	if maskGrid(kept) == maskGrid(plain) {
		t.Fatal("premise: the shelf clear of the neon sign stamps no ground")
	}
	if maskGrid(s) != maskGrid(kept) {
		t.Error("the shelf under the neon sign changed the mask")
	}
}

// A piece on the wall whose art would cross the elevator door's box or the exit
// sign's drops before anything is built from it, as one under the neon sign
// does; one clear of all three stays.
func TestAPieceOnTheWallOverTheDoorDrops(t *testing.T) {
	v := Full(120, 100)
	shelf := catalogPiece(t, "bookshelf")
	plain := mustBuild(t, floorOn(t, v))
	door := plain.Door
	sign, ok := ExitSignPos(worldtest.Office().Pack, door, plain.Inner.Y)
	if !ok {
		t.Fatal("premise: no exit sign over the door")
	}
	for name, x := range map[string]int{
		"across the door's columns": door.X + 1,
		"across the exit sign":      sign.X,
		"across the door's edge":    door.X - Def(worldtest.Office().Pack, Bookshelf).Visual.W + 1,
	} {
		f := floorOn(t, v)
		f.Pieces = []Placed{{Piece: shelf, At: Point{x, 0}, Facing: art.South, OnWall: true}}
		hung := f.Pieces[0]
		hung.At = hung.standsAt(officeRoom(), plain.TopMargin)
		doorBox := DoorRect(officeRoom(), door)
		if !doorBox.Overlaps(hung.visualBox()) && !boxed(sign, Def(worldtest.Office().Pack, ExitSign).Visual).Overlaps(hung.visualBox()) {
			t.Fatalf("%s: premise: the shelf %v misses the door %v and the sign", name, hung.visualBox(), doorBox)
		}
		s := mustBuild(t, f)
		if got := fixturesOf(s.Fixtures(), "bookshelf"); len(got) != 0 {
			t.Errorf("%s: bookshelf fixtures %+v, want none", name, got)
		}
		if !slices.Equal(s.Waypoints, plain.Waypoints) || maskGrid(s) != maskGrid(plain) {
			t.Errorf("%s: the dropped shelf changed the waypoints or the mask", name)
		}
	}
	f := floorOn(t, v)
	f.Pieces = []Placed{{Piece: shelf, At: Point{40, 0}, Facing: art.South, OnWall: true}}
	if got := fixturesOf(mustBuild(t, f).Fixtures(), "bookshelf"); len(got) != 1 {
		t.Errorf("a shelf clear of the door and signs: fixtures %+v, want one", got)
	}
}
