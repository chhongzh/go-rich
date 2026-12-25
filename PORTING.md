# Rich Go 移植约定（所有 workflow agent 必读）

> 包拆分说明见 `PACKAGES.md`：子包职责、协议与 Go 原生设计均在该文件维护。

- 目标目录：`C:\Users\chhongzh\Projects\go-rich`，模块 `github.com/chhongzh/go-rich`；没有根 Go 包，所有代码位于子包中（详见 `PACKAGES.md`）。
- Python 源码权威：`ref/rich/rich/*.py`；测试参考：`ref/rich/tests/*.py`。
- 每个 Python 模块对应子包中的一个 Go 文件（例如 `color.py` -> `color/color.go`，`_wrap.py` -> `cells/wrap.go`，`_ratio.py` -> `ratio/ratio.go`）。
- 导出标识符用 Go PascalCase 对应 Python 公共名；私有辅助函数不导出。
- 类型契约（位于 `geometry`、`core` 等子包；不要重复定义）：
  - `JustifyMethod` / `OverflowMethod` / `AlignMethod` / `VerticalAlignMethod`
  - `Size`（别名 `ConsoleDimensions`）、`Region`
  - 渲染协议 `core.Renderable`：`Render(console core.Console, options geometry.ConsoleOptions) []core.Segment`；`core.Measurable` 对应 `Measure`
  - 旧的根包具体 `*rich.Console` 渲染协议已删除；所有 renderable 统一实现 `core.Renderable`/`core.Measurable`
  - `RenderableType = any`、`StyleType = any`
  - `ConsoleOptions`（字段与 Python 同名转 PascalCase）
- 核心类型契约（由核心 agent 首先实现，后续 agent 直接使用现有签名）：
  - `ColorTriplet{Red, Green, Blue uint8}`，方法 `Hex() string`、`RGB() string`、`Normalize() ColorTriplet`、`Blend(other, factor)` 等。
  - `Color{Name string; Type ColorType; Number int; Triplet ColorTriplet; HasTriplet bool}`，`Number == -1` 表示 Python 的 `None`。
  - `Style`：三态属性用 `*bool`（nil=未设置/继承）；颜色 `*Color`；`Link *string`；`Meta map[string]any`。提供 `NewStyle(opts ...StyleOption) Style`、`NullStyle()`、`ParseStyle(string) (Style, error)`、`Combine(...Style) Style`、`Chain(...Style) Style`、`Add(*Style) Style`、`Copy() Style`、`Render(text string, colorSystem ColorSystem, legacyWindows bool) string`、`GetAnsiCodes(colorSystem ColorSystem) string`、`WithoutColor() Style`、`ClearMetaAndLinks() Style`、`UpdateLink(*string) Style`、`GetHTMLStyle(*TerminalTheme) string`、`TransparentBackground() bool`、`BackgroundStyle() Style`、`IsNull() bool`。
  - `Segment{Text string; Style *Style; Control []ControlCode}`，方法 `CellLength() int`、`IsControl() bool` 等（对应 `segment.py` 全部类方法）。
  - `Text`：字段私有，提供 `Plain()/SetPlain()`、`Spans()/SetSpans()`、`Justify`、`Overflow`、`NoWrap`、`End`、`TabSize` 以及 `text.py` 中全部公共方法。
  - `ConsoleOptions` 已定义；`Measurement{Minimum, Maximum int}` 放在 `measure.go`。
- `Console` 契约（`console/console.go` 实现；渲染协议见 `core.Renderable`/`core.Measurable`）：
  - 字段：`TabSize int`
  - `func (c *Console) GetStyle(style style.StyleType, defaults ...style.Style) style.Style`
  - `func (c *Console) Render(renderable geometry.RenderableType, options *geometry.ConsoleOptions) []core.Segment`（options 为 nil 时用 console 默认 options）
  - `func (c *Console) RenderLines(renderable geometry.RenderableType, options *geometry.ConsoleOptions, opts ...core.RenderLinesOption) [][]core.Segment`
  - `func (c *Console) Measure(renderable geometry.RenderableType, options *geometry.ConsoleOptions) core.Measurement`
  - `func (c *Console) Options() geometry.ConsoleOptions`
  - `func (c *Console) Size() geometry.Size` / `Width() int` / `Height() int`
  - `func (c *Console) IsTerminal() bool` / `ColorSystem() color.ColorSystem` / `LegacyWindows() bool` / `Encoding() string`
- 兼容性原则：行为（输出、边界条件、错误）以 Python 为准；Go 侧可用结构体字段/函数选项替代 Python kwargs，但方法语义与默认值保持一致。
- 已定义的错误类型（后续 agent 不要重复定义）：
  - `style/style.go`: `StyleSyntaxError`, `StyleStackError`
  - `style/theme.go`: `ThemeConfigError`, `ThemeStackError`
  - `color/color.go`: `ColorParseError`
  - `core/markup.go`: `MarkupError`
  - 写 `errors.go` 前先 grep 现有声明，只补充缺失的错误类型。
- 不要修改不属于你负责的文件；需要跨文件改动时在返回结果里说明。
- 完成后运行 `go build ./...`（允许因其他 agent 尚未完成的文件报错，但你的文件不能有语法/类型错误）。

---

# Go 原生 API（Go-native）

本项目不再为了「像 Python 一样」而保留兼容垫片；在保持渲染结果与 Python rich 对齐的前提下，接口按 Go 习惯设计，并充分使用标准库与 Go 1.27 语言特性。

## 日志：`log/slog`（`slog.go`）

Python 的 `logging` 模块（`Logger`、`Handler`、`LogRecord`、`Formatter`、数字 level 以及 `rich.logging.RichHandler`）没有 Go 对应物，相关移植代码已全部删除。Go 侧使用标准库 `log/slog`，由 `console`（`slog/slog.go`）提供 `Console` 驱动的 `slog.Handler`：

- `NewSlogHandler(console *Console, opts ...SlogHandlerOption) *SlogHandler`：返回不可变、并发安全的 `slog.Handler`；`console` 为 `nil` 时使用 `GetConsole()`。
- `NewSlogLogger(console *Console, opts ...SlogHandlerOption) *slog.Logger`：便捷构造 `slog.New(NewSlogHandler(...))`。
- `SlogLevelCritical`：与 `logging.level.critical` 样式对应的 level（`slog.LevelError + 4`），输出 `CRITICAL`。
- 输出列：时间（`time` 布局，默认 `time.TimeOnly`，样式 `log.time`）、level（按级别套用 `logging.level.*` 样式并补空格对齐）、消息（可开启 markup，默认使用 `ReprHighlighter` 高亮与默认 HTTP 关键字高亮）、调用来源（`file.go:行号`，来自 `slog.Record.PC`，样式 `log.path`）以及结构化属性（`key=value`，key 用 `repr.attrib_name`、`=` 用 `repr.attrib_equal`、value 按类型使用 `repr.str`/`repr.number`/`repr.bool_*`/`repr.error`/`repr.none`/`log.time` 样式）。
- 选项：
  - `WithSlogLevel(level slog.Leveler)`：最低级别（默认 `slog.LevelInfo`；可传 `slog.Level` 常量或 `*slog.LevelVar` 动态调整）。
  - `WithSlogShowTime(bool)`、`WithSlogShowLevel(bool)`、`WithSlogShowSource(bool)`：默认均为 `true`。
  - `WithSlogTimeFormat(layout string)`：Go `time.Time.Format` 布局，空字符串回落默认值。
  - `WithSlogOmitRepeatedTimes(bool)`：与上一条时间文本相同时留空（默认 `true`）。
  - `WithSlogMarkup(bool)`：把消息按 console markup 解析（默认 `false`；解析失败回落纯文本）。
  - `WithSlogHighlighter(Highlighter)`：消息高亮器，传 `nil` 关闭高亮（默认 `NewReprHighlighter()`）。
  - `WithSlogKeywords(keywords ...string)`：消息关键字高亮；不传参数关闭关键字高亮，未使用该选项时默认高亮 `GET/POST/HEAD/PUT/DELETE/OPTIONS/TRACE/PATCH`。
- 语义：`WithAttrs`/`WithGroup` 返回新 handler（原 handler 不变；空 `WithGroup("")`/空 `WithAttrs` 返回 receiver），先绑定的属性不受后续分组影响，分组属性以 `.` 连接并递归展开；字符串值按 `slog.TextHandler` 规则在需要时加引号；`WithAttrs` 复制调用方切片；`Handle` 捕获渲染 panic 并以 error 返回。
- 已删除：`logging.go` 及 `RichHandler`、`RichHandlerOption`、`WithRichHandler*`、`RichHandlerTracebackFunc`、`RichHandlerKeywords`、`LogRecord`、`LogRecordOption`、`WithLogRecord*`、`LogFormatter`、`NewLogFormatter`、`ParseLogLevel`、`LogLevel*`。`Console.Log`/`Console.LogWith`（`console/console.go`）是 rich `Console.log` 的移植，仍然保留；其中无实际效果的 Python 兼容参数已删除。

## 文件系统：`io/fs`（`syntax/fs.go`、`core/fs.go`、`markdown/fs.go`）

- `SyntaxFromFS(fsys fs.FS, path string, opts ...SyntaxOption) (*Syntax, error)`：`fs.ReadFile` 后复用 `SyntaxFromPath` 的解码/换行归一化/lexer 猜测逻辑，支持 `WithSyntaxEncoding` 与显式 `WithSyntaxLexer`。
- `TextFromFS(fsys fs.FS, path string, opts ...TextOption) (*Text, error)`：读取 UTF-8 文本（去除 BOM、拒绝非法 UTF-8）并交给 `NewText`。
- `MarkdownFromFS(fsys fs.FS, path string, opts ...MarkdownOption) (*Markdown, error)`：同上，交给 `NewMarkdown`。
- 适用于 `os.DirFS`、`embed.FS`、`testing/fstest.MapFS` 等任意 `fs.FS`。`nil` `fs.FS` 返回 error。

## 泛型与类型化字段（`fields/fields.go`、`progress/progress.go`）

- `FieldsOf[T any](value T) map[string]any`：把结构体/结构体指针（支持 `rich`/`json` 标签、`omitempty`、`-`、嵌入展开）或字符串键 map 转为 `map[string]any`；类型参数保留调用方的具体类型，无需显式 `any` 转换。
- `(*Progress).AddTaskOf[T any](description string, fields T, opts ...AddTaskOption) TaskID`：`AddTask` + `WithAddTaskFields(FieldsOf(fields))` 的泛型简写；同一次调用中的 `WithAddTaskFields` 会被 `fields` 覆盖。
- `(*Progress).UpdateOf[T any](taskID TaskID, fields T, opts ...ProgressUpdateOption)`：`Update` + `WithUpdateFields(FieldsOf(fields))` 的泛型简写；字段与现有 `task.Fields` 合并。
- 示例 `examples/dynamic_progress`、`examples/downloader` 使用 `AddTaskOf` + 类型化结构体声明模板字段。

## 有序映射：`OrderedMap[K comparable, V any]`（`pretty/pretty.go`、`json/json.go`）

原先无类型、模仿 Python `dict` 的 `OrderedMap` 已替换为泛型版本：

- 构造：`NewOrderedMap[K comparable, V any]() *OrderedMap[K, V]`；零值可直接使用；`nil` 接收者对读取为空、对 `Set`/`Delete` 为空操作；首次使用后不要按值复制，应通过指针使用。
- 方法：`Set(key K, value V) *OrderedMap[K, V]`（更新保持原位，可链式）、`Get(K) (V, bool)`、`Delete(K) bool`、`Len() int`、`Empty() bool`、`Clear()`。
- 迭代器：`All() iter.Seq2[K, V]`、`Keys() iter.Seq[K]`、`Values() iter.Seq[V]`，按插入顺序，可直接 `for k, v := range m.All()`。
- `Pretty` 按插入顺序渲染（保持与插入顺序相关的一致性；普通 Go map 仍按键的 repr 排序），支持环检测与 `maxLength`/`maxDepth`。
- `NewJSONFromData`/`NewJSON` 对 `OrderedMap` 按插入顺序编码（`WithJSONSortKeys(true)` 时再排序）；`nil` 编码为 `null`。
- 已删除：非泛型 `OrderedMap{Entries []OrderedMapEntry}` 与 `OrderedMapEntry{Key, Value any}`，改为 `OrderedMapEntry[K comparable, V any]`（不导出字段）。

## Traceback：Go 原生 panic / error 美化（`traceback/`、`console/traceback.go`）

`traceback` 是为 Go 设计的，不是 Python `rich.traceback` 的兼容移植：只美化 panic 的 stack trace 与 `error`，没有局部变量、Python 异常类型名、exception group、notes 或 SyntaxError。

- `Frame{Filename, Lineno, Name}`、`Trace{Message, Frames, Causes}`；原因来自 `Unwrap() error` / `errors.Join` 的 `Unwrap() []error`。
- `ExtractPanic(recovered, stack, opts...)`、`ExtractError(err, opts...)`、`ParseGoStack(stack)`；帧来源为 `*PanicError`、任意实现 `TracebackPanicProvider` 的类型、`StackTrace() []byte` 或 `PanicStack() []byte`。
- `TracebackFromPanic(recovered, stack, opts...)`、`TracebackFromError(err, opts...)`、`NewTraceback(trace, opts...)`、`InstallTraceback(opts...)`，选项为 `WithTraceback*`、`WithExtract*`、`WithInstall*`。
- `PanicError{Value any; Stack []byte}`、`NewPanicError`、`NewPanicErrorWithStack`；实现 `error`、`Unwrap() error`、`PanicValue()`、`PanicStack()`、`StackTrace()`。
- 控制台：`Console.PrintPanic` / `TryPrintPanic`、`Console.PrintError` / `TryPrintError`，选项 `WithPrintTracebackWidth`、`CodeWidth`、`ExtraLines`、`Theme`、`WordWrap`、`IndentGuides`、`Suppress`、`MaxFrames`、`Stack`。渲染经 `core.TracebackHooks` 由 `traceback` 包注册。
- 措辞为 Go 原生：面板标题 `Panic traceback` / `Error traceback`，原因链 `caused by: ...`，消息头 `panic: ...` / `error: ...`。

## 其他

- 根包 `rich`、兼容 facade 与旧渲染协议已删除；原来位于根包的顶层辅助函数分别归入 `console`（`Print*`/`Version`）、`core`（`TextFromFS`）、`syntax`（`SyntaxFromFS`）、`markdown`（`MarkdownFromFS`）、`extension`（`LoadIPythonExtension`）与 `cmd/rich`。
- 所有新增/修改代码仅依赖标准库；测试见 `tests/` 以及各子包内测试（`console`、`progress`、`markdown`、`extension`、`traceback`、`cmd/rich`）。
