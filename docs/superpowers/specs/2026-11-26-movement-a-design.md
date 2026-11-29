# Movement, part A: design

Date: 2026-11-26. Project: `/home/markis/src/tuios-agent-floor`, branch `movement`
(from `main` at b49f8fc). Reference: the original source at d2b74bb1, read only. Every value
and rule cited here as "from the reference" has its file and line in
`docs/superpowers/plans/2026-11-26-movement-a-notes.md` (the notes).

Labels: "controller's call" is a decision the controller made in the brief;
"planner's call" is one this design makes where the reference gives no answer or
does not fit; "from the reference" points at the notes' section.

## Intent

Today a figure is drawn at its desk from its first frame, and a leaver vanishes
the frame its pane closes (`figure/place.go:76-81`). The reference walks them: in from
the elevator to their desk, and out to the elevator when they go. Part A ports
that: the entry walk, the exit walk, the walk in on another floor after a move
downstairs, the pathfinding they ride, and the walking figures, as the reference draws
them.

## Goals

1. An agent that takes a desk (`Slot.ArrivedAt` set by seating) steps out of the
   elevator, walks a found path around the desks to its desk, and settles onto its
   chair. The elevator door opens for it.
2. An agent whose `ExitingAt` is set rises from where it is, walks to the
   elevator and is gone there, and its slot's deletion agrees with the walk.
3. An agent moved downstairs (the owner's rule in `agent.SeatUnseated`) leaves its
   old floor and walks in on the new one.
4. Routes come from A* over the layout's coarse grid, with the reference's costs,
   cache and smoothing.
5. Walkers use the walking art, facing the way they go, stepping by the ground
   they cover, at the reference's speeds; each motion tier does what the
   reference's does.
6. A walking figure is a placement: it keeps its badge, Tab picks it, and a click
   on an arriving one goes to its pane.

## Non-goals

Part B, later (controller's call): wander and idle trips, waypoints and their
dwell, chitchat, snap-back walks, pointer lift and drag, pets and creatures,
elevator rides beyond what a floor move needs, coffee carrying. Also not here:
frame-by-frame comparison against reference animation images (controller's call:
it needs a Rust build).

## Constraints

As the tuios-agent-floor design, and for this slice:

- Nothing under `internal/scene` reads the clock or imports tcell; every time is an
  argument. `internal/agent` imports nothing of `scene`, `tui` or `tuios`.
- No new module dependency.
- Existing behaviour stays: the still images in `internal/refimg`, the footer,
  badges, click and Tab picking, the tuios source.
- The plan ports the reference's tests for what it ports and pins timings and
  positions with the reference's values (controller's call).

## Approach

Three new packages under `internal/scene`, each a port of one reference module,
in dependency order (planner's call: `route` needs `physics`' octile metric and
segment pixels, `figure` needs `walk`'s pose type, and nothing below `figure`
may know how a figure is drawn):

| Go package | Ports | Holds |
|---|---|---|
| `internal/scene/physics` | physics.rs | intents, speeds, the frozen `Profile`, progress (`LegProgress`), `Segment`, octile distance, segment pixels |
| `internal/scene/route` | pathfind/mod.rs | the `Router` interface, `AStar` (A* over `layout`'s coarse graph, its cache and preferred zone), `FindPath` |
| `internal/scene/walk` | the entry and exit halves of pose/mod.rs and walk/mod.rs, the door of sim/anchors.rs | legs, profiles of legs, a floor's walk state (`walk.Floor`), the per-frame poses, the door frame |

Then:

- `figure` places a walker from its pose: the walking piece and frame, mirroring,
  sort row, badge anchor, dust under its feet, a mirrored cap.
- `paint` blits a mirrored figure, paints dust beneath it, and blits the door's
  frame of the moment.
- `scene.Engine` keeps one `walk.Floor` per floor beside its room light, steps the
  shown floor's each live frame, and hands the poses and door frame on.
- `clock.Beat` tells its tier back, so the engine passes the true tier.
- `agent.ExitGrace` (4.5 s) is the one exit window `tuios` and `walk` read.

Data flow for one live frame of floor i: `floor.Project` gives the floor's agents
(leavers included) → `walks[i].Step(layout, agents, now, tier)` gives each agent's
pose (seated, walking on a segment, or none) and the door frame → `figure.Place`
and `figure.Desks` read the poses → `paint.Frame` draws → `Frame.Placements` holds
every figure drawn, walkers included, for the hit test.

## Decisions

1. **Where walk state lives.** One `walk.Floor` per floor in the `Engine`, as the
   reference gives each floor its own router, history and walks (notes §9). Only
   the floor shown steps, as in the reference. A floor index outside
   `0..agent.MaxFloors` uses a fresh one each frame, like the room light today.
   Planner's call on the shape: the reference's `SimStores`/`FloorCtx` hold much
   that part A does not need, so `walk.Floor` holds only the router, the history,
   the legs and the door clamp.
2. **Still images.** A `Settled` frame steps a fresh `walk.Floor`, as the
   reference's snapshot tool renders from a fresh session, and leaves the live one
   untouched. The refimg samples arrived at least 6 s before the picture, past the
   4 s entry window, so they draw as today. Planner's call.
3. **A new layout** (the floor's `*layout.Scene` changes: a resize, or the layout
   cache making it again) starts the floor's walks over: the router's cache and
   preferred zone (the corridor), the history and every leg (from the reference,
   §9). An entry inside its window re-arms on the new layout from its arrival; an
   exit restarts from the desk.
4. **Eviction against the floor's own agents.** Each step drops the walk state of
   ids not on that floor. The reference evicts against the whole office, and its
   `entry.is_none()` gate then makes an agent that comes back to a floor pop into
   its chair. Planner's call, so a second move onto a floor walks in again.
5. **The entry walk** starts at `ArrivedAt`, from the door threshold, only while
   the frame is within 4 s of `ArrivedAt`; it routes to the desk's approach cell
   (north, east or west of the desk, never through its front) and settles onto the
   chair, and runs to the end by physics once armed (from the reference, §6).
   Agents seated at startup walk in too, as the reference's office does
   (core:state/reducer/mod.rs:1371-1372): the owner sees everyone come out of the
   elevator in the first seconds after opening the office.
6. **The exit walk and its timing.** The exit starts at `ExitingAt` from where the
   agent was last drawn walking, else from its chair by way of the approach cell,
   and goes to the door threshold. Keep 4.5 s: it is the reference's
   `EXIT_GRACE_WINDOW`, and tuios-agent-floor's `exitGrace` already equals it. Move it
   to `agent.ExitGrace` so `mapping.go` and `walk` share one value. Port the
   reference's compression (budget 4.5 s - 300 ms): a walk longer than 4.2 s is
   sped up so it reaches the door by 4.2 s, then holds its arrival pause there
   (from the reference, §7). The source deletes the slot between 4.5 s and about
   5 s (its 500 ms ticker), so the leaver is at the door or gone by then, never cut
   off in the corridor.
7. **Floor moves**, as the reference: the old floor's projection loses the agent
   at once, so it is gone there; the new floor sees an arrival (`SeatUnseated`
   stamps `ArrivedAt`, the source passes its `now`) and walks it in from the
   elevator (from the reference, §10). No walk to the elevator upstairs and no
   ride (controller's call: rides are part B).
8. **Motion tiers.** Full and Calm walk alike, at Full's pace, positions by wall
   time; the TUI already repaints every 1/30 s. Still: a leg set off now takes no
   time, so an arrival sits at once, a leaver is gone at once and the door stays
   shut; a walk already under way when Still comes on finishes (from the
   reference, §1). The tier reaches the walk and `figure.Input.Motion` through
   `clock.Beat.Motion()`, which also mends the parked "Full for a Calm beat".
9. **Pathfinding** is the reference's A*: octile costs 10 and 14, a 7/10 discount
   for steps into the corridor, snap radius 12, a 512-route cache keyed by from, to
   and aim, the per-agent jittered aim, and the smoothing (elbows, one-pixel
   detours, collinear merge) (from the reference, §4). Ties pop in the order Rust's
   `BinaryHeap` gives (planner's call, so routes match the reference's where costs
   tie; notes §4 has the algorithm and its source).
10. **Bit-for-bit kinematics.** The ported digests pin every walk profile and
    progress value; the Go code keeps them in `float32` with conversions that stop
    FMA fusion (notes §15).
11. **A cancelled walkout.** tuios-agent-floor never clears `ExitingAt`, but an id can
    come back in the same source pass that deleted it, and its stale exit leg
    would replay. Port the reference's rule: a held exit leg on a staying agent is
    dropped and the agent re-enters (from the reference, §8).
12. **The elevator door** opens and closes for arrivals and leavers whose legs take
    time (from the reference, §12): "as the reference draws it" includes the door.
13. **Walking figures.** A placement may be mirrored (`Placement.Flip`). Dust
    rises under the planted foot, beneath the sprite; a subagent's cap mirrors
    with it; a walker has no breath, no z and no mark; a desk's screen glows only
    while its occupant is seated (from the reference, §11).
14. **A click on a leaver** highlights and picks it like any figure, but goes
    nowhere: the source keeps no pane for a leaving slot (`mapping.go` `Merge`), so
    `Go` sends nothing and shows no notice. Planner's call; arrivals jump as
    asked.

## The parked items

| Item | Disposition |
|---|---|
| the walk for a move downstairs (`ArrivedAt` is set) | Decision 7; Task 7 |
| `figure.Input.Motion` gets Full for a Calm beat | `clock.Beat.Motion()`; Task 7 |
| a figure drawable's paint closure is never called | removed, `paint.Frame` is the one place a figure paints; Task 6 |
| `Sheet`'s contract at tier 0 unpinned | pinned in Task 6, which changes `Desks`: a sheet in the air at tier 0 is reported and not drawn (reference sim/mod.rs:811-813) |
| `Retain` recomputes seeds each frame | not part A: walking adds no `Retain` call and still one `Frame` call per drawn figure, so its cost is unchanged; it belongs to the cleanup slice |

## Verification

Controller's call: the reference's tests for physics, pathfinding, the entry and
exit walks and the walking figure, ported beside the code they cover, with the
reference's values (the notes' §13 lists them); engine-level tests for floor
moves, stills, tiers and resizes; the existing suites, `internal/refimg`'s images
included, keep passing. A person watches the live office (the plan's last task
gives the owner a check list).

## Left to the builder

Function bodies; test helpers; unexported names a task does not list; how
`SegmentPixels` and the heap are written inside the stated contracts. Anything the
reference leaves unsaid and this design does not decide goes in the task report,
not into a guess.
