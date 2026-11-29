package scene

import (
	"strings"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The key hints of the office's App: no help and no theme picker yet.
const (
	footerKeys      = " [p]ause [q]uit "
	footerAlertKeys = " [q]uit "
)

// footing is the footer of floor fl of office, width cells wide, with warning,
// in the normal theme.
func footing(office *agent.Scene, fl, width int, warning string) []text.Span {
	return FooterOf(&Input{Theme: worldtest.Variant("normal"), Agents: office, Floor: fl}, width, warning, footerKeys, "", footerAlertKeys)
}

// footerLine is what a terminal writes of footing.
func footerLine(office *agent.Scene, fl, width int, warning string) string {
	return glyphsOf(footing(office, fl, width, warning))
}

func glyphsOf(spans []text.Span) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Glyphs())
	}
	return b.String()
}

// idleAgent and waitingAgent are agents named label, idle and waiting on their
// user, at desk 0 of floor 0.
func idleAgent(label string) *agent.Slot {
	return seated(label, 0, agent.IdleActivity())
}

func waitingAgent(label string) *agent.Slot {
	return seated(label, 0, agent.RequiresActionActivity(nil))
}

// runningKind runs a tool of kind that shows as detail.
func runningKind(detail string, kind agent.ToolKind, label string) *agent.Slot {
	return seated(label, 0, agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: kind}))
}

// runningWith runs the tool detail shows.
func runningWith(detail, label string) *agent.Slot {
	return runningKind(detail, agent.ToolKindFromDisplay(detail), label)
}

// officeOf is an office three floors tall of so many agents: drawn on floor fl,
// the rest idle on another floor, the top one where fl is not.
func officeOf(t *testing.T, drawn []*agent.Slot, fl, agents int) *agent.Scene {
	t.Helper()
	const floors = 3
	top := floors - 1
	other := top
	if fl == top {
		other = 0
	}
	s := peopled()
	for i := range agents {
		sl, on := idleAgent("other"+string(rune('a'+i))), other
		if i < len(drawn) {
			sl, on = drawn[i], fl
		}
		sl.Desk = &agent.FloorDesk{Floor: on, Index: i}
		s.Agents[sl.ID] = sl
	}
	if got := floor.Count(s); got != floors {
		t.Fatalf("the office is %d floors tall, want %d", got, floors)
	}
	return s
}

// The death's text that warns of claude-code's.
const claudeCodeDied = "claude-code source died — its agents are frozen; restart tuios-agent-floor (see log)"

func TestFooterSourceWarningReplacesStatsAndKeepsQuit(t *testing.T) {
	got := footerLine(peopled(idleAgent("myproject")), 0, 100, claudeCodeDied)
	if want := " ⚠ " + claudeCodeDied + " " + strings.Repeat(" ", 4) + " [q]uit "; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// A warning is cut to fit, never tiered away.
func TestFooterSourceWarningSurvivesEveryWidth(t *testing.T) {
	s := peopled(idleAgent("myproject"))
	for _, tc := range []struct {
		width int
		want  string
	}{
		{20, " ⚠ claude-… "},
		{30, " ⚠ claude-code sourc… "},
		{40, " ⚠ claude-code source died — i… "},
		{60, " ⚠ claude-code source died — its agents are frozen… "},
		{80, " ⚠ claude-code source died — its agents are frozen; restart tuios-agen… "},
	} {
		if got, want := footerLine(s, 0, tc.width, claudeCodeDied), tc.want+footerAlertKeys; got != want {
			t.Errorf("at %d\n%q, want\n%q", tc.width, got, want)
		}
	}
}

func TestFooterZeroAgents(t *testing.T) {
	got := footerLine(peopled(), 0, 80, "")
	if want := " 0 " + strings.Repeat(" ", 61) + footerKeys; got != want || len(got) != 80 {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterSingleIdleAgent(t *testing.T) {
	got := footerLine(peopled(idleAgent("myproject")), 0, 80, "")
	if want := " 1 · ○1 I " + strings.Repeat(" ", 54) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The footer half of footer_full_width_mixed_states.
func TestFooterFullWidthMixedStates(t *testing.T) {
	s := peopled(
		runningWith("Edit src/a.rs", "a"), runningWith("Edit src/b.rs", "b"), runningWith("Bash: ls", "c"),
		waitingAgent("d"), waitingAgent("e"), idleAgent("f"), idleAgent("g"), idleAgent("h"),
	)
	got := footerLine(s, 0, 120, "")
	if want := " 8 · ●3 R · ◐2 A · ○3 I · Edit×2 Bash×1 " + strings.Repeat(" ", 64) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// Too narrow for the tools by a column or more, the footer drops them, and the
// spaces in each rung. The reference's 60 columns, less the 16 its help and theme
// keys take.
func TestFooterMediumWidthCompact(t *testing.T) {
	s := peopled(runningWith("Edit src/a.rs", "a"), waitingAgent("b"), idleAgent("c"))
	got := footerLine(s, 0, 44, "")
	if want := " 3 · ●1R ◐1A ○1I " + strings.Repeat(" ", 11) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterMinimalWidth(t *testing.T) {
	w := len(footerKeys) + 6
	got := footerLine(peopled(idleAgent("a"), idleAgent("b")), 0, w, "")
	if want := " 2    " + footerKeys; got != want || len(got) != w {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterQuitOnlyBelowThreshold(t *testing.T) {
	if got := footerLine(peopled(idleAgent("a")), 0, len(footerKeys), ""); got != footerKeys {
		t.Errorf("footer %q, want %q", got, footerKeys)
	}
}

// The footer half of footer_caps_tools_at_four.
func TestFooterCapsToolsAtFour(t *testing.T) {
	s := peopled(
		runningWith("Edit x", "a"), runningWith("Bash x", "b"), runningWith("Read x", "c"),
		runningWith("Write x", "d"), runningWith("Grep x", "e"), runningWith("Glob x", "f"),
	)
	got := footerLine(s, 0, 200, "")
	if want := " 6 · ●6 R · Bash×1 Edit×1 Glob×1 Grep×1 " + strings.Repeat(" ", 144) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterMinimalLeadsWithRequiresActionAlarm(t *testing.T) {
	s := peopled(waitingAgent("a"), waitingAgent("b"), idleAgent("c"), idleAgent("d"))
	got := footerLine(s, 0, len(footerKeys)+10, "")
	if want := " ▲2 · 4   " + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterDeathKeepsTheRequiresActionAlarm(t *testing.T) {
	s := peopled(waitingAgent("a"), waitingAgent("b"), idleAgent("c"))
	got := footerLine(s, 0, 120, "opencode disconnected")
	if want := " ⚠ opencode disconnected · ▲2 need you " + strings.Repeat(" ", 73) + footerAlertKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFooterWithFloorInfo(t *testing.T) {
	got := footerLine(officeOf(t, []*agent.Slot{idleAgent("a"), idleAgent("b")}, 1, 5), 1, 120, "")
	if want := " 2/5 · ○2 I " + strings.Repeat(" ", 82) + " F2/3 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestCountStrSingleFloorShowsBareN(t *testing.T) {
	got := footerLine(peopled(idleAgent("a"), idleAgent("b")), 0, 120, "")
	if want := " 2 · ○2 I " + strings.Repeat(" ", 94) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestCountStrMultiFloorShowsNSlashTotal(t *testing.T) {
	got := footerLine(officeOf(t, []*agent.Slot{idleAgent("a"), idleAgent("b")}, 1, 5), 1, 120, "")
	if !strings.HasPrefix(got, " 2/5 · ○2 I ") {
		t.Errorf("footer %q, want it to start %q", got, " 2/5 · ○2 I ")
	}
}

func TestCountStrMultiFloorShowsSlashEvenWhenTotalEqualsN(t *testing.T) {
	got := footerLine(officeOf(t, []*agent.Slot{idleAgent("a"), idleAgent("b")}, 2, 2), 2, 120, "")
	if want := " 2/2 · ○2 I " + strings.Repeat(" ", 82) + " F3/3 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestCountStrEmptyFloorStillShowsTotal(t *testing.T) {
	got := footerLine(officeOf(t, nil, 1, 5), 1, 120, "")
	if want := " 0/5 " + strings.Repeat(" ", 89) + " F2/3 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The reference's 50 columns, less the 16 its help and theme keys take.
func TestCountStrMultiFloorKeepsSlashAtNarrowTier(t *testing.T) {
	got := footerLine(officeOf(t, []*agent.Slot{idleAgent("a"), idleAgent("b"), idleAgent("c")}, 0, 10), 0, 34, "")
	if want := " 3/10    F1/3 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// One tier after another, the spans set the whole row: the footer has no other
// text than theirs. The reference's 60 and 28 columns, less the 16 its help and
// theme keys take, keep their tiers.
func TestStatusSpansTextMatchesSummaryAcrossTiers(t *testing.T) {
	slots := func() []*agent.Slot {
		return []*agent.Slot{runningWith("Edit src/a.rs", "a"), waitingAgent("b"), idleAgent("c"), idleAgent("d")}
	}
	ground, upstairs := peopled(slots()...), officeOf(t, slots(), 1, 9)
	for _, tc := range []struct {
		office *agent.Scene
		width  int
		fl     int
		want   string
	}{
		{ground, 120, 0, " 4 · ●1 R · ◐1 A · ○2 I · Edit×1 " + strings.Repeat(" ", 71) + footerKeys},
		{ground, 44, 0, " 4 · ●1R ◐1A ○2I " + strings.Repeat(" ", 11) + footerKeys},
		{ground, 12, 0, "    " + footerAlertKeys},
		{ground, 10, 0, "  " + footerAlertKeys},
		{upstairs, 120, 1, " 4/9 · ●1 R · ◐1 A · ○2 I · Edit×1 " + strings.Repeat(" ", 59) + " F2/3 [↑↓]" + footerKeys},
	} {
		got := footerLine(tc.office, tc.fl, tc.width, "")
		if got != tc.want || text.Cells(got) != tc.width {
			t.Errorf("at %d\n%q, want\n%q", tc.width, got, tc.want)
		}
	}
}

func TestStatusSpansColorCodeStateSegments(t *testing.T) {
	normal := worldtest.Variant("normal")
	spans := footing(peopled(runningWith("Edit src/a.rs", "a"), waitingAgent("b"), idleAgent("c")), 0, 120, "")
	for _, tc := range []struct {
		glyph string
		ink   pix.RGB
	}{{"●", normal.UI.LabelRunning}, {"◐", normal.UI.LabelRequiresAction}} {
		found := false
		for _, sp := range spans {
			if strings.Contains(sp.Text, tc.glyph) {
				found = true
				if sp.Ink != tc.ink {
					t.Errorf("%q is in %v, want %v", sp.Text, sp.Ink, tc.ink)
				}
			}
		}
		if !found {
			t.Errorf("no span holds %s: %q", tc.glyph, glyphsOf(spans))
		}
	}
}

// The footer half of footer_counts_agree_with_board_on_walkout: one walking out
// counts in the total and in a rung of its own, and its tool while it runs.
func TestFooterCountsAgreeWithBoardOnWalkout(t *testing.T) {
	s := peopled(runningWith("Edit a", "a"), runningWith("Bash b", "b"), exiting(runningWith("Edit x", "gone")))
	got := footerLine(s, 0, 160, "")
	if want := " 3 · ●2 R · ◌1 x · Edit×2 Bash×1 " + strings.Repeat(" ", 111) + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The footer half of footer_tool_hue_reads_kind_field: a dispatch shows as
// "Delegating", and is inked by its typed kind, the agent glow.
func TestFooterToolHueReadsKindField(t *testing.T) {
	normal := worldtest.Variant("normal")
	spans := footing(peopled(runningKind("Delegating", agent.ToolTask, "lead")), 0, 160, "")
	for _, sp := range spans {
		if sp.Text == "Delegating×1" {
			if sp.Ink != normal.ToolGlow.ForKind(agent.ToolTask) || sp.Ink != normal.ToolGlow.Agent {
				t.Errorf("the tool is in %v, want the agent glow %v", sp.Ink, normal.ToolGlow.Agent)
			}
			return
		}
	}
	t.Errorf("no span reads Delegating×1: %q", glyphsOf(spans))
}

// The cue points only at another floor: the prompt on the floor shown is already
// on screen.
func TestFooterCrossFloorAlarmSkipsTheFloorShown(t *testing.T) {
	got := footerLine(officeOf(t, []*agent.Slot{waitingAgent("a")}, 1, 2), 1, 160, "")
	if want := " 1/2 · ◐1 A " + strings.Repeat(" ", 122) + " F2/3 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// panels/widgets/footer.rs's: the running rung is inked label_running.
func TestBuildStatusSpansTintsTheRunningRungViaTheSharedToneAuthority(t *testing.T) {
	normal := worldtest.Variant("normal")
	for _, sp := range footing(peopled(runningWith("Bash ls", "a")), 0, 200, "") {
		if sp.Text == "●1 R" {
			if sp.Ink != normal.UI.LabelRunning {
				t.Errorf("the running rung is in %v, want %v", sp.Ink, normal.UI.LabelRunning)
			}
			return
		}
	}
	t.Error("no running rung")
}

// An agent with no desk is on no floor, so no floor's count holds its prompt: the
// footer raises it all the same, in the alarm and in the requires-action rung.
func TestAnUnseatedAgentsPromptRaisesTheAlarm(t *testing.T) {
	nowhere := waitingAgent("unseated")
	nowhere.Desk = nil
	s := peopled(runningKind("Bash", agent.ToolOther, "at-desk"), nowhere)
	warned := " ⚠ a source died · ▲1 need you " + strings.Repeat(" ", 161) + footerAlertKeys
	if got := footerLine(s, 0, 200, "a source died"); got != warned {
		t.Errorf("warned\n%q, want\n%q", got, warned)
	}
	if got, want := footerLine(s, 0, 200, ""), " 2 · ●1 R · ◐1 A · Bash×1 "+strings.Repeat(" ", 158)+footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// A floor that draws nobody still raises an unseated agent's prompt rather than a
// bare count.
func TestAnEmptyFloorRaisesAnUnseatedAgentsPrompt(t *testing.T) {
	nowhere := waitingAgent("unseated")
	nowhere.Desk = nil
	s := peopled(nowhere)
	warned := " ⚠ a source died · ▲1 need you " + strings.Repeat(" ", 161) + footerAlertKeys
	if got := footerLine(s, 0, 200, "a source died"); got != warned {
		t.Errorf("warned\n%q, want\n%q", got, warned)
	}
	if got, want := footerLine(s, 0, 200, ""), " 1 · ◐1 A "+strings.Repeat(" ", 174)+footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The floors' half of context_derives_the_office_wide_halves_from_the_full_scene:
// the footer of the ground floor counts the whole office's floors, so a prompt
// upstairs shows on it.
func TestContextDerivesTheOfficeWideHalvesFromTheFullScene(t *testing.T) {
	upstairs := waitingAgent("up")
	upstairs.Desk.Floor = 1
	got := footerLine(peopled(upstairs), 0, 120, "")
	if want := " 0/1 " + strings.Repeat(" ", 85) + " F1/2 ▲F2 [↑↓]" + footerKeys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The footer needs no office: a viewport too small for one, or none at all, has
// the same footer as one that fits, and a floor past the building's names itself
// its top.
func TestTheFooterNeedsNoOffice(t *testing.T) {
	s := peopled(idleAgent("a"), idleAgent("b"))
	want := footerLine(s, 0, 60, "")
	for _, v := range []layout.Viewport{layout.Full(168, 116), layout.Full(10, 10), {}} {
		in := &Input{Viewport: v, Theme: worldtest.Variant("normal"), Agents: s}
		if got := glyphsOf(FooterOf(in, 60, "", footerKeys, "", footerAlertKeys)); got != want {
			t.Errorf("%+v: %q, want %q", v, got, want)
		}
	}
	if got, want := footerLine(nil, 0, 30, ""), " 0 "+strings.Repeat(" ", 11)+footerKeys; got != want {
		t.Errorf("nobody: %q, want %q", got, want)
	}
	if got, want := footerLine(s, 3, 40, ""), " 0/2 "+strings.Repeat(" ", 9)+" F4/4 [↑↓]"+footerKeys; got != want {
		t.Errorf("floor 4: %q, want %q", got, want)
	}
}
