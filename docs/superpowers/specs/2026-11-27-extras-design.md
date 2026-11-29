# Extras: other machines, a dock icon, and the reviews' cleanup

Status: draft, 2026-11-27. The owner said "just dive in" to this slice, so the
controller made the product calls below. Each is marked as the controller's
call. Where tuios 0.13.3's docs or source disagreed with a call, the docs won,
and the change is listed under "Where tuios changed the calls".
Branch: `extras`, from `main` at 7051b2c.

## Intent

The office shows every agent tuios tracks on this machine. This slice adds
three things, in the owner's order:

1. **Agents on the owner's other machines.** tuios links machines with
   `tuios hosts`. Their agents join the same office. The owner asked for this
   to be built and checked against a real second machine: "Create a virtual
   machine and add it as another host so that you can test it". The
   controller sets up that VM and links it with `tuios hosts setup`. That live
   check is the controller's, not part of any task.
2. **A dock icon that opens the office.** tuios-agent-floor becomes a real tuios
   plugin with a dock cell. The cell shows a short summary, and a click on it
   opens the office.
3. **Cleanup from the reviews.** Six findings that the last slices' reviews
   left: a cloud redraw spike, clouds that pop in, the light-step budget, dead
   code, a lax pack loader and a flaky test.

## Goals

- **One office for every machine** (controller's call). Agents on a linked
  machine show up in the same office, on the same capacity-based floors, and
  take desks like anyone else.
- **The card names the machine** (controller's call). A remote agent's card
  has a row `⌂ buildbox`. The badge does not change.
- **A remote agent's pane is one click away** (controller's call). A click or
  a pick on a remote agent goes to its pane on that machine. When tuios cannot
  take you there, the footer notice says so, as a failed jump does today.
- **Live, not polled** (controller's call). The office follows the other
  machines through tuios's events. It falls back to reading the lists on a
  timer only where tuios itself polls.
- **A dropped link empties its desks** (controller's call). When the link to
  a machine drops, its agents walk out, as they do when panes close.
- **A dock cell** (controller's call). It is at most 24 cells and shows how
  many agents are working and how many need you, in the footer's glyphs.
  Clicking it opens the office. A `startup` mode of the same binary keeps it
  current while the office pane is closed.
- **The cleanup.** No frame redraws every cloud at once. A new cloud grows in
  instead of popping in. Light steps are budgeted by masses. Dead code goes.
  A pack without a city is refused. The config test no longer depends on wall
  time.

## Non-goals

- **One floor per tuios session.** The owner runs only one session.
- **Pets, fireworks and holidays.** The owner skipped them.
- **Answering prompts on another machine, or reading its panes.** The office
  still only moves tuios's focus.
- **A footer count per machine.** The machine appears on the card only.
- **Any change to tuios.**

## Anti-goals

- **Never a slow office.** A slow or dead link must not hold up local agents,
  slow frames, or delay quitting past the two seconds the office allows.
- **Never trusting another machine.** tuios marks what comes from another
  machine as untrusted. Every string a remote row carries goes through the
  same display cleaning as local strings. Nothing from a remote row is
  executed or typed anywhere.
- **Never a busy dock.** The dock process writes the cell only when its text
  changes, and well under tuios's limit of 8 changes a second.

## Constraints

- **References are read-only.** tuios is read at 135eb82 only (`git -C
  /home/markis/src/tuios show 135eb82:...`), never from the newer checkout.
  The original source (at d2b74bb1) and the earlier office are
  read-only. Never build or run Rust or any part of the original source.
- **Tests stay away from the owner's things.** No test or subagent contacts
  the owner's live tuios daemon or socket, their Claude files, or tmux. Tests
  use the fake daemon (`internal/tuios/tuiostest`), the isolated scratch
  daemon of the e2e test, or the installed `tuios` binary with an isolated
  environment where no daemon is involved (`tuios plugins check`). The
  controller alone runs the live VM check.
- **Lint and gate.** `.golangci.yml` is the owner's and is never edited.
  The gate is: `gofmt -l .` empty, `go vet ./...`, `golangci-lint run ./...`
  with 0 issues, `go mod tidy -diff` empty, `go test -race -count=1 ./...`,
  and `CGO_ENABLED=0` builds for `darwin/arm64` and `linux`. misspell is set
  to US English.
- **No new module.** The slice uses what `go.mod` already has.
- **The scene stays pure.** Nothing under `internal/scene` reads the clock,
  the socket or the filesystem.
- **The reference PNGs** under `internal/refimg/testdata` never change.

## Part 1: agents on other machines

### What tuios 0.13.3 gives (pinned; details in the notes)

- **The listing.** `list-host-agents` lists agent panes on this machine and on
  every linked one, with one entry per machine. The `local` entry comes first.
  Each entry carries the machine's `status` (`up`, `connecting`,
  `reconnecting`, `unreachable`, ...), an `error` when the machine did not
  answer, `stale` rows from its last answer, `events` (`live`, `polling`, or
  empty while the link is down), and `agents`. Every machine is asked at the
  same time, within tuios's 15 second budget.
- **What a remote row carries.** Fewer fields than a local `list-agents`
  row: session, window_id, name, state, message, harness_id, agent_state_at,
  cwd and blocked_by, plus a few the office does not use. It carries no
  `meta`, `context` or `subagent_list` (verb_hosts.go:235, "Only these fields
  are decoded").
- **Events.** On each linked host, tuios keeps a stream of agent and session
  events. Any change there refreshes tuios's cache and publishes a
  `host-changed` event, which carries `host` and `status`. The same event is
  published when a link changes state. A subscriber that names no session gets
  it when it asks for the type. A host whose tuios is too old to stream is
  `events: "polling"`. tuios's own rail polls such a host every 5 seconds.
- **Going there.** `switch-session` takes `host`: the attached client opens
  that session on the other machine, and tuios answers once the attach has
  landed (at most 10 s). `open-host-connection` turns a connection into one to
  the other machine's daemon. After it, `focus-window` there sets that
  session's focused window. tuios owns that state and pushes it to the client.
  Both verbs are `admin` from a pane, which the office already holds. The far
  machine's link policy allows `write` by default.
- **Windows whose process is elsewhere.** A window of a local session can run
  its process on another machine (`new-window --host`). `list-windows` gives
  it `host`. It stays through a dropped link for the other machine's
  `hosted_grace` (10 minutes by default), with its title bar marked
  `[reconnecting]`.

### Design

- **Reading the other machines.** The source reads `list-host-agents` in four
  cases: once it is connected, on every `host-changed` event, after a `gap`,
  and every 5 seconds while any machine that is up is followed by polling.
  The read runs on its own goroutine and its own connection, with a 20 second
  bound. A slow machine therefore holds up neither the local lists, nor the
  frames, nor quitting. Only one read runs at a time, and a trigger that
  arrives while one runs starts one more read after it.
- **Which rows count.** The `local` entry is skipped. Local agents keep coming
  from `list-agents`, which carries their prompt, model, context and
  subagents. For a machine that is `up` and answered, its rows count. For a
  machine that is `up` but whose listing failed this time, or that is
  `reconnecting` or `connecting`, its last good rows count: a hiccup does not
  empty its desks. tuios reports a dropped link as `reconnecting` while it
  dials again at once, and as `unreachable` only once that dial fails
  (federation/link.go:741-744). For a machine in any other state, no rows
  count, and its agents walk out. They walk back in when it is up again.
- **Identity.** A remote pane's slot id is built from the machine and the
  window id, so the same window id on two machines gives two agents. Its pane
  is `{host, session, window}`.
- **What a remote agent shows.** Its state, its harness, its folder, and how
  long it has been in its state. Its label is derived from harness and folder,
  as an unnamed local pane's is. tuios sends no prompt, model, cost, context or
  subagents for it, so its card has none of those rows, and it has no
  subagent figures. A working remote agent shows no tool name.
- **The card's machine row.** Every slot gets the machine it runs on: empty
  for this machine, the host's name for a remote session's pane, and
  `list-windows`'s `host` for a local window whose process runs elsewhere. A
  card shows `⌂ host` for any slot with a machine. The row sits just above
  the folder. A crowded card sheds it late: after the folder, the prompt, the
  task and the under row, and before the detail row.
- **Going to a remote pane.** First, `open-host-connection` to the machine,
  then `focus-window` on its session there. Then `switch-session` with `name`
  and `host` on this machine's daemon. Doing the focus first means the client
  lands on the pane itself. Each verb waits up to 20 seconds, which covers
  tuios's 15 second budget for a link that is still settling. Any failure
  becomes the footer notice `couldn't go to NAME: REASON`, as today. A local
  window whose process runs elsewhere is a local pane, and the jump to it is
  the local one.
- **The office stays behind.** After a remote jump, the client shows the
  other machine's session. The office pane stays on this machine, and tuios's
  go-to brings you back. The README says so.
- **No hosts.** With no `[hosts]` table, `list-host-agents` lists only
  `local`, no `host-changed` event ever comes, and the office is as before.
- **A scoped office.** An office that sees only its own session (it lacks
  `admin`) does not read other machines.

### Where tuios changed the calls

- **Thinner remote cards** (forced by verb_hosts.go:235-255, `remoteAgentRow`).
  The controller's call holds: remote agents appear and take desks. But tuios
  sends no meta, context or subagent list across a link, so a remote card has
  no prompt, model, cost, context or subagent rows. A remote agent has no
  subagent figures, and a working one shows no tool.
- **Events are `host-changed`, plus polling where tuios polls** (protocol.md
  "Following linked hosts", and the `host-changed` paragraph of the
  changes list). The controller's call holds: the office subscribes. The way
  in is the `host-changed` type, which needs no `hosts: true`. A timer runs
  only for a machine that tuios marks `events: "polling"`.
- **A drop walks out once tuios gives up redialing** (federation/link.go:741-744:
  "Reconnecting, not unreachable. The machine answered a moment ago, this
  daemon is about to dial it again"). The controller's call holds for a link
  that is down. A link in `reconnecting` keeps its agents until the redial
  fails and the host turns `unreachable`.
- **A window whose process is elsewhere does not walk out at once** (SESSIONS.md
  "Limits": "The window outlives a dropped link for a while"). The walk-out
  call applies to a remote machine's sessions. A local window running its
  process on another machine stays a local pane through the other machine's
  `hosted_grace`, as tuios keeps it. Its card names the machine.
- **The jump leaves the office behind** (switch-session with `host`:
  "A target on another machine is opened by the client, which holds the
  link"). The controller's call holds, since tuios can focus a pane there. But
  the client moves to that machine, so going back is go-to's job.

## Part 2: the dock cell

### What tuios 0.13.3 gives (PLUGINS.md and the plugin host)

- **Process kinds.** A `[[process]]` runs as `action`, `pane`, `event` or
  `startup`. A `startup` process runs once, when the daemon starts or the
  plugin is enabled, with no terminal and stdin closed, in the plugin folder.
  tuios keeps the first 64 KiB of its output.
- **Cells.** With the `ui` grant, a plugin names up to 8 `[[cell]]`s, each
  with `id` and `side` (`left`, `center`, `right`; `right` by default). The
  `plugin-cell` verb sets a cell's text: one line, at most 512 bytes, cut to
  24 cells on the dock. `action` names an action of the plugin, and a click
  runs it. A plugin may change cells at most 8 times a second. Cells go when
  the plugin stops.
- **Grants.** `admin` implies `ui` (pane_grants.go:161-164). The approval
  covers the manifest and every file the commands name as arguments, so each
  rebuild of `bin/tuios-agent-floor` drops `admin` until the plugin is approved
  again.
- **`platforms`** takes `linux`, `macos` and `windows`.

### Design

- **The manifest** (`tuios-plugin.toml`): `platforms = ["linux", "macos"]`,
  grants `admin` and `ui` (`admin` already implies `ui`; `ui` is listed for
  the cell), version `0.2.0`, and these entries:
  - the pane `office`, as today;
  - the action `open`, which runs `./bin/tuios-agent-floor --open`;
  - the startup process `dock`, which runs `./bin/tuios-agent-floor --dock`;
  - the cell `office` on the right.
- **The cell's text** is `office ●N ◐M`: N agents working and M needing you,
  in the footer's Running and RequiresAction glyphs, counted over the whole
  office as the footer counts (subagents included, walkers-out in neither).
  It is plain text with no color. At four-digit counts it is 18 cells, within
  24.
- **`--dock`** runs the office's tuios source with no terminal, on
  `$TUIOS_SOCKET`. Every 250 ms it reads the scene's counts. When the text
  changes, it calls the `plugin-cell` verb with id `office`, the text, and
  action `open`. So the cell changes at most 4 times a second, under tuios's
  8. A set that fails, a rate limit included, is tried again at the next
  check, and is logged once while the error stays the same. Logs go to
  stderr, which `tuios plugins log` shows. It ends on SIGTERM, SIGINT or
  SIGHUP, and its source ends within the office's two seconds.
- **`--open`** runs `$TUIOS_BIN plugins open local.tuios-agent-floor office` and
  exits with its result. tuios places the pane by the manifest's `split`, in
  the focused session.
- **Installing** stays the owner's step: `tuios plugins install --grant admin
  /home/markis/src/tuios-agent-floor`, then approve again after each rebuild. The
  key binding keeps working beside the plugin.

### Where tuios changed the calls

- **A click runs an action, not a pane** (PLUGINS.md "Show something":
  "`--action` names an action of the plugin. A click on the cell runs it.";
  internal/app/plugin_ui.go:118-120 sends `plugin.action.invoke`;
  internal/session/plugin_ui.go refuses an `action` that is not among the
  manifest's actions; herdrplugin/native.go:327-332 keeps actions and panes
  apart). The controller's call "Clicking the cell runs the plugin's pane
  action" cannot be followed as written. The plugin gains the action `open`,
  whose command opens the `office` pane through `tuios plugins open`.

## Part 3: cleanup from the reviews

- **Cloud redraw spike.** Today a resize, or unpausing after a long pause,
  draws every slice's rasters in one frame: 3.8 ms at 140x84 and 9.8 ms at
  226x148, where each mass costs about 83 µs. Shapes that need drawing are
  now drawn under a budget of 12 masses a frame, newest first. The frame's
  newest slice is always drawn whole. A slice whose wall changed is not laid
  until it is drawn again, so stale shapes never show. A full sky fills in
  over about 10 frames, and the worst frame at 226x148 falls to about 1.3 ms.
- **Pop-in.** A new slice grows in over its first 4 seconds after it
  closes. It uses the monotonic reveal that `massesOf` already has: the slice
  shows its load times its growth, its heaps in turn and each from the core
  out, in 8 steps. In its first frame it shows its first heap's smallest
  visible dome. A slice is drawn in the first frame after it closes, so a
  busy machine's first cloud still shows within 15 seconds. Under `--motion
  still` a slice shows whole at once.
- **Light-step budget.** A light step redraws at most 2 masses a frame,
  newest first: the reference's `DRAWS_AHEAD` (clouds.rs:800). Each raster records
  the light it was drawn under. A full sky catches up in about 60 frames, and
  the masses still waiting keep the previous step's tones, which differ by one
  step of 16.
- **Dead code.** The light dither API goes with its tests: `Dithered`,
  `NewDithered`, `TakesTo`, `At`, `Ends`, `AsSolid` and `MapDithered`.
  So does every other function in `internal/scene` that only its own tests
  call, as found by `deadcode` (inventory in the notes). A helper that tests
  of other packages use as a fixture stays. A helper that only its own
  package's tests use moves into a test file.
- **Strict pack load.** A pack with no `[city]` is refused, as the reference
  refuses it. `buildCity` loses its early return. The test pack
  (`filledManifest`) gains a `[city]` in the reference's filler keys.
- **The flaky config test.** It stops measuring wall time. It keeps what it
  proves: each file is refused or loaded by the rule, and costs little. Cost
  is now measured in allocated bytes, which load does not change: at most
  16 MiB for any row, and at most 1 MiB for a refusal by the pre-scan.

## Decisions the planner made, for the controller to check

- **The dock writes the cell through the `plugin-cell` verb** on the socket.
  That is what `$TUIOS_BIN plugin-cell set` sends
  (cmd/tuios/plugin_ui_commands.go:33). The fake daemon can test it, and no
  process starts per change. This replaces the call's
  "calls `$TUIOS_BIN plugin-cell set`".
- **The cell's text** is `office ●N ◐M`, plain, always with both counts.
- **A listing hiccup or a link that is redialing keeps a machine's last good
  rows.** Only a machine whose redial failed (`unreachable`), or that is in
  any other state that is not up, empties its desks. A link that blips
  therefore does not walk everyone out and back in.
- **The remote jump focuses first, then switches.**
- **The card's machine row** sits above the folder and is shed late.
- **Budgets:** 12 masses a frame for shapes, 2 for light, a growth of 4 s in
  8 steps.
- **Dead code:** cross-package test fixtures (`clock.BeatAtMS`,
  `physics.LegOf`, `outside.Plain`, `clock.MostFlashesInASecond`, and the
  layout accessors that paint tests use to find pixels) stay, and so do the
  `String` methods. They are test seams, and moving them would rewrite tests
  in several packages for no change in behavior.

## Left to the builder

- File names inside a package, and helper names below the interfaces the
  plan pins.
- The README's wording, within what the plan lists.

## The controller's live check (not a task)

On the VM linked with `tuios hosts setup`:

1. Agents in sessions on the VM join the office, take desks, and show
   `⌂ <vm>` on their cards.
2. A state change on the VM shows in the office within about a second, which
   proves it is driven by `host-changed` and not by a poll.
3. A click on a VM agent lands on its pane on the VM. Check that the client
   lands on the pane itself, not just in the session. If it lands only in the
   session, swap the order of the two verbs.
4. Stopping the VM's daemon, or cutting its network, walks its agents out
   once tuios's redial fails and the host shows `unreachable` in `tuios
   hosts`. Bringing it back walks them in.
5. With the plugin installed and approved, the dock shows `office ●N ◐M`, it
   follows changes while the office pane is closed, and a click opens the
   office.
6. A window on this machine whose process runs on the VM (`tuios new-window
   NAME --host <vm>`) shows `⌂ <vm>` on its card, and a click goes to it.
