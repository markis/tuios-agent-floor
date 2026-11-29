package tuios

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"tuios-agent-floor/internal/panics"
)

// listHostsWait bounds a read of the other machines: it covers tuios's 15 s
// budget for asking them all, which waits for a link that is still settling.
const listHostsWait = 20 * time.Second

// hostPollEvery is how often the machines are read again while one that is up
// is followed by polling: tuios's own rail's pace (internal/app/sidebar_hosts.go:43).
var hostPollEvery = 5 * time.Second

const (
	// hostLocal is this machine's entry, which the office reads with list-agents.
	hostLocal = "local"
	// statusUp is the one link status whose machine can be asked.
	statusUp = "up"
	// codeTransport is a failed read's code when the daemon sent no error reply.
	codeTransport = "transport"
)

// hostsRead is what a read of the other machines came to.
type hostsRead struct {
	entries []HostEntry
	err     error
}

// machines is the loop's knowledge of the other machines.
type machines struct {
	// reads carries a read's outcome to the loop. At most one read runs, so the
	// reader never waits on it.
	reads chan hostsRead
	// reading says that a read runs, and again that a trigger came meanwhile.
	reading, again bool
	// polling says that the last listing had a machine up and followed by
	// polling, and poll fires every pollEvery while it has.
	polling   bool
	pollEvery time.Duration
	poll      *time.Timer
	// kept is each machine's last good rows, by host.
	kept map[string][]AgentRow
	// failure is the code last logged of a failed read, "" since one worked.
	failure string
}

func newMachines() machines {
	return machines{reads: make(chan hostsRead, 1), pollEvery: hostPollEvery}
}

// readHosts starts a read of the other machines, or has one more run after the
// one that runs. A scoped source reads none, and forgets those it read before.
func (l *loop) readHosts(ctx context.Context) {
	h := &l.hosts
	switch {
	case l.scoped:
		l.dropHosts()
		return
	case h.reading:
		h.again = true
		return
	case !l.src.enter():
		return
	}
	h.reading = true
	h.poll.Stop()
	go l.src.listHosts(ctx, l.cfg.Path, h.reads)
}

// dropHosts forgets the other machines' rows, whose agents then walk out, and
// stops polling them.
func (l *loop) dropHosts() {
	h := &l.hosts
	h.polling = false
	h.poll.Stop()
	if l.lists.Hosts == nil && h.kept == nil {
		return
	}
	l.lists.Hosts, h.kept = nil, nil
	l.mergeAndSeat()
}

// listHosts reads the other machines and hands the outcome to out: a goroutine
// counted in running, whose panic fails the source.
func (s *Source) listHosts(ctx context.Context, path string, out chan<- hostsRead) {
	panics.Run(func() error {
		entries, err := listHostAgents(ctx, path)
		out <- hostsRead{entries: entries, err: err}
		return nil
	}, func(err error) {
		if err != nil {
			s.fail.Do(func() { s.failed <- err })
			s.quit()
		}
		s.leave()
	})
}

// listHostAgents calls list-host-agents over a connection of its own, so that a
// machine slow to answer holds up nothing else.
func listHostAgents(ctx context.Context, path string) ([]HostEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, listHostsWait)
	defer cancel()
	c, err := dialWithin(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.Close() }()
	var got struct {
		Hosts []HostEntry `json:"hosts"`
	}
	if err := c.Call(ctx, "list-host-agents", nil, &got); err != nil {
		return nil, &verbError{"list-host-agents", err}
	}
	return got.Hosts, nil
}

// tookHosts takes a read's outcome: the rows it shows, or, when it failed, the
// last ones still. It then starts the read that is due, if one is. A read that
// lands once the source is scoped is dropped.
func (l *loop) tookHosts(ctx context.Context, r *hostsRead) {
	h := &l.hosts
	h.reading = false
	if ctx.Err() != nil || l.scoped {
		return
	}
	if r.err != nil {
		h.failed(r.err)
	} else {
		h.failure = ""
		l.lists.Hosts = h.shown(r.entries)
		h.polling = pollsAny(r.entries)
		l.mergeAndSeat()
	}
	switch {
	case h.again:
		h.again = false
		l.readHosts(ctx)
	case h.polling:
		h.poll.Reset(h.pollEvery)
	}
}

// failed logs the code of a failed read, once while it stays the same: nothing
// else of what tuios sent.
func (h *machines) failed(err error) {
	code := codeTransport
	if reply, ok := errors.AsType[*Error](err); ok {
		code = reply.Code
	}
	if code != h.failure {
		h.failure = code
		slog.Warn("tuios could not list the other machines", "code", code)
	}
}

// shown is the rows to show for each machine the entries list, which it keeps
// as the last good ones. This machine's entry is skipped.
func (h *machines) shown(entries []HostEntry) []HostAgents {
	kept := make(map[string][]AgentRow, len(entries))
	out := make([]HostAgents, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		rows, ok := h.rowsOf(e)
		if !ok {
			continue
		}
		kept[e.Host] = rows
		out = append(out, HostAgents{Host: e.Host, Agents: rows})
	}
	h.kept = kept
	return out
}

// rowsOf is the rows that count for a machine, and whether any do. A machine up
// that answered counts its rows. One up that did not answer this time, or whose
// link is being dialed again (a drop is reconnecting until the redial fails),
// counts its last good rows. Any other has none, and its agents walk out.
func (h *machines) rowsOf(e *HostEntry) ([]AgentRow, bool) {
	switch {
	case e.Host == "" || e.Host == hostLocal:
		return nil, false
	case e.Status == statusUp && e.Error == "":
		return e.Agents, true
	case e.Status == statusUp, e.Status == "reconnecting", e.Status == "connecting":
		rows, ok := h.kept[e.Host]
		return rows, ok
	}
	return nil, false
}

// pollsAny reports whether a machine up is followed by polling, which no
// host-changed event tells of. An entry with no host, or this machine's, is
// skipped, as rowsOf skips it.
func pollsAny(entries []HostEntry) bool {
	for i := range entries {
		if e := &entries[i]; e.Host != "" && e.Host != hostLocal && e.Status == statusUp && e.Events == "polling" {
			return true
		}
	}
	return false
}
