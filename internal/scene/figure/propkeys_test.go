package figure

import (
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeFurniture is the office theme's furniture part, whose keys the desk
// props are recolored in.
func officeFurniture() *world.RecolourFurniture { return worldtest.Office().Parts.Furniture.Recolour }
