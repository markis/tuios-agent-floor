# Layout files, stage 4A (parity): notes for the next stage 4 plan

Stage 4A proved that `layout.Build` can produce today's office exactly. For every floor and pane size, `layout.Lift` turns one of `layout.Compute`'s scenes into a plain `Floor`, and `Build` turns that back into the same office: the same scene, and the same painted frames (Tasks 1 to 3). Task 4 makes that `Floor` a file: `blueprint.Write` gives `.layout` text, and reading the text back gives the same `Floor`. Today's office at any one pane size is therefore a layout file. `go run ./cmd/layoutgen` writes one.

This file is for the engineer planning the next stage 4 plan, which has to make such a file grow with the pane as today's office does. Its main part is section 3, a measurement of how today's office changes with the pane. It is written from the code on branch `layout-files-4` at the commit that adds it.

## 1. What Task 4 added, and why

### To the format (`internal/scene/blueprint`, documented in `docs/LAYOUTS.md`)

Every field Task 3 added to `Floor` now has a legend word. The parser refuses each word where `Floor.Check` would always refuse it (`pieceFault`, `deskFault`):

| Word | Field | Refused by the parser |
|---|---|---|
| `sort-south` on a piece | `Placed.SortSouth` | on a piece nobody sits on (`layout.SitsOn`, exported for this in a new file, `internal/scene/layout/sits.go`); on a desk |
| `band` on a piece | `Placed.OnBand` | with `wall`; on a stop or a body; on a desk; drawn or placed anywhere but row 0, as for `wall` |
| `sorted` and `sorted <lead>` on a finish, lead 0..99 | `Finish.Sorted`, `Finish.Lead` | (the syntax can't give a lead without `sorted`, or a negative one) |

Three directives:

- **`@desks drawn|written`** numbers desks by position (`drawn`, the default, as before) or in the order the furniture is written (`written`): block by block, then top to bottom, then left to right within a block, the order pieces already had. Today's desks are numbered pod by pod (`computePodDesks`), which no position order gives, and both the desk index and `maxDesks` depend on that order. (`File.DesksAsWritten`.)
- **`@apron`**: the grids start at the carpet apron, `layout.WallBandToTopMargin` (4) rows above the floor's first row. The resolver lays the panels over `FloorBox` extended north by those rows. `MinSize` stays in floor terms: the drawn height less 4. A panel that holds the apron (every panel side by side; the first the frame names, stacked) needs more than 4 rows, the first 4 marked `=`. Nothing else changes: a cell is where a pivot stands, and a blocked cell is blocked. Why: today's fish tank has its pivot 1 row above the floor (2386 of 3040 sweep floors 0 to 4, 17 of the 20 test floors), the coat rack's top-left is 2 rows above it (107 floors), and every lounge seat ground reaches 1 row onto the apron (2896 floors). Clipping those boxes to the floor changed the desk approaches on all 2896 floors. `Check` still keeps regions and finishes on the floor, and no lifted region or finish reaches the apron. (`File.Apron`.)
- **`@place <char> <col> <row>`**, inside a panel after `@cols`: a piece or desk placed as if its character stood in that cell of a furniture layer, stretching and copying exactly as that cell would. Each line is one block of furniture; a furniture layer is one too. Blocks are ordered as written, panel by panel in the order the panels are written, and that order is the piece order (waypoints, fixture ties), and with `@desks written` the desk order. A panel now needs a furniture layer or at least one `@place`. Why: a lifted floor's pieces are in today's roster order, not row major. With grids only, `Write` would have needed up to 22 furniture layers (307x210) and, by estimate, about 418 KiB at 226x148, over the 256 KiB cap. (`Panel.Places`, `Place{Char, Col, Row, After, Line}`; `After` is how many of the panel's layers precede it.)

The 256 KiB file cap is unchanged. Each new error has a row in the guide's "What makes a file invalid", and the guide has a new complete example, `nook`, that uses `@apron`, `@desks written` and `@place` (`guide_test.go` parses and builds it). One existing message changed wording: `a desk is neither wall nor optional` is now `a desk is not wall, band, optional or sort-south`. Its two test rows were updated to the new text, not loosened.

### Write, the comparison, the command

- `blueprint.Write(name, f, comments...) (string, error)` (write.go) builds the file in five steps, after the caller's comment lines, each written after `# ` (`layoutgen`'s heading is one, so the size cap and the self-check cover it):
  - **Legend:** floor `.`, then blocked, desks, pieces, regions, finishes. There is one character for each distinct desk or piece meaning, and one for each region and each finish, since one character is one rectangle.
  - **Characters:** taken from a fixed list: ASCII letters and digits, then Greek, Cyrillic and Latin-1 letters. The regions, finishes and blocked floor take theirs first, because they fill the grids and cheap one-byte characters keep the files small.
  - **Regions layers:** regions, then finishes, then blocked boxes, each in the floor's order, greedily packed into the first layer where all their cells are free. Blocked cells may overlap each other.
  - **Placements:** one `@place` for each desk in `f.Desks` order, then one for each piece in `f.Pieces` order. A wall or band piece goes in row 0.
  - **Self-check:** before returning, `Write` parses its own text, resolves it at `f.Viewport` under `f.MaxDesks`, and compares the result with `f`. Any difference is an error.
- It refuses, with an error and no text:
  - a nil floor, or a name no layout can have;
  - a comment holding a control character;
  - a floor `Check` refuses;
  - a region name that is not one word without `#` or a control character;
  - more meanings than characters (200 are available);
  - a piece, desk or box outside the floor and its apron;
  - a file over 256 KiB;
  - any read-back difference.
- `floorDifference(a, b *layout.Floor) string` (floordiff.go) names the first field that differs, for example `piece 3 At: {10 20} against {11 20}`. It compares what `Build` reads. A wall or band piece's `At.Y` is ignored. `Blocked` is compared as the set of cells it covers, so three overlapping seat grounds equal the one 22x9 box `Resolve` gives back. `MaxDesks` is compared by value. A test counts the fields of `Floor`, `Placed`, `HomeDesk`, `Region`, `WallEdge` and `Finish`, so a new field fails it until the comparison covers it.
- `cmd/layoutgen`: `go run ./cmd/layoutgen --floor N --cols C --rows R [--name NAME] out.layout`. It writes today's office of floor N on a pane of C by 2(R-1) pixels, prints one line (`pane 168x116, 16 desks, 455 lines: out.layout`), and fails for a floor outside 0..9, a pane today's office doesn't lay out on, a name no layout has, or a path it can't write. The default name is `floor-N-CxR`; name the file after it to load it as a layout.

### Proved

`TestAWrittenFloorReadsBackTheSame` writes floors 0 to 4 at 100x78, 168x116, 226x148 and 192x158 under `-short`, and over all 608 sweep panes too without it: 3060 floors in about 20 s. On every one, the written file reads back with no `floorDifference` and builds into an office with no `layout.Differences` from `Compute`'s. A throwaway sweep of floors 0 to 9 (6150 floors, the extras and a framed pane included) wrote every one.

After the final review, the lift itself was held wider: without `-short`, `TestALiftedFloorBuildsBackIntoTodaysOffice` also sweeps widths 327 to 400 by heights to 300, heights 221 to 300 by the sweep's widths, five inset panes at three sizes and desk caps of 1, 5 and 12 on the golden panes, 12290 floors in about 70 s, and every one builds back with no `Differences`. A lifted floor's desks already carry `Compute`'s cap, so its `MaxDesks` stays nil. `Differences` now judges which fixtures could paint over one another by `layout.PaintBox`: the art box, grown for a desk by its bezel, lamp, papers and cup steam, and for a steaming entry by its steam, which a test in package paint holds the painter to.

## 2. What a generated file looks like

Every column and row is fixed but the last of each, which stretches, so a file fits its own pane and larger ones only by widening its last column and deepening its last row. This is today's office at one size. The head of `layoutgen --floor 0 --cols 168 --rows 59` (long lines cut):

```
# Today's office, floor 0, at 168 by 59 terminal cells: written by cmd/layoutgen.
# floor-0-168x59: a floor written by blueprint.Write at one pane size.
# Pane 168x116, insets 0 0 0 0 (top, right, bottom, left): the floor is 168x82 from (0,34),
# and the 4 rows of apron above it are drawn too.
# 16 desks, 28 pieces, 5 regions, 5 finishes, 3 blocked boxes and 3 walls.
# Every column and row is fixed but the last of each, which stretches: the file fits this pane,
# and a larger one only widens its last column and deepens its last row.

@layout floor-0-168x59
@lane lane
@apron
@desks written
@wall meeting-0 east door 50
@wall meeting-0 south
@wall pantry north door 60

@legend
  .  floor
  a  blocked
  l  desk south
  m  desk north
  n  lounge_couch north sort-south
  o  pantry_counter
  ...
  K  bookshelf optional 2 wall
  L  whiteboard_wall optional 2
  M  meeting_screen optional 2 wall
  N  notice_board band
  b  region window wander 30
  c  region pantry wander 25
  d  region lane wander 20
  e  region desks wander 15
  f  region meeting-0 gather wander 10
  g  finish runner
  h  finish doormat
  i  finish area_rug
  j  finish area_rug sorted
  k  finish area_rug sorted 2

@panel floor
@cols  ===...===1                      (168 marks)
@layer regions
=  ....................               (4 apron rows)
=  ffff...ffff.bbbbbbbb...            (meeting-0, the divider column, the window strip)
...
@place l 58 15                        (each desk, in f.Desks order)
...
@place N 17 0                         (each piece, in f.Pieces order)
```

Sizes, from `layoutgen` (bytes / lines / regions layers):

| Floor | 100x40 cells | 168x59 | 226x75 | 192x80 |
|---|---|---|---|---|
| 0 Standard | 26192 / 301 / 4 | 61697 / 455 / 4 | 102311 / 565 / 4 | 93013 / 589 / 4 |
| 1 Senior | 26408 / 312 / 4 | 61631 / 451 / 4 | 102256 / 561 / 4 | 92938 / 584 / 4 |
| 2 Open plan | 32227 / 359 / 5 | 75995 / 519 / 5 | 126727 / 656 / 5 | 115051 / 682 / 5 |
| 3 Lounge | 32238 / 359 / 5 | 75986 / 519 / 5 | 126705 / 654 / 5 | 115025 / 680 / 5 |
| 4 Dense | 26192 / 301 / 4 | 76428 / 539 / 5 | 127228 / 678 / 5 | 115579 / 706 / 5 |

The regions layers are almost all the bytes, since each is a full grid. Four or five layers are needed because of how the boxes stack: blocked seat grounds lie under the lounge rug, the rug over the window strip and the desks band, and `window-2` duplicates the window strip. Writing every sweep floor of floors 0 to 9, the largest file was 238.2 KiB at 314x210 (floor 4, 5 layers), and the most lines 935. Past the sweep the cap bites. At 330x230 floors 2 and 4 are refused, at 273 and 274 KiB; at 400x260 floor 0 is too (298 KiB); at 500x300 floors 0, 2 and 4 all are (427 to 533 KiB; floors 1 and 3 were not tried). Files that stretch will be far smaller, because their grids are their drawn size, not the pane's.

Timings (medians of 50 on this machine, floor 0; `Write` includes its parse-back self-check):

| Pane | File | Write | of which Parse | of which Resolve | Resolve + Build | Compute |
|---|---|---|---|---|---|---|
| 100x78 | 26 KB | 0.74 ms | 0.52 ms | 0.04 ms | 0.19 ms | 0.13 ms |
| 168x116 | 62 KB | 1.87 ms | 0.88 ms | 0.07 ms | 0.38 ms | 0.31 ms |
| 226x148 | 102 KB | 2.60 ms | 1.46 ms | 0.11 ms | 0.63 ms | 0.55 ms |
| 314x210 | 196 KB | 4.71 ms | 3.28 ms | 0.18 ms | 1.17 ms | 1.02 ms |

Over all 6150 floors, `Write` took a median of 1.7 ms and at most 6.1 ms. Parsing dominates, roughly linear in the file size (`checkRegions`'s per-cell hole test across layers is most of it). None of this is on the office's hot path, which never parses.

## 3. How today's office changes with the pane

### Method

These are throwaway tests, not committed. They lift floors 0 to 4 at every sweep viewport: widths from 55 by 7 to 314, heights from 45 by 11 to 210, as `golden_test.go`'s grid does, 608 bare panes for each floor, all of which lay out. They record every piece (by entry, and by wall or band), region, wall, finish and blocked box, the desks, and the zones (`Scene.CubicleBand` and the lifted regions). To pin thresholds to the pixel, they also scan every width from 50 to 320 at heights 148 and 220, and every height from 40 to 220 at widths 226 and 320. All sizes are pane pixels of a bare pane: terminal columns, and 2 x (rows - 1). "Exact" below means the rule held at every pane the thing stands on.

### 3.1 The five floors

| Floor | Variant | Left column | West of the divider | Walls (doors in percent) | Regions |
|---|---|---|---|---|---|
| 0 | Standard | 28% | meeting room above, pantry below | meeting-0 east 50, meeting-0 south, pantry north 60 | window, pantry, lane, desks, meeting-0 |
| 1 | Senior | 35% | as Standard | as Standard | as Standard |
| 2 | Open plan | 18% | pantry only, full height | none | window, pantry, lane, desks, window-2 |
| 3 | Lounge | 22% | pantry only | none | as Open plan |
| 4 | Dense | 22% when h >= 113, else 28% | two meeting rooms when h >= 113 (usable >= 80), else Standard | h >= 113: meeting-0 east 50, meeting-0 south, meeting-1 east 50, meeting-1 north; below: as Standard | h >= 113: window, lane, desks, meeting-0, meeting-1, window-2; below: as Standard |

The walls never change with size, except at Dense's switch. Floor 4's switch is one height: at h = 113 the pantry and everything in it (counter, cooler, bin, island, snack shelf, both mats) disappear, a second room with its trio, coat rack and doormat appears, `window-2` appears, and the column narrows to 22%, so desk columns move. A plain file can say this with `@fallback` (section 4).

### 3.2 Zones: exact on all 608 panes of every floor

With `p` the floor's left-column percent and `usable = h - topMargin`:

| Box | x | y | w | h |
|---|---|---|---|---|
| floor (FloorBox) | 0 | topMargin = max(floor(0.3h), 20) | w | usable |
| left column (pantry, rooms) | 0 | topMargin | L = floor(w*p/100) | usable |
| divider | L | | 1 | |
| desks band | L + 1 | topMargin | w - L - 1 | usable - aisle |
| lane (runner over it) | 0 | foot - aisle | w | aisle = max(floor(usable/10), 8) |
| window strip | L + 1 | topMargin + 1 | w - L - 1 | 10 (fixed) |
| meeting-0 | 0 | topMargin | L | floor(usable/2), or donated (below) |
| pantry (with a room) | 0 | meeting-0's foot | L | to the floor's foot |
| meeting-1 (Dense) | 0 | topMargin + floor(usable/2) | L | to the floor's foot |

**Donation.** The meeting room gives rows to the pantry: H = usable - 40 with the large counter (at w = 226: h 88 to 111, usable 62 to 78) and usable - 42 with the compact one (at w = 100: h 91 to 117). That is where 22 <= usable - fit < floor(usable/2): 22 is the trio's fit height, and fit is `pantryContentFitH`. It is about 17% of panes: 103 to 107 of 608 per floor with a room.

**Counter.** The large pantry counter replaces the compact one where L >= 36. The width where that happens is in 3.4.

### 3.3 The desk lattice: exact on all 608 panes of every floor

- **Columns** sit at band.X + 10 + 52*floor(k/2) + 22*(k mod 2) for k = 0, 1, 2, ...: two desk columns a pod, pods 52 apart. Column k is there exactly when its offset + 14 <= the band's width. At least one column is always there.
- **Rows** sit at band.Y + 9 + e + 36*floor(r/2) + 12*(r mod 2). e = max(h - 60, 0) div 20 grows one row per 20 pane rows: the couch's gap to the first desk row. Row r is there exactly when its offset + 8 <= the band's height. Even rows face south, odd rows north.
- **Count.** The desk count is columns x rows on every pane: the lattice is complete, and partial pods are just its last odd column or row. An odd number of columns (a half pod) appears on 240, 288, 272, 256 and 249 of the 608 panes of floors 0 to 4; an odd number of rows on 228 of the 608 on every floor.
- **Order.** Desks are numbered pod by pod (pod row, pod column, the pod's rows, its columns), then the partial columns, then the partial row.

Thresholds, exact. Columns depend on the width alone, for each floor; rows on the height alone, and are the same on every floor:

| Desk columns | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|
| Floor 0 (28%) | 64 | 106 | 137 | 178 | 209 | 251 | 281 | | |
| Floor 1 (35%) | 71 | 117 | 151 | 197 | 231 | 277 | 311 | | |
| Floor 2 (18%) | 57 | 93 | 120 | 157 | 183 | 220 | 247 | 283 | 310 |
| Floor 3 (22%) | 59 | 98 | 126 | 165 | 193 | 231 | 259 | 298 | |
| Floor 4 | as floor 3 where h >= 113, as floor 0 below | | | | | | | | |

| Desk rows | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| Pane height | 57 | 88 | 106 | 146 | 166 | 208 |

Examples, desks (floor 0): 55x45: 1, 104x78: 4, 167x111: 16, 223x144: 24, 279x177: 42, 314x210: 56.

### 3.4 What appears, at which size

**Fixed pieces, by width.** The width at which each appears, from the pixel scan at h = 148. It is the same at h = 220 except where noted. A range is where a piece is there and then gives way. "from 55" means present at the least width.

| Piece | Floor 0 | Floor 1 | Floor 2 | Floor 3 | Floor 4 (two rooms) |
|---|---|---|---|---|---|
| lounge: couch, lamp, side table, lounge rug | 69 | 76 | 57 | 59 | 63 |
| fish tank | 113 | 125 | 99 | 104 | 104 |
| meeting trio: 2 sofas, table, 2 chairs, rug | 108 | 86 | - | - | 137, both rooms |
| coat rack | 75-107, from 140 | 60-85, from 112 | - | - | 96-136, from 178 (2) |
| compact counter, then the large | 75, large from 129 | 60, large from 103 | 117, large from 200 | 96, large from 164 | (no pantry) |
| kitchen island and its bar mat | 150 | 120 | 234 | 191 | - |
| pantry entry mat (flat rug) | 111 (83 at h=220) | 89 (66) | - | - | - |
| water cooler | from 55 | from 55 | 73 | 60 | - |
| snack shelf | from 55 | from 55 | 62 | from 55 | - |
| meeting screen (wall) | 58 | from 55 | - | - | 73 |
| bookshelf (wall) | 93 | 75 | from 55 | from 55 | 137 |
| aisle whiteboard (`whiteboard_wall`) | 84 | 70, gone 71-92, from 93 | 74 | 77 | 56-58, from 77 |
| notice board (band) | 55-57, from 152 | 72-74, 100-101, from 127 | - | - | 60-72, 119, 123-125, 127-136, from 177 |
| printer | 57 | 64 | from 55 | from 55 | from 55 |

**Fixed pieces, by height.** The height at which each appears, from the pixel scan at w = 226, with the same values at w = 320:

| Piece | Floors 0, 1, and 4 below 113 | Floor 2 | Floor 3 |
|---|---|---|---|
| trash bin | 61 | from 45 | from 45 |
| meeting trio (room 0) | 64 | - | - |
| meeting screen (wall) | 70 | - | - |
| water cooler | 72 | 46 | 46 |
| pantry entry mat | 75 | - | - |
| lounge rug: lead 1 below, lead 2 from (the first desk row clamps it) | 80 | 80 | 80 |
| kitchen island; snack shelf | 88 | island: needs w >= 234 (at w = 320 from 60); shelf: 60 | 60 |
| aisle whiteboard | 89 | 89 | 89 |
| island bar mat (second flat rug) | 123 | with the island | with the island |
| printer | 128 | 128 | 128 |
| vending machine | 142 | 142 | 142 |

**Where both sizes count.** Most of the gates above need both a width and a height. The staircases over the sweep grid are in the measurement's output, and some pieces appear and disappear more than once. The coat rack gives way where the east chair would clash with it. The notice board appears where a free spot opens on the band. The trash bin, water cooler and snack shelf give way to the counter at some widths: floor 0's trash bin needs h >= 122 at widths 76 to 83 and h >= 155 at widths 132 to 139. Over the 608 panes each floor shows 83 to 136 distinct sets of present things (floor 0: 131, 1: 111, 2: 86, 3: 83, 4: 136), and 150 to 238 once the desk columns and rows are counted.

**Seeded pieces.** These differ by floor seed and by the pod grid:

- **Pod decor.** One piece in each aisle slot between pods: `phone_booth`, `standing_desk`, `tv_stand` or `whiteboard`, the kind dealt by a seeded shuffle. Counts grow with the grid, from 0 to 5 of each kind: floor 0 at h = 220 has 1 phone booth at w = 55, 2 from 159, 4 from 231 and 5 from 303.
- **Plants.** `plant`, `plant_tall`, `plant_flower` and `plant_succulent`, 1 to 6 of a kind. Their spots are seeded and slid to a clear place.
- **Blocked boxes.** Always 3 where there is a lounge: the couch seats' ground.

### 3.5 Where the pieces stand

For each piece that stands once a floor, the tests looked for a rule exact at every pane. A rule is a fixed offset from an edge or the middle of the floor or a region, or from another such piece, or `Pct` of a region's size. These are floor 0's rules; the other floors agree where they have the piece, and differences are noted. "band" is the desks band, so band.X = L + 1.

| Piece | x | y |
|---|---|---|
| lounge couch | band.X + max(Pct(band.W, 35), 21): the share on 528 of 576 panes, the clamp on 48. The clamp is 18 on floors 2 and 3, which have no divider wall | topMargin + 3, exact |
| floor lamp | couch + 13, exact | topMargin + 4, exact |
| side table | couch - 15, exact | topMargin + 5, exact |
| fish tank | couch + 23, exact | topMargin - 1, exact: its middle is on the apron |
| meeting sofas, table | room middle (X + W/2), exact | north sofa: room.Y + Pct(room.H, 20), exact. South sofa: clamped by the room's south floor (room bottom - 10 on 240 of 420). Table: between them, same row as the chairs |
| meeting chairs | room middle -9 and +9, exact | the table's row, exact |
| coat rack | band.X - 8 (divider - 7), exact | room middle - 8, exact (both rooms on Dense) |
| meeting screen (wall) | 1, exact | on the wall |
| pantry counter (large) | pantry middle - 16, exact | pantry.Y + Pct(pantry.H, 65) - 5, exact |
| pantry counter (compact) | slides, band.X - 22 on 64 of 128 | pantry.Y + Pct(pantry.H, 60) - 4, exact |
| kitchen island | pantry middle, exact | clamped below the counter: no single rule (floor 4 below 113: floor bottom - 27, exact) |
| water cooler | band.X - 8, exact on floor 2; else band.X - 8 on 481 of 486 | pantry top + 6, exact |
| trash bin | 3 on 472 of 506 (slides off the counter) | floor bottom - 14, exact |
| snack shelf | 4, exact | floor 2: pantry.Y + Pct(pantry.H, 30), exact. Elsewhere clamped below the counter: pantry top + 13 on 141 of 445 |
| vending machine | slides from band.X + 6 (230 of 266) off the workstations | floor bottom - 8, exact (in the lane) |
| printer | slides from w - 10 (281 of 296) | floor bottom - 5, exact |
| bookshelf (wall) | floor 2: band.X - 1, exact. Elsewhere 18% of the width spread past the sofa's drain edge: no single rule | on the wall |
| notice board (band) | free spot nearest the room's middle: no single rule | on the band |
| aisle whiteboard | band.X + 46, exact on floor 0 | snapped to an inter-pod band: no single rule |
| pod decor | on the 52 px pod lattice, in the aisle slots | in the inter-pod bands |
| plants | seeded, slid clear | a few exact by accident: the succulent at floor bottom - 3, a flower at floor bottom - 4 |

Finishes: the runner is the lane, a doormat stands one column east of each meeting room's east wall, the pantry entry mat and the island bar mat lie beside the counter and the island, and each meeting rug is sized from its trio. The lounge rug is sorted with lead 2, or lead 1 where the first desk row clamps it (h < 80).

### 3.6 What changes between floors 0 to 4

Only four things change between the floors:

- **The variant** (3.1): the left column's percent, which rooms there are, the walls and the regions. Every width threshold in 3.3 and 3.4 follows from the percent through L and the band's width.
- **The seed**, which deals the pod decor's kinds and scatters the plants. Floors 5 to 9 repeat the variants with other seeds, so they differ from floors 0 to 4 only in these.
- **The lounge couch's clamp:** 21 with a divider wall, 18 without.
- **Dense's switch** at h = 113.

The desk rows, the band's and the lane's heights, the window strip, the lounge's rows and the rows of the stops in the lane are the same on every floor.

## 4. What a plain file could reproduce, and what it could not

"Plain file" means the format as it stands after this task: fixed, stretch and whole-tile marks; panels side by side or stacked with single-digit frame weights; `@fallback`; `@apron`; `@place`; `@desks`. "Yes" means exact at every pane; "approx" means right at some panes only. The reasons are measured or worked out from `stretched`, `takeCopies` and `shareOut`.

| What | Plain file? | Why, and what would do it |
|---|---|---|
| The floor box, topMargin = max(floor(0.3h), 20) | yes | the engine's; files already sit in it |
| Lane height max(floor(usable/10), 8), alone | yes, with one `@fallback` | Weights 9:1 over drawn rows 81:9 give exactly floor(H/10), since the left-over pixel goes to the band's stretch row, which comes first. A fallback file with an 8-row fixed lane covers usable < 90 |
| Window strip, 10 rows at topMargin + 1 | yes | fixed rows |
| Left column floor(w*p/100), p = 28, 35, 18, 22 | no | A frame weight shares the extra after the drawn sizes. Exactness needs wl/(wl + wr) = p/100 with weights 1..9: 7/25, 7/20, 9/50 and 11/50 have no such form. Needs percent splits between panels |
| Meeting / pantry split floor(usable/2), alone | yes | two stretch rows 1:1, the pantry drawn one row taller, so the left-over pixel's rule gives the floor |
| Both splits in one panel, as the full-width lane crosses the rooms' column | approx | Three stretch groups need weights 5:4:1. The left-over pixel goes to the first group at nine extras in ten and not at the tenth, so the meeting row is a row off at some extras whatever the drawn sizes (worked by hand, not run). Needs percent rows, or the lane drawn as its own stacked panel |
| The donation (meeting room usable - 40 or 42, on about 17% of panes) | no | a conditional height with a minimum: needs `@span min/max` or a condition |
| Dense's two rooms at h >= 113 | yes, with `@fallback` | `dense.layout` drawn with 80 rows of floor, falling back to a Standard drawing |
| Desk columns and rows on the 52 x 36 lattice | approx | A pod tile of 52 x 36 copies whole pods only. The half pod (an odd column, on 240 to 288 of 608 panes per floor; an odd row, on 228) needs a cut mark ("a copy may end here") inside the tile |
| The couch-to-desk gap e = (h - 60) div 20 | no | It grows with the pane height, not the floor's, and one row per 20 is a weight of 1/20 of a share of the extra; weights stop at 9 |
| Desk order, pod by pod | no, as soon as anything stretches | `@desks written` numbers by block, and the copies of a tile are one block numbered by position. Needs a desk group key, or numbering tile copy by tile copy |
| Couch x = band.X + max(Pct(band.W, 35), 21) | no | a share of a region with a clamp; needs `at x%` with a minimum |
| Lamp, side table, fish tank relative to the couch | yes, given the couch | fixed offsets in the same columns |
| Trio x at the room's middle | yes, given the room's width | equal stretch columns on each side, with parity care as above |
| North sofa at Pct(room.H, 20) | approx | weights 1:4 share the extra, not the room; the left-over pixel goes to the first stretch row |
| Large counter at Pct(pantry.H, 65) - 5 | no | 13/20 has no form with weights 1..9 |
| Compact counter's row at Pct(pantry.H, 60) - 4 | approx | 3:2 weights, with the same left-over rule |
| Water cooler, trash bin, vending, printer rows (fixed from an edge) | yes | fixed rows from the floor's foot or the pantry's top |
| Their columns, which slide off the counter or the workstations | no | needs `slide <axis> <reach> clear_of <set>` |
| Coat rack: divider - 7, room middle - 8 | yes in position; no in presence | It gives way where it would clash with the east chair (75-107 then from 140 on floor 0): needs `gives_way_to` |
| Presence gates: lounge, fish tank, trio, island, counter size, cooler, shelf, bin, printer, vending, mats | no, except along one chain | Each gate has its own width and height thresholds (3.4), and the floors show 83 to 136 distinct sets of present things. A `@fallback` chain is a single line ordered by drawn size, and the thresholds form a 2-D staircase, so a chain can't follow them. Needs `if <region>.w >= n` (or a per-piece minimum size), and `alt a | b` for the two counters |
| Notice boards, aisle whiteboard, bookshelf | no | free-spot searches: needs `slide ... clear_of` or a "nearest free spot" rule |
| Pod decor and plants | no | Seeded per floor, and a file is the same on every floor. Needs `pick <set> per floor` and `scatter` |
| Lounge rug lead 1 or 2 | no | a condition on the first desk row |
| The five variants by floor | no | a floor-to-layout table in `blueprint.Scene` for the name "" (3B notes, section 2) |

In short, a plain file can reproduce each zone height on its own (the lane's minimum and Dense's rooms each by a fallback, though not the lane and the room halving exactly in one panel), the window strip, the fixed offsets within the lounge and the trio, and the rows of the lane stops. It cannot reproduce the left column's percent, the half pods, the couch's gap growth, the pod-by-pod desk order once desks tile, any piece that appears, gives way or slides, the counters' percent rows, or anything seeded. Section 2 of the 3B notes ("What the format can't yet say") lists the same features from the code's side; this section gives the thresholds they must reproduce.
