package outside

import (
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeWindow is the office theme's window part, which frames the tests'
// windows.
func officeWindow() *world.Window { return &worldtest.Office().Parts.Window }

// officeTransom is where the office's window part crosses a window with its
// transom.
func officeTransom() int { return officeWindow().Frame.TransomPct }
