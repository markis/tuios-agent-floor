package art

import (
	"errors"
	"fmt"
	"image"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Trait is one behavior a catalog piece opts into.
type Trait string

// The traits a catalog piece can carry.
const (
	TraitLoop       Trait = "loop"
	TraitBusy       Trait = "busy"
	TraitSteam      Trait = "steam"
	TraitCoffee     Trait = "coffee"
	TraitDesk       Trait = "desk"
	TraitLight      Trait = "light"
	TraitFlipBack   Trait = "flip_back"
	TraitArea       Trait = "area"
	TraitPlantRepel Trait = "plant_repel"
)

var traits = []Trait{
	TraitLoop, TraitBusy, TraitSteam, TraitCoffee, TraitDesk,
	TraitLight, TraitFlipBack, TraitArea, TraitPlantRepel,
}

// Pose is how an occupant shows, or "" for none.
type Pose string

// The poses a catalog piece can name.
const (
	PoseSit        Pose = "sit"         // seated, from behind where it faces north
	PoseSide       Pose = "side"        // seated in profile, mirrored by facing
	PoseStand      Pose = "stand"       // standing
	PoseStandSide  Pose = "stand_side"  // a stander in profile, mirrored by facing
	PoseHoldCoffee Pose = "hold_coffee" // standing with a cup
)

var poses = []Pose{PoseSit, PoseSide, PoseStand, PoseStandSide, PoseHoldCoffee}

// Chat is how a spot takes part in chitchat.
type Chat string

// The chat words a catalog piece can name; ChatNone where it names none.
const (
	ChatNone  Chat = "none"
	ChatSolo  Chat = "solo"
	ChatGroup Chat = "group"
)

var chats = []Chat{ChatSolo, ChatGroup, ChatNone}

// Seat is one place an agent rests at a piece.
type Seat struct {
	DX, DY int    // offset from the piece's anchor
	Facing Facing // the occupant's facing when the piece faces South
}

// Furniture is one [furniture.<name>] entry.
type Furniture struct {
	Name         string
	Sprite       string // a piece's [animations] name, a [sprites] name, or ""
	Piece        Piece  // the piece Sprite names, where HasPiece
	HasPiece     bool
	HasSprite    bool        // Sprite names [sprites] art, which no piece is
	Painter      string      // a built-in painter's name, or ""
	Visual       image.Point // w, h
	Footprint    image.Point // w, h; meaningful where HasFootprint
	HasFootprint bool
	Pad          int
	GroundX      string // "start", "center", "end"
	GroundY      string
	Pivot        string // "center", "top_left"
	Occupies     bool
	Exclusive    bool
	DwellMS      [2]int // base, range; {0,0} is decor
	Approach     string // a subset of "NSEW", in that order
	Pose         Pose
	Chat         Chat
	Seats        []Seat
	Seat         string // the entry an agent resting at one of Seats rests at; "" where Seats is empty
	Traits       []Trait
	// LightAt is where a light piece's light comes from, in its art's pixels,
	// where HasLightAt: its sprite's `light` mark. A piece with none throws it
	// from its base row.
	LightAt    image.Point
	HasLightAt bool
}

// Has reports whether f carries trait t.
func (f *Furniture) Has(t Trait) bool {
	return slices.Contains(f.Traits, t)
}

// HasArt reports whether f is drawn: from a piece, from [sprites] art, or by a
// painter. A seat has none.
func (f *Furniture) HasArt() bool {
	return f.HasPiece || f.HasSprite || f.Painter != ""
}

// BuiltinPainters is the name of each painter that draws a piece by code,
// which an entry's painter may name: the painter's own list (paint holds the
// two to each other).
var BuiltinPainters = []string{
	"area_rug", "coat_rack", "doormat", "fish_tank", "kitchen_island", "meeting_chair",
	"notice_board", "runner", "side_table", "trash_bin", "water_cooler",
}

// Catalog is a pack's furniture catalog: each [furniture.<name>] entry, by name.
type Catalog map[string]*Furniture

// Catalog is the pack's catalog: its own entries, which its reader must not
// change.
func (k *Pack) Catalog() Catalog { return k.furniture }

// Furniture is the catalog entry called name.
func (k *Pack) Furniture(name string) (*Furniture, bool) {
	f, ok := k.furniture[name]
	return f, ok
}

// FurnitureNames are the catalog's entry names, sorted.
func (k *Pack) FurnitureNames() []string {
	names := make([]string, 0, len(k.furniture))
	for n := range k.furniture {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// What can be wrong with a [furniture.<name>] entry.
var (
	errFurnitureKey      = errors.New("has an unknown key")
	errFurnitureTrait    = errors.New("has an unknown trait")
	errFurnitureSprite   = errors.New("sprite names no piece and no [sprites] art (a density variant is none)")
	errFurnitureArt      = errors.New("sets both sprite and painter")
	errFurniturePainter  = errors.New("painter names no built-in painter")
	errFurnitureVisual   = errors.New("visual must be [w, h], both 0 or more")
	errFurnitureFoot     = errors.New("footprint must be [w, h], from 0 to the visual")
	errFurnitureDwell    = errors.New("dwell_ms must be [base, range], both 0 or more")
	errFurnitureNoDwell  = errors.New("occupies and needs a nonzero dwell_ms")
	errFurnitureApproach = errors.New("approach must be some of \"NSEW\", in that order")
	errFurniturePose     = errors.New("pose is not one of sit, side, stand, stand_side, hold_coffee")
	errFurnitureChat     = errors.New("chat is not one of solo, group, none")
	errFurnitureGround   = errors.New("ground must be [x, y], each start, center or end")
	errFurniturePivot    = errors.New("pivot is not center or top_left")
	errFurniturePad      = errors.New("pad must be 0 or more")
	errFurnitureFacing   = errors.New("seat facing is not north, south, east or west")
	errFurnitureSeats    = errors.New("sets seats and needs a seat entry for them")
	errFurnitureSeat     = errors.New("sets seat and needs seats")
	errFurnitureSeatNone = errors.New("seat names no entry")
	errFurnitureSeatIdle = errors.New("seat names an entry with no dwell_ms")
	errFurnitureSofa     = errors.New("is the meeting sofa and must have 3 seats")
	errFurnitureSeatBody = errors.New("seat names an entry that has seats")
)

// furnitureToml is one [furniture.<name>] as written.
type furnitureToml struct {
	Sprite    string     `toml:"sprite"`
	Painter   string     `toml:"painter"`
	Visual    []int      `toml:"visual"`
	Footprint []int      `toml:"footprint"`
	Pad       *int       `toml:"pad"`
	Ground    []string   `toml:"ground"`
	Pivot     string     `toml:"pivot"`
	Occupies  bool       `toml:"occupies"`
	Exclusive bool       `toml:"exclusive"`
	DwellMS   []int      `toml:"dwell_ms"`
	Approach  *string    `toml:"approach"`
	Pose      string     `toml:"pose"`
	Chat      string     `toml:"chat"`
	Seats     []seatToml `toml:"seats"`
	Seat      string     `toml:"seat"`
	Traits    []string   `toml:"traits"`
}

type seatToml struct {
	DX     int    `toml:"dx"`
	DY     int    `toml:"dy"`
	Facing string `toml:"facing"`
}

// defaultPad is the mask pad, in pixels, of a piece that sets none.
const defaultPad = 1

var facings = map[string]Facing{"north": North, "south": South, "east": East, "west": West}

// buildCatalog validates the entries in name order, so a pack reports the same
// bad entry first every load. undecoded is every key the decode left unread;
// those under [furniture] are errors. sprites is the [sprites] art an entry's
// sprite may name where it names no piece.
func buildCatalog(entries map[string]furnitureToml, undecoded []toml.Key, sprites map[string]*Sprite) (map[string]*Furniture, error) {
	return buildCatalogOver(nil, entries, undecoded, sprites)
}

// buildCatalogOver is base's catalog with entries added: an entry of base's
// name replaces it whole. Every seat is checked against the whole.
func buildCatalogOver(base Catalog, entries map[string]furnitureToml, undecoded []toml.Key,
	sprites map[string]*Sprite,
) (map[string]*Furniture, error) {
	var unknown []toml.Key
	for _, key := range undecoded {
		if len(key) > 0 && key[0] == "furniture" {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		key := slices.MinFunc(unknown, func(a, b toml.Key) int { return strings.Compare(a.String(), b.String()) })
		if len(key) < 3 {
			return nil, inTable(furnitureTable, key[len(key)-1], fmt.Errorf("[%s] %w", key, errFurnitureKey))
		}
		// a key within one of the entry's values is on that value's line
		return nil, inTable(furnitureTable+"."+key[1], key[2],
			fmt.Errorf("[furniture.%s] %w %q", key[1], errFurnitureKey, strings.Join(key[2:], ".")))
	}
	names := make([]string, 0, len(entries))
	for n := range entries {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make(map[string]*Furniture, len(base)+len(entries))
	maps.Copy(out, base)
	for _, n := range names {
		e := entries[n]
		_, sprite := sprites[e.Sprite]
		f, err := e.build(n, sprite)
		if err == nil && sprite {
			err = readLightMark(f, sprites[e.Sprite])
		}
		if err != nil {
			return nil, entryError(n, err)
		}
		out[n] = f
	}
	for _, n := range slices.Sorted(maps.Keys(out)) {
		if err := checkSeatEntry(out[n], out); err != nil {
			return nil, seatError(n, out[n].Seat, entries, err)
		}
	}
	if sofa, ok := out[meetingSofaEntry]; ok && len(sofa.Seats) != meetingSofaSeats {
		return nil, entryError(meetingSofaEntry, fmt.Errorf("%w, not %d", errFurnitureSofa, len(sofa.Seats)))
	}
	return out, nil
}

// lightMark is the name of the mark a light piece's art puts on its flame.
const lightMark = "light"

var errLightMark = errors.New("light mark must be in every frame, at one place, inside the visual")

// readLightMark reads a light piece's `light` mark off its art: where its light
// comes from. The mark is in every frame, at one place, inside the visual. A
// piece without the trait or the mark has none.
func readLightMark(f *Furniture, s *Sprite) error {
	if s == nil || !f.Has(TraitLight) {
		return nil
	}
	var marks []image.Point
	for i := range s.Frames() {
		for _, m := range s.Marks(i) {
			if m.Name == lightMark {
				marks = append(marks, image.Pt(m.X, m.Y))
				break
			}
		}
	}
	if len(marks) == 0 {
		return nil
	}
	at := marks[0]
	if len(marks) != len(s.Frames()) {
		return fmt.Errorf("%w: %d of %d frames have one", errLightMark, len(marks), len(s.Frames()))
	}
	for i, m := range marks {
		if m != at {
			return fmt.Errorf("%w: frame %d's is at %v, frame 0's at %v", errLightMark, i, m, at)
		}
	}
	if at.X >= f.Visual.X || at.Y >= f.Visual.Y {
		return fmt.Errorf("%w: %v is outside the %dx%d visual", errLightMark, at, f.Visual.X, f.Visual.Y)
	}
	f.LightAt, f.HasLightAt = at, true
	return nil
}

// meetingSofaEntry is the catalog entry the layout seats a 3-across sofa from
// (the meeting sofas and the lounge couch), and meetingSofaSeats the seats it
// must have.
const (
	meetingSofaEntry = "meeting_sofa"
	meetingSofaSeats = 3
)

// seatError is err, a mistake in the seat of the entry called name, which
// seats at the entry seat: where the entry is a base's, sound in its own
// catalog, and seat is one of entries, the mistake is that entry's, which
// replaced the base's.
func seatError(name, seat string, entries map[string]furnitureToml, err error) error {
	_, own := entries[name]
	if _, replaced := entries[seat]; !own && replaced {
		return inTable(furnitureTable+"."+seat, "",
			fmt.Errorf("[furniture.%s], the base's, %w: this pack's entry replaces the base's", name, err))
	}
	return entryError(name, err)
}

// furnitureTable is the manifest's catalog, which its errors name.
const furnitureTable = "furniture"

// entryKeys is each key of an entry and the mistakes that are about it.
var entryKeys = []struct {
	key  string
	errs []error
}{
	{"painter", []error{errFurnitureArt, errFurniturePainter}},
	{"sprite", []error{errFurnitureSprite}},
	{"visual", []error{errFurnitureVisual}},
	{"footprint", []error{errFurnitureFoot}},
	{"pad", []error{errFurniturePad}},
	{"ground", []error{errFurnitureGround}},
	{"pivot", []error{errFurniturePivot}},
	{"dwell_ms", []error{errFurnitureDwell}},
	{"occupies", []error{errFurnitureNoDwell}},
	{"approach", []error{errFurnitureApproach}},
	{"pose", []error{errFurniturePose}},
	{"chat", []error{errFurnitureChat}},
	{"traits", []error{errFurnitureTrait}},
	{"seats", []error{errFurnitureFacing, errFurnitureSeats, errFurnitureSofa}},
	{"seat", []error{errFurnitureSeat, errFurnitureSeatNone, errFurnitureSeatIdle, errFurnitureSeatBody}},
}

// entryError is err, a mistake in the entry called name, about the key it is
// about.
func entryError(name string, err error) error {
	key := ""
	for _, k := range entryKeys {
		if slices.ContainsFunc(k.errs, func(e error) bool { return errors.Is(err, e) }) {
			key = k.key
			break
		}
	}
	return inTable(furnitureTable+"."+name, key, fmt.Errorf("[furniture.%s] %w", name, err))
}

// checkSeatEntry checks f's seat against the whole catalog, which a link may
// reach forward in.
func checkSeatEntry(f *Furniture, all map[string]*Furniture) error {
	switch {
	case len(f.Seats) > 0 && f.Seat == "":
		return errFurnitureSeats
	case len(f.Seats) == 0 && f.Seat != "":
		return fmt.Errorf("%w, not %q", errFurnitureSeat, f.Seat)
	case f.Seat == "":
		return nil
	}
	seat, ok := all[f.Seat]
	switch {
	case !ok:
		return fmt.Errorf("%w: %q", errFurnitureSeatNone, f.Seat)
	case seat.DwellMS == ([2]int{}):
		return fmt.Errorf("%w: %q", errFurnitureSeatIdle, f.Seat)
	case len(seat.Seats) > 0:
		return fmt.Errorf("%w: %q", errFurnitureSeatBody, f.Seat)
	}
	return nil
}

// build is the entry called name; sprite is whether its sprite names [sprites]
// art.
func (e *furnitureToml) build(name string, sprite bool) (*Furniture, error) {
	f := &Furniture{
		Name: name, Sprite: e.Sprite, HasSprite: sprite, Painter: e.Painter, Pad: defaultPad,
		GroundX: "center", GroundY: "end", Pivot: "center", Approach: "NSEW",
		Occupies: e.Occupies, Exclusive: e.Exclusive, Pose: Pose(e.Pose), Chat: ChatNone, Seat: e.Seat,
	}
	for _, step := range []func(*Furniture) error{
		e.buildArt, e.buildPlacement, e.buildBehavior, e.buildSeatsAndTraits,
	} {
		if err := step(f); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// buildArt reads the sprite or painter and the visual and footprint sizes.
func (e *furnitureToml) buildArt(f *Furniture) error {
	if e.Sprite != "" && e.Painter != "" {
		return errFurnitureArt
	}
	if e.Painter != "" && !slices.Contains(BuiltinPainters, e.Painter) {
		return fmt.Errorf("%w: %q is not one of %s", errFurniturePainter, e.Painter, strings.Join(BuiltinPainters, ", "))
	}
	if err := e.buildPiece(f); err != nil {
		return err
	}
	if len(e.Visual) != 2 || e.Visual[0] < 0 || e.Visual[1] < 0 {
		return fmt.Errorf("%w, not %v", errFurnitureVisual, e.Visual)
	}
	f.Visual = image.Pt(e.Visual[0], e.Visual[1])
	if e.Footprint == nil {
		return nil
	}
	if len(e.Footprint) != 2 || e.Footprint[0] < 0 || e.Footprint[1] < 0 ||
		e.Footprint[0] > f.Visual.X || e.Footprint[1] > f.Visual.Y {
		return fmt.Errorf("%w, not %v", errFurnitureFoot, e.Footprint)
	}
	f.Footprint, f.HasFootprint = image.Pt(e.Footprint[0], e.Footprint[1]), true
	return nil
}

// buildPiece reads the piece the sprite names: a piece's own [animations] name,
// not a density variant's, which the pack does not load. A [sprites] name
// (HasSprite, which build set) names none.
func (e *furnitureToml) buildPiece(f *Furniture) error {
	if e.Sprite == "" || f.HasSprite {
		return nil
	}
	p, variant, ok := parseKey(e.Sprite)
	if !ok || variant {
		return fmt.Errorf("%w: %q", errFurnitureSprite, e.Sprite)
	}
	f.Piece, f.HasPiece = p, true
	return nil
}

// buildPlacement reads pad, ground and pivot.
func (e *furnitureToml) buildPlacement(f *Furniture) error {
	if e.Pad != nil {
		if *e.Pad < 0 {
			return fmt.Errorf("%w, not %d", errFurniturePad, *e.Pad)
		}
		f.Pad = *e.Pad
	}
	if e.Ground != nil {
		if len(e.Ground) != 2 || !oneOf(e.Ground[0], "start", "center", "end") ||
			!oneOf(e.Ground[1], "start", "center", "end") {
			return fmt.Errorf("%w, not %q", errFurnitureGround, e.Ground)
		}
		f.GroundX, f.GroundY = e.Ground[0], e.Ground[1]
	}
	if e.Pivot != "" {
		if !oneOf(e.Pivot, "center", "top_left") {
			return fmt.Errorf("%w, not %q", errFurniturePivot, e.Pivot)
		}
		f.Pivot = e.Pivot
	}
	return nil
}

// buildBehavior reads dwell, approach, pose and chat.
func (e *furnitureToml) buildBehavior(f *Furniture) error {
	if e.DwellMS != nil {
		if len(e.DwellMS) != 2 || e.DwellMS[0] < 0 || e.DwellMS[1] < 0 {
			return fmt.Errorf("%w, not %v", errFurnitureDwell, e.DwellMS)
		}
		f.DwellMS = [2]int{e.DwellMS[0], e.DwellMS[1]}
	}
	if e.Occupies && f.DwellMS == ([2]int{}) {
		return errFurnitureNoDwell
	}
	if e.Approach != nil {
		if !validApproach(*e.Approach) {
			return fmt.Errorf("%w, not %q", errFurnitureApproach, *e.Approach)
		}
		f.Approach = *e.Approach
	}
	if e.Pose != "" && !slices.Contains(poses, Pose(e.Pose)) {
		return fmt.Errorf("%w, not %q", errFurniturePose, e.Pose)
	}
	if e.Chat != "" {
		if !slices.Contains(chats, Chat(e.Chat)) {
			return fmt.Errorf("%w, not %q", errFurnitureChat, e.Chat)
		}
		f.Chat = Chat(e.Chat)
	}
	return nil
}

// buildSeatsAndTraits reads the seats and the traits.
func (e *furnitureToml) buildSeatsAndTraits(f *Furniture) error {
	for _, s := range e.Seats {
		facing, ok := facings[s.Facing]
		if !ok {
			return fmt.Errorf("%w, not %q", errFurnitureFacing, s.Facing)
		}
		f.Seats = append(f.Seats, Seat{DX: s.DX, DY: s.DY, Facing: facing})
	}
	for _, t := range e.Traits {
		if !knownTrait(Trait(t)) {
			return fmt.Errorf("%w %q", errFurnitureTrait, t)
		}
		f.Traits = append(f.Traits, Trait(t))
	}
	return nil
}

func oneOf(s string, options ...string) bool {
	return slices.Contains(options, s)
}

func knownTrait(t Trait) bool {
	return slices.Contains(traits, t)
}

// validApproach reports whether s is a subset of "NSEW", in that order.
func validApproach(s string) bool {
	rest := "NSEW"
	for _, c := range s {
		i := strings.IndexRune(rest, c)
		if i < 0 {
			return false
		}
		rest = rest[i+1:]
	}
	return true
}
