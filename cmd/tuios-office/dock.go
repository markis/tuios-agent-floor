package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/dock"
	"tuios-office/internal/tuios"
)

const (
	// pluginID, paneEntry, dockCell and openAction are the names tuios-plugin.toml gives.
	pluginID   = "local.tuios-office"
	paneEntry  = "office"
	dockCell   = "office"
	openAction = "open"
	// openWait is how long --open waits for tuios to open the pane: tuios's own wait.
	openWait = 30 * time.Second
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
// ends for it.
func runDock(ctx context.Context, getenv func(string) string, stderr io.Writer, of *office) error {
	slog.SetDefault(slog.New(slog.NewTextHandler(stderr, nil)))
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
	<-ended
	awaited(f.Done(), doneWait)
	return failure
}

// runOpen has tuios open the office's pane, as the dock cell's action.
func runOpen(ctx context.Context, getenv func(string) string, of *office) error {
	bin := getenv("TUIOS_BIN")
	if bin == "" {
		return errNoTuiosBin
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
