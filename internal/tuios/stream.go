package tuios

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Stream is a subscribe connection delivering event lines.
type Stream struct {
	conn net.Conn
	r    *bufio.Reader
}

type subscribeParams struct {
	Types   []string `json:"types,omitempty"`
	Session string   `json:"session,omitempty"`
}

// Subscribe opens its own connection, sends subscribe for types (and session
// when it is not empty, which otherwise means every session), and reads the
// reply. Events then come from Next.
func Subscribe(ctx context.Context, path string, types []string, session string) (*Stream, Live, error) {
	conn, err := dial(ctx, path)
	if err != nil {
		return nil, Live{}, err
	}
	s := &Stream{conn: conn, r: bufio.NewReader(conn)}
	live, err := s.handshake(ctx, types, session)
	if err != nil {
		_ = conn.Close()
		return nil, Live{}, err
	}
	return s, live, nil
}

func (s *Stream) handshake(ctx context.Context, types []string, session string) (Live, error) {
	deadline, _ := ctx.Deadline()
	if err := s.conn.SetDeadline(deadline); err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { expire(s.conn) })
	defer stop()
	line, err := json.Marshal(request{ID: 1, Verb: "subscribe", Params: subscribeParams{Types: types, Session: session}})
	if err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: %w", err)
	}
	if _, werr := s.conn.Write(append(line, '\n')); werr != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: %w", werr)
	}
	reply, err := readLine(s.r)
	if err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: %w", err)
	}
	var resp response
	if err := json.Unmarshal(reply, &resp); err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: decode response: %w", err)
	}
	if resp.Error != nil {
		return Live{}, resp.Error
	}
	var live Live
	if err := json.Unmarshal(resp.Result, &live); err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: decode result: %w", err)
	}
	if err := s.conn.SetDeadline(time.Time{}); err != nil {
		return Live{}, fmt.Errorf("tuios: subscribe: %w", err)
	}
	return live, nil
}

// Next blocks for the next event line. It returns an error once the
// connection ends or is closed.
func (s *Stream) Next() (Event, error) {
	line, err := readLine(s.r)
	if err != nil {
		return Event{}, fmt.Errorf("tuios: event stream: %w", err)
	}
	var ev Event
	if err := json.Unmarshal(line, &ev); err != nil {
		return Event{}, fmt.Errorf("tuios: event stream: decode: %w", err)
	}
	return ev, nil
}

// Close closes the connection, which unblocks a pending Next.
func (s *Stream) Close() error {
	if err := s.conn.Close(); err != nil {
		return fmt.Errorf("tuios: close: %w", err)
	}
	return nil
}
