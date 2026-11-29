package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/config"
)

func env(kv ...string) func(string) string {
	return func(k string) string {
		for i := 0; i+1 < len(kv); i += 2 {
			if kv[i] == k {
				return kv[i+1]
			}
		}
		return ""
	}
}

// layoutNames stands in for the built-in layouts' names, which config is not given by import.
var layoutNames = []string{"open-floor"}

// load writes text as a config file in a directory of its own and loads it.
func load(t *testing.T, text string) (config.Config, []string) { //nolint:gocritic // as config.Load
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return config.Load(path, layoutNames)
}

func petNames(c *config.Config) map[string]string {
	m := map[string]string{}
	for _, p := range c.Pets {
		m[p.Kind] = p.Name
	}
	return m
}

func wantOneWarning(t *testing.T, w []string, fragments ...string) {
	t.Helper()
	if len(w) != 1 {
		t.Fatalf("warnings = %q, want one", w)
	}
	for _, f := range fragments {
		if !strings.Contains(w[0], f) {
			t.Errorf("warning %q lacks %q", w[0], f)
		}
	}
}

func wantDefaults(t *testing.T, c *config.Config) {
	t.Helper()
	if c.Theme != (config.Theme{}) || c.MaxDesks != 0 || c.Motion != config.Auto {
		t.Errorf("not the defaults: %+v", c)
	}
	names := petNames(c)
	if len(c.Pets) != 2 || names["cat"] != "Office Cat" || names["dog"] != "Office Dog" {
		t.Errorf("pets are %+v, want the default cat and dog", c.Pets)
	}
}

func TestLoadMissingCollectsNoWarning(t *testing.T) {
	c, w := config.Load(filepath.Join(t.TempDir(), "none", "config.toml"), layoutNames)
	if len(w) != 0 {
		t.Errorf("a missing config is normal, not %q", w)
	}
	wantDefaults(t, &c)
}

// A file of the working directory's is no config, whatever the path says.
func TestLoadOfNoPathIsTheDefaultsAndNoWarning(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("config.toml", []byte("theme = \"dracula\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, w := config.Load("", layoutNames)
	if len(w) != 0 {
		t.Errorf("%q", w)
	}
	wantDefaults(t, &c)
}

func TestConfigPathXdgHomeAndRelativeBranches(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  func(string) string
		want string
	}{
		{"absolute xdg", env("XDG_CONFIG_HOME", "/xdg/base", "HOME", "/home/u"), "/xdg/base/tuios-agent-floor/config.toml"},
		{"empty xdg", env("XDG_CONFIG_HOME", "", "HOME", "/home/u"), "/home/u/.config/tuios-agent-floor/config.toml"},
		{"blank xdg", env("XDG_CONFIG_HOME", "   ", "HOME", "/home/u"), "/home/u/.config/tuios-agent-floor/config.toml"},
		{"relative xdg", env("XDG_CONFIG_HOME", "rel/xdg", "HOME", "/home/u"), "/home/u/.config/tuios-agent-floor/config.toml"},
		{"relative xdg and no home", env("XDG_CONFIG_HOME", "rel/xdg"), ""},
		{"relative home", env("HOME", "rel/home"), ""},
		{"no xdg", env("HOME", "/home/u"), "/home/u/.config/tuios-agent-floor/config.toml"},
		// Where the reference falls back to a directory of whatever the office is run in, there is
		// none here: a config that is read from wherever one stands is a surprise.
		{"no home", env(), ""},
		{"blank home", env("HOME", " \t"), ""},
	} {
		if got := config.Path(tc.env); got != tc.want {
			t.Errorf("%s: Path = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestLoadUnreadablePathReturnsDefaults(t *testing.T) {
	dir := t.TempDir()
	c, w := config.Load(dir, layoutNames)
	wantOneWarning(t, w, "cannot read config "+dir, "— using defaults")
	wantDefaults(t, &c)
}

func TestLoadMalformedReturnsDefaults(t *testing.T) {
	c, w := load(t, "theme = \"dracula\"\nnot valid { toml }}}")
	wantOneWarning(t, w, "malformed config ", "— ALL settings reset to defaults (")
	wantDefaults(t, &c)
}

func TestLoadPartialToml(t *testing.T) {
	c, w := load(t, "theme = \"cyberpunk\"\n")
	if len(w) != 0 || c.Theme.String() != "office/cyberpunk" || c.MaxDesks != 0 || c.Motion != config.Auto {
		t.Errorf("%+v, %q", c, w)
	}
}

func TestLoadIgnoresUnknownKeys(t *testing.T) {
	c, w := load(t, "theme = \"normal\"\nfuture-key = 42\n[floating]\nx = 1\n")
	if len(w) != 0 || c.Theme.String() != "office/normal" {
		t.Errorf("%+v, %q", c, w)
	}
}

// A key is its exact spelling, as in the reference: the decoder alone would match Theme to theme.
// What is wrong with the pets is withheld, as nothing draws them yet.
func TestAKeyInOtherCaseIsAnUnknownKey(t *testing.T) {
	c, w := load(t, "Theme = \"dracula\"\nMAX-DESKS = 3\nMotion = \"still\"\n[[Pets]]\nkind = \"cat\"\n[[pets]]\nKind = \"dog\"\n")
	p := c.PetWarnings
	if len(w) != 0 || len(p) != 2 || !strings.Contains(p[0], "<missing>") || !strings.Contains(p[1], "no pets will appear") {
		t.Errorf("only the stanza that has no kind warns, and is withheld: %q, %q", w, p)
	}
	if c.Theme != (config.Theme{}) || c.MaxDesks != 0 || c.Motion != config.Auto || len(c.Pets) != 0 {
		t.Errorf("a key in other case was taken: %+v", c)
	}
}

func TestMaxDesks(t *testing.T) {
	c, w := load(t, "max-desks = 8\n")
	if len(w) != 0 || c.MaxDesks != 8 {
		t.Errorf("%+v, %q", c, w)
	}
	c, w = load(t, "max-desks = 9223372036854775807\n")
	if len(w) != 0 || c.MaxDesks <= 0 {
		t.Errorf("the largest integer: %+v, %q", c, w)
	}
}

func TestMaxDesksZeroIsIgnoredWithWarning(t *testing.T) {
	c, w := load(t, "max-desks = 0\ntheme = \"gruvbox\"\n")
	wantOneWarning(t, w, "max-desks = 0 in config would hide every agent — ignoring it "+
		"(the --max-desks flag or auto-computed capacity applies)")
	if c.MaxDesks != 0 || c.Theme.String() != "office/gruvbox" {
		t.Errorf("0 is unset and the rest stays: %+v", c)
	}
}

// The reference reads an unsigned integer, so these are errors of the type, and malformed.
func TestMaxDesksThatIsNotAPositiveIntegerIsMalformed(t *testing.T) {
	for _, text := range []string{
		"max-desks = -1\n",
		"max-desks = -9223372036854775808\n",
		"max-desks = 9223372036854775808\n", // 2^63
		"max-desks = 18446744073709551615\n",
		"max-desks = 1.5\n",
		"max-desks = \"8\"\n",
		"max-desks = true\n",
	} {
		c, w := load(t, "theme = \"dracula\"\n"+text)
		wantOneWarning(t, w, "malformed config ", "ALL settings reset")
		wantDefaults(t, &c)
	}
}

func TestThemeAndMotionOfTheWrongTypeAreMalformed(t *testing.T) {
	wrong := []string{
		"theme = 5\n", "motion = true\n", "pets = \"cat\"\n", "pets = [\"cat\"]\n",
		"[[pets]]\nkind = 3\n", "[[pets]]\nname = 3\n",
	}
	for _, text := range wrong {
		c, w := load(t, text)
		wantOneWarning(t, w, "malformed config ")
		wantDefaults(t, &c)
	}
}

func TestResolveThemeCollectsUnknownConfigThemeWarning(t *testing.T) {
	c, w := load(t, "theme = \"not-a-theme\"\n")
	wantOneWarning(t, w, "unknown theme \"not-a-theme\" in config — ignoring (falling back to the default)")
	if c.Theme != (config.Theme{}) {
		t.Errorf("Theme = %q, want it unset", c.Theme)
	}
	for _, name := range []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"} {
		if c, w := load(t, "theme = \""+name+"\"\n"); c.Theme.String() != "office/"+name || len(w) != 0 {
			t.Errorf("%s: %q, %q", name, c.Theme, w)
		}
	}
	for _, name := range []string{"Dracula", " dracula", "dracula ", ""} {
		if c, w := load(t, "theme = \""+name+"\"\n"); c.Theme != (config.Theme{}) || len(w) != 1 {
			t.Errorf("%q: names no theme: %q, %q", name, c.Theme, w)
		}
	}
}

func TestMotionParsesFromTheFileAndATypoFallsBackToAuto(t *testing.T) {
	for text, want := range map[string]config.Motion{
		"":                     config.Auto,
		"motion = \"auto\"\n":  config.Auto,
		"motion = \"full\"\n":  config.Full,
		"motion = \"still\"\n": config.Still,
		"motion = \"calm\"\n":  config.Calm,
	} {
		if c, w := load(t, text); c.Motion != want || len(w) != 0 {
			t.Errorf("%q: %v, %q", text, c.Motion, w)
		}
	}
	for _, typo := range []string{"stil", "Still", " calm", ""} {
		c, w := load(t, "motion = \""+typo+"\"\n")
		wantOneWarning(t, w, "unknown motion \""+typo+"\" in config — ignoring (falling back to the default)")
		if c.Motion != config.Auto {
			t.Errorf("%q gave %v", typo, c.Motion)
		}
	}
}

func TestPetsAbsentReturnsAllWithDefaultNames(t *testing.T) {
	c, w := load(t, "future = 1\n")
	if len(w) != 0 {
		t.Error(w)
	}
	wantDefaults(t, &c)
}

func TestPetsEmptyArrayReturnsNone(t *testing.T) {
	c, w := load(t, "pets = []\n")
	if len(w) != 0 || len(c.Pets) != 0 {
		t.Errorf("%+v, %q", c.Pets, w)
	}
}

func TestPetsEntryAbsentNameFallsBackToDefault(t *testing.T) {
	c, _ := load(t, "[[pets]]\nkind = \"dog\"\n")
	if len(c.Pets) != 1 || c.Pets[0].Kind != "dog" || c.Pets[0].Name != "Office Dog" {
		t.Errorf("%+v", c.Pets)
	}
}

func TestPetsEntryNameTrimmedEmptyFallsBack(t *testing.T) {
	c, w := load(t, "[[pets]]\nkind = \"cat\"\nname = \"  Mittens  \"\n[[pets]]\nkind = \"dog\"\nname = \"   \"\n")
	names := petNames(&c)
	if len(w) != 0 || len(c.Pets) != 2 || names["cat"] != "Mittens" || names["dog"] != "Office Dog" {
		t.Errorf("%+v, %q", c.Pets, w)
	}
}

func TestPetsFullTomlResolvesNames(t *testing.T) {
	c, w := load(t, "[[pets]]\nkind = \"cat\"\nname = \"Luna\"\n\n[[pets]]\nkind = \"dog\"\n")
	names := petNames(&c)
	if len(w) != 0 || len(c.Pets) != 2 || names["cat"] != "Luna" || names["dog"] != "Office Dog" {
		t.Errorf("%+v, %q", c.Pets, w)
	}
	if c.Pets[0].Kind != "cat" || c.Pets[1].Kind != "dog" {
		t.Errorf("the order of the file is kept: %+v", c.Pets)
	}
}

func TestPetsInlineTablesAreRead(t *testing.T) {
	c, w := load(t, "pets = [{kind = \"dog\", name = \"Rex\"}]\n")
	if len(w) != 0 || len(c.Pets) != 1 || c.Pets[0].Name != "Rex" {
		t.Errorf("%+v, %q", c.Pets, w)
	}
}

func TestResolvePetsCollectsUnknownKindWarnings(t *testing.T) {
	c, shown := load(t, "[[pets]]\nkind = \"hamster\"\n[[pets]]\nname = \"Rex\"\n")
	if len(c.Pets) != 0 || len(shown) != 0 {
		t.Errorf("pets = %+v, warnings %q", c.Pets, shown)
	}
	w := c.PetWarnings
	if len(w) != 3 {
		t.Fatalf("one per skipped stanza and the summary: %q", w)
	}
	if w[0] != "missing or unknown pet `kind` \"hamster\" in [[pets]] config — skipping that pet" ||
		w[1] != "missing or unknown pet `kind` \"<missing>\" in [[pets]] config — skipping that pet" ||
		w[2] != "all [[pets]] entries had unknown kinds — no pets will appear" {
		t.Errorf("warnings: %q", w)
	}
}

func TestPetsMissingKindIsNonFatal(t *testing.T) {
	c, w := load(t, "theme = \"dracula\"\n[[pets]]\nname = \"Nobody\"\n[[pets]]\nkind = \"cat\"\n")
	if len(w) != 0 {
		t.Errorf("shown: %q", w)
	}
	wantOneWarning(t, c.PetWarnings, "<missing>")
	if c.Theme.String() != "office/dracula" || len(c.Pets) != 1 || c.Pets[0].Kind != "cat" {
		t.Errorf("%+v", c)
	}
}

func TestPetKindsAreExact(t *testing.T) {
	c, w := load(t, "[[pets]]\nkind = \"Cat\"\n[[pets]]\nkind = \" dog\"\n")
	if len(c.Pets) != 0 || len(w) != 0 || len(c.PetWarnings) != 3 {
		t.Errorf("%+v, %q, %q", c.Pets, w, c.PetWarnings)
	}
}

// What is wrong with the pets, which nothing draws yet, is not among the warnings that are shown and
// logged, where it could push out one that counts past 16: it is kept apart, as it would have been
// shown, for when the pets are drawn.
func TestPetWarningsAreWithheld(t *testing.T) {
	c, w := load(t, "motion = \"brisk\"\n[[pets]]\nkind = \"fish\"\n")
	wantOneWarning(t, w, "unknown motion \"brisk\"")
	if p := c.PetWarnings; len(p) != 2 || !strings.Contains(p[0], "\"fish\"") || !strings.Contains(p[1], "no pets will appear") {
		t.Errorf("withheld: %q", p)
	}
	if c.Motion != config.Auto || len(c.Pets) != 0 {
		t.Errorf("%+v", c)
	}
}

// bidi is the override that reorders a line, built here as the linter flags it written.
var bidi = string(rune(0x202e))

func wantSafe(t *testing.T, w []string) {
	t.Helper()
	for _, line := range w {
		if line != agent.StripUnsafe(line) || strings.ContainsAny(line, "\x1b\a\r\n"+bidi) {
			t.Errorf("warning is not display-safe: %q", line)
		}
	}
}

// hostileDir is a directory whose name has what a terminal would act on, as the owner's
// environment may name one.
func hostileDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "no\x1b[31m"+bidi+"pe")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The decoder's error holds the character that it did not take: here the override itself, raw.
func TestConfigWarningsAreControlCharStripped(t *testing.T) {
	dir := hostileDir(t)
	shown := agent.StripUnsafe(dir)
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("a = \"\\"+bidi+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, w := config.Load(path, layoutNames)
	wantOneWarning(t, w, "malformed config "+shown+"/config.toml — ALL settings reset to defaults (")
	wantSafe(t, w)
}

func TestEveryConfigWarningIsStripped(t *testing.T) {
	for fragment, text := range map[string]string{
		"unknown theme":        "theme = \"no\\u001b]0;PWNED\\u0007\\u202epe\\r\\n\"\n",
		"unknown motion":       "motion = \"no\\u001b]0;PWNED\\u0007\\u202epe\\r\\n\"\n",
		"unknown pet `kind`":   "[[pets]]\nkind = \"no\\u001b]0;PWNED\\u0007\\u202epe\\r\\n\"\n",
		"max-desks = 0":        "max-desks = 0\n",
		"all [[pets]] entries": "[[pets]]\nkind = \"no\\u001b]0;PWNED\\u0007\\u202epe\\r\\n\"\n",
	} {
		c, w := load(t, text)
		w = slices.Concat(w, c.PetWarnings)
		if !slices.ContainsFunc(w, func(l string) bool { return strings.Contains(l, fragment) }) {
			t.Errorf("%s: no such warning in %q", fragment, w)
		}
		wantSafe(t, w)
	}
	// So is the path.
	dir := hostileDir(t)
	shown := agent.StripUnsafe(dir)
	_, w := config.Load(dir, layoutNames)
	wantOneWarning(t, w, "cannot read config "+shown+" (")
	wantSafe(t, w)
}

func TestNoWarningIsMoreThanALine(t *testing.T) {
	_, w := load(t, "a = 1\nb = [\n  2,\n  3\n\n\nc = =\n")
	wantOneWarning(t, w, "malformed")
	if strings.Contains(w[0], "\n") {
		t.Errorf("%q", w[0])
	}
}

// A FIFO has no writer, so a read of it would wait for ever.
func TestAFifoIsAWarningAndIsNotWaitedFor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var w []string
	var c config.Config
	go func() {
		defer close(done)
		c, w = config.Load(path, layoutNames)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Load waits for the FIFO")
	}
	wantOneWarning(t, w, "cannot read config "+path, "not a regular file", "— using defaults")
	wantDefaults(t, &c)
}

func TestAHugeFileIsAWarningAndIsNotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(100 << 20); err != nil { // sparse: it costs no disk
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	c, w := config.Load(path, layoutNames)
	wantOneWarning(t, w, "malformed config "+path, "ALL settings reset", "larger than 16 KiB")
	wantDefaults(t, &c)
}

func TestAFileOf16KiBIsRead(t *testing.T) {
	text := "theme = \"dracula\"\n" + strings.Repeat("#\n", (16<<10-len("theme = \"dracula\"\n"))/2)
	c, w := load(t, text)
	if len(w) != 0 || c.Theme.String() != "office/dracula" {
		t.Errorf("%+v, %q", c, w)
	}
	c, w = load(t, text+"x")
	wantOneWarning(t, w, "larger than 16 KiB")
	wantDefaults(t, &c)
}

// The reference reads through a symlink, as a stow-managed config is one.
func TestASymlinkIsFollowed(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.toml")
	if err := os.WriteFile(target, []byte("theme = \"tokyo-night\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config.toml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if c, w := config.Load(link, layoutNames); c.Theme.String() != "office/tokyo-night" || len(w) != 0 {
		t.Errorf("%+v, %q", c, w)
	}
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "dangling.toml")); err != nil {
		t.Fatal(err)
	}
	if _, w := config.Load(filepath.Join(dir, "dangling.toml"), layoutNames); len(w) != 0 {
		t.Errorf("a dangling link is a missing file: %q", w)
	}
}

func TestTheFileIsNeverWritten(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	config.Load(path, layoutNames)
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("Load made %v (%v)", entries, err)
	}
	text := "theme = \"dracula\"\n# a comment\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	config.Load(path, layoutNames)
	if got, err := os.ReadFile(path); err != nil || string(got) != text {
		t.Errorf("%q, %v", got, err)
	}
}

// As the reference reads the file to a string, which a stream of other bytes cannot be.
func TestAFileThatIsNotUTF8IsUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("theme = \"\xff\xfe\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, w := config.Load(path, layoutNames)
	if len(w) != 1 || w[0] != "cannot read config "+path+" (stream did not contain valid UTF-8) — using defaults" {
		t.Errorf("%q", w)
	}
	wantDefaults(t, &c)
}

// The reference resolves the theme, max-desks, pets, then motion. What is wrong with the pets is
// withheld, in its own order.
func TestWarningsAreInTheReferencesOrder(t *testing.T) {
	c, w := load(t, "motion = \"x\"\nmax-desks = 0\ntheme = \"x\"\n[[pets]]\nkind = \"x\"\n")
	if p := c.PetWarnings; len(p) != 2 || !strings.Contains(p[0], "unknown pet") || !strings.Contains(p[1], "all [[pets]]") {
		t.Errorf("withheld: %q", p)
	}
	want := []string{"unknown theme", "max-desks = 0", "unknown motion"}
	if len(w) != len(want) {
		t.Fatalf("%q", w)
	}
	for i, f := range want {
		if !strings.Contains(w[i], f) {
			t.Errorf("warning %d is %q, want %q", i, w[i], f)
		}
	}
}

// A name is stripped, then trimmed, so what stripping leaves at its edge goes too.
func TestAPetNameIsStrippedThenTrimmed(t *testing.T) {
	c, w := load(t, "[[pets]]\nkind = \"cat\"\nname = \"\\u202e Luna\"\n[[pets]]\nkind = \"dog\"\nname = \"\\u202e \\u202e\"\n")
	names := petNames(&c)
	if len(w) != 0 || names["cat"] != "Luna" || names["dog"] != "Office Dog" {
		t.Errorf("%+v, %q", c.Pets, w)
	}
}

// spent is what loading text allocates and how long it takes, with what it loaded.
type spent struct {
	cfg      config.Config
	warnings []string
	took     time.Duration
	alloc    uint64
}

// The bytes figure assumes the package's tests do not run in parallel: TotalAlloc is process-wide.
func cost(t *testing.T, text string) spent {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	c, w := config.Load(path, layoutNames)
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	return spent{c, w, took, after.TotalAlloc - before.TotalAlloc}
}

func keys(format string, size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

// Each of these is refused or loaded as the rule says, within 16 MiB, and 1 MiB for a
// refusal, and within 5 s. A row has the size its name says.
func TestWhatTheDecoderCannotBearIsRefusedAtOnceAndCostsLittle(t *testing.T) {
	const loads = ""
	chain := func(n int) string { return "a = " + strings.Repeat("{a = ", n) + "1" + strings.Repeat("}", n) }
	for _, tc := range []struct {
		name, text, want string // want is a fragment of the refusal, "" where the file loads
	}{
		{"six closing quotes after a backslash", "a = [\"\"\"\\\\\"\"\"\"\"\",\n" + strings.Repeat("{a=", 5000), "multi-line"},
		{"40 levels", "a = " + strings.Repeat("{a=", 40), "nested deeper"},
		{"21000 levels", "a = " + strings.Repeat("{a=", 21000), "larger than 16 KiB"},
		{
			"2000 literal strings of backslashes, and long keys",
			"x = [" + strings.Repeat(`'\\\\',`, 2000) + "]\n" + strings.Repeat(strings.Repeat("a.", 32)+"a = 1\n", 16),
			"a line of more than 1 KiB",
		},
		{"a bare header of 32 KB", "[" + strings.Repeat("a", 32000) + "]\n", "larger than 16 KiB"},
		{"a header of 2000 bytes", "[" + strings.Repeat("a", 2000) + "]\n", "a line of more than 1 KiB"},
		{"a chain of 32 levels", chain(32), "nested deeper"},
		{"a chain of 8 levels", chain(8), loads},
		{"1800 pet stanzas", strings.Repeat("[[pets]]\n", 1800), "16 warnings"},
		{"4096 lines of one key", strings.Repeat("a=1\n", 4096), "malformed config"},
		{"16 KiB of unique keys", keys("k%d=1\n", 16<<10-40), loads},
		{"16 KiB of unique tables", keys("[t%d]\n", 16<<10-40), loads},
		{"16 keys of 1000 bytes", keys(strings.Repeat("k", 1000)+"%02d = 1\n", 16*1000), loads},
	} {
		got := cost(t, "theme = \"dracula\"\n"+tc.text)
		c, w, took, alloc := got.cfg, got.warnings, got.took, got.alloc
		// A coarse ceiling, about 100 times the old 50 ms: it catches a blow-up that allocates little.
		if took > 5*time.Second || alloc > 16<<20 {
			t.Errorf("%s: %v and %d bytes", tc.name, took, alloc)
		}
		switch tc.want {
		case loads:
			if len(w) != 0 || c.Theme.String() != "office/dracula" {
				t.Errorf("%s: %+v, %q", tc.name, c, w)
			}
		case "16 warnings":
			if len(w) != 0 || len(c.PetWarnings) != 17 || c.Theme.String() != "office/dracula" {
				t.Errorf("%s: %d warnings, %d withheld, theme %q", tc.name, len(w), len(c.PetWarnings), c.Theme)
			}
		default:
			if len(w) != 1 || !strings.Contains(w[0], "malformed config") || !strings.Contains(w[0], tc.want) {
				t.Errorf("%s: %q, want %q", tc.name, w, tc.want)
			}
			wantDefaults(t, &c)
			if alloc > 1<<20 {
				t.Errorf("%s: a refusal took %d bytes", tc.name, alloc)
			}
		}
	}
}

// Each limit is held at its value and one over it, and each branch of the scan has a file that
// goes wrong without it. A want beginning with ! is a refusal that is not by the rule.
func TestEachLimitIsAtItsValue(t *testing.T) {
	comment := func(n int) string { return "#" + strings.Repeat("x", n-1) + "\n" }
	for _, tc := range []struct {
		name, text, want string // want is a fragment of the refusal, "" where the file loads
	}{
		{"16384 bytes", "#" + strings.Repeat("\n", 16383), ""},
		{"16385 bytes", "#" + strings.Repeat("\n", 16384), "larger than 16 KiB"},
		{"a line of 1024", strings.Repeat(comment(1024), 2), ""},
		{"a line of 1025", comment(1025), "a line of more than 1 KiB"},
		{"8 arrays", "a = " + strings.Repeat("[", 8) + strings.Repeat("]", 8), ""},
		{"9 arrays", "a = " + strings.Repeat("[", 9) + strings.Repeat("]", 9), "nested deeper than 8"},
		{"8 inline tables", "a = " + strings.Repeat("{a=", 7) + "{}" + strings.Repeat("}", 7), ""},
		{"9 inline tables", "a = " + strings.Repeat("{a=", 8) + "{}" + strings.Repeat("}", 8), "nested deeper than 8"},
		{"8 of both", "a = [{a = [{a = [{a = [[1]]}]}]}]", ""},
		{"9 of both", "a = [{a = [{a = [{a = [[[1]]]}]}]}]", "nested deeper than 8"},
		{"a header of 8 levels", "[[[[[[[[x]]]]]]]]", "!nested"},
		{"a header of 9 levels", "[[[[[[[[[x]]]]]]]]]", "nested deeper than 8"},
		{"8 parts", "a.b.c.d.e.f.g.h = 1", ""},
		{"9 parts", "a.b.c.d.e.f.g.h.i = 1", "a key of more than 8 parts"},
		{"8 parts, spaced", "a . b . c . d . e . f . g . h = 1", ""},
		{"9 parts, spaced", "a . b . c . d . e . f . g . h . i = 1", "a key of more than 8 parts"},
		{"a header of 8 parts", "[a.b.c.d.e.f.g.h]", ""},
		{"a header of 9 parts", "[a.b.c.d.e.f.g.h.i]", "a key of more than 8 parts"},
		{"a table array of 2 parts", "[[x.y]]", ""},
		{"quoted, literal and dotted", "\"a.b\".'c.d'.e = \"f.g\"\nh = 'i.j'", ""},
		{"triple double quotes", `a = """x"""`, "multi-line"},
		{"triple single quotes", `a = '''x'''`, "multi-line"},
		{"triple quotes in a comment", `# """`, "multi-line"},
		{"two double quotes", "a = \"\" # \"\"\nb = \"\"", ""},
		{"a } lowers the depth", strings.Repeat("a = {}\n", 20), "!nested"},
		{"a ] lowers the depth", strings.Repeat("a = []\n", 20), "!nested"},
		{"a ] below nothing is nothing", "a = 1]\nb = [[[[[[[[[1]]]]]]]]]", "nested deeper than 8"},
		{"dots reset at a comma", "a = [" + strings.Repeat("1.5,", 20) + "1.5]", ""},
		{"dots reset at =", "a.b.c.d.e.f.g.h = 1.5", ""},
		{"dots reset at a newline", "a = [\n" + strings.Repeat("1.1\n", 20) + "]", "!parts"},
		{"dots reset at a [", "a = 1.1.1.1[1.1.1.1[1.1.1.1[x", "!parts"},
		{"dots reset at a ]", "a = 1.1.1.1]1.1.1.1]1.1.1.1]x", "!parts"},
		{"dots reset at a }", "a = 1.1.1.1}1.1.1.1}1.1.1.1}x", "!parts"},
		{"dots reset at a {", "a = 1.1.1.1{1.1.1.1{1.1.1.1{x", "!parts"},
		{"a backslash in a basic string", `s = "a\"[[[[[[[[[[[[b"`, ""},
		{"a backslash and a backslash", `s = "a\\" # [[[[[[[[[[[[`, ""},
		{"a backslash and a backslash, then more", `s = ["a\\", [[[[[[[[[[[[1]]]]]]]]]]]]]`, "nested deeper than 8"},
		{"no escape in a literal string", `a = ['C:\', '[[[[[[[[[[[[']`, ""},
		{"a # in a string is no comment", `t = ["#", [[[[[[[[[[1]]]]]]]]]]]`, "nested deeper than 8"},
		{"a comment hides what is in it", "a = 1 # " + strings.Repeat("[", 20) + strings.Repeat(".", 20), ""},
		{"brackets in a string", "a = \"" + strings.Repeat("[{", 20) + "\"", ""},
		{"dots in a string", "a = \"" + strings.Repeat(".", 20) + "\"", ""},
		{"an open string hides the line", "a = \"" + strings.Repeat("[", 20), "!nested"},
		{"CRLF", "theme = \"dracula\"\r\nmax-desks = 3\r\n", ""},
		{"a byte order mark", "\ufefftheme = \"dracula\"\n", ""},
		{"a # in a string", "theme = \"dracula#\" # x\n", "unknown theme"},
	} {
		_, w := load(t, tc.text)
		got := strings.Join(w, "\n")
		switch {
		case tc.want == "" && got != "":
			t.Errorf("%s: refused: %q", tc.name, got)
		case strings.HasPrefix(tc.want, "!") && (got == "" || strings.Contains(got, tc.want[1:])):
			t.Errorf("%s: %q, want a refusal that is not %q", tc.name, got, tc.want[1:])
		case tc.want != "" && !strings.HasPrefix(tc.want, "!") && !strings.Contains(got, tc.want):
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Of the pets', which are withheld, as of what is shown.
func TestAtMost16WarningsAreShownThenOneLineSaysHowManyMore(t *testing.T) {
	// n unknown kinds are n warnings and the summary.
	stanzas := func(n int) string { return strings.Repeat("[[pets]]\nkind = \"x\"\n", n) }
	withheld := func(t *testing.T, text string) []string {
		t.Helper()
		c, shown := load(t, text)
		if len(shown) != 0 {
			t.Errorf("shown: %q", shown)
		}
		return c.PetWarnings
	}
	w := withheld(t, stanzas(15))
	if len(w) != 16 || strings.Contains(w[15], "more") {
		t.Errorf("16 warnings: %d, last %q", len(w), w[len(w)-1])
	}
	w = withheld(t, stanzas(16))
	if len(w) != 17 || w[16] != "… and 1 more" || strings.Contains(w[15], "more") {
		t.Errorf("17 warnings: %d, last %q", len(w), w[len(w)-1])
	}
	w = withheld(t, stanzas(100))
	if len(w) != 17 || w[16] != "… and 85 more" || !strings.Contains(w[0], "unknown pet") {
		t.Errorf("101 warnings: %d, last %q", len(w), w[len(w)-1])
	}
}

func TestTheConfigChoosesALayout(t *testing.T) {
	c, w := load(t, "layout = \"open-floor\"\n")
	if c.Layout != "open-floor" || len(w) != 0 {
		t.Errorf("layout %q, warnings %q", c.Layout, w)
	}
	for _, text := range []string{"layout = \"nope\"\n", "layout = \"\"\n"} {
		c, w = load(t, text)
		if c.Layout != "" {
			t.Errorf("%q: layout %q, want none", text, c.Layout)
		}
		wantOneWarning(t, w, "open-floor", "default")
	}
	_, w = load(t, "layout = \"\"\n")
	wantOneWarning(t, w, `layout ""`)
	_, w = load(t, "layout = \"nope\"\n")
	wantOneWarning(t, w, `"nope"`)
	if c, w = load(t, ""); c.Layout != "" || len(w) != 0 {
		t.Errorf("no key: layout %q, warnings %q", c.Layout, w)
	}
}

// A layout that is no string is a malformed file, as a theme that is none is: every setting resets.
func TestALayoutThatIsNoStringResetsTheConfig(t *testing.T) {
	c, w := load(t, "theme = \"tokyo-night\"\nmax-desks = 5\nlayout = 3\n")
	if c.Layout != "" || c.MaxDesks != 0 || c.Theme.String() == "office/tokyo-night" {
		t.Errorf("config %+v, want the defaults", c)
	}
	wantOneWarning(t, w, "ALL settings reset", "layout must be a string")
}
