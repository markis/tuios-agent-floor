# The Hawkthorne Theme — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A theme `hawkthorne`, built on `study-room`, whose agents are the fan game's characters at half size (about 10 by 21) in all 13 poses, 34 cast entries in arrival order, with a taller door, a deeper table, its own layout and the game's credits.

**Architecture:**
- First the code learns figures of any size and palettes past 256 keys: frames index 16 bits, a loader check bounds figure frames by `[room]`, and the effects and layout spacings that assume 8 by 12 follow the frame or become `[room]` keys.
- A developer command, `cmd/png2sprite`, turns the game's sheets into `.sprite` drafts, touched up by hand.
- The theme is then data under `assets/themes/hawkthorne/`. The run stops for the owner to look at the study group's seven characters before the other 27 cast entries are made.

**Tech Stack:** Go 1.27, standard library only (`image/png` for the converter).

**Spec:** `docs/superpowers/specs/2026-11-28-hawkthorne-theme-design.md` (approved 2026-11-28). It builds on `docs/superpowers/specs/2026-11-28-themes-design.md` and the code of `docs/superpowers/plans/2026-11-28-themes-2-study-room.md`.

## Global Constraints

- `office` and `study-room` stay byte-identical: `theme-frames.golden`, `study-room-frames.golden`, every golden under `internal/scene/layout/testdata` and `internal/scene/blueprint/testdata`, and the reference images. No update flag is run except `-update-hawkthorne-frames`, once, in Task 10.
- `AGENTS.md` binds everything: `golangci-lint run ./...` at 0 issues (never edit `.golangci.yml`), `go test -short ./...`, `gofmt`, `go vet`, `go mod tidy -diff` clean; no tuios, sockets or tmux in tests; the dock and `--open` parse no theme; `internal/scene` reads no clock or files.
- No new Go dependency.
- The game's PNGs are never committed or embedded. They are read from `/tmp/claude-1000/-home-markis-src-tuios-agent-floor/27a92acc-30d8-42a2-85be-29ad4963513a/scratchpad/hawkthorne-src/repo` (`src/images/characters/<name>/<costume>.png`, 12 by 16 cells of 48 by 48; animation cells in `src/character_map.json`, 1-based column and row; costumes in `src/characters/<name>.json`).
- License: CC BY-NC 4.0 (the game's `LICENSING.md`; its README says CC BY-NC 3.0). The first commit that adds copied art also adds `assets/themes/hawkthorne/CREDITS.md`.
- The `study-room` theme stays original: no name or character from the show or the game in its files. Those names appear only under `assets/themes/hawkthorne/`, `assets/layouts/hawkthorne*.layout` and the tests and docs about them.
- The cast, in order: `jeff`, `britta`, `abed`, `troy`, `annie`, `shirley`, `pierce`, `dean`, `chang`, `buddy`, `vicki`, `garrett`, `leonard`, `fatneil`, `rich`, `vaughn`, `vicedean`, `duncan`, `gilbert`, `guzman`; then a second costume, from the show's own episodes, for each of `jeff`, `britta`, `abed`, `troy`, `annie`, `shirley`, `pierce`, `dean`, `chang`, `vicki`, `garrett`, `leonard`, `fatneil`, `vicedean`, in that order. 34 entries. No recolour sets.
- New palette keys come from U+1401–U+166C (Canadian syllabics), then U+1200–U+135A (Ethiopic), never a key a base uses.
- Branch `hawkthorne` from `main`. Parallel tasks run in worktrees off it. Commit after each task with the message it gives.

## Review Focus

1. **A figure frame larger than its theme's `[room]` says.** It is refused at load, naming the character, the pose and the size, never drawn wrong (Task 2).
2. **A full table.** With every desk taken, no seated agent covers another, and no sitter is pushed off its seat by the top of the canvas (Task 7).
3. **An agent in the doorway.** It never stands taller than the door it comes through (Task 7).
4. **The 35th agent, and a subagent.** The 35th wears Jeff again; a subagent wears its parent's character and costume, with a cap on its head in every pose (Tasks 6 and 9).
5. **The theme on another layout, and the layout under another theme.** `--theme hawkthorne --layout office` draws without a panic; `--layout hawkthorne` under `office` is set aside and the office starts (Task 7).

---

### Task 1: Palettes past 256 keys (parallel with Tasks 2–5)

**Files:** Modify `internal/scene/art/{palette,frame,format,pack,blit}.go` and whatever else holds a frame's indices; their tests.

**Interfaces:**
- Produces: `art.PaletteCapacity = 1 << 16`. A frame's indices are `[]uint16`. A palette of more keys is refused with today's `errPaletteKeys` message, its number updated.

- [ ] **Step 1: Write the failing tests** in `internal/scene/art`:
  - `TestAFrameIndexesPastTheTwoHundredFiftySixthKey`: a pack whose palette has 300 keys decodes a frame drawn with the 300th key, and the blitted pixel is that key's colour.
  - `TestAPaletteOfMoreKeysThanAFrameCanIndexIsAnError`: 65 537 keys, and the error wraps `errPaletteKeys`.
  - `TestARecolourReachesAKeyPastTheTwoHundredFiftySixth`: replacing the 300th key's colour recolours its pixels.
- [ ] **Step 2: Run** `go test -short ./internal/scene/art/` and see them fail.
- [ ] **Step 3: Widen the index** to `uint16` everywhere a frame stores or reads one.
- [ ] **Step 4: Run** the art tests, then `go test -short ./...` (both frame nets and every golden pass unchanged), and lint.
- [ ] **Step 5: Commit** `feat: a palette can hold more than 256 keys`

---

### Task 2: Figure frames bounded by the room (parallel with Tasks 1, 3–5)

**Files:** Modify `internal/scene/world/world.go` (`checkCast` or beside it), `internal/scene/world/figures.go`; tests in `internal/scene/world`.

**Interfaces:**
- Consumes: `art.Room.CharacterSpriteW`, `CharacterSpriteH`; the pack's frames for each pose's art.
- Produces: `world.Load` refuses a theme where any frame of any figure pose, of either kind, is wider than `character_sprite_w` or taller than `character_sprite_h`. The error is the existing `invalid` with key `characters` (item = the character's index + 1) or `poses`, and its message reads `"wren" draws walking 9x12, past the room's 8x12`.

- [ ] **Step 1: Write the failing tests:**
  - `TestAFigureFrameWiderThanTheRoomIsRefused`: a copy of the study room whose `wren_walking.sprite` gains a column; the error names `wren`, `walking` and `9x12`.
  - `TestAFigureFrameTallerThanTheRoomIsRefused`: the same with a row added to a seated frame.
  - `TestTheOfficeAndStudyRoomFiguresFitTheirRoom`: both load (the office's typing 8 by 11 and back-on-couch 8 by 9 pass).
- [ ] **Step 2: Run** `go test -short ./internal/scene/world/` and see the first two fail.
- [ ] **Step 3: Implement the check.**
- [ ] **Step 4: Run** `go test -short ./...` and lint.
- [ ] **Step 5: Commit** `feat: a theme's figures may be no larger than its room says`

---

### Task 3: Effects follow the frame (parallel with Tasks 1, 2, 4, 5)

**Files:** Modify `internal/scene/figure/effects.go`; tests in `internal/scene/figure`.

**Interfaces:**
- Produces, with `W` the frame's width and `top` its topmost opaque row:
  - the dust's foot columns: east `W - 2`, west `1` (today's `dustEastCol = 6`, `dustWestCol = 1` at 8 wide);
  - the question mark: centred over the frame, its row 5 above `top` (today `X+2`, `Y-5`);
  - the sleeping z: its column `W - 3` from the frame's left (today `X+5`), rising from `top` (today from the frame's first row).

  The spec says the z rises "from the head mark". The topmost opaque row is that rule without needing a mark on every sleeping frame, and it gives today's pixels where today's frames start at their first row.

- [ ] **Step 1: Write the failing tests:**
  - `TestTheDustRisesUnderATallFiguresFeet`: a 10 by 21 walking frame raises dust at columns 8 and 1, and mirrored at 1 and 8.
  - `TestTheQuestionMarkCentresOverAWideFigure`: over a 10-wide frame, one column right of where it sits over an 8-wide one.
  - `TestTheSleepingZRisesFromAPaddedFigure`: a sleeping frame with four transparent rows on top puts the z four rows lower than one without.
  - `TestTodaysEffectsDoNotMove`: for every pose frame of the office and the study room, the dust, the question mark and the z land where today's constants put them.
- [ ] **Step 2: Run** `go test -short ./internal/scene/figure/` and see the first three fail.
- [ ] **Step 3: Implement it.**
- [ ] **Step 4: Run** `go test -short ./...` (both frame nets unchanged) and lint.
- [ ] **Step 5: Commit** `feat: dust, the question mark and the sleeping z follow the figure's frame`

---

### Task 4: Layout spacings as room keys, and a sofa check (parallel with Tasks 1–3, 5)

**Files:** Modify `internal/scene/art/room.go`, `internal/scene/art/furniture.go`, `internal/scene/layout/{decor,pods,rooms,decor_place}.go`, `assets/themes/office/pack.toml` (`[room]`); tests in `art` and `layout`.

**Interfaces:**
- Produces new `art.Room` fields, with these keys and values in the office's `[room]`:

  | Field | Key | Office value | Replaces |
  | --- | --- | --- | --- |
  | `SeatNudgePx` | `seat_nudge_px` | 2 | `seatNudgePx`, `layout/decor.go` |
  | `ChairBackTopDY` | `chair_back_top_dy` | 6 | `chairBackTopDY`, `layout/pods.go` |
  | `MeetingChairTableDX` | `meeting_chair_table_dx` | 9 | `meetingChairTableDX`, `layout/rooms.go` |
  | `PodDecorBaseDY` | `pod_decor_base_dy` | 4 | `podDecorBaseDY`, `layout/pods.go` |

- Produces: the pack refuses, at load, a catalog whose `MeetingSofaBody` entry (the one `seatDX` reads) has other than three seats, with the file and line. `seatDX`'s panic stays as the invariant the loader now guarantees.

- [ ] **Step 1: Write the failing tests:**
  - `TestTheOfficeRoomHoldsTodaysLayoutSpacings`: the four fields read 2, 6, 9 and 4.
  - `TestTheSeatNudgeComesFromTheRoom`: with `SeatNudgePx = 0`, every seated desk position is the un-nudged one, for 50 seeds.
  - `TestAMeetingSofaWithoutThreeSeatsIsALoadError`: an overlay pack giving the sofa two seats fails `art.LoadPackOver` with its file and line.
- [ ] **Step 2: Run** the art and layout tests and see them fail.
- [ ] **Step 3: Implement it.** Every reader takes the value from the pack's `Room()`.
- [ ] **Step 4: Run** `go test -short ./...` (every golden, closeness number and frame net unchanged) and lint.
- [ ] **Step 5: Commit** `feat: the seat nudge, chair back, meeting chairs and pod decor spacing are room keys`

---

### Task 5: `cmd/png2sprite` (parallel with Tasks 1–4)

**Files:** Create `cmd/png2sprite/{main.go,convert.go,convert_test.go}`.

**Interfaces:**
- Produces a developer command:

      go run ./cmd/png2sprite --sheet FILE.png [--cell 48x48] --frames "C,R C,R ..." \
          [--size WxH] [--merge 6] [--palette pack.toml ...] [--keys U+1401-U+166C,U+1200-U+135A] \
          [--head front|back|side|crown] --name NAME [--comment TEXT] -o DIR
      go run ./cmd/png2sprite --sheet FILE.png --frames "..." --measure

  - It cuts the named cells (1-based, as `character_map.json` writes them) and merges near-duplicate colours: two colours whose channels all differ by at most `--merge` become the more frequent one.
  - It halves each cell, taking each 2 by 2 block's most common opaque colour. A block with no opaque pixel stays transparent. The darkest colour present wins a tie, so outlines stay closed.
  - It crops every frame to one box of `--size` (default: the union of the frames' opaque boxes), feet on the last row, centred on the union's middle.
  - It reuses the key of a colour already in any `--palette` file (its `[palette]` table, exact match after merging). Each new colour takes the next key of `--keys` that none of those palettes uses, and running out is an error.
  - It writes `DIR/NAME.sprite`, one `@frame` per cell in order, with `@mark head.<view>` set on the topmost opaque row's middle column, two rows down. It prints the new palette lines (`"ᐁ" = "#f5dec2"`) on stdout.
  - `--measure` prints the union opaque box at half size, `WxH`, and writes nothing.

- [ ] **Step 1: Write the failing tests** over synthetic images built in the test (no game files):
  - `TestHalvingKeepsAClosedOutline`: an 8 by 8 one-pixel ring halves to a 4 by 4 ring with no gap.
  - `TestNearDuplicateColoursMergeIntoOneKey`: (245,222,194) and (244,222,193) give one key at `--merge 6`, two at `--merge 0`.
  - `TestAColourThePaletteHasKeepsItsKey`.
  - `TestNewKeysSkipThoseThePaletteUses`, and `TestRunningOutOfKeysIsAnError`.
  - `TestTheFeetLandOnTheLastRow`: frames of different heights share the box, each one's lowest opaque row on the last.
  - `TestTheWrittenSpriteDecodes`: the output, with the printed palette lines in a temporary pack, loads through `art.LoadPack` and draws the expected pixels.
- [ ] **Step 2: Run** `go test -short ./cmd/png2sprite/` and see them fail.
- [ ] **Step 3: Implement it.** Pure functions in `convert.go`; `main.go` parses flags and does the file work.
- [ ] **Step 4: Run** the tests, `go test -short ./...` and lint. Then run `--measure` over Jeff's base sheet and check the result is about 10x21.
- [ ] **Step 5: Commit** `feat: png2sprite, a developer command that turns a sprite sheet into .sprite frames`

---

### Task 6: The theme, Jeff, the credits and a cast sheet (after Tasks 1, 2, 3 and 5)

**Files:**
- Create:
  - `assets/themes/hawkthorne/{theme.toml,pack.toml,CREDITS.md}`, `sprites/jeff_*.sprite`, `variants/{day,night}.toml` (copies of the study room's);
  - `cmd/castsheet/main.go`;
  - `internal/scene/hawkthorne_test.go`;
  - `docs/superpowers/plans/2026-11-28-hawkthorne-theme-notes.md`.

**Interfaces:**
- Consumes: `png2sprite` (Task 5), 16-bit palettes (Task 1), the size check (Task 2).
- Produces:
  - The theme: `base = "study-room"`, `layout = "study-room"` for now (Task 7 makes it `hawkthorne`), variants `["day", "night"]`. `[figures]` is `kind = "characters"` with cast entry `jeff`, `recolour_keys = []`, `recolour_sets = []`, and four `cap_inks` that stand off the cast's hair and headwear.
  - `pack.toml` holds the new palette keys and the `[room]` figure keys: `character_sprite_w` and `character_sprite_h` are the largest box `png2sprite --measure` reports over every cast entry's frames (all 34, so later characters fit), and `walking_y_off`, `seat_render_y_off`, `desk_walk_y_off`, `desk_walk_y_off_back` and `seated_z_off` fit Jeff on the study room's chairs.
  - Sprites are named `<entry>_<pose>`. A second costume's entry is `<name>_<costume>`, for example `jeff_astronaut`.
  - `cmd/castsheet`: `go run ./cmd/castsheet --theme NAME[/VARIANT] [--scale 4] out.png` draws every cast entry of a theme in every pose, frame 0 of each, one row per entry, labelled by name.
  - The notes file's "Recipe" section, which Tasks 8 and 9 follow. It gives:
    - the pose map: each pose's game cells, crop and head view;
    - the `png2sprite` flags;
    - the touch-ups made by hand;
    - the poses drawn by hand or aliased.

- [ ] **Step 1: Write the failing tests** in `hawkthorne_test.go`:
  - `TestTheHawkthorneThemeLoads`: base `study-room`, variants `day` and `night`.
  - `TestTheHawkthorneCastBeginsWithJeff`.
  - `TestEveryHawkthorneFrameHasAHeadMark`: every frame of every pose of every entry, so a subagent's cap always lands.
  - `TestTheHawkthorneCreditsShipWithTheTheme`: `themes/hawkthorne/CREDITS.md` in `assets.FS` contains `Project Hawkthorne`, `https://github.com/hawkthorne/hawkthorne-journey`, `CC BY-NC 4.0`, `https://creativecommons.org/licenses/by-nc/4.0/` and `non-commercial`, and says what was changed.
- [ ] **Step 2: Choose each character's second costume** by the rule (the show's own episodes; the list in the Global Constraints), and record the 14 choices in the notes file. Then **measure** all 34 entries with `--measure` and set the room's figure size.
- [ ] **Step 3: Convert Jeff in all 13 poses** with `png2sprite`, starting from the spec's pose table. Use `towards` for poses that face us. Find the back views among `gaze*` and `profileaway`. Cut seated frames to rest on the chair (as tall as the walking frame less the rows the desk hides, padded with transparent rows on top).
- [ ] **Step 4: Touch up by hand** until the face reads at ×1 and ×4: two eyes, the hairline clear of the face.
- [ ] **Step 5: Write `CREDITS.md`, `cmd/castsheet` and the recipe.**
- [ ] **Step 6: Look.**
  - Draw `go run ./cmd/castsheet --theme hawkthorne out.png`.
  - Draw `go run ./cmd/snap --theme hawkthorne --agents 1 ...` at the three reference panes, at noon and midnight.
  - Fix until Jeff reads as the game's Jeff in every pose.
  - Keep the PNGs in the plan workspace.
- [ ] **Step 7: Run** `go test -short ./...` (the office and study-room nets unchanged) and lint.
- [ ] **Step 8: Commit** `feat: the hawkthorne theme, with Jeff and the game's credits`

---

### Task 7: The door, the deeper table and the hawkthorne layout (after Tasks 4 and 6; parallel with Task 8)

**Files:**
- Create: `assets/layouts/hawkthorne.layout`, plus fallbacks `hawkthorne-2.layout`, … as small panes need them. Also `assets/themes/hawkthorne/sprites/{tall_oak_door,study_table_deep_end_west,study_table_deep_end_east,study_table_deep_span}.sprite`.
- Modify: `assets/themes/hawkthorne/{theme.toml,pack.toml}`, `internal/scene/hawkthorne_test.go`, and any layout sweep that checks every layout file against the office's pack.

**Interfaces:**
- Consumes: the `[room]` keys of Task 4, and the figure size of Task 6.
- Produces:
  - `layout = "hawkthorne"` in the theme.
  - Its door part's sprite is `tall_oak_door`, with `elevator_w` and `elevator_h` to match, `elevator_h` greater than `character_sprite_h`.
  - Catalog entries `study_table_deep_end_west`, `study_table_deep_end_east` and `study_table_deep_span`, in the theme's pack only, drawn in the study room's wood keys with no new palette key.
  - The table is facing pairs of desks about twice the study room's six rows apart, joined by the deep pieces.
  - Room values for `desk_walk_y_off`, `desk_walk_y_off_back`, `chair_back_top_dy` and `seat_nudge_px` that fit 10-wide, 21-tall sitters.
  - A layout whose pieces only its theme's pack has is checked against that pack wherever the tests sweep every layout file.

- [ ] **Step 1: Write the failing tests:**
  - `TestNoHawkthorneSitterCoversAnother`: at every pane of the short sweep where the layout builds, with every desk taken, no two seated agents' frames overlap, and no sitter's top-left was clamped at row 0.
  - `TestTheHawkthorneDoorStandsTallerThanItsAgents`: `elevator_h > character_sprite_h`, and at every pane where the layout builds, the door's top is inside the wall band.
  - `TestTheHawkthorneLayoutBuildsOrFallsBack`: over the short sweep, every pane builds, falls back or reads too small, with no panic.
  - `TestHawkthorneOnTheOfficeLayoutDraws`: `--layout office` under `hawkthorne` renders a frame at the reference panes with no panic.
  - `TestTheHawkthorneLayoutIsSetAsideUnderTheOffice`: `blueprint.Check(officePack, "hawkthorne")` fails, and the office theme still loads and draws.
- [ ] **Step 2: Run** them and see the first two fail.
- [ ] **Step 3: Draw the door and the deep table pieces, and write the layout** from `study-room.layout`, its comment saying what changed and why.
- [ ] **Step 4: Look:** `snap --theme hawkthorne --agents 7` and `--agents 12` at the three reference panes, day and night. A full table reads as one table, and every face shows.
- [ ] **Step 5: Run** `go test -short ./...` and lint.
- [ ] **Step 6: Commit** `feat: the hawkthorne layout, with a deeper table and a door the agents fit`

---

### Task 8: The rest of the study group (after Task 6; parallel with Task 7)

**Files:** Create `assets/themes/hawkthorne/sprites/{britta,abed,troy,annie,shirley,pierce}_*.sprite`. Modify `assets/themes/hawkthorne/{theme.toml,pack.toml}` and `internal/scene/hawkthorne_test.go`.

**Interfaces:**
- Consumes: the recipe in the notes file (Task 6).
- Produces: cast entries 2–7 in their base costumes. No change to `[room]` or the layout.

- [ ] **Step 1: Write the failing test** `TestTheHawkthorneCastBeginsWithTheStudyGroup`: the first seven entries are `jeff`, `britta`, `abed`, `troy`, `annie`, `shirley`, `pierce`.
- [ ] **Step 2: Convert and touch up each character** by the recipe. Note in the recipe anything new a character needed.
- [ ] **Step 3: Look:** the cast sheet at ×4, and `snap --theme hawkthorne --agents 7` at the reference panes. Every character is told apart from the others at ×1.
- [ ] **Step 4: Run** `go test -short ./...` and lint.
- [ ] **Step 5: Commit** `feat: the study group joins Jeff in the hawkthorne theme`

---

### Checkpoint: the owner looks at the art

The run stops here (the owner's choice, in the spec). The controller merges Tasks 7 and 8 into `hawkthorne` and draws:
- the cast sheet of the seven at ×4;
- `snap --theme hawkthorne` with 7 agents and one subagent, at the three reference panes, at noon, dusk and midnight.

It sends them to the owner and waits. The owner's changes to the style go into the recipe and the seven characters before Task 9.

---

### Task 9: The other 27 cast entries (after the checkpoint)

**Files:** Create the remaining sprites. Modify `assets/themes/hawkthorne/{theme.toml,pack.toml}` and `internal/scene/hawkthorne_test.go`.

**Interfaces:**
- Consumes: the recipe, with the owner's changes.
- Produces: the full 34-entry cast of the Global Constraints, each second costume the one Task 6 recorded in the notes file.
- The controller may split this task across two implementers. One takes the base costumes and keys from U+1401 onward, the other the second costumes and keys from U+1200 onward, so no key is taken twice. The cast is merged in the order above.

- [ ] **Step 1: Write the failing tests:**
  - `TestTheHawkthorneCastIsThirtyFourInOrder`: the exact list of names.
  - `TestTheThirtyFifthAgentWearsJeffAgain`: through the engine's cast, the 35th main agent draws `jeff`'s art.
  - `TestAHawkthorneSubagentWearsItsParentsCostume`: a subagent of the 21st agent draws `jeff_astronaut`'s art (or whichever second costume is first), with a cap.
- [ ] **Step 2: Convert and touch up each entry** by the recipe.
- [ ] **Step 3: Look:** the whole cast sheet at ×4. No two entries are mistaken at ×1.
- [ ] **Step 4: Run** `go test -short ./...` and lint.
- [ ] **Step 5: Commit** `feat: the whole hawkthorne cast, with a second round in costume`

---

### Task 10: The frame net and the docs (after Task 9)

**Files:**
- Create: `internal/scene/testdata/hawkthorne-frames.golden`.
- Modify: `internal/scene/hawkthorne_test.go`, `README.md`, `AGENTS.md`, `docs/LAYOUTS.md`, `docs/FOLLOW-UPS.md`, and the spec, which gains an "As built" section.

**Interfaces:**
- Produces:
  - `TestTheHawkthorneThemeDrawsItsFrames`, the flag `-update-hawkthorne-frames`, and the env `HAWKTHORNE_FRAMES_DIR`, as the study room's net does. It covers both variants × `themePanes` × `themeMoments`, with the study room's net cast (`studyRoomCast`).
  - Docs:
    - the README's Themes section names `hawkthorne` and points to its `CREDITS.md`, and says the theme is made for its own layout;
    - `AGENTS.md` lists the theme, `png2sprite` and `castsheet` under developer commands, and the new flag in the golden-file table;
    - `docs/LAYOUTS.md` names the hawkthorne layout;
    - `FOLLOW-UPS.md` drops "Copy the fan game's sprites" and the 228-of-256 line, and adds "The game's own room for the hawkthorne theme" (the spec's non-goal).

- [ ] **Step 1: Write the net test** and run it to see it fail with no golden.
- [ ] **Step 2: Record the net** with `-update-hawkthorne-frames`, once, after looking at a sample of its frames. Show the file's line count (30).
- [ ] **Step 3: Update the docs.**
- [ ] **Step 4: Run** all three nets, every golden, the full `go test -short ./...`, `go test -race -count=1 ./...` and lint.
- [ ] **Step 5: Commit** `test: the hawkthorne theme's frame net; docs: the hawkthorne theme`
