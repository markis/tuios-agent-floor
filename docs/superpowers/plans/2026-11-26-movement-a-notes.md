# Movement part A: notes from the reference

What pixtuoid does for the entry walk, the exit walk, floor moves, pathfinding and
walking figures, with file and line for every value, rule and test the plan's
tasks port. Implementers take values from here and never re-derive them.

Reference: `/home/markis/src/pixtuoid` at d2b74bb1. Paths are under
`crates/pixtuoid-scene/src/` unless they start `core:` (for
`crates/pixtuoid-core/src/`). Reading only: never build or run any of it. Go paths
are tuios-office's own, at b49f8fc.

## 1. Motion tiers

| Rule | Where |
|---|---|
| Full and Calm: a figure's walks keep Full's pace ("A figure's walks keep Full's pace") | anim.rs:82-85 |
| Still: no idle wander sets off, a walk set off ends where it's going the frame it starts and opens no elevator, one already under way finishes | anim.rs:86-89 |
| `motions_take_time()` is false on Still alone | anim.rs:232-234 |
| A leg's profile is `WalkProfile::INSTANT` where no motion takes time | walk/mod.rs:552-558 (`Planner::timed`), applied at 562-570 |
| INSTANT is every field zero | physics.rs:70-76 |
| The TUI repaints at 30 fps on every tier (`PAINT_FPS`) | anim.rs:97-107. Go already does: `internal/tui/app.go:24` `FrameInterval = time.Second / 30` |
| `elapsed_ms(now, since)` saturates to 0 on a backward clock | anim.rs:48-55 |

Go today: `internal/scene/engine.go:177-180` hands `figure.Input.Motion` Full for any
moving beat, so a Calm beat reads as Full (the parked item). `clock.Beat` already
holds `pace` (1 Full, 4 Calm) and `moving` (`internal/scene/clock/motion.go:76-80`),
which is enough to tell the tier back.

## 2. Walk physics (physics.rs)

| Name | Value | Line |
|---|---|---|
| `WalkIntent` | Entry, Exit, WanderOut, WanderBack, SnapBack | 11-22 |
| `V_CRUISE_COMMUTE` (Entry, Exit) | 0.36 octile/ms | 26 |
| `V_CRUISE_WANDER` | 0.25 | 29 |
| `V_CRUISE_SNAPBACK` | 0.65 | 33 |
| `WALK_ACCEL` (all but SnapBack) | 6.5e-4 octile/ms² | 36 |
| `WALK_ACCEL_SNAPBACK` | 2.0e-3 | 40 |
| `SPEED_MULT_MIN`, `SPEED_MULT_MAX` | 0.85, 1.20 | 43, 45 |
| `PAUSE_MS_MIN`, `PAUSE_MS_MAX` (arrival settle) | 200, 400 ms | 48, 50 |
| `WalkProfile` fields | duration_ms (no pause), pause_ms, path_len_octile, v_cruise, accel | 54-66 |
| `speed_mult(id)` | `z = splitmix64(id.raw())`; `bits = (z >> 24) & 0x3FF`; `t = bits as f32 / 1023.0`; `MIN + t * (MAX - MIN)` | 83-90 |
| `pause_ms_for(id)` | `bits = (z >> 40) & 0xFFF`; `t = bits as f64 / 4095.0`; `200 + (t * 200.0) as u64` | 96-103 |
| kinematics | `L_crit = v*v/a`; `L < L_crit`: triangular, `t_half = sqrt(L/a)`, total `2*t_half`; else trapezoidal `t_a = v/a`, `t_c = (L - L_crit)/v`, total `2*t_a + t_c` | 122-141 |
| `walk_profile(len, intent, id)` | cruise = base(intent) × speed_mult; accel by intent; pause = pause_ms_for | 156-178 |
| `walk_profile_for(len, gait)` | duration 0 for len 0, else `round(total)` as u64 (half away from zero) | 181-202 |
| `walk_progress(p, elapsed)` | DONE when len 0 or elapsed ≥ duration; else s(t) by regime (accel `0.5*a*t*t`; cruise `d_a + v*(t - t_a)`; decel `L - 0.5*a*dt*dt`, `dt = total - t`), then `LegProgress::nearest(s, L)` | 529-565 |
| `walk_arrived(p, elapsed)` | `elapsed >= duration + pause` | 569-571 |

Computed for orientation (not a pinned value): at the median commute pace v = 0.36,
L_crit ≈ 199 octile (20 px), the accel ramp ≈ 554 ms, and a 100 px (1000 octile)
entry takes ≈ 3332 ms plus its 200-400 ms pause.

## 3. Progress, segments and octile geometry (physics.rs, `mod progress`)

| Name | Rule | Line |
|---|---|---|
| `SCALE` | 1000 steps a leg | 216 |
| `steps(done, total)` | SCALE when `done >= total` (0/0 included), else `done*1000/total` in u128, rounded down | 221-227 |
| `LegProgress::ZERO`, `DONE` | 0, 1000 | 240-241 |
| `LegProgress::nearest(done, total)` | `round(1000*done/total)` as u16 then `min(1000)`; NaN and negatives give 0, +∞ and x/0 give 1000 (Rust's saturating cast) | 252-254 |
| `walking_position(from, to, t)` | `from + (to-from)*t/1000` per axis, i32 division truncating toward zero | 280-288 |
| `segment_pixels(from, to)` | every pixel `walking_position` lands on, in order, once: the progress values where either axis's offset steps, `(k*1000).div_ceil(d)` for k in 1..=d per axis | 292-314 |
| `OCTILE_STRAIGHT_COST`, `OCTILE_DIAGONAL_COST` | 10, 14 | 326-327 |
| `octile_cost(dx, dy)` | `14*min + 10*(max - min)` | 331-333 |
| `octile_distance(a, b)` | `octile_cost(|dx|, |dy|)` | 335-339 |
| `octile_path_len(path)` | sum over consecutive pairs; 0 below 2 points | 343-348 |
| `distance_at(t, length)` | `t*length/1000` rounded down | 318-321 |
| `Segment::straight(from, to, t)` | the one segment between the ends; travelled `distance_at(t, octile(from,to))` | 368-375 |
| `Segment::on_route(path, t)` | travelled = `distance_at(t, octile_path_len(path))`; walk segments while `i + 2 < len && acc + seg < travelled`; progress on the segment `steps(travelled - acc, seg)` | 379-396 |
| `Segment::at()` | `walking_position(from, to, progress)` | 399-401 |

## 4. Pathfinding (pathfind/mod.rs)

Go already has every coarse-grid primitive the router rides
(`internal/scene/layout/coarse.go`: `CoarseCellSize` 4, `CellDims`, `GridOrigin`,
`CellHolding`, `SnapCell`, `CellCenter`, `CellAnchor`, `CellWalkable`,
`CoarseGraph.Neighbors` in step order, `Snap`, `SnapWhere`), the reach set
(`reach.go`, seeded at the door threshold, `compute.go:456`) and the approach
geometry (`approach.go`, `Scene.ApproachPoint`). Missing: A*, the cache, the path
smoothing.

| Name | Rule | Line |
|---|---|---|
| `Router` trait | `route(mask, from, to, aim) -> Vec<Point>` (first = from, last = to); `new_layout(zone)` drops every cached route and sets the preferred zone | 28-37 |
| `PATH_CACHE_CAP` | 512; overflowing clears the whole map, after the insert | 45, 83-86 |
| `route` | cache keyed `(from, to, aim)`; a pair A* can't route caches `[from, to]` | 75-88 |
| `new_layout` | clear, `preferred = Some(zone)`; production passes `layout.corridor` | 90-95, floor/mod.rs:262 |
| Node order | pops the smallest `f`, then the smallest `g` | 98-115 |
| `heuristic(a, b)` | `octile_cost(|dx|, |dy|)` over cells | 118-122 |
| `cell_in_zone` | `zone.contains(cell_center)`, false without a zone | 125-130 |
| degenerate grid | either cell axis 0: `find_path` returns `Some([from, to])` | 134-140, 157-159 |
| `MAX_SNAP_RADIUS` | 12 rings | 143 |
| `find_path` | start = snap(snap_cell(from)) or None; aimed = snap of `aim` kept only when `segment_clear(cell_anchor(aimed), to)`; search the aimed cell first, else `to`'s cell (skipped when it is the failed aimed one); None when neither routes | 150-173 |
| A* step cost | 10 straight, 14 diagonal; a step INTO a cell whose center is in the zone costs `base*7/10` | 186-187, 208-218 |
| `point_in_walkable_cell` | `cell_holding(grid_origin, p)` walkable | 239-241 |
| `reconstruct` | cells back from the goal; anchors via `cell_anchor`; the raw `from` replaces the first anchor only where `segment_clear(from, next)`, the raw `to` the last only where `segment_clear(last kept, to)`; then each segment gets `segment_corners`; then `simplify_polyline` | 268-315 |
| `segment_corners` | none when clear, else `elbow`, else `pixel_detour`, else none | 320-328 |
| `DETOUR_MARGIN` | `CELL_SIZE` (4) | 332 |
| `pixel_detour` | 4-neighbour BFS over open pixels (b itself allowed) in the box of a,b grown by 4 and clipped to the canvas; then pulled straight greedily (farthest clear point) | 339-390 |
| `elbow` | `(b.x, a.y)` then `(a.x, b.y)`: the first walkable corner with both halves clear | 396-405 |
| `segment_clear` | every `segment_pixels` pixel strictly between the ends is walkable | 409-413 |
| `simplify_polyline` | drop a collinear corner (`dx_in*dy_out == dy_in*dx_out`) unless both halves are clear and the merged segment is not | 418-440 |

Tie order. A* uses Rust's `BinaryHeap`, so nodes equal in `(f, g)` pop in the
order its push and pop give, and that order picks between equal-cost routes. Push:
append, then `sift_up(0, old_len)`, stopping when the element is `<=` its parent.
Pop: take the last element, and if any remain, swap it into the root and
`sift_down_to_bottom(0)`: move the hole to the greater child (the right one when
`left <= right`) down to the bottom (a lone left child at `end - 1` included), then
`sift_up(start, pos)`. Source:
https://github.com/rust-lang/rust/blob/main/library/alloc/src/collections/binary_heap/mod.rs.
Perplexity (2026-11-26) quoted push, pop, `sift_up` and the main loop of
`sift_down_to_bottom` from that file; the lone-left-child step after the loop
(`if child == end - 1 { hole.move_to(child) }`) is from the planner's knowledge of
the same file, not quoted, and Task 2's heap test depends on it. Go's
`container/heap` pops differently, so it gives other routes where costs tie.

## 5. Legs (walk/mod.rs, pose/mod.rs)

| Name | Rule | Line |
|---|---|---|
| `WalkLeg` | `started_at`, frozen `profile`, frozen `from` | walk/mod.rs:58-65 |
| `WalkState` (part A fields) | `entry`, `exit`, `walk_path` (this frame's route, None on a frame that isn't walking) | walk/mod.rs:147-173 |
| `Settle` | None, End(seat) appended, Start(seat) prepended, Both | walk/mod.rs:496-528 |
| `LegPlan` | from, to, settle, intent | walk/mod.rs:532-538 |
| `snapshot_leg_profile` | `timed(routed_profile(...))` | walk/mod.rs:562-570 |
| `routed_profile` | `route_jittered(from, to)` then `walk_profile(measured_leg_len(path, settle), intent, id)`: the ROUTED length, or the sprite pops | walk/mod.rs:575-583 |
| `settle_len(approach, seat)` | `octile_distance`, 0 without a seat | walk/mod.rs:611-613 |
| `measured_leg_len(route, settle)` | `octile_path_len(route) + settle_len(first, start) + settle_len(last, end)`, at least 1 | walk/mod.rs:618-622 |
| `JITTER_MAX_PX`, `JITTER_SPAN` | 4, 9 | pose/mod.rs:678-679 |
| `jitter_aim(id, p)` | `h = id.raw()`; `x + (h % 9 - 4)`, `y + ((h >> 16) % 9 - 4)`, saturating at 0 | pose/mod.rs:686-695 |
| `route_jittered` | `router.route(mask, from, to, jitter_aim(id, to))`; every leg goes through it | pose/mod.rs:700-708 |
| `desk_approach_cell(desk)` | chair = `desk_walk_anchor_facing(at, facing, inner)`; `approach_point(Desk, chair, chair, facing)`; the chair itself is the "no approach" sentinel, so None | pose/mod.rs:147-157 |
| `desk_leg_endpoint(desk)` | `(approach, Some(chair))`, or `(chair, None)` when boxed in | pose/mod.rs:168-174 |
| `DESK_APPROACH` | N, E, W (no south front) | Go `layout/decor.go:109-111` |

## 6. The entry walk

| Rule | Line |
|---|---|
| `AgentSlot.arrived_at`: the entry walk's anchor, set as the slot takes a desk; None seats it from its first frame | core:state/mod.rs:334-336 |
| `ENTRY_ANIMATION_MS` = 4000: the entry walk is armed only while `elapsed_ms(now, arrived_at) < 4000`; once armed it runs to the end by physics | pose/pure.rs:52-61 |
| from `layout.door_threshold` (Go `Scene.DoorThreshold`, scene.go:130-131, set at compute.go:398) to the desk approach, `Settle::End(chair)`, intent Entry, `started_at = arrived_at` | pose/mod.rs:353-387 |
| armed once (`walk.entry.is_none()`), kept after arrival until a new layout | pose/mod.rs:368, walk/mod.rs:243-249 |
| walking while `!walk_arrived(profile, elapsed)`; then the state's pose | pose/mod.rs:389-416 |
| Running → SeatedTyping; RequiresAction → SeatedIdle; Idle → wander (part B; part A sits it) | pose/mod.rs:414-470 |
| the local office walks in every slot it seats, startup included | core:state/reducer/mod.rs:1371-1372, 1291-1293 |

## 7. The exit walk and its timing

| Rule | Line |
|---|---|
| `EXIT_GRACE_WINDOW` = 4500 ms: the reducer reaps an exiting slot after it | core:state/reducer/mod.rs:25 |
| `EXIT_BUDGET_MARGIN_MS` = 300 | pose/mod.rs:133-135 |
| `exit_elapsed_ms(p, e)`: budget = 4500 - 300 = 4200; if `duration + pause > budget`, `max(e * duration / max(budget,1), e)`, else `e` | pose/mod.rs:209-225 |
| armed once when `exiting_at` is first seen; `started_at = exiting_at` | pose/mod.rs:267-303 |
| `from`: where it was last drawn walking (history), else the desk anchor (chair) | pose/mod.rs:270-279 |
| from the chair: route from the desk approach with `Settle::Start(chair)`; else from `from`, no settle | pose/mod.rs:280-284, 322-328 |
| to `door_threshold`, intent Exit | pose/mod.rs:263, 285-295 |
| gone (no pose) once `walk_arrived(profile, exit_elapsed_ms(profile, elapsed))` | pose/mod.rs:310-316 |
| the door-cosmetic check stays uncompressed | pose/mod.rs:214-216, floor/mod.rs:284-304 |

Go today: `internal/tuios/mapping.go:10-12` `exitGrace = 4500 * time.Millisecond`,
deleted in `Merge` at line 76 once `now - ExitingAt >= 4.5 s`; the source runs
`Merge` on events and on a 500 ms ticker, so a slot goes between 4.5 s and about
5 s after `ExitingAt`. With the compression the walker reaches the door by 4.2 s
and stands there for its pause; the slot goes during or after it.

## 8. A cancelled walkout

| Rule | Line |
|---|---|
| on the non-exiting path, an exit leg still held is taken and the entry dropped; re-enter from the door when the (compressed) exit had arrived, else from where it was last drawn (or the door); `started_at = now` | pose/mod.rs:175-207, 344-367 |

tuios-office never clears `ExitingAt` (`mapping.go` `leave`), but a deleted slot
whose id is made again in the same source pass is never seen absent, so its stale
legs reach the non-exiting path. This rule turns that into a walk in.

## 9. Per-floor state

| Rule | Line |
|---|---|
| each floor owns its router, pose history, walks, door clamp | floor/mod.rs:144-176 |
| a new layout (the frame layout's memo key changes): `router.new_layout(corridor)`, history cleared, walks relaid (fresh); the first layout counts | floor/mod.rs:236-268, walk/mod.rs:243-249 |
| eviction runs against the FULL live scene | floor/mod.rs:270-277, 460-465 |
| a floor draws the agents holding a desk on it, exiting ones included | floor/mod.rs:1211-1217, 1262-1281; sim/mod.rs:353-357 |
| `PoseHistory`: set to the drawn point on a walking (or waypoint) frame, forgotten on any other | pose/mod.rs:89-124, 235-249 |
| `walk_path` cleared at the start of each derive, set only by a walking frame | pose/mod.rs:241-245, 665 |
| only the shown floor steps | walk/mod.rs:294-302 (comment), floor/office.rs |

## 10. Floor moves

| Rule | Line |
|---|---|
| reference seat_unseated gives each it seats `arrival(slot)` | core:state/mod.rs:811-842 (840) |
| set_capacities walks in whoever takes a desk from `now` | core:state/mod.rs:794-800 |
| Go `SeatUnseated` also moves an agent down to a free desk on a lower floor (owner's rule), stamping `ArrivedAt = arrival(sl)` | Go `internal/agent/seat.go:28-73` (70) |
| the source seats with `arrival = now` after each Merge, and `SetCapacities(caps, now)` | Go `internal/tuios/source.go:508`, `:310`; `agent/seat.go:8-15` |
| the old floor's projection no longer holds the agent, so it is not drawn there; the new floor finds an arrival and walks it in from the elevator | floor/mod.rs:1211-1217 with §6 |

## 11. Drawing a walker (sim/mod.rs `resolve_characters`, sim/anchors.rs, sim/seat.rs)

| Rule | Line |
|---|---|
| a person's walks: Walking, WalkingBack, WalkingCoffee | sim/mod.rs:914-922 |
| settle view: `settle_seat(to)` else `settle_seat(from)`; a home desk's seat is its walk anchor | sim/mod.rs:1094; seat.rs:253-268 |
| desk view: facing North → Back, else Front | seat.rs:130-140 |
| `settle_walk`: Front `(false, false)`, Back `(true, false)` as `(going_back, flip)` | seat.rs:207-216 |
| desk seat sort row: `pos.y` (a desk chair is not seated furniture) | seat.rs:111-128, 223-230 |
| no settle: `going_back = |dy| > |dx| && dy < 0`; `flip = to.x < from.x` | sim/mod.rs:1095-1101 |
| piece: going_back → WalkingBack (always wins), coffee → WalkingCoffee (part B), else Walking | sim/mod.rs:1102-1110 |
| `walk_frame(travelled, anim, stride)`: `travelled * frames / (stride * 10) % frames` | pose/pure.rs:44-50 |
| bundled strides: walking, walking_back, walking_coffee: 8 frames, frame_ms 220, stride 24 | Go `assets/pack.toml:215-236` |
| sort row: the settle seat's, else `walker_top_left.y + WALKING_Y_OFF` (before the fit) | sim/mod.rs:1116-1119 |
| `walking_top_left(p)`: `(p.x - 8/2, p.y - 12)`, saturating at 0 | anchors.rs:28-33 |
| glow none, `seat_desk` none, not seated, `breathes: false` | sim/mod.rs:1121-1130 |
| one fit for every arm, on the frame blitted: `inside_insets(TopLeft)`; badge anchor `(x + w/2, y)` with no ceiling for a walker; breath after the fit, walkers none | sim/mod.rs:1143-1160; anchors.rs:78-104, 134-139 |
| cues: `planted_foot` only (no z, no mark while walking) | sim/mod.rs:1131-1138 |
| effects order: dust, cap, z, mark | sim/mod.rs:840-865 |
| `planted_foot(frame, frames, flip)` = `(frame*2 >= frames) as usize ^ flip` | effects.rs:105-110 |
| dust cell: `(top_left.x + (6 if foot 0 else 1), top_left.y + 12)`, theme `walking_dust` at alpha 0.45 | effects/look.rs:239-256 |
| dust paints beneath the sprite, the rest over it | effects.rs:45-47; pixel_painter/drawable.rs:303-305 |
| cap on a mirrored frame: brow x = `w - 1 - head.x`; the cap's cells mirror (`x = brow.x - dx`) | sim/mod.rs:867-890; effects/look.rs:327-332 |
| a desk's screen glows only while its occupant's pose is SeatedTyping (exiting excluded) | sim/mod.rs:379-391 |
| the tower and falling sheet follow the desk's occupant whatever its pose; `sheet_fall` is set regardless of tier | sim/mod.rs:787-819 (811-813) |

Go today: `figure/place.go:30-31` says a placement is never mirrored, `:55-82`
draws everyone at a desk and skips leavers (`deskOf`, line 76-81). `figure.Cache`
already keys `Pose.Flip` (`figure/cache.go:12-20, 82-89`). `theme.EffectColors`
already has `WalkingDust` (`theme/generated.go:103`).

## 12. The elevator door (sim/anchors.rs)

| Rule | Line |
|---|---|
| `DOOR_TRANSITION_MS` = 200 | 178-181 |
| door frame = max over agents' windows (0 shut, 1 half, 2 open) | 183-199 |
| an arrival's window: from `arrived_at` (not while exiting) for `door_anim_max_ms`, or `ENTRY_ANIMATION_MS` while that is 0; a leaver's: from `exiting_at` for `EXIT_GRACE_WINDOW`; only while `0 <= elapsed < total` | 225-258 |
| `door_at(e, total)`: `e < 100` → 1; `e < 200` → 2; `e + 200 > total`: remaining `< 100` → 0, else 1; otherwise 2 | 260-279 |
| only agents whose leg walks the door: no walk state yet, or the leg (exit when exiting, else entry) is not INSTANT | sim/mod.rs:420-425; walk/mod.rs:212-218 |
| `door_anim_max_ms`: the largest in-flight entry or exit `duration + pause` (raw elapsed); arrived legs count 0 | floor/mod.rs:279-304 |
| it is read before the step and recomputed after it | floor/mod.rs:747, 364-372 |
| door art frames: door, door_half, door_open | Go `assets/pack.toml:350-354` |

Go today: `paint/fixtures.go:49-51` always blits the door's first frame.

## 13. Tests to port

Reference names, the Go names the plan gives them, and the task.

| Reference | Line | Go test | Task |
|---|---|---|---|
| progress tests `of_rounds_down`, `of_is_done_from_the_total_on`, `nearest_saturates_what_is_not_a_ratio`, `of_survives_a_total_the_scale_would_overflow`, `segment_pixels_are_every_position_a_walk_lands_on`, proptests | physics.rs:421-520 | `TestLegOf…`, `TestLegNearest…`, `TestSegmentPixels…`, `TestTheWalkStaysInsideItsEndpoints` | 1 |
| `the_people_s_walk_profiles_are_pinned` (digest 0xd201_4d4b_4be1_5652) | physics.rs:577-615 | `TestThePeoplesWalkProfilesArePinned` | 1 |
| `the_people_s_walk_progress_is_pinned` (digest 0x3492_d826_2471_18b0) | physics.rs:617-630 | `TestThePeoplesWalkProgressIsPinned` | 1 |
| speed/pause range, variance, independence; triangular, trapezoidal; progress at 0, half, decel, plateau; arrived; zero length; commute vs wander; exit commute; wander out/back | physics.rs:636-933 | same subjects | 1 |
| `prop::walk_progress_is_monotone_and_saturating`, `regime_boundary_lengths_keep_the_invariants` | physics.rs:941-1010 | `TestWalkProgressIsMonotoneAndSaturating` (a fixed sweep) | 1 |
| `octile_cost_is_the_shared_diag_straight_formula` | pathfind/tests.rs:655-672 | `TestOctileCostIsTheSharedFormula` | 1 |
| `path_len_*` | walk/tests.rs:21-47 | `TestOctilePathLen` | 1 |
| `on_route_starts_and_ends_where_the_leg_does`, `on_route_never_walks_back` | pose/tests.rs:1959-1996 | same | 1 |
| pathfind tests (list in Task 2) | pathfind/tests.rs:9-806 | Task 2 | 2 |
| `settle_collapses_a_seat_pair_and_gives_it_back` | walk/tests.rs:443-458 | not ported: Go's `Settle` is the pair itself | - |
| `snapshot_leg_profile_measures_the_routed_leg_plus_settles` | walk/tests.rs:460-513 | `TestALegsProfileMeasuresTheRoutedLegPlusItsSettle` | 3 |
| `desk_approach_cell_is_never_inside_the_blocked_desk` | pose/tests.rs:976-1032 | same name | 3 |
| `the_entry_walk_keys_on_arrival_not_age` | pose/tests.rs:71-107 | walk half Task 4, door half Task 8 | 4, 8 |
| `multi_segment_path_maps_progress_to_segment_via_octile_distance` | 471-499 | same | 4 |
| `at_waypoint_pose_records_position_to_history` (its seated half) | 501-523 | `TestASeatedDrawForgetsWhereItWalked` | 4 |
| `derive_with_routing_returns_none_without_a_desk_in_the_layout` | 525-537 | `TestNoPoseWithoutADeskInTheLayout` | 4 |
| `requires_action_state_stays_seated_and_lets_the_bubble_say_so` | 539-559 | `TestRequiresActionStaysSeated` | 4 |
| `nearer_desk_arrives_before_farther_desk` | 740-775 | same | 4 |
| `five_same_created_at_agents_have_distinct_entry_durations` | 777-806 | same | 4 |
| `entry_walk_coordinates_are_continuous` (MAX_FRAME_STEP_PX 20, 150 frames) | 918-974 | same | 4 |
| `desk_entry_routes_around_the_desk_then_settles_onto_the_chair` | 1034-1071 | same | 4 |
| `route_walking_pose_straight_leg_is_drawn_at_the_lerp_and_records_its_route` | 1841-1886 | same | 4 |
| `route_walking_pose_measures_travelled_along_the_whole_route` | 1928-1957 | same | 4 |
| `under_still_no_walk_is_drawn` (its "in" and "out") | 2163-2261 | `TestUnderStillNoWalkIsDrawn` | 4 ("in"), 5 ("out") |
| `only_a_walking_frame_records_a_route` (on the entry walk) | 2285-2309 | same | 4 |
| `exit_profile_snapshotted_once_not_on_subsequent_calls` | 808-834 | same | 5 |
| `exit_far_completes_before_grace_window_no_vanish` | 836-890 | same | 5 |
| `exit_uses_commute_speed_faster_than_wander` | 892-916 | same | 5 |
| `exit_walk_coordinates_are_continuous` (200 frames) | 1152-1163 | same | 5 |
| `exit_from_desk_rises_off_the_chair_via_the_approach_cell` | 1165-1208 | same | 5 |
| `a_resurrect_after_the_walkout_arrived_re_enters_through_the_door` | 1998-2042 | same | 5 |
| `a_resurrect_mid_walkout_re_enters_from_the_live_position` | 2044-2089 | same | 5 |
| `the_resurrect_check_reads_the_same_compressed_clock_as_the_exit_render` | 2487-2554 | same | 5 |
| `a_walk_steps_by_the_ground_it_covers` | pose/pure/tests.rs:309-327 | same | 6 |
| `a_walking_person_never_slides` | pose/pure/tests.rs:247-307 | same | 6 |
| `a_base_walker_keeps_the_standing_figure` | pose/pure/tests.rs:329-377 | same | 6 |
| `a_walker_s_dust_rises_under_its_planted_foot` | pose/pure/tests.rs:379-414 | same | 6 |
| `the_planted_foot_changes_at_the_halfway_strike` | pose/pure/tests.rs:416-436 | same | 6 |

Test fixtures in pose/tests.rs: `layout()` = `compute(full(120, 96), Some(4), 0)`
(40-42); `running_slot` (44-63, id `from_transcript_path("/snap.jsonl")`, Running
Edit); `entry_slot` (65-69, Idle); `exiting_slot` (694-699, state from
`exiting_at - 30 s`, id `"/exit/slot.jsonl"`); `near_far_desk_indices` (701-738,
distance from the door to `desk.at + (6, 4)`, far ≥ 1.5 × near); the clock
`UNIX_EPOCH + 1_700_000_000 s`. `AgentId::from_transcript_path(p)` is
`from_parts("claude-code", p)` on Unix (core:id.rs:75-77), the same hash as Go's
`agent.FromParts` (Go `internal/agent/id.go:27-39`).

pathfind/tests.rs fixtures: `make_layout()` = `compute(full(160, 200), Some(4), 0)`
(5-7); `sealed_like` (421-426); `offset_field()` = a 64×64 open mask whose routed
area is `Bounds{5, 3, 48, 48}` (428-442); `new_open(w, h)` routes the whole canvas
(walkable.rs:30-41).

## 14. Not in part A

| What | Where | Why |
|---|---|---|
| wander (`advance_wander`, `WanderState`, waypoints, dwell, spot claims, aimless destinations) | walk/mod.rs:23-488; pose/pure.rs:18-347 | part B |
| snap-back walks (`SNAP_BACK_MS` 900, `SNAP_BACK_MIN_DIST` 8) | pose/mod.rs:126-132, 473-559 | part B: only a wander puts an agent away from its desk when its state changes |
| pointer lift and drop (`Lifted`, `lifted_pose`, `landing`) | walk/mod.rs:170-184; pose/mod.rs:562-627 | part B |
| waypoint seats in `settle_seat`, `Seat::at_waypoint` | seat.rs:84-205, 253-261 | part B: part A legs end and start only at desk chairs |
| coffee carrying (`WalkingCoffee` pick, `CoffeeState`) | sim/mod.rs:1076-1084 | part B (pantry trips) |
| `snap_point_to_walkable`, `snap_point_where` | pathfind/mod.rs:243-266 | used only by landing and creatures |
| `moves_off_beat`, `next_change` wakes | floor/mod.rs:764-774; sim/mod.rs:62-81 | the Go TUI repaints every 1/30 s regardless |
| `a_route_turns_on_the_open_pixel_nearest_a_blocked_centre`, `cell_holding_maps_pixel_to_cell`, `cell_center_is_midpoint_of_cell` | pathfind/tests.rs:445-477, 702-731 | already covered by Go `layout/coarse_test.go` (`TestCellCentreAndAnchor`, `TestCellHoldingIsNoneWestOrNorthOfTheOrigin`) |
| `every_aimless_wander_destination_is_routable_from_its_home_desk` | pathfind/tests.rs:246-308 | part B |
| frame-by-frame image comparison | | controller's call: needs a Rust build |

## 15. Go parity hazards

- f32 arithmetic. The digests in §13 pin every profile and progress bit for bit.
  Go may fuse `x*y + z` into one FMA on some architectures. An explicit
  `float32(...)` conversion around a product prevents it
  (https://go.dev/ref/spec#Floating_point_operators). Wrap every product that
  feeds an add or subtract (`SPEED_MULT_MIN + t*(MAX-MIN)`, `2*t_a + t_c`,
  `d_a + v*(t - t_a)`, `l - 0.5*a*dt*dt`). Keep the f32 values in `float32`, take
  `sqrt` as `float32(math.Sqrt(float64(x)))` (correctly rounded), and round as
  `math.Round(float64(x))` (half away from zero, as Rust's `round`).
- Float to integer. Go's conversion of NaN or an out-of-range float is
  implementation-defined (https://go.dev/ref/spec#Conversions). `nearest` must
  test NaN, negative and over-1000 itself.
- u128. `steps` multiplies a u64 by 1000: use `math/bits.Mul64` and `bits.Div64`
  (the quotient is below 1000, so `hi < total` holds).
- Points. Go's `layout.Point` holds ints. Where the reference saturates a u16 at 0
  (`walking_top_left`, `jitter_aim`), clamp at 0.
- Heap. §4's tie order: port Rust's push and pop on a slice, not `container/heap`.
