# How close the office files are to today's office

## How it was measured

Each layout's office is built at 619 panes, the full form of the lift sweep's panes: the nine golden panes, then the sweep's grid of panes (widths from 55 in steps of 7 to 320, heights from 45 in steps of 11 to 220, and two sizes off it, 75x80 and 96x45). Each pane is built for each floor named under the layout, with today's office (layout.Compute, seeded by the floor) beside it. A floor-pane is compared only where today's office lays out there; where the layout then gives no office it counts as "no office built" and nothing else.

Two offices are "identical" when layout.Differences finds nothing: the desks, waypoints, lists, mask, reach set, routing graph and fixtures all agree in what the rest of the program reads and the painter draws. They are "furniture only" when every difference is of one of the furniture kinds: waypoints, fixtures, the mask, the reach set or the routing graph, so the desks, lane, wander zones, walls and lamps agree. Every other floor-pane is counted once, under the kind of its first difference that is not furniture (desk count, desk, wander zone, wall piece count, and so on).

Desks against today's is the mean of the layout's desk count minus today's over the floor-panes the layout built, and the value furthest from zero. Walkable cells in agreement is, over the same floor-panes, the share of the cells in the floor's box (not its wall band or insets) that are walkable in both offices or in neither; a floor-pane whose masks differ in size agrees on none of its cells.

## office-standard

Measured on floors 0. 619 floor-panes were compared; the layout built no office on 0 of them.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 7 | 1.1% |
| furniture only | 42 | 6.8% |
| no office built | 0 | 0.0% |
| desk | 419 | 67.7% |
| desk count | 16 | 2.6% |
| lamp | 134 | 21.6% |
| wander zone | 1 | 0.2% |

Desks against today's, over the floor-panes built: mean -0.10, worst -7.
Walkable cells in agreement: 90.6%.

## office-senior

Measured on floors 1. 619 floor-panes were compared; the layout built no office on 0 of them.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only | 60 | 9.7% |
| no office built | 0 | 0.0% |
| desk | 417 | 67.4% |
| desk count | 16 | 2.6% |
| lamp | 120 | 19.4% |
| wander zone | 2 | 0.3% |

Desks against today's, over the floor-panes built: mean -0.10, worst -7.
Walkable cells in agreement: 91.5%.

## office-open-plan

Measured on floors 2. 619 floor-panes were compared; the layout built no office on 0 of them.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 3 | 0.5% |
| furniture only | 16 | 2.6% |
| no office built | 0 | 0.0% |
| desk | 449 | 72.5% |
| desk count | 1 | 0.2% |
| lamp | 150 | 24.2% |

Desks against today's, over the floor-panes built: mean -0.01, worst -5.
Walkable cells in agreement: 90.8%.

## office-lounge

Measured on floors 3. 619 floor-panes were compared; the layout built no office on 0 of them.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only | 25 | 4.0% |
| no office built | 0 | 0.0% |
| desk | 419 | 67.7% |
| lamp | 171 | 27.6% |

Desks against today's, over the floor-panes built: mean +0.00, worst +0.
Walkable cells in agreement: 92.7%.

## office-dense

Measured on floors 4. 619 floor-panes were compared; the layout built no office on 0 of them.

| Measure | Floor-panes | Share |
|---|---:|---:|
| identical | 4 | 0.6% |
| furniture only | 38 | 6.1% |
| no office built | 0 | 0.0% |
| desk | 411 | 66.4% |
| desk count | 7 | 1.1% |
| lamp | 158 | 25.5% |
| wander zone | 1 | 0.2% |

Desks against today's, over the floor-panes built: mean -0.03, worst -4.
Walkable cells in agreement: 91.9%.

<!-- hand-written: layoutdiff keeps this line and everything below it -->

## What this means for you

The layout `office` gives every floor the office file of the variant today's office gives it: floors 0 to 4 take standard, senior, open-plan, lounge and dense, and later and negative floors take whatever today's table gives them. The tables above are measured (`go run ./cmd/layoutdiff --full`, 619 panes: the nine golden panes and the sweep's grid, each floor against its own variant's file). A number below that is not in those tables says where it comes from. "Reports" means the five variant reports under `.superpowers/sdd/2026-11-28-layout-files-4b-office-files/`.

### What is the same

On the three reference panes (100x78, 168x116 and 226x148 pixels) floor 0 of `office` is today's office exactly: `layout.Differences` finds nothing, and all twelve reference images match pixel for pixel under the existing comparison and its mask. Each variant's file is exact at every pane it was drawn at (20 to 29 drawings a variant), and on floors -3 to 12 the head file of the floor's variant is exact or, where the floors repeat a variant, differs from today's in furniture only (a test checks both).

Elsewhere the desks, the lane, the zones where people wander and the walls are today's on nearly every pane. In the full-sweep tables no pane's first difference is the lane, a wall or a wander zone except one or two wander-zone panes on floors 0, 1 and 4. The desk count is today's on all but 16 panes of 619 for floors 0 and 1, 1 for floor 2, none for floor 3 and 7 for floor 4. The cells a person can walk on agree with today's on 90.6% to 92.7% of the floor. The files build an office on every pane where today's lays out.

These tables count only each pane's first difference, so a pane filed under "desk" or "lamp" may also differ in other ways the tables do not show. Few panes are identical (3 to 7 of 619 per floor) and 16 to 60 more differ in furniture alone. Most panes differ in the things the next section lists.

### What stays different, by design

Each of these is something a layout file cannot say, so it was left. Counts are the full-sweep ones above unless a source is named.

1. **Desk rows a row or two off between the heights the drawings were made at.** Today's gap between the couch and the desks grows a row per 20 pixels of height; a drawing keeps the gap it was drawn with. Between two drawn heights (the panes 100 to 119 tall are the usual case) a desk row stands a row or two from today's, with the same desks and aisle. With the next item, this is the first difference on 66% to 72% of full-sweep panes (411 to 449 of 619).
2. **Desk order on some panes.** Today numbers its desks pod by pod; a file numbers the copies of a drawn desk together, so the desk an agent gets as its third can differ. It shows on wide short panes (about 167 wide and up, 67 to 89 tall) and a few others (reports). `@desks pods` would follow today's order, but with the tile at the last pod it numbers the tiled desks first, so the files use `@desks written`. Where `pods` is used it matches today's except where a part-pod at the east edge meets exactly 8 rows left over, where its seat order differs; no office file uses it.
3. **The lamp beside the couch.** Today puts the couch at 35% of the band; a drawing keeps it where it was drawn, so on another width the couch and the floor lamp stand a few columns off. It is the first difference on 19% to 28% of panes (120 to 171 of 619).
4. **Pieces dealt by today's shuffle stay where they were drawn.** Plants and pod decor are placed by a seeded shuffle that depends on the floor and the pane; a file holds the placement of the pane it was drawn at. At a drawn pane that is today's; at other panes a plant or piece of pod decor can stand elsewhere. On floors past 4 the shuffle is another floor's, so these pieces differ there (the floor-table test shows furniture is all that does).
5. **On wide panes some furniture repeats with the desk tile.** From about 181 pixels wide on the standard floor (about 203 on the senior floor; reports) the fish tank, floor lamp, whiteboard and a plant are copied with each repeat of the desk columns, so a very wide pane shows three of each where today's shows one (cmd/snap at 280 cells, reports). The alternative cannot be exact and needs about six more files per variant.
6. **One desk column short at a few widths.** Where the fish tank sits in the repeated tile, the last copy would cover the elevator door's threshold, so the file cuts it two columns early: 178 to 180 and 251 to 252 pixels wide on the standard floor, 197 to 200 and 277 to 280 on the senior, and on the lounge at 165 to 166, 231 to 233 and 298 to 300 (reports). Over all 46,816 panes of the sweep's range the standard file has today's desk count on 97.6% and the senior file on 96.4% (reports; the other variants' dense scans were taken at other stages and are not quoted).
7. **Smaller things.** Two desk rows where today has three at 88 tall (standard, 266 dense-scan panes), and a row short at 146 to 148, 201 to 207 and 218 to 220 on tall two-room panes (dense report); the large counter and the kitchen island on wide open-plan and lounge panes stay the compact ones; the coat rack or a rug can stay where today's would not on a narrow range of widths (reports).

### Closest and furthest, by variant (full sweep, from the tables above)

- **Standard (floor 0):** the most identical panes (7); desk count off on 16; one wander-zone pane.
- **Senior (floor 1):** the most furniture-only panes (60); desk count off on 16.
- **Open-plan (floor 2):** the fewest identical (3) and furniture-only panes (16), but the desk count is today's on all but 1. The report finds it the hardest to follow: its counter and phone booth alternate in the stop order, and the large counter and island are not drawn.
- **Lounge (floor 3):** the desk count and the desk delta are exactly today's on every pane, and 92.7% of cells agree, the most; the lamp differs most often (171 panes, 27.6%).
- **Dense (floor 4):** 7 desk-count misses; 91.9% of cells agree. Its one-room drawings, for panes under 113 tall, are the standard floor's.

### The cost, plainly

- 128 layout files: the five variants' chains (standard 25, senior 25, open-plan 20, lounge 25, dense 29), the three exact drawings of floor 0 (`office-standard-ref-*`) and `open-floor`. The name `office` has no file.
- 3,991,931 bytes of layout text (`cat assets/layouts/*.layout | wc -c`; 4.1 MB on disk) embedded in the program. The growth of the compiled program was not measured separately.
- The files are parsed and checked together once, as the program starts (`blueprint.Load`).
- The built-in sweep test, `TestEveryBuiltInLayoutBuildsAtEverySize`, builds every file at every sweep pane at or above its smallest size: 22.9 s on this machine under `go test -short`, measured once on 2026-11-28. The whole `internal/scene/blueprint` package takes 31.8 s under `-short` (one run).
- Only `office`, the five head files and the other layouts are listed to choose; the numbered fallbacks and exact drawings are loadable parts and are not listed.

The default has not changed: with no layout chosen every floor is today's office. `open-floor` is a different office by design and is not measured here.
