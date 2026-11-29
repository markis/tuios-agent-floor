package clouds

import (
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeWindow is the office theme's window part, which frames the tests'
// windows.
func officeWindow() *world.Window { return &worldtest.Office().Parts.Window }
