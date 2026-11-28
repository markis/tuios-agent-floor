# Themes, Stage 2: Art Parts, Characters And The Study-Room Theme — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A second theme, `study-room`, built on `office`. It has its own floor, walls, windows, door, sign, clock, desks and chairs, seven original characters handed out by arrival order, and two colour variants. It is chosen with `theme = "study-room"` or `"study-room/night"`.

**Architecture:**
- Stage 1 left every part as a named kind with data. Stage 2 adds the art kinds (tiles, sprite frames, a sprite sign, a sprite clock face) beside the computed kinds.
- It adds a pack overlay, so a theme's pack takes its base's and replaces or adds by name.
- It adds a `characters` figures kind, with an in-memory arrival table in the engine.
- The study-room theme is then data under `assets/themes/study-room/`, using the art drawn ahead in `art/study-room/` (worktree branch from the art task, merged in Task 1).

**Tech Stack:** Go 1.27, no new dependency.

**Spec:** `docs/superpowers/specs/2026-11-28-themes-design.md` (approved 2026-11-28). This plan builds on `docs/superpowers/plans/2026-11-28-themes-1-office.md`, and the names it consumes are that plan's Produces blocks.

## Global Constraints

- Everything in stage 1's Global Constraints still binds. In particular:
  - the `office` theme's frames (`theme-frames.golden`), the reference images and every golden stay byte-identical;
  - no exported field is added to `layout.Fixture`;
  - theme files never panic the office;
  - the dock and open processes parse no theme.
- The `study-room` theme's art is original. No names, logos or characters from the TV show or the fan game appear in any file, sprite name, comment or theme name.
- The `study-room` layout keeps working under the `office` theme (`--layout study-room`), as shipped in `aef130a`. Its `study_*` pieces stay in the office pack, and the study-room theme overrides their look and adds its own.
- An agent never changes character mid-run. A subagent wears its parent's character with today's team cap. Assignment is in memory: a restart hands characters out again.
- Branch `themes-2`, created from `themes-1` once stage 1's final review is clean. Commit after each task with the message it gives.

## Review Focus

1. **Several agents arriving in the same read.** Each gets a different character, in the order tuios lists them, not by id (Task 3).
2. **A pane missing from one read and back in the next.** It keeps its character and its desk, and is not treated as a new arrival (Task 3).
3. **An eighth agent.** It gets the first character recoloured with the first recolour set, never a blank figure. The fifteenth gets the first character with the second set (Task 4).
4. **A study-room variant at night.** The sky behind the arched windows still moves through dusk to night, and the candles light the floor (Task 5's frame net).
5. **A broken `study-room` theme file.** It is refused at start with a file and line, and the office does not fall back silently to another theme (Task 5).

---

### Task 1: Bring in the art, and packs that build on a base

**Files:**
- Merge: the art branch (`art/study-room/`, from the parallel art task), then move its files into `assets/themes/study-room/sprites/` as Task 5 needs them. `art/study-room/art_test.go` moves to `internal/scene/art` as a test over the theme's sprites.
- Modify: `internal/scene/art/pack.go`, `internal/scene/world/world.go`

**Interfaces:**
- Consumes: `art.LoadPack`, `world.Load`, `World.Base`.
- Produces: `art.LoadPackOver(base *Pack, fsys fs.FS, dir string) (*Pack, error)`. The new pack starts from `base`:
  - palette keys add, and redefining a base key is an error naming both lines;
  - sprites and pieces replace by name;
  - catalog entries replace whole, so a theme may change a piece's geometry, as the spec allows;
  - `[room]` keys replace one by one.

  `world.Load` uses it when the theme has a `base`. A theme with no `pack.toml` takes its base's pack, the same pointer.

- [ ] **Step 1: Write the failing tests.**
  - `TestAThemesPackBuildsOnItsBase`: a test theme replaces `desk`'s art and adds a sprite, and everything else is the base's.
  - `TestARedefinedPaletteKeyIsAnError`.
  - `TestARoomKeyReplacesOnlyItself`.
- [ ] **Step 2: Implement it,** with never-panic coverage of overlay packs.
- [ ] **Step 3: Run** the office frame net, the goldens, the full short suite and lint.
- [ ] **Step 4: Commit** `feat: a theme's pack builds on its base's`

---

### Task 2: The art kinds (in parallel with Tasks 3 and 4)

**Files:**
- Modify:
  - `internal/scene/world/parts.go`
  - `internal/scene/paint/{background,fixtures}.go`
  - `internal/scene/outside/{outside,sky}.go`
  - `internal/scene/text/board.go`

**Interfaces:**
- Consumes: `world.Parts`, from stage 1 Task 7.
- Produces these kinds, each refused at load with a file and line when its sprite is missing or the wrong size:

| Part | Kind | Draws |
| --- | --- | --- |
| `Floor` | `tiles` (`Sprite string`) | The sprite repeated from the floor's top-left, tinted by the sky's ground tint as the speckle is |
| `Wall` | `tiles` (`Sprite string`) | The sprite repeated along the band. The posts and trim stay where the room puts them, in the sprite's own colours |
| `Window` | `sprite` (`Sprite string`) | The frame sprite over each bay, stretched by repeating its middle column and middle row, with the view showing through its transparent cells |
| `View` | `sky` | Today's sky, stars, sun and moon from `city-sky`'s values, with no city |
| `Sign` | `sprite` (`Sprite string`, `Ink string`, `AlertInk string`) | The board text drawn on the sprite in the palette field `Ink`, and in `AlertInk` while someone waits, when the theme keeps `NeonAlert`. No tube, halo or dimming |
| `Clock` | `sprite-hands` (`Sprite string`, `Hand string`) | The sprite face, with today's hands drawn in the palette field `Hand` |

- [ ] **Step 1: Write a failing test for each kind,** over a test world. For example, `TestATiledFloorRepeatsItsSprite` checks pixels at the floor's origin and one tile further on.
- [ ] **Step 2: Implement each kind** beside the computed kind it sits next to, chosen by `Kind` at frame time. The office's kinds stay as they are.
- [ ] **Step 3: Run** the office frame net, the reference images, the full short suite and lint.
- [ ] **Step 4: Commit** `feat: art kinds for the floor, walls, windows, view, sign and clock`

---

### Task 3: A stable arrival order (in parallel with Tasks 2 and 4)

**Files:**
- Modify: `internal/tuios/mapping.go`, `internal/agent/state.go`, and their tests

**Interfaces:**
- Produces:
  - `agent.Slot.Seq uint64`: a counter that increases in the order the office first sees each agent. Within one read, it follows tuios's row order (`Lists.Agents`).
  - A pane listed again while it is leaving (`ExitingAt` set and not yet deleted) has `ExitingAt` cleared and keeps its slot, its `Seq`, its desk and its look. Today `ExitingAt` is never cleared (inventory A §3.3).

- [ ] **Step 1: Write the failing tests.**
  - `TestAgentsSeenInOneReadAreNumberedInRowOrder`.
  - `TestAPaneBackWithinTheGraceKeepsItsSlot`.
  - `TestAPaneBackAfterTheGraceIsANewArrival`.
- [ ] **Step 2: Implement it.**
- [ ] **Step 3: Run** the full short suite, the office frame net and lint.
- [ ] **Step 4: Commit** `fix: agents are numbered in the order they arrive, and a pane that comes back in time keeps its place`

---

### Task 4: The characters kind (in parallel with Tasks 2 and 3)

**Files:**
- Modify:
  - `internal/scene/world/figures.go`
  - `internal/scene/figure/{look,cache,place,walker,away,seat,effects}.go`
  - `internal/scene/engine.go` (the arrival table)

**Interfaces:**
- Consumes: `agent.Slot.Seq` (Task 3) and `World.Figures`.
- Produces:
  - `Figures{Kind:"characters", Characters []Character, Aliases map[string]string, RecolourKeys []rune, RecolourSets [][]pix.RGB}`, with `Character{Name string; Poses map[string]string}`. `Poses` maps a pose name to a sprite name. Every one of the 13 poses must resolve, directly or through `Aliases`, or the theme is refused at load naming the character and the pose.
  - `scene.Engine` keeps `cast map[agent.ID]int`, the character index plus `len(Characters) * recolourRound`.
    - A new main agent takes the lowest free index, in `Seq` order.
    - An agent's index is freed when its slot is deleted.
    - A subagent takes no index: it draws its parent's character and the team cap.
    - A new engine starts with an empty cast, which is how a restart behaves.
  - The `recolour` kind (office) is untouched.

- [ ] **Step 1: Write the failing tests.**
  - `TestCharactersGoInArrivalOrder`.
  - `TestALeavingAgentFreesTheLowestCharacter`.
  - `TestTheEighthAgentIsTheFirstCharacterRecoloured`.
  - `TestASubagentWearsItsParentsCharacter`.
  - `TestACharacterNeverChangesWhileItsAgentRuns`: over 200 simulated reads with arrivals, departures and working-directory changes.
  - `TestAMissingPoseIsRefusedAtLoad`.
- [ ] **Step 2: Implement it.**
- [ ] **Step 3: Run** the office frame net (the office still recolours by hash), the full short suite and lint.
- [ ] **Step 4: Commit** `feat: a theme can bring characters, handed out in arrival order`

---

### Task 5: The study-room theme

**Files:**
- Create:
  - `assets/themes/study-room/{theme.toml,pack.toml}`, `sprites/`, `variants/day.toml`, `variants/night.toml`
  - `internal/scene/studyroom_test.go`, `internal/scene/testdata/study-room-frames.golden`
- Modify: `README.md`, `docs/LAYOUTS.md`, `AGENTS.md`

**Interfaces:**
- Consumes: Tasks 1, 2 and 4.
- Produces the theme `study-room`:
  - `base = "office"`, `layout = "study-room"`;
  - **parts:** `Floor` tiles (planks), `Wall` tiles (wainscot), `Window` sprite (arched leaded glass), `View` sky, `Sign` sprite (carved), `Door` sprite (oak), `Clock` sprite-hands (brass);
  - **the pack** replaces `desk`, `desk_north`, `desk_front` and `desk_chair` with the study desk and the wooden chair;
  - **figures:** the seven characters;
  - **variants:** `day` and `night`.
  - **Signals, as Claude's call, recorded in the ledger:**
    - `NeonAlert` on: the carved sign's ink turns to the alert colour.
    - `IdleDim` on: lamps dim when the room is empty.
    - `MonitorGlow`, `Halo`, `FaceTint` and `TokenTower` off: there are no screens or paper towers.
    - `NeonDim` off.

- [ ] **Step 1: Write the failing tests.**
  - `TestTheStudyRoomThemeLoads`.
  - `TestTheStudyRoomBuildsWhereverItsLayoutDid`: over the short sweep, under its own catalog.
  - `TestABrokenStudyRoomThemeIsAStartError`, using a mutated copy.
- [ ] **Step 2: Assemble the theme** from the art. Draw snapshots of both variants at the three reference panes, at noon, dusk and midnight, with ten agents (seven characters plus three recoloured) and one subagent. Look at each one, and fix the art or the values until it reads as the study room and every agent is distinct.
- [ ] **Step 3: Record the study-room frame net** with its own flag, `-update-study-room-frames`. It is sanctioned once in this task, after the snapshots look right. Keep the PNGs for the owner.
- [ ] **Step 4: Update the docs.** The README gains a Themes section: how to choose a theme and a variant, what `office` and `study-room` are, and that a theme can bring characters. `docs/LAYOUTS.md` and `AGENTS.md` describe a theme directory.
- [ ] **Step 5: Run** both frame nets, every golden, the reference images, the full short suite and lint.
- [ ] **Step 6: Commit** `feat: the study-room theme, with its own room, characters and colours`
