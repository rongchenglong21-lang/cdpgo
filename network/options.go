package network

const defaultBufferSize = 64

type options struct {
	bufferSize int
}

// Option configures the network listener.
type Option func(*options)

// WithBufferSize sets the channel buffer size.
func WithBufferSize(size int) Option {
	return func(o *options) { o.bufferSize = size }
}

func defaultOpts() *options {
	return &options{
		bufferSize: defaultBufferSize,
	}
}
