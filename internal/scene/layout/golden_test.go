package layout

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tuios-office/internal/scene/art"
)

// The records: floors.golden holds one SHA-256 of digest per viewport and floor
// for a few chosen viewports; floors-sweep.golden one SHA-256 per viewport, over
// its ten floors' digests, for a grid of viewports across the sizes an office
// lays out at.
//
// On a mismatch the failing floor's (or viewport's) full digest is written to a
// fresh directory (named in the failure, kept after the test). To get the other
// side, check out the commit before the change and run the tests with
// FLOORS_DIGEST_DIR=<dir>: they then write every floor's full digest into <dir>,
// one file per viewport and floor, the sweep's in a directory per viewport
// under <dir>/sweep, whether or not it matches. Diff the two directories.
var update = flag.Bool("update", false, "rewrite the golden records in testdata")

const (
	goldenPath      = "testdata/floors.golden"
	sweepGoldenPath = "testdata/floors-sweep.golden"
)

// goldenViewports is the pane sizes the record covers.
var goldenViewports = []Viewport{
	Full(100, 80),
	Full(168, 116),
	Full(226, 150),
	Full(192, 158),
	Full(300, 200),
	Full(MinSize().W, MinSize().H),
	{Size: Size{226, 150}, Insets: Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
	// The reference images' panes (100x40, 168x59 and 226x75 cells plus the
	// footer's row); 168x116 is above.
	Full(100, 78),
	Full(226, 148),
}

func TestTheGoldenRecordHoldsTheReferenceSizes(t *testing.T) {
	for _, want := range []Viewport{Full(100, 78), Full(168, 116), Full(226, 148)} {
		if !slices.Contains(goldenViewports, want) {
			t.Errorf("goldenViewports lacks the reference size %v", want)
		}
	}
}

const goldenFloors = 10

// The sweep's grid: every sweepStepW-th width from MinSize's to sweepMaxW,
// crossed with every sweepStepH-th height from MinSize's to sweepMaxH. Each step
// is prime to the pod grid's stride on its axis (52 px a column, 36 a row) and
// to the other, so the sizes meet the pods at every phase.
const (
	sweepStepW, sweepMaxW = 7, 320
	sweepStepH, sweepMaxH = 11, 220
)

// sweepExtras are sizes off the grid the sweep holds too: floors whose corridor
// flower's spot lies within a plant's clearance of the pantry counter, which the
// plants settle blind to.
var sweepExtras = []Size{{75, 80}, {96, 45}}

// sweepViewports is the sweep's viewports: the grid, then each extra not on it.
func sweepViewports() []Viewport {
	least := MinSize()
	var vs []Viewport
	onGrid := map[Size]bool{}
	for w := least.W; w <= sweepMaxW; w += sweepStepW {
		for h := least.H; h <= sweepMaxH; h += sweepStepH {
			vs = append(vs, Full(w, h))
			onGrid[Size{w, h}] = true
		}
	}
	for _, size := range sweepExtras {
		if !onGrid[size] {
			vs = append(vs, Full(size.W, size.H))
		}
	}
	return vs
}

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
	line("Routed")
	b.WriteString(routedAndCoarse(s))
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

// routedAndCoarse is the mask's routed area and its coarse graph as route reads
// them: for every coarse cell, row by row, whether it is walkable, its anchor
// and its neighbors in step order. The graph's per-cell pixel pieces are
// unexported and not printed directly; the walkable flag and the anchor are
// derived from them. Nothing where s has no mask.
func routedAndCoarse(s *Scene) string {
	m := s.Walkable
	if m == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%v\n", m.Routed())
	dims := CellDims(m)
	fmt.Fprintf(&b, "Coarse %v\n", dims)
	for cy := range dims.H {
		for cx := range dims.W {
			fmt.Fprintf(&b, "cell %d,%d walkable %t anchor %v steps", cx, cy, CellWalkable(m, cx, cy), CellAnchor(m, cx, cy))
			for _, st := range m.Coarse().Neighbors(Cell{cx, cy}) {
				fmt.Fprintf(&b, " %d,%d,%t", st.Cell.X, st.Cell.Y, st.Diagonal)
			}
			b.WriteByte('\n')
		}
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
			if dir := os.Getenv("FLOORS_DIGEST_DIR"); dir != "" {
				name := fileKey(key) + ".txt"
				if err := os.WriteFile(filepath.Join(dir, name), []byte(d), 0o644); err != nil {
					t.Fatalf("writing %s: %v", name, err)
				}
			}
			lines = append(lines, fmt.Sprintf("%s %x", key, sha256.Sum256([]byte(d))))
		}
	}
	checkGolden(t, goldenPath, lines, digests)
}

func TestTodaysFloorsAcrossTheSweepAreTheGoldenOnes(t *testing.T) {
	viewports := sweepViewports()
	lines := make([]string, 0, len(viewports))
	digests := map[string]string{}
	for _, v := range viewports {
		key := fmt.Sprint(v)
		var all strings.Builder
		for floor := range goldenFloors {
			d := "none\n"
			if s, ok := Compute(v, nil, FloorSeed(floor)); ok {
				d = digest(s)
			}
			fmt.Fprintf(&all, "floor %d\n%s", floor, d)
			if dir := os.Getenv("FLOORS_DIGEST_DIR"); dir != "" {
				sub := filepath.Join(dir, "sweep", fileKey(key))
				if err := os.MkdirAll(sub, 0o755); err != nil {
					t.Fatal(err)
				}
				name := filepath.Join(sub, fmt.Sprintf("floor_%d.txt", floor))
				if err := os.WriteFile(name, []byte(d), 0o644); err != nil {
					t.Fatalf("writing %s: %v", name, err)
				}
			}
		}
		digests[key] = all.String()
		lines = append(lines, fmt.Sprintf("%s %x", key, sha256.Sum256([]byte(all.String()))))
	}
	checkGolden(t, sweepGoldenPath, lines, digests)
}

// fileKey is a record key fit to name a file: "{{75 80} {0 0 0 0}} floor 3" is
// "75_80_0_0_0_0_floor_3".
func fileKey(key string) string {
	return strings.NewReplacer(" ", "_", "{", "", "}", "").Replace(key)
}

// checkGolden holds lines, one "<key> <hash>" each, to the record at path, or
// rewrites the record under -update. digests is the full digest behind each key.
func checkGolden(t *testing.T, path string, lines []string, digests map[string]string) {
	t.Helper()
	got := strings.Join(lines, "\n") + "\n"
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no golden record %s (run with -update to write it): %v", path, err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(lines) {
		t.Fatalf("%s has %d lines, today's floors give %d", path, len(want), len(lines))
	}
	for i, l := range lines {
		if l == want[i] {
			continue
		}
		key := strings.TrimSuffix(l[:strings.LastIndex(l, " ")], " ")
		reportMismatch(t, i+1, l, want[i], key, digests)
	}
}

// reportMismatch fails t for golden line n, keeping the full digest of the
// floor that differs in a directory that outlives the test.
func reportMismatch(t *testing.T, n int, got, want, key string, digests map[string]string) {
	t.Helper()
	msg := fmt.Sprintf("line %d differs:\n got  %s\n want %s\n", n, got, want)
	if d, ok := digests[key]; ok {
		dir, err := os.MkdirTemp("", "floors-digest-*")
		if err == nil {
			path := filepath.Join(dir, "digest.txt")
			if err = os.WriteFile(path, []byte(d), 0o644); err == nil {
				msg += fmt.Sprintf("full digest of %q written to %s\n", key, path)
			}
		}
		if err != nil {
			t.Errorf("could not write the full digest of %q: %v", key, err)
		}
	}
	msg += "to diff against the other side: check out the commit before the change and run this test with " +
		"FLOORS_DIGEST_DIR=<dir> (an existing directory); it writes every floor's digest there, " +
		"the sweep's in a directory per viewport under <dir>/sweep"
	t.Error(msg)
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

// sameOpenOtherRouted is a copy of m with the same open pixels and a routed area
// moved by one coarse cell.
func sameOpenOtherRouted(m *Mask) *Mask {
	r := m.Routed()
	r.X += CoarseCellSize
	r.W -= CoarseCellSize
	b := NewMaskBuilder(m.Width(), m.Height(), r)
	for y := range m.Height() {
		for x := range m.Width() {
			if !m.Walkable(x, y) {
				b.MarkBlocked(x, y, 1, 1, 0)
			}
		}
	}
	return b.Freeze()
}

func TestTheDigestSeesEverySection(t *testing.T) {
	base := digest(computedFloor(t))
	cases := map[string]func(*Scene){
		"routed area":    func(s *Scene) { s.Walkable = sameOpenOtherRouted(s.Walkable) },
		"wander weight":  func(s *Scene) { s.WanderZones[0].Weight++ },
		"lamp":           func(s *Scene) { s.Lamps[0].X++ },
		"waypoint group": func(s *Scene) { s.Waypoints[0].Group++ },
		"lane":           func(s *Scene) { s.Lane.X++ },
		"fixture field": func(s *Scene) {
			// Fixtures() is rebuilt from the scene, so move what it reads.
			s.Plants[0].Pos.X++
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := computedFloor(t)
			if name == "fixture field" && len(s.Plants) == 0 {
				t.Skip("floor has no plants")
			}
			mutate(s)
			if digest(s) == base {
				t.Errorf("digest does not see a change to %s", name)
			}
		})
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
