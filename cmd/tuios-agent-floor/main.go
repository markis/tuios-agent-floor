// Command tuios-agent-floor shows a terminal office in a tuios pane, with the agents that tuios tracks
// at its desks. It reads them from tuios's socket and only ever moves tuios's focus there (switch-session,
// focus-window and, for another machine, open-host-connection) and, as a plugin, sets its dock cell
// (plugin-cell); it never types into a pane. In its state directory it writes only its log and its crash
// file. As the plugin's pane, it also records that pane in the plugin's state folder while it is open.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v3"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/cpu"
	"tuios-agent-floor/internal/logfile"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/tui"
	"tuios-agent-floor/internal/tuios"
)

const (
	// traceWait is how long the office waits to open for the crash file, on a disk that may hang.
	traceWait = 500 * time.Millisecond
	// doneWait is how long an office that ends waits for its source to be done: a goroutine of it
	// may be held for good.
	doneWait = time.Second
)

// What can be wrong with the command line.
var (
	errArgument = errors.New("unexpected argument")
	errTheme    = errors.New("unknown theme")
	errLayout   = errors.New("unknown layout")
	errMotion   = errors.New("unknown motion")
	errMaxDesks = errors.New("bad --max-desks")
	errModes    = errors.New("--dock and --open are two modes: give one")
)

func main() {
	// The engine draws with the pack of the theme the office is drawn from, which
	// the layouts are resolved against, so the program parses one theme, its
	// variants and its pack, once it draws an office: the dock and the pane's
	// opener parse none.
	of := &office{term: &tui.Terminal{}, world: world.Load, start: startSource, sample: startCPU}
	os.Exit(command(os.Args[1:], os.Getenv, os.Stderr, of))
}

// command is the program. It returns what to exit with. Whoever reads what it says may have left:
// that is an error of the next write, and no signal that kills, with the report of a crash not
// written yet.
func command(args []string, getenv func(string) string, stderr io.Writer, of *office) int {
	// Taken from the start, into a channel that nobody reads: a write to a reader that has left
	// fails with EPIPE, on stderr too, and kills nothing. Not ignored, which every child of the
	// process would inherit, exec or not, with no way back: a child
	// process has it as a program does by default.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	opts, err := parseOptions(args, getenv, stderr)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case err != nil:
		fmt.Fprintln(stderr, "tuios-agent-floor:", err)
		return 2
	}
	switch {
	case opts.dock:
		err = runUnderSignals(func(ctx context.Context) error { return runDock(ctx, getenv, stderr, of) })
	case opts.open:
		err = runOpen(context.Background(), getenv, of)
	default:
		err = run(&opts, getenv, stderr, of)
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, tui.ErrCrashed): // which has said so
	default:
		fmt.Fprintln(stderr, "tuios-agent-floor:", err)
	}
	return 1
}

// options are the command line's choices, checked.
type options struct {
	// theme is the theme and variant the office is drawn in, checked by their names alone: it is
	// loaded as the office starts (show), and never for the dock or the pane's opener.
	theme config.Theme
	// layout is the name of a built-in layout; "" is none chosen, the theme's own.
	layout string
	motion clock.Motion
	// maxDesks caps the desks of a floor; 0 sets none.
	maxDesks int
	// dock keeps the plugin's dock cell current, and open opens the office's pane: modes of the
	// program that shows no office.
	dock, open bool
	// warnings are what is wrong with the config file, to be said where the office is run.
	warnings []string
}

func parseOptions(args []string, getenv func(string) string, out io.Writer) (options, error) {
	fs := flag.NewFlagSet("tuios-agent-floor", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // Parse prints its error, which main prints as well
	// A flag left out is told from one that says its default, so neither has a default here. Its
	// usage lists the themes and their variants, whose names are read only when it is printed
	// (themeUsage).
	themeName := fs.String("theme", "", "theme and variant (default: the config's, else hawkthorne)")
	motion := fs.String("motion", "",
		"how much moves: auto, full, calm or still (default: the config's, else auto; auto is calm over SSH or in tmux)")
	maxDesks := fs.Int("max-desks", 0, "most desks on a floor, at least 1 (default: the config's, else what fits)")
	// Its usage lists the built-in layouts, which are read only when it is printed (layoutUsage).
	layoutName := fs.String("layout", "", "office layout (default: the config's, else the theme's)")
	dock := fs.Bool("dock", false, "keep the plugin's dock cell current; run by tuios")
	open := fs.Bool("open", false, "open the office's pane; the dock cell's action")
	if err := fs.Parse(args); err != nil {
		fs.SetOutput(out)
		fs.Lookup("theme").Usage = themeUsage()
		fs.Lookup("layout").Usage = layoutUsage()
		fs.Usage()
		return options{}, fmt.Errorf("reading the flags: %w", err)
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("%w %q", errArgument, fs.Arg(0))
	}
	if *dock && *open {
		return options{}, errModes
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["max-desks"] && *maxDesks < 1 {
		return options{}, fmt.Errorf("%w %d, it must be at least 1", errMaxDesks, *maxDesks)
	}
	// The file is read whatever the flags say, so that a value of it that is stale is told of.
	cfg, warnings := config.Load(config.Path(getenv), configLayouts(*dock, *open))
	o := options{maxDesks: cfg.MaxDesks, warnings: warnings, dock: *dock, open: *open}
	if given["max-desks"] {
		o.maxDesks = *maxDesks
	}
	o.theme = cfg.Theme
	if given["theme"] {
		// whatever it is, even nothing: a flag that names no theme is an error
		var ok bool
		if o.theme, ok = config.ParseTheme(*themeName); !ok {
			return options{}, fmt.Errorf("%w %q, choose one of: %s", errTheme, *themeName, themeNames())
		}
	} else if o.theme.Name == "" {
		o.theme = config.Theme{Name: config.DefaultTheme}
	}
	o.layout = cfg.Layout
	if given["layout"] {
		o.layout = *layoutName // even nothing: a flag that names no layout is an error
		if err := checkLayout(o.layout); err != nil {
			return options{}, err
		}
	}
	mode := cfg.Motion
	if given["motion"] {
		var ok bool
		if mode, ok = config.ParseMotion(*motion); !ok {
			return options{}, fmt.Errorf("%w %q, choose one of: auto, full, calm, still", errMotion, *motion)
		}
	}
	o.motion = mode.Resolve(getenv)
	return o, nil
}

// layoutUsage is the --layout flag's usage, which names the built-in layouts: it reads their
// names (blueprint.Names), and parses none.
func layoutUsage() string {
	return "office layout: " + strings.Join(blueprint.Names(), ", ") + " (default: the config's, else the theme's)"
}

// configLayouts is the layouts a config file's `layout` key may name: none for the dock or
// the pane's opener, which show no office and tell of no warning, and so read no layout file at
// all. The office's own run reads their names (blueprint.Names), which parses none; whether the
// layout lays out with the theme's pack is checked as the office starts (show).
func configLayouts(dock, open bool) []string {
	if dock || open {
		return nil
	}
	return blueprint.Names()
}

// checkLayout refuses name, a --layout flag's, where no built-in layout has it. It parses no
// layout: whether name lays out with the theme's pack is checked as the office starts (show).
func checkLayout(name string) error {
	if !slices.Contains(blueprint.Names(), name) {
		return fmt.Errorf("%w %q, choose one of: %s", errLayout, name, strings.Join(blueprint.Names(), ", "))
	}
	return nil
}

// themeUsage is the --theme flag's usage, which names the themes and their variants: it reads
// their names (config.ThemeNames), and parses none.
func themeUsage() string {
	return "theme and variant: " + themeNames() + "; a theme alone is its first variant, and today's names " +
		"(dracula) are the office's (default: the config's, else hawkthorne)"
}

// themeNames is every theme's variants, spelled "<theme>/<variant>" as --theme takes them.
func themeNames() string { return strings.Join(config.ThemeNames(), ", ") }

// terminal is what run needs of a tui.Terminal.
type terminal interface {
	Contain(crash tui.Crash, run func() error) error
	NotifyEnd(exit func(code int)) (context.Context, context.CancelFunc)
	Open(ctx context.Context) (tcell.Screen, error)
}

// live is what the office asks of its source.
type live interface {
	Scene() *agent.Scene
	Warning() string
	SetCapacities(caps *[agent.MaxFloors]int)
	Go(id agent.ID)
	Failed() <-chan error
	Done() <-chan struct{}
}

// startSource is tuios.Start.
func startSource(ctx context.Context, cfg *tuios.Config) live { return tuios.Start(ctx, cfg) }

// startCPU samples the machine's CPU into a history until ctx ends, and returns the history's
// slices and a channel that closes once the sampler has returned.
//
//nolint:gocritic // the two results are told apart by their types, and nonamedreturns forbids naming them
func startCPU(ctx context.Context) (func() []busy.Slice, <-chan struct{}) {
	rec := &busy.Recorder{}
	s := &cpu.Sampler{Read: cpu.Times, Now: time.Now, Into: rec, Log: func(err error) {
		slog.Warn("the CPU cannot be read; the windows show no new clouds while it cannot", "error", err)
	}}
	return rec.Slices, cpu.Start(ctx, s, cpu.Every)
}

// office is what a run shows the office with: a test stands in for any of it.
type office struct {
	term terminal
	// world loads the theme called name: its parts, its figures and its pack.
	world func(name string) (*world.World, error)
	// start starts the source of the agents shown, until ctx ends.
	start func(ctx context.Context, cfg *tuios.Config) live
	// now is the clock the office is painted by; nil for time.Now. The source's is time.Now.
	now func() time.Time
	// sample starts the CPU's sampler until ctx ends, and returns the history it keeps and a channel
	// that closes once it has ended; nil for none.
	sample func(ctx context.Context) (func() []busy.Slice, <-chan struct{})
	// setCell sets the dock cell's text at the socket path; nil for tuios.SetCell.
	setCell func(ctx context.Context, path, text string) error
	// clearCell takes the dock cell away at the socket path; nil for tuios.ClearCell.
	clearCell func(ctx context.Context, path string) error
	// exec runs a program and returns what it wrote; nil for exec.CommandContext's CombinedOutput.
	exec func(ctx context.Context, argv []string) ([]byte, error)
}

// run shows the office until it is told to end. A panic, in whichever goroutine of ours, ends
// it with the terminal restored, unless it costs no more than a part of it, and is told of on
// stderr and in the crash file.
func run(o *options, getenv func(string) string, stderr io.Writer, of *office) error {
	// Nothing that is logged, by the log package either, is written to the screen. With nowhere
	// to write, nothing is.
	path, _ := logfile.Path(getenv)
	slog.SetDefault(slog.New(logfile.Handler(path)))
	// The config's warnings go before the screen opens, which would hide them.
	for _, w := range o.warnings {
		slog.Warn(w)
		fmt.Fprintln(stderr, "⚠ tuios-agent-floor:", w)
	}
	if err := tui.CheckEnvironment(getenv); err != nil {
		return err
	}
	// So does a state directory that cannot be written, of which the log would hold the warning.
	if dir, ok := logfile.Dir(getenv); ok {
		if err := unwritable(dir); err != nil {
			fmt.Fprintln(stderr, "⚠ tuios-agent-floor:", agent.StripUnsafe(fmt.Sprintf(
				"the state directory %s cannot be written (%v): the log and the crash file are not kept", dir, err)))
		}
	}
	file, _ := logfile.CrashPath(getenv)
	crash := tui.Crash{File: file, Say: func(line string) { fmt.Fprintln(stderr, "tuios-agent-floor:", agent.StripUnsafe(line)) }}
	return of.term.Contain(crash, func() error {
		if err := traces(func() error { return logfile.CrashOutput(file) }); err != nil {
			return err
		}
		return show(o, getenv, crash, of)
	})
}

// unwritable is why the state directory dir cannot be written, or nil where it can, or where that is
// not known by traceWait: the office opens though a disk hangs.
func unwritable(dir string) error {
	tried := make(chan error, 1)
	go panics.Run(func() error { return logfile.Writable(dir) }, func(err error) { tried <- err })
	select {
	case err := <-tried:
		return err
	case <-time.After(traceWait):
		return nil
	}
}

// traces has save see to it that what the runtime says of a crash is saved, which is all that is
// left of one in a goroutine that is none of ours: tcell's, or its own. The terminal
// is not restored then, which only another process could do. The office opens whether or not
// that can be saved, and though it hangs; the error is a panic.
func traces(save func() error) error {
	done := make(chan error, 1)
	go panics.Run(save, func(err error) {
		if err != nil {
			slog.Warn("no trace of a crash can be saved", "error", err)
		}
		done <- err
	})
	select {
	case err := <-done:
		if panics.Is(err) {
			return err
		}
	case <-time.After(traceWait):
	}
	return nil
}

// drawing is what an office is drawn as: a theme, loaded, the variant of it whose colors it is in,
// and the layout it is laid out by.
type drawing struct {
	world  *world.World
	colors *theme.Theme
	layout string
}

// load is what o draws: the theme o names, loaded, in the variant o names, else its first; laid
// out by o's layout, else the theme's own (World.Layout). A theme that does not load, a variant it
// does not have, and a layout that does not lay out with its pack, one that names a piece the theme
// has none of among them (blueprint.Check), are each the error.
func (of *office) load(o *options) (drawing, error) {
	w, err := of.world(o.theme.Name)
	if err != nil {
		return drawing{}, err
	}
	colors, ok := o.theme.Of(w)
	if !ok {
		return drawing{}, fmt.Errorf("%w %q: theme %s has no such variant", errTheme, o.theme.String(), w.Name)
	}
	layout := cmp.Or(o.layout, w.Layout)
	if err := blueprint.Check(w.Pack, layout); err != nil {
		return drawing{}, err
	}
	return drawing{world: w, colors: colors, layout: layout}, nil
}

// show opens the terminal, and shows the office there with the agents of a source, which starts
// with the desks of the terminal's size, at the socket and session that getenv names, drawn as o
// chooses (load). What it cannot draw so is refused before the terminal opens.
// However the run ends, by a key, a
// signal or a failure of the source's, the terminal is restored first; then the source and the
// CPU's sampler are ended, and waited for one after the other, each doneWait at most: two
// seconds in all. A failure of the source's as it ends is the run's.
func show(o *options, getenv func(string) string, crash tui.Crash, of *office) error {
	ctx, stop := of.term.NotifyEnd(os.Exit)
	defer stop()
	d, err := of.load(o)
	if err != nil {
		return err
	}
	s, err := of.term.Open(ctx)
	switch {
	case err != nil && ctx.Err() != nil && !panics.Is(err):
		return nil // told to end while starting up
	case err != nil:
		return err
	}
	// The plugin's office tells the dock's open where it is, until it ends.
	defer recordPane(getenv)()
	// Not ctx: a signal ends the source once the terminal is restored, and not before.
	running, quit := context.WithCancel(context.Background())
	defer quit()
	var f live
	var history func() []busy.Slice
	var sampled <-chan struct{}
	err = tui.Guard(s, crash, func() error {
		// The source is started below, before the first frame.
		office := tui.NewOffice(d.world, d.colors, o.motion, tui.Live{
			Scene:   func() *agent.Scene { return f.Scene() },
			Warning: func() string { return f.Warning() },
			Seats:   func(caps *[agent.MaxFloors]int) { f.SetCapacities(caps) },
			Go:      func(id agent.ID) { f.Go(id) },
			CPU: func() []busy.Slice {
				if history == nil {
					return nil
				}
				return history()
			},
			Layout:    d.layout,
			MostDesks: o.maxDesks,
		})
		cfg := tuios.Config{
			Path:    tuios.SocketPath(getenv, os.Getuid(), exists),
			Session: getenv("TUIOS_SESSION"),
			// The desks of the first frame's, which it does not tell again.
			Caps: office.Boot(s.Size()),
			Now:  time.Now,
		}
		f = of.start(running, &cfg)
		if of.sample != nil {
			history, sampled = of.sample(running)
		}
		now := of.now
		if now == nil {
			now = time.Now
		}
		app := tui.NewApp(s, office.Paint, now)
		app.FailOn(f.Failed())
		app.OnFloorKey(office.Step)
		app.OnPickKey(office.Pick)
		app.OnPointer(office.Point)
		return app.Run(ctx)
	})
	quit()
	if f == nil {
		return err
	}
	awaited(f.Done(), doneWait)
	if sampled != nil {
		awaited(sampled, doneWait)
	}
	if err != nil {
		return err
	}
	select {
	case failure := <-f.Failed(): // as it ended, with nobody there for it: Contain tells of it
		return failure
	default:
		return nil
	}
}

// awaited waits for done, as long as wait at most.
func awaited(done <-chan struct{}, wait time.Duration) {
	late := time.NewTimer(wait)
	defer late.Stop()
	select {
	case <-done:
	case <-late.C:
	}
}

// exists reports whether path is there, as SocketPath asks of the runtime folder's socket.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
