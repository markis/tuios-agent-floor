# AGENTS.md

tuios-agent-floor is an animated pixel-art office for agents, drawn in a [tuios](https://github.com/Gaurav-Gosain/tuios) pane: one figure per agent pane, at a desk, busy or idle. It is a Go port of an earlier office project, run as a tuios plugin or from a key binding. `README.md` describes what it does for a user; `docs/superpowers/specs/2026-11-26-tuios-agent-floor-design.md` is the original design.

## Commands

    go build ./...                      # build everything
    go test -short ./...                # the test run: about 55 s uncached (go test -short -count=1)
    golangci-lint run ./...             # must report 0 issues

Run the program only from a tuios pane, never from an agent session:

    go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor
    tuios-agent-floor [--theme THEME[/VARIANT]] [--layout NAME] [--motion MODE] [--max-desks N]

`tuios-agent-floor --help` also lists `--dock` and `--open`, which tuios runs for the plugin's dock cell. The plugin manifest `tuios-plugin.toml` builds `bin/tuios-agent-floor` (ignored by git).

Developer commands (they draw or write files and do not touch tuios):

- `go run ./cmd/snap [--layout NAME] [--theme THEME[/VARIANT]] [--cols C --rows R] [--agents N] [--at RFC3339] [--busy 0..1] out.png` writes one frame as a PNG.
- `go run ./cmd/layoutgen [--floor N] [--cols C --rows R | --px WxH] [--name NAME] out.layout` writes today's office at one pane size as a layout file (see "The yardstick").
- `go run ./cmd/layoutdiff [--full] [--out file.md]` measures the office files against today's office and prints the tables behind `docs/office-files-differences.md` to stdout; `--out` writes a file, so do not point it at that document unless asked.
- `go run ./cmd/png2sprite --sheet FILE.png [--cell 48x48] --frames "C,R C,R ..." [--size WxH] [--merge 6] [--palette pack.toml ...] [--keys U+1401-U+166C,U+1200-U+135A] [--head front|back|side|crown] --name NAME [--comment TEXT] -o DIR` cuts cells of a sprite sheet (counted from 1, column then row), merges near-duplicate colours, halves them and writes `DIR/NAME.sprite`, a draft to touch up by hand; it prints to stdout the palette lines for the colours no `--palette` file has. `--measure` in place of `--name` and `-o` prints the cells' union box and writes nothing. Its sheets are read from a path on the command line and are never committed or embedded (hawkthorne spec).
- `go run ./cmd/castsheet --theme NAME[/VARIANT] [--scale N] out.png` draws every cast entry of a theme in every pose, frame 0, a row an entry (scale 4 by default).

## Tests

- Run `go test -short ./...`. `-short` skips the scratch-tuios end-to-end test (`internal/tuios`), the plugin check in `cmd/tuios-agent-floor`, and trims the sweeps over pane sizes in `internal/scene/layout`, `internal/scene` and `internal/scene/blueprint`.
- Tests must never touch a live tuios daemon, its sockets, the owner's Claude files or tmux. Tests use the fake daemon in `internal/tuios/tuiostest`, or `TestTheSourceAgainstAScratchTuios` (`internal/tuios/e2e_test.go`), which starts its own `tuios daemon` with every XDG directory and `TMPDIR` under a temporary folder and drops every `TUIOS_*` variable. That test is the only thing that runs tuios, and it skips itself with `-short` or when `tuios` is not on `PATH`. Never start tuios, attach to it, or run tmux from a task.
- Config tests pass their own environment through a function; do not read or write the real `TUIOS_*`, `XDG_*` or `TMUX` variables in a test.
- Test names are sentences: `TestTheProgramLinksNoneOfTodaysOffice`, `TestOnlyThePainterListsTheFixtures`.

## Lint

`golangci-lint run ./...` must report 0 issues. `.golangci.yml` belongs to the owner: never edit it to make lint pass. Fix the code. Also keep `gofmt -l .`, `go vet ./...` and `go mod tidy -diff` clean (the gate in `docs/superpowers/specs/2026-11-27-extras-design.md`, which adds `go test -race -count=1 ./...`).

## Code map

The central flow: the config (`internal/config`) and `--theme` choose a theme and its variant (`office/dracula`; a bare old name such as `dracula` is `office/dracula`), and `world.Load` reads that theme. The config and `--layout` give a layout name, else the theme's own; `blueprint.Check(pack, name)` refuses, as the office starts, a layout that uses a piece the theme's pack lacks. `blueprint.Scene(pack, name, viewport, floor, maxDesks)` reads the built-in layout files and returns a `layout.Scene`, using `layout.Build`; `internal/scene` Render hands it, with the agents, the sky, the clock and the theme's parts, to `paint`, which fills a pixel buffer; `internal/tui` turns that into terminal cells.

`cmd/`:
- `tuios-agent-floor`: the program: options, the tuios socket, the event loop, the plugin entry points (`--dock`, `--open`).
- `snap`: one frame as a PNG, to compare by eye.
- `layoutgen`, `layoutdiff`: developer commands over today's office (see "The yardstick").
- `png2sprite`, `castsheet`: developer commands for a theme's characters: sprite-sheet cells to `.sprite` drafts, and a cast in every pose as a PNG.

`internal/`:
- `agent`: what the office knows of agent sessions (ids, scene state, desk seating) and `StripUnsafe`/`DisplaySafe` for agent text.
- `busy`, `cpu`: the CPU history as data, and the sampler that reads it (link `cpu` only where it is sampled).
- `config`: the optional config file the owner writes; the office never writes it.
- `dock`: the plugin's dock cell text.
- `ending`, `logfile`, `panics`: how a run ends, the log in the state directory, and panic reports that quote no private data.
- `refimg`: loads the reference PNGs and compares painted buffers to them.
- `scene`: `Render`, the one entry from a viewport, theme and instant to a frame.
- `tui`: pixel buffer to terminal cells.
- `tuios`: a small client of tuios's JSON socket; `tuiostest` is a fake daemon.
- `scene/world`: a theme, loaded (`world.Load`): its layout, its pack, its colour variants, its parts (floor `speckle`, wall `band`, window `frame`, view `city-sky`, sign `neon`, door `elevator`, clock `dial`, light `falloff`, glass `see-through`, furniture `recolour`, each a kind with its values), its figures (`recolour`) and its live signals. `world.Names` and `world.VariantNames` list the themes and their variants and parse nothing. `scene/world/worldtest` is the office theme, loaded once, for tests: `Office()`, its `Pack`, `Variants()` and `Variant(name)`.
- `scene/art`: palettes, frames, the `.sprite` decoder, and the pack (`art.LoadPack`): its art, furniture catalog and room geometry (`art.Room`). `scene/blueprint`: reads `.layout` files and chooses the layout. `scene/layout`: geometry, furniture, walkable mask, `Build`, and today's office (`Compute`). `scene/paint`: the painter. `scene/floor`: floors and desk capacity.
- Frame parts: `chitchat` (chat bubbles), `clock`, `clouds`, `figure`, `footer`, `light`, `outside`, `sky`, `skyline`, `room`, `tally`, `text`. `theme` is a colour palette, one variant of a theme: `theme.Parse` reads a variant file, and `world.Load` parses each of a theme's.
- Movement: `walk`, `route` (A*), `physics`. Utilities: `pix` (buffer), `rng` (deterministic draws).

`internal/scene` holds no clock, filesystem or CPU reads: time, the CPU history and agents arrive as data (atmosphere spec, extras spec). Seeded choices use `layout.FloorSeed` and `internal/scene/rng`, never time or a global RNG (layout-files spec).

The `--dock` and `--open` processes parse nothing: no theme, pack, palette or layout (themes spec). They list names at most. `TestTheDockRunsWithABrokenTheme` (`cmd/tuios-agent-floor/theme_test.go`) proves it: it runs both in a fresh process where every read of a theme or layout file fails and is counted, with a theme loader that fails, and both succeed with no read and no load. `TestNothingParsesThePackAtInit` (`art`) and `TestNothingParsesAPaletteAtInit` (`theme`) hold that no package parses one as the program starts.

## Data assets

`assets/` is embedded by `assets/assets.go` (`//go:embed layouts/*.layout themes`), so a changed asset needs a rebuild. Read it through `assets.FS`, an `fs.FS`: `fs.ReadFile(assets.FS, name)`.

- `assets/themes/<name>/`: a theme, which `world.Load` reads. `theme.toml` holds its `base` (optional: the theme takes from it what it leaves out), its layout, its variants in order (the first is the default), its parts (each a table under `[parts]`: a `kind` and that kind's values; the art kinds are floor and wall `tiles`, window and sign `sprite`, view `sky` and clock `sprite-hands`), its figures (`recolour`, or `characters`: a cast handed out in arrival order) and its signals. `pack.toml` and `sprites/` are its pack (below). With a `base`, the pack builds on the base's (`art.LoadPackOver`): palette keys add (redefining a base's key is an error), and sprites, pieces and catalog entries replace by name, so a theme's pack lists only what it changes. `[room]` keys replace one by one. A pack with no `pack.toml` is the base's. A frame file is read from the theme's `sprites/` first, then the base's. `variants/<variant>.toml` is one colour palette each (`theme.Parse`); edit them as data, and `TestEveryVariantDrawsTodaysFrames` guards the office's pixels. The themes are `office`, today's office; `study-room`, which has `base = "office"`; and `hawkthorne`, which has `base = "study-room"`, its own layout `hawkthorne`, and characters copied from a fan game, credited in its `CREDITS.md`.
- `assets/themes/office/pack.toml`: the office theme's pack (`art.LoadPack` reads it): the palette (one character per color), ramps, animations, icons, characters, hairstyles, the city's buildings, the furniture catalog (one `[furniture.NAME]` table per piece: size, blocked ground, where agents stand or sit, how long they stay) and the room's geometry (`[room]`). Its art comes from a `.sprite` or a built-in painter.
- `assets/themes/office/sprites/*.sprite`: text sprites, which the pack's manifest names. `@frame N` starts a frame, `@mark name col row` names a point, and each pixel row is space-separated palette characters (`.` is transparent). The decoder and its errors are `internal/scene/art/format.go`. Density variants are named `name@4x.sprite`.
- `assets/layouts/*.layout`: text drawings of an office, named by file, read by `internal/scene/blueprint`. The format is in `docs/LAYOUTS.md`; read it before writing one. A new layout is a new file; the guide's last section lists the steps.

## Golden files and reference images

Every test update flag rewrites a protected record. Never run one unless the task explicitly calls for it, and then show the diff and say why each change is right.

| Flag | Rewrites |
| --- | --- |
| `-update` (`internal/scene/layout`) | `internal/scene/layout/testdata/floors.golden`, `floors-sweep.golden` |
| `-update-office-floors` (`blueprint`) | `blueprint/testdata/office-floors.golden`, `office-floors-sweep.golden` |
| `-update-closeness` (`blueprint`) | `blueprint/testdata/office-closeness.golden` |
| `-update-open-floor` (`blueprint`) | `blueprint/testdata/open-floor.golden` |
| `-update-plain-floors` (`blueprint`) | `blueprint/testdata/plain-floors.golden` |
| `-update-theme-frames` (`internal/scene`) | `internal/scene/testdata/theme-frames.golden`, the frame net of `TestEveryVariantDrawsTodaysFrames`: a hash of whole frames of every variant of the office theme at the three reference panes and five moments |
| `-update-study-room-frames` (`internal/scene`) | `internal/scene/testdata/study-room-frames.golden`, the frame net of `TestTheStudyRoomDrawsItsFrames`: a hash of whole frames of both study-room variants at the same panes and moments, with a cast of eleven agents (30 frames) |
| `-update-hawkthorne-frames` (`internal/scene`) | `internal/scene/testdata/hawkthorne-frames.golden`, the frame net of `TestTheHawkthorneThemeDrawsItsFrames`: a hash of whole frames of both hawkthorne variants at the same panes and moments, under its own layout, with the study room's cast of eleven agents (30 frames) |

The protected directories are `internal/scene/layout/testdata/` (today's office's records), `internal/refimg/testdata/` (the reference PNGs), `internal/scene/blueprint/testdata/` and `internal/scene/testdata/` (the frame nets). The reference PNGs never change (atmosphere and extras specs); `scripts/reference.sh` made them with a Rust build and must not be run. A failing golden test means the code changed what is drawn: find out why instead of updating. Set `THEME_FRAMES_DIR` (or `STUDY_ROOM_FRAMES_DIR` for the study room's net, `HAWKTHORNE_FRAMES_DIR` for the hawkthorne theme's) to a folder to have each frame that fails the frame net written there as a PNG.

## The yardstick

`layout.Compute` is the original procedural office. It stays in the source only as the yardstick for tests and for `cmd/layoutgen` and `cmd/layoutdiff`. It must not be linked into the program. The default office, with no layout chosen, is the layout `office`: each floor takes its variant's file from `assets/layouts` (`blueprint.Office`, `blueprint/bundled.go`).

Guards, which must keep passing: `TestTheProgramLinksNoneOfTodaysOffice` (`internal/scene/linked_test.go`) builds `tuios-agent-floor` and `snap` and reads their symbols; `TestOnlyTheTestsAndToolsNameTodaysOffice` and `TestNothingOutsideLayoutReadsTodaysOffice` (`internal/scene/contract_test.go`) scan the source; `TestOnlyThePainterListsTheFixtures` (`internal/scene/layout/same_test.go`) scans for fixture lists. Non-test code outside `internal/scene/layout` may not name `layout.Compute` or `layout.MinSize`, except `layouttest`, `cmd/layoutgen` and `cmd/layoutdiff`.

## Project rules from the specs (`docs/superpowers/specs/`)

- The earlier office projects are read-only references. Copy from them only as the specs say (design spec).
- No Rust is built or run, by you or a subagent (agent-card, atmosphere, extras and layout-files specs). Reading Rust is allowed.
- Use only tuios's documented surface: the JSON verbs over its socket, the `TUIOS_*` variables of a pane and the config's key bindings. Do not import tuios's Go packages. Target tuios 0.13.3 (design spec, extras spec).
- The office reads tuios and moves its focus; it never types into a pane (design spec).
- Agent text never reaches the terminal raw: pass it through `agent.StripUnsafe` and `agent.DisplaySafe`, and cut by cells, not runes (design and agent-card specs). The same holds for text from another machine (extras spec).
- The card never blocks going to an agent and never covers the footer row (agent-card spec).
- The sky is never a gauge, the CPU sampler must not load the CPU, and an unreadable CPU shows no clouds (atmosphere spec).
- A layout that fails at a size falls back or reads "too small"; it never panics (layout-files spec).

## Conventions

- Commits are plain descriptive phrases with a type prefix: `feat:`, `fix:`, `docs:`, `test:`, `refactor:`. Example: `fix: say what the office files measure`.
- Plans and specs live in `docs/superpowers/plans/` and `docs/superpowers/specs/`, named `YYYY-MM-DD-topic`; a plan has a `-notes.md` beside it.
- Open work is logged in `docs/FOLLOW-UPS.md` (newest first). Add follow-ups there; do not start them unasked.
- Do not commit unless asked.
