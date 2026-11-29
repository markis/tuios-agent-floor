package layout

import "tuios-agent-floor/internal/scene/art"

// LackedEntry is the first entry of a FurnitureKind that pack's catalog lacks,
// and whether there is one. Build reads the entry of every kind, whether the
// floor places that piece or not, so Floor.Check refuses a floor whose pack
// lacks one, and no office is laid out with it.
func LackedEntry(pack *art.Pack) (string, bool) { return lackedEntry(pack) }
