package paint

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
)

// partEdit is one change to a theme's parts, made on a copy of the part it
// changes, and what a scene must hold for the change to show.
type partEdit struct {
	name  string
	edit  func(p *world.Parts)
	shows func(s *layout.Scene) bool
}

// holds reports whether s holds a fixture of the catalog entry named, or of kind.
func holds(named string, kind layout.FixtureKind) func(s *layout.Scene) bool {
	return func(s *layout.Scene) bool {
		return slices.ContainsFunc(s.Fixtures(), func(f layout.Fixture) bool {
			return (named != "" && f.Furniture == named) || (named == "" && f.Kind == kind)
		})
	}
}

// holdsTrait reports whether s holds a fixture whose catalog entry has trait.
func holdsTrait(trait art.Trait) func(s *layout.Scene) bool {
	return func(s *layout.Scene) bool {
		return slices.ContainsFunc(s.Fixtures(), func(f layout.Fixture) bool {
			e, ok := s.Pack().Furniture(f.Furniture)
			return ok && e.Has(trait)
		})
	}
}

func anyScene(*layout.Scene) bool { return true }

// walled reports whether s has room walls, whose glass shows.
func walled(s *layout.Scene) bool { return len(s.WallPieces) > 0 }

// glassEdit is an edit of a copy of the glass part.
func glassEdit(edit func(g *world.SeeThrough)) func(p *world.Parts) {
	return func(p *world.Parts) {
		g := *p.Glass.SeeThrough
		edit(&g)
		p.Glass.SeeThrough = &g
	}
}

// furnitureEdit is an edit of a copy of the furniture part.
func furnitureEdit(edit func(f *world.RecolourFurniture)) func(p *world.Parts) {
	return func(p *world.Parts) {
		f := *p.Furniture.Recolour
		edit(&f)
		p.Furniture.Recolour = &f
	}
}

// Every part the room is drawn from is the theme's: a theme that changes one
// value of one part draws another frame, in an office that shows that part.
func TestThePainterDrawsTheRoomFromTheThemesParts(t *testing.T) {
	scenes := offices(t)
	for _, c := range []partEdit{
		{"the carpet's speckle", func(p *world.Parts) {
			p.Floor.Speckle = &world.Speckle{Period: 5, Mix: [4]int{3, 5, 7, 11}, LightCodes: []int{0}, DarkCodes: []int{1, 2}}
		}, anyScene},
		{"the carpet's tint", func(p *world.Parts) {
			v := *p.View.CitySky
			v.GroundTintShare = 0.9
			p.View.CitySky = &v
		}, anyScene},
		{"the windows' transom", func(p *world.Parts) { p.Window.Frame = &world.Frame{TransomPct: 40} }, anyScene},
		{"the neon's tube", func(p *world.Parts) {
			n := *p.Sign.Neon
			n.TubeWhiten, n.InteriorTint, n.White = 0.9, 0.5, pix.RGB{R: 255, G: 200}
			p.Sign.Neon = &n
		}, holds("", layout.FixtureNeonSign)},
		{"the door's art", func(p *world.Parts) { p.Door.Elevator = &world.Elevator{Sprite: art.Pantry.Name()} }, holds("", layout.FixtureDoor)},
		{"the clock's dial", func(p *world.Parts) {
			d := *p.Clock.Dial
			d.Rows = []string{"RRRRRRR", "RFFFFFR", "RFFFFFR", "RFFFFFR", "RFFFFFR", "RFFFFFR", "RRRRRRR"}
			p.Clock.Dial = &d
		}, holds("", layout.FixtureClock)},
		{"the clock's hands", func(p *world.Parts) {
			d := *p.Clock.Dial
			d.HourReach, d.MinuteReach, d.DiagonalMinuteReach = 3, 3, 3
			p.Clock.Dial = &d
		}, holds("", layout.FixtureClock)},
		{"the glass's rim", glassEdit(func(g *world.SeeThrough) { g.RimLift = [3]uint8{} }), walled},
		{"the glass's glint", glassEdit(func(g *world.SeeThrough) { g.GlintAt, g.GlintGap = 1, 3 }), walled},
		{"the glass's posts", glassEdit(func(g *world.SeeThrough) { g.PostLift = [3]uint8{90, 0, 0} }), walled},
		{"the glass's stride", glassEdit(func(g *world.SeeThrough) { g.MullionStride = 3 }), walled},
		{"the glass's panes", glassEdit(func(g *world.SeeThrough) { g.PaneLift = 6 }), walled},
		{"the bin", furnitureEdit(func(f *world.RecolourFurniture) {
			f.BinOuter, f.BinRim, f.BagLiner, f.BagFill = pix.RGB{R: 255}, pix.RGB{G: 255}, pix.RGB{B: 255}, pix.RGB{R: 1}
		}), holds("trash_bin", 0)},
		{"the meeting chairs' fabric", furnitureEdit(func(f *world.RecolourFurniture) {
			f.MeetingFabric, f.MeetingFabricLit = pix.RGB{R: 255}, pix.RGB{G: 255}
		}), holds("meeting_chair", 0)},
		{"the cooler's water", furnitureEdit(func(f *world.RecolourFurniture) { f.CoolerWater = pix.RGB{R: 255} }), holds("water_cooler", 0)},
		{"the runner's stride", furnitureEdit(func(f *world.RecolourFurniture) { f.RunnerLatticeStride = 3 }), holds("runner", 0)},
		{"the appliances' keys", furnitureEdit(func(f *world.RecolourFurniture) {
			k := &f.ApplianceKeys
			k.VendingBody, k.VendingPanel, k.PrinterBody, k.PrinterTop = k.VendingPanel, k.VendingBody, k.PrinterTop, k.PrinterBody
		}), holdsTrait(art.TraitBusy)},
		{"the steam's timing", furnitureEdit(func(f *world.RecolourFurniture) {
			f.SteamCycleMS, f.SteamPuffs, f.SteamRowMS = 700, 1, 50
		}), holdsTrait(art.TraitSteam)},
	} {
		i := slices.IndexFunc(scenes, c.shows)
		if i < 0 {
			t.Errorf("%s: no office of the tests shows it", c.name)
			continue
		}
		s, th := scenes[i], normal()
		office := emptyOffice(t, s, th, atHour(21), sky.Clear)
		parts := *office.Parts
		c.edit(&parts)
		theirs := *office
		theirs.Parts = &parts
		if differ(painted(office), painted(&theirs)) == 0 {
			t.Errorf("%s: a theme that changes it draws the office's frame", c.name)
		}
	}
}

// The desk's props and its lit screen are the theme's furniture part's: the
// keys the props are recolored in, and how the screen glows.
func TestADesksPropsAndScreenAreTheThemesFurniture(t *testing.T) {
	at := layout.Point{X: 40, Y: 40}
	for _, c := range []struct {
		name string
		edit func(f *world.RecolourFurniture)
	}{
		{"the papers' keys", func(f *world.RecolourFurniture) { f.PaperKey, f.PaperShadeKey = f.PaperShadeKey, f.PaperKey }},
		{"the cup's keys", func(f *world.RecolourFurniture) { f.CupKey, f.CupShadeKey = f.CupShadeKey, f.CupKey }},
		{"the casing's tint", func(f *world.RecolourFurniture) { f.ScreenCasingTint = 1 }},
		{"the glass's lift", func(f *world.RecolourFurniture) { f.ScreenUpperLift, f.ScanlineLift = 0, 0 }},
	} {
		ctx, desk := deskShowing(t, at, art.North, 3, nil, true)
		ctx = withCup(ctx, 10*time.Second)
		mine := pix.NewBuffer(120, 80, blank)
		paintFixture(ctx, mine, desk)
		theirs := *ctx
		parts := *ctx.Parts
		furnitureEdit(c.edit)(&parts)
		theirs.Parts = &parts
		buf := pix.NewBuffer(120, 80, blank)
		paintFixture(&theirs, buf, desk)
		if differ(mine, buf) == 0 {
			t.Errorf("%s: a theme that changes it draws the office's desk", c.name)
		}
	}
}

// differ is how many pixels a and b, of one size, differ in.
func differ(a, b *pix.Buffer) int {
	n := 0
	for i, c := range a.Pix() {
		if b.Pix()[i] != c {
			n++
		}
	}
	return n
}
