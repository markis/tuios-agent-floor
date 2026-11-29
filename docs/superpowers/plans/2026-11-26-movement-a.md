# Movement, part A Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Agents walk: in from the elevator to their desk when they take one (a new pane, startup, a move downstairs), and out to the elevator when their pane closes, along A* routes, drawn with the walking art, as the reference draws them.

**Architecture:** Three new packages under `internal/scene`, each a port of one reference module: `physics` (walk kinematics and octile geometry), `route` (A* over the layout's coarse grid, with its cache and smoothing) and `walk` (legs, one floor's walk state, the per-frame poses, the elevator door). `figure` places walkers from their poses, `paint` mirrors them and draws their dust and the door, and the `Engine` keeps a `walk.Floor` per floor beside its room light and steps the shown one each live frame. `agent.ExitGrace` is the one exit window the source and the walk share.

**Tech Stack:** Go 1.27.4, module `tuios-agent-floor`; the standard library (`iter`, `math`, `math/bits`); no new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-26-movement-a-design.md`. Every reference value, rule and test cited below by "notes §N" has its file and line in `docs/superpowers/plans/2026-11-26-movement-a-notes.md`. Executors read all three.

## Global Constraints

- The project is `/home/markis/src/tuios-agent-floor`, branch `movement`. The earlier office's repo is read-only (only `git show fb7c9f5:<path>`). The original source is read-only reference source.
- `.golangci.yml` belongs to the owner and is never edited (its module lines already say tuios-agent-floor). `golangci-lint run ./...` (v2.15.0) reports 0 issues at every commit; a `//nolint` only as one line naming the linter with a true reason, listed in the task report.
- Never build, install or run Rust, cargo, or any part of the original source. Put this line in every subagent's instructions, reviewers' included.
- No test or agent connects to the owner's live tuios daemon (anything under `/run/user/1000/tuios` or the session's `$TUIOS_SOCKET`), reads their Claude files, or touches their tmux.
- Nothing under `internal/scene` imports tcell or calls `time.Now`; every time arrives as an argument. `internal/agent` imports neither `internal/scene`, `internal/tui` nor `internal/tuios`.
- No cgo, Linux only, local git only. Before each commit: `gofmt -l .` prints nothing, and `go vet ./...`, `go test -race ./...`, `go mod tidy -diff` and `golangci-lint run ./...` pass. Commit subjects in the repo's style (`feat:`/`fix:`/`refactor:`/`test:`/`docs:`) with the two trailer lines `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` and `Claude-Session: https://claude.ai/code/session_01KKmoJtJ6wM75fCnBQ7q5fi` (or the ones the executing session gives). Kill only processes you started, by pid.
- Existing behaviour stays: still images in `internal/refimg`, the footer, badges, click/Tab picking (`internal/tui`), the tuios source.
- Slice-specific: imports run one way. `physics` imports only `agent` and `layout`; `route` imports `layout` and `physics`; `walk` imports `agent`, `clock`, `layout`, `physics` and `route`; `figure` may import `walk` and `physics`; nothing those four import may import `figure` or `paint`.
- Slice-specific: every ported test carries a comment naming its reference test (`// pose/tests.rs:740 nearer_desk_arrives_before_farther_desk`), and every constant names its reference line. Values come from the notes, never from memory.
- Slice-specific: the walk kinematics stay bit-for-bit with the reference's f32 (notes §15): `float32` throughout, `float32(...)` around every product that feeds an add or subtract, `float32(math.Sqrt(float64(x)))`, `math.Round` for Rust's `round`, NaN and out-of-range guarded before any float-to-int conversion. A digest that will not match after that is reported, never changed.

## Review Focus

1. **A resize while someone walks** (a new layout mid-entry or mid-exit). Nothing panics, an entry still inside its 4 s window walks on from the new layout's elevator, and once it is over the agent sits at the new layout's desk. Tests in Tasks 4 and 7.
2. **Everyone arriving at once** (opening the office, or a layout that reseats the whole floor: every slot gets `ArrivedAt = now`). Every agent is drawn walking with its badge, and all are seated once their walks end. Tests in Tasks 4 and 7.
3. **The clock stepping back, or a long pause** (`p`, a suspended laptop). A walk before its start is drawn at its start; one resumed long after its end is over, with no replay. Tests in Tasks 4 and 5.
4. **Switching to a floor while its agents walk.** A floor not shown keeps no time of its own: shown mid-walk, its walker is where wall time puts it, not at the elevator. Test in Task 7.
5. **A click on a figure walking out.** It is highlighted and picked like any figure, and the jump sends nothing and shows no notice (its pane is gone). Test in Task 7.

## File Structure

| Path | Responsibility |
|---|---|
| `internal/scene/physics/profile.go` | intents, speeds, `Profile`, `WalkProfile`, `WalkProgress`, `WalkArrived` (Task 1) |
| `internal/scene/physics/progress.go` | `LegProgress`, `Segment`, octile distance, segment pixels (Task 1) |
| `internal/scene/route/router.go` | the `Router` interface and `AStar` with its cache (Task 2) |
| `internal/scene/route/astar.go` | `FindPath`, A* and its Rust-ordered heap (Task 2) |
| `internal/scene/route/smooth.go` | reconstruction, elbows, pixel detours, `segmentClear`, simplification (Task 2) |
| `internal/scene/walk/leg.go` | settles, leg plans, the planner, jitter, desk endpoints, exit compression, the entry window (Task 3) |
| `internal/scene/walk/floor.go` | `Floor`, `Step`, `Pose`, `Frame`, eviction and relaying (Task 4) |
| `internal/scene/walk/pose.go` | the per-agent derivation: entry (Task 4), exit and cancelled walkouts (Task 5) |
| `internal/scene/walk/door.go` | the elevator door's frame and clamp (Task 8) |
| `internal/agent/state.go` | `ExitGrace` (Task 3) |
| `internal/tuios/mapping.go` | uses `agent.ExitGrace` (Task 3) |
| `internal/scene/figure/walker.go` | a walker's placement, `WalkFrame`, `PlantedFoot` (Task 6) |
| `internal/scene/figure/place.go`, `effects.go`, `desk.go` | `Input.Poses`, `Placement.Flip`, dust, a mirrored cap, screens lit only for the seated (Task 6) |
| `internal/scene/paint/figures.go`, `frame.go`, `fixtures.go` | mirrored figures, dust beneath, no figure closure (Task 6); the door's frame (Task 8) |
| `internal/scene/clock/motion.go` | `Beat.Motion` (Task 7) |
| `internal/scene/engine.go` | a `walk.Floor` per floor, fresh for stills, poses and door into the frame (Tasks 7, 8) |
| `README.md` | walking, in Usage and the keys (Task 9) |

---

### Task 1: Walk physics

**Files:**
- Create: `internal/scene/physics/profile.go`, `internal/scene/physics/progress.go`
- Test: `internal/scene/physics/profile_test.go`, `internal/scene/physics/progress_test.go`

**Interfaces:**
- Consumes: `agent.ID`; `layout.Point`; `rng.SplitMix64`.
- Produces (package `physics`):
  - `type Intent int` with `Entry`, `Exit`, `WanderOut`, `WanderBack`, `SnapBack` in that order.
  - `const VCruiseCommute, VCruiseWander, VCruiseSnapBack, WalkAccel, WalkAccelSnapBack, SpeedMultMin, SpeedMultMax float32` = 0.36, 0.25, 0.65, 6.5e-4, 2.0e-3, 0.85, 1.20; `const PauseMSMin, PauseMSMax uint64` = 200, 400 (notes §2).
  - `type Profile struct { DurationMS, PauseMS uint64; PathLenOctile uint32; VCruise, Accel float32 }`; the zero `Profile{}` is the reference's INSTANT; `func (p Profile) IsInstant() bool`.
  - `type Gait struct { Cruise, Accel float32; PauseMS uint64 }`
  - `func SpeedMult(id agent.ID) float32`, `func PauseMSFor(id agent.ID) uint64`
  - `func WalkProfile(lenOctile uint32, intent Intent, id agent.ID) Profile`, `func WalkProfileFor(lenOctile uint32, g Gait) Profile`
  - `func WalkProgress(p *Profile, elapsedMS uint64) LegProgress`, `func WalkArrived(p *Profile, elapsedMS uint64) bool`
  - `const Scale = 1000`; `type LegProgress uint16`; `const LegZero, LegDone LegProgress` = 0, 1000; `func LegOf(done, total uint64) LegProgress`; `func LegNearest(done, total float32) LegProgress`
  - `const OctileStraightCost, OctileDiagonalCost uint32` = 10, 14; `func OctileCost(dx, dy uint32) uint32`; `func OctileDistance(a, b layout.Point) uint32`; `func OctilePathLen(path []layout.Point) uint32`
  - `func SegmentPixels(from, to layout.Point) iter.Seq[layout.Point]`
  - `type Segment struct{ /* from, to layout.Point; progress uint16; travelled uint32 */ }`, comparable with `==`; `func Straight(from, to layout.Point, t LegProgress) Segment`; `func OnRoute(path []layout.Point, t LegProgress) Segment` (two or more points); methods `At() layout.Point`, `From() layout.Point`, `To() layout.Point`, `Travelled() uint32`
  - unexported, for tests: `func walkingPosition(from, to layout.Point, t uint16) layout.Point`

- [ ] **Step 1: Write the failing tests** (each from notes §13, values from notes §2-§3). Agents `id(n) = agent.FromParts("test", fmt.Sprintf("agent-%d", n))` unless stated.
  - `TestThePeoplesWalkProfilesArePinned`: lengths `{0, 1, 7, 10, 99, 100, 1000, 4321, 20000}` (outer) × the five intents in order × agents `agent.FromParts("claude-code", fmt.Sprintf("/p/pin%d.jsonl", i))`, i in 0..31 (inner); fold the words `DurationMS, PauseMS, uint64(PathLenOctile), uint64(math.Float32bits(VCruise)), uint64(math.Float32bits(Accel))` with FNV-1a over u64 words (`h = 0xcbf29ce484222325; h = (h ^ w) * 0x100000001b3`): `0xd2014d4b4be15652`.
  - `TestThePeoplesWalkProgressIsPinned`: the same profiles, words `uint64(WalkProgress(&p, p.DurationMS*k/8))` for k in 0..9: `0x3492d826247118b0`.
  - `TestSpeedMultInRange` and `TestPauseMSInRange` (n in 0..50), `TestSpeedMultVariesAcrossAgents` (at least 5 distinct of n in 0..19), `TestPauseIsIndependentOfSpeed` (of n in 0..49, `(speed < mid && pause > 300) + (speed >= mid && pause <= 300)` at least 4, mid = 1.025).
  - `TestTriangularDuration`: `l = uint32(v*v/WalkAccel/4)` with `v = VCruiseCommute*SpeedMultMin`; for n in 0..9 `|WalkProfile(l, Entry, id(n)).DurationMS - round(2*sqrt(l/WalkAccel))| <= 5`. `TestTrapezoidalDuration`: l = 1200, `|DurationMS - uint64(2*t_a + t_c)| <= 5`.
  - `TestProgressAtZeroIsZero` (1000, Entry, id(0): at most 2), `TestProgressAtHalfOfATriangularWalkIsNearHalf` (within 12 of 500), `TestProgressInTheTriangularDecelArm` (p(0.75T) in [500, 1000) and above p(0.6T)), `TestProgressAtHalfOfATrapezoidalWalk` (l 1200: 400..=600), `TestTheCruisePlateauHasAConstantDelta` (id(3), samples from `t_a+50` to `T-t_a-50` in 5 steps, deltas within 2).
  - `TestArrivedOnlyAfterThePause` (600, Exit, id(4): false at `DurationMS-1`, at `DurationMS`, at `DurationMS+PauseMS/2`; true at `DurationMS+PauseMS`), `TestAZeroLengthWalkIsDone` (0, SnapBack, id(6): progress `LegDone` at 0, arrived at `PauseMS`).
  - `TestCommuteIsFasterThanWander` (800, id(9): Entry < WanderOut, Exit < WanderBack, SnapBack < WanderOut), `TestExitWalksAtTheEntrysSpeed` and `TestWanderOutAndBackShareASpeed` (equal `math.Float32bits(VCruise)`).
  - `TestWalkProgressIsMonotoneAndSaturating`: agents `agent.FromParts("prop", strconv.Itoa(s))` for s in 0..255, every intent, lengths `rng.Draw(uint64(s), i) % 60001` for i in 1..4 plus `round(v*v/a) + d` for d in -3..3 (v, a off `WalkProfile(1, intent, agent)`, floored at 0): progress at `DurationMS*i/32` for i in 0..36 never falls, and `WalkProgress(&p, p.DurationMS) == LegDone`.
  - `TestLegOfRoundsDown` (1/3 → 333, 2/3 → 666), `TestLegOfIsDoneFromTheTotalOn` ((3,3), (5,3), (0,0) → 1000), `TestLegOfSurvivesATotalTheScaleWouldOverflow` (`LegOf(math.MaxUint64-1, math.MaxUint64) < LegDone`), `TestLegNearestSaturatesWhatIsNotARatio` (NaN/1 → 0, 0/0 → 0, -1/4 → 0, +Inf/1 → 1000, 1/0 → 1000).
  - `TestSegmentPixelsAreEveryPositionAWalkLandsOn`: for legs (3,5)→(6,7), (20,4)→(13,15), (8,8)→(8,1), (2,2)→(2,2), (0,3)→(2500,4), the collected `SegmentPixels` equal `walkingPosition` at t = 0..1000 with repeats dropped.
  - `TestTheWalkStaysInsideItsEndpoints`: 2000 draws of from, to in [0, 65535]² and t in [0, 1000] from `rng.Draw`: inside both axes' ranges.
  - `TestOctileCostIsTheSharedFormula`: `OctileCost(3,5) == 62`, symmetric, `(0,4) == 40`, `(4,4) == 56`; `OctileDistance((2,7), (9,3)) == OctileCost(7,4) == 86`.
  - `TestOctilePathLen`: empty 0, one point 0, (0,0)→(3,3) 42, (0,0)→(4,0)→(4,3) 70.
  - `TestOnRouteStartsAndEndsWhereTheLegDoes`: path (10,10),(30,10),(30,30): at `LegZero` `At() == (10,10)`, travelled 0; at `LegDone` from (30,10), to (30,30), at (30,30), travelled 400.
  - `TestOnRouteNeverWalksBack`: path (10,10),(30,10),(50,30),(50,60), q in 0..64: travelled and segment index never fall.
- [ ] **Step 2: Run `go test ./internal/scene/physics/`.** Expected: FAIL (package missing).
- [ ] **Step 3: Implement** the two files from notes §2-§3. `LegOf` multiplies with `bits.Mul64` and divides with `bits.Div64`. `SegmentPixels` yields lazily, so `route` can stop at the first blocked pixel. Keep the f32 parity rule of the Global Constraints.
- [ ] **Step 4: Run `go test -race ./internal/scene/physics/`.** Expected: PASS, both digests included.
- [ ] **Step 5: Gate and commit** `feat: walk physics, ported from the reference`.

### Task 2: A* routes over the coarse grid

**Files:**
- Create: `internal/scene/route/router.go`, `astar.go`, `smooth.go`
- Test: `internal/scene/route/router_test.go`, `astar_test.go`, `smooth_test.go`

**Interfaces:**
- Consumes: `layout.Mask` and its `Coarse().Neighbors`, `layout.CellDims`, `GridOrigin`, `CellHolding`, `SnapCell`, `CellCenter`, `CellAnchor`, `CellWalkable`, `Snap`; `physics.OctileCost`, `OctileStraightCost`, `OctileDiagonalCost`, `SegmentPixels` (Task 1).
- Produces (package `route`):
  - `type Router interface { Route(m *layout.Mask, from, to, aim layout.Point) []layout.Point; NewLayout(zone layout.Bounds) }`
  - `const MaxSnapRadius = 12`, `const PathCacheCap = 512` (notes §4)
  - `type AStar struct{…}`, `func NewAStar() *AStar`, its `Route` and `NewLayout`; unexported `func (r *AStar) len() int`
  - `func FindPath(m *layout.Mask, preferred *layout.Bounds, from, to, aim layout.Point) ([]layout.Point, bool)`
  - `func PointInWalkableCell(m *layout.Mask, p layout.Point) bool`
  - unexported, for tests: `heuristic(a, b layout.Cell) uint32`, `cellInZone(m *layout.Mask, zone *layout.Bounds, c layout.Cell) bool`, `simplifyPolyline(m *layout.Mask, pts []layout.Point) []layout.Point`, and the heap (`type node struct{ f, g uint32; cell layout.Cell }`, `type openSet []node`, `func (h *openSet) push(n node)`, `func (h *openSet) pop() (node, bool)`).

- [ ] **Step 1: Write the failing tests** (pathfind/tests.rs, notes §13). `l160 = layout.Compute(layout.Full(160, 200), new(4), 0)`; `open(w, h) = layout.NewMaskBuilder(w, h, layout.Bounds{W: w, H: h})`; `offsetField = layout.NewMaskBuilder(64, 64, layout.Bounds{X: 5, Y: 3, W: 48, H: 48}).Freeze()`.
  - `TestTiesPopInTheOrderRustsBinaryHeapPops`: push four nodes all `f = 5, g = 1` with cells (0,0), (1,0), (2,0), (3,0) in that order; pops give (0,0), (2,0), (1,0), (3,0) (`container/heap` would give (0,0), (3,0), …). A node of lower `f`, then of equal `f` and lower `g`, pops first.
  - `TestAStraightLineWhenUnobstructed`: on l160 from `(Corridor.X+10, Corridor.Y+2)` to `(Corridor.X+60, Corridor.Y+2)`: found, first `from`, last `to`.
  - `TestSimplifyCollapsesCollinear` ((0,0),(4,0),(8,0),(12,0),(12,4) on open 64 → 3 points), `TestSimplifyCollapsesDiagonalCollinear` ((1,1),(3,3),(5,5) → 2), `TestSimplifyKeepsAGenuineCorner` ((0,0),(2,0),(2,2) → 3).
  - `TestRoutesAroundTheMeetingRoomWall`: l160, desk 0's `At` to the `PantryWaypoint`'s `Pos`: at least 3 points.
  - `TestAVerticalWallIsImpassableExceptThroughTheDoor`: l160's first `RoomWalls` run with `Axis == layout.Vertical`, y = `Start+3`, from `(Line-12, y)` to `(Line+12, y)`: found, and the octile length of the path is more than twice `OctileDistance(from, to)`.
  - `TestEveryWanderWaypointIsRoutableOnTheCoarseGrid`: sizes (96,70), (128,80), (160,120), (192,160), (240,160), seeds 0..4, `new(layout.ClassicOfficeDesks)`, skipping a size that does not lay out: from `DoorThreshold` to each waypoint's `Pos`, found.
  - `TestEveryApproachPointIsRoutableFromItsHomeDesk`: same sweep; for each desk and waypoint `a := l.ApproachPoint(wp.Kind.Kind(), wp.Pos, desk.At, wp.Facing)`, skipping `a == wp.Pos`: `FindPath(desk.At → a)` found.
  - `TestTheReachSetNeverClaimsAnUnroutableCell`: sizes (160,120), (200,80), (96,70), seeds 0..2, every 8th pixel each way that `Reachable.Reaches`: routable from `DoorThreshold`.
  - `TestTheRouterServesTheCachedPath`: on l160 `Route((30,80) → (30,120), aim (30,120))` has more than 2 points; the same call on a mask of l160's size with every pixel blocked returns the same path.
  - `TestThePathCacheIsBoundedAndStillRoutesAfterTheClear`: open 400×400, from (10,50), 612 routes to `(8 + i%90*4, 8 + i/90*4)`: `len() <= 512` after each; then `Route((10,50) → (90,50))` is exactly those two points.
  - `TestSnapReturnsACellAlreadyWalkable` (l160's corridor center cell snaps to itself with `MaxSnapRadius`), `TestSnapFindsANearbyCellWhenBlocked` (the cell holding `(GridOrigin.X, WallBandH()-1)` is not walkable and snaps to another), `TestSnapSkipsOutOfBoundsCornerNeighbours` (open 40×40, the corner cell (9,9)'s pixels blocked: `layout.Snap(m, (9,9), 10, 10, 12)` finds one).
  - `TestHeuristic`: (5,5)→(8,5) is 30, (0,0)→(2,2) is 28.
  - `TestCellInZone` on offsetField: nil zone false; a zone `{0, 0, CellCenter(2,1).X, 40}` excludes cell (2,1); `{0, 0, 40, CellCenter(1,2).Y}` excludes (1,2); `{0, 0, CellCenter(1,1).X+1, CellCenter(1,1).Y+1}` excludes (20,1) and (1,20); `{c.X, c.Y, 40, 40}` with `c = CellCenter(1,1)` includes (1,1).
  - `TestFindPathFailsWhenTheTargetIsSurrounded`: open 200×200 with (48,48,104,104) blocked: (4,4) → (100,100) not found.
  - `TestADegenerateGridFallsBack`: open 3×3: (0,0) → (2,2) gives exactly those two, found; `PointInWalkableCell((0,0))` false.
  - `TestFindPathFailsAcrossAFullWall`: open 80×40 with (36,0,8,40) blocked: (10,20) and (70,20) each in a walkable cell, no path.
  - `TestARouteThroughAOnePixelGapStaysOnOpenFloor`: `layout.Compute(layout.Full(127, 45), nil, 0)`, (55,31) → (33,39): every `SegmentPixels` pixel of every segment walkable.
  - `TestARouteComesInTowardItsAimOnlyWhereItsEndStaysOnOpenFloor`: open 64, from (2,30), to (30,30), aim (30,50): the aimed route ends at `to` and has a point with `Y > 30`; the plain route asked after it is exactly `[from, to]`; with (16,36,32,8) blocked, `FindPath` with the aim equals it without.
  - `TestAnAimAWallRingsOffRoutesAsThePlainLeg`: open 64 with (24,44,6,4), (31,44,5,4), (24,48,4,8), (32,48,4,8), (24,52,12,4) blocked: the plain route exists and the aimed one equals it.
- [ ] **Step 2: Run `go test ./internal/scene/route/`.** Expected: FAIL (package missing).
- [ ] **Step 3: Implement** from notes §4. The heap is a slice ported from Rust's push and pop (notes §4), ordered by smallest `f`, then smallest `g`; a node's `f` is `g + heuristic`, and a cell in the preferred zone costs `base*7/10` to step into. `Route` caches by `(from, to, aim)` and caches `[from, to]` for a pair it cannot route; it clears the map when an insert takes it past 512. `NewLayout` clears it and keeps the zone.
- [ ] **Step 4: Run `go test -race ./internal/scene/route/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: A* routes over the layout's coarse grid`.

### Task 3: Walk legs, and one exit window

**Files:**
- Create: `internal/scene/walk/leg.go`
- Modify: `internal/agent/state.go` (add `ExitGrace`), `internal/tuios/mapping.go:10-12, 76` (use it)
- Test: `internal/scene/walk/leg_test.go`, `internal/agent/state_test.go`, `internal/tuios/mapping_test.go:125`

**Interfaces:**
- Consumes: Tasks 1 and 2; `layout.Scene.ApproachPoint`, `layout.DeskWalkAnchorFacing`, `layout.Desk`; `clock.Motion`.
- Produces:
  - `agent.ExitGrace = 4500 * time.Millisecond` (core:state/reducer/mod.rs:25), documented as how long a leaving slot stays for its walk out. `mapping.go`'s `exitGrace` is deleted and `Merge` reads `agent.ExitGrace`.
  - package `walk`, unexported (Tasks 4, 5, 8 use them):
    - `const entryAnimationMS = 4000`, `const exitBudgetMarginMS = 300` (notes §6, §7)
    - `type settle struct{ start, end *layout.Point }` (the seat to rise off, prepended; the seat to settle onto, appended)
    - `type legPlan struct { from, to layout.Point; settle settle; intent physics.Intent }`
    - `type planner struct { router route.Router; motion clock.Motion }`, `func (p planner) timed(prof physics.Profile) physics.Profile` (`Profile{}` under Still), `func (p planner) snapshotLegProfile(m *layout.Mask, id agent.ID, leg legPlan) physics.Profile`
    - `func settleLen(approach layout.Point, seat *layout.Point) uint32`, `func measuredLegLen(route []layout.Point, s settle) uint32`
    - `func jitterAim(id agent.ID, p layout.Point) layout.Point`, `func routeJittered(r route.Router, m *layout.Mask, id agent.ID, from, to layout.Point) []layout.Point`
    - `func deskApproachCell(desk layout.HomeDesk, s *layout.Scene) (layout.Point, bool)`, `func deskLegEndpoint(desk layout.HomeDesk, s *layout.Scene) (layout.Point, *layout.Point)`
    - `func exitElapsedMS(p *physics.Profile, elapsedMS uint64) uint64`
    - `func arriving(sl *agent.Slot, now time.Time) (time.Time, bool)`, `func elapsedMS(now, since time.Time) uint64` (saturating at 0)

- [ ] **Step 1: Write the failing tests.** `l120 = layout.Compute(layout.Full(120, 96), new(4), 0)` (pose/tests.rs:40-42); `straight` is a test router returning `[from, to]` and counting `NewLayout` calls.
  - `TestExitGraceIsTheReferences` (agent): `ExitGrace == 4500*time.Millisecond`. `mapping_test.go:125` uses `agent.ExitGrace`.
  - `TestALegsProfileMeasuresTheRoutedLegPlusItsSettle` (walk/tests.rs:460): open 64, id `agent.FromParts("test", "leg-profile")`, from (4,8), to (40,8), end seat (42,10), WanderOut, Full: `PathLenOctile == 388` (360 routed + 28 settle) and `DurationMS == physics.WalkProfile(388, WanderOut, id).DurationMS`; without the seat 360.
  - `TestUnderStillALegTakesNoTime`: the same plan under Still is `physics.Profile{}`; under Calm it equals Full's (anim.rs:84).
  - `TestJitterAim`: `jitterAim(agent.ID(13), (10,10)) == (10,6)`, `jitterAim(agent.ID(8), (10,10)) == (14,6)`, `jitterAim(agent.ID(13), (3,2)) == (3,0)` (clamped at 0).
  - `TestRouteJitteredAimsAtTheJitteredGoal`: a recording router sees `aim == jitterAim(id, to)`.
  - `TestDeskApproachCellIsNeverInsideTheBlockedDesk` (pose/tests.rs:976): on l120, each desk's chair is walkable exactly when it lies outside the desk footprint grown by `layout.ObstaclePadPx` (footprint `layout.Def(layout.Desk).Footprint` at `GroundX.Offset(Visual.W, Footprint.W)`, `GroundY.Offset(Visual.H, Footprint.H)` from the desk's `At`); every approach cell found is walkable and not the chair; at least one is found; the desks cover at least two facings.
  - `TestDeskLegEndpoint`: for each l120 desk, `(approach, &chair)` when an approach cell exists, else `(chair, nil)`.
  - `TestExitElapsedCompressesOnlyALongWalk`: `Profile{DurationMS: 3000, PauseMS: 300}`: 1000 → 1000; `Profile{DurationMS: 8400, PauseMS: 300}`: 1000 → 2000 and 4200 → 8400; the budget is `agent.ExitGrace` less 300 ms.
  - `TestArrivingKeysOnTheEntryWindow`: no `ArrivedAt` → false; 3999 ms after → true with the arrival; 4000 ms after → false; 1 s before it (a clock set back) → true.
- [ ] **Step 2: Run `go test ./internal/scene/walk/ ./internal/agent/ ./internal/tuios/`.** Expected: FAIL (walk missing, `ExitGrace` undefined).
- [ ] **Step 3: Implement** from notes §5-§7. `snapshotLegProfile` routes with `routeJittered`, measures with `measuredLegLen` and returns `timed(physics.WalkProfile(...))`.
- [ ] **Step 4: Run `go test -race ./internal/scene/walk/ ./internal/agent/ ./internal/tuios/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: walk legs, and one exit window for the source and the walk`.

### Task 4: The entry walk

**Files:**
- Create: `internal/scene/walk/floor.go`, `internal/scene/walk/pose.go`
- Test: `internal/scene/walk/floor_test.go`, `internal/scene/walk/entry_test.go`

**Interfaces:**
- Consumes: Task 3's unexported helpers; `physics.Straight`, `OnRoute`, `WalkProgress`, `WalkArrived`; `route.Router`.
- Produces (package `walk`):
  - `type Pose struct { Walking bool; Segment physics.Segment }`: walking on that segment, else seated at its desk.
  - `type Frame struct { Poses map[agent.ID]Pose }`: an agent with no pose (no desk, a desk the layout lacks, walked out) is absent.
  - `type Floor struct{…}`, `func NewFloor(r route.Router) *Floor`
  - `func (f *Floor) Step(s *layout.Scene, agents *agent.Scene, now time.Time, m clock.Motion) Frame`: in `agents.Sorted()` order. First, on a `*layout.Scene` other than the last stepped (the first included): `router.NewLayout(s.Corridor)`, the history and every state dropped. Then the walk state and history of every id not in `agents` dropped (design decision 4). Then each agent's pose.
  - unexported, for tests and Task 5: `type leg struct { startedAt time.Time; profile physics.Profile; from layout.Point }`; `type state struct { entry, exit *leg; path []layout.Point }`; `Floor` fields `router route.Router`, `laid *layout.Scene`, `history map[agent.ID]layout.Point`, `walks map[agent.ID]*state`; `type legPose struct { from, to layout.Point; progress physics.LegProgress }`; `func (f *Floor) routeWalkingPose(id agent.ID, s *layout.Scene, lp legPose, st settle) (Pose, layout.Point)` (routes with `f.router`); `func homeDesk(s *layout.Scene, sl *agent.Slot) (layout.HomeDesk, bool)` (its desk index in range, leavers included).
  - The derivation (pose/mod.rs:235-249, 353-416 less wander): clear the state's `path`; no home desk → no pose, history untouched; a leaver → no pose (Task 5 walks it); arm the entry once, within `arriving`, from `DoorThreshold` to `deskLegEndpoint`'s approach with the chair as end settle, intent Entry, `startedAt` the arrival; while not `WalkArrived` → walking via `routeWalkingPose`, history set to the drawn point; else seated, history deleted.
  - `routeWalkingPose` (pose/mod.rs:629-674): `routeJittered`, prepend/append the settle seats unless already there, `Straight(from, to, progress)` when the path has at most 2 points else `OnRoute(path, progress)`, records `path`, returns the pose and `Segment.At()`.

- [ ] **Step 1: Write the failing tests** (notes §13; fixtures as pose/tests.rs). `t0 = time.Unix(1_700_000_000, 0)`; `runningSlot(started, arrived)`: id `agent.FromParts("claude-code", "/snap.jsonl")`, Running Edit, desk {0,0}, `CreatedAt` and `ArrivedAt` the arrival; `entrySlot(arrived)` the same but Idle; `stub(path...)` a router returning `path`, or `[from, to]` when empty; `paintFrame = time.Second / 30` (anim.rs:102-107); `topLeft(p, f)` the oracle of pose/tests.rs:926-961: walking `(At.X-4, At.Y-12)`, seated the chair minus (4,12), each fitted into `Inner` for an 8×12 frame.
  - `TestTheEntryWalkKeysOnArrivalNotAge` (walk half): probe `t0+1000ms`: a slot that arrived at t0 but was created an hour before walks; one with no `ArrivedAt` sits.
  - `TestMultiSegmentPathMapsProgressToSegmentViaOctileDistance`: stub `[door, mid, desk0.At]` (mid their midpoint), arrived `t0-400ms`, step at t0: walking, `From() == door`, `To() == mid`, `Travelled() <= physics.Straight(door, mid, LegOf(1,2)).Travelled()`, history set.
  - `TestASeatedDrawForgetsWhereItWalked`: an idle slot that arrived a minute before sits and leaves no history; an entry slot walking at `t0+500ms` and seated at `t0+30s` has its history deleted.
  - `TestNoPoseWithoutADeskInTheLayout`: desk index 999, and no desk: absent.
  - `TestRequiresActionStaysSeated`: a waiting slot that arrived a minute before: `Pose{}` present.
  - `TestANearerDeskArrivesBeforeAFartherDesk`: near and far desks by `OctileDistance(door, desk.At + (6,4))` (far at least 1.5 × near), ids `"/far/<i>.jsonl"`, two floors: one ms past the near walk's `DurationMS + PauseMS`, near sits and far walks.
  - `TestFiveAgentsArrivingTogetherWalkForDifferentTimes`: ids `"/stagger/<i>.jsonl"`, i in 0..4, all arrived at t0: at least 4 distinct entry `DurationMS`.
  - `TestTheEntryWalkIsContinuous`: `NewFloor(route.NewAStar())`, 150 frames of `paintFrame` from t0: the oracle's largest Chebyshev step between frames is at most 20 (pose/tests.rs:920) and more than 20 frames record a path.
  - `TestTheDeskEntryRoutesAroundTheDeskThenSettlesOntoTheChair`: the first l120 desk with an approach cell, stub straight: walking, `path == [door, approach, chair]`.
  - `TestAStraightLegIsDrawnAtTheLerpAndRecordsItsRoute`: `routeWalkingPose` on (10,20)→(30,20) at `LegOf(1,2)`, no settle: `Segment == physics.Straight(...)`, `path == [(10,20), (30,20)]`, drawn at (20,20).
  - `TestACorneredWalkMeasuresTravelledAlongTheWholeRoute`: stub (10,10),(30,10),(30,30), q in 0..4: `Segment == physics.OnRoute(path, LegOf(q, 4))`.
  - `TestUnderStillNoWalkIsDrawn` (its "in"): frames from t0 to t0+4 s of a slot arrived at t0: some walking under Full, none under Still.
  - `TestOnlyAWalkingFrameRecordsARoute`: 300 frames of an arrival: `path != nil` exactly on walking frames, and it walked then stopped.
  - `TestALaterFloorForgetsWhoLeftIt`: seated at t0+10s; a step without it; back with `ArrivedAt = t0+11s`: at t0+11.1s walking, `entry.from == DoorThreshold`, `entry.startedAt == t0+11s`; while absent it had no state and no history.
  - `TestANewLayoutStartsTheWalksAgain`: walking on l120 at t0+500ms (one `NewLayout`, l120's `Corridor`); at t0+600ms on `layout.Compute(layout.Full(168, 116), nil, 0)` still walking, `entry.from` that layout's `DoorThreshold`, `entry.startedAt == t0`, two `NewLayout` calls, the second with its `Corridor`; back on l120, a third.
  - `TestAClockSetBackDrawsTheWalkAtItsStart` (Review Focus 3): arrived at t0, stepped at t0-2s: walking at `DoorThreshold`.
  - `TestAWalkResumedLateIsOver` (Review Focus 3): walking at t0+500ms, seated at t0+1h.
  - `TestEveryDeskArrivingAtOnce` (Review Focus 2): one agent per desk of the 168×116 layout, all arrived at t0, real A*: at t0+100ms every one walks; at t0+30s every one sits.
- [ ] **Step 2: Run `go test ./internal/scene/walk/`.** Expected: FAIL (`Floor` undefined).
- [ ] **Step 3: Implement** `floor.go` and `pose.go` as the Interfaces say.
- [ ] **Step 4: Run `go test -race ./internal/scene/walk/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the entry walk`.

### Task 5: The exit walk

**Files:**
- Modify: `internal/scene/walk/pose.go`
- Test: `internal/scene/walk/exit_test.go`, `internal/scene/walk/entry_test.go` (`TestUnderStillNoWalkIsDrawn`'s "out")

**Interfaces:**
- Consumes: Task 4's `Floor`, `state`, `leg`, `routeWalkingPose`; `exitElapsedMS`, `deskLegEndpoint`, `layout.DeskWalkAnchorFacing`.
- Produces:
  - The exit branch (pose/mod.rs:262-342): on first sight of `ExitingAt`, arm `exit` with `startedAt = *ExitingAt`, `from` = the history's point, else the chair; from the chair, route from the approach cell with the chair as start settle, else from `from` with none; to `DoorThreshold`, intent Exit. Each frame: elapsed through `exitElapsedMS`; arrived → no pose; else walking, rebuilding the same endpoints from the stored `from`.
  - `func takeCancelledWalkout(st *state, now time.Time, live *layout.Point) (layout.Point, bool)` (pose/mod.rs:175-207): on a staying agent with an exit leg, take the exit leg and drop the entry; return where to re-enter from: the door when the compressed exit had arrived or there is no live point, else the live point. The entry then arms with `startedAt = now` from there (pose/mod.rs:359-367).

- [ ] **Step 1: Write the failing tests.** `exitingSlot(exitingAt, created)`: id `"/exit/slot.jsonl"`, Running from `exitingAt-30s`, `ExitingAt` set (pose/tests.rs:694-699).
  - `TestTheExitProfileIsSnapshottedOnce`: steps at t0 and t0+100ms: `exit.startedAt == t0` both times.
  - `TestAFarExitReachesTheDoorBeforeTheGraceEnds`: stub `[from, from+(80,0), from+(80,80), door]` with `from = desk0.At + (6,4)`, `ExitingAt = t0 - (agent.ExitGrace - 200ms)`: at t0 either no pose, or walking with `Travelled()*20 >= 19*exit.profile.PathLenOctile`; and `exit.profile.DurationMS > 4200`.
  - `TestTheExitWalksAtCommuteSpeed`: `VCruiseCommute*SpeedMultMin > VCruiseWander*SpeedMultMax`, and `exit.profile.VCruise >= VCruiseCommute*SpeedMultMin*0.99`.
  - `TestTheExitWalkIsContinuous`: real A*, 200 frames from t0: largest step at most 20, more than 20 walking frames.
  - `TestAnExitFromTheDeskRisesOffTheChairViaTheApproachCell`: stub straight, no history: `path[0] == chair`, `path[1] == approach`.
  - `TestALeaverMidEntryWalksOutFromWhereItIs`: walking in at `t0+800ms` at point P; `ExitingAt = t0+833ms`: `exit.from == P` and `path[0] == P`.
  - `TestUnderStillNoWalkIsDrawn` gains "out": a slot arrived an hour before, `ExitingAt = t0`, frames to t0+4.5s: some walking under Full, none under Still, and under Still no pose from its first frame.
  - `TestAResurrectAfterTheWalkoutArrivedReEntersThroughTheDoor`: created t0-1h, `ExitingAt` t0; no pose at `t0+agent.ExitGrace`; with `ExitingAt` cleared and `StateStartedAt` that instant: walking, `Segment.From() == DoorThreshold`, `exit == nil`.
  - `TestAResurrectMidWalkoutReEntersFromTheLivePosition`: walking out at t0+200ms, live = the history's point; cleared: `entry.from == live`, `live != DoorThreshold`, walking.
  - `TestTheResurrectCheckReadsTheCompressedClock`: stub of 24 points `(8 or 110 alternating, 20+3i)`: the profile's `DurationMS + PauseMS > 4200`; `at` = the first ms in 1..19999 where `WalkArrived(p, exitElapsedMS(p, ms))`, and `!WalkArrived(p, at)`; cleared at `t0+at`: `entry.startedAt == t0+at`, `entry.from == DoorThreshold`.
  - `TestARecurringIDWalksInAgain`: walked out and gone by t0+5s; the same id seated again with `ArrivedAt = t0+5s`, no `ExitingAt`, stepped at t0+5.1s: walking, `entry.from == DoorThreshold`, `exit == nil`.
  - `TestAClockSetBackDrawsTheExitAtItsStart` and `TestALateResumedExitIsOver` (Review Focus 3): at `ExitingAt - 1s` walking at the chair; at t0+100ms walking, at t0+1h no pose.
- [ ] **Step 2: Run `go test ./internal/scene/walk/`.** Expected: FAIL (leavers have no pose).
- [ ] **Step 3: Implement** the exit branch and `takeCancelledWalkout`, in the reference's order: the exit first, then the cancelled walkout, then the entry.
- [ ] **Step 4: Run `go test -race ./internal/scene/walk/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the exit walk`.

### Task 6: Walking figures

**Files:**
- Create: `internal/scene/figure/walker.go`
- Modify: `internal/scene/figure/place.go` (`Input.Poses`, `Placement.Flip`, `Place`, the doc at :30-31 and :55-62), `internal/scene/figure/effects.go` (`WalkingDust`, `Beneath`, `Effect.Flip`, `capOn`), `internal/scene/figure/desk.go:65-88` (`Desks`), `internal/scene/paint/figures.go`, `internal/scene/paint/frame.go:96-103`
- Test: `internal/scene/figure/walker_test.go`, `place_test.go` (rename `TestUnderStillNoWalkIsDrawn`), `desk_test.go`, `internal/scene/paint/figures_test.go`

**Interfaces:**
- Consumes: `walk.Pose` (Task 4); `physics.Segment`, `physics.LegOf`, `physics.Straight` (Task 1); `art.Walking`, `art.WalkingBack`, `art.WalkingCoffee`, `art.Standing`; `Pack.Head`; `Cache.Frame` with `Pose.Flip`.
- Produces:
  - `figure.Input.Poses map[agent.ID]walk.Pose`. nil: today's rule (everyone at their desk, leavers not drawn). Set: an agent absent from it is not drawn, a seated pose is drawn as today, a walking one by `walker`.
  - `figure.Placement.Flip bool`: the art mirrored, a walker heading west. `SortRow`'s doc covers a walker's feet.
  - `func WalkFrame(travelled uint32, anim *art.Sprite) int` = `uint64(travelled) * frames / (stride * 10) % frames` (pose/pure.rs:46-50).
  - `func PlantedFoot(frame, frames int, flip bool) int` (effects.rs:108-110).
  - `EffectKind` gains `WalkingDust`; `func (k EffectKind) Beneath() bool` (true for dust alone); `Effect.Flip bool`. A dust effect's `Cells()` is one cell at `(At.X+6, At.Y+12)` for `Phase` 0, `(At.X+1, At.Y+12)` for 1, its ink at alpha 0.45; a flipped cap's cells mirror about its brow (notes §11).
  - unexported `walker(in *Input, s *agent.Slot, index int, seg physics.Segment) Placement` and `deskSeatAt(scene *layout.Scene, cell layout.Point) (layout.HomeDesk, bool)`, by the rules of notes §11: settle view, else travel direction; WalkingBack or Walking; `WalkFrame`; sort row; `(At.X-4, At.Y-12)` clamped at 0, then `keepInside`; badge `(x+w/2, y)`; no breath; no glow; effects dust then cap, no z, no mark. `capOn` takes `flip` and mirrors the brow to `w-1-head.X`.
  - `Desks`: a desk's `Screen` is lit only when its occupant's pose is seated (or `Poses` is nil); towers and sheets as today.
  - paint: figure drawables carry `placed` and no `paint` closure; `paintFigure` paints `Beneath` effects, then the frame with `Flip`, then the rest.

- [ ] **Step 1: Write the failing tests.** Helpers as `place_test.go`'s (`officeOf`, `atDesk`, `inputOf`), the bundled pack.
  - `TestAWalkStepsByTheGroundItCovers` (pose/pure/tests.rs:312): on `art.Walking` (8 frames, stride 24): travelled 0 → 0, 29 → 0, 30 → 1, 240 → 0.
  - `TestAWalkingPersonNeverSlides` (pose/pure/tests.rs:250): the fastest of `agent.FromParts("claude-code", fmt.Sprintf("/p/fast%d.jsonl", i))`, i < 256 (its `SpeedMult > 1.176`); for Entry, WanderOut and SnapBack over 2000 octile, sampled every 33 ms on `physics.Straight((0,0), (200,0), …)`: frame changes within 1 of `200 / 3`.
  - `TestABaseWalkerKeepsTheStandingFigure` (pose/pure/tests.rs:334) over Walking, WalkingBack and WalkingCoffee against Standing's first frame.
  - `TestAWalkersDustRisesUnderItsPlantedFoot` (pose/pure/tests.rs:383) and `TestThePlantedFootChangesAtTheHalfwayStrike` (`[0,1]` for 2 frames, `[0,0,0,0,1,1,1,1]` for 8, mirrored the other foot).
  - `TestAWalkerFacesTheWayItGoes`: on corridor points `a = (Corridor.X+20, Corridor.Y+2)`, `b = a+(20,0)`, at `LegOf(1,2)`: a→b Walking unflipped; b→a Walking flipped; up 20 rows WalkingBack unflipped; down Walking; up-west by (−10,−10) Walking flipped.
  - `TestAWalkerSettlingOntoItsChairTakesTheSeatsView`: onto a north-facing desk's chair, WalkingBack unflipped, `SortRow == chair.Y`; onto a south-facing one, Walking, `SortRow == chair.Y`; rising off a chair (`from == chair`), the same.
  - `TestAWalkerStandsOnItsFeetWithoutBreath`: with `at = seg.At()`, `TopLeft == keepInside((at.X-4, at.Y-12), 8, 12, Inner)` on beats `BeatAtMS(0)` and `BeatAtMS(2250)` (one of which breathes for any id), `LabelAnchor == (TopLeft.X+4, TopLeft.Y)`, `SortRow == at.Y`, `Glow == nil`, `Frame == WalkFrame(seg.Travelled(), Walking)`.
  - `TestAWalkerRaisesDustAndCarriesNoMark`: idle and waiting walkers carry exactly `[WalkingDust]`, a subagent walker `[WalkingDust, SubagentCap]`; the dust's `At == TopLeft`, `Phase == PlantedFoot(Frame, 8, Flip)`, `Ink == th.Effects.WalkingDust`, and its one cell as above.
  - `TestAMirroredWalkersCapMirrorsWithIt`: flipped, the cap's `At.X == TopLeft.X + 7 - head.X` and each cell is the unflipped cap's at the same brow mirrored about it.
  - `TestPosesDecideWhoIsDrawn`: seated pose → the placement `Place` gives without poses; absent → not drawn; a leaver with a walking pose → drawn walking.
  - `TestWithoutPosesNothingWalks`: today's `TestUnderStillNoWalkIsDrawn` (place_test.go:236-281), renamed, its doc saying it pins the nil-poses rule; the reference test is ported in `walk` (Tasks 4, 5).
  - `TestAWalkerLightsNoScreen`: a typist walking to a north-facing desk: that desk's `Screen == nil`, its `Tier` as seated; seated, lit.
  - `TestASheetAtTierZeroIsInTheAirButNotDrawn` (parked item; sim/mod.rs:811-813): `TokensUsed` 0 and a fresh `LastUsage` of `bigSpend` at `rigNow`: `Tier == 0`, `Sheet != nil`, `Papers == nil`.
  - paint: `TestAMirroredFigureIsDrawnMirrored` (the figure's pixels equal `Looks.Frame(s, Pose{…, Flip: true})` blitted at `TopLeft`), `TestTheDustIsAFaintCellUnderTheFeet` (that pixel is `pix.Blend(floor, ink, 0.45)`), `TestAFigureDrawableHasNoPaintOfItsOwn` (each of `queueFigures`' drawables has `placed` set and `paint` nil).
- [ ] **Step 2: Run `go test ./internal/scene/figure/ ./internal/scene/paint/`.** Expected: FAIL.
- [ ] **Step 3: Implement** as the Interfaces say. The coffee pick waits for part B.
- [ ] **Step 4: Run `go test -race ./internal/scene/...`.** Expected: PASS, `internal/refimg` included.
- [ ] **Step 5: Gate and commit** `feat: walking figures`.

### Task 7: The office walks

**Files:**
- Modify: `internal/scene/clock/motion.go` (`Beat.Motion`), `internal/scene/engine.go` (`Engine.walks`, `contextOf` at :166-195)
- Test: `internal/scene/clock/motion_test.go`, `internal/scene/walking_test.go` (new, package `scene`), `internal/scene/live_test.go:48-51` (`exiting`), `internal/scene/text_test.go`, `internal/tui/pick_test.go`, `internal/tuios/jump_test.go`, `internal/agent/seat_test.go`

**Interfaces:**
- Consumes: `walk.NewFloor`, `walk.Floor.Step`, `walk.Frame`, `walk.Pose` (Tasks 4, 5); `route.NewAStar` (Task 2); `figure.Input.Poses` (Task 6).
- Produces:
  - `func (b Beat) Motion() Motion`: Still at rest, Calm on Calm's pace, else Full.
  - `Engine.walks [agent.MaxFloors]*walk.Floor`, made on first use with `walk.NewFloor(route.NewAStar())`. In `contextOf`, with agents: `motion := in.Timing.Beat.Motion()`; a `Settled` frame, or a floor outside `0..MaxFloors-1`, steps a fresh floor, any other steps `e.walks[in.Floor]`; `figure.Input` gets `Motion: motion` (mends the parked Full for a Calm beat) and `Poses: step.Poses`.

- [ ] **Step 1: Write the failing tests.** In package `scene`, `arriving(name, index, at)` is `seated(...)` with `ArrivedAt = &at`, and `fitted(p)` is `(p.X-4, p.Y-12)` fitted into `Inner` for an 8×12 frame.
  - `TestABeatKnowsItsTier`: each `m` of `clock.Motions` gives `m.Beat(nightfall).Motion() == m`; `BeatAtMS(7).Motion() == Full`.
  - `TestAnArrivalWalksInFromTheElevatorToItsChair`: an editing arrival at desk 0 at nightfall: at nightfall its placement is Walking or WalkingBack with `TopLeft == fitted(DoorThreshold)`; at nightfall+10s it equals the placement a fresh engine gives the same agent without `ArrivedAt`.
  - `TestALeaverWalksToTheElevatorAndIsGone`: `ExitingAt = nightfall`: at nightfall one walking placement and its badge; at `nightfall+agent.ExitGrace` neither.
  - `TestUnderCalmAWalkKeepsFullsPace`: two engines at nightfall+700ms, Full and Calm: equal `TopLeft`, `Piece`, `Frame`, `Flip`.
  - `TestUnderStillAnArrivalSitsAndALeaverIsGoneAtOnce`: under Still at nightfall+50ms the arrival's placement equals the unarrived agent's, and the leaver has none.
  - `TestAStillNeverChangesTheLiveFrames`: engine A renders live frames at t+300ms and t+330ms with a still at t+310ms between them; engine B the two live frames only: equal placements.
  - `TestAMoveDownstairsLeavesUpstairsAndWalksInBelow`: x at floor 1 desk 0 (arrived an hour before), y and z at floor 0 desks 0 and 1; floor 1 at t shows x seated; with z deleted and `SeatUnseated(true, &t2)`, x has floor 0 desk 1 and `ArrivedAt == t2`; at t2 floor 1 has no placement of x and floor 0 has x walking at `fitted(DoorThreshold)`.
  - `TestAWalkerOnAFloorNotShownIsMidWayWhenShown` (Review Focus 4): arrival at t on floor 0 while floor 1 is drawn for a second; floor 0's first frame at t+1s has it walking with `TopLeft != fitted(DoorThreshold)`.
  - `TestAResizeMidWalkStartsTheWalkOnTheNewLayout` (Review Focus 1): walking at 168×116 at t+500ms; walking at 226×150 at t+600ms; at t+10s at 226×150, equal to a fresh engine's seated placement there.
  - `TestEveryArrivalAtOnceIsDrawnWithItsBadge` (Review Focus 2): one arrival per desk of the 168×116 floor at t: at t+100ms as many placements and badges as desks, every placement walking.
  - `TestALeaverMidWalkHasItsBadge` (text_test.go): a leaver at nightfall beside a seated agent: two badges.
  - `TestAClickOnAnArrivingFigureGoesToItsPane` (pick_test.go): `idleAt("walker", 0, 0)` with `ArrivedAt = t0`, painted at 120×39 at t0+300ms: the one placement walks; `Point` with a press at the center cell of its `FigureBounds` calls `Live.Go` with its id.
  - `TestGoOnALeaverSendsNothing` (jump_test.go, Review Focus 5): after a list drops window `b`, `Go(PaneID("b"))` sends no request and `Warning()` stays `""`.
  - `TestAMoverDownstairsWalksInFromItsArrival` (seat_test.go): `sceneHolding({1,1}, [desk(0,0), desk(1,0)])`, the first deleted, `SeatUnseated(true, &epoch)`: the second at desk(0,0) with `ArrivedAt == epoch`.
  - Existing tests: `live_test.go`'s `exiting` sets `ExitingAt = nightfall.Add(-agent.ExitGrace)` and its doc says the agent has walked out; `TestAnAgentDrawnNowhereHasNoBadge`, `TestRenderingLeavesTheAgentsAlone`, the halo test at live_test.go:195-225 and agents_test.go:276 keep passing with it unchanged otherwise.
- [ ] **Step 2: Run `go test ./internal/scene/... ./internal/tui/ ./internal/tuios/ ./internal/agent/`.** Expected: FAIL (`Beat.Motion` undefined, nobody walks).
- [ ] **Step 3: Implement** `Beat.Motion` and the engine wiring.
- [ ] **Step 4: Run `go test -race ./...`.** Expected: PASS, `internal/refimg`'s images included.
- [ ] **Step 5: Gate and commit** `feat: the office walks: in, out and down the stairs`.

### Task 8: The elevator door

**Files:**
- Create: `internal/scene/walk/door.go`
- Modify: `internal/scene/walk/floor.go` (`Frame.Door`, the clamp), `internal/scene/paint/frame.go` (`Context.Door`), `internal/scene/paint/fixtures.go:49-51`, `internal/scene/engine.go`
- Test: `internal/scene/walk/door_test.go`, `internal/scene/paint/fixtures_test.go`, `internal/scene/walking_test.go`

**Interfaces:**
- Consumes: Tasks 4, 5 (`Floor`, `state`), 7 (engine).
- Produces:
  - `walk.Frame.Door int`: 0 shut, 1 half, 2 open.
  - unexported: `const doorTransitionMS = 200`; `func doorAt(elapsedMS, totalMS uint64) int`; `func (st *state) walksTheDoor(exiting bool) bool` (no state, or that leg not `IsInstant`); `Floor.doorMaxMS uint64`. `Step`, after the poses (so this frame's legs decide who walks the door), computes the door from the agents' windows with the clamp as it stood before this step, then recomputes the clamp from the legs in flight (notes §12; sim/mod.rs:420-431, floor/mod.rs:747, 364-372).
  - `paint.Context.Door int`; the door fixture blits `ctx.Pack.Piece(art.Door).FrameAt(ctx.Door)`. The engine sets `ctx.Door = step.Door`; with no agents it stays 0.

- [ ] **Step 1: Write the failing tests.**
  - `TestDoorAt`, total 4500: elapsed 0 → 1, 99 → 1, 100 → 2, 199 → 2, 200 → 2, 4300 → 2, 4301 → 1, 4400 → 1, 4401 → 0.
  - `TestTheDoorOpensForAnArrivalAndStaysShutForOneAlreadyIn` (pose/tests.rs:102-106): at t0+1000ms, 2 for an arrival at t0, 0 for one with no `ArrivedAt`.
  - `TestUnderStillTheDoorStaysShut`: an arrival and a leaver at t0, stepped under Still at t0+150ms: 0.
  - `TestTheDoorClosesAsTheLeaverGoes`: a leaver at t0 under Full: t0+150ms → 2, t0+1s → 2, t0+4350ms → 1, t0+4450ms → 0.
  - `TestTheArrivalsWindowIsTheLongestWalkInFlight`: after the first step of an arrival at t0, `doorMaxMS` is its entry's `DurationMS + PauseMS` (call it W); at `t0+W-150ms` the door is 1; one ms past W, `doorMaxMS` is 0.
  - `TestTheDoorShowsTheFrameItIsGiven` (paint): for `Door` 0, 1, 2 the door fixture's pixels equal that frame of `art.Door` blitted at its top-left.
  - `TestTheElevatorOpensForAnArrival` (scene): `contextOf` of a live frame at nightfall+150ms with an arrival at nightfall has `Door == 2`; at nightfall+10s, 0.
- [ ] **Step 2: Run `go test ./internal/scene/...`.** Expected: FAIL.
- [ ] **Step 3: Implement** from notes §12.
- [ ] **Step 4: Run `go test -race ./...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the elevator door opens for who walks through it`.

### Task 9: README, and the owner's check list

**Files:**
- Modify: `README.md`

**Interfaces:**
- Consumes: the behaviour of Tasks 1-8.

- [ ] **Step 1: Update `README.md`.** In Usage, after the flags: an agent walks in from the elevator when it takes a desk (its pane starts, the office opens, or it moves down to a free desk on a lower floor) and walks out to the elevator when its pane closes; under `--motion still` agents appear at and leave their desks at once and the elevator stays shut. In the keys: "A click on a figure: go to that agent's pane" gains "(one walking out has none left)".
- [ ] **Step 2: Run the full gate.** Expected: clean.
- [ ] **Step 3: Commit** `docs: agents walk, in the README`.
- [ ] **Step 4: Write the owner's check list into the task report** (no file), for the controller to hand on. In a tuios pane with the office open (the key binding, after `go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor`, which is the owner's step):
  1. Open the office: everyone already working walks out of the elevator in the first seconds and takes their desk (the reference does this; say if you'd rather they start seated).
  2. Start a new agent pane: the elevator opens (half, open), a figure steps out, walks around the desks (never through one, never through a wall) and sits at its desk; the door closes behind it. Its badge rides along.
  3. Close an agent's pane: it stands up, walks to the elevator, the door opens, it is gone there within about 4.5 s; the footer's count drops then.
  4. Click a figure walking in: you land in its pane. Click one walking out: nothing happens (its pane is gone). Tab picks walkers too.
  5. Floors: with more agents than ground-floor desks (`--max-desks 2`), close a ground-floor agent: once it has left, the oldest upstairs vanishes from its floor (`k` to look) and walks in on the ground floor (`j`).
  6. `--motion calm`: walks as smooth as under `full`. `--motion still`: agents appear and vanish, the door never opens.
  7. Resize the pane while someone walks: no crash; one that arrived under 4 s ago walks in again from the elevator, anyone else is at their desk.
  8. `p` freezes a walker mid-step; `p` again and it carries on (or has arrived, if the pause was long).
