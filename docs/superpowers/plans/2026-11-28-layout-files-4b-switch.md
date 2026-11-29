# Layout Files, Stage 4B Switch: The Default Office Becomes The Office Files — Implementation Plan

Do not start before the owner has read docs/office-files-differences.md and said to switch.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** With no layout chosen, the office is the layout `office` (today's office as files), `layout.Compute` and the placement code it uses no longer ship in the program, and they remain as test-only code that the comparison and golden tests import.

**Architecture:** `blueprint.Scene("")` resolves as `office`. `Compute` and its placement code move out of the production build into code only tests import, so `layout.Differences`, the closeness ratchet and the file-office golden tests keep a yardstick. The golden and reference-image tests are re-recorded over the files. The README and `docs/LAYOUTS.md` say what the default is.

**Tech Stack:** Go 1.27, the repo's `layout`, `blueprint` and `scene` packages. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-27-layout-files-design.md`, "Outcome, 2026-11-28". Context: `docs/superpowers/plans/2026-11-28-layout-files-4b-office-files.md` and `docs/office-files-differences.md`.

## What the owner should expect on switching

The numbers are from `docs/office-files-differences.md` (`go run ./cmd/layoutdiff --full`, 2026-11-28): the sweep's 619 panes, 55x45 to 320x220 pixels, each floor 0 to 4 against its own variant's file, and a dozen panes past the sweep up to 1000x798 pixels (desk count only). Shares are given floor 0 to floor 4 (standard, senior, open-plan, lounge, dense).

- **Most agents sit at a different desk than before.** The desk count is today's on 97.4%, 97.4%, 99.8%, 100% and 98.9% of the sweep's panes, but every desk is at today's place in today's order on only 29.7%, 30.0%, 27.3%, 32.3% and 32.5%. On 44% to 56% of panes some desks stand elsewhere (331, 344, 274, 274 and 278 of 619); on another 14% to 28% they stand at today's places in another order (104, 89, 176, 145 and 140). The first six desks, the seats a floor's first agents take, are today's on only 30.0%, 30.4%, 27.3%, 53.3% and 44.4%. An agent's desk number names a different desk on the rest. `@desks pods`, the format's word for today's order, is used by none of the drawings (see the differences document, item 2).
- **Agents have other places to go.** The stops agents walk to (which pieces, and how many of each) differ from today's on 53%, 52%, 75%, 56% and 54% of panes (329, 322, 462, 347 and 335 of 619): a stop missing (no printer, phone booth or standing desk where today has one; on floor 2 at 274x148 the file has 7 stops where today has 18) or repeated (printers and standing desks copied with the desk tile: on floor 4 at 500x258, six printers and 18 standing desks where today has one and nine). Agents on such a floor have fewer or more places to visit than today. Furniture that is not a stop also repeats: three fish tanks and three floor lamps on a very wide pane.
- **Floors hold a different number of agents on large panes.** Past the sweep the files seat today's desk count on only 32 of the 60 floor-panes measured: on tall panes they seat more desks than today's (up to 54 more on floor 0 and 62 on floor 2 at 1000x798, about 8%), and the senior floor seats 7 to 10 fewer at three wide panes. A desk-count difference moves agents between floors. Within the sweep a few panes seat up to 7 fewer (16, 16, 1, 0 and 7 panes of 619).
- **Furniture differs** as the differences document lists: the lamp and couch a few columns off, plants and pod decor where the pane was drawn, some furniture repeating with the desk tile on wide panes, one desk column short at a few widths. At the three reference panes floor 0 is today's office exactly, and floors 1 to 4 are exact where each drawing was made.
- **The file offices get golden records of their own** (as built: `internal/scene/blueprint/testdata/office-floors.golden` and `office-floors-sweep.golden`); `internal/scene/layout/testdata/floors.golden` and `floors-sweep.golden` stay as they are and keep recording the original office. Reference images under `internal/refimg/testdata` hold at floor 0 (checked for the three panes in 4B); the others must be shown to hold or be re-recorded one by one with the owner's say.
- **Every user pays the files' cost**, the default office included: the program parses all 128 files as it starts (about 60 to 90 ms, from 0.2 ms with `open-floor` alone: 59 to 87 ms in three runs in the fix wave, 60 to 64 ms in the final review's, 2026-11-28) and grows by 44% (9,272,037 to 13,325,439 bytes, built at c9f751a and at the 4B fix wave's commit). That cost is paid already, switched or not. The files are kept by hand: the scripts that drew them are recorded only in the appendix of `docs/superpowers/plans/2026-11-28-layout-files-4b-method.md`.
- **The alternative it forecloses.** Keeping `Compute` as the default and the files as an option is the state today. After the switch the original, procedural office is only a test yardstick, and the way back is a revert of this plan's commits.

## Global Constraints

- `.golangci.yml` belongs to the owner. Never edit it. `golangci-lint run ./...` reports 0 issues after every task.
- No Rust, in any form. Tests never touch a live tuios daemon, sockets or tmux. Run `go test -short ./...`.
- A golden file or reference image changes only where a task says so, with the diff shown to the owner; never run `-update` or `-update-open-floor` blind.
- Work on a branch of its own, taken from `layout-files-4`. Commit after each task with the message the task gives.
- An untracked `.config/` directory at the repo root is not part of this work.

## Where `Compute` is used now

Found with `grep -rn "layout.Compute\|[^.]Compute(" --include='*.go'` on 2026-11-28 (the grep is the first step of Task 2 and must be re-run, as the tree will have moved):

- Product: `internal/scene/blueprint/bundled.go`, function `Scene` (`if name == "" { return layout.Compute(…) }`). It is reached by `internal/scene/engine.go` (`layoutFor`) and `internal/scene/floor/capacity.go` (`Capacities`), and `internal/tui/office.go` and `cmd/tuios-agent-floor/main.go` pass the layout name down.
- Tools: `cmd/layoutgen/main.go` (generates a file from today's office) and `cmd/layoutdiff/main.go` through `blueprint.Measure` in `internal/scene/blueprint/closeness.go`; `internal/scene/layout/layouttest/random.go` (random floors for tests).
- Tests: many test files call it, among them `internal/scene/layout/golden_test.go`, `build_test.go`, `same_test.go`, `digest_copy_test.go` and the `compute_test.go` family, `internal/scene/*_test.go`, `internal/tui/*_test.go`, `cmd/snap/main_test.go`, `cmd/tuios-agent-floor/office_test.go`, `internal/refimg` consumers (`internal/scene/outside_test.go`, `agents_test.go`, `text_test.go`, `engine_test.go`, `office_files_test.go`).

## Tasks

### Task 0 (a precondition): decide what happens on panes larger than 320x220 pixels

The sweep, the ratchet and every number in the differences document but its last table stop at 320x220 pixels; the app paints panes up to 1000x798 (1000 columns by 400 rows). Past the sweep the files seat today's desk count on only 32 of the 60 floor-panes the document measures, mostly more desks than today's on tall panes (up to 62 more) and fewer on the senior floor at wide ones (up to 10). After the switch that is the default office on every large terminal.

- [ ] **Step 1: Show the owner** the differences document's table "Panes larger than the sweep" and ask which of these to do before Task 1: (a) accept the large panes as they are, and say so in the README; (b) add drawings for tall panes (another level of each chain past 220 pixels tall, as the 166 level was added) and for the senior floor's wide panes, until the desk count there is today's, and widen the ratchet and `cmd/layoutdiff`'s large table to hold it; (c) keep `Compute` for panes past 320x220 (which keeps `Compute` in the program and defeats Task 2).
- [ ] **Step 2: Do what the owner chose**, test-first, and re-run `go run ./cmd/layoutdiff --full --out docs/office-files-differences.md`. Do not start Task 1 before this is settled.

### Task 1: The empty name resolves to `office`

**Files:**
- Modify: `internal/scene/blueprint/bundled.go` (`Scene`, `MinSize`, `Names` doc, the comments that say `""` is `layout.Compute`), `internal/scene/blueprint/bundled_test.go`, `internal/scene/engine.go` and `internal/scene/floor/capacity.go` (comments), `cmd/tuios-agent-floor/main.go` and `cmd/snap/main.go` (the help text "default: the original office")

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
- [ ] **Step 4: Run** `go test -short ./... && golangci-lint run ./...`. Tests that assert "no layout chosen is today's office" (for example in `cmd/snap/main_test.go`, `cmd/tuios-agent-floor/office_test.go` and `internal/scene/blueprint/office_test.go`) fail here by design: change each to assert `Compute` through the test-only yardstick of Task 2, and list each in the commit body. No assertion is dropped.
- [ ] **Step 5: Commit** `feat: with no layout chosen the office is the office files`

---

### Task 2: `Compute` leaves the product and stays as test code

**Files:**
- Modify: `internal/scene/layout/compute.go` and the placement code it alone uses (`decor.go`, `decor_place.go`, `fixtures.go`, `approach.go`, `pods.go` and the others the grep and the build show: those with no production caller once Task 1 is done), `cmd/layoutgen/main.go`, `cmd/layoutdiff/main.go`, `internal/scene/blueprint/closeness.go`, `internal/scene/layout/layouttest/random.go`
- Create or move: `Compute` and the placement code only it reaches, to a package only tests and the two developer commands import (for example `internal/scene/layout/today`), chosen by what the build shows to have no product caller

**What stays in the product, and why.** `layout.VariantName` stays in `layout`: the product calls it, since `blueprint.officeFile` (bundled.go) picks each floor's office file by it, and that is how `office` works with or without the switch. With it stay what it reads: `FloorSeed`, `floorVariantOf`, the `floorVariants` roster and the five variant constants. So `Compute` can move, and the floor-to-variant table cannot, unless it is copied into `blueprint`, which would make two definitions of the one table `FloorSeed`'s comment says every call site shares (not recommended). The variant methods that only `Compute` reads (`hasMeeting`, `midXPct` and the like) move with `Compute`; if Go's rules force the `floorVariant` type to stay where its methods are, the moved code takes a copy of the methods, or the type is exported from `layout` for the today package to extend with functions. Decide which with the build in front of you.

- [ ] **Step 1: Find the real callers.** Run the grep above and `go list -deps ./cmd/tuios-agent-floor | grep layout`; record what still reaches `Compute`. `layout.Lift`, `Differences`, `Build`, `Floor` and `VariantName` (with `FloorSeed` and the variant table) stay in `layout`: the product uses them.
- [ ] **Step 2: Decide where the code goes** with the owner's agreement before moving: (a) a new package imported only from `_test.go` files and from the two dev commands, or (b) `_test.go` files in `layout` exported through `export_test.go`. (b) cannot be imported by `blueprint`'s tests, so the closeness ratchet and `cmd/layoutdiff` need (a). Plan for (a).
- [ ] **Step 3: Write the failing check**: a test that the production build of `cmd/tuios-agent-floor` does not link the today package (`go list -deps ./cmd/tuios-agent-floor` has no `layout/today`), and that `layout.VariantName` still gives floors -3 to 12 what it gives now (the table in `TestTheOfficeLayoutGivesEachFloorItsVariant`).
- [ ] **Step 4: Move the code** with its tests, change each import, and keep `layout.Differences`'s comparison unchanged.
- [ ] **Step 5: Decide `cmd/layoutgen` and `cmd/layoutdiff`**: both are developer tools that read `Compute`. They may import the test-only package since they are not the program; the commit body says so.
- [ ] **Step 6: Run** `go build ./... && go test -short ./... && golangci-lint run ./...`.
- [ ] **Step 7: Commit** `refactor: today's office code leaves the program and stays as the test yardstick`

**As built (2026-11-28): no move. `Compute` stays in package `layout`, out of the program by the linker, and tests guard that.** Step 1's map showed the move does not pay:
- `Compute` and its placement code read 54 unexported names of `layout` that `Build`, the `Scene` readers, `Lift` or `VariantName` also use: `doorOf`, `connectedReach`, `topMarginOf`, `catalogEntry`, `centered`, `boxed`, the mask and wall helpers, and the variant type with its table. A `today` package would need every one of them exported.
- An internal test of `layout` cannot import a package that imports `layout`. So the 20 test files of `layout` that build `Compute`'s scenes to test `Build`, `Lift`, `Differences` and the digest (the golden records and the lift sweep among them) would have to be rewritten as external tests.

After Task 1 the linker already left `Compute` out of the program. Only values computed as the package started (`minLayoutW`/`H`, `seatDX`, `DeskGroundW`/`H`, `deskBandMinW`/`H`, `compactCounter`) still pulled some of its code in, through `seatsADesk` and `sofaSeatDX`. The owner's coordinator ruled for that route (option B). As built:
- those values are computed on use, with behaviour unchanged (`TestTodaysSmallestOfficeIsWhatItWas`; the golden records are byte-identical);
- `blueprint.Measure` takes the yardstick as a function, which `cmd/layoutdiff` and the tests pass;
- `TestOnlyTheTestsAndToolsNameTodaysOffice` and `TestNothingInLayoutCallsTodaysOffice` scan the source;
- `TestTheProgramLinksNoneOfTodaysOffice` builds `cmd/tuios-agent-floor` and `cmd/snap` and checks with `go tool nm` that neither links `Compute`'s code.

`cmd/layoutgen` and `cmd/layoutdiff` read `layout.Compute` as before. There is no `layout/today` package, so Step 3's `go list -deps` check is the symbol check.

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
