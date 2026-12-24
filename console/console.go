package console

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
	"unicode/utf8"

	alignpkg "github.com/chhongzh/go-rich/align"
	"github.com/chhongzh/go-rich/cells"
	colorpkg "github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/exportformat"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/inspect"
	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/json"
	jupyterpkg "github.com/chhongzh/go-rich/jupyter"
	pagerpkg "github.com/chhongzh/go-rich/pager"
	"github.com/chhongzh/go-rich/pretty"
	rulepkg "github.com/chhongzh/go-rich/rule"
	"github.com/chhongzh/go-rich/screen"
	stylepkg "github.com/chhongzh/go-rich/style"
	"github.com/chhongzh/go-rich/styled"
	"github.com/chhongzh/go-rich/winconsole"
)

// ColorSystems maps the color system names accepted by Python's Console
// color_system argument on to their values. It mirrors rich.console.COLOR_SYSTEMS.
var ColorSystems = map[string]colorpkg.ColorSystem{
	"standard":  colorpkg.ColorSystemStandard,
	"256":       colorpkg.ColorSystemEightBit,
	"truecolor": colorpkg.ColorSystemTruecolor,
	"windows":   colorpkg.ColorSystemWindows,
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
var consoleTermColors = map[string]colorpkg.ColorSystem{
	"kitty":    colorpkg.ColorSystemEightBit,
	"256color": colorpkg.ColorSystemEightBit,
	"16color":  colorpkg.ColorSystemStandard,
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
	Style geometry.StyleType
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
	EmojiVariant core.EmojiVariant
	// Highlight enables automatic highlighting. It defaults to true.
	Highlight bool
	// Highlighter is the default highlighter, ReprHighlighter by default. A
	// nil highlighter disables highlighting, mirroring Python's
	// highlighter=None (which selects NullHighlighter).
	Highlighter core.Highlighter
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
	colorSystem    colorpkg.ColorSystem
	colorSystemSet bool

	// noColorSet records whether NoColor was configured explicitly rather
	// than derived from the NO_COLOR environment variable.
	noColorSet bool

	// theme is the base theme; themeStack is the active theme stack.
	theme      *stylepkg.Theme
	themeStack *stylepkg.ThemeStack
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
	buffer       []core.Segment
	bufferIndex  int
	recordBuffer []core.Segment
	altScreen    bool

	// logRender formats log lines (Python's _log_render). It is configured
	// from LogTime, LogPath and LogTimeFormat when the console is created.
	logRender *LogRender

	// renderHooks is the stack of render hooks (Python's _render_hooks),
	// guarded by mu.
	renderHooks []core.RenderHook

	// liveStack is the stack of live displays (Python's _live_stack), guarded
	// by mu.
	liveStack []any
}

// ConsoleOption configures a [Console] constructed with [NewConsole].
type ConsoleOption func(*Console) //nolint:revive // established public API name

// applyJupyterDefaults sets the default console size for Jupyter notebooks,
// unless it was overridden by JUPYTER_COLUMNS / JUPYTER_LINES.
func (c *Console) applyJupyterDefaults() {
	if !c.isJupyter {
		return
	}
	c.applyJupyterWidth()
	c.applyJupyterHeight()
}

// applyJupyterWidth sets the notebook default width unless already set.
func (c *Console) applyJupyterWidth() {
	if c.widthSet {
		return
	}
	columns := JupyterDefaultColumns
	if value, ok := consoleParseEnvInt(c.getEnv("JUPYTER_COLUMNS")); ok {
		columns = value
	}
	c.width = columns
	c.widthSet = true
}

// applyJupyterHeight sets the notebook default height unless already set.
func (c *Console) applyJupyterHeight() {
	if c.heightSet {
		return
	}
	lines := JupyterDefaultLines
	if value, ok := consoleParseEnvInt(c.getEnv("JUPYTER_LINES")); ok {
		lines = value
	}
	c.height = lines
	c.heightSet = true
}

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
		Highlighter:   core.NewReprHighlighter(),
		colorSystem:   colorpkg.ColorSystemAuto,
	}
	for _, option := range opts {
		if option != nil {
			option(console)
		}
	}

	// In Jupyter notebooks the default size is 115x100, unless overridden by
	// JUPYTER_COLUMNS / JUPYTER_LINES. This runs before the COLUMNS / LINES
	// handling, as in Python.
	console.applyJupyterDefaults()

	// legacy_windows defaults to auto-detection.
	if !console.legacyWindowsSet {
		console.legacyWindows = winconsole.IsLegacyWindows() && !console.isJupyter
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
				console.forceInteractive = core.ConsoleBoolPtr(false)
			case "1":
				console.forceInteractive = core.ConsoleBoolPtr(true)
			}
		}
	}
	// The base theme (Python: themes.DEFAULT when no theme is given).
	if console.theme == nil {
		console.theme = stylepkg.NewTheme(nil)
	}
	console.themeStack = stylepkg.NewThemeStack(console.theme)

	// color_system="auto" detects the color system from the environment.
	if !console.colorSystemSet {
		console.colorSystem = console.DetectColorSystem()
	}

	if console.GetDatetime == nil {
		console.GetDatetime = time.Now
	}
	if console.GetTime == nil {
		console.GetTime = func() float64 {
			return time.Since(core.ConsoleProcessStart).Seconds()
		}
	}
	console.logRender = NewLogRender(
		WithLogRenderShowTime(console.LogTime),
		WithLogRenderShowPath(console.LogPath),
		WithLogRenderTimeFormat(console.LogTimeFormat),
	)
	return console
}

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
			console.colorSystem = colorpkg.ColorSystemNone
			console.colorSystemSet = true
		case colorpkg.ColorSystem:
			console.setColorSystem(value)
		case *colorpkg.ColorSystem:
			if value == nil {
				console.colorSystem = colorpkg.ColorSystemNone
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
func (c *Console) setColorSystem(system colorpkg.ColorSystem) {
	if system == colorpkg.ColorSystemAuto {
		c.colorSystemSet = false
		return
	}
	switch system {
	case colorpkg.ColorSystemNone, colorpkg.ColorSystemStandard, colorpkg.ColorSystemEightBit, colorpkg.ColorSystemTruecolor, colorpkg.ColorSystemWindows:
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
func ParseColorSystem(name string) colorpkg.ColorSystem {
	switch name {
	case "auto":
		return colorpkg.ColorSystemAuto
	case "none":
		return colorpkg.ColorSystemNone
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
		console.forceTerminal = core.ConsoleBoolPtr(force)
	}
}

// WithForceInteractive enables or disables interactive mode. Without this
// option interactive mode is enabled for non-dumb terminals.
func WithForceInteractive(interactive bool) ConsoleOption {
	return func(console *Console) {
		console.forceInteractive = core.ConsoleBoolPtr(interactive)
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
func WithEmojiVariant(variant core.EmojiVariant) ConsoleOption {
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
func WithTheme(theme *stylepkg.Theme) ConsoleOption {
	return func(console *Console) {
		console.theme = theme
	}
}

// WithStyle sets a style applied to all output (Python's style argument). It
// may be a [Style], a style definition string, or nil for no style.
func WithStyle(style geometry.StyleType) ConsoleOption {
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
func WithHighlighter(highlighter core.Highlighter) ConsoleOption {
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

// consoleBoolOr returns *value when value is non-nil, otherwise defaultValue.
// It mirrors Python's `value or (value is None and default)` used for the
// tri-state emoji/markup/highlight flags.
func consoleBoolOr(value *bool, defaultValue bool) bool {
	if value != nil {
		return *value
	}
	return defaultValue
}

// DetectLegacyWindows reports whether output is written to a legacy Windows
// console. It mirrors rich.console.detect_legacy_windows: on Windows, legacy
// mode is used when the console does not support virtual terminal processing.
// Use [WithLegacyWindows] to override the result.
func DetectLegacyWindows() bool {
	return winconsole.IsLegacyWindows()
}

// detectLegacyWindows is the internal alias of [DetectLegacyWindows].
func detectLegacyWindows() bool {
	return DetectLegacyWindows()
}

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
	file := c.outputFile()
	if encoder, ok := file.(interface{ Encoding() string }); ok {
		if value := encoder.Encoding(); value != "" {
			return strings.ToLower(value)
		}
	}
	return "utf-8"
}

// ColorSystem returns the color system used by the console, or
// [ColorSystemNone] (0) when colors are disabled. It is the Go equivalent of
// Console.color_system (which returns a name string or None in Python).
func (c *Console) ColorSystem() colorpkg.ColorSystem {
	return c.colorSystem
}

// ColorSystemName returns the Python name of the console color system, for
// example "standard", "256", "truecolor" or "windows", or "" when colors are
// disabled. It mirrors the string returned by Python's Console.color_system.
func (c *Console) ColorSystemName() string {
	switch c.colorSystem {
	case colorpkg.ColorSystemStandard:
		return "standard"
	case colorpkg.ColorSystemEightBit:
		return "256"
	case colorpkg.ColorSystemTruecolor:
		return "truecolor"
	case colorpkg.ColorSystemWindows:
		return "windows"
	case colorpkg.ColorSystemNone, colorpkg.ColorSystemAuto:
		return ""
	}
	return ""
}

// DetectColorSystem detects the color system from the terminal and
// environment variables. It mirrors Console._detect_color_system.
func (c *Console) DetectColorSystem() colorpkg.ColorSystem {
	if c.isJupyter {
		return colorpkg.ColorSystemTruecolor
	}
	if !c.IsTerminal() || c.IsDumbTerminal() {
		return colorpkg.ColorSystemNone
	}
	if runtime.GOOS == "windows" {
		if c.legacyWindows {
			return colorpkg.ColorSystemWindows
		}
		// Python asks the Windows console for its features: a modern console
		// with truecolor support uses 24-bit color, otherwise 256 colors.
		if winconsole.GetWindowsConsoleFeatures().Truecolor {
			return colorpkg.ColorSystemTruecolor
		}
		return colorpkg.ColorSystemEightBit
	}
	colorTerm := strings.ToLower(strings.TrimSpace(c.getEnv("COLORTERM")))
	if colorTerm == "truecolor" || colorTerm == "24bit" {
		return colorpkg.ColorSystemTruecolor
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
	return colorpkg.ColorSystemStandard
}

// Size returns the size of the console. It mirrors Console.size.
//
// Explicitly configured width/height take precedence; otherwise the size is
// taken from the COLUMNS and LINES environment variables, falling back to
// 80x25. A dumb terminal always reports 80x25. Querying the size of a real
// terminal file descriptor is not implemented yet.
func (c *Console) Size() geometry.Size {
	legacy := c.legacyWindows
	if c.widthSet && c.heightSet {
		return geometry.Size{Width: c.width - consoleBoolInt(legacy), Height: c.height}
	}
	if c.IsDumbTerminal() {
		return geometry.Size{Width: 80, Height: 25}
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
	return geometry.Size{Width: width, Height: height}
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
func (c *Console) Options() geometry.ConsoleOptions {
	size := c.Size()
	return geometry.ConsoleOptions{
		Size:          size,
		MaxHeight:     size.Height,
		LegacyWindows: c.legacyWindows,
		MinWidth:      1,
		MaxWidth:      size.Width,
		Encoding:      c.Encoding(),
		IsTerminal:    c.IsTerminal(),
	}
}

// PushTheme pushes a theme on to the top of the theme stack. When inherit is
// true (the default) the styles of the current theme are inherited and
// overridden by the new theme. It mirrors Console.push_theme.
func (c *Console) PushTheme(theme *stylepkg.Theme, inherit ...bool) {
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
func (c *Console) ThemeStack() *stylepkg.ThemeStack {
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
func (c *Console) GetStyle(style geometry.StyleType, defaults ...stylepkg.Style) stylepkg.Style {
	var defaultStyle *stylepkg.Style
	if len(defaults) > 0 {
		value := defaults[0]
		defaultStyle = &value
	}
	withDefault := func() stylepkg.Style {
		if defaultStyle != nil {
			return *defaultStyle
		}
		return stylepkg.NullStyle()
	}

	switch value := style.(type) {
	case nil:
		return withDefault()
	case stylepkg.Style:
		return value
	case *stylepkg.Style:
		if value != nil {
			return *value
		}
		return withDefault()
	case string:
		themeStyle, found := c.lookupThemeStyle(value)
		if found {
			if stylepkg.StyleLinkTruthy(themeStyle.Link) {
				return themeStyle.Copy()
			}
			return themeStyle
		}
		parsed, err := stylepkg.ParseStyle(value)
		if err == nil {
			return parsed
		}
		if defaultStyle != nil {
			return *defaultStyle
		}
		panic(&core.MissingStyle{Message: fmt.Sprintf("Failed to get style %s; %s", colorpkg.ColorPyRepr(value), err.Error())})
	default:
		if defaultStyle != nil {
			return *defaultStyle
		}
		panic(&core.MissingStyle{Message: fmt.Sprintf("Failed to get style %v; unsupported style type %T", style, style)})
	}
}

// lookupThemeStyle looks up a style name in the current theme.
func (c *Console) lookupThemeStyle(name string) (stylepkg.Style, bool) {
	if c == nil {
		style, ok := stylepkg.DefaultStyles[name]
		return style, ok
	}
	c.themeMu.RLock()
	defer c.themeMu.RUnlock()
	if c.themeStack == nil {
		return stylepkg.Style{}, false
	}
	return c.themeStack.Get(name)
}

// consoleNewLine is a renderable that generates newline(s). It is the
// unexported counterpart of rich.console.NewLine used when Print is called
// without objects.
type consoleNewLine struct {
	count int
}

// Render implements [Renderable].
func (n consoleNewLine) Render(_ core.Console, _ geometry.ConsoleOptions) []core.Segment {
	return []core.Segment{{Text: strings.Repeat("\n", n.count)}}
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
func (c *Console) RenderStr(text string, opts ...core.RenderStrOption) *core.Text {
	var options core.RenderStrOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return c.renderStr(text, options)
}

// renderStr implements Console.render_str.
func (c *Console) renderStr(text string, options core.RenderStrOptions) *core.Text {
	emojiEnabled := consoleBoolOr(options.Emoji, c.Emoji)
	markupEnabled := consoleBoolOr(options.Markup, c.Markup)
	highlightEnabled := consoleBoolOr(options.Highlight, c.Highlight)

	var richText *core.Text
	if markupEnabled {
		rendered, err := core.RenderMarkup(text, options.Style, emojiEnabled, c.EmojiVariant)
		if err != nil {
			panic(err)
		}
		rendered.SetJustify(options.Justify)
		rendered.SetOverflow(options.Overflow)
		richText = rendered
	} else {
		plain := text
		if emojiEnabled {
			plain = core.EmojiReplace(text, c.EmojiVariant)
		}
		richText = core.NewText(plain, core.WithTextStyle(options.Style))
		richText.SetJustify(options.Justify)
		richText.SetOverflow(options.Overflow)
	}

	if highlightEnabled {
		highlighter := options.Highlighter
		if highlighter == nil {
			highlighter = c.Highlighter
		}
		plain := richText.Plain()
		var highlightText *core.Text
		if highlighter != nil {
			highlighted, err := core.Highlight(highlighter, plain)
			if err == nil {
				highlightText = highlighted
			}
		}
		if highlightText == nil {
			// A nil highlighter behaves like Python's NullHighlighter: the
			// text is rebuilt from the plain string.
			highlightText = core.NewText(plain)
		}
		highlightText.CopyStyles(richText)
		return highlightText
	}
	return richText
}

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
func (c *Console) Render(renderable geometry.RenderableType, options *geometry.ConsoleOptions) []core.Segment {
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
	if _, ok := renderable.(core.RichCast); ok {
		renderable = core.RichCastValue(renderable)
	}

	switch value := renderable.(type) {
	case nil:
		return nil
	case string:
		text := c.renderStr(value, core.RenderStrOptions{
			Highlight: renderOptions.Highlight,
			Markup:    renderOptions.Markup,
		})
		return text.Render(c, renderOptions)
	case core.Text:
		copied := value
		return copied.Render(c, renderOptions)
	case *core.Text:
		if value == nil {
			return nil
		}
		return value.Render(c, renderOptions)
	case core.Segment:
		return []core.Segment{value}
	case *core.Segment:
		if value == nil {
			return nil
		}
		return []core.Segment{*value}
	case core.Renderable:
		return value.Render(c, renderOptions)
	case interface {
		Render(*Console, geometry.ConsoleOptions) []core.Segment
	}:
		return value.Render(c, renderOptions)
	default:
		panic(&core.NotRenderableError{Message: fmt.Sprintf(
			"Unable to render %v; A str, Segment or object with __rich_console__ method is required",
			renderable,
		)})
	}
}

// resolveOptionalStyle converts an optional style value to a *Style, returning
// nil for nil or null styles and resolving style names with [Console.GetStyle].
func (c *Console) ResolveOptionalStyle(style geometry.StyleType) *stylepkg.Style {
	switch value := style.(type) {
	case nil:
		return nil
	case stylepkg.Style:
		if value.IsNull() {
			return nil
		}
		copied := value
		return &copied
	case *stylepkg.Style:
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
func (c *Console) RenderLines(renderable geometry.RenderableType, options *geometry.ConsoleOptions, opts ...core.RenderLinesOption) [][]core.Segment {
	renderOptions := c.Options()
	if options != nil {
		renderOptions = *options
	}
	lineOptions := core.RenderLinesOptions{Pad: true}
	for _, option := range opts {
		if option != nil {
			option(&lineOptions)
		}
	}
	style := c.ResolveOptionalStyle(lineOptions.Style)

	rendered := c.Render(renderable, &renderOptions)
	if style != nil {
		rendered = core.ApplyStyle(rendered, style, nil)
	}

	lines := core.SplitAndCropLines(
		rendered,
		renderOptions.MaxWidth,
		core.WithSegmentStyle(style),
		core.WithSegmentPad(lineOptions.Pad),
		core.WithSegmentIncludeNewLines(lineOptions.NewLines),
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
			blank := core.Segment{Text: strings.Repeat(" ", renderOptions.MaxWidth), Style: style}
			for index := 0; index < extraLines; index++ {
				if lineOptions.NewLines {
					lines = append(lines, []core.Segment{blank, core.Line()})
				} else {
					lines = append(lines, []core.Segment{blank})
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
func (c *Console) Measure(renderable geometry.RenderableType, options *geometry.ConsoleOptions) core.Measurement {
	measureOptions := c.Options()
	if options != nil {
		measureOptions = *options
	}
	return core.Measurement{}.Get(c, measureOptions, renderable)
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
	c.printObjects(objects, core.DefaultPrintOptions())
}

// Println is a Go-style alias for [Console.Print]: it prints objects with the
// Python defaults (separator " ", ending "\n").
func (c *Console) Println(objects ...any) {
	c.printObjects(objects, core.DefaultPrintOptions())
}

// PrintWith prints objects with the keyword arguments of Python's
// Console.print. Use the WithPrint* options to set them:
//
//	console.PrintWith([]any{"Hello", "world"}, rich.WithPrintSep("-"), rich.WithPrintEnd("!"))
func (c *Console) PrintWith(objects []any, opts ...core.PrintOption) {
	options := core.DefaultPrintOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	c.printObjects(objects, options)
}

// printObjects implements Console.print.
func (c *Console) printObjects(objects []any, options core.PrintOptions) {
	if len(objects) == 0 {
		if options.End == "\n" {
			objects = []any{consoleNewLine{count: 1}}
		} else {
			objects = []any{""}
		}
	}

	softWrap := options.SoftWrap
	if softWrap == nil {
		softWrap = core.ConsoleBoolPtr(c.SoftWrap)
	}
	noWrap := options.NoWrap
	overflow := options.Overflow
	crop := options.Crop
	if *softWrap {
		if noWrap == nil {
			noWrap = core.ConsoleBoolPtr(true)
		}
		if overflow == nil {
			value := geometry.OverflowIgnore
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
	renderOptions.Justify = options.Justify
	renderOptions.Overflow = overflow
	if options.Width != nil {
		width := *options.Width
		if consoleWidth := c.Width(); width > consoleWidth {
			width = consoleWidth
		}
		renderOptions = renderOptions.WithWidth(width)
	}
	renderOptions = renderOptions.WithHeight(options.Height)
	renderOptions.NoWrap = noWrap
	renderOptions.Markup = options.Markup
	renderOptions.Highlight = options.Highlight

	newSegments := make([]core.Segment, 0)
	if options.Style == nil {
		for _, renderable := range renderables {
			newSegments = append(newSegments, c.Render(renderable, &renderOptions)...)
		}
	} else {
		renderStyle := c.GetStyle(options.Style)
		newLine := core.Line()
		for _, renderable := range renderables {
			for _, terminator := range core.SplitLinesTerminator(c.Render(renderable, &renderOptions)) {
				newSegments = append(newSegments, core.ApplyStyle(terminator.Line, &renderStyle, nil)...)
				if terminator.NewLine {
					newSegments = append(newSegments, newLine)
				}
			}
		}
	}

	if options.NewLineStart {
		var text strings.Builder
		for _, segment := range newSegments {
			text.WriteString(segment.Text)
		}
		if len(py.SplitLines(text.String())) > 1 {
			newSegments = append([]core.Segment{core.Line()}, newSegments...)
		}
	}

	if crop {
		for _, line := range core.SplitAndCropLines(newSegments, c.Width(), core.WithSegmentPad(false)) {
			c.appendBuffer(line...)
		}
	} else {
		c.appendBuffer(newSegments...)
	}
}

// collectRenderables combines a number of objects and text into renderables,
// mirroring Console._collect_renderables.
func (c *Console) collectRenderables(objects []any, options core.PrintOptions) []geometry.RenderableType {
	renderables := make([]geometry.RenderableType, 0, len(objects))
	texts := make([]*core.Text, 0, len(objects))
	highlightEnabled := consoleBoolOr(options.Highlight, c.Highlight)

	appendRenderable := func(renderable geometry.RenderableType) {
		if options.Justify != nil {
			switch *options.Justify {
			case geometry.JustifyLeft, geometry.JustifyCenter, geometry.JustifyRight:
				renderable = alignpkg.NewAlign(renderable, geometry.AlignMethod(*options.Justify))
			case geometry.JustifyDefault, geometry.JustifyFull:
				// Default and full justification do not wrap in Align, matching
				// Python's _collect_renderables.
			}
		}
		renderables = append(renderables, renderable)
	}

	flushText := func() {
		if len(texts) == 0 {
			return
		}
		sepText := core.NewText(options.Sep)
		sepText.SetJustify(options.Justify)
		sepText.SetEnd(options.End)
		renderables = append(renderables, sepText.Join(texts...))
		texts = texts[:0]
	}

	plainText := func(value any) *core.Text {
		text := core.ToString(value)
		if highlightEnabled && c.Highlighter != nil {
			if highlighted, err := core.Highlight(c.Highlighter, text); err == nil {
				return highlighted
			}
		}
		return core.NewText(text)
	}

	prettyHighlighter := core.Highlighter(core.NewNullHighlighter())
	if highlightEnabled && c.Highlighter != nil {
		prettyHighlighter = c.Highlighter
	}

	for _, object := range objects {
		if _, ok := object.(core.RichCast); ok {
			object = core.RichCastValue(object)
		}
		switch value := object.(type) {
		case nil:
			texts = append(texts, plainText(nil))
		case string:
			texts = append(texts, c.renderStr(value, core.RenderStrOptions{
				Emoji:     options.Emoji,
				Markup:    options.Markup,
				Highlight: options.Highlight,
			}))
		case core.Text:
			copied := value
			texts = append(texts, &copied)
		case *core.Text:
			if value == nil {
				texts = append(texts, plainText(nil))
			} else {
				texts = append(texts, value)
			}
		case core.Segment:
			flushText()
			appendRenderable(value)
		case *core.Segment:
			if value == nil {
				texts = append(texts, plainText(nil))
			} else {
				flushText()
				appendRenderable(*value)
			}
		case core.Renderable:
			flushText()
			appendRenderable(value)
		case interface {
			Render(*Console, geometry.ConsoleOptions) []core.Segment
		}:
			flushText()
			appendRenderable(value)
		default:
			if consoleIsExpandable(value) {
				flushText()
				appendRenderable(pretty.NewPretty(value, pretty.WithPrettyHighlighter(prettyHighlighter)))
			} else {
				texts = append(texts, plainText(value))
			}
		}
	}
	flushText()

	if c.Style != nil {
		style := c.GetStyle(c.Style)
		for index, renderable := range renderables {
			renderables[index] = styled.Styled{Renderable: renderable, Style: style}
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
func (c *Console) appendBuffer(segments ...core.Segment) {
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
		jupyterpkg.Display(buffer, c.renderBuffer(buffer))
		return
	}
	file := c.outputFile()
	if runtime.GOOS == "windows" && c.legacyWindows {
		if fileno, ok := consoleFileDescriptor(file); ok && (fileno == 1 || fileno == 2) {
			legacyBuffer := buffer
			if c.NoColor && c.colorSystem != colorpkg.ColorSystemNone {
				legacyBuffer = core.RemoveColor(legacyBuffer)
			}
			winconsole.LegacyWindowsRender(legacyBuffer, winconsole.NewLegacyWindowsTerm(file))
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
func (c *Console) RenderBuffer(segments []core.Segment) string {
	return c.renderBuffer(segments)
}

// renderBuffer renders buffered segments to a string, applying the ANSI
// styles for the console color system. It mirrors Console._render_buffer.
func (c *Console) renderBuffer(buffer []core.Segment) string {
	colorSystem := c.ColorSystem()
	legacyWindows := c.LegacyWindows()
	notTerminal := !c.IsTerminal()
	if c.NoColor && colorSystem != colorpkg.ColorSystemNone {
		buffer = core.RemoveColor(buffer)
	}
	var builder strings.Builder
	for _, segment := range buffer {
		if segment.Style != nil && !segment.Style.IsNull() {
			builder.WriteString(segment.Style.Render(segment.Text, colorSystem, legacyWindows))
		} else if !notTerminal || len(segment.Control) == 0 {
			builder.WriteString(segment.Text)
		}
	}
	return builder.String()
}

// Control inserts non-printing control codes, such as the escape sequences
// produced by the helpers in control.go. It mirrors Console.control.
func (c *Console) Control(controls ...*core.Control) {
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
	c.Control(core.ControlBell())
}

// Clear clears the screen; when home is true (the default) the cursor is also
// moved to the home position. It mirrors Console.clear.
func (c *Console) Clear(home ...bool) {
	useHome := true
	if len(home) > 0 {
		useHome = home[0]
	}
	if useHome {
		c.Control(core.ControlClear(), core.ControlHome())
	} else {
		c.Control(core.ControlClear())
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
		c.Control(core.ControlShowCursor(visible))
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
		c.Control(core.ControlAltScreen(value))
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
		c.Control(core.ControlTitle(title))
		return true
	}
	return false
}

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
func (n NewLine) Render(_ core.Console, _ geometry.ConsoleOptions) []core.Segment {
	return []core.Segment{{Text: strings.Repeat("\n", n.Count)}}
}

// ScreenUpdate renders a list of lines at a given offset. It mirrors
// rich.console.ScreenUpdate.
type ScreenUpdate struct {
	// Lines is the rendered lines to display.
	Lines [][]core.Segment
	// X is the column offset.
	X int
	// Y is the row offset.
	Y int
}

// NewScreenUpdate creates a ScreenUpdate at the given offset.
func NewScreenUpdate(lines [][]core.Segment, x, y int) *ScreenUpdate {
	return &ScreenUpdate{Lines: lines, X: x, Y: y}
}

// Render implements [Renderable], mirroring ScreenUpdate.__rich_console__.
func (s ScreenUpdate) Render(_ core.Console, _ geometry.ConsoleOptions) []core.Segment {
	segments := make([]core.Segment, 0)
	for offset, line := range s.Lines {
		segments = append(segments, core.ControlMoveTo(s.X, s.Y+offset).Segment)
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
		return "", &core.CaptureError{Message: "Capture result is not available until context manager exits."}
	}
	return *c.result, nil
}

// ThemeContext is a helper to use a temporary theme. It mirrors
// rich.console.ThemeContext. Use [Console.UseTheme] to create one.
type ThemeContext struct {
	// Console is the console whose theme is temporarily replaced.
	Console *Console
	// Theme is the theme pushed on to the stack.
	Theme *stylepkg.Theme
	// Inherit records the inherit argument (note that, as in Python rich
	// 15.1.0, the theme is pushed with inheritance enabled regardless).
	Inherit bool
}

// NewThemeContext creates a ThemeContext for console.
func NewThemeContext(console *Console, theme *stylepkg.Theme, inherit ...bool) *ThemeContext {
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

// getRenderHooks returns a copy of the render hook stack.
func (c *Console) getRenderHooks() []core.RenderHook {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]core.RenderHook(nil), c.renderHooks...)
}

// PushRenderHook adds a new render hook to the stack. It mirrors
// Console.push_render_hook.
func (c *Console) PushRenderHook(hook core.RenderHook) {
	if hook == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.renderHooks = append(c.renderHooks, hook)
}

// PopRenderHook pops the last render hook from the stack and returns it. It
// mirrors Console.pop_render_hook (which returns None in Python).
func (c *Console) PopRenderHook() core.RenderHook {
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
	if c.colorSystem != colorpkg.ColorSystemNone {
		colorSystem = c.colorSystem.String()
	}
	return fmt.Sprintf("<console width=%d %s>", c.Width(), colorSystem)
}

// String implements fmt.Stringer with the same representation as [Console.Repr].
func (c *Console) String() string {
	return c.Repr()
}

// UseTheme returns a helper which temporarily uses the given theme on this
// console. It mirrors Console.use_theme. In Go call [ThemeContext.Enter] and
// [ThemeContext.Exit] around the code that should use the theme.
func (c *Console) UseTheme(theme *stylepkg.Theme, inherit ...bool) *ThemeContext {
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
func (c *Console) Screen(args ...any) *screen.ScreenContext {
	hideCursor := true
	var style geometry.StyleType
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
	return screen.NewScreenContext(c, hideCursor, style)
}

// Pager returns a helper which buffers output and displays it in a pager. It
// mirrors Console.pager; use [PagerContext.Enter] and [PagerContext.Exit].
//
// Python's arguments are optional: Pager() uses a SystemPager with styles and
// links disabled, Pager(pager) sets the pager, and
// Pager(pager, styles, links) sets all three.
func (c *Console) Pager(args ...any) *pagerpkg.PagerContext {
	var pager pagerpkg.Pager
	styles, links := false, false
	if len(args) > 0 && args[0] != nil {
		switch value := args[0].(type) {
		case pagerpkg.Pager:
			pager = value
		case func(string):
			pager = pagerpkg.PagerFunc(value)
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
	return pagerpkg.NewPagerContext(c, pager, styles, links)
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

// PrintExceptionOption configures [Console.PrintException].
type PrintExceptionOption func(*PrintExceptionOptions)

type PrintExceptionOptions struct {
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
	return func(options *PrintExceptionOptions) { options.err = err }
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
	return func(options *PrintExceptionOptions) {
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
	return func(options *PrintExceptionOptions) {
		options.stack = stack
		options.hasStack = stack != nil
	}
}

// WithPrintExceptionWidth sets the number of characters used to render
// tracebacks (Python default 100).
func WithPrintExceptionWidth(width int) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.width = width }
}

// WithPrintExceptionExtraLines sets the number of extra source lines
// (Python default 3).
func WithPrintExceptionExtraLines(extraLines int) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.extraLines = extraLines }
}

// WithPrintExceptionTheme sets the traceback theme name.
func WithPrintExceptionTheme(theme string) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.theme = theme }
}

// WithPrintExceptionWordWrap enables word wrapping of long traceback lines.
func WithPrintExceptionWordWrap(wordWrap bool) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.wordWrap = wordWrap }
}

// WithPrintExceptionShowLocals enables display of local variables.
func WithPrintExceptionShowLocals(showLocals bool) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.showLocals = showLocals }
}

// WithPrintExceptionSuppress excludes modules or paths from the traceback.
func WithPrintExceptionSuppress(suppress ...string) PrintExceptionOption {
	return func(options *PrintExceptionOptions) {
		options.suppress = append([]string(nil), suppress...)
	}
}

// WithPrintExceptionMaxFrames limits the number of frames displayed (0 for no
// limit; Python default 100).
func WithPrintExceptionMaxFrames(maxFrames int) PrintExceptionOption {
	return func(options *PrintExceptionOptions) { options.maxFrames = maxFrames }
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

// OutOption configures [Console.OutWith], the Go equivalent of the keyword
// arguments of Console.out.
type OutOption func(*OutOptions)

type OutOptions struct {
	sep       string
	end       string
	style     geometry.StyleType
	highlight *bool
}

// WithOutSep sets the separator between objects (Python's sep, default " ").
func WithOutSep(sep string) OutOption {
	return func(options *OutOptions) { options.sep = sep }
}

// WithOutEnd sets the string written at the end (Python's end, default "\n").
func WithOutEnd(end string) OutOption {
	return func(options *OutOptions) { options.end = end }
}

// WithOutStyle sets the style applied to the output (Python's style).
func WithOutStyle(style geometry.StyleType) OutOption {
	return func(options *OutOptions) { options.style = style }
}

// WithOutHighlight overrides highlighting for this call (Python's highlight).
func WithOutHighlight(highlight bool) OutOption {
	return func(options *OutOptions) { options.highlight = core.ConsoleBoolPtr(highlight) }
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
	options := OutOptions{sep: " ", end: "\n"}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	parts := make([]string, len(objects))
	for index, object := range objects {
		parts[index] = core.ToString(object)
	}
	rawOutput := strings.Join(parts, options.sep)
	printOpts := []core.PrintOption{
		core.WithPrintEmoji(false),
		core.WithPrintMarkup(false),
		core.WithPrintNoWrap(true),
		core.WithPrintOverflow(geometry.OverflowIgnore),
		core.WithPrintCrop(false),
		core.WithPrintEnd(options.end),
	}
	if options.style != nil {
		printOpts = append(printOpts, core.WithPrintStyle(options.style))
	}
	if options.highlight != nil {
		printOpts = append(printOpts, core.WithPrintHighlight(*options.highlight))
	}
	c.PrintWith([]any{rawOutput}, printOpts...)
}

// InputOption configures [Console.Input].
type InputOption func(*InputOptions)

type InputOptions struct {
	markup   bool
	emoji    bool
	password bool
	stream   io.Reader
}

// WithInputMarkup enables or disables markup in a string prompt (default true).
func WithInputMarkup(markup bool) InputOption {
	return func(options *InputOptions) { options.markup = markup }
}

// WithInputEmoji enables or disables emoji in a string prompt (default true).
func WithInputEmoji(emoji bool) InputOption {
	return func(options *InputOptions) { options.emoji = emoji }
}

// WithInputPassword hides the typed text (Python's password argument). In Go
// the input is read without terminal echo control.
func WithInputPassword(password bool) InputOption {
	return func(options *InputOptions) { options.password = password }
}

// WithInputStream reads input from stream rather than standard input (Python's
// stream argument).
func WithInputStream(stream io.Reader) InputOption {
	return func(options *InputOptions) { options.stream = stream }
}

// Input displays a prompt and waits for input from the user. It mirrors
// Console.input.
//
// As in Python, reading from a custom stream returns the line as read
// (including the trailing newline), while reading from standard input strips
// the trailing newline. At end of input on standard input an io.EOF error is
// returned (Python raises EOFError).
func (c *Console) Input(prompt geometry.RenderableType, opts ...InputOption) (string, error) {
	options := InputOptions{markup: true, emoji: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if core.Truthy(prompt) {
		c.PrintWith([]any{prompt}, core.WithPrintMarkup(options.markup), core.WithPrintEmoji(options.emoji), core.WithPrintEnd(""))
	}
	var reader = options.stream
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

// UpdateScreenOption configures [Console.UpdateScreen].
type UpdateScreenOption func(*UpdateScreenOptions)

type UpdateScreenOptions struct {
	region  *geometry.Region
	options *geometry.ConsoleOptions
}

// WithUpdateScreenRegion sets the region of the screen to update (Python's
// region argument).
func WithUpdateScreenRegion(region geometry.Region) UpdateScreenOption {
	return func(options *UpdateScreenOptions) {
		value := region
		options.region = &value
	}
}

// WithUpdateScreenOptions sets the options used to render the update (Python's
// options argument).
func WithUpdateScreenOptions(options geometry.ConsoleOptions) UpdateScreenOption {
	return func(target *UpdateScreenOptions) {
		value := options
		target.options = &value
	}
}

// UpdateScreen updates the screen at a given offset. It mirrors
// Console.update_screen and panics with a *[NoAltScreen] error when the
// alternate screen is not enabled.
func (c *Console) UpdateScreen(renderable geometry.RenderableType, opts ...UpdateScreenOption) {
	if !c.IsAltScreen() {
		panic(&core.NoAltScreen{Message: "Alt screen must be enabled to call update_screen"})
	}
	update := UpdateScreenOptions{}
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
func (c *Console) UpdateScreenLines(lines [][]core.Segment, x, y int) {
	if !c.IsAltScreen() {
		panic(&core.NoAltScreen{Message: "Alt screen must be enabled to call update_screen"})
	}
	update := ScreenUpdate{Lines: lines, X: x, Y: y}
	segments := c.Render(update, nil)
	c.appendBuffer(segments...)
	c.checkBuffer()
}

// consoleExportRecord panics when recording was not enabled, mirroring the
// assertion in Python's export methods.
func (c *Console) consoleExportRecord() {
	if !c.Record {
		panic(&core.ConsoleError{Message: "To export console contents set record=True in the constructor or instance"})
	}
}

// ExportTextOption configures [Console.ExportText] and [Console.SaveText].
type ExportTextOption func(*ExportTextOptions)

type ExportTextOptions struct {
	clear  bool
	styles bool
}

// WithExportTextClear clears the record buffer after exporting (default true).
func WithExportTextClear(shouldClear bool) ExportTextOption {
	return func(options *ExportTextOptions) { options.clear = shouldClear }
}

// WithExportTextStyles includes ANSI escape codes in the exported text
// (default false, which produces plain text).
func WithExportTextStyles(styles bool) ExportTextOption {
	return func(options *ExportTextOptions) { options.styles = styles }
}

// ExportText generates text from the recorded console contents. It mirrors
// Console.export_text and panics with a *[ConsoleError] when Record is false.
func (c *Console) ExportText(opts ...ExportTextOption) string {
	c.consoleExportRecord()
	options := ExportTextOptions{clear: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	c.mu.Lock()
	buffer := append([]core.Segment(nil), c.recordBuffer...)
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

	var builder strings.Builder
	if options.styles {
		for _, segment := range buffer {
			if segment.Style != nil && !segment.Style.IsNull() {
				builder.WriteString(segment.Style.Render(segment.Text, colorpkg.ColorSystemTruecolor, false))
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
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return fmt.Errorf("rich: failed to write text file %q: %w", path, err)
	}
	return nil
}

// ExportHTMLOption configures [Console.ExportHTML] and [Console.SaveHTML].
type ExportHTMLOption func(*ExportHTMLOptions)

type ExportHTMLOptions struct {
	theme        *colorpkg.TerminalTheme
	clear        bool
	codeFormat   string
	codeFormatOK bool
	inlineStyles bool
}

// WithExportHTMLTheme sets the terminal theme used to convert styles to CSS
// (Python's theme argument). A nil theme selects [DefaultTerminalTheme].
func WithExportHTMLTheme(theme *colorpkg.TerminalTheme) ExportHTMLOption {
	return func(options *ExportHTMLOptions) { options.theme = theme }
}

// WithExportHTMLClear clears the record buffer after exporting (default true).
func WithExportHTMLClear(shouldClear bool) ExportHTMLOption {
	return func(options *ExportHTMLOptions) { options.clear = shouldClear }
}

// WithExportHTMLCodeFormat sets the format string used to render the HTML
// (Python's code_format argument). The template receives the code,
// stylesheet, foreground and background fields.
func WithExportHTMLCodeFormat(codeFormat string) ExportHTMLOption {
	return func(options *ExportHTMLOptions) {
		options.codeFormat = codeFormat
		options.codeFormatOK = true
	}
}

// WithExportHTMLInlineStyles embeds styles in span elements instead of a style
// tag (Python's inline_styles argument, default false).
func WithExportHTMLInlineStyles(inlineStyles bool) ExportHTMLOption {
	return func(options *ExportHTMLOptions) { options.inlineStyles = inlineStyles }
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
	options := ExportHTMLOptions{clear: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	theme := options.theme
	if theme == nil {
		theme = colorpkg.DefaultTerminalTheme
	}
	codeFormat := exportformat.ConsoleHTMLFormat
	if options.codeFormatOK {
		codeFormat = options.codeFormat
	}

	c.mu.Lock()
	buffer := append([]core.Segment(nil), c.recordBuffer...)
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

	segments := core.FilterControl(core.Simplify(buffer))
	var code, stylesheet string
	if options.inlineStyles {
		code = exportHTMLInlineStyles(segments, theme)
	} else {
		code, stylesheet = exportHTMLClassStyles(segments, theme)
	}

	return exportformat.FormatExportTemplate(codeFormat, map[string]any{
		"code":       code,
		"stylesheet": stylesheet,
		"foreground": theme.ForegroundColor.Hex(),
		"background": theme.BackgroundColor.Hex(),
	})
}

// htmlStyle is a CSS class generated for an HTML export segment style.
type htmlStyle struct {
	rule   string
	number int
}

// exportHTMLInlineStyles renders segments with their CSS rules inlined in
// style attributes, mirroring Console.export_html(inline_styles=True).
func exportHTMLInlineStyles(segments []core.Segment, theme *colorpkg.TerminalTheme) string {
	var fragments strings.Builder
	for _, segment := range segments {
		text := pythonHTMLEscape(segment.Text)
		if segment.Style != nil && !segment.Style.IsNull() {
			rule := segment.Style.GetHTMLStyle(theme)
			if stylepkg.StyleLinkTruthy(segment.Style.Link) {
				text = `<a href="` + *segment.Style.Link + `">` + text + `</a>`
			}
			if rule != "" {
				text = `<span style="` + rule + `">` + text + `</span>`
			}
		}
		fragments.WriteString(text)
	}
	return fragments.String()
}

// exportHTMLClassStyles renders segments with CSS classes, returning the HTML
// and the stylesheet rules, mirroring Console.export_html.
func exportHTMLClassStyles(segments []core.Segment, theme *colorpkg.TerminalTheme) (string, string) {
	var fragments strings.Builder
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
			if stylepkg.StyleLinkTruthy(segment.Style.Link) {
				text = fmt.Sprintf(`<a class="r%d" href="%s">%s</a>`, styleNumber, *segment.Style.Link, text)
			} else {
				text = fmt.Sprintf(`<span class="r%d">%s</span>`, styleNumber, text)
			}
		}
		fragments.WriteString(text)
	}
	rules := make([]string, 0, len(styles))
	for _, style := range styles {
		if style.rule != "" {
			rules = append(rules, fmt.Sprintf(".r%d {%s}", style.number, style.rule))
		}
	}
	return fragments.String(), strings.Join(rules, "\n")
}

// SaveHTML generates HTML from the recorded console contents and writes it to
// path as UTF-8. It mirrors Console.save_html.
func (c *Console) SaveHTML(path string, opts ...ExportHTMLOption) error {
	html := c.ExportHTML(opts...)
	if err := os.WriteFile(path, []byte(html), 0o600); err != nil {
		return fmt.Errorf("rich: failed to write HTML file %q: %w", path, err)
	}
	return nil
}

// ExportSVGOption configures [Console.ExportSVG] and [Console.SaveSVG].
type ExportSVGOption func(*ExportSVGOptions)

type ExportSVGOptions struct {
	title           string
	theme           *colorpkg.TerminalTheme
	clear           bool
	codeFormat      string
	fontAspectRatio float64
	uniqueID        *string
}

// WithExportSVGTitle sets the title of the SVG (Python's title, default
// "Rich"). An empty title omits the title text.
func WithExportSVGTitle(title string) ExportSVGOption {
	return func(options *ExportSVGOptions) { options.title = title }
}

// WithExportSVGTheme sets the terminal theme used to style the SVG (Python's
// theme argument). A nil theme selects [SVGExportTheme].
func WithExportSVGTheme(theme *colorpkg.TerminalTheme) ExportSVGOption {
	return func(options *ExportSVGOptions) { options.theme = theme }
}

// WithExportSVGClear clears the record buffer after exporting (default true).
func WithExportSVGClear(shouldClear bool) ExportSVGOption {
	return func(options *ExportSVGOptions) { options.clear = shouldClear }
}

// WithExportSVGCodeFormat sets the SVG template (Python's code_format
// argument). It defaults to [ConsoleSVGFormat].
func WithExportSVGCodeFormat(codeFormat string) ExportSVGOption {
	return func(options *ExportSVGOptions) { options.codeFormat = codeFormat }
}

// WithExportSVGFontAspectRatio sets the width to height ratio of the font
// (Python's font_aspect_ratio argument, default 0.61).
func WithExportSVGFontAspectRatio(ratio float64) ExportSVGOption {
	return func(options *ExportSVGOptions) { options.fontAspectRatio = ratio }
}

// WithExportSVGUniqueID sets the prefix used for CSS styles and node ids
// (Python's unique_id argument). Without it an id is computed from the
// recorded content and the title.
func WithExportSVGUniqueID(uniqueID string) ExportSVGOption {
	return func(options *ExportSVGOptions) {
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
	for _, attr := range attrs {
		builder.WriteByte(' ')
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
	options := ExportSVGOptions{
		title:           "Rich",
		clear:           true,
		codeFormat:      exportformat.ConsoleSVGFormat,
		fontAspectRatio: 0.61,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	theme := options.theme
	if theme == nil {
		theme = colorpkg.SVGExportTheme
	}

	c.mu.Lock()
	segments := core.FilterControl(append([]core.Segment(nil), c.recordBuffer...))
	if options.clear {
		c.recordBuffer = c.recordBuffer[:0]
	}
	c.mu.Unlock()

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

	var uniqueID string
	if options.uniqueID != nil {
		uniqueID = *options.uniqueID
	} else {
		uniqueID = svgContentID(segments, options.title)
	}

	renderer := newSVGRenderer(theme, uniqueID, charWidth, charHeight, lineHeight)
	y := renderer.renderLines(core.SplitAndCropLines(segments, width))
	linesText := renderer.clipPaths(width, y)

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

	return exportformat.FormatExportTemplate(options.codeFormat, map[string]any{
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
		"styles":          renderer.stylesString(),
		"chrome":          chrome,
		"backgrounds":     strings.Join(renderer.textBackgrounds, ""),
		"matrix":          strings.Join(renderer.textGroup, ""),
		"lines":           linesText,
	})
}

// svgContentID derives the default SVG unique id from the recorded segments
// and title, mirroring the default unique_id computation of
// Console.export_svg.
func svgContentID(segments []core.Segment, title string) string {
	var content strings.Builder
	for _, segment := range segments {
		content.WriteString(segment.Repr())
	}
	content.WriteString(title)
	// Python encodes with "utf-8", "ignore".
	encoded := strings.ToValidUTF8(content.String(), "")
	checksum := adler32.Checksum([]byte(encoded))
	return "terminal-" + strconv.FormatUint(uint64(checksum), 10)
}

// svgClass is a CSS class generated for an SVG export style.
type svgClass struct {
	css    string
	number int
}

// svgStyleCacheEntry is a cached CSS rule for a segment style.
type svgStyleCacheEntry struct {
	style stylepkg.Style
	css   string
}

// svgStyleLookup computes and caches the CSS rules for segment styles.
type svgStyleLookup struct {
	theme   *colorpkg.TerminalTheme
	entries []svgStyleCacheEntry
}

// css returns the CSS rules for style, computing them on first use.
func (l *svgStyleLookup) css(style *stylepkg.Style) string {
	for _, entry := range l.entries {
		if entry.style.Equal(*style) {
			return entry.css
		}
	}
	theme := l.theme
	color := theme.ForegroundColor
	if style.Color != nil && !style.Color.IsDefault() {
		color = style.Color.GetTruecolor(theme)
	}
	bgcolor := theme.BackgroundColor
	if style.Bgcolor != nil && !style.Bgcolor.IsDefault() {
		bgcolor = style.Bgcolor.GetTruecolor(theme)
	}
	if stylepkg.StyleBoolTrue(style.Reverse) {
		color, bgcolor = bgcolor, color
	}
	if stylepkg.StyleBoolTrue(style.Dim) {
		color = colorpkg.BlendRGB(color, bgcolor, 0.4)
	}
	rules := []string{"fill: " + color.Hex()}
	if stylepkg.StyleBoolTrue(style.Bold) {
		rules = append(rules, "font-weight: bold")
	}
	if stylepkg.StyleBoolTrue(style.Italic) {
		rules = append(rules, "font-style: italic;")
	}
	if stylepkg.StyleBoolTrue(style.Underline) {
		rules = append(rules, "text-decoration: underline;")
	}
	if stylepkg.StyleBoolTrue(style.Strike) {
		rules = append(rules, "text-decoration: line-through;")
	}
	css := strings.Join(rules, ";")
	l.entries = append(l.entries, svgStyleCacheEntry{style: *style, css: css})
	return css
}

// svgRenderer collects the SVG elements generated for a console export.
type svgRenderer struct {
	theme           *colorpkg.TerminalTheme
	styles          svgStyleLookup
	charWidth       float64
	charHeight      float64
	lineHeight      float64
	uniqueID        string
	textBackgrounds []string
	textGroup       []string
	classes         []svgClass
	classNumbers    map[string]int
	styleNo         int
}

// newSVGRenderer creates an SVG renderer for the given theme and geometry.
func newSVGRenderer(theme *colorpkg.TerminalTheme, uniqueID string, charWidth, charHeight, lineHeight float64) *svgRenderer {
	return &svgRenderer{
		theme:        theme,
		styles:       svgStyleLookup{theme: theme},
		charWidth:    charWidth,
		charHeight:   charHeight,
		lineHeight:   lineHeight,
		uniqueID:     uniqueID,
		classNumbers: make(map[string]int),
		styleNo:      1,
	}
}

// renderLines renders the lines and returns the index of the last line (0 when
// there are no lines).
func (r *svgRenderer) renderLines(lines [][]core.Segment) int {
	y := 0
	for lineIndex, line := range lines {
		y = lineIndex
		r.renderLine(line, y)
	}
	return y
}

// renderLine renders a single line of segments at row y.
func (r *svgRenderer) renderLine(line []core.Segment, y int) {
	x := 0
	for _, segment := range line {
		style := segment.Style
		if style == nil {
			style = &stylepkg.Style{}
		}
		className := r.className(style)
		background, hasBackground := r.segmentBackground(style)
		textLength := cells.CellLen(segment.Text)
		if hasBackground {
			r.textBackgrounds = append(r.textBackgrounds, svgMakeTag(
				"rect", "",
				svgAttribute{"fill", background},
				svgAttribute{"x", float64(x) * r.charWidth},
				svgAttribute{"y", float64(y)*r.lineHeight + 1.5},
				svgAttribute{"width", r.charWidth * float64(textLength)},
				svgAttribute{"height", r.lineHeight + 0.25},
				svgAttribute{"shape_rendering", "crispEdges"},
			))
		}
		r.appendText(segment.Text, x, y, className)
		x += textLength
	}
}

// className returns the CSS class name for style, allocating one on first use.
func (r *svgRenderer) className(style *stylepkg.Style) string {
	rules := r.styles.css(style)
	classNumber, ok := r.classNumbers[rules]
	if !ok {
		classNumber = r.styleNo
		r.classNumbers[rules] = classNumber
		r.classes = append(r.classes, svgClass{css: rules, number: classNumber})
		r.styleNo++
	}
	return fmt.Sprintf("r%d", classNumber)
}

// segmentBackground returns the background color of style and whether the
// segment has a background.
func (r *svgRenderer) segmentBackground(style *stylepkg.Style) (string, bool) {
	theme := r.theme
	if stylepkg.StyleBoolTrue(style.Reverse) {
		if style.Color == nil {
			return theme.ForegroundColor.Hex(), true
		}
		return style.Color.GetTruecolor(theme).Hex(), true
	}
	bgcolor := style.Bgcolor
	hasBackground := bgcolor != nil && !bgcolor.IsDefault()
	if style.Bgcolor == nil {
		return theme.BackgroundColor.Hex(), hasBackground
	}
	return style.Bgcolor.GetTruecolor(theme).Hex(), hasBackground
}

// appendText adds the <text> element for a non-blank segment.
func (r *svgRenderer) appendText(text string, x, y int, className string) {
	runes := utf8.RuneCountInString(text)
	if text == strings.Repeat(" ", runes) {
		return
	}
	r.textGroup = append(r.textGroup, svgMakeTag(
		"text", escapeSVGText(text),
		svgAttribute{"_class", r.uniqueID + "-" + className},
		svgAttribute{"x", float64(x) * r.charWidth},
		svgAttribute{"y", float64(y)*r.lineHeight + r.charHeight},
		svgAttribute{"textLength", r.charWidth * float64(runes)},
		svgAttribute{"clip_path", fmt.Sprintf("url(#%s-line-%d)", r.uniqueID, y)},
	))
}

// clipPaths builds the <clipPath> elements for the exported lines.
func (r *svgRenderer) clipPaths(width, lineCount int) string {
	parts := make([]string, 0, lineCount)
	for lineNo := 0; lineNo < lineCount; lineNo++ {
		offset := float64(lineNo)*r.lineHeight + 1.5
		rect := svgMakeTag(
			"rect", "",
			svgAttribute{"x", 0},
			svgAttribute{"y", offset},
			svgAttribute{"width", r.charWidth * float64(width)},
			svgAttribute{"height", r.lineHeight + 0.25},
		)
		parts = append(parts, fmt.Sprintf("<clipPath id=\"%s-line-%d\">\n    %s\n            </clipPath>", r.uniqueID, lineNo, rect))
	}
	return strings.Join(parts, "\n")
}

// stylesString returns the CSS rules for all generated classes.
func (r *svgRenderer) stylesString() string {
	parts := make([]string, 0, len(r.classes))
	for _, class := range r.classes {
		parts = append(parts, fmt.Sprintf(".%s-r%d { %s }", r.uniqueID, class.number, class.css))
	}
	return strings.Join(parts, "\n")
}

// SaveSVG generates an SVG image from the recorded console contents and writes
// it to path as UTF-8. It mirrors Console.save_svg.
func (c *Console) SaveSVG(path string, opts ...ExportSVGOption) error {
	svg := c.ExportSVG(opts...)
	if err := os.WriteFile(path, []byte(svg), 0o600); err != nil {
		return fmt.Errorf("rich: failed to write SVG file %q: %w", path, err)
	}
	return nil
}

// LogOption configures [Console.LogWith], the Go equivalent of the keyword
// arguments of Console.log.
type LogOption func(*LogOptions)

type LogOptions struct {
	sep         string
	end         string
	style       geometry.StyleType
	justify     *geometry.JustifyMethod
	emoji       *bool
	markup      *bool
	highlight   *bool
	stackOffset int
}

// WithLogSep sets the separator between objects (Python's sep, default " ").
func WithLogSep(sep string) LogOption {
	return func(options *LogOptions) { options.sep = sep }
}

// WithLogEnd sets the string written at the end (Python's end, default "\n").
func WithLogEnd(end string) LogOption {
	return func(options *LogOptions) { options.end = end }
}

// WithLogStyle sets a style applied to the logged content (Python's style).
func WithLogStyle(style geometry.StyleType) LogOption {
	return func(options *LogOptions) { options.style = style }
}

// WithLogJustify sets the justify method (Python's justify).
func WithLogJustify(justify geometry.JustifyMethod) LogOption {
	return func(options *LogOptions) { options.justify = &justify }
}

// WithLogEmoji overrides the console emoji setting for this call.
func WithLogEmoji(emoji bool) LogOption {
	return func(options *LogOptions) { options.emoji = core.ConsoleBoolPtr(emoji) }
}

// WithLogMarkup overrides the console markup setting for this call.
func WithLogMarkup(markup bool) LogOption {
	return func(options *LogOptions) { options.markup = core.ConsoleBoolPtr(markup) }
}

// WithLogHighlight overrides the console highlight setting for this call.
func WithLogHighlight(highlight bool) LogOption {
	return func(options *LogOptions) { options.highlight = core.ConsoleBoolPtr(highlight) }
}

// WithLogStackOffset sets the stack offset used to find the caller (Python's
// _stack_offset argument, default 1).
func WithLogStackOffset(offset int) LogOption {
	return func(options *LogOptions) { options.stackOffset = offset }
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
	options := LogOptions{sep: " ", end: "\n", stackOffset: 1}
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

	collectOptions := core.PrintOptions{
		Sep:       options.sep,
		End:       options.end,
		Justify:   options.justify,
		Emoji:     options.emoji,
		Markup:    options.markup,
		Highlight: options.highlight,
	}
	renderables := c.collectRenderables(objects, collectOptions)
	if options.style != nil {
		for index, renderable := range renderables {
			renderables[index] = styled.NewStyled(renderable, options.style)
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
	rows := []geometry.RenderableType{row}
	for _, hook := range renderHooks {
		rows = hook.ProcessRenderables(rows)
	}

	renderOptions := c.Options()
	newSegments := make([]core.Segment, 0, len(rows))
	for _, renderable := range rows {
		newSegments = append(newSegments, c.Render(renderable, &renderOptions)...)
	}
	for _, line := range core.SplitAndCropLines(newSegments, c.Width(), core.WithSegmentPad(false)) {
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

// Strftime formats t using a Python-style strftime format string. It supports
// the commonly used directives with C locale names; %z and %Z produce an empty
// string like Python's naive datetime.now().
func Strftime(t time.Time, format string) string {
	state := newConsoleStrftimeState(t)
	var builder strings.Builder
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
		if text, ok := state.dateDirective(directive, noPad); ok {
			builder.WriteString(text)
			continue
		}
		if text, ok := state.timeDirective(directive, noPad); ok {
			builder.WriteString(text)
			continue
		}
		if text, ok := consoleStrftimeLiteral(directive); ok {
			builder.WriteString(text)
			continue
		}
		builder.WriteByte('%')
		builder.WriteByte(directive)
	}
	return builder.String()
}

// consoleWeekdayNames and consoleMonthNames are the C-locale names used by
// [Strftime].
var (
	consoleWeekdayNames = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	consoleMonthNames   = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
)

// consoleStrftimeState holds the precomputed fields of a time value used while
// formatting.
type consoleStrftimeState struct {
	t       time.Time
	hour12  int
	weekday int
	yearDay int
	isoYear int
	isoWeek int
	ampm    string
}

// newConsoleStrftimeState precomputes the derived fields of t.
func newConsoleStrftimeState(t time.Time) consoleStrftimeState {
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	isoYear, isoWeek := t.ISOWeek()
	ampm := "AM"
	if t.Hour() >= 12 {
		ampm = "PM"
	}
	return consoleStrftimeState{
		t:       t,
		hour12:  hour12,
		weekday: int(t.Weekday()), // Sunday = 0
		yearDay: t.YearDay(),
		isoYear: isoYear,
		isoWeek: isoWeek,
		ampm:    ampm,
	}
}

// consoleStrftimePad2 zero pads a non-negative integer to two digits.
func consoleStrftimePad2(value int) string {
	if value < 0 {
		value = -value
	}
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}

// consoleStrftimePad3 zero pads a non-negative integer to three digits.
func consoleStrftimePad3(value int) string {
	switch {
	case value < 10:
		return "00" + strconv.Itoa(value)
	case value < 100:
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}

// consoleStrftimeNumber formats value padded to two digits unless noPad.
func consoleStrftimeNumber(value int, noPad bool) string {
	if noPad {
		return strconv.Itoa(value)
	}
	return consoleStrftimePad2(value)
}

// dateDirective formats the date and calendar directives.
func (s *consoleStrftimeState) dateDirective(directive byte, noPad bool) (string, bool) {
	switch directive {
	case 'a':
		return consoleWeekdayNames[s.weekday][:3], true
	case 'A':
		return consoleWeekdayNames[s.weekday], true
	case 'w':
		return strconv.Itoa(s.weekday), true
	case 'u':
		isoWeekday := s.weekday
		if isoWeekday == 0 {
			isoWeekday = 7
		}
		return strconv.Itoa(isoWeekday), true
	case 'd':
		return consoleStrftimeNumber(s.t.Day(), noPad), true
	case 'e':
		if s.t.Day() < 10 {
			return " " + strconv.Itoa(s.t.Day()), true
		}
		return strconv.Itoa(s.t.Day()), true
	case 'b', 'h':
		return consoleMonthNames[int(s.t.Month())-1][:3], true
	case 'B':
		return consoleMonthNames[int(s.t.Month())-1], true
	case 'm':
		return consoleStrftimeNumber(int(s.t.Month()), noPad), true
	case 'y':
		return consoleStrftimePad2(s.t.Year() % 100), true
	case 'Y':
		return fmt.Sprintf("%04d", s.t.Year()), true
	case 'j':
		return consoleStrftimePad3(s.yearDay), true
	case 'U':
		return consoleStrftimePad2((s.yearDay + 7 - s.weekday) / 7), true
	case 'W':
		mondayWeekday := (s.weekday + 6) % 7
		return consoleStrftimePad2((s.yearDay + 7 - mondayWeekday) / 7), true
	case 'C':
		return consoleStrftimePad2(s.t.Year() / 100), true
	case 'D', 'x':
		return fmt.Sprintf("%02d/%02d/%02d", int(s.t.Month()), s.t.Day(), s.t.Year()%100), true
	case 'F':
		return fmt.Sprintf("%04d-%02d-%02d", s.t.Year(), int(s.t.Month()), s.t.Day()), true
	}
	return "", false
}

// timeDirective formats the time and combined date/time directives.
func (s *consoleStrftimeState) timeDirective(directive byte, noPad bool) (string, bool) {
	switch directive {
	case 'H':
		return consoleStrftimeNumber(s.t.Hour(), noPad), true
	case 'I':
		return consoleStrftimeNumber(s.hour12, noPad), true
	case 'p':
		return s.ampm, true
	case 'M':
		return consoleStrftimeNumber(s.t.Minute(), noPad), true
	case 'S':
		return consoleStrftimeNumber(s.t.Second(), noPad), true
	case 'f':
		return fmt.Sprintf("%06d", s.t.Nanosecond()/1000), true
	case 'X':
		return fmt.Sprintf("%02d:%02d:%02d", s.t.Hour(), s.t.Minute(), s.t.Second()), true
	case 'R':
		return fmt.Sprintf("%02d:%02d", s.t.Hour(), s.t.Minute()), true
	case 'T':
		return fmt.Sprintf("%02d:%02d:%02d", s.t.Hour(), s.t.Minute(), s.t.Second()), true
	case 'r':
		return fmt.Sprintf("%02d:%02d:%02d %s", s.hour12, s.t.Minute(), s.t.Second(), s.ampm), true
	case 'c':
		return fmt.Sprintf("%s %s %2d %s %04d",
			consoleWeekdayNames[s.weekday][:3], consoleMonthNames[int(s.t.Month())-1][:3], s.t.Day(),
			fmt.Sprintf("%02d:%02d:%02d", s.t.Hour(), s.t.Minute(), s.t.Second()), s.t.Year()), true
	case 'G':
		return fmt.Sprintf("%04d", s.isoYear), true
	case 'g':
		return consoleStrftimePad2(s.isoYear % 100), true
	case 'V':
		return consoleStrftimePad2(s.isoWeek), true
	case 's':
		return strconv.FormatInt(s.t.Unix(), 10), true
	}
	return "", false
}

// consoleStrftimeLiteral formats the single character literal directives.
func consoleStrftimeLiteral(directive byte) (string, bool) {
	switch directive {
	case '%':
		return "%", true
	case 'n':
		return "\n", true
	case 't':
		return "\t", true
	case 'z', 'Z':
		// Python's default datetime.now() is naive, so %z and %Z are empty.
		return "", true
	}
	return "", false
}

// ConsoleRuleOption configures [Console.RuleWith]. It is an alias for
// [RuleOption], the options accepted by [NewRule].
type ConsoleRuleOption = rulepkg.RuleOption //nolint:revive // established public API alias

// WithConsoleRuleCharacters sets the character(s) used to draw the rule
// (default "─").
func WithConsoleRuleCharacters(characters string) ConsoleRuleOption {
	return rulepkg.WithRuleCharacters(characters)
}

// WithConsoleRuleStyle sets the style of the rule line (default "rule.line").
func WithConsoleRuleStyle(style geometry.StyleType) ConsoleRuleOption {
	return rulepkg.WithRuleStyle(style)
}

// WithConsoleRuleEnd sets the character written at the end of the rule
// (default "\n").
func WithConsoleRuleEnd(end string) ConsoleRuleOption {
	return rulepkg.WithRuleEnd(end)
}

// WithConsoleRuleAlign sets how the title is aligned: "left", "center" or
// "right" (default "center").
func WithConsoleRuleAlign(align geometry.AlignMethod) ConsoleRuleOption {
	return rulepkg.WithRuleAlign(align)
}

// Rule draws a horizontal line with an optional centered title. It mirrors
// Console.rule with its default arguments.
func (c *Console) Rule(title ...geometry.RenderableType) {
	var value geometry.RenderableType
	if len(title) > 0 {
		value = title[0]
	}
	c.RuleWith(value)
}

// RuleWith draws a horizontal line with the keyword arguments of
// Console.rule. The rule is rendered with the [Rule] renderable.
func (c *Console) RuleWith(title geometry.RenderableType, opts ...ConsoleRuleOption) {
	c.Print(rulepkg.NewRule(title, opts...))
}

// Inspect inspects an object and prints the result on this console. It is the
// console-bound counterpart of the package level [Inspect] function.
func (c *Console) Inspect(obj any, opts ...inspect.InspectOption) {
	all := make([]inspect.InspectOption, 0, len(opts)+1)
	all = append(all, opts...)
	all = append(all, inspect.WithInspectConsole(c))
	inspect.Inspect(obj, all...)
}

// ConsolePrintJSONOption configures [Console.PrintJSON], the Go equivalent of
// the keyword arguments of Console.print_json.
type ConsolePrintJSONOption func(*ConsolePrintJSONOptions) //nolint:revive // established public API name

type ConsolePrintJSONOptions struct { //nolint:revive // established public API name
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
	return func(options *ConsolePrintJSONOptions) {
		options.data = data
		options.hasData = true
	}
}

// WithPrintJSONIndent sets the indentation (Python's indent argument, default
// 2): nil produces compact output, an int is the number of spaces and a string
// is used as the indent unit.
func WithPrintJSONIndent(indent any) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.indent = indent }
}

// WithPrintJSONHighlight enables or disables JSON syntax highlighting
// (default true).
func WithPrintJSONHighlight(highlight bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.highlight = highlight }
}

// WithPrintJSONSkipKeys skips object keys that are not basic types (Python's
// skip_keys argument).
func WithPrintJSONSkipKeys(skipKeys bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.skipKeys = skipKeys }
}

// WithPrintJSONEnsureASCII escapes all non-ASCII characters (Python's
// ensure_ascii argument, default false).
func WithPrintJSONEnsureASCII(ensureASCII bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.ensureASCII = ensureASCII }
}

// WithPrintJSONCheckCircular enables circular reference checking (Python's
// check_circular argument, default true).
func WithPrintJSONCheckCircular(checkCircular bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.checkCircular = checkCircular }
}

// WithPrintJSONAllowNaN allows NaN and Infinity values (Python's allow_nan
// argument, default true).
func WithPrintJSONAllowNaN(allowNaN bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.allowNaN = allowNaN }
}

// WithPrintJSONDefault sets a function which converts values that cannot be
// encoded as JSON (Python's default argument).
func WithPrintJSONDefault(defaultFn func(any) any) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.defaultFn = defaultFn }
}

// WithPrintJSONSortKeys sorts object keys (Python's sort_keys argument, default
// false; Go maps are always sorted because Go map iteration order is
// unspecified).
func WithPrintJSONSortKeys(sortKeys bool) ConsolePrintJSONOption {
	return func(options *ConsolePrintJSONOptions) { options.sortKeys = sortKeys }
}

// PrintJSON pretty prints JSON. It mirrors Console.print_json: when json is a
// string it is parsed and re-encoded; when json is nil the data given with
// [WithPrintJSONData] is encoded. Any other type for json panics with a
// TypeError-like error, matching Python.
func (c *Console) PrintJSON(jsonValue any, opts ...ConsolePrintJSONOption) {
	options := ConsolePrintJSONOptions{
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
	jsonOptions := []json.JSONOption{
		json.WithJSONIndent(options.indent),
		json.WithJSONHighlight(options.highlight),
		json.WithJSONSkipKeys(options.skipKeys),
		json.WithJSONEnsureASCII(options.ensureASCII),
		json.WithJSONCheckCircular(options.checkCircular),
		json.WithJSONAllowNaN(options.allowNaN),
		json.WithJSONDefault(options.defaultFn),
		json.WithJSONSortKeys(options.sortKeys),
	}
	var jsonRenderable *json.JSON
	if jsonValue == nil {
		jsonRenderable = json.NewJSONFromData(options.data, jsonOptions...)
	} else {
		text, ok := jsonValue.(string)
		if !ok {
			panic(&core.ConsoleError{Message: fmt.Sprintf("json must be str. Did you mean print_json(data=%v) ?", jsonValue)})
		}
		jsonRenderable = json.NewJSON(text, jsonOptions...)
	}
	c.PrintWith([]any{jsonRenderable}, core.WithPrintSoftWrap(true))
}

// Compile-time checks.
var (
	_ core.Renderable = consoleNewLine{}
	_ core.Renderable = NewLine{}
	_ core.Renderable = (*NewLine)(nil)
	_ core.Renderable = ScreenUpdate{}
	_ core.Renderable = (*ScreenUpdate)(nil)
	_ core.Renderable = (*core.Group)(nil)
	_ core.Measurable = (*core.Group)(nil)
	_ core.Renderable = (*Status)(nil)
	_ core.Measurable = (*Status)(nil)
)
