# Go 重写 Rich (Textualize/rich)

本仓库用 Go 语言重写 Python 库 [rich](https://github.com/Textualize/rich)。
上游源码已克隆到 `ref/rich/`（版本见 `ref/rich/pyproject.toml`，当前 15.1.0）。

## 硬性要求

1. 在不破坏 Go best practice 的情况下，尽可能还原 Python rich 的 API（类型、方法、参数语义、默认值）。
2. 功能要 100% 一模一样（ANSI 输出、换行、宽度/裁剪、样式叠加、渲染结果与 Python rich 对齐）。
3. 尽可能并优先使用 dynamic workflow：先并行还原各模块，再统一用 workflow 做测试与对照验证。
4. 尽可能高的测试覆盖率（目标 >= 90%）。
5. example 也要还原（`ref/rich/examples` 下的示例对应到 `examples/`）。
6. 库是给 Go 设计的，不保留 Python 兼容层或只在解释型语言中有意义的概念（异常类型/局部变量捕获等）；traceback 只做 Go panic stack trace 与 error 美化。

## 参考与验证

- `ref/rich/rich/`：上游 Python 源码，是渲染行为的权威。
- `ref/rich/tests/`：上游测试，作为渲染行为基准。
- 如需 oracle 对照，可直接运行 `ref/rich` 下的 Python 代码生成期望输出（Python 依赖 markdown-it-py / pygments）。
- 克隆上游仓库时使用代理：`http://127.0.0.1:7897`。

## 工程约定

- Go module：`github.com/chhongzh/go-rich`；没有根 Go 包，所有代码位于子包中，包布局见 `PACKAGES.md`。
- 每个 Python 模块对应子包中的一个 Go 文件（如 `console.py` -> `console/console.go`，`_wrap.py` -> `cells/wrap.go`）。
- 导出标识符尽量与 Python 公共 API 同名（PascalCase）；私有实现保持未导出。
- 优先使用标准库；非必要不引入第三方依赖。
- 测试：`go test ./...`；覆盖率：`go test ./... -coverprofile=cover.out`。
- 示例：`examples/` 下每个示例为独立 `main` 包，可直接 `go run ./examples/<name>`。
- Lint（严格约束）：`golangci-lint run ./...` 必须 0 issues；格式化用 `golangci-lint fmt`。配置见 `.golangci.yml`，仅允许对 API 兼容/有意语义使用带理由的 `//nolint`。
- 包布局：已拆为多个子包，见 `PACKAGES.md`；根包 `rich` 及兼容 facade/旧渲染协议已删除，子包之间不得形成循环依赖。

## Go 原生 Traceback（`traceback`、`console`）

- `traceback.Frame{Filename, Lineno, Name}`、`traceback.Trace{Message, Frames, Causes}`：只表示 Go 帧与 `Unwrap` 原因链。
- 提取与构造：`ExtractPanic`、`ExtractError`、`ParseGoStack`、`TracebackFromPanic`、`TracebackFromError`、`NewTraceback`、`InstallTraceback`；`PanicError`/`TracebackPanicProvider` 承载 panic 值与堆栈。
- 控制台输出：`Console.PrintPanic`/`TryPrintPanic`、`Console.PrintError`/`TryPrintError`，选项 `WithPrintTraceback*`；渲染经 `core.TracebackHooks` 由 `traceback` 注册，`core`/`console` 不导入 `traceback`。
- Go 原生措辞：面板标题 `Panic traceback` / `Error traceback`，原因链 `caused by: ...`，消息头 `panic: ...` / `error: ...`。
- 禁止重新引入：局部变量捕获或局部变量面板、Python 异常类型名、异常组、notes、语法错误类型、旧版 Python 风格的控制台异常打印 API，以及 Python 异常链接措辞。
