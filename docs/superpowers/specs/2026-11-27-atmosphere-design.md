# Atmosphere: the skyline and the CPU sky

Status: draft for the owner's review, 2026-11-27.
Branch: `atmosphere`, from `main` at fb8b5e3.

## Intent

The office's windows show a flat sky colour today (`paint/background.go`
`paintWindows`: "the rest of what is seen through them is not drawn yet").
This slice draws what is outside: a city skyline and a sky. The sky does two
jobs. It keeps the time of day, with the sun, the moon, the stars, and dawn and
dusk colours, so the office looks alive. Its clouds also show how hard the
machine is working.

Owner, 2026-11-27: "I would like the atmosphere to represent how much cpu
usage is happening, but still look good." Then: "I don't think I want
different weather events (rain, lightning, etc.) What I would like is a city
skyline that stays once it's loaded. But then there are clouds out the window
and the amount of clouds float by and represent a cpu usage graph over time,
going from left (oldest) to right (most recent)." The machine is the remote one
the office and the agents run on. The owner confirmed this: "it would be the
usage on the remote machine".

So the windows are a quiet, good-looking graph of the last ten minutes. You can
glance at them and see whether the machine has been busy, when it was, and
whether it still is.

## Goals

- **A fixed skyline.** The city skyline in the windows stays once drawn. It
  does not change from frame to frame or as agents come and go.
- **The time of day.** The sky keeps it: the sun and the moon on their arcs,
  stars at night, and dawn and dusk colours, with the city's windows burning at
  night.
- **Clouds as a CPU graph.** Clouds float across the windows. They are the
  machine's CPU over the last 10 minutes (owner's choice of span): the oldest
  at the west (left) end of the window run, the newest at the east (right)
  end. The busier the CPU was at a moment, the more cloud that moment's stretch
  of sky holds. The clouds drift left as time passes, so a busy spell rolls
  across the windows and off the west end.
- **Separate clouds.** The clouds are the reference's puffy cumulus, not a
  continuous bank (owner's pick, approach B below).

## Non-goals

- **Weather events** (owner): rain, snow, fog, smog, wind-driven rain, storms,
  lightning, and rain or snow on the glass. The clock's 10-minute weather cycle
  goes, and so does the `--weather` option (my call: with no weather left, the
  option would do nothing).
- **The rest of the reference's atmosphere stage,** each a later slice (my call;
  proposed to the owner, who went ahead without objecting): fireworks, pets and
  creatures, holiday decorations.
- **Any other machine's CPU,** including the laptop the owner connects from,
  and per-agent CPU. It is the whole machine the office runs on.
- **A CPU number on screen.** This slice adds no footer figure and no axis. The
  windows are the whole display.
- **Keeping CPU history between runs.** The sky starts clear when the office
  opens and fills in from the east end.
- **Any change to tuios.**

## Anti-goals

- **Never a gauge.** It must still look like a sky with clouds. No bars, no
  axes, no hard-edged blocks, no numbers in the windows.
- **Never a cost the office can feel.** Sampling the CPU must not make the CPU
  busy. Clouds rebuilt every frame must not push a frame past its budget. The
  agent card took a frame from 0.35 to 0.45 ms at 140x43, and this should stay
  in that range.
- **Never a broken office.** On a system where the CPU can't be read, or if a
  read fails, the sky shows no clouds (it is never a crash or an error banner).
  The failure is logged once.
- **Never clouds in front of the city.** The city stands in front of the
  clouds, as in the reference.

## Constraints

- **References are read-only.** Port from the reference (at d2b74bb1): its
  `skyline.rs` (the city), `outside.rs` (what a window shows: sky, clouds,
  city, and how a bay's panes see one strip), `celestial.rs` (sun, moon, stars),
  and `clouds.rs` (cloud masses, lobes, lighting and the deck far to near). Read
  the Rust only. Never build or run it, or any part of the reference. The
  earlier office is read-only too.
- **The art is already here.** The bundled art already has the city's pieces:
  `assets/building_*.sprite` and the `pack.toml` entries. Check what else the
  city needs (materials, planes) against `skyline.rs` and the pack loader in
  `internal/scene/art`.
- **The sky model is already here.** `internal/scene/sky` holds the hour,
  sun and moon timing, and the tones (`Resolve`, `Moment`, `Tones`). It is a
  port of the reference's `sky` and `atmosphere.rs`. Weather leaves it pinned to
  clear. The builder decides whether the remaining weather and lightning code
  is removed or left pinned, as long as nothing reachable shows weather.
- **More than Linux** (owner, 2026-11-27: "add gopsutil so that it supports
  more than linux"). The CPU is read through `github.com/shirou/gopsutil/v4`'s
  `cpu` package, the slice's one new dependency. On macOS, gopsutil v4 reads
  the Mach `host_statistics` counters through purego, with no cgo
  ([gopsutil cpu docs](https://pkg.go.dev/github.com/shirou/gopsutil/v4/cpu)).
  On Linux it reads `/proc/stat`. Builds must pass with
  `CGO_ENABLED=0 GOOS=linux go build ./...` and
  `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...`. macOS is checked by
  cross-compiling only: no Mac is available here, so the owner's run on a Mac
  is the live check. A Mac's office shows that Mac's CPU.
- **The scene stays pure.** Nothing under `internal/scene` reads the clock,
  the filesystem or the CPU. The CPU history arrives in `scene.Input` as data,
  as the agents do.
- **Lint and tests.** `.golangci.yml` is the owner's and is never edited. All
  code passes `golangci-lint run ./...` with 0 issues. The gate is: `gofmt -l .`
  empty, `go vet ./...`, `go mod tidy -diff` empty, and
  `go test -race -count=1 ./...`.
- **Tests stay away from the owner's things.** No test touches the owner's live
  tuios daemon or socket, their Claude files or tmux. The sampler reads its
  counters through a small seam (for example a func returning
  `[]cpu.TimesStat`), so tests feed it fake counters. No assertion depends on
  the real machine's CPU.
- **Reference snapshots.** The engine tests in `internal/scene` compare against
  the reference's snapshots in `internal/refimg/testdata`, and they mask the window
  glass today. The reference's snapshots show its own weather's clouds. Cloud pixels
  therefore stay masked. The builder may unmask the city and the sky where the
  port matches the reference pixel for pixel, which would be a fidelity check. The
  PNGs themselves never change.

## Approaches (for the clouds)

The owner picked one of two, on 2026-11-27:

- **A. A cloud bank traced by the graph.** One continuous bank hangs from the
  top of the windows, and its puffy lower edge follows the CPU curve. It reads
  most precisely as a graph. Under steady load it becomes a flat overcast
  ceiling, which looks least like clouds floating by.
- **B. Separate clouds floating by (picked).** Each short slice of time puts
  clouds in its stretch of sky: more and bigger, reaching further down the
  glass, the busier the CPU was. An idle machine leaves clear sky. You read
  busy and quiet spells from how crowded the sky is, not exact values. It looks
  most like a real sky, which is what "still look good" asks for.

The skyline and the sky's bodies had one sensible approach: port the reference's.
Its buildings are already in the bundled art, and every placement is a hash of
position. So the city never changes, and a wider pane shows more of the same
city.

## Design

### The CPU history (outside the scene)

- **Sampler.** A small package, for example `internal/cpu`, reads the whole
  machine's CPU times about once a second (my call), with gopsutil's
  `cpu.Times(false)` (one aggregate row). Busy is the share of time that is
  neither `Idle` nor `Iowait`, from the difference between two reads, across
  all cores together: one percentage for the machine, like the overall line in
  `top`. macOS reports no iowait, which then counts as zero.
- **Slices.** Samples are averaged into slices of 15 seconds (my call), so 10
  minutes is 40 slices. Each slice keeps its start time and its average busy
  share (0 to 1).
- **History.** It holds the last 40 closed slices plus the one filling now.
  Nothing is written to disk.
- **Where it lives.** It runs in `cmd/tuios-agent-floor` beside the tuios source,
  with no goroutine left behind on exit. The office reads the newest history
  each frame through a function on `tui.Live`, as it reads the scene, and
  hands it to `scene.Input`. A nil history means no clouds.
- **When gopsutil can't read the CPU** on a system, or a read fails, the
  history stays empty and the failure is logged once. A later successful read
  resumes it.

### The skyline

- **What's ported.** Port `skyline.rs` (`CityStrip`): buildings far to near
  along the window run, from the pack's building pieces. Each choice is a hash
  of position, and the burning windows at night come with it.
- **What a window shows.** Port `outside.rs`'s parts for this: one strip
  spanning the wall's window run, each bay's panes showing their own stretch of
  it, and joinery never drawn over.
- **When it changes.** The city depends only on the layout (the window run and
  glass height) and the theme. It is cached per layout, so it is computed once
  per size, not per frame. A resize refits it, and it is the same city every
  time. A higher floor sees the nearer planes lower; its altitude counts its
  floor against the highest an office can have (floor 10), not against the
  floors in use, so a floor's city holds as the building grows over it or
  shrinks back. Here the port leaves the reference, which counts from its building's
  top floor.
- **Tests.** The city doesn't change across frames, agent changes or a pause.
  Two panes of one window show one continuous strip.

### The sky

- **What's ported.** Port `celestial.rs` for the sun and moon discs on their
  arcs and the stars at night, with the sky's gradient from the existing
  `sky.Tones`/`Moment`.
- **Draw order on the glass,** back to front: sky, bodies, clouds, city.

### The CPU clouds

- **Coordinates.** The window run, from the west end of the westmost glass to
  the east end of the eastmost, is the time axis. Its east end is the frame's
  now, and its west end is 10 minutes earlier. A moment's x is
  `run.west + run.width × (1 − age / 10 min)`.
- **Drift.** Clouds drift by wall time: the frame's instant (`clock.Timing.Now`),
  so a pause (`p`) freezes them and they jump to the present on unpause, like
  everything else.
- **A slice's moment** is the middle of its 15 seconds (my call).
- **A slice newer than the frame's instant isn't drawn** (my call). Its age
  would be negative, which happens under a pause when the frame's instant is
  frozen. It isn't clamped to the east end.
- **Per-slice clouds.** Each closed slice puts clouds in its own stretch of the
  axis, centred on its moment. They're shaped by the reference's cloud masses (lobes
  over a flat base, lit by the sun or moon through the existing tones).
- **Stable shapes.** A slice's clouds are seeded by the slice's start time, so
  a cloud keeps its shape as it drifts and doesn't reshape between frames.
  Shapes are cached per slice and dropped when the slice ages past the west
  end.
- **How much cloud.** The amount follows the slice's busy share, monotonic in
  it. The builder picks the table, within these limits:
  - Under about 3% busy: no cloud.
  - A light load: a wisp or two, high up.
  - Heavier load: more masses and bigger ones, reaching further down the
    glass.
  - Full load: the slice's stretch is crowded down to about the city's
    rooftops, the masses overlapping their neighbours.
  - The mapping is linear in the busy share, with that small floor (my call:
    honest, and the owner can ask for a curve after seeing it).
- **Arrival.** A slice's clouds are born when the slice closes, entering at
  the east end as the drift carries them into view. The slice still filling
  shows nothing yet.
- **Floors.** Every floor's windows show the same sky.
- **Motion tiers** (my call):
  - `--motion full` drifts smoothly.
  - `--motion calm` moves the clouds on its own beat (`CalmTick`), as Calm does
    for every loop.
  - `--motion still` doesn't drift. The clouds step one slice to the west each
    time a slice closes (every 15 s), and nothing else in the sky moves.
- **Room light.** Clouds change only the windows. The room's light is clear
  sky light for the hour.

### What goes

- **Weather and its option.** The clock's weather cycle, the `--weather`
  option, and weather's effect on the room's light and the glass. The office
  is always under a clear sky; the clouds are the CPU's.
- **Weather tests.** Tests that pin weather behaviour that can no longer be
  reached go with it. Tests of the remaining sky model stay.

## Left to the builder

- Package and type names, the sampler's exact interval, and how the history
  is handed to the office.
- The amount-of-cloud table within the limits above. Pin it with tests
  (idle gives no cloud pixels; a busier slice gives no fewer cloud pixels; full
  load stays above the city).
- How much of the reference's `clouds.rs` deck and lighting carries over. The look
  must stay the reference's cumulus.
- Narrow panes: at `Need()` (55 columns) the run is short and slices are a
  pixel or two apart. Clouds may overlap or scale down there, as long as they
  still read as clouds.
- Whether the weather code is removed or pinned.
- README: replace the `--weather` text with a paragraph on the skyline and the
  CPU clouds.
- `cmd/snap` shows the skyline and a clear sky, with no history. A flag for a
  synthetic history is the builder's call.

## Decisions I made for the owner to check

- **Whole-machine CPU:** all 32 cores as one percentage, not just the agents'
  processes. It is read through gopsutil (owner's call), so it works on Linux
  and macOS.
- **Clouds start clear** when the office opens and fill in from the east end.
  No history is kept on disk.
- **No CPU number anywhere,** and the room's light ignores the clouds.
- **Linear mapping** with a small floor, so typical light loads on 32 cores
  show only a few wisps. Builds and test runs fill the sky.
- **The `--weather` option goes.**
- **Under `--motion still`,** the clouds step once every 15 seconds instead of
  drifting.
- **Fireworks, pets and holidays** are a later slice.

## Amendment, 2026-11-27 (during the build)

The final review found that the neon sign hangs over the first window and
covers the clouds' rows, which hid the oldest part of the graph. That was
25% of the 10 minutes at 140x84, and all of it in the smallest pane. The
cloud axis therefore starts at the first glass column east of the sign, not
at the westmost glass, so the whole 10 minutes lies on visible glass. A pane
with no glass east of the sign, such as the smallest pane the office runs in,
shows no clouds. The README says so. This is the controller's ruling, made
for the owner to check.
