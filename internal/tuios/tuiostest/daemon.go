// Package tuiostest is a fake tuios daemon: it answers the line-delimited JSON
// protocol on a unix socket from handlers a test registers.
package tuiostest

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"tuios-office/internal/tuios"
)

// Request is one request the daemon received.
type Request struct {
	Verb   string
	Params json.RawMessage
}

// Daemon is the fake. Create it with Start.
type Daemon struct {
	t    *testing.T
	path string
	ln   net.Listener

	mu       sync.Mutex
	handlers map[string]func(json.RawMessage) (any, *tuios.Error)
	requests []Request
	conns    map[net.Conn]struct{}
	subs     map[net.Conn]struct{}
	closed   bool
	respID   json.RawMessage // when set, every response carries this id instead
	wg       sync.WaitGroup
}

// Start listens on a fresh socket and stops with the test. The subscribe verb
// answers {"seq":7,"boot_id":"b1"} unless a handler replaces it.
func Start(t *testing.T) *Daemon {
	t.Helper()
	dir, err := os.MkdirTemp("", "pxt")
	if err != nil {
		t.Fatalf("tuiostest: %v", err)
	}
	path := filepath.Join(dir, "d.sock")
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "unix", path)
	if err != nil {
		t.Fatalf("tuiostest: listen: %v", err)
	}
	d := &Daemon{
		t: t, path: path, ln: ln,
		handlers: map[string]func(json.RawMessage) (any, *tuios.Error){},
		conns:    map[net.Conn]struct{}{},
		subs:     map[net.Conn]struct{}{},
	}
	d.wg.Add(1)
	go d.accept()
	t.Cleanup(func() {
		// Removal always runs, even when a handler outlives the test.
		defer func() { _ = os.RemoveAll(dir) }()
		if !d.closeWithin(5 * time.Second) {
			t.Errorf("tuiostest: a handler was still running 5s after the test ended")
		}
	})
	return d
}

// SetResponseID makes every response carry id instead of the request's.
func (d *Daemon) SetResponseID(id int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.respID = json.RawMessage(strconv.Itoa(id))
}

// Path is the socket's path.
func (d *Daemon) Path() string { return d.path }

// Handle sets the answer to verb.
func (d *Daemon) Handle(verb string, fn func(params json.RawMessage) (any, *tuios.Error)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[verb] = fn
}

// Requests returns every request received so far, in arrival order,
// subscribe included.
func (d *Daemon) Requests() []Request {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]Request(nil), d.requests...)
}

// Emit sends ev as one JSON line to every live subscriber.
func (d *Daemon) Emit(ev map[string]any) {
	line, err := json.Marshal(ev)
	if err != nil {
		d.t.Errorf("tuiostest: emit: %v", err)
		return
	}
	line = append(line, '\n')
	d.mu.Lock()
	defer d.mu.Unlock()
	for c := range d.subs {
		if _, err := c.Write(line); err != nil {
			_ = c.Close()
		}
	}
}

// Drop closes every connection and keeps listening.
func (d *Daemon) Drop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for c := range d.conns {
		_ = c.Close()
	}
	d.subs = map[net.Conn]struct{}{}
}

// Close stops listening, closes every connection and waits for the daemon's
// goroutines. It is safe to call twice.
func (d *Daemon) Close() {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.closed = true
	_ = d.ln.Close()
	for c := range d.conns {
		_ = c.Close()
	}
	d.mu.Unlock()
	d.wg.Wait()
}

// closeWithin is Close, but gives up waiting after limit. It reports whether
// every goroutine ended in time.
func (d *Daemon) closeWithin(limit time.Duration) bool {
	done := make(chan struct{})
	go func() {
		d.Close()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(limit):
		return false
	}
}

func (d *Daemon) accept() {
	defer d.wg.Done()
	for {
		c, err := d.ln.Accept()
		if err != nil {
			return
		}
		d.mu.Lock()
		if d.closed {
			d.mu.Unlock()
			_ = c.Close()
			return
		}
		d.conns[c] = struct{}{}
		d.wg.Add(1)
		d.mu.Unlock()
		go d.serve(c)
	}
}

type reqLine struct {
	ID     json.RawMessage `json:"id"`
	Verb   string          `json:"verb"`
	Params json.RawMessage `json:"params"`
}

func (d *Daemon) serve(c net.Conn) {
	defer d.wg.Done()
	defer func() {
		_ = c.Close()
		d.mu.Lock()
		delete(d.conns, c)
		delete(d.subs, c)
		d.mu.Unlock()
	}()
	r := bufio.NewReader(c)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var req reqLine
		if json.Unmarshal(line, &req) != nil {
			return
		}
		d.mu.Lock()
		d.requests = append(d.requests, Request{Verb: req.Verb, Params: req.Params})
		fn := d.handlers[req.Verb]
		if d.respID != nil {
			req.ID = d.respID
		}
		if req.Verb == "subscribe" {
			// Registered before the reply, so an Emit after Subscribe returns
			// always reaches this connection.
			d.subs[c] = struct{}{}
		}
		d.mu.Unlock()

		var result any
		var derr *tuios.Error
		switch {
		case fn != nil:
			result, derr = fn(req.Params)
		case req.Verb == "subscribe":
			result = map[string]any{"seq": 7, "boot_id": "b1"}
		default:
			derr = &tuios.Error{Code: "unknown_verb", Message: req.Verb}
		}
		env := map[string]any{}
		if len(req.ID) > 0 {
			env["id"] = req.ID
		}
		if derr != nil {
			env["error"] = derr
		} else {
			env["result"] = result
		}
		out, err := json.Marshal(env)
		if err != nil {
			return
		}
		d.mu.Lock()
		_, werr := c.Write(append(out, '\n'))
		d.mu.Unlock()
		if werr != nil {
			return
		}
	}
}
