package tuios

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestSocketPathPrefersTUIOSSocket(t *testing.T) {
	got := SocketPath(env(map[string]string{"TUIOS_SOCKET": "/x/s.sock", "XDG_RUNTIME_DIR": "/r"}), 1000, func(string) bool { return true })
	if got != "/x/s.sock" {
		t.Fatalf("got %q", got)
	}
}

func TestSocketPathFallsBack(t *testing.T) {
	never := func(string) bool { return false }
	if got := SocketPath(env(map[string]string{"XDG_RUNTIME_DIR": "/r"}), 1000, never); got != "/r/tuios/tuios.sock" {
		t.Fatalf("xdg: got %q", got)
	}
	onlyRun := func(p string) bool { return p == "/run/user/1000/tuios/tuios.sock" }
	if got := SocketPath(env(nil), 1000, onlyRun); got != "/run/user/1000/tuios/tuios.sock" {
		t.Fatalf("run: got %q", got)
	}
	if got := SocketPath(env(nil), 1000, never); got != "/tmp/tuios-1000/tuios.sock" {
		t.Fatalf("tmp: got %q", got)
	}
}
