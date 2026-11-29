package tally

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"tuios-agent-floor/internal/agent"
)

// A label that starts with a '/' has no leading token, so it names no tool.
func TestToolTallySkipsEmptyLeadingToken(t *testing.T) {
	s := scene(running("lead", "/usr/bin/thing", agent.ToolOther))
	if got := Tools(s); len(got) != 0 {
		t.Errorf("an empty leading token yields no tool, got %+v", got)
	}
	if got := Of(s).Running; got != 1 {
		t.Errorf("%d running, want 1: it still counts", got)
	}
}

// The tally half of footer_caps_tools_at_four: of six tools with one call each,
// the first four by name.
func TestFooterCapsToolsAtFour(t *testing.T) {
	s := scene(
		running("a", "Edit x", agent.ToolEdit),
		running("b", "Bash x", agent.ToolBash),
		running("c", "Read x", agent.ToolRead),
		running("d", "Write x", agent.ToolEdit),
		running("e", "Grep x", agent.ToolSearch),
		running("f", "Glob x", agent.ToolSearch),
	)
	want := []ToolCount{
		{"Bash", agent.ToolBash, 1},
		{"Edit", agent.ToolEdit, 1},
		{"Glob", agent.ToolSearch, 1},
		{"Grep", agent.ToolSearch, 1},
	}
	if got := Tools(s); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The tools of footer_full_width_mixed_states: the most used first, whoever is
// not running left out.
func TestFooterFullWidthMixedStates(t *testing.T) {
	s := scene(
		running("a", "Edit src/a.rs", agent.ToolEdit),
		running("b", "Edit src/b.rs", agent.ToolEdit),
		running("c", "Bash: ls", agent.ToolBash),
		requiresAction("d"), requiresAction("e"), idle("f"), idle("g"), idle("h"),
	)
	want := []ToolCount{{"Edit", agent.ToolEdit, 2}, {"Bash", agent.ToolBash, 1}}
	if got := Tools(s); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The kind half of footer_tool_hue_reads_kind_field: a dispatch shows as
// "Delegating" and its kind is the typed one, never read off the name.
func TestFooterToolHueReadsKindField(t *testing.T) {
	want := []ToolCount{{"Delegating", agent.ToolTask, 1}}
	if got := Tools(scene(running("lead", "Delegating", agent.ToolTask))); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	want = []ToolCount{{"Edit", agent.ToolOther, 1}}
	if got := Tools(scene(running("odd", "Edit x", agent.ToolOther))); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The most used first even where the names run the other way, and the cut falls
// after the order, so a tool used twice is never the one left out.
func TestToolsOrderByCountBeforeTheCut(t *testing.T) {
	s := scene(
		running("1", "Alpha", agent.ToolOther), running("2", "Beta", agent.ToolOther),
		running("3", "Gamma", agent.ToolOther), running("4", "Delta", agent.ToolOther),
		running("5", "Zeta x", agent.ToolOther), running("6", "Zeta y", agent.ToolOther),
	)
	want := []ToolCount{
		{"Zeta", agent.ToolOther, 2},
		{"Alpha", agent.ToolOther, 1},
		{"Beta", agent.ToolOther, 1},
		{"Delta", agent.ToolOther, 1},
	}
	if got := Tools(s); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// Those that share a token and not a kind are one tool, of the kind the first by
// id has, whatever order a map hands them out in.
func TestAToolsKindIsItsFirstSlotsByID(t *testing.T) {
	slots := make([]*agent.Slot, 24)
	for i := range slots {
		slots[i] = running(fmt.Sprint("agent ", i), "Bash x", agent.ToolOther)
	}
	first := slices.MinFunc(slots, func(a, b *agent.Slot) int { return cmp.Compare(a.ID, b.ID) })
	for _, kind := range []agent.ToolKind{agent.ToolTask, agent.ToolEdit, agent.ToolRead, agent.ToolBash, agent.ToolSearch} {
		first.State.Item.Kind = kind
		want := []ToolCount{{"Bash", kind, len(slots)}}
		if got := Tools(scene(slots...)); !slices.Equal(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

// Only a running slot's tool counts, one walking out included: it still runs.
func TestToolsCountRunningSlotsOnly(t *testing.T) {
	noDetail := slot("no detail", agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolBash}))
	// Only a running slot holds an item; one left on another's state is not shown.
	left := running("left", "Bash z", agent.ToolBash)
	left.State.Kind = agent.ActivityIdle
	s := scene(
		left,
		exiting(running("gone", "Edit x", agent.ToolEdit)),
		running("here", "Edit y", agent.ToolEdit),
		noDetail,
		slot("no item", agent.RunningActivity(nil)),
		idle("idle"), requiresAction("asking"),
	)
	want := []ToolCount{{"Edit", agent.ToolEdit, 2}}
	if got := Tools(s); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A token is the label's first run of letters and digits, as it stands. What
// counts as one is what Rust's char::is_alphanumeric says: a combining vowel
// sign is, a symbol, a bidi control or a byte that is not UTF-8 is not.
func TestATokenIsTheLeadingRunOfAlphanumerics(t *testing.T) {
	for _, tc := range []struct{ detail, want string }{
		{"Bash: ls", "Bash"},
		{"Bash", "Bash"},
		{"mcp__jira__search", "mcp"},
		{"apply_patch", "apply"},
		{"Web2 x", "Web2"},
		{"éDIT x", "éDIT"},
		{"λόγος x", "λόγος"},
		{"का x", "का"},
		{"xⅣ y", "xⅣ"},
		{"xⓑ y", "xⓑ"},
		{"x\u200fy", "x"},
		{"x\xffy", "x"},
		{"", ""},
		{" Edit", ""},
		{"_x", ""},
		{"\xffx", ""},
		{"⚠ x", ""},
	} {
		var want []ToolCount
		if tc.want != "" {
			want = []ToolCount{{tc.want, agent.ToolOther, 1}}
		}
		if got := Tools(scene(running("a", tc.detail, agent.ToolOther))); !slices.Equal(got, want) {
			t.Errorf("%q: got %+v, want %+v", tc.detail, got, want)
		}
	}
}
