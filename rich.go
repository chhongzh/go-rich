package rich

import (
	"github.com/chhongzh/go-rich/console"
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
	console.GetConsole().Print(objects...)
}

// Println is an alias for [Print].
func Println(objects ...any) {
	console.GetConsole().Println(objects...)
}

// PrintWith prints objects using the global console with the keyword
// arguments of Python's Console.print. Use the WithPrint* options, for
// example:
//
//	rich.PrintWith([]any{"Hello", "world"}, rich.WithPrintSep("-"))
func PrintWith(objects []any, opts ...core.PrintOption) {
	console.GetConsole().PrintWith(objects, opts...)
}

// printJSONConsoleOptions converts rich.print_json options into the
// Console.PrintJSON options used by the global console.
func printJSONConsoleOptions(opts []json.PrintJSONOption) []console.ConsolePrintJSONOption {
	options := json.DefaultPrintJSONOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return []console.ConsolePrintJSONOption{
		console.WithPrintJSONIndent(options.Indent),
		console.WithPrintJSONHighlight(options.Highlight),
		console.WithPrintJSONSkipKeys(options.SkipKeys),
		console.WithPrintJSONEnsureASCII(options.EnsureASCII),
		console.WithPrintJSONCheckCircular(options.CheckCircular),
		console.WithPrintJSONAllowNaN(options.AllowNaN),
		console.WithPrintJSONDefault(options.DefaultFn),
		console.WithPrintJSONSortKeys(options.SortKeys),
	}
}

// PrintJSON pretty prints a JSON string using the global console. It mirrors
// rich.print_json: the JSON is parsed and re-encoded with the requested
// indentation, highlighted with [JSONHighlighter] and printed without
// wrapping.
//
// Invalid JSON panics with a *[ConsoleError], matching Python's behaviour of
// raising an exception.
func PrintJSON(jsonText string, opts ...json.PrintJSONOption) {
	console.GetConsole().PrintJSON(jsonText, printJSONConsoleOptions(opts)...)
}

// PrintJSONData encodes data as JSON and pretty prints it using the global
// console. It is the Go counterpart of rich.print_json(data=...).
func PrintJSONData(data any, opts ...json.PrintJSONOption) {
	consoleOptions := append(printJSONConsoleOptions(opts), console.WithPrintJSONData(data))
	console.GetConsole().PrintJSON(nil, consoleOptions...)
}
