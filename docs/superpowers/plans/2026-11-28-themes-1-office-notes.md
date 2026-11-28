# Themes, stage 1 (the office): notes

## Left for later

### Layout and blueprint

From final review B's Minor findings (`.superpowers/sdd/2026-11-28-themes-1-office/final-review-b.md`), not fixed in the fix wave:

- **2 (the design).** "a theme with no base must carry all 29 office kinds. Worth stating in the design before stage 2." The code half is fixed: `Check`'s and `Floor.Check`'s errors say the entry is a furniture kind's, which every office is built with, and `MinSize` is false where the pack lacks one. The design document is not this fix's to edit.
- **3.** "The dropped gate is not in `docs/FOLLOW-UPS.md`. The ledger says 'Logged as a follow-up'. [...] it is recorded only in the design's 'as built'. Add the entry." Left because `docs/FOLLOW-UPS.md` is outside this fix's packages and has uncommitted changes in the main checkout, so a commit touching it would collide at the merge.
- **4.** "The per-pack layout cache is never emptied. `bundled.go:64`. [...] Key by something stable, or evict, when that arrives. `layout.tables` (`decor.go:220`) has the same shape and is small." There is one pack a process today.
- **6.** "`cmd/layoutdiff` loads the office theme twice, as two packs. `cmd/layoutdiff/main.go:69` loads its own, and `layouttest/panes.go:20,38` reads `worldtest.Office().Pack` for the panes." The output is right today, and `cmd/layoutdiff` is outside this fix's packages.
- **8.** "`TestOnlyThePainterListsTheFixtures` was loosened, reasonably. [...] A `Fixture` field of function type that is called would now slip through; there is none." No action asked.
- **9.** "nothing in `layout` bounds the sign, the indicator or the seats against the pane. With `neon_panel_w = 1024` every pane from 40 wide still builds [...]; `floor_indicator_rows = 1024` gives an indicator span 1,024 rows tall; `desk_walk_y_off = 40` builds with seats 40 rows south of their desks." This is a question for the painters, and needs bounds in the room or clipping in each painter.

Found while fixing Important 1, where a file that fails against a pack is now set aside alone:

- With a five-row apron (`wall_band_to_top_margin = 5`), `office-standard`, `office-senior`, `office-open-plan` and `office-dense` parse and pass `Check`, but lay out at no pane: 0 of 1,333 panes from 40x30 to 418x300 (a throwaway scan, 2026-11-28). Their desks' region starts on the floor's first row, which a five-row apron covers. `Resolve` refuses that at every size with `region "desks": lies outside the floor`, the rule `docs/LAYOUTS.md` states ("A region or a finish must stay on the floor below the apron"). So those layouts read "too small" at every size, and `MinSize` says 55x45. `open-floor` and `study-room` lay out. A parse-time rule that an `@apron` panel's apron rows hold no region would set such a file aside instead, and `Check` would name it and its line.
- A chain that holds a file set aside is refused as a whole by `Check`, as one naming a piece the pack lacks already was. So a theme with a five-row apron is refused `office-lounge`, and the office (`""`), only because `office-lounge-25`, its last fallback, does not parse. Falling back past a file set aside would let the layout through, but `Check` and `docs/LAYOUTS.md` refuse the whole chain today.
