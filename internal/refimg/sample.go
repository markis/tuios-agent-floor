package refimg

import (
	"fmt"
	"time"

	"tuios-agent-floor/internal/agent"
)

// The scene the agents-* images were drawn of: the snapshot tool's sample cast
// (examples/snapshot/scenes.rs, fill_sample_agents).

// sampleSource is the source every sample agent is of.
const sampleSource = "claude-code"

// demoRepos are the working directories the cast cycles through, the first
// demoTeams of the reference's DEMO_REPOS: fewer than its agents, so that some
// share one and so an outfit.
var demoRepos = [...]string{"api", "web", "infra", "data"}

// tierExemplars are a session's tokens, one step past each paper tier.
var tierExemplars = [...]uint64{0, 400_000, 3_000_000, 20_000_000}

// archetype is one of the cast: role keys its identity, never its name; the
// durations are how long before the picture it entered its state and the office.
type archetype struct {
	role              string
	state             func() agent.Activity
	sinceEvent, entry time.Duration
}

func running(id, detail string, kind agent.ToolKind) func() agent.Activity {
	return func() agent.Activity {
		return agent.RunningActivity(&agent.ToolUse{ToolUseID: new(id), Detail: new(detail), Kind: kind})
	}
}

func asking(reason string) func() agent.Activity {
	return func() agent.Activity { return agent.RequiresActionActivity(new(reason)) }
}

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

var cast = [...]archetype{
	// an open turn between its items
	{"turn", func() agent.Activity { return agent.RunningActivity(nil) }, 5 * time.Second, 90 * time.Second},
	{"asking", asking("permission?"), 10 * time.Second, 30 * time.Second},
	{"running", running("tu_a", "Write: src/foo.rs", agent.ToolEdit), 0, 6 * time.Second},
	{"idle-a", agent.IdleActivity, 300 * time.Second, 300 * time.Second},
	{"idle-b", agent.IdleActivity, 301 * time.Second, 301 * time.Second},
	{"idle-c", agent.IdleActivity, 303 * time.Second, 303 * time.Second},
	{"couch-act", running("tu_c", "Read: README.md", agent.ToolRead), ms(140), ms(140)},
	{"couch-bk", asking("review"), 0, 0},
	{"floor-act", running("tu_d", "Bash: cargo test", agent.ToolBash), ms(140), ms(140)},
	{"floor-idle", agent.IdleActivity, ms(2000), ms(2000)},
	{"floor-act2", running("tu_e", "Grep: TODO", agent.ToolSearch), ms(280), ms(280)},
	{"floor-idle2", agent.IdleActivity, ms(3000), ms(3000)},
}

// SampleScene is the snapshot tool's sample office at now: maxDesks desks a floor
// (at least one) and the first n of its cast, agent i at desk i of the floors in
// turn.
func SampleScene(now time.Time, maxDesks, n int) *agent.Scene {
	maxDesks = max(maxDesks, 1)
	s := agent.UniformScene(maxDesks)
	for i := range n {
		a := cast[i%len(cast)]
		// unique over every desk, so the cycled archetypes are agents of their own
		key := a.role
		if i >= len(cast) {
			key = fmt.Sprintf("%s-%d", a.role, i)
		}
		id := agent.FromParts(sampleSource, "/demo/"+key+".jsonl")
		cwd := "/demo/" + demoRepos[i%len(demoRepos)]
		event, entry := now.Add(-a.sinceEvent), now.Add(-a.entry)
		s.Agents[id] = &agent.Slot{
			ID:             id,
			Source:         sampleSource,
			Cwd:            cwd,
			Label:          agent.DeriveLabel("claude-code", cwd),
			State:          a.state(),
			StateStartedAt: event,
			CreatedAt:      entry,
			ArrivedAt:      new(entry),
			LastEventAt:    event,
			Desk:           &agent.FloorDesk{Floor: i / maxDesks, Index: i % maxDesks},
			TokensUsed:     tierExemplars[i%len(tierExemplars)],
		}
	}
	return s
}
