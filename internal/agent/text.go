package agent

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxFieldChars caps a wire string kept for display (the reference's
// MAX_DECODED_FIELD_CHARS).
const MaxFieldChars = 80

// Ellipsize caps s at maxChars characters, marking a cut with an ellipsis after
// them.
func Ellipsize(s string, maxChars int) string {
	n := 0
	for i := range s {
		if n == maxChars {
			return s[:i] + "…"
		}
		n++
	}
	return s
}

// CwdBasename is a working directory's last name, as Rust's Path::file_name says
// it: none for an empty path, the root, one ending in "..", or a name that is not
// UTF-8.
func CwdBasename(path string) (string, bool) {
	for _, base := range slices.Backward(strings.Split(path, "/")) {
		switch base {
		case "", ".":
		case "..":
			return "", false
		default:
			return base, utf8.ValidString(base)
		}
	}
	return "", false
}

// IsTerminalUnsafe reports whether r can drive a terminal or reorder the text it
// shows: a control character (category Cc) or one of the Unicode Bidi_Control
// characters (category Cf, so Cc alone misses them while they reorder displayed
// text: the "Trojan Source" class, CVE-2021-42574). Zero-width characters are
// neither and stay, as in the reference.
func IsTerminalUnsafe(r rune) bool {
	return unicode.IsControl(r) || r == 0x061c || (r >= 0x200e && r <= 0x200f) ||
		(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
}

// StripUnsafe drops every IsTerminalUnsafe character. A byte that is not UTF-8
// becomes U+FFFD, as ranging a string reads it.
func StripUnsafe(s string) string {
	if !strings.ContainsFunc(s, IsTerminalUnsafe) && utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if !IsTerminalUnsafe(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// DisplaySafe makes an untrusted wire string safe to show: it strips terminal
// control and bidi characters (removing them, never replacing; an escape
// sequence loses its escape byte and the text after it stays), then caps the
// rest at MaxFieldChars characters, marking a cut with an ellipsis. This is the
// reference's display_safe.
func DisplaySafe(s string) string {
	return Ellipsize(StripUnsafe(s), MaxFieldChars)
}

// DisplayLine makes an untrusted wire string one display line: every white
// space character reads as a space (a tab or line break separates words rather
// than joining them), unsafe characters are stripped, each run of spaces is one
// space with the ends trimmed, and the rest is capped at MaxFieldChars
// characters, marking a cut with an ellipsis. This is the reference's one_line
// before display_safe.
func DisplayLine(s string) string {
	spaced := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
	return Ellipsize(strings.Join(strings.Fields(StripUnsafe(spaced)), " "), MaxFieldChars)
}

// MaxPrefixChars caps an unregistered source shown as its own prefix.
const MaxPrefixChars = 16

// LabelPrefix is a source's two-character display prefix, or its own name, made
// display-safe and cut to MaxPrefixChars, when it is unregistered: the one authority, so no deriver spells a prefix of its own.
func LabelPrefix(source string) string {
	switch source {
	case "claude-code":
		return "cc"
	case "opencode":
		return "oc"
	case "codex":
		return "cx"
	case "gemini-cli":
		return "gm"
	}
	return Ellipsize(DisplaySafe(source), MaxPrefixChars)
}

// DeriveLabel is the label a session of source gets from its working directory:
// the source's prefix joined to the directory's safe basename, or the prefix
// alone when there is none.
func DeriveLabel(source, cwd string) Label {
	prefix := LabelPrefix(source)
	if base, ok := CwdBasename(cwd); ok {
		if shown := DisplaySafe(base); shown != "" {
			return CwdDerived(JoinLabel(prefix, shown))
		}
	}
	return PrefixFallback(prefix)
}
