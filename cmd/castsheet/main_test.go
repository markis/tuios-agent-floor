package main

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"tuios-agent-floor/internal/scene/world"
)

// drawn is the image castsheet writes for args.
func drawn(t *testing.T, args ...string) image.Image {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.png")
	if err := run(append(args, out)); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// The study room's cast sheet is a row for each of its seven characters and a
// column for each pose, each cell its figure box, in which the pose is drawn:
// no cell is all the floor's color.
func TestTheCastSheetDrawsTheStudyRoomsCast(t *testing.T) {
	img := drawn(t, "--theme", "study-room", "--scale", "1")
	w, err := world.Load("study-room")
	if err != nil {
		t.Fatal(err)
	}
	cast, room := w.Figures.Characters.Characters, w.Pack.Room()
	labelW := 0
	for _, ch := range cast {
		labelW = max(labelW, len(ch.Name)*(glyphW+1))
	}
	cellW, cellH := room.CharacterSpriteW, room.CharacterSpriteH
	wantW := gap + labelW + gap + len(world.PoseNames)*(cellW+gap)
	wantH := gap + len(cast)*(cellH+gap)
	if b := img.Bounds(); b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("the sheet is %dx%d; want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	floor := img.At(gap+labelW+gap, gap) // a cell's corner, which no figure reaches
	for row := range cast {
		for col, pose := range world.PoseNames {
			left, top := gap+labelW+gap+col*(cellW+gap), gap+row*(cellH+gap)
			drew := false
			for y := top; y < top+cellH && !drew; y++ {
				for x := left; x < left+cellW && !drew; x++ {
					drew = img.At(x, y) != floor
				}
			}
			if !drew {
				t.Errorf("%s %s: the cell is empty", cast[row].Name, pose)
			}
		}
	}
}

// A scale draws each scene pixel as a block of that side.
func TestTheCastSheetScales(t *testing.T) {
	one := drawn(t, "--theme", "study-room", "--scale", "1").Bounds()
	four := drawn(t, "--theme", "study-room").Bounds()
	if four.Dx() != 4*one.Dx() || four.Dy() != 4*one.Dy() {
		t.Errorf("at the default scale the sheet is %v, and %v at 1; want four times", four.Size(), one.Size())
	}
}

// The office theme's figures are recoloured, not a cast, and an unknown theme
// is no theme: neither draws a sheet.
func TestTheCastSheetRefusesAThemeWithNoCast(t *testing.T) {
	dir := t.TempDir()
	if err := run([]string{"--theme", "office", filepath.Join(dir, "office.png")}); !errors.Is(err, errCast) {
		t.Errorf("the office: %v; want %v", err, errCast)
	}
	if err := run([]string{"--theme", "no-such-theme", filepath.Join(dir, "none.png")}); !errors.Is(err, errTheme) {
		t.Errorf("no such theme: %v; want %v", err, errTheme)
	}
	if err := run([]string{"--theme", "study-room", "--scale", "0", filepath.Join(dir, "zero.png")}); !errors.Is(err, errScale) {
		t.Errorf("scale 0: %v; want %v", err, errScale)
	}
	if _, err := os.Stat(filepath.Join(dir, "office.png")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a sheet was written for the office: %v", err)
	}
}
