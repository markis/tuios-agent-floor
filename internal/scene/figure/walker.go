package figure

import (
	"tuios-office/internal/agent"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
)

// walkerTopLeft is where the walking sprite of who stands on at is drawn from:
// centered on it, its feet on its row, never west of the canvas or above it
// (sim/anchors.rs:28-33 walking_top_left).
func walkerTopLeft(at layout.Point) layout.Point { return seatTopLeft(at) }

// WalkFrame is the frame of the walk anim a walker that has covered that much
// ground (octile units, ten to a pixel) shows: one frame each stride/frames of
// it, wrapping each stride (pose/pure.rs:44-50 walk_frame).
func WalkFrame(traveled uint32, anim *art.Sprite) int {
	frames, stride := len(anim.Frames()), max(anim.Stride(), 1)
	return int(traveled) * frames / (stride * int(physics.OctileStraightCost)) % frames
}

// PlantedFoot is the foot a walker bears its weight on in that frame of a walk of
// frames: 0 the art's east, 1 its west, from the strike halfway round its cycle,
// and the other way where the art is mirrored (effects.rs:105-110 planted_foot).
func PlantedFoot(frame, frames int, flip bool) int {
	foot := 0
	if frame*2 >= frames {
		foot = 1
	}
	if flip {
		foot ^= 1
	}
	return foot
}

// deskSeatAt is the desk whose seat, the cell its occupant is walked to and from,
// is cell (sim/mod.rs:1094; seat.rs:253-268 settle_seat for a home desk).
func deskSeatAt(scene *layout.Scene, cell layout.Point) (layout.HomeDesk, bool) {
	for _, d := range scene.HomeDesks {
		if layout.DeskWalkAnchorFacing(d.At, d.Facing, scene.Inner) == cell {
			return d, true
		}
	}
	return layout.HomeDesk{}, false
}

// view is how a walker is seen: from behind or not, and mirrored or not; and the
// row of its feet if a seat sets it.
type view struct {
	back, flip bool
	seatRow    int
	seated     bool
}

// walkerView is how a walker on seg is seen. Settling onto a chair or rising
// off one, it takes the view of the chair's desk (seat.rs:130-140, 207-216, 223-230);
// else it turns to the way it goes, a walk mostly north being seen from behind and
// one westward mirrored (sim/mod.rs:1094-1101).
func walkerView(scene *layout.Scene, seg physics.Segment) view {
	from, to := seg.From(), seg.To()
	desk, ok := deskSeatAt(scene, to)
	chair := to
	if !ok {
		desk, ok = deskSeatAt(scene, from)
		chair = from
	}
	if ok {
		return view{back: desk.Facing == art.North, seatRow: chair.Y, seated: true}
	}
	dx, dy := to.X-from.X, to.Y-from.Y
	return view{back: abs(dy) > abs(dx) && dy < 0, flip: to.X < from.X}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// walker is s walking on seg, drawn for the desk at index: on its feet, with no
// breath and no glow, its dust under it, and no mark whatever it waits for
// (sim/mod.rs:914-922, 1094-1160).
func walker(in *Input, s *agent.Slot, index int, seg physics.Segment) Placement {
	v := walkerView(in.Scene, seg)
	piece := art.Walking
	if v.back {
		piece = art.WalkingBack
	}
	anim := in.Pack.Piece(piece)
	frame := WalkFrame(seg.Traveled(), anim)
	top := walkerTopLeft(seg.At())
	p := Placement{ID: s.ID, Desk: index, Piece: piece, Frame: frame, Flip: v.flip}
	p.SortRow = top.Y + layout.WalkingYOff
	if v.seated {
		p.SortRow = v.seatRow
	}
	f := anim.FrameAt(frame)
	p.TopLeft = keepInside(top, f.W(), f.H(), in.Scene.Inner)
	p.LabelAnchor = layout.Point{X: p.TopLeft.X + f.W()/2, Y: p.TopLeft.Y}
	dust := Effect{Kind: WalkingDust, At: p.TopLeft, Ink: in.Theme.Effects.WalkingDust}
	if PlantedFoot(frame, len(anim.Frames()), v.flip) == 1 {
		dust.Phase = 1
	}
	p.Effects = []Effect{dust}
	if e, ok := capOn(in.Pack, s, piece, frame, p.TopLeft, v.flip); ok {
		p.Effects = append(p.Effects, e)
	}
	return p
}
