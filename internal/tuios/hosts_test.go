package tuios_test

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/tuios"
)

// listing is a list-host-agents answer: this machine's entry, of o's rows, and
// then entries, as tuios lists its linked machines.
func (o *office) listing(entries ...map[string]any) func(json.RawMessage) (any, *tuios.Error) {
	return func(json.RawMessage) (any, *tuios.Error) {
		hosts := make([]any, 0, 1+len(entries))
		o.mu.Lock()
		hosts = append(hosts, map[string]any{"host": "local", "status": "up", "agents": slices.Clone(o.agents)})
		o.mu.Unlock()
		for _, e := range entries {
			hosts = append(hosts, e)
		}
		return map[string]any{"hosts": hosts}, nil
	}
}

// machines has list-host-agents answer the listing of entries.
func (o *office) machines(entries ...map[string]any) {
	o.Handle("list-host-agents", o.listing(entries...))
}

// hostChanged sends the event tuios publishes when what it knows of host moved.
func (o *office) hostChanged(host, status string) {
	o.Emit(map[string]any{"seq": 8, "boot_id": "b1", "type": "host-changed", "host": host, "status": status})
}

// remote is one linked machine's entry of list-host-agents.
func remote(host, status, events string, rows ...tuios.AgentRow) map[string]any {
	return map[string]any{"host": host, "status": status, "events": events, "agents": rows}
}

// failing is entry with the error of a machine that did not answer.
func failing(entry map[string]any, msg string) map[string]any {
	entry["error"] = msg
	return entry
}

// stale is entry marked as the rows of an earlier answer.
func stale(entry map[string]any) map[string]any {
	entry["stale"] = true
	return entry
}

func hostSlot(src *tuios.Source, host, window string) *agent.Slot {
	return src.Scene().Agents[tuios.HostPaneID(host, window)]
}

// staying reports whether the machine's window has a slot that is not exiting.
func staying(src *tuios.Source, host, window string) bool {
	sl := hostSlot(src, host, window)
	return sl != nil && sl.ExitingAt == nil
}

// linked is an office with w1 idle here and buildbox up and live with f1
// working, and a source on it once f1 is in.
func linked(t *testing.T) (*office, *tuios.Source) {
	t.Helper()
	o := newOffice(t, agentRow("work", "w1", "idle"))
	o.machines(remote("buildbox", "up", "live", agentRow("api", "f1", "working")))
	src := o.start(t)
	waitUntil(t, "f1 joins the office", func() bool { return staying(src, "buildbox", "f1") })
	return o, src
}

func TestAgentsOnALinkedMachineJoinTheOffice(t *testing.T) {
	_, src := linked(t)
	waitUntil(t, "w1 is seated", func() bool { return seated(src, "w1") })
	slot := hostSlot(src, "buildbox", "f1")
	if slot.State.Kind != agent.ActivityRunning || slot.Host != "buildbox" {
		t.Errorf("f1 = %+v, want running on buildbox", slot)
	}
	pane, _, ok := src.PaneOf(tuios.HostPaneID("buildbox", "f1"))
	if want := (tuios.Pane{Host: "buildbox", Session: "api", Window: "f1"}); !ok || pane != want {
		t.Errorf("PaneOf(f1) = %+v %v, want %+v", pane, ok, want)
	}
	if n := len(src.Scene().Agents); n != 2 {
		t.Errorf("%d slots, want w1 and f1 alone: %+v", n, src.Scene().Agents)
	}
}

func TestTheSameWindowOnTwoMachinesIsTwoAgents(t *testing.T) {
	o := newOffice(t, agentRow("work", "w1", "idle"))
	o.machines(
		remote("buildbox", "up", "live", agentRow("api", "w1", "working")),
		remote("vmbox", "up", "live", agentRow("api", "w1", "needs_input")),
	)
	src := o.start(t)
	want := map[agent.ID]tuios.Pane{
		tuios.PaneID("w1"):                 {Session: "work", Window: "w1"},
		tuios.HostPaneID("buildbox", "w1"): {Host: "buildbox", Session: "api", Window: "w1"},
		tuios.HostPaneID("vmbox", "w1"):    {Host: "vmbox", Session: "api", Window: "w1"},
	}
	waitUntil(t, "the three w1s are in", func() bool {
		sc := src.Scene()
		for id := range want {
			if sc.Agents[id] == nil {
				return false
			}
		}
		return true
	})
	if n := len(src.Scene().Agents); n != 3 {
		t.Errorf("%d slots, want 3: %+v", n, src.Scene().Agents)
	}
	for id, w := range want {
		if pane, _, ok := src.PaneOf(id); !ok || pane != w {
			t.Errorf("PaneOf(%v) = %+v %v, want %+v", id, pane, ok, w)
		}
	}
}

func TestAHostChangeRereadsTheMachines(t *testing.T) {
	o, src := linked(t)
	o.machines(remote("buildbox", "up", "live", agentRow("api", "f1", "working"), agentRow("api", "f2", "idle")))
	o.Emit(map[string]any{"seq": 8, "boot_id": "b1", "type": "host-changed", "host": "buildbox", "status": "up"})
	waitUntil(t, "f2 joins the office", func() bool { return staying(src, "buildbox", "f2") })
	if n := o.count("list-host-agents"); n != 2 {
		t.Errorf("list-host-agents called %d times, want 2", n)
	}
}

func TestAGapRereadsTheMachines(t *testing.T) {
	o, src := linked(t)
	o.machines(remote("buildbox", "up", "live", agentRow("api", "f1", "working"), agentRow("api", "f2", "idle")))
	o.Emit(map[string]any{"type": "gap", "reason": "overflow", "dropped": 3, "boot_id": "b1"})
	waitUntil(t, "f2 joins the office", func() bool { return staying(src, "buildbox", "f2") })
}

func TestAMachineWhoseLinkDropsWalksItsAgentsOut(t *testing.T) {
	o, src := linked(t)
	f1 := agentRow("api", "f1", "working")
	o.machines(stale(failing(remote("buildbox", "unreachable", "", f1), "ssh: connect to host buildbox port 22: Connection refused")))
	o.hostChanged("buildbox", "unreachable")
	waitUntil(t, "f1 walks out", func() bool {
		sl := hostSlot(src, "buildbox", "f1")
		return sl != nil && sl.ExitingAt != nil
	})

	o.clock.Add(agent.ExitGrace)
	o.machines(remote("buildbox", "up", "live", f1))
	o.hostChanged("buildbox", "up")
	waitUntil(t, "f1 walks back in", func() bool { return staying(src, "buildbox", "f1") })
}

func TestAListingHiccupKeepsAMachinesAgents(t *testing.T) {
	o, src := linked(t)
	for i, tc := range []struct {
		status string
		entry  map[string]any
	}{
		{"up", stale(failing(remote("buildbox", "up", "live"), "the host did not answer"))},
		{"reconnecting", failing(remote("buildbox", "reconnecting", ""), "the link dropped; dialing again")},
		{"connecting", remote("buildbox", "connecting", "")},
	} {
		// vmbox's row shows once this listing is taken.
		marker := []string{"m1", "m2", "m3"}[i]
		o.machines(tc.entry, remote("vmbox", "up", "live", agentRow("ops", marker, "idle")))
		o.hostChanged("buildbox", tc.status)
		waitUntil(t, "the "+tc.status+" listing is taken", func() bool { return staying(src, "vmbox", marker) })
		if !staying(src, "buildbox", "f1") {
			t.Errorf("%s: f1 = %+v, want it staying", tc.status, hostSlot(src, "buildbox", "f1"))
		}
	}
}

func TestALocalReadKeepsTheMachinesAgents(t *testing.T) {
	o, src := linked(t)
	o.setAgents(agentRow("work", "w1", "working"))
	o.state("w1", "working")
	waitUntil(t, "the local read shows w1 working", func() bool {
		act, ok := itemOf(src, "w1")
		return ok && act.Kind == agent.ActivityRunning
	})
	if !staying(src, "buildbox", "f1") {
		t.Errorf("f1 = %+v, want it staying", hostSlot(src, "buildbox", "f1"))
	}
}

func TestAPolledMachineIsReadAgain(t *testing.T) {
	t.Cleanup(tuios.SetHostPollEvery(50 * time.Millisecond))
	t.Run("polling", func(t *testing.T) {
		o := newOffice(t, agentRow("work", "w1", "idle"))
		o.machines(remote("buildbox", "up", "polling", agentRow("api", "f1", "working")))
		start := time.Now()
		o.start(t)
		for o.count("list-host-agents") < 3 {
			if time.Since(start) > time.Second {
				t.Fatalf("%d reads of the machines in 1s, want at least 3", o.count("list-host-agents"))
			}
			time.Sleep(2 * time.Millisecond)
		}
	})
	t.Run("live", func(t *testing.T) {
		o := newOffice(t, agentRow("work", "w1", "idle"))
		o.machines(remote("buildbox", "up", "live", agentRow("api", "f1", "working")))
		src := o.start(t)
		waitUntil(t, "f1 joins the office", func() bool { return staying(src, "buildbox", "f1") })
		time.Sleep(300 * time.Millisecond)
		if n := o.count("list-host-agents"); n != 1 {
			t.Errorf("%d reads of a live machine in 300ms, want 1", n)
		}
	})
	t.Run("nameless", func(t *testing.T) {
		o := newOffice(t, agentRow("work", "w1", "idle"))
		o.machines(
			remote("", "up", "polling", agentRow("api", "f1", "working")),
			remote("buildbox", "up", "live", agentRow("api", "f2", "idle")),
		)
		src := o.start(t)
		waitUntil(t, "f2 joins the office", func() bool { return staying(src, "buildbox", "f2") })
		time.Sleep(300 * time.Millisecond)
		if n := o.count("list-host-agents"); n != 1 {
			t.Errorf("%d reads in 300ms where only an entry with no host polls, want 1", n)
		}
	})
}

func TestAScopedSourceListsNoMachines(t *testing.T) {
	o := newOffice(t, agentRow("work", "a", "working"))
	refuseAllSessions(o)
	o.machines(remote("buildbox", "up", "polling", agentRow("api", "f1", "working")))
	src := startSource(t, o.Path(), "work", o.clock)
	waitUntil(t, "a is seated", func() bool { return seated(src, "a") })
	lists := o.count("list-agents")
	o.hostChanged("buildbox", "up")
	o.Emit(map[string]any{"type": "gap", "reason": "overflow", "dropped": 3, "boot_id": "b1"})
	waitUntil(t, "the events read the lists", func() bool { return o.count("list-agents") > lists })
	o.settle(t)
	if n := o.count("list-host-agents"); n != 0 {
		t.Errorf("a scoped source listed the machines %d times", n)
	}
}

// walkingOut reports whether the machine's window has a slot that is exiting.
func walkingOut(src *tuios.Source, host, window string) bool {
	sl := hostSlot(src, host, window)
	return sl != nil && sl.ExitingAt != nil
}

// A source that finds itself scoped while it runs, on a reconnect or on a read
// of the lists, forgets the machines it read before: their agents walk out.
func TestASourceScopedMidRunDropsTheMachines(t *testing.T) {
	for _, tc := range []struct {
		name string
		then func(o *office)
	}{
		{"on a reconnect", func(o *office) { o.Drop() }},
		{"on a read", func(o *office) { o.state("w1", "idle") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := newOffice(t, agentRow("work", "w1", "idle"))
			o.machines(remote("buildbox", "up", "live", agentRow("api", "f1", "working")))
			src := startSource(t, o.Path(), "work", o.clock)
			waitUntil(t, "f1 joins the office", func() bool { return staying(src, "buildbox", "f1") })
			refuseAllSessions(o)
			tc.then(o)
			waitUntil(t, "the source is scoped", func() bool { return src.Warning() == warnScoped })
			waitUntil(t, "f1 walks out", func() bool { return walkingOut(src, "buildbox", "f1") })
		})
	}
}

// A listing of the machines that lands once the source is scoped is dropped.
func TestAListingThatLandsOnceScopedIsDropped(t *testing.T) {
	o := newOffice(t, agentRow("work", "w1", "idle"))
	f1 := agentRow("api", "f1", "working")
	o.machines(remote("buildbox", "up", "live", f1))
	src := startSource(t, o.Path(), "work", o.clock)
	waitUntil(t, "f1 joins the office", func() bool { return staying(src, "buildbox", "f1") })

	gate := make(chan struct{})
	var open sync.Once
	openGate := func() { open.Do(func() { close(gate) }) }
	t.Cleanup(openGate)
	answer := o.listing(remote("buildbox", "up", "live", f1), remote("vmbox", "up", "live", agentRow("ops", "m1", "idle")))
	o.Handle("list-host-agents", func(params json.RawMessage) (any, *tuios.Error) {
		<-gate
		return answer(params)
	})
	o.hostChanged("buildbox", "up")
	waitUntil(t, "the machines are listed again", func() bool { return o.count("list-host-agents") == 2 })
	refuseAllSessions(o)
	o.state("w1", "idle")
	waitUntil(t, "f1 walks out", func() bool { return walkingOut(src, "buildbox", "f1") })

	openGate()
	time.Sleep(300 * time.Millisecond)
	if sl := hostSlot(src, "vmbox", "m1"); sl != nil {
		t.Errorf("the listing that landed once scoped shows m1: %+v", sl)
	}
	if staying(src, "buildbox", "f1") {
		t.Error("the listing that landed once scoped brought f1 back")
	}
}

// A host-changed event reads the machines alone: nothing of this machine's
// changed.
func TestAHostChangeReadsOnlyTheMachines(t *testing.T) {
	o, _ := linked(t)
	o.settle(t)
	lists, hosts := o.count("list-agents"), o.count("list-host-agents")
	o.hostChanged("buildbox", "up")
	waitUntil(t, "the machines are read", func() bool { return o.count("list-host-agents") == hosts+1 })
	time.Sleep(3 * refreshEvery)
	if n := o.count("list-agents") - lists; n != 0 {
		t.Errorf("a host-changed read this machine's lists %d times, want none", n)
	}
}

func TestASlowMachineHoldsUpNothing(t *testing.T) {
	o := newOffice(t, agentRow("work", "w1", "working"))
	asked := make(chan struct{})
	var once sync.Once
	o.Handle("list-host-agents", func(json.RawMessage) (any, *tuios.Error) {
		once.Do(func() { close(asked) })
		<-t.Context().Done()
		return map[string]any{"hosts": []any{}}, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	src := tuios.Start(ctx, &tuios.Config{Path: o.Path(), Caps: [agent.MaxFloors]int{4}, Now: o.clock.Now})
	select {
	case <-asked:
	case <-time.After(5 * time.Second):
		t.Fatal("the machines were never listed")
	}

	o.setAgents(agentRow("work", "w1", "idle"))
	o.state("w1", "idle")
	waitUntil(t, "w1 goes idle while a machine is slow", func() bool {
		act, ok := itemOf(src, "w1")
		return ok && act.Kind == agent.ActivityIdle
	})

	cancel()
	select {
	case <-src.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the source did not end within 2s of its context while a machine was slow")
	}
	select {
	case err := <-src.Failed():
		t.Errorf("the source failed: %v", err)
	default:
	}
}

func TestTriggersDuringAReadRunOneMoreRead(t *testing.T) {
	o := newOffice(t, agentRow("work", "w1", "working"))
	gate := make(chan struct{})
	answer := o.listing(remote("buildbox", "up", "live", agentRow("api", "f1", "working")))
	o.Handle("list-host-agents", func(params json.RawMessage) (any, *tuios.Error) {
		select {
		case <-gate:
		case <-t.Context().Done():
		}
		return answer(params)
	})
	src := o.start(t)
	waitUntil(t, "the machines are listed", func() bool { return o.count("list-host-agents") == 1 })
	for range 3 {
		o.hostChanged("buildbox", "up")
	}
	// The loop takes events in order: once it shows this tool, it took the three.
	o.Emit(map[string]any{
		"seq": 9, "boot_id": "b1", "type": "agent-activity", "session": "work", "window": "w1",
		"entry": map[string]any{"seq": 1, "at": 1, "kind": "tool", "tool": "Edit", "target": "x.go"},
	})
	waitUntil(t, "w1 runs Edit", func() bool {
		act, ok := itemOf(src, "w1")
		return ok && act.Item != nil && act.Item.Kind == agent.ToolEdit
	})
	if n := o.count("list-host-agents"); n != 1 {
		t.Errorf("%d listings at once, want 1", n)
	}

	close(gate)
	waitUntil(t, "f1 joins and one more listing runs", func() bool {
		return staying(src, "buildbox", "f1") && o.count("list-host-agents") == 2
	})
	time.Sleep(200 * time.Millisecond)
	if n := o.count("list-host-agents"); n != 2 {
		t.Errorf("list-host-agents called %d times, want 2: three triggers during a listing run one more", n)
	}
}

// captureLogs has slog's default logger write to the returned buffer until the
// test ends.
func captureLogs(t *testing.T) *lockedBuffer {
	t.Helper()
	logger, out, flags := slog.Default(), log.Writer(), log.Flags()
	var buf lockedBuffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() {
		slog.SetDefault(logger)
		log.SetOutput(out)
		log.SetFlags(flags)
	})
	return &buf
}

func TestAFailedListingKeepsTheRowsAndIsLoggedOnce(t *testing.T) {
	logs := captureLogs(t)
	o, src := linked(t)
	o.Handle("list-host-agents", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "internal", Message: "busy"}
	})
	for n := 2; n <= 3; n++ {
		o.hostChanged("buildbox", "up")
		waitUntil(t, "the machines are listed again", func() bool { return o.count("list-host-agents") >= n })
	}
	// vmbox's row shows once the failed listings are taken.
	o.machines(
		remote("buildbox", "up", "live", agentRow("api", "f1", "working")),
		remote("vmbox", "up", "live", agentRow("ops", "m1", "idle")),
	)
	o.hostChanged("vmbox", "up")
	waitUntil(t, "the next listing is taken", func() bool { return staying(src, "vmbox", "m1") })
	if !staying(src, "buildbox", "f1") {
		t.Errorf("f1 = %+v, want it staying through failed listings", hostSlot(src, "buildbox", "f1"))
	}
	got := logs.String()
	if n := strings.Count(got, "tuios could not list the other machines"); n != 1 || !strings.Contains(got, "code=internal") {
		t.Errorf("logged %d times, want once with code=internal:\n%s", n, got)
	}
}
