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

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	deadline, _ := ctx.Deadline() // zero when there is none, which clears it
	if err := c.conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	stop := context.AfterFunc(ctx, func() { expire(c.conn) })
	defer stop()

	c.nextID++
	line, err := json.Marshal(request{ID: c.nextID, Verb: verb, Params: params})
	if err != nil {
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	if _, werr := c.conn.Write(append(line, '\n')); werr != nil {
		return fmt.Errorf("tuios: %s: %w", verb, werr)
	}
	reply, err := readLine(c.r)
	if err != nil {
		return fmt.Errorf("tuios: %s: %w", verb, err)
	}
	var resp response
	if err := json.Unmarshal(reply, &resp); err != nil {
		return fmt.Errorf("tuios: %s: decode response: %w", verb, err)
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
