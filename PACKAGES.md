# 包布局

模块 `github.com/chhongzh/go-rich`。没有根 Go 包：所有代码位于子包中，调用方直接导入需要的子包；不提供兼容 facade。

## 依赖方向

- 底层：`internal/py`、`internal/unicodedata`、`cells`、`color`、`geometry`、`style`。
- 核心：`core` 依赖上述底层包，不依赖任何 renderable、`console` 或 `traceback`。
- 组件：各 renderable 包依赖 `core` 及所需底层包，互不形成环。
- 控制台：`console` 依赖 `core`、`json` 与各 renderable 包，是依赖图的汇聚点。
- Traceback：`traceback` 依赖 `core`、`console`、`syntax`、`panel`、`constrain` 等，并通过 `core.SetTracebackHooks` 注册渲染钩子。
- 扩展与命令行：`extension` 依赖 `console`、`pretty`、`traceback`；`cmd/rich` 依赖各渲染包。
- 测试：`tests` 是跨包集成测试包，不参与生产依赖。

## 子包

| 包 | 职责 |
|---|---|
| `internal/py` | Python 风格辅助函数（空白、换行、词分割、整除等） |
| `internal/unicodedata` | Unicode 宽度表、`CellSpan`、`CellTable` |
| `cells` | 单元格宽度、裁剪、换行、循环辅助 |
| `color` | 颜色、调色板、终端主题、`ColorSystem` |
| `geometry` | 协议值类型、`Region`、`ConsoleOptions`、尺寸与布局枚举 |
| `style` | `Style`、主题、样式栈、默认样式表 |
| `core` | 渲染协议（`Renderable`/`Measurable`）、`Segment`、`Text`、markup、emoji、控制码、测量、容器、`TextFromFS`、traceback 钩子接口 |
| `align` | `Align`、`VerticalCenter` |
| `bar` | `Bar` |
| `box` | 边框字符集、`Box` 及其样式替换 |
| `columns` | `Columns` |
| `constrain` | `Constrain` |
| `diagnose` | 环境与平台诊断 |
| `exportformat` | 导出格式（HTML/SVG 等）模板 |
| `fields` | 泛型 `FieldsOf` 与结构体字段展开 |
| `fileproxy` | 输出代理 `FileProxy` |
| `filesize` | 文件大小格式化 |
| `inspect` | 对象与类型检查渲染 |
| `json` | JSON 渲染、编解码与 `PrintJSON` 选项 |
| `jupyter` | Jupyter MIME bundle 与显示钩子 |
| `layout` | `Layout` 及分割器 |
| `live` | `Live` / `LiveRender` 动态刷新 |
| `markdown` | Markdown 解析、渲染与 `MarkdownFromFS` |
| `padding` | `Padding` |
| `pager` | 分页器 |
| `panel` | `Panel` |
| `pretty` | `Pretty`、repr、`OrderedMap`、`Install` |
| `progress` | `Progress`、任务与列 |
| `prompt` | 交互式 Prompt |
| `ratio` | 比例分配 |
| `rule` | `Rule` |
| `scope` | `RenderScope` |
| `screen` | 屏幕上下文与 Screen |
| `slog` | `log/slog` 处理器 |
| `spinner` | Spinner 与内置动画帧 |
| `styled` | `Styled` 包装 |
| `syntax` | 语法高亮、lexer、主题与 `SyntaxFromFS` |
| `table` | `Table` 及列与单元格 |
| `timer` | `Timer` |
| `traceback` | Go 原生 traceback（panic 栈帧与 error 美化） |
| `tree` | `Tree` |
| `winconsole` | Windows 控制台封装 |
| `console` | `Console`、全局控制台、`Print*`、`Version`、日志渲染、Status、`PrintPanic`/`PrintError` |
| `extension` | IPython 扩展入口 `LoadIPythonExtension` |
| `cmd/rich` | `rich` 命令演示程序（`go run ./cmd/rich`） |

## 渲染协议

- 所有 renderable 实现 `core.Renderable` / `core.Measurable`，console 参数统一为 `core.Console` 接口；`*console.Console` 实现该接口。
- `console`、`progress`、`prompt`、`slog` 的公开 API 使用具体 `*console.Console`；其余子包统一使用 `core.Console`。
- 全局控制台状态位于 `console` 包：`console.GlobalConsole`、`console.GetConsole()`、`console.Reconfigure`。其他子包通过 `core.GetConsole()` 访问同一个提供者。
- `console` 不导入 `traceback`，`core` 不导入 `traceback` 或 `console`：traceback 渲染通过 `core.TracebackHooks`（`PrintPanic`/`PrintError`）解耦，由 `traceback` 包的 `init` 注册。

## Go 原生 Traceback

`traceback` 不是 Python `rich.traceback` 的逐 API 移植，而是面向 Go 设计：美化 panic 的 stack trace，并美化 `error`（含 `Unwrap` 链）。它没有 Python 解释器特有的概念：局部变量、exception group、notes、异常类型名或 SyntaxError。

- 类型：`Frame{Filename, Lineno, Name}`、`Trace{Message, Frames, Causes}`。
- 提取：`ExtractPanic`、`ExtractError`、`ParseGoStack`；帧来源包括 `*PanicError`、实现 `TracebackPanicProvider` 的错误、`StackTrace() []byte` 与 `PanicStack() []byte`；`Unwrap() error` 链与 `errors.Join` 的 `Unwrap() []error` 转为 `Causes`。
- 构造与安装：`TracebackFromPanic`、`TracebackFromError`、`NewTraceback`、`InstallTraceback`，选项为 `WithTraceback*`、`WithExtract*`、`WithInstall*`。
- 控制台：`Console.PrintPanic` / `TryPrintPanic`、`Console.PrintError` / `TryPrintError`，配合 `PrintTracebackOption`（`WithPrintTracebackWidth`、`CodeWidth`、`ExtraLines`、`Theme`、`WordWrap`、`IndentGuides`、`Suppress`、`MaxFrames`、`Stack`）。
- 措辞为 Go 原生：面板标题 `Panic traceback` / `Error traceback`，原因链前缀 `caused by: `，消息头 `panic: ...` / `error: ...`。

## 已知差异

1. 运行时类型名（`%T`、`reflect.Type.String()`）显示定义包名，如 `*progress.SpinnerColumn`、`console.Console`；`inspect` 的类标题会映射回 `rich.<Type>` 以保持展示稳定。
2. 为满足跨包调用，部分辅助函数与选项结构在子包中导出（如 `core.RenderStrOptions`、`inspect.InspectorTypeTitle`）。它们没有 facade 重导出，稳定性弱于面向用户的公开 API。
3. 测试分布：`tests/` 承载大部分跨包集成测试；子包内测试位于 `cmd/rich`、`console`、`extension`、`markdown`、`progress`、`traceback`。

## 验证

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
golangci-lint run ./...
go run ./examples/exception
go run ./examples/dynamic_progress -duration 1s
```
