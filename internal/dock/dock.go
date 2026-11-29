// Package dock keeps the text of the plugin's dock cell current: how many agents work and how many
// need the user.
package dock

import (
	"context"
	"strconv"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/text"
)

// Every is how often the cell is checked: at most 4 changes a second, where tuios allows 8.
const Every = 250 * time.Millisecond

// Text is the cell's text for counts: "office ●N ◐M".
func Text(c tally.Counts) string {
	return "office " + text.Running.Glyph() + strconv.Itoa(c.Running) + " " +
		text.RequiresAction.Glyph() + strconv.Itoa(c.RequiresAction)
}

// Cell keeps one dock cell current.
type Cell struct {
	// Scene is the office as it is now.
	Scene func() *agent.Scene
	// Set writes the cell's text.
	Set func(ctx context.Context, text string) error
	// Log is told of a failure of Set: the first, and then each that says something else than the
	// one logged last.
	Log func(err error)
	// Every is the time between two checks.
	Every time.Duration
}

// Run checks the cell each Every, and sets it when its text differs from the last that was set.
// A failed set leaves the last text as it was, so the next check tries again. It returns when ctx ends.
func (c *Cell) Run(ctx context.Context) {
	tick := time.NewTicker(c.Every)
	defer tick.Stop()
	var last, logged string
	var set, told bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		want := Text(tally.Of(c.Scene()))
		if set && want == last {
			continue
		}
		err := c.Set(ctx, want)
		if err == nil {
			last, set = want, true
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if msg := err.Error(); !told || msg != logged {
			logged, told = msg, true
			c.Log(err)
		}
	}
}
