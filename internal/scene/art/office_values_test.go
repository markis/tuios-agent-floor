package art_test

import (
	"testing"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
)

// The office theme's parts hold the pack's own values: the keys the painter and
// the theme recolor by, the cooler's water, the door's art and the windows'
// transom.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	f := w.Parts.Furniture.Recolour
	if f.DeskBulbKey != art.DeskBulbKey || f.ClockFaceKey != art.ClockFaceKey {
		t.Errorf("the bulb and face keys are %q and %q, want %q and %q", f.DeskBulbKey, f.ClockFaceKey, art.DeskBulbKey, art.ClockFaceKey)
	}
	if f.CoolerWater != art.CoolerWater {
		t.Errorf("cooler_water is %v, want %v", f.CoolerWater, art.CoolerWater)
	}
	theKeysAreTodays(t, f)
	if d := w.Parts.Door; d.Kind != "elevator" || d.Elevator.Sprite != art.Door.Name() {
		t.Errorf("the door is %q drawn by %q, want an elevator drawn by %q", d.Kind, d.Elevator.Sprite, art.Door.Name())
	}
	if room := w.Pack.Room(); w.Parts.Window.Frame.TransomPct != room.TransomPct {
		t.Errorf("the window's transom is at %d%%, the pack's room's at %d%%", w.Parts.Window.Frame.TransomPct, room.TransomPct)
	}
}

// theKeysAreTodays checks the desk props' and the appliances' keys: each color
// of a variant lands on the key the furniture part names for it.
func theKeysAreTodays(t *testing.T, f *world.RecolourFurniture) {
	t.Helper()
	// Each color its own, so that the key each lands on names it.
	tint := func(i int) pix.RGB { return pix.RGB{R: uint8(i + 1), G: 7, B: 9} }

	th := theme.Theme{}
	th.Furniture.CoffeeCup, th.Furniture.CoffeeCupShadow, th.Furniture.Paper, th.Furniture.PaperShade = tint(0), tint(1), tint(2), tint(3)
	props := art.DeskPropOverrides(&th)
	for key, want := range map[rune]pix.RGB{f.CupKey: tint(0), f.CupShadeKey: tint(1), f.PaperKey: tint(2), f.PaperShadeKey: tint(3)} {
		if got, ok := props[key]; !ok || got.C != want {
			t.Errorf("the desk props draw %v in key %q, not %v", got.C, key, want)
		}
	}
	if len(props) != 4 {
		t.Errorf("the desk props recolor %d keys, the theme names 4", len(props))
	}

	a := theme.ApplianceColors{
		VendingBody: tint(0), VendingPanel: tint(1), VendingDrinks: [4]pix.RGB{tint(2), tint(3), tint(4), tint(5)},
		VendingTrim: tint(6), VendingDark: tint(7), PrinterBody: tint(8), PrinterTop: tint(9), PrinterGlass: tint(10),
		PrinterPaper: tint(11), PrinterTray: tint(12),
	}
	k := f.ApplianceKeys
	keys := map[rune]pix.RGB{
		k.VendingBody: a.VendingBody, k.VendingPanel: a.VendingPanel, k.VendingTrim: a.VendingTrim, k.VendingDark: a.VendingDark,
		k.PrinterBody: a.PrinterBody, k.PrinterTop: a.PrinterTop, k.PrinterGlass: a.PrinterGlass, k.PrinterPaper: a.PrinterPaper,
		k.PrinterTray: a.PrinterTray,
	}
	for i, d := range k.VendingDrinks {
		keys[d] = a.VendingDrinks[i]
	}
	appliances := art.ApplianceOverrides(&a)
	if len(keys) != len(appliances) {
		t.Errorf("the theme names %d appliance keys, the pack recolors %d", len(keys), len(appliances))
	}
	for key, want := range keys {
		if got, ok := appliances[key]; !ok || got.C != want {
			t.Errorf("the appliances draw %v in key %q, not %v", got.C, key, want)
		}
	}
}
