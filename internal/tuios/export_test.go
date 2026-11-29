package tuios

import (
	"time"

	"tuios-agent-floor/internal/agent"
)

// SetMergeFunc has the sources started from now on merge with f, until the
// function it returns puts Merge back.
func SetMergeFunc(f func(*agent.Scene, *Lists, map[agent.ID]*agent.ToolUse, time.Time) map[agent.ID]Pane) func() {
	old := mergeFunc
	mergeFunc = f
	return func() { mergeFunc = old }
}

// Backoff is how long the source waits before it tries to reach tuios again,
// once that many tries in a row have failed.
func Backoff(failures int) time.Duration { return backoff(failures) }

// PaneOf is paneOf, for the external tests.
func (s *Source) PaneOf(id agent.ID) (Pane, agent.Label, bool) { return s.paneOf(id) }

// SetHostPollEvery has the sources started from now on read the machines every
// d while one is followed by polling, until the function it returns puts the
// wait back.
func SetHostPollEvery(d time.Duration) func() {
	old := hostPollEvery
	hostPollEvery = d
	return func() { hostPollEvery = old }
}
