package text

import (
	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
)

// BadgeCells is a badge's width in cells, its marker included: a label is cut to
// what the marker leaves. A badge may run this far past its desk's width.
const BadgeCells = layout.DeskW + badgeOverhang

// badgeOverhang is the cells a badge may run past its desk's width.
const badgeOverhang = 4

// A decoded label ends in an ellipsis only past agent.MaxFieldChars chars, and a
// badge keeps no more chars than cells (Nameplate.Fit), so it never shows the mark.
var _ [agent.MaxFieldChars - BadgeCells - 1]struct{}

// badgeTone is the tone of an agent's activity a badge's name is inked in.
type badgeTone uint8

const (
	toneRunning badgeTone = iota
	toneRequiresAction
	toneIdle
	toneExiting
)

// ink is t's theme role, the one every badge reads.
func (t badgeTone) ink(th *theme.Theme) pix.RGB {
	switch t {
	case toneExiting:
		return th.UI.LabelExiting
	case toneRunning:
		return th.UI.LabelRunning
	case toneRequiresAction:
		return th.UI.LabelRequiresAction
	case toneIdle:
	}
	return th.UI.LabelIdle
}

// toneOf is s's badge tone: exiting over whatever it last did.
func toneOf(s *agent.Slot) badgeTone {
	if s.ExitingAt != nil {
		return toneExiting
	}
	switch s.State.Kind {
	case agent.ActivityRunning:
		return toneRunning
	case agent.ActivityRequiresAction:
		return toneRequiresAction
	case agent.ActivityIdle:
	}
	return toneIdle
}

// BadgeInk is the colors of a badge's two parts: the name in its activity's tone,
// which every theme holds at text contrast, and the source's identity on the
// marker, a graphic, since a source's hue as text can fall below that.
type BadgeInk struct {
	// Marker is the source's hue, else the name's tone.
	Marker pix.RGB
	// Name is the tone.
	Name pix.RGB
}

// InkOf is s's BadgeInk. Its marker reads the agent's source, never its label,
// which an agent with no cwd wears as a bare prefix and a renamed one as its own
// name.
func InkOf(s *agent.Slot, th *theme.Theme) BadgeInk {
	name := toneOf(s).ink(th)
	marker, ok := th.Source.ByPrefix(agent.LabelPrefix(s.Source))
	if !ok {
		marker = name
	}
	return BadgeInk{Marker: marker, Name: name}
}

// badgeText is name as a badge shows it after its marker: fit to the cells the
// marker leaves.
func badgeText(name Nameplate) string {
	return name.Fit(BadgeCells - Cells(BadgeMarker))
}

// NewBadge is s's badge hung over at, its figure's label anchor: its name among
// names, inked as InkOf says, on the plate every badge sits on.
func NewBadge(at layout.Point, s *agent.Slot, names Namesakes, th *theme.Theme) Badge {
	ink := InkOf(s, th)
	return Badge{
		Agent:  s.ID,
		At:     at,
		Marker: ink.Marker,
		Name:   Span{Text: badgeText(names.Nameplate(s)), Ink: ink.Name},
		Plate:  th.UI.TooltipBg,
	}
}

// bubbleLift is how far a bubble hangs above its speaker's badge point: two cell
// rows (display/text.rs:119-121).
const bubbleLift = 2 * layout.CellRows

// NewBubble is line as a speech bubble over b: centered over its point, bubbleLift
// above it (to the top at most), in the tooltip's ink on its plate.
func NewBubble(b *Badge, line string, th *theme.Theme) Run {
	return Run{
		At:    layout.Point{X: b.At.X, Y: max(b.At.Y-bubbleLift, 0)},
		Align: Over,
		Spans: []Span{{Text: line, Ink: th.UI.TooltipText}},
		Plate: &th.UI.TooltipBg,
	}
}
