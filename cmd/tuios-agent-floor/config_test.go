package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/logfile"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/tui"
)

// withConfig is an environment whose config file says text, and its own state directory.
func withConfig(t *testing.T, text string, kv ...string) func(string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "tuios-agent-floor", "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return env(append([]string{
		"XDG_CONFIG_HOME", dir, "XDG_STATE_HOME", t.TempDir(), "HOME", t.TempDir(), "XDG_RUNTIME_DIR", t.TempDir(),
	}, kv...)...)
}

// options0 is the options of args in getenv.
func options0(t *testing.T, getenv func(string) string, args ...string) options {
	t.Helper()
	o, err := parseOptions(args, getenv, io.Discard)
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return o
}

func TestTheFlagBeatsTheConfigBeatsTheDefaultForTheTheme(t *testing.T) {
	for _, tc := range []struct {
		config string
		args   []string
		want   string
	}{
		{"", nil, "hawkthorne"},
		{"theme = \"gruvbox\"\n", nil, "office/gruvbox"},
		{"theme = \"gruvbox\"\n", []string{"--theme", "dracula"}, "office/dracula"},
		// A flag that names a theme still wins over the config.
		{"theme = \"gruvbox\"\n", []string{"--theme", "office"}, "office"},
		{"theme = \"gruvbox\"\n", []string{"--theme", "normal"}, "office/normal"},
		{"theme = \"nope\"\n", nil, "hawkthorne"},
		{"theme = \"nope\"\n", []string{"--theme", "dracula"}, "office/dracula"},
		{"theme = \"office/tokyo-night\"\n", []string{"--theme", "office/dracula"}, "office/dracula"},
	} {
		if got := options0(t, withConfig(t, tc.config), tc.args...).theme.String(); got != tc.want {
			t.Errorf("%q %v: theme %s, want %s", tc.config, tc.args, got, tc.want)
		}
	}
}

func TestABadFlagIsAnErrorWhateverTheConfigSays(t *testing.T) {
	bad := [][]string{
		{"--theme", "neon"},
		{"--theme", ""},
		{"--theme="},
		{"--theme", " "},
		{"--motion", ""},
		{"--motion="},
		{"--motion", "fast"},
		{"--max-desks", "0"},
		{"--max-desks", "-3"},
		{"--max-desks", "x"},
	}
	for _, args := range bad {
		for _, config := range []string{"", "theme = \"gruvbox\"\nmotion = \"still\"\nmax-desks = 4\n"} {
			if _, err := parseOptions(args, withConfig(t, config), io.Discard); err == nil {
				t.Errorf("%v accepted over %q", args, config)
			}
		}
	}
}

func TestABadConfigValueIsAWarningEvenWhereAFlagWins(t *testing.T) {
	config := "theme = \"nope\"\nmotion = \"stil\"\nmax-desks = 0\n"
	o := options0(t, withConfig(t, config), "--theme", "dracula", "--motion", "full", "--max-desks", "2")
	want := []string{"unknown theme \"nope\"", "max-desks = 0", "unknown motion \"stil\""}
	if len(o.warnings) != len(want) {
		t.Fatalf("warnings %q", o.warnings)
	}
	for i, w := range want {
		if !strings.Contains(o.warnings[i], w) {
			t.Errorf("warning %d is %q, want %q", i, o.warnings[i], w)
		}
	}
	if o.theme.String() != "office/dracula" || o.motion != clock.Full || o.maxDesks != 2 {
		t.Errorf("the flags win: %s %v %d", o.theme, o.motion, o.maxDesks)
	}
}

func TestMotionIsTheFlagThenTheConfigThenAuto(t *testing.T) {
	ssh := []string{"SSH_TTY", "/dev/pts/1"}
	for _, tc := range []struct {
		config string
		args   []string
		env    []string
		want   clock.Motion
	}{
		{"", nil, nil, clock.Full},
		{"", nil, ssh, clock.Calm},
		{"motion = \"still\"\n", nil, nil, clock.Still},
		{"motion = \"full\"\n", nil, ssh, clock.Full},
		{"motion = \"auto\"\n", nil, ssh, clock.Calm},
		{"motion = \"still\"\n", []string{"--motion", "calm"}, nil, clock.Calm},
		// A flag that says auto is auto, whatever the file says.
		{"motion = \"still\"\n", []string{"--motion", "auto"}, nil, clock.Full},
		{"motion = \"still\"\n", []string{"--motion", "auto"}, ssh, clock.Calm},
		{"motion = \"stil\"\n", nil, ssh, clock.Calm},
	} {
		if got := options0(t, withConfig(t, tc.config, tc.env...), tc.args...).motion; got != tc.want {
			t.Errorf("%q %v %v: %v, want %v", tc.config, tc.args, tc.env, got, tc.want)
		}
	}
}

func TestMaxDesksIsTheFlagThenTheConfig(t *testing.T) {
	for _, tc := range []struct {
		config string
		args   []string
		want   int
	}{
		{"", nil, 0},
		{"max-desks = 8\n", nil, 8},
		{"max-desks = 8\n", []string{"--max-desks", "4"}, 4},
		{"max-desks = 8\n", []string{"--max-desks=1"}, 1},
		{"max-desks = 0\n", nil, 0},
		{"", []string{"--max-desks", "3"}, 3},
	} {
		if got := options0(t, withConfig(t, tc.config), tc.args...).maxDesks; got != tc.want {
			t.Errorf("%q %v: %d, want %d", tc.config, tc.args, got, tc.want)
		}
	}
}

func TestAMalformedConfigIsNoErrorAndResetsAll(t *testing.T) {
	o := options0(t, withConfig(t, "theme = \"gruvbox\"\nmotion = \"still\"\nnot toml {{"))
	if o.theme.String() != "hawkthorne" || o.motion != clock.Full || len(o.warnings) != 1 ||
		!strings.Contains(o.warnings[0], "ALL settings reset") {
		t.Errorf("%s %v %q", o.theme, o.motion, o.warnings)
	}
}

func TestTheOptionsReadNoConfigButWhereTheEnvironmentNames(t *testing.T) {
	// Not a word of the real HOME or of the working directory's `.config` is read.
	dir := t.TempDir()
	t.Chdir(dir)
	configDir := filepath.Join(dir, ".config", "tuios-agent-floor")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte("theme = \"gruvbox\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := options0(t, env("HOME", t.TempDir(), "XDG_RUNTIME_DIR", t.TempDir())).theme.String(); got != "hawkthorne" {
		t.Errorf("theme %s from the working directory", got)
	}
}

// The warnings are on stderr before the screen opens, and in the log, each a line that is safe.
func TestConfigWarningsReachStderrAndTheLogSafely(t *testing.T) {
	ownLogs(t)
	getenv := withConfig(t, "theme = \"no\\u001b]0;PWNED\\u0007\\u202epe\"\nmax-desks = 0\n", "TERM", "xterm-256color")
	o := options0(t, getenv)
	if len(o.warnings) != 2 {
		t.Fatalf("%q", o.warnings)
	}
	var shown strings.Builder
	of := program("the terminal's opening")
	ordered := &orderedTerminal{terminal: of.term, shown: &shown}
	of.term = ordered
	if err := run(&o, getenv, &shown, of); !errors.Is(err, tui.ErrCrashed) {
		t.Fatalf("run = %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(shown.String(), "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("stderr: %q", shown.String())
	}
	if !strings.HasPrefix(lines[0], "⚠ tuios-agent-floor: unknown theme \"no") || lines[1] != "⚠ tuios-agent-floor: "+o.warnings[1] {
		t.Errorf("stderr: %q", lines[:2])
	}
	if strings.ContainsFunc(shown.String(), func(r rune) bool { return r != '\n' && agent.IsTerminalUnsafe(r) }) {
		t.Errorf("unsafe stderr: %q", shown.String())
	}
	if !strings.Contains(ordered.atOpen, "max-desks = 0") {
		t.Errorf("stderr when the screen opened: %q", ordered.atOpen)
	}
	path, _ := logfile.Path(getenv)
	log, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	logged := string(log)
	if n := strings.Count(logged, "level=WARN"); n != 2 || !strings.Contains(logged, "max-desks = 0 in config") ||
		strings.ContainsAny(logged, "\x1b\a"+string(rune(0x202e))) {
		t.Errorf("log of %d warnings: %q", n, log)
	}
}

// orderedTerminal tells what stderr held when the terminal opened.
type orderedTerminal struct {
	terminal
	shown  *strings.Builder
	atOpen string
}

func (o *orderedTerminal) Open(ctx context.Context) (tcell.Screen, error) {
	o.atOpen = o.shown.String()
	return o.terminal.Open(ctx)
}

// A refused terminal ends the run, and what is wrong with the config was said before it.
func TestTheWarningsComeBeforeTheCheckOfTheEnvironment(t *testing.T) {
	ownLogs(t)
	getenv := withConfig(t, "max-desks = 0\n", "NO_COLOR", "1", "TERM", "xterm-256color")
	o := options0(t, getenv)
	var shown strings.Builder
	if err := run(&o, getenv, &shown, program("the terminal's opening")); err == nil || errors.Is(err, tui.ErrCrashed) {
		t.Fatalf("run = %v, want the refusal", err)
	}
	if !strings.HasPrefix(shown.String(), "⚠ tuios-agent-floor: max-desks = 0") {
		t.Errorf("stderr: %q", shown.String())
	}
}

// A state directory that cannot be made or written is said once on stderr before the screen opens,
// as what is wrong with the config is: the log and the crash file are not kept.
func TestAStateDirectoryThatCannotBeWrittenIsSaid(t *testing.T) {
	ownLogs(t)
	for name, seal := range map[string]func(state string) error{
		"cannot be made": func(state string) error { return os.Chmod(state, 0o500) },
		"cannot be written": func(state string) error {
			if err := os.Mkdir(filepath.Join(state, "tuios-agent-floor"), 0o500); err != nil {
				return err
			}
			return os.Chmod(filepath.Join(state, "tuios-agent-floor"), 0o500)
		},
	} {
		state := filepath.Join(t.TempDir(), "no\x1b]0;PWNED\a"+string(rune(0x202e))+"pe")
		if err := os.Mkdir(state, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := seal(state); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			os.Chmod(filepath.Join(state, "tuios-agent-floor"), 0o700)
			os.Chmod(state, 0o700)
		})
		getenv := env("XDG_STATE_HOME", state, "HOME", t.TempDir(), "XDG_CONFIG_HOME", t.TempDir(), "XDG_RUNTIME_DIR", t.TempDir(),
			"TERM", "xterm-256color")
		o := options0(t, getenv)
		var shown strings.Builder
		of := program("the terminal's opening")
		ordered := &orderedTerminal{terminal: of.term, shown: &shown}
		of.term = ordered
		if err := run(&o, getenv, &shown, of); !errors.Is(err, tui.ErrCrashed) {
			t.Fatalf("%s: run = %v", name, err)
		}
		warned := strings.Split(strings.TrimSuffix(ordered.atOpen, "\n"), "\n")
		if len(warned) != 1 || !strings.HasPrefix(warned[0], "⚠ tuios-agent-floor: the state directory ") ||
			!strings.Contains(warned[0], "cannot be written") ||
			!strings.HasSuffix(warned[0], "): the log and the crash file are not kept") {
			t.Errorf("%s: stderr when the screen opened: %q", name, ordered.atOpen)
		}
		if strings.ContainsFunc(shown.String(), func(r rune) bool { return r != '\n' && agent.IsTerminalUnsafe(r) }) {
			t.Errorf("%s: unsafe stderr: %q", name, shown.String())
		}
	}
}

func TestNoWarningWhereTheConfigIsFine(t *testing.T) {
	if o := options0(t, withConfig(t, "theme = \"dracula\"\nmax-desks = 3\nmotion = \"calm\"\n")); len(o.warnings) != 0 {
		t.Errorf("%q", o.warnings)
	}
	if o := options0(t, env("HOME", t.TempDir(), "XDG_RUNTIME_DIR", t.TempDir())); len(o.warnings) != 0 {
		t.Errorf("a missing file: %q", o.warnings)
	}
	// Nothing draws a pet yet: what is wrong with one is neither said nor logged.
	if o := options0(t, withConfig(t, "[[pets]]\nkind = \"fish\"\n")); len(o.warnings) != 0 {
		t.Errorf("a pet of no kind there is: %q", o.warnings)
	}
}

func TestTheFlagChoosesALayout(t *testing.T) {
	for _, tc := range []struct {
		config string
		args   []string
		want   string
	}{
		{"", nil, ""},
		{"", []string{"--layout", "open-floor"}, "open-floor"},
		{"layout = \"open-floor\"\n", nil, "open-floor"},
		{"", []string{"--layout", "office"}, "office"},
		{"layout = \"office\"\n", nil, "office"},
		{"layout = \"nope\"\n", []string{"--layout", "open-floor"}, "open-floor"},
		{"layout = \"nope\"\n", nil, ""},
	} {
		if got := options0(t, withConfig(t, tc.config), tc.args...).layout; got != tc.want {
			t.Errorf("%q %v: layout %q, want %q", tc.config, tc.args, got, tc.want)
		}
	}
	for _, args := range [][]string{{"--layout", "nope"}, {"--layout", ""}, {"--layout="}} {
		for _, config := range []string{"", "layout = \"open-floor\"\n"} {
			_, err := parseOptions(args, withConfig(t, config), io.Discard)
			if err == nil {
				t.Fatalf("%v accepted over %q", args, config)
			}
			if args[len(args)-1] == "nope" && !strings.Contains(err.Error(), "nope") {
				t.Errorf("%v: %q does not name the value", args, err)
			}
			if !strings.Contains(err.Error(), "open-floor") {
				t.Errorf("%v: %q does not list the layouts", args, err)
			}
		}
	}
}
