// Port of ref/rich/examples/log.py, rewritten for Go's log/slog.
//
// Shows a rich Console-backed slog.Handler: time, level, highlighted message,
// caller source location and structured attributes are laid out with the
// console theme. Structured attributes and groups are rendered as styled
// key=value pairs after the message.
package main

import (
	"log/slog"
	"time"

	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richslog "github.com/chhongzh/go-rich/slog"
	richstyle "github.com/chhongzh/go-rich/style"
)

func main() {
	requestHighlighter := richcore.NewRegexHighlighter(
		[]string{
			`^(?P<protocol>\w+) (?P<method>\w+) (?P<path>\S+) (?P<result>\w+) (?P<stats>\[.+\])$`,
			`\/(?P<filename>\w+\..{3,4})`,
		},
		"req.",
	)

	theme := richstyle.NewTheme(map[string]string{
		"req.protocol": "dim bold green",
		"req.method":   "bold cyan",
		"req.path":     "magenta",
		"req.filename": "bright_magenta",
		"req.result":   "yellow",
		"req.stats":    "dim",
	})
	console := richconsole.NewConsole(richconsole.WithTheme(theme))

	// Log through log/slog: SlogHandler prints to the rich console with the
	// time, level, highlighted message, source location and attributes.
	// Keyword highlighting is disabled so the custom request highlighter
	// controls the styling of HTTP method names.
	logger := slog.New(richslog.NewSlogHandler(console,
		richslog.WithSlogTimeFormat(time.TimeOnly),
		richslog.WithSlogHighlighter(requestHighlighter),
		richslog.WithSlogKeywords(),
	))

	logger.Info("Server starting...")
	logger.Info("Serving on http://127.0.0.1:8000")

	time.Sleep(1100 * time.Millisecond)

	// Logger.With binds attributes that are rendered on every record from the
	// derived logger; the original logger is unchanged.
	requests := logger.With(slog.String("client", "127.0.0.1:59076"))
	requests.Info("HTTP GET /foo/bar/baz/egg.html 200 [0.57, 127.0.0.1:59076]")
	requests.Info("HTTP GET /foo/bar/baz/background.jpg 200 [0.57, 127.0.0.1:59076]")

	// Groups nest attributes under dotted keys, with values styled by kind.
	logger.Warn("request slow",
		slog.Group("request",
			slog.String("method", "GET"),
			slog.String("path", "/foo/bar/baz/background.jpg"),
			slog.Int("status", 200),
			slog.Duration("elapsed", 570*time.Millisecond),
			slog.Bool("cached", false),
		),
	)

	// Multi-line structured data is still best printed through Console.LogWith,
	// which pretty prints nested values.
	console.LogWith([]any{
		"[b]JSON[/b] RPC [i]batch[/i]",
		[]any{
			map[string]any{
				"jsonrpc": "2.0",
				"method":  "sum",
				"params":  []any{1, 2, 4},
				"id":      "1",
			},
			map[string]any{
				"jsonrpc": "2.0",
				"method":  "notify_hello",
				"params":  []any{7},
			},
			map[string]any{
				"jsonrpc": "2.0",
				"method":  "subtract",
				"params":  []any{42, 23},
				"id":      "2",
			},
			map[string]any{"foo": "boo"},
			map[string]any{
				"jsonrpc": "2.0",
				"method":  "foo.get",
				"params": map[string]any{
					"name":     "myself",
					"enable":   false,
					"grommits": nil,
				},
				"id": "5",
			},
			map[string]any{
				"jsonrpc": "2.0",
				"method":  "get_data",
				"id":      "9",
			},
		},
	})
}
