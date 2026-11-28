package layout

import "testing"

func TestTheBoardPanelIsTheNeonSignOffTheInsets(t *testing.T) {
	insets := Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}
	for _, v := range []Viewport{Full(240, 144), {Size: Size{240, 144}, Insets: insets}} {
		s := mustCompute(t, v, nil, 0)
		want := Bounds{s.Inner.X + NeonPanelX, s.Inner.Y + NeonPanelY, NeonPanelW, NeonPanelH}
		if got := s.BoardPanel(); got != want {
			t.Errorf("%+v: panel %v, want %v", v, got, want)
		}
	}
}

// The text area is the inside of the insets, open to the largest coordinate past a
// side no inset covers, where text runs on into the host's own margin.
func TestTheTextAreaIsTheInnerOpenPastAnUncoveredSide(t *testing.T) {
	for _, tc := range []struct {
		insets Insets
		want   func(inner Bounds) Bounds
	}{
		{Insets{}, func(Bounds) Bounds { return Bounds{0, 0, 65535, 65535} }},
		{Insets{Top: 7, Right: 3, Bottom: 5, Left: 9}, func(in Bounds) Bounds { return in }},
		{Insets{Top: 7, Left: 9}, func(in Bounds) Bounds { return Bounds{in.X, in.Y, 65535 - in.X, 65535 - in.Y} }},
		{Insets{Right: 3}, func(in Bounds) Bounds { return Bounds{in.X, in.Y, in.W, 65535 - in.Y} }},
		{Insets{Bottom: 5}, func(in Bounds) Bounds { return Bounds{in.X, in.Y, 65535 - in.X, in.H} }},
	} {
		s := mustCompute(t, Viewport{Size: Size{240, 144}, Insets: tc.insets}, nil, 0)
		if got, want := s.TextArea(), tc.want(s.Inner); got != want {
			t.Errorf("insets %+v, inner %v: text area %v, want %v", tc.insets, s.Inner, got, want)
		}
	}
}

func TestTheNeonTableKeepsTheInteriorInsideTheFrame(t *testing.T) {
	if NeonPanelInnerW <= 0 || NeonPanelInnerW >= NeonPanelW || NeonPanelInnerH <= 0 || NeonPanelInnerH >= NeonPanelH {
		t.Errorf("interior %dx%d is not a strict part of the frame %dx%d",
			NeonPanelInnerW, NeonPanelInnerH, NeonPanelW, NeonPanelH)
	}
}

// The indicator's cell is the one over the door, clear of the door itself.
func TestTheFloorIndicatorSitsInTheCellOverTheDoor(t *testing.T) {
	for _, c := range census(t) {
		s := c.s
		ind, door := s.FloorIndicator(), s.DoorRect()
		if ind.X != door.X || ind.W != door.W || ind.H != CellRows {
			t.Errorf("%dx%d: indicator %v over door %v", s.BufW, s.BufH, ind, door)
		}
		if ind.Bottom() > door.Y || ind.Y < s.Inner.Y || (ind.Y-s.Inner.Y)%CellRows != 0 {
			t.Errorf("%dx%d: indicator %v is off the cell grid or the door", s.BufW, s.BufH, ind)
		}
	}
}

// The window panes are the glass of every bay, left to right, inside the wall
// band and clear of the door.
func TestWindowPanesAreTheBaysGlassLeftToRight(t *testing.T) {
	met := 0
	for _, c := range census(t) {
		s := c.s
		panes := s.WindowPanes()
		bays := s.WindowBays()
		if len(panes) != len(bays) {
			t.Fatalf("%dx%d: %d panes for %d bays", s.BufW, s.BufH, len(panes), len(bays))
		}
		door := s.DoorRect()
		for i, p := range panes {
			met++
			if want := bays[i].GlassBox(WindowRows(officeRoom(), s.WallBandH())); p != want {
				t.Errorf("%dx%d pane %d: %v, want %v", s.BufW, s.BufH, i, p, want)
			}
			if i > 0 && p.X < panes[i-1].Right() {
				t.Errorf("%dx%d: pane %d is not right of pane %d", s.BufW, s.BufH, i, i-1)
			}
			if p.Bottom() > s.WallBandH() || p.Overlaps(door) {
				t.Errorf("%dx%d: pane %v leaves the band or meets the door", s.BufW, s.BufH, p)
			}
		}
	}
	if met == 0 {
		t.Error("the census met no window")
	}
}
