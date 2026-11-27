# Layout files, stage 1 (catalog): notes for stage 2

Stage 1 moved the furniture table into `[furniture.*]` in `assets/pack.toml`.
`layout.Def`, `RepelsPlants`, `seatsOf` and `paintPiece` read it. The Go table
is gone; `catalog_test.go` keeps a frozen copy (`legacyDefs`) and
`TestDefIsTheCatalogs` pins the catalog to it, so a number on an entry a
`FurnitureKind` maps to cannot change without changing that test.

## Single-source check (branch `layout-files`)

- `grep -rn 'DwellWindow{[0-9]' internal --include='*.go' | grep -v _test.go`: prints nothing.
- `grep -rn 'case Couch:\|case Printer:' internal/scene/layout --include='*.go' | grep -v _test.go`: prints nothing.

## Dead constants removed

`seatApproach`, `barApproach`, `DeskApproach`, `ApproachAll` and
`PlantFootprint` (layout/decor.go) were used only by tests once Task 3 deleted
the constructors. All five are deleted; their tests read the same value from
`Def` (or state the literal side set), with every assertion kept. None stays.

## Switches on kinds outside `layout` (stage 2 targets)

Waypoint kind (`layout.WaypointKind`):

- internal/scene/chitchat/chitchat.go:136 `classOf`: switch at :137 maps each kind to solo, group or notSocial. Catalog `chat` already holds this (pinned by `TestTheCatalogsChatIsTheClass`, internal/scene/chitchat/catalog_test.go). `Supports` (:149) rides on it.
- internal/scene/figure/seat.go:31 `seatedFurniture` (switch :35): couch, sofa, chair seat at seat height. Catalog `pose`.
- internal/scene/figure/seat.go:43 `back`: compares against `CouchWaypoint`, `MeetingSofaWaypoint` (:44). Catalog `pose = "sit"` at a seat facing north: the occupant is seen from behind. (`flip_back` is not this: it is on the body, `meeting_sofa`, and says how the body is drawn where we see its back.)
- internal/scene/figure/seat.go:53 `sideFlip` (switch :57): chair and island mirror on opposite facings. Catalog `pose = "side"` (the chair) and `pose = "stand_side"` (the island stander).
- internal/scene/figure/seat.go:68 `spriteFor` (switch :75): couch/sofa back, chair side-seated, pantry holding coffee. Catalog `pose` and `coffee`.
- internal/scene/walk/target.go:180 `carriesCoffee`: `t.kind == layout.PantryWaypoint`. Catalog `coffee`.

Furniture and fixture kind:

- internal/scene/walk/leg.go:117: `s.ApproachPoint(layout.Desk, ...)`, a lookup by the constant `Desk`, not a switch; needs the desk entry by name once kinds go.
- internal/scene/paint/furniture.go:202: `layout.Def(layout.MeetingChair).Visual`, same sort of constant lookup.
- internal/scene/paint/fixtures.go:37 `sparedTheWash`: `k == FixtureNeonSign || k == FixtureClock` (:38), kinds the engine draws itself.
- internal/scene/paint/fixtures.go:45 `paintFixture`: switch on `f.Kind` for `FixtureDesk` (:46), `FixtureDoor` (:48), `FixtureNeonSign` (:51), `FixtureClock` (:53); default (:55) is the catalog path. These four are engine-drawn on purpose.
- internal/scene/paint/fixtures.go:28: `f.Tie == layout.FixtureOver`, a tie mode, not a kind.
- internal/scene/paint/piece.go:14 `painters`: code-drawn pieces keyed by catalog name (`painter` key in the table), not by kind. A `sprite` is resolved to its `art.Piece` when the pack loads (`art.Furniture.Piece`), not in paint.

Inside `layout` itself, `SeatedFootCell` and `WaypointKind.Kind` still switch on kinds
(they map to something other than a catalog number); not listed with file:line
because stage 2 is about the outside.

## Awkward in the catalog's shape

- Names do not match kinds one to one: `couch` is `couch_seat`, `MeetingSofa` is `meeting_sofa_seat` while `MeetingSofaBody` is `meeting_sofa`, `pantry` is `pantry_counter`, `PlantFicus` is `plant`. `catalogNames` (layout/catalog.go:6) is the hand-kept bridge; stage 2 should key by catalog name and drop it.
- A piece the office lays by hand but no `FurnitureKind` names (rug, doormat, runner, and others) is a catalog entry reached by name only; two ways in to one table.
- The whiteboard is two entries: `whiteboard` (the `Whiteboard` kind, center-pinned, looping, in the aisles) and `whiteboard_wall` (the wall decor, pinned top-left, still). They share the sprite and the numbers, which `TestTheWallWhiteboardIsTheAislesHungStill` keeps equal; Go sizes the wall one by `Def(Whiteboard)`.
- Behaviour traits (`pose`, `chat`, `coffee`, `flip_back`) are still read by tests against the Go switches above, not by the switches. Stage 2 replaces the switches, then the pinning tests become the tests of the catalog read.
- Waypoint kinds, furniture kinds and fixture kinds are three enums over one catalog; the catalog has no field saying which a piece is.

## Open schema question for the owner

A body's `seats` carry offsets and facings only. Dwell, approach, pose and chat live on separate seat entries (`couch_seat`, `meeting_sofa_seat`, `island_stand`) that Go joins to the body by kind: internal/scene/layout/compute.go:674 (the lounge couch's seats) and :713 (a meeting sofa's), and internal/scene/layout/rooms.go:386 (the island's stands).

One body, `meeting_sofa`, serves two seat types: `couch_seat` (group chat, footprint 8x7) on the lounge couch, and `meeting_sofa_seat` (solo, no footprint) in a meeting room.

Stage 2 needs each waypoint to carry its piece and its seat, so the options are a seat-type key on each seat, or a separate lounge-couch body sharing the sofa's sprite. The owner decides before stage 2 is planned.

## Left as it is, by the final review

The whole-branch review looked at each of these and judged it safe to leave. Stage 2 touches most of these files, so they are listed here to be picked up in passing.

- `art/furniture.go`: an entry may list the same trait twice; no test covers an unknown key inside a `seats` table (it is reported correctly) or every wrong-length array.
- `layout/catalog.go`: `defOf` turns an unknown ground word into the zero value (the parser rejects one first); `hasSide` is hand-rolled; `seatsOf` returns the catalog's own slice, which its callers only read.
- `layout/catalog_test.go`: `legacyDefs` repeats the rows `TestFurnitureTableValues` holds in `decor_test.go`; one can go once the kind enums do. `TestTheSeatsAreTheCatalogs`' third assertion compares the catalog with itself.
- `layout/decor_test.go`: the plant-pot test compares the ficus with itself; 6x3 is pinned by `legacyDefs`.
- `paint/fixtures_test.go`: the loop check runs one way, so a stray `loop` trait is not caught; the plant set is an enum range; `applianceAt` falls back silently to kind 0.
- `assets/pack.toml`: the `area`, `desk` and `light` traits, and the `facing` and `dy` of `meeting_sofa`'s seats, are declared and not yet read. A sprite entry's `visual` is not compared with its sprite's frame (the desk's art is 9 rows, its `visual` 8). The kitchen island's stand offset is the literal 13, no longer derived from its width and pad. No layout places a `bulletin_board`, so nothing checks its pivot.
- `layout` reads the catalog from `art.BundledFurniture()`, a global parsed at package init, while the painter reads the pack `main` loaded. The pack is parsed twice (about 10 ms each), and a bad embedded pack panics before `main`'s error path. Settle it when `layout` gets one entry point in stage 3.
- `paint/fixtures.go`: `steamSpout` uses hand-tuned offsets keyed on the large pantry art, not the sprite's `steam` mark the design describes. Moving it risks pixels.
- `pantry_counter` has `visual = [0, 0]` and its two sizes live in Go (`layout/rooms.go`). Stage 3's alternatives will probably want two entries.

## Decided: the lounge couch is its own body

Owner, 2026-11-27, on the open schema question above: "go with the separate body".

So each body has one seat type. A new `lounge_couch` entry shares the `meeting_sofa` sprite and carries the lounge's three seats; `meeting_sofa` keeps the meeting room's. Each body's seats then take their dwell, approach, pose and chat from one seat entry, and no seat needs a seat-type key. Stage 2's plan builds this.
