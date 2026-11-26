package tui

import "errors"

var (
	errNoColor      = errors.New("color is disabled by $NO_COLOR; unset it to run the office")
	errDumbTerminal = errors.New("$TERM is \"dumb\", a terminal without color or escape sequences; use a graphical terminal")
)

// CheckEnvironment refuses terminals where the office would be unreadable:
// it has no black-and-white form.
func CheckEnvironment(getenv func(string) string) error {
	if getenv("NO_COLOR") != "" {
		return errNoColor
	}
	if getenv("TERM") == "dumb" {
		return errDumbTerminal
	}
	return nil
}
