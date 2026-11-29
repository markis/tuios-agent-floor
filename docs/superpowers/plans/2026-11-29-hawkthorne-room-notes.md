# The Hawkthorne Room, Stage A — Notes

The recipe behind `docs/superpowers/plans/2026-11-29-hawkthorne-room.md`, and the findings of building it on 2026-11-29.

## The source

`src/images/tilesets/greendale-interior.png` in
`https://github.com/hawkthorne/hawkthorne-journey`, at the commit the cast was
read from, `158021f53198dbbb0b7363970ab198057a982229`. The sheet is 264 by 144
pixels, 24-pixel tiles, 11 to a row. Tiles are counted from 1, left to right
then down. The ones this stage uses:

| Tile | What it is |
| --- | --- |
| 3 | The blue wallpaper: a diamond lattice, one pixel thick, on a 24-pixel tile |
| 5 | Blinds: light and dark rows one pixel each, a two-pixel dark frame at the left |
| 9 | The same blinds mirrored, the frame at the right |
| 15 | The purple carpet: a woven diamond in two purples |
| 25 | The blinds with a wider dark margin |
| 28 | The wall's foot: wallpaper over a nine-pixel grey skirting |

The game's study room itself (`src/maps/studyroom.tmx`, 29 by 14 tiles) draws
the wallpaper down to the skirting, the blinds as two banks on the wall, and
the purple carpet across the floor. The room's own furniture is separate
sprite sheets (`images/sprites/greendale/table.png`, `couch.png`,
`chairs.png`, `plant.png`, `tallplant.png`) and is Stage B's.

## The colours

The nine keys, from the game's pixels; U+16A0 to U+16A8 is free of every base
theme's palette.

| Key | Colour | What it is |
| --- | --- | --- |
| U+16A0 ᚠ | `#738ca6` | the wallpaper, its ground |
| U+16A1 ᚡ | `#637a95` | the wallpaper, its diamonds |
| U+16A2 ᚢ | `#898e98` | a blind slat, lit |
| U+16A3 ᚣ | `#676c74` | a blind slat, shaded |
| U+16A4 ᚤ | `#52575f` | the blinds' frame and the wall's skirting |
| U+16A5 ᚥ | `#757a9f` | the carpet, its ground |
| U+16A6 ᚦ | `#676d8b` | the carpet, its figure |
| U+16A7 ᚧ | `#4b4b4e` | the skirting's shadow |
| U+16A8 ᚨ | `#565a63` | the skirting's top edge |

## The recipe

**The carpet.** Tile 15 is 24 by 24 with two colours. Halve it by each 2 by 2
block's most common colour (a tie goes to the ground) into 12 by 12. It is
seamless both ways, because the game's tile is and 12 divides 24.

**The wallpaper.** Halving loses it: the game's lattice puts exactly one dark
pixel in every 2 by 2 block, so the most common colour of every block is the
ground, and the whole wall comes out flat. The lattice's diamonds are 12 game
pixels apart with two-pixel strokes; at half size they are 6 apart with
one-pixel strokes. Draw a 12 by 12 tile where the cell (x, y) is dark when
`|x mod 6 - 3| + |y mod 6 - 3| == 3`, which is a diamond outline of radius 3
around (3, 3) repeated every 6 pixels. Then append four rows of skirting:

| Row | Colour | From tile 28's rows |
| --- | --- | --- |
| 12 | `#565a63` | 15 |
| 13 | `#52575f` | 17-20 |
| 14 | `#52575f` | 17-20 |
| 15 | `#4b4b4e` | 21-22 |

The tile is 12 by 16; `@mark repeat_y 0 11` names the lattice's last row, so a
band taller than 16 rows repeats the lattice above and keeps the skirting at
its foot.

**The blinds.** The game's blinds are one-pixel light and dark rows, which
halving would flatten; they are redrawn. The art is 22 by 80: 22 is the room's
narrowest window (`window_w`), and 80 rows is taller than any window at the
reference panes (17, 28 and 38) and at a 140-row terminal, so a window shorter
than the art drops rows rather than repeating one. Row 0 and row 79 are the
frame; columns 0 and 21 are the frame on every row; the inside is a three-row
period from row 1: a lit slat, a shaded slat, and a row of glass (transparent
between the frame columns). The glass rows show the view; a fully transparent
row would show the wall instead, because `paintFramedWindows` draws glass only
between a row's first and last opaque cells. `@mark stretch_x 10 1` widens the
window at a slat column; `@mark stretch_y 1 1` adds a headrail above a window
taller than the art.

Changed 2026-11-29: the blinds use a four-row period from row 1, a lit slat,
a shaded slat and two rows of glass, for more open windows.

## Findings

**`fit` repeats one row, not the art.** A window taller than the sprite
repeats the row its `stretch_y` names for the whole excess. The first blinds
art was 41 rows, and at a 63-row window (a 116-terminal-row pane) it left a
flat 22-row band in the window. The art is 80 rows now; above that the top
slat thickens into a headrail. A window `tiles` kind would remove the limit,
but it is Go code and this stage is data only.

**`snap --rows` is terminal rows.** A pane's buffer is two pixels a row, so
`--cols 168 --rows 58` gave a 168 by 114 buffer, near the reference's 168 by
116. `--rows 116` gave 168 by 230, which is why the first look at the blinds
was at a window nearly twice the reference's tallest.

**The office's windows are floor-to-ceiling.** The game hangs its blinds in
the middle of the wall. The office's `WindowRows` run from `window_top` to the
trim row, so the blinds fill the window's feet as the study room's arches do.
Shortening them would be a room-geometry change.

**The furniture now stands in a blue room.** The walnut table, the crimson
runner and the candlelight are the study room's, and they stay until Stage B.
The owner should look at a snapshot before Stage B is planned: the room's
surfaces are the game's, but the furniture is not.

**The load test had to learn the room.** `TestTheHawkthorneThemeLoads` held
that the theme's variants were exact copies of the study room's and that every
part but the door was the study room's. Both are now false on purpose. It was
split into three: the theme and its variant names; the variants, which match
the study room's once their names, their surface colors and the office trim and
shadow are set aside; and the parts, of which floor, wall, window and door are
the theme's and the light, sign, clock and signals are the study room's.

**The snapshots.** `go run ./cmd/snap --theme hawkthorne/day --cols 168 --rows
58 --agents 8 --at 2026-11-29T10:00:00Z /tmp/day.png`, and the night variant
with `hawkthorne/night` at `2026-11-29T23:00:00Z`.
