package figure

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world"
)

// Input is everything the figures of one floor and their desks are drawn from,
// for reading only.
type Input struct {
	Scene *layout.Scene
	Pack  *art.Pack
	Theme *theme.Theme
	// Figures are how the theme draws the agents, and Signals which of its live
	// signals the figures and their desks show: the frame's theme's, for reading
	// only.
	Figures *world.Figures
	Signals *world.Signals
	// Agents are the floor's own, as floor.Project gives them.
	Agents *agent.Scene
	Now    time.Time
	Beat   clock.Beat
	// Motion is the tier Beat is of. A falling sheet goes by it and by Now: it keeps
	// real time, where it takes any.
	Motion clock.Motion
	// Poses say where each agent is: seated at its desk, resting at a waypoint or a
	// spot, or walking on a segment. Nil, everyone is at their desk and leavers are not drawn; set, an agent it
	// lacks is not drawn.
	Poses map[agent.ID]walk.Pose
	// Coffee is each agent's cup; nil, nobody has one.
	Coffee *Coffee
	// Cast is the index each agent was given, by id, where Figures are a cast
	// (scene.Engine hands them out): it wears the character that index gives it
	// (CharacterOf). An agent it lacks wears the first; figures that recolor
	// read none of it.
	Cast map[agent.ID]int
}

// Placement is where and how an agent is drawn this frame: mirrored only where it
// walks west, no seat at a desk being.
type Placement struct {
	ID agent.ID
	// SortRow is the row of its feet: at its seat, which neither its breath nor the
	// canvas's edge moves, or for a walker where it stands, a pixel's rise not to
	// flip it past what stands by it.
	SortRow int
	// Piece is what the agent is drawn in: the piece its theme's figures draw
	// its pose in, or in a cast the pose's own piece, which names the pose its
	// character's art is for (Cache.Art).
	Piece art.Piece
	Frame int
	// Flip is the art mirrored: a walker heading west.
	Flip bool
	// TopLeft is the pixel its frame's first is drawn at.
	TopLeft layout.Point
	// LabelAnchor is where its name badge hangs: the top center of its frame as it
	// is without the breath, and no lower than the top of its desk's art.
	LabelAnchor layout.Point
	// Glow is the hue of the work its screen lights its face with; nil for none,
	// and in a theme that tints no face or lights no screen (Signals.FaceTint,
	// Signals.MonitorGlow).
	Glow *pix.RGB
	// Effects ride on it, in paint order, all over its sprite but for those that are
	// Beneath it.
	Effects []Effect
	// Desk is the index of the desk it sits at.
	Desk int
}

// sleepers are the poses of an agent with nothing to do, picked by its id so that
// a row of them is not one pose.
var sleepers = [...]poseName{poseSeatedSleeping, poseSeatedSleepingAlt}

// breathMS is one breath, half of it a pixel up, so that who sits still looks
// alive.
const breathMS = 4500

// Place is every figure of in, in id order. Without Poses nothing walks: an agent
// is at its desk from its first frame and gone from the first it leaves on. With
// them an agent is drawn as its pose says, and not at all if it has none: seated
// at its desk, resting at a waypoint (a dweller, none drawn where the layout
// lacks that waypoint) or at a spot (an ambler), or walking, with coffee if it
// carries any. One whose desk the layout lacks is drawn nowhere. Whatever its
// pose, Placement.Desk is its own desk.
func Place(in *Input) []Placement {
	slots := in.Agents.Sorted()
	out := make([]Placement, 0, len(slots))
	ranks := map[int]int{}
	for _, s := range slots {
		if in.Poses == nil {
			if desk, ok := deskOf(in.Scene, s); ok {
				out = append(out, atHome(in, s, desk))
			}
			continue
		}
		pose, ok := in.Poses[s.ID]
		if !ok {
			continue
		}
		if pose.Walking {
			if desk, found := deskIndex(in.Scene, s); found {
				out = append(out, walker(in, s, desk, pose.Segment, carrying(in, s, pose.Coffee)))
			}
			continue
		}
		desk, ok := deskOf(in.Scene, s)
		if !ok {
			continue
		}
		switch pose.Rest {
		case walk.AtWaypoint:
			if v, drawn := restingAtWaypoint(in, s); drawn {
				out = append(out, dweller(in, s, desk, v.Waypoint, ranks[v.Waypoint]))
				ranks[v.Waypoint]++
			}
		case walk.AtSpot:
			out = append(out, ambler(in, s, desk, pose.Spot))
		case walk.AtDesk:
			out = append(out, atHome(in, s, desk))
		}
	}
	return out
}

// deskIndex is the index of the desk of scene that s holds, leaving or not; false
// for one who is unseated or whose desk scene lacks.
func deskIndex(scene *layout.Scene, s *agent.Slot) (int, bool) {
	if s.Desk == nil || s.Desk.Index < 0 || s.Desk.Index >= len(scene.HomeDesks) {
		return 0, false
	}
	return s.Desk.Index, true
}

// deskOf is the index of the desk of scene that s sits at; false for one who is
// leaving, who is unseated, or whose desk scene lacks.
func deskOf(scene *layout.Scene, s *agent.Slot) (int, bool) {
	if s.ExitingAt != nil {
		return 0, false
	}
	return deskIndex(scene, s)
}

// atHome is s seated at the desk of that index, its face lit by its screen's
// work where the theme tints faces and lights screens (the tint is the screen's
// light), and its figures name a skin to tint: a cast's do not.
func atHome(in *Input, s *agent.Slot, index int) Placement {
	desk := in.Scene.HomeDesks[index]
	pose, _ := deskSeat(in.Scene, desk).spriteFor(poseOf(s))
	p := Placement{ID: s.ID, Desk: index, Piece: in.piece(pose)}
	if in.Signals.FaceTint && in.Signals.MonitorGlow && in.Figures.Characters == nil {
		p.Glow = WorkGlow(s, &in.Theme.ToolGlow)
	}
	sprite := in.art(s, p.Piece)
	if s.State.Kind == agent.ActivityRunning {
		// of the art the seat resolved to, a back view's own loop included
		p.Frame = typingFrame(s.StateStartedAt, in.Beat, sprite)
	}
	at := layout.DeskWalkAnchorFacing(in.Scene.Pack(), desk.At, desk.Facing, in.Scene.Inner)
	p.SortRow = at.Y
	f := sprite.FrameAt(p.Frame)
	fitted := keepInside(seatTopLeft(in.Scene.Room(), at), f.W(), f.H(), in.Scene.Inner)
	// Whatever the desk's art raises behind the sitter's head, the badge clears.
	p.LabelAnchor = layout.Point{X: fitted.X + f.W()/2, Y: min(fitted.Y, in.Pack.DeskArtTop(desk.Facing, desk.At.Y))}
	p.TopLeft = layout.Point{X: fitted.X, Y: max(fitted.Y-breath(s.ID, in.Beat), 0)}
	p.Effects = effectsOn(in, s, &p)
	return p
}

// poseOf is how s sits, seen from the front. One who waits is upright, as the one
// state that wants the human: asleep, it would read as the opposite.
func poseOf(s *agent.Slot) poseName {
	switch s.State.Kind {
	case agent.ActivityRunning:
		return poseTyping
	case agent.ActivityRequiresAction:
		return poseSeated
	case agent.ActivityIdle:
	}
	return sleepers[rng.Spread(uint64(s.ID), len(sleepers))]
}

// typingFrame is the frame of the loop anim of one who began typing at began: the
// art's own pace, phased so that neighbors key out of step; the first at rest.
func typingFrame(began time.Time, beat clock.Beat, anim *art.Sprite) int {
	if beat.IsRest() {
		return 0
	}
	ms, frames := uint64(max(anim.FrameMS(), 1)), uint64(len(anim.Frames()))
	step := beat.MS()/ms%frames + clock.EpochMS(began)/ms%frames
	return rng.Spread(step, len(anim.Frames()))
}

// seatTopLeft is where the sprite of who sits on the cell at in room starts,
// centered on it and its feet on its row.
func seatTopLeft(room *art.Room, at layout.Point) layout.Point {
	return layout.Point{X: max(at.X-room.CharacterSpriteW/2, 0), Y: max(at.Y-room.WalkingYOff, 0)}
}

// keepInside is at moved so that a w by h frame drawn there lies inside area; on
// an area too small for it, so that it starts at area's corner.
func keepInside(at layout.Point, w, h int, area layout.Bounds) layout.Point {
	return layout.Point{
		X: max(min(at.X, area.Right()-w), area.X),
		Y: max(min(at.Y, area.Bottom()-h), area.Y),
	}
}

// breath is how many rows id's breath has it up on beat.
func breath(id agent.ID, beat clock.Beat) int {
	if (beat.MS()+uint64(id)%breathMS)%breathMS < breathMS/2 {
		return 0
	}
	return 1
}

// effectsOn is what rides on s drawn as p: its cap under its z or its mark, which
// the cap would hide where they meet over a wide head.
func effectsOn(in *Input, s *agent.Slot, p *Placement) []Effect {
	var out []Effect
	if e, ok := capOn(in, s, p.Piece, p.Frame, p.TopLeft, false); ok {
		out = append(out, e)
	}
	f := in.art(s, p.Piece).FrameAt(p.Frame)
	switch s.State.Kind {
	case agent.ActivityIdle:
		if e, ok := sleepZ(p.TopLeft, uint64(s.ID), in.Beat, in.Theme.Effects.SleepZ); ok {
			out = append(out, *e.sized(f))
		}
	case agent.ActivityRequiresAction:
		mark := Effect{Kind: RequiresActionMark, At: p.TopLeft, Ink: in.Theme.Effects.RequiresActionBubble}
		out = append(out, *mark.sized(f))
	case agent.ActivityRunning:
	}
	return out
}
