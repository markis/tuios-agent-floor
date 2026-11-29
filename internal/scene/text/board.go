package text

import (
	"strconv"
	"strings"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// The wall board: the lines the terminal writes inside the neon sign's dark
// interior. Its brand on the first, the office's mood on the second (the tally and
// a plain-English line, swapped by a split-flap roll), and on the third how long
// the office has been open, the floor shown and the day's count.

// BoardBrand is the board's first line. It carries no version: the board is in
// every still, so a version here would change all of them at each release.
const BoardBrand = "tuios-agent-floor"

// Tone is the role a stretch of the board is inked in.
type Tone uint8

const (
	// ToneBrand is the brand's: the neon's.
	ToneBrand Tone = iota
	// ToneRunning is a running count's.
	ToneRunning
	// ToneRequiresAction is the count of those waiting on their user.
	ToneRequiresAction
	// ToneIdle is an idle count's.
	ToneIdle
	// ToneDim is muted context and separators, and a flap mid-roll.
	ToneDim
)

// ink is t's theme role, the one every board reads.
func (t Tone) ink(th *theme.Theme) pix.RGB {
	switch t {
	case ToneBrand:
		return th.UI.NeonBrand
	case ToneRunning:
		return th.UI.LabelRunning
	case ToneRequiresAction:
		return th.UI.LabelRequiresAction
	case ToneIdle:
		return th.UI.LabelIdle
	case ToneDim:
	}
	return th.UI.TooltipDim
}

// Segment is a stretch of the board in one tone: its Icon, or its Text where it
// has none. The separators between segments are in them.
type Segment struct {
	Text string
	Icon Icon
	Tone Tone
}

// Glyphs is what a terminal writes for s.
func (s Segment) Glyphs() string { return Span{Text: s.Text, Icon: s.Icon}.Glyphs() }

// segsCells is the cells segs take, end to end.
func segsCells(segs []Segment) int {
	n := 0
	for _, s := range segs {
		n += Cells(s.Glyphs())
	}
	return n
}

// Board is the whole wall board: the brand, the mood and the context lines.
type Board struct {
	Brand   Segment
	Mood    []Segment
	Context []Segment
	// Waiting is whether someone on its floor waits on their user.
	Waiting bool
	// Ink is what the brand is written in on a sign that writes it in an ink of
	// its own (WriteOn); nil writes it in its tone's, the neon's.
	Ink *pix.RGB
}

// WriteOn has b written as the theme's sign writes it, in th's colors: on a
// neon in the neon's brand hue, as it is; on a sign of art in the sign's ink,
// or in its alert ink while someone waits, where signals show the neon's
// alert.
func (b *Board) WriteOn(sign *world.Sign, signals *world.Signals, th *theme.Theme) {
	s := sign.Sprite
	if s == nil {
		return
	}
	field := s.Ink
	if b.Waiting && signals.NeonAlert {
		field = s.AlertInk
	}
	// A color of every variant (world.Load).
	if c, ok := th.Color(field); ok {
		b.Ink = &c
	}
}

// Place is where a floor stands in its building: its index, 0 the ground floor,
// and how many floors the building has.
type Place struct {
	Index, Floors int
}

// blinkHalfMS is how long the requires-action lamp holds lit, then dark. A whole
// number of them fits an hour, so a still on the hour shows it lit.
const blinkHalfMS = 600

// lampLit is whether the requires-action lamp is lit ms into the beat.
func lampLit(ms uint64) bool { return ms/blinkHalfMS%2 == 0 }

// lamp is the lamp for agents in tone, the requires-action one dim while it
// blinks off.
func lamp(tone Tone, lit bool) Segment {
	icon := Idle
	switch tone {
	case ToneRequiresAction:
		icon = Alert
		if !lit {
			tone = ToneDim
		}
	case ToneRunning:
		icon = Running
	case ToneBrand, ToneIdle, ToneDim:
	}
	return Segment{Icon: icon, Tone: tone}
}

// boardMoodSegments is the board's tally: a lamp and a count for each state
// someone present is in, the requires-action lamp dark unless lit, in words
// short enough for a board width cells wide. One walking out is no part of the
// mood. Its text is ASCII and each lamp one cell, so a roll keeps every column in
// place.
func boardMoodSegments(c tally.Counts, lit bool, width int) []Segment {
	if tally.MoodOf(c).Kind == tally.MoodEmpty {
		return []Segment{{Text: "\u2014 office empty \u2014", Tone: ToneDim}}
	}
	build := func(words [3]string) []Segment {
		var segs []Segment
		for i, row := range [...]struct {
			n    int
			tone Tone
		}{{c.RequiresAction, ToneRequiresAction}, {c.Running, ToneRunning}, {c.Idle, ToneIdle}} {
			if row.n == 0 {
				continue
			}
			if segs != nil {
				segs = append(segs, Segment{Text: "  ", Tone: ToneDim})
			}
			segs = append(segs, lamp(row.tone, lit), Segment{Text: strconv.Itoa(row.n) + " " + words[i], Tone: row.tone})
		}
		return segs
	}
	if full := build([3]string{"req", "run", "idle"}); segsCells(full) <= width {
		return full
	}
	return build([3]string{"rq", "rn", "id"})
}

// persona is one plain-English line: fixed text, or the mood's agent count and
// then text.
type persona struct {
	text   string
	counts bool
}

// The plain-English pools. The pools of one carry no count, so one agent is never
// made plural.
var (
	personaAlertOne    = []persona{{"someone needs you!", false}, {"psst. your turn.", false}}
	personaAlertMany   = []persona{{"agents need you!", true}, {"require action...", true}}
	personaRunningOne  = []persona{{"heads down, shipping", false}, {"do not disturb :)", false}}
	personaRunningMany = []persona{{"heads down, shipping", false}, {"brains running", true}, {"do not disturb :)", false}}
	personaCalm        = []persona{{"quiet... too quiet", false}, {"coffee break?", false}}
)

// boardPersonaSegments is the plain-English face of mood after its lamp, pick
// turning the pool. False keeps the board on its tally: for a line too wide for a
// board width cells wide, which unlike the tally cannot shorten, and for an empty
// office, whose tally reads in plain English already.
func boardPersonaSegments(mood tally.Mood, pick uint64, lit bool, width int) ([]Segment, bool) {
	var (
		pool []persona
		tone Tone
	)
	switch mood.Kind {
	case tally.MoodAlert:
		pool, tone = personaAlertMany, ToneRequiresAction
		if mood.Agents == 1 {
			pool = personaAlertOne
		}
	case tally.MoodRunning:
		pool, tone = personaRunningMany, ToneRunning
		if mood.Agents == 1 {
			pool = personaRunningOne
		}
	case tally.MoodCalm:
		pool, tone = personaCalm, ToneIdle
	case tally.MoodEmpty:
		return nil, false
	}
	line := pool[pick%uint64(len(pool))]
	words := " " + line.text
	if line.counts {
		words = " " + strconv.Itoa(mood.Agents) + words
	}
	segs := []Segment{lamp(tone, lit), {Text: words, Tone: tone}}
	return segs, segsCells(segs) <= width
}

// The second line takes turns in equal halves, tally, persona, tally, each held
// and then rolling into the next, so that the roll ends on the hand-over. An even
// half is the tally's, so a still on the hour opens on it.
const (
	flapHalfMS = 4_000
	// A column lands flapSettleBaseMS into a roll, and flapSettleStepMS later for
	// each column left of it, so that a roll settles left to right.
	flapSettleBaseMS = 140
	flapSettleStepMS = 24
	// flapTickMS is how long one glyph of the drum shows.
	flapTickMS = 60
	// flapDrum is the drum, in its rolling order: ASCII, so that a rolling line
	// keeps a cell a char. Only text rolls; an icon's column switches as it lands.
	flapDrum = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#%&*+=<>/?"
)

// flapSettleMS is when column col lands, in ms from the roll's start.
func flapSettleMS(col uint64) uint64 { return flapSettleBaseMS + col*flapSettleStepMS }

// flapRollMS is how long a roll cols wide takes: until its last column lands.
func flapRollMS(cols int) uint64 {
	if cols < 1 {
		return flapSettleBaseMS
	}
	return flapSettleMS(uint64(cols - 1))
}

// flap is a column of a rolling line: a char, or an icon.
type flap struct {
	ch   rune
	icon Icon
	tone Tone
}

// blank is whether f shows nothing, whatever its tone: a blank's tone is unseen.
func (f flap) blank() bool { return f.icon == NoIcon && f.ch == ' ' }

// same is whether f and o show one glyph, whatever their tones.
func (f flap) same(o flap) bool { return f.icon == o.icon && f.ch == o.ch }

var blankFlap = flap{ch: ' ', tone: ToneDim}

// flapCells is segs a column at a time.
func flapCells(segs []Segment) []flap {
	var cells []flap
	for _, s := range segs {
		if s.Icon != NoIcon {
			cells = append(cells, flap{icon: s.Icon, tone: s.Tone})
			continue
		}
		for _, ch := range s.Text {
			cells = append(cells, flap{ch: ch, tone: s.Tone})
		}
	}
	return cells
}

// flapRoll is from rolling into to, sinceMS into the roll. A real flap only rolls
// forward and stops on its letter, so a column shows the drum's glyphs up to its
// target, never noise, and a column that is not changing does not move.
func flapRoll(from, to []flap, sinceMS uint64) []Segment {
	cells := make([]flap, max(len(from), len(to)))
	for col := range cells {
		cells[col] = rollColumn(flapAt(from, col), flapAt(to, col), uint64(col), sinceMS)
	}
	for len(cells) > 0 && cells[len(cells)-1].blank() {
		cells = cells[:len(cells)-1]
	}
	return segmentsOf(cells)
}

// flapAt is column col of a line, blank past its end.
func flapAt(line []flap, col int) flap {
	if col < len(line) {
		return line[col]
	}
	return blankFlap
}

// rollColumn is column col rolling from old to next, sinceMS into the roll.
func rollColumn(old, next flap, col, sinceMS uint64) flap {
	settle := flapSettleMS(col)
	unchanged := old == next || (old.blank() && next.blank())
	// An icon only re-inked takes its new tone at once, so the requires-action
	// lamp blinks through a roll.
	reinked := old.icon != NoIcon && old.same(next)
	switch {
	case sinceMS >= settle || unchanged || reinked:
		return next
	case next.icon != NoIcon || old.icon != NoIcon:
		return old
	}
	// A glyph the drum lacks rolls in from a spot of its column's own.
	drumLen := uint64(len(flapDrum))
	home := col % drumLen
	if i := strings.IndexRune(flapDrum, toASCIIUpper(next.ch)); i >= 0 {
		home = uint64(i)
	}
	flipsLeft := (settle - sinceMS + flapTickMS - 1) / flapTickMS
	return flap{ch: rune(flapDrum[(home+drumLen-flipsLeft%drumLen)%drumLen]), tone: ToneDim}
}

// segmentsOf is a rolling line's cells as segments: each icon its own, each run of
// chars in one tone one.
func segmentsOf(cells []flap) []Segment {
	var segs []Segment
	for _, c := range cells {
		if c.icon != NoIcon {
			segs = append(segs, Segment{Icon: c.icon, Tone: c.tone})
			continue
		}
		if n := len(segs); n > 0 && segs[n-1].Icon == NoIcon && segs[n-1].Tone == c.tone {
			segs[n-1].Text += string(c.ch)
			continue
		}
		segs = append(segs, Segment{Text: string(c.ch), Tone: c.tone})
	}
	return segs
}

// toASCIIUpper is r upper-cased if it is an ASCII letter, else r.
func toASCIIUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 'a' + 'A'
	}
	return r
}

// boardMoodAt is the second line ms into the beat, on a board width cells wide.
func boardMoodAt(c tally.Counts, ms uint64, width int) []Segment {
	lit := lampLit(ms)
	tallied := boardMoodSegments(c, lit, width)
	half := ms / flapHalfMS
	said, ok := boardPersonaSegments(tally.MoodOf(c), half/2, lit, width)
	if !ok {
		return tallied
	}
	showing, next := tallied, said
	if half%2 == 1 {
		showing, next = said, tallied
	}
	roll := flapRollMS(max(segsCells(showing), segsCells(next)))
	if into := ms%flapHalfMS + roll; into >= flapHalfMS {
		return flapRoll(flapCells(showing), flapCells(next), into-flapHalfMS)
	}
	return showing
}

// compactHMS is secs as "{h}h{m}m", "{m}m" or "<1m".
func compactHMS(secs uint64) string {
	switch {
	case secs >= 3600:
		return strconv.FormatUint(secs/3600, 10) + "h" + strconv.FormatUint(secs%3600/60, 10) + "m"
	case secs >= 60:
		return strconv.FormatUint(secs/60, 10) + "m"
	}
	return "<1m"
}

// sceneUptimeSecs is the age of the oldest agent of s in whole seconds: any still
// there, one walking out included, but none created after now. Nobody's is 0.
func sceneUptimeSecs(s *agent.Scene, now time.Time) uint64 {
	if s == nil {
		return 0
	}
	var oldest time.Duration
	for _, sl := range s.Agents {
		if !sl.CreatedAt.After(now) {
			oldest = max(oldest, now.Sub(sl.CreatedAt))
		}
	}
	return uint64(oldest / time.Second)
}

// BuildBoard is the whole board, its text fit to width cells, the sign's dark
// interior: c tallied on the second line, beat turning its flap, and on the
// third uptimeSecs, the floor's place where its building has more than one, and
// headline, which gives way first when the line cannot hold it. An empty
// headline is none. The separators are in the segments.
func BuildBoard(c tally.Counts, uptimeSecs uint64, place Place, headline string, beat clock.Beat, width int) Board {
	context := []Segment{{Text: "up " + compactHMS(uptimeSecs), Tone: ToneDim}}
	if place.Floors > 1 {
		context = append(context, Segment{Text: "  F" + strconv.Itoa(place.Index+1) + "/" + strconv.Itoa(place.Floors), Tone: ToneDim})
	}
	if headline != "" {
		said := Segment{Text: "  " + headline, Tone: ToneDim}
		if segsCells(context)+segsCells([]Segment{said}) <= width {
			context = append(context, said)
		}
	}
	return Board{
		Brand:   Segment{Text: BoardBrand, Tone: ToneBrand},
		Mood:    boardMoodAt(c, beat.MS(), width),
		Context: context,
		Waiting: tally.MoodOf(c).Kind == tally.MoodAlert,
	}
}

// WallBoard is the board over floor, the agents of the floor drawn (its
// projection; nil for nobody) standing at place, its text fit to width cells:
// their tally, their oldest's age and the day's count, at timing.
func WallBoard(floor *agent.Scene, place Place, timing clock.Timing, width int) Board {
	var (
		c        tally.Counts
		headline string
	)
	if floor != nil {
		c, headline = tally.Of(floor), tally.Today(floor.Today)
	}
	return BuildBoard(c, sceneUptimeSecs(floor, timing.Now), place, headline, timing.Beat, width)
}

// Runs is b's lines as a frame shows them on board, the sign's text box: the
// brand at its top-left, in bold and in b's ink where it has one, then the mood
// and the context a cell row each, every cell keeping its own background.
func (b *Board) Runs(th *theme.Theme, board layout.Bounds) []Run {
	spans := func(segs ...Segment) []Span {
		out := make([]Span, len(segs))
		for i, s := range segs {
			out[i] = Span{Text: s.Text, Icon: s.Icon, Ink: s.Tone.ink(th)}
		}
		return out
	}
	line := func(n int) layout.Point { return layout.Point{X: board.X, Y: board.Y + n*layout.CellRows} }
	brand := spans(b.Brand)
	if b.Ink != nil {
		brand[0].Ink = *b.Ink
	}
	return []Run{
		{At: line(0), Align: Left, Spans: brand, Bold: true},
		{At: line(1), Align: Left, Spans: spans(b.Mood...)},
		{At: line(2), Align: Left, Spans: spans(b.Context...)},
	}
}
