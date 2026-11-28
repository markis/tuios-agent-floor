package layout

import (
	"bytes"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"tuios-office/assets"
	"tuios-office/internal/scene/art"
)

// plainFloor is a small valid floor on a 120x90 pane, the smallest size the
// engine's own sizes fit comfortably: the floor runs from row 27 to row 90, the
// elevator threshold stands at (107, 31), and nothing stands there.
func plainFloor(t *testing.T) *Floor {
	t.Helper()
	cat := art.Bundled().Catalog()
	piece := func(name string) *art.Furniture {
		f, ok := cat[name]
		if !ok {
			t.Fatalf("the catalog has no %s", name)
		}
		return f
	}
	vp := Full(120, 90)
	inner, _ := vp.Inner()
	top := topMarginOf(officeRoom(), vp.Size.H, inner.Y)
	const laneH = 12
	f := &Floor{
		Pack:     art.Bundled(),
		Viewport: vp,
		Regions: []Region{
			{Name: "floor", Bounds: Bounds{0, top, 120, 90 - top}, Wander: 1},
			{Name: "lane", Bounds: Bounds{0, 90 - laneH, 120, laneH}},
		},
		Lane: "lane",
		Pieces: []Placed{
			{Piece: piece("lounge_couch"), At: Point{30, top + 9}, Facing: art.North},
			{Piece: piece("printer"), At: Point{60, 84}, Facing: art.South},
			{Piece: piece("plant"), At: Point{110, top + 18}, Facing: art.South, Optional: 1},
		},
	}
	for i := range 4 {
		f.Desks = append(f.Desks, HomeDesk{At: Point{6 + 26*i, top + 20}, Facing: art.South})
	}
	if err := f.Check(); err != nil {
		t.Fatalf("plainFloor is not valid: %v", err)
	}
	return f
}

func TestAPlainFloorChecksClean(t *testing.T) {
	if err := plainFloor(t).Check(); err != nil {
		t.Fatal(err)
	}
}

// wrongFloor is one way to spoil plainFloor, and what Check's error must name.
type wrongFloor struct {
	name   string
	mutate func(*Floor)
	want   []string
}

// anotherOfficePack is the office pack parsed a second time: its catalog's
// entries are equal to art.Bundled()'s, and are not them.
var anotherOfficePack = sync.OnceValue(func() *art.Pack {
	k, err := art.LoadBundled()
	if err != nil {
		panic(err)
	}
	return k
})

// officePackWithout is the office pack with its catalog's entry called name
// cut from its manifest, parsed afresh.
func officePackWithout(name string) *art.Pack {
	src, err := fs.ReadFile(assets.FS, "themes/office/pack.toml")
	if err != nil {
		panic(err)
	}
	head := []byte("[furniture." + name + "]\n")
	start := bytes.Index(src, head)
	if start < 0 {
		panic("the office pack has no " + string(head))
	}
	end := start + len(head) + bytes.Index(src[start+len(head):], []byte("\n["))
	fsys := fstest.MapFS{"pack.toml": {Data: append(slices.Clone(src[:start]), src[end+1:]...)}}
	sprites, err := fs.Sub(assets.FS, "themes/office/sprites")
	if err != nil {
		panic(err)
	}
	err = fs.WalkDir(sprites, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(sprites, p)
		fsys["sprites/"+p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		panic(err)
	}
	k, err := art.LoadPack(fsys, ".")
	if err != nil {
		panic(err)
	}
	return k
}

// edited is fsys with the file called name holding data.
type edited struct {
	fs.FS
	name string
	data []byte
}

func (e edited) Open(name string) (fs.File, error) {
	if name == e.name {
		return fstest.MapFS{name: {Data: e.data}}.Open(name)
	}
	return e.FS.Open(name)
}

// officePackWhere is the office pack with the text from of its manifest
// written as to, and what loading it says.
func officePackWhere(t *testing.T, from, to string) (*art.Pack, error) {
	t.Helper()
	const manifest = "themes/office/pack.toml"
	src, err := fs.ReadFile(assets.FS, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(src, []byte(from)) != 1 {
		t.Fatalf("the office pack does not say %q once", from)
	}
	return art.LoadPack(edited{assets.FS, manifest, bytes.Replace(src, []byte(from), []byte(to), 1)}, "themes/office")
}

// wrongFloors is every way to spoil plainFloor that a rule of Check finds.
func wrongFloors() []wrongFloor {
	cat := art.Bundled().Catalog()
	// A couch like the catalog's that is not its entry.
	couch := *cat["lounge_couch"]
	return []wrongFloor{
		{"no pack", func(f *Floor) { f.Pack = nil }, []string{"no pack"}},
		{"a pack lacking an entry the office lays out", func(f *Floor) { f.Pack = officePackWithout("desk") }, []string{
			"pack: desk", "every office lays out",
		}},
		// Its entries are like the office pack's, and are not them.
		{"another pack", func(f *Floor) { f.Pack = anotherOfficePack() }, []string{"piece 0 lounge_couch", "not the catalog's own entry"}},
		{"no desks", func(f *Floor) { f.Desks = nil }, []string{"desk"}},
		{"a desk outside the floor", func(f *Floor) { f.Desks[0].At = Point{500, 500} }, []string{"desk 0"}},
		{"a desk facing east", func(f *Floor) { f.Desks[1].Facing = art.East }, []string{"desk 1", "east", "a desk faces north or south"}},
		{"a desk facing west", func(f *Floor) { f.Desks[2].Facing = art.West }, []string{"desk 2", "west"}},
		{"a desk facing 9", func(f *Floor) { f.Desks[0].Facing = art.Facing(9) }, []string{"desk 0", "facing 9"}},
		{"a desk cap of 0", func(f *Floor) { f.MaxDesks = new(0) }, []string{"MaxDesks 0", "seat someone"}},
		{"a desk cap below 0", func(f *Floor) { f.MaxDesks = new(-1) }, []string{"MaxDesks -1", "seat someone"}},
		// Turned East, its seats run north to south, the first on row 24, above
		// the floor's first, 27.
		{"a couch turned east against the wall", func(f *Floor) {
			f.Pieces[0].At, f.Pieces[0].Facing = Point{30, 30}, art.East
		}, []string{"piece 0 lounge_couch", "(30,24)", "outside the floor"}},
		// Its west stand, 13 west of its middle, is off the canvas.
		{"an island against the west wall", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["kitchen_island"], At: Point{10, 60}, Facing: art.South})
		}, []string{"piece 3 kitchen_island", "(-3,60)", "outside the floor"}},
		// A stop on the wall is visited at its art's middle, on the band.
		{"a printer on the wall", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["printer"], At: Point{60, 0}, Facing: art.South, OnWall: true})
		}, []string{"piece 3 printer", "(60,23)", "outside the floor"}},
		{"a couch seat placed alone", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["couch_seat"], At: Point{70, 62}, Facing: art.South})
		}, []string{"piece 3 couch_seat", "a seat is placed through its body"}},
		{"a sofa seat placed alone", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["meeting_sofa_seat"], At: Point{70, 62}, Facing: art.South})
		}, []string{"piece 3 meeting_sofa_seat", "a seat is placed through its body"}},
		{"an island stand placed alone", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["island_stand"], At: Point{70, 62}, Facing: art.South})
		}, []string{"piece 3 island_stand", "a seat is placed through its body"}},
		{"a finish with no width", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["area_rug"], Bounds: Bounds{10, 40, 0, 10}}}
		}, []string{"finish 0 area_rug", "empty"}},
		{"a finish leading the row it sorts at, lying flat", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["area_rug"], Bounds: Bounds{19, 36, 22, 7}, Lead: 2}}
		}, []string{"finish 0 area_rug", "lead 2", "only a sorted finish has a lead"}},
		{"a sorted finish leading by -1", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["area_rug"], Bounds: Bounds{19, 36, 22, 7}, Sorted: true, Lead: -1}}
		}, []string{"finish 0 area_rug", "lead -1", "sorts at its top row or north of it"}},
		{"a finish with a negative box", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["area_rug"], Bounds: Bounds{10, 40, 10, -4}}}
		}, []string{"finish 0 area_rug", "empty"}},
		// Row 60 from column 0 to 80, and from 40 to 120: the first's solid run
		// would cover a door in the second.
		{"two walls on one line that overlap", func(f *Floor) {
			f.Regions = append(f.Regions,
				Region{Name: "a", Bounds: Bounds{0, 50, 80, 10}},
				Region{Name: "b", Bounds: Bounds{40, 60, 80, 10}})
			f.Walls = []WallEdge{{Region: "a", Side: art.South}, {Region: "b", Side: art.North, Doors: []int{50}}}
		}, []string{`"a" south`, `"b" north`, "overlap"}},
		{"a wall inside another on one line", func(f *Floor) {
			f.Regions = append(f.Regions,
				Region{Name: "a", Bounds: Bounds{0, 50, 120, 10}},
				Region{Name: "b", Bounds: Bounds{40, 60, 30, 10}})
			f.Walls = []WallEdge{{Region: "b", Side: art.North, Doors: []int{50}}, {Region: "a", Side: art.South}}
		}, []string{`"b" north`, `"a" south`, "overlap"}},
		{"a nil piece", func(f *Floor) { f.Pieces[2].Piece = nil }, []string{"piece 2"}},
		{"the printer on the window wall", func(f *Floor) { f.Pieces[1].At.Y = 2 }, []string{"printer"}},
		// Its 8 rows from 16 to 23, all on the apron above the floor's first, 27.
		{"the printer standing on the apron", func(f *Floor) { f.Pieces[1].At.Y = 20 }, []string{"piece 1 printer", "row 23", "27"}},
		{"a plant facing east", func(f *Floor) { f.Pieces[2].Facing = art.East }, []string{"piece 2 plant", "east", "any other piece south"}},
		{
			"the printer facing 7", func(f *Floor) { f.Pieces[1].Facing = art.Facing(7) },
			[]string{"piece 1 printer", "facing 7", "north, south, east or west"},
		},
		{"the couch facing 9", func(f *Floor) { f.Pieces[0].Facing = art.Facing(9) }, []string{"piece 0 lounge_couch", "facing 9"}},
		{"two regions named lane", func(f *Floor) {
			f.Regions = append(f.Regions, Region{Name: "lane", Bounds: Bounds{0, 40, 10, 10}})
		}, []string{"lane"}},
		{"a region with no name", func(f *Floor) { f.Regions[0].Name = "" }, []string{"region"}},
		{"an empty region", func(f *Floor) { f.Regions[1].Bounds.W = 0 }, []string{"lane", "empty"}},
		{"a region off the floor", func(f *Floor) { f.Regions[0].Bounds.Y = 0 }, []string{"region", "outside"}},
		{"a plant with no facing set", func(f *Floor) { f.Pieces[2].Facing = art.North }, []string{"piece 2", "plant", "north", "south"}},
		{"a wall piece off the wall's columns", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["notice_board"], At: Point{500, 0}, Facing: art.South, OnWall: true})
		}, []string{"piece 3", "notice_board", "500"}},
		{"a finish with no piece", func(f *Floor) { f.Finishes = []Finish{{Bounds: Bounds{10, 40, 10, 10}}} }, []string{"finish 0", "(10,40)"}},
		{"a lane that is no region", func(f *Floor) { f.Lane = "nope" }, []string{"nope"}},
		{"a wall on no region", func(f *Floor) { f.Walls = []WallEdge{{Region: "nope", Side: art.East}} }, []string{"nope"}},
		{"a door at 140", func(f *Floor) { f.Walls = []WallEdge{{Region: "lane", Side: art.North, Doors: []int{140}}} }, []string{"140"}},
		{"two walls on one side", func(f *Floor) {
			f.Walls = []WallEdge{{Region: "lane", Side: art.North}, {Region: "lane", Side: art.North}}
		}, []string{"lane", "side"}},
		{"a finish that is the printer", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["printer"], Bounds: Bounds{10, 40, 10, 10}}}
		}, []string{"printer", "area"}},
		{"a finish off the floor", func(f *Floor) {
			f.Finishes = []Finish{{Piece: cat["runner"], Bounds: Bounds{10, 0, 10, 10}}}
		}, []string{"runner", "outside"}},
		{"a blocked box over the threshold", func(f *Floor) { f.Blocked = []Bounds{{100, 28, 20, 10}} }, []string{"threshold"}},
		{"a desk over the threshold", func(f *Floor) { f.Desks[0].At = Point{100, 27} }, []string{"desk 0", "threshold"}},
		{"a piece over the threshold", func(f *Floor) { f.Pieces[2].At = Point{107, 30} }, []string{"plant", "threshold"}},
		{"a second couch on the first", func(f *Floor) { f.Pieces = append(f.Pieces, f.Pieces[0]) }, []string{"couch_seat"}},
		{"a viewport 10x10", func(f *Floor) { f.Viewport = Full(10, 10) }, []string{"viewport"}},
		{"a wall with two doors", func(f *Floor) {
			f.Walls = []WallEdge{{Region: "lane", Side: art.North, Doors: []int{20, 70}}}
		}, []string{"lane", "north", "2 doors", "one door a wall"}},
		{"two walls that are one, with a door each", func(f *Floor) {
			f.Regions = append(f.Regions, Region{Name: "upper", Bounds: Bounds{0, 66, 120, 12}})
			f.Walls = []WallEdge{{Region: "upper", Side: art.South, Doors: []int{30}}, {Region: "lane", Side: art.North, Doors: []int{70}}}
		}, []string{"upper", "lane", "2 doors", "one door a wall"}},
		{"three walls on one run, two doors between them", func(f *Floor) {
			f.Regions = append(f.Regions,
				Region{Name: "a", Bounds: Bounds{0, 50, 120, 10}},
				Region{Name: "b", Bounds: Bounds{0, 60, 120, 10}},
				Region{Name: "c", Bounds: Bounds{0, 60, 120, 18}})
			f.Walls = []WallEdge{
				{Region: "a", Side: art.South},
				{Region: "b", Side: art.North, Doors: []int{30}},
				{Region: "c", Side: art.North, Doors: []int{70}},
			}
		}, []string{`"b" north`, `"c" north`, "2 doors", "one door a wall"}},
		{"a wall on no side", func(f *Floor) {
			f.Walls = []WallEdge{{Region: "lane", Side: art.Facing(7)}}
		}, []string{"lane", "7", "north, south, east or west"}},
		{"a piece the catalog lacks", func(f *Floor) {
			f.Pieces[2].Piece = &art.Furniture{Name: "ghost", HasPiece: true}
		}, []string{"piece 2 ghost", "not the catalog's own entry"}},
		{"a copy of the catalog's couch", func(f *Floor) { f.Pieces[0].Piece = &couch }, []string{"piece 0 lounge_couch", "catalog's own"}},
		{"a finish the catalog lacks", func(f *Floor) {
			f.Finishes = []Finish{{Piece: &art.Furniture{Name: "rug", Traits: []art.Trait{art.TraitArea}}, Bounds: Bounds{10, 40, 10, 10}}}
		}, []string{"finish 0 rug", "not the catalog's own"}},
		{"a desk placed as a piece", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["desk"], At: Point{70, 62}, Facing: art.South})
		}, []string{"piece 3 desk", "a desk is seated through Desks, not placed as a piece"}},
		// One stands at the printer; nobody sits on it.
		{"the printer sorting south of its sitters", func(f *Floor) { f.Pieces[1].SortSouth = true }, []string{
			"piece 1 printer", "sorts at its art's south row under its sitters, and nobody sits on it",
		}},
		{"a plant sorting south of its sitters", func(f *Floor) { f.Pieces[2].SortSouth = true }, []string{"piece 2 plant", "nobody sits on it"}},
		{"a notice board on the band and on the wall", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["notice_board"], At: Point{90, 0}, Facing: art.South, OnWall: true, OnBand: true})
		}, []string{"piece 3 notice_board", "hangs on the wall or on the band, not both"}},
		{"a printer on the band", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["printer"], At: Point{60, 0}, Facing: art.South, OnBand: true})
		}, []string{"piece 3 printer", "a stop or a body hangs on no band"}},
		{"a couch on the band", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["lounge_couch"], At: Point{70, 0}, Facing: art.North, OnBand: true})
		}, []string{"piece 3 lounge_couch", "a stop or a body hangs on no band"}},
		{"a notice board on the band off the wall's columns", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["notice_board"], At: Point{500, 0}, Facing: art.South, OnBand: true})
		}, []string{"piece 3 notice_board", "500", "outside the floor"}},
		// 8 wide from column 115, it runs past the inner area's last, 119.
		{"a notice board on the band across the wall's east end", func(f *Floor) {
			f.Pieces = append(f.Pieces, Placed{Piece: cat["notice_board"], At: Point{115, 0}, Facing: art.South, OnBand: true})
		}, []string{"piece 3 notice_board", "115", "outside the floor"}},
	}
}

// A piece on the band hangs its art's foot NoticeBoardSill rows above the band's
// last row; a band too short to hold the art below the canvas's first row holds
// none. The shortest band a pane has holds every piece of today's office Check
// lets hang; a taller piece drawn from [sprites] art, which only a layout file
// places, Check refuses there (below).
func TestTheBandHoldsWhatFitsAboveItsSill(t *testing.T) {
	// The least top margin, under no inset: a band 16 rows deep.
	top := minWallDepth(officeRoom())
	if y, ok := bandTop(officeRoom(), top, 14); y != 0 || !ok {
		t.Errorf("a piece 14 tall on the shortest band hangs from row %d (%t), want row 0", y, ok)
	}
	if y, ok := bandTop(officeRoom(), top, 15); ok {
		t.Errorf("a piece 15 tall hangs on the shortest band, from row %d", y)
	}
	for name, e := range art.Bundled().Catalog() {
		if len(e.Seats) > 0 || e.DwellMS != ([2]int{}) || e.HasSprite {
			continue
		}
		if _, ok := bandTop(officeRoom(), top, e.Visual.Y); !ok {
			t.Errorf("%s, %d tall, does not fit the shortest band: Check now refuses it there", name, e.Visual.Y)
		}
	}
}

// Check refuses a piece too tall for the band it hangs on, here the study
// room's bookcase on the shortest band, and takes it on a deeper one.
func TestABandTooShortForAPieceRefusesIt(t *testing.T) {
	bookcase := art.Bundled().Catalog()["study_bookcase"]
	if bookcase == nil {
		t.Fatal("the catalog has no study_bookcase")
	}
	if _, ok := bandTop(officeRoom(), minWallDepth(officeRoom()), bookcase.Visual.Y); ok {
		t.Fatalf("premise: study_bookcase, %d tall, fits the shortest band", bookcase.Visual.Y)
	}
	for _, h := range []int{60, 90} {
		f := plainFloor(t)
		f.Viewport = Full(120, h)
		inner, _ := f.Viewport.Inner()
		top := topMarginOf(officeRoom(), h, inner.Y)
		f.Regions = []Region{
			{Name: "floor", Bounds: Bounds{0, top, 120, h - top}, Wander: 1},
			{Name: "lane", Bounds: Bounds{0, h - 12, 120, 12}},
		}
		f.Pieces = []Placed{{Piece: bookcase, At: Point{40, 0}, Facing: art.South, OnBand: true}}
		for i := range f.Desks {
			f.Desks[i].At.Y = top + 4
		}
		err := f.Check()
		switch _, fits := bandTop(officeRoom(), top, bookcase.Visual.Y); {
		case fits && err != nil:
			t.Errorf("a %d-row pane, band from top margin %d: Check refuses the bookcase: %v", h, top, err)
		case !fits && !errors.Is(err, errFloorBandShort):
			t.Errorf("a %d-row pane, band from top margin %d: Check says %v; want the band too short", h, top, err)
		case h == 60 && fits:
			t.Errorf("premise: a 60-row pane's band, from top margin %d, holds the bookcase", top)
		}
	}
}

func TestWhatIsWrongWithAFloorNamesIt(t *testing.T) {
	for _, tc := range wrongFloors() {
		t.Run(tc.name, func(t *testing.T) {
			f := plainFloor(t)
			tc.mutate(f)
			err := f.Check()
			if err == nil {
				t.Fatal("Check found nothing wrong")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not name %q", err, w)
				}
			}
		})
	}
}

// A piece's art may reach up onto the apron above the top margin, as today's
// fish tank does at (60,29), its 11 rows from 24 to 34, so long as the row it
// stands on is on the floor.
func TestAPieceMayReachAboveTheFloorItStandsOn(t *testing.T) {
	f := plainFloor(t)
	f.Pieces = append(f.Pieces, Placed{Piece: catalogPiece(t, "fish_tank"), At: Point{60, 29}, Facing: art.South})
	if err := f.Check(); err != nil {
		t.Fatal(err)
	}
	wantAllInReach(t, mustBuild(t, f))
}

// Every piece today's office stands on its floor, placed where today's roster
// draws it, stands where Check lets a piece stand: its art inside the inner
// area, the row it stands on at or below the top margin. The fish tank and the
// floor lamp reach above it on most floors.
func TestTodaysPiecesStandWhereCheckLetsThem(t *testing.T) {
	skip := map[FixtureKind]bool{
		// Desks, and what is drawn with them: a Floor seats them through Desks.
		FixtureDesk: true, FixtureFilingCabinet: true, FixtureDeskChair: true,
		// Wall decor, which hangs on the band.
		FixtureWall: true, FixtureNoticeBoard: true,
	}
	checked := 0
	for _, v := range goldenViewports() {
		for floor := range goldenFloors {
			s, ok := Compute(art.Bundled(), v, nil, FloorSeed(floor))
			if !ok {
				continue
			}
			for i, fx := range s.Fixtures() {
				if fx.Furniture == "" || fx.Backdrop || skip[fx.Kind] {
					continue
				}
				p, _ := asPlaced(&fx, s.TopMargin)
				if err := p.checkStanding(officeRoom(), i, s.Inner, s.TopMargin); err != nil {
					t.Errorf("%v floor %d: %v", v, floor, err)
				}
				checked++
			}
		}
	}
	if checked == 0 {
		t.Fatal("premise: no floor stands a piece")
	}
}

// A stop or a body faces any of the four ways: today's snack shelf faces West,
// its meeting chairs East and West.
func TestAStopOrABodyFacesAnyOfTheFourWays(t *testing.T) {
	for _, facing := range []art.Facing{art.North, art.South, art.East, art.West} {
		f := plainFloor(t)
		f.Pieces[0].Facing = facing // the couch, a body
		f.Pieces[1].Facing = facing // the printer, a stop
		if err := f.Check(); err != nil {
			t.Errorf("a couch and a printer facing %s: %v", facingName(facing), err)
		}
	}
}

// A piece that is no stop and has no seats faces South, or North too where its
// entry has flip_back, which draws its back view; no catalog entry is such a
// piece today.
func TestDecorFacesSouthOrShowsItsBack(t *testing.T) {
	plant := catalogPiece(t, "plant")
	screen := *plant
	screen.Name, screen.Traits = "screen", []art.Trait{art.TraitFlipBack}
	for _, tc := range []struct {
		piece  *art.Furniture
		facing art.Facing
		ok     bool
	}{
		{plant, art.South, true},
		{plant, art.North, false},
		{plant, art.East, false},
		{&screen, art.South, true},
		{&screen, art.North, true},
		{&screen, art.East, false},
		{&screen, art.West, false},
		{&screen, art.Facing(7), false},
	} {
		err := Placed{Piece: tc.piece, Facing: tc.facing}.checkFacing(4)
		if (err == nil) != tc.ok {
			t.Errorf("%s facing %s: %v, want ok %t", tc.piece.Name, facingName(tc.facing), err, tc.ok)
		}
		if err != nil && !strings.Contains(err.Error(), "piece 4 "+tc.piece.Name+": "+facingName(tc.facing)) {
			t.Errorf("error %q does not name the piece and its facing", err)
		}
	}
}

func TestAFacingHasAName(t *testing.T) {
	for facing, want := range map[art.Facing]string{
		art.North: "north", art.South: "south", art.East: "east", art.West: "west",
		art.Facing(7): "facing 7", art.Facing(-1): "facing -1",
	} {
		if got := facingName(facing); got != want {
			t.Errorf("facingName(%d) = %q, want %q", facing, got, want)
		}
	}
}

// Two rooms side by side, each walled on the row under it: their runs share
// only the column where they meet, and are two walls, a door each.
func TestWallsThatTouchEndToEndAreTwo(t *testing.T) {
	f := plainFloor(t)
	f.Regions = append(f.Regions,
		Region{Name: "a", Bounds: Bounds{0, 50, 60, 10}},
		Region{Name: "b", Bounds: Bounds{60, 50, 60, 10}})
	f.Walls = []WallEdge{{Region: "a", Side: art.South, Doors: []int{50}}, {Region: "b", Side: art.South, Doors: []int{50}}}
	if err := f.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestANilFloorIsAnError(t *testing.T) {
	var f *Floor
	if err := f.Check(); err == nil || !strings.Contains(err.Error(), "no floor") {
		t.Errorf("a nil floor's Check: %v", err)
	}
	if s, err := Build(nil); s != nil || err == nil {
		t.Errorf("Build(nil) gave %v, %v", s, err)
	}
}

func TestOneDoorOnBothFacesOfAWallIsOneDoor(t *testing.T) {
	f := plainFloor(t)
	f.Regions = append(f.Regions,
		Region{Name: "a", Bounds: Bounds{0, 50, 120, 10}},
		Region{Name: "b", Bounds: Bounds{0, 60, 120, 10}})
	f.Walls = []WallEdge{{Region: "a", Side: art.South, Doors: []int{50}}, {Region: "b", Side: art.North, Doors: []int{50}}}
	if err := f.Check(); err != nil {
		t.Fatal(err)
	}
	s, err := Build(f)
	if err != nil {
		t.Fatal(err)
	}
	var runs []WallPiece
	for _, p := range s.WallPieces {
		if p.Axis == Horizontal && p.Line == 60 {
			runs = append(runs, p)
		}
	}
	if len(runs) != 2 || runs[1].Start-runs[0].End != doorGap {
		t.Errorf("row 60 holds %+v, want two runs either side of one doorway", runs)
	}
}

func TestTheFloorBoxIsTheFloorCheckFinds(t *testing.T) {
	// The plain floor's pane: the floor runs from row 27 to the pane's foot.
	if box, ok := FloorBoxIn(officeRoom(), Full(120, 90)); !ok || box != (Bounds{0, 27, 120, 63}) {
		t.Errorf("FloorBoxIn(office, Full(120, 90)) = %+v, %v, want {0 27 120 63}, true", box, ok)
	}
	// Under insets the box starts at the inner area's west edge.
	framed := Viewport{Size: Size{226, 150}, Insets: Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}}
	top := topMarginOf(officeRoom(), 150, 2)
	if box, ok := FloorBoxIn(officeRoom(), framed); !ok || box != (Bounds{3, top, 220, 148 - top}) {
		t.Errorf("FloorBoxIn(office, %+v) = %+v, %v, want {3 %d 220 %d}, true", framed, box, ok, top, 148-top)
	}
	// Where Check finds no office on the pane, there is no box.
	for _, v := range []Viewport{Full(0, 0), Full(20, 90), Full(120, 20), {Size: Size{120, 90}, Insets: Insets{Left: 120}}} {
		_, ok := FloorBoxIn(officeRoom(), v)
		err := (&Floor{Pack: art.Bundled(), Viewport: v}).Check()
		if ok || !errors.Is(err, errFloorViewport) {
			t.Errorf("%+v: FloorBox ok %v, Check %v; want no box, as Check finds no office", v, ok, err)
		}
	}
}

// FloorBox, for the callers that have no pack yet, is FloorBoxIn the office
// theme's room.
func TestTheStopgapFloorBoxIsTheOfficeRooms(t *testing.T) {
	for _, v := range []Viewport{Full(120, 90), Full(20, 90), Full(55, 45), {Size: Size{226, 150}, Insets: Insets{Top: 2, Left: 3}}} {
		box, ok := FloorBox(v)
		want, wantOK := FloorBoxIn(officeRoom(), v)
		if box != want || ok != wantOK {
			t.Errorf("%+v: FloorBox %+v %v, FloorBoxIn %+v %v", v, box, ok, want, wantOK)
		}
	}
}

func TestACouchNextDoorSharesNoSeat(t *testing.T) {
	f := plainFloor(t)
	next := f.Pieces[0]
	next.At.X += 40
	f.Pieces = append(f.Pieces, next)
	if err := f.Check(); err != nil {
		t.Fatal(err)
	}
}

// floorsThatAreNoOffice is floors far from plainFloor that seat no office.
func floorsThatAreNoOffice() map[string]*Floor {
	return map[string]*Floor{
		"nil":           nil,
		"empty":         {},
		"no pack":       {Viewport: Full(120, 90), Desks: []HomeDesk{{}}},
		"zero viewport": {Pack: art.Bundled(), Viewport: Full(0, 0), Desks: []HomeDesk{{}}, Pieces: []Placed{{}}},
		"zero size":     {Pack: art.Bundled(), Viewport: Viewport{Size: Size{0, 90}}},
		"negative": {
			Pack:     art.Bundled(),
			Viewport: Full(120, 90),
			Desks:    []HomeDesk{{At: Point{-5, -5}}},
			Pieces:   []Placed{{Piece: art.Bundled().Catalog()["printer"], At: Point{-9, -9}}},
			Regions:  []Region{{Name: "a", Bounds: Bounds{-1, -1, -3, -3}}},
			Blocked:  []Bounds{{-1, -1, -1, -1}},
			Finishes: []Finish{{Piece: art.Bundled().Catalog()["runner"], Bounds: Bounds{-1, -1, -1, -1}}},
		},
		"insets leave nothing": {Pack: art.Bundled(), Viewport: Viewport{Size: Size{120, 90}, Insets: Insets{Top: 100}}},
	}
}

func TestCheckNeverPanics(t *testing.T) {
	for name, f := range floorsThatAreNoOffice() {
		t.Run(name, func(t *testing.T) {
			if err := f.Check(); err == nil {
				t.Error("Check passed a floor that is no office")
			}
		})
	}
}

func TestSeatsTurnWithTheirBody(t *testing.T) {
	seat := art.Seat{DX: 6, DY: 2, Facing: art.East}
	tests := []struct {
		facing         art.Facing
		dx, dy         int
		wantSeatFacing art.Facing
	}{
		{art.South, 6, 2, art.East},
		{art.North, -6, -2, art.West},
		{art.East, 2, -6, art.North},
		{art.West, -2, 6, art.South},
	}
	for _, tc := range tests {
		got := turnSeat(seat, tc.facing)
		if want := (art.Seat{DX: tc.dx, DY: tc.dy, Facing: tc.wantSeatFacing}); got != want {
			t.Errorf("facing %d: got %+v, want %+v", tc.facing, got, want)
		}
	}
}

// No catalog body has two seats on one cell, and Check refuses a piece that is
// not the catalog's own entry: the rule is its helper's, checkSeats.
func TestTwoSeatsOfOnePieceOnOneCell(t *testing.T) {
	f := plainFloor(t)
	bench := *art.Bundled().Catalog()["lounge_couch"]
	bench.Seats = []art.Seat{{DX: 1, Facing: art.North}, {DX: 1, Facing: art.North}}
	f.Pieces[0].Piece = &bench
	err := f.checkSeats(plainTop(f))
	if err == nil || !strings.Contains(err.Error(), "piece 0 has two seats on one cell") {
		t.Fatalf("got %v", err)
	}
}

// Every catalog entry an agent rests at has a pose the figure shows (the
// catalog's parser refuses any other), and Check refuses a piece that is not
// the catalog's own entry, so what checkRests finds is reached through it
// alone.
func TestARestTheFigureCannotShowIsNamed(t *testing.T) {
	cat := art.Bundled().Catalog()
	bench := *cat["lounge_couch"]
	bench.Seat = "nope"
	// A couch whose seats are desks: its sitters would have no pose.
	deskBench := *cat["lounge_couch"]
	deskBench.Seat = "desk"
	// A printer an agent would stand at with no pose to be shown in.
	idle := *cat["printer"]
	idle.Name, idle.Pose = "idle_printer", ""
	for _, tc := range []struct {
		name  string
		piece *art.Furniture
		want  []string
	}{
		{"a seat entry the catalog lacks", &bench, []string{"piece 0", "lounge_couch", "nope"}},
		{"a stop with no pose", &idle, []string{"piece 0", "idle_printer", "pose"}},
		{"a body whose seats have no pose", &deskBench, []string{"piece 0", "lounge_couch", "desk", "pose"}},
	} {
		err := checkRests(art.Bundled(), 0, tc.piece)
		if err == nil {
			t.Errorf("%s: checkRests found nothing wrong", tc.name)
			continue
		}
		for _, w := range tc.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: error %q does not name %q", tc.name, err, w)
			}
		}
	}
	for name, e := range cat {
		if !e.Has(art.TraitDesk) {
			if err := checkRests(art.Bundled(), 0, e); err != nil {
				t.Errorf("the catalog's %s: %v", name, err)
			}
		}
	}
}
