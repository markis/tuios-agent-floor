package main

import (
	"context"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"

	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
	"tuios-agent-floor/internal/tui"
	"tuios-agent-floor/internal/tuios"
)

// The office in this process, with a fake live of its own: on a screen of the test's, with a home
// and a state directory of its own, and no socket of anybody's.

// loadOffice is the office's art under whatever theme a test asks for: the
// theme's name is set to the asked one, so the office's variant check passes,
// and the tests draw the office without loading a theme for real.
func loadOffice(name string) (*world.World, error) {
	if name == "" || name == "office" {
		return worldtest.Office(), nil
	}
	w := *worldtest.Office()
	w.Name = name
	return &w, nil
}

// house is a home of a test's own.
type house struct {
	t    *testing.T
	home string
}

func newHouse(t *testing.T) *house {
	t.Helper()
	return &house{t: t, home: t.TempDir()}
}

// getenv is the house's environment, and extra: nothing of the owner's.
func (h *house) getenv(extra ...string) func(string) string {
	return env(append([]string{
		"TERM", "xterm-256color", "HOME", h.home, "XDG_RUNTIME_DIR", h.home, "XDG_STATE_HOME", filepath.Join(h.home, "state"),
		"XDG_CONFIG_HOME", filepath.Join(h.home, "config"),
	}, extra...)...)
}

// until fails unless ok holds within patience.
func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("no %s", what)
}

// notes is what happened, in order, and when.
type notes struct {
	mu   sync.Mutex
	said []string
	at   map[string]time.Time
}

func (n *notes) note(what string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.at == nil {
		n.at = map[string]time.Time{}
	}
	if _, ok := n.at[what]; !ok {
		n.said, n.at[what] = append(n.said, what), time.Now()
	}
}

// all is what happened, in order.
func (n *notes) all() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.said)
}

// between is how long after what happened then did.
func (n *notes) between(what, then string) time.Duration {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.at[then].Sub(n.at[what])
}

// mockTerminal opens a screen of cols x rows over a mock terminal of its own.
type mockTerminal struct {
	tui.Terminal

	cols, rows int
	notes      *notes
	opened     chan *mockScreen
}

func (m *mockTerminal) Open(context.Context) (tcell.Screen, error) {
	mt := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(m.cols), Y: vt.Row(m.rows)}, vt.MockOptColors(1<<24))
	s, err := tcell.NewTerminfoScreenFromTty(mt, tcell.OptColors(1<<24))
	if err == nil {
		err = s.Init()
	}
	if err != nil {
		return nil, err
	}
	ms := &mockScreen{Screen: s, mt: mt, notes: m.notes, painted: make(chan struct{}, 1)}
	m.opened <- ms
	return ms, nil
}

// mockScreen tells that it is painted, and notes that it is restored.
type mockScreen struct {
	tcell.Screen

	mt      vt.MockTerm
	notes   *notes
	painted chan struct{}
}

func (m *mockScreen) Show() {
	m.Screen.Show()
	select {
	case m.painted <- struct{}{}:
	default:
	}
}

func (m *mockScreen) Fini() {
	m.notes.note("restored")
	m.Screen.Fini()
}

// how is what a test changes of a run: its environment besides the house's, and the live it is
// shown.
type how struct {
	env  []string
	wrap func(*fakeLive) live
}

// running is an office of a house's, which runs until it ends.
type running struct {
	t          *testing.T
	scr        *mockScreen
	live       *fakeLive
	cfg        tuios.Config
	notes      *notes
	ended      chan error
	cols, rows int
	over       bool
}

// opens runs an office of h's on a cols x rows screen with args besides the house's own, and
// returns once it is painted. It is quit at the end of the test, if it has not ended by then.
func (h *house) opens(cols, rows int, args ...string) *running {
	h.t.Helper()
	return h.opensSo(cols, rows, &how{}, args...)
}

func (h *house) opensSo(cols, rows int, so *how, args ...string) *running {
	h.t.Helper()
	ownLogs(h.t)
	r := &running{t: h.t, notes: &notes{}, ended: make(chan error, 1), cols: cols, rows: rows}
	term := &mockTerminal{cols: cols, rows: rows, notes: r.notes, opened: make(chan *mockScreen, 1)}
	started := make(chan *fakeLive, 1)
	of := &office{term: term, world: loadOffice, now: noonish(), start: func(ctx context.Context, cfg *tuios.Config) live {
		context.AfterFunc(ctx, func() { r.notes.note("canceled") })
		r.cfg = *cfg
		f := startFake(ctx, cfg)
		started <- f
		if so.wrap != nil {
			return so.wrap(f)
		}
		return f
	}}
	getenv := h.getenv(so.env...)
	args = append([]string{"--motion", "still"}, args...)
	o := options0(h.t, getenv, args...)
	go func() { r.ended <- run(&o, getenv, io.Discard, of) }()
	select {
	case r.scr = <-term.opened:
	case err := <-r.ended:
		h.t.Fatalf("it ends as it opens: %v", err)
	case <-time.After(patience):
		h.t.Fatal("it does not open")
	}
	h.t.Cleanup(func() {
		if !r.over {
			r.scr.mt.SendRaw([]byte("q"))
			_ = r.end()
		}
	})
	select {
	case r.live = <-started:
	case <-time.After(patience):
		h.t.Fatal("no live is started")
	}
	r.painted()
	return r
}

// noonish is a clock that has gone as far since it was made as time.Now has, from the latest
// noon: the light of the middle of a day, which no second changes, so that frames some seconds
// apart are lit alike whenever a test runs.
func noonish() func() time.Time {
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	if noon.After(now) {
		noon = noon.AddDate(0, 0, -1)
	}
	shift := noon.Sub(now)
	return func() time.Time { return time.Now().Add(shift) }
}

// painted waits for a frame.
func (r *running) painted() {
	r.t.Helper()
	select {
	case <-r.scr.painted:
	case <-time.After(patience):
		r.t.Fatal("it is not painted")
	}
}

// end waits for the run to end, and returns what it ended with.
func (r *running) end() error {
	r.t.Helper()
	select {
	case err := <-r.ended:
		r.over = true
		r.notes.note("ended")
		return err
	case <-time.After(patience):
		r.t.Fatal("it does not end")
		return nil
	}
}

func (r *running) resize(cols, rows int) {
	r.cols, r.rows = cols, rows
	r.scr.mt.SetSize(vt.Coord{X: vt.Col(cols), Y: vt.Row(rows)})
}

func (r *running) types(keys string) { r.scr.mt.SendRaw([]byte(keys)) }

// row is what row y reads.
func (r *running) row(y int) string {
	var b strings.Builder
	for x := range r.cols {
		c := r.scr.mt.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)}).C
		if c == "" {
			c = " "
		}
		b.WriteString(c)
	}
	return b.String()
}

func (r *running) footer() string { return r.row(r.rows - 1) }

// shows reports whether a row over the footer has text.
func (r *running) shows(text string) bool {
	for y := range r.rows - 1 {
		if strings.Contains(r.row(y), text) {
			return true
		}
	}
	return false
}

// until fails unless ok holds within patience, and then shows the screen.
func (r *running) until(what string, ok func() bool) {
	r.t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	for y := range r.rows {
		r.t.Logf("%2d %s", y, r.row(y))
	}
	r.t.Fatalf("no %s", what)
}

// cells are the cells of an area, as the screen has them.
func (r *running) cells(area image.Rectangle) []string {
	var out []string
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			c := r.scr.mt.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)})
			out = append(out, fmt.Sprintf("%s %v %v", c.C, c.S.Fg(), c.S.Bg()))
		}
	}
	return out
}

// settled waits until the screen holds still for a while.
func (r *running) settled() {
	r.t.Helper()
	whole := image.Rect(0, 0, r.cols, r.rows)
	last := r.cells(whole)
	for still, deadline := time.Now(), time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		now := r.cells(whole)
		if !slices.Equal(now, last) {
			last, still = now, time.Now()
		} else if time.Since(still) > 600*time.Millisecond {
			return
		}
	}
	r.t.Fatal("the screen does not hold still")
}
