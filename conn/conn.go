package conn

import (
	"errors"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var ErrClosed = errors.New("connection is closed")

// CdpConn represents a WebSocket connection to Chrome DevTools.
type CdpConn struct {
	ws     *websocket.Conn
	mu     sync.Mutex
	closed bool
	readMu sync.Mutex
	opts   *options
}

// Dial establishes a WebSocket connection to the given address.
func Dial(addr string, opts ...Option) (*CdpConn, error) {
	o := defaultOptions()
	for _, fn := range opts {
		fn(o)
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: o.dialTimeout,
	}
	ws, _, err := dialer.Dial(addr, http.Header{})
	if err != nil {
		return nil, err
	}

	return &CdpConn{
		ws:   ws,
		opts: o,
	}, nil
}

// Send writes a message to the WebSocket connection.
func (c *CdpConn) Send(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrClosed
	}

	if c.opts.writeTimeout > 0 {
		if err := c.ws.SetWriteDeadline(deadlineFromDuration(c.opts.writeTimeout)); err != nil {
			return err
		}
	}
	return c.ws.WriteMessage(websocket.TextMessage, data)
}

// Recv reads a message from the WebSocket connection (blocking).
func (c *CdpConn) Recv() ([]byte, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	if c.isClosed() {
		return nil, ErrClosed
	}

	if c.opts.readTimeout > 0 {
		if err := c.ws.SetReadDeadline(deadlineFromDuration(c.opts.readTimeout)); err != nil {
			return nil, err
		}
	}

	_, data, err := c.ws.ReadMessage()
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Close closes the WebSocket connection.
func (c *CdpConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}
	c.closed = true
	return c.ws.Close()
}

func (c *CdpConn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}
