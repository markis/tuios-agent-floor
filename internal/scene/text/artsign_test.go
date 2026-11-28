package text

import (
	"slices"
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
	"tuios-office/internal/scene/world/worldtest"
)

// A sign of art writes the board's brand in its own ink, the variant's color it
// names, and in its alert ink while someone waits, where the theme shows the
// alert; the rest of the board, and a neon's brand, are as the office writes
// them.
func TestASignOfArtWritesTheBrandInItsInk(t *testing.T) {
	th := theme.ByName("dracula")
	office := worldtest.Office()
	art := &world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.label_idle", AlertInk: "office.clock_rim"}}
	without := office.Signals
	without.NeonAlert = false
	box := layout.Bounds{X: 2, Y: 2, W: officeBoardW(), H: 6}
	for _, c := range []struct {
		name    string
		sign    *world.Sign
		signals *world.Signals
		waiting bool
		want    pix.RGB
	}{
		{"a neon, someone waiting", &office.Parts.Sign, &office.Signals, true, th.UI.NeonBrand},
		{"a neon, nobody waiting", &office.Parts.Sign, &office.Signals, false, th.UI.NeonBrand},
		{"art, nobody waiting", art, &office.Signals, false, th.UI.LabelIdle},
		{"art, someone waiting", art, &office.Signals, true, th.Office.ClockRim},
		{"art, someone waiting, no alert shown", art, &without, true, th.UI.LabelIdle},
	} {
		c0 := counts(2, 0, 1)
		if c.waiting {
			c0 = counts(2, 1, 1)
		}
		plain := BuildBoard(c0, 0, Place{}, "", epochBeat(0), officeBoardW())
		b := plain
		b.WriteOn(c.sign, c.signals, th)
		got, want := b.Runs(th, box), plain.Runs(th, box)
		if ink := got[0].Spans[0].Ink; ink != c.want {
			t.Errorf("%s: the brand is in %v, want %v", c.name, ink, c.want)
		}
		got[0].Spans[0].Ink = want[0].Spans[0].Ink
		for i := range got {
			if !slices.Equal(got[i].Spans, want[i].Spans) || got[i].At != want[i].At {
				t.Errorf("%s: line %d is %+v, want the office's %+v", c.name, i, got[i], want[i])
			}
		}
	}
}
