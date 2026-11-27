# Movement part B: notes from the reference

What pixtuoid does for the idle wander, the snap-back, coffee, chitchat and the
figures away from their desks, with file and line for every value, rule and test
the plan's tasks port. Implementers take values from here and never re-derive
them.

Reference: `/home/markis/src/pixtuoid` at d2b74bb1. Paths are under
`crates/pixtuoid-scene/src/` unless they start `core:` (for
`crates/pixtuoid-core/src/`). Reading only: never build or run any of it. Go paths
are tuios-office's own, at c323b91. Part A's notes
(`2026-11-26-movement-a-notes.md`) hold the physics, legs, entry, exit and door;
this file cites them as "A §N".

## 1. Motion tiers

| Rule | Where |
|---|---|
| Calm: "A figure's walks keep Full's pace" | anim.rs:82-85 |
| Still: "No idle wander sets off, a walk set off ends where it's going the frame it starts ..., and one already under way finishes" | anim.rs:86-89 |
| the Seated arm sets off nothing where `!motions_take_time()`, but still counts the cycle and moves the phase clock | walk/mod.rs:335-342 |
| the walk back is `planner.timed(back)` at the dwell's end, so Still makes it INSTANT and the agent sits at once (`walk_arrived(INSTANT, 0)`) | walk/mod.rs:381-389 |
| a snap-back set off under Still is INSTANT, arrived at once, so the state's seated pose shows | pose/mod.rs:502-512 with A §1 (`Planner::timed`) |

Go: `walk.planner.timed` already returns `physics.Profile{}` under `clock.Still`
(`internal/scene/walk/leg.go:52-60`).

## 2. Wander timing and personality (pose/pure.rs)

| Name | Value / rule | Line |
|---|---|---|
| `STALE_RESUME_GAP_BASE_MS` | 7_000 | 21 |
| `STALE_RESUME_GAP_RANGE_MS` | 6_000 | 23 |
| `WANDER_WALK_EST_MS` | 3_500 | 27 |
| `WANDER_DWELL_EST_MS` | 18_000 (also the aimless dwell) | 29; walk/mod.rs:330 |
| `stale_resume_gap_ms(id)` | `7000 + (id >> 16) % 6000` | 67-69 |
| `PHI3_GAMMA` | 0xd1b5_4a32_d192_ed03 | 72 |
| `jittered_dwell(window, id, tag)` | `base + splitmix64(id ^ tag) % max(range, 1)` | 77-80 |
| `dwell_ms(kind, id)` | `jittered_dwell(furniture_def(kind).dwell, id, PHI3_GAMMA)` | 85-87 |
| `seated_dwell_ms(id)` | `jittered_dwell(desk_furniture_def().dwell, id, GOLDEN_GAMMA)` | 90-92 |
| `est_wander_cycle_ms(id)` | `seated_dwell_ms + 2*3500 + 18000` | 96-98 |
| `TRIP_CHANCE_SPAN_PCT`, `AIMLESS_PREF_SPAN_PCT` | 36, 51 | 110-111 |
| `personality_for(id)` | `trip = 25 + id % 36`; `aimless = (id >> 8) % 51` | 114-120 |
| `takes_trip(id, n)` | `(id ^ n*GOLDEN_GAMMA) % 100 < trip` (wrapping multiply) | 124-128 |
| `is_aimless_cycle(id, n)` | `(id ^ n*SPLITMIX64_M1) % 100 < aimless` | 132-136 |
| `waypoint_index_for_cycle(id, n, len)` | `spread(id ^ n, len)` (0 when len is 0) | 144-146; lib.rs:165-171 |
| `aimless_wander_seed(id, n)` | `id ^ n*PHI3_GAMMA` | 192-194 |
| `GOLDEN_GAMMA` | 0x9e37_79b9_7f4a_7c15 (Go `rng.GoldenGamma`) | lib.rs:121 |
| `MURMUR64A_M` | 0xc6a4_a793_5bd1_e995 | lib.rs:123 |
| `SPLITMIX64_M1` | 0xbf58_476d_1ce4_e5b9 | core:id.rs:23 |
| `splitmix64` | Go `rng.SplitMix64` | core:id.rs:16-20 |

Dwell windows (`base`, `range`) as the Go table already holds them
(`internal/scene/layout/decor.go`, `Def`; reference layout/decor.rs:486-700):
Couch, MeetingSofa, MeetingChair 20000+20000; Pantry 10000+8000; PhoneBooth,
StandingDesk 8000+22000; VendingMachine, Printer 4000+4000; IslandStand
9000+9000; SnackShelf 5000+5000; Desk 15000+15000. Exclusive: Couch, PhoneBooth,
StandingDesk, MeetingSofa, MeetingChair, IslandStand, Desk; shareable: Pantry,
VendingMachine, Printer, SnackShelf.

Computed pins (the planner ran the formulas above in a scratch Go program, never
Rust): `seated_dwell_ms(ID(0))` 27535, `dwell_ms(Couch, ID(0))` 24112,
`dwell_ms(Pantry, ID(0))` 14112, `est_wander_cycle_ms(ID(0))` 52535,
`seated_dwell_ms(ID(42))` 20413, `dwell_ms(Couch, ID(42))` 38107;
`personality_for(ID(100))` = (53, 0), `personality_for(ID(65573))` = (42, 1);
`takes_trip(ID(100), 0)` true, `takes_trip(ID(100), 1)` false (77 >= 53),
`takes_trip(ID(199), 0)` false (99 >= 44); `is_aimless_cycle(ID(25600), 0)` true
(0 < 49), `is_aimless_cycle(ID(65573), 0)` false (73 >= 1);
`waypoint_index_for_cycle(ID(10), 3, 4)` 1; `stale_resume_gap_ms(ID(0x30000))`
7003.

## 3. Wander destinations (pose/pure.rs)

`pick_aimless_dest(layout, seed, home_desk)` (201-268):

| Step | Rule | Line |
|---|---|---|
| window strip | `Bounds{cubicle_band.x, top_margin + 1, cubicle_band.width, 10}` | 202-207 |
| zones, weights | window strip 30; pantry bounds (else the strip) 25; corridor 20; cubicle band 15; meeting room 0's bounds (else the strip) 10; total 100 | 208-215 |
| roll | `((seed >> 32) as u16) % 100`; walk the first four zones subtracting weights, the remainder lands in the last | 216-229 |
| routable | `is_walkable(x, y) && reachable.reaches((x, y))` | 232-233 |
| samples | i in 0..32: `h = (seed + i*GOLDEN_GAMMA) * MURMUR64A_M` (wrapping); `x = zone.x + (h as u16) % max(zone.w, 1)`, `y = zone.y + ((h >> 16) as u16) % max(zone.h, 1)`; the first routable wins | 234-244 |
| fallback | corridor `c`: `base_x = c.x + (seed as u16) % max(c.w, 1)`, `mid_y = c.y + c.h/2`; d in 0..c.w: east `base_x + d` then west `base_x - d` (saturating at 0), each only inside `[c.x, c.x + c.w)` and routable | 249-263 |
| last resort | `desk_walk_anchor_facing(desk.at, desk.facing, inner)` | 267 |

`SpotClaims` (276-293): a set of waypoint indices; `claim` is idempotent, `holds`
tests membership.

`resolve_wander_target(id, n, layout, origin, claimed)` (302-347):

1. `is_aimless_cycle(id, n)` → aimless: `dest = pick_aimless_dest(layout, aimless_wander_seed(id, n), origin)`.
2. `first = waypoint_index_for_cycle(id, n, len)`; probe `(first + step) % len` for
   step in 0..len, the first not claimed; none → aimless (as 1).
3. `dest = approach_point(wp.kind.furniture(), wp.pos, origin.at, wp.facing)`
   (Go `s.ApproachPoint(wp.Kind.Kind(), wp.Pos, desk.At, wp.Facing)`); `dest == wp.pos`
   (the no-approach sentinel) → aimless.
4. `seat = seated_foot_cell(wp.kind.furniture(), wp.pos, inner)` (Go
   `layout.SeatedFootCell`): set for OccupiesPos kinds (Couch, MeetingSofa,
   MeetingChair at `pos + (0, 5)`; IslandStand at `pos`), none for obstacles.
5. Named `{wp_idx, kind, seat}` at `dest`.

`WanderKind::carries_coffee`: named and kind Pantry (walk/mod.rs:111-119).

## 4. The wander machine (walk/mod.rs)

| Name | Rule | Line |
|---|---|---|
| `WanderPhase` | Seated; WalkingOut(out profile); AtWaypoint(back profile, untimed); WalkingBack(back profile, timed) | 23-35 |
| `WanderState` | `cycle_n`, `phase`, `phase_started_at`, `target`, `last_advanced_at` | 122-143 |
| default | cycle 0, Seated, both instants the epoch sentinel, target aimless at (0,0) | 186-209 |
| relaid (new layout) | fresh, as default | 241-249 |
| claims | snapshotted before the agent's own state: every OTHER agent whose phase is not Seated and whose target is named and `furniture_def(kind).exclusive` | 284-287, 475-488 |
| fresh | `phase_started_at + 1 ms <= slot.state_started_at` | 292 |
| stale resume | `last_advanced_at != epoch && now - last_advanced_at > stale_resume_gap_ms(id)` (ms truncated; a backward clock is not stale) | 303-307 |
| bootstrap (fresh or stale) | `phase = Seated`, `cycle_n = elapsed_ms(now, state_started_at) / est_wander_cycle_ms(id)`, `phase_started_at = now`; the target is left as it was | 309-321 |
| `may_transition` | `now > last_advanced_at` | 323 |
| `elapsed_phase` | `elapsed_ms(now, phase_started_at)` (saturating at 0) | 325 |
| dwells | `seated_dur = seated_dwell_ms(id)`; `dwell_dur = dwell_ms(kind)` when named, else 18000 | 327-331 |
| Seated | when `may && elapsed >= seated_dur`: Still, or `!takes_trip(id, cycle_n)`, or no waypoints → `cycle_n += 1`, `phase_started_at += seated_dur`; else `target = resolve_wander_target(id, cycle_n, layout, desk, claims)`, `(from, chair) = desk_leg_endpoint(desk)`, `phase = WalkingOut(snapshot_leg_profile(from → target.dest, Settle(start: chair, end: target.seat), WanderOut))`, `phase_started_at += seated_dur`. Progress 0 | 334-366 |
| WalkingOut | progress `walk_progress(p, elapsed)`; when `may && walk_arrived(p, elapsed)`: `back = snapshot_back_profile` (untimed), `phase = AtWaypoint(back)`, `phase_started_at += duration + pause`, progress 0 | 368-378, 437-452 |
| AtWaypoint | when `may && elapsed >= dwell_dur`: `phase_started_at += dwell_dur`; `back = timed(back)`; `walk_arrived(back, 0)` → sit down (total 0), else `phase = WalkingBack(back)`. Progress 0 | 380-391 |
| WalkingBack | progress; when `may && arrived`: sit down with `duration + pause` | 393-401 |
| sit down | `cycle_n += 1`, target kind aimless (dest kept), `phase = Seated`, `phase_started_at += total` | 455-462 |
| record | when `may`: `last_advanced_at = now` | 404-406 |
| frame | the phase, its progress, `target.dest`, `target.kind` | 410-424 |
| back profile | `routed_profile(target.dest → desk approach, Settle(start: target.seat, end: chair), WanderBack)`, untimed | 588-607 |
| `routed_profile` | the untimed half of `snapshot_leg_profile` (A §5) | 572-583 |

## 5. Poses from the wander (pose/mod.rs)

| Rule | Line |
|---|---|
| the history records where an agent was last drawn walking OR at a waypoint; any other draw forgets it | 89-124, 246-248 |
| `routed_pose` returns the pose and where it is drawn (`None` forgets); a pose of `None` (no desk, walked out) leaves the history alone | 235-260 |
| after the exit, the cancelled walkout and the entry (A §6-8): Running → SeatedTyping, RequiresAction → SeatedIdle, Idle → `advance_wander` | 414-419 |
| WalkingOut: `route_walking_pose(from: desk approach, to: dest, Settle(start: chair, end: seat))`, no coffee | 425-442 |
| AtWaypoint: `Pose::AtWaypoint{wp, kind}` when named, `Pose::AimlessAt{dest}` when aimless; drawn at `seat.unwrap_or(dest)` | 443-449; walk/mod.rs:102-109 |
| WalkingBack: `route_walking_pose(from: dest, to: desk approach, Settle(start: seat, end: chair))`, carrying coffee when `carries_coffee` | 450-467 |
| Seated: `SeatedIdle`, drawn nowhere | 468 |
| `route_walking_pose` with both settles appends the end first, then prepends the start, each unless already there | 646-659 |

Go today: `walk.Pose` is `{Walking, Segment}` (`internal/scene/walk/floor.go:14-18`);
`derive` sits every staying agent once its entry is over
(`internal/scene/walk/pose.go:28-63`); `routeWalkingPose` clones the route and then
`slices.Insert`s (a second copy) (`pose.go:172-199`).

## 6. The snap-back (pose/mod.rs)

| Name | Rule | Line |
|---|---|---|
| `SNAP_BACK_MS` | 900: the arm window after the state change; not a render cap | 129 |
| `SNAP_BACK_MIN_DIST` | 8 px, manhattan, from the CHAIR (`desk_walk_anchor_facing`) | 132, 495-500 |
| claim release | a Running or RequiresAction agent's target kind becomes aimless | 473-477 |
| armed already | `snap_back.started_at == slot.state_started_at` | 488-489 |
| arm | otherwise drop the old leg; if `elapsed_ms(now, state_started_at) < 900` and the history holds `prev` at least 8 px from the chair: `snapshot_leg_profile(prev → desk approach, Settle::End(chair), SnapBack)`, `started_at = state_started_at`, `from = prev` | 490-519 |
| walk | `elapsed_ms(now, started_at)`; arrived → leg dropped, the state's seated pose; else `route_walking_pose(from: the frozen prev, to: desk approach, Settle::End(chair))`, pure physics, no compression | 521-559 |
| gait | SnapBack: 0.65 octile/ms cruise × speed mult, accel 2.0e-3 (A §2) | physics.rs:33, 40 |

## 7. Drawing away from the desk (sim/seat.rs, sim/anchors.rs, sim/mod.rs)

Seat model (sim/seat.rs):

| Kind | view (by facing) | `sprite_for(Seated)` | seated furniture | Line |
|---|---|---|---|---|
| HomeDesk | North → Back, else Front | Back: the pose's back view (part A's `figure.SpriteFor`), else the base | no | 130-140, 172-181 |
| Couch, MeetingSofa | North → Back, else Front | Back → `BackCouch`, else `Seated` | yes | 135-139, 182-185 |
| MeetingChair | Side, flip when West | `SideSeated`, flipped when West | yes | 144-146, 186-189 |
| Island | Side, flip when East | `Standing`, flipped when East | no | 147-149, 193-203 |
| Pantry | Front | `HoldingCoffee` | no | 150-158, 191 |
| PhoneBooth, StandingDesk, VendingMachine, Printer, SnackShelf | Front | `Standing` | no | 150-158, 193-203 |

| Rule | Line |
|---|---|
| `settle_walk()`: Front (back no, flip no), Back (yes, no), Side (no, its flip) | seat.rs:210-216 |
| `sort_row()`: seated furniture `seated_sort_row(pos)` = `pos.y + 2` (Go `layout.SeatedSortRow`), else `pos.y` | seat.rs:223-230; layout/decor.rs:821-827 |
| `render_top_left()`: seated furniture `back_couch_top_left(pos)` = `(pos.x - 4, pos.y - 7)`, else `waypoint_top_left(pos)` = `(pos.x - 4, pos.y - 12)`, both saturating at 0 | seat.rs:234-242; anchors.rs:35-40, 67-72 |
| `settle_seat(cell)`: the first waypoint whose `seated_foot_cell(kind, pos, inner) == cell` (as `Seat::at_waypoint(kind, pos, facing)`), else the home desk whose walk anchor is `cell` | seat.rs:253-268 |
| `STEP_ASIDE_DX` = sprite width + 1 = 9 | anchors.rs:109 |
| `waypoint_rank_offset_x(kind, rank)`: exclusive kinds 0; else rank 1 → +9, rank 2 → -9, any other 0 | anchors.rs:121-131 |
| `badge_anchor(top_left, size, ceiling)` = `(x + w/2, min(y, ceiling))`; no ceiling away from a desk | anchors.rs:134-140; sim/mod.rs:1150-1153 |
| breath after the fit, never moving the badge | sim/mod.rs:1154-1160 |

`resolve_characters` arms (sim/mod.rs:928-1172):

| Arm | Rule | Line |
|---|---|---|
| AtWaypoint | only where `waypoints.get(wp)` exists (else not drawn); `rank` counts this frame's earlier occupants of `wp` in agent order; `stand = stand_point(wp.kind, wp.pos, desk.at, wp.facing)` (Go `s.StandPoint`); `seat = Seat::at_waypoint(kind, stand, wp.facing)`; top-left `render_top_left() + (rank offset, 0)`; `(piece, flip) = sprite_for(Seated)`; sort row `seat.sort_row()`; frame 0; no glow; breathes; cues none (no z, no mark) | 1003-1046 |
| chitchat visitor | where `supports_chitchat(kind)`: `{venue_wp_idx(kind, wp, waypoints), agent, wp.room_id}` | 1016-1025 |
| AimlessAt | `Standing`, frame 0, unflipped, top-left `waypoint_top_left(dest)`, sort row that top-left's `y + 12` (before the fit), breathes, no cues | 1047-1071 |
| Walking: coffee | a leaver walks with coffee where the cup store holds it; every walker with coffee is a carrier this frame | 1077-1084 |
| Walking: piece | going back (away from us) → `WalkingBack` always; else carrying → `WalkingCoffee`; else `Walking` | 1102-1110 |
| the one fit | `inside_insets(TopLeft)` on the frame blitted, for every arm | 1143-1163 |
| occupied waypoints | the AtWaypoint arm's `wp` keys, this frame | 1165-1171 |
| desk screen | lit only while the occupant's pose is SeatedTyping, leavers excluded | 381-391 |
| effects | cap (subagents) only for dwellers and amblers: `character_effects` with no cues | 840-865 |

## 8. Coffee (floor/mod.rs, sim/mod.rs, effects.rs)

| Rule | Line |
|---|---|
| `CoffeeState`: one map, agent → fetch time; a key means a cup on its desk; one per office (survives floor switches) | floor/mod.rs:307-313 |
| `STEAM_WINDOW_SECS` | 120 | floor/mod.rs:319 |
| `evict_missing(scene)`: drop agents no longer in the office | floor/mod.rs:332-336 |
| `record(carriers, now)`: a new carrier is stamped `now`; a known one keeps its stamp unless `now - stamp >= 120 s` (then restamped); a backward clock keeps it | floor/mod.rs:338-358 |
| recorded in the frame epilogue, after the sim step: the desk props read the map before this frame's carriers land | floor/mod.rs:362-371; sim/mod.rs:787-818 |
| the desk's occupant: the first holding that desk who is not exiting | sim/mod.rs:1188-1195 |
| cup: present when the occupant has a stamp; Steaming while `0 <= now - stamp < 120 s`, else Cold (a backward clock reads Cold) | sim/mod.rs:801-808 |
| cup cell: the desk art's cup mark, `x = mark.left(w)` (mirrored props end there), `y = top + mark.y + 1 - h`; none past the canvas's west or north edge | sim/mod.rs:1178-1186; pack/lookup.rs:121-155 |
| steam: three puffs `STEAM_CYCLE_MS` 1800 apart a third, from the cup's top-left, only while Steaming | sim/mod.rs:822-827; effects.rs:112-126 |
| a puff: rise `phase / 125` rows, alpha `1 - phase/1800` (none under 0.15), wiggle 1 px on odd `phase / 250`, at `(x + wiggle, y - (rise + 2))`, drawn at alpha × 0.55 in the theme's coffee steam | effects/look.rs:214-237 |
| paint order on a desk: art, cup, steam, tower, sheet, front, lamp, idle screen, glow | pixel_painter/drawable.rs:266-295, 433-494 |

Go today: `paint/fixtures.go` `paintSteam` already draws the puff rule above for the
pantry counter; `art.Pack.DeskMark(facing, "cup")` holds the mark;
`paint.paintPapers` draws desk props in `art.DeskPropOverrides`.

## 9. Busy appliances

| Rule | Line |
|---|---|
| a Station fixture (VendingMachine, Printer) is busy while its waypoint is occupied this frame | pixel_painter/mod.rs:494-498; layout/roster.rs:134-142 |
| `APPLIANCE_IDLE_FRAMES` | 1 | pack/lookup.rs:207 |
| `appliance_frame_index(anim, busy, beat)`: loop = frames - 1; not busy or no loop → 0; else `1 + (beat.ms / frame_ms) % loop` | pack/lookup.rs:212-219 |

Go today: `paint/fixtures.go:162-177` (`paintStation`) blits frame 0 of every appliance.

## 10. Chitchat (chitchat.rs, display/text.rs)

| Name | Value / rule | Line |
|---|---|---|
| `TURN_MS`, `TURNS`, `CHITCHAT_TOTAL_MS` | 1500, 4, 6000 | 15-19 |
| `CHITCHAT_LINES` | 49 quips, below | 24-74 |
| `VenueKey` | `Room{floor, room_id}` or `Waypoint{floor, wp_idx}` | 80-95 |
| `ActiveChitchat::new(participants, now)` | participants sorted by raw id, deduplicated; `seed` folds them from `epoch_ms(now) * GOLDEN_GAMMA` (wrapping) by `acc.rotate_left(7) ^ id` | 109-135 |
| elapsed | `now - started_at` in whole ms; a backward clock reads as `CHITCHAT_TOTAL_MS` (expired) | 142-146 |
| expired | `elapsed >= 6000` | 138-140 |
| bubble | none when expired or nobody; `turn = elapsed / 1500`; speaker `participants[turn % len]`; line `CHITCHAT_LINES[spread(seed + turn, 49)]` | 154-166 |
| venues | Couch, Island: Group (every slot of the kind is the venue of the FIRST waypoint of that kind); Pantry, VendingMachine, Printer, MeetingSofa, MeetingChair, SnackShelf: Solo (its own index); PhoneBooth, StandingDesk: none | 187-223 |
| update | drop expired chats; group visitors by venue (a meeting slot's visitor by `Room{room_id}`, any other by `Waypoint{wp}`); venues in a total order (floor, rooms before waypoints, then id); each venue with 2 or more: its chat (made `now` if none), participants replaced, its bubble if any | 248-292 |
| bubble run | at the speaker's badge point less `2 * CELL_ROWS` (4) rows (saturating), centred over it (Align Over), within the badge's area, one span of the quip in `ui.tooltip_text`, plate `ui.tooltip_bg` | display/text.rs:119-121, 385-404 |
| only a drawn speaker's bubble shows: it needs that speaker's badge this frame | pixel_painter/mod.rs:299-306 |
| text paint order: badges, bubbles, signs | display/text.rs:254-263 |
| one map per office, keyed with the floor | floor/mod.rs:534-536 |

The lines, in order (index 0 first):
`"git push -f"`, `"// TODO"`, `"LGTM!"`, `"works on my"`, `"ship it!"`,
`"npm install"`, `"sudo !!"`, `"404"`, `"seg fault"`, `"it compiled!"`,
`"rebase time"`, `"merge pls"`, `"async await"`, `"rm -rf node_"`,
`"NaN === NaN"`, `"overflow"`, `"undefined?"`, `"coffee++"`, `"looks good"`,
`"trust me"`, `"no tests?"`, `"WONTFIX"`, `"type: any"`, `"blame git"`,
`"it's DNS"`, `"flaky test"`, `"force push"`, `"cherry-pick"`, `"off by one"`,
`"heisenbug"`, `"rubber duck"`, `"stash pop"`, `"bisect bad"`, `"hotfix!"`,
`"revert?"`, `"memory leak"`, `"cache miss"`, `"deadlock"`, `"panic!()"`,
`"unwrap()"`, `"borrow chk"`, `"CI is red"`, `"rollback!"`, `"vibe coding"`,
`"needs rebase"`, `"more coffee?"`, `"standup?"`, `"lunch?"`, `"ship friday"`.

Computed pin (scratch Go, from the rules above): participants IDs 1 and 2, started
at the Unix epoch (ms 0): seed 130, turns 0-3 say `"bisect bad"`, `"hotfix!"`,
`"revert?"`, `"memory leak"`.

Go today: `text.Layer` holds `Badges` and `Signs` (`internal/scene/text/span.go:127-160`, `Layer`, `Equal`, `Clone`);
`tui.paintText` writes badges then signs (`internal/tui/text.go:23-31`);
`runLine` pads a plated run a cell each side.

## 11. Per-floor and per-office state, and Ruling 5

| Rule | Line |
|---|---|
| walks (and so the wander) per floor; a new layout relays every walk to default | floor/mod.rs:144-176, 236-268; walk/mod.rs:241-249 |
| coffee and chitchat per office | floor/mod.rs:534-536, 307-313 |
| the stale resume exists for "its floor was off-screen ... or `now` was frozen (pause)"; the bootstrap "ALWAYS (re)start[s] the phase clock cleanly in Seated at `now`" | walk/mod.rs:294-321 |
| the snapshot tool renders one frame of a fresh session; its meeting staging relies on the bootstrap sitting every agent out its full seated dwell | crates/pixtuoid/examples/snapshot/scenes.rs:385-391 |

Go: the Engine drops a left floor's `walk.Floor` (`internal/scene/engine.go:229-238`,
`show`) and steps a fresh one for a still (`:240-251`, `walksOf`). The refimg agents-* samples use the
first six of the cast (`internal/scene/engine_test.go:60-66`), every one arrived 6 s
or more before the picture (`internal/refimg/sample.go:44-57`).

## 12. Tests to port

| Reference | Line | Go test | Task |
|---|---|---|---|
| `pantry_walk_destination_is_walkable` | pose/pure/tests.rs:46 | `TestThePantryWalkDestinationIsWalkable` | 1 |
| `dwell_ms_is_within_per_kind_range` | pose/pure/tests.rs:78 | `TestDwellIsWithinEachKindsRange` | 1 |
| `dwell_ms_varies_across_agents` | :101 | `TestDwellVariesAcrossAgents` | 1 |
| `seated_dwell_and_est_cycle_are_consistent` | :109 | `TestTheSeatedDwellAndTheCycleEstimateAgree` | 1 |
| `personality_varies_across_agents` | :122 | `TestPersonalityVariesAcrossAgents` | 1 |
| `waypoint_index_is_zero_when_no_waypoints` | :139 | in `TestWaypointIndexForCycle` | 1 |
| `stale_resume_gap_ms_varies_across_agents` | :145 | `TestTheStaleResumeGapVariesAcrossAgents` | 1 |
| `waypoint_choice_changes_across_cycles_for_same_agent` | :164 | `TestTheWaypointChoiceChangesAcrossCycles` | 1 |
| `aimless_fallback_scans_the_midline_for_a_walkable_cell` | :186 | `TestTheAimlessFallbackScansTheMidline` | 1 |
| `aimless_fallback_on_a_fully_blocked_mask_returns_the_desk_anchor` | :225 | `TestABlockedFloorAmblesToTheDeskAnchor` | 1 |
| `resolve_wander_target_falls_back_to_aimless_when_boxed_in` | walk/tests.rs:824 | `TestABoxedInWaypointAmblesInstead` | 1 |
| `wander_named_seat_is_some_iff_the_destination_is_sat_on` | walk/tests.rs:855 | `TestANamedTargetHasASeatExactlyWhenItIsSatOn` | 1 |
| `a_claimed_seat_sends_the_agent_to_the_next_seat_of_the_same_venue` | walk/tests.rs:954 | `TestAClaimedSeatSendsTheAgentToTheNextSeat` | 1 |
| `every_aimless_wander_destination_is_routable_from_its_home_desk` | pathfind/tests.rs:252 | `TestEveryAimlessDestinationIsRoutableFromItsDesk` | 1 |
| `walk_state_default_fields` | walk/tests.rs:7 | `TestAFreshWanderIsSeatedAndNeverAdvanced` | 2 |
| `fresh_idle_inits_to_seated_phase` | :242 | `TestAFreshIdleAgentStartsSeated` | 2 |
| `seated_transitions_to_walking_out_on_trip_cycle` | :259 | `TestATripCycleWalksOut` | 2 |
| `non_trip_cycle_stays_seated` | :281 | `TestANonTripCycleStaysSeated` | 2 |
| `walking_out_transitions_to_at_waypoint_on_arrival` | :309 | `TestAWalkOutArrivesAtTheWaypoint` | 2 |
| `at_waypoint_transitions_to_walking_back_after_dwell` | :342 | `TestTheDwellEndsInTheWalkBack` | 2 |
| `walking_back_arrival_increments_cycle_n_and_resets_to_seated` | :376 | `TestTheWalkBackSitsDownAndCountsTheCycle` | 2 |
| `dwell_time_independent_of_path_length` | :408 | `TestTheDwellIsIndependentOfThePathLength` | 2 |
| `arrival_pause_holds_walking_out_phase` | :516 | `TestTheArrivalPauseHoldsTheWalkOut` | 2 |
| `idempotent_same_now_does_not_mutate_state` | :561 | `TestARepeatAtTheSameNowChangesNothing` | 2 |
| `bootstrap_fast_forwards_cycle_n` | :593 | `TestTheBootstrapFastForwardsTheCycle` | 2 |
| `stale_resume_resyncs_without_replay` | :614 | `TestAStaleResumeResyncsWithoutReplay` | 2 |
| `long_dwell_never_trips_stale_resume_on_screen` | :653 | `TestALongDwellNeverTripsTheStaleResume` | 2 |
| `wander_out_profile_aims_at_the_jittered_goal_the_render_uses` | :711 | `TestTheWalkOutAimsAtTheJitteredGoal` | 2 |
| `back_profile_aims_at_the_jittered_desk_goal_the_render_uses` | :740 | `TestTheBackProfileAimsAtTheJitteredDeskGoal` | 2 |
| `wander_dest_for_pantry_is_the_home_desk_stand_point` | :771 | `TestThePantryDestIsTheHomeDesksApproachPoint` | 2 |
| `spot_claims_holds_only_exclusive_spots_of_other_agents_out_on_a_trip` | :908 | `TestSpotClaimsHoldOnlyOthersExclusiveSpots` | 2 |
| `spot_claims_ignores_a_seated_agents_stale_target` | :936 | `TestSpotClaimsIgnoreASeatedAgentsStaleTarget` | 2 |
| `only_a_walking_frame_records_a_route` (the trip) | pose/tests.rs:2288 | `TestOnlyAWalkingFrameRecordsATripsRoute` | 3 |
| `at_waypoint_pose_records_position_to_history` | pose/tests.rs:502 + pose/mod.rs:443-449 | `TestAtAWaypointTheHistoryIsWhereItIsDrawn` | 3 |
| `wander_derive_is_idempotent_within_a_frame` | :298 | `TestARepeatStepAtTheSameNowChangesNoWander` | 3 |
| `wander_legs_approach_the_desk_via_an_allowed_side_not_through_the_front` | :1074 | `TestWanderLegsApproachTheDeskFromAnAllowedSide` | 3 |
| `floor_offscreen_then_resume_does_not_replay` | :1284 | `TestAFloorResumedAfterAGapDoesNotReplay` | 3 |
| `exit_while_wandering_does_not_teleport_to_desk` | :1331 | `TestAnExitWhileWanderingWalksOutFromWhereItIs` | 3 |
| `wander_continuous_across_layouts_and_agents` | :1796 | `TestWanderIsContinuousAcrossLayoutsAndAgents` | 3 |
| `an_exit_after_an_instant_walk_back_starts_at_the_desk` | :2315 | `TestAnExitAfterAnInstantWalkBackStartsAtTheDesk` | 3 |
| `a_wander_under_way_when_still_comes_on_finishes_then_lands_home` | :2358 | `TestAWanderUnderWayWhenStillComesOnFinishes` | 3 |
| `a_walk_back_is_timed_as_it_sets_off` | :2395 | `TestAWalkBackIsTimedAsItSetsOff` | 3 |
| `full_after_a_stretch_of_still_replays_no_overdue_wander` | :2432 | `TestFullAfterStillReplaysNoOverdueWander` | 3 |
| `no_two_agents_ever_occupy_the_same_exclusive_waypoint` | pixel_painter/tests.rs:4511 | `TestNoTwoAgentsEverShareAnExclusiveSpot` | 3 |
| `one_meeting_sofa_still_seats_three_agents_at_once` | pixel_painter/tests.rs:4753 | `TestOneMeetingSofaSeatsThree` | 3 |
| `seated_waypoint_snap_back_starts_from_the_seat_not_the_approach_cell` | pose/tests.rs:110 | `TestASnapBackFromASeatStartsAtTheSeat` | 4 |
| `snap_back_origin_is_frozen_across_frames` | :163 | `TestTheSnapBackOriginIsFrozen` | 4 |
| `a_seated_draw_forgets_the_waypoint_it_last_stood_at` | :204 | `TestASeatedDrawForgetsTheWaypoint` | 4 |
| `snap_back_derive_is_idempotent_within_a_frame` | :254 | `TestARepeatStepAtTheSameNowChangesNoSnapBack` | 4 |
| `snap_back_long_distance_renders_past_window_by_physics` | :330 | `TestALongSnapBackWalksPastItsWindow` | 4 |
| `snap_back_routes_via_the_approach_cell_then_settles_onto_the_chair` | :369 | `TestASnapBackComesInByTheApproachCell` | 4 |
| `snap_back_skipped_when_prev_within_min_distance` | :415 | `TestNoSnapBackFromBesideTheChair` | 4 |
| `snap_back_skipped_past_its_window` | :437 | `TestNoSnapBackPastItsWindow` | 4 |
| `snap_back_skipped_without_history` | :459 | `TestNoSnapBackWithoutHistory` | 4 |
| `snap_back_progress_is_physics_eased_not_linear` | :574 | `TestTheSnapBackIsEased` | 4 |
| `snap_back_rearms_on_new_state_transition` | :630 | `TestTheSnapBackRearmsOnANewChange` | 4 |
| `snap_back_profile_length_measures_the_routed_polyline` | :1889 | `TestTheSnapBackMeasuresTheRoutedLeg` | 4 |
| `wander_interrupted_by_running_does_not_teleport` | :1211 | `TestAWanderInterruptedByWorkDoesNotTeleport` | 4 |
| `a_running_agent_releases_the_seat_it_snapped_back_from` | pixel_painter/tests.rs:4655 | `TestAWorkingAgentReleasesItsSeat` | 4 |
| `seat_view_maps_facing_to_sprite_and_flip` | pixel_painter/tests.rs:328 | `TestASeatsViewMapsFacingToSpriteAndFlip` | 5 |
| `seated_foot_cell_settles_exactly_on_the_render_top_left` | :1320 | `TestASeatedFootCellSettlesOnTheRenderTopLeft` | 5 |
| `settle_view_matches_the_seated_view_for_every_seat` | :1370 | `TestTheSettleViewMatchesTheSeatedViewForEverySeat` | 5 |
| `island_settle_z_stays_behind_the_countertop` | :1432 | `TestAnIslandSettleSortsBehindTheCounter` | 5 |
| `settle_seat_recognizes_the_home_desk` | :1477 | `TestTheSettleSeatRecognizesTheHomeDesk` | 5 |
| `waypoint_rank_offset_x_decollision_table` | :2116 | `TestTheRankOffsetTable` | 5 |
| `no_exclusive_waypoint_kind_ever_steps_aside` | :2131 | `TestNoExclusiveKindStepsAside` | 5 |
| `a_meeting_chair_sitter_is_drawn_on_the_seat_not_5px_high` | :4849 | in `TestADwellerIsDrawnOnItsSeat` | 5 |
| `render_top_left_matches_the_pre_lift_kind_partition` | :4943 | in `TestADwellerIsDrawnOnItsSeat` | 5 |
| `a_wandering_character_is_never_sliced_by_the_canvas_edge` | :5175 | `TestAFigureAwayIsKeptInsideTheInsets` | 5 |
| `coffee_record_stamps_only_new_carriers_and_evict_follows_the_scene` | floor/tests.rs:693 | `TestARecordStampsOnlyNewCarriers` | 6 |
| `coffee_second_trip_after_steam_window_restamps` | :712 | `TestASecondTripAfterTheSteamWindowRestamps` | 6 |
| `coffee_record_keeps_stamp_on_a_backward_clock_step` | :734 | `TestARecordKeepsItsStampOnABackwardClock` | 6 |
| `only_a_steaming_cup_steams` | pixel_painter/drawable.rs:675 | `TestOnlyASteamingCupSteams` | 6 |
| `a_busy_loop_spends_most_of_its_frames_away_from_rest` | pixel_painter/tests.rs:4321 | `TestABusyLoopIsMostlyAwayFromRest` | 6 |
| `a_busy_appliance_animates_and_an_idle_one_holds_still` | :4353 | `TestABusyApplianceAnimates` | 6 |
| `sim_reports_occupied_waypoints_and_enqueue_marks_them_busy` (paint half) | :4430 | `TestAnOccupiedStationPlaysItsLoop` | 6 |
| chitchat.rs tests (14) | chitchat.rs:318-591 | Task 7's list | 7 |
| `a_bubble_hangs_over_its_speakers_badge_in_both_looks` (classic half) | pixel_painter/tests.rs:3447 | `TestABubbleHangsOverItsSpeakersBadge` | 7, 8 |

## 13. Not in part B

| What | Where | Why |
|---|---|---|
| pointer lift, carry, drop, the walk home (`Lifted`, `lifted_pose`, `landing`) | walk/mod.rs:170-249; pose/mod.rs:271-279, 562-627 | controller's call: the panels-and-mouse slice |
| `turns_at`, `SelfChange`, `next_change` | walk/mod.rs:51-53, 411-424; pose/mod.rs:420-422 | the Go TUI repaints every 1/30 s |
| the cutaway look's bubble grid (`a_bubble_clears_its_speakers_badge_at_every_chitchat_spot`) | pixel_painter/tests.rs:3500 | Go has the classic look only; the 2-row lift is pinned instead |
| `seated` flag on placements (cutaway shadows) | sim/mod.rs:1041 | the classic draws no figure shadows |
| audio of occupied waypoints | floor/tests.rs:1021 | no audio |
| `@4x` appliance variants | pixel_painter/tests.rs:4329-4337 | Go's busy test covers the 1x art the classic paints |

## 14. Go parity hazards

- u16 casts. `(seed >> 32) as u16`, `h as u16`, `(h >> 16) as u16` and
  `seed as u16` keep the low 16 bits: `int(uint16(x))` in Go, before the `%`.
- Sentinels. The reference's `UNIX_EPOCH` instants become Go's zero `time.Time`;
  a never-advanced wander is fresh by `IsZero` (design Decision 3).
- Instants compare with `Equal`, never `==` (the snap-back's armed check).
- Two clocks. Walks use part A's `elapsedMS` (a backward clock is 0); a chat's
  elapsed reads a backward clock as expired (§10); the coffee store keeps a stamp
  on a backward clock (§8).
- Order. The reference iterates hash maps; Go steps agents in `agents.Sorted()`
  order (claims), counts ranks in that order, and sorts venues as §10 says.
- Wrapping. `n*GOLDEN_GAMMA`, `n*SPLITMIX64_M1`, `n*PHI3_GAMMA`, `(seed +
  i*GOLDEN_GAMMA) * MURMUR64A_M` and `ms*GOLDEN_GAMMA` wrap: plain `uint64`
  arithmetic in Go.
