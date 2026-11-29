package layouttest

import (
	"fmt"
	"reflect"
	"strings"

	"tuios-agent-floor/internal/scene/layout"
)

// Digest is everything of s a reader outside layout can see, as text: one fact
// a line, in a fixed order. It is layout's own golden digest (digest, in
// layout's golden_test.go), written again from what layout exports so the tests
// of other packages can pin an office; layout's tests hold the two to the same
// text. It prints nothing that varies between runs and an empty section for
// what s lacks.
func Digest(s *layout.Scene) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }

	line("BufW %d", s.BufW)
	line("BufH %d", s.BufH)
	line("Inner %v", s.Inner)
	line("TopMargin %d", s.TopMargin)
	line("Door %v", s.Door)
	line("DoorThreshold %v", s.DoorThreshold)
	line("Lane %v", s.Lane)

	// Approach geometry reads the mask and the reach set; without both (a
	// half-built floor) the lines that need them say so instead of panicking.
	routable := s.Walkable != nil && s.Reachable != nil

	line("HomeDesks %d", len(s.HomeDesks))
	for i, d := range s.HomeDesks {
		if !routable {
			line("desk %d at %v facing %v approach unroutable", i, d.At, d.Facing)
			continue
		}
		line("desk %d at %v facing %v approach %v", i, d.At, d.Facing, s.DeskApproach(d))
	}

	origins := deskOrigins(s)
	line("Waypoints %d", len(s.Waypoints))
	for i := range s.Waypoints {
		w := &s.Waypoints[i]
		name := "<none>"
		if w.Piece != nil {
			name = w.Piece.Name
		}
		foot, ok := s.SeatFoot(w)
		line("waypoint %d pos %v facing %v piece %s group %d hasgroup %t seatfoot %v %t",
			i, w.Pos, w.Facing, name, w.Group, w.HasGroup, foot, ok)
		for _, o := range origins {
			if !routable {
				line("  from %v unroutable", o)
				continue
			}
			line("  from %v stand %v approach %v", o, s.Stand(w, o), s.Approach(w, o))
		}
	}

	line("WanderZones %d", len(s.WanderZones))
	for i, z := range s.WanderZones {
		line("wander %d %v weight %d", i, z.Bounds, z.Weight)
	}

	line("Lamps %d", len(s.Lamps))
	for i, p := range s.Lamps {
		line("lamp %d %v", i, p)
	}

	line("WallPieces %d", len(s.WallPieces))
	for i, p := range s.WallPieces {
		line("wall %d axis %v visual %v clearrun %v jambs %v sortbands %v", i, p.Axis, p.Visual(), p.ClearRun(), p.Jambs(), p.SortBands())
	}

	fixtures := s.Fixtures()
	line("Fixtures %d", len(fixtures))
	for i := range fixtures {
		line("fixture %d %s", i, fixtureLine(&fixtures[i]))
	}

	line("Mask")
	b.WriteString(maskGrid(s))
	line("Reachable")
	b.WriteString(reachGrid(s))
	line("Routed")
	b.WriteString(routedAndCoarse(s))
	return b.String()
}

// deskOrigins is the first, middle and last desk's top-left: where the digest
// asks Stand and Approach to start from.
func deskOrigins(s *layout.Scene) []layout.Point {
	n := len(s.HomeDesks)
	if n == 0 {
		return nil
	}
	return []layout.Point{s.HomeDesks[0].At, s.HomeDesks[n/2].At, s.HomeDesks[n-1].At}
}

// fixtureLine is every exported field of f, by name, as text.
func fixtureLine(f *layout.Fixture) string {
	v := reflect.ValueOf(*f)
	t := v.Type()
	parts := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		if t.Field(i).IsExported() {
			parts = append(parts, t.Field(i).Name+"="+fmt.Sprint(v.Field(i).Interface()))
		}
	}
	return strings.Join(parts, " ")
}

// maskGrid is one line per mask row, '.' walkable and '#' blocked; nothing
// where s has no mask.
func maskGrid(s *layout.Scene) string {
	m := s.Walkable
	if m == nil {
		return ""
	}
	var b strings.Builder
	for y := range m.Height() {
		for x := range m.Width() {
			c := byte('#')
			if m.Walkable(x, y) {
				c = '.'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// reachGrid is one line per mask row, 'r' where Reachable reaches the pixel;
// nothing where s has no mask or no reach set.
func reachGrid(s *layout.Scene) string {
	m, r := s.Walkable, s.Reachable
	if m == nil || r == nil {
		return ""
	}
	var b strings.Builder
	for y := range m.Height() {
		for x := range m.Width() {
			c := byte('.')
			if r.Reaches(layout.Point{X: x, Y: y}) {
				c = 'r'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// routedAndCoarse is the mask's routed area and its coarse graph as route reads
// them: for every coarse cell, row by row, whether it is walkable, its anchor
// and its neighbors in step order. Nothing where s has no mask.
func routedAndCoarse(s *layout.Scene) string {
	m := s.Walkable
	if m == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%v\n", m.Routed())
	dims := layout.CellDims(m)
	fmt.Fprintf(&b, "Coarse %v\n", dims)
	for cy := range dims.H {
		for cx := range dims.W {
			fmt.Fprintf(&b, "cell %d,%d walkable %t anchor %v steps", cx, cy, layout.CellWalkable(m, cx, cy), layout.CellAnchor(m, cx, cy))
			for _, st := range m.Coarse().Neighbors(layout.Cell{X: cx, Y: cy}) {
				fmt.Fprintf(&b, " %d,%d,%t", st.Cell.X, st.Cell.Y, st.Diagonal)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}
