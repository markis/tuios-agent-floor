package art

import (
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
)

// Pack keys the painter and the theme recolor by.
const (
	// DeskBulbKey is a desk lamp's bulb, which glows of its own at any hour.
	DeskBulbKey = '9'
	// ClockFaceKey is the wall clock's face, inside its rim.
	ClockFaceKey = 'ц'

	// the keys the desk props draw their cup's body and shadow, and the token
	// tower and its sheet their paper, in.
	cupKey        = 'V'
	cupShadeKey   = '%'
	paperKey      = '¤'
	paperShadeKey = '!'
)

// CoolerWater is the cooler bottle's fill: theme-independent, so every theme's
// tank_water_line glug bubble must stay distinguishable from it.
var CoolerWater = pix.RGB{R: 100, G: 180, B: 230}

func themed(c pix.RGB) Pixel { return Pixel{C: c, Opaque: true} }

// DeskPropOverrides are the pack keys the desk props take from the theme.
func DeskPropOverrides(t *theme.Theme) map[rune]Pixel {
	f := &t.Furniture
	return map[rune]Pixel{
		cupKey:        themed(f.CoffeeCup),
		cupShadeKey:   themed(f.CoffeeCupShadow),
		paperKey:      themed(f.Paper),
		paperShadeKey: themed(f.PaperShade),
	}
}

// FixtureOverrides are the pack keys the fixtures are drawn in, each with the
// theme color it takes.
func FixtureOverrides(t *theme.Theme) map[rune]Pixel {
	f, o := &t.Furniture, &t.Office
	c := t.Appliance.Coats
	return map[rune]Pixel{
		'Д':          themed(f.TankWater),
		'З':          themed(f.TankWaterLine),
		'И':          themed(f.TankFish),
		'Л':          themed(f.TankFishAlt),
		'Ь':          themed(f.TankPlant),
		'ж':          themed(o.RoomWallTrimDark),
		'б':          themed(o.BuildingLight),
		'ы':          themed(f.Magazine),
		'э':          themed(f.MagazineTrim),
		'ч':          themed(c[0]),
		'ш':          themed(c[1]),
		'щ':          themed(c[2]),
		'ф':          themed(o.ClockRim),
		ClockFaceKey: themed(o.ClockFace),
		'з':          themed(o.ClockHand),
		'χ':          themed(CoolerWater),
	}
}

// ApplianceOverrides are the pack keys a corridor appliance's art is drawn in,
// each with the appliance color it takes: the art owns
// the form, the theme the palette. The pack's ramps of these keys are the
// shading, re-derived by the recolor.
func ApplianceOverrides(a *theme.ApplianceColors) map[rune]Pixel {
	d := a.VendingDrinks
	return map[rune]Pixel{
		'Б': themed(a.VendingBody),
		'П': themed(a.VendingPanel),
		'Ч': themed(d[0]),
		'Ш': themed(d[1]),
		'Щ': themed(d[2]),
		'Э': themed(d[3]),
		'Ф': themed(a.VendingTrim),
		'Ы': themed(a.VendingDark),
		'Ю': themed(a.PrinterBody),
		'Я': themed(a.PrinterTop),
		'Ё': themed(a.PrinterGlass),
		'Й': themed(a.PrinterPaper),
		'Ц': themed(a.PrinterTray),
	}
}

// Facing is the way a seat's occupant looks.
type Facing int

// The four ways a seat faces.
const (
	North Facing = iota
	South
	East
	West
)

// deskBezelRaise is how far the monitor bezel stands proud of the desk back,
// above the desk's own row.
const deskBezelRaise = 1

// desk is which desk art a seat faces: only a back-turned seat needs its own,
// since its occupant y-sorts in front and covers the screen.
type desk int

const (
	deskSouth desk = iota // for a seat facing south, east or west
	deskNorth             // for a seat facing north
)

func deskFor(f Facing) desk {
	if f == North {
		return deskNorth
	}
	return deskSouth
}

func (d desk) piece() Piece {
	if d == deskNorth {
		return DeskNorth
	}
	return Desk
}

// bulbCell is the cell, from s's top-left, that the middle of its first
// frame's DeskBulbKey pixels lies in; false for art that draws no bulb.
func bulbCell(s *Sprite) (point, bool) {
	bulb, has := s.palette.IndexOf(DeskBulbKey)
	if !has {
		return point{}, false
	}
	f := s.indexed[0]
	n, sx, sy := 0, 0, 0
	for i, k := range f.idx {
		if int(k) == bulb {
			n++
			sx += i % f.w
			sy += i / f.w
		}
	}
	if n == 0 {
		return point{}, false
	}
	// a pixel's middle, sum/n + 1/2, floored to its cell
	return point{x: (2*sx + n) / (2 * n), y: (2*sy + n) / (2 * n)}, true
}

// drawsFace reports whether dial draws its face (ClockFaceKey) along its middle
// row.
func drawsFace(dial *Sprite) bool {
	face, ok := dial.palette.IndexOf(ClockFaceKey)
	if !ok {
		return false
	}
	f := dial.indexed[0]
	for _, k := range f.idx[f.h/2*f.w : (f.h/2+1)*f.w] {
		if int(k) == face {
			return true
		}
	}
	return false
}
