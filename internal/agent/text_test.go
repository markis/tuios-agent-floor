package agent

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// The reference's ellipsize_caps_on_chars_only_past_the_limit.
func TestEllipsizeCapsOnCharsOnlyPastTheLimit(t *testing.T) {
	// Multi-byte characters, so a byte-slicing regression garbles.
	exact := strings.Repeat("é", MaxFieldChars)
	if got := Ellipsize(exact, MaxFieldChars); got != exact {
		t.Errorf("at the limit: %q", got)
	}
	got := Ellipsize(exact+"é", MaxFieldChars)
	if utf8.RuneCountInString(got) != MaxFieldChars+1 || got != exact+"…" {
		t.Errorf("past the limit: %q, the cap must be marked", got)
	}
	if got := Ellipsize("", MaxFieldChars); got != "" {
		t.Errorf("empty: %q", got)
	}
}

// The path rules are Rust's Path::file_name.
func TestCwdBasenameIsThePathsFileName(t *testing.T) {
	for path, want := range map[string]string{
		"/repo/app":       "app",
		"/repo/app/":      "app",
		"/repo/app//":     "app",
		"/repo/app/.":     "app",
		"./app":           "app",
		"app":             "app",
		"/repo/..app":     "..app",
		`/repo/a\b`:       `a\b`,
		"/repo/two words": "two words",
		"":                "",
		"/":               "",
		"//":              "",
		".":               "",
		"./.":             "",
		"..":              "",
		"/repo/..":        "",
		"/repo/../":       "",
		"/repo/\xff":      "",
	} {
		got, ok := CwdBasename(path)
		if ok != (want != "") {
			t.Errorf("%q: found %v", path, ok)
		}
		if ok && got != want {
			t.Errorf("%q: %q, want %q", path, got, want)
		}
	}
}

func TestDisplaySafeStripsThenCaps(t *testing.T) {
	if got := DisplaySafe("a\x1b[31m\xe2\x80\xaeb\n"); got != "a[31mb" {
		t.Errorf("%q", got)
	}
	got := DisplaySafe(strings.Repeat("\x01é", MaxFieldChars*2))
	if utf8.RuneCountInString(got) != MaxFieldChars+1 || !strings.HasSuffix(got, "…") {
		t.Errorf("%q", got)
	}
}

func TestDeriveLabel(t *testing.T) {
	for _, tc := range []struct {
		name, source, cwd string
		want              Label
	}{
		{"a cwd", "claude-code", "/home/u/src/tuios-agent-floor", CwdDerived("cc·tuios-agent-floor")},
		{"no cwd", "kimi", "", PrefixFallback("kimi")},
		{"a basename that is only escapes", "claude-code", "/x/\x1b[31m", CwdDerived("cc·[31m")},
	} {
		if got := DeriveLabel(tc.source, tc.cwd); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
	// A basename with nothing left once made safe gives the prefix alone.
	if got := DeriveLabel("claude-code", "/x/\x01"); got != PrefixFallback("cc") {
		t.Errorf("a control-only basename: %+v", got)
	}
}

func TestLabelPrefix(t *testing.T) {
	for source, want := range map[string]string{
		"claude-code": "cc", "opencode": "oc", "codex": "cx", "gemini-cli": "gm", "kimi": "kimi",
	} {
		if got := LabelPrefix(source); got != want {
			t.Errorf("LabelPrefix(%q) = %q, want %q", source, got, want)
		}
	}
}

func TestLabelPrefixOfAnUnknownSourceIsSafeAndShort(t *testing.T) {
	if got := LabelPrefix("my-agent"); got != "my-agent" {
		t.Errorf("plain: %q", got)
	}
	if got := LabelPrefix("x\x1b[2Jy"); got != "x[2Jy" {
		t.Errorf("escape: %q", got)
	}
	long := strings.Repeat("é", 40)
	want := strings.Repeat("é", MaxPrefixChars) + "…"
	if got := LabelPrefix(long); got != want {
		t.Errorf("long: %q", got)
	}
}

// tooltip.rs:534 a_details_line_breaks_read_as_spaces.
func TestDisplayLineJoinsTheLines(t *testing.T) {
	for in, want := range map[string]string{
		"cd crates\ncargo\ttest": "cd crates cargo test",
		"allow\r\nthis":          "allow this",
		"  a  ":                  "a",
		"a \x1b b":               "a b",
		"a\x1b[31mb":             "a[31mb",
		"\u202e" + "evil":        "evil",
		" \t\n":                  "",
	} {
		if got := DisplayLine(in); got != want {
			t.Errorf("DisplayLine(%q) = %q, want %q", in, got, want)
		}
	}
	if got, want := DisplayLine(strings.Repeat("x", 100)), strings.Repeat("x", 80)+"…"; got != want {
		t.Errorf("a long line: %q", got)
	}
}
