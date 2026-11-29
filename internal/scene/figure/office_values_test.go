package figure_test

import (
	"reflect"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's figures hold the looks' own values: the recolored keys, the
// outfits, hairs, skins and cap inks, the screen's tint on a face, and the
// thirteen character pieces the cache recolors, each its own pose.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	if w.Figures.Kind != "recolour" {
		t.Fatalf("the figures are %q, want recolour", w.Figures.Kind)
	}
	r := w.Figures.Recolour
	if want := (world.FigureKeys{Shirt: figure.ShirtKey, Pants: figure.PantsKey, Hair: figure.HairKey, Skin: figure.SkinKey}); r.Keys != want {
		t.Errorf("the keys are %+v, want %+v", r.Keys, want)
	}
	outfits := make([][2]pix.RGB, len(r.Outfits))
	for i, o := range r.Outfits {
		outfits[i] = [2]pix.RGB{o.Shirt, o.Pants}
	}
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"outfits", outfits, figure.Outfits},
		{"hairs", r.Hairs, figure.Hairs},
		{"skins", r.Skins, figure.Skins},
		{"cap_inks", r.CapInks, figure.CapInks},
	} {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("the figures' %s are %v, want %v", c.name, c.got, c.want)
		}
	}
	if r.ScreenShare != float32(figure.ScreenShare) {
		t.Errorf("screen_share is %v, want %v", r.ScreenShare, figure.ScreenShare)
	}
	poses := map[string]string{}
	for p := art.Seated; p <= art.TypingBack; p++ {
		poses[p.Name()] = p.Name()
	}
	if len(poses) != 13 || !reflect.DeepEqual(r.Poses, poses) {
		t.Errorf("the poses are %v, want the 13 character pieces %v", r.Poses, poses)
	}
}
