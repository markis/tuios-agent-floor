# Layout files: where things stand, 2026-11-28

For a person returning to this work. The design is `docs/superpowers/specs/2026-11-27-layout-files-design.md`, and its last section, "Outcome, 2026-11-28", has the full account.

## Where things stand

Stages 1, 2, 3A, 3B, 4A and 4B are built. Stage 4 as written (five stretching files that match today's office, with `Compute` removed) cannot be met. The owner has not answered which of the three ways forward to take. 4B took option 2 forward without that answer, on what the owner had said when the design was written, before the measurement ("every layout is a file", "as close as possible"), and built it as an approximation: today's office exists as layout files, chosen with `--layout office`. The default has not switched: with no layout chosen the office is `layout.Compute`'s, exactly as before, and nothing was removed. The owner has not yet reviewed the differences.

Stage 4A proved that today's office at any one pane size is a layout file: lifted and built back, it is the same office in everything the rest of the program reads on all 12,290 floors tested. The measurement (`2026-11-28-layout-files-4a-parity-notes.md`, sections 3 and 4) found that across pane sizes each floor shows 83 to 136 different sets of pieces present, which fixed, stretch and tile marks alone cannot follow.

Stage 4B added seven fixed format additions in two rounds (percent panels, the `T` tile cut, `from`/`until`, `@desks pods`, `@exact`, the lane share, `@pieces numbered`), five variants as chains of 20 to 29 drawings (128 layout files, 3,991,931 bytes embedded), the layout `office`, a closeness measure with a ratchet test, and `docs/office-files-differences.md`. Floor 0 is exact at the three reference panes. Elsewhere desks, lane, zones and walls match on nearly every pane and furniture and some desk rows differ; by variant, 3 to 7 of 619 panes are identical and 16 to 60 more differ in furniture only (numbers from `docs/office-files-differences.md`).

## What works today, from a user's side

- `layout = "name"` in `config.toml`, or `--layout NAME` on the command line, chooses a built-in layout. With none chosen the office is today's, unchanged.
- Two layouts ship: `open-floor`, and `office`, today's office as files (exact at three panes, close elsewhere; see `docs/office-files-differences.md`, and `docs/office-files-pictures/` for pictures of floor 0).
- `go run ./cmd/snap --layout open-floor out.png` draws a layout without running the office.
- `go run ./cmd/layoutgen --floor N --cols C --rows R out.layout` writes today's office at one pane size as a layout file, exact at that pane. It is a starting file to edit, not a layout that follows today's office as the pane changes.
- `docs/LAYOUTS.md` is the guide to writing a layout.

## The branches

`main` holds stages 1 to 3A. `layout-files-3` holds 3B. `layout-files-4` holds 4A, 4B and this document. Neither of the last two is merged into `main`.

## How to check the work

`go test -short ./...` runs the quick checks. `go test ./...` without `-short` runs the full sweeps, which take about a minute.

## The decision that is open

Whether the default switches. Read `docs/office-files-differences.md` (and look at `docs/office-files-pictures/`) first. If you say to switch, the plan is `2026-11-28-layout-files-4b-switch.md`, not started. Expect, on switching: agents may sit at different desks than before on panes where desk order or desk count differs, furniture differs as the differences document lists, and the golden files are re-recorded for the file offices. Switching forecloses keeping `Compute` as the default with the files as an option, which is the state today. Not switching costs nothing: `office` stays available as it is.
