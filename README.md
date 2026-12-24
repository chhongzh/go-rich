# go-rich

Go rewrite of Python [rich](https://github.com/Textualize/rich) (upstream `ref/rich`, git submodule).

- Module: `github.com/chhongzh/go-rich`; root package `rich` is a compatibility facade.
- Subpackages mirror upstream modules (`color`, `style`, `core`, `console`, `syntax`, `markdown`, `progress`, `traceback`, ...). See [PACKAGES.md](PACKAGES.md) for the package DAG and mapping.
- Go-native APIs: generic methods/types (`FieldsOf[T]`, `Progress.AddTaskOf[T]`, `OrderedMap[K,V]`), `io/fs` helpers (`SyntaxFromFS`, `TextFromFS`, `MarkdownFromFS`), `log/slog` handler (`NewSlogHandler`), panic-aware tracebacks (`PanicError`, `PrintException`).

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
