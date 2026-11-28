# Layout files, stage 3B (the file): notes for stage 4

Stage 3B gives the office a layout file: `assets/layouts/*.layout`, parsed by
`internal/scene/blueprint` and resolved at a pane size into a `layout.Floor`,
which `layout.Build` makes a `*layout.Scene`. `scene.Input.Layout` names the
file; "" is today's office (`layout.Compute`), untouched. One layout ships,
`open-floor`. Stage 4 turns today's five variants (`floorStandard`,
`floorOpenPlan`, `floorDense`, `floorSenior`, `floorLounge`,
`internal/scene/layout/compute.go:157-178`) into files and holds them to
`layout.Compute`. This file is for the engineer planning that. It is written
from the code on branch `layout-files-3` at the commit that adds it; where it
and the 3B plan's "The format" section differ, the code is right and this file
says so.

Files: `internal/scene/blueprint/file.go` (the types), `parse.go` (text to
`File`), `resolve.go` (`File` at a pane to `Floor`), `bundled.go` (the built-in
set, fallbacks, `Scene`, `MinSize`).

## 1. The format as built

### Text

A file is UTF-8, at most 256 KiB (`maxFileSize`). `\r\n` is read as `\n`, and a UTF-8 byte-order mark at the start is skipped. `#`
starts a comment to the end of the line, in any line but a grid row (a row is
cut at `#` too: `parse.go` `line` cuts every line at the first `#`, so `#`
can't be a cell, and it can't be a legend character either, with one
exception below). A line holding only blanks is skipped, except that it ends a
grid that has rows. A line is a directive when it starts with `@` (after the
comment is cut), otherwise a grid row if a grid is open, a legend line if the
legend is open, and a "stray line" error if neither. Every parse error is a
`*LineError` (1-based line, `file.go:97`). `Parse` never panics.

The `#` exception: while the legend is open, a line that starts `#`, a space
and then a meaning word (`floor`, `blocked`, `region`, `finish`) or a catalog
entry's name is read as a legend line for the character `#` and refused with
a message saying `#` can't be one (`readsAsHashChar`). Any other `#` line is a
comment.

### Directives

All are in `parse.go` (`directive`). `@layout`, `@legend`, `@lane`,
`@fallback` and `@frame` come once each (`once`); `@wall` and `@panel` come
as often as wanted. Any directive but `@cols` and `@layer` closes the open
panel and the legend.

- `@layout <name>`: required. Lowercase letters, digits and `-`, and equal to
  the file's name without `.layout` (`Parse(name, src)` is given that name).
- `@legend`: opens the legend. Each following line is `<char> <meaning>`
  (leading blanks are free; the plan said "indented", the code does not
  demand it). A character is any printable character but a space, `#` and
  `@`; given once. `File.Order` keeps the order written.
- `@lane <region>`: required; must name a region of the legend.
- `@wall <region> <north|south|east|west> [door <percent>]`: a walled edge of
  the region's box; the percent is 0..100, whole digits only. Must name a
  legend region. A wall with no `door` is solid.
- `@fallback <layout>`: another built-in layout to try where this one doesn't
  fit or can't build (below).
- `@panel <name>`: opens a panel; names are unique.
- `@cols <marks>`: once a panel; every character a mark.
- `@layer regions` or `@layer furniture`: opens a grid in the open panel,
  which must already have its `@cols`. A panel needs at least one of each
  kind (the plan said "one or more" without saying one of each).
- `@frame <columns|rows> <panel>:<weight> ...`: weights are a single digit
  1..9 (`@frame` reads exactly one character after the colon). It must name
  every panel exactly once. A file of several panels with no `@frame` is an
  error (`checkFrame`); one panel with none gets weight 1.

### Wall pieces

`Build` drops an `OnWall` piece whose art would overlap the neon sign's panel,
the elevator door's box (`DoorRect`) or the exit sign's (`ExitSignPos`, where
there is one) before anything is built from it (`clearOfTheSign`,
`build.go`). A bookshelf in `open-floor` and in `testdata/plain.layout` survives
at every pane size they fit (counted over widths 100 to 230 by 2 and every
height up to 150: 5478 and 5280 sizes, a shelf at each).

### Grids

A grid row is `<mark><spaces><cells>`, one character a cell. The row's mark
is `=` (fixed), `1`..`9` (stretch of that weight) or `t` (tile). The spaces
after the mark are required unless the row is the mark alone. No tabs. The
first grid of a panel (its first layer, whichever kind) gives the panel's row
marks; every later grid must have as many rows with the same marks (the
error names the line). Every row has exactly as many cells as `@cols` has
marks. Each axis needs at least one stretch mark; a row that is a mark with
no cells fails the cell count.

Trailing spaces on a row are trimmed, so a row can't end in a space cell:
the legend's `floor` character should be visible (`.`), and open-floor uses
`.`.

A regions layer holds floor, blocked, regions and finishes; a furniture layer
holds floor and pieces only (`cellFault`). Several layers of one kind stack:
the cells of one region character in one panel, over every regions layer, must
form one filled rectangle (`checkRegions`), checked at parse time per panel
and again at resolve time over the whole floor (`extent.fault`).

### Legend meanings

(`meaningOf`, `parse.go:577`.)

- `floor`: walkable floor, and "nothing here" on every kind of layer.
- `blocked`: floor nobody walks on (a regions layer only). Each drawn row's
  runs become boxes, merged with the box of the same columns above
  (`blockedBoxes`).
- `<entry> [north|south|east|west] [optional <rank>] [wall]`, each word once,
  in any order. Facing defaults to south. The rank is 1..9; a piece drops
  from the sealed office in rank order (rank 1 first), 0 never drops.
  `wall` hangs it on the north wall: it must be in the furniture layer's
  first row (`errWallRow`); only its column counts. The parser refuses what
  the floor could never place (`pieceFault`, a stricter list than the plan's):
  a desk facing east or west, or `wall` or `optional` (`deskFault`); a piece
  with the `area` trait (write it as `finish`); a seat entry placed apart
  from its body (`couch_seat` and the like); a piece with no stop and no seats
  that faces other than south (north too where its entry has `flip_back`);
  and a stop or body on the wall.
- `region <name> [gather] [wander <share>]`: a named box. The share is
  1..1000. Names are unique.
- `finish <entry>`: a flat area drawn by an entry with the `area` trait
  (`area_rug`, `doormat`, `runner`); it must be one filled rectangle.

Every legend character except `floor` and `blocked` must be drawn by some
grid (`checkDrawn`). Every piece name must be in the catalog
(`art.BundledFurniture()`), so a footprint, a seat offset or a dwell is
written only there.

### Stretch and tile arithmetic

(`resolve.go`: `stretched`, `takeCopies`, `shareOut`.) A panel's drawn size is
its number of marks on each axis; the smallest floor box a file fits is
`MinSize()`: the panels' drawn sizes summed along the frame, the largest
across it. For an axis of `size` pixels with `n` marks:

1. `extra = size - n`.
2. Tiles go first. A tile is a maximal run of `t` marks. Going round the
   tiles in the order written, each takes one more copy while one still fits
   in what is left of `extra`; a tile whose copy doesn't fit is passed over,
   and the round goes on until no tile's copy fits (`takeCopies`; whole
   rounds are taken at once). The plan said "each takes one more copy while a
   copy still fits"; the code passes over the one that doesn't fit and carries
   on with the others.
3. What is left of `extra` goes to the stretch marks by weight: each gets
   `floor(left * weight / total)`, and the pixels still left over go one each
   to the stretch marks in order, first to last (wrapping if more than there
   are marks) (`shareOut`).
4. A fixed line is one pixel wide, once. A stretch line is `1 + its share`
   wide, once. A tile's lines are one wide a copy, copies side by side, the
   tile's lines in order within each copy.

### What repeats

A region or finish cell repeats with its column or row (the box grows). A
piece or desk anchored in a fixed or stretch column or row stays in its first
copy: its anchor is the first pixel of that line. One anchored in a tile is
copied with every copy of the tile, both ways where it stands in a tile on
each axis. A `wall` piece has its row's copy count fixed at 1 (only the
columns repeat). A blocked cell repeats like a region cell.

### How panels share the floor

(`laidOut`.) The floor box is `layout.FloorBox(v)`: the inner area below the top
margin, the box `Floor.Check` holds desks, regions and finishes to. Column 0 of
the first panel is its left edge and row 0 its top. Along the frame's axis each
panel gets its drawn size plus a share of the extra by its weight (the same
`shareOut`, so a frame weight shares what is left after every panel's drawn
size, it is not a percent of the whole). Across it each panel gets the whole
floor box. Panels abut in the order the frame names them, first at the box's
corner.

### Order

(`sortedDesks`, `sortedPieces`.) Desks are numbered top to bottom, then left
to right, by resolved anchor, across all panels (a stable sort, so the file's
order breaks a tie only through the sort's stability). Pieces are ordered by
furniture layer, counting layers through the panels in the order written (not
the frame's order), then top to bottom, then left to right. The order of
`Floor.Pieces` is both the waypoint order and the fixture tie order
(3A notes, "One order is two orders"). Regions and finishes come out in the
legend's order (the characters' order in `File.Order`), those drawn at least
once. Walls come out in the order of the `@wall` lines.

### Limits

A floor box over 1024 pixels a side is refused (`maxSide`; no pane is over
1000 by 800). More than 16384 desks and pieces together (`maxPlaced`) and more
than 16384 blocked boxes (`maxBlocked`) are refused: a small tile on a big pane
would copy them without end. Frame and stretch weights are 1..9, a wander
share 1..1000, an optional rank 1..9, a door 0..100. A panel whose grids differ
in size, or a region that isn't one filled rectangle after stretching, is an
error from `Resolve`. A box under `MinSize` is `errTooSmall`.

### Fallback chain and `MinSize`

`blueprint.Scene(name, v, floor, maxDesks)` (`bundled.go`): "" gives
`layout.Compute(v, maxDesks, layout.FloorSeed(floor))`; any other name resolves
and builds that file. Any error from `Resolve` or `Build` (a pane under the
drawn size, a sealed office, a `Check` fault) moves to the file's `@fallback`,
and its fallback in turn; false where none builds, or the name is unknown. The
floor index is not read for a named layout: a file lays out every floor alike.
`load` refuses a fallback that names no layout, and a ring (including
self-fallback), naming the ring. `blueprint.MinSize(name)` is the smallest
viewport (no insets) for the chain: the least on each axis of the panes that
hold the floors of the file and its fallbacks (`paneOf` finds each by trying
the next pixel, since the floor box starts below a top margin that is a share
of the pane height). For a name no layout has it is the zero size.
`@fallback` has no size condition: the plan's spec table has
`@fallback <layout> below <w>x<h>`, which is not built.

## 2. What the format can't yet say that today's office needs

The structural problem, stated plainly. A file's drawn size is its smallest
size. Today's office at its smallest pane (55x45) lacks most of what it has at
the reference panes. A plain file can copy and stretch what is drawn, but it
cannot make a piece appear as the pane grows, so today's variants need either
conditional appearance in the format or chains of drawings, each joined to the
next by `@fallback`.

Floors 0 to 4 are the five variants with one seed each (`floorVariantOf` maps
them to distinct variants), so a fixed drawing can match each of them. Seeded
`pick` and `scatter` matter only for floors 5 to 9, which repeat the looks with
other seeds.

Sources: the 3A notes' "Gaps stage 4 must close" and "What `Build` does not
do that `Compute` does", the spec's "Placement features" table, and the code
below. Lines are as of this commit. "Plain file" means the format as built:
fixed, stretch and whole-tile marks, `optional`, `wall`, `region`, `finish`,
`@wall`, `@frame`, `@fallback`.

### Whole-office, `compute.go`

- **Five variants chosen by floor.** `floorVariantOf` (line 180) picks the
  variant from the floor's seed; `blueprint.Scene` ignores the floor for a
  named layout. Stage 4 needs a floor-to-layout table for "" (floor 0..4 to
  five distinct files, past 4 repeating by the same hash), in `blueprint.Scene`.
  A plain file can't say it.
- **The left column is a percent of the width.** `Pct(inner.W, midXPct)` at
  line 264, with 18/22/28/35 per variant (`midXPct`, 199). `@frame` shares the
  extra after each panel's drawn size, with single-digit weights, so
  `west:1 work:9` is not 10% of the width and 28% can only be approximated
  (2:5 is 28.6% of the extra). Needs percent splits between panels: the 3B
  plan named this and left it out. The right panel's width is
  `bandW(innerW, midXPct)` (19), the remainder.
- **The Dense degrade.** `hasDual := variant == floorDense && usableH >=
  MinDualMeetingH` (261): Dense becomes Standard (with a pantry and the
  28% column) when too short for two meeting rooms. A plain file can say this
  as `@fallback standard` on a `dense.layout` drawn exactly as tall as two rooms
  need, since a pane under the drawn size falls back (`bundled.go` `scene`).
  Check at the golden sizes that the fallback fires at the same heights;
  `Compute` degrades at `usableH`, the file at the floor box's height, which is
  the same quantity (`FloorBox` is the inner area below the top margin), but
  Dense's fixed rows also set its `MinSize` for other reasons, and
  `MinSize(name)` takes the least over the chain, so the combined minimum can
  come out smaller than the file's own. No `below <w>x<h>` needed if that
  holds.
- **Meeting room donates rows to the pantry.** `donated := usableH -
  pantryContentFitH(counter)`, kept only if `>= trioFitH()` and under the half
  split (279): the meeting room's height is `donated` instead of half. Needs
  `@span min/max` or a conditional height; a plain file has fixed rows and
  stretch weights (a 1:1 split is two equal stretch rows). The clamp
  `trioFitH() <= meetingH <= usableH/2` is a min on the stretch row.
- **Pod columns and rows from a stride.** `cols = max((rightW - aisleX/2) /
  strideX, 1)` (332) and `rows = ((cubicleH - extra) + aisleY) / strideY` (333).
  A tile of one pod stride on both axes gives whole copies by the tile rule
  (`takeCopies`: copies while `n <= left`), the same as floor division, with
  the pod's leading half-aisle and trailing aisle drawn as fixed marks so the
  boundary comes out the same; but `max(..., 1)` (a narrow band forces one pod,
  its second desk column past the edge, `computePodDesks` line 90) is not
  said: a tile always has its drawn copy, which is the same, and that copy's
  desks that fall outside the floor box are an error in a file (`Check`:
  `errFloorOutside`), where `computePodDesks` quietly drops them (`push`
  tests `y > deskYMax || x > deskXMax`). Needs partial tiles or per-desk
  drops.
- **Partial pod columns and a partial pod row.** `computePodDesks` adds up to
  `PodSide` partial columns at the right edge (`partialCols`, `pods.go:131`) and a
  partial row at the bottom (`partialRow`, `pods.go:152`), desk by desk while they
  fit. A tile is copied whole or not at all. Needs the spec's cut mark inside
  a tile, "a partial copy may end here". Without it the file seats fewer desks
  than `Compute` at most sizes.
- **Desk order.** `fullPods` (`pods.go:109`) numbers desks pod by pod (pod row, pod
  column, then the pod's rows, then columns), then partial columns, then the
  partial row. `sortedDesks` numbers by position, top to bottom then left to
  right. Agents hold a floor-local desk index and `maxDesks` takes the first N,
  so a file of today's office must reproduce the pod order. Also every desk
  index feeds the engine: `deskHasCabinet(i)` is even indices (`pods.go:282`),
  so a different order changes which desks have a cabinet. Needs an explicit
  order: a desk group key, or numbering by the order written within a
  furniture layer rather than by position (a per-legend-character rank would
  do). `open-floor` has no reason to match; it is numbered by position.
- **Row facing.** `podRowFacing(r)` (78): a pod's row 0 faces south, row 1
  north. A plain file says it per cell (`D` and `d`), a tile carries both.
- **The #566 ladder.** `Compute` drops, in order: plants settled in the aisle
  (`plantGroundInBounds(p, plan.cubicleAisle)`, 469), wall decor that stands
  on the floor (`StandsOnFloor`, 475; the whiteboard), then every plant (480),
  and panics if still sealed (486). `Build` drops by `optional` rank, every
  piece of the lowest rank at once, and returns an error. A plain file can
  say it: aisle plants `optional 1`, the whiteboard `optional 2`, every other
  plant `optional 3` (open-floor does ranks 1..3 for plants). Two
  differences remain: "aisle plants" are chosen by where they landed, a file
  fixes the rank at the character; and `Compute` drops every plant at rung
  three, an `optional 3` plant is dropped with the rank-3 ones only, so a
  rank-1 plant dropped earlier doesn't come back. Equal in effect.
- **The panics.** Line 404 (door slot) and line 486 (sealed): `Build` returns
  an error instead and the file falls back. No change for the files, but
  `Compute` may hold a layout `Build` would call "too small": stage 4 must
  find any size where they disagree.
- **Lounge removed when it would block the door.** `loungeEastGround(couch)`
  against the threshold (412): the whole lounge (couch, lamp, side table, fish
  tank) is left out if its padded ground runs east of the door threshold
  (#566). A file puts the lounge in a panel of fixed width west of the door
  (open-floor keeps the elevator's right 14 columns clear); to say it for a
  band whose width varies, it needs `if <region>.w >= n` or a ground check.
  And `Build` refuses a piece over the threshold (`Check` rule 7) and falls
  back rather than leaving the lounge out.

### Pods, `pods.go`

- **Aisle decor.** `computePodDecor` (209) puts one piece in every aisle slot
  between pods (a slot between pod columns, a slot between pod rows), kind by
  a seeded shuffle per floor (`decorForSlot`, 178: a fresh permutation each
  pass, rotated off the previous pass's last kind), slid across the aisle to
  the nearest spot clear of desk art (`nearestClear`, 257), dropped if it is
  wider than the aisle or past the band's edge. Plain file: a tile can carry
  one fixed piece per aisle, so every aisle gets the same piece. Needs
  `pick <set> per floor` (seeded, no repeat between neighbours),
  `slide <axis> <reach> clear_of <set>` and drop-if-no-room. Every pod decor
  that has a dwell becomes a stop (`computeWaypoints`, `compute.go:727`), so the
  waypoint order depends on the seed too. A file has no seed: files are the
  same on every floor.
- **Inter-pod bands.** `interPodYBands` / `snapInterPodGroundY` (41, 59):
  where a free-standing piece may stand. A fixed row in a tile does it.

### Rooms, `rooms.go`

- **The meeting trio.** `placeTrio` (116): sofas at 20% and 80% of the room's
  height (clamped by `northFloor` and `southFloor`, different for the dense
  room), table at their mean, x at the room's center. A plain file can place
  them at fixed rows in a stretch column and row grid, approximately: an anchor
  in a stretch line is at its start, so a stretch row of weight 1, an anchor
  row, and a stretch row of weight 4 is near 20%, not equal to
  `Pct(b.H, 20)` (flooring and the left-over pixel go to the first stretch
  rows) and weights are single digits. Needs `at x%,y% of <region>` with
  clamps. Each sofa's three seats are a group (`Group` = the room's index,
  `computeWaypoints`, `compute.go:751`): a `gather` region does it, one group per region
  in region order. Today's group id is the room's true index, where a
  trio-less room keeps its slot; a file's group index counts only its
  gathering regions, so the numbers differ if a trio-less room comes
  before a room with a trio.
- **Trio fit gate.** `roomFitsFurniture` (151): width >= 30 and height >=
  `trioFitH()`, else the room is bare floor. Needs `if <region>.w/.h <op> n`;
  a plain file draws the trio in every room, and `Build` fails a sealed
  office rather than leaving it out.
- **Door policy.** Meeting rooms: east wall, door at 50 (`meetingDoorPct`);
  pantry: north wall, door at 60 (`pantryDoorPct`), no east wall (the counter
  is the boundary); meeting to meeting solid, no door (#557) (`walls.go`
  `deriveRoomWalls`, 293-325). A plain file can say all of it:
  `@wall meeting east door 50`, `@wall pantry north door 60`, a wall with no
  `door` for the solid one, nothing for the pantry's east. Two edges that
  resolve to one run share one door (`Check` rule 5), so writing both the
  meeting's south and the pantry's north is fine if the doors agree. The
  thickness (6 across, 4 along) and the 14 px doorway are `Build`'s.
- **Coat rack.** `CoatRackPos` (74): beside the corridor door, east wall,
  room-center row, only if the room is over 20 wide and the rack's coats clear
  the east chair. Needs `beside` and `if`.
- **Doormat.** `DoormatRect` (134): a bordered rug one column east of the
  room's east wall, dropped under a side table or a plant. A finish can draw
  it at a fixed place; the drop rule needs `gives_way_to <set>`.
- **Meeting rug.** `MeetingTrio.Rug` (31): a rug sized from the trio, sorted at
  its top row among the fixtures. A finish is a backdrop under everything
  (3A notes: "Rugs are backdrops"), so where a sorted fixture or figure
  overlaps, the draw order differs. 3A named it: a sort key on `Finish` (or
  `Placed`) or a catalog key. Not yet done.
- **Notice board and meeting screen.** `OnWall` stands a piece on the wall's
  foot only and ignores the row (3A notes), so the notice boards on the band
  (higher than the foot) can't be placed. The screen is room 0's west corner
  (`placeWallDecor`, 144: `screenX = room.Bounds.X + 1`), a `wall` piece in
  column 1 of the meeting panel: a plain file can say that one. The board
  nearest the room's middle needs a row for `wall` pieces.
- **Pantry counter.** `pantryCounterEntry` (165): large counter at or above
  `PantryCounterLargeW`, else compact; `compute.go:271` chooses by
  `leftW >= PantryCounterLargeW + 2*2`. Position: x at 60% of the room (center
  for the large one) clamped, y at 65% or 60% of the room's height
  (`pantryCounterCenter` 225, `pantryCounterYPct` 203). A file names one
  counter and a place: needs `alt a | b` and `at %`. open-floor pins
  `pantry_counter_small` to the west edge of a fixed pantry.
- **Kitchen island, snack shelf, cooler, bin.** `placeKitchenIsland` (363),
  `placeSnackShelf` (401), `WaterCoolerRect` (287), `TrashBinRect` (307),
  `offTheCounter` (252), `clearOf` (322). Each has a gate on room size and
  slides off the counter or drops; the island's four stands are the first
  waypoints after the counter in order. `gives_way_to`, `slide`, `if`.
  `snackShelfCenter` (335) clamps below the counter's padded north, a rule that
  chains two boxes (the spec says to bring such a rule to the owner as a
  feature or an accepted difference).
- **Pantry content fit.** `pantryContentFitH` (277): the counter's height and
  the pieces it needs; used by the donate rule above.

### Lounge, `decor_place.go`

- **Couch.** `couchPos` (35): x at 35% of the band, clamped east of the
  divider plus the side table's reach (`westClearX + westReach`), y three rows
  below the top margin. `at %` with a clamp, or a fixed column in a panel of
  fixed width.
- **Lamp, side table, fish tank.** `loungeFlanksOf` (77), `placeLounge` (109):
  one pixel clear of the couch's drawn box on each side, the tank four above
  the couch and only if its east edge plus 2 stays west of the door. `beside
  <piece> <side> gap <n>` and `if`. A plain file writes columns for each (open-
  floor does: `C`, `L`, `T` in fixed columns).
- **Rug above the first desk row.** `Lounge.Rug` clamped by the first desk row.
  A finish whose rows are the lounge's region rows says it at one size;
  `couchToDeskExtra` (`compute.go:101`) adds one row of gap per 20 rows past a
  threshold, which a stretch row of weight 1 against 19 can't say (weights
  stop at 9). Needs larger weights or percent splits.
- **Plants.** `plantCandidates` (267): spots at the band's west inset, the
  corridor's centre line, a meeting room's west wall, west of the door, west of
  the side table; the wide-band gate `roomyBandMinW`. `settlePlant` (381) slides
  each seeded spot to a clear place (`scatter <px>`); `plantClearedStops`
  (`compute.go:529`) ignores the counters. A plain file fixes each plant at a
  character (`optional 1..3`); `Build` ignores `plant_repel` (3A notes). The
  seeded scatter makes plants differ by floor; a file can't.
- **Whiteboard.** `whiteboardPos` (185): the westmost clear spot in the aisle
  east of the divider, snapped to an inter-pod band, away from twin boards. A
  piece in a tile repeats with the tile, so a plain file gets one in every
  aisle, not one on the floor. Needs `slide ... clear_of`, or a way to place a
  piece once in a tile (a piece in a stretch line is once, in its first
  copy, but then it's at the stretch line's start).
- **Bookshelf.** `bookshelfX` (228): 18% of the width, spread past the sofa's
  drain edge, kept west of the divider. `wall` piece in a fixed column of the
  west panel (open-floor does); today's percent needs `at x%`.

### Corridor, `compute.go`

- **Vending machine and printer.** `vendingSpot` (671): from the band's west
  edge plus 3, slid east up to a pod stride until it clears every workstation
  and its sitter (`clearsTheWorkstations`, 650), dropped in an aisle under
  `vendingMinAisleH/W`. `printerSpot` (689): from the band's east edge less 10,
  slid west a stride, off the vending machine's columns. A plain file can put
  each at one fixed spot that clears the desks at the tile's fixed offset (the
  lane under the pods, as open-floor's is clear of them); it can't slide, so
  where the tile's desk spacing leaves the fixed spot under a sitter at some
  size, the file seats fewer pieces or `Check` refuses. Needs `slide`.
- **Corridor and runner.** `corridor := Bounds{inner.X, cubicleAisle.Y, inner.W,
  cubicleAisle.H}` is the lane, and the runner is laid over it. A file's lane is
  any region; the runner is a finish over any box (3A notes: "The runner is a
  finish like any other"). Plain files say it.
- **Aisle height.** `aisleH(usableH)` (89) and `bandH` (27): the band and
  aisle split of the height, with a clamp "see bandH for what it buys". A
  stretch row pair, with the `donate` rule's caveat.

### Wander, lamps, classic fields

- **Wander zones.** `wanderZones` (`contract.go:17`): strip 30, pantry 25,
  corridor 20, cubicle band 15, meeting room 10; a missing room's share goes to
  the strip. A plain file says every share with `wander <share>` on regions;
  each variant's file just leaves out the missing room (so the strip's zone is
  the window-strip region, `windowStripH` rows at the band's top: a region of
  that height). The strip is a region over the window strip, drawn as one row
  group in the band's panel. The one subtlety: the strip's x range is the cubicle
  band's, so it is a region in the work panel, not the whole width.
- **Lamps.** Only the lounge's floor lamp today; `Build` lights every `light`
  piece (`lampsOf`). Plain files say it.
- **Classic `Scene` fields.** `CubicleBand`, `CubicleAisle`, `Corridor`,
  `Pantry`, `Lounge`, `MeetingRooms`, `PodDecor`, `Plants`, `WallDecor`,
  `RoomWalls`, `Doorways` are empty on a built scene; no production reader
  outside `layout` reads them (`TestNothingOutsideLayoutReadsTodaysOffice`).
  `CoffeeMachine()` is false on a built scene: a file with a pantry counter has
  no coffee machine today. Check what reads it before stage 4 claims parity.

### From the 3A notes, still open

- **The lounge couch sorts one row higher** and **rugs are backdrops** (3A
  "Gaps stage 4 must close"): the spec allows no accepted difference at the
  three reference sizes, so stage 4 needs a way for a piece to say today's
  sort row (a sort key on `Placed`/`Finish`) or a catalog key on
  `lounge_couch`.
- **One order is two orders** (waypoint order and fixture tie order): needs a
  draw-order key on `Placed`, or a comparison that projects fixtures to
  (entry, box, sort row, tie, flipped) and proves no overlapping pair sorts
  on one row. Today's waypoint order on floor 0 at 226x150 is couch seats,
  counter, pod stops, vending, printer, sofa seats, chairs, island stands,
  shelf; a file's is by layer then position, so the order of layers in the
  file decides it, and a legend or layer order that matches today's waypoints
  can't also match today's fixture tie order.
- **The #566 ladder, notice boards, the pantry counter's two entries,
  `plant_repel`, the group key by piece name** (3A "Awkward").

## 3. What writing `open-floor` taught

Sources: `assets/layouts/open-floor.layout`, the Task 4 report
(`.superpowers/sdd/2026-11-27-layout-files-3b-file/task-4-report.md`) and the
reviewer's notes in the ledger (`progress.md`, the "Task 4" lines). The
author's own words, kept in the report, are few; what follows separates what
they or the reviewer wrote down from what reading the file shows. Nothing here
was gathered by asking the author.

Recorded by the author or the reviewer:

1. **Frame weights are not percents.** The first drawing used `west:1 work:3`;
   the report says it "widened the lounge too much", and the file now has
   `west:1 work:9`. The extra is shared after each panel's drawn size, so
   neither is a fixed fraction of the width. This is the percent split of
   section 2, and it is the one place the author changed the drawing to suit
   the format.
2. **The pantry wall's door is not drawn.** The report: "The pantry wall is two
   jambs around a door about 14 rows wide ... the door width is the wall
   resolver's, not the drawing's." By design (the spec says stretch marks
   can't promise a 14 px door); recorded because the author saw something
   different from what they drew.
3. **Printer and vending machine both stand at the lane's west end, the lane's
   east half is bare, and wide panes leave the lounge small at the top-left**
   (report and reviewer, cosmetic). Spreading them takes `at x%` (or a
   stretch column between them), which the format lacks.
4. **The pantry is mostly empty below its stops on tall panes** (reviewer,
   cosmetic): a piece anchored in a stretch line stays at the line's start, so
   nothing follows the room's bottom edge as it grows.
5. **The bookshelf abuts the first desk column** (reviewer, cosmetic). The
   report adds that the first drawing had the bookshelf and a plant overlapping
   desk art, and both were moved: the author kept the pieces apart by counting
   columns, since nothing in the format says "clear of".
6. **There was no way to see the result.** The report says the author used a
   scratch viewer test (`TestScratchView`) that printed the resolved floor, and
   deleted it; its picture of `Full(168, 116)` is in the report. Nothing in the
   repo prints a layout's resolved boxes, desks, dropped pieces or a picture
   of the floor at a size.

Read from the file, not recorded by the author (an inference; check before
relying on it):

7. **A rectangle is written cell by cell.** `open-floor` is 348 lines, mostly
   rows of one character: the lounge, the pantry and the lane in the regions
   layer, the runner in the second regions layer, then the furniture layer, each
   as large as the panel (30 columns by 48 rows for `west`). A rectangle
   given by its corners would cut it to a small part.
8. **Furniture sits at fixed cells of fixed rows.** The couch, lamp and side
   table (`C`, `L`, `T`) and the counter are placed at cells, true as the
   author drew them because the lounge panel doesn't stretch there. `at x%` and
   `beside` would keep them related at any size, and are the table's
   features; the lounge only works because the west panel is fixed width.
9. **Optional pieces are rank by rank.** Three plants take ranks 1, 2 and 3
   (`P`, `Q`, `R`) so they drop one rank at a time; there is no way to say
   "drop whichever one seals the office".
10. **The pantry counter is the small entry in a fixed room.** The catalog has
    two counters and today's rule picks by the room's width (`alt`); the file
    names the small one, which is the only one that fits at `west`'s 30
    columns.
11. **Desk pairs are one tile in both directions.** The aisle between pairs
    can't grow without growing the tile or adding stretch marks outside it;
    open-floor leaves its aisle fixed at the drawn width.

Items 1, 3, 4, 8 and 10 are the table's `at x%`, `beside`, `alt` and percent
splits, met in the first layout written by hand.

## 4. Timings

Measured on this machine at this commit, medians of 50 to 200 runs, by the
speed test (`TestResolveIsAsFastAsCompute`, `internal/scene/blueprint/
resolve_test.go:1026`, which logs Resolve plus Build of the plain test layout
beside `Compute`), and for `open-floor` by a throwaway test with the same
`median` helper (not committed):

`go test -short -run TestResolveIsAsFastAsCompute -v ./internal/scene/blueprint`
printed: "at 226x148, the median Resolve and Build of plain takes 877.996µs,
today's Compute 802.249µs" (the test passes while Resolve+Build is no more than
twice Compute).

`open-floor`, same machine:

| pane | Resolve | Resolve + Build | Compute |
|---|---|---|---|
| 100x78 | 19.5 µs | 169.9 µs | 143.2 µs |
| 168x116 | 20.6 µs | 407.4 µs | 300.3 µs |
| 226x148 | 21.3 µs | 605.6 µs | 549.6 µs |

Resolve is a twentieth of Build and nearly flat with the pane size (it works on
the drawn grid, not on pixels); the cost is `Build` (the mask, the reach flood,
the fixtures), which `Compute` pays too, so a file floor costs 1.1x to 1.4x
`Compute`. Both are under the spec's budget (`floor.Capacities` lays out ten
floors on every resize: about 5 ms at 226x148 today, so, if Build dominates as it does at one floor, roughly 5 to 7 ms with files; that sum was not measured).
Ten floors of `open-floor` at 1000x798 take 128 ms against today's 148 ms.
`floor.Capacities` builds a file layout ten times for ten identical floors, as
a file draws every floor alike; building one and reusing it would save nine
builds.
A file with a large tile count at 1000x800 was not timed (the limits above
refuse over 16384 desks and pieces); time one before stage 4's files, which
tile the pod grid on both axes, are called on a large pane.

## 5. What the lived-in test found

`internal/scene/layout_live_test.go`, `TestAnOpenFloorOfficeIsLivedIn`: an
`Engine` with `Input.Layout = "open-floor"` at `Full(100, 78)`, `Full(168,
116)`, `Full(226, 148)`, `Full(132, 96)` and `Full(300, 200)`, thirty simulated
minutes each from `nightfall`, a frame painted every simulated second (1800
`Render` calls a pane), under `recover`. Agents: as many as the floor seats up
to 12 (4, 12, 12, 6 and 12 at those panes), one arriving every 10 s with the
entry walk, then a minute at work and four idle in turn (phased by agent), the
last two leaving at 20 and 24 minutes. Whole run: about 5.6 s.

It asserts, per pane: no panic (named by pane and time); every agent that
arrived is drawn at least once at its own desk's seat; at least one agent
rests at a stop; no figure's box is outside the canvas (`FigureBounds`
inside `0,0,BufW,BufH`); every frame's `*Scene` is the one the engine
returned for `open-floor` at that pane (so no walk was reset by a rebuilt
floor). Across all: at least one bubble.

It held on the first run at every pane. What it saw, counted in frames (a
bubble held for several seconds counts once a frame):

- Every agent was seated at its own seat; no figure left the canvas; the scene
  never changed. No assertion needed weakening and no seed needed changing.
- Rests, by stop: the three lounge couch seats and the snack shelf at every
  pane; the pantry counter (168x116) and the printer (226x148, 132x96) too. The
  vending machine was never rested at (not at any of five panes in 30 minutes).
  Which stop is reached is by the wander's seeded choice and the agents'
  ids, so a different set of ids would reach it; that is not a fault.
- Chats: 120, 427, 479, 192 and 425 bubble-frames at the five panes. Nearly all
  are at the lounge couch (the group venue: three seats, one gather region, one
  venue), 60/20/40 at the three seats at 100x78, 131/101/122 at 168x116,
  125/136/209 at 226x148, 72/35/85 at 132x96 and 124/109/172 at 300x200. The
  snack shelf (a solo stop) also spoke at 168x116 (73), 226x148 (9) and 300x200
  (20): a solo stop chats with whoever else rests there. The first bubble comes
  at 1m17s to 1m27s in.
- Limits of the test: "rested at a stop" is read from the frame, not from the
  engine's poses: a figure that is not walking, not at its seat and either not
  standing or standing within 5 px of a waypoint. A figure ambling to a spot
  within 5 px of a stop would count; none was needed to pass (the couch alone
  satisfies it). "Seated at its own seat" compares the figure's frame with
  where `figure.atHome` would put it from the desk's anchor (`fitted`, up to
  two rows of breath); it does not check that the figure is at that desk and
  doing nothing else, only that it was drawn there at some frame. The
  chat's place is the stop nearest the speaker's feet. The test does not
  check that nobody is drawn on top of a wall or a piece. A leaving agent is
  asserted only to have arrived and sat.
- Bubbles over the stage's other desk counts: 12 agents is under the 20 and 28
  desks `open-floor` seats at the two larger reference panes, so the full
  floors are not driven by it.
