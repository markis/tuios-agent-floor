package blueprint

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// DeskDelta is how many desks a layout seats more (+) or fewer (-) than
// today's office, over the floor-panes it built.
type DeskDelta struct {
	Mean  float64 // the signed mean of (layout's desks - today's): a pane with one more and one with one fewer cancel
	Worst int     // the value furthest from 0 (the first, on a tie)
}

// firstSeats is how many desks FirstSeatsSame compares: the seats the first
// agents on a floor take.
const firstSeats = 6

// Closeness is how one layout's office compares with today's over a set of
// panes and floors. Every floor-pane where today's office lays out is one of
// Panes; each is exactly one of Unbuilt, Identical, FurnitureOnly, StopsDiffer
// or counted under one FirstPart kind, so those add up to Panes. A floor-pane
// where the layout builds an office and today's does not is not compared.
//
// DeskCountSame, DeskPlacesSame, DesksSame, FirstSeatsSame and StopsSame are
// not exclusive: each counts the built floor-panes where that part is today's,
// whatever else differs.
type Closeness struct {
	Layout        string
	Floors        []int
	Panes         int            // floor-panes compared: those where today's office lays out
	Unbuilt       int            // of those, the layout gave no office
	Identical     int            // layout.Differences found nothing
	FurnitureOnly int            // differences, all of the furniture kinds (see firstPart), and the stops today's
	StopsDiffer   int            // differences, all of the furniture kinds, but the stops not today's (see sameStops)
	FirstPart     map[string]int // the rest, by the kind of the first non-furniture difference
	// DeskCountSame is the built floor-panes with today's number of desks.
	DeskCountSame int
	// DeskPlacesSame is the built floor-panes whose desks stand at today's
	// places, facing today's ways, in whatever order.
	DeskPlacesSame int
	// DesksSame is the built floor-panes where every desk is today's, at its
	// place and facing its way, in today's order: each agent gets today's desk.
	DesksSame int
	// FirstSeatsSame is the built floor-panes whose first six desks are
	// today's first six, in today's order (where an office has fewer than six,
	// all its desks, so both have as many): the seats the first agents on the
	// floor take.
	FirstSeatsSame int
	// StopsSame is the built floor-panes whose stops are today's: the same
	// pieces agents walk to, as many of each, wherever they stand.
	StopsSame int
	DeskDelta DeskDelta // over the built floor-panes
	// WalkableAgree is, over the built floor-panes, the share of cells of the
	// floor's box (layout.FloorBoxIn: not the wall band, not the insets) that are
	// walkable in both offices or in neither. A floor-pane whose two masks differ
	// in size, or where either has none, agrees on none of its cells. Zero where
	// no floor-pane was built.
	WalkableAgree float64
}

// Yardstick is the office a layout is measured against, floor's on v; false
// where it lays out none. It is today's office (layout.Compute, seeded by the
// floor), which cmd/layoutdiff and the tests pass in: the program measures
// nothing, so it does not link today's office.
type Yardstick func(v layout.Viewport, floor int) (*layout.Scene, bool)

// Measure compares the layout called name, parsed against pack, with today's
// office for floors, over panes, in one pass; today is laid out with the same
// pack. A floor-pane is compared only where today's office lays out; where the
// layout then gives none it is Unbuilt and nothing else.
func Measure(pack *art.Pack, name string, floors []int, panes []layout.Viewport, today Yardstick) Closeness {
	return measure(func(v layout.Viewport, floor int) (*layout.Scene, bool) {
		return Scene(pack, name, v, floor, nil)
	}, today, name, floors, panes)
}

// measure is Measure with the layout's office given as a function, the seam
// the tests use.
func measure(scene, todays Yardstick, name string, floors []int, panes []layout.Viewport) Closeness {
	c := Closeness{Layout: name, Floors: slices.Clone(floors), FirstPart: map[string]int{}}
	var built, agree, cells, deskSum int
	for _, floor := range floors {
		for _, v := range panes {
			today, ok := todays(v, floor)
			if !ok {
				continue
			}
			c.Panes++
			got, ok := scene(v, floor)
			if !ok || got == nil {
				c.Unbuilt++
				continue
			}
			built++
			delta := len(got.HomeDesks) - len(today.HomeDesks)
			deskSum += delta
			if abs(delta) > abs(c.DeskDelta.Worst) {
				c.DeskDelta.Worst = delta
			}
			c.countSameDesks(today.HomeDesks, got.HomeDesks)
			stopsSame := sameStops(today, got)
			c.StopsSame += oneIf(stopsSame)
			t := walkableAgreement(v, today, got)
			agree += t.agree
			cells += t.cells
			diffs := layout.Differences(today, got)
			switch kind, furniture := firstPart(diffs); {
			case len(diffs) == 0:
				c.Identical++
			case furniture && stopsSame:
				c.FurnitureOnly++
			case furniture:
				c.StopsDiffer++
			default:
				c.FirstPart[kind]++
			}
		}
	}
	if built > 0 {
		c.DeskDelta.Mean = float64(deskSum) / float64(built)
	}
	if cells > 0 {
		c.WalkableAgree = float64(agree) / float64(cells)
	}
	return c
}

// countSameDesks counts where b, a layout's desks, are a, today's: their
// number, their places, all of them in order, and the first six in order.
func (c *Closeness) countSameDesks(a, b []layout.HomeDesk) {
	c.DeskCountSame += oneIf(len(a) == len(b))
	c.DeskPlacesSame += oneIf(sameDeskPlaces(a, b))
	c.DesksSame += oneIf(slices.Equal(a, b))
	c.FirstSeatsSame += oneIf(slices.Equal(a[:min(len(a), firstSeats)], b[:min(len(b), firstSeats)]))
}

// oneIf is 1 where ok, 0 where not.
func oneIf(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

// sameDeskPlaces is whether a and b are the same desks, each at its place and
// facing its way, in any order.
func sameDeskPlaces(a, b []layout.HomeDesk) bool {
	if len(a) != len(b) {
		return false
	}
	byPlace := func(d, e layout.HomeDesk) int {
		if n := cmp.Compare(d.At.Y, e.At.Y); n != 0 {
			return n
		}
		if n := cmp.Compare(d.At.X, e.At.X); n != 0 {
			return n
		}
		return cmp.Compare(d.Facing, e.Facing)
	}
	a, b = slices.Clone(a), slices.Clone(b)
	slices.SortFunc(a, byPlace)
	slices.SortFunc(b, byPlace)
	return slices.Equal(a, b)
}

// sameStops is whether a and b have the same stops: the same catalog pieces
// among their waypoints, as many of each, wherever they stand.
func sameStops(a, b *layout.Scene) bool { return maps.Equal(stops(a), stops(b)) }

// stops is how many of s's waypoints rest at each catalog piece, by its name.
func stops(s *layout.Scene) map[string]int {
	n := map[string]int{}
	for i := range s.Waypoints {
		n[pieceName(&s.Waypoints[i])]++
	}
	return n
}

// pieceName is the name of the catalog piece w rests at, or "" for none.
func pieceName(w *layout.Waypoint) string {
	if w.Piece == nil {
		return ""
	}
	return w.Piece.Name
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// tally is a count of cells in agreement out of a count of cells.
type tally struct{ agree, cells int }

// walkableAgreement is how many of the cells of v's floor box, in a's room, are
// walkable in both a and b or in neither, and how many cells the box has.
func walkableAgreement(v layout.Viewport, a, b *layout.Scene) tally {
	box, ok := layout.FloorBoxIn(a.Room(), v)
	if !ok {
		return tally{}
	}
	cells := box.W * box.H
	ma, mb := a.Walkable, b.Walkable
	if ma == nil || mb == nil || ma.Width() != mb.Width() || ma.Height() != mb.Height() {
		return tally{0, cells}
	}
	agree := 0
	for y := max(box.Y, 0); y < min(box.Bottom(), ma.Height()); y++ {
		for x := max(box.X, 0); x < min(box.Right(), ma.Width()); x++ {
			if ma.Walkable(x, y) == mb.Walkable(x, y) {
				agree++
			}
		}
	}
	return tally{agree, cells}
}

// The kinds of part that are furniture, as kindOf names them: what a layout
// file may draw differently from today's office without moving a desk, the lane,
// a zone, a wall or a lamp. Waypoints (Differences' "waypoint ..."), fixtures
// ("fixture ...", "extra fixture ...", "fixtures", "paint order of fixtures ...":
// today's part names, where "extra" and "paint" begin only fixtures' parts),
// the mask, the reach set and the routing graph. A "more ..." line, which counts
// what a section's cap held back, is of the section's kind. A floor-pane whose
// differences are all of these kinds is FurnitureOnly where its stops are
// today's and StopsDiffer where they are not.
const (
	kindWaypoint = "waypoint"
	kindFixture  = "fixture"
)

var furnitureKinds = []string{kindWaypoint, kindFixture, "mask", "reach set", "routing graph"}

// kindOf is the kind of part a Difference's Part names: its words without the
// numbers, grouped by what they describe. "desk 3" and "desk 3 approach" are
// "desk", but "desk count" is its own kind, as are "wander zone" (count or
// one), "wall piece count", "lamp"; a scalar is its own name ("Lane").
func kindOf(part string) string {
	words := strings.Fields(part)
	words = slices.DeleteFunc(words, func(w string) bool { return strings.Trim(w, "0123456789") == "" })
	if len(words) > 0 && words[0] == "more" {
		words = words[1:]
	}
	if len(words) == 0 {
		return part
	}
	switch words[0] {
	case "waypoint", "waypoints":
		return kindWaypoint
	case "fixture", "fixtures", "extra", "paint":
		return kindFixture
	case "desk", "desks":
		if len(words) == 2 && words[1] == "count" {
			return "desk count"
		}
		return "desk"
	case "wander":
		return "wander zone"
	case "lamp", "lamps":
		return "lamp"
	}
	return strings.Join(words, " ")
}

// firstPart is the kind of the first difference that is not furniture, and
// whether there is none and every difference is of a furniture kind. With no
// differences at all it is "" and false.
func firstPart(diffs []layout.Difference) (string, bool) {
	if len(diffs) == 0 {
		return "", false
	}
	for _, d := range diffs {
		if k := kindOf(d.Part); !slices.Contains(furnitureKinds, k) {
			return k, false
		}
	}
	return "", true
}

// Markdown is the report for several layouts: the lead and the method, as the
// caller states them, then two tables for each layout. Its output depends on
// nothing but its arguments.
func Markdown(cs []Closeness, lead, method string) string {
	var b strings.Builder
	b.WriteString("# How close the office files are to today's office\n\n")
	if lead = strings.TrimSpace(lead); lead != "" {
		b.WriteString(lead + "\n\n")
	}
	b.WriteString("## How it was measured\n\n")
	b.WriteString(strings.TrimSpace(method))
	b.WriteString("\n\n")
	for i := range cs {
		c := &cs[i]
		fmt.Fprintf(&b, "## %s\n\n", c.Layout)
		fmt.Fprintf(&b, "Measured on floors %s. %d floor-panes were compared; the layout built no office on %d of them.\n\n",
			floorList(c.Floors), c.Panes, c.Unbuilt)
		row := func(label string, n int) {
			fmt.Fprintf(&b, "| %s | %d | %s |\n", label, n, share(n, c.Panes))
		}
		b.WriteString("Each floor-pane is counted in exactly one row of this table.\n\n")
		b.WriteString("| Measure | Floor-panes | Share |\n|---|---:|---:|\n")
		row("identical", c.Identical)
		row("furniture only (the stops today's)", c.FurnitureOnly)
		row("stops differ (otherwise furniture only)", c.StopsDiffer)
		row("no office built", c.Unbuilt)
		for _, k := range slices.Sorted(maps.Keys(c.FirstPart)) {
			row(k, c.FirstPart[k])
		}
		b.WriteString("\nEach of these counts every floor-pane where that part is today's, whatever else differs.\n\n")
		b.WriteString("| Today's on | Floor-panes | Share |\n|---|---:|---:|\n")
		row("today's desk count", c.DeskCountSame)
		row("the desks at today's places, in any order", c.DeskPlacesSame)
		row("every desk at today's place, in today's order", c.DesksSame)
		row("the first six desks today's (the seats the first agents take)", c.FirstSeatsSame)
		row("the stops today's (the same pieces, as many of each)", c.StopsSame)
		fmt.Fprintf(&b, "\nDesks against today's, over the floor-panes built: mean %+.2f, worst %+d.\n", c.DeskDelta.Mean, c.DeskDelta.Worst)
		fmt.Fprintf(&b, "Walkable cells in agreement: %.1f%%.\n\n", 100*c.WalkableAgree)
	}
	return b.String()
}

func share(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(of))
}

func floorList(floors []int) string {
	if len(floors) == 0 {
		return "(none)"
	}
	parts := make([]string, len(floors))
	for i, f := range floors {
		parts[i] = strconv.Itoa(f)
	}
	return strings.Join(parts, ", ")
}
