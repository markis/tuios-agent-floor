package light

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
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
	// reading only, and none of them nil.
	Light   *world.Light
	Sign    *world.Sign
	Signals *world.Signals
}

// Of is the lights s shows under m, in in's theme's light and sign. The terminal
// sets the frame's world text, so the board hangs and throws its light.
//
// Two of the theme's live signals are gated here. Without Halo, no lit screen
// throws a halo. Without IdleDim, no screen glows on standby, and the lamps
// ignore the room's level, so a vacant floor never dims.
func Of(s *layout.Scene, m *sky.Moment, p *art.Pack, in *Inputs) Lights {
	fall, darkness, indoor := in.Light.Falloff, m.Tones.Darkness, in.IndoorScale
	if !in.Signals.IdleDim {
		indoor = 1
	}
	bulbs := newDeskBulbs(p)
	l := Lights{
		Desks:      make([]DeskLights, len(s.HomeDesks)),
		NeonLevels: in.Neon,
	}
	if in.Signals.Halo {
		l.MonitorHalos = monitorHalos(s, fall, in.Screens)
	}
	for _, base := range s.Lamps {
		l.FloorLamps = append(l.FloorLamps, Emitter{
			Kind:     FloorLamp,
			Light:    Halo{Center: base, Radius: fall.FloorLampRadius, Share: 1},
			Strength: float32(darkness*fall.FloorLampGain) * indoor,
		})
	}
	for i, d := range s.HomeDesks {
		l.Desks[i] = deskLights(in.Light, d.At, d.Facing, bulbs.at(d.Facing), darkness, indoor)
		if !in.Signals.IdleDim {
			l.Desks[i].ScreenIdle = 0
		}
	}
	// Only a neon throws a halo: a sign of art has no tube.
	if panel, neon := s.BoardPanel(), in.Sign.Neon; neon != nil {
		l.Neon = Emitter{
			Kind:     NeonGlow,
			Light:    Glow{At: layout.Point{X: panel.X, Y: panel.Y}, W: panel.W, H: panel.H, Reach: neon.HaloRadius},
			Strength: neonHaloStrength(neon, in.Neon, in.Beat, darkness),
		}
	}
	// Sunlight already carries the weather, so heavy cloud dims the spill with it.
	if m.Tones.Sunlight > 0 {
		top := s.WallBandH()
		for _, bay := range s.WindowBays() {
			l.Spills = append(l.Spills, Emitter{
				Kind: WindowSpill,
				Light: Spill{
					X: bay.X, W: bay.W, Top: top, Slant: m.Tones.SpillSlant, Depth: fall.SpillDepth, Widen: fall.SpillMaxWiden,
				},
				Strength: fall.SpillSill * m.Tones.Sunlight,
			})
		}
	}
	return l
}

// deskLights is the lights, in lit, of a desk at desk facing f that hangs its
// lamp's bulb, scaled by darkness (1 - exterior, so weather counts and not just
// the hour) and by indoor, which is what a vacant floor switches off.
func deskLights(lit *world.Light, desk layout.Point, f art.Facing, bulb offset, darkness, indoor float32) DeskLights {
	center := layout.Point{X: desk.X + bulb.dx, Y: max(desk.Y+bulb.dy, 0)}
	fall := lit.Falloff
	return DeskLights{
		Lamp: Emitter{
			Kind:     DeskLamp,
			Light:    Halo{Center: center, Radius: fall.DeskLampRadius, Share: fall.DeskLampMax},
			Strength: darkness * indoor,
		},
		ScreenIdle: ScreenIdle(lit, f, darkness, indoor),
	}
}

// ScreenIdle is how strongly a desk's idle screen glows on standby, up to lit's
// ceiling: the dark and the room's own level both wake it, and only a desk that
// shows the viewer its screen shows it. A ceiling no higher than the desk lamp's
// pool lets the pool wash out the back-turned desk's east half, its lamp's side.
func ScreenIdle(lit *world.Light, f art.Facing, darkness, indoor float32) float32 {
	if f != art.North {
		return 0
	}
	return float32(lit.Falloff.ScreenIdleMax*darkness) * indoor
}

// monitorHalos is one halo of fall's over each of screens, its center on the row
// above its desk, at the middle of the room's screen glass; none over a desk s
// lacks. Art whose monitor rises past that row, as the bundled pack's does,
// stands over it.
func monitorHalos(s *layout.Scene, fall *world.Falloff, screens []Screen) []Emitter {
	room := s.Room()
	glassMiddle := (room.ScreenGlassColStart + room.ScreenGlassColEnd) / 2
	halos := make([]Emitter, 0, len(screens))
	for _, sc := range screens {
		if sc.Desk < 0 || sc.Desk >= len(s.HomeDesks) {
			continue
		}
		at := s.HomeDesks[sc.Desk].At
		halos = append(halos, Emitter{
			Kind: MonitorHalo,
			Light: Patch{
				Center: layout.Point{X: at.X + glassMiddle, Y: max(at.Y-1, 0)},
				W:      fall.MonitorHaloW, H: fall.MonitorHaloH, Share: fall.MonitorHaloShare,
			},
			Strength: fall.MonitorHaloIntensity,
			Hue:      sc.Hue,
		})
	}
	return halos
}
