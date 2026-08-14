package protocol

import "time"

const (
	defaultCallTimeout = 30 * time.Second
)

type sessionOptions struct {
	callTimeout time.Duration
}

// SessionOption configures a CdpSession.
type SessionOption func(*sessionOptions)

// WithCallTimeout sets the timeout for a single Call.
func WithCallTimeout(d time.Duration) SessionOption {
	return func(o *sessionOptions) { o.callTimeout = d }
}

func defaultSessionOptions() *sessionOptions {
	return &sessionOptions{
		callTimeout: defaultCallTimeout,
	}
}
