package art

import (
	"image"
	"slices"
	"strings"
	"testing"
)

func TestTheOfficePackLoads(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	for p := range PieceCount {
		s := pack.Piece(p)
		if s == nil || len(s.Frames()) == 0 {
			t.Errorf("%s has no frame", p.Name())
		}
	}
	if pack.Palette() == nil {
		t.Error("no palette")
	}
}

func TestAPackKnowsTheThemeItIsOf(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	if got := pack.Theme(); got != "office" {
		t.Errorf("the bundled pack's Theme() = %q; want office", got)
	}
}

func TestBundledPackLoadsNoDensityVariant(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	for p := range PieceCount {
		if strings.Contains(p.Name(), "@") {
			t.Errorf("piece name %q holds @", p.Name())
		}
	}
	for _, name := range pack.loaded {
		if strings.Contains(name, "@") {
			t.Errorf("loaded %q", name)
		}
	}
}

func TestBundledDeskMarksAndWalks(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	desk := pack.Piece(Desk)
	if w := desk.FrameAt(0).W(); w != 14 {
		t.Errorf("desk width %d, want 14", w)
	}
	for _, c := range []struct {
		prop string
		x, y int
	}{{"cup", 2, 2}, {"tower", 11, 4}} {
		if at := pack.DeskMark(South, c.prop); at.X != c.x || at.Y != c.y {
			t.Errorf("%s mark (%d,%d), want (%d,%d)", c.prop, at.X, at.Y, c.x, c.y)
		}
	}
	for _, p := range []Piece{Walking, WalkingBack, WalkingCoffee, CatWalk, DogWalk, LobsterWalk} {
		if pack.Piece(p).Stride() == 0 {
			t.Errorf("%s has no stride", p.Name())
		}
	}
	// regression pins of the port's own result, not reference values
	for _, c := range []struct {
		f      Facing
		dx, dy int
	}{{South, 1, 1}, {North, 12, 1}} {
		if at := pack.BulbOffset(c.f); at.X != c.dx || at.Y != c.dy {
			t.Errorf("bulb offset facing %d (%d,%d), want (%d,%d)", c.f, at.X, at.Y, c.dx, c.dy)
		}
	}
}

func TestEveryPieceRoundTripsItsName(t *testing.T) {
	for p := range PieceCount {
		got, ok := pieceNamed(p.Name())
		if !ok || got != p {
			t.Errorf("%s -> %v %v", p.Name(), got, ok)
		}
	}
	if _, ok := pieceNamed("idle"); ok {
		t.Error("idle is no piece")
	}
	if _, ok := pieceNamed("desk@4x"); ok {
		t.Error("desk@4x is no piece")
	}
}

func TestMovingPiecesNeedTheirFrames(t *testing.T) {
	want := map[string]int{
		"typing": 2, "walking": 2, "walking_back": 2, "christmas_tree": 2,
		"christmas_tree_short": 2, "door": 3, "cat_walk": 2, "dog_walk": 2, "lobster_walk": 2,
	}
	for p := range PieceCount {
		n := p.minFrames()
		if w, ok := want[p.Name()]; ok && n != w || !ok && n != 1 {
			t.Errorf("%s min frames %d", p.Name(), n)
		}
	}
}

func loadErr(t *testing.T, manifest string, files map[string]string) error {
	t.Helper()
	_, err := loadPackOver(nil, manifestName, manifest, func(name string) (string, error) {
		s, ok := files[name]
		if !ok {
			return "", &missingFrameError{name}
		}
		return s, nil
	})
	if err == nil {
		t.Fatal("pack loaded")
	}
	return err
}

func TestRejectsPaletteKeyLongerThanOneChar(t *testing.T) {
	err := loadErr(t, "[palette]\n\"AB\"=\"#010203\"\n[animations.seated]\nframes=[\"i.sprite\"]\nframe_ms=100\n",
		map[string]string{"i.sprite": "@frame 0\nA"})
	if !strings.Contains(err.Error(), "exactly one character") {
		t.Errorf("got %v", err)
	}
}

func TestRejectsPaletteValueNotSixHexDigits(t *testing.T) {
	err := loadErr(t, "[palette]\n\"A\"=\"#12345\"\n[animations.seated]\nframes=[\"i.sprite\"]\nframe_ms=100\n",
		map[string]string{"i.sprite": "@frame 0\nA"})
	if !strings.Contains(err.Error(), "6 hex digits") {
		t.Errorf("got %v", err)
	}
}

func TestAnAnimationsBadFramesAndStrideAreNamed(t *testing.T) {
	files := map[string]string{"i.sprite": "@frame 0\nA", "bad.sprite": "A"}
	for name, c := range map[string]struct{ animation, want string }{
		"missing frame": {`frames=["gone.sprite"]`, "pack.toml:4: missing embedded frame gone.sprite"},
		"bad frame":     {`frames=["i.sprite", "bad.sprite"]`, "sprites/bad.sprite:1: pixel data before any @frame"},
		"no stride":     {"frames=[\"i.sprite\"]\nframe_ms=100\nstride=0", "pack.toml:6: [animations.seated] stride 0 is not from 1 to 65535"},
		"long stride": {
			"frames=[\"i.sprite\"]\nframe_ms=100\nstride=65536", "pack.toml:6: [animations.seated] stride 65536 is not from 1 to 65535",
		},
	} {
		err := loadErr(t, "[palette]\n\"A\"=\"#010203\"\n[animations.seated]\n"+c.animation+"\n", files)
		if err.Error() != c.want {
			t.Errorf("%s: got %v, want %s", name, err, c.want)
		}
	}
}

func TestRejectsBadRamps(t *testing.T) {
	base := "[palette]\n\"A\"=\"#010203\"\n\".\"=\"transparent\"\n[ramps]\n"
	for name, c := range map[string]struct{ ramp, want string }{
		"level zero":     {`"a" = { of = "A", level = 0 }`, "ramp level"},
		"level too high": {`"a" = { of = "A", level = 11 }`, "ramp level"},
		"base missing":   {`"a" = { of = "Z", level = 1 }`, "no opaque color"},
		"base is ramp":   {"\"a\" = { of = \"A\", level = 1 }\n\"b\" = { of = \"a\", level = 1 }", "no opaque color"},
		"base is clear":  {`"a" = { of = ".", level = 1 }`, "no opaque color"},
		"also a color":   {`"A" = { of = "A", level = 1 }`, "both [palette] and [ramps]"},
	} {
		err := loadErr(t, base+c.ramp, nil)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}

func TestRejectsColourWithoutHash(t *testing.T) {
	err := loadErr(t, "[palette]\n\"A\"=\"010203\"\n", nil)
	if !strings.Contains(err.Error(), "must start with '#'") {
		t.Errorf("got %v", err)
	}
}

func TestAnAnimationNeedsItsFramesAndPiece(t *testing.T) {
	head := "[palette]\n\"A\"=\"#010203\"\n"
	err := loadErr(t, head+"[animations.typing]\nframes=[\"t.sprite\"]\nframe_ms=100\n",
		map[string]string{"t.sprite": "@frame 0\nA"})
	if !strings.Contains(err.Error(), "typing has 1 frames; it needs at least 2") {
		t.Errorf("got %v", err)
	}
	err = loadErr(t, head+"[animations.typo]\nframes=[\"t.sprite\"]\nframe_ms=100\n",
		map[string]string{"t.sprite": "@frame 0\nA"})
	if !strings.Contains(err.Error(), `names no piece`) {
		t.Errorf("got %v", err)
	}
	err = loadErr(t, head+"[animations.seated]\nframes=[\"t.sprite\"]\nframe_ms=100\n",
		map[string]string{"t.sprite": "@frame 0\nA"})
	if !strings.Contains(err.Error(), "[animations] has no ") {
		t.Errorf("got %v", err)
	}
}

// packFiles are frame files' texts by name.
type packFiles map[string]string

// fillerPalette and fillerCityTable are the reference's filler city: seven opaque
// keys, one for each material (notes §6.3). fillerCity is both.
const (
	fillerPalette = `"^"="#000002"
"` + "`" + `"="#000003"
"|"="#000004"
"{"="#000005"
"}"="#000006"
"<"="#000007"
">"="#000008"
`
	fillerCityTable = `[city]
facade = "^"
shade = "` + "`" + `"
roof = "|"
glass = "{"
mullion = "}"
detail = "<"
sign = ">"
`
	fillerCity = fillerPalette + fillerCityTable
)

// filledManifest is a manifest of every piece in one-frame filler art, each walk
// with a stride, and the files it names. The filler city and room come before
// the animations, extra after them.
func filledManifest(extra string) (string, packFiles) {
	var b strings.Builder
	b.WriteString("[palette]\n\"~\"=\"#000001\"\n\"9\"=\"#ffe6a0\"\n\"ц\"=\"#f0f0f0\"\n" + fillerCity + fillerRoom)
	files := packFiles{
		"filler.sprite": "@frame 0\n~",
		"desk.sprite":   "@frame 0\n~ 9\n~ ~\n@mark cup 0 0\n@mark tower 1 1\n",
		"clock.sprite":  "@frame 0\nц\n",
	}
	own := map[Piece]string{Desk: "desk.sprite", DeskNorth: "desk_north.sprite", WallClock: "clock.sprite"}
	for p := range PieceCount {
		file, ok := own[p]
		if !ok {
			file = "filler.sprite"
		}
		b.WriteString("[animations." + p.Name() + "]\nframes=[")
		for i := range p.minFrames() {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(`"` + file + `"`)
		}
		b.WriteString("]\nframe_ms=100\n")
		if slices.Contains(walkPieces[:], p) {
			b.WriteString("stride=1\n")
		}
	}
	files["desk_north.sprite"] = files["desk.sprite"]
	return b.String() + extra, files
}

func TestFilledManifestLoads(t *testing.T) {
	m, files := filledManifest("")
	if _, err := loadPackOver(nil, manifestName, m, lookupIn(files)); err != nil {
		t.Fatal(err)
	}
}

func lookupIn(files map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		s, ok := files[name]
		if !ok {
			return "", &missingFrameError{name}
		}
		return s, nil
	}
}

func TestADeskNeedsItsMarksAndBulb(t *testing.T) {
	for name, desk := range map[string]string{
		"cup":   "@frame 0\n~ 9\n~ ~\n@mark tower 1 1\n",
		"tower": "@frame 0\n~ 9\n~ ~\n@mark cup 0 0\n",
		"bulb":  "@frame 0\n~ ~\n~ ~\n@mark cup 0 0\n@mark tower 1 1\n",
	} {
		m, files := filledManifest("")
		files["desk_north.sprite"] = desk
		_, err := loadPackOver(nil, manifestName, m, lookupIn(files))
		if err == nil {
			t.Errorf("%s: loaded", name)
			continue
		}
		want := map[string]string{"cup": "marks no cup", "tower": "marks no tower", "bulb": "draws no bulb"}[name]
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

// A clock that draws no face has no rim for the hands to stay inside.
func TestAClockWithoutAFaceDoesNotParse(t *testing.T) {
	m, files := filledManifest("")
	// a face, but not along the middle row
	files["clock.sprite"] = "@frame 0\nц ц ц\n~ ~ ~\nц ц ц\n" //nolint:dupword // sprite rows, not prose
	_, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err == nil || !strings.Contains(err.Error(), "draws no face") {
		t.Errorf("got %v", err)
	}
}

// A desk's art stands a bezel above its row, and a taller one the rows more it
// has, so both end on one row.
func TestATallerDeskRisesByTheRowsItAdds(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	base, north := pack.Piece(Desk).FrameAt(0).H(), pack.Piece(DeskNorth).FrameAt(0).H()
	if north <= base {
		t.Fatalf("the back-turned desk is %d tall, the base %d: nothing to check", north, base)
	}
	for _, f := range []Facing{South, East, West} {
		if got := pack.DeskRise(f); got != 1 {
			t.Errorf("facing %d rises %d, want the bezel's row", f, got)
		}
	}
	if got := pack.DeskRise(North); got != 1+north-base {
		t.Errorf("facing north rises %d, want %d", got, 1+north-base)
	}
}

func TestAWalkNeedsAStride(t *testing.T) {
	m, files := filledManifest("")
	m = strings.Replace(m, "stride=1\n", "", 1)
	_, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err == nil || !strings.Contains(err.Error(), "is a walk and needs a stride") {
		t.Errorf("got %v", err)
	}
}

func TestADensityVariantIsSkipped(t *testing.T) {
	m, files := filledManifest("[animations.\"desk@4x\"]\nframes=[\"absent@4x.sprite\"]\nframe_ms=1\n")
	pack, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range pack.loaded {
		if strings.Contains(n, "@") {
			t.Errorf("read %q", n)
		}
	}
	m, files = filledManifest("[animations.\"dsek@4x\"]\nframes=[\"x\"]\nframe_ms=1\n")
	if _, err := loadPackOver(nil, manifestName, m, lookupIn(files)); err == nil {
		t.Error("a variant of no piece loaded")
	}
}

// Named is the piece a name keys, else the [sprites] art of that name, else
// nothing.
func TestNamedIsAPieceOrASpriteOrNothing(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	if got := pack.Named(Door.Name()); got != pack.Piece(Door) {
		t.Errorf("%q is %p, not its piece %p", Door.Name(), got, pack.Piece(Door))
	}
	for name, s := range pack.sprites {
		if _, piece := pieceNamed(name); !piece && pack.Named(name) != s {
			t.Errorf("%q is not its [sprites] art", name)
		}
	}
	if len(pack.sprites) == 0 {
		t.Error("the bundled pack has no [sprites] art to name")
	}
	if got := pack.Named("no such art"); got != nil {
		t.Errorf("a name of nothing is %v", got)
	}
}

// head is a frame's head mark as Head tells it.
type head struct {
	at   image.Point
	view HeadView
}

// Every frame a person is drawn in marks where their head is, and nothing else
// the pack draws has one.
func TestEveryCharacterFrameMarksItsHead(t *testing.T) {
	pack, err := loadOffice()
	if err != nil {
		t.Fatal(err)
	}
	want := map[Piece]head{
		Seated:            {image.Pt(4, 2), HeadFront},
		Typing:            {image.Pt(4, 2), HeadFront},
		Standing:          {image.Pt(4, 2), HeadFront},
		Walking:           {image.Pt(4, 2), HeadFront},
		WalkingBack:       {image.Pt(4, 2), HeadBack},
		SeatedSleeping:    {image.Pt(4, 2), HeadCrown},
		SeatedSleepingAlt: {image.Pt(5, 3), HeadCrown},
		HoldingCoffee:     {image.Pt(4, 2), HeadFront},
		BackCouch:         {image.Pt(4, 2), HeadBack},
		WalkingCoffee:     {image.Pt(4, 2), HeadFront},
		SideSeated:        {image.Pt(4, 2), HeadSide},
		SeatedBack:        {image.Pt(4, 2), HeadBack},
		TypingBack:        {image.Pt(4, 2), HeadBack},
	}
	for p := range PieceCount {
		w, person := want[p]
		for i := range pack.Piece(p).Frames() {
			at, view, ok := pack.Piece(p).Head(i)
			if got := (head{at, view}); ok != person || got != w {
				t.Errorf("%s frame %d: head %v, %v, want %v, %v", p.Name(), i, got, ok, w, person)
			}
		}
	}
}

// The head is the shown frame's: an index past the last shows the first.
func TestHeadIsTheShownFramesOwn(t *testing.T) {
	s, err := ParseSprite("@frame 0\n@mark cup 0 0\n@mark header.front 1 1\n@mark head.side 1 0\nA B\nA B\n"+
		"@frame 1\n@mark cup 0 0\nA B\nA B\n"+
		"@frame 2\n@mark head.crown 0 1\nA B\nA B\n", miniPalette())
	if err != nil {
		t.Fatal(err)
	}
	var pack Pack
	pack.pieces[Seated] = s
	for frame, want := range map[int]head{
		0:  {image.Pt(1, 0), HeadSide},
		1:  {},
		2:  {image.Pt(0, 1), HeadCrown},
		3:  {image.Pt(1, 0), HeadSide},
		99: {image.Pt(1, 0), HeadSide},
		-1: {image.Pt(1, 0), HeadSide},
	} {
		at, view, ok := pack.Piece(Seated).Head(frame)
		if got := (head{at, view}); got != want || ok != (want.view != "") {
			t.Errorf("frame %d: head %v, %v, want %v", frame, got, ok, want)
		}
	}
}

func TestEveryHeadViewIsOneASpriteCanMark(t *testing.T) {
	for _, v := range []HeadView{HeadFront, HeadBack, HeadSide, HeadCrown} {
		s, err := ParseSprite("@frame 0\n@mark head."+string(v)+" 0 0\nA\n", miniPalette())
		if err != nil {
			t.Fatal(err)
		}
		var pack Pack
		pack.pieces[Standing] = s
		if _, got, ok := pack.Piece(Standing).Head(0); !ok || got != v {
			t.Errorf("head.%s is %q, %v", v, got, ok)
		}
	}
	if len(headViews) != 4 {
		t.Errorf("%d views, want the four named", len(headViews))
	}
}
