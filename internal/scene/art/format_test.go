package art

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/pix"
)

// miniPalette is A, B and the transparent '.'.
func miniPalette() *Palette {
	p := NewPalette()
	p.Insert('A', Pixel{C: pix.RGB{R: 1, G: 2, B: 3}, Opaque: true})
	p.Insert('B', Pixel{C: pix.RGB{R: 4, G: 5, B: 6}, Opaque: true})
	p.Insert('.', Pixel{})
	return p
}

func parse(t *testing.T, src string) (*Sprite, error) {
	t.Helper()
	return ParseSprite(src, miniPalette())
}

func TestFinalFrameWidthErrorCarriesLineContext(t *testing.T) {
	p := NewPalette()
	p.Insert('X', Pixel{C: pix.RGB{R: 1, G: 1, B: 1}, Opaque: true})
	_, err := ParseSprite("@frame 0\nX X\nX\n", p) //nolint:dupword // sprite rows, not prose
	if err == nil || !strings.Contains(err.Error(), "line") {
		t.Fatalf("final-frame parse error needs line context: %v", err)
	}
}

func TestParsesTwoFrameMiniSprite(t *testing.T) {
	src, err := os.ReadFile("testdata/mini.sprite")
	if err != nil {
		t.Fatal(err)
	}
	s, err := parse(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	frames := s.Frames()
	if len(frames) != 2 {
		t.Fatalf("%d frames, want 2", len(frames))
	}
	f := frames[0]
	if f.W() != 4 || f.H() != 2 {
		t.Fatalf("frame is %dx%d, want 4x2", f.W(), f.H())
	}
	cells := f.Cells()
	a := Pixel{C: pix.RGB{R: 1, G: 2, B: 3}, Opaque: true}
	b := Pixel{C: pix.RGB{R: 4, G: 5, B: 6}, Opaque: true}
	if cells[0] != a || cells[1].Opaque || cells[2] != b || cells[3].Opaque {
		t.Errorf("first row = %v", cells[:4])
	}
}

func TestRejectsInconsistentRowWidths(t *testing.T) {
	_, err := parse(t, "@frame 0\nA . B .\nA . B")
	if err == nil || !strings.Contains(err.Error(), "row width") {
		t.Fatalf("got: %v", err)
	}
}

func TestRejectsEmptySourceWithNoFrames(t *testing.T) {
	_, err := parse(t, "")
	if err == nil || !strings.Contains(err.Error(), "contains no frames") || !errors.Is(err, ErrNoFrames) {
		t.Fatalf("empty source must fail with 'contains no frames'; got: %v", err)
	}
}

func TestRejectsMultiCharPixelToken(t *testing.T) {
	_, err := parse(t, "@frame 0\nAB . .")
	if err == nil || !strings.Contains(err.Error(), "single character") {
		t.Fatalf("a multi-char pixel token must fail; got: %v", err)
	}
}

func TestRejectsFrameBlockWithNoRows(t *testing.T) {
	// Back-to-back @frame headers: the first block has zero rows.
	_, err := parse(t, "@frame 0\n@frame 1\nA")
	if err == nil || !strings.Contains(err.Error(), "no rows") {
		t.Fatalf("an empty frame block must fail with 'frame has no rows'; got: %v", err)
	}
}

func lineOf(t *testing.T, src string) int {
	t.Helper()
	_, err := parse(t, src)
	var le *LineError
	if !errors.As(err, &le) {
		t.Fatalf("%q: %v is not a line error", src, err)
	}
	return le.Line
}

func TestAFrameErrorNamesTheLineAtFault(t *testing.T) {
	for _, c := range []struct {
		name, src string
		line      int
	}{
		{"the ragged row", "@frame 0\nA A\nA\nA A\n@frame 1\nA A", 3},  //nolint:dupword // sprite rows, not prose
		{"the mark outside", "@frame 0\n@mark hat 5 0\nA A\nA A\n", 2}, //nolint:dupword // sprite rows, not prose
		{"the empty frame", "@frame 0\nA\n@frame 1\n@frame 2\nA", 3},
		{"the unknown key", "@frame 0\nA z", 2},
		{"data before a frame", "A", 1},
	} {
		if got := lineOf(t, c.src); got != c.line {
			t.Errorf("%s: line %d, want %d", c.name, got, c.line)
		}
	}
}

func TestABadPixelNamesItsLine(t *testing.T) {
	_, err := parse(t, "@frame 0\nA z")
	if err == nil || err.Error() != "unknown palette key 'z' (line 2)" {
		t.Fatalf("got %v", err)
	}
}

func TestMarksBelongToTheirFrame(t *testing.T) {
	src := "@frame 0 # first\n@mark cup 1 0\n@mark head.front 0 1\nA B\nB A\n@frame 1\nA B\nB A\n" //nolint:dupword // sprite rows, not prose
	s, err := parse(t, src)
	if err != nil {
		t.Fatal(err)
	}
	want := []Mark{{"cup", 1, 0}, {"head.front", 0, 1}}
	got := s.Marks(0)
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("frame 0 marks = %v, want %v", got, want)
	}
	if len(s.Marks(1)) != 0 || len(s.Marks(9)) != 0 {
		t.Errorf("frame 1 marks = %v, frame 9 marks = %v", s.Marks(1), s.Marks(9))
	}
}

func TestMarkRules(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"two fields", "@frame 0\n@mark cup 1\nA", "@mark takes a name and a column and a row"},
		{"four fields", "@frame 0\n@mark cup 1 2 3\nA", "@mark takes a name and a column and a row"},
		{"uppercase name", "@frame 0\n@mark Cup 0 0\nA", `@mark name "Cup" is not lowercase letters, digits, '.' and '_'`},
		{"negative coordinate", "@frame 0\n@mark cup -1 0\nA", `@mark "-1" is not a pixel coordinate`},
		{
			"head without a view",
			"@frame 0\n@mark head.hat 0 0\nA",
			`@mark head.hat names no view: a head is head.<one of ["front", "back", "side", "crown"]>`,
		},
		{"a mark twice", "@frame 0\n@mark cup 0 0\n@mark cup 0 0\nA", "a frame names each mark once, and one head"},
		{"two heads", "@frame 0\n@mark head.front 0 0\n@mark head.back 0 0\nA", "a frame names each mark once, and one head"},
		{"outside the frame", "@frame 0\n@mark cup 0 1\nA", "@mark cup 0 1 lies outside its 1x1 frame"},
		{"mark before frame", "@mark cup 0 0\n@frame 0\nA", "pixel data before any @frame"},
		{"frame without number", "@frame\nA", "@frame requires a number"},
	} {
		_, err := parse(t, c.src)
		if err == nil || !strings.HasPrefix(err.Error(), c.want+" (line ") {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestAPixelKeyPastTheIndicesAFrameCanHoldIsRejected(t *testing.T) {
	p := NewPalette()
	for i := range PaletteCapacity + 1 {
		p.Insert(crowdedKey(i), Pixel{C: pix.RGB{R: uint8(i)}, Opaque: true})
	}
	if _, err := ParseSprite("@frame 0\n"+string(crowdedKey(PaletteCapacity-1)), p); err != nil {
		t.Fatalf("the last index must fit: %v", err)
	}
	_, err := ParseSprite("@frame 0\n"+string(crowdedKey(PaletteCapacity)), p)
	if err == nil || !strings.Contains(err.Error(), "is past the 65536 a frame can index") {
		t.Fatalf("got %v", err)
	}
}

// crowdedKey is the i'th of as many distinct keys as a test needs, each a
// valid character that no theme uses.
func crowdedKey(i int) rune { return rune(0x20000 + i) }

func TestAFrameIndexesPastTheTwoHundredFiftySixthKey(t *testing.T) {
	p := NewPalette()
	for i := range 300 {
		p.Insert(crowdedKey(i), Pixel{C: pix.RGB{R: uint8(i % 256), G: uint8(i / 256)}, Opaque: true})
	}
	s, err := ParseSprite("@frame 0\n"+string(crowdedKey(299)), p)
	if err != nil {
		t.Fatal(err)
	}
	dst := pix.NewBuffer(1, 1, pix.RGB{})
	Blit(s.FrameAt(0), 0, 0, dst)
	if got, want := dst.At(0, 0), (pix.RGB{R: 43, G: 1}); got != want {
		t.Errorf("the 300th key blitted %v, want %v", got, want)
	}
}

func TestARecolourReachesAKeyPastTheTwoHundredFiftySixth(t *testing.T) {
	p := NewPalette()
	for i := range 300 {
		p.Insert(crowdedKey(i), opaque(red))
	}
	s, err := ParseSprite("@frame 0\n"+string(crowdedKey(299)), p)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Recolored(0, map[rune]Pixel{crowdedKey(299): opaque(green)})
	if got := f.Cells()[0]; got != opaque(green) {
		t.Errorf("the 300th key recoloured to %v, want %v", got, opaque(green))
	}
}

func TestAPaletteOfMoreKeysThanAFrameCanIndexIsAnError(t *testing.T) {
	var full strings.Builder
	full.WriteString("[palette]\n")
	for i := range PaletteCapacity + 1 {
		fmt.Fprintf(&full, "\"%c\" = \"#010203\"\n", crowdedKey(i))
	}
	_, err := loadPackOver(nil, "x/pack.toml", full.String(), nil)
	if !errors.Is(err, errPaletteKeys) {
		t.Errorf("65 537 keys: %v, want an error wrapping errPaletteKeys", err)
	}
}

func TestACommentEndsALine(t *testing.T) {
	s, err := parse(t, "# header\n@frame 3 # numbered\nA # one\n\n  B  \n")
	if err != nil {
		t.Fatal(err)
	}
	if f := s.FrameAt(0); f.W() != 1 || f.H() != 2 {
		t.Errorf("frame is %dx%d, want 1x2", f.W(), f.H())
	}
}
