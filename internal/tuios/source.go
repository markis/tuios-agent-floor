package tuios

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/panics"
)

const (
	// refreshEvery is the least time between two reads of the lists: the events
	// in between are all taken by one read.
	refreshEvery = 250 * time.Millisecond
	// remergeEvery is how often the last lists are merged again, so that a
	// walk-out ends though no event comes.
	remergeEvery = 500 * time.Millisecond
	// retryFirst is the wait before the first try to reach tuios again. Each try
	// that fails doubles it, up to retryMost.
	retryFirst = 250 * time.Millisecond
	retryMost  = 5 * time.Second
	// holdsAfter is how long a connection must have stayed up for its loss to
	// start the backoff over: one that drops at once keeps backing off.
	holdsAfter = 5 * time.Second
	// callWait bounds each dial, verb and subscribe handshake, so that a daemon
	// that hangs holds the source up no longer.
	callWait = 2 * time.Second

	warnGone   = "tuios went away — retrying"
	warnAbsent = "tuios is not running — retrying"
	warnScoped = "sees only this session — every session needs the admin grant"
	// warnRefused is for a daemon that answered an error that stops the office
	// reading.
	warnRefused = "tuios refused the office — retrying"
)

var (
	// eventTypes is what the source subscribes to. A gap comes all the same.
	eventTypes = []string{"agent-state", "agent-activity", "window-closed", "window-retitled", "session-closed", "host-changed"}
	// mergeFunc is the merge a source runs, taken at its start: a test's seam.
	mergeFunc = Merge
)

// Config is what a Source is started with.
type Config struct {
	// Path is the daemon's socket.
	Path string
	// Session is this pane's session ($TUIOS_SESSION), "" outside a pane. The
	// source falls back to it when listing every session is refused.
	Session string
	// Caps is the desk capacity of each floor at the start.
	Caps [agent.MaxFloors]int
	// Now is the scene's clock; nil means time.Now.
	Now func() time.Time
}

// Source is the office's agents, as the tuios daemon tells of them, until the
// context it was started with ends. One goroutine owns the scene and the
// connections; a second one reads the event stream for it, and a third, while
// it runs, lists the other machines over a connection of its own. None waits
// for a reader of the scene.
type Source struct {
	snap    atomic.Pointer[snapshot]
	warning atomic.Pointer[string]
	// notice is what the footer says of a jump: of the last that failed, or of
	// one to another machine under way.
	notice atomic.Pointer[notice]
	// flying guards inFlight, the jump under way, nil for none.
	flying   sync.Mutex
	inFlight *flight
	path     string
	home     string
	now      func() time.Time
	ctx      context.Context //nolint:containedctx // the jumps end with the source, and a field is how they reach its ctx
	// caps is the latest layout, and recap says that it is another.
	caps  atomic.Pointer[[agent.MaxFloors]int]
	recap chan struct{}

	failed chan error
	fail   sync.Once
	quit   context.CancelFunc
	// running counts the goroutines still running; the last to end closes done.
	running atomic.Int32
	done    chan struct{}
}

// snapshot is a published scene and the pane of each of its staying slots.
// Neither is changed once published.
type snapshot struct {
	scene *agent.Scene
	panes map[agent.ID]Pane
}

// verbError is the error a verb failed with.
type verbError struct {
	verb string
	err  error
}

func (e *verbError) Error() string { return e.verb + ": " + e.err.Error() }
func (e *verbError) Unwrap() error { return e.err }

// message is what the reader hands the loop: an event of stream, or the error
// stream ended with.
type message struct {
	stream *Stream
	event  Event
	err    error
}

// Start runs a source until ctx ends. It returns at once: tuios is reached, and
// reached again whenever it goes, in the background, and Warning says so while
// it is not.
func Start(ctx context.Context, cfg *Config) *Source {
	c := *cfg
	if c.Now == nil {
		c.Now = time.Now
	}
	s := &Source{recap: make(chan struct{}, 1), failed: make(chan error, 1), done: make(chan struct{})}
	s.snap.Store(&snapshot{scene: agent.NewScene(&c.Caps)})
	s.warning.Store(new(""))
	s.caps.Store(new(c.Caps))
	ctx, s.quit = context.WithCancel(ctx)
	s.ctx, s.path, s.home, s.now = ctx, c.Path, c.Session, c.Now
	streams := make(chan *Stream, 1)
	events := make(chan message)
	l := &loop{
		src: s, cfg: c, merge: mergeFunc, scene: agent.NewScene(&c.Caps),
		tools: map[agent.ID]*agent.ToolUse{}, streams: streams, events: events, hosts: newMachines(),
	}
	s.running.Store(2)
	go s.guard(func() { l.run(ctx) })
	go s.guard(func() { read(ctx, streams, events) })
	return s
}

// Scene is the newest snapshot. Nobody changes it, and no reader may.
func (s *Source) Scene() *agent.Scene { return s.snap.Load().scene }

// SetCapacities takes a new layout, by agent.Scene's rule. The latest counts.
func (s *Source) SetCapacities(caps *[agent.MaxFloors]int) {
	next := *caps
	if last := s.caps.Swap(&next); *last == next {
		return
	}
	select {
	case s.recap <- struct{}{}:
	default:
	}
}

// Warning is what the footer should say of the source, "" for nothing.
// A notice of a jump comes ahead of it, while it lasts.
func (s *Source) Warning() string {
	if n := s.notice.Load(); n != nil && (n.pending || s.now().Before(n.until)) {
		return n.text
	}
	return *s.warning.Load()
}

// Failed has one value when a goroutine of the source panicked (a
// *panics.Error), and none otherwise. The source then ends, as at its context's
// end, and Scene stays the last it published.
func (s *Source) Failed() <-chan error { return s.failed }

// Done is closed once every goroutine of the source has ended: after its
// context's end, or a failure. Failed has its value by then, if there is one.
func (s *Source) Done() <-chan struct{} { return s.done }

// paneOf is the pane of a staying slot of the newest snapshot (its parent's, for
// a subagent) and the slot's label.
func (s *Source) paneOf(id agent.ID) (Pane, agent.Label, bool) {
	snap := s.snap.Load()
	pane, ok := snap.panes[id]
	slot := snap.scene.Agents[id]
	if !ok || slot == nil {
		return Pane{}, agent.Label{}, false
	}
	return pane, slot.Label, true
}

// client is the connection for verbs while tuios is reached, else nil. It may be
// closed under its caller, whose call then fails.

// guard runs do, a goroutine of the source's own. A panic in it is told on
// Failed. However it ended, the other goroutine is told to end too.
func (s *Source) guard(do func()) {
	panics.Run(func() error {
		do()
		return nil
	}, func(err error) {
		if err != nil {
			s.fail.Do(func() { s.failed <- err })
		}
		s.quit()
		s.leave()
	})
}

// leave ends one of the goroutines counted in running.
func (s *Source) leave() {
	if s.running.Add(-1) == 0 {
		close(s.done)
	}
}

// read hands the loop every event of each stream it is given, then the error
// the stream ended with, until ctx ends.
func read(ctx context.Context, streams <-chan *Stream, events chan<- message) {
	for {
		select {
		case <-ctx.Done():
			return
		case st := <-streams:
			if !forward(ctx, st, events) {
				return
			}
		}
	}
}

// forward hands the loop st's events until it ends, and reports whether ctx is
// still running.
func forward(ctx context.Context, st *Stream, events chan<- message) bool {
	for {
		ev, err := st.Next()
		select {
		case events <- message{stream: st, event: ev, err: err}:
		case <-ctx.Done():
			return false
		}
		if err != nil {
			return true
		}
	}
}

// backoff is the wait before a try to reach tuios again, after failures tries
// that failed in a row.
func backoff(failures int) time.Duration {
	return min(retryFirst<<min(failures, 5), retryMost)
}

// loop is the goroutine that owns the scene, the lists and the connections.
type loop struct {
	src   *Source
	cfg   Config
	merge func(*agent.Scene, *Lists, map[agent.ID]*agent.ToolUse, time.Time) map[agent.ID]Pane

	scene *agent.Scene
	lists Lists
	// tools is each pane's tool in flight, as the activity stream told it since
	// the last rebuild: nil for none.
	tools map[agent.ID]*agent.ToolUse
	panes map[agent.ID]Pane

	// client and stream are set together, while tuios is reached.
	client  *Client
	stream  *Stream
	streams chan *Stream
	events  <-chan message
	// scoped says that listing every session was refused: the lists and the
	// events are of cfg.Session alone, from then on, and no other machine's.
	scoped bool
	// hosts is what the loop knows of the other machines.
	hosts  machines
	everUp bool
	// refused says that the daemon's error reply stopped the last try, and
	// refusal is the verb and code last logged of one.
	refused  bool
	refusal  string
	failures int
	// upSince is when the connection came up, on the real clock.
	upSince time.Time
	// lastRead is when the last read of the lists started, on the real clock.
	lastRead time.Time
	// pending says that the refresh timer runs.
	pending bool
	refresh *time.Timer
	retry   *time.Timer
}

func stoppedTimer() *time.Timer {
	t := time.NewTimer(time.Hour)
	t.Stop()
	return t
}

func (l *loop) run(ctx context.Context) {
	l.refresh, l.retry, l.hosts.poll = stoppedTimer(), stoppedTimer(), stoppedTimer()
	defer l.refresh.Stop()
	defer l.retry.Stop()
	defer l.hosts.poll.Stop()
	ticker := time.NewTicker(remergeEvery)
	defer ticker.Stop()
	defer l.disconnect()
	l.connect(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-l.events:
			l.take(ctx, &m)
		case <-l.refresh.C:
			l.pending = false
			l.reread(ctx)
		case <-l.retry.C:
			l.connect(ctx)
		case r := <-l.hosts.reads:
			l.tookHosts(ctx, &r)
		case <-l.hosts.poll.C:
			l.readHosts(ctx)
		case <-ticker.C:
			l.mergeAndSeat()
		case <-l.src.recap:
			l.scene.SetCapacities(l.src.caps.Load(), l.now())
			l.publish()
		}
	}
}

// now is the scene's clock, without Go's monotonic reading: the scene's times
// are the wall clock's, as pixoffice's reducer kept them.
func (l *loop) now() time.Time { return l.cfg.Now().Round(0) }

// connect reaches tuios: it reads the lists, which settles whether they are of
// every session or this one, subscribes to the events of the same, rebuilds
// the scene from the lists, and has the other machines read. What failed is
// tried again later.
func (l *loop) connect(ctx context.Context) {
	l.lastRead = time.Now()
	c, err := dialWithin(ctx, l.cfg.Path)
	if err != nil {
		l.lost(err)
		return
	}
	lists, err := l.read(ctx, c)
	if err != nil {
		_ = c.Close()
		l.lost(err)
		return
	}
	sctx, cancel := context.WithTimeout(ctx, callWait)
	st, _, err := Subscribe(sctx, l.cfg.Path, eventTypes, l.session())
	cancel()
	if err != nil {
		_ = c.Close()
		l.lost(&verbError{"subscribe", err})
		return
	}
	l.client, l.stream = c, st
	// The loop alone sends here. A stream the reader never took is closed by now.
	select {
	case <-l.streams:
	default:
	}
	l.streams <- st
	l.everUp, l.upSince = true, time.Now()
	l.refused, l.refusal = false, ""
	// What the stream told before is not known to hold: a new boot, or events
	// missed meanwhile.
	clear(l.tools)
	l.apply(&lists)
	// What changed between the lists and the subscribe no event tells of.
	l.stale()
	l.readHosts(ctx)
}

// session is what the lists and the events are of: "" for every session.
func (l *loop) session() string {
	if l.scoped {
		return l.cfg.Session
	}
	return ""
}

// lost drops the connection over err, says so, and tries again after the
// backoff. The backoff starts over only after a connection that held.
func (l *loop) lost(err error) {
	if l.stream != nil && time.Since(l.upSince) >= holdsAfter {
		l.failures = 0
	}
	l.noteRefusal(err)
	l.disconnect()
	l.refresh.Stop()
	l.pending = false
	l.retry.Reset(backoff(l.failures))
	l.failures++
	l.warn()
}

// noteRefusal notes whether err is the daemon's error reply, and logs its verb
// and code, once while they stay the same: nothing else of what tuios sends.
func (l *loop) noteRefusal(err error) {
	var reply *Error
	l.refused = errors.As(err, &reply)
	if !l.refused {
		return
	}
	verb := ""
	if ve, ok := errors.AsType[*verbError](err); ok {
		verb = ve.verb
	}
	if r := verb + " " + reply.Code; r != l.refusal {
		l.refusal = r
		slog.Warn("tuios refused the office", "verb", verb, "code", reply.Code)
	}
}

func (l *loop) disconnect() {
	if l.client != nil {
		_ = l.client.Close()
		l.client = nil
	}
	if l.stream != nil {
		_ = l.stream.Close()
		l.stream = nil
	}
}

// warn sets the warning for how tuios is reached.
func (l *loop) warn() {
	w := ""
	switch {
	case l.stream == nil && l.refused:
		w = warnRefused
	case l.stream == nil && l.everUp:
		w = warnGone
	case l.stream == nil:
		w = warnAbsent
	case l.scoped:
		w = warnScoped
	}
	if *l.src.warning.Load() != w {
		l.src.warning.Store(&w)
	}
}

// take handles a message of the reader's. A host-changed event has the other
// machines read, and nothing else. Every other event marks the lists stale; a
// tool entry also names the pane's tool in flight at once, and a gap has the
// other machines read too.
func (l *loop) take(ctx context.Context, m *message) {
	if m.stream != l.stream {
		return // of a stream dropped since
	}
	if m.err != nil {
		l.lost(m.err)
		return
	}
	switch m.event.Type {
	case "host-changed":
		l.readHosts(ctx)
		return
	case "gap":
		clear(l.tools)
		l.readHosts(ctx)
	case "agent-activity":
		if l.track(&m.event) {
			l.mergeAndSeat()
		}
	}
	l.stale()
}

// track notes the tool in flight that an activity entry tells of, and reports
// whether it told of one.
func (l *loop) track(ev *Event) bool {
	if ev.Entry == nil {
		return false
	}
	id := PaneID(ev.Window)
	switch ev.Entry.Kind {
	case "tool":
		l.tools[id] = ToolAt(ev.Entry.Tool, ev.Entry.Target)
	case "tool_done", "tool_failed", "turn_end", "prompt":
		l.tools[id] = nil
	default:
		return false
	}
	return true
}

// stale has the lists read again, refreshEvery after the last read at the
// soonest.
func (l *loop) stale() {
	if l.pending {
		return
	}
	l.pending = true
	l.refresh.Reset(max(0, time.Until(l.lastRead.Add(refreshEvery))))
}

func (l *loop) reread(ctx context.Context) {
	l.lastRead = time.Now()
	scoped := l.scoped
	lists, err := l.read(ctx, l.client)
	if err != nil {
		l.lost(err)
		return
	}
	l.apply(&lists)
	if l.scoped != scoped {
		l.readHosts(ctx) // which, scoped now, forgets the other machines
	}
}

// apply takes lists as this machine's last read, and keeps the other machines'
// rows. It forgets the tools of panes the lists no longer name, merges, and says
// how tuios is reached.
func (l *loop) apply(lists *Lists) {
	hosts := l.lists.Hosts
	l.lists = *lists
	l.lists.Hosts = hosts
	listed := make(map[agent.ID]bool, len(lists.Agents))
	for i := range lists.Agents {
		listed[PaneID(lists.Agents[i].WindowID)] = true
	}
	maps.DeleteFunc(l.tools, func(id agent.ID, _ *agent.ToolUse) bool { return !listed[id] })
	l.mergeAndSeat()
	l.warn()
}

// mergeAndSeat merges the last lists into the scene, seats who has no desk, and
// publishes the result.
func (l *loop) mergeAndSeat() {
	now := l.now()
	l.panes = l.merge(l.scene, &l.lists, l.tools, now)
	l.scene.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return new(now) })
	l.publish()
}

// publish shows a copy of the scene, unless it is the one shown already.
func (l *loop) publish() {
	if last := l.src.snap.Load(); last.scene.Equal(l.scene) && maps.Equal(last.panes, l.panes) {
		return
	}
	l.src.snap.Store(&snapshot{scene: l.scene.Clone(), panes: l.panes})
}

// codeForbidden is the code tuios 0.13.3 refuses a grant with.
const codeForbidden = "forbidden"

// read calls the list verbs on c. Listing every session falls back to
// cfg.Session for good when the daemon refuses the grant (code forbidden; any
// other error is a failed read) and there is one. A
// list-windows the daemon refuses leaves that session's panes unnamed, this
// once.
func (l *loop) read(ctx context.Context, c *Client) (Lists, error) {
	var got struct {
		Agents []AgentRow `json:"agents"`
	}
	if !l.scoped {
		err := call(ctx, c, "list-agents", map[string]any{"all_sessions": true}, &got)
		var refused *Error
		switch {
		case err == nil:
		case errors.As(err, &refused) && refused.Code == codeForbidden && l.cfg.Session != "":
			l.scoped = true
		default:
			return Lists{}, err
		}
	}
	if l.scoped {
		if err := call(ctx, c, "list-agents", map[string]any{keySession: l.cfg.Session}, &got); err != nil {
			return Lists{}, err
		}
	}
	windows := map[string]WindowRow{}
	for _, session := range sessionsOf(got.Agents) {
		var w struct {
			Windows []WindowRow `json:"windows"`
		}
		err := call(ctx, c, "list-windows", map[string]any{"session": session}, &w)
		var refused *Error
		switch {
		case errors.As(err, &refused):
			continue
		case err != nil:
			return Lists{}, err
		}
		for _, row := range w.Windows {
			windows[row.WindowID] = row
		}
	}
	return Lists{Agents: got.Agents, Windows: windows}, nil
}

// sessionsOf is each session the rows name, in the order they first do.
func sessionsOf(rows []AgentRow) []string {
	out := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for i := range rows {
		if s := rows[i].Session; s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func call(ctx context.Context, c *Client, verb string, params, result any) error {
	ctx, cancel := context.WithTimeout(ctx, callWait)
	defer cancel()
	if err := c.Call(ctx, verb, params, result); err != nil {
		return &verbError{verb, err}
	}
	return nil
}

func dialWithin(ctx context.Context, path string) (*Client, error) {
	ctx, cancel := context.WithTimeout(ctx, callWait)
	defer cancel()
	return Dial(ctx, path)
}
