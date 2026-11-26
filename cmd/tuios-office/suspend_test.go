package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/tui"
)

// An office that a shell stops, and continues.

// beStoppable is the office as it is run, over a fake live, that says where it is at on stdout:
// that it is painted, and that it is resumed.
func beStoppable() {
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(4)
	}()
	says := func(what ...any) { fmt.Fprintln(os.Stdout, what...) }
	of := &office{term: &saying{Terminal: &tui.Terminal{}, says: says}, pack: art.LoadBundled, start: quietly}
	os.Exit(command(nil, os.Getenv, os.Stderr, of))
}

// saying is a terminal whose screen says that it is painted, once after it is opened and once
// after each resume, and that it is resumed, and so continued.
type saying struct {
	*tui.Terminal

	says func(...any)
}

func (s *saying) Open(ctx context.Context) (tcell.Screen, error) {
	scr, err := s.Terminal.Open(ctx)
	if err != nil {
		return nil, err
	}
	r := &resumed{Screen: scr, says: s.says}
	r.fresh.Store(true)
	return r, nil
}

// resumed is a screen that says as it is painted first, and as it is resumed.
type resumed struct {
	tcell.Screen

	says  func(...any)
	fresh atomic.Bool
}

func (r *resumed) Show() {
	r.Screen.Show()
	if r.fresh.Swap(false) {
		r.says("paints", os.Getpid())
	}
}

func (r *resumed) Resume() error {
	r.says("resumes")
	err := r.Screen.Resume()
	r.fresh.Store(true)
	return err
}

// shelled is such an office, in a shell with job control on a pseudoterminal.
type shelled struct {
	t *testing.T
	// keys is what is typed, said what the office says, and did what the shell does.
	keys      *os.File
	said, did chan string
	// goes has the shell go on.
	goes *os.File
}

// lines gives take what is read from r, line by line, and closes what it returns at the end.
func lines(r io.Reader, take func(line string)) <-chan struct{} {
	over := make(chan struct{})
	go func() {
		defer close(over)
		for s := bufio.NewScanner(r); s.Scan(); {
			take(s.Text())
		}
	}()
	return over
}

// startShelled starts one: script has the office as "$0", and goes on by "$go".
func startShelled(t *testing.T, script string) *shelled {
	t.Helper()
	p, dir := openPTY(t), t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", "set -m\ngoes() { read -r go <&5; }\n"+script, os.Args[0])
	cmd.Env = childEnv(t, dir, "stoppable")
	did, does, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	waits, goes, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var shown bytes.Buffer
	cmd.Stderr = &shown
	cmd.ExtraFiles = []*os.File{p.slave, does, waits}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	if _, err = cmd.StdinPipe(); err != nil {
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
	does.Close()
	waits.Close()
	go func() { _, _ = io.Copy(io.Discard, p.master) }()
	s := &shelled{t: t, keys: p.master, said: make(chan string, 1024), did: make(chan string, 1024), goes: goes}
	said := lines(out, func(line string) { s.said <- line })
	lines(did, func(line string) { s.did <- line })
	t.Cleanup(func() {
		goes.Close()
		// The end of a session hangs up on whoever is stopped in it, and continues them.
		_ = cmd.Process.Kill()
		p.master.Close()
		<-said // which Wait must not cut short
		_ = cmd.Wait()
		did.Close()
		if t.Failed() {
			t.Logf("on stderr: %q", shown.String())
		}
	})
	return s
}

// next is the rest of the next line of what is said or done, which begins so.
func (s *shelled) next(lines <-chan string, want string) string {
	s.t.Helper()
	select {
	case line := <-lines:
		rest, ok := strings.CutPrefix(line, want)
		if !ok {
			s.t.Fatalf("%q, want %q", line, want)
		}
		return strings.TrimSpace(rest)
	case <-time.After(patience):
		s.t.Fatalf("no %q", want)
		return ""
	}
}

// types has text typed once the office paints, which has the terminal by then.
func (s *shelled) types(text string) {
	s.t.Helper()
	if _, err := strconv.Atoi(s.next(s.said, "paints ")); err != nil {
		s.t.Fatal(err)
	}
	if _, err := s.keys.WriteString(text); err != nil {
		s.t.Fatal(err)
	}
}

// goesOn has the shell go on to its next line.
func (s *shelled) goesOn() {
	s.t.Helper()
	if _, err := s.goes.WriteString("\n"); err != nil {
		s.t.Fatal(err)
	}
}

// Stopped by Ctrl+Z and continued by fg, the office is back: it says that it is resumed, paints
// again, and ends as it is told to, with no error.
func TestAStoppedOfficeIsBackWhenContinued(t *testing.T) {
	t.Parallel()
	s := startShelled(t, `
"$0"; echo "stopped $?" >&4
goes; fg >/dev/null; echo "ended $?" >&4`)
	s.types("\x1a")
	s.next(s.did, "stopped ")
	s.goesOn()
	s.next(s.said, "resumes")
	s.types("q")
	if code := s.next(s.did, "ended "); code != "0" {
		t.Errorf("exits with %s", code)
	}
}
