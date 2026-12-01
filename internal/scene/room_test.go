package scene

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
