package tuios

import (
	"time"

	"tuios-office/internal/agent"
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

// Client is client, for the external tests.
func (s *Source) Client() *Client { return s.client() }
