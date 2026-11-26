package agent

import "testing"

// fnvRef is an independent FNV-1a 64 over source, 0xff, opaque.
func fnvRef(source, opaque string) uint64 {
	data := append([]byte(source), 0xff)
	data = append(data, []byte(opaque)...)
	h := uint64(0xcbf29ce484222325)
	for _, b := range data {
		h ^= uint64(b)
		h *= 0x100000001b3
	}
	return h
}

func TestFromPartsFollowsFNV1a(t *testing.T) {
	cases := [][2]string{
		{"claude-code", "session-123"},
		{"opencode", "ses_abc"},
		{"", ""},
		{"a", "bc"},
		{"claude-code", "naïve·ü"},
	}
	for _, c := range cases {
		if got, want := uint64(FromParts(c[0], c[1])), fnvRef(c[0], c[1]); got != want {
			t.Errorf("FromParts(%q,%q) = %016x, want %016x", c[0], c[1], got, want)
		}
	}
}

func TestFromPartsIsStable(t *testing.T) {
	first, again := FromParts("claude-code", "session-123"), FromParts("claude-code", "session-123")
	if first != again {
		t.Fatal("not stable")
	}
	// Pinned value so the hash can't drift silently.
	if got := FromParts("claude-code", "session-123").String(); got != ID(fnvRef("claude-code", "session-123")).String() {
		t.Fatalf("pinned: %s", got)
	}
}

func TestFromPartsDiffersPerPath(t *testing.T) {
	a := FromParts("claude-code", "/Users/me/.claude/projects/x/abc.jsonl")
	b := FromParts("claude-code", "/Users/me/.claude/projects/x/def.jsonl")
	if a == b {
		t.Fatal("ids equal for different paths")
	}
}

func TestFromPartsDistinguishesSourceAndOpaque(t *testing.T) {
	if FromParts("claude-code", "session-123") == FromParts("opencode", "session-123") {
		t.Fatal("sources collide")
	}
}

func TestFromPartsHasDomainSeparator(t *testing.T) {
	if FromParts("a", "bc") == FromParts("ab", "c") {
		t.Fatal("(a,bc) collides with (ab,c)")
	}
}

func TestIDStringIsSixteenHexDigits(t *testing.T) {
	for _, id := range []ID{0, 1, 0xdeadbeef, ^ID(0), FromParts("x", "y")} {
		s := id.String()
		if len(s) != 16 {
			t.Errorf("%q has length %d", s, len(s))
		}
		for _, r := range s {
			if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
				t.Errorf("%q is not lowercase hex", s)
			}
		}
	}
	if ID(0xab).String() != "00000000000000ab" {
		t.Fatalf("got %s", ID(0xab).String())
	}
}
