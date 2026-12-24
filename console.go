package rich

// Port of rich/console.py.
//
// This file implements rich.console.Console: construction and configuration,
// terminal detection, style and theme resolution, rendering of renderables
// and strings, measuring, render_lines, printing with ANSI styling, capture
// and buffering, control codes, screen/theme/pager context managers, out,
// input, log, rule, inspect, print_json, render hooks, and text/HTML/SVG
// export. ConsoleOptions and its update helpers are also defined here.
//
// The implementation follows the Python source (ref/rich/rich/console.py):
// default values, the order of operations in print/render/render_lines, the
// error semantics (MissingStyle, NotRenderableError, MarkupError and
// ConsoleError as panics carrying the error value) and the produced ANSI
// output. The HTML and SVG export templates live in export_format.go.
//
// Deliberate differences / limitations:
//   - terminal size detection reads COLUMNS/LINES and falls back to 80x25; it
//     does not query the tty size directly,
//   - legacy Windows detection uses [IsLegacyWindows] (GetConsoleMode VT flag
//     and Windows version via GetWindowsConsoleFeatures),
//   - [Console.Status] is implemented in status.go (with spinner.go and
//     live.go); [Console.PrintException] accepts an error or a
//     *PanicError and renders it with [Traceback] (traceback.go),
//   - Go values that are not renderable are pretty printed with [Pretty]
//     (pretty.go: maps, slices, arrays and structs), falling back to
//     Python-like str() conversion for other types,
//   - with_log_locals is not emulated: Go cannot enumerate frame locals, so
//     traceback locals are supplied explicitly through [Frame.Locals],
//   - [Console.OnBrokenPipe] sets Quiet but does not redirect stdout to the
//     null device as Python's implementation does,
//   - consoleJSONObject and the JSON string helpers below are shared with json.go.

import (
	"fmt"
	"hash/adler32"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// Console color system sentinels.
//
// ColorSystem values 1..4 are defined in color.go and match rich.color.
// The two sentinels below extend that enum for Go callers:
const (
	// ColorSystemNone disables colors (Python's color_system=None).
	ColorSystemNone ColorSystem = 0
	// ColorSystemAuto asks the console to detect the color system from the
	// terminal and the environment (Python's color_system="auto").
	ColorSystemAuto ColorSystem = -1
)

// ColorSystems maps the color system names accepted by Python's Console
// color_system argument on to their values. It mirrors rich.console.COLOR_SYSTEMS.
var ColorSystems = map[string]ColorSystem{
	"standard":  ColorSystemStandard,
	"256":       ColorSystemEightBit,
	"truecolor": ColorSystemTruecolor,
	"windows":   ColorSystemWindows,
}

// Defaults used by the Jupyter environment in Python rich.
const (
	// JupyterDefaultColumns mirrors rich.console.JUPYTER_DEFAULT_COLUMNS.
	JupyterDefaultColumns = 115
	// JupyterDefaultLines mirrors rich.console.JUPYTER_DEFAULT_LINES.
	JupyterDefaultLines = 100
)

// _termColors mirrors rich.console._TERM_COLORS: the suffix of $TERM selects
// the color system.
var consoleTermColors = map[string]ColorSystem{
	"kitty":    ColorSystemEightBit,
	"256color": ColorSystemEightBit,
	"16color":  ColorSystemStandard,
}

// Console is a high level console interface.
//
// It mirrors rich.console.Console. Construct one with [NewConsole] and
// functional options such as [WithWidth], [WithFile] and [WithColorSystem]:
//
//	console := rich.NewConsole(rich.WithColorSystem("truecolor"))
//	console.Print("[bold]Hello[/bold] world")
//
// The exported configuration fields correspond to the public attributes of
// the Python console (File, Stderr, Quiet, TabSize, SoftWrap, Record, Style,
// NoColor, Markup, Emoji, EmojiVariant, Highlight, Highlighter, SafeBox).
// Width, Height, Size, ColorSystem, LegacyWindows, IsTerminal and Encoding are
// exposed as methods because they are computed or tri-state values.
//
// A Console is safe for concurrent use by multiple goroutines (printing from
// several goroutines is serialized), provided its configuration fields are
// not mutated concurrently.
type Console struct {
	// File is the writer output is written to. When nil, output is written to
	// os.Stdout, or to os.Stderr when Stderr is true.
	File io.Writer
	// Stderr selects os.Stderr as the output file when File is nil.
	Stderr bool
	// Quiet suppresses all output: the buffer is discarded instead of being
	// written.
	Quiet bool
	// TabSize is the number of spaces used to replace a tab character. It
	// defaults to 8, the Python default.
	TabSize int
	// SoftWrap enables soft wrap mode by default on Print (disables word
	// wrapping and cropping).
	SoftWrap bool
	// Record enables recording of terminal output for exports.
	Record bool
	// Style is a style applied to all output, or nil for no style.
	Style StyleType
	// NoColor enables no color mode, which removes colors from the output
	// while keeping attributes such as bold. It defaults to true when the
	// NO_COLOR environment variable is set to a non-empty value.
	NoColor bool
	// Markup enables console markup in strings. It defaults to true.
	Markup bool
	// Emoji enables emoji codes such as ":smile:". It defaults to true.
	Emoji bool
	// EmojiVariant is the default variation selector for emoji codes, either
	// "emoji", "text" or "" (none).
	EmojiVariant EmojiVariant
	// Highlight enables automatic highlighting. It defaults to true.
	Highlight bool
	// Highlighter is the default highlighter, ReprHighlighter by default. A
	// nil highlighter disables highlighting, mirroring Python's
	// highlighter=None (which selects NullHighlighter).
	Highlighter Highlighter
	// SafeBox restricts box options that don't render on legacy Windows
	// consoles. It defaults to true.
	SafeBox bool
	// LogTime enables logging of the time by [Console.Log] (Python's
	// log_time argument). It defaults to true.
	LogTime bool
	// LogPath enables logging of the caller path by [Console.Log] (Python's
	// log_path argument). It defaults to true.
	LogPath bool
	// LogTimeFormat is the time format used by [Console.Log]: either a
	// strftime-style format string or a func(time.Time) *Text (Python's
	// log_time_format argument). It defaults to "[%X]".
	LogTimeFormat any
	// GetDatetime returns the current time used by [Console.Log] (Python's
	// get_datetime argument). When nil, time.Now is used.
	GetDatetime func() time.Time
	// GetTime returns the current time in seconds (Python's get_time
	// argument). When nil, monotonic seconds since the process started are
	// returned.
	GetTime func() float64

	// width and height are the explicit size overrides. widthSet/heightSet
	// report whether they were configured (Python's _width is not None).
	width     int
	height    int
	widthSet  bool
	heightSet bool

	// forceTerminal is the tri-state force_terminal setting (nil = detect).
	forceTerminal *bool

	// legacyWindows is the resolved legacy Windows mode. legacyWindowsSet
	// records whether it was configured explicitly.
	legacyWindows    bool
	legacyWindowsSet bool

	// colorSystem is the resolved color system. ColorSystemNone (zero) means
	// colors are disabled, ColorSystemAuto is only used while finalizing.
	colorSystem    ColorSystem
	colorSystemSet bool

	// noColorSet records whether NoColor was configured explicitly rather
	// than derived from the NO_COLOR environment variable.
	noColorSet bool

	// theme is the base theme; themeStack is the active theme stack.
	theme      *Theme
	themeStack *ThemeStack
	themeMu    sync.RWMutex

	// environ overrides os.Environ when non-nil (Python's _environ).
	environ map[string]string

	// forceInteractive is the tri-state force_interactive setting.
	forceInteractive *bool
	// isJupyter reports whether the console renders to a Jupyter notebook.
	isJupyter bool

	// mu guards the output buffer, the capture state, the record buffer and
	// the alternate screen state.
	mu           sync.Mutex
	buffer       []Segment
	bufferIndex  int
	recordBuffer []Segment
	altScreen    bool

	// logRender formats log lines (Python's _log_render). It is configured
	// from LogTime, LogPath and LogTimeFormat when the console is created.
	logRender *LogRender

	// renderHooks is the stack of render hooks (Python's _render_hooks),
	// guarded by mu.
	renderHooks []RenderHook

	// liveStack is the stack of live displays (Python's _live_stack), guarded
	// by mu.
	liveStack []any
}

// consoleProcessStart is the reference point used by the default [Console.GetTime]
// implementation, which mirrors Python's time.monotonic.
var consoleProcessStart = time.Now()

// ConsoleOption configures a [Console] constructed with [NewConsole].
type ConsoleOption func(*Console)

// NewConsole creates a Console, applying the given options over the Python
// defaults (color_system="auto", tab_size=8, markup=true, emoji=true,
// highlight=true, safe_box=true, ReprHighlighter, ...).
//
// Like Python's Console.__init__ it resolves the default theme, the NO_COLOR
// environment variable, the COLUMNS/LINES environment variables and the color
// system after all options have been applied.
func NewConsole(opts ...ConsoleOption) *Console {
	console := &Console{
		TabSize:       8,
		Markup:        true,
		Emoji:         true,
		Highlight:     true,
		SafeBox:       true,
		LogTime:       true,
		LogPath:       true,
		LogTimeFormat: "[%X]",
		Highlighter:   NewReprHighlighter(),
		colorSystem:   ColorSystemAuto,
	}
	for _, option := range opts {
		if option != nil {
			option(console)
		}
	}

	// In Jupyter notebooks the default size is 115x100, unless overridden by
	// JUPYTER_COLUMNS / JUPYTER_LINES. This runs before the COLUMNS / LINES
	// handling, as in Python.
	if console.isJupyter {
		if !console.widthSet {
			if columns, ok := consoleParseEnvInt(console.getEnv("JUPYTER_COLUMNS")); ok {
				console.width = columns
			} else {
				console.width = JupyterDefaultColumns
			}
			console.widthSet = true
		}
		if !console.heightSet {
			if lines, ok := consoleParseEnvInt(console.getEnv("JUPYTER_LINES")); ok {
				console.height = lines
			} else {
				console.height = JupyterDefaultLines
			}
			console.heightSet = true
		}
	}

	// legacy_windows defaults to auto-detection.
	if !console.legacyWindowsSet {
		console.legacyWindows = IsLegacyWindows() && !console.isJupyter
	}
	// no_color defaults to the NO_COLOR environment variable.
	if !console.noColorSet {
		console.NoColor = console.getEnv("NO_COLOR") != ""
	}
	// width / height default from COLUMNS / LINES, as in Python's __init__.
	if !console.widthSet {
		if columns, ok := consoleParseEnvInt(console.getEnv("COLUMNS")); ok {
			console.width = columns - consoleBoolInt(console.legacyWindows)
			console.widthSet = true
		}
	}
	if !console.heightSet {
		if lines, ok := consoleParseEnvInt(console.getEnv("LINES")); ok {
			console.height = lines
			console.heightSet = true
		}
	}
	// force_interactive defaults from TTY_INTERACTIVE.
	if console.forceInteractive == nil {
		if value, ok := console.lookupEnv("TTY_INTERACTIVE"); ok {
			switch value {
			case "0":
				console.forceInteractive = consoleBoolPtr(false)
			case "1":
				console.forceInteractive = consoleBoolPtr(true)
			}
		}
	}
	// The base theme (Python: themes.DEFAULT when no theme is given).
	if console.theme == nil {
		console.theme = NewTheme(nil)
	}
	console.themeStack = NewThemeStack(console.theme)

	// color_system="auto" detects the color system from the environment.
	if !console.colorSystemSet {
		console.colorSystem = console.DetectColorSystem()
	}

	if console.GetDatetime == nil {
		console.GetDatetime = time.Now
	}
	if console.GetTime == nil {
		console.GetTime = func() float64 {
			return time.Since(consoleProcessStart).Seconds()
		}
	}
	console.logRender = NewLogRender(
		WithLogRenderShowTime(console.LogTime),
		WithLogRenderShowPath(console.LogPath),
		WithLogRenderTimeFormat(console.LogTimeFormat),
	)
	return console
}

//
// Console options
//

// WithWidth sets an explicit console width (Python's width argument).
func WithWidth(width int) ConsoleOption {
	return func(console *Console) {
		console.width = width
		console.widthSet = true
	}
}

// WithHeight sets an explicit console height (Python's height argument).
func WithHeight(height int) ConsoleOption {
	return func(console *Console) {
		console.height = height
		console.heightSet = true
	}
}

// WithSize sets both the console width and height.
func WithSize(width, height int) ConsoleOption {
	return func(console *Console) {
		console.width = width
		console.widthSet = true
		console.height = height
		console.heightSet = true
	}
}

// WithColorSystem sets the color system (Python's color_system argument).
//
// system may be:
//   - nil or "none": disable colors (Python's None),
//   - "auto" or [ColorSystemAuto]: detect from the terminal and environment
//     (the default),
//   - a [ColorSystem] value such as [ColorSystemTruecolor], or one of the
//     names "standard", "256", "truecolor" or "windows".
//
// An unknown name or value panics, mirroring the KeyError raised by Python's
// COLOR_SYSTEMS lookup.
func WithColorSystem(system any) ConsoleOption {
	return func(console *Console) {
		switch value := system.(type) {
		case nil:
			console.colorSystem = ColorSystemNone
			console.colorSystemSet = true
		case ColorSystem:
			console.setColorSystem(value)
		case *ColorSystem:
			if value == nil {
				console.colorSystem = ColorSystemNone
				console.colorSystemSet = true
				return
			}
			console.setColorSystem(*value)
		case string:
			console.setColorSystem(ParseColorSystem(value))
		default:
			panic(fmt.Sprintf("rich: unsupported color system type %T", system))
		}
	}
}

// setColorSystem stores a color system value, handling the auto sentinel.
func (c *Console) setColorSystem(system ColorSystem) {
	if system == ColorSystemAuto {
		c.colorSystemSet = false
		return
	}
	switch system {
	case ColorSystemNone, ColorSystemStandard, ColorSystemEightBit, ColorSystemTruecolor, ColorSystemWindows:
		c.colorSystem = system
		c.colorSystemSet = true
	default:
		panic(fmt.Sprintf("rich: invalid color system %d", int(system)))
	}
}

// ParseColorSystem converts a Python style color system name ("standard",
// "256", "truecolor", "windows", "auto" or "none") to a ColorSystem value.
// It panics for unknown names, mirroring the KeyError raised by Python's
// Console constructor.
func ParseColorSystem(name string) ColorSystem {
	switch name {
	case "auto":
		return ColorSystemAuto
	case "none":
		return ColorSystemNone
	}
	if system, ok := ColorSystems[name]; ok {
		return system
	}
	panic(fmt.Sprintf("rich: unknown color system %q", name))
}

// WithForceTerminal enables or disables terminal escape codes. Without this
// option the console auto-detects whether output is a terminal.
func WithForceTerminal(force bool) ConsoleOption {
	return func(console *Console) {
		console.forceTerminal = consoleBoolPtr(force)
	}
}

// WithForceInteractive enables or disables interactive mode. Without this
// option interactive mode is enabled for non-dumb terminals.
func WithForceInteractive(interactive bool) ConsoleOption {
	return func(console *Console) {
		console.forceInteractive = consoleBoolPtr(interactive)
	}
}

// WithForceJupyter marks the console as rendering to a Jupyter notebook,
// which selects truecolor and disables terminal detection.
func WithForceJupyter(jupyter bool) ConsoleOption {
	return func(console *Console) {
		console.isJupyter = jupyter
	}
}

// WithNoColor enables or disables no color mode. Without this option no
// color mode is enabled when the NO_COLOR environment variable is non-empty.
func WithNoColor(noColor bool) ConsoleOption {
	return func(console *Console) {
		console.NoColor = noColor
		console.noColorSet = true
	}
}

// WithMarkup enables or disables console markup. It defaults to true.
func WithMarkup(enabled bool) ConsoleOption {
	return func(console *Console) {
		console.Markup = enabled
	}
}

// WithHighlight enables or disables automatic highlighting. It defaults to
// true.
func WithHighlight(enabled bool) ConsoleOption {
	return func(console *Console) {
		console.Highlight = enabled
	}
}

// WithEmoji enables or disables emoji codes. It defaults to true.
func WithEmoji(enabled bool) ConsoleOption {
	return func(console *Console) {
		console.Emoji = enabled
	}
}

// WithEmojiVariant sets the default variation selector used for emoji codes,
// either [EmojiVariantEmoji], [EmojiVariantText] or "" for none.
func WithEmojiVariant(variant EmojiVariant) ConsoleOption {
	return func(console *Console) {
		console.EmojiVariant = variant
	}
}

// WithTabSize sets the number of spaces used to replace a tab character. It
// defaults to 8.
func WithTabSize(tabSize int) ConsoleOption {
	return func(console *Console) {
		console.TabSize = tabSize
	}
}

// WithLegacyWindows enables or disables legacy Windows mode. Without this
// option legacy Windows mode is auto-detected (currently: off).
func WithLegacyWindows(legacy bool) ConsoleOption {
	return func(console *Console) {
		console.legacyWindows = legacy
		console.legacyWindowsSet = true
	}
}

// WithFile sets the writer output is written to (Python's file argument).
func WithFile(file io.Writer) ConsoleOption {
	return func(console *Console) {
		console.File = file
	}
}

// WithStderr selects os.Stderr as the output file when no file is set
// (Python's stderr argument).
func WithStderr(stderr bool) ConsoleOption {
	return func(console *Console) {
		console.Stderr = stderr
	}
}

// WithTheme sets the theme used to resolve named styles. A nil theme selects
// the default theme (the default styles).
func WithTheme(theme *Theme) ConsoleOption {
	return func(console *Console) {
		console.theme = theme
	}
}

// WithStyle sets a style applied to all output (Python's style argument). It
// may be a [Style], a style definition string, or nil for no style.
func WithStyle(style StyleType) ConsoleOption {
	return func(console *Console) {
		console.Style = style
	}
}

// WithSoftWrap enables soft wrap mode by default on Print.
func WithSoftWrap(softWrap bool) ConsoleOption {
	return func(console *Console) {
		console.SoftWrap = softWrap
	}
}

// WithQuiet suppresses all output.
func WithQuiet(quiet bool) ConsoleOption {
	return func(console *Console) {
		console.Quiet = quiet
	}
}

// WithRecord enables recording of terminal output.
func WithRecord(record bool) ConsoleOption {
	return func(console *Console) {
		console.Record = record
	}
}

// WithSafeBox enables or disables safe box mode for legacy Windows consoles.
// It defaults to true.
func WithSafeBox(safeBox bool) ConsoleOption {
	return func(console *Console) {
		console.SafeBox = safeBox
	}
}

// WithHighlighter sets the default highlighter. Passing nil disables
// highlighting, mirroring Python's highlighter=None.
func WithHighlighter(highlighter Highlighter) ConsoleOption {
	return func(console *Console) {
		console.Highlighter = highlighter
	}
}

// WithEnviron overrides the environment variables read by the console. A nil
// map (the default) reads the process environment with os.LookupEnv.
func WithEnviron(environ map[string]string) ConsoleOption {
	return func(console *Console) {
		console.environ = environ
	}
}

// WithLogTime enables or disables logging of the time by [Console.Log]
// (Python's log_time argument). It defaults to true.
func WithLogTime(logTime bool) ConsoleOption {
	return func(console *Console) {
		console.LogTime = logTime
	}
}

// WithLogPath enables or disables logging of the caller path by
// [Console.Log] (Python's log_path argument). It defaults to true.
func WithLogPath(logPath bool) ConsoleOption {
	return func(console *Console) {
		console.LogPath = logPath
	}
}

// WithLogTimeFormat sets the time format used by [Console.Log] (Python's
// log_time_format argument): either a strftime-style format string or a
// func(time.Time) *Text.
func WithLogTimeFormat(format any) ConsoleOption {
	return func(console *Console) {
		console.LogTimeFormat = format
	}
}

// WithGetDatetime sets the function returning the current time used by
// [Console.Log] (Python's get_datetime argument).
func WithGetDatetime(getDatetime func() time.Time) ConsoleOption {
	return func(console *Console) {
		console.GetDatetime = getDatetime
	}
}

// WithGetTime sets the function returning the current time in seconds
// (Python's get_time argument).
func WithGetTime(getTime func() float64) ConsoleOption {
	return func(console *Console) {
		console.GetTime = getTime
	}
}

//
// Environment helpers
//

// lookupEnv reads an environment variable, preferring the configured
// environ map over the process environment.
func (c *Console) lookupEnv(name string) (string, bool) {
	if c.environ != nil {
		value, ok := c.environ[name]
		return value, ok
	}
	return os.LookupEnv(name)
}

// getEnv reads an environment variable, returning "" when it is not set.
func (c *Console) getEnv(name string) string {
	value, _ := c.lookupEnv(name)
	return value
}

// consoleParseEnvInt parses an environment value the way Python's
// str.isdigit() + int() does: only non-empty strings of decimal digits are
// accepted.
func consoleParseEnvInt(value string) (int, bool) {
	if value == "" {
		return 0, false
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return 0, false
		}
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}
	return number, true
}

// consoleBoolInt converts a boolean to 0 or 1 (Python's int(b)).
func consoleBoolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// consoleBoolPtr returns a pointer to a copy of value.
func consoleBoolPtr(value bool) *bool {
	return &value
}

// consoleBoolOr returns *value when value is non-nil, otherwise defaultValue.
// It mirrors Python's `value or (value is None and default)` used for the
// tri-state emoji/markup/highlight flags.
func consoleBoolOr(value *bool, defaultValue bool) bool {
	if value != nil {
		return *value
	}
	return defaultValue
}

// consoleIntPtr returns a pointer to a copy of value.
func consoleIntPtr(value int) *int {
	return &value
}

// DetectLegacyWindows reports whether output is written to a legacy Windows
// console. It mirrors rich.console.detect_legacy_windows: on Windows, legacy
// mode is used when the console does not support virtual terminal processing.
// Use [WithLegacyWindows] to override the result.
func DetectLegacyWindows() bool {
	return IsLegacyWindows()
}

// detectLegacyWindows is the internal alias of [DetectLegacyWindows].
func detectLegacyWindows() bool {
	return DetectLegacyWindows()
}

// consoleIsConsoleFile reports whether w is an *os.File attached to a
// character device (a console or terminal).
func consoleIsConsoleFile(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

//
// Terminal and environment detection
//

// outputFile returns the writer output is written to. Like Python's
// Console.file property it unwraps a [FileProxy] (via its RichProxiedFile
// method) and falls back to [NULL_FILE] when no file is available.
func (c *Console) outputFile() io.Writer {
	var file io.Writer
	switch {
	case c.File != nil:
		file = c.File
	case c.Stderr:
		file = os.Stderr
	default:
		file = os.Stdout
	}
	if proxied, ok := file.(interface{ RichProxiedFile() io.Writer }); ok {
		file = proxied.RichProxiedFile()
	}
	if file == nil {
		return NULL_FILE
	}
	return file
}

// SetFile sets the writer output is written to (Python's file setter). It is
// equivalent to assigning to the File field.
func (c *Console) SetFile(file io.Writer) {
	c.File = file
}

// IsTerminal reports whether the console is writing to a terminal capable of
// understanding escape sequences. It mirrors Console.is_terminal.
//
// The FORCE_COLOR and TTY_COMPATIBLE environment variables are honoured, as
// in Python rich.
func (c *Console) IsTerminal() bool {
	if c.forceTerminal != nil {
		return *c.forceTerminal
	}
	if c.isJupyter {
		return false
	}
	if value, ok := c.lookupEnv("TTY_COMPATIBLE"); ok {
		if value == "0" {
			return false
		}
		if value == "1" {
			return true
		}
	}
	if value, ok := c.lookupEnv("FORCE_COLOR"); ok {
		return value != ""
	}
	file := c.outputFile()
	if file == nil {
		return false
	}
	// Writers that know whether they are attached to a terminal may say so.
	if terminal, ok := file.(interface{ IsTerminal() bool }); ok {
		return terminal.IsTerminal()
	}
	// *os.File (os.Stdout, os.Stderr, ...) : character devices are terminals.
	if osFile, ok := file.(*os.File); ok {
		info, err := osFile.Stat()
		if err != nil {
			return false
		}
		return info.Mode()&os.ModeCharDevice != 0
	}
	return false
}

// IsDumbTerminal reports whether the console is writing to a dumb terminal
// (TERM is "dumb" or "unknown"). It mirrors Console.is_dumb_terminal.
func (c *Console) IsDumbTerminal() bool {
	term := strings.ToLower(c.getEnv("TERM"))
	isDumb := term == "dumb" || term == "unknown"
	return c.IsTerminal() && isDumb
}

// IsInteractive reports whether the console is interactive: a non-dumb
// terminal, or the value configured with [WithForceInteractive] or the
// TTY_INTERACTIVE environment variable. It mirrors Console.is_interactive.
func (c *Console) IsInteractive() bool {
	if c.forceInteractive != nil {
		return *c.forceInteractive
	}
	return c.IsTerminal() && !c.IsDumbTerminal()
}

// LegacyWindows reports whether legacy Windows mode is enabled. It mirrors
// Console.legacy_windows.
func (c *Console) LegacyWindows() bool {
	return c.legacyWindows
}

// IsJupyter reports whether the console renders to a Jupyter notebook.
func (c *Console) IsJupyter() bool {
	return c.isJupyter
}

// Encoding returns the encoding of the console file, e.g. "utf-8".
// It mirrors Console.encoding.
func (c *Console) Encoding() string {
	if file := c.outputFile(); file != nil {
		if encoder, ok := file.(interface{ Encoding() string }); ok {
			if value := encoder.Encoding(); value != "" {
				return strings.ToLower(value)
			}
		}
	}
	return "utf-8"
}

// ColorSystem returns the color system used by the console, or
// [ColorSystemNone] (0) when colors are disabled. It is the Go equivalent of
// Console.color_system (which returns a name string or None in Python).
func (c *Console) ColorSystem() ColorSystem {
	return c.colorSystem
}

// ColorSystemName returns the Python name of the console color system, for
// example "standard", "256", "truecolor" or "windows", or "" when colors are
// disabled. It mirrors the string returned by Python's Console.color_system.
func (c *Console) ColorSystemName() string {
	switch c.colorSystem {
	case ColorSystemStandard:
		return "standard"
	case ColorSystemEightBit:
		return "256"
	case ColorSystemTruecolor:
		return "truecolor"
	case ColorSystemWindows:
		return "windows"
	}
	return ""
}

// DetectColorSystem detects the color system from the terminal and
// environment variables. It mirrors Console._detect_color_system.
func (c *Console) DetectColorSystem() ColorSystem {
	if c.isJupyter {
		return ColorSystemTruecolor
	}
	if !c.IsTerminal() || c.IsDumbTerminal() {
		return ColorSystemNone
	}
	if runtime.GOOS == "windows" {
		if c.legacyWindows {
			return ColorSystemWindows
		}
		// Python asks the Windows console for its features: a modern console
		// with truecolor support uses 24-bit color, otherwise 256 colors.
		if GetWindowsConsoleFeatures().Truecolor {
			return ColorSystemTruecolor
		}
		return ColorSystemEightBit
	}
	colorTerm := strings.ToLower(strings.TrimSpace(c.getEnv("COLORTERM")))
	if colorTerm == "truecolor" || colorTerm == "24bit" {
		return ColorSystemTruecolor
	}
	term := strings.ToLower(strings.TrimSpace(c.getEnv("TERM")))
	// Python: _term_name, _hyphen, colors = term.rpartition("-").
	colors := term
	if index := strings.LastIndex(term, "-"); index >= 0 {
		colors = term[index+1:]
	}
	if system, ok := consoleTermColors[colors]; ok {
		return system
	}
	return ColorSystemStandard
}

//
// Size
//

// Size returns the size of the console. It mirrors Console.size.
//
// Explicitly configured width/height take precedence; otherwise the size is
// taken from the COLUMNS and LINES environment variables, falling back to
// 80x25. A dumb terminal always reports 80x25. Querying the size of a real
// terminal file descriptor is not implemented yet.
func (c *Console) Size() Size {
	legacy := c.legacyWindows
	if c.widthSet && c.heightSet {
		return Size{Width: c.width - consoleBoolInt(legacy), Height: c.height}
	}
	if c.IsDumbTerminal() {
		return Size{Width: 80, Height: 25}
	}

	width, height := 0, 0
	if columns, ok := consoleParseEnvInt(c.getEnv("COLUMNS")); ok {
		width = columns
	}
	if lines, ok := consoleParseEnvInt(c.getEnv("LINES")); ok {
		height = lines
	}
	if width == 0 {
		width = 80
	}
	if height == 0 {
		height = 25
	}
	if c.widthSet {
		width = c.width
	} else {
		width -= consoleBoolInt(legacy)
	}
	if c.heightSet {
		height = c.height
	}
	return Size{Width: width, Height: height}
}

// Width returns the width of the console in cells. It mirrors Console.width.
func (c *Console) Width() int {
	return c.Size().Width
}

// Height returns the height of the console in lines. It mirrors
// Console.height.
func (c *Console) Height() int {
	return c.Size().Height
}

// SetWidth sets an explicit console width. It mirrors the width setter.
func (c *Console) SetWidth(width int) {
	c.width = width
	c.widthSet = true
}

// SetHeight sets an explicit console height. It mirrors the height setter.
func (c *Console) SetHeight(height int) {
	c.height = height
	c.heightSet = true
}

// SetSize sets the console width and height. It mirrors the size setter.
func (c *Console) SetSize(width, height int) {
	c.width = width
	c.widthSet = true
	c.height = height
	c.heightSet = true
}

// Options returns the default console options. It mirrors Console.options.
func (c *Console) Options() ConsoleOptions {
	size := c.Size()
	return ConsoleOptions{
		Size:          size,
		MaxHeight:     size.Height,
		LegacyWindows: c.legacyWindows,
		MinWidth:      1,
		MaxWidth:      size.Width,
		Encoding:      c.Encoding(),
		IsTerminal:    c.IsTerminal(),
	}
}

//
// Themes and styles
//

// PushTheme pushes a theme on to the top of the theme stack. When inherit is
// true (the default) the styles of the current theme are inherited and
// overridden by the new theme. It mirrors Console.push_theme.
func (c *Console) PushTheme(theme *Theme, inherit ...bool) {
	c.themeMu.Lock()
	defer c.themeMu.Unlock()
	c.themeStack.PushTheme(theme, inherit...)
}

// PopTheme pops the top-most theme from the theme stack, restoring the
// previous theme. It mirrors Console.pop_theme and returns a
// *[ThemeStackError] when only the base theme remains.
func (c *Console) PopTheme() error {
	c.themeMu.Lock()
	defer c.themeMu.Unlock()
	return c.themeStack.PopTheme()
}

// ThemeStack returns the console's theme stack (Python's _theme_stack
// property). It is safe to read with the stack's own methods, but callers
// should generally prefer [Console.PushTheme] and [Console.PopTheme].
func (c *Console) ThemeStack() *ThemeStack {
	return c.themeStack
}

// GetStyle gets a Style instance by its theme name, by parsing a style
// definition, or from a Style value. It mirrors Console.get_style, with the
// optional Python `default` argument represented as an optional value in
// defaults.
//
// The accepted values are:
//   - a [Style] (or *Style): returned as is,
//   - a string: looked up in the current theme, otherwise parsed with
//     [ParseStyle],
//   - nil: the first default style, or [NullStyle] when no default is given.
//
// When a string is neither in the theme nor a valid style definition, the
// first default style is returned if one was supplied; otherwise GetStyle
// panics with a *[MissingStyle] error (the Go equivalent of Python raising
// MissingStyle).
//
// As in Python, styles from the theme that have a link are copied so that
// updating the link can not mutate the theme.
func (c *Console) GetStyle(style StyleType, defaults ...Style) Style {
	var defaultStyle *Style
	if len(defaults) > 0 {
		value := defaults[0]
		defaultStyle = &value
	}
	withDefault := func() Style {
		if defaultStyle != nil {
			return *defaultStyle
		}
		return NullStyle()
	}

	switch value := style.(type) {
	case nil:
		return withDefault()
	case Style:
		return value
	case *Style:
		if value != nil {
			return *value
		}
		return withDefault()
	case string:
		themeStyle, found := c.lookupThemeStyle(value)
		if found {
			if styleLinkTruthy(themeStyle.Link) {
				return themeStyle.Copy()
			}
			return themeStyle
		}
		parsed, err := ParseStyle(value)
		if err == nil {
			return parsed
		}
		if defaultStyle != nil {
			return *defaultStyle
		}
		panic(&MissingStyle{Message: fmt.Sprintf("Failed to get style %s; %s", colorPyRepr(value), err.Error())})
	default:
		if defaultStyle != nil {
			return *defaultStyle
		}
		panic(&MissingStyle{Message: fmt.Sprintf("Failed to get style %v; unsupported style type %T", style, style)})
	}
}

// lookupThemeStyle looks up a style name in the current theme.
func (c *Console) lookupThemeStyle(name string) (Style, bool) {
	if c == nil {
		style, ok := DefaultStyles[name]
		return style, ok
	}
	c.themeMu.RLock()
	defer c.themeMu.RUnlock()
	if c.themeStack == nil {
		return Style{}, false
	}
	return c.themeStack.Get(name)
}

//
// Renderable conversion
//

// consoleNewLine is a renderable that generates newline(s). It is the
// unexported counterpart of rich.console.NewLine used when Print is called
// without objects.
type consoleNewLine struct {
	count int
}

// Render implements [Renderable].
func (n consoleNewLine) Render(console *Console, options ConsoleOptions) []Segment {
	return []Segment{{Text: strings.Repeat("\n", n.count)}}
}

// RenderStrOption configures [Console.RenderStr].
type RenderStrOption func(*renderStrOptions)

// renderStrOptions carries the arguments of Console.render_str. The boolean
// and pointer fields are tri-state: nil means "use the console default".
type renderStrOptions struct {
	style       StyleType
	justify     *JustifyMethod
	overflow    *OverflowMethod
	emoji       *bool
	markup      *bool
	highlight   *bool
	highlighter Highlighter
}

// WithRenderStrStyle sets the base style of the rendered text.
func WithRenderStrStyle(style StyleType) RenderStrOption {
	return func(options *renderStrOptions) {
		options.style = style
	}
}

// WithRenderStrJustify sets the justify method of the rendered text.
func WithRenderStrJustify(justify JustifyMethod) RenderStrOption {
	return func(options *renderStrOptions) {
		value := justify
		options.justify = &value
	}
}

// WithRenderStrOverflow sets the overflow method of the rendered text.
func WithRenderStrOverflow(overflow OverflowMethod) RenderStrOption {
	return func(options *renderStrOptions) {
		value := overflow
		options.overflow = &value
	}
}

// WithRenderStrEmoji overrides the console emoji setting for this call.
func WithRenderStrEmoji(emoji bool) RenderStrOption {
	return func(options *renderStrOptions) {
		options.emoji = consoleBoolPtr(emoji)
	}
}

// WithRenderStrMarkup overrides the console markup setting for this call.
func WithRenderStrMarkup(markup bool) RenderStrOption {
	return func(options *renderStrOptions) {
		options.markup = consoleBoolPtr(markup)
	}
}

// WithRenderStrHighlight overrides the console highlight setting for this
// call.
func WithRenderStrHighlight(highlight bool) RenderStrOption {
	return func(options *renderStrOptions) {
		options.highlight = consoleBoolPtr(highlight)
	}
}

// WithRenderStrHighlighter overrides the console highlighter for this call.
func WithRenderStrHighlighter(highlighter Highlighter) RenderStrOption {
	return func(options *renderStrOptions) {
		options.highlighter = highlighter
	}
}

// RenderStr converts a string to a Text instance, applying markup, emoji
// replacement and highlighting according to the console settings and the
// options. It mirrors Console.render_str.
//
// Malformed markup panics with a *[MarkupError] error, mirroring the
// MarkupError raised by Python.
//
// Note that when highlighting is enabled the returned text is rebuilt from
// the plain string (only spans are preserved), so a base style given with
// [WithRenderStrStyle] is dropped, exactly as in Python rich.
func (c *Console) RenderStr(text string, opts ...RenderStrOption) *Text {
	var options renderStrOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return c.renderStr(text, options)
}

// renderStr implements Console.render_str.
func (c *Console) renderStr(text string, options renderStrOptions) *Text {
	emojiEnabled := consoleBoolOr(options.emoji, c.Emoji)
	markupEnabled := consoleBoolOr(options.markup, c.Markup)
	highlightEnabled := consoleBoolOr(options.highlight, c.Highlight)

	var richText *Text
	if markupEnabled {
		rendered, err := RenderMarkup(text, options.style, emojiEnabled, c.EmojiVariant)
		if err != nil {
			panic(err)
		}
		rendered.SetJustify(options.justify)
		rendered.SetOverflow(options.overflow)
		richText = rendered
	} else {
		plain := text
		if emojiEnabled {
			plain = EmojiReplace(text, c.EmojiVariant)
		}
		richText = NewText(plain, WithTextStyle(options.style))
		richText.SetJustify(options.justify)
		richText.SetOverflow(options.overflow)
	}

	if highlightEnabled {
		highlighter := options.highlighter
		if highlighter == nil {
			highlighter = c.Highlighter
		}
		plain := richText.Plain()
		var highlightText *Text
		if highlighter != nil {
			highlighted, err := Highlight(highlighter, plain)
			if err == nil {
				highlightText = highlighted
			}
		}
		if highlightText == nil {
			// A nil highlighter behaves like Python's NullHighlighter: the
			// text is rebuilt from the plain string.
			highlightText = NewText(plain)
		}
		highlightText.CopyStyles(richText)
		return highlightText
	}
	return richText
}

//
// Rendering
//

// Render renders an object in to a slice of segments. It mirrors
// Console.render.
//
// renderable may be a string (rendered with markup/highlighting according to
// options), a [Text], a [Segment], any [Renderable], or nil (which renders
// nothing). Other values panic with a *[NotRenderableError] error, mirroring
// the NotRenderableError raised by Python.
//
// When options is nil the console's default options are used. If the maximum
// width is less than one, nothing is rendered.
func (c *Console) Render(renderable RenderableType, options *ConsoleOptions) []Segment {
	renderOptions := c.Options()
	if options != nil {
		renderOptions = *options
	}
	if renderOptions.MaxWidth < 1 {
		// No space to render anything. This prevents potential recursion
		// errors.
		return nil
	}

	// Python's render calls rich_cast(renderable) before dispatching.
	if _, ok := renderable.(RichCast); ok {
		renderable = RichCastValue(renderable)
	}

	switch value := renderable.(type) {
	case nil:
		return nil
	case string:
		text := c.renderStr(value, renderStrOptions{
			highlight: renderOptions.Highlight,
			markup:    renderOptions.Markup,
		})
		return text.Render(c, renderOptions)
	case Text:
		copied := value
		return copied.Render(c, renderOptions)
	case *Text:
		if value == nil {
			return nil
		}
		return value.Render(c, renderOptions)
	case Segment:
		return []Segment{value}
	case *Segment:
		if value == nil {
			return nil
		}
		return []Segment{*value}
	case Renderable:
		return value.Render(c, renderOptions)
	default:
		panic(&NotRenderableError{Message: fmt.Sprintf(
			"Unable to render %v; A str, Segment or object with __rich_console__ method is required",
			renderable,
		)})
	}
}

// RenderLinesOption configures the optional keyword arguments of
// [Console.RenderLines].
type RenderLinesOption func(*renderLinesOptions)

// renderLinesOptions carries the arguments of Console.render_lines.
type renderLinesOptions struct {
	style    StyleType
	pad      bool
	newLines bool
}

// WithRenderLinesStyle sets the style applied to the rendered segments and to
// padding (Python's style argument). It accepts a [Style], a *Style, a style
// name or definition string, or nil.
func WithRenderLinesStyle(style StyleType) RenderLinesOption {
	return func(options *renderLinesOptions) {
		options.style = style
	}
}

// WithRenderLinesPad enables or disables padding of lines shorter than the
// render width (Python's pad argument). Padding is enabled by default.
func WithRenderLinesPad(pad bool) RenderLinesOption {
	return func(options *renderLinesOptions) {
		options.pad = pad
	}
}

// WithRenderLinesNewLines controls whether newline characters are included
// at the end of lines (Python's new_lines argument). They are excluded by
// default.
func WithRenderLinesNewLines(newLines bool) RenderLinesOption {
	return func(options *renderLinesOptions) {
		options.newLines = newLines
	}
}

// resolveOptionalStyle converts an optional style value to a *Style, returning
// nil for nil or null styles and resolving style names with [Console.GetStyle].
func (c *Console) resolveOptionalStyle(style StyleType) *Style {
	switch value := style.(type) {
	case nil:
		return nil
	case Style:
		if value.IsNull() {
			return nil
		}
		copied := value
		return &copied
	case *Style:
		if value == nil || value.IsNull() {
			return nil
		}
		return value
	case string:
		resolved := c.GetStyle(value)
		if resolved.IsNull() {
			return nil
		}
		return &resolved
	default:
		resolved := c.GetStyle(value)
		if resolved.IsNull() {
			return nil
		}
		return &resolved
	}
}

// RenderLines renders an object in to a list of lines, where every line is a
// slice of segments. It mirrors Console.render_lines.
//
// The output is useful when further formatting of rendered console text is
// required, such as a Panel drawing a border around a renderable object.
//
// Options: [WithRenderLinesStyle] applies a style to the rendered segments
// and padding, [WithRenderLinesPad] enables/disables padding (default true)
// and [WithRenderLinesNewLines] appends "\n" to each line (default false).
// When the options specify a height, the number of lines is limited to that
// height and shorter output is padded with blank lines.
func (c *Console) RenderLines(renderable RenderableType, options *ConsoleOptions, opts ...RenderLinesOption) [][]Segment {
	renderOptions := c.Options()
	if options != nil {
		renderOptions = *options
	}
	lineOptions := renderLinesOptions{pad: true}
	for _, option := range opts {
		if option != nil {
			option(&lineOptions)
		}
	}
	style := c.resolveOptionalStyle(lineOptions.style)

	rendered := c.Render(renderable, &renderOptions)
	if style != nil {
		rendered = ApplyStyle(rendered, style, nil)
	}

	lines := SplitAndCropLines(
		rendered,
		renderOptions.MaxWidth,
		WithSegmentStyle(style),
		WithSegmentPad(lineOptions.pad),
		WithSegmentIncludeNewLines(lineOptions.newLines),
	)

	if renderOptions.Height != nil {
		renderHeight := *renderOptions.Height
		if renderHeight < 0 {
			renderHeight = 0
		}
		if len(lines) > renderHeight {
			lines = lines[:renderHeight]
		}
		extraLines := *renderOptions.Height - len(lines)
		if extraLines > 0 {
			blank := Segment{Text: strings.Repeat(" ", renderOptions.MaxWidth), Style: style}
			for index := 0; index < extraLines; index++ {
				if lineOptions.newLines {
					lines = append(lines, []Segment{blank, Line()})
				} else {
					lines = append(lines, []Segment{blank})
				}
			}
		}
	}
	return lines
}

// Measure measures a renderable: it returns the minimum and maximum number of
// cells required to render it. It mirrors Console.measure.
//
// When options is nil the console's default options are used.
func (c *Console) Measure(renderable RenderableType, options *ConsoleOptions) Measurement {
	measureOptions := c.Options()
	if options != nil {
		measureOptions = *options
	}
	return Measurement{}.Get(c, measureOptions, renderable)
}

//
// Printing
//

// printOptions carries the keyword arguments of Console.print.
type printOptions struct {
	sep          string
	end          string
	style        StyleType
	justify      *JustifyMethod
	overflow     *OverflowMethod
	noWrap       *bool
	emoji        *bool
	markup       *bool
	highlight    *bool
	width        *int
	height       *int
	crop         bool
	softWrap     *bool
	newLineStart bool
}

// PrintOption configures [Console.PrintWith], the Go equivalent of the
// keyword arguments of Python's Console.print.
type PrintOption func(*printOptions)

// defaultPrintOptions mirrors the Python defaults: sep=" ", end="\n",
// crop=true.
func defaultPrintOptions() printOptions {
	return printOptions{sep: " ", end: "\n", crop: true}
}

// WithPrintSep sets the string written between objects (Python's sep).
func WithPrintSep(sep string) PrintOption {
	return func(options *printOptions) {
		options.sep = sep
	}
}

// WithPrintEnd sets the string written at the end of the output (Python's
// end). It defaults to "\n".
func WithPrintEnd(end string) PrintOption {
	return func(options *printOptions) {
		options.end = end
	}
}

// WithPrintStyle sets a style applied to the output (Python's style).
func WithPrintStyle(style StyleType) PrintOption {
	return func(options *printOptions) {
		options.style = style
	}
}

// WithPrintJustify sets the justify method (Python's justify).
func WithPrintJustify(justify JustifyMethod) PrintOption {
	return func(options *printOptions) {
		options.justify = &justify
	}
}

// WithPrintOverflow sets the overflow method (Python's overflow).
func WithPrintOverflow(overflow OverflowMethod) PrintOption {
	return func(options *printOptions) {
		options.overflow = &overflow
	}
}

// WithPrintNoWrap enables or disables word wrapping (Python's no_wrap).
func WithPrintNoWrap(noWrap bool) PrintOption {
	return func(options *printOptions) {
		options.noWrap = consoleBoolPtr(noWrap)
	}
}

// WithPrintEmoji overrides the console emoji setting for this call.
func WithPrintEmoji(emoji bool) PrintOption {
	return func(options *printOptions) {
		options.emoji = consoleBoolPtr(emoji)
	}
}

// WithPrintMarkup overrides the console markup setting for this call.
func WithPrintMarkup(markup bool) PrintOption {
	return func(options *printOptions) {
		options.markup = consoleBoolPtr(markup)
	}
}

// WithPrintHighlight overrides the console highlight setting for this call.
func WithPrintHighlight(highlight bool) PrintOption {
	return func(options *printOptions) {
		options.highlight = consoleBoolPtr(highlight)
	}
}

// WithPrintWidth sets the output width (Python's width). It is clamped to the
// console width.
func WithPrintWidth(width int) PrintOption {
	return func(options *printOptions) {
		options.width = consoleIntPtr(width)
	}
}

// WithPrintHeight sets the output height (Python's height).
func WithPrintHeight(height int) PrintOption {
	return func(options *printOptions) {
		options.height = consoleIntPtr(height)
	}
}

// WithPrintCrop enables or disables cropping output to the console width
// (Python's crop). Cropping is enabled by default.
func WithPrintCrop(crop bool) PrintOption {
	return func(options *printOptions) {
		options.crop = crop
	}
}

// WithPrintSoftWrap enables or disables soft wrap mode for this call
// (Python's soft_wrap). Soft wrap disables word wrapping and cropping.
func WithPrintSoftWrap(softWrap bool) PrintOption {
	return func(options *printOptions) {
		options.softWrap = consoleBoolPtr(softWrap)
	}
}

// WithPrintNewLineStart inserts a new line at the start when the output
// contains more than one line (Python's new_line_start).
func WithPrintNewLineStart(newLineStart bool) PrintOption {
	return func(options *printOptions) {
		options.newLineStart = newLineStart
	}
}

// Print prints objects to the console, with the Python defaults: objects are
// separated by a space and the output ends with a newline. It mirrors
// Console.print.
//
// Strings are rendered as console markup and highlighted; [Text] values keep
// their styles; [Renderable] values (including [Segment] values) are rendered
// through the console protocol; other values are converted to strings the way
// Python's str() would for the common Go types (nil renders as "None", bool
// as "True"/"False") and highlighted.
func (c *Console) Print(objects ...any) {
	c.printObjects(objects, defaultPrintOptions())
}

// Println is a Go-style alias for [Console.Print]: it prints objects with the
// Python defaults (separator " ", ending "\n").
func (c *Console) Println(objects ...any) {
	c.printObjects(objects, defaultPrintOptions())
}

// PrintWith prints objects with the keyword arguments of Python's
// Console.print. Use the WithPrint* options to set them:
//
//	console.PrintWith([]any{"Hello", "world"}, rich.WithPrintSep("-"), rich.WithPrintEnd("!"))
func (c *Console) PrintWith(objects []any, opts ...PrintOption) {
	options := defaultPrintOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	c.printObjects(objects, options)
}

// printObjects implements Console.print.
func (c *Console) printObjects(objects []any, options printOptions) {
	if len(objects) == 0 {
		if options.end == "\n" {
			objects = []any{consoleNewLine{count: 1}}
		} else {
			objects = []any{""}
		}
	}

	softWrap := options.softWrap
	if softWrap == nil {
		softWrap = consoleBoolPtr(c.SoftWrap)
	}
	noWrap := options.noWrap
	overflow := options.overflow
	crop := options.crop
	if *softWrap {
		if noWrap == nil {
			noWrap = consoleBoolPtr(true)
		}
		if overflow == nil {
			value := OverflowIgnore
			overflow = &value
		}
		crop = false
	}

	c.enterBuffer()
	defer c.exitBuffer()

	renderables := c.collectRenderables(objects, options)
	for _, hook := range c.getRenderHooks() {
		renderables = hook.ProcessRenderables(renderables)
	}

	renderOptions := c.Options()
	renderOptions.Justify = options.justify
	renderOptions.Overflow = overflow
	if options.width != nil {
		width := *options.width
		if consoleWidth := c.Width(); width > consoleWidth {
			width = consoleWidth
		}
		renderOptions = renderOptions.WithWidth(width)
	}
	renderOptions = renderOptions.WithHeight(options.height)
	renderOptions.NoWrap = noWrap
	renderOptions.Markup = options.markup
	renderOptions.Highlight = options.highlight

	newSegments := make([]Segment, 0)
	if options.style == nil {
		for _, renderable := range renderables {
			newSegments = append(newSegments, c.Render(renderable, &renderOptions)...)
		}
	} else {
		renderStyle := c.GetStyle(options.style)
		newLine := Line()
		for _, renderable := range renderables {
			for _, terminator := range SplitLinesTerminator(c.Render(renderable, &renderOptions)) {
				newSegments = append(newSegments, ApplyStyle(terminator.Line, &renderStyle, nil)...)
				if terminator.NewLine {
					newSegments = append(newSegments, newLine)
				}
			}
		}
	}

	if options.newLineStart {
		var text strings.Builder
		for _, segment := range newSegments {
			text.WriteString(segment.Text)
		}
		if len(pySplitLines(text.String())) > 1 {
			newSegments = append([]Segment{Line()}, newSegments...)
		}
	}

	if crop {
		for _, line := range SplitAndCropLines(newSegments, c.Width(), WithSegmentPad(false)) {
			c.appendBuffer(line...)
		}
	} else {
		c.appendBuffer(newSegments...)
	}
}

// collectRenderables combines a number of objects and text into renderables,
// mirroring Console._collect_renderables.
func (c *Console) collectRenderables(objects []any, options printOptions) []RenderableType {
	renderables := make([]RenderableType, 0, len(objects))
	texts := make([]*Text, 0, len(objects))
	highlightEnabled := consoleBoolOr(options.highlight, c.Highlight)

	appendRenderable := func(renderable RenderableType) {
		if options.justify != nil {
			switch *options.justify {
			case JustifyLeft, JustifyCenter, JustifyRight:
				renderable = NewAlign(renderable, AlignMethod(*options.justify))
			}
		}
		renderables = append(renderables, renderable)
	}

	flushText := func() {
		if len(texts) == 0 {
			return
		}
		sepText := NewText(options.sep)
		sepText.SetJustify(options.justify)
		sepText.SetEnd(options.end)
		renderables = append(renderables, sepText.Join(texts...))
		texts = texts[:0]
	}

	plainText := func(value any) *Text {
		text := consoleString(value)
		if highlightEnabled && c.Highlighter != nil {
			if highlighted, err := Highlight(c.Highlighter, text); err == nil {
				return highlighted
			}
		}
		return NewText(text)
	}

	prettyHighlighter := Highlighter(NewNullHighlighter())
	if highlightEnabled && c.Highlighter != nil {
		prettyHighlighter = c.Highlighter
	}

	for _, object := range objects {
		if _, ok := object.(RichCast); ok {
			object = RichCastValue(object)
		}
		switch value := object.(type) {
		case nil:
			texts = append(texts, plainText(nil))
		case string:
			texts = append(texts, c.renderStr(value, renderStrOptions{
				emoji:     options.emoji,
				markup:    options.markup,
				highlight: options.highlight,
			}))
		case Text:
			copied := value
			texts = append(texts, &copied)
		case *Text:
			if value == nil {
				texts = append(texts, plainText(nil))
			} else {
				texts = append(texts, value)
			}
		case Segment:
			flushText()
			appendRenderable(value)
		case *Segment:
			if value == nil {
				texts = append(texts, plainText(nil))
			} else {
				flushText()
				appendRenderable(*value)
			}
		case Renderable:
			flushText()
			appendRenderable(value)
		default:
			if consoleIsExpandable(value) {
				flushText()
				appendRenderable(NewPretty(value, WithPrettyHighlighter(prettyHighlighter)))
			} else {
				texts = append(texts, plainText(value))
			}
		}
	}
	flushText()

	if c.Style != nil {
		style := c.GetStyle(c.Style)
		for index, renderable := range renderables {
			renderables[index] = Styled{Renderable: renderable, Style: style}
		}
	}
	return renderables
}

// consoleIsExpandable reports whether a value should be rendered by the pretty
// printer, mirroring rich.pretty.is_expandable for Go values.
func consoleIsExpandable(value any) bool {
	if value == nil {
		return false
	}
	if _, ok := value.(error); ok {
		return false
	}
	if _, ok := value.(interface{ Repr() string }); ok {
		return true
	}
	valueOf := reflect.ValueOf(value)
	if valueOf.Kind() == reflect.Pointer {
		if valueOf.IsNil() {
			return false
		}
		// The pretty printer dereferences pointers, so pointer values
		// render like the value they point to.
		return true
	}
	switch valueOf.Kind() {
	case reflect.Map, reflect.Array:
		return true
	case reflect.Struct:
		// The pretty printer renders types with a String method as a
		// plain string, matching their str() representation.
		_, isStringer := value.(fmt.Stringer)
		return !isStringer
	case reflect.Slice:
		// The pretty printer formats []byte like Python bytes; other
		// slices are formatted like Python lists.
		return true
	}
	return false
}

// consoleString converts a value to a string the way Python's str() would for
// the common Go value types: nil becomes "None", bool becomes "True"/"False"
// and floats keep a decimal point.
func consoleString(value any) string {
	switch typed := value.(type) {
	case nil:
		return "None"
	case string:
		return typed
	case bool:
		if typed {
			return "True"
		}
		return "False"
	case float64:
		return stylePyFloatRepr(typed)
	case float32:
		return stylePyFloatRepr(float64(typed))
	case error:
		if consoleIsNilInterfaceValue(typed) {
			return "None"
		}
		return typed.Error()
	case fmt.Stringer:
		if consoleIsNilInterfaceValue(typed) {
			return "None"
		}
		return typed.String()
	}
	valueOf := reflect.ValueOf(value)
	switch valueOf.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(valueOf.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(valueOf.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return stylePyFloatRepr(valueOf.Float())
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if valueOf.IsNil() {
			return "None"
		}
	}
	return fmt.Sprint(value)
}

// consoleIsNilInterfaceValue reports whether an interface value holds a nil
// pointer or another nilable value.
func consoleIsNilInterfaceValue(value any) bool {
	if value == nil {
		return true
	}
	valueOf := reflect.ValueOf(value)
	switch valueOf.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return valueOf.IsNil()
	}
	return false
}

//
// Capturing and buffering
//

// EnterBuffer enters a buffer context, buffering all output until
// [Console.ExitBuffer] is called. It mirrors the __enter__ method of Console.
func (c *Console) EnterBuffer() *Console {
	c.enterBuffer()
	return c
}

// ExitBuffer leaves a buffer context and renders the buffered output when the
// outermost context is left. It mirrors the __exit__ method of Console.
func (c *Console) ExitBuffer() {
	c.exitBuffer()
}

// OnBrokenPipe is called when writing to the output file fails with a broken
// pipe. The Python implementation exits the process; the Go port sets Quiet so
// that no further output is attempted (Go callers may implement their own
// handling around Print).
func (c *Console) OnBrokenPipe() {
	c.Quiet = true
}

// BeginCapture begins capturing console output: output printed until
// [Console.EndCapture] is buffered instead of written to the file. It mirrors
// Console.begin_capture.
func (c *Console) BeginCapture() {
	c.enterBuffer()
}

// EndCapture ends capture mode and returns the captured output. It mirrors
// Console.end_capture.
func (c *Console) EndCapture() string {
	c.mu.Lock()
	rendered := c.renderBuffer(c.buffer)
	c.buffer = c.buffer[:0]
	c.mu.Unlock()
	c.exitBuffer()
	return rendered
}

// Capture runs fn while capturing console output, and returns the captured
// text. It is a Go-idiomatic helper for:
//
//	c.BeginCapture()
//	fn()
//	text := c.EndCapture()
func (c *Console) Capture(fn func()) (result string) {
	c.BeginCapture()
	defer func() {
		result = c.EndCapture()
	}()
	fn()
	return result
}

// enterBuffer enters a buffer context, buffering all output.
func (c *Console) enterBuffer() {
	c.mu.Lock()
	c.bufferIndex++
	c.mu.Unlock()
}

// exitBuffer leaves a buffer context and renders content if required.
func (c *Console) exitBuffer() {
	c.mu.Lock()
	c.bufferIndex--
	c.mu.Unlock()
	c.checkBuffer()
}

// appendBuffer appends segments to the output buffer.
func (c *Console) appendBuffer(segments ...Segment) {
	if len(segments) == 0 {
		return
	}
	c.mu.Lock()
	c.buffer = append(c.buffer, segments...)
	c.mu.Unlock()
}

// checkBuffer renders the buffer if it may be rendered (Quiet is false).
func (c *Console) checkBuffer() {
	if c.Quiet {
		c.mu.Lock()
		c.buffer = c.buffer[:0]
		c.mu.Unlock()
		return
	}
	c.writeBuffer()
}

// writeBuffer writes the buffer to the output file once the outermost buffer
// context has been left, and records it when Record is enabled.
func (c *Console) writeBuffer() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Record && c.bufferIndex == 0 {
		c.recordBuffer = append(c.recordBuffer, c.buffer...)
	}
	if c.bufferIndex != 0 || len(c.buffer) == 0 {
		return
	}
	buffer := c.buffer
	c.buffer = c.buffer[:0]

	if c.isJupyter {
		Display(buffer, c.renderBuffer(buffer))
		return
	}
	file := c.outputFile()
	if file == nil {
		return
	}
	if runtime.GOOS == "windows" && c.legacyWindows {
		if fileno, ok := consoleFileDescriptor(file); ok && (fileno == 1 || fileno == 2) {
			legacyBuffer := buffer
			if c.NoColor && c.colorSystem != ColorSystemNone {
				legacyBuffer = RemoveColor(legacyBuffer)
			}
			LegacyWindowsRender(legacyBuffer, NewLegacyWindowsTerm(file))
			return
		}
	}
	text := c.renderBuffer(buffer)
	if text == "" {
		return
	}
	_, _ = io.WriteString(file, text)
	if flusher, ok := file.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
}

// consoleFileDescriptor returns the file descriptor of a writer when it
// exposes one. It mirrors rich._fileno.get_fileno.
func consoleFileDescriptor(file io.Writer) (int, bool) {
	switch typed := file.(type) {
	case interface{ Fd() uintptr }:
		return int(typed.Fd()), true
	case interface{ Fileno() int }:
		value := typed.Fileno()
		if value < 0 {
			return 0, false
		}
		return value, true
	}
	return 0, false
}

// RenderBuffer renders segments to a string, applying the ANSI styles for the
// console color system. It mirrors Console._render_buffer and is exported for
// terminal drivers that need to serialize rendered segments.
func (c *Console) RenderBuffer(segments []Segment) string {
	return c.renderBuffer(segments)
}

// renderBuffer renders buffered segments to a string, applying the ANSI
// styles for the console color system. It mirrors Console._render_buffer.
func (c *Console) renderBuffer(buffer []Segment) string {
	colorSystem := c.ColorSystem()
	legacyWindows := c.LegacyWindows()
	notTerminal := !c.IsTerminal()
	if c.NoColor && colorSystem != ColorSystemNone {
		buffer = RemoveColor(buffer)
	}
	var builder strings.Builder
	for _, segment := range buffer {
		if segment.Style != nil && !segment.Style.IsNull() {
			builder.WriteString(segment.Style.Render(segment.Text, colorSystem, legacyWindows))
		} else if !(notTerminal && len(segment.Control) > 0) {
			builder.WriteString(segment.Text)
		}
	}
	return builder.String()
}

//
// Control codes
//

// Control inserts non-printing control codes, such as the escape sequences
// produced by the helpers in control.go. It mirrors Console.control.
func (c *Console) Control(controls ...*Control) {
	if c.IsDumbTerminal() {
		return
	}
	c.enterBuffer()
	for _, control := range controls {
		if control != nil {
			c.appendBuffer(control.Segment)
		}
	}
	c.exitBuffer()
}

// Bell plays a "bell" sound if supported by the terminal. It mirrors
// Console.bell.
func (c *Console) Bell() {
	c.Control(ControlBell())
}

// Clear clears the screen; when home is true (the default) the cursor is also
// moved to the home position. It mirrors Console.clear.
func (c *Console) Clear(home ...bool) {
	useHome := true
	if len(home) > 0 {
		useHome = home[0]
	}
	if useHome {
		c.Control(ControlClear(), ControlHome())
	} else {
		c.Control(ControlClear())
	}
}

// ShowCursor shows or hides the cursor (shown by default) and reports whether
// the control codes were written. It mirrors Console.show_cursor.
func (c *Console) ShowCursor(show ...bool) bool {
	visible := true
	if len(show) > 0 {
		visible = show[0]
	}
	if c.IsTerminal() {
		c.Control(ControlShowCursor(visible))
		return true
	}
	return false
}

// SetAltScreen enables (the default) or disables alternative screen mode and
// reports whether the control codes were written. It mirrors
// Console.set_alt_screen.
func (c *Console) SetAltScreen(enable ...bool) bool {
	value := true
	if len(enable) > 0 {
		value = enable[0]
	}
	changed := false
	if c.IsTerminal() && !c.legacyWindows {
		c.Control(ControlAltScreen(value))
		c.mu.Lock()
		c.altScreen = value
		c.mu.Unlock()
		changed = true
	}
	return changed
}

// IsAltScreen reports whether the alternate screen mode was enabled. It
// mirrors Console.is_alt_screen.
func (c *Console) IsAltScreen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.altScreen
}

// SetWindowTitle sets the title of the terminal window and reports whether
// the control codes were written. It mirrors Console.set_window_title.
func (c *Console) SetWindowTitle(title string) bool {
	if c.IsTerminal() {
		c.Control(ControlTitle(title))
		return true
	}
	return false
}

//
// ConsoleOptions helpers (rich.console.ConsoleOptions methods)
//

// ConsoleOptionsOption configures a copy of [ConsoleOptions] created by
// [ConsoleOptions.Update]. It stands in for the keyword arguments of Python's
// ConsoleOptions.update.
type ConsoleOptionsOption func(*ConsoleOptions)

// WithOptionsWidth sets both the minimum and maximum width, clamped to zero
// (Python's update(width=...)).
func WithOptionsWidth(width int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		if width < 0 {
			width = 0
		}
		options.MinWidth = width
		options.MaxWidth = width
	}
}

// WithOptionsMinWidth sets the minimum width (Python's update(min_width=...)).
func WithOptionsMinWidth(minWidth int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.MinWidth = minWidth
	}
}

// WithOptionsMaxWidth sets the maximum width (Python's update(max_width=...)).
func WithOptionsMaxWidth(maxWidth int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.MaxWidth = maxWidth
	}
}

// WithOptionsJustify sets the justify override (Python's update(justify=...)).
func WithOptionsJustify(justify *JustifyMethod) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Justify = justify
	}
}

// WithOptionsOverflow sets the overflow override (Python's update(overflow=...)).
func WithOptionsOverflow(overflow *OverflowMethod) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Overflow = overflow
	}
}

// WithOptionsNoWrap sets the no_wrap override (Python's update(no_wrap=...)).
func WithOptionsNoWrap(noWrap *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.NoWrap = noWrap
	}
}

// WithOptionsHighlight sets the highlight override (Python's
// update(highlight=...)).
func WithOptionsHighlight(highlight *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Highlight = highlight
	}
}

// WithOptionsMarkup sets the markup override (Python's update(markup=...)).
func WithOptionsMarkup(markup *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Markup = markup
	}
}

// WithOptionsHeight sets the height override (Python's update(height=...)). A
// nil height clears the height while leaving MaxHeight unchanged, exactly
// like Python.
func WithOptionsHeight(height *int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		if height != nil {
			options.MaxHeight = *height
			clamped := *height
			if clamped < 0 {
				clamped = 0
			}
			options.Height = &clamped
		} else {
			options.Height = nil
		}
	}
}

// Update returns a copy of the options with the given values changed. It
// mirrors ConsoleOptions.update.
func (o ConsoleOptions) Update(opts ...ConsoleOptionsOption) ConsoleOptions {
	updated := o.Copy()
	for _, option := range opts {
		if option != nil {
			option(&updated)
		}
	}
	return updated
}

// UpdateWidth returns a copy with min_width and max_width set to width
// (clamped to zero). It mirrors ConsoleOptions.update_width.
func (o ConsoleOptions) UpdateWidth(width int) ConsoleOptions {
	return o.WithWidth(width)
}

// UpdateHeight returns a copy with max_height and height set to height. It
// mirrors ConsoleOptions.update_height.
func (o ConsoleOptions) UpdateHeight(height int) ConsoleOptions {
	updated := o.Copy()
	updated.MaxHeight = height
	h := height
	updated.Height = &h
	return updated
}

// ResetHeight returns a copy of the options with height set to nil. It
// mirrors ConsoleOptions.reset_height.
func (o ConsoleOptions) ResetHeight() ConsoleOptions {
	updated := o.Copy()
	updated.Height = nil
	return updated
}

// UpdateDimensions returns a copy with width and height updated. It mirrors
// ConsoleOptions.update_dimensions.
func (o ConsoleOptions) UpdateDimensions(width, height int) ConsoleOptions {
	updated := o.Copy()
	if width < 0 {
		width = 0
	}
	updated.MinWidth = width
	updated.MaxWidth = width
	h := height
	updated.Height = &h
	updated.MaxHeight = height
	return updated
}

//
// Renderables defined by rich.console
//

// NewLine is a renderable that generates newline(s). It mirrors
// rich.console.NewLine.
type NewLine struct {
	// Count is the number of newlines to generate.
	Count int
}

// NewNewLine creates a NewLine generating count newlines (1 when omitted).
func NewNewLine(count ...int) *NewLine {
	value := 1
	if len(count) > 0 {
		value = count[0]
	}
	return &NewLine{Count: value}
}

// Render implements [Renderable], mirroring NewLine.__rich_console__.
func (n NewLine) Render(console *Console, options ConsoleOptions) []Segment {
	return []Segment{{Text: strings.Repeat("\n", n.Count)}}
}

// ScreenUpdate renders a list of lines at a given offset. It mirrors
// rich.console.ScreenUpdate.
type ScreenUpdate struct {
	// Lines is the rendered lines to display.
	Lines [][]Segment
	// X is the column offset.
	X int
	// Y is the row offset.
	Y int
}

// NewScreenUpdate creates a ScreenUpdate at the given offset.
func NewScreenUpdate(lines [][]Segment, x, y int) *ScreenUpdate {
	return &ScreenUpdate{Lines: lines, X: x, Y: y}
}

// Render implements [Renderable], mirroring ScreenUpdate.__rich_console__.
func (s ScreenUpdate) Render(console *Console, options ConsoleOptions) []Segment {
	segments := make([]Segment, 0)
	for offset, line := range s.Lines {
		segments = append(segments, ControlMoveTo(s.X, s.Y+offset).Segment)
		segments = append(segments, line...)
	}
	return segments
}

// Capture is a helper that captures console output. It mirrors the Capture
// context manager of rich.console. In Go use [NewCapture], then [Capture.Begin]
// and [Capture.End] (or [Console.Capture] for the callback form).
type Capture struct {
	console *Console
	result  *string
}

// NewCapture creates a Capture for console.
func NewCapture(console *Console) *Capture {
	if console == nil {
		console = GetConsole()
	}
	return &Capture{console: console}
}

// Begin begins capturing console output. It mirrors Capture.__enter__.
func (c *Capture) Begin() *Capture {
	c.console.BeginCapture()
	return c
}

// End stops capturing and stores the result. It mirrors Capture.__exit__.
func (c *Capture) End() {
	result := c.console.EndCapture()
	c.result = &result
}

// Get returns the captured output. It returns a *[CaptureError] when the
// capture has not finished yet, mirroring Capture.get.
func (c *Capture) Get() (string, error) {
	if c.result == nil {
		return "", &CaptureError{Message: "Capture result is not available until context manager exits."}
	}
	return *c.result, nil
}

// ThemeContext is a helper to use a temporary theme. It mirrors
// rich.console.ThemeContext. Use [Console.UseTheme] to create one.
type ThemeContext struct {
	// Console is the console whose theme is temporarily replaced.
	Console *Console
	// Theme is the theme pushed on to the stack.
	Theme *Theme
	// Inherit records the inherit argument (note that, as in Python rich
	// 15.1.0, the theme is pushed with inheritance enabled regardless).
	Inherit bool
}

// NewThemeContext creates a ThemeContext for console.
func NewThemeContext(console *Console, theme *Theme, inherit ...bool) *ThemeContext {
	if console == nil {
		console = GetConsole()
	}
	useInherit := true
	if len(inherit) > 0 {
		useInherit = inherit[0]
	}
	return &ThemeContext{Console: console, Theme: theme, Inherit: useInherit}
}

// Enter pushes the theme on to the console theme stack. It mirrors
// ThemeContext.__enter__.
func (t *ThemeContext) Enter() *ThemeContext {
	t.Console.PushTheme(t.Theme)
	return t
}

// Exit pops the theme from the console theme stack. It mirrors
// ThemeContext.__exit__.
func (t *ThemeContext) Exit() {
	_ = t.Console.PopTheme()
}

// Group takes a group of renderables and returns a renderable that renders
// them in sequence. It mirrors rich.console.Group.
type Group struct {
	// Renderables are the renderables in the group.
	Renderables []RenderableType
	// Fit fits the dimension of the group to its contents when true, or fills
	// the available space when false. It defaults to true.
	Fit bool
}

// NewGroup creates a Group with Fit set to true, mirroring
// rich.console.Group(*renderables).
func NewGroup(renderables ...RenderableType) *Group {
	return &Group{Renderables: append([]RenderableType{}, renderables...), Fit: true}
}

// NewGroupWithFit creates a Group with an explicit fit setting.
func NewGroupWithFit(fit bool, renderables ...RenderableType) *Group {
	return &Group{Renderables: append([]RenderableType{}, renderables...), Fit: fit}
}

// Render implements [Renderable], mirroring Group.__rich_console__.
func (g *Group) Render(console *Console, options ConsoleOptions) []Segment {
	segments := make([]Segment, 0)
	for _, renderable := range g.Renderables {
		segments = append(segments, console.Render(renderable, &options)...)
	}
	return segments
}

// Measure implements [Measurable], mirroring Group.__rich_measure__.
func (g *Group) Measure(console *Console, options ConsoleOptions) Measurement {
	if g.Fit {
		return MeasureRenderables(console, options, g.Renderables...)
	}
	return Measurement{Minimum: options.MaxWidth, Maximum: options.MaxWidth}
}

// RenderHook provides hooks in to the render process. It mirrors
// rich.console.RenderHook.
type RenderHook interface {
	// ProcessRenderables is called with a list of objects to render and
	// returns a replacement list of renderables.
	ProcessRenderables(renderables []RenderableType) []RenderableType
}

// RenderHookFunc adapts a function to the [RenderHook] interface.
type RenderHookFunc func(renderables []RenderableType) []RenderableType

// ProcessRenderables calls f(renderables).
func (f RenderHookFunc) ProcessRenderables(renderables []RenderableType) []RenderableType {
	if f == nil {
		return renderables
	}
	return f(renderables)
}

// getRenderHooks returns a copy of the render hook stack.
func (c *Console) getRenderHooks() []RenderHook {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]RenderHook(nil), c.renderHooks...)
}

// PushRenderHook adds a new render hook to the stack. It mirrors
// Console.push_render_hook.
func (c *Console) PushRenderHook(hook RenderHook) {
	if hook == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.renderHooks = append(c.renderHooks, hook)
}

// PopRenderHook pops the last render hook from the stack and returns it. It
// mirrors Console.pop_render_hook (which returns None in Python).
func (c *Console) PopRenderHook() RenderHook {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.renderHooks) == 0 {
		return nil
	}
	hook := c.renderHooks[len(c.renderHooks)-1]
	c.renderHooks = c.renderHooks[:len(c.renderHooks)-1]
	return hook
}

// SetLive sets a Live instance on the stack and reports whether it is the
// topmost live display. It mirrors Console.set_live. The live value is kept
// as any because the Live renderable is provided by a separate module.
func (c *Console) SetLive(live any) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.liveStack = append(c.liveStack, live)
	return len(c.liveStack) == 1
}

// ClearLive removes the top-most Live instance. It mirrors Console.clear_live.
func (c *Console) ClearLive() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.liveStack) > 0 {
		c.liveStack = c.liveStack[:len(c.liveStack)-1]
	}
}

// Repr returns the Python repr of the console, e.g.
// "<console width=80 ColorSystem.TRUECOLOR>". It mirrors Console.__repr__.
func (c *Console) Repr() string {
	colorSystem := "None"
	if c.colorSystem != ColorSystemNone {
		colorSystem = c.colorSystem.String()
	}
	return fmt.Sprintf("<console width=%d %s>", c.Width(), colorSystem)
}

// String implements fmt.Stringer with the same representation as [Console.Repr].
func (c *Console) String() string {
	return c.Repr()
}

//
// Console methods added on top of the core subset
//

// UseTheme returns a helper which temporarily uses the given theme on this
// console. It mirrors Console.use_theme. In Go call [ThemeContext.Enter] and
// [ThemeContext.Exit] around the code that should use the theme.
func (c *Console) UseTheme(theme *Theme, inherit ...bool) *ThemeContext {
	return NewThemeContext(c, theme, inherit...)
}

// Screen returns a helper which enables the alternate screen, optionally
// hides the cursor and renders a [Screen]. It mirrors Console.screen; use
// [ScreenContext.Enter], [ScreenContext.Update] and [ScreenContext.Exit] to
// drive it.
//
// Both Python's optional arguments are accepted: Screen() uses hideCursor=true
// and no style, Screen(hideCursor) sets cursor hiding, and
// Screen(hideCursor, style) sets both. A style may be passed as the first
// argument when hideCursor is omitted.
func (c *Console) Screen(args ...any) *ScreenContext {
	hideCursor := true
	var style StyleType = ""
	switch len(args) {
	case 0:
	case 1:
		if flag, ok := args[0].(bool); ok {
			hideCursor = flag
		} else {
			style = args[0]
		}
	default:
		if flag, ok := args[0].(bool); ok {
			hideCursor = flag
		} else if args[0] != nil {
			panic(fmt.Sprintf("rich: Screen hide_cursor must be bool, got %T", args[0]))
		}
		style = args[1]
		if len(args) > 2 {
			panic(fmt.Sprintf("rich: too many arguments to Screen (%d)", len(args)))
		}
	}
	if style == nil {
		style = ""
	}
	return NewScreenContext(c, hideCursor, style)
}

// Pager returns a helper which buffers output and displays it in a pager. It
// mirrors Console.pager; use [PagerContext.Enter] and [PagerContext.Exit].
//
// Python's arguments are optional: Pager() uses a SystemPager with styles and
// links disabled, Pager(pager) sets the pager, and
// Pager(pager, styles, links) sets all three.
func (c *Console) Pager(args ...any) *PagerContext {
	var pager Pager
	styles, links := false, false
	if len(args) > 0 && args[0] != nil {
		switch value := args[0].(type) {
		case Pager:
			pager = value
		case func(string):
			pager = PagerFunc(value)
		default:
			panic(fmt.Sprintf("rich: Pager expects a Pager, got %T", args[0]))
		}
	}
	if len(args) > 1 {
		value, ok := args[1].(bool)
		if !ok {
			panic(fmt.Sprintf("rich: Pager styles must be bool, got %T", args[1]))
		}
		styles = value
	}
	if len(args) > 2 {
		value, ok := args[2].(bool)
		if !ok {
			panic(fmt.Sprintf("rich: Pager links must be bool, got %T", args[2]))
		}
		links = value
	}
	if len(args) > 3 {
		panic(fmt.Sprintf("rich: too many arguments to Pager (%d)", len(args)))
	}
	return NewPagerContext(c, pager, styles, links)
}

// Line writes one or more new lines. It mirrors Console.line. A negative
// count panics, mirroring the assertion in Python.
func (c *Console) Line(count ...int) {
	value := 1
	if len(count) > 0 {
		value = count[0]
	}
	if value < 0 {
		panic("count must be >= 0")
	}
	c.Print(NewLine{Count: value})
}

//
// Print exception
//

// PrintExceptionOption configures [Console.PrintException].
type PrintExceptionOption func(*printExceptionOptions)

type printExceptionOptions struct {
	err        error
	hasPanic   bool
	panicValue any
	stack      []byte
	hasStack   bool
	width      int
	extraLines int
	theme      string
	wordWrap   bool
	showLocals bool
	suppress   []string
	maxFrames  int
}

// WithPrintExceptionError supplies the error to render. Go has no implicit
// current exception; Python's Console.print_exception reads sys.exc_info().
func WithPrintExceptionError(err error) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.err = err }
}

// WithPrintExceptionPanic supplies a value recovered from a panic and the
// stack captured at the panic (for example with debug.Stack). It lets a
// deferred recover print a rich traceback without building a *PanicError:
//
//	defer func() {
//		if recovered := recover(); recovered != nil {
//			console.PrintException(rich.WithPrintExceptionPanic(recovered, debug.Stack()))
//		}
//	}()
//
// A nil stack is captured with debug.Stack when PrintException runs, unless the
// recovered value carries its own stack (for example a *PanicError). It takes
// precedence over any error supplied with [WithPrintExceptionError].
func WithPrintExceptionPanic(recovered any, stack []byte) PrintExceptionOption {
	return func(options *printExceptionOptions) {
		options.hasPanic = true
		options.panicValue = recovered
		if stack != nil {
			options.stack = stack
			options.hasStack = true
		}
	}
}

// WithPrintExceptionStack supplies the Go stack trace used to render the
// exception, in the format produced by runtime/debug.Stack. With
// [WithPrintExceptionPanic] it sets the panic stack; with an error it replaces
// the frames of the outermost exception.
func WithPrintExceptionStack(stack []byte) PrintExceptionOption {
	return func(options *printExceptionOptions) {
		options.stack = stack
		options.hasStack = stack != nil
	}
}

// WithPrintExceptionWidth sets the number of characters used to render
// tracebacks (Python default 100).
func WithPrintExceptionWidth(width int) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.width = width }
}

// WithPrintExceptionExtraLines sets the number of extra source lines
// (Python default 3).
func WithPrintExceptionExtraLines(extraLines int) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.extraLines = extraLines }
}

// WithPrintExceptionTheme sets the traceback theme name.
func WithPrintExceptionTheme(theme string) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.theme = theme }
}

// WithPrintExceptionWordWrap enables word wrapping of long traceback lines.
func WithPrintExceptionWordWrap(wordWrap bool) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.wordWrap = wordWrap }
}

// WithPrintExceptionShowLocals enables display of local variables.
func WithPrintExceptionShowLocals(showLocals bool) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.showLocals = showLocals }
}

// WithPrintExceptionSuppress excludes modules or paths from the traceback.
func WithPrintExceptionSuppress(suppress ...string) PrintExceptionOption {
	return func(options *printExceptionOptions) {
		options.suppress = append([]string(nil), suppress...)
	}
}

// WithPrintExceptionMaxFrames limits the number of frames displayed (0 for no
// limit; Python default 100).
func WithPrintExceptionMaxFrames(maxFrames int) PrintExceptionOption {
	return func(options *printExceptionOptions) { options.maxFrames = maxFrames }
}

// PrintException prints a render of an exception. It mirrors
// Console.print_exception. Because Go has no implicit current exception, the
// exception may be supplied directly as an error (PrintException(err), which
// includes *PanicError), through [WithPrintExceptionError], or as a recovered
// panic value through [WithPrintExceptionPanic] (optionally with
// [WithPrintExceptionStack]). When no exception is given it panics with a
// *ConsoleError like Python raises ValueError when called outside an except
// block; use [Console.TryPrintException] to get that error as a return value
// instead.
func (c *Console) PrintException(args ...any) {
	if err := c.TryPrintException(args...); err != nil {
		panic(err)
	}
}

// TryPrintException is the error-returning form of [Console.PrintException].
// It accepts the same arguments and renders the same traceback, but returns a
// *ConsoleError instead of panicking when no error or panic value is supplied
// or when an argument has an unsupported type.
func (c *Console) TryPrintException(args ...any) error {
	options := printExceptionOptions{
		width:      100,
		extraLines: 3,
		maxFrames:  100,
	}
	for _, arg := range args {
		switch value := arg.(type) {
		case nil:
		case error:
			options.err = value
		case PrintExceptionOption:
			if value != nil {
				value(&options)
			}
		default:
			return &ConsoleError{Message: fmt.Sprintf("rich: unsupported PrintException argument %T", arg)}
		}
	}
	tracebackOpts := []TracebackOption{
		WithTracebackWidth(options.width),
		WithTracebackExtraLines(options.extraLines),
		WithTracebackTheme(options.theme),
		WithTracebackWordWrap(options.wordWrap),
		WithTracebackShowLocals(options.showLocals),
		WithTracebackSuppress(options.suppress...),
		WithTracebackMaxFrames(options.maxFrames),
	}
	switch {
	case options.hasPanic:
		stack := options.stack
		if len(stack) == 0 {
			// Prefer a stack carried by the panic value (for example a
			// *PanicError); otherwise capture the current stack here.
			if _, carried := tracebackUnwrapPanicProvider(options.panicValue, nil); len(carried) == 0 {
				stack = tracebackCaptureStack()
			}
		}
		c.Print(TracebackFromPanic(options.panicValue, stack, tracebackOpts...))
	case options.err != nil:
		if options.hasStack && len(options.stack) > 0 {
			c.Print(TracebackFromPanic(options.err, options.stack, tracebackOpts...))
		} else {
			c.Print(TracebackFromException(options.err, tracebackOpts...))
		}
	default:
		return &ConsoleError{Message: "Value for 'trace' required if not called in except: block"}
	}
	return nil
}

// OutOption configures [Console.OutWith], the Go equivalent of the keyword
// arguments of Console.out.
type OutOption func(*outOptions)

type outOptions struct {
	sep       string
	end       string
	style     StyleType
	highlight *bool
}

// WithOutSep sets the separator between objects (Python's sep, default " ").
func WithOutSep(sep string) OutOption {
	return func(options *outOptions) { options.sep = sep }
}

// WithOutEnd sets the string written at the end (Python's end, default "\n").
func WithOutEnd(end string) OutOption {
	return func(options *outOptions) { options.end = end }
}

// WithOutStyle sets the style applied to the output (Python's style).
func WithOutStyle(style StyleType) OutOption {
	return func(options *outOptions) { options.style = style }
}

// WithOutHighlight overrides highlighting for this call (Python's highlight).
func WithOutHighlight(highlight bool) OutOption {
	return func(options *outOptions) { options.highlight = consoleBoolPtr(highlight) }
}

// Out writes objects directly to the terminal without wrapping, markup or
// emoji, optionally applying highlighting and a basic style. It mirrors
// Console.out with its default arguments.
func (c *Console) Out(objects ...any) {
	c.OutWith(objects)
}

// OutWith writes objects with the keyword arguments of Console.out. It is the
// option-based counterpart of [Console.Out].
func (c *Console) OutWith(objects []any, opts ...OutOption) {
	options := outOptions{sep: " ", end: "\n"}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	parts := make([]string, len(objects))
	for index, object := range objects {
		parts[index] = consoleString(object)
	}
	rawOutput := strings.Join(parts, options.sep)
	printOpts := []PrintOption{
		WithPrintEmoji(false),
		WithPrintMarkup(false),
		WithPrintNoWrap(true),
		WithPrintOverflow(OverflowIgnore),
		WithPrintCrop(false),
		WithPrintEnd(options.end),
	}
	if options.style != nil {
		printOpts = append(printOpts, WithPrintStyle(options.style))
	}
	if options.highlight != nil {
		printOpts = append(printOpts, WithPrintHighlight(*options.highlight))
	}
	c.PrintWith([]any{rawOutput}, printOpts...)
}

// InputOption configures [Console.Input].
type InputOption func(*inputOptions)

type inputOptions struct {
	markup   bool
	emoji    bool
	password bool
	stream   io.Reader
}

// WithInputMarkup enables or disables markup in a string prompt (default true).
func WithInputMarkup(markup bool) InputOption {
	return func(options *inputOptions) { options.markup = markup }
}

// WithInputEmoji enables or disables emoji in a string prompt (default true).
func WithInputEmoji(emoji bool) InputOption {
	return func(options *inputOptions) { options.emoji = emoji }
}

// WithInputPassword hides the typed text (Python's password argument). In Go
// the input is read without terminal echo control.
func WithInputPassword(password bool) InputOption {
	return func(options *inputOptions) { options.password = password }
}

// WithInputStream reads input from stream rather than standard input (Python's
// stream argument).
func WithInputStream(stream io.Reader) InputOption {
	return func(options *inputOptions) { options.stream = stream }
}

// Input displays a prompt and waits for input from the user. It mirrors
// Console.input.
//
// As in Python, reading from a custom stream returns the line as read
// (including the trailing newline), while reading from standard input strips
// the trailing newline. At end of input on standard input an io.EOF error is
// returned (Python raises EOFError).
func (c *Console) Input(prompt RenderableType, opts ...InputOption) (string, error) {
	options := inputOptions{markup: true, emoji: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if consoleTruthy(prompt) {
		c.PrintWith([]any{prompt}, WithPrintMarkup(options.markup), WithPrintEmoji(options.emoji), WithPrintEnd(""))
	}
	var reader io.Reader = options.stream
	fromStream := reader != nil
	if reader == nil {
		reader = os.Stdin
	}
	// Read a single byte at a time so that a caller-supplied stream is not
	// over-read: successive calls to Input (e.g. from a prompt loop) must
	// continue from the next line of the same stream.
	var lineBuilder strings.Builder
	var err error
	var one [1]byte
	for {
		var n int
		n, err = reader.Read(one[:])
		if n > 0 {
			lineBuilder.WriteByte(one[0])
			if one[0] == '\n' {
				err = nil
				break
			}
		}
		if err != nil {
			break
		}
	}
	line := lineBuilder.String()
	if err != nil && err != io.EOF {
		return "", err
	}
	if options.password || !fromStream {
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
	}
	if err == io.EOF && line == "" && !fromStream {
		return "", io.EOF
	}
	return line, nil
}

// consoleTruthy reports whether a prompt value is truthy in the Python sense.
func consoleTruthy(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case string:
		return typed != ""
	case *Text:
		return typed != nil && typed.Bool()
	case Text:
		return typed.Bool()
	case bool:
		return typed
	}
	valueOf := reflect.ValueOf(value)
	switch valueOf.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return valueOf.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return valueOf.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return valueOf.Float() != 0
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func:
		if valueOf.IsNil() {
			return false
		}
		if valueOf.Kind() == reflect.Map || valueOf.Kind() == reflect.Slice {
			return valueOf.Len() != 0
		}
		return true
	case reflect.Array:
		return valueOf.Len() != 0
	}
	return true
}

// UpdateScreenOption configures [Console.UpdateScreen].
type UpdateScreenOption func(*updateScreenOptions)

type updateScreenOptions struct {
	region  *Region
	options *ConsoleOptions
}

// WithUpdateScreenRegion sets the region of the screen to update (Python's
// region argument).
func WithUpdateScreenRegion(region Region) UpdateScreenOption {
	return func(options *updateScreenOptions) {
		value := region
		options.region = &value
	}
}

// WithUpdateScreenOptions sets the options used to render the update (Python's
// options argument).
func WithUpdateScreenOptions(options ConsoleOptions) UpdateScreenOption {
	return func(target *updateScreenOptions) {
		value := options
		target.options = &value
	}
}

// UpdateScreen updates the screen at a given offset. It mirrors
// Console.update_screen and panics with a *[NoAltScreen] error when the
// alternate screen is not enabled.
func (c *Console) UpdateScreen(renderable RenderableType, opts ...UpdateScreenOption) {
	if !c.IsAltScreen() {
		panic(&NoAltScreen{Message: "Alt screen must be enabled to call update_screen"})
	}
	update := updateScreenOptions{}
	for _, option := range opts {
		if option != nil {
			option(&update)
		}
	}
	renderOptions := c.Options()
	if update.options != nil {
		renderOptions = *update.options
	}
	x, y := 0, 0
	if update.region == nil {
		height := c.Height()
		if renderOptions.Height != nil && *renderOptions.Height != 0 {
			height = *renderOptions.Height
		}
		renderOptions = renderOptions.UpdateDimensions(renderOptions.MaxWidth, height)
	} else {
		region := *update.region
		x, y = region.X, region.Y
		renderOptions = renderOptions.UpdateDimensions(region.Width, region.Height)
	}
	lines := c.RenderLines(renderable, &renderOptions)
	c.UpdateScreenLines(lines, x, y)
}

// UpdateScreenLines updates lines of the screen at a given offset. It mirrors
// Console.update_screen_lines and panics with a *[NoAltScreen] error when the
// alternate screen is not enabled.
func (c *Console) UpdateScreenLines(lines [][]Segment, x, y int) {
	if !c.IsAltScreen() {
		panic(&NoAltScreen{Message: "Alt screen must be enabled to call update_screen"})
	}
	update := ScreenUpdate{Lines: lines, X: x, Y: y}
	segments := c.Render(update, nil)
	c.appendBuffer(segments...)
	c.checkBuffer()
}

//
// Exporting recorded output
//

// consoleExportRecord panics when recording was not enabled, mirroring the
// assertion in Python's export methods.
func (c *Console) consoleExportRecord() {
	if !c.Record {
		panic(&ConsoleError{Message: "To export console contents set record=True in the constructor or instance"})
	}
}

// ExportTextOption configures [Console.ExportText] and [Console.SaveText].
type ExportTextOption func(*exportTextOptions)

type exportTextOptions struct {
	clear  bool
	styles bool
}

// WithExportTextClear clears the record buffer after exporting (default true).
func WithExportTextClear(clear bool) ExportTextOption {
	return func(options *exportTextOptions) { options.clear = clear }
}

// WithExportTextStyles includes ANSI escape codes in the exported text
// (default false, which produces plain text).
func WithExportTextStyles(styles bool) ExportTextOption {
	return func(options *exportTextOptions) { options.styles = styles }
}

// ExportText generates text from the recorded console contents. It mirrors
// Console.export_text and panics with a *[ConsoleError] when Record is false.
func (c *Console) ExportText(opts ...ExportTextOption) string {
	c.consoleExportRecord()
	options := exportTextOptions{clear: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	c.mu.Lock()
	buffer := append([]Segment(nil), c.recordBuffer...)
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

	var builder strings.Builder
	if options.styles {
		for _, segment := range buffer {
			if segment.Style != nil && !segment.Style.IsNull() {
				builder.WriteString(segment.Style.Render(segment.Text, ColorSystemTruecolor, false))
			} else {
				builder.WriteString(segment.Text)
			}
		}
	} else {
		for _, segment := range buffer {
			if len(segment.Control) == 0 {
				builder.WriteString(segment.Text)
			}
		}
	}
	return builder.String()
}

// SaveText generates text from the recorded console contents and writes it to
// path as UTF-8. It mirrors Console.save_text.
func (c *Console) SaveText(path string, opts ...ExportTextOption) error {
	text := c.ExportText(opts...)
	return os.WriteFile(path, []byte(text), 0o666)
}

// ExportHTMLOption configures [Console.ExportHTML] and [Console.SaveHTML].
type ExportHTMLOption func(*exportHTMLOptions)

type exportHTMLOptions struct {
	theme        *TerminalTheme
	clear        bool
	codeFormat   string
	codeFormatOK bool
	inlineStyles bool
}

// WithExportHTMLTheme sets the terminal theme used to convert styles to CSS
// (Python's theme argument). A nil theme selects [DefaultTerminalTheme].
func WithExportHTMLTheme(theme *TerminalTheme) ExportHTMLOption {
	return func(options *exportHTMLOptions) { options.theme = theme }
}

// WithExportHTMLClear clears the record buffer after exporting (default true).
func WithExportHTMLClear(clear bool) ExportHTMLOption {
	return func(options *exportHTMLOptions) { options.clear = clear }
}

// WithExportHTMLCodeFormat sets the format string used to render the HTML
// (Python's code_format argument). The template receives the code,
// stylesheet, foreground and background fields.
func WithExportHTMLCodeFormat(codeFormat string) ExportHTMLOption {
	return func(options *exportHTMLOptions) {
		options.codeFormat = codeFormat
		options.codeFormatOK = true
	}
}

// WithExportHTMLInlineStyles embeds styles in span elements instead of a style
// tag (Python's inline_styles argument, default false).
func WithExportHTMLInlineStyles(inlineStyles bool) ExportHTMLOption {
	return func(options *exportHTMLOptions) { options.inlineStyles = inlineStyles }
}

// pythonHTMLEscape escapes text the way Python's html.escape(text, quote=True)
// does: &, <, >, " and ' are replaced with entities.
func pythonHTMLEscape(text string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#x27;",
	)
	return replacer.Replace(text)
}

// ExportHTML generates HTML from the recorded console contents. It mirrors
// Console.export_html and panics with a *[ConsoleError] when Record is false.
func (c *Console) ExportHTML(opts ...ExportHTMLOption) string {
	c.consoleExportRecord()
	options := exportHTMLOptions{clear: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	theme := options.theme
	if theme == nil {
		theme = DefaultTerminalTheme
	}
	codeFormat := ConsoleHTMLFormat
	if options.codeFormatOK {
		codeFormat = options.codeFormat
	}

	c.mu.Lock()
	buffer := append([]Segment(nil), c.recordBuffer...)
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

	segments := FilterControl(Simplify(buffer))
	var fragments strings.Builder
	stylesheet := ""

	if options.inlineStyles {
		for _, segment := range segments {
			text := pythonHTMLEscape(segment.Text)
			if segment.Style != nil && !segment.Style.IsNull() {
				rule := segment.Style.GetHTMLStyle(theme)
				if styleLinkTruthy(segment.Style.Link) {
					text = `<a href="` + *segment.Style.Link + `">` + text + `</a>`
				}
				if rule != "" {
					text = `<span style="` + rule + `">` + text + `</span>`
				}
			}
			fragments.WriteString(text)
		}
	} else {
		type htmlStyle struct {
			rule   string
			number int
		}
		styles := make([]htmlStyle, 0)
		styleNumbers := make(map[string]int)
		for _, segment := range segments {
			text := pythonHTMLEscape(segment.Text)
			if segment.Style != nil && !segment.Style.IsNull() {
				rule := segment.Style.GetHTMLStyle(theme)
				styleNumber, ok := styleNumbers[rule]
				if !ok {
					styleNumber = len(styles) + 1
					styleNumbers[rule] = styleNumber
					styles = append(styles, htmlStyle{rule: rule, number: styleNumber})
				}
				if styleLinkTruthy(segment.Style.Link) {
					text = fmt.Sprintf(`<a class="r%d" href="%s">%s</a>`, styleNumber, *segment.Style.Link, text)
				} else {
					text = fmt.Sprintf(`<span class="r%d">%s</span>`, styleNumber, text)
				}
			}
			fragments.WriteString(text)
		}
		var rules []string
		for _, style := range styles {
			if style.rule != "" {
				rules = append(rules, fmt.Sprintf(".r%d {%s}", style.number, style.rule))
			}
		}
		stylesheet = strings.Join(rules, "\n")
	}

	return formatExportTemplate(codeFormat, map[string]any{
		"code":       fragments.String(),
		"stylesheet": stylesheet,
		"foreground": theme.ForegroundColor.Hex(),
		"background": theme.BackgroundColor.Hex(),
	})
}

// SaveHTML generates HTML from the recorded console contents and writes it to
// path as UTF-8. It mirrors Console.save_html.
func (c *Console) SaveHTML(path string, opts ...ExportHTMLOption) error {
	html := c.ExportHTML(opts...)
	return os.WriteFile(path, []byte(html), 0o666)
}

// ExportSVGOption configures [Console.ExportSVG] and [Console.SaveSVG].
type ExportSVGOption func(*exportSVGOptions)

type exportSVGOptions struct {
	title           string
	theme           *TerminalTheme
	clear           bool
	codeFormat      string
	fontAspectRatio float64
	uniqueID        *string
}

// WithExportSVGTitle sets the title of the SVG (Python's title, default
// "Rich"). An empty title omits the title text.
func WithExportSVGTitle(title string) ExportSVGOption {
	return func(options *exportSVGOptions) { options.title = title }
}

// WithExportSVGTheme sets the terminal theme used to style the SVG (Python's
// theme argument). A nil theme selects [SVGExportTheme].
func WithExportSVGTheme(theme *TerminalTheme) ExportSVGOption {
	return func(options *exportSVGOptions) { options.theme = theme }
}

// WithExportSVGClear clears the record buffer after exporting (default true).
func WithExportSVGClear(clear bool) ExportSVGOption {
	return func(options *exportSVGOptions) { options.clear = clear }
}

// WithExportSVGCodeFormat sets the SVG template (Python's code_format
// argument). It defaults to [ConsoleSVGFormat].
func WithExportSVGCodeFormat(codeFormat string) ExportSVGOption {
	return func(options *exportSVGOptions) { options.codeFormat = codeFormat }
}

// WithExportSVGFontAspectRatio sets the width to height ratio of the font
// (Python's font_aspect_ratio argument, default 0.61).
func WithExportSVGFontAspectRatio(ratio float64) ExportSVGOption {
	return func(options *exportSVGOptions) { options.fontAspectRatio = ratio }
}

// WithExportSVGUniqueID sets the prefix used for CSS styles and node ids
// (Python's unique_id argument). Without it an id is computed from the
// recorded content and the title.
func WithExportSVGUniqueID(uniqueID string) ExportSVGOption {
	return func(options *exportSVGOptions) {
		value := uniqueID
		options.uniqueID = &value
	}
}

// svgAttribute is a single attribute of an SVG element. Attributes are kept
// in order because the SVG output is compared byte for byte with Python rich.
type svgAttribute struct {
	name  string
	value any
}

// formatPythonG formats a float the way Python's format(value, "g") does.
func formatPythonG(value float64) string {
	return strconv.FormatFloat(value, 'g', 6, 64)
}

// svgStringify converts an attribute value the way rich's make_tag does:
// floats use format(value, "g") and everything else uses str().
func svgStringify(value any) string {
	switch typed := value.(type) {
	case float64:
		return formatPythonG(typed)
	case float32:
		return formatPythonG(float64(typed))
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case string:
		return typed
	case bool:
		if typed {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(value)
	}
}

// svgMakeTag builds an SVG element, mirroring the make_tag helper in
// Console.export_svg. Attribute names have leading underscores stripped and
// remaining underscores replaced by hyphens. Empty content produces a
// self-closing tag.
func svgMakeTag(name string, content string, attrs ...svgAttribute) string {
	var builder strings.Builder
	builder.WriteByte('<')
	builder.WriteString(name)
	for index, attr := range attrs {
		if index > 0 {
			builder.WriteByte(' ')
		} else {
			builder.WriteByte(' ')
		}
		attrName := strings.ReplaceAll(strings.TrimLeft(attr.name, "_"), "_", "-")
		builder.WriteString(attrName)
		builder.WriteString(`="`)
		builder.WriteString(svgStringify(attr.value))
		builder.WriteByte('"')
	}
	if content != "" {
		builder.WriteByte('>')
		builder.WriteString(content)
		builder.WriteString("</")
		builder.WriteString(name)
		builder.WriteByte('>')
	} else {
		builder.WriteString("/>")
	}
	return builder.String()
}

// escapeSVGText escapes text as HTML and replaces spaces with non-breaking
// spaces, mirroring escape_text in Console.export_svg.
func escapeSVGText(text string) string {
	return strings.ReplaceAll(pythonHTMLEscape(text), " ", "&#160;")
}

// ExportSVG generates an SVG image from the recorded console contents. It
// mirrors Console.export_svg and panics with a *[ConsoleError] when Record is
// false.
func (c *Console) ExportSVG(opts ...ExportSVGOption) string {
	c.consoleExportRecord()
	options := exportSVGOptions{
		title:           "Rich",
		clear:           true,
		codeFormat:      ConsoleSVGFormat,
		fontAspectRatio: 0.61,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	theme := options.theme
	if theme == nil {
		theme = SVGExportTheme
	}

	c.mu.Lock()
	segments := FilterControl(append([]Segment(nil), c.recordBuffer...))
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

	type svgStyleCacheEntry struct {
		style Style
		css   string
	}
	styleCache := make([]svgStyleCacheEntry, 0)
	getSVGStyle := func(style *Style) string {
		for _, entry := range styleCache {
			if entry.style.Equal(*style) {
				return entry.css
			}
		}
		color := theme.ForegroundColor
		if style.Color != nil && !style.Color.IsDefault() {
			color = style.Color.GetTruecolor(theme)
		}
		bgcolor := theme.BackgroundColor
		if style.Bgcolor != nil && !style.Bgcolor.IsDefault() {
			bgcolor = style.Bgcolor.GetTruecolor(theme)
		}
		if styleBoolTrue(style.Reverse) {
			color, bgcolor = bgcolor, color
		}
		if styleBoolTrue(style.Dim) {
			color = BlendRGB(color, bgcolor, 0.4)
		}
		rules := []string{"fill: " + color.Hex()}
		if styleBoolTrue(style.Bold) {
			rules = append(rules, "font-weight: bold")
		}
		if styleBoolTrue(style.Italic) {
			rules = append(rules, "font-style: italic;")
		}
		if styleBoolTrue(style.Underline) {
			rules = append(rules, "text-decoration: underline;")
		}
		if styleBoolTrue(style.Strike) {
			rules = append(rules, "text-decoration: line-through;")
		}
		css := strings.Join(rules, ";")
		styleCache = append(styleCache, svgStyleCacheEntry{style: *style, css: css})
		return css
	}

	width := c.Width()
	const charHeight = 20
	charWidth := float64(charHeight) * options.fontAspectRatio
	lineHeight := float64(charHeight) * 1.22

	const (
		marginTop     = 1
		marginRight   = 1
		marginBottom  = 1
		marginLeft    = 1
		paddingTop    = 40
		paddingRight  = 8
		paddingBottom = 8
		paddingLeft   = 8
	)
	paddingWidth := paddingLeft + paddingRight
	paddingHeight := paddingTop + paddingBottom
	marginWidth := marginLeft + marginRight
	marginHeight := marginTop + marginBottom

	textBackgrounds := make([]string, 0)
	textGroup := make([]string, 0)
	type svgClass struct {
		css    string
		number int
	}
	classes := make([]svgClass, 0)
	classNumbers := make(map[string]int)
	styleNo := 1

	uniqueID := ""
	if options.uniqueID != nil {
		uniqueID = *options.uniqueID
	} else {
		var content strings.Builder
		for _, segment := range segments {
			content.WriteString(segment.Repr())
		}
		content.WriteString(options.title)
		// Python encodes with "utf-8", "ignore".
		encoded := strings.ToValidUTF8(content.String(), "")
		checksum := adler32.Checksum([]byte(encoded))
		uniqueID = "terminal-" + strconv.FormatUint(uint64(checksum), 10)
	}

	y := 0
	lines := SplitAndCropLines(segments, width)
	for lineIndex, line := range lines {
		y = lineIndex
		x := 0
		for _, segment := range line {
			style := segment.Style
			if style == nil {
				style = &Style{}
			}
			rules := getSVGStyle(style)
			classNumber, ok := classNumbers[rules]
			if !ok {
				classNumber = styleNo
				classNumbers[rules] = classNumber
				classes = append(classes, svgClass{css: rules, number: classNumber})
				styleNo++
			}
			className := fmt.Sprintf("r%d", classNumber)

			var hasBackground bool
			var background string
			if styleBoolTrue(style.Reverse) {
				hasBackground = true
				if style.Color == nil {
					background = theme.ForegroundColor.Hex()
				} else {
					background = style.Color.GetTruecolor(theme).Hex()
				}
			} else {
				bgcolor := style.Bgcolor
				hasBackground = bgcolor != nil && !bgcolor.IsDefault()
				if style.Bgcolor == nil {
					background = theme.BackgroundColor.Hex()
				} else {
					background = style.Bgcolor.GetTruecolor(theme).Hex()
				}
			}

			textLength := CellLen(segment.Text)
			if hasBackground {
				textBackgrounds = append(textBackgrounds, svgMakeTag(
					"rect", "",
					svgAttribute{"fill", background},
					svgAttribute{"x", float64(x) * charWidth},
					svgAttribute{"y", float64(y)*lineHeight + 1.5},
					svgAttribute{"width", charWidth * float64(textLength)},
					svgAttribute{"height", lineHeight + 0.25},
					svgAttribute{"shape_rendering", "crispEdges"},
				))
			}

			if segment.Text != strings.Repeat(" ", utf8.RuneCountInString(segment.Text)) {
				textGroup = append(textGroup, svgMakeTag(
					"text", escapeSVGText(segment.Text),
					svgAttribute{"_class", uniqueID + "-" + className},
					svgAttribute{"x", float64(x) * charWidth},
					svgAttribute{"y", float64(y)*lineHeight + float64(charHeight)},
					svgAttribute{"textLength", charWidth * float64(utf8.RuneCountInString(segment.Text))},
					svgAttribute{"clip_path", fmt.Sprintf("url(#%s-line-%d)", uniqueID, y)},
				))
			}
			x += textLength
		}
	}

	lineParts := make([]string, 0, y)
	for lineNo := 0; lineNo < y; lineNo++ {
		offset := float64(lineNo)*lineHeight + 1.5
		rect := svgMakeTag(
			"rect", "",
			svgAttribute{"x", 0},
			svgAttribute{"y", offset},
			svgAttribute{"width", charWidth * float64(width)},
			svgAttribute{"height", lineHeight + 0.25},
		)
		lineParts = append(lineParts, fmt.Sprintf("<clipPath id=\"%s-line-%d\">\n    %s\n            </clipPath>", uniqueID, lineNo, rect))
	}
	linesText := strings.Join(lineParts, "\n")

	styleParts := make([]string, 0, len(classes))
	for _, class := range classes {
		styleParts = append(styleParts, fmt.Sprintf(".%s-r%d { %s }", uniqueID, class.number, class.css))
	}
	stylesText := strings.Join(styleParts, "\n")
	backgroundsText := strings.Join(textBackgrounds, "")
	matrixText := strings.Join(textGroup, "")

	terminalWidth := int(math.Ceil(float64(width)*charWidth + float64(paddingWidth)))
	terminalHeight := float64(y+1)*lineHeight + float64(paddingHeight)
	chrome := svgMakeTag(
		"rect", "",
		svgAttribute{"fill", theme.BackgroundColor.Hex()},
		svgAttribute{"stroke", "rgba(255,255,255,0.35)"},
		svgAttribute{"stroke_width", "1"},
		svgAttribute{"x", marginLeft},
		svgAttribute{"y", marginTop},
		svgAttribute{"width", terminalWidth},
		svgAttribute{"height", terminalHeight},
		svgAttribute{"rx", 8},
	)
	titleColor := theme.ForegroundColor.Hex()
	if options.title != "" {
		chrome += svgMakeTag(
			"text", escapeSVGText(options.title),
			svgAttribute{"_class", uniqueID + "-title"},
			svgAttribute{"fill", titleColor},
			svgAttribute{"text_anchor", "middle"},
			svgAttribute{"x", terminalWidth / 2},
			svgAttribute{"y", marginTop + charHeight + 6},
		)
	}
	chrome += "\n            <g transform=\"translate(26,22)\">\n            <circle cx=\"0\" cy=\"0\" r=\"7\" fill=\"#ff5f57\"/>\n            <circle cx=\"22\" cy=\"0\" r=\"7\" fill=\"#febc2e\"/>\n            <circle cx=\"44\" cy=\"0\" r=\"7\" fill=\"#28c840\"/>\n            </g>\n        "

	return formatExportTemplate(options.codeFormat, map[string]any{
		"unique_id":       uniqueID,
		"char_width":      charWidth,
		"char_height":     charHeight,
		"line_height":     lineHeight,
		"terminal_width":  charWidth*float64(width) - 1,
		"terminal_height": float64(y+1)*lineHeight - 1,
		"width":           terminalWidth + marginWidth,
		"height":          terminalHeight + float64(marginHeight),
		"terminal_x":      marginLeft + paddingLeft,
		"terminal_y":      marginTop + paddingTop,
		"styles":          stylesText,
		"chrome":          chrome,
		"backgrounds":     backgroundsText,
		"matrix":          matrixText,
		"lines":           linesText,
	})
}

// SaveSVG generates an SVG image from the recorded console contents and writes
// it to path as UTF-8. It mirrors Console.save_svg.
func (c *Console) SaveSVG(path string, opts ...ExportSVGOption) error {
	svg := c.ExportSVG(opts...)
	return os.WriteFile(path, []byte(svg), 0o666)
}

//
// Logging
//

// LogOption configures [Console.LogWith], the Go equivalent of the keyword
// arguments of Console.log.
type LogOption func(*logOptions)

type logOptions struct {
	sep         string
	end         string
	style       StyleType
	justify     *JustifyMethod
	emoji       *bool
	markup      *bool
	highlight   *bool
	stackOffset int
}

// WithLogSep sets the separator between objects (Python's sep, default " ").
func WithLogSep(sep string) LogOption {
	return func(options *logOptions) { options.sep = sep }
}

// WithLogEnd sets the string written at the end (Python's end, default "\n").
func WithLogEnd(end string) LogOption {
	return func(options *logOptions) { options.end = end }
}

// WithLogStyle sets a style applied to the logged content (Python's style).
func WithLogStyle(style StyleType) LogOption {
	return func(options *logOptions) { options.style = style }
}

// WithLogJustify sets the justify method (Python's justify).
func WithLogJustify(justify JustifyMethod) LogOption {
	return func(options *logOptions) { options.justify = &justify }
}

// WithLogEmoji overrides the console emoji setting for this call.
func WithLogEmoji(emoji bool) LogOption {
	return func(options *logOptions) { options.emoji = consoleBoolPtr(emoji) }
}

// WithLogMarkup overrides the console markup setting for this call.
func WithLogMarkup(markup bool) LogOption {
	return func(options *logOptions) { options.markup = consoleBoolPtr(markup) }
}

// WithLogHighlight overrides the console highlight setting for this call.
func WithLogHighlight(highlight bool) LogOption {
	return func(options *logOptions) { options.highlight = consoleBoolPtr(highlight) }
}

// WithLogStackOffset sets the stack offset used to find the caller (Python's
// _stack_offset argument, default 1).
func WithLogStackOffset(offset int) LogOption {
	return func(options *logOptions) { options.stackOffset = offset }
}

// Log logs rich content to the terminal, with a time stamp and caller path.
// It mirrors Console.log with its default arguments.
func (c *Console) Log(objects ...any) {
	c.logWith(objects, nil)
}

// LogWith logs rich content with the keyword arguments of Console.log.
func (c *Console) LogWith(objects []any, opts ...LogOption) {
	c.logWith(objects, opts)
}

// logWith implements Console.Log and Console.LogWith. Both exported entry
// points call it so that caller frame offsets are identical no matter which
// one is used.
func (c *Console) logWith(objects []any, opts []LogOption) {
	options := logOptions{sep: " ", end: "\n", stackOffset: 1}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if len(objects) == 0 {
		objects = []any{NewLine{Count: 1}}
	}
	renderHooks := c.getRenderHooks()

	c.enterBuffer()
	defer c.exitBuffer()

	collectOptions := printOptions{
		sep:       options.sep,
		end:       options.end,
		justify:   options.justify,
		emoji:     options.emoji,
		markup:    options.markup,
		highlight: options.highlight,
	}
	renderables := c.collectRenderables(objects, collectOptions)
	if options.style != nil {
		for index, renderable := range renderables {
			renderables[index] = NewStyled(renderable, options.style)
		}
	}

	filename, lineNo, hasFrame := consoleCallerFrameInfo(options.stackOffset)
	var linkPath *string
	path := ""
	if hasFrame {
		if !strings.HasPrefix(filename, "<") {
			if absolute, err := filepath.Abs(filename); err == nil {
				linkPath = &absolute
			} else {
				linkPath = &filename
			}
		}
		separator := string(os.PathSeparator)
		if index := strings.LastIndexAny(filename, separator+"/"); index >= 0 {
			path = filename[index+1:]
		} else {
			path = filename
		}
	}

	callOptions := []LogRenderCallOption{
		WithLogRenderCallTime(c.GetDatetime()),
		WithLogRenderCallPath(path),
		WithLogRenderCallLineNo(lineNo),
	}
	if linkPath != nil {
		callOptions = append(callOptions, WithLogRenderCallLinkPath(*linkPath))
	}
	logRender := c.logRender
	if logRender == nil {
		logRender = NewLogRender(
			WithLogRenderShowTime(c.LogTime),
			WithLogRenderShowPath(c.LogPath),
			WithLogRenderTimeFormat(c.LogTimeFormat),
		)
	}
	row := logRender.Render(c, renderables, callOptions...)
	rows := []RenderableType{row}
	for _, hook := range renderHooks {
		rows = hook.ProcessRenderables(rows)
	}

	renderOptions := c.Options()
	newSegments := make([]Segment, 0)
	for _, renderable := range rows {
		newSegments = append(newSegments, c.Render(renderable, &renderOptions)...)
	}
	for _, line := range SplitAndCropLines(newSegments, c.Width(), WithSegmentPad(false)) {
		c.appendBuffer(line...)
	}
}

// consoleCallerFrameInfo returns the file name and line number of the caller
// of the logging function, mirroring Console._caller_frame_info. offset is the
// Python _stack_offset argument (1 for the direct caller of Log).
func consoleCallerFrameInfo(offset int) (string, int, bool) {
	_, file, line, ok := runtime.Caller(offset + 2)
	return file, line, ok
}

// consoleStrftime formats t using a Python-style strftime format string. It
// supports the commonly used directives with C locale names; %z and %Z produce
// an empty string like Python's naive datetime.now().
func consoleStrftime(t time.Time, format string) string {
	var builder strings.Builder
	pad2 := func(value int) string {
		if value < 0 {
			value = -value
		}
		if value < 10 {
			return "0" + strconv.Itoa(value)
		}
		return strconv.Itoa(value)
	}
	pad3 := func(value int) string {
		switch {
		case value < 10:
			return "00" + strconv.Itoa(value)
		case value < 100:
			return "0" + strconv.Itoa(value)
		}
		return strconv.Itoa(value)
	}
	weekdayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	monthNames := []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	weekday := int(t.Weekday()) // Sunday = 0
	yearDay := t.YearDay()
	isoYear, isoWeek := t.ISOWeek()
	ampm := "AM"
	if t.Hour() >= 12 {
		ampm = "PM"
	}

	for index := 0; index < len(format); index++ {
		character := format[index]
		if character != '%' || index+1 >= len(format) {
			builder.WriteByte(character)
			continue
		}
		index++
		directive := format[index]
		noPad := false
		if directive == '-' && index+1 < len(format) {
			noPad = true
			index++
			directive = format[index]
		}
		number := func(value int) string {
			if noPad {
				return strconv.Itoa(value)
			}
			return pad2(value)
		}
		switch directive {
		case '%':
			builder.WriteByte('%')
		case 'n':
			builder.WriteByte('\n')
		case 't':
			builder.WriteByte('\t')
		case 'a':
			builder.WriteString(weekdayNames[weekday][:3])
		case 'A':
			builder.WriteString(weekdayNames[weekday])
		case 'w':
			builder.WriteString(strconv.Itoa(weekday))
		case 'u':
			isoWeekday := weekday
			if isoWeekday == 0 {
				isoWeekday = 7
			}
			builder.WriteString(strconv.Itoa(isoWeekday))
		case 'd':
			builder.WriteString(number(t.Day()))
		case 'e':
			if t.Day() < 10 {
				builder.WriteString(" " + strconv.Itoa(t.Day()))
			} else {
				builder.WriteString(strconv.Itoa(t.Day()))
			}
		case 'b':
			builder.WriteString(monthNames[int(t.Month())-1][:3])
		case 'B':
			builder.WriteString(monthNames[int(t.Month())-1])
		case 'm':
			builder.WriteString(number(int(t.Month())))
		case 'y':
			builder.WriteString(pad2(t.Year() % 100))
		case 'Y':
			builder.WriteString(fmt.Sprintf("%04d", t.Year()))
		case 'H':
			builder.WriteString(number(t.Hour()))
		case 'I':
			builder.WriteString(number(hour12))
		case 'p':
			builder.WriteString(ampm)
		case 'M':
			builder.WriteString(number(t.Minute()))
		case 'S':
			builder.WriteString(number(t.Second()))
		case 'f':
			builder.WriteString(fmt.Sprintf("%06d", t.Nanosecond()/1000))
		case 'j':
			builder.WriteString(pad3(yearDay))
		case 'U':
			builder.WriteString(pad2((yearDay + 7 - weekday) / 7))
		case 'W':
			mondayWeekday := (weekday + 6) % 7
			builder.WriteString(pad2((yearDay + 7 - mondayWeekday) / 7))
		case 'c':
			builder.WriteString(fmt.Sprintf("%s %s %2d %s %04d",
				weekdayNames[weekday][:3], monthNames[int(t.Month())-1][:3], t.Day(),
				fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second()), t.Year()))
		case 'x':
			builder.WriteString(fmt.Sprintf("%02d/%02d/%02d", int(t.Month()), t.Day(), t.Year()%100))
		case 'X':
			builder.WriteString(fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second()))
		case 'G':
			builder.WriteString(fmt.Sprintf("%04d", isoYear))
		case 'g':
			builder.WriteString(pad2(isoYear % 100))
		case 'V':
			builder.WriteString(pad2(isoWeek))
		case 'C':
			builder.WriteString(pad2(t.Year() / 100))
		case 'D':
			builder.WriteString(fmt.Sprintf("%02d/%02d/%02d", int(t.Month()), t.Day(), t.Year()%100))
		case 'F':
			builder.WriteString(fmt.Sprintf("%04d-%02d-%02d", t.Year(), int(t.Month()), t.Day()))
		case 'R':
			builder.WriteString(fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute()))
		case 'T':
			builder.WriteString(fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second()))
		case 'h':
			builder.WriteString(monthNames[int(t.Month())-1][:3])
		case 'r':
			builder.WriteString(fmt.Sprintf("%02d:%02d:%02d %s", hour12, t.Minute(), t.Second(), ampm))
		case 'z', 'Z':
			// Python's default datetime.now() is naive, so %z and %Z are empty.
		case 's':
			builder.WriteString(strconv.FormatInt(t.Unix(), 10))
		default:
			builder.WriteByte('%')
			builder.WriteByte(directive)
		}
	}
	return builder.String()
}

//
// Rule
//

// ConsoleRuleOption configures [Console.RuleWith]. It is an alias for
// [RuleOption], the options accepted by [NewRule].
type ConsoleRuleOption = RuleOption

// WithConsoleRuleCharacters sets the character(s) used to draw the rule
// (default "─").
func WithConsoleRuleCharacters(characters string) ConsoleRuleOption {
	return WithRuleCharacters(characters)
}

// WithConsoleRuleStyle sets the style of the rule line (default "rule.line").
func WithConsoleRuleStyle(style StyleType) ConsoleRuleOption {
	return WithRuleStyle(style)
}

// WithConsoleRuleEnd sets the character written at the end of the rule
// (default "\n").
func WithConsoleRuleEnd(end string) ConsoleRuleOption {
	return WithRuleEnd(end)
}

// WithConsoleRuleAlign sets how the title is aligned: "left", "center" or
// "right" (default "center").
func WithConsoleRuleAlign(align AlignMethod) ConsoleRuleOption {
	return WithRuleAlign(align)
}

// Rule draws a horizontal line with an optional centered title. It mirrors
// Console.rule with its default arguments.
func (c *Console) Rule(title ...RenderableType) {
	var value RenderableType = ""
	if len(title) > 0 {
		value = title[0]
	}
	c.RuleWith(value)
}

// RuleWith draws a horizontal line with the keyword arguments of
// Console.rule. The rule is rendered with the [Rule] renderable.
func (c *Console) RuleWith(title RenderableType, opts ...ConsoleRuleOption) {
	c.Print(NewRule(title, opts...))
}

// consoleIsASCII reports whether every rune in text is ASCII.
func consoleIsASCII(text string) bool {
	for _, character := range text {
		if character > 127 {
			return false
		}
	}
	return true
}

// Inspect inspects an object and prints the result on this console. It is the
// console-bound counterpart of the package level [Inspect] function.
func (c *Console) Inspect(obj any, opts ...InspectOption) {
	all := make([]InspectOption, 0, len(opts)+1)
	all = append(all, opts...)
	all = append(all, WithInspectConsole(c))
	Inspect(obj, all...)
}

//
// Pretty printing JSON (Console.print_json)
//

// ConsolePrintJSONOption configures [Console.PrintJSON], the Go equivalent of
// the keyword arguments of Console.print_json.
type ConsolePrintJSONOption func(*consolePrintJSONOptions)

type consolePrintJSONOptions struct {
	data          any
	hasData       bool
	indent        any
	highlight     bool
	skipKeys      bool
	ensureASCII   bool
	checkCircular bool
	allowNaN      bool
	defaultFn     func(any) any
	sortKeys      bool
}

// WithPrintJSONData sets the data to encode when no JSON string is given
// (Python's data argument).
func WithPrintJSONData(data any) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) {
		options.data = data
		options.hasData = true
	}
}

// WithPrintJSONIndent sets the indentation (Python's indent argument, default
// 2): nil produces compact output, an int is the number of spaces and a string
// is used as the indent unit.
func WithPrintJSONIndent(indent any) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.indent = indent }
}

// WithPrintJSONHighlight enables or disables JSON syntax highlighting
// (default true).
func WithPrintJSONHighlight(highlight bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.highlight = highlight }
}

// WithPrintJSONSkipKeys skips object keys that are not basic types (Python's
// skip_keys argument).
func WithPrintJSONSkipKeys(skipKeys bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.skipKeys = skipKeys }
}

// WithPrintJSONEnsureASCII escapes all non-ASCII characters (Python's
// ensure_ascii argument, default false).
func WithPrintJSONEnsureASCII(ensureASCII bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.ensureASCII = ensureASCII }
}

// WithPrintJSONCheckCircular enables circular reference checking (Python's
// check_circular argument, default true).
func WithPrintJSONCheckCircular(checkCircular bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.checkCircular = checkCircular }
}

// WithPrintJSONAllowNaN allows NaN and Infinity values (Python's allow_nan
// argument, default true).
func WithPrintJSONAllowNaN(allowNaN bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.allowNaN = allowNaN }
}

// WithPrintJSONDefault sets a function which converts values that cannot be
// encoded as JSON (Python's default argument).
func WithPrintJSONDefault(defaultFn func(any) any) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.defaultFn = defaultFn }
}

// WithPrintJSONSortKeys sorts object keys (Python's sort_keys argument, default
// false; Go maps are always sorted because Go map iteration order is
// unspecified).
func WithPrintJSONSortKeys(sortKeys bool) ConsolePrintJSONOption {
	return func(options *consolePrintJSONOptions) { options.sortKeys = sortKeys }
}

// PrintJSON pretty prints JSON. It mirrors Console.print_json: when json is a
// string it is parsed and re-encoded; when json is nil the data given with
// [WithPrintJSONData] is encoded. Any other type for json panics with a
// TypeError-like error, matching Python.
func (c *Console) PrintJSON(jsonValue any, opts ...ConsolePrintJSONOption) {
	options := consolePrintJSONOptions{
		indent:        2,
		highlight:     true,
		checkCircular: true,
		allowNaN:      true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	jsonOptions := []JSONOption{
		WithJSONIndent(options.indent),
		WithJSONHighlight(options.highlight),
		WithJSONSkipKeys(options.skipKeys),
		WithJSONEnsureASCII(options.ensureASCII),
		WithJSONCheckCircular(options.checkCircular),
		WithJSONAllowNaN(options.allowNaN),
		WithJSONDefault(options.defaultFn),
		WithJSONSortKeys(options.sortKeys),
	}
	var jsonRenderable *JSON
	if jsonValue == nil {
		jsonRenderable = NewJSONFromData(options.data, jsonOptions...)
	} else {
		text, ok := jsonValue.(string)
		if !ok {
			panic(&ConsoleError{Message: fmt.Sprintf("json must be str. Did you mean print_json(data=%v) ?", jsonValue)})
		}
		jsonRenderable = NewJSON(text, jsonOptions...)
	}
	c.PrintWith([]any{jsonRenderable}, WithPrintSoftWrap(true))
}

// consoleJSONObject is an ordered JSON object, used so that re-encoding a JSON
// string preserves the key order the way Python's dict does.
type consoleJSONObject struct {
	keys   []string
	values map[string]any
}

// consoleJSONKeyString converts a map key to a JSON object key the way Python
// does: strings are used as is, ints/floats use their string form and bools
// and nil become "true", "false" and "null".
func consoleJSONKeyString(key reflect.Value) (string, bool) {
	if key.Kind() == reflect.Interface {
		if key.IsNil() {
			return "null", true
		}
		return consoleJSONKeyString(key.Elem())
	}
	switch key.Kind() {
	case reflect.String:
		return key.String(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(key.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return stylePyFloatRepr(key.Float()), true
	case reflect.Bool:
		if key.Bool() {
			return "true", true
		}
		return "false", true
	case reflect.Interface, reflect.Pointer:
		if key.IsNil() {
			return "null", true
		}
	}
	return "", false
}

// sortStrings sorts a slice of strings in place.
func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// consoleJSONEncodeString encodes a JSON string, mirroring Python's json
// encoder for the ensure_ascii option.
func consoleJSONEncodeString(text string, ensureASCII bool) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, character := range text {
		switch character {
		case '"':
			builder.WriteString(`\"`)
		case '\\':
			builder.WriteString(`\\`)
		case '\b':
			builder.WriteString(`\b`)
		case '\f':
			builder.WriteString(`\f`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if character < 0x20 || (ensureASCII && character >= 0x7f) {
				if character <= 0xFFFF {
					fmt.Fprintf(&builder, `\u%04x`, character)
				} else {
					high, low := utf16.EncodeRune(character)
					fmt.Fprintf(&builder, `\u%04x\u%04x`, high, low)
				}
			} else {
				builder.WriteRune(character)
			}
		}
	}
	builder.WriteByte('"')
	return builder.String()
}

// Compile-time checks.
var (
	_ Renderable = consoleNewLine{}
	_ Renderable = NewLine{}
	_ Renderable = (*NewLine)(nil)
	_ Renderable = ScreenUpdate{}
	_ Renderable = (*ScreenUpdate)(nil)
	_ Renderable = (*Group)(nil)
	_ Measurable = (*Group)(nil)
	_ Renderable = (*Status)(nil)
	_ Measurable = (*Status)(nil)
)
