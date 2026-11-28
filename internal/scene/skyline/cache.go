package skyline

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
)

// Input is what a strip is drawn from: the pack's city across a run RunW wide
// behind a glass GlassH tall, seen from Altitude, in the colors of Tones under
// Theme. Tones and Theme are never nil.
type Input struct {
	Pack         *art.Pack
	RunW, GlassH int
	Altitude     float32
	Tones        *sky.Tones
	Theme        *theme.Theme
	// View is the theme's view through the windows, whose city this is: the
	// frame's theme's, for reading only.
	View *world.View
}

// plan is what the city's layout depends on.
type plan struct {
	pack         *art.Pack
	runW, glassH int
	altitude     float32
}

// paint is what a drawn strip depends on beyond its plan: the theme, each plane's
// colors and how many places of its lit order burn.
type paint struct {
	theme  *theme.Theme
	colors [len(Planes)]planeColors
	burn   [len(Planes)]int
}

// Cache keeps the city between frames: its stands for one size, altitude and
// pack, and the strip drawn from them while its colors and its burning windows
// hold. The zero value is ready.
type Cache struct {
	plan    plan
	planned bool
	stands  []Stand
	paint   paint
	strip   *Strip
}

// Strip is the city in, laid out anew only when its size, altitude or pack
// changes, and drawn anew only when that or its theme, a plane's colors or a
// plane's lit share does.
func (c *Cache) Strip(in *Input) *Strip {
	if p := (plan{in.Pack, in.RunW, in.GlassH, in.Altitude}); !c.planned || c.plan != p {
		c.plan, c.planned = p, true
		c.stands = Stands(in.Pack, in.RunW, in.GlassH, in.Altitude)
		c.strip = nil
	}
	l := lookOf(in.Tones, in.Theme)
	p := paint{theme: in.Theme, colors: l.colors}
	for _, pl := range Planes {
		p.burn[pl] = litThreshold(pl, l.darkness)
	}
	if c.strip == nil || c.paint != p {
		c.paint = p
		c.strip = draw(in.Pack, c.stands, in.RunW, in.GlassH, &l)
	}
	return c.strip
}
