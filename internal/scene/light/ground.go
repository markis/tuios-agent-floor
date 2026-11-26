package light

import (
	"slices"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
)

const (
	// noonShadow is a shadow's strength at noon, where a solid's shadow is
	// crispest.
	noonShadow float32 = 0.5
	// nightShadowLoss is how much of noonShadow night takes away: the lamps'
	// shadows are softer.
	nightShadowLoss float32 = 0.3

	// contactReach is how far a contact shadow reaches past each side of its
	// solid, in logical units.
	contactReach = 1
	// contactFlatten is how much flatter than wide a contact shadow lies on the
	// floor.
	contactFlatten = 3
	// contactHalfHMin and Max bound how deep a contact shadow reaches either side
	// of its base, in rows: at least enough to read as a pool rather than a
	// stroke under a narrow solid.
	contactHalfHMin, contactHalfHMax = 2, 3
)

// contact is the shadow a solid casts where it meets the floor: centered under
// the solid's middle on the row under its south edge, so the solid hides its
// north half and the south half falls toward the viewer, away from the windows'
// light. An odd-width solid's middle falls mid-column, so its center and
// half-width are kept doubled.
type contact struct {
	cx2, cy, halfW2, halfH int
}

// contactUnder is the contact of a fixture's ground strip: its columns, on the
// row the solid meets the floor.
func contactUnder(strip layout.Bounds) contact {
	halfW2 := strip.W + 2*contactReach
	return contact{
		cx2:    2*strip.X + strip.W,
		cy:     strip.Y,
		halfW2: halfW2,
		halfH:  min(max(halfW2/2/contactFlatten, contactHalfHMin), contactHalfHMax),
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

// ContactShadows is the depth of the floor's contact shadows at each pixel, 0 to
// 1, one cell to a pixel from the buffer's origin: each of contacts (a
// Fixture.Contact strip) casts an ellipse, full at its center and none past its
// rim, and where two overlap the cell takes the deeper, never the two compounding.
// The grid reaches as far east and south as a shadow does and holds 0 past that,
// so Get is false past its edge: read that as no shadow.
//
// The painter scales a pixel's depth by ShadowStrength(darkness) and darkens the
// floor under it by that, toward the theme's shadow color (the pixel painter
// blends at depth*strength through the dither's Stepped) or down the ground's
// ramp (depth*strength*6 stops through Nearest). A shadow is the ground it falls
// on, darker, never a color of its own.
func ContactShadows(contacts []layout.Bounds) *pix.Grid[float32] {
	cs := make([]contact, len(contacts))
	w, h := 0, 0
	for i, b := range contacts {
		cs[i] = contactUnder(b)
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

// ShadowCache is one floor's ContactShadows, kept across frames: the contacts
// change only with the layout, so the grid is rebuilt only when they do.
type ShadowCache struct {
	key  []layout.Bounds
	grid *pix.Grid[float32]
}

// Shadows is the ContactShadows of contacts, rebuilt only when they changed.
func (c *ShadowCache) Shadows(contacts []layout.Bounds) *pix.Grid[float32] {
	if c.grid == nil || !slices.Equal(c.key, contacts) {
		c.grid = ContactShadows(contacts)
		c.key = slices.Clone(contacts)
	}
	return c.grid
}

// ShadowStrength is a shadow's strength under darkness (0 at noon, 1 at night).
func ShadowStrength(darkness float32) float32 { return noonShadow - float32(nightShadowLoss*darkness) }
