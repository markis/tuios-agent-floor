package world

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
)

// The study-room theme's art, held to the office art it stands in for, as it
// was drawn to be: the art's own checks, run over the theme's pack.

// studyRoomAndOffice are the study-room theme and the office's pack, which
// its pack builds on.
func studyRoomAndOffice(t *testing.T) (*World, *art.Pack) {
	t.Helper()
	s, err := Load("study-room")
	if err != nil {
		t.Fatalf("the study-room theme does not load: %v", err)
	}
	o, err := Load("office")
	if err != nil {
		t.Fatalf("the office theme does not load: %v", err)
	}
	return s, o.Pack
}

// sameShape is how got differs from want, the office art it stands in for, in
// frames, size, marks, frame time or stride; "" where it does not.
func sameShape(got, want *art.Sprite) string {
	if g, w := len(got.Frames()), len(want.Frames()); g != w {
		return fmt.Sprintf("has %d frames; the office's has %d", g, w)
	}
	w0 := want.FrameAt(0)
	for i, f := range got.Frames() {
		if f.W() != w0.W() || f.H() != w0.H() {
			return fmt.Sprintf("frame %d is %dx%d; the office's is %dx%d", i, f.W(), f.H(), w0.W(), w0.H())
		}
		if g, w := got.Marks(i), want.Marks(i); !slices.Equal(g, w) {
			return fmt.Sprintf("frame %d marks %v; the office's %v", i, g, w)
		}
	}
	if got.FrameMS() != want.FrameMS() || got.Stride() != want.Stride() {
		return fmt.Sprintf("steps every %d ms by %d; the office's every %d ms by %d",
			got.FrameMS(), got.Stride(), want.FrameMS(), want.Stride())
	}
	return ""
}

// Each character draws each pose in art of the office figure's pose's shape:
// its frames, size, head marks, frame time and stride. So do the desks, the
// chair and the door the art they stand in for.
func TestTheStudyRoomsArtKeepsTheOfficesShapes(t *testing.T) {
	w, office := studyRoomAndOffice(t)
	study, c := w.Pack, w.Figures.Characters
	for i, ch := range c.Characters {
		for _, pose := range PoseNames {
			name, _ := c.Draws(i, pose)
			piece, _ := pieceOf(pose)
			if why := sameShape(study.Named(name), office.Piece(piece)); why != "" {
				t.Errorf("%s's %s, %s, %s", ch.Name, pose, name, why)
			}
		}
	}
	for _, p := range []art.Piece{art.Desk, art.DeskNorth, art.DeskFront, art.DeskChair} {
		if why := sameShape(study.Piece(p), office.Piece(p)); why != "" {
			t.Errorf("the study room's %s %s", p.Name(), why)
		}
	}
	if why := sameShape(study.Named(w.Parts.Door.Elevator.Sprite), office.Piece(art.Door)); why != "" {
		t.Errorf("the study room's door %s", why)
	}
	for _, f := range []art.Facing{art.South, art.North} {
		if g, w := study.BulbOffset(f), office.BulbOffset(f); g != w {
			t.Errorf("the study desk facing %v hangs its bulb at %v; the office's at %v", f, g, w)
		}
	}
}

// pieceOf is the piece called name.
func pieceOf(name string) (art.Piece, bool) {
	for p := range art.PieceCount {
		if p.Name() == name {
			return p, true
		}
	}
	return 0, false
}

// The study room's code-drawn parts keep the room's geometry: the window
// frame is the narrowest window wide and marks where it stretches, the sign is
// the neon panel's size with one flat field inside its border for the board's
// text, the clock face is the clock's size, and the floor and the wall are
// tiles of one frame.
func TestTheStudyRoomsRoomArtFitsTheRoom(t *testing.T) {
	w, _ := studyRoomAndOffice(t)
	study, p := w.Pack, &w.Parts
	room := study.Room()
	win := study.Named(p.Window.Sprite.Sprite)
	if got := win.FrameAt(0).W(); got != room.WindowW {
		t.Errorf("the window frame is %d wide; the narrowest window is %d", got, room.WindowW)
	}
	marks := make([]string, 0, len(win.Marks(0)))
	for _, m := range win.Marks(0) {
		marks = append(marks, m.Name)
	}
	for _, name := range []string{"stretch_x", "stretch_y"} {
		if !slices.Contains(marks, name) {
			t.Errorf("the window frame marks no %s", name)
		}
	}
	sign := study.Named(p.Sign.Sprite.Sprite).FrameAt(0)
	if sign.W() != room.NeonPanelW || sign.H() != room.NeonPanelH {
		t.Fatalf("the sign is %dx%d; the panel is %dx%d", sign.W(), sign.H(), room.NeonPanelW, room.NeonPanelH)
	}
	in := room.NeonPanelBorder
	field, _ := sign.Get(in, in)
	for y := in; y < sign.H()-in; y++ {
		for x := in; x < sign.W()-in; x++ {
			if px, _ := sign.Get(x, y); px != field || !px.Opaque {
				t.Fatalf("the sign's field is not one flat color at (%d,%d)", x, y)
			}
		}
	}
	face := study.Named(p.Clock.SpriteHands.Sprite).FrameAt(0)
	if face.W() != room.ClockW || face.H() != room.ClockH {
		t.Errorf("the clock face is %dx%d; the clock is %dx%d", face.W(), face.H(), room.ClockW, room.ClockH)
	}
	for _, tile := range []string{p.Floor.Tiles.Sprite, p.Wall.Tiles.Sprite} {
		if n := len(study.Named(tile).Frames()); n != 1 {
			t.Errorf("the tile %s has %d frames; a tile has one", tile, n)
		}
	}
}

// The study room's palette is the office's with keys of its own added after
// it: every office key keeps its index and its color, so the office's art
// draws the same in it, and the two together stay within what a frame can
// index.
func TestTheStudyRoomsPaletteAddsToTheOffices(t *testing.T) {
	w, office := studyRoomAndOffice(t)
	mine, theirs := w.Pack.Palette().Resolved(), office.Palette().Resolved()
	if len(mine) <= len(theirs) || len(mine) > art.PaletteCapacity {
		t.Fatalf("%d keys over the office's %d; want more, and at most %d", len(mine), len(theirs), art.PaletteCapacity)
	}
	if !slices.Equal(mine[:len(theirs)], theirs) {
		t.Error("the office's keys are not the first of the study room's, in its colors")
	}
	// Skin is no recolour's: no character's recolour key is one of the seven tones.
	for _, k := range w.Figures.Characters.RecolourKeys {
		if strings.ContainsRune("ŚŜŞŠṠṢṨ", k) {
			t.Errorf("the recolour key %q is a skin tone's", k)
		}
	}
}
