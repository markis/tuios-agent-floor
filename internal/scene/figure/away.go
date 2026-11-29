package figure

import (
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/walk"
)

// Visit is an agent drawn resting at a waypoint: what the chitchat and the busy
// appliances read.
type Visit struct {
	ID       agent.ID
	Waypoint int
}

// Visits is every agent that in draws resting at a waypoint, in id order
// (sim/mod.rs:1165-1171 wp_rank keys).
func Visits(in *Input) []Visit {
	var out []Visit
	for _, s := range in.Agents.Sorted() {
		if r, ok := restingAtWaypoint(in, s); ok {
			out = append(out, Visit{ID: s.ID, Waypoint: r.Waypoint})
		}
	}
	return out
}

// restingAtWaypoint is s, at the desk of its Desk and the waypoint of its Waypoint,
// when it is drawn resting at a waypoint; false for any other pose, and where the
// layout lacks the waypoint.
func restingAtWaypoint(in *Input, s *agent.Slot) (Visit, bool) {
	if in.Poses == nil {
		return Visit{}, false
	}
	pose, has := in.Poses[s.ID]
	if !has || pose.Walking || pose.Rest != walk.AtWaypoint || pose.Waypoint < 0 || pose.Waypoint >= len(in.Scene.Waypoints) {
		return Visit{}, false
	}
	_, ok := deskOf(in.Scene, s)
	return Visit{ID: s.ID, Waypoint: pose.Waypoint}, ok
}

// dweller is s resting at waypoint wp, the rank-th to rest there: on its seat or
// beside the furniture, its top-left stepped aside by its rank. It breathes, has
// no glow, and wears its cap alone (sim/mod.rs:1003-1046).
func dweller(in *Input, s *agent.Slot, desk, waypoint, rank int) Placement {
	w := &in.Scene.Waypoints[waypoint]
	st := waypointSeat(in.Scene.Room(), w)
	st.pos = in.Scene.Stand(w, in.Scene.HomeDesks[desk].At) // the seat, or beside the furniture
	pose, flip := st.spriteFor(poseSeated)
	top := st.renderTopLeft()
	top.X = max(top.X+rankOffsetX(st.room, w.Piece, rank), 0)
	return away(in, s, desk, in.piece(pose), flip, top, st.sortRow())
}

// ambler is s standing at spot, where it ambled to (sim/mod.rs:1047-1071).
func ambler(in *Input, s *agent.Slot, desk int, spot layout.Point) Placement {
	room := in.Scene.Room()
	top := seatTopLeft(room, spot)
	return away(in, s, desk, in.piece(poseStanding), false, top, top.Y+room.WalkingYOff)
}

// away is s standing or sitting still as piece, unmoving, its frame (of the art
// s is drawn in, Input.art) fitted inside the insets and its badge hung from the
// fitted frame; the breath comes after the fit and never moves the badge
// (sim/mod.rs:1143-1163).
func away(in *Input, s *agent.Slot, desk int, piece art.Piece, flip bool, top layout.Point, sortRow int) Placement {
	f := in.art(s, piece).FrameAt(0)
	fitted := keepInside(top, f.W(), f.H(), in.Scene.Inner)
	p := Placement{
		ID: s.ID, Desk: desk, Piece: piece, Flip: flip, SortRow: sortRow,
		LabelAnchor: layout.Point{X: fitted.X + f.W()/2, Y: fitted.Y},
		TopLeft:     layout.Point{X: fitted.X, Y: max(fitted.Y-breath(s.ID, in.Beat), 0)},
	}
	if e, ok := capOn(in, s, piece, 0, p.TopLeft, flip); ok {
		p.Effects = []Effect{e}
	}
	return p
}
