package blueprint

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The layout "office": every floor takes the office file of the variant
// layout.Compute gives it. It has no file of its own.

var updateCloseness = flag.Bool("update-closeness", false, "rewrite testdata/office-closeness.golden")

const officeGolden = "testdata/office-closeness.golden"

// officeHeads is the head of each variant's chain, with the pane, in pixels,
// its first drawing was written at: there today's floor of that variant is
// exact.
var officeHeads = map[string]struct{ w, h int }{
	"standard":  {standardDrawings[0].w, standardDrawings[0].h},
	"senior":    {seniorDrawings[0].w, seniorDrawings[0].h},
	"open-plan": {openPlanDrawings[0].w, openPlanDrawings[0].h},
	"lounge":    {loungeDrawings[0].w, loungeDrawings[0].h},
	"dense":     {denseDrawings[0].w, denseDrawings[0].h},
}

func TestTheOfficeLayoutGivesEachFloorItsVariant(t *testing.T) {
	want := []string{"standard", "senior", "open-plan", "lounge", "dense"}
	for floor, variant := range want {
		if got := layout.VariantName(floor); got != variant {
			t.Errorf("layout.VariantName(%d) = %q; want %q", floor, got, variant)
		}
	}
	for floor := -3; floor <= 12; floor++ {
		variant := layout.VariantName(floor)
		head, ok := officeHeads[variant]
		if !ok {
			t.Fatalf("floor %d: no variant %q", floor, variant)
		}
		v := layout.Full(head.w, head.h)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
		if !ok {
			t.Fatalf("floor %d: today's office does not lay out at %v", floor, v)
		}
		got, ok := Scene(worldtest.Office().Pack, "office", v, floor, nil)
		if !ok {
			t.Errorf("floor %d: office gives none at %v", floor, v)
			continue
		}
		// The files were drawn at floors 0 to 4. There the variant's file is exact at its
		// drawn pane; on the other floors, which take the same five looks, today's seeded shuffle of
		// furniture differs, and nothing else may: the desks, lane, zones and walls
		// agree, which no other variant's file would give.
		diffs := layout.Differences(today, got)
		if kind, furniture := firstPart(diffs); floor >= 0 && floor < 5 && diffs != nil {
			t.Errorf("floor %d: office differs from today's in %d ways at %v, the first %s", floor, len(diffs), v, diffs[0].Part)
		} else if diffs != nil && !furniture {
			t.Errorf("floor %d: office differs from today's in more than furniture at %v: %s", floor, v, kind)
		}
		named, ok := Scene(worldtest.Office().Pack, "office-"+variant, v, floor, nil)
		if !ok || layout.Differences(named, got) != nil {
			t.Errorf("floor %d: office is not office-%s at %v", floor, variant, v)
		}
	}
}

func TestTheOfficeIsExactAtTheReferencePanes(t *testing.T) {
	for _, p := range []layout.Size{{W: 100, H: 78}, {W: 168, H: 116}, {W: 226, H: 148}} {
		v := layout.Full(p.W, p.H)
		today, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			t.Fatalf("premise: today's floor 0 does not lay out at %v", v)
		}
		for _, name := range []string{"office", "office-standard"} {
			got, ok := Scene(worldtest.Office().Pack, name, v, 0, nil)
			if !ok {
				t.Errorf("%s gives no office at %v", name, v)
				continue
			}
			if diffs := layout.Differences(today, got); diffs != nil {
				t.Errorf("%s at %v differs from today's floor 0 in %d ways, the first %s: want %s, got %s",
					name, v, len(diffs), diffs[0].Part, diffs[0].Want, diffs[0].Got)
			}
		}
	}
}

func TestTheOfficeIsAListedNameWithNoFileOfItsOwn(t *testing.T) {
	names := Names()
	if !slices.Contains(names, "office") || !slices.IsSorted(names) {
		t.Errorf("Names() = %v; want office, sorted", names)
	}
	for _, want := range []string{"open-floor", "office-standard", "office-senior", "office-open-plan", "office-lounge", "office-dense"} {
		if !slices.Contains(names, want) {
			t.Errorf("Names() lacks %s", want)
		}
	}
	for _, n := range names {
		if n == "office-standard-2" || strings.Contains(n, "-ref-") {
			t.Errorf("Names() lists %s, a part of an office", n)
		}
	}
	if len(names) > 12 {
		t.Errorf("Names() lists %d names; want the offices and the other layouts, not the parts", len(names))
	}
	if f, ok := Named(worldtest.Office().Pack, "office"); ok || f != nil {
		t.Errorf("Named(office) = %v, %v; want none: it has no file", f, ok)
	}
	if _, ok := Named(worldtest.Office().Pack, "office-standard-2"); !ok {
		t.Error("a numbered fallback is not loadable")
	}
}

func TestTheOfficesMinSizeIsTheSmallestOfTheFive(t *testing.T) {
	var want layout.Size
	for i, v := range []string{"standard", "senior", "open-plan", "lounge", "dense"} {
		m := leastPane(t, "office-"+v)
		if i == 0 {
			want = m
		}
		want = layout.Size{W: min(want.W, m.W), H: min(want.H, m.H)}
	}
	if got := leastPane(t, "office"); got != want || got.W == 0 {
		t.Errorf("MinSize(office) = %v; want %v", got, want)
	}
	least := leastPane(t, "office")
	for floor := range 5 {
		if _, ok := Scene(worldtest.Office().Pack, "office", layout.Full(least.W, least.H), floor, nil); !ok {
			t.Errorf("floor %d: office does not lay out at its MinSize %v", floor, least)
		}
	}
}

// The ratchet: how close each variant's office file is to today's floor of
// that variant, over the short sweep, against what testdata/office-closeness.golden
// recorded. Unbuilt must stay 0; identical, identical or furniture only, and
// identical, furniture only or stops differing (the desks, lane, zones, walls and
// lamps today's) must not fall; the worst desk delta must not grow; and the panes
// with today's desk count, today's desk places, every desk today's, today's first
// six seats and today's stops must not fall. A better number passes and says to
// update the file.
type officeRecord struct {
	floor                                 int
	panes, unbuilt                        int
	identical, furnitureOnly, stopsDiffer int
	worstDesk                             int
	deskCountSame, deskPlacesSame         int
	desksSame, firstSeatsSame, stopsSame  int
}

const officeRecordFormat = "floor %d panes %d unbuilt %d identical %d furniture-only %d stops-differ %d worst-desk %d " +
	"desk-count-same %d desk-places-same %d desks-same %d first-seats-same %d stops-same %d"

func (r officeRecord) String() string {
	return fmt.Sprintf(officeRecordFormat, r.floor, r.panes, r.unbuilt, r.identical, r.furnitureOnly, r.stopsDiffer, r.worstDesk,
		r.deskCountSame, r.deskPlacesSame, r.desksSame, r.firstSeatsSame, r.stopsSame)
}

func measuredOffice(floor int, panes []layout.Viewport) officeRecord {
	c := Measure(worldtest.Office().Pack, "office", []int{floor}, panes, todaysOffice)
	return officeRecord{
		floor, c.Panes, c.Unbuilt, c.Identical, c.FurnitureOnly, c.StopsDiffer, c.DeskDelta.Worst,
		c.DeskCountSame, c.DeskPlacesSame, c.DesksSame, c.FirstSeatsSame, c.StopsSame,
	}
}

// readOfficeGolden is the records of text, one a line that is not a comment.
func readOfficeGolden(t *testing.T, text string) []officeRecord {
	t.Helper()
	var want []officeRecord
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		var r officeRecord
		if _, err := fmt.Sscanf(line, officeRecordFormat, &r.floor, &r.panes, &r.unbuilt, &r.identical, &r.furnitureOnly, &r.stopsDiffer,
			&r.worstDesk, &r.deskCountSame, &r.deskPlacesSame, &r.desksSame, &r.firstSeatsSame, &r.stopsSame); err != nil {
			t.Fatalf("%s: %q: %v", officeGolden, line, err)
		}
		want = append(want, r)
	}
	return want
}

// against reports what got has lost against want, and whether it has gained anything.
func (r *officeRecord) against(want *officeRecord) ([]string, bool) {
	var lost []string
	if r.panes != want.panes {
		lost = append(lost, fmt.Sprintf("%d floor-panes compared; the record has %d: the sweep changed", r.panes, want.panes))
	}
	if r.unbuilt != 0 {
		lost = append(lost, fmt.Sprintf("office gives no office on %d of %d floor-panes", r.unbuilt, r.panes))
	}
	gained := false
	held := func(what string, got, was int) {
		if got < was {
			lost = append(lost, fmt.Sprintf("%s on %d floor-panes; it was %d", what, got, was))
		}
		gained = gained || got > was
	}
	held("identical", r.identical, want.identical)
	held("identical or furniture-only", r.identical+r.furnitureOnly, want.identical+want.furnitureOnly)
	held("identical, furniture-only or stops-differ (the desks, lane, zones, walls and lamps today's)",
		r.identical+r.furnitureOnly+r.stopsDiffer, want.identical+want.furnitureOnly+want.stopsDiffer)
	held("today's desk count", r.deskCountSame, want.deskCountSame)
	held("the desks at today's places", r.deskPlacesSame, want.deskPlacesSame)
	held("every desk today's, in today's order", r.desksSame, want.desksSame)
	held("the first six seats today's", r.firstSeatsSame, want.firstSeatsSame)
	held("the stops today's", r.stopsSame, want.stopsSame)
	if abs(r.worstDesk) > abs(want.worstDesk) {
		lost = append(lost, fmt.Sprintf("worst desk delta %+d; it was %+d", r.worstDesk, want.worstDesk))
	}
	gained = gained || abs(r.worstDesk) < abs(want.worstDesk)
	return lost, gained
}

func TestTheOfficeFilesAreNoFurtherFromTodaysOffice(t *testing.T) {
	panes := layouttest.ShortPanes()
	got := make([]officeRecord, 5)
	for floor := range got {
		got[floor] = measuredOffice(floor, panes)
	}
	if *updateCloseness {
		var b strings.Builder
		b.WriteString("# The office files' closeness to today's office over the short sweep, one line a floor 0 to 4.\n")
		b.WriteString("# Written by: go test ./internal/scene/blueprint -run TheOfficeFilesAreNoFurther -update-closeness\n")
		for _, r := range got {
			b.WriteString(r.String() + "\n")
		}
		if err := os.WriteFile(officeGolden, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	text, err := os.ReadFile(officeGolden)
	if err != nil {
		t.Fatalf("no record %s (write it once with -update-closeness): %v", officeGolden, err)
	}
	want := readOfficeGolden(t, string(text))
	if len(want) != len(got) {
		t.Fatalf("%s holds %d floors; want %d", officeGolden, len(want), len(got))
	}
	better := false
	for i := range got {
		lost, gained := got[i].against(&want[i])
		for _, l := range lost {
			t.Errorf("floor %d: %s", got[i].floor, l)
		}
		better = better || gained
	}
	if better {
		t.Logf("closer than recorded; update %s with -update-closeness", officeGolden)
	}
}

func TestTheRatchetHoldsEveryMeasureItRecords(t *testing.T) {
	was := officeRecord{
		floor: 0, panes: 131, identical: 5, furnitureOnly: 3, stopsDiffer: 5, worstDesk: -6,
		deskCountSame: 128, deskPlacesSame: 70, desksSame: 50, firstSeatsSame: 52, stopsSame: 60,
	}
	if lost, gained := was.against(&was); lost != nil || gained {
		t.Errorf("the record against itself: lost %v, gained %t", lost, gained)
	}
	for name, change := range map[string]func(*officeRecord){
		"a pane less identical":          func(r *officeRecord) { r.identical--; r.furnitureOnly++ },
		"furniture only lost to stops":   func(r *officeRecord) { r.furnitureOnly--; r.stopsDiffer++ },
		"stops differing lost to a desk": func(r *officeRecord) { r.stopsDiffer-- },
		"a desk count lost":              func(r *officeRecord) { r.deskCountSame-- },
		"a pane's desk places lost":      func(r *officeRecord) { r.deskPlacesSame-- },
		"a pane's desks lost":            func(r *officeRecord) { r.desksSame-- },
		"a pane's first seats lost":      func(r *officeRecord) { r.firstSeatsSame-- },
		"a pane's stops lost":            func(r *officeRecord) { r.stopsSame-- },
		"a worse desk delta":             func(r *officeRecord) { r.worstDesk-- },
		"a pane unbuilt":                 func(r *officeRecord) { r.unbuilt++ },
		"another sweep":                  func(r *officeRecord) { r.panes++ },
	} {
		got := was
		change(&got)
		if lost, _ := got.against(&was); lost == nil {
			t.Errorf("%s: the ratchet did not hold", name)
		}
	}
	better := was
	better.stopsSame++
	if lost, gained := better.against(&was); lost != nil || !gained {
		t.Errorf("a pane's stops gained: lost %v, gained %t; want nothing lost and a gain", lost, gained)
	}
}
