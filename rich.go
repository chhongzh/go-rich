package rich

// Port of rich/__init__.py.
//
// Python's package __init__ provides the module-level API: get_console(),
// reconfigure(), print(), print_json() and inspect(), backed by a lazily
// created global Console instance. This file provides the same API as
// package-level Go functions: [GetConsole], [Reconfigure], [Print],
// [PrintJSON] and [Inspect].

import "sync"

// Version is the version of rich this port is based on (the version declared
// in ref/rich/pyproject.toml). Upstream rich 15.1.0 no longer exposes
// rich.__version__, but the constant is provided for callers which want to
// report the ported version.
const Version = "15.1.0"

// globalConsole is the global console used by [Print] and friends. It is
// lazily created by [GetConsole] and protected by globalConsoleMu.
var (
	globalConsoleMu sync.Mutex
	globalConsole   *Console
)

// GetConsole returns the global Console instance used by the package-level
// functions when no console is supplied explicitly. It mirrors
// rich.get_console and is safe for concurrent use.
func GetConsole() *Console {
	globalConsoleMu.Lock()
	defer globalConsoleMu.Unlock()
	if globalConsole == nil {
		globalConsole = NewConsole()
	}
	return globalConsole
}

// Reconfigure replaces the configuration of the global console with a new
// Console created from the given options. It mirrors rich.reconfigure, which
// creates a replacement Console and copies its state on to the existing
// global instance so that references previously obtained from [GetConsole]
// observe the new configuration.
func Reconfigure(opts ...ConsoleOption) {
	replacement := NewConsole(opts...)
	globalConsoleMu.Lock()
	defer globalConsoleMu.Unlock()
	if globalConsole == nil {
		globalConsole = replacement
		return
	}
	globalConsole.reconfigureFrom(replacement)
}

// reconfigureFrom copies the state of other on to c, preserving only c's
// synchronization primitives. It is the Go equivalent of Python's
// `_console.__dict__ = new_console.__dict__`.
func (c *Console) reconfigureFrom(other *Console) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.File = other.File
	c.Stderr = other.Stderr
	c.Quiet = other.Quiet
	c.TabSize = other.TabSize
	c.SoftWrap = other.SoftWrap
	c.Record = other.Record
	c.Style = other.Style
	c.NoColor = other.NoColor
	c.Markup = other.Markup
	c.Emoji = other.Emoji
	c.EmojiVariant = other.EmojiVariant
	c.Highlight = other.Highlight
	c.Highlighter = other.Highlighter
	c.SafeBox = other.SafeBox
	c.LogTime = other.LogTime
	c.LogPath = other.LogPath
	c.LogTimeFormat = other.LogTimeFormat
	c.GetDatetime = other.GetDatetime
	c.GetTime = other.GetTime

	c.width = other.width
	c.height = other.height
	c.widthSet = other.widthSet
	c.heightSet = other.heightSet
	c.forceTerminal = other.forceTerminal
	c.legacyWindows = other.legacyWindows
	c.legacyWindowsSet = other.legacyWindowsSet
	c.colorSystem = other.colorSystem
	c.colorSystemSet = other.colorSystemSet
	c.noColorSet = other.noColorSet
	c.environ = other.environ
	c.forceInteractive = other.forceInteractive
	c.isJupyter = other.isJupyter

	// Runtime state (Python copies these through __dict__ as well).
	c.buffer = other.buffer
	c.bufferIndex = other.bufferIndex
	c.recordBuffer = other.recordBuffer
	c.altScreen = other.altScreen
	c.logRender = other.logRender
	c.renderHooks = other.renderHooks
	c.liveStack = other.liveStack

	c.themeMu.Lock()
	c.theme = other.theme
	c.themeStack = other.themeStack
	c.themeMu.Unlock()
}

// Print prints objects using the global console, like Python's built-in print
// as replaced by rich.print. Objects are separated by a space and the output
// ends with a newline. It mirrors rich.print with its default arguments.
func Print(objects ...any) {
	GetConsole().Print(objects...)
}

// Println is an alias for [Print].
func Println(objects ...any) {
	GetConsole().Println(objects...)
}

// PrintWith prints objects using the global console with the keyword
// arguments of Python's Console.print. Use the WithPrint* options, for
// example:
//
//	rich.PrintWith([]any{"Hello", "world"}, rich.WithPrintSep("-"))
func PrintWith(objects []any, opts ...PrintOption) {
	GetConsole().PrintWith(objects, opts...)
}

// PrintJSONOption configures [PrintJSON] and [PrintJSONData], standing in for
// the keyword arguments of rich.print_json.
type PrintJSONOption func(*printJSONOptions)

type printJSONOptions struct {
	indent        any
	highlight     bool
	skipKeys      bool
	ensureASCII   bool
	checkCircular bool
	allowNaN      bool
	defaultFn     func(any) any
	sortKeys      bool
}

func defaultPrintJSONOptions() printJSONOptions {
	return printJSONOptions{
		indent:        2,
		highlight:     true,
		checkCircular: true,
		allowNaN:      true,
	}
}

// WithJSONIndent sets the indentation (Python's indent argument, default 2):
// nil produces compact output, an int is the number of spaces (negative
// values behave like 0, producing newlines without indentation) and a string
// is used as the indent unit.
func WithJSONIndent(indent any) PrintJSONOption {
	return func(options *printJSONOptions) { options.indent = indent }
}

// WithJSONHighlight enables or disables JSON syntax highlighting (default
// true).
func WithJSONHighlight(highlight bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.highlight = highlight }
}

// WithJSONSkipKeys skips object keys that are not basic types (Python's
// skip_keys argument).
func WithJSONSkipKeys(skipKeys bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.skipKeys = skipKeys }
}

// WithJSONEnsureASCII escapes all non-ASCII characters as \uXXXX escapes
// (Python's ensure_ascii, default false).
func WithJSONEnsureASCII(ensureASCII bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.ensureASCII = ensureASCII }
}

// WithJSONCheckCircular enables circular reference checking (Python's
// check_circular, default true).
func WithJSONCheckCircular(checkCircular bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.checkCircular = checkCircular }
}

// WithJSONAllowNaN allows NaN and Infinity values (Python's allow_nan, default
// true).
func WithJSONAllowNaN(allowNaN bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.allowNaN = allowNaN }
}

// WithJSONDefault sets a function which converts values that cannot be
// encoded as JSON (Python's default argument).
func WithJSONDefault(defaultFn func(any) any) PrintJSONOption {
	return func(options *printJSONOptions) { options.defaultFn = defaultFn }
}

// WithJSONSortKeys requests sorted object keys (Python's sort_keys, default
// false). Go maps are always encoded with sorted keys because Go map
// iteration order is unspecified.
func WithJSONSortKeys(sortKeys bool) PrintJSONOption {
	return func(options *printJSONOptions) { options.sortKeys = sortKeys }
}

// printJSONConsoleOptions converts rich.print_json options into the
// Console.PrintJSON options used by the global console.
func printJSONConsoleOptions(opts []PrintJSONOption) []ConsolePrintJSONOption {
	options := defaultPrintJSONOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return []ConsolePrintJSONOption{
		WithPrintJSONIndent(options.indent),
		WithPrintJSONHighlight(options.highlight),
		WithPrintJSONSkipKeys(options.skipKeys),
		WithPrintJSONEnsureASCII(options.ensureASCII),
		WithPrintJSONCheckCircular(options.checkCircular),
		WithPrintJSONAllowNaN(options.allowNaN),
		WithPrintJSONDefault(options.defaultFn),
		WithPrintJSONSortKeys(options.sortKeys),
	}
}

// PrintJSON pretty prints a JSON string using the global console. It mirrors
// rich.print_json: the JSON is parsed and re-encoded with the requested
// indentation, highlighted with [JSONHighlighter] and printed without
// wrapping.
//
// Invalid JSON panics with a *[ConsoleError], matching Python's behaviour of
// raising an exception.
func PrintJSON(jsonText string, opts ...PrintJSONOption) {
	GetConsole().PrintJSON(jsonText, printJSONConsoleOptions(opts)...)
}

// PrintJSONData encodes data as JSON and pretty prints it using the global
// console. It is the Go counterpart of rich.print_json(data=...).
func PrintJSONData(data any, opts ...PrintJSONOption) {
	consoleOptions := append(printJSONConsoleOptions(opts), WithPrintJSONData(data))
	GetConsole().PrintJSON(nil, consoleOptions...)
}
