package tuios_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/tuios"
	"tuios-agent-floor/internal/tuios/tuiostest"
)

const (
	warnGone    = "tuios went away — retrying"
	warnAbsent  = "tuios is not running — retrying"
	warnScoped  = "sees only this session — every session needs the admin grant"
	warnRefused = "tuios refused the office — retrying"

	// refreshEvery is the source's least time between two reads of the lists.
	refreshEvery = 250 * time.Millisecond
)

// fakeClock is the scene's clock in these tests: it moves only when told.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// office is a fake daemon whose list verbs answer from the rows a test sets.
type office struct {
	*tuiostest.Daemon
	clock *fakeClock

	mu     sync.Mutex
	agents []tuios.AgentRow
	names  map[string]string // custom_name by window id
	gate   chan struct{}     // while set, list-agents waits for it to close
}

func newOffice(t *testing.T, rows ...tuios.AgentRow) *office {
	t.Helper()
	o := &office{Daemon: tuiostest.Start(t), clock: &fakeClock{t: time.Unix(1_000_000, 0)}, names: map[string]string{}}
	o.setAgents(rows...)
	o.Handle("list-agents", o.listAgents)
	o.Handle("list-windows", o.listWindows)
	o.machines() // no machine linked, as tuios without a [hosts] table
	return o
}

func (o *office) setAgents(rows ...tuios.AgentRow) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.agents = slices.Clone(rows)
}

func (o *office) name(window, name string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.names[window] = name
}

// holdLists makes list-agents wait until the returned release is called, or the
// test ends.
func (o *office) holdLists(t *testing.T) func() {
	t.Helper()
	gate := make(chan struct{})
	o.mu.Lock()
	o.gate = gate
	o.mu.Unlock()
	var once sync.Once
	release := func() {
		once.Do(func() {
			o.mu.Lock()
			o.gate = nil
			o.mu.Unlock()
			close(gate)
		})
	}
	t.Cleanup(release)
	return release
}

func sessionParam(params json.RawMessage) string {
	var p map[string]any
	_ = json.Unmarshal(params, &p)
	s, _ := p["session"].(string)
	return s
}

func (o *office) listAgents(params json.RawMessage) (any, *tuios.Error) {
	o.mu.Lock()
	gate := o.gate
	o.mu.Unlock()
	if gate != nil {
		<-gate
	}
	session := sessionParam(params)
	o.mu.Lock()
	defer o.mu.Unlock()
	rows := []tuios.AgentRow{}
	for i := range o.agents {
		if session == "" || o.agents[i].Session == session {
			rows = append(rows, o.agents[i])
		}
	}
	return map[string]any{"agents": rows}, nil
}

func (o *office) listWindows(params json.RawMessage) (any, *tuios.Error) {
	session := sessionParam(params)
	o.mu.Lock()
	defer o.mu.Unlock()
	rows := []tuios.WindowRow{}
	for i := range o.agents {
		if r := &o.agents[i]; r.Session == session {
			rows = append(rows, tuios.WindowRow{WindowID: r.WindowID, CustomName: o.names[r.WindowID]})
		}
	}
	return map[string]any{"windows": rows}, nil
}

func (o *office) state(window, state string) {
	o.Emit(map[string]any{"seq": 8, "boot_id": "b1", "type": "agent-state", "session": "S1", "window": window, "state": state})
}

// entry sends an activity entry of a's.
func (o *office) entry(entry map[string]any) {
	o.Emit(map[string]any{"seq": 9, "boot_id": "b1", "type": "agent-activity", "session": "S1", "window": "a", "entry": entry})
}

// tool says that a starts the tool name.
func (o *office) tool(name string) {
	o.entry(map[string]any{"seq": 1, "at": 1, "kind": "tool", "tool": name, "target": "x.go"})
}

// requests is every request for verb so far.
func (o *office) requests(verb string) []tuiostest.Request {
	var out []tuiostest.Request
	for _, r := range o.Requests() {
		if r.Verb == verb {
			out = append(out, r)
		}
	}
	return out
}

func (o *office) count(verb string) int { return len(o.requests(verb)) }

func agentRow(session, window, state string) tuios.AgentRow {
	return tuios.AgentRow{
		Session: session, WindowID: window, State: state, HarnessID: "claude-code",
		Cwd: "/home/u/" + window, AgentStateAt: 5e17,
	}
}

// workingOn is a working row whose meta's now says what it runs.
func workingOn(session, window, now string) tuios.AgentRow {
	row := agentRow(session, window, "working")
	row.Meta = map[string]string{"now": now}
	return row
}

// startSource runs a source until the test ends, and fails the test if it does
// not stop then, or if it failed.
func startSource(t *testing.T, path, session string, clock *fakeClock) *tuios.Source {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	src := tuios.Start(ctx, &tuios.Config{Path: path, Session: session, Caps: [agent.MaxFloors]int{4}, Now: clock.Now})
	t.Cleanup(func() {
		cancel()
		select {
		case <-src.Done():
		case <-time.After(5 * time.Second):
			t.Error("the source did not stop")
		}
		select {
		case err := <-src.Failed():
			t.Errorf("the source failed: %v", err)
		default:
		}
	})
	return src
}

func (o *office) start(t *testing.T) *tuios.Source {
	t.Helper()
	return startSource(t, o.Path(), "", o.clock)
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func slotOf(src *tuios.Source, window string) *agent.Slot {
	return src.Scene().Agents[tuios.PaneID(window)]
}

func deskOf(src *tuios.Source, window string) *agent.FloorDesk {
	if sl := slotOf(src, window); sl != nil {
		return sl.Desk
	}
	return nil
}

func seated(src *tuios.Source, windows ...string) bool {
	for _, w := range windows {
		if deskOf(src, w) == nil {
			return false
		}
	}
	return true
}

func itemOf(src *tuios.Source, window string) (agent.Activity, bool) {
	sl := slotOf(src, window)
	if sl == nil {
		return agent.Activity{}, false
	}
	return sl.State, true
}

// aRuns reports whether a runs a tool of kind, shown as detail.
func aRuns(src *tuios.Source, kind agent.ToolKind, detail string) bool {
	act, ok := itemOf(src, "a")
	return ok && act.Kind == agent.ActivityRunning && act.Item != nil && act.Item.Kind == kind &&
		act.Item.Detail != nil && *act.Item.Detail == detail
}

func runsNoTool(src *tuios.Source, window string) bool {
	act, ok := itemOf(src, window)
	return ok && act.Kind == agent.ActivityRunning && act.Item == nil
}

func exiting(src *tuios.Source, window string) bool {
	sl := slotOf(src, window)
	return sl != nil && sl.ExitingAt != nil
}

// settle waits until no read of the lists is due: their count holds still for
// two refresh periods, and the next event's read is due at once.
func (o *office) settle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	n := o.count("list-agents")
	for {
		time.Sleep(2 * refreshEvery)
		m := o.count("list-agents")
		if m == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the lists are read on and on")
		}
		n = m
	}
}

// twoAgents is an office with a working and b idle in S1, and a source on it
// once both are seated and no read of the lists is due.
func twoAgents(t *testing.T) (*office, *tuios.Source) {
	t.Helper()
	o := newOffice(t, agentRow("S1", "a", "working"), agentRow("S1", "b", "idle"))
	src := o.start(t)
	waitUntil(t, "both agents are seated", func() bool { return seated(src, "a", "b") })
	o.settle(t)
	return o, src
}

// checkStartRequests checks that reqs start with list-agents of every session,
// list-windows of S1 and S2, and subscribe to every session.
func checkStartRequests(t *testing.T, reqs []tuiostest.Request) {
	t.Helper()
	if len(reqs) < 4 {
		t.Fatalf("requests = %+v", reqs)
	}
	if reqs[0].Verb != "list-agents" || string(reqs[0].Params) != `{"all_sessions":true}` {
		t.Errorf("first request = %s %s", reqs[0].Verb, reqs[0].Params)
	}
	sessions := make([]string, 0, 2)
	for _, r := range reqs[1:3] {
		if r.Verb != "list-windows" {
			t.Errorf("want list-windows, got %s %s", r.Verb, r.Params)
		}
		sessions = append(sessions, sessionParam(r.Params))
	}
	slices.Sort(sessions)
	if !slices.Equal(sessions, []string{"S1", "S2"}) {
		t.Errorf("list-windows sessions = %v", sessions)
	}
	if reqs[3].Verb != "subscribe" {
		t.Fatalf("fourth request = %s %s", reqs[3].Verb, reqs[3].Params)
	}
	var sub struct {
		Types   []string `json:"types"`
		Session *string  `json:"session"`
	}
	_ = json.Unmarshal(reqs[3].Params, &sub)
	want := []string{"agent-state", "agent-activity", "window-closed", "window-retitled", "session-closed", "host-changed"}
	if !slices.Equal(sub.Types, want) || sub.Session != nil {
		t.Errorf("subscribe %s, want exactly the types %v and no session", reqs[3].Params, want)
	}
}

func TestStartListsEverySession(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"), agentRow("S2", "b", "idle"))
	o.name("a", "api")
	src := o.start(t)
	waitUntil(t, "both agents are seated", func() bool { return seated(src, "a", "b") })

	desks := []agent.FloorDesk{*deskOf(src, "a"), *deskOf(src, "b")}
	if !slices.Contains(desks, agent.FloorDesk{Floor: 0, Index: 0}) || !slices.Contains(desks, agent.FloorDesk{Floor: 0, Index: 1}) {
		t.Errorf("desks = %+v, want desks 0 and 1 of floor 0", desks)
	}
	checkStartRequests(t, o.Requests())

	if got := slotOf(src, "a").Label; got != agent.Renamed("api") {
		t.Errorf("a's label = %+v", got)
	}
	if got := slotOf(src, "b").Label; got != agent.CwdDerived("cc·b") {
		t.Errorf("b's label = %+v", got)
	}
	pane, label, ok := src.PaneOf(tuios.PaneID("b"))
	if !ok || pane != (tuios.Pane{Session: "S2", Window: "b"}) || label != agent.CwdDerived("cc·b") {
		t.Errorf("PaneOf(b) = %+v %+v %v", pane, label, ok)
	}
	if _, _, ok := src.PaneOf(tuios.PaneID("zz")); ok {
		t.Error("PaneOf an unknown id should say so")
	}
	if w := src.Warning(); w != "" {
		t.Errorf("warning = %q", w)
	}
}

func TestARefusedListWindowsKeepsTheFolderLabel(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"), agentRow("S2", "b", "idle"))
	o.name("a", "api")
	o.name("b", "web")
	o.Handle("list-windows", func(params json.RawMessage) (any, *tuios.Error) {
		if sessionParam(params) == "S2" {
			return nil, &tuios.Error{Code: "session_not_found", Message: "S2"}
		}
		return o.listWindows(params)
	})
	src := o.start(t)
	waitUntil(t, "both agents are seated", func() bool { return seated(src, "a", "b") })
	if got := slotOf(src, "a").Label; got != agent.Renamed("api") {
		t.Errorf("a's label = %+v", got)
	}
	if got := slotOf(src, "b").Label; got != agent.CwdDerived("cc·b") {
		t.Errorf("b's label = %+v, want its folder", got)
	}
}

func TestAnEventReReadsTheLists(t *testing.T) {
	o, src := twoAgents(t)
	before := o.count("list-agents")
	o.setAgents(agentRow("S1", "a", "working"), agentRow("S1", "b", "needs_input"))
	sent := time.Now()
	o.state("b", "needs_input")
	waitUntil(t, "list-agents is called again", func() bool { return o.count("list-agents") > before })
	if took := time.Since(sent); took > 300*time.Millisecond {
		t.Errorf("the lists were read again after %v, want within 300ms", took)
	}
	waitUntil(t, "b needs the person", func() bool {
		act, ok := itemOf(src, "b")
		return ok && act.Kind == agent.ActivityRequiresAction
	})
	if n := o.count("list-agents"); n != before+1 {
		t.Errorf("list-agents called %d more times, want 1", n-before)
	}
}

func TestAStormReReadsAtMostEvery250ms(t *testing.T) {
	o, src := twoAgents(t)
	before := o.count("list-agents")
	names := []string{"Read", "Bash", "Grep"}
	start := time.Now()
	for i := range 199 {
		o.tool(names[i%len(names)])
		time.Sleep(time.Until(start.Add(time.Duration(i+1) * 500 * time.Microsecond)))
	}
	o.tool("Edit")
	waitUntil(t, "a runs the last tool", func() bool { return aRuns(src, agent.ToolEdit, "Edit") })
	time.Sleep(3 * 250 * time.Millisecond) // any re-read still due has run by now
	if n := o.count("list-agents") - before; n < 1 || n > 2 {
		t.Errorf("200 events in 100ms read the lists %d times, want 1 or 2", n)
	}
	if !aRuns(src, agent.ToolEdit, "Edit") {
		t.Errorf("a = %+v, want the last tool", slotOf(src, "a").State)
	}
}

func TestToolEntriesNameTheToolInFlight(t *testing.T) {
	o := newOffice(t, workingOn("S1", "a", "Bash: go test ./..."), agentRow("S1", "b", "idle"))
	src := o.start(t)
	waitUntil(t, "a runs Bash, from meta", func() bool { return aRuns(src, agent.ToolBash, "Bash") })
	o.settle(t) // no read is due that the hold would catch

	release := o.holdLists(t)
	o.tool("Edit")
	waitUntil(t, "a runs Edit while the lists are held", func() bool { return aRuns(src, agent.ToolEdit, "Edit") })
	release()

	// meta's now still says Bash: an entry that ends the tool clears Item all the same.
	for _, kind := range []string{"tool_done", "tool_failed", "turn_end", "prompt"} {
		o.tool("Edit")
		waitUntil(t, "a runs Edit before "+kind, func() bool { return aRuns(src, agent.ToolEdit, "Edit") })
		o.entry(map[string]any{"seq": 2, "at": 2, "kind": kind, "tool": "Edit"})
		waitUntil(t, kind+" clears a's tool", func() bool { return runsNoTool(src, "a") })
	}

	// The reads those entries asked for are over: only the next entry can show
	// the subagent.
	o.settle(t)
	a := workingOn("S1", "a", "Bash: go test ./...")
	a.SubagentList = []tuios.SubagentRow{{ID: "s1", Type: "Explore", State: "running"}}
	o.setAgents(a, agentRow("S1", "b", "idle"))
	o.entry(map[string]any{"seq": 3, "at": 3, "kind": "subagent_start", "text": "Explore"})
	sub := tuios.SubagentID("a", "s1")
	waitUntil(t, "subagent_start reads the lists", func() bool { return src.Scene().Agents[sub] != nil })

	a.SubagentList = []tuios.SubagentRow{{ID: "s1", Type: "Explore", State: "done"}}
	o.setAgents(a, agentRow("S1", "b", "idle"))
	o.entry(map[string]any{"seq": 4, "at": 4, "kind": "subagent_stop", "text": "Explore"})
	waitUntil(t, "subagent_stop reads the lists", func() bool {
		sl := src.Scene().Agents[sub]
		return sl != nil && sl.ExitingAt != nil
	})
}

func TestAGapReReads(t *testing.T) {
	o, src := twoAgents(t)
	before := o.count("list-agents")
	o.setAgents(agentRow("S1", "a", "working"), agentRow("S1", "b", "needs_input"))
	o.Emit(map[string]any{"type": "gap", "reason": "overflow", "dropped": 3, "boot_id": "b1"})
	waitUntil(t, "the gap reads the lists", func() bool {
		act, ok := itemOf(src, "b")
		return o.count("list-agents") > before && ok && act.Kind == agent.ActivityRequiresAction
	})
}

func TestTheDaemonGoingAwayKeepsTheSceneAndRetries(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"), agentRow("S1", "b", "idle"))
	// While away, a call's connection dies under it.
	var away atomic.Bool
	var cut atomic.Int32
	o.Handle("list-agents", func(params json.RawMessage) (any, *tuios.Error) {
		if away.Load() {
			cut.Add(1)
			o.Drop()
			return map[string]any{}, nil
		}
		return o.listAgents(params)
	})
	src := o.start(t)
	waitUntil(t, "both agents are seated", func() bool { return seated(src, "a", "b") })
	o.settle(t)

	away.Store(true)
	lists := o.count("list-agents")
	o.Drop()
	waitUntil(t, "the warning says tuios went away", func() bool { return src.Warning() == warnGone })
	waitUntil(t, "a try to reach tuios again", func() bool { return cut.Load() > 0 })
	if src.Warning() != warnGone {
		t.Errorf("warning = %q while tuios is away", src.Warning())
	}
	if !seated(src, "a", "b") || exiting(src, "a") || exiting(src, "b") {
		t.Errorf("the scene should keep both agents: %+v", src.Scene().Agents)
	}

	retried := o.count("subscribe")
	away.Store(false)
	waitUntil(t, "the warning clears", func() bool { return src.Warning() == "" })
	if o.count("subscribe") <= retried || o.count("list-agents") <= lists {
		t.Errorf("want a new subscribe and list-agents: %+v", o.Requests())
	}
	if !seated(src, "a", "b") {
		t.Errorf("after the reconnect: agents %+v", src.Scene().Agents)
	}
}

func TestRetriesBackOff(t *testing.T) {
	want := []time.Duration{
		250 * time.Millisecond, 500 * time.Millisecond, time.Second, 2 * time.Second,
		4 * time.Second, 5 * time.Second, 5 * time.Second,
	}
	for n, w := range want {
		if got := tuios.Backoff(n); got != w {
			t.Errorf("Backoff(%d) = %v, want %v", n, got, w)
		}
	}
	if got := tuios.Backoff(1000); got != 5*time.Second {
		t.Errorf("Backoff(1000) = %v", got)
	}
}

func TestANewBootRebuilds(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"), agentRow("S1", "b", "idle"))
	src := o.start(t)
	waitUntil(t, "both agents are seated", func() bool { return seated(src, "a", "b") })
	o.tool("Edit")
	waitUntil(t, "a runs Edit", func() bool { return aRuns(src, agent.ToolEdit, "Edit") })

	o.Handle("subscribe", func(json.RawMessage) (any, *tuios.Error) {
		return map[string]any{"seq": 1, "boot_id": "b2"}, nil
	})
	o.setAgents(agentRow("S1", "c", "idle"))
	o.Drop()
	waitUntil(t, "a and b walk out and c walks in", func() bool {
		return seated(src, "c") && exiting(src, "a") && exiting(src, "b") && !exiting(src, "c")
	})

	// After the walk-out a is back, working: only meta's now can name its tool.
	o.setAgents(workingOn("S1", "a", "Read: x.go"), agentRow("S1", "c", "idle"))
	o.clock.Add(5 * time.Second)
	o.state("a", "working")
	waitUntil(t, "a is back, its old tool forgotten", func() bool {
		return !exiting(src, "a") && aRuns(src, agent.ToolRead, "Read")
	})
}

func TestNoDaemonAtStart(t *testing.T) {
	dir, err := os.MkdirTemp("", "pxt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	src := startSource(t, filepath.Join(dir, "none.sock"), "", &fakeClock{t: time.Unix(1_000_000, 0)})
	waitUntil(t, "the warning says tuios is not running", func() bool { return src.Warning() == warnAbsent })
	if sc := src.Scene(); sc == nil || len(sc.Agents) != 0 {
		t.Errorf("scene = %+v, want an empty one", sc)
	}
	select {
	case err := <-src.Failed():
		t.Fatalf("failed: %v", err)
	default:
	}
}

func refuseAllSessions(o *office) {
	o.Handle("list-agents", func(params json.RawMessage) (any, *tuios.Error) {
		if strings.Contains(string(params), "all_sessions") {
			return nil, &tuios.Error{Code: "forbidden", Message: "needs the admin grant"}
		}
		return o.listAgents(params)
	})
}

func TestRefusedAllSessionsFallsBack(t *testing.T) {
	t.Run("own session", func(t *testing.T) {
		o := newOffice(t, agentRow("work", "a", "working"), agentRow("api", "b", "idle"))
		refuseAllSessions(o)
		src := startSource(t, o.Path(), "work", o.clock)
		waitUntil(t, "a is seated", func() bool { return seated(src, "a") })
		if src.Warning() != warnScoped {
			t.Errorf("warning = %q", src.Warning())
		}
		if slotOf(src, "b") != nil {
			t.Error("b is in another session")
		}
		reqs := o.Requests()
		want := []string{
			`list-agents {"all_sessions":true}`, `list-agents {"session":"work"}`, `list-windows {"session":"work"}`,
			`subscribe {"types":["agent-state","agent-activity","window-closed","window-retitled","session-closed",` +
				`"host-changed"],"session":"work"}`,
		}
		for i, w := range want {
			if i >= len(reqs) || reqs[i].Verb+" "+string(reqs[i].Params) != w {
				t.Fatalf("requests = %+v, want %v", reqs, want)
			}
		}

		// From then on: a re-read, and a reconnect, list this session alone.
		lists := o.count("list-agents")
		o.state("a", "idle")
		waitUntil(t, "the event reads the lists", func() bool { return o.count("list-agents") > lists })
		subscribes := o.count("subscribe")
		o.Drop()
		waitUntil(t, "the source subscribes again", func() bool { return o.count("subscribe") > subscribes })
		waitUntil(t, "the warning says this session again", func() bool { return src.Warning() == warnScoped })
		for _, r := range o.requests("list-agents")[1:] {
			if string(r.Params) != `{"session":"work"}` {
				t.Errorf("list-agents %s after the fallback", r.Params)
			}
		}
		for _, r := range o.requests("subscribe") {
			if sessionParam(r.Params) != "work" {
				t.Errorf("subscribe %s after the fallback", r.Params)
			}
		}
	})

	t.Run("no session", func(t *testing.T) {
		o := newOffice(t, agentRow("work", "a", "working"))
		refuseAllSessions(o)
		src := startSource(t, o.Path(), "", o.clock)
		waitUntil(t, "a second try at the full list", func() bool { return o.count("list-agents") >= 2 })
		for _, r := range o.requests("list-agents") {
			if string(r.Params) != `{"all_sessions":true}` {
				t.Errorf("list-agents %s without a session", r.Params)
			}
		}
		if n := o.count("subscribe"); n != 0 {
			t.Errorf("%d subscribes without a list", n)
		}
		if w := src.Warning(); w != warnRefused {
			t.Errorf("warning = %q, want %q", w, warnRefused)
		}
	})
}

func TestOnlyAForbiddenListScopesToTheOwnSession(t *testing.T) {
	o := newOffice(t, agentRow("work", "a", "working"))
	o.Handle("list-agents", func(params json.RawMessage) (any, *tuios.Error) {
		if strings.Contains(string(params), "all_sessions") {
			return nil, &tuios.Error{Code: "internal", Message: "busy"}
		}
		return o.listAgents(params)
	})
	src := startSource(t, o.Path(), "work", o.clock)
	waitUntil(t, "a second try at the full list", func() bool { return o.count("list-agents") >= 2 })
	for _, r := range o.requests("list-agents") {
		if string(r.Params) != `{"all_sessions":true}` {
			t.Errorf("list-agents %s after a non-forbidden error", r.Params)
		}
	}
	if w := src.Warning(); w == warnScoped {
		t.Errorf("warning = %q: scoped without a grant refusal", w)
	}
	if slotOf(src, "a") != nil {
		t.Error("a is seated from a list that failed")
	}
}

func TestARefusedSubscribeSaysSo(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"))
	o.Handle("subscribe", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "permission_denied", Message: "no events for you"}
	})
	src := o.start(t)
	waitUntil(t, "a second try at subscribing", func() bool { return o.count("subscribe") >= 2 })
	if w := src.Warning(); w != warnRefused {
		t.Errorf("warning = %q, want %q", w, warnRefused)
	}
}

func TestAChangeWhileSubscribingIsSeen(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"))
	// b turns up after the lists were read, before the stream opens: no event
	// will tell of it.
	var once sync.Once
	o.Handle("subscribe", func(json.RawMessage) (any, *tuios.Error) {
		once.Do(func() { o.setAgents(agentRow("S1", "a", "working"), agentRow("S1", "b", "idle")) })
		return map[string]any{"seq": 7, "boot_id": "b1"}, nil
	})
	src := o.start(t)
	waitUntil(t, "b is seen without an event", func() bool { return seated(src, "a", "b") })
}

func TestAFlappingStreamBacksOff(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"))
	o.start(t)
	var ups []time.Time
	for i := 1; i <= 4; i++ {
		waitUntil(t, "the source is up again", func() bool { return o.count("list-agents") >= i })
		ups = append(ups, time.Now())
		o.Drop()
	}
	t.Logf("gaps between connections: %v", gaps(ups))
	for i := 2; i < len(ups); i++ {
		last, gap := ups[i-1].Sub(ups[i-2]), ups[i].Sub(ups[i-1])
		if gap < last+refreshEvery/2 {
			t.Errorf("gaps between connections %v, want each longer than the last", gaps(ups))
			break
		}
	}
}

func gaps(times []time.Time) []time.Duration {
	out := make([]time.Duration, 0, len(times))
	for i := 1; i < len(times); i++ {
		out = append(out, times[i].Sub(times[i-1]).Round(time.Millisecond))
	}
	return out
}

func TestCapacitiesReseat(t *testing.T) {
	o := newOffice(t, agentRow("S1", "a", "working"))
	src := o.start(t)
	waitUntil(t, "a is seated", func() bool { return seated(src, "a") })
	o.clock.Add(time.Second)
	o.setAgents(agentRow("S1", "a", "working"), agentRow("S1", "b", "idle"))
	o.state("b", "idle")
	waitUntil(t, "b is seated", func() bool { return seated(src, "b") })

	src.SetCapacities(&[agent.MaxFloors]int{1})
	waitUntil(t, "b loses its desk", func() bool { return seated(src, "a") && !seated(src, "b") })
	if d := deskOf(src, "a"); *d != (agent.FloorDesk{}) {
		t.Errorf("a's desk = %+v", d)
	}
	if got := src.Scene().Caps; got != [agent.MaxFloors]int{1} {
		t.Errorf("caps = %v", got)
	}

	src.SetCapacities(&[agent.MaxFloors]int{3})
	waitUntil(t, "b is seated again", func() bool { return seated(src, "a", "b") })
	if a, b := deskOf(src, "a"), deskOf(src, "b"); *a != (agent.FloorDesk{}) || *b != (agent.FloorDesk{Index: 1}) {
		t.Errorf("desks a %+v b %+v, want the oldest first", a, b)
	}
}

func TestScenesAreSnapshots(t *testing.T) {
	o, src := twoAgents(t)
	before := src.Scene()
	kept := before.Clone()
	o.setAgents(agentRow("S1", "a", "idle"), agentRow("S1", "b", "working"))
	o.state("a", "idle")
	waitUntil(t, "the scene changes", func() bool { return !src.Scene().Equal(kept) })
	if !before.Equal(kept) {
		t.Error("a scene changed after it was returned")
	}
}

func TestAPanicFailsTheSource(t *testing.T) {
	t.Cleanup(tuios.SetMergeFunc(func(*agent.Scene, *tuios.Lists, map[agent.ID]*agent.ToolUse, time.Time) map[agent.ID]tuios.Pane {
		panic("test panic")
	}))
	o := newOffice(t, agentRow("S1", "a", "working"))
	src := o.start(t)
	select {
	case err := <-src.Failed():
		if !panics.Is(err) {
			t.Errorf("failed with %v, want a panic", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the panic was not told")
	}
	select {
	case <-src.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("a source that failed should end")
	}
}

func TestAToolEntryCarriesItsTarget(t *testing.T) {
	row := agentRow("S1", "a", "working")
	row.Meta = map[string]string{"now": "Bash: go test ./..."}
	o := newOffice(t, row)
	src := o.start(t)
	targetIs := func(want string) func() bool {
		return func() bool {
			act, ok := itemOf(src, "a")
			return ok && act.Item != nil && act.Item.Target != nil && *act.Item.Target == want
		}
	}
	waitUntil(t, "a's target from meta", targetIs("go test ./..."))
	o.tool("Edit")
	waitUntil(t, "a runs Edit on x.go", func() bool { return aRuns(src, agent.ToolEdit, "Edit") && targetIs("x.go")() })
	o.entry(map[string]any{"seq": 2, "at": 2, "kind": "tool", "tool": "Bash: ls", "target": ""})
	waitUntil(t, "a's target from the name", targetIs("ls"))
}
