# Go 重写 Rich (Textualize/rich)

本仓库用 Go 语言重写 Python 库 [rich](https://github.com/Textualize/rich)。
上游源码已克隆到 `ref/rich/`（版本见 `ref/rich/pyproject.toml`，当前 15.1.0）。

## 硬性要求

1. 在不破坏 Go best practice 的情况下，尽可能还原 Python rich 的 API（类型、方法、参数语义、默认值）。
2. 功能要 100% 一模一样（ANSI 输出、换行、宽度/裁剪、样式叠加、渲染结果与 Python rich 对齐）。
3. 尽可能并优先使用 dynamic workflow：先并行还原各模块，再统一用 workflow 做测试与对照验证。
4. 尽可能高的测试覆盖率（目标 >= 90%）。
5. example 也要还原（`ref/rich/examples` 下的示例对应到 `examples/`）。

## 参考与验证

- `ref/rich/rich/`：上游 Python 源码，是行为的唯一权威。
- `ref/rich/tests/`：上游测试，作为行为基准。
- 如需 oracle 对照，可直接运行 `ref/rich` 下的 Python 代码生成期望输出（Python 依赖 markdown-it-py / pygments）。
- 克隆上游仓库时使用代理：`http://127.0.0.1:7897`。

## 工程约定

- Go module：`github.com/chhongzh/go-rich`，根包 `package rich`。
- 每个 Python 模块对应一个 Go 文件（如 `console.py` -> `console.go`，`_wrap.py` -> `wrap.go`）。
- 导出标识符尽量与 Python 公共 API 同名（PascalCase）；私有实现保持未导出。
- 优先使用标准库；非必要不引入第三方依赖。
- 测试：`go test ./...`；覆盖率：`go test ./... -coverprofile=cover.out`。
- 示例：`examples/` 下每个示例为独立 `main` 包，可直接 `go run ./examples/<name>`。
- Lint（严格约束）：`golangci-lint run ./...` 必须 0 issues；格式化用 `golangci-lint fmt`。配置见 `.golangci.yml`，仅允许对 API 兼容/有意语义使用带理由的 `//nolint`。
- 包布局：已拆为多个子包，见 `PACKAGES.md`；根包 `rich` 为兼容 facade，子包不得导入根包。
