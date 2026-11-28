package light

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/world"
)

const (
	// floorLampGain is the floor lamp's level at full dark, before the room's
	// own level.
	floorLampGain float32 = 0.55
	// deskLampMax is the desk lamp's pool at full dark, as a share of the lamp's
	// own level.
	deskLampMax float32 = 0.42
	// ScreenIdleMax is the standby screen's ceiling. At parity with deskLampMax
	// the lamp pool washes out the back-turned desk's east half, its lamp's side.
	ScreenIdleMax float32 = 0.55
	// monitorHaloIntensity is a monitor halo's level.
	monitorHaloIntensity float32 = 0.8
	// spillSill is the spill's strength at the sill, as a share of the sunlight.
	spillSill float32 = 0.32
)

// offset is a signed offset from a desk's point.
type offset struct{ dx, dy int }

// deskBulbs is where each facing's desk lamp bulb hangs from its desk's point,
// as the 1x art the pack draws there marks it.
type deskBulbs struct{ facingViewer, backTurned offset }

func newDeskBulbs(p *art.Pack) deskBulbs {
	v, b := p.BulbOffset(art.South), p.BulbOffset(art.North)
	return deskBulbs{facingViewer: offset{v.X, v.Y}, backTurned: offset{b.X, b.Y}}
}

// at is the bulb of a desk facing f.
func (b deskBulbs) at(f art.Facing) offset {
	if f == art.North {
		return b.backTurned
	}
	return b.facingViewer
}

// DeskLights is one home desk's lights.
type DeskLights struct {
	// Lamp is the lamp's light, which it throws whichever way the desk faces.
	Lamp Emitter
	// ScreenIdle is how strongly its standby screen glows; zero where the desk
	// shows the viewer the monitor's back.
	ScreenIdle float32
}

// Lights is every light in the room this frame.
type Lights struct {
	// FloorLamps is one emitter per Scene.Lamps, in order; empty without a lamp.
	FloorLamps []Emitter
	// Desks is index-parallel to Scene.HomeDesks.
	Desks []DeskLights
	// MonitorHalos hang over the lit screens, in the order they are told in.
	MonitorHalos []Emitter
	// Neon is the neon sign's halo on the wall around it, and NeonLevels the
	// sign's own light, which the painter colors its tube by.
	Neon       Emitter
	NeonLevels NeonLevels
	// Spills is the sun through each window, left to right; none while it is
	// down.
	Spills []Emitter
}

// Screen is a monitor that faces us, lit by the work of the agent who sits at it.
type Screen struct {
	// Desk is the index of its desk in Scene.HomeDesks.
	Desk int
	// Hue is the work's.
	Hue pix.RGB
}

// Inputs is what the lights depend on besides the layout and the moment.
type Inputs struct {
	// IndoorScale is the room's artificial-light level, which a vacant floor
	// turns down.
	IndoorScale float32
	Neon        NeonLevels
	// Beat is what the neon halo's breath steps on.
	Beat clock.Beat
	// Screens are the lit ones.
	Screens []Screen
	// Light is the theme's light, Sign its sign, whose halo the lights throw,
	// and Signals which of its live signals they show: the frame's theme's, for
	// reading only.
	Light   *world.Light
	Sign    *world.Sign
	Signals *world.Signals
}

// Of is the lights s shows under m. The terminal sets the frame's world text, so
// the board hangs and throws its light.
func Of(s *layout.Scene, m *sky.Moment, p *art.Pack, in *Inputs) Lights {
	darkness, indoor := m.Tones.Darkness, in.IndoorScale
	bulbs := newDeskBulbs(p)
	l := Lights{
		Desks:        make([]DeskLights, len(s.HomeDesks)),
		MonitorHalos: monitorHalos(s, in.Screens),
		NeonLevels:   in.Neon,
	}
	for _, base := range s.Lamps {
		l.FloorLamps = append(l.FloorLamps, Emitter{
			Kind:     FloorLamp,
			Light:    Halo{Center: base, Radius: FloorLampRadius, Share: 1},
			Strength: float32(darkness*floorLampGain) * indoor,
		})
	}
	for i, d := range s.HomeDesks {
		l.Desks[i] = deskLights(d.At, d.Facing, bulbs.at(d.Facing), darkness, indoor)
	}
	panel := s.BoardPanel()
	l.Neon = Emitter{
		Kind:     NeonGlow,
		Light:    Glow{At: layout.Point{X: panel.X, Y: panel.Y}, W: panel.W, H: panel.H, Reach: NeonHaloRadius},
		Strength: neonHaloStrength(in.Neon, in.Beat, darkness),
	}
	// Sunlight already carries the weather, so heavy cloud dims the spill with it.
	if m.Tones.Sunlight > 0 {
		top := s.WallBandH()
		for _, bay := range s.WindowBays() {
			l.Spills = append(l.Spills, Emitter{
				Kind:     WindowSpill,
				Light:    Spill{X: bay.X, W: bay.W, Top: top, Slant: m.Tones.SpillSlant},
				Strength: spillSill * m.Tones.Sunlight,
			})
		}
	}
	return l
}

// deskLights is the lights of a desk at desk facing f that hangs its lamp's
// bulb, scaled by darkness (1 - exterior, so weather counts and not just the
// hour) and by indoor, which is what a vacant floor switches off.
func deskLights(desk layout.Point, f art.Facing, bulb offset, darkness, indoor float32) DeskLights {
	center := layout.Point{X: desk.X + bulb.dx, Y: max(desk.Y+bulb.dy, 0)}
	return DeskLights{
		Lamp: Emitter{
			Kind:     DeskLamp,
			Light:    Halo{Center: center, Radius: DeskLampRadius, Share: deskLampMax},
			Strength: darkness * indoor,
		},
		ScreenIdle: ScreenIdle(f, darkness, indoor),
	}
}

// ScreenIdle is how strongly a desk's idle screen glows on standby, up to
// ScreenIdleMax: the dark and the room's own level both wake it, and only a desk
// that shows the viewer its screen shows it.
func ScreenIdle(f art.Facing, darkness, indoor float32) float32 {
	if f != art.North {
		return 0
	}
	return float32(ScreenIdleMax*darkness) * indoor
}

// monitorHalos is one halo over each of screens, its center on the row above its
// desk, at the middle of the room's screen glass; none over a desk s lacks. Art
// whose monitor rises past that row, as the bundled pack's does, stands over it.
func monitorHalos(s *layout.Scene, screens []Screen) []Emitter {
	room := s.Room()
	glassMiddle := (room.ScreenGlassColStart + room.ScreenGlassColEnd) / 2
	halos := make([]Emitter, 0, len(screens))
	for _, sc := range screens {
		if sc.Desk < 0 || sc.Desk >= len(s.HomeDesks) {
			continue
		}
		at := s.HomeDesks[sc.Desk].At
		halos = append(halos, Emitter{
			Kind:     MonitorHalo,
			Light:    Patch{Center: layout.Point{X: at.X + glassMiddle, Y: max(at.Y-1, 0)}},
			Strength: monitorHaloIntensity,
			Hue:      sc.Hue,
		})
	}
	return halos
}
