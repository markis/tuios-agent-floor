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

## Task 9: Buddy, Rich, the Vice Dean and his ghost

Cast entries 10, 15, 17 and 34, by the recipe, with keys from U+1200 (`--keys U+1200-U+1248`, each run taking the earlier entries' printed lines as one more `--palette`): Buddy's nine (U+1200–U+1208), Rich's seven (U+120A–U+1210), the Vice Dean's eight (U+1211–U+1218), the ghost's ten (U+1219–U+1222). The three base sheets are `base.png`, the costume each character's JSON names `base`. All four drafts' towards frames give a box from column 2. Their frames as ASCII are `buddy-build.py`, `rich-build.py` and `vicedean-build.py` (the base and the ghost) in the workspace's `snaps/task9d/tools/`, the pictures in `snaps/task9d/`.

Keys the committed packs already hold: Buddy's draft keyed `#353e52`, one step off Jeff's `ᐆ` (`#343e52`); it is drawn in `ᐆ` (his jeans' waist and seams) and the key, U+1209, dropped. Buddy's jeans and shoes are Jeff's `ᐇ` and `ᐉ`, which his run reused. Britta's white `ᐘ` is the shine on Buddy's backpack, Rich's collar and cuffs, and the Vice Dean's shirt. Annie's `ᒐ` (`#262626`) is Rich's sweater's seams.

What each needed beyond the recipe:

- **None of the four bob on the back walk**: the game's 9,2 and 10,2 are a pixel higher than 8,2 at most, less than a row at half size, as Pierce's.
- **Buddy is short**, as Shirley: the top of his hair is on row 5, so his marks are four rows lower than Jeff's. His face is six columns, the long hair a column at each side down to the jaw, his brows a column each over the eyes, in the hair's shade, and a dark parting on the crown. The game gives him a moustache and goatee: the mouth is the recipe's two pixels with the moustache's ends beside it, the goatee under it on the shirt's top row, between the hair's ends on his shoulders. His blue shirt is worn open with short sleeves: the forearms are bare from row 16, the hands on row 18, and his belly shows between the tee's hem and the jeans (row 18), as the game draws it. The backpack's strap crosses his west shoulder in front; from behind, the backpack sits east of his spine, as in the game, so his east arm is one column there. His seated frames follow the rule unchanged. Asleep, the forehead, the eyes shut and the beard on the collar show; slumped east, the shut east eye drops onto the beard's row, beside the goatee.
- **Rich**: the game draws his hair in one brown with black strands, a quiff to the east and the fringe swept west; his brows are in his shoes' darker brown, two columns leaning out, as Abed's, over a six-column face. His sweater has one grey, so its seams are in `ᒐ`, a shade under it (the jeans' navy, tried first, read as blue braces). His grin is Troy's: two teeth (`ሐ`, the game's cream) between black corners. His collar and cuffs, light blue and lavender in the game, are white: at half size each is a pixel or two. Asleep, the brows are left out, as Annie's; slumped east, the shut east eye sits a column in, where his cheek narrows.
- **The Vice Dean** is 18 columns wide in front, his body the box's columns 2 to 17 and his cuffs 1 to 18; the box's 20 are his slumped cells (7,1 and 7,2), which lean two columns either way. His sleepers are drawn by the recipe, as the seven's, and stay within columns 1 to 18 (the slumped head 5 to 16). His face is eight columns (6 to 13) under a combover: the forehead rises high on the west, the strand in the hair's shade east, the side hair a column in the lit taupe. His brows lean out, as the game's; his ears, jowls and hands are in the skin's orange shade, which also draws the folds of his cheeks beside the recipe's two-pixel mouth (the game's are black lines and a wide frown). His white shirt shows down his front, its collar in the game's grey, the tie in the game's near-black `ሗ`, as are his shoes. From behind, his collar is the suit's shade and his hair darkens below the crown. His cup, held in both hands, sits over the tie.
- **The ghost** (cast 34, `vicedean/ghost.png`): the game's ghost sheet is the base sheet in blues, colour for colour, every base colour one ghost colour, the outline included (`#000077`). So the ghost is the Vice Dean's drawing in the ghost's keys, the face the base's; only its mouth differs: open, as the game draws its wail, a ring in the outline's navy round the hair's shade (rows 10 to 12), and in profile the notch opened. Its cup is the office's, as everyone's.
- Head marks, where they differ from Jeff's: Buddy `head.front` and `head.back 10 7` (seated `10 9`), `head.side 10 9`, `head.crown 10 11` and `11 12`; the Vice Dean and the ghost `head.side 11 5`. Rich's are Jeff's. None has a raised back-walk mark.
