# tuios-agent-floor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `tuios-agent-floor`, a new project copied from the earlier office and shipped with a tuios plugin manifest, runs in a tuios pane and shows every agent tuios tracks as a person working at a desk. A click, or Tab and Enter, takes the owner to that agent's pane.

**Architecture:** First, the earlier office's scene, TUI, config and art are copied into a new module, `tuios-agent-floor`, without its Claude feed. Then a new package `internal/tuios` talks to the tuios daemon over its JSON socket: one connection for requests, one for the event stream. A `Source` there builds `agent.Scene` snapshots from `list-agents` and `list-windows`. Events trigger those reads again, coalesced, and tool entries name the tool in flight. The TUI draws as the earlier office does. It gains a pointer and pick keys, hit-tests the last frame, highlights a badge, and asks the source to jump.

**Tech Stack:** Go 1.27.4, module `tuios-agent-floor`; `tcell v3.6.0`, `BurntSushi/toml`, `clipperhouse/displaywidth` (as the earlier office has them); the standard library (`net`, `encoding/json`, `bufio`) for the socket. No new dependencies. tuios 0.13.3 as the daemon.

**Spec:** `docs/superpowers/specs/2026-11-26-tuios-agent-floor-design.md` (approved 2026-11-26; revised the same day for the new project, at the owner's word).

**Next plan:** walking (roadmap stage 4), with its own design.

## Global Constraints

- The project is `/home/markis/src/tuios-agent-floor`. The earlier office's repo is read-only. Read it only with `git -C <earlier-office> show fb7c9f5:<path>` or `git … archive fb7c9f5 <paths>`. Never check out, switch, stash or write there. Another agent's zoom run may be working in that tree.
- `.golangci.yml` is copied from the earlier office and belongs to the owner. It is never edited. `golangci-lint run ./...` (v2.15.0) reports 0 issues at every commit. A `//nolint` is allowed only as one line naming the linter with a true reason, and it is listed in the task report.
- Never build, install or run Rust, or compile any part of the reference. Put this line in every subagent's instructions, reviewers' included.
- No test or agent connects to the owner's live tuios daemon (anything under `/run/user/1000/tuios`, or the `$TUIOS_SOCKET` of the session), reads their Claude files, or touches their tmux. A test passes an explicit socket path to a fake daemon, or to the scratch daemon of Task 8. `SocketPath` takes `getenv`, and no test hands it the real environment.
- Don't install into `~/.local/bin`, don't edit `~/.config/tuios/config.toml`, and don't run `tuios plugins install`, `approve`, `enable`, `link` or `dev`. The controller asks the owner after Task 8. `tuios plugins check` is allowed: it only reads the folder.
- Target tuios 0.13.3 (commit 135eb82). Verb parameters and results are in `git -C /home/markis/src/tuios show 135eb82:internal/session/verb_protocol.go`. The wire format is in `135eb82:docs/protocol.md` ("Transport and framing", "Response envelope", "Event stream"). The checkout's newer docs don't count.
- Unix socket paths stay short. A test's socket folder comes from `os.MkdirTemp("", "pxt")` and is removed in `t.Cleanup`, never `t.TempDir()`, which can exceed the 108-byte limit.
- Any text from tuios that reaches the screen passes `agent.DisplaySafe` (labels) or `agent.StripUnsafe` (notices). Nothing tuios sends is logged beyond verb names and error codes.
- Nothing under `internal/scene` imports tcell or calls `time.Now`. `internal/agent` imports neither `internal/scene`, `internal/tui` nor `internal/tuios`.
- No cgo, Linux only, local git only (the repo has no remote). Before each commit: `gofmt -l .` prints nothing, and `go vet ./...`, `go test -race ./...`, `go mod tidy -diff` and `golangci-lint run ./...` pass. Commit subjects follow the earlier office's style (`feat: …`, `fix: …`, `refactor: …`, `test: …`, `docs: …`) and end with the attribution trailer the session gives. Kill only processes you started, by pid.

## Review Focus

1. **The daemon restarts or upgrades while the office is open** (connection drops, `boot_id` changes). The office keeps the last scene, says so in the footer, reconnects, and rebuilds from a fresh list, with no ghost or doubled agent. Test in Task 4.
2. **A storm of events** (one agent running tools as fast as it can, ten agents at once, a `gap`). At most one re-read every 250 ms, and the scene converges on the last list. Test in Task 4.
3. **The office's pane holds less than `admin`** (strict mode). Listing every session is refused, so the office falls back to its own session and says so. A refused jump shows its notice. Tests in Tasks 4 and 6.
4. **The selected or hovered agent goes away**, by closing, a floor change or a re-seat. The highlight clears, Enter does nothing, nothing panics. Test in Task 7.
5. **A click where figures and badges overlap, or on empty floor.** The one drawn last wins. Empty floor clears the hover and jumps nowhere. Test in Task 7.

## File Structure

| Path | Responsibility |
|---|---|
| `assets/`, `internal/scene/…`, `internal/tui`, `internal/config`, `internal/ending`, `internal/logfile`, `internal/panics`, `internal/refimg`, `cmd/snap`, `scripts/` | Copied from the earlier office at fb7c9f5 (Task 1) |
| `internal/agent/` | Copied package, pruned of the feed's parts; gains `DeriveLabel` |
| `internal/tuios/path.go` | Where the daemon's socket is |
| `internal/tuios/client.go` | One request connection: `Call`, the error type |
| `internal/tuios/stream.go` | The event stream: `Subscribe`, `Event`, `Next` |
| `internal/tuios/wire.go` | The rows tuios answers with (`AgentRow`, `SubagentRow`, `WindowRow`, `Entry`) |
| `internal/tuios/tuiostest/daemon.go` | A fake daemon for tests: verbs answered by handlers, events emitted, requests recorded |
| `internal/tuios/mapping.go` | Pure: rows to slots, states to activities, tool names to tool uses, ids |
| `internal/tuios/source.go` | The `Source`: its loop, snapshots, capacities, warnings, reconnects |
| `internal/tuios/jump.go` | `Source.Go`: the verbs that move the focus, and their notices |
| `internal/tuios/e2e_test.go` | The source against a scratch tuios daemon |
| `internal/scene/engine.go` | `Engine.FigureBounds` |
| `internal/tui/app.go` | Pointer and pick keys |
| `internal/tui/hit.go` | Hit test over the last frame |
| `internal/tui/office.go` | `Live.Warning`, `Live.Go`, hover, selection, highlight |
| `cmd/tuios-agent-floor/` | The program: written from the earlier office's program, starting the source |
| `tuios-plugin.toml` | The plugin manifest (Task 8) |

---

### Task 1: Copy the office into tuios-agent-floor

**Files:**
- Copy from the earlier office at fb7c9f5: `assets/`, `internal/scene/`, `internal/tui/`, `internal/config/`, `internal/ending/`, `internal/logfile/`, `internal/panics/`, `internal/refimg/`, `internal/agent/*.go` (the package only), `cmd/snap/`, `scripts/`, `.golangci.yml`, `.gitignore`, `LICENSE`, `go.mod`, `go.sum`
- Create: `README.md`
- Modify: `go.mod`, every `.go` import, `internal/agent/text.go`, `event.go`, `caps.go`, `state.go`, `internal/refimg/sample.go`, `internal/scene/text/badge_test.go`, `internal/config/config.go`, `internal/logfile/logfile.go`, `internal/scene/text/board.go`, `internal/scene/footer/footer.go`
- Test: the copied suites, plus `internal/agent/text_test.go`, `internal/config/config_test.go`, `internal/logfile/logfile_test.go`, `internal/scene/text/board_test.go`

**Interfaces:**
- Produces:
  - Module `tuios-agent-floor`. Every package keeps its name and API, except as listed here.
  - `func agent.DeriveLabel(source, cwd string) agent.Label`: `CwdDerived(JoinLabel(LabelPrefix(source), DisplaySafe(base)))` when `CwdBasename(cwd)` gives a base that is non-empty once made safe, else `PrefixFallback(LabelPrefix(source))`. This is `decode.ClaudeDeriveLabel`'s cwd rule, without its subagent-path rule.
  - Removed from `internal/agent`: `Slot.SessionID`, `Slot.PID`, `Slot.Tmux`, `eqPID`, `PidIdentity`, every `Event` type and its helpers in `event.go` (`TurnKey`, `Resolution`, `RequestKeys`, `Tagged`, …), and `Caps`, `CapsOf`, `ChildEndInference` in `caps.go`. Kept: `ToolDetail`, `TaskDetail`, `GenericDetail`, `ToolDetailFromName`, `Display`, `IsTask` and `LabelPrefix`. Move what `event.go` keeps next to `ToolKind` in `state.go` if `event.go` would hold only that.
  - `config.Path` ends in `tuios-agent-floor/config.toml`. `logfile`'s `program` is `"tuios-agent-floor"`. `text.BoardBrand` is `"tuios-agent-floor"`. `footer.Warning`'s copy says "restart tuios-agent-floor".

- [ ] **Step 1: Copy.** `git -C <earlier-office> archive fb7c9f5 assets internal/scene internal/tui internal/config internal/ending internal/logfile internal/panics internal/refimg internal/agent cmd/snap scripts .golangci.yml .gitignore LICENSE go.mod go.sum | tar -x -C /home/markis/src/tuios-agent-floor`. Then delete `internal/agent/feed`, `reduce`, `claude`, `decode`, `hook`, `proc` and `transcript`. Set `go.mod`'s module to `tuios-agent-floor`, and rewrite every import path that named the earlier module to `"tuios-agent-floor/`.
- [ ] **Step 2: Write the failing tests.**
  - `TestDeriveLabel`: `("claude-code", "/home/u/src/office")` gives `cc·office`, `CwdDerived`. `("kimi", "")` gives `kimi`, `PrefixFallback` (a source whose prefix Task 3 leaves alone). A basename of `"\x1b[31m"` gives the prefix alone.
  - The copied `config` and `logfile` tests that name the earlier office's folder now expect `tuios-agent-floor`.
  - The board test expects `BoardBrand == "tuios-agent-floor"`. A new `TestTheNarrowestBoardShowsTheWholeBrand` builds the board at the smallest office the layout allows (`layout.MinSize()`) and finds `tuios-agent-floor` whole in its first line. If it can't fit, stop and report: the brand is the owner's call.
- [ ] **Step 3: Run `go build ./... ; go test ./...`.** Expected: build errors only in `internal/refimg/sample.go` and `internal/scene/text/badge_test.go` (they import `decode`), and the new tests failing.
- [ ] **Step 4: Implement.** Add `DeriveLabel`. `refimg` and `badge_test` call `agent.DeriveLabel("claude-code", cwd).Text`. Prune `internal/agent` as listed. Rewrite `id.go`'s package comment without "the events decoded from them, the scene state the reducer folds those events into". Rename the four strings. Run `go mod tidy`: `fsnotify` and `golang.org/x/sys` leave if nothing imports them. Write a short `README.md`: what tuios-agent-floor is, that it comes from the earlier office at fb7c9f5 (itself a port of the reference, MIT, see `LICENSE`), and that it has no data source until the next commits.
- [ ] **Step 5: Run the full gate:** `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `go mod tidy -diff`, `golangci-lint run ./...`. Expected: clean. A source scan for the earlier module name shows only comments that name it as the source or history, each listed in the report.
- [ ] **Step 6: Commit** `feat: the office, copied from the earlier office at fb7c9f5`.

### Task 2: The socket client and a fake daemon

**Files:**
- Create: `internal/tuios/path.go`, `client.go`, `stream.go`, `wire.go`, `internal/tuios/tuiostest/daemon.go`
- Test: `internal/tuios/path_test.go`, `client_test.go`, `stream_test.go`

**Interfaces:**
- Produces:
  - `func SocketPath(getenv func(string) string, uid int, exists func(string) bool) string`
  - `type Client struct{…}`, `func Dial(ctx context.Context, path string) (*Client, error)`, `func (c *Client) Call(ctx context.Context, verb string, params, result any) error`, `func (c *Client) Close() error`
  - `type Error struct{ Code, Message string }` with `Error() string` (returns `Code + ": " + Message`)
  - `type Event struct { Seq int64 \`json:"seq"\`; BootID string \`json:"boot_id"\`; Type, Session, Window, State, Reason string; Entry *Entry }` (json names `type`, `session`, `window`, `state`, `reason`, `entry`)
  - `type Live struct{ Seq int64; BootID string }` (the subscribe reply's `result`)
  - `func Subscribe(ctx context.Context, path string, types []string, session string) (*Stream, Live, error)` (`session` empty means every session), `func (s *Stream) Next() (Event, error)`, `func (s *Stream) Close() error`
  - Wire rows, json-tagged with tuios's names: `AgentRow{Session, WindowID, Name, State, Message, BlockedBy, HarnessID, Cwd string; AgentStateAt int64; Meta map[string]string; SubagentList []SubagentRow}`, `SubagentRow{ID, Type, State, Now string; StartedAt, EndedAt int64}`, `WindowRow{WindowID, CustomName string}`, `Entry{Seq, At int64; Kind, Tool, Target string}`
  - `tuiostest.Start(t *testing.T) *Daemon`, `(d *Daemon) Path() string`, `Handle(verb string, fn func(params json.RawMessage) (any, *tuios.Error))`, `Emit(ev map[string]any)` (to every live subscriber, one JSON line), `Requests() []Request` (`Request{Verb string; Params json.RawMessage}`, in arrival order, subscribe included), `Drop()` (closes every connection, keeps listening), `Close()`

- [ ] **Step 1: Write the failing tests.**
  - `TestSocketPathPrefersTUIOSSocket`: with `TUIOS_SOCKET=/x/s.sock`, the result is `/x/s.sock`. `TestSocketPathFallsBack`: `XDG_RUNTIME_DIR=/r` gives `/r/tuios/tuios.sock`. With it unset and `exists("/run/user/1000/tuios/tuios.sock")` true, that path. Otherwise `/tmp/tuios-1000/tuios.sock`.
  - `TestCallReturnsTheResult`: the fake answers `list-agents` with `{"agents":[{"session":"s","window_id":"w","state":"working"}]}`. `Call` decodes into `struct{ Agents []AgentRow }`, and the request recorded is `{"id":…,"verb":"list-agents","params":{"all_sessions":true}}`.
  - `TestCallReturnsTheDaemonsError`: the handler returns `&tuios.Error{Code: "permission_denied", Message: "no"}`. `errors.As` finds that code and message.
  - `TestCallsAreAnsweredInOrder`: 20 `Call`s from 4 goroutines on one `Client` each get their own answer (the handler echoes a param).
  - `TestSubscribeDeliversEventsInOrder`: after `Subscribe(…, []string{"agent-state"}, "")` returns `Live{Seq: 7, BootID: "b1"}`, three `Emit`s arrive from `Next` in order, with fields decoded (`Entry` set for an `agent-activity` line). With session `"work"`, the recorded params carry `"session":"work"`.
  - `TestStreamEndsWhenTheDaemonGoes`: after `Drop()`, `Next` returns an error within 1 s.
  - `TestALineOverTheCapIsAnError`: a response line over 12 MiB makes `Call` fail, without allocating it whole.
- [ ] **Step 2: Run `go test ./internal/tuios/...`.** Expected: FAIL (package missing).
- [ ] **Step 3: Implement.** One JSON line out and one line in per `Call`, with a mutex around each exchange. `id` counts up per client. Lines are read with a `bufio.Reader`, capped at `maxLine = 12 << 20`. The request's `params` is omitted when nil. `Subscribe` dials its own connection, sends `subscribe` with `types` (and `session` when set), reads the reply, then hands out event lines. `Dial` and `Subscribe` honour `ctx` while connecting. `Call` honours it by setting the connection deadline.
- [ ] **Step 4: Run `go test -race ./internal/tuios/...`.** Expected: PASS.
- [ ] **Step 5: Commit** `feat: a client of the tuios socket, and a fake daemon for tests`.

### Task 3: Rows to slots

**Files:**
- Create: `internal/tuios/mapping.go`
- Modify: `internal/agent/caps.go` (`LabelPrefix`)
- Test: `internal/tuios/mapping_test.go`, `internal/agent/caps_test.go`

**Interfaces:**
- Consumes: `AgentRow`, `SubagentRow`, `WindowRow`, `Entry` (Task 2); `agent.DeriveLabel` (Task 1).
- Produces:
  - `LabelPrefix`: `claude-code`→`cc`, `opencode`→`oc`, `codex`→`cx`, `gemini-cli`→`gm`, anything else→the source itself (unchanged rule). `theme.SourceColors.ByPrefix` is not touched, so the new prefixes use the name's tone, as an unknown source does today.
  - `type Pane struct{ Session, Window string }`
  - `func PaneID(window string) agent.ID` = `agent.FromParts("tuios", window)`; `func SubagentID(window, sub string) agent.ID` = `agent.FromParts("tuios-subagent", window+"\x00"+sub)`
  - `func ToolOf(name string) *agent.ToolUse`: the text before the first `:` of `name`, trimmed and made display-safe. Empty gives nil. Otherwise `d := agent.ToolDetailFromName(head)` and `&agent.ToolUse{Detail: new(d.Display()), Kind: agent.ToolKindFromDetail(d)}`.
  - `func ActivityOf(state, message, blockedBy string, tool *agent.ToolUse) agent.Activity`. A `needs_input` reason is the non-empty ones of `blockedBy` and `message`, joined with `": "` and made display-safe, or nil when both are empty. An `errored` reason is `"errored"`, plus `": "` and the message when there is one.
  - `type Lists struct{ Agents []AgentRow; Windows map[string]WindowRow }` (windows by `window_id`)
  - `func Merge(s *agent.Scene, l *Lists, tools map[agent.ID]*agent.ToolUse, now time.Time) map[agent.ID]Pane`: changes `s.Agents` in place, returns every live slot's pane (a subagent maps to its parent's pane).

- [ ] **Step 1: Write the failing tests.**
  - `TestLabelPrefix`: the four prefixes above, and `"kimi"` stays `"kimi"`.
  - `TestActivityOf`, one row per line of the spec's table: `working`+tool→`Running` with that tool; `working`+nil→`Running` with nil `Item`; `needs_input`,`"Allow Bash?"`,`approval`→`RequiresAction` with reason `"approval: Allow Bash?"`; `needs_input` with neither→`RequiresAction` with a nil reason; `errored`,`"stopped on overloaded"`→`RequiresAction` with reason `"errored: stopped on overloaded"`; `idle`, `done`, `unknown`, `limit_reached`→`Idle`.
  - `TestToolOf`: `"Bash: go test ./..."`→Detail `Bash`, `ToolBash`; `"Agent"`→Detail `Delegating`, `ToolTask`; `"Edit"`→`ToolEdit`; `""`→nil.
  - `TestMergeAddsUpdatesAndExits`: rows for windows `a` and `b` add two slots with `Source` = harness, `CreatedAt` = now, and `StateStartedAt` = `time.Unix(0, agent_state_at)`. A second merge with `a` still working on another tool keeps `StateStartedAt`. `a` going `idle` resets it to the row's time. A merge without `b`, or with `b` at `none`, sets `b.ExitingAt` = now. A merge 4.5 s later deletes `b`. `a`'s `Desk` is never touched by `Merge`.
  - `TestMergeLabelsByPaneNameFirst`: `Windows["a"].CustomName = "fix login"` gives `Renamed("fix login")`. With no custom name, `DeriveLabel(harness, cwd)`. A name with control characters is made display-safe. A whitespace-only name falls back to the folder.
  - `TestMergeMakesSubagents`: `SubagentList` `[{id:"s1", type:"Explore", state:"running", now:"Grep: foo"}, {id:"s2", state:"done"}]` on window `a` gives a slot `SubagentID("a","s1")` with `ParentID = PaneID("a")`, `Running` with `ToolSearch`, and label `JoinLabel(LabelPrefix(harness), DisplaySafe("Explore"))` (just the prefix when `type` is empty). `s2` is created already exiting or, if it exists, set exiting. The returned map gives `s1` the pane `{Session, "a"}`.
  - `TestMergeUsesMetaNowBeforeAnyTool`: a `working` row with `Meta["now"] = "Read: x.go"` and no entry in `tools` gives `Running` with `ToolRead`. An entry in `tools` wins over `meta`.
- [ ] **Step 2: Run `go test ./internal/tuios/ ./internal/agent/`.** Expected: FAIL.
- [ ] **Step 3: Implement.** `exitGrace = 4500 * time.Millisecond`, the earlier office's reducer's `ExitGrace`, so the walk-out lasts as it did there. `Merge` never seats anyone. The source seats (Task 4). The activity changes only when `!old.Equal(new)`. `StateStartedAt` moves only when the activity's `Kind` changes. `Merge` leaves `Scene.Today` nil.
- [ ] **Step 4: Run `go test -race ./internal/tuios/ ./internal/agent/`.** Expected: PASS.
- [ ] **Step 5: Commit** `feat: tuios's agents as the office's slots`.

### Task 4: The Source

**Files:**
- Create: `internal/tuios/source.go`
- Test: `internal/tuios/source_test.go`

**Interfaces:**
- Consumes: Task 2's client and stream, Task 3's `Merge`, `PaneID`, `ToolOf`; `agent.Scene.SetCapacities`, `SeatUnseated`, `Clone`; `panics.Run`.
- Produces:
  - `type Config struct { Path string; Session string; Caps [agent.MaxFloors]int; Now func() time.Time }`. `Session` is `$TUIOS_SESSION`, `""` outside a pane. `Now` nil means `time.Now`.
  - `func Start(ctx context.Context, cfg *Config) *Source`
  - `func (s *Source) Scene() *agent.Scene`: the newest snapshot, never nil after `Start`, never changed by anyone.
  - `func (s *Source) SetCapacities(caps *[agent.MaxFloors]int)`
  - `func (s *Source) Warning() string`
  - `func (s *Source) Failed() <-chan error`, `func (s *Source) Done() <-chan struct{}`
  - unexported, for Task 6: `func (s *Source) paneOf(id agent.ID) (Pane, agent.Label, bool)`, `func (s *Source) client() *Client`

- [ ] **Step 1: Write the failing tests** against `tuiostest`, with a fake clock (`Config.Now`) and `Caps` `{4}`.
  - `TestStartListsEverySession`: the first requests are `list-agents {"all_sessions":true}` and `list-windows {"session":X}` for each session in the answer, then `subscribe` with types exactly `["agent-state","agent-activity","window-closed","window-retitled","session-closed"]` and no session. Two agents end up seated at desks 0 and 1 of floor 0.
  - `TestAnEventReReadsTheLists`: an `agent-state` emit leads to one more `list-agents` within 300 ms, and the scene shows the new state.
  - `TestAStormReReadsAtMostEvery250ms`: 200 `agent-activity` `tool` emits in 100 ms lead to at most 2 `list-agents`. The scene ends with the last tool's name.
  - `TestToolEntriesNameTheToolInFlight`: an entry `{kind:"tool", tool:"Edit"}` on window `a` makes `a` `Running` `ToolEdit` without waiting for a list. `{kind:"tool_done"}` clears `Item`, and so do `tool_failed`, `turn_end` and `prompt`. `subagent_start` and `subagent_stop` trigger a re-read.
  - `TestAGapReReads`: a `gap` emit leads to a re-read.
  - `TestTheDaemonGoingAwayKeepsTheSceneAndRetries`: after `Drop()`, `Warning()` is `"tuios went away — retrying"` and the scene still holds both agents. Retries back off 250 ms, 500 ms, 1 s, … up to 5 s. When the fake answers again, the source re-subscribes, re-lists and the warning clears.
  - `TestANewBootRebuilds`: on reconnect, `subscribe` answers another `boot_id` and `list-agents` lists only `c`. `a` and `b` walk out (exiting), and their tool entries are forgotten.
  - `TestNoDaemonAtStart`: a path where nothing listens gives `Warning()` = `"tuios is not running — retrying"`, an empty scene, and no failure.
  - `TestRefusedAllSessionsFallsBack`: `list-agents` with `all_sessions` answers an error. The source lists with `{"session": cfg.Session}` from then on, subscribes with that session, and `Warning()` is `"sees only this session — every session needs the admin grant"`. With `cfg.Session == ""`, it keeps retrying the full list instead.
  - `TestCapacitiesReseat`: `SetCapacities(&[…]{1})` with two agents leaves one seated and one unseated in the next snapshot. `{3}` seats both again, oldest first.
  - `TestScenesAreSnapshots`: a scene returned before an update doesn't change after it.
  - `TestAPanicFailsTheSource`: a test-only panic, hooked through an unexported `mergeFunc` variable, sends a `panics` error on `Failed()`.
- [ ] **Step 2: Run `go test ./internal/tuios/`.** Expected: FAIL.
- [ ] **Step 3: Implement.** One goroutine owns the scene, and the stream reader is a second one. Both run under `panics.Run`, which sends to `Failed`. Events only mark the lists dirty. A timer then runs one re-read no sooner than `refreshEvery = 250 * time.Millisecond` after the last. After `Merge`, the loop seats with `s.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return new(now) })`, as the earlier office's reducer did. It publishes `scene.Clone()` through an `atomic.Pointer`. A ticker of 500 ms runs `Merge` with the last lists, so exits expire without events. Capacities arrive through an `atomic.Pointer` plus a wake channel and run `scene.SetCapacities(caps, now)`. The three warning strings are exactly the ones in the tests. `Done` closes when both goroutines have ended after `ctx` ends.
- [ ] **Step 4: Run `go test -race -count=3 ./internal/tuios/`.** Expected: PASS, three times.
- [ ] **Step 5: Commit** `feat: the office's agents, from tuios`.

### Task 5: The program

**Files:**
- Create: `cmd/tuios-agent-floor/main.go`, written from `git -C <earlier-office> show fb7c9f5:cmd/main.go`
- Create, from the same folder's tests: `cmd/tuios-agent-floor/main_test.go`, `config_test.go`, `crash_test.go`, `hangup_test.go`, `sigpipe_test.go`, `stalled_test.go`, `suspend_test.go`, `office_test.go`, `house_test.go`
- Modify: `internal/tui/office.go`, `internal/scene/footer/footer.go` (remove `Warning`), `README.md`
- Test: those, and `internal/tui/office_test.go`

**Interfaces:**
- Consumes: `tuios.Start`, `tuios.Config`, `tuios.SocketPath`, `Source.Scene`, `Warning`, `SetCapacities`, `Failed`, `Done` (Task 4).
- Produces:
  - `tui.Live`: `Dead func() []string` is replaced by `Warning func() string`, which gives the footer's warning, or `""` for none. `Scene`, `Seats` and `MostDesks` stay.
  - `cmd/tuios-agent-floor`'s `live` interface: `Scene() *agent.Scene`, `Warning() string`, `SetCapacities(caps *[agent.MaxFloors]int)`, `Failed() <-chan error`, `Done() <-chan struct{}`. `office.start` is `func(ctx context.Context, cfg *tuios.Config) live`, and `startSource` wraps `tuios.Start`.
  - Flags: `--theme`, `--motion`, `--weather` and `--max-desks`, as the earlier office has them. No `--socket`, no `--claude-dir`.

- [ ] **Step 1: Port the tests first.** Keep every earlier office test whose subject is the terminal, signals, crashes, the config or the office's frames, with any fake feed replaced by a fake `live`. Leave out those whose subject is the feed's sources, its hook socket, Claude's directory, or Ctrl+Z lending the socket. List each one left out in the report. New: `TestFlagsAreGone`: `--socket x` and `--claude-dir x` fail with status 2, like any unknown flag. `TestTheSourceGetsTheSessionAndSocket`: with `getenv` giving `TUIOS_SOCKET=/s` and `TUIOS_SESSION=work`, the started config has `Path=/s` and `Session=work`, and `Caps` equal to `office.Boot`'s. `TestTheFooterShowsTheSourcesWarning` (in `internal/tui`): a `Live.Warning` of `"tuios went away — retrying"` puts that text in the footer's warning tier.
- [ ] **Step 2: Run `go test ./cmd/tuios-agent-floor/ ./internal/tui/`.** Expected: FAIL.
- [ ] **Step 3: Implement.** From the earlier office's `main.go`, drop `placeFlags`, `options.feed`, `app.OnSuspend(…)`, `releaseWait` and `sourcesOf`. Every message says `tuios-agent-floor`. The package comment says the office shows the agents tuios tracks, reads them from tuios's socket, and writes only its log and crash file. `run`'s state-folder warning names the log and the crash file, not the day's count. `README.md` gains usage: the office runs inside tuios, reads `$TUIOS_SOCKET`, and takes the four flags.
- [ ] **Step 4: Run the full gate.** Expected: clean.
- [ ] **Step 5: Commit** `feat: tuios-agent-floor shows tuios's agents`.

### Task 6: Going to an agent's pane

**Files:**
- Create: `internal/tuios/jump.go`
- Test: `internal/tuios/jump_test.go`

**Interfaces:**
- Consumes: `Source.paneOf`, `Source.client` (Task 4).
- Produces: `func (s *Source) Go(id agent.ID)`. It returns at once, and the verbs run on a goroutine of their own (under `panics.Run`). A `Go` while one is still running is dropped. A failure becomes a notice that `Warning()` returns ahead of any lasting warning, for `noticeFor = 4 * time.Second`. `cmd/tuios-agent-floor`'s `live` interface gains `Go(id agent.ID)`.

- [ ] **Step 1: Write the failing tests.**
  - `TestGoSameSessionFocuses`: with `Config.Session = "work"`, `Go` on an agent in `work` window `w1` sends exactly `focus-window {"session":"work","window":"w1"}`.
  - `TestGoOtherSessionSwitchesFirst`: an agent in `api` sends `switch-session {"name":"api"}`, then `focus-window {"session":"api","window":"w2"}`, in that order.
  - `TestGoSubagentGoesToItsParent`: the subagent's id sends the parent's window.
  - `TestGoUnknownSendsNothing`: an id not in the scene sends no request and leaves no notice.
  - `TestARefusalIsANotice`: `focus-window` answers `{code:"window_not_found", message:"gone"}`. `Warning()` is `"couldn't go to cc·api: gone"` (the label, then the message through `agent.StripUnsafe`) for 4 s on the fake clock, then the lasting warning or `""`.
  - `TestOneJumpAtATime`: a handler that blocks makes a second `Go` send nothing.
- [ ] **Step 2: Run `go test ./internal/tuios/`.** Expected: FAIL.
- [ ] **Step 3: Implement**, then wire `Go` into `cmd/tuios-agent-floor`'s `live` interface and its fakes.
- [ ] **Step 4: Run `go test -race ./...`.** Expected: PASS.
- [ ] **Step 5: Commit** `feat: go to an agent's pane in tuios`.

### Task 7: Pointing and picking

**Files:**
- Create: `internal/tui/hit.go`
- Modify: `internal/scene/engine.go`, `internal/tui/app.go`, `internal/tui/office.go`, `cmd/tuios-agent-floor/main.go`
- Test: `internal/scene/engine_test.go`, `internal/tui/hit_test.go`, `app_test.go`, `office_test.go`

**Interfaces:**
- Consumes: `scene.Frame{Placements, Text}`, `text.LineAt`, `text.Cells`, `text.BadgeMarker`; `Source.Go` (Task 6).
- Produces:
  - `func (e *Engine) FigureBounds(p figure.Placement) image.Rectangle`: in pixels, `p.TopLeft` plus the size of `pack.Piece(p.Piece).FrameAt(p.Frame)`.
  - `func hitTest(f *scene.Frame, bounds func(figure.Placement) image.Rectangle, col, row int) (agent.ID, bool)`: badges first, last drawn first. A badge covers the cells `text.LineAt(b.At, text.Over, text.Cells(text.BadgeMarker)+text.Cells(b.Name.Glyphs()), f.Text.Within)` gives. Then placements, last first, where the figure's pixel rectangle holds pixel `(col, 2*row)` or `(col, 2*row+1)`.
  - `type PickKey int` with `PickNext`, `PickPrev`, `PickGo`, `PickClear`; `func (a *App) OnPickKey(pick func(PickKey))`: Tab→Next, Backtab (Shift+Tab)→Prev, Enter→Go, Esc→Clear. Unset, they do nothing.
  - `func (a *App) OnPointer(point func(col, row int, press bool))`, called on each `*tcell.EventMouse`. `press` is true when button 1 is down now and wasn't on the previous mouse event. Each call is followed by a paint.
  - `tui.Live.Go func(id agent.ID)`; `func (o *Office) Point(col, row int, press bool)`; `func (o *Office) Pick(k PickKey)`
  - `FooterKeys = " [tab]pick [enter]go [p]ause [q]uit "` (`FooterAlertKeys` unchanged)

- [ ] **Step 1: Write the failing tests.**
  - `TestFigureBounds`: for a placement of `art.Typing` frame 0 at `(10, 20)`, the rectangle is `(10,20)` to `(10+w, 20+h)`, with w and h read from the bundled pack.
  - `TestHitTestPrefersTheLastDrawn`: two placements overlapping at a cell return the second's id. A badge over a figure returns the badge's agent. Empty floor returns false. The bottom half-pixel row of a cell counts.
  - `TestTabWalksTheFloorInDeskOrder`: agents at desks 2, 0, 1 are picked 0, 1, 2 in turn, then back to 0. Shift+Tab goes the other way. Esc clears.
  - `TestEnterGoesToThePicked`: `Live.Go` is called with the picked id. With nothing picked, it isn't called.
  - `TestClickGoesAndPicks`: a press on a figure calls `Live.Go` with its id and makes it the pick. Motion without a press only hovers. A press on empty floor calls nothing and clears the hover.
  - `TestTheHighlightedBadgeIsInverted`: the hovered badge, or the picked one when nothing is hovered, has `Plate = th.UI.TooltipTitle` and `Name.Ink = th.UI.TooltipBg`. Every other badge keeps its inks. Contrast is symmetric, so the pair already passes wherever the theme's tooltip passes.
  - `TestAGoneAgentDropsItsHighlight`: once the picked agent leaves the shown floor's placements (exit, floor key, re-seat), the next frame has no highlight and Enter calls nothing.
  - `TestTheAppReportsPresses` (`app_test`): a simulated screen sends mouse down, a move while down, up, then down. `OnPointer` sees `press` true, false, false, true.
- [ ] **Step 2: Run `go test ./internal/scene/ ./internal/tui/`.** Expected: FAIL.
- [ ] **Step 3: Implement.** The `Office` keeps the last frame's placements and text, the frame being painted on the App's goroutine, which is the only one using them. The highlight is applied to `f.Text` in `Office.Paint` after `Render`, so `internal/scene` doesn't change beyond `FigureBounds`. In `main.go`: `app.OnPickKey(office.Pick)` and `app.OnPointer(office.Point)`, and `Live.Go` is the source's `Go`.
- [ ] **Step 4: Run the full gate.** Expected: clean.
- [ ] **Step 5: Commit** `feat: point at an agent, or pick one with Tab, and go to it`.

### Task 8: End to end against a scratch tuios, the plugin manifest, and setup notes

**Files:**
- Create: `internal/tuios/e2e_test.go`, `tuios-plugin.toml`
- Modify: `README.md` (section "In tuios")

**Interfaces:**
- Consumes: `Start`, `Config`, `Client` (Tasks 2 and 4).

- [ ] **Step 1: Write `TestTheSourceAgainstAScratchTuios`.** It is skipped under `-short`, and when `exec.LookPath("tuios")` fails. It builds an isolated environment as `isolate` in `/home/markis/src/tuios/justfile` does. `XDG_RUNTIME_DIR`, `XDG_CONFIG_HOME`, `XDG_CONFIG_DIRS`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`, `XDG_DATA_HOME` and `TMPDIR` all point under one `os.MkdirTemp("", "pxt")` folder (`run` at mode 0700). `TUIOS_SESSION`, `TUIOS_PANE_ID`, `TUIOS_PANE_TOKEN`, `TUIOS_WINDOW_ID`, `TUIOS_SOCKET`, `TUIOS_HOST` and `TUIOS_SSH` are removed. Then:
  1. Start `tuios daemon` with that environment, as a child whose pid the test keeps.
  2. Wait up to 10 s for `$XDG_RUNTIME_DIR/tuios/tuios.sock`.
  3. `Call` `new-session {"name":"e2e"}`, then `new-window {"session":"e2e","command":["sh","-c","tuios set-agent-state working --harness claude-code -m e2e; sleep 60"]}`.
  4. `Start` a source on that socket, and wait up to 10 s for one agent `Running` with `Source == "claude-code"`.
  5. `Call` `close-window` on that window, and wait up to 5 s for the agent's `ExitingAt`.
  6. Cleanup sends `kill-server`, then kills the daemon's pid if it's still alive after 2 s, then removes the folder.
- [ ] **Step 2: Run `go test -run TestTheSourceAgainstAScratchTuios -v ./internal/tuios/`.** Expected: PASS, with tuios 0.13.3 on `PATH`. Then check that no `tuios daemon` started by the test is left: `pgrep -f "tuios daemon"` lists only pids that existed before the run.
- [ ] **Step 3: Write `tuios-plugin.toml`** exactly as the spec's "How the office opens" gives it. Run `tuios plugins check /home/markis/src/tuios-agent-floor` (skip if `tuios` isn't on `PATH`, and say so). Expected: no problem reported. If 0.13.3 refuses a key, report the exact message and don't guess another.
- [ ] **Step 4: Write the README's "In tuios" section.** Build with `go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor`. Add the config entry from the spec verbatim (`key = "prefix+alt+o"`, `type = "pane"`, `command = "tuios-agent-floor"`, `description = "Office"`), and say to check the key with `tuios keybinds doctor`. Add the keys: Tab and Shift+Tab, Enter, Esc, a click, `j`/`k`, `p`, `q`. Say that the office needs the pane's `admin` grant (the open default) to see every session and to jump. Say that the config lives at `~/.config/tuios-agent-floor/config.toml`, where a `config.toml` from the earlier office can be copied, since the keys are the same. Add the plugin: `tuios plugins install --grant admin /home/markis/src/tuios-agent-floor` from a terminal outside tuios, why it asks for `admin`, and that each rebuild needs `tuios plugins approve --grant admin local.tuios-agent-floor` again.
- [ ] **Step 5: Run the full gate.** Expected: clean.
- [ ] **Step 6: Commit** `feat: the tuios plugin manifest; test: the source against a scratch tuios; docs: setting it up`.

After Task 8, the controller asks the owner before the live check: may it build `tuios-agent-floor` into `~/.local/bin`, and may it add the config entry, or will they? Installing the plugin is the owner's step, from a terminal outside tuios, whenever they want it. The live check is theirs. Open the office with the key, see agents from every session, hover, Tab, click one, and land in its pane.
