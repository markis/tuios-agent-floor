# The Hawkthorne Room, Stage C: The Game's Plants And Red Chairs — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The `hawkthorne` theme's room takes the fan game's tall plant, its potted plant and its red chairs. The game's table, couch and chair row are left: they do not fit the room's south strip.

**Architecture:** No change to the program. Two `.sprite` pieces from the game's `tallplant.png` and `plant.png` (the second at the fern's slot), four sage palette keys, two redrawn pieces (the desk chair and the fern) and one layout change: the west bookcases give way to the tall plant, which is placed as an optional piece. The frame net is recorded again.

**Tech Stack:** Go 1.27 (unchanged), no new dependency.

**Spec:** `docs/superpowers/specs/2026-11-29-hawkthorne-room-design.md`. The recipe and findings are in `docs/superpowers/plans/2026-11-29-hawkthorne-room-c-notes.md`.

## Global Constraints

- The `office` and `study-room` themes and layouts do not move.
- The game's PNGs are not committed; the art is `.sprite` text, embedded.
- CC BY-NC 4.0: `CREDITS.md` says what was taken and what was changed.
- The frame net is updated only by Task 5, with `-update-hawkthorne-frames`, and the diff is shown.
- `golangci-lint run ./...` at 0 issues; `gofmt -l .`, `go vet ./...` and `go mod tidy -diff` clean.
- Do not commit unless asked.

## Review Focus

1. **The tall plant fits the west wall.** `tallplant.png` halved is 12 by 48; its anchor is its top-left, so the layout places it at the top of its art and its pot lands on the south strip. The two west bookcases are removed to give it the wall.
2. **The plants are quantised, not blurred.** Halving takes each 2 by 2 block's top-left pixel; every pixel then goes to the nearest of four sages and three browns, so the leaves keep their shape at a handful of colours.
3. **The chairs are the game's red.** The desk chair is 8 by 5; the game's chair is 12 by 12 at half size, so its red back and seat are redrawn at the office's smaller chair.
4. **The layout still fits.** The tall plant is optional, its footprint is on the south strip, and the west bookcases' removal changes no seat or stop.
5. **The room's rest does not move.** The east bookcases, the chest, the lectern, the tea cart and the candelabras stay.

---

### Task 1: The plants

**Files:**
- Add: `assets/themes/hawkthorne/sprites/greendale_tall_plant.sprite`
- Modify: `assets/themes/hawkthorne/sprites/study_fern.sprite` (redrawn)
- Modify: `assets/themes/hawkthorne/pack.toml` (four sage keys, the sprite, the catalog entry)

- [x] **Step 1: The tall plant.** Halve `tallplant.png` (24 by 96) by each 2 by 2 block's top-left pixel and quantise to `ᚹ`-`ᚼ` (sages) and `ᚪ`/`ᚫ`/`ᚬ` (browns); 12 by 48.
- [x] **Step 2: The potted plant.** Draw the game's potted plant at the fern's 7 by 10: sage fronds over a brown pot, `plant.png`'s shape and colours.
- [x] **Step 3: Name them.** The four sage keys; `[sprites.greendale_tall_plant]` and `[furniture.greendale_tall_plant]` (visual 12 by 48, footprint 12 by 3, top-left).

### Task 2: The red chairs

**Files:**
- Modify: `assets/themes/hawkthorne/sprites/desk_chair.sprite`

- [x] **Step 1: Redraw.** The game's chair's red back and seat in the theme's maroon, its frame in the wood brown and its legs in the wood ink, at 8 by 5.

### Task 3: The layout

**Files:**
- Modify: `assets/layouts/hawkthorne.layout`

- [x] **Step 1: The legend.** Add `P  greendale_tall_plant optional 1`.
- [x] **Step 2: The west wall.** Remove the two west bookcases (`B` at column 0); place `P` at column 2, its top on the furniture row of the table's west end, so its 48-row art stands to the south strip.
- [x] **Step 3: Check the fits.** The tall plant is optional; its footprint is 12 by 3 at its pot, clear of the chest, lectern and lane. Run the layout's tests at the reference panes and the short sweep.

### Task 4: The tests and the frame net

**Files:**
- Modify: `internal/scene/testdata/hawkthorne-frames.golden`

- [x] **Step 1: The suite.** `go test -short ./...`; only the frame net fails.
- [x] **Step 2: Look at the frames.** `HAWKTHORNE_FRAMES_DIR=...` at the three panes, empty and with the cast; the tall plant at the west, the potted plant at the east, the red chairs under the north sitters.
- [x] **Step 3: Record the net.** 30 lines, the hashes only.
- [x] **Step 4: The gates.** `golangci-lint`, `gofmt`, `go vet`, `go mod tidy -diff`.

### Task 5: The credits and the documents

**Files:**
- Modify: `CREDITS.md`, `theme.toml`'s header, `README.md`, `docs/FOLLOW-UPS.md`, the spec, `docs/LAYOUTS.md`

- [x] **Step 1: The credits.** `tallplant.png`, `plant.png` and `chairs.png`; halved/quantised/redrawn; the west bookcases removed for the plant.
- [x] **Step 2: The documents.** The README and the theme header; the spec's Stage C as built and the rest; the follow-up's remaining table, couch and chair row; the layout guide's hawkthorne section.
