# Layout files, stage 4B: how today's standard office became a chain of drawings

This is the method behind `assets/layouts/office-standard.layout` and its fallbacks: today's floor 0 (the standard variant) as layout files. **Sections 1 to 10 are the first pass** (18 drawings, commit c55f7b8). **Section 11 is the second pass**, made after the format gained a lane share, numbered pieces, `until` and `layoutgen --px`: it is the chain as committed now (25 drawings) and the steps to apply to a first-pass chain. A variant's author can do the first pass with section 11's words from the start: read sections 2 to 7 for why the chain is shaped as it is, then section 11 for what to write. It is written for the engineers who draw the other four variants (senior, open plan, lounge, dense) from it, the 4A parity notes (`2026-11-28-layout-files-4a-parity-notes.md`, sections 3 and 4) and the guide (`docs/LAYOUTS.md`). Everything measured here is floor 0 on this branch at the commit that adds these files.

## 1. The result in one paragraph

Eighteen drawings, joined largest first by `@fallback`, 385 KiB together (the largest 49.4 KiB, 735 lines). Each is today's office written at one pane and then given stretch marks; at its own pane it is exact (`layout.Differences` is nil). On the short sweep (131 floor-panes) the chain builds an office on every pane, seats today's number of desks on 126, and is identical or different only in furniture on 7. On every pane from 55x45 to 320x220 (46,816 panes) it builds an office everywhere today's does, and seats today's number of desks on 42,296 (90.3%). The lane is the commonest difference: every drawing draws it 8 rows tall, and today's grows from 129 pixels of height up (section 8, item 2, says why no drawing could be made there). Section 10 has the full numbers.

## 2. Why eighteen drawings and not five

The brief expected four or five drawings, each tiling its pods across and down from the first pod. That does not work on this floor, for reasons found by building and measuring (section 6 lists them in the order they were found):

1. **A tile copies everything in its columns and rows**, not only desks: pieces, finishes and blocked cells (`resolve.go`, `place` and `addCells`). A finish or a region that covers part of a tile is copied into separate boxes and refused ("not one filled rectangle"). Today's lounge (couch, lamp, side table, fish tank, the lounge rug and the couch seats' blocked ground) stands over the first two pods, and the meeting room's doormat and the window strip lie across the first pod row. So **a tile can only be the last pod**: the pod at the east edge across, the pod row at the foot down, drawn whole at the drawing's own pane, with the lounge, the doormat and the window in fixed columns and rows before it.
2. **That last pod must lie wholly east of the lounge's rug**, and its drawn copy must hold two desk columns that today shows at the drawing's pane. On floor 0 that first happens at 137 pixels wide (the band 98 wide; the rug ends at band column 44 and the tile starts at 45). Below 137 no drawing can tile across, so each desk-column count below it needs its own drawing: one column (55), two (64), three (106), and from four up (137) the pods tile.
3. **Down, the last pod row must start below the doormat** (which hangs at a quarter of the floor's height, by the meeting room's door) and below the window strip. That first happens at 89 pixels tall (three desk rows). Below it each desk-row count needs its own drawing: one row (45), two (57).
4. **A drawing's pieces come panel by panel**, in the order the file writes its panels. Today's waypoints alternate between the band and the left column (couch seats, then the pantry counter, then the printer or the phone booth, then the meeting trio), so a two-panel drawing is exact only at a pane where they do not alternate more than once. Writing the band's panel first makes "band, then left column" exact; a pane with a printer (from 128 tall) or a pod-decor stop (from 160 wide at three desk rows or more) after the counter cannot be exact. So the tallest drawings are drawn at 121 pixels, and the widest at 137.
5. **The tall drawings' cuts can place one desk row's threshold, not two**, so the rows need two drawings: one at 89 (the third row, and the meeting room giving rows to the pantry) and one at 121 (the fourth row onwards, the room as tall as the pantry).

That makes a grid of four widths by four heights, plus two drawings at 65 pixels so that the meeting trio, which today appears at 64 tall, is there on the common 120x40-cell terminals: eighteen. Measured on the short sweep, smaller chains made of the same drawings seat today's number of desks on:

| Drawings | Which | Today's desk count (of 131) | Size |
|---|---|---:|---:|
| 5 | the four at 137 wide, and 55x45 | 86 | 137 KiB |
| 8 | 137 and 64 wide at four heights (55x45 for the smallest) | 105 | 184 KiB |
| 16 | the grid without the 65-pixel row | 126 | 334 KiB |
| 18 | the chain as committed | 126 | 385 KiB |

(The three smaller chains were measured before the drawings had their header comments, about 0.6 KiB a drawing.) The last two are equal in every count the measure makes; the two 65-pixel drawings add the meeting trio, its rug and the coat rack's absence on panes 64 to 88 tall and at least 106 wide, which only the furniture shows.

## 3. The chain

| # | Layout | Drawn at (pixels) | Exact there | Tiles |
|---|---|---|---|---|
| 1 | office-standard | 137x121 | 4 desk columns, 4 rows | across (cut 32), down (cuts 20, 32) |
| 2 | office-standard-2 | 106x121 | 3 columns, 4 rows | down (20, 32) |
| 3 | office-standard-3 | 64x121 | 2 columns, 4 rows | down (20, 32) |
| 4 | office-standard-4 | 55x121 | 1 column, 4 rows | down (20, 32) |
| 5 | office-standard-5 | 137x89 | 4 columns, 3 rows, the room giving rows | across (32), down (12, 35) |
| 6 | office-standard-6 | 106x89 | 3 columns, 3 rows | down (12, 35) |
| 7 | office-standard-7 | 64x89 | 2 columns, 3 rows | down (12, 35) |
| 8 | office-standard-8 | 55x89 | 1 column, 3 rows | down (12, 35) |
| 9 | office-standard-9 | 137x65 | 4 columns, 2 rows, the trio | across (32) |
| 10 | office-standard-10 | 106x65 | 3 columns, 2 rows | none |
| 11 | office-standard-11 | 137x57 | 4 columns, 2 rows | across (32) |
| 12 | office-standard-12 | 106x57 | 3 columns, 2 rows | none |
| 13 | office-standard-13 | 64x57 | 2 columns, 2 rows | none |
| 14 | office-standard-14 | 55x57 | 1 column, 2 rows | none |
| 15 | office-standard-15 | 137x45 | 4 columns, 1 row | across (32) |
| 16 | office-standard-16 | 106x45 | 3 columns, 1 row | none |
| 17 | office-standard-17 | 64x45 | 2 columns, 1 row | none |
| 18 | office-standard-18 | 55x45 | 1 column, 1 row: the smallest pane | none |

A pane takes the first drawing that fits it (its floor box at least the drawing's drawn size), so a drawing serves the panes at least its size that no drawing before it fits. The order is by height level, then by width, largest first. A chain need not be ordered on both axes at once: drawing 9 (137x65) comes before drawing 12 (106x57) though it is wider and taller, and a pane 120x70 skips it on width and takes drawing 10.

### How the panes were chosen

- **Widths** are where today's floor 0 gains a desk column (4A notes 3.3: 64, 106, 137), and the smallest pane's 55. 137 is also where the pods can first tile across (section 2, point 2). The lounge appears at 69 and the meeting trio at 108; the drawings at 64 and 106 take those from wider floors with `from` (section 5.6).
- **Heights** are the smallest pane's 45 (its floor box is 25 rows, which no even pane height gives), 57 (the second desk row), 65 (the trio, from 64; 65 rather than 64 because its usable height is odd, see 5.4), 89 (the third row, and the first height where the pods can tile down below the doormat) and 121 (the fourth row is from 106; 121 is above where the meeting room stops giving rows to the pantry, 118 with the compact counter, has an odd usable height, 85, and is below the printer's 128, which would make it inexact).
- Every pane's floor box decides fit, not the pane: 89 and 90 both have a 63-row box, so a drawing made at 90 also serves 89.

## 4. The steps, with the commands

The work was done with two throwaway tools, both reproduced in the appendices: a test file in `internal/scene/blueprint/` that writes today's floors and measures a directory of drawings (appendix A; delete it before committing), and a Python script that turns a written floor into a two-panel drawing with marks (appendix B). Python is only a text tool here; any language does.

1. **Write today's floor at each pane**, in pixels: `go run ./cmd/layoutgen --floor 0 --px 137x121 g-137x121.layout`. (`--px` came with the second pass; before it `layoutgen` took terminal rows only, so the first pass wrote odd heights such as 45 and 121 with a throwaway test. `build.py` in appendix B now calls `layoutgen --px` itself.)

2. **Look at what stands where.** Each written floor lists its pieces as `@place` lines; read them against the 4A notes' rules (3.5) to see which stand from the west wall, the room's middle, the divider, the band's west edge or the floor's east edge and foot. The script prints, for each drawing, every piece that falls in a tile's columns or rows.
3. **Make the two panels and the marks** (section 5): `python3 -I build.py OUTDIR chain` builds every drawing of the chain module (appendix B.3) from the written floors.
4. **Check each drawing builds and is exact where drawn**, then measure the chain:

   ```
   ZZ_DIR=OUTDIR ZZ_TOP=office-standard ZZ_DRAWN="137 121;106 121;..." \
     go test -short -count=1 -v -run TestZZEval ./internal/scene/blueprint/ > eval.txt
   ```

   It prints, for each file, how many sweep panes at or above its smallest size fail to build (the built-in sweep test requires none), the differences at each drawn pane, each short-sweep pane whose desk count differs, a grid by width and height of four things (desk count, lane, zones, first difference) and a summary.
5. **Look at the differences on the panes that are not right** (section 7), change the chain module or the script, rebuild, measure again. Stop when another round no longer raises today's desk count and the zones.
6. **Scan densely** before trusting the result: the sweep steps widths by 7 and heights by 11, and missed a real failure (section 6, mistake 7).

   ```
   ZZ_DIR=OUTDIR ZZ_TOP=office-standard ZZ_DENSE=1 ZZ_MISS=1 \
     go test -short -count=1 -v -timeout 900s -run TestZZDense ./internal/scene/blueprint/ > dense.txt
   ```

7. **Copy the drawings into `assets/layouts/`**, write the variant's test file (here `office_standard_test.go`: builds wherever today's does, exact at each drawn pane, the closeness ratchet), and run `go test -short ./internal/scene/blueprint/`, whose built-in sweep builds every file at every sweep pane at or above its smallest size.

## 5. The marks, zone by zone

Fragments are from `office-standard.layout` (drawn at 137x121) unless named.

### 5.1 Two panels: the left column as a percent, the band's panel written first

```
@frame columns west:28% east:1

@panel east
@cols  ==============================================tttttttttttttttttttttttttttttttTtttttttttttttttttttt1
...
@panel west
@cols  =====1========================1=======
```

`west` gets `floor(w * 28 / 100)` columns, exactly today's left column; `east` the rest, its first column the 1-pixel divider. The frame names `west` first, so it lies west; the file writes `east` first, so the band's pieces come first in the office's piece order. The two orders are independent: the frame decides where a panel lies, the file decides the order of its pieces. With `@apron`, both side-by-side panels have the four apron rows.

### 5.2 The pods across: a tile at the east edge

The east panel's columns: the divider and 45 band columns fixed (pods 0 and the lounge), then a 52-column tile from band column 45 (the third and fourth desk columns, at band columns 62 and 84, at tile columns 17 and 39), then one stretch column, the band's last. Nothing follows the stretch column, so the tile's copies start exactly where today's pods do.

The cut is a partial copy's length. For a desk at tile column `t` and `r` columns after the tile, a cut at `t + 14 - r` makes the partial copy appear exactly when today's desk does (its 14-column art may run `r` columns past the partial copy; it lies on the stretch column). Here `t = 17`, `r = 1`, so the exact cut is 30; the drawing uses 32 (section 8, item 1: the fish tank). A desk at `t = 39` needs no cut: a whole copy brings it.

Widths below 137 have no column tile. Their east stretch column stands east of every piece that stands from the band's west edge (desks, the lounge, pod decor) and west of the printer and of a plant in the lane by the east wall, so those keep their distance from the east edge (`office-standard-2`, 106 wide):

```
@cols  ================================================================1=============
```

### 5.3 The pods down: a tile at the foot of the band

```
east panel row marks, office-standard (89 rows: 4 apron, 77 band, 8 lane):
============================================tttttttttttttttttttTtttttttttttTtttt1========
```

44 fixed rows (the apron, the window strip, the lounge, the doormat, the first pod row), a 36-row tile holding the third and fourth desk rows at tile rows 8 and 20, the band's last row as the stretch row, then the 8 lane rows fixed. The cuts were chosen against today's thresholds, not by formula, because today's rows move down a row per 20 pixels of height (the couch gap) and the lane grows, which a drawing does not:

- a cut `c1` brings the next south desk row, `c2` the next north one; they must satisfy `t1 < c1 <= t2 < c2 <= 35`. A first cut past the second desk row's offset brings both rows at once (mistake 5).
- here the fifth row is today at usable height 103 (pane 146), 18 rows above the drawing's 85; the seventh at usable 146 (pane 208) needs `36 + c1 = 61`. One cut cannot be both. `c1 = 20` gets every sweep height right but 148 and the framed 226x150; `c1 = 18` would get those and lose 199. The sixth row is at usable 117: `c2 = 32`, exact.
- `office-standard-5` (89 tall) holds the second and third desk rows (tile rows 4 and 28) and cuts at 12 (the fourth row at pane 106, exact) and 35.

### 5.4 The left column: the room's middle, the meeting room and the pantry

Columns (`=====1========================1=======` above, 38 wide): a stretch column east of what stands from the west wall (the trash bin at 3, the snack shelf at 4, the meeting screen at 1) and one west of what stands from the divider (the water cooler and the coat rack at 7 from it). Between them the trio, the large counter, the island and the meeting rug move by half of what the column gains, as today's room middle does. With the column drawn an odd width, the leftover pixel's rule puts the middle exactly at `floor(L/2)`.

Rows (the west panel's row marks in `office-standard`):

```
==================1===========1============================2=============================
```

Two stretch rows in the meeting room (between the north sofa and the table, between the table and the south sofa, weight 1 each) and one in the pantry above what stands from the foot (counter, island, trash bin; weight 2). The room takes `ceil(extra/2)`, which is today's `floor(usable/2)` because the drawing's usable height (85) is odd; the table moves by a quarter, the south sofa with the room's foot. Drawings at 89 tall with the large counter (137 wide) are drawn where the room gives rows to the pantry (`usable - 40`), so they have no pantry stretch row: the room takes every row, exactly as today's does up to usable 80.

### 5.5 The lane, the window strip, the doormat

The lane rows are fixed at the foot of both panels (the region must be one rectangle across them, and the east panel's rows are spent by the tile first, so neither panel can grow it). The window strip and the doormat are fixed rows above the row tile. The doormat stays where it was drawn while today's moves with the meeting room's door.

### 5.6 Pieces that appear on a larger floor: `from`

```
  !  vending_machine from 0x100
  $  coat_rack from 140x0
  %  trash_bin from 140x0
  &  kitchen_island from 150x0
```

A piece today shows somewhere in the drawing's range but not at its pane is added with `from` at the place it stands from its edge: the vending machine at band column 6, 8 rows above the foot; the printer (in the drawings without a column tile) 10 columns from the east edge and 5 above the foot; the coat rack 7 columns from the divider; the trash bin by the west wall 14 rows above the foot; the island at the room's middle. The drawings at 64 and 106 take the lounge's couch, lamp and side table (`from 69x0`), the compact counter and coat rack (`from 75x0`), and the meeting trio (`from 108x44`) from the floor written at 69, 76 or 108 wide at the same height: rows are equal, columns mapped by what the piece stands from. The `from` size is the floor box (the pane's width, its height less the wall's), so "from 72 pixels tall" is `0x51`.

### 5.7 Desks: `@desks written`

The generated files write desks in today's order, so `@desks written` is exact at the drawing's pane. `@desks pods` is not: with the tiles at the last pod it numbers the tiled desks first (mistake 2). In the one-row drawings the tiled desks are drawn in one furniture layer instead of `@place` lines, so their copies are numbered left to right, today's order on every one-row pane (`office-standard-15`):

```
@place l 11 13
@place l 33 13
@layer furniture
=  ..........................................................................................................
...
=  ...............................................................l.....................l.................
```

## 6. Mistakes, and how the measurements showed them

1. **The tile at the first pod** (the brief's method) at 168x116: 183 sweep panes failed to build, "region window is not one filled rectangle". The window strip's last rows were tile rows; the lounge rug and the doormat would have broken the same way. Fixed by tiling the last pod.
2. **`@desks pods`**: not exact at its own pane, "desk 0: want at {61 48} got at {135 48}": the tiled desks came first. Fixed with `@desks written`.
3. **Two panels reorder the pieces**: "waypoint 0: want couch_seat, got pantry_counter" at every drawn pane with both a lounge and a counter. Fixed by writing the east panel first; it also showed which panes can be exact at all (section 2, point 4).
4. **Dropping plants that fell in a tile** (so that they would not be copied): "fixture count: want 26 got 24" at the drawn pane. Every piece of the written floor must stay.
5. **A row cut past the next desk row**: a first cut at 22 with the second desk row at tile row 20 brought both rows in one partial copy: 160x155 had 24 desks for today's 20.
6. **Cuts tuned on the sweep's grid heights only**: the golden panes 226x148 and 226x150 are in the short sweep too and fell between the cuts.
7. **A wide drawing at 178** (tiling across east of the fish tank, so nothing copied) was not exact at 89 or 121 tall: phone booths and standing desks (pod-decor stops) come after the counter in today's order. Moving the widest tall drawing to 137 put the fish tank, the lamp, a whiteboard and plants in the column tile: copied. The fish tank's copy covered the elevator door's threshold at 251 wide ("piece 15 fish_tank: covers the door's threshold"), 16 sweep panes failing in one file. A cut one later (31) passed the sweep; the dense scan then found 180 and 252 failing in all four wide files (a copy ending at the band's edge, one column further on). A cut at 32 builds everywhere.
8. **Two rules adding a trash bin**: 146x67 had two bins (the piece-count comparison in appendix A, `TestZZPieces`).
9. **The printer added `from 0x90`** appeared at 55 wide, where today's floor 0 has none below 57: `from 57x90`.
10. **A tall drawing at 129** (lane 9) measured better (lane right on 8 more panes) but holds the printer between the counter and the trio: not exact, so not used.

## 7. How to look at a difference

`TestZZShow` (appendix A) prints which drawing a pane took and `layout.Differences`, and with `ZZ_MASK=1` both masks side by side, today's on the left, `D` a desk, `#` not walkable:

```
ZZ_DIR=OUTDIR ZZ_TOP=office-standard ZZ_SHOW="76 67" ZZ_MASK=1 go test -short -count=1 -v -run TestZZShow ./internal/scene/blueprint/

drawn by office-standard-13
  waypoint 3: want pos {10 57} facing 1 piece pantry_counter_small ... got pos {10 59} facing 1 piece pantry_counter_small ...
  mask: want '#' at row 19 col 32, of 13 differing rows got '.'
  ...
(the mask rows, each cut at 60 columns)
 -1 ....................#####.......##########################.. | ....................#####.............................####..
  0 ....................#####.......##########################.. | ....................#####........####################.####..
  7 ........................##################################.. | ........................#########.....................####..
 37 #####################....................................... | ............................................................
 39 #####################....................................... | #####################.......................................
 42 ............................................................ | #####################.......................................
```

Here the lounge's blocked ground (the 26-column box at rows -1 to 7) is missing, because the drawing at 64 adds the couch with `from` and a blocked box cannot take one, and the compact counter stands two rows lower because the drawing's pantry grows below it. The first difference that is not furniture decides the measure's kind: `Lane`, then `desk count`, `desk` (position, order or approach cell), `wander zone`, `lamp`, `wall piece`. `TestZZEval`'s grids show where each kind falls by width and height; `TestZZWaypoints` prints each pane's waypoints as band (E) or left column (W), which tells whether a pane can be drawn exactly.

## 8. What the format could not say, and what it cost

1. **A piece that stands once inside a tile.** Every piece, finish and blocked cell in a tile's columns or rows is copied with it. Cost: the tiles had to be the last pod (sections 2.1 to 2.3), so the chain needs a drawing per desk-column count below 137 and per desk-row count below 89: 18 drawings instead of 4 or 5. On panes at least 181 wide (where the first partial copy lands) the fish tank, the floor lamp, the pinned whiteboard and a plant are copied, up to three of each at 300 wide. The fish tank's copy would cover the door's threshold where a partial copy ends exactly at the band's edge, so the cut is 2 columns late: one desk column short at widths 178 to 180 and 251 to 252 (866 of 46,816 panes; 3 of the short sweep's 131). What would do it: a legend word saying a piece, finish or blocked box stands once whatever tile its cell is in.
2. **Pieces in an order of the file's own across panels.** Pieces come panel by panel, and today's waypoints alternate between the band and the left column. Cost: no drawing can be exact at 128 pixels tall or more on a floor with a counter (75 wide and up), so every drawing has today's 8-row lane, and today's grows from 129 tall: the lane is the first difference on 67 of 131 short-sweep panes, and the desk band is as many rows too tall. What would do it: numbering pieces in the order the file writes them across panels, or an order key on `@place`.
3. **Desks numbered pod by pod with fixed pods.** `@desks pods` numbers tiled copies only, so with tiles at the last pod its order is not today's even where drawn. Cost: `@desks written`, so desks are numbered as written plus each written desk's copies; today renumbers its pods where a pod's 52 columns come to fit (a 114-column band) and where copies are added. Part of the 32 short-sweep panes whose first difference is `desk`.
4. **A finish that needs room.** `from` is for pieces. Cost: no lounge rug or seat ground on panes 69 to 105 wide (drawn at 64), no meeting rug on 108 to 136 wide (drawn at 106), no pantry entry mat or island bar mat where they appear above a drawing's pane. Furniture only, but visible.
5. **A piece that gives way.** `from` has no upper bound. Cost: the coat rack stays from 108 to 136 wide where today's gives way to the east chair (it stands beside the chair), and a cooler or bin stays where today's yields to the counter.
6. **Known from the 4A notes and confirmed:** the couch at 35% of the band (the lamp is a non-furniture difference on 22 short-sweep panes), the couch-to-desk gap that grows a row per 20 pixels (desk rows a row or more off on most panes between drawn heights), the lane's 10% with a minimum, the meeting room's donation where a drawing is not drawn in it (5 short-sweep panes 100 to 111 tall with the compact counter), seeded pod decor and plants.
7. **`layoutgen` writes even pixel heights only.** The smallest pane's 25-row floor box needs a 45-pixel pane; the throwaway generator in appendix A writes any pixel size.

The five format additions behaved as documented: the percent panel gives today's left column at every width; `T` cuts land partial copies exactly; `from` is held to the floor box without the apron; `@desks pods` and `@exact` were not needed here (`@exact` is Task 4's).

## 9. For the other variants

The geometry is band-relative, so most of this carries over with the variant's percent (`PCT` in the script):

- **Senior (floor 1, 35%)**: the band is as wide at 151 as floor 0's at 137, so the same tile works there (desk columns at 71, 117, 151 wide; lounge 76, fish tank 125, trio 86, large counter 103, island 120). The trio comes inside the two-column drawings' range: check which drawings need the 65-pixel row. Re-run `TestZZWaypoints` to find where pod-decor stops start.
- **Open plan (floor 2, 18%) and lounge (floor 3, 22%)**: no meeting room, no doormat, no walls. The row tile is then held back only by the window strip and the lounge rug (rows 1 to 10), so it may start at the first pod row from about 100 pixels tall (`e >= 2`), which could save the drawings at 89; the couch clamp is 18. Without a counter in the left column until 117 (floor 2) or 96 (floor 3), more panes have no alternating waypoints, so taller exact drawings may be possible there, which would fix the lane on those widths.
- **Dense (floor 4)**: as standard below 113 tall; from 113 two meeting rooms and 22%, which is a separate set of drawings (the brief's `@fallback` from the two-room drawings to the one-room ones). At 113 and above with a counter-less left column, check the waypoint order again.
- For every variant: tile only the last pod; keep every written piece; write the band's panel first; scan densely for build failures (a copied piece over the door's threshold) and move the cut until none remain.

## 10. Final numbers

`blueprint.Measure("office-standard", []int{0}, layouttest.ShortPanes())`:

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 2 | 1.5% |
| furniture only | 5 | 3.8% |
| no office built | 0 | 0.0% |
| Lane | 67 | 51.1% |
| desk | 32 | 24.4% |
| desk count | 2 | 1.5% |
| lamp | 22 | 16.8% |
| wander zone | 1 | 0.8% |

131 floor-panes. Desks against today's: mean -0.18, worst -6. Walkable cells in agreement: 86.3%. Today's desk count on 126 (the measure's `desk count` row counts only panes whose lane is right; three more, 226x148, the framed 226x150 and 251x177, are under `Lane`). The desk columns are right on 128, the rows on 129. Lane, wander zones and wall pieces all equal on 57; the lane alone on 64.

Over the full sweep (`layouttest.FullPanes()`, 619 floor-panes): identical 3, furniture only 28, no office built 0, Lane 309, desk 159, lamp 111, desk count 8, wander zone 1; desks mean -0.12, worst -7; walkable 86.4%.

Every pane 55 to 320 wide and 45 to 220 tall (46,816 where today's office lays out): no office built 0, the drawing a pane takes fails to build on 0, today's desk count on 42,296 (90.3%). The misses: one desk column short at widths 178 to 180 (528 panes) and 251 to 252 (338), the fish tank's cut; seven desk rows for today's six at heights 201 to 207 (1,848), four for five at 146 to 148 (798), eight for seven at 218 to 220 (798), the tall drawing's cuts; two rows for three at height 88 (266), where the row tile cannot yet start.

## 11. Second pass: the lane share, numbered pieces, until

The format gained four fixed words for causes measured in the first pass (commit 694b7be; `docs/LAYOUTS.md`, "A lane that grows with the floor", "Pieces in an order of your own, across panels", "A piece or a finish for some sizes of floor", and `layoutgen --px` under "Starting from today's office"). This section is the recipe that applies them to a first-pass chain, in order; each step is mechanical, and appendix B's scripts do all of it.

### 11.1 The steps

1. **Write every floor with `layoutgen --px`.**

   ```
   go run ./cmd/layoutgen --floor 0 --px 137x166 gen/g-137x166.layout
   ```

   It writes the same floor as the first pass's throwaway generator, byte for byte below the header (checked at 137x121).

2. **Give every drawing the lane share.** The lane stays drawn 8 rows (fixed, one run in each panel, at the foot); the `@lane` line takes the variant's share:

   ```
   @lane lane 10%
   ```

   The lane then has today's height on every pane, and the rows it gains come out of the rows above it in both panels. Two things follow, both measured:

   - **The band is today's height**, so a row cut now differs from exact only by the couch gap's growth (one row per 20 pixels of pane height). For a desk row whose next copy today appears at pane height `h*`, in a drawing whose band is drawn `Hd` rows: `cut = 9 + e(h*) + 36m + 12j + 8 - Hd`, where `e(h) = max(h - 60, 0) div 20` and the desk row today is `9 + e + 36m + 12j` (`m` the pod row, `j` 0 for a south row and 1 for a north one). It must keep `t1 < c1 <= t2 < c2 <= 35` (the tile's desk rows at `t1`, `t2`). Example, `office-standard-6` (drawn at 106x121, band 77): the fifth desk row is today at 146 (`e = 4`, `m = 2`, `j = 0`), so `c1 = 9 + 4 + 72 + 8 - 77 = 16`; the sixth at 166: `c2 = 9 + 5 + 72 + 12 + 8 - 77 = 29`.
   - **The left column's stretch rows share the floor less the lane's growth**, so a 1:1 split no longer gives today's `floor(usable/2)` to the meeting room. No weights are exact; search them (11.3) over the drawing's own range of heights. On floor 0 the best leave the room a row off on 4 heights in a range of about 35, none on the sweep:

   | Drawn at (usable) | Range served (usable) | With the trio (sofa-table, table-sofa, pantry) | Without the trio (room, pantry) |
   |---|---|---|---|
   | 166 (117) | 117 to 154 | 1, 4, 4 | 5, 4 |
   | 121 (85) | 85 to 116 | 1, 5, 5 | 6, 5 |
   | 115 (81) | 81 to 116 | 1, 6, 6 | 7, 6 |

   ```
   west panel row marks, office-standard-6:
   ==================1===========5===================================5======================
   ```

   Drawings below 129 pixels tall gain no lane rows (`usable < 90`), so their weights stay 1:1 (or the room alone, where it gives rows to the pantry).

3. **Number the pieces.** Add `@pieces numbered` and end every piece's `@place` line (not a desk's) with a number: today's pieces as the written floor lists them, 100, 200, 300 ..., across both panels; a piece added with `from` right after the piece that comes before it in today's order on a larger floor (`build.py`'s `number`), so 201 after 200:

   ```
   @pieces numbered
   ...
   @panel east
   @place n 27 7 300
   @place ! 7 81 201
   ...
   @panel west
   @place l 22 52 100
   @place m 3 75 200
   ```

   A two-panel drawing is then exact at any pane, so drawings can now stand where today's printer or pod-decor stops come between the left column's stops (128 tall and up; 160 wide and up at three desk rows).

4. **Add the tall levels the numbered pieces allow**, one drawing per width, each placed so that its range holds only one threshold for each cut:

   - **166** (six desk rows; its range to 220 holds the seventh row's threshold at 208 alone): cuts 26 and 35.
   - **115** for the drawings with the large counter (137 wide), where the meeting room stops giving rows to the pantry (usable 80), and **121** for the compact counter's (usable 84); their ranges, up to 165, hold the fifth row's threshold at 146 alone: cuts 20 and 33 (115), 16 and 29 (121).
   - **91** beside 89 for the compact counter's widths (55, 64, 106): from 91 the meeting room gives rows to the pantry by the compact counter's rule (`usable - 42`, usable 64 to 83), so the drawing at 91 has the room's stretch row alone, exact there; the drawing at 89 now serves 89 and 90 only.

   In chain order: 166 at every width; 115 at 137, then 121 at 106, 64, 55; 89 at 137; 91 at 106, 64, 55; 89 at 106, 64, 55; then 65, 57 and 45 as before.

5. **Bound the furniture with `until`, and lay rugs with `from`.** A piece that gives way takes `until`; a rug borrowed from a larger floor is drawn in one more regions layer of its panel with `from`:

   ```
     w  coat_rack until 108x0
     %  finish area_rug sorted from 108x44
     &  meeting_table from 108x44
     *  meeting_sofa from 108x44
   ```

   On floor 0: the coat rack in the 106-wide drawings goes at 108, where the trio's east chair arrives; the 64-wide drawings lay the lounge rug from 69; the 106-wide ones the meeting rug (with the trio) from 108 and 44 rows of floor. A blocked box still takes no `from`, so the lounge's seat ground is missing from 69 to 105 wide.

6. **Measure, scan, set the ratchet** (section 4, steps 4 to 7).

### 11.2 The chain now

| # | Layout | Drawn at | Tiles | | # | Layout | Drawn at | Tiles |
|---|---|---|---|---|---|---|---|---|
| 1 | office-standard | 137x166 | across 32; down 26, 35 | | 14 | office-standard-14 | 64x89 | down 12, 35 |
| 2 | office-standard-2 | 106x166 | down 26, 35 | | 15 | office-standard-15 | 55x89 | down 12, 35 |
| 3 | office-standard-3 | 64x166 | down 26, 35 | | 16 | office-standard-16 | 137x65 | across 32 |
| 4 | office-standard-4 | 55x166 | down 26, 35 | | 17 | office-standard-17 | 106x65 | none |
| 5 | office-standard-5 | 137x115 | across 32; down 20, 33 | | 18 | office-standard-18 | 137x57 | across 32 |
| 6 | office-standard-6 | 106x121 | down 16, 29 | | 19 | office-standard-19 | 106x57 | none |
| 7 | office-standard-7 | 64x121 | down 16, 29 | | 20 | office-standard-20 | 64x57 | none |
| 8 | office-standard-8 | 55x121 | down 16, 29 | | 21 | office-standard-21 | 55x57 | none |
| 9 | office-standard-9 | 137x89 | across 32; down 12, 35 | | 22 | office-standard-22 | 137x45 | across 32 |
| 10 | office-standard-10 | 106x91 | down 11, 35 | | 23 | office-standard-23 | 106x45 | none |
| 11 | office-standard-11 | 64x91 | down 11, 35 | | 24 | office-standard-24 | 64x45 | none |
| 12 | office-standard-12 | 55x91 | down 11, 35 | | 25 | office-standard-25 | 55x45 | none |
| 13 | office-standard-13 | 106x89 | down 12, 35 | | | | | |

25 drawings, 669,266 bytes (654 KiB); the largest 66 KiB (974 lines); every one exact at its own pane and built at every sweep pane at or above its size.

### 11.3 The weight search

```python
import itertools
def share(extra, ws):          # resolve.go's shareOut
    T = sum(ws)
    if extra <= 0: return [0] * len(ws)
    s = [extra * w // T for w in ws]
    for i in range(extra - sum(s)): s[i % len(ws)] += 1
    return s
def lane(u): return max(u * 10 // 100, 8)   # today's lane, the variant's share
def misses(ud, lo, hi, ws, room_marks):     # heights where the room is not floor(u/2)
    return [u for u in range(lo, hi)
            if ud // 2 + sum(share((u - ud) - (lane(u) - lane(ud)), list(ws))[:room_marks]) != u // 2]
best = min((len(misses(85, 85, 117, ws, 2)), ws) for ws in itertools.product(range(1, 10), repeat=3))
```

For a drawing whose room gives rows to the pantry, the room takes all the extra (no pantry stretch row), and the search is not needed.

### 11.4 Before and after

| Short sweep, floor 0 (131 floor-panes) | First pass (c55f7b8) | Second pass |
|---|---:|---:|
| no office built | 0 | 0 |
| today's desk count | 126 | 128 |
| desk columns right / rows right | 128 / 129 | 128 / 131 |
| lane right | 64 | 131 |
| lane, wander zones and wall pieces all right | 57 | 130 |
| identical | 2 | 2 |
| furniture only | 5 | 8 |
| first difference `Lane` / `desk` / `lamp` / `desk count` / `wander zone` | 67 / 32 / 22 / 2 / 1 | 0 / 91 / 26 / 3 / 1 |
| desks against today's, mean and worst | -0.18, -6 | -0.09, -6 |
| walkable cells in agreement | 86.3% | 90.2% |

Full sweep (619): identical 3 and furniture only 28 before, 4 and 42 after; no office built 0 both. Every pane 55..320 by 45..220 (46,816): today's desk count on 42,296 (90.3%) before, 45,675 (97.6%) after; no office built and no build failure, both.

What is left, by cause (short sweep):

- **`desk` (91)**: desk rows a row off between drawn heights (the couch gap, a row per 20 pixels), and desk order (written order with copies; today's renumbering where a pod's 52 columns fit). Now the commonest first difference because the lane no longer comes first.
- **`lamp` (26)**: the couch at 35% of the band.
- **`desk count` (3): 251x67, 251x122, 251x177**: the fish tank's copy and the 2-column-late cut (section 8, item 1), with 178 to 180 wide off the sweep. Removing it needs a drawing per level that tiles east of the fish tank from 178 wide (6 more drawings, about 280 KiB, and their own copies: the printer at 166 tall); not done.
- **`wander zone` (1): 132x89**: the three-column drawing has the compact counter's donation rule; from 129 wide today's uses the large counter's.
- The dense scan's other miss: two desk rows for three at height 88, where the pods cannot yet tile down below the doormat (266 panes).

## Appendix A: the throwaway test

`internal/scene/blueprint/zz_scratch_test.go`, not committed. `TestZZEval` measures a directory of drawings (loaded with the package's own `load`, so they need not be built in); `TestZZShow` prints one pane's differences and masks; `TestZZWaypoints` the order of waypoints; `TestZZRooms` the meeting room's height by width and height; `TestZZDense` scans every pane; `TestZZPieces` compares fixtures by catalog entry; `TestZZMeasure` prints `Measure` as Markdown. `TestZZGen`, the first pass's generator, is superseded by `layoutgen --px`. Each is skipped unless its variable is set.

```go
package blueprint

// Throwaway tooling for drawing office-standard. Not committed.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
)

func zzAtoi(t *testing.T, s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// ZZ_GEN="w h out.layout [floor]" writes today's office at that pixel pane.
func TestZZGen(t *testing.T) {
	spec := os.Getenv("ZZ_GEN")
	if spec == "" {
		t.Skip()
	}
	for _, one := range strings.Split(spec, ";") {
		f := strings.Fields(one)
		w, h := zzAtoi(t, f[0]), zzAtoi(t, f[1])
		floor := 0
		if len(f) > 3 {
			floor = zzAtoi(t, f[3])
		}
		v := layout.Full(w, h)
		s, ok := layout.Compute(v, nil, layout.FloorSeed(floor))
		if !ok {
			t.Fatalf("%dx%d: no office", w, h)
		}
		name := strings.TrimSuffix(filepath.Base(f[2]), ".layout")
		text, err := Write(name, layout.Lift(s), fmt.Sprintf("Today's office, floor %d, at %dx%d pixels.", floor, w, h))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f[2], []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("%dx%d: %d desks, %d lines, %d bytes -> %s\n", w, h, len(s.HomeDesks), strings.Count(text, "\n"), len(text), f[2])
	}
}

// zzSet loads every .layout in dir, plus the built-in ones not there.
func zzSet(t *testing.T, dir string) set {
	texts := map[string]string{}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.layout"))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		texts[strings.TrimSuffix(filepath.Base(p), ".layout")] = string(b)
	}
	s, err := load(texts)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return s
}

type zzZones struct{ lane, zones, walls, lamps, band bool }

func zzZoneDiff(a, b *layout.Scene) []string {
	var out []string
	if a.Lane != b.Lane {
		out = append(out, fmt.Sprintf("lane %v/%v", a.Lane, b.Lane))
	}
	if len(a.WanderZones) != len(b.WanderZones) {
		out = append(out, "zone count")
	} else {
		for i := range a.WanderZones {
			if a.WanderZones[i] != b.WanderZones[i] {
				out = append(out, fmt.Sprintf("zone%d %v/%v", i, a.WanderZones[i].Bounds, b.WanderZones[i].Bounds))
			}
		}
	}
	if len(a.WallPieces) != len(b.WallPieces) {
		out = append(out, "wallpiece count")
	} else {
		for i := range a.WallPieces {
			if wallFacts(a.WallPieces[i]) != wallFacts(b.WallPieces[i]) {
				out = append(out, fmt.Sprintf("wallpiece%d", i))
				break
			}
		}
	}
	return out
}

func wallFacts(p layout.WallPiece) string {
	return fmt.Sprintf("axis %v visual %v clearrun %v jambs %v sortbands %v", p.Axis, p.Visual(), p.ClearRun(), p.Jambs(), p.SortBands())
}

func zzDeskGrid(s *layout.Scene) (int, int) {
	xs, ys := map[int]bool{}, map[int]bool{}
	for _, d := range s.HomeDesks {
		xs[d.At.X] = true
		ys[d.At.Y] = true
	}
	return len(xs), len(ys)
}

// ZZ_DIR=dir ZZ_TOP=name [ZZ_DRAWN="w h;w h"] [ZZ_FULL=1] [ZZ_V=1]
func TestZZEval(t *testing.T) {
	dir, top := os.Getenv("ZZ_DIR"), os.Getenv("ZZ_TOP")
	if dir == "" {
		t.Skip()
	}
	s := zzSet(t, dir)
	verbose := os.Getenv("ZZ_V") != ""
	// every file builds wherever its smallest size fits
	for _, name := range s.names {
		if !strings.HasPrefix(name, top) {
			continue
		}
		f := s.files[name]
		least := f.MinSize()
		bad := 0
		for _, v := range builtInViewports() {
			box, ok := layout.FloorBox(v)
			if !ok || box.W < least.W || box.H < least.H {
				continue
			}
			fl, err := f.Resolve(v, nil)
			if err == nil {
				_, err = layout.Build(fl)
			}
			if err != nil {
				if bad < 3 {
					fmt.Printf("BUILD %s at %dx%d: %v\n", name, v.Size.W, v.Size.H, err)
				}
				bad++
			}
		}
		fmt.Printf("file %s: least floor %v pane %v; %d sweep panes fail\n", name, least, paneOf(least), bad)
	}
	for _, d := range strings.Split(os.Getenv("ZZ_DRAWN"), ";") {
		f := strings.Fields(d)
		if len(f) < 2 {
			continue
		}
		v := layout.Full(zzAtoi(t, f[0]), zzAtoi(t, f[1]))
		today, _ := layout.Compute(v, nil, layout.FloorSeed(0))
		got, ok := s.scene(top, v, nil)
		if !ok {
			fmt.Printf("DRAWN %v: unbuilt\n", v.Size)
			continue
		}
		diffs := layout.Differences(today, got)
		fmt.Printf("DRAWN %v: %d differences\n", v.Size, len(diffs))
		for i, df := range diffs {
			if i >= 6 {
				break
			}
			fmt.Printf("    %s: want %s got %s\n", df.Part, zzCut(df.Want), zzCut(df.Got))
		}
	}
	panes := layouttest.ShortPanes()
	if os.Getenv("ZZ_FULL") != "" {
		panes = layouttest.FullPanes()
	}
	var n, unbuilt, count, zonesOK, laneOK, ident, furn, cols, rows int
	kinds := map[string]int{}
	type cell struct{ count, lane, zones byte; kind string }
	grid := map[[2]int]cell{}
	for _, v := range panes {
		today, ok := layout.Compute(v, nil, layout.FloorSeed(0))
		if !ok {
			continue
		}
		n++
		got, ok := s.scene(top, v, nil)
		if !ok {
			unbuilt++
			fmt.Printf("UNBUILT %v %v\n", v.Size, v.Insets)
			continue
		}
		tc, tr := zzDeskGrid(today)
		gc, gr := zzDeskGrid(got)
		if tc == gc {
			cols++
		}
		if tr == gr {
			rows++
		}
		same := len(today.HomeDesks) == len(got.HomeDesks)
		if same {
			count++
		}
		zd := zzZoneDiff(today, got)
		if len(zd) == 0 {
			zonesOK++
		}
		if today.Lane == got.Lane {
			laneOK++
		}
		diffs := layout.Differences(today, got)
		kind, fo := firstPart(diffs)
		switch {
		case len(diffs) == 0:
			ident++
			kind = "IDENTICAL"
		case fo:
			furn++
			kind = "furniture"
		}
		kinds[kind]++
		c := cell{'.', '.', '.', kind}
		if !same {
			c.count = 'X'
		}
		if today.Lane != got.Lane {
			c.lane = 'L'
		}
		if len(zd) > 0 {
			c.zones = 'z'
		}
		if v.Insets == (layout.Insets{}) {
			grid[[2]int{v.Size.W, v.Size.H}] = c
		}
		mark := " "
		if !same {
			mark = "D"
		}
		if verbose || !same {
			fmt.Printf("%s %3dx%-3d ins%d desks %2d/%2d (%dx%d / %dx%d) first %-12s zones %v\n", mark, v.Size.W, v.Size.H, v.Insets.Top, len(today.HomeDesks), len(got.HomeDesks), tc, tr, gc, gr, kind, zd)
		}
	}
	var ws, hs []int
	for k := range grid {
		if !slices.Contains(ws, k[0]) {
			ws = append(ws, k[0])
		}
		if !slices.Contains(hs, k[1]) {
			hs = append(hs, k[1])
		}
	}
	slices.Sort(ws)
	slices.Sort(hs)
	abbrev := map[string]byte{"IDENTICAL": '=', "furniture": 'f', "Lane": 'L', "desk count": 'N', "desk": 'd', "lamp": 'l', "wander zone": 'w', "wall piece": 'p', "wall piece count": 'P', "lamp count": 'm'}
	for _, what := range []string{"count", "lane", "zones", "first"} {
		fmt.Printf("%-6s", what)
		for _, w := range ws {
			fmt.Printf("%c", "0123456789"[w/100])
		}
		fmt.Println()
		fmt.Printf("%-6s", "")
		for _, w := range ws {
			fmt.Printf("%c", "0123456789"[w/10%10])
		}
		fmt.Println()
		for _, h := range hs {
			fmt.Printf("%5d ", h)
			for _, w := range ws {
				c, ok := grid[[2]int{w, h}]
				if !ok {
					fmt.Print(" ")
					continue
				}
				switch what {
				case "count":
					fmt.Printf("%c", c.count)
				case "lane":
					fmt.Printf("%c", c.lane)
				case "zones":
					fmt.Printf("%c", c.zones)
				default:
					b, ok := abbrev[c.kind]
					if !ok {
						b = '?'
					}
					fmt.Printf("%c", b)
				}
			}
			fmt.Println()
		}
	}
	ks := make([]string, 0, len(kinds))
	for k := range kinds {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	fmt.Printf("SUMMARY panes %d unbuilt %d deskcount %d (cols %d rows %d) zones %d lane %d identical %d furniture %d\n", n, unbuilt, count, cols, rows, zonesOK, laneOK, ident, furn)
	for _, k := range ks {
		fmt.Printf("   %-14s %d\n", k, kinds[k])
	}
}

func zzCut(s string) string {
	if len(s) > 140 {
		return s[:140] + "..."
	}
	return s
}

// ZZ_DIR=dir ZZ_TOP=name ZZ_SHOW="w h" prints the differences and the masks.
func TestZZShow(t *testing.T) {
	dir, top, show := os.Getenv("ZZ_DIR"), os.Getenv("ZZ_TOP"), os.Getenv("ZZ_SHOW")
	if show == "" {
		t.Skip()
	}
	s := zzSet(t, dir)
	f := strings.Fields(show)
	v := layout.Full(zzAtoi(t, f[0]), zzAtoi(t, f[1]))
	today, _ := layout.Compute(v, nil, layout.FloorSeed(0))
	got, ok := s.scene(top, v, nil)
	if !ok {
		t.Fatal("unbuilt")
	}
	// which drawing?
	for name := top; name != ""; name = s.files[name].Fallback {
		if _, ok := built(s.files[name], v, nil); ok {
			fmt.Printf("drawn by %s\n", name)
			break
		}
	}
	for i, df := range layout.Differences(today, got) {
		if i >= 40 {
			break
		}
		fmt.Printf("  %s: want %s got %s\n", df.Part, zzCut(df.Want), zzCut(df.Got))
	}
	if os.Getenv("ZZ_MASK") == "" {
		return
	}
	box, _ := layout.FloorBox(v)
	for y := box.Y - 4; y < box.Bottom(); y++ {
		var a, b strings.Builder
		for x := box.X; x < box.Right(); x++ {
			a.WriteByte(zzCell(today, x, y))
			b.WriteByte(zzCell(got, x, y))
		}
		fmt.Printf("%3d %s | %s\n", y-box.Y, a.String(), b.String())
	}
}

func zzCell(s *layout.Scene, x, y int) byte {
	for _, d := range s.HomeDesks {
		if x >= d.At.X && x < d.At.X+14 && y >= d.At.Y && y < d.At.Y+8 {
			return 'D'
		}
	}
	if s.Walkable != nil && !s.Walkable.Walkable(x, y) {
		return '#'
	}
	return '.'
}

var _ = errors.New

func TestZZRooms(t *testing.T) {
	if os.Getenv("ZZ_ROOMS") == "" {
		t.Skip()
	}
	ws := []int{55, 62, 69, 74, 75, 76, 83, 97, 104, 108, 111, 125, 128, 129, 132, 139, 178, 226}
	fmt.Printf("   h usable:")
	for _, w := range ws {
		fmt.Printf("%5d", w)
	}
	fmt.Println()
	for h := 84; h <= 126; h++ {
		box, _ := layout.FloorBox(layout.Full(100, h))
		fmt.Printf("%4d %4d  :", h, box.H)
		for _, w := range ws {
			s, _ := layout.Compute(layout.Full(w, h), nil, layout.FloorSeed(0))
			fmt.Printf("%5d", s.MeetingRooms[0].Bounds.H)
		}
		fmt.Println()
	}
}

// ZZ_WP="w h;w h" prints each pane's waypoints west (W) or east (E) of the divider, in order.
func TestZZWaypoints(t *testing.T) {
	spec := os.Getenv("ZZ_WP")
	if spec == "" {
		t.Skip()
	}
	for _, one := range strings.Split(spec, ";") {
		f := strings.Fields(one)
		if len(f) < 2 {
			continue
		}
		v := layout.Full(zzAtoi(t, f[0]), zzAtoi(t, f[1]))
		s, _ := layout.Compute(v, nil, layout.FloorSeed(0))
		box, _ := layout.FloorBox(v)
		L := box.W * 28 / 100
		var seq []string
		last := ""
		for _, w := range s.Waypoints {
			side := "E"
			if w.Pos.X < box.X+L {
				side = "W"
			}
			name := pieceNameOf(w)
			if name+side != last {
				seq = append(seq, side+":"+name)
				last = name + side
			}
		}
		fmt.Printf("%dx%d: %s\n", v.Size.W, v.Size.H, strings.Join(seq, " "))
	}
}

func pieceNameOf(w layout.Waypoint) string {
	if w.Piece == nil {
		return "-"
	}
	return w.Piece.Name
}

// ZZ_PIECES="w h;..." compares the pieces by name, today's against the chain's.
func TestZZPieces(t *testing.T) {
	spec := os.Getenv("ZZ_PIECES")
	if spec == "" {
		t.Skip()
	}
	s := zzSet(t, os.Getenv("ZZ_DIR"))
	for _, one := range strings.Split(spec, ";") {
		f := strings.Fields(one)
		if len(f) < 2 {
			continue
		}
		v := layout.Full(zzAtoi(t, f[0]), zzAtoi(t, f[1]))
		today, _ := layout.Compute(v, nil, layout.FloorSeed(0))
		got, ok := s.scene(os.Getenv("ZZ_TOP"), v, nil)
		if !ok {
			fmt.Printf("%v unbuilt\n", v.Size)
			continue
		}
		count := func(sc *layout.Scene) map[string]int {
			m := map[string]int{}
			for _, fx := range sc.Fixtures() {
				m[fixtureName(fx)]++
			}
			return m
		}
		a, b := count(today), count(got)
		var diffs []string
		for k := range a {
			if a[k] != b[k] {
				diffs = append(diffs, fmt.Sprintf("%s %d/%d", k, a[k], b[k]))
			}
		}
		for k := range b {
			if _, ok := a[k]; !ok {
				diffs = append(diffs, fmt.Sprintf("%s 0/%d", k, b[k]))
			}
		}
		slices.Sort(diffs)
		fmt.Printf("%dx%d: %s\n", v.Size.W, v.Size.H, strings.Join(diffs, ", "))
	}
}

func fixtureName(f layout.Fixture) string {
	if f.Furniture != "" {
		return f.Furniture
	}
	return fmt.Sprint(f.Kind)
}

// ZZ_DENSE=step: every width 55..320, every step-th height 45..220: does the
// chain give an office wherever today's does, and which drawing fails to build
// at a pane at or over its least size?
func TestZZDense(t *testing.T) {
	step := os.Getenv("ZZ_DENSE")
	if step == "" {
		t.Skip()
	}
	st := zzAtoi(t, step)
	s := zzSet(t, os.Getenv("ZZ_DIR"))
	top := os.Getenv("ZZ_TOP")
	unbuilt, fails, n, same := 0, 0, 0, 0
	for w := 55; w <= 320; w++ {
		for h := 45; h <= 220; h += st {
			v := layout.Full(w, h)
			today, ok := layout.Compute(v, nil, layout.FloorSeed(0))
			if !ok {
				continue
			}
			n++
			got, ok := s.scene(top, v, nil)
			if !ok {
				unbuilt++
				if unbuilt < 10 {
					fmt.Printf("UNBUILT %dx%d\n", w, h)
				}
				continue
			}
			if len(got.HomeDesks) == len(today.HomeDesks) {
				same++
			} else if os.Getenv("ZZ_MISS") != "" {
				tc, tr := zzDeskGrid(today)
				gc, gr := zzDeskGrid(got)
				fmt.Printf("MISS %d %d %d %d %d %d\n", w, h, tc, tr, gc, gr)
			}
			box, _ := layout.FloorBox(v)
			for name := top; name != ""; name = s.files[name].Fallback {
				f := s.files[name]
				least := f.MinSize()
				if box.W < least.W || box.H < least.H {
					continue
				}
				if _, ok := built(f, v, nil); !ok {
					fails++
					if os.Getenv("ZZ_ALL") != "" || fails < 20 {
						fmt.Printf("FAILS %s at %dx%d\n", name, w, h)
					}
				}
				break
			}
		}
	}
	fmt.Printf("DENSE panes %d unbuilt %d first-fitting fails %d same desk count %d\n", n, unbuilt, fails, same)
}

func TestZZMeasure(t *testing.T) {
	if os.Getenv("ZZ_MEASURE") == "" {
		t.Skip()
	}
	c := Measure("office-standard", []int{0}, layouttest.ShortPanes())
	fmt.Printf("%+v\n", c)
	fmt.Println(Markdown([]Closeness{c}, "Floor 0, the short sweep (layouttest.ShortPanes)."))
	if os.Getenv("ZZ_FULLM") != "" {
		c := Measure("office-standard", []int{0}, layouttest.FullPanes())
		fmt.Println(Markdown([]Closeness{c}, "Floor 0, the full sweep (layouttest.FullPanes)."))
	}
}
```

## Appendix B: the drawing script

Three files in one directory, run with `REPO=/path/to/the/repository python3 -I build.py OUTDIR chain` (the chain module below saved as `chain.py`). `build.py` writes any floor it lacks into `gen/` with `layoutgen --px`. Its floor-0 specifics are `PCT`, `FLOOR` and, in `extras`, the heights and the pieces added with `from`; the chain module's are the levels, their cuts and weights, and what each width borrows from a wider floor. Run from scratch (an empty `gen/`), it writes the 25 committed drawings byte for byte.

### B.1 mk.py: split a written floor into two panels and write the marks

```python
"""Turn a generated floor-0 layout into a two-panel drawing with stretch marks.

make(gen, out, name, spec) reads gen (one panel 'floor', written by Write),
splits it at L = floor(W * pct / 100) into panels 'west' (columns 0..L-1) and
'east' (L..W-1: the divider, then the band), and writes out with the marks the
spec gives. Marks default to '='.

spec keys:
  pct: the west panel's percent (28)
  fallback: a layout name or None
  west_cols / east_cols / west_rows / east_rows: {index: mark}
  east_col_tile / east_row_tile: (start, length, [cut lengths]) in east coords
  drop: list of (char or None, panel or None, predicate(col,row)->bool) for @place lines
  add: list of (char, panel, col, row) extra @place lines
  from: {char: "WxH"}
  desks: 'pods' | 'written' | 'drawn'
  comment: list of header lines
"""
import re


def parse(path):
    lines = open(path).read().split('\n')
    f = {'legend': [], 'walls': [], 'cols': None, 'layers': [], 'places': [], 'name': None}
    i = 0
    mode = None
    while i < len(lines):
        ln = lines[i]
        if ln.startswith('@layout'):
            f['name'] = ln.split()[1]
        elif ln.startswith('@wall'):
            f['walls'].append(ln)
        elif ln.startswith('@legend'):
            mode = 'legend'
        elif ln.startswith('@panel'):
            mode = None
        elif ln.startswith('@cols'):
            f['cols'] = ln.split(None, 1)[1].strip()
        elif ln.startswith('@layer'):
            kind = ln.split()[1]
            layer = {'kind': kind, 'marks': [], 'rows': []}
            f['layers'].append(layer)
            mode = 'grid'
        elif ln.startswith('@place'):
            _, c, col, row = ln.split()
            f['places'].append([c, int(col), int(row)])
            mode = None
        elif ln.startswith('@'):
            mode = None
        elif mode == 'legend' and ln.strip() and not ln.lstrip().startswith('#'):
            f['legend'].append(ln.strip())
        elif mode == 'grid' and len(ln) > 3 and ln[1:3] == '  ':
            f['layers'][-1]['marks'].append(ln[0])
            f['layers'][-1]['rows'].append(ln[3:])
        elif mode == 'grid':
            mode = None
        i += 1
    return f


def tile_marks(n, start, length, cuts, marks):
    for k in range(length):
        marks[start + k] = 'T' if (k + 1) in cuts else 't'


def mark_string(n, overrides, tile):
    marks = ['='] * n
    for k, m in overrides.items():
        marks[k] = m
    if tile:
        tile_marks(n, tile[0], tile[1], set(tile[2]), marks)
    return ''.join(marks)


def make(gen, out, name, spec):
    f = parse(gen)
    W = len(f['cols'])
    H = len(f['layers'][0]['rows'])
    pct = spec.get('pct', 28)
    L = W * pct // 100
    panels = {
        'west': (0, L),
        'east': (L, W),
    }
    cols = {
        'west': mark_string(L, spec.get('west_cols', {}), None),
        'east': mark_string(W - L, spec.get('east_cols', {}), spec.get('east_col_tile')),
    }
    rows = {
        'west': mark_string(H, spec.get('west_rows', {}), None),
        'east': mark_string(H, spec.get('east_rows', {}), spec.get('east_row_tile')),
    }
    # places by panel; under numbered pieces each non-desk place carries its number
    deskc = {ln.split()[0] for ln in f['legend'] if ln.split(None, 1)[1].startswith('desk ')}
    numbered = spec.get('numbered')
    nums, k = [], 0
    for c, col, row in f['places']:
        if c in deskc:
            nums.append(None)
        else:
            k += 1
            nums.append(100 * k)
    places = {'west': [], 'east': []}
    for (c, col, row), num in zip(f['places'], nums):
        p = 'west' if col < L else 'east'
        lc = col - panels[p][0]
        drop = False
        for dc, dp, pred in spec.get('drop', []):
            if (dc is None or dc == c) and (dp is None or dp == p) and pred(lc, row):
                drop = True
        if not drop:
            places[p].append((c, lc, row, num))
    for c, p, col, row, num in spec.get('add', []):
        places[p].append((c, col, row, num))
    # layers by panel, skipping all-floor ones (but keep one regions layer)
    layers = {'west': [], 'east': []}
    for p, (x0, x1) in panels.items():
        for k, layer in enumerate(f['layers']):
            cells = [r[x0:x1] for r in layer['rows']]
            if k > 0 and all(set(r) <= {'.'} for r in cells):
                continue
            layers[p].append((layer['kind'], cells))
    # finishes added for larger floors: one regions layer more in their panel
    for p in panels:
        rects = [r for r in spec.get('extra_finish', []) if r[1] == p]
        if rects:
            w = panels[p][1] - panels[p][0]
            grid = [['.'] * w for _ in range(H)]
            for c, _, x0, x1, y0, y1 in rects:
                for y in range(y0, y1 + 1):
                    for x in range(x0, x1 + 1):
                        grid[y][x] = c
            layers[p].append(('regions', [''.join(r) for r in grid]))
    # used characters
    used = set()
    for p in panels:
        for kind, cells in layers[p]:
            for r in cells:
                used.update(r)
        for c, *_ in places[p]:
            used.add(c)
    legend = []
    froms = spec.get('from', {})
    for ln in f['legend']:
        c, meaning = ln.split(None, 1)
        if c not in used and not meaning.startswith(('floor', 'blocked')) and c not in dict(spec.get('extra_legend', [])):
            continue
        if c in froms:
            meaning += ' from ' + froms[c]
        meaning += spec.get('suffix', {}).get(c, '')
        legend.append(f'  {c}  {meaning}')
    for c, meaning in spec.get('extra_legend', []):
        legend.append(f'  {c}  {meaning}')
    o = []
    for c in spec.get('comment', []):
        o.append('# ' + c if c else '#')
    o.append('')
    o.append(f'@layout {name}')
    if spec.get('fallback'):
        o.append(f"@fallback {spec['fallback']}")
    o.append('@lane lane' + (f" {spec['lane_share']}%" if spec.get('lane_share') else ''))
    if numbered:
        o.append('@pieces numbered')
    o.append('@apron')
    o.append(f"@desks {spec.get('desks', 'pods')}")
    o.extend(f['walls'])
    o.append('')
    o.append('@legend')
    o.extend(legend)
    o.append('')
    o.append(f"@frame columns west:{pct}% east:1")
    for p in spec.get('panel_order', ('east', 'west')):
        o.append('')
        o.append(f'@panel {p}')
        o.append(f'@cols  {cols[p]}')
        for kind, cells in layers[p]:
            o.append(f'@layer {kind}')
            for m, r in zip(rows[p], cells):
                o.append(f'{m}  {r}')
        inlayer = set(map(tuple, spec.get('desk_layer', []))) if p == 'east' else set()
        deskchars = {ln.split()[0] for ln in f['legend'] if ln.split(None, 1)[1].startswith('desk ')}
        rest = []
        grid = None
        for c, col, row, num in places[p]:
            if (col, row) in inlayer and c in deskchars:
                if grid is None:
                    grid = [['.'] * len(cols[p]) for _ in range(H)]
                grid[row][col] = c
            elif c in deskchars:
                o.append(f'@place {c} {col} {row}')
            else:
                rest.append((c, col, row, num))
        if grid is not None:
            o.append('@layer furniture')
            for m, r in zip(rows[p], grid):
                o.append(f"{m}  {''.join(r)}")
        for c, col, row, num in rest:
            o.append(f'@place {c} {col} {row}' + (f' {num}' if numbered else ''))
    text = '\n'.join(o) + '\n'
    open(out, 'w').write(text)
    return {'W': W, 'H': H, 'L': L, 'bytes': len(text), 'lines': text.count('\n')}
```

### B.2 build.py: the marks for each drawing, from what its pieces stand from

```python
"""Build a chain of office drawings from today's floors.

usage: python3 -I build.py OUTDIR CHAINMODULE
CHAINMODULE (a .py file beside this one) defines DRAWINGS: dicts with name, w, h
(pixels), coltile, rowtile, cuts (row cuts), colcuts, meeting_only, ww/ww1
(the west panel's stretch weights), borrow, comment. Today's floors are written
into gen/ by cmd/layoutgen --px; REPO (environment) is the repository's root.
Floor-0 specifics to change for another variant: PCT, FLOOR, and the heights
and pieces in extras().
"""
import os
import subprocess
import sys

S = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, S)
import mk  # noqa: E402

REPO = os.environ.get('REPO', '.')  # the repository's root
PCT = 28  # the variant's left column, percent of the width (4A notes 3.1)
FLOOR = 0  # the floor of today's office the variant is
GEN = os.path.join(S, os.environ.get('GEN', 'gen'))  # today's floors, written by layoutgen


def gen(drawings, gdir):
    """Write today's floor at each drawing's pane into gdir with cmd/layoutgen --px."""
    os.makedirs(gdir, exist_ok=True)
    for d in drawings:
        out = f"{gdir}/g-{d['w']}x{d['h']}.layout"
        if os.path.exists(out):
            continue
        r = subprocess.run(['go', 'run', './cmd/layoutgen', '--floor', str(FLOOR), '--px', f"{d['w']}x{d['h']}", out],
                           cwd=REPO, capture_output=True, text=True)
        if r.returncode != 0:
            raise SystemExit(r.stderr)


def legend_of(f):
    out = {}
    for ln in f['legend']:
        c, meaning = ln.split(None, 1)
        out[c] = meaning
    return out


def analyse(path):
    f = mk.parse(path)
    W = len(f['cols'])
    H = len(f['layers'][0]['rows'])
    L = W * PCT // 100
    leg = legend_of(f)
    desks = [(c, x, y) for c, x, y in f['places'] if leg[c].startswith('desk ')]
    pieces = [(c, x, y) for c, x, y in f['places'] if not leg[c].startswith('desk ')]
    # band: the desks region's columns and rows, from the layer that draws 'region desks'
    dchar = [c for c, m in leg.items() if m.startswith('region desks')][0]
    lane = [c for c, m in leg.items() if m.startswith('region lane')][0]
    band_rows = []
    lane_rows = []
    for layer in f['layers']:
        for r, row in enumerate(layer['rows']):
            if dchar in row:
                band_rows.append(r)
            if lane in row:
                lane_rows.append(r)
    return dict(f=f, W=W, H=H, L=L, leg=leg, desks=desks, pieces=pieces,
                band0=min(band_rows), band1=max(band_rows) + 1, lane0=min(lane_rows))


def cells_of(f, leg, kinds):
    """(char, col, row) of every cell in regions layers whose meaning starts with one of kinds."""
    out = []
    for layer in f['layers']:
        for r, row in enumerate(layer['rows']):
            for c0, ch in enumerate(row):
                if ch != '.' and leg.get(ch, '').startswith(kinds):
                    out.append((ch, c0, r))
    return out


def spec_for(d, a):
    W, H, L = a['W'], a['H'], a['L']
    f, leg = a['f'], a['leg']
    bandW = W - L - 1
    east = {}
    erows = {}
    warn = []
    drop = []
    col_tile = row_tile = None
    if d.get('coltile'):
        r = 1
        at = bandW - 52 - r            # band offset of the tile's first column
        e0 = at + 1                    # east column
        ts = sorted({x - (L + 1) - at for c, x, y in a['desks'] if at <= x - (L + 1) < at + 52})
        cuts = d.get('colcuts') or [t + 14 - r for t in ts if t + 14 - r < 52]
        col_tile = (e0, 52, cuts)
        if not d.get('rowtile') and d['h'] < 57:
            d['_desk_layer'] = [(x - L, y) for c, x, y in a['desks'] if lo_hi(L, at)[0] <= x < lo_hi(L, at)[1]]
        east[e0 + 52] = '1'
        lo, hi = L + 1 + at, L + 1 + at + 52  # file columns of the tile
        for c, x, y in a['pieces']:
            if lo <= x < hi:
                warn.append(f'piece {c} {leg[c]} at {x},{y} in the column tile')
        for ch, x, y in cells_of(f, leg, ('finish', 'blocked')):
            if lo <= x < hi and not leg[ch].startswith('finish runner'):
                warn.append(f'cell {ch} {leg[ch]} at {x},{y} in the column tile')
                break
        d['_ct'] = (at, ts, cuts)
    else:
        east[east_stretch(d, a, extras(d, a)[:2]) + 1] = '1'
    if d.get('rowtile'):
        band1 = a['band1']                  # file row past the band
        b = band1 - 36 - 1                  # file row of the tile's first row
        ts = sorted({y - b for c, x, y in a['desks'] if b <= y < b + 36})
        cuts = d.get('cuts') or [t + 7 for t in ts if t + 7 < 36]
        row_tile = (b, 36, cuts)
        erows[b + 36] = '1'
        for c, x, y in a['pieces']:
            if x >= L and b <= y < b + 36:
                warn.append(f'piece {c} {leg[c]} at {x},{y} in the row tile')
        for ch, x, y in cells_of(f, leg, ('finish', 'blocked', 'region window')):
            if x >= L and b <= y < b + 36 and not leg[ch].startswith('finish runner'):
                warn.append(f'cell {ch} {leg[ch]} at {x},{y} in the row tile')
                break
        d['_rt'] = (b, ts, cuts)
    else:
        erows[a['band1'] - 1] = '1'
    extra_legend, add, finishes = extras(d, a)
    west = d.get('west_cols') or west_stretch(a, extra_legend, add, finishes)
    wrows = d.get('west_rows') or west_rows(d, a, extra_legend, add)
    suffix = {}
    if d['w'] == 106:
        for c, x, y in a['f']['places']:
            if name_of(a, c) == 'coat_rack':
                suffix[c] = ' until 108x0'
    return dict(pct=PCT, east_cols=east, east_col_tile=col_tile, east_rows=erows, east_row_tile=row_tile,
                west_cols=west, west_rows=wrows, drop=drop, warn=warn, desks='written',
                fallback=d.get('fallback'), extra_legend=extra_legend, add=add,
                extra_finish=finishes, suffix=suffix, numbered=True, lane_share=10,
                desk_layer=d.get('_desk_layer', []))


def lo_hi(L, at):
    return L + 1 + at, L + 1 + at + 52


def name_of(a, c):
    return a['leg'][c].split()[0]


def east_stretch(d, a, ex=((), ())):
    """The band offset of the east panel's stretch column in a drawing whose pods
    don't tile across: east of every piece that stands from the band's west edge,
    west of those that stand from the floor's east edge (the printer, a plant in
    the lane by the east wall)."""
    L, W = a['L'], a['W']
    bandW = W - L - 1
    west_of, east_of = [], []
    for c, x, y in a['f']['places']:
        if x <= L:
            continue
        off = x - L - 1
        n = name_of(a, c)
        if n == 'printer' or (n.startswith('plant') and y >= a['lane0'] and bandW - off <= 12):
            east_of.append(off)
        else:
            west_of.append(off)
    xleg = dict(ex[0])
    for c, panel, col, y, *_ in ex[1]:
        if panel == 'east':
            n = xleg[c].split()[0]
            (east_of if n == 'printer' else west_of).append(col - 1)
    s = max(west_of) + 1
    if east_of and s > min(east_of):
        d.setdefault('_notes', []).append(f'east stretch {s} past an east piece at {min(east_of)}')
    return min(s, bandW - 1)


def finish_cols(a, x0, x1):
    """Columns of the west panel's finishes (rugs, mats), as (first, last) runs."""
    out = []
    f, leg = a['f'], a['leg']
    seen = {}
    for layer in f['layers']:
        for r, row in enumerate(layer['rows']):
            for x in range(x0, x1):
                ch = row[x]
                if ch != '.' and leg.get(ch, '').startswith('finish') and 'runner' not in leg[ch]:
                    b = seen.setdefault(ch, [x, x])
                    b[0], b[1] = min(b[0], x), max(b[1], x)
    return list(seen.values())


def west_stretch(a, extra_legend=(), add=(), finishes=()):
    """Stretch columns A and B of the west panel: A east of the pieces that
    stand from the west wall (bin, shelf, screen), B west of those that stand
    from the divider (cooler, coat rack); between them the room's middle (trio,
    counter, island, rugs) moves by half of what the column gains."""
    L = a['L']
    westp, eastp, midp = [], [], []
    xleg = dict(extra_legend)
    placed = [(c, x, y, name_of(a, c)) for c, x, y in a['f']['places'] if x < L]
    placed += [(c, x, y, xleg[c].split()[0]) for c, panel, x, y, *_ in add if panel == 'west']
    for c, x, y, n in placed:
        if n in ('trash_bin', 'snack_shelf', 'meeting_screen'):
            westp.append(x)
        elif n in ('water_cooler', 'coat_rack'):
            eastp.append(x)
        else:
            midp.append(x)
    rugs = finish_cols(a, 0, L) + [[x0, x1] for c, panel, x0, x1, y0, y1 in finishes if panel == 'west']
    A = max(westp) + 1 if westp else min(5, L // 3)
    for r0, r1 in rugs:
        if r0 <= A <= r1:
            A = r0 - 1
    B = min(eastp) - 1 if eastp else L - 8
    lo = max([A + 1] + [x + 1 for x in midp if x > A] + [r1 + 1 for r0, r1 in rugs])
    if B < lo:
        B = lo
    B = min(B, L - 1)
    if B <= A:
        B = A + 1
    return {A: '1', B: '1'}


def west_rows(d, a, extra_legend=(), add=()):
    """Stretch rows of the west panel: two in the meeting room (between the
    north sofa and the table, between the table and the south sofa), weights 1
    and 1, and one in the pantry, weight 2, above what stands from the foot; so
    the room takes ceil(extra/2), floor(usable/2) where usable was drawn odd. A
    drawing whose room gives rows to the pantry has no pantry stretch: the room
    takes all."""
    f, leg = a['f'], a['leg']
    pchar = [c for c, m in leg.items() if m.startswith('region pantry')][0]
    prow = min(r for r, row in enumerate(f['layers'][0]['rows']) if pchar in row)
    lane0 = a['lane0']
    L = a['L']
    xleg = dict(extra_legend)
    allp = [(c, x, y, name_of(a, c)) for c, x, y in f['places'] if x < L]
    allp += [(c, x, y, xleg[c].split()[0]) for c, panel, x, y, *_ in add if panel == 'west']
    sofas = sorted(y for c, x, y, n in allp if n == 'meeting_sofa')
    table = [y for c, x, y, n in allp if n == 'meeting_table']
    rows = {}
    if len(sofas) == 2 and table:
        yn, ys, yt = sofas[0], sofas[1], table[0]
        m1, m2, pw = d.get('ww', (1, 1, 2))
        rows[(yn + yt) // 2] = str(m1)
        rows[(yt + ys + 1) // 2] = str(m2)
    else:
        m, pw = d.get('ww1', (1, 1))
        rows[(4 + prow - 1) // 2] = str(m)
    pw = str(pw)
    if not d.get('meeting_only'):
        foot = [y for c, x, y, n in allp if y >= prow and
                n in ('pantry_counter', 'pantry_counter_small', 'trash_bin', 'kitchen_island')]
        p = (min(foot) if foot else lane0) - 1
        top = [y for c, x, y in f['places'] if x < L and y >= prow and name_of(a, c) in ('water_cooler',)]
        p = max(p, max(top) + 1 if top else prow)
        rows[min(p, lane0 - 1)] = pw
    return rows


EXTRA_CHARS = '!$%&*+?^~/:;<>|'


def extras(d, a):
    """Pieces today's office shows on a larger floor in the drawing's range,
    placed with from where they stand from an edge."""
    L, W, H = a['L'], a['W'], a['H']
    bandW = W - L - 1
    names = {name_of(a, c) for c, x, y in a['f']['places']}
    legend, add, finishes = [], [], []
    chars = iter(EXTRA_CHARS)
    def put(meaning, panel, col, row):
        names.add(meaning.split()[0])
        c = next(chars)
        legend.append((c, meaning))
        add.append((c, panel, col, row))
    def lay(meaning, panel, x0, x1, y0, y1):
        c = next(chars)
        legend.append((c, meaning))
        finishes.append((c, panel, x0, x1, y0, y1))
    pchar = [c for c, m in a['leg'].items() if m.startswith('region pantry')][0]
    prow = min(r for r, row in enumerate(a['f']['layers'][0]['rows']) if pchar in row)
    wide = d.get('coltile')
    if d['h'] in (115, 121):
        put('vending_machine from 0x100', 'east', 1 + 6, H - 8)
        if not wide:
            put('printer from 57x90', 'east', 1 + bandW - 10, H - 5)
    if wide and d['h'] in (65, 89, 115, 121, 166):
        if 'coat_rack' not in names:
            put('coat_rack from 140x0', 'west', L - 7, {65: 7, 89: 7, 115: 16, 121: 17, 166: 25}[d['h']])
        if 'trash_bin' not in names:
            put('trash_bin from 140x0', 'west', 1, H - 14)
        if 'kitchen_island' not in names and d['h'] >= 89:
            put('kitchen_island from 150x0', 'west', L // 2, H - {89: 27, 115: 28, 121: 29, 166: 36}[d['h']])
    if d['h'] in (57, 65):
        if 'water_cooler' not in names:
            put('water_cooler from 0x51', 'west', L - 7, prow + 6)
        if 'trash_bin' not in names:
            put('trash_bin from 140x41' if wide else 'trash_bin from 0x41', 'west', 1 if wide else 3, H - 14)
        if 'meeting_screen' not in names:
            put('meeting_screen optional 2 wall from 58x49', 'west', 1, 0)
    for w2, wanted, frm in d.get('borrow', []):
        if not os.path.exists(f"{GEN}/g-{w2}x{d['h']}.layout"):
            gen([dict(w=w2, h=d['h'])], GEN)
        b = analyse(f"{GEN}/g-{w2}x{d['h']}.layout")
        L2 = b['L']
        for m in wanted:
            if not m.startswith('finish '):
                continue
            fc = [c for c, mm in b['leg'].items() if mm == m]
            box = None
            for layer in b['f']['layers']:
                for r, row in enumerate(layer['rows']):
                    for x, ch in enumerate(row):
                        if fc and ch == fc[0]:
                            box = [x, x, r, r] if box is None else [min(box[0], x), max(box[1], x), min(box[2], r), max(box[3], r)]
            if box is None:
                continue
            if box[0] > L2:
                lay(m + ' from ' + frm, 'east', box[0] - L2, box[1] - L2, box[2], box[3])
            else:
                dx = L // 2 - L2 // 2
                lay(m + ' from ' + frm, 'west', box[0] + dx, box[1] + dx, box[2], box[3])
        for c, x, y in b['f']['places']:
            if name_of(b, c) not in wanted:
                continue
            if x > L2:
                put(b['leg'][c] + ' from ' + frm, 'east', x - L2 - 1 + 1, y)
            elif name_of(b, c) in ('coat_rack', 'pantry_counter_small', 'water_cooler'):
                put(b['leg'][c] + ' from ' + frm, 'west', max(0, x - L2 + L), y)
            else:
                put(b['leg'][c] + ' from ' + frm, 'west', x - L2 // 2 + L // 2, y)
    if 'lounge_couch' in names and 'fish_tank' not in names and d['w'] >= 106:
        couch = [x for c, x, y in a['f']['places'] if name_of(a, c) == 'lounge_couch']
        if couch:
            put('fish_tank from 113x0', 'east', couch[0] - L + 23, 3)
    return legend, number(d, a, legend, add), finishes


def ref_order(d):
    """Today's piece order on a floor where the drawing's added pieces stand."""
    w = 160 if d.get('coltile') else d['w'] + 16
    h = 160 if d['h'] >= 89 else 85
    path = f"{GEN}/g-{w}x{h}.layout"
    if not os.path.exists(path):
        gen([dict(w=w, h=h)], GEN)
    b = analyse(path)
    return [name_of(b, c) for c, x, y in b['f']['places'] if name_of(b, c) != 'desk']


def number(d, a, legend, add):
    """Numbers for added pieces under @pieces numbered: today's pieces are
    numbered 100, 200, ... as written; an added piece goes right after the
    piece that comes before it in today's order on a larger floor."""
    have = [name_of(a, c) for c, x, y in a['f']['places'] if name_of(a, c) != 'desk']
    num_of = {}
    for i, n in enumerate(have):
        num_of[n] = 100 * (i + 1)
    order = ref_order(d)
    xleg = dict(legend)
    used = {}
    out = []
    for c, panel, col, row in add:
        n = xleg[c].split()[0]
        base = 100 * (len(have) + 1)
        if n in order:
            base = 0
            for prev in reversed(order[:order.index(n)]):
                if prev in num_of:
                    base = num_of[prev]
                    break
        used[base] = used.get(base, 0) + 1
        out.append((c, panel, col, row, base + used[base]))
    return out


def build(drawings, outdir):
    gdir = GEN
    gen(drawings, gdir)
    os.makedirs(outdir, exist_ok=True)
    for p in os.listdir(outdir):
        if p.endswith('.layout'):
            os.remove(os.path.join(outdir, p))
    for i, d in enumerate(drawings):
        d['fallback'] = drawings[i + 1]['name'] if i + 1 < len(drawings) else None
        path = f"{gdir}/g-{d['w']}x{d['h']}.layout"
        a = analyse(path)
        spec = spec_for(d, a)
        spec['comment'] = d.get('comment', [])
        r = mk.make(path, os.path.join(outdir, d['name'] + '.layout'), d['name'], spec)
        print(f"{d['name']:22s} {d['w']}x{d['h']} W{a['W']} H{a['H']} L{a['L']} {r['bytes']//1024}KiB {r['lines']} lines"
              f" ct={d.get('_ct')} rt={d.get('_rt')}")
        for w in d.get('_notes', []):
            print('   NOTE', w)
        for w in spec['warn']:
            print('   WARN', w)


if __name__ == '__main__':
    import importlib
    chain = importlib.import_module(sys.argv[2])
    build(chain.DRAWINGS, sys.argv[1])
```

### B.3 chain.py: the chain for floor 0

```python
# The chain for floor 0: R2, R1, b2, b1, a by height; widths 137 (pods tile across), 106, 64, 55.
# Levels in chain order: height, row tile, row cuts, widths, options.
LEVELS = [
    (166, True, [26, 35], (137, 106, 64, 55), dict(ww=(1, 4, 4), ww1=(5, 4))),
    (115, True, [20, 33], (137,), dict(ww=(1, 6, 6), ww1=(7, 6))),
    (121, True, [16, 29], (106, 64, 55), dict(ww=(1, 5, 5), ww1=(6, 5))),
    (89, True, [12, 35], (137,), dict(meeting_only=True)),
    (91, True, [11, 35], (106, 64, 55), dict(meeting_only=True)),
    (89, True, [12, 35], (106, 64, 55), {}),
    (65, False, None, (137, 106), {}),
    (57, False, None, (137, 106, 64, 55), {}),
    (45, False, None, (137, 106, 64, 55), {}),
]
DRAWINGS = []
for h, rt, cuts, widths, opts in LEVELS:
    for w in widths:
        ct = w == 137
        d = dict(w=w, h=h, coltile=ct, rowtile=rt, cuts=cuts, **opts)
        if ct:
            d['colcuts'] = [32]
        if w == 64:
            d['borrow'] = [(69, ('lounge_couch', 'floor_lamp', 'side_table',
                                 'finish area_rug sorted 1', 'finish area_rug sorted 2'), '69x0'),
                           (76, ('pantry_counter_small', 'coat_rack'), '75x0')]
        if w == 106 and h >= 64:
            d['borrow'] = [(108, ('meeting_sofa', 'meeting_table', 'meeting_chair', 'finish area_rug sorted'), '108x44')]
        DRAWINGS.append(d)
for i, d in enumerate(DRAWINGS):
    d['name'] = 'office-standard' + ('' if i == 0 else f'-{i+1}')

KIND = {166: 'six desk rows', 115: 'four desk rows', 91: 'three desk rows, the meeting room giving rows to the pantry', 121: 'four desk rows, the meeting room half the floor', 89: 'three desk rows',
        65: 'two desk rows and the meeting trio', 57: 'two desk rows', 45: 'one desk row'}
COLS = {137: 'four desk columns', 106: 'three desk columns', 64: 'two desk columns', 55: 'one desk column'}
n = len(DRAWINGS)
for i, d in enumerate(DRAWINGS):
    marks = ['the west column is 28% of the width (@frame), the lane and the window strip fixed rows']
    c = [f"# {d['name']}: today's standard office (floor 0), drawn from today's office at {d['w']}x{d['h']} pixels,",
         f"# where it is exact: {COLS[d['w']]}, {KIND[d['h']]}" + (", the meeting room giving rows to the pantry." if d['h'] == 89 and d['w'] >= 129 else "."),
         f"# One of {n} drawings joined by @fallback, largest first (office-standard, office-standard-2 ...",
         f"# office-standard-{n}); a pane takes the first that fits, so this one serves panes at least",
         f"# {d['w']}x{d['h']} that no drawing before it fits."]
    if d.get('coltile'):
        c.append(f"# The pods tile across: a 52-column tile from the third desk column, cut after {d['colcuts'][0]}.")
    if d.get('rowtile'):
        c.append(f"# The pods tile down: a 36-row tile from the { {166: 'fifth', 121: 'third', 115: 'third'}.get(d['h'], 'second') } desk row, cut after {d['cuts'][0]} and {d['cuts'][1]} rows.")
    c.append("# The lane is a tenth of the floor's height, never under its 8 drawn rows; the pieces are")
    c.append("# numbered in today's order across both panels.")
    c.append("# Pieces and rugs with from and until stand on the sizes of floor today's office shows them on.")
    c.append("# Method and measurements: docs/superpowers/plans/2026-11-28-layout-files-4b-method.md")
    d['comment'] = [x[2:] for x in c]
```
