# go-rich

A Go port of [Rich](https://github.com/Textualize/rich): render rich text, tables, progress bars, Markdown, syntax-highlighted code and tracebacks in the terminal.

The port tracks upstream Rich 15.1.0 (`ref/rich`, a git submodule). Rendered output, wrapping, width measurement and style resolution are aligned with the Python implementation.

## Install

Requires Go 1.27.5 or newer.

```bash
go get github.com/chhongzh/go-rich@latest
```

There is no root Go package. Every API lives in a subpackage (`console`, `core`, `style`, `markdown`, `syntax`, `table`, `panel`, `progress`, `traceback`, ...); import the subpackage you need directly.

## Quick start

```go
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richpanel "github.com/chhongzh/go-rich/panel"
)

func main() {
	richconsole.Print(richpanel.NewPanel(
		"[bold magenta]Hello[/] from [green]go-rich[/]",
		richpanel.WithPanelTitle("go-rich"),
	))
}
```

Renderables implement `core.Renderable`. A `console.Console` renders them, measures them and handles terminal width, color systems, markup, highlighting and export (text, HTML, SVG). Tables, Markdown, syntax highlighting, progress bars, live displays, trees, JSON, pretty-printing, inspect, logging and tracebacks all build on that core.

## Packages

- `console`: `Console`, global console helpers (`Print`, `PrintJSON`, `GetConsole`), status, logging and traceback output.
- `core`: rendering protocol (`Renderable`, `Measurable`), `Segment`, `Text`, markup, emoji, control codes, measurement.
- `style`, `color`, `box`, `cells`, `geometry`: styles, colors, box drawing, cell width, geometry types.
- `table`, `panel`, `columns`, `align`, `padding`, `rule`, `bar`, `tree`, `layout`, `constrain`: renderables.
- `markdown`, `syntax`, `json`, `pretty`, `inspect`, `filesize`, `jupyter`, `exportformat`: content renderers and helpers.
- `progress`, `live`, `spinner`, `prompt`, `screen`: dynamic terminal output and interaction.
- `traceback`: Go-native panic and error tracebacks.
- `slog`: a `log/slog` handler backed by a `Console`.

See [PACKAGES.md](PACKAGES.md) for the full package map, the rendering protocol and dependency directions.

## Go-native APIs

- `log/slog`: `slog.NewSlogHandler(console, ...)` and `slog.NewSlogLogger(...)` render structured logs with Rich styles.
- `io/fs`: `core.TextFromFS`, `syntax.SyntaxFromFS` and `markdown.MarkdownFromFS` accept any `fs.FS`.
- Generics: `fields.FieldsOf[T]`, `(*progress.Progress).AddTaskOf[T]` and `pretty.OrderedMap[K, V]`.
- Tracebacks: `console.PrintPanic` and `console.PrintError` beautify Go panics and `Unwrap` cause chains. There is no Python exception model.

## Examples

[examples/](examples/) ports every program from `ref/rich/examples` as a standalone `main` package:

```bash
go run ./examples/table
go run ./examples/exception
go run ./examples/dynamic_progress -duration 1s
```

See [examples/README.md](examples/README.md) for the mapping to the Python originals.

## Development

```bash
go build ./...
go test ./...
golangci-lint run ./...   # strict config in .golangci.yml; must report 0 issues
golangci-lint fmt         # gofmt + goimports + gci
```

## License

MIT. Rich is a separate project by Textualize, also licensed under the MIT License.
