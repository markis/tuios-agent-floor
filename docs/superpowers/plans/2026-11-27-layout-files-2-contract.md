# Layout Files, Stage 2: The Floor Contract — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make every package outside `layout` read a floor only through general fields (waypoints that carry their catalog piece, chat groups, wander zones, the lane, lamps), so nothing outside `layout` names a room or a kind of today's office, with no pixel and no walk changing.

**Architecture:** `layout.Waypoint` gains the catalog entry an agent rests at and a chat group. `layout.Scene` gains `WanderZones`, `Lane` and `Lamps`, which `Compute` fills from today's geometry. `chitchat`, `figure`, `walk`, `light` and `paint` then read those and the catalog's `pose`, `chat` and traits. Their switches on `WaypointKind` go. `Compute` itself is untouched apart from filling the new fields.

**Tech Stack:** Go 1.27, the repo's `art`, `layout`, `walk`, `figure`, `chitchat`, `light` and `paint` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md` (section "Stage 2: the floor contract"). Stage 1's notes, which this plan builds on: `docs/superpowers/plans/2026-11-27-layout-files-1-catalog-notes.md`.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- pixoffice (`/home/markis/src/pixoffice`) is untouched.
- **No pixel changes.** `go test -short ./internal/scene/...` passes after every task, the reference-image tests included, with no change to any file in `internal/refimg/testdata`.
- **No walk, rest or chat changes.** An agent with a given id on a given floor at a given time goes where it went, rests as long, sits in the same pose and chats in the same venue. Every existing test in `internal/scene/walk`, `internal/scene/figure`, `internal/scene/chitchat` and `internal/scene` passes with its assertions intact. A test may change only how it names a waypoint (a catalog entry where it passed a kind).
- `TestDefIsTheCatalogs` (`internal/scene/layout/catalog_test.go`) keeps passing: no existing number on an entry a `FurnitureKind` maps to changes.
- The catalog is the one place a piece's pose, chat class, dwell time or traits are written. After each task, the Go switch that task replaces is deleted, not left beside the catalog read.
- Determinism: nothing reads time or a global RNG beyond what it reads today.
- Work on branch `layout-files-2`. Commit after each task with the message the task gives.

## Review Focus

1. A floor with no pantry, no meeting room or no lounge (the OpenPlan, Dense and Lounge variants, floors 1, 2 and 4): wander zones still sum to today's weights with today's stand-ins, so no agent's amble changes. (Task 5)
2. A waypoint whose catalog entry has a pose the figure code doesn't handle: a clear panic naming the entry and the pose, not a silently standing figure. (Task 4)
3. A body entry with `seats` but no `seat` link, or a `seat` naming an entry that doesn't exist or that nobody can occupy: the pack fails to load and names the entry. (Task 1)
4. Two group-chat waypoints of different pieces on one floor (the lounge couch and the kitchen island): each keeps its own venue, as today. (Task 3)
5. A floor with no lamp (a lounge that didn't fit): `Scene.Lamps` is empty and nothing lights or panics. (Task 6)

---

## File Structure

- Modify `internal/scene/art/furniture.go`, `furniture_test.go`: the `seat` key.
- Modify `assets/pack.toml`: `seat` links, the `lounge_couch` body.
- Modify `internal/scene/layout/scene.go`: `Waypoint.Piece`, `Waypoint.Group`, `WanderZone`, `Scene.WanderZones`, `Scene.Lane`, `Scene.Lamps`, the waypoint-taking methods.
- Create `internal/scene/layout/contract.go`: what fills the new fields from a computed floor. `contract_test.go` beside it.
- Modify `internal/scene/layout/compute.go`, `rooms.go`, `fixtures.go`, `catalog.go`: fill the fields; name the lounge couch's body.
- Modify `internal/scene/chitchat/chitchat.go`, `internal/scene/figure/seat.go`, `away.go`, `internal/scene/walk/target.go`, `floor.go`, `leg.go`, `internal/scene/light/lights.go`, `internal/scene/engine.go`, `internal/scene/paint/*.go`: read the contract.
- Create `internal/scene/contract_test.go`: the test that no package outside `layout` reads a classic field.

---

### Task 1: A body names its seat entry, and the lounge couch is its own body

**Files:**
- Modify: `internal/scene/art/furniture.go`, `internal/scene/art/furniture_test.go`
- Modify: `assets/pack.toml`
- Modify: `internal/scene/layout/catalog.go`, `catalog_test.go`, `fixtures.go` (the lounge couch fixture), `compute.go:674` (the lounge's seats), `decor_place.go` (`seatDX`)

**Interfaces:**
- Consumes: `art.Furniture`, `art.BundledFurniture()`, `layout.seatsOf`, `layout.catalogNames`.
- Produces:

```go
// art.Furniture gains:
//   Seat string // the entry an agent resting at one of Seats rests at; "" where Seats is empty

// layout/catalog.go gains:
const loungeCouchEntry = "lounge_couch"
// seatEntryOf is the entry an agent rests at on the body called name.
func seatEntryOf(name string) *art.Furniture
```

TOML: a new key `seat = "<entry>"` on a body.

Load rules, each an error naming the entry: `seats` without `seat`; `seat` without `seats`; `seat` naming no entry; `seat` naming an entry with a zero `dwell_ms`; `seat` naming an entry that itself has `seats`.

Catalog values:
- `meeting_sofa`: `seat = "meeting_sofa_seat"`.
- `kitchen_island`: `seat = "island_stand"`.
- New `lounge_couch`: `sprite = "meeting_sofa"`, the same `visual`, `footprint`, `pad`, `ground`, `pivot` and traits as `meeting_sofa`, `seats` at `dx` -6, 0, 6 facing `"north"` (a lounge sitter looks at the window, `compute.go:676`), `seat = "couch_seat"`.
- `meeting_sofa`'s own seats keep facing `"south"`.

`lounge_couch` joins the named entries no `FurnitureKind` maps to (`TestNoCatalogEntryIsAStray`). The lounge couch fixture (`fixtures.go`, `FixtureLoungeCouch`) names `lounge_couch`; `computeWaypoints` reads the lounge's seat offsets from it. `Def(MeetingSofaBody)` still sizes it, since the numbers are equal; a test keeps them equal.

- [ ] **Step 1: Write the failing tests.**

```go
// art/furniture_test.go: rows added to the wrong-entry table, each error containing "furniture.<name>"
//   seats set, seat missing                         -> contains "seat"
//   seat set, seats missing                         -> contains "seats"
//   seat = "nope"                                   -> contains "nope"
//   seat names an entry with no dwell_ms            -> contains "dwell_ms"
//   seat names an entry that has seats              -> contains "seats"
func TestABodyNamesItsSeatEntry(t *testing.T) {
	// a body with seats and seat = "<an occupying entry>" parses; Seat is that name
}

// layout/catalog_test.go
func TestTheLoungeCouchIsTheSofaWithItsOwnSeats(t *testing.T) {
	// c := art.BundledFurniture()
	// lounge, sofa := c["lounge_couch"], c["meeting_sofa"]
	// lounge.Sprite, Visual, Footprint, HasFootprint, Pad, GroundX, GroundY, Pivot, Traits equal sofa's
	// lounge.Seat == "couch_seat"; sofa.Seat == "meeting_sofa_seat"; c["kitchen_island"].Seat == "island_stand"
	// lounge.Seats: dx -6, 0, 6, all facing North
}
func TestTheLoungesFixtureIsTheLoungeCouch(t *testing.T) {
	// for floors 0..4 at 226x150: every FixtureLoungeCouch has Furniture == "lounge_couch"
}
```

- [ ] **Step 2: Run them and see them fail** — `go test -short ./internal/scene/art/ ./internal/scene/layout/ -run 'SeatEntry|LoungeCouch|WrongWithAnEntry'` — FAIL.

- [ ] **Step 3: Implement.** The `seat` checks run after every entry is built, since a link may point forward. Report the first bad entry by name order.

- [ ] **Step 4: Run** `go test -short ./...` — PASS, with `TestAPieceIsDrawnAsItsKindWasDrawn` and the reference images.

- [ ] **Step 5: Lint and commit**

```bash
git add assets/pack.toml internal/scene/art internal/scene/layout
git commit -m "feat: a body names the entry its seats are, and the lounge couch is its own"
```

---

### Task 2: A waypoint carries its piece and its group

**Files:**
- Modify: `internal/scene/layout/scene.go` (`Waypoint`, `StandPoint`, `ApproachPoint`), `compute.go` (`computeWaypoints`), `rooms.go` (`placeKitchenIsland`, `placeSnackShelf`), `decor.go` (`SeatedFootCell`)
- Create: `internal/scene/layout/contract.go`, `contract_test.go`

**Interfaces:**
- Consumes: `CatalogName`, `WaypointKind.Kind()`, `art.BundledFurniture()`.
- Produces:

```go
// Waypoint gains:
//   Piece    *art.Furniture // the catalog entry an agent rests at here: its dwell, pose, chat and traits
//   Group    int            // the gathering area this stop belongs to, where HasGroup
//   HasGroup bool
// RoomID and HasRoom stay until Task 3 removes their last reader.

// Stand is where an agent's sprite renders when it visits w, coming from origin.
func (s *Scene) Stand(w *Waypoint, origin Point) Point
// Approach is the route's goal cell when an agent at origin visits w. It
// returns w.Pos where there is no valid approach.
func (s *Scene) Approach(w *Waypoint, origin Point) Point
// SeatFoot is the cell where a walk onto w ends; false where an agent stands beside it.
func (s *Scene) SeatFoot(w *Waypoint) (Point, bool)
// DeskApproach is the route's goal cell for desk's own seat; the seat's cell where there is none.
func (s *Scene) DeskApproach(desk HomeDesk) Point
```

Every waypoint `Compute` returns has a non-nil `Piece`: the entry `CatalogName(w.Kind.Kind())` names. `Group`/`HasGroup` equal `RoomID`/`HasRoom`. The existing `StandPoint`, `ApproachPoint` and `SeatedFootCell` stay for now; the new methods call them.

- [ ] **Step 1: Write the failing tests** in `contract_test.go`, over floors 0..4 at 100x80, 168x116 and 226x150.

```go
func TestEveryWaypointCarriesItsPiece(t *testing.T) {
	// w.Piece != nil; w.Piece.Name == CatalogName(w.Kind.Kind())
	// w.HasGroup == w.HasRoom; w.Group == w.RoomID
	// w.Piece.DwellMS is nonzero
}
func TestTheWaypointMethodsAreTheKindOnes(t *testing.T) {
	// for each waypoint w and each home desk d as origin:
	//   s.Stand(&w, d.At)    == s.StandPoint(w.Kind, w.Pos, d.At, w.Facing)
	//   s.Approach(&w, d.At) == s.ApproachPoint(w.Kind.Kind(), w.Pos, d.At, w.Facing)
	//   s.SeatFoot(&w)       == SeatedFootCell(w.Kind.Kind(), w.Pos, s.Inner)
	// for each desk d: chair := DeskWalkAnchorFacing(d.At, d.Facing, s.Inner);
	//   s.DeskApproach(d) == s.ApproachPoint(Desk, chair, chair, d.Facing)
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ -run 'Waypoint'` — FAIL, `Piece` undefined.

- [ ] **Step 3: Implement.** Set `Piece` in one place, after `computeWaypoints` and the pantry's stands are appended, so no constructor is missed.

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene/layout
git commit -m "feat: a waypoint carries the piece an agent rests at and its group"
```

---

### Task 3: Chat reads the catalog

**Files:**
- Modify: `internal/scene/chitchat/chitchat.go:124-162` (`venueClass`, `classOf`, `Supports`, `VenueWaypoint`), `chitchat.go:49-56` (`Visitor`), `chitchat.go:176`
- Modify: `internal/scene/engine.go:296-312` (`visitorsOf`)
- Modify: `internal/scene/chitchat/catalog_test.go`, and call sites in `chitchat_test.go`
- Modify: `internal/scene/layout/scene.go` (remove `RoomID`, `HasRoom`), `compute.go`, `fixtures.go` and tests that read them

**Interfaces:**
- Consumes: `layout.Waypoint.Piece`, `.Group`, `.HasGroup`, `art.Chat` (`"solo"`, `"group"`, `"none"`).
- Produces:

```go
// Supports reports whether agents resting at w can chat.
func Supports(w *layout.Waypoint) bool
// VenueWaypoint is the waypoint a chat at waypoints[wp] is keyed to: the first
// waypoint of the same piece for a group piece, else wp itself.
func VenueWaypoint(wp int, waypoints []layout.Waypoint) int
// Visitor: Room/HasRoom become Group/HasGroup.
```

`classOf` and `venueClass` go. "The same piece" is `Piece.Name` equality, which is what "the same kind" meant: `couch_seat` for every lounge seat, `island_stand` for every island stand.

- [ ] **Step 1: Freeze today's answers, then write the failing tests.** Before changing `chitchat.go`, turn `TestTheCatalogsChatIsTheClass` into a literal table of today's class per catalog entry name (`couch_seat` and `island_stand` group; `pantry_counter`, `vending_machine`, `printer`, `meeting_sofa_seat`, `meeting_chair`, `snack_shelf` solo; `phone_booth`, `standing_desk` none) compared with the catalog's `chat`. Run it: PASS against the old code. Then add:

```go
func TestAGroupPieceSharesOneVenueAndASoloKeepsItsOwn(t *testing.T) {
	// on layout.Compute(layout.Full(226, 150), nil, layout.FloorSeed(0)):
	// every couch_seat waypoint's VenueWaypoint is the index of the first couch_seat
	// every island_stand waypoint's is the index of the first island_stand, a different index
	// a printer's is its own index
	// Supports is false for a phone_booth and a standing_desk waypoint, true for the rest
}
```

- [ ] **Step 2: Run and see it fail** — `go test -short ./internal/scene/chitchat/ -run 'Venue|Chat'` — FAIL to compile on the new signatures.

- [ ] **Step 3: Implement**, then delete `RoomID` and `HasRoom` from `Waypoint` and fix their readers to `Group`/`HasGroup`.

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS, every existing chat test with its assertions intact.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene
git commit -m "refactor: chat reads a waypoint's piece, not its kind"
```

---

### Task 4: Figures read the catalog's pose

**Files:**
- Modify: `internal/scene/figure/seat.go` (`seat`, `waypointSeat`, `seatedFurniture`, `back`, `sideFlip`, `spriteFor`, `settleSeat`, `rankOffsetX`), `away.go:37-70`
- Modify: `internal/scene/figure/catalog_test.go`, and call sites in `seat_test.go`, `away_test.go`

**Interfaces:**
- Consumes: `layout.Waypoint.Piece`, `(*layout.Scene).Stand`, `.SeatFoot`, `art.Pose`.
- Produces:

```go
// seat.kind becomes seat.piece *art.Furniture (nil for a desk seat).
func waypointSeat(w *layout.Waypoint) seat
func rankOffsetX(piece *art.Furniture, rank int) int // 0 where piece.Exclusive
```

The pose rules, which replace the switches:

| Pose | Seat height (`seatedFurniture`) | Seen from behind (`back`) | Mirrored (`sideFlip`) | Sprite (`spriteFor`) |
|---|---|---|---|---|
| `sit` | yes | facing North | never | `art.BackCouch` from behind, else the occupant's own |
| `side` | yes | never | facing West | `art.SideSeated` |
| `stand` | no | never | never | `art.Standing` |
| `stand_side` | no | never | facing East | `art.Standing` |
| `hold_coffee` | no | never | never | `art.HoldingCoffee` |

A pose outside these panics with `"figure: " + entry name + " has a pose the office cannot seat: " + pose`.

- [ ] **Step 1: Freeze today's answers, then write the failing tests.** Before changing `seat.go`, rewrite `TestTheCatalogsPoseIsTheSeats` to record, for each of the ten waypoint kinds and four facings, a literal row of today's `seatedFurniture`, `back`, `sideFlip` and `spriteFor` results, generated once from the old code and written into the test file as `legacySeats`. Run it: PASS against the old code. Then change the test to build each seat from a waypoint (`waypointSeat(&w)` with `w.Piece` set from the catalog) and compare with `legacySeats`. Add:

```go
func TestAPoseTheOfficeCannotSeatPanicsNamingIt(t *testing.T) {
	// a seat whose piece is &art.Furniture{Name: "throne", Pose: "lying"}: spriteFor panics;
	// the message contains "throne" and "lying"
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/figure/ -run 'Pose|Catalog'` — FAIL to compile on `waypointSeat(&w)`.

- [ ] **Step 3: Implement** from the table. `away.go` uses `in.Scene.Stand(&w, desk.At)`; `settleSeat` uses `scene.SeatFoot(&w)`.

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS, reference images included.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene/figure
git commit -m "refactor: a figure sits as its seat's piece says"
```

---

### Task 5: Walks read the catalog, the wander zones and the lane

**Files:**
- Modify: `internal/scene/layout/scene.go`, `contract.go`, `contract_test.go`, `compute.go` (fill the fields)
- Modify: `internal/scene/walk/target.go:58-62,100-166,169-227`, `floor.go:94`, `leg.go:116-128`
- Modify: `internal/scene/walk/catalog_test.go`, `target_test.go`

**Interfaces:**
- Consumes: `layout.Waypoint.Piece`, `(*Scene).Approach`, `.SeatFoot`, `.DeskApproach`.
- Produces:

```go
// WanderZone is an area an idle agent ambles in, with its share of the roll.
type WanderZone struct {
	Bounds Bounds
	Weight int
}
// Scene gains:
//   WanderZones []WanderZone // rolled in order; the last takes what the others leave
//   Lane Bounds              // the router's preferred zone, and where an amble that finds no floor ends
```

`Compute` fills `WanderZones` with five zones in today's order and weights (`walk/target.go:33-40,114-131`): the window strip `{CubicleBand.X, TopMargin+1, CubicleBand.W, 10}` at 30; the pantry's bounds at 25, the strip where there is no pantry; `Corridor` at 20; `CubicleBand` at 15; meeting room 0's bounds at 10, the strip where there is none. `Lane` is `Corridor`. The constants `windowStripH` and the five `aimless…Pct` move from `walk` to `layout`.

In `walk`: `target.kind` becomes `target.piece *art.Furniture`; `carriesCoffee` is `t.named && t.piece.Has(art.TraitCoffee)`; `dwellMS` takes the piece and reads `DwellMS`; `pickAimlessDest` rolls `s.WanderZones` (total = the sum of weights) and falls back along `s.Lane`'s middle row; `floor.go` passes `s.Lane` to `NewLayout`; `leg.go` uses `s.DeskApproach(desk)`.

- [ ] **Step 1: Freeze today's ambles, then write the failing tests.** Before changing `target.go`, copy `pickAimlessDest` into `target_test.go` as `legacyPickAimlessDest` (with the constants it needs). Then:

```go
// layout/contract_test.go
func TestTheWanderZonesAreTodaysFive(t *testing.T) {
	// floors 0..4 at 100x80, 168x116, 226x150:
	// len == 5; weights 30, 25, 20, 15, 10; zone 2 == s.Corridor; zone 3 == s.CubicleBand
	// zone 0 == Bounds{s.CubicleBand.X, s.TopMargin + 1, s.CubicleBand.W, 10}
	// zone 1 == s.Pantry.Bounds, or zone 0's bounds where s.Pantry == nil
	// zone 4 == meeting room 0's bounds, or zone 0's where there is none
	// s.Lane == s.Corridor
}

// walk/target_test.go
func TestAnAmbleEndsWhereItDid(t *testing.T) {
	// floors 0..4 at the three sizes, ids 1..40, cycles 0..24, each home desk:
	// pickAimlessDest(s, aimlessWanderSeed(id, cycle), desk) == legacyPickAimlessDest(same)
}
func TestTheCatalogsCoffeeIsThePantrys(t *testing.T) {
	// rewritten: for each waypoint w of a computed floor,
	// target{named: true, piece: w.Piece}.carriesCoffee() == (w.Piece.Name == "pantry_counter")
}
func TestADwellIsItsPiecesWindow(t *testing.T) {
	// for each waypoint w, ids 1..20: dwellMS(w.Piece, id) lies in
	// [w.Piece.DwellMS[0], w.Piece.DwellMS[0] + w.Piece.DwellMS[1]]
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ ./internal/scene/walk/ -run 'WanderZones|Amble|Coffee|Dwell'` — FAIL, `WanderZones` undefined.

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS, every existing walk test with its assertions intact.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene
git commit -m "refactor: a walk reads its floor's zones, lane and pieces"
```

---

### Task 6: Lights and the painter read the contract

**Files:**
- Modify: `internal/scene/layout/scene.go`, `contract.go`, `contract_test.go`, `fixtures.go` (`FloorLampBase`)
- Modify: `internal/scene/light/lights.go:95-115` and its readers of `Lights.FloorLamp`
- Modify: `internal/scene/paint/furniture.go:202` (`layout.Def(layout.MeetingChair)`)

**Interfaces:**
- Produces:

```go
// Scene gains:
//   Lamps []Point // where each free-standing lamp's light falls from: the base of every placed piece with the `light` trait that is no desk
// light.Lights.FloorLamp *Emitter becomes FloorLamps []Emitter, one per Scene.Lamps, in order.
```

`Compute` fills `Lamps` with today's `FloorLampBase` where there is one. `FloorLampBase` then goes. The meeting chair painter takes its size from the fixture's own box (`f.Visual`), not from `layout.Def(layout.MeetingChair)`.

- [ ] **Step 1: Write the failing tests.**

```go
// layout/contract_test.go
func TestTheLampsAreTheFloorLamps(t *testing.T) {
	// floors 0..4 at the three sizes: len(s.Lamps) == 1 and s.Lamps[0] == the old
	// FloorLampBase where s.Lounge != nil; len == 0 where it is nil
	// (record the old value by calling FloorLampBase before deleting it; after, state it
	//  from the lounge: the test's own copy of the three-line formula)
}
// light/lights_test.go
func TestAFloorWithNoLampLightsNone(t *testing.T) {
	// a scene with Lamps == nil: Of(...).FloorLamps is empty
}
func TestEachLampIsLit(t *testing.T) {
	// Lamps of two points at night: two emitters, Kind FloorLamp, centred on each, in order,
	// each with the strength the single lamp had (darkness*floorLampGain*indoor)
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ ./internal/scene/light/ -run 'Lamp'` — FAIL, `Lamps` undefined.

- [ ] **Step 3: Implement.** Every reader of `Lights.FloorLamp` ranges over `FloorLamps`.

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS, the night reference images included.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene
git commit -m "refactor: lights and painters read lamps and boxes off the floor"
```

---

### Task 7: Close the contract

**Files:**
- Create: `internal/scene/contract_test.go`
- Modify: `internal/scene/layout/scene.go`, `decor.go` (unexport what only `layout` now uses)
- Create: `docs/superpowers/plans/2026-11-27-layout-files-2-contract-notes.md`

**Interfaces:**
- Produces: `layout.WaypointKind` and its constants, `Scene.StandPoint`, `Scene.ApproachPoint`, `SeatedFootCell`, `Scene.MeetingRoomBounds` and `Scene.CoffeeMachine` are unexported or deleted where nothing outside `layout` (tests of `layout` aside) uses them. A test in another package that used one reads the contract instead, with its assertion intact.

- [ ] **Step 1: Write the failing test** in `internal/scene/contract_test.go`.

```go
func TestNothingOutsideLayoutReadsTodaysOffice(t *testing.T) {
	// Parse every non-test .go file under internal/ and cmd/ except internal/scene/layout
	// with go/parser. Fail, naming file:line, on any selector expression whose selector is one of:
	//   CubicleBand, CubicleAisle, Corridor, Pantry, Lounge, MeetingRooms, PodDecor, Plants,
	//   WallDecor, RoomWalls, Doorways, MeetingRoomBounds, FloorLampBase, CoffeeMachine,
	//   PantryCounterSize, StandPoint, ApproachPoint, SeatedFootCell
	// and on any identifier `WaypointKind` or ending in `Waypoint` that is selected from the
	// package name `layout` (layout.PantryWaypoint and its like).
	// art.Pantry (a sprite, selected from `art`) is not a hit: check the selector's X is not `art`.
}
```

- [ ] **Step 2: Run it** — `go test -short ./internal/scene/ -run NothingOutsideLayout`. If it fails, each hit is a reader an earlier task missed: move it to the contract. If it passes at once, prove it bites: add `_ = s.Corridor` to a non-test file, see it fail, remove it, and say so in the report.

- [ ] **Step 3: Unexport** what the interface list names, fixing other packages' tests to the contract.

- [ ] **Step 4: Run everything**

Run: `go test -short ./... && golangci-lint run ./... && go build -o bin/tuios-office ./cmd/tuios-office`
Expected: all pass, 0 issues, the binary builds, `git status --short internal/refimg` empty.

- [ ] **Step 5: Write the notes file** for stage 3: the exact contract a file layout must fill (every exported field and method of `Scene` and `Waypoint` another package reads, with its reader's `file:line`), what `Compute` fills each from, and anything about the contract that turned out awkward.

- [ ] **Step 6: Commit**

```bash
git add internal/scene docs/superpowers/plans/2026-11-27-layout-files-2-contract-notes.md
git commit -m "refactor: nothing outside the layout reads today's office"
```
