package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/dock"
	"tuios-agent-floor/internal/logfile"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/tuios"
)

const (
	// pluginID, paneEntry, dockCell and openAction are the names tuios-plugin.toml gives.
	pluginID   = "local.tuios-agent-floor"
	paneEntry  = "office"
	dockCell   = "office"
	openAction = "open"
	// openWait is how long --open waits for tuios to open the pane: tuios's own wait.
	openWait = 30 * time.Second
	// clearWait is how long a dock that fails waits for tuios to take its cell away.
	clearWait = time.Second
	// paneFile is the file in the plugin's state folder that names the office's pane while it is open.
	paneFile = "office-pane.json"
)

// errNoTuiosBin is what --open says outside a plugin's process.
var errNoTuiosBin = errors.New("--open is the dock cell's action, and $TUIOS_BIN is not set")

// runUnderSignals runs fn until it ends or SIGINT, SIGTERM or SIGHUP ends its context.
func runUnderSignals(fn func(ctx context.Context) error) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	return fn(ctx)
}

// runDock keeps the dock cell current until ctx ends or the source fails, which it returns. A cell
// that tuios refuses or limits is tried again at the next check and logged once: the dock never
// ends for it. It logs to the office's log, which can be read while it runs, and to stderr, which
// tuios keeps only once it has ended. A failure takes the cell away first, clearWait at most, so that
// no count stays on the dock that nothing keeps current.
func runDock(ctx context.Context, getenv func(string) string, stderr io.Writer, of *office) error {
	logPath, _ := logfile.Path(getenv)
	slog.SetDefault(slog.New(slog.NewMultiHandler(logfile.Handler(logPath), slog.NewTextHandler(stderr, nil))))
	path := tuios.SocketPath(getenv, os.Getuid(), exists)
	set := of.setCell
	if set == nil {
		set = func(ctx context.Context, path, text string) error {
			return tuios.SetCell(ctx, path, dockCell, text, openAction)
		}
	}
	running, quit := context.WithCancel(ctx)
	defer quit()
	f := of.start(running, &tuios.Config{Path: path, Now: time.Now})
	cell := &dock.Cell{
		Scene: func() *agent.Scene { return f.Scene() },
		Set:   func(ctx context.Context, text string) error { return set(ctx, path, text) },
		Log: func(err error) {
			slog.Warn("the dock cell cannot be set", "error", err)
		},
		Every: dock.Every,
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		cell.Run(running)
	}()
	var failure error
	select {
	case <-ctx.Done():
	case failure = <-f.Failed():
	}
	quit()
	<-ended // no set comes after the clear
	if failure != nil {
		clearCell(ctx, of, path)
	}
	awaited(f.Done(), doneWait)
	return failure
}

// clearCell takes the dock cell away at the socket path, clearWait at most though ctx has ended, and
// logs a failure.
func clearCell(ctx context.Context, of *office, path string) {
	drop := of.clearCell
	if drop == nil {
		drop = func(ctx context.Context, path string) error { return tuios.ClearCell(ctx, path, dockCell) }
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), clearWait)
	defer cancel()
	if err := drop(ctx, path); err != nil {
		slog.Warn("the dock cell cannot be cleared", "error", err)
	}
}

// runOpen brings the office to the front, as the dock cell's action: the pane that the plugin's
// office records while it is open, else a new one that tuios opens. A record of a pane that is gone,
// or that tuios will not focus, opens a new one all the same.
func runOpen(ctx context.Context, getenv func(string) string, of *office) error {
	bin := getenv("TUIOS_BIN")
	if bin == "" {
		return errNoTuiosBin
	}
	if p, ok := recordedPane(getenv); ok {
		path := tuios.SocketPath(getenv, os.Getuid(), exists)
		if tuios.FocusPane(ctx, path, p.Session, p.Window, getenv("TUIOS_PLUGIN_SESSION")) == nil {
			return nil
		}
	}
	run := of.exec
	if run == nil {
		run = func(ctx context.Context, argv []string) ([]byte, error) {
			//nolint:gosec // argv[0] is $TUIOS_BIN, which tuios gives its plugin processes: running it is the point
			return exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
		}
	}
	ctx, cancel := context.WithTimeout(ctx, openWait)
	defer cancel()
	out, err := run(ctx, []string{bin, "plugins", "open", pluginID, paneEntry})
	if err != nil {
		if text := strings.TrimSpace(string(out)); text != "" {
			return fmt.Errorf("opening the office: %w: %s", err, text)
		}
		return fmt.Errorf("opening the office: %w", err)
	}
	return nil
}

// openPane is the pane of the office that is open, as paneFile records it.
type openPane struct {
	Session string `json:"session"`
	Window  string `json:"window"`
}

// recordedPane is the pane that paneFile in the plugin's state folder records, when there is one
// that names a pane.
func recordedPane(getenv func(string) string) (openPane, bool) {
	dir := getenv("TUIOS_PLUGIN_STATE_DIR")
	if !filepath.IsAbs(dir) {
		return openPane{}, false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return openPane{}, false
	}
	defer func() { _ = root.Close() }()
	var p openPane
	b, err := root.ReadFile(paneFile)
	if err != nil || json.Unmarshal(b, &p) != nil || p.Session == "" || p.Window == "" {
		return openPane{}, false
	}
	return p, true
}

// recordPane records the office's pane in the plugin's state folder when the office runs as the
// plugin's pane, so that the dock's open brings it to the front, and returns what forgets it as the
// office ends. Neither waits for the disk longer than traceWait: the office opens and ends though one
// hangs, and a record left behind only has the dock's open try a pane that is gone.
func recordPane(getenv func(string) string) func() {
	dir := getenv("TUIOS_PLUGIN_STATE_DIR")
	p := openPane{Session: getenv("TUIOS_SESSION"), Window: getenv("TUIOS_PANE_ID")}
	if getenv("TUIOS_PLUGIN_ENTRY") != paneEntry || !filepath.IsAbs(dir) || p.Session == "" || p.Window == "" {
		return func() {}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return func() {}
	}
	file := filepath.Join(dir, paneFile)
	written := onDisk("the office's pane cannot be recorded for the dock", func() error { return writeFile(dir, file, data) })
	return func() {
		awaited(written, traceWait)
		awaited(onDisk("the office's pane cannot be forgotten", func() error { return removeIf(dir, data) }), traceWait)
	}
}

// onDisk runs do on a goroutine of its own, logs what it fails with as what, and returns a channel
// that closes once it has ended.
func onDisk(what string, do func() error) <-chan struct{} {
	done := make(chan struct{})
	go panics.Run(do, func(err error) {
		if err != nil {
			slog.Warn(what, "error", err)
		}
		close(done)
	})
	return done
}

// writeFile writes data to file in dir whole, or not at all: the dock's open never reads half of it.
func writeFile(dir, file string, data []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("making the folder: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".office-pane-*")
	if err != nil {
		return fmt.Errorf("making the file: %w", err)
	}
	_, werr := tmp.Write(data)
	if err := errors.Join(werr, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("writing the file: %w", err)
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("naming the file: %w", err)
	}
	return nil
}

// removeIf removes paneFile from dir while it holds data: not the record of another office that
// opened since.
func removeIf(dir string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("opening the folder: %w", err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(paneFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("reading the file: %w", err)
	case !bytes.Equal(b, data):
		return nil
	}
	if err := root.Remove(paneFile); err != nil {
		return fmt.Errorf("removing the file: %w", err)
	}
	return nil
}
