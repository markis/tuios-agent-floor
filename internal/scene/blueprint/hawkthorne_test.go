package blueprint

import "testing"

// Every desk of hawkthorne and its fallback, read with the hawkthorne theme's
// pack, faces as it is drawn wherever the file lays out over the short sweep,
// as the study room's do (TestTheStudyRoomsSeatsFaceAsDrawn): a north desk,
// its sitter's back to us across the deep table, is never turned south because
// its seat has no way in. Every stop has a way in too.
func TestTheHawkthorneSeatsFaceAsDrawn(t *testing.T) {
	checkSeatsFaceAsDrawn(t, packOf(t, "hawkthorne"), []string{"hawkthorne", "hawkthorne-2"})
}
