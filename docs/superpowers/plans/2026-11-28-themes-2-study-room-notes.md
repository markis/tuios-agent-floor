# Themes, stage 2: notes

Stage 2 is on the branch `themes-2`. Its plan is `2026-11-28-themes-2-study-room.md`, its design record the "Stage 2, as built" section of `docs/superpowers/specs/2026-11-28-themes-design.md`. The commits below are as they were on the task branches; Tasks 2 and 4 were merged into `themes-2` as `fafc83f` and `ced05f1`, and stage 1 (reviewed and fixed) as `1e088bb`, with `05a512c` after it.

## Tasks

- **Art (the study room's drawings):** `6e49144`, in `art/study-room/`.
- **Task 3, the arrival order:** `d57ceac`. `Slot.Seq` from `Scene.Arrivals` and `NextSeq`, exported because the reflective clone test reaches only exported fields. Seq starts at 0. A pane listed again while leaving, and a subagent running again after done, have `ExitingAt` cleared.
- **Task 1, the pack overlay:** `c2b5dd2`. `art.LoadPackOver`. Each guarded behaviour was broken in turn and a test failed. The tests were written after the code. Minor: the room-seeding mutation fails on a load error, not on the per-field comparison.
- **Task 4, the characters kind:** `6fce0ae`. Characters in an arrival cast; a subagent wears its parent's character (the first if the parent is already gone); past the cast, agents cycle through the recolour sets. Accepted: a `CapInks` field on the kind (a theme writes `cap_inks`), the nested Go shape, `Sprite.Head` in `art`. A cast tints no face. `-race` was not run for this task.
- **Task 2, the art kinds:** `fe328fb`. All six kinds; the office stays pixel-identical; ten mutations were caught.
- **Task 5, the study-room theme:** `ae8485f` (109 files). Its own 30-frame net, recorded once after the snapshots were checked; the office net and every golden byte-identical; five deliberate breaks each failed.
- **Re-merge of stage 1:** `1e088bb`, then `05a512c` (the drawing never-panic test edits the study room too). The study-room net passed as recorded. A merge bug was fixed: stage 1's `return n.checkFurnitureKeys(f)` would have skipped the character check.

## Rulings

- Parallel work: Task 3 does not depend on stage 1, so it started in a worktree from `themes-1`; Task 1 ran alongside stage 1's painters; Tasks 2 and 4 waited for the painters they extend. Task 5 started before stage 1's final review, and its docs waited for a short step after both stages landed.
- The `sky` view kind has no city and no CPU clouds; the engine skips both for it. Themes may drop live signals.
- The tiled wall dims at night (a ground wash), and so do art signs, clock faces and window frames. The neon and the dial are spared.
- The art clock face is not recoloured; only the board's brand line takes the sign's ink or alert ink. Ink names are `table.key`.
- Task 5 fixes from the snapshots: the sign's contrast (a darker walnut field, held by a test at contrast 4.5 or more); the books turning blue at night (the theme's own `[parts.light]` with `screen_idle_max = 0`); the cap hidden on the blue hat (its own cap inks); a cream clock face key.

## Left for later

- Clouds through the study room's windows (a `sky` option; the engine's `outsideOf` skips them now).
- The study room's `[parts.light]` is a full copy of the office's, so a change to the office's light does not reach it.
- 228 of 256 palette indices are used.
- Sprite errors did not name the theme when Task 5 was written; stage 1's error locating now names the full path of a bad frame file (the re-merge changed the test to expect `themes/study-room/sprites/sign.sprite:9`).
- The broken-theme test swaps the global `assets.FS`, and is safe only while no test in `internal/scene` runs in parallel.
- The study room's twilight hues are faint.
- Stage 1's notes (`2026-11-28-themes-1-office-notes.md`) were not re-read against stage 2.
- `TestSignalsAtOnceAreOneRequest` (`internal/ending`) failed once under race load and passed on every rerun; read as a timing flake, not proven.
- The Hawkthorne theme (`docs/FOLLOW-UPS.md`).

From the final review (`.superpowers/sdd/2026-11-28-themes-2-study-room/final-review.md`). The fix wave fixed M1, M2, M3's floor tiles, and M9's first two items. These are left:

- **M4.** "A character's art is not held to the figure's size at load." (`internal/scene/world/world.go:425-447`, `checkCast`.) Whether to refuse art that is not `character_sprite_w` by `character_sprite_h`, or to say in the design that the loader accepts any size, is the owner's call. The bundled theme is held to the office's shapes by `TestTheStudyRoomsArtKeepsTheOfficesShapes`.
- **M5.** "The study-room frame net draws only settled frames." (`internal/scene/studyroom_test.go:340`.) A live moment with an arrival would change the net's golden, which needs `-update-study-room-frames` and a look at the new frames.
- **M6.** "`TestABrokenStudyRoomThemeIsAStartError` swaps the global `assets.FS`." (`internal/scene/studyroom_test.go:295`.) This is the broken-theme item above. `world.LoadFrom` is in package `world`'s tests only, so the fix needs it exported or moved.
- **M7.** "A window frame's glass in the room's outer `frame_w` ring is flat." (`internal/scene/outside/outside.go:109-115` with `paint/background.go:250-253`.) It does not show in the study room, whose frame is one cell and whose `frame_w` is 1. Either `checkSprites` says so, or the view fills the whole box for an art window. The reviewer read this in the code and did not run it.
- **M8.** "Past the last recolour set, agents repeat exactly." (`internal/scene/figure/look.go:155`.) This is the ledger's ruling, listed for the owner. A third set in `theme.toml` moves the repeat to the 29th agent, with no code change.
- **M3, the rest.** "`frameArtOf` (`background.go:37`) is likewise rebuilt each frame, and `theme.Color` (`background.go:387`, `text/board.go:104`) resolves a name by reflection each frame; neither shows in the profile."
- **M9, the third item.** Sprite errors name the sprite's file, and that path includes the theme's directory. The reviewer found nothing to fix.
