package art

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"tuios-office/internal/scene/pix"

	"github.com/BurntSushi/toml"
)

const (
	// manifestName is a pack's manifest in its directory; spritesDir holds the
	// frame files the manifest names.
	manifestName = "pack.toml"
	spritesDir   = "sprites"
	// The manifest's tables of art, and the key an art's frame files are
	// listed at, which its errors name.
	animationsTable = "animations"
	spritesTable    = "sprites"
	framesKey       = "frames"
	// maxRampLevel is the farthest a ramp steps from its base color.
	maxRampLevel = 10
	maxStride    = 1<<16 - 1
)

// What can be wrong with a pack.
var (
	errNoFace       = fmt.Errorf("draws no face in %q along its middle row", ClockFaceKey)
	errNoBulb       = fmt.Errorf("draws no bulb in %q the desk can hang", DeskBulbKey)
	errNoMark       = errors.New("marks no")
	errNoPiece      = errors.New("names no piece")
	errTooFewFrames = errors.New("it needs at least")
	errFrameMS      = errors.New("needs a frame_ms of 0 or more")
	errStride       = fmt.Errorf("is not from 1 to %d", maxStride)
	errMissingPiece = errors.New("[animations] has no")
	errSpriteName   = errors.New("names a piece, or is no plain name: [sprites] is art no piece has")
	errNoStride     = errors.New("is a walk and needs a stride")
	errOneCharacter = errors.New("must be exactly one character")
	errPaletteKeys  = fmt.Errorf("a frame can index %d", PaletteCapacity)
	errDeclaredBoth = errors.New("is declared in both [palette] and [ramps]")
	errRampBase     = errors.New("which has no opaque color in [palette]")
	errRampLevel    = fmt.Errorf("it must be from -%d to %d, not 0", maxRampLevel, maxRampLevel)
	errColorForm    = errors.New("color must start with '#' or be 'transparent'")
	errColorDigits  = errors.New("must be 6 hex digits")
	errFrameName    = fmt.Errorf("is no plain file name in %s/", spritesDir)
)

// manifest is the part of pack.toml this package loads; its other tables
// (characters, hairstyles, icons) are ignored.
type manifest struct {
	Palette    map[string]string        `toml:"palette"`
	Ramps      map[string]rampToml      `toml:"ramps"`
	Animations map[string]animToml      `toml:"animations"`
	City       map[string]string        `toml:"city"`
	Buildings  map[string]buildingToml  `toml:"buildings"`
	Sprites    map[string]animToml      `toml:"sprites"`
	Furniture  map[string]furnitureToml `toml:"furniture"`
	Room       map[string]int           `toml:"room"`
}

// buildingToml is one [buildings.<name>]: its art and the planes it stands in.
type buildingToml struct {
	Sprite string   `toml:"sprite"`
	Planes []string `toml:"planes"`
}

type rampToml struct {
	Of    string `toml:"of"`
	Level int    `toml:"level"`
}

type animToml struct {
	Frames  []string `toml:"frames"`
	FrameMS *int     `toml:"frame_ms"`
	Stride  *int     `toml:"stride"`
}

// missingFrameError is a frame file the manifest names that the pack lacks.
type missingFrameError struct{ file string }

func (e *missingFrameError) Error() string { return "missing embedded frame " + e.file }

// frameFileError is a frame file, by its name in sprites/, that does not
// decode: its own line is the one at fault (LineError), where err has one.
type frameFileError struct {
	name string
	err  error
}

func (e *frameFileError) Error() string { return "decoding " + e.name + ": " + e.err.Error() }

func (e *frameFileError) Unwrap() error { return e.err }

// typeWords is the decoder's words for a value of the wrong type: its line,
// its key and what is wrong.
var typeWords = regexp.MustCompile(`^toml: line (\d+) \(last key ("[^"]*")\): (.*)$`)

// errValueType is a manifest's value of the wrong type.
var errValueType = errors.New("is of the wrong type")

// decodeError is a manifest that is not TOML, in the decoder's own words.
type decodeError struct{ toml.ParseError }

func (e *decodeError) Error() string {
	if e.LastKey == "" {
		return e.Message
	}
	return fmt.Sprintf("%s (last key %q)", e.Message, e.LastKey)
}

func (e *decodeError) Unwrap() error { return e.ParseError }

// deskArt is what the office reads off a desk's art: each prop's mark on the
// art's own grid, how many rows above the desk's row the art starts, and where
// its lamp's bulb hangs from the desk's row.
type deskArt struct {
	cup, tower point
	rise       int
	bulb       point
}

// Pack is a loaded sprite pack: every Piece's art and the palette it is drawn
// in, with each desk's props and bulb read off its art, and the city's buildings.
type Pack struct {
	pieces  [PieceCount]*Sprite
	palette *Palette
	desks   [2]deskArt
	// buildings are in name order; cityKeys is each Material's key.
	buildings []*Building
	cityKeys  [len(Materials)]rune
	// loaded is the frame files read, in the order they were.
	loaded []string
	// sprites is the [sprites] art, by name: art no piece has, which only a
	// catalog entry draws.
	sprites map[string]*Sprite
	// furniture is the catalog, by entry name.
	furniture Catalog
	// room is the room's geometry, from [room].
	room Room
	// theme is the name of the theme whose pack it is: its directory's, the
	// one its manifest is in.
	theme string
}

// Piece is the art of p.
func (k *Pack) Piece(p Piece) *Sprite { return k.pieces[p] }

// Theme is the name of the theme the pack is of, the last element of the
// directory its manifest was read from: "office" for themes/office. The errors
// that say what a theme lacks name it.
func (k *Pack) Theme() string { return k.theme }

// Sprite is the [sprites] art called name, or nil where the pack has none.
func (k *Pack) Sprite(name string) *Sprite { return k.sprites[name] }

// Palette is the palette the pack's frames are drawn in.
func (k *Pack) Palette() *Palette { return k.palette }

// DeskMark is where the desk of a seat with this facing stands the prop ("cup"
// or "tower"): its mark's cell on the desk art's own grid. Any other prop
// panics.
func (k *Pack) DeskMark(facing Facing, prop string) image.Point {
	d := k.desks[deskFor(facing)]
	switch prop {
	case "cup":
		return image.Pt(d.cup.x, d.cup.y)
	case "tower":
		return image.Pt(d.tower.x, d.tower.y)
	}
	panic("art: a desk has no prop " + prop)
}

// BulbOffset is where the desk of a seat with this facing hangs its lamp's bulb
// from the desk's point: the rows are signed, a bulb may stand above the desk's
// row.
func (k *Pack) BulbOffset(facing Facing) image.Point {
	d := k.desks[deskFor(facing)]
	return image.Pt(d.bulb.x, d.bulb.y)
}

// DeskRise is how many rows above its own row the art of the desk of a seat with
// this facing starts: its bezel stands proud of the desk's back, and a taller art
// adds its rows above, so every desk ends on the base Desk's bottom row.
func (k *Pack) DeskRise(facing Facing) int { return k.desks[deskFor(facing)].rise }

// DeskArtTop is the row the art of the desk at row y of a seat with this facing
// starts on: DeskRise above it, and never above the canvas. A screen's rows and a
// prop's mark count from it.
func (k *Pack) DeskArtTop(facing Facing, y int) int { return max(y-k.DeskRise(facing), 0) }

// Head is where p's head is, in the pixels of the frame that index shows, and the
// way it faces; false for a frame that marks none.
func (k *Pack) Head(p Piece, frame int) (image.Point, HeadView, bool) {
	s := k.pieces[p]
	for _, m := range s.Marks(s.Wrap(frame)) {
		if view, ok := strings.CutPrefix(m.Name, headMark); ok {
			return image.Pt(m.X, m.Y), HeadView(view), true
		}
	}
	return image.Point{}, "", false
}

// packLoads counts LoadPack's calls in this process, which the tests read to
// show that nothing parses a pack as the program starts.
var packLoads atomic.Int64

// LoadPack loads the pack in the directory dir of fsys: its manifest,
// dir/pack.toml, and the frame files the manifest names, each a plain file name
// in dir/sprites. It skips the manifest's density variants (`@Nx`), and reads
// no frame file of theirs.
func LoadPack(fsys fs.FS, dir string) (*Pack, error) {
	packLoads.Add(1)
	file := path.Join(dir, manifestName)
	src, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", file, err)
	}
	return loadPack(file, string(src), func(name string) (string, error) {
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
			return "", fmt.Errorf("frame %q %w", name, errFrameName)
		}
		b, err := fs.ReadFile(fsys, path.Join(dir, spritesDir, name))
		if err != nil {
			return "", &missingFrameError{name}
		}
		return string(b), nil
	})
}

// loadPack builds a pack from src, the text of the manifest file, reading each
// frame file it names through read. Its error starts with the file and the
// line at fault (located).
func loadPack(file, src string, read func(name string) (string, error)) (*Pack, error) {
	var m manifest
	md, err := toml.Decode(src, &m)
	if err != nil {
		return nil, undecoded(file, err)
	}
	k, err := buildPack(file, src, &m, md.Undecoded(), read)
	if err != nil {
		return nil, located(file, src, err)
	}
	return k, nil
}

// undecoded is err, the decoder's error for the manifest file, as an error
// that names its file and line: TOML that does not parse, or a value of the
// wrong type, which the decoder words as it does the first but returns
// plain.
func undecoded(file string, err error) error {
	if pe, ok := errors.AsType[toml.ParseError](err); ok {
		return &manifestError{file: file, line: max(pe.Position.Line, 1), err: &decodeError{pe}}
	}
	if m := typeWords.FindStringSubmatch(err.Error()); m != nil {
		if line, aerr := strconv.Atoi(m[1]); aerr == nil {
			return &manifestError{file: file, line: max(line, 1), err: fmt.Errorf("%s %w: %s", m[2], errValueType, m[3])}
		}
	}
	return &manifestError{file: file, line: 1, err: err}
}

// located is err, a mistake in the pack whose manifest is file, of text src,
// as an error that names its file and line: a frame file's own line where the
// frame file does not decode, else the manifest's line that err is about
// ([room]'s own, or a tableError's).
func located(file, src string, err error) error {
	if me, ok := errors.AsType[*manifestError](err); ok {
		return me
	}
	if fe, ok := errors.AsType[*frameFileError](err); ok {
		name := path.Join(path.Dir(file), spritesDir, fe.name)
		if le, ok := errors.AsType[*LineError](fe.err); ok {
			return &manifestError{file: name, line: le.Line, err: le.Kind}
		}
		return &manifestError{file: name, line: 1, err: fe.err}
	}
	if te, ok := errors.AsType[*tableError](err); ok {
		return &manifestError{file: file, line: manifestLine(src, te.table, te.key), err: te.err}
	}
	return &manifestError{file: file, line: 1, err: err}
}

// buildPack is loadPack's pack from m, decoded from src with the keys
// undecoded left unread, each error of it about its table (tableError) or
// its line already.
func buildPack(file, src string, m *manifest, undecoded []toml.Key, read func(name string) (string, error)) (*Pack, error) {
	palette, err := buildPalette(m.Palette, m.Ramps)
	if err != nil {
		return nil, err
	}
	k := &Pack{palette: palette, theme: path.Base(path.Dir(file))}
	err = k.buildPieces(m.Animations, read)
	if err != nil {
		return nil, err
	}
	for _, d := range []desk{deskSouth, deskNorth} {
		a, derr := readDesk(d, k.pieces[d.piece()])
		if derr != nil {
			return nil, inTable(animationsTable+"."+d.piece().Name(), framesKey, derr)
		}
		k.desks[d] = a
	}
	base := k.pieces[Desk].FrameAt(0).H()
	for i := range k.desks {
		d := &k.desks[i]
		d.rise = deskBezelRaise + max(0, k.pieces[desk(i).piece()].FrameAt(0).H()-base)
		// from the desk's row, not the art's top
		d.bulb.y -= d.rise
	}
	if !drawsFace(k.pieces[WallClock]) {
		return nil, inTable(animationsTable+"."+WallClock.Name(), framesKey, fmt.Errorf("%s at 1x %w", WallClock.Name(), errNoFace))
	}
	err = k.buildCity(m.City, m.Buildings, read)
	if err != nil {
		return nil, err
	}
	err = k.buildSprites(m.Sprites, read)
	if err != nil {
		return nil, err
	}
	if k.furniture, err = buildCatalog(m.Furniture, undecoded, k.sprites); err != nil {
		return nil, err
	}
	if k.room, err = buildRoom(file, src, m.Room); err != nil {
		return nil, err
	}
	return k, nil
}

// buildSprites reads [sprites], in key order: each a plain name that names no
// piece, its frames read as a piece's are, one at least.
func (k *Pack) buildSprites(anims map[string]animToml, read func(string) (string, error)) error {
	k.sprites = make(map[string]*Sprite, len(anims))
	for _, key := range sortedKeys(anims) {
		if _, _, piece := parseKey(key); piece || key == "" || strings.ContainsAny(key, "@.") {
			return inTable(spritesTable+"."+key, "", fmt.Errorf("[sprites] key %q %w", key, errSpriteName))
		}
		s, err := k.animation(spritesTable, key, anims[key], 1, read)
		if err != nil {
			return err
		}
		k.sprites[key] = s
	}
	return nil
}

// animation is the art a, keyed key in the manifest's table, declares: its
// frames, need at least, its frame time and its stride.
func (k *Pack) animation(table, key string, a animToml, need int, read func(string) (string, error)) (*Sprite, error) {
	at := table + "." + key
	parts, have, err := k.readFrames(a.Frames, read)
	if err != nil {
		return nil, inTable(at, framesKey, err)
	}
	if have == 0 || have < need {
		return nil, inTable(at, framesKey, fmt.Errorf("%s has %d frames; %w %d", key, have, errTooFewFrames, need))
	}
	if a.FrameMS == nil || *a.FrameMS < 0 {
		return nil, inTable(at, "frame_ms", fmt.Errorf("[%s] %w", at, errFrameMS))
	}
	stride, err := a.stride(table, key)
	if err != nil {
		return nil, inTable(at, "stride", err)
	}
	s := join(parts, k.palette)
	s.SetTiming(*a.FrameMS, stride)
	return s, nil
}

func (k *Pack) buildPieces(anims map[string]animToml, read func(string) (string, error)) error {
	// by key, so a pack reports the same bad key first every load
	keys := make([]string, 0, len(anims))
	for key := range anims {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		piece, variant, ok := parseKey(key)
		if !ok {
			return inTable(animationsTable+"."+key, "", fmt.Errorf("[animations] key %q %w", key, errNoPiece))
		}
		if variant {
			continue
		}
		s, err := k.animation(animationsTable, key, anims[key], piece.minFrames(), read)
		if err != nil {
			return err
		}
		k.pieces[piece] = s
	}
	for p := range PieceCount {
		if k.pieces[p] == nil {
			return inTable(animationsTable, "", fmt.Errorf("%w %s", errMissingPiece, p.Name()))
		}
	}
	for _, p := range walkPieces {
		if k.pieces[p].Stride() == 0 {
			return inTable(animationsTable+"."+p.Name(), "", fmt.Errorf("%s %w", p.Name(), errNoStride))
		}
	}
	return nil
}

// stride is the stride a, keyed key in the manifest's table, declares; 0 for none.
func (a animToml) stride(table, key string) (int, error) {
	if a.Stride == nil {
		return 0, nil
	}
	if *a.Stride < 1 || *a.Stride > maxStride {
		return 0, fmt.Errorf("[%s.%s] stride %d %w", table, key, *a.Stride, errStride)
	}
	return *a.Stride, nil
}

// readFrames is the sprite of each of files, and how many frames they hold
// together.
func (k *Pack) readFrames(files []string, read func(string) (string, error)) ([]*Sprite, int, error) {
	parts := make([]*Sprite, 0, len(files))
	have := 0
	for _, file := range files {
		src, err := read(file)
		if err != nil {
			return nil, 0, err
		}
		k.loaded = append(k.loaded, file)
		s, err := ParseSprite(src, k.palette)
		if err != nil {
			return nil, 0, &frameFileError{name: file, err: err}
		}
		parts = append(parts, s)
		have += len(s.Frames())
	}
	return parts, have, nil
}

// join is the one sprite whose frames are those of parts, in order.
func join(parts []*Sprite, p *Palette) *Sprite {
	var (
		frames []indexedFrame
		marks  [][]Mark
	)
	for _, s := range parts {
		frames = append(frames, s.indexed...)
		marks = append(marks, s.marks...)
	}
	return newSprite(frames, marks, p)
}

// readDesk reads a desk's props' marks and its bulb off its art's first frame.
func readDesk(d desk, s *Sprite) (deskArt, error) {
	name := d.piece().Name()
	var a deskArt
	for _, prop := range []struct {
		name string
		at   *point
	}{{"cup", &a.cup}, {"tower", &a.tower}} {
		found := false
		for _, m := range s.Marks(0) {
			if m.Name == prop.name {
				*prop.at, found = point{x: m.X, y: m.Y}, true
				break
			}
		}
		if !found {
			return a, fmt.Errorf("%s at 1x %w %s", name, errNoMark, prop.name)
		}
	}
	bulb, ok := bulbCell(s)
	if !ok {
		return a, fmt.Errorf("%s at 1x %w", name, errNoBulb)
	}
	a.bulb = bulb
	return a, nil
}

func singleKey(k, what string) (rune, error) {
	r := []rune(k)
	if len(r) != 1 {
		return 0, fmt.Errorf("%s %q %w", what, k, errOneCharacter)
	}
	return r[0], nil
}

func buildPalette(colors map[string]string, ramps map[string]rampToml) (*Palette, error) {
	if n := len(colors) + len(ramps); n > PaletteCapacity {
		return nil, inTable("palette", "", fmt.Errorf("the palette has %d keys; %w", n, errPaletteKeys))
	}
	p := NewPalette()
	for _, k := range sortedKeys(colors) {
		key, err := singleKey(k, "palette key")
		if err != nil {
			return nil, inTable("palette", k, err)
		}
		px, err := parseColour(colors[k])
		if err != nil {
			return nil, inTable("palette", k, fmt.Errorf("palette key %q: %w", k, err))
		}
		p.Insert(key, px)
	}
	for _, k := range sortedKeys(ramps) {
		if err := insertRamp(p, colors, k, ramps[k]); err != nil {
			return nil, inTable("ramps", k, err)
		}
	}
	return p, nil
}

// insertRamp inserts into p the ramp r keyed k, which steps from one of
// colors.
func insertRamp(p *Palette, colors map[string]string, k string, r rampToml) error {
	key, err := singleKey(k, "ramp key")
	if err != nil {
		return err
	}
	of, err := singleKey(r.Of, "ramp `of`")
	if err != nil {
		return err
	}
	if _, ok := colors[k]; ok {
		return fmt.Errorf("%q %w", key, errDeclaredBoth)
	}
	// colors, not the palette being built, names the possible bases, so an
	// earlier-loaded ramp is never one
	base, _ := p.Get(of)
	if _, ok := colors[r.Of]; !ok || !base.Opaque {
		return fmt.Errorf("ramp %q steps from %q, %w", key, of, errRampBase)
	}
	// zero is a second name for the base itself
	if r.Level == 0 || r.Level > maxRampLevel || r.Level < -maxRampLevel {
		return fmt.Errorf("ramp %q has ramp level %d; %w", key, r.Level, errRampLevel)
	}
	p.InsertRamp(key, of, r.Level)
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func parseColour(v string) (Pixel, error) {
	if strings.EqualFold(v, "transparent") {
		return Pixel{}, nil
	}
	hex, ok := strings.CutPrefix(v, "#")
	if !ok {
		return Pixel{}, fmt.Errorf("%w, got %q", errColorForm, v)
	}
	if len(hex) != 6 {
		return Pixel{}, fmt.Errorf("color %q %w", v, errColorDigits)
	}
	var ch [3]uint8
	for i := range ch {
		hi, ok1 := hexDigit(hex[2*i])
		lo, ok2 := hexDigit(hex[2*i+1])
		if !ok1 || !ok2 {
			return Pixel{}, fmt.Errorf("color %q %w", v, errColorDigits)
		}
		ch[i] = hi<<4 | lo
	}
	return Pixel{C: pix.RGB{R: ch[0], G: ch[1], B: ch[2]}, Opaque: true}, nil
}

func hexDigit(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// point is a cell on a sprite's own grid.
type point struct{ x, y int }
