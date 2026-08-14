package assistant

import "time"

// FetchOptions configures markdown extraction behavior.
type FetchOptions struct {
	Timeout   time.Duration // page load timeout, default 30s
	WaitReady string        // optional CSS selector to wait for before extracting
}

// FetchOption applies a configuration to FetchOptions.
type FetchOption func(*FetchOptions)

func WithFetchTimeout(d time.Duration) FetchOption {
	return func(o *FetchOptions) { o.Timeout = d }
}

func WithWaitReady(selector string) FetchOption {
	return func(o *FetchOptions) { o.WaitReady = selector }
}

func defaultFetchOptions() FetchOptions {
	return FetchOptions{
		Timeout: 30 * time.Second,
	}
}
