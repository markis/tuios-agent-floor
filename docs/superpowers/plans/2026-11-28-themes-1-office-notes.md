# Themes, stage 1 (the office): notes

## Left for later

From the final reviews' minor findings (`final-review-a.md`, `final-review-c.md`), those in the loaders, `art`, `world` and `theme` that the fix wave did not fix. The reviewer's place is given with each.

- **A M2, a theme's `layout` is not checked at load** (`internal/scene/world/world.go:238`). `layout = "nowhere"` loads, and `blueprint.Check` refuses it as the office starts, naming no file or line of the theme. Checking it in `world.Load` needs `world` to know the built-in layouts, which `blueprint` holds and `world` does not import.
- **A M3, a theme that inherits its pack is named as its base** (`internal/scene/art/pack.go:214`, `internal/scene/blueprint/bundled.go:331,343`). `Pack.Theme()` is the directory the manifest was read from, so the missing-piece error of a theme with `base = "office"` and no pack of its own says "theme office". Not reachable in stage 1, which has one theme; the fix spans `art` and `blueprint`.
- **A M4, values that load and do nothing** (`internal/scene/world/parts.go:451`, `internal/scene/world/world.go:344`). `desk_bulb_key` and `clock_face_key` are now checked against the pack's palette, but nothing reads them yet. A pose drawn by a piece that is no figure (`seated = "door"`) is still accepted: a check needs a definition of a figure's piece first (a head mark on every frame, say).
- **A M11, three things are called a theme**: `config.Theme`, `theme.Theme` and `world.World`. A naming question, not a fix.
- **A M12, `assets.FS` is an exported variable** (`assets/assets.go:16`), which the loaders read and only the dock test's child process replaces.
- **C M6, signals depend on each other in ways `world.Signals` does not say** (`internal/scene/world/signals.go`). Left until Important 3 (`face_tint` without `monitor_glow`) is settled, so that the comment says what the code does after it.
- **C M7, no painter consults a part's `Kind`** (the painter packages). `World.Check`, which `world.Load` and the engine both run, now holds every part's kind values non-nil; a painter that chooses by `Kind` is for the first part with a second kind.
- **C M9, the built-in painters' catalog is closed to a theme** (`internal/scene/paint/piece.go:16`). `art.BuiltinPainters` now lists the names a catalog may use, and the load refuses any other; the design's as-built section does not say so yet.
