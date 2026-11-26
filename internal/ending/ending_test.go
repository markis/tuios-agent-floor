package ending

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// patience bounds every wait for something that a watch does: a hang guard, never a verdict.
const patience = 30 * time.Second

var endings = []syscall.Signal{syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP}

// handled has this process take the endings, so that one that a watch does not take does
// nothing.
func handled(t *testing.T) <-chan os.Signal {
	t.Helper()
	taken := make(chan os.Signal, 64)
	for _, sig := range endings {
		signal.Notify(taken, sig)
	}
	t.Cleanup(func() { signal.Stop(taken) })
	return taken
}

// signaled is this process having been sent a signal that it handles.
func signaled(t *testing.T, taken <-chan os.Signal, sig syscall.Signal) {
	t.Helper()
	if err := syscall.Kill(os.Getpid(), sig); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-taken:
		if got != sig {
			t.Fatalf("premise: %v came, not %v", got, sig)
		}
	case <-time.After(patience):
		t.Fatalf("premise: %v did not come", sig)
	}
}

// clock is a clock that a test moves.
type clock struct {
	mu sync.Mutex
	at time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// watched is a watch that runs, and what it did: ended is told of the signal that ended the run.
type watched struct {
	ended chan os.Signal
	over  chan struct{}
	ends  atomic.Int32
	codes chan int
	stop  func()
	clock *clock
}

func watch(t *testing.T) *watched {
	t.Helper()
	sigs, stop := Signals()
	w := &watched{
		ended: make(chan os.Signal, 8), over: make(chan struct{}), codes: make(chan int, 8), stop: stop, clock: &clock{at: time.Now()},
	}
	go func() {
		defer close(w.over)
		Heed(sigs, w.clock.now, func(first os.Signal) { w.ends.Add(1); w.ended <- first }, func(code int) { w.codes <- code })
	}()
	t.Cleanup(func() {
		stop()
		<-w.over
	})
	return w
}

// hasEnded waits for the run to be ended, by one of sigs.
func (w *watched) hasEnded(t *testing.T, sigs ...syscall.Signal) {
	t.Helper()
	select {
	case first := <-w.ended:
		if !slices.ContainsFunc(sigs, func(sig syscall.Signal) bool { return sig == first }) {
			t.Errorf("the run is ended by %v, not one of %v", first, sigs)
		}
	case <-time.After(patience):
		t.Fatalf("%v do not end the run", sigs)
	}
}

// wantNoExit fails if the process was ended by any signal so far, or the run more than once.
func (w *watched) wantNoExit(t *testing.T, what string) {
	t.Helper()
	w.stop()
	<-w.over
	if n := w.ends.Load(); len(w.codes) != 0 || n != 1 {
		t.Errorf("%s: it exits %d times, and the run is ended %d times", what, len(w.codes), n)
	}
}

// The first of them ends the run, and is all it takes: the process is not exited.
func TestTheFirstSignalEndsTheRun(t *testing.T) {
	taken := handled(t)
	for _, sig := range endings {
		w := watch(t)
		signaled(t, taken, sig)
		w.hasEnded(t, sig)
		w.wantNoExit(t, sig.String())
	}
}

// A run that a hangup ends is ended by that: the terminal closed, and its input fails then too. What
// else ends one is no cause of its own.
func TestAHangupIsTheCauseOfItsEnd(t *testing.T) {
	t.Parallel()
	for _, sig := range endings {
		if cause := CauseOf(sig); errors.Is(cause, ErrHangup) != (sig == syscall.SIGHUP) || sig != syscall.SIGHUP && cause != nil {
			t.Errorf("%v: %v", sig, cause)
		}
	}
	if AtOnce != 250*time.Millisecond {
		t.Errorf("the window is %v", AtOnce)
	}
}

// sent is this process having been sent signals at once, all of which it has taken.
func sent(t *testing.T, taken <-chan os.Signal, sigs ...syscall.Signal) {
	t.Helper()
	for _, sig := range sigs {
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
	}
	// Two of a kind that come at once may be one.
	want := map[os.Signal]bool{}
	for _, sig := range sigs {
		want[sig] = true
	}
	for len(want) > 0 {
		select {
		case got := <-taken:
			delete(want, got)
		case <-time.After(patience):
			t.Fatalf("premise: %v did not come", want)
		}
	}
}

// Those that come at once are one request, however many, and in whichever order they are
// delivered, which is by their numbers: a service's end sends a hangup with a termination.
func TestSignalsAtOnceAreOneRequest(t *testing.T) {
	taken := handled(t)
	for _, sigs := range [][]syscall.Signal{
		{syscall.SIGTERM, syscall.SIGHUP},
		{syscall.SIGHUP, syscall.SIGTERM},
		{syscall.SIGHUP, syscall.SIGHUP},
		{syscall.SIGINT, syscall.SIGINT},
		{syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGHUP},
	} {
		for range 20 {
			w := watch(t)
			sent(t, taken, sigs...)
			w.hasEnded(t, sigs...)
			w.wantNoExit(t, fmt.Sprint(sigs))
			for len(taken) > 0 {
				<-taken // a second of a kind
			}
		}
	}
}

// The same of one that comes just in time.
func TestASignalWithinTheWindowIsTheSameRequest(t *testing.T) {
	taken := handled(t)
	for _, later := range endings {
		w := watch(t)
		signaled(t, taken, syscall.SIGTERM)
		w.hasEnded(t, syscall.SIGTERM)
		w.clock.advance(250 * time.Millisecond)
		signaled(t, taken, later)
		w.wantNoExit(t, later.String())
	}
}

// A later one says that the run has not ended by itself, and is the process's end, with the
// status a shell gives the signal. A hangup is none, whatever came first, and however late: a
// terminal that closes sends two, its shell's and the kernel's.
func TestALaterSignalExitsUnlessItIsAHangup(t *testing.T) {
	taken := handled(t)
	for _, hangups := range []int{0, 1, 3} {
		for _, first := range endings {
			for _, later := range endings {
				if later == syscall.SIGHUP {
					continue
				}
				w := watch(t)
				signaled(t, taken, first)
				w.hasEnded(t, first)
				w.clock.advance(250*time.Millisecond + 1)
				for range hangups {
					signaled(t, taken, syscall.SIGHUP)
				}
				signaled(t, taken, later)
				select {
				case code := <-w.codes:
					if code != 128+int(later) {
						t.Errorf("%v after %v and %d hangups: it exits with %d", later, first, hangups, code)
					}
				case <-time.After(patience):
					t.Fatalf("%v after %v and %d hangups does nothing", later, first, hangups)
				}
				w.stop()
				if n := w.ends.Load(); n != 1 {
					t.Errorf("%v, %d hangups and %v: the run was ended %d times", first, hangups, later, n)
				}
			}
		}
	}
}

// The window is the first signal's: those within it do not make it any longer.
func TestTheWindowDoesNotMove(t *testing.T) {
	taken := handled(t)
	w := watch(t)
	signaled(t, taken, syscall.SIGINT)
	w.hasEnded(t, syscall.SIGINT)
	for range 2 {
		w.clock.advance(125 * time.Millisecond)
		signaled(t, taken, syscall.SIGINT)
		time.Sleep(time.Millisecond)
	}
	if len(w.codes) != 0 {
		t.Fatalf("it exits with %d within the window", <-w.codes)
	}
	w.clock.advance(time.Millisecond)
	signaled(t, taken, syscall.SIGINT)
	select {
	case code := <-w.codes:
		if code != 128+int(syscall.SIGINT) {
			t.Errorf("it exits with %d", code)
		}
	case <-time.After(patience):
		t.Fatal("a signal after the window does nothing")
	}
}

// However many hangups come, the run is left to end by itself.
func TestHangupsAloneExitNothing(t *testing.T) {
	taken := handled(t)
	w := watch(t)
	for range 20 {
		signaled(t, taken, syscall.SIGHUP)
		w.clock.advance(time.Second)
	}
	w.wantNoExit(t, "hangups")
}

// Once it is stopped, however often, what comes is not a watch's.
func TestAWatchThatIsStoppedTakesNothing(t *testing.T) {
	taken := handled(t)
	for _, ended := range []bool{false, true} {
		w := watch(t)
		if ended {
			signaled(t, taken, syscall.SIGTERM)
			<-w.ended
		}
		for range 3 {
			w.stop()
		}
		select {
		case <-w.over:
		case <-time.After(patience):
			t.Fatal("it goes on")
		}
		signaled(t, taken, syscall.SIGTERM)
		signaled(t, taken, syscall.SIGTERM)
		if len(w.codes) != 0 || w.ends.Load() > 1 {
			t.Errorf("ended %v: it took what came after it was stopped", ended)
		}
	}
}

// asChild says that this process is a watch that a test started.
const asChild = "ENDING_TEST_CHILD"

// beAWatch says that it is ready, and then what it was told of, until it is ended.
func beAWatch() {
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(4)
	}()
	sigs, _ := Signals()
	over := make(chan struct{})
	go Heed(sigs, time.Now, func(os.Signal) { close(over) }, os.Exit)
	fmt.Fprintln(os.Stdout, "ready")
	<-over
	fmt.Fprintln(os.Stdout, "ended")
	os.Exit(0)
}

// Under nohup a hangup is ignored from the start, and stays so. What else ends a run still does.
func TestAHangupThatIsIgnoredAtTheStartStaysSo(t *testing.T) {
	if os.Getenv(asChild) != "" {
		beAWatch()
	}
	dir := t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", `trap "" HUP; exec "$0" "$@"`, os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = []string{
		asChild + "=1", "HOME=" + dir, "XDG_STATE_HOME=" + filepath.Join(dir, "state"), "XDG_RUNTIME_DIR=" + dir, "TMPDIR=" + dir,
	}
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	lines := make(chan string, 8)
	go func() {
		for said := bufio.NewScanner(out); said.Scan(); {
			lines <- said.Text()
		}
		close(lines)
	}()
	says := func(want string) {
		t.Helper()
		select {
		case got := <-lines:
			if got != want {
				t.Fatalf("it says %q, want %q", got, want)
			}
		case <-time.After(patience):
			t.Fatalf("it does not say %q", want)
		}
	}
	says("ready")
	for range 3 {
		if err := cmd.Process.Signal(syscall.SIGHUP); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case got := <-lines:
		t.Fatalf("a hangup had it say %q", got)
	case <-time.After(300 * time.Millisecond):
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	says("ended")
}
