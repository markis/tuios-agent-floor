package scene

import (
	"fmt"
	"runtime/debug"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
)

// The engine draws and walks floors of random pieces as it does today's: on
// each that layout.Build makes an office of among the fuzz test's first seeds,
// agents arrive, work, wander to its stops and leave, a frame each second for
// minutes, every fifth one painted, and none panics. Among them are offices
// whose door's routing cell is too cramped to stand in (seeds 32 and 63).
func TestAnEngineOnFloorsOfRandomPiecesNeverBreaks(t *testing.T) {
	const seeds, minutes = 64, 4
	driven := 0
	for seed := range uint64(seeds) {
		f := layouttest.RandomFloor(seed)
		s, err := layout.Build(f)
		if err != nil {
			continue
		}
		driven++
		driveEngine(t, seed, f.Viewport, s, minutes*time.Minute)
	}
	if driven < seeds/2 {
		t.Fatalf("premise: %d of the first %d random floors built", driven, seeds)
	}
}

// driveEngine steps an engine over s, the office of the random floor of seed on
// v, from nightfall for d, failing t where a frame panics or draws no office:
// one agent at each desk, by turns working, idle and arriving, and one leaving.
func driveEngine(t *testing.T, seed uint64, v layout.Viewport, s *layout.Scene, d time.Duration) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("seed %d: the engine panicked: %v\n%s", seed, r, debug.Stack())
		}
	}()
	e := testEngine(t)
	e.layouts = []cachedLayout{{key: layoutKey{pack: e.pack, viewport: v, floor: 0}, scene: s}}
	var slots []*agent.Slot
	for i := range s.HomeDesks {
		name := fmt.Sprintf("/random/%d/%d.jsonl", seed, i)
		switch i % 4 {
		case 0:
			slots = append(slots, seated(name, i, editing()))
		case 1, 2:
			slots = append(slots, seated(name, i, agent.IdleActivity()))
		default:
			slots = append(slots, arriving(name, i, nightfall.Add(time.Duration(i)*time.Second)))
		}
	}
	slots = append(slots, leaving(fmt.Sprintf("/random/%d/leaves.jsonl", seed), 0, nightfall.Add(20*time.Second)))
	office := peopled(slots...)
	for step := 0; time.Duration(step)*time.Second < d; step++ {
		in := live(0, nightfall.Add(time.Duration(step)*time.Second), office)
		in.Viewport = v
		if step%5 == 0 {
			if f, ok := e.Render(in); !ok || f.Layout != s {
				t.Fatalf("seed %d at %d s: the engine drew %t, not the built office", seed, step, ok)
			}
			continue
		}
		if ctx, _, ok := e.contextOf(in); !ok || ctx.Scene != s {
			t.Fatalf("seed %d at %d s: the engine laid out %t, not the built office", seed, step, ok)
		}
	}
}
