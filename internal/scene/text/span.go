package text

import (
	"slices"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
)

// Icon is a symbol in a line of text, named by what it means; a terminal writes
// its Glyph. The zero Icon is none.
type Icon uint8

// The icons the office writes: the reference's, less those of what is not ours
// (the star, the gateway, the sound and the panels').
const (
	// NoIcon is none: a span shows its Text.
	NoIcon Icon = iota
	// Alert is agents requiring action: the board's amber lamp, the footer's alarm.
	Alert
	// Running is agents at work.
	Running
	// Idle is agents idle.
	Idle
	// RequiresAction is an agent requiring action: the footer's rung.
	RequiresAction
	// Exiting is agents leaving.
	Exiting
	// Up is the floor indicator's arrow to a floor above.
	Up
	// NoUp is its arrow where no floor is above.
	NoUp
	// Down is its arrow to a floor below.
	Down
	// NoDown is its arrow where no floor is below.
	NoDown
	// Warning is a warning.
	Warning
)

var glyphs = [...]string{
	Alert:          "\u25b2",
	Running:        "\u25cf",
	Idle:           "\u25cb",
	RequiresAction: "\u25d0",
	Exiting:        "\u25cc",
	Up:             "\u25b2",
	NoUp:           "\u25b3",
	Down:           "\u25bc",
	NoDown:         "\u25bd",
	Warning:        "\u26a0",
}

// Glyph is what a terminal writes for i: an arrow with no floor its way is
// hollow. NoIcon writes nothing.
func (i Icon) Glyph() string {
	if int(i) < len(glyphs) {
		return glyphs[i]
	}
	return ""
}

// BadgeMarker is what a terminal leads a badge with, in its Marker's ink.
const BadgeMarker = "\u25cf"

// Span is a stretch of a line in one ink: its Icon, or its Text where it has none.
type Span struct {
	Text string
	Icon Icon
	Ink  pix.RGB
}

// Glyphs is what a terminal writes for s.
func (s Span) Glyphs() string {
	if s.Icon != NoIcon {
		return s.Icon.Glyph()
	}
	return s.Text
}

// Align is where a line's point lies on it, a cell row tall.
type Align uint8

const (
	// Over centers the line on its point, LabelGap rows above: a badge over a head.
	Over Align = iota
	// Left starts the line at its point.
	Left
	// Right ends the line at its point.
	Right
	// Center centers the line on its point.
	Center
)

// Run is one line of text a frame shows: its spans end to end, placed by At as
// Align says. Its inks are resolved, so a painter reads no theme for it.
type Run struct {
	At    layout.Point
	Align Align
	Spans []Span
	// Plate is the fill behind the line, padded a cell each side; nil leaves each
	// cell its own.
	Plate *pix.RGB
	// Bold sets the line in bold: the board's brand and the floor indicator.
	Bold bool
}

// Equal reports whether r and o are the same line: a plate is compared by its
// color.
func (r *Run) Equal(o *Run) bool {
	return r.At == o.At && r.Align == o.Align && r.Bold == o.Bold &&
		(r.Plate == nil) == (o.Plate == nil) && (r.Plate == nil || *r.Plate == *o.Plate) &&
		slices.Equal(r.Spans, o.Spans)
}

// Badge is an agent's name badge: BadgeMarker in the Marker's ink, then its Name,
// on its Plate, centered LabelGap rows over At, the top center of its figure.
type Badge struct {
	Agent  agent.ID
	At     layout.Point
	Marker pix.RGB
	Name   Span
	Plate  pix.RGB
}

// Layer is the text a frame shows over its picture, in paint order: the badges,
// the later over the earlier, then the bubbles over the badges, then the signs,
// the wall board's lines and the floor indicator, over every bubble; the card
// of the agent picked or hovered last, over everything.
type Layer struct {
	Badges  []Badge
	Bubbles []Run
	Signs   []Run
	// Within is the area each line keeps to, the layout's TextArea; the zero
	// Layer's holds no cell.
	Within layout.Bounds
	// Card is the card of the agent shown, nil for none.
	Card *Card
}

// Equal reports whether l and o show the same text in the same places.
func (l *Layer) Equal(o *Layer) bool {
	return l.Within == o.Within && slices.Equal(l.Badges, o.Badges) &&
		slices.EqualFunc(l.Bubbles, o.Bubbles, runsEqual) && slices.EqualFunc(l.Signs, o.Signs, runsEqual) &&
		l.Card.Equal(o.Card)
}

func runsEqual(a, b Run) bool { return a.Equal(&b) }

// Clone is a copy of l that shares nothing with it.
func (l *Layer) Clone() Layer {
	return Layer{
		Badges: slices.Clone(l.Badges), Bubbles: cloneRuns(l.Bubbles), Signs: cloneRuns(l.Signs),
		Within: l.Within, Card: l.Card.Clone(),
	}
}

// cloneRuns is a deep copy of runs; nil stays nil.
func cloneRuns(runs []Run) []Run {
	if runs == nil {
		return nil
	}
	c := make([]Run, len(runs))
	for i := range runs {
		r := runs[i]
		r.Spans = slices.Clone(r.Spans)
		if r.Plate != nil {
			p := *r.Plate
			r.Plate = &p
		}
		c[i] = r
	}
	return c
}
