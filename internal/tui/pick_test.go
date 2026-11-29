package tui

import (
	"image"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/text"
)

// Pointing at a figure and picking one with the keys: what is highlighted, and who is gone to.

// idOf is the id idleAt gives key.
func idOf(key string) agent.ID { return agent.FromParts("claude-code", key) }

// goer is a Live of whatever *at holds, which records the agents it is told to go to.
func goer(at **agent.Scene, went *[]agent.ID) Live {
	l := showing(at)
	l.Go = func(id agent.ID) { *went = append(*went, id) }
	return l
}

// threeAtDesks seats a, b and c at desks 2, 0 and 1 of the ground floor.
func threeAtDesks() *agent.Scene {
	return officeOf(idleAt("a", 0, 2), idleAt("b", 0, 0), idleAt("c", 0, 1))
}

const (
	testCols = 140
	testRows = 43
)

// cellOver is a cell where a click reaches id, the one under the feet of its figure.
func cellOver(t *testing.T, o *Office, id agent.ID) image.Point {
	t.Helper()
	for _, p := range o.hit.Placements {
		if p.ID != id {
			continue
		}
		r := o.e.FigureBounds(p)
		col, row := (r.Min.X+r.Max.X)/2, (r.Max.Y-1)/2
		if got, ok := hitTest(&o.hit, o.e.FigureBounds, col, row); !ok || got != id {
			t.Fatalf("the cell under %v at (%d,%d) are over %v, %v", id, col, row, got, ok)
		}
		return image.Pt(col, row)
	}
	t.Fatalf("%v is not on the floor", id)
	return image.Point{}
}

// badgeOf is the badge of id in f, nil for none.
func badgeOf(l *text.Layer, id agent.ID) *text.Badge {
	for i := range l.Badges {
		if l.Badges[i].Agent == id {
			return &l.Badges[i]
		}
	}
	return nil
}

// picked is the agents that Enter goes to after each of times presses of press, with a frame between.
func picked(o *Office, press PickKey, times int, went *[]agent.ID) []agent.ID {
	out := make([]agent.ID, 0, times)
	for range times {
		o.Pick(press)
		o.Paint(testCols, testRows, t0)
		*went = (*went)[:0]
		o.Pick(PickGo)
		out = append(out, *went...)
	}
	return out
}

func TestTabWalksTheFloorInDeskOrder(t *testing.T) {
	scene := threeAtDesks()
	var went []agent.ID
	o := liveOffice(t, goer(&scene, &went))
	o.Paint(testCols, testRows, t0)
	// Desks 0, 1, 2 are b, c, a; a fourth Tab goes round.
	if got, want := picked(o, PickNext, 4, &went), []agent.ID{idOf("b"), idOf("c"), idOf("a"), idOf("b")}; !slices.Equal(got, want) {
		t.Errorf("Tab picks %v, want %v", got, want)
	}
	if got, want := picked(o, PickPrev, 3, &went), []agent.ID{idOf("a"), idOf("c"), idOf("b")}; !slices.Equal(got, want) {
		t.Errorf("Shift+Tab picks %v, want %v", got, want)
	}
	o.Pick(PickClear)
	o.Paint(testCols, testRows, t0)
	went = nil
	o.Pick(PickGo)
	if len(went) != 0 {
		t.Errorf("Esc leaves %v picked", went)
	}
	if got := picked(o, PickPrev, 1, &went); !slices.Equal(got, []agent.ID{idOf("a")}) {
		t.Errorf("Shift+Tab from nothing picks %v, want the last desk's", got)
	}
}

func TestEnterGoesToThePicked(t *testing.T) {
	scene := threeAtDesks()
	var went []agent.ID
	o := liveOffice(t, goer(&scene, &went))
	o.Paint(testCols, testRows, t0)
	o.Pick(PickGo)
	if len(went) != 0 {
		t.Fatalf("Enter with nothing picked goes to %v", went)
	}
	o.Pick(PickNext)
	o.Pick(PickNext)
	o.Paint(testCols, testRows, t0)
	o.Pick(PickGo)
	if !slices.Equal(went, []agent.ID{idOf("c")}) {
		t.Errorf("Enter goes to %v, want the second desk's", went)
	}
}

func TestClickGoesAndPicks(t *testing.T) {
	scene := threeAtDesks()
	var went []agent.ID
	o := liveOffice(t, goer(&scene, &went))
	o.Paint(testCols, testRows, t0)
	c := cellOver(t, o, idOf("c"))
	o.Point(c.X, c.Y, false)
	if len(went) != 0 {
		t.Fatalf("motion goes to %v", went)
	}
	if f := o.Paint(testCols, testRows, t0); badgeOf(&f.Text, idOf("c")).Plate != normal.UI.TooltipTitle {
		t.Error("motion over a figure does not highlight it")
	}
	o.Point(c.X, c.Y, true)
	if !slices.Equal(went, []agent.ID{idOf("c")}) {
		t.Fatalf("a press goes to %v, want c", went)
	}
	// Off the figure, the pick is the highlight; Enter goes to it again.
	o.Point(0, 0, false)
	f := o.Paint(testCols, testRows, t0)
	if badgeOf(&f.Text, idOf("c")).Plate != normal.UI.TooltipTitle {
		t.Error("the clicked agent is not picked")
	}
	went = nil
	o.Pick(PickGo)
	if !slices.Equal(went, []agent.ID{idOf("c")}) {
		t.Errorf("Enter after a click goes to %v, want c", went)
	}
	// A press on empty floor goes nowhere and clears the hover.
	a := cellOver(t, o, idOf("a"))
	o.Point(a.X, a.Y, false)
	went = nil
	o.Point(0, 0, true)
	if len(went) != 0 {
		t.Errorf("a press on empty floor goes to %v", went)
	}
	f = o.Paint(testCols, testRows, t0)
	if p := badgeOf(&f.Text, idOf("a")).Plate; p == normal.UI.TooltipTitle {
		t.Error("the hover of a is there after a press elsewhere")
	}
}

// A figure walking in from the elevator is a figure like any: a press on it goes to
// its agent's pane.
func TestAClickOnAnArrivingFigureGoesToItsPane(t *testing.T) {
	walker := idleAt("walker", 0, 0)
	walker.ArrivedAt = new(t0)
	office := officeOf(walker)
	var went []agent.ID
	o := liveOffice(t, goer(&office, &went))
	o.m = clock.Full // a walk set off under Still takes no time
	if f := o.Paint(120, 39, t0.Add(300*time.Millisecond)); !f.OK {
		t.Fatal("no office")
	}
	if n := len(o.hit.Placements); n != 1 {
		t.Fatalf("%d figures, want the walker's", n)
	}
	fig := o.hit.Placements[0]
	if fig.Piece != art.Walking && fig.Piece != art.WalkingBack {
		t.Fatalf("premise: the arrival walks, but is drawn as %v", fig.Piece)
	}
	r := o.e.FigureBounds(fig)
	o.Point((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2/2, true)
	if !slices.Equal(went, []agent.ID{walker.ID}) {
		t.Errorf("a press on the walker goes to %v, want %v", went, walker.ID)
	}
}

// A figure walking out to the elevator is a figure like any: hover lights its badge, a
// press goes to its agent's pane, and Tab picks it.
func TestAFigureWalkingOutIsHoveredAndPicked(t *testing.T) {
	leaver := idleAt("leaver", 0, 0)
	leaver.ExitingAt = new(t0)
	office := officeOf(leaver)
	var went []agent.ID
	o := liveOffice(t, goer(&office, &went))
	o.m = clock.Full // an exit set off under Still takes no time
	at := t0.Add(2 * time.Second)
	if f := o.Paint(testCols, testRows, at); !f.OK {
		t.Fatal("no office")
	}
	if n := len(o.hit.Placements); n != 1 {
		t.Fatalf("%d figures, want the leaver's", n)
	}
	if p := o.hit.Placements[0].Piece; p != art.Walking && p != art.WalkingBack {
		t.Fatalf("premise: the leaver walks, but is drawn as %v", p)
	}
	c := cellOver(t, o, leaver.ID)
	o.Point(c.X, c.Y, false)
	if f := o.Paint(testCols, testRows, at); badgeOf(&f.Text, leaver.ID).Plate != normal.UI.TooltipTitle {
		t.Error("motion over the leaver does not highlight it")
	}
	o.Point(c.X, c.Y, true)
	if !slices.Equal(went, []agent.ID{leaver.ID}) {
		t.Errorf("a press on the leaver goes to %v, want %v", went, leaver.ID)
	}
	o.Point(0, 0, false)
	o.Pick(PickClear)
	o.Paint(testCols, testRows, at)
	o.Pick(PickNext)
	o.Paint(testCols, testRows, at)
	went = nil
	o.Pick(PickGo)
	if !slices.Equal(went, []agent.ID{leaver.ID}) {
		t.Errorf("Tab then Enter goes to %v, want the leaver %v", went, leaver.ID)
	}
}

// dwells is whether piece is a figure resting away from its desk, or seated where
// an idle agent at its desk is not.
func dwells(piece art.Piece) bool {
	return slices.Contains([]art.Piece{art.BackCouch, art.SideSeated, art.Standing, art.HoldingCoffee, art.Seated}, piece)
}

// A figure resting away from its desk is a figure like any: a press on it goes to its
// agent's pane, and it has its badge.
func TestAClickOnADwellerGoesToItsPane(t *testing.T) {
	slots := make([]*agent.Slot, 0, 8)
	for i := range 8 {
		slots = append(slots, idleAt(string(rune('a'+i)), 0, i))
	}
	office := officeOf(slots...)
	var went []agent.ID
	o := liveOffice(t, goer(&office, &went))
	o.m = clock.Full // under Still no trip sets off
	for at := t0; !at.After(t0.Add(150 * time.Second)); at = at.Add(250 * time.Millisecond) {
		if f := o.Paint(testCols, testRows, at); !f.OK {
			t.Fatal("no office")
		}
		if n := len(o.hit.Placements); n != 8 {
			t.Fatalf("%d figures, want 8", n)
		}
		i := slices.IndexFunc(o.hit.Placements, func(p figure.Placement) bool { return dwells(p.Piece) })
		if i < 0 {
			continue
		}
		id := o.hit.Placements[i].ID
		c := cellOver(t, o, id)
		o.Point(c.X, c.Y, true)
		if !slices.Equal(went, []agent.ID{id}) {
			t.Errorf("a press on the dweller goes to %v, want %v", went, id)
		}
		if badgeOf(&o.hit.Text, id) == nil {
			t.Errorf("the dweller %v has no badge", id)
		}
		return
	}
	t.Fatal("premise: nobody rested away from their desk in 150 s")
}

func TestTheHighlightedBadgeIsInverted(t *testing.T) {
	scene := threeAtDesks()
	o := liveOffice(t, showing(&scene))
	plain := o.Paint(testCols, testRows, t0)
	plain.Text = plain.Text.Clone()
	check := func(what string, lit agent.ID) {
		t.Helper()
		f := o.Paint(testCols, testRows, t0)
		for _, b := range plain.Text.Badges {
			got := *badgeOf(&f.Text, b.Agent)
			want := b
			if b.Agent == lit {
				want.Plate, want.Name.Ink = normal.UI.TooltipTitle, normal.UI.TooltipBg
			}
			if got != want {
				t.Errorf("%s: the badge of %v is %+v, want %+v", what, b.Agent, got, want)
			}
		}
	}
	check("nothing picked", 0)
	o.Pick(PickNext)
	check("picked", idOf("b"))
	a := cellOver(t, o, idOf("a"))
	o.Point(a.X, a.Y, false)
	check("hovered over the pick", idOf("a"))
	o.Point(0, 0, false)
	check("hover gone", idOf("b"))
	// What the engine drew is not changed by it: the next frame of nothing picked is plain.
	o.Pick(PickClear)
	check("cleared", 0)
}

func TestAGoneAgentDropsItsHighlight(t *testing.T) {
	noHighlight := func(t *testing.T, o *Office, went *[]agent.ID) {
		t.Helper()
		f := o.Paint(testCols, testRows, t0)
		for _, b := range f.Text.Badges {
			if b.Plate == normal.UI.TooltipTitle {
				t.Errorf("the badge of %v is highlighted without the picked agent on the floor", b.Agent)
			}
		}
		o.Pick(PickGo)
		if len(*went) != 0 {
			t.Errorf("Enter goes to %v, whose figure is not shown", *went)
		}
	}
	// pickA is an office of a on the ground floor, a picked, and what it shows.
	pickA := func(t *testing.T) (**agent.Scene, *Office, *[]agent.ID) {
		t.Helper()
		scene := officeOf(idleAt("a", 0, 0), idleAt("b", 1, 0))
		went := new([]agent.ID)
		o := liveOffice(t, goer(&scene, went))
		o.Paint(testCols, testRows, t0)
		o.Pick(PickNext) // a, the ground floor's
		if f := o.Paint(testCols, testRows, t0); badgeOf(&f.Text, idOf("a")).Plate != normal.UI.TooltipTitle {
			t.Fatal("a is not picked")
		}
		return &scene, o, went
	}

	t.Run("floor key", func(t *testing.T) {
		_, o, went := pickA(t)
		o.Step(1) // to the floor of b
		noHighlight(t, o, went)
		// It does not come back with the floor.
		o.Step(-1)
		if f := o.Paint(testCols, testRows, t0); badgeOf(&f.Text, idOf("a")).Plate == normal.UI.TooltipTitle {
			t.Error("the pick came back with its floor")
		}
	})
	t.Run("exit", func(t *testing.T) {
		at, o, went := pickA(t)
		*at = officeOf(idleAt("b", 1, 0), idleAt("c", 0, 0)) // a left; c has its desk
		noHighlight(t, o, went)
		*at = officeOf(idleAt("a", 0, 0), idleAt("b", 1, 0)) // a comes back
		if f := o.Paint(testCols, testRows, t0); badgeOf(&f.Text, idOf("a")).Plate == normal.UI.TooltipTitle {
			t.Error("the pick came back with its agent")
		}
	})
	t.Run("re-seat", func(t *testing.T) {
		at, o, went := pickA(t)
		*at = officeOf(idleAt("a", 1, 1), idleAt("b", 1, 0), idleAt("c", 0, 0)) // a is seated on another floor
		noHighlight(t, o, went)
	})
}

// While the terminal is too small for an office, nothing is picked or pointed at: Enter and a
// click go nowhere, and the pick does not come back with the office.
func TestAHiddenOfficePicksNobody(t *testing.T) {
	scene := threeAtDesks()
	var went []agent.ID
	o := liveOffice(t, goer(&scene, &went))
	o.Paint(testCols, testRows, t0)
	c := cellOver(t, o, idOf("c"))
	o.Pick(PickNext)
	o.Paint(10, 5, t0) // too small for an office
	o.Pick(PickGo)
	o.Point(c.X, c.Y, true)
	if len(went) != 0 {
		t.Fatalf("Enter or a click goes to %v while no office is drawn", went)
	}
	o.Paint(testCols, testRows, t0)
	o.Pick(PickGo)
	if len(went) != 0 {
		t.Errorf("the pick came back with the office: %v", went)
	}
}
