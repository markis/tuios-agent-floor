package logfile

import (
	"errors"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// env is an environment of the test's own.
func env(kv ...string) func(string) string {
	return func(name string) string {
		for i := 0; i+1 < len(kv); i += 2 {
			if kv[i] == name {
				return kv[i+1]
			}
		}
		return ""
	}
}

func TestTheLogIsInTheStateDirectory(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		env  func(string) string
		want string
	}{
		{"an absolute XDG_STATE_HOME", env("XDG_STATE_HOME", "/x/state", "HOME", "/home/u"), "/x/state/tuios-agent-floor"},
		{"none", env("HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor"},
		{"an empty one", env("XDG_STATE_HOME", "", "HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor"},
		{"a blank one", env("XDG_STATE_HOME", " \t", "HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor"},
		{"a relative one", env("XDG_STATE_HOME", "state", "HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor"},
		{"one under a tilde", env("XDG_STATE_HOME", "~/state", "HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor"},
		{"no home either", env(), ""},
		{"a relative home", env("HOME", "u"), ""},
		{"an XDG_STATE_HOME and no home", env("XDG_STATE_HOME", "/x"), "/x/tuios-agent-floor"},
	} {
		dir, ok := Dir(c.env)
		if dir != c.want || ok != (c.want != "") {
			t.Errorf("%s: the directory is %q, %v", c.name, dir, ok)
		}
		path, ok := Path(c.env)
		want := ""
		if c.want != "" {
			want = c.want + "/tuios-agent-floor.log"
		}
		if path != want || ok != (want != "") {
			t.Errorf("%s: the log is %q, %v", c.name, path, ok)
		}
	}
}

// logAt is a log file's path in a state directory that is not there yet.
func logAt(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "state", "tuios-agent-floor", "tuios-agent-floor.log")
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func modeOf(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode()
}

func absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err == nil {
		t.Errorf("%s is there", path)
	}
}

func TestWarnAndAboveAreLogged(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	logger := slog.New(Handler(path))
	logger.Debug("one")
	logger.Info("two")
	absent(t, path)
	logger.Warn("three", "kind", "k")
	logger.Error("four", "source", "s")
	lines := strings.Split(strings.TrimSuffix(read(t, path), "\n"), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "three") || !strings.Contains(lines[0], "kind=k") ||
		!strings.Contains(lines[1], "four") || !strings.Contains(lines[1], "source=s") {
		t.Errorf("%q", lines)
	}
	if logger.Enabled(t.Context(), slog.LevelInfo) || !logger.Enabled(t.Context(), slog.LevelWarn) {
		t.Error("the handler takes info, or no warning")
	}
}

func TestAttributesAndGroupsReachTheLog(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	slog.New(Handler(path)).With("a", 1).WithGroup("g").Warn("m", "b", 2)
	if got := read(t, path); !strings.Contains(got, "a=1") || !strings.Contains(got, "g.b=2") {
		t.Errorf("%q", got)
	}
}

// Not parallel: the umask is the process's.
func TestTheLogIsItsOwnersAlone(t *testing.T) {
	defer unix.Umask(unix.Umask(0))
	path := logAt(t)
	slog.New(Handler(path)).Warn("m")
	for at, want := range map[string]fs.FileMode{
		path: 0o600, filepath.Dir(path): fs.ModeDir | 0o700, filepath.Dir(filepath.Dir(path)): fs.ModeDir | 0o700,
	} {
		if got := modeOf(t, at); got != want {
			t.Errorf("%s is %v, want %v", at, got, want)
		}
	}
}

// One left readable by another program is tightened, and a directory that is there
// already keeps its mode: it is not this package's to change.
func TestALogLeftReadableIsTightened(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	put(t, path, "before\n")
	for at, mode := range map[string]fs.FileMode{path: 0o644, filepath.Dir(path): 0o755} {
		if err := os.Chmod(at, mode); err != nil {
			t.Fatal(err)
		}
	}
	slog.New(Handler(path)).Warn("after")
	if got := modeOf(t, path); got != 0o600 {
		t.Errorf("the log is %v", got)
	}
	if got := modeOf(t, filepath.Dir(path)); got != fs.ModeDir|0o755 {
		t.Errorf("its directory is %v", got)
	}
}

func TestTheLogIsAppendedTo(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	put(t, path, "before\n")
	slog.New(Handler(path)).Warn("one")
	slog.New(Handler(path)).Warn("two")
	got := strings.Split(read(t, path), "\n")
	if len(got) != 4 || got[0] != "before" || !strings.Contains(got[1], "one") || !strings.Contains(got[2], "two") {
		t.Errorf("%q", got)
	}
}

func TestALogThatIsTakenAwayIsMadeAnew(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	logger := slog.New(Handler(path))
	logger.Warn("one")
	if err := os.RemoveAll(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	logger.Warn("two")
	if got := read(t, path); !strings.Contains(got, "two") || strings.Contains(got, "one") {
		t.Errorf("%q", got)
	}
}

// Two handlers of one file, as two programs have, and many goroutines.
func TestLinesAreWhole(t *testing.T) {
	t.Parallel()
	const writers, each = 8, 100
	path := logAt(t)
	handlers := []slog.Handler{Handler(path), Handler(path)}
	var writing sync.WaitGroup
	for w := range writers {
		writing.Go(func() {
			logger := slog.New(handlers[w%len(handlers)])
			for i := range each {
				logger.Warn("m", "n", w*each+i)
			}
		})
	}
	writing.Wait()
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSuffix(read(t, path), "\n"), "\n") {
		if !strings.HasPrefix(line, "time=") || strings.Count(line, "time=") != 1 {
			t.Fatalf("%q", line)
		}
		_, n, _ := strings.Cut(line, " n=")
		seen[n] = true
	}
	if len(seen) != writers*each {
		t.Errorf("%d of %d lines", len(seen), writers*each)
	}
}

// ---- what is in the way ----

func TestNoSymlinkIsFollowed(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	victim := filepath.Join(t.TempDir(), "victim")
	put(t, victim, "PRECIOUS")
	put(t, filepath.Join(filepath.Dir(path), "other"), "")
	if err := os.Symlink(victim, path); err != nil {
		t.Fatal(err)
	}
	slog.New(Handler(path)).Warn("m")
	if got := read(t, victim); got != "PRECIOUS" {
		t.Errorf("the link was followed: %q", got)
	}
	if modeOf(t, path)&fs.ModeSymlink == 0 {
		t.Error("the link was replaced")
	}
}

// A log that has another name is a file of somebody's: neither its mode nor its bytes are
// touched, and it is not moved aside. The record is dropped, and the log comes back once it
// is the only name.
func TestALogWithAnotherNameIsLeftAlone(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"short": "PRECIOUS", "as long as a log gets": strings.Repeat("P", 1<<20)} {
		path := logAt(t)
		put(t, filepath.Join(filepath.Dir(path), "other"), "")
		victim := filepath.Join(filepath.Dir(filepath.Dir(path)), "victim")
		put(t, victim, text)
		if err := errors.Join(os.Chmod(victim, 0o755), os.Link(victim, path)); err != nil {
			t.Fatal(err)
		}
		logger := slog.New(Handler(path))
		logger.Error("m")
		if got := read(t, victim); got != text {
			t.Errorf("%s: %d bytes, was %d", name, len(got), len(text))
		}
		if got := modeOf(t, victim); got != 0o755 {
			t.Errorf("%s: it is %v", name, got)
		}
		absent(t, path+".1")

		if err := os.Remove(victim); err != nil {
			t.Fatal(err)
		}
		logger.Error("again")
		if got := read(t, path); !strings.Contains(got, "again") || modeOf(t, path) != 0o600 {
			t.Errorf("%s: %v, and the last record is not there", name, modeOf(t, path))
		}
	}
}

func TestWhatIsNoFileIsLeftAlone(t *testing.T) {
	t.Parallel()
	fifo := logAt(t)
	put(t, filepath.Join(filepath.Dir(fifo), "other"), "")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	// Somebody reads it, so that opening it does not fail.
	reader, err := os.OpenFile(fifo, os.O_RDONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	slog.New(Handler(fifo)).Warn("m")
	if n, err := reader.Read(make([]byte, 64)); n != 0 {
		t.Errorf("%d bytes were written to it, %v", n, err)
	}

	// Nobody reads this one, and nobody waits for that.
	unread := logAt(t)
	put(t, filepath.Join(filepath.Dir(unread), "other"), "")
	if err := unix.Mkfifo(unread, 0o600); err != nil {
		t.Fatal(err)
	}
	logged := make(chan struct{})
	go func() {
		defer close(logged)
		slog.New(Handler(unread)).Warn("m")
	}()
	select {
	case <-logged:
	case <-time.After(30 * time.Second):
		t.Fatal("a FIFO is waited for")
	}

	slog.New(Handler("/dev/null")).Warn("m")
	dir := t.TempDir()
	slog.New(Handler(dir)).Warn("m")
}

// onTerminal is what is written to the process's own two descriptors while f runs.
func onTerminal(t *testing.T, f func()) string {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "terminal")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	restore := []func(){redirected(t, 1, out), redirected(t, 2, out)}
	f()
	for _, r := range restore {
		r()
	}
	return read(t, out.Name())
}

// redirected has a descriptor write to out, until the function it returns is called.
func redirected(t *testing.T, fd int, out *os.File) func() {
	t.Helper()
	saved, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Dup3(int(out.Fd()), fd, 0); err != nil {
		t.Fatal(err)
	}
	return func() {
		unix.Dup3(saved, fd, 0)
		unix.Close(saved)
	}
}

// Not parallel: it takes the process's own descriptors.
func TestWhatCannotBeLoggedIsDroppedSilently(t *testing.T) {
	blocked := t.TempDir()
	put(t, filepath.Join(blocked, "file"), "")
	sealed := t.TempDir()
	if err := os.Chmod(sealed, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(sealed, 0o700)
	for name, path := range map[string]string{
		"no path":                          "",
		"a directory that is a file":       filepath.Join(blocked, "file", "tuios-agent-floor.log"),
		"a directory that cannot be made":  filepath.Join(sealed, "state", "tuios-agent-floor.log"),
		"a file that cannot be made":       filepath.Join(sealed, "tuios-agent-floor.log"),
		"a directory where the file is to": blocked,
	} {
		shown := onTerminal(t, func() {
			logger := slog.New(Handler(path))
			for range 3 {
				logger.Error("m")
			}
		})
		if shown != "" {
			t.Errorf("%s: %q", name, shown)
		}
	}
}

// What was in the way may go.
func TestTheLogComesBack(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(Handler(path))
	logger.Warn("one")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	logger.Warn("two")
	if got := read(t, path); !strings.Contains(got, "two") {
		t.Errorf("%q", got)
	}
}

// fullLog names the log of a child of these tests that may write no more than its length.
const fullLog = "LOGFILE_TEST_FULL"

// The limit that has a write fail is a process's own, and what it writes of this one is
// the testing package's too: so it is a child's. Not parallel: a child that is being started
// holds the locks of other tests.
func TestAWriteThatFailsIsDroppedSilently(t *testing.T) {
	if path := os.Getenv(fullLog); path != "" {
		logsToTheFull(path)
	}
	path := logAt(t)
	put(t, path, strings.Repeat("x", 100))
	cmd := exec.Command(os.Args[0], "-test.run=^TestAWriteThatFailsIsDroppedSilently$")
	cmd.Env = []string{fullLog + "=" + path}
	if shown, err := cmd.CombinedOutput(); err != nil || len(shown) != 0 {
		t.Errorf("%v: %q was shown", err, shown)
	}
	if got := read(t, path); len(got) != 100 {
		t.Errorf("the log has %d bytes", len(got))
	}
	slog.New(Handler(path)).Error("m")
	if got := read(t, path); len(got) <= 100 {
		t.Error("the log never came back")
	}
}

// logsToTheFull logs to a file that may grow no further, and exits.
func logsToTheFull(path string) {
	signal.Ignore(syscall.SIGXFSZ)
	err := unix.Setrlimit(unix.RLIMIT_FSIZE, &unix.Rlimit{Cur: 100, Max: 100})
	if err != nil {
		os.Exit(3)
	}
	logger := slog.New(Handler(path))
	for range 3 {
		logger.Error("m")
	}
	os.Exit(0)
}

// The log package writes to slog's default once that is set, at info: nothing of it
// may reach the terminal. Not parallel: the default is the process's.
func TestTheDefaultOfSlogLeavesTheTerminalAlone(t *testing.T) {
	was, flags, out := slog.Default(), log.Flags(), log.Writer()
	defer func() {
		slog.SetDefault(was)
		log.SetFlags(flags)
		log.SetOutput(out)
	}()
	path := logAt(t)
	shown := onTerminal(t, func() {
		slog.SetDefault(slog.New(Handler(path)))
		log.Print("one")
		slog.Info("two")
		slog.Warn("three")
	})
	if got := read(t, path); shown != "" || !strings.Contains(got, "three") || strings.Contains(got, "one") {
		t.Errorf("%q was shown, and logged %q", shown, got)
	}
}

// A directory that can be written is made where it is not there, the owner's alone, and is left as it
// was found but for that. One that cannot be made, or written, is an error that says which.
func TestWritableTriesTheDirectoryAndLeavesNothing(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state", "tuios-agent-floor")
	if err := Writable(dir); err != nil {
		t.Fatal(err)
	}
	if mode := modeOf(t, dir); mode != fs.ModeDir|0o700 {
		t.Errorf("it is %v", mode)
	}
	if err := Writable(dir); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("left %v, %v", entries, err)
	}

	sealed := filepath.Join(t.TempDir(), "sealed")
	if err := os.Mkdir(sealed, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(sealed, 0o700) })
	notes := filepath.Join(t.TempDir(), "notes")
	if err := os.WriteFile(notes, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for path, says := range map[string]string{
		sealed:                         "writing a file there: ",
		filepath.Join(sealed, "inner"): "making it: ",
		filepath.Join(notes, "inner"):  "making it: ",
	} {
		err := Writable(path)
		if err == nil || !strings.HasPrefix(err.Error(), says) || !errors.Is(err, fs.ErrPermission) && !errors.Is(err, syscall.ENOTDIR) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if entries, err := os.ReadDir(sealed); err != nil || len(entries) != 0 {
		t.Errorf("left %v, %v", entries, err)
	}
}
