package text

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// cluster is one cluster Clusters yields and its cells.
type cluster struct {
	text  string
	cells int
}

func clustersOf(s string) []cluster {
	var got []cluster
	for c, n := range Clusters(s) {
		got = append(got, cluster{c, n})
	}
	return got
}

func TestCellsCountTerminalColumnsNotChars(t *testing.T) {
	// The state glyphs are East Asian ambiguous, one column under the non-CJK
	// measure, so this measure is the count of characters for them.
	for _, tc := range []struct {
		text  string
		cells int
	}{
		{"\u00b7\u00d7\u2191\u2193", 4}, // · × ↑ ↓
		{"\u25cf\u25d0\u25cb\u25cc", 4}, // ● ◐ ○ ◌, one column each
		{"[q]uit", 6},
		{"\U0001f99e", 2}, // 🦞
		{"a\u0301", 1},
	} {
		if got := Cells(tc.text); got != tc.cells {
			t.Errorf("Cells(%q) = %d, want %d", tc.text, got, tc.cells)
		}
	}
}

// The footer counts its own text by characters, so every glyph it writes must be
// one cell. The reference's list less ♩, the sound's, which is not ours.
func TestFooterVocabularyIsSingleColumnSoCharsCountMatchesCells(t *testing.T) {
	for _, c := range "\u00b7\u00d7\u2191\u2193\u26a0\u2026" {
		if got := Cells(string(c)); got != 1 {
			t.Errorf("footer glyph U+%04X %q takes %d cells, want 1", c, c, got)
		}
	}
}

// The footer and the board count an icon as one character, so every icon's glyph,
// and the badge's marker, is one cell.
func TestEveryIconIsOneCell(t *testing.T) {
	for i := Alert; i <= Warning; i++ {
		if g := i.Glyph(); g == "" || Cells(g) != 1 {
			t.Errorf("icon %d writes %q, %d cells, want one", i, g, Cells(g))
		}
	}
	if Cells(BadgeMarker) != 1 {
		t.Errorf("the badge marker %q takes %d cells", BadgeMarker, Cells(BadgeMarker))
	}
	if NoIcon.Glyph() != "" || (Warning+1).Glyph() != "" {
		t.Error("no icon writes a glyph")
	}
}

func TestIconsWriteTheReferencesTerminalGlyphs(t *testing.T) {
	want := map[Icon]string{
		Alert: "\u25b2", Running: "\u25cf", Idle: "\u25cb", RequiresAction: "\u25d0", Exiting: "\u25cc",
		Up: "\u25b2", NoUp: "\u25b3", Down: "\u25bc", NoDown: "\u25bd", Warning: "\u26a0",
	}
	for i := Alert; i <= Warning; i++ {
		if got := i.Glyph(); got != want[i] {
			t.Errorf("icon %d writes %q, want %q", i, got, want[i])
		}
	}
}

// A control character, a bidi control, bytes that are not UTF-8 and a cluster of no
// width take no cell, so none of them is ever written: the rest is, cluster by
// cluster.
func TestClustersLeaveOutWhatTakesNoCell(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want []cluster
	}{
		{"a control", "a\x07b", []cluster{{"a", 1}, {"b", 1}}},
		{"a line break", "a\r\nb\tc", []cluster{{"a", 1}, {"b", 1}, {"c", 1}}},
		{"a C1 control", "a\u009b31m", []cluster{{"a", 1}, {"3", 1}, {"1", 1}, {"m", 1}}},
		{"a joiner first", "\u200dab", []cluster{{"a", 1}, {"b", 1}}},
		{"a zero-width space", "a\u200bb", []cluster{{"a", 1}, {"b", 1}}},
		{"an override", "\u202eab\u202c", []cluster{{"a", 1}, {"b", 1}}},
		{"an isolate", "\u2067ab\u2069", []cluster{{"a", 1}, {"b", 1}}},
		{"marks", "\u200fa\u200e\u061c", []cluster{{"a", 1}}},
		{"not UTF-8", "a\xffb\x9b", []cluster{{"a", 1}, {"b", 1}}},
		{"right to left", "\u0644\u0627", []cluster{{"\u0644", 1}, {"\u0627", 1}}},
		{"a wide one", "a\u6f22", []cluster{{"a", 1}, {"\u6f22", 2}}},
		{"a joined emoji", "\U0001f469\u200d\U0001f4bb", []cluster{{"\U0001f469\u200d\U0001f4bb", 2}}},
		{"a combining mark", "e\u0301\u0301x", []cluster{{"e\u0301\u0301", 1}, {"x", 1}}},
		{"nothing", "", nil},
	} {
		got := clustersOf(tc.text)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: Clusters(%q) = %v, want %v", tc.name, tc.text, got, tc.want)
		}
		sum := 0
		for _, c := range tc.want {
			sum += c.cells
		}
		if n := Cells(tc.text); n != sum {
			t.Errorf("%s: Cells(%q) = %d, want %d", tc.name, tc.text, n, sum)
		}
	}
}

func TestClustersStopWhenTold(t *testing.T) {
	n := 0
	for range Clusters("abc") {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("yielded %d after a break", n)
	}
}

// A halfwidth sound mark, U+FF9E or U+FF9F, takes a cell of its own, as the
// reference counts it and as a terminal draws it, though it rides in its kana's
// cluster: it is yielded on its own, with what follows it in that cluster, so that
// tcell writes it in the cell counted for it.
func TestAHalfwidthSoundMarkTakesACellOfItsOwn(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []cluster
	}{
		{"\uff76\uff9e", []cluster{{"\uff76", 1}, {"\uff9e", 1}}},
		{"\uff8a\uff9f", []cluster{{"\uff8a", 1}, {"\uff9f", 1}}},
		{"\uff9e", []cluster{{"\uff9e", 1}}},
		{"\uff76\uff9e\uff9ex", []cluster{{"\uff76", 1}, {"\uff9e", 1}, {"\uff9e", 1}, {"x", 1}}},
		{"\uff76\u0301\uff9e", []cluster{{"\uff76\u0301", 1}, {"\uff9e", 1}}},
		{"\uff9e\u0301", []cluster{{"\uff9e\u0301", 1}}},
		{"\u200d\uff9e", []cluster{{"\uff9e", 1}}},
	} {
		if got := clustersOf(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("Clusters(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
	// The reference's values for its three strings.
	for text, cells := range map[string]int{"\uff76\uff9e": 2, "\uff8a\uff9f": 2, "\uff9e": 1} {
		if got := Cells(text); got != cells {
			t.Errorf("Cells(%q) = %d, want %d", text, got, cells)
		}
	}
}

// tcell's limit, pinned so that a change is seen: a Thai or Indic spacing mark
// stays in its cluster, which tcell writes in one cell, the width of its first
// character, and so does Cells, though a terminal draws it in two.
func TestASpacingMarkStaysInItsClusterAsTcellWritesIt(t *testing.T) {
	for _, text := range []string{"\u0e01\u0e33", "\u0915\u094d\u0937"} {
		if got := clustersOf(text); !slices.Equal(got, []cluster{{text, 1}}) {
			t.Errorf("Clusters(%q) = %v, want it whole in one cell", text, got)
		}
	}
}

// The widths are the reference's, never east Asian: the width tests pass in a run
// with tcell's RUNEWIDTH_EASTASIAN switch set.
func TestTheWidthsIgnoreTheEastAsianSwitch(t *testing.T) {
	if os.Getenv("RUNEWIDTH_EASTASIAN") != "" {
		t.Skip("this is the run with the switch set")
	}
	tests := []string{
		"TestCellsCountTerminalColumnsNotChars",
		"TestFooterVocabularyIsSingleColumnSoCharsCountMatchesCells",
		"TestEveryIconIsOneCell",
		"TestAHalfwidthSoundMarkTakesACellOfItsOwn",
	}
	cmd := exec.Command(os.Args[0], "-test.run=^("+strings.Join(tests, "|")+")$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), "RUNEWIDTH_EASTASIAN=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("with RUNEWIDTH_EASTASIAN=1: %v\n%s", err, out)
	}
	for _, name := range tests {
		if !strings.Contains(string(out), "--- PASS: "+name+" ") {
			t.Errorf("with RUNEWIDTH_EASTASIAN=1, %s did not pass:\n%s", name, out)
		}
	}
}
