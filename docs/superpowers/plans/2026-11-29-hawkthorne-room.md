# The Hawkthorne Room, Stage A: The Game's Wall, Windows And Floor — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The `hawkthorne` theme's room takes the fan game's study room: its blue diamond wallpaper over a grey skirting, its grey venetian blinds, its purple carpet, at half size and seamless, drawn as `.sprite` art. The furniture, door, sign and clock stay the study room's until Stage B.

**Architecture:** No change to the program. Three `.sprite` files in `assets/themes/hawkthorne/sprites/`, nine palette keys in the theme's `pack.toml`, three `[sprites]` entries, three `[parts]` overrides in the theme's `theme.toml`, and the room's colours in its two variants. The existing `tiles` floor and wall kinds and the `sprite` window kind draw them. The theme's load test learns the room's parts and colors.

**Tech Stack:** Go 1.27 (unchanged), no new dependency.

**Spec:** `docs/superpowers/specs/2026-11-29-hawkthorne-room-design.md`. The recipe and the findings are in `docs/superpowers/plans/2026-11-29-hawkthorne-room-notes.md`.

## Global Constraints

- The `office` and `study-room` themes' frame nets, goldens and reference images stay byte-identical.
- The game's PNGs are not committed. The art is `.sprite` text, embedded.
- The game's art is CC BY-NC 4.0: `assets/themes/hawkthorne/CREDITS.md` carries the credit, the license link and the statement of changes.
- The frame net `internal/scene/testdata/hawkthorne-frames.golden` is updated only by this plan's Task 4, with `-update-hawkthorne-frames`, and the diff is shown.
- `golangci-lint run ./...` at 0 issues; `gofmt -l .`, `go vet ./...` and `go mod tidy -diff` clean.
- Do not commit unless asked.

## Review Focus

1. **The half-size rule.** One office pixel is two game pixels: the wallpaper's diamonds are six pixels apart, the blinds' slats are one pixel, the carpet's weave is one pixel. Halving by a 2 by 2 block would flatten the wallpaper and the blinds; they are redrawn.
2. **The seams.** The wall tile repeats along the band and upward; the carpet repeats both ways. Any visible seam is a bug.
3. **Tall windows.** A window taller than the blinds art repeats one row; the art is 80 rows so the reference panes and a 160-row terminal do not repeat it. The headrail is the fallback above that.
4. **The sky.** The blinds' glass rows show the view between the side frames. At noon the slats' gaps are honey; at midnight, blue.
5. **The rest of the office.** `office` and `study-room` do not move.

---

### Task 1: The room's art and its palette

**Files:**
- Add: `assets/themes/hawkthorne/sprites/greendale_wall.sprite`
- Add: `assets/themes/hawkthorne/sprites/greendale_carpet.sprite`
- Add: `assets/themes/hawkthorne/sprites/blinds.sprite`
- Modify: `assets/themes/hawkthorne/pack.toml` (the palette and `[sprites]`)

**Interfaces:**
- Consumes: `art.ParseSprite`'s `.sprite` format (frames, `@mark`, one character a colour, `.` transparent); the `tiles` and `sprite` art kinds.
- Produces: the pieces `greendale_wall`, `greendale_carpet` and `blinds`, and the palette keys U+16A0-U+16A8.

- [x] **Step 1: Cut the source tiles.** From `greendale-interior.png` at commit `158021f53198dbbb0b7363970ab198057a982229`: tile 3 (the wallpaper), tile 15 (the carpet), tile 28 (the wall's foot and skirting) and tile 5 (the blinds' slats and frame). Tile numbers count from 1, left to right then down, 11 to a row.
- [x] **Step 2: Draw the carpet at half size.** Halve tile 15 by each 2 by 2 block's most common colour: 12 by 12, its two purples in the new keys.
- [x] **Step 3: Redraw the wallpaper at half size.** Draw a 12 by 12 tile with the game's diamond lattice six pixels apart and one pixel thick, in the wallpaper's two colours; append four rows of skirting from tile 28's foot; mark the lattice's last row `repeat_y`.
- [x] **Step 4: Draw the blinds.** Draw a 22 by 80 window: a one-pixel frame, then three-row periods of a lit slat, a shaded slat and a row of glass. Mark a slat column `stretch_x` and the first slat row `stretch_y`.
- [x] **Step 5: Name the colours.** Add the nine palette keys under a "the room" heading in the pack's `[palette]`, with the tileset's path in the heading, and the three `[sprites.*]` entries.

### Task 2: The theme's parts and variants

**Files:**
- Modify: `assets/themes/hawkthorne/theme.toml`
- Modify: `assets/themes/hawkthorne/variants/day.toml`
- Modify: `assets/themes/hawkthorne/variants/night.toml`

**Interfaces:**
- Consumes: the pieces and keys from Task 1.
- Produces: `[parts.floor]`, `[parts.wall]` and `[parts.window]` naming them; the room's colours in both variants' `[surface]` and `[office]` tables.

- [x] **Step 1: Override the three parts.** `floor` and `wall` stay `kind = "tiles"` with `greendale_carpet` and `greendale_wall`; `window` stays `kind = "sprite"` with `blinds`. Comment what each is and that the furniture, sign, clock and light stay the study room's.
- [x] **Step 2: Take the room's colours into the variants.** Set `surface.wall`, `wall_trim`, `carpet_base`, `carpet_light`, `carpet_dark`, `window_frame`, `bg_fallback`, the office's room trim and `shadow` from the game's palette, in both day and night; keep each variant's light.
- [x] **Step 3: Look at it.** `go run ./cmd/snap --theme hawkthorne/day --cols 168 --rows 58 --agents 8` and the night variant; check the seams, the blinds and the sky.

### Task 3: The credits and the documents

**Files:**
- Modify: `assets/themes/hawkthorne/CREDITS.md`
- Modify: `assets/themes/hawkthorne/theme.toml` (the header)
- Modify: `README.md` (the theme's paragraph)
- Modify: `docs/FOLLOW-UPS.md` (the room's entry)

**Interfaces:** none.

- [x] **Step 1: The credits.** Add the room's paragraph: the tileset's path and commit, the license, the tiles used, the carpet halved, the wallpaper and blinds redrawn and why, the blinds left open, and that the furniture is still the study room's.
- [x] **Step 2: The theme's header and the README.** Say the room's surfaces are the game's and the rest is the study room's.
- [x] **Step 3: The follow-up.** Replace the "game's own room" entry with what Stage A did and what Stage B leaves.

### Task 4: The load test, the frame net and the gates

**Files:**
- Modify: `internal/scene/hawkthorne_test.go`
- Modify: `internal/scene/testdata/hawkthorne-frames.golden`

- [x] **Step 1: Teach the load test the room.** `TestTheHawkthorneThemeLoads` held that the variants were copies of the study room's and every part but the door was too. Split it: one test for the theme and its variants' names; one for the variants, which now differ from the study room's in their names and the room's colors (surface, office trim and shadow); one for the parts, of which floor, wall, window and door are the theme's and the rest are the study room's.
- [x] **Step 2: Confirm only the theme's net moves.** Run the three frame-net tests without the update flag: `TestTheHawkthorneThemeDrawsItsFrames` fails; `TestEveryVariantDrawsTodaysFrames` and `TestTheStudyRoomDrawsItsFrames` pass.
- [x] **Step 3: Look at the frames.** `HAWKTHORNE_FRAMES_DIR=/tmp/opencode/hawkframes go test ./internal/scene -run TestTheHawkthorneThemeDrawsItsFrames -count=1`, then view the three panes at noon and midnight. Check the room, not just the hash.
- [x] **Step 4: Record the net.** `go test ./internal/scene -run TestTheHawkthorneThemeDrawsItsFrames -update-hawkthorne-frames -count=1`, and show the golden's diff: 30 lines, all 30 frames, their hashes only.
- [x] **Step 5: The gates.** `go test -short ./...` (2,807 passed), `golangci-lint run ./...` (0 issues), `gofmt -l .`, `go vet ./...`, `go mod tidy -diff` clean.
