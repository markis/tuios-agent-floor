# The Hawkthorne Room, Stage B: The Game's Doors, Plaque, Clock And Furniture Colours — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The `hawkthorne` theme's fittings are the fan game's: its double doors, its grey clock and a grey-blue plaque. The study room's furniture stays, recoloured in the game's browns, greys and maroon. Its shapes are Stage C's.

**Architecture:** No change to the program. Three new `.sprite` pieces (`greendale_door`, `greendale_clock`, `greendale_sign`), fifteen palette keys for the game's browns, greys and maroon, thirteen recoloured copies of the study room's and office's furniture sprites, the three deep-table sprites recoloured in place, and the theme's variants' furniture, runner and dust colours. The theme's old oak door and its sprite are removed.

**Tech Stack:** Go 1.27 (unchanged), no new dependency.

**Spec:** `docs/superpowers/specs/2026-11-29-hawkthorne-room-design.md`. The recipe and findings are in `docs/superpowers/plans/2026-11-29-hawkthorne-room-b-notes.md`.

## Global Constraints

- The `office` and `study-room` themes' frame nets, goldens and reference images stay byte-identical.
- The game's PNGs are not committed. The art is `.sprite` text, embedded.
- The game's art is CC BY-NC 4.0: `CREDITS.md` says what was taken and what was changed.
- The frame net is updated only by Task 6, with `-update-hawkthorne-frames`, and the diff is shown.
- `golangci-lint run ./...` at 0 issues; `gofmt -l .`, `go vet ./...` and `go mod tidy -diff` clean.
- Do not commit unless asked.

## Review Focus

1. **The door fills its slot.** `elevator_w` is 22, the window's own width, and the art is 22 by 26. Its leaves slide apart; the closed door is the game's double door with two dark diamonds.
2. **The plaque is a text box.** The brand is terminal text drawn over the art, not pixels; the art is only the bevel and the dark field the text sits on.
3. **The furniture is the study room's in the game's colours.** No shape has changed; the walnut and desk woods are the game's brown ramp, the metals its greys, the golds its pale panel, the reds its maroon.
4. **The recolour is the theme's only.** The office's and the study room's sprites are untouched; the copies live in the theme's `sprites/` and are named in its pack.
5. **The rest of the office.** `office` and `study-room` do not move.

---

### Task 1: The game's double doors

**Files:**
- Add: `assets/themes/hawkthorne/sprites/greendale_door.sprite`
- Modify: `assets/themes/hawkthorne/pack.toml` (`[room] elevator_w`, `[sprites.greendale_door]`, remove `[sprites.tall_oak_door]`)
- Remove: `assets/themes/hawkthorne/sprites/tall_oak_door.sprite`
- Modify: `assets/themes/hawkthorne/theme.toml` (the door part)

- [x] **Step 1: Assemble and halve the game's door.** Tiles 45 and 46 over 56 and 57 make the game's 48 by 48 double door; halve it by each 2 by 2 block's top-left pixel.
- [x] **Step 2: Crop and frame it.** Crop one column each side (22 wide), add two rows of light threshold and dark shadow (26 tall). Map the game's greys to the door's keys by brightness.
- [x] **Step 3: The three frames.** Split at the seam and slide each leaf 0, 3 and 7 columns outward, filling the opening with the passage key.
- [x] **Step 4: Fit the slot.** Set `[room] elevator_w = 22` (the window's width) and name the art `[sprites.greendale_door]`, three frames at `frame_ms = 999999`. Point `[parts.door]` at it and remove the old oak entry and sprite.

### Task 2: The plaque and the clock

**Files:**
- Add: `assets/themes/hawkthorne/sprites/greendale_sign.sprite`
- Add: `assets/themes/hawkthorne/sprites/greendale_clock.sprite`
- Modify: `assets/themes/hawkthorne/pack.toml`
- Modify: `assets/themes/hawkthorne/theme.toml` (`[parts.sign]`, `[parts.clock]`)

- [x] **Step 1: The plaque.** 30 by 8, the neon panel's size: the game's pale panel on the top and west bevel, its mid grey on the east, its dark grey under the foot, and a field of the room's darkest blue for the brand.
- [x] **Step 2: The clock.** 7 by 7, the office clock's size: the game's grey rim lit on the upper west, its pale face, its dark centre pin; the variant's hands turn from the middle.
- [x] **Step 3: Name them.** `[sprites.greendale_sign]`, `[sprites.greendale_clock]`; `[parts.sign]` a `sprite` with `ui.neon_brand` and `ui.neon_alert` inks; `[parts.clock]` `sprite-hands` with `office.clock_hand` and the study room's reaches.

### Task 3: The furniture, recoloured

**Files:**
- Add: `assets/themes/hawkthorne/sprites/{desk,desk_north,desk_front,desk_chair}.sprite` (from the study room)
- Add: `assets/themes/hawkthorne/sprites/study_{bookcase,chalkboard,quest_board,banner,candelabra,lectern,tea_cart,fern,chest}.sprite` (from the office)
- Modify: `assets/themes/hawkthorne/sprites/study_table_deep_{end_west,end_east,span}.sprite` in place
- Modify: `assets/themes/hawkthorne/pack.toml` (fifteen palette keys; `[animations]` and `[sprites]` entries)

- [x] **Step 1: The map.** The walnut ramp `Â Á À ä` and the desk wood `ψ d D O σ` go to the game's wood ramp (`#2f2220`, `#4a3428`, `#70584c`, `#8a6a55`, `#a88468`); the metals `$ Î î Í` to the game's greys; gold `Ä` to the game's pale panel; red `Ç ç` to the game's maroon. The greens, blues, purples, paper and flame colours stay.
- [x] **Step 2: Copy and remap.** Each source sprite is copied into the theme's `sprites/` with its pixel tokens remapped and a header note; the deep table's three are remapped in place.
- [x] **Step 3: Name them.** `[animations.desk*]` and `[sprites.study_*]` entries with the base's frame times, so the pack reads the theme's files.

### Task 4: The variants

**Files:**
- Modify: `assets/themes/hawkthorne/variants/day.toml`
- Modify: `assets/themes/hawkthorne/variants/night.toml`

- [x] **Step 1: Day.** The runner, area rug and furniture in the game's maroon, brown and greys; the magazines its blue; the paper and cups cool white; the walking dust grey.
- [x] **Step 2: Night.** The same colours, darker, under the variant's candlelight.

### Task 5: The tests

**Files:**
- Modify: `internal/scene/hawkthorne_test.go`

- [x] **Step 1: The room.** The sign and clock join the parts that are the game's; the door is `greendale_door`.
- [x] **Step 2: The variants.** Besides the surfaces, the furniture group, the runner and the day's walking dust are the room's; set them aside before comparing with the study room's.

### Task 6: The frame net and the gates

**Files:**
- Modify: `internal/scene/testdata/hawkthorne-frames.golden`

- [x] **Step 1: Look at the frames.** `HAWKTHORNE_FRAMES_DIR=... go test ./internal/scene -run TestTheHawkthorneThemeDrawsItsFrames -count=1`; view the three panes at noon and midnight, empty and with the cast.
- [x] **Step 2: Record the net.** `-update-hawkthorne-frames`; 30 lines, their hashes only.
- [x] **Step 3: The gates.** `go test -short ./...`, `golangci-lint run ./...`, `gofmt -l .`, `go vet ./...`, `go mod tidy -diff`.

### Task 7: Credits and documents

**Files:**
- Modify: `assets/themes/hawkthorne/CREDITS.md`
- Modify: `assets/themes/hawkthorne/theme.toml` (the header)
- Modify: `README.md`
- Modify: `docs/FOLLOW-UPS.md`
- Modify: `docs/superpowers/specs/2026-11-29-hawkthorne-room-design.md`

- [x] **Step 1: The credits.** The doors, clock and plaque are the game's; the furniture is the study room's, recoloured; the changes are listed.
- [x] **Step 2: The documents.** The theme's header, the README and the spec say the fittings are the game's and the furniture's shapes are Stage C's; the follow-up is Stage C.
