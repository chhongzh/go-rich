package core

import (
	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/style"
)

// Console is the interface through which renderables, measurers and helpers in
// subpackages interact with a console. It is implemented by *console.Console;
// keeping it here lets renderable packages depend on core without importing the
// console package (which imports them).
type Console interface {
	// Options returns the console options for the current size and settings.
	Options() geometry.ConsoleOptions
	// Size returns the console dimensions.
	Size() geometry.Size
	// Width returns the console width in cells.
	Width() int
	// Height returns the console height in rows.
	Height() int
	// GetTabSize returns the number of spaces used for tab characters.
	GetTabSize() int
	// GetTimeNow returns the console clock in seconds (0 when unset).
	GetTimeNow() float64
	// IsTerminal reports whether the output file is a terminal.
	IsTerminal() bool
	// IsDumbTerminal reports whether the terminal is a dumb terminal.
	IsDumbTerminal() bool
	// IsInteractive reports whether the console is interactive.
	IsInteractive() bool
	// IsJupyter reports whether the console targets a Jupyter notebook.
	IsJupyter() bool
	// LegacyWindows reports whether legacy Windows console mode is enabled.
	LegacyWindows() bool
	// Encoding returns the output encoding name.
	Encoding() string
	// ColorSystem returns the resolved color system.
	ColorSystem() color.ColorSystem
	// SafeBoxEnabled reports whether legacy-safe box characters are used.
	SafeBoxEnabled() bool
	// GetStyle resolves a style name, definition or Style value.
	GetStyle(styleType geometry.StyleType, defaults ...style.Style) style.Style
	// ResolveOptionalStyle resolves an optional style value to a *Style (nil
	// for nil or null styles).
	ResolveOptionalStyle(styleType geometry.StyleType) *style.Style
	// Render renders a renderable to segments.
	Render(renderable geometry.RenderableType, options *geometry.ConsoleOptions) []Segment
	// RenderLines renders a renderable to lines of segments.
	RenderLines(renderable geometry.RenderableType, options *geometry.ConsoleOptions, opts ...RenderLinesOption) [][]Segment
	// RenderStr converts a string to a Text with markup, emoji and highlighting.
	RenderStr(text string, opts ...RenderStrOption) *Text
	// Measure measures a renderable.
	Measure(renderable geometry.RenderableType, options *geometry.ConsoleOptions) Measurement
	// MeasureText measures a string the way Measurement.Get does.
	MeasureText(text string, options geometry.ConsoleOptions) Measurement
	// RenderBuffer converts segments to a string using the console settings.
	RenderBuffer(segments []Segment) string
	// Print prints objects to the console.
	Print(objects ...any)
	// PrintWith prints objects with print options.
	PrintWith(objects []any, opts ...PrintOption)
	// Line writes newline characters.
	Line(count ...int)
	// Control writes control codes.
	Control(controls ...*Control)
	// SetLive pushes a live display on to the console live stack.
	SetLive(live any) bool
	// ClearLive pops the top-most live display.
	ClearLive()
	// IsAltScreen reports whether alternate screen mode is active.
	IsAltScreen() bool
	// SetAltScreen enables or disables alternate screen mode.
	SetAltScreen(enable ...bool) bool
	// ShowCursor shows or hides the cursor.
	ShowCursor(show ...bool) bool
	// PushRenderHook pushes a render hook.
	PushRenderHook(hook RenderHook)
	// PopRenderHook pops the top-most render hook.
	PopRenderHook() RenderHook
	// UpdateScreenLines updates lines on screen (Jupyter and live displays).
	UpdateScreenLines(lines [][]Segment, x, y int)
	// LiveStack returns a copy of the live display stack.
	LiveStack() []any
	// BeginBuffer enters a buffered output context.
	BeginBuffer()
	// EndBuffer leaves a buffered output context.
	EndBuffer()
	// TakeBuffer removes and returns the current output buffer.
	TakeBuffer() []Segment
	// ClearBuffer discards the current output buffer.
	ClearBuffer()
}
