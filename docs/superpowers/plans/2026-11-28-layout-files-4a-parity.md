# Layout Files, Stage 4A: A Built Floor Can Be Today's Office — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Prove that `layout.Build` can produce today's office exactly: for every floor and pane size, a `Floor` lifted out of `Compute`'s result builds back into the same office, and that `Floor` can be written as a `.layout` file and read back unchanged.

**Architecture:** Three pieces. A comparison says, field by field, how two offices differ in everything a reader outside `layout` can see. `Lift` turns one of `Compute`'s scenes into a `Floor`, the plain description `Build` takes; where `Floor` can't yet say something today's office does (a draw order apart from the waypoint order, a sort row, a rug that sorts), `Floor` and `Build` grow just enough to say it. A writer turns a `Floor` into a `.layout` file at its drawn size. Nothing here changes which office a user sees.

**Tech Stack:** Go 1.27, the repo's `layout` and `blueprint` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, "Stage 4: today's office as files", steps 1 (draft) and 2 (compare). This is the first of the stage 4 plans. It is needed whatever bar the owner sets for the files, because it settles what `Build` and the format must be able to say. Read first: `docs/superpowers/plans/2026-11-27-layout-files-3a-build-notes.md` ("Gaps stage 4 must close") and `docs/superpowers/plans/2026-11-27-layout-files-3b-file-notes.md`.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. This applies to reviewers too.
- Tests never touch the owner's live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- **Today's office does not change.** `layout.Compute` is the yardstick and is not edited, except to share a helper with `Build`. After every task: `go test -short ./...` passes, nothing under `internal/refimg/testdata` changes, and both golden files under `internal/scene/layout/testdata` are unchanged. Never run a test with `-update`.
- **`open-floor` does not change either.** `Build` grows new abilities; a `Floor` that doesn't use them builds exactly as before. A new test pins `open-floor`'s digest at the three reference panes before any change to `Build`, and it stays green.
- `Build` and `Check` never panic and never return a sealed office, as before.
- Determinism: nothing reads time or a global RNG.
- `TestNothingOutsideLayoutReadsTodaysOffice` keeps passing.
- No general expression language enters the format (the spec's rule). A new legend word says one fixed thing.
- Work on branch `layout-files-4`. Commit after each task with the message the task gives.
- An untracked `.config/` directory at the repo root is not part of this work.

## What "the same office" means here

Two scenes are the same office when these are equal, in order: `BufW`, `BufH`, `Inner`, `TopMargin`, `Door`, `DoorThreshold`, `Lane`; the desks (`At`, `Facing`) and each one's `DeskApproach`; the waypoints (`Pos`, `Facing`, `Piece.Name`, `Group`, `HasGroup`) and each one's `SeatFoot`, and `Stand` and `Approach` from the first, middle and last desk; the wander zones; the lamps; the wall pieces; the mask, the reach set and the routing graph; and **what the painter draws**: the fixtures, in order, each as (`Furniture` name, `Visual`, `At`, `Pivot`, `SortRow`, `Tie`, `Backdrop`, `Flipped`, `Facing`, `Piece`, `Contact`, `HasContact`, `Desk`, and `Waypoint` where its entry has the `busy` trait).

A fixture's `Kind`, `Station`, `Room`, `Item`, `Seat` and `FacesAway` are left out, except that `Kind` is compared for the four kinds the painter singles out (desk, door, neon sign, clock): nothing outside `layout` reads the rest (`docs/superpowers/plans/2026-11-27-layout-files-2-contract-notes.md`). Task 1 proves that claim with a test, not by assertion.

## Review Focus

1. A difference the comparison can't see. If two offices differ in something a reader outside `layout` uses and the comparison says "same", every later proof is hollow. (Task 1)
2. `Lift` followed by `Build` reproducing today's office by accident at the tested sizes only: the test sweeps every golden viewport and the 610-viewport sweep, all ten floors. (Task 3)
3. A new ability of `Build` changing a floor that doesn't ask for it: `open-floor` and the random-floor fuzz stay green. (Tasks 2, 3)
4. A written file that reads back as a different floor, silently: the round trip compares the whole `Floor`, not a count. (Task 4)
5. A floor `Compute` lays out that `Check` refuses once lifted (a piece half off the floor, a desk past the edge): the lift must say what `Compute` did there, not fail. (Task 3)

---

### Task 1: Saying how two offices differ

**Files:**
- Create: `internal/scene/layout/same.go`, `internal/scene/layout/same_test.go`
- Modify: `internal/scene/layout/golden_test.go` only to share helpers with `same.go`

**Interfaces:**
- Produces:

```go
// Difference is one way two offices differ.
type Difference struct {
	Part string // "desk 3", "waypoint 5", "fixture 12", "mask", "wall piece 2", ...
	Want string // the first office's value, as text
	Got  string // the second's
}

// Differences is every way b differs from a in what a reader outside layout
// can see, in a fixed order; nil where they are the same office.
func Differences(a, b *Scene) []Difference
```

`Differences` compares exactly the list under "What 'the same office' means here". The mask, reach set and routing graph each give at most one `Difference` naming the first cell that differs and how many do. A list of unequal length gives one `Difference` for the length and then compares the common prefix.

- [ ] **Step 1: Write the failing tests.**

```go
func TestAnOfficeIsTheSameAsItself(t *testing.T) {
	// for floors 0..9 at the golden viewports: Differences(s, s) is nil, and
	// Differences(Compute(v, floor), Compute(v, floor)) is nil
}
func TestADifferenceIsNamed(t *testing.T) {
	// a table of one mutation each on a copy of a computed scene, and the Part its one Difference names:
	// a desk moved; a desk turned; a waypoint moved; a waypoint's piece swapped; its group changed;
	// a wander weight; a lamp; the lane; a wall piece's run; one mask cell flipped (mask, and its
	// reach and routing consequences are allowed to follow); a fixture's Visual, SortRow, Tie,
	// Flipped, Furniture; two fixtures swapped in order; a fixture removed
}
func TestWhatTheComparisonLeavesOutNobodyReads(t *testing.T) {
	// Parse every non-test .go file under internal/ and cmd/ outside internal/scene/layout
	// (as internal/scene/contract_test.go does) and fail on any selector .Station, .Room, .Item,
	// .Seat or .FacesAway on a layout.Fixture, and on any comparison of .Kind with a layout
	// constant other than FixtureDesk, FixtureDoor, FixtureNeonSign, FixtureClock.
	// (Selector names that are also fields of other types are excluded by what they are selected
	// from where the syntax shows it; otherwise list the exception with a comment.)
}
func TestTheDigestAndTheComparisonAgree(t *testing.T) {
	// for 200 seeded pairs of computed scenes (different floors or viewports):
	// if digest(a) == digest(b) then Differences(a, b) is nil. (The comparison may call two
	// scenes the same where the digest differs only in the fields left out; never the reverse.)
}
```

- [ ] **Step 2: Run and see them fail** — `go test -short ./internal/scene/layout/ -run 'Same|Difference|Comparison|DigestAnd'`.

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run** `go test -short ./...` — PASS, golden files unchanged. Lint.

- [ ] **Step 5: Commit**

```bash
git add internal/scene/layout
git commit -m "feat: how two offices differ, part by part"
```

---

### Task 2: `open-floor` is pinned, and `Lift` shows what `Floor` can't say

**Files:**
- Create: `internal/scene/layout/lift.go`, `lift_test.go`
- Create: `internal/scene/blueprint/testdata/open-floor.golden`, and a test beside the built-in sweep
- Create: `docs/superpowers/plans/2026-11-28-layout-files-4a-gaps.md`

**Interfaces:**
- Produces:

```go
// Lift is the plain floor s is an office of: every desk, placed piece, region,
// walled edge, finish and blocked box Compute laid on it, as Build takes them.
// s is one of Compute's scenes.
func Lift(s *Scene) *Floor
```

This task writes `Lift` as far as today's `Floor` allows and **measures** what is left; it does not change `Floor` or `Build`.

- Desks: `s.HomeDesks`, in order, as they came out (after the north-desk demotion).
- Pieces: one `Placed` for each piece today's office stands on the floor or hangs on the wall, with its catalog entry, its pivot point, its facing and `OnWall`. Bodies with seats are placed once (the lounge couch, each meeting sofa, the kitchen island); stops with no body are placed as themselves. Use the catalog names `Scene.Fixtures()` already gives each fixture.
- Regions: the lane (the corridor), one for each wander zone with its weight, and one gather region for each meeting room.
- Walls: each interior wall as a `WallEdge` on a region's side with its door's percent.
- Finishes: each rug, mat and the runner.
- Optional ranks: what `Compute`'s ladder would drop, in its order (aisle plants 1, floor-standing wall decor 2, the other plants 3).

- [ ] **Step 1: Pin `open-floor`.** A test in `internal/scene/blueprint` writes `layout`'s `digest` of `Scene("open-floor", v, 0, nil)` for the three reference panes and `Full(300, 200)` into `testdata/open-floor.golden` (SHA-256 a line, generated once with a `-update-open-floor` flag of its own) and checks it. Export the digest for this through `internal/scene/layout/layouttest` (it already holds test helpers) rather than making it product API. Commit this first, on its own: `test: open-floor's office is pinned`.

- [ ] **Step 2: Write the measuring test.**

```go
func TestALiftedFloorBuildsBackIntoTodaysOffice(t *testing.T) {
	// for floors 0..9 at the golden viewports and the sweep's viewports:
	//   f := Lift(s); b, err := Build(f)
	//   record: Check/Build errors by their first words, and Differences(s, b) by Part's first word
	// The test FAILS while any is recorded, printing a table: for each kind of error and each
	// Part, how many floors show it and the first floor and viewport that does.
	// It is expected to fail at the end of this task. Mark it with t.Skip ONLY behind a
	// constant `liftIsComplete = false` that Task 3 flips, and print the table through t.Log
	// when skipped, so `go test -v -run Lifted` shows it.
}
func TestLiftNeverPanics(t *testing.T) { /* under recover, on every computed floor above; and Lift(&Scene{}) */ }
func TestALiftedFloorHasTodaysDesksAndPieces(t *testing.T) {
	// what must already hold: len(f.Desks) == len(s.HomeDesks) with equal At and Facing;
	// every fixture of s with a catalog name that is no desk, cabinet, chair, finish or
	// engine fixture is matched by exactly one Placed (or is a seat of a placed body)
}
```

- [ ] **Step 3: Implement `Lift`**, then run the measuring test with `-v` and write its table, grouped and explained, into `docs/superpowers/plans/2026-11-28-layout-files-4a-gaps.md`: for each kind of difference, what `Compute` does, why `Build` can't say it today, and the smallest addition to `Floor`, `Placed`, `Finish` or `Build` that would let it. This file is Task 3's requirements. Known from the reviews, to confirm or correct with numbers: the waypoint order against the fixture order; the door's and the chairs' place in the fixture order; the lounge couch's sort row and tie; rugs that sort rather than lie as backdrops; a piece `Check` refuses that `Compute` places; desks or cabinets past the floor's edge; the lounge dropped as a unit; the pantry counter's pivot.

- [ ] **Step 4: Run** `go test -short ./...` — PASS (the measuring test skipped), golden files unchanged. Lint.

- [ ] **Step 5: Commit**

```bash
git add internal/scene docs/superpowers/plans/2026-11-28-layout-files-4a-gaps.md
git commit -m "feat: a floor is lifted out of today's office, and what it can't yet say is listed"
```

---

### Task 3: `Floor` and `Build` say what today's office does

**Files:**
- Modify: `internal/scene/layout/floor.go`, `build.go`, `build_mask.go`, `build_fixtures.go`, `lift.go`, and their tests

**Interfaces:**
- Consumes: the gaps file from Task 2. It is the list of what to add.
- Produces: `liftIsComplete = true`, and `TestALiftedFloorBuildsBackIntoTodaysOffice` passing with no error and no difference on every floor and viewport it sweeps.

Rules for every addition:
- It is a field with a zero value that means "as before", so a `Floor` that doesn't set it builds exactly as it did. `open-floor`'s pinned digest and the random-floor fuzz are the proof.
- It says one fixed thing. No field holds a formula.
- `Check` gains a rule for every value that can be wrong, with a row in its table.
- It is something a `.layout` file can say with one legend word or directive; Task 4 adds the word.

Expected additions, to be confirmed against the gaps file (the file wins where they differ):
- `Placed.Draw int`: where the piece comes in the painter's order when it differs from the pieces' own order; 0 keeps today's built order.
- `Placed.SortRow`/`Tie` overrides, or a catalog key on the entry where the difference belongs to the entry (the lounge couch).
- `Finish.Sorted`: a finish that sorts at a row among the pieces instead of lying as a backdrop.
- Where the door, the exit sign and the desk chairs come in the fixture order.
- What `Compute` does with a piece or desk that runs past the floor's edge.
- A group of optional pieces that drop together.

- [ ] **Step 1: For each gap, in the gaps file's order:** write the `Check` row and a small `Build` test for the addition, see them fail, implement, see the measuring test's table lose that row. Commit per gap or per few related gaps, with messages that say what a floor can now say.

- [ ] **Step 2: Flip `liftIsComplete`.** The measuring test runs and passes over the golden viewports and the whole sweep. If a difference remains that no fixed addition can express, stop and report it with its numbers (how many floors, which sizes): it goes to the owner as an accepted difference or a design question. Do not weaken the comparison and do not special-case a floor.

- [ ] **Step 3: Run everything** — `go test -short ./... && golangci-lint run ./...` — PASS: both golden files, the reference images and `open-floor`'s pinned digest unchanged.

- [ ] **Step 4: Commit**

```bash
git add internal/scene
git commit -m "feat: a lifted floor builds back into today's office, at every size"
```

---

### Task 4: A floor is written as a file and read back

**Files:**
- Create: `internal/scene/blueprint/write.go`, `write_test.go`
- Modify: `internal/scene/blueprint/parse.go`, `file.go`, `resolve.go` (the new legend words), `docs/LAYOUTS.md`
- Create: `cmd/layoutgen/main.go`, `main_test.go`

**Interfaces:**
- Produces:

```go
// Write is f as a layout file's text, drawn at f's own size: one panel, every
// column and row fixed but the last of each, which stretches.
func Write(name string, f *layout.Floor) (string, error)
```

and a command, `go run ./cmd/layoutgen --floor N --cols C --rows R [--name NAME] out.layout`, that writes today's office of that floor at that pane as a layout file.

- Every field Task 3 added to `Floor`, `Placed` and `Finish` gets one legend word or directive, parsed, resolved and documented in `docs/LAYOUTS.md` (the guide's example test still passes).
- `Write` chooses legend characters itself (one per distinct meaning; printable, never space, `#` or `@`), orders the legend floor, desks, pieces, regions, finishes, and writes comments naming the floor, the pane and the generator.
- Two pieces on one cell, or a region overlapping another, go on separate layers.
- `Write` returns an error for a `Floor` it can't write (more distinct meanings than it has characters), never a wrong file.

- [ ] **Step 1: Write the failing tests.**

```go
func TestAWrittenFloorReadsBackTheSame(t *testing.T) {
	// for floors 0..4 at the three reference panes and Full(192, 158):
	//   f := layout.Lift(Compute scene); text, err := Write("gen", f)
	//   file, err := Parse("gen", text); g, err := file.Resolve(v, nil)
	//   g equals f in every field (a helper compares Floors and names the first field that differs)
	//   and layout.Differences(Compute scene, Build(g)) is nil
}
func TestAWrittenFileIsReadable(t *testing.T) { /* it parses; its legend has no duplicate meaning; no line over 400 columns; it starts with comment lines naming floor and pane */ }
func TestWriteNeverPanics(t *testing.T) { /* under recover: Write on &layout.Floor{}, nil, and the random floors of layouttest */ }
func TestOpenFloorWritesAndReadsBack(t *testing.T) { /* Resolve open-floor at Full(168, 116), Write it, read it back: the same Floor */ }
// cmd/layoutgen
func TestLayoutgenWritesTodaysOffice(t *testing.T) {
	// --floor 0 --cols 168 --rows 59 out.layout writes a file that parses and whose office at
	// that pane has no Differences from Compute's; a bad floor or pane is an error
}
```

- [ ] **Step 2: Run and see them fail.**

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run everything** — `go test -short ./... && golangci-lint run ./... && go build ./...`.

- [ ] **Step 5: Write the notes** for the next stage 4 plan, `docs/superpowers/plans/2026-11-28-layout-files-4a-parity-notes.md`: every addition to `Floor` and the format and why; what a generated file looks like and how large it is; and, most important, the measured answer to "how does today's office change with the pane": for floors 0 to 4, lift the floor at every sweep viewport and report which pieces appear, disappear or move as width and height grow, and at which thresholds. That table is what the stretch features of the next plan must reproduce.

- [ ] **Step 6: Commit**

```bash
git add internal cmd docs
git commit -m "feat: today's office at one pane is written as a layout file and read back the same"
```
