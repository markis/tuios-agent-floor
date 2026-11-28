package art

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

// catalogOf parses text's [furniture] entries, which may name its [sprites] by
// name.
func catalogOf(t *testing.T, text string) (map[string]*Furniture, error) {
	t.Helper()
	var m manifest
	md, err := toml.Decode(text, &m)
	if err != nil {
		t.Fatalf("decoding the test manifest: %v", err)
	}
	sprites := map[string]*Sprite{}
	for name := range m.Sprites {
		sprites[name] = nil
	}
	return buildCatalog(m.Furniture, md.Undecoded(), sprites)
}

func TestAnEntryParsesWithItsDefaults(t *testing.T) {
	c, err := catalogOf(t, `
[furniture.plant]
sprite = "plant"
visual = [6, 7]
footprint = [6, 3]
traits = ["loop"]`)
	if err != nil {
		t.Fatal(err)
	}
	want := &Furniture{
		Name: "plant", Sprite: "plant", Piece: Plant, HasPiece: true,
		Visual: image.Pt(6, 7), Footprint: image.Pt(6, 3), HasFootprint: true,
		Pad: 1, GroundX: "center", GroundY: "end", Pivot: "center", Approach: "NSEW", Chat: "none",
		Traits: []Trait{TraitLoop},
	}
	if !reflect.DeepEqual(c["plant"], want) {
		t.Errorf("got %+v, want %+v", c["plant"], want)
	}
	if f := c["plant"]; !f.Has(TraitLoop) || f.Has(TraitBusy) {
		t.Errorf("traits %v", f.Traits)
	}
}

func TestAnEntryReadsEveryKey(t *testing.T) {
	c, err := catalogOf(t, `
[furniture.stool]
visual = [0, 0]
occupies = true
dwell_ms = [100, 50]

[furniture.chair]
painter = "meeting_chair"
visual = [8, 9]
pad = 0
ground = ["start", "center"]
pivot = "top_left"
occupies = true
exclusive = true
dwell_ms = [100, 50]
approach = "NE"
pose = "sit"
chat = "group"
seat = "stool"
seats = [{dx = -6, dy = 2, facing = "north"}]`)
	if err != nil {
		t.Fatal(err)
	}
	want := &Furniture{
		Name: "chair", Painter: "meeting_chair", Visual: image.Pt(8, 9), Pad: 0,
		GroundX: "start", GroundY: "center", Pivot: "top_left", Occupies: true, Exclusive: true,
		DwellMS: [2]int{100, 50}, Approach: "NE", Pose: "sit", Chat: "group",
		Seats: []Seat{{DX: -6, DY: 2, Facing: North}}, Seat: "stool",
	}
	if len(c) != 2 || !reflect.DeepEqual(c["chair"], want) {
		t.Errorf("got %+v, want %+v", c["chair"], want)
	}
}

func TestEveryPoseParses(t *testing.T) {
	for _, pose := range []Pose{"", "sit", "side", "stand", "stand_side", "hold_coffee"} {
		c, err := catalogOf(t, "[furniture.spot]\nvisual = [0, 0]\npose = \""+string(pose)+"\"")
		if err != nil {
			t.Errorf("pose %q: %v", pose, err)
			continue
		}
		if got := c["spot"].Pose; got != pose {
			t.Errorf("pose %q parses as %q", pose, got)
		}
	}
}

func TestAPantryLikeEntryIsLegal(t *testing.T) {
	c, err := catalogOf(t, `
[furniture.pantry]
visual = [0, 0]
dwell_ms = [10000, 8000]`)
	if err != nil {
		t.Fatal(err)
	}
	f := c["pantry"]
	if f.Visual != (image.Point{}) || f.HasFootprint || f.DwellMS != [2]int{10000, 8000} {
		t.Errorf("%+v", f)
	}
}

func TestWhatIsWrongWithAnEntryNamesIt(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{"unknown trait", `visual = [6, 7]` + "\n" + `traits = ["lopp"]`, []string{"lopp"}},
		{"unknown key", "visual = [6, 7]\ncolour = 1", []string{"colour"}}, //nolint:misspell // the key under test,
		// A quoted entry name with a dot in it is one name.
		{
			"unknown key under a dotted name",
			"visual = [6, 7]\n" + `[furniture."thing.v2"]` + "\nvisual = [6, 7]\ncolour = 1", //nolint:misspell // the key under test
			[]string{`[furniture.thing.v2] has an unknown key "colour"`},                     //nolint:misspell // the key under test
		},
		{"unknown sprite", `sprite = "nope"` + "\nvisual = [6, 7]", []string{"nope"}},
		{"a density variant for a sprite", `sprite = "plant@4x"` + "\nvisual = [6, 7]", []string{"plant@4x"}},
		{"sprite and painter", `sprite = "plant"` + "\n" + `painter = "x"` + "\nvisual = [6, 7]", []string{"sprite", "painter"}},
		{"no visual", `sprite = "plant"`, []string{"visual"}},
		{"footprint over visual", "visual = [6, 7]\nfootprint = [9, 3]", []string{"footprint"}},
		{"occupies without dwell", "visual = [6, 7]\noccupies = true", []string{"dwell_ms"}},
		{"occupies with a zero dwell", "visual = [6, 7]\noccupies = true\ndwell_ms = [0, 0]", []string{"dwell_ms"}},
		{"bad approach", "visual = [6, 7]\n" + `approach = "NX"`, []string{"approach"}},
		{"approach out of order", "visual = [6, 7]\n" + `approach = "SN"`, []string{"approach"}},
		{"bad pose", "visual = [6, 7]\n" + `pose = "lying"`, []string{"pose"}},
		{"bad chat", "visual = [6, 7]\n" + `chat = "loud"`, []string{"chat"}},
		{"bad ground", "visual = [6, 7]\n" + `ground = ["middle", "end"]`, []string{"ground"}},
		{"bad pivot", "visual = [6, 7]\n" + `pivot = "corner"`, []string{"pivot"}},
		{"negative dwell", "visual = [6, 7]\ndwell_ms = [-1, 0]", []string{"dwell_ms"}},
		{"negative pad", "visual = [6, 7]\npad = -1", []string{"pad"}},
		{"seats without seat", "visual = [6, 7]\n" + `seats = [{dx = 0, dy = 0, facing = "north"}]`, []string{"seat"}},
		{"seat without seats", "visual = [6, 7]\n" + `seat = "thing"`, []string{"seats"}},
		{"seat names no entry", "visual = [6, 7]\n" + `seat = "nope"` + "\n" + `seats = [{dx = 0, dy = 0, facing = "north"}]`, []string{"nope"}},
		{
			"seat names an entry with no dwell",
			"visual = [6, 7]\n" + `seat = "idle"` + "\n" + `seats = [{dx = 0, dy = 0, facing = "north"}]` + "\n[furniture.idle]\nvisual = [1, 1]",
			[]string{"dwell_ms", "idle"},
		},
		{
			"seat names an entry that has seats",
			"visual = [6, 7]\n" + `seat = "twin"` + "\n" + `seats = [{dx = 0, dy = 0, facing = "north"}]` + "\n" +
				"[furniture.twin]\nvisual = [1, 1]\noccupies = true\ndwell_ms = [1, 1]\n" +
				`seat = "twin"` + "\n" + `seats = [{dx = 0, dy = 0, facing = "north"}]`,
			[]string{"seats", "twin"},
		},
		{"bad facing", "visual = [6, 7]\n" + `seats = [{dx = 0, dy = 0, facing = "up"}]`, []string{"facing"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := catalogOf(t, "[furniture.thing]\n"+tc.body)
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range append([]string{"furniture.thing"}, tc.want...) {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
}

func TestTheFirstBadEntryByNameIsReported(t *testing.T) {
	_, err := catalogOf(t, "[furniture.zed]\nvisual = [1]\n[furniture.abe]\nvisual = [1]")
	if err == nil || !strings.Contains(err.Error(), "furniture.abe") {
		t.Errorf("got %v", err)
	}
}

func TestThePackCarriesItsCatalog(t *testing.T) {
	k, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	names := k.FurnitureNames()
	if !slices.IsSorted(names) {
		t.Errorf("names %v are not sorted", names)
	}
	if f, ok := k.Furniture("no_such"); f != nil || ok {
		t.Errorf("Furniture(no_such) = %v, %v", f, ok)
	}
	b := k.Catalog()
	if len(b) != len(names) {
		t.Errorf("the catalog has %d entries, the pack names %d", len(b), len(names))
	}
	for _, n := range names {
		if b[n] == nil {
			t.Errorf("the catalog lacks %q", n)
		}
	}
}

// The pack's catalog is its own entries, the same at every parse.
func TestThePacksCatalogIsItsEntries(t *testing.T) {
	k, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	again, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	c := k.Catalog()
	if !reflect.DeepEqual(c, again.Catalog()) {
		t.Error("the office pack's catalog parsed afresh is not the first parse's")
	}
	for name, e := range c {
		if f, ok := k.Furniture(name); !ok || f != e {
			t.Errorf("Catalog()[%q] is not Furniture(%q)", name, name)
		}
	}
}

func TestABodyNamesItsSeatEntry(t *testing.T) {
	c, err := catalogOf(t, `
[furniture.sofa]
visual = [20, 7]
seat = "sofa_seat"
seats = [{dx = -6, dy = 0, facing = "south"}, {dx = 6, dy = 0, facing = "south"}]

[furniture.sofa_seat]
visual = [0, 0]
occupies = true
dwell_ms = [20000, 20000]
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := c["sofa"].Seat; got != "sofa_seat" {
		t.Errorf("Seat = %q, want sofa_seat", got)
	}
	if got := c["sofa_seat"].Seat; got != "" {
		t.Errorf("an entry with no seats has Seat %q", got)
	}
}
