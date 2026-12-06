package ipc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
)

// ErrClosed is returned by Call when the connection to the daemon ends
// before the response arrives.
var ErrClosed = errors.New("connection to the daemon closed")

type Client struct {
	conn      net.Conn
	enc       *json.Encoder
	dec       *json.Decoder
	mu        sync.Mutex
	nextID    int
	pending   map[int]chan Response
	pendingMu sync.Mutex
	Events    chan Event
	done      chan struct{}
	closeOnce sync.Once
	readErr   error // Written before done is closed; read only after done closes.
}

func Dial(socketPath string) (*Client, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, err
	}
	c := &Client{
		conn:    conn,
		enc:     json.NewEncoder(conn),
		dec:     json.NewDecoder(conn),
		pending: make(map[int]chan Response),
		Events:  make(chan Event, 128),
		done:    make(chan struct{}),
	}
	go c.readLoop()
	return c, nil
}

func (c *Client) readLoop() {
	defer close(c.done)
	defer c.Close()
	for {
		var msg json.RawMessage
		if err := c.dec.Decode(&msg); err != nil {
			if !errors.Is(err, io.EOF) {
				c.readErr = err
			}
			return
		}
		var evt Event
		if json.Unmarshal(msg, &evt) == nil && evt.Event != "" {
			select {
			case c.Events <- evt:
			default:
			}
			continue
		}
		var resp Response
		if json.Unmarshal(msg, &resp) == nil {
			c.pendingMu.Lock()
			ch, ok := c.pending[resp.ID]
			c.pendingMu.Unlock()
			if ok {
				ch <- resp
			}
		}
	}
}

func (c *Client) nextRequestID() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	return c.nextID
}

func (c *Client) Call(method string, params, result any) error {
	id := c.nextRequestID()

	var paramsBytes json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("marshal params: %w", err)
		}
		paramsBytes = b
	}

	ch := make(chan Response, 1)
	c.pendingMu.Lock()
	c.pending[id] = ch
	c.pendingMu.Unlock()

	defer func() {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
	}()

	req := Request{ID: id, Method: method, Params: paramsBytes}
	err := func() error {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.enc.Encode(req)
	}()
	if err != nil {
		return fmt.Errorf("%w: write request: %w", ErrClosed, err)
	}

	var resp Response
	select {
	case resp = <-ch:
	case <-c.done:
		// The read loop has ended, so no response can arrive. One that
		// arrived just before it ended is still honored.
		select {
		case resp = <-ch:
		default:
			if c.readErr != nil {
				return fmt.Errorf("%w: read response: %w", ErrClosed, c.readErr)
			}
			return ErrClosed
		}
	}
	if resp.Error != "" {
		return fmt.Errorf("%s", resp.Error)
	}
	if result != nil && len(resp.Result) > 0 {
		if err := json.Unmarshal(resp.Result, result); err != nil {
			return fmt.Errorf("unmarshal result: %w", err)
		}
	}
	return nil
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		c.conn.Close()
	})
}
