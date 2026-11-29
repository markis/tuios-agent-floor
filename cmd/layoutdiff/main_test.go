package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

// printed is the report run prints with no arguments, made once for the tests
// that read it.
var printed = sync.OnceValues(func() (string, error) {
	var out bytes.Buffer
	err := run(nil, &out)
	return out.String(), err
})

// report is printed, or the test stops where it could not be made.
func report(t *testing.T) *bytes.Buffer {
	t.Helper()
	text, err := printed()
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewBufferString(text)
}

func TestItPrintsTheReportWithoutOut(t *testing.T) {
	out := report(t)
	for _, want := range []string{"office-standard", "office-dense", "floors 0", "How it was measured", "short form"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestItWritesTheReportToOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "differences.md")
	var out bytes.Buffer
	if err := run([]string{"--out", path}, &out); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(text), "office-standard") {
		t.Errorf("the file holds %q, err %v", text, err)
	}
	if strings.Contains(out.String(), "office-standard") {
		t.Errorf("the report was printed as well as written:\n%s", out.String())
	}
}

func TestItRefusesAStrayArgument(t *testing.T) {
	if err := run([]string{"stray"}, &bytes.Buffer{}); err == nil {
		t.Error("a stray argument was accepted")
	}
}

func TestItLeavesOpenFloorOutOfTheDocument(t *testing.T) {
	out := report(t)
	if strings.Contains(out.String(), "open-floor") {
		t.Errorf("the report measures open-floor, a different office by design:\n%s", out.String())
	}
}

// What a person wrote under the marker survives the numbers being written again.
func TestItKeepsWhatIsWrittenUnderTheMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "differences.md")
	if err := os.WriteFile(path, []byte("old numbers\n"+handWritten+"\n\nMy prose.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--out", path}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(text)
	if strings.Contains(got, "old numbers") || !strings.Contains(got, "office-standard") {
		t.Errorf("the numbers were not written again:\n%s", got)
	}
	if !strings.HasSuffix(got, handWritten+"\n\nMy prose.\n") || strings.Count(got, handWritten) != 1 {
		t.Errorf("the prose under the marker was not kept once, as it was:\n%s", got[max(0, len(got)-200):])
	}
}

// The panes past the sweep's 320x220 are measured in a table of their own,
// above the hand-written part, one row a pane and a column a variant.
func TestItMeasuresPanesLargerThanTheSweep(t *testing.T) {
	text := report(t).String()
	_, table, found := strings.Cut(text, largeHeading)
	if !found {
		t.Fatalf("the report has no %q:\n%s", largeHeading, text)
	}
	if !strings.Contains(table, "| Pane (pixels) | office-standard | office-senior | office-open-plan | office-lounge | office-dense |") {
		t.Errorf("the large-pane table does not name the variants:\n%s", table)
	}
	for _, p := range largePanes {
		if p.W <= 320 && p.H <= 220 {
			t.Errorf("%dx%d is inside the sweep", p.W, p.H)
		}
		if !strings.Contains(table, fmt.Sprintf("\n| %dx%d | ", p.W, p.H)) {
			t.Errorf("the large-pane table has no row for %dx%d:\n%s", p.W, p.H, table)
		}
	}
	if len(largePanes) < 10 || largePanes[len(largePanes)-1] != (layout.Size{W: 1000, H: 798}) {
		t.Errorf("largePanes = %v; want a dozen or so, the last the largest the app paints, 1000x798", largePanes)
	}
	for _, want := range []string{"| Today's desk count |", "| Desks, all panes |", "| Against today's, at any one pane |"} {
		if !strings.Contains(table, want) {
			t.Errorf("the large-pane table lacks the row %q:\n%s", want, table)
		}
	}
}

func TestADeskCellSaysTheFilesAgainstTodays(t *testing.T) {
	for _, c := range []struct {
		cell largeCell
		want string
	}{
		{largeCell{today: 48, files: 48, todayOK: true, filesOK: true}, "48 of 48"},
		{largeCell{today: 48, files: 40, todayOK: true, filesOK: true}, "40 of 48 (-8)"},
		{largeCell{today: 40, files: 42, todayOK: true, filesOK: true}, "42 of 40 (+2)"},
		{largeCell{today: 40, todayOK: true}, "no office of 40"},
		{largeCell{}, "-"},
	} {
		if got := c.cell.String(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.cell, got, c.want)
		}
	}
}

// The document opens with three sentences an owner can decide from: what
// matches, what does not and how often, and the cost.
func TestTheLeadSaysWhatMatchesWhatDoesNotAndTheCost(t *testing.T) {
	text := report(t).String()
	start := strings.Index(text, "\n\n")
	end := strings.Index(text, "## How it was measured")
	if start < 0 || end < start {
		t.Fatalf("no lead between the title and the method:\n%s", text)
	}
	lead := strings.TrimSpace(text[start:end])
	if n := strings.Count(lead, ". ") + 1; n != 3 || !strings.HasSuffix(lead, ".") {
		t.Errorf("the lead has %d sentences; want 3:\n%s", n, lead)
	}
	for _, want := range []string{
		"desk count", "walk on", "today's order", "first six", "stops", "identical", "past the sweep", "1000x798",
		"layout files", "by hand", "2026-11-28-layout-files-4b-method.md",
	} {
		if !strings.Contains(lead, want) {
			t.Errorf("the lead lacks %q:\n%s", want, lead)
		}
	}
}

// The lead's shares are whole percents, and only all of the panes is 100% and
// only none of them 0%.
func TestAWholePercentIsAllOnlyForAll(t *testing.T) {
	for _, c := range []struct {
		share float64
		want  string
	}{
		{1, "100"}, {618.0 / 619, "99"}, {0.994, "99"}, {0.5, "50"}, {0.004, "1"}, {0, "0"},
	} {
		if got := wholePercent(c.share); got != c.want {
			t.Errorf("wholePercent(%v) = %s, want %s", c.share, got, c.want)
		}
	}
}

func TestTheSpanSaysFewerAndMore(t *testing.T) {
	for _, c := range []struct {
		t    largeTotals
		want string
	}{
		{largeTotals{fewer: 10, more: 62}, "from 10 fewer to 62 more"},
		{largeTotals{fewer: 7}, "up to 7 fewer"},
		{largeTotals{more: 3}, "up to 3 more"},
		{largeTotals{}, "none fewer or more"},
	} {
		if got := c.t.span(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.t, got, c.want)
		}
	}
}
