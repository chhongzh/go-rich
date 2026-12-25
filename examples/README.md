# Go examples

These examples are faithful Go ports of the Python examples in
[`ref/rich/examples/`](../ref/rich/examples/). Each directory contains a
standalone `package main` program that can be run directly:

```sh
go run ./examples/<name>
```

The corresponding Python oracle can be run from the repository root with:

```sh
PYTHONPATH=ref/rich python ref/rich/examples/<name>.py
```

## Mapping

| Go example | Python source | Description / notes |
| --- | --- | --- |
| [`attrs`](attrs/main.go) | [`attrs.py`](../ref/rich/examples/attrs.py) | Prints attrs/dataclass-like models with `Pretty` and `repr`. Go structs use `rich` tags; the Python example requires the optional `attrs` package. |
| [`bars`](bars/main.go) | [`bars.py`](../ref/rich/examples/bars.py) | Uses `Bar` to render a circle. |
| [`columns`](columns/main.go) | [`columns.py`](../ref/rich/examples/columns.py) | Fetches users from `randomuser.me` and displays them in columns (requires network). |
| [`cp_progress`](cp_progress/main.go) | [`cp_progress.py`](../ref/rich/examples/cp_progress.py) | Minimal `cp` clone with a progress bar. Usage: `cp_progress <src> <dst>`. |
| [`downloader`](downloader/main.go) | [`downloader.py`](../ref/rich/examples/downloader.py) | URL downloader demonstrating progress bars (requires URLs/network). Supports `-duration`. |
| [`dynamic_progress`](dynamic_progress/main.go) | [`dynamic_progress.py`](../ref/rich/examples/dynamic_progress.py) | Dynamic multi-level progress bars. Supports `-duration`. |
| [`exception`](exception/main.go) | [`exception.py`](../ref/rich/examples/exception.py) | Go-native counterpart: beautifies a recovered panic and a wrapped error with `extra_lines=8`; no locals panel. |
| [`export`](export/main.go) | [`export.py`](../ref/rich/examples/export.py) | Exports recorded console output as text and HTML files. |
| [`file_progress`](file_progress/main.go) | [`file_progress.py`](../ref/rich/examples/file_progress.py) | Progress bar while reading a URL (requires network). Supports `-duration`. |
| [`fullscreen`](fullscreen/main.go) | [`fullscreen.py`](../ref/rich/examples/fullscreen.py) | A layout/live "application" with jobs and clocks. Supports `-duration`. |
| [`group`](group/main.go) | [`group.py`](../ref/rich/examples/group.py) | Renders a `Group` of panels inside a panel. |
| [`group2`](group2/main.go) | [`group2.py`](../ref/rich/examples/group2.py) | `@group` generator equivalent collecting panels into a `Group`. |
| [`highlighter`](highlighter/main.go) | [`highlighter.py`](../ref/rich/examples/highlighter.py) | Custom `RegexHighlighter` that styles email addresses. |
| [`jobs`](jobs/main.go) | [`jobs.py`](../ref/rich/examples/jobs.py) | Overall and per-job progress bars. Supports `-duration`. |
| [`justify`](justify/main.go) | [`justify.py`](../ref/rich/examples/justify.py) | Demonstrates the `justify` argument to `print`. |
| [`justify2`](justify2/main.go) | [`justify2.py`](../ref/rich/examples/justify2.py) | Demonstrates `justify` with panels. |
| [`layout`](layout/main.go) | [`layout.py`](../ref/rich/examples/layout.py) | Dynamic `Layout` rendered with `Live` in screen mode. Supports `-duration` (defaults to 3s when stdout is not a terminal). |
| [`link`](link/main.go) | [`link.py`](../ref/rich/examples/link.py) | Clickable terminal links. |
| [`listdir`](listdir/main.go) | [`listdir.py`](../ref/rich/examples/listdir.py) | Minimal `ls` clone. Usage: `listdir <directory>`. |
| [`live_progress`](live_progress/main.go) | [`live_progress.py`](../ref/rich/examples/live_progress.py) | Multiple `Progress` instances in one `Live` display. Supports `-duration`. |
| [`log`](log/main.go) | [`log.py`](../ref/rich/examples/log.py) | Console logging with a request highlighter. |
| [`overflow`](overflow/main.go) | [`overflow.py`](../ref/rich/examples/overflow.py) | Demonstrates the `fold`, `crop`, and `ellipsis` overflow methods. |
| [`padding`](padding/main.go) | [`padding.py`](../ref/rich/examples/padding.py) | Demonstrates the `Padding` renderable. |
| [`print_calendar`](print_calendar/main.go) | [`print_calendar.py`](../ref/rich/examples/print_calendar.py) | Calendar layout built with `Columns` and `Table`. Usage: `print_calendar <YEAR>`. |
| [`rainbow`](rainbow/main.go) | [`rainbow.py`](../ref/rich/examples/rainbow.py) | Custom highlighter applying random colors per character. |
| [`recursive_error`](recursive_error/main.go) | [`recursive_error.py`](../ref/rich/examples/recursive_error.py) | Go-native panic traceback for a deep call chain with `max_frames=20`. |
| [`repr`](repr/main.go) | [`repr.py`](../ref/rich/examples/repr.py) | `@rich.repr.auto`-style rich repr for a map of `Bird` values. |
| [`save_table_svg`](save_table_svg/main.go) | [`save_table_svg.py`](../ref/rich/examples/save_table_svg.py) | Exports a table to `table.svg` (and opens it in a browser in a terminal). Supports `-output` and `-open`. |
| [`screen`](screen/main.go) | [`screen.py`](../ref/rich/examples/screen.py) | Demonstrates `Console.Screen`. Supports `-duration` (defaults to 2s when stdout is not a terminal). |
| [`spinners`](spinners/main.go) | [`spinners.py`](../ref/rich/examples/spinners.py) | Displays all built-in spinners in columns. Supports `-duration`. |
| [`status`](status/main.go) | [`status.py`](../ref/rich/examples/status.py) | `Console.Status` spinner while logging task completion. Supports `-duration`. |
| [`suppress`](suppress/main.go) | [`suppress.py`](../ref/rich/examples/suppress.py) | Installs the traceback handler and raises a division-by-zero error. |
| [`table`](table/main.go) | [`table.py`](../ref/rich/examples/table.py) | Renders a table. |
| [`table_movie`](table_movie/main.go) | [`table_movie.py`](../ref/rich/examples/table_movie.py) | Animated table rendered with `Live`. Supports `-duration`. |
| [`top_lite_simulator`](top_lite_simulator/main.go) | [`top_lite_simulator.py`](../ref/rich/examples/top_lite_simulator.py) | Lite `top` simulator using `Live` and `Table`. Supports `-duration`. |
| [`tree`](tree/main.go) | [`tree.py`](../ref/rich/examples/tree.py) | Recursive file tree with icons, sizes, and links. Usage: `tree <DIRECTORY>`. |

## Known differences from the Python examples

These are inherent to Go or to the Go port, not output bugs:

- **Map ordering:** Go maps are unordered, so `Pretty` sorts map keys by their
  repr. Python dictionaries preserve insertion order; use `OrderedMap` where
  insertion order matters. `log` renders structured attributes with
  `log/slog` (`SlogHandler`), so its attribute layout differs from the Python
  `RichHandler`-era example.
- **Traceback source locations:** Go tracebacks show the Go source files
  (`main.go`) and line numbers, not the Python example files. `suppress`
  suppresses the Go runtime source directory instead of the `click` package.
- **Go-native tracebacks:** the traceback renderer is designed for Go, not
  Python exceptions. It beautifies recovered panic stack traces and `error`
  values (`Unwrap` chains render as `caused by:`), and has no locals panel or
  Python exception concepts (`exception`, `recursive_error`, `suppress`).
- **Random output:** `rainbow` picks random colors; its plain (non-terminal)
  output is identical, but the specific ANSI colors differ per run.
- **Timing:** `layout`, `screen`, `status`, `spinners`, `live_progress`,
  `dynamic_progress`, `jobs`, `fullscreen`, `table_movie`, and
  `top_lite_simulator` are animated or time-based. Their Go ports accept
  `-duration` so they can be run non-interactively for a short time.
- **Python newlines on Windows:** Python text-mode output uses CRLF on
  Windows; compare after stripping `\r`.
