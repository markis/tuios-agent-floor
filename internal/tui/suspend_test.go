package tui

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/pix"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// What is done around a stop.

// hookBound is how long a hook that hangs may hold a stop up: its 300 ms, and what a busy machine
// adds to that. The fastest of hookTries is judged.
const (
	hookBound = 900 * time.Millisecond
	hookTries = 3
)

// stopping is an app on a screen that records, of which only what a stop is made of is looked at.
type stopping struct {
	*recordingScreen

	app *App
}

// until is how long after what the next came.
func (s *stopping) until(what string) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.Index(s.calls, what)
	return s.at[i+1].Sub(s.at[i])
}

// newStopping is one that frames of another color each are painted on.
func newStopping(t *testing.T, wrap func(tcell.Screen) tcell.Screen) *stopping {
	t.Helper()
	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	s := &stopping{recordingScreen: &recordingScreen{Screen: inner}}
	scr := tcell.Screen(s.recordingScreen)
	if wrap != nil {
		scr = wrap(scr)
	}
	frames := uint8(0)
	s.app = NewApp(scr, func(cols, rows int, _ time.Time) Frame {
		s.record("frame")
		frames++
		return Frame{Pixels: pix.NewBuffer(cols, rows*2, pix.RGB{R: frames}), OK: true}
	}, time.Now)
	s.app.stop = func() { s.record("stop") }
	return s
}

// does is a hook that is recorded.
func (s *stopping) does(what string) func() { return func() { s.record(what) } }

// from is what came from what on, with every cell that was put left out.
func (s *stopping) from(what string) string {
	var seq []string
	for _, c := range s.log() {
		if c != "Put" && (len(seq) > 0 || c == what) {
			seq = append(seq, c)
		}
	}
	return strings.Join(seq, " ")
}

// runs has the app run, on a Ctrl+Z and for as many frames after it, and returns what Run does.
func (s *stopping) runs(t *testing.T, frames int) error {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.app.Run(ctx) }()
	s.app.s.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModNone)
	deadline := time.After(patience)
	for {
		if strings.Count(s.from("Resume"), "frame") >= frames {
			cancel()
		}
		select {
		case err := <-done:
			return err
		case <-deadline:
			t.Fatalf("Run goes on: %s", s.from("Suspend"))
		case <-time.After(time.Millisecond):
		}
	}
}

func TestOnSuspendIsCalledAroundTheStop(t *testing.T) {
	for name, c := range map[string]struct {
		before, after bool
		want          string
	}{
		"both":   {true, true, "Suspend before stop Resume after Sync frame"},
		"before": {true, false, "Suspend before stop Resume Sync frame"},
		"after":  {false, true, "Suspend stop Resume after Sync frame"},
		"none":   {false, false, "Suspend stop Resume Sync frame"},
	} {
		s := newStopping(t, nil)
		var before, after func()
		if c.before {
			before = s.does("before")
		}
		if c.after {
			after = s.does("after")
		}
		s.app.OnSuspend(before, after)
		if err := s.runs(t, 1); err != nil {
			t.Errorf("%s: Run = %v", name, err)
		}
		if got := s.from("Suspend"); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

// The terminal is the shell's as before is called, and the office's again as after is.
func TestOnSuspendKnowsWhoHasTheTerminal(t *testing.T) {
	term := &Terminal{taken: true}
	s := newStopping(t, func(inner tcell.Screen) tcell.Screen { return &openedScreen{Screen: inner, term: term} })
	var before, stopped, after bool
	taken := func(to *bool) func() {
		return func() {
			term.mu.Lock()
			defer term.mu.Unlock()
			*to = term.taken
		}
	}
	before, stopped = true, true
	s.app.stop = taken(&stopped)
	s.app.OnSuspend(taken(&before), taken(&after))
	if err := s.runs(t, 1); err != nil {
		t.Error(err)
	}
	if before || stopped || !after {
		t.Errorf("the terminal is the office's as before is called: %v, as it stops: %v, as after is called: %v", before, stopped, after)
	}
}

// Each Ctrl+Z is one, and a key that is none of it is none.
func TestOnSuspendIsCalledForEachStop(t *testing.T) {
	s := newStopping(t, nil)
	var before, after atomic.Int32
	s.app.OnSuspend(func() { before.Add(1) }, func() { after.Add(1) })
	for i := range int32(3) {
		if err := s.app.suspend(context.Background()); err != nil {
			t.Fatal(err)
		}
		if before.Load() != i+1 || after.Load() != i+1 {
			t.Errorf("after %d stops they were called %d and %d times", i+1, before.Load(), after.Load())
		}
	}
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, "z", tcell.ModNone), tcell.NewEventKey(tcell.KeyRune, "p", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyCtrlL, "", tcell.ModNone),
	} {
		if _, err := s.app.handleKey(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if before.Load() != 3 || after.Load() != 3 {
		t.Errorf("without a stop they were called %d and %d times", before.Load(), after.Load())
	}
}

// One that hangs is left behind: it holds up neither the stop nor the frames after it for longer
// than its bound, and the other is called all the same.
func TestAHookThatHangsIsLeftBehind(t *testing.T) {
	if hookWait != 300*time.Millisecond {
		t.Errorf("a hook is waited for %v", hookWait)
	}
	for _, which := range []string{"before", "after"} {
		least := time.Hour
		for range hookTries {
			s := newStopping(t, nil)
			release := make(chan struct{})
			hooks := map[string]func(){"before": s.does("before"), "after": s.does("after")}
			does := hooks[which]
			hooks[which] = func() { does(); <-release }
			s.app.OnSuspend(hooks["before"], hooks["after"])
			if err := s.runs(t, 3); err != nil {
				t.Errorf("%s: Run = %v", which, err)
			}
			if got := s.from("Suspend"); !strings.HasPrefix(got, "Suspend before stop Resume after Sync frame") {
				t.Errorf("%s: %s", which, got)
			}
			least = min(least, s.until(which))
			close(release)
		}
		if least < hookWait-time.Millisecond || least > hookBound {
			t.Errorf("%s held up what comes after it for %v", which, least)
		}
	}
}

// A panic in either is the run's, once it has stopped and been continued as ever.
func TestAPanicInAHookIsRuns(t *testing.T) {
	for _, which := range []string{"before", "after"} {
		s := newStopping(t, nil)
		hooks := map[string]func(){"before": s.does("before"), "after": s.does("after")}
		does := hooks[which]
		hooks[which] = func() { does(); throwText(marker) }
		s.app.OnSuspend(hooks["before"], hooks["after"])
		path := crashFile(t)
		wantReported(t, Guard(s.app.s, Crash{File: path}, func() error { return s.runs(t, 1) }))
		wantReport(t, path, "tui.TestAPanicInAHookIsRuns")
		if got := s.from("Suspend"); !strings.HasPrefix(got, "Suspend before stop Resume after") || strings.Contains(got, "frame") {
			t.Errorf("%s: %s", which, got)
		}
	}
}

// failingResume cannot be resumed.
type failingResume struct{ tcell.Screen }

func (*failingResume) Resume() error { return errPlain }

// However a run ends after it, it is told of.
func TestAPanicInAHookIsNotLostWithTheRun(t *testing.T) {
	throws := func() { throwText(marker) }
	s := newStopping(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	s.app.stop = cancel
	s.app.OnSuspend(throws, nil)
	wantPanic(t, s.app.suspend(ctx))

	s = newStopping(t, func(inner tcell.Screen) tcell.Screen { return &failingResume{inner} })
	s.app.OnSuspend(throws, s.does("after"))
	err := s.app.suspend(context.Background())
	wantPanic(t, err)
	if !errors.Is(err, errPlain) || slices.Contains(s.log(), "after") {
		t.Errorf("%v, after %v", err, s.log())
	}
}

// Late, it is the process's end, as any in a goroutine that nobody waits for.
func TestAPanicInAHookThatWasLeftBehindEndsTheProcess(t *testing.T) {
	term, log, l, path := lostTerminal(t)
	term.undo, term.taken = log.undo, true
	release := make(chan struct{})
	s := newStopping(t, func(inner tcell.Screen) tcell.Screen { return &openedScreen{Screen: inner, term: term} })
	s.app.OnSuspend(func() { <-release; throwText(marker) }, nil)
	if err := s.app.suspend(context.Background()); err != nil {
		t.Fatal(err)
	}
	close(release)
	l.wantLeft(t)
	wantReport(t, path, "tui.TestAPanicInAHookThatWasLeftBehindEndsTheProcess")
}

// hungHandBack neither suspends nor says that it cannot.
type hungHandBack struct {
	tcell.Screen

	release chan struct{}
	err     error
}

func (h *hungHandBack) Suspend() error {
	if h.err == nil {
		<-h.release
	}
	return h.err
}

// Where the terminal is not handed back there is no stop, and none of this.
func TestOnSuspendIsNotCalledWithoutAStop(t *testing.T) {
	for name, failure := range map[string]error{"hangs": nil, "fails": errPlain} {
		release := make(chan struct{})
		s := newStopping(t, func(inner tcell.Screen) tcell.Screen {
			return &hungHandBack{Screen: inner, release: release, err: failure}
		})
		s.app.OnSuspend(s.does("before"), s.does("after"))
		if err := s.app.suspend(context.Background()); err == nil {
			t.Errorf("%s: it was suspended", name)
		}
		if log := s.log(); slices.Contains(log, "before") || slices.Contains(log, "after") || slices.Contains(log, "stop") {
			t.Errorf("%s: %v", name, log)
		}
		close(release)
	}
}

// A run that ended while it was stopped takes nothing back: there is no next frame.
func TestOnSuspendTakesNothingBackForARunThatEnded(t *testing.T) {
	s := newStopping(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	s.app.stop = func() { s.record("stop"); cancel() }
	s.app.OnSuspend(s.does("before"), s.does("after"))
	if err := s.app.Run(stoppedBy(ctx, s.app)); err != nil {
		t.Error(err)
	}
	if got := s.from("Suspend"); got != "Suspend before stop" {
		t.Error(got)
	}
}

// Nor is one stopped that was told to end while it got ready to.
func TestARunThatIsToldToEndIsNotStopped(t *testing.T) {
	for _, hangs := range []bool{false, true} {
		s := newStopping(t, nil)
		ctx, cancel := context.WithCancel(context.Background())
		release := make(chan struct{})
		s.app.OnSuspend(func() {
			s.record("before")
			cancel()
			if hangs {
				<-release
			}
		}, s.does("after"))
		if err := s.app.Run(stoppedBy(ctx, s.app)); err != nil {
			t.Error(err)
		}
		if got := s.from("Suspend"); got != "Suspend before" {
			t.Errorf("hangs %v: %s", hangs, got)
		}
		close(release)
	}

	// What its end is not told of is told all the same.
	s := newStopping(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	s.app.OnSuspend(func() { cancel(); throwText(marker) }, nil)
	wantPanic(t, s.app.suspend(ctx))
	if slices.Contains(s.log(), "stop") {
		t.Error("it was stopped")
	}
}

// stoppedBy is ctx, with a Ctrl+Z typed.
func stoppedBy(ctx context.Context, a *App) context.Context {
	go func() { a.s.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModNone) }()
	return ctx
}

// A process that could not be stopped, as one in an orphaned group, goes on, and takes back what
// it let go.
func TestOnSuspendTakesBackWhereThereWasNoStop(t *testing.T) {
	s := newStopping(t, nil)
	s.app.stop = func() {}
	s.app.OnSuspend(s.does("before"), s.does("after"))
	if err := s.runs(t, 1); err != nil {
		t.Error(err)
	}
	if got := s.from("Suspend"); !strings.HasPrefix(got, "Suspend before Resume after Sync frame") {
		t.Error(got)
	}
}

// ---- in a process that stops ----

// beStopped is a program that shows an office, types Ctrl+Z to it at each SIGUSR1, and says what
// becomes of it.
func beStopped(how string) {
	endsWithItsParent()
	time.AfterFunc(2*patience, func() { os.Exit(5) })
	mt := vt.NewMockTerm(vt.MockOptSize{X: 20, Y: 10}, vt.MockOptColors(1<<24))
	inner, err := tcell.NewTerminfoScreenFromTty(mt, screenOptions()...)
	if err == nil {
		err = inner.Init()
	}
	if err != nil {
		panic(err)
	}
	says := func(what string) { fmt.Fprintln(os.Stdout, what) }
	var frames atomic.Int32
	app := NewApp(&loudScreen{Screen: inner, says: says}, func(cols, rows int, _ time.Time) Frame {
		if frames.Add(1) == 1 {
			says("frame")
		}
		return Frame{Pixels: pix.NewBuffer(cols, rows*2, pix.RGB{R: 1}), OK: true}
	}, time.Now)
	app.OnSuspend(func() {
		says("before")
		if how == "hangs" {
			select {}
		}
	}, func() {
		frames.Store(0)
		says("after")
	})
	keys := make(chan os.Signal, 8)
	signal.Notify(keys, syscall.SIGUSR1)
	go func() {
		for range keys {
			inner.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModNone)
		}
	}()
	if err := app.Run(context.Background()); err != nil {
		panic(err)
	}
}

// loudScreen says how it is suspended and resumed, which tcell's mock terminal races at.
type loudScreen struct {
	tcell.Screen

	says func(string)
}

func (l *loudScreen) Suspend() error { l.says("suspend"); return nil }
func (l *loudScreen) Resume() error  { l.says("resume"); return nil }

// stopped is such a program, as its parent sees it.
type stopped struct {
	t     *testing.T
	cmd   *exec.Cmd
	lines chan string
}

func startStopped(t *testing.T, how string, attr *syscall.SysProcAttr) *stopped {
	t.Helper()
	p := &stopped{t: t, cmd: child(t, how), lines: make(chan string, 64)}
	p.cmd.SysProcAttr = attr
	p.cmd.Stderr = os.Stderr
	out, err := p.cmd.StdoutPipe()
	if err == nil {
		err = p.cmd.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		defer close(p.lines)
		for said := bufio.NewScanner(out); said.Scan(); {
			p.lines <- said.Text()
		}
	}()
	t.Cleanup(func() {
		_ = p.cmd.Process.Kill() // of a stopped one too
		for range p.lines {      // which Wait must not cut short
		}
		_ = p.cmd.Wait()
	})
	return p
}

// says fails unless what it says next is want, line by line.
func (p *stopped) says(want ...string) {
	p.t.Helper()
	for _, line := range want {
		select {
		case got := <-p.lines:
			if got != line {
				p.t.Fatalf("it says %q, want %q", got, line)
			}
		case <-time.After(patience):
			p.t.Fatalf("it does not say %q", line)
		}
	}
}

func (p *stopped) saysNothing() {
	p.t.Helper()
	select {
	case got := <-p.lines:
		p.t.Fatalf("it says %q", got)
	case <-time.After(5 * FrameInterval):
	}
}

func (p *stopped) signal(sig syscall.Signal) {
	p.t.Helper()
	if err := p.cmd.Process.Signal(sig); err != nil {
		p.t.Fatal(err)
	}
}

// stops waits until it is stopped, or is not any more.
func (p *stopped) stops(want bool) {
	p.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", p.cmd.Process.Pid))
		if err != nil {
			p.t.Fatal(err)
		}
		// Past its name, which may hold anything.
		if is := bytes.HasPrefix(stat[bytes.LastIndexByte(stat, ')')+1:], []byte(" T")); is == want {
			return
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("stopped is not %v: %s", want, stat)
		}
		time.Sleep(time.Millisecond)
	}
}

// A process that stops by Ctrl+Z, for as long as it is left so, and is continued.
func TestAProcessStopsByCtrlZ(t *testing.T) {
	if how := os.Getenv(asChild); how != "" {
		beStopped(how)
	}
	for _, how := range []string{"stops", "hangs"} {
		p := startStopped(t, how, &syscall.SysProcAttr{Setpgid: true})
		p.says("frame")
		for range 2 {
			p.signal(syscall.SIGUSR1)
			p.says("suspend", "before")
			p.stops(true)
			p.saysNothing()
			p.signal(syscall.SIGCONT)
			p.says("resume", "after", "frame")
			p.stops(false)
		}
	}
}

// One in an orphaned process group, which the kernel does not stop, is not held up.
func TestAProcessInAnOrphanedGroupGoesOn(t *testing.T) {
	if how := os.Getenv(asChild); how != "" {
		beStopped(how)
	}
	p := startStopped(t, "stops", &syscall.SysProcAttr{Setsid: true})
	p.says("frame")
	for range 2 {
		p.signal(syscall.SIGUSR1)
		p.says("suspend", "before", "resume", "after", "frame")
	}
}

// A stop from outside is no Ctrl+Z, whatever it is at: nothing is let go by it, and it goes on
// where it was. Nor is being continued without a stop anything.
func TestAProcessThatIsStoppedFromOutsideGoesOn(t *testing.T) {
	if how := os.Getenv(asChild); how != "" {
		beStopped(how)
	}
	p := startStopped(t, "stops", &syscall.SysProcAttr{Setpgid: true})
	p.says("frame")
	for range 3 {
		p.signal(syscall.SIGCONT)
	}
	for range 2 {
		p.signal(syscall.SIGSTOP)
		p.stops(true)
		p.signal(syscall.SIGCONT)
		p.stops(false)
	}
	p.saysNothing()

	// While it is stopped by Ctrl+Z.
	p.signal(syscall.SIGUSR1)
	p.says("suspend", "before")
	p.stops(true)
	p.signal(syscall.SIGSTOP)
	p.stops(true)
	p.signal(syscall.SIGCONT)
	p.says("resume", "after", "frame")

	// As it hands over to the stop: between its bound and the stop.
	p.signal(syscall.SIGUSR1)
	p.says("suspend", "before")
	p.signal(syscall.SIGSTOP)
	p.stops(true)
	p.signal(syscall.SIGCONT)
	// It may have been on its way to its own stop, which is continued in turn.
	resumed := false
	for !resumed {
		select {
		case got := <-p.lines:
			if resumed = got == "resume"; !resumed {
				t.Fatalf("it says %q", got)
			}
		case <-time.After(50 * time.Millisecond):
			p.signal(syscall.SIGCONT)
		}
	}
	p.says("after", "frame")
}
