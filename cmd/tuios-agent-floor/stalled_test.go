package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/tui"
)

// beStalled is an office on a terminal that takes no more once it is painted.
func beStalled() {
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(4)
	}()
	var term tui.Terminal
	ctx, _ := term.NotifyEnd(os.Exit) // for good
	s, err := term.Open(ctx)
	if err != nil {
		fmt.Fprintln(os.Stdout, "does not open", err)
		os.Exit(1)
	}
	frames := 0
	err = tui.Guard(s, tui.Crash{}, func() error {
		return tui.NewApp(s, func(cols, rows int, _ time.Time) tui.Frame {
			// The first is painted by then, and those that follow are the same.
			frames++
			if frames == 3 {
				stall()
				fmt.Fprintln(os.Stdout, os.Getpid())
			}
			return tui.Frame{Pixels: pix.NewBuffer(cols, rows*2, pix.RGB{R: 1}), OK: true}
		}, time.Now).Run(ctx)
	})
	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

// stall has the terminal take nothing more, as after Ctrl+S.
func stall() {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err == nil {
		err = unix.IoctlSetInt(int(tty.Fd()), unix.TCXONC, unix.TCOOFF)
	}
	if err != nil {
		panic(err)
	}
}

// stalled is such a program, under a shell that says whether it kept the terminal's mode.
type stalled struct {
	t   *testing.T
	cmd *exec.Cmd
	p   pty
	// said is the program's pid, and over is closed as it is.
	said chan string
	over <-chan struct{}
	kept *os.File
}

func startStalled(t *testing.T) *stalled {
	t.Helper()
	dir := t.TempDir()
	script := `was=$(stty -g </dev/tty); "$0"; code=$?; test "$was" = "$(stty -g </dev/tty)" && echo kept >&4; exit $code`
	s := &stalled{t: t, cmd: exec.Command("/bin/sh", "-c", script, os.Args[0]), p: openPTY(t), said: make(chan string, 8)}
	s.cmd.Env = childEnv(t, dir, "stalled")
	kept, keeps, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	s.kept = kept
	s.cmd.Stderr, s.cmd.ExtraFiles = os.Stderr, []*os.File{s.p.slave, keeps}
	s.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	if _, err = s.cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := s.cmd.StdoutPipe()
	if err == nil {
		err = s.cmd.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	s.p.slave.Close()
	keeps.Close()
	go func() { _, _ = io.Copy(io.Discard, s.p.master) }()
	s.over = lines(out, func(line string) { s.said <- line })
	late := time.AfterFunc(patience, func() { _ = s.cmd.Process.Kill() })
	t.Cleanup(func() {
		late.Stop()
		kept.Close()
	})
	return s
}

// program is a descriptor of it, once its terminal takes nothing: its pid may be another's once it
// has ended.
func (s *stalled) program() int {
	s.t.Helper()
	select {
	case line := <-s.said:
		pid, err := strconv.Atoi(line)
		if err != nil {
			s.t.Fatal(line)
		}
		fd, err := unix.PidfdOpen(pid, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		return fd
	case <-s.over:
		s.t.Fatal("it is never painted")
		return -1
	}
}

// types has somebody type until the function that it returns is called.
func (s *stalled) types() func() {
	typing := make(chan struct{})
	go func() {
		for {
			select {
			case <-typing:
				return
			case <-time.After(5 * time.Millisecond):
				_, _ = s.p.master.WriteString("x")
			}
		}
	}()
	return func() { close(typing) }
}

// Told to end twice while its terminal takes nothing and somebody types, which its end waits for, a
// program leaves the terminal's mode as it was, by whichever of the two ways it ends.
func TestAStalledTerminalsModeIsRestored(t *testing.T) {
	t.Parallel()
	for range 2 {
		s := startStalled(t)
		program, rest := s.program(), s.types()
		if err := unix.PidfdSendSignal(program, unix.SIGTERM, nil, 0); err != nil {
			t.Fatal(err)
		}
		time.Sleep(330 * time.Millisecond) // past those that are one request
		_ = unix.PidfdSendSignal(program, unix.SIGTERM, nil, 0)
		<-s.over
		_ = s.cmd.Wait()
		rest()
		unix.Close(program)
		verdict, err := io.ReadAll(s.kept)
		if err != nil {
			t.Fatal(err)
		}
		if code := s.cmd.ProcessState.ExitCode(); string(verdict) != "kept\n" || (code != 0 && code != 128+int(syscall.SIGTERM)) {
			t.Errorf("exits with %d, and the mode is %q", code, strings.TrimSpace(string(verdict)))
		}
		s.p.master.Close()
	}
}
