package outside

import (
	"tuios-office/internal/scene/world"
	"tuios-office/internal/scene/world/worldtest"
)

// officeWindow is the office theme's window part, which frames the tests'
// windows.
func officeWindow() *world.Window { return &worldtest.Office().Parts.Window }

// officeTransom is where the office's window part crosses a window with its
// transom.
func officeTransom() int { return officeWindow().Frame.TransomPct }
