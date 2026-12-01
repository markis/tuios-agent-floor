package paint

import (
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// black is the darkest color, which the tests lay their buffers in.
var black = pix.RGB{}

// officeParts is the office theme's parts, which the tests draw their rooms
// from: shared, so a test that changes one changes a copy.
func officeParts() *world.Parts { return &worldtest.Office().Parts }

// officeGlass is the office theme's glass.
func officeGlass() *world.SeeThrough { return officeParts().Glass.SeeThrough }

// officeFurniture is the office theme's furniture part.
func officeFurniture() *world.RecolourFurniture { return officeParts().Furniture.Recolour }

// officeSignals is the office theme's live signals.
func officeSignals() *world.Signals { return &worldtest.Office().Signals }
