# The Hawkthorne Room, Stage B — Notes

The recipe behind `docs/superpowers/plans/2026-11-29-hawkthorne-room-b.md`, and the findings of building it on 2026-11-29.

## The door

The game's double doors are four 24-pixel tiles: 45 and 46 the top halves, 56
and 57 the bottom halves, 48 by 48 pixels together. Stage B:

1. assembles them, 48 by 48;
2. halves the lot by each 2 by 2 block's top-left pixel, to 24 by 24 (a 2 by 2
   block's most common colour would blur the diamond edges; the top-left pixel
   keeps them blocky and sharp);
3. crops one column each side, to 22 by 24, so the leaves keep their outer
   frames;
4. adds two rows, a light threshold and a dark shadow, to 22 by 26;
5. maps the game's greys to the door keys by brightness: `ᚱ` under 55, `ᚲ`
   under 85, `ᚳ` under 120, `ᚴ` under 150, `ᚵ` under 160, `ᚶ` above;
6. draws frames 1 and 2 by splitting the 22-wide door at its seam (11 and 11)
   and sliding each leaf 3 and 7 columns outward, filling the opening with
   `ᚷ` (the passage), the threshold rows staying.

`[room] elevator_w` is 22, the window's width, so the art fills the door's slot
instead of leaving two columns of wall each side; `elevator_h` stays 26. The
old oak door, its sprite and its `[sprites]` entry are gone.

Changed 2026-11-29: the owner's reference replaced this door with a single
light-grey leaf with a tall blue window and a lever handle, hinged on its east
side; the recipe above is the double door the stage first built. Its window's
two blues are `ᚽ` and `ᚾ`.

## The plaque and the clock

The plaque is 30 by 8, the neon panel's size: `ᚮ` (the game's pale panel) on
the top row and the west bevel, `ᚴ` on the row's west, `ᚲ` on the east bevel
and the foot, `ᚳ` at the foot's corners, and `ᚸ` (the room's darkest blue) for
the field. The brand is terminal text, drawn by `text.Signs` over the sign's
box, so the snapshots do not show it; the dark field is what it is written on.

The clock is 7 by 7: `ᚴ` for the rim's lit upper west, `ᚳ` for its shaded lower
east, `ᚮ` for the face, `ᚲ` for the centre pin. The hands are drawn over it in
the variant's `office.clock_hand`, from its middle, with the study room's
reaches.

## The furniture

The study room's furniture art is shared: the desks and chair are the study
room's, the bookcase, boards, banner, candelabra, lectern, tea cart, fern and
chest are the office's. Stage B copies each into the theme's `sprites/`,
remaps its pixel tokens, and names them in the theme's pack, so no base theme
moves.

The map, from the study room's palette to the game's:

| Source keys | Colour | New key | Colour |
| --- | --- | --- | --- |
| `ψ`, `Â` | `#3e2710`, `#46230e` | `ᚩ` | `#2f2220` |
| `d`, `Á` | `#5a3818`, `#74401c` | `ᚪ` | `#4a3428` |
| `D` | `#8b5a2b` | `ᚫ` | `#70584c` |
| `O`, `À` | `#b07a42`, `#a8642e` | `ᚬ` | `#8a6a55` |
| `σ`, `ä` | `#c89058`, `#b8862a` | `ᚭ` | `#a88468` |
| `$` | `#969288` | `ᚴ` | `#8e8e90` |
| `Î` | `#3e3c4c` | `ᚲ` | `#3a3a40` |
| `î` | `#706e84` | `ᚳ` | `#676765` |
| `Í` | `#f4ead0` | `ᚮ` | `#c4c3c6` |
| `Ç` | `#d0303c` | `ᚯ` | `#9e4b64` |
| `ç` | `#8c1c2c` | `ᚰ` | `#6a3a4a` |
| `Ä` | `#f4c44a` | `ᚮ` | `#c4c3c6` |

The greens (the chalkboard, the lamp shades, the plants, the book spines), the
blues and purples (book spines, the tea cart), the paper and cork and the
candle flames stay as they are: the game's room has greens, blues and paper
too, and the candles are the room's light.

The deep table's three sprites are the theme's own and were remapped in place.

## The variants

The day variant, and the night's darker equivalent:

| Key | Day | Night |
| --- | --- | --- |
| `office.runner_base` | `#6a3a4a` | `#4a2a34` |
| `office.runner_stripe` | `#9e4b64` | `#7a3a4a` |
| `office.runner_edge` | `#3f2a32` | `#2a1a20` |
| `furniture.wood_top` | `#70584c` | `#4a3a32` |
| `furniture.wood_trim` | `#4a3428` | `#2f2220` |
| `furniture.rug_field` | `#6a3a4a` | `#4a2a34` |
| `furniture.rug_trim` | `#3f2a32` | `#2a1a20` |
| `furniture.rug_accent` | `#9e4b64` | `#7a3a4a` |
| `furniture.magazine` | `#4a6a9a` | `#2a3a5a` |
| `furniture.magazine_trim` | `#2f4a6a` | `#1a2438` |
| `furniture.chair_trim` | `#3a2a22` | `#2a1e1a` |
| `furniture.coffee_cup` | `#e8e6e0` | `#c8c6c0` |
| `furniture.coffee_cup_shadow` | `#b8b6b0` | `#8a8880` |
| `furniture.paper` | `#e8e6e0` | `#c8c6c0` |
| `furniture.paper_shade` | `#b8b6b0` | `#8a8880` |
| `effects.walking_dust` | `#b8b6b0` | unchanged |

The lighting, the sky, the sign's inks and the labels keep the theme's own
day and night.

## Findings

**The sign's brand is not in the pixels.** It is terminal text drawn over the
sign's box by `text.Signs`, so a `snap` PNG shows only the board. The plaque's
field is dark enough for the gold brand; the real office shows it.

**The door's slot is the window's width.** 22. The old oak door was 18, with
two columns of wall either side; the game's door at 22 fills it. `elevator_w`
is the fixture's width, and the art is drawn whole at the fixture's top-left,
so the two must agree.

**The furniture copies are named, not dropped in.** A theme's frame file is
read from its own `sprites/` first, but a base's `[sprites]`/`[animations]`
entry is only re-read when the theme names it; the theme's pack names every
copied piece and animation.

**The load test learned the fittings.** The variants now differ from the study
room's in their furniture group, their runner and the day's walking dust as
well as the surfaces; the room test adds the sign and clock to the parts that
are the game's.

**The frame net moved again.** All 30 frames, their hashes only: the door,
plaque, clock and furniture changed every frame.

## The snapshots

`go run ./cmd/snap --theme hawkthorne/day --cols 168 --rows 59 --agents 0
--at 2026-11-29T12:00:00Z /tmp/empty.png` shows the closed door, plaque and
clock; with `--agents 8`, a walker opens the doors.
