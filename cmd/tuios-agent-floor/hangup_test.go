package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A terminal that is closed: the office, the session's leader on it, is hung up on, and its input
// fails at about the same time.

// closed is how an office whose terminal was closed ended: what it exits with, and what it said on
// stderr.
type closed struct {
	code  int
	shown string
}

// hungUp runs the office, over a fake live, in dir on a pseudoterminal of its own until it is
// painted, then closes the terminal, and returns how it ended.
func hungUp(t *testing.T, dir string) closed {
	t.Helper()
	p := openPTY(t)
	cmd := exec.Command(os.Args[0])
	cmd.Env = childEnv(t, dir, "stoppable")
	var shown bytes.Buffer
	cmd.Stderr, cmd.ExtraFiles = &shown, []*os.File{p.slave}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	p.slave.Close()
	late := time.AfterFunc(patience, func() { _ = cmd.Process.Kill() })
	defer late.Stop()
	go func() { _, _ = io.Copy(io.Discard, p.master) }()
	said := make(chan string, 64)
	over := lines(out, func(line string) { said <- line })
	for painted := false; !painted; {
		select {
		case line := <-said:
			painted = strings.HasPrefix(line, "paints ")
		case <-over:
			t.Fatalf("it ends before it is painted: %q", shown.String())
		}
	}
	p.master.Close()
	<-over
	_ = cmd.Wait()
	return closed{cmd.ProcessState.ExitCode(), shown.String()}
}

// Each time, it ends as by the hangup, whichever of the two comes first: it exits 0.
func TestAClosedTerminalEndsTheOfficeCleanly(t *testing.T) {
	t.Parallel()
	const runs, atOnce = 20, 4
	slots := make(chan struct{}, atOnce)
	for i := range runs {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			slots <- struct{}{}
			defer func() { <-slots }()
			if end := hungUp(t, t.TempDir()); end.code != 0 {
				t.Errorf("exits with %d, saying %q", end.code, end.shown)
			}
		})
	}
}
