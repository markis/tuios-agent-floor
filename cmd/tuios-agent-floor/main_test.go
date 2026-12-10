package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/tui"
)

func env(kv ...string) func(string) string {
	return func(k string) string {
		for i := 0; i+1 < len(kv); i += 2 {
			if kv[i] == k {
				return kv[i+1]
			}
		}
		return ""
	}
}

// ownEnv is an environment of kv, and for what kv leaves out, a home and a runtime, state and
// config directory of the test's own: no path of the owner's, and never the owner's TUIOS_SOCKET.
func ownEnv(t *testing.T, kv ...string) func(string) string {
	t.Helper()
	dir := t.TempDir()
	return env(append(kv, "HOME", filepath.Join(dir, "home"), "XDG_RUNTIME_DIR", dir,
		"XDG_STATE_HOME", filepath.Join(dir, "state"), "XDG_CONFIG_HOME", filepath.Join(dir, "config"))...)
}

// childEnv is the environment of a program of the test's that how says what is wrong with, with
// a home, runtime and temporary directory of its own in dir, one of the test's. It holds no
// TUIOS_SOCKET, and the program of a test starts no real source.
func childEnv(t *testing.T, dir, how string) []string {
	t.Helper()
	vars := []string{
		asProgram + "=" + how, "HOME=" + dir, "XDG_STATE_HOME=" + filepath.Join(dir, "state"), "XDG_RUNTIME_DIR=" + dir, "TMPDIR=" + dir,
		"TERM=xterm-256color", "PATH=" + os.Getenv("PATH"),
	}
	return vars
}

func TestAutoMotion(t *testing.T) {
	for _, tc := range []struct {
		env  func(string) string
		want clock.Motion
	}{
		{ownEnv(t), clock.Full},
		{ownEnv(t, "SSH_CONNECTION", "1 2 3 4"), clock.Calm},
		{ownEnv(t, "TMUX", "/tmp/tmux-1/default,1,0"), clock.Calm},
	} {
		if o := options0(t, tc.env); o.motion != tc.want {
			t.Errorf("motion %v, want %v", o.motion, tc.want)
		}
	}
	if o := options0(t, ownEnv(t, "TMUX", "x"), "--motion", "still"); o.motion != clock.Still {
		t.Errorf("--motion still gave %v", o.motion)
	}
}

func TestUnknownChoicesListTheChoices(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"--theme", "neon"}, []string{
			"office/normal", "office/cyberpunk", "office/dracula", "office/tokyo-night", "office/catppuccin", "office/gruvbox",
		}},
		{[]string{"--motion", "fast"}, []string{"auto", "full", "calm", "still"}},
	} {
		_, err := parseOptions(tc.args, ownEnv(t), io.Discard)
		if err == nil {
			t.Fatalf("%v accepted", tc.args)
		}
		for _, w := range tc.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%v: %q does not list %s", tc.args, err, w)
			}
		}
	}
}

func TestEveryThemeParses(t *testing.T) {
	for th := range strings.SplitSeq(themeNames(), ", ") {
		if o := options0(t, ownEnv(t), "--theme", th); o.theme.String() != th {
			t.Errorf("%s: %s", th, o.theme)
		}
	}
}

func TestAnUndefinedFlagIsReportedOnceWithTheUsage(t *testing.T) {
	var out strings.Builder
	_, err := parseOptions([]string{"--nope"}, ownEnv(t), &out)
	if err == nil {
		t.Fatal("--nope accepted")
	}
	// main prints err, so out must not hold it as well.
	if n := strings.Count(out.String()+err.Error(), "flag provided but not defined"); n != 1 {
		t.Errorf("the message is printed %d times, want 1:\n%s%v", n, out.String(), err)
	}
	if !strings.Contains(out.String(), "-theme") {
		t.Errorf("no usage printed:\n%s", out.String())
	}
}

func TestHelpPrintsTheUsageAndNoError(t *testing.T) {
	var out strings.Builder
	if _, err := parseOptions([]string{"-h"}, ownEnv(t), &out); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want %v", err, flag.ErrHelp)
	}
	if n := strings.Count(out.String(), "Usage of tuios-agent-floor"); n != 1 {
		t.Errorf("usage printed %d times, want 1:\n%s", n, out.String())
	}
}

var errNotEnded = errors.New("the signal did not end the run")

// signalledTerminal is told to end by sig while it opens, as tcell's Init can
// take a second.
type signalledTerminal struct {
	tui.Terminal
	sig    syscall.Signal
	opened bool
}

func (s *signalledTerminal) Open(ctx context.Context) (tcell.Screen, error) {
	s.opened = true
	if err := syscall.Kill(syscall.Getpid(), s.sig); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(2 * time.Second):
		return nil, errNotEnded
	}
}

// ownLogs has what a run in this process sets up for its logs go with the test.
func ownLogs(t *testing.T) {
	t.Helper()
	was, flags, out := slog.Default(), log.Flags(), log.Writer()
	t.Cleanup(func() {
		slog.SetDefault(was)
		log.SetFlags(flags)
		log.SetOutput(out)
		if err := debug.SetCrashOutput(nil, debug.CrashOptions{}); err != nil {
			t.Error(err)
		}
	})
}

func TestASignalWhileOpeningEndsTheRunCleanly(t *testing.T) {
	ownLogs(t)
	taken := make(chan os.Signal, 64) // whatever the run does not take does nothing
	signal.Notify(taken, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(taken)
	o := options0(t, ownEnv(t))
	getenv := ownEnv(t, "TERM", "xterm-256color")
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP} {
		term := &signalledTerminal{sig: sig}
		if err := run(&o, getenv, io.Discard, &office{term: term, world: loadOffice, start: quietly}); err != nil || !term.opened {
			t.Errorf("%v: run = %v, opened %v, want no error", sig, err, term.opened)
		}
	}
}

// crashingTerminal panics as it opens, told to end by then.
type crashingTerminal struct {
	tui.Terminal

	err error
}

func (c *crashingTerminal) Open(ctx context.Context) (tcell.Screen, error) {
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		return nil, err
	}
	<-ctx.Done()
	return nil, fmt.Errorf("starting the screen: %w", c.err)
}

// unopened records whether it was opened, and opens nothing.
type unopened struct {
	tui.Terminal

	opened bool
}

func (u *unopened) Open(context.Context) (tcell.Screen, error) {
	u.opened = true
	return nil, errNotEnded
}

// A layout that names a piece the theme's pack has no entry for is refused as the office starts,
// before the terminal opens, with the piece and the theme named: not a panic of the painter's.
func TestALayoutOfAPieceThePackLacksIsRefusedAsTheOfficeStarts(t *testing.T) {
	ownLogs(t)
	pack, err := layouttest.OfficePackWithout("study_chest")
	if err != nil {
		t.Fatal(err)
	}
	w, err := loadOffice("office")
	if err != nil {
		t.Fatal(err)
	}
	lacking := *w
	lacking.Pack = pack
	o := options0(t, ownEnv(t), "--theme", "office", "--layout", "study-room")
	term := &unopened{}
	of := &office{term: term, world: func(string) (*world.World, error) { return &lacking, nil }, start: quietly}
	err = run(&o, ownEnv(t, "TERM", "xterm-256color"), io.Discard, of)
	const want = "layout study-room uses piece study_chest, which theme office has no entry for"
	if err == nil || err.Error() != want || term.opened {
		t.Errorf("run = %v, the terminal opened %v; want %q, before it opens", err, term.opened, want)
	}
	// The same pack lays out a layout that names no study_chest.
	o = options0(t, ownEnv(t), "--theme", "office", "--layout", "open-floor")
	if err := run(&o, ownEnv(t, "TERM", "xterm-256color"), io.Discard, of); !errors.Is(err, errNotEnded) || !term.opened {
		t.Errorf("open-floor: run = %v, the terminal opened %v; want it opened", err, term.opened)
	}
}

// errNoTheme is a theme that does not load.
var errNoTheme = errors.New("themes/office/theme.toml:1: the theme does not load")

// The office is drawn from a theme, loaded once the office is to show, and only then: one that
// does not load is refused as the office starts, before the terminal opens. The theme loaded is
// the office, whatever the colors chosen.
func TestAThemeThatDoesNotLoadIsRefusedAsTheOfficeStarts(t *testing.T) {
	ownLogs(t)
	var asked []string
	term := &unopened{}
	of := &office{term: term, world: func(name string) (*world.World, error) {
		asked = append(asked, name)
		return nil, errNoTheme
	}, start: quietly}
	o := options0(t, ownEnv(t), "--theme", "dracula")
	err := run(&o, ownEnv(t, "TERM", "xterm-256color"), io.Discard, of)
	if !errors.Is(err, errNoTheme) || term.opened || strings.Join(asked, ",") != "office" {
		t.Errorf("run = %v, the terminal opened %v, the themes loaded %q; want %v before it opens, of office alone",
			err, term.opened, asked, errNoTheme)
	}
}

// A run that was told to end while it opened has failed all the same where that is a crash. Any
// other error of it is the end's.
func TestACrashWhileOpeningIsNoCleanEnd(t *testing.T) {
	ownLogs(t)
	o := options0(t, ownEnv(t))
	dir := t.TempDir()
	getenv := ownEnv(t, "TERM", "xterm-256color", "XDG_STATE_HOME", dir)
	crash := panics.Catch(func() error { panic(marker) })
	err := run(&o, getenv, io.Discard, &office{term: &crashingTerminal{err: crash}, world: loadOffice, start: quietly})
	if !errors.Is(err, tui.ErrCrashed) || !strings.Contains(err.Error(), "panic with a string") || strings.Contains(err.Error(), marker) {
		t.Errorf("run = %v", err)
	}
	if text := fileText(t, filepath.Join(dir, "tuios-agent-floor", "crash.log")); strings.Count(text, "panic with a string") != 1 {
		t.Errorf("reported %q", text)
	}
	stopped := &office{term: &crashingTerminal{err: errNotEnded}, world: loadOffice, start: quietly}
	if err := run(&o, getenv, io.Discard, stopped); err != nil {
		t.Errorf("run = %v", err)
	}
}

// A disk that hangs keeps no office from opening. What cannot be saved, or can be, does not either.
func TestATraceThatCannotBeSavedIsNotWaitedFor(t *testing.T) {
	ownLogs(t)
	slog.SetDefault(slog.New(slog.DiscardHandler))
	release := make(chan struct{})
	defer close(release)
	for name, save := range map[string]func() error{
		"hangs": func() error { <-release; return nil }, "fails": func() error { return errNotEnded }, "is saved": func() error { return nil },
	} {
		opened := make(chan error, 1)
		go func() { opened <- traces(save) }()
		select {
		case err := <-opened:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(patience):
			t.Fatalf("%s: it is waited for", name)
		}
	}
	if err := traces(func() error { panic(marker) }); !panics.Is(err) {
		t.Errorf("a panic is %v", err)
	}
}

// What is said of a crash is safe to show, wherever its report is.
func TestWhatACrashSaysIsSafeToShow(t *testing.T) {
	ownLogs(t)
	o := options0(t, ownEnv(t))
	getenv := ownEnv(t, "TERM", "xterm-256color", "XDG_STATE_HOME", t.TempDir()+"/no\x1b[31mpe\a\r\n")
	var shown strings.Builder
	if err := run(&o, getenv, &shown, program("the theme's load")); !errors.Is(err, tui.ErrCrashed) {
		t.Errorf("run = %v", err)
	}
	line, rest, _ := strings.Cut(shown.String(), "\n")
	if rest != "" || strings.ContainsFunc(line, agent.IsTerminalUnsafe) || !strings.Contains(line, "pe/tuios-agent-floor/crash.log") {
		t.Errorf("it says %q", shown.String())
	}
}

// With nowhere to write, nothing is, and least of all in the directory that it is run in.
func TestWithNoStateDirectoryNothingIsWritten(t *testing.T) {
	ownLogs(t)
	t.Chdir(t.TempDir())
	o := options0(t, ownEnv(t))
	for _, getenv := range []func(string) string{
		ownEnv(t, "TERM", "xterm-256color", "HOME", "", "XDG_STATE_HOME", "", "XDG_CONFIG_HOME", ""),
		ownEnv(t, "TERM", "xterm-256color", "HOME", "home", "XDG_STATE_HOME", "state"),
	} {
		var shown strings.Builder
		if err := run(&o, getenv, &shown, program("the theme's load")); !errors.Is(err, tui.ErrCrashed) {
			t.Errorf("run = %v", err)
		}
		if line := shown.String(); !strings.HasPrefix(line, "tuios-agent-floor: crashed: panic with a string at ") ||
			strings.Count(line, "\n") != 1 || strings.Contains(line, "report") {
			t.Errorf("it says %q", line)
		}
	}
	if entries, err := os.ReadDir("."); err != nil || len(entries) != 0 {
		t.Errorf("%v, %v", entries, err)
	}
}

// A flag that named a source is no flag here: the source is found by the environment alone.
func TestFlagsAreGone(t *testing.T) {
	ownLogs(t)
	for _, args := range [][]string{{"--socket", "x"}, {"--claude-dir", "x"}, {"-socket=x"}, {"--weather", "rain"}} {
		var shown strings.Builder
		of := &office{term: &crashingTerminal{err: errNotEnded}, world: loadOffice, start: quietly}
		if code := command(args, ownEnv(t, "TERM", "xterm-256color"), &shown, of); code != 2 {
			t.Errorf("%v: exits with %d, want 2", args, code)
		}
		if !strings.Contains(shown.String(), "\ntuios-agent-floor: reading the flags: flag provided but not defined") {
			t.Errorf("%v: says %q", args, shown.String())
		}
	}
}

// What is shown tells the flags that there are, and none of the old ones.
func TestTheUsageNamesTheFlags(t *testing.T) {
	var out strings.Builder
	if _, err := parseOptions([]string{"-h"}, ownEnv(t), &out); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
	for _, want := range []string{"-theme", "-motion", "-max-desks", "-dock", "-open"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the usage lacks %s:\n%s", want, out.String())
		}
	}
	for _, not := range []string{"socket", "claude", "hook", "weather"} {
		if strings.Contains(out.String(), not) {
			t.Errorf("the usage still says %q:\n%s", not, out.String())
		}
	}
}
