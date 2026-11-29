# Layout files: offices as data

Status: draft for the owner's review, 2026-11-27.
Outcome: see "Outcome, 2026-11-28" at the end. Stages 1 to 3 are built as designed; stage 4 as written cannot be met, and its chosen form (option 2) is built as an approximation, `--layout office`, switched to be the default on 2026-11-28 (see "Switched, 2026-11-28" in the Outcome).
Branch: `layout-files`, from `main` at 7051b2c.

## Intent

Every floor of the office is laid out by one Go function, `layout.Compute`
(`internal/scene/layout/compute.go:351`). It builds one plan: the windows and
the elevator on the north wall, a column of side rooms on the west, a band of
desk pods on the east, an appliance corridor along the south. Its five "floor
variants" (`compute.go:136`) are switches inside that plan, picked by floor.
Any other layout means more Go inside that function.

The owner wants layouts to be data, so the view can change:

- "Read the code and let's create a plan to make this extendable, so that we
  can have other office or office-like layouts."
- "I would like to have other office layouts to switch up the view. We can make
  rules for the office layouts. In this eventual design, we will create layouts
  that specify what areas are walkable, what areas are for agents to
  congregate. These will be files similar to the ".sprites", they will be
  static files we can load in."

Their choices along the way, in order:

- How a static file meets a pane of any size: "I like stretch marks."
- Which furniture a file may name: "Any sprite in the pack."
- How the view switches: "config only."
- Whether today's office stays procedural or becomes a file too: "go with 2"
  (every layout is a file, today's office included).
- "We can use the current process to help us test the new implementation."
- How close the file version of today's office must be: "As close as possible."

So: a layout is a static text file, built into the binary like the sprites. It
draws the floor as a grid, marks which rows and columns stretch or repeat to
fill the pane, places furniture from a catalog any sprite can join, and says
where agents walk and where they gather. Rules decide whether a file is a valid
office. Today's five variants become five such files, held to `layout.Compute`
as a yardstick until they match it as closely as the format can.

## Goals

1. **A layout file format.** `assets/layouts/<name>.layout`: a character grid
   with a legend, in the spirit of a `.sprite`. It marks the floor, regions,
   furniture, gathering areas and the walking lane, plus stretch marks that say
   how it fills a pane of any size.
2. **Any sprite is furniture.** A furniture catalog in `pack.toml` gives each
   piece its footprint, seats, how long agents stay and what it does. A new
   piece is a `.sprite` plus a catalog entry, with no Go.
3. **Rules.** A file is checked when it loads, and its stretched result is
   checked at every pane size before any agent walks on it. A layout that fails
   at a size never reaches the router and never panics.
4. **Config chooses.** `layout = "name"` in `config.toml`, or `--layout NAME`,
   puts that layout on every floor. With neither, floors rotate through today's
   five office layouts exactly as they rotate the variants now.
5. **Today's office becomes files, as close as possible.** The five variants
   become five layout files. A comparison test holds each to `layout.Compute`
   across a sweep of pane sizes. The target is an exact match everywhere. Every
   difference that remains is listed and explained, and the test fails on any
   that isn't listed.
6. **One floor contract.** Everything outside package `layout` reads a floor
   only through general fields (desks, waypoints, the walkable mask, the door,
   wander zones, the lane, chat groups, fixtures), never through a field that
   names a room of today's office.

## Non-goals

- Switching layouts with a key, on a timer, or per floor by name. The owner
  chose config only. The default rotation is the one exception.
- Layout files from the owner's own directory (`~/.config/...`). Layouts are
  built in, like the sprites (`art.LoadBundled` reads only the embedded pack).
- Layouts without the north wall. The wall (windows with the sky and the CPU
  clouds, the neon sign, the clock, the elevator and its floor indicator, the
  exit sign) stays drawn by the engine above every layout. Files cover the floor
  below it and may hang pieces on it by column.
- Changing how agents walk, rest, chat or fetch coffee. The behaviour stays;
  only where it reads its facts from moves.
- Converting today's code-drawn furniture (side table, fish tank, rugs and the
  rest) into sprites. They join the catalog as built-in painters (see the
  catalog).
- A general expression language in the format. See "Placement features".

## Anti-goals

These would make the work a failure even if it ran.

- **A layout that seals the office.** Every walkable cell must stay reachable
  from the elevator, and every desk routable, at every size. That is today's
  #566 guarantee (`compute.go:452`) and it carries over to every file.
- **A panic or a hang from a layout at some size.** Today `Compute` panics if
  its guard fails. A file layout that fails falls back, or reports "too small".
- **Two sources of truth for a piece's size.** The catalog is the one place a
  footprint, a seat offset or a dwell time is written.
- **A format nobody can write by hand.** The fidelity features are optional. A
  plain layout needs only a grid, a legend, stretch marks, desks and a lane.
- **Quietly losing today's look.** No difference between a file and `Compute`
  ships without being listed and the owner seeing the list.

## Constraints

Carried from the project's first design
(`docs/superpowers/specs/2026-11-26-tuios-agent-floor-design.md`):

- `.golangci.yml` belongs to the owner. Never edit it. All code passes it with
  0 issues.
- No Rust. This goes in every subagent's instructions, reviewers' included.
- Tests never touch the owner's live tuios daemon, sockets or tmux.
- The earlier office is untouched.

And for this work:

- **Determinism.** A layout at a given pane size and floor produces the same
  floor every time. Seeded choices use the floor seed (`layout.FloorSeed`) and
  the repo's `rng` package, never time or a global RNG.
- **Speed.** `floor.Capacities` lays out all ten floors (`agent.MaxFloors`) on
  every resize: about 5 ms at 226x148 and 150 ms at 1000x800 today
  (`internal/scene/floor/capacity.go:19`). Resolving a file layout must stay
  within that. Parsing happens once, at start, with the pack.
- **The reference images guard the work.** `internal/scene/engine_test.go`
  compares painted frames with the reference PNGs in `internal/refimg/testdata`
  at 100x40, 168x59 and 226x75. Stages 1 to 3 change no pixel, so those tests
  pass unchanged through them.
- **Desk order is load-bearing.** Agents keep a floor-local desk index
  (`Scene.HomeDesks`), and `maxDesks` takes the first N. A file must produce
  desks in a defined order, and today's office files must reproduce
  `computePodDesks`'s order (full pods, then partial columns, then the partial
  row, `internal/scene/layout/pods.go:88`).

## Approaches

Each decision below lists the options weighed, the owner's pick and why.

**How a static file fills a pane of any size.**
- Fixed size, centered, falling back to the built-in office in a smaller pane.
  Simple, but big panes look empty and capacity depends on the layout.
- **Stretch marks (chosen).** The file marks rows and columns as fixed, stretch
  or tile, so the desk block repeats and corridors widen. The file decides the
  look at every size, and the office still fills the pane as it does today.
- Zones only: the file marks areas by share and the engine furnishes them.
  Fits any size, but the file decides only the floor plan.

**Which furniture a file may name.**
- Only today's furniture kinds. The painter barely changes, but new furniture
  needs Go.
- **Any sprite in the pack (chosen).** New furniture is a `.sprite` plus a
  catalog entry. The cost is a rework of the painter and of the closed kind
  enums (`FurnitureKind`, `WaypointKind`, `FixtureKind`).

**How the view switches.**
- A key that cycles the current floor's layout, or a timer. Both change desk
  counts under seated agents and need rules for that.
- **Config only (chosen).** One layout for every floor, or the default
  rotation.

**Whether today's office becomes a file.**
- File layouts next to today's office: `Compute` stays as the built-in layout.
  Least risk, two producers forever.
- **Every layout is a file (chosen).** One producer. Today's office has to be
  expressible in the format, which is what pushes the format past plain
  stretch marks.

**How close today's office must be.**
- Recognizably the same, simpler: plain format, new reference images.
- **As close as possible (chosen).** The format grows the placement features
  `Compute`'s rules need, and `Compute` stays as the yardstick in tests (the
  owner's idea).

## Design

### Stages

Each stage ends with the office working and every test green.

1. **The furniture catalog.** Furniture definitions move into `pack.toml`, and
   the painter learns to draw a catalog piece by its traits. Today's office
   reads the catalog. No pixel changes.
2. **The floor contract.** Wander zones, the lane, chat groups, light emitters
   and waypoint roles become general fields on `Scene`. Every package outside
   `layout` reads only those. No pixel changes.
3. **The layout file engine.** The parser, the stretch resolver, the rules, the
   config key and the flag, and one new layout that isn't an office variant. A
   pinned layout comes from its file. With no layout set, floors still come
   from `Compute`.
4. **Today's office as files.** A converter drafts the five variant files from
   `Compute`. The comparison test drives them to match. The owner reviews the
   accepted differences. The default switches to the files, and `Compute`
   leaves the product.

### Stage 1: the furniture catalog

`layout.Def` (`internal/scene/layout/decor.go:359`) is already a data table:
footprint, padding, ground alignment, whether one agent occupies it, whether
it's exclusive, dwell window and approach sides. It moves into `pack.toml`, one
`[furniture.<name>]` table per piece, beside the sprite's `[animations.<name>]`.

An entry holds:

- **Its art**: one of `sprite = "<animation>"` (its visual size is the
  sprite's frame size), `painter = "<built-in>"` (a fixed Go painter, with its
  `visual` size given), or neither, for a pure slot like a meeting chair spot.
- **Its ground**: `footprint`, `pad`, the ground alignment on each axis, and
  `pivot` (center or top-left).
- **Its seats and stands**, for a piece agents use. Each seat has an offset
  from the piece's anchor, a facing relative to the piece's own, an approach
  set, a dwell window, `occupies` and `exclusive`. A couch is one body with
  three seats (today's `seatDX`, `decor_place.go:14`). A kitchen island is one
  body with four stands (`rooms.go:353`).
- **Its traits**, from a closed list written once in Go:
  - `loop`: cycles its frames (plants, aisle decor).
  - `busy`: frame 0 when idle, its loop while someone uses it, recoloured from
    the theme's appliance colours (the printer and vending machine,
    `paint/fixtures.go:178`).
  - `steam`: steams from the sprite's `steam` mark (the coffee machine).
  - `coffee`: an agent leaving it carries a cup back to its desk (today
    `PantryWaypoint`, `walk/target.go:180`).
  - `pose`: how an occupant shows. `sit` (the seated sprite, the back view
    facing north), `side` (side-seated, mirrored by facing), `stand`, or
    `hold_coffee`. These are today's `figure/seat.go:25-90` cases.
  - `chat`: `solo`, `group` or `none` (today's `chitchat.go:138` classes).
  - `desk`: a home desk, with screen glow, cup, papers, lamp and its chair and
    filing cabinet (today's `paintDesk`, `paint/fixtures.go:120`).
  - `light`: gives off light (the floor lamp, the desk lamp).
  - `flip_back`: drawn mirrored when seen from behind (a meeting sofa south of
    its table, the lounge couch).
  - `area`: sized by a box rather than a sprite (rugs, mats, the runner).
  - `plant_repel`: scatter plants keep clear of it (today's `RepelsPlants`).

The built-in painters are today's code-drawn pieces (`paint/furniture.go`):
area rug, doormat, runner, side table, kitchen island, fish tank, water cooler,
trash bin, meeting chair, coat rack and notice board. Today's office uses them,
so its pixels don't move. New layouts may use them too. The pack already holds
sprites for several of them (`side_table`, `kitchen_island`, `fish_tank`,
`water_cooler`, `meeting_chair`, `coat_rack`, `notice_board`). Switching to
those would change pixels, so it's left for later.

Catalog entries are parsed and checked with the pack (`art.LoadBundled`). An
unknown trait, a seat without a dwell window or a footprint larger than its
visual is a load error, as a bad sprite is.

`Def` and its callers then read the catalog. Today's kind enums stay, mapped
to catalog names, until stage 2 retires the ones outside `layout`. The stage
ends when the reference-image tests and the layout tests pass unchanged, apart
from tests that asserted the Go table's literal values, which now assert the
catalog's.

### Stage 2: the floor contract

The packages outside `layout` that read today's office by name:

- `walk/target.go:114` picks aimless wander zones by name: a window strip 30,
  the pantry 25, the corridor 20, the cubicle band 15, meeting room 0 at 10, a
  missing room standing in as the strip. If none is routable, it falls back to
  the corridor's middle row.
- `walk/floor.go:94` gives the router the corridor as its preferred zone.
- `chitchat.go:138`, `figure/seat.go` and `walk/target.go:180` switch on
  `WaypointKind`.
- Chat groups come from `Waypoint.RoomID`/`HasRoom`, meaning a meeting room's
  slots.
- `light` and the painter read classic-only helpers such as
  `Scene.FloorLampBase` and `Scene.CoffeeMachine`.

They become general fields:

- `Scene.WanderZones []WanderZone{Bounds, Weight}`, rolled in order as
  `pickAimlessDest` rolls them today. `Compute` fills them with today's
  weights, with the same stand-ins for a missing room, so no roll changes.
- `Scene.Lane`: the router's preferred zone and the aimless fallback. `Compute`
  sets it to the corridor.
- Each `Waypoint` carries its catalog piece and seat (and so its traits), and a
  `Group` (a gathering area's id, or none) in place of `RoomID`/`HasRoom`.
  `chitchat`, `figure` and `walk` read traits, not kinds.
- Light emitters and other trait-driven facts are lists on `Scene`, built from
  the catalog.

The stage ends when no package outside `layout` reads `CubicleBand`,
`CubicleAisle`, `Corridor`, `Pantry`, `Lounge`, `MeetingRooms`, `PodDecor`,
`Plants`, `WallDecor` or a `WaypointKind` constant, and every pixel is
unchanged. The builder finds any other reader with a search. This list is what
the code shows today.

### Stage 3: the layout file

#### Shape

A `.layout` file is UTF-8 text. `#` starts a comment, as in a `.sprite`.
Directives start with `@`. The pieces:

- `@layout <name>`: its name in the config. It must match the file name.
- `@legend`: one line per character. It maps the character to a meaning:
  floor, blocked floor, a region, a catalog piece (with its facing), a finish
  area, or a gathering area.
- `@panel <name>`: starts a panel (see Panels). A one-panel file may omit it.
- `@layer plan` and `@layer furniture`: a panel's two grids, the same size. Layers let
  a region letter and a furniture anchor share a cell, the way a `.sprite`
  holds several `@frame` blocks.
  - The plan layer holds the floor, blocked cells, regions, gathering areas,
    the lane, wander zones and the stretch margins.
  - The furniture layer holds one anchor character per placed piece.
- Directives for regions, walls and placement features (below).

**Scale.** One character is one scene pixel. Column 0 is the first column
inside the insets (`Inner.X`). Row 0 is the floor's first row, the top margin
under the north wall (`Scene.TopMargin`). One scene pixel is half a terminal
cell's height, so the file reads twice as tall as the pane looks. That's the
price of an exact match with `Compute`, which places things on single pixel
rows. (Earlier in the conversation this was proposed as one character per
terminal cell. That can't place a desk on an odd row, so it's corrected here.)

**Wall pieces.** A piece hung on the north wall (today's bookshelf and meeting
screen) is anchored in a wall row above row 0. It stands on the wall's foot by
column, as `placeWallDecor` does (`decor_place.go:130`). The engine still owns
the sign, the clock, the door and the exit sign. A wall piece that would cover
the sign drops, as today.

#### Panels

A layout is a frame of one or more panels (the owner's pick: "I like
pannels"). Each panel is its own pair of plan and furniture grids with its own
stretch margins. The frame is a small grid of panel names with stretch marks of
its own, which says how the panels share the floor: for today's Standard
office, a west column, the divider and the desk area, split by weight as
`Pct(innerW, midXPct)` splits them (`compute.go:241`).

Panels exist because one pair of margins can't describe today's office. The
west column and the desk area divide the same rows independently: the
meeting/pantry wall sits at half the usable height (`compute.go:254`) while the
pod rows repeat on a 36-row stride (`pods.go:30`). At 168x59 that wall falls
between two pod rows, and at 226x75 it falls across one. On a shared row axis
its row would be copied with every pod or would jump as pods are added.

A plain layout is one panel, and needs no frame. Regions, the lane, wander
zones and gathering areas may span panels: after stretching they are boxes in
floor coordinates. Walls on a panel's edge are declared like any region edge.
Placement features may refer to a region or piece in another panel.

#### Stretch marks

Each panel's plan layer has a margin row across its top and a margin column
down its left. Each mark says what its column or row does as the pane grows or shrinks:

- **fixed**: always one pixel.
- **stretch, with a weight 1 to 9**: repeated to share the free space by
  weight. A span may carry a minimum and maximum size (`@span` directives).
- **tile**: a run of tile marks is copied whole as many times as fits. Tiles
  may run on both axes at once, for the pod grid. A cut mark inside a tile says
  where a partial copy may end, so a tile can add part of a pod the way
  `computePodDesks` adds partial columns and a partial row.

Today's office needs splits like `Pct(innerW, midXPct)` (`compute.go:241`) and
pod counts like `(rightW - aisle/2) / strideX` (`compute.go:309`). The rounding
rule of stretch and tile must reproduce those, and the comparison test checks
it.

#### Regions, walls and doorways

A region is a named rectangle on the plan layer: a meeting room, the pantry,
the lounge, the desk area. After stretching, its bounds are what placement
features and fit conditions refer to.

Interior walls are declared on region edges, not drawn. Each declared edge has
optional doors at a percentage along it. This is the model `deriveRoomWalls`
already uses (`walls.go:289`): walls are a function of the rooms, merged,
trimmed and cut by the existing resolver, at today's thicknesses (6 px across,
4 px along) and today's 14-px doorway. A drawn wall would have to stay exactly
4 or 6 pixels thick with an exactly 14-pixel door at every size, and stretch
marks can't promise that.

Blocked cells on the plan layer mark floor nobody walks on that isn't a wall or
furniture.

#### Furniture

An anchor character on the furniture layer places one catalog piece. Its pivot
and its art come from the catalog, and the legend gives its facing. A piece's
anchor moves with the row and column it sits in. In a tile, it's copied with
the tile. In a stretch span, it keeps its offset from the span's start, unless
a placement feature positions it.

A desk is a piece with the `desk` trait. The legend's facing for it is the
seated agent's facing. The engine keeps today's desk rules:
- A north-facing desk whose seat has no approach turns south (`compute.go:497`).
- The seeded seat nudge stays (`decor.go:506`).

Desk order is the order a file defines (builder's call). The office files must
reproduce `computePodDesks`'s order.

#### Where agents walk and gather

- **Walkable floor** is the floor less walls, blocked cells and every placed
  piece's padded footprint, built by today's mask builder.
- **The lane** is one region per layout, required. It's the router's preferred
  zone, the aimless fallback, and where the runner finish usually lies.
- **Wander zones** are regions with a weight. A file with none gets one zone,
  the whole floor.
- **Gathering areas** are regions marked `gather`. Every seat and stand inside
  one forms one chat group, as a meeting room's slots do today. Outside a
  gathering area, a seat chats by its catalog `chat` trait.
- **Finish areas** (rugs, mats, the runner) are regions or boxes drawn by an
  `area` piece. They're flat, under the sorted scene, as backdrop fixtures are
  today.

#### Placement features

These exist so today's office can be matched. Each is optional per piece, and
each maps to rules `Compute` already has:

| Feature | What it says | Today's rule it covers |
|---|---|---|
| `at x%,y% of <region>` with insets and clamps | position within a region | pantry counter at 60%/65% (`rooms.go:215`), couch at 35% of the band (`decor_place.go:21`), trio sofas at 20%/80% (`rooms.go:116`) |
| `beside <piece> <side> gap <n>` | position relative to another piece | lounge lamp and side table (`decor_place.go:95`), meeting chairs at the table ±9 (`compute.go:719`), coat rack, doormats |
| `if <region>.w/.h <op> <n>` | appear only when it fits | coat rack `W > 20` (`rooms.go:78`), water cooler, trash bin, trio fit (`compute.go:128`) |
| `alt a \| b` | first alternative that fits | large or compact pantry counter (`compute.go:246`) |
| `slide <axis> <reach> clear_of <set>` | slide to the first clear spot | vending machine and printer (`compute.go:629`), aisle decor (`pods.go:257`), whiteboard (`decor_place.go:171`), off the counter (`rooms.go:242`) |
| `gives_way_to <set>` | drop on overlap, in order | pantry small pieces (`rooms.go:312`) |
| `pick <set> per floor` | seeded pick, no repeat between neighbours | aisle decor (`pods.go:178`) |
| `scatter <px>` | seeded jitter and nudge | scatter plants (`decor_place.go:336`) |
| `optional <rank>` | dropped in rank order while the office is sealed | the #566 ladder: aisle plants, then floor-standing wall decor, then all plants (`compute.go:472`) |
| `@fallback <layout> below <w>x<h>` | another layout below a size | Dense becomes Standard below `MinDualMeetingH` (`compute.go:238`) |
| `@span min/max` on stretch spans | size limits with priority | the meeting room giving rows to the pantry (`compute.go:251`) |

Clamps and `beside` refer to a region's or another piece's box, plus a pixel
offset. They never take arithmetic. Some of `Compute`'s rules chain several
boxes (the snack shelf clamps below the counter's padded north, `rooms.go:325`).
Where a rule needs more than this table, the builder brings it back to the
owner as either a new named feature or an accepted difference. The builder
doesn't invent an expression language.

#### Rules

Checked when a file loads. Bundled files are loaded by a test, so a broken file
fails `go test`, not the office:

- The layers are the same size. Margins hold only stretch marks.
- Every character used is in the legend. Every piece name is in the catalog.
- Regions are rectangles. There is exactly one lane and at least one desk.
- Anchors stand on floor at the drawn size.
- A fallback names a bundled layout, with no cycles.
- The file resolves at its drawn size with every check below passing.

A load error names the line, as a `.sprite`'s does (`art.LineError`).

Checked every time a layout resolves at a pane size, before anything uses it:

- Every walkable cell is reachable from the door threshold at the coarse
  router's granularity, and every desk seat is routable (`compute.go:452`).
  While that fails, optional pieces drop in rank order. If it still fails, the
  layout doesn't fit that size.
- Nothing blocks the elevator's threshold or the door's column, today's fish
  tank rule (`decor_place.go:117`).
- Every piece lies inside the floor. No two exclusive seats share a cell.

A layout that doesn't fit uses its fallback. With no fallback, the floor
reports "too small", as a pane under `layout.MinSize` does today
(`internal/tui/office.go:81`). The minimum size of the layouts in use is the
largest of their minimums: fixed spans plus span minimums plus one copy of
each tile. For today's office files, the comparison test checks that this
equals today's `MinSize`.

#### Choosing a layout

- `config.toml` gets `layout = "<name>"`. An unknown name gives a warning and
  the default, as other bad config values do.
- `--layout NAME` overrides the config, as `--theme` does. An unknown name is
  an error.
- `cmd/snap` gets `--layout` too.
- With neither set, floor N takes the office layout `floorVariantOf` gives it
  today (`compute.go:157`), so every floor looks as it does now.

Stage 3 ships one new layout that isn't an office variant, to prove the format
on its own terms. It's a plain open floor that uses only the core format, and
the owner can describe a different one. Until stage 4, an unset layout still
comes from `Compute`.

`docs/LAYOUTS.md` is the author's guide: the format, the legend, stretch marks,
the rules, the catalog and its traits, with the new layout as the worked
example.

### Stage 4: today's office as files

> **As closed, 2026-11-28.** The owner accepted stage 4 as complete in the
> form it was built, not as written below. Exact parity everywhere was
> measured to be impossible for layout files. What is on `main`: the default
> office is the layout `office` (five variants as chains of drawings, exact
> for floor 0 at the three reference panes, an approximation elsewhere), and
> `Compute` is not removed from the source: it stays as the yardstick for
> tests and the two developer commands, and is not linked into the program.
> See "Outcome, 2026-11-28" and `docs/office-files-differences.md`.

1. **Draft.** A converter (a test helper or a small `cmd`, builder's call)
   runs `Compute` for each variant at a drawn size and writes the plan and
   furniture layers. A person then adds the stretch marks, regions and
   placement features.
2. **Compare.** A test lays out each variant from `Compute` and from its file
   across a sweep: every width from the minimum up to at least 400 at a fixed
   step, the same for heights, the three reference sizes, and viewports with
   insets. It compares field by field:
   - desks, with their order and facing
   - waypoints, with their piece, seat, position, facing and group
   - walls and doorways
   - the walkable mask
   - every fixture, with its box, sort row and tie
   - wander zones and the lane
   It reports every difference with its size and floor.
3. **The bar.** An exact match at each file's drawn size. Everywhere else, an
   exact match is the target. Every difference that remains goes in an
   accepted-differences file in the test's `testdata`, with its cause. The test
   fails on any difference not listed there. The owner reviews that list before
   the default switches.
4. **Pixels.** The reference images draw floor 0, which is Standard. The
   Standard file must match `Compute` exactly at 100x40, 168x59 and 226x75, so
   the reference images keep guarding it unchanged. No accepted difference is
   allowed at those sizes. The images can't be regenerated: that needs
   the reference's Rust tool, which is ruled out, and it would only redraw today's
   look.
5. **Rules the feature table misses.** The table is known to be incomplete.
   The reviewer found these with no matching feature:
   - the lounge dropping as one unit when its east ground passes the door
     threshold (`compute.go:404`)
   - the notice board taking the nearest free window pane (`fixtures.go:479`)
   - the pantry entry mat cut by the north doorway and shifted off the cooler
     (`fixtures.go:578`), and the doormat hidden under other pieces
     (`fixtures.go:560`)
   - the whiteboard snapping to the gaps between pod rows and avoiding a pod
     whiteboard in its columns (`decor_place.go:171`)
   - the bookshelf spreading east past the sofa's drain edge
     (`decor_place.go:214`)
   - a plant stepping around the stop that blocks it (`decor_place.go:367`)
   - the lounge rug clamped to the first desk row and the meeting rug clamped
     off the corridor
   - the #566 ladder's first rung dropping plants by where they settled, not
     by a fixed rank (`compute.go:475`)
   - the pod grid's extra gap of one row per 20 canvas rows (`compute.go:78`)
     and the aisle at 10% of usable height, at least 8 (`compute.go:66`)

   After the converter's first difference report, the builder brings every
   uncovered rule to the owner as one batch, each with a recommendation: a new
   named feature, a behaviour of a built-in painter or trait, or an accepted
   difference.
6. **Switch.** The default rotation takes the five files. `Compute`, its
   variant code and its own tests leave the product. The comparison stays as a
   regression guard on the file engine, with `Compute` kept as test-only code
   it imports. Deleting that oracle later is the owner's decision.

### Where the code goes

This is a sketch. The package split is the builder's call.

- `assets/pack.toml`: the `[furniture.*]` catalog.
- `assets/layouts/*.layout`: embedded with the sprites (`assets/assets.go`).
- `internal/scene/art`: catalog parsing beside the pack.
- `internal/scene/layout`: the floor contract, the mask, walls, the
  reachability guard and the approach geometry, all of which stay. The file
  parser, stretch resolver and placement features go here or in a new package
  under `internal/scene`.
- `internal/scene/engine.go` and `internal/scene/floor/capacity.go`: call one
  entry point that resolves the active layout for a viewport and floor.
- `internal/scene/paint`: catalog-driven fixtures by trait, plus the built-in
  painters.
- `internal/scene/walk`, `internal/scene/figure`, `internal/scene/chitchat`:
  read the contract (stage 2).
- `internal/config` and `cmd/tuios-agent-floor`: `layout` and `--layout`.
- `cmd/snap`: `--layout`.

## Calls made in this design, for the owner to check

1. **One character per scene pixel**, not per terminal cell, so a file can
   match `Compute` on odd rows. Files read twice as tall as the pane looks.
2. **The north wall stays drawn by the engine.** Files cover the floor and hang
   pieces on the wall by column.
3. **Layouts are built in only.** No layout directory under `~/.config`.
4. **Walls are declared on region edges, not drawn**, so thickness and doorway
   width hold at every size.
5. **Today's code-drawn pieces join the catalog as built-in painters**, so
   their pixels don't move. Their unused sprites stay unused.
6. **The default rotation keeps today's floor-to-variant mapping**, and
   `--layout` mirrors `--theme`.
7. **The bar for stage 4 is exact at the drawn size, plus an owner-reviewed
   list of accepted differences elsewhere**, with the test failing on anything
   unlisted.
8. **`Compute` stays as test-only code** after stage 4, so the comparison keeps
   guarding the file engine.
9. **The Standard file matches exactly at the three reference sizes**, so
   the reference images stay as they are.
10. **A layout that fails at a size falls back or reports "too small"**, never
    a panic.
11. **Stage 3 ships one new plain open-floor layout**, plus `docs/LAYOUTS.md`.
12. **No expression language.** Rules the feature table can't express come
    back to the owner as one batch after the first difference report.

## Left to the builder

- The exact syntax: characters, keywords, how margins and directives are
  written, how placement features attach to an anchor.
- The rounding rules of stretch and tile, held to `Compute` by the comparison.
- Desk order in a general file. Office files must match `computePodDesks`.
- Catalog key names and how seats are written.
- Whether desk companions (chair, filing cabinet) are part of the `desk` trait
  or placed in the file. Today a cabinet stands beside every even-indexed desk
  (`pods.go:282`).
- Fixture order for ties between pieces at one sort row, consistent with
  today's roster (`fixtures.go:237`) for the office files.
- The package split, caching and speed tactics within the budget above.
- The converter's form, and the step of the comparison sweep.
- Which plain open-floor layout to ship in stage 3, unless the owner describes
  one.

## Risks

- **The format may grow.** `Compute` has many small conditional rules (see the
  feature table). Matching them all may push the format past what's comfortable
  to write by hand. The rule against an expression language, and the accepted-
  differences list, are the brakes.
- **Stage 2's role switch is wide.** `WaypointKind` reaches walking, seating
  and chat. The reference images and the existing walk and chat tests are the
  guard.
- **The comparison is only as good as its sweep.** `Compute` behaves
  differently at thresholds (a meeting room fitting its trio at width 30, two
  meeting rooms at height 80, the roomy band at 60). The sweep must cross every
  threshold the code names.

## Outcome, 2026-11-28

This section is written after the work, and nothing above it was changed except the status line under the title. It says what was built, what stage 4 proved and measured, why stage 4 as written cannot be met, the way forward the owner chose and what stage 4B built of it, and the decision that is left (whether the default switches).

### What was built

Stages 1, 2, 3A, 3B and 4A are built. Each has a plan and notes under `docs/superpowers/plans/`.

- **Stage 1, the furniture catalog** (`2026-11-27-layout-files-1-catalog.md` and its notes): furniture definitions live in the catalog, and the painter draws a catalog piece by its traits.
- **Stage 2, the floor contract** (`2026-11-27-layout-files-2-contract.md` and its notes): wander zones, the lane, chat groups, light emitters and waypoint roles are general fields on `Scene`.
- **Stage 3A, the builder** (`2026-11-27-layout-files-3a-build.md` and its notes): `layout.Build` makes an office from a plain `Floor`.
- **Stage 3B, the layout file** (`2026-11-27-layout-files-3b-file.md` and its notes): a `.layout` file describes an office. `layout = "name"` in the config or `--layout NAME` chooses a built-in layout, and one ships, `open-floor`. With none chosen the office is today's, unchanged. The guide is `docs/LAYOUTS.md`.
- **Stage 4A, parity** (`2026-11-28-layout-files-4a-parity.md`, its notes, and `2026-11-28-layout-files-4a-gaps.md`): `layout.Lift` turns one of today's floors, as `layout.Compute` lays it out, into a plain `Floor`. `blueprint.Write` and `cmd/layoutgen` write a `Floor` as a layout file.

### What stage 4A proved

Lifted and built back, a floor of today's office is the same office in everything the rest of the program reads, on all 12,290 floors tested: ten floors at panes up to 400 by 300 pixels, panes with insets, and desk caps. It paints identical frames on the sampled floors. `blueprint.Write` writes today's office at one pane size as a layout file that reads back as exactly the same floor, tested on 3,060 floors. So today's office at any one pane size is a layout file.

### What the measurement found

The 4A notes (sections 3 and 4) measure how today's office changes with the pane. The zones and the desk grid follow exact formulas: the zones are exact on all 608 panes of every floor, and so is the desk lattice. The pieces do not. Across pane sizes each floor shows 83 to 136 different sets of pieces present (floor 0: 131, 1: 111, 2: 86, 3: 83, 4: 136). Pieces appear at their own width and height thresholds. Some give way and later reappear, and many slide to a clear spot. Plants and the decor in the aisles between pods are dealt by a seeded shuffle that differs by floor.

A file made of fixed, stretch and tile marks cannot reproduce the left column's percent, the half pods, the pieces that appear, give way or slide, or anything seeded. This is a finding of the measurement and of working through the resolver's rules by hand. Some of the entries in the notes' section 4 were worked by hand and not run.

Stage 4 as written asks for five stretching files that match today's office exactly at the three reference panes and closely elsewhere, with `Compute` removed and no general expression language. As written it cannot be met: one stretching file with fixed features cannot be exact at three unrelated pane sizes, and matching everywhere would mean re-implementing today's layout rules as a rule language, which the design rules out. Stage 4B met it in a changed form: chains of drawings, exact at the three panes through `@exact`, close elsewhere, and with `Compute` kept (below).

### Three ways forward

This is the choice as it stood after 4A. The owner did not answer it. Stage 4B took the second forward without that answer, on what the owner had said when the design was written, before the measurement ("every layout is a file", "as close as possible"), and built it as an approximation (next section). The owner can still choose otherwise: nothing they had has changed. Two independent reviews had recommended the first.

| Way | What it gives | What it costs | What it gives up |
|---|---|---|---|
| 1. Today's office stays procedural. File layouts are for new offices. Optionally, today's office is delivered through `Lift` and `Build`, so there is one builder. | Today's office exactly as it is. The file format stays as it is. The optional part leaves one way to build an office. | Little for the main part. The optional part adds a `Lift` and `Build` step to every office made by `Compute`. | Today's office is not a layout file that follows the pane. `Compute` stays. |
| 2. Five stretching files that are recognisably today's office, with `Compute` removed. | Today's office as files, and `Compute` gone. | Format additions: at least percent splits between panels, a cut mark inside a tile, a per-piece minimum pane size, desk numbering per tile copy, a floor-to-layout table and a seeded pick. | Exactness: the files differ from today's office at most sizes. |
| 3. Placement rules that match `Compute` everywhere: slide clear of a set, gives way, nearest free spot, clamps, percent with a minimum, conditions, seeded scatter. | An exact match at every size, with `Compute` removable. | A rule language that restates `Compute`'s rules, and a sweep to check it. | The design's rule that there is no expression language. |

### Stage 4B: option 2, built as an approximation

Plan: `docs/superpowers/plans/2026-11-28-layout-files-4b-office-files.md`. Today's office, as `layout.Compute` makes it, now also exists as layout files and is chosen with `--layout office` or `layout = "office"`. 4B did not switch the default; the switch came after it ("Switched, 2026-11-28", below).

**What 4B built.**
- Seven fixed format additions in two rounds, each one fixed thing with no formula, absent meaning "as before": a panel's share as a percent (`@frame … <panel>:<n>%`); the tile cut `T`, after which one last partial copy may end; `from <w>x<h>` (and, in the second round, `until <w>x<h>`) on a piece or finish; `@desks pods`; `@exact <w>x<h> <layout>`; a lane share (`@lane … N%`); `@pieces numbered`. All are documented in `docs/LAYOUTS.md` and fuzzed. `@desks pods` works and is tested, but none of the office drawings uses it: they tile the last pod, and with the tile there `pods` numbers the tiled desks before the fixed ones, so a drawing would not be exact at its own pane. They use `@desks written`, and the seat order differs from today's as measured below. The word stays for new offices drawn with tiles.
- Five variants as chains of drawings joined by `@fallback`: standard 25, senior 25, open-plan 20, lounge 25 and dense 29 drawings, each generated from today's office at one pane by `layoutgen` and then given stretch marks, plus three exact drawings of floor 0. The 124 drawings were generated by Python scripts recorded only in the appendix of `docs/superpowers/plans/2026-11-28-layout-files-4b-method.md` (as written there, for the standard floor; the other variants used changed copies that are not in the tree); no command in the tree remakes them. Remaking them means re-running those scripts by hand, and the files are otherwise maintained by hand.
- The layout `office`: floor `n` takes the file of the variant `layout.Compute` gives it (floors 0 to 4 are standard, senior, open-plan, lounge and dense; every other floor takes one of the five by today's table, not in turn: floor 5 is standard, 6 dense, 7 standard, 8 senior). The name has no file of its own.
- A closeness measure (`blueprint.Measure`, `go run ./cmd/layoutdiff [--full]`), a ratchet test (`internal/scene/blueprint/testdata/office-closeness.golden`), and `docs/office-files-differences.md`. The ratchet holds, per floor over the short sweep's 131 panes: no pane without an office; the identical panes; the panes that are identical or differ in furniture only; those that are identical, furniture only or differ in stops; the worst desk delta; and the panes with today's desk count, today's desk places, every desk in today's order, today's first six seats and today's stops. It does not hold zones, walls or walkable agreement on the other panes (the per-variant tests add the lane for standard and dense).

**How close it is.** These numbers are copied from `docs/office-files-differences.md` as `go run ./cmd/layoutdiff --full` wrote it on 2026-11-28 (the sweep's 619 panes, 55x45 to 320x220 pixels, each variant against its own floor). At the three reference panes (100x78, 168x116 and 226x148 pixels) floor 0 is today's office exactly: `layout.Differences` finds nothing and all twelve reference images match. Over the sweep, out of 619 panes:

| Variant (floor) | Identical | Furniture only | Stops differ, otherwise furniture only | Today's desk count | Every desk today's, in today's order | First six seats today's | Stops today's | Walkable cells agreeing |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| standard (0) | 7 | 40 | 2 | 603 | 184 | 186 | 290 | 90.6% |
| senior (1) | 4 | 58 | 2 | 603 | 186 | 188 | 297 | 91.5% |
| open-plan (2) | 3 | 13 | 3 | 618 | 169 | 169 | 157 | 90.8% |
| lounge (3) | 4 | 25 | 0 | 619 | 200 | 330 | 272 | 92.7% |
| dense (4) | 4 | 38 | 0 | 612 | 201 | 275 | 284 | 91.9% |

The first three columns are exclusive; every other pane is counted under its first other difference, mostly "desk" (411 to 449 of 619 panes) or "lamp" (120 to 171). The last five columns count wherever that part is today's. The files build an office on every pane where today's lays out. Past the sweep, at a dozen panes up to 1000x798 pixels (the largest the app paints), the files seat today's desk count on only 32 of 60 floor-panes, mostly more desks than today's on tall panes (up to 62 more) and up to 10 fewer on the senior floor.

**What a person sees differ.** The lane is today's on every pane of the sweep (the final review's count) and the desk count on 97% to 100%; the desks themselves are not. Every desk stands at today's place in today's order on only 27% to 32% of panes; on 44% to 56% some desks stand elsewhere, and on the rest of the others they are numbered in another order, so most agents sit at other desks than today. The stops agents walk to (which pieces, how many of each) differ on 52% to 75% of panes: a printer, phone booth or standing desk missing, or a printer or standing desk repeated with the desk tile. Furniture differs too, from things a fixed file cannot say: desk rows a row or two off between the heights the drawings were made at; the floor lamp beside the couch a few columns off; plants and pod decor fixed where drawn, since today deals them by a seeded shuffle; on wide panes the fish tank, lamp, whiteboard and a plant repeat with the desk tile; one desk column short at a few widths. The full list with frequencies is in `docs/office-files-differences.md`, and `docs/office-files-pictures/` has side-by-side pictures of floor 0 at six panes (the three reference pairs are byte-identical).

**What it costs.** 128 layout files (the five chains, three exact drawings and `open-floor`), 3,992,037 bytes of layout text embedded in the program, which grows by 44% (9,272,037 to 13,325,439 bytes, built at c9f751a and at the fix wave's commit). Every user pays the start-up: all 128 files are parsed and checked together as the program starts, about 60 to 90 ms where `open-floor` alone took 0.2 ms (59 to 87 ms in three runs in the fix wave, 60 to 64 ms in the final review's). The tests: 23.8 s for the built-in sweep test and 32.3 s for the whole blueprint package under `go test -short -count=1` (one run each in the fix wave, 2026-11-28), where the package took 1.9 s before 4B (the final review's). The drawings are kept by hand, as above: a change to `Compute` or to a catalog piece's size fails the five "exact where drawn" tests across 124 files, with no committed tool to redraw them. The facts this section cites from reports outside the repository are copied, with their dates, into `docs/superpowers/plans/2026-11-28-layout-files-4b-notes.md`.

**What 4B did not do.** At the end of 4B, `layout.Compute` still made today's office by default and was not edited (the switch changed that); both golden files, the reference images and `open-floor`'s pin are untouched. The files do not replace it.

### Where the repository stands

Option 2 is built as an approximation. The owner then read the differences and said to switch ("Switched, 2026-11-28", below), so the default is `office`. The switch was carried out on 2026-11-28 by the plan `docs/superpowers/plans/2026-11-28-layout-files-4b-switch.md`. It ended the other way, in which `Compute` stayed the default and the files stayed optional.

### Decided along the way, departing from the design above

- **The grid's row and the apron (`@apron`).** The grids start at the carpet apron, 4 rows above the floor, because today's fish tank, coat rack and lounge seat ground reach onto it, and clipping them changed the desk approaches on 2,896 floors.
- **Placement lines (`@place`).** A piece or desk is placed as if its character stood in a cell of a furniture layer, in the order written, because a lifted floor's pieces are in today's roster order and grids alone would have made files over the 256 KiB cap.
- **The desk order directive (`@desks drawn|written`).** Desks are numbered by position or in the order written, because today's desks are numbered pod by pod, which no position order gives.
- **The comparison of fixtures by what the painter draws.** `layout.Differences` judges which fixtures could paint over one another by `layout.PaintBox`, not by every field, so differences the painter never reads (fixture list order, facing and others, listed in the gaps file) are not differences.
- **Panels share the floor by weight and do not nest.** A frame gives each panel a weight from 1 to 9, and a frame's panels are not themselves frames.
- **The placement features of the design's table are not built.** Of the table under "Placement features", the format has `optional` and `@fallback` and none of the others (position within a region, `beside`, `if`, `alt`, `slide`, `gives_way_to`, `pick`, `scatter`, `@span`). Option 2 or 3 would build some of them.
- **A layout file is the same on every floor.** A file has no per-floor variation, and there is no seeded pick. The floor-to-layout table exists only as the built-in name `office`, which gives floor `n` the file of the variant `layout.Compute` gives it (stage 4B).

### Switched, 2026-11-28

The owner said to switch. With no layout chosen the office is now the layout `office`, and `office` is still a name that can be chosen. The original office, `layout.Compute`, is no longer in the program: it stays in the source, in package `layout`, as the yardstick that tests and `cmd/layoutgen` and `cmd/layoutdiff` use, and a test checks that the built `tuios-agent-floor` and `snap` link none of it. It was not moved to a package of its own, because that needed 54 internal names exported and 20 test files rewritten. Panes larger than 320x220 pixels are accepted as they are; there the files mostly seat more desks than the original did (`docs/office-files-differences.md`, the large-pane table). The golden files that record the original office are unchanged and still checked against it. Statements above that the default has not switched, or that the switch awaits the owner, describe the state before this paragraph.
