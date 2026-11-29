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
)

// What a program that the office starts has of SIGPIPE.

// beAParent runs the command, which tells its help and returns, and then starts a child: it says on
// stdout which signals the child ignores, as /proc tells them.
func beAParent() {
	command([]string{"-h"}, os.Getenv, io.Discard, nil)
	child := exec.Command("sleep", "30")
	if err := child.Start(); err != nil {
		os.Exit(3)
	}
	status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", child.Process.Pid))
	_ = child.Process.Kill()
	_ = child.Wait()
	if err != nil {
		os.Exit(3)
	}
	for line := range strings.Lines(string(status)) {
		if mask, ok := strings.CutPrefix(line, "SigIgn:"); ok {
			fmt.Fprint(os.Stdout, strings.TrimSpace(mask))
			os.Exit(0)
		}
	}
	os.Exit(3)
}

// A program that the office starts, as tmux will be, has SIGPIPE as a program has it by default: a
// shell's trap could not undo an ignored one, nor could Go's signal.Reset.
func TestAChildDoesNotIgnoreSIGPIPE(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(os.Args[0])
	cmd.Env = childEnv(t, t.TempDir(), "a parent")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %q", err, out)
	}
	mask, err := strconv.ParseUint(string(out), 16, 64)
	if err != nil {
		t.Fatalf("SigIgn %q: %v", out, err)
	}
	if mask&(1<<(syscall.SIGPIPE-1)) != 0 {
		t.Errorf("the child ignores SIGPIPE: SigIgn %s", out)
	}
}
