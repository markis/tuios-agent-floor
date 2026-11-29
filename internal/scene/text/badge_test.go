package text

import (
	"bytes"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

var normal = worldtest.Variant("normal")

// badged is an agent of claude-code wearing label, its id keyed by label and
// session, at desk of the ground floor.
func badged(label, session string, desk int, state agent.Activity) *agent.Slot {
	return &agent.Slot{
		ID:     agent.FromParts("claude-code", "/p/"+label+"-"+session+".jsonl"),
		Source: "claude-code",
		Cwd:    "/p",
		Label:  agent.Label{Text: label},
		State:  state,
		Desk:   &agent.FloorDesk{Index: desk},
	}
}

// of is badged working for source.
func of(source, label string, state agent.Activity) *agent.Slot {
	s := badged(label, "sess-abcd", 0, state)
	s.Source = source
	return s
}

func running() agent.Activity {
	return agent.RunningActivity(&agent.ToolUse{ToolUseID: new("t"), Detail: new("Edit"), Kind: agent.ToolEdit})
}

// inEveryTone is s running, requiring action, idle, then exiting.
func inEveryTone(s *agent.Slot) [4]*agent.Slot {
	with := func(state agent.Activity) *agent.Slot {
		c := *s
		c.State = state
		return &c
	}
	leaving := with(running())
	leaving.ExitingAt = new(leaving.CreatedAt)
	return [4]*agent.Slot{with(running()), with(agent.RequiresActionActivity(nil)), with(agent.IdleActivity()), leaving}
}

// shown is a's badge text among slots.
func shown(slots []*agent.Slot, a *agent.Slot) string {
	return badgeText(NamesakesOf(slices.Values(slots)).Nameplate(a), officeBadgeCells())
}

// markerCells is the cells the badge's marker takes.
var markerCells = Cells(BadgeMarker)

func TestALoneRunningAgentReadsItsBareLabelInTheRunningTone(t *testing.T) {
	a := badged("cc", "sess-abcd", 0, running())
	if got := shown([]*agent.Slot{a}, a); got != "cc" {
		t.Errorf("reads %q, want cc", got)
	}
	if got := toneOf(a); got != toneRunning {
		t.Errorf("tone %d, want running", got)
	}
}

// The reference's case is codex's bare prefix; ours is opencode's, labeled by its
// bare prefix where it has no cwd.
func TestACwdLessAgentsMarkerTakesItsSourcesHue(t *testing.T) {
	oc := of("opencode", "oc", running())
	if got := InkOf(oc, normal).Marker; got != normal.Source.Opencode {
		t.Errorf("marker %v, want opencode's %v", got, normal.Source.Opencode)
	}
}

// A rename brings its own name, as a CC subagent's "subagent" does.
func TestARenamedAgentsMarkerTakesItsSourcesHue(t *testing.T) {
	sub := of("claude-code", "subagent", running())
	if got := InkOf(sub, normal).Marker; got != normal.Source.ClaudeCode {
		t.Errorf("marker %v, want claude-code's %v", got, normal.Source.ClaudeCode)
	}
}

// Whatever its label reads.
func TestAnUnregisteredSourcesMarkerTakesItsTone(t *testing.T) {
	ink := InkOf(of("unregistered", "cc·repo", running()), normal)
	if ink.Marker != normal.UI.LabelRunning {
		t.Errorf("marker %v, want the running tone %v", ink.Marker, normal.UI.LabelRunning)
	}
}

// A namesake's badge is its whole nameplate cut, the suffix kept.
func TestALongNamesakesBadgeIsItsNameplateTruncated(t *testing.T) {
	const label = "cc·a-very-long-project-name"
	a, b := badged(label, "session-aaaa", 0, running()), badged(label, "session-bbbb", 1, running())
	names := NamesakesOf(slices.Values([]*agent.Slot{a, b}))
	badge := NewBadge(layout.Point{}, a, names, officeBadgeCells(), normal)
	got, whole := badge.Name.Text, names.Nameplate(a)
	if len(got) >= len(whole.String()) {
		t.Fatalf("premise: %q is cut", whole.String())
	}
	if want := whole.Fit(officeBadgeCells() - markerCells); got != want {
		t.Errorf("reads %q, want %q", got, want)
	}
	if !strings.HasSuffix(got, SuffixOf(a.ID).Tail()) {
		t.Errorf("%q lost its suffix", got)
	}
}

// The sample casts share each team's label, so every team badge is suffixed.
func TestEveryDemoTeamsSuffixedBadgeFits(t *testing.T) {
	// the reference's DEMO_REPOS[..DEMO_TEAMS]
	for _, repo := range []string{"api", "web", "infra", "data"} {
		label := agent.DeriveLabel("claude-code", "/demo/"+repo).Text
		a, b := badged(label, "session-aaaa", 0, running()), badged(label, "session-bbbb", 1, running())
		if got, want := shown([]*agent.Slot{a, b}, a), label+SuffixOf(a.ID).Tail(); got != want {
			t.Errorf("%s: %q, want %q", repo, got, want)
		}
	}
}

// A badge never shows a cut name's ellipsis: a decoded label ends in one only
// past agent.MaxFieldChars chars, and a badge keeps no more chars than cells.
// The office room's badge, its desk's 10 cells and 4 past them, is far under
// that, and a pack whose desk would make it 80 wide is refused as it loads.
func TestABadgeIsNeverWideEnoughToShowACutNamesEllipsis(t *testing.T) {
	if got := officeBadgeCells(); got != 14 || got >= agent.MaxFieldChars {
		t.Errorf("the office's badge is %d cells, want 14, under agent.MaxFieldChars (%d)", got, agent.MaxFieldChars)
	}
	_, err := officePackWhere(t, "desk_w = 10 ", "desk_w = 76 ")
	if err == nil || !strings.Contains(err.Error(), "desk_w 76 makes a badge 80 cells wide") {
		t.Errorf("a pack whose badge is 80 cells wide loads, or is refused for something else: %v", err)
	}
}

func TestToneMapsStateAndExitingOverridesRunning(t *testing.T) {
	waiting := badged("wa", "sess-w", 0, agent.RequiresActionActivity(new("perm")))
	idle := badged("id", "sess-i", 1, agent.IdleActivity())
	leaving := badged("ex", "sess-e", 2, running())
	leaving.ExitingAt = new(leaving.CreatedAt)
	for _, tc := range []struct {
		s    *agent.Slot
		want badgeTone
	}{{waiting, toneRequiresAction}, {idle, toneIdle}, {leaving, toneExiting}} {
		if got := toneOf(tc.s); got != tc.want {
			t.Errorf("%s: tone %d, want %d", tc.s.Label.Text, got, tc.want)
		}
	}
}

func TestALabelOfZeroWidthMarksNeverShowsTheCapMark(t *testing.T) {
	capped := "a" + strings.Repeat("́", agent.MaxFieldChars-1) + "…"
	a := badged(capped, "sess-abcd", 0, running())
	if got := shown([]*agent.Slot{a}, a); strings.Contains(got, "…") {
		t.Errorf("%q shows the cap mark", got)
	}
}

// A lone agent's label one char past its badge keeps its source prefix: only a
// namesake's suffix is kept by cutting the label.
func TestALoneLabelJustPastItsBadgeKeepsItsSourcePrefix(t *testing.T) {
	budget := officeBadgeCells() - markerCells
	label := "cc·" + strings.Repeat("r", budget-2)
	a := badged(label, "sess-abcd", 0, running())
	if got, want := shown([]*agent.Slot{a}, a), string([]rune(label)[:budget]); got != want {
		t.Errorf("reads %q, want %q", got, want)
	}
}

// A long name's badge, marker and all, fills officeBadgeCells() and no more, short only by
// the half a wide character would split.
func TestALongNamesBadgeFillsItsCellsMarkerIncluded(t *testing.T) {
	for _, label := range []string{
		"cc·a-very-long-project-name",
		"cc·\u65e5\u672c\u8a9eプロジェクト\u7ba1\u7406ツール",
		"cc·a\u65e5\u672c\u8a9eプロジェクト\u7ba1\u7406",
	} {
		a := badged(label, "sess-abcd", 0, running())
		badge := BadgeMarker + shown([]*agent.Slot{a}, a)
		if n := Cells(badge); n < officeBadgeCells()-1 || n > officeBadgeCells() {
			t.Errorf("%q takes %d cells", badge, n)
		}
	}
}

// relativeContrast is WCAG 2.1's contrast ratio of two colors.
func relativeContrast(a, b pix.RGB) float64 {
	luminance := func(c pix.RGB) float64 {
		lin := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// A badge's name is small text, so it holds WCAG AA's text contrast on its plate;
// its marker is a graphic, held to the non-text bar. Over every source this office
// reads and an unregistered one, in every tone and theme.
func TestEveryBadgeInkReadsOnItsPlateInEveryTheme(t *testing.T) {
	const textRatio, graphicRatio = 4.5, 3.0
	var agents []*agent.Slot
	for _, source := range []string{"claude-code", "opencode", "unregistered"} {
		tones := inEveryTone(of(source, "repo", running()))
		agents = append(agents, tones[:]...)
	}
	for _, th := range worldtest.Variants() {
		plate := NewBadge(layout.Point{}, agents[0], nil, officeBadgeCells(), th).Plate
		if plate != th.UI.TooltipBg {
			t.Errorf("%s: the plate is %v, not the tooltip's", th.Name, plate)
		}
		for _, a := range agents {
			ink := InkOf(a, th)
			if got := relativeContrast(ink.Name, plate); got < textRatio {
				t.Errorf("%s tone %d %s: name %.2f:1", th.Name, toneOf(a), a.Source, got)
			}
			if got := relativeContrast(ink.Marker, plate); got < graphicRatio {
				t.Errorf("%s tone %d %s: marker %.2f:1", th.Name, toneOf(a), a.Source, got)
			}
		}
	}
}

// Each tone inks the name in its theme role; exiting over any state.
func TestABadgesNameIsInkedByItsTone(t *testing.T) {
	ui := &normal.UI
	tones := inEveryTone(badged("cc·api", "s", 0, running()))
	for i, want := range []pix.RGB{ui.LabelRunning, ui.LabelRequiresAction, ui.LabelIdle, ui.LabelExiting} {
		b := NewBadge(layout.Point{}, tones[i], nil, officeBadgeCells(), normal)
		if b.Name.Ink != want {
			t.Errorf("tone %d: name %v, want %v", i, b.Name.Ink, want)
		}
		if b.Marker != normal.Source.ClaudeCode {
			t.Errorf("tone %d: marker %v, want the source's hue", i, b.Marker)
		}
	}
}

// Sixteen agents of one floor all named cc·src each read the label with their own
// suffix, whole.
func TestSixteenAgentsOfOneLabelEachReadTheirOwnSuffix(t *testing.T) {
	all := make([]*agent.Slot, 0, 16)
	for i := range 16 {
		all = append(all, badged("cc·src", string(rune('a'+i)), i, running()))
	}
	names := NamesakesOf(slices.Values(all))
	seen := map[string]bool{}
	for _, a := range all {
		got := NewBadge(layout.Point{}, a, names, officeBadgeCells(), normal).Name.Text
		if want := "cc·src" + SuffixOf(a.ID).Tail(); got != want {
			t.Errorf("reads %q, want %q", got, want)
		}
		seen[got] = true
	}
	if len(seen) != len(all) {
		t.Errorf("%d names for %d agents", len(seen), len(all))
	}
}

// A label of 80 emoji, two cells each, keeps the whole emoji that fit and never the
// mark a longer one is capped with.
func TestAnEightyCharEmojiLabelKeepsWholeEmoji(t *testing.T) {
	rockets := strings.Repeat("\U0001f680", agent.MaxFieldChars)
	prefixed := "cc·" + strings.Repeat("\U0001f680", agent.MaxFieldChars-3)
	for _, tc := range []struct{ label, want string }{
		{rockets, strings.Repeat("\U0001f680", 6)},
		{agent.DisplaySafe(rockets + "\U0001f680"), strings.Repeat("\U0001f680", 6)},
		{prefixed, "cc·" + strings.Repeat("\U0001f680", 5)},
	} {
		a := badged(tc.label, "sess-abcd", 0, running())
		got := shown([]*agent.Slot{a}, a)
		if got != tc.want {
			t.Errorf("%d chars: %q, want %q", len([]rune(tc.label)), got, tc.want)
		}
		if n := Cells(BadgeMarker + got); n > officeBadgeCells() {
			t.Errorf("%q takes %d cells", got, n)
		}
	}
}

// A badge hung at each edge of an office keeps to its text area: moved in at the
// left and the top, cut at the right and the bottom where an inset covers them, and
// running on past them where none does, for the terminal to cut.
func TestABadgeAtEachEdgeKeepsToTheTextArea(t *testing.T) {
	inset := layout.Viewport{Size: layout.Size{W: 160, H: 96}, Insets: layout.Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}}
	for _, v := range []layout.Viewport{layout.Full(160, 96), inset} {
		s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			t.Fatalf("%+v does not lay out", v)
		}
		open, in := v.Insets == layout.Insets{}, s.Inner
		a := badged("cc\u00b7edge-of-office", "s", 0, running())
		w := markerCells + Cells(NewBadge(layout.Point{}, a, nil, officeBadgeCells(), normal).Name.Text)
		midX, midY := in.X+in.W/2, in.Y+in.H/2
		// the first and last cells wholly inside the insets
		left, right, top, bottom := in.X, in.Right(), (in.Y+1)/layout.CellRows, in.Bottom()/layout.CellRows
		cut := func(full, short int) int {
			if open {
				return full
			}
			return short
		}
		for _, tc := range []struct {
			edge            string
			at              layout.Point
			col, row, cells int
		}{
			{"left", layout.Point{X: in.X, Y: midY}, left, (midY - LabelGap) / 2, w},
			{"right", layout.Point{X: in.Right() - 1, Y: midY}, in.Right() - 1 - w/2, (midY - LabelGap) / 2, cut(w, right-(in.Right()-1-w/2))},
			{"top", layout.Point{X: midX, Y: in.Y}, midX - w/2, top, w},
			{"bottom", layout.Point{X: midX, Y: in.Bottom() + LabelGap}, midX - w/2, bottom, cut(w, 0)},
		} {
			b := NewBadge(tc.at, a, nil, officeBadgeCells(), normal)
			if b.At != tc.at {
				t.Errorf("%s: the badge hangs at %v, not its anchor %v", tc.edge, b.At, tc.at)
			}
			col, row, cells := LineAt(b.At, Over, w, s.TextArea())
			if col != tc.col || row != tc.row || cells != tc.cells {
				t.Errorf("%s, %+v: (%d, %d) %d cells, want (%d, %d) %d", tc.edge, v.Insets, col, row, cells, tc.col, tc.row, tc.cells)
			}
		}
	}
}

// display/text.rs:385-404 bubble_hangs_over_its_badge.
func TestABubbleHangsOverItsBadge(t *testing.T) {
	b := Badge{Agent: 1, At: layout.Point{X: 40, Y: 30}}
	r := NewBubble(&b, "LGTM!", normal)
	if r.At != (layout.Point{X: 40, Y: 26}) || r.Align != Over {
		t.Errorf("at %v align %v", r.At, r.Align)
	}
	if len(r.Spans) != 1 || r.Spans[0] != (Span{Text: "LGTM!", Ink: normal.UI.TooltipText}) {
		t.Errorf("spans %+v", r.Spans)
	}
	if r.Plate == nil || *r.Plate != normal.UI.TooltipBg {
		t.Errorf("plate %v", r.Plate)
	}
	b.At.Y = 2
	if y := NewBubble(&b, "LGTM!", normal).At.Y; y != 0 {
		t.Errorf("a bubble near the top is at row %d", y)
	}
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }

// officeBadgeCells is the office room's badge width.
func officeBadgeCells() int { return officeRoom().BadgeCells() }

// edited is fsys with the file called name holding data.
type edited struct {
	fs.FS
	name string
	data []byte
}

func (e edited) Open(name string) (fs.File, error) {
	if name == e.name {
		return fstest.MapFS{name: {Data: e.data}}.Open(name)
	}
	return e.FS.Open(name)
}

// officePackWhere is the office theme's pack with the text from of its manifest
// written as to, and the error that loading it gives.
func officePackWhere(t *testing.T, from, to string) (*art.Pack, error) {
	t.Helper()
	const manifest = "themes/office/pack.toml"
	src, err := fs.ReadFile(assets.FS, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(src, []byte(from)) != 1 {
		t.Fatalf("the office pack does not say %q once", from)
	}
	return art.LoadPack(edited{assets.FS, manifest, bytes.Replace(src, []byte(from), []byte(to), 1)}, "themes/office")
}
