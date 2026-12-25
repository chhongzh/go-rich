package console

import (
	"sync"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/json"
)

// Version is the version of rich this port is based on (the version declared
// in ref/rich/pyproject.toml). Upstream rich 15.1.0 no longer exposes
// rich.__version__, but the constant is provided for callers which want to
// report the ported version.
const Version = "15.1.0"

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
//	console.PrintWith([]any{"Hello", "world"}, core.WithPrintSep("-"))
func PrintWith(objects []any, opts ...core.PrintOption) {
	GetConsole().PrintWith(objects, opts...)
}

// printJSONConsoleOptions converts rich.print_json options into the
// Console.PrintJSON options used by the global console.
func printJSONConsoleOptions(opts []json.PrintJSONOption) []ConsolePrintJSONOption {
	options := json.DefaultPrintJSONOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return []ConsolePrintJSONOption{
		WithPrintJSONIndent(options.Indent),
		WithPrintJSONHighlight(options.Highlight),
		WithPrintJSONSkipKeys(options.SkipKeys),
		WithPrintJSONEnsureASCII(options.EnsureASCII),
		WithPrintJSONCheckCircular(options.CheckCircular),
		WithPrintJSONAllowNaN(options.AllowNaN),
		WithPrintJSONDefault(options.DefaultFn),
		WithPrintJSONSortKeys(options.SortKeys),
	}
}

// PrintJSON pretty prints a JSON string using the global console. It mirrors
// rich.print_json: the JSON is parsed and re-encoded with the requested
// indentation, highlighted with [core.JSONHighlighter] and printed without
// wrapping.
//
// Invalid JSON panics with a *[core.ConsoleError], matching Python's behaviour
// of raising an exception.
func PrintJSON(jsonText string, opts ...json.PrintJSONOption) {
	GetConsole().PrintJSON(jsonText, printJSONConsoleOptions(opts)...)
}

// PrintJSONData encodes data as JSON and pretty prints it using the global
// console. It is the Go counterpart of rich.print_json(data=...).
func PrintJSONData(data any, opts ...json.PrintJSONOption) {
	consoleOptions := append(printJSONConsoleOptions(opts), WithPrintJSONData(data))
	GetConsole().PrintJSON(nil, consoleOptions...)
}

// globalConsole is the global console used by [Print] and friends. It is
// lazily created by [GetConsole] and protected by globalConsoleMu.
var (
	GlobalConsoleMu sync.Mutex
	GlobalConsole   *Console
)

// GetConsole returns the global Console instance used by the package-level
// functions when no console is supplied explicitly. It mirrors
// rich.get_console and is safe for concurrent use.
func GetConsole() *Console {
	GlobalConsoleMu.Lock()
	defer GlobalConsoleMu.Unlock()
	if GlobalConsole == nil {
		GlobalConsole = NewConsole()
	}
	return GlobalConsole
}

// Reconfigure replaces the configuration of the global console with a new
// Console created from the given options. It mirrors rich.reconfigure, which
// creates a replacement Console and copies its state on to the existing
// global instance so that references previously obtained from [GetConsole]
// observe the new configuration.
func Reconfigure(opts ...ConsoleOption) {
	replacement := NewConsole(opts...)
	GlobalConsoleMu.Lock()
	defer GlobalConsoleMu.Unlock()
	if GlobalConsole == nil {
		GlobalConsole = replacement
		return
	}
	GlobalConsole.reconfigureFrom(replacement)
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
