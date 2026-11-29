# Themes: a whole world per theme

Status: approved by the owner, 2026-11-28.

## Intent

The owner wants more than different layouts: each office should come with a look of its own. The example that started it is the study room from the TV show Community, drawn in the style of the fan game "Journey to the Center of Hawkthorne", with the game's characters as the agents. Layouts already switch the view (`docs/LAYOUTS.md`). Themes are the next step: a theme is a whole world, chosen by name, loaded from static files built into the program, like layouts.

## What a theme is (decided by the owner)

- **A theme is a whole world.** It holds:
  - the layout;
  - the room: floor, walls, windows and what is outside them, the door, the sign, every piece of furniture, desks included;
  - the agents' look;
  - the colours.
- **A theme comes in its own colour variants,** for example a dark and a light study room. Today's six colour themes (`normal`, `cyberpunk`, `dracula`, `tokyo-night`, `catppuccin`, `gruvbox`) become the six variants of one theme, `office`.
- **Agents in a theme with characters are assigned by agent order.** The first agent is the theme's first character, the second the second, and so on. Agents past the last character get recoloured versions of the characters, in the same order.
- **The first version ships two themes:**
  - `office`: today's office, unchanged.
  - `study-room`: the study-room layout (on `main` since aef130a), with a room look, original characters and colour variants of its own.
- **A theme owns geometry.** A theme may change a piece's size, footprint, seats and approach, not only its look, and may add pieces of its own. It may also change the room's fixed geometry: the wall band's height, the window rows and posts, the trim row, the sign's text box, the screen-glass columns and the desk's rise.
- **A theme may drop the office's live signals:** the monitor that glows in the running tool's colour, the idle dim, the lit monitor's halo, the screen's tint on a face, the paper tower that grows with tokens, and the neon sign's alert colour and its dimming when the room is calm. The `office` theme keeps them all. A theme that keeps a signal places it with its own data, so the study room may show the tool colour in a lamp, or show nothing.
- **Characters are assigned within one run.** The assignment lives in memory. After the office restarts, characters are handed out again in the order the agents are seen.
- **Subagents wear their parent's character,** with today's cap in their team's colour, so one agent starting several subagents doesn't use up the cast.
- **The Hawkthorne theme comes after,** as its own step with its own design: copying the game's sprites and characters, missing poses, size. See `docs/FOLLOW-UPS.md` for the license (art CC BY-NC 3.0).
- **Approach: everything is theme data** (see Approaches). Today's office is converted into the `office` theme, and every painter draws only from theme data. No part of the room is hard-wired in code any more.

## Goals

1. **A theme format and loader.** The furniture catalog (sizes, footprints, seats, approaches, traits) and the room's fixed geometry are theme data. `layout`, `blueprint` and `paint` take them from the active theme, not from one global catalog. Today seven files read `art.BundledFurniture()`; the builder lists them all. A theme is a directory `assets/themes/<name>/`, embedded in the program. Parsing returns errors: a broken theme never panics the office. Its parse is fuzzed like the layout format.
2. **Every painted part reads the active theme:**
   - ground, walls and trim;
   - windows: frame, glass, and the view through them (sky, sun and moon, stars, city);
   - the ground wash;
   - the sign (today's neon panel) and the door (today's elevator and exit sign);
   - the clock;
   - lamps and light emitters;
   - every furniture sprite, desks, chairs, cabinets and desk props included;
   - the agents' figures in all their poses, and the pets;
   - the colours of labels, cards, tooltips, the footer, tool glow and agent sources.
3. **The `office` theme reproduces today exactly,** its catalog and room geometry included:
   - every reference image under `internal/refimg/testdata` passes byte-identical;
   - the golden records (`internal/scene/layout/testdata`, `internal/scene/blueprint/testdata`) are unchanged. They are the `office` theme's records; another theme's layouts get records of their own;
   - snapshots of every current colour theme at the three reference panes are pixel-identical before and after.
4. **The `study-room` theme** has, at minimum:
   - its own floor (wood planks or flagstone), wall (wainscot), windows (a different frame shape and view), door, sign, desk and chair;
   - original characters, at least seven, so the order rule is exercised;
   - at least two colour variants.
   The study-room agent's report lists what that room's theme should set: floor, wall, arched leaded windows with a dusk sky, candle light, a carved sign, an oak door, a brass clock, a crimson rug, desks with books and a lamp instead of monitors, wooden chairs.
5. **Choosing a theme:** by name in the config and with `--theme`, and a variant by name (see "Choosing" below). Old names keep working.

## Non-goals

- The Hawkthorne theme, and copying anyone's art. That is the next step.
- Themes outside the program, such as a user's own folder. Built-in only, as layouts are (my call, for consistency; it can come later).
- New procedural effects beyond what the office has today.
- Characters of another size than today's figures (about 8 by 10 pixels seated). Themes own piece and room geometry, so a later theme can space its desks for larger characters, but drawing characters at another size is the Hawkthorne step's work.

## Anti-goals: it fails even if it works when

- today's office changes by a single pixel, or any golden, reference image or closeness number moves;
- a theme file can crash, hang or exhaust memory in the office;
- the format is shaped around one game's sprite sheets, so that the third theme needs code;
- a character theme hands a running agent a different character mid-run. The `office` theme keeps today's behaviour exactly, including the one case where an outfit changes mid-session: when an agent's working directory is learned late (`figure/look.go`, `OutfitSeed`). That is Claude's call: exactness for `office` wins.

## Constraints

`AGENTS.md` binds all of this work:
- `golangci-lint` reports 0 issues, and `.golangci.yml` is the owner's;
- tests run with `go test -short`, and never touch tuios, its sockets or tmux;
- no Rust is built or run;
- no golden update flag is run unless a task calls for it;
- `layout.Compute` stays out of the binary;
- `internal/scene` reads no clock, filesystem or CPU: themes are embedded and parsed at start, and render reads only parsed data;
- seeded choices are deterministic.

The program must keep starting fast. The review found that parsing all 128 layouts cost about 80 ms in the dock process, and fixed it. So themes are parsed only when an office is drawn, never in the `--dock` or `--open` processes. Only the active theme and its bases are parsed: its catalog, and the layouts it is used with.

## Approaches

1. **Overlay on today's pack.** A theme replaces sprites and colours by name, and the structure painters keep today's code as the default path. This is the smallest change and leaves today's code untouched. It was Claude's recommendation; the owner did not choose it.
2. **Everything is theme data (chosen by the owner).** Today's pack and every code-drawn part move into the `office` theme, and painters only ever draw from theme data. This is one path for every theme, and every theme is complete. Cost: the largest change, and it must reproduce today's office pixel for pixel.
3. **Themes as Go code.** Each theme is a package that draws its own parts. This is the most powerful, but themes stop being files.

## How it is built (Claude's calls, for the owner to check)

- **Parts and part kinds.** Some of today's look is computed per frame, not drawn:
  - the carpet's speckle is a hash of x and y, in three tones tinted by the sky;
  - the sky's gradient, stars, sun and moon move with the time;
  - the city's lit windows;
  - the neon panel's mood-driven levels;
  - the dithered lamp light.

  A tile cannot reproduce these exactly. So each part of a theme names a **kind** and gives its data.
  - Some kinds are built in and computed, with all their inputs in the theme: for example `floor = { kind = "speckle", base = …, light = …, dark = … }`, with today's period and hash.
  - Others are drawn from the theme's art: for example `floor = { kind = "tiles", sprite = "planks" }`.

  The `office` theme uses the computed kinds with today's values, which is how it stays pixel-identical. The `study-room` theme uses art kinds where it wants a different look, and computed kinds (sky, light) where it wants today's behaviour with its own colours. The code holds the computations; the theme holds every value and every choice. The rule "painters draw only from theme data" means exactly this: no colour, sprite or shape is chosen in code.
- **Inheritance.** A theme may name a `base` theme and inherit every part it does not set, so a theme can start small. `study-room` takes `base = "office"` for what it doesn't change. Cycles and missing bases are load errors.
- **Variants.** A theme's variants each set colours over the theme's own. The `office` variants come from today's six palettes. `scripts/gen_themes.py` today writes Go from the reference's Rust tables. It is retargeted to write the `office` theme's variant data, or the data is converted once and the script retired; the builder chooses and says which. No Rust is run either way: the script reads Rust source as text.
- **Choosing.**
  - `theme = "study-room"` picks a theme with its first variant. `theme = "study-room/dark"` picks a variant, and the flag takes the same spelling.
  - Today's names keep working: `theme = "dracula"` is read as `office/dracula`.
  - `layout = "…"` and `--layout` still override the theme's layout. This is how the five `office-*` layouts and `open-floor` stay reachable, drawn in the chosen theme's look and geometry. The layout is resolved against the theme's catalog. A piece the theme lacks falls back through `base`; with no base, the choice is refused at start with an error naming the piece. Because pieces can change size, a layout may fit its own theme at a pane and not another theme. That is handled as today: it takes its `@fallback`, or reads "too small", and never panics.
- **Agents.** A theme's figures are one of two kinds:
  - **Recoloured figure.** Today's office: one figure in 11 poses, with the hair, skin, shirt and trouser keys recoloured by a stable hash of the agent's id and working directory. The `office` theme keeps exactly this, so its agents look as they do today.
  - **Characters.** A list of characters, each a full set of the 11 poses (standing, walking front and back, seated, seated back, side-seated, typing front and back, walking with coffee, holding coffee, asleep). A theme may map a missing pose to another (`seated_back = "seated"`).
    - Assignment is by agent order: the order in which the office first sees each agent, within one run, held in memory. An agent keeps its character for as long as it runs. A freed character goes to the next agent to arrive, lowest free first. A subagent doesn't take a slot: it wears its parent's character, with the team cap.
    - The theme names the recolourable keys of its characters and a list of recolour sets. Agents past the last character take the characters again with the first set, then the second, and so on.
  - This keeps the office's "a look never changes mid-session" rule.
- **Pets** are theme data too, with today's cat, dog and lobster in `office`.
- **Stages.** One design, built in two plans:
  1. The format, the loader and the `office` theme. The catalog and room geometry move into theme data, `layout` and `blueprint` take the active theme, and every painter is moved onto theme data. It is proven pixel-identical by the reference images, the goldens, the closeness numbers and before-and-after snapshots of all six variants.
  2. The art part kinds (tiles, frame sprites, view kinds), characters with order assignment, and the `study-room` theme with its variants, its own catalog changes (a desk with books and a lamp, wooden chairs), and its own golden records.

## What is left to the builder

- The exact schema of `theme.toml` and how sprites and tiles are laid out in a theme's folder.
- The package structure, and how the painters are refactored onto theme data.
- Which built-in computed kinds exist, beyond those the `office` theme needs.
- The study-room theme's art, within the goals above.
- Where "agent order" is observed: the order the office's input first lists each agent. The builder finds what the input provides and says so.

## Stage 1, as built (2026-11-28)

Stage 1 is on the branch `themes-1` (plan: `docs/superpowers/plans/2026-11-28-themes-1-office.md`).

**What is there.**

- **The `office` theme** is data under `assets/themes/office/`:
  - `theme.toml` holds its layout (`office`), its variants in order, its ten parts, its figures and its signals;
  - `pack.toml` and `sprites/` hold its art, its furniture catalog and the room's geometry, in `[room]`;
  - `variants/` holds the six colour palettes as data. They were converted once from the generated Go, and `scripts/gen_themes.py` is retired.
- **The package `world` loads a theme** (`world.Load`). A theme may take what it leaves out from its `base`; a base cycle or a missing base is a load error. A mistake in a theme file is an error that names the file and the line, and seeded never-panic tests cover every format. `world.Load` also refuses:
  - a part that names art its pack does not draw;
  - a sign whose stutter flashes faster than the photosensitive allow;
  - figures recoloured by keys the pack's palette lacks.
- **Every part is a kind with its values.** The office's are the computed kinds, with today's values: floor `speckle`, wall `band`, window `frame`, view `city-sky`, sign `neon`, door `elevator`, clock `dial`, light `falloff`, glass `see-through`, and furniture and figures `recolour`.
- **The painters, the layout builder and the engine read the theme.** The painters read their parts and the variant through the per-frame inputs. `layout` and `blueprint` take the theme's pack, with its catalog and its `art.Room`. The room's colours, its sprites and its sizes are the theme's, with the exceptions listed under "What is still chosen in code" (below): three palette keys, one colour, and the desk art's and the figures' effects' own values.
- **Each of the seven live signals is gated** at the one place that makes it, and the `office` theme keeps them all.
- **Choosing works as this design says.**
  - `theme = "office/dracula"` in the config and `--theme office/dracula` choose a theme and a variant. A bare old name such as `dracula` is `office/dracula`. An unknown name warns in the config and falls back, and is an error on the command line.
  - The theme's layout is the default. `layout =` and `--layout` override it, and `blueprint.Check` refuses, as the office starts, a layout that uses a piece the theme lacks, naming the piece.
- **Nothing is parsed in the dock and open processes,** neither as a package starts nor at run time: no theme, pack, palette or layout. `TestTheDockRunsWithABrokenTheme` proves it.
- **The cost.** Measured on this machine (Task 10b), against e78430c, the commit before any theme work:
  - `--open` takes about 2 ms, against 6 to 7 ms before themes;
  - the dock holds about 11.9 or 13.9 MB, against about 16.9 or 18.9 MB;
  - a full office start, timed through `snap` drawing one frame, takes about 105 to 113 ms, against 97 to 101 ms before themes. The difference is `world.Load`, about 13.5 ms, against the pack alone before.
- **Today's office is unchanged, pixel for pixel.** The frame net (`TestEveryVariantDrawsTodaysFrames`, 90 frames of the six variants), the reference images, the goldens and the closeness numbers are all byte-identical.

**Where it departs from this design or its plan.**

- **The Build gate on the sign and the door is dropped.** Making `Build`, `MinSize` and the floor box agree would have moved the gate into the office's own lay-out. That changes how narrow user layouts lay out, which is a change of behaviour, not a refactor. Today the sign and the door overlap on floors narrower than the sign plus the door's slot (55 in the office).
- **The palettes are lazy, and `theme.All` and `theme.ByName` are gone.**
  - At first the palettes were parsed as the package started. That doubled `--open`'s time, so Task 10a made them parsed when first asked for, and the program stopped asking.
  - Only tests used the two functions after that, and Task 10b moved them into tests: `worldtest.Variants` and `worldtest.Variant`.
  - `art.Bundled` and `art.LoadBundled` are gone for the same reason. The tools load the office with `world.Load`, and the tests use `worldtest.Office().Pack`.
- **The room's geometry is on the pack (`art.Room`, `[room]` in `pack.toml`), not in `theme.toml`.** So `layout` needs only the pack, and does not depend on `world`, which would be an import cycle.
- **The package is `world`, not `theme`.** `theme.Theme` stays the colour palette type, one variant, and `world.World` is the whole theme. This avoided renaming about 30 files, and a cycle (`art` imports `theme`).
- **A theme's pack was its own or its base's, whole.** Stage 2 changed this: a pack with a `base` builds on the base's pack (see "Stage 2, as built").
- **The `--theme` usage lists `theme/variant` pairs in name order, not picker order.** The order is in `theme.toml`, and the dock and open processes don't parse it.

**What is left for stage 2 and later.**

- Stage 2's plan (`docs/superpowers/plans/2026-11-28-themes-2-study-room.md`):
  - the pack overlay;
  - the art part kinds (tiles, sprite frames, a sprite sign and clock face);
  - the `characters` figures kind, with arrival order;
  - the `study-room` theme, with its variants and its own records.
  - All four are done; see "Stage 2, as built".
- **What is still chosen in code.** Stage 1 did not move these into theme data. A theme such as stage 2's study room cannot change them from its files.
  - Three palette keys:
    - `art.DeskBulbKey` and `art.ClockFaceKey`. The theme's `desk_bulb_key` and `clock_face_key` are parsed, but nothing reads them: the pack is parsed before the parts, and it finds its bulbs and its clock face by the constants.
    - `outlineKey` (`figure/effects.go`), the pack key a cap's outline is read from.
  - One colour: `white` (`paint/figures.go`), the anchor a lit screen lifts toward. The sign's white is theme data (`Neon.White`).
  - The desk screen's rows, in `paint`: the glass rows (`screenGlassRowStart` and `screenGlassRowEnd`), the casing rows and the chin row. The screen's columns are room data; its rows are not.
  - The steam over a cup: its alpha floor, its share, its rise, and its sideways steps.
  - The figures' effects: the dust's two columns (`dustEastCol`, `dustWestCol`, columns of an 8-wide sprite, while the sprite's width is room data) and its alpha; the sleep z's rise, rest, peak and offsets; the cap's glyphs and shade level; the breath's period.
  - The light's shape: the row a monitor's halo sits on, and the spill's one column every two rows. A rule keyed on the variant: monitor halos are painted on the dark variants only.
  - The glass's edge-on lift (`PaneLift+1`), and the token tower's tiers.
  - The built-in computations, which are the kinds' own and not values: the cloud model, the sky's clock, and the shapes of the built-in furniture painters (eleven painters a catalog entry names; a theme can replace one with a sprite, not reshape it).
  - No painter yet reads a part's `kind` to choose what to draw: each part has one kind in stage 1.
- **The furniture's recolour keys are not checked against the pack's palette at load:** the cup, the paper and the appliances. The figures' keys are checked.
- **Pets are not theme data yet.** Nothing draws a pet so far.

## Stage 2, as built (2026-11-28)

Stage 2 is on the branch `themes-2` (plan: `docs/superpowers/plans/2026-11-28-themes-2-study-room.md`; record: `docs/superpowers/plans/2026-11-28-themes-2-study-room-notes.md`).

**What is there.**

- **The `study-room` theme** is data under `assets/themes/study-room/`, with `base = "office"`, the layout `study-room` and the variants `day` and `night`. It takes the office's glass, furniture colours and every piece of the pack it does not draw anew. Its characters and art are original.
- **A pack builds on its base's** (`art.LoadPackOver`). Palette keys add, and a key the base defines is an error naming both files and lines. Pieces, `[sprites]`, furniture entries and buildings replace by name, and `[room]` keys replace one by one. A frame file is read from the theme's `sprites/` first, then the base's. A theme with a base and no `pack.toml` has the base's pack.
- **Six art kinds:** floor `tiles`, wall `tiles`, window `sprite`, view `sky`, sign `sprite` and clock `sprite-hands`. Each is checked as the theme loads: a missing sprite, a tile with a hole, a sign or clock face of the wrong size, a window wider than the room's narrowest are all refused at the part's line. The office stays pixel-identical.
- **A `characters` figures kind.** A theme lists characters, each drawn in all 13 poses (an alias may stand in for a pose), and the engine hands them out in arrival order, by `Slot.Seq`. The seven study-room characters go to the first seven agents. Past the cast agents take the recolour sets in turn (the 8th agent is the first character in set 0, the 15th in set 1, the 22nd in set 0 again). A subagent wears its parent's character and keeps it if the parent leaves. A cast lights no face. Every pose's art must exist at load, and a walk needs a stride.
- **A stable arrival order.** `agent.Slot.Seq`, from `Scene.Arrivals` and `NextSeq`, numbers each slot as it is made, from 0. A pane listed again while leaving is not leaving.
- **The study room's own frame net,** `TestTheStudyRoomDrawsItsFrames` (30 frames), beside the office's.

**Rulings and departures.**

- **The `sky` view has no city, and the clouds are the CPU's too.** Originally the engine skipped both for it; on 2026-11-29 the cloud values moved into the `sky` kind and the engine draws them for every view, with `skyline.ClearRows` giving the whole glass where no city stands.
- **Stage 1's "no overlay" is changed:** the pack overlay is in.
- **The art kinds take the hours' wash.** The tiled wall dims at night, and so do an art sign, an art clock face and an art window frame. Only a neon sign and a dial, which light themselves, are spared.
- **`sprite-hands` carries the hands' three reaches** (`Hands`, shared with `Dial`), because a theme's values live in the theme.
- **Palette fields are named by table and key** (`"ui.neon_brand"`) wherever a part names an ink, and `world.Load` refuses a name that is no colour.
- **Only the sign's brand line takes the sign's ink.** The tally and context lines keep their colours.
- **The art clock face is not recoloured.** Only its hands take the variant's colour.
- **The characters kind has `cap_inks`,** the subagents' cap colours, which the study room sets to four of its own so that a cap shows on every character.
- **The study room has its own `[parts.light]`,** the office's values with `screen_idle_max = 0`, because `idle_dim` also gates the standby tint, which turned the study desk's books blue at night.
- **A character's sprites are flat files** (`<character>_<pose>.sprite`), because a pack's frame names are plain file names.
- **A cast's missing recolour key is `errKey`,** like a figure's or furniture's.

**What is left.**

- **Clouds in the study room's sky.** A `sky` option would give `Sky` the cloud values and make `skyline.ClearRows` return the whole glass when there is no city; the engine's `outsideOf` is where the clouds were skipped.
- **The light part is a full copy.** The study room copies the office's whole `[parts.light]` to change one value, so a later change to the office's light does not reach it.
- **The palette is at 228 of 256 keys,** and the next theme or sprite with new colours has 28 left.
- **Sprite errors did not name the theme** when stage 2 was built; after the merge with stage 1's fixes a bad frame file is named by its full path (`themes/study-room/sprites/sign.sprite:9`).
- **The study room's twilight hues are faint,** and `twilight_share` made no visible change.
- **The Hawkthorne follow-up** (`docs/FOLLOW-UPS.md`) is not started. The study room's art is original, and a theme that copies the game's sprites needs the attribution and the licence terms that item records (CC BY-NC 3.0 for the art).
