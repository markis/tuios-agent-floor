package figure

import (
	"fmt"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
)

// poseName is a way an agent is drawn, by its name among world.PoseNames: the
// theme's figures name the piece that draws each (Input.piece), so that a theme
// may draw one pose in another's.
type poseName string

const (
	poseSeated            poseName = "seated"
	poseTyping            poseName = "typing"
	poseStanding          poseName = "standing"
	poseWalking           poseName = "walking"
	poseWalkingBack       poseName = "walking_back"
	poseSeatedSleeping    poseName = "seated_sleeping"
	poseSeatedSleepingAlt poseName = "seated_sleeping_alt"
	poseHoldingCoffee     poseName = "holding_coffee"
	poseBackCouch         poseName = "back_couch"
	poseWalkingCoffee     poseName = "walking_coffee"
	poseSideSeated        poseName = "side_seated"
	poseSeatedBack        poseName = "seated_back"
	poseTypingBack        poseName = "typing_back"
)

// piece is the piece in's figures draw p in: in a cast, p's own, which names
// the pose its characters' art is for (Input.art). Recoloured figures name a
// piece for every pose (world.Load refuses those that do not), so it panics,
// naming the pose, on figures that were never loaded and lack one.
func (in *Input) piece(p poseName) art.Piece {
	name := string(p)
	if r := in.Figures.Recolour; r != nil {
		name = r.Poses[string(p)]
	}
	for piece := range art.PieceCount {
		if piece.Name() == name {
			return piece
		}
	}
	panic(fmt.Sprintf("figure: the theme's figures draw the pose %s in %q, which is no piece", p, name))
}

// art is the art that draws p, a Placement's piece, for s: in a cast, the art of
// the character its index gives it for the pose p names; else p's own.
func (in *Input) art(s *agent.Slot, p art.Piece) *art.Sprite {
	return artOf(in.Pack, in.Figures, in.Cast[s.ID], p)
}
