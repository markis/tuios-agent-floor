# Extras: notes from the references

What tuios 0.13.3 does with other machines and plugins, what the reference does with
its cloud budget and its test pack, what tuios-agent-floor has today, and what was
measured. The plan's tasks build on these names. Implementers take values from
here and do not work them out again.

Revisions:

- tuios at 135eb82 (the installed 0.13.3), read with `git -C
  /home/markis/src/tuios show 135eb82:PATH`, never the newer checkout. The
  docs are under `docs/` and the source under `internal/` and `cmd/tuios/`.
- The original source at d2b74bb1, read only, never built or
  run.
- tuios-agent-floor at 7051b2c, branch `extras`.

## 1. tuios 0.13.3: other machines

### 1.1 The docs' words

AGENT_STATE.md "Other machines" (207-218), verbatim:

> With `tuios hosts add NAME ADDR`, the daemon keeps an ssh link to that machine.
> Its agents appear on the rail and in `list-agents --all-hosts`, what waits there
> is in your Inbox, `-s HOST:SESSION` and `-w HOST:SESSION:WINDOW` reach it from
> any command, and `fan`, `worktree` and `start-agent` take `--host`.

`tuios list-agents --all-hosts` is the `list-host-agents` verb
(cmd/tuios/host_commands.go:370).

SESSIONS.md "Setting Up a Machine" (863-903): `tuios hosts setup` tests ssh,
installs tuios there, starts its daemon, writes `[hosts.NAME]` here, and tests
the link. That is the controller's VM step.

### 1.2 `list-host-agents`

Schema (internal/session/verb_protocol.go:1443-1462): scope `scopeGlobal`, link
`needList`. Params: `host` (one host, `"local"` for this machine, omit for
every host), `all`, `select`. Returns `hosts`, one entry per host, `local`
first. The handler is verb_hosts.go:556-640:

- The `local` entry is this daemon's own `list-agents {"all": all,
  "all_sessions": true}`, narrowed to the remote row's fields through
  `localAgentRows`. The office therefore skips it and keeps its own
  `list-agents`, which has meta, context and subagents.
- Every host is asked at once, under `federationVerbBudget = 15 * time.Second`
  (verb_hosts.go:47). `federation.Reports(ctx)` first waits, within that budget,
  for a host whose first dial has not settled.
- A host that is not `up`, or that fails to answer, gets `error` and `code`,
  and, if it answered before, its cached rows with `stale: true` and
  `fetched_at` (verb_hosts.go:648-670).
- With no `[hosts]` table (`d.federation == nil`), only `local` is listed.

The entry and the row, verbatim (verb_hosts.go:65-76, 217-255):

```go
type hostFreshness struct {
	Stale     bool  `json:"stale,omitempty"`
	FetchedAt int64 `json:"fetched_at,omitempty"`
	Events string `json:"events,omitempty"`   // live, polling, or empty while the link is not up
}

type hostAgentsEntry struct {
	Host   string            `json:"host"`
	Status federation.Status `json:"status"`
	Reason string            `json:"reason,omitempty"`
	Error  string            `json:"error,omitempty"`
	Code   string            `json:"code,omitempty"`
	Session string           `json:"session,omitempty"`
	Agents  []remoteAgentRow `json:"agents,omitempty"`
	hostFreshness
}

// Only these fields are decoded from the host's answer: the host is untrusted,
// and a field this build does not carry is dropped rather than passed on.
type remoteAgentRow struct {
	Session        string `json:"session,omitempty"`
	WindowID       string `json:"window_id"`
	Name           string `json:"name"`
	State          string `json:"state"`
	Message        string `json:"message,omitempty"`
	HarnessID      string `json:"harness_id,omitempty"`
	Unread         int    `json:"unread,omitempty"`
	Seen           int    `json:"seen,omitempty"`
	Ready          bool   `json:"ready,omitempty"`
	Since          int64  `json:"agent_state_at,omitempty"`
	Cwd            string `json:"cwd,omitempty"`
	BlockedBy      string `json:"blocked_by,omitempty"`
	CompletionSeq  uint64 `json:"completion_seq,omitempty"`
	FinishedUnread bool   `json:"finished_unread,omitempty"`
	Group string `json:"group,omitempty"`
	Queued int `json:"queued,omitempty"`
}
```

A remote row has no `meta`, `context` or `subagent_list`. `name` is the
window's custom name, else its title (verb_agents.go:95-100), so the office
cannot tell a custom name from a shell's title and derives the label. The
office's `AgentRow` decodes it: the fields it shares have the same tags.

Statuses (internal/federation/link.go:24-57): `connecting` (the first second of
a daemon's life), `up`, `unreachable`, `no_daemon`, `no_tuios`,
`incompatible`, `reconnecting`, and the Tailscale gate. Only `up` can be
called. A drop sets `reconnecting` (link.go:741-744, verbatim):

```go
// Reconnecting, not unreachable. The machine answered a moment ago, this
// daemon is about to dial it again, and a listing that called that offline
// would be reporting a failure that has not happened yet.
l.set(StatusReconnecting, reason, detail)
```

A failed redial then sets `unreachable` (link.go:574-666, 1123).

### 1.3 Events

protocol.md "Following linked hosts" (6563-6600): for each `up` host, the
daemon subscribes there to `attention`, `agent-state`, `agent-message`,
`session-created`, `session-closed`, `window-created` and `window-closed`. "A
burst of the host's agent and session events refreshes a cache of the host's
`list-sessions` and `list-agents` answers, then publishes `host-changed`."

`host-changed` (internal/session/daemon_events.go:87-91, verbatim): "says what
this daemon knows about a linked host moved: its link came up or went down, or
its sessions or agents changed. Host names it and Status is its link status.
It carries nothing else, so a client that shows hosts lists them again."
host_fleet.go:262-275 publishes it on every link status change and from each
refresh.

`subscribe` (verb_protocol.go:2495-2518) has the param `hosts`: "Also deliver
the agent-state, session-created and session-closed events this daemon relays
from its linked hosts, each carrying host ... Without it an event about another
machine reaches only a subscriber that names no session or window, and only an
attention or host-changed event." protocol.md (1095-1098): "`subscribe` with
no `types` filter delivers it". With a filter, name `host-changed` in `types`.
The office names no session unless it is scoped, so it needs no `hosts`.

Polling: a host whose tuios cannot stream is `events: "polling"` with an
`events_note`. tuios's client polls hosts every 5 s while its rail is visible,
every 30 s idle, and every minute as a backstop while pushed
(internal/app/sidebar_hosts.go:40-50: `hostRefreshActive = 5 * time.Second`).

### 1.4 Going there

`switch-session` (verb_protocol.go:706-733; verb_switch_session.go:41-160):
params `name`, `host` ("Machine from the client's [hosts] table that holds the
session. Omit, or local, for this daemon."), `create`, `cwd`, `session`,
`client`. Scope `scopeDeny`, which means `admin` from a pane. With `host` it
routes `switch_session [name, host, "", cwd]` to the TUI client, which opens
the session on that machine through its link: "the client answers once the
attach there has landed or failed". The wait is `routedVerbTimeout = 10 *
time.Second` (verb_handlers.go:31). The client picked is the one showing the
caller's session when the caller is a pane.

`open-host-connection` (verb_protocol.go:1178-1193; verb_host_connection.go:
43-100): params `host`, `ssh_auth_sock`. Scope `scopeDeny`. "Turn this
connection into a connection to the daemon on one host. After the reply, every
byte written here reaches that daemon and every byte it writes comes back.
Send nothing until the reply has arrived." The result is `{"type":
"host_connection", "host", "daemon_version", "protocol"}`. Refusals:
`unknown_host`, `host_unreachable` (link down), `host_refused` (the link is up
but full). The daemon first waits for a settling link within its 15 s budget.
tuios's own client waits 30 s for the reply (session/host_connection.go:
openHostConnectionAgent). It then sends `hello`, which protocol.md says a
client "should" send first; tuios-agent-floor never has, and the daemon answers
without it.

`focus-window` (verb_protocol.go:1923-1942): params `session`, plus exactly one
of `window`, `relative` or `direction`. With `window` it "Switches to that
window's workspace". Only `direction` needs an attached client. The daemon
owns the focused window (protocol.md "Who owns session state", 1907-1925) and
pushes it to attached clients. Over a link it needs `write`, which a host
allows by default (SESSIONS.md "What the other machine may do here").

How tuios's own Inbox jumps to a pane on another machine
(internal/app/inbox.go:1912-1963): `SwitchToHostSession(host, session)`, then
it focuses the window on the client side. tuios-agent-floor cannot reach the client
side, so it sets the focus on the far daemon before the switch.

The office's remote jump, on the wire:

```text
conn A (this daemon): {"id":1,"verb":"open-host-connection","params":{"host":"buildbox"}}
conn A (now buildbox): {"id":2,"verb":"focus-window","params":{"session":"api","window":"<id>"}}
close A
conn B (this daemon): {"id":1,"verb":"switch-session","params":{"host":"buildbox","name":"api"}}
```

### 1.5 Windows whose process is elsewhere

protocol.md list-windows (2605-2608): "A window whose process runs on another
machine also has `host`. While the link to it is lost and the pane is being
reattached, it has `host_link: "reconnecting"` and `host_link_until`."
SESSIONS.md "Limits" (1008-1032): the window outlives a dropped link for the far
machine's `hosted_grace` (10 minutes by default), and its title bar reads
`[reconnecting] build:name`. Such a window is a window of a local session, so
`list-agents` lists it, and a jump to it is local. A `list-agents` row of a
pane that cannot come back carries `exited` and `host_ended`
(verb_agents.go:300-304); the office does not read them.

### 1.6 Trust and bounds

protocol.md (6593-6600): "Everything a host sends is data from another
machine. Lines are bounded to 1 MiB ... the cache keeps at most 512 sessions and
2048 agent rows per host. Nothing a host sends runs a command, types into a
pane, fires a hook or marks anything on this machine." The CLI marks every
`--json` result from another machine `"untrusted": true` (protocol.md 679-687).

### 1.7 Grants

`list-host-agents` is `scopeGlobal`: a pane without `admin` gets `forbidden`,
as with `list-agents {"all_sessions": true}` (protocol.md 2051).
`switch-session`, `open-host-connection` and `focus-window` are `scopeDeny`,
which means `admin` from a pane. The office's pane holds `admin` (README, "In
tuios").

## 2. tuios 0.13.3: plugins

### 2.1 The manifest (PLUGINS.md "The manifest", 181-226)

tuios refuses a key it does not know (herdrplugin/native.go:
`dec.DisallowUnknownFields()`).

| Key | Required | Meaning |
|---|---|---|
| `api` | yes | `1` |
| `id` | yes | letters, digits, `.`, `-`, `_` |
| `name` | yes | the name people see |
| `version` | yes | such as `0.1.0` |
| `description` | no | one sentence |
| `min_tuios` | no | the oldest tuios that runs it |
| `platforms` | no | `linux`, `macos`, `windows`; tuios runs plugins on Linux and macOS only today |
| `[permissions] grants` | no | `read`, `write`, `fan`, `ui`, `admin` |
| `[[build]] command` | no | run by `install` in the plugin folder |
| `[[process]]` | no | `id`, `run`, `command`, and per `run`: `title`, `description`, `contexts` (action); `title`, `description`, `placement`, `width`, `height` (pane); `on` (event); nothing more (startup) |
| `[[cell]]` | no | `id`, `side` (`left`, `center`, `right`; default `right`); at most 8; warns without `ui` or `admin` (native.go:152-195) |

| `run` | When it runs |
|---|---|
| `action` | from the palette, a key, `tuios plugins run`, or a cell's click |
| `pane` | from the palette or `tuios plugins open` |
| `event` | each time an event in `on` happens |
| `startup` | once, when the daemon starts or the plugin is enabled |

A startup process keeps `id` in the struct, but `addProcess` drops it
(native.go:327-328). `placement` is `popup`, `overlay`, `split`, `tab` or
`zoomed`. A command is an argv with no shell. A program with a `/` is found
from the plugin folder.

### 2.2 The environment (PLUGINS.md 232-250)

Every process gets `TUIOS_BIN`, `TUIOS_SOCKET`, `TUIOS_PLUGIN_ROOT`,
`TUIOS_PLUGIN_CONFIG_DIR`, `TUIOS_PLUGIN_STATE_DIR`, `TUIOS_PLUGIN_ENTRY`
(action or pane), `TUIOS_PLUGIN_EVENT`, `TUIOS_PLUGIN_EVENT_JSON`,
`TUIOS_PLUGIN_SESSION`, `TUIOS_PLUGIN_PANE`, `TUIOS_PLUGIN_CWD`,
`TUIOS_PLUGIN_CONTEXT_JSON`, and `TUIOS_PLUGIN_ID` and `TUIOS_PLUGIN_TOKEN`
(not for panes). A background process runs in the plugin folder with no
terminal and stdin closed, and tuios keeps its first 64 KiB of output
(`tuios plugins log`). On Linux and macOS the daemon reads the plugin's id and
token from each connecting process's environment, on every socket, so a
process of the plugin holds its grants with no extra call (PLUGINS.md
524-534).

### 2.3 Cells (PLUGINS.md "Show something"; internal/session/plugin_ui.go)

`tuios plugin-cell set ID TEXT --action A` sends the JSON verb `plugin-cell`
with params `{"id", "text", "action"}`, and `clear ID` sends `{"id", "clear":
true}` (cmd/tuios/plugin_ui_commands.go:21-45). `verbPluginCell` checks:

- The caller is a plugin's process, else `forbidden`.
- `id` is one of the manifest's cells, else `invalid_params`.
- `text` is not empty, is at most 512 bytes, and has no CR or LF.
- `action` is one of the manifest's actions, else `invalid_params`.
- At most 8 changes a second per plugin (`pluginUIBurst`), else
  `rate_limited` ("Set a cell when its value changes, not on a timer").

The same text and action again changes nothing (`setCell`). The client cuts a
cell to 24 cells. Cells go when the plugin stops, and a new daemon starts with
none. The grant check is `pa.grants.Has(GrantUI)` (plugin_grants.go:98).

### 2.4 A click

internal/app/plugin_ui.go:109-125: a click on a cell with an `Action` calls
`plugin.action.invoke` with `plugin_id`, `action_id`, and a context with
`invocation_source: "dock"` and the focused pane. `findPluginAction`
(herdr_plugins.go:449-464) looks only in `e.Plugin.Action(id)`, the `run =
"action"` processes, and answers `plugin_action_not_found` otherwise. Panes are
a separate list (native.go:331).

### 2.5 Opening a pane, and checking a folder

`tuios plugins open ID PANE` sends `plugin.pane.open` with `plugin_id`,
`entrypoint` and `focus: true` over the herdr socket, waiting up to 30 s
(cmd/tuios/plugins_commands.go:507-528, 78-95). The herdr check is
`herdrAdmin` (herdr_checks.go:108), and `herdrPluginMayRun` refuses only a
link caller and a pane without `admin` (herdr_plugins.go:95-103). With no
target, the pane goes into the focused session (herdr_plugins.go, the
placement switch at 615-650).

`tuios plugins check [PATH]` (cmd/tuios/plugins_author.go:81-121): "Read the
manifest in PATH ... as tuios would, and check that each program it names with
a / is in the folder ... It runs nothing and needs no daemon". It exits 1
when the plugin cannot load.

### 2.6 Grants and approval

`admin` implies `read`, `write`, `fan`, `files`, `task` and `ui`
(pane_grants.go:161-169). PLUGINS.md "Approval": `--grant admin` is recorded
on this machine only. The approval covers the manifest and every file a
command names as an argument (`./bin/tuios-agent-floor`). When one changes, the
plugin loses `admin` at its next start, until `tuios plugins approve --grant
admin ID`. A pane a plugin opens holds no more than the plugin.

## 3. The reference

### 3.1 The cloud budget (its scene `clouds.rs`)

```rust
/// How far ahead [`Clouds::draw_ahead`] looks for a step: a step's every mass,
/// [`DRAWS_AHEAD`] a frame, is drawn before it lands.
const AHEAD: std::time::Duration = std::time::Duration::from_secs(1);        // :796
/// The masses a frame draws ahead at most: a transition's share and light
/// steps can land a second apart, each a deck's masses.
const DRAWS_AHEAD: usize = 2;                                                 // :800
```

The reference draws a step's masses ahead of time, from up to 1 s before the step
lands (:1007-1042). The office has 40 slices of up to 3 masses each, 120 in
all, so it cannot draw them all ahead at 2 a frame. Its plan therefore redraws
them after the step lands, 2 a frame, newest first.

### 3.2 The test pack's city (its scene `pack/load.rs`)

A missing material is refused (`CityMissingMaterial`, :107-129). The test
filler adds a `[city]` where a test's manifest has none (:495-545):

```rust
const FILLER_KEYS: [char; 9] = ['~', '^', '`', '|', '{', '}', '<', '>', '='];
// palette: FILLER_KEYS[i] = "#0000{i:02x}"
// city: Material::ALL zipped with FILLER_KEYS[1..]:
//   facade '^', shade '`', roof '|', glass '{', mullion '}', detail '<', sign '>'
```

## 4. tuios-agent-floor: the names the slice builds on (7051b2c)

| Name | Where | Note |
|---|---|---|
| `tuios.Client`, `Dial`, `Call`, `exchange`, `readLine`, `expire` | internal/tuios/client.go | `Call` marks the client broken after a failed exchange |
| `tuios.Error{Code, Message}`, `AgentRow`, `WindowRow`, `Event`, `Live` | internal/tuios/wire.go | `//nolint:tagliatelle` on the snake_case structs |
| `Pane`, `Lists`, `PaneID`, `SubagentID`, `Merge`, `mergePane`, `mergeSubagent`, `labelOf`, `leave` | internal/tuios/mapping.go:10-262 | `Merge` drops a slot once `ExitGrace` after its `ExitingAt` |
| `Config`, `Source`, `Start`, `Scene`, `Warning`, `paneOf`, `guard`, `enter`, `leave`, `running` | internal/tuios/source.go:48-205 | jumps count themselves with `enter`/`leave` |
| `loop`, `run`, `connect`, `read`, `reread`, `apply`, `mergeAndSeat`, `publish`, `take`, `stale`, `lost`, `noteRefusal`, `warn`, `session` | source.go:241-560 | one goroutine owns the scene |
| `eventTypes`, `refreshEvery`, `remergeEvery`, `callWait = 2 * time.Second`, `codeForbidden`, `call`, `dialWithin` | source.go:16-47, 548-594 | |
| `Source.Go`, `jump`, `send`, `verb`, `noticeFor = 4 * time.Second`, `keySession` | internal/tuios/jump.go | the notice text is `"couldn't go to " + label + ": " + msg` |
| `Subscribe`, `Stream`, `subscribeParams` | internal/tuios/stream.go | |
| `SetMergeFunc`, `Backoff`, `PaneOf` | internal/tuios/export_test.go | |
| tests: `office`, `newOffice`, `setAgents`, `name`, `holdLists`, `listAgents`, `listWindows`, `state`, `entry`, `tool`, `requests`, `count`, `agentRow`, `startSource`, `waitUntil`, `slotOf`, `settle`, `refuseAllSessions`, `checkStartRequests`, `seated`, `fakeClock` | internal/tuios/source_test.go | `checkStartRequests` pins the subscribe types |
| tests: `jumpOffice`, `jumps`, `wantJumps` | internal/tuios/jump_test.go | |
| `tuiostest.Start`, `Handle`, `Requests`, `Emit`, `Drop`, `Close`, `Request{Verb, Params}`, `serve` | internal/tuios/tuiostest/daemon.go | unknown verbs answer `unknown_verb`; `subscribe` answers `{"seq":7,"boot_id":"b1"}` |
| `scratchDaemon`, `isolatedEnv`, `waitFor` | internal/tuios/e2e_test.go | |
| `agent.Slot`, `Clone`, `Equal`, `sameIdentity`, `fullSlot` | internal/agent/state.go:224-300; state_test.go:193 | every new field must be set in `fullSlot` |
| `agent.FromParts(source, opaque string) ID`, `DisplayLine`, `DisplaySafe`, `DeriveLabel`, `StripUnsafe`, `ExitGrace` | internal/agent | |
| `text.CardRows`, `cardInks`, `faint`, `folder`, `ellipsized`, `CardPart` (`PartHeading`..`PartSubagents`), `cardFolderCells = 30`, glyph constants | internal/scene/text/card.go | glyphs written as `\u` escapes |
| `shedOrder`, `MinCardCells` | internal/scene/text/cardbox.go:24-27 | |
| `text.Running`, `RequiresAction`, `Icon.Glyph()` (`"●"`, `"◐"`) | internal/scene/text/span.go:17-62 | the footer's rungs |
| `tally.Counts{Running, RequiresAction, Idle, Exiting, Total}`, `tally.Of` | internal/scene/tally/counts.go | the footer's counts |
| `clouds.Cache`, `entry`, `shapeKey`, `Layer`, `placed`, `refresh`, `layerOf`, `redrawBudget = 4`, `framing` | internal/scene/clouds/layer.go | |
| `massesOf`, `heapsOf`, `heapOf`, `heap.shown`, `heap.least`, `load`, `axisNow`, `columnOf`, `drawnOf`, `geometryOf`, `heaps = 3` | internal/scene/clouds/slice.go | the reveal: heaps in turn, groups from the core out |
| `lighting.draw`, `drawAll`, `keyOf`, `lightKey` | internal/scene/clouds/{raster,light}.go | |
| clouds tests: `wallAt`, `instant`, `at`, `history`, `momentOf`, `clearAt`, `frame`, `cellsOf`, `laid`, `bySlice`, `colOf`, `carrying` | internal/scene/clouds/helpers_test.go, layer_test.go | `carrying` reads `entry.light` and changes with Task 5 |
| `office`, `live`, `options`, `parseOptions`, `command`, `run`, `show`, `awaited`, `exists`, `doneWait = time.Second`, `startSource`, `startCPU` | cmd/tuios-agent-floor/main.go | |
| `config.Load`, `decode`, `check`, `maxSize = 16 << 10` | internal/config/{config,limits}.go | BurntSushi `toml.Decode` |
| `cost`, `spent{cfg, warnings, took, alloc}`, `keys` | internal/config/config_test.go:535-565 | no test in the package runs in parallel, so `TotalAlloc` is this test's own |

## 5. Measured at 7051b2c

From throwaway tests in a scratch worktree, which were deleted afterwards. The
machine is the owner's (32 cores).

### 5.1 Cloud rasters (40 slices, a fresh cache, `mixed(1, 0, 0)` light)

| Wall | Share | Masses | `massesOf`, all | rasters, all | per mass | first frame |
|---|---|---|---|---|---|---|
| 140×84 | 1.0 | 120 | 0.08 ms | 2.18 ms | 19 µs | 2.16 ms |
| 140×84 | 0.5 | 80 | 0.07 ms | 1.24 ms | 16 µs | 1.29 ms |
| 226×148 | 1.0 | 120 | 0.14 ms | 9.82 ms | 83 µs | 10.1 ms |
| 226×148 | 0.5 | 80 | 0.12 ms | 5.36 ms | 69 µs | 5.22 ms |
| 55×46 | 1.0 | 120 | 0.07 ms | 1.48 ms | 13 µs | (no axis) |

A frame that draws nothing costs 10 to 13 µs. Rasters are the cost and
`massesOf` is cheap, so the budgets count rasters. With `shapeDraws = 12` and
3 newest masses, the worst frame at 226×148 is about 15 × 83 µs ≈ 1.25 ms,
down from 10 ms. A full sky fills in over 10 frames, and a light step catches
up over 60 frames at `lightDraws = 2`.

### 5.2 The config test's rows (5 runs each; the largest alloc, the least and most time)

| Row | alloc | time | alloc, -race | time, -race |
|---|---|---|---|---|
| six closing quotes | 55 KB | 7-39 µs | 93 KB | 188-284 µs |
| 2000 literal strings | 55 KB | 8-12 µs | 169 KB | 157-1321 µs |
| a header of 2000 bytes | 8 KB | 4-6 µs | 12 KB | 27-33 µs |
| 40 levels, chains, 21000 levels, 32 KB header, 4096 lines | ≤ 2 KB | ≤ 9 µs | ≤ 2.2 KB | ≤ 22 µs |
| 1800 pet stanzas (loads) | 1.78 MB | 2.1-3.0 ms | 1.97 MB | 13-20 ms |
| 16 KiB of unique keys (loads) | 1.93 MB | 2.0-2.5 ms | 2.04 MB | 12-15 ms |
| 16 KiB of unique tables (loads) | 2.07 MB | 2.0-3.2 ms | 2.15 MB | 10-13 ms |
| 16 keys of 1000 bytes (loads) | 157 KB | 0.16-0.18 ms | 230 KB | 1.3-2.0 ms |

Under `-race` a load takes 10 to 20 ms, so a busy machine that is 3 to 5 times
slower passes the old 50 ms bound. Allocations do not move with load. A
refusal allocates at most 169 KB under `-race`, and a load at most 2.15 MB, so
the bounds of 1 MiB and 16 MiB have room.

## 6. Dead code in `internal/scene`

From `mise x go:golang.org/x/tools/cmd/deadcode@0.50.0 -- deadcode ./...` at
7051b2c. The list is every function no `main` reaches, with
`cmd/tuios-agent-floor` and `cmd/snap` both counted as roots.

### 6.1 Goes (Task 6)

| Function | Where | What goes with it |
|---|---|---|
| `Dithered`, `NewDithered`, `TakesTo`, `At`, `Ends`, `AsSolid`, `MapDithered` | light/dither.go:46-92 | `TestADitheredValueTakesToOnItsShareOfAPeriod` |
| `ShadowCache`, `Shadows` | light/ground.go:113-127 | `TestTheShadowCacheRebuildsOnlyForNewContacts`; production calls `ContactShadows` (paint/frame.go:91) |
| `Beat.WallMS` | clock/motion.go:118 | no caller at all |
| `Motion.UntilNextBeat` | clock/motion.go:133 | `TestTheBeatTurnsWhenUntilNextBeatSays` |
| `FixtureOverrides` | art/lookup.go:40-60 | its lines in `TestOverridesTakeTheThemeColours` and `TestEveryOverrideKeyIsAnOpaqueKeyOfTheBundledPalette`; `themed` stays if the other overrides use it |
| `Buffer.WithClip`, and with it `Buffer.clip`, `rect` and `writable` (nothing else sets a clip) | pix/buffer.go:3-65 | `TestAClipNestsByIntersectionAndRestores`, `TestBlitKeepsToTheBufferClip`; `Put` keeps its check against the buffer's bounds |
| `PointInWalkableCell` | route/astar.go:177-183 | its assertions in `TestADegenerateGridFallsBack` and `TestFindPathFailsAcrossAFullWall` (astar_test.go:239, 250); the tests keep their other assertions |

### 6.1b Moves into a test file of its own package (Task 6)

| Function | Where | Becomes |
|---|---|---|
| `Piece.walkStride` | art/piece.go:164 | `slices.Contains(walkPieces[:], p)` in `filledManifest` |
| `AStar.len` | route/router.go:44 | a test helper `cached(r *AStar) int` in router_test.go |
| `skyline.Draw` | skyline/strip.go:61-66 | a test helper in strip_test.go over `lookOf`, `Stands` and `draw` |
| `Nameplate.Suffix` | text/nameplate.go:34 | the tests read `suffix` and `shared` directly |

### 6.2 Stays, with the reason

| Function | Where | Why |
|---|---|---|
| `Motion.String` (clock), `Weather.Name`, `Weather.String` (sky) | clock/motion.go:28; sky/weather.go:30-32 | `fmt.Stringer`s for test messages |
| `BeatAtMS` | clock/motion.go:95 | a fixture of the outside, light and paint tests |
| `MostFlashesInASecond` | clock/motion.go:175 | room tests hold the photosensitive bound with it |
| `Scene.FloorIndicator`, `Scene.WindowPanes`, `Scene.CoffeeMachine`, `coffeeMachineCols` | layout/chrome.go:64-73; layout/fixtures.go:654-680 | the engine and paint tests find pixels with them |
| `LegOf` | physics/progress.go:38 | a fixture of the walk and figure tests |
| `outside.Plain` | outside/outside.go:122 | a fixture of the paint, outside and clouds tests |

Outside `internal/scene` and out of scope: `agent.OrdinalGhost`,
`config.Motion.String`, `refimg.*` (a test package), `tui.Capacities`,
`tui.App.OnSuspend`, and `tuiostest.*`.

### 6.3 The filler city for `filledManifest`

Palette lines, after the existing ones:

```toml
"^"="#000002"
"`"="#000003"
"|"="#000004"
"{"="#000005"
"}"="#000006"
"<"="#000007"
">"="#000008"
```

The table:

```toml
[city]
facade = "^"
shade = "`"
roof = "|"
glass = "{"
mullion = "}"
detail = "<"
sign = ">"
```

## 7. Go hazards

- tagliatelle (`use-field-name`, camel): `HostEntry`'s tags are all single
  words and comply. Any snake_case tag needs the struct-level
  `//nolint:tagliatelle // tuios names its wire fields in snake_case`, as
  wire.go does.
- gocritic `hugeParam` (80 bytes): `AgentRow` is about 190 bytes, so pass
  `*AgentRow` and range rows by index (`rangeValCopy`, 128). `HostEntry`
  holds a slice header and strings, so range it by index too.
- containedctx: a goroutine gets its ctx as an argument. source.go's one
  struct field carries its own nolint.
- noctx: use `exec.CommandContext`. gosec G204 on an argv from `$TUIOS_BIN`:
  `//nolint:gosec // the tuios binary that runs this plugin, named by tuios in $TUIOS_BIN`.
- gosmopolitan and asciicheck: write `⌂` as `"⌂"`, `●` as `"●"`,
  `◐` as `"◐"` and `…` as `"…"`, in tests too.
- err113: no dynamic `errors.New` in a return. Define package errors
  (`errModes`, `errNoTuiosBin`) and wrap them with `%w`.
- sloglint: keys are lower snake or single words (`"code"`, `"error"`), and
  messages are constant strings.
- forbidigo: no `fmt.Print*` outside what main.go already does. The dock logs
  through slog.
- exhaustive: a switch over `clock.Motion` lists `Full`, `Calm` and `Still`
  (see `axisNow`).
- In tests, a JSON request's params marshal map keys sorted, so compare
  `{"host":"buildbox","name":"api"}`, not the order the code wrote them.
- The fake daemon's `Requests()` includes `subscribe`. Filter by verb, and by
  `Host` once Task 3 adds it.
- A request on a relayed connection carries the next id of the same client.
  `Client.Call` already checks that the reply's id matches, so the relay needs
  no special case.
- `time.Unix(0, 0).IsZero()` is false: a remote row's `agent_state_at` may
  be 0. `mergePane` already handles that case as local rows do.
