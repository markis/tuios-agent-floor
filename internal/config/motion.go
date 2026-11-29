package config

import (
	"strings"

	"tuios-agent-floor/internal/scene/clock"
)

// Motion is how much of the office moves, as the file and the flag name it.
type Motion int

const (
	// Auto is what the link affords: calmer where a repaint is dear.
	Auto Motion = iota
	Full
	Calm
	Still
)

var motionNames = [...]string{Auto: "auto", Full: "full", Calm: "calm", Still: "still"}

func (m Motion) String() string {
	if m < 0 || int(m) >= len(motionNames) {
		return "unknown"
	}
	return motionNames[m]
}

// ParseMotion is the mode a name spells exactly, as the reference reads it.
func ParseMotion(name string) (Motion, bool) {
	for m, n := range motionNames {
		if n == name {
			return Motion(m), true
		}
	}
	return Auto, false
}

// Resolve is the tier this mode names, Auto being the one the environment affords.
func (m Motion) Resolve(getenv func(string) string) clock.Motion {
	switch m {
	case Full:
		return clock.Full
	case Calm:
		return clock.Calm
	case Still:
		return clock.Still
	case Auto:
		if viaTmux(getenv) || viaSSH(getenv) {
			return clock.Calm
		}
	}
	return clock.Full
}

// set is a variable that says something: a blank value is none.
func set(getenv func(string) string, name string) bool {
	return strings.TrimSpace(getenv(name)) != ""
}

// viaSSH is whether every repaint crosses a network: what a session's sshd sets.
func viaSSH(getenv func(string) string) bool {
	return set(getenv, "SSH_CONNECTION") || set(getenv, "SSH_TTY")
}

// viaTmux is whether tmux redraws every repaint: a tmux client ($TMUX), or the TERM that tmux
// gives, which carries over ssh, or the terminal named tmux.
func viaTmux(getenv func(string) string) bool {
	return set(getenv, "TMUX") || strings.HasPrefix(getenv("TERM"), "tmux") || getenv("TERM_PROGRAM") == "tmux"
}
