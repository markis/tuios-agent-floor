# Layout Files, Stage 4B Switch: The Default Office Becomes The Office Files — Implementation Plan

Do not start before the owner has read docs/office-files-differences.md and said to switch.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** With no layout chosen, the office is the layout `office` (today's office as files), `layout.Compute` and the placement code it uses no longer ship in the program, and they remain as test-only code that the comparison and golden tests import.

**Architecture:** `blueprint.Scene("")` resolves as `office`. `Compute` and its placement code move out of the production build into code only tests import, so `layout.Differences`, the closeness ratchet and the file-office golden tests keep a yardstick. The golden and reference-image tests are re-recorded over the files. The README and `docs/LAYOUTS.md` say what the default is.

**Tech Stack:** Go 1.27, the repo's `layout`, `blueprint` and `scene` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, "Outcome, 2026-11-28". Context: `docs/superpowers/plans/2026-11-28-layout-files-4b-office-files.md` and `docs/office-files-differences.md`.

## What the owner should expect on switching

- **Agents may sit at different desks than before.** On panes where the files' desk order or desk count differs from today's (the differences document: desk order on wide short panes about 167 wide and up and 67 to 89 tall; a desk-count miss on 16 of 619 panes for floors 0 and 1, 1 for floor 2, none for floor 3 and 7 for floor 4), an agent's desk number can name a different desk, and a few panes seat a few fewer or more agents on a floor.
- **Furniture differs** as the differences document lists: the lamp and couch a few columns off, plants and pod decor where the pane was drawn, some furniture repeating with the desk tile on very wide panes, one desk column short at a few widths. At the three reference panes floor 0 is today's office exactly, and floors 1 to 4 are exact where each drawing was made.
- **The golden files are re-recorded** for the file offices: `internal/scene/layout/testdata/floors.golden` and `floors-sweep.golden` change. Reference images under `internal/refimg/testdata` hold at floor 0 (checked for the three panes in 4B); the others must be shown to hold or be re-recorded one by one with the owner's say.
- **The alternative it forecloses.** Keeping `Compute` as the default and the files as an option is the state today. After the switch the original, procedural office is only a test yardstick, and the way back is a revert of this plan's commits.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. Tests never touch a live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- A golden file or reference image changes only where a task says so, with the diff shown to the owner; never run `-update` or `-update-open-floor` blind.
- Work on a branch of its own, taken from `layout-files-4`. Commit after each task with the message the task gives.
- An untracked `.config/` directory at the repo root is not part of this work.

## Where `Compute` is used now

Found with `grep -rn "layout.Compute\|[^.]Compute(" --include='*.go'` on 2026-11-28 (the grep is the first step of Task 2 and must be re-run, as the tree will have moved):

- Product: `internal/scene/blueprint/bundled.go`, function `Scene` (`if name == "" { return layout.Compute(…) }`). It is reached by `internal/scene/engine.go` (`layoutFor`) and `internal/scene/floor/capacity.go` (`Capacities`), and `internal/tui/office.go` and `cmd/tuios-office/main.go` pass the layout name down.
- Tools: `cmd/layoutgen/main.go` (generates a file from today's office) and `cmd/layoutdiff/main.go` through `blueprint.Measure` in `internal/scene/blueprint/closeness.go`; `internal/scene/layout/layouttest/random.go` (random floors for tests).
- Tests: many test files call it, among them `internal/scene/layout/golden_test.go`, `build_test.go`, `same_test.go`, `digest_copy_test.go` and the `compute_test.go` family, `internal/scene/*_test.go`, `internal/tui/*_test.go`, `cmd/snap/main_test.go`, `cmd/tuios-office/office_test.go`, `internal/refimg` consumers (`internal/scene/outside_test.go`, `agents_test.go`, `text_test.go`, `engine_test.go`, `office_files_test.go`).

## Tasks

### Task 1: The empty name resolves to `office`

**Files:**
- Modify: `internal/scene/blueprint/bundled.go` (`Scene`, `MinSize`, `Names` doc, the comments that say `""` is `layout.Compute`), `internal/scene/blueprint/bundled_test.go`, `internal/scene/engine.go` and `internal/scene/floor/capacity.go` (comments), `cmd/tuios-office/main.go` and `cmd/snap/main.go` (the help text "default: the original office")

**Interfaces:**
- Produces: `blueprint.Scene("", v, floor, maxDesks)` gives what `Scene("office", …)` gives; `MinSize("")` equals `MinSize("office")`. Everything that passed `""` for "today's office" now gets the files with no change at its call site.

- [ ] **Step 1: Write the failing tests.**

```go
func TestTheEmptyNameIsTheOfficeLayout(t *testing.T) {
	// floors 0..9 at the three reference panes and the short-sweep panes:
	// Scene("") and Scene("office") are layout.Differences-equal (nil), ok together; MinSize("") == MinSize("office")
}
func TestNoLayoutChosenStillBuildsWhereverTodaysOfficeDid(t *testing.T) {
	// at every short-sweep pane where layout.Compute lays out, Scene("", ...) is ok
}
```

- [ ] **Step 2: Run and see them fail**, then change `Scene` and `MinSize` so `""` is read as `Office`.
- [ ] **Step 3: Move `maxDesks`** through the office files and check `Capacities("")` equals the old `Capacities` on the three reference panes where the differences document says the desk count is today's; where it is not, the test names the pane and the owner is told in the commit body.
- [ ] **Step 4: Run** `go test -short ./... && golangci-lint run ./...`. Tests that assert "no layout chosen is today's office" (for example in `cmd/snap/main_test.go`, `cmd/tuios-office/office_test.go` and `internal/scene/blueprint/office_test.go`) fail here by design: change each to assert `Compute` through the test-only yardstick of Task 2, and list each in the commit body. No assertion is dropped.
- [ ] **Step 5: Commit** `feat: with no layout chosen the office is the office files`

---

### Task 2: `Compute` leaves the product and stays as test code

**Files:**
- Modify: `internal/scene/layout/compute.go` and the placement code it alone uses (`decor.go`, `decor_place.go`, `fixtures.go`, `approach.go`, `pods.go` and the others the grep and the build show: those with no production caller once Task 1 is done), `cmd/layoutgen/main.go`, `cmd/layoutdiff/main.go`, `internal/scene/blueprint/closeness.go`, `internal/scene/layout/layouttest/random.go`
- Create or move: the code to a package only tests import (for example `internal/scene/layout/today`, with `Compute`, `FloorSeed` and `VariantName`), chosen by what the build shows to have no product caller

- [ ] **Step 1: Find the real callers.** Run the grep above and `go list -deps ./cmd/tuios-office | grep layout`; record what still reaches `Compute`. `layout.Lift`, `Differences`, `Build` and `Floor` stay in `layout`: the product uses them.
- [ ] **Step 2: Decide where the code goes** with the owner's agreement before moving: (a) a new package imported only from `_test.go` files and from the two dev commands, or (b) `_test.go` files in `layout` exported through `export_test.go`. (b) cannot be imported by `blueprint`'s tests, so the closeness ratchet and `cmd/layoutdiff` need (a). Plan for (a).
- [ ] **Step 3: Write the failing check**: a test that the production build of `cmd/tuios-office` does not link the today package (`go list -deps ./cmd/tuios-office` has no `layout/today`).
- [ ] **Step 4: Move the code** with its tests, change each import, and keep `layout.Differences`'s comparison unchanged.
- [ ] **Step 5: Decide `cmd/layoutgen` and `cmd/layoutdiff`**: both are developer tools that read `Compute`. They may import the test-only package since they are not the program; the commit body says so.
- [ ] **Step 6: Run** `go build ./... && go test -short ./... && golangci-lint run ./...`.
- [ ] **Step 7: Commit** `refactor: today's office code leaves the program and stays as the test yardstick`

---

### Task 3: The golden files and reference images run over the files

**Files:**
- Modify: `internal/scene/layout/golden_test.go`, `internal/scene/layout/testdata/floors.golden`, `floors-sweep.golden`, `internal/scene/office_files_test.go`, `internal/scene/outside_test.go`, `agents_test.go`, `text_test.go`, `engine_test.go`, `internal/refimg/refimg_test.go`, `internal/scene/blueprint/testdata/office-closeness.golden`

- [ ] **Step 1: Split the golden test in two.** The yardstick golden (today's code, test-only) keeps its files untouched. A new golden over `Scene("")` records the file offices, with its own file next to the old ones. Run both: the old passes unchanged; the new is written once with a flag of its own and its diff against the old shown to the owner as counts (floors changed, panes changed).
- [ ] **Step 2: Run the reference-image tests with no layout chosen** (they now draw the files). Floor 0 at the three reference panes passes unchanged (4B showed `Input.Layout = "office"` does). For any other image that differs, show it before and after to the owner; do not re-record without the owner's say.
- [ ] **Step 3: Run the lived-in tests** (agents seated, a stop rested at, no panic) with no layout chosen, floors 0 to 4 at the three reference panes.
- [ ] **Step 4: Run** `go test ./...` once without `-short` for the full sweeps.
- [ ] **Step 5: Commit** `test: the golden records and reference images run over the office files`

---

### Task 4: The README and the guide say so

**Files:**
- Modify: `README.md` (the Layouts section and the `--layout` line), `docs/LAYOUTS.md` (the lines saying the office with no layout is today's built-in one and the section "The `office` layout"), `docs/office-files-differences.md` (the hand-written closing paragraph "The default has not changed"), `docs/superpowers/plans/2026-11-28-layout-files-outcome.md`, `docs/superpowers/specs/2026-11-27-layout-files-design.md` ("Outcome", a short "Switched" paragraph with the date)

- [ ] **Step 1: Write the changes in plain words**: with no layout chosen the office is the layout `office`; `office` stays a name that can be chosen; the original procedural office exists only as test code; where the files differ from it, see `docs/office-files-differences.md`.
- [ ] **Step 2: Check** that every command in the README and `docs/LAYOUTS.md` still runs (`go run ./cmd/snap --cols 168 --rows 59 out.png`; the guide's example test if it has one) and that nothing says "the original office" as the default.
- [ ] **Step 3: Run** `go test -short ./... && golangci-lint run ./...`.
- [ ] **Step 4: Commit** `docs: the default office is the office files`
