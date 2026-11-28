# Layout files, stage 3A (Build): notes for stage 3B and stage 4

Stage 3A gives `internal/scene/layout` a second way to make a floor:

```go
func (f *Floor) Check() error           // floor.go: the first thing wrong with f, or nil
func Build(f *Floor) (*Scene, error)    // build.go: the office of f, or what stops it being one
```

`Build` runs `Check` first, never panics on its input, and gives an equal
`*Scene` for an equal `Floor`. Nothing calls it at run time yet: the engine
still lays every floor out with `Compute` (`Engine.layoutFor`). Today's office
is unchanged, held by `testdata/floors.golden`, `testdata/floors-sweep.golden`
and `internal/refimg`.

Stage 3B parses a `.layout` file and resolves it to a `Floor`. Stage 4 writes
today's office as files. This file says what a `Floor` is, every rule `Check`
and `Build` already enforce (so 3B's loader need not restate them), what
`Build` does not do that `Compute` does (stage 4's list), and what is awkward.
Function names are given rather than line numbers; all of it is on branch
`layout-files-3`.

## The `Floor` a `.layout` file resolves to

```go
type Floor struct {
	Viewport Viewport   // the pane: Size{W, H} and the Insets its chrome covers
	Desks    []HomeDesk // each {At: the desk art's top-left, Facing}; in desk-index order
	Pieces   []Placed   // catalog pieces, in the order their stops are numbered
	Regions  []Region   // named boxes: the lane, wander zones, gathering areas, walled rooms
	Walls    []WallEdge // walled edges of regions, each with at most one door
	Finishes []Finish   // flat areas painted under everything: rugs, mats, the runner
	Blocked  []Bounds   // floor nobody walks on that is no wall and no piece
	Lane     string     // the name of the region that is the lane
	MaxDesks *int       // a cap on Desks, 1 or more; nil seats every desk
}

type Placed struct {
	Piece    *art.Furniture // the catalog's own entry, art.BundledFurniture()[name]; a copy is refused
	At       Point          // where its pivot stands: center, or top-left for pivot "top_left"
	Facing   art.Facing     // a stop or body: any of the four; decor: South, or North too with flip_back
	                        // ZERO VALUE IS North: set South for decor
	Optional int            // 0 never drops; rank 1 drops first while the floor is sealed, then 2...
	OnWall   bool           // stands on the north wall's foot; At.Y is ignored
}

type Region struct {
	Name   string
	Bounds Bounds
	Gather bool // every chatting stop inside forms one chat group
	Wander int  // its share of the amble; 0 or less is no wander zone
}

type WallEdge struct {
	Region string
	Side   art.Facing // North, South, East or West
	Doors  []int      // percent along the edge, 0..100; one distinct door at most
}

type Finish struct {
	Piece  *art.Furniture // the catalog's own entry, with the area trait: area_rug, doormat, runner
	Bounds Bounds         // the box it is painted over, with a width and a height
}
```

Units are canvas pixels. `Bounds` is `{X, Y, W, H}`, `Point` `{X, Y}`. The floor
is the inner area below the top margin: `floorArea(inner, topMargin)`, where
`inner` is `Viewport.Inner()` and the top margin is `topMarginOf(H, inner.Y)`.
For `Full(120, 90)` the floor starts at row 27 and the door's threshold is
(107, 31). A loader needs both to write coordinates; neither is exported yet
(`Scene.TopMargin` and `Scene.DoorThreshold` are, after a build). 3B should
decide whether a file is written in absolute pixels for one pane size or in
something the loader scales, which `Floor` does not.

## Every rule `Check` enforces, in order

The error names its subject (desk or piece index, region or entry name, the
cell). `Check` looks subject by subject in the order below and reports the
first problem of the first subject that has one: desk by desk, piece by piece
(every rule for one piece before the next), region by region, edge by edge,
finish by finish. A nil `*Floor` is an error, from `Check` and from `Build`.

1. **Viewport.** `Viewport.Inner()` leaves an area, the north wall holds the
   elevator's slot (`doorOf`), and some floor lies below the top margin.
2. **Desks.** At least one, and a `MaxDesks` cap, where there is one, of 1 or
   more: a layout must seat someone. Each desk's 14x8 art box lies inside the
   floor. A desk faces North or South; East, West and any other value are
   refused, naming the desk and its facing (the guard proves the South seat
   and only a North desk is demoted, so a side-facing desk could be left with
   no approach).
3. **Pieces.** Each has an entry, the bundled catalog's own
   (`art.BundledFurniture()[name] == Piece`; a copy or a hand-made entry is
   refused, as paint draws a fixture by its entry's name). Not the `desk`
   trait: a desk is seated through `Desks`. Not a stop with no art of its own
   (a nonzero `dwell_ms`, no seats, no sprite, no painter: `couch_seat`,
   `meeting_sofa_seat`, `island_stand`): a seat is placed through its body.
   Its art box lies inside the inner area and the row its art stands on, its
   south row, is the top margin or below, so its art may reach up onto the
   apron as today's fish tank and floor lamp do; `OnWall` keeps it within the
   inner area's columns. It faces a way it can: a stop (nonzero `dwell_ms`) or
   a body (`seats`) any of the four; any other piece South, or North too where
   its entry has `flip_back`. A body's `seat` entry exists. Every rest an agent
   can take on it has a pose the figure shows (`sit`, `side`, `stand`,
   `stand_side`, `hold_coffee`): a stop's own, a body's seat entry's. Every
   rest, once its body is turned, lies on the floor (the inner area, the top
   margin or below); so no stop or body hangs `OnWall`.
4. **Regions.** Each has a name no other has, a box with width and height,
   inside the floor. `Lane` names a region.
5. **Walls.** Each names a region and one of the four sides. Each door is
   0..100. An edge carries one distinct door at most. A region has one wall a
   side. Two edges on one line whose runs overlap without being the same run
   are refused, naming both regions and sides: one's solid run would cover the
   other's door. Edges that resolve to one run (two regions' shared edge)
   share one distinct door: written on both, it is that door; two different
   ones are refused. Edges that merely touch end to end are two walls, a door
   each.
6. **Finishes.** Each has an entry, the catalog's own, with the `area` trait,
   and a box with a width and a height, inside the floor.
7. **Threshold.** No piece's padded ground (not `OnWall`), blocked box, or
   desk's padded ground covers the door's threshold cell. Desks cut by
   `MaxDesks` count here too.
8. **Seats.** No two exclusive rests (seats or stops) share a cell, within one
   body or across pieces.

Not checked, and safe for `Build`: a negative `Optional` (never drops), a
negative `Wander` (no zone), overlapping regions, pieces or finishes, an
inverted blocked box.

## What `Build` does after `Check`

1. Each `OnWall` piece whose art would cross the neon sign's panel
   (`BoardPanel`, `neonPanel`) drops before anything is built from it: no
   ground, no rest, no fixture, as today's wall decor does (`placeWallDecor`,
   `Floor.clearOfTheSign`). A band too short to hang a piece under the sign
   drops it.
2. Desks are `Desks[:MaxDesks]` (a cap is 1 or more). Only those are stamped
   on the mask and seated.
3. Each wall edge becomes a run along its region's side, its door cut at its
   percent (the classic resolver, `resolveWalls`), and a run reaching the
   inner area's south or west edge runs on to the canvas's.
4. The mask blocks the insets, the wall band, the baseboard, the walls, each
   kept desk's padded ground, each kept piece's padded ground (entry
   footprint, `ground`, `pad`, pinned by its pivot at `standsAt`) and each
   blocked box. A piece without a footprint blocks nothing.
5. The threshold must be walkable, or the error names it ("a wall or the
   baseboard covers it"). No drop can open it.
6. The guard: every walkable cell 4-connected to the threshold, and every
   kept desk's South seat routable. While it fails, every piece of the lowest
   remaining `Optional` rank drops at once, then the next. Still sealed is an
   error naming the cut-off cells (count and first) or the desk and its seat,
   saying when every optional piece was dropped.
7. A North desk whose seat has no approach turns South (`demoteWalledNorthDesks`).
8. Waypoints are each kept piece's rests, in piece order (`Placed.rests`): a
   body (an entry with `seats`) gives one per seat at its `seat` entry, turned
   with the body: facing South in the catalog's order (a kitchen island's
   stands -13, 13, -5, 5, as today), turned North, East or West ordered west
   to east, north to south where two share a column; a stop (no seats, nonzero
   `dwell_ms`) gives one at the middle of its art's box, whatever its pivot,
   facing as placed. A rest whose piece
   chats (`chat` is not `none`) and stands in a `Gather` region gets
   `Group` = that region's index among the gathering regions, the first that
   holds it. A `chat = "none"` stop never joins (owner's ruling).
9. `WanderZones`: each region with `Wander > 0`, in region order, with that
   weight; none gives one zone, the whole floor, weight 1.
10. `Lamps`: each kept piece with the `light` trait, in order,
   `{standsAt.X, SortRowAt(pivot, standsAt, visual.H)}`. A desk is never a
   piece, and a desk's own lamp lights it alone, so `Desks` give no lamp.
11. `Lane`: the lane region's bounds.
12. `Fixtures()` (below).
13. `Scene.checkContract`: every waypoint's `Piece` set and its pose one the
    figure shows, a positive total wander weight, `Walkable` and `Reachable`
    set, a non-empty `Lane`. `Build`
    cannot fail it today; it is the loader's net, unit-tested on broken
    Scenes (`TestABuiltScenesContractNamesWhatItLacks`).

### A built floor's fixtures

`Scene` has an unexported `built []Fixture`; `Fixtures()` returns a copy where
it is set and today's roster (`roster`) otherwise. In order:

1. The engine's own: the neon sign, the clock (where a window post is clear),
   the door (`signAndClock`, `doorFixture`, shared with the roster), and the
   exit sign over the door (`Scene.exitSign`), where today's roster hangs it
   (`ExitSignPos`) and drawn as it draws it, kind `FixturePiece`, `exit_sign`;
   none where the band has no room over the door's floor indicator or the sign
   would cross the neon panel, as `placeWallDecor` drops it.
2. Each finish: a backdrop over its box, kind `FixturePiece`.
3. Each desk's filing cabinet (even desk indexes, `deskHasCabinet`) and desk,
   then each North desk's chair: today's `homeDeskFixtures` and
   `deskChairFixtures`, each casting a shadow.
4. Each kept piece with a sprite or a painter (`Placed.fixture`), kind
   `FixturePiece`: `At` = `standsAt`, `Pivot`/`Visual` from the entry, sorted
   on its art's south row, `Flipped` and `FixtureOver` where it faces North and
   has `flip_back`, `Waypoint` = its stop's index where it is a stop with no
   seats, `Facing` = its facing, `Piece` = its entry's sprite. A body draws
   once; its seats have no art and draw nothing.

`FixturePiece` is a new kind, last in the enum so today's numbers (printed by
the goldens) hold. Paint compares only `FixtureDesk`, `FixtureDoor`,
`FixtureNeonSign` and `FixtureClock`; every other kind, `FixturePiece` too, is
drawn by its catalog entry (`paintPiece`).

Special cases carried over from today's roster, so a built piece draws as
today's does (`TestABuiltPieceIsDrawnAsTodaysRosterDrawsIt` places every
single-piece fixture of floors 0..9 at three sizes, but the lounge couch and
the exit sign, and compares what paint reads; the exit sign is
`TestABuiltFloorHangsTheExitSignAsTodaysDoes`'s, and a meeting chair facing
East or West built through `Build` is `TestABuiltMeetingChairFacesAsTodaysDoes`'s):

- A piece agents sit on sorts at its sitters' row (`SeatedSortRow(At)`): a
  stop whose pose is `sit` or `side` (the meeting chair), a body whose seat
  entry's is (`meeting_sofa`, `lounge_couch`). The tie then decides: a seat we
  see the front of shows its sitter, a flipped one hides them.
- The shadow follows today's rule, not "a piece with a footprint": anything
  but an area piece, and a piece on the wall only where it has a footprint.
  So `meeting_chair`, `water_cooler`, `trash_bin` and `coat_rack`, which have
  no footprint, cast one as today.
- Paint now reads two anchors from the fixture's box rather than `At`, since a
  built piece is pinned by its entry's pivot: the coat rack's pole (today's
  `At` is the pole top) and the counter's steam (today's `At` is the counter's
  center). Today's pixels are the same (parity and refimg tests).

## What `Build` does not do that `Compute` does

These are stage 4's placement features, or rules its office files must spell
out by hand.

- **Size gates.** `Compute` refuses a pane narrower than `minLayoutW` or that
  seats no desk (`officeArea`). `Build` refuses only what `Check` does.
- **Desks.** The pod grid (`computePodDesks`): columns and rows by stride,
  capacity, which rows face North. `MaxDesks` cuts a file's list in order.
- **Pod decor.** Seeded per floor (`computePodDecor`) from `PodDecors`, clear of
  desk art; a piece with a dwell becomes a stop.
- **Meeting rooms.** Their size and split, the trio (two sofas, table, two
  chairs) and its placement, the door policy (#557, Dense's solid
  inter-meeting wall), `Group` = room index, the doormat (dropped under a side
  table or plant), the rug sorted at its top row, the coat rack beside the
  corridor door, the notice board on the band at the pane nearest the room's
  middle, the meeting screen in room 0.
- **Pantry.** The room, the counter sized by the room (large or compact entry,
  centered by `pantryCounterCenter`), the kitchen island and its four stands,
  the snack shelf, the water cooler and bin slid off the counter, the entry mat
  in the north doorway (shifted off the cooler, dropped where covered), the
  island's bar mat.
- **Lounge.** The couch against the band, side table, floor lamp, the fish
  tank's east-clearance gate against the elevator, the rug clamped above the
  first desk row (`Lounge.Rug`), the whole lounge kept west of the threshold
  (#566).
- **Corridor.** The corridor and its runner (laid over `Corridor`, which is
  `Lane` today), the vending machine and printer spots, slid off sitters and
  each other.
- **Plants.** Candidates and seeded settling (`settlePlants`) clear of desk art,
  stops (not the counters, `plantClearedStops`), singletons and `plant_repel`
  pieces. `Build` ignores `plant_repel`.
- **The #566 ladder.** `Compute` drops aisle plants, then floor-standing wall
  decor, then every plant, and panics if still sealed. `Build` drops by
  `Optional` rank and returns an error.
- **Wall decor.** The bookshelf's column and east limit, the whiteboard in an
  aisle snapped to the inter-pod rows away from its twins, the meeting screen.
  `Build` drops an `OnWall` piece over the neon panel as today, and hangs the
  exit sign itself (it is the engine's on every layout). `OnWall` stands a
  piece only on the wall's foot, so the notice boards, which hang higher on
  the band, cannot be placed as today.
- **Wander zones.** Today's five with fixed shares (strip 30, pantry 25,
  corridor 20, cubicle band 15, meeting room 10, the strip standing in for a
  missing room). A file gives each region its share.
- **Lamps.** Today only the lounge's floor lamp, where there is a lounge.
- **The classic `Scene` fields.** `CubicleBand`, `CubicleAisle`, `Corridor`,
  `Pantry`, `Lounge`, `MeetingRooms`, `PodDecor`, `Plants`, `WallDecor`,
  `RoomWalls` and `Doorways` are empty on a built Scene. No production reader
  outside `layout` reads them (the ban test). `CoffeeMachine()` is false on it.

## Rulings from the stage 3A review

- **A placed piece can't be one nobody can be shown resting at.** `Check`
  refuses a piece with the `desk` trait (desks go in `Floor.Desks`), and any
  piece whose rest has a pose the figure cannot show: a stop with no seats, a
  nonzero dwell and a pose not among `sit`, `side`, `stand`, `stand_side`,
  `hold_coffee`, or a body whose seat entry has such a pose. `checkContract`
  holds the finished Scene to the same: every waypoint's `Piece.Pose` is one
  of the five. (Placed as a piece, `desk` had a dwell and no pose, and
  `figure`'s `seat.pose()` panicked when an agent rested there.)
- **A stop's waypoint is the middle of its art's box, whatever its pivot**
  (`Placed.rests`), the point today's `Compute` gives the counter's waypoint.
  The approach geometry (`approachPoint`, `standPoint`) scans out from a
  waypoint past its art's half-size, so a waypoint at a corner-pinned
  counter's corner had a visitor stand on the counter's art. The fixture's
  `At` and the mask still pin the piece by its entry's pivot. Seats are still
  offsets from the body's pivot; every body in the catalog is center-pinned.

## Rulings from the final review of stage 3A

Each is a rule `Check` or `Build` now enforces, with a row in
`TestWhatIsWrongWithAFloorNamesIt` or a test of its own.

- **A piece stands on the floor by its south row.** Its art lies inside the
  inner area, and the row its art stands on is the top margin or below; the
  art may reach up onto the apron. The old rule (the whole art below the top
  margin) refused today's fish tank and floor lamp on nearly every floor.
  `TestTodaysPiecesStandWhereCheckLetsThem` places every piece of today's
  floors 0..9 at the seven golden sizes where today's roster draws it (desks,
  wall decor and backdrops aside) and finds each passes.
- **A stop or a body faces any of the four ways; decor faces South**, or
  North too where its entry has `flip_back`. Today's snack shelf faces West
  and its meeting chairs East and West; a built `meeting_chair` facing East or
  West comes out as today's (its waypoint's facing, its fixture's `Facing`,
  which the painter reads for the backrest;
  `TestABuiltMeetingChairFacesAsTodaysDoes`). A facing none of the four is
  named as "facing 7".
- **A placed piece or finish is the bundled catalog's own entry.** A copy or a
  hand-made `*art.Furniture` is refused, naming it; one built, and
  `paint.Frame` panicked on its name. The rules only a hand-made entry could
  reach (a rest the figure cannot show, two seats of one body on one cell) are
  tested through their helpers, `checkRests` and `checkSeats`.
- **A desk faces North or South.** East, West and any other value are refused.
- **The engine hangs the exit sign on a built floor**, where today's roster
  does, and an `OnWall` piece whose art would cross the neon sign's panel
  drops before anything is built from it.
- **A body facing South keeps its seats in the catalog's order** (this amends
  the stage 3A review's "west to east"): a South `kitchen_island` gives
  -13, 13, -5, 5 as today; a body turned North, East or West gives its turned
  seats west to east, north to south where they share a column, so today's
  North `lounge_couch` and both meeting sofas give -6, 0, 6. Today's office is
  unchanged (`Compute` turns only the lounge couch, North).
- **Smaller rules.** `Build(nil)` and a nil floor's `Check` return an error. A
  `MaxDesks` cap of 0 or fewer is refused. A rest off the floor once its body
  is turned is refused, naming the piece. A finish with no width or height is
  refused. Two wall runs on one line that overlap without being one run are
  refused. A seat entry placed directly as a piece is refused. `Check`'s doc
  says the order it looks in.
- **A fuzz test joins the repo.** `layouttest.RandomFloor(seed)` draws a floor
  from the `rng` package's stream: a lane, rooms, walls with doors, desks,
  catalog pieces standing on the floor, finishes, blocked boxes, now and then
  a cap, and one floor in four with one fault `Check` refuses.
  `TestAFloorOfRandomPiecesNeverBreaksItsReaders` (layout) checks and builds
  400 of them under `recover` and holds each office built to its readers;
  `TestAnEngineOnFloorsOfRandomPiecesNeverBreaks` (internal/scene) drives an
  engine over each office among the first 64 seeds for four simulated
  minutes, painting every fifth frame.

## Gaps stage 4 must close

The spec allows no accepted difference for floor 0 at the three reference
sizes, 100x40, 168x59 and 226x75 cells (100x80, 168x118 and 226x150 px), and
floor 0 has a lounge couch and sorted rugs at all three. So these are not
accepted differences: stage 4 needs a way for a floor to say today's values,
a sort key on `Placed` or `Finish`, or a catalog key on `lounge_couch`.

- **The lounge couch sorts one row higher.** Today: its south row (center row
  + 3), figures on top at a tie. Built: its sitters' row (center row + 2),
  itself on top at a tie. Against figures and pets the order is the same in
  both; another fixture or a room-wall drawable sorting on the couch's rows
  cy+2 or cy+3 orders differently, which is a visible difference wherever one
  overlaps the couch.
- **Rugs are backdrops.** Today's lounge rug sorts just north of its couch's
  center and a meeting rug at its top row, among the sorted fixtures. A finish
  is a backdrop, under everything: the couch still sits on its rug. The
  drawing differs where a sorted fixture or figure north of the rug's sort row
  overlaps it, which today draws under the rug and a built floor over it, as
  where today's lounge rug is clamped north by the first desk row
  (`Lounge.Rug`).
- **One order is two orders.** `Floor.Pieces` order is both the waypoint index
  order and the fixture tie order, and today's office has them differently.
  On floor 0 at 226x150 today's waypoints run couch seats, counter, pod stops
  (standing desk, phone booth), vending machine, printer, sofa seats, chairs,
  island stands, shelf; today's roster runs, after the desks, the meeting rug,
  sofa, table, island, cooler, bin, lounge rug, couch, side table, counter,
  vending machine, printer, shelf, pod decor, plants, lamp, chairs, fish tank,
  coat rack. `Build` also puts the door third and the exit sign fourth (today:
  the door after the coat rack, the exit sign among the wall decor after it,
  in `roster`), and each desk's chair straight after the desks (today: last,
  `deskChairFixtures` at the roster's end). Every built piece is
  `FixturePiece` with `Station`, `Room`, `Item`, `Seat` and `FacesAway` zero.
  So the fixture section of `digest` can never equal `Compute`'s as written.
  Stage 4 needs either a draw-order key on `Placed`, or a comparison that
  projects fixtures to (entry, box, sort row, tie, flipped) and proves no two
  that overlap sort on one row.

## What was not measured

- Sizes off the sweep's grid: the sweep golden steps widths by 7 from
  `MinSize().W` to 320 and heights by 11 from `MinSize().H` to 220, plus
  75x80 and 96x45; nothing between.
- Inset viewports other than the one golden size with insets (226x150, insets
  2, 3, 2, 3).
- Floors above 9.
- A non-nil desk cap on today's office (`Compute`'s `maxDesks`): the goldens
  pass nil.

## Awkward

- **The zero value of `art.Facing` is North.** Decor (no dwell, no seats)
  must set `Facing: art.South`, or `Check` refuses it. A loader should default
  a piece's facing to South.
- **A body's seats are written for a body facing South** and turn with it
  (`turnSeat`): North half a turn, East and West a quarter. Facing South they
  keep the catalog's order; turned, they are ordered west to east, then north
  to south (`turnedSeats`). `lounge_couch`'s and `meeting_sofa`'s catalog
  seats run west to east and face south, so they come out in one order either
  way; facing North, their sitters face North and draw from behind, as
  today's.
- **One wall cuts one door.** An edge with two doors, or two edges of one run
  with a door each, is refused. Two rooms stacked on one side are two runs
  that touch, a door each.
- **Waypoint order is load-bearing** (walk picks by index, `Fixture.Waypoint`
  and visits are indexes). A `kitchen_island` facing South gives its stands
  in the catalog's order, dx -13, 13, -5, 5, as `placeKitchenIsland` does; a
  turned one gives them west to east.
- **`Build` never tests a waypoint's approach.** A stop whose every side is
  blocked is still a waypoint; walk ambles instead when `Approach` returns the
  stop's own cell.
- **The pantry counter is two entries**, `pantry_counter` (32x10) and
  `pantry_counter_small` (20x8). Today the room picks one by its width; a file
  names one.
- **The facing rule.** A stop (nonzero `dwell_ms`) or a body (`seats`) faces
  any of the four ways: a meeting chair facing East or West draws its
  backrest by `Facing == East`, as today's. Any other piece faces South, or
  North too where its entry has `flip_back`; a desk faces North or South.
- **A seat entry placed directly as a piece** (`couch_seat`,
  `meeting_sofa_seat`, `island_stand`) would be an invisible stop: a dwell and
  a pose, but no sprite or painter. `Check` refuses it: a seat is placed
  through its body.
- **A lamp lights from its pivot's column** (`At.X`): for a `top_left` light
  piece that would be its left edge. Only `floor_lamp` (center) is one.
- **A flipped piece draws centered on `At`** (`blitCentredFlipped`): a
  `flip_back` entry must be center-pinned, as both are. A `flip_back` body
  facing East or West draws its front; the catalog has no side view.
- **`OnWall`** ignores `At.Y`; the art's last row is the wall's last
  (`topMargin - 1`). `Check` checks only its columns: on a band shorter than
  the piece the art runs off the canvas top, where `Compute` clamps today's
  bookshelf at row 0. A piece that would cross the neon panel drops in
  `Build`. A stop or body on the wall is refused, its rests above the floor.
- **The threshold's routing cell can be too cramped to stand in.** A blocked
  box or piece beside the door can leave the coarse cell holding the
  threshold unwalkable at the router's granularity, so `Reachable.Reaches`
  reads false there though the threshold is walkable and no pixel is cut off.
  The router and `ReachFromMask` start from the nearest walkable cell (within
  3 cells). The fuzz engine test drives two such offices (seeds 32 and 63,
  each with a leaver walking out to the door, seed 32 with an arrival too)
  without a fault. The fuzz test asks only that the threshold be walkable.
- **The guard is the pixel flood's and the desks'.** A coarse routing cell
  can be walkable and unreached while every walkable pixel is 4-connected to
  the door (a channel too narrow for the router): of the fuzz test's 285
  built offices, five have such cells, 28 in all (seeds 101, 127, 191, 208,
  282). `Compute`'s guard is the same (`connectedReach`). Neither `Build` nor
  the fuzz test refuses it; `wantAllInReach` holds the hand-made test floors
  to it.
- **An area entry placed as a piece** (not a finish) has a 0x0 visual and draws
  nothing. `Check` does not refuse it.
- **`MaxDesks`** cuts desks that `Check` still holds to the floor and off the
  threshold, but that `Build` neither stamps nor seats.
- **The runner is a finish like any other.** Today it is laid over `Corridor`;
  a file lays it over whatever box it names, lane or not.
- **A group venue is keyed by piece name** (stage 2): two gathering areas of
  `couch_seat`s share one chat. `Group` is the general key; `VenueWaypoint`
  does not read it yet.
- **The engine's layout cache** is keyed by viewport and floor (`layoutKey`).
  Stage 3 should add the layout's name, so switching layouts gives a new scene
  (and fresh walks) and keeping one keeps them. `TestABuiltFloorPaintsAndWalks`
  (internal/scene/build_test.go) puts a built scene in `Engine.layouts` itself;
  no hook was added.
- **Coordinates are per pane size.** A `Floor` is for one `Viewport`. Whether a
  file scales to the pane, or names sizes, is 3B's call.

## Left as it is, by the final review

- **The golden record doesn't hold the reference sizes exactly.** The reference images are 100x40, 168x59 and 226x75 cells with the footer's row included, which are panes of 100x78, 168x116 and 226x148 pixels. `goldenViewports` has 168x116, but 100x80 and 226x150 where it should have 100x78 and 226x148, and the sweep's grid holds none of the three. Stage 3B's first task adds the two missing sizes, since stage 4 allows no difference there.
- **Only the neon sign makes a wall piece drop.** A built bookshelf can still hang over the built exit sign or above the door, which today's `placeWallDecor` prevents by keeping the shelf west of the door. Stage 3B decides the rule for a file's wall pieces.
- **The router snaps a walk's end to the nearest walkable square within 12 squares** (`MaxSnapRadius`, route/router.go); it is `ReachFromMask` that looks within 3. The note above that gives 3 for both is half right. The conclusion stands: both use the same ring search, so they pick the same square.
- The door's square on the routing grid can be too cramped to stand in, and a floor can hold routing squares that are walkable but never reached. Today's office has the second on one of the 70 golden floors. The walk code copes with both: it never sends an agent to a square the reach set doesn't hold.
- The three rules about a rest the figure can't show are tested through their helpers, since a `Floor` can no longer hold a hand-made entry.
- `PantryCounterLargeW` is an exported variable read from the catalog, where it was a constant. Nothing outside `layout` reads it.
- A test that builds a `layout.Waypoint` by hand must give it a `Piece`; nothing guards a nil one in chitchat, figure or walk. `checkContract` guards it for every built floor.
