package outside

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/world"
)

// skyView is a sky with the office's sky's values, and no city.
func skyView() *world.View {
	s := officeView().CitySky.Sky
	return &world.View{Kind: "sky", Sky: &s}
}

// spriteWindow is a window framed by art, which the views do not read.
func spriteWindow() *world.Window {
	return &world.Window{Kind: "sprite", Sprite: &world.SpriteWindow{Sprite: "arch"}}
}

// cells is every color views show, window by window, row by row, with the
// cells that show none as black.
func cells(views []View) []pix.RGB {
	var out []pix.RGB
	for i := range views {
		v := &views[i]
		size := v.size()
		for dy := range size.H {
			for dx := range size.W {
				c, _ := v.At(dx, dy)
				out = append(out, c)
			}
		}
	}
	return out
}

// A sky shows today's sky, sun, moon and stars with no city before them: as
// the office's view does where its city stands nowhere, but with its stars
// down to the glass's foot, where the city's tallest plane would stand.
func TestASkyIsTheSkyWithNoCity(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	windows := func(view *world.View, at clock.Timing) []View {
		mo := momentIn(th, at, sky.Clear)
		return Views(&Input{Moment: &mo, Wall: wall, Theme: th, View: view, Light: officeLight(), Window: officeWindow()})
	}
	for _, h := range []int{8, 12, 19} {
		at := clock.Full.Timing(atHour(h))
		if !slices.Equal(cells(windows(skyView(), at)), cells(windows(officeView(), at))) {
			t.Errorf("at %d:00 a sky of the office's values shows other windows than the office's view with no city", h)
		}
	}
	// At night, stars shine where the city's tallest plane would stand.
	open, below := skyline.ClearRows(officeView(), wall.GlassH()), 0
	at := clock.Full.Timing(atHour(1))
	mine, office := windows(skyView(), at), windows(officeView(), at)
	for i := range mine {
		mine[i].Each(func(x, y, gy int, c pix.RGB) pix.RGB {
			theirs, _ := office[i].At(x-mine[i].Bay().X, y-wall.Rows().Start)
			switch {
			case gy < open && c != theirs:
				t.Fatalf("(%d, %d), above the city: %v, the office's view %v", x, y, c, theirs)
			case gy >= open && c != theirs:
				below++
			}
			return c
		})
	}
	if below == 0 {
		t.Error("no star shines below the rows the office's city leaves clear")
	}
}

// A window framed by art lays its own frame over the glass: its view is the
// whole glass box, with no mullion and no transom, and nothing on the frame's
// ring round it.
func TestAWindowFramedByArtShowsTheWholeGlassBox(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	mo := momentAt(th, atHour(12))
	views := Views(&Input{Moment: &mo, Wall: wall, Theme: th, View: officeView(), Light: officeLight(), Window: spriteWindow()})
	if len(views) == 0 {
		t.Fatal("no window")
	}
	for i := range views {
		v := &views[i]
		size, glass := v.size(), v.Glass()
		for dy := range size.H {
			for dx := range size.W {
				_, ok := v.At(dx, dy)
				p := layout.Point{X: v.Bay().X + dx, Y: wall.Rows().Start + dy}
				if in := glass.Contains(p); ok != in {
					t.Fatalf("window %d's (%d, %d) shows a view %t, in the glass box %t", i, dx, dy, ok, in)
				}
			}
		}
	}
	plain := Plain(wall, spriteWindow(), pix.RGB{R: 9})
	for _, c := range cells(plain) {
		if c != (pix.RGB{R: 9}) && c != (pix.RGB{}) {
			t.Fatalf("a plain view shows %v", c)
		}
	}
}
