# Layout Files, Stage 3A: A Floor Built From Placed Pieces — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give `layout` a second way to make a floor, `Build`, which turns a plain list of placed catalog pieces, desks, walls and regions into a `*Scene` every other package can use, with today's office untouched.

**Architecture:** First a golden record of today's floors pins `Compute` exactly. Then the last geometry that reads the hidden waypoint kind reads the waypoint's catalog entry instead, and the kind goes. Then `Build` takes a `Floor` (what a layout file will resolve to at one pane size) and produces the mask, the reach set with the sealed-office guard, the waypoints, the fixtures, the lamps and the zones, and checks the invariants the readers rely on. No file is parsed in this plan and nothing chooses `Build` at run time yet.

**Tech Stack:** Go 1.27, the repo's `art` and `layout` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, section "Stage 3: the layout file". This plan is the first of three parts of stage 3:
- **3A (this plan):** `Build`, a floor from placed pieces.
- **3B:** the `.layout` file, panels, stretch marks, regions and rules, which resolve to a `Floor`; the `layout` config key and `--layout`; one new plain layout; `docs/LAYOUTS.md`.
- The spec's placement features (`at x%`, `beside`, `slide`, `pick` and the rest) exist to match today's office, so they move to stage 4's plan, where the comparison with `Compute` drives them.

The contract `Build` must fill is written out in `docs/superpowers/plans/2026-11-27-layout-files-2-contract-notes.md`. Read it before any task.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- pixoffice (`/home/markis/src/pixoffice`) is untouched.
- **Today's office does not change.** After every task: `go test -short ./...` passes, nothing under `internal/refimg/testdata` changes, and from Task 1 on the golden floors test passes with its golden file unchanged.
- No existing assertion is removed or loosened, except where a task names one.
- The catalog (`[furniture.*]` in `assets/pack.toml`) stays the one place a piece's size, ground, seats, dwell, pose, chat and traits are written.
- `TestNothingOutsideLayoutReadsTodaysOffice` keeps passing: nothing outside `layout` names a room or kind of today's office.
- **`Build` never panics on its input.** A `Floor` that can't make a valid office returns an error that says what is wrong. `Compute`'s own panic stays as it is.
- Determinism: `Build` on equal input gives an equal `Scene`. Nothing reads time or a global RNG.
- Owner's ruling, 2026-11-27: a piece that never chats (`chat = "none"`) stays out of a gathering area's group. "The piece decides."
- Work on branch `layout-files-3`. Commit after each task with the message the task gives.

## Review Focus

1. A `Floor` whose pieces seal a pocket of floor or cut a desk off from the door: optional pieces drop in rank order; if it still fails, `Build` returns an error, never a sealed `Scene` and never a panic. (Task 4)
2. A placed piece whose entry is nil, or that lies outside the floor, or on the door's threshold: an error naming the piece and where it is. (Task 3)
3. Two exclusive seats on one cell, or a seat whose body leaves it no side to walk up from: the first is an error; the second is a waypoint agents skip, as today's `Approach` sentinel means. (Tasks 3, 4)
4. A `Floor` with no wander zone, or zones whose weights sum to 0: one zone, the whole floor, as the spec says. (Task 5)
5. A `Floor` with no desks: an error. A layout must seat someone. (Task 3)

---

## File Structure

- Create `internal/scene/layout/golden_test.go` and `internal/scene/layout/testdata/floors.golden`: the record of today's floors.
- Modify `internal/scene/layout/approach.go`, `decor.go`, `mask.go`, `contract.go`, `scene.go`, `compute.go`, `rooms.go`, `fixtures.go`: geometry by piece; the kind goes.
- Modify `assets/pack.toml`, `internal/scene/art/furniture.go`: the pantry counter's two sizes, the `counter` trait.
- Create `internal/scene/layout/floor.go`: `Floor`, `Placed`, `Region`, `WallEdge`, and their checks.
- Create `internal/scene/layout/build.go`: `Build`. `build_mask.go`: the mask and the guard. `build_fixtures.go`: the fixture list. Tests beside each.

---

### Task 1: A golden record of today's floors

**Files:**
- Create: `internal/scene/layout/golden_test.go`, `internal/scene/layout/testdata/floors.golden`

**Interfaces:**
- Produces, for tests in package `layout`:

```go
// digest is everything of s a reader outside layout can see, as text: one fact a line, in a fixed order.
func digest(s *Scene) string
// goldenViewports is the pane sizes the record covers.
var goldenViewports []Viewport
```

`digest` writes, in this order: `BufW`, `BufH`, `Inner`, `TopMargin`, `Door`, `DoorThreshold`, `Lane`; each `HomeDesk` (`At`, `Facing`) and its `DeskApproach`; each `Waypoint` (`Pos`, `Facing`, `Piece.Name`, `Group`, `HasGroup`), its `SeatFoot`, and its `Stand` and `Approach` from the first, middle and last desk; each `WanderZone`; each `Lamps` point; each `WallPiece` (`Axis`, `Visual()`, `ClearRun()`, `Jambs()`, `SortBands()`); each `Fixture` (every exported field); and the mask as one line per row of `.` and `#`, with a second grid marking the cells `Reachable` reaches.

`goldenViewports`: `Full(100, 80)`, `Full(168, 116)`, `Full(226, 150)`, `Full(192, 158)`, `Full(300, 200)`, the smallest that lays out (`MinSize()`), and `Full(226, 150)` with insets `{Top: 2, Right: 3, Bottom: 2, Left: 3}`. Floors 0 to 9.

The golden file holds one line per floor and viewport: the viewport, the floor and the SHA-256 of its digest. A flag `-update` (`flag.Bool` in the test file) rewrites it. On a mismatch the test writes the full digest of the floor that differs to `t.TempDir()` and names the path, so two runs can be diffed.

- [ ] **Step 1: Write `digest`, the test and the flag.**

```go
func TestTodaysFloorsAreTheGoldenOnes(t *testing.T) {
	// for each goldenViewports v and floor 0..9: s, ok := Compute(v, nil, FloorSeed(floor))
	//   the line "<v> floor <n> none" where !ok, else "<v> floor <n> <sha256 hex of digest(s)>"
	// the lines equal testdata/floors.golden, line for line
}
func TestTheDigestSeesAMovedDesk(t *testing.T) {
	// digest of a computed floor differs after s.HomeDesks[0].At.X++, after flipping one mask cell
	// (a copy of the scene with a rebuilt mask), and after changing one waypoint's Piece
}
```

- [ ] **Step 2: Run it and see it fail** — `go test -short ./internal/scene/layout/ -run 'Golden|Digest'` — FAIL, no golden file.

- [ ] **Step 3: Write the golden file** — `go test -short ./internal/scene/layout/ -run Golden -update`, then run again without `-update`: PASS. Run it three times more: the file doesn't change (`git status --short` shows it once, then clean after `git add`).

- [ ] **Step 4: Lint and commit**

```bash
git add internal/scene/layout/golden_test.go internal/scene/layout/testdata/floors.golden
git commit -m "test: a golden record of today's floors"
```

---

### Task 2: Geometry reads the piece, and the waypoint kind goes

**Files:**
- Modify: `internal/scene/layout/approach.go` (`obstacleFootprint`, `standPoint`, `approachPoint`), `decor.go` (`waypointKind` and its constants, `seatedFootCell`), `mask.go:155-166`, `contract.go` (`equipWaypoints`, `Stand`, `Approach`, `SeatFoot`), `scene.go` (`Waypoint.kind`, `pantryCounterSize`), `compute.go` (`computeWaypoints`), `rooms.go` (`placeKitchenIsland`, `placeSnackShelf`), `fixtures.go` (the station fixtures)
- Modify: `assets/pack.toml`, `internal/scene/art/furniture.go`, `internal/scene/layout/catalog.go`, `catalog_test.go`, `contract_test.go`

**Interfaces:**
- Consumes: `digest` and the golden file from Task 1.
- Produces:

```go
// art: a new trait.
const TraitCounter Trait = "counter" // a counter agents stand at: only its south base blocks the floor, and a visitor stands clear of the whole of it

// layout: Waypoint loses kind. Its geometry is its Piece's.
// Stand, Approach, SeatFoot keep their signatures.
```

The pantry counter becomes two catalog entries with real sizes, so a waypoint's footprint never comes from a room:
- `pantry_counter`: the large one. `sprite = "pantry"`, `visual = [32, 10]`.
- `pantry_counter_small`: `sprite = "pantry_small"`, `visual = [20, 8]`.
- Both keep `pantry_counter`'s `dwell_ms`, `approach`, `pose`, `chat` and traits, and gain `counter`. The pantry's waypoint takes the one whose width is the room's counter's.

`TestDefIsTheCatalogs`' frozen row for the `Pantry` kind changes from "no visual, no footprint" to the large counter's row. This is the one sanctioned change to `legacyDefs`. `pantry_counter_small` joins the entries no kind maps to. Tests in other packages that name `pantry_counter` keep passing; one that needs the small counter names it.

`SeatFoot` follows the catalog: false where the piece does not occupy; `{Pos.X, Pos.Y + (WalkingYOff - SeatRenderYOff)}` for pose `sit` or `side`; `Pos` for any other occupying pose.

- [ ] **Step 1: Freeze the kind methods.** `TestTheWaypointMethodsAreTheKindOnes` compares the methods with the by-kind functions, which are about to go. The golden record now holds the same facts for more floors, so delete that test (the second sanctioned removal: the golden test asserts all it did). Replace `TestAWaypointWithNoKindPanicsRatherThanAnswer` with:

```go
func TestAHandBuiltWaypointAnswersAsItsPiece(t *testing.T) {
	// on Compute(Full(226, 150), nil, FloorSeed(0)): take the printer's waypoint w.
	// built := Waypoint{Pos: w.Pos, Facing: w.Facing, Piece: w.Piece}
	// s.Stand(&built, o) == s.Stand(&w, o), s.Approach likewise, s.SeatFoot likewise, for every desk o
	// the same for a couch_seat, a meeting_chair, an island_stand and the pantry counter
}
func TestASeatFootIsItsPosesHeight(t *testing.T) {
	// a waypoint of each occupying catalog entry (couch_seat, meeting_sofa_seat, meeting_chair, island_stand):
	// sit and side -> {Pos.X, Pos.Y + WalkingYOff - SeatRenderYOff}, true; stand_side -> Pos, true
	// printer, vending_machine, pantry_counter, snack_shelf, phone_booth, standing_desk -> false
}
```

- [ ] **Step 2: Run** `go test -short ./internal/scene/layout/ -run 'HandBuilt|SeatFoot'` — FAIL: a hand-built waypoint panics on its kind.

- [ ] **Step 3: Implement.** `standPoint`, `approachPoint`, `obstacleFootprint` and the mask's waypoint loop take the piece (`defOf(w.Piece)`) and its traits. The desk's own approach (`DeskApproach`) reads the `desk` entry. Delete `waypointKind`, its constants, `waypointKinds`, `Kind()` and `PodDecor.waypoint`'s kind; a piece that is a stop is one whose entry has a nonzero `dwell_ms`. The fixture list's stations are found by their entry, not their kind.

- [ ] **Step 4: Run everything** — `go test -short ./...` — PASS, with `floors.golden` unchanged (`git status --short internal/scene/layout/testdata` is empty) and no reference image changed.

- [ ] **Step 5: Lint and commit**

```bash
git add assets/pack.toml internal/scene
git commit -m "refactor: a waypoint's geometry is its piece's, and its kind is gone"
```

---

### Task 3: What a floor is made of

**Files:**
- Create: `internal/scene/layout/floor.go`, `internal/scene/layout/floor_test.go`

**Interfaces:**
- Produces:

```go
// Placed is one catalog piece standing on a floor.
type Placed struct {
	Piece  *art.Furniture
	At     Point      // where its pivot stands: its center or its top-left, as the entry says
	Facing art.Facing // the way the piece faces; South for one that has no back
	// Optional is the rank a piece drops at while the office is sealed: 0 never
	// drops; rank 1 drops first, then 2, and so on.
	Optional int
	// OnWall hangs the piece on the north wall: At.Y is ignored and its foot
	// stands on the wall's last row.
	OnWall bool
}

// Region is a named box of the floor.
type Region struct {
	Name   string
	Bounds Bounds
	Gather bool // every chatting stop inside forms one chat group
	Wander int  // its share of the amble; 0 is no wander zone
}

// WallEdge is one walled edge of a region, with the doors in it.
type WallEdge struct {
	Region string
	Side   art.Facing // North, South, East or West
	Doors  []int      // each a percent along the edge, 0..100
}

// Finish is a flat area drawn under everything: a rug, a mat, the runner.
type Finish struct {
	Piece  *art.Furniture // an entry with the area trait
	Bounds Bounds
}

// Floor is one floor at one pane size, as a layout resolves to it.
type Floor struct {
	Viewport Viewport
	Desks    []HomeDesk
	Pieces   []Placed
	Regions  []Region
	Walls    []WallEdge
	Finishes []Finish
	Blocked  []Bounds // floor nobody walks on that is no wall and no piece
	Lane     string   // the region that is the lane
	MaxDesks *int     // the cap on desks; nil seats every desk
}

// Check reports what is wrong with f before anything is built from it; nil where nothing is.
func (f *Floor) Check() error
```

`Check`'s rules. Each error names what it is about (a piece's entry and position, a region's name, a desk's index):
- the viewport seats an office: `Viewport.Inner()` is ok and below the top margin there is floor;
- at least one desk; every desk's box lies inside the floor;
- every `Placed.Piece` is non-nil; every piece that is not `OnWall` has its visual box inside the floor (`Inner`, below the top margin); an `OnWall` piece's columns lie inside `Inner`;
- a `Facing` other than South only on a piece whose entry has seats, the `desk` trait or the `flip_back` trait;
- region names are unique and not empty; each region's box is not empty and lies inside the floor;
- `Lane` names a region; every `WallEdge.Region` names a region; each door is 0..100; a region has at most one `WallEdge` a side;
- every `Finish.Piece` is non-nil and has the `area` trait; its box lies inside the floor;
- nothing covers the door's threshold cell: no piece's padded ground, no `Blocked` box, no desk;
- no two exclusive seats share a cell (a seat's cell is its body's `At` plus the seat's offset, turned by `Facing`).

The door, the threshold and the top margin are the engine's: `Check` computes them from the viewport exactly as `Compute` does (`topMarginOf`, `DoorX`, `WallTrimRow`; `compute.go:390-398`), through one unexported helper both use.

- [ ] **Step 1: Write the failing tests.** A helper `plainFloor(t) *Floor` builds a small valid floor on `Full(120, 90)`: one region `floor` covering the whole floor with `Wander: 1`, a region `lane` along its south rows, four `desk`s in a row facing South, a `lounge_couch` facing North near the window, a `printer` in the lane, and a `plant` with `Optional: 1`.

```go
func TestAPlainFloorChecksClean(t *testing.T) { /* plainFloor(t).Check() == nil */ }

func TestWhatIsWrongWithAFloorNamesIt(t *testing.T) {
	// table of {name, mutate func(*Floor), wantSubstrings}; each starts from plainFloor(t)
	//   no desks                               -> "desk"
	//   a desk moved outside the floor         -> "desk 0"
	//   a nil Piece                            -> "piece 2"
	//   the printer moved onto the window wall -> "printer"
	//   the printer facing East                -> "printer", "facing"
	//   two regions named "lane"               -> "lane"
	//   Lane = "nope"                          -> "nope"
	//   a wall on region "nope"                -> "nope"
	//   a door at 140                          -> "140"
	//   a finish whose piece is the printer    -> "printer", "area"
	//   a Blocked box over the door threshold  -> "threshold"
	//   a second lounge_couch at the same At   -> "couch_seat"
	//   a viewport 10x10                       -> "viewport"
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ -run 'Floor'` — FAIL, `Floor` undefined.

- [ ] **Step 3: Implement** `floor.go`. Errors are sentinel values wrapped with `fmt.Errorf`, in the style of `art/furniture.go`.

- [ ] **Step 4: Run** `go test -short ./internal/scene/layout/` — PASS, golden unchanged.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene/layout
git commit -m "feat: what a floor is made of, and what can be wrong with one"
```

---

### Task 4: `Build` makes the floor walkable

**Files:**
- Create: `internal/scene/layout/build.go`, `build_mask.go`, `build_test.go`
- Modify: `internal/scene/layout/mask.go`, `walls.go`, `compute.go` only to share helpers; their behaviour is pinned by the golden test.

**Interfaces:**
- Consumes: `Floor`, `Placed`, `(*Floor).Check`.
- Produces:

```go
// Build is the office of f. It returns an error where f is not a valid floor,
// or where no way of dropping its optional pieces leaves every walkable cell
// and every desk reachable from the door.
func Build(f *Floor) (*Scene, error)
```

This task fills: `BufW`, `BufH`, `Inner`, `TopMargin`, `Door`, `DoorThreshold`, `HomeDesks`, `Waypoints`, `WallPieces`, `Walkable`, `Reachable`. Task 5 fills the rest.

How:
- **Desks.** `f.Desks` in order, cut to `MaxDesks`. After the mask is settled, a North-facing desk whose seat has no approach turns South (`compute.go:497-505`).
- **Walls.** Each `WallEdge` becomes a wall request on its region's edge and goes through today's `resolveWalls` and `wallPieces` (`walls.go`), with today's stretch to the canvas edge (`compute.go:379-386`).
- **Waypoints**, in `f.Pieces` order. A piece whose entry has `seats` gives one waypoint a seat, at `At` plus the seat's offset, with `Piece` the entry its `seat` key names and `Facing` the seat's facing, both turned by the piece's `Facing`. A piece with no seats whose entry has a nonzero `dwell_ms` gives one waypoint at `At`, facing as the piece does, with the piece's own entry.
- **Groups.** A waypoint inside a `Gather` region whose piece's `chat` is not `none` has `HasGroup` and `Group` the region's index among the gather regions. One inside none has neither. "Inside" is the waypoint's `Pos`. (Owner's ruling: the piece decides.)
- **The mask**: the insets, the wall band and the baseboard as `buildWalkableMask` blocks them (`mask.go:94-110`); each wall piece as today; each desk; each piece's padded ground by its entry (`defOf`, its pivot, the `counter` trait); each `Blocked` box. An `OnWall` piece stamps ground only if its entry has a footprint.
- **The guard** (`compute.go:452-495`): the office is connected when no walkable cell is unreachable from the door threshold and every desk's South seat is routable. While it is not, drop every piece of the lowest remaining optional rank and rebuild. With no rank left, return an error that says how many cells are cut off and names the first, or names the first desk that is cut off.

- [ ] **Step 1: Write the failing tests** in `build_test.go`, from `plainFloor(t)` of Task 3.

```go
func TestAPlainFloorBuilds(t *testing.T) {
	// s, err := Build(plainFloor(t)); err == nil
	// 4 desks; s.Inner, TopMargin, Door, DoorThreshold equal Compute's for the same viewport
	// waypoints, in order: 3 couch_seat facing North at the couch's At.X-6, +0, +6; then 1 printer
	// every cell s.Walkable.Walkable is s.Reachable.Reaches; every desk's DeskApproach is not its own seat cell
}
func TestTheMaskBlocksEachPiecesPaddedGround(t *testing.T) {
	// the printer's padded footprint cells are not walkable; the cell one past its pad is
	// a Blocked box's cells are not walkable
}
func TestAGatherRegionGroupsItsChattingStops(t *testing.T) {
	// a Gather region over the couch: its 3 seats have HasGroup and one Group
	// a phone_booth placed inside it has no group (chat "none"); the printer outside has none
	// two Gather regions: groups 0 and 1, in region order
}
func TestAWallEdgeIsBuiltWithItsDoor(t *testing.T) {
	// a region "room" with East wall, door at 50: WallPieces holds a vertical run with a 14-px
	// doorway centred on the edge; the room's cells are reachable through it
	// the same wall with no door and no other opening: Build errors, naming the cells cut off
}
func TestASealingOptionalPieceDrops(t *testing.T) {
	// a row of plants (Optional: 1) walling off the couch, and one more plant (Optional: 2) in the open:
	// Build succeeds; the rank-1 plants are gone from the mask; the rank-2 plant still blocks
	// the same row with Optional: 0: Build errors
}
func TestANorthDeskWithNoApproachTurnsSouth(t *testing.T) {
	// a desk facing North with a Blocked box across its north side: its HomeDesk faces South
}
func TestBuildOnAnInvalidFloorIsItsChecksError(t *testing.T) {
	// a floor with no desks: Build returns the error Check returns; no panic
}
func TestBuildIsTheSameTwice(t *testing.T) {
	// digest(Build(plainFloor(t))) twice is equal (Task 1's digest; fields Task 5 fills are zero in both)
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ -run 'Build|Mask|Gather|WallEdge|Sealing|NorthDesk'` — FAIL, `Build` undefined.

- [ ] **Step 3: Implement.** Share with `Compute` rather than copy: the inset, wall-band and baseboard blocking, the wall-piece stamping, `unreachableWalkableCells`, `deskRoutable` and the door helpers. Where sharing means moving lines of `Compute`, the golden test is the guard.

- [ ] **Step 4: Run** `go test -short ./...` — PASS, golden and reference images unchanged.

- [ ] **Step 5: Lint and commit**

```bash
git add internal/scene/layout
git commit -m "feat: a floor is built from its pieces, walls and desks"
```

---

### Task 5: `Build` fills what is drawn and where agents amble

**Files:**
- Create: `internal/scene/layout/build_fixtures.go`, `build_fixtures_test.go`
- Modify: `internal/scene/layout/build.go`, `scene.go`, `fixtures.go` (`Fixtures` dispatches)

**Interfaces:**
- Produces: `Build` also fills `WanderZones`, `Lane`, `Lamps`, and what `Fixtures()` returns for a built floor.

```go
// Scene gains an unexported record of what Build placed; Fixtures() returns
// the built list where it is set, and today's roster otherwise.
```

- **`Lane`**: the bounds of the region `f.Lane` names.
- **`WanderZones`**: one per region with `Wander > 0`, in region order, with that weight. With none, one zone: the whole floor (`Inner` below the top margin), weight 1.
- **`Lamps`**: for each surviving piece with the `light` trait, in order: `{At.X, the row its sprite stands on}` (`SortRowAt` with its pivot). Desks have their own lamps and are not listed.
- **Fixtures**, in this order:
  1. the engine's own, as today's roster makes them from `Inner` and `Door`: the neon sign, the clock, the door;
  2. each `Finish`, a backdrop over its box, in order;
  3. each desk: its filing cabinet where today's rule gives it one (`deskHasCabinet`), the desk, and its chair where it faces North, exactly as `deskFixtures` and `deskChairFixtures` make them;
  4. each surviving piece that has art (a sprite or a painter), in `f.Pieces` order: `Furniture` its entry's name, `At`, `Pivot` and `Visual` from the entry, `SortRow` the row its art's south edge stands on, `Flipped` where it faces North and its entry has `flip_back`, `Tie` `FixtureOver` where `Flipped`, `Waypoint` the index of its waypoint where it is a stop with no seats, `Contact` the ground strip under a piece with a footprint.
  A piece with seats is a body: it draws once, and its seats draw nothing.

- [ ] **Step 1: Write the failing tests.**

```go
func TestABuiltFloorsLaneAndZones(t *testing.T) {
	// plainFloor: s.Lane == the lane region's bounds; WanderZones == [{floor region bounds, 1}]
	// with no region wandering: one zone, Inner below the top margin, weight 1
	// two wandering regions with 3 and 7: zones in region order with those weights
}
func TestABuiltFloorsLampsAreItsLightPieces(t *testing.T) {
	// plainFloor has none: len(s.Lamps) == 0
	// plus two floor_lamps: two points, in piece order, each {At.X, SortRowAt(PivotCenter, At, visual.H)}
	// a floor_lamp that was dropped as optional is not listed
}
func TestABuiltFloorsFixtures(t *testing.T) {
	// plainFloor: fixtures, by Furniture name in order: "", "", "" (sign, clock, door kinds),
	//   then per desk [filing_cabinet where even-indexed], desk; then lounge_couch, printer, plant
	// the couch: Flipped and Tie == FixtureOver (it faces North and has flip_back); one fixture, not three
	// the printer: Waypoint == its waypoint's index; Visual == centered(At, its visual)
	// every fixture with a name has its entry in the catalog and Pivot equal to the entry's
	// a dropped optional plant has no fixture
}
func TestABuiltFloorPaintsAndWalks(t *testing.T) {
	// in package scene (internal/scene/build_test.go): an Engine frame over a Scene from layout.Build
	// does not panic, with two agents seated and one visiting the printer
	// (use the engine's existing test helpers; inject the scene through the layout cache seam,
	//  adding an unexported test hook if there is none, and say so in the report)
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ -run 'BuiltFloor'` — FAIL.

- [ ] **Step 3: Implement.** After `Build` assembles the `Scene`, check the invariants its readers rely on and return an error naming the first that fails: every waypoint's `Piece` is set; at least one wander zone and a positive total weight; `Walkable` and `Reachable` set; `Lane` not empty.

- [ ] **Step 4: Run everything**

Run: `go test -short ./... && golangci-lint run ./... && go build -o bin/tuios-office ./cmd/tuios-office`
Expected: all pass, 0 issues, the binary builds, the golden file and `internal/refimg` unchanged.

- [ ] **Step 5: Write the notes** for stage 3B, `docs/superpowers/plans/2026-11-27-layout-files-3a-build-notes.md`: the exact shape of `Floor` a `.layout` file must resolve to, every rule `Check` and `Build` enforce (so 3B's load rules don't restate them), what `Build` does not do that today's office does (the things stage 4's placement features must add), and anything awkward.

- [ ] **Step 6: Commit**

```bash
git add internal/scene docs/superpowers/plans/2026-11-27-layout-files-3a-build-notes.md
git commit -m "feat: a built floor is drawn, lit and ambled in"
```
