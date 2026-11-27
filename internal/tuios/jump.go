package tuios

import (
	"context"
	"errors"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/panics"
)

// noticeFor is how long the notice of a failed jump is shown.
const noticeFor = 4 * time.Second

// hostJumpWait bounds each verb of a jump to another machine: it covers tuios's
// 15 s wait for a settling link and its 10 s routed-verb timeout.
const hostJumpWait = 20 * time.Second

// keySession is the verbs' parameter naming a session.
const keySession = "session"

// notice is a message for the footer until a time.
type notice struct {
	text  string
	until time.Time
}

// Go moves tuios's focus to the pane of the agent id (its parent's, for a
// subagent): switch-session first when it is in another session than the
// office's, then focus-window. It returns at once, the verbs run on a goroutine
// of their own over a connection of their own, so that a jump that hangs
// cannot break the source's, and a Go while one still runs is dropped, like one
// for an agent that is not there. A failure is a notice, which Warning returns
// for noticeFor.
func (s *Source) Go(id agent.ID) {
	pane, label, ok := s.paneOf(id)
	if !ok || !s.jumping.CompareAndSwap(false, true) {
		return
	}
	if !s.enter() {
		s.jumping.Store(false)
		return
	}
	go panics.Run(func() error {
		s.jump(pane, label.Text)
		return nil
	}, func(err error) {
		if err != nil {
			s.fail.Do(func() { s.failed <- err })
			s.quit()
		}
		s.jumping.Store(false)
		s.leave()
	})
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

// jump sends the verbs for pane, and tells of the one that failed.
func (s *Source) jump(pane Pane, label string) {
	err := s.send(pane)
	if err == nil {
		s.notice.Store(nil) // a jump that works ends the notice of one that did not
		return
	}
	if s.ctx.Err() != nil {
		return
	}
	msg := err.Error()
	if reply, ok := errors.AsType[*Error](err); ok {
		msg = reply.Message
	}
	text := "couldn't go to " + label + ": " + agent.StripUnsafe(msg)
	s.notice.Store(&notice{text: text, until: s.now().Add(noticeFor)})
}

func (s *Source) send(pane Pane) error {
	if pane.Host != "" {
		return s.sendRemote(pane)
	}
	c, err := dialWithin(s.ctx, s.path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if pane.Session != s.home {
		if err := s.verb(c, "switch-session", map[string]any{"name": pane.Session}); err != nil {
			return err
		}
	}
	return s.verb(c, "focus-window", map[string]any{keySession: pane.Session, "window": pane.Window})
}

// sendRemote focuses the window on its machine, then has this one's client
// switch to it. A failed focus ends the jump before the switch.
func (s *Source) sendRemote(pane Pane) error {
	if err := s.focusThere(pane); err != nil {
		return err
	}
	c, err := dialWithin(s.ctx, s.path)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return s.verbWithin(c, hostJumpWait, "switch-session", map[string]any{"host": pane.Host, "name": pane.Session})
}

// focusThere sets the focus on the machine of pane, over a connection closed
// before it returns.
func (s *Source) focusThere(pane Pane) error {
	ctx, cancel := context.WithTimeout(s.ctx, hostJumpWait)
	c, err := DialHost(ctx, s.path, pane.Host)
	cancel()
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return s.verbWithin(c, hostJumpWait, "focus-window", map[string]any{keySession: pane.Session, "window": pane.Window})
}

func (s *Source) verb(c *Client, verb string, params any) error {
	return s.verbWithin(c, callWait, verb, params)
}

func (s *Source) verbWithin(c *Client, wait time.Duration, verb string, params any) error {
	ctx, cancel := context.WithTimeout(s.ctx, wait)
	defer cancel()
	return c.Call(ctx, verb, params, nil)
}
