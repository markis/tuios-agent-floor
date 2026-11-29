# The Hawkthorne Room, Stage C — Notes

The recipe behind `docs/superpowers/plans/2026-11-29-hawkthorne-room-c.md`, and the findings of building it on 2026-11-29.

## The plants

Both sheets are from `src/images/sprites/greendale/` at the same commit as the
cast: `tallplant.png` (24 by 96) and `plant.png` (34 by 70).

1. Halve by each 2 by 2 block's top-left pixel: 12 by 48 and 17 by 35.
2. Quantise each pixel to the nearest of seven colours: the sages `ᚹ`
   `#557a6a`, `ᚺ` `#698880`, `ᚻ` `#719285`, `ᚼ` `#8daa8d`, and the room's
   browns `ᚪ` `#4a3428`, `ᚫ` `#70584c`, `ᚬ` `#8a6a55`. The sheets have 48 and
   40 distinct colours, mostly shades two levels apart; seven keep the leaves'
   shape and lose only the anti-aliasing.
3. The tall plant is used whole, 12 by 48. The potted plant is redrawn at the
   fern's 7 by 10 slot: a pot four rows tall, six rows of sage fronds above it.

## The red chairs

The game's chairs (`chairs.png`, five 24 by 24 chairs) are red-upholstered with
a wooden frame and grey legs. The office's desk chair is 8 by 5, mostly hidden
under the sitter's back, so the game's chair is redrawn at that size: a wood
top row, two maroon back rows, a maroon seat, a wood frame and two legs in the
wood ink.

## The layout

The tall plant's catalog entry is `top_left`, so its cell is the art's
top-left. The layout places it at column 2 on the furniture row of the table's
west end (its local row 17); its 48 rows end at the south strip, and its
footprint, 12 by 3, is at its pot. Its footprint is clear of the chest (which
stands south of it), the lectern and the lane.

The west bookcases (`B` at column 0, on two rows) are removed: the plant's 12
columns cover that wall's width, and a bookcase behind it would be hidden. The
east bookcases stay. The tall plant is `optional 1`, so a pane where the floor
seals can drop it; the room then has no plant at the west, not a broken floor.

## Why the table, couch and chair row are not placed

At half size the game's table is 37 by 27, its couch 35 by 12 and its five
chairs 60 by 12. The room's south strip, between the north-facing sitters'
frames and the lane, is 16 rows deep. The table needs 27 and would cross the
long table's south edge; the couch and chairs would put their sitters' 24-row
bodies over the north sitters' backs (the theme's `seat_render_y_off` is 19).
They need a layout with a lounge, not a piece dropped into this one. That is
the next follow-up.

## The net and the snapshots

The frame net changed in all 30 frames: the tall plant, the potted plant and
the red chairs are in every one.

`go run ./cmd/snap --theme hawkthorne/day --cols 168 --rows 59 --agents 0
--at 2026-11-29T12:00:00Z /tmp/empty.png` shows the plants and the red chairs;
with `--agents 8`, the sitters.
