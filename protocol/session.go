package protocol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rongchenglong21-lang/cdpgo/conn"
)

// CdpEventHandler handles a CDP event.
type CdpEventHandler func(params json.RawMessage)

type listenerEntry struct {
	id        uint64
	sessionID string // non-empty: only dispatch when event sessionId matches (flatten CDP)
	handler   CdpEventHandler
}

// CdpSession manages message sending/receiving over a CDP connection.
type CdpSession struct {
	conn       *conn.CdpConn
	nextID     atomic.Int64
	nextListID atomic.Uint64
	pending    map[int64]chan *CdpResponse
	listeners  map[string][]listenerEntry
	mu         sync.RWMutex
	opts       *sessionOptions
	done       chan struct{}
	closeOnce  sync.Once
	errMu      sync.RWMutex
	err        error
}

// NewCdpSession creates a session on top of an existing connection.
func NewCdpSession(c *conn.CdpConn, opts ...SessionOption) *CdpSession {
	o := defaultSessionOptions()
	for _, fn := range opts {
		fn(o)
	}
	return &CdpSession{
		conn:      c,
		pending:   make(map[int64]chan *CdpResponse),
		listeners: make(map[string][]listenerEntry),
		opts:      o,
		done:      make(chan struct{}),
	}
}

// Call sends a CDP command and waits for the response.
func (s *CdpSession) Call(method string, params any) (json.RawMessage, error) {
	return s.CallWithSession("", method, params)
}

// CallContext sends a browser-scoped CDP command with a caller-owned deadline.
func (s *CdpSession) CallContext(ctx context.Context, method string, params any) (json.RawMessage, error) {
	return s.CallWithSessionContext(ctx, "", method, params)
}

// CallWithSession sends a CDP command under a specific sessionId.
func (s *CdpSession) CallWithSession(sessionID, method string, params any) (json.RawMessage, error) {
	return s.CallWithSessionContext(context.Background(), sessionID, method, params)
}

// CallWithSessionContext sends a CDP command and lets the caller's deadline
// stop waiting for the response. Once Send succeeds, a context cancellation is
// necessarily an indeterminate transport result: Chrome may already have
// received and executed the command.
func (s *CdpSession) CallWithSessionContext(ctx context.Context, sessionID, method string, params any) (json.RawMessage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	id := s.nextID.Add(1)

	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		rawParams = b
	}

	req := CdpRequest{
		ID:        id,
		Method:    method,
		Params:    rawParams,
		SessionID: sessionID,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	ch := make(chan *CdpResponse, 1)
	s.mu.Lock()
	s.pending[id] = ch
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
	}()

	// Check if session is already closed before sending.
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.done:
		return nil, conn.ErrClosed
	default:
	}

	if err := s.conn.Send(data); err != nil {
		if errors.Is(err, conn.ErrClosed) {
			return nil, conn.ErrClosed
		}
		return nil, fmt.Errorf("send: %w", err)
	}

	timer := time.NewTimer(s.opts.callTimeout)
	defer timer.Stop()

	select {
	case resp := <-ch:
		if resp == nil {
			// Channel was closed by readLoop due to connection error.
			return nil, conn.ErrClosed
		}
		if resp.Error != nil {
			return nil, resp.Error
		}
		return resp.Result, nil
	case <-timer.C:
		return nil, ErrTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.done:
		return nil, conn.ErrClosed
	}
}

// CallAsyncWithSession sends a CDP command without waiting for the response;
// the eventual response is discarded. The write happens synchronously on the
// caller's goroutine, so two successive sends from one goroutine are guaranteed
// to reach Chrome in order. Use it for commands whose response may be deferred,
// e.g. Network.enable on a target frozen by waitForDebuggerOnStart whose
// (shared) renderer is stalled: send it async, then immediately send
// Runtime.runIfWaitingForDebugger — ordering guarantees enable is processed
// before the page runs, without blocking on the deferred ack.
func (s *CdpSession) CallAsyncWithSession(sessionID, method string, params any) error {
	id := s.nextID.Add(1)

	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return err
		}
		rawParams = b
	}

	req := CdpRequest{
		ID:        id,
		Method:    method,
		Params:    rawParams,
		SessionID: sessionID,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	select {
	case <-s.done:
		return conn.ErrClosed
	default:
	}

	if err := s.conn.Send(data); err != nil {
		if errors.Is(err, conn.ErrClosed) {
			return conn.ErrClosed
		}
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

// On registers an event listener for the given method on any session.
// It returns a function that removes the listener when called.
func (s *CdpSession) On(method string, handler CdpEventHandler) func() {
	return s.OnForSession("", method, handler)
}

// OnForSession registers a listener scoped to one CDP session (tab).
// When sessionID is non-empty, events from other tabs are ignored.
func (s *CdpSession) OnForSession(sessionID, method string, handler CdpEventHandler) func() {
	id := s.nextListID.Add(1)
	s.mu.Lock()
	s.listeners[method] = append(s.listeners[method], listenerEntry{
		id:        id,
		sessionID: sessionID,
		handler:   handler,
	})
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		entries := s.listeners[method]
		for i, e := range entries {
			if e.id == id {
				s.listeners[method] = append(entries[:i], entries[i+1:]...)
				return
			}
		}
	}
}

// Start begins the message read loop in a goroutine.
func (s *CdpSession) Start() {
	go s.readLoop()
}

// Close shuts down the session.
func (s *CdpSession) Close() error {
	s.closeOnce.Do(func() {
		close(s.done)
	})
	return s.conn.Close()
}

// Done returns a channel that is closed when the session is shut down.
func (s *CdpSession) Done() <-chan struct{} {
	return s.done
}

// Err returns the receive-loop error that closed the session.
// A caller-initiated Close returns nil.
func (s *CdpSession) Err() error {
	s.errMu.RLock()
	defer s.errMu.RUnlock()
	return s.err
}

func (s *CdpSession) setErr(err error) {
	s.errMu.Lock()
	if s.err == nil {
		s.err = err
	}
	s.errMu.Unlock()
}

// Conn returns the underlying connection.
func (s *CdpSession) Conn() *conn.CdpConn {
	return s.conn
}

func (s *CdpSession) readLoop() {
	for {
		select {
		case <-s.done:
			return
		default:
		}

		data, err := s.conn.Recv()
		if err != nil {
			// Connection closed or error — signal all pending callers and clean up.
			s.setErr(err)
			s.closeOnce.Do(func() {
				close(s.done)
			})
			s.mu.Lock()
			for id, ch := range s.pending {
				close(ch)
				delete(s.pending, id)
			}
			s.mu.Unlock()
			s.conn.Close()
			return
		}

		var msg rawMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		if msg.ID != nil {
			// This is a response.
			s.mu.RLock()
			ch, ok := s.pending[*msg.ID]
			s.mu.RUnlock()
			if ok {
				resp := &CdpResponse{
					ID:     *msg.ID,
					Result: msg.Result,
					Error:  msg.Error,
				}
				select {
				case ch <- resp:
				default:
				}
			}
		} else if msg.Method != "" {
			// This is an event.
			s.mu.RLock()
			entries := make([]listenerEntry, len(s.listeners[msg.Method]))
			copy(entries, s.listeners[msg.Method])
			s.mu.RUnlock()
			for _, e := range entries {
				if e.sessionID != "" && e.sessionID != msg.SessionID {
					continue
				}
				e.handler(msg.Params)
			}
		}
	}
}
