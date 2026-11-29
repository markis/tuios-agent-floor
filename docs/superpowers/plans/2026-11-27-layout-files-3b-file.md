# Layout Files, Stage 3B: The Layout File — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `.layout` text file, built into the binary, describes an office; `layout = "name"` in the config or `--layout NAME` puts it on every floor; one new plain layout ships with it.

**Architecture:** A new package, `internal/scene/blueprint`, parses a `.layout` file into a `File`, and resolves a `File` at one pane size into a `layout.Floor` by stretching and tiling its grids. `layout.Build` (stage 3A) turns the `Floor` into a `Scene`. One entry point, `blueprint.Scene(name, viewport, floor, maxDesks)`, gives the engine today's office for the empty name and a file's office for any other. Today's office is untouched.

**Tech Stack:** Go 1.27, the repo's `art`, `layout`, `rng` packages, `embed`. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, section "Stage 3: the layout file". This is the second part of stage 3. What `Floor`, `Check` and `Build` take and enforce is written out in `docs/superpowers/plans/2026-11-27-layout-files-3a-build-notes.md`; read it before any task.

What this plan leaves to stage 4, because it exists to match today's office: partial tiles, span minimums and maximums, percent splits between panels, and every placement feature (`at x%`, `beside`, `slide`, `pick`, `scatter`, `alt`). A layout in this plan is a plain one: fixed, stretch and whole-tile marks only.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- The earlier office is untouched.
- **Today's office does not change.** With no layout chosen, every floor is `layout.Compute`'s. After every task: `go test -short ./...` passes, nothing under `internal/refimg/testdata` changes, and both golden files under `internal/scene/layout/testdata` are unchanged except where Task 1 adds lines. Never run a test with `-update` except where a task says to.
- **A layout file can't crash the office.** Parsing returns an error naming the line. Resolving and building return an error; a size a layout doesn't fit falls back or reports "too small". No input makes any of it panic or hang.
- Bundled layout files are loaded by a test, so a broken one fails `go test`.
- Determinism: a file at a pane size gives the same floor every time. Nothing reads time or a global RNG.
- Speed: resolving and building one floor of a file layout takes no longer than `Compute` does at the same size (about 0.5 ms at 226x148). A test measures both.
- `TestNothingOutsideLayoutReadsTodaysOffice` keeps passing.
- Owner's rulings: a piece that never chats stays out of a gathering area's group; layouts are built in only (no directory under `~/.config`); the north wall is the engine's.
- Work on branch `layout-files-3`. Commit after each task with the message the task gives.
- An untracked `.config/` directory at the repo root is not part of this work. Leave it alone and out of every commit.

## The format

A `.layout` file is UTF-8 text. `#` to the end of a line is a comment. Blank lines are skipped outside grids. A directive starts with `@`.

```
@layout open-floor

@legend
  .  floor
  x  blocked
  D  desk south
  d  desk north
  C  lounge_couch north
  p  printer
  v  vending_machine
  P  plant optional 1
  B  bookshelf wall
  a  region lounge gather wander 3
  f  region work wander 2
  l  region lane
  r  finish runner

@lane lane
@wall lounge east door 50

@panel main
@cols  ====2222tttttttttttt2222====
@layer regions
=  aaaaaaaaffffffffffffffffffff
2  aaaaaaaaffffffffffffffffffff
t  aaaaaaaaffffffffffffffffffff
=  llllllllllllllllllllllllllll
@layer regions
=  ............................
2  ............................
t  ............................
=  rrrrrrrrrrrrrrrrrrrrrrrrrrrr
@layer furniture
=  ..B.........................
2  ...C...P....................
t  ..........D...D.............
=  ....p...........v...........
```

(The example shows the shape; a real file's grids are as large as the office it draws.)

- **`@layout <name>`**: lowercase letters, digits and `-`. It equals the file's name without `.layout`.
- **`@legend`**: one indented line a character. The meanings:
  - `floor`: walkable floor, and "nothing here" on a furniture or second regions layer.
  - `blocked`: floor nobody walks on.
  - `<entry> [north|south|east|west] [optional <rank>] [wall]`: a catalog piece. The facing defaults to `south`. `wall` hangs it on the north wall: it is written in the grid's first row and only its column counts. An entry with the `desk` trait is a desk and takes only `north` or `south`.
  - `region <name> [gather] [wander <share>]`: a named box.
  - `finish <entry>`: a flat area drawn by an entry with the `area` trait.
- **`@lane <region>`**: the region that is the lane. Required, once.
- **`@wall <region> <north|south|east|west> [door <percent>]`**: a walled edge.
- **`@fallback <layout>`**: the layout to use at a pane size this one doesn't fit. Optional, once.
- **`@panel <name>`**, then **`@cols <marks>`**, then one or more **`@layer regions`** and **`@layer furniture`** grids. Every grid row is `<mark><spaces><cells>`: the row's stretch mark, then the cells, one character a scene pixel. All of a panel's grids are the same size and carry the same row marks.
- **`@frame <columns|rows> <panel>:<weight> ...`**: how several panels share the floor, side by side or stacked, in the order written. A file with one panel needs none. Panels do not nest.

**Stretch marks.** `=` is fixed. A digit `1` to `9` is a stretch mark with that weight. `t` is a tile mark; a maximal run of `t` is one tile. Each axis of each panel has at least one stretch mark.

**How a panel fills its box.** Its drawn size is its smallest. With `E` extra pixels on an axis:
1. Tiles take whole copies: going round the tiles in order, each takes one more copy while a copy still fits in what is left of `E`.
2. What is left goes to the stretch marks by weight: each gets `floor(left * weight / total)`, and the pixels still left over go one each to the stretch marks in order.
3. A fixed column appears once; a stretch column appears `1 + its share` times; a tile's columns appear once a copy, copies side by side.

**What repeats.** Region and finish cells repeat with their column or row, so a box grows. A piece or desk anchored in a stretch column or row stays in its first copy. One anchored in a tile is copied with every copy of the tile.

**How panels share the floor.** Along the frame's axis each panel gets its drawn size plus a share of the extra by weight, as stretch marks share (rule 2). Across it, each panel gets the whole floor. A file with one panel gets the whole floor.

**What a grid cell is.** Column 0 of the first panel is the floor's first column (`Inner.X`) and row 0 is the floor's first row (the top margin). A piece's anchor cell is where its pivot stands. A region is the box of all the cells with its character, in one panel or across panels; it must come out a rectangle with no hole.

**Order.** Desks are numbered by resolved position, top to bottom then left to right. Pieces are ordered by the order of the furniture layers, then top to bottom, then left to right. Regions and walls keep the legend's and the file's order.

## Review Focus

1. A pane smaller than a layout's drawn size, or one where `Build` finds the office sealed: the floor uses the fallback layout; with none, it reports "too small" as a pane under `MinSize` does today. Never a panic, never a half-drawn floor. (Tasks 3, 5)
2. A region whose cells don't form one rectangle, at the drawn size or after stretching across panels: a load error naming the region. (Tasks 2, 3)
3. A name in the config or the flag that no layout has: a warning and today's office for the config, an error for the flag, as `theme` behaves. (Task 6)
4. A fallback that names itself, or a ring of fallbacks: a load error, not a hang. (Task 4)
5. A grid with a ragged row, an unknown character, a tab, or Windows line endings: a load error naming the line, or, for `\r\n`, a file that loads. (Task 2)

---

## File Structure

- Create `internal/scene/blueprint/`: `file.go` (the `File` type and its parts), `parse.go` (text to `File`), `resolve.go` (`File` at a pane size to `layout.Floor`), `bundled.go` (the embedded layouts and `Scene`), with a `_test.go` beside each and `testdata/` for small layout texts.
- Create `assets/layouts/open-floor.layout`; modify `assets/assets.go` to embed `layouts/*.layout`.
- Modify `internal/scene/layout/golden_test.go` and `testdata/floors.golden` (Task 1 only); `internal/scene/layout/floor.go` (one exported helper for the floor's box).
- Modify `internal/scene/engine.go`, `internal/scene/floor/capacity.go`, `internal/tui/office.go`: the layout's name.
- Modify `internal/config/config.go`, `cmd/tuios-agent-floor/main.go`, `cmd/snap/main.go`: `layout` and `--layout`.
- Create `docs/LAYOUTS.md`; modify `README.md`.

---

### Task 1: The golden record holds the reference sizes

**Files:**
- Modify: `internal/scene/layout/golden_test.go` (`goldenViewports`), `internal/scene/layout/testdata/floors.golden`

The reference images are 100x40, 168x59 and 226x75 cells with the footer's row, which are panes of 100x78, 168x116 and 226x148 pixels. The record has 168x116 but not the other two.

- [ ] **Step 1: Add `Full(100, 78)` and `Full(226, 148)` to `goldenViewports`**, at the end, so the existing lines keep their order. Add a test:

```go
func TestTheGoldenRecordHoldsTheReferenceSizes(t *testing.T) {
	// goldenViewports contains Full(100, 78), Full(168, 116) and Full(226, 148)
}
```

- [ ] **Step 2: Run the golden test** — it fails: 20 lines are missing.

- [ ] **Step 3: Regenerate once** — `go test -short ./internal/scene/layout/ -run 'TestTodaysFloorsAreTheGoldenOnes$' -update`. Then `git diff --stat` and `git diff internal/scene/layout/testdata/floors.golden | grep '^[-+][^-+]' | grep -c '^-'` must print 0: lines are only added. `floors-sweep.golden` is unchanged.

- [ ] **Step 4: Run** `go test -short ./internal/scene/layout/` — PASS. Lint. Commit:

```bash
git add internal/scene/layout/golden_test.go internal/scene/layout/testdata/floors.golden
git commit -m "test: the golden record holds the three reference sizes"
```

---

### Task 2: Reading a layout file

**Files:**
- Create: `internal/scene/blueprint/file.go`, `parse.go`, `parse_test.go`, `testdata/*.layout`

**Interfaces:**
- Consumes: `art.BundledFurniture()`, `art.Facing`, `art.TraitDesk`, `art.TraitArea`.
- Produces:

```go
package blueprint

// Mark is how one column or row of a panel fills a pane.
type Mark struct {
	Kind   MarkKind // Fixed, Stretch or Tile
	Weight int      // a stretch mark's 1..9; 0 otherwise
}
type MarkKind int
const (
	Fixed MarkKind = iota
	Stretch
	Tile
)

// Meaning is what a legend character stands for.
type Meaning struct {
	Kind     MeaningKind // Floor, Blocked, Piece, Region or Finish
	Entry    *art.Furniture // a Piece's or a Finish's catalog entry
	Facing   art.Facing     // a Piece's; South where the legend gives none
	Optional int            // a Piece's drop rank; 0 never drops
	OnWall   bool
	Desk     bool   // a Piece whose entry has the desk trait
	Region   string // a Region's name
	Gather   bool
	Wander   int
}

// Grid is one layer of a panel: Cells[row][col], each a legend character.
type Grid struct {
	Furniture bool // a furniture layer; false is a regions layer
	Cells     [][]rune
	Line      int // the file line of its first row, for errors
}

type Panel struct {
	Name   string
	Cols   []Mark
	Rows   []Mark
	Layers []Grid
}

type Wall struct {
	Region string
	Side   art.Facing
	Door   int  // a percent, where HasDoor
	HasDoor bool
}

type Frame struct {
	Rows   bool // stacked; false is side by side
	Panels []string
	Weights []int
}

// File is a parsed layout.
type File struct {
	Name     string
	Legend   map[rune]Meaning
	Lane     string
	Fallback string
	Walls    []Wall
	Panels   []Panel
	Frame    Frame // one panel, weight 1, where the file has no @frame
}

// LineError is a line of a layout file that is wrong.
type LineError struct {
	Line int // 1-based
	Err  error
}

// Parse reads a layout file's text. name is the file's name without its extension.
func Parse(name, src string) (*File, error)
```

What `Parse` refuses, each with the line it is on (the grid's first row for a whole-grid fault, the `@layout` line for a whole-file one):
- no `@layout`, or one that isn't `name`, or a name that isn't lowercase letters, digits and `-`;
- an unknown directive; a directive that may come once, twice (`@layout`, `@lane`, `@fallback`, `@frame`, `@legend`);
- a legend line that is not `<char> <meaning>`; a character given twice; a character that is a space, `#` or `@`; an entry the catalog doesn't have; a facing word it doesn't know; `optional` without a rank from 1 to 9; `wander` without a share from 1 to 1000; a `finish` entry without the `area` trait; a desk entry facing east or west, or marked `wall` or `optional`; two regions with one name;
- no `@lane`, or one naming no region of the legend; a `@wall` naming no region, an unknown side, a door not from 0 to 100;
- no panel; a panel with no `@cols`, no regions layer or no furniture layer; a `@cols` or row mark that is not `=`, `1`-`9` or `t`; an axis with no stretch mark;
- a grid row whose cell count isn't its panel's `@cols` count; grids of one panel with different row counts or different row marks; a tab anywhere in a grid; a cell character not in the legend;
- in a regions layer: a piece character. In a furniture layer: a region, finish or blocked character;
- a `wall` piece anywhere but a furniture layer's first row;
- a region whose cells, in the grids as drawn, are not one filled rectangle within each panel it appears in;
- a `@frame` naming a panel twice, a panel that doesn't exist, or leaving one out; a weight not from 1 to 9; more than one panel with no `@frame`;
- a file over 256 KiB, or one that is not valid UTF-8.

`\r\n` line endings are read as `\n`. Trailing spaces on a line are ignored outside a grid row's cells.

- [ ] **Step 1: Write the failing tests.** `testdata/plain.layout` is a small valid file (one panel about 40 by 20, the example above made whole). 

```go
func TestAPlainFileParses(t *testing.T) {
	// f, err := Parse("plain", read(t, "plain.layout")); err == nil
	// f.Name == "plain"; f.Lane == "lane"; one panel "main"; its Cols and Rows marks as written
	// (kinds and weights); 3 layers (regions, regions, furniture) of the same size
	// f.Legend['D'] is a Piece, Desk, Entry.Name "desk", Facing South
	// f.Legend['C']: Entry.Name "lounge_couch", Facing North
	// f.Legend['P']: Optional 1; f.Legend['B']: OnWall
	// f.Legend['a']: Region "lounge", Gather, Wander 3
	// f.Walls == [{lounge, East, 50, true}]; f.Frame == {false, ["main"], [1]}
}
func TestCRLFIsRead(t *testing.T) { /* the same text with \r\n parses to an equal File */ }

func TestWhatIsWrongWithAFileNamesItsLine(t *testing.T) {
	// a table: each row edits plain.layout's text (replace one line, or insert or delete one)
	// and gives the 1-based line and a substring the error must hold. One row for every bullet
	// of the list above. errors.As finds a *LineError with that Line.
}
func TestParseNeverPanics(t *testing.T) {
	// under recover: "", "@", "@layout", a 300 KiB file, invalid UTF-8, a grid of only marks,
	// and 500 seeded random edits of plain.layout (rng.NewStream; delete, duplicate or
	// scramble a line; flip a character). Any panic fails, naming the seed.
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/blueprint/` — FAIL, package has no `Parse`.

- [ ] **Step 3: Implement.** Sentinel errors wrapped in `LineError`, in the style of `art/format.go`.

- [ ] **Step 4: Run** `go test -short ./...` — PASS. Lint.

- [ ] **Step 5: Commit**

```bash
git add internal/scene/blueprint
git commit -m "feat: a layout file is read, and what is wrong with one names its line"
```

---

### Task 3: A file at a pane size

**Files:**
- Create: `internal/scene/blueprint/resolve.go`, `resolve_test.go`
- Modify: `internal/scene/layout/floor.go`

**Interfaces:**
- Consumes: `File`, `layout.Floor`, `layout.Placed`, `layout.Region`, `layout.WallEdge`, `layout.Finish`, `layout.HomeDesk`, `(*layout.Floor).Check`.
- Produces:

```go
// layout: the box a floor's pieces stand in on v (Inner below the top margin); false where v seats no office.
func FloorBox(v Viewport) (Bounds, bool)

// blueprint:
// MinSize is the smallest floor box f fits: each panel's drawn size, summed along the frame and the largest across it.
func (f *File) MinSize() layout.Size
// Resolve is f at v: every grid stretched and tiled to fill the floor's box, as a Floor.
// It returns an error where the box is smaller than MinSize, or where the stretched grids
// don't make a valid floor (a region that isn't a rectangle; whatever Floor.Check refuses).
func (f *File) Resolve(v layout.Viewport, maxDesks *int) (*layout.Floor, error)
```

`Resolve` follows "How a panel fills its box", "What repeats", "How panels share the floor", "What a grid cell is" and "Order" above, exactly. Then:
- a region's bounds are the box of all its cells across panels, in floor coordinates; if the cells don't fill that box, an error naming the region;
- a finish's box is found the same way, one `layout.Finish` per character;
- each blocked cell run becomes `layout.Blocked` boxes (maximal horizontal runs, then merged down where equal, so a block of cells is one box);
- walls become `layout.WallEdge`s in file order;
- `Floor.Lane` is the file's; `Floor.MaxDesks` is the argument;
- it ends by returning `floor.Check()`'s error, if any, wrapped with the layout's name and the pane size.

- [ ] **Step 1: Write the failing tests**, on `testdata/plain.layout` and on small files written in the test with a helper `layoutOf(t, text)`.

```go
func TestAFileAtItsDrawnSizeIsAsDrawn(t *testing.T) {
	// v := the viewport whose FloorBox is exactly plain's MinSize (a helper finds it by search)
	// fl, err := f.Resolve(v, nil): every piece's At is FloorBox origin + its drawn cell;
	// every region's Bounds is its drawn box; desks in row-major order
}
func TestStretchSharesTheExtraByWeight(t *testing.T) {
	// cols "=12=" with 7 extra: floor(7*1/3) = 2 and floor(7*2/3) = 4, and the one pixel left
	// over goes to the first stretch mark. So the '1' column is 1+3 = 4 wide, the '2' column
	// 1+4 = 5 wide, and each fixed column 1.
	// a piece anchored in the '2' column stays at that column's first copy
	// a region across the '2' column grows by its share
}
func TestTilesTakeWholeCopiesFirst(t *testing.T) {
	// cols "=tt1=" with 5 extra: the tile takes 2 more copies (4 px), the stretch mark 1
	// a desk anchored in the tile appears 3 times, 2 px apart; desks are numbered left to right
	// two tiles "=tt=ttt1": with 6 extra they take turns: first +1 copy (2), second +1 (3), then
	// the first's next copy (2) doesn't fit the 1 left: stretch gets 1
}
func TestRowsStretchAsColumnsDo(t *testing.T) { /* the same two tests turned on their side */ }
func TestPanelsShareTheFloor(t *testing.T) {
	// @frame columns west:1 main:3, panels 10 and 20 wide, floor 50 wide: west 10+5, main 20+15
	// a region drawn across both panels' full height comes out one rectangle
	// a region in west rows 0-4 and main rows 0-6 is not a rectangle: an error naming it
	// @frame rows stacks them, each the floor's full width
}
func TestAPaneTooSmallIsAnError(t *testing.T) { /* one pixel under MinSize on either axis: an error holding both sizes */ }
func TestResolveGivesWhatBuildTakes(t *testing.T) {
	// for plain at every sweep viewport from its MinSize up (widths +7, heights +11, to 320x220):
	// Resolve succeeds and layout.Build(floor) succeeds; desk count never falls as the width grows
}
func TestResolveNeverPanics(t *testing.T) {
	// under recover, 300 seeded random valid-looking files (random marks, a legend of a few
	// catalog entries, random anchors) at 5 viewports each: Parse, then Resolve, then Build.
	// Any panic fails, naming the seed.
}
func TestResolveIsAsFastAsCompute(t *testing.T) {
	// at Full(226, 148): the median of 50 Resolve+Build of plain is no more than twice the
	// median of 50 Compute (twice, so a loaded CI machine doesn't flake); log both
}
```

- [ ] **Step 2: Run and see them fail.**

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run** `go test -short ./...` — PASS, both golden files unchanged. Lint.

- [ ] **Step 5: Commit**

```bash
git add internal/scene
git commit -m "feat: a layout file fills a pane by its stretch marks"
```

---

### Task 4: The built-in layouts, and one new one

**Files:**
- Create: `assets/layouts/open-floor.layout`, `internal/scene/blueprint/bundled.go`, `bundled_test.go`
- Modify: `assets/assets.go`

**Interfaces:**
- Produces:

```go
// assets: FS also holds layouts/*.layout.

// Names is the built-in layouts' names, sorted.
func Names() []string
// Named is the built-in layout called name.
func Named(name string) (*File, bool)
// Load parses every built-in layout and checks them together; it is called once, with the pack.
func Load() error
```

`Load` refuses: a file that doesn't parse; a fallback naming no layout; a fallback ring.

`open-floor` is the new layout. It is a plain open office, drawn to these requirements:
- one panel; it fits a pane as small as today's smallest office (`layout.MinSize()`), or names no fallback and is simply "too small" below its own size, which must be no larger than 100x78;
- desks in facing pairs in a tile, so a wider or taller pane seats more;
- a lounge under the windows with a `lounge_couch` facing north, a `floor_lamp` and a `side_table`, in a `gather` region;
- a lane along the south with a `printer`, a `vending_machine` and a `runner` finish;
- a `pantry_counter_small` against the west side with a `snack_shelf`, in a region with a wall and a door;
- a few plants, each `optional`;
- one wall piece, a `bookshelf`;
- three wander regions with different shares.

- [ ] **Step 1: Write the failing tests.**

```go
func TestEveryBuiltInLayoutLoads(t *testing.T) { /* Load() == nil; Names() holds "open-floor" */ }
func TestWhatIsWrongWithTheSetOfLayouts(t *testing.T) {
	// with an in-memory set (a seam: load(files map[string]string)):
	// a fallback naming "nope" -> error naming both; a -> b -> a -> error naming the ring
	// a layout falling back to itself -> error
}
func TestEveryBuiltInLayoutBuildsAtEverySize(t *testing.T) {
	// for each name, each sweep viewport (widths from 55 in steps of 7 to 320, heights from 45 in
	// steps of 11 to 220) and the three reference sizes:
	//   if the floor box holds the layout's MinSize: Resolve and Build succeed
	//   else: Resolve returns the too-small error
	// (a size where Build fails is a defect of the layout file: fix the file)
}
func TestTheOpenFloorIsAnOffice(t *testing.T) {
	// at Full(168, 116): at least 8 desks; a couch_seat group of 3; a printer, a vending machine,
	// a pantry counter and a snack shelf among the waypoints; 3 wander zones; a lamp;
	// at Full(300, 200) more desks than at Full(168, 116)
	// its MinSize fits inside FloorBox(Full(100, 78))
}
```

- [ ] **Step 2: Run and see them fail.**

- [ ] **Step 3: Write the layout file and `bundled.go`.**

- [ ] **Step 4: Run** `go test -short ./...` — PASS. Lint.

- [ ] **Step 5: Commit**

```bash
git add assets internal/scene/blueprint
git commit -m "feat: an open-floor layout, built in"
```

---

### Task 5: The office asks for a floor by its layout's name

**Files:**
- Modify: `internal/scene/blueprint/bundled.go`, `bundled_test.go`
- Modify: `internal/scene/engine.go` (`Input`, `layoutKey`, `layoutFor`), `internal/scene/floor/capacity.go` (`Capacities`, `Sweep`), `internal/tui/office.go` (the "too small" notice), and their tests

**Interfaces:**
- Produces:

```go
// Scene is the office of floor on v under the layout called name: today's office for "",
// and the built-in layout's for any other name. Where the layout doesn't fit v, or Build
// refuses it, the layout's fallback is tried, and its fallback in turn. False where none fits.
func Scene(name string, v layout.Viewport, floor int, maxDesks *int) (*layout.Scene, bool)
// MinSize is the smallest viewport the layout called name lays out on, with no insets:
// layout.MinSize() for "", and for a file the smallest of its own and its fallbacks'.
func MinSize(name string) layout.Size
```

`Scene` with a name no layout has returns false. `scene.Input` gains `Layout string`; the engine's cache key gains it, so two layouts never share a cached floor; `floor.Capacities` and `Sweep.Capacities` take the name. Every caller that called `layout.Compute` for a frame or a capacity calls `blueprint.Scene`. Nothing outside tests calls `layout.Compute` directly any more, except `blueprint`.

- [ ] **Step 1: Write the failing tests.**

```go
// blueprint
func TestTheEmptyNameIsTodaysOffice(t *testing.T) {
	// for floors 0..9 at Full(226, 148): Scene("", v, floor, nil) and layout.Compute(v, nil, FloorSeed(floor))
	// agree on ok and, where ok, give Scenes with equal desks, waypoints and masks
}
func TestANamedLayoutIsItsFilesOffice(t *testing.T) {
	// Scene("open-floor", Full(168, 116), 0, nil): ok; the same desks on floor 0 and floor 7
	// Scene("nope", ...) -> false; Scene("open-floor", Full(40, 30), 0, nil) -> false
}
func TestALayoutThatDoesntFitFallsBack(t *testing.T) {
	// an in-memory set: "big" (MinSize 200x120) falls back to "small" (60x40):
	// at a pane that fits only "small", Scene("big") is "small"'s office; MinSize("big") is "small"'s
}
// scene
func TestTheEngineDrawsTheChosenLayout(t *testing.T) {
	// two frames at one viewport, Layout "" and "open-floor": their pixels differ;
	// then Layout "" again equals the first frame (the cache didn't mix them)
}
func TestTheReferenceImagesAreTodaysOffice(t *testing.T) { /* the existing reference tests pass unchanged with Layout "" */ }
// floor
func TestCapacitiesAreTheChosenLayouts(t *testing.T) {
	// Capacities(v, most, "open-floor")[i] == len(Scene("open-floor", v, i, nil).HomeDesks) capped by most
	// Sweep recomputes when only the name changes
}
// tui
func TestTheTooSmallNoticeNamesTheChosenLayoutsSize(t *testing.T) { /* it shows blueprint.MinSize(name) */ }
```

- [ ] **Step 2: Run and see them fail.**

- [ ] **Step 3: Implement.** `blueprint.Load` is called where the pack is loaded (`cmd/tuios-agent-floor/main.go`, `cmd/snap/main.go`, and the engine's test helper); a load error is a startup error like a bad pack's.

- [ ] **Step 4: Run** `go test -short ./...` — PASS, both golden files and the reference images unchanged. Lint.

- [ ] **Step 5: Commit**

```bash
git add internal cmd
git commit -m "feat: the office asks for a floor by its layout's name"
```

---

### Task 6: Choosing a layout

**Files:**
- Modify: `internal/config/config.go`, `config_test.go`; `cmd/tuios-agent-floor/main.go` and its tests; `cmd/snap/main.go`, `main_test.go`
- Create: `docs/LAYOUTS.md`; modify `README.md`

**Interfaces:**
- Produces: `config.Config.Layout string` (a built-in layout's name, or "" where the file names none); a flag `--layout NAME` on `tuios-agent-floor` and on `snap`.

Behaviour, mirroring `theme` (`internal/config/config.go:220`, `cmd/tuios-agent-floor/main.go:98-130`):
- `layout = "open-floor"` in `config.toml` chooses it. A value that is no string, or names no layout, leaves the default and adds a warning that names the value and lists the layouts there are.
- `--layout NAME` overrides the config. A name no layout has is an error that lists the layouts there are; `--layout ""` is an error too.
- With neither, today's office.
- `config` must not import `blueprint` (it would pull the scene into the config). It takes the list of names from its caller, as it takes nothing today for themes? It imports `theme` for theme names; for layouts, `Load` gains a parameter `layouts []string`.

`docs/LAYOUTS.md` is the author's guide: what a layout file is; the whole format with `open-floor` as the worked example; the legend's meanings; stretch marks with a small picture of a row growing; regions, the lane, gathering and wandering; walls and doors; wall pieces; what makes a file invalid and how the error reads; the catalog's entries a legend can name (point at `assets/pack.toml` and list them with a line each); how to add a layout (the file, then `go test ./internal/scene/blueprint/`). Plain sentences, for a person who has never seen the code.

`README.md` gains `--layout` in the usage block and its flag list, and a short section "Layouts" that says what there is and points at `docs/LAYOUTS.md`.

- [ ] **Step 1: Write the failing tests.**

```go
// config
func TestTheConfigChoosesALayout(t *testing.T) {
	// layout = "open-floor" with layouts ["open-floor"] -> Config.Layout "open-floor", no warning
	// layout = "nope" -> "", one warning holding "nope" and "open-floor"
	// layout = 3 -> "", one warning; no layout key -> "", none
}
// cmd/tuios-agent-floor
func TestTheFlagChoosesALayout(t *testing.T) {
	// --layout open-floor -> the office's layout is "open-floor", over a config that names none or another
	// --layout nope -> an error holding "nope" and "open-floor"; --layout "" -> an error
	// no flag and layout = "open-floor" in the config -> "open-floor"
}
// cmd/snap
func TestSnapDrawsALayout(t *testing.T) {
	// snap --layout open-floor writes a PNG that differs from the one without the flag;
	// --layout nope is an error
}
```

- [ ] **Step 2: Run and see them fail.**

- [ ] **Step 3: Implement, and write the guide and the README section.**

- [ ] **Step 4: Run everything**

Run: `go test -short ./... && golangci-lint run ./... && go build -o bin/tuios-agent-floor ./cmd/tuios-agent-floor && go run ./cmd/snap --layout open-floor --cols 168 --rows 59 --agents 6 "$TMPDIR/open-floor.png"`
Expected: all pass, 0 issues, the binary builds, and the PNG is written. Read the PNG and say in the report what it shows.

- [ ] **Step 5: Commit**

```bash
git add internal cmd docs README.md
git commit -m "feat: layout in the config and --layout choose a built-in layout"
```

---

### Task 7: Close the stage

**Files:**
- Create: `internal/scene/blueprint/live_test.go`, `docs/superpowers/plans/2026-11-27-layout-files-3b-file-notes.md`

- [ ] **Step 1: A layout is lived in.** In `internal/scene` or `blueprint`, a test drives the engine over `open-floor` at the three reference sizes and two more for thirty simulated minutes with 12 agents arriving, working, wandering and leaving, painting a frame every simulated second, under `recover`. It asserts: no panic; every agent that arrived reached its desk; at least one agent rested at a stop and at least one chat happened in the lounge; no figure was ever drawn outside the floor's box.

- [ ] **Step 2: The whole suite, the linter and the build.**

Run: `go test -short ./... && golangci-lint run ./... && go build -o bin/tuios-agent-floor ./cmd/tuios-agent-floor`

- [ ] **Step 3: The notes for stage 4**: what the format can't yet say that today's five variants need, taken from the 3A notes' "Gaps stage 4 must close" and from writing `open-floor` (every time the author wanted something the format lacked); the exact resolve rules as built; and how long a floor takes to resolve and build beside `Compute`.

- [ ] **Step 4: Commit**

```bash
git add internal docs
git commit -m "test: an open-floor office is lived in for half an hour"
```
