# The Hawkthorne theme: notes

The plan is `2026-11-28-hawkthorne-theme.md`, the design `docs/superpowers/specs/2026-11-28-hawkthorne-theme-design.md`. The game's sheets are read from the plan's scratch copy of the game (`hawkthorne-src/repo` in the session's scratchpad, commit `158021f`); they are never committed. The pictures named `snaps/task6/...` below are in the plan's workspace, `.superpowers/sdd/2026-11-28-hawkthorne-theme/`, outside the repository.

## Task 6: the theme, Jeff, the credits and a cast sheet

- `assets/themes/hawkthorne/`: `theme.toml` (`base = "study-room"`, `layout = "study-room"` until Task 7), `pack.toml` (Jeff's 15 colours, the `[room]` figure keys, Jeff's 13 sprites), `CREDITS.md`, `sprites/jeff_*.sprite`, `variants/{day,night}.toml` (the study room's, renamed "Hawkthorne (day)" and "(night)"; a test holds them equal to the study room's but for that name).
- `cmd/castsheet`: every cast entry of a theme in every pose, frame 0, a row an entry.
- `internal/scene/hawkthorne_test.go`, `cmd/castsheet/main_test.go`.

### The second costumes

The rule (the spec): a costume from the show's own episodes, never another franchise's character. The game files each costume under an episode (`category` in `src/characters/<name>.json`, `sXeY`); fan-made ones are `fanmade`. Among the costumes that qualify, each pick reads apart from the base at half size and fits the measured box, and the picks spread over episodes so the second round is not one outfit. The entry is `<name>_<sheet>`, the sheet being the PNG's name under `src/images/characters/<name>/`.

| # | Entry | Sheet | The game's costume and episode |
| --- | --- | --- | --- |
| 21 | `jeff_astronaut` | `jeff/astronaut.png` | Astronaut, s2e4 |
| 22 | `britta_paintball` | `britta/paintball.png` | Modern Warfare, s1e23 |
| 23 | `abed_camo` | `abed/camo.png` | Camouflage, s1e23 |
| 24 | `troy_paintball` | `troy/paintball.png` | Paintball, s1e23 |
| 25 | `annie_asylum` | `annie/asylum.png` | Asylum, s3e19 |
| 26 | `shirley_space` | `shirley/space.png` | Astronaut, s2e4 |
| 27 | `pierce_astronaut` | `pierce/astronaut.png` | Astronaut, s2e4 |
| 28 | `dean_devil` | `dean/devil.png` | Devil Dean, s3e5 |
| 29 | `chang_safety` | `chang/safety.png` | Safety First, s1e24 |
| 30 | `vicki_knight` | `vicki/knight.png` | Chess Knight, s3e19 (her only other) |
| 31 | `garrett_alien` | `garrett/alien.png` | Creepy Alien, s1e5 |
| 32 | `leonard_asylum` | `leonard/asylum.png` | Asylum, s3e19 |
| 33 | `fatneil_coach` | `fatneil/coach.png` | Coach, s4e7 |
| 34 | `vicedean_ghost` | `vicedean/ghost.png` | Ghost, s3e22 |

Set aside: costumes of another franchise's character (Abed's Batman, Han Solo and Inspector Spacetime, Troy's Spiderman, Pierce's Paintball Trooper, a stormtrooper, Chang's Butch Coolidge, the Dean's Donna Reed); `fanmade` ones (Buddy's Master Exploder, Troy's Childish Gambino); Chang's Dictator, whose hat's brim spans the whole box (20 columns) and hides his hair; Fat Neil's Duquesne, whose staff makes him 21 wide, past the box; Garrett's Camo Jammies, which would be told from `abed_camo` by the head alone.

### The figure box

`png2sprite --measure` over the cells of the pose map below (`8,1 9,1 10,1 8,2 9,2 10,2 7,1 7,2 11,2`), each of the 34 entries' sheets in one run:

- 20 wide: the Vice Dean, base and ghost, whose two slumped cells (7,1 and 7,2) lean two columns either way (half-size columns 2 to 21 of the cell). Every other entry is 12 to 16 wide.
- 24 tall: Jeff's back walk (9,2 and 10,2 bob a row up), Pierce, and Garrett as the alien.

So `character_sprite_w = 20`, `character_sprite_h = 24`, `walking_y_off = 24`. The box is exactly the measure: there is no slack, so nothing is drawn outside a character's own cells (the cup sits over the body, the lap within the box). The narrower box the plan hoped for (12 to 14) is not reachable: the Vice Dean's front view alone is 18 wide. The right-facing walk would not have widened it either (Jeff 18, the Vice Dean 19, the Dean's union 20).

The other `[room]` figure keys are the office's plus 12 rows where they measure the figure's height (`seat_render_y_off = 19`, `desk_walk_y_off_back = 24`) and the office's where they measure the desk or the couch (`desk_walk_y_off = 4`, `seated_z_off = 2`). `chair_back_top_dy` is left to Task 7: with the study room's 6, a north-facing desk's chair crosses its sitter's head; 18 (the office's 6 plus 12) seats Jeff on it, but empty chairs then hang eight rows below the study room's table and run into the decor at 100x40 (tried, and set back).

### Recipe

Follow it for every cast entry; Jeff is the worked example. Coordinates are a frame's (column, row) from its top-left.

#### 1. The pose map

| Office pose | The game's cells | Frames, size | Head mark |
| --- | --- | --- | --- |
| `standing` | towards 8,1 | 1, 20x24 | `head.front` |
| `walking` | crouchwalk 10,1 and 9,1, towards 8,1 between: 10,1 8,1 9,1 8,1 | 4, 20x24, stride 24 | `head.front` |
| `walking_back` | gazewalk 10,2 and 9,2, gazeidle 8,2 between: 10,2 8,2 9,2 8,2 | 4, 20x24, stride 24 | `head.back` |
| `seated` | towards 8,1, cut at the waist | 1, 20x22 | `head.front` |
| `typing` | towards 8,1, cut at the waist | 2, 20x22 | `head.front` |
| `seated_sleeping` | after depressed 7,1 (head bowed, turned west) | 1, 20x22 | `head.crown` |
| `seated_sleeping_alt` | after depressed 7,2 (head bowed, slumped east) | 1, 20x22 | `head.crown` |
| `holding_coffee` | towards 8,1, a cup in both hands | 1, 20x24 | `head.front` |
| `back_couch` | gazeidle 8,2, cut at the waist, arms at rest | 1, 20x22 | `head.back` |
| `walking_coffee` | `walking`, the cup in both hands | 4, 20x24, stride 24 | `head.front` |
| `side_seated` | profile 11,2 (faces east), cut at the waist, a lap drawn | 1, 20x22 | `head.side` |
| `seated_back` | gazeidle 8,2, cut at the waist | 1, 20x22 | `head.back` |
| `typing_back` | gazeidle 8,2, cut at the waist | 2, 20x22 | `head.back` |

Cells the game names in `src/character_map.json`, 1-based column then row. Row 1 faces west and row 2 east; the `crouch*` cells of row 1 (8 to 10) face us and the `gaze*` cells of row 2 (8 to 10) face away, whatever their names say. Not used: idle 1,1 and walk 2-4,1 or 2-4,2 (three-quarter side views, below); hold 1,5 and the front hold 7,5 (both hands raised to the head: at half size it reads as holding the head, and a cup over the head would make the box taller); interact 11-12,3 (a three-quarter reach, not a desk pose); profileaway 12,1 (8,2 is the whole back); crouch 10,5 (a squat).

**`walking` faces us, from the game's own front walk.** The right-facing walk (2,2 3,2 4,2 3,2, mirrored for west) was drawn and set beside it (`snaps/task6/walk-choice.png`): it shows which way an agent goes east or west, the game's look. The front walk was kept because the spec's pose table asks for the walk cycle facing us, as the office's own walking art does; it is the game's art too (9,1 and 10,1); it shows the face on the walks to and from the desks and the door, which go south; it settles onto a south-facing seat without turning; and one front head, touched up once, serves `standing`, `walking`, `seated`, `typing` and both coffee poses, so the face is the same in all of them and each later character needs one front head, not a front and a three-quarter one. The cost: no profile on an east or west walk, as the office's own figures have none.

#### 2. The draft: one `png2sprite` run per entry

```
go run ./cmd/png2sprite \
  --sheet "$SRC/src/images/characters/<name>/<sheet>.png" \
  --frames "8,1 9,1 10,1 8,2 9,2 10,2 7,1 7,2 11,2" \
  --size 24x24 \
  --palette assets/themes/office/pack.toml \
  --palette assets/themes/study-room/pack.toml \
  --palette assets/themes/hawkthorne/pack.toml \
  --keys U+1401-U+166C,U+1200-U+135A \
  --name <entry>_draft -o "$SCRATCH/draft" > "$SCRATCH/draft/<entry>.pal"
```

- One run for all of an entry's cells, so that its colours merge once (a second run can pick a skin one level off and add a key) and its frames share one horizontal origin, the cell's.
- `--size 24x24`: the whole halved cell, each frame's feet on the last row. The draft is never committed.
- The three `--palette` files: every key a base or an earlier character uses is skipped, and a colour already keyed (the outline `#000000` is `ᐁ`) reuses its key. If two implementers add keys at once, give each its own range in `--keys` (the plan: base costumes `U+1401-U+166C`, second costumes `U+1200-U+135A`).
- Append the printed lines to `[palette]` under a `# --- <entry> (<name>/<sheet>.png)` heading, each with a comment saying what it colours. Drop a key no committed frame uses.
- The box: the 20 columns centred on the front view. If the draft's towards frame (frame 0) is opaque from column `a` to `b`, the box starts at column `(a + b + 1) / 2 - 10`; for Jeff, 7 to 18, so columns 3 to 22.

Jeff's run also cut 2,2 3,2 4,2 for the walk trial; his colours are the 15 under `# --- Jeff` in `pack.toml`.

#### 3. Drawing by hand

Halving loses every one-pixel line inside the figure: the dark tie wins, so the face's inner outlines, the hairline and the shirt's seams come out as black blocks and the eyes merge into them. Each view is redrawn in the box over the draft, which gives the silhouette and the colours, with the full-size cell beside it at a half-size grid for the details. Rules:

- **The silhouette keeps the game's outline** (`ᐁ`), one pixel, closed. **Inside it, no black but the eyes**, the mouth and a sleeper's shut eyes; seams and the line between arm and body are the garment's shade.
- **No black hairline**: the hair meets the skin directly, so the hairline is clear of the face.
- **Two eyes**, each one column wide and two rows tall, black, in the face's skin, a skin column between each eye and the face's edge; the brows a row above in the hair's dark shade, two columns each, over the eyes and leaning in. A two-pixel mouth two rows under the eyes.
- Ears in skin beside the eyes where the game shows them; the side hair a column wide in the lit hair colour above them.
- Head first, once a view (front, back, profile), pasted into every frame of that view; the bodies under it.
- The front head is centred on the box's columns 9 and 10 (Jeff's spans 4 to 15). Keep each character's own height: feet on row 23, the top where the game puts it.

Jeff's touch-ups: the front head redrawn (hair cap and quiff on rows 1 to 5, the face rows 6 to 13: forehead, brows in `ᐋ`, eyes, mouth, a chin shaded in `ᐅ`), the hairline and the face's inner outlines dropped; the shirt's seams and placket from black to `ᐆ`; the hands set below the sleeves; the legs and shoes redrawn as two legs and two shoes; the back head and body cleaned the same way, the ears in `ᐌ`; the profile's face redrawn (one eye, a brow, the nose a pixel past the face, the mouth a notch).

#### 4. The poses drawn by hand, and aliases

No pose is an alias: every one has art of its own. Drawn by hand, in the character's own colours:

- **Walking legs** (both walks): frame 0 has the east foot planted on rows 22 and 23 and the west lifted a row, frame 2 the other way; frames 1 and 3 are the standing frame. The order is the engine's: `figure.PlantedFoot` puts the first half of a walk's frames on the art's east foot and raises the dust under it, as the office's and the study room's walks start on the east foot. In the game's cells that is 10,1 (or 10,2) first. The front walk swings a hand forward a row. The back walk's striding frames are a row up, as the game's 9,2 and 10,2 are.
- **Seated frames** (`seated`, `typing`, both sleepers, `back_couch`, `side_seated`, `seated_back`, `typing_back`): 22 rows, two fewer than the walking frame, as the office's seated frames are two rows shorter than its standing ones. The character's upper body, down to the shirt's hem, is on the last rows, with transparent rows above: for Jeff the standing frame's rows 0 to 19, two rows down. A south-facing sitter's last row falls behind the desk's far edge (`desk_walk_y_off = 4`), the hands just above it.
- **Typing**: the seated frame with one hand a row up, the west in frame 0 and the east in frame 1, as the office's typing.
- **Asleep**: the front head sunk two rows into the collar, a row more hair showing on top, the eyes shut as two-pixel black dashes, no mouth, the collar without the neck. `_alt` is that head a column east and a row lower, its east eye a row lower still.
- **The cup** (`holding_coffee`, `walking_coffee`): three columns, the office's `w` rim over its `V` body and `%` shade, held in both hands over the shirt (Jeff: columns 9 to 11, rows 16 to 18), never outside the body.
- **The lap** (`side_seated`): the profile's last row a thigh forward in the trousers' colours, the hand on it.
- **`back_couch`**: the seated back with the hands off the frame, the arms at rest.

#### 5. Head marks

Every frame carries a head mark (`TestEveryHawkthorneFrameHasAHeadMark`), where a subagent's cap goes: its lower row on the mark, six columns wide, from three columns west of the mark. The mark is two rows below the top of the head, at the column east of the head's middle, so the cap sits on the crown and the hair shows under it (`snaps/task6/caps.png` draws every frame of Jeff with his cap). Jeff: `head.front 10 3` standing and walking, `10 5` seated; `head.back 10 3`, `10 2` on the back walk's raised frames, `10 5` seated; `head.side 10 5`; `head.crown 10 7` asleep and `11 8` slumped east. A mark lower on the forehead hid the hair under a band (tried: `snaps/task6/cap-placement.png`).

#### 6. Files and timing

- One file a pose, `<entry>_<pose>.sprite`, in `assets/themes/hawkthorne/sprites/`. The header names the character, the costume and its sheet, then `<pose>, WxH, N frames: ...` with the game's cells, as the study room's do.
- `[sprites.<entry>_<pose>]` in `pack.toml`: `frame_ms = 600`, typing 125, the walks 220 with `stride = 24`.
- The `[[figures.characters]]` entry in `theme.toml`, with a one-line comment describing the costume, and the 13 poses.
- Look at the cast sheet (`go run ./cmd/castsheet --theme hawkthorne out.png`, ×4 by default; `--scale 1` for ×1) and a snap; `TestEveryHawkthorneFrameIsCutToTheRoomsBox` holds the frame sizes.

#### Scratch helpers (not in the repository)

In the plan's workspace, `.superpowers/sdd/2026-11-28-hawkthorne-theme/tools/`: `ref.py` (a full-size cell with a half-size grid), `sprite2ascii.py` (a draft's frames as ASCII in the box), `ascii2sprite.py` (ASCII frames to `.sprite`), `render.py` (sprite files to a PNG; `--cap` draws the subagent's cap on every frame), `extent.py` (the measure above). `jeff-build.py` there is Jeff's frames as ASCII, the worked example. They are aids; the committed `.sprite` files are the record.

### Left for Task 7

- `chair_back_top_dy` (above), and the desks' spacing: at the study room's paired desks the sitters overlap, and two neighbours at 226x75 touch.
- The door: Jeff stands taller than the study room's oak door.

## Task 8: Britta and Abed

Cast entries 2 and 3, by the recipe, with keys from `U+1410` on (`--keys U+1410-U+147F`, Abed's run with Britta's lines as a fourth `--palette`). Both drafts' towards frames give a box from column 2. Britta keeps 9 colours, Abed 13: his draft's `#fefeff` is drawn in Britta's `#ffffff` (`ᐘ`), and its shaded grey shirt is unused, so both keys are dropped. Their build scripts are in the plan's workspace, `tools/task8a/` (`britta-build.py`, `abed-build.py`, beside `jeff-build.py`'s method); the pictures in `snaps/task8a/`.

What they needed beyond Jeff's rules:

- **A six-column face** (both, as the game draws them): eyes on columns 8 and 11, a skin column outside each. Jeff's brows, two columns leaning in, would meet over it: Britta's are one column over each eye, in her hair's shade; Abed's lean out, columns 7-8 and 11-12, in his hair's colour, and meet the eyes as his heavy brows do.
- **The seated cut follows the hem**: the standing rows down to the shirt's hem and the hands, with blank rows above to make 22. Britta's hem is on row 20, her legs one row of trousers: rows 0 to 20, a row down. Abed's is on row 19, as Jeff's: rows 0 to 19, two down.
- **The back walk's raised strides** repeat the first legs row only where it is the trousers' top (Jeff, Abed). Britta's legs start at once under the hem, so her raised strides put a trousers row there instead (repeating her first legs row would repeat a shoe).
- **The head mark** is a row under the top of the head, not two, where the hair over the forehead is only two rows deep (Abed): two would cover it all with the cap. A sleeper's crown mark stays two rows under the bowed head's top.
- **Hair down both sides** (Britta): two columns either side of the face in the lit hair colour, meeting the skin directly, the fringe above in the shade; the ends over the shoulders, a column wide, the sleeves outside them. The white shine is one pixel on each side (row 11): two rows read as ear muffs. From behind, the hair is a blond mass to the shoulder blades, its shine and shade in bands.
- **Hands inside the outline** (Abed's narrow jacket): the hands take the jacket's edge columns (6 and 13) and the outline steps a column out beside them; a raised hand's place is outline.
- **No mouth in the game** (Abed): the recipe's two-pixel mouth is added, two rows under the nose's end.
- **The back of a short-haired head** (Abed): the hair tapers into the nape (skin at its sides on row 12), or the dark block reads as a tall hat.

## Task 8: Troy and Annie

Both by the recipe, their keys from U+1480–U+14FF (`--keys U+1480-U+14FF`). Troy's sheet has 51 colours in the nine cells; png2sprite's merge (the default 6) leaves 9, Annie's 8. Two characters in one key range: the second's run takes the first's printed lines as one more `--palette` (a scratch file holding them under `[palette]`), or both draw the same keys. The builds, as Jeff's, are `troy-build.py` and `annie-build.py` in the workspace's `tools/`. What each needed beyond the recipe:

- **Troy** is short: the top of his hair is on row 6. His head is 14 columns (3 to 16), the hair two columns at each side down to the ears; the profile is drawn 12 columns, two wider than the game's, so that the head keeps its size from the front. His mouth is the game's grin: two white teeth between black corners, the jaw beside them in shade. The game's hands are on rows 19 and 20, which a seated frame cuts behind the desk; his seated frames draw them a row up (18 and 19), above the desk's far edge as Jeff's are.
- **Annie**: the game's towards (8,1) holds her arms out wide; her front body has them down, the hands at her hips, as at a desk spread arms read as a shrug. Her face is six columns, so her brows are a column each, over the eyes: two would meet the hair or each other. Her skin is the game's white, so nothing white sits under her chin in front: her blouse's collar shows only from behind, and her cup is two rows, the rim on row 19. The hem of her top is on row 20, a row lower than Jeff's, so her seated frames are the standing rows 0 to 20 one row down, the hem on the last row, the hands a row up (19). Her back walk's raised frames fill the row they open between the body and the legs with the legs' plain top row, not the walking legs' first row, which carries the lifted foot.
- Head marks: Troy `head.front 10 8` (seated `10 10`), `head.back 10 8` (`10 7` raised, `10 10` seated), `head.side 11 10`, `head.crown 10 12` and `11 13`; Annie `head.front 10 9` (seated `10 10`), `head.back 10 9` (`10 8` raised, `10 10` seated), `head.side 10 9`, `head.crown 10 12` and `11 13`.

Pictures: `snaps/task8b/`.

## Task 8: Shirley and Pierce

Both by the recipe, keys from U+1500 (Shirley's six, then Pierce's ten). Their frames as ASCII are `shirley-build.py` and `pierce-build.py` in the workspace's `snaps/task8c/tools/`, beside `half2.py`, a second halving that keeps a 2x2 block black only when three of its four pixels are: it keeps the eyes and the thin lines png2sprite's draft blackens, a better guide to draw over.

- **Shirley is short**: the game draws her hair's top on row 7 of the box, so every mark is six rows lower than Jeff's (`head.front` and `head.back 10 9`, seated `10 11`; `head.side 10 11`; `head.crown 10 13`, slumped `11 14`). Her seated frames follow the rule unchanged (standing rows 0 to 19, two rows down), so at a desk her head and shawl show and little else, as a short sitter would.
- **A one-colour hair is lit with another of the character's colours**: her hair has one grey in the game; the dress's lighter grey lights its crown and the side hair. Her brows, in the hair's grey, sit over the game's lid lines and lean out: her eyes are close-set (columns 8 and 11), and brows leaning in would meet.
- **Feet under a long skirt**: hers are a black row under a black hem, so a lifted foot vanishes into the hem: the walks show one foot, then both. Her back walk does not bob: the game's 9,2 and 10,2 do not.
- **Glasses**: the game's Pierce has blank white lenses. At half size each lens is 2 by 2 in a black frame, with the eye one black pixel in its inner lower corner, so the face reads; asleep, the lenses are blank. The profile shows one lens column with the eye and the frame round it. His frown (a 4-pixel line with turned-down corners) read as a moustache at half size: the mouth is the recipe's two pixels.
- **A draft colour another character owns**: the game paints Pierce's profile in a skin (`#f5dec3`) a step off Jeff's; it is redrawn in Pierce's pink and the key dropped.

## Task 9: Annie in the asylum, Shirley and Pierce as astronauts

Cast entries 25 to 27 (group G of Task 9), by the recipe, their keys from U+1260 (`--keys U+1260-U+1288`), each draft's run taking the earlier ones' printed lines as one more `--palette`. Annie's dress has 1-pixel blue dots that halving drops, so png2sprite printed no key for them; they were keyed by hand, and the keys renumbered so each entry's are in a run: Annie's six U+1260 to U+1265, Shirley's one U+1266, Pierce's one U+1267. The second costumes reuse their bases' keys wherever the colour is the same, and two committed keys of another character: Shirley's jumpsuit is `#ffffff`, Britta's `ᐘ`, and Pierce's patch, pocket and boots are his own trousers' charcoal `ᔍ`. The builds, as Jeff's, are `annie-asylum-build.py`, `shirley-space-build.py` and `pierce-astronaut-build.py` in the workspace's `snaps/task9g/tools/`; each checks that its outlines are closed. The pictures are in `snaps/task9g/`.

- **A second costume keeps the base's face**: each head is the committed base head, copied into the build, wherever the costume shows it. The game itself draws Shirley's and Pierce's heads in these costumes pixel for pixel as in their base sheets (front and back), so theirs are the base heads unchanged, profiles and sleepers too; Annie's face is the base's (eyes, brows, cheeks and chin on the same rows and columns) under the costume's hair. Every head mark is the base's.
- **Annie's asylum hair** is long and down: two columns at each side from row 12 to the shoulders (row 18), one wider than the base's cap, and the fringe swept east over the forehead, as the game draws it, so the west brow shows and the east eye sits under the fringe's edge. Her mouth is the game's red lips (`በ`) in the recipe's two pixels. Her arms are down, as the base's are; a pink pixel of the waist sits between each white hand and the pale skirt, which would otherwise meet. The skirt's 1-pixel dots are single half-size pixels on its widest row. Under it, the hem, a black row with the legs in it (each leg lit outside and shaded inside), and the black shoes as the frame's last row; a walk's lifted foot is a shoe under the skirt. Asleep, the fringe leaves a row more forehead than standing and the shut eyes have a cheek beside each, so the east one reads against skin, not hair; slumped, the hair's ends follow the head east. Her profile is the base's face with a red notch for the mouth and the long hair down the back in place of the ponytail. From behind the hair is one dark mass to the shoulders, no ears.
- **Hands below a seated frame's cut** (Shirley): the game's hands are on rows 20 and 21, under the seated cut (rows 0 to 19); her seated frames draw them two rows up, on the last two rows, as Troy's are drawn one up.
- **An open outline closed** (Shirley): the base's shawl leaves its shoulders' tops open beside the neck; the jumpsuit's shoulders take an outline pixel on row 16 at columns 4 and 15, outside the head, and a raised typing hand an outline over it there. From behind, the collar on row 16 is the jumpsuit's white, not the shawl's.
- **A white suit laid out as the base's jacket** (Pierce): the same rows and columns as his maroon jacket, the game's black seams (the arms' lines, the zip) in the suit's grey `ቧ`, and the collar a grey ring under the chin. The game's lighter suit grey (`#e9dfdf`) is unused and its key dropped.
- **Near-black inside the figure** (Pierce): the game paints a patch over one shoulder, a pocket and the boots in `#060606`, which png2sprite merges into the outline; they are drawn in his charcoal `ᔍ`, so they read as dark parts and the outline stays one pixel. The patch is on the figure's left shoulder: east in front, west from behind, and the profile shows none, as the game's does not.
- **Hands that vanish against white** (Pierce): his base hands (`ᔌ`, `#f3e2dd`) are all but the suit's white; the astronaut's are his skin `ᔆ` over the shaded `ᔉ`.
- Left out: Shirley's gold earrings, a pixel each beside her jaw, which her space sheet adds and halving drops.

## Task 9: Dean, Chang, Devil Dean, Chang in Safety First

Cast entries 8, 9, 28 and 29 (group A of Task 9), by the recipe, their keys from U+1580 (`--keys U+1580-U+15CE`; each run after the first took the earlier runs' printed lines as one more `--palette`). The sheets are the ones the table names: `dean/base.png`, `chang/base.png`, `dean/devil.png`, `chang/safety.png`. All four drafts' towards frames give a box from column 2. Every key the drafts printed is used. The builds are in the plan's workspace, `snaps/task9a/tools/` (`dean-build.py`, `chang-build.py`, and `dean_devil-build.py` and `chang_safety-build.py`, which import the base's rows), the pictures in `snaps/task9a/`.

- **A big head on a short body** (both): the game draws the Dean's head from row 6 and Chang's hair from row 7, each over a body of four rows and legs of three (trousers, shoes, soles), the hem on row 20, as Britta's. Their seated frames are the standing rows 0 to 20 one row down: the hem on the last row, the hands on the last two, as Jeff's.
- **The Dean is bald**: his head is ten columns wide (5 to 14), the ears a column out on the eyes' rows (4 and 15), a one-pixel white shine on the crown in every view, as the game's (Britta's white, `ᐘ`). With no hair for the brows, they are in his trousers' grey-brown (`ᖄ`), as Shirley's hair is lit with her dress's grey. The game's eyes are wide, white either side of the pupil, joined to the ears by a black line that reads as glasses at half size; they are the recipe's eyes, on columns 7 and 12.
- **A tie the draft lost**: the Dean's tie is one pixel wide in the game, striped light and dark blue between black lines, and the draft's majority colour dropped it. It is drawn two columns wide (9 and 10), its knot light and its blade striped a row at a time, the jacket's black edges in its shade; its two keys (`ᖆ`, `ᖇ`) were added by hand from the game's colours.
- **A back walk that does not bob** (the Dean): his 8,2 and 9,2 halve to the same top row, so the back walk swings a hand instead, as Pierce's and Shirley's do. Chang's does bob (rows 14 and 13 halve to 7 and 6); the row it opens between the hem and the legs is the trousers' plain row, as Annie's.
- **Chang's mop** is twelve columns (4 to 15), in Annie's shoes' black (`ᒐ`, the same `#262626`). The fringe sweeps down to the west as the game's: the forehead shows on columns 10 to 12 on row 10 and 7 to 13 on row 11. His eyes are close-set, as the game's, on columns 8 and 11 of a face eight columns wide (6 to 13); the brows, two columns each in the hair's black, lean out over them, as Abed's do; the ears are in skin, then shade, under the hair. The shirt keeps a placket on column 10, as Jeff's; the game's orange checks are noise at half size and are dropped.
- **The Devil Dean** wears the Dean's head as drawn, in his keys, with three things of the game's: the horns (rows 4 and 5, leaning in, on columns 7-8 and 11-12), the standing collar beside the jaw (rows 13 to 16, its points out at the top, a band over the nape from behind) and a dark red mouth (`ᖏ`). The horns and the collar have no outline, as in the game. The robe is near-black (`ᖐ`), so the body reads by the grey sleeves, the dark grey panels and the dark red sign on the chest. The feet are bare, as in the game. At half size the game's back walk bobs only at the horns' tips, so it is drawn as the Dean's.
- **Chang in Safety First** is Chang's frames with the shirt in the costume's dark red and the trousers mustard (the same rows, other keys), and the game's green safety goggles over the eyes: the rim over the brows (row 12), one white lens across both eyes with the eyes grey behind it, as the game draws them (rows 13 and 14), the strap over the ears, the bridge on the nose and the lower rims (row 15). Asleep, the lens is blank, as Pierce's glasses are, so the slumped frame lowers no eye. In profile, the strap crosses the ear and the lens sits on the front of the face.
- Head marks: the Dean and the Devil Dean `head.front 10 8` (seated `10 9`), `head.back 10 8` (on the walk too; seated `10 9`), `head.side 10 9`, `head.crown 10 11` and `11 12`; the horns stand above the cap. Chang and Chang in Safety First `head.front 10 9` (seated `10 10`), `head.back 10 9` (`10 8` raised, `10 10` seated), `head.side 10 10`, `head.crown 10 12` and `11 13`.
- Told apart at ×1: the Dean by the yellow jacket under the bald head (Pierce, as pale, wears maroon under white hair); the Devil Dean by the red horns and collar over black; Chang by the black mop over orange; Chang in Safety First by the green goggles over dark red and mustard.

## Task 9: Vicki, Garrett, Vicki as the knight, Garrett as the alien

Cast entries 11, 12, 30 and 31 (group B of the seven), by the recipe, with keys from U+15CF (`--keys U+15CF-U+161D`), each run after Vicki's with the lines before it as one more `--palette`. The sheets are `vicki/base.png`, `garrett/base.png` (both called `base`), `vicki/knight.png` and `garrett/alien.png`. Vicki's and her knight's towards frames give a box from column 2, Garrett's and his alien's from column 1. 31 keys: Vicki's 11, Garrett's 8, the knight's 4, the alien's 8. Their frames as ASCII are `vicki-build.py`, `garrett-build.py`, `vicki_knight-build.py` and `garrett_alien-build.py` in the workspace's `snaps/task9b/tools/`, beside the aliases and `lib.py` (Annie's helpers, with an outline check); `half2.py` there takes the box's first column from `BOX0`. The pictures, the game's cells over the drawn frames among them, are in `snaps/task9b/`.

- **Vicki**: black hair with a yellow clip, three pixels on a diagonal on the west side, and red-brown ends down both sides of a face eight columns wide (6 to 13), the game's; the hair flares a column out each side on the eyes' second row (12). Her eyes are the game's, on columns 8 and 11, so her brows lean out (7-8 and 11-12) as Abed's do; the forehead row under the fringe is skin across, or the brow runs into the hair and reads as a scowl. Her red shoes are two rows at full size, which png2sprite's halving gives to the outline: their colour is keyed by hand (`ᗙ`, the range's next key). Her brows and her hair's dark shade are `#1a1a1a`, which the office keys as `e` (its eyes), so the draft reused `e`, as the recipe has a keyed colour do. From behind, the black hair is rounded at its foot over the red-brown ends: a straight edge across, or a darker band, read as a hat's brim (tried). A blue backpack is on her back, its straps down her front. Her legs are a skirt row and the red shoes: a walk's lifted foot takes the skirt's half on its side, as Jeff's lifted shoe takes the trousers' row. Neither walk bobs: the game's do not. Her top's hem is on row 20, as Britta's, so her seated frames are the standing rows 0 to 20 one row down, the hands a row up (18-19), as Annie's.
- **Garrett**: the game's glasses are larger than Pierce's: two lenses three columns by two rows (6 to 8 and 11 to 13), their rims meeting between them and rounded at the corners, the ears out beside them (columns 4 and 15). Each eye is the recipe's, a column by two rows, black, in the middle of its lens; a single pixel in the lens's top row read as a smug squint, in its bottom row as a grin (both tried). He has no brows: the game's thick brows over the rims made one dark band across the face (tried), and Pierce has none either. The lenses are Pierce's white (`ᔇ`, `#fffeff`). Asleep, the lenses are seen from above, one row, blank, as Pierce's rule has them. The game's strides (9,1, 10,1, 9,2, 10,2) stand a pixel higher than its towards and gazeidle, which halving keeps on the same row, so neither walk bobs; nor do the alien's. His hem and hands are Jeff's rows (18-19), so his seated frames are Jeff's cut, and all his head marks are Jeff's.
- **Vicki as the knight**: the face is the base's, rows 9 to 15 pixel for pixel, in Vicki's keys (and `e` for the brows); the black hood takes the hair's columns, without the flick. The horse's head, worn over hers on rows 3 to 8, is drawn as the game draws it: from the front two ears, the forelock between them, two white eyes and its teeth over her forehead; from behind its dark mane down the middle; in profile its muzzle forward over her face. The costume is black: the sleeves' white trim, the game's checked band as a row of white dots (row 18), the white base (rows 20-21) and black shoes. Its white is Britta's (`ᐘ`); the draft's `#c7c7c7`, the teeth's grey, is drawn in white and `#e0e0e0` and the key dropped. Her seated cut is the base's. The head marks are two rows under the ears' tips, so the cap sits on the horse's head between its ears: `head.front 10 5` (seated `10 6`), `head.back 10 5` (`10 6`), `head.side 10 6`, `head.crown 10 8` and `11 9`.
- **Garrett as the alien**: the head is the base's, row for row and in the base's keys: the costume's sheet paints the skin (`#fde4e3`) and the hair (`#945c09`) a step off the base's, as Pierce's profile was, and they are redrawn in the base's. On it, the costume's parts: the antennae, their tips on row 0 and their stalks at the ends of the head-top's outline on row 1, so he is 24 rows tall, the box's height; they are bare grey pixels with no outline, as the game draws them (the build's outline check lets them touch the outside). The third eye, in the parting of the fringe (rows 4-6), is a navy ring round white and a blue iris; asleep, it is shut, a navy dash. The ears are the base's drawn up two rows into points, their outline out to columns 2 and 17. The robe is grey-brown, its front edge lit (column 10), the white shirt's collar at the neck, its hood folded at the nape from behind; it falls to the shoes, so a walk's lifted foot takes its hem's half, as Vicki's skirt. It has no hem at the waist, so the seated cut is the base's, at the hands. His head marks are Jeff's: the head's top is row 1, as the base's, and the antennae stand above the cap. The alien's 8 keys are renumbered to follow the knight's (`ᗦ` to `ᗭ`) after the draft's other 9 were dropped.
- Vicki's head marks: `head.front 10 8` (seated `10 9`), `head.back 10 8` (`10 9`), `head.side 10 9`, `head.crown 10 11` and `11 12`.

## Task 9: Leonard, Fat Neil, Leonard in the asylum, Fat Neil as coach

Cast entries 13, 14, 32 and 33, by the recipe, keys from U+161E (`--keys U+161E-U+166C`), one run an entry in that order, each with the earlier entries' printed lines as one more `--palette`. Leonard keeps 7 colours, his white stubble, straps and sneakers being Britta's `ᐘ`; Fat Neil 9; the asylum gown 2; the coach 5 (its draft's darker badge blue is drawn in the one blue and its key dropped). The builds are `leonard-build.py` (both of Leonard's costumes) and `fatneil-build.py` (both of Fat Neil's) in the session scratchpad's `t9c/`, with `c9.py`, whose rows are run-length (`4.k3sk2sk3sk4.`). The pictures are in `snaps/task9c/`.

- **The box** starts at the cell's half-size column 2 for all four. For Fat Neil that is the recipe's column (his draft, centred on the union of his cells, starts a column in). For Leonard the recipe's gives column 1: his frame 0 is 15 columns (4 to 18), the west hand a column further out than the east. Column 2 centres his 12-column front head on 9 and 10, as the recipe asks.
- **Short heads, lower marks.** Leonard's head's top is on row 6, Fat Neil's on row 5. Leonard is bald, so his marks are two rows under the top, as Pierce's are: `head.front 10 8` (seated `10 9`), `head.back 10 8` (`10 9`), `head.side 10 9`, `head.crown 10 11` and `11 12`. Fat Neil's hair over the forehead is two rows deep, so his are a row under the top, as Abed's are: `head.front 10 6` (seated `10 7`), `head.back 10 6` (`10 7`), `head.side 10 7`; the crowns `10 10` and `11 11`. The second costumes keep their bases' marks.
- **No bob.** Both back walks' striding cells (9,2 and 10,2) are a full-size row higher than 8,2, which halves to the same row, so neither back walk bobs. Fat Neil's front walk cells do halve a row higher; his front walk is the recipe's, which does not bob.
- **The seated cut** follows the hem on row 20 for both (Britta's and Annie's rule): the standing rows 0 to 20, a row down. Leonard's game hands hang to row 20, so his seated frames draw them a row up (17 to 19), their shaded row above the desk's far edge, as Troy's are. Fat Neil's are on rows 17 and 18 already and stay.
- **Leonard has no hair.** The head is his skin, and the side hair the recipe asks for is his white stubble: a column at each side on rows 9 and 10 in front, a band of white and skin in turn round the back (row 10), checks behind the ear in profile. His brows are the game's ochre (`ᘟ`), two columns leaning out over eyes on 8 and 11 (Abed's). The mouth is on the row under the eyes, as Jeff's is, the pink cheeks beside it and a chin row in shade below. The game's four-pixel mouth on the chin row met the chin's outline in one black block at half size (tried).
- **Leonard's hands** are the game's large ones: two columns, three rows (the last in ochre), hanging at the sides with the outline a column out (columns 2 and 17), so the figure is 16 columns at the hands. His backpack's straps run down the windbreaker's front a column each side, white over the shoulders, then purple. The windbreaker's zip is in the jeans' blue (`ᘢ`), as the game's yoke seam is; that seam, across the chest on the row under the chin's outline, read as a thick collar and was dropped (tried). His legs are one row of jeans, then the white sneakers and their soles' outline.
- **The backpack** from behind: red, four columns wide, with the game's white stripes (row 16) and its purple foot, and no outline (a black one would be black inside the figure). In profile its white edge and red show behind the back.
- **The asylum gown** (Leonard's head and hands): the game prints it with one blue pixel in each 2 by 2, which halves to a flat pale blue. At half size it is a blue dot on every other column of every other row, staggered (`dots()` in the build). From behind the gown is open, as the game draws it: skin two columns wide at the neck, four from row 16, down to the hem, the gown either side; the game's wider bare seat at the bottom is narrowed to that opening. In profile the open back is a column of skin and shade behind the gown, and the arm hangs bare. The feet are bare, in skin where the sneakers were.
- **Fat Neil's hair** comes down to the chin: two columns each side of the forehead (rows 8 and 9), one beside the eyes (10 and 11), in its shade from row 12, the ends a column in on row 14. The fringe is parted over the middle of the forehead (row 7), in the shade either side of the parting. His brows are a column each over eyes on 8 and 11 (Britta's and Annie's), in the hair's shade; the game's are black.
- **Fat Neil's jacket** is the game's near-black (`ᘩ`, and `ᘪ` for its collar from behind), and at half size it reads as a thick outline at the shoulders. His hands sit at the jacket's edge, two rows, the outline a column out (Abed's). His shirt's hem on row 20 narrows to six columns between the outline's corners, the game's curve round the belly. From behind the game shows the grey shirt with only the sleeves dark, and in profile a grey arm and no jacket; both are kept.
- **Fat Neil's profile** has no nose past the face in the game. A pixel's nose is added (row 11), as the recipe's profile has one. His ear is two columns of shade behind a sideburn in the hair's shade.
- **The coach** (Fat Neil's head and hands): a white polo (`ᘰ`) with its collar in light grey (`ᘳ`), the game's whistle as one grey pixel (`ᘱ`, column 9) and its badge as one blue (`ᘲ`, column 12), both on row 17; black trousers (`ᘴ`) and the base's shoes. The cup's off-white rim is lost on the white polo; its beige body shows.
- **Asleep**, both have no brows. Leonard's bowed head is his dome with the stubble at its sides, the shut eyes on its last skin row, its outline over the collar. Fat Neil's shows his fringe and parting as the row more of hair. Slumped east, each head covers its east shoulder.

## Task 9: Vaughn, Duncan, Gilbert and Guzman

Cast entries 16, 18, 19 and 20, each in its base costume (`<name>/base.png`, the sheet each character's `src/characters/<name>.json` names), by the recipe, their keys from U+1318 (`--keys U+1318-U+135A`): one run each in cast order, each run given the earlier runs' printed lines as one more `--palette`. Vaughn keeps 9 colours, Duncan 11, Gilbert 5, Guzman 6. Dropped: Vaughn's `#0c0904` and `#3c3c3c` (a few near-black pixels, and the guitar's edge in his profile, redrawn in his orange) and Gilbert's `#7a0b06` (his lips, below). The drafts' towards frames give a box from column 2 (Vaughn, Guzman) and from column 1 (Duncan, Gilbert). Their frames as ASCII are `vaughn-build.py`, `duncan-build.py`, `gilbert-build.py` and `guzman-build.py`, with `ecommon.py`, in the workspace's `snaps/task9e/tools/`; the pictures in `snaps/task9e/`.

What they needed beyond the recipe:

- **Black hair is not the outline** (Duncan, Gilbert, Guzman). The game draws their hair, and Guzman's brows and beard, in the outline's `#000000`, and the rule is no black inside the outline but the eyes and the mouth. Duncan's hair is drawn in his sheet's own sheen grey (`ጫ`), its strands and the fringe's shade in `ጤ`; Gilbert's crown and Guzman's hair, brows and beard in Annie's near-black (`ᒐ`). It also colours Gilbert's black shoes and the line between arm and body on Guzman's jacket, which has one grey in the game.
- **Vaughn** goes shirtless: the line between arm and body is the skin's shade, the guitar's strap crosses the chest from the west hip to the east shoulder, and his back is the guitar (the game's 8,2), its neck over the west shoulder through the hair, its foot over the shorts. His beard rounds a two-tooth grin, as Troy's, in Troy's white (`ᒂ`); his brows, in the hair's shade, sit on skin, the fringe's strands ending a row above them. His back walk bobs (the game's 9,2 and 10,2 rise): the row repeated under the body is the guitar's foot. His cup is framed by the hands in the skin's shade, as the office's beige `V` did not read on bare skin. His profile's mouth is a notch: a tooth there read as a cigarette.
- **Duncan's glasses**: each lens a rim of `ጤ` 5 columns by 4 rows with its corners cut (columns 5 to 9 and 10 to 14, rows 8 to 11), the eye in its middle, the bridge on the eyes' first row. Closed rings meeting at the bridge read as a mask (tried). Asleep, the lenses are blank, as Pierce's: a shut eye between the rims made a black band. The profile shows one lens, its arm running back into the hair.
- **Gilbert's eyes are white over black**, as the game's are white: a black eye on his skin (`#60522e`) was lost at ×1 (tried). His mouth is the recipe's two black pixels; the game's red lower lip read as a tongue, so its key is dropped. Grey at the temples and over the back of the head, as the game's; the white collar's points are left out of the sleeping collar, where they read as fangs.
- **A spiky crown** (Gilbert): a row of outline points (row 4) over the outline and two rows of hair, so his marks are a row under the top, as Abed's.
- **Guzman** is broad: the arms out to columns 2 and 17, the hands beside the jacket's hem (rows 17 and 18, its outline under them), the jacket open on the green tee east of the middle, as the game draws it. His brows sit a row above the eyes and his ears show between the hair and the beard: near-black brows on the eyes and a frame of hair from crown to chin made a hood (tried).
- Head marks: Vaughn `head.front 10 5` (seated `10 7`), `head.back 10 5` (`10 4` raised, `10 7` seated), `head.side 10 7`, `head.crown 10 9` and `11 10`; Duncan as Jeff's, but for the raised frames: Duncan's, Gilbert's and Guzman's back walks do not bob, as the game's do not; Gilbert `head.front` and `head.back 10 5` (seated `10 7`), `head.side 10 7`, `head.crown 10 10` and `11 11`; Guzman `head.front` and `head.back 10 5` (seated `10 7`), `head.side 10 7`, `head.crown 10 9` and `11 10`.

## Task 9: jeff_astronaut, britta_paintball, abed_camo, troy_paintball

Cast entries 21 to 24, the study group's first four in their second costumes, with keys from U+12D8 (`--keys U+12D8-U+1310`; fifteen used, ዘ to ዦ). Each sheet was drafted by png2sprite as the recipe says, the four runs chained (each with the earlier ones' lines as one more `--palette`), for its colours and as a guide. The game draws these costumes as its base sheets re-dressed: the same heads, the same silhouettes in the same cells, only the clothes changed and, for two, goggles added. So each entry is its base character's committed frames, dressed: the head art, the hands, every pose's shape and the head marks are the base's, and only the clothes (and the goggles) are drawn anew, inside the same outline; the build checks that no frame's silhouette moves from its base's. The builds are in the workspace's `snaps/task9f/tools/` (`lib.py`'s `dress`, and an `<entry>-build.py` each); the pictures in `snaps/task9f/`.

What they needed beyond the recipe:

- **A second costume draws its base's parts in its base's keys**, the head, the hands and whatever clothes it shares, and keys only its own colours. A costume colour a few steps from one of its own character's keys is drawn in that key, as Abed's white is drawn in Britta's: Jeff's badge in his navy ᐇ (the game's `#516896`), Britta's chest panel in her grey ᐗ (`#606060`), Troy's goggles in his hood's grey ᒄ (`#9a9d9d`) and his white ᒂ. Another character's key is not borrowed, so that every palette comment stays true: Troy's vest shade (`#2f364e`) has its own key, though Abed's jeans, ᐠ, are a step off it.
- **A pattern a row for clothes the hands cross**: a pixel in one of the base's clothes colours takes the costume pattern's pixel at its standing row and column (the seated frames' rows two lower, or one for Britta; the back walk's raised strides one higher), so the walking, typing and resting hands and the cup keep their places and cover the pattern as they covered the base's clothes.
- **jeff_astronaut**: the game's astronaut sheet is his base recoloured, so the suit is his base body with the shirt and trousers white (ዘ), their shade and seams grey (ዙ) and the shoes black boots (ዚ). From behind, the trousers' ᐎ is the whole leg, so it is white there, not grey. The collar is a grey ring round a one-pixel badge where his V was (column 10).
- **britta_paintball**: the top, trousers and shoes the game's near-black (ዛ), the shaded purple (the sleeves, the collar) its darker grey (ዜ); from the front, a grey chest panel two columns wide (9 and 10) on standing rows 18 to 20, framed in the shade. The panel's dark dots and the game's skin at the sleeves' tops, each less than a pixel at half size, are left out. From behind, her hair covers all but the hem and the legs, so her back reads as her base's: the front views, the sleepers and the profile tell them apart.
- **abed_camo**: goggles over the eyes on standing rows 8 and 9: a red lens (ዣ) on each eye's column (8 and 11), a grey frame column outside it (ዤ), the strap's black between them over the top of the nose (row 8, columns 9 and 10), as Pierce's glasses are framed in black. From behind, the strap is a black row across the hair (row 8); in profile, a black row across the hair to the lens, framed on both sides. Asleep, the goggles take the shut eyes' row; slumped east, they tilt as the eyes do, the east lens a row lower. The shirt is green (ዝ), dark green at the shoulders and in blotches (ዞ), with brown blotches (ዟ); the game's bandolier is a paintball a row, pink, orange, blue, pink (ዠ, ዡ, ዢ), stepping a column west a row from the east shoulder (column 11 on row 16 to 8 on row 19), and from behind the other way, a row higher with the back's body; the game's black between the paintballs is left out. The red sneakers are black boots, as the game's are.
- **troy_paintball**: goggles pushed up over the hair (front rows 7 and 8): two white lenses, 2 by 2 (columns 7-8 and 11-12), in a grey frame under the head's outline; from behind, the strap is two rows of grey (8 and 9); in profile, a row with the lens at the brow; asleep, under the crown's hair, over the brow. His hood becomes the white jersey's shoulders (ᒂ) and the hoodie the blue vest (ዥ), with the game's straps: a white V on the chest (two straps on row 17, the point on row 18) and a white stripe down the back. The arms' seams and the hem are in the vest's shade (ዦ); the hem keeps the vest from running into the jeans, whose blue is near it. The game's white below the vest, between the legs, is left out.
- **Head marks**: each entry's are its base's (`jeff_astronaut` Jeff's, `britta_paintball` Britta's, `abed_camo` Abed's, `troy_paintball` Troy's); a cap covers Troy's lenses and leaves the frame's grey at its sides.
