# 包结构与兼容层（Package Layout）

`go-rich` 已从单一巨型根包拆分为按 Python 模块职责划分的子包，同时保留根包 `rich`
作为公开 API 兼容层（facade）。拆分的目的是提高编译缓存命中率与并行编译速度，并让 Go
包边界更贴近上游 `rich` 的模块布局。当前模块包含 44 个 Go 包（根包 `rich` + 43 个子包）。

## 目录总览

除特别说明外，每个子包导入路径为 `github.com/chhongzh/go-rich/<包名>`，包名与目录名一致。

### 基础设施（无渲染依赖或仅依赖底层类型）

| 包 | 源文件 | 职责 |
| --- | --- | --- |
| `internal/py` | `measure.go`, `segment.go`, `wrap.go` | Python 风格辅助函数（空白/换行/词分割/整除等） |
| `internal/unicodedata` | `cells.go`, `unicode_data.go` | Unicode 宽度表、`CellSpan`、`CellTable` |
| `cells` | `cells.go`, `loop.go`, `wrap.go` | 单元格宽度、裁剪、换行、循环辅助 |
| `color` | `color.go`, `color_triplet.go`, `console.go`, `palette.go`, `palettes.go`, `terminal_theme.go` | 颜色、调色板、终端主题、`ColorSystem` |
| `geometry` | `protocol.go`, `region.go` + `console.go` 中的 `ConsoleOptions` 等 | 协议值类型、`Region`、`ConsoleOptions`、尺寸/布局枚举 |
| `style` | `style.go`, `theme.go`, `default_styles.go`, `themes.go`, `stack_depth.go` | `Style`、主题、样式栈、默认样式表 |
| `core` | `abc.go`, `ansi.go`, `console.go`, `console_interface.go`, `containers.go`, `control.go`, `emoji*.go`, `errors.go`, `global.go`, `highlighter.go`, `legacy.go`, `markup.go`, `measure.go`, `pick.go`, `protocol.go`, `segment.go`, `stack.go`, `text.go`, `traceback_hook.go` | 渲染协议（`core.Renderable`/`core.Measurable`）、`Segment`、`Text`、Markup、Emoji、控制码、测量、容器等核心数据结构 |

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
| `json` | `json.go` | JSON 渲染、编解码与 `PrintJSON` 选项 |
| `jupyter` | `jupyter.go` | Jupyter MIME bundle 与显示钩子 |
| `layout` | `layout.go` | `Layout` 及分割器 |
| `live` | `live.go`, `live_render.go` | `Live` / `LiveRender` 动态刷新 |
| `markdown` | `markdown.go` | Markdown 解析与渲染 |
| `padding` | `padding.go` | `Padding` |
| `pager` | `pager.go` | 分页器 |
| `panel` | `panel.go` | `Panel` |
| `pretty` | `pretty.go`, `repr.go` | `Pretty`、repr、`OrderedMap` |
| `ratio` | `ratio.go` | 比例分配 |
| `rule` | `rule.go` | `Rule` |
| `scope` | `scope.go` | `RenderScope` |
| `screen` | `screen.go` | 屏幕上下文与 Screen |
| `spinner` | `spinner.go`, `spinners.go` | Spinner 与内置动画帧 |
| `styled` | `styled.go` | `Styled` 包装 |
| `syntax` | `syntax.go`, `traceback.go` | 语法高亮、lexer 与主题 |
| `table` | `table.go` | `Table` 及列/单元格 |
| `timer` | `timer.go` | `Timer` |
| `traceback` | `traceback.go`, `panic_error.go`, `hooks.go` | Traceback、异常提取、panic 错误 |
| `tree` | `tree.go` | `Tree` |
| `winconsole` | `win32_console*.go`, `windows*.go`, `windows_renderer.go` | Windows 控制台/API 兼容层 |
| `prompt` | `prompt.go` | 交互式 Prompt（使用具体 `*console.Console`） |
| `progress` | `progress.go`, `progress_bar.go` | Progress/任务/列（使用具体 `*console.Console`） |
| `slog` | `slog.go` | `log/slog` 处理器（使用具体 `*console.Console`） |
| `console` | `console.go`, `exception.go`, `extra.go`, `log_render.go`, `null_file.go`, `rich.go`, `status.go` | `Console`、全局控制台、日志渲染、Status、辅助接口实现 |

### 根包 `rich`

根目录保留少量与 Python 顶层 `rich` 包对应的代码（`rich.go` 的 `Version`/`Print*`、
`fs.go`、`extension.go`、`fileno.go`、`main.go`）以及兼容层：

- `facade_*.go`（自动生成）：把子包中原本位于根包的导出类型、常量、变量、函数重新导出。
  - 类型使用 Go 类型别名（`type X = pkg.X`），因此 `rich.Text` 与 `core.Text` 是同一类型。
  - 常量直接赋值别名；变量是包级副本（见下方注意事项）。
  - 函数是薄包装；对接收 `*Console` 的旧签名，在调用子包前转换为 `core.Console`，
    并保留 `nil` 语义（typed nil 不会变成非 nil 接口）。`RenderScope` 的返回值会适配回旧的
    `rich.Renderable` 接口。
- `compat.go`：定义旧的根包渲染协议接口：
  - `rich.Renderable`：`Render(console *rich.Console, options rich.ConsoleOptions) []Segment`
  - `rich.Measurable`：`Measure(console *rich.Console, options rich.ConsoleOptions) Measurement`
  - `rich.RichRenderable = Renderable`

## 协议与兼容机制

- 子包中的 renderable 实现 `core.Renderable` / `core.Measurable`，其 console 参数为
  `core.Console` 接口。`*console.Console` 实现了 `core.Console`，因此两种协议可以互操作。
- 旧式（`*rich.Console` 具体参数）renderable 仍可传给根包 facade、`Console`、`core` 容器及
  测量函数：`console` 包的 `init` 会向 `core` 注册 legacy render/measure/check 钩子，用于
  双分派与 `IsRenderable`/`IsRichRenderable`/`Measurement.Get` 兼容。
- `console`、`progress`、`prompt`、`slog` 以及根包 `rich` 的公开 API 保留具体
  `*console.Console` 参数（它们直接依赖 Console 的具体能力）；`traceback` 的公开 API 使用
  `core.Console`，但内部为默认输出构造 `*console.Console`，因此也依赖 `console` 包。
  其余子包统一使用 `core.Console` 接口。
- 全局控制台状态位于 `console` 包：`console.GlobalConsole`、`console.GetConsole()`、
  `console.Reconfigure`。其他子包通过 `core.GetConsole()` 访问同一个提供者；根包 facade 的
  `rich.GetConsole()` 返回 `*rich.Console`（即 `*console.Console`）。

## 依赖方向

- 底层：`internal/py`、`internal/unicodedata`、`cells`、`color`、`geometry`、`style`。
- 核心：`core` 依赖上述底层包，不依赖任何 renderable 或 `console`。
- 组件：各 renderable 包依赖 `core` 及所需底层包，互不形成环。
- 控制台：`console` 依赖 `core` 与各 renderable 包（用于全局控制台/导出/渲染集成），是依赖图的汇聚点。
- 根包：`rich` 依赖 `console` 及各子包，仅作兼容 facade 与顶层便捷 API。

## 注意事项与已知差异

1. **facade 变量是副本**：由于 Go 不支持变量别名，`rich.X`（在 `facade_*.go` 中）是子包
   变量在初始化时的副本。修改变量内部可变对象（如 map/slice 元素）会共享底层数据，但重新给
   `rich.X` 赋值不会影响子包内部使用的 `pkg.X`。需要替换钩子/全局表时，应直接使用对应子包
   的导出变量（例如 `jupyter.JupyterDisplayFunc`）或通过 `rich.Console` 方法配置。
2. **旧协议与子包类型**：子包类型实现的是 `core.Renderable`/`core.Measurable`，不再实现
   旧的具体 `*rich.Console` 方法签名。因此 `var _ rich.Renderable = rich.NewText(...)` 这类
   把子包类型断言到旧接口的代码不再成立；旧接口主要用于外部实现者（例如 go-textualize）
   与 `rich.Console` 交互。需要测量/渲染子包类型时，直接调用 `rich.Console` 方法或
   `core.Measurement{}.Get` 即可（`Console` 方法内部会走双分派）。
3. **运行时类型名**：`%T` 与 `reflect.Type.String()` 会显示定义包名（如
   `*progress.SpinnerColumn`、`console.Console`）。`inspect` 的 Python 风格类标题会映射回
   `rich.<Type>` 以保持与拆分前一致的展示；其他依赖运行时限定名的字符串需按新包名调整。
4. **子包内部辅助符号的导出**：为满足拆分后的跨包调用与根包测试，部分原私有辅助函数/选项
   结构在子包中被导出（例如 `core.RenderStrOptions`、`inspect.InspectorTypeTitle` 等）。
   根包 facade 只重导出拆分前的公开 API，不会暴露这些自动导出的辅助符号；子包内部 API
   的稳定性弱于根包。
5. **测试分布**：大部分测试仍在根包 `rich`，通过 facade 与子包测试辅助函数验证行为；
   当前只有四个子包带有测试：`console_test.go`/`export_test.go` 位于 `console`，
   `live_progress_test.go` 位于 `progress`，`syntax_markdown_test.go` 位于 `markdown`，
   `export_test.go`/`export_test_helpers_test.go` 位于 `traceback`；其余子包没有测试文件，
   根包也覆盖了这些子包的行为。

## 验证命令

```sh
gofmt -l .
go build ./...
go vet ./...
go test ./...
go run ./examples/exception
go run ./examples/dynamic_progress -duration 1s
```
