package refimg

import (
	"fmt"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
)

// The ids are the reference's AgentId::from_transcript_path("/demo/{role}.jsonl"),
// worked out apart from this package, by FNV-1a 64 over "claude-code", 0xff and
// the path. The badges of the agents-* images bear them out: the low 16 bits of
// their splitmix64 are the suffixes the namesakes wear there (87a5, 9aff, 1693,
// ae93).
var sampleIDs = []struct {
	role string
	id   agent.ID
}{
	{"turn", 0x4cfd50fd3a2068dc},
	{"asking", 0x615ca3653840da28},
	{"running", 0x7cf74563ddd5d6b2},
	{"idle-a", 0xba193fabb9b0e563},
	{"idle-b", 0x7adfdc80b9d7878a},
	{"idle-c", 0x5891de4387a98f75},
	{"couch-act", 0x073f7f1ec01d87a6},
	{"couch-bk", 0xbe490fca8faa9aa1},
	{"floor-act", 0xe7cb0ea05387961a},
	{"floor-idle", 0x12f616406a1e00dc},
	{"floor-act2", 0xc8a11367d69cc61c},
	{"floor-idle2", 0x5af2f00819758f3e},
	{"turn-12", 0xe9b2e5e4791c856c},
}

var sampleNow = time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

func TestTheSampleCastIsTheSnapshotTools(t *testing.T) {
	s := SampleScene(sampleNow, 12, 13)
	if len(s.Agents) != 13 || s.Caps[0] != 12 || s.Caps[agent.MaxFloors-1] != 12 || s.Today != nil {
		t.Fatalf("%d agents, caps %v, today %v", len(s.Agents), s.Caps, s.Today)
	}
	for i, want := range sampleIDs {
		sl := s.Agents[want.id]
		if sl == nil || sl.ID != want.id {
			t.Fatalf("no agent %d (%s) with the id %v", i, want.role, want.id)
		}
		checkSampleAgent(t, i, sl)
	}
}

// checkSampleAgent checks agent i of the cast, of that role, is where the tool
// seats it, at work where it works, with its tokens.
func checkSampleAgent(t *testing.T, i int, sl *agent.Slot) {
	t.Helper()
	repos := []string{"api", "web", "infra", "data"}
	tokens := []uint64{0, 400_000, 3_000_000, 20_000_000}
	repo := repos[i%4]
	if sl.Source != "claude-code" || sl.Cwd != "/demo/"+repo || sl.UnknownCwd || sl.Label.Text != "cc·"+repo {
		t.Errorf("agent %d: %+v", i, sl)
	}
	if desk := (agent.FloorDesk{Floor: i / 12, Index: i % 12}); !agent.EqPtr(sl.Desk, &desk) {
		t.Errorf("agent %d at %+v, want %+v", i, sl.Desk, desk)
	}
	if sl.TokensUsed != tokens[i%4] || sl.LastUsage != nil || sl.ExitingAt != nil || sl.ParentID != nil {
		t.Errorf("agent %d: tokens %d, usage %v, exiting %v, parent %v", i, sl.TokensUsed, sl.LastUsage, sl.ExitingAt, sl.ParentID)
	}
}

// Each archetype's state, and how long ago it entered it and the office.
func TestTheSampleCastsStatesAndTimesAreTheReferences(t *testing.T) {
	str := func(s string) *string { return &s }
	tool := func(id, detail string, kind agent.ToolKind) agent.Activity {
		return agent.RunningActivity(&agent.ToolUse{ToolUseID: str(id), Detail: str(detail), Kind: kind})
	}
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	want := []struct {
		state             agent.Activity
		sinceEvent, entry time.Duration
	}{
		{agent.RunningActivity(nil), 5 * time.Second, 90 * time.Second},
		{agent.RequiresActionActivity(str("permission?")), 10 * time.Second, 30 * time.Second},
		{tool("tu_a", "Write: src/foo.rs", agent.ToolEdit), 0, 6 * time.Second},
		{agent.IdleActivity(), 300 * time.Second, 300 * time.Second},
		{agent.IdleActivity(), 301 * time.Second, 301 * time.Second},
		{agent.IdleActivity(), 303 * time.Second, 303 * time.Second},
		{tool("tu_c", "Read: README.md", agent.ToolRead), ms(140), ms(140)},
		{agent.RequiresActionActivity(str("review")), 0, 0},
		{tool("tu_d", "Bash: cargo test", agent.ToolBash), ms(140), ms(140)},
		{agent.IdleActivity(), ms(2000), ms(2000)},
		{tool("tu_e", "Grep: TODO", agent.ToolSearch), ms(280), ms(280)},
		{agent.IdleActivity(), ms(3000), ms(3000)},
		{agent.RunningActivity(nil), 5 * time.Second, 90 * time.Second},
	}
	s := SampleScene(sampleNow, 12, len(want))
	for i, w := range want {
		sl := s.Agents[sampleIDs[i].id]
		event, entry := sampleNow.Add(-w.sinceEvent), sampleNow.Add(-w.entry)
		if !sl.State.Equal(w.state) {
			t.Errorf("agent %d is %+v, want %+v", i, sl.State, w.state)
		}
		if !sl.StateStartedAt.Equal(event) || !sl.LastEventAt.Equal(event) || !sl.CreatedAt.Equal(entry) ||
			sl.ArrivedAt == nil || !sl.ArrivedAt.Equal(entry) {
			t.Errorf("agent %d: state at %v, event at %v, created %v, arrived %v; want %v and %v",
				i, sl.StateStartedAt, sl.LastEventAt, sl.CreatedAt, sl.ArrivedAt, event, entry)
		}
	}
}

// Past a floor's desks, the cast goes on upstairs; fewer agents are the first of
// it.
func TestTheSampleCastFillsFloorsInTurn(t *testing.T) {
	for _, c := range []struct{ desks, n int }{{6, 6}, {4, 9}, {1, 3}, {12, 0}} {
		s := SampleScene(sampleNow, c.desks, c.n)
		if len(s.Agents) != c.n {
			t.Errorf("%d desks, %d agents: %d", c.desks, c.n, len(s.Agents))
		}
		for i := range c.n {
			key := sampleIDs[i%12].role
			if i >= 12 {
				key = fmt.Sprintf("%s-%d", key, i)
			}
			sl := s.Agents[agent.FromParts("claude-code", "/demo/"+key+".jsonl")]
			if sl == nil || sl.Desk.Floor != i/c.desks || sl.Desk.Index != i%c.desks {
				t.Errorf("%d desks: agent %d is %+v", c.desks, i, sl)
			}
		}
	}
}
