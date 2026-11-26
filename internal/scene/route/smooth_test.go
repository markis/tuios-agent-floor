package route

import "testing"

// pathfind/tests.rs:27 simplify_collapses_collinear.
func TestSimplifyCollapsesCollinear(t *testing.T) {
	got := simplifyPolyline(openMask(64, 64), []pt{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 8, Y: 0}, {X: 12, Y: 0}, {X: 12, Y: 4}})
	if len(got) != 3 {
		t.Errorf("got %v, want 3 points", got)
	}
}

// pathfind/tests.rs:43 simplify_collapses_diagonal_collinear.
func TestSimplifyCollapsesDiagonalCollinear(t *testing.T) {
	got := simplifyPolyline(openMask(64, 64), []pt{{X: 1, Y: 1}, {X: 3, Y: 3}, {X: 5, Y: 5}})
	if len(got) != 2 {
		t.Errorf("got %v, want 2 points", got)
	}
}

// pathfind/tests.rs:56 simplify_keeps_genuine_corner.
func TestSimplifyKeepsAGenuineCorner(t *testing.T) {
	got := simplifyPolyline(openMask(64, 64), []pt{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 2}})
	if len(got) != 3 {
		t.Errorf("got %v, want 3 points", got)
	}
}
