package tuios_test

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/tuios"
)

// jumpOffice is an office of the agents rows, whose focus verbs answer ok, and
// a source of session "work" on it, once the rows are seated.
func jumpOffice(t *testing.T, rows ...tuios.AgentRow) (*office, *tuios.Source) {
	t.Helper()
	o := newOffice(t, rows...)
	for _, v := range []string{"switch-session", "focus-window"} {
		o.Handle(v, func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	}
	src := startSource(t, o.Path(), "work", o.clock)
	waitUntil(t, "the agents are seated", func() bool {
		for i := range rows {
			if slotOf(src, rows[i].WindowID) == nil {
				return false
			}
		}
		return true
	})
	o.settle(t)
	return o, src
}

// jumps is the focus verbs sent so far, as "verb params".
func (o *office) jumps() []string {
	var out []string
	for _, r := range o.Requests() {
		if r.Verb == "switch-session" || r.Verb == "focus-window" {
			out = append(out, r.Verb+" "+string(r.Params))
		}
	}
	return out
}

func wantJumps(t *testing.T, o *office, want ...string) {
	t.Helper()
	waitUntil(t, "the verbs are sent", func() bool { return len(o.jumps()) >= len(want) })
	got := o.jumps()
	if len(got) != len(want) {
		t.Fatalf("sent %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("verb %d = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestGoSameSessionFocuses(t *testing.T) {
	o, src := jumpOffice(t, agentRow("work", "w1", "working"))
	src.Go(tuios.PaneID("w1"))
	wantJumps(t, o, `focus-window {"session":"work","window":"w1"}`)
}

func TestGoOtherSessionSwitchesFirst(t *testing.T) {
	o, src := jumpOffice(t, agentRow("api", "w2", "working"))
	src.Go(tuios.PaneID("w2"))
	wantJumps(t, o, `switch-session {"name":"api"}`, `focus-window {"session":"api","window":"w2"}`)
}

func TestGoSubagentGoesToItsParent(t *testing.T) {
	row := agentRow("work", "w1", "working")
	row.SubagentList = []tuios.SubagentRow{{ID: "s1", Type: "Explore", State: "running"}}
	o, src := jumpOffice(t, row)
	waitUntil(t, "the subagent is seated", func() bool { return src.Scene().Agents[tuios.SubagentID("w1", "s1")] != nil })
	src.Go(tuios.SubagentID("w1", "s1"))
	wantJumps(t, o, `focus-window {"session":"work","window":"w1"}`)
}

func TestGoUnknownSendsNothing(t *testing.T) {
	o, src := jumpOffice(t, agentRow("work", "w1", "working"))
	src.Go(tuios.PaneID("nobody"))
	time.Sleep(200 * time.Millisecond)
	if got := o.jumps(); len(got) != 0 {
		t.Errorf("sent %q", got)
	}
	if w := src.Warning(); w != "" {
		t.Errorf("warning = %q", w)
	}
}

// A leaver is drawn walking out, and may be clicked, but the source keeps no pane
// for it: Go sends nothing and tells of nothing.
func TestGoOnALeaverSendsNothing(t *testing.T) {
	o, src := jumpOffice(t, agentRow("work", "a", "working"), agentRow("work", "b", "idle"))
	o.setAgents(agentRow("work", "a", "working"))
	o.Emit(map[string]any{"type": "gap", "reason": "overflow", "dropped": 1, "boot_id": "b1"})
	waitUntil(t, "b walks out", func() bool { return exiting(src, "b") })
	src.Go(tuios.PaneID("b"))
	time.Sleep(200 * time.Millisecond)
	if got := o.jumps(); len(got) != 0 {
		t.Errorf("sent %q", got)
	}
	if w := src.Warning(); w != "" {
		t.Errorf("warning = %q", w)
	}
}

func TestARefusalIsANotice(t *testing.T) {
	row := agentRow("work", "w1", "working")
	row.Cwd = "/home/u/api"
	o, src := jumpOffice(t, row)
	o.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "window_not_found", Message: "gone\x1b[2J"}
	})
	src.Go(tuios.PaneID("w1"))
	const want = "couldn't go to cc·api: gone[2J"
	waitUntil(t, "the notice", func() bool { return src.Warning() == want })
	o.clock.Add(3900 * time.Millisecond)
	if w := src.Warning(); w != want {
		t.Errorf("before it expires: %q", w)
	}
	o.clock.Add(200 * time.Millisecond)
	if w := src.Warning(); w != "" {
		t.Errorf("after it expires: %q", w)
	}
}

func TestASuccessfulJumpClearsTheNotice(t *testing.T) {
	o, src := jumpOffice(t, agentRow("work", "w1", "working"))
	o.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "window_not_found", Message: "gone"}
	})
	src.Go(tuios.PaneID("w1"))
	waitUntil(t, "the notice", func() bool { return src.Warning() != "" })
	// The jump ended: a Go is taken again once its goroutine has cleared the flag.
	o.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	waitUntil(t, "a jump that works clears it", func() bool {
		src.Go(tuios.PaneID("w1"))
		return src.Warning() == ""
	})
	o.clock.Add(time.Second)
	if w := src.Warning(); w != "" {
		t.Errorf("the notice came back: %q", w)
	}
}

func TestOneJumpAtATime(t *testing.T) {
	o, src := jumpOffice(t, agentRow("work", "w1", "working"))
	gate := make(chan struct{})
	var open sync.Once
	openGate := func() { open.Do(func() { close(gate) }) }
	// Registered after the daemon's cleanup, so it runs before it: a handler
	// still blocked on the gate must not hold the daemon's Close.
	t.Cleanup(openGate)
	entered := make(chan struct{}, 4)
	var running, most atomic.Int32
	o.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) {
		n := running.Add(1)
		defer running.Add(-1)
		for {
			m := most.Load()
			if n <= m || most.CompareAndSwap(m, n) {
				break
			}
		}
		select {
		case entered <- struct{}{}:
		default:
		}
		<-gate
		return map[string]any{}, nil
	})
	src.Go(tuios.PaneID("w1"))
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the first jump never sent")
	}
	src.Go(tuios.PaneID("w1"))
	time.Sleep(100 * time.Millisecond)
	if n := o.count("focus-window"); n != 1 {
		t.Errorf("the second Go sent a request while the first ran: %d focus-window", n)
	}
	openGate()
	// Once the first ends, a jump is taken again.
	waitUntil(t, "a second jump is taken", func() bool {
		src.Go(tuios.PaneID("w1"))
		return o.count("focus-window") >= 2
	})
	if m := most.Load(); m != 1 {
		t.Errorf("%d focus-window handlers ran at once, want 1", m)
	}
}

func TestAJumpEndsWithTheSource(t *testing.T) {
	o := newOffice(t, agentRow("work", "w1", "working"))
	o.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) {
		time.Sleep(1500 * time.Millisecond)
		return map[string]any{}, nil
	})
	ctx, cancel := ctxFor(t)
	src := tuios.Start(ctx, &tuios.Config{Path: o.Path(), Session: "work", Caps: [agent.MaxFloors]int{4}, Now: o.clock.Now})
	waitUntil(t, "seated", func() bool { return seated(src, "w1") })
	src.Go(tuios.PaneID("w1"))
	waitUntil(t, "the verb arrives", func() bool { return o.count("focus-window") == 1 })
	cancel()
	select {
	case <-src.Done():
	case <-time.After(time.Second):
		t.Fatal("Done waited for the jump")
	}
	if w := src.Warning(); w != "" && w[:7] == "couldn'" {
		t.Errorf("a notice after the end: %q", w)
	}
	src.Go(tuios.PaneID("w1"))
}

func ctxFor(*testing.T) (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

// remoteOffice is an office with the agent w9 of session api placed on the
// machine buildbox, whose focus-window answers ok, and a source of session
// "work" that has seated it.
func remoteOffice(t *testing.T) (*office, *tuios.Source) {
	t.Helper()
	return remoteOfficeUp(t, true)
}

// placeOnBuildbox has the sources started from now on seat w9 as a pane of
// session api on the machine buildbox.
func placeOnBuildbox(t *testing.T) {
	t.Helper()
	t.Cleanup(tuios.SetMergeFunc(func(
		s *agent.Scene, l *tuios.Lists, tools map[agent.ID]*agent.ToolUse, now time.Time,
	) map[agent.ID]tuios.Pane {
		panes := tuios.Merge(s, l, tools, now)
		panes[tuios.PaneID("w9")] = tuios.Pane{Host: "buildbox", Session: "api", Window: "w9"}
		return panes
	}))
}

// remoteOfficeUp is remoteOffice, with buildbox up or not.
func remoteOfficeUp(t *testing.T, up bool) (*office, *tuios.Source) {
	t.Helper()
	placeOnBuildbox(t)
	o := newOffice(t, agentRow("api", "w9", "working"))
	o.Handle("switch-session", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	if up {
		o.HandleOn("buildbox", "focus-window", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	}
	src := startSource(t, o.Path(), "work", o.clock)
	waitUntil(t, "w9 is seated", func() bool { return slotOf(src, "w9") != nil })
	o.settle(t)
	return o, src
}

// sent is the requests for the verbs, as "host|verb params".
func (o *office) sent(verbs ...string) []string {
	var out []string
	for _, r := range o.Requests() {
		if slices.Contains(verbs, r.Verb) {
			out = append(out, r.Host+"|"+r.Verb+" "+string(r.Params))
		}
	}
	return out
}

var remoteVerbs = []string{"open-host-connection", "focus-window", "switch-session"}

func labelOf(t *testing.T, src *tuios.Source, id string) string {
	t.Helper()
	_, label, ok := src.PaneOf(tuios.PaneID(id))
	if !ok {
		t.Fatalf("no pane for %s", id)
	}
	return label.Text
}

func TestGoRemoteFocusesThereThenSwitches(t *testing.T) {
	o, src := remoteOffice(t)
	src.Go(tuios.PaneID("w9"))
	want := []string{
		`|open-host-connection {"host":"buildbox"}`,
		`buildbox|focus-window {"session":"api","window":"w9"}`,
		`|switch-session {"host":"buildbox","name":"api"}`,
	}
	waitUntil(t, "the verbs are sent", func() bool { return len(o.sent(remoteVerbs...)) >= len(want) })
	if got := o.sent(remoteVerbs...); !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
	time.Sleep(100 * time.Millisecond)
	if w := src.Warning(); w != "" {
		t.Errorf("warning = %q", w)
	}
}

func TestGoRemoteToAMachineThatIsDownSaysSo(t *testing.T) {
	o, src := remoteOfficeUp(t, false)
	src.Go(tuios.PaneID("w9"))
	want := "couldn't go to " + labelOf(t, src, "w9") + ": host buildbox is not up"
	waitUntil(t, "the notice", func() bool { return src.Warning() == want })
	o.clock.Add(3900 * time.Millisecond)
	if w := src.Warning(); w != want {
		t.Errorf("before it expires: %q", w)
	}
	o.clock.Add(200 * time.Millisecond)
	if w := src.Warning(); w != "" {
		t.Errorf("after it expires: %q", w)
	}
	if got := o.sent("switch-session"); len(got) != 0 {
		t.Errorf("switch-session sent: %q", got)
	}
}

func TestGoRemoteWhoseFocusIsRefusedSaysSo(t *testing.T) {
	o, src := remoteOffice(t)
	const msg = "buildbox does not allow write from here"
	o.HandleOn("buildbox", "focus-window", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "forbidden", Message: msg}
	})
	src.Go(tuios.PaneID("w9"))
	want := "couldn't go to " + labelOf(t, src, "w9") + ": " + msg
	waitUntil(t, "the notice", func() bool { return src.Warning() == want })
	if got := o.sent("switch-session"); len(got) != 0 {
		t.Errorf("switch-session sent after a refused focus: %q", got)
	}
}

func TestGoRemoteWaitsForASlowSwitch(t *testing.T) {
	o, src := remoteOffice(t)
	o.Handle("switch-session", func(json.RawMessage) (any, *tuios.Error) {
		time.Sleep(2500 * time.Millisecond) // past callWait
		return map[string]any{}, nil
	})
	src.Go(tuios.PaneID("w9"))
	waitUntil(t, "the switch arrives", func() bool { return o.count("switch-session") == 1 })
	// The jump is over once a Go is taken again.
	waitUntil(t, "a second jump is taken", func() bool {
		src.Go(tuios.PaneID("w9"))
		return o.count("open-host-connection") >= 2
	})
	if w := src.Warning(); w != "" {
		t.Errorf("a slow switch is a notice: %q", w)
	}
}

func TestTheSourceEndsWhileAJumpWaitsOnAMachine(t *testing.T) {
	placeOnBuildbox(t)
	o := newOffice(t, agentRow("api", "w9", "working"))
	gate := make(chan struct{})
	var open sync.Once
	t.Cleanup(func() { open.Do(func() { close(gate) }) })
	o.HandleOn("buildbox", "focus-window", func(json.RawMessage) (any, *tuios.Error) {
		<-gate
		return map[string]any{}, nil
	})
	ctx, cancel := ctxFor(t)
	src := tuios.Start(ctx, &tuios.Config{Path: o.Path(), Session: "work", Caps: [agent.MaxFloors]int{4}, Now: o.clock.Now})
	waitUntil(t, "seated", func() bool { return seated(src, "w9") })
	src.Go(tuios.PaneID("w9"))
	waitUntil(t, "the focus arrives", func() bool { return len(o.sent("focus-window")) == 1 })
	cancel()
	select {
	case <-src.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("Done waited for the jump")
	}
}
