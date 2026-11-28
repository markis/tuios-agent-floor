# Follow-ups

Work the owner has asked for that is not started. Newest first.

## Left from the themes work (found 2026-11-28)

The themes stages' notes files hold the reviewers' minor findings: `docs/superpowers/plans/2026-11-28-themes-1-office-notes.md` and `docs/superpowers/plans/2026-11-28-themes-2-study-room-notes.md`. These are the larger items left:

- **No clouds through the study room's windows.** The `sky` view kind draws the sky, stars, sun and moon but no city and no CPU clouds; the engine skips both for it (`internal/scene/engine.go`, where `view.CitySky == nil`). Clouds there need the cloud values in the `sky` kind and `skyline.ClearRows` to give the whole glass when there is no city.
- **The sign and the door can overlap on narrow floors.** On floors narrower than the sign plus the door's slot (55 in the office), the door is drawn over the sign, as it always was. A gate in `Build` was tried in stage 1 and dropped, because it changes how narrow user-written layouts are sized (six resolve tests and the guide's 40-wide examples).
- **A theme with a deeper wall apron leaves four office variants unable to lay out.** With an apron of 5 rows, `office-standard`, `office-senior`, `office-open-plan` and `office-dense` pass `Check` but lay out at no pane, because their desk region starts on the floor's first row. A parse-time rule could set them aside instead.
- **The study room's light settings are a full copy of the office's,** to change one value (`screen_idle_max = 0`). Later changes to the office's light won't reach it. Per-key inheritance of parts would fix it.
- **The palette is at 228 of the 256 keys a frame can index** once the study room's keys are added. A third theme with its own art may need per-theme palettes.

## A stale refresh timer can crash the office as tuios goes away (found 2026-11-28)

`lost()` in `internal/tuios/source.go` stops the refresh timer without draining a value it has already fired, and drops the connection; the loop then serves the stale value on its next look at the timers and calls `reread` with the nil client, and `Client.Call` (`internal/tuios/client.go`, whose first statement locks the client's mutex) panics. The window is narrow: an event marks the lists stale, the timer fires, and the stream's error arrives in the same instant; the loop takes the error first, and the fired timer is the only thing ready until the retry's backoff, 250 ms away. The panic is caught by the source's guard and ends the office with a crash report, where the design has it retry invisibly ("tuios went away — retrying"). An office that runs for days reconnects often — every daemon restart or upgrade — so the moment will come; no test interleaves the two, and the race detector cannot, for it is a race of logic, not of data. A fix would drain the timer in `lost()` (`if !l.refresh.Stop() { select { case <-l.refresh.C: default: } }`), and make `reread` a no-op while there is no client, so the rule does not rest on the timer's.

## The footer counts its width in characters, not cells (found 2026-11-28)

`cols` in `internal/scene/footer/footer.go` counts runes and `clip` cuts by them, but a running tool's token (`toolToken` in `internal/scene/tally/tools.go`) comes from the wire and can hold wide characters: `編集` counts 2 and takes 4 cells. `fit` then picks a tier and a tail that do not truly fit, and the writer in `internal/tui`, which is true to cells, clips the key hints at the row's end; nothing lands past the last column. The comment says the reference counts short as well, so fixing it means choosing against fidelity: `cols` and `clip` would count `text.Cells`. `TestTheIconGlyphsTheFooterWritesAreSingleColumn` covers the footer's fixed glyphs only, not a tool's token.

## The yardstick guard's symbol list is kept by hand (found 2026-11-28)

`TestTheProgramLinksNoneOfTodaysOffice` (`internal/scene/linked_test.go`) holds the program and snap to a hand-maintained list of twenty-four `layout.*` symbols, with the premise that `layout.Build` links and the two source scans beside it. Nothing holds the list complete: a new Compute-only helper called from `Build` would link into the program and pass every guard, its name on no list. A fix would tie the list to the compute source — a test that the list is every function only today's office reaches — or assert that the `layout.*` symbols the program links are a subset of what `Build`'s call graph reaches.

## The fourth at a shareable spot stands on the first (found 2026-11-28)

`rankOffsetX` (`internal/scene/figure/seat.go`) steps the second arrival east and the third west, and gives the fourth and every later one no offset, so the fourth draws exactly on top of the first. Only exclusive pieces are claim-guarded, and several bundled stops are shareable (the water cooler, the vending machine, the printer), so four idle agents on one floor can all pick the same stop. The comment cites the reference (`anchors.rs:121-131`), so it may be the reference's own behaviour; worth checking whether pixtuoid caps a shareable stop's occupancy somewhere this port missed.

## Small findings of the 2026-11-28 review (found 2026-11-28)

- **A badge's name can be cut through its suffix,** where the cell budget is no more than the suffix's own: `Nameplate.Fit` (`internal/scene/text/nameplate.go`) falls back to cutting the whole name, against its own contract ("a suffix cut short tells nothing"). Unreachable at today's budgets, 13 and 34 cells against a suffix of 5; the fix cuts the label and drops the tail.
- **A wall piece's art is never bounded vertically,** where `checkStanding` (`internal/scene/layout/floor.go`) checks only the columns in the `OnWall` branch, while `checkBand` refuses a band piece hung too high. Unreachable with today's catalog; the fix mirrors `checkBand`'s `bandTop`.
- **The fake daemon subscribes a connection it refuses,** `internal/tuios/tuiostest/daemon.go`: the connection is registered as a subscriber before its `subscribe` is dispatched, so a refused one still receives events, which the real daemon does not deliver. A test that pinned "no events after a refused subscribe" would pass against the fake wrongly.
- **The subscribe handshake never checks the reply's id,** `internal/tuios/stream.go`, where every other exchange does (`internal/tuios/client.go`); it silently accepts a reply that is not its ack.
- **A warning shorter than seven characters panics a test,** `internal/tuios/jump_test.go`: `w[:7]` after only a check for empty; `strings.HasPrefix` is the safe form.
- **`walk.Floor.Step` dereferences a nil scene,** `internal/scene/walk/floor.go`: the engine always guards it, but the exported method's doc does not say that it must.
- **`docs/LAYOUTS.md` hangs a wall piece on "the wall's lowest row"** where the code (and the reference, and the reference PNGs) hangs it four rows lower, on the apron. The sentence deserves a caveat.

## The tree still carries a merged agent's worktree (found 2026-11-28)

`.claude/worktrees/agent-abbc58672a5821a8d` is left from the agent whose study-room layout was merged (`aef130a`); its branch is merged, it is untracked but not ignored, and it shows in `git status` and in every search of the tree. `git worktree remove` would clean it, and adding `.claude/` to `.gitignore` would keep the next one out. `.config/mise.toml` (a gopls tool declaration) is untracked and unmentioned too: either commit it or ignore it.

## Two overlaps the give-way rule can't fix (found 2026-11-28)

The rule in `723f8e5` drops an optional piece whose footprint overlaps a piece that stays, which fixed the plant inside the printer on 1,008 floor-panes of the sweep. Two overlaps remain in the office files, and each needs a choice:

- **A flower over the vending machine's base,** on about 2,350 floor-panes. The two footprints only touch, so the rule leaves it. Fixing it needs either a file change (move the flower) or a rule that counts a piece's pad. Counting pad would also thin rows of optional plants whose bases touch, which some layouts draw on purpose.
- **A bin hidden behind the pantry counter,** on about 1,800 floor-panes. Neither piece is optional, so no rule that only drops optional pieces can fix it. It needs a file change, or the bin marked `optional`.

The office files were generated by scripts recorded only in `docs/superpowers/plans/2026-11-28-layout-files-4b-method.md`, so a file change means editing the drawings by hand.

## Build can accept a floor agents can't reach (found 2026-11-28)

`layout.Build` checks for sealed pockets cell by cell, but agents route on a coarser grid of 4-pixel cells. So a layout can build cleanly while part of the floor is out of the agents' reach. An early draft of `study-room` did exactly that: everything south of the table was unreachable, the north desks were silently turned to face south, and the stops couldn't be reached. The drawing was fixed, and `study_room_test.go` checks that layout across the short sweep: no desk turned, every stop with a way in. The gap in `Build` remains for any layout. A fix would make `Build` refuse, or fall back from, a floor whose seats or stops are unreachable on the routing grid.

## Themes that go with layouts (2026-11-28)

The owner wants to change more than the layout: each layout should be able to come with a theme of its own.

What exists today:
- A theme is colours only: `internal/scene/theme`, read from `assets/themes/office/variants`. There are 6 built-in themes: `normal`, `cyberpunk`, `dracula`, `tokyo-night`, `catppuccin` and `gruvbox`. A theme sets surface, office, lighting, furniture, effect, UI, tool-glow, appliance and source colours.
- The theme is chosen on its own, separately from the layout: `--theme NAME` or `theme = "name"` in the config.
- Sprites come from one shared pack, `assets/themes/office/pack.toml`, with one shared palette, whatever the theme.

Questions to settle in the design:
- **Pairing.** Does a layout name a default theme, with `--theme` and the config still overriding it, or does a theme belong to the layout outright?
- **What a theme carries.** Colours only, or also a sprite set and palette that replace or add to the shared pack, so that a desk or a bookshelf can look different under a theme? Copying the fan game's sprites (next item) needs the second.
- **Data or code.** Can a theme be a data file, like layouts are, rather than generated Go?
- **Fallbacks.** What happens when a theme lacks a sprite a layout uses?

Input: the study-room layout's report will list what a theme for that room would set.

## Copy the fan game's sprites for the study room (2026-11-28)

The owner wants the `study-room` layout to use sprites copied from the fan game "Journey to the Center of Hawkthorne" (https://projecthawkthorne.com/), not only original art in its style. The first version of `study-room` was drawn with original sprites; this follow-up replaces or adds to them. It probably depends on themes being able to carry sprites (previous item).

License, checked 2026-11-28 against the repository's README (https://github.com/hawkthorne/hawkthorne-journey): "Unless otherwise noted, this code is licensed under the MIT License. Artwork and audio files are licensed under CC BY-NC 3.0. Artwork includes all .png, .psd, .ogg, and .wav files." Copying the art therefore requires:
- **Attribution:** credit the Hawkthorne project and link the source and the license, in a credits file shipped with the sprites.
- **Non-commercial use only.**
- **Saying what was changed**, for example converted to `.sprite` text, scaled or re-paletted.

The license covers the project's own art. It cannot grant rights the project doesn't hold, such as rights to the TV show's characters and likenesses. Whether to copy character sprites is the owner's decision.

Technical notes for whoever picks this up:
- Sprites here are text `.sprite` files with one-character keys into a shared palette. Copied PNGs need a converter, and the palette's key space is limited, which is another reason for a per-theme palette.
- Check the game's sprite scale against the office's pixel scale before converting.
