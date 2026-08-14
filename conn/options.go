package conn

import "time"

const (
	defaultDialTimeout  = 10 * time.Second
	defaultWriteTimeout = 10 * time.Second
	defaultReadTimeout  = 0 // 0 means no timeout
)

type options struct {
	dialTimeout  time.Duration
	writeTimeout time.Duration
	readTimeout  time.Duration
}

type Option func(*options)

func WithDialTimeout(d time.Duration) Option {
	return func(o *options) { o.dialTimeout = d }
}

func WithWriteTimeout(d time.Duration) Option {
	return func(o *options) { o.writeTimeout = d }
}

func WithReadTimeout(d time.Duration) Option {
	return func(o *options) { o.readTimeout = d }
}

func defaultOptions() *options {
	return &options{
		dialTimeout:  defaultDialTimeout,
		writeTimeout: defaultWriteTimeout,
		readTimeout:  defaultReadTimeout,
	}
}
