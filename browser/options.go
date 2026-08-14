package browser

import (
	"time"

	"github.com/rongchenglong21-lang/cdpgo/conn"
	"github.com/rongchenglong21-lang/cdpgo/protocol"
)

const (
	defaultHTTPTimeout = 10 * time.Second
)

type options struct {
	httpTimeout time.Duration
	connOpts    []conn.Option
	sessionOpts []protocol.SessionOption
}

// Option configures browser attach behavior.
type Option func(*options)

// WithHTTPTimeout sets the timeout for HTTP requests to the debug endpoint.
func WithHTTPTimeout(d time.Duration) Option {
	return func(o *options) { o.httpTimeout = d }
}

// WithConnOptions sets WebSocket connection options (dial timeout, read/write timeout, etc.).
func WithConnOptions(opts ...conn.Option) Option {
	return func(o *options) { o.connOpts = opts }
}

// WithSessionOptions sets CDP session options (call timeout, etc.).
func WithSessionOptions(opts ...protocol.SessionOption) Option {
	return func(o *options) { o.sessionOpts = opts }
}

func defaultOptions() *options {
	return &options{
		httpTimeout: defaultHTTPTimeout,
	}
}
