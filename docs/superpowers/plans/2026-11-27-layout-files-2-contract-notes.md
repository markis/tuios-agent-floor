# Layout files, stage 2 (floor contract): notes for stage 3

Stage 2 ends with `TestNothingOutsideLayoutReadsTodaysOffice`
(internal/scene/contract_test.go). It parses every non-test `.go` file under
`internal/` and `cmd/` except `internal/scene/layout`. It fails, naming file and
line, on any of these:

- a selector named `CubicleBand`, `CubicleAisle`, `Corridor`, `Pantry`,
  `Lounge`, `MeetingRooms`, `PodDecor`, `Plants`, `WallDecor`, `RoomWalls`,
  `Doorways`, `MeetingRoomBounds`, `FloorLampBase`, `CoffeeMachine`,
  `PantryCounterSize`, `StandPoint`, `ApproachPoint` or `SeatedFootCell`, unless
  it is selected from another imported package (`art.Pantry`, a sprite);
- `layout.Def`;
- any `FurnitureKind` constant selected from `layout`. The list is read from the
  enum's source, so a new kind is banned too;
- `layout.WaypointKind`, `WaypointKinds` or any `layout.<X>Waypoint`.
  `layout.Waypoint` itself is allowed.

The allow-list for hits the syntax can't clear is empty.

All line numbers below are for branch `layout-files-2` at the commit that last
edits this file. A reader is non-test code outside `layout`. Test-only readers
are listed separately.

## The contract a file layout must fill

A file layout must produce a `*layout.Scene` in which every field and method
below holds what the readers expect. Nothing outside `layout` reads anything
else of a `Scene` in production.

### `Scene` fields

| Field | Readers | What `Compute` fills it from |
|---|---|---|
| `BufW`, `BufH` | engine.go:159 (both); paint/frame.go:62 (`BufH`) | the viewport's size, `v.Size` (compute.go:356) |
| `Inner` | figure/away.go:68; figure/place.go:139, :146, :149; figure/seat.go:136; figure/walker.go:92; text/indicator.go:24; walk/leg.go:117, :126; walk/pose.go:137; walk/snapback.go:51; walk/target.go:144 | `officeArea(v)`, the viewport less its insets (compute.go:352, :332) |
| `HomeDesks` | figure/away.go:50; figure/desk.go:72; figure/place.go:121, :138; figure/seat.go:135; floor/capacity.go:31; light/lights.go:102, :113, :167, :170; walk/pose.go:22, :25 | `computePodDesks(maxDesks, plan.podGrid)` (compute.go:359). A north-facing desk whose seat has no approach turns south (compute.go:501-505) |
| `Waypoints` | engine.go:283, :298, :301, :306; figure/away.go:37, :48; figure/seat.go:129, :130; walk/target.go:184, :196; walk/wander.go:107 | `computeWaypoints` (compute.go:410, :674), then the island stands and the snack shelf (compute.go:419-420; rooms.go:386, :398). `equipWaypoints` gives each its `Piece` (compute.go:423; contract.go:7) |
| `Door` | text/indicator.go:24 | the elevator's top-left in the window wall's last slot (compute.go:390) |
| `DoorThreshold` | walk/pose.go:69, :161, :173, :191 | door column + `ElevatorW/2`, `topMargin + 4` (compute.go:398) |
| `WallPieces` | paint/drawable.go:72 | `wallPieces(roomWalls, doorways, topMargin)` (compute.go:429) |
| `WanderZones` | walk/target.go:107 | `wanderZones(s)` (compute.go:535; contract.go:29): strip 30, pantry 25, corridor 20, cubicle band 15, meeting room 0 at 10, with the strip standing in for a missing room |
| `Lamps` | light/lights.go:106 | `lamps(s)` (compute.go:536; contract.go:49): the lounge floor lamp's base row, none without a lounge |
| `Lane` | walk/floor.go:94; walk/target.go:132 | the corridor (compute.go:507, :528) |
| `Walkable` | walk/pose.go:160, :202, :227; walk/snapback.go:55; walk/target.go:122; walk/wander.go:53, :112 | `buildWalkableMask` over today's obstacles (compute.go:430-449, :469). The #566 ladder rebuilds it: aisle plants, then floor-standing wall decor, then every plant (compute.go:478-490) |
| `Reachable` | walk/target.go:122 | `ReachFromMask(walkable, doorThreshold)` once the mask is connected and every desk seat routable (compute.go:454-467, :473) |
| `TopMargin` | no reader outside `layout`; `WallBandH()` reads it | `plan.topMargin` (compute.go:526) |

### `Scene` methods

| Method | Readers | What it is derived from |
|---|---|---|
| `WallBandH()` | light/lights.go:124; outside/outside.go:27; paint/background.go:35 | `TopMargin` (scene.go:177) |
| `WallSpan()` | outside/outside.go:27; paint/background.go:35 | `Inner` (scene.go:180) |
| `WindowBays()` | light/lights.go:125; outside/outside.go:27; paint/background.go:35 | `WallSpan()` and `DoorRect()`, that is `Door` (scene.go:184) |
| `BoardPanel()` | light/lights.go:116; outside/outside.go:28 | `Inner` (chrome.go:45) |
| `Board()` | text/indicator.go:39 | `BoardPanel()` (fixtures.go:571) |
| `TextArea()` | engine.go:170 | `Inner`, `BufW`, `BufH` (chrome.go:50) |
| `Fixtures()` | paint/frame.go:67 | today's classic fields. See "Awkward" below (fixtures.go:247) |
| `Stand(w, origin)` | figure/away.go:50 | `w.kind`, `w.Pos`, `w.Facing`, the pantry counter's size, `Walkable`, `Reachable` (contract.go:58) |
| `Approach(w, origin)` | walk/target.go:197 | the same (contract.go:64) |
| `SeatFoot(w)` | figure/seat.go:131; walk/target.go:202 | `w.kind`, `w.Pos`, `Inner` (contract.go:70) |
| `DeskApproach(desk)` | walk/leg.go:116 | the desk's seat, the pantry counter's size, `Walkable`, `Reachable` (contract.go:76) |

Test-only readers outside `layout`: `FloorIndicator()` (text/indicator_test.go:76,
engine_test.go:201), `WindowPanes()` (engine_test.go:183,
paint/frame_test.go:254) and `CoffeeMachine()` (paint/fixtures_test.go:428).

### `Waypoint` fields

| Field | Readers | What `Compute` fills it from |
|---|---|---|
| `Pos` | figure/seat.go:22; walk/target.go:198 | `computeWaypoints`'s `stop` and `seat` (compute.go:682, :687, :692, :698, :701, :720, :725-726); rooms.go:386, :398 |
| `Facing` | figure/seat.go:22 | the same calls. A lounge seat's facing comes from `lounge_couch`'s `seats` (compute.go:682) and an island stand's from `kitchen_island`'s, through `seatsOf(KitchenIsland)` (rooms.go:363, :386). A meeting sofa seat's is computed, not read from the catalog (see "Awkward") |
| `Piece` | chitchat/chitchat.go:128, :137, :141; figure/away.go:53; figure/seat.go:22; walk/target.go:201 | `equipWaypoints`: `cat[CatalogName(w.kind.Kind())]` (contract.go:7) |
| `Group`, `HasGroup` | engine.go:308, :309 | meeting-room slots only, with the room's index into `MeetingRooms` (compute.go:711-726) |

`Waypoint.kind` is unexported. `Stand`, `Approach` and `SeatFoot` read it, and
so do `Fixtures()` and the mask builder. No reader outside `layout` sees it.

### `HomeDesk`, `Fixture`, `WallPiece`, `Mask`

- `HomeDesk.At`: figure/away.go:50; figure/desk.go:81, :148, :149, :191, :192;
  figure/place.go:146, :151; figure/seat.go:27; light/lights.go:114, :170;
  walk/leg.go:117, :126; walk/pose.go:137; walk/snapback.go:51;
  walk/target.go:144, :197.
- `HomeDesk.Facing`: figure/desk.go:91, :147, :148, :149, :190, :191, :192;
  figure/place.go:146, :151; figure/seat.go:27; light/lights.go:114;
  walk/leg.go:117, :126; walk/pose.go:137; walk/snapback.go:51;
  walk/target.go:144.
- The desk's seat is always `layout.DeskWalkAnchorFacing(At, Facing, Inner)`.
  It is the walk home's end and where the desk's sitter draws (figure/place.go:146,
  figure/seat.go:27, walk/leg.go:117, :126, walk/pose.go:137,
  walk/snapback.go:51, walk/target.go:144). Its x carries a seeded nudge from the
  desk's point (`seatCenterX`, decor.go:383-389), so it is code, not catalog. The desk's dwell
  is `layout.DeskFurnitureDef().Dwell` (walk/target.go:58), which is the catalog's
  `desk` entry.
- `Fixture` (paint only): `Kind` paint/fixtures.go:45, frame.go:70, :79 (only
  `FixtureDesk`, `FixtureDoor`, `FixtureNeonSign`, `FixtureClock` are compared;
  every other kind is painted by its catalog entry); `Furniture` (the catalog
  name) fixtures.go:56, :58; `At` fixtures.go:156, piece.go:19, :22, :25, :36, :70,
  :72; `Visual` fixtures.go:52, piece.go:15-17, :19, :22, :25, :30, :33, :35, :37;
  `TopLeft()` fixtures.go:50, :54, :85, piece.go:74; `Piece` fixtures.go:50, :153,
  piece.go:53; `Pivot` piece.go:71; `Flipped` piece.go:69; `Facing`
  fixtures.go:80, :85, piece.go:30; `Desk` fixtures.go:88, :89, :103; `Waypoint`
  (an index into `Waypoints`) piece.go:61; `SortRow` fixtures.go:31; `Tie`
  fixtures.go:28; `Backdrop` fixtures.go:17; `Contact`, `HasContact`
  frame.go:87, :88. All in internal/scene/paint.
- `WallPiece` (paint/drawable.go): `Visual()` :88, :137; `SortBands()` :74 (and
  `SortBand.Depth` :76, `.Rows` :77); `Jambs()` :94; `Axis` :142; `ClearRun()`
  :148.
- `Mask`: `Walkable(x, y)` route/smooth.go:141, :168, :180, walk/target.go:122;
  `Width()` route/smooth.go:83, :87; `Height()` route/smooth.go:83, :88;
  `Coarse()` (and `CoarseGraph.Neighbors`) route/astar.go:160.
  `ReachSet.Reaches` walk/target.go:122.

Other `layout` names production code outside `layout` uses are geometry and
sprite constants, not floor facts: `SeatedSortRow` (figure/seat.go:111),
`WalkingYOff`, `SeatRenderYOff`, `CharacterSpriteW`, `AnchoredTopLeft`,
`PivotCenter`, `DwellWindow`, `DeskW`, the window and neon constants, and
`Compute`, `FloorSeed`, `Full` and `MinSize`, the entry points.

## What a file layout's loader must guarantee

- At least one wander zone with a positive weight. `walk.pickAimlessDest`
  (walk/target.go:106-119) indexes `zones[len(zones)-1]` and takes
  `roll % total`, so it panics on no zones or a total of 0. The spec says a file
  with none gets one zone, the whole floor. Zones roll in order and the last
  takes what the others leave.
- `Walkable` and `Reachable` are not nil. `Reaches` dereferences its receiver
  (reach.go:58), and walk/target.go:122 calls it on every amble.
- Every waypoint's `Piece` is set. chitchat, figure and walk dereference it
  without a nil check (chitchat/chitchat.go:128, figure/seat.go:34,
  walk/target.go:52).
- `Group` is an index the floor's chat venues key on (engine.go:308 →
  chitchat/chitchat.go:159). Today it is the meeting room's index. For a file
  layout it is the gathering area's id.
- Stage 3 should give the loader one `Scene` validator for the invariants
  consumers rely on: a non-nil `Piece` on every waypoint, at least one wander
  zone and a positive total weight, non-nil `Walkable` and `Reachable`, and
  exactly one lane. One test per invariant, rather than a guard in each
  consumer.

## Awkward

- **`Stand`, `Approach`, `SeatFoot` and the mask dispatch on the unexported
  waypoint kind, not on `Piece`.** `obstacleFootprint`
  (approach.go:26), `standPoint` (approach.go:38), `approachPoint`
  (approach.go:106) and `seatedFootCell`
  (decor.go:410) take `w.kind` or its `FurnitureKind` and look the geometry up
  through `Def`. The mask stamps each waypoint by kind (mask.go:155-160). The
  kinds count from 1 (decor.go:21), so a waypoint built outside `Compute` has
  the zero kind, which is no kind: `Stand`, `Approach`, `SeatFoot` and the mask
  panic on it ("layout: unknown waypoint kind", decor.go:74) rather than give it
  a couch's geometry. `TestAWaypointWithNoKindPanicsRatherThanAnswer`
  (layout/contract_test.go) pins that. So stage 3's first task, before any file
  parsing, is to make this geometry read `w.Piece` (`defOf(w.Piece)`,
  catalog.go:49, gives its `Approach`, `Footprint`, `Pad` and `Occupies`) and
  delete `kind`, with `TestTheWaypointMethodsAreTheKindOnes`
  (layout/contract_test.go) as its oracle. The pantry counter is the snag:
  `pantry_counter` has `visual = [0, 0]` because it is sized at run time, so its
  footprint comes from `PantryRoom.CounterSize` through `pantryCounterSize()`
  (scene.go:202), which reads `s.Pantry`.
- **Meeting sofa seats are not catalog-driven.** `computeWaypoints` takes their
  offsets from `seatDX` and their facing from the sofa's side of the table:
  south above it, north below it (compute.go:714-722). The catalog's
  `meeting_sofa` seats all face south (assets/pack.toml:1029, :1037-1041). That
  is wrong for the sofa below the table: its sitters face north and draw as
  `BackCouch` (figure/seat.go:89), and its body draws from behind,
  `art.MeetingSofaNorth`, mirrored by its `flip_back` trait
  (fixtures.go:296-305). A loader that reads `Seats` literally turns that sofa's
  sitters south and changes their pose, so stage 3 needs a rule for seat facing
  under a flipped body.
- **Seat height is written twice.** The figure decides it from the piece's
  `Pose`: `sit` or `side` sits at seat height (`seatedFurniture`,
  figure/seat.go:43-49). The walk's end cell comes from the kind switch in
  `seatedFootCell` (decor.go:410, the switch at :414-421). They agree today,
  pinned by `TestASeatedFootCellSettlesOnTheRenderTopLeft`
  (figure/seat_test.go:339). Stage 3 should derive `SeatFoot` from `Occupies`
  plus `Pose`: no foot cell where the piece does not occupy, the seat-height
  cell for `sit` and `side`, the waypoint's own cell for `stand_side` (the
  island stand). Those are every occupying waypoint piece in the catalog; the
  desk occupies too but is no waypoint, and its seat stays
  `DeskWalkAnchorFacing`.
- **`Fixtures()` is built from today's classic fields.** These are `Corridor`
  (the runner), `MeetingRooms` (doormats, rugs, trio sofas and tables, coat
  racks, notice boards), `Pantry` (mats, island, water cooler, bin, the counter
  sized by `CounterRect`), `Lounge` (rug, couch, side table, floor lamp, fish
  tank), `PodDecor`, `Plants`, `WallDecor`, `Waypoints` by kind (the stations
  and the meeting chairs), `HomeDesks`, `Door` and `Inner` (fixtures.go:247-457).
  Paint reads only `Fixtures()`. A file layout must either fill the classic
  fields or give `Scene` a general list of placed pieces for `Fixtures()` to
  read. The runner is laid over `s.Corridor`, not `s.Lane` (fixtures.go:257).
  The two are the same box today (compute.go:527-528), so a layout whose lane
  is not its corridor must decide which one the runner follows.
- **The mask's obstacles are the classic fields too** (`maskObstacles`,
  compute.go:430-449). The spec says the mask is "built by today's mask builder"
  from the placed pieces' padded footprints, so the builder needs a placed-piece
  input as well.
- **Waypoint order is load-bearing.** The walk picks a waypoint by index
  (`waypointIndexForCycle(id, cycle, len(s.Waypoints))`, walk/target.go:185).
  A group piece's venue is the first waypoint of that piece
  (chitchat/chitchat.go:141). `Fixture.Waypoint` and `figure.Visit.Waypoint` are
  indexes into the slice. For stage 4 to keep every walk, the office files must
  give today's order: lounge seats, the pantry counter, promoted pod decor in
  pod-decor order, the vending machine, the printer, then each room's sofa seats
  and its two chairs, then the island stands and the snack shelf
  (compute.go:674-727, :418-420).
- **A group venue is keyed by piece name, not by area.** `VenueWaypoint`
  collapses every waypoint of a `chat = "group"` piece onto its first. Two
  lounges on one floor would share one chat. Today there is at most one of
  each, so a file with two `couch_seat` groups would differ. `Group` (the
  gathering area) is the general key; `VenueWaypoint` does not read it.
- **A `chat = "none"` stop never joins a group.** `visitorsOf` drops a visitor
  whose stop `chitchat.Supports` refuses (engine.go:302) before it reads
  `Group` (engine.go:308). So a phone booth inside a gathering area would not
  join that area's chat. The spec's "Every seat and stand inside one forms one
  chat group" (docs/superpowers/specs/2026-11-27-layout-files-design.md:396-397)
  reads the other way. Which one wins is an open question for stage 3.
- **`Scene` pointer identity matters.** A `*Scene` other than the last one
  stepped resets the router and every walk on the floor (walk/floor.go:93-98).
  The engine caches scenes keyed by viewport and floor (`layoutKey`,
  engine.go:127; `layoutFor`, :398-399), so a floor keeps its pointer while it
  stays among the four most recently used (`layoutCacheSize`, engine.go:38). Stage 3 adds the layout's name to that
  key, so that switching layouts gives a new scene and keeping one keeps every
  walk.
- **Painters size from the fixture's box.** `side_table`, `kitchen_island`,
  `fish_tank` and `meeting_chair` take their size from `Fixture.Visual`
  (paint/piece.go:18-31). The rugs, doormat, runner, water cooler, bin and
  notice board fill their box. `coat_rack` draws fixed geometry at `At`. A box
  that isn't the catalog's `visual` changes the art: the fish tank's lanes and
  bubble scale with it. A file layout's fixture box should be the catalog size.
- **`Scene.CoffeeMachine` stays exported for one test.**
  paint/fixtures_test.go:428 checks that the steam rises within the coffee
  machine's columns. The machine's columns are a fact of the counter's art kept
  in `layout` (`pantryCoffeeCols*`, fixtures.go:677-689). The contract has no
  way to state them, so the method stays reachable. The ban test keeps
  production code from calling it. It returns false on a floor with no
  `PantryRoom`.

## Unexported, deleted, or left as is

Unexported: `WaypointKind` → `waypointKind`, its ten constants and
`WaypointKinds`, the field `Waypoint.Kind` → `kind`, `PodDecor.Waypoint()` →
`waypoint()`, `SeatedFootCell` → `seatedFootCell`, `Scene.MeetingRoomBounds` →
`meetingRoomBounds`, `Scene.PantryCounterSize` → `pantryCounterSize`,
`Scene.StandPoint` → `standAt`, `Scene.ApproachPoint` → `approachAt`. The last
two are renamed rather than lowercased because the package already has the
functions `standPoint` and `approachPoint` they call. `FloorLampBase` was
deleted in Task 6.

Left exported because another package reads it:

- `Scene.CoffeeMachine` (above).
- The classic `Scene` fields `CubicleBand`, `CubicleAisle`, `Corridor`,
  `Pantry`, `Lounge`, `MeetingRooms`, `PodDecor`, `Plants`, `WallDecor`,
  `RoomWalls` and `Doorways`. No production code outside `layout` reads them;
  the ban test enforces that. Other packages' tests use them as scaffolding,
  for example walk/target_test.go:412-427 (`legacyPickAimlessDest`, the frozen
  amble oracle), route/astar_test.go:64, :97, figure/away_test.go:160 and
  light/lights_test.go:129-134. `layout` reads them throughout. Unexporting them
  would be a wide rename for no gain to the contract. `Fixtures()` and the mask
  still need them until stage 3 gives them a general source. Their types
  (`PlantItem`, `WallDecorItem`, `PodDecorItem`, `Lounge`, `PantryRoom`,
  `MeetingRoom`, `WallSegment`, `Axis`) stay exported with them.
- In decor.go, the furniture vocabulary: `FurnitureKind` and its constants,
  `Def`, `FurnitureDef`, `RepelsPlants`, `ApproachSides`, `GroundAlign`,
  `DwellDecor`, `DeskGroundW`/`DeskGroundH`, `DeskSeatRow`,
  `DeskWalkYOff`/`DeskWalkYOffBack`, and the `PlantKind`, `PodDecor` and
  `WallDecor` enums with `PodDecors`. No production code outside `layout` uses
  most of these. Paint's tests size hand-built fixtures with
  `layout.Def(kind).Visual`, and paint/fixtures_test.go:701-705 walks
  `PodDecors` and the plant kinds. Unexporting them would be a wide rename
  inside `layout` for no gain to the contract. The ban test already forbids
  `layout.Def` and the kind constants in production code.
- `Scene.DoorRect()` has no reader outside `layout`. It describes the engine's
  north wall, which the spec keeps (call 2), not today's office, so it stays.

## Left as it is, by the final review

The whole-branch review looked at each of these and judged it safe to leave. Stage 3 touches most of them at first use.

- `layout/catalog.go`: `seatEntryOf` has no production caller yet and dereferences nil on an unknown name. `equipWaypoints` (`layout/contract.go`) leaves `Piece` nil silently if a name is missing; a file loader must check names at load.
- `chitchat.Supports` and `figure`'s `seat.pose()` dereference `Piece` with no guard. A non-nil `Piece` is a `Scene` invariant: enforce it where the `Scene` is built, not in each reader.
- `figure/away.go`: `waypointSeat` sets a seat's position to the waypoint's and `dweller` then overwrites it with `Stand`; a new caller must remember to.
- `paint/frame.go`: one `FloorLampHalo` theme lights every lamp.
- `chitchat/chitchat_test.go`: `waypointPieces` is a hand-written list of ten catalog names; it goes stale once a file can place any piece.
- `internal/scene/contract_test.go`: the ban test tells a package from a variable by its name alone, so a parameter that shadows an imported package's name would hide a read, and it does not see the keys of a `layout.Scene{...}` literal. No code does either today. It does not ban `layout.DeskFurnitureDef()`, which `walk/target.go` reads.
- `art/furniture_test.go`: the "seats without seat" row matches the weak substring "seat"; nothing pins that the first bad seat link is reported in name order.
- `walk/target_test.go`: the amble oracle's ids 1..40 give 25 distinct zone rolls (every zone is hit; the meeting zone twice). `TestADwellIsItsPiecesWindow` checks `dwellMS` against the fields it reads.
- `paint` tests size hand-built meeting chairs from `Def(MeetingChair)`; only the pixel-parity test ties `Compute`'s box to the catalog.
- `Venue.Room` in `chitchat` now holds a group; the name is left.
