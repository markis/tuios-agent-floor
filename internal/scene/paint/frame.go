// Package paint is the classic painter: one frame of the office into an RGB
// buffer, a pixel to the layout unit. It only paints: where things stand, what
// the sky does and how bright each light is are given.
package paint

import (
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Context is what one frame shows.
type Context struct {
	Scene *layout.Scene
	Pack  *art.Pack
	Theme *theme.Theme
	// Parts are the theme's parts the room is drawn from, and Signals which of
	// the theme's live signals it shows: the frame's theme's
	// (scene.Input.World), for reading only.
	Parts   *world.Parts
	Signals *world.Signals
	// Moment is the sky outside, and the tones it casts on the room.
	Moment sky.Moment
	// Lights are the room's lights under Moment.
	Lights light.Lights
	// Outside is what each window shows, in WindowBays order; nil shows the glass
	// flat in the sky's zenith color.
	Outside []outside.View
	// Timing is the instant the wall clock tells, and the beat every ambient
	// loop steps on.
	Timing clock.Timing
	// Agents are the floor's, for reading only; nil for nobody. Figures are where
	// they are drawn, in id order, and Desks what each desk of Scene shows of
	// them, by its index. Looks holds their frames in their own colors.
	Agents  *agent.Scene
	Figures []figure.Placement
	Desks   []figure.DeskProps
	Looks   *figure.Cache
	// Busy is by waypoint index whether someone rests at that waypoint this frame:
	// an appliance there plays its busy loop. Nil for none.
	Busy []bool
	// Door is the elevator door's frame: 0 shut, 1 half, 2 open.
	Door int
}

// Frame paints ctx into buf, a buffer the size of the scene's canvas: all of it,
// whatever it held before. It returns the figures it drew, in the order it drew
// them.
func Frame(ctx *Context, buf *pix.Buffer) []figure.Placement {
	s, th, tones := ctx.Scene, ctx.Theme, &ctx.Moment.Tones
	lit := &ctx.Parts.Light
	w := wallOf(s, &ctx.Parts.Window, ctx.Pack)
	paintGroundAndWalls(buf, w, tones, th, ctx.Parts, ctx.Pack)
	paintWindows(buf, w, ctx.Outside, tones, th)
	for _, spill := range ctx.Lights.Spills {
		paintLight(buf, lit, spill, th.Lighting.SunSpill)
	}

	// An empty ground reads dark because its lamps go out, not because the ground
	// takes a second darkening of its own.
	paintGroundWash(buf, w.bandH, s.BufH, tones.GroundWash)
	for _, lamp := range ctx.Lights.FloorLamps {
		paintLight(buf, lit, lamp, th.Lighting.FloorLampHalo)
	}

	fixtures := s.Fixtures()
	backdrop, queue := queueFixtures(fixtures)
	for i := range backdrop {
		if f := &backdrop[i]; sparedTheWash(f.Kind, ctx.Parts) {
			paintFixture(ctx, buf, f)
		}
	}
	// The rest overwrite the floor, so the overlays above cannot reach them, and
	// they paint before the foreground's snapshot, so its wash cannot either.
	// Hence their own, which also keeps the lamp's halo out of it.
	before := buf.Clone()
	for i := range backdrop {
		if f := &backdrop[i]; !sparedTheWash(f.Kind, ctx.Parts) {
			paintFixture(ctx, buf, f)
		}
	}
	washSince(buf, before, tones.ObjectWash)

	var contacts []layout.Bounds
	for i := range fixtures {
		if f := &fixtures[i]; f.HasContact {
			contacts = append(contacts, f.Contact)
		}
	}
	paintShadows(buf, lit, light.ContactShadows(lit, contacts), light.ShadowStrength(lit, tones.Darkness), th.Office.Shadow)

	paintMonitorHalos(buf, lit, th, ctx.Lights.MonitorHalos)

	// In the reference's order: fixtures, figures, the rooms' walls. Of a row's
	// ties, the layer decides which paints on top, and the queue only among one
	// layer's.
	queue = append(queue, queueFigures(ctx)...)
	queue = append(queue, queueRoomWalls(s, th, ctx.Parts.Glass.SeeThrough)...)
	sortDrawables(queue)
	// What differs from here is exactly what the foreground painted. After the
	// shadows and the halos, which already carry the hour: folding them in would
	// apply it twice.
	before = buf.Clone()
	var drawn []figure.Placement
	for _, d := range queue {
		if d.placed == nil {
			d.paint(ctx, buf)
		} else if paintFigure(ctx, buf, d.placed) {
			drawn = append(drawn, *d.placed)
		}
	}
	// The floor's wash, over the foreground: the overlays above ran before any of
	// it existed, so nothing painted carries the hour yet.
	washSince(buf, before, tones.ObjectWash)

	// Late, so the light lands on the shelf and the clock instead of behind them;
	// after the wash, since the sign's light isn't dimmed with the room it falls
	// on. Only a neon throws one.
	if n := ctx.Parts.Sign.Neon; n != nil {
		paintLight(buf, lit, ctx.Lights.Neon, neonLookOf(ctx.Lights.NeonLevels, th, n).halo)
	}
	return drawn
}

// washSince lays wash over every pixel of buf that differs from since, a
// snapshot of it.
func washSince(buf, since *pix.Buffer, wash [2]sky.Wash) {
	var l *lut
	old := since.Pix()
	for i, c := range buf.Pix() {
		if c == old[i] {
			continue
		}
		if l == nil {
			l = tabulate(func(c pix.RGB) pix.RGB { return washObject(c, wash) })
		}
		buf.Pix()[i] = l.of(c)
	}
}

// washObject is c under both of the hour's terms, in order.
func washObject(c pix.RGB, wash [2]sky.Wash) pix.RGB {
	for _, w := range wash {
		if w.Strength > 0 {
			c = pix.Blend(c, w.Tint, w.Strength)
		}
	}
	return c
}

// lut is a pixel transform tabulated over the grays: the same as calling it per
// pixel, for one whose every output channel reads only its own input channel,
// as any blend of a constant tint does.
type lut struct{ r, g, b [256]uint8 }

func tabulate(f func(pix.RGB) pix.RGB) *lut {
	l := new(lut)
	for i := range l.r {
		v := uint8(i)
		c := f(pix.RGB{R: v, G: v, B: v})
		l.r[i], l.g[i], l.b[i] = c.R, c.G, c.B
	}
	return l
}

func (l *lut) of(c pix.RGB) pix.RGB { return pix.RGB{R: l.r[c.R], G: l.g[c.G], B: l.b[c.B]} }
