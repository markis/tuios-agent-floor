package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestTheCrashFileIsInTheStateDirectory(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		env  func(string) string
		want string
	}{
		{"an absolute XDG_STATE_HOME", env("XDG_STATE_HOME", "/x/state", "HOME", "/home/u"), "/x/state/tuios-agent-floor/crash.log"},
		{"none", env("HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor/crash.log"},
		{"a relative one", env("XDG_STATE_HOME", "state", "HOME", "/home/u"), "/home/u/.local/state/tuios-agent-floor/crash.log"},
		{"a relative one, and an empty home", env("XDG_STATE_HOME", "state", "HOME", ""), ""},
		{"a relative home", env("HOME", "u"), ""},
		{"nowhere to write", env(), ""},
	} {
		if path, ok := CrashPath(c.env); path != c.want || ok != (c.want != "") {
			t.Errorf("%s: %q, %v", c.name, path, ok)
		}
	}
}

// crashAt is a crash file's path in a state directory that is not there yet.
func crashAt(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "state", "tuios-agent-floor", "crash.log")
}

func crashes(t *testing.T, path, report string) {
	t.Helper()
	if err := AppendCrash(path, report); err != nil {
		t.Fatal(err)
	}
}

// Each report is added below the earlier ones, headed by when it was.
func TestAReportIsAppendedUnderItsTime(t *testing.T) {
	t.Parallel()
	path := crashAt(t)
	before := time.Now().Truncate(time.Second)
	crashes(t, path, "first\n\tframe\n")
	crashes(t, path, "second")
	after := time.Now()
	blocks := strings.Split(read(t, path), "\n\n")
	if len(blocks) != 3 || blocks[2] != "" {
		t.Fatalf("%q", blocks)
	}
	for i, want := range []string{"first\n\tframe", "second"} {
		head, report, _ := strings.Cut(blocks[i], "\n")
		at, err := time.Parse(time.RFC3339, head)
		if err != nil || at.Before(before) || at.After(after) || report != want {
			t.Errorf("%q, %v, want %q", blocks[i], err, want)
		}
	}
}

// Not parallel: the umask is the process's.
func TestTheCrashFileIsItsOwnersAlone(t *testing.T) {
	defer unix.Umask(unix.Umask(0))
	path := crashAt(t)
	crashes(t, path, "one")
	for at, want := range map[string]fs.FileMode{
		path: 0o600, filepath.Dir(path): fs.ModeDir | 0o700, filepath.Dir(filepath.Dir(path)): fs.ModeDir | 0o700,
	} {
		if got := modeOf(t, at); got != want {
			t.Errorf("%s is %v, want %v", at, got, want)
		}
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	crashes(t, path, "two")
	if got := modeOf(t, path); got != 0o600 {
		t.Errorf("one left readable is %v", got)
	}
}

// saysReport reports whether an error says that it is the crash report's, and not the log's.
func saysReport(err error) bool {
	return strings.Contains(err.Error(), "the crash report") && !strings.Contains(err.Error(), "the log")
}

func TestACrashFollowsNoSymlink(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"to a file": "PRECIOUS", "to nothing": ""} {
		path := crashAt(t)
		victim := filepath.Join(t.TempDir(), "victim")
		if text != "" {
			put(t, victim, text)
		}
		put(t, filepath.Join(filepath.Dir(path), "other"), "")
		if err := os.Symlink(victim, path); err != nil {
			t.Fatal(err)
		}
		if err := AppendCrash(path, "report"); err == nil || !saysReport(err) {
			t.Errorf("%s: %v", name, err)
		}
		if err := CrashOutput(path); err == nil || !saysReport(err) {
			t.Errorf("%s: the runtime may write to it: %v", name, err)
		}
		if text == "" {
			absent(t, victim)
		} else if got := read(t, victim); got != text {
			t.Errorf("%s: the link was followed: %q", name, got)
		}
		if modeOf(t, path)&fs.ModeSymlink == 0 {
			t.Errorf("%s: the link was replaced", name)
		}
	}
}

// Whatever its length: one that is full is not cut either.
func TestACrashFileWithAnotherNameIsLeftAlone(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"short": "PRECIOUS", "full": strings.Repeat("P\n", 1<<19)} {
		path := crashAt(t)
		put(t, filepath.Join(filepath.Dir(path), "other"), "")
		victim := filepath.Join(filepath.Dir(filepath.Dir(path)), "victim")
		put(t, victim, text)
		if err := errors.Join(os.Chmod(victim, 0o755), os.Link(victim, path)); err != nil {
			t.Fatal(err)
		}
		if err := AppendCrash(path, "report"); !errors.Is(err, errLinked) || !saysReport(err) {
			t.Errorf("%s: %v", name, err)
		}
		if err := CrashOutput(path); !errors.Is(err, errLinked) {
			t.Errorf("%s: the runtime may write to it: %v", name, err)
		}
		if got := read(t, victim); got != text || modeOf(t, victim) != 0o755 {
			t.Errorf("%s: %d bytes, was %d; %v", name, len(got), len(text), modeOf(t, victim))
		}
	}
}

func TestACrashIsWrittenToNothingButAFile(t *testing.T) {
	t.Parallel()
	fifo := crashAt(t)
	put(t, filepath.Join(filepath.Dir(fifo), "other"), "")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	blocked := t.TempDir()
	put(t, filepath.Join(blocked, "file"), "")
	for name, path := range map[string]string{
		"a FIFO that nobody reads": fifo, "a device": "/dev/null", "a directory": blocked,
		"a file's directory that is a file": filepath.Join(blocked, "file", "crash.log"),
	} {
		refused := make(chan error, 1)
		go func() { refused <- AppendCrash(path, "report") }()
		select {
		case err := <-refused:
			if err == nil || !saysReport(err) {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: it is waited for", name)
		}
	}
}

// Nor is it any other file's, what fails once it is open.
func TestWhatFailsOfACrashSaysThatItIsItsReport(t *testing.T) {
	t.Parallel()
	err := withCrashFile(crashAt(t), 1, func(*os.File) error { return errFull })
	if !errors.Is(err, errFull) || !saysReport(err) {
		t.Errorf("%v", err)
	}
}

// With nowhere to write, as Dir says by the empty path, nothing is.
func TestTheEmptyPathTakesNoCrash(t *testing.T) {
	t.Parallel()
	if err := errors.Join(AppendCrash("", "report"), CrashOutput("")); err != nil {
		t.Error(err)
	}
}

// ---- how long it gets ----

const mebibyte = 1 << 20

// earlier fills a crash file with n bytes of numbered lines.
func earlier(t *testing.T, path string, n int) {
	t.Helper()
	var b strings.Builder
	for i := 0; b.Len()+16 <= n; i++ {
		fmt.Fprintf(&b, "earlier %07d\n", i)
	}
	b.WriteString(strings.Repeat("e", n-b.Len()))
	put(t, path, b.String())
}

// Where a report has no room, the older half goes, a line's beginning with its end, and the
// file is the same one.
func TestTheOlderHalfGoesWhereAReportHasNoRoom(t *testing.T) {
	t.Parallel()
	path := crashAt(t)
	earlier(t, path, mebibyte)
	last := read(t, path)[mebibyte-64:]
	was, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	crashes(t, path, "the newest")
	got := read(t, path)
	if len(got) > mebibyte/2+100 || len(got) < mebibyte/2-100 {
		t.Errorf("%d bytes are left", len(got))
	}
	if !strings.HasPrefix(got, "earlier 00") || strings.Contains(got, "earlier 0000000\n") || !strings.Contains(got, last) {
		t.Errorf("what is left starts with %q", got[:40])
	}
	if !strings.HasSuffix(got, "\nthe newest\n\n") {
		t.Errorf("it ends with %q", got[len(got)-40:])
	}
	now, err := os.Stat(path)
	if err != nil || !os.SameFile(was, now) || now.Mode() != 0o600 {
		t.Errorf("it is another file, or %v: %v", now, err)
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
		t.Errorf("%v, %v", entries, err)
	}
}

// One that just fits is added to all that is there.
func TestAReportThatFitsTakesNothingAway(t *testing.T) {
	t.Parallel()
	path := crashAt(t)
	crashes(t, path, "report")
	one := len(read(t, path))
	earlier(t, path, mebibyte-one)
	crashes(t, path, "report")
	if n := len(read(t, path)); n != mebibyte {
		t.Errorf("%d bytes, want %d", n, mebibyte)
	}
}

// However long a file grew by other hands, and however long a report is, what is kept is bounded,
// and the newest report is in it: from its start, where it is cut.
func TestWhatIsKeptIsBoundedAndHasTheNewest(t *testing.T) {
	t.Parallel()
	path := crashAt(t)
	earlier(t, path, 3*mebibyte)
	for i, n := range []int{10, mebibyte / 4, mebibyte / 2, 2 * mebibyte, mebibyte - 60, 10, mebibyte / 2} {
		head := fmt.Sprintf("report %d:", i)
		crashes(t, path, head+strings.Repeat("r", n))
		got := read(t, path)
		if len(got) > mebibyte {
			t.Errorf("report %d, of %d bytes: %d are kept", i, n, len(got))
		}
		at := strings.LastIndex(got, "report ")
		if at < 0 || !strings.HasPrefix(got[at:], head) || len(got)-at < min(n, mebibyte/2-100) || !strings.HasSuffix(got, "\n\n") {
			t.Errorf("report %d, of %d bytes, is at %d of %d", i, n, at, len(got))
		}
	}
}

// Of programs that crash at once none loses another's report, at a file that each finds full.
func TestReportsAtOnceAreAllKept(t *testing.T) {
	t.Parallel()
	const writers, rounds = 8, 12
	for round := range rounds {
		path := crashAt(t)
		earlier(t, path, mebibyte-10)
		var writing sync.WaitGroup
		at := make(chan struct{})
		for w := range writers {
			writing.Go(func() {
				<-at
				if err := AppendCrash(path, fmt.Sprintf("report %d.", w)); err != nil {
					t.Error(err)
				}
			})
		}
		close(at)
		writing.Wait()
		got := read(t, path)
		for w := range writers {
			if strings.Count(got, fmt.Sprintf("report %d.\n\n", w)) != 1 {
				t.Fatalf("round %d: report %d is not there, or twice", round, w)
			}
		}
		if len(got) > mebibyte {
			t.Errorf("%d bytes", len(got))
		}
	}
}

// One that another program is at, for good, takes the report all the same.
func TestAReportIsKeptWhereAnotherProgramHoldsTheFile(t *testing.T) {
	t.Parallel()
	path := crashAt(t)
	earlier(t, path, mebibyte)
	other, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := unix.Flock(int(other.Fd()), unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	crashes(t, path, "meanwhile")
	if got := read(t, path); !strings.HasSuffix(got, "\nmeanwhile\n\n") {
		t.Errorf("%q", got[len(got)-40:])
	}
}

// ---- the runtime's own ----

// asCrash says that this process is a child of these tests that crashes.
const asCrash = "LOGFILE_TEST_CRASH"

// A panic that nobody recovers ends the process, and its trace is in the file, as it is on stderr.
// Not parallel: a child that is being started holds the locks of other tests.
func TestTheRuntimeLeavesItsTraceInTheCrashFile(t *testing.T) {
	if os.Getenv(asCrash) != "" {
		crashUnrecovered()
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "state", "tuios-agent-floor", "crash.log")
	earlier(t, path, mebibyte-1000)
	cmd := exec.Command(os.Args[0], "-test.run=^TestTheRuntimeLeavesItsTraceInTheCrashFile$")
	cmd.Env = []string{
		asCrash + "=1", "HOME=" + dir, "XDG_STATE_HOME=" + filepath.Join(dir, "state"), "XDG_RUNTIME_DIR=" + dir, "TMPDIR=" + dir,
	}
	shown, err := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Fatalf("%v: %s", err, shown)
	}
	got := read(t, path)
	if !strings.Contains(string(shown), "crashUnrecovered") || !strings.Contains(got, "crashUnrecovered") ||
		!strings.Contains(got, "goroutine ") {
		t.Errorf("no trace: %q", got[len(got)-200:])
	}
	if len(got) > mebibyte || !strings.Contains(got, "\nits own report\n") {
		t.Errorf("%d bytes, or without the report before it", len(got))
	}
	if modeOf(t, path) != 0o600 {
		t.Errorf("it is %v", modeOf(t, path))
	}
}

func crashUnrecovered() {
	path, _ := CrashPath(os.Getenv)
	if err := CrashOutput(path); err != nil {
		os.Exit(3)
	}
	// It is nobody's to hold from then on.
	began := time.Now()
	if err := AppendCrash(path, "its own report"); err != nil || time.Since(began) > lockTries*lockPause/2 {
		os.Exit(4)
	}
	go func() { panic("unrecovered") }()
	select {}
}

// Not parallel: the crash output is the process's.
func TestTheCrashFileIsThereOnceTheRuntimeMayWriteToIt(t *testing.T) {
	defer debug.SetCrashOutput(nil, debug.CrashOptions{})
	path := crashAt(t)
	if err := CrashOutput(path); err != nil {
		t.Fatal(err)
	}
	if modeOf(t, path) != 0o600 || modeOf(t, filepath.Dir(path)) != fs.ModeDir|0o700 || read(t, path) != "" {
		t.Errorf("%v in %v: %q", modeOf(t, path), modeOf(t, filepath.Dir(path)), read(t, path))
	}
}
