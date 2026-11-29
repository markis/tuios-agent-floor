package world

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"tuios-agent-floor/internal/scene/pix"
)

// What can be wrong with a theme. Every one reaches the caller inside an
// *Error that names the file and the line.
var (
	errSyntax      = errors.New("is not TOML")
	errUnknownKey  = errors.New("has an unknown key")
	errMissing     = errors.New("is missing a key")
	errType        = errors.New("has a value of the wrong type")
	errRange       = errors.New("has a value out of range")
	errInvalid     = errors.New("has values that disagree")
	errName        = errors.New("has a name that is no plain name")
	errUnknownKind = errors.New("names an unknown kind")
	errBaseCycle   = errors.New("has a base cycle")
	errNoBase      = errors.New("names a base that is no theme")
	errNoTheme     = errors.New("is no theme")
	errNoPack      = errors.New("has no pack")
	errVariant     = errors.New("lists its variants wrong")
	errArt         = errors.New("names art its pack does not draw")
	errKey         = errors.New("names a key its pack's palette lacks")
	errKindValues  = errors.New("has a part without its kind's values")
)

// Error is what is wrong with a theme's theme.toml, at a line of it.
type Error struct {
	File string // the file's path in the themes' file system
	Line int    // 1-based
	Err  error  // what is wrong; errors.Is finds the kind of fault through it
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %v", e.File, e.Line, e.Err) }

func (e *Error) Unwrap() error { return e.Err }

// fault is a fault's own words, and the kind it is.
type fault struct {
	msg  string
	kind error
}

func (f *fault) Error() string { return f.msg }

func (f *fault) Unwrap() error { return f.kind }

// invalid is a kind's own check failing: the key it is about, and why; and
// for a key that holds a list of tables, which of them, from 1 (0 for none).
type invalid struct {
	key  string
	msg  string
	item int
}

func invalidf(key, format string, args ...any) *invalid {
	return &invalid{key: key, msg: fmt.Sprintf(format, args...)}
}

// checker is a kind whose values must agree with each other.
type checker interface{ check() *invalid }

var (
	bareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+`)
	nameRE  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	rgbType = reflect.TypeFor[pix.RGB]()
)

// inline is the table a value written inline sits in: no line holds its
// keys, so a fault in one is blamed on the line of the key that holds it.
const inline = "\x00inline"

// decoder reads one theme file into Go values, blaming each fault on its line.
type decoder struct {
	file string
	// lines is the first line of each key, by its table and name, and of each
	// table's header, by its name and "".
	lines map[[2]string]int
	// items is the line of each header of an array of tables ([[name]]), by
	// its name, in the file's order: one for each of its tables.
	items map[string][]int
}

func newDecoder(file, src string) *decoder {
	d := &decoder{file: file, lines: map[[2]string]int{}, items: map[string][]int{}}
	table := ""
	for i, l := range strings.Split(src, "\n") {
		at := func(table, key string) {
			if _, ok := d.lines[[2]string{table, key}]; !ok {
				d.lines[[2]string{table, key}] = i + 1
			}
		}
		if t, ok := headerName(l); ok {
			table = t
			at(table, "")
			if strings.HasPrefix(strings.TrimSpace(l), "[[") {
				d.items[table] = append(d.items[table], i+1)
			}
			continue
		}
		path, ok := keyPath(l)
		if !ok {
			continue
		}
		// a dotted key's tables are on its line, where no header opens them
		t := table
		for _, p := range path[:len(path)-1] {
			t = join(t, p)
			at(t, "")
		}
		at(t, path[len(path)-1])
	}
	return d
}

// headerName is the name of the table the line l opens, [a] or [[a]], its
// parts unquoted, and false for a line that opens none: nothing but a
// comment may follow it, which tells it from an array's line such as [5],.
func headerName(l string) (string, bool) {
	inner, ok := strings.CutPrefix(strings.TrimSpace(l), "[")
	if !ok {
		return "", false
	}
	double := strings.HasPrefix(inner, "[")
	k, ok := keyParts(strings.TrimPrefix(inner, "["))
	if !ok {
		return "", false
	}
	rest, ok := strings.CutPrefix(k.rest, "]")
	if double && ok {
		rest, ok = strings.CutPrefix(rest, "]")
	}
	if rest = strings.TrimSpace(rest); !ok || rest != "" && !strings.HasPrefix(rest, "#") {
		return "", false
	}
	return strings.Join(k.path, "."), true
}

// keyPath is the key the line l sets, each part of a dotted key unquoted,
// and false for a line that sets none.
func keyPath(l string) ([]string, bool) {
	k, ok := keyParts(l)
	return k.path, ok && strings.HasPrefix(k.rest, "=")
}

// readKey is a TOML key read from the start of a line: its parts, unquoted,
// and the rest of the line after it.
type readKey struct {
	path []string
	rest string
}

// keyParts reads a TOML key from the start of s, bare or quoted parts joined
// by dots, spaces round each; false where s starts with none.
func keyParts(s string) (readKey, bool) {
	var k readKey
	for {
		s = strings.TrimLeft(s, " \t")
		var part string
		switch {
		case s == "":
			return readKey{}, false
		case s[0] == '"' || s[0] == '\'':
			end := strings.IndexByte(s[1:], s[0])
			if end < 0 {
				return readKey{}, false
			}
			part, s = s[1:1+end], s[2+end:]
		default:
			m := bareKey.FindString(s)
			if m == "" {
				return readKey{}, false
			}
			part, s = m, s[len(m):]
		}
		k.path = append(k.path, part)
		s = strings.TrimLeft(s, " \t")
		if rest, dotted := strings.CutPrefix(s, "."); dotted {
			s = rest
			continue
		}
		k.rest = s
		return k, true
	}
}

func (d *decoder) errf(line int, kind error, format string, args ...any) error {
	return &Error{File: d.file, Line: max(line, 1), Err: &fault{msg: fmt.Sprintf(format, args...), kind: kind}}
}

// lineOf is the line of key in table: its own line, else the header of the
// table it heads, else orElse.
func (d *decoder) lineOf(table, key string, orElse int) int {
	if n, ok := d.lines[[2]string{table, key}]; ok {
		return n
	}
	if n, ok := d.lines[[2]string{join(table, key), ""}]; ok && key != "" {
		return n
	}
	return orElse
}

// headerOf is the line of table's header, else orElse.
func (d *decoder) headerOf(table string, orElse int) int { return d.lineOf(table, "", orElse) }

// itemOf is the line of the header of the table at index i of the array of
// tables list, where the file writes it as one; else orElse.
func (d *decoder) itemOf(list string, i, orElse int) int {
	if lines := d.items[list]; i >= 0 && i < len(lines) {
		return lines[i]
	}
	return orElse
}

// join is the dotted name of key in table.
func join(table, key string) string {
	switch table {
	case "":
		return key
	case inline:
		return inline
	}
	return table + "." + key
}

// decode parses src into its top-level table.
func (d *decoder) decode(src string) (map[string]any, error) {
	var raw map[string]any
	if _, err := toml.Decode(src, &raw); err != nil {
		if pe, ok := errors.AsType[toml.ParseError](err); ok {
			return nil, d.errf(pe.Position.Line, errSyntax, "%s", pe.Message)
		}
		return nil, d.errf(1, errSyntax, "%v", err)
	}
	return raw, nil
}

// unknown refuses the first key of tbl, in the file's order, that known does
// not hold.
func (d *decoder) unknown(tbl map[string]any, known func(string) bool, table, where string, line int) error {
	first, at := "", 0
	for _, k := range sortedKeys(tbl) {
		if known(k) {
			continue
		}
		if n := d.lineOf(table, k, line); first == "" || n < at {
			first, at = k, n
		}
	}
	if first == "" {
		return nil
	}
	return d.errf(at, errUnknownKey, "%s has an unknown key %q", label(where), first)
}

// label is how a message names the table where.
func label(where string) string {
	if where == "" {
		return "the theme"
	}
	return "[" + where + "]"
}

// part reads the table v into the part out: its kind's pointer, the kind's
// values beside kind.
func (d *decoder) part(out reflect.Value, v any, table, where string, line int) error {
	tbl, ok := v.(map[string]any)
	if !ok {
		return d.errf(line, errType, "%s must be a table", where)
	}
	kv, ok := tbl["kind"]
	if !ok {
		return d.errf(d.headerOf(table, line), errMissing, "%s is missing kind", label(where))
	}
	kl := d.lineOf(table, "kind", line)
	kind, ok := kv.(string)
	if !ok {
		return d.errf(kl, errType, "%s.kind must be a string", where)
	}
	var kinds []string
	for i := range out.NumField() {
		f := out.Type().Field(i)
		name := f.Tag.Get("kind")
		if name == "" {
			continue
		}
		kinds = append(kinds, name)
		if name != kind {
			continue
		}
		p := reflect.New(f.Type.Elem())
		if err := d.table(p.Elem(), tbl, table, where, line, "kind"); err != nil {
			return err
		}
		if err := d.check(p.Interface(), table, where, line); err != nil {
			return err
		}
		out.FieldByName("Kind").SetString(kind)
		out.Field(i).Set(p)
		return nil
	}
	return d.errf(kl, errUnknownKind, "%s kind %q is not one of %s", where, kind, strings.Join(kinds, ", "))
}

// check runs v's own check, if it has one.
func (d *decoder) check(v any, table, where string, line int) error {
	c, ok := v.(checker)
	if !ok {
		return nil
	}
	if bad := c.check(); bad != nil {
		at := d.lineOf(table, bad.key, line)
		if bad.item > 0 {
			at = d.itemOf(join(table, bad.key), bad.item-1, at)
		}
		return d.errf(at, errInvalid, "%s.%s %s", where, bad.key, bad.msg)
	}
	return nil
}

// table reads tbl into the struct out, every field a key, every key a field
// but skip's. An embedded struct's fields are out's own, keys of tbl beside
// the rest.
func (d *decoder) table(out reflect.Value, tbl map[string]any, table, where string, line int, skip ...string) error {
	fields := keyed(out.Type())
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = snake(f.Name)
	}
	known := func(k string) bool { return slices.Contains(keys, k) || slices.Contains(skip, k) }
	if err := d.unknown(tbl, known, table, where, line); err != nil {
		return err
	}
	for i, key := range keys {
		v, ok := tbl[key]
		if !ok {
			return d.errf(d.headerOf(table, line), errMissing, "%s is missing %s", label(where), key)
		}
		at := place{where: join(where, key), table: join(table, key), line: d.lineOf(table, key, line), tag: fields[i].Tag}
		if err := d.value(out.FieldByIndex(fields[i].Index), v, at); err != nil {
			return err
		}
	}
	return nil
}

// keyed is the fields of the struct t that are keys, in order: its own, and
// in an embedded struct's place that struct's.
func keyed(t reflect.Type) []reflect.StructField {
	var out []reflect.StructField
	for _, f := range reflect.VisibleFields(t) {
		if !f.Anonymous {
			out = append(out, f)
		}
	}
	return out
}

// place is where a value goes: its name in messages, the table a table value
// would be, the line to blame, and its field's tags.
type place struct {
	where, table string
	line         int
	tag          reflect.StructTag
}

// in is the place of the element i of the list at p.
func (p place) in(i int) place {
	return place{where: fmt.Sprintf("%s[%d]", p.where, i), table: inline, line: p.line, tag: p.tag}
}

// value reads v into f.
func (d *decoder) value(f reflect.Value, v any, p place) error {
	t := f.Type()
	switch {
	case t == rgbType:
		return d.color(f, v, p)
	case t.Kind() == reflect.Struct:
		tbl, ok := v.(map[string]any)
		if !ok {
			return d.errf(p.line, errType, "%s must be a table", p.where)
		}
		return d.table(f, tbl, p.table, p.where, p.line)
	case t.Kind() == reflect.Array, t.Kind() == reflect.Slice:
		return d.list(f, v, p)
	case t.Kind() == reflect.Map:
		return d.dict(f, v, p)
	}
	return d.scalar(f, v, p)
}

// scalar reads v into the bool, whole number, rune, float or string f.
func (d *decoder) scalar(f reflect.Value, v any, p place) error {
	switch f.Kind() { //nolint:exhaustive // a part holds no other kind; the default refuses one
	case reflect.Bool:
		b, ok := v.(bool)
		if !ok {
			return d.errf(p.line, errType, "%s must be true or false", p.where)
		}
		f.SetBool(b)
	case reflect.Int, reflect.Uint8:
		return d.whole(f, v, p)
	case reflect.Int32:
		s, ok := v.(string)
		r, size := utf8.DecodeRuneInString(s)
		if !ok || s == "" || size != len(s) || r == utf8.RuneError {
			return d.errf(p.line, errType, "%s must be one character", p.where)
		}
		f.SetInt(int64(r))
	case reflect.Float32:
		return d.float(f, v, p)
	case reflect.String:
		s, ok := v.(string)
		if !ok || !text(s) {
			return d.errf(p.line, errType, "%s must be a string of 1 to 64 printable characters", p.where)
		}
		f.SetString(s)
	default:
		return d.errf(p.line, errType, "%s is of a type no theme sets", p.where)
	}
	return nil
}

// whole reads v into the whole number f, within its range.
func (d *decoder) whole(f reflect.Value, v any, p place) error {
	n, ok := v.(int64)
	if !ok {
		return d.errf(p.line, errType, "%s must be a whole number", p.where)
	}
	hi := int64(1024)
	if f.Kind() == reflect.Uint8 {
		hi = math.MaxUint8
	}
	r, err := wholeRange(p.tag, bounds[int64]{0, hi})
	if err != nil {
		return d.errf(p.line, errType, "%s: %v", p.where, err)
	}
	if n < r.lo || n > r.hi {
		return d.errf(p.line, errRange, "%s is %d, not from %d to %d", p.where, n, r.lo, r.hi)
	}
	if f.Kind() == reflect.Uint8 {
		f.SetUint(uint64(n)) //nolint:gosec // n is from 0 to 255, checked above
	} else {
		f.SetInt(n)
	}
	return nil
}

// float reads v into the float32 f, within its range: a share from 0 to 1
// unless its tag says otherwise.
func (d *decoder) float(f reflect.Value, v any, p place) error {
	var x float64
	switch n := v.(type) {
	case float64:
		x = n
	case int64:
		x = float64(n)
	default:
		return d.errf(p.line, errType, "%s must be a number", p.where)
	}
	r, err := floatRange(p.tag)
	if err != nil {
		return d.errf(p.line, errType, "%s: %v", p.where, err)
	}
	if math.IsNaN(x) || x < r.lo || x > r.hi {
		return d.errf(p.line, errRange, "%s is %v, not from %v to %v", p.where, x, r.lo, r.hi)
	}
	f.SetFloat(float64(float32(x)))
	return nil
}

// color reads v, "#rrggbb", into f.
func (d *decoder) color(f reflect.Value, v any, p place) error {
	s, ok := v.(string)
	if !ok {
		return d.errf(p.line, errType, `%s must be a color "#rrggbb"`, p.where)
	}
	c, ok := parseColor(s)
	if !ok {
		return d.errf(p.line, errType, `%s: malformed color %q, want "#rrggbb"`, p.where, s)
	}
	f.Set(reflect.ValueOf(c))
	return nil
}

// list reads the TOML array v into the array or slice f: an array exactly its
// length, a slice as long as its tag allows.
func (d *decoder) list(f reflect.Value, v any, p place) error {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || rv.Kind() != reflect.Slice {
		return d.errf(p.line, errType, "%s must be an array", p.where)
	}
	n := rv.Len()
	if f.Kind() == reflect.Array {
		if n != f.Len() {
			return d.errf(p.line, errType, "%s has %d values, want %d", p.where, n, f.Len())
		}
	} else {
		r, err := lenRange(p.tag)
		if err != nil {
			return d.errf(p.line, errType, "%s: %v", p.where, err)
		}
		if n < r.lo || n > r.hi {
			return d.errf(p.line, errRange, "%s has %d values, not from %d to %d", p.where, n, r.lo, r.hi)
		}
		f.Set(reflect.MakeSlice(f.Type(), n, n))
	}
	for i := range n {
		at := p.in(i)
		at.line = d.itemOf(p.table, i, at.line) // a table of an array of tables, at its own header
		if err := d.value(f.Index(i), rv.Index(i).Interface(), at); err != nil {
			return err
		}
	}
	return nil
}

// dict reads the table v into the map of strings f.
func (d *decoder) dict(f reflect.Value, v any, p place) error {
	tbl, ok := v.(map[string]any)
	if !ok {
		return d.errf(p.line, errType, "%s must be a table", p.where)
	}
	r, err := lenRange(p.tag)
	if err != nil {
		return d.errf(p.line, errType, "%s: %v", p.where, err)
	}
	if len(tbl) < r.lo || len(tbl) > r.hi {
		return d.errf(p.line, errRange, "%s has %d keys, not from %d to %d", p.where, len(tbl), r.lo, r.hi)
	}
	m := reflect.MakeMapWithSize(f.Type(), len(tbl))
	for _, k := range sortedKeys(tbl) {
		e := reflect.New(f.Type().Elem()).Elem()
		at := place{where: join(p.where, k), table: inline, line: d.lineOf(p.table, k, p.line), tag: p.tag}
		if err := d.value(e, tbl[k], at); err != nil {
			return err
		}
		m.SetMapIndex(reflect.ValueOf(k), e)
	}
	f.Set(m)
	return nil
}

// What can be wrong with a field's tag: a fault in the code, not the theme,
// that the tests of every part find.
var errTag = errors.New("has a malformed tag")

// bounds is the least and the most a value may be, both allowed.
type bounds[T int | int64 | float64] struct{ lo, hi T }

// tagBounds is the tag key on a field, "lo,hi", each read by parse; or for a
// field with no such tag.
func tagBounds[T int | int64 | float64](tag reflect.StructTag, key string, or bounds[T], parse func(string) (T, error)) (bounds[T], error) {
	s, ok := tag.Lookup(key)
	if !ok {
		return or, nil
	}
	a, b, ok := strings.Cut(s, ",")
	lo, err1 := parse(a)
	hi, err2 := parse(b)
	if !ok || err1 != nil || err2 != nil {
		return bounds[T]{}, fmt.Errorf("%w %s:%q", errTag, key, s)
	}
	return bounds[T]{lo, hi}, nil
}

// wholeRange is the least and the most a whole number may be: its range tag,
// else or.
func wholeRange(tag reflect.StructTag, or bounds[int64]) (bounds[int64], error) {
	return tagBounds(tag, "range", or, func(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) })
}

// floatRange is the least and the most a float may be: its range tag, else 0
// and 1.
func floatRange(tag reflect.StructTag) (bounds[float64], error) {
	return tagBounds(tag, "range", bounds[float64]{0, 1}, func(s string) (float64, error) { return strconv.ParseFloat(s, 64) })
}

// lenRange is the fewest and the most values a slice or map may hold: its len
// tag, else 1 and 64.
func lenRange(tag reflect.StructTag) (bounds[int], error) {
	return tagBounds(tag, "len", bounds[int]{1, 64}, strconv.Atoi)
}

// parseColor reads "#rrggbb".
func parseColor(s string) (pix.RGB, bool) {
	if len(s) != 7 || s[0] != '#' {
		return pix.RGB{}, false
	}
	n, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return pix.RGB{}, false
	}
	return pix.RGB{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n)}, true //nolint:gosec // each is one byte of n
}

// text reports whether s is a value a theme may write as a string: 1 to 64
// printable characters.
func text(s string) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > 64 {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

// plainName reports whether s may name a theme, a variant, a layout or a piece
// of art: no path, no space, at most 64 bytes.
func plainName(s string) bool { return nameRE.MatchString(s) }

// sortedKeys is m's keys in order.
func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// snake turns a Go field name into its TOML key: StutterFlashesMS is
// stutter_flashes_ms, ContactHalfHMin contact_half_h_min.
func snake(s string) string {
	var b strings.Builder
	r := []rune(s)
	for i, c := range r {
		if c >= 'A' && c <= 'Z' && i > 0 {
			prevUpper := r[i-1] >= 'A' && r[i-1] <= 'Z'
			nextLower := i+1 < len(r) && r[i+1] >= 'a' && r[i+1] <= 'z'
			if !prevUpper || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(c)
	}
	return strings.ToLower(b.String())
}

// themeFile is one theme.toml, read: its base, its variants' names, and the
// layout, parts, figures and signals it sets.
type themeFile struct {
	d        *decoder
	base     string
	variants []string
	w        World           // what it sets of Layout, Parts, Figures and Signals
	set      map[string]bool // which of them it sets, by key: a part's own within [parts]
}

// partKeys is each part's key in [parts], in Parts' order.
var partKeys = func() []string {
	t := reflect.TypeFor[Parts]()
	out := make([]string, t.NumField())
	for i := range out {
		out[i] = snake(t.Field(i).Name)
	}
	return out
}()

// topKeys is every key a theme.toml may have at its top.
var topKeys = []string{topBase, topLayout, topVariants, topParts, topFigures, topSignals}

// parseFile reads src, the theme file file: its base and layout, the names of
// its variants, and the parts, figures and signals it sets, each whole.
func parseFile(file, src string) (*themeFile, error) {
	d := newDecoder(file, src)
	raw, derr := d.decode(src)
	if derr != nil {
		return nil, derr
	}
	if err := d.unknown(raw, func(k string) bool { return slices.Contains(topKeys, k) }, "", "", 1); err != nil {
		return nil, err
	}
	tf := &themeFile{d: d, set: map[string]bool{}}
	if v, ok := raw[topBase]; ok {
		base, err := d.name(v, topBase)
		if err != nil {
			return nil, err
		}
		tf.base = base
	}
	if v, ok := raw[topLayout]; ok {
		layout, err := d.name(v, topLayout)
		if err != nil {
			return nil, err
		}
		tf.w.Layout, tf.set[topLayout] = layout, true
	}
	for _, read := range []func(map[string]any) error{tf.readVariants, tf.readParts, tf.readFigures, tf.readSignals} {
		if err := read(raw); err != nil {
			return nil, err
		}
	}
	return tf, nil
}

// readFigures reads [figures], if the file has it.
func (tf *themeFile) readFigures(raw map[string]any) error {
	v, ok := raw[topFigures]
	if !ok {
		return nil
	}
	if err := tf.d.part(reflect.ValueOf(&tf.w.Figures).Elem(), v, topFigures, topFigures, tf.d.lineOf("", topFigures, 1)); err != nil {
		return err
	}
	tf.set[topFigures] = true
	return nil
}

// readSignals reads [signals], if the file has it.
func (tf *themeFile) readSignals(raw map[string]any) error {
	v, ok := raw[topSignals]
	if !ok {
		return nil
	}
	line := tf.d.lineOf("", topSignals, 1)
	tbl, ok := v.(map[string]any)
	if !ok {
		return tf.d.errf(line, errType, "%s must be a table", topSignals)
	}
	if err := tf.d.table(reflect.ValueOf(&tf.w.Signals).Elem(), tbl, topSignals, topSignals, line); err != nil {
		return err
	}
	tf.set[topSignals] = true
	return nil
}

// name reads v, the top-level key's value, as a plain name.
func (d *decoder) name(v any, key string) (string, error) {
	line := d.lineOf("", key, 1)
	s, ok := v.(string)
	if !ok {
		return "", d.errf(line, errType, "%s must be a string", key)
	}
	if !plainName(s) {
		return "", d.errf(line, errName, "%s %q is no plain name", key, s)
	}
	return s, nil
}

// readVariants reads variants, if the file has it: the theme's own variants'
// names, in its order, each once.
func (tf *themeFile) readVariants(raw map[string]any) error {
	d := tf.d
	v, ok := raw[topVariants]
	if !ok {
		return nil
	}
	line := d.lineOf("", topVariants, 1)
	var names []string
	if err := d.value(reflect.ValueOf(&names).Elem(), v, place{where: topVariants, table: inline, line: line}); err != nil {
		return err
	}
	for i, n := range names {
		if !plainName(n) {
			return d.errf(line, errName, "%s[%d] %q is no plain name", topVariants, i, n)
		}
		if slices.Contains(names[:i], n) {
			return d.errf(line, errVariant, "%s names %q twice", topVariants, n)
		}
	}
	tf.variants = names
	return nil
}

// readParts reads [parts]: each part the theme sets, of the kind it names.
func (tf *themeFile) readParts(raw map[string]any) error {
	d := tf.d
	v, ok := raw[topParts]
	if !ok {
		return nil
	}
	line := d.lineOf("", topParts, 1)
	tbl, ok := v.(map[string]any)
	if !ok {
		return d.errf(line, errType, "%s must be a table", topParts)
	}
	if err := d.unknown(tbl, func(k string) bool { return slices.Contains(partKeys, k) }, topParts, topParts, line); err != nil {
		return err
	}
	parts := reflect.ValueOf(&tf.w.Parts).Elem()
	for i, key := range partKeys {
		pv, ok := tbl[key]
		if !ok {
			continue
		}
		table := join(topParts, key)
		if err := d.part(parts.Field(i), pv, table, table, d.lineOf(topParts, key, line)); err != nil {
			return err
		}
		tf.set[key] = true
	}
	return nil
}
