package scene

import (
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"tuios-office/assets"
	"tuios-office/internal/scene/world"
)

// hawkthorne is the hawkthorne theme, loaded once for every test, as the
// program loads it once.
var hawkthorne = sync.OnceValues(func() (*world.World, error) { return world.Load("hawkthorne") })

func hawkthorneWorld(tb testing.TB) *world.World {
	tb.Helper()
	w, err := hawkthorne()
	if err != nil {
		tb.Fatalf("the hawkthorne theme does not load: %v", err)
	}
	return w
}

// The hawkthorne theme loads: built on the study room and laid out by it, in
// two variants of its own, day and night, which are the study room's but for
// their names.
func TestTheHawkthorneThemeLoads(t *testing.T) {
	w, study := hawkthorneWorld(t), studyRoomWorld(t)
	if w.Name != "hawkthorne" || w.Base != "study-room" || w.Layout != "study-room" {
		t.Errorf("theme %q on %q laid out by %q; want hawkthorne on study-room, laid out by study-room", w.Name, w.Base, w.Layout)
	}
	names := make([]string, 0, len(w.Variants))
	for _, v := range w.Variants {
		names = append(names, v.Name)
	}
	if want := []string{"day", "night"}; !slices.Equal(names, want) {
		t.Fatalf("variants %v; want %v", names, want)
	}
	for _, v := range w.Variants {
		theirs, ok := study.Variant(v.Name)
		if !ok {
			t.Fatalf("the study room has no variant %s", v.Name)
		}
		mine, same := *v, *theirs
		mine.DisplayName, same.DisplayName = "", ""
		if !reflect.DeepEqual(mine, same) {
			t.Errorf("variant %s is not a copy of the study room's", v.Name)
		}
		if !strings.HasPrefix(v.DisplayName, "Hawkthorne") {
			t.Errorf("variant %s is called %q", v.Name, v.DisplayName)
		}
	}
	if !reflect.DeepEqual(w.Parts, study.Parts) || w.Signals != study.Signals {
		t.Error("the parts or the signals are not the study room's")
	}
}

// The hawkthorne cast begins with Jeff, who draws every pose in art of his
// own; there are no recolour sets, and four cap inks.
func TestTheHawkthorneCastBeginsWithJeff(t *testing.T) {
	w := hawkthorneWorld(t)
	c := w.Figures.Characters
	if w.Figures.Kind != "characters" || c == nil {
		t.Fatalf("figures of kind %q; want characters", w.Figures.Kind)
	}
	if c.Characters[0].Name != "jeff" {
		t.Errorf("the cast begins with %q; want jeff", c.Characters[0].Name)
	}
	for _, pose := range world.PoseNames {
		if drew, _ := c.Draws(0, pose); drew != "jeff_"+pose {
			t.Errorf("jeff draws %s with %q; want jeff_%s", pose, drew, pose)
		}
	}
	if len(c.RecolourKeys) != 0 || len(c.RecolourSets) != 0 || len(c.CapInks) != 4 {
		t.Errorf("%d recolour keys, %d sets and %d cap inks; want none, none and four",
			len(c.RecolourKeys), len(c.RecolourSets), len(c.CapInks))
	}
}

// The study group are the first seven agents, in the show's billing, each
// drawn in every pose by art of its own.
func TestTheHawkthorneCastBeginsWithTheStudyGroup(t *testing.T) {
	c := hawkthorneWorld(t).Figures.Characters
	want := []string{"jeff", "britta", "abed", "troy", "annie", "shirley", "pierce"}
	if len(c.Characters) < len(want) {
		t.Fatalf("the cast has %d characters; want at least %d", len(c.Characters), len(want))
	}
	for i, name := range want {
		if got := c.Characters[i].Name; got != name {
			t.Errorf("cast entry %d is %q; want %q", i+1, got, name)
		}
		for _, pose := range world.PoseNames {
			if drew, _ := c.Draws(i, pose); drew != name+"_"+pose {
				t.Errorf("%s draws %s with %q; want %s_%s", name, pose, drew, name, pose)
			}
		}
	}
}

// Every frame of every pose of every character of the cast has a head mark
// inside it, so that a subagent's cap always lands on its head.
func TestEveryHawkthorneFrameHasAHeadMark(t *testing.T) {
	w := hawkthorneWorld(t)
	c := w.Figures.Characters
	for i, ch := range c.Characters {
		for _, pose := range world.PoseNames {
			name, _ := c.Draws(i, pose)
			s := w.Pack.Named(name)
			for f, frame := range s.Frames() {
				head, _, ok := s.Head(f)
				switch {
				case !ok:
					t.Errorf("%s %s (%s) frame %d has no head mark", ch.Name, pose, name, f)
				case head.X < 0 || head.Y < 0 || head.X >= frame.W() || head.Y >= frame.H():
					t.Errorf("%s %s (%s) frame %d has its head mark at %v, outside its %dx%d",
						ch.Name, pose, name, f, head, frame.W(), frame.H())
				}
			}
		}
	}
}

// standingPoses are the poses a figure is drawn on its feet in, whose frames
// are walking_y_off tall, the feet on the last row; the others sit.
var standingPoses = []string{"standing", "walking", "walking_back", "holding_coffee", "walking_coffee"}

// Every frame of the cast is cut to the room's figure box, so that a figure
// stands in one place whatever its pose: as wide as character_sprite_w, which
// the office centers on where it stands or sits; walking_y_off tall on its
// feet, which the office places by their top; and two rows shorter seated, its
// legs cut, as the office's own figures are.
func TestEveryHawkthorneFrameIsCutToTheRoomsBox(t *testing.T) {
	w := hawkthorneWorld(t)
	c, room := w.Figures.Characters, w.Pack.Room()
	if room.WalkingYOff != room.CharacterSpriteH {
		t.Errorf("walking_y_off %d and character_sprite_h %d differ", room.WalkingYOff, room.CharacterSpriteH)
	}
	for i, ch := range c.Characters {
		for _, pose := range world.PoseNames {
			name, _ := c.Draws(i, pose)
			wantH := room.WalkingYOff - 2
			if slices.Contains(standingPoses, pose) {
				wantH = room.WalkingYOff
			}
			for f, frame := range w.Pack.Named(name).Frames() {
				if frame.W() != room.CharacterSpriteW || frame.H() != wantH {
					t.Errorf("%s %s (%s) frame %d is %dx%d; want %dx%d",
						ch.Name, pose, name, f, frame.W(), frame.H(), room.CharacterSpriteW, wantH)
				}
			}
		}
	}
}

// The credits ship with the theme, in the embedded files: whose the art is,
// the game's copyright notice, which the license asks to be kept, where its
// source is, its license and where that is written, that it is for
// non-commercial use, and what was changed.
func TestTheHawkthorneCreditsShipWithTheTheme(t *testing.T) {
	b, err := fs.ReadFile(assets.FS, "themes/hawkthorne/CREDITS.md")
	if err != nil {
		t.Fatal(err)
	}
	credits := string(b)
	for _, want := range []string{
		"Project Hawkthorne",
		"Copyright (c) 2012-2014 Project Hawkthorne",
		"https://github.com/hawkthorne/hawkthorne-journey",
		"CC BY-NC 4.0",
		"https://creativecommons.org/licenses/by-nc/4.0/",
		"non-commercial",
		"## What was changed",
		"halved",
		"cut to the office's poses",
		"re-paletted",
		"by hand",
	} {
		if !strings.Contains(credits, want) {
			t.Errorf("CREDITS.md does not say %q", want)
		}
	}
}
