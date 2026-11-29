package dock_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/dock"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/tuios"
)

func TestTheCellSaysWhoWorksAndWhoNeedsYou(t *testing.T) {
	if got, want := dock.Text(tally.Counts{Running: 2, RequiresAction: 1, Idle: 4, Total: 7}), "office ●2 ◐1"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if got, want := dock.Text(tally.Counts{}), "office ●0 ◐0"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if n := text.Cells(dock.Text(tally.Counts{Running: 9999, RequiresAction: 9999})); n != 18 || n > 24 {
		t.Errorf("the widest text takes %d cells, want 18, within 24", n)
	}
}

// sceneOf is a scene of running agents and agents that need the user.
func sceneOf(running, needing int) *agent.Scene {
	var caps [agent.MaxFloors]int
	s := agent.NewScene(&caps)
	for i := range running {
		id := agent.FromParts("claude-code", "r"+string(rune('a'+i)))
		s.Agents[id] = &agent.Slot{ID: id, State: agent.RunningActivity(nil)}
	}
	for i := range needing {
		id := agent.FromParts("claude-code", "n"+string(rune('a'+i)))
		s.Agents[id] = &agent.Slot{ID: id, State: agent.Activity{Kind: agent.ActivityRequiresAction}}
	}
	return s
}

var errGone = errors.New("socket gone")

// recorder is what a cell's Set and Log report to.
type recorder struct {
	mu    sync.Mutex
	sets  []string
	logs  []error
	fails []error // the errors the next Sets fail with, in order
}

func (r *recorder) set(_ context.Context, cell string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sets = append(r.sets, cell)
	if len(r.fails) > 0 {
		err := r.fails[0]
		r.fails = r.fails[1:]
		return err
	}
	return nil
}

func (r *recorder) log(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, err)
}

func (r *recorder) got() ([]string, []error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.sets...), append([]error(nil), r.logs...)
}

// runUntil runs c until done reports true, and then ends it.
func runUntil(t *testing.T, c *dock.Cell, done func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { c.Run(ctx); close(ended) }()
	deadline := time.Now().Add(5 * time.Second)
	for !done() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond) // time for a write that should not happen
	cancel()
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("Run did not end")
	}
}

func TestTheCellIsSetOnlyWhenItChanges(t *testing.T) {
	a, b := sceneOf(1, 0), sceneOf(1, 1)
	scenes := []*agent.Scene{a, a, b, b}
	var mu sync.Mutex
	next := 0
	r := &recorder{}
	c := &dock.Cell{
		Scene: func() *agent.Scene {
			mu.Lock()
			defer mu.Unlock()
			s := scenes[min(next, len(scenes)-1)]
			next++
			return s
		},
		Set: r.set, Log: r.log, Every: time.Millisecond,
	}
	runUntil(t, c, func() bool { mu.Lock(); defer mu.Unlock(); return next > len(scenes) })
	sets, _ := r.got()
	want := []string{dock.Text(tally.Of(a)), dock.Text(tally.Of(b))}
	if len(sets) != 2 || sets[0] != want[0] || sets[1] != want[1] {
		t.Errorf("sets = %q, want %q", sets, want)
	}
}

func TestAFailedSetIsTriedAgainAndLoggedOnce(t *testing.T) {
	limited := &tuios.Error{Code: "rate_limited"}
	r := &recorder{fails: []error{limited, limited}}
	c := &dock.Cell{Scene: func() *agent.Scene { return sceneOf(1, 0) }, Set: r.set, Log: r.log, Every: time.Millisecond}
	runUntil(t, c, func() bool { s, _ := r.got(); return len(s) >= 3 })
	sets, logs := r.got()
	if len(sets) != 3 {
		t.Fatalf("Set was called %d times, want 3 (two refusals and a success): %q", len(sets), sets)
	}
	for _, s := range sets {
		if s != sets[0] {
			t.Errorf("the retries changed the text: %q", sets)
		}
	}
	if len(logs) != 1 {
		t.Fatalf("logged %d times, want once: %v", len(logs), logs)
	}

	// A later failure with another error is told again; the same one is not.
	r2 := &recorder{fails: []error{limited, limited, errGone, errGone}}
	c2 := &dock.Cell{Scene: func() *agent.Scene { return sceneOf(1, 0) }, Set: r2.set, Log: r2.log, Every: time.Millisecond}
	runUntil(t, c2, func() bool { s, _ := r2.got(); return len(s) >= 5 })
	if _, logs := r2.got(); len(logs) != 2 {
		t.Errorf("logged %d times, want 2 (one per distinct error): %v", len(logs), logs)
	}
}

func TestTheCellEndsWithItsContext(t *testing.T) {
	r := &recorder{}
	c := &dock.Cell{Scene: func() *agent.Scene { return sceneOf(0, 0) }, Set: r.set, Log: r.log, Every: dock.Every}
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { c.Run(ctx); close(ended) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	select {
	case <-ended:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Run did not end within 100 ms of the cancel")
	}
}

func TestTheCellStaysUnderTuiosRateLimit(t *testing.T) {
	if got := time.Second / dock.Every; got > 4 {
		t.Errorf("%d checks a second, want at most 4", got)
	}
}
