package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/dock"
	"tuios-office/internal/scene/tally"
	"tuios-office/internal/tuios"
)

// texts is the texts a test's setCell was given.
type texts struct {
	mu  sync.Mutex
	got []string
}

func (x *texts) set(_ context.Context, _, text string) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.got = append(x.got, text)
	return nil
}

func (x *texts) list() []string {
	x.mu.Lock()
	defer x.mu.Unlock()
	return slices.Clone(x.got)
}

var (
	errBoom = errors.New("the source failed")
	errExit = errors.New("exit status 1")
)

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestTheDockKeepsTheCellCurrent(t *testing.T) {
	var fake *fakeLive
	var cfg *tuios.Config
	rec := &texts{}
	of := &office{
		start: func(ctx context.Context, c *tuios.Config) live {
			cfg = c
			fake = startFake(ctx, c)
			return fake
		},
		setCell: rec.set,
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out strings.Builder
	result := make(chan error, 1)
	go func() { result <- runDock(ctx, ownEnv(t), &out, of) }()

	first := dock.Text(tally.Counts{})
	waitFor(t, "the first text", func() bool { return len(rec.list()) >= 1 })
	if got := rec.list()[0]; got != first {
		t.Errorf("first text = %q, want %q", got, first)
	}
	fake.arrive(2)
	fake.mu.Lock()
	for _, sl := range fake.scene.Agents {
		sl.State = agent.RunningActivity(nil)
	}
	fake.mu.Unlock()
	second := dock.Text(tally.Of(fake.Scene()))
	waitFor(t, "the second text", func() bool { return slices.Contains(rec.list(), second) })
	if got := rec.list(); len(got) != 2 {
		t.Errorf("texts = %q, want the two scenes' only", got)
	}
	if cfg.Session != "" || cfg.Caps != [len(cfg.Caps)]int{} {
		t.Errorf("the dock's source has a session %q or desks %v, want neither", cfg.Session, cfg.Caps)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Errorf("runDock = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runDock did not return within 2 s of the cancel")
	}
}

func TestTheDockReturnsTheSourcesFailure(t *testing.T) {
	of := &office{
		start: func(ctx context.Context, c *tuios.Config) live {
			f := startFake(ctx, c)
			f.failed <- errBoom
			return f
		},
		setCell: (&texts{}).set,
	}
	var out strings.Builder
	if err := runDock(context.Background(), ownEnv(t), &out, of); !errors.Is(err, errBoom) {
		t.Errorf("runDock = %v, want the source's failure", err)
	}
}

func TestOpenRunsTuiosPluginsOpen(t *testing.T) {
	var argv []string
	of := &office{exec: func(_ context.Context, a []string) ([]byte, error) {
		argv = a
		return nil, nil
	}}
	var out strings.Builder
	if code := command([]string{"--open"}, ownEnv(t, "TUIOS_BIN", "/opt/tuios"), &out, of); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if want := []string{"/opt/tuios", "plugins", "open", "local.tuios-office", "office"}; !slices.Equal(argv, want) {
		t.Errorf("exec got %q, want %q", argv, want)
	}

	of.exec = func(context.Context, []string) ([]byte, error) {
		return []byte("plugin not found\n"), errExit
	}
	out.Reset()
	if code := command([]string{"--open"}, ownEnv(t, "TUIOS_BIN", "/opt/tuios"), &out, of); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(out.String(), "plugin not found") {
		t.Errorf("stderr lacks the output: %q", out.String())
	}
}

func TestOpenWithoutTuiosBinSaysSo(t *testing.T) {
	var out strings.Builder
	called := false
	of := &office{exec: func(context.Context, []string) ([]byte, error) { called = true; return nil, nil }}
	if code := command([]string{"--open"}, ownEnv(t), &out, of); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(out.String(), "$TUIOS_BIN") || called {
		t.Errorf("stderr = %q, exec called = %v", out.String(), called)
	}
}

func TestDockAndOpenAreOneAtATime(t *testing.T) {
	var out strings.Builder
	if code := command([]string{"--dock", "--open"}, ownEnv(t), &out, &office{}); code != 2 {
		t.Errorf("exit %d, want 2: %s", code, out.String())
	}
}
