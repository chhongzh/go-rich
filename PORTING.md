# 移植约定与 Go 原生 API

`go-rich` 是 Python [Rich](https://github.com/Textualize/rich) 的 Go 重写。`ref/rich/` 是上游仓库的 git submodule（当前 15.1.0）：`ref/rich/rich/` 是渲染行为的权威，`ref/rich/tests/` 是行为基准。包表与依赖方向见 `PACKAGES.md`。

## 移植约定

- 每个 Python 模块对应子包中的一个 Go 文件：`color.py` → `color/color.go`，`_wrap.py` → `cells/wrap.go`，`_ratio.py` → `ratio/ratio.go`。
- 导出标识符与 Python 公共 API 同名并转 PascalCase；私有辅助函数不导出。
- 行为（ANSI 输出、换行、宽度、裁剪、边界条件、错误）以 Python 实现为准。Python 的 keyword arguments 用函数选项（`With...`）或结构体字段表达，方法语义与默认值保持一致。
- 渲染协议：`core.Renderable` 为 `Render(console core.Console, options geometry.ConsoleOptions) []core.Segment`；`core.Measurable` 对应 `Measure`。`RenderableType` 与 `StyleType` 是 `any`。
- 核心类型：`ColorTriplet{Red, Green, Blue uint8}`；`Color{Name, Type, Number, Triplet, HasTriplet}`（`Number == -1` 表示 Python 的 `None`）；`Style` 用 `*bool` 表示三态属性、`*Color` 表示颜色、`*string` 表示链接；`Segment{Text, Style, Control}`。
- 错误类型：`style.StyleSyntaxError`、`style.StyleStackError`、`style.ThemeConfigError`、`style.ThemeStackError`、`color.ColorParseError`、`core.MarkupError`。
- 只依赖标准库，不新增第三方依赖。

## 日志：`log/slog`（`slog` 包）

Python 的 `logging` 模块与 `RichHandler` 没有 Go 对应物；Go 侧提供由 `Console` 驱动的 `slog.Handler`：

- `NewSlogHandler(console *Console, opts ...SlogHandlerOption) *SlogHandler` 返回不可变、并发安全的 handler；`console` 为 `nil` 时使用 `GetConsole()`。
- `NewSlogLogger(console *Console, opts ...SlogHandlerOption) *slog.Logger` 等价于 `slog.New(NewSlogHandler(...))`。
- `SlogLevelCritical`（`slog.LevelError + 4`）输出 `CRITICAL`，对应 Python 的 `logging.level.critical` 样式。
- 输出列：时间、level、消息（可开启 markup 与高亮）、调用来源（`file.go:行号`，来自 `slog.Record.PC`）与结构化属性（`key=value`）。
- 选项：`WithSlogLevel`、`WithSlogShowTime`、`WithSlogShowLevel`、`WithSlogShowSource`、`WithSlogTimeFormat`、`WithSlogOmitRepeatedTimes`、`WithSlogMarkup`、`WithSlogHighlighter`、`WithSlogKeywords`。
- `WithAttrs` / `WithGroup` 返回新 handler；`Handle` 捕获渲染 panic 并以 error 返回。
- `Console.Log` / `Console.LogWith` 是 rich `Console.log` 的移植，仍然保留。

## 文件系统：`io/fs`（`core`、`syntax`、`markdown` 包）

- `syntax.SyntaxFromFS(fsys fs.FS, path string, opts ...SyntaxOption) (*Syntax, error)`：读取文件后复用 `SyntaxFromPath` 的解码、换行归一化与 lexer 猜测逻辑，支持 `WithSyntaxEncoding` 与 `WithSyntaxLexer`。
- `core.TextFromFS(fsys fs.FS, path string, opts ...TextOption) (*Text, error)`：读取 UTF-8 文本（去除 BOM、拒绝非法 UTF-8）并交给 `NewText`。
- `markdown.MarkdownFromFS(fsys fs.FS, path string, opts ...MarkdownOption) (*Markdown, error)`：同上，交给 `NewMarkdown`。
- 适用于 `os.DirFS`、`embed.FS`、`testing/fstest.MapFS` 等任意 `fs.FS`；`nil` 返回 error。

## 泛型与类型化字段（`fields`、`progress` 包）

- `fields.FieldsOf[T any](value T) map[string]any`：把结构体、结构体指针（支持 `rich`/`json` 标签、`omitempty`、`-`、嵌入展开）或字符串键 map 转为 `map[string]any`。
- `(*progress.Progress).AddTaskOf[T any](description string, fields T, opts ...AddTaskOption) TaskID`：`AddTask` + `WithAddTaskFields(FieldsOf(fields))` 的泛型简写；同一次调用中的 `WithAddTaskFields` 会被 `fields` 覆盖。
- `(*progress.Progress).UpdateOf[T any](taskID TaskID, fields T, opts ...ProgressUpdateOption)`：`Update` + `WithUpdateFields(FieldsOf(fields))` 的泛型简写；字段与现有 `task.Fields` 合并。
- `examples/dynamic_progress` 与 `examples/downloader` 使用 `AddTaskOf` + 类型化结构体声明模板字段。

## 有序映射：`OrderedMap[K, V]`（`pretty`、`json` 包）

- 构造：`NewOrderedMap[K comparable, V any]() *OrderedMap[K, V]`；零值可直接使用；`nil` 接收者对读取为空，对 `Set`/`Delete` 为空操作；首次使用后按指针使用，不要按值复制。
- 方法：`Set(key, value) *OrderedMap[K, V]`（更新保持原位，可链式）、`Get(K) (V, bool)`、`Delete(K) bool`、`Len() int`、`Empty() bool`、`Clear()`。
- 迭代器：`All() iter.Seq2[K, V]`、`Keys() iter.Seq[K]`、`Values() iter.Seq[V]`，按插入顺序。
- `Pretty` 按插入顺序渲染（普通 Go map 仍按键的 repr 排序），支持环检测与 `maxLength`/`maxDepth`。
- `NewJSONFromData` / `NewJSON` 按插入顺序编码 `OrderedMap`（`WithJSONSortKeys(true)` 时再排序）；`nil` 编码为 `null`。

## Traceback：Go 原生 panic 与 error 美化（`traceback` 包）

`traceback` 为 Go 设计，不是 Python `rich.traceback` 的兼容移植：只美化 panic 的 stack trace 与 `error`，没有局部变量、Python 异常类型名、exception group、notes 或 SyntaxError。类型、提取函数、选项与渲染措辞见 `PACKAGES.md`。

## 其他

- 原来位于根包的顶层辅助函数分别归入 `console`（`Print*`、`Version`、`GetConsole`、`Reconfigure`）、`core`（`TextFromFS`）、`syntax`（`SyntaxFromFS`）、`markdown`（`MarkdownFromFS`）、`extension`（`LoadIPythonExtension`）与 `cmd/rich`。
- `pretty.Install` 在 `pretty` 包；traceback 钩子注册在 `traceback` 包。
