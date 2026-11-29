package layout

import "tuios-agent-floor/internal/scene/art"

// SitsOn reports whether agents sit on e, an entry of pack's catalog: the stop
// its seats are, or e itself where it has no seats, has a sitting pose. Only
// such a piece may sort south of its sitters (Placed.SortSouth).
func SitsOn(pack *art.Pack, e *art.Furniture) bool { return sitsOn(pack, e) }
