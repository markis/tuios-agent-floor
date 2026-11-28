package layout

import "tuios-office/internal/scene/art"

// SitsOn reports whether agents sit on e: the stop its seats are, or e itself
// where it has no seats, has a sitting pose. Only such a piece may sort south
// of its sitters (Placed.SortSouth).
func SitsOn(e *art.Furniture) bool { return sitsOn(e) }
