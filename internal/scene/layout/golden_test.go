package layout

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"tuios-office/internal/scene/art"
)

var update = flag.Bool("update", false, "rewrite testdata/floors.golden")

const goldenPath = "testdata/floors.golden"

// goldenViewports is the pane sizes the record covers.
var goldenViewports = []Viewport{
	Full(100, 80),
	Full(168, 116),
	Full(226, 150),
	Full(192, 158),
	Full(300, 200),
	Full(MinSize().W, MinSize().H),
	{Size: Size{226, 150}, Insets: Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
}

const goldenFloors = 10

// digest is everything of s a reader outside layout can see, as text: one fact a
// line, in a fixed order. It prints nothing that varies between runs (no
// pointer, no map order) and prints an empty section for what s lacks.
func digest(s *Scene) string {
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
		line("wall %d axis %v visual %v clearrun %v jambs %v sortbands %v",
			i, p.Axis, p.Visual(), p.ClearRun(), p.Jambs(), p.SortBands())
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
	return b.String()
}

// maskGrid is one line per mask row, '.' walkable and '#' blocked; nothing
// where s has no mask.
func maskGrid(s *Scene) string {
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
func reachGrid(s *Scene) string {
	m, r := s.Walkable, s.Reachable
	if m == nil || r == nil {
		return ""
	}
	var b strings.Builder
	for y := range m.Height() {
		for x := range m.Width() {
			c := byte('.')
			if r.Reaches(Point{x, y}) {
				c = 'r'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// deskOrigins is the first, middle and last desk's top-left: where the digest
// asks Stand and Approach to start from.
func deskOrigins(s *Scene) []Point {
	n := len(s.HomeDesks)
	if n == 0 {
		return nil
	}
	return []Point{s.HomeDesks[0].At, s.HomeDesks[n/2].At, s.HomeDesks[n-1].At}
}

// fixtureLine is every exported field of f, by name, in declaration order.
func fixtureLine(f *Fixture) string {
	v := reflect.ValueOf(*f)
	t := v.Type()
	var parts []string
	for i := range t.NumField() {
		if !t.Field(i).IsExported() {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s=%v", t.Field(i).Name, v.Field(i).Interface()))
	}
	return strings.Join(parts, " ")
}

func TestTodaysFloorsAreTheGoldenOnes(t *testing.T) {
	var lines []string
	digests := map[string]string{}
	for _, v := range goldenViewports {
		for floor := range goldenFloors {
			key := fmt.Sprintf("%v floor %d", v, floor)
			s, ok := Compute(v, nil, FloorSeed(floor))
			if !ok {
				lines = append(lines, key+" none")
				continue
			}
			d := digest(s)
			digests[key] = d
			lines = append(lines, fmt.Sprintf("%s %x", key, sha256.Sum256([]byte(d))))
		}
	}
	got := strings.Join(lines, "\n") + "\n"

	if *update {
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("no golden record (run with -update to write it): %v", err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(lines) {
		t.Fatalf("golden has %d lines, today's floors give %d", len(want), len(lines))
	}
	for i, l := range lines {
		if l == want[i] {
			continue
		}
		key := strings.TrimSuffix(l[:strings.LastIndex(l, " ")], " ")
		path := filepath.Join(t.TempDir(), "digest.txt")
		if d, ok := digests[key]; ok {
			_ = os.WriteFile(path, []byte(d), 0o644)
		}
		t.Errorf("line %d differs:\n got  %s\n want %s\nfull digest of %q written to %s", i+1, l, want[i], key, path)
	}
}

func computedFloor(t *testing.T) *Scene {
	t.Helper()
	s, ok := Compute(Full(226, 150), nil, FloorSeed(0))
	if !ok {
		t.Fatal("floor 0 at 226x150 does not lay out")
	}
	return s
}

func TestTheDigestSeesAMovedDesk(t *testing.T) {
	base := digest(computedFloor(t))
	if base != digest(computedFloor(t)) {
		t.Fatal("digest of the same floor differs between runs")
	}

	moved := computedFloor(t)
	moved.HomeDesks[0].At.X++
	if digest(moved) == base {
		t.Error("digest does not see a desk moved one column")
	}

	flipped := computedFloor(t)
	m := flipped.Walkable
	b := NewMaskBuilder(m.Width(), m.Height(), m.Routed())
	for y := range m.Height() {
		for x := range m.Width() {
			if !m.Walkable(x, y) {
				b.MarkBlocked(x, y, 1, 1, 0)
			}
		}
	}
	// flip the first open cell
	for y := range m.Height() {
		if x := firstOpen(m, y); x >= 0 {
			b.MarkBlocked(x, y, 1, 1, 0)
			break
		}
	}
	flipped.Walkable = b.Freeze()
	if digest(flipped) == base {
		t.Error("digest does not see a mask cell flipped")
	}

	repieced := computedFloor(t)
	for i := range repieced.Waypoints {
		if other := otherPiece(repieced, i); other != nil {
			repieced.Waypoints[i].Piece = other
			break
		}
	}
	if digest(repieced) == base {
		t.Error("digest does not see a waypoint's piece changed")
	}
}

func firstOpen(m *Mask, y int) int {
	for x := range m.Width() {
		if m.Walkable(x, y) {
			return x
		}
	}
	return -1
}

// otherPiece is a piece of another waypoint that differs from waypoint i's.
func otherPiece(s *Scene, i int) *art.Furniture {
	for j := range s.Waypoints {
		if p := s.Waypoints[j].Piece; p != nil && p != s.Waypoints[i].Piece {
			return p
		}
	}
	return nil
}

func TestTheDigestOfAHalfBuiltFloorPrintsEmptySections(t *testing.T) {
	s := computedFloor(t)
	s.WanderZones, s.Lamps, s.Reachable = nil, nil, nil
	s.Walkable = nil
	s.Lounge = nil
	d := digest(s)
	for _, want := range []string{"WanderZones 0\n", "Lamps 0\n", "Mask\nReachable\n"} {
		if !strings.Contains(d, want) {
			t.Errorf("digest of a half-built floor lacks %q", want)
		}
	}

	empty := &Scene{}
	if got := digest(empty); !strings.Contains(got, "Waypoints 0\n") || !strings.Contains(got, "Fixtures ") {
		t.Errorf("digest of an empty scene is %q", got)
	}
}

func TestTheDigestPrintsEveryExportedFixtureField(t *testing.T) {
	line := fixtureLine(&Fixture{})
	for f := range reflect.TypeFor[Fixture]().Fields() {
		if f.IsExported() && !strings.Contains(line, f.Name+"=") {
			t.Errorf("the digest does not print Fixture.%s", f.Name)
		}
	}
}
