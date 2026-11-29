package tuios

import (
	"context"
	"errors"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/panics"
)

// noticeFor is how long the notice of a failed jump is shown.
const noticeFor = 4 * time.Second

// hostJumpWait bounds each verb of a jump to another machine: it covers tuios's
// 15 s wait for a settling link and its 10 s routed-verb timeout.
const hostJumpWait = 20 * time.Second

// The verbs' parameters naming a session, the session to switch to, and a
// window.
const (
	keySession = "session"
	keyName    = "name"
	keyWindow  = "window"
)

// notice is a message for the footer: until a time, or, pending, for as long as
// the jump it tells of is under way.
type notice struct {
	text    string
	until   time.Time
	pending bool
}

// flight is a jump under way, which a later Go cancels.
type flight struct {
	cancel context.CancelFunc
}

// Go moves tuios's focus to the pane of the agent id (its parent's, for a
// subagent). For a pane on this machine: switch-session first when it is in
// another session than the office's, then focus-window. For a pane on another
// machine: open-host-connection and focus-window there, then switch-session
// with its host here, while the notice says "going to NAME…". It returns at
// once: the verbs run on a goroutine of their own over connections of their
// own, so that a jump that hangs cannot break the source's. The last Go wins:
// it cancels the jump in flight, which then sends no verb more, and so no
// switch-session after its focus, and tells nothing. A Go for an agent that is
// not there does nothing. A failure is a notice, which Warning returns for
// noticeFor.
func (s *Source) Go(id agent.ID) {
	pane, label, ok := s.paneOf(id)
	if !ok || !s.enter() {
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	f := &flight{cancel: cancel}
	s.takeOff(f, pane, label.Text)
	go panics.Run(func() error {
		s.jump(ctx, f, pane, label.Text)
		return nil
	}, func(err error) {
		cancel()
		if err != nil {
			s.fail.Do(func() { s.failed <- err })
			s.quit()
		}
		s.leave()
	})
}

// takeOff makes f the jump in flight, and cancels the one before. It says that
// f goes when it goes to another machine, and ends the notice that the jump it
// canceled was going.
func (s *Source) takeOff(f *flight, pane Pane, label string) {
	s.flying.Lock()
	defer s.flying.Unlock()
	if s.inFlight != nil {
		s.inFlight.cancel()
	}
	s.inFlight = f
	switch n := s.notice.Load(); {
	case pane.Host != "":
		s.notice.Store(&notice{text: "going to " + label + "…", pending: true})
	case n != nil && n.pending:
		s.notice.Store(nil)
	}
}

// land ends the jump f with the notice n, nil for none, unless a later Go has
// taken its place: a jump canceled so tells nothing.
func (s *Source) land(f *flight, n *notice) {
	s.flying.Lock()
	defer s.flying.Unlock()
	if s.inFlight != f {
		return
	}
	s.inFlight = nil
	s.notice.Store(n)
}

// enter counts one more goroutine in running, unless all have ended.
func (s *Source) enter() bool {
	for {
		n := s.running.Load()
		if n <= 0 {
			return false
		}
		if s.running.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

// jump sends the verbs for pane until ctx ends, and tells of the one that
// failed. A jump that works ends the notice of one that did not; one that the
// source's end cut short tells nothing.
func (s *Source) jump(ctx context.Context, f *flight, pane Pane, label string) {
	err := s.send(ctx, pane)
	if err == nil || ctx.Err() != nil {
		s.land(f, nil)
		return
	}
	msg := err.Error()
	if reply, ok := errors.AsType[*Error](err); ok {
		msg = reply.Message
	}
	text := "couldn't go to " + label + ": " + agent.StripUnsafe(msg)
	s.land(f, &notice{text: text, until: s.now().Add(noticeFor)})
}

func (s *Source) send(ctx context.Context, pane Pane) error {
	if pane.Host != "" {
		return s.sendRemote(ctx, pane)
	}
	c, err := dialWithin(ctx, s.path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if pane.Session != s.home {
		if err := verbWithin(ctx, c, callWait, "switch-session", map[string]any{keyName: pane.Session}); err != nil {
			return err
		}
	}
	return verbWithin(ctx, c, callWait, "focus-window", map[string]any{keySession: pane.Session, keyWindow: pane.Window})
}

// sendRemote focuses the window on its machine, then has this one's client
// switch to it. A failed focus ends the jump before the switch, and so does a
// cancel meanwhile: neither the dial nor Call sends once ctx has ended.
func (s *Source) sendRemote(ctx context.Context, pane Pane) error {
	if err := s.focusThere(ctx, pane); err != nil {
		return err
	}
	c, err := dialWithin(ctx, s.path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return verbWithin(ctx, c, hostJumpWait, "switch-session", map[string]any{"host": pane.Host, keyName: pane.Session})
}

// focusThere sets the focus on the machine of pane, over a connection closed
// before it returns.
func (s *Source) focusThere(ctx context.Context, pane Pane) error {
	dctx, cancel := context.WithTimeout(ctx, hostJumpWait)
	c, err := DialHost(dctx, s.path, pane.Host)
	cancel()
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return verbWithin(ctx, c, hostJumpWait, "focus-window", map[string]any{keySession: pane.Session, keyWindow: pane.Window})
}

// FocusPane brings the window of session on this machine to the front, as the
// dock's open does for an office that is open already: focus-window, then
// switch-session for the client that shows from ("" for the one attached),
// unless that is session. Each verb waits callWait at most, as a local jump's
// does.
func FocusPane(ctx context.Context, path, session, window, from string) error {
	c, err := dialWithin(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if err := call(ctx, c, "focus-window", map[string]any{keySession: session, keyWindow: window}, nil); err != nil {
		return err
	}
	if session == from {
		return nil
	}
	params := map[string]any{keyName: session}
	if from != "" {
		params[keySession] = from
	}
	return call(ctx, c, "switch-session", params, nil)
}

func verbWithin(ctx context.Context, c *Client, wait time.Duration, verb string, params any) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	return c.Call(ctx, verb, params, nil)
}
