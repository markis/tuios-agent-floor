package layout

import "tuios-office/internal/scene/art"

// LackedEntry is the first entry every office lays out, one for each
// FurnitureKind, that pack's catalog lacks, and whether there is one. Build
// reads the entry of every kind, so Floor.Check refuses a floor whose pack
// lacks one, and no office is laid out with it.
func LackedEntry(pack *art.Pack) (string, bool) { return lackedEntry(pack) }
