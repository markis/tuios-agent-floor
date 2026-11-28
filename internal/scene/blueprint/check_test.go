package blueprint

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"tuios-office/assets"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
	"tuios-office/internal/scene/world/worldtest"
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
	// study_chest is no entry every office lays out, and only study-room names it.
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
	for _, want := range []string{"theme office", "bulletin_board", "every office lays out"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Check(a pack without bulletin_board, office-standard) = %q; want it to name %q", err, want)
		}
	}
	if _, ok := Scene(pack, "office-standard", layout.Full(168, 116), 0, nil); ok {
		t.Error("Scene(a pack without bulletin_board, office-standard) is an office; want none")
	}
}

func TestEveryLayoutChecksAgainstTheOfficePack(t *testing.T) {
	for _, name := range append(Names(), "") {
		if err := Check(worldtest.Office().Pack, name); err != nil {
			t.Errorf("Check(the office pack, %q) = %v", name, err)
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
	// The parts as the parsed files name them.
	parts := map[string]bool{}
	for _, f := range s.files {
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
