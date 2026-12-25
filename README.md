# go-rich

Go rewrite of Python [rich](https://github.com/Textualize/rich) (upstream `ref/rich`, git submodule).

- Module: `github.com/chhongzh/go-rich`. There is no root Go package: code is split into subpackages (`core`, `console`, `color`, `style`, `syntax`, `markdown`, `progress`, `traceback`, ...) with no compatibility facade or legacy render protocol. See [PACKAGES.md](PACKAGES.md) for the layout and dependency directions.
- Go-native APIs: generic methods/types (`FieldsOf[T]`, `Progress.AddTaskOf[T]`, `OrderedMap[K,V]`), `io/fs` helpers (`SyntaxFromFS` in `syntax`, `TextFromFS` in `core`, `MarkdownFromFS` in `markdown`), `log/slog` handler (`NewSlogHandler`), and Go-native tracebacks (`PanicError`, `Console.PrintPanic` / `Console.PrintError`).
- Go-native traceback design: `traceback` beautifies recovered Go panics (stack frames from `runtime/debug.Stack`) and Go errors (including `Unwrap` cause chains). It is intentionally not a Python exception port: there are no locals sections, exception groups, notes, Python exception types, or Python wording. `Console.PrintPanic`/`TryPrintPanic` and `Console.PrintError`/`TryPrintError` render through hooks registered by the `traceback` package.

## Build, test, lint

```bash
go build ./...
go test ./...
golangci-lint run ./...   # strict config in .golangci.yml; must report 0 issues
golangci-lint fmt         # gofmt + goimports + gci
go run ./examples/exception
go run ./examples/dynamic_progress -duration 1s
```

## Examples

`examples/` contains ports of `ref/rich/examples/*.py` as standalone `main` packages (`go run ./examples/<name>`); see [examples/README.md](examples/README.md).
