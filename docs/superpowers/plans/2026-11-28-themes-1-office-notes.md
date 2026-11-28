# Themes, stage 1: notes

## Left for later

Findings of final review C (`.superpowers/sdd/2026-11-28-themes-1-office/final-review-c.md`) that the stage-1 fix wave did not take. Each is the reviewer's line.

### Painters

- **M2. A sign that dims must stutter.** `world/parts.go:252` (`StutterFlashesMS`, no `len` tag; the default is 1 to 64). An empty `stutter_flashes_ms` is refused, so a theme cannot keep `neon_dim` and drop the stutter. `room.shortestFlashMS` handles "none", which cannot happen. (World's; read, not run.)
- **M3. `paint.Context.Signals` is never read.** `paint/frame.go:29`, set at `engine.go:253`. Every signal is gated in `figure`, `light` or `room`. The field is dead plumbing, and it invites a second gate in `paint`. Left: tests in `paint` and `engine.go` build it.
- **M4. Small per-frame costs, none measurable.** `paint/background.go:49` `carpetOf` allocates the tone table every frame, and `at` divides by a variable period for every floor pixel. `figure/pose.go:33-39` `in.piece` does a map lookup and a scan of piece names for every placement, every frame. `paint/piece.go` `applianceOverrides` and `paint/figures.go` `propOverrides` build a map a call, as the functions they replace did. Benchmarks: one more allocation a frame, no slowdown.
- **M5. The `Halo` signal and its four values change no pixel of any office frame the reviewer drew.** `paint/frame.go:100` paints the halos before the fixtures, and the desk art covers the patch. The frame net cannot catch a wrong read of `monitor_halo_intensity`, `_w`, `_h` or `_share`; only light's unit tests hold them.
- **M6. Signals depend on each other in ways `world.Signals` does not say.** `Halo` shows nothing without `MonitorGlow`. (`FaceTint` needed it too: fixed, I3.) `IdleDim` off also removes the standby glow of occupied desks and stops a vacant floor's lamps dimming, while `NeonDim` still starves the sign of that same vacant room. With `token_tower` off, only the papers go; the cup stays.
- **M7. No painter consults a part's `Kind`.** All of the painter packages; `Wall.Band` is not read at all. Fine for stage 1 (one kind a part); the same gap as I4, which is not in this wave's painters.
- **M8. Identity is proven on amd64 only.** The goldens, the reference images and the reviewer's probe ran on linux/amd64. The refactor kept the explicit `float32(...)` casts that stop arm64 fusing a multiply-add; nothing ran on arm64.
- **M9. The built-in painters' catalog is closed to a theme.** `paint/piece.go:16` (`painters`). Eleven painters draw pieces by code a catalog entry names; their colours are the variant's and the part's, their shapes are code. This is the design's "built-in computed kind"; the design's as-built section now says so.
- **I1 (Important, not taken by F3).** A seam above 0.5 paints black into the sky, and with 16 sky bands panics: `outside/sky.go:88-91` `band` returns `light.Nearest(...)` unclamped (fix: `min(..., s.n-1)`, or cap `Seam` at 0.5 in world). It is an Important, in `outside`, listed here only because this agent's scope was the minors there; whoever takes it should check the other agents did not.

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

### Loaders


From the final reviews' minor findings (`final-review-a.md`, `final-review-c.md`), those in the loaders, `art`, `world` and `theme` that the fix wave did not fix. The reviewer's place is given with each.

- **A M2, a theme's `layout` is not checked at load** (`internal/scene/world/world.go:238`). `layout = "nowhere"` loads, and `blueprint.Check` refuses it as the office starts, naming no file or line of the theme. Checking it in `world.Load` needs `world` to know the built-in layouts, which `blueprint` holds and `world` does not import.
- **A M3, a theme that inherits its pack is named as its base** (`internal/scene/art/pack.go:214`, `internal/scene/blueprint/bundled.go:331,343`). `Pack.Theme()` is the directory the manifest was read from, so the missing-piece error of a theme with `base = "office"` and no pack of its own says "theme office". Not reachable in stage 1, which has one theme; the fix spans `art` and `blueprint`.
- **A M4, values that load and do nothing** (`internal/scene/world/parts.go:451`, `internal/scene/world/world.go:344`). `desk_bulb_key` and `clock_face_key` are now checked against the pack's palette, but nothing reads them yet. A pose drawn by a piece that is no figure (`seated = "door"`) is still accepted: a check needs a definition of a figure's piece first (a head mark on every frame, say).
- **A M11, three things are called a theme**: `config.Theme`, `theme.Theme` and `world.World`. A naming question, not a fix.
- **A M12, `assets.FS` is an exported variable** (`assets/assets.go:16`), which the loaders read and only the dock test's child process replaces.
- **C M6, signals depend on each other in ways `world.Signals` does not say** (`internal/scene/world/signals.go`). Left until Important 3 (`face_tint` without `monitor_glow`) is settled, so that the comment says what the code does after it.
- **C M7, no painter consults a part's `Kind`** (the painter packages). `World.Check`, which `world.Load` and the engine both run, now holds every part's kind values non-nil; a painter that chooses by `Kind` is for the first part with a second kind.
- **C M9, the built-in painters' catalog is closed to a theme** (`internal/scene/paint/piece.go:16`). `art.BuiltinPainters` now lists the names a catalog may use, and the load refuses any other; the design's as-built section does not say so yet.
