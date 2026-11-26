package tuios

import (
	"strings"
	"testing"
	"time"

	"tuios-office/internal/agent"
)

func reason(a agent.Activity) string {
	if a.Reason == nil {
		return "<nil>"
	}
	return *a.Reason
}

func TestActivityOf(t *testing.T) {
	tool := ToolOf("Bash: ls")
	for _, c := range []struct {
		name, state, msg, blocked string
		tool                      *agent.ToolUse
		kind                      agent.ActivityKind
		reason                    string
		item                      bool
	}{
		{"working", "working", "", "", tool, agent.ActivityRunning, "<nil>", true},
		{"working no tool", "working", "", "", nil, agent.ActivityRunning, "<nil>", false},
		{"approval", "needs_input", "Allow Bash?", "approval", nil, agent.ActivityRequiresAction, "approval: Allow Bash?", false},
		{"message only", "needs_input", "Allow?", "", nil, agent.ActivityRequiresAction, "Allow?", false},
		{"no reason", "needs_input", "", "", nil, agent.ActivityRequiresAction, "<nil>", false},
		{"errored", "errored", "stopped on overloaded", "", nil, agent.ActivityRequiresAction, "errored: stopped on overloaded", false},
		{"errored bare", "errored", "", "", nil, agent.ActivityRequiresAction, "errored", false},
		{"idle", "idle", "", "", nil, agent.ActivityIdle, "<nil>", false},
		{"done", "done", "", "", nil, agent.ActivityIdle, "<nil>", false},
		{"unknown", "unknown", "", "", nil, agent.ActivityIdle, "<nil>", false},
		{"limit", "limit_reached", "", "", nil, agent.ActivityIdle, "<nil>", false},
	} {
		got := ActivityOf(c.state, c.msg, c.blocked, c.tool)
		if got.Kind != c.kind || reason(got) != c.reason || (got.Item != nil) != c.item {
			t.Errorf("%s: got kind %v reason %s item %v", c.name, got.Kind, reason(got), got.Item)
		}
	}
	if got := ActivityOf("needs_input", "a\x1b[31mb", "", nil); reason(got) != "a[31mb" {
		t.Errorf("reason not display-safe: %q", reason(got))
	}
}

func TestToolOf(t *testing.T) {
	for _, c := range []struct {
		in, detail string
		kind       agent.ToolKind
	}{
		{"Bash: go test ./...", "Bash", agent.ToolBash},
		{"Agent", "Delegating", agent.ToolTask},
		{"Edit", "Edit", agent.ToolEdit},
	} {
		got := ToolOf(c.in)
		if got == nil || *got.Detail != c.detail || got.Kind != c.kind {
			t.Errorf("ToolOf(%q) = %+v", c.in, got)
		}
	}
	if ToolOf("") != nil || ToolOf(" : x") != nil {
		t.Error("empty head should give nil")
	}
}

var t0 = time.Unix(1000, 0)

func scene() *agent.Scene { return agent.UniformScene(4) }

func row(win, state string, at int64) AgentRow {
	return AgentRow{Session: "S", WindowID: win, State: state, HarnessID: "claude-code", Cwd: "/home/u/proj", AgentStateAt: at}
}

func TestMergeAddsUpdatesAndExits(t *testing.T) {
	s := scene()
	a, b := row("a", "working", 5e9), row("b", "idle", 6e9)
	panes := Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0)
	sa, sb := s.Agents[PaneID("a")], s.Agents[PaneID("b")]
	if sa == nil || sb == nil || sa.Source != "claude-code" || !sa.CreatedAt.Equal(t0) ||
		!sa.StateStartedAt.Equal(time.Unix(0, 5e9)) {
		t.Fatalf("added: %+v %+v", sa, sb)
	}
	if panes[PaneID("a")] != (Pane{"S", "a"}) || len(panes) != 2 {
		t.Errorf("panes %v", panes)
	}
	desk := agent.FloorDesk{Floor: 1, Index: 2}
	sa.Desk = &desk

	a2 := a
	a2.Meta = map[string]string{"now": "Read: x"}
	a2.AgentStateAt = 9e9
	Merge(s, &Lists{Agents: []AgentRow{a2, b}}, nil, t0.Add(time.Second))
	if !sa.StateStartedAt.Equal(time.Unix(0, 5e9)) || *sa.State.Item.Detail != "Read" {
		t.Errorf("same kind: %+v", sa)
	}
	a3 := a2
	a3.State, a3.AgentStateAt = "idle", 12e9
	Merge(s, &Lists{Agents: []AgentRow{a3, b}}, nil, t0.Add(2*time.Second))
	if !sa.StateStartedAt.Equal(time.Unix(0, 12e9)) || sa.State.Kind != agent.ActivityIdle {
		t.Errorf("idle: %+v", sa)
	}
	if sa.Desk == nil || *sa.Desk != desk {
		t.Error("Merge touched the desk")
	}
}

func TestMergeExits(t *testing.T) {
	s := scene()
	a3, b := row("a", "idle", 1), row("b", "idle", 2)
	Merge(s, &Lists{Agents: []AgentRow{a3, b}}, nil, t0)
	sb := s.Agents[PaneID("b")]
	t3 := t0.Add(3 * time.Second)
	panes := Merge(s, &Lists{Agents: []AgentRow{a3}}, nil, t3)
	if sb.ExitingAt == nil || !sb.ExitingAt.Equal(t3) || len(panes) != 1 {
		t.Fatalf("b leaving: %+v %v", sb.ExitingAt, panes)
	}
	// none also leaves, and the first ExitingAt stays.
	bn := row("b", "none", 0)
	Merge(s, &Lists{Agents: []AgentRow{a3, bn}}, nil, t3.Add(time.Second))
	if !sb.ExitingAt.Equal(t3) {
		t.Error("ExitingAt was reset")
	}
	Merge(s, &Lists{Agents: []AgentRow{a3}}, nil, t3.Add(agent.ExitGrace))
	if s.Agents[PaneID("b")] != nil || s.Agents[PaneID("a")] == nil {
		t.Error("b should be deleted after the grace")
	}
	// A pane first seen at none is never added.
	Merge(s, &Lists{Agents: []AgentRow{a3, row("c", "none", 0)}}, nil, t3.Add(time.Minute))
	if s.Agents[PaneID("c")] != nil {
		t.Error("none row added")
	}
}

func TestMergeLabelsByPaneNameFirst(t *testing.T) {
	s := scene()
	a := row("a", "idle", 0)
	merge := func(name string) agent.Label {
		Merge(s, &Lists{Agents: []AgentRow{a}, Windows: map[string]WindowRow{"a": {WindowID: "a", CustomName: name}}}, nil, t0)
		return s.Agents[PaneID("a")].Label
	}
	if got := merge("fix login"); got != agent.Renamed("fix login") {
		t.Errorf("renamed: %+v", got)
	}
	if got := merge(""); got != agent.DeriveLabel("claude-code", "/home/u/proj") {
		t.Errorf("derived: %+v", got)
	}
	if got := merge("x\x1b[1my\x07"); got != agent.Renamed("x[1my") {
		t.Errorf("unsafe: %+v", got)
	}
	if got := merge("  \t "); got != agent.DeriveLabel("claude-code", "/home/u/proj") {
		t.Errorf("blank: %+v", got)
	}
}

func TestMergeMakesSubagents(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = []SubagentRow{
		{ID: "s1", Type: "Explore", State: "running", Now: "Grep: foo"},
		{ID: "s2", State: "done"},
		{ID: "s3", State: "running"},
	}
	panes := Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	s1 := s.Agents[SubagentID("a", "s1")]
	if s1 == nil || s1.ParentID == nil || *s1.ParentID != PaneID("a") || s1.State.Kind != agent.ActivityRunning ||
		s1.State.Item.Kind != agent.ToolSearch || s1.Label.Text != agent.JoinLabel("cc", "Explore") {
		t.Fatalf("s1: %+v", s1)
	}
	if s.Agents[SubagentID("a", "s2")] != nil {
		t.Error("a subagent first seen done must not be created")
	}
	if s3 := s.Agents[SubagentID("a", "s3")]; s3 == nil || s3.Label.Text != "cc" {
		t.Errorf("s3: %+v", s3)
	}
	if panes[SubagentID("a", "s1")] != (Pane{"S", "a"}) {
		t.Errorf("panes %v", panes)
	}
}

func TestMergeSubagentTurnsTerminal(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = []SubagentRow{{ID: "s1", State: "running"}, {ID: "s3", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	a.SubagentList = []SubagentRow{{ID: "s1", State: "running"}, {ID: "s3", State: "done"}}
	t1 := t0.Add(time.Second)
	panes := Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t1)
	s3 := s.Agents[SubagentID("a", "s3")]
	if s3 == nil || s3.ExitingAt == nil || !s3.ExitingAt.Equal(t1) {
		t.Fatalf("s3 not exiting: %+v", s3)
	}
	if _, ok := panes[SubagentID("a", "s3")]; ok {
		t.Error("exiting subagent in panes")
	}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t1.Add(time.Second))
	if !s3.ExitingAt.Equal(t1) {
		t.Error("ExitingAt was reset")
	}
	// The parent going away takes its subagents with it.
	Merge(s, &Lists{}, nil, t1.Add(2*time.Second))
	if s.Agents[SubagentID("a", "s1")].ExitingAt == nil {
		t.Error("s1 should be leaving")
	}
}

func TestMergeUsesMetaNowBeforeAnyTool(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.Meta = map[string]string{"now": "Read: x.go"}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	if got := s.Agents[PaneID("a")].State.Item; got == nil || got.Kind != agent.ToolRead {
		t.Errorf("meta: %+v", got)
	}
	Merge(s, &Lists{Agents: []AgentRow{a}}, map[agent.ID]*agent.ToolUse{PaneID("a"): ToolOf("Bash: ls")}, t0)
	if got := s.Agents[PaneID("a")].State.Item; got == nil || got.Kind != agent.ToolBash {
		t.Errorf("tools should win: %+v", got)
	}
	// tuios keeps meta's now after a tool_done: a nil entry says no tool is in flight.
	Merge(s, &Lists{Agents: []AgentRow{a}}, map[agent.ID]*agent.ToolUse{PaneID("a"): nil}, t0)
	if got := s.Agents[PaneID("a")].State; got.Kind != agent.ActivityRunning || got.Item != nil {
		t.Errorf("a nil entry should win too: %+v", got)
	}
}

func TestAnUnsafeHarnessIDNeverReachesALabelRaw(t *testing.T) {
	long := strings.Repeat("h", 60)
	for _, c := range []struct{ name, harness, prefix string }{
		{"escape", "ev\x1b[2Jil", "ev[2Jil"},
		{"long", long, strings.Repeat("h", agent.MaxPrefixChars) + "…"},
	} {
		s := scene()
		a := row("a", "working", 0)
		a.HarnessID = c.harness
		a.SubagentList = []SubagentRow{{ID: "s1", Type: "Explore", State: "running"}}
		Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
		if got, want := s.Agents[PaneID("a")].Label, agent.DeriveLabel(c.harness, "/home/u/proj"); got != want {
			t.Errorf("%s: pane label %+v, want %+v", c.name, got, want)
		}
		if got := s.Agents[PaneID("a")].Label.Text; !strings.HasPrefix(got, c.prefix) {
			t.Errorf("%s: pane label %q lacks prefix %q", c.name, got, c.prefix)
		}
		if got, want := s.Agents[SubagentID("a", "s1")].Label.Text, agent.JoinLabel(c.prefix, "Explore"); got != want {
			t.Errorf("%s: subagent label %q, want %q", c.name, got, want)
		}
	}
}
