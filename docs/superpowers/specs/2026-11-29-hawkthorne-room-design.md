# The Hawkthorne room: the fan game's study room

Status: started 2026-11-29 at the owner's asking (the follow-up "The game's own room for the hawkthorne theme", `docs/FOLLOW-UPS.md`). Stages A (the room's surfaces), B (its door, plaque, clock and furniture colours), C (the game's plants and red chairs), the left lounge (two couches around a coffee table) and the show's room (the supply counter and its flyer board, the old desktop, the small TV, the air vent and the show's light oak) are built; the game's table, its full-width couch and its chair row are left, as they need a room the layout does not have. The owner has not read this document yet.

## Intent

The `hawkthorne` theme has the fan game's characters in the study room's room. The owner asked for the fan game's own study room, so that the theme is the game's room with the game's cast, not the study room with the game's cast. The game's room is Greendale Community College's study room: blue patterned wallpaper over a grey skirting, closed venetian blinds along the back wall, a purple carpet, a brown bookcase, plants, a round table, a couch and a door (`src/maps/studyroom.tmx`, tileset `src/images/tilesets/greendale-interior.png`).

The office looks at the room from a fixed front view with a receding floor; the game draws it as a single side-on screen. The wall, the windows and the floor map onto the office's north wall and ground almost directly. The furniture does not: the game draws it face-on, and the office needs its top and its footprint.

## Goals

1. The theme's north wall, windows and floor are the game's: its wallpaper lattice over its skirting, its blinds, its carpet.
2. They are at half size, as the cast is: one office pixel for two game pixels. A 24-pixel game tile becomes 12 office pixels; the game's 12-pixel wallpaper diamonds become 6.
3. The tiles are seamless: the wall repeats along the band, the carpet both ways.
4. The office's sky still shows: the blinds hang open enough that the view (the hour's light, stars, sun and moon, and the CPU's clouds) reads between the slats.
5. `office` and `study-room` draw exactly as before; their frame nets, goldens and reference images do not change.
6. The credits say what was taken from the game and what was redrawn.

## Non-goals (the rest of the game's furniture)

- The game's **full-width table, couch and chair row** (`table.png`, `couch2.png`, `chairs.png` as a row). The full couch is 35 by 17 at half size, the table 37 by 27 and the chair row 60 by 12; the lounge uses two 5-column couch sections, and the room's south strip is 16 rows deep, with the long table's sitters' frames in it. The full pieces need a layout with more room. The owner's long table stays (2026-11-28).
- The game's furniture **shapes beyond the chairs, plants and lounge couch**: the study bookcases, boards, banner, candelabra, lectern, tea cart and chest keep the study room's shapes, recoloured; the game's room has no counterpart for the last four.
- The game's side walls (grey stone with black diamonds). The office's room is one north wall; it has no side walls to hang them on.
- The game's objects: its players, doors, vents, the room's own map.
- Reading PNGs at run time. The game's PNGs stay uncommitted; the theme keeps `.sprite` text.

## Anti-goals: it fails even if it works when

- `office` or `study-room` changes by one pixel;
- a seam shows where the wall or the carpet repeats;
- the blinds show no sky at all, so the theme loses the hour;
- the room is refused at load at a pane the old room drew at;
- the copied tiles ship without a statement of what was changed.

## Constraints

- The game's art is CC BY-NC 4.0 (its `LICENSING.md`; its README says 3.0). It needs credit, a license link, a statement of changes and non-commercial use. The existing `assets/themes/hawkthorne/CREDITS.md` carries these; the room is added to it.
- The read source is the repository at the same commit as the cast, `158021f53198dbbb0b7363970ab198057a982229`: `src/images/tilesets/greendale-interior.png`. The PNG is not committed.
- Stage A is data only in the theme: no change to the program's Go. The theme's load test changes, since the variants and three parts are now the theme's own.
- `AGENTS.md` binds: the frame net is a protected record, updated only for this task and shown; lint at 0; `go test -short`.

## What stood in the way (found 2026-11-29)

1. **Halving loses the lines.** The game's wallpaper is a diamond lattice drawn in one-pixel lines on a 24-pixel tile (one dark pixel in every 2 by 2 block), and its blinds are one-pixel light and dark stripes. Halving by a 2 by 2 block's most common colour, as `cmd/png2sprite` does, flattens both: the wallpaper becomes one colour and the blinds become one grey. They must be redrawn at half size, not downsampled. The carpet's weave is two pixels wide and halves cleanly.
2. **A window's art stretches by one row.** `fit` (`internal/scene/paint/background.go`) repeats the single row a window's `stretch_y` mark names for every row a window is taller than the art, and drops rows from that mark for a shorter one. An art a little taller than the window would leave a flat band of one slat in the middle of every tall window. So the art is 80 rows tall: a 140-row terminal's window fits without repeating, and the reference panes (17 to 38 rows) drop slats from under the top frame. A window taller than that gets a deeper headrail.
3. **The office's windows are floor-to-ceiling.** The game's blinds hang in the middle of the wall with wallpaper under them. The office's window rows run from `window_top` to the trim row, and every theme draws its glass that way; the blinds fill those rows. Changing that is a room-geometry change, not a theme's.
4. **The room is front-on, not side-on.** Only the furniture is really side-on. The wall and floor map directly; the furniture is Stage B's work.

## How it is built

- **Three sprites**, in `assets/themes/hawkthorne/sprites/`:
  - `greendale_wall.sprite`, 12 by 16, seamless along the wall. Rows 0-11 are the game's blue diamond lattice at half size: the diamonds six pixels apart, their lines one pixel wide. Rows 12-15 are the skirting, from the game's wall-foot tile (tile 28): its lit top edge, its grey field and its shadow. `@mark repeat_y 0 11` repeats the lattice upward for a taller band; the last row sits on the band's foot.
  - `greendale_carpet.sprite`, 12 by 12, seamless both ways: the game's purple carpet (tile 15), each 2 by 2 block's most common colour, so its weave is a shade darker than its ground.
  - `blinds.sprite`, 22 by 80, the narrowest window wide. The game's blinds are shut; here a four-row period hangs them half open: a lit slat and a shaded slat, then two rows of glass. The frame is the game's dark grey, one pixel on every side; the glass rows keep their side frames opaque so the view shows between them. `@mark stretch_x 10 1` widens a window at a slat column; `@mark stretch_y 1 1` adds a headrail above a window taller than the art.
- **Nine palette keys**, U+16A0 to U+16A8 (Runic), which no base uses: the wallpaper's two colours, the blinds' four greys, the carpet's two purples and the skirting's shadow. The pack's `[palette]` names them under a "the room" heading.
- **The theme's parts** name the sprites: `floor` and `wall` stay `tiles` with the new sprites, and `window` stays `sprite` with `blinds`. The office's window geometry is unchanged, so the wall band, the window slots, the door's slot and the sign's place are as they were.
- **The variants** take the room's colours where a variant still fills a surface flat or computes a piece: `surface.wall`, `wall_trim`, `carpet_base`, `carpet_light`, `carpet_dark`, `window_frame`, `bg_fallback`, the office's room trim and the shadow. Their light stays the theme's own (honey by day, candlelit blue at night).
- **The credits** add the tileset's path and commit, the license, and the changes: the carpet halved; the wallpaper and the blinds redrawn one pixel thick; the blinds left open enough to show the sky; the room's furniture still the study room's.
- **The frame net** is recorded again for the theme's own pixels. The office's and the study room's nets stay identical.

## What is left to the builder

- The blinds' period: a four-row period, two slats and two rows of glass, was the owner's choice on 2026-11-29 for more open windows; the snapshots show it.
- Whether the wallpaper's six-pixel lattice is too busy at a small pane; a 12-pixel lattice at 2px lines is the fallback.
- Stage C's order and art: the furniture's shapes. The candelabras, lectern, tea cart and chest have no counterpart in the game's room; whether they stay or go is the owner's call.

## Stage A, as built (2026-11-29)

Stage A is built, by `docs/superpowers/plans/2026-11-29-hawkthorne-room.md`; the notes file holds the recipe and each finding. What came out differently from the design:

- **The blinds are 80 rows, not about 20.** `fit` repeats one row for the whole excess, so an art only as tall as the tallest reference window (38) would leave a flat band in any taller window; a 41-row draft did, at a 63-row window. At 80 the reference panes and a 140-row terminal drop slats instead.
- **The wallpaper is a hand-drawn lattice.** A 2 by 2 downsample flattens it: every block holds exactly one dark pixel. The 6-pixel lattice, one pixel thick, is drawn from the game's two colours.
- **The load test was split in three.** It held that the variants were copies of the study room's and every part but the door was the study room's. Now the variants differ in the room's colours and the parts in the room's sprites, so the test checks the theme's name and variants, the variants' colours, and the parts one by one.
- **The room's furniture is untouched.** The blue room with the study room's walnut table, crimson runner and candlelight is what Stage A looks like; Stage B is the owner's to start.

## Stage B, as built (2026-11-29)

Stage B is built, by `docs/superpowers/plans/2026-11-29-hawkthorne-room-b.md`. What came out:

- **The door is the owner's reference, 22 by 26.** A single light-grey leaf with a tall blue window and a lever handle, drawn in the theme's greys and blues; `elevator_w` is 22, so it fills its slot. It swings inward on its east hinges: the half-open and open frames show the dark passage widening on the west. The theme's old oak door and its sprite are gone; the game's double doors that stood here in Stage B are gone too, replaced by this reference.
- **The plaque and clock are the game's greys.** The plaque is the game's grey bevel around a field of the room's darkest blue (the brand is terminal text, so the snapshots do not show it); the clock's rim, face and pin are the game's pale panel and greys, with the variant's hands.
- **The furniture is the study room's, recoloured.** Its shape is Stage C's. Its walnut and desk woods are the game's brown ramp, its metals the game's greys, its gold trim the game's pale panel, its reds the game's maroon; the area rug and runner are maroon, the paper and cups cool white. The desks, chairs, bookcases, boards, banner, candelabra, lectern, tea cart, fern and chest are recoloured copies in the theme's sprites; the deep table's own sprites are recoloured in place.
- **The variants differ from the study room's in more.** Besides the surfaces, their furniture group, their runner and the day's walking dust are the room's; the load test sets those aside too.

## Stage C, as built (2026-11-29)

Stage C is built, by `docs/superpowers/plans/2026-11-29-hawkthorne-room-c.md`. What came out:

- **The game's tall plant stands at the east wall.** `tallplant.png`, halved (12 by 48) and quantised to four sages and three browns, stands before the east bookcases' west half (it first stood at the west, before the lounge took that wall). The chest and the lectern stand south of it.
- **The game's potted plant is the fern.** `plant.png`, halved and quantised, redrawn at the fern's 7 by 10 slot at the east; the fern's name and the layout's `F` stay.
- **The desk chairs are the game's red chairs.** `chairs.png`'s red back and seat, in the theme's maroon and brown, at the office's 8 by 5 chair.
- **The layout places the tall plant as an optional piece,** `P`, anchored at its top-left so its 48-row art stands on the south strip; the east bookcases stay and the tall plant stands before them.
- **The table, full-width couch and chair row are not placed.** Their sizes do not fit the room's south strip, and the north-facing sitters' frames occupy the rows in front of it; they need a layout with a lounge, not a piece in this one.

## The left lounge, as built (2026-11-29)

The owner asked for a sitting area on the left of the room: two couches facing each other with a coffee table between them, using the game's `couch2.png`.

- **Two couches, 5 by 20, three cushions, one seat each.** `couch2.png` is 70 by 35; cut to a 5-wide vertical section, its 3 cushions along the length, in its terracotta, cushion shade and dark outline. The west couch's back is on the wall and faces east; the east couch is the mirror, its back toward the study table and facing west; the two face each other with a gap on either side of the coffee table. Each has one seat in the middle cushion, the sitter in profile (`hawk_side_seat`, `pose = "side"`).
- **A 3-by-12 coffee table between them,** on a rug (`q`, the area rug) that runs under the lounge.
- **A two-column gap to the study table** and the aisle north and south keep the strip open and the seats reachable. The lounge sits high on the west wall, its top near the north wall, and the study table stands two columns further east than it did, so the east couch's back no longer touches it.
- **The tall plant moved to the east wall,** before the bookcases; the west bookcases were already gone. The east bookcases, chest, lectern, tea cart and candelabras stay.
- **The layout's seats grow.** The lounge adds two seats at the panes where the main layout fits; the fallback `hawkthorne-2` has no lounge.

## The room around the table, as built (2026-11-29)

The show's map puts a chair on every side of the table, a console along the back wall and the couch area on the left; the room now follows it where the office's furniture lets it:

- **The table still grows.** Its desk columns tile with a wider pane, as before; the two end pieces keep their fixed places. The layout's growth with the screen is unchanged.
- **A red chair at each end.** The map's chairs at the table's ends are the game's red desk-chair art, drawn over each end piece, so the table has chairs on all four sides: the desk chairs along its long sides and these at its ends. They are decoration, not seats: the lounge's east couch stands two pixels west of the west end and the tall plant against the east end, so a sitter in profile centered on an end would sit inside the tabletop (fixed 2026-11-30, at the owner's asking).
- **A console under the windows.** A 20-by-6 sideboard in the room's browns stands along the north wall, the map's back-wall console, behind the far sitters.
- The lounge on the left, the east bookcases, the south pieces and the door are as before.

## The show's room, as built (2026-11-29)

The owner asked for the show's study room as it is described, not only as the map draws it. The description names, besides the table and its eight chairs, the counter of office supplies with a cork board of flyers above it behind Annie and Shirley, the unfinished encyclopedia set and the old desktop computer behind Pierce, the two chalkboards and the two doors, the plant, the clock, the corridor windows, the orange couch and chairs and the light-wood table. The room now takes the ones the office's one north wall can hold:

- **The show's materials.** The room's furniture is the show's light oak, and the couch its burnt orange; the walls stay the fan game's and the show's blue (the description's "beige" is not the set's colour, as its stills and its set plan show), and the carpet the game's purple-blue. The desk chairs stay the game's red chairs (an owner's choice), not the show's pale green ones.
- **The supply counter.** The console under the windows is now 28 by 12, with a globe, a stack of paper boxes, a stack of books and a pencil cup on it, after the counter behind the study table; the far sitters stand in front of it, as they do in the show.
- **The cork board of flyers.** The quest board's art is replaced by `hawk_bulletin_board.sprite`, 12 by 9: a walnut frame around cork, pinned with a white notice, a yellow handbill, a blue and a green flyer and a red poster. It hangs on the band above the counter.
- **The old desktop.** A 10-by-12 desk in the north-west corner, by the west end of the table (Pierce's side in the set plan): a beige CRT with a green screen, its keyboard on a tray, and a short stack of red encyclopedias. The show's unfinished encyclopedia set reads as the short stack.
- **The small TV and the air vent,** which the set's tour names beside the room's two tables, two chalkboards and glass walls: the TV, 8 by 12, a CRT with rabbit-ear aerials on a wheeled cart, stands by the north wall west of the counter; the vent, 6 by 3, a floor grate in the door's greys, lies beside the table's west end with no footprint, so agents walk over it. The tour's glass walls all around and its second table are the room's one north wall and its one deep table: the two tables the show pushes together read as the table's two halves meeting at the span's middle board.
- **The table is the show's light wood.** The deep table's boards, until now the study room's walnut, are recoloured in the show's light oak, as the desks and the chairs already were, so the table reads one wood end to end.
- **Kept from the earlier room:** the chalkboards and the banner on the band, the clock, the plant and the potted plant, the windows and their blinds, the door, the east bookcases, the chest, the lectern, the tea cart and the candelabras. The show's second door and its library double doors are not added: the office's room has one door, and the owner chose it from the reference.

## The rest of the game's furniture, sketched (not approved)

A later plan can:

- **The game's full-width couch, table and chair row**: its couch is 35 by 17 at half, its table 37 by 27 and its chair row 60 by 12; the lounge uses two 5-column couch sections, so the full pieces need a room with more space (or the table moved east). The owner's long table stays.
- **Choose the study room's leftovers**: the candelabras, lectern, tea cart and chest stay or go, as the owner chooses; the game's room has none.
- **The game's bookcase shape**, if the owner wants it: the game's is 36 by 72 at half size, taller than the room's band, so it would need cutting or the room's band deepened.
