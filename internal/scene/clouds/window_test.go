package clouds

import (
	"tuios-office/internal/scene/world"
	"tuios-office/internal/scene/world/worldtest"
)

// officeWindow is the office theme's window part, which frames the tests'
// windows.
func officeWindow() *world.Window { return &worldtest.Office().Parts.Window }
