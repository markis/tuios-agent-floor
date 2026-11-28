# Layout files: where things stand, 2026-11-28

For a person returning to this work. The design is `docs/superpowers/specs/2026-11-27-layout-files-design.md`, and its last section, "Outcome, 2026-11-28", has the full account.

## Where things stand

Stages 1, 2, 3A, 3B and 4A are built. Stage 4 as written (five stretching files that match today's office, with `Compute` removed) cannot be met, and the owner has not yet chosen what to do instead. The repository is in the state of way 1 below without its optional part: `Compute` makes today's office directly, exactly as before, and nothing was removed.

Stage 4A proved that today's office at any one pane size is a layout file. Lifted and built back, it is the same office in everything the rest of the program reads on all 12,290 floors tested, and `blueprint.Write` wrote 3,060 floors that read back as exactly the same floor. The measurement (`2026-11-28-layout-files-4a-parity-notes.md`, sections 3 and 4) found that across pane sizes each floor shows 83 to 136 different sets of pieces present, and that fixed, stretch and tile marks cannot follow them.

## What works today, from a user's side

- `layout = "name"` in `config.toml`, or `--layout NAME` on the command line, chooses a built-in layout. With none chosen the office is today's, unchanged.
- One layout ships, `open-floor`.
- `go run ./cmd/snap --layout open-floor out.png` draws a layout without running the office.
- `go run ./cmd/layoutgen --floor N --cols C --rows R out.layout` writes today's office at one pane size as a layout file, exact at that pane. It is a starting file to edit, not a layout that follows today's office as the pane changes.
- `docs/LAYOUTS.md` is the guide to writing a layout.

## The branches

`main` holds stages 1 to 3A. `layout-files-3` holds 3B. `layout-files-4` holds 4A and this document. Neither of the last two is merged into `main`.

## How to check the work

`go test -short ./...` runs the quick checks. `go test ./...` without `-short` runs the full sweeps, which take about a minute.

## The decision that is open

Which way stage 4 goes. The owner has been given three; two independent reviews recommended the first.

1. Today's office stays procedural (`Compute`), and file layouts are for new offices. Optionally, today's office is delivered through `Lift` and `Build`, so there is one builder.
2. Five stretching files that are recognisably today's office but differ from it at most sizes, with `Compute` removed.
3. Placement rules that match `Compute` everywhere, which breaks the design's rule of no expression language.

The first concrete step for each:

1. Nothing needs doing to keep the current state. To take the optional part, route `Compute`'s result through `layout.Lift` and `layout.Build` in the one place the engine asks for today's office, and run the full sweeps.
2. Choose the format additions the files need (percent splits between panels, a cut mark inside a tile, a per-piece minimum pane size, desk numbering per tile copy, a floor-to-layout table, a seeded pick), and write a plan for the first of them.
3. Write down the placement rules to be built (slide clear of a set, gives way, nearest free spot, clamps, percent with a minimum, conditions, seeded scatter), and have the owner rule on the exception to the no-expression-language rule before any code.
