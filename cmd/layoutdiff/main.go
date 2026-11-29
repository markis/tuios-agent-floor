// Command layoutdiff measures how close the built-in layouts' offices are to
// today's (layout.Compute) and writes the counts as a document: a lead that
// sums them up, the method, a table for each office file over the sweep's
// panes, and a table of desk counts at a dozen panes larger than the sweep.
//
//	layoutdiff [--full] [--out docs/office-files-differences.md]
//
// Without --out the document goes to standard output. --full takes the lift
// sweep's full form of panes, which takes minutes; the short form takes seconds.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"strconv"
	"strings"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world"
)

var errUsage = errors.New("usage: layoutdiff [--full] [--out file.md]")

// measured is what the command measures: each office file against the floor of
// today's office it draws. open-floor is left out: it is a different office by
// design, not today's drawn as a file.
var measured = []struct {
	name   string
	floors []int
}{
	{"office-standard", []int{0}},
	{"office-senior", []int{1}},
	{"office-open-plan", []int{2}},
	{"office-lounge", []int{3}},
	{"office-dense", []int{4}},
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "layoutdiff:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("layoutdiff", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	full := flags.Bool("full", false, "measure the sweep's full form of panes")
	out := flags.String("out", "", "write the document here instead of to standard output")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if flags.NArg() != 0 {
		return errUsage
	}
	panes, form := layouttest.ShortPanes(), "short"
	if *full {
		panes, form = layouttest.FullPanes(), "full"
	}
	office, err := world.Load("office")
	if err != nil {
		return fmt.Errorf("loading the office theme: %w", err)
	}
	pack := office.Pack
	var cs []blueprint.Closeness
	for _, m := range measured {
		cs = append(cs, blueprint.Measure(pack, m.name, m.floors, panes, todaysOffice(pack)))
	}
	large := measureLarge(pack)
	lead, err := summary(pack, cs, large)
	if err != nil {
		return err
	}
	text := blueprint.Markdown(cs, lead, method(pack, form, len(panes))) + largeMarkdown(large)
	if *out == "" {
		if _, err := io.WriteString(stdout, text); err != nil {
			return fmt.Errorf("printing the document: %w", err)
		}
		return nil
	}
	text += keptFrom(*out)
	//nolint:gosec // a document anyone may read, at the path the caller asked for
	if err := os.WriteFile(*out, []byte(text), 0o644); err != nil {
		return fmt.Errorf("writing the document: %w", err)
	}
	return nil
}

// handWritten is the line above the part of the document a person writes. The
// command measures everything above it, and keeps everything from it down, so
// writing the numbers again leaves the prose alone.
const handWritten = "<!-- hand-written: layoutdiff keeps this line and everything below it -->"

// keptFrom is what path holds from the handWritten line down, the line
// included and a newline before it; empty where path holds no such line.
func keptFrom(path string) string {
	old, err := os.ReadFile(path) //nolint:gosec // the path the caller asked the document written to
	if err != nil {
		return ""
	}
	_, kept, found := strings.Cut(string(old), handWritten)
	if !found {
		return ""
	}
	return handWritten + kept
}

// method says how the numbers were taken, of the office pack.
func method(pack *art.Pack, form string, panes int) string {
	least := layout.MinSize(pack)
	every := ""
	if form == "short" {
		every = ", every fifth of them"
	}
	paragraphs := []string{
		fmt.Sprintf("Each layout's office is built at %d panes, the %s form of the lift sweep's panes: the nine golden panes, "+
			"then the sweep's grid of panes (widths from %d in steps of 7 to 320, heights from %d in steps of 11 to 220, "+
			"and two sizes off it, 75x80 and 96x45)%s. Each pane is built for each floor named under the layout, with "+
			"today's office (layout.Compute, seeded by the floor) beside it. A floor-pane is compared only where today's "+
			"office lays out there; where the layout then gives no office it counts as \"no office built\" and nothing else.",
			panes, form, least.W, least.H, every),
		"In each layout's first table every floor-pane is counted once. Two offices are \"identical\" when " +
			"layout.Differences finds nothing: the desks, waypoints, lists, mask, reach set, routing graph and fixtures all " +
			"agree in what the rest of the program reads and the painter draws. They are \"furniture only\" when every " +
			"difference is of one of the furniture kinds (waypoints, fixtures, the mask, the reach set or the routing graph), " +
			"so the desks, lane, wander zones, walls and lamps agree, and the stops are today's: the waypoints rest at the " +
			"same catalog pieces, as many of each, wherever they stand. Where every difference is of those kinds but the " +
			"stops are not today's (a stop missing, repeated, or another piece) the floor-pane counts as \"stops differ\". " +
			"Every other floor-pane is counted under the kind of its first difference that is not furniture (desk count, " +
			"desk, lamp, wander zone, wall piece count, and so on), whatever else differs there.",
		"The second table counts, over the same floor-panes, where one part is today's, whatever else differs: the desk " +
			"count; the desks' places (each desk at one of today's places, facing today's way, in any order); every desk at " +
			"today's place in today's order, so each agent gets today's desk; the first six desks in today's order (all the " +
			"desks where an office has fewer), the seats the first agents on a floor take; and the stops.",
		"Desks against today's is the mean of the layout's desk count minus today's over the floor-panes the layout " +
			"built, a signed mean, so a pane with one desk more and one with one fewer cancel, and the value furthest from " +
			"zero. Walkable cells in agreement is, over the same floor-panes, the share of the cells in the floor's box (not " +
			"its wall band or insets) that are walkable in both offices or in neither; a floor-pane whose masks differ in size " +
			"agrees on none of its cells. A floor-pane where a file builds an office and today's office does not is not compared.",
	}
	return strings.Join(paragraphs, "\n\n")
}

// largeHeading opens the table of panes larger than the sweep.
const largeHeading = "## Panes larger than the sweep"

// largePanes is a dozen panes, in pixels, past the sweep's 320x220: wider,
// taller and both, up to the largest the app paints, 1000 columns by 400 rows
// (1000x798 pixels).
var largePanes = []layout.Size{
	{W: 400, H: 110},
	{W: 520, H: 220},
	{W: 640, H: 150},
	{W: 1000, H: 220},
	{W: 160, H: 300},
	{W: 240, H: 400},
	{W: 320, H: 600},
	{W: 400, H: 400},
	{W: 520, H: 300},
	{W: 640, H: 480},
	{W: 800, H: 600},
	{W: 1000, H: 798},
}

// largeCell is the desks an office file and today's office seat on one
// variant's floor at one pane, and whether each lays out there.
type largeCell struct {
	today, files     int
	todayOK, filesOK bool
}

func (c largeCell) String() string {
	switch {
	case !c.todayOK:
		return "-"
	case !c.filesOK:
		return fmt.Sprintf("no office of %d", c.today)
	case c.files == c.today:
		return fmt.Sprintf("%d of %d", c.files, c.today)
	}
	return fmt.Sprintf("%d of %d (%+d)", c.files, c.today, c.files-c.today)
}

// todaysOffice is today's office of a floor on a viewport (layout.Compute,
// seeded by the floor, from the office pack), the yardstick every layout is
// measured against.
func todaysOffice(pack *art.Pack) func(v layout.Viewport, floor int) (*layout.Scene, bool) {
	return func(v layout.Viewport, floor int) (*layout.Scene, bool) {
		return layout.Compute(pack, v, nil, layout.FloorSeed(floor))
	}
}

// measureLarge is a cell for each of largePanes, a row a pane and a column a
// measured layout, both offices laid out in pack.
func measureLarge(pack *art.Pack) [][]largeCell {
	rows := make([][]largeCell, len(largePanes))
	for i, p := range largePanes {
		v := layout.Full(p.W, p.H)
		for _, m := range measured {
			var c largeCell
			floor := m.floors[0]
			if today, ok := todaysOffice(pack)(v, floor); ok {
				c.today, c.todayOK = len(today.HomeDesks), true
				if got, ok := blueprint.Scene(pack, m.name, v, floor, nil); ok {
					c.files, c.filesOK = len(got.HomeDesks), true
				}
			}
			rows[i] = append(rows[i], c)
		}
	}
	return rows
}

// largeTotals is, for one column of the large-pane table or all of them, the
// panes where today's office lays out, those of them with today's desk count,
// the desks the files and today's office seat over them, and the most desks
// fewer and more than today's at any one (each 0 where none is).
type largeTotals struct{ panes, same, files, today, fewer, more int }

func (t *largeTotals) add(c largeCell) {
	if !c.todayOK {
		return
	}
	t.panes++
	t.today += c.today
	t.files += c.files
	if c.filesOK && c.files == c.today {
		t.same++
	}
	t.fewer = max(t.fewer, c.today-c.files)
	t.more = max(t.more, c.files-c.today)
}

// totalsOf is the totals of column col of rows, or of every column for -1.
func totalsOf(rows [][]largeCell, col int) largeTotals {
	var t largeTotals
	for _, row := range rows {
		for i, c := range row {
			if col < 0 || i == col {
				t.add(c)
			}
		}
	}
	return t
}

// span is the most desks fewer and more than today's, as one phrase.
func (t largeTotals) span() string {
	switch {
	case t.fewer > 0 && t.more > 0:
		return fmt.Sprintf("from %d fewer to %d more", t.fewer, t.more)
	case t.fewer > 0:
		return fmt.Sprintf("up to %d fewer", t.fewer)
	case t.more > 0:
		return fmt.Sprintf("up to %d more", t.more)
	}
	return "none fewer or more"
}

// largeMarkdown is the table of desk counts at largePanes.
func largeMarkdown(rows [][]largeCell) string {
	var b strings.Builder
	b.WriteString(largeHeading + "\n\n")
	fmt.Fprintf(&b, "The sweep above stops at 320x220 pixels. These %d panes go past it, wider, taller or both, up to "+
		"1000x798 pixels, the largest the app paints (a terminal of 1000 columns by 400 rows; a pane W columns by R rows "+
		"is W by 2R-2 pixels). Each cell is the desks the office file seats on its variant's floor against today's "+
		"office there, with the difference where they differ. Only the desk count is measured here.\n\n", len(largePanes))
	b.WriteString("| Pane (pixels) |")
	for _, m := range measured {
		b.WriteString(" " + m.name + " |")
	}
	b.WriteString("\n|---|" + strings.Repeat("---:|", len(measured)) + "\n")
	for i, row := range rows {
		fmt.Fprintf(&b, "| %dx%d |", largePanes[i].W, largePanes[i].H)
		for _, c := range row {
			b.WriteString(" " + c.String() + " |")
		}
		b.WriteString("\n")
	}
	totals := func(label string, cell func(largeTotals) string) {
		b.WriteString("| " + label + " |")
		for col := range measured {
			b.WriteString(" " + cell(totalsOf(rows, col)) + " |")
		}
		b.WriteString("\n")
	}
	totals("Today's desk count", func(t largeTotals) string { return fmt.Sprintf("%d of %d panes", t.same, t.panes) })
	totals("Desks, all panes", func(t largeTotals) string {
		return fmt.Sprintf("%d of %d (%s)", t.files, t.today, percent(t.files, t.today))
	})
	totals("Against today's, at any one pane", func(t largeTotals) string { return t.span() })
	b.WriteString("\n")
	return b.String()
}

func percent(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(of))
}

// methodDoc is the document that records how the office files were drawn.
const methodDoc = "docs/superpowers/plans/2026-11-28-layout-files-4b-method.md"

// summary is the document's lead: what matches, what does not and how often,
// and the cost, in three sentences, from cs, the large-pane rows and the
// layout files built into the program, measured in the office pack.
func summary(pack *art.Pack, cs []blueprint.Closeness, large [][]largeCell) (string, error) {
	built, err := layoutFiles()
	if err != nil {
		return "", err
	}
	panes, unbuilt := 0, 0
	for i := range cs {
		panes = max(panes, cs[i].Panes)
		unbuilt += cs[i].Unbuilt
	}
	shares := func(n func(*blueprint.Closeness) int) string {
		lo, hi := 1.0, 0.0
		for i := range cs {
			s := float64(n(&cs[i])) / float64(max(cs[i].Panes, 1))
			lo, hi = min(lo, s), max(hi, s)
		}
		if wholePercent(lo) == wholePercent(hi) {
			return wholePercent(lo) + "%"
		}
		return wholePercent(lo) + "% to " + wholePercent(hi) + "%"
	}
	counts := func(n func(*blueprint.Closeness) int) string {
		lo, hi := panes, 0
		for i := range cs {
			lo, hi = min(lo, n(&cs[i])), max(hi, n(&cs[i]))
		}
		if lo == hi {
			return strconv.Itoa(lo)
		}
		return fmt.Sprintf("%d to %d", lo, hi)
	}
	builds := ""
	if unbuilt > 0 {
		builds = fmt.Sprintf(" except on %d floor-panes", unbuilt)
	}
	lt := totalsOf(large, -1)
	least := layout.MinSize(pack)
	return strings.Join([]string{
		fmt.Sprintf("Over the %d panes of the sweep (%dx%d to 320x220 pixels), each floor against its own variant's office "+
			"file, the files build an office wherever today's office does%s, seat today's desk count on %s of panes, and "+
			"agree with today's on whether a person can walk on a cell for %s of the floor's cells.",
			panes, least.W, least.H, builds, shares(func(c *blueprint.Closeness) int { return c.DeskCountSame }),
			walkable(cs)),
		fmt.Sprintf("What differs, by variant: every desk is at today's place in today's order on only %s of panes (on %s "+
			"some desks stand elsewhere, and on the other panes that differ they stand at today's places in another "+
			"order), the first six seats, where a "+
			"floor's first agents sit, are today's on %s, the stops agents walk to differ (one missing, repeated or "+
			"another piece) on %s, and %s of "+
			"%d panes are identical; past the sweep, at %d panes up to 1000x798, the files seat today's desk count on only "+
			"%d of %d floor-panes, %s desks than today's.",
			shares(func(c *blueprint.Closeness) int { return c.DesksSame }),
			shares(func(c *blueprint.Closeness) int { return c.Panes - c.DeskPlacesSame }),
			shares(func(c *blueprint.Closeness) int { return c.FirstSeatsSame }),
			shares(func(c *blueprint.Closeness) int { return c.Panes - c.StopsSame }),
			counts(func(c *blueprint.Closeness) int { return c.Identical }), panes,
			len(largePanes), lt.same, lt.panes, lt.span()),
		fmt.Sprintf("The cost is %d layout files (%.1f MB of text in the program, parsed as it starts), drawn from today's "+
			"office by scripts recorded only in the appendix of %s and otherwise kept by hand, so a change to today's office "+
			"or to a piece's size means redrawing them by hand.", built.files, float64(built.size)/1e6, methodDoc),
	}, " "), nil
}

// wholePercent is share, 0 to 1, as a whole percent, rounded, but never "100"
// for a share short of all nor "0" for one above none: a lead that says 100%
// of panes means every pane.
func wholePercent(share float64) string {
	p := math.Round(100 * share)
	switch {
	case share < 1 && p >= 100:
		p = 99
	case share > 0 && p <= 0:
		p = 1
	}
	return strconv.FormatFloat(p, 'f', 0, 64)
}

// walkable is the least and most share of walkable cells in agreement over cs,
// as one phrase.
func walkable(cs []blueprint.Closeness) string {
	lo, hi := 1.0, 0.0
	for i := range cs {
		lo, hi = min(lo, cs[i].WalkableAgree), max(hi, cs[i].WalkableAgree)
	}
	return fmt.Sprintf("%.0f%% to %.0f%%", 100*lo, 100*hi)
}

// builtIn is how many layout files are built into the program and how many
// bytes of text they hold.
type builtIn struct{ files, size int }

func layoutFiles() (builtIn, error) {
	names, err := fs.Glob(assets.FS, "layouts/*.layout")
	if err != nil {
		return builtIn{}, fmt.Errorf("listing the layout files: %w", err)
	}
	b := builtIn{files: len(names)}
	for _, n := range names {
		text, err := fs.ReadFile(assets.FS, n)
		if err != nil {
			return builtIn{}, fmt.Errorf("reading %s: %w", n, err)
		}
		b.size += len(text)
	}
	return b, nil
}
