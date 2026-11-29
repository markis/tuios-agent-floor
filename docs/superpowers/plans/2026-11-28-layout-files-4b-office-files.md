# Layout Files, Stage 4B: Today's Office As Files — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Today's five office variants exist as layout files, chosen by floor as the variants are today, selectable as the layout `office`; they are exact at the three reference panes for floor 0 and as close to today's office as fixed format features allow everywhere else, with every remaining difference counted and listed for the owner.

**Architecture:** Each variant is a short chain of drawings joined by `@fallback`, each drawing generated from today's office at one pane by `layoutgen` and then given stretch marks, so a bigger pane uses a drawing made for a bigger office. Five fixed format additions let a drawing follow today's rules more closely. A closeness report measures every file against `layout.Compute` over the sweep with `layout.Differences`, and a ratchet test holds the counts. `layout.Compute` stays the default office until the owner has reviewed the differences; the files are reachable as `--layout office`.

**Tech Stack:** Go 1.27, the repo's `layout` and `blueprint` packages, `cmd/layoutgen`. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, "Stage 4: today's office as files", and its "Outcome, 2026-11-28" section, which records why one stretching file cannot match today's office and the three ways forward. This plan is the second of them, taken on the owner's standing choices ("go with 2", "as close as possible"). Read first: `docs/superpowers/plans/2026-11-28-layout-files-4a-parity-notes.md`, sections 3 and 4: the measured rules of today's office and what a plain file can and cannot reproduce.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- **The default office does not change in this plan.** With no layout chosen, every floor is `layout.Compute`'s. Both golden files under `internal/scene/layout/testdata`, everything under `internal/refimg/testdata` and `open-floor`'s pinned digest stay untouched. Never run a test with `-update` or `-update-open-floor`.
- `layout.Compute` is the yardstick. It is not edited.
- A layout file can't crash the office: every new directive and word is fuzzed; `Parse`, `Resolve` and `Build` return errors.
- No general expression language. Each format addition says one fixed thing; none takes a formula.
- A format addition's absence means "as before": `open-floor` and every existing file resolve exactly as they did.
- Determinism: nothing reads time or a global RNG.
- **The owner reviews the differences before the default switches** (the spec's stage 4, step 3). This plan ends with the list ready and the switch not made.
- Work on branch `layout-files-4`. Commit after each task with the message the task gives.
- An untracked `.config/` directory at the repo root is not part of this work.

## The format additions

Each is one fixed thing. The 4A notes (section 4) say why each is needed.

1. **A panel's share as a percent.** In `@frame`, `<panel>:<n>%` gives the panel `floor(box * n / 100)` of the frame's axis; `n` is 1 to 99. Panels with a plain weight share what the percent panels leave, by weight as today. At least one panel has a weight. (Today's left column is 28, 35, 18 or 22 percent of the width.)
2. **A tile that may end part-way.** A tile mark `T` (capital) is a tile column or row after which a last, partial copy may end. When no whole copy fits in what is left, one partial copy is taken up to the furthest `T` that fits. (Today's desk pods arrive half a pod at a time.)
3. **A piece that needs room.** A piece meaning takes `from <w>x<h>`: the piece is placed only where the floor box is at least `w` wide and `h` tall; `0` is any. (Today's pieces each appear at their own size.)
4. **Desks numbered copy by copy.** `@desks pods`: desks are numbered tile copy by tile copy (copies top to bottom, then left to right), and within a copy as the file writes them; desks outside a tile come after, as written. (Today's desks are numbered pod by pod.)
5. **A drawing for one exact pane.** `@exact <w>x<h> <layout>`: on a pane whose floor box is exactly `w` by `h`, the named layout is used instead. A file may have several. (The reference images hold floor 0 at three panes, and no stretching drawing is exact there.)

Not added, and so differences that stay: pieces that slide to a clear spot, give way to another and return, sit at a percent of a room with a clamp, or are dealt by a seeded shuffle; the couch-to-desk gap that grows a row per 20 pane rows; the meeting room giving rows to the pantry.

## How close is measured

`Closeness` compares a layout's office with `layout.Compute`'s over the sweep's panes (the 4A lift sweep's short form: the nine golden panes and every fifth sweep pane) for the floors that layout serves, using `layout.Differences`, and reports:
- how many floor-panes are **identical** (no difference);
- how many are **identical but for furniture** (desks, lane, zones, walls, lamps equal; only waypoints, fixtures, mask, reach or routing differ);
- for the rest, counts by the kind of the first differing part (`desk count`, `desk`, `lane`, `wander zone`, `wall piece`, …);
- the mean and worst number of desks more or fewer than today's;
- the share of walkable cells that agree.

The report for every office file is written to `docs/office-files-differences.md` by a command, and a ratchet test holds the headline numbers: a change that makes any file less close fails it.

## Review Focus

1. A pane where an office file fails to build or falls through its whole chain, so a floor that lays out today reads "too small". (Tasks 3, 4)
2. Floor 0 at the three reference panes: exact, with the reference-image tests passing over the files. (Task 4)
3. A desk count per floor that differs from today's, which moves agents between floors when the layout is chosen. The report must show it plainly. (Tasks 2, 4)
4. A format addition that changes a file which doesn't use it. (Task 1)
5. The report claiming more than was measured: every number comes from a run, and the document says which panes and floors. (Task 2)

---

### Task 1: Five fixed additions to the format

**Files:**
- Modify: `internal/scene/blueprint/file.go`, `parse.go`, `resolve.go`, `bundled.go`, their tests; `docs/LAYOUTS.md`

**Interfaces:**
- Produces: the five additions under "The format additions", parsed, resolved, fuzzed and documented.

Rules, each a parse or load error naming its line:
- `%` share: `n` outside 1..99; percents summing to 100 or more; no panel with a plain weight.
- `T`: allowed only inside a tile run; a tile of only `T` marks is the same as a tile of `t`.
- `from`: not `<w>x<h>` with both from 0 to 1024; on a desk (a desk's presence is its tile's); given twice.
- `@desks pods`: with no tile on either axis in any panel.
- `@exact`: not `<w>x<h>`; a layout that doesn't exist (at load); two `@exact` lines for one size; an `@exact` target that itself has `@exact` or `@fallback` lines (a target is a leaf); a target whose smallest size is larger than the pane it is named for.

- [ ] **Step 1: Write the failing tests**, one group an addition:

```go
func TestAPanelTakesItsPercent(t *testing.T) {
	// @frame columns west:28% main:1, floor 226 wide: west is floor(226*28/100) = 63, main 163
	// at every width 55..320: west == floor(w*28/100); the two sum to w
	// west drawn wider than its percent at a pane: an error (the pane is too small for the file)
}
func TestATileEndsPartWay(t *testing.T) {
	// cols "=ttTtt1=" (a 5-column tile with a cut after its third column), 3 extra beyond whole
	// copies: one partial copy of 3 columns is added; a desk anchored in the tile's first column
	// appears in the partial copy, one anchored in its fifth does not
	// with 2 extra: no partial copy (the cut needs 3); the 2 go to the stretch mark
}
func TestAPieceNeedsRoom(t *testing.T) {
	// `p printer from 120x60`: absent on a floor box 119x80 and 130x59, present at 120x60
	// a piece dropped this way leaves no ground, no waypoint, no fixture
}
func TestDesksAreNumberedPodByPod(t *testing.T) {
	// a 2x2 pod tile copied 3 across and 2 down with @desks pods: desk indexes run through the
	// first copy's four desks, then the copy to its east, ...; then the second row of copies
	// equal to layout.Compute's order for the same pods (compare At by index with a computed floor
	// whose band holds 3x2 whole pods)
}
func TestAnExactPaneUsesItsOwnDrawing(t *testing.T) {
	// an in-memory set: "big" with `@exact 168x86 exact-a`; at the pane whose floor box is 168x86
	// Scene("big") is exact-a's office; one pixel wider it is big's own
}
func TestWhatIsWrongWithTheNewWordsNamesItsLine(t *testing.T) { /* a row for every rule above */ }
func TestAFileWithoutTheNewWordsIsUnchanged(t *testing.T) {
	// open-floor's pinned digest test still passes; plain.layout resolves to the same Floor
	// at 20 panes as a copy of the resolver's output recorded before the change (record it first)
}
```

The two never-panic fuzzers gain a corpus that uses all five.

- [ ] **Step 2: Run and see them fail.**
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test -short ./... && golangci-lint run ./...` — PASS; golden files, reference images and `open-floor`'s pin unchanged.
- [ ] **Step 5: Document each addition in `docs/LAYOUTS.md`** with when an author would use it; the guide's example test passes. Commit:

```bash
git add internal/scene/blueprint docs/LAYOUTS.md
git commit -m "feat: a panel's percent, a tile that ends part-way, a piece that needs room, desks pod by pod, and a drawing for one pane"
```

---

### Task 2: Measuring how close a file is

**Files:**
- Create: `internal/scene/blueprint/closeness.go`, `closeness_test.go`, `cmd/layoutdiff/main.go`, `main_test.go`

**Interfaces:**
- Produces:

```go
// Closeness is how one layout's office compares with today's over a set of panes and floors.
type Closeness struct {
	Layout      string
	Floors      []int
	Panes       int // floor-panes compared (today's office lays out there)
	Unbuilt     int // of those, the layout gave no office
	Identical   int
	FurnitureOnly int // identical but for waypoints, fixtures, mask, reach or routing
	FirstPart   map[string]int // for the rest, by the kind of the first differing part
	DeskDelta   struct{ Mean float64; Worst int } // desks more (+) or fewer (-) than today's
	WalkableAgree float64 // share of cells walkable in both or neither, over all panes
}
// Measure compares the layout called name with layout.Compute for floors, over panes.
func Measure(name string, floors []int, panes []layout.Viewport) Closeness
// Markdown is the report for several layouts, as the differences document shows it.
func Markdown(cs []Closeness, method string) string
```

and `go run ./cmd/layoutdiff [--full] [--out docs/office-files-differences.md]`, which measures every built-in layout that serves a floor of today's office (after Task 4, the five office files; before it, `open-floor` against floor 0 as a smoke test) and writes the document. `--full` uses the 4A sweep's full form.

- [ ] **Step 1: Write the failing tests.**

```go
func TestTodaysOfficeIsIdenticalToItself(t *testing.T) {
	// a layout registered in an in-memory set whose scene IS Build(Lift(Compute)) for floor 0
	// (a test seam: Measure takes a func(v, floor) (*layout.Scene, bool)) is Identical on every pane
}
func TestClosenessCountsWhatDiffers(t *testing.T) {
	// a seam scene that drops one desk: every pane lands in FirstPart["desk count"], DeskDelta.Mean == -1
	// a seam scene that moves one plant: FurnitureOnly on every pane
	// a seam that returns false on half the panes: Unbuilt is that half
}
func TestOpenFloorIsMeasured(t *testing.T) { /* Measure("open-floor", [0], short panes): Panes > 0, counts sum to Panes */ }
func TestTheReportSaysHowItWasMeasured(t *testing.T) { /* Markdown names the panes, the floors, and every count */ }
```

- [ ] **Step 2: Run and see them fail.**
- [ ] **Step 3: Implement.** `Measure` reuses `layout.Differences`; the sweep's panes come from an exported helper in `internal/scene/layout/layouttest`.
- [ ] **Step 4: Run** the suite and the linter.
- [ ] **Step 5: Commit**

```bash
git add internal/scene/blueprint cmd/layoutdiff internal/scene/layout/layouttest
git commit -m "feat: how close a layout's office is to today's, counted"
```

---

### Task 3: The five variants as drawings

One sub-task a variant, each owning its own files, so they can be done in parallel: `standard` (floor 0), `senior` (floor 1), `open-plan` (floor 2), `lounge` (floor 3), `dense` (floor 4).

**Files (per variant `V`):**
- Create: `assets/layouts/office-V.layout` and its fallbacks `office-V-<n>.layout`
- Modify: nothing shared. (`internal/scene/blueprint/bundled_test.go`'s sweep already covers every built-in layout.)

**How a variant is made:**
1. Choose the chain's panes: the smallest pane today's office lays out on, and two to four larger ones, placed just above the sizes at which the 4A notes (section 3.4) show the variant gaining its pieces. For `dense`, the two-room drawings are for panes at least 113 tall and fall back to drawings of the one-room form.
2. For each pane, write today's office with `go run ./cmd/layoutgen --floor N --cols C --rows R`. That drawing is exact at its pane.
3. Give each drawing its stretch marks so it grows as today's office grows above that pane: a percent panel for the left column (the variant's percent, from the 4A notes section 3.1); the desk pods as a tile with a cut after the first desk column and row, and `@desks pods`; the lane as fixed rows at the foot with the rows above stretching; the window strip fixed; pieces that stand at a fixed offset from an edge kept in fixed columns and rows beside that edge.
4. Join the drawings smallest-last with `@fallback`. The largest is `office-V`.
5. Measure with `go run ./cmd/layoutdiff` (or `Measure` in a throwaway test) and iterate on the marks. The aim, in order: no pane unbuilt; the desk count equal to today's on as many panes as possible; the zones (lane, desk band, left column, rooms) equal; then furniture.

**Each variant's tests** (the built-in sweep test already requires every layout to build wherever its smallest size fits):

```go
func TestAnOfficeFileBuildsWhereverTodaysOfficeDoes(t *testing.T) {
	// for the variant's floor and every short-sweep pane today's office lays out on:
	// Scene("office-V", v, floor, nil) is ok
}
func TestAnOfficeFileIsExactWhereItWasDrawn(t *testing.T) {
	// at each drawing's own pane: layout.Differences(Compute, Scene) is nil
}
```

- [ ] **Step 1: Write the two tests for the variant**; they fail (no such layout).
- [ ] **Step 2: Generate, mark, join, measure, iterate.**
- [ ] **Step 3: Run** `go test -short ./internal/scene/blueprint/` and the linter.
- [ ] **Step 4: Commit** `feat: today's <variant> office as a layout file`, with the variant's closeness numbers in the commit body.

---

### Task 4: The `office` layout, exact at the reference panes

**Files:**
- Create: `assets/layouts/office-standard-ref-100x78.layout`, `-168x116.layout`, `-226x148.layout` (generated; floor 0)
- Modify: `assets/layouts/office-standard.layout` (three `@exact` lines), `internal/scene/blueprint/bundled.go`, `bundled_test.go`, `cmd/tuios-agent-floor/main.go` and `cmd/snap/main.go` if the name list needs it, `docs/LAYOUTS.md`, `README.md`
- Create: `docs/office-files-differences.md`, `internal/scene/blueprint/office_test.go`

**Interfaces:**
- Produces: the layout name `office`: floor `n` takes the office file of the variant `layout.Compute` gives floor `n` (the same table: `standard`, `senior`, `open-plan`, `lounge`, `dense` for floors 0 to 4, repeating). `blueprint.Names()` lists it. `blueprint.Scene("office", v, floor, maxDesks)` resolves that floor's file; `MinSize("office")` is the smallest of the five. The empty name is still `layout.Compute`.

- [ ] **Step 1: Write the failing tests.**

```go
func TestTheOfficeLayoutGivesEachFloorItsVariant(t *testing.T) { /* floors 0..9 take the files in the table's order */ }
func TestTheOfficeIsExactAtTheReferencePanes(t *testing.T) {
	// floor 0 at Full(100, 78), Full(168, 116), Full(226, 148): layout.Differences(Compute, Scene("office")) is nil
}
func TestTheReferenceImagesHoldOverTheOfficeFiles(t *testing.T) {
	// in package scene: the existing reference-image comparison, run with Input.Layout = "office",
	// passes for every reference image (they draw floor 0)
}
func TestTheOfficeFilesAreNoFurtherFromTodaysOffice(t *testing.T) {
	// the ratchet: Measure each office file on the short sweep and compare with the numbers in
	// internal/scene/blueprint/testdata/office-closeness.golden (written by a flag of its own,
	// -update-closeness): Unbuilt must be 0; Identical and FurnitureOnly must not fall; the worst
	// desk delta must not grow. A better number passes and tells the developer to update the file.
}
func TestAnOfficeIsLivedInOverTheFiles(t *testing.T) {
	// the 3B lived-in test's shape, with Layout "office", floors 0..4 at the three reference panes
	// for ten simulated minutes: no panic, every agent seated at its desk, a stop rested at
}
```

- [ ] **Step 2: Run and see them fail.**
- [ ] **Step 3: Implement** the floor table and the three exact drawings; write `docs/office-files-differences.md` with `go run ./cmd/layoutdiff --full --out docs/office-files-differences.md`, and add to it by hand, under the counts: the differences that stay by design (the list under "Not added" above, each with what a person would see), and a line for each variant on what is closest and furthest. Add a section to `docs/LAYOUTS.md` and the README's Layouts section: `office` is today's office drawn as files, exact at three panes, close elsewhere, with a pointer to the differences document.
- [ ] **Step 4: Run everything** — `go test -short ./... && golangci-lint run ./... && go build ./...`; golden files, reference images, `open-floor`'s pin unchanged; with no layout chosen the office is still `layout.Compute`'s.
- [ ] **Step 5: Commit**

```bash
git add assets internal cmd docs README.md
git commit -m "feat: today's office as files, chosen as the layout office"
```

---

### Task 5: Ready for the owner

**Files:**
- Modify: `docs/superpowers/specs/2026-11-27-layout-files-design.md` ("Outcome" section), `docs/superpowers/plans/2026-11-28-layout-files-outcome.md`
- Create: `docs/superpowers/plans/2026-11-28-layout-files-4b-switch.md`

- [ ] **Step 1: Pictures.** With `cmd/snap`, draw floor 0 as today's office and as `--layout office` at the three reference panes (identical) and at three other panes (for example 132x48, 200x66 and 280x90 cells), and floors 1 to 4 at 168x59, each pair side by side in a scratch directory. Read each pair and write down what differs to the eye.
- [ ] **Step 2: Update the outcome documents**: what stage 4B built, the closeness numbers by variant, what a person sees differ, and that the default has not switched.
- [ ] **Step 3: Write the switch as a plan of its own**, not done here: `docs/superpowers/plans/2026-11-28-layout-files-4b-switch.md`. Its tasks: the empty name resolves to `office`; `layout.Compute` and its placement code leave the product and stay as test-only code the comparison and golden tests import; the reference-image tests run over the files; the README says so. Its first line: "Do not start before the owner has read docs/office-files-differences.md and said to switch."
- [ ] **Step 4: Commit** `docs: today's office as files is ready for the owner's review`.
