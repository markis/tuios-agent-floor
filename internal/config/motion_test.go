package config_test

import (
	"testing"

	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/scene/clock"
)

func TestTheEnvironmentNamesTheLink(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  func(string) string
		want clock.Motion
	}{
		{"nothing", env(), clock.Full},
		{"another terminal", env("TERM", "xterm-ghostty"), clock.Full},
		{"empty TMUX", env("TMUX", ""), clock.Full},
		{"blank TMUX", env("TMUX", " \t"), clock.Full},
		{"blank SSH_CONNECTION", env("SSH_CONNECTION", " "), clock.Full},
		{"blank SSH_TTY", env("SSH_TTY", "\t"), clock.Full},
		{"TERM_PROGRAM is not tmux", env("TERM_PROGRAM", "tmuxx"), clock.Full},
		{"TERM_PROGRAM in other case", env("TERM_PROGRAM", "Tmux"), clock.Full},
		{"TERM does not start with tmux", env("TERM", "xterm-tmux"), clock.Full},
		{"TMUX", env("TMUX", "/tmp/tmux-501/default,1,0"), clock.Calm},
		{"TERM carried over ssh", env("TERM", "tmux-256color"), clock.Calm},
		{"TERM tmux", env("TERM", "tmux"), clock.Calm},
		{"TERM_PROGRAM", env("TERM_PROGRAM", "tmux"), clock.Calm},
		{"SSH_CONNECTION", env("SSH_CONNECTION", "10.0.0.2 51234 10.0.0.1 22"), clock.Calm},
		{"SSH_TTY", env("SSH_TTY", "/dev/pts/4"), clock.Calm},
	} {
		if got := config.Auto.Resolve(tc.env); got != tc.want {
			t.Errorf("%s: auto is %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Auto takes what the link affords; any other mode overrides it.
func TestAMotionModeOverridesOnlyWhatAutoWouldTake(t *testing.T) {
	for _, link := range []func(string) string{env(), env("TMUX", "x"), env("SSH_TTY", "x")} {
		afforded := config.Auto.Resolve(link)
		if afforded != clock.Full && afforded != clock.Calm {
			t.Fatalf("auto is %v", afforded)
		}
		for mode, want := range map[config.Motion]clock.Motion{
			config.Full: clock.Full, config.Calm: clock.Calm, config.Still: clock.Still,
		} {
			if got := mode.Resolve(link); got != want {
				t.Errorf("%v gave %v, want %v", mode, got, want)
			}
		}
	}
}

// A mode is spelled as it is parsed, and nothing else is a mode.
func TestAMotionIsParsedFromItsName(t *testing.T) {
	for _, m := range []config.Motion{config.Auto, config.Full, config.Calm, config.Still} {
		if got, ok := config.ParseMotion(m.String()); !ok || got != m {
			t.Errorf("%v is parsed as %v, %v", m, got, ok)
		}
	}
	for _, name := range []string{"", "Auto", "stil", " full", "unknown"} {
		if m, ok := config.ParseMotion(name); ok {
			t.Errorf("%q is %v", name, m)
		}
	}
}
