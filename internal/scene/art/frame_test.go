package art

import (
	"testing"

	"tuios-agent-floor/internal/scene/pix"
)

var (
	red   = pix.RGB{R: 255}
	green = pix.RGB{G: 255}
)

func opaque(c pix.RGB) Pixel { return Pixel{C: c, Opaque: true} }

func TestMirrorHReversesEachRow(t *testing.T) {
	s, err := ParseSprite("@frame 0\nA B .\n. B A\n", miniPalette())
	if err != nil {
		t.Fatal(err)
	}
	f := s.FrameAt(0)
	m := f.MirrorH()
	if m.W() != 3 || m.H() != 2 {
		t.Fatalf("mirror is %dx%d", m.W(), m.H())
	}
	for y := range 2 {
		for x := range 3 {
			want, _ := f.Get(2-x, y)
			if got, _ := m.Get(x, y); got != want {
				t.Errorf("(%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
	if again := m.MirrorH(); again.Cells()[0] != f.Cells()[0] {
		t.Error("mirroring twice is not the identity")
	}
}

func TestFrameAtWrapsToTheFirstPastTheLast(t *testing.T) {
	s, err := ParseSprite("@frame 0\nA\n@frame 1\nB\n", miniPalette())
	if err != nil {
		t.Fatal(err)
	}
	if s.FrameAt(1) != s.Frames()[1] {
		t.Error("FrameAt(1) is not frame 1")
	}
	if s.FrameAt(2) != s.Frames()[0] || s.FrameAt(99) != s.Frames()[0] {
		t.Error("an index past the last must show the first")
	}
}

// Wrap is the one rule of which frame an index shows: what is shown, recolored
// or marked for an index is what it is for the index Wrap gives.
func TestWrapIsTheFrameAnIndexShows(t *testing.T) {
	src := "@frame 0\n@mark head.front 0 0\nA\n@frame 1\n@mark head.back 0 0\nB\n"
	s, err := ParseSprite(src, miniPalette())
	if err != nil {
		t.Fatal(err)
	}
	var pack Pack
	pack.pieces[Seated] = s
	for i, want := range map[int]int{0: 0, 1: 1, 2: 0, 3: 0, 99: 0, -1: 0, -99: 0} {
		if got := s.Wrap(i); got != want {
			t.Errorf("index %d shows frame %d, want %d", i, got, want)
		}
		if s.FrameAt(i) != s.Frames()[want] {
			t.Errorf("FrameAt(%d) is not frame %d", i, want)
		}
		if got := s.Recolored(i, nil).Cells()[0]; got != s.Frames()[want].Cells()[0] {
			t.Errorf("Recolored(%d) is not frame %d", i, want)
		}
		if _, view, _ := pack.Piece(Seated).Head(i); view != []HeadView{HeadFront, HeadBack}[want] {
			t.Errorf("Head of index %d is frame %s's, want frame %d's", i, view, want)
		}
	}
}

func TestTimingIsWhatTheManifestSets(t *testing.T) {
	s, err := ParseSprite("@frame 0\nA\n", miniPalette())
	if err != nil {
		t.Fatal(err)
	}
	if s.FrameMS() != 0 || s.Stride() != 0 {
		t.Errorf("fresh sprite timing = %d, %d", s.FrameMS(), s.Stride())
	}
	s.SetTiming(120, 6)
	if s.FrameMS() != 120 || s.Stride() != 6 {
		t.Errorf("timing = %d, %d", s.FrameMS(), s.Stride())
	}
}

func rampPalette() *Palette {
	p := NewPalette()
	p.Insert('H', opaque(pix.RGB{R: 42, G: 26, B: 14}))
	p.InsertRamp('h', 'H', -1)
	p.Insert('S', opaque(pix.RGB{R: 232, G: 180, B: 138}))
	p.Insert('.', Pixel{})
	return p
}

func TestARampKeyIsTheStepOfItsBase(t *testing.T) {
	p := rampPalette()
	got, ok := p.Get('h')
	if !ok || !got.Opaque || got.C != (pix.RGB{R: 42, G: 26, B: 14}).Ramp(-1) {
		t.Errorf("h = %v, %v", got, ok)
	}
	if _, ok := p.Get('z'); ok {
		t.Error("an undefined key resolves")
	}
}

func TestARampOfAnUndefinedKeyOrOfARampDoesNotResolve(t *testing.T) {
	p := rampPalette()
	p.InsertRamp('x', 'q', 1)
	p.InsertRamp('y', 'h', 1)
	for _, k := range []rune{'x', 'y'} {
		if _, ok := p.Get(k); ok {
			t.Errorf("%q resolves", k)
		}
		if _, ok := p.DrawableIndex(k); ok {
			t.Errorf("%q is drawable", k)
		}
	}
}

func TestARampOfATransparentKeyIsTransparent(t *testing.T) {
	p := rampPalette()
	p.InsertRamp('t', '.', 2)
	got, ok := p.Get('t')
	if !ok || got.Opaque {
		t.Errorf("t = %v, %v", got, ok)
	}
}

func TestRecoloredReplacesAKeyAndEveryRampOfIt(t *testing.T) {
	s, err := ParseSprite("@frame 0\nH h S .\n", rampPalette())
	if err != nil {
		t.Fatal(err)
	}
	over := map[rune]Pixel{'H': opaque(red), 'S': opaque(green), '.': opaque(red), 'q': opaque(red)}
	f := s.Recolored(0, over)
	cells := f.Cells()
	if cells[0] != opaque(red) {
		t.Errorf("H = %v", cells[0])
	}
	if cells[1] != opaque(red.Ramp(-1)) {
		t.Errorf("h = %v, want the ramp of the new H %v", cells[1], red.Ramp(-1))
	}
	if cells[2] != opaque(green) {
		t.Errorf("S = %v", cells[2])
	}
	if cells[3].Opaque {
		t.Errorf("an override must not add a color to a transparent key: %v", cells[3])
	}
	// The sprite's own frame and palette are untouched.
	if s.FrameAt(0).Cells()[0] != opaque(pix.RGB{R: 42, G: 26, B: 14}) {
		t.Error("Recolored changed the sprite")
	}
}

func TestRecoloredWrapsItsFrameIndex(t *testing.T) {
	s, err := ParseSprite("@frame 0\nH\n@frame 1\nS\n", rampPalette())
	if err != nil {
		t.Fatal(err)
	}
	if s.Recolored(7, nil).Cells()[0] != s.FrameAt(0).Cells()[0] {
		t.Error("an index past the last must recolor the first")
	}
}

func TestKeyReplacedInPlaceKeepsItsIndex(t *testing.T) {
	p := NewPalette()
	p.Insert('A', opaque(red))
	p.Insert('B', opaque(green))
	p.Insert('A', opaque(green))
	if i, _ := p.IndexOf('A'); i != 0 {
		t.Errorf("A moved to %d", i)
	}
	if len(p.Resolved()) != 2 {
		t.Errorf("%d entries", len(p.Resolved()))
	}
}
