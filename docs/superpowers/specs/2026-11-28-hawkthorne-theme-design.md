# The Hawkthorne theme: the fan game's characters as the agents

Status: approved by the owner on 2026-11-28, and built on 2026-11-28 and 2026-11-29 (see "As built"). A reviewer read it as a builder would on 2026-11-28; the owner answered its two open questions (the table, and a look at the art first) the same day.

## Intent

The study-room layout exists because the owner wanted the study room from the TV show Community, in the style of the fan game "Journey to the Center of Hawkthorne" (https://projecthawkthorne.com/), with the game's characters as the agents. Themes made that possible: a theme brings its own layout, room, characters and colours (`docs/superpowers/specs/2026-11-28-themes-design.md`). The `study-room` theme shipped with original art. This step copies the game's characters, so that the agents in the study room are Jeff, Britta, Abed and the rest, as the game draws them.

## Decided by the owner

- **Copy the game's sprites**, not drawings in their style (the follow-up "Copy the fan game's sprites", `docs/FOLLOW-UPS.md`).
- **The game's characters are the agents** (themes design).
- **Agents get characters by arrival order** (themes design).
- **Half size.** The game draws a character about 19 by 42 pixels inside a 48 by 48 frame. Halved, a character is about 10 by 21: 1¾ times the height of today's figures (8 by 12 standing), with faces touched up by hand where a one-pixel feature is lost.
- **Characters first.** The room stays the `study-room` theme's. Copying the game's room comes later, if at all (see Approaches). The owner said to start after this was proposed as the recommendation.

## Goals

1. A theme `hawkthorne`, chosen with `theme = "hawkthorne"` or `--theme hawkthorne`, built on `study-room` (`base = "study-room"`). It takes the study room's floor, walls, windows, sign, clock, light and furniture, except a taller door and a deeper table (below).
2. Its agents are the game's 20 characters at half size, in every one of the 13 poses, handed out in arrival order.
3. Agents past the 20th wear the characters again in another costume from the game.
4. A credits file ships with the copied art, as the license requires.
5. `office` and `study-room` draw exactly as today.

## Non-goals

- The game's room: its tiles, walls, windows and furniture. The game's study room is a side-on platformer level of 24-pixel tiles (`src/maps/studyroom.tmx`, tileset `greendale-interior.png`), and the office looks down at an angle, so it would need cutting and redrawing. A later follow-up, if the owner wants it.
- Recolour sets for this cast. Costumes take their place.
- The game's sounds, music, maps or mechanics.
- A sprite editor, or reading PNGs at run time. Sprites stay `.sprite` text, embedded.

## Anti-goals: it fails even if it works when

- `office` or `study-room` changes by one pixel: their frame nets, goldens and reference images stay byte-identical;
- the copied art ships without its credits, or the credits do not say what was changed;
- a running agent changes character or costume mid-run;
- a character's face is unreadable at half size (no eyes, a blur where the hair meets the face);
- the format grows a case for this one game, so that the next theme with large characters needs code again.

## Constraints

- **License.** The game's `LICENSING.md` puts its original creative assets under Creative Commons Attribution-NonCommercial 4.0 International (https://creativecommons.org/licenses/by-nc/4.0/); its README says CC BY-NC 3.0. Both require attribution, a link to the license, a statement of changes, and non-commercial use only. The characters themselves are the TV show's; the theme is fan work, for personal, non-commercial use.
- **The `study-room` theme stays original.** Its rule that no name or character from the show or the game appears in its files holds. The `hawkthorne` theme is where they appear, and only there.
- `AGENTS.md` binds all of this: lint at 0 issues, `go test -short`, no golden flag unless a task calls for it, the dock and `--open` parse no theme, `internal/scene` reads no clock or files.
- No new Go dependency. Reading PNGs uses the standard library's `image/png`.
- The game's PNGs are not committed. The converted `.sprite` files are, with the credits.

## What stands in the way today (found 2026-11-28)

1. **The palette.** A frame holds its pixels as one-byte indices into the pack's palette (`art.PaletteCapacity = 256`, `internal/scene/art/palette.go`). A theme's palette adds to its base's, and `office` plus `study-room` already use 228 keys. The game's 20 characters use 281 distinct colours at half size (332 at full size), counted over their base costumes' idle, walk, back, profile, hold, interact and slumped frames. Troy alone uses 49, Jeff 39. The frame index must widen.
2. **The figure's size.** Today's figures are 8 wide, 12 tall standing and 10 seated. The themes design left "characters of another size" to this step. Most of the placement already follows the pack's `[room]` keys (`character_sprite_w`, `walking_y_off`, `seat_render_y_off`, `desk_walk_y_off`, `seated_z_off`) or the frame's own size and head mark: walkers, sort rows, name badges, chat bubbles, caps, face tint. What does not:
   - **Nothing checks a figure's size.** A frame wider or taller than `character_sprite_w` and `character_sprite_h` loads, and is drawn wrong.
   - **Effects use numbers for an 8-wide frame:** the walking dust's foot columns (`dustEastCol = 6`, `dustWestCol = 1`, `figure/effects.go`), the waiting question mark's offset (`X+2`), and the sleeping z's (`X+5`), which does not follow the head.
   - **Layout constants assume the 8 by 12 sitter:** `seatNudgePx = 2` (`layout/decor.go`), `chairBackTopDY = 6` (`layout/pods.go`), `meetingChairTableDX = 9` (`layout/rooms.go`), and the pod decor offsets (`podDecorBaseDY`).
   - **A seated frame is placed by its top,** `walking_y_off` above the seat, whatever its height. A 17-tall seated frame under a 21-tall walking one ends 4 rows above the seat, where today's ends 2.
   - **The door is 14 rows tall** (`elevator_h`), so a 21-tall agent coming in or leaving stands taller than it.
   - **A theme's meeting sofa must have exactly three seats,** or the layout panics (`seatDX`, `layout/decor_place.go`), where a theme file must never panic the office.
   - **The desks' spacing:** with `desk_walk_y_off = 4`, a 21-tall sitter's head rises 17 rows above its desk, into the 18-row aisle and the desks beyond. The study room's paired desks, six rows apart, would put a back-view sitter's head over the face of the sitter across the table.
3. **The variants.** A theme's variants are its own files (`world.variantsOf`), so `hawkthorne` copies the study room's `day` and `night`.

## Approaches

1. **Characters only, into the study room (recommended, and the owner's go-ahead).** A new theme on `study-room` that replaces the figures and the spacing they need. The smallest step that puts the game's characters at the desks.
2. **Characters and the game's room.** Also cut the game's wall and window tiles into the wall band, and redraw its floor and furniture for the office's angle. Much more art, much of it redrawn rather than copied. It can follow approach 1 without undoing any of it.
3. **The characters redrawn at today's size** (8 by 12). No code change, but they would be drawings in the game's style, not the game's sprites. The owner chose half size over this.

## How it is built (Claude's calls, for the owner to check)

- **A wider palette.** Frames index the palette with 16 bits, not 8, and `PaletteCapacity` grows to match. Memory stays small: the office holds only the active theme and its bases. This also closes the follow-up "The palette is at 228 of the 256 keys". Palette keys stay one character each; the converted sprites take theirs from a Unicode block of single-width letters that no theme uses yet.
- **Figures of any size.** A theme says its figures' size in its pack's `[room]` (`character_sprite_w`, `character_sprite_h`, `walking_y_off`, `seat_render_y_off`, `desk_walk_y_off`, `desk_walk_y_off_back`, `seated_z_off`). The code that assumes 8 by 12 today changes so that a third theme with large characters needs no code:
  - **A loader check:** every frame of every figure pose is no wider than `character_sprite_w` and no taller than `character_sprite_h`, or the theme is refused at load, naming the character, the pose and the size. The office's mixed sizes (typing 8 by 11, back on the couch 8 by 9) pass.
  - **The effects follow the frame:** the dust's foot columns from the frame's width, the question mark centred over the head, and the sleeping z rising from the head mark. Each is written so an 8-wide frame gives exactly today's pixels.
  - **The layout constants** `seatNudgePx`, `chairBackTopDY`, `meetingChairTableDX` and the pod decor offsets become `[room]` keys with today's values, or follow the figure's size from `[room]`, whichever keeps today's office identical with less.
  - **The meeting sofa's seats** are checked when the pack loads: a sofa without three seats is a load error, not a panic.
  - **Seated frames stay placed by their top.** The theme's seated frames are cut so they rest on the chair: the seated sprite is as tall as the walking one less the rows the desk hides, padded with transparent rows where needed. This keeps the rule in data and the office's pixels where they are.
  - **The door** is the theme's: a taller oak door, at least as tall as a standing agent, with `elevator_w`, `elevator_h` and the wall's depth set in the theme's `[room]` to fit it. If the wall cannot take a door that tall at the panes the layout fits, an agent in the doorway is clipped to the door's frame instead; the builder finds out which and says so.
- **A converter, `cmd/png2sprite`.** A developer command, like `snap`: it reads a sprite sheet PNG, cuts the frames named on its command line from a grid, halves them and writes `.sprite` frames and their palette entries. It first merges the sheets' near-duplicate colours (Jeff's skin alone comes in about eight values one or two levels apart). Halving takes each 2 by 2 block's most common colour, and lets the outline's dark colour win a tie, so outlines stay closed. It writes a first draft. The touch-ups by hand are made in the committed `.sprite` files, so the command is not re-run over them. Its source sheets are read from a path on the command line, never embedded. It is a general tool, not a Hawkthorne one.
- **Poses.** The game's sheets are 12 by 16 frames of 48 by 48, named in its `src/character_map.json`. Its idle and walk frames are three-quarter side views; only `towards` faces us, in one frame. Each office pose takes the frame that faces the way the office's own art for that pose faces (walking art faces east and is mirrored for west, `figure/walker.go`). The table is the starting point:

  | Office pose | The game's frames |
  | --- | --- |
  | standing | idle, facing us |
  | walking | the walk cycle, facing us (three frames) |
  | walking_back | the walk cycle, facing away |
  | seated, typing | the front idle and interact frames, cut at the waist: the desk hides the legs |
  | seated_back, typing_back | the away view, cut at the waist |
  | side_seated, back_couch | the profile and away views, legs redrawn bent where the frame reads badly |
  | holding_coffee, walking_coffee | hold, and the walk while holding |
  | seated_sleeping, seated_sleeping_alt | a slumped frame (depressed, or rest) |

  Any pose that reads badly at half size gets a small frame drawn by hand in the same palette, and a pose that is the same as another may be an alias.
- **The cast, in order.** The study group first: Jeff, Britta, Abed, Troy, Annie, Shirley, Pierce. Then the Dean, Chang, and the rest in roughly how often the show has them: Buddy, Vicki, Garrett, Leonard, Fat Neil, Rich, Vaughn, the Vice Dean, Duncan, Gilbert, Guzman. Each in their base costume.
- **Costumes past the 20th.** The characters with a second costume from the show's own episodes (the astronaut suits, the paintball gear, the asylum gowns), not another franchise's character, take it as a second round of the cast, in the same order. That is 14 of them: Buddy's only other costume is a fan-made one, and Duncan, Gilbert, Guzman, Rich and Vaughn have none. The cast has 34 entries and needs no new code. Past the 34th, the cast wraps to the first, as it does today with no recolour sets.
- **The layout.** The theme names its own layout, `hawkthorne`: the study room's, with the desks spaced for figures 10 wide and 21 tall. The long table stays one table (the owner's choice, 2026-11-28): its facing pairs of desks stand about twice as far apart as the study room's, joined by new, deeper table end and span pieces drawn in the study room's wood and added to the theme's pack. No seated agent's head covers another agent's face or a desk's top across the table, and no head is pushed off its seat by the top of the floor. A new layout file, with its own fallbacks for smaller panes, so `study-room` and its records do not move. Larger figures mean fewer seats at a given pane size than the study room has; that is the cost of half size.
- **The theme on another layout.** `layout =` and `--layout` still override the theme's layout, as the themes design has it. On a layout spaced for today's figures, the Hawkthorne characters are drawn as they fall, overlapping where the desks are close; nothing refuses it. The README says the theme is made for its own layout. (Claude's call: a check comparing figure size with desk spacing is new validation for a case the owner chooses on purpose.)
- **Subagents** wear their parent's character and costume, with the team cap on the head mark (`@mark head.front`), as today.
- **Credits.** `assets/themes/hawkthorne/CREDITS.md` names Project Hawkthorne and its contributors, links the game's source (https://github.com/hawkthorne/hawkthorne-journey) and the license, says what was changed (halved, cut to the office's poses, re-paletted into `.sprite` text, faces and some poses touched up or drawn), and says the art is for non-commercial use only. The README's Themes section points to it. It is embedded with the theme, so the credits travel with the program.
- **The owner looks at the art before the whole cast is made** (the owner's choice, 2026-11-28). The work stops once the code, the converter, the layout, the door, the table and the study group's seven characters in every pose are done, and shows snapshots of them. The other 27 cast entries are converted only after the owner has seen those, so a change of style costs seven characters, not 34.
- **A frame net** for the theme, as the study room has, with its own update flag, recorded once the whole cast is in and the snapshots look right.

## What is left to the builder

- The Unicode block for the new palette keys, and the converter's flags.
- Each frame's crop: frames of one pose share a size, feet on the last row, the head mark set.
- Which slumped frame reads best asleep, and which poses need drawing by hand.
- Each character's second costume, within the rule above.
- The `hawkthorne` layout's spacing, within the sizes the figures need.

## As built

Built on 2026-11-28 and 2026-11-29 by the plan `docs/superpowers/plans/2026-11-28-hawkthorne-theme.md`; its notes file holds the recipe and each task's findings. What came out differently from the design above, and why:

**The figure box is 20 by 24, not about 10 by 21.** The design measured the body only. Measured over every cell the poses use, the Vice Dean's slumped cells set the width, and Jeff's back walk, Pierce and the alien set the height. The Vice Dean's sleepers were then drawn with the recipe's bowed head, so no frame now reaches the box's outer columns. The box stays, since its padding is transparent.

**The walk faces us.** It is the game's own front walk (cells 10,1 8,1 9,1 8,1). The three-quarter side walk was drawn and set aside: the front walk is what the pose table asks for, shows the face on the walks to and from the desks, and shares one front head with the standing, seated and coffee poses. The game's cells 1–4,1, which the plan first took for idle and walk, are also its `warp` in the game's map, and are side views.

**Every character is redrawn by hand over the draft.** Halving lets the outline's dark colour win, so a figure's inner lines come out black and the eyes merge into them. Each view is redrawn over `png2sprite`'s draft by the recipe in the notes file: the outline kept, no black inside it but the eyes and the mouth, no black hairline. The owner approved the study group's seven at the checkpoint unchanged ("I like the characters, they look perfect").

**The deeper table is a layout of the theme's own,** `hawkthorne`, falling back to `hawkthorne-2`. Its facing desks stand twelve rows apart, and a span piece west of each facing pair joins the two desks across the table. The table's pieces are in the theme's pack only, so the layout lays out under this theme only, and `blueprint.Check` refuses it under `office` and `study-room`. The door is a taller oak door.

**The second round** is the notes file's table of 14 costumes, chosen by the rule above. The study group's second costumes are drawn on their base frames with new clothes.

**The 27 later entries** were drawn by seven groups in parallel, each with its own range of palette keys, and merged block by block in cast order.

**Palette indices are 16-bit** (`art.PaletteCapacity` is 65,536). The new keys came from U+1401 onward and then the Ethiopic U+1200 onward, as planned.

**A light piece may name its light point with a sprite mark,** `@mark light`. The deep table's candles use it. Their halo is painted on the floor, under the table, so they show as a glow north of it (a follow-up).

**The effects follow the frame, not the head mark.** The z and the question mark are placed from the frame's topmost opaque row, with up to two blank rows over it counted as frame (`keptPad = 2`, `figureTop` in `figure/effects.go`), not from the head mark: the question mark is centred on the frame's width, and the z starts three columns in from its east edge. The walking dust rises at the outer columns of the legs, the row over the feet, not at columns taken from the frame's width, each kept over the shoe on the ground in its half of the frame: under a skirt or a dress, whose hem is wider than the shoes (`shirley`, `shirley_space`, `annie_asylum`), it moves in to the shoe's outer column, and a lifted foot's side keeps the legs' column (`setFeet`). The office's and the study room's 8-wide frames get the same pixels as before.

**The theme draws on other layouts too.** Under `--layout office` it draws the cast at the office's desks, and nothing refuses it, as the design has it.

**A frame net** holds the theme's pixels: `TestTheHawkthorneThemeDrawsItsFrames`, 30 frames in `internal/scene/testdata/hawkthorne-frames.golden`, recorded once with `-update-hawkthorne-frames`. `office` and `study-room` draw as before: their nets and goldens did not change.
