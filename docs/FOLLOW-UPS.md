# Follow-ups

Work the owner has asked for that is not started. Newest first.

## The removed wall sign's colours remain in the variants (found 2026-12-01)

The wall sign was removed in every theme, so `office.neon_panel_bg` is read by
nothing and `ui.neon_alert` only by the theme parser; `ui.neon_brand` stays in
use as the floor indicator's ink. Removing the two dead colours would edit every
variant file and the `Theme` struct's groups, so they are left here.

## Small findings of the hawkthorne review (found 2026-11-29)

- **An `Effect`'s zero W draws a z at At.X−3 and a question mark at At.X−1,** `internal/scene/figure/effects.go`: one not placed by `sized` puts them off its figure. All three constructors call `sized` today; constructors that take the frame would make it impossible to forget.
- **`keptPad` is a step, not a slope,** `figureTop` (`internal/scene/figure/effects.go`): 6 of the cast's 345 sitter frames start at row 2, so they get `figureTop` 0, and their z and question mark sit 2 rows higher over the figure than over a frame that starts at row 3. `max(0, y-keptPad)` would be continuous, but it moves every hawkthorne effect, so it is a design call.
- **The spec's "no head covers a desk's top across the table" is untested.** `TestNoHawkthorneSitterCoversAnother` (`internal/scene/hawkthorne_test.go`) checks sitter against sitter only. The hawkthorne net draws no walkers, so walk frames, the door and the dust have no pixel guard in this theme.
- **`png2sprite` takes input it should refuse,** `cmd/png2sprite`: `parseCodePoint` accepts surrogates and values past U+10FFFF, a huge `--keys` range expands into a slice that long, and `parseFrames` and `parseDims` accept trailing junk ("8,1x").
- **`"meeting_sofa"` is named in both `art` and `layout`** (`internal/scene/art/furniture.go`, `internal/scene/layout/catalog.go`), and a catalog with no sofa skips the three-seat check; only a base-less pack can lack it.
- **The deep span repeats rows 0–2 of the study room's `desk_north.sprite`** (`assets/themes/hawkthorne/sprites/study_table_deep_span.sprite`), and no test ties them together.
- **A second `light` mark in a frame is ignored silently,** `readLightMark` (`internal/scene/art/furniture.go`) takes the first.
- **The castsheet size test mirrors the code's formula,** `cmd/castsheet/main_test.go`, and its label width counts bytes, not cells.

## The rest of the game's room for the hawkthorne theme (Stages A, B, C and the left lounge built 2026-11-29)

Stages A, B and C, the left lounge and the show's room are built: the theme's wall, windows and floor are the fan game's study room's — its blue diamond wallpaper over a grey skirting, its blinds, its purple carpet; its grey clock, grey-blue plaque, tall plant, potted plant and red chairs are the game's, and its door follows the owner's reference; the study room's furniture is in the show's light oak and burnt orange; the west strip is the lounge, two couches after the game's couch2 around a coffee table on a rug; the north wall has the show's supply counter and, above it, a cork board of flyers; the old desktop with its red encyclopedias stands in the north-west corner, the small TV on its cart beside it, and the air vent lies in the floor at the table's west end (`docs/superpowers/specs/2026-11-29-hawkthorne-room-design.md`). What remains is the game's full-width couch, table and chair row, the show's second door and library double doors (the office's room has one door, the owner's reference), and the choices below:

- **The game's full-width couch, table and chair row.** At half size the full couch is 35 by 17, the table 37 by 27 and the five-chair row 60 by 12; the lounge uses two 5-column couch sections, and the room's south strip is 16 rows with the north-facing sitters' frames in it. The full pieces need a layout with more room; the owner's long table stays.
- **The candelabras, lectern, tea cart and chest** are the study room's; the game's room has none. Whether they stay, recoloured as now, or go is the owner's call.
- **The game's bookcase shape**: its bookcase is 36 by 72 at half size, taller than the room's band; it would need cutting, or the room's band deepened.
- **The game's side walls** (grey stone with black diamonds) have no place in the office's one north wall.
- **A window `tiles` kind** would let the blinds repeat instead of stretching one row above an 80-row window; the art covers a 140-row terminal today, and a taller one gets a deeper headrail (`internal/scene/paint/background.go`).

The owner should look at a snapshot of the room as built. Snapshot:
`go run ./cmd/snap --theme hawkthorne/day --cols 168 --rows 59 --agents 8 --at 2026-11-29T10:00:00Z out.png`.

## The hawkthorne table's candles light only the floor (found 2026-11-29)

A light piece's halo is painted on the floor layer, and the deep table is drawn over it, so the table covers the candles' light. The candles on `study_table_deep_span` show as a glow north of the table, not a pool on the tabletop. Lighting furniture, or a radius for a table's own light, is the owner's call.

## The layout package's race tests outrun go test's default timeout (found 2026-11-29)

`go test -race -short ./internal/scene/blueprint/` took 770 s at 3acb633, before the hawkthorne layout was added, past `go test`'s default timeout of 10 minutes. So a race run of the whole module needs `-timeout`: Task 10 of the hawkthorne plan used `go test -race -count=1 -timeout 45m ./...`. The extras spec's gate names `go test -race -count=1 ./...` without one.

## Art the owner may want touched up (found 2026-11-29)

The hawkthorne cast's frames were drawn by hand over the converter's drafts (the recipe in `docs/superpowers/plans/2026-11-28-hawkthorne-theme-notes.md`). These read oddly, or may:

- The devil's horns (`dean_devil`) and the alien's antennae (`garrett_alien`) have no outline, as the game draws them.
- Gilbert's olive skin sits beside his olive jacket, and his white collar's points may read as fangs.
- The Vice Dean's seated back views show a black row where the others show a neck.

## Left from the themes work (found 2026-11-28)

The themes stages' notes files hold the reviewers' minor findings: `docs/superpowers/plans/2026-11-28-themes-1-office-notes.md` and `docs/superpowers/plans/2026-11-28-themes-2-study-room-notes.md`. These are the larger items left:

- **The sign and the door can overlap on narrow floors.** On floors narrower than the sign plus the door's slot (55 in the office), the door is drawn over the sign, as it always was. A gate in `Build` was tried in stage 1 and dropped, because it changes how narrow user-written layouts are sized (six resolve tests and the guide's 40-wide examples).
- **A theme with a deeper wall apron leaves four office variants unable to lay out.** With an apron of 5 rows, `office-standard`, `office-senior`, `office-open-plan` and `office-dense` pass `Check` but lay out at no pane, because their desk region starts on the floor's first row. A parse-time rule could set them aside instead.
- **The study room's light settings are a full copy of the office's,** to change one value (`screen_idle_max = 0`). Later changes to the office's light won't reach it. Per-key inheritance of parts would fix it.

## A stale refresh timer can crash the office as tuios goes away (found 2026-11-28)

`lost()` in `internal/tuios/source.go` stops the refresh timer without draining a value it has already fired, and drops the connection; the loop then serves the stale value on its next look at the timers and calls `reread` with the nil client, and `Client.Call` (`internal/tuios/client.go`, whose first statement locks the client's mutex) panics. The window is narrow: an event marks the lists stale, the timer fires, and the stream's error arrives in the same instant; the loop takes the error first, and the fired timer is the only thing ready until the retry's backoff, 250 ms away. The panic is caught by the source's guard and ends the office with a crash report, where the design has it retry invisibly ("tuios went away — retrying"). An office that runs for days reconnects often — every daemon restart or upgrade — so the moment will come; no test interleaves the two, and the race detector cannot, for it is a race of logic, not of data. A fix would drain the timer in `lost()` (`if !l.refresh.Stop() { select { case <-l.refresh.C: default: } }`), and make `reread` a no-op while there is no client, so the rule does not rest on the timer's.

## The footer counts its width in characters, not cells (found 2026-11-28)

`cols` in `internal/scene/footer/footer.go` counts runes and `clip` cuts by them, but a running tool's token (`toolToken` in `internal/scene/tally/tools.go`) comes from the wire and can hold wide characters: `編集` counts 2 and takes 4 cells. `fit` then picks a tier and a tail that do not truly fit, and the writer in `internal/tui`, which is true to cells, clips the key hints at the row's end; nothing lands past the last column. The comment says the reference counts short as well, so fixing it means choosing against fidelity: `cols` and `clip` would count `text.Cells`. `TestTheIconGlyphsTheFooterWritesAreSingleColumn` covers the footer's fixed glyphs only, not a tool's token.

## The yardstick guard's symbol list is kept by hand (found 2026-11-28)

`TestTheProgramLinksNoneOfTodaysOffice` (`internal/scene/linked_test.go`) holds the program and snap to a hand-maintained list of twenty-four `layout.*` symbols, with the premise that `layout.Build` links and the two source scans beside it. Nothing holds the list complete: a new Compute-only helper called from `Build` would link into the program and pass every guard, its name on no list. A fix would tie the list to the compute source — a test that the list is every function only today's office reaches — or assert that the `layout.*` symbols the program links are a subset of what `Build`'s call graph reaches.

## The fourth at a shareable spot stands on the first (found 2026-11-28)

`rankOffsetX` (`internal/scene/figure/seat.go`) steps the second arrival east and the third west, and gives the fourth and every later one no offset, so the fourth draws exactly on top of the first. Only exclusive pieces are claim-guarded, and several bundled stops are shareable (the water cooler, the vending machine, the printer), so four idle agents on one floor can all pick the same stop. The comment cites the reference (`anchors.rs:121-131`), so it may be the reference's own behaviour; worth checking whether the reference caps a shareable stop's occupancy somewhere this port missed.

## Small findings of the 2026-11-28 review (found 2026-11-28)

- **A badge's name can be cut through its suffix,** where the cell budget is no more than the suffix's own: `Nameplate.Fit` (`internal/scene/text/nameplate.go`) falls back to cutting the whole name, against its own contract ("a suffix cut short tells nothing"). Unreachable at today's budgets, 13 and 34 cells against a suffix of 5; the fix cuts the label and drops the tail.
- **A wall piece's art is never bounded vertically,** where `checkStanding` (`internal/scene/layout/floor.go`) checks only the columns in the `OnWall` branch, while `checkBand` refuses a band piece hung too high. Unreachable with today's catalog; the fix mirrors `checkBand`'s `bandTop`.
- **The fake daemon subscribes a connection it refuses,** `internal/tuios/tuiostest/daemon.go`: the connection is registered as a subscriber before its `subscribe` is dispatched, so a refused one still receives events, which the real daemon does not deliver. A test that pinned "no events after a refused subscribe" would pass against the fake wrongly.
- **The subscribe handshake never checks the reply's id,** `internal/tuios/stream.go`, where every other exchange does (`internal/tuios/client.go`); it silently accepts a reply that is not its ack.
- **A warning shorter than seven characters panics a test,** `internal/tuios/jump_test.go`: `w[:7]` after only a check for empty; `strings.HasPrefix` is the safe form.
- **`walk.Floor.Step` dereferences a nil scene,** `internal/scene/walk/floor.go`: the engine always guards it, but the exported method's doc does not say that it must.
- **`docs/LAYOUTS.md` hangs a wall piece on "the wall's lowest row"** where the code (and the reference, and the reference PNGs) hangs it four rows lower, on the apron. The sentence deserves a caveat.

## Two overlaps the give-way rule can't fix (found 2026-11-28)

The rule in `723f8e5` drops an optional piece whose footprint overlaps a piece that stays, which fixed the plant inside the printer on 1,008 floor-panes of the sweep. Two overlaps remain in the office files, and each needs a choice:

- **A flower over the vending machine's base,** on about 2,350 floor-panes. The two footprints only touch, so the rule leaves it. Fixing it needs either a file change (move the flower) or a rule that counts a piece's pad. Counting pad would also thin rows of optional plants whose bases touch, which some layouts draw on purpose.
- **A bin hidden behind the pantry counter,** on about 1,800 floor-panes. Neither piece is optional, so no rule that only drops optional pieces can fix it. It needs a file change, or the bin marked `optional`.

The office files were generated by scripts recorded only in `docs/superpowers/plans/2026-11-28-layout-files-4b-method.md`, so a file change means editing the drawings by hand.

## Build can accept a floor agents can't reach (found 2026-11-28)

`layout.Build` checks for sealed pockets cell by cell, but agents route on a coarser grid of 4-pixel cells. So a layout can build cleanly while part of the floor is out of the agents' reach. An early draft of `study-room` did exactly that: everything south of the table was unreachable, the north desks were silently turned to face south, and the stops couldn't be reached. The drawing was fixed, and `study_room_test.go` checks that layout across the short sweep: no desk turned, every stop with a way in. The gap in `Build` remains for any layout. A fix would make `Build` refuse, or fall back from, a floor whose seats or stops are unreachable on the routing grid.
