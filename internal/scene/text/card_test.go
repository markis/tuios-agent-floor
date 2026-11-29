package text

import (
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

var cardNow = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

const han = "\u6f22"

func cardTheme() *theme.Theme { return worldtest.Variant("normal") }

// rowsText is each row's Left texts joined, "|" and its Right where set, and "-" for a rule.
func rowsText(rows []CardRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Part == PartRule {
			out = append(out, "-")
			continue
		}
		var b strings.Builder
		for _, sp := range r.Left {
			b.WriteString(sp.Text)
		}
		if r.Right != nil {
			b.WriteString("|" + r.Right.Text)
		}
		out = append(out, b.String())
	}
	return out
}

func partsOf(rows []CardRow) []CardPart {
	out := make([]CardPart, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Part)
	}
	return out
}

func rowOf(t *testing.T, rows []CardRow, part CardPart) CardRow {
	t.Helper()
	for _, r := range rows {
		if r.Part == part {
			return r
		}
	}
	t.Fatalf("no row of part %d in %q", part, rowsText(rows))
	return CardRow{}
}

func hasPart(rows []CardRow, part CardPart) bool {
	return slices.ContainsFunc(rows, func(r CardRow) bool { return r.Part == part })
}

func paneSlot() *agent.Slot {
	return &agent.Slot{
		ID:     agent.FromParts("tuios", "w1"),
		Source: "claude-code",
		Cwd:    "/home/u/src/api",
		Label:  agent.CwdDerived("cc\u00b7api"),
		State: agent.RunningActivity(&agent.ToolUse{
			Detail: new("Bash"), Target: new("go test ./..."), Kind: agent.ToolBash,
		}),
		StateStartedAt: cardNow.Add(-4*time.Minute - 10*time.Second),
		Desk:           &agent.FloorDesk{},
		Prompt:         new("fix the flaky test"),
		Model:          new("opus"),
		Cost:           new("$1.20"),
		Context:        &agent.ContextUse{Tokens: 612000, Window: 1000000, Percent: new(61)},
	}
}

func officeOf(slots ...*agent.Slot) *agent.Scene {
	o := agent.UniformScene(8)
	for _, s := range slots {
		o.Agents[s.ID] = s
	}
	return o
}

func rowsFor(s *agent.Slot) []CardRow {
	return CardRows(s, officeOf(s), cardTheme(), cardNow)
}

// tooltip.rs:257 agent.
func TestAPanesCardSaysWhatItIsOn(t *testing.T) {
	s := paneSlot()
	rows := rowsFor(s)
	want := []string{
		"[cc] cc\u00b7api|" + SuffixOf(s.ID).Tail(), "-", "\u25cf working \u00b7 Bash", "  go test ./...",
		"\u203a fix the flaky test", "\u25a4 /home/u/src/api", "\u2605 opus",
		"\u25f7 4m working \u00b7 ctx 612k/1M \u00b7 $1.20",
	}
	if got := rowsText(rows); !slices.Equal(got, want) {
		t.Fatalf("rows\n got %q\nwant %q", got, want)
	}
	wantParts := []CardPart{
		PartHeading, PartRule, PartState, PartDetail, PartPrompt, PartFolder, PartModel, PartStats,
	}
	if got := partsOf(rows); !slices.Equal(got, wantParts) {
		t.Fatalf("parts %v, want %v", got, wantParts)
	}
	th := cardTheme()
	head := rows[0]
	if head.Left[0].Ink != th.Source.ClaudeCode || head.Left[1].Ink != th.UI.TooltipTitle || !head.Left[1].Bold ||
		head.Right.Ink != th.UI.TooltipDim {
		t.Errorf("heading inks wrong: %+v", head)
	}
	state := rows[2]
	if state.Left[0].Ink != th.UI.LabelRunning || state.Left[2].Ink != th.ToolGlow.Bash {
		t.Errorf("state inks wrong: %+v", state.Left)
	}
	s.Source = "codex"
	tag := rowsFor(s)[0].Left[0]
	if tag.Text != "[cx]" || tag.Ink != th.UI.TooltipText {
		t.Errorf("codex tag = %+v", tag)
	}
}

func TestTheStateRowNamesEachState(t *testing.T) {
	th := cardTheme()
	s := paneSlot()
	s.State = agent.IdleActivity()
	rows := rowsFor(s)
	if got := rowsText(rows)[2]; got != "\u25cb idle" || hasPart(rows, PartDetail) {
		t.Errorf("idle rows %q", rowsText(rows))
	}

	s.State = agent.RequiresActionActivity(new("approval: Allow Bash?"))
	rows = rowsFor(s)
	state, detail := rowOf(t, rows, PartState), rowOf(t, rows, PartDetail)
	if rowsText([]CardRow{state})[0] != "\u25d0 needs you" || state.Left[0].Ink != th.UI.LabelRequiresAction ||
		rowsText([]CardRow{detail})[0] != "  ?approval: Allow Bash?" {
		t.Errorf("requires action rows %q", rowsText(rows))
	}
	s.State = agent.RequiresActionActivity(new("   "))
	if hasPart(rowsFor(s), PartDetail) {
		t.Error("a blank reason made a detail row")
	}

	s = paneSlot()
	s.ExitingAt = new(cardNow.Add(-2 * time.Second))
	rows = rowsFor(s)
	state = rowOf(t, rows, PartState)
	if rowsText([]CardRow{state})[0] != "\u25cc leaving" || state.Left[0].Ink != th.UI.LabelExiting ||
		hasPart(rows, PartDetail) {
		t.Errorf("leaving rows %q", rowsText(rows))
	}
	if got := rowsText([]CardRow{rowOf(t, rows, PartStats)})[0]; got != "\u25f7 <1m leaving \u00b7 ctx 612k/1M \u00b7 $1.20" {
		t.Errorf("leaving stats %q", got)
	}

	s = paneSlot()
	s.State = agent.RunningActivity(nil)
	rows = rowsFor(s)
	if got := rowsText(rows)[2]; got != "\u25cf working" || hasPart(rows, PartDetail) {
		t.Errorf("itemless rows %q", rowsText(rows))
	}
}

// widgets/tooltip.rs:933 both_detail_sources_clip_at_the_one_card_budget.
func TestTheDetailIsCutAtItsBudget(t *testing.T) {
	const payload = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	detailOf := func(s *agent.Slot) string {
		return rowsText([]CardRow{rowOf(t, rowsFor(s), PartDetail)})[0]
	}
	s := paneSlot()
	s.State = agent.RunningActivity(&agent.ToolUse{Detail: new("Bash"), Target: new(payload)})
	if got, want := detailOf(s), "  "+payload[:33]+"\u2026"; got != want {
		t.Errorf("target %q, want %q", got, want)
	}
	s.State = agent.RequiresActionActivity(new(payload))
	if got, want := detailOf(s), "  ?"+payload[:33]+"\u2026"; got != want {
		t.Errorf("reason %q, want %q", got, want)
	}
	s.State = agent.RunningActivity(&agent.ToolUse{Detail: new("Bash"), Target: new(strings.Repeat(han, 20))})
	if got, want := detailOf(s), "  "+strings.Repeat(han, 16)+"\u2026"; got != want {
		t.Errorf("wide target %q, want %q", got, want)
	}
}

func subagentSlot(lead *agent.Slot) *agent.Slot {
	return &agent.Slot{
		ID:       agent.FromParts("tuios-subagent", "w1\x00ab34"),
		Source:   "claude-code",
		Cwd:      "/home/u/src/api",
		Label:    agent.PrefixFallback("cc\u00b7general-purpose"),
		ParentID: &lead.ID,
		State: agent.RunningActivity(&agent.ToolUse{
			Detail: new("Bash"), Target: new("go vet ./..."), Kind: agent.ToolBash,
		}),
		StateStartedAt: cardNow.Add(-10 * time.Second),
		Desk:           &agent.FloorDesk{Index: 2},
		Prompt:         new("x"),
		Sub: &agent.Subagent{
			Type: "general-purpose", Description: "Research tmux", Tools: 7,
			StartedAt: cardNow.Add(-2*time.Minute - 5*time.Second),
		},
	}
}

func namesakeOf(floor int) *agent.Slot {
	n := paneSlot()
	n.ID = agent.FromParts("tuios", "w2")
	n.Desk = &agent.FloorDesk{Floor: floor, Index: 1}
	return n
}

// tooltip.rs:619 a_subagents_card_names_its_lead_by_its_nameplate.
func TestASubagentsCardNamesItsLeadAndTask(t *testing.T) {
	lead := paneSlot()
	other := namesakeOf(0)
	sub := subagentSlot(lead)
	office := officeOf(lead, other, sub)
	rows := CardRows(sub, office, cardTheme(), cardNow)
	plate := NamesakesOf(slices.Values([]*agent.Slot{lead, other, sub})).Nameplate(lead).String()
	want := []string{
		"[cc] cc\u00b7general-purpose|" + SuffixOf(sub.ID).Tail(), "-", "\u25cf working \u00b7 Bash", "  go vet ./...",
		"\u21b3 under " + plate, "\u203a Research tmux", "\u25a4 /home/u/src/api", "\u25f7 2m working \u00b7 7 tools",
	}
	if got := rowsText(rows); !slices.Equal(got, want) {
		t.Fatalf("rows\n got %q\nwant %q", got, want)
	}
	if !strings.HasSuffix(plate, SuffixOf(lead.ID).Tail()) {
		t.Errorf("namesake lead plate %q has no suffix", plate)
	}
}

// tooltip.rs:631 a_subagents_card_counts_its_leads_floor.
func TestASubagentsCardCountsItsLeadsFloor(t *testing.T) {
	lead := paneSlot()
	sub := subagentSlot(lead)
	rows := CardRows(sub, officeOf(lead, namesakeOf(1), sub), cardTheme(), cardNow)
	if got := rowsText([]CardRow{rowOf(t, rows, PartUnder)})[0]; got != "\u21b3 under cc\u00b7api" {
		t.Errorf("under row %q", got)
	}
}

func TestNoUnderRowOnceTheLeadIsGone(t *testing.T) {
	lead := paneSlot()
	sub := subagentSlot(lead)
	if hasPart(CardRows(sub, officeOf(sub), cardTheme(), cardNow), PartUnder) {
		t.Error("an under row for a lead that left")
	}
}

func subRows(t *testing.T, subs ...agent.Subagent) []CardRow {
	t.Helper()
	s := paneSlot()
	s.Subagents = subs
	var out []CardRow
	for _, r := range rowsFor(s) {
		if r.Part == PartSubagents {
			out = append(out, r)
		}
	}
	return out
}

func TestTheLeadsCardListsItsSubagents(t *testing.T) {
	th := cardTheme()
	ended := func(ago time.Duration) *time.Time { return new(cardNow.Add(-ago)) }
	rows := subRows(t,
		agent.Subagent{Type: "Explore", Now: "Bash: go test"},
		agent.Subagent{Type: "general-purpose", State: agent.SubagentDone, Result: "The rail is fine.", EndedAt: ended(50 * time.Second)},
		agent.Subagent{Type: "general-purpose", State: agent.SubagentFailed, Result: "boom", EndedAt: ended(10 * time.Second)},
		agent.Subagent{Type: "Plan", Last: "Read: x.go"},
		agent.Subagent{Type: "Explore", State: agent.SubagentStopped, EndedAt: ended(30 * time.Second)},
		agent.Subagent{Type: "Plan", State: agent.SubagentDone, EndedAt: ended(55 * time.Second)},
	)
	want := []string{"\u25cf Explore Bash: go test", "\u25cf Plan Read: x.go", "\u2717 general-purpose boom", "\u25a0 Explore", "+2 more"}
	if got := rowsText(rows); !slices.Equal(got, want) {
		t.Fatalf("rows\n got %q\nwant %q", got, want)
	}
	inks := []pix.RGB{th.UI.LabelRunning, th.UI.LabelRunning, th.UI.LabelRequiresAction, th.UI.TooltipDim}
	for i, ink := range inks {
		if rows[i].Left[0].Ink != ink {
			t.Errorf("row %d glyph ink %v, want %v", i, rows[i].Left[0].Ink, ink)
		}
	}
	rows = subRows(t, agent.Subagent{
		Type: "general-purpose", State: agent.SubagentDone, Result: "The rail is fine.", EndedAt: ended(time.Second),
	})
	if got := rowsText(rows); !slices.Equal(got, []string{"\u2713 general-purpose The rail is fine."}) ||
		rows[0].Left[0].Ink != th.UI.LabelOk {
		t.Errorf("done row %q", got)
	}
}

func statsOf(t *testing.T, s *agent.Slot) CardRow {
	t.Helper()
	return rowOf(t, rowsFor(s), PartStats)
}

func TestTheStatsSayContextAsTheAgentsViewDoes(t *testing.T) {
	th := cardTheme()
	ctxPart := func(c *agent.ContextUse) (string, pix.RGB) {
		s := paneSlot()
		s.Cost = nil
		s.Context = c
		rows := rowsFor(s)
		if !hasPart(rows, PartStats) {
			return "", pix.RGB{}
		}
		for _, sp := range rowOf(t, rows, PartStats).Left {
			if strings.HasPrefix(sp.Text, "ctx") {
				return sp.Text, sp.Ink
			}
		}
		return "", pix.RGB{}
	}
	for _, c := range []struct {
		ctx  *agent.ContextUse
		want string
		ink  pix.RGB
	}{
		{&agent.ContextUse{Tokens: 612000}, "ctx 612k", th.UI.TooltipDim},
		{&agent.ContextUse{Percent: new(42)}, "ctx 42%", th.UI.TooltipDim},
		{&agent.ContextUse{Tokens: 851000, Window: 1000000, Percent: new(85), Near: true}, "ctx 851k/1M near", th.UI.LabelWarn},
		{&agent.ContextUse{}, "", pix.RGB{}},
		{nil, "", pix.RGB{}},
	} {
		if got, ink := ctxPart(c.ctx); got != c.want || (c.want != "" && ink != c.ink) {
			t.Errorf("context %+v: %q in %v, want %q in %v", c.ctx, got, ink, c.want, c.ink)
		}
	}
	for n, want := range map[int64]string{
		940: "940", 1000: "1k", 61000: "61k", 612345: "612k", 1000000: "1M", 1200000: "1.2M", 12500000: "12M",
	} {
		if got := ctxCount(n); got != want {
			t.Errorf("ctxCount(%d) = %q, want %q", n, got, want)
		}
	}
}

// Review Focus 4.
func TestTheStatsLeaveOutATimeTuiosDidNotGive(t *testing.T) {
	idle := func(start time.Time) *agent.Slot {
		return &agent.Slot{
			ID: agent.FromParts("tuios", "i"), Source: "claude-code", Label: agent.CwdDerived("cc\u00b7i"),
			State: agent.IdleActivity(), StateStartedAt: start, Desk: &agent.FloorDesk{},
		}
	}
	for _, start := range []time.Time{time.Unix(0, 0), {}} {
		if hasPart(rowsFor(idle(start)), PartStats) {
			t.Errorf("a stats row for a start of %v", start)
		}
	}
	for start, want := range map[time.Time]string{
		cardNow.Add(time.Minute):                  "\u25f7 <1m idle",
		cardNow.Add(-3*time.Hour - 5*time.Minute): "\u25f7 3h5m idle",
	} {
		if got := rowsText([]CardRow{statsOf(t, idle(start))})[0]; got != want {
			t.Errorf("stats %q, want %q", got, want)
		}
	}
	sub := subagentSlot(paneSlot())
	sub.Sub.StartedAt = time.Time{}
	sub.Sub.Tools = 0
	sub.StateStartedAt = cardNow.Add(-90 * time.Second)
	if got := rowsText([]CardRow{statsOf(t, sub)})[0]; got != "\u25f7 1m working" {
		t.Errorf("subagent stats %q", got)
	}
}

func TestTheFolderKeepsItsTail(t *testing.T) {
	folder := func(cwd string, unknown bool) (string, bool) {
		s := paneSlot()
		s.Cwd, s.UnknownCwd = cwd, unknown
		rows := rowsFor(s)
		if !hasPart(rows, PartFolder) {
			return "", false
		}
		return rowsText([]CardRow{rowOf(t, rows, PartFolder)})[0], true
	}
	long := "/home/u/" + strings.Repeat("d", 40) + "/api"
	if got, _ := folder(long, false); got != "\u25a4 \u2026"+long[len(long)-29:] {
		t.Errorf("long folder %q", got)
	}
	thirty := "/" + strings.Repeat("e", 29)
	if shortFolder(thirty) != thirty {
		t.Errorf("shortFolder cut a path of 30")
	}
	if _, ok := folder("", false); ok {
		t.Error("a folder row for no cwd")
	}
	if _, ok := folder("/unknown", true); ok {
		t.Error("a folder row for an unknown cwd")
	}
	if got, _ := folder("/x/\x1b[31my", false); got != "\u25a4 /x/[31my" {
		t.Errorf("hostile folder %q", got)
	}
}

// Review Focus 2.
func TestNoAgentTextReachesACardRaw(t *testing.T) {
	s := paneSlot()
	s.Prompt = new("a\x07b")
	s.Model = new("op" + string(rune(0x61c)) + "us")
	s.State = agent.RunningActivity(&agent.ToolUse{Detail: new("Ba\tsh"), Target: new("go\ttest")})
	s.Subagents = []agent.Subagent{{
		Type: "Ex\x1bplore", State: agent.SubagentDone, Result: "\x1b[2Jdone", EndedAt: new(cardNow),
	}}
	rows := rowsFor(s)
	for _, r := range rows {
		spans := r.Left
		if r.Right != nil {
			spans = append(slices.Clone(spans), *r.Right)
		}
		for _, sp := range spans {
			if strings.ContainsFunc(sp.Text, agent.IsTerminalUnsafe) {
				t.Errorf("unsafe rune in %q", sp.Text)
			}
		}
	}
	if got := rowsText([]CardRow{rowOf(t, rows, PartPrompt)})[0]; got != "\u203a ab" {
		t.Errorf("prompt row %q", got)
	}
}

func TestEveryCardGlyphTakesOneCell(t *testing.T) {
	glyphs := []string{
		"\u21b3", "\u25a4", "\u2605", "\u25f7", "\u203a", "\u2500", "\u00b7", "\u2026",
		"\u2713", "\u2717", "\u25a0", "\u25cf", "\u25d0", "\u25cb", "\u25cc",
	}
	for _, g := range glyphs {
		if Cells(g) != 1 {
			t.Errorf("%q is %d cells", g, Cells(g))
		}
	}
}

func TestAnEmptyModelOrCostIsLeftOut(t *testing.T) {
	s := paneSlot()
	s.Model, s.Cost = new(""), new("")
	rows := rowsFor(s)
	if hasPart(rows, PartModel) {
		t.Error("a model row for an empty model")
	}
	if got := rowsText([]CardRow{rowOf(t, rows, PartStats)})[0]; got != "\u25f7 4m working \u00b7 ctx 612k/1M" {
		t.Errorf("stats %q", got)
	}
}

func TestARemoteAgentsCardNamesItsMachine(t *testing.T) {
	s := paneSlot()
	s.Host = "buildbox"
	rows := rowsFor(s)
	i := slices.IndexFunc(rows, func(r CardRow) bool { return r.Part == PartMachine })
	if i < 0 {
		t.Fatalf("no machine row in %q", rowsText(rows))
	}
	th := cardTheme()
	want := []CardSpan{{Text: "\u2302 buildbox", Ink: th.UI.TooltipDim}}
	if !slices.Equal(rows[i].Left, want) {
		t.Errorf("machine row = %+v, want %+v", rows[i].Left, want)
	}
	if rows[i+1].Part != PartFolder {
		t.Errorf("row after the machine is part %d, want the folder", rows[i+1].Part)
	}
	s.Host = ""
	if hasPart(rowsFor(s), PartMachine) {
		t.Error("a local slot has a machine row")
	}
	s.Host = strings.Repeat("x", 40)
	got := rowsText([]CardRow{rowOf(t, rowsFor(s), PartMachine)})[0]
	if want := "⌂ " + strings.Repeat("x", 29) + "…"; got != want {
		t.Errorf("long host row = %q, want %q", got, want)
	}
}
