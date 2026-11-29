package light

import (
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// contact is the shadow a solid casts where it meets the floor: centered under
// the solid's middle on the row under its south edge, so the solid hides its
// north half and the south half falls toward the viewer, away from the windows'
// light. An odd-width solid's middle falls mid-column, so its center and
// half-width are kept doubled.
type contact struct {
	cx2, cy, halfW2, halfH int
}

// contactUnder is the contact of a fixture's ground strip in fall: its columns,
// reaching ContactReach past each side, on the row the solid meets the floor,
// ContactFlatten times flatter than wide, and between ContactHalfHMin and
// ContactHalfHMax rows deep either side of it, at least enough to read as a pool
// rather than a stroke under a narrow solid.
func contactUnder(fall *world.Falloff, strip layout.Bounds) contact {
	halfW2 := strip.W + 2*fall.ContactReach
	return contact{
		cx2:    2*strip.X + strip.W,
		cy:     strip.Y,
		halfW2: halfW2,
		halfH:  min(max(halfW2/2/fall.ContactFlatten, fall.ContactHalfHMin), fall.ContactHalfHMax),
	}
}

// falloff is how much of it lands at (x, y): full at its center, none past its
// rim. A pool most at its center and fading to nothing at its rim, stepped into
// its painter's tones, reads as rings and not a stamped oval.
func (c contact) falloff(x, y float32) (float32, bool) {
	nx := (2*x - float32(c.cx2)) / float32(c.halfW2)
	ny := (y - float32(c.cy)) / float32(c.halfH)
	r2 := float32(nx*nx) + float32(ny*ny)
	if r2 > 1 {
		return 0, false
	}
	return 1 - r2, true
}

// reach is the cells it can reach, from the first column and row x0 and y0 to
// those before x1 and y1.
type reach struct{ x0, y0, x1, y1 int }

func (c contact) reach() reach {
	return reach{
		x0: max(c.cx2-c.halfW2, 0) / 2,
		y0: max(c.cy-c.halfH, 0),
		x1: (c.cx2 + c.halfW2 + 1) / 2,
		y1: c.cy + c.halfH,
	}
}

// ContactShadows is the depth of the floor's contact shadows in lit at each
// pixel, 0 to 1, one cell to a pixel from the buffer's origin: each of contacts
// (a Fixture.Contact strip) casts an ellipse, full at its center and none past
// its rim, and where two overlap the cell takes the deeper, never the two
// compounding. The grid reaches as far east and south as a shadow does and holds
// 0 past that, so Get is false past its edge: read that as no shadow.
//
// The painter scales a pixel's depth by ShadowStrength(lit, darkness) and darkens
// the floor under it by that, toward the theme's shadow color (the pixel painter
// blends at depth*strength through the dither's Stepped) or down the ground's
// ramp (depth*strength*6 stops through Nearest). A shadow is the ground it falls
// on, darker, never a color of its own.
func ContactShadows(lit *world.Light, contacts []layout.Bounds) *pix.Grid[float32] {
	cs := make([]contact, len(contacts))
	w, h := 0, 0
	for i, b := range contacts {
		cs[i] = contactUnder(lit.Falloff, b)
		r := cs[i].reach()
		w, h = max(w, r.x1), max(h, r.y1)
	}
	grid := pix.NewGrid[float32](w, h, 0)
	for _, c := range cs {
		r := c.reach()
		for y := r.y0; y < r.y1; y++ {
			for x := r.x0; x < r.x1; x++ {
				if f, ok := c.falloff(float32(x)+0.5, float32(y)+0.5); ok {
					if cur, _ := grid.Get(x, y); f > cur {
						grid.Set(x, y, f)
					}
				}
			}
		}
	}
	return grid
}

// ShadowStrength is a shadow's strength in lit under darkness (0 at noon, 1 at
// night): crispest at noon, and night takes some of it away, since the lamps'
// shadows are softer.
func ShadowStrength(lit *world.Light, darkness float32) float32 {
	fall := lit.Falloff
	return fall.NoonShadow - float32(fall.NightShadowLoss*darkness)
}
