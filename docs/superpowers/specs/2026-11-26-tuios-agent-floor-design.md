# tuios-agent-floor: design

Date: 2026-11-26. Project: `/home/markis/src/tuios-agent-floor`, a new repo. Its
code is copied from the earlier office's `main` at fb7c9f5. That project itself
is left as it is.

## Why

The owner now works in tuios (github.com/Gaurav-Gosain/tuios), a terminal
multiplexer and window manager that already tracks coding agents: their state,
an Inbox, mail between agents, fleets. The earlier office, the owner's Go office,
was going to grow its own zoom into an agent and a way to type into its terminal. tuios already does the multiplexing and the terminal
management. What it lacks is the office: the owner's agents drawn as people
working at desks.

So a new project, tuios-agent-floor, takes that office and runs it in a tuios
pane. It shows the animated office of every agent tuios tracks. A click on an
agent takes the owner to that agent's real pane in tuios.

The owner's words:

- "It should show an animation of the agents working on their work."
- "when you click/zoom on the agents, it sends you to their terminal."
- "tuios replaces it, drop the standalone mode."
- Approach A (below): "go with A".
- "Leave the earlier office directory as is, create another project and copy in what
  you need from it, let's call this new plugin tuios-agent-floor".
- On being a tuios plugin: "Use 2, eventually this will be a plugin, whichever
  is easier for you to develop." Option 2 was: the config key while developing,
  and a plugin manifest for when it's stable.

## Goals

1. The office opens in a tuios pane, beside the owner's other panes, from a key
   or from tuios's command palette.
2. The office holds every agent tuios tracks on this machine, in every session,
   whatever the harness (Claude Code, Codex, Gemini CLI, opencode and the rest
   tuios detects).
3. Each agent looks the way its tuios state says. A working agent types, and
   its badge names the tool it runs. An agent that needs the person shows the
   waiting signal. Agents at rest look at rest.
4. A click on an agent moves tuios's focus to that agent's pane, switching
   session and workspace as needed. The keyboard does the same. The office
   stays open where it was.
5. Everything the earlier office draws today carries over unchanged: the typing loops,
   the falling sheets, badges, the board, floors and the move back downstairs,
   weather, themes, motion levels, the config, crash safety.

## Non-goals for this slice

- Running outside tuios. The earlier office's Claude feed isn't copied (see What is
  copied).
- Any change to the earlier office. Its repo, branches and working tree stay as they are.
- Walking, the side panels and atmosphere. These were stages 4, 5 and 6 of the
  earlier office's roadmap. They follow this slice, in that order, each with its own
  design.
- Agents on other machines (`tuios hosts`).
- Any change to tuios itself.
- Installing the plugin. The repo gets its manifest in this slice, but
  installing it, with `admin`, is the owner's step (see "How the office
  opens").
- The day's count kept in `today.json`. See the mapping section.

## Anti-goals

These would make the work a failure even if it ran.

- A fork of tuios, or anything that needs tuios patched to work.
- The office typing into an agent, answering its prompts or sending it keys.
  The office reads, and it moves the focus. Nothing more.
- Polling tuios on a timer when the event stream can say what changed.
- Showing agent text unsanitized. tuios marks activity text as untrusted. The
  office passes anything it shows through `agent.StripUnsafe` and
  `agent.DisplaySafe`, as the earlier office does.

## Constraints

- The earlier office's repo is read-only. Copy from its `main`
  at fb7c9f5 with `git -C <earlier-office> archive fb7c9f5 <paths>`,
  which reads git's objects and never its working tree or `HEAD`. A zoom run
  may be working in that tree.
- The Go module is `tuios-agent-floor` and the binary is `tuios-agent-floor`. Its config
  is `~/.config/tuios-agent-floor/config.toml` and its log and crash file live in a
  `tuios-agent-floor` state folder, so it never shares a file with the earlier office.
- `.golangci.yml` is copied from the earlier office unchanged. It belongs to the owner.
  Never edit it. All code passes it with 0 issues.
- `LICENSE` is copied unchanged (MIT, the original author's), since the art and
  much of the code come from the reference by way of the earlier office.
- No Rust. The owner allowed only building the reference's `snapshot` example in a
  throwaway folder, to make reference images. Put this rule in every
  subagent's instructions, reviewers included.
- Tests never touch the owner's live tuios daemon, Claude files, sockets or
  tmux. The owner runs the live check.
- Use only tuios's promised surface: the JSON verbs over the socket, the
  `TUIOS_*` variables a pane gets, and `[[keybindings.command]]` in the config.
  Don't import tuios's Go packages. Its module is
  `github.com/Gaurav-Gosain/tuios`, the useful parts are `internal/`, and `pkg/`
  would pull in the whole tree.
- The installed tuios is 0.13.3 (commit 135eb82, `[pure-Go backend]`). It has
  `[[keybindings.command]]` with `type = "pane"`, `list-agents`,
  `list-windows`, `subscribe`, `focus-window` and `switch-session`. Use nothing
  newer. The checkout at `/home/markis/src/tuios` is 470 commits past that
  release, so check anything read there against 0.13.3
  (`git -C /home/markis/src/tuios show 135eb82:docs/protocol.md`, and the same
  for `docs/AGENT_STATE.md` and `docs/KEYBINDINGS.md`). `docs/protocol-verbs.md`
  doesn't exist at 0.13.3. A verb's parameters are in
  `internal/session/verb_protocol.go` at 135eb82, which is what
  `tuios list-verbs` prints.
- Pane grants. Listing every session's agents (`list-agents` with
  `all_sessions: true`), `focus-window` and `switch-session` each need
  `admin`. On tuios's open default a pane the person opens holds `admin`. The
  owner's panes show `TUIOS_PANE_GRANTS=admin`, and their
  `~/.config/tuios/config.toml` has no `[agents.permissions]`, so they're on the
  open default. A pane that a plugin opens holds no more than the plugin
  (0.13.3 `docs/PLUGINS.md`, `internal/session/herdr_plugins.go:727`). When the
  office's pane holds less (strict mode), it shows what it may read and says so
  in the footer, and a click gives the refusal notice.
- The owner's Claude Code `settings.json` already runs
  `tuios agent-hook claude-code`, so the activity ring the badges rely on gets
  filled.

## Approaches

- **A. A program in a tuios pane.** Chosen by the owner, as a new project,
  tuios-agent-floor, with its own lint config. Its program runs in a tuios pane,
  reads agents from tuios's event stream, and asks tuios to focus a pane on a
  click. tuios is unchanged. The cost is that the office draws only inside its
  own pane. A was first framed as a tuios plugin. The builder check found that
  a plugin's pane holds no more than the plugin, so packaging it that way needs
  an `admin` plugin. The owner chose a key in their tuios config for
  development, and a plugin manifest added once the office works (option 2).
  A was then to be built inside the earlier office's repo. The owner chose a new project
  instead, so that project stays as it is.
- **B. Built into tuios.** Rejected. Porting the scene into tuios's window
  manager would let the office draw anywhere in tuios's chrome. But it means
  carrying a permanent fork of a repo with daily upstream commits, under tuios's
  conventions and check gate.
- **C. Offer it to tuios's first-party `plugins/` folder.** Possible later, once
  A works. Not part of this work.

## Design

### How the office opens

tuios-agent-floor is an ordinary program that runs in a tuios pane. It's opened two
ways, one for now and one for later.

**While developing: a key.** The owner's `~/.config/tuios/config.toml` gets one
entry:

```toml
[[keybindings.command]]
key = "prefix+alt+o"
type = "pane"
command = "tuios-agent-floor"
description = "Office"
```

`type = "pane"` opens a new pane next to the focused one, and closes it when
the program exits. `description` is the entry's name in the command palette.
A pane the person opens holds `admin` under the open default, so the office
can list every session and move the focus without anything to approve, and a
rebuild needs no approval either. The key `prefix+alt+o` is my call. Check it
is free with `tuios keybinds doctor` after adding it. Running `tuios-agent-floor` by
hand in any tuios pane works the same.

The binary goes to `~/.local/bin/tuios-agent-floor`, which comes first on the
owner's `PATH`. Its own name means the earlier binary is never touched.

**Once it works: a plugin.** The owner said it will be a plugin eventually, and
left the timing to the builder. The repo gets a `tuios-plugin.toml` at its root
in the last task, once the office works and rebuilds are rare:

```toml
api = 1
id = "local.tuios-agent-floor"
name = "Office"
version = "0.1.0"
description = "Your agents as people working in an office; click one to go to its pane"
min_tuios = "0.13.3"
platforms = ["linux"]

[permissions]
grants = ["admin"]

[[build]]
command = ["go", "build", "-o", "bin/tuios-agent-floor", "./cmd/tuios-agent-floor"]

[[process]]
id = "office"
run = "pane"
title = "Open the office"
placement = "split"
command = ["./bin/tuios-agent-floor"]
```

A pane a plugin opens holds no more than the plugin, so the plugin asks for
`admin`: listing every session and moving the focus both need it. The owner
installs it from a terminal outside tuios with
`tuios plugins install --grant admin /home/markis/src/tuios-agent-floor` and types
`admin` to approve. The approval hashes `bin/tuios-agent-floor`, so each rebuild
drops `admin` at the plugin's next start until the owner runs
`tuios plugins approve --grant admin local.tuios-agent-floor` again. That's why the
key is the development path. The two can coexist. `.gitignore` already ignores
`bin/`, so the built binary stays out of git.

Installing the binary, adding the key to the owner's tuios config and
installing the plugin all happen with the owner's OK, or by the owner. Those
are their files and their tuios.

### Data: a tuios source

A new package (for example `internal/tuios`) is a small client of tuios's JSON
socket: one JSON request per line and one response per line, over the unix
socket at `$TUIOS_SOCKET`. Without that variable, the client uses the default
path rule in tuios's `docs/protocol.md` ("Connecting"). The client opens two
connections: one for requests and one for the event stream.

1. At start, the client calls `list-agents` with `all_sessions: true`, and
   `list-windows` for each session with agents. This gives the starting scene.
2. It subscribes with no session (meaning every session) to these types:
   `agent-state`, `agent-activity`, `window-closed`, `window-retitled` and
   `session-closed`. A `gap` event always arrives when there is one.
   `agent-activity` is opt-in and never replayed, so it must be named in
   `types`. An `agent-state` event carries only `session`, `window`, `pty_id`
   and `state`. Any of these events marks the lists stale, and the client
   reads them again, at most every 250 ms, for the rest: harness, folder,
   message, `blocked_by`, `meta`, `subagent_list`, and `list-windows`'
   `custom_name`. `get-agent-state` carries no folder or name.
3. On a gap, a reconnect or a changed `boot_id`, it reads the lists again and
   rebuilds the scene from them.
4. If the daemon goes away, the office keeps drawing the last scene. The
   footer warns that tuios is gone, and the client retries with a backoff.
   This replaces the earlier office's warning about dead sources.

The source builds the `agent.Scene` itself. tuios has already merged hooks,
screen rules and process checks into one state per pane, so the office takes
that state as given. The earlier office's reducer isn't copied.

The office's main, `cmd/tuios-agent-floor`, is written from the earlier office's
`cmd/main.go`. That file defines a `live` interface with `Scene`,
`Deaths`, `SetCapacities`, `Release`, `Retake`, `Failed` and `Done`, and
`tui.Live` takes `Scene`, `Dead` and `Seats`. `Release` and `Retake` existed
only to lend the earlier office's hook socket out during Ctrl+Z, so they don't come
over. The "tuios gone" warning takes the place of `Deaths`.

#### Mapping tuios to the scene

The state a tuios pane reports maps to `agent.Activity` like this.

| tuios | Office |
|---|---|
| `working` | `Running`. `Item` comes from the pane's newest open `tool` entry in `agent-activity`, through `ToolDetailFromName` on the tool's name. A `tool_done` or `tool_failed` for that call clears `Item`. Before any activity has arrived, use the first word of `list-agents`' `meta.now`, such as `Bash` from `"Bash: go test ..."`. |
| `needs_input` | `RequiresAction`, with `Reason` taken from `blocked_by` and `message`, sanitized. |
| `errored` | `RequiresAction` with the reason "errored". tuios counts it as needing the person (`needs_you`). My call. |
| `idle`, `done`, `unknown`, `limit_reached` | `Idle`. Giving `done` or `limit_reached` its own look can come later. |
| `none`, or gone from the list | Set `ExitingAt`, so the exit animation plays as it does in the earlier office, then drop the slot. |

Subagents come from the pane's `subagent_list` in `list-agents`. The
`subagent_start` and `subagent_stop` entries in `agent-activity` carry no id,
so they only mark the lists stale. Each subagent is a child slot whose
`ParentID` is the pane's slot. The office already draws subagents (the cap ink
in `figure/effects.go`). A click on a subagent goes to its parent's pane.

The slot's fields:

- `ID`: from the tuios window id. It's stable for the pane's life.
- `Source`: the `harness_id`. `agent.LabelPrefix` needs a short prefix for each
  harness tuios names (`claude-code` is `cc`; add `codex`, `gemini-cli`,
  `opencode` and a fallback).
- `Label`: the pane's name when the person named it (`list-windows`'
  `custom_name`, as a `Renamed` label), else the prefix plus the folder name of
  `cwd` (`CwdDerived`).
- The pane's address (session and window id) is kept by the source beside the
  scene. It's what a click needs. The earlier office's `PID`, `Tmux` and `SessionID`
  fields don't come over.
- `StateStartedAt`: from `agent_state_at`. `CreatedAt`: when the office first
  saw the pane.
- Fields tuios doesn't give stay empty: `RunningMS`, `TokensUsed`, `Model`,
  `Effort`, `LastUsage`. The badge and the board must read well with these
  empty.

Seating doesn't change. `Scene.SetCapacities` and `SeatUnseated` come over as
they are, including the owner's rule that agents move back downstairs when a
lower floor has a free desk. The source holds the scene and seats it when the
office reports new capacities.

`Scene.Today` stays nil, so the board shows no count for the day. My call: the
count lived in the earlier office's `today.json`, and tuios gives nothing that matches
it. A count built from tuios can come later.

### Going to an agent

- **Mouse.** tcell mouse events are already on (the earlier office's
  `internal/tui/term.go:516`), and tuios passes clicks to a pane program that
  asks for them. A left click is tested against the last frame's
  `Frame.Placements`. Each placement covers its `TopLeft` plus its frame's
  size, in pixels, where one cell is one pixel wide and two tall. The badge's
  cells count too. Placements are drawn last-on-top, so the last hit wins.
- **Hover.** The figure under the pointer is highlighted, for example its badge
  in a brighter ink. It costs nothing, since motion events are already on.
- **Keyboard.** Tab and Shift+Tab move a selection through the agents on the
  floor shown, in desk order. Enter goes to the selected agent and Esc clears
  the selection. `j`/`k` for floors and `q` to quit stay as they are. My call on
  the keys. The footer's key hints list them.
- **The jump.** If the agent's session is the office's own (`$TUIOS_SESSION`),
  the office sends `focus-window` with that window. Otherwise it sends
  `switch-session` to the agent's session first, which switches the client
  showing the office's session, then `focus-window`. The office never closes.
  It stays in its split.
- **When it fails**, because the window has gone or a grant refused it, the
  footer says so for a few seconds.

### What is copied

From the earlier office's `main` at fb7c9f5:

- `assets/`, `internal/scene/...`, `internal/tui`, `internal/config`,
  `internal/ending`, `internal/logfile`, `internal/panics`, `internal/refimg`,
  `cmd/snap`, `scripts/`, `.golangci.yml`, `.gitignore` and `LICENSE`, with
  their tests and test data.
- `internal/agent`, the package itself only, none of its subpackages. Pruned
  of what only the feed used: the event types in `event.go` (keeping
  `ToolDetail` and its helpers), `Caps`, `CapsOf` and `ChildEndInference`
  (keeping `LabelPrefix`), and `Slot`'s `SessionID`, `PID` and `Tmux`.
- `decode.ClaudeDeriveLabel`'s cwd rule, which becomes `agent.DeriveLabel`.
  `refimg` and the badge tests use it.
- The earlier office's terminal handling, crash safety, signals, config warnings
  and their tests, as `cmd/tuios-agent-floor`, without the feed.

The program's own name changes everywhere it's said. The config and state
folder become `tuios-agent-floor`, the log and messages say `tuios-agent-floor`, and the
board's brand says `tuios-agent-floor` if the narrowest board shows it whole.

Not copied: `internal/agent/feed`, `reduce`, `claude`, `decode`, `hook`, `proc`
and `transcript`; `cmd/feed`; the `--socket` and `--claude-dir` flags; the hook
socket shared with the reference; `today.json`; the earlier office's `docs/superpowers/`
history; anything from the `zoom` branch (the emulator, the tmux client, the
split view). Ctrl+Z still suspends the office in its pane, without the feed's
hooks.

The deferred items in the owner's earlier office notes about the scene, the TUI and
tests carry over to tuios-agent-floor. Those about the feed, hooks, transcripts or
tmux don't.

### Testing

- **The source**, against a fake daemon: a unix socket in a temp folder that
  answers line-delimited JSON and sends events the test writes. Pin each row of
  the mapping table. Pin that a gap and a changed `boot_id` re-list, and that a
  daemon going away gives the warning and a retry.
- **Going to an agent:** pin the hit test on placements, including overlaps.
  The fake daemon records the verbs, and the tests pin their order: same
  session, other session, and a refusal.
- **End to end:** one test starts a throwaway tuios daemon (`tuios` from
  `PATH`, on a socket in a scratch folder, never the owner's), opens a pane
  that runs `tuios set-agent-state working`, and checks that the agent shows up
  in the office's scene. It's skipped when `tuios` isn't on `PATH`. My call.
- The copied image tests pass unchanged.
- **The plugin manifest:** `tuios plugins check` on the repo reports nothing
  wrong. Nothing installs it in a test.
- **The owner's live check:** add the key, open the office, see their agents
  in every session, click one and land in its pane. Later, install the plugin
  and open the office from the palette.

## Left to the builder

Package and type names. The exact verb parameters in 0.13.3. Retry timings.
What the footer shows for the selected agent. The order of the work.

## Later, not in this slice

Walking (stage 4), the side panels (stage 5) and atmosphere (stage 6). A floor
per tuios session. Agents on other machines through `subscribe` with `hosts`.
A dock cell from the plugin (for example "3 working") that opens the office on
a click, which needs the `ui` grant too. Offering the plugin to tuios's
`plugins/` folder.
