# How close the office files are to today's office

Over the 619 panes of the sweep (55x45 to 320x220 pixels), each floor against its own variant's office file, the files build an office wherever today's office does, seat today's desk count on 97% to 100% of panes, and agree with today's on whether a person can walk on a cell for 91% to 93% of the floor's cells. What differs, by variant: every desk is at today's place in today's order on only 27% to 32% of panes (on 44% to 56% some desks stand elsewhere, and on the other panes that differ they stand at today's places in another order), the first six seats, where a floor's first agents sit, are today's on 27% to 53%, the stops agents walk to differ (one missing, repeated or another piece) on 52% to 75%, and 3 to 7 of 619 panes are identical; past the sweep, at 12 panes up to 1000x798, the files seat today's desk count on only 32 of 60 floor-panes, from 10 fewer to 62 more desks than today's. The cost is 128 layout files (4.0 MB of text in the program, parsed as it starts), drawn from today's office by scripts recorded only in the appendix of docs/superpowers/plans/2026-11-28-layout-files-4b-method.md and otherwise kept by hand, so a change to today's office or to a piece's size means redrawing them by hand.

## How it was measured

Each layout's office is built at 619 panes, the full form of the lift sweep's panes: the nine golden panes, then the sweep's grid of panes (widths from 55 in steps of 7 to 320, heights from 45 in steps of 11 to 220, and two sizes off it, 75x80 and 96x45). Each pane is built for each floor named under the layout, with today's office (layout.Compute, seeded by the floor) beside it. A floor-pane is compared only where today's office lays out there; where the layout then gives no office it counts as "no office built" and nothing else.

In each layout's first table every floor-pane is counted once. Two offices are "identical" when layout.Differences finds nothing: the desks, waypoints, lists, mask, reach set, routing graph and fixtures all agree in what the rest of the program reads and the painter draws. They are "furniture only" when every difference is of one of the furniture kinds (waypoints, fixtures, the mask, the reach set or the routing graph), so the desks, lane, wander zones, walls and lamps agree, and the stops are today's: the waypoints rest at the same catalog pieces, as many of each, wherever they stand. Where every difference is of those kinds but the stops are not today's (a stop missing, repeated, or another piece) the floor-pane counts as "stops differ". Every other floor-pane is counted under the kind of its first difference that is not furniture (desk count, desk, lamp, wander zone, wall piece count, and so on), whatever else differs there.

The second table counts, over the same floor-panes, where one part is today's, whatever else differs: the desk count; the desks' places (each desk at one of today's places, facing today's way, in any order); every desk at today's place in today's order, so each agent gets today's desk; the first six desks in today's order (all the desks where an office has fewer), the seats the first agents on a floor take; and the stops.

Desks against today's is the mean of the layout's desk count minus today's over the floor-panes the layout built, a signed mean, so a pane with one desk more and one with one fewer cancel, and the value furthest from zero. Walkable cells in agreement is, over the same floor-panes, the share of the cells in the floor's box (not its wall band or insets) that are walkable in both offices or in neither; a floor-pane whose masks differ in size agrees on none of its cells. A floor-pane where a file builds an office and today's office does not is not compared.

## office-standard

Measured on floors 0. 619 floor-panes were compared; the layout built no office on 0 of them.

Each floor-pane is counted in exactly one row of this table.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 7 | 1.1% |
| furniture only (the stops today's) | 40 | 6.5% |
| stops differ (otherwise furniture only) | 2 | 0.3% |
| no office built | 0 | 0.0% |
| desk | 419 | 67.7% |
| desk count | 16 | 2.6% |
| lamp | 134 | 21.6% |
| wander zone | 1 | 0.2% |

Each of these counts every floor-pane where that part is today's, whatever else differs.

| Today's on | Floor-panes | Share |
|---|---:|---:|
| today's desk count | 603 | 97.4% |
| the desks at today's places, in any order | 288 | 46.5% |
| every desk at today's place, in today's order | 184 | 29.7% |
| the first six desks today's (the seats the first agents take) | 186 | 30.0% |
| the stops today's (the same pieces, as many of each) | 290 | 46.8% |

Desks against today's, over the floor-panes built: mean -0.10, worst -7.
Walkable cells in agreement: 90.6%.

## office-senior

Measured on floors 1. 619 floor-panes were compared; the layout built no office on 0 of them.

Each floor-pane is counted in exactly one row of this table.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only (the stops today's) | 58 | 9.4% |
| stops differ (otherwise furniture only) | 2 | 0.3% |
| no office built | 0 | 0.0% |
| desk | 417 | 67.4% |
| desk count | 16 | 2.6% |
| lamp | 120 | 19.4% |
| wander zone | 2 | 0.3% |

Each of these counts every floor-pane where that part is today's, whatever else differs.

| Today's on | Floor-panes | Share |
|---|---:|---:|
| today's desk count | 603 | 97.4% |
| the desks at today's places, in any order | 275 | 44.4% |
| every desk at today's place, in today's order | 186 | 30.0% |
| the first six desks today's (the seats the first agents take) | 188 | 30.4% |
| the stops today's (the same pieces, as many of each) | 297 | 48.0% |

Desks against today's, over the floor-panes built: mean -0.10, worst -7.
Walkable cells in agreement: 91.5%.

## office-open-plan

Measured on floors 2. 619 floor-panes were compared; the layout built no office on 0 of them.

Each floor-pane is counted in exactly one row of this table.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 3 | 0.5% |
| furniture only (the stops today's) | 13 | 2.1% |
| stops differ (otherwise furniture only) | 3 | 0.5% |
| no office built | 0 | 0.0% |
| desk | 449 | 72.5% |
| desk count | 1 | 0.2% |
| lamp | 150 | 24.2% |

Each of these counts every floor-pane where that part is today's, whatever else differs.

| Today's on | Floor-panes | Share |
|---|---:|---:|
| today's desk count | 618 | 99.8% |
| the desks at today's places, in any order | 345 | 55.7% |
| every desk at today's place, in today's order | 169 | 27.3% |
| the first six desks today's (the seats the first agents take) | 169 | 27.3% |
| the stops today's (the same pieces, as many of each) | 157 | 25.4% |

Desks against today's, over the floor-panes built: mean -0.01, worst -5.
Walkable cells in agreement: 90.8%.

## office-lounge

Measured on floors 3. 619 floor-panes were compared; the layout built no office on 0 of them.

Each floor-pane is counted in exactly one row of this table.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only (the stops today's) | 25 | 4.0% |
| stops differ (otherwise furniture only) | 0 | 0.0% |
| no office built | 0 | 0.0% |
| desk | 419 | 67.7% |
| lamp | 171 | 27.6% |

Each of these counts every floor-pane where that part is today's, whatever else differs.

| Today's on | Floor-panes | Share |
|---|---:|---:|
| today's desk count | 619 | 100.0% |
| the desks at today's places, in any order | 345 | 55.7% |
| every desk at today's place, in today's order | 200 | 32.3% |
| the first six desks today's (the seats the first agents take) | 330 | 53.3% |
| the stops today's (the same pieces, as many of each) | 272 | 43.9% |

Desks against today's, over the floor-panes built: mean +0.00, worst +0.
Walkable cells in agreement: 92.7%.

## office-dense

Measured on floors 4. 619 floor-panes were compared; the layout built no office on 0 of them.

Each floor-pane is counted in exactly one row of this table.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only (the stops today's) | 38 | 6.1% |
| stops differ (otherwise furniture only) | 0 | 0.0% |
| no office built | 0 | 0.0% |
| desk | 411 | 66.4% |
| desk count | 7 | 1.1% |
| lamp | 158 | 25.5% |
| wander zone | 1 | 0.2% |

Each of these counts every floor-pane where that part is today's, whatever else differs.

| Today's on | Floor-panes | Share |
|---|---:|---:|
| today's desk count | 612 | 98.9% |
| the desks at today's places, in any order | 341 | 55.1% |
| every desk at today's place, in today's order | 201 | 32.5% |
| the first six desks today's (the seats the first agents take) | 275 | 44.4% |
| the stops today's (the same pieces, as many of each) | 284 | 45.9% |

Desks against today's, over the floor-panes built: mean -0.03, worst -4.
Walkable cells in agreement: 91.9%.

## Panes larger than the sweep

The sweep above stops at 320x220 pixels. These 12 panes go past it, wider, taller or both, up to 1000x798 pixels, the largest the app paints (a terminal of 1000 columns by 400 rows; a pane W columns by R rows is W by 2R-2 pixels). Each cell is the desks the office file seats on its variant's floor against today's office there, with the difference where they differ. Only the desk count is measured here.

| Pane (pixels) | office-standard | office-senior | office-open-plan | office-lounge | office-dense |
|---|---:|---:|---:|---:|---:|
| 400x110 | 44 of 44 | 40 of 40 | 48 of 48 | 48 of 48 | 44 of 44 |
| 520x220 | 98 of 98 | 84 of 91 (-7) | 112 of 112 | 105 of 105 | 105 of 105 |
| 640x150 | 85 of 85 | 80 of 80 | 100 of 100 | 95 of 95 | 95 of 95 |
| 1000x220 | 189 of 189 | 168 of 175 (-7) | 217 of 217 | 210 of 210 | 210 of 210 |
| 160x300 | 40 of 40 | 40 of 40 | 50 of 50 | 40 of 40 | 40 of 40 |
| 240x400 | 84 of 78 (+6) | 84 of 78 (+6) | 98 of 91 (+7) | 98 of 91 (+7) | 98 of 91 (+7) |
| 320x600 | 160 of 152 (+8) | 160 of 152 (+8) | 200 of 190 (+10) | 180 of 171 (+9) | 180 of 171 (+9) |
| 400x400 | 154 of 143 (+11) | 140 of 130 (+10) | 168 of 156 (+12) | 168 of 156 (+12) | 168 of 156 (+12) |
| 520x300 | 140 of 140 | 120 of 130 (-10) | 160 of 160 | 150 of 150 | 150 of 150 |
| 640x480 | 272 of 272 | 256 of 256 | 320 of 320 | 304 of 304 | 304 of 304 |
| 800x600 | 440 of 418 (+22) | 400 of 380 (+20) | 500 of 475 (+25) | 480 of 456 (+24) | 480 of 456 (+24) |
| 1000x798 | 756 of 702 (+54) | 672 of 650 (+22) | 868 of 806 (+62) | 840 of 780 (+60) | 840 of 780 (+60) |
| Today's desk count | 7 of 12 panes | 4 of 12 panes | 7 of 12 panes | 7 of 12 panes | 7 of 12 panes |
| Desks, all panes | 2462 of 2361 (104%) | 2244 of 2202 (102%) | 2841 of 2725 (104%) | 2718 of 2606 (104%) | 2714 of 2602 (104%) |
| Against today's, at any one pane | up to 54 more | from 10 fewer to 22 more | up to 62 more | up to 60 more | up to 60 more |

<!-- hand-written: layoutdiff keeps this line and everything below it -->

## What this means for you

The layout `office` gives every floor the office file of the variant today's office gives it: floors 0 to 4 take standard, senior, open-plan, lounge and dense, and every other floor, negative ones too, takes one of the five by today's table, not in turn (floor 5 is standard, 6 dense, 7 standard, 8 senior). Everything above this part, the lead included, is written by `go run ./cmd/layoutdiff --full --out docs/office-files-differences.md` (about 10 seconds on this machine, 2026-11-28) and is rewritten each time it runs; this part is kept as written. A number here that is not in the tables above names its source: a test, or `docs/superpowers/plans/2026-11-28-layout-files-4b-notes.md`, which records the scans this work relied on, with their dates.

The sweep covers panes from 55x45 to 320x220 pixels (a pane W columns by R rows is W by 2R-2 pixels, so up to 320 columns by 111 rows). The app paints panes up to 1000x798 pixels, 1000 columns by 400 rows. The drawings were made at panes up to 165x166 pixels, and their tiles carry them further. Only the last table above measures panes past the sweep, and only their desk count.

### What is the same

- **At the reference panes.** On the three reference panes (100x78, 168x116 and 226x148 pixels) floor 0 of `office` is today's office exactly: `layout.Differences` finds nothing, and all twelve reference images match pixel for pixel under the existing comparison and its mask (`TestTheOfficeIsExactAtTheReferencePanes` and the reference-image tests). Each variant's file is exact at every pane it was drawn at, 20 to 29 drawings a variant (the five `...IsExactWhereItWasDrawn` tests). On floors -3 to 12 the head file of the floor's variant is exact at its drawn pane on floors 0 to 4, and differs from today's in furniture only on the others (`TestTheOfficeLayoutGivesEachFloorItsVariant`).
- **An office wherever today's office has one.** The files build an office on every pane of the sweep where today's office lays out, and on every pane of its range, scanned one by one (46,816 panes a floor; notes).
- **The desk count, up to 320x220.** Today's on 97.4% (floors 0 and 1), 99.8% (floor 2), 100% (floor 3) and 98.9% (floor 4) of the sweep's panes. Over every pane of its range it is today's on 97.6%, 96.4%, 97.4%, 100% and 98.7% (notes). Where it differs within the sweep, the files seat fewer desks: up to 7 at the sweep's panes, up to 9 over every pane of its range.
- **The lane.** Today's on every full-sweep pane of every floor (the final review's count; notes). Whether a person can walk on a cell agrees with today's on 90.6% to 92.7% of the floor's cells.

### What is different, and how often

The counts are over the sweep's 619 panes a floor, from the second table under each variant above, floor 0 to floor 4 in turn.

- **Where the desks stand, so where agents sit.** Every desk is at today's place in today's order on only 184, 186, 169, 200 and 201 panes (27% to 32%). On 331, 344, 274, 274 and 278 panes (44% to 56%) some desks stand elsewhere; on another 104, 89, 176, 145 and 140 (14% to 28%) they stand at today's places but are numbered in another order. A desk's number is the seat an agent takes, so the first six seats, where a floor's first agents sit, are today's on only 186, 188, 169, 330 and 275 panes (27% to 53%). On the other panes some of a floor's first agents sit at other desks than today.
- **The stops agents walk to.** The waypoints, which pieces and how many of each, are not today's on 329, 322, 462, 347 and 335 panes (52% to 75%): a stop is missing, repeated, or another piece (the small counter for the large one). On floor 2 at 274x148 today has 18 stops, among them 4 island stands, 4 phone booths, 3 standing desks and a printer; the file has 7, with 1 phone booth and none of the others. On floor 3 at 213x108 today has 12 and the file 5. On floor 0 at 200x130 the file has no phone booth, printer or standing desk (17 stops against 20). On floor 4 at 500x258 the file has 6 printers and 18 standing desks where today has 1 and 9 (47 stops against 39). Agents on such a floor have fewer or more places to go than today, and visit them in other proportions. (Listed by a scan in this fix wave; notes.) The pictures show it at single panes: no printer at 200x66 (`docs/office-files-pictures/`).
- **Furniture that is not a stop.** On wider panes the fish tank, the floor lamp, the pinned whiteboard and a plant repeat with the desk tile, where today shows one of each: the open-plan floor already has two floor lamps at the 168x116 reference pane (`internal/scene/live_test.go`), and a very wide pane shows three or more of each (`docs/office-files-pictures/`, 280x90). Agents do not walk to these, so they are not among the stop counts.
- **Each pane by its first difference.** The first table under each variant counts each pane once: a desk on 66% to 73% of panes and the lamp beside the couch on 19% to 28%; 3 to 7 panes are identical, 13 to 58 differ in furniture only with today's stops, and 0 to 3 differ in their stops and otherwise in furniture only. That table hides what a pane's first difference stands in front of, which is why the second table and the counts above exist. Counted wherever they occur, wander zones and wall pieces differ on 3, 6, 0, 0 and 25 panes (the final review's count; notes).
- **Panes larger than the sweep.** Past 320x220 pixels, above the sizes the drawings were made for, the files no longer keep today's desk count: in the last table above they seat it on only 32 of 60 floor-panes. They fall out of step both ways, mostly by seating more desks than today's office: at the tall panes 240x400, 320x600, 400x400, 800x600 and 1000x798 every file seats more, 6 to 62 desks (about 8% more at 1000x798 on four of the five floors), and the senior file seats 7 to 10 fewer at three wide panes (520x220, 1000x220 and 520x300). The other panes of the table (400x110, 640x150, 160x300 and 640x480) are today's on every floor but senior's at 520x300. Scanned more densely (notes): on panes 321 to 520 wide and 45 to 300 tall, today's desk count on 85% to 92% of panes; up to 320 wide and 221 to 400 tall, on 61% to 63%; from 331x231 to 1000x798, on 24% to 25%. In each range most misses are more desks and some fewer (up to 16 fewer). A desk count that differs moves agents between floors. No drawings were added for these panes; the switch plan asks the owner to decide what to do about them first.

### What stays different, by design

Each of these is something a layout file cannot say, so it was left. Counts are from the tables above unless a source is named.

1. **Desk rows a row or two off between the heights the drawings were made at.** Today's gap between the couch and the desks grows a row per 20 pixels of height; a drawing keeps the gap it was drawn with. Between two drawn heights (the panes 100 to 119 tall are the usual case) a desk row stands a row or two from today's, with the same desks and aisle. With the next item, a desk is the first difference on 66% to 73% of panes (411 to 449 of 619).
2. **Desk order.** Today numbers its desks pod by pod; a file says `@desks written` and numbers the copies of a drawn desk together, so the desk an agent gets as its third can differ: the desks are today's but in another order on 14% to 28% of panes (above), and where some desks also stand elsewhere the order differs with them. The format has a word for today's order, `@desks pods`. It works, it is tested, and a new office drawn with tiles can use it, but none of the office drawings uses it: they tile the last pod (a tile copies the lounge, the doormat and the window strip with it), and with the tile at the last pod `pods` numbers the tiled desks before the fixed ones, so a drawing would not be exact at its own pane (tried on every tiled lounge drawing: 19 to 133 differences at its own pane; notes). Where `pods` is used it matches today's order except where a part-pod at the east edge meets exactly 8 rows left over.
3. **The lamp beside the couch.** Today puts the couch at 35% of the band; a drawing keeps it where it was drawn, so on another width the couch and the floor lamp stand a few columns off. It is the first difference on 19% to 28% of panes (120 to 171 of 619).
4. **Pieces dealt by today's shuffle stay where they were drawn.** Plants and pod decor are placed by a seeded shuffle that depends on the floor and the pane; a file holds the placement of the pane it was drawn at. At a drawn pane that is today's; at other panes a plant or piece of pod decor can stand elsewhere. On floors past 4 the shuffle is another floor's, so these pieces differ there (the floor-table test shows furniture is all that does).
5. **Stops follow the drawing, not today's thresholds.** A drawing holds the pieces of the pane it was drawn at, and a tile copies everything in its columns or rows. So pieces today's office adds at sizes between two drawings (a phone booth, a printer, standing desks, island stands) are missing until the next drawing, and pieces that stand in a tile are copied with it (printers and standing desks; and, as furniture, the fish tank, floor lamp, whiteboard and a plant from about 181 pixels wide on the standard floor and 203 on the senior, notes, and already at 168 on the open-plan floor, `internal/scene/live_test.go`). This is most of the stop differences above. A widest drawing whose tile leaves the fish tank out cannot be exact, and removing the fish tank's column cut (item 6) would take six more drawings on the standard floor alone (notes).
6. **One desk column short at a few widths.** Where the fish tank sits in the repeated tile, the last copy would cover the elevator door's threshold, so the file cuts it two columns early. Over every pane of the sweep's range (scan; notes) that leaves a column short at 178 to 180 and 251 to 252 pixels wide on the standard floor (at every height) and the dense floor (on its one-room panes), 197 to 200 and 277 to 280 on the senior floor, and 157 to 158, 220 to 221 and 283 to 285 on the open-plan floor. The lounge has none.
7. **Two desk rows for three at 88 pixels tall.** On floors 0, 1 and 4, a pane exactly 88 pixels tall (45 rows) has two desk rows where today's has three, at every width (266 panes of the scan a floor): at 160x88, 8 desks against 12 (scan; notes).
8. **Smaller things.** The kitchen island, with its four stands, is not drawn on lounge panes from about 191 pixels wide or open-plan panes from about 234, nor the large counter on open-plan panes from about 200: the files keep the compact counter (the variant reports; notes). The island's stands are stops, so these panes are among the stop differences. The coat rack or a rug can stay where today's would not on a narrow range of widths (the variant reports; notes).

### Closest and furthest, by variant (the sweep, from the tables above)

- **Standard (floor 0):** the most identical panes (7); desk count off on 16; every desk today's, in today's order, on 184.
- **Senior (floor 1):** the most furniture-only panes (58); desk count off on 16; at the dozen larger panes above, the only file that seats fewer desks than today's.
- **Open-plan (floor 2):** the fewest identical (3) and furniture-only panes (13), and its stops differ most often (462 panes, 75%); the desk count is today's on all but 1. Its counter and phone booth alternate in today's stop order, and the large counter and island are not drawn (notes).
- **Lounge (floor 3):** the desk count is today's on every pane of the sweep and of its range, its first six seats most often today's (330, 53%), and 92.7% of cells agree, the most; the lamp is the first difference most often (171 panes, 27.6%).
- **Dense (floor 4):** 7 desk-count misses within the sweep; 91.9% of cells agree; wander zones or wall pieces differ on 25 panes, the most (notes). Its one-room drawings, for panes under 113 tall, are the standard floor's.

### The cost, plainly

- 128 layout files: the five variants' chains (standard 25, senior 25, open-plan 20, lounge 25, dense 29), the three exact drawings of floor 0 (`office-standard-ref-*`) and `open-floor`. The name `office` has no file.
- 3,992,037 bytes of layout text (`cat assets/layouts/*.layout | wc -c`) embedded in the program, which grows by 44%: 9,272,037 bytes built at c9f751a, before 4B, and 13,325,439 built at the fix wave's commit (`go build ./cmd/tuios-agent-floor`, 2026-11-28).
- Every user pays the start-up, the default office included: the program parses and checks all 128 files together as it starts (`blueprint.Load`), about 60 to 90 ms where `open-floor` alone took 0.2 ms (59 to 87 ms in three runs in this fix wave, 60 to 64 ms in the final review's; notes).
- The files are kept by hand. The 124 chain drawings were generated by Python scripts recorded only as text in appendix B of `docs/superpowers/plans/2026-11-28-layout-files-4b-method.md`. As written there they make the standard floor's 25 drawings; the other four variants were drawn with changed copies of them, which are described in reports outside the repository and are not in the tree. No command in the tree remakes a drawing with its marks: remaking them means re-running those scripts by hand, changed for each variant. A change to `layout.Compute` or to a catalog piece's size fails the five "exact where drawn" tests across 124 files until the drawings are redrawn.
- The tests: the built-in sweep test, `TestEveryBuiltInLayoutBuildsAtEverySize`, builds every file at every sweep pane at or above its smallest size: 23.8 s on this machine under `go test -short -count=1`; the whole `internal/scene/blueprint` package takes 32.3 s (one run each, 2026-11-28), where it took 1.9 s before 4B (the final review's).
- Only `office`, the five head files and the other layouts are listed to choose; the numbered fallbacks and exact drawings are loadable parts and are not listed.

The default is these files: since 2026-11-28, with no layout chosen the office is `office`, and the original office (`layout.Compute`) is no longer in the program; it stays in the source as the yardstick this document is measured against. Panes larger than the sweep are accepted as the last table above shows them. `open-floor` is a different office by design and is not measured here.
