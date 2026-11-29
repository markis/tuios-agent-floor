package theme

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"tuios-agent-floor/internal/scene/pix"
)

var (
	tableLine = regexp.MustCompile(`^\s*\[\[?\s*([^\[\]]+?)\s*\]`)
	keyLine   = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)\s*=`)
)

// Parse reads one color variant file into a Theme called name. The file has
// the top-level keys display_name and kind ("light" or "dark"), and one table
// for each color group of Theme, [surface], [office] and so on. Inside a
// table, each Go field is a key in snake_case; a color is "#rrggbb" and an
// array field is a TOML array of exactly its length. A missing key, an unknown
// key and a malformed value are each an error naming the file and the line.
func Parse(name string, src []byte) (*Theme, error) {
	parses.Add(1)
	p := &parser{file: name + ".toml", src: string(src)}
	t, err := p.parse(name)
	if err != nil {
		return nil, err
	}
	return t, nil
}

type parser struct {
	file string
	src  string
}

// Error is a problem in a variant file.
type Error struct {
	File string
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg) }

func (p *parser) errf(line int, format string, args ...any) error {
	return &Error{File: p.file, Line: max(line, 1), Msg: fmt.Sprintf(format, args...)}
}

// lineOf is the line where the key (or the table, when key is empty) is
// written, or 1 when it is not there. A key at the top that is written as a
// table, [key] or [[key]], is on its header's line.
func (p *parser) lineOf(group, key string) int {
	cur := ""
	for i, l := range strings.Split(p.src, "\n") {
		if m := tableLine.FindStringSubmatch(l); m != nil {
			cur = m[1]
			if key == "" && cur == group || group == "" && cur == key {
				return i + 1
			}
			continue
		}
		if m := keyLine.FindStringSubmatch(l); m != nil && cur == group && m[1] == key {
			return i + 1
		}
	}
	return 1
}

func (p *parser) parse(name string) (*Theme, error) {
	var raw map[string]any
	md, err := toml.Decode(p.src, &raw)
	if err != nil {
		if pe, ok := errors.AsType[toml.ParseError](err); ok {
			return nil, p.errf(pe.Position.Line, "%s", pe.Message)
		}
		return nil, p.errf(1, "%v", err)
	}
	if err := p.checkKnown(&md); err != nil {
		return nil, err
	}
	th := &Theme{Name: name}
	if err := p.header(&md, raw, th); err != nil {
		return nil, err
	}
	tv := reflect.ValueOf(th).Elem()
	for i := range tv.NumField() {
		if tv.Field(i).Kind() != reflect.Struct {
			continue
		}
		if err := p.group(&md, raw, snake(tv.Type().Field(i).Name), tv.Field(i)); err != nil {
			return nil, err
		}
	}
	return th, nil
}

// checkKnown refuses every key the file defines that a Theme does not have.
func (p *parser) checkKnown(md *toml.MetaData) error {
	known := map[string]bool{"display_name": true, "kind": true}
	for gf := range reflect.TypeFor[Theme]().Fields() {
		if gf.Type.Kind() != reflect.Struct {
			continue
		}
		g := snake(gf.Name)
		known[g] = true
		for f := range gf.Type.Fields() {
			known[g+"."+snake(f.Name)] = true
		}
	}
	for _, k := range md.Keys() {
		if known[k.String()] {
			continue
		}
		group, key := k[0], ""
		if len(k) > 1 {
			key = k[len(k)-1]
		}
		return p.errf(p.lineOf(group, key), "unknown key %q", k.String())
	}
	return nil
}

// header reads display_name and kind.
func (p *parser) header(md *toml.MetaData, raw map[string]any, th *Theme) error {
	if !md.IsDefined("display_name") {
		return p.errf(1, "missing display_name")
	}
	dn, ok := raw["display_name"].(string)
	if !ok || !shown(dn) {
		return p.errf(p.lineOf("", "display_name"), "display_name must be a string of 1 to %d printable characters", maxNameChars)
	}
	th.DisplayName = dn
	if !md.IsDefined("kind") {
		return p.errf(1, "missing kind")
	}
	switch raw["kind"] {
	case "light":
		th.Kind = Light
	case "dark":
		th.Kind = Dark
	default:
		return p.errf(p.lineOf("", "kind"), `kind must be "light" or "dark"`)
	}
	return nil
}

// maxNameChars is the most characters a variant's display name may have.
const maxNameChars = 64

// shown reports whether s may be shown as a variant's name: 1 to
// maxNameChars printable characters.
func shown(s string) bool {
	n := utf8.RuneCountInString(s)
	return n > 0 && n <= maxNameChars && utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

// group reads the table g into the color group gv, every field required.
func (p *parser) group(md *toml.MetaData, raw map[string]any, g string, gv reflect.Value) error {
	if !md.IsDefined(g) {
		return p.errf(1, "missing table [%s]", g)
	}
	tbl, ok := raw[g].(map[string]any)
	if !ok {
		return p.errf(p.lineOf("", g), "%s must be a table", g)
	}
	for j := range gv.NumField() {
		key := snake(gv.Type().Field(j).Name)
		if !md.IsDefined(g, key) {
			return p.errf(p.lineOf(g, ""), "[%s] is missing %s", g, key)
		}
		if err := p.setField(gv.Field(j), tbl[key], g, key); err != nil {
			return err
		}
	}
	return nil
}

// setField stores the value of key in the color or color array f. It finds
// the key's line only for an error: a scan of the file for every key would
// cost each parse more than the rest of it.
func (p *parser) setField(f reflect.Value, v any, group, key string) error {
	if f.Kind() == reflect.Array {
		list, ok := v.([]any)
		if !ok {
			return p.errf(p.lineOf(group, key), "%s.%s must be an array of %d colors", group, key, f.Len())
		}
		if len(list) != f.Len() {
			return p.errf(p.lineOf(group, key), "%s.%s has %d colors, want %d", group, key, len(list), f.Len())
		}
		for i, e := range list {
			c, err := color(e)
			if err != nil {
				return p.errf(p.lineOf(group, key), "%s.%s[%d]: %v", group, key, i, err)
			}
			f.Index(i).Set(reflect.ValueOf(c))
		}
		return nil
	}
	c, err := color(v)
	if err != nil {
		return p.errf(p.lineOf(group, key), "%s.%s: %v", group, key, err)
	}
	f.Set(reflect.ValueOf(c))
	return nil
}

// colorError says why a value is not a color.
type colorError string

func (e colorError) Error() string { return string(e) }

// color reads "#rrggbb".
func color(v any) (pix.RGB, error) {
	s, ok := v.(string)
	if !ok {
		return pix.RGB{}, colorError(`a color must be a string "#rrggbb"`)
	}
	bad := colorError(fmt.Sprintf("malformed color %q, want #rrggbb", s))
	if len(s) != 7 || s[0] != '#' {
		return pix.RGB{}, bad
	}
	var n [3]uint8
	for i := range n {
		hi, ok1 := hexDigit(s[1+2*i])
		lo, ok2 := hexDigit(s[2+2*i])
		if !ok1 || !ok2 {
			return pix.RGB{}, bad
		}
		n[i] = hi<<4 | lo
	}
	return pix.RGB{R: n[0], G: n[1], B: n[2]}, nil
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

// snake turns a Go field name into its TOML key: DaySkyA is day_sky_a, UI is
// ui.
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
