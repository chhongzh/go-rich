# go-rich 开发说明

Go 重写 [Rich](https://github.com/Textualize/rich)。上游源码在 `ref/rich/`（git submodule，当前 15.1.0），`ref/rich/rich/` 是渲染行为的权威，`ref/rich/tests/` 是行为基准。

## 常用命令

```bash
go build ./...
go test ./...
golangci-lint run ./...              # 必须 0 issues
golangci-lint fmt                    # gofmt + goimports + gci
go run ./examples/table
go run ./examples/dynamic_progress -duration 1s
```

## 结构

- 模块 `github.com/chhongzh/go-rich`，没有根 Go 包；所有代码位于 45 个子包中（`core`、`console`、`style`、`color`、`cells`、`markdown`、`syntax`、`table`、`progress`、`traceback` 等）。完整包表与依赖方向见 `PACKAGES.md`。
- 渲染协议：所有 renderable 实现 `core.Renderable` / `core.Measurable`，console 参数为 `core.Console` 接口；`console`、`progress`、`prompt`、`slog` 的公开 API 使用具体 `*console.Console`。
- `core` 不导入 `console` 或 `traceback`；traceback 渲染通过 `core.TracebackHooks` 注册。
- 每个 Python 模块对应子包中的一个 Go 文件：`console.py` → `console/console.go`，`_wrap.py` → `cells/wrap.go`。

## 约定

- 行为与上游对齐：ANSI 输出、换行、宽度与裁剪、样式叠加、渲染结果以 `ref/rich/rich/` 为准。存疑时运行上游代码对照，Python 侧依赖 `markdown-it-py` 与 `pygments`。
- 导出标识符与 Python 公共 API 同名并转 PascalCase；私有实现不导出。
- 只依赖标准库，不新增第三方依赖。
- Go 原生设计优先于逐 API 照搬：`log/slog`、`io/fs`、泛型（`FieldsOf`、`AddTaskOf`、`OrderedMap`）等见 `PORTING.md`。
- Traceback 是 Go 原生的：只渲染 Go panic 栈帧与 error 的 `Unwrap` 链；不引入 Python 异常类型、局部变量、异常组、notes 等概念。
- Lint 必须 0 issues；`//nolint` 只用于 API 兼容或有意的语义，并写明理由。
- 导出标识符必须有以名称开头的文档注释；声明注释以句号结尾（godot）。
- 示例对应 `ref/rich/examples`，见 `examples/README.md`。
- 测试覆盖率目标 >= 90%。

## 参考

- `PACKAGES.md`：子包职责、渲染协议与依赖方向。
- `PORTING.md`：Go 原生 API（slog、io/fs、泛型、OrderedMap、traceback）与移植约定。
