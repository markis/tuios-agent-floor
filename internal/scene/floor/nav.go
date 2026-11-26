package floor

// Nav is which floor is shown. The zero Nav shows the ground floor. A move is at
// once. When floors slide, which is not yet, a slide starts in Navigate and lands
// in Settle, and until it lands Current is the floor it leaves.
type Nav struct {
	current int
}

// Current is the floor that shows, 0 the ground floor.
func (n *Nav) Current() int { return n.current }

// Navigate shows floor target of a building of floors, at least one, and reports
// whether that moved: a floor outside the building and the one that shows already
// do not.
func (n *Nav) Navigate(target, floors int) bool {
	if target == n.current || target < 0 || target >= max(floors, 1) {
		return false
	}
	n.current = target
	return true
}

// Settle keeps the floor that shows in a building of floors, which has fewer once
// its top ones empty. Each frame settles before it draws.
func (n *Nav) Settle(floors int) {
	n.current = min(n.current, max(floors, 1)-1)
}
