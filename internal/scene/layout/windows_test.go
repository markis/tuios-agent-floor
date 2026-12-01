package layout

import "testing"

func spansEqual(a, b []Span) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func baysEqual(a, b []WindowBay) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTheWindowsShareTheWallWestOfTheDoorSlotEvenly(t *testing.T) {
	wallsWithAWindow := 0
	for bufW := range 400 {
		span := Span{0, bufW}
		slots := WindowSlots(officeRoom(), span)
		if len(slots) == 0 {
			if x, ok := doorSlotX(officeRoom(), span); ok && x >= FirstWindowX {
				t.Fatalf("%d: a door slot clear of the first window must yield slots", bufW)
			}
			continue
		}
		door, windows := slots[len(slots)-1], slots[:len(slots)-1]
		if x, ok := doorSlotX(officeRoom(), span); !ok || x != door.X {
			t.Fatalf("%d: the door's slot ends it", bufW)
		}
		if door.W != WindowW {
			t.Fatalf("%d: door width %d", bufW, door.W)
		}
		if len(windows) > 0 && windows[0].X != FirstWindowX {
			t.Fatalf("%d: first window at %d", bufW, windows[0].X)
		}
		expectNumberedOffThinPosts(t, span, slots)
		if len(windows) > 0 {
			wallsWithAWindow++
			expectEvenWidths(t, bufW, windows)
		}
		if got, want := len(windows), (door.X-FirstWindowX)/(WindowW+PostW); got != want {
			t.Fatalf("%d: %d windows, want as many as fit west of the door's slot: %d", bufW, got, want)
		}
		if got, want := WindowRun(officeRoom(), span), (Span{slots[0].X, door.Span().End}); got != want {
			t.Fatalf("%d: run %v, want %v", bufW, got, want)
		}
		if got, want := DoorX(officeRoom(), span), door.X+(WindowW-ElevatorW)/2; got != want {
			t.Fatalf("%d: door x %d, want %d", bufW, got, want)
		}
	}
	if wallsWithAWindow == 0 {
		t.Fatal("no wall fitted a window")
	}
}

// expectNumberedOffThinPosts checks the slots' indices, and the posts between
// them.
func expectNumberedOffThinPosts(t *testing.T, span Span, slots []WindowBay) {
	t.Helper()
	for _, p := range WindowPosts(officeRoom(), span) {
		if p.Len() != PostW {
			t.Fatalf("%d: thin posts, got %v", span.End, p)
		}
	}
	for k, s := range slots {
		if s.Idx != k {
			t.Fatalf("%d: slot %d has idx %d", span.End, k, s.Idx)
		}
	}
}

func expectEvenWidths(t *testing.T, bufW int, windows []WindowBay) {
	t.Helper()
	lo, hi := windows[0].W, windows[0].W
	for _, w := range windows {
		lo, hi = min(lo, w.W), max(hi, w.W)
	}
	if lo < WindowW || hi-lo > 1 {
		t.Fatalf("%d: widths %d..%d", bufW, lo, hi)
	}
}

// A wall that starts east of column 0 tiles the same windows, posts and door,
// moved with it.
func TestAWallOffColumn0TilesItsWindowsMovedWithIt(t *testing.T) {
	x0 := 9
	for _, w := range []int{doorSlotEast(officeRoom()) + officeRoom().FirstWindowX, 120, 240} {
		var moved []WindowBay
		for _, b := range WindowSlots(officeRoom(), Span{0, w}) {
			b.X += x0
			moved = append(moved, b)
		}
		if !baysEqual(WindowSlots(officeRoom(), Span{x0, x0 + w}), moved) {
			t.Errorf("%d: slots", w)
		}
		var posts []Span
		for _, p := range WindowPosts(officeRoom(), Span{0, w}) {
			posts = append(posts, Span{p.Start + x0, p.End + x0})
		}
		if !spansEqual(WindowPosts(officeRoom(), Span{x0, x0 + w}), posts) {
			t.Errorf("%d: posts", w)
		}
		run := WindowRun(officeRoom(), Span{0, w})
		if got := WindowRun(officeRoom(), Span{x0, x0 + w}); got != (Span{run.Start + x0, run.End + x0}) {
			t.Errorf("%d: run %v", w, got)
		}
		if got := DoorX(officeRoom(), Span{x0, x0 + w}); got != DoorX(officeRoom(), Span{0, w})+x0 {
			t.Errorf("%d: door %d", w, got)
		}
	}
}

func TestADoorTakesExactlyTheWindowItOverlaps(t *testing.T) {
	all := WindowBays(officeRoom(), Span{0, 240}, Span{0, 0})
	doomed := all[2]
	kept := WindowBays(officeRoom(), Span{0, 240}, doomed.Span())
	if len(kept)+1 != len(all) {
		t.Fatalf("kept %d of %d", len(kept), len(all))
	}
	for _, b := range kept {
		if b.Idx == doomed.Idx {
			t.Errorf("window %d survived", b.Idx)
		}
	}
}

func TestAPostFillsEachGapBetweenWindowSlots(t *testing.T) {
	span := Span{0, 240}
	slots, posts := WindowSlots(officeRoom(), span), WindowPosts(officeRoom(), span)
	if len(posts)+1 != len(slots) {
		t.Fatalf("%d posts for %d slots", len(posts), len(slots))
	}
	for i, post := range posts {
		if want := (Span{slots[i].Span().End, slots[i+1].X}); post != want {
			t.Errorf("post %d: %v, want %v", i, post, want)
		}
	}
}

func TestAPaneIsTheGlassBetweenTwoFrameColumns(t *testing.T) {
	for _, w := range []int{WindowW, WindowW + 1} {
		bay := WindowBay{X: 10, W: w, Idx: 0, frame: FrameW}
		h, glassRow := 20, 5
		frame := func(x int) bool { return WindowFrame(officeRoom(), TransomPct, x-bay.X, glassRow, Size{w, h}) }
		for _, pane := range bay.Panes() {
			for x := pane.Start; x < pane.End; x++ {
				if frame(x) {
					t.Errorf("%d: %v column %d is frame", w, pane, x)
				}
			}
			if !frame(pane.Start-1) || !frame(pane.End) {
				t.Errorf("%d: %v is not between two frame columns", w, pane)
			}
		}
	}
}

func TestAWallTooNarrowForAWindowRunsTheFirstWindowAlone(t *testing.T) {
	if n := len(WindowBays(officeRoom(), Span{0, WindowW}, Span{0, 0})); n != 0 {
		t.Errorf("%d windows", n)
	}
	if got, want := WindowRun(officeRoom(), Span{0, WindowW}), (Span{FirstWindowX, FirstWindowX + WindowW}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAWindowRunsFromItsTopRowToTheTrim(t *testing.T) {
	bandH := 30
	if got, want := WindowRows(officeRoom(), bandH), (Span{WindowTop, WallTrimRow(officeRoom(), bandH)}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if !WindowRows(officeRoom(), 0).Empty() {
		t.Error("a band with no room has no window")
	}
	if got := WallTrimRow(officeRoom(), 0); got != 0 {
		t.Errorf("trim row saturates at 0, got %d", got)
	}
}

func TestTheWidestWallTilesToItsDoorSlot(t *testing.T) {
	slots := WindowSlots(officeRoom(), Span{0, u16Max})
	x, ok := doorSlotX(officeRoom(), Span{0, u16Max})
	if !ok || slots[len(slots)-1].X != x {
		t.Errorf("last slot %v, door slot %d %v", slots[len(slots)-1], x, ok)
	}
}

func TestGlassRowsAndBoxDropTheFrame(t *testing.T) {
	if GlassRows(officeRoom(), 20) != 18 || GlassRows(officeRoom(), 1) != 0 || GlassRows(officeRoom(), 0) != 0 {
		t.Error("glass rows drop the top and bottom frame rows and saturate at 0")
	}
	bay := WindowBay{X: 10, W: 22, frame: FrameW}
	if got, want := bay.GlassBox(Span{1, 21}), (Bounds{11, 2, 20, 18}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := bay.GlassBox(Span{5, 3}); got.H != 0 {
		t.Errorf("an inverted row span has no glass: %v", got)
	}
}

func TestDoorRectIsTheElevatorSpriteAtTheDoor(t *testing.T) {
	if got, want := DoorRect(officeRoom(), Point{7, 9}), (Bounds{7, 9, ElevatorW, ElevatorH}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWindowFrameMarksEdgesMullionAndTransom(t *testing.T) {
	size := Size{22, 20}
	for _, c := range []struct {
		dx, dy int
		want   bool
	}{
		{0, 5, true},
		{21, 5, true},
		{5, 0, true},
		{5, 19, true},
		{11, 5, true},  // center mullion, w/2
		{5, 14, true},  // transom, 20*70/100
		{5, 13, false}, // glass
		{1, 1, false},
	} {
		if got := WindowFrame(officeRoom(), TransomPct, c.dx, c.dy, size); got != c.want {
			t.Errorf("(%d,%d): got %v", c.dx, c.dy, got)
		}
	}
}

// The transom crosses a window as far down as the window part says.
func TestTheTransomIsWhereTheWindowPartPutsIt(t *testing.T) {
	size := Size{22, 20}
	for pct, row := range map[int]int{70: 14, 50: 10, 25: 5} {
		for dy := 1; dy < size.H-1; dy++ {
			if got := WindowFrame(officeRoom(), pct, 5, dy, size); got != (dy == row) {
				t.Errorf("at %d%%, row %d is frame: %v", pct, dy, got)
			}
		}
	}
}

// An office inside insets tiles the bare office's windows and posts, moved with
// it.
func TestAnOfficeInsideInsetsTilesTheBareOfficesWindowsMoved(t *testing.T) {
	in := Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}
	inset := Viewport{Size: Size{240 + in.Left + in.Right, 144 + in.Top + in.Bottom}, Insets: in}
	l := mustCompute(t, inset, nil, 0)
	bare := mustCompute(t, Full(240, 144), nil, 0)
	bareSlots, barePosts := WindowSlots(officeRoom(), bare.WallSpan()), WindowPosts(officeRoom(), bare.WallSpan())
	slots := make([]WindowBay, 0, len(bareSlots))
	for _, b := range bareSlots {
		b.X += in.Left
		slots = append(slots, b)
	}
	if got := WindowSlots(officeRoom(), l.WallSpan()); !baysEqual(got, slots) {
		t.Errorf("slots: got %v, want %v", got, slots)
	}
	posts := make([]Span, 0, len(barePosts))
	for _, p := range barePosts {
		posts = append(posts, Span{p.Start + in.Left, p.End + in.Left})
	}
	if got := WindowPosts(officeRoom(), l.WallSpan()); !spansEqual(got, posts) {
		t.Errorf("posts: got %v, want %v", got, posts)
	}
}

// The door is placed from the window rows, and nothing else pins where it ends
// up.
func TestTheDoorStandsOnTheWallTrim(t *testing.T) {
	for _, size := range []Size{{192, 80}, {140, 60}, {250, 90}} {
		l := mustCompute(t, Full(size.W, size.H), new(4), 0)
		if got, want := l.Door.Y+ElevatorH-1, WallTrimRow(officeRoom(), l.WallBandH()); got != want {
			t.Errorf("%v: the door ends on row %d, the trim is row %d", size, got, want)
		}
	}
}

// glassAt reports whether cell (x, y) is a window's glass, where the outside
// shows rather than the room: inside a bay and off its frame.
func glassAt(s *Scene, x, y int) bool {
	rows := WindowRows(officeRoom(), s.WallBandH())
	if !rows.Contains(y) {
		return false
	}
	for _, b := range s.WindowBays() {
		if b.Span().Contains(x) && !WindowFrame(officeRoom(), TransomPct, x-b.X, y-rows.Start, Size{b.W, rows.Len()}) {
			return true
		}
	}
	return false
}

func TestGlassIsABaysCellsOffItsFrame(t *testing.T) {
	l := mustCompute(t, Full(192, 160), new(testDefaultDesks), 0)
	rows := WindowRows(officeRoom(), l.WallBandH())
	bays := l.WindowBays()
	if len(bays) == 0 {
		t.Fatal("192x160 shows a window")
	}
	for _, bay := range bays {
		size := Size{bay.W, rows.Len()}
		for dy := range size.H {
			for dx := range size.W {
				if got, want := glassAt(l, bay.X+dx, rows.Start+dy), !WindowFrame(officeRoom(), TransomPct, dx, dy, size); got != want {
					t.Errorf("(%d, %d) of bay %d: got %v", dx, dy, bay.Idx, got)
				}
			}
		}
		if glassAt(l, bay.X+bay.W, rows.Start+2) {
			t.Errorf("the post past bay %d", bay.Idx)
		}
		if glassAt(l, bay.X+2, rows.End) {
			t.Errorf("the trim below bay %d", bay.Idx)
		}
	}
}
