# Credits: the hawkthorne theme

The characters of this theme are the sprites of **Journey to the Center of
Hawkthorne**, a fan game made by **Project Hawkthorne** and its contributors
(https://projecthawkthorne.com/). The game's source, its art and the list of
its contributors are at https://github.com/hawkthorne/hawkthorne-journey (the
contributors are named in its `CONTRIBUTORS` file). The sheets were read from
the repository at commit `158021f53198dbbb0b7363970ab198057a982229`.

The room's wallpaper, blinds and carpet are the game's study room's too, from
the same repository and commit: `src/images/tilesets/greendale-interior.png`,
the tileset of its map `src/maps/studyroom.tmx`. Its plaque and clock are the
game's as well; its door follows the reference the owner supplied, a single
light-grey door with a tall blue window and a lever handle. Its tall plant,
potted plant, red chairs and lounge couch come from
`src/images/sprites/greendale/` (`tallplant.png`, `plant.png`, `chairs.png`,
`couch2.png`). The rest of the furniture is the study room theme's own,
recoloured in the show's light oak and burnt orange; its supply counter, flyer
board and old desktop are original, after the show's study room. Its light is
the study room's.

## License

The game's copyright notice, kept as its `LICENSING.md` gives it:

> Copyright (c) 2012-2014 Project Hawkthorne

The game's original creative assets are licensed under the Creative Commons
Attribution-NonCommercial 4.0 International license, **CC BY-NC 4.0**
(https://creativecommons.org/licenses/by-nc/4.0/), as its `LICENSING.md`
says; its README gives the artwork as CC BY-NC 3.0
(https://creativecommons.org/licenses/by-nc/3.0/). The art in this theme is
adapted from that art and is shared under the same terms: credit to Project
Hawkthorne, a link to the license, a statement of the changes (below), and
**non-commercial use only**. It may not be sold or used for commercial
purposes.

The characters themselves are those of the television series Community. This
theme is fan work, made for personal, non-commercial use, and is not endorsed
by the series' owners or by Project Hawkthorne.

## What was changed

The art here is not the game's sheets as they are. From each character's
sheet (`src/images/characters/<name>/<costume>.png`, cells of 48 by 48
pixels):

- the cells the office's poses need were cut out and **halved**, to half size,
  by `cmd/png2sprite`, which merges near-duplicate colours and takes each 2 by
  2 block's most common colour;
- they were **cut to the office's poses**: each frame cropped to one box with
  the figure centred, the seated poses cut at the waist and lowered onto the
  chair, and a cell of the game reused where the office has a pose the game
  does not;
- they were **re-paletted into `.sprite` text**, one character a colour, the
  colours named in this theme's `pack.toml`;
- the faces, hair, hands and legs were **touched up by hand** where halving
  lost a feature (two eyes, a clear hairline), and some poses were **drawn by
  hand** in the game's colours: the seated and typing hands, the coffee cup,
  the sleeping heads, and the lap of the side view;
- clothes' prints, seams and details were **simplified or redrawn** at half
  size: a print as dots, a seam dropped, ties and goggles redrawn;
- colours the game uses for a pixel or two were **folded** into a near colour
  the character already has, and black hair, beards and brows are drawn in a
  near-black grey, since the outline's black is kept for the outline, the
  eyes and the mouth;
- glasses, eyes and a few props (a guitar, a backpack) were **redrawn** so
  they read at half size;
- a second costume is drawn on its base character's touched-up frames, with
  the costume's clothes redrawn from its own sheet.

The pose each sprite was cut from is named in the sprite file's header. The
recipe, cell by cell, is in
`docs/superpowers/plans/2026-11-28-hawkthorne-theme-notes.md`.

The room's art was changed too:

- the game's wallpaper (its tile 3), blinds (tiles 5 and 9), wall-foot skirting
  (tile 28) and carpet (tile 15) were **cut from its tileset**;
- the carpet was **halved**, each 2 by 2 block to its most common colour; the
  wallpaper's one-pixel diamond lattice and the blinds' one-pixel slats would
  be lost by halving, so both were **redrawn at half size**, the lattice six
  pixels apart and the slats one pixel thick, from the game's colours;
- the blinds, which the game draws shut, are **drawn half open to show the
  office's sky** between their slats: a lit slat and a shaded slat over two
  rows of glass;
- the **door** is the owner's reference, a single light-grey door with a tall
  blue window and a lever handle, drawn in the theme's greys; it swings inward
  on its east hinges for the theme's three frames; the game's **grey clock**
  and its wall panel's grey-blue as the **plaque** were cut or redrawn at half
  size;
- the room's furniture is **the study room's**, recoloured: its walnut and
  desk woods in the show's light oak, its couch in the show's burnt orange,
  its metals in the game's greys, its gold trim in the game's pale panel and
  its reds in the game's maroon;
- the game's **tall plant** (`tallplant.png`) and **potted plant**
  (`plant.png`) were **halved** and quantised to the theme's four sages and
  three browns; the study room's fern became the potted plant, and the tall
  plant stands before the room's east bookcases;
- the game's **couch2** (`couch2.png`) is **cut to two 5-wide vertical
  sections**, three cushions each, in its terracotta, cushion shade and dark
  outline; they face each other across a coffee table, one seat each in the
  middle cushion, the lounge on the room's left;
- the room's **desk chairs** are the game's red chairs (`chairs.png`),
  redrawn at the office's 8 by 5 chair; the chairs at the study table's ends
  reuse that art, over the table's end pieces, whose new seats hold their
  sitters;
- the **supply counter** under the windows is original, 28 by 12 in the room's
  oak, with a globe, paper boxes, books and a pencil cup on top, after the
  counter behind the study table in the show's room;
- the **bulletin board of flyers** (`study_quest_board`'s art for this theme)
  is original, 12 by 9: a walnut frame around cork, pinned with a white notice,
  a yellow handbill, blue and green club flyers and a red poster;
- the **old desktop** is original, 10 by 12: a beige CRT with a green screen
  on an oak desk, its keyboard on a tray, and a short stack of red
  encyclopedias, after the computer behind Pierce in the show's room;
- the **small TV** is original, 8 by 12: a CRT with rabbit-ear aerials on a
  wheeled cart, after the set's tour; and the **air vent**, 6 by 3, is a floor
  grate beside the table in the door's greys;
- the **deep table's** boards (the span and its two ends) are the study room's
  shapes recoloured in the show's light oak, as the desks and chairs are;
- the room's light is **the study room's**, not the game's.
