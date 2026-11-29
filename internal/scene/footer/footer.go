// Package footer is the office's status line, the terminal's last row: what the
// agents of the floor shown are doing, or the one warning that outranks them, then
// the key hints, right-flushed to the row's width. It ports the reference's footer
// model. Nothing here draws, and nothing here reads a scene: its Inputs are
// counted elsewhere.
package footer

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/theme"
)

const (
	// sep is what stands between two segments.
	sep = " · "
	// floorKeys hints at the keys that change floors.
	floorKeys = " [↑↓]"
	ellipsis  = "…"
)

// Inputs is everything a footer says.
type Inputs struct {
	// Counts is the floor shown's agents in each state, and Tools what the running
	// ones among them run.
	Counts tally.Counts
	Tools  []tally.ToolCount
	// Floor is the floor shown, 0 the ground floor, and Floors how many its
	// building has; a building of one floor names no floor.
	Floor, Floors int
	// PerFloor is each floor's agents in the whole office: another floor's prompt
	// shows as a cue.
	PerFloor [agent.MaxFloors]tally.Counts
	// Unseated is the office's agents with no desk, on no floor: their prompts join
	// the floor shown's.
	Unseated tally.Counts
	// All is how many agents the whole office holds.
	All int
	// Warning is the one warning to show, "" for none: it outranks every count.
	Warning string
	// Keys is the key hints that end the row; ShortKeys the fewer that keep the counts
	// where Keys leaves no room for them ("" for none); AlertKeys the fewest, which a
	// warning keeps, and a row too narrow for the others.
	Keys, ShortKeys, AlertKeys string
}

// Of is the footer of in, width cells wide, as spans in their inks from the row's
// first cell. A warning takes the row, cut to fit, with the alert keys after it.
// Else it is the widest tier that fits with the floor's place and the keys:
// every state and the tools, the states in short, the alarm and the count, then
// the keys alone, the alert keys alone, the alert keys cut; the long keys give
// way to the short ones before the counts narrow, and the counts before the keys go. Widths count
// characters, as the reference's do: every glyph the footer writes takes one cell.
func Of(in *Inputs, width int, th *theme.Theme) []text.Span {
	width = max(width, 0)
	counts := in.Counts
	counts.RequiresAction += in.Unseated.RequiresAction
	counts.Total += in.Unseated.RequiresAction
	if in.Warning != "" {
		return warned(in.Warning, counts.RequiresAction, in.AlertKeys, width, th)
	}
	count, tails, at := strconv.Itoa(counts.Total), []string{in.Keys}, ""
	if in.ShortKeys != "" {
		tails = append(tails, in.ShortKeys)
	}
	if in.Floors > 1 {
		count += "/" + strconv.Itoa(in.All)
		at = place(in)
	}
	for i := range tails {
		tails[i] = at + tails[i]
	}
	neutral := th.UI.LabelIdle
	if counts.Total == 0 {
		// The board says the office is empty; here it is a bare count.
		return fit([][]text.Span{{{Text: " " + count + " ", Ink: neutral}}}, tails, in.AlertKeys, width, neutral)
	}
	rungs := rungsOf(&counts, th)
	return fit([][]text.Span{full(count, &rungs, in.Tools, th), medium(count, &rungs, neutral), least(count, &counts, th)},
		tails, in.AlertKeys, width, neutral)
}

// warned is a row width wide of warn, then alertKeys, which stay whatever the
// width: cut to it, never dropped. The alarm for those who need their user, need
// of them, holds on through the cut: the warning's body goes first, then the end of
// the whole.
func warned(warn string, need int, alertKeys string, width int, th *theme.Theme) []text.Span {
	keys := clip(alertKeys, width)
	avail := width - cols(keys)
	alarm := ""
	if need > 0 {
		alarm = sep + text.Alert.Glyph() + strconv.Itoa(need) + " need you"
	}
	prefix := " " + text.Warning.Glyph() + " "
	const suffix = " "
	line := prefix + warn + alarm + suffix
	if cols(line) > avail {
		switch body := avail - cols(prefix) - cols(suffix) - cols(alarm); {
		case body >= 1:
			line = prefix + clip(warn, body-1) + ellipsis + alarm + suffix
		case avail == 0:
			line = ""
		default:
			line = clip(line, avail-1) + ellipsis
		}
	}
	var spans []text.Span
	if line != "" {
		spans = append(spans, text.Span{Text: line, Ink: th.UI.LabelWarn})
	}
	if pad := width - cols(line) - cols(keys); pad > 0 {
		spans = append(spans, text.Span{Text: strings.Repeat(" ", pad), Ink: th.UI.LabelIdle})
	}
	return append(spans, text.Span{Text: keys, Ink: th.UI.LabelIdle})
}

// place is where in's floor stands: its floor of the building's, the lowest other
// floor whose agents need their user, and the keys to go there.
func place(in *Inputs) string {
	cue := ""
	for f := range in.PerFloor {
		if f != in.Floor && in.PerFloor[f].RequiresAction > 0 {
			cue = " " + text.Alert.Glyph() + "F" + strconv.Itoa(f+1)
			break
		}
	}
	return " F" + strconv.Itoa(in.Floor+1) + "/" + strconv.Itoa(in.Floors) + cue + floorKeys
}

// rung is a state the footer counts: its glyph and letter, which tell it without
// its ink, how many are in it, and its ink.
type rung struct {
	glyph, letter string
	n             int
	ink           pix.RGB
}

// rungsOf is c's states in the footer's order, those walking out last.
func rungsOf(c *tally.Counts, th *theme.Theme) [4]rung {
	return [4]rung{
		{text.Running.Glyph(), "R", c.Running, th.UI.LabelRunning},
		{text.RequiresAction.Glyph(), "A", c.RequiresAction, th.UI.LabelRequiresAction},
		{text.Idle.Glyph(), "I", c.Idle, th.UI.LabelIdle},
		{text.Exiting.Glyph(), "x", c.Exiting, th.UI.LabelExiting},
	}
}

// full is the widest tier: the count, every state with agents in it, and the
// tools, each inked by its kind.
func full(count string, rungs *[4]rung, tools []tally.ToolCount, th *theme.Theme) []text.Span {
	neutral := th.UI.LabelIdle
	spans := []text.Span{{Text: " " + count, Ink: neutral}}
	for _, r := range rungs {
		if r.n > 0 {
			spans = append(spans, text.Span{Text: sep, Ink: neutral}, text.Span{Text: r.glyph + strconv.Itoa(r.n) + " " + r.letter, Ink: r.ink})
		}
	}
	if len(tools) > 0 {
		spans = append(spans, text.Span{Text: sep, Ink: neutral})
		for i, tool := range tools {
			if i > 0 {
				spans = append(spans, text.Span{Text: " ", Ink: neutral})
			}
			spans = append(spans, text.Span{Text: tool.Token + "×" + strconv.Itoa(tool.Count), Ink: th.ToolGlow.ForKind(tool.Kind)})
		}
	}
	return append(spans, text.Span{Text: " ", Ink: neutral})
}

// medium is the count and the states in short, those walking out and the tools
// left out. With only agents walking out it has no state at all.
func medium(count string, rungs *[4]rung, neutral pix.RGB) []text.Span {
	spans := []text.Span{{Text: " " + count + sep, Ink: neutral}}
	shown := 0
	for _, r := range rungs[:3] {
		if r.n == 0 {
			continue
		}
		if shown > 0 {
			spans = append(spans, text.Span{Text: " ", Ink: neutral})
		}
		spans = append(spans, text.Span{Text: r.glyph + strconv.Itoa(r.n) + r.letter, Ink: r.ink})
		shown++
	}
	return append(spans, text.Span{Text: " ", Ink: neutral})
}

// least is the narrowest tier: the alarm, the last state to go, then the count.
func least(count string, c *tally.Counts, th *theme.Theme) []text.Span {
	if c.RequiresAction == 0 {
		return []text.Span{{Text: " " + count + " ", Ink: th.UI.LabelIdle}}
	}
	return []text.Span{
		{Text: " " + text.Alert.Glyph() + strconv.Itoa(c.RequiresAction), Ink: th.UI.LabelRequiresAction},
		{Text: sep + count + " ", Ink: th.UI.LabelIdle},
	}
}

// fit is the first of tiers that fits width with the first of tails it fits with after
// it, the longest tail first: the widest counts go first, so a footer that shows the reference's
// counts shows them whatever tail fits beside them, and the longer keys only where they fit. With
// none, the first tail that fits alone, else alertKeys, else alertKeys cut: a tail goes
// whole before it is cut.
func fit(tiers [][]text.Span, tails []string, alertKeys string, width int, neutral pix.RGB) []text.Span {
	for _, tier := range tiers {
		for _, tail := range tails {
			if spansCols(tier)+cols(tail) <= width {
				return flushed(tier, tail, width, neutral)
			}
		}
	}
	tail := clip(alertKeys, width)
	if cols(alertKeys) <= width {
		tail = alertKeys
	}
	for _, t := range tails {
		if cols(t) <= width {
			tail = t
			break
		}
	}
	return flushed(nil, tail, width, neutral)
}

// flushed is tier with tail after it, padded between so tail ends at width.
func flushed(tier []text.Span, tail string, width int, neutral pix.RGB) []text.Span {
	if pad := width - spansCols(tier) - cols(tail); pad > 0 {
		tier = append(tier, text.Span{Text: strings.Repeat(" ", pad), Ink: neutral})
	}
	return append(tier, text.Span{Text: tail, Ink: neutral})
}

// cols is the columns the footer counts s: its characters. Only a tool's token can
// hold a wide one, which the reference counts short as well.
func cols(s string) int { return utf8.RuneCountInString(s) }

func spansCols(spans []text.Span) int {
	n := 0
	for _, sp := range spans {
		n += cols(sp.Text)
	}
	return n
}

// clip is s cut to its first n characters; no ellipsis, which would read as
// content.
func clip(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}
