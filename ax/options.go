package ax

// Option configures accessibility tree retrieval.
type Option func(*options)

type options struct {
	filter bool
	depth  int // 0 means unlimited
}

func defaultOptions() *options {
	return &options{
		filter: true,
		depth:  0,
	}
}

// WithFilter enables or disables node filtering. When enabled (default),
// ignored nodes and nodes without meaningful content are removed from the tree.
func WithFilter(enable bool) Option {
	return func(o *options) { o.filter = enable }
}

// WithMaxDepth limits the tree depth. 0 means unlimited (default).
func WithMaxDepth(depth int) Option {
	return func(o *options) { o.depth = depth }
}

// FormatOption configures text formatting.
type FormatOption func(*formatOptions)

type formatOptions struct {
	indent  string
	maxLen  int // max name/value length, 0 means unlimited
	nodeIDs bool
}

func defaultFormatOptions() *formatOptions {
	return &formatOptions{
		indent: "  ",
		maxLen: 0,
	}
}

// WithIndent sets the indentation string (default "  ").
func WithIndent(indent string) FormatOption {
	return func(o *formatOptions) { o.indent = indent }
}

// WithMaxLength truncates name/value strings longer than n characters. 0 means unlimited.
func WithMaxLength(n int) FormatOption {
	return func(o *formatOptions) { o.maxLen = n }
}

// WithNodeIDs includes BackendNodeID (as ref=N) in the formatted output,
// useful for LLM agents that need to reference specific elements.
func WithNodeIDs(enable bool) FormatOption {
	return func(o *formatOptions) { o.nodeIDs = enable }
}
