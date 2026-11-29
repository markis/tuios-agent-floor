// Package config reads the optional config file, the owner's own and never written by the
// office: `$XDG_CONFIG_HOME/tuios-agent-floor/config.toml`, else `$HOME/.config/tuios-agent-floor/config.toml`.
package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"

	"github.com/BurntSushi/toml"
)

// Pet is one [[pets]] stanza that names a kind there is. Nothing draws it yet.
type Pet struct {
	// Kind is "cat" or "dog".
	Kind string
	// Name is what the stanza names it, else the kind's own.
	Name string
}

// The pet kinds, and the name each has where a stanza gives none, in the order of the default.
var kinds = [...]petKind{{"cat", "Office Cat"}, {"dog", "Office Dog"}}

type petKind struct{ kind, name string }

// Config is what the file says, checked: a value that is not usable is left at its default, and
// said so by a warning of Load.
type Config struct {
	// Theme is a theme there is, and one of its variants, or none where the file names none.
	Theme Theme
	// Layout is the name of a built-in layout, or "" where the file names none.
	Layout string
	// MaxDesks is the cap on the desks of a floor, or 0 where the file sets none.
	MaxDesks int
	Motion   Motion
	// Pets are the cat and the dog where the file has no `pets` key, none where it is empty.
	Pets []Pet
	// PetWarnings is what is wrong with the [[pets]] stanzas, in the words and by the cap of Load's
	// warnings. It is withheld from them while nothing draws a pet, and kept for when something
	// does.
	PetWarnings []string
}

func defaults() Config {
	c := Config{}
	for _, k := range kinds {
		c.Pets = append(c.Pets, Pet{Kind: k.kind, Name: k.name})
	}
	return c
}

// Path is where the config file is: under an absolute XDG_CONFIG_HOME, else under an absolute
// HOME; a relative or blank one counts as none. With neither it is "" and nothing is read. That
// departs from the reference, which then reads from the directory the office is run in: a config
// that is found wherever one stands is a surprise.
func Path(getenv func(string) string) string {
	base := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		home := getenv("HOME")
		if !filepath.IsAbs(home) {
			return ""
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "tuios-agent-floor", "config.toml")
}

// Load reads the file at path. It never fails: a file that is not there is the defaults, and
// whatever else is wrong with it is the defaults and a warning, but for what is wrong with the
// pets, which is in Config.PetWarnings. Each warning is one line with nothing in it that a
// terminal would act on. It never waits, and never writes. layouts are the names of the layouts
// there are, which a `layout` key may name.
//
//nolint:gocritic // two results of two types; named ones are barred by nonamedreturns
func Load(path string, layouts []string) (Config, []string) {
	contents, err := read(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return defaults(), nil
	case errors.Is(err, errTooLarge):
		return defaults(), []string{line("malformed config %s — ALL settings reset to defaults (%s)", path, err)}
	case err != nil:
		return defaults(), []string{line("cannot read config %s (%s) — using defaults", path, err)}
	}
	cfg, warnings, err := decode(contents, layouts)
	if err != nil {
		return defaults(), []string{line("malformed config %s — ALL settings reset to defaults (%s)", path, err)}
	}
	return cfg, capped(warnings)
}

// maxWarnings is how many warnings are shown, so that a file that is all mistakes is not a
// screenful, nor a log of one.
const maxWarnings = 16

// capped is the first maxWarnings of the warnings, and a line that says how many more there are.
func capped(warnings []string) []string {
	if len(warnings) <= maxWarnings {
		return warnings
	}
	return append(warnings[:maxWarnings:maxWarnings], fmt.Sprintf("… and %d more", len(warnings)-maxWarnings))
}

// line is a warning, safe to show: the config's own words in it cannot move the cursor, set the
// title or reorder the line.
func line(format string, args ...any) string {
	s := strings.NewReplacer("\r", " ", "\n", " ").Replace(fmt.Sprintf(format, args...))
	return agent.StripUnsafe(s)
}

var (
	errNotRegular = errors.New("not a regular file")
	errNotUTF8    = errors.New("stream did not contain valid UTF-8")
	errTooLarge   = errors.New("larger than 16 KiB")
)

// read is the whole of the file, which is followed through a symlink as the reference does. It is
// opened without waiting for a writer, which a FIFO would wait for, and only a regular file is read.
func read(path string) (string, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0) //nolint:gosec // the config path is the owner's own, read on purpose
	if err != nil {
		return "", unwrap(err)
	}
	defer f.Close()
	info, err := f.Stat()
	switch {
	case err != nil:
		return "", unwrap(err)
	case !info.Mode().IsRegular():
		return "", errNotRegular
	case info.Size() > maxSize:
		return "", errTooLarge
	}
	b, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	switch {
	case err != nil:
		return "", unwrap(err)
	case len(b) > maxSize: // it grew
		return "", errTooLarge
	}
	if !utf8.Valid(b) {
		return "", errNotUTF8
	}
	return string(b), nil
}

// unwrap is the cause of a failed call, without the call and the path that say it again.
func unwrap(err error) error {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		if errors.Is(pe.Err, fs.ErrNotExist) {
			return fs.ErrNotExist
		}
		return pe.Err
	}
	return err
}

// problem is what is wrong with a value of the file's, which is the reference's type error.
type problem string

func (p problem) Error() string { return string(p) }

// reading is a decoding of the text. The keys are the table's own, taken as they are spelled: a
// decoder that fills a struct would match `Theme` to `theme`, which the reference does not, and an
// unsigned field would wrap a negative integer.
type reading struct {
	table    map[string]any
	cfg      Config
	warnings []string
	// pets is what is wrong with the pets, withheld from the warnings.
	pets []string
}

func decode(text string, layouts []string) (Config, []string, error) {
	if err := check(text); err != nil {
		return Config{}, nil, err
	}
	r := reading{cfg: defaults()}
	if _, err := toml.Decode(text, &r.table); err != nil {
		return Config{}, nil, fmt.Errorf("%w", err)
	}
	for _, read := range []func() error{r.theme, func() error { return r.layout(layouts) }, r.maxDesks, r.petStanzas, r.motion} {
		if err := read(); err != nil {
			return Config{}, nil, err
		}
	}
	r.cfg.PetWarnings = capped(r.pets)
	return r.cfg, r.warnings, nil
}

func (r *reading) warnf(format string, args ...any) {
	r.warnings = append(r.warnings, line(format, args...))
}

// petWarnf is warnf of the pets'.
func (r *reading) petWarnf(format string, args ...any) {
	r.pets = append(r.pets, line(format, args...))
}

// text is the string at key, nil where there is none.
func text(table map[string]any, key string) (*string, error) {
	v, ok := table[key]
	if !ok {
		return nil, nil //nolint:nilnil // nil is the key not being there
	}
	s, isString := v.(string)
	if !isString {
		return nil, problem(key + " must be a string")
	}
	return &s, nil
}

// theme is the key that names a theme and its variant (ParseTheme), which it checks by their
// names alone: no theme is parsed to read a config.
func (r *reading) theme() error {
	name, err := text(r.table, "theme")
	if err != nil || name == nil {
		return err
	}
	if th, ok := ParseTheme(*name); ok {
		r.cfg.Theme = th
	} else {
		r.warnf("unknown theme %q in config — ignoring (falling back to the default)", *name)
	}
	return nil
}

// layout is the key that names a built-in layout. A name that is none of them is a warning, as
// an unknown theme is; a value that is no string is a malformed file, as it is for the others.
func (r *reading) layout(layouts []string) error {
	name, err := text(r.table, "layout")
	switch {
	case err != nil || name == nil:
		return err
	case slices.Contains(layouts, *name):
		r.cfg.Layout = *name
	default:
		r.warnf("unknown layout %q in config — ignoring (falling back to the default office); layouts: %s",
			*name, strings.Join(layouts, ", "))
	}
	return nil
}

func (r *reading) maxDesks() error {
	v, ok := r.table["max-desks"]
	if !ok {
		return nil
	}
	n, isInt := v.(int64)
	if !isInt || n < 0 || n > math.MaxInt {
		return problem("max-desks must be a non-negative integer")
	}
	if n == 0 {
		r.warnf("max-desks = 0 in config would hide every agent — ignoring it " +
			"(the --max-desks flag or auto-computed capacity applies)")
	}
	r.cfg.MaxDesks = int(n)
	return nil
}

func (r *reading) motion() error {
	name, err := text(r.table, "motion")
	if err != nil || name == nil {
		return err
	}
	if m, known := ParseMotion(*name); known {
		r.cfg.Motion = m
	} else {
		r.warnf("unknown motion %q in config — ignoring (falling back to the default)", *name)
	}
	return nil
}

// petStanzas resolves the stanzas: one of an unknown kind is skipped with a warning, the rest stay.
func (r *reading) petStanzas() error {
	v, ok := r.table["pets"]
	if !ok {
		return nil
	}
	stanzas, err := tables(v)
	if err != nil {
		return err
	}
	r.cfg.Pets = []Pet{}
	for _, s := range stanzas {
		kind, err := text(s, "kind")
		if err != nil {
			return err
		}
		given, err := text(s, "name")
		if err != nil {
			return err
		}
		i := slices.IndexFunc(kinds[:], func(k petKind) bool { return kind != nil && k.kind == *kind })
		if i < 0 {
			shown := "<missing>"
			if kind != nil {
				shown = *kind
			}
			r.petWarnf("missing or unknown pet `kind` %q in [[pets]] config — skipping that pet", shown)
			continue
		}
		name := ""
		if given != nil {
			name = strings.TrimSpace(agent.StripUnsafe(*given))
		}
		if name == "" {
			name = kinds[i].name
		}
		r.cfg.Pets = append(r.cfg.Pets, Pet{Kind: kinds[i].kind, Name: name})
	}
	if len(r.cfg.Pets) == 0 && len(stanzas) > 0 {
		r.pets = append(r.pets, "all [[pets]] entries had unknown kinds — no pets will appear")
	}
	return nil
}

// tables is the stanzas of an array of tables, which the decoder gives as one type, and as another
// where it is written inline.
func tables(v any) ([]map[string]any, error) {
	switch v := v.(type) {
	case []map[string]any:
		return v, nil
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, e := range v {
			t, ok := e.(map[string]any)
			if !ok {
				return nil, problem("pets must be an array of tables")
			}
			out = append(out, t)
		}
		return out, nil
	}
	return nil, problem("pets must be an array of tables")
}
