package logfile

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/unix"
)

// How long a log gets.

func TestALogIsRotatedOnceAtAMebibyte(t *testing.T) {
	t.Parallel()
	const limit = 1 << 20
	path := logAt(t)
	logger := slog.New(Handler(path))
	line := strings.Repeat("y", 1000)
	logger.Warn(line)
	per := int64(len(read(t, path)))
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	fits := limit / per

	for range fits {
		logger.Warn(line)
	}
	absent(t, path+".1")
	if n := int64(len(read(t, path))); n != fits*per {
		t.Fatalf("premise: %d bytes, want %d", n, fits*per)
	}
	logger.Warn("the first past it " + line)
	if n := int64(len(read(t, path+".1"))); n != fits*per {
		t.Errorf("%d bytes were kept, want %d", n, fits*per)
	}
	if got := read(t, path); strings.Count(got, "\n") != 1 || !strings.Contains(got, "the first past it") {
		t.Errorf("the new log holds %d lines", strings.Count(got, "\n"))
	}

	for range fits {
		logger.Warn(line)
	}
	if got := read(t, path+".1"); !strings.Contains(got, "the first past it") {
		t.Error("the second rotation did not replace the first's")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 2 {
		t.Errorf("%v, %v", entries, err)
	}
	for _, at := range []string{path, path + ".1"} {
		if info, err := os.Stat(at); err != nil || info.Size() > limit || info.Mode() != 0o600 {
			t.Errorf("%s: %v, %v", at, info, err)
		}
	}
}

// A record that exactly fills the log is no reason to rotate it.
func TestALogMayBeAMebibyte(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	logger := slog.New(Handler(path))
	logger.Warn("m")
	one := len(read(t, path))
	put(t, path, strings.Repeat("z", 1<<20-one))
	logger.Warn("m")
	absent(t, path+".1")
	logger.Warn("m")
	if n := len(read(t, path+".1")); n != 1<<20 {
		t.Errorf("%d bytes were kept", n)
	}
}

// One longer than the whole log is logged still.
func TestALongRecordIsLoggedWhole(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	logger := slog.New(Handler(path))
	long := strings.Repeat("w", 2<<20)
	logger.Warn(long)
	if !strings.Contains(read(t, path), long) {
		t.Error("it was cut")
	}
	absent(t, path+".1")
	logger.Warn("m")
	if !strings.Contains(read(t, path+".1"), long) || len(read(t, path)) > 1000 {
		t.Error("it was not rotated away")
	}
}

func TestARotationFollowsNoSymlink(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	victim := filepath.Join(t.TempDir(), "victim")
	put(t, victim, "PRECIOUS")
	put(t, path, strings.Repeat("z", 1<<20))
	if err := os.Symlink(victim, path+".1"); err != nil {
		t.Fatal(err)
	}
	slog.New(Handler(path)).Warn("m")
	if got := read(t, victim); got != "PRECIOUS" {
		t.Errorf("%q", got)
	}
	if mode := modeOf(t, path+".1"); !mode.IsRegular() || len(read(t, path)) > 1000 {
		t.Errorf("the log was not rotated: %v", mode)
	}
}

// A log that cannot be rotated takes no more: it must not grow for good.
func TestALogThatCannotBeRotatedGrowsNoFurther(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	put(t, path, strings.Repeat("z", 1<<20))
	put(t, filepath.Join(path+".1", "in the way"), "")
	logger := slog.New(Handler(path))
	for range 10 {
		logger.Warn("m")
	}
	if n := len(read(t, path)); n != 1<<20 {
		t.Errorf("it has %d bytes", n)
	}
}

// A log that another program is just moving aside is left to it, and takes what comes
// meanwhile, though not for good.
func TestALogThatAnotherProgramMovesIsLeftToIt(t *testing.T) {
	t.Parallel()
	path := logAt(t)
	put(t, path, strings.Repeat("z", 1<<20))
	other, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := unix.Flock(int(other.Fd()), unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(Handler(path))
	logger.Warn("meanwhile")
	absent(t, path+".1")
	if got := read(t, path); !strings.HasSuffix(got, "msg=meanwhile\n") {
		t.Errorf("%q", got[1<<20:])
	}
	put(t, path, strings.Repeat("z", 2<<20))
	logger.Warn("for good")
	if n := len(read(t, path)); n != 2<<20 {
		t.Errorf("it has %d bytes", n)
	}
	if err := unix.Flock(int(other.Fd()), unix.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	logger.Warn("after")
	if got := read(t, path); !strings.HasSuffix(got, "msg=after\n") || len(got) > 1000 {
		t.Errorf("%d bytes", len(got))
	}
}

// Two programs at the limit at once: neither rotates the other's fresh log away.
func TestARotationLeavesAFreshLogInPlace(t *testing.T) {
	t.Parallel()
	const writers, each = 8, 40
	path := logAt(t)
	put(t, path, "old\n"+strings.Repeat("z", 1<<20))
	var writing sync.WaitGroup
	for w := range writers {
		writing.Go(func() {
			logger := slog.New(Handler(path))
			for i := range each {
				logger.Warn(fmt.Sprintf("line %d", w*each+i))
			}
		})
	}
	writing.Wait()
	if !strings.HasPrefix(read(t, path+".1"), "old\n") {
		t.Error("the old log is gone")
	}
	fresh, late := strings.Count(read(t, path), "time="), strings.Count(read(t, path+".1"), "time=")
	if fresh+late != writers*each {
		t.Errorf("%d lines in the log and %d in the one before it, of %d", fresh, late, writers*each)
	}
}
