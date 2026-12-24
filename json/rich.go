package json

// PrintJSONOption configures [PrintJSON] and [PrintJSONData], standing in for
// the keyword arguments of rich.print_json.
type PrintJSONOption func(*PrintJSONOptions)

type PrintJSONOptions struct {
	Indent        any
	Highlight     bool
	SkipKeys      bool
	EnsureASCII   bool
	CheckCircular bool
	AllowNaN      bool
	DefaultFn     func(any) any
	SortKeys      bool
}

func DefaultPrintJSONOptions() PrintJSONOptions {
	return PrintJSONOptions{
		Indent:        2,
		Highlight:     true,
		CheckCircular: true,
		AllowNaN:      true,
	}
}

// WithJSONIndent sets the indentation (Python's indent argument, default 2):
// nil produces compact output, an int is the number of spaces (negative
// values behave like 0, producing newlines without indentation) and a string
// is used as the indent unit.
func WithJSONIndent(indent any) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.Indent = indent }
}

// WithJSONHighlight enables or disables JSON syntax highlighting (default
// true).
func WithJSONHighlight(highlight bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.Highlight = highlight }
}

// WithJSONSkipKeys skips object keys that are not basic types (Python's
// skip_keys argument).
func WithJSONSkipKeys(skipKeys bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.SkipKeys = skipKeys }
}

// WithJSONEnsureASCII escapes all non-ASCII characters as \uXXXX escapes
// (Python's ensure_ascii, default false).
func WithJSONEnsureASCII(ensureASCII bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.EnsureASCII = ensureASCII }
}

// WithJSONCheckCircular enables circular reference checking (Python's
// check_circular, default true).
func WithJSONCheckCircular(checkCircular bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.CheckCircular = checkCircular }
}

// WithJSONAllowNaN allows NaN and Infinity values (Python's allow_nan, default
// true).
func WithJSONAllowNaN(allowNaN bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.AllowNaN = allowNaN }
}

// WithJSONDefault sets a function which converts values that cannot be
// encoded as JSON (Python's default argument).
func WithJSONDefault(defaultFn func(any) any) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.DefaultFn = defaultFn }
}

// WithJSONSortKeys requests sorted object keys (Python's sort_keys, default
// false). Go maps are always encoded with sorted keys because Go map
// iteration order is unspecified.
func WithJSONSortKeys(sortKeys bool) PrintJSONOption {
	return func(options *PrintJSONOptions) { options.SortKeys = sortKeys }
}
