package tuios

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

// maxLine caps one line read from the daemon.
const maxLine = 12 << 20

// errLineTooLong reports a line over maxLine.
var errLineTooLong = errors.New("tuios: line over the size cap")

var (
	// errIDMismatch reports a response that answers another request.
	errIDMismatch = errors.New("response id does not match the request")
	// errBroken is what calls on a client fail with after an exchange failed.
	errBroken = errors.New("connection unusable after a failed call")
)

type request struct {
	ID     int64  `json:"id"`
	Verb   string `json:"verb"`
	Params any    `json:"params,omitempty"`
}

type response struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *Error          `json:"error"`
}

// Client is one connection to the daemon. Calls are serialized.
type Client struct {
	mu     sync.Mutex
	conn   net.Conn
	r      *bufio.Reader
	nextID int64
	broken error // set by the first failed exchange; the connection is closed
}

// expire fails any read or write pending on conn, as a canceled ctx must.
func expire(conn net.Conn) {
	if err := conn.SetDeadline(time.Unix(1, 0)); err != nil {
		_ = conn.Close()
	}
}

func dial(ctx context.Context, path string) (net.Conn, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, fmt.Errorf("tuios: dial: %w", err)
	}
	return conn, nil
}

// Dial connects to the daemon's socket at path.
func Dial(ctx context.Context, path string) (*Client, error) {
	conn, err := dial(ctx, path)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, r: bufio.NewReader(conn)}, nil
}

// DialHost is Dial, then open-host-connection: the client then speaks to the
// daemon of host. A failure closes the client; a refusal comes back as *Error.
func DialHost(ctx context.Context, path, host string) (*Client, error) {
	c, err := Dial(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := c.Call(ctx, "open-host-connection", map[string]any{"host": host}, nil); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

// Close closes the connection.
func (c *Client) Close() error {
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("tuios: close: %w", err)
	}
	return nil
}

// Call sends one verb and decodes the response's result into result (which
// may be nil). A daemon error comes back as *Error. ctx bounds the exchange
// through the connection's deadline.
func (c *Client) Call(ctx context.Context, verb string, params, result any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.broken != nil {
		return fmt.Errorf("tuios: %s: %w", verb, c.broken)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	resp, err := c.exchange(ctx, verb, params)
	if err != nil {
		// The connection may sit mid-exchange: a late reply or the rest of
		// an oversize line would answer the next call. Fail all later calls.
		c.broken = errBroken
		_ = c.conn.Close()
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	if resp.Error != nil {
		return resp.Error
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(resp.Result, result); err != nil {
		return fmt.Errorf("tuios: %s: decode result: %w", verb, err)
	}
	return nil
}

// exchange writes one request and reads its response line. Any error it
// returns leaves the connection in an unknown state.
func (c *Client) exchange(ctx context.Context, verb string, params any) (response, error) {
	var resp response
	deadline, _ := ctx.Deadline() // zero when there is none, which clears it
	if err := c.conn.SetDeadline(deadline); err != nil {
		return resp, fmt.Errorf("deadline: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { expire(c.conn) })
	defer stop()

	c.nextID++
	line, err := json.Marshal(request{ID: c.nextID, Verb: verb, Params: params})
	if err != nil {
		return resp, fmt.Errorf("encode request: %w", err)
	}
	if _, werr := c.conn.Write(append(line, '\n')); werr != nil {
		return resp, fmt.Errorf("write: %w", werr)
	}
	reply, err := readLine(c.r)
	if err != nil {
		return resp, err
	}
	if err := json.Unmarshal(reply, &resp); err != nil {
		return resp, fmt.Errorf("decode response: %w", err)
	}
	var id int64
	if err := json.Unmarshal(resp.ID, &id); err != nil || id != c.nextID {
		return resp, errIDMismatch
	}
	return resp, nil
}

// readLine reads one newline-terminated line, failing once it passes maxLine
// without ever holding more than about maxLine bytes.
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		chunk, err := r.ReadSlice('\n')
		if len(line)+len(chunk) > maxLine {
			return nil, errLineTooLong
		}
		line = append(line, chunk...)
		switch {
		case err == nil:
			return line, nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		default:
			return nil, fmt.Errorf("read line: %w", err)
		}
	}
}
