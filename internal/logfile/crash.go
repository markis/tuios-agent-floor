package logfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	// keptBytes is how much of the crash file is left where a report has no room, the newest of
	// it, and the most that is kept of a report: its start, which says what the crash was.
	keptBytes = maxBytes / 2
	// traceRoom is the room that is made for the runtime's own trace, far more than one takes:
	// the file may be past maxBytes after another program's, until the next is made room for.
	traceRoom = 64 << 10
	// lockTries is how often the lock of the crash file is tried for, and lockPause the wait
	// between: whoever has it needs it for a few milliseconds.
	lockTries = 50
	lockPause = 20 * time.Millisecond
)

// CrashPath is where crashes are told of. ok is false where Dir's is.
func CrashPath(getenv func(string) string) (string, bool) {
	dir, ok := Dir(getenv)
	if !ok {
		return "", false
	}
	return filepath.Join(dir, "crash.log"), true
}

// AppendCrash adds a report, headed by the time, to the file at path, which is kept by the
// log's own rules, but for its length: the older half of it goes where a report would have it
// pass maxBytes. The empty path drops the report.
func AppendCrash(path, report string) error {
	entry := time.Now().Format(time.RFC3339) + "\n" + strings.TrimRight(report, "\n")
	entry = entry[:min(len(entry), keptBytes-2)] + "\n\n"
	return withCrashFile(path, len(entry), func(out *os.File) error {
		if _, err := out.WriteString(entry); err != nil {
			return fmt.Errorf("writing it: %w", err)
		}
		return nil
	})
}

// CrashOutput has the runtime add what it says of a crash to the file at path, by the same
// rules, besides stderr. That is a panic that nobody recovers, in a goroutine that is none of
// this program's own, or what is no panic at all. The process ends there: whatever screen it
// has is not restored, and what the panic was with is told, which of a panic that is
// recovered it is not. The empty path takes nothing.
func CrashOutput(path string) error {
	return withCrashFile(path, traceRoom, func(out *os.File) error {
		if err := debug.SetCrashOutput(out, debug.CrashOptions{}); err != nil {
			return fmt.Errorf("having the runtime write its crashes: %w", err)
		}
		return nil
	})
}

// withCrashFile has use do something with the crash file at path, which has room for n bytes
// more. No other program makes room in it meanwhile, unless one is at that for good.
func withCrashFile(path string, n int, use func(out *os.File) error) error {
	if path == "" {
		return nil
	}
	out, _, err := file(path).open(os.O_RDWR)
	if err != nil {
		return fmt.Errorf("the crash report: %w", err)
	}
	var roomy, unlocked error
	locked := lock(out)
	if locked {
		roomy = makeRoom(out, n)
	}
	err = use(out)
	if locked {
		// To close it alone does not let go of it, where the runtime has a copy of it.
		unlocked = unix.Flock(int(out.Fd()), unix.LOCK_UN)
	}
	if err = errors.Join(roomy, err, unlocked, out.Close()); err != nil {
		return fmt.Errorf("the crash report: %w", err)
	}
	return nil
}

// lock takes the lock of an open file, or reports that another has it still, or that there is
// none to be had.
func lock(out *os.File) bool {
	for range lockTries {
		err := unix.Flock(int(out.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if !errors.Is(err, unix.EWOULDBLOCK) {
			return err == nil
		}
		time.Sleep(lockPause)
	}
	return false
}

// makeRoom leaves the newest half of a crash file that n bytes more would have pass
// maxBytes, from the start of a line. It stays the same file: it is open elsewhere.
func makeRoom(out *os.File, n int) error {
	info, err := out.Stat()
	if err != nil {
		return fmt.Errorf("inspecting it: %w", err)
	}
	if info.Size()+int64(n) <= maxBytes {
		return nil
	}
	newer := make([]byte, keptBytes)
	got, err := out.ReadAt(newer, max(info.Size()-keptBytes, 0))
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("reading it: %w", err)
	}
	_, kept, _ := bytes.Cut(newer[:got], []byte("\n"))
	if err = out.Truncate(0); err != nil {
		return fmt.Errorf("cutting it: %w", err)
	}
	if _, err = out.Write(kept); err != nil {
		return fmt.Errorf("writing it: %w", err)
	}
	return nil
}
