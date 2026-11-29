package layout

import (
	"slices"

	"tuios-agent-floor/internal/scene/art"
)

// The furniture roster: every physical thing the office stands on its floor or
// hangs on its walls, placed and depth-keyed once. The painter draws from
// Fixtures.

// FixtureKind is what a fixture is. The Fixture's index fields say which one of
// its kind it is.
type FixtureKind int

const (
	// FixtureDesk is a home desk (Fixture.Desk).
	FixtureDesk FixtureKind = iota
	// FixtureFilingCabinet is the cabinet beside a home desk (Desk).
	FixtureFilingCabinet
	// FixtureDeskChair is the task chair of a desk whose occupant sits with
	// their back to us (Desk).
	FixtureDeskChair
	// FixtureStation is a waypoint that is furniture itself (Waypoint, Station).
	FixtureStation
	// FixturePlant is a free-standing plant (Item into Scene.Plants).
	FixturePlant
	// FixturePod is decor in the aisles between desk pods (Item into
	// Scene.PodDecor).
	FixturePod
	// FixtureWall is decor standing against or hung on a wall (Item into
	// Scene.WallDecor).
	FixtureWall
	// FixtureMeetingRug is the rug under a meeting room's trio (Room).
	FixtureMeetingRug
	// FixtureMeetingSofa is a meeting-room sofa (Room, Seat, FacesAway).
	FixtureMeetingSofa
	// FixtureMeetingTable is a meeting room's table (Room).
	FixtureMeetingTable
	// FixtureMeetingChair is a head-of-table meeting chair (Waypoint, Facing).
	FixtureMeetingChair
	// FixtureCoatRack is a meeting room's coat rack (Room).
	FixtureCoatRack
	// FixtureDoormat is the doormat outside a meeting room (Room).
	FixtureDoormat
	// FixtureNoticeBoard is a meeting room's notice board (Room).
	FixtureNoticeBoard
	// FixtureLoungeRug is the rug the lounge couch stands on.
	FixtureLoungeRug
	// FixtureLoungeCouch is the lounge couch.
	FixtureLoungeCouch
	// FixtureSideTable is the lounge side table.
	FixtureSideTable
	// FixtureFloorLamp is the lounge floor lamp.
	FixtureFloorLamp
	// FixtureFishTank is the lounge aquarium.
	FixtureFishTank
	// FixtureKitchenIsland is the pantry's kitchen island.
	FixtureKitchenIsland
	// FixturePantryMat is the mat inside the pantry's north doorway.
	FixturePantryMat
	// FixtureIslandMat is the bar mat under the kitchen island's serving front.
	FixtureIslandMat
	// FixtureWaterCooler is the pantry's water cooler.
	FixtureWaterCooler
	// FixtureTrashBin is the pantry's trash bin.
	FixtureTrashBin
	// FixtureDoor is the elevator door.
	FixtureDoor
	// FixtureRunner is the corridor's runner carpet.
	FixtureRunner
	// FixtureNeonSign is the neon sign the wall board shows its text on.
	FixtureNeonSign
	// FixtureClock is the wall clock.
	FixtureClock
	// FixturePiece is a catalog piece of a built office (Furniture): a piece or
	// a finish its Floor placed, or the exit sign the engine hangs over its
	// door, which paint draws by its entry like any kind it does not name.
	// Waypoint is its stop's, where it is one with no seats.
	FixturePiece
)

// Station is a waypoint whose piece is furniture in its own right.
type Station int

const (
	// StationPantryCounter is the pantry counter.
	StationPantryCounter Station = iota
	// StationVendingMachine is a corridor vending machine.
	StationVendingMachine
	// StationPrinter is a corridor printer.
	StationPrinter
	// StationSnackShelf is the pantry's snack shelf.
	StationSnackShelf
)

// stations is the station each station's catalog entry is.
var stations = map[string]Station{
	CatalogName(Pantry):         StationPantryCounter,
	pantryCounterSmallEntry:     StationPantryCounter,
	CatalogName(VendingMachine): StationVendingMachine,
	CatalogName(Printer):        StationPrinter,
	CatalogName(SnackShelf):     StationSnackShelf,
}

// Tie says which paints on top where a fixture and a figure (a character, a pet,
// a mascot) sort at the same row. The order is the paint order.
type Tie int

const (
	// FigureOver is the figure, which sits on the fixture or stands in front of
	// it.
	FigureOver Tie = iota
	// FixtureOver is the fixture: a seat we see the back of hides whoever sits
	// in it.
	FixtureOver
)

// Fixture is one placed fixture.
type Fixture struct {
	Kind FixtureKind
	// At is the point the layout placed it at, which its art is pinned to: its
	// Pivot says how. For today's coat rack it is the pole top and for today's
	// pantry counter its center; paint reads both from Visual.
	At Point
	// Pivot is how At pins the art: PivotCenter for a center-pinned piece,
	// PivotTopLeft for the rest. Visual is the box either gives; TopLeft is its
	// corner, which a centered piece clamps at column and row 0.
	Pivot Pivot
	// Visual is the box its art covers, in buffer pixels.
	Visual Bounds
	// SortRow is the row it sorts at among everything else painted; Tie orders
	// it at an equal row. Neither means anything for a Backdrop fixture.
	SortRow int
	Tie     Tie
	// Backdrop fixtures paint flat under the sorted scene, in roster order: the
	// mats, the runner, and wall fixtures nothing stands behind.
	Backdrop bool

	// Piece is the art the layout picked for it, where HasPiece. A catalog
	// piece draws its entry's sprite where the entry names one, and its painter
	// where it names that; Piece is drawn only where the entry names neither
	// (the pantry counter, whose two sizes are two pieces) and for the engine's
	// door.
	Piece    art.Piece
	HasPiece bool
	// Furniture is its catalog entry; "" for a fixture the engine owns: the
	// door, the neon sign and the clock.
	Furniture string
	// Flipped is drawn mirrored top to bottom: a seat we see the back of.
	Flipped bool
	// Contact is the one-row ground strip it casts its shadow on, where
	// HasContact: its columns, on the row under its south edge. A fixture that
	// lies flat on the floor or hangs on a wall casts none.
	Contact    Bounds
	HasContact bool

	// Desk is the floor-local desk index of a desk, its filing cabinet and its
	// chair. Waypoint is the index into Scene.Waypoints of a station, a meeting
	// chair or a built piece that is a stop. Room is the meeting room of what
	// belongs to one. Item is the index into Plants, PodDecor or WallDecor. Seat
	// is a meeting sofa's, 0 north and 1 south. All are zero where the kind has
	// none.
	Desk, Waypoint, Room, Item, Seat int
	// Station is a station's kind.
	Station Station
	// FacesAway is a meeting sofa south of its table: we see its back.
	FacesAway bool
	// Facing is the way a meeting chair's sitter faces, the way a desk's
	// occupant does, and the way a built piece faces.
	Facing art.Facing
}

// TopLeft is the top-left of the box its art covers.
func (f *Fixture) TopLeft() Point { return Point{f.Visual.X, f.Visual.Y} }

const (
	// loungeRugZLead is how far north of the couch center the lounge rug sorts:
	// under the couch, which then sits on it.
	loungeRugZLead = 2
)

// noticeBoard is the notice board's size in pack's catalog.
func noticeBoard(pack *art.Pack) Size { return visualOf(pack, noticeBoardEntry) }

// backdropFixture is a flat fixture over box, its catalog piece the one called
// entry.
func backdropFixture(kind FixtureKind, entry string, box Bounds) *Fixture {
	return &Fixture{Kind: kind, At: Point{box.X, box.Y}, Pivot: PivotTopLeft, Visual: box, Backdrop: true, Furniture: entry}
}

// uprightFixture is a fixture standing on the floor in box, sorting at its south
// row, its catalog piece the one called entry.
func uprightFixture(kind FixtureKind, entry string, at Point, box Bounds) *Fixture {
	return &Fixture{Kind: kind, At: at, Pivot: PivotTopLeft, Visual: box, SortRow: box.Bottom() - 1, Furniture: entry}
}

// centredRow is a center-pinned furniture row at pos, sorting at its south row.
func centredRow(pack *art.Pack, kind FixtureKind, pos Point, row FurnitureKind) *Fixture {
	size := Def(pack, row).Visual
	return &Fixture{
		Kind: kind, At: pos, Pivot: PivotCenter, Visual: centered(pos, size), SortRow: SortRowAt(PivotCenter, pos, size.H),
		Furniture: CatalogName(row),
	}
}

// drawing gives f the art p.
func (f *Fixture) drawing(p art.Piece) *Fixture {
	f.Piece, f.HasPiece = p, true
	return f
}

// inRoom puts f in meeting room i.
func (f *Fixture) inRoom(i int) *Fixture {
	f.Room = i
	return f
}

// deskFixtures is each home desk's filing cabinet, then the desk, on a floor
// ending at row floorEnd. The boxes are deskBoxes'.
func deskFixtures(pack *art.Pack, desks []Point, floorEnd int) []Fixture {
	var out []Fixture
	for i, at := range desks {
		row := at.Y + DeskFurnitureDef(pack).Visual.H
		if cab, ok := filingCabinetBox(pack, at, i, floorEnd); ok {
			out = append(out, Fixture{
				Kind: FixtureFilingCabinet, At: Point{cab.X, cab.Y}, Pivot: PivotTopLeft, Visual: cab, SortRow: row,
				Piece: art.FilingCabinet, HasPiece: true, Furniture: CatalogName(FilingCabinet), Desk: i,
			})
		}
		out = append(out, Fixture{
			Kind: FixtureDesk, At: at, Pivot: PivotTopLeft, Visual: boxed(at, DeskFurnitureDef(pack).Visual), SortRow: row,
			Piece: art.Desk, HasPiece: true, Furniture: CatalogName(Desk), Desk: i,
		})
	}
	return out
}

// homeDeskFixtures is deskFixtures for desks, each fixture with its desk's
// facing.
func homeDeskFixtures(pack *art.Pack, desks []HomeDesk, floorEnd int) []Fixture {
	at := make([]Point, len(desks))
	for i, d := range desks {
		at[i] = d.At
	}
	out := deskFixtures(pack, at, floorEnd)
	for i := range out {
		out[i].Facing = desks[out[i].Desk].Facing
	}
	return out
}

// deskChairFixtures is each home desk's task chair, where its facing turns it
// north. The chair sorts at its seat's own row, with FixtureOver, so it draws
// over its occupant throughout, with no flip where the walk ends and the sit
// begins.
func deskChairFixtures(pack *art.Pack, desks []HomeDesk, inner Bounds) []Fixture {
	var out []Fixture
	for i, d := range desks {
		box, ok := deskChairBox(pack, d, inner)
		if !ok {
			continue
		}
		out = append(out, Fixture{
			Kind: FixtureDeskChair, At: Point{box.X, box.Y}, Pivot: PivotTopLeft, Visual: box,
			SortRow: DeskSeatRow(pack.Room(), d.At, d.Facing), Tie: FixtureOver,
			Piece: art.DeskChair, HasPiece: true, Furniture: CatalogName(DeskChair), Desk: i, Facing: d.Facing,
		})
	}
	return out
}

// Fixtures is every fixture of this office: what Build placed where it made the
// office, today's roster otherwise. The backdrop paints in this order, and the
// rest break the y-sort's ties by it.
func (s *Scene) Fixtures() []Fixture {
	if s.built != nil {
		return slices.Clone(s.built)
	}
	return s.roster()
}

// signAndClock is the engine's own fixtures on the north wall, no catalog
// piece's: the neon sign, and the clock where a window post is clear for it.
func (s *Scene) signAndClock() []Fixture {
	out := []Fixture{*backdropFixture(FixtureNeonSign, "", s.BoardPanel())}
	if at, ok := s.clockPos(); ok {
		out = append(out, *backdropFixture(FixtureClock, "", boxed(at, s.clockSize())).drawing(art.WallClock))
	}
	return out
}

// doorFixture is the engine's elevator door, sorting at its foot.
func (s *Scene) doorFixture() Fixture {
	door := s.DoorRect()
	return Fixture{
		Kind: FixtureDoor, At: Point{door.X, door.Y}, Pivot: PivotTopLeft, Visual: door, SortRow: door.Bottom(),
		Piece: art.Door, HasPiece: true,
	}
}

// castsShadow gives f its contact strip: the row under its art's south edge,
// across its columns.
func (f *Fixture) castsShadow() {
	v := f.Visual
	f.Contact, f.HasContact = Bounds{v.X, v.Bottom(), v.W, 1}, true
}

// roster is today's office's fixtures, made from its rooms, decor and stops,
// backdrop first and then in the order that breaks the y-sort's ties.
func (s *Scene) roster() []Fixture { //nolint:gocyclo // the roster in the order of the reference's fixtures
	floorEnd := s.Inner.Bottom()
	out := s.signAndClock()
	add := func(f *Fixture) { out = append(out, *f) }

	add(backdropFixture(FixtureRunner, runnerEntry, s.Corridor))
	for i, r := range s.MeetingRooms {
		if mat, ok := s.doormat(r); ok {
			add(backdropFixture(FixtureDoormat, doormatEntry, mat).inRoom(i))
		}
	}
	if mat, ok := s.pantryEntryMat(); ok {
		add(backdropFixture(FixturePantryMat, areaRugEntry, mat))
	}
	if mat, ok := s.islandBarMat(); ok {
		add(backdropFixture(FixtureIslandMat, areaRugEntry, mat))
	}

	out = append(out, homeDeskFixtures(s.pack, s.HomeDesks, floorEnd)...)

	for i, r := range s.MeetingRooms {
		if r.Trio == nil {
			continue
		}
		// Off the corridor runner a south room's floor runs into.
		rug := r.Trio.Rug(s.Corridor.Y)
		add(&Fixture{
			Kind: FixtureMeetingRug, At: Point{rug.X, rug.Y}, Pivot: PivotTopLeft, Visual: rug, SortRow: rug.Y, Room: i,
			Furniture: areaRugEntry,
		})
	}
	for i, r := range s.MeetingRooms {
		if r.Trio == nil {
			continue
		}
		for seat, sofa := range r.Trio.Sofas {
			away := sofa.Y >= r.Trio.Table.Y
			f := &Fixture{
				Kind: FixtureMeetingSofa, At: sofa, Pivot: PivotCenter,
				Visual:  centered(sofa, Def(s.pack, MeetingSofaBody).Visual),
				SortRow: SeatedSortRow(s.Room(), sofa), Room: i, Seat: seat, FacesAway: away,
				Furniture: CatalogName(MeetingSofaBody), Flipped: away && flipsBack(s.pack, MeetingSofaBody),
			}
			piece := art.MeetingSofa
			if away {
				f.Tie, piece = FixtureOver, art.MeetingSofaNorth
			}
			add(f.drawing(piece))
		}
	}
	for i, r := range s.MeetingRooms {
		if r.Trio != nil {
			add(centredRow(s.pack, FixtureMeetingTable, r.Trio.Table, MeetingTable).inRoom(i).drawing(art.MeetingTable))
		}
	}
	if p := s.Pantry; p != nil {
		if p.KitchenIsland != nil {
			add(centredRow(s.pack, FixtureKitchenIsland, *p.KitchenIsland, KitchenIsland).drawing(art.KitchenIsland))
		}
		if b, ok := p.WaterCoolerRect(s.pack); ok {
			add(uprightFixture(FixtureWaterCooler, waterCoolerEntry, Point{b.X, b.Y}, b).drawing(art.WaterCooler))
		}
		if b, ok := p.TrashBinRect(s.pack); ok {
			add(uprightFixture(FixtureTrashBin, trashBinEntry, Point{b.X, b.Y}, b).drawing(art.PantryBin))
		}
	}
	if l := s.Lounge; l != nil {
		firstDeskRow := floorEnd
		for _, d := range s.HomeDesks {
			firstDeskRow = min(firstDeskRow, d.At.Y)
		}
		rug := l.Rug(firstDeskRow)
		add(&Fixture{
			Kind: FixtureLoungeRug, At: Point{rug.X, rug.Y}, Pivot: PivotTopLeft, Visual: rug,
			SortRow: max(l.CouchCenter.Y-loungeRugZLead, 0), Furniture: areaRugEntry,
		})
		// Def(MeetingSofaBody) sizes it: the lounge couch's numbers are the sofa's.
		couch := centredRow(s.pack, FixtureLoungeCouch, l.CouchCenter, MeetingSofaBody).drawing(art.MeetingSofa)
		couch.Furniture = loungeCouchEntry
		// Facing the windows, its back to us.
		couch.Flipped = flipsBack(s.pack, MeetingSofaBody)
		add(couch)
		add(centredRow(s.pack, FixtureSideTable, l.SideTable, LoungeSideTable).drawing(art.SideTable))
	}
	// A seat (on the lounge couch, a meeting sofa, a meeting chair rostered after
	// the lamp, or the island) and a promoted pod-decor slot, whose decor is the
	// fixture, are no station.
	for i, wp := range s.Waypoints {
		station, ok := stations[wp.Piece.Name]
		if !ok {
			continue
		}
		var f *Fixture
		switch station {
		case StationPantryCounter:
			// The room's counter, which the room sizes and places.
			if s.Pantry == nil {
				continue
			}
			counter, ok := s.Pantry.CounterRect(s.pack)
			if !ok {
				continue
			}
			f = uprightFixture(FixtureStation, wp.Piece.Name, wp.Pos, counter).drawing(PantryCounterPiece(s.pack, counter.W))
		case StationSnackShelf:
			f = centredRow(s.pack, FixtureStation, wp.Pos, SnackShelf).drawing(art.SnackShelf)
		case StationVendingMachine:
			f = centredRow(s.pack, FixtureStation, wp.Pos, VendingMachine).drawing(art.VendingMachine)
		case StationPrinter:
			f = centredRow(s.pack, FixtureStation, wp.Pos, Printer).drawing(art.Printer)
		}
		f.Waypoint, f.Station = i, station
		add(f)
	}
	for i, d := range s.PodDecor {
		f := centredRow(s.pack, FixturePod, d.Pos, d.Kind.Kind()).drawing(d.Kind.Piece())
		f.Item, f.Visual = i, podDecorBox(s.pack, d)
		add(f)
	}
	for i, p := range s.Plants {
		f := centredRow(s.pack, FixturePlant, p.Pos, p.Kind.Kind()).drawing(p.Kind.Piece())
		f.Item = i
		add(f)
	}
	if l := s.Lounge; l != nil {
		add(centredRow(s.pack, FixtureFloorLamp, l.FloorLamp, FloorLamp).drawing(art.FloorLamp))
	}
	for i, wp := range s.Waypoints {
		if wp.Piece.Name != CatalogName(MeetingChair) {
			continue
		}
		add(&Fixture{
			Kind: FixtureMeetingChair, At: wp.Pos, Pivot: PivotCenter,
			Visual: centered(wp.Pos, Def(s.pack, MeetingChair).Visual),
			// Its sitter's own row: they sit on it.
			SortRow: SeatedSortRow(s.Room(), wp.Pos),
			Piece:   art.MeetingChair, HasPiece: true, Furniture: CatalogName(MeetingChair), Waypoint: i, Facing: wp.Facing,
		})
	}
	if l := s.Lounge; l != nil && l.FishTank != nil {
		add(centredRow(s.pack, FixtureFishTank, *l.FishTank, FishTank).drawing(art.FishTank))
	}
	for i, r := range s.MeetingRooms {
		if pole, ok := r.CoatRackPos(s.pack); ok {
			f := uprightFixture(FixtureCoatRack, coatRackEntry, pole, CoatRackRectAt(s.pack, pole)).drawing(art.CoatRack)
			f.Room = i
			add(f)
		}
	}
	out = append(out, s.doorFixture())
	for i, d := range s.WallDecor {
		size := Def(s.pack, d.Kind.Kind()).Visual
		add(&Fixture{
			Kind: FixtureWall, At: d.Pos, Pivot: PivotTopLeft, Visual: boxed(d.Pos, size),
			SortRow: SortRowAt(PivotTopLeft, d.Pos, size.H),
			Piece:   d.Kind.Piece(), HasPiece: true, Furniture: d.Kind.entry(), Item: i,
		})
	}
	for i := range s.MeetingRooms {
		if b, ok := s.noticeBoardRect(i); ok {
			f := uprightFixture(FixtureNoticeBoard, noticeBoardEntry, Point{b.X, b.Y}, b).drawing(art.NoticeBoard)
			f.Room = i
			add(f)
		}
	}
	out = append(out, deskChairFixtures(s.pack, s.HomeDesks, s.Inner)...)

	for i := range out {
		f := &out[i]
		if f.Backdrop {
			continue
		}
		if f.Kind == FixtureWall {
			if !s.WallDecor[f.Item].Kind.StandsOnFloor(s.pack) {
				continue
			}
		} else if !standsOnFloor(f.Kind) {
			continue
		}
		f.castsShadow()
	}
	return out
}

// standsOnFloor reports whether a fixture of kind (a wall decor aside, which
// asks its own kind) stands on the floor and so casts a shadow where its art
// meets it, rather than lying flat or hanging on a wall.
func standsOnFloor(kind FixtureKind) bool {
	switch kind {
	case FixtureDesk, FixtureFilingCabinet, FixtureDeskChair, FixtureStation, FixturePlant,
		FixturePod, FixtureMeetingSofa, FixtureMeetingTable, FixtureMeetingChair,
		FixtureCoatRack, FixtureLoungeCouch, FixtureSideTable, FixtureFloorLamp,
		FixtureFishTank, FixtureKitchenIsland, FixtureWaterCooler, FixtureTrashBin:
		return true
	case FixtureWall, FixtureMeetingRug, FixtureDoormat, FixtureNoticeBoard, FixtureLoungeRug,
		FixturePantryMat, FixtureIslandMat, FixtureDoor, FixtureRunner, FixtureNeonSign, FixtureClock:
		return false
	case FixturePiece:
		// Not by its kind: a built piece casts its shadow as it is placed
		// (Placed.fixture), and today's roster places none.
		return false
	}
	panic("layout: unknown fixture kind")
}

// takenFromBoards is the boxes of all a notice board hangs clear of.
func (s *Scene) takenFromBoards() []Bounds {
	var taken []Bounds
	for _, d := range s.WallDecor {
		taken = append(taken, boxed(d.Pos, Def(s.pack, d.Kind.Kind()).Visual))
	}
	for _, p := range s.Plants {
		taken = append(taken, centered(p.Pos, Def(s.pack, p.Kind.Kind()).Visual))
	}
	taken = append(taken, s.DoorRect(), s.BoardPanel())
	if at, ok := s.clockPos(); ok {
		taken = append(taken, boxed(at, s.clockSize()))
	}
	return taken
}

// noticeBoardRect is where the meeting room hangs its notice board: on the
// band, its north wall, within the window pane nearest the room's middle, at the
// free spot nearest the pane's center; false for a room whose north wall is not
// the band, or with none free.
func (s *Scene) noticeBoardRect(room int) (Bounds, bool) {
	if room < 0 || room >= len(s.MeetingRooms) {
		return Bounds{}, false
	}
	b := s.MeetingRooms[room].Bounds
	if b.Y > s.TopMargin {
		return Bounds{}, false
	}
	office := s.Room()
	y := s.WallBandH() - (office.NoticeBoardSill + noticeBoard(s.pack).H)
	if y < 0 {
		return Bounds{}, false
	}
	taken := s.takenFromBoards()
	free := func(board Bounds) bool {
		spaced := board.Widened(office.NoticeBoardGap)
		return !slices.ContainsFunc(taken, spaced.Overlaps)
	}
	lo, hi := b.X+1, max(b.Right()-1, 0)
	middle := b.X + b.W/2
	var best Bounds
	bestDist, found := 0, false
	for _, bay := range s.WindowBays() {
		for _, pane := range bay.Panes() {
			// The free spot nearest the pane's center the room's wall allows.
			west := max(pane.Start, lo)
			east := min(pane.End, hi) - noticeBoard(s.pack).W
			if east < 0 {
				continue
			}
			center := (pane.Start + pane.End - noticeBoard(s.pack).W) / 2
			var spot Bounds
			spotDist, ok := 0, false
			for x := west; x <= east; x++ {
				board := boxed(Point{x, y}, noticeBoard(s.pack))
				if d := abs(x - center); free(board) && (!ok || d < spotDist) {
					spot, spotDist, ok = board, d, true
				}
			}
			if !ok {
				continue
			}
			if d := abs(spot.X + spot.W/2 - middle); !found || d < bestDist {
				best, bestDist, found = spot, d, true
			}
		}
	}
	return best, found
}

// clockSize is the room's wall clock's face.
func (s *Scene) clockSize() Size { return Size{s.Room().ClockW, s.Room().ClockH} }

// clockPos is the wall clock's top-left: centered on the window post nearest the
// wall's middle that the neon sign leaves clear; false on a wall with none.
func (s *Scene) clockPos() (Point, bool) {
	room := s.Room()
	span := s.WallSpan()
	middle := (span.Start + span.End) / 2
	panel := s.BoardPanel()
	best, bestDist, found := 0, 0, false
	for _, post := range WindowPosts(room, span) {
		center := (post.Start + post.End) / 2
		if center-room.ClockW/2 < panel.Right() {
			continue
		}
		if d := abs(center - middle); !found || d < bestDist {
			best, bestDist, found = center, d, true
		}
	}
	if !found {
		return Point{}, false
	}
	return Point{best - room.ClockW/2, s.Inner.Y + room.ClockY}, true
}

// Board is the wall board's text box: the neon sign's dark interior, not its
// outer box, or the lit text overruns the glowing frame by the border on each
// side.
func (s *Scene) Board() Bounds {
	room, panel := s.Room(), s.BoardPanel()
	return Bounds{panel.X + room.NeonPanelBorder, panel.Y + room.NeonPanelBorder, room.NeonPanelInnerW(), room.NeonPanelInnerH()}
}

// doormat is the mat outside meeting room r's door; false when the lounge's side
// table or a plant stands over it: half hidden, it reads as a stain.
func (s *Scene) doormat(r MeetingRoom) (Bounds, bool) {
	mat, ok := r.DoormatRect()
	if !ok {
		return Bounds{}, false
	}
	if l := s.Lounge; l != nil && centered(l.SideTable, Def(s.pack, LoungeSideTable).Visual).Overlaps(mat) {
		return Bounds{}, false
	}
	for _, p := range s.Plants {
		if centered(p.Pos, Def(s.pack, p.Kind.Kind()).Visual).Overlaps(mat) {
			return Bounds{}, false
		}
	}
	return mat, true
}

// pantryEntryMat is the mat inside the pantry's north doorway, one clear floor
// row south of the wall face; false without a pantry or that doorway.
func (s *Scene) pantryEntryMat() (Bounds, bool) {
	entry := Size{16, 5}
	p := s.Pantry
	if p == nil {
		return Bounds{}, false
	}
	dw := s.northDoorway(p.Bounds)
	if dw == nil {
		return Bounds{}, false
	}
	mat := centered(Point{(dw.Start.X + dw.End.X) / 2, dw.Start.Y + WallThickH + 1 + entry.H/2}, entry)
	// Inside the room's columns, or none: past them it lies under the wall.
	b := p.Bounds
	lastX := b.Right() - mat.W
	if lastX < b.X {
		return Bounds{}, false
	}
	mat.X = clamp(mat.X, b.X, lastX)
	// Shifted west off the cooler standing at the room's east edge.
	if cooler, ok := p.WaterCoolerRect(s.pack); ok && cooler.Overlaps(mat) {
		x := cooler.X - mat.W
		if x < b.X {
			return Bounds{}, false
		}
		mat.X = x
	}
	// Gives way to whatever stands or lies over it: half hidden, it reads as a
	// stain.
	if p.KitchenIsland != nil && centered(*p.KitchenIsland, Def(s.pack, KitchenIsland).Visual).Overlaps(mat) {
		return Bounds{}, false
	}
	for _, rect := range []func(*art.Pack) (Bounds, bool){p.CounterRect, p.SnackShelfRect, p.TrashBinRect} {
		if o, ok := rect(s.pack); ok && o.Overlaps(mat) {
			return Bounds{}, false
		}
	}
	if s.Corridor.Overlaps(mat) {
		return Bounds{}, false
	}
	return mat, true
}

// northDoorway is the first doorway in the wall along a room's north row; nil
// without one.
func (s *Scene) northDoorway(room Bounds) *Doorway {
	for i := range s.Doorways {
		if d := &s.Doorways[i]; d.Start.Y == room.Y && d.End.Y == room.Y {
			return d
		}
	}
	return nil
}

// islandBarMat is the thin bar mat under the kitchen island: the island covers
// most of it, leaving a sliver along the bar's south serving front.
func (s *Scene) islandBarMat() (Bounds, bool) {
	const barMatYOff = 4
	if s.Pantry == nil || s.Pantry.KitchenIsland == nil {
		return Bounds{}, false
	}
	isl := *s.Pantry.KitchenIsland
	return centered(Point{isl.X, isl.Y + barMatYOff}, Size{26, 4}), true
}

// CoffeeMachine is the coffee machine's box on the pantry counter; false without
// one.
func (s *Scene) CoffeeMachine() (Bounds, bool) {
	if s.Pantry == nil {
		return Bounds{}, false
	}
	counter, ok := s.Pantry.CounterRect(s.pack)
	if !ok {
		return Bounds{}, false
	}
	cols := coffeeMachineCols(s.pack, counter.W)
	return Bounds{counter.X + cols.Start, counter.Y, cols.End - cols.Start, counter.H}, true
}

// The coffee machine's columns [start, end) in the large counter: where the steam
// and the click target sit, and its columns within the compact pantry_small
// sprite.
var (
	pantryCoffeeColsLarge = Span{11, 18}
	pantryCoffeeColsSmall = Span{9, 12}
)

// coffeeMachineCols is the coffee machine's columns [start, end) within a
// counterW-wide counter's sprite.
func coffeeMachineCols(pack *art.Pack, counterW int) Span {
	if counterW >= PantryCounterLargeW(pack) {
		return pantryCoffeeColsLarge
	}
	return pantryCoffeeColsSmall
}
