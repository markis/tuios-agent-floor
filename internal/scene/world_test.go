package scene

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeWorld is the office theme, loaded once for every test, as the program
// loads it once: its pack is the one testEngine draws with.
func officeWorld() *world.World { return worldtest.Office() }

// mistake is what drawing in panics with, "" where it draws.
func mistake(t *testing.T, e *Engine, in *Input) string {
	t.Helper()
	said := ""
	func() {
		defer func() {
			if r := recover(); r != nil {
				said = fmt.Sprint(r)
			}
		}()
		e.Render(in)
	}()
	return said
}

// A frame is drawn from a loaded theme. One with none is the caller's mistake,
// and the engine says so rather than draw something.
func TestAFrameWithNoThemeIsTheCallersMistake(t *testing.T) {
	in := inputAt(168, 116)
	in.World = nil
	if said := mistake(t, testEngine(t), in); !strings.Contains(said, "Input.World is nil") {
		t.Errorf("a frame with no theme says %q; want it to name Input.World as nil", said)
	}
}

// The engine draws with its theme's pack, the one its layouts are resolved
// against: a frame of a theme whose pack is another is the caller's mistake.
func TestAFrameOfAThemeOfAnotherPackIsTheCallersMistake(t *testing.T) {
	other, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	w := *officeWorld()
	w.Pack = other
	in := inputAt(168, 116)
	in.World = &w
	if said := mistake(t, testEngine(t), in); !strings.Contains(said, "not the engine's") {
		t.Errorf("a frame of a theme of another pack says %q; want it to say the pack is not the engine's", said)
	}
	if said := mistake(t, testEngine(t), inputAt(168, 116)); said != "" {
		t.Errorf("a frame of the engine's theme says %q", said)
	}
}

// A theme a part of which, or whose figures, lack their kind's values is the
// caller's mistake: the engine names the part before a painter reads through
// a nil, which world.Load never hands it but a World built by hand can. So it
// is for the office's kinds, and for the study room's art kinds and cast.
func TestAFrameOfAPartWithoutItsKindsValuesIsTheCallersMistake(t *testing.T) {
	parts := reflect.TypeFor[world.Parts]()
	for _, th := range []struct {
		world  *world.World
		engine *Engine
	}{{officeWorld(), testEngine(t)}, {studyRoomWorld(t), studyRoomEngine(t)}} {
		for i := -1; i < parts.NumField(); i++ {
			w := *th.world
			v, name := reflect.ValueOf(&w.Figures).Elem(), "[figures]"
			if i >= 0 {
				v, name = reflect.ValueOf(&w.Parts).Elem().Field(i), "[parts."+strings.ToLower(parts.Field(i).Name)+"]"
			}
			for f := range v.NumField() {
				if _, ok := v.Type().Field(f).Tag.Lookup("kind"); ok {
					v.Field(f).SetZero()
				}
			}
			in := inputAt(168, 116)
			in.World, in.Theme = &w, w.Variants[0]
			if said := mistake(t, th.engine, in); !strings.Contains(said, "Input.World") || !strings.Contains(said, name) {
				t.Errorf("%s: a theme whose %s (%s) lacks its kind's values says %q; want it to name Input.World and the part",
					w.Pack.Theme(), name, v.FieldByName("Kind"), said)
			}
		}
	}
}

// The painter is handed the theme's parts and signals, the ones in the frame's
// input, which it draws the room from.
func TestThePainterIsHandedTheThemesParts(t *testing.T) {
	in := inputAt(168, 116)
	ctx, _, ok := testEngine(t).contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	if ctx.Parts != &in.World.Parts || ctx.Signals != &in.World.Signals {
		t.Errorf("the painter has parts %p and signals %p; want the theme's, %p and %p",
			ctx.Parts, ctx.Signals, &in.World.Parts, &in.World.Signals)
	}
}
