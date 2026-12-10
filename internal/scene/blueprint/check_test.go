package blueprint

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officePack is the office theme's pack parsed afresh: equal to worldtest.Office().Pack
// in every value, and another pointer, which no other test has asked about.
func officePack(t *testing.T) *art.Pack {
	t.Helper()
	pack, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	forgetAfter(t, pack)
	return pack
}

// forgetAfter drops the layouts parsed against pack once t ends, which the
// cache would keep for as long as the process runs: tens of megabytes a pack.
func forgetAfter(t *testing.T, pack *art.Pack) {
	t.Helper()
	t.Cleanup(func() { sets.Delete(pack) })
}

// officePackWithout is the office theme's pack without its catalog's entry
// called name (layouttest.OfficePackWithout).
func officePackWithout(t *testing.T, name string) *art.Pack {
	t.Helper()
	pack, err := layouttest.OfficePackWithout(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pack.Furniture(name); ok {
		t.Fatalf("premise: the pack without %s has it", name)
	}
	if pack.Theme() != "office" {
		t.Fatalf("premise: the pack without %s is theme %q's, not office's", name, pack.Theme())
	}
	forgetAfter(t, pack)
	return pack
}

func TestALayoutNamingAPieceThePackLacksIsRefused(t *testing.T) {
	pack := officePackWithout(t, "printer")
	const want = "layout office-standard uses piece printer, which theme office has no entry for"
	if err := Check(pack, "office-standard"); err == nil || err.Error() != want {
		t.Errorf("Check(a pack without printer, office-standard) = %v; want %q", err, want)
	}
	// Nothing it is asked of the layout panics, and it lays out nothing.
	if s, ok := Scene(pack, "office-standard", layout.Full(168, 116), 0, nil); ok {
		t.Errorf("Scene(a pack without printer, office-standard) = %v; want none", s)
	}
}

func TestOnlyTheLayoutsThatNameALackedPieceAreRefused(t *testing.T) {
	// study_chest is no furniture kind's entry, and only study-room names it.
	pack := officePackWithout(t, "study_chest")
	const want = "layout study-room uses piece study_chest, which theme office has no entry for"
	if err := Check(pack, "study-room"); err == nil || err.Error() != want {
		t.Errorf("Check(a pack without study_chest, study-room) = %v; want %q", err, want)
	}
	for _, name := range []string{"open-floor", "office-standard", "", Office} {
		if err := Check(pack, name); err != nil {
			t.Errorf("Check(a pack without study_chest, %q) = %v; want nil: it names no study_chest", name, err)
		}
	}
	if _, ok := Scene(pack, "open-floor", layout.Full(168, 116), 0, nil); !ok {
		t.Error("Scene(a pack without study_chest, open-floor) is none; want its office")
	}
	if _, ok := Scene(pack, "study-room", layout.Full(168, 116), 0, nil); ok {
		t.Error("Scene(a pack without study_chest, study-room) is an office; want none")
	}
}

func TestAPackLackingAnEntryEveryOfficeLaysOutIsRefused(t *testing.T) {
	// No layout names bulletin_board; Build lays one out wherever it can.
	pack := officePackWithout(t, "bulletin_board")
	err := Check(pack, "office-standard")
	if err == nil {
		t.Fatal("Check(a pack without bulletin_board, office-standard) = nil; want an error naming it")
	}
	for _, want := range []string{"theme office", "bulletin_board", "a furniture kind", "every kind's entry"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Check(a pack without bulletin_board, office-standard) = %q; want it to name %q", err, want)
		}
	}
	if _, ok := Scene(pack, "office-standard", layout.Full(168, 116), 0, nil); ok {
		t.Error("Scene(a pack without bulletin_board, office-standard) is an office; want none")
	}
}

// areaRug is the office pack's area_rug entry, as its manifest gives it.
const areaRug = "[furniture.area_rug]\npainter = \"area_rug\"\nvisual = [0, 0]\npivot = \"top_left\"\ntraits = [\"area\"]\n"

// A built-in layout that fails against a theme's pack, in its room or in its
// entries' traits, is set aside alone, as one naming a piece the pack lacks is:
// Check refuses a layout whose chain holds it, naming that file and its line,
// and passes the layouts whose chains don't, which load as before.
func TestALayoutThatFailsAgainstAPackIsSetAsideAlone(t *testing.T) {
	tests := map[string]struct {
		pack    *art.Pack
		aside   []string          // files set aside
		refused map[string]string // what Check says of each layout refused
		checked []string          // layouts Check passes, which load
		laidOut []string          // layouts Check passes and that lay out
	}{
		"an apron of five rows, which one file's panel stretches within": {
			pack:  packWhere(t, "wall_band_to_top_margin = 4", "wall_band_to_top_margin = 5"),
			aside: []string{"office-lounge-25"},
			refused: map[string]string{
				"office-lounge": "layout office-lounge-25 does not lay out with theme office: " +
					"with @apron, panel west's first 5 rows are the apron's, fixed: row 4 is '6' (line 136)",
				"": "layout office-lounge-25 does not lay out with theme office: " +
					"with @apron, panel west's first 5 rows are the apron's, fixed: row 4 is '6' (line 136)",
			},
			// Their desks' region starts on the floor's first row, which a
			// five-row apron covers, so they load and lay out at no size.
			checked: []string{"office-standard", "office-dense", "office-open-plan", "office-senior"},
			laidOut: []string{"open-floor", "study-room"},
		},
		"a rug with no area trait, which open-floor lays no rug of": {
			pack:  packWhere(t, areaRug, strings.Replace(areaRug, "traits = [\"area\"]\n", "", 1)),
			aside: []string{"study-room", "office-dense", "office-standard-ref-100x78"},
			refused: map[string]string{
				"study-room":      "layout study-room does not lay out with theme office: finish area_rug has no area trait (line 56)",
				"office-standard": "layout office-standard does not lay out with theme office: finish area_rug has no area trait (line 62)",
				"office-dense":    "layout office-dense does not lay out with theme office: finish area_rug has no area trait (line 64)",
			},
			laidOut: []string{"open-floor"},
		},
		"an apron of two rows, over which an @exact drawing is larger than its floor box": {
			pack:  packWhere(t, "wall_band_to_top_margin = 4", "wall_band_to_top_margin = 2"),
			aside: []string{"office-standard"},
			refused: map[string]string{
				"office-standard": "layout office-standard does not lay out with theme office: " +
					"@exact 100x55 names \"office-standard-ref-100x78\", whose smallest floor, 100x57, " +
					"is larger than the floor box it is named for (line 16)",
			},
			laidOut: []string{"open-floor", "study-room", "office-lounge", "office-dense"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if err := Load(tc.pack); err != nil {
				t.Fatalf("Load = %v; want nil: a file that fails against the pack is set aside", err)
			}
			for _, file := range tc.aside {
				if _, ok := Named(tc.pack, file); ok {
					t.Errorf("Named(%s) is a layout; want it set aside", file)
				}
			}
			for layoutName, want := range tc.refused {
				if err := Check(tc.pack, layoutName); err == nil || err.Error() != want {
					t.Errorf("Check(%q) = %v;\nwant %q", layoutName, err, want)
				}
			}
			for _, layoutName := range append(slices.Clone(tc.checked), tc.laidOut...) {
				if err := Check(tc.pack, layoutName); err != nil {
					t.Errorf("Check(%q) = %v; want nil: its chain holds no file set aside", layoutName, err)
				}
				if _, ok := Named(tc.pack, layoutName); !ok {
					t.Errorf("Named(%q) is none; want it loaded", layoutName)
				}
			}
			for _, layoutName := range tc.laidOut {
				least, ok := MinSize(tc.pack, layoutName)
				if !ok {
					t.Errorf("MinSize(%q) is none", layoutName)
					continue
				}
				if _, ok := Scene(tc.pack, layoutName, least, 0, nil); !ok {
					t.Errorf("Scene(%q) at its MinSize %v is none", layoutName, least.Size)
				}
				if _, ok := Scene(tc.pack, layoutName, layout.Full(168, 116), 0, nil); !ok {
					t.Errorf("Scene(%q) at 168x116 is none", layoutName)
				}
			}
		})
	}
}

// No value of the room's apron that the pack takes refuses every layout, and
// nothing asked of the layouts panics at any of them.
func TestNoApronRefusesEveryLayout(t *testing.T) {
	for _, rows := range []int{0, 1, 2, 3, 5, 6, 40, 100, 1023, 1024} {
		pack := packWhere(t, "wall_band_to_top_margin = 4", fmt.Sprintf("wall_band_to_top_margin = %d", rows))
		if err := Load(pack); err != nil {
			t.Errorf("an apron of %d rows: Load = %v; want nil", rows, err)
		}
		for _, name := range append(Names(), "") {
			err := Check(pack, name)
			if err != nil && strings.Contains(err.Error(), "loading the built-in layouts") {
				t.Errorf("an apron of %d rows: Check(%q) = %v; want only its own chain checked", rows, name, err)
			}
			_, _ = MinSize(pack, name)
			_, _ = Scene(pack, name, layout.Full(168, 116), 1, nil)
		}
		sets.Delete(pack) // tens of megabytes a pack, not kept for the next
	}
}

// Where the pack lacks a furniture kind's entry, no office is built with it,
// whatever the layout places, and MinSize says so as Check does: no size, where
// a size would read as "too small" at every pane.
func TestMinSizeIsNoneWhereThePackLacksAKindsEntry(t *testing.T) {
	pack := officePackWithout(t, "printer")
	for _, name := range []string{"study-room", "open-floor", ""} {
		if err := Check(pack, name); err == nil {
			t.Errorf("premise: Check(a pack without printer, %q) = nil", name)
		}
		if _, ok := Scene(pack, name, layout.Full(168, 116), 0, nil); ok {
			t.Errorf("premise: Scene(a pack without printer, %q) at 168x116 is an office", name)
		}
		if least, ok := MinSize(pack, name); ok {
			t.Errorf("MinSize(a pack without printer, %q) = %v; want none", name, least.Size)
		}
	}
}

// Every layout checks against the office pack, but a theme's own, of pieces
// only its theme's pack has, which checks against that theme's (packOf).
func TestEveryLayoutChecksAgainstTheOfficePackOrItsThemes(t *testing.T) {
	for _, name := range append(Names(), "") {
		pack := packOf(t, name)
		if err := Check(pack, name); err != nil {
			t.Errorf("Check(theme %s's pack, %q) = %v", pack.Theme(), name, err)
		}
	}
}

func TestCheckRefusesNoLayoutAndNoPack(t *testing.T) {
	if err := Check(worldtest.Office().Pack, "no-such-layout"); err == nil || !strings.Contains(err.Error(), "no-such-layout") {
		t.Errorf("Check(no-such-layout) = %v; want an error naming it", err)
	}
	if err := Check(nil, "open-floor"); err == nil {
		t.Error("Check(no pack) = nil; want an error")
	}
	if _, ok := Scene(nil, "open-floor", layout.Full(168, 116), 0, nil); ok {
		t.Error("Scene(no pack) is an office; want none")
	}
	if _, ok := MinSize(nil, "open-floor"); ok {
		t.Error("MinSize(no pack) is a size; want none")
	}
	if f, err := Parse("plain", []byte(plainText(t)), nil); f != nil || !errors.Is(err, errNoPack) {
		t.Errorf("Parse(no pack) = %v, %v; want no file and %v", f, err, errNoPack)
	}
}

// askOf asks something of the layouts parsed against pack, the i'th of four
// asks in turn, failing t where it has no answer.
func askOf(t *testing.T, pack *art.Pack, i int) {
	t.Helper()
	switch i % 4 {
	case 0:
		if err := Load(pack); err != nil {
			t.Errorf("Load: %v", err)
		}
	case 1:
		if _, ok := Scene(pack, "", layout.Full(168, 116), 0, nil); !ok {
			t.Error("Scene(office) at 168x116 is none")
		}
	case 2:
		if _, ok := MinSize(pack, "open-floor"); !ok {
			t.Error("MinSize(open-floor) is none")
		}
	default:
		if err := Check(pack, "open-floor"); err != nil {
			t.Errorf("Check: %v", err)
		}
	}
}

func TestTheLayoutsAreParsedOncePerPack(t *testing.T) {
	pack := officePack(t)
	before := setLoads.Load()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { askOf(t, pack, i) })
	}
	wg.Wait()
	if got := setLoads.Load() - before; got != 1 {
		t.Errorf("eight asks of one pack, at once, parsed the layouts %d times; want once", got)
	}
	other := officePack(t)
	askOf(t, other, 0)
	askOf(t, pack, 1)
	if got := setLoads.Load() - before; got != 2 {
		t.Errorf("asking of another pack parsed the layouts %d times in all; want twice, once a pack", got)
	}
	// Each pack's layouts hold its own entries.
	for _, p := range []*art.Pack{pack, other} {
		f, ok := Named(p, "open-floor")
		if !ok {
			t.Fatal("Named(open-floor) found no layout")
		}
		for c, m := range f.Legend {
			if m.Entry != nil && p.Catalog()[m.Entry.Name] != m.Entry {
				t.Errorf("open-floor's %q is %s, an entry of another pack's", c, m.Entry.Name)
			}
		}
	}
}

func TestNamesParsesNoLayout(t *testing.T) {
	before := setLoads.Load()
	names := Names()
	if got := setLoads.Load() - before; got != 0 {
		t.Errorf("Names parsed the layouts %d times; want none", got)
	}
	s, err := bundled(worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	// The parts as the parsed files name them, each file parsed against the
	// pack it lays out with (packOf).
	parts := map[string]bool{}
	for _, name := range s.names {
		f, _ := fileOf(t, name)
		if f.Fallback != "" {
			parts[f.Fallback] = true
		}
		for _, e := range f.Exacts {
			parts[e.Layout] = true
		}
	}
	if want := listed(s.names, parts); !slices.Equal(names, want) {
		t.Errorf("Names() = %v; want what the parsed layouts list, %v", names, want)
	}
}

// Parsing the built-in layouts against a pack that lacks an entry some of them
// name, or one every office lays out, panics nowhere.
func TestAPackLackingEntriesPanicsNowhere(t *testing.T) {
	for _, name := range []string{"desk", "printer", "desk_chair", "area_rug"} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("a pack without %s: %v", name, r)
				}
			}()
			pack := officePackWithout(t, name)
			_ = Check(pack, "")
			for _, layoutName := range Names() {
				_ = Check(pack, layoutName)
				_, _ = Scene(pack, layoutName, layout.Full(168, 116), 1, nil)
				_, _ = MinSize(pack, layoutName)
			}
		}()
	}
}
