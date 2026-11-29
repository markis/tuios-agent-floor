package art

import (
	"image"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

// lightCatalog is the catalog of one light piece, "candle", whose art is src
// and whose visual is visual.
func lightCatalog(t *testing.T, src, visual string) (map[string]*Furniture, error) {
	t.Helper()
	s, err := ParseSprite(src, miniPalette())
	if err != nil {
		t.Fatalf("parsing the test sprite: %v", err)
	}
	var m manifest
	md, err := toml.Decode("[sprites.candle]\n[furniture.candle]\nsprite = \"candle\"\nvisual = "+visual+"\ntraits = [\"light\"]\n", &m)
	if err != nil {
		t.Fatalf("decoding the test manifest: %v", err)
	}
	return buildCatalog(m.Furniture, md.Undecoded(), map[string]*Sprite{"candle": s})
}

const lightFrame = "A A\nA A\n" //nolint:dupword // sprite rows, not prose

// A light piece's `light` mark, the same in every frame, is where its light
// comes from; a piece with none throws it from its base.
func TestALightMarkIsWhereThePiecesLightComesFrom(t *testing.T) {
	c, err := lightCatalog(t, "@frame 0\n@mark light 1 0\n"+lightFrame+"@frame 1\n@mark light 1 0\n"+lightFrame, "[2, 2]")
	if err != nil {
		t.Fatal(err)
	}
	if f := c["candle"]; !f.HasLightAt || f.LightAt != image.Pt(1, 0) {
		t.Errorf("light at %v (set %v), want (1, 0)", f.LightAt, f.HasLightAt)
	}
	c, err = lightCatalog(t, "@frame 0\n"+lightFrame, "[2, 2]")
	if err != nil {
		t.Fatal(err)
	}
	if c["candle"].HasLightAt {
		t.Error("a piece with no light mark has a light point")
	}
}

func TestABadLightMarkIsRefusedNamingThePiece(t *testing.T) {
	tests := []struct {
		name, src, visual string
	}{
		{"outside the visual", "@frame 0\n@mark light 1 1\n" + lightFrame, "[2, 1]"},
		{"in one frame only", "@frame 0\n@mark light 1 0\n" + lightFrame + "@frame 1\n" + lightFrame, "[2, 2]"},
		{"in two places", "@frame 0\n@mark light 1 0\n" + lightFrame + "@frame 1\n@mark light 0 0\n" + lightFrame, "[2, 2]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := lightCatalog(t, tc.src, tc.visual)
			if err == nil || !strings.Contains(err.Error(), "candle") || !strings.Contains(err.Error(), "light") {
				t.Errorf("error %v, want one naming the piece \"candle\" and its light mark", err)
			}
		})
	}
}
