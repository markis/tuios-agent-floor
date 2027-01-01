package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// asking is a loader of the office theme that notes the name of each theme it is asked for.
func asking(asked *[]string) func(string) (*world.World, error) {
	return func(name string) (*world.World, error) {
		*asked = append(*asked, name)
		return loadOffice(name)
	}
}

// Today's names are read as the office theme's variants, from the flag and from the config, and
// drawn so.
func TestAnOldThemeNameIsAnOfficeVariant(t *testing.T) {
	for _, name := range []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"} {
		want := config.Theme{Name: "office", Variant: name}
		for _, o := range []options{
			options0(t, ownEnv(t), "--theme", name),
			options0(t, withConfig(t, "theme = \""+name+"\"\n")),
		} {
			if o.theme != want || len(o.warnings) != 0 {
				t.Errorf("%s: %+v, warnings %q; want %+v", name, o.theme, o.warnings, want)
			}
			d, err := (&office{world: loadOffice}).load(&o)
			if v, _ := worldtest.Office().Variant(name); err != nil || d.colors != v {
				t.Errorf("%s: drawn in %v, %v; want the office's %s", name, d.colors, err, name)
			}
		}
	}
}

// A theme and one of its variants are chosen in one word, "<theme>/<variant>", by the flag or the
// config: the theme is the one loaded, and the variant the colors it is drawn in. A theme alone is
// drawn in its first variant, and with neither the flag nor the config naming one, hawkthorne is.
func TestAThemeAndVariantAreChosenTogether(t *testing.T) { //nolint:gocyclo // one table of cases
	w := worldtest.Office()
	for _, tc := range []struct {
		config string
		args   []string
		want   config.Theme
		colors string
	}{
		{"", []string{"--theme", "office"}, config.Theme{Name: "office"}, w.Variants[0].Name},
		{"", []string{"--theme", "office/dracula"}, config.Theme{Name: "office", Variant: "dracula"}, "dracula"},
		{"theme = \"office/gruvbox\"\n", nil, config.Theme{Name: "office", Variant: "gruvbox"}, "gruvbox"},
		{
			"theme = \"office/gruvbox\"\n",
			[]string{"--theme", "office/tokyo-night"},
			config.Theme{Name: "office", Variant: "tokyo-night"},
			"tokyo-night",
		},
		{"theme = \"office\"\n", nil, config.Theme{Name: "office"}, w.Variants[0].Name},
	} {
		o := options0(t, withConfig(t, tc.config), tc.args...)
		if o.theme != tc.want {
			t.Errorf("%q %v: %+v, want %+v", tc.config, tc.args, o.theme, tc.want)
		}
		var asked []string
		d, err := (&office{world: asking(&asked)}).load(&o)
		if err != nil {
			t.Fatalf("%q %v: %v", tc.config, tc.args, err)
		}
		if v, _ := w.Variant(tc.colors); d.world != w || d.colors != v || !slices.Equal(asked, []string{"office"}) {
			t.Errorf("%q %v: drawn from %q in %v, loaded %q; want office, in its %s", tc.config, tc.args, d.world.Name, d.colors, asked, tc.colors)
		}
	}
	// With neither the flag nor the config naming a theme, hawkthorne is drawn
	// in its first variant.
	defaults := options0(t, withConfig(t, ""))
	if defaults.theme != (config.Theme{Name: "hawkthorne"}) {
		t.Errorf("the default theme is %+v, want hawkthorne", defaults.theme)
	}
	defDrawing, defErr := (&office{world: world.Load}).load(&defaults)
	if defErr != nil {
		t.Fatalf("the default theme does not load: %v", defErr)
	}
	if defDrawing.world.Name != "hawkthorne" || defDrawing.colors != defDrawing.world.Variants[0] || defDrawing.layout != "hawkthorne" {
		t.Errorf("the default draws %s in %v by %s, want hawkthorne in its first variant, by hawkthorne",
			defDrawing.world.Name, defDrawing.colors, defDrawing.layout)
	}
	if w.Variants[0].Name != "normal" {
		t.Errorf("the office's first variant is %s, want normal: the colors when none is chosen", w.Variants[0].Name)
	}
	// A variant the loaded theme turns out not to have is refused as the office starts.
	one := *w
	one.Variants = w.Variants[:1]
	o := options0(t, ownEnv(t), "--theme", "office/dracula")
	term := &unopened{}
	err := run(&o, ownEnv(t, "TERM", "xterm-256color"), io.Discard,
		&office{term: term, world: func(string) (*world.World, error) { return &one, nil }, start: quietly})
	if !errors.Is(err, errTheme) || !strings.Contains(err.Error(), "office/dracula") || term.opened {
		t.Errorf("run = %v, the terminal opened %v; want the variant refused before it opens", err, term.opened)
	}
}

// The --theme flag's usage lists the choices: each theme's variants, spelled as the flag takes
// them.
func TestTheUsageListsEveryThemeAndVariant(t *testing.T) {
	var out strings.Builder
	if _, err := parseOptions([]string{"-h"}, ownEnv(t), &out); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
	choices := config.ThemeNames()
	if len(choices) == 0 || !slices.Contains(choices, "office/dracula") {
		t.Fatalf("the choices are %q", choices)
	}
	for _, choice := range choices {
		if !strings.Contains(out.String(), choice) {
			t.Errorf("the usage lacks %s:\n%s", choice, out.String())
		}
	}
}

// A variant or theme there is not is an error of the flag's, which lists the choices, and a
// warning of the config's, which leaves the default.
func TestAnUnknownVariantWarns(t *testing.T) {
	for _, name := range []string{"office/nope", "nope/dracula", "nope", "office/", "/dracula", "office/dracula/x"} {
		_, err := parseOptions([]string{"--theme", name}, ownEnv(t), io.Discard)
		if !errors.Is(err, errTheme) {
			t.Errorf("--theme %s: %v, want %v", name, err, errTheme)
			continue
		}
		for _, choice := range config.ThemeNames() {
			if !strings.Contains(err.Error(), choice) {
				t.Errorf("--theme %s: %q does not list %s", name, err, choice)
			}
		}
		o := options0(t, withConfig(t, "theme = \""+name+"\"\n"))
		warned := len(o.warnings) == 1 && strings.Contains(o.warnings[0], "unknown theme \""+name+"\"")
		if !warned || o.theme != (config.Theme{Name: "hawkthorne"}) {
			t.Errorf("theme = %q: %+v, warnings %q; want the office, and a warning", name, o.theme, o.warnings)
		}
	}
}

// The layout is the theme's own, where neither the flag nor the config chooses one; either of them
// overrides it. The layout that results is checked against the theme's pack as the office starts.
func TestTheThemesLayoutIsTheDefault(t *testing.T) {
	open := *worldtest.Office()
	open.Layout = "open-floor"
	for _, tc := range []struct {
		w      *world.World
		config string
		args   []string
		want   string
	}{
		{worldtest.Office(), "", []string{"--theme", "office"}, "office"},
		{&open, "", []string{"--theme", "office"}, "open-floor"},
		{&open, "layout = \"study-room\"\n", []string{"--theme", "office"}, "study-room"},
		{&open, "layout = \"study-room\"\n", []string{"--theme", "office", "--layout", "office-standard"}, "office-standard"},
		{&open, "", []string{"--theme", "office", "--layout", "office"}, "office"},
	} {
		o := options0(t, withConfig(t, tc.config), tc.args...)
		d, err := (&office{world: func(string) (*world.World, error) { return tc.w, nil }}).load(&o)
		if err != nil || d.layout != tc.want {
			t.Errorf("a theme of %s, %q %v: laid out by %q, %v; want %s", tc.w.Layout, tc.config, tc.args, d.layout, err, tc.want)
		}
	}
	nowhere := *worldtest.Office()
	nowhere.Layout = "nowhere"
	o := options0(t, ownEnv(t), "--theme", "office")
	if _, err := (&office{world: func(string) (*world.World, error) { return &nowhere, nil }}).load(&o); err == nil ||
		err.Error() != `layout "nowhere" is no built-in layout` {
		t.Errorf("a theme whose layout is none: %v", err)
	}
}

// A layout chosen over the theme's, by the flag or the config, that names a piece the theme's pack
// has no entry for is refused as the office starts, before the terminal opens, with the piece and
// the theme named. So is the theme's own layout, chosen by nobody. Overridden by a layout of the
// pieces the theme has, it opens.
func TestALayoutOverrideNamingAMissingPieceIsAStartError(t *testing.T) {
	ownLogs(t)
	pack, err := layouttest.OfficePackWithout("study_chest")
	if err != nil {
		t.Fatal(err)
	}
	lacking := *worldtest.Office()
	lacking.Pack = pack
	itsOwn := lacking
	itsOwn.Layout = "study-room"
	const want = "layout study-room uses piece study_chest, which theme office has no entry for"
	for _, tc := range []struct {
		what   string
		w      *world.World
		config string
		args   []string
		opens  bool
	}{
		{"the flag's", &lacking, "", []string{"--layout", "study-room"}, false},
		{"the config's", &lacking, "layout = \"study-room\"\n", nil, false},
		{"the flag's over the config's", &lacking, "layout = \"open-floor\"\n", []string{"--layout", "study-room"}, false},
		{"the theme's own", &itsOwn, "", nil, false},
		{"the flag's over the theme's", &itsOwn, "", []string{"--layout", "open-floor"}, true},
		{"the config's over the theme's", &itsOwn, "layout = \"office\"\n", nil, true},
	} {
		o := options0(t, withConfig(t, tc.config), append([]string{"--theme", "office"}, tc.args...)...)
		term := &unopened{}
		of := &office{term: term, world: func(string) (*world.World, error) { return tc.w, nil }, start: quietly}
		err := run(&o, ownEnv(t, "TERM", "xterm-256color"), io.Discard, of)
		switch {
		case tc.opens && (!errors.Is(err, errNotEnded) || !term.opened):
			t.Errorf("%s: run = %v, the terminal opened %v; want it opened", tc.what, err, term.opened)
		case !tc.opens && (err == nil || err.Error() != want || term.opened):
			t.Errorf("%s: run = %v, the terminal opened %v; want %q, before it opens", tc.what, err, term.opened, want)
		}
	}
}

// brokenTheme is the program of a test's that runs the dock and the open with no theme to read.
const brokenTheme = "the dock and the open, with a theme that cannot be read"

// The dock cell and its open are kept by processes that show no office, and that start many times
// a day: they parse no palette, no pack and no layout, and so run whatever is wrong with the theme.
// In a process of its own, where nothing has been parsed or kept yet, every file of the themes and
// of the layouts fails to be read, and the loader of themes fails; the dock and the open run all
// the same, with a theme chosen by the config and by the flag, and nothing was read. That the
// counting is sound is shown in the same process: a theme loaded afterwards reads the files.
func TestTheDockRunsWithABrokenTheme(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, ".config", "tuios-agent-floor", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte("theme = \"office/gruvbox\"\nlayout = \"study-room\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(childEnv(t, dir, brokenTheme), "TUIOS_BIN=/bin/true")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var dock, open, reads, loads, after int
	var failed bool
	_, serr := fmt.Sscanf(stdout.String(), "dock %d, open %d, reads %d, loads %d; then a load reads %d, and fails %t",
		&dock, &open, &reads, &loads, &after, &failed)
	if err != nil || serr != nil {
		t.Fatalf("the program: %v, %v\nstdout: %s\nstderr: %s", err, serr, stdout.String(), stderr.String())
	}
	t.Log(strings.TrimSpace(stdout.String()))
	if dock != 0 || open != 0 {
		t.Errorf("--dock exited %d and --open %d, want both 0\nstderr: %s", dock, open, stderr.String())
	}
	if reads != 0 || loads != 0 {
		t.Errorf("the dock and the open read %d files of the themes and the layouts and loaded %d themes; want none", reads, loads)
	}
	if after == 0 || !failed {
		t.Errorf("a theme loaded afterwards read %d files, failed %v: the files are not counted", after, failed)
	}
}

// errUnreadable is what every file of brokenAssets says.
var errUnreadable = errors.New("this file cannot be read")

// brokenAssets is fsys, every directory of which lists, and every file of which is there and fails
// to be read: a theme, and layouts, broken through and through. reads counts the tries to read
// one.
type brokenAssets struct {
	fsys  fs.FS
	reads *atomic.Int64
}

func (b brokenAssets) Open(name string) (fs.File, error) {
	f, err := b.fsys.Open(name)
	if err != nil {
		return nil, err
	}
	return brokenFile{File: f, reads: b.reads}, nil
}

// ReadDir lists, as fsys does; with Stat, it is what the names of the themes and their variants
// are read by (world.Names, world.VariantNames), which read no file.
func (b brokenAssets) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(b.fsys, name) }

func (b brokenAssets) Stat(name string) (fs.FileInfo, error) { return fs.Stat(b.fsys, name) }

// brokenFile is a file of brokenAssets: fs.ReadFile, fs.Sub and the rest read it by Read.
type brokenFile struct {
	fs.File

	reads *atomic.Int64
}

func (f brokenFile) Read([]byte) (int, error) {
	f.reads.Add(1)
	return 0, errUnreadable
}

// beTheDockAndTheOpen is the program of brokenTheme. With the embedded files unreadable, it runs
// the dock until it has set its cell once, which then ends it as tuios would, by SIGTERM; then the
// open. It says how each exited and what they read, then what a theme loaded afterwards reads.
func beTheDockAndTheOpen() {
	var reads, loads atomic.Int64
	assets.FS = brokenAssets{fsys: assets.FS, reads: &reads}
	var set sync.Once
	of := &office{
		world: func(string) (*world.World, error) {
			loads.Add(1)
			return nil, errNoTheme
		},
		start: quietly,
		setCell: func(context.Context, string, string) error {
			set.Do(func() { _ = syscall.Kill(os.Getpid(), syscall.SIGTERM) })
			return nil
		},
		clearCell: func(context.Context, string) error { return nil },
		exec:      func(context.Context, []string) ([]byte, error) { return nil, nil },
	}
	ended := time.AfterFunc(patience, func() { os.Exit(5) })
	dock := command([]string{"--dock", "--theme", "office/tokyo-night"}, os.Getenv, os.Stderr, of)
	open := command([]string{"--open", "--theme", "dracula"}, os.Getenv, os.Stderr, of)
	ended.Stop()
	before := reads.Load()
	_, err := world.Load("office")
	fmt.Fprintf(os.Stdout, "dock %d, open %d, reads %d, loads %d; then a load reads %d, and fails %t\n",
		dock, open, before, loads.Load(), reads.Load()-before, err != nil)
	os.Exit(0)
}
