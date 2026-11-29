# Themes, Stage 1: The Office As A Theme — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Today's office becomes the `office` theme: a directory of data under `assets/themes/office/`. It holds the sprite pack, the furniture catalog, the room's geometry, the parts the painters draw, the agents' looks, the signals, and the six colour variants. Every painter and the layout builder read the active theme, not globals or code constants, and every frame is pixel-identical to today's.

**Architecture:**
- **The safety net comes first:** a hash record of whole frames for all six variants.
- **Then the data moves.** In order: the palettes, the pack and catalog, the room geometry, then the parts.
- **Each move proves identity two ways:** a test that the parsed values equal today's, and the frame net.
- **Threading the catalog and room through `layout` and `blueprint` removes the second pack parse.** That parse runs at package init in every process today.
- **A new package `world` holds a loaded theme.** `world.World` is the whole theme; its variants stay `theme.Theme`, the colour palette type.
- **Painters read their part from the world through the per-frame inputs** that already carry `*theme.Theme`.

**Tech Stack:** Go 1.27, `github.com/BurntSushi/toml` (already used by `art` and `config`). No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-28-themes-design.md` (approved 2026-11-28). The code inventories this plan is built on are in this plan's workspace, `inventory-{a,b,c}.md` (theme flow, catalog and agents; geometry, painters and signals; tests).

## Global Constraints

- `AGENTS.md` binds every task: commands, the test isolation rules, the protected records, generated code, the yardstick, the project rules and the commit style.
- **Pixel identity.** No frame of any of the six variants changes. The frame net from Task 1 (`theme-frames.golden`), the reference images (`internal/refimg/testdata`), and every golden under `internal/scene/layout/testdata` and `internal/scene/blueprint/testdata` stay byte-identical after every task. Only Task 1 may run `-update-theme-frames`, once. No other update flag is run in this plan.
- **`layout.Compute` stays byte-identical and stays out of the binary.** `TestTheProgramLinksNoneOfTodaysOffice`, `TestOnlyTheTestsAndToolsNameTodaysOffice` and `TestNothingOutsideLayoutReadsTodaysOffice` keep passing. If `Compute` needs the catalog or the room, its callers pass the office theme's.
- **No exported field is added to `layout.Fixture`.** Both digests print every exported field (`layouttest/digest.go:103`, `layout/same.go:634`). Theme data goes on `layout.Scene` (its digest lists fields by hand) or in unexported fields.
- **A theme file can't crash the office.** Every parse returns an error naming the file and line. Nothing a theme file says can panic, hang or exhaust memory, and seeded never-panic tests in the style of `blueprint/parse_test.go:619` cover each format.
- **No colour, sprite or size is chosen in code** once its task has moved it. Computations stay in code, and every value they use comes from the theme.
- **The `--dock` and `--open` processes parse no theme and no pack.** The review measured the dock at 18.6 MB and each click at 5.4 ms; neither may regress by more than 10%. Measure as the review did.
- **`internal/scene` reads no files at render.** Themes are embedded (`assets.FS`) and parsed before the first frame.
- `golangci-lint run ./...` reports 0 issues, `gofmt -l`, `go vet ./...` and `go mod tidy -diff` are clean, and `go test -short ./...` passes, after every task. `.golangci.yml` is the owner's.
- Work on the branch `themes-1`, created from `main`. Commit after each task with the message the task gives. Stage files by name; the untracked `.claude/` and `.config/` are not yours.

## Review Focus

1. **A hostile or broken theme file.** It is refused at start with an error naming the file and line: never a panic, hang or blank frame. Tasks 2, 3 and 7 carry never-panic tests.
2. **The dock and open processes.** They stay as fast and small as today, and a broken theme must not stop the dock cell from drawing. Task 10 tests that `--dock` runs with a theme that fails to load.
3. **`theme = "dracula"` in an existing config keeps working,** as `office/dracula`. An unknown `office/nope` warns and falls back as an unknown name does today. Task 10.
4. **The `--layout` override.** A layout that names a piece the active theme lacks is refused at start with an error naming the piece and the theme, not a panic in the painter. Today `paint/fixtures.go:58` panics on a missing name. Task 5.
5. **The city strip must not redraw every frame** because a variant's palette pointer is no longer stable (`skyline/cache.go:30` compares by pointer). Task 8b tests that two frames of one variant reuse the strip.

---

### Task 1: A frame net for all six variants

**Files:**
- Create: `internal/scene/themeframes_test.go`, `internal/scene/testdata/theme-frames.golden`

**Interfaces:**
- Produces: the test `TestEveryVariantDrawsTodaysFrames`, with the flag `-update-theme-frames` and the env var `THEME_FRAMES_DIR`. Every later task runs it.

Why: only `normal`, `dracula` and `cyberpunk` have reference images. A one-value change in tokyo-night passes every test today (inventory C).

- [ ] **Step 1: Write the test.**
  - Render whole frames through `scene.NewEngine(pack).Render(in)`.
  - For each of the six variants in `theme.All`, at the three reference panes (100x40, 168x59 and 226x75 cells), at five moments:
    - noon on a clear day;
    - dusk;
    - midnight;
    - midnight with someone waiting on the user (the neon alert);
    - noon with the room vacant.
  - The agents come from `refimg.SampleScene`. They include one subagent (so its cap draws), desks running each tool kind, a token tower, and an agent with an unknown working directory.
  - Hash each frame's pixel buffer with SHA-256 and compare it to one line in the golden: `<variant> <cols>x<rows> <moment> <hex>`. That is 90 lines.
  - On a mismatch, write the frame as a PNG to `THEME_FRAMES_DIR` when it's set, and name the failing lines.
  - Run it in short mode; time it, and keep it under 10 s.
- [ ] **Step 2: Record once.** `go test ./internal/scene -run TestEveryVariantDrawsTodaysFrames -update-theme-frames`. This is the only sanctioned update in the plan.
- [ ] **Step 3: Show that the net catches a change.** In a scratch copy, change one colour of tokyo-night and confirm the test fails. Then change `specklePeriod` by 1 and confirm that fails too. Record both runs in the report; commit neither.
- [ ] **Step 4: Run** the full short suite and lint.
- [ ] **Step 5: Commit** `test: a frame net over all six colour themes`

---

### Task 2: The six palettes become data

**Files:**
- Create: `assets/themes/office/variants/{normal,cyberpunk,dracula,tokyo-night,catppuccin,gruvbox}.toml`, `internal/scene/theme/parse.go`, `internal/scene/theme/parse_test.go`, `internal/scene/theme/types.go` (the struct types, moved out of `generated.go`)
- Modify: `assets/assets.go` (embed `themes`), `internal/scene/theme/theme.go`
- Delete: `internal/scene/theme/generated.go`, `scripts/gen_themes.py`

**Interfaces:**
- Produces:
  - `theme.Parse(name string, src []byte) (*Theme, error)`. The TOML has one table per colour group (`[surface]`, `[office]`, …), keys in snake_case, and colours as `"#rrggbb"`. A missing field, an unknown field and a malformed colour are each an error naming the line.
  - `theme.ByName` and `theme.All` keep their signatures. They are backed by the embedded variants, parsed lazily once (`sync.OnceValues`), in today's picker order: normal, cyberpunk, dracula, tokyo-night, catppuccin, gruvbox.

- [ ] **Step 1: Write the converter as a test helper.** It prints each `theme.All` value as variant TOML. Run it once to write the six files, then delete it. The files must start with a comment naming their origin: the original tables, converted 2026-11-28.
- [ ] **Step 2: Write the failing test** `TestTheVariantFilesParseToTheGeneratedPalettes`, which compares `Parse` of each file with the generated value using `reflect.DeepEqual`. Run it: it fails, because `Parse` doesn't exist yet.
- [ ] **Step 3: Implement `Parse`,** with the never-panic test `TestParseNeverPanics`: hostile cases plus 500 seeded mutations of each file. Run both tests: they pass.
- [ ] **Step 4: Switch over.** Back `ByName`/`All` by the files, delete `generated.go` and `gen_themes.py`, and replace the DeepEqual test with `TestEveryVariantParses`. The frame net is now the guard. Update `AGENTS.md`'s "Generated code" section: the palettes are data under `assets/themes/office/variants`, and the script is retired.
- [ ] **Step 5: Run** the frame net, the full short suite and lint.
- [ ] **Step 6: Commit** `refactor: the six colour themes are data files`

---

### Task 3: The pack moves into the office theme

**Files:**
- Move (`git mv`): `assets/pack.toml` → `assets/themes/office/pack.toml`, and every `assets/*.sprite` → `assets/themes/office/sprites/`
- Modify: `assets/assets.go`, `internal/scene/art/pack.go`, `internal/scene/art/furniture.go`, every test that reads a sprite path (find them with grep)
- Create: `internal/scene/art/room.go`, `internal/scene/art/room_test.go`

**Interfaces:**
- Produces:
  - `art.LoadPack(fsys fs.FS, dir string) (*Pack, error)`, which reads `<dir>/pack.toml` and `<dir>/sprites/*.sprite`.
  - `art.LoadBundled()` stays as a thin call to `LoadPack(assets.FS, "themes/office")` until Task 10 removes it.
  - `art.Room`, the room's geometry, parsed from a new `[room]` table in `pack.toml`, and `(*Pack).Room() art.Room`. Its fields carry today's values, one per constant in inventory B §1:
    - the wall: apron rows 4, trim 1, wall depth 30%;
    - the windows: top 1, width 22, post 3, first x 3, edge margin 2, frame 1, transom 70%;
    - the neon panel: x 1, y 1, w 30, h 8, border 1;
    - the elevator: 16x14, threshold clearance 4;
    - the floor indicator: 2 rows;
    - the clock: 7x7;
    - the notice board: sill 2, gap 1;
    - the desk walk: y offsets 4 and 12;
    - the walking, seat render and seated z offsets: 12, 7, 2;
    - the screen glass columns 4..9;
    - the character sprite: 8x12.

    Validation replaces today's compile-time checks: the north walk offset must be at least `WalkingYOff`, and the badge cells (`DeskW+4`) must leave room in `agent.MaxFieldChars`. Each is a load error.
  - `(*Pack).Catalog() Catalog`, where `type Catalog map[string]*Furniture`: the same entries `BundledFurniture()` returns today.

- [ ] **Step 1: Write the failing test** `TestTheOfficeRoomIsTodaysGeometry`. It lives in `internal/scene/layout`, as an external test, so it can name the constants. It loads the office pack and asserts each `Room` field equals the matching `layout` constant. Run it: it fails.
- [ ] **Step 2: Move the files, add `LoadPack`, and parse `[room]` with validation.** Add a test for each validation error, and extend the pack's never-panic coverage (`art` tests) to `[room]`.
- [ ] **Step 3: Run** the test, the frame net, every golden test, the full short suite and lint. Nothing reads `Room` yet, so every frame and digest is unchanged.
- [ ] **Step 4: Commit** `refactor: the pack and the room's geometry live in the office theme`

---

### Task 4: `layout` takes the pack instead of a global catalog

**Files:**
- Modify:
  - `internal/scene/layout/{catalog,decor,floor,build,build_fixtures,fixtures,rooms,same,compute,lift,pods,mask}.go`
  - `internal/scene/layout/layouttest/random.go`, `internal/scene/walk/target.go`
  - `cmd/layoutgen/main.go`, `cmd/layoutdiff/main.go`
  - the tests that call these
- Modify: `internal/scene/art/furniture.go` (`BundledFurniture` becomes a call to `art.Bundled().Catalog()`, kept only until Task 5)
- Create: `art.Bundled() *Pack`, the office pack parsed once and lazily. It is a stopgap for callers not yet moved, and Task 10 deletes it.

**Interfaces:**
- Consumes: `art.Pack.Catalog()` and `art.Pack.Room()` from Task 3.
- Produces:
  - `layout.Build(f *Floor) (*Scene, error)`: the floor carries its pack. Set it in `blueprint` and in `layout.Lift`. Check first whether any digest or golden reflects over `Floor`'s exported fields (`plain-floors.golden` records resolved floors). If one does, hold the pack unexported, behind `(*Floor).WithPack(*art.Pack) *Floor` and `(*Floor).Pack() *art.Pack`, so that no record changes.
  - `layout.Compute(pack *art.Pack, v Viewport, maxDesks *int, floorSeed uint64) (*Scene, bool)`.
  - `(*Floor).Check` compares entries against `f.Pack.Catalog()`, by pointer identity as today.
  - `layout.Scene.Pack() *art.Pack`: an unexported field with an accessor, not part of the digest. `walk/target.go`'s `seatedDwellMS` reads the desk's dwell through it.
  - The package-level vars that parse the catalog at init (`fixtures.go:186`, `rooms.go:155,184,187`) become functions of the pack, and `layout.table` (`decor.go:220`) becomes a per-pack cache: a `sync.Map` keyed by `*art.Pack`.

- [ ] **Step 1: Write the failing test** `TestNothingParsesThePackAtInit`. Run the `layout` test binary with `GODEBUG=inittrace=1`, or count `art.LoadPack` calls via a test hook set in `init`, and assert that no pack is parsed during package initialisation. Run it: it fails, because of today's 5.2 ms init parse.
- [ ] **Step 2: Thread the pack.**
  - Change each reader listed in inventory A §2.2 and §2.7.
  - `Compute`'s callers (`layouttest`, `cmd/layoutgen`, `cmd/layoutdiff`) pass `art.Bundled()`.
  - The engine and `blueprint` keep using `art.Bundled()` until Task 5.
  - Keep `DeskGroundW/H`, `minLayoutW/H` and `seatsADesk` off the program's path: the link denylist test must pass.
- [ ] **Step 3: Run** the init test, `TestALiftedFloorBuildsBackIntoTodaysOffice` (short and once in full), every golden test, the frame net, the full short suite and lint.
- [ ] **Step 4: Commit** `refactor: layout reads the catalog from the pack it is given, and nothing parses the pack at init`

---

### Task 5: `blueprint` resolves layouts against a pack

**Files:**
- Modify:
  - `internal/scene/blueprint/{parse,bundled,file,resolve,closeness}.go` and their tests
  - `internal/scene/engine.go` (`layoutFor`, and the layout cache key)
  - `internal/scene/floor/capacity.go`, `internal/tui/office.go`
  - `cmd/tuios-agent-floor/main.go`, `cmd/snap/main.go`, `cmd/layoutdiff/main.go`
- Delete: `art.BundledFurniture`

**Interfaces:**
- Consumes: `layout.Floor.Pack`, from Task 4.
- Produces:
  - `blueprint.Parse(name string, src []byte, pack *art.Pack) (*File, error)`.
  - `blueprint.Scene(pack *art.Pack, name string, v layout.Viewport, floor int, maxDesks *int) (*layout.Scene, bool)` and `blueprint.MinSize(pack *art.Pack, name string) (layout.Viewport, bool)`.
  - The parsed set is cached per pack, keyed by the pointer.
  - `blueprint.Names()` stays pack-independent: it lists file names and parses nothing, so `--help` and config checks parse no layout.
  - `blueprint.Check(pack *art.Pack, name string) error` names the first piece a layout uses that the pack lacks: "layout study-room uses piece X, which theme office has no entry for". Startup uses it.
  - `floor.Capacities(pack, …)`, and `tui` passes the engine's pack.
  - `paint/fixtures.go:58` can no longer meet a missing name, because `Check` ran at start. Keep its panic as an invariant, with a comment saying why it can't fire.

- [ ] **Step 1: Write the failing tests.**
  - `TestALayoutNamingAPieceThePackLacksIsRefused`: use a pack built in the test without `printer`, and `office-standard`. `Check` returns the error above.
  - `TestTheLayoutsAreParsedOncePerPack`.
- [ ] **Step 2: Implement it,** and switch every caller to the engine's pack. `art.Bundled()` remains only where the program builds its engine, until Task 10.
- [ ] **Step 3: Run** every golden, the closeness ratchet, the frame net, the full short suite and lint.
- [ ] **Step 4: Commit** `refactor: layouts are resolved against the pack of the theme in use`

---

### Task 6: The room's geometry comes from the pack

**Files:**
- Modify:
  - `internal/scene/layout/{geometry,windows,chrome,compute,build,floor,mask,walls,fixtures,decor,pods}.go`
  - `internal/scene/text/{board,indicator,badge}.go`, `internal/scene/outside/outside.go`, `internal/scene/light/lights.go`
  - `internal/scene/paint/{background,fixtures,figures}.go`, `internal/scene/figure/{place,seat,away,walker,effects,desk}.go`
- Keep: the constants, as unexported test fixtures in `layout`, only where `TestTheOfficeRoomIsTodaysGeometry` needs them.

**Interfaces:**
- Consumes: `art.Room` and `layout.Scene.Pack()`.
- Produces:
  - `layout.Scene.Room() art.Room`. Every reader listed in inventory B §1 reads the room from the scene, or from the floor's pack in `Build`.
  - `text.BuildBoard`/`WallBoard` take the board's inner width as a parameter, and the engine passes `scene.Room().NeonPanelInnerW()`.
  - `Build` gains the gate that `Compute` has and `Build` lacks: a floor whose sign and door don't fit side by side (today's `NeonDoorWallW`) is refused at that size, which takes the `@fallback`. For the office's values this changes no floor, and the goldens prove it.

- [ ] **Step 1: Write the failing test** `TestAWiderSignMovesWhatHangsBesideIt`. Use a test pack whose room has a 40-wide neon panel, and show that the clock, the board text width and `Build`'s door gate follow it.
- [ ] **Step 2: Replace each constant read with the room's value,** one package at a time. Run the frame net and the goldens after each package.
- [ ] **Step 3: Run** the full short suite, the lift sweep in full once, and lint.
- [ ] **Step 4: Commit** `refactor: the room's geometry is the theme's`

---

### Task 7: The `world` package: a theme, its parts, and their office values

**Files:**
- Create:
  - `internal/scene/world/{world,parse,parts,figures,signals}.go` and their tests
  - `assets/themes/office/theme.toml`
- Modify: `internal/scene/engine.go`. `Input` gains `World *world.World`, and the engine passes the world's parts into `paint.Context`, `figure.Input`, `outside.Input`, `skyline.Input`, `light.Inputs`, `sky.Resolve` and the `text`/`footer` calls. Painters don't read them yet.

**Interfaces:**
- Produces:

```go
type World struct {
	Name, Base string
	Layout     string          // the layout the theme uses by default
	Pack       *art.Pack
	Variants   []*theme.Theme  // in the theme's order; Variants[0] is the default
	Parts      Parts
	Figures    Figures
	Signals    Signals
}
func Load(name string) (*World, error)    // reads assets.FS themes/<name>; resolves Base
func Names() []string                     // directory names only, parses nothing
func VariantNames(name string) []string   // file names only, parses nothing
func (w *World) Variant(name string) (*theme.Theme, bool)
```

- `Parts` has one field per part, each a struct with a `Kind string` and the kind's values. Stage 1 defines only the kinds the office uses, with today's values:
  - `Floor{Kind:"speckle", Period:17, Mix:[4]int{73,151,11,37}, LightCodes:[]int{0,1}, DarkCodes:[]int{2,3}}`;
  - `Wall{Kind:"band"}`;
  - `Window{Kind:"frame", TransomPct:70}`;
  - `View{Kind:"city-sky"}`, carrying every fixed colour and constant inventory B lists for the sky, stars, sun and moon, city and clouds: `skyBands`, `blaze`, `blazeLean`, `sunTint`, `horizonAt`, `nightGroundDim`, `daylightGroundLift`, `objectWashShare`, `starColor`, `starAlphaMax`, the star density and twinkle, `discRadius`, `glowRadius`, `glowAlpha`, `horizonFrac`, `arcRiseFrac`, `moonShadow`, `beaconRed`, the cloud tones, the weather ground tints, and the city depths and lit percentages;
  - `Sign{Kind:"neon", …}`, with the tube whiten, interior tint and halo strengths;
  - `Door{Kind:"elevator", Sprite:"door"}`;
  - `Clock{Kind:"dial"}`;
  - `Light{…}`, with the lamp radii, gains, spill sill, depth and widen, dither, and contact shadow constants;
  - `Glass{…}`, with the mullion stride, glint, pane, rim and post lifts;
  - `Furniture{…}`, with the bin and meeting fabric colours, the cooler water, and the recolour key runes from `art/lookup.go` (the desk prop, appliance, clock face and bulb keys).
- `Figures{Kind:"recolour", Outfits, Hairs, Skins, CapInks, Keys, Poses}` holds today's tables from `figure/look.go` and the 13 poses in inventory A §3.1.
- `Signals{MonitorGlow, IdleDim, Halo, FaceTint, TokenTower, NeonAlert, NeonDim bool}`, all true for the office.
- `theme.toml` holds `layout = "office"`, the parts, the figures and the signals. The variants are the files from Task 2, and the pack is the files from Task 3.
- `Base` inheritance: a theme sets what it changes and takes the rest from its base, resolved per part. A part's kind and values are replaced whole. A base cycle, a missing base and an unknown kind are load errors.

- [ ] **Step 1: Write the failing test** `TestTheOfficeThemeHoldsTodaysValues`. It lives in the packages that own each constant, as external tests, so it can name them. Each office part value must equal today's constant or colour. Run it: it fails.
- [ ] **Step 2: Implement `world`:** loading, base resolution, and `TestLoadNeverPanics` (hostile cases plus 500 mutations of `theme.toml`). Add tests for the cycle, missing-base and unknown-kind errors.
- [ ] **Step 3: Plumb `Input.World` through the engine.** Construct it in `cmd/tuios-agent-floor`, `cmd/snap` and the test helpers from `world.Load("office")`.
- [ ] **Step 4: Run** the value test, the frame net, the full short suite and lint.
- [ ] **Step 5: Commit** `feat: a theme is a world: its pack, parts, figures, signals and variants`

---

### Tasks 8a to 8d: The painters read their parts (in parallel)

The four tasks touch disjoint packages, and Task 7 already did the plumbing they rely on. Each one replaces its package's constants and fixed colours with the part's values, and deletes the constants (keeping any that `TestTheOfficeThemeHoldsTodaysValues` needs as test fixtures). Each runs the frame net, the reference images, its package's tests and lint before committing.

- **8a, `internal/scene/paint` and `internal/scene/art/lookup.go`:**
  - the carpet as a `speckle` floor kind;
  - the wall band and trim;
  - the window frame;
  - the ground wash;
  - the neon panel;
  - the clock as a `dial` kind;
  - the door drawn from the `Door` part's sprite;
  - the interior glass walls;
  - the code-drawn furniture painters' fixed colours;
  - the desk props;
  - the recolour key runes.

  Commit `refactor: the painter draws the room from the theme's parts`.
- **8b, `internal/scene/{outside,sky,skyline,clouds}`:** the window view as a `city-sky` kind, taking every value from `Parts.View`. Add `TestOneVariantReusesTheCityStrip`: two frames of one variant render the strip once (Review Focus 5). Commit `refactor: the view through the windows is the theme's`.
- **8c, `internal/scene/light`:** the lamps, halos, spill, dither and contact shadows from `Parts.Light`. Commit `refactor: the light is the theme's`.
- **8d, `internal/scene/figure` and `internal/scene/text`:** the `recolour` figures kind from `World.Figures`: outfits, hairs, skins, cap inks, the recolour keys, and the 13 poses by name. `OutfitSeed`'s behaviour is kept exactly, cwd changes included (spec: exactness for `office` wins). The badge width comes from the room. Commit `refactor: the agents' looks are the theme's`.

For each:

- [ ] **Step 1:** Delete one constant, watch the package fail to build, then read the value from the part. Repeat until the package holds no colour, size or shape of its own. Grep it for `pix.RGB{` literals and numeric constants, and list any that remain, with the reason each one is a computation and not a choice.
- [ ] **Step 2:** Run the frame net, the reference images, the package tests and lint.
- [ ] **Step 3:** Commit, with the message above.

---

### Task 9: The signals are the theme's

**Files:**
- Modify: `internal/scene/figure/desk.go`, `internal/scene/figure/place.go`, `internal/scene/light/lights.go`, `internal/scene/room/neon.go`, `internal/scene/paint/background.go`

**Interfaces:**
- Consumes: `World.Signals`.
- Produces: each signal is gated at its single producer (inventory B §3), and painters are unchanged:

| Signal | Producer |
| --- | --- |
| `MonitorGlow` | `figure.Desks` leaves `DeskProps.Screen` nil (which also removes the halo) |
| `IdleDim` | `light.ScreenIdle` is zero, and `IndoorScale` stays at 1 |
| `Halo` | `light.Inputs.Screens` is left empty |
| `FaceTint` | `Placement.Glow` is left nil |
| `TokenTower` | `DeskProps.Papers` is left empty |
| `NeonAlert` | `levelsOf` returns `Alert` 0 |
| `NeonDim` | `Power` stays at 1 |

- [ ] **Step 1: Write the failing test** `TestAThemeWithoutSignalsDrawsNone`: a test world with every signal off, an agent running a tool at a north desk, someone waiting, and a vacant room. Assert no glow, halo, face tint or papers, and a neon at brand colour and full power. Add one test for each signal on its own.
- [ ] **Step 2: Implement it.**
- [ ] **Step 3: Run** the tests, the frame net (the office keeps every signal), the full short suite and lint.
- [ ] **Step 4: Commit** `feat: a theme chooses which live signals it shows`

---

### Task 10: Choosing a theme, and the leftovers

**Files:**
- Modify:
  - `internal/config/config.go`, `cmd/tuios-agent-floor/main.go`, `cmd/snap/main.go`, `internal/tui/office.go`, and their tests
  - `README.md`, `docs/LAYOUTS.md`, `AGENTS.md`
- Delete: `art.Bundled()`, `art.LoadBundled()`. `theme.ByName` and `theme.All` stay only if a test-only helper still needs them; move such a helper to the test files.

**Interfaces:**
- Consumes: `world.Names`, `world.VariantNames`, `world.Load`, `World.Variant`, `blueprint.Check`.
- Produces:
  - **Config.** `theme = "<theme>[/<variant>]"`. A bare old variant name (`normal`, `cyberpunk`, `dracula`, `tokyo-night`, `catppuccin`, `gruvbox`) means `office/<name>`. `config.Load` checks names with `world.Names` and `world.VariantNames`, which parse nothing.
  - **The flag.** `--theme` takes the same spelling, and its usage lists `theme/variant` pairs from the name functions.
  - **The layout.** The world's `Layout` is the default. `layout =`/`--layout` override it, and `blueprint.Check(world.Pack, layout)` runs at start; its error is a startup error.
  - **The dock and open processes** call none of `world.Load`, `art.LoadPack` or `blueprint.Parse`.
  - **The engine** is built from the world's pack, and its input carries `World` and the chosen variant.

- [ ] **Step 1: Write the failing tests.**
  - `TestAnOldThemeNameIsAnOfficeVariant`: `theme = "dracula"` gives `office/dracula`.
  - `TestAThemeAndVariantAreChosenTogether`.
  - `TestAnUnknownVariantWarns`: `office/nope` warns and falls back.
  - `TestTheDockRunsWithABrokenTheme`: with a loader injected that fails, `--dock` and `--open` succeed. This also proves they parse nothing.
  - `TestALayoutOverrideNamingAMissingPieceIsAStartError`.
- [ ] **Step 2: Implement it,** and delete the stopgaps.
- [ ] **Step 3: Measure** `--dock`'s memory and `--open`'s time with the method in the review's notes (`.superpowers/review-main/`): within 10% of 18.6 MB and 5.4 ms. Measure a full office start, before and after, and report both.
- [ ] **Step 4: Update the docs.**
  - The README's theme flag and config key.
  - `docs/LAYOUTS.md`: a theme's catalog decides which pieces a layout can use.
  - `AGENTS.md`: the code map gains `world`, the data assets gain `assets/themes/`, and the generated-code section is retired.
- [ ] **Step 5: Run** the frame net, every golden, the reference images, the full short suite, the lift sweep in full once, and lint.
- [ ] **Step 6: Commit** `feat: choose a theme and its variant; the office is a theme`
