package tuios_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/tuios"
)

// isolatedEnv is the environment of a throwaway tuios, built as the tuios
// justfile's isolate() does: every XDG directory and TMPDIR under dir, and no
// TUIOS_* variable of this process (which may itself run in a tuios pane).
func isolatedEnv(t *testing.T, dir string) []string {
	t.Helper()
	for _, d := range []string{"run", "config/tuios", "state", "cache", "data", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, "run"), 0o700); err != nil {
		t.Fatal(err)
	}
	// Only these variables of this process pass on; nothing else begins TUIOS_.
	env := []string{
		"XDG_RUNTIME_DIR=" + filepath.Join(dir, "run"),
		"XDG_CONFIG_HOME=" + filepath.Join(dir, "config"),
		"XDG_CONFIG_DIRS=" + filepath.Join(dir, "config"),
		"XDG_STATE_HOME=" + filepath.Join(dir, "state"),
		"XDG_CACHE_HOME=" + filepath.Join(dir, "cache"),
		"XDG_DATA_HOME=" + filepath.Join(dir, "data"),
		"TMPDIR=" + filepath.Join(dir, "tmp"),
	}
	for _, k := range []string{"PATH", "HOME", "TERM", "LANG", "USER"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// scratchDaemon starts `tuios daemon` in an isolated environment under a fresh
// scratch folder and returns its socket. Cleanup (on every path, also when the
// test fails midway) sends kill-server, kills the pid it started if that is
// still alive after 2 s, and removes the folder.
func scratchDaemon(t *testing.T, bin string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "pxt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	env := isolatedEnv(t, dir)
	for _, kv := range env {
		if strings.HasPrefix(kv, "TUIOS_") {
			t.Fatalf("isolated env carries %s", kv)
		}
	}
	sock := filepath.Join(dir, "run", "tuios", "tuios.sock")
	rel, relErr := filepath.Rel(dir, sock)
	if relErr != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("socket %s is not under the scratch folder %s", sock, dir)
	}

	daemon := exec.Command(bin, "daemon")
	daemon.Env = env
	// A killed test binary must not leave a scratch daemon behind.
	daemon.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	var stderr lockedBuffer
	daemon.Stderr = &stderr
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("scratch daemon stderr:\n%s", stderr.String())
		}
	})
	if err = daemon.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() { _ = daemon.Wait(); close(exited) }()
	t.Cleanup(func() { // runs before the folder's removal (LIFO)
		kctx, kcancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer kcancel()
		kill := exec.CommandContext(kctx, bin, "kill-server")
		kill.Env = env
		_ = kill.Run()
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			_ = daemon.Process.Signal(syscall.SIGKILL)
			<-exited
		}
	})

	waitFor(t, 10*time.Second, "the daemon's socket", func() bool {
		_, statErr := os.Stat(sock)
		return statErr == nil
	})
	return sock
}

func TestTheSourceAgainstAScratchTuios(t *testing.T) {
	if testing.Short() {
		t.Skip("short: no scratch tuios")
	}
	bin, err := exec.LookPath("tuios")
	if err != nil {
		t.Skip("tuios is not on PATH")
	}
	sock := scratchDaemon(t, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cli, err := tuios.Dial(ctx, sock)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err = cli.Call(ctx, "new-session", map[string]any{"name": "e2e"}, nil); err != nil {
		t.Fatal(err)
	}
	var win map[string]any
	err = cli.Call(ctx, "new-window", map[string]any{
		"session": "e2e",
		"command": []string{"sh", "-c", "tuios set-agent-state working --harness claude-code -m e2e; sleep 60"},
	}, &win)
	if err != nil {
		t.Fatal(err)
	}
	winID, _ := win["window_id"].(string)
	if winID == "" {
		t.Fatal("new-window returned no window_id")
	}

	src := tuios.Start(ctx, &tuios.Config{Path: sock})
	id := tuios.PaneID(winID)
	slot := func() *agent.Slot {
		if sc := src.Scene(); sc != nil {
			return sc.Agents[id]
		}
		return nil
	}

	waitFor(t, 10*time.Second, "a running claude-code agent", func() bool {
		s := slot()
		return s != nil && s.Source == "claude-code" && s.State.Kind == agent.ActivityRunning
	})
	// The wait above needed the source's subscribe, host-changed among its types.
	checkThisMachineAlone(ctx, t, cli)
	if err = cli.Call(ctx, "close-window", map[string]any{"session": "e2e", "window": winID}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 5*time.Second, "the agent's ExitingAt", func() bool {
		s := slot()
		return s != nil && s.ExitingAt != nil
	})
}

// checkThisMachineAlone checks that tuios, with no [hosts] table, lists this
// machine alone, up.
func checkThisMachineAlone(ctx context.Context, t *testing.T, cli *tuios.Client) {
	t.Helper()
	var listed struct {
		Hosts []tuios.HostEntry `json:"hosts"`
	}
	if err := cli.Call(ctx, "list-host-agents", nil, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Hosts) != 1 || listed.Hosts[0].Host != "local" || listed.Hosts[0].Status != "up" {
		t.Errorf("list-host-agents = %+v, want this machine alone, up", listed.Hosts)
	}
}

func waitFor(t *testing.T, d time.Duration, what string, ok func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if ok() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for %s", d, what)
}

// lockedBuffer is a bytes.Buffer that the exec package's copying goroutine and
// the test may use at once.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
