package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/pix"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// countingScreen counts Fini calls so tests can see the screen was finalized once.
type countingScreen struct {
	tcell.Screen
	finis int
}

func (c *countingScreen) Fini() {
	c.finis++
	c.Screen.Fini()
}

func newCountingScreen(t *testing.T) *countingScreen {
	t.Helper()
	s, _ := newTestScreen(t, 2, 2)
	return &countingScreen{Screen: s}
}

func TestTrueColorWithoutColorterm(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("COLORTERM", "")
	// The mock terminal itself must accept 24-bit SGR, or it drops the colors.
	mt := vt.NewMockTerm(vt.MockOptSize{X: 2, Y: 2}, vt.MockOptColors(1<<24))
	s, err := tcell.NewTerminfoScreenFromTty(mt, screenOptions()...)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	if got := s.Colors(); got != 1<<24 {
		t.Fatalf("Colors() = %d, want %d", got, 1<<24)
	}

	buf := pix.NewBuffer(1, 2, pix.RGB{R: 1, G: 2, B: 3})
	Flush(s, buf, 1)
	s.Show()

	// The mock terminal parses the screen's output asynchronously.
	var cell vt.Cell
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if cell = mt.GetCell(vt.Coord{X: 0, Y: 0}); cell.C == "▀" {
			break
		}
	}
	if cell.C != "▀" {
		t.Fatalf("mock cell = %q, want half block", cell.C)
	}
	if got, want := rgbOf(cell.S.Fg()), (pix.RGB{R: 1, G: 2, B: 3}); got != want {
		t.Errorf("mock fg = %v, want %v", got, want)
	}
	if got, want := rgbOf(cell.S.Bg()), (pix.RGB{R: 1, G: 2, B: 3}); got != want {
		t.Errorf("mock bg = %v, want %v", got, want)
	}
}

func TestGuardRestoresOnPanic(t *testing.T) {
	s := newCountingScreen(t)
	path := crashFile(t)

	err := Guard(s, Crash{File: path}, func() error { panic(errPlain) })
	if err == nil || !strings.Contains(err.Error(), "panic with a *errors.errorString") {
		t.Fatalf("err = %v, want one that names its type", err)
	}
	if s.finis != 1 {
		t.Errorf("Fini called %d times, want 1", s.finis)
	}
	log, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("read crash log: %v", rerr)
	}
	if !strings.Contains(string(log), "*errors.errorString") || !strings.Contains(string(log), "tui.TestGuardRestoresOnPanic") {
		t.Errorf("crash log lacks the type or the frames:\n%s", log)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("crash.log mode = %v, want 0600", fi.Mode().Perm())
	}
}

// Each crash is added below the earlier ones, headed by when it happened.
func TestCrashLogKeepsEarlierEntries(t *testing.T) {
	path := crashFile(t)
	before := time.Now().Truncate(time.Second)
	for _, v := range []any{errPlain, 7} {
		if err := Guard(newCountingScreen(t), Crash{File: path}, func() error { panic(v) }); err == nil {
			t.Fatalf("%v: no error", v)
		}
	}
	after := time.Now()

	log, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(log)
	first, second := strings.Index(text, "panic with a *errors.errorString"), strings.Index(text, "panic with a int")
	if first < 0 || second < first {
		t.Fatalf("entries at %d and %d, want both, oldest first:\n%s", first, second, text)
	}
	headers := crashTimes(t, text)
	if len(headers) != 2 {
		t.Fatalf("%d headed entries, want 2:\n%s", len(headers), text)
	}
	for _, at := range headers {
		if at.Before(before) || at.After(after) {
			t.Errorf("entry headed %v, want between %v and %v", at, before, after)
		}
	}
	if n := strings.Count(text, "tui.TestCrashLogKeepsEarlierEntries"); n < 2 {
		t.Errorf("%d stacks, want one per entry", n)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("crash.log mode = %v, %v, want 0600", fi.Mode().Perm(), err)
	}
}

// crashTimes is the time above each entry of a crash log's text.
func crashTimes(t *testing.T, text string) []time.Time {
	t.Helper()
	var times []time.Time
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "panic with a ") {
			continue
		}
		at, err := time.Parse(time.RFC3339, lines[max(i-1, 0)])
		if err != nil {
			t.Fatalf("no time above %q: %v", line, err)
		}
		times = append(times, at)
	}
	return times
}

var errPlain = errors.New("plain failure")

func TestGuardPassesError(t *testing.T) {
	s := newCountingScreen(t)
	path := crashFile(t)

	got := Guard(s, Crash{File: path}, func() error { return errPlain })
	if got != errPlain { //nolint:err113,errorlint // the error itself, unwrapped
		t.Fatalf("err = %v, want %v", got, errPlain)
	}
	if s.finis != 1 {
		t.Errorf("Fini called %d times, want 1", s.finis)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("crash.log exists or stat failed unexpectedly: %v", err)
	}
}

func TestGuardPanicSurvivesUnwritableCrashDir(t *testing.T) {
	s := newCountingScreen(t)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	says := &sayings{}
	err := Guard(s, Crash{File: filepath.Join(blocker, "sub", "crash.log"), Say: says.say}, func() error { panic(errPlain) })
	if !errors.Is(err, ErrCrashed) || !strings.Contains(err.Error(), "*errors.errorString") {
		t.Fatalf("err = %v, want one that names its type", err)
	}
	if lines := says.all(); len(lines) != 2 || !strings.HasPrefix(lines[1], "report not written: ") {
		t.Errorf("it says %q", lines)
	}
}

// hungFiniScreen never finishes Fini, and restores the terminal into out.
type hungFiniScreen struct {
	tcell.Screen
	release chan struct{}
	out     *strings.Builder
}

func (h *hungFiniScreen) Fini() { <-h.release }

func (h *hungFiniScreen) restoreTerminal() error { return undoTerminal(h.out, nil, func(error) {}) }

func (h *hungFiniScreen) lost(error) {}

func TestGuardSurvivesHungFini(t *testing.T) {
	inner, _ := newTestScreen(t, 2, 2)
	h := &hungFiniScreen{Screen: inner, release: make(chan struct{}), out: &strings.Builder{}}
	t.Cleanup(func() { close(h.release) })
	path := crashFile(t)

	start := time.Now()
	err := Guard(h, Crash{File: path}, func() error { panic(errPlain) })
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("Guard took %v with a hung Fini", took)
	}
	if err == nil || !strings.Contains(err.Error(), "*errors.errorString") {
		t.Fatalf("err = %v, want one that names its type", err)
	}
	if _, rerr := os.ReadFile(path); rerr != nil {
		t.Errorf("crash log not written: %v", rerr)
	}
	// Spelled out from tcell's constants (tscreen.go engageLocked and
	// disengageFinish), in its teardown order.
	want := []string{
		"\x1b[?2026l", "\x1b[?2048l", "\x1b[?25h", "\x1b[?1l\x1b>", "\x1b[m", "\x1b[?7h",
		"\x1b[?9001l", "\x1b[=0u", "\x1b[>4;0m", "\x1b[H\x1b[J", "\x1b[?1049l",
		"\x1b[?1000l", "\x1b[?1002l", "\x1b[?1003l", "\x1b[?1006l", "\x1b[?1016l",
		"\x1b[?2004l", "\x1b[?1004l",
	}
	out := h.out.String()
	prev := -1
	for _, seq := range want {
		i := strings.Index(out, seq)
		if i < 0 {
			t.Errorf("undo output lacks %q", seq)
			continue
		}
		if i < prev {
			t.Errorf("undo output has %q out of teardown order", seq)
		}
		prev = i
	}
}
