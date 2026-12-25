# 包结构（Package Layout）

`go-rich` 已按 Python 模块职责拆分为子包。根包 `rich` 与配套的兼容 facade、旧版
`rich.Renderable`/`rich.Measurable` 渲染协议均已**删除**：仓库根目录不再有 Go 包，所有代码
都位于子包中。拆分的目的是提高编译缓存命中率与并行编译速度，并让 Go 包边界更贴近上游
`rich` 的模块布局。

当前模块包含 45 个非示例 Go 包（含 `cmd/rich` 与两个 `internal` 包）、36 个 `examples/*`
独立 `main` 包以及 `tests` 集成测试包。

## 目录总览

除特别说明外，每个子包导入路径为 `github.com/chhongzh/go-rich/<包名>`，包名与目录名一致。

### 基础设施（无渲染依赖或仅依赖底层类型）

| 包 | 源文件 | 职责 |
| --- | --- | --- |
| `internal/py` | `measure.go`, `segment.go`, `wrap.go` | Python 风格辅助函数（空白/换行/词分割/整除等） |
| `internal/unicodedata` | `cells.go`, `unicode_data.go` | Unicode 宽度表、`CellSpan`、`CellTable` |
| `cells` | `cells.go`, `loop.go`, `wrap.go` | 单元格宽度、裁剪、换行、循环辅助 |
| `color` | `color.go`, `color_triplet.go`, `console.go`, `palette.go`, `palettes.go`, `terminal_theme.go` | 颜色、调色板、终端主题、`ColorSystem` |
| `geometry` | `protocol.go`, `region.go`, `console.go` | 协议值类型、`Region`、`ConsoleOptions`、尺寸/布局枚举 |
| `style` | `style.go`, `theme.go`, `default_styles.go`, `themes.go`, `stack_depth.go` | `Style`、主题、样式栈、默认样式表 |
| `core` | `abc.go`, `ansi.go`, `console.go`, `console_interface.go`, `containers.go`, `control.go`, `emoji.go`, `emoji_codes.go`, `emoji_replace.go`, `errors.go`, `fs.go`, `global.go`, `highlighter.go`, `markup.go`, `measure.go`, `pick.go`, `protocol.go`, `segment.go`, `stack.go`, `text.go`, `traceback_hook.go` | 渲染协议（`core.Renderable`/`core.Measurable`）、`Segment`、`Text`、Markup、Emoji、控制码、测量、容器、`TextFromFS`、traceback 钩子接口 |

### 渲染组件与工具

| 包 | 源文件 | 职责 |
| --- | --- | --- |
| `align` | `align.go` | `Align`、`VerticalCenter` |
| `bar` | `bar.go` | `Bar` |
| `box` | `box.go` | 边框字符集、`Box` 及其样式替换 |
| `columns` | `columns.go` | `Columns` |
| `constrain` | `constrain.go` | `Constrain` |
| `diagnose` | `diagnose.go` | `Diagnose` / `Report` 环境与平台诊断 |
| `exportformat` | `export_format.go` | 导出格式（HTML/SVG 等）模板 |
| `fields` | `fields.go` | 泛型 `FieldsOf` 与结构体字段展开 |
| `fileproxy` | `file_proxy.go` | 输出代理 `FileProxy` |
| `filesize` | `filesize.go` | 文件大小格式化 |
| `inspect` | `inspect.go` | `Inspect` 对象/类型检查渲染 |
| `json` | `console.go`, `json.go`, `rich.go` | JSON 渲染、编解码与 `PrintJSON` 选项 |
| `jupyter` | `jupyter.go` | Jupyter MIME bundle 与显示钩子 |
| `layout` | `layout.go` | `Layout` 及分割器 |
| `live` | `live.go`, `live_render.go` | `Live` / `LiveRender` 动态刷新 |
| `markdown` | `fs.go`, `markdown.go` | Markdown 解析、渲染与 `MarkdownFromFS` |
| `padding` | `padding.go` | `Padding` |
| `pager` | `pager.go` | 分页器 |
| `panel` | `panel.go` | `Panel` |
| `pretty` | `pretty.go`, `repr.go` | `Pretty`、repr、`OrderedMap`、`Install` |
| `ratio` | `ratio.go` | 比例分配 |
| `rule` | `rule.go` | `Rule` |
| `scope` | `scope.go` | `RenderScope` |
| `screen` | `screen.go` | 屏幕上下文与 Screen |
| `spinner` | `spinner.go`, `spinners.go` | Spinner 与内置动画帧 |
| `styled` | `styled.go` | `Styled` 包装 |
| `syntax` | `fs.go`, `syntax.go`, `traceback.go` | 语法高亮、lexer、主题与 `SyntaxFromFS` |
| `table` | `table.go` | `Table` 及列/单元格 |
| `timer` | `timer.go` | `Timer` |
| `traceback` | `hooks.go`, `panic_error.go`, `traceback.go` | Go 原生 traceback（panic 堆栈与 error 美化）、panic 错误 |
| `tree` | `tree.go` | `Tree` |
| `winconsole` | `win32_console.go`, `win32_console_other.go`, `win32_console_windows.go`, `windows.go`, `windows_renderer.go` | Windows 控制台/API 封装 |
| `prompt` | `prompt.go` | 交互式 Prompt（使用具体 `*console.Console`） |
| `progress` | `progress.go`, `progress_bar.go` | Progress/任务/列（使用具体 `*console.Console`） |
| `slog` | `slog.go` | `log/slog` 处理器（使用具体 `*console.Console`） |
| `console` | `console.go`, `extra.go`, `fileno.go`, `log_render.go`, `null_file.go`, `rich.go`, `status.go`, `traceback.go` | `Console`、全局控制台、`Print*`/`Version`、日志渲染、Status、`PrintPanic`/`PrintError` |
| `extension` | `extension.go` | IPython 扩展入口 `LoadIPythonExtension` |
| `cmd/rich` | `main.go` | `rich` 命令演示程序（`go run ./cmd/rich`） |

### Go 原生辅助入口

原先位于根包 `rich` 的辅助代码已归入对应子包，没有 facade 重导出：

- 顶层 `Print*`、`Version`、`GetConsole`/`Reconfigure`：`console/rich.go`（以及 `console/console.go`）。
- `TextFromFS`：`core/fs.go`。
- `SyntaxFromFS`：`syntax/fs.go`。
- `MarkdownFromFS`：`markdown/fs.go`。
- `LoadIPythonExtension`：`extension/extension.go`。
- 命令行演示：`cmd/rich/main.go`。
- `pretty.Install`：`pretty/pretty.go`；traceback 钩子注册：`traceback/hooks.go`。

## 协议

- 所有 renderable 实现 `core.Renderable` / `core.Measurable`，其 console 参数统一为
  `core.Console` 接口；`*console.Console` 实现该接口。`Console.Render`、`RenderLines`、
  `Measure` 等接受 `geometry.RenderableType`。
- 旧的 `*rich.Console` 具体参数协议及 `console` 包注册的 legacy 双分派钩子已删除。
- `console`、`progress`、`prompt`、`slog` 的公开 API 使用具体 `*console.Console`（它们直接
  依赖 Console 的具体能力）。`traceback` 的公开 API 使用 `core.Console`，但内部为默认输出
  构造 `*console.Console`，因此也导入 `console`。其余子包统一使用 `core.Console`。
- 全局控制台状态位于 `console` 包：`console.GlobalConsole`、`console.GetConsole()`、
  `console.Reconfigure`。其他子包通过 `core.GetConsole()` 访问同一个提供者。
- `console` 不导入 `traceback`，`core` 不导入 `traceback` 或 `console`：traceback 渲染通过
  `core.TracebackHooks`（`PrintPanic`/`PrintError`）解耦，`traceback` 包的 `init` 负责注册。

## Go 原生 Traceback

`traceback` 不是 Python `rich.traceback` 的逐 API 移植，而是面向 Go 设计：美化 panic 的
stack trace，并美化 `error`（含 `Unwrap` 链）。**没有** Python 解释器特有的概念：

- `Frame{Filename, Lineno, Name}` 与 `Trace{Message, Frames, Causes}`；没有局部变量、
  exception group、notes、异常类型/值、SyntaxError 或 Python 异常类名字段。
- `ExtractPanic` / `ExtractError` / `ParseGoStack`：从 `runtime/debug.Stack` 解析 Go 帧；
  帧来源包括 `PanicError`、任意实现 `TracebackPanicProvider` 的错误、`StackTrace() []byte`
  与 `PanicStack() []byte` 方法；`Unwrap() error` 链与 `errors.Join` 的
  `Unwrap() []error` 转为 `Causes`。
- `TracebackFromPanic`、`TracebackFromError`、`NewTraceback`、`InstallTraceback`；选项为
  `WithTraceback*`、`WithExtract*`、`WithInstall*`（没有 `*Locals*` 选项）。
- `PanicError`、`NewPanicError`、`NewPanicErrorWithStack`、`PanicValue`、`PanicStack`、
  `StackTrace`、`Unwrap`、`TracebackPanicProvider`。
- `Console.PrintPanic` / `TryPrintPanic` / `PrintError` / `TryPrintError`，配合
  `PrintTracebackOption`（`WithPrintTracebackWidth`、`CodeWidth`、`ExtraLines`、`Theme`、
  `WordWrap`、`IndentGuides`、`Suppress`、`MaxFrames`、`Stack`）。
- 渲染措辞为 Go 原生：面板标题 `Panic traceback` / `Error traceback`，原因链前缀
  `caused by: `，消息头 `panic: ...` / `error: ...`。

已删除的 Python 兼容面：`PrintException`/`TryPrintException` 及全部 `WithPrintException*`、
`Frame.Locals`/`WithLocals`、所有 `*Locals*` 选项与局部变量渲染、`TracebackFromException`、
`TracebackStack`/异常组渲染、`TracebackSyntaxError`、`TracebackNotes`、`TracebackFrames`
协议，以及 "During handling of the above exception..." / "The above exception was the direct
cause..." 等 Python 措辞。

## 依赖方向

- 底层：`internal/py`、`internal/unicodedata`、`cells`、`color`、`geometry`、`style`。
- 核心：`core` 依赖上述底层包，不依赖任何 renderable、`console` 或 `traceback`。
- 组件：各 renderable 包依赖 `core` 及所需底层包，互不形成环。
- 控制台：`console` 依赖 `core`、`json` 与各 renderable 包（用于全局控制台/导出/渲染集成），
  是依赖图的汇聚点。
- Traceback：`traceback` 依赖 `core`、`console`、`syntax`、`panel`、`constrain` 等，并通过
  `core.SetTracebackHooks` 注册渲染钩子。
- 扩展与命令行：`extension` 依赖 `console`、`pretty`、`traceback`；`cmd/rich` 依赖各渲染包。
- 测试：`tests` 集成测试包依赖各公开子包；`tests` 不参与生产依赖。

## 注意事项与已知差异

1. **运行时类型名**：`%T` 与 `reflect.Type.String()` 会显示定义包名（如
   `*progress.SpinnerColumn`、`console.Console`）。`inspect` 的 Python 风格类标题会映射回
   `rich.<Type>` 以保持展示稳定；其他依赖运行时限定名的字符串需按新包名调整。
2. **子包导出辅助符号**：为满足跨包调用，部分辅助函数/选项结构在子包中导出（例如
   `core.RenderStrOptions`、`inspect.InspectorTypeTitle`）。它们没有 facade 重导出，稳定性弱于
   面向用户的公开 API。
3. **Traceback 为 Go 原生**：不提供 Python 异常 API 的别名或兼容层；渲染 Python 源文件片段
   时仍按 Pygments 规则做语法着色（`Token.Name.Exception` 只是词法 token 名）。
4. **测试分布**：`tests/` 承载大部分跨包集成测试；子包内测试位于 `cmd/rich`、`console`、
   `extension`、`markdown`、`progress`、`traceback`。

## 验证命令

```sh
gofmt -l .
go build ./...
go vet ./...
go test ./...
golangci-lint run ./...
go run ./examples/exception
go run ./examples/dynamic_progress -duration 1s
```
