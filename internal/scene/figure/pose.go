package figure

import (
	"fmt"

	"tuios-office/internal/scene/art"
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

// piece is the piece in's figures draw p in. A theme's figures name a piece
// for every pose (world.Load refuses those that do not), so it panics, naming
// the pose, on figures that were never loaded and lack one.
func (in *Input) piece(p poseName) art.Piece {
	name := in.Figures.Recolour.Poses[string(p)]
	for piece := range art.PieceCount {
		if piece.Name() == name {
			return piece
		}
	}
	panic(fmt.Sprintf("figure: the theme's figures draw the pose %s in %q, which is no piece", p, name))
}
