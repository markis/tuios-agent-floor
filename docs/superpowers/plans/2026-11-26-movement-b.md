# Movement, part B Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Idle agents wander as the reference's do (out to a waypoint or an aimless spot, a dwell, back to the chair), hurry back when work calls, carry coffee to a cup on the desk, and chat in bubbles where two share a spot.

**Architecture:** The wander lives in `walk` beside part A's legs: pure picks (`target.go`), the cycle machine (`wander.go`), its poses (`pose.go`) and the snap-back (`snapback.go`). `figure` draws dwellers, amblers and coffee walkers from the poses with a port of the reference's seat model, and keeps the office's cups. A new `chitchat` package turns who is at which venue into bubbles, which the text layer hangs over badges. The `Engine` holds the cups and the conversations for the whole office.

**Tech Stack:** Go 1.27.4, module `tuios-agent-floor`; the standard library; no new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-26-movement-b-design.md`. Every reference value, rule and test cited below by "notes §N" has its file and line in `docs/superpowers/plans/2026-11-26-movement-b-notes.md`; "A §N" is part A's notes. Executors read all three.

## Global Constraints

- The project is `/home/markis/src/tuios-agent-floor`, branch `movement-b`. The earlier office's repo is read-only (only `git show fb7c9f5:<path>`). The original source is read-only reference source.
- `.golangci.yml` belongs to the owner and is never edited. `golangci-lint run ./...` (v2.15.0) reports 0 issues at every commit; a `//nolint` only as one line naming the linter with a true reason, listed in the task report.
- Never build, install or run Rust, cargo, or any part of the original source. Put this line in every subagent's instructions, reviewers' included.
- No test or agent connects to the owner's live tuios daemon (anything under `/run/user/1000/tuios` or the session's `$TUIOS_SOCKET`), reads their Claude files, or touches their tmux.
- Nothing under `internal/scene` imports tcell or calls `time.Now`; every time arrives as an argument. `internal/agent` imports neither `internal/scene`, `internal/tui` nor `internal/tuios`.
- No cgo, Linux only, local git only. Before each commit: `gofmt -l .` prints nothing, and `go vet ./...`, `go test -race ./...`, `go mod tidy -diff` and `golangci-lint run ./...` pass. Commit subjects in the repo's style (`feat:`/`fix:`/`refactor:`/`test:`/`docs:`) with the two trailer lines `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` and `Claude-Session: https://claude.ai/code/session_01KKmoJtJ6wM75fCnBQ7q5fi` (or the ones the executing session gives). Kill only processes you started, by pid.
- Existing behaviour stays: still images in `internal/refimg` (its testdata is never touched: reference images come only from the reference's snapshot tool, which is not rebuilt), the footer, badges, click/Tab picking (`internal/tui`), the tuios source, part A's walks.
- Slice-specific: imports run one way. `physics` imports only `agent`, `layout` and `rng`; `route` imports `layout` and `physics`; `walk` imports `agent`, `clock`, `layout`, `physics`, `route` and `rng`; `chitchat` imports only `agent`, `layout` and `rng`, and only package `scene` imports it; `figure` may import `walk` and `physics`; nothing those import may import `figure` or `paint`.
- Slice-specific: every ported test carries a comment naming its reference test (`// walk/tests.rs:259 seated_transitions_to_walking_out_on_trip_cycle`), and every constant names its reference line. Values come from the notes, never from memory.
- Slice-specific (controller rulings that still bind): identifiers spelled `Traveled`; the owner's misspell linter rejects British spellings, so none in identifiers or comments ("neighbour", "behaviour", "colour", "centre", "travelled", "favour", "grey"); route ties stay broken by insertion order; physics may import rng; the walk kinematics stay as part A pinned them.

## Review Focus

1. **A pane closing while its agent is away** (on the couch, mid-walk, at the counter with a cup). It walks to the elevator from where it was drawn, cup in hand if it has one, and never pops to its desk first. Tests in Tasks 3 and 6.
2. **Switching floors or resizing while agents are out.** Nothing panics, the next frame shows every wanderer at its desk, no missed trip replays, and no spot stays claimed by an agent now seated. Tests in Tasks 2 and 8.
3. **A long `p` or a suspended laptop.** On resume no trip is replayed frame by frame: past the stale gap the wander restarts seated; within it, it carries on. Tests in Tasks 2 and 3.
4. **A crowded or tiny floor** (16 idle agents on one floor; a floor with no waypoints; a floor whose walkable area is a pocket). No exclusive spot is double-booked, every amble ends on routable floor, a floor with no waypoints just keeps everyone seated. Tests in Tasks 1, 2 and 3.
5. **The clock stepping back.** A wander holds still until the clock catches up, a cup keeps its stamp, a conversation ends. Tests in Tasks 2, 6 and 7.

## File Structure

| Path | Responsibility |
|---|---|
| `internal/scene/walk/target.go` | personality, trip, dwell and stale-gap picks, aimless destinations, spot claims, `resolveWanderTarget` (Task 1) |
| `internal/scene/walk/wander.go` | the wander state, `advanceWander`, the floor's spot claims, the back profile (Task 2) |
| `internal/scene/walk/leg.go` | `routedProfile`, the untimed half of `snapshotLegProfile` (Task 2) |
| `internal/scene/walk/floor.go` | `Pose` gains `Coffee`, `Rest`, `Waypoint`, `Spot`; `state` gains `wander` and `snapBack` (Tasks 2-4) |
| `internal/scene/walk/pose.go` | `routedPose`, the Idle arm, the history at waypoints, one path copy (Task 3) |
| `internal/scene/walk/snapback.go` | the snap-back and the claim release (Task 4) |
| `internal/scene/figure/seat.go` | the seat model, `settleSeat`, rank offsets (Task 5) |
| `internal/scene/figure/away.go` | dwellers, amblers, `Visits` (Task 5) |
| `internal/scene/figure/walker.go`, `place.go`, `desk.go` | coffee walkers, poses away from the desk, screens lit only at the desk (Task 5); the desk cup (Task 6) |
| `internal/scene/figure/coffee.go` | the office's cups, `Carriers` (Task 6) |
| `internal/scene/paint/fixtures.go`, `frame.go` | the desk cup and its steam, busy appliances, `Context.Busy` (Task 6) |
| `internal/scene/chitchat/chitchat.go` | venues, conversations, bubbles (Task 7) |
| `internal/scene/text/span.go`, `badge.go`; `internal/tui/text.go` | `Layer.Bubbles`, `NewBubble`, bubbles written between badges and signs (Task 7) |
| `internal/scene/engine.go` | the office's cups and conversations, busy stations, bubbles into the text (Task 8) |
| `README.md` | wandering, coffee and chat in Usage (Task 9) |

---

### Task 1: Wander destinations

**Files:**
- Create: `internal/scene/walk/target.go`
- Test: `internal/scene/walk/target_test.go`

**Interfaces:**
- Consumes: `layout.Scene` (`Waypoints`, `CubicleBand`, `TopMargin`, `Pantry`, `Corridor`, `MeetingRoomBounds`, `Walkable`, `Reachable`, `Inner`, `ApproachPoint`), `layout.Def(kind).Dwell/.Exclusive/.OccupiesPos`, `layout.DeskFurnitureDef`, `layout.SeatedFootCell`, `layout.DeskWalkAnchorFacing`; `rng.SplitMix64`, `rng.Spread`, `rng.GoldenGamma`; part A's `deskLegEndpoint`.
- Produces (package `walk`, unexported):
  - constants (notes §2): `staleResumeGapBaseMS = 7_000`, `staleResumeGapRangeMS = 6_000`, `wanderWalkEstMS = 3_500`, `wanderDwellEstMS = 18_000`, `tripChanceSpanPct = 36`, `aimlessPrefSpanPct = 51`, `aimlessSampleAttempts = 32`, `phi3Gamma uint64 = 0xd1b54a32d192ed03`, `murmur64aM uint64 = 0xc6a4a7935bd1e995`, `splitmix64M1 uint64 = 0xbf58476d1ce4e5b9`.
  - `type personality struct{ tripChancePct, aimlessPrefPct uint8 }`; `func personalityFor(id agent.ID) personality`
  - `func takesTrip(id agent.ID, cycle uint64) bool`, `func isAimlessCycle(id agent.ID, cycle uint64) bool`, `func waypointIndexForCycle(id agent.ID, cycle uint64, n int) int`
  - `func jitteredDwell(w layout.DwellWindow, id agent.ID, tag uint64) uint64`, `func dwellMS(kind layout.WaypointKind, id agent.ID) uint64`, `func seatedDwellMS(id agent.ID) uint64`, `func estWanderCycleMS(id agent.ID) uint64`, `func staleResumeGapMS(id agent.ID) uint64`
  - `func aimlessWanderSeed(id agent.ID, cycle uint64) uint64`, `func pickAimlessDest(s *layout.Scene, seed uint64, desk layout.HomeDesk) layout.Point`
  - `type target struct { dest layout.Point; named bool; waypoint int; kind layout.WaypointKind; seat *layout.Point }`: `named` a waypoint (index into `s.Waypoints`, its kind, the seat foot cell it settles onto or nil to stand at `dest`), else an aimless amble to `dest`. `func (t target) carriesCoffee() bool` (named and `layout.PantryWaypoint`).
  - `type spotClaims []int`; `func (c *spotClaims) claim(wp int)` (idempotent); `func (c spotClaims) holds(wp int) bool`
  - `func resolveWanderTarget(id agent.ID, cycle uint64, s *layout.Scene, origin layout.HomeDesk, claimed spotClaims) target`

- [ ] **Step 1: Write the failing tests** (notes §12, values from notes §2-§3). `l120` and `t0` as part A's tests; `fromPath(p) = agent.FromParts("claude-code", p)`; `l240 = layout.Compute(layout.Full(240, 160), nil, 0)`.
  - `TestPersonalityIsTheIDsHash`: `personalityFor(agent.ID(100)) == {53, 0}`, `personalityFor(agent.ID(65573)) == {42, 1}`.
  - `TestPersonalityVariesAcrossAgents` (pose/pure/tests.rs:122): ids `fromPath(fmt.Sprintf("/p/%d.jsonl", i))`, i < 20: at least 5 distinct trip chances, each in [25, 60], each aimless preference at most 70.
  - `TestTakesTripAndAmbles`: `takesTrip(agent.ID(100), 0)` true, `(agent.ID(100), 1)` false, `(agent.ID(199), 0)` false; `isAimlessCycle(agent.ID(25600), 0)` true, `(agent.ID(65573), 0)` false.
  - `TestWaypointIndexForCycle` (pose/pure/tests.rs:139): `(agent.ID(10), 3, 4) == 1`; `(fromPath("/p/wp.jsonl"), 3, 0) == 0`.
  - `TestDwellIsWithinEachKindsRange` (pose/pure/tests.rs:78): ids `fromPath(fmt.Sprintf("/p/dwell%d.jsonl", i))`, i < 256, `dwellMS` in [lo, hi): Couch, MeetingSofa, MeetingChair [20000, 40000); Pantry [10000, 18000); PhoneBooth, StandingDesk [8000, 30000); VendingMachine, Printer [4000, 8000); Island [9000, 18000); SnackShelf [5000, 10000).
  - `TestDwellVariesAcrossAgents` (:101): at least 16 distinct Couch dwells over i < 64.
  - `TestTheSeatedDwellAndTheCycleEstimateAgree` (:109): i < 128: `seatedDwellMS` in [15000, 30000) and `estWanderCycleMS == seated + 2*3500 + 18000`.
  - `TestTheDwellsArePinned` (notes §2 computed pins): `seatedDwellMS(agent.ID(0)) == 27535`, `dwellMS(CouchWaypoint, agent.ID(0)) == 24112`, `dwellMS(PantryWaypoint, agent.ID(0)) == 14112`, `estWanderCycleMS(agent.ID(0)) == 52535`, `seatedDwellMS(agent.ID(42)) == 20413`, `dwellMS(CouchWaypoint, agent.ID(42)) == 38107`.
  - `TestTheStaleResumeGapVariesAcrossAgents` (:145): i < 10: at least 3 distinct, each in [7000, 13000); `staleResumeGapMS(agent.ID(0x30000)) == 7003`.
  - `TestTheAimlessSeed`: `aimlessWanderSeed(agent.ID(5), 0) == 5`, `(agent.ID(5), 1) == 5 ^ phi3Gamma`.
  - `TestThePantryWalkDestinationIsWalkable` (:46): on l120, the first `fromPath(fmt.Sprintf("/p/pw%d.jsonl", i))`, i < 8000, with a cycle n < 300 where it takes a trip, is not aimless, and `waypointIndexForCycle(id, n, len)` is the pantry's index: `resolveWanderTarget(id, n, l120, desk 0, nil).dest` is walkable.
  - `TestTheWaypointChoiceChangesAcrossCycles` (:164): `fromPath("/p/a.jsonl")`, cycles 0..49 that take a trip: at least 2 distinct `dest.X`.
  - `TestTheAimlessFallbackScansTheMidline` (:186): l120 copied, its mask every pixel blocked but a 12×12 pocket centered at `(Corridor.X + Corridor.W - 6, Corridor.Y + Corridor.H/2)` (four `MarkBlocked` rects around it on `layout.NewMaskBuilder(BufW, BufH, Walkable.Routed())`), `Reachable = layout.ReachFromMask(mask, pocket center)`: for seed 0..15 the pick is walkable, reached, and the same when asked again.
  - `TestABlockedFloorAmblesToTheDeskAnchor` (:225): every pixel blocked, `Reachable` from `DoorThreshold`: seed 0..7 give `layout.DeskWalkAnchorFacing(desk0.At, desk0.Facing, Inner)`.
  - `TestABoxedInWaypointAmblesInstead` (walk/tests.rs:824): l120 sealed (every pixel blocked, reach from (0,0)); the first `fromPath(fmt.Sprintf("/p/boxed_%d.jsonl", i))`, i < 2000, with `takesTrip(id, 0) && !isAimlessCycle(id, 0)`: `resolveWanderTarget(...).named == false`.
  - `TestANamedTargetHasASeatExactlyWhenItIsSatOn` (walk/tests.rs:855): l240, ids `"/p/seatpin_%d.jsonl"`, i < 5000, trip and not aimless on cycle 0: a named target's `seat != nil` equals `layout.Def(kind.Kind()).OccupiesPos`; the sweep sees both.
  - `TestAClaimedSeatSendsTheAgentToTheNextSeat` (walk/tests.rs:954): l240; the first `"/p/probe_%d.jsonl"` (i < 5000) whose cycle-0 target is a MeetingSofa or MeetingChair with a next waypoint of the same room; with that index claimed: still named, another index, same `RoomID`, a meeting kind.
  - `TestEveryAimlessDestinationIsRoutableFromItsDesk` (pathfind/tests.rs:252): sizes (96,70), (120,96), (160,120), (192,158), (240,160), floors 0..9 with `layout.FloorSeed(floor)` and no desk cap, skipping a size that does not lay out; desks first and last; agents `agent.FromParts("probe", fmt.Sprintf("agent-%d", a))`, a < 32, cycles 0..7; skipping a pick equal to the desk's anchor: `route.FindPath(s.Walkable, nil, origin, dest, dest)` found for both desks' `deskLegEndpoint` origins (each origin and dest pair routed once).
- [ ] **Step 2: Run `go test ./internal/scene/walk/ -run 'Personality|TakesTrip|WaypointIndex|Dwell|Stale|AimlessSeed|Pantry|WaypointChoice|Aimless|BoxedIn|NamedTarget|ClaimedSeat|Routable'`.** Expected: FAIL (undefined: personalityFor).
- [ ] **Step 3: Implement `target.go`** from notes §2-§3, keeping the low 16 bits as notes §14 says (`int(uint16(x))` before each `%`).
- [ ] **Step 4: Run `go test -race ./internal/scene/walk/`.** Expected: PASS, part A's tests included.
- [ ] **Step 5: Gate and commit** `feat: where an idle agent wanders to, ported from the reference`.

### Task 2: The wander cycle

**Files:**
- Create: `internal/scene/walk/wander.go`
- Modify: `internal/scene/walk/leg.go` (`routedProfile`), `internal/scene/walk/floor.go` (`state.wander`)
- Test: `internal/scene/walk/wander_test.go`

**Interfaces:**
- Consumes: Task 1; part A's `planner`, `legPlan`, `settle`, `deskLegEndpoint`, `elapsedMS`, `physics.WalkProgress`, `physics.WalkArrived`.
- Produces (package `walk`, unexported):
  - `func (p planner) routedProfile(m *layout.Mask, id agent.ID, leg legPlan) physics.Profile` (untimed); `snapshotLegProfile` becomes `p.timed(p.routedProfile(...))`.
  - `type phase uint8` with `phaseSeated`, `phaseOut`, `phaseThere`, `phaseBack` (walk/mod.rs:23-35).
  - `type wanderState struct { cycle uint64; phase phase; profile physics.Profile; phaseStartedAt time.Time; target target; lastAdvancedAt time.Time }`: `profile` is the way out's in `phaseOut`, the way back's (untimed) in `phaseThere`, the way back's (timed) in `phaseBack`. The zero value is the reference's default.
  - `state` gains `wander wanderState`.
  - `type wanderFrame struct { phase phase; progress physics.LegProgress; target target }`
  - `func (p planner) backProfile(s *layout.Scene, id agent.ID, desk layout.HomeDesk, t target) physics.Profile` (walk/mod.rs:588-607)
  - `func (f *Floor) spotClaims(exclude agent.ID) spotClaims` (walk/mod.rs:475-488)
  - `func (f *Floor) advanceWander(sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner) wanderFrame`, by notes §4 with one change (design Decision 3): fresh is `wander.phaseStartedAt.IsZero()` or `phaseStartedAt + 1 ms <= sl.StateStartedAt`; stale is `!lastAdvancedAt.IsZero()` and `now - lastAdvancedAt` (whole ms, positive only) above `staleResumeGapMS`. Claims are taken before the agent's own state is touched.

- [ ] **Step 1: Write the failing tests** (walk/tests.rs, notes §12). Helpers: `idleSlot(path string, started time.Time)` is `fromPath(path)`, Idle, desk {0,0}, `StateStartedAt = started`, `CreatedAt`/`LastEventAt = started - 90s` (walk/tests.rs:109-122); `tripAgent(prefix)` is the first `fromPath(fmt.Sprintf("/p/%s_%d.jsonl", prefix, i))`, i < 500, with `takesTrip(id, 0)` (:128-133); a `wanderRig` holding a `Floor` laid on l120 (one `Step` of an empty scene), the slot and a motion, whose `advance(now)` calls `f.advanceWander(sl, now, l120, l120.HomeDesks[0], planner{f.router, motion})` and whose `untilLeaves(now, from phase, timeoutMS)` advances by 1000 ms (`POLL_STEP_MS`, :157) until the phase is not `from`, failing past the timeout; routers `stub()` (straight), a recording one, and `fixedLen{n}` returning `[from, from+(n/20, 0), from+(n/10, 0)]` (:86-103).
  - `TestAFreshWanderIsSeatedAndNeverAdvanced` (:7): `state{}.wander`: cycle 0, `phaseSeated`, zero instants, target not named.
  - `TestAFreshIdleAgentStartsSeated` (:242): `idleSlot("/p/a.jsonl", t0)` advanced at t0: `phaseSeated`, cycle 0.
  - `TestATripCycleWalksOut` (:259): `tripAgent("trip")`, straight: within 60 s, `phaseOut`.
  - `TestANonTripCycleStaysSeated` (:281): the first `"/p/stay_%d.jsonl"` with `!takesTrip(id, 0)`: every 1000 ms to `t0 + seatedDwellMS + 1000`, `phaseSeated`.
  - `TestAWalkOutArrivesAtTheWaypoint` (:309), `TestTheDwellEndsInTheWalkBack` (:342), `TestTheWalkBackSitsDownAndCountsTheCycle` (:376): prefixes `"wp"`, `"dwell"`, `"cyc"`, `fixedLen{200}`: seated → out (60 s) → there (20 s) → back (60 s) → seated (20 s), and then cycle 1.
  - `TestTheDwellIsIndependentOfThePathLength` (:408): `tripAgent("dwell2")`, `fixedLen{150}` and `fixedLen{800}`: the polled time in `phaseThere` differs by at most 1000 ms.
  - `TestTheArrivalPauseHoldsTheWalkOut` (:516): `tripAgent("pause")`, `fixedLen{200}`: advanced at `phaseStartedAt + DurationMS + PauseMS/2` of the way out, still `phaseOut`.
  - `TestARepeatAtTheSameNowChangesNothing` (:561): `tripAgent("idem")`: advancing again at the instant it walked out keeps phase and cycle.
  - `TestTheBootstrapFastForwardsTheCycle` (:593): `idleSlot("/p/bootstrap.jsonl", t0 - 10*estWanderCycleMS)`: cycle 10.
  - `TestAStaleResumeResyncsWithoutReplay` (:614): `tripAgent("stale")` out at t1; `20*est > staleResumeGapMS`; one advance at `t1 + 20*est`: `phaseSeated`, cycle at least 18.
  - `TestALongDwellNeverTripsTheStaleResume` (:653): `tripAgent("longdwell")`, `fixedLen{200}`, there at t2: advanced every `paintFrame` until `phaseStartedAt + dwell - 2000 ms`: never `phaseSeated`, still `phaseThere`.
  - `TestTheWalkOutAimsAtTheJitteredGoal` (:711): the first `"/p/jout_%d.jsonl"`, i < 2000, taking a trip on cycle 0 with `jitterAim(id, (50,50)) != (50,50)`; recording router: once out, its last call is `(_, target.dest, jitterAim(id, target.dest))`.
  - `TestTheBackProfileAimsAtTheJitteredDeskGoal` (:740): `"/p/jback_%d.jsonl"`; `backProfile(l120, id, desk0, target{dest: (40,60)})` makes exactly one call, `((40,60), approach, jitterAim(id, approach))` with `approach` from `deskLegEndpoint(desk0, l120)`.
  - `TestThePantryDestIsTheHomeDesksApproachPoint` (:771): the first `"/p/mirror_%d.jsonl"`, i < 8000, with a trip on cycle 0, not aimless, at the pantry's index; out within 120 s: named, `PantryWaypoint`, seat nil, `dest == l120.ApproachPoint(layout.Pantry, wp.Pos, desk0.At, wp.Facing)`.
  - `TestSpotClaimsHoldOnlyOthersExclusiveSpots` (:908): `fromPath("/p/claims-me.jsonl")`, `-sitter`, `-caller`, `-stander`, each `phaseThere` at waypoints 3 MeetingChair, 9 PhoneBooth, 7 Printer, and 5 Couch for me: `f.spotClaims(me)` holds 3 and 9, not 7, not 5.
  - `TestSpotClaimsIgnoreASeatedAgentsStaleTarget` (:936): `-resumed` at 3 MeetingChair but `phaseSeated`: 3 not held.
  - `TestAZeroStateStartIsFresh` (design Decision 3): `StateStartedAt` zero, advanced at t0 then t0+1s: `phaseSeated` both times, `phaseStartedAt == t0`.
  - `TestUnderStillNoTripSetsOff` (anim.rs:86-89; walk/mod.rs:335-342): `tripAgent("still")` under `clock.Still`, every 1000 ms for 60 s: `phaseSeated` throughout and cycle at least 1.
  - `TestAFloorWithoutWaypointsKeepsEveryoneSeated`: l120 copied with `Waypoints = nil`, `tripAgent("nowp")`: at `t0 + seatedDwellMS + 1000`, `phaseSeated` and cycle 1.
  - `TestABackwardClockHoldsTheWander` (Review Focus 5): out at t1, advanced at t1-5s: the phase, profile and `phaseStartedAt` unchanged, `lastAdvancedAt` still t1.
- [ ] **Step 2: Run `go test ./internal/scene/walk/ -run 'Wander|Trip|Seated|WalkOut|Dwell|WalkBack|Pause|Repeat|Bootstrap|Stale|Jitter|Back|PantryDest|SpotClaims|ZeroState|Still|Without|Backward'`.** Expected: FAIL (undefined: wanderState).
- [ ] **Step 3: Implement `wander.go` and `routedProfile`** from notes §4.
- [ ] **Step 4: Run `go test -race ./internal/scene/walk/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the idle wander's cycle, ported from the reference`.

### Task 3: Wandering poses

**Files:**
- Modify: `internal/scene/walk/floor.go` (`Pose`), `internal/scene/walk/pose.go` (`derive`, `routedPose`, `legPose.coffee`, `routeWalkingPose`)
- Test: `internal/scene/walk/away_test.go`, `internal/scene/walk/entry_test.go` (the `topLeft` oracle grows into `oracle`)

**Interfaces:**
- Consumes: Task 2's `advanceWander`; part A's `routeWalkingPose`, `exitPose`, `entryPose`, `takeCancelledWalkout`.
- Produces:
  - `type Rest uint8` with `AtDesk` (the zero), `AtWaypoint`, `AtSpot`.
  - `type Pose struct { Walking bool; Segment physics.Segment; Coffee bool; Rest Rest; Waypoint int; Spot layout.Point }`: walking on `Segment`, carrying a coffee when `Coffee`; else resting at its desk, at waypoint `Waypoint` (index into the layout's `Waypoints`), or standing at `Spot`. The zero Pose is seated at its desk; `Pose` stays comparable.
  - unexported `func (f *Floor) routedPose(sl *agent.Slot, now time.Time, s *layout.Scene, p planner) (Pose, *layout.Point, bool)` (pose/mod.rs:254-260): the pose, where it is drawn (nil forgets the history), false for no pose (the history untouched). `derive` sets or deletes the history from it.
  - The Idle arm (notes §5): after the exit, cancelled walkout and entry, an Idle agent's `advanceWander` frame: `phaseOut` walks `deskLegEndpoint`'s approach → `target.dest` with `settle{start: chair, end: target.seat}`; `phaseThere` is `Pose{Rest: AtWaypoint, Waypoint: target.waypoint}` when named, else `Pose{Rest: AtSpot, Spot: target.dest}`, drawn at `target.seat` if set, else `target.dest`; `phaseBack` walks `target.dest` → approach with `settle{start: target.seat, end: chair}` and `coffee = target.carriesCoffee()`; `phaseSeated` is `Pose{}`. Running and RequiresAction are `Pose{}` (Task 4 adds the snap-back).
  - `legPose` gains `coffee bool`, which `routeWalkingPose` puts on the Pose. `routeWalkingPose` builds the path in one allocation with room for both settles (part A's parked double copy).
  - Until Task 5, `figure` draws any resting pose at the desk.

- [ ] **Step 1: Write the failing tests** (notes §12). `oracle(s, desk, p)` is sim/anchors.rs:150-178's frame top-left for an 8×12 frame fitted into `Inner`: walking `At() - (4,12)`; at the desk the chair `- (4,12)`; at a waypoint, `stand := s.StandPoint(kind, pos, desk.At, facing)` less `(4,7)` for Couch, MeetingSofa and MeetingChair, else less `(4,12)`; at a spot `Spot - (4,12)`; each axis floored at 0 before the fit. `maxStep` is the largest Chebyshev distance between consecutive oracle points, `maxFrameStepPx = 20` (pose/tests.rs:920). `tripper(t)` is the first `fromPath(fmt.Sprintf("/tripper/%d.jsonl", i))`, i < 1000, taking a trip on cycle 0, Idle from t, arrived and created `t - 120s`, desk {0,0} (pose/tests.rs:2265-2276); `old(id, t)` is the same id Idle with `StateStartedAt = ArrivedAt = t - 120s` (pose/tests.rs `entry_slot(old)`).
  - `TestOnlyAWalkingFrameRecordsATripsRoute` (pose/tests.rs:2288): `tripper(t0)`, stub, 3000 frames of `paintFrame`: `state.path != nil` exactly on walking frames; it walked, then stopped.
  - `TestAtAWaypointTheHistoryIsWhereItIsDrawn` (pose/mod.rs:443-449): on l240, three agents found by `resolveWanderTarget(id, 0, l240, desk0, nil)` over `"/hist/%d.jsonl"` with `takesTrip(id, 0)`: one named with a seat, one named without, one aimless (`isAimlessCycle(id, 0)`); each alone on its floor, built as `tripper(t0)` builds its agent, stepped every 250 ms up to 120 s until its pose rests away from the desk: the history is `*target.seat`, `target.dest`, and `Pose.Spot` respectively.
  - `TestARepeatStepAtTheSameNowChangesNoWander` (:298): `"/idem/%d.jsonl"` trip agent, `old(id, t0)`, `route.NewAStar()`, 200 frames, each stepped four times at its instant: equal poses and history.
  - `TestWanderLegsApproachTheDeskFromAnAllowedSide` (:1074): the first l120 desk with an approach cell, `"/deskleg/%d.jsonl"` (i < 3000) trip agent `old` at that desk, A*, 6000 frames: a route starting at the chair has `path[1] == approach`; one ending at it has `path[len-2] == approach`; both seen.
  - `TestAFloorResumedAfterAGapDoesNotReplay` (:1284): `"/floor/%d.jsonl"` trip agent `old`, A*, frames 0..59 stepped, 60..999 skipped, 1000..1119 stepped: `maxStep` over the last run at most 20.
  - `TestAnExitWhileWanderingWalksOutFromWhereItIs` (:1331, Review Focus 1): `layout.Compute(layout.Full(160, 120), new(4), 0)`, `"/exitw/%d.jsonl"` trip agent `old`, A*: up to 3000 frames until the oracle is more than 20 px (Chebyshev) from the seated one; `ExitingAt` that frame's instant: the next frame is within 20 px of the last, then up to 198 frames step at most 20 until it has no pose.
  - `TestWanderIsContinuousAcrossLayoutsAndAgents` (:1796): geometries (120,96,0), (120,96,7), (160,100,3), (96,80,11), (200,120,5), 16 desks, skipping those with no desk or no waypoint; up to 4 desks each with `"/geo/%dx%d-%d/%d.jsonl"` `old` at desk k: 600 frames, `maxStep` at most 20.
  - `TestAnExitAfterAnInstantWalkBackStartsAtTheDesk` (:2315): `tripper(t0)`, stub: out under Full; seated again under Still; under Full one frame later with `ExitingAt` that instant: `exit.from` is the chair.
  - `TestAWanderUnderWayWhenStillComesOnFinishes` (:2358): out under Full; under Still the next frame still walks; the first frame not walking rests away from the desk; none walks after; the last of 3000 is `Pose{}`.
  - `TestAWalkBackIsTimedAsItSetsOff` (:2395): out under Full, resting away under Still, then Full: the first frame not resting away walks.
  - `TestFullAfterStillReplaysNoOverdueWander` (:2432): `back` the first frame (of 6000) walking back under Full; for Still over frames `[back - 15, back + 180)` and over `[0, frames in 10*seatedDwellMS)`, a fresh floor run from frame 0 to 30 frames past the stretch changes phase at most once in those 30.
  - `TestUnderCalmAWanderKeepsFullsPace` (anim.rs:82-85): `tripper(t0)` on two floors, Full and Calm, 3000 frames: equal poses each frame.
  - `TestASubagentWandersLikeAnyone` (design Decision 1): `tripper(t0)` with `ParentID` set: within 3000 frames it walks.
  - `TestNoTwoAgentsEverShareAnExclusiveSpot` (pixel_painter/tests.rs:4511, Review Focus 4): `layout.Compute(layout.Full(192, 160), new(layout.ClassicOfficeDesks), 0)`, 16 Idle agents `fromPath(fmt.Sprintf("/p/seat%d.jsonl", i))` at desk i, started and arrived `t0 - (5 + (i*11)%80) s`, A*, 3600 steps of 250 ms: no exclusive waypoint holds two `AtWaypoint` poses in one step; more than 100 exclusive visits.
  - `TestOneMeetingSofaSeatsThree` (:4753): the same floor; the three MeetingSofa waypoints sharing the first one's `Pos.Y` and `RoomID`, all exclusive; agents `"/p/sofa%d.jsonl"`, same starts; at most 60000 steps of 250 ms, stopping when three sit there at once: the peak is 3.
- [ ] **Step 2: Run `go test ./internal/scene/walk/`.** Expected: FAIL (`Rest` undefined).
- [ ] **Step 3: Implement** the `Pose` fields, `routedPose`, the Idle arm and the one-copy path.
- [ ] **Step 4: Run `go test -race ./internal/scene/...`.** Expected: PASS, part A's walk and engine tests and `internal/refimg` included. If `TestOneMeetingSofaSeatsThree` takes over 20 s under `-race`, report its time.
- [ ] **Step 5: Gate and commit** `feat: idle agents walk out, rest away and walk back`.

### Task 4: The snap-back

**Files:**
- Create: `internal/scene/walk/snapback.go`
- Modify: `internal/scene/walk/floor.go` (`state.snapBack`), `internal/scene/walk/pose.go` (the non-idle arm)
- Test: `internal/scene/walk/snapback_test.go`

**Interfaces:**
- Consumes: Task 3's `routedPose`, `routeWalkingPose`; part A's `deskLegEndpoint`, `snapshotLegProfile`.
- Produces (package `walk`, unexported):
  - `const snapBackMS = 900`, `const snapBackMinDist = 8` (pose/mod.rs:129, 132)
  - `state` gains `snapBack *leg`.
  - `func (f *Floor) snapBack(sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner) (Pose, layout.Point, bool)`: walking (pose, where drawn, true) or not (false), by notes §6; armed when `snapBack.startedAt.Equal(sl.StateStartedAt)`.
  - In `routedPose`, a Running or RequiresAction agent first releases its claim (`wander.target.named = false`, pose/mod.rs:473-477), then walks `snapBack`'s pose when it has one, else `Pose{}`.

- [ ] **Step 1: Write the failing tests** (pose/tests.rs, notes §12). `workingAt(started, arrived)` is part A's `runningSlot(arrived)` with `StateStartedAt = started`; `laid(t, s, r)` is a `Floor` with router r after one `Step` of an empty scene on s, so a test can set `f.history[snapID]` before stepping; `now0 = t0`.
  - `TestASnapBackFromASeatStartsAtTheSeat` (:110): l120, seat `desk0.At + (50,30)`, approach `desk0.At + (56,30)`; `f.walks[snapID]` holds a wander `phaseThere` with profile `physics.WalkProfile(100, physics.WanderBack, snapID)`, both instants t0, target named Couch at waypoint 0, dest approach, seat that seat; `entrySlot(t0-60s)` stepped at t0 rests `AtWaypoint`; `workingAt(t0, t0-60s)` stepped at t0+50ms walks with `Segment.From() == seat`.
  - `TestTheSnapBackOriginIsFrozen` (:163): `workingAt(now0, now0-60s)`, history `desk0.At + (50,30)`, 8 frames of `paintFrame`: each walks with `Segment.From()` that point.
  - `TestASeatedDrawForgetsTheWaypoint` (:204): history `desk0.At + (16,12)`; `workingAt(t0+1s, t0-60s)` at `t0+1s+900ms+paintFrame` is `Pose{}`; then RequiresAction with `StateStartedAt` 1 s later, at that instant: not walking. Then an Idle slot (`StateStartedAt` t0+1s) with the same history at t0+2s is `Pose{}`; with `ExitingAt` 1 s later, at that instant: not walking from `desk0.At + (16,12)`.
  - `TestARepeatStepAtTheSameNowChangesNoSnapBack` (:254): history `desk0.At + (16,12)`, 60 frames each stepped four times: equal poses and history; some frame is `Pose{}`.
  - `TestALongSnapBackWalksPastItsWindow` (:330): history `desk0.At + (50,30)`, 90 frames: walking past 900 ms, then `Pose{}`.
  - `TestASnapBackComesInByTheApproachCell` (:369): the first l120 desk with an approach cell, id `fromPath("/snapapproach/slot.jsonl")`, history `chair + (40,25)`: walking; `path[len-1] == chair`, `path[len-2] == approach`.
  - `TestNoSnapBackFromBesideTheChair` (:415): history `(chair.X, chair.Y-3)`: `Pose{}`.
  - `TestNoSnapBackPastItsWindow` (:437): `workingAt(now0-1800ms, now0-60s)`, history far: `Pose{}`.
  - `TestNoSnapBackWithoutHistory` (:459): `Pose{}`.
  - `TestTheSnapBackIsEased` (:574): history `desk0.At + (20,18)`; `snapBack.profile.DurationMS > 0`; the history set to that point again and stepped at `now0 + DurationMS/4`: walking, `Segment.Traveled() < physics.OnRoute(path, physics.LegOf(D/4, D)).Traveled()`.
  - `TestTheSnapBackRearmsOnANewChange` (:630): armed with `startedAt == t0`; then `StateStartedAt = t0+400ms`, history `desk0.At + (40,25)`, stepped at t0+400ms: `startedAt == t0+400ms`.
  - `TestTheSnapBackMeasuresTheRoutedLeg` (:1889): stub `[prev, prev+(0,40), approach]` with `prev = desk0.At + (50,30)`: `snapBack.profile.PathLenOctile == physics.OctilePathLen(detour) + settleLen(approach, &chair)`, more than the straight one.
  - `TestUnderStillASnapBackIsInstant` (notes §1): as `TestALongSnapBackWalksPastItsWindow` under Still: the first frame is `Pose{}`.
  - `TestAWanderInterruptedByWorkDoesNotTeleport` (:1211): `"/intr/%d.jsonl"` trip agent `old`, A*, up to 1500 frames until the oracle is more than 30 px from the seated one; Running with `StateStartedAt` that frame's instant: the next 45 frames step at most 20.
  - `TestAWorkingAgentReleasesItsSeat` (pixel_painter/tests.rs:4655): the 192×160 floor, `fromPath("/p/claim-release.jsonl")` Idle from t0 and arrived t0, steps of 250 ms (up to 2000) until it rests at a waypoint whose kind `OccupiesPos`: the target names it; Running from the next step: `target.named == false`.
- [ ] **Step 2: Run `go test ./internal/scene/walk/ -run 'SnapBack|Seated|Interrupted|Releases'`.** Expected: FAIL.
- [ ] **Step 3: Implement `snapback.go`** and the non-idle arm, in the reference's order: release the claim, then arm or walk the snap-back.
- [ ] **Step 4: Run `go test -race ./internal/scene/...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: an agent away from its desk hurries back when work calls`.

### Task 5: Figures away from their desks

**Files:**
- Create: `internal/scene/figure/seat.go`, `internal/scene/figure/away.go`
- Modify: `internal/scene/figure/walker.go` (`walker`, `walkerView`; `deskSeatAt` gives way to `settleSeat`), `internal/scene/figure/place.go` (`Place`, `Placement` docs), `internal/scene/figure/desk.go` (`lit`)
- Test: `internal/scene/figure/away_test.go`, `internal/scene/figure/seat_test.go`, `internal/scene/figure/walker_test.go`

**Interfaces:**
- Consumes: Task 3's `walk.Pose`, `walk.AtDesk`, `walk.AtWaypoint`, `walk.AtSpot`; `layout.Scene.StandPoint`, `layout.SeatedFootCell`, `layout.SeatedSortRow`, `layout.SeatRenderYOff`, `layout.WalkingYOff`, `layout.CharacterSpriteW`; part A's `SpriteFor`, `keepInside`, `breath`, `capOn`, `WalkFrame`, `PlantedFoot`.
- Produces (package `figure`):
  - unexported seat model (notes §7): `type seat struct{ desk bool; kind layout.WaypointKind; pos layout.Point; facing art.Facing }`; `func waypointSeat(kind layout.WaypointKind, pos layout.Point, facing art.Facing) seat`; `func deskSeat(d layout.HomeDesk, inner layout.Bounds) seat`; methods `seatedFurniture() bool`, `spriteFor(base art.Piece) (art.Piece, bool)` (piece, mirrored), `settleWalk() (bool, bool)` (from behind, mirrored), `sortRow() int`, `renderTopLeft() layout.Point`.
  - `func settleSeat(scene *layout.Scene, cell layout.Point) (seat, bool)` (seat.rs:253-268): waypoints first, then desks.
  - `const stepAsideDX = layout.CharacterSpriteW + 1`; `func rankOffsetX(kind layout.WaypointKind, rank int) int` (anchors.rs:109-131).
  - unexported `func dweller(in *Input, s *agent.Slot, desk, waypoint, rank int) Placement` and `func ambler(in *Input, s *agent.Slot, desk int, spot layout.Point) Placement` (sim/mod.rs:1003-1071): a dweller's top-left is its seat's `renderTopLeft()` moved `rankOffsetX` along x, floored at 0; both fitted with `keepInside`, badge `(fitted.X + w/2, fitted.Y)`, breath after the fit, no glow, effects: the cap alone.
  - `walker(in *Input, s *agent.Slot, index int, seg physics.Segment, coffee bool) Placement`: settling views from `settleSeat`; `WalkingBack` going away, else `WalkingCoffee` when `coffee`, else `Walking` (sim/mod.rs:1102-1110).
  - `Place`: a resting `walk.AtWaypoint` pose is a dweller (rank: how many earlier agents in id order rest at that waypoint; none drawn when the index is past `Waypoints`), `walk.AtSpot` an ambler, `walk.AtDesk` the seat as today; a walker carries coffee when `pose.Coffee`. `Placement.Desk` is the agent's home desk whatever its pose.
  - `type Visit struct { ID agent.ID; Waypoint int }`; `func Visits(in *Input) []Visit`: every agent drawn resting at a waypoint, in id order.
  - `Desks`: a screen lights only for an occupant whose pose is at its desk (`!Walking && Rest == walk.AtDesk`).

- [ ] **Step 1: Write the failing tests** (pixel_painter/tests.rs, notes §12). Helpers as `place_test.go`'s, the bundled pack; `l192 = layout.Compute(layout.Full(192, 160), new(layout.ClassicOfficeDesks), 0)`, `l158 = ... Full(192, 158) ...`.
  - `TestASeatsViewMapsFacingToSpriteAndFlip` (:328): at (40,30), base `art.Seated`: Couch North `(BackCouch, false)`; MeetingSofa North `(BackCouch, false)`, South `(Seated, false)`; MeetingChair East `(SideSeated, false)`, West `(SideSeated, true)`; Island East `(Standing, true)`, West `(Standing, false)`; Pantry `(HoldingCoffee, false)`; Printer `(Standing, false)`.
  - `TestASeatedFootCellSettlesOnTheRenderTopLeft` (:1320): pos (40,30), (100,60), (6,8): for Couch, MeetingSofa, MeetingChair, `walkerTopLeft(SeatedFootCell(kind, pos)) == waypointSeat(kind, pos, art.South).renderTopLeft()`; for Desk, `walkerTopLeft(SeatedFootCell(Desk, pos)) == seatTopLeft(DeskWalkAnchorFacing(pos, art.South, Inner))`; Pantry and VendingMachine have none.
  - `TestTheSettleViewMatchesTheSeatedViewForEverySeat` (:1370): on l158 a North-facing Couch or MeetingSofa exists; for each waypoint with a foot cell: `settleSeat(foot) == waypointSeat(kind, pos, facing)`; the kind is Couch, MeetingSofa, MeetingChair or Island; `spriteFor(Seated)` is `BackCouch` exactly when `settleWalk` is from behind; where `foot != pos`, `settleSeat(pos)` is false.
  - `TestAnIslandSettleSortsBehindTheCounter` (:1432): `Full(240, 160)` with 16 desks, seeds 0..4 holding an island (at least one): each Island waypoint's `settleSeat(pos).sortRow() == pos.Y`, below the kitchen island fixture's `SortRow`.
  - `TestTheSettleSeatRecognizesTheHomeDesk` (:1477): l158 desk 0's chair gives `deskSeat(desk0, Inner)`, `sortRow() == chair.Y`. The existing desk settle-view test keeps its east/west skip with a comment: desks face only north or south (`DeskWalkAnchorFacing`).
  - `TestTheRankOffsetTable` (:2116): Couch rank 0 → 0; Pantry 0 → 0, 1 → 9, 2 → -9, 5 → 0.
  - `TestNoExclusiveKindStepsAside` (:2131): every exclusive kind of `layout.WaypointKinds` gives 0 for ranks 0..3, PhoneBooth among them; some shareable kind steps aside at rank 1.
  - `TestADwellerIsDrawnOnItsSeat` (:4849, :4943): for each waypoint i of l192, an Idle lead at desk 0 with `Pose{Rest: walk.AtWaypoint, Waypoint: i}`: `st := waypointSeat(kind, l192.StandPoint(kind, pos, desk0.At, facing), facing)`; `Piece, Flip == st.spriteFor(art.Seated)`; `renderTopLeft()` is `stand - (4,7)` for Couch, MeetingSofa, MeetingChair, else `stand - (4,12)`; `LabelAnchor == (fitted.X + w/2, fitted.Y)` with `fitted = keepInside(renderTopLeft(), w, h, Inner)`; `TopLeft == (fitted.X, max(fitted.Y - breath(id, beat), 0))`; `SortRow == st.sortRow()`; `Glow == nil`; no effects; a subagent's are `[SubagentCap]`.
  - `TestAShareableSpotStepsAside`: three agents resting at the pantry waypoint: in id order their `TopLeft.X` are `keepInside(renderTopLeft() + (rankOffsetX(Pantry, r), 0), ...)`.X for r 0, 1, 2; two resting at one couch seat share an X.
  - `TestAnAmblerStandsWhereItAmbled` (sim/mod.rs:1047-1071): spot p the corridor's center: `Standing`, frame 0, unflipped, `SortRow == max(p.Y-12, 0) + 12`, `LabelAnchor == (fitted.X + 4, fitted.Y)` with `fitted = keepInside((p.X-4, p.Y-12), 8, 12, Inner)`, no effects.
  - `TestAWalkerCarriesItsCoffee` (sim/mod.rs:1102-1110): east on the corridor with `Coffee: true`: `WalkingCoffee`, `Frame == WalkFrame(Traveled, WalkingCoffee's art)`; north 20 rows with coffee: `WalkingBack`; east without: `Walking`.
  - `TestAWalkerSettlingOntoASeatTakesTheSeatsView` (sim/mod.rs:1094): onto l158's North couch or sofa foot cell from 10 px north: `WalkingBack`, unflipped, `SortRow == layout.SeatedSortRow(pos)`; onto a MeetingChair facing West: `Walking`, flipped, the same sort row rule; onto an Island facing East: flipped, `SortRow == pos.Y`; rising off each (from the foot cell): the same.
  - `TestVisitsAreWhoRestsAtAWaypoint`: poses at waypoint 2, at the desk, and at waypoint `len(Waypoints)`: `Visits == [{id, 2}]`, and `Place` draws the third nowhere.
  - `TestAScreenLightsOnlyForItsSeatedOccupant` (sim/mod.rs:381-391): a typist on a north-facing desk resting `AtWaypoint`: that desk's `Screen == nil`; `Pose{}`: lit.
  - `TestAFigureAwayIsKeptInsideTheInsets` (:5175): on `layout.Compute(layout.Full(120, 60), nil, 0)`, a dweller at every waypoint and an ambler at each corner of `Inner`: the box at `(LabelAnchor.X - w/2, LabelAnchor.Y)` of the frame's size lies inside `Inner`.
- [ ] **Step 2: Run `go test ./internal/scene/figure/`.** Expected: FAIL.
- [ ] **Step 3: Implement** `seat.go`, `away.go` and the changes above.
- [ ] **Step 4: Run `go test -race ./internal/scene/...`.** Expected: PASS, `internal/refimg` included.
- [ ] **Step 5: Gate and commit** `feat: figures on couches, at counters and out for a walk`.

### Task 6: Coffee cups and busy appliances

**Files:**
- Create: `internal/scene/figure/coffee.go`
- Modify: `internal/scene/figure/place.go` (`Input.Coffee`), `internal/scene/figure/walker.go` (a leaver's cup), `internal/scene/figure/desk.go` (`DeskProps.Cup`, `Steaming`), `internal/scene/paint/frame.go` (`Context.Busy`), `internal/scene/paint/fixtures.go` (`paintDesk`, `paintStation`, `applianceFrame`)
- Test: `internal/scene/figure/coffee_test.go`, `internal/scene/figure/desk_test.go`, `internal/scene/paint/fixtures_test.go`, `internal/scene/paint/figures_test.go`

**Interfaces:**
- Consumes: Task 5's `walker`, `Visit`; `art.DeskCup`, `art.Pack.DeskMark(facing, "cup")`, `art.Pack.DeskArtTop`; `paint.paintPapers`, `paintSteam`, `blitCentred`, `art.ApplianceOverrides`.
- Produces:
  - `figure`: `const steamWindow = 120 * time.Second` (floor/mod.rs:319); `type Coffee struct{…}`; `func NewCoffee() *Coffee`; `func (c *Coffee) Record(ids []agent.ID, now time.Time)`; `func (c *Coffee) Evict(agents *agent.Scene)` (nil drops all); `func (c *Coffee) Fetched(id agent.ID) (time.Time, bool)` (false on a nil `*Coffee`). Rules: notes §8.
  - `figure.Input.Coffee *Coffee`: each agent's cup; nil, nobody has one.
  - `func Carriers(in *Input) []agent.ID`: in id order, every agent drawn walking with `pose.Coffee`, and every leaver drawn walking with a cup (sim/mod.rs:1077-1084). `walker` draws a leaver with a cup as carrying.
  - `figure.DeskProps.Cup *Prop` (the `DeskCup` frame on the cup mark, foot `DeskArtTop + mark.Y + 1`, as `papers` stands the tower; nil with no cup or past the canvas's west or north edge) and `DeskProps.Steaming bool` (sim/mod.rs:787-818).
  - `paint.Context.Busy []bool`: by waypoint index, a station someone rests at this frame; nil for none. `func applianceFrame(s *art.Sprite, busy bool, beat clock.Beat) int` (pack/lookup.rs:207-219). `paintStation` blits `applianceFrame`'s frame for VendingMachine and Printer, recolored as today. `paintDesk` paints the cup (through `paintPapers`), then its steam at the cup's top-left when `Steaming`, then the papers (drawable.rs:433-494).

- [ ] **Step 1: Write the failing tests** (notes §12).
  - `TestARecordStampsOnlyNewCarriers` (floor/tests.rs:693): id `agent.FromParts("claude-code", "coffee-test")`: recorded at t0 → t0; at t0+60s → t0; `Evict` of an empty scene → none.
  - `TestASecondTripAfterTheSteamWindowRestamps` (:712): at t0+119s keeps t0; at t0+120s restamps.
  - `TestARecordKeepsItsStampOnABackwardClock` (:734): recorded at t0, again at t0-10s: t0.
  - `TestCarriersAreWhoWalksWithCoffee`: a walker with `Coffee` going north (drawn `WalkingBack`) and one going east: both listed; a seated agent with a cup: not.
  - `TestALeaverCarriesItsCupOut` (sim/mod.rs:1077-1084, Review Focus 1): a leaver walking east with a cup recorded: `WalkingCoffee`, listed in `Carriers`; without a cup: `Walking`, not listed.
  - `TestADeskShowsItsOccupantsCup` (sim/mod.rs:787-818): an occupant of a south desk whose cup was fetched 10 s before `Now`: `Cup.Piece == art.DeskCup`, `Cup.At == (desk.At.X + mark.X, DeskArtTop + mark.Y + 1 - h)`, `Steaming`; on a north desk `At.X == desk.At.X + mark.X + 1 - w` and `Mirrored`; fetched 120 s before: a cup, not steaming; fetched 5 s after `Now` (a clock set back): a cup, not steaming; a leaver's desk, or `Coffee` nil: no cup.
  - `TestOnlyASteamingCupSteams` (drawable.rs:675): a desk fixture painted with a cold cup at ms 0, 150, … 1650 always matches the same desk painted at ms 0; with a steaming cup some instant differs.
  - `TestApplianceFrame`: the bundled VendingMachine sprite, n frames of frame time ms: not busy → 0 at any beat; busy at beat ms 0 → 1, at `ms` → 2, at `(n-1)*ms` → 1; the 1-frame `Standing` sprite busy → 0.
  - `TestABusyLoopIsMostlyAwayFromRest` (:4321): VendingMachine and Printer of the bundled pack: fewer than half of frames 1.. equal frame 0.
  - `TestABusyApplianceAnimates` (:4353): each appliance station painted with `Busy` false at ms 0..5850 by 150 equals ms 0's; with `Busy` true some instant differs.
  - `TestAnOccupiedStationPlaysItsLoop` (:4430): on l192, `Context.Busy` true at the printer's waypoint only: the printer fixture's pixels at some instant differ from the idle ones, the vending machine's never.
  - Folded (part A's parked item): `TestTheDustIsAFaintCellUnderTheFeet`'s covered half picks the first opaque pixel on the dust's row of the frame it draws, and fails if that row has none.
- [ ] **Step 2: Run `go test ./internal/scene/figure/ ./internal/scene/paint/`.** Expected: FAIL.
- [ ] **Step 3: Implement** as the Interfaces say.
- [ ] **Step 4: Run `go test -race ./internal/scene/...`.** Expected: PASS, `internal/refimg` included.
- [ ] **Step 5: Gate and commit** `feat: a coffee on the desk, and appliances busy while used`.

### Task 7: Chitchat and its bubbles

**Files:**
- Create: `internal/scene/chitchat/chitchat.go`
- Modify: `internal/scene/text/span.go` (`Layer.Bubbles`, `Equal`, `Clone`), `internal/scene/text/badge.go` (`NewBubble`), `internal/tui/text.go` (`paintText`)
- Test: `internal/scene/chitchat/chitchat_test.go`, `internal/scene/text/badge_test.go`, `internal/scene/text/span_test.go`, `internal/tui/text_test.go`

**Interfaces:**
- Consumes: `layout.Waypoint`, `layout.WaypointKind`, `rng.Spread`, `rng.GoldenGamma`; `text.Badge`, `text.Run`, `text.Over`, `theme.UI.TooltipText`, `TooltipBg`.
- Produces:
  - package `chitchat` (notes §10): `const TurnMS = 1500`, `Turns = 4`, `TotalMS = Turns * TurnMS`; `var Lines = [...]string{…}` (the 49 lines, in the notes' order); `type Venue struct { Floor int; Room bool; ID int }` (a meeting room's id, else the venue's waypoint index); `type Visitor struct { Waypoint int; ID agent.ID; Room int; HasRoom bool }`; `type Bubble struct { Text string; Speaker agent.ID }`; `type Chat struct { Participants []agent.ID; StartedAt time.Time; … }`; `func NewChat(ids []agent.ID, now time.Time) *Chat`; `func (c *Chat) SetParticipants(ids []agent.ID)`; `func (c *Chat) Expired(now time.Time) bool`; `func (c *Chat) Bubble(now time.Time) (Bubble, bool)`; `func Supports(kind layout.WaypointKind) bool`; `func VenueWaypoint(kind layout.WaypointKind, wp int, waypoints []layout.Waypoint) int`; `func Update(chats map[Venue]*Chat, floor int, visitors []Visitor, now time.Time) []Bubble`. The seed's epoch ms is `max(now.UnixMilli(), 0)`, so the package needs no `clock`.
  - package `text`: `const bubbleLift = 2 * layout.CellRows`; `func NewBubble(b *Badge, line string, th *theme.Theme) Run`: `At = (b.At.X, max(b.At.Y - bubbleLift, 0))`, `Align: Over`, one span `{Text: line, Ink: th.UI.TooltipText}`, `Plate: &th.UI.TooltipBg`. `Layer.Bubbles []Run`, compared by `Equal` and deep-copied by `Clone` as `Signs` are; the Layer's doc order: badges, bubbles, signs.
  - `tui.paintText` writes the badges, then the bubbles (`runLine`, at their align), then the signs.

- [ ] **Step 1: Write the failing tests** (chitchat.rs:318-591; `aid(s) = agent.FromParts("claude-code", s)`, `base = time.Unix(1_700_000_000, 0)`, `vis(wp, path, room)`).
  - `TestBubblesComeInADeterministicVenueOrder` (:318): visitors (9,"/i"), (9,"/j"), (1,"/a"), (1,"/b"), (5,"/e"), (5,"/f"), no rooms; 32 rounds each on a fresh map: the speakers' waypoints are `[1, 5, 9]`.
  - `TestAChatExpiresAfterItsTotal` (:345) at +7000 ms; `TestAChatIsNotExpiredBeforeItsTotal` (:352) at +3000 ms.
  - `TestTwoParticipantsAlternate` (:359): speakers at 0, 1500, 3000 ms are `Participants[0]`, `[1]`, `[0]`.
  - `TestThreeParticipantsWrap` (:381): "/x", "/y", "/z": turns 0..3 → `[0]`, `[1]`, `[2]`, `[0]`.
  - `TestNobodyPresentSaysNothing` (:397); `TestNoBubbleAfterFourTurns` (:404) at 6000 ms.
  - `TestTheLineAdvancesAcrossTurns` (:414): the four turns' lines are in `Lines`, at least two distinct.
  - `TestTheLinesArePinned` (notes §10 computed pin): `NewChat([agent.ID(1), agent.ID(2)], time.UnixMilli(0))` says `"bisect bad"`, `"hotfix!"`, `"revert?"`, `"memory leak"` at turns 0..3.
  - `TestMeetingSlotsInOneRoomFormOneConversation` (:436): (4,"/a",room 0), (5,"/b",room 0) on floor 0: one chat, keyed `Venue{Floor: 0, Room: true, ID: 0}`; one bubble.
  - `TestTwoMeetingRoomsHostSeparateConversations` (:450): rooms 0 and 1, two each: two chats, two bubbles.
  - `TestDistinctWaypointsDoNotMerge` (:473): (0,"/a"), (0,"/b"), (1,"/c"): one chat at `Venue{0, false, 0}`, one bubble.
  - `TestASingleVisitorStartsNoConversation` (:488).
  - `TestAJoiningParticipantExtendsTheRotation` (:498): two, then three at +500 ms: 3 participants.
  - `TestUpdateExpiresOldChats` (:519): at +7000 ms one chat, and it speaks at once.
  - `TestGroupVenuesCollapseToTheFirstOfTheirOwnKind` (:538): waypoints Pantry, Couch, Couch, Couch, Island, Island, SnackShelf at x 0, 10, 16, 22, 40, 50, 60: (Couch,1) → 1, (Couch,3) → 1, (Island,5) → 4, (Island,4) → 4, (Pantry,0) → 0, (SnackShelf,6) → 6, (MeetingSofa,3) → 3; (Couch,5) with no waypoints → 5.
  - `TestSupportsChitchatKinds` (:568): all but PhoneBooth and StandingDesk.
  - `TestExactlyTwoKindsAreGroupVenues` (:582): over `layout.WaypointKinds`, two group kinds.
  - `TestABackwardClockEndsAChat` (notes §10): started at base: `Expired(base - 1s)` true, no bubble then.
  - `TestABubbleHangsOverItsBadge` (display/text.rs:385-404): a badge at (40,30): `At == (40,26)`, `Align == Over`, spans `[{"LGTM!", TooltipText}]`, plate `TooltipBg`; a badge at (40,2): `At.Y == 0`.
  - `TestALayerComparesAndClonesItsBubbles`: two layers differing only in a bubble are not `Equal`; a `Clone`'s bubble spans and plate share no memory with the original's.
  - `TestBubblesAreWrittenBetweenBadgesAndSigns` (tui, display/text.rs:254-263): with tui's text-test screen, a bubble over a badge's cells shows the bubble's text there, and a sign over the bubble's cells shows the sign's.
- [ ] **Step 2: Run `go test ./internal/scene/chitchat/ ./internal/scene/text/ ./internal/tui/`.** Expected: FAIL.
- [ ] **Step 3: Implement** the package, `NewBubble`, `Layer.Bubbles` and the write order.
- [ ] **Step 4: Run `go test -race ./internal/scene/... ./internal/tui/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: agents at one spot chat, in bubbles over their badges`.

### Task 8: The office wanders

**Files:**
- Modify: `internal/scene/engine.go` (`Engine.coffee`, `Engine.chats`, `contextOf`, `textOf`, `busyOf`, `visitorsOf`), `internal/scene/engine_test.go` (`referenceMask`'s `contextOf` call)
- Test: `internal/scene/wander_test.go` (new, package `scene`), `internal/tui/pick_test.go`

**Interfaces:**
- Consumes: Tasks 3-7: `figure.Input.Coffee`, `figure.NewCoffee`, `Coffee.Record`, `Coffee.Evict`, `figure.Carriers`, `figure.Visits`, `paint.Context.Busy`, `chitchat.Update`, `chitchat.Supports`, `chitchat.VenueWaypoint`, `text.NewBubble`.
- Produces:
  - `Engine.coffee *figure.Coffee` (made by `NewEngine`) and `Engine.chats map[chitchat.Venue]*chitchat.Chat`, both the whole office's.
  - `func (e *Engine) contextOf(in *Input) (*paint.Context, []chitchat.Bubble, bool)`. A live frame: `e.coffee.Evict(in.Agents)` first; `figure.Input.Coffee = e.coffee`; after `Place` and `Desks`: `visits := figure.Visits(placing)`, `ctx.Busy = busyOf(s, visits)`, bubbles from `chitchat.Update(e.chats, in.Floor, visitorsOf(s, visits), now)`, then `e.coffee.Record(figure.Carriers(placing), now)`. A `Settled` frame: `Coffee` nil, a throwaway chats map, nothing recorded (design Decision 5).
  - `func busyOf(s *layout.Scene, visits []figure.Visit) []bool`; `func visitorsOf(s *layout.Scene, visits []figure.Visit) []chitchat.Visitor` (a supported kind only; `Waypoint` through `VenueWaypoint`; `Room`, `HasRoom` the waypoint's).
  - `func textOf(in *Input, ctx *paint.Context, drawn []figure.Placement, bubbles []chitchat.Bubble) text.Layer`: each bubble whose speaker has a badge in this layer hangs over it (`text.NewBubble`), in the bubbles' order.

- [ ] **Step 1: Write the failing tests.** `idlers(t, n)` seats n Idle agents `agent.FromParts("claude-code", fmt.Sprintf("/wander/%d.jsonl", i))` at floor 0 desks 0..n-1, idle and arrived from t; frames are live, 250 ms apart, on 192×160, and each test first checks that floor has n desks.
  - `TestAStillSeatsEveryIdleAgent` (design Decision 5): a `Settled` frame of `idlers(t-1h, 16)`: every placement equals `figure.Place` with `Poses` nil for the same input.
  - `TestAStillShowsNoCupAndLeavesTheLiveOnesAlone`: `idlers(t-1h, 1)`, `e.coffee.Record([id], t)` for its agent; a `Settled` frame at t+1s: desk 0 has no `Cup`; `e.coffee.Fetched(id)` still t; a live frame at t+1s: `Cup` set, `Steaming`.
  - `TestALiveFrameCarriesAndForgetsCups` (Review Focus 1): a leaver (`ExitingAt = t`, arrived an hour before) with a cup recorded at t-10s: at t+100ms its placement is `WalkingCoffee` or `WalkingBack` and the stamp is still t-10s; with the leaver gone from the scene, after the next live frame `e.coffee.Fetched(id)` is false.
  - `TestAFloorShownAgainSeatsItsWanderers` (design Decision 4, Review Focus 2): `idlers(t, 8)` on floor 0 rendered until some placement leaves its seat (at most 120 s; its `LabelAnchor` differs from frame 0's); floor 1 rendered once; floor 0 at the next instant: every placement equals a fresh engine's at that instant.
  - `TestAResizeSeatsTheWanderers` (Review Focus 2): as above, then a frame at 226×150: every placement equals a fresh engine's at 226×150 at that instant.
  - `TestUnderStillNobodyLeavesTheirDesk` (anim.rs:86-89): `idlers(t, 8)` under Still for 120 s: every frame's placements equal the first frame's.
  - `TestAWanderingOfficeKeepsEveryBadge`: `idlers(t, 8)` under Full for 90 s: each frame has 8 placements and 8 badges; some frame has a placement away from its seat.
  - `TestABubbleHangsOverItsSpeakersBadge` (pixel_painter/tests.rs:3447): `textOf` of a frame with agents a (drawn) and b (drawn nowhere) and bubbles for both: one bubble run, `NewBubble` of a's badge.
  - `TestVisitorsAndBusyOfVisits`: on l192, visits at a MeetingChair, two Couch seats, a PhoneBooth and the printer: `visitorsOf` gives the chair `HasRoom` with its room, both couch visitors the first couch's index, drops the booth; `busyOf` is true exactly at the five visited indices.
  - `TestAgentsSharingAVenueChat` (chitchat.rs:248-292 end to end): 16 Idle agents on l192 with the starts of Task 3's exclusive-spot test, `walk.NewFloor(route.NewAStar())` stepped every 250 ms for at most 15 minutes, each step's `figure.Visits` through `visitorsOf` into `chitchat.Update`: some step gives a bubble, and each bubble's speaker shares its venue with another visitor that step.
  - `TestAClickOnADwellerGoesToItsPane` (tui `pick_test.go`): eight idle agents painted at 140×43 every 250 ms until a placement's piece is `BackCouch`, `SideSeated`, `Standing`, `HoldingCoffee` or `Seated` (at most 150 s): a press at `cellOver` it calls `Live.Go` with its id, and it has a badge.
- [ ] **Step 2: Run `go test ./internal/scene/ ./internal/tui/`.** Expected: FAIL (`contextOf` returns two values).
- [ ] **Step 3: Implement** the wiring.
- [ ] **Step 4: Run `go test -race ./...`.** Expected: PASS, `internal/refimg`'s images included, with no change under `internal/refimg/testdata`. Run `go test -run '^$' -bench BenchmarkRender -benchtime 200x ./internal/scene/` here and on `main` (in a separate `git worktree`, never by switching this tree's branch) and put both `agents-24` figures in the task report.
- [ ] **Step 5: Gate and commit** `feat: the office wanders, chats and keeps its cups`.

### Task 9: README, and the owner's check list

**Files:**
- Modify: `README.md`

**Interfaces:**
- Consumes: the behaviour of Tasks 1-8.

- [ ] **Step 1: Update `README.md`.** In Usage, after the walking paragraph: an idle agent now and then gets up, walks to the coffee counter, the couch, a meeting room, an appliance or just the window, stays a while and walks back; one coming back from the counter carries a coffee, and the cup stays on its desk; two at one spot chat in bubbles over their badges; one away from its desk when its pane starts working or asks for you hurries back. Under `--motion still` nobody leaves their desk. In the floor-switch paragraph: a floor looked at again, or the pane resized, shows its wanderers back at their desks.
- [ ] **Step 2: Run the full gate.** Expected: clean.
- [ ] **Step 3: Commit** `docs: agents wander, chat and fetch coffee, in the README`.
- [ ] **Step 4: Write the owner's check list into the task report** (no file), for the controller to hand on. In a tuios pane with the office open (after `go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor`, the owner's step):
  1. Leave an idle agent (a pane at its prompt): within about 15-30 s it may get up and walk around the desks to a spot (coffee counter, couch, a meeting-room seat, printer, vending machine, snack shelf, phone booth, standing desk, or an aimless spot by the window), stay seconds to under a minute, walk back and sit. Not every cycle: some agents mostly stay put.
  2. With several idle agents: two at one spot (the couch, a meeting room, the counter) show bubbles over their badges, taking turns, for about 6 s.
  3. One coming back from the counter carries a cup and the cup then stands on its desk, steaming for two minutes (it appears as the walk back starts, as the reference draws it).
  4. A printer or vending machine plays its little animation while someone stands at it.
  5. Type into an away agent's pane: it hurries back from where it is, never jumping, and starts typing. A pane that starts asking for you does the same and sits up. Say if one ever pops straight to its desk.
  6. Close an away agent's pane: it walks to the elevator from where it is, cup in hand if it fetched one.
  7. Click a dweller or an ambler: you land in its pane; Tab picks it in desk order.
  8. `--motion still`: nobody leaves their desk. `--motion calm`: wanderers walk as smoothly as under `full`.
  9. Switch floors and come back, or resize: everyone is back at their desk (the cost of a floor forgetting its walks; say if that bothers you).
  10. `p` for 20 s with someone out, `p` again: nobody fast-forwards through trips.
