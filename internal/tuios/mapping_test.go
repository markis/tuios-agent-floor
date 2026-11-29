package tuios

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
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
		{"blank message", "needs_input", "  \t", "", nil, agent.ActivityRequiresAction, "<nil>", false},
		{"escape message", "needs_input", "\x1b", "", nil, agent.ActivityRequiresAction, "<nil>", false},
		{"blank message after approval", "needs_input", " ", "approval", nil, agent.ActivityRequiresAction, "approval", false},
		{"errored blank message", "errored", "\n", "", nil, agent.ActivityRequiresAction, "errored", false},
		{"errored multiline", "errored", "allow\nthis", "", nil, agent.ActivityRequiresAction, "errored: allow this", false},
		{"multiline message", "needs_input", "allow\nthis", "", nil, agent.ActivityRequiresAction, "allow this", false},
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

func target(t *agent.ToolUse) string {
	if t == nil || t.Target == nil {
		return "<nil>"
	}
	return *t.Target
}

func TestToolOf(t *testing.T) {
	for _, c := range []struct {
		in, detail, target string
		kind               agent.ToolKind
	}{
		{"Bash: go test ./...", "Bash", "go test ./...", agent.ToolBash},
		{"Agent", "Delegating", "<nil>", agent.ToolTask},
		{"Edit", "Edit", "<nil>", agent.ToolEdit},
		{"Read:   ", "Read", "<nil>", agent.ToolRead},
		{"Bash: a\tb\x1b[2J", "Bash", "a b[2J", agent.ToolBash},
	} {
		got := ToolOf(c.in)
		if got == nil || *got.Detail != c.detail || got.Kind != c.kind || target(got) != c.target {
			t.Errorf("ToolOf(%q) = %+v, target %s", c.in, got, target(got))
		}
	}
	if ToolOf("") != nil || ToolOf(" : x") != nil {
		t.Error("empty head should give nil")
	}
}

func TestToolAt(t *testing.T) {
	for _, c := range []struct {
		tool, target, detail, want string
		kind                       agent.ToolKind
	}{
		{"Bash", "go test ./...", "Bash", "go test ./...", agent.ToolBash},
		{"Bash: ls", "", "Bash", "ls", agent.ToolBash},
		{"Read", " \n ", "Read", "<nil>", agent.ToolRead},
		{"Edit", "a\u202eb", "Edit", "ab", agent.ToolEdit},
	} {
		got := ToolAt(c.tool, c.target)
		if got == nil || *got.Detail != c.detail || got.Kind != c.kind || target(got) != c.want {
			t.Errorf("ToolAt(%q, %q) = %+v, target %s", c.tool, c.target, got, target(got))
		}
	}
	if ToolAt("", "x.go") != nil {
		t.Error("an empty tool should give nil")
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
	if panes[PaneID("a")] != (Pane{Session: "S", Window: "a"}) || len(panes) != 2 {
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
	if panes[SubagentID("a", "s1")] != (Pane{Session: "S", Window: "a"}) {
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

func TestMergeCarriesThePanesFacts(t *testing.T) {
	s := scene()
	pct := 61
	a := row("a", "working", 5e17)
	a.Meta = map[string]string{"prompt": "fix the flaky test", "model": "opus", "cost": "$1.20"}
	a.Context = &ContextRow{Tokens: 612000, Window: 1000000, Percent: &pct}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	slot := s.Agents[PaneID("a")]
	if slot.Prompt == nil || *slot.Prompt != "fix the flaky test" || slot.Model == nil || *slot.Model != "opus" ||
		slot.Cost == nil || *slot.Cost != "$1.20" {
		t.Fatalf("facts: %+v", slot)
	}
	want := agent.ContextUse{Tokens: 612000, Window: 1000000, Percent: &pct}
	if slot.Context == nil || !slot.Context.Equal(want) {
		t.Fatalf("context: %+v", slot.Context)
	}
	if slot.Context.Percent == &pct {
		t.Error("the slot shares the row's percent")
	}
	a.Meta = map[string]string{"prompt": "next"}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	if *slot.Prompt != "next" {
		t.Errorf("prompt %q", *slot.Prompt)
	}
	a.Meta, a.Context = nil, nil
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	if slot.Prompt != nil || slot.Model != nil || slot.Cost != nil || slot.Context != nil {
		t.Errorf("not cleared: %+v", slot)
	}
}

func TestMergeRefreshesTheFolder(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = []SubagentRow{{ID: "s1", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	a.Cwd = "/b"
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	for _, id := range []agent.ID{PaneID("a"), SubagentID("a", "s1")} {
		if got := s.Agents[id].Cwd; got != "/b" {
			t.Errorf("%v cwd %q", id, got)
		}
	}
}

func docsSubagents() []SubagentRow {
	return []SubagentRow{
		{
			ID: "ab34da07d2d63ee3c", Type: "general-purpose", Description: "Research tmux", State: "running",
			StartedAt: 1791610152040873000, Now: "Bash: go test ./...", Tools: 3,
		},
		{
			ID: "aa84fb4f695c1ee02", Type: "general-purpose", Description: "Audit the rail", State: "done",
			StartedAt: 1791610152338010000, EndedAt: 1791610156228274000, Last: "Bash: go vet ./...", Tools: 2,
			Result: "The rail is fine.",
		},
	}
}

func TestMergeKeepsTheSubagentList(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = docsSubagents()
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	ended := time.Unix(0, 1791610156228274000)
	want := []agent.Subagent{
		{
			ID: "ab34da07d2d63ee3c", Type: "general-purpose", Description: "Research tmux", State: agent.SubagentRunning,
			Now: "Bash: go test ./...", Tools: 3, StartedAt: time.Unix(0, 1791610152040873000),
		},
		{
			ID: "aa84fb4f695c1ee02", Type: "general-purpose", Description: "Audit the rail", State: agent.SubagentDone,
			Last: "Bash: go vet ./...", Tools: 2, Result: "The rail is fine.",
			StartedAt: time.Unix(0, 1791610152338010000), EndedAt: &ended,
		},
	}
	got := s.Agents[PaneID("a")].Subagents
	if len(got) != 2 || !got[0].Equal(&want[0]) || !got[1].Equal(&want[1]) {
		t.Fatalf("subagents %+v", got)
	}
	run := s.Agents[SubagentID("a", "ab34da07d2d63ee3c")]
	if run == nil || !run.Sub.Equal(&want[0]) || *run.State.Item.Detail != "Bash" || target(run.State.Item) != "go test ./..." {
		t.Errorf("running slot %+v", run)
	}
	if s.Agents[SubagentID("a", "aa84fb4f695c1ee02")] != nil {
		t.Error("the done subagent has a slot")
	}
}

func TestMergeRelabelsASubagentWhoseTypeArrivesLate(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = []SubagentRow{{ID: "s1", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	id := SubagentID("a", "s1")
	if got := s.Agents[id].Label.Text; got != "cc" {
		t.Fatalf("label %q", got)
	}
	a.SubagentList[0].Type = "Explore"
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	l := s.Agents[id].Label
	if l.Text != agent.JoinLabel("cc", "Explore") || l.Provenance != agent.ProvPrefixFallback {
		t.Errorf("label %+v", l)
	}
}

func TestMergeMakesTheFactsSafe(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.Meta = map[string]string{"prompt": "fix\tthe\nbug\x1b[2J", "model": "op\u202eus", "cost": "$1\x07.20"}
	a.SubagentList = []SubagentRow{{ID: "s1", State: "running", Description: "a\nb", Result: "r\u2066x", Now: "Bash: go\ttest"}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	p := s.Agents[PaneID("a")]
	if *p.Prompt != "fix the bug[2J" || *p.Model != "opus" || *p.Cost != "$1.20" {
		t.Errorf("pane %q %q %q", *p.Prompt, *p.Model, *p.Cost)
	}
	sub := p.Subagents[0]
	if sub.Description != "a b" || sub.Result != "rx" {
		t.Errorf("subagent %+v", sub)
	}
	if got := target(s.Agents[SubagentID("a", "s1")].State.Item); got != "go test" {
		t.Errorf("target %q", got)
	}
}

func TestARowDecodesContextAndSubagentFields(t *testing.T) {
	docs, err := json.Marshal(map[string]any{"window_id": "w", "state": "working", "context": map[string]any{
		"tokens": 612000, "window": 1000000, "percent": 61, "near": false,
	}, "subagent_list": []map[string]any{
		{
			"id": "ab34da07d2d63ee3c", "type": "general-purpose", "description": "Research tmux", "state": "running",
			"started_at": 1791610152040873000, "now": "Bash: go test ./...", "tools": 3,
		},
		{
			"id": "aa84fb4f695c1ee02", "type": "general-purpose", "description": "Audit the rail", "state": "done",
			"started_at": 1791610152338010000, "ended_at": 1791610156228274000, "last": "Bash: go vet ./...",
			"tools": 2, "result": "The rail is fine.",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var r AgentRow
	if err := json.Unmarshal(docs, &r); err != nil {
		t.Fatal(err)
	}
	if r.Context == nil || r.Context.Tokens != 612000 || r.Context.Window != 1000000 || r.Context.Percent == nil ||
		*r.Context.Percent != 61 || r.Context.Near {
		t.Errorf("context %+v", r.Context)
	}
	sub := r.SubagentList[1]
	if sub.EndedAt != 1791610156228274000 || sub.Last != "Bash: go vet ./..." || sub.Tools != 2 ||
		sub.Result != "The rail is fine." || sub.Description != "Audit the rail" {
		t.Errorf("subagent %+v", sub)
	}
}

func TestAContextRowMayBeNullOrPartial(t *testing.T) {
	var null AgentRow
	if err := json.Unmarshal([]byte(`{"context":null}`), &null); err != nil || null.Context != nil {
		t.Errorf("null context: %v %+v", err, null.Context)
	}
	var part AgentRow
	if err := json.Unmarshal([]byte(`{"context":{"tokens":612000,"near":false}}`), &part); err != nil ||
		part.Context == nil || part.Context.Window != 0 || part.Context.Percent != nil {
		t.Errorf("partial context: %v %+v", err, part.Context)
	}
}

func TestMergeRefreshesALeavingSubagentsFacts(t *testing.T) {
	s := scene()
	a := row("a", "working", 0)
	a.SubagentList = []SubagentRow{{ID: "s1", Type: "Explore", State: "running", Tools: 3}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	id := SubagentID("a", "s1")
	a.SubagentList = []SubagentRow{{ID: "s1", Type: "Explore", State: "done", Tools: 9, Result: "all clear"}}
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0)
	slot := s.Agents[id]
	if slot.ExitingAt == nil || slot.Sub.Tools != 9 || slot.Sub.Result != "all clear" || slot.Sub.State != agent.SubagentDone {
		t.Errorf("exiting %v, facts %+v", slot.ExitingAt, slot.Sub)
	}
}

func TestAWindowWhoseProcessIsElsewhereNamesItsMachine(t *testing.T) {
	for _, tc := range []struct{ host, want string }{
		{"build", "build"},
		{"bu\x1bild", agent.DisplayLine("bu\x1bild")},
		{"", ""},
	} {
		s := scene()
		a := row("w1", "working", 0)
		a.SubagentList = []SubagentRow{{ID: "s1", State: "running"}}
		panes := Merge(s, &Lists{Agents: []AgentRow{a}, Windows: map[string]WindowRow{"w1": {WindowID: "w1", Host: tc.host}}}, nil, t0)
		if got := s.Agents[PaneID("w1")].Host; got != tc.want {
			t.Errorf("host %q: slot Host = %q, want %q", tc.host, got, tc.want)
		}
		if got := s.Agents[SubagentID("w1", "s1")].Host; got != tc.want {
			t.Errorf("host %q: subagent Host = %q, want %q", tc.host, got, tc.want)
		}
		if panes[PaneID("w1")] != (Pane{Session: "S", Window: "w1"}) {
			t.Errorf("host %q: pane = %+v, want a local pane", tc.host, panes[PaneID("w1")])
		}
	}
}

func TestMergeShowsAMachinesRows(t *testing.T) {
	s := scene()
	w9 := row("w9", "working", 0)
	panes := Merge(s, &Lists{Hosts: []HostAgents{{Host: "buildbox", Agents: []AgentRow{w9, row("w8", "none", 0)}}}}, nil, t0)
	id := HostPaneID("buildbox", "w9")
	slot := s.Agents[id]
	if slot == nil {
		t.Fatalf("no slot for buildbox's w9: %+v", s.Agents)
	}
	if slot.Host != "buildbox" || slot.Label != agent.DeriveLabel("claude-code", w9.Cwd) || slot.State.Item != nil {
		t.Errorf("w9 = host %q label %+v item %+v", slot.Host, slot.Label, slot.State.Item)
	}
	if want := (Pane{Host: "buildbox", Session: "S", Window: "w9"}); panes[id] != want {
		t.Errorf("pane = %+v, want %+v", panes[id], want)
	}
	if s.Agents[HostPaneID("buildbox", "w8")] != nil || s.Agents[PaneID("w9")] != nil || len(s.Agents) != 1 {
		t.Errorf("slots %+v, want buildbox's w9 alone", s.Agents)
	}
}

func TestAgentsSeenInOneReadAreNumberedInRowOrder(t *testing.T) {
	s := scene()
	// Ids hash in no particular order, so only the row order can give 0..n. The
	// second row has a subagent, which is numbered right after it.
	rows := []AgentRow{row("w9", "idle", 1), row("w2", "idle", 2), row("w5", "idle", 3), row("w1", "idle", 4)}
	rows[1].SubagentList = []SubagentRow{{ID: "s1", State: "running"}}
	host := []AgentRow{row("h1", "idle", 5)}
	Merge(s, &Lists{Agents: rows, Hosts: []HostAgents{{Host: "box", Agents: host}}}, nil, t0)
	want := []struct {
		id  agent.ID
		seq uint64
	}{
		{PaneID("w9"), 0},
		{PaneID("w2"), 1},
		{SubagentID("w2", "s1"), 2},
		{PaneID("w5"), 3},
		{PaneID("w1"), 4},
		{HostPaneID("box", "h1"), 5},
	}
	for _, w := range want {
		if sl := s.Agents[w.id]; sl == nil || sl.Seq != w.seq {
			t.Errorf("slot %v: got %+v, want seq %d", w.id, sl, w.seq)
		}
	}
	// A later read continues the count, and an agent already seen keeps its number.
	more := slices.Concat(rows, []AgentRow{row("w7", "idle", 6)})
	Merge(s, &Lists{Agents: more, Hosts: []HostAgents{{Host: "box", Agents: host}}}, nil, t0.Add(time.Second))
	if sl := s.Agents[PaneID("w7")]; sl == nil || sl.Seq != 6 {
		t.Errorf("w7: %+v, want seq 6", sl)
	}
	if s.Agents[PaneID("w9")].Seq != 0 || s.Agents[HostPaneID("box", "h1")].Seq != 5 {
		t.Error("an agent seen again changed its Seq")
	}
}

func TestAPaneBackWithinTheGraceKeepsItsSlot(t *testing.T) {
	s := scene()
	a, b := row("a", "idle", 1), row("b", "idle", 2)
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0)
	sb := s.Agents[PaneID("b")]
	desk := agent.FloorDesk{Floor: 0, Index: 1}
	sb.Desk = &desk
	arrived := t0
	sb.ArrivedAt = &arrived
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, t0.Add(time.Second))
	if sb.ExitingAt == nil {
		t.Fatal("b should be leaving")
	}
	panes := Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0.Add(2*time.Second))
	if s.Agents[PaneID("b")] != sb {
		t.Fatal("b got a new slot")
	}
	if sb.ExitingAt != nil || sb.Seq != 1 || !sb.CreatedAt.Equal(t0) || sb.Desk == nil || *sb.Desk != desk ||
		sb.ArrivedAt == nil || !sb.ArrivedAt.Equal(arrived) {
		t.Errorf("b after coming back: %+v", sb)
	}
	if _, ok := panes[PaneID("b")]; !ok {
		t.Error("b is staying again, so Merge must list its pane")
	}
	// A subagent listed running again after a done is back too.
	a.SubagentList = []SubagentRow{{ID: "s", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0.Add(3*time.Second))
	sid := SubagentID("a", "s")
	seq := s.Agents[sid].Seq
	a.SubagentList = []SubagentRow{{ID: "s", State: "done"}}
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0.Add(4*time.Second))
	if s.Agents[sid].ExitingAt == nil {
		t.Fatal("the subagent should be leaving")
	}
	a.SubagentList = []SubagentRow{{ID: "s", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0.Add(5*time.Second))
	if sl := s.Agents[sid]; sl == nil || sl.ExitingAt != nil || sl.Seq != seq {
		t.Errorf("subagent after coming back: %+v", sl)
	}
}

// A pane whose agent exits and whose next session, of another harness, starts
// within the grace keeps its slot: its Seq, desk, arrival and the time it came,
// so its figure turns round with its character. Everything else is the new
// session's, as a slot made from its row would have it: its source, which the
// badge and the card color by, where it works, its state and when that began,
// and its meta. So is its subagents' source.
func TestAPaneBackWithinTheGraceAsAnotherSessionTakesItsRow(t *testing.T) {
	s := scene()
	old := row("b", "idle", 1)
	old.Meta = map[string]string{"prompt": "fix it", "model": "opus", "cost": "$1"}
	old.SubagentList = []SubagentRow{{ID: "s", State: "running"}}
	Merge(s, &Lists{Agents: []AgentRow{old}}, nil, t0)
	sb, sub := s.Agents[PaneID("b")], s.Agents[SubagentID("b", "s")]
	desk := agent.FloorDesk{Floor: 0, Index: 1}
	sb.Desk, sb.ArrivedAt = &desk, new(t0)
	Merge(s, &Lists{Agents: []AgentRow{row("b", "none", 0)}}, nil, t0.Add(time.Second))
	if sb.ExitingAt == nil || sub.ExitingAt == nil {
		t.Fatal("b and its subagent should be leaving")
	}
	next := AgentRow{
		Session: "S", WindowID: "b", State: "idle", HarnessID: "codex", Cwd: "/home/u/two", AgentStateAt: 9e9,
		SubagentList: []SubagentRow{{ID: "s", State: "running"}},
	}
	back := t0.Add(3 * time.Second)
	Merge(s, &Lists{Agents: []AgentRow{next}}, nil, back)
	if s.Agents[PaneID("b")] != sb || s.Agents[SubagentID("b", "s")] != sub {
		t.Fatal("b or its subagent got a new slot")
	}
	fresh := scene()
	Merge(fresh, &Lists{Agents: []AgentRow{next}}, nil, back)
	want := fresh.Agents[PaneID("b")].Clone()
	want.Seq, want.CreatedAt, want.LastEventAt, want.Desk, want.ArrivedAt = 0, t0, t0, &desk, new(t0)
	if want.Source != "codex" || !want.StateStartedAt.Equal(time.Unix(0, 9e9)) {
		t.Fatalf("a slot made from the new row: %+v", want)
	}
	if !sb.Equal(want) {
		t.Errorf("b after coming back as another session:\n got %+v\nwant %+v", sb, want)
	}
	if sub.ExitingAt != nil || sub.Source != "codex" {
		t.Errorf("b's subagent back with the new session: leaving %v, source %q, want codex", sub.ExitingAt, sub.Source)
	}
}

func TestAPaneBackAfterTheGraceIsANewArrival(t *testing.T) {
	s := scene()
	a, b := row("a", "idle", 1), row("b", "idle", 2)
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, t0)
	gone := t0.Add(time.Second)
	Merge(s, &Lists{Agents: []AgentRow{a}}, nil, gone)
	back := gone.Add(agent.ExitGrace)
	Merge(s, &Lists{Agents: []AgentRow{a, b}}, nil, back)
	sb := s.Agents[PaneID("b")]
	if sb == nil || sb.ExitingAt != nil || !sb.CreatedAt.Equal(back) || sb.Seq != 2 || sb.Desk != nil {
		t.Errorf("b after the grace: %+v, want a new slot with Seq 2", sb)
	}
}
