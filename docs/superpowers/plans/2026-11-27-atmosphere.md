# Atmosphere Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The office's windows show a city skyline that holds, under a sky that keeps the time of day (sun, moon, stars, dawn and dusk), with clouds that are the machine's CPU over the last ten minutes, oldest at the west end; the clock's weather and `--weather` go.

**Architecture:** A new package `outside` composes each bay's window back to front: the sky's banded gradient with the disc and stars, the clouds, the city. The city (`skyline`, from the pack's `[city]` and `[buildings]`) and the clouds (`clouds`, masses seeded per CPU slice) come in through two small interfaces, so they are built in parallel and wired into the engine last. The CPU is sampled in `cmd/tuios-agent-floor` through gopsutil (`internal/cpu`) into 15-second slices (`internal/busy`), read each frame through `tui.Live.CPU` and handed to `scene.Input.CPU` as data. The weather stays only as the room-light presets the reference snapshots were drawn under, set by package `scene`'s own tests.

**Tech Stack:** Go 1.27.4, module `tuios-agent-floor`, tcell v3; one new module, `github.com/shirou/gopsutil/v4` at exactly v4.26.10 (package `cpu`).

**Spec:** `docs/superpowers/specs/2026-11-27-atmosphere-design.md`. Reference values, algorithms, Go names and hazards cited as "notes §N" are in `docs/superpowers/plans/2026-11-27-atmosphere-notes.md`. Executors read all three.

## Global Constraints

- The project is `/home/markis/src/tuios-agent-floor`, branch `atmosphere`. Never switch branches in this tree. Tasks 3 to 6 each run in their own git worktree on a branch off `atmosphere` at Task 2's commit (`git worktree add ../tuios-agent-floor-tN -b atmosphere-tN <sha>`); the controller rebases each onto `atmosphere` and fast-forwards it after review (see Parallel plan).
- The original source (read at d2b74bb1) and the earlier office are read-only. Never build, install or run Rust, cargo, or any part of the original source. Put this line in every subagent's instructions, reviewers' included.
- No test or agent contacts the owner's live tuios daemon or socket (anything under `/run/user/1000/tuios`, `$TUIOS_SOCKET`), reads their Claude files, or touches their tmux. No assertion depends on the real machine's CPU: the only gopsutil call is `cpu.Times` in `internal/cpu`, which no test calls; tests feed fake counters through `cpu.Reader` (notes §7 on gopsutil's package init).
- `.golangci.yml` belongs to the owner and is never edited. `golangci-lint run ./...` reports 0 issues at every commit; a `//nolint` only as one line naming the linter with a true reason, listed in the task report. misspell is US: "color", "center", "gray", "behavior", "neighbor", never the British forms, in identifiers and comments. Formatting is gofumpt and goimports with module path `tuios-agent-floor`.
- Gate before each commit and at the end, all clean: `gofmt -l .` prints nothing; `go vet ./...`; `golangci-lint run ./...` 0 issues; `go mod tidy -diff` prints nothing; `go test -race -count=1 ./...` passes. From Task 6 on (and at the end) also `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` and `CGO_ENABLED=0 GOOS=linux go build ./...`.
- Commit subjects in the repo's style (`feat:`, `fix:`, `test:`, `docs:`), each message ending with exactly these two lines:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
  `Claude-Session: https://claude.ai/code/session_01KKmoJtJ6wM75fCnBQ7q5fi`
- The PNGs under `internal/refimg/testdata` never change. The engine tests keep the window glass masked whole (decision 8).
- The scene stays pure: nothing under `internal/scene` reads the clock, the filesystem or the CPU, or imports tcell, gopsutil or `internal/cpu`. Time arrives in `clock.Timing`; the CPU arrives as `[]busy.Slice` in `scene.Input.CPU`. `internal/busy` imports no gopsutil.
- gopsutil `v4.26.10` is the slice's one new module; `go mod tidy` adds its indirect requirements. No change to tuios.
- Ported arithmetic is float32 where the reference's is f32, and its hashes are uint32/uint64 as there. A ported test carries a comment naming its reference (`// skyline.rs:701 a_wider_run_shows_more_of_the_same_city`); a constant from the reference names its file and line.

## Review Focus

1. **A pane at `Need()` (55×24 cells, a 55×46 scene).** One bay, glass 12 rows, clear sky 5 rows, the clouds' axis 23 columns wide: the city fits, a full load's clouds stay above row 5 and still read as masses, nothing panics. Tests in Tasks 5 and 7.
2. **A pause (`p`) and `--motion still`.** Under a pause the frame's instant freezes while the sampler goes on: a slice that closed after the frame's instant is not drawn, nothing drifts, and on unpause the clouds jump to the present. Under still they step once per 15 s. Tests in Task 5.
3. **A machine whose CPU can't be read.** gopsutil errors, Linux's empty result on a failed `/proc/stat` read, or a panic inside it: no clouds, one log line for the run, a later good read resumes, the office keeps running. Tests in Task 6.
4. **The wall clock steps back, or the machine sleeps.** A sample earlier than the newest slice clears the history and starts afresh; a gap leaves its stretch of sky clear; no slice ever gets a negative age. Tests in Tasks 5 and 6.
5. **An old `--weather` in the owner's tuios key binding.** The office exits 2 with "flag provided but not defined: -weather" and its usage, as the other removed flags do. Test in Task 1.

## Decisions this plan makes (beyond the design)

1. **The weather is pinned, not removed.** `sky.Weather` and its room-light presets (transmission, city bounce, ground tint) stay, reachable only through `sky.At(t, w)` and an unexported `scene.Input.weather` (zero value `Clear`) that package `scene`'s reference tests set: six of the twelve reference PNGs were drawn in rain, overcast or snow, and `TestMatchesReferenceExactly` needs their room light. The clock's cycle, transitions, lightning, audible rain, the glass veil, `ParseWeather` and `--weather` go.
2. **The city is drawn at the rest beat.** No lit window blinks and no tower light flashes (the reference's `Motion::Still` city), so it never changes frame to frame. Its plan (which building stands where, each window's place in the lit order) is computed once per size, altitude and pack; its colors and burning windows follow the hour, and the drawn strip is redrawn only when one of its colors or lit-shares changes.
3. **Two runs.** The city's strip spans the reference's window run (`layout.WindowRun`, the door's slot included), so the stands match the reference and a wider pane shows more of the same city. The clouds' time axis is the design's: from the westmost glass's west column to the eastmost glass's east end (`Wall.Axis`), so "now" is at the last pane, not behind the elevator.
4. **Slices are wall-clock aligned:** a slice starts at a multiple of 15 s (`at.Truncate(busy.SliceSpan)`). The axis's "now" is `Timing.Now` truncated to the tier's tick by `Timing.Beat.Motion()`: `clock.FullTick` under Full, `clock.CalmTick` under Calm (each the wall instant of the tier's beat), `busy.SliceSpan` under Still. A slice is drawn when it closed by `Timing.Now` and is at most `busy.Window + busy.SliceSpan` old.
5. **Busy share:** total is User+System+Nice+Iowait+Irq+Softirq+Steal+Idle (Guest and GuestNice left out: Linux already counts them in User and Nice); busy is total less Idle less Iowait, over the difference of two reads, clamped to 0..1. An empty result counts as a failed read. The first failed read of the run is logged and no other; a panic in the sampler is logged and ends it, the office runs on. The sampler reads once a second.
6. **The CPU-to-cloud table** is Task 5's algorithm block: linear above a 3% floor, 1 to 3 masses a slice, sizes scaled to the axis's slice width and the clear sky rows, far layer for a light load, near for a heavy one.
7. **Cloud rasters are cached per slice.** A new slice, or a resize, draws its masses in the frame it appears. A light step (the hour's light quantized in 16 steps, as the reference) redraws at most 4 slices a frame, newest first; the rest keep their last bands until their turn.
8. **The reference glass stays masked whole;** nothing is unmasked for a fidelity check (the reference's clear snapshots carry its own clouds and a blinking city).
9. **`cmd/snap --busy F`** hands the frame 40 closed slices at share F ending at `--at`; without it, no history.
10. **A backward clock step clears the history** (decision for Review Focus 4).
11. **Packages:** `internal/busy` (the history, pure), `internal/cpu` (gopsutil), `internal/scene/outside`, `internal/scene/skyline`, `internal/scene/clouds`. gopsutil's `cpu` package reads `/proc/stat` in its `init`, so it is linked only where `internal/cpu` is.
12. **`--weather` errors** at parse, like `--socket` (`TestFlagsAreGone`).

## File Structure

| Path | Responsibility | Task |
|---|---|---|
| `internal/scene/sky/{sky,weather,tones}.go` | the sky at an instant under one weather; tones without the veil | 1 |
| `internal/scene/{engine.go}` | `Input` loses `Weather`, gains `weather` (tests), `CPU`; fills `ctx.Outside`; later the city and clouds | 1, 2, 7 |
| `internal/scene/paint/{background,frame}.go` | plain carpet; `Context.Outside`; `paintWindows` lays the views | 1, 2 |
| `internal/busy/slice.go` | `Slice`, `SliceSpan`, `Kept`, `Window` | 2 |
| `internal/busy/recorder.go` | `Recorder`: samples into slices | 6 |
| `internal/scene/skyline/plane.go` | `Plane`, depths, `Band`, `ClearRows` | 2 (3 adds fields) |
| `internal/scene/skyline/{stand,color,strip,cache,hash}.go` | the city: stands, lit windows, plane colors, the strip and its cache | 3 |
| `internal/scene/art/city.go`, `art/pack.go` | `[city]` materials and `[buildings]` | 3 |
| `internal/scene/outside/outside.go` | `Wall`, `View`, `Plain`, `Front`, `Layer`, `Input`, `Views` | 2 |
| `internal/scene/outside/sky.go` | the banded sky and the golden hour's blaze | 2 (4 extends) |
| `internal/scene/outside/{disc,stars}.go` | the sun and moon discs, the star field | 4 |
| `internal/scene/clouds/{mass,light,raster,slice,layer}.go` | cumulus masses, their lighting and rasters, the CPU table, the drift and cache | 5 |
| `internal/cpu/{cpu,sampler}.go` | gopsutil reads, the busy share, the sampler goroutine | 6 |
| `internal/tui/office.go` | `Office` loses its weather; `Live.CPU` | 1, 6 |
| `cmd/tuios-agent-floor/main.go` | `--weather` goes; the sampler starts and ends with the source | 1, 6 |
| `cmd/snap/main.go` | `--weather` goes; `--busy` | 1, 7 |
| `README.md` | `--weather` goes; the skyline and the CPU clouds | 1, 7 |

---

### Task 1: The office is always under a clear sky

**Files:**
- Modify: `internal/scene/sky/sky.go`, `weather.go`, `tones.go`, and their tests; `internal/scene/clock/motion.go` and `motion_test.go`; `internal/scene/light/dither.go`, `dither_test.go`, `lights_test.go`; `internal/scene/paint/background.go` and the paint tests that name a weather; `internal/scene/engine.go`, `engine_test.go`, `agents_test.go`; `internal/tui/office.go`, `office_test.go`, `live_test.go`, `notice_test.go`; `cmd/tuios-agent-floor/main.go`, `main_test.go`, `house_test.go`; `cmd/snap/main.go`, `main_test.go`; `README.md`

**Interfaces:**
- Produces (package `sky`): `func At(t clock.Timing, w Weather) Sky`; `func (s Sky) Weather() Weather`; `func (s Sky) Transmission() Transmission` (`TransmissionOf(s.weather)`); `Light()`'s night floor `cityBounce(s.weather) * s.nightfall`; `Tones.GroundTint pix.RGB` (`weatherGroundTint(s.Weather())`). `Weather`, its eight values, `Name`, `String`, `TransmissionOf`, `cityBounce`, `weatherGroundTint` stay. Gone: `Policy`, `ByClock`, `Forced`, `ParseWeather`, `Falls`, `WeatherCycleMS`, `TransitionMS`, `Element` and its values, `course`, `stages`, `smoothstep`, `WeatherMix`, `Pure`, `Toward`, `clockWeather`, `slotWeather`, `rainLevel`, every lightning name (`StrikePhase` and its values, `strike*`, `lightning*`), `Sky.Policy`, `Sky.Strike`, `Sky.Flash`, `Sky.Rain`, `Fade`, `Veil`, `Tones.GlassVeil`, `veilFade`, `litColor`, `glassVeil`, `veilLum`, `nightVeilMin`, `groundTintFade`. `AllWeathers` stays only if a remaining test ranges over it.
- Produces (package `clock`): `FlashSchedule` and its methods go (lightning was their only user); `MostFlashesInASecond` and the photosensitive constants stay (`room` tests use them); `Still`'s doc drops "flashes no lightning".
- Produces (package `light`): `DitheredOf` goes. Package `paint`: `carpetOf(tones, th) carpet` returns one carpet tinted by `tones.GroundTint`; `paintWindows` lays `tones.GlassZenith` on the glass (no veil).
- Produces (package `scene`): `Input.Weather` goes; `Input` gains the unexported field `weather sky.Weather`, documented as the room's light under a weather the reference snapshots were drawn in, set only by this package's tests (zero value `sky.Clear`); `momentOf` calls `sky.At(in.Timing, in.weather)`.
- Produces (package `tui`): `func NewOffice(e *scene.Engine, th *theme.Theme, m clock.Motion, live Live) *Office` (field `w` gone).
- Produces (cmd): `options.weather`, `errWeather`, `weatherNames` and the `--weather` flag go from both commands; `snap` draws `Clear`.

- [ ] **Step 1: Write the failing tests.**
  - `TestTheOfficeIsUnderAClearSky` (engine_test.go): 168×116, `normal`, `clock.Full` at 2026-01-02 22:00 UTC, `Settled`: the pixels of an `Input` with no weather set equal those with `weather: sky.Clear`, and differ from those with `weather: sky.Rain`.
  - `TestASkyIsTheWeatherItIsGiven` (sky_test.go): `At(clockFull(atHour(22)), Rain)`: `Weather() == Rain`, `Transmission() == TransmissionOf(Rain)`; its `Light().Exterior` is below `At(…, Clear)`'s; `ResolveTones(At(…, Rain), normal()).GroundTint == pix.RGB{190, 200, 220}`.
  - `TestFlagsAreGone` gains `{"--weather", "rain"}` (exit 2, says "flag provided but not defined"); `TestTheUsageNamesTheFourFlags` becomes `TestTheUsageNamesTheThreeFlags`: `-theme`, `-motion`, `-max-desks`, and no `weather`.
  - `TestSnapHasNoWeather` (snap): `run([]string{"--weather", "rain", out})` returns an error.
  - The `references` table keeps its weather column, now set as `in.weather`; `TestBothPaintersPaintOneFramePerBeat` sets `in.weather`.
- [ ] **Step 2: Run `go test ./internal/scene/sky/ ./internal/scene/ ./cmd/...`.** Expected: FAIL to compile (`At` takes a `Policy`; `Input` has no field `weather`).
- [ ] **Step 3: Implement** the interfaces above and update every caller. Delete the tests that pin what goes: sky_test.go's lightning tests (`TestLightningEnvelopeIsATwoPulseThenDark`, `TestAStrikeKeepsThePhotosensitiveFlashBounds`, `TestAStormFlashesAtMostThreeTimesASecondOnEveryTier`, `TestEveryStrikeLeavesItsBucketsLastGapDark`, `TestStrikesAreAtLeastASecondApart`, `TestLightningStrikesAreJitteredNotMetronomic`, `TestNoStrikeFlashesAtRest`, `TestAStrikeFlashesAtItsBucketOffsetAndEndsWithTheFlash`, `TestAChangingStormFiresItsShareOfTheStrikes`, `TestNoStrikeRunsIntoTheNextSlot`, `TestSlotsStartOnEveryTiersLightningBuckets`, `TestEveryStrikeFiresByItsStartAndRunsWholeOnEveryTier`); weather_test.go's `TestTheClockPicksEveryWeatherWithinAWeek`, `TestWeatherNameRoundTripsForEveryVariant`, `TestAPolicyPicksTheClockOrHoldsItsWeather`, `TestRainMapsAudibleRainUnderItsPolicy`, `TestEverySlotOpensOnItsOwnPureWeather`, `TestASlotHoldsThenRunsIntoTheNextSlotsWeather`, `TestEveryShareRisesFromNothingToWhole`, `TestEachElementMovesOnlyInsideItsStage`, `TestTheElementsMoveInTheirWeathersOrder`, `TestPrecipitationSettlesClearOfTheSlotBoundary`, `TestAChangeLerpsTheSkysParametersBetweenThePresets`, `TestTheWeatherKeepsRealTimeOnEveryTier`; tones_test.go's `TestGlassVeilObscuresFogAndStormOnlyWhenExpected`, `TestAChangeFadesTheVeilAndTintInByTheCloudsShare`, `TestAVeilDimsAfterDarkButKeepsItsMinimum`; light's `TestAChangeDithersTheVeilAndTintInByTheCloudsShare`; paint's `TestAChangeDithersTheCarpetAndTheVeilOnTheBuffer`; clock's `FlashSchedule` tests; main_test's `--weather` row of `TestUnknownChoicesListTheChoices`; `TestEveryThemeAndWeatherParses` becomes `TestEveryThemeParses`. Tests that drew the clock's weather (`clockSky`, `ByClock()`) draw `Clear`; `atWith(now, w)` is `At(clock.Full.Timing(now), w)`. README: the usage line loses `[--weather NAME]` and its bullet goes.
- [ ] **Step 4: Run `go test -race -count=1 ./...`.** Expected: PASS, the twelve reference comparisons exact as before.
- [ ] **Step 5: Gate and commit** `feat: the office is always under a clear sky`.

### Task 2: The windows show the sky

**Files:**
- Create: `internal/busy/slice.go`, `slice_test.go`; `internal/scene/skyline/plane.go`, `plane_test.go`; `internal/scene/outside/outside.go`, `sky.go`, `outside_test.go`, `sky_test.go`
- Modify: `internal/scene/paint/frame.go` (`Context.Outside`), `background.go` (`paintWindows`), `background_test.go`; `internal/scene/engine.go` (`Input.CPU`, `contextOf`), `engine_test.go` (`paintedOverGlass`)

**Interfaces:**
- Consumes: Task 1's `sky.Moment`, `Tones.GlassZenith/GlassHorizon/GoldenHour`; `sky.HorizonShare`, `light.Nearest`, `pix.Blend`, `pix.RGB.Mix`, `layout.WindowRun/WindowRows/GlassRows/WindowFrame/Pct`, `WindowBay.GlassBox` (notes §8).
- Produces (package `busy`, notes §2): `const SliceSpan = 15 * time.Second`; `const Kept = 40`; `const Window = Kept * SliceSpan`; `type Slice struct { Start time.Time; Busy float32 }` (Start aligned on SliceSpan, Busy the average share 0..1); `func (s Slice) End() time.Time`; `func (s Slice) Moment() time.Time` (`Start + SliceSpan/2`).
- Produces (package `skyline`, notes §3.1): `type Plane int` with `Far`, `Mid`, `Near`; `var Planes = [...]Plane{Far, Mid, Near}`; unexported `depth{bandPct, altitudePct int}` per plane (Task 3 adds the other fields); `func (p Plane) Band(glassH int, altitude float32) int` (skyline.rs:68); `func ClearRows(glassH int) int` (skyline.rs:217).
- Produces (package `outside`):
  - `type Wall struct { Span layout.Span; BandH int; Bays []layout.WindowBay }`; `func WallOf(s *layout.Scene) Wall`; methods `Run() layout.Span` (`layout.WindowRun(Span)`), `Axis() layout.Span` (the first bay's `GlassBox` west column to the last bay's glass east end; `{0, 0}` with no bay), `Rows() layout.Span` (`layout.WindowRows(BandH)`), `GlassTop() int` (`Rows().Start + 1`), `GlassH() int` (`layout.GlassRows(Rows().Len())`).
  - `type View struct` (unexported fields: the bay, the rows, a color per cell of the bay's box); `func (v *View) Bay() layout.WindowBay`; `func (v *View) Glass() layout.Bounds` (`Bay().GlassBox(rows)`); `func (v *View) At(dx, dy int) (pix.RGB, bool)` (from the bay's top-left; false on the joinery and off the box); `func (v *View) Each(f func(x, y, gy int, c pix.RGB) pix.RGB)` (every glass cell row by row: absolute column and row, glass row `gy = dy - 1`, what it shows; sets what f returns).
  - `func Plain(w Wall, c pix.RGB) []View`.
  - `type Front interface { At(x, gy int) (pix.RGB, bool) }` (x counted from `Wall.Run().Start`); `type Layer interface { Paint(v *View, front func(x, gy int) bool) }` (x absolute).
  - `type Input struct { Moment *sky.Moment; Wall Wall; Theme *theme.Theme; City Front; Clouds Layer }` (City and Clouds may be nil).
  - `func Views(in *Input) []View`: one per bay in `Wall.Bays` order; each glass cell is `City.At(x - run.Start, gy)` where it stands, else the sky; then `Clouds.Paint(&v, front)`.
  - sky.go (notes §5): `skyBands = 4`, bands `GlassZenith.Mix(GlassHorizon, k/3)`, band index `light.Nearest(HorizonShare(float32(gy), uint16(glassH)) * 3, x, y)`; the blaze (`blazeMin = 0.05`, `blazeShare = 0.35`, `blaze = {255, 160, 60}`, lean `[0.4, 0.25, 0.1]`, celestial.rs:251-283) over every open-sky cell.
- Produces (package `paint`): `Context.Outside []outside.View` (in `WindowBays` order; nil shows the glass flat in `Tones.GlassZenith`, as before); `paintWindows(buf *pix.Buffer, w wall, views []outside.View, tones *sky.Tones, th *theme.Theme)`.
- Produces (package `scene`): `Input.CPU []busy.Slice` (closed slices, oldest first; nil for none; read from Task 7 on); `contextOf` sets `ctx.Outside = outside.Views(&outside.Input{Moment: &moment, Wall: outside.WallOf(s), Theme: in.Theme})`.

- [ ] **Step 1: Write the failing tests.**
  - `TestASliceIsFifteenSecondsAndItsMomentItsMiddle` (busy): `SliceSpan == 15*time.Second`, `Kept == 40`, `Window == 10*time.Minute`; for `t = 2026-11-27 12:00:15 UTC`, `End() == t+15s`, `Moment() == t+7500ms`.
  - `TestTheBandsAreTheReferences` (skyline, skyline.rs:68): `Near.Band(38, 0) == 24`, `Near.Band(38, 1) == 13`, `Mid.Band(38, 1) == 15`, `Far.Band(38, 1) == 11`, `Near.Band(38, 2) == 13`, `Near.Band(38, -1) == 24`. `TestClearRowsAreWhatNoPlaneReaches` (skyline.rs:217, :739): `ClearRows` of 12, 17, 26, 36 is 5, 6, 10, 13; above 0 for 12, 16, 21, 38, 60.
  - `TestTheWallIsTheLayouts` (outside): the 140×84 layout's `WallOf`: `Run() == {3, 138}`, `Axis() == {4, 112}`, `Rows() == {1, 20}`, `GlassTop() == 2`, `GlassH() == 17`, 4 bays; the 55×46 layout's: `Run() == {3, 53}`, `Axis() == {4, 27}`, `GlassH() == 12`; `Wall{}.Axis() == {0, 0}` (notes §9).
  - `TestAViewHoldsTheGlassAndNoneOfTheJoinery` (outside.rs:627): `Plain(wall, c)` of the 140×84 wall: per view, `At(dx, dy)` is ok exactly where `!layout.WindowFrame(dx, dy, Size{bay.W, Rows().Len()})`, and shows c; `At(-1, 0)`, `At(bay.W, 0)`, `At(0, Rows().Len())` are false.
  - `TestEachVisitsTheGlassRowByRow`: `Each` on a view calls f once per glass cell, rows top down and columns west to east, with `x = bay.X+dx`, `y = Rows().Start+dy`, `gy = dy-1`; a cell then shows what f returned.
  - `TestTheSkyIsFlatAtItsEnds` (celestial.rs:800): 12:00 Clear, `normal`, a glass 30 rows tall: the 4×4 tile at `gy` 0 is all band 0, at `gy` 29 all band 3. `TestTheHorizonDithersNoDeeperThanTheLastBand` (celestial.rs:480): `light.Nearest(3, x, y) < 4` for x, y in 0..4.
  - `TestAWindowShowsTheSkyUnderTheBlaze` (celestial.rs:727): 19:00 Clear (premise: `Tones.GoldenHour > 0.05`): each glass cell is the blaze over its band. `TestTheWindowSkyPaintsOnlyItsBands` (celestial.rs:755, bands only until Task 4): at 6, 12, 19, 22 h every cell's color before the blaze (the reference's `PaneSky::colour`) is a band.
  - `TestTheCityStandsBeforeTheSkyAndTheCloudsGoBetween`: a test `Front` standing at strip column 10 in every row and a test `Layer` that records its calls: the cells at `x = Run().Start + 10` show the Front's color; Paint is called once per view, after the fill, and its `front(x, gy)` is true exactly at that column.
  - `TestTheWindowsShowTheOutsideTheyAreGiven` (paint): `paintWindows` with `Plain(red)` views: every glass pixel red, every joinery pixel `th.Surface.WindowFrame`. `TestWindowPanesHoldTheSkysZenithColour` stays as the nil case.
  - `TestTheEngineFillsTheWindows` (engine): `e.contextOf` at 140×84, 12:00: `len(ctx.Outside) == len(s.WindowBays())`, the first view's top glass row is all `Tones.GlassZenith.Mix(Tones.GlassHorizon, 0)`.
- [ ] **Step 2: Run `go test ./internal/busy/ ./internal/scene/...`.** Expected: FAIL (packages `busy`, `skyline`, `outside` missing).
- [ ] **Step 3: Implement** the interfaces. `paintedOverGlass` sets `c.Outside = nil` beside `GlassZenith`, so `referenceMask` still masks every glass pixel; its doc says so.
- [ ] **Step 4: Run `go test -race -count=1 ./...`.** Expected: PASS, the reference comparisons exact.
- [ ] **Step 5: Gate and commit** `feat: the windows show the sky's bands`.

### Task 3: The city

**Files:**
- Create: `internal/scene/art/city.go`, `city_test.go`; `internal/scene/skyline/stand.go`, `color.go`, `strip.go`, `cache.go`, `hash.go`, `stand_test.go`, `strip_test.go`, `view_test.go` (package `skyline_test`)
- Modify: `internal/scene/art/pack.go` (manifest, `loadPack`); `internal/scene/skyline/plane.go` (the depths' other fields)

**Interfaces:**
- Consumes: Task 2's `skyline.Plane`, `Band`, `ClearRows`, `outside.Views`, `outside.Wall` (tests only); `art.Sprite.Recolored`, `pix.RGB.Mix/Ramp`, `sky.Tones`.
- Produces (package `art`, notes §4): `type Material int` with `Facade`, `Shade`, `Roof`, `Glass`, `Mullion`, `Detail`, `Sign`; `var Materials = [...]Material{…}` in that order; `func (m Material) Name() string` (`"facade"` …); `type CityPlane int` with `MidPlane`, `NearPlane`; `type Building struct { Name string; Planes []CityPlane; Art *Sprite; Windows [][]image.Point }` (Windows: each 4-connected run of the glass key, in raster order of its first cell, its cells sorted by x then y; pack/load.rs:398); `func (b *Building) StandsIn(p CityPlane) bool`; `func (b *Building) Size() (w, h int)`; `func (k *Pack) Buildings() []*Building` (name order); `func (k *Pack) CityKey(m Material) rune`. The manifest reads `[city]` and `[buildings]`; a `name@Nx` building is skipped, as animations' are. Refused, each with its own error: a `[city]` name that is no material, a material missing, a key not one character, a key not opaque in `[palette]`, two materials on one key, a building with no planes, a plane not `mid` or `near`, a sprite not exactly one frame, a pixel outside the materials (naming file, x, y).
- Produces (package `skyline`, notes §3):
  - `depth` gains `salt uint32`, `lift int`, `haze float32`, `litNightPct uint32`, `gap [2]int` (FAR/MID/NEAR, skyline.rs:97-123).
  - `type Stand struct { Plane Plane; X, Top, W int; Building *art.Building; Hash uint32 }` (Building nil for a plain block); `func Stands(pack *art.Pack, runW, glassH int, altitude float32) []Stand` (skyline.rs:265, far to near).
  - unexported `lit(plane Plane, hash uint32, index int, darkness float32) (uint32, bool)`: skyline.rs:342 at the rest beat (turn 0); `planeColors` and `colorsOf(plane, tones, th)` (skyline.rs:383); the tower light (skyline.rs:150-213) with `beaconOn` at the rest beat; `hash32`, `pickIn`.
  - `type Strip struct` (unexported fields); `func Draw(pack *art.Pack, runW, glassH int, altitude float32, tones *sky.Tones, th *theme.Theme) *Strip` (skyline.rs:452 at 1x); `func (s *Strip) At(x, gy int) (pix.RGB, bool)` (nil-safe, false off the strip): it is an `outside.Front`.
  - `type Input struct { Pack *art.Pack; RunW, GlassH int; Altitude float32; Tones *sky.Tones; Theme *theme.Theme }`; `type Cache struct` (zero value ready); `func (c *Cache) Strip(in *Input) *Strip`: the stands are kept for one `(Pack, RunW, GlassH, Altitude)`; the strip is kept while that and `Theme`, the three planes' colors and their lit thresholds (`ceil(sharePct*10)`, notes §3.4) are unchanged.

- [ ] **Step 1: Write the failing tests.** `pack` is `art.LoadBundled()`.
  - `TestTheBundledCityHasItsNineBuildings` (art): names `curtain dome low setback sign slab spire twin walkup`; spire's planes `[NearPlane]`, size (4, 18); slab stands in both; low (6, 6) only `MidPlane`; `CityKey(Glass) == '0'`, `CityKey(Sign) == '='`; no loaded file name holds `@`. `TestABuildingsWindowsAreItsGlassRuns`: slab has 24 one-cell windows, the first `[(1, 3)]`; spire 4, the first `[(1, 9)]` (premise read off the sprites, notes §4).
  - `TestABadCityIsRefused` (art): one case per refusal above, each a `loadPack` of the bundled manifest with one edit, the error naming what is wrong.
  - Ported (skyline): `TestThePlanesAreFarToNear` (skyline.rs:613); `TestTheCityIsDrawnFarToNearAcrossTheWholeRun` (:677, 120×20); `TestAWiderRunShowsMoreOfTheSameCity` (:701, 60 and 140 at 20); `TestABuildingStandsOnlyInThePlanesItNames` (:711, 200 at 20: far is all blocks); `TestEveryWindowKeepsItsSkyAndShowsEveryPlane` (:734, glass 12, 16, 21, 38, 60, altitude 0 and 1); `TestFromTheGroundFloorTheNearerPlanesStandTaller` (:766); `TestAHigherOfficeSeesTheNearCityLowerAndTheHorizonHold` (:786, 80×38); `TestMoreWindowsBurnAsItDarkens` (:1038: Near, hash 7, indices 0..2000, darkness 0 < 0.5 < 1 by count, noon above 0, night below 2000, on at 0.3 means on at 0.9).
  - `TestALightSitsOnATallestNearTowersTip` (skyline.rs:870 without the blink): 400×24 at 23:00 Clear: some pixel is the near plane's beacon color; each such pixel is at `(X + tip column, Top + first drawn row)` of a near stand whose building is as tall as the tallest near building.
  - `TestTheCityIsTheSameAtEveryBeat`: `Draw` at 23:00:00 and 23:00:00.125 (tones equal; premise) gives equal strips cell by cell.
  - `TestAPlanesColorsAreTheHoursBuildingToneHazed` (skyline.rs:383): at 23:00 Clear, `normal`: Near's facade is `BuildingLight.Mix(BuildingDark, darkness).Mix(GlassHorizon, 0)`; Far's is `BuildingLight.Mix(BuildingDark, darkness).Ramp(2).Mix(GlassHorizon, 0.5)`.
  - `TestTheCacheLaysTheCityOutOncePerSize`: `c.Strip(in)` twice gives one pointer; with the tones of 18:00 instead of 12:00 a new strip, but the cached stands are the same slice (`&a[0] == &b[0]`); another `RunW` lays out anew.
  - `TestAStripReadsNothingOffItsEdges`: `At` at -1, w, and gy h is false; a nil `*Strip`'s `At` is false.
  - `TestBothPanesOfAWindowShowOneStrip` (view_test.go, skyline.rs:626): the 140×84 wall, `Draw(pack, Run().Len(), GlassH(), 0, tones at 12:00, normal)` as `outside.Input.City`: every glass cell of each bay, both panes, shows `strip.At(x - Run().Start, gy)` where it stands, else the view without a city; some cell of each bay shows the city.
- [ ] **Step 2: Run `go test ./internal/scene/art/ ./internal/scene/skyline/`.** Expected: FAIL (undefined: `Buildings`, `Stands`).
- [ ] **Step 3: Implement** `art`'s city and the skyline. Kits per plane are `Buildings()` filtered by plane, in name order (the reference's BTreeMap order), so the city is the reference's.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/scene/...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: a city stands behind the windows`.

### Task 4: The sun, the moon and the stars

**Files:**
- Create: `internal/scene/outside/disc.go`, `stars.go`, `disc_test.go`, `stars_test.go`
- Modify: `internal/scene/outside/sky.go`, `sky_test.go`

**Interfaces:**
- Consumes: Task 2's `skyView` and `Wall`; `skyline.ClearRows`; `sky.Sky.Body/Nightfall/MoonPhase/MoonWaxing/Transmission`, `Tones.StarStrength`, `theme.Lighting.SunCore/MoonCore`, `clock.Beat.MS`, `clock.FullTickMS`, `light.FalloffTones`, `rng.GoldenGamma`.
- Produces (unexported, notes §5): `disc{cx, cy, r, vis, litFrac float32; litRight bool; body sky.BodyKind}`; `discOf(s *sky.Sky, w Wall) (disc, bool)` (celestial.rs:72, the sweep over `w.Run()`, `top_wall_h = w.BandH`); `(d *disc) hostedBy(bay layout.WindowBay) bool` (:115); `(d *disc) at(x, y float32) (discPart, float32)` (:119, parts none/lit/dark/halo); `(d *disc) haloPeak() float32` (:143); `starExists(x, y int) bool`, `starSeed(x, y int) uint64`, `starTwinkleCycleMS(seed uint64) uint64`, `starTwinkle(x, y int, b clock.Beat) bool` (:217-243, absolute buffer cells). The sky view resolves the star, lit, dark and halo tones once a frame (:306-337); a cell is, in order, the disc where its bay hosts it, a star above `ClearRows(GlassH())` when the night shows stars, else its band; the blaze goes over all three (:342-361, :429-468 at 1x, where a point is its cell).

- [ ] **Step 1: Write the failing tests.** Helpers as sky's: zone +5:45, day 0 = 2026-01-02, `onDay(day, h)`; the wall `Wall{Span: {0, 96}, BandH: 40}` for the disc tests.
  - Ported: `TestADiscsVisibilityNeverPopsMinuteByMinute` (celestial.rs:516, Clear, days 0..29, every minute, step at most 0.25); `TestASunsDiscFadesMonotonicallyTowardTheHorizon` (:547: vis 0 at 5:00 and 20:00, `0 < vis(5:10) < 1`, 5:00 to 8:00 non-decreasing, 17:00 to 20:00 non-increasing); `TestAMoonShowsOnlyWhenUpAndFadesInAfterDusk` (:570); `TestAStarTwinklesOnlyOnBeatsAcrossItsCycleRange` (:492: cells 48×8, cycles in beats exactly 16..39); `TestTheWindowSkyLightsStarsOnlyWhenTheNightIsClear` (:718: 2 h Clear yes; 2 h `sky.Overcast`, the fixture weather, no; 12 h no); `TestTheWindowSkyPaintsOnlyItsResolvedTones` (:755: at 6, 12, 19, 22 h every color before the blaze is a band, star, lit, dark or halo tone).
  - `TestOnlyTheBayUnderTheDiscShowsIt`: the 140×84 wall at an hour whose disc's `cx` lies in bay 1 (found by search; premise): bay 1's view holds a lit-tone cell, bays 0 and 2 none.
  - `TestStarsKeepToTheClearRows`: 2 h Clear on the 226×148 wall: no star tone at `gy >= ClearRows(36)`; some above.
  - `TestTheStarsHoldUnderStill`: 2 h Clear, `clock.Still` at 02:00:00 and 02:01:00: the same cells show a star tone (the tones themselves may move with the moon).
- [ ] **Step 2: Run `go test ./internal/scene/outside/`.** Expected: FAIL (undefined: `discOf`).
- [ ] **Step 3: Implement** the disc, the stars and the sky view's order.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/scene/...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the sun, the moon and the stars in the windows`.

### Task 5: The CPU clouds

**Files:**
- Create: `internal/scene/clouds/mass.go`, `light.go`, `raster.go`, `slice.go`, `layer.go`, `mass_test.go`, `raster_test.go`, `slice_test.go`, `layer_test.go`

**Interfaces:**
- Consumes: Task 2's `busy.Slice/SliceSpan/Window`, `outside.View/Wall/Layer`, `skyline.ClearRows`; `sky.Moment`, `sky.GoldenHour`, `sky.Sun`, `clock.Beat.Motion`, `clock.FullTick`, `clock.CalmTick`, `rng.NewStream/Draw`, `pix.RGB.Mix`.
- Produces (package `clouds`, notes §6):
  - `type Input struct { Moment *sky.Moment; Wall outside.Wall; CPU []busy.Slice }`; `type Cache struct` (zero value ready); `func (c *Cache) Layer(in *Input) *Layer` (nil when nothing is drawn); `type Layer struct`; `func (l *Layer) Paint(v *outside.View, front func(x, gy int) bool)` (nil-safe; an `outside.Layer`).
  - Ported, unexported: `lobe`, `mass` (`extent`, `top`, `baseAt`, `solid`, `inside`, `height`), `noise`, `cumulus`, `cauliflower` (clouds.rs:23-407); `lighting`, `day`, `sunset`, `night`, `mixed` (:512-681); `lightKey{night, sunset uint8}` (:878-896 with no weather: heaviness 0, storm 0, never diffuse); `band` (:1331-1390 so simplified); `raster` and `draw` (:705-753, :1046-1092 at 1x, `k = 1`); `dilate`, `erode`, `despeckle` (:1604-1669); `ease` (smoothstep, clamped).
  - New, unexported: `load(busy float32) (float32, bool)`; `massesOf(s busy.Slice, g geometry) []mass` (the table below); `axisNow(t clock.Timing) time.Time`; `axisX(axis layout.Span, age time.Duration) float32`; `const idleBelow = 0.03`, `const redrawBudget = 4`.
  - The time axis and drift (decisions 3, 4), not determined by the tests:
    ```text
    axisNow: Timing.Now.Truncate(tick), tick by Timing.Beat.Motion(): Full clock.FullTick, Calm clock.CalmTick, Still busy.SliceSpan
    drawn:   s.End() <= Timing.Now  and  0 <= age <= busy.Window + busy.SliceSpan,  age = axisNow - s.Moment()
    x:       axisX = axis.Start + axis.Len() * (1 - age/busy.Window)   (float32)
    a mass's raster is drawn once in its slice's frame (lobes about x = 0) and laid at column round(x) + raster.x0
    order:   far masses first, then mid, then near; within a layer the older slice first (the later covers)
    ```
  - The CPU-to-cloud table (decision 6), per drawn slice; `S = skyline.ClearRows(GlassH())`, `slot = axis.Len() / busy.Kept`:
    ```text
    load:   busy < 0.03 -> no mass;  u = clamp((busy - 0.03) / 0.97, 0, 1)
    n = 1 + min(int(3u), 2)                    layer: far if u < 1/3, mid if u < 2/3, else near
    wFull = clamp(4*slot, 6, 16)   hFull = min(0.45*wFull, S)   high = 0.45*S   low = S - 1.5
    reach = high + (low - high)*u
    r := rng.NewStream(0x0c10_0d5e ^ uint64(s.Start.Unix()))          // DECK_SEED, clouds.rs:411
    for k in 0..3:                                                     // always three draws, so a mass's shape keeps
        jx, jw, jh, jb := r.Between(-1, 1), r.Between(0.85, 1.15), r.Between(0.85, 1.15), r.Between(-0.5, 0.5)
        seed := r.Draw()
        if k >= n: continue
        w    = max(3, (0.3 + 0.7u) * wFull * jw)
        h    = max(1.5, (0.35 + 0.65u) * hFull * jh)
        base = min(high + (reach - high)*(k+1)/n + jb, low)
        cx   = 1.5 * slot * jx                                         // from the slice's x
        lobes = cauliflower(cumulus(rng.NewStream(seed), cx, base, w, h), seed)
    ```
  - Cache (decision 7): one entry per drawn slice start, holding the masses, their rasters, the shape key `(Start, Busy, axis.Len(), GlassH())` and the light key they were drawn under. A missing entry or a changed shape key is drawn this frame; a changed light key waits for the budget, `redrawBudget` slices a frame, newest first; entries for slices not drawn this frame are dropped.
  - `Paint` (clouds.rs:1191-1298 at 1x, no rain, no bolt): lay the masses overlapping the view's `Glass()` into one grid of it, `despeckle`; each glass row a mass covers averages what its non-front cells show; a covered non-front cell becomes its mass's band tone (Shade under night > 0.5 takes `CITY_GLOW` by `noise(GLOW_SEED, x/9) > 0.5`, x from `axis.Start`), mixed with its row's sky by the layer's `skyMix` (0.55, 0.25, 0), the mix memoized along a row.

- [ ] **Step 1: Write the failing tests.** `wallAt(w, h)` is `outside.WallOf` of `layout.Compute(layout.Full(w, h), nil, layout.FloorSeed(0))`; `at(clock, hh, mm, ss)` is 2026-11-27 in UTC; `history(end, share)` is 40 slices of that share whose last ends at `end`; a slice's cells are its masses' raster cells in rows `0 <= row < GlassH()`.
  - `TestTheLoadIsLinearAboveTheFloor`: `load(0.03) == (0, true)`, `load(1) == (1, true)`, `load(0.515) == (0.5, true)`, `load(0.0299)` false.
  - `TestAnIdleSliceHasNoCloud`: shares 0, 0.02, 0.0299: `massesOf` empty; `Layer` of a history of only such slices is nil.
  - `TestABusierSliceHasNoFewerCloudCells` (design): the 140×84 wall, starts `12:00:00 + 15k s` for k in 0..7, shares 0.05, 0.25, 0.5, 0.75, 1: cell counts non-decreasing, above 0 at 0.05.
  - `TestAFullSliceStaysAboveTheCity` (design): walls 55×46, 140×84, 168×116, 226×148, 20 starts at share 1: every cell's row is below `ClearRows(GlassH())`.
  - `TestALightSliceIsOneWispHighUp`: 140×84, share 0.05: one mass, far; its lowest cell row at most 3.
  - `TestAFullSliceCrowdsItsStretch`: 140×84, share 1: three masses, near; cells in row 0 and in row 3 or below.
  - `TestAMomentsXIsItsAgeAlongTheAxis`: axis `{4, 112}`: ages 0, 150 s, 300 s, 600 s give x 112, 85, 58, 4.
  - `TestTheAxisKeepsTheMotionsBeat`: Full at 12:00:00.130 gives 12:00:00.125; Calm at 12:00:00.730 gives 12:00:00.500; Still at 12:00:14.900 gives 12:00:00; Still at 12:00:15 gives 12:00:15.
  - `TestASliceNotClosedByTheFramesInstantIsNotDrawn` (Review Focus 2): `Timing.Now = T`: a slice ending at T is drawn, one ending at T+1 s is not; a paused frame (Now held at T) over a history that grew to T+60 s draws only the slices ending by T.
  - `TestACloudKeepsItsShapeAsItDrifts`: Full, history of share 1 ending at T, frames at T and T+20 s: each slice drawn in both has equal rasters, and its laid cells in the second are those of the first moved by the difference of `round(x)`.
  - `TestTheCloudsStepASliceEveryFifteenSecondsUnderStill`: Still, frames at 12:00:01 and 12:00:14 lay every cell alike; at 12:00:15 each slice's column moved west by `round(x(age))` less `round(x(age+15 s))`, 2 or 3 on the 140×84 axis.
  - `TestAGapLeavesItsSkyClear` (Review Focus 4): a history missing the slices from T-5 min to T-3 min: no mass is laid whose slice's x lies on that stretch.
  - `TestTheCacheKeepsOnlyTheSlicesDrawn`: a frame over 40 slices, then one whose history lost the oldest 5: the cache holds 35 entries.
  - `TestALightStepRedrawsAtMostFourSlicesAFrame`: 40 slices at 1, one `Timing`, the sky of 06:00 then of 07:00 (premise: their light keys differ): after the second frame 4 entries carry the new key, after the third 8, after the eleventh all 40; a slice new in that frame is drawn whatever the budget.
  - `TestEveryFloorShowsTheSameClouds`: two Moments differing only in `Altitude`: equal layers (offsets and rasters).
  - `TestTheCloudsStandBehindTheCity`: `Paint` on `outside.Plain` views with `front` true for one column: that column's cells keep the plain color.
  - `TestNoonCloudsWearTheDaysTones`: 12:00 Clear (premise: light key night 0, sunset 0), share 1 (near, no sky mix): every changed cell is one of `mixed(1, 0, 0)`'s three tones (notes §6.4), at least two of them.
  - `TestDespeckleGivesALoneCellItsNeighborsBand` (clouds.rs:1641): a Shade cell whose four neighbors are Body of its mass becomes Body; with two neighbors it stays. `TestAClosingFillsANotchAndKeepsTheBase`: a one-cell notch in a block fills; the row under the block stays empty.
  - `TestACumulusHasItsSkirt` (clouds.rs:295): `cumulus(rng.NewStream(1), 0, 10, 12, 6)` has `max(int(12/3), 2) = 4` skirt lobes, each `y = 10 - r*0.6`, and every lobe within `[-12, 12]` of 0.
- [ ] **Step 2: Run `go test ./internal/scene/clouds/`.** Expected: FAIL (package missing).
- [ ] **Step 3: Implement** the package.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/scene/...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the clouds are the CPU over the last ten minutes`.

### Task 6: The CPU sampler

**Files:**
- Create: `internal/busy/recorder.go`, `recorder_test.go`; `internal/cpu/cpu.go`, `sampler.go`, `cpu_test.go`, `sampler_test.go`; `internal/tui/cpu_test.go`; `cmd/tuios-agent-floor/cpu_test.go`
- Modify: `go.mod`, `go.sum`; `internal/tui/office.go` (`Live.CPU`, `Paint`); `cmd/tuios-agent-floor/main.go` (`office.sample`, `startCPU`, `show`)

**Interfaces:**
- Consumes: Task 2's `busy.Slice/SliceSpan/Kept`, `scene.Input.CPU`; Task 1's `tui.NewOffice`; `panics.Run`; gopsutil `cpu.TimesWithContext`, `cpu.TimesStat` (notes §7).
- Produces (package `busy`): `type Recorder struct` (zero value ready; one writer, any readers, behind a mutex); `func (r *Recorder) Add(at time.Time, share float32)`: share clamped to 0..1; a sample at or after the open slice's end closes it (its average, summed in float64) and opens `at.Truncate(SliceSpan)`; a sample before the newest slice's start (open or closed) clears every slice and opens afresh; at most `Kept` closed slices, the oldest dropped. `func (r *Recorder) Slices() []Slice`: a copy of the closed slices, oldest first, nil for none.
- Produces (package `cpu`, gopsutil imported as `pscpu`): `const Every = time.Second`; `type Reader func(ctx context.Context) ([]pscpu.TimesStat, error)`; `func Times(ctx context.Context) ([]pscpu.TimesStat, error)` (`pscpu.TimesWithContext(ctx, false)`, error wrapped); `func Busy(prev, cur pscpu.TimesStat) (float32, bool)` (decision 5; false when the total did not grow); `type Sampler struct { Read Reader; Now func() time.Time; Into *busy.Recorder; Log func(err error) }`; `func (s *Sampler) Step(ctx context.Context)` (one read: an error or an empty result is a failure, logged through `Log` the first time of the run only, the baseline kept; else `Into.Add(Now(), Busy(baseline, row))` when there is a baseline, and the row becomes the baseline); `func (s *Sampler) Run(ctx context.Context, every time.Duration)` (a Step now, then one each `every`, until ctx ends); `func Start(ctx context.Context, s *Sampler, every time.Duration) <-chan struct{}` (Run in its own goroutine under `panics.Run`; a panic goes to `Log`; the channel closes once it has returned).
- Produces (package `tui`): `Live.CPU func() []busy.Slice` (the newest history; nil for none); `Paint` sets `in.CPU = o.live.CPU()` when set, once a frame.
- Produces (cmd): `office.sample func(ctx context.Context) (func() []busy.Slice, <-chan struct{})` (nil: no sampler, as every existing test has it); `main` sets `sample: startCPU`; `startCPU` is a `busy.Recorder` fed by `cpu.Start(ctx, &cpu.Sampler{Read: cpu.Times, Now: time.Now, Into: rec, Log: …}, cpu.Every)`, its Log `slog.Warn("the CPU cannot be read; the windows show no clouds", "error", err)`; `show` starts it with `running` beside the source, hands its function to `Live.CPU`, and after `quit()` awaits its channel for `doneWait`.

- [ ] **Step 1: Write the failing tests.** `t0 = 2026-11-27 12:00:00 UTC`.
  - `TestSamplesAverageIntoFifteenSecondSlices` (busy): Add at t0 0.2, t0+5 s 0.4, t0+14.999 s 0.6: `Slices()` nil; at t0+15 s 0: `[{t0, 0.4}]`. `TestAGapClosesTheOpenSliceAndLeavesNoneBetween`: then t0+60 s 0: slices start t0 and t0+15 s only. `TestTheHistoryKeepsFortySlices`: 50 slices closed: 40, the first `t0+150 s`, the last `t0+735 s`. `TestSlicesIsACopy`: changing the result changes no later `Slices()`. `TestAStepBackClearsTheHistory` (Review Focus 4): slices up to t0+5 min, then Add at t0: `Slices()` nil, and the next close holds a slice starting at t0. `TestASharePastItsEndsIsClamped`: 1.5 and -0.5 average as 1 and 0. `TestOneWriterAndReadersRace`: Add and Slices from two goroutines, 1000 times, under `-race`.
  - `TestBusyIsTheShareNeitherIdleNorIowait` (cpu): prev `{User: 10, System: 5, Idle: 80, Iowait: 5}`, cur `{User: 40, System: 15, Idle: 120, Iowait: 15, Irq: 5, Softirq: 3, Steal: 2}` gives (0.5, true). `TestGuestTimeIsCountedOnce`: prev `{Idle: 100}`, cur `{User: 50, Guest: 50, Idle: 150}` gives (0.5, true). `TestNoTimeIsNoShare`: the same row twice, and a cur whose total is below prev's, give false. `TestAShareIsHeldToOne`: prev `{User: 10, Idle: 100}`, cur `{User: 20, Idle: 99}` gives (1, true).
  - `TestASamplerRecordsTheShareBetweenTwoReads`: a fake Reader returning `{Idle: 100}`, `{User: 50, Idle: 150}`, `{User: 50, Idle: 250}` at t0, t0+1 s, t0+15 s: after three Steps `Slices() == [{t0, 0.5}]`.
  - `TestAFailedReadIsLoggedOnceAndTheNextResumes` (Review Focus 3): reads ok `{Idle: 100}` at t0, an error at t0+1 s, an empty slice at t0+2 s, `{User: 30, Idle: 130}` at t0+3 s, then `{User: 30, Idle: 230}` at t0+15 s: Log called once (with the first error); `Slices() == [{t0, 0.5}]`.
  - `TestASamplerThatPanicsLogsAndEnds` (Review Focus 3): a Reader that panics: `Start`'s channel closes within a second, Log got a `*panics.Error`.
  - `TestASamplerEndsWithItsContext`: `Start` with `every` 1 ms and a counting fake Reader: some reads happen; after cancel the channel closes within a second and no read follows.
  - `TestPaintAsksForTheCPUOnceAFrame` (tui): an Office whose `Live.CPU` counts calls: three Paints, three calls; a nil `Live.CPU` paints.
  - `TestTheSamplerRunsWithTheOfficeAndEndsWithIt` (cmd): an `office` whose `sample` records its ctx and returns a channel closed once that ctx ends: after `command` returns, the ctx is done and the channel closed.
- [ ] **Step 2: Run `go test ./internal/busy/ ./internal/cpu/ ./internal/tui/ ./cmd/tuios-agent-floor/`.** Expected: FAIL (undefined: `Recorder`; package `cpu` missing).
- [ ] **Step 3: Implement**, adding the module with `go get github.com/shirou/gopsutil/v4@v4.26.10` and `go mod tidy`; check `go.mod` names exactly v4.26.10 and `golang.org/x/sys` stays v0.48.0.
- [ ] **Step 4: Run `go test -race -count=1 ./...` and both cross builds.** Expected: PASS; both builds succeed.
- [ ] **Step 5: Gate and commit** `feat: the office samples the machine's CPU`.

### Task 7: The windows show the city and the CPU

**Files:**
- Create: `internal/scene/outside_test.go` (package `scene`)
- Modify: `internal/scene/engine.go` (`Engine` caches, `contextOf`); `internal/tui/cpu_test.go`; `cmd/snap/main.go`, `main_test.go`; `README.md`

**Interfaces:**
- Consumes: everything above.
- Produces (package `scene`): `Engine` gains `city skyline.Cache` and `clouds clouds.Cache` (zero values); `contextOf` builds `wall := outside.WallOf(s)`, the strip `e.city.Strip(&skyline.Input{Pack: e.pack, RunW: wall.Run().Len(), GlassH: wall.GlassH(), Altitude: moment.Altitude, Tones: &moment.Tones, Theme: in.Theme})` and the layer `e.clouds.Layer(&clouds.Input{Moment: &moment, Wall: wall, CPU: in.CPU})`, and assigns each to `outside.Input` only when not nil (a nil pointer in an interface is not a nil interface; notes §10).
- Produces (snap): `--busy F` (float, default -1 for none; outside 0..1 is `errBusy`): `in.CPU` is 40 slices at F whose last ends at `--at` truncated to 15 s.

- [ ] **Step 1: Write the failing tests** (outside_test.go unless named). `cpuAt(end, share)` is 40 slices of that share ending at `end`.
  - `TestTheCityHoldsAcrossFramesAgentsAndAPause`: 140×84, `clock.Full`, 12:00:00 with no agents, 12:00:01 with `refimg.SampleScene(…, 12, 6)`, and 12:00:00 again: the views' cells at `gy >= ClearRows(17)` are equal across all three, and `e.city` handed out one strip.
  - `TestTheCloudsAreTheCPUs`: 140×84 at 12:00 with `cpuAt(now, 1)`: the views differ from those with no CPU in rows `gy < 6` only; with `cpuAt(now, 0)` they equal the no-CPU views.
  - `TestTheRoomsLightIgnoresTheClouds`: `Render` with `cpuAt(now, 1)` and with none: every pixel outside the windows' glass boxes is equal.
  - `TestEveryFloorShowsTheSameSky`: floors 0 and 2 of one office, one CPU history: equal `WallOf` (premise) and equal view cells at `gy < ClearRows`.
  - `TestAPaneAtItsLeastShowsClouds` (Review Focus 1): 55×46 with `cpuAt(now, 1)` renders; some cell at `gy < 5` differs from the no-CPU frame; none at `gy >= 5`.
  - `BenchmarkRenderWithClouds`: 140×84, `clock.Full`, `cpuAt(start, 1)` moved on with each frame's instant (FullTick a frame); report ns/op beside `BenchmarkRender`.
  - `TestTheOfficeShowsTheCPUInItsWindows` (tui cpu_test.go): `Live.CPU` returning `cpuAt(t0, 1)`: the Paint at t0 differs from one without, inside the windows' glass only.
  - `TestSnapDrawsTheCPUsClouds` (snap): `--busy 1` at 168×59 and 12:00 differs from no `--busy`, and only inside the windows' glass; `--busy 1.5` and `--busy -0.5` are refused.
- [ ] **Step 2: Run `go test ./internal/scene/ ./internal/tui/ ./cmd/snap/`.** Expected: FAIL (`Engine` has no city; `--busy` unknown).
- [ ] **Step 3: Implement** the wiring and `--busy`. README: before the paragraph naming the config file, one paragraph: the windows look out on a city that stays as it is, under a sky that keeps the hour (the sun and the moon on their arcs, stars at night, dawn and dusk); the clouds are the machine's CPU over the last ten minutes, oldest at the west end, newest at the east, more and bigger clouds the busier it was, drifting west as time passes; the sky starts clear when the office opens; a machine whose CPU can't be read shows no clouds; under `--motion still` the clouds step once every 15 seconds.
- [ ] **Step 4: Run the full gate, both cross builds, and `go test -run '^$' -bench 'BenchmarkRender' ./internal/scene/`.** Expected: clean; the benchmark's figures go in the task report.
- [ ] **Step 5: Commit** `feat: the windows show the city and the CPU's clouds`, and `docs: the skyline and the CPU clouds in the README` if the README is its own commit.
- [ ] **Step 6: Write the owner's check list into the task report** (no file). After `go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor` (the owner's step), in a tuios pane:
  1. By day: a city behind every window, the same city through both panes and across windows; it does not change as agents come and go, on `p`, or across a resize back to the same size.
  2. At night: the city's windows burn, stars over it, the moon on its arc; at dawn and dusk the sky's colors and the golden hour.
  3. Start a build (`go test ./...` on the remote machine): within 15 s clouds appear at the east end and roll west; an idle spell leaves clear sky; a full load crowds the sky down to the rooftops, never in front of the city.
  4. `p`: the clouds stop; on `p` again they jump to the present.
  5. `--motion still`: the clouds step once every 15 seconds; `--motion calm` and `full` drift.
  6. A small split pane: clouds still read as clouds.
  7. On the Mac: the office shows that Mac's CPU (the live check of the darwin build).
  8. Say whether the amount of cloud for light, half and full load looks right (the linear table, decision 6), and whether a tower's steady red light is welcome.

## Parallel plan

| Task | Depends on (interfaces consumed) | Files it touches |
|---|---|---|
| 1 | none | sky, clock, light, paint, scene, tui, both cmds, README (Task 1's list) |
| 2 | 1: `sky.At(t, w)`, `Tones` without the veil, `paintWindows` with no veil, `scene.Input` without `Weather` | `internal/busy/slice*.go`; `internal/scene/skyline/plane*.go`; `internal/scene/outside/{outside,sky}*.go`; `paint/frame.go`, `paint/background.go`, `paint/background_test.go`; `scene/engine.go`, `scene/engine_test.go` |
| 3 | 2: `skyline.Plane/Band/ClearRows`, `outside.Views/Wall/Front` (tests) | `internal/scene/art/{pack.go, city.go, city_test.go}`; `internal/scene/skyline/` except Task 2's tests (it extends `plane.go`) |
| 4 | 2: `outside.skyView`, `Wall`; `skyline.ClearRows` | `internal/scene/outside/{sky.go, sky_test.go, disc*.go, stars*.go}` |
| 5 | 2: `busy.Slice`, `outside.View/Wall/Layer/Plain`, `skyline.ClearRows` | `internal/scene/clouds/` (new) |
| 6 | 1: `tui.NewOffice`; 2: `busy.Slice`, `scene.Input.CPU` | `internal/busy/recorder*.go`; `internal/cpu/` (new); `go.mod`, `go.sum`; `internal/tui/office.go`, `internal/tui/cpu_test.go`; `cmd/tuios-agent-floor/main.go`, `cmd/tuios-agent-floor/cpu_test.go` |
| 7 | 3: `skyline.Cache/Input/Strip`; 4: the sky's bodies; 5: `clouds.Cache/Input/Layer`; 6: `Live.CPU`, `busy.Recorder` | `internal/scene/engine.go`, `internal/scene/outside_test.go`; `internal/tui/cpu_test.go`; `cmd/snap/`; `README.md` |

- **Serial first:** Task 1, then Task 2. They own every file the later tasks would otherwise share: `scene.Input` and `contextOf` in `engine.go`, `paintWindows`, `tui.NewOffice`, `cmd/tuios-agent-floor/main.go`'s flags, and the seams (`busy.Slice`, `scene.Input.CPU`, `outside.Front`/`Layer`, `skyline.ClearRows`).
- **Then in parallel, each in its own worktree from Task 2's commit: Tasks 3, 4, 5 and 6.** Their files are disjoint (table above). `skyline/plane.go` is Task 3's alone; `outside/sky.go` is Task 4's alone; `go.mod`/`go.sum` are Task 6's alone; Task 5 creates only `internal/scene/clouds/`. Tasks 4 and 5 only read `skyline.ClearRows` from Task 2's `plane.go`, which Task 3 extends without changing it. Merge them back in any order (rebase, fast-forward); none edits a line another does.
- **Last:** Task 7, after all four are on `atmosphere`. It alone wires the city and the clouds into `engine.go`, the one shared file of the slice's end, and it alone edits `cmd/snap` and the README a second time. `internal/tui/cpu_test.go` is created by Task 6 and extended by Task 7.
- Tasks 3 to 5 run the two cross builds too if they like; they are required from Task 6 on.
