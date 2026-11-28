package layout

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"tuios-office/internal/scene/art"
)

func mustBuild(t *testing.T, f *Floor) *Scene {
	t.Helper()
	s, err := Build(f)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return s
}

func catalogPiece(t *testing.T, name string) *art.Furniture {
	t.Helper()
	f, ok := art.BundledFurniture()[name]
	if !ok {
		t.Fatalf("the catalog has no %s", name)
	}
	return f
}

// plainTop is plainFloor's top margin, the floor's first row.
func plainTop(f *Floor) int {
	inner, _ := f.Viewport.Inner()
	return topMarginOf(f.Viewport.Size.H, inner.Y)
}

// cutOff is the walkable cells of s no walk from its door reaches.
func cutOff(s *Scene) []Point { return unreachableWalkableCells(s.Walkable, s.DoorThreshold) }

func TestAPlainFloorBuilds(t *testing.T) {
	f := plainFloor(t)
	s := mustBuild(t, f)

	if !slices.Equal(s.HomeDesks, f.Desks) {
		t.Errorf("desks %v, want %v", s.HomeDesks, f.Desks)
	}
	c := mustCompute(t, f.Viewport, nil, 0)
	if s.BufW != c.BufW || s.BufH != c.BufH || s.Inner != c.Inner || s.TopMargin != c.TopMargin ||
		s.Door != c.Door || s.DoorThreshold != c.DoorThreshold {
		t.Errorf("built %dx%d inner %v top %d door %v threshold %v; Compute's %dx%d inner %v top %d door %v threshold %v",
			s.BufW, s.BufH, s.Inner, s.TopMargin, s.Door, s.DoorThreshold,
			c.BufW, c.BufH, c.Inner, c.TopMargin, c.Door, c.DoorThreshold)
	}

	// The couch faces North, as today's lounge does: its seats are the catalog's
	// turned half a turn, then taken west to east.
	seat, printer := catalogPiece(t, "couch_seat"), catalogPiece(t, "printer")
	couch, at := f.Pieces[0].At, f.Pieces[1].At
	want := []Waypoint{
		{Pos: Point{couch.X - 6, couch.Y}, Facing: art.North, Piece: seat},
		{Pos: couch, Facing: art.North, Piece: seat},
		{Pos: Point{couch.X + 6, couch.Y}, Facing: art.North, Piece: seat},
		{Pos: at, Facing: art.South, Piece: printer},
	}
	if !slices.Equal(s.Waypoints, want) {
		t.Errorf("waypoints\n%v\nwant\n%v", s.Waypoints, want)
	}
	wantAllInReach(t, s)
}

// wantAllInReach fails where s leaves a cell or desk out of reach of its door:
// a walkable cell no flood from the threshold reaches, a routing cell the
// router can stand in but does not reach, or a desk seat with no approach.
func wantAllInReach(t *testing.T, s *Scene) {
	t.Helper()
	if cut := cutOff(s); len(cut) > 0 {
		t.Errorf("%d walkable cells are cut off from the door, the first %v", len(cut), cut[0])
	}
	if th := s.DoorThreshold; !s.Walkable.Walkable(th.X, th.Y) || !s.Reachable.Reaches(th) {
		t.Errorf("the door's threshold %v is not routable", th)
	}
	// Reaches is coarse: it answers for a pixel's routing cell, and a walkable
	// pixel in a cell too cramped to stand in reads unreached.
	dims := CellDims(s.Walkable)
	for cy := range dims.H {
		for cx := range dims.W {
			if a := CellAnchor(s.Walkable, cx, cy); CellWalkable(s.Walkable, cx, cy) && !s.Reachable.Reaches(a) {
				t.Errorf("routing cell %d,%d (anchor %v) is walkable and unreached", cx, cy, a)
			}
		}
	}
	for i, d := range s.HomeDesks {
		if seat := DeskWalkAnchorFacing(d.At, d.Facing, s.Inner); s.DeskApproach(d) == seat {
			t.Errorf("desk %d at %v: no approach to its seat %v", i, d.At, seat)
		}
		// The guard's own question: the South seat, where a North desk retreats.
		if !deskRoutable(d.At, art.South, s.Inner, s.Walkable, s.Reachable) {
			t.Errorf("desk %d at %v: its South seat is not routable", i, d.At)
		}
	}
}

func TestACouchFacingSouthKeepsTheCatalogsSeats(t *testing.T) {
	f := plainFloor(t)
	f.Pieces[0].Facing = art.South
	s := mustBuild(t, f)
	couch := f.Pieces[0].At
	var got []Waypoint
	for _, w := range s.Waypoints {
		if w.Piece.Name == "couch_seat" {
			got = append(got, w)
		}
	}
	seat := catalogPiece(t, "couch_seat")
	want := []Waypoint{
		{Pos: Point{couch.X - 6, couch.Y}, Facing: art.South, Piece: seat},
		{Pos: couch, Facing: art.South, Piece: seat},
		{Pos: Point{couch.X + 6, couch.Y}, Facing: art.South, Piece: seat},
	}
	if !slices.Equal(got, want) {
		t.Errorf("couch seats %v, want %v", got, want)
	}
}

// seatsOn is the waypoints of s resting at the entry called name, in order.
func seatsOn(s *Scene, name string) []Waypoint {
	var seats []Waypoint
	for _, w := range s.Waypoints {
		if w.Piece.Name == name {
			seats = append(seats, w)
		}
	}
	return seats
}

func TestASofasSeatsTurnWithItsBody(t *testing.T) {
	seat := catalogPiece(t, "meeting_sofa_seat")
	for _, facing := range []art.Facing{art.North, art.South} {
		f := plainFloor(t)
		f.Pieces[0].Piece = catalogPiece(t, "meeting_sofa")
		f.Pieces[0].Facing = facing
		at := f.Pieces[0].At
		// West to east whichever way it faces: facing South in the catalog's
		// order, which runs so, and facing North taken so. A North sofa is
		// Compute's lower meeting sofa, its sitters facing the table north of it.
		want := []Waypoint{
			{Pos: Point{at.X - 6, at.Y}, Facing: facing, Piece: seat},
			{Pos: at, Facing: facing, Piece: seat},
			{Pos: Point{at.X + 6, at.Y}, Facing: facing, Piece: seat},
		}
		if got := seatsOn(mustBuild(t, f), "meeting_sofa_seat"); !slices.Equal(got, want) {
			t.Errorf("a sofa facing %v: seats %v, want %v", facing, got, want)
		}
	}
}

func TestASeatWithNoSideToWalkUpFromIsSkipped(t *testing.T) {
	f := plainFloor(t)
	// The couch between the desks and the lane, a box all round it past the 14
	// rows and columns a seat's approach scans: no seat has a side to walk up
	// from, and no walkable cell is cut off.
	f.Pieces[0].At = Point{60, 66}
	f.Blocked = []Bounds{{40, 52, 41, 29}}
	s := mustBuild(t, f)
	seats := seatsOn(s, "couch_seat")
	if len(seats) != 3 {
		t.Fatalf("%d couch seats, want 3 still waypoints", len(seats))
	}
	origin := s.HomeDesks[0].At
	for _, w := range seats {
		if got := s.Approach(&w, origin); got != w.Pos {
			t.Errorf("seat %v: approach %v, want the seat itself, the sign to skip it", w.Pos, got)
		}
	}
	wantAllInReach(t, s)
}

// A cap of 0 or fewer seats no one, which Check refuses (wrongFloors).
func TestMaxDesksCutsTheDesks(t *testing.T) {
	for _, tc := range []struct {
		max  int
		want int
	}{{1, 1}, {2, 2}, {4, 4}, {9, 4}} {
		f := plainFloor(t)
		f.MaxDesks = new(tc.max)
		s := mustBuild(t, f)
		if !slices.Equal(s.HomeDesks, f.Desks[:tc.want]) {
			t.Errorf("MaxDesks %d: desks %v, want the first %d", tc.max, s.HomeDesks, tc.want)
		}
	}
}

// wantWalkable fails for each cell whose walkability is not want.
func wantWalkable(t *testing.T, s *Scene, want bool, what string, cells ...Point) {
	t.Helper()
	for _, c := range cells {
		if got := s.Walkable.Walkable(c.X, c.Y); got != want {
			t.Errorf("%s: cell %v walkable %t, want %t", what, c, got, want)
		}
	}
}

// cellsOf is every cell of b.
func cellsOf(b Bounds) []Point {
	var cells []Point
	for y := b.Y; y < b.Bottom(); y++ {
		for x := b.X; x < b.Right(); x++ {
			cells = append(cells, Point{x, y})
		}
	}
	return cells
}

func TestTheMaskBlocksEachPiecesPaddedGround(t *testing.T) {
	f := plainFloor(t)
	f.Blocked = []Bounds{{70, 60, 5, 4}}
	s := mustBuild(t, f)

	// The printer at (60,84): a 7x8 visual centered there, its 7x3 footprint on
	// the visual's last rows (columns 57..63, rows 85..87), the catalog's default
	// pad of 1 all round.
	printer := Bounds{56, 84, 9, 5}
	wantWalkable(t, s, false, "printer's padded ground", cellsOf(printer)...)
	wantWalkable(t, s, true, "past the printer's pad", Point{55, 85}, Point{65, 85}, Point{60, 83})

	// The couch at (30,36): a 20x7 visual, its 16x3 footprint centered in it, a
	// pad of 2 all round.
	couch := Bounds{20, 33, 20, 7}
	wantWalkable(t, s, false, "couch's padded ground", cellsOf(couch)...)
	wantWalkable(t, s, true, "past the couch's pad", Point{19, 36}, Point{40, 36}, Point{30, 32}, Point{30, 40})

	wantWalkable(t, s, false, "blocked box", cellsOf(f.Blocked[0])...)
	wantWalkable(t, s, true, "past the blocked box", Point{69, 61}, Point{75, 61}, Point{72, 59}, Point{72, 64})
}

func TestAPieceOnTheWallStandsOnItsLastRow(t *testing.T) {
	f := plainFloor(t)
	top := plainTop(f)
	plain := mustBuild(t, f)

	// A notice board has no footprint: hung on the wall, it blocks nothing.
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "notice_board"), At: Point{70, 0}, Facing: art.South, OnWall: true})
	if got, want := maskGrid(mustBuild(t, f)), maskGrid(plain); got != want {
		t.Error("a notice board on the wall changed the mask")
	}

	// A bookshelf stands on the floor under the wall: its 8x12 art ends on the
	// row above the top margin, its 8x3 footprint on the art's last rows
	// (columns 70..77, rows top-3..top-1), padded by the catalog's default 1. Its
	// At.Y is ignored.
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "bookshelf"), At: Point{70, 60}, Facing: art.South, OnWall: true})
	s := mustBuild(t, f)
	wantWalkable(t, s, false, "bookshelf's padded ground", cellsOf(Bounds{69, top - 4, 10, 5})...)
	wantWalkable(t, s, true, "around the bookshelf", Point{68, top - 2}, Point{79, top - 2}, Point{73, top + 1}, Point{73, 60})
}

func TestAGatherRegionGroupsItsChattingStops(t *testing.T) {
	f := plainFloor(t)
	f.Regions = append(f.Regions, Region{Name: "lounge", Bounds: Bounds{8, 28, 36, 14}, Gather: true})
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "phone_booth"), At: Point{14, 36}, Facing: art.South})
	s := mustBuild(t, f)

	type group struct {
		group int
		has   bool
	}
	groups := func(s *Scene) map[string][]group {
		out := map[string][]group{}
		for _, w := range s.Waypoints {
			out[w.Piece.Name] = append(out[w.Piece.Name], group{w.Group, w.HasGroup})
		}
		return out
	}
	got := groups(s)
	if want := []group{{0, true}, {0, true}, {0, true}}; !slices.Equal(got["couch_seat"], want) {
		t.Errorf("couch seats %v, want one group, the first", got["couch_seat"])
	}
	// A phone booth never chats ("none"), so it stays out of the group around it.
	if want := []group{{0, false}}; !slices.Equal(got["phone_booth"], want) {
		t.Errorf("phone booth %v, want no group", got["phone_booth"])
	}
	if want := []group{{0, false}}; !slices.Equal(got["printer"], want) {
		t.Errorf("printer outside every gather region %v, want no group", got["printer"])
	}

	f.Regions = append(f.Regions, Region{Name: "copy corner", Bounds: Bounds{50, 79, 20, 10}, Gather: true})
	got = groups(mustBuild(t, f))
	if want := []group{{0, true}, {0, true}, {0, true}}; !slices.Equal(got["couch_seat"], want) {
		t.Errorf("with two gather regions, couch seats %v, want group 0", got["couch_seat"])
	}
	if want := []group{{1, true}}; !slices.Equal(got["printer"], want) {
		t.Errorf("with two gather regions, printer %v, want group 1", got["printer"])
	}
}

// walledRoom is plainFloor with a room in its west columns, walled on the east
// with the doors given, the first desk gone and the couch moved out of it.
func walledRoom(t *testing.T, doors ...int) (*Floor, Bounds) {
	t.Helper()
	f := plainFloor(t)
	top := plainTop(f)
	room := Bounds{0, top, 26, f.Viewport.Size.H - top}
	f.Desks = f.Desks[1:]
	f.Pieces[0].At.X = 60
	f.Regions = append(f.Regions, Region{Name: "room", Bounds: room})
	f.Walls = []WallEdge{{Region: "room", Side: art.East, Doors: doors}}
	return f, room
}

func TestAWallEdgeIsBuiltWithItsDoor(t *testing.T) {
	f, room := walledRoom(t, 50)
	s := mustBuild(t, f)

	var runs []WallPiece
	for _, p := range s.WallPieces {
		if p.Axis == Vertical && p.Line == room.Right() {
			runs = append(runs, p)
		}
	}
	if len(runs) != 2 {
		t.Fatalf("the room's east edge holds %d vertical runs, want 2 either side of its door: %+v", len(runs), s.WallPieces)
	}
	above, below := runs[0], runs[1]
	if gap := below.North - above.South; gap != doorGap {
		t.Errorf("the doorway runs %d rows, from %d to %d; want %d", gap, above.South, below.North, doorGap)
	}
	if mid, edge := (above.South+below.North)/2, room.Y+room.H/2; abs(mid-edge) > 1 {
		t.Errorf("the doorway is centered on row %d, the edge on %d", mid, edge)
	}
	if !above.JambEnd || !below.JambStart {
		t.Errorf("the doorway's jambs: above %t, below %t", above.JambEnd, below.JambStart)
	}
	if above.Start != WallBandH(s.TopMargin) || below.End != s.BufH {
		t.Errorf("the wall runs rows %d to %d, want the wall band's foot %d to the canvas edge %d",
			above.Start, below.End, WallBandH(s.TopMargin), s.BufH)
	}

	inside := Point{10, 60}
	if !s.Walkable.Walkable(inside.X, inside.Y) || !s.Reachable.Reaches(inside) {
		t.Errorf("the room's floor at %v is not reached through its door", inside)
	}
	wantAllInReach(t, s)
}

func TestAWallWithNoDoorSealsItsRoom(t *testing.T) {
	f, _ := walledRoom(t)
	_, err := Build(f)
	if err == nil {
		t.Fatal("a room with no way in built")
	}
	// The pocket is the room's columns west of the wall's routing margin, 0 to 24,
	// from the wall band's foot (row 23) down to the baseboard (row 87): 25 x 64.
	for _, want := range []string{"1600 walkable cells", "cut off", "(0,23)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
}

// plantRing is plants walling the couch of plainFloor in, at rank optional: a
// row north and south of it, a column west and east. Each plant blocks a 6x3
// strip on its art's last rows, padded by 1, and the strips meet.
func plantRing(t *testing.T, optional int) []Placed {
	t.Helper()
	plant := catalogPiece(t, "plant")
	var ring []Placed
	add := func(x, y int) {
		ring = append(ring, Placed{Piece: plant, At: Point{x, y}, Facing: art.South, Optional: optional})
	}
	for x := 14; x <= 44; x += 6 {
		add(x, 30) // ground rows 31..33
		add(x, 41) // ground rows 42..44
	}
	for y := 33; y <= 39; y += 3 {
		add(14, y) // columns 11..16
		add(44, y) // columns 41..46
	}
	return ring
}

func TestASealingOptionalPieceDrops(t *testing.T) {
	f := plainFloor(t)
	f.Pieces = append(f.Pieces, plantRing(t, 1)...)
	f.Pieces = append(f.Pieces,
		// A printer in the ring's south row, at rank 1 too: dropped, it is no stop.
		Placed{Piece: catalogPiece(t, "printer"), At: Point{26, 41}, Facing: art.South, Optional: 1},
		Placed{Piece: catalogPiece(t, "plant"), At: Point{70, 65}, Facing: art.South, Optional: 2},
	)
	s := mustBuild(t, f)

	wantWalkable(t, s, true, "a dropped ring plant's ground", Point{12, 32}, Point{43, 43})
	wantWalkable(t, s, true, "the dropped printer's ground", Point{29, 43})
	wantWalkable(t, s, false, "the rank-2 plant's ground", Point{70, 67})
	var printers []Point
	for _, w := range s.Waypoints {
		if w.Piece.Name == "printer" {
			printers = append(printers, w.Pos)
		}
	}
	if want := []Point{f.Pieces[1].At}; !slices.Equal(printers, want) {
		t.Errorf("printer stops %v, want only the one that stays, %v", printers, want)
	}
	wantAllInReach(t, s)
}

func TestOptionalPiecesDropInRankOrder(t *testing.T) {
	f := plainFloor(t)
	// plainFloor's plant is rank 1 and seals nothing; the ring is rank 2. Both
	// ranks drop before the couch is open.
	f.Pieces = append(f.Pieces, plantRing(t, 2)...)
	s := mustBuild(t, f)
	wantWalkable(t, s, true, "the rank-1 plant's ground", Point{110, 47})
	wantWalkable(t, s, true, "a rank-2 ring plant's ground", Point{12, 32})
}

func TestASealThatNothingOptionalOpensIsAnError(t *testing.T) {
	f := plainFloor(t)
	f.Pieces = append(f.Pieces, plantRing(t, 0)...)
	_, err := Build(f)
	if err == nil {
		t.Fatal("a sealed couch built")
	}
	// Inside the ring's padded ground (columns 10..17 and 40..47, rows 30..34
	// and 41..45) and outside the couch's (columns 20..39, rows 33..39):
	// columns 18..19 on rows 35..39, 2 x 5, and columns 18..39 on row 40, 22.
	for _, want := range []string{"32 walkable cells", "cut off", "(18,35)", "optional"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
}

func TestACutOffDeskIsNamed(t *testing.T) {
	f := plainFloor(t)
	// Solid floor all round desk 3, so no walkable cell is cut off with it.
	f.Blocked = []Bounds{{70, 33, 45, 40}}
	_, err := Build(f)
	if err == nil {
		t.Fatal("a desk with no way to its seat built")
	}
	for _, want := range []string{"desk 3", "(84,47)", "cut off"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
}

func TestOptionalPiecesThatCutADeskOffDrop(t *testing.T) {
	f := plainFloor(t)
	// Desk 3 at (84,47) faces South: its seat, on row 51 and a column from 89 to
	// 93, is approached from the north, east and west. A box takes the east and
	// west, and a lid of plants at rank 1 the 14 rows north (37..50) over columns
	// 84..99, each plant's padded ground 8x5. Every cell round the seat is
	// blocked, so no walkable cell is cut off with it.
	f.Blocked = []Bounds{{70, 51, 45, 22}}
	for _, y := range []int{37, 42, 46} {
		for _, x := range []int{88, 96} {
			f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "plant"), At: Point{x, y}, Facing: art.South, Optional: 1})
		}
	}
	s := mustBuild(t, f)
	wantWalkable(t, s, true, "a dropped lid plant's ground", Point{88, 39}, Point{96, 48})
	wantAllInReach(t, s)

	for i := range f.Pieces {
		f.Pieces[i].Optional = 0
	}
	if _, err := Build(f); err == nil || !strings.Contains(err.Error(), "desk 3") {
		t.Errorf("with the lid kept: %v, want desk 3 named", err)
	}
}

func TestAWallRunsOnUnderTheInsets(t *testing.T) {
	f, room := walledRoom(t, 50)
	f.Viewport.Insets = Insets{Bottom: 2}
	floorH := f.Viewport.Size.H - 2 - room.Y
	f.Regions[0].Bounds.H = floorH
	f.Regions[1].Bounds.Y -= 2
	f.Regions[2].Bounds.H = floorH
	f.Pieces[1].At.Y -= 2
	s := mustBuild(t, f)
	var end int
	for _, p := range s.WallPieces {
		if p.Axis == Vertical && p.Line == room.Right() {
			end = max(end, p.End)
		}
	}
	if end != s.BufH {
		t.Errorf("the room's wall ends on row %d, want the canvas's edge %d under the inset", end, s.BufH)
	}
}

func TestANorthDeskWithNoApproachTurnsSouth(t *testing.T) {
	f := plainFloor(t)
	f.Desks[3].Facing = art.North
	if s := mustBuild(t, f); s.HomeDesks[3].Facing != art.North {
		t.Fatalf("a north desk with an approach turned %v", s.HomeDesks[3].Facing)
	}

	// A north-facing desk's seat is south of it, approached from the south, east
	// and west: a box across that side leaves it none.
	f.Blocked = []Bounds{{70, 59, 42, 17}}
	s := mustBuild(t, f)
	if got := s.HomeDesks[3].Facing; got != art.South {
		t.Errorf("desk 3 faces %v, want South", got)
	}
	for i, d := range s.HomeDesks[:3] {
		if d.Facing != art.South {
			t.Errorf("desk %d turned %v", i, d.Facing)
		}
	}
}

func TestBuildOnAnInvalidFloorIsItsChecksError(t *testing.T) {
	f := plainFloor(t)
	f.Desks = nil
	s, err := Build(f)
	if s != nil || err == nil {
		t.Fatalf("Build gave %v, %v", s, err)
	}
	if want := f.Check(); !errors.Is(err, errFloorNoDesks) || err.Error() != want.Error() {
		t.Errorf("Build's error %q, Check's %q", err, want)
	}
}

func TestBuildIsTheSameTwice(t *testing.T) {
	if a, b := digest(mustBuild(t, plainFloor(t))), digest(mustBuild(t, plainFloor(t))); a != b {
		t.Error("two builds of one floor differ")
	}
}

// buildNoPanic is Build's result on f, failing t where it panics.
func buildNoPanic(t *testing.T, f *Floor) (*Scene, error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Build panicked: %v", r)
		}
	}()
	return Build(f)
}

func TestBuildNeverPanics(t *testing.T) {
	for _, tc := range wrongFloors() {
		t.Run(tc.name, func(t *testing.T) {
			f := plainFloor(t)
			tc.mutate(f)
			s, err := buildNoPanic(t, f)
			if err == nil || s != nil {
				t.Errorf("Build gave %v, %v", s, err)
			}
		})
	}
	floors := floorsThatAreNoOffice()
	floors["zero floor"] = &Floor{}
	for name, f := range floors {
		t.Run(name, func(t *testing.T) {
			if s, err := buildNoPanic(t, f); err == nil || s != nil {
				t.Errorf("Build gave %v, %v", s, err)
			}
		})
	}
	for name, mutate := range map[string]func(*Floor){
		"negative insets":   func(f *Floor) { f.Viewport.Insets = Insets{Top: -3, Right: -3, Bottom: -3, Left: -3} },
		"a couch facing 9":  func(f *Floor) { f.Pieces[0].Facing = art.Facing(9) },
		"a desk facing 9":   func(f *Floor) { f.Desks[0].Facing = art.Facing(9) },
		"a negative rank":   func(f *Floor) { f.Pieces[2].Optional = -1 },
		"an inverted block": func(f *Floor) { f.Blocked = []Bounds{{50, 60, -9, -9}} },
		"a wall door at 0":  func(f *Floor) { f.Walls = []WallEdge{{Region: "lane", Side: art.North, Doors: []int{0}}} },
		"a wall door at 100": func(f *Floor) {
			f.Walls = []WallEdge{{Region: "lane", Side: art.North, Doors: []int{100}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := plainFloor(t)
			mutate(f)
			if s, err := buildNoPanic(t, f); (s == nil) == (err == nil) {
				t.Errorf("Build gave %v, %v: want one of a scene or an error", s, err)
			}
		})
	}
}

// TestBuildTellsTheWalledDoor is a door whose threshold a wall covers: no drop
// can open it.
func TestBuildTellsTheWalledDoor(t *testing.T) {
	f := plainFloor(t)
	th := Point{107, 31}
	f.Regions = append(f.Regions, Region{Name: "east", Bounds: Bounds{th.X, plainTop(f), 120 - th.X, 20}})
	f.Walls = []WallEdge{{Region: "east", Side: art.West}}
	_, err := Build(f)
	if err == nil {
		t.Fatal("a door behind a wall built")
	}
	if want := fmt.Sprintf("(%d,%d)", th.X, th.Y); !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "threshold") {
		t.Errorf("error %q does not name the threshold %s", err, want)
	}
}

// todaysIsland is today's kitchen island on some floor at 226x150: its center
// and its stands, in waypoint order.
func todaysIsland(t *testing.T) (Point, []Waypoint) {
	t.Helper()
	for floor := range goldenFloors {
		s := mustCompute(t, Full(226, 150), nil, FloorSeed(floor))
		if s.Pantry != nil && s.Pantry.KitchenIsland != nil {
			return *s.Pantry.KitchenIsland, seatsOn(s, "island_stand")
		}
	}
	t.Fatal("premise: no floor at 226x150 has a kitchen island")
	return Point{}, nil
}

// A kitchen island facing South keeps its stands in the catalog's order, as
// today's does: east and west of it first, then its two quarter points.
func TestAnIslandFacingSouthKeepsTheCatalogsOrder(t *testing.T) {
	center, today := todaysIsland(t)
	f := plainFloor(t)
	at := Point{80, 66}
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "kitchen_island"), At: at, Facing: art.South})
	built := seatsOn(mustBuild(t, f), "island_stand")
	if len(built) != len(today) || len(today) != 4 {
		t.Fatalf("%d stands built, %d today; want 4", len(built), len(today))
	}
	for i := range built {
		b, w := built[i], today[i]
		if b.Pos.X-at.X != w.Pos.X-center.X || b.Pos.Y-at.Y != w.Pos.Y-center.Y || b.Facing != w.Facing || b.Piece != w.Piece {
			t.Errorf("stand %d: %+v off %v, today's %+v off %v", i, b, at, w, center)
		}
	}
	dx := make([]int, 0, len(built))
	for _, w := range built {
		dx = append(dx, w.Pos.X-at.X)
	}
	if !slices.Equal(dx, []int{-13, 13, -5, 5}) {
		t.Errorf("stands at dx %v, want the catalog's -13, 13, -5, 5", dx)
	}
}

// A body facing South keeps its seats in the catalog's order; turned North,
// East or West, its seats come out west to east, north to south where they
// share a column.
func TestATurnedBodysSeatsComeOutWestToEast(t *testing.T) {
	island := catalogPiece(t, "kitchen_island").Seats
	couch := catalogPiece(t, "lounge_couch").Seats
	seat := func(dx, dy int, facing art.Facing) art.Seat { return art.Seat{DX: dx, DY: dy, Facing: facing} }
	for _, tc := range []struct {
		name   string
		seats  []art.Seat
		facing art.Facing
		want   []art.Seat
	}{
		{"island south", island, art.South, []art.Seat{
			seat(-13, 0, art.East), seat(13, 0, art.West), seat(-5, 0, art.South), seat(5, 0, art.South),
		}},
		{"island north", island, art.North, []art.Seat{
			seat(-13, 0, art.East), seat(-5, 0, art.North), seat(5, 0, art.North), seat(13, 0, art.West),
		}},
		{"couch north", couch, art.North, []art.Seat{seat(-6, 0, art.North), seat(0, 0, art.North), seat(6, 0, art.North)}},
		{"couch east", couch, art.East, []art.Seat{seat(0, -6, art.East), seat(0, 0, art.East), seat(0, 6, art.East)}},
		{"couch west", couch, art.West, []art.Seat{seat(0, -6, art.West), seat(0, 0, art.West), seat(0, 6, art.West)}},
	} {
		if got := turnedSeats(tc.seats, tc.facing); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
