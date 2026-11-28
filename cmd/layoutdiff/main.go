// Command layoutdiff measures how close the built-in layouts' offices are to
// today's (layout.Compute) and writes the counts as a document.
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
	"os"
	"strings"

	"tuios-office/internal/scene/blueprint"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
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
	fs := flag.NewFlagSet("layoutdiff", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	full := fs.Bool("full", false, "measure the sweep's full form of panes")
	out := fs.String("out", "", "write the document here instead of to standard output")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 0 {
		return errUsage
	}
	panes, form := layouttest.ShortPanes(), "short"
	if *full {
		panes, form = layouttest.FullPanes(), "full"
	}
	var cs []blueprint.Closeness
	for _, m := range measured {
		cs = append(cs, blueprint.Measure(m.name, m.floors, panes))
	}
	text := blueprint.Markdown(cs, method(form, len(panes)))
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

// method says how the numbers were taken.
func method(form string, panes int) string {
	least := layout.MinSize()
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
		"Two offices are \"identical\" when layout.Differences finds nothing: the desks, waypoints, lists, mask, reach set, " +
			"routing graph and fixtures all agree in what the rest of the program reads and the painter draws. They are " +
			"\"furniture only\" when every difference is of one of the furniture kinds: waypoints, fixtures, the mask, the " +
			"reach set or the routing graph, so the desks, lane, wander zones, walls and lamps agree. Every other floor-pane " +
			"is counted once, under the kind of its first difference that is not furniture (desk count, desk, wander zone, " +
			"wall piece count, and so on).",
		"Desks against today's is the mean of the layout's desk count minus today's over the floor-panes the layout " +
			"built, and the value furthest from zero. Walkable cells in agreement is, over the same floor-panes, the share " +
			"of the cells in the floor's box (not its wall band or insets) that are walkable in both offices or in neither; " +
			"a floor-pane whose masks differ in size agrees on none of its cells.",
	}
	return strings.Join(paragraphs, "\n\n")
}
