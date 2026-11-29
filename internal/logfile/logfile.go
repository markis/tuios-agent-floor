// Package logfile keeps a program's log in its state directory, for a program whose
// terminal is not its own to write to: what cannot be logged there is dropped, and
// nothing is ever written to stdout or stderr.
package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	// program names the directory of all that it keeps between runs.
	program = "tuios-agent-floor"
	// maxBytes is how long the log gets before it is moved aside, replacing the one
	// that was moved aside before it.
	maxBytes = 1 << 20
)

var (
	errNotFile = errors.New("not a regular file")
	errLinked  = errors.New("has another name")
	errFull    = errors.New("full, and cannot be moved aside")
)

// Dir is the directory for what the program keeps between runs: in XDG_STATE_HOME, or
// else in ~/.local/state. A variable that names no absolute path is unset. ok is false
// where neither does.
func Dir(getenv func(string) string) (string, bool) {
	if state := getenv("XDG_STATE_HOME"); filepath.IsAbs(state) {
		return filepath.Join(state, program), true
	}
	if home := getenv("HOME"); filepath.IsAbs(home) {
		return filepath.Join(home, ".local", "state", program), true
	}
	return "", false
}

// Path is where the log is kept by default. ok is false where Dir's is.
func Path(getenv func(string) string) (string, bool) {
	dir, ok := Dir(getenv)
	if !ok {
		return "", false
	}
	return filepath.Join(dir, program+".log"), true
}

// Writable makes dir, the owner's alone, where it is not there, and reports whether a file can be
// written in it: it writes one of its own, which no link can name, and removes it. The error says
// which of the two failed, and why, without the path.
func Writable(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("making it: %w", cause(err))
	}
	// O_EXCL: what is already at the name, a link among them, fails the open.
	f, err := os.CreateTemp(dir, ".writable-*")
	if err != nil {
		return fmt.Errorf("writing a file there: %w", cause(err))
	}
	_, err = f.WriteString("tuios-agent-floor\n")
	err = errors.Join(err, f.Close(), os.Remove(f.Name()))
	if err != nil {
		return fmt.Errorf("writing a file there: %w", cause(err))
	}
	return nil
}

// cause is what failed a call, without the call and the path that say it again.
func cause(err error) error {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err
	}
	return err
}

// Handler writes the records that warn, or worse, to the file at path, each as it comes.
// The empty path drops them all.
func Handler(path string) slog.Handler {
	if path == "" {
		return slog.DiscardHandler
	}
	return slog.NewTextHandler(file(path), &slog.HandlerOptions{Level: slog.LevelWarn})
}

// file is the path of a log. It is opened for each record: another program may move it
// aside at any time, and what is in its way may go.
type file string

// Write appends a record, which slog hands over whole and, of one handler, one at a time.
func (f file) Write(record []byte) (int, error) {
	out, err := f.roomFor(len(record))
	if err != nil {
		return 0, err
	}
	n, err := out.Write(record)
	if err = errors.Join(err, out.Close()); err != nil {
		return n, fmt.Errorf("writing the log: %w", err)
	}
	return n, nil
}

// roomFor is the log, open, with room for n bytes: itself moved aside for a new one if it
// has none.
func (f file) roomFor(n int) (*os.File, error) {
	// Again where another program moved it aside meanwhile, and then once more where that
	// one filled it.
	for range 3 {
		out, size, err := f.open(os.O_WRONLY)
		if err != nil {
			return nil, fmt.Errorf("the log: %w", err)
		}
		if size == 0 || size+int64(n) <= maxBytes {
			return out, nil
		}
		err = f.moveAside(out)
		// Another is at it: this record goes with the log that is moved, unless nothing
		// comes of that.
		if errors.Is(err, unix.EWOULDBLOCK) && size < 2*maxBytes {
			return out, nil
		}
		out.Close()
		if err != nil {
			return nil, err
		}
	}
	return nil, errFull
}

// open is the file, to be accessed so, and its length. It is the owner's alone, and no link is
// followed to it, symbolic or hard; what is there and no file is left alone. The crash file is
// opened so too, and an error leaves it to its caller to say which it is.
func (f file) open(access int) (*os.File, int64, error) {
	path := filepath.Clean(string(f))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, 0, fmt.Errorf("making its directory: %w", err)
	}
	// O_NONBLOCK, for a FIFO that nobody reads.
	out, err := os.OpenFile(path, access|os.O_CREATE|os.O_APPEND|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, 0, fmt.Errorf("opening it: %w", err)
	}
	size, err := ownersAlone(out)
	if err != nil {
		out.Close()
		return nil, 0, err
	}
	return out, size, nil
}

// ownersAlone makes sure that what is open is a file, and nobody's but its owner's, and
// returns its length. One that has another name is whatever has that name, and neither
// restricted nor written.
func ownersAlone(out *os.File) (int64, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(out.Fd()), &st); err != nil {
		return 0, fmt.Errorf("inspecting it: %w", err)
	}
	switch {
	case st.Mode&unix.S_IFMT != unix.S_IFREG:
		return 0, errNotFile
	case st.Nlink > 1:
		return 0, errLinked
	case st.Mode&0o777 != 0o600:
		if err := out.Chmod(0o600); err != nil {
			return 0, fmt.Errorf("restricting it: %w", err)
		}
	}
	return st.Size, nil
}

// moveAside renames the log out is, if it is the log still, under a lock on it: of two
// programs that find it full, the second must not move the first one's new log.
func (f file) moveAside(out *os.File) error {
	if err := unix.Flock(int(out.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return fmt.Errorf("locking the log: %w", err)
	}
	full, err := out.Stat()
	if err != nil {
		return fmt.Errorf("inspecting the log: %w", err)
	}
	now, err := os.Lstat(string(f))
	switch {
	case errors.Is(err, fs.ErrNotExist), err == nil && !os.SameFile(full, now):
		// It was moved already.
		return nil
	case err == nil:
		err = os.Rename(string(f), string(f)+".1")
	}
	if err != nil {
		return fmt.Errorf("moving the log aside: %w", err)
	}
	return nil
}
