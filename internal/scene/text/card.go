package text

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
)

// The card's budgets, in cells.
const (
	cardDetailCells  = 34 // tooltip.rs:24 DETAIL_CHARS
	cardToolCells    = 16
	cardTypeCells    = 16
	cardFolderCells  = 30 // tooltip.rs:395 short_cwd MAX
	cardUnderCells   = 34
	cardSubagentRows = 4
	cardSep          = " \u00b7 "
)

const (
	glyphUnder     = "\u21b3"
	glyphAsked     = "\u203a"
	glyphMachine   = "\u2302"
	glyphFolder    = "\u25a4"
	glyphModel     = "\u2605"
	glyphClock     = "\u25f7"
	glyphDone      = "\u2713"
	glyphFailed    = "\u2717"
	glyphStopped   = "\u25a0"
	cardEllipsis   = "\u2026"
	cardLeadIndent = "  "
)

// CardSpan is a stretch of a card's row in one ink.
type CardSpan struct {
	Text string
	Ink  pix.RGB
	Bold bool
}

// CardPart is which row of a card a CardRow is.
type CardPart uint8

// The parts of a card, top to bottom.
const (
	PartHeading CardPart = iota
	PartRule
	PartState
	PartDetail
	PartUnder
	PartTask
	PartPrompt
	PartMachine
	PartFolder
	PartModel
	PartStats
	PartSubagents
)

// CardRow is one row of a card: Left from its left edge, Right flush with its right
// edge (the heading's suffix only).
type CardRow struct {
	Part  CardPart
	Left  []CardSpan
	Right *CardSpan
}

// CardRows is what s's card says, top to bottom, each row only when it has
// something to say. office is the whole office: a subagent's lead may be on another
// floor. Every agent string is stripped of what drives a terminal; the long ones
// are cut by cells.
func CardRows(s *agent.Slot, office *agent.Scene, th *theme.Theme, now time.Time) []CardRow {
	c := cardInks{ui: &th.UI, th: th}
	rows := []CardRow{c.heading(s), {Part: PartRule}, c.state(s)}
	for _, row := range []*CardRow{
		c.detail(s), c.under(s, office), c.task(s), c.prompt(s), c.machine(s), c.folder(s), c.model(s), c.stats(s, now),
	} {
		if row != nil {
			rows = append(rows, *row)
		}
	}
	return append(rows, c.subagents(s)...)
}

type cardInks struct {
	ui *theme.UIColors
	th *theme.Theme
}

func (c cardInks) dim(text string) CardSpan  { return CardSpan{Text: text, Ink: c.ui.TooltipDim} }
func (c cardInks) text(text string) CardSpan { return CardSpan{Text: text, Ink: c.ui.TooltipText} }

// plain is a row of one TooltipText span, or of one TooltipDim span.
func (c cardInks) plain(part CardPart, text string) *CardRow {
	return &CardRow{Part: part, Left: []CardSpan{c.text(text)}}
}

func (c cardInks) faint(part CardPart, text string) *CardRow {
	return &CardRow{Part: part, Left: []CardSpan{c.dim(text)}}
}

func safe(s string) string { return agent.StripUnsafe(s) }

func (c cardInks) heading(s *agent.Slot) CardRow {
	prefix := "[" + padRight(agent.LabelPrefix(s.Source), 2) + "]"
	tagInk, ok := c.th.Source.ByPrefix(agent.LabelPrefix(s.Source))
	if !ok {
		tagInk = c.ui.TooltipText
	}
	tail := c.dim(SuffixOf(s.ID).Tail())
	return CardRow{
		Part: PartHeading,
		Left: []CardSpan{
			{Text: prefix, Ink: tagInk},
			{Text: " " + safe(s.Label.Text), Ink: c.ui.TooltipTitle, Bold: true},
		},
		Right: &tail,
	}
}

func padRight(s string, cells int) string {
	if pad := cells - Cells(s); pad > 0 {
		return s + strings.Repeat(" ", pad)
	}
	return s
}

// stateWord is the glyph and word of what s is doing, in its rung's ink; leaving
// first, whatever its state.
func (c cardInks) stateWord(s *agent.Slot) stateLook {
	switch {
	case s.ExitingAt != nil:
		return stateLook{Exiting.Glyph(), "leaving", c.ui.LabelExiting}
	case s.State.Kind == agent.ActivityRunning:
		return stateLook{Running.Glyph(), "working", c.ui.LabelRunning}
	case s.State.Kind == agent.ActivityRequiresAction:
		return stateLook{RequiresAction.Glyph(), "needs you", c.ui.LabelRequiresAction}
	case s.State.Kind == agent.ActivityIdle:
	}
	return stateLook{Idle.Glyph(), "idle", c.ui.LabelIdle}
}

// stateLook is how a card writes a state: a glyph and a word in the rung's ink.
type stateLook struct {
	glyph, word string
	ink         pix.RGB
}

// toolInFlight is s's tool while it works on one and is not leaving; nil otherwise.
func toolInFlight(s *agent.Slot) *agent.ToolUse {
	if s.ExitingAt != nil || s.State.Kind != agent.ActivityRunning {
		return nil
	}
	return s.State.Item
}

func (c cardInks) state(s *agent.Slot) CardRow {
	look := c.stateWord(s)
	row := CardRow{Part: PartState, Left: []CardSpan{{Text: look.glyph + " " + look.word, Ink: look.ink}}}
	if item := toolInFlight(s); item != nil && item.Detail != nil {
		if tool := safe(*item.Detail); tool != "" {
			row.Left = append(row.Left, c.dim(cardSep),
				CardSpan{Text: ellipsized(tool, cardToolCells), Ink: c.th.ToolGlow.ForKind(item.Kind)})
		}
	}
	return row
}

func (c cardInks) detail(s *agent.Slot) *CardRow {
	if s.ExitingAt != nil {
		return nil
	}
	if item := toolInFlight(s); item != nil && item.Target != nil {
		if target := safe(*item.Target); target != "" {
			return c.plain(PartDetail, cardLeadIndent+ellipsized(target, cardDetailCells))
		}
	}
	if s.State.Kind == agent.ActivityRequiresAction && s.State.Reason != nil {
		if reason := safe(*s.State.Reason); strings.TrimSpace(reason) != "" {
			return c.plain(PartDetail, cardLeadIndent+"?"+ellipsized(reason, cardDetailCells))
		}
	}
	return nil
}

func (c cardInks) under(s *agent.Slot, office *agent.Scene) *CardRow {
	if s.ParentID == nil || office == nil {
		return nil
	}
	lead := office.Agents[*s.ParentID]
	if lead == nil {
		return nil
	}
	var floor []*agent.Slot
	for _, a := range office.Sorted() {
		if sameFloor(a.Desk, lead.Desk) {
			floor = append(floor, a)
		}
	}
	plate := NamesakesOf(slices.Values(floor)).Nameplate(lead)
	return c.faint(PartUnder, glyphUnder+" under "+plate.Fit(cardUnderCells))
}

// sameFloor: both on one floor, or both with no desk.
func sameFloor(a, b *agent.FloorDesk) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Floor == b.Floor
}

func (c cardInks) task(s *agent.Slot) *CardRow {
	if s.Sub == nil || safe(s.Sub.Description) == "" {
		return nil
	}
	return c.plain(PartTask, glyphAsked+" "+safe(s.Sub.Description))
}

func (c cardInks) prompt(s *agent.Slot) *CardRow {
	if s.ParentID != nil || s.Prompt == nil || safe(*s.Prompt) == "" {
		return nil
	}
	return c.plain(PartPrompt, glyphAsked+" "+safe(*s.Prompt))
}

func (c cardInks) machine(s *agent.Slot) *CardRow {
	host := safe(s.Host)
	if host == "" {
		return nil
	}
	return c.faint(PartMachine, glyphMachine+" "+ellipsized(host, cardFolderCells))
}

func (c cardInks) folder(s *agent.Slot) *CardRow {
	if s.Cwd == "" || s.UnknownCwd || safe(s.Cwd) == "" {
		return nil
	}
	return c.faint(PartFolder, glyphFolder+" "+shortFolder(safe(s.Cwd)))
}

func (c cardInks) model(s *agent.Slot) *CardRow {
	if s.Model == nil || safe(*s.Model) == "" {
		return nil
	}
	return c.faint(PartModel, glyphModel+" "+safe(*s.Model))
}

// statsStart is when s's time runs from, and whether tuios gave one.
func statsStart(s *agent.Slot) (time.Time, bool) {
	start := s.StateStartedAt
	switch {
	case s.ExitingAt != nil:
		start = *s.ExitingAt
	case s.Sub != nil && s.Sub.StartedAt.After(time.Unix(0, 0)):
		start = s.Sub.StartedAt
	}
	return start, start.After(time.Unix(0, 0))
}

func (c cardInks) stats(s *agent.Slot, now time.Time) *CardRow {
	var parts [][]CardSpan
	if start, ok := statsStart(s); ok {
		secs := uint64(max(0, now.Sub(start)) / time.Second)
		parts = append(parts, []CardSpan{c.dim(compactHMS(secs) + " " + c.stateWord(s).word)})
	}
	if s.Sub == nil {
		if ctx := c.context(s.Context); ctx != nil {
			parts = append(parts, []CardSpan{*ctx})
		}
		if s.Cost != nil && safe(*s.Cost) != "" {
			parts = append(parts, []CardSpan{c.dim(safe(*s.Cost))})
		}
	}
	if s.Sub != nil && s.Sub.Tools > 0 {
		noun := " tools"
		if s.Sub.Tools == 1 {
			noun = " tool"
		}
		parts = append(parts, []CardSpan{c.dim(strconv.Itoa(s.Sub.Tools) + noun)})
	}
	if len(parts) == 0 {
		return nil
	}
	row := CardRow{Part: PartStats, Left: []CardSpan{c.dim(glyphClock + " ")}}
	for i, p := range parts {
		if i > 0 {
			row.Left = append(row.Left, c.dim(cardSep))
		}
		row.Left = append(row.Left, p...)
	}
	return &row
}

// context says a pane's context as the agents view does; nil for nothing stated.
func (c cardInks) context(u *agent.ContextUse) *CardSpan {
	if u == nil {
		return nil
	}
	var text string
	switch {
	case u.Tokens > 0 && u.Window > 0:
		text = "ctx " + ctxCount(u.Tokens) + "/" + ctxCount(u.Window)
	case u.Tokens > 0:
		text = "ctx " + ctxCount(u.Tokens)
	case u.Percent != nil:
		text = "ctx " + strconv.Itoa(*u.Percent) + "%"
	default:
		return nil
	}
	if u.Near {
		return &CardSpan{Text: text + " near", Ink: c.ui.LabelWarn}
	}
	return &CardSpan{Text: text, Ink: c.ui.TooltipDim}
}

// ctxCount is a token count as the agents view writes it: 940, 61k, 1.2M, 12M.
func ctxCount(n int64) string {
	switch {
	case n >= 1_000_000:
		m := float64(n) / 1_000_000
		if n%1_000_000 == 0 || m >= 10 {
			return strconv.FormatInt(int64(m), 10) + "M"
		}
		return strconv.FormatFloat(m, 'f', 1, 64) + "M"
	case n >= 1000:
		return strconv.FormatInt(n/1000, 10) + "k"
	}
	return strconv.FormatInt(n, 10)
}

// ordered is a pane's subagents as its card lists them: the running first in the
// list's order, then the rest by the end of each, the latest first and one with
// none last.
func ordered(list []agent.Subagent) []*agent.Subagent {
	var runs, ended []*agent.Subagent
	for i := range list {
		if list[i].State == agent.SubagentRunning {
			runs = append(runs, &list[i])
		} else {
			ended = append(ended, &list[i])
		}
	}
	slices.SortStableFunc(ended, func(a, b *agent.Subagent) int {
		switch {
		case a.EndedAt == nil && b.EndedAt == nil:
			return 0
		case a.EndedAt == nil:
			return 1
		case b.EndedAt == nil:
			return -1
		}
		return cmp.Compare(b.EndedAt.UnixNano(), a.EndedAt.UnixNano())
	})
	return append(runs, ended...)
}

func (c cardInks) subagents(s *agent.Slot) []CardRow {
	list := ordered(s.Subagents)
	rows := make([]CardRow, 0, min(len(list), cardSubagentRows)+1)
	for _, sub := range list[:min(len(list), cardSubagentRows)] {
		rows = append(rows, c.subagent(sub))
	}
	if more := len(list) - cardSubagentRows; more > 0 {
		rows = append(rows, CardRow{Part: PartSubagents, Left: []CardSpan{c.dim("+" + strconv.Itoa(more) + " more")}})
	}
	return rows
}

func (c cardInks) subagent(sub *agent.Subagent) CardRow {
	glyph, ink, on := glyphStopped, c.ui.TooltipDim, sub.Result
	switch sub.State {
	case agent.SubagentRunning:
		glyph, ink, on = Running.Glyph(), c.ui.LabelRunning, cmp.Or(sub.Now, sub.Last)
	case agent.SubagentDone:
		glyph, ink = glyphDone, c.ui.LabelOk
	case agent.SubagentFailed:
		glyph, ink = glyphFailed, c.ui.LabelRequiresAction
	case agent.SubagentStopped:
	}
	row := CardRow{Part: PartSubagents, Left: []CardSpan{{Text: glyph, Ink: ink}}}
	if typ := safe(sub.Type); typ != "" {
		row.Left = append(row.Left, c.text(" "+ellipsized(typ, cardTypeCells)))
	}
	if on = safe(on); on != "" {
		row.Left = append(row.Left, c.dim(" "+ellipsized(on, cardDetailCells)))
	}
	return row
}

// ellipsized is s where its span fits cells, else the longest whole-cluster start of
// it that leaves room for an ellipsis, and that.
func ellipsized(s string, cells int) string {
	if span(s) <= cells {
		return s
	}
	return takeSpan(s, cells-1) + cardEllipsis
}

// shortFolder is cwd where its span is at most cardFolderCells, else an ellipsis and
// the longest whole-cluster tail of it that leaves room for one (the reference's short_cwd).
func shortFolder(cwd string) string {
	if span(cwd) <= cardFolderCells {
		return cwd
	}
	var clusters []string
	for g := widths.StringGraphemes(cwd); g.Next(); {
		clusters = append(clusters, g.Value())
	}
	start := len(cwd)
	for _, g := range slices.Backward(clusters) {
		next := start - len(g)
		if span(cwd[next:]) > cardFolderCells-1 {
			break
		}
		start = next
	}
	return cardEllipsis + cwd[start:]
}
