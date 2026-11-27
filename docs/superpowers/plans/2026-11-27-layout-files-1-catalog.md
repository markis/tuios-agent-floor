# Layout Files, Stage 1: The Furniture Catalog — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move the furniture table (`layout.Def`) into `assets/pack.toml` as a catalog, and make the painter draw a catalog piece by its traits, with no pixel changing.

**Architecture:** Package `art` parses `[furniture.<name>]` tables from the pack manifest into `art.Furniture` values and validates them. Package `layout` keeps its `FurnitureKind` enum but `Def` becomes a lookup into the bundled catalog. Package `paint` draws most fixtures through one trait-driven function and a registry of built-in painters. Today's kind enums stay; stage 2 retires the ones outside `layout`.

**Tech Stack:** Go 1.27, `github.com/BurntSushi/toml`, the repo's `art`, `layout` and `paint` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md` (section "Stage 1: the furniture catalog"). This is the first of four plans, one per stage of the spec. Stages 2 to 4 get their own plans once this one lands.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`; it skips the scratch-daemon test.
- pixoffice (`/home/markis/src/pixoffice`) is untouched.
- **No pixel changes.** `go test -short ./internal/scene/...` passes after every task, including the reference-image tests in `internal/scene/engine_test.go`, with no change to any file in `internal/refimg/testdata`.
- No existing test is deleted or weakened, except a test that asserts the Go table's literal values, which is changed to assert the same values from the catalog.
- The catalog is the one place a footprint, a seat offset or a dwell time is written. After Task 3, no Go file restates a number the catalog holds.
- Determinism: nothing in this stage reads time or a global RNG.
- Work on branch `layout-files`. Commit after each task with the message the task gives.

## Review Focus

These are the conditions the spec implies that are most likely to bite. Each has a test in the task that owns the code.

1. A catalog entry with an unknown key or trait (a typo such as `trait = ["lopp"]`): the pack fails to load and the error names the entry and the bad word. (Task 1)
2. A catalog entry whose `sprite` names no animation in the pack, or whose `painter` names no built-in painter: load fails for the sprite (Task 1); a test fails for the painter (Task 6).
3. A footprint larger than its visual on either axis, which would break `GroundAlign.Offset`: load fails and names the entry. (Task 1)
4. A `FurnitureKind` with no catalog entry, or an entry no kind maps to that isn't a painter-only piece: a test lists them. (Task 2)
5. A piece an agent occupies (`occupies = true`) declared without a dwell window, which would make it a seat nobody ever visits: load fails. (Task 1)

---

## File Structure

- Create `internal/scene/art/furniture.go`: the `Furniture` type, the trait list, parsing and validation of `[furniture.*]`.
- Create `internal/scene/art/furniture_test.go`.
- Modify `internal/scene/art/pack.go`: `manifest` gains `Furniture`; `loadPack` builds the catalog; `Pack` exposes it.
- Modify `assets/pack.toml`: the `[furniture.*]` tables.
- Create `internal/scene/layout/catalog.go`: the `FurnitureKind` to catalog-name map and the conversion from `art.Furniture` to `FurnitureDef`.
- Create `internal/scene/layout/catalog_test.go`.
- Modify `internal/scene/layout/decor.go`: `Def` and `RepelsPlants` become lookups; the helper constructors and the switch go.
- Modify `internal/scene/layout/decor_place.go`, `internal/scene/layout/rooms.go`: seat and stand offsets from the catalog.
- Modify `internal/scene/layout/fixtures.go`: each `Fixture` names its catalog piece.
- Create `internal/scene/paint/piece.go`: trait-driven painting and the painter registry.
- Create `internal/scene/paint/piece_test.go`.
- Modify `internal/scene/paint/fixtures.go`: route kinds through `paintPiece`.
- Create trait cross-check tests in `internal/scene/chitchat`, `internal/scene/figure`, `internal/scene/walk`.

---

### Task 1: Parse and validate the catalog

**Files:**
- Create: `internal/scene/art/furniture.go`, `internal/scene/art/furniture_test.go`
- Modify: `internal/scene/art/pack.go` (`manifest` at line 47, `Pack` at line 86, `loadPack` at line 166)

**Interfaces:**
- Consumes: `art.Facing`, `loadPack(src string, read func(string) (string, error)) (*Pack, error)`, `parseKey` for animation names.
- Produces:

```go
// Trait is one behaviour a catalog piece opts into.
type Trait string

const (
	TraitLoop       Trait = "loop"
	TraitBusy       Trait = "busy"
	TraitSteam      Trait = "steam"
	TraitCoffee     Trait = "coffee"
	TraitDesk       Trait = "desk"
	TraitLight      Trait = "light"
	TraitFlipBack   Trait = "flip_back"
	TraitArea       Trait = "area"
	TraitPlantRepel Trait = "plant_repel"
)

// Pose is how an occupant shows: "sit", "side", "stand", "hold_coffee", or "" for none.
type Pose string
// Chat is how a spot takes part in chitchat: "solo", "group", "none".
type Chat string

// Seat is one place an agent rests at a piece.
type Seat struct {
	DX, DY int    // offset from the piece's anchor
	Facing Facing // the occupant's facing when the piece faces South
}

// Furniture is one [furniture.<name>] entry.
type Furniture struct {
	Name         string
	Sprite       string      // an [animations] name, or ""
	Painter      string      // a built-in painter's name, or ""
	Visual       image.Point // w, h
	Footprint    image.Point // w, h; meaningful where HasFootprint
	HasFootprint bool
	Pad          int
	GroundX      string // "start", "center", "end"
	GroundY      string
	Pivot        string // "center", "top_left"
	Occupies     bool
	Exclusive    bool
	DwellMS      [2]int // base, range; {0,0} is decor
	Approach     string // a subset of "NSEW", in that order
	Pose         Pose
	Chat         Chat
	Seats        []Seat
	Traits       []Trait
}

func (f *Furniture) Has(t Trait) bool
func (k *Pack) Furniture(name string) (*Furniture, bool)
func (k *Pack) FurnitureNames() []string // sorted
// BundledFurniture is the embedded pack's catalog, parsed once. It panics on a
// bad embedded manifest, which the package's tests rule out.
func BundledFurniture() map[string]*Furniture
```

TOML keys, all lower snake case: `sprite`, `painter`, `visual = [w, h]`, `footprint = [w, h]`, `pad`, `ground = ["center", "end"]` (x then y), `pivot`, `occupies`, `exclusive`, `dwell_ms = [base, range]`, `approach = "NEW"`, `pose`, `chat`, `seats = [{dx = -6, dy = 0, facing = "north"}]`, `traits = ["loop"]`. Defaults: `pad = 1` (today's `tightPadPx`), `ground = ["center", "end"]`, `pivot = "center"`, `approach = "NSEW"`, `chat = "none"`, no footprint.

- [ ] **Step 1: Write the failing tests** in `furniture_test.go`. Each loads a manifest through a helper `catalogOf(t, tomlText) (map[string]*Furniture, error)` that calls the new parser directly with a fixed set of animation names `{"printer", "plant"}`.

```go
func TestAnEntryParsesWithItsDefaults(t *testing.T) {
	c, err := catalogOf(t, `
[furniture.plant]
sprite = "plant"
visual = [6, 7]
footprint = [6, 3]
traits = ["loop"]`)
	// err == nil
	// f := c["plant"]: Sprite "plant", Visual (6,7), Footprint (6,3), HasFootprint,
	// Pad 1, GroundX "center", GroundY "end", Pivot "center", Approach "NSEW",
	// Chat "none", DwellMS {0,0}, f.Has(TraitLoop), !f.Has(TraitBusy)
}

func TestWhatIsWrongWithAnEntryNamesIt(t *testing.T) {
	// table of {toml, wantSubstrings}; every error contains "furniture.<name>"
	// unknown trait "lopp"            -> contains "lopp"
	// unknown key  `colour = 1`       -> contains "colour"
	// sprite = "nope"                 -> contains "nope"
	// both sprite and painter set     -> contains "sprite" and "painter"
	// visual missing                  -> contains "visual"
	// footprint = [9, 3], visual [6,7]-> contains "footprint"
	// occupies = true, no dwell_ms    -> contains "dwell_ms"
	// approach = "NX"                 -> contains "approach"
	// pose = "lying"                  -> contains "pose"
	// chat = "loud"                   -> contains "chat"
	// ground = ["middle", "end"]      -> contains "ground"
	// pivot = "corner"                -> contains "pivot"
	// dwell_ms = [-1, 0]              -> contains "dwell_ms"
	// pad = -1                        -> contains "pad"
	// seats = [{dx=0,dy=0,facing="up"}] -> contains "facing"
}

func TestThePackCarriesItsCatalog(t *testing.T) {
	// LoadBundled(); FurnitureNames() is sorted; Furniture("no_such") is (nil, false);
	// BundledFurniture() holds the same names.
}
```

A pantry-like entry is legal and gets its own passing case: `visual = [0, 0]`, no footprint, `dwell_ms = [10000, 8000]`.

- [ ] **Step 2: Run them and see them fail**

Run: `go test -short ./internal/scene/art/ -run 'Entry|Catalog|WrongWithAnEntry'`
Expected: FAIL to compile, `catalogOf` and `Furniture` undefined.

- [ ] **Step 3: Implement the parser in `furniture.go`.** `manifest` gains `Furniture map[string]toml.Primitive` so unknown keys can be found with `toml.MetaData.Undecoded` per entry, or decode each entry into a struct and check `md.Undecoded()` after the whole decode; either way an unknown key is an error naming it. Entries are validated in name order, so the same bad entry is reported first on every load. Errors are sentinel `errors.New` values wrapped with `fmt.Errorf("[furniture.%s] ...: %w", ...)`, in the style of `pack.go:24-41`. `loadPack` builds the catalog after `buildPieces`, so a `sprite` is checked against the animations loaded. `BundledFurniture` uses `sync.OnceValue` over `LoadBundled`.

- [ ] **Step 4: Run the package's tests**

Run: `go test -short ./internal/scene/art/`
Expected: PASS. `TestThePackCarriesItsCatalog` passes with an empty catalog.

- [ ] **Step 5: Lint and commit**

Run: `golangci-lint run ./...` — expected: 0 issues.

```bash
git add internal/scene/art
git commit -m "feat: the pack carries a furniture catalog"
```

---

### Task 2: Write the catalog, held to the Go table

**Files:**
- Modify: `assets/pack.toml` (a new section after the animations, headed by a comment naming `internal/scene/art/furniture.go` as the reader)
- Create: `internal/scene/layout/catalog.go`, `internal/scene/layout/catalog_test.go`

**Interfaces:**
- Consumes: `art.BundledFurniture()`, `art.Furniture`, `layout.Def(kind) FurnitureDef`, `layout.RepelsPlants(kind) bool`.
- Produces:

```go
// CatalogName is the catalog entry of kind.
func CatalogName(kind FurnitureKind) string
// defOf is the FurnitureDef entry f describes.
func defOf(f *art.Furniture) FurnitureDef
```

The kind-to-name map, in `catalog.go`:

| Kind | Entry | Kind | Entry |
|---|---|---|---|
| `Couch` | `couch_seat` | `Bookshelf` | `bookshelf` |
| `Pantry` | `pantry_counter` | `BulletinBoard` | `bulletin_board` |
| `PhoneBooth` | `phone_booth` | `ExitSign` | `exit_sign` |
| `StandingDesk` | `standing_desk` | `MeetingScreen` | `meeting_screen` |
| `VendingMachine` | `vending_machine` | `MeetingSofaBody` | `meeting_sofa` |
| `Printer` | `printer` | `MeetingTable` | `meeting_table` |
| `MeetingSofa` | `meeting_sofa_seat` | `FloorLamp` | `floor_lamp` |
| `MeetingChair` | `meeting_chair` | `LoungeSideTable` | `side_table` |
| `PlantFicus` | `plant` | `KitchenIsland` | `kitchen_island` |
| `PlantTall` | `plant_tall` | `IslandStand` | `island_stand` |
| `PlantFlower` | `plant_flower` | `SnackShelf` | `snack_shelf` |
| `PlantSucculent` | `plant_succulent` | `Desk` | `desk` |
| `Whiteboard` | `whiteboard` | `FishTank` | `fish_tank` |
| `Tv` | `tv_stand` | `DeskChair` | `desk_chair` |
| | | `FilingCabinet` | `filing_cabinet` |

Every entry's `visual`, `footprint`, `pad`, `ground`, `occupies`, `exclusive`, `dwell_ms` and `approach` are copied from that kind's row of `Def` (`internal/scene/layout/decor.go:359-440`), with the named sets written out: `ApproachAll` is `"NSEW"`, `DeskApproach` and `barApproach` are `"NEW"`, `seatApproach` is `"SEW"`. Kinds for which `RepelsPlants` is true get the `plant_repel` trait. `sprite` is the kind's animation where it has one (`PlantKind.Piece`, `PodDecor.Piece`, `WallDecor.Piece` and `Scene.Fixtures` say which); the seat and stand kinds (`couch_seat`, `meeting_sofa_seat`, `island_stand`, `meeting_chair`) and `pantry_counter` name none in this task.

- [ ] **Step 1: Write the failing tests** in `catalog_test.go`.

```go
func TestEveryKindHasItsCatalogEntry(t *testing.T) {
	// for kind := range FurnitureKindCount: art.BundledFurniture()[CatalogName(kind)] exists;
	// no two kinds share a name.
}

func TestTheCatalogSaysWhatTheTableSays(t *testing.T) {
	// for kind := range FurnitureKindCount:
	//   defOf(entry) == Def(kind)                          (struct equality)
	//   entry.Has(art.TraitPlantRepel) == RepelsPlants(kind)
}
```

- [ ] **Step 2: Run them and see them fail**

Run: `go test -short ./internal/scene/layout/ -run 'Catalog'`
Expected: FAIL, `CatalogName` undefined.

- [ ] **Step 3: Write `catalog.go` and the 29 entries in `pack.toml`.** `defOf` maps `"start"`, `"center"`, `"end"` to `GroundStart`, `GroundCenter`, `GroundEnd`, and the approach string to `ApproachSides`.

- [ ] **Step 4: Run the tests**

Run: `go test -short ./internal/scene/art/ ./internal/scene/layout/`
Expected: PASS.

- [ ] **Step 5: Lint and commit**

```bash
git add assets/pack.toml internal/scene/layout/catalog.go internal/scene/layout/catalog_test.go
git commit -m "feat: the furniture table, written out in the pack"
```

---

### Task 3: `Def` reads the catalog

**Files:**
- Modify: `internal/scene/layout/decor.go` (lines 294-440: `RepelsPlants`, `decorRow`, `overhang`, `hung`, `destination`, `Def`)
- Modify: `internal/scene/layout/catalog_test.go`
- Modify: any layout test that asserted a literal the switch held, to read the same value from `Def`.

**Interfaces:**
- Consumes: `CatalogName`, `defOf` from Task 2.
- Produces: unchanged signatures `Def(kind FurnitureKind) FurnitureDef` and `RepelsPlants(kind FurnitureKind) bool`, now lookups. An unknown kind still panics with `"layout: unknown furniture kind"`.

- [ ] **Step 1: Freeze the table in the test.** Before touching `decor.go`, change `TestTheCatalogSaysWhatTheTableSays` to compare against `legacyDefs`, a `[FurnitureKindCount]FurnitureDef` literal in the test file holding today's 29 rows as plain struct literals with numbers (no call into `Def`), and `legacyRepels`, a `[FurnitureKindCount]bool`. Add:

```go
func TestDefIsTheCatalogs(t *testing.T) {
	// for kind := range FurnitureKindCount: Def(kind) == legacyDefs[kind]
	//   and RepelsPlants(kind) == legacyRepels[kind]
}
```

Run: `go test -short ./internal/scene/layout/ -run 'Catalog|DefIs'` — expected: PASS, against the old switch. This proves the frozen copy is right before the switch goes.

- [ ] **Step 2: Replace the bodies.** `Def` and `RepelsPlants` look the kind up in a package-level table built once from `art.BundledFurniture()` (`layout` already imports `art`). Delete the switch and the four constructors. `DeskGroundW`, `DeskGroundH` and `minLayoutW`/`minLayoutH` are package-level initialisers that call `Def`; the table must be built by a function they can call during initialisation (a `sync.OnceValue`, not an `init` that might run after them).

- [ ] **Step 3: Run everything under the scene**

Run: `go test -short ./internal/scene/...`
Expected: PASS, the reference-image tests included, with `git status --short internal/refimg` empty.

- [ ] **Step 4: Lint and commit**

```bash
git add internal/scene/layout
git commit -m "refactor: the furniture table is read from the pack"
```

---

### Task 4: Seats and stands come from the catalog

**Files:**
- Modify: `assets/pack.toml` (`meeting_sofa`, `kitchen_island`)
- Modify: `internal/scene/layout/decor_place.go:14` (`seatDX`), `internal/scene/layout/rooms.go:353-384` (`placeKitchenIsland`'s stand offsets), `internal/scene/layout/catalog.go`
- Test: `internal/scene/layout/catalog_test.go`

**Interfaces:**
- Consumes: `art.Furniture.Seats`.
- Produces: `func seatsOf(kind FurnitureKind) []art.Seat` in `catalog.go`. `seatDX` stays a `[3]int` so its callers don't change, built from `seatsOf(MeetingSofaBody)`.

Catalog values: `meeting_sofa` gets `seats` at `dx` -6, 0, 6, `dy` 0, facing `"south"`. `kitchen_island` gets four: `{dx = -13, facing = "east"}`, `{dx = 13, facing = "west"}`, `{dx = -5, facing = "south"}`, `{dx = 5, facing = "south"}` — today's `standDX = 20/2 + 2 + 1` and `barDX = 20/4`. Neither body entry gains a `dwell_ms`: the dwell stays on the seat kinds (`couch_seat`, `island_stand`), so `TestDefIsTheCatalogs` still passes. A body's `seats` carry offsets and facings only.

- [ ] **Step 1: Write the failing test**

```go
func TestTheSeatsAreTheCatalogs(t *testing.T) {
	// seatDX == [3]int{-6, 0, 6}
	// placeKitchenIsland(Bounds{0, 40, 60, 60}, largeCounter): its 4 stands sit at
	//   island.X-13 East, island.X+13 West, island.X-5 South, island.X+5 South, on island.Y
	// with the catalog's kitchen_island seats edited in a copy to dx 99: the test's
	//   own helper shows seatsOf reads the catalog, not a constant
}
```

The third assertion is written as: `seatsOf(KitchenIsland)` equals `art.BundledFurniture()["kitchen_island"].Seats`.

- [ ] **Step 2: Run it and see it fail** — `go test -short ./internal/scene/layout/ -run SeatsAre` — FAIL, `seatsOf` undefined.

- [ ] **Step 3: Implement.** `placeKitchenIsland`'s x-clamps price the stand extent from the widest `|dx|` among the east and west seats, so the numbers aren't restated.

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS, reference images included.

- [ ] **Step 5: Lint and commit**

```bash
git add assets/pack.toml internal/scene/layout
git commit -m "refactor: seat and stand offsets are read from the pack"
```

---

### Task 5: Declare the traits, pinned to today's switches

This task changes no behaviour. It writes each piece's `pose`, `chat` and traits into the catalog and adds tests that fail if the catalog and today's switches disagree. Stage 2 then replaces the switches with reads.

**Files:**
- Modify: `assets/pack.toml`
- Create: `internal/scene/chitchat/catalog_test.go`, `internal/scene/figure/catalog_test.go`, `internal/scene/walk/catalog_test.go`
- Modify: `internal/scene/paint/fixtures_test.go`

**Interfaces:**
- Consumes: `layout.WaypointKinds`, `WaypointKind.Kind()`, `layout.CatalogName`, `art.BundledFurniture()`.
- Produces: catalog data only.

Values, from today's code:

| Entry | `chat` (`chitchat.go:136`) | `pose` (`figure/seat.go:66`) | traits |
|---|---|---|---|
| `couch_seat` | group | sit | |
| `island_stand` | group | stand | |
| `pantry_counter` | solo | hold_coffee | `coffee`, `steam` |
| `vending_machine`, `printer` | solo | stand | `busy` |
| `snack_shelf` | solo | stand | |
| `meeting_sofa_seat` | solo | sit | |
| `meeting_chair` | solo | side | |
| `phone_booth`, `standing_desk` | none | stand | `loop` |
| `plant`, `plant_tall`, `plant_flower`, `plant_succulent`, `whiteboard`, `tv_stand` | none | | `loop` |
| `desk` | none | | `desk`, `light` |
| `floor_lamp` | none | | `light` |
| `meeting_sofa` | none | | `flip_back` |

`loop` goes on every piece `paintFixture` draws with `loopingFrame` (`paint/fixtures.go:56`): the plants and the aisle decor (`layout.PodDecors`).

- [ ] **Step 1: Write the failing tests.**

```go
// chitchat/catalog_test.go
func TestTheCatalogsChatIsTheClass(t *testing.T) {
	// for k := range layout.WaypointKinds: entry := catalog[layout.CatalogName(k.Kind())]
	//   classOf(k) == group  <=> entry.Chat == "group"
	//   classOf(k) == solo   <=> entry.Chat == "solo"
	//   classOf(k) == notSocial <=> entry.Chat == "none"
}

// figure/catalog_test.go
func TestTheCatalogsPoseIsTheSeats(t *testing.T) {
	// for k := range layout.WaypointKinds, s := seat{kind: k, facing: art.South}:
	//   piece, _ := s.spriteFor(art.Seated)
	//   piece == art.Seated        <=> entry.Pose == "sit"
	//   piece == art.SideSeated    <=> entry.Pose == "side"
	//   piece == art.HoldingCoffee <=> entry.Pose == "hold_coffee"
	//   piece == art.Standing      <=> entry.Pose == "stand"
}

// walk/catalog_test.go
func TestTheCatalogsCoffeeIsThePantrys(t *testing.T) {
	// for k := range layout.WaypointKinds:
	//   target{named: true, kind: k}.carriesCoffee() == entry.Has(art.TraitCoffee)
}

// paint/fixtures_test.go
func TestTheCatalogsLoopsAndBusyLoops(t *testing.T) {
	// every layout.PodDecors and plant kind's entry Has(TraitLoop)
	// vending_machine and printer Has(TraitBusy); pantry_counter Has(TraitSteam);
	// no other entry Has(TraitBusy) or Has(TraitSteam)
}
```

- [ ] **Step 2: Run them and see them fail** — `go test -short ./internal/scene/chitchat/ ./internal/scene/figure/ ./internal/scene/walk/ ./internal/scene/paint/ -run Catalog` — FAIL on the undeclared values.

- [ ] **Step 3: Write the values into `pack.toml`.**

- [ ] **Step 4: Run** `go test -short ./internal/scene/...` — PASS.

- [ ] **Step 5: Lint and commit**

```bash
git add assets/pack.toml internal/scene
git commit -m "feat: the catalog says how each piece is sat at, chatted at and drawn"
```

---

### Task 6: The painter draws a catalog piece by its traits

**Files:**
- Create: `internal/scene/paint/piece.go`, `internal/scene/paint/piece_test.go`
- Modify: `internal/scene/paint/fixtures.go:43-103` (`paintFixture`), `internal/scene/layout/fixtures.go` (`Fixture`, `Scene.Fixtures`)
- Modify: `assets/pack.toml` (painter entries)

**Interfaces:**
- Consumes: `art.Furniture`, the paint functions in `internal/scene/paint/furniture.go`, `loopingFrame`, `applianceFrame`, `paintSteam`, `steamSpout`, `blitCentred`, `blitCentredFlipped`.
- Produces:

```go
// layout.Fixture gains:
//   Furniture string // its catalog entry; "" for a fixture the engine owns
//   Flipped   bool   // drawn mirrored top to bottom: a seat we see the back of

// painter draws a painter-backed piece.
type painter func(ctx *Context, buf *pix.Buffer, f *layout.Fixture)

// painters is every built-in painter, by its catalog name.
var painters map[string]painter

// paintPiece draws f, a fixture of catalog entry e, by e's art and traits.
func paintPiece(ctx *Context, buf *pix.Buffer, e *art.Furniture, f *layout.Fixture)
```

`paintPiece`'s order, which the traits decide:
1. `e.Painter != ""`: call `painters[e.Painter]`.
2. `e.Has(TraitBusy)`: `applianceFrame` with `ctx.Busy[f.Waypoint]`, recoloured with `art.ApplianceOverrides`.
3. `e.Has(TraitLoop)`: `loopingFrame`. Otherwise frame 0.
4. Blit by `f.Pivot`: `blitCentred` or `art.Blit` at `f.TopLeft()`; `blitCentredFlipped` where `f.Flipped`.
5. `e.Has(TraitSteam)`: `paintSteam` at `steamSpout(f)`.

Painter entries added to `pack.toml`, each with `painter` and `visual`: `area_rug` (`area`), `doormat` (`area`), `runner` (`area`), `side_table` (already an entry: gains `painter`), `kitchen_island` (gains `painter`), `fish_tank` (gains `painter`), `meeting_chair` (gains `painter`), `water_cooler`, `trash_bin`, `coat_rack`, `notice_board`. An `area` piece's `visual` is `[0, 0]`: its box is the fixture's. The existing entries keep their numbers, so `TestDefIsTheCatalogs` still passes.

`Scene.Fixtures` sets `Furniture` on every fixture but the door, the neon sign and the clock, and sets `Flipped` where `paintFixture` flips today (a sofa with `FacesAway`, the lounge couch). The pantry counter's entry is `pantry_counter` with its sprite chosen by `PantryCounterPiece`, so `Fixture.Piece` still says which art; `paintPiece` draws `f.Piece` when the entry names no sprite.

`paintFixture` keeps cases only for `FixtureDesk` (`paintDesk`), `FixtureDoor`, `FixtureNeonSign` and `FixtureClock`. Every other kind goes to `paintPiece`.

- [ ] **Step 1: Write the failing tests** in `piece_test.go`.

```go
func TestEveryPainterTheCatalogNamesIsBuiltIn(t *testing.T) {
	// for every entry with Painter != "": painters[entry.Painter] != nil
	// for every name in painters: some entry names it
}

func TestEveryFixtureButTheEnginesNamesItsPiece(t *testing.T) {
	// s := layout.Compute(layout.Full(226, 150), nil, layout.FloorSeed(i)) for i in 0..4
	// for each f in s.Fixtures(): f.Kind is Door, NeonSign or Clock  <=>  f.Furniture == ""
	//   and a non-empty f.Furniture is in the catalog
}

func TestAPieceIsDrawnAsItsKindWasDrawn(t *testing.T) {
	// for floor seeds 0..4 at 226x150 and 100x80: paint every fixture twice into two
	// buffers of the scene's size, once with legacyPaintFixture (today's paintFixture,
	// copied into this test file under that name before it is changed) and once with
	// the new paintFixture; the buffers are equal pixel for pixel.
	// Run with a beat where an appliance is busy (ctx.Busy all true) and one where none is.
}
```

- [ ] **Step 2: Run them and see them fail** — `go test -short ./internal/scene/paint/ -run 'Painter|NamesItsPiece|DrawnAs'` — FAIL, `painters` undefined.

- [ ] **Step 3: Implement** `piece.go`, the `Fixture` fields, and the slimmer `paintFixture`.

- [ ] **Step 4: Run everything**

Run: `go test -short ./...`
Expected: PASS. `git status --short internal/refimg` is empty.

- [ ] **Step 5: Lint and commit**

Run: `golangci-lint run ./...` — 0 issues.

```bash
git add assets/pack.toml internal/scene
git commit -m "refactor: the painter draws a piece by what the catalog says of it"
```

---

### Task 7: Close the stage

**Files:**
- Modify: `README.md` (one paragraph under the config section: furniture is described in `assets/pack.toml` under `[furniture.*]`)
- Create: `docs/superpowers/plans/2026-11-27-layout-files-1-catalog-notes.md`

- [ ] **Step 1: Check the single source of truth.** Run:

```bash
grep -rn 'DwellWindow{[0-9]' internal --include='*.go' | grep -v _test.go
grep -rn 'case Couch:\|case Printer:' internal/scene/layout --include='*.go' | grep -v _test.go
```

Expected: the first prints nothing. The second prints only switches that map a kind to something other than a catalog number (`SeatedFootCell`, `WaypointKind.Kind`).

- [ ] **Step 2: Run the whole suite and the linter**

Run: `go test -short ./... && golangci-lint run ./... && go build -o bin/tuios-office ./cmd/tuios-office`
Expected: all pass, 0 issues, the binary builds.

- [ ] **Step 3: Write the notes file**: what stage 2 needs to know. List every place that still switches on `WaypointKind`, `FurnitureKind` or `FixtureKind` outside `layout`, with `file:line`, and anything in the catalog's shape that turned out awkward.

- [ ] **Step 4: Commit**

```bash
git add README.md docs/superpowers/plans/2026-11-27-layout-files-1-catalog-notes.md
git commit -m "docs: furniture is described in the pack"
```
