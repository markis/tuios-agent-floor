package tui

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/logfile"
)

// The ends of a process, each in one of its own.

// asChild names what a child of these tests does.
const asChild = "TUI_TEST_CHILD"

// child is the running test in a process of its own, with an environment of its own: command
// runs it with the arguments that follow.
func child(t *testing.T, how string, command ...string) *exec.Cmd {
	t.Helper()
	dir := t.TempDir()
	args := slices.Concat(command, []string{os.Args[0], "-test.run=^" + t.Name() + "$"})
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = []string{
		asChild + "=" + how, "HOME=" + dir, "XDG_STATE_HOME=" + filepath.Join(dir, "state"), "XDG_RUNTIME_DIR=" + dir, "TMPDIR=" + dir,
	}
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	return cmd
}

// crashOf is a child's crash file.
func crashOf(cmd *exec.Cmd) string {
	path, _ := logfile.CrashPath(func(name string) string {
		for _, kv := range cmd.Env {
			if value, ok := strings.CutPrefix(kv, name+"="); ok {
				return value
			}
		}
		return ""
	})
	return path
}

// endsWithItsParent has a child end with the process that started it.
func endsWithItsParent() {
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(4)
	}()
}

// ways is what a child's terminal does: how its screen is made, what is done with it, and the
// frame that tells of it. Nothing that waits is done before the process is.
var ways = map[string]struct {
	screen func() *scriptedScreen
	run    func(ctx context.Context, term *Terminal, crash Crash, inner *scriptedScreen) error
	where  string
}{
	"the signals' watch": {
		screen: func() *scriptedScreen { return &scriptedScreen{} },
		run: func(ctx context.Context, term *Terminal, _ Crash, inner *scriptedScreen) error {
			if _, err := term.start(ctx, inner, sayRestored); err != nil {
				return err
			}
			sigs := make(chan os.Signal, 1)
			sigs <- syscall.SIGTERM
			go term.endOn(sigs, time.Now, func(os.Signal) { throwText(marker) }, os.Exit)
			select {}
		},
		where: "tui.(*Terminal).endOn",
	},
	"Init": {
		screen: func() *scriptedScreen { return &scriptedScreen{init: func() error { throwText(marker); return nil }} },
		run: func(ctx context.Context, term *Terminal, _ Crash, inner *scriptedScreen) error {
			_, err := term.start(ctx, inner, sayRestored)
			return err
		},
		where: "tui.(*scriptedScreen).Init",
	},
	"Init, late": {
		screen: func() *scriptedScreen {
			return &scriptedScreen{init: func() error { time.Sleep(initWait + time.Second); throwText(marker); return nil }}
		},
		run: func(_ context.Context, term *Terminal, _ Crash, inner *scriptedScreen) error {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := term.start(ctx, inner, sayRestored); !errors.Is(err, context.Canceled) {
				return err
			}
			select {}
		},
		where: "tui.(*scriptedScreen).Init",
	},
	"Fini": {
		screen: func() *scriptedScreen { return &scriptedScreen{fini: func() { throwText(marker) }} },
		run: func(ctx context.Context, term *Terminal, crash Crash, inner *scriptedScreen) error {
			scr, err := term.start(ctx, inner, sayRestored)
			if err != nil {
				return err
			}
			return Guard(scr, crash, func() error { return nil })
		},
		where: "tui.(*openedScreen).Fini",
	},
	"Fini, late": {
		screen: func() *scriptedScreen {
			return &scriptedScreen{fini: func() { time.Sleep(finiWait + time.Second); throwText(marker) }}
		},
		run: func(ctx context.Context, term *Terminal, crash Crash, inner *scriptedScreen) error {
			scr, err := term.start(ctx, inner, sayRestored)
			if err != nil {
				return err
			}
			if err := Guard(scr, crash, func() error { return nil }); err != nil {
				return err
			}
			select {}
		},
		where: "tui.(*openedScreen).Fini",
	},
}

func sayRestored() error { fmt.Fprintln(os.Stdout, "restored"); return nil }

// beACrash is a program whose terminal panics. It is no longer there than that may take.
func beACrash(how string) {
	endsWithItsParent()
	time.AfterFunc(patience, func() { os.Exit(5) })
	path, _ := logfile.CrashPath(os.Getenv)
	crash := Crash{File: path, Say: func(line string) { fmt.Fprintln(os.Stderr, "tuios-agent-floor:", line) }}
	var term Terminal
	err := term.Contain(crash, func() error {
		ctx, stop := term.NotifyEnd(os.Exit)
		defer stop()
		return ways[how].run(ctx, &term, crash, ways[how].screen())
	})
	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

// Whichever goroutine of the terminal's it is in, and whether or not it is waited for.
func TestAPanicInTheTerminalsGoroutinesEndsTheProcess(t *testing.T) {
	if how := os.Getenv(asChild); how != "" {
		beACrash(how)
	}
	for how, way := range ways {
		cmd := child(t, how)
		var out, shown bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &shown
		err := cmd.Run()
		if code := cmd.ProcessState.ExitCode(); code != 1 {
			t.Errorf("%s: it exits with %d: %v, %s", how, code, err, shown.String())
		}
		if out.String() != "restored\n" {
			t.Errorf("%s: the terminal was not restored once: %q", how, out.String())
		}
		if line := shown.String(); strings.Count(line, "\n") != 1 || !strings.HasPrefix(line, "tuios-agent-floor: crashed: ") ||
			!strings.Contains(line, "panic with a string at ") || !strings.Contains(line, crashOf(cmd)) {
			t.Errorf("%s: it says %q", how, line)
		}
		if strings.Contains(out.String()+shown.String(), marker) {
			t.Errorf("%s: what the panic was with is shown: %q", how, shown.String())
		}
		wantReport(t, crashOf(cmd), way.where)
		if t.Failed() {
			t.Fatal(how)
		}
	}
}

// beWatched is a program that says what ends it.
func beWatched() {
	endsWithItsParent()
	var term Terminal
	ctx, _ := term.NotifyEnd(os.Exit)
	fmt.Fprintln(os.Stdout, "ready")
	<-ctx.Done()
	fmt.Fprintln(os.Stdout, "ended")
	os.Exit(0)
}

// Under nohup a hangup is ignored from the start, and stays so.
func TestAHangupThatIsIgnoredAtTheStartStaysSo(t *testing.T) {
	if os.Getenv(asChild) != "" {
		beWatched()
	}
	cmd := child(t, "watched", "/bin/sh", "-c", `trap "" HUP; exec "$0" "$@"`)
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
		defer close(lines)
		for said := bufio.NewScanner(out); said.Scan(); {
			lines <- said.Text()
		}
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
