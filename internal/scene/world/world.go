// Package world is a theme: the whole world an office is drawn as. A theme is
// a directory under the embedded themes/: its theme.toml (the layout it uses,
// the parts the painters draw, the agents' look and the live signals it
// shows), its pack (pack.toml and sprites/: the art, the furniture catalog and
// the room's geometry) and its color variants (variants/*.toml). A variant is a
// theme.Theme, the palette type, so "theme" in that package means one variant's
// colors; World is the whole.
//
// A theme may name a base, and take from it each part, the figures, the
// signals, the layout and the pack it does not set. Its variants are always
// its own, so that VariantNames, which parses nothing, lists them.
package world

import (
	"fmt"
	"image"
	"io/fs"
	"path"
	"reflect"
	"slices"
	"strings"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/theme"
)

// World is a theme, loaded: everything an office is drawn from but the
// agents and the hour. Load makes a new one each call; nothing in it is
// changed after.
type World struct {
	Name, Base string
	Layout     string         // the layout the theme uses by default
	Pack       *art.Pack      // the theme's own pack, else its base's
	Variants   []*theme.Theme // in the theme's order; Variants[0] is the default
	Parts      Parts
	Figures    Figures
	Signals    Signals
}

// The theme's files, in its directory.
const (
	themesDir    = "themes"
	themeTOML    = "theme.toml"
	packFile     = "pack.toml"
	variantsDir  = "variants"
	variantExt   = ".toml"
	topParts     = "parts"
	topFigures   = "figures"
	topSignals   = "signals"
	topLayout    = "layout"
	topBase      = "base"
	topVariants  = "variants"
	partsSection = "[parts]"
)

// Load reads the theme name from the embedded themes, and its bases. It
// parses afresh each call. A theme file that is wrong is an *Error naming the
// file and line; a pack's or a variant's names its own.
func Load(name string) (*World, error) {
	return (&loader{fsys: assets.FS, pack: art.LoadPackOver}).load(name)
}

// Names is every theme's name, in order: each directory under themes/ that
// holds a theme.toml. It parses nothing, so a theme that does not load is
// listed.
func Names() []string { return names(assets.FS) }

// VariantNames is the names of the theme name's variants, in name order (the
// theme's own order is in its theme.toml, which this does not read): its
// variants/*.toml. It parses nothing; nil for no theme.
func VariantNames(name string) []string { return variantNames(assets.FS, name) }

// Variant is w's variant called name.
func (w *World) Variant(name string) (*theme.Theme, bool) {
	for _, v := range w.Variants {
		if v.Name == name {
			return v, true
		}
	}
	return nil, false
}

func names(fsys fs.FS) []string {
	entries, err := fs.ReadDir(fsys, themesDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && plainName(e.Name()) && isFile(fsys, path.Join(themesDir, e.Name(), themeTOML)) {
			out = append(out, e.Name())
		}
	}
	return out
}

func variantNames(fsys fs.FS, name string) []string {
	if !plainName(name) || !isFile(fsys, path.Join(themesDir, name, themeTOML)) {
		return nil
	}
	entries, err := fs.ReadDir(fsys, path.Join(themesDir, name, variantsDir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if v, ok := strings.CutSuffix(e.Name(), variantExt); ok && !e.IsDir() && plainName(v) {
			out = append(out, v)
		}
	}
	return out
}

func isFile(fsys fs.FS, name string) bool {
	st, err := fs.Stat(fsys, name)
	return err == nil && !st.IsDir()
}

// loader reads themes from fsys, each pack through pack.
type loader struct {
	fsys fs.FS
	pack func(base *art.Pack, fsys fs.FS, dir string) (*art.Pack, error)
}

func (l *loader) load(name string) (*World, error) {
	if !plainName(name) || !isFile(l.fsys, path.Join(themesDir, name, themeTOML)) {
		return nil, fmt.Errorf("theme %q %w", name, errNoTheme)
	}
	n, err := l.resolve(name, nil)
	if err != nil {
		return nil, err
	}
	return n.w, nil
}

// node is a theme resolved: its world, and the file that set each part (by
// its key), the figures, the signals and the layout.
type node struct {
	w    *World
	from map[string]*decoder
}

// resolve loads the theme name, whose own theme.toml is there, below the
// themes in chain, which are loading it as their base.
func (l *loader) resolve(name string, chain []string) (*node, error) {
	dir := path.Join(themesDir, name)
	file := path.Join(dir, themeTOML)
	src, err := fs.ReadFile(l.fsys, file)
	if err != nil {
		return nil, fmt.Errorf("theme %q %w: %w", name, errNoTheme, err)
	}
	tf, err := parseFile(file, string(src))
	if err != nil {
		return nil, err
	}
	chain = append(slices.Clip(chain), name)
	var base *node
	if tf.base != "" {
		line := tf.d.lineOf("", topBase, 1)
		if slices.Contains(chain, tf.base) {
			return nil, tf.d.errf(line, errBaseCycle, "base cycle: %s", strings.Join(append(chain, tf.base), " -> "))
		}
		if !isFile(l.fsys, path.Join(themesDir, tf.base, themeTOML)) {
			return nil, tf.d.errf(line, errNoBase, "base %q is not a theme", tf.base)
		}
		if base, err = l.resolve(tf.base, chain); err != nil {
			return nil, err
		}
	}
	return l.build(name, dir, tf, base)
}

// build is the theme name, read from tf in dir, over base, or with none.
func (l *loader) build(name, dir string, tf *themeFile, base *node) (*node, error) {
	n := &node{w: &World{Name: name, Base: tf.base}, from: map[string]*decoder{}}
	if err := n.inherit(tf, base); err != nil {
		return nil, err
	}
	pack, err := l.packOf(dir, tf, base)
	if err != nil {
		return nil, err
	}
	variants, err := l.variantsOf(dir, tf)
	if err != nil {
		return nil, err
	}
	n.w.Pack, n.w.Variants = pack, variants
	if err := n.checkKinds(); err != nil {
		return nil, err
	}
	if err := n.checkArt(); err != nil {
		return nil, err
	}
	return n, nil
}

// Check is what keeps a painter from reading w: a part, or the figures, whose
// Kind names none of its kinds, or whose kind's values are nil, which a
// painter would read through. Load returns no world that fails it; a World
// built by hand may.
func (w *World) Check() error {
	if bad := w.unkinded(); bad != nil {
		return fmt.Errorf("the theme %w: %s %s", errKindValues, label(tableOf(bad.key)), bad.msg)
	}
	return nil
}

// checkKinds refuses a theme that fails Check, naming the table of the part
// in the file that set it.
func (n *node) checkKinds() error {
	bad := n.w.unkinded()
	if bad == nil {
		return nil
	}
	d, table := n.from[bad.key], tableOf(bad.key)
	return d.errf(d.headerOf(table, 1), errKindValues, "%s %s", label(table), bad.msg)
}

// unkinded is w's first part whose Kind names none of its kinds or whose
// kind's values are nil, by its key (topFigures for the figures), and why;
// nil for none.
func (w *World) unkinded() *invalid {
	parts := reflect.ValueOf(&w.Parts).Elem()
	for i, key := range partKeys {
		if why := kindless(parts.Field(i)); why != "" {
			return &invalid{key: key, msg: why}
		}
	}
	if why := kindless(reflect.ValueOf(&w.Figures).Elem()); why != "" {
		return &invalid{key: topFigures, msg: why}
	}
	return nil
}

// kindless is what is wrong with the part v: its Kind names none of its
// kinds, or the values of the kind it names are nil; "" for nothing.
func kindless(v reflect.Value) string {
	kind := v.FieldByName("Kind").String()
	var kinds []string
	for i := range v.NumField() {
		name, ok := v.Type().Field(i).Tag.Lookup("kind")
		switch {
		case !ok:
		case name != kind:
			kinds = append(kinds, name)
		case v.Field(i).IsNil():
			return fmt.Sprintf("is of kind %q, and its %s values are nil", kind, kind)
		default:
			return ""
		}
	}
	return fmt.Sprintf("is of kind %q, not one of %s", kind, strings.Join(kinds, ", "))
}

// tableOf is the table in theme.toml the part key is: topFigures's own, or
// one under [parts].
func tableOf(key string) string {
	if key == topFigures {
		return topFigures
	}
	return join(topParts, key)
}

// inherit sets n's layout, parts, figures and signals: each tf's where it
// sets it, else base's. A theme with no base must set them all.
func (n *node) inherit(tf *themeFile, base *node) error {
	got := reflect.ValueOf(n.w).Elem()
	mine := reflect.ValueOf(&tf.w).Elem()
	var theirs reflect.Value
	if base != nil {
		theirs = reflect.ValueOf(base.w).Elem()
	}
	for _, f := range inherited {
		dst, src := got.FieldByIndex(f.index), mine.FieldByIndex(f.index)
		switch {
		case tf.set[f.key]:
			dst.Set(src)
			n.from[f.key] = tf.d
		case base != nil:
			dst.Set(theirs.FieldByIndex(f.index))
			n.from[f.key] = base.from[f.key]
		case f.part:
			return tf.d.errf(tf.d.headerOf(topParts, 1), errMissing, "%s is missing %s", partsSection, f.key)
		default:
			return tf.d.errf(1, errMissing, "the theme is missing %s", f.key)
		}
	}
	return nil
}

// field is what a theme inherits from its base whole: its key in theme.toml
// (a part's within [parts]), its index in World, and whether it is a part.
type field struct {
	key   string
	index []int
	part  bool
}

// inherited is every field a theme inherits.
var inherited = func() []field {
	w := reflect.TypeFor[World]()
	byName := func(name string) []int {
		f, _ := w.FieldByName(name)
		return f.Index
	}
	out := make([]field, 0, 3+len(partKeys))
	out = append(out,
		field{key: topLayout, index: byName("Layout")},
		field{key: topFigures, index: byName("Figures")},
		field{key: topSignals, index: byName("Signals")},
	)
	parts := byName("Parts")
	for i, key := range partKeys {
		out = append(out, field{key: key, index: append(slices.Clip(parts), i), part: true})
	}
	return out
}()

// packOf is the theme's pack: its own where it has one, built on its base's
// where it has a base (art.LoadPackOver), else its base's, the same pointer.
func (l *loader) packOf(dir string, tf *themeFile, base *node) (*art.Pack, error) {
	if isFile(l.fsys, path.Join(dir, packFile)) {
		var under *art.Pack
		if base != nil {
			under = base.w.Pack
		}
		return l.pack(under, l.fsys, dir)
	}
	if base != nil {
		return base.w.Pack, nil
	}
	return nil, tf.d.errf(1, errNoPack, "%s has no %s and no base", dir, packFile)
}

// variantsOf is the theme's variants, in its order: each listed in its
// variants, every one a file of variants/, and every such file listed.
func (l *loader) variantsOf(dir string, tf *themeFile) ([]*theme.Theme, error) {
	if tf.variants == nil {
		return nil, tf.d.errf(1, errMissing, "the theme is missing %s", topVariants)
	}
	vdir := path.Join(dir, variantsDir)
	line := tf.d.lineOf("", topVariants, 1)
	for _, f := range variantNames(l.fsys, path.Base(dir)) {
		if !slices.Contains(tf.variants, f) {
			return nil, tf.d.errf(line, errVariant, "%s/%s%s is not in variants", variantsDir, f, variantExt)
		}
	}
	out := make([]*theme.Theme, 0, len(tf.variants))
	for _, name := range tf.variants {
		file := path.Join(vdir, name+variantExt)
		src, err := fs.ReadFile(l.fsys, file)
		if err != nil {
			return nil, tf.d.errf(line, errVariant, "variant %q has no file %s", name, file)
		}
		th, err := theme.Parse(name, src)
		if err != nil {
			// The variant's error starts with its file's name and line.
			return nil, fmt.Errorf("%s/%w", vdir, err)
		}
		out = append(out, th)
	}
	return out, nil
}

// checkArt refuses a part that names art the pack does not draw, art that
// does not fit where the room hangs it, a door of too few frames, a dial that
// does not fit the room's clock, a cast whose art the pack does not draw, or
// figures or furniture recolored by keys the pack's palette lacks.
func (n *node) checkArt() error {
	p := n.w.Pack
	if e := n.w.Parts.Door.Elevator; e != nil {
		d := n.from["door"]
		line := d.lineOf("parts.door", "sprite", d.headerOf("parts.door", 1))
		drawing := p.Named(e.Sprite)
		switch {
		case drawing == nil:
			return d.errf(line, errArt, "[parts.door] sprite %q is no piece or sprite of the pack", e.Sprite)
		case len(drawing.Frames()) < doorFrames:
			return d.errf(line, errArt, "[parts.door] sprite %q draws %d frames: a door is drawn shut, opening and open, %d",
				e.Sprite, len(drawing.Frames()), doorFrames)
		}
	}
	if err := n.checkSprites(); err != nil {
		return err
	}
	if dial := n.w.Parts.Clock.Dial; dial != nil {
		room := p.Room()
		if len(dial.Rows) != room.ClockH || len(dial.Rows[0]) != room.ClockW {
			d := n.from["clock"]
			return d.errf(d.lineOf("parts.clock", "rows", d.headerOf("parts.clock", 1)), errArt,
				"[parts.clock] rows draw a %dx%d dial, and the pack's room hangs a %dx%d clock",
				len(dial.Rows[0]), len(dial.Rows), room.ClockW, room.ClockH)
		}
	}
	if r := n.w.Figures.Recolour; r != nil {
		if err := n.checkRecolourPoses(r); err != nil {
			return err
		}
		if err := n.checkKeys(&r.Keys); err != nil {
			return err
		}
	}
	if f := n.w.Parts.Furniture.Recolour; f != nil {
		if err := n.checkFurnitureKeys(f); err != nil {
			return err
		}
	}
	if c := n.w.Figures.Characters; c != nil {
		return n.checkCast(c)
	}
	return nil
}

// walkPoses are the poses a walker is drawn in, whose frames step by the
// ground it covers: their art needs a stride.
var walkPoses = [...]string{"walking", "walking_back", "walking_coffee"}

// checkCast refuses a cast whose character draws a pose with art the pack
// does not draw, or walks in art with no stride; or a recolour of a key the
// pack's palette lacks.
func (n *node) checkCast(c *CharacterFigures) error {
	p, d := n.w.Pack, n.from[topFigures]
	at := d.lineOf(topFigures, "characters", d.headerOf(topFigures, 1))
	for i, ch := range c.Characters {
		line := d.itemOf(join(topFigures, "characters"), i, at)
		for _, pose := range PoseNames {
			name, _ := c.Draws(i, pose)
			if !drawn(p, name) {
				return d.errf(line, errArt, "[figures.characters] %q draws %s with %q, which is no piece or sprite of the pack",
					ch.Name, pose, name)
			}
			if slices.Contains(walkPoses[:], pose) && p.Named(name).Stride() == 0 {
				return d.errf(line, errArt, "[figures.characters] %q walks (%s) in %q, which has no stride", ch.Name, pose, name)
			}
			if size, over := n.overRoom(name); over {
				return d.errf(line, errArt, "[figures.characters] %q draws %s %dx%d, past the room's %s",
					ch.Name, pose, size.X, size.Y, n.roomFigure())
			}
		}
	}
	for _, k := range c.RecolourKeys {
		if _, ok := p.Palette().IndexOf(k); !ok {
			return d.errf(d.lineOf(topFigures, "recolour_keys", at), errKey,
				"[figures] recolour_keys has %q, which is no key of the pack's palette", string(k))
		}
	}
	return nil
}

// checkRecolourPoses refuses a pose drawn by no piece of the pack, or by a
// piece with a frame larger than the room's figure.
func (n *node) checkRecolourPoses(r *RecolourFigures) error {
	d := n.from[topFigures]
	for _, pose := range PoseNames {
		line := d.lineOf("figures.poses", pose, d.headerOf(topFigures, 1))
		if !isPiece(r.Poses[pose]) {
			return d.errf(line, errArt, "[figures.poses] %s is drawn by %q, which is no piece of the pack", pose, r.Poses[pose])
		}
		if size, over := n.overRoom(r.Poses[pose]); over {
			return d.errf(line, errArt, "[figures.poses] %s draws %s %dx%d, past the room's %s",
				r.Poses[pose], pose, size.X, size.Y, n.roomFigure())
		}
	}
	return nil
}

// overRoom reports the size of the first frame of the art name that is wider
// than the room's character_sprite_w or taller than its character_sprite_h.
func (n *node) overRoom(name string) (image.Point, bool) {
	room := n.w.Pack.Room()
	for _, f := range n.w.Pack.Named(name).Frames() {
		if f.W() > room.CharacterSpriteW || f.H() > room.CharacterSpriteH {
			return image.Pt(f.W(), f.H()), true
		}
	}
	return image.Point{}, false
}

// roomFigure is the size of figure the pack's room allows, as WxH.
func (n *node) roomFigure() string {
	room := n.w.Pack.Room()
	return fmt.Sprintf("%dx%d", room.CharacterSpriteW, room.CharacterSpriteH)
}

// doorFrames is how many frames a door's art draws at the least: shut,
// opening and open.
const doorFrames = 3

// checkKeys refuses a figure key that is no key of the pack's palette: a
// figure drawn in it would keep the pack's color, whoever it is.
func (n *node) checkKeys(k *FigureKeys) error {
	for _, key := range [...]struct {
		name string
		key  rune
	}{{"shirt", k.Shirt}, {"pants", k.Pants}, {"hair", k.Hair}, {"skin", k.Skin}} {
		if _, ok := n.w.Pack.Palette().IndexOf(key.key); !ok {
			d := n.from[topFigures]
			return d.errf(d.lineOf(topFigures, "keys", d.headerOf(topFigures, 1)), errKey,
				"[figures] keys %s %q is no key of the pack's palette", key.name, string(key.key))
		}
	}
	return nil
}

// checkSprites refuses an art kind's sprite the pack does not draw, or whose
// first frame does not fit the room: a tile with a hole, a window frame wider
// than the room's narrowest window, and a sign or a clock face of another size
// than the room's panel or clock.
func (n *node) checkSprites() error {
	parts, room := &n.w.Parts, n.w.Pack.Room()
	type sprite struct {
		key, name string
		fits      func(f *artFrame) string // why f does not fit; "" where it does
	}
	var sprites []sprite
	tile := func(f *artFrame) string {
		if f.holes() {
			return "has a transparent cell, which a tile laid edge to edge would leave a hole at"
		}
		return ""
	}
	exactly := func(what string, w, h int) func(f *artFrame) string {
		return func(f *artFrame) string {
			if f.W() != w || f.H() != h {
				return fmt.Sprintf("is %dx%d, and the pack's room hangs a %dx%d %s", f.W(), f.H(), w, h, what)
			}
			return ""
		}
	}
	if t := parts.Floor.Tiles; t != nil {
		sprites = append(sprites, sprite{"floor", t.Sprite, tile})
	}
	if t := parts.Wall.Tiles; t != nil {
		sprites = append(sprites, sprite{"wall", t.Sprite, tile})
	}
	if s := parts.Window.Sprite; s != nil {
		sprites = append(sprites, sprite{"window", s.Sprite, func(f *artFrame) string {
			if f.W() > room.WindowW {
				return fmt.Sprintf("is %d wide, past the pack's room's narrowest window, %d", f.W(), room.WindowW)
			}
			return ""
		}})
	}
	if s := parts.Sign.Sprite; s != nil {
		sprites = append(sprites, sprite{"sign", s.Sprite, exactly("sign", room.NeonPanelW, room.NeonPanelH)})
	}
	if s := parts.Clock.SpriteHands; s != nil {
		sprites = append(sprites, sprite{"clock", s.Sprite, exactly("clock", room.ClockW, room.ClockH)})
	}
	for _, a := range sprites {
		d, table := n.from[a.key], topParts+"."+a.key
		line := d.lineOf(table, "sprite", d.headerOf(table, 1))
		s := n.w.Pack.Named(a.name)
		if s == nil {
			return d.errf(line, errArt, "[%s] sprite %q is no piece or sprite of the pack", table, a.name)
		}
		if why := a.fits(&artFrame{s.FrameAt(0)}); why != "" {
			return d.errf(line, errArt, "[%s] sprite %q %s", table, a.name, why)
		}
	}
	return nil
}

// checkFurnitureKeys refuses a key of the furniture's that is no key of the
// pack's palette: art drawn in it would keep the pack's color, whatever the
// variant.
func (n *node) checkFurnitureKeys(f *RecolourFurniture) error {
	const table = "parts.furniture"
	a := &f.ApplianceKeys
	for _, key := range [...]struct {
		name string
		key  rune
	}{
		{"desk_bulb_key", f.DeskBulbKey},
		{"clock_face_key", f.ClockFaceKey},
		{"cup_key", f.CupKey},
		{"cup_shade_key", f.CupShadeKey},
		{"paper_key", f.PaperKey},
		{"paper_shade_key", f.PaperShadeKey},
		{"appliance_keys.vending_body", a.VendingBody},
		{"appliance_keys.vending_panel", a.VendingPanel},
		{"appliance_keys.vending_drinks[0]", a.VendingDrinks[0]},
		{"appliance_keys.vending_drinks[1]", a.VendingDrinks[1]},
		{"appliance_keys.vending_drinks[2]", a.VendingDrinks[2]},
		{"appliance_keys.vending_drinks[3]", a.VendingDrinks[3]},
		{"appliance_keys.vending_trim", a.VendingTrim},
		{"appliance_keys.vending_dark", a.VendingDark},
		{"appliance_keys.printer_body", a.PrinterBody},
		{"appliance_keys.printer_top", a.PrinterTop},
		{"appliance_keys.printer_glass", a.PrinterGlass},
		{"appliance_keys.printer_paper", a.PrinterPaper},
		{"appliance_keys.printer_tray", a.PrinterTray},
	} {
		if _, ok := n.w.Pack.Palette().IndexOf(key.key); !ok {
			d := n.from["furniture"]
			field, _, _ := strings.Cut(key.name, ".")
			return d.errf(d.lineOf(table, field, d.headerOf(table, 1)), errKey,
				"[%s] %s %q is no key of the pack's palette", table, key.name, string(key.key))
		}
	}
	return nil
}

// artFrame is a sprite's frame, as checkSprites measures it.
type artFrame struct{ *art.Frame }

// holes reports whether f has a transparent cell.
func (f *artFrame) holes() bool {
	return slices.ContainsFunc(f.Cells(), func(p art.Pixel) bool { return !p.Opaque })
}

// drawn reports whether name is a piece or a [sprites] art of p.
func drawn(p *art.Pack, name string) bool { return p.Named(name) != nil }

// isPiece reports whether name keys a piece, which every pack draws.
func isPiece(name string) bool {
	for p := range art.PieceCount {
		if p.Name() == name {
			return true
		}
	}
	return false
}
