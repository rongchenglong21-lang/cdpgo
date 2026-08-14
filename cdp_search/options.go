package cdp_search

import (
	"fmt"
	"math/rand/v2"
	"time"
)

// SearchOptions configures search behavior.
type SearchOptions struct {
	MaxResults   int
	MaxPages     int
	Timeout      time.Duration
	Logger       Logger
	DelayMin     time.Duration
	DelayMax     time.Duration
	PageDelayMin time.Duration
	PageDelayMax time.Duration
	Done         <-chan struct{} // optional: closed to cancel delays early
}

// SearchOption applies a configuration to SearchOptions.
type SearchOption func(*SearchOptions)

func WithMaxResults(n int) SearchOption        { return func(o *SearchOptions) { o.MaxResults = n } }
func WithMaxPages(n int) SearchOption          { return func(o *SearchOptions) { o.MaxPages = n } }
func WithTimeout(d time.Duration) SearchOption { return func(o *SearchOptions) { o.Timeout = d } }
func WithLogger(l Logger) SearchOption         { return func(o *SearchOptions) { o.Logger = l } }

func WithDelay(min, max time.Duration) SearchOption {
	return func(o *SearchOptions) { o.DelayMin = min; o.DelayMax = max }
}

func WithPageDelay(min, max time.Duration) SearchOption {
	return func(o *SearchOptions) { o.PageDelayMin = min; o.PageDelayMax = max }
}

// WithDone sets a channel that, when closed, cancels delays and stops the search early.
func WithDone(done <-chan struct{}) SearchOption {
	return func(o *SearchOptions) { o.Done = done }
}

// DefaultOptions returns SearchOptions with sensible defaults.
func DefaultOptions() SearchOptions {
	return SearchOptions{
		MaxResults: 30,
		MaxPages:   3,
		Timeout:    30 * time.Second,
		Logger:     NopLogger(),
	}
}

// ApplyOptions applies option functions to default options.
func ApplyOptions(opts []SearchOption) SearchOptions {
	o := DefaultOptions()
	for _, fn := range opts {
		fn(&o)
	}
	return o
}

// Validate verifies that search options are safe to execute.
func (o SearchOptions) Validate() error {
	if o.MaxResults <= 0 {
		return fmt.Errorf("max results must be positive")
	}
	if o.MaxPages <= 0 {
		return fmt.Errorf("max pages must be positive")
	}
	if o.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if o.Logger == nil {
		return fmt.Errorf("logger must not be nil")
	}
	for name, pair := range map[string][2]time.Duration{
		"delay":      {o.DelayMin, o.DelayMax},
		"page delay": {o.PageDelayMin, o.PageDelayMax},
	} {
		if pair[0] < 0 || pair[1] < 0 || pair[0] > pair[1] {
			return fmt.Errorf("%s range is invalid", name)
		}
	}
	return nil
}

// RandomDelay sleeps for a random duration in [min, max).
// If done is non-nil and closed, the delay is cancelled early.
func RandomDelay(min, max time.Duration, done <-chan struct{}) {
	if min < 0 || min >= max || max <= 0 {
		return
	}
	d := min + time.Duration(rand.Int64N(int64(max-min)))
	if done == nil {
		time.Sleep(d)
		return
	}
	select {
	case <-time.After(d):
	case <-done:
	}
}
