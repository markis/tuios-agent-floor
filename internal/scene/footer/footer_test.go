package footer

import (
	"strings"
	"testing"
	"unicode/utf8"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/tally"
	"tuios-office/internal/scene/text"
	"tuios-office/internal/scene/theme"
)

// The key hints of the office's App: no help and no theme picker yet.
const (
	keys      = " [p]ause [q]uit "
	alertKeys = " [q]uit "
)

var normal = theme.ByName("normal")

// office holds slots, in an office of sixteen desks a floor.
func office(slots ...*agent.Slot) *agent.Scene {
	s := agent.UniformScene(16)
	for _, sl := range slots {
		s.Agents[sl.ID] = sl
	}
	return s
}

// slot is an agent named by key doing state, at desk 0 of floor 0.
func slot(key string, state agent.Activity) *agent.Slot {
	return &agent.Slot{ID: agent.FromParts("claude-code", key), Source: "claude-code", State: state, Desk: &agent.FloorDesk{}}
}

// running runs a tool of kind that shows as detail.
func running(key, detail string, kind agent.ToolKind) *agent.Slot {
	return slot(key, agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: kind}))
}

func requiresAction(key string) *agent.Slot { return slot(key, agent.RequiresActionActivity(nil)) }

// inputsOf is the footer of s, a building of one floor, with tools and warning:
// footer.rs's own test inputs.
func inputsOf(s *agent.Scene, tools []tally.ToolCount, warning string) *Inputs {
	return &Inputs{
		Counts: tally.Of(s), Tools: tools, Floor: 0, Floors: 1,
		PerFloor: tally.PerFloor(s), Unseated: tally.Unseated(s), All: len(s.Agents),
		Warning: warning, Keys: keys, AlertKeys: alertKeys,
	}
}

// lineOf is what a terminal writes of spans.
func lineOf(spans []text.Span) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Glyphs())
	}
	return b.String()
}

// The footer measures by characters, so every glyph it borrows from text's icons
// must take one cell.
func TestTheIconGlyphsTheFooterWritesAreSingleColumn(t *testing.T) {
	for _, icon := range []text.Icon{text.Running, text.RequiresAction, text.Idle, text.Exiting, text.Alert, text.Warning} {
		g := icon.Glyph()
		if cells, chars := text.Cells(g), utf8.RuneCountInString(g); cells != chars {
			t.Errorf("%q takes %d cells, the footer counts %d", g, cells, chars)
		}
	}
}

// The footer half of tool_tally_skips_empty_leading_token: a label that starts
// with a '/' names no tool, and the running rung still shows.
func TestToolTallySkipsEmptyLeadingToken(t *testing.T) {
	s := office(running("lead", "/usr/bin/thing", agent.ToolOther))
	tools := tally.Tools(s)
	if len(tools) != 0 {
		t.Fatalf("an empty leading token yields no tool, got %+v", tools)
	}
	got := lineOf(Of(inputsOf(s, tools, ""), 200, normal))
	if want := " 1 · ●1 R " + strings.Repeat(" ", 174) + keys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestFullTierFillsTheWidthInColumnsWithMultibyteGlyphs(t *testing.T) {
	s := office(running("mb", "Bash ls", agent.ToolBash))
	spans := Of(inputsOf(s, tally.Tools(s), ""), 200, normal)
	n := 0
	for _, sp := range spans {
		n += utf8.RuneCountInString(sp.Text)
	}
	if n != 200 {
		t.Errorf("the spans take %d columns, want 200: %q", n, lineOf(spans))
	}
	if got, want := lineOf(spans), " 1 · ●1 R · Bash×1 "+strings.Repeat(" ", 165)+keys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// At 40 columns the warning's body is cut, and the alarm stays whole after it.
func TestWarningTierPinsTheRequiresActionAlarmThroughTheNarrowestWidth(t *testing.T) {
	s := office(requiresAction("wait"))
	warn := "transport pixoffice-hook died: connection refused after 3 retries"
	got := lineOf(Of(inputsOf(s, nil, warn), 40, normal))
	if want := " ⚠ transport pix… · ▲1 need you  [q]uit "; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestEmptyOfficeIsABareCount(t *testing.T) {
	got := lineOf(Of(inputsOf(office(), nil, ""), 200, normal))
	if want := " 0 " + strings.Repeat(" ", 181) + keys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

func TestEveryFooterPathIsExactlyBudgetWide(t *testing.T) {
	waiting := office(requiresAction("wait"))
	for w := range 65 {
		for _, tc := range []struct {
			name string
			in   *Inputs
		}{
			{"stats", inputsOf(waiting, tally.Tools(waiting), "")},
			{"empty", inputsOf(office(), nil, "")},
			{"warning", inputsOf(waiting, nil, "transport died")},
		} {
			line := lineOf(Of(tc.in, w, normal))
			if n := utf8.RuneCountInString(line); n != w {
				t.Errorf("%s at %d: %d columns, %q", tc.name, w, n, line)
			}
			if n := text.Cells(line); n != w {
				t.Errorf("%s at %d: %d cells, %q", tc.name, w, n, line)
			}
		}
	}
}

// Too narrow for any tier, the footer keeps a tail whole: the keys while they fit,
// then the alert keys; never a key cut in two.
func TestTheKeysOnlyRungDegradesByTailNotByClipping(t *testing.T) {
	s := office(running("a", "Edit x", agent.ToolEdit))
	// Wide enough for the keys, one column too narrow for " 1 " before them.
	if got, want := lineOf(Of(inputsOf(s, nil, ""), 18, normal)), "  "+keys; got != want {
		t.Errorf("at 18: %q, want %q", got, want)
	}
	narrow := lineOf(Of(inputsOf(s, nil, ""), 12, normal))
	if want := "    " + alertKeys; narrow != want {
		t.Errorf("at 12: %q, want %q", narrow, want)
	}
	if strings.Contains(narrow, "[p]") {
		t.Errorf("at 12 a key hint dangles: %q", narrow)
	}
}

// What is left once no tier fits: the tail, the alert keys, then the alert keys
// cut; and a warning's body cut, then the warning itself, then nothing.
func TestWhatANarrowRowKeeps(t *testing.T) {
	waiting := office(requiresAction("wait"))
	for _, tc := range []struct {
		warning string
		width   int
		want    string
	}{
		{"", 16, keys},
		{"", 15, "       " + alertKeys},
		{"", 8, alertKeys},
		{"", 5, " [q]u"},
		{"", 0, ""},
		{"transport died", 50, " ⚠ transport died · ▲1 need you " + strings.Repeat(" ", 10) + alertKeys},
		{"transport died", 40, " ⚠ transport died · ▲1 need you " + alertKeys},
		{"transport died", 30, " ⚠ tra… · ▲1 need you " + alertKeys},
		{"transport died", 27, " ⚠ … · ▲1 need you " + alertKeys},
		{"transport died", 26, " ⚠ transport died…" + alertKeys},
		{"transport died", 9, "…" + alertKeys},
		{"transport died", 8, alertKeys},
		{"transport died", 3, " [q"},
	} {
		got := lineOf(Of(inputsOf(waiting, nil, tc.warning), tc.width, normal))
		if got != tc.want {
			t.Errorf("%q at %d: %q, want %q", tc.warning, tc.width, got, tc.want)
		}
	}
}

// The medium tier leaves out those walking out with the tools: an office of only
// such agents shows no state at all there, as the reference's does.
func TestTheMediumTierLeavesOutThoseWalkingOut(t *testing.T) {
	gone := running("gone", "Read x", agent.ToolRead)
	gone.ExitingAt = new(gone.CreatedAt)
	typing := office(running("a", "Edit x", agent.ToolEdit), gone)
	if got, want := lineOf(Of(inputsOf(typing, nil, ""), 30, normal)), " 2 · ●1R "+strings.Repeat(" ", 5)+keys; got != want {
		t.Errorf("a typist and one walking out\n%q, want\n%q", got, want)
	}
	left := slot("left", agent.IdleActivity())
	left.ExitingAt = new(left.CreatedAt)
	if got, want := lineOf(Of(inputsOf(office(left), nil, ""), 24, normal)), " 1 ·  "+strings.Repeat(" ", 2)+keys; got != want {
		t.Errorf("one walking out\n%q, want\n%q", got, want)
	}
}

// A dispatch the agents of another floor wait on shows beside the floor shown:
// the lowest such floor, counted from one.
func TestFooterCrossFloorAlarmPointsAtRequiresActionFloor(t *testing.T) {
	// Floor 1 of 3 with one agent idle, the other idle on the top floor, and floor
	// 2 counted with a prompt.
	in := &Inputs{Counts: tally.Counts{Idle: 1, Total: 1}, Floor: 0, Floors: 3, All: 2, Keys: keys, AlertKeys: alertKeys}
	in.PerFloor[0] = tally.Counts{Idle: 1, Total: 1}
	in.PerFloor[2] = tally.Counts{Idle: 1, Total: 1}
	in.PerFloor[1] = tally.Counts{RequiresAction: 1, Total: 1}
	got := lineOf(Of(in, 160, normal))
	if want := " 1/2 · ○1 I " + strings.Repeat(" ", 118) + " F1/3 ▲F2 [↑↓]" + keys; got != want {
		t.Errorf("footer\n%q, want\n%q", got, want)
	}
}

// The death half of the_footer_warns_of_a_death_then_an_unsaved_setting_then_drift:
// one death names its source, several are counted, none is no warning; the footer
// adds the ⚠ itself.
func TestTheFooterWarnsOfADeathThenAnUnsavedSettingThenDrift(t *testing.T) {
	for _, tc := range []struct {
		dead []string
		want string
	}{
		{[]string{"claude-code"}, "claude-code source died — its agents are frozen; restart tuios-office (see log)"},
		{[]string{"claude-code", "hook-router"}, "2 sources died — restart tuios-office (see log)"},
		{[]string{"hook-router", "claude-code", "x"}, "3 sources died — restart tuios-office (see log)"},
		{nil, ""},
		{[]string{}, ""},
	} {
		got := Warning(tc.dead)
		if got != tc.want {
			t.Errorf("%q: %q, want %q", tc.dead, got, tc.want)
		}
		if strings.Contains(got, "⚠") {
			t.Errorf("%q: the warning embeds the ⚠: %q", tc.dead, got)
		}
	}
}

// A source's name reaches the footer display-safe, so the row's width counts
// every character a terminal shows.
func TestADeadSourcesNameIsShownDisplaySafe(t *testing.T) {
	got := Warning([]string{"claude\x1b[2J-code\u202e"})
	if want := "claude[2J-code source died — its agents are frozen; restart tuios-office (see log)"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// Every span takes its ink from the theme's roles: the counts, separators, keys
// and padding label_idle, each rung its state's, each tool its kind's glow, the
// warning label_warn.
func TestEachSpanTakesItsRolesInk(t *testing.T) {
	for _, th := range theme.All {
		gone := running("gone", "Read x", agent.ToolRead)
		gone.ExitingAt = new(gone.CreatedAt)
		s := office(running("a", "Edit x", agent.ToolEdit), requiresAction("b"), slot("c", agent.IdleActivity()), gone)
		ui := th.UI
		want := map[string]pix.RGB{
			" 4": ui.LabelIdle, " · ": ui.LabelIdle, " ": ui.LabelIdle, keys: ui.LabelIdle,
			"●1 R": ui.LabelRunning, "◐1 A": ui.LabelRequiresAction, "○1 I": ui.LabelIdle, "◌1 x": ui.LabelExiting,
			"Edit×1": th.ToolGlow.Edit, "Read×1": th.ToolGlow.Read,
		}
		spans := Of(inputsOf(s, tally.Tools(s), ""), 200, th)
		for _, sp := range spans {
			ink, known := want[sp.Text]
			if strings.TrimLeft(sp.Text, " ") == "" {
				ink, known = ui.LabelIdle, true
			}
			if !known || ink != sp.Ink {
				t.Errorf("%s: span %q in %v", th.Name, sp.Text, sp.Ink)
			}
		}
		least := Of(inputsOf(s, nil, ""), 24, th)
		if least[0].Text != " ▲1" || least[0].Ink != ui.LabelRequiresAction || least[1].Text != " · 4 " || least[1].Ink != ui.LabelIdle {
			t.Errorf("%s: the least tier is %+v", th.Name, least)
		}
		warned := Of(inputsOf(s, nil, "transport died"), 60, th)
		if warned[0].Ink != ui.LabelWarn || warned[1].Ink != ui.LabelIdle || warned[2].Ink != ui.LabelIdle {
			t.Errorf("%s: the warning is %+v", th.Name, warned)
		}
	}
}
