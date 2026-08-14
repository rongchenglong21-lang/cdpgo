package tab

import "time"

const (
	defaultWaitLoadTimeout = 30 * time.Second
	defaultHTTPTimeout     = 10 * time.Second
)

type tabOptions struct {
	waitLoadTimeout time.Duration
	httpTimeout     time.Duration
}

// Option configures tab operations.
type Option func(*tabOptions)

// WithWaitLoadTimeout sets the timeout for WaitLoad.
func WithWaitLoadTimeout(d time.Duration) Option {
	return func(o *tabOptions) { o.waitLoadTimeout = d }
}

// WithHTTPTimeout sets the timeout for HTTP requests (e.g., List).
func WithHTTPTimeout(d time.Duration) Option {
	return func(o *tabOptions) { o.httpTimeout = d }
}

func defaultTabOptions() *tabOptions {
	return &tabOptions{
		waitLoadTimeout: defaultWaitLoadTimeout,
		httpTimeout:     defaultHTTPTimeout,
	}
}
