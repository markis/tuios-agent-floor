package art

import (
	"errors"
	"strings"
	"testing"
)

// spriteManifest is filledManifest with one [sprites] table, called key and
// holding body, and one [furniture] entry whose sprite names sprite.
func spriteManifest(key, body, sprite string) (string, packFiles) {
	m, files := filledManifest("[sprites." + key + "]\n" + body + "\n" +
		"[furniture.thing]\nsprite = \"" + sprite + "\"\nvisual = [2, 1]\n")
	files["lamp.sprite"] = "@frame 0\n~ 9\n@frame 1\n9 ~\n"
	return m, files
}

// A [sprites] table is art a catalog entry draws by its name, read as an
// animation is: its frames and frame time.
func TestAnEntryDrawsItsSpritesArt(t *testing.T) {
	m, files := spriteManifest("lamp", "frames = [\"lamp.sprite\"]\nframe_ms = 300", "lamp")
	pack, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := pack.Furniture("thing")
	if !ok || !e.HasSprite || e.HasPiece || !e.HasArt() {
		t.Fatalf("thing is %+v; want it drawn from [sprites]", e)
	}
	s := pack.Sprite(e.Sprite)
	if s == nil || len(s.Frames()) != 2 || s.FrameMS() != 300 || s.FrameAt(0).W() != 2 {
		t.Fatalf("Sprite(lamp) = %+v; want its two frames at 300 ms", s)
	}
	if pack.Sprite("nope") != nil {
		t.Error("Sprite(nope) found art")
	}
}

// What can be wrong with a [sprites] table, or with an entry that names one,
// each with its own error.
func TestWhatIsWrongWithASpriteNamesIt(t *testing.T) {
	frames := "frames = [\"lamp.sprite\"]\nframe_ms = 300"
	tests := []struct {
		name, key, body, sprite string
		want                    error
		says                    string
	}{
		{"a key that names a piece", "plant", frames, "plant", errSpriteName, `[sprites] key "plant"`},
		{"a density variant's key", `"lamp@4x"`, frames, "plant", errSpriteName, `[sprites] key "lamp@4x"`},
		{"a dotted key", `"lamp.v2"`, frames, "plant", errSpriteName, `[sprites] key "lamp.v2"`},
		{"an entry naming neither a piece nor a sprite", "lamp", frames, "lmap", errFurnitureSprite, `[furniture.thing] sprite names no piece`},
		{"a frame the pack lacks", "lamp", "frames = [\"gone.sprite\"]\nframe_ms = 300", "lamp", nil, "missing embedded frame gone.sprite"},
		{"no frames", "lamp", "frames = []\nframe_ms = 300", "lamp", errTooFewFrames, "lamp has 0 frames"},
		{"no frame time", "lamp", `frames = ["lamp.sprite"]`, "lamp", errFrameMS, "[sprites.lamp] needs a frame_ms"},
		{"a negative frame time", "lamp", "frames = [\"lamp.sprite\"]\nframe_ms = -1", "lamp", errFrameMS, "[sprites.lamp] needs a frame_ms"},
		{"a stride out of range", "lamp", frames + "\nstride = 0", "lamp", errStride, "[sprites.lamp] stride 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, files := spriteManifest(tc.key, tc.body, tc.sprite)
			err := loadErr(t, m, files)
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Errorf("got %v; want %v", err, tc.want)
			}
			var missing *missingFrameError
			if tc.want == nil && !errors.As(err, &missing) {
				t.Errorf("got %v; want a missing frame", err)
			}
			if !strings.Contains(err.Error(), tc.says) {
				t.Errorf("error %q lacks %q", err, tc.says)
			}
		})
	}
}

// Every [sprites] art of the bundled pack loads, and an entry draws each.
func TestTheBundledSpritesAreEachAnEntrysArt(t *testing.T) {
	pack, err := LoadBundled()
	if err != nil {
		t.Fatal(err)
	}
	drawn := map[string]bool{}
	for _, name := range pack.FurnitureNames() {
		e, _ := pack.Furniture(name)
		if !e.HasSprite {
			continue
		}
		s := pack.Sprite(e.Sprite)
		if s == nil {
			t.Fatalf("%s names [sprites.%s], which the pack lacks", name, e.Sprite)
		}
		if w, h := s.FrameAt(0).W(), s.FrameAt(0).H(); w != e.Visual.X || h != e.Visual.Y {
			t.Errorf("%s: its art is %dx%d, its visual %v", name, w, h, e.Visual)
		}
		drawn[e.Sprite] = true
	}
	if len(pack.sprites) == 0 {
		t.Fatal("the bundled pack has no [sprites]")
	}
	for name := range pack.sprites {
		if !drawn[name] {
			t.Errorf("no catalog entry draws [sprites.%s]", name)
		}
	}
}
