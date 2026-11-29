package text

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
)

func TestASpanWritesItsIconElseItsText(t *testing.T) {
	ink := pix.RGB{R: 1}
	if got := (Span{Text: "run", Ink: ink}).Glyphs(); got != "run" {
		t.Errorf("a text span writes %q", got)
	}
	if got := (Span{Text: "ignored", Icon: Alert, Ink: ink}).Glyphs(); got != "\u25b2" {
		t.Errorf("an icon span writes %q", got)
	}
}

// layer is a frame's text of one badge and two signs, the second on a plate.
func layer() Layer {
	return Layer{
		Badges: []Badge{{
			Agent: 7, At: layout.Point{X: 20, Y: 9}, Marker: pix.RGB{R: 9}, Name: Span{Text: "cc", Ink: pix.RGB{G: 9}}, Plate: pix.RGB{B: 9},
		}},
		Signs: []Run{
			{At: layout.Point{X: 2, Y: 2}, Align: Left, Spans: []Span{{Text: "tuios-agent-floor", Ink: pix.RGB{R: 1}}}, Bold: true},
			{At: layout.Point{X: 50, Y: 20}, Align: Center, Spans: []Span{{Icon: NoUp}, {Text: " F1 "}, {Icon: NoDown}}, Plate: new(pix.RGB{B: 3})},
		},
		Within: layout.Bounds{W: 65535, H: 65535},
	}
}

// Two layers are equal when they show the same text in the same places: a plate is
// compared by its color, and any one change is seen.
func TestALayerEqualsOnlyTheSameText(t *testing.T) {
	a := layer()
	if b := layer(); !a.Equal(&b) {
		t.Fatal("two layers of the same text differ")
	}
	if !(&Layer{}).Equal(&Layer{Badges: []Badge{}, Signs: []Run{}}) {
		t.Error("no text differs from no text")
	}
	for name, change := range map[string]func(*Layer){
		"a badge's name":   func(l *Layer) { l.Badges[0].Name.Text = "cd" },
		"a badge's place":  func(l *Layer) { l.Badges[0].At.X++ },
		"a badge more":     func(l *Layer) { l.Badges = append(l.Badges, l.Badges[0]) },
		"one board column": func(l *Layer) { l.Signs[0].Spans[0].Text = "boardE" },
		"an ink":           func(l *Layer) { l.Signs[0].Spans[0].Ink.G++ },
		"an icon":          func(l *Layer) { l.Signs[1].Spans[0].Icon = Up },
		"a plate's color":  func(l *Layer) { l.Signs[1].Plate = new(pix.RGB{B: 4}) },
		"no plate":         func(l *Layer) { l.Signs[1].Plate = nil },
		"a plate":          func(l *Layer) { l.Signs[0].Plate = new(pix.RGB{}) },
		"bold":             func(l *Layer) { l.Signs[0].Bold = false },
		"an align":         func(l *Layer) { l.Signs[0].Align = Right },
		"a sign less":      func(l *Layer) { l.Signs = l.Signs[:1] },
		"the area":         func(l *Layer) { l.Within.W-- },
	} {
		b := layer()
		change(&b)
		if a.Equal(&b) || b.Equal(&a) {
			t.Errorf("a layer with another %s equals the first", name)
		}
	}
}

// A clone shares nothing with the layer it was made from: a painter that reuses
// its slices does not change the one held.
func TestALayersCloneSharesNothing(t *testing.T) {
	a := layer()
	held := a.Clone()
	a.Badges[0].Name.Text = "zz"
	a.Signs[0].Spans[0].Text = "zz"
	*a.Signs[1].Plate = pix.RGB{R: 200}
	if want := layer(); !held.Equal(&want) {
		t.Fatalf("the clone changed with its original: %+v", held)
	}
	if (&Layer{}).Clone().Badges != nil {
		t.Error("an empty layer's clone holds badges")
	}
}

func TestALayerComparesAndClonesItsBubbles(t *testing.T) {
	bubble := func() Run {
		return Run{At: layout.Point{X: 5, Y: 5}, Align: Over, Spans: []Span{{Text: "hi", Ink: pix.RGB{R: 1}}}, Plate: new(pix.RGB{B: 1})}
	}
	a, b := layer(), layer()
	a.Bubbles = []Run{bubble()}
	if a.Equal(&b) || b.Equal(&a) {
		t.Fatal("a layer with a bubble equals one without")
	}
	b.Bubbles = []Run{bubble()}
	if !a.Equal(&b) {
		t.Fatal("equal bubbles differ")
	}
	b.Bubbles[0].Spans[0].Text = "ho"
	if a.Equal(&b) {
		t.Fatal("a changed bubble is not seen")
	}
	held := a.Clone()
	a.Bubbles[0].Spans[0].Text = "zz"
	*a.Bubbles[0].Plate = pix.RGB{R: 200}
	if held.Bubbles[0].Spans[0].Text != "hi" || *held.Bubbles[0].Plate != (pix.RGB{B: 1}) {
		t.Errorf("the clone shares memory: %+v", held.Bubbles[0])
	}
}

func TestALayerComparesAndClonesItsCard(t *testing.T) {
	base := layer()
	withCard := func() Layer {
		l := layer()
		l.Card = &Card{W: 20, Lines: [][]CardSpan{{{Text: "a"}}, {{Text: "b", Ink: pix.RGB{R: 1}}}}}
		return l
	}
	a, b := withCard(), withCard()
	if !a.Equal(&b) {
		t.Error("the same card is not equal")
	}
	if base.Equal(&a) || a.Equal(&base) {
		t.Error("a card against none is equal")
	}
	b.Card.Lines[1][0].Ink = pix.RGB{R: 2}
	if a.Equal(&b) {
		t.Error("an ink change is not seen")
	}
	c := a.Clone()
	c.Card.Lines[1][0].Text = "changed"
	if a.Card.Lines[1][0].Text != "b" {
		t.Error("a clone's card shares its lines")
	}
	if bc := base.Clone(); !bc.Equal(&base) || bc.Card != nil {
		t.Error("a card-less layer clones to one")
	}
}
