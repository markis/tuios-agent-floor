package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/dock"
	"tuios-agent-floor/internal/logfile"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/tuios"
	"tuios-agent-floor/internal/tuios/tuiostest"
)

// cleared is the mark texts notes for a clear of the cell.
const cleared = "<cleared>"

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

func (x *texts) clear(ctx context.Context, _ string) error {
	return x.set(ctx, "", cleared)
}

func (x *texts) list() []string {
	x.mu.Lock()
	defer x.mu.Unlock()
	return slices.Clone(x.got)
}

var (
	errBoom    = errors.New("the source failed")
	errExit    = errors.New("exit status 1")
	errLimited = errors.New("rate_limited")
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
	ownLogs(t)
	var fake *fakeLive
	var cfg *tuios.Config
	rec := &texts{}
	of := &office{
		start: func(ctx context.Context, c *tuios.Config) live {
			cfg = c
			fake = startFake(ctx, c)
			return fake
		},
		setCell:   rec.set,
		clearCell: rec.clear,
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
	ownLogs(t)
	rec := &texts{}
	of := &office{
		start: func(ctx context.Context, c *tuios.Config) live {
			f := startFake(ctx, c)
			go func() {
				// Once the cell is set, the source fails.
				for len(rec.list()) == 0 {
					time.Sleep(2 * time.Millisecond)
				}
				f.failed <- errBoom
			}()
			return f
		},
		setCell:   rec.set,
		clearCell: rec.clear,
	}
	var out strings.Builder
	if err := runDock(context.Background(), ownEnv(t), &out, of); !errors.Is(err, errBoom) {
		t.Errorf("runDock = %v, want the source's failure", err)
	}
	// It takes its cell away as it ends, and sets none after: no stale count stays on the dock.
	if got := rec.list(); len(got) < 2 || got[len(got)-1] != cleared || slices.Index(got, cleared) != len(got)-1 {
		t.Errorf("the cell was given %q, want its texts and then one clear", got)
	}
}

// A clear that hangs holds a dock that fails no longer than its bound.
func TestADockThatFailsWaitsForTheClearAWhileAtMost(t *testing.T) {
	ownLogs(t)
	bounded := make(chan bool, 1)
	of := &office{
		start: func(ctx context.Context, c *tuios.Config) live {
			f := startFake(ctx, c)
			f.failed <- errBoom
			return f
		},
		setCell: (&texts{}).set,
		clearCell: func(ctx context.Context, _ string) error {
			_, ok := ctx.Deadline()
			bounded <- ok
			<-ctx.Done()
			return ctx.Err()
		},
	}
	began := time.Now()
	if err := runDock(context.Background(), ownEnv(t), io.Discard, of); !errors.Is(err, errBoom) {
		t.Errorf("runDock = %v, want the source's failure", err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("runDock took %v with a clear that hangs", took)
	}
	select {
	case ok := <-bounded:
		if !ok {
			t.Error("the clear was given no deadline")
		}
	default:
		t.Error("the cell was not cleared")
	}
}

// The dock's warnings go to the office's log, which can be read while it runs, and to stderr.
func TestTheDockLogsToTheOfficesLog(t *testing.T) {
	ownLogs(t)
	getenv := ownEnv(t)
	of := &office{
		start:     quietly,
		setCell:   func(context.Context, string, string) error { return errLimited },
		clearCell: (&texts{}).clear,
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out strings.Builder
	result := make(chan error, 1)
	go func() { result <- runDock(ctx, getenv, &out, of) }()
	path, ok := logfile.Path(getenv)
	if !ok {
		t.Fatal("no log path")
	}
	waitFor(t, "the warning in the office's log", func() bool {
		b, err := os.ReadFile(path)
		return err == nil && strings.Contains(string(b), "the dock cell cannot be set") && strings.Contains(string(b), "rate_limited")
	})
	cancel()
	if err := <-result; err != nil {
		t.Errorf("runDock = %v", err)
	}
	if !strings.Contains(out.String(), "the dock cell cannot be set") {
		t.Errorf("stderr lacks the warning: %q", out.String())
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
	if want := []string{"/opt/tuios", "plugins", "open", "local.tuios-agent-floor", "office"}; !slices.Equal(argv, want) {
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

// openRun is the dock's action run against a fake daemon: its focus verbs answer as a test says,
// and tuios plugins open is noted, never run.
type openRun struct {
	d     *tuiostest.Daemon
	state string
	mu    sync.Mutex
	ran   [][]string
}

func newOpenRun(t *testing.T) *openRun {
	t.Helper()
	r := &openRun{d: tuiostest.Start(t), state: t.TempDir()}
	for _, v := range []string{"focus-window", "switch-session"} {
		r.d.Handle(v, func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	}
	return r
}

// record writes what the office's pane record holds.
func (r *openRun) record(t *testing.T, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.state, paneFile), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// open runs --open as the dock's action does, from a click while session from is focused.
func (r *openRun) open(t *testing.T, from string) {
	t.Helper()
	of := &office{exec: func(_ context.Context, argv []string) ([]byte, error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.ran = append(r.ran, argv)
		return nil, nil
	}}
	var out strings.Builder
	getenv := ownEnv(t, "TUIOS_BIN", "/opt/tuios", "TUIOS_SOCKET", r.d.Path(), "TUIOS_PLUGIN_STATE_DIR", r.state,
		"TUIOS_PLUGIN_SESSION", from)
	if code := command([]string{"--open"}, getenv, &out, of); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
}

// opened reports whether it ran tuios plugins open, once.
func (r *openRun) opened(t *testing.T) bool {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	want := []string{"/opt/tuios", "plugins", "open", "local.tuios-agent-floor", "office"}
	switch {
	case len(r.ran) == 0:
		return false
	case len(r.ran) == 1 && slices.Equal(r.ran[0], want):
		return true
	}
	t.Fatalf("it ran %q", r.ran)
	return false
}

// focus is the focus verbs it sent, as "verb params".
func (r *openRun) focus() []string {
	var out []string
	for _, q := range r.d.Requests() {
		if q.Verb == "focus-window" || q.Verb == "switch-session" {
			out = append(out, q.Verb+" "+string(q.Params))
		}
	}
	return out
}

// A click on the dock cell while the office is open brings that office to the front: no second one.
func TestOpenBringsTheOpenOfficeToTheFront(t *testing.T) {
	t.Run("in another session", func(t *testing.T) {
		r := newOpenRun(t)
		r.record(t, `{"session":"work","window":"w7"}`)
		r.open(t, "ops")
		want := []string{`focus-window {"session":"work","window":"w7"}`, `switch-session {"name":"work","session":"ops"}`}
		if got := r.focus(); !slices.Equal(got, want) {
			t.Errorf("sent %q, want %q", got, want)
		}
		if r.opened(t) {
			t.Error("it opened another office")
		}
	})
	t.Run("in the session it shows", func(t *testing.T) {
		r := newOpenRun(t)
		r.record(t, `{"session":"work","window":"w7"}`)
		r.open(t, "work")
		if got, want := r.focus(), []string{`focus-window {"session":"work","window":"w7"}`}; !slices.Equal(got, want) {
			t.Errorf("sent %q, want %q", got, want)
		}
		if r.opened(t) {
			t.Error("it opened another office")
		}
	})
}

// With no office open, or a record that names a pane that is gone or makes no sense, the click opens
// the office: a stale record never stops it.
func TestOpenOpensWhenNoOfficeIsThere(t *testing.T) {
	for _, tc := range []struct {
		name, record string
		refuse       bool
		sent         []string
	}{
		{name: "no record"},
		{
			name: "a pane that is gone", record: `{"session":"work","window":"w7"}`, refuse: true,
			sent: []string{`focus-window {"session":"work","window":"w7"}`},
		},
		{name: "a record that makes no sense", record: "{\"session\":"},
		{name: "a record that names no pane", record: `{"session":"work"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newOpenRun(t)
			if tc.record != "" {
				r.record(t, tc.record)
			}
			if tc.refuse {
				r.d.Handle("focus-window", func(json.RawMessage) (any, *tuios.Error) {
					return nil, &tuios.Error{Code: "window_not_found", Message: "no window w7"}
				})
			}
			r.open(t, "ops")
			if got := r.focus(); !slices.Equal(got, tc.sent) {
				t.Errorf("sent %q, want %q", got, tc.sent)
			}
			if !r.opened(t) {
				t.Error("it did not open the office")
			}
		})
	}
}

// The office that runs as the plugin's pane records that pane in the plugin's state folder while it
// is open, and only that office.
func TestThePluginsOfficeRecordsItsPaneWhileOpen(t *testing.T) {
	state := t.TempDir()
	file := filepath.Join(state, paneFile)
	r := newHouse(t).opensSo(168, 60, &how{env: []string{
		"TUIOS_PLUGIN_ENTRY", "office", "TUIOS_PLUGIN_STATE_DIR", state, "TUIOS_SESSION", "work", "TUIOS_PANE_ID", "w7",
	}})
	until(t, "the record", func() bool {
		b, err := os.ReadFile(file)
		return err == nil && string(b) == `{"session":"work","window":"w7"}`
	})
	r.types("q")
	if err := r.end(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the record stays once the office ended: %v", err)
	}

	// Run from a key binding, it is no plugin's pane.
	other := t.TempDir()
	r = newHouse(t).opensSo(168, 60, &how{env: []string{
		"TUIOS_PLUGIN_STATE_DIR", other, "TUIOS_SESSION", "work", "TUIOS_PANE_ID", "w8",
	}})
	r.settled()
	if names, err := os.ReadDir(other); err != nil || len(names) != 0 {
		t.Errorf("an office that is no plugin's pane wrote %v (%v)", names, err)
	}
}
