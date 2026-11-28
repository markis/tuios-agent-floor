package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"golang.org/x/sys/unix"

	"tuios-office/internal/scene/world"
	"tuios-office/internal/tui"
	"tuios-office/internal/tuios"
)

// The program in a process of its own, on a pseudoterminal of the test's, with a home of its
// own: whatever panics, the terminal is as it was before, and the crash is told of.

const (
	// asProgram names what is wrong with a program that a test started.
	asProgram = "TUIOS_OFFICE_TEST_PROGRAM"
	// marker is what a panic must not say.
	marker = "Qz7Said"
	// patience bounds every wait for something that a program does: a hang guard, never a
	// verdict.
	patience = 30 * time.Second

	entersScreen, leavesScreen = "\x1b[?1049h", "\x1b[?1049l"
)

//go:noinline
func throwText(text string) { panic(text) }

// opener is a terminal that a program of a test's opens, and what follows that.
type opener struct {
	*tui.Terminal

	before, after func()
}

func (o *opener) Open(ctx context.Context) (tcell.Screen, error) {
	if o.before != nil {
		o.before()
	}
	s, err := o.Terminal.Open(ctx)
	if err == nil && o.after != nil {
		o.after()
	}
	return s, err
}

// failing has an office fail by its source, whose goroutine panics soon after it has started.
func failing(of *office) {
	of.start = func(ctx context.Context, cfg *tuios.Config) live {
		f := startFake(ctx, cfg)
		time.AfterFunc(300*time.Millisecond, f.crash)
		return f
	}
}

// program is what a program of a test's shows its office with.
func program(how string) *office {
	o := &opener{Terminal: &tui.Terminal{}}
	of := &office{term: o, world: world.Load, start: quietly}
	switch how {
	case "a goroutine of the source's":
		failing(of)
	case "the theme's load":
		of.world = func(string) (*world.World, error) { throwText(marker); return nil, errNotEnded }
	case "the terminal's opening":
		o.before = func() { throwText(marker) }
	case "the terminal's opening, once it is open":
		o.after = func() { throwText(marker) }
	case "the office":
		// A pack that cannot be painted, nil, is refused before the terminal opens (blueprint.Check);
		// a scene that cannot be read is met only as the office paints.
		of.start = func(ctx context.Context, cfg *tuios.Config) live { return unreadable{fakeLive: startFake(ctx, cfg)} }
	case "a goroutine that is not ours":
		o.after = func() { time.AfterFunc(300*time.Millisecond, func() { throwText("unrecovered") }) }
	case "signals at once":
		o.after = func() {
			time.AfterFunc(300*time.Millisecond, func() {
				// The run takes them, as one, and ends by itself.
				_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
				_ = syscall.Kill(os.Getpid(), syscall.SIGHUP)
			})
		}
	case "nothing, and it logs":
		says := func() {
			slog.Error(marker)
			slog.Info(marker)
			log.Print(marker)
		}
		o.before, o.after = says, func() {
			says()
			time.AfterFunc(300*time.Millisecond, func() {
				says()
				// The run takes it, and ends by itself.
				_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
			})
		}
	}
	return of
}

func TestMain(m *testing.M) {
	switch how := os.Getenv(asProgram); how {
	case "":
		m.Run()
	case "stoppable":
		beStoppable()
	case "stalled":
		beStalled()
	case "a parent":
		beAParent()
	case brokenTheme:
		beTheDockAndTheOpen()
	default:
		beTheProgram(how)
	}
}

// beTheProgram is the program, until it ends, or who started it does.
func beTheProgram(how string) {
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(4)
	}()
	os.Exit(command(nil, os.Getenv, os.Stderr, program(how)))
}

// ended is a program that did, and what it left: on its terminal, on stdout and stderr, and in
// its files.
type ended struct {
	code               int
	screen, out, shown string
	modeKept           bool
	crash, log         string
}

// onPTY runs the program of how until it ends.
func onPTY(t *testing.T, how string) ended {
	t.Helper()
	var shown bytes.Buffer
	e := onPTYSaying(t, how, &shown)
	e.shown = shown.String()
	return e
}

// onPTYSaying does, with what it says on stderr written to one of the test's own.
func onPTYSaying(t *testing.T, how string, stderr io.Writer) ended {
	t.Helper()
	p, dir := openPTY(t), t.TempDir()
	// A shell holds the terminal, and compares its mode: it is another's once its session ends.
	script := `was=$(stty -g </dev/tty); "$0" "$@"; code=$?; test "$was" = "$(stty -g </dev/tty)" && echo kept >&4; exit $code`
	cmd := exec.Command("/bin/sh", "-c", script, os.Args[0])
	cmd.Env = childEnv(t, dir, how)
	kept, keeps, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer kept.Close()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = &out, stderr, []*os.File{p.slave, keeps}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	if _, err = cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p.slave.Close()
	keeps.Close()
	screen := make(chan string, 1)
	go func() {
		// It fails with EIO once nobody has the other side open.
		text, _ := io.ReadAll(p.master)
		screen <- string(text)
	}()
	late := time.AfterFunc(patience, func() { _ = cmd.Process.Kill() })
	err = cmd.Wait()
	late.Stop()
	verdict, rerr := io.ReadAll(kept)
	if rerr != nil {
		t.Fatal(rerr)
	}
	state := filepath.Join(dir, "state", "tuios-office")
	e := ended{
		code: cmd.ProcessState.ExitCode(), screen: <-screen, out: out.String(), modeKept: string(verdict) == "kept\n",
		crash: fileText(t, filepath.Join(state, "crash.log")), log: fileText(t, filepath.Join(state, "tuios-office.log")),
	}
	if e.code < 0 {
		t.Fatalf("%s: %v: %v", how, err, stderr)
	}
	return e
}

func fileText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(text)
}

// pty is both sides of a pseudoterminal.
type pty struct{ master, slave *os.File }

func openPTY(t *testing.T) pty {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { master.Close() })
	fd := int(master.Fd())
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	err = errors.Join(err, unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0),
		unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: 60, Col: 200}))
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	return pty{master, slave}
}

// wantRestored fails unless the terminal is as it was: out of the alternate screen, where it
// was ever in it, and in its mode.
func (e *ended) wantRestored(t *testing.T, opened bool) {
	t.Helper()
	enters, leaves := strings.LastIndex(e.screen, entersScreen), strings.LastIndex(e.screen, leavesScreen)
	if !e.modeKept || opened != (enters >= 0) || leaves < enters {
		t.Errorf("mode kept %v, enters the screen at %d, and leaves it at %d", e.modeKept, enters, leaves)
	}
}

// wantCrash fails unless the program ended by a panic with text in throwText, or another that
// says so, which the terminal's user is told of, and the crash file once.
func (e *ended) wantCrash(t *testing.T, says ...string) {
	t.Helper()
	if e.code != 1 || e.out != "" {
		t.Errorf("exits with %d, %q on stdout", e.code, e.out)
	}
	if !strings.HasPrefix(e.shown, "tuios-office: crashed: ") || strings.Count(e.shown, "\n") != 1 ||
		!strings.Contains(e.shown, "state/tuios-office/crash.log") {
		t.Errorf("says %q", e.shown)
	}
	if n := strings.Count(e.crash, "panic with a "); n != 1 {
		t.Errorf("%d reports: %q", n, e.crash)
	}
	for _, text := range says {
		if !strings.Contains(e.crash, text) {
			t.Errorf("the report does not say %q: %q", text, e.crash)
		}
	}
	for what, text := range map[string]string{"stderr": e.shown, "the report": e.crash, "the screen": e.screen, "the log": e.log} {
		if strings.Contains(text, marker) {
			t.Errorf("%s says what the panic was with: %q", what, text)
		}
	}
}

func TestAPanicRestoresTheTerminalAndIsReported(t *testing.T) {
	t.Parallel()
	const thrown = "\ttuios-office/cmd/tuios-office.throwText (crash_test.go:"
	const crashed = "tuios-office/cmd/tuios-office.(*fakeLive).crash"
	for how, want := range map[string]struct {
		opened bool
		says   []string
	}{
		"a goroutine of the source's":             {true, []string{thrown, crashed, "panic with a string\n"}},
		"the theme's load":                        {false, []string{thrown, "tuios-office/cmd/tuios-office.show", "panic with a string\n"}},
		"the terminal's opening":                  {false, []string{thrown, "tuios-office/cmd/tuios-office.show", "panic with a string\n"}},
		"the terminal's opening, once it is open": {true, []string{thrown, "tuios-office/cmd/tuios-office.show", "panic with a string\n"}},
		"the office":                              {true, []string{"nil pointer dereference", "tui.(*App).Run"}},
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := onPTY(t, how)
			e.wantRestored(t, want.opened)
			e.wantCrash(t, want.says...)
		})
	}
}

// Who read what it says has left, as a pager that was quit: the report is written all the same, and
// the program ends as by any crash.
func TestACrashIsReportedThoughNobodyReadsWhatItSays(t *testing.T) {
	t.Parallel()
	for how, opened := range map[string]bool{"a goroutine of the source's": true, "the theme's load": false, "the office": true} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			reader.Close()
			defer writer.Close()
			e := onPTYSaying(t, how, writer)
			e.wantRestored(t, opened)
			if n := strings.Count(e.crash, "panic with a "); e.code != 1 || e.out != "" || n != 1 {
				t.Errorf("exits with %d, %q on stdout, and left %d reports: %q", e.code, e.out, n, e.crash)
			}
		})
	}
}

// Signals that come at once are one request: the run ends by itself, which restores the terminal.
func TestSignalsAtOnceEndTheRun(t *testing.T) {
	t.Parallel()
	e := onPTY(t, "signals at once")
	e.wantRestored(t, true)
	if e.code != 0 || e.out != "" || e.shown != "" || e.crash != "" {
		t.Errorf("exits with %d, %q, %q, %q", e.code, e.out, e.shown, e.crash)
	}
}

// One in a goroutine that is none of ours is the runtime's to tell of: it ends the process at
// once. The trace is saved. The terminal is left as it was, which is known, and no promise.
func TestACrashThatIsNotOursLeavesItsTrace(t *testing.T) {
	t.Parallel()
	e := onPTY(t, "a goroutine that is not ours")
	if e.code != 2 || !strings.Contains(e.crash, "goroutine ") || !strings.Contains(e.crash, "tuios-office/cmd/tuios-office.throwText") {
		t.Errorf("exits with %d, and left %q", e.code, e.crash)
	}
}

// What is logged, before the screen is open and after, is in the log, where it is bad enough, and
// nowhere else.
func TestWhatIsLoggedReachesNoTerminal(t *testing.T) {
	t.Parallel()
	e := onPTY(t, "nothing, and it logs")
	e.wantRestored(t, true)
	if e.code != 0 || e.out != "" || e.shown != "" || strings.Contains(e.screen, marker) {
		t.Errorf("exits with %d, %q on stdout, %q on stderr, the marker on the screen: %v",
			e.code, e.out, e.shown, strings.Contains(e.screen, marker))
	}
	if n := strings.Count(e.log, "level=ERROR msg="+marker); n != 3 || strings.Count(e.log, marker) != 3 {
		t.Errorf("%d lines: %q", n, e.log)
	}
	if e.crash != "" {
		t.Errorf("crashes: %q", e.crash)
	}
}
