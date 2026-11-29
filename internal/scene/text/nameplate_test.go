package text

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"
)

// named is an idle agent of claude-code wearing label, its id keyed by key, at
// desk 0 of the ground floor.
func named(label, key string) *agent.Slot {
	return &agent.Slot{
		ID:     agent.FromParts("claude-code", "/p/"+key+".jsonl"),
		Source: "claude-code",
		Label:  agent.Label{Text: label},
		Desk:   &agent.FloorDesk{},
	}
}

// plate is label's name, with a real suffix when suffixed.
func plate(label string, suffixed bool) Nameplate {
	n := Nameplate{label: label}
	if suffixed {
		n.suffix, n.shared = SuffixOf(agent.FromParts("claude-code", "/p/plate.jsonl")), true
	}
	return n
}

// Each namesake carries its own suffix after its whole label, whatever floor it
// works on: a list of a whole office counts them together.
func TestCollidingLabelsGetDisambigSuffixes(t *testing.T) {
	const label = "cc·a-very-long-project-name"
	a, b := named(label, "a"), named(label, "b")
	b.Desk = &agent.FloorDesk{Floor: a.Desk.Floor + 1, Index: a.Desk.Index}
	names := NamesakesOf(slices.Values([]*agent.Slot{a, b}))
	wantA, wantB := label+SuffixOf(a.ID).Tail(), label+SuffixOf(b.ID).Tail()
	if got := names.Nameplate(a).String(); got != wantA {
		t.Errorf("a reads %q, want %q", got, wantA)
	}
	if got := names.Nameplate(b).String(); got != wantB {
		t.Errorf("b reads %q, want %q", got, wantB)
	}
	if wantA == wantB {
		t.Errorf("two namesakes read alike: %q", wantA)
	}
}

func TestALabelNoOtherAgentWearsReadsBare(t *testing.T) {
	lone := named("cc·web", "c")
	all := []*agent.Slot{named("cc·api", "a"), named("cc·api", "b"), lone}
	bare := plate("cc·web", false)
	if got := NamesakesOf(slices.Values(all)).Nameplate(lone); got != bare {
		t.Errorf("among namesakes of another label: %+v, want %+v", got, bare)
	}
	if got := NamesakesOf(slices.Values([]*agent.Slot{lone})).Nameplate(lone); got != bare {
		t.Errorf("alone: %+v, want %+v", got, bare)
	}
}

// A suffix reads the same on every build that shows its agent, so a change to how
// it is derived has to edit these.
func TestASuffixIsPinnedPerAgentID(t *testing.T) {
	for _, tc := range []struct{ source, opaque, suffix string }{
		{"claude-code", "c0f7fb3f-dc9c-47c3-840d-f775dd2855a3", "9d1e"},
		{"codex", "019ea57d-7fa7-7812-b864-bdcb9b6c7e17", "d9d7"},
		{"reasonix", "/work/client-x/app", "d5db"},
	} {
		if got := SuffixOf(agent.FromParts(tc.source, tc.opaque)).String(); got != tc.suffix {
			t.Errorf("%s %s: %q, want %q", tc.source, tc.opaque, got, tc.suffix)
		}
	}
}

func TestAFitPassesAShortNameThrough(t *testing.T) {
	if got := plate("hello", false).Fit(16); got != "hello" {
		t.Errorf("a bare short name fits as %q", got)
	}
	short := plate("hi", true)
	if got := short.Fit(16); got != short.String() {
		t.Errorf("a suffixed short name fits as %q, want %q", got, short.String())
	}
}

func TestAFitKeepsTheSuffix(t *testing.T) {
	name := plate("TikTok-Android", true)
	if !name.shared {
		t.Fatal("premise: suffixed")
	}
	suffix := name.suffix
	out := name.Fit(16)
	if n := utf8.RuneCountInString(out); n != 16 {
		t.Errorf("%q is %d chars, want 16", out, n)
	}
	if !strings.HasSuffix(out, suffix.Tail()) {
		t.Errorf("suffix lost: %q", out)
	}
	if !strings.HasPrefix(out, "TikTok") {
		t.Errorf("label over-cut: %q", out)
	}
}

func TestAFitCutsABareNameFromItsEnd(t *testing.T) {
	if got := plate("a-very-long-project-name", false).Fit(8); got != "a-very-l" {
		t.Errorf("fits as %q, want a-very-l", got)
	}
}

// Cells too few for the tail take the whole name's start.
func TestAFitTooNarrowForTheTailCutsTheWholeName(t *testing.T) {
	name := plate("x", true)
	const cells = 4
	start := string([]rune(name.String())[:cells])
	if got := name.Fit(cells); got != start {
		t.Errorf("fits as %q, want %q", got, start)
	}
}

// The budget is in cells, which a CJK character takes two of: a wide name gets half
// the characters, the suffix kept as for any other.
func TestAFitBudgetsCellsNotChars(t *testing.T) {
	if got := plate("\u65e5\u672c\u8a9eプロジェクト", false).Fit(8); got != "\u65e5\u672c\u8a9eプ" {
		t.Errorf("a bare wide name fits as %q, want \u65e5\u672c\u8a9eプ", got)
	}
	suffixed := plate("\u65e5\u672c\u8a9eプロジェクト", true)
	suffix := suffixed.suffix
	if got, want := suffixed.Fit(12), "\u65e5\u672c\u8a9e"+suffix.Tail(); got != want {
		t.Errorf("a suffixed wide name fits as %q, want %q", got, want)
	}
}

// A budget never splits a grapheme cluster: a ZWJ sequence is kept whole or
// dropped whole.
func TestATakeKeepsClustersWhole(t *testing.T) {
	const coder = "\U0001f469\u200d\U0001f4bb"
	text := "a" + coder + "b"
	// The sequence is three chars in two cells, so it takes three.
	for _, tc := range []struct {
		budget int
		want   string
	}{{4, "a" + coder}, {3, "a"}, {1 << 16, text}} {
		if got := takeSpan(text, tc.budget); got != tc.want {
			t.Errorf("take %d: %q, want %q", tc.budget, got, tc.want)
		}
	}
}

// A first cluster wider than the budget takes nothing, as a terminal can't draw
// half of it.
func TestAClusterWiderThanTheBudgetIsDropped(t *testing.T) {
	if got := takeSpan("\u65e5x", 1); got != "" {
		t.Errorf("take 1: %q, want nothing", got)
	}
}
