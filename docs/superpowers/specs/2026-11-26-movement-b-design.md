# Movement, part B: design

Date: 2026-11-26. Project: `/home/markis/src/tuios-agent-floor`, branch `movement-b`
(from `main` at c323b91). Reference: the original source at d2b74bb1, read only. Every value
and rule cited here as "from the reference" has its file and line in
`docs/superpowers/plans/2026-11-26-movement-b-notes.md` (the notes).

Labels as in part A: "controller's call" is a decision the controller made in the
brief; "planner's call" is one this design makes where the reference gives no
answer or does not fit; "from the reference" points at the notes' section.

## Intent

Part A walks agents in from the elevator, out to it, and down to free desks. Once
seated they stay there. The reference's idle agents do not: they get up, walk to the
coffee counter, the couch, a meeting room, the printer, or just amble, stay a
while, and come back; two at one spot chat in speech bubbles; one coming back
from the pantry carries a coffee and leaves the cup on the desk; one whose work
starts while it is away hurries back. Part B ports that.

## Goals

1. An idle agent at rest runs the reference's wander cycle: seated for its desk dwell,
   then on some cycles out to a waypoint or an aimless spot, a dwell there (seated
   on a couch, sofa or meeting chair, standing at an appliance, the island or the
   counter), and back to its chair. Two agents never take one single-occupancy
   spot.
2. An agent away from its desk whose state calls it back (it starts working, or
   needs the person) walks back from where it is, at the snap-back pace.
3. One coming back from the pantry carries a coffee; the cup then stands on its
   desk, steaming for two minutes.
4. Agents dwelling at one venue chat: a bubble over the speaker's badge, the
   speaker turning round-robin.
5. Dwellers and walkers are drawn as the reference draws them, keep their badges, are
   picked by Tab and clicked to their panes; a printer or vending machine plays
   its busy loop while someone stands at it.
6. Under `--motion still` nobody sets off; under `calm` the wander is Full's.

## Non-goals

Controller's call: pointer lift and drag (`interact.rs`, the panels-and-mouse
slice), pets and creatures, holidays, atmosphere, the elevator ride. Not here
either: frame-by-frame comparison with reference animations (needs Rust), the
wake scheduler (`turns_at`, `next_change`: the TUI repaints every 1/30 s anyway).

## Constraints

As part A's: nothing under `internal/scene` reads the clock or imports tcell;
`internal/agent` imports nothing of `scene`, `tui` or `tuios`; no new module
dependency; existing behaviour stays (the still images in `internal/refimg`, the
footer, badges, picking, the source); the reference's tests are ported beside the
code with the reference's values (controller's call).

## Approach

| Where | Ports | Holds |
|---|---|---|
| `walk/target.go` (new) | pose/pure.rs | personality, trip and dwell picks, the stale-resume gap, aimless destinations, spot claims, `resolveWanderTarget` |
| `walk/wander.go` (new) | walk/mod.rs | the wander state and `advanceWander` |
| `walk/pose.go` | pose/mod.rs | the Idle arm, the history at waypoints |
| `walk/snapback.go` (new) | pose/mod.rs | the snap-back leg, the claim release |
| `figure/seat.go`, `figure/away.go` (new) | sim/seat.rs, sim/anchors.rs, sim/mod.rs | the seat model, dwellers, amblers, rank offsets, visits |
| `figure/coffee.go` (new) | floor/mod.rs `CoffeeState`, sim/mod.rs | the office's cups, carriers, the desk cup |
| `internal/scene/chitchat` (new package) | chitchat.rs | venues, conversations, bubbles |
| `text`, `tui` | display/text.rs, pixel_painter/mod.rs | bubble runs between badges and signs |
| `paint` | pixel_painter/drawable.rs | the desk cup and its steam, busy appliances |

Data flow for one live frame of floor i: `walks[i].Step` gives each agent's pose
(seated, walking, at a waypoint, at a spot) → `figure.Place`, `figure.Desks`,
`figure.Visits`, `figure.Carriers` read the poses and the office's cups →
`chitchat.Update` turns the visits into bubbles → `paint.Frame` draws, the text
layer hangs each bubble over its speaker's badge → the cups record this frame's
carriers.

## Decisions

1. **Who wanders** (from the reference, notes §5): Idle agents only, once their
   entry walk is over. Running sits typing, RequiresAction sits upright; both
   snap back when away. Subagents wander like anyone: the reference has no gate.
   Through `internal/tuios/mapping.go` that is: a pane in `idle`, `done`,
   `unknown`, `limit_reached` (anything not working, waiting or errored) wanders;
   `needs_input` and `errored` sit up; `working` types; a subagent wanders unless
   `running`.
2. **Where the wander lives.** In each agent's `walk.state` on its floor, beside
   its entry and exit legs, with a snap-back leg (from the reference, §4). Spot
   claims read the same floor's walks. Agents step in id order, so claims settle
   alike every run (planner's call; the reference's map order is arbitrary).
3. **The machine is the reference's** (`advance_wander`, §4) with one guard:
   a wander never advanced counts as fresh whatever the slot's state start. The
   reference's epoch sentinel misreads a state start at the epoch, and Go's zero
   `StateStartedAt` (part A's test slots carry one) would replay the cycle from
   year 1, a trip a frame (planner's call).
4. **A floor shown again, or a new layout** (Ruling 5): its wanderers restart
   seated at that instant, their cycle count fast-forwarded by their idle time.
   This is the reference's own bootstrap (§4), which it also runs after any gap
   longer than 7-13 s. Not re-derived mid-trip by wall time: a phase depends on
   routed leg lengths and claims taken in frames never drawn, and the reference
   chose the restart to avoid a teleport. The cost: flip away and back within a
   few seconds and a wanderer is back at its desk where the reference would still show
   it out. The shown floor ports the stale resume too, for a long `p` or a
   suspended laptop.
5. **Stills stay as they are.** A `Settled` frame steps a fresh floor, and a fresh
   floor's first step seats every idle agent (§4). The refimg samples' agents
   all arrived 6 s or more before the picture, so none walks in or wanders: the
   images need no change. A still shows no cups and no bubbles and records none,
   as the reference's snapshot tool renders one frame of a fresh session (planner's
   call; examples/snapshot/scenes.rs:385-391).
6. **The snap-back** arms only within 900 ms of the state change and 8 px or more
   from the chair, from where the agent was last drawn, and runs to its end by
   physics (§6). The window keys on `StateStartedAt`, which for a pane is tuios's
   own state time; the source reads a change within about 250 ms of its event, so
   the window holds. A change seen later seats the agent at once, as the
   reference does.
7. **Leaving while away** composes with part A unchanged: the exit starts from
   the history point, which now also records a dweller's seat or spot (§5). A
   leaver with a cup carries it out (§8).
8. **Motion tiers** (§1): under Still no trip sets off (the cycle clock keeps
   time), a walk under way finishes, the walk back and a snap-back take no time.
   Calm wanders at Full's pace.
9. **Drawing** is the reference's seat model (§7): a dweller at the waypoint's
   stand point in its seat's view and sort row, a later arrival at a shareable
   spot stepping aside 9 px; an ambler standing; a walker settling onto a seat in
   the seat's view; `WalkingCoffee` unless walking away from us; `HoldingCoffee`
   at the counter. A dweller's `Placement.Desk` stays its home desk, so Tab still
   walks the floor in desk order. Dwellers and amblers breathe and wear only a cap.
10. **Coffee** (§8): one store for the office, in the Engine, surviving floor
    switches and moves; a cup belongs to the agent until it leaves the office.
    Carriers are recorded after the frame, so the cup is on the desk from the
    walk back's second frame on (the reference does the same).
11. **Busy appliances** (§9): a printer or vending machine with someone at it
    plays its busy loop; frame 0 at rest.
12. **Chitchat** (§10) is a package of its own, imported only by the Engine. The
    conversations are office-wide, keyed by floor as the reference keys them; a
    left floor's expire within 6 s. A bubble is a text run two cell rows over its
    speaker's badge, on the tooltip plate; the text layer paints badges, then
    bubbles, then signs. A clock set back ends a conversation (the reference).
13. **Imports** as part A, plus: `walk` may import `rng`; `chitchat` imports only
    `agent`, `layout` and `rng`, and only package `scene` imports it.

## Part A's parked items

| Item | Disposition |
|---|---|
| a floor shown again after an arrival's first 4 s seats it; an exit restarts from the chair | not part B: an entry and exit rule that needs the owner's word against the 4 s resize rule; part B's wander follows the same restart (Decision 4) |
| a large backward clock step parks arrivals at the elevator | not part B: entry behaviour, the reference's; a wander under a backward clock holds still, as the reference's |
| the route cache clears past 512 routes | not part B: wander legs add a few routes per trip, far from the cap |
| double path copy per walker per frame | Task 3: `routeWalkingPose` builds the path once; wanderers make it hot |
| door clamp order unpinned by a test | not part B: wander legs never touch the door |
| no test for an arrival that is also exiting | not part B: entry and exit |
| the dust test may assert nothing (`px.Opaque` guard) | Task 6, which touches the figure painting |
| the settle-view test skips east and west desks | Task 5: the new settle-view test covers every waypoint seat, side views included; desks face only north or south (`DeskWalkAnchorFacing`), so that skip stays, with a comment saying why |
| `OctilePathLen` can wrap; `mulDivSat`'s saturating branch untested | not part B: physics and exit |
| Task 8 and 9 commit trailers say Sonnet 5.5 | not part B: history is not rewritten |
| `p` unpause makes a walker jump ahead | not part B for walks; a wander paused longer than its stale gap restarts seated (Decision 4) |

## Verification

Controller's call: the reference's tests for wander timing, destinations, spot
claims, snap-back, coffee and chitchat, ported beside the code with the
reference's values (the notes' §12 lists them); engine tests for stills, floor
switches, tiers, cups and bubbles; every existing suite, `internal/refimg`
included, keeps passing. The owner watches the live office (the last task's
check list).

## Left to the builder

Function bodies, test helpers, unexported names no task lists. Anything the
reference leaves unsaid and this design does not decide goes in the task report,
not into a guess.
