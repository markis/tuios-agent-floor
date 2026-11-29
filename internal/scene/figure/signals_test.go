package figure

import (
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// editorUnder is an editor seated at a north desk that has spent a tower's
// first tier, and dropped a sheet: what lights its screen, tints its face and
// stacks its papers. Its theme is a copy of the office's whose signals off has
// changed.
func editorUnder(t *testing.T, off func(*world.Signals)) *Input {
	t.Helper()
	slot := atDesk(idOf("/signals.jsonl"), 0, agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}))
	slot.TokensUsed, slot.LastUsage = firstTier, &agent.UsageObservation{Delta: bigSpend, SeenAt: rigNow}
	in := inputOf(t, oneDesk(layout.Point{X: 40, Y: 30}, art.North, bareOffice), rigNow, clock.Full, slot)
	w := *worldtest.Office()
	off(&w.Signals)
	in.Signals = &w.Signals
	return in
}

// shown is which of the three signals the figures make a frame shows: a lit
// screen, a tinted face, and papers on the desk.
type shown struct{ screen, face, papers bool }

// shownBy is what the one editor of in shows.
func shownBy(t *testing.T, in *Input) shown {
	t.Helper()
	desk, p := Desks(in)[0], onlyOne(t, in)
	return shown{screen: desk.Screen != nil, face: p.Glow != nil, papers: len(desk.Papers) > 0}
}

// The office shows all three, so the tests below see each go.
func TestTheOfficeShowsTheFiguresSignals(t *testing.T) {
	if got := shownBy(t, editorUnder(t, func(*world.Signals) {})); got != (shown{true, true, true}) {
		t.Errorf("the office shows %+v, want all three", got)
	}
}

// A theme without the monitor glow leaves a running agent's screen dark, which
// leaves its halo unthrown and its face untinted (the tint is the screen's light,
// whatever face_tint says), and shows the papers.
func TestAThemeWithoutTheMonitorGlowLeavesTheScreenDark(t *testing.T) {
	in := editorUnder(t, func(s *world.Signals) { s.MonitorGlow = false })
	if got := shownBy(t, in); got != (shown{false, false, true}) {
		t.Errorf("it shows %+v, want the screen dark and the face untinted", got)
	}
}

// A theme without the face tint leaves the face of a running agent unlit, and
// shows the other two.
func TestAThemeWithoutTheFaceTintLeavesTheFaceUnlit(t *testing.T) {
	in := editorUnder(t, func(s *world.Signals) { s.FaceTint = false })
	if got := shownBy(t, in); got != (shown{true, false, true}) {
		t.Errorf("it shows %+v, want only the face unlit", got)
	}
}

// A theme without the token tower stacks no papers on a desk, whatever its
// agent spends, though the tier it reached is still known; and shows the other
// two.
func TestAThemeWithoutTheTokenTowerStacksNoPapers(t *testing.T) {
	in := editorUnder(t, func(s *world.Signals) { s.TokenTower = false })
	if got := shownBy(t, in); got != (shown{true, true, false}) {
		t.Errorf("it shows %+v, want only the papers gone", got)
	}
	if tier := Desks(in)[0].Tier; tier != 1 {
		t.Errorf("the tier is %d, want 1", tier)
	}
}
