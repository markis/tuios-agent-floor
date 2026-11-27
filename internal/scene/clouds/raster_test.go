package clouds

import "testing"

// grid is a cols×rows grid no mass covers.
func grid(cols, rows int) []cover {
	px := make([]cover, cols*rows)
	for i := range px {
		px[i] = cover{band: none}
	}
	return px
}

// clouds.rs:1641 despeckle: a cell none of its mass's 4-neighbors share the band
// of takes the band most of them have, when at least three of them are its
// mass's.
func TestDespeckleGivesALoneCellItsNeighborsBand(t *testing.T) {
	const cols, rows, center = 3, 3, 4
	lone := grid(cols, rows)
	lone[center] = cover{band: shade}
	for _, i := range []int{1, 3, 5, 7} {
		lone[i] = cover{band: body}
	}
	despeckle(lone, cols, rows)
	if got := lone[center]; got != (cover{band: body}) {
		t.Errorf("a shade cell among four body neighbors became %+v, want body of its mass", got)
	}

	pair := grid(cols, rows)
	pair[center] = cover{band: shade}
	for _, i := range []int{3, 5} {
		pair[i] = cover{band: body}
	}
	despeckle(pair, cols, rows)
	if got := pair[center]; got != (cover{band: shade}) {
		t.Errorf("a shade cell between two body neighbors became %+v, want it kept", got)
	}
}

// clouds.rs:1071 draw's closing (erode of dilate, :1604-1637, CLOSE = 1 at 1x): a notch
// one cell wide fills, and the row under a flat base stays sky.
func TestAClosingFillsANotchAndKeepsTheBase(t *testing.T) {
	// a block clear of the grid's edges by more than k: at an edge the
	// reference's clipped window keeps a grown cell
	const cols, rows, k = 9, 8, 1
	block := func(x, y int) bool { return x >= 2 && x <= 6 && y >= 2 && y <= 4 }
	notch := cell{4, 2}
	raw := make([]bool, cols*rows)
	for i := range raw {
		x, y := i%cols, i/cols
		raw[i] = block(x, y) && (cell{x, y}) != notch
	}
	closed := erode(dilate(raw, cols, rows, k), cols, rows, k)
	for i, on := range closed {
		x, y := i%cols, i/cols
		if want := block(x, y); on != want {
			t.Errorf("(%d,%d) closed %v, want %v", x, y, on, want)
		}
	}
}
