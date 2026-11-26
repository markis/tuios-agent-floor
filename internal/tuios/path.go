// Package tuios is a small client of the tuios daemon's line-delimited JSON
// socket: one request line and one response line per call, plus a subscribe
// connection that streams event lines.
package tuios

import "strconv"

// SocketPath names the daemon's socket the way tuios does: $TUIOS_SOCKET,
// else $XDG_RUNTIME_DIR/tuios/tuios.sock, else the per-user runtime folder
// when it holds a socket, else /tmp/tuios-<uid>/tuios.sock.
func SocketPath(getenv func(string) string, uid int, exists func(string) bool) string {
	if p := getenv("TUIOS_SOCKET"); p != "" {
		return p
	}
	if dir := getenv("XDG_RUNTIME_DIR"); dir != "" {
		return dir + "/tuios/tuios.sock"
	}
	id := strconv.Itoa(uid)
	if p := "/run/user/" + id + "/tuios/tuios.sock"; exists(p) {
		return p
	}
	return "/tmp/tuios-" + id + "/tuios.sock"
}
