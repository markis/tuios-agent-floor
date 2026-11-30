# Drawing an office: the layout file guide

A layout file describes one office floor as text. You draw the floor as grids of characters, say in a legend what each character means, and add marks that say how the drawing stretches to fill a terminal pane of any size. The files are built into the binary, so the guide ends with how to add one to the project.

This guide is for someone who wants to draw a new office. It assumes nothing about the code.

## What a layout is, and how to choose one

A layout is one office floor: where the desks, the furniture, the rooms and the walking lane are. Each coding agent is a figure at a desk, and the layout decides where the desks are and where else the figures go.

A layout is a file named `<name>.layout`. To choose one, either set it in `~/.config/tuios-agent-floor/config.toml`:

```toml
layout = "name"
```

or pass it on the command line:

```
tuios-agent-floor --layout NAME
```

A layout file makes every floor alike. The `office` layout varies from floor to floor, with different furniture on each; a layout draws one office and every floor shows it, with only the agents differing.

The flag wins over the config file. With neither, you get the theme's own layout; the `office` theme's is the layout `office`, the office the program used to draw by its own code, now drawn as files (see "The `office` layout"). The program has three other layouts built in, `open-floor`, `study-room` and `hawkthorne`, described below, and the five files `office` is made of can be chosen too: `office-standard`, `office-senior`, `office-open-plan`, `office-lounge` and `office-dense` each put that one variant on every floor.

A layout is drawn in the chosen theme (see "Themes" in the README), and the theme's furniture catalog decides which pieces a layout can use. A layout that names a piece the theme's catalog lacks is refused as the office starts, before anything is drawn, with an error that names the layout, the piece and the theme: for a theme `attic` without the study room's chest, `layout study-room uses piece study_chest, which theme attic has no entry for`. The layouts a layout's `@exact` lines and its `@fallback` name are checked the same way. So is a file that the theme's room or its pieces' traits make wrong in another way, such as an apron deeper than the file's fixed rows: the error names the file, the theme and the line, `layout office-lounge-25 does not lay out with theme attic: with @apron, panel west's first 5 rows are the apron's, fixed: row 4 is '6' (line 135)`. Either way only the layouts that use that file are refused, and the others still load. A theme that builds on another (`base`) has the base's catalog, with the entries its own `pack.toml` names added, or replacing the base's by name, so a layout may use every piece of the base's and any the theme adds. The `study-room` theme adds no entry and replaces only the art of its desk and chair, so its catalog is the office's and the layout `study-room` lays out in it exactly as it does in the `office` theme. Every built-in layout but `hawkthorne` uses only pieces the `office` theme has, and suits its room. `hawkthorne` is a theme's own layout: it uses pieces only that theme's pack has, the deep table's, so it lays out only under the `hawkthorne` theme, and under `office` or `study-room` it is refused, `layout hawkthorne uses piece study_table_deep_end_west, which theme office has no entry for`.

A layout name the program doesn't have is not ignored quietly. In the config file, it gives a warning that names the value and lists the layouts there are, and the office is drawn as if the key were not there. On the command line, it is an error that lists the layouts, and `--layout ""` is an error too. To look at a layout without running the office, the snapshot tool takes the same flag and writes a picture:

```
go run ./cmd/snap --layout open-floor --cols 168 --rows 59 --agents 6 open-floor.png
```

## A first file

This is a complete layout. It is a room of desks above a walking lane, 40 characters wide and 20 rows tall.

```
@layout small
# small: one room of desks above a lane.

@legend
  .  floor
  D  desk south
  P  plant optional 1
  p  printer
  w  region work wander 1
  l  region lane

@lane lane

@panel main
@cols  =================1======================
@layer regions
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
1  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
@layer furniture
=  ........................................
=  ........................................
=  ........................................
=  ........................................
=  ........................................
=  ........................................
=  ...D...............D....................
=  ........................................
=  ........................................
=  ....................................P...
=  ........................................
=  ........................................
=  ........................................
1  ........................................
=  ........................................
=  ........................................
=  ..............................p.........
=  ........................................
=  ........................................
=  ........................................
```

What each part does:

- Lines that start with `#` are comments, and so is anything after a `#` on a line.
- `@layout small` names the layout. The name must equal the file's name without `.layout`, so this file is `small.layout`.
- `@legend` opens the legend: one line for each character the grids use, giving the character and what it means. `.` is plain floor, `D` is a desk, `P` is a plant that may be dropped if it is in the way, `p` is a printer, and `w` and `l` are two regions, named `work` and `lane`. A region is a named box of floor.
- `@lane lane` says which region is the walking lane. Every layout has exactly one.
- `@panel main` starts a panel, a box of the floor drawn as layers. This file has one panel.
- `@cols` gives one mark for each column. `=` is a column that never grows. `1` is a column that stretches. Here the column at index 17, between the two desks, stretches and the rest are fixed.
- `@layer regions` is a grid of region characters: the first 14 rows are the `work` region and the last 6 are the `lane`. Each row starts with its row mark (`=` fixed, `1` stretching), then spaces, then the cells. Row 13, the last row of `work`, stretches, so the lane stays at the bottom as the pane grows taller.
- `@layer furniture` is a grid of pieces: two desks in row 6, a plant in row 9, a printer in row 16. Every other cell is `.`, floor with nothing on it.

Both grids have 20 rows of 40 cells, and carry the same row marks. In a wider pane the first desk stays where it is, and the second desk, the plant and the printer move east, because the stretching column lies between the two desks.

## Scale, and where the grid starts

One character is one scene pixel. A terminal cell is one pixel wide and two pixels tall, so a file reads twice as tall as the pane looks: a grid of 40 characters by 20 rows covers 40 terminal columns by 10 terminal rows. A pane of 100 columns by 40 rows is 100 by 80 pixels.

Column 0 of the first panel is the floor's first column, and row 0 is the floor's first row, the row just below the north wall. A file with `@apron` starts four rows higher, on the carpet apron under the wall (see `@apron`). Later panels follow it according to the frame.

The north wall is drawn by the office itself: its windows, the neon sign, the clock and the elevator. The wall takes a share of the pane's height, so a drawing needs a taller pane than its own rows: the wall is 30 percent of the pane's height, and never less than 20 pixels (more under a top inset). Open-floor's 48 rows of floor need a 68-pixel pane, since 20 pixels of wall and 48 of floor make 68. At a pane 100 pixels tall the wall is 30 pixels and the floor 70. A file covers only the floor below it. The elevator door is in the north-east corner, and no piece, desk or blocked cell may cover the cell in front of it, so keep that corner clear.

## The pieces of a file

A file is a list of directives, each starting with `@`. Blank lines are skipped outside grids. Text is UTF-8, and a file is at most 256 KiB. Windows line endings are accepted.

### `@layout <name>`

The layout's name: lowercase letters, digits and `-`. It equals the file's name without `.layout`. A file has one.

### `@legend`

The legend follows `@legend`, one line for each character. A line is the character, spaces, then the meaning. The character is any printable character except a space, `#` and `@`, so letters, digits, punctuation and characters such as `λ` all work. Each character is given once. Indent the lines for readability: the indent is not required.

The meanings:

- `floor`: walkable floor. In a furniture layer, or a second regions layer, it also means "nothing here".
- `blocked`: floor that nobody walks on.
- `<entry> [north|south|east|west] [optional <rank>] [wall] [band] [sort-south] [from <w>x<h>] [until <w>x<h>]`: a piece of furniture from the catalog (see "Furniture"). The facing defaults to `south`. `optional` takes a rank from 1 to 9. `wall` hangs the piece on the north wall, and `band` higher, on the window band. `sort-south` changes how a piece agents sit on is drawn against them. `from` and `until` place the piece only on floors of some sizes (see "A piece or a finish for some sizes of floor"). Each word may be given once.
- `<desk entry> north|south`: the catalog's `desk` is a desk. It takes only `north` or `south`, and none of `optional`, `wall`, `band`, `sort-south`, `from` or `until`.
- `region <name> [gather] [wander <share>]`: a named box of floor. `gather` makes it a gathering area, and `wander` gives it a share of the aimless strolling, from 1 to 1000. See "Regions".
- `finish <entry> [sorted [<lead>]] [from <w>x<h>] [until <w>x<h>]`: a flat area painted under everything, such as a rug. The entry must be one of the catalog's area entries. `sorted` draws it among the pieces instead, and the lead, from 0 to 99, moves where it sorts that many rows north. `from` and `until` lay it only on floors of some sizes, as they place a piece. Like a region, a finish must be drawn as one filled rectangle in each panel, so two rugs need two characters, even where their lines read the same. See "Furniture".

Every character the legend gives must be drawn by some grid, or placed by a `@place` line. A legend line that nothing uses is an error, so that a typo in a grid doesn't leave a dead entry behind. Only `floor` and `blocked` are exempt, because a file may need neither.

A comment line inside the legend is a comment, with one exception: a line that begins `#`, then a space, then `floor`, `blocked`, `region`, `finish` or the name of a catalog entry reads as a legend line for `#`, and is an error. Word such comments differently.

### `@lane <region> [<n>%]`

Names the region that is the walking lane. It is required, and a file has one. The name must be a region in the legend. A percent after it makes the lane that share of the floor's height, never fewer rows than drawn (see "A lane that grows with the floor").

### `@wall <region> <north|south|east|west> [door <percent>]`

Puts a wall along one edge of a region, with at most one door. See "Walls and doors". A file may have any number of walls.

### `@desks drawn|written|pods`

Says how the desks are numbered. `drawn`, the default, numbers them by where they stand once the file is stretched to the pane: top to bottom, then left to right. `written` numbers them in the order the file writes them, as pieces are ordered (see "Furniture"): furniture layer by layer and `@place` line by line, then top to bottom and left to right within a layer. Use `written` when the desks must be numbered in an order of your own. `pods` numbers them tile copy by tile copy (see "Desks numbered pod by pod"). Agents keep the number of their desk, and every even-numbered desk has a filing cabinet. A file has one `@desks` at most.

### `@apron`

Draws the carpet apron as well as the floor. The apron is the strip of carpet, four pixels tall, between the bottom of the north wall and the floor's first row. Agents walk on it, but nothing a file draws can stand there unless the file says `@apron`. With `@apron`, the first four rows of every grid are the apron, and the floor starts at row 4. Their row marks must be `=`, because the apron never grows, and a panel needs at least one row of floor below them. With panels stacked (`@frame rows`), only the first panel the frame names holds the apron; with panels side by side, every panel does.

Everything else reads as before: a piece stands with its pivot on its cell, and a blocked cell is blocked. Use it for a tall piece against the north wall whose pivot is above the floor's first row: a fish tank or a tall plant whose middle is on the apron while its foot is on the floor. Use it as well for blocked floor that reaches onto the apron. The apron's rows count towards the file's drawn size, but not towards the floor: a file with `@apron` drawn 24 rows tall needs a floor 20 rows tall. A region or a finish must stay on the floor below the apron. A piece on the wall or the band is still written in the first row, now the apron's.

Here is a small file that uses `@apron`, `@desks written` and `@place`:

```
@layout nook
# nook: a fish tank against the north wall, two desks numbered in the
# order they are placed, and a lane.

@apron
@desks written

@legend
  .  floor
  D  desk south
  F  fish_tank
  p  printer
  w  region work wander 1
  l  region lane

@lane lane

@panel main
@cols  =================1======================
@layer regions
=  ........................................
=  ........................................
=  ........................................
=  ........................................
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
1  wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
=  llllllllllllllllllllllllllllllllllllllll
@place F 8 3
@place D 21 10
@place D 3 10
@place p 30 20
```

The fish tank's middle is on row 3, the apron's last row, so its foot stands on the floor. The desk at column 21 is desk 0, because it is placed first, though the desk at column 3 is further west. The file has no furniture layer: the `@place` lines place everything.

### `@place <char> <col> <row> [<n>]`

Places one piece or desk, as if its character stood in that cell of a furniture layer: column `<col>` and row `<row>` of the panel's grid, counted from 0. Under `@pieces numbered`, a piece's line ends with its number, its place in the file's order of pieces (see "Pieces in an order of your own, across panels"); a line takes a number only then. It moves, stretches and copies with its column and row exactly as a character in that cell would. It belongs to the panel above it, after the panel's `@cols`, and may come before, between or after its layers. The character must be a piece or a desk in the legend. A piece on the wall or the band is placed in row 0.

Each `@place` line is a block of its own in the furniture's order, as a furniture layer is (see "Furniture"). Use `@place` where two pieces share a cell, which one grid cannot draw; where pieces must come in an order of your own, since the order decides which stops agents visit in turn and which piece is drawn over which; and in a file a program writes.

### `@pieces numbered`

Orders the pieces placed by `@place` lines by the numbers their lines end with, across panels. A file has one at most. See "Pieces in an order of your own, across panels".

### `@fallback <layout>`

Names another built-in layout to use where this one does not fit the pane, or where the office it makes there comes out sealed (see "Optional pieces"). It is optional, and a file has one. The fallback may have a fallback of its own, and the office tries each in turn. Where none fits, or the layout has no fallback, the pane reads "too small". The names are checked when the program loads its layouts: a fallback that names no built-in layout, or fallbacks that lead round in a ring, stop the program as it starts.

### `@exact <w>x<h> <layout>`

Names another built-in layout to use on the one pane whose floor box is exactly `w` by `h`. A file may have any number, one a size. See "A drawing for one pane".

### `@panel`, `@cols`, `@layer`

`@panel <name>` starts a panel. Directly under it, `@cols <marks>` gives one mark for each column, once. Then come the layers, each opened by `@layer regions` or `@layer furniture`, and any `@place` lines. A panel needs a regions layer, and a furniture layer or at least one `@place` line.

Every row of a grid is the row's mark, one or more spaces, then the cells, one character for each column. Rows have no tabs. All the layers of a panel have the same number of rows, and the same row marks, row for row. The row marks of the panel's first layer are the panel's row marks.

A grid's rows run unbroken. A blank line, or a line holding only a comment, ends a grid. A blank line before the first row is fine.

A regions layer holds floor, blocked floor, regions and finishes. A furniture layer holds floor and pieces. A panel may have several layers of either kind. The usual reason for a second regions layer is to lay a finish or blocked floor over regions drawn in the first, without breaking the regions' rectangles.

### `@frame`

`@frame <columns|rows> <panel>:<weight> ...` says how several panels share the floor. A panel may take `<panel>:<n>%` in place of a weight. See "Panels and the frame". A file with one panel needs none.

## Stretch marks

The marks of `@cols`, and of the first character of each row, say how a drawing grows to fill a pane. There are three kinds, and a tile mark may be a cut:

- `=` is fixed. It is drawn once.
- A digit from `1` to `9` is a stretch mark. The digit is its weight. The more weight, the larger a share of the extra space it takes.
- `t` is a tile mark. A run of `t`s in a row is one tile, and a tile grows by whole copies.
- `T` is a tile mark too, and a cut: a last copy of its tile may end after it (see "A tile that ends part-way"). A run of `t`s and `T`s is one tile.

Each axis of each panel needs at least one stretch mark: the columns, and the rows of the first layer. Tiles do not count.

A panel's drawn size is its smallest size, with every column and row once. A pane larger than that has extra pixels on each axis. Say a panel has `E` extra columns:

1. The tiles take whole copies, turn by turn. Going round the tiles in order, each takes one more copy if a copy still fits in what is left of `E`. A tile whose next copy does not fit is passed over, and the round goes on with the tiles that still fit, until no tile's copy fits.
2. A tile with a cut takes a partial copy, tile by tile in order, up to the furthest of its cuts that fits in what is left.
3. What is left goes to the stretch marks by weight. Each gets `floor(left * weight / total)` extra copies of its column, where `total` is the sum of the weights. The pixels still left after that go one each to the stretch marks, in order.
4. A fixed column appears once, a stretch column appears `1 +` its extra copies, and a tile's columns appear once for each copy, the copies side by side, a partial copy's columns last.

Rows grow the same way.

Here is one row of a panel growing by 5 columns. The row has seven columns. Column 1 is a stretch column, columns 4 and 5 are one tile of two columns, and the rest are fixed.

```
marks:   =1==tt=
regions: aaaaaaa
pieces:  .P..p..

grown by 5 columns (the tile takes two copies, 4 columns;
the 1 left goes to the stretch column):

regions: aaaaaaaaaaaa
pieces:  .P...p.p.p..
```

The tile has one copy to start with and takes two more, which uses 4 of the 5 extra columns, because a copy of two columns still fits twice. The one column left, which no copy of the tile fits in, goes to the stretch column.

Weights are from 1 to 9: the mark is a single digit, and a `0` is an error.

What repeats and what stays:

- A region or a finish repeats with the column or row it is drawn in, so a region grows.
- A piece or desk in a stretch column or row stays in its first copy. The `P` above is still drawn once, and the stretch column's new copy is plain floor.
- A piece in a tile is copied with every copy of the tile. The `p` above is drawn three times.
- A piece in a fixed column appears once. It moves when stretching columns west of it grow.

Use tiles for something that should repeat as the pane grows, such as a row of desks. Use stretch marks for floor that should only get larger, such as a lane.

## Panels and the frame

A panel is a box of the floor with its own columns, rows and layers. A file with one panel gives that panel the whole floor.

Use two panels when two parts of the floor need different stretching along the same axis. Say a lounge is walled off at half the floor's height, and the desks beside it repeat as a tile every 36 rows. One set of row marks cannot describe both: the lounge wall's row would be copied with every repeat of the desks, or would jump as desks are added. Two panels give each part its own row marks.

A `@frame` line says how the panels share the floor:

```
@frame columns rooms:1 desks:2
```

`columns` puts the panels side by side, in the order written, west to east. `rows` stacks them, north to south. Each panel is named with a weight from 1 to 9, or a percent (see "A panel's share as a percent"). Along the frame's axis, each panel gets its drawn size plus a share of the extra space, divided by weight as stretch marks divide it. Across the axis, each panel gets the whole floor. Every panel must be in the frame, and each only once. A file of two or more panels needs a `@frame`. Panels do not nest.

The built-in `open-floor` layout is the worked example of this. It is a plain open office, drawn 94 characters wide and 48 rows tall, in two panels with `@frame columns west:1 work:9`: the `west` panel on the left, 30 columns wide, and the `work` panel beside it, 64 columns wide. The work panel takes nine parts in ten of any extra width.

- The `west` panel holds the lounge under the windows (a gathering area, with a couch, a floor lamp and a side table), the pantry below it (a counter pinned to its west side, and a snack shelf), and the lane at the foot of the panel, with a printer and a vending machine. Nothing in it tiles. Its last column stretches, so extra width widens all three rooms, and the last row of the pantry stretches, so extra height deepens the pantry.
- The `work` panel holds the desks, as facing pairs: a south desk above and a north desk 14 rows below it, in each of two tile columns. The tiles grow by whole copies, so a larger pane seats more desks. The lane runs along the south, shared with the west panel's, and the 14 columns at the east end stay empty for the elevator's threshold.
- A bookshelf hangs on the north wall, and plants stand in the corners of each room as optional pieces.
- `@wall pantry east door 50` puts a wall on the pantry's east side, with a door halfway along.

The legend is shared by the panels, so `D` means the same desk everywhere. This is `open-floor`'s legend, word for word:

```
@legend
  .  floor
  D  desk south
  d  desk north
  C  lounge_couch north
  L  floor_lamp
  T  side_table
  K  pantry_counter_small
  S  snack_shelf
  p  printer
  v  vending_machine
  P  plant optional 1
  Q  plant optional 2
  R  plant optional 3
  B  bookshelf wall
  a  region lounge gather wander 3
  f  region work wander 4
  m  region pantry wander 2
  l  region lane
  r  finish runner

@lane lane
@wall pantry east door 50

@frame columns west:1 work:9
```

Here is a cut-down picture of the work panel's grids. Each real grid is 64 cells wide and 48 rows tall, and `...` stands for rows and cells left out, so this is a picture and not a file. The `t` marks are the two tile columns and the tile rows. The `1` marks are the stretching column and row.

```
@panel work
@cols  ====tttt...tttt=tttt...tttt1==============
@layer regions
=  ffff...ffff
...
t  ffff...ffff      the work region (f), above
1  ffff...ffff
=  llll...llll      the lane (l)
@layer furniture
=  B...........      the bookshelf, hung on the wall
...
t  ....D......D.     a south desk in each tile column
...
t  ....d......d.     and the north desk of each pair
...
```

The two panels have different row marks, so the pantry's stretch row and the work panel's tile rows each decide alone where extra height goes. That is the reason for two panels here: one set of row marks could not both grow the desks by whole copies and let the pantry stretch.

**What it fits.** The smallest pane `open-floor` fits is 94 by 68 pixels (94 terminal columns by 35 rows, as a terminal cell is one pixel wide and two tall, and the footer takes a row). Below that, it has no fallback, so the pane reads "too small". It seats these desks, counted by building it at each size:

| Pane in pixels | Terminal columns by rows | Desks |
|---|---|---|
| 94 by 68 | 94 by 35 | 4 |
| 100 by 78 | 100 by 40 | 4 |
| 120 by 90 | 120 by 46 | 6 |
| 168 by 116 | 168 by 59 | 20 |
| 226 by 148 | 226 by 75 | 28 |

A region may be drawn in more than one panel. In each panel its cells must make one filled rectangle, and its parts in the panels must join into one box.

## Regions

A region is a named box of floor. Draw it by giving every cell of the box its character in a regions layer. In each panel, a region's cells, across all regions layers, must be one filled rectangle. A hole, or a second separate piece, is an error. Use a second regions layer to draw something over a region, so that the region's own layer stays unbroken.

A region has a role, given in the legend, and a region may have several:

- **The lane.** The region `@lane` names. It is where agents walk, and the router prefers it. Draw a `runner` finish over it to mark it on the floor.
- **A wander zone.** `wander <share>` makes the region a place where agents amble. The share, from 1 to 1000, is its weight against the other wander zones. A file with no wander region gets one wander zone, the whole floor.
- **A gathering area.** `gather` makes every chatting stop inside the region one chat group, so agents who rest there talk to each other. A piece that never chats, such as the phone booth or the standing desk, stays out of the group even inside the region. The lounge in the example above is a gathering area with a couch.

A finish is not a region and has no name. Walls are declared on regions.

## Walls and doors

A wall runs along one edge of a region. Declare it with `@wall`:

```
@wall lounge east door 50
```

This puts a wall on the east edge of the region `lounge`, with a door 50 percent of the way along the edge. The percent is from 0 to 100. Leave `door <percent>` out for a solid wall.

Rules:

- A wall has at most one door.
- A region has at most one wall on each side.
- Two regions that share an edge share one door: written on both, it is one door at one place. Giving them two different doors is refused.
- Two walls on the same line that overlap without being the same run are refused, because one's solid run would cover the other's door.
- Walls that touch end to end are two walls, a door each.
- A wall that reaches the floor's south or west edge runs on to the edge of the canvas.

## Furniture

Furniture is the catalog's pieces: desks, plants, a printer and the rest. A legend line names an entry from the catalog and says how it stands. The catalog is in the next section.

**Placing a piece.** A piece is placed by one character in a furniture layer. The character's cell is the piece's anchor, and the anchor is the piece's pivot. A piece with a `center` pivot stands with the middle of its art on the cell. A piece with a `top-left` pivot stands with the top-left corner of its art on the cell. The table below gives each piece's pivot. A desk is `top-left`, so the cell of its character is the corner of the desk. Every piece must lie on the floor, so leave room around the edges.

**Facing.** The facing is the word after the entry in the legend: `north`, `south`, `east` or `west`. It defaults to `south`. Which facings a piece may take depends on its kind:

- A desk faces `north` or `south`. A north desk whose seat cannot be reached turns to face south.
- A stop or a body (see below) faces any of the four ways.
- Any other piece, decor with nothing to rest at, faces `south`. In the catalog today, no decor may face another way.

**Stops and bodies.** An agent can rest at two kinds of piece. A stop is a place to stand or sit, such as the printer or the vending machine, where an agent walks over and stays a while. A body is a piece with seats, such as a couch: the agents rest at its seats, and the seats are placed by placing the body. The seats are written for a body facing south and turn with it. A couch placed facing north seats people facing north, which draws them from behind.

A seat cannot be placed on its own. The entries that are only a seat, `couch_seat`, `meeting_sofa_seat` and `island_stand`, are refused in the legend: place their body, `lounge_couch`, `meeting_sofa` or `kitchen_island`.

**Desks.** Place the `desk` entry with `north` or `south`. Each desk character in a furniture layer is one desk, and a desk's 14 by 8 art must lie on the floor. Desks are numbered by their position once the file is stretched to the pane: top to bottom, then left to right, unless `@desks written` numbers them in the order the file writes them, or `@desks pods` tile copy by tile copy. The office draws a desk's own chair and filing cabinet.

**How much room a desk takes.** A desk's art is 14 pixels wide and 8 tall, with its top-left at the cell. The agent sits on the desk's south side at a south-facing desk, with its feet 4 rows below the desk's top, so inside the desk's art, and a column within 2 of the desk's middle. At a north-facing desk the agent sits behind the desk, with its feet 12 rows below the desk's top, 4 rows below its bottom edge. The office adds more art of its own. Desks are numbered from 0, and it stands a filing cabinet, 4 wide and 6 tall, with its top level with the desk's and one clear column west of it, beside every even-numbered desk (0, 2, 4 and so on); a cabinet that would run past the floor's last row is left out. It also puts a task chair, 8 wide and 5 tall, behind every north-facing desk, from 6 rows below the desk's top to 10 rows. So leave at least 5 clear columns west of an even desk, and for a north-facing desk about 5 clear rows below its art for the chair and the agent, so that an agent can reach the seat. A desk placed closer than that to a wall, a piece or another desk can seal the floor. Other pieces come in the order the file writes them: each furniture layer and each `@place` line is a block, the blocks come in the order the file writes its panels and their layers and lines, and within a furniture layer the pieces come top to bottom, then left to right. `@pieces numbered` orders them by number instead, across panels. That order decides which stops agents visit in turn and which pieces go first where two are tied for a place, so the same file at the same pane always gives the same office.

**Optional pieces.** `optional <rank>` marks a piece that may be dropped. An optional piece whose footprint, the ground it blocks, would overlap the footprint of a piece that stays is dropped first: a desk stays, and so does every piece with no `optional`. Of two optional pieces on one patch of ground the lower rank is dropped, and of two of the same rank the one that comes later in the file's order (see "How much room a desk takes"). Only footprints count. Pieces whose footprints touch without overlapping both stay, and so does a piece whose art merely covers another's base, which is drawn standing in front of it; a piece with no footprint, or one on the band, never makes another drop. Stretched to some panes, a file can bring two pieces onto one patch of ground, such as a plant onto a printer placed `from` some size; there the plant is dropped. Then, if the floor is sealed, so that a pocket of it is cut off from the elevator or an agent cannot reach a desk's seat, the office drops every piece of the lowest rank at once, and tries again with the next rank if it is still sealed. A dropped piece is gone entirely: its art, its footprint and its place to rest. If the floor is still sealed once every optional piece is gone, the file is refused at that pane size. A piece with no `optional` is never dropped, even where it overlaps another: draw such pieces apart. Plants are the usual candidates. A desk cannot be optional.

**Wall pieces.** `wall` hangs a piece on the north wall. Write its character in the first row of the furniture layer. Only its column counts, and the piece hangs with the bottom of its art on the wall's lowest row. A wall piece in any other row is an error. A piece whose art would cross the neon sign, the elevator door or the exit sign over the door is dropped, before anything is built from it: no art, no footprint, no place to rest. Keep a wall piece clear of the door's columns and the sign's, at every pane width the file fits. A stop or a body cannot hang on the wall, because its rests would be above the floor. A desk cannot hang either. The office hangs its own exit sign over the elevator door, so a file has no need to place one.

**Band pieces.** `band` hangs a piece higher than `wall`: on the window band, with the bottom of its art two rows above the band's lowest row, where the built-in office hangs its notice boards. Write it in the first row, as a wall piece; only its column counts. Use it for a board that should hang among the windows rather than at the foot of the wall. Like a wall piece, it is dropped where it would cross the neon sign, the elevator door or the exit sign, and a stop or a body cannot hang there. It is dropped as well where it would come within a column of a piece on the wall, as the built-in office's notice boards keep clear of its wall decor. A piece is on the wall or on the band, not both. A pane too short for the piece's art above the sill refuses the floor at that size.

**Sorting south.** Agents sitting on a couch are drawn over it or behind it by the row they sort at. A piece agents sit on sorts at its sitters' row, so it is drawn over them where we see its back. `sort-south` sorts it at its art's south row instead, under the agents it ties with there, as the built-in office's lounge couch, which faces the windows, is drawn. Use it for a couch seen from behind whose sitters should be drawn over its back. Only a piece agents sit on takes it: the lounge couch, the meeting sofa, and any stop where agents sit.

**Finishes.** A finish is a flat area painted under everything: a rug under a couch, a mat at a door, a runner along the lane. A finish is written `finish <entry>` in the legend, with an area entry: `area_rug`, `doormat` or `runner`. Draw it in a regions layer, usually in a second one over the regions it covers. Like a region, a finish must be one filled rectangle in each panel: a finish with a hole, or in two separate pieces, is an error, so use one character for each rug. Area entries cannot be placed in a furniture layer.

**Sorted finishes.** `finish <entry> sorted` draws a finish among the pieces instead of under everything: it sorts at its top row, so a piece that sorts north of that row is drawn under it and one south of it over it, and agents standing on it at that row are drawn over it. `sorted <lead>` sorts it that many rows north of its top row. Use it for a rug that should cover the foot of a piece standing on its edge, as the built-in office's meeting rugs do, or, with a lead, for a rug that lies under a couch's back, as its lounge rug lies two rows north of its top.

**What the floor refuses.** Once the file is stretched to a pane, the floor is checked, and these are refused at that size:

- A piece or a desk whose art is not on the floor.
- A piece or a desk that covers the cell in front of the elevator, or a blocked cell that does.
- Two seats or stops that are on one cell.
- A floor with a pocket sealed off from the elevator, or a desk whose seat cannot be reached, that dropping every optional piece does not open.
- A wall with two different doors on one run, or two overlapping walls of different runs.

At a pane smaller than the file's drawn size, or where the floor is refused or comes out sealed, the office uses the `@fallback` layout, and that layout's fallback in turn. With none that fits, the pane reads "too small", as it does for a pane under the minimum size. It never draws half a floor.

**Limits.** A stretch weight, and a weight in a `@frame`, is from 1 to 9, and a percent in a `@frame` from 1 to 99. A `@place` cell is at most 1024 in either direction, as are the sizes `from` and `@exact` give. A floor that comes out over 1024 pixels on a side is refused, because no pane is that large. A file whose tiles copy more than 16384 desks and pieces, or more than 16384 blocked boxes, at one size is refused at that size.

## Following the pane as today's office does

These fixed words let a drawing follow rules of the built-in office that stretch and tile marks alone cannot say. Each says one thing and takes no formula, and a file that uses none of them reads exactly as before.

### A panel's share as a percent

In `@frame`, `<panel>:<n>%` gives a panel `floor(box * n / 100)` of the frame's box along its axis, `n` from 1 to 99. `box` is the floor's whole width, or, with the panels stacked, its whole height, the apron's rows among it where the file has `@apron`. The panels with a weight share what the percent panels leave: each takes its drawn size, and the rest goes by weight. At least one panel has a weight, and the percents add up to less than 100.

Use it where a part of the floor keeps a fixed share of the pane whatever the rest holds. The built-in office's left column is a percent of the width, 28 on floor 0:

```
@frame columns west:28% desks:1
```

On a floor 226 wide, `west` is `floor(226 * 28 / 100)`, 63 columns, and `desks` the other 163. Inside its share a panel stretches and tiles by its own marks. A pane where a percent panel's share is narrower than its drawing does not fit the file, as a pane smaller than the drawing does not, and the `@fallback` is tried. The smallest pane a file fits is the smallest from which every larger one gives each panel its drawn size: with two percents, what the panels with a weight are left need not grow with every pixel.

### A tile that ends part-way

A `T` in a tile is a cut: a last copy of the tile may end after it. Once the tiles have taken their whole copies, each tile with a cut takes one partial copy, up to the furthest cut that fits in what is left, before the stretch marks share the rest. What stands in the partial copy's columns is copied with it: pieces, desks, `@place` lines, regions and finishes. What stands past the cut is not.

Use it for things that arrive a part at a time, as the built-in office's desk pods arrive half a pod at a time. Here is a row whose tile, five columns, is cut after its third:

```
marks:   =ttTtt1
pieces:  .p...q.

grown by 8 columns (one whole copy takes 5; the 3 left reach the cut, so a
partial copy of the tile's first 3 columns follows, and the stretch column
gets nothing):

pieces:  .p...qp...qp...

grown by 7 columns (the 2 left are short of the cut; they go to the stretch
column):

pieces:  .p...qp...q...
```

A tile may hold several cuts. A cut stands inside its run, not at its end, where a copy cut after it would be a whole one, and a tile written all in `T` is a plain tile. Rows take `T` as columns do, and a tile cut on both axes copies its corner as whole copies do.

### A piece or a finish for some sizes of floor

`from <w>x<h>` after a piece's or a finish's entry in the legend places it only where the floor box is at least `w` wide and `h` tall, each from 0 to 1024: 0 is any. `until <w>x<h>` places it only where the floor box is narrower than `w` or shorter than `h`, a 0 never ending it: `until 108x0` is up to 107 wide on any height. So `from A until B` reads as a range, from a floor at least A until a floor at least B, and `until` must reach past `from` on one axis at least. The floor box is the floor below the north wall, without the apron's rows: on a bare pane, the pane's width, and its height less the wall's. Elsewhere the piece, every copy of it, is left out before anything is built from it, so it leaves no art, no ground and no place to rest; a finish outside its sizes is not laid, and the floor under it is what the other layers draw there.

Use them for a piece that only fits, or only belongs, on floors of some sizes. The built-in office shows its printer, its fish tank and its kitchen island each from a size of its own, its lounge rug from 69 wide, and on floor 0 the coat rack beside the meeting room's east chair from 75 wide until the trio's chairs arrive at 108, then again from 140, which takes two characters:

```
@legend
  p  printer from 120x60
  F  fish_tank from 113x0
  u  finish area_rug from 69x0
  k  coat_rack from 75x0 until 108x0
  K  coat_rack from 140x0
```

A desk takes neither: a desk is there where its tile copies it.

### A lane that grows with the floor

`@lane <region> <n>%` makes the lane `floor(H * n / 100)` rows tall on a floor `H` rows tall, `n` from 1 to 99, and never fewer rows than it is drawn. `H` is the floor box's height, the floor below the north wall without the apron's rows, as `from` measures it. The rows the lane gains are added to its first row, and come out of the rows above it: each panel that draws the lane stretches and tiles its other rows in what is left, so the band above the lane is shorter by as much, and whatever stands below the lane's first row keeps its place from the floor's foot.

Use it where the lane should take a share of the floor as the pane grows taller, as the built-in office's lane is a tenth of the floor's height, never under 8 rows: draw it 8 rows tall, and say

```
@lane lane 10%
```

The lane's rows must be fixed, one run of them in each panel that draws it, and its panels side by side: a stacked frame gives the lane's panel its own share of the height, which the lane can't take from. A file's smallest pane is the least from which every panel keeps its other rows' drawn height as the lane grows.

### Pieces in an order of your own, across panels

The pieces come in the order the file writes them, panel by panel, so a panel's pieces all come before the next panel's. `@pieces numbered` orders the pieces placed by `@place` lines by a number each line ends with instead, from 1 to 16384, across panels: the piece numbered 1 first, then 2, and so on. The order decides which stops agents visit in turn, and which piece is drawn over which. Under it, every piece's `@place` line has a number, each number once in the file, and a desk's line has none, since `@desks` orders the desks. Pieces drawn in a furniture layer come after the numbered ones, in the order written.

Use it where the pieces of two panels must interleave, as the built-in office's stops do from 128 pixels tall, its lounge couch in the desks band, then its pantry counter in the left column, then its printer in the band again:

```
@pieces numbered

@panel east
...
@place C 30 14 1
@place p 120 80 3

@panel west
...
@place K 10 50 2
```

### Desks numbered pod by pod

`@desks pods` numbers the desks tile copy by tile copy: whole pods and the row at the foot first, then the part-pods at the east edge. First come the copies that are whole along the columns, top to bottom, then left to right, by where each copy starts, so a row of pods the tile cuts part-way at the foot comes in place, after the pod rows above it. Then come the copies cut part-way along the columns, at the east edge, top to bottom, the corner copy cut both ways last. Within a copy, the desks go in the order the file writes them, as `@desks written` orders them. Desks in no tile come after all the rest, in the order written. A file with `@desks pods` has a tile.

Use it where desks repeat in a tile as pods, and agents should fill one pod before the next, as they do in the built-in office. The built-in `office` drawings do not use it: they tile the last pod, so `pods` would number the tiled desks before the fixed ones and a drawing would not be exact at its own pane; they say `@desks written`. A pod of four desks copied three across and two down is numbered:

```
 0  1 |  4  5 |  8  9
 2  3 |  6  7 | 10 11
------+-------+------
12 13 | 16 17 | 20 21
14 15 | 18 19 | 22 23
```

`@desks drawn` would number the first row of desks 0 to 5. The built-in office numbers its desks the same way but for one case: where the row at the foot has exactly the 8 rows its south desks need and a part-pod stands at the east edge, it numbers the part-pods before the row at the foot.

### A drawing for one pane

`@exact <w>x<h> <layout>` names a built-in layout for the one pane whose floor box is exactly `w` by `h`, each from 1 to 1024. On that pane the named layout is tried first; where it does not lay out there, the file's own drawing is, then its fallback. A file may have several `@exact` lines, one a size.

Use it where a stretching drawing cannot be exact at a pane that matters, such as the panes the built-in office's reference pictures are drawn at: draw that pane on its own, and name it. A 168 by 116 pane's floor box is 168 by 82:

```
@exact 168x82 office-at-168x116
```

The layout named is a leaf: it has no `@exact` or `@fallback` of its own. It must exist, and its smallest floor must fit the floor box it is named for. These are checked when the program loads its layouts, and a mistake stops the program as it starts, naming the line. An `@exact` line does not change the smallest pane a file says it needs.

## The catalog

The table below is the `office` theme's catalog, the `[furniture.<entry>]` tables of `assets/themes/office/pack.toml`. A theme's catalog decides which pieces a layout drawn in it can use (see "What a layout is, and how to choose one"). A legend can name any entry in the table below. The size is the art's width by height in pixels. "Agents use it" says whether an agent can rest there: a stop (a place to stand or sit), a body (seats), or the desk an agent works at. The pivot is `center` or `top-left`, as above.

| Entry | What it is | Size | Pivot | Agents use it |
|---|---|---|---|---|
| `desk` | A work desk | 14x8 | top-left | Yes, the home desk |
| `desk_chair` | A desk chair | 8x5 | top-left | No |
| `filing_cabinet` | A filing cabinet | 4x6 | top-left | No |
| `lounge_couch` | The lounge's couch, three seats | 20x7 | center | Yes, a body |
| `meeting_sofa` | A sofa, three seats | 20x7 | center | Yes, a body |
| `meeting_chair` | A chair, seen from the side | 7x7 | center | Yes, a stop |
| `meeting_table` | A meeting table | 11x5 | center | No |
| `meeting_screen` | A screen for the meeting room | 14x12 | top-left | No |
| `kitchen_island` | A kitchen island, four places to stand | 20x7 | center | Yes, a body |
| `pantry_counter` | The large pantry counter, with coffee | 32x10 | top-left | Yes, a stop |
| `pantry_counter_small` | The compact pantry counter, with coffee | 20x8 | top-left | Yes, a stop |
| `snack_shelf` | A snack shelf | 7x10 | center | Yes, a stop |
| `vending_machine` | A vending machine | 7x13 | center | Yes, a stop |
| `printer` | A printer | 7x8 | center | Yes, a stop |
| `phone_booth` | A phone booth | 7x15 | center | Yes, a stop that never chats |
| `standing_desk` | A standing desk | 8x8 | center | Yes, a stop that never chats |
| `water_cooler` | A water cooler | 4x9 | top-left | No |
| `trash_bin` | A trash bin | 4x5 | top-left | No |
| `coat_rack` | A coat rack | 5x12 | top-left | No |
| `plant` | A plant | 6x7 | center | No |
| `plant_tall` | A tall plant | 6x10 | center | No |
| `plant_flower` | A flowering plant | 6x6 | center | No |
| `plant_succulent` | A succulent | 5x4 | center | No |
| `floor_lamp` | A floor lamp, which lights the room | 4x12 | center | No |
| `side_table` | A side table | 7x4 | center | No |
| `fish_tank` | A fish tank | 14x11 | center | No |
| `tv_stand` | A television on a stand | 10x10 | center | No |
| `whiteboard` | A whiteboard on a stand | 14x11 | center | No |
| `whiteboard_wall` | A whiteboard pinned to the wall, still | 14x11 | top-left | No |
| `bookshelf` | A bookshelf | 8x12 | top-left | No |
| `bulletin_board` | A bulletin board | 10x6 | top-left | No |
| `notice_board` | A notice board | 8x5 | top-left | No |
| `exit_sign` | An exit sign (the office hangs its own) | 5x3 | top-left | No |
| `study_table_end_west` | The study table's rounded west end | 7x15 | top-left | No |
| `study_table_end_east` | The study table's rounded east end | 3x14 | top-left | No |
| `study_table_span` | A span of the study table with a candle, which lights the room | 5x18 | top-left | No |
| `study_bookcase` | A tall walnut bookcase | 10x16 | top-left | No |
| `study_chalkboard` | A chalkboard with a chalk map | 18x10 | top-left | No |
| `study_quest_board` | A cork board of parchment notices | 12x9 | top-left | No |
| `study_banner` | A crimson banner on an iron rod | 7x10 | top-left | No |
| `study_candelabra` | A wrought-iron candelabra, which lights the room | 5x12 | center | No |
| `study_lectern` | A lectern with an open tome | 9x12 | center | Yes, a stop |
| `study_tea_cart` | A tea cart; a visitor leaves with a cup | 10x10 | center | Yes, a stop |
| `study_fern` | A fern in an urn | 7x10 | center | No |
| `study_chest` | A chest with gold bands | 9x7 | center | No |

Three more entries are in the catalog, and a legend may not name them by themselves:

- **`area_rug`, `doormat` and `runner`** are areas. They are drawn over a box, so the legend gives them as `finish area_rug`, `finish doormat` or `finish runner`, and a regions layer holds them.
- **`couch_seat`, `meeting_sofa_seat` and `island_stand`** are seats. They have no art of their own and are placed through their body, so the legend refuses them.

Only the pieces with no seats and no resting place, the entries marked "No" above, can be hung with `wall`.

The `study_*` entries are the study room's (see "The `study-room` layout"), drawn from art of their own; any layout may place them. Three of them are taller than the shortest band, 14 rows: the bookcase, the table's span and its west end. Hung on the band of a pane too short for them, they are refused there.

**Adding a piece with art of its own.** A piece of furniture with new art is data, with no code. Draw its `.sprite` file in `assets/themes/office/sprites/`, in the palette of `assets/themes/office/pack.toml` (add a key to `[palette]` for a colour it lacks). Name it in a `[sprites.<name>]` table of `pack.toml`, with its `frames` and `frame_ms` as an `[animations]` table names a piece's. Then add a `[furniture.<entry>]` table whose `sprite` is that name, with its `visual` the art's size, its footprint, pivot, pad and traits as the entries above have them, and a dwell, pose and chat if agents visit it. A `[sprites]` name is a plain name and no piece's: the pack refuses one that is a piece's or a density variant's, an entry whose `sprite` names neither a piece nor a `[sprites]` table, a frame file it lacks, and a table with no frames or no `frame_ms`. An entry with the `loop` trait plays its frames round and round.

## What makes a file invalid

A file that does not parse is refused with the line of the mistake, counted from 1. An error reads like `@layout "other" is not the file's name, "plain" (line 5)`: the message, then the line in parentheses.

The mistakes fall into groups. The messages below are the real wording. A message also names the value from your file that is wrong, so yours will differ in the quoted parts. Columns and rows named in a message are counted from 0.

**The file as a whole.**

- `the file has no @layout`: add `@layout <name>`.
- `@layout "other" is not the file's name, "plain"`: make the name equal the file's name without `.layout`.
- `is not lowercase letters, digits and '-'`: use only `a` to `z`, `0` to `9` and `-` in a name.
- `the file has no @lane`, `the file has no @panel`: add one.
- `the file is over 256 KiB`, `the file is not UTF-8`: shorten the file, or save it as UTF-8.

**A directive used wrongly.**

- `unknown directive "@door"`: check the spelling against the directives above.
- `@lane comes once`, and the same for `@layout`, `@fallback`, `@frame`, `@legend`, `@desks`, `@apron` and `@pieces`: keep one.
- `@layout takes one name`, `@lane takes one region, and maybe its share of the floor's height, <n>%`, `@wall takes a region, a side and maybe door <percent>`, `@apron takes nothing`, `@pieces takes numbered`: the directive has the wrong number of words.
- `@lane's share is a percent from 1 to 99: @lane <region> <n>%`: write the share as a whole number from 1 to 99 and `%`.
- `@lane's share grows the lane in panels side by side, and @frame stacks them`: lay the panels side by side, or give the lane no share.
- `row 35 of panel main draws the lane, so with @lane's share it is fixed`: mark the lane's rows `=`.
- `@pieces "written" is not numbered`: the word is `numbered`.
- `@desks takes drawn, written or pods`: give one of the three words.
- `@desks "sideways" is not drawn, written or pods`: the word is one of those three.
- `@desks pods numbers the desks tile copy by tile copy, and no panel has a tile`: give a panel a tile, or number the desks another way.
- `@exact takes a floor box's <w>x<h> and a layout's name`, `"168x": @exact's floor box is <w>x<h>, each from 1 to 1024`: write the size as two whole numbers joined by `x`, then the layout's name.
- `two @exact lines name 168x82: one floor box has one drawing`: keep one.
- `@place takes a legend character, a column and a row`: give one character and two whole numbers, the column first, and the piece's number after them under `@pieces numbered`.
- `@place's number is from 1 to 16384`, `number 7 is given twice`: give each piece's line its own number.
- `@place's number needs @pieces numbered`, `with @pieces numbered, a piece's @place line carries its number`, `a desk's @place line takes no number: @desks numbers the desks`: number every piece's line, and no desk's, under `@pieces numbered`, and none without it.
- `@cols belongs to a @panel`, `@layer belongs to a @panel`, `@place belongs to a @panel`: move it below a `@panel` line.
- `this line is not a directive, and no @legend or grid is open to hold it (a grid's rows run unbroken)`: a line stands where nothing can hold it. The usual cause is a blank or comment line in the middle of a grid, which ended it, so the next row has no grid.

**The legend.**

- `a legend line is <char> <meaning>`: each line is one character, spaces, then the meaning. Two characters, or a character alone, give this error.
- `a legend character is a printable character but a space, '#' or '@'`: choose another character.
- `'#' starts a comment and can't be a legend character`: `#` cannot stand for anything. See the comment rule under `@legend`.
- `'D' is given twice`: each character has one meaning.
- `the catalog has no entry "sofa_bed"`: check the name against the catalog table.
- `"up" is not a facing (north, south, east or west), optional <rank>, wall, band, sort-south, from <w>x<h> or until <w>x<h>`: a word after the entry is none of these.
- `a piece is <entry> [north|south|east|west] [optional <rank>] [wall] [band] [sort-south] [from <w>x<h>] [until <w>x<h>], each once`: a word is repeated.
- `from takes <w>x<h>, each from 0 to 1024`, `until takes <w>x<h>, each from 0 to 1024`: the size after `from` or `until` is missing or out of range.
- `until 0x0 is never: every floor is at least that`, `until 75x0 is not past from 108x0, so it is never placed`: make `until` reach past `from` on one axis at least.
- `optional takes a rank from 1 to 9`, `wander takes a share from 1 to 1000`, `sorted takes a lead from 0 to 99`: the number is missing or out of range.
- `a region is region <name> [gather] [wander <share>]`, `a finish is finish <entry> [sorted [<lead>]] [from <w>x<h>] [until <w>x<h>], each once`: the words after `region` or `finish` are wrong.
- `two regions are called "lounge"`: region names are unique.
- `region "lob\x01by" holds a control character`: a region's name is printable characters only.
- `'x' is in the legend and no grid draws it`: remove the line, or draw the character. (`floor` and `blocked` may go undrawn.)
- `printer has no area trait`: `finish` takes only `area_rug`, `doormat` or `runner`.
- `a desk faces north or south`, `a desk is not wall, band, optional or sort-south`, `a desk takes no from or until: a desk is there where its tile is`: a desk takes only `north` or `south`.
- `couch_seat is a seat, placed through its body`: place the body, here `lounge_couch`, instead.
- `runner is an area, drawn over a box, so the legend gives it as finish <entry>`: write `finish runner`.
- `plant faces south, or north too where its entry has flip_back: it has no seats and no dwell`: decor takes no other facing. Remove the facing word.
- `printer is a stop or has seats, so it can't hang on the wall: its rests would be above the floor`: remove `wall`.
- `printer is a stop or has seats, so it can't hang on the band: agents rest on the floor`: remove `band`.
- `notice_board hangs on the wall or on the band, not both`: keep one of `wall` and `band`.
- `plant sorts south of its sitters, and nobody sits on it`: remove `sort-south`, which only a piece agents sit on takes.

**Names that point nowhere.**

- `@lane "hall" names no region`, `@wall "hall" names no region`: the name must be a region in the legend.
- `@wall side "up" is not north, south, east or west`: use one of the four sides.
- `door takes a percent from 0 to 100`: give a whole number from 0 to 100 after `door`.
- `@exact 168x82 names "nope", which is no layout`, `@exact 168x82 names "mid", which is no leaf: an @exact drawing has no @exact or @fallback of its own`, `@exact 99x82 names "tgt", whose smallest floor, 100x50, is larger than the floor box it is named for`: name a built-in layout with no `@exact` or `@fallback` that fits the size. These are found when the program loads its layouts, and name the file and the line.

**Panels, marks and layers.**

- `panel main has no @cols before its layers`: put `@cols` right under `@panel`.
- `panel main has no regions layer`, `panel main has no furniture layer and no @place`: each panel needs a regions layer, and a furniture layer or a `@place` line.
- `two panels are called "main"`: panel names are unique.
- `@cols comes once a panel`: keep one `@cols` line.
- `@layer takes regions or furniture`: those are the only two layers.
- `@layer regions has no rows`: the layer is empty, or a blank line came before its rows ended.
- `mark 'x' is not '=', '1'-'9', 't' or 'T'`: a mark in `@cols`, or at the start of a row, is none of these.
- `mark 'T' at column 55 ends its tile, where a copy cut after it is a whole one: a cut stands inside a tile run`, and `row mark 'T' ends its tile ...` for a row: move the cut inside its run, or write the tile all in `T`.
- `the columns have no stretch mark`, `the rows have no stretch mark`: give each axis a digit from 1 to 9.
- `with @apron, panel side needs more than the apron's 4 rows: it has 1`: a panel that holds the apron needs a row of floor below it.
- `with @apron, panel side's first 4 rows are the apron's, fixed: row 1 is '1'`: mark the apron's rows `=`, and put the stretch row lower.

**Grid rows.**

- `99 cells, not the 100 @cols gives`: a row has one cell for each mark in `@cols`. Count the row against the marks.
- `a grid row is <mark> <cells>: its mark, spaces, then a character a cell`: put a space after the mark.
- `49 rows, not the 50 of the panel's first grid`: every layer has as many rows as the panel's first. The error names the layer's first row.
- `row mark '3' is not '1'`: every layer carries the same row marks, row for row.
- `a grid holds no tab`: use spaces.
- `'Z' at column 50 is not in the legend`: add the character to the legend. A space among the cells gives this error too.

**The wrong layer, and region shapes.**

- `'D' at column 50 is a piece, which a regions layer can't hold`: move pieces to a furniture layer.
- `'a' at column 50 is a region, which only a regions layer holds`: the same for regions, finishes and `blocked`, which also belong in a regions layer.
- `'B' at column 5 hangs on the wall, so it stands in the furniture layer's first row`, and the same with `hangs on the band`: put it in row 0.
- `region "lounge" in panel main is not one filled rectangle: column 10, row 20 is not it`: the region has a hole, or two parts. Fill the cell named, or draw the other part with another character. A finish gives the same error, worded `finish 'r' (runner) in panel main ...`.

**Placing by line.**

- `@place 'Z' is not in the legend`: add the character to the legend.
- `@place 'a' is a region: @place places a piece or a desk`: the same for floor, blocked floor and finishes, which a regions layer draws.
- `@place 'D' at column 100, row 1 is outside the panel's 100 columns by 50 rows`: columns and rows count from 0, so the last column of 100 is 99.
- `@place 'B' at column 5, row 3 hangs on the wall, so it stands in the furniture layer's first row`, and the same with `hangs on the band`: place it in row 0.

**Frames.**

- `2 panels need a @frame to share the floor`: add a `@frame`.
- `@frame names "nope", which is no panel`, `@frame leaves out panel "side"`, `@frame names "main" twice`: the frame lists each panel once.
- `@frame panel "main:0" needs a weight from 1 to 9: <panel>:<weight>`: write each as `name:weight`.
- `@frame panel "west:0%" needs a percent from 1 to 99: <panel>:<n>%`: write a percent as `name:n%`.
- `@frame's percents sum to 100, which leaves the panels with a weight no room: keep them under 100 together`, `@frame gives every panel a percent: one at least has a weight, to take what the percents leave`: give a panel a weight, and the percents less than 100 between them.
- `@frame takes columns or rows, then <panel>:<weight> or <panel>:<percent>% for each panel`: the first word is `columns` or `rows`.

A file that parses can still be refused when it is stretched to a pane, for the reasons under "What the floor refuses". The test described in the next section stretches each built-in layout to many sizes, so run it after every change.

## The `study-room` layout

`study-room` is a study room in a library: one long wooden table in the middle of the room with agents seated on both sides of it, bookcases along the walls, a chalkboard, a notice board and banners on the north wall over the windows, and a lectern, a tea cart, candelabras, a fern and a chest south of the table. Its pieces are the `study_*` entries of the catalog, drawn in a warm, saturated palette of their own. The north wall, its windows and the floor are the office's own.

The table is the office's desks in facing pairs: a south desk on the far side, whose sitter faces us, and a north desk six rows below it, whose sitter has their back to us, so that the two halves meet like two tables pushed together. The office stands a filing cabinet west of every even-numbered desk; the table's ends and the span after each pair of pairs (`study_table_end_west`, `study_table_end_east`, `study_table_span`) cover them, sort after them, and block the ground between the desks', so nobody walks across the table. `@desks pods` numbers the desks so that the ones with a cabinet are each the west desk of a pair, beside a span or the west end.

The second pair of pairs and its span tile, with a cut after its west desks: a wider pane makes the table longer by four seats a copy, and by two where the last copy ends at the cut. A bookcase, a notice board and a banner hang above each copy, and those that would cross the elevator are dropped. Extra height goes a third to the strip north of the table and two thirds to the floor south of it, and from a floor 70 rows tall a second bookcase stands on each side wall.

It falls back to two smaller drawings of the same room, which the list of layouts you can choose leaves out: `study-room-2`, with one tiling pair of pairs, on panes 67 to 99 pixels wide, and `study-room-3`, a compact room, on panes too short for the others, down to the smallest pane an office lays out on, 55 by 45 pixels. It seats, counted by building it at each size:

| Pane in pixels | Terminal columns by rows | File | Desks |
|---|---|---|---|
| 55 by 46 | 55 by 24 | `study-room-3` | 4 |
| 67 by 68 | 67 by 35 | `study-room-2` | 4 |
| 100 by 78 | 100 by 40 | `study-room` | 8 |
| 168 by 116 | 168 by 59 | `study-room` | 16 |
| 226 by 148 | 226 by 75 | `study-room` | 22 |

Two rules of the floor shaped it. A walkway beside the table's ends is kept clear of any piece's ground, because the router walks a grid of 4-pixel cells: a gap narrower than that, between a bookcase's foot and the table, cuts the floor south of the table off from it, and the office turns the north desks south. And in the compact room the table's far side is only three rows from the floor's top, so the near sitters' seats stay clear of the baseboard.

## The `hawkthorne` layout

`hawkthorne` is the `hawkthorne` theme's own layout: the study room, spaced for that theme's characters, which stand 24 rows tall in a box 20 columns wide, twice the study room's figures (`character_sprite_w` and `character_sprite_h` in the theme's `[room]`). It is drawn from `study-room.layout`, and the file's opening comment says what changed and why.

The table is deeper. Its facing desks stand twelve rows apart, not six, so a sitter facing us shows over the far side, and one with their back to us rests their head on the near side without covering the far desks. The table is made of pieces only the theme's pack has: `study_table_deep_end_west`, `study_table_deep_end_east`, and `study_table_deep_span`, a span west of every facing pair, whose art reaches under the pair and whose candle lights the room. So the desks along the table stand 20 columns apart, a figure's width, and no two sitters overlap. Two desk columns, each with its span, tile, with a cut after the first: a wider pane makes the table longer by two seats a desk column. The floor under the table is blocked, so nobody walks across or under it. Because of those pieces it lays out under the `hawkthorne` theme only (see "What a layout is, and how to choose one").

The room's pieces are the theme's own. The north wall holds a supply counter under the windows, with the room's globe, paper boxes, books and pencil cup on it, after the counter behind the study table in the show's room; the band above it carries a cork bulletin board of flyers. In the north-west corner stands the old desktop, a beige CRT on an oak desk with a short stack of the red encyclopedias, after the computer behind Pierce; the show's unfinished encyclopedia is the stack on its desk, and the bookcases are on the east. The set's tour also names a small TV and an air vent: the TV, a CRT with rabbit-ear aerials on a wheeled cart, stands by the north wall west of the counter, and the vent, a floor grate in the door's greys, lies beside the table's west end, flat and walked over. The west strip is the lounge, two 5-wide couches after the game's `couch2.png`, three cushions each, facing each other across a 3-wide coffee table with a gap each side on a rug, one seat each in profile, with a two-column gap to the study table and an aisle north and south, the lounge high on the west wall. The east bookcases are the study room's, recoloured in the show's light oak, with the game's tall plant before them; the study room's fern is the game's potted plant, and the desk chairs are its red chairs. The chest, the lectern, the tea cart and the candelabras are the study room's. A red chair stands at each end of the table, drawn into the end pieces; they are decoration, not seats, so no sitter lands inside the tabletop. The table's desk columns still tile and grow with the pane.

It falls back to `hawkthorne-2`, which the list of layouts you can choose leaves out: the same table, one desk column tiling, its far side three rows from the floor's top, on panes too narrow or too short for `hawkthorne`. The smallest pane it fits is 64 by 78 pixels, 64 terminal columns by 40 rows: the theme's door, taller than its characters, makes the wall at least 32 rows deep, and the table and its seats need 46 rows of floor below the wall. Smaller panes, such as 63 by 40, 64 by 39 or 80 by 24 cells, read "too small", where `study-room` and `office` still draw. It seats, counted by building it at each size:

| Pane in pixels | Terminal columns by rows | File | Desks |
|---|---|---|---|
| 64 by 78 | 64 by 40 | `hawkthorne-2` | 2 |
| 100 by 78 | 100 by 40 | `hawkthorne-2` | 4 |
| 168 by 116 | 168 by 59 | `hawkthorne` | 12 |
| 226 by 148 | 226 by 75 | `hawkthorne` | 18 |

## The `office` layout

`office` is the office the program used to draw by its own code (this guide and the code call it "today's office"), drawn as layout files. It is the office you get with no layout chosen, and you can also choose it by name like any other (`layout = "office"` or `--layout office`). Unlike a file of one office that every floor shows, it gives each floor the office file of the variant today's office gives that floor: floors 0 to 4 take `office-standard`, `office-senior`, `office-open-plan`, `office-lounge` and `office-dense`, and every other floor, negative ones too, takes what today's table gives it (`layout.VariantName`). It has no file of its own, so `Named("office")` finds none, and it needs a pane as small as the smallest of the five does.

Each of those five is a chain of drawings joined by `@fallback`, each exact at the pane it was drawn at and following today's office as the pane changes with the marks described under "Following the pane as today's office does". `office-standard` also names three drawings of floor 0 with `@exact`, for the floor boxes of the 100x78, 168x116 and 226x148 reference panes, so floor 0 of `office` is today's office exactly there, and the reference images hold over it. The five can be chosen by name as well, each putting its variant on every floor. The numbered fallbacks (`office-standard-2` and so on) and the exact drawings are loadable but not listed among the names you can choose.

Elsewhere `office` is recognisably today's office and often not the same. Over the sweep's panes (up to 320x220 pixels) it seats today's number of desks on 97% to 100% of panes, but every desk stands at today's place in today's order on only about a third, so agents often sit at other desks; the stops agents walk to differ on about half or more (a printer or phone booth missing, a printer or standing desk repeated); and on panes larger than the sweep the desk count often differs too. Some desk rows stand a row off, the lamp beside the couch can be a few columns off, and pieces dealt by today's seeded shuffle stay where they were drawn. `docs/office-files-differences.md` measures this and lists what stays different by design. On panes larger than the sweep (past 320x220 pixels) the files are accepted as they are, and there they mostly seat more desks than the original did. The original office is not in the program: `layout.Compute` stays in the source as the yardstick that the tests and `cmd/layoutgen` and `cmd/layoutdiff` use, and a test checks that the built programs link none of it.

## Starting from today's office

`go run ./cmd/layoutgen` writes today's office at one pane size as a layout file. It takes `--floor` (0 to 9, default 0), `--cols` (terminal columns, default 168), `--rows` (terminal rows, the footer's included, default 59) and `--name` (the layout's name, default `floor-N-CxR`), and one argument, the file to write. For floor 0 on a 168 by 59 pane:

```
go run ./cmd/layoutgen --floor 0 --cols 168 --rows 59 floor-0-168x59.layout
```

`--px WxH` names the pane in pixels instead, a terminal column one pixel wide and a row two tall, and reaches the odd heights rows can't: give it, or `--cols` and `--rows`, not both. Its default name is `floor-N-WxHpx`. For floor 0 on a pane 137 by 121 pixels:

```
go run ./cmd/layoutgen --floor 0 --px 137x121 floor-0-137x121px.layout
```

It prints one line with the pane size in pixels, the number of desks and the number of lines. The layout's name is the file's name without `.layout`, so name the file after the layout.

The file is exact at that pane: it builds the same office as today's, desk for desk and piece for piece. On a larger pane it only grows, at its east and south edges, because every column and row is fixed except the last of each. It is a starting point to edit, not a layout that follows today's office as the pane changes: today's office adds, removes and moves pieces at sizes a layout file has no marks for, and a file written at one size does not.

## Adding a layout

1. Write the file as `assets/layouts/<name>.layout`. The name is lowercase letters, digits and `-`, and the file's `@layout` line repeats it.
2. Run `go test ./internal/scene/blueprint/`. It loads every built-in layout and builds each at many pane sizes, so it finds both mistakes in the file and sizes where the floor refuses it. A mistake in the file is reported with its line.
3. Choose it with `--layout <name>`, or with `layout = "<name>"` in the config, once the binary is rebuilt: layouts are built into the binary.

If a layout cannot fit small panes, give it a `@fallback` that does.
