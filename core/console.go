package core

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"time"

	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// consoleProcessStart is the reference point used by the default [Console.GetTime]
// implementation, which mirrors Python's time.monotonic.
var ConsoleProcessStart = time.Now()

// consoleBoolPtr returns a pointer to a copy of value.
func ConsoleBoolPtr(value bool) *bool {
	return &value
}

// consoleIntPtr returns a pointer to a copy of value.
func ConsoleIntPtr(value int) *int {
	return &value
}

// consoleIsConsoleFile reports whether w is an *os.File attached to a
// character device (a console or terminal).
func ConsoleIsConsoleFile(w io.Writer) bool {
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

// RenderStrOption configures [Console.RenderStr].
type RenderStrOption func(*RenderStrOptions)

// renderStrOptions carries the arguments of Console.render_str. The boolean
// and pointer fields are tri-state: nil means "use the console default".
type RenderStrOptions struct {
	Style       geometry.StyleType
	Justify     *geometry.JustifyMethod
	Overflow    *geometry.OverflowMethod
	Emoji       *bool
	Markup      *bool
	Highlight   *bool
	Highlighter Highlighter
}

// WithRenderStrStyle sets the base style of the rendered text.
func WithRenderStrStyle(style geometry.StyleType) RenderStrOption {
	return func(options *RenderStrOptions) {
		options.Style = style
	}
}

// WithRenderStrJustify sets the justify method of the rendered text.
func WithRenderStrJustify(justify geometry.JustifyMethod) RenderStrOption {
	return func(options *RenderStrOptions) {
		value := justify
		options.Justify = &value
	}
}

// WithRenderStrOverflow sets the overflow method of the rendered text.
func WithRenderStrOverflow(overflow geometry.OverflowMethod) RenderStrOption {
	return func(options *RenderStrOptions) {
		value := overflow
		options.Overflow = &value
	}
}

// WithRenderStrEmoji overrides the console emoji setting for this call.
func WithRenderStrEmoji(emoji bool) RenderStrOption {
	return func(options *RenderStrOptions) {
		options.Emoji = ConsoleBoolPtr(emoji)
	}
}

// WithRenderStrMarkup overrides the console markup setting for this call.
func WithRenderStrMarkup(markup bool) RenderStrOption {
	return func(options *RenderStrOptions) {
		options.Markup = ConsoleBoolPtr(markup)
	}
}

// WithRenderStrHighlight overrides the console highlight setting for this
// call.
func WithRenderStrHighlight(highlight bool) RenderStrOption {
	return func(options *RenderStrOptions) {
		options.Highlight = ConsoleBoolPtr(highlight)
	}
}

// WithRenderStrHighlighter overrides the console highlighter for this call.
func WithRenderStrHighlighter(highlighter Highlighter) RenderStrOption {
	return func(options *RenderStrOptions) {
		options.Highlighter = highlighter
	}
}

// RenderLinesOption configures the optional keyword arguments of
// [Console.RenderLines].
type RenderLinesOption func(*RenderLinesOptions)

// renderLinesOptions carries the arguments of Console.render_lines.
type RenderLinesOptions struct {
	Style    geometry.StyleType
	Pad      bool
	NewLines bool
}

// WithRenderLinesStyle sets the style applied to the rendered segments and to
// padding (Python's style argument). It accepts a [Style], a *Style, a style
// name or definition string, or nil.
func WithRenderLinesStyle(style geometry.StyleType) RenderLinesOption {
	return func(options *RenderLinesOptions) {
		options.Style = style
	}
}

// WithRenderLinesPad enables or disables padding of lines shorter than the
// render width (Python's pad argument). Padding is enabled by default.
func WithRenderLinesPad(pad bool) RenderLinesOption {
	return func(options *RenderLinesOptions) {
		options.Pad = pad
	}
}

// WithRenderLinesNewLines controls whether newline characters are included
// at the end of lines (Python's new_lines argument). They are excluded by
// default.
func WithRenderLinesNewLines(newLines bool) RenderLinesOption {
	return func(options *RenderLinesOptions) {
		options.NewLines = newLines
	}
}

// printOptions carries the keyword arguments of Console.print.
type PrintOptions struct {
	Sep          string
	End          string
	Style        geometry.StyleType
	Justify      *geometry.JustifyMethod
	Overflow     *geometry.OverflowMethod
	NoWrap       *bool
	Emoji        *bool
	Markup       *bool
	Highlight    *bool
	Width        *int
	Height       *int
	Crop         bool
	SoftWrap     *bool
	NewLineStart bool
}

// PrintOption configures [Console.PrintWith], the Go equivalent of the
// keyword arguments of Python's Console.print.
type PrintOption func(*PrintOptions)

// defaultPrintOptions mirrors the Python defaults: sep=" ", end="\n",
// crop=true.
func DefaultPrintOptions() PrintOptions {
	return PrintOptions{Sep: " ", End: "\n", Crop: true}
}

// WithPrintSep sets the string written between objects (Python's sep).
func WithPrintSep(sep string) PrintOption {
	return func(options *PrintOptions) {
		options.Sep = sep
	}
}

// WithPrintEnd sets the string written at the end of the output (Python's
// end). It defaults to "\n".
func WithPrintEnd(end string) PrintOption {
	return func(options *PrintOptions) {
		options.End = end
	}
}

// WithPrintStyle sets a style applied to the output (Python's style).
func WithPrintStyle(style geometry.StyleType) PrintOption {
	return func(options *PrintOptions) {
		options.Style = style
	}
}

// WithPrintJustify sets the justify method (Python's justify).
func WithPrintJustify(justify geometry.JustifyMethod) PrintOption {
	return func(options *PrintOptions) {
		options.Justify = &justify
	}
}

// WithPrintOverflow sets the overflow method (Python's overflow).
func WithPrintOverflow(overflow geometry.OverflowMethod) PrintOption {
	return func(options *PrintOptions) {
		options.Overflow = &overflow
	}
}

// WithPrintNoWrap enables or disables word wrapping (Python's no_wrap).
func WithPrintNoWrap(noWrap bool) PrintOption {
	return func(options *PrintOptions) {
		options.NoWrap = ConsoleBoolPtr(noWrap)
	}
}

// WithPrintEmoji overrides the console emoji setting for this call.
func WithPrintEmoji(emoji bool) PrintOption {
	return func(options *PrintOptions) {
		options.Emoji = ConsoleBoolPtr(emoji)
	}
}

// WithPrintMarkup overrides the console markup setting for this call.
func WithPrintMarkup(markup bool) PrintOption {
	return func(options *PrintOptions) {
		options.Markup = ConsoleBoolPtr(markup)
	}
}

// WithPrintHighlight overrides the console highlight setting for this call.
func WithPrintHighlight(highlight bool) PrintOption {
	return func(options *PrintOptions) {
		options.Highlight = ConsoleBoolPtr(highlight)
	}
}

// WithPrintWidth sets the output width (Python's width). It is clamped to the
// console width.
func WithPrintWidth(width int) PrintOption {
	return func(options *PrintOptions) {
		options.Width = ConsoleIntPtr(width)
	}
}

// WithPrintHeight sets the output height (Python's height).
func WithPrintHeight(height int) PrintOption {
	return func(options *PrintOptions) {
		options.Height = ConsoleIntPtr(height)
	}
}

// WithPrintCrop enables or disables cropping output to the console width
// (Python's crop). Cropping is enabled by default.
func WithPrintCrop(crop bool) PrintOption {
	return func(options *PrintOptions) {
		options.Crop = crop
	}
}

// WithPrintSoftWrap enables or disables soft wrap mode for this call
// (Python's soft_wrap). Soft wrap disables word wrapping and cropping.
func WithPrintSoftWrap(softWrap bool) PrintOption {
	return func(options *PrintOptions) {
		options.SoftWrap = ConsoleBoolPtr(softWrap)
	}
}

// WithPrintNewLineStart inserts a new line at the start when the output
// contains more than one line (Python's new_line_start).
func WithPrintNewLineStart(newLineStart bool) PrintOption {
	return func(options *PrintOptions) {
		options.NewLineStart = newLineStart
	}
}

// consoleString converts a value to a string the way Python's str() would for
// the common Go value types: nil becomes "None", bool becomes "True"/"False"
// and floats keep a decimal point.
func ToString(value any) string {
	switch typed := value.(type) {
	case nil:
		return pyNone
	case string:
		return typed
	case bool:
		if typed {
			return "True"
		}
		return "False"
	case float64:
		return stylepkg.StylePyFloatRepr(typed)
	case float32:
		return stylepkg.StylePyFloatRepr(float64(typed))
	case error:
		if consoleIsNilInterfaceValue(typed) {
			return pyNone
		}
		return typed.Error()
	case fmt.Stringer:
		if consoleIsNilInterfaceValue(typed) {
			return pyNone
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
		return stylepkg.StylePyFloatRepr(valueOf.Float())
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if valueOf.IsNil() {
			return pyNone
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

// Group takes a group of renderables and returns a renderable that renders
// them in sequence. It mirrors rich.console.Group.
type Group struct {
	// Renderables are the renderables in the group.
	Renderables []geometry.RenderableType
	// Fit fits the dimension of the group to its contents when true, or fills
	// the available space when false. It defaults to true.
	Fit bool
}

// NewGroup creates a Group with Fit set to true, mirroring
// rich.console.Group(*renderables).
func NewGroup(renderables ...geometry.RenderableType) *Group {
	return &Group{Renderables: append([]geometry.RenderableType{}, renderables...), Fit: true}
}

// NewGroupWithFit creates a Group with an explicit fit setting.
func NewGroupWithFit(fit bool, renderables ...geometry.RenderableType) *Group {
	return &Group{Renderables: append([]geometry.RenderableType{}, renderables...), Fit: fit}
}

// Render implements [Renderable], mirroring Group.__rich_console__.
func (g *Group) Render(console Console, options geometry.ConsoleOptions) []Segment {
	segments := make([]Segment, 0, len(g.Renderables))
	for _, renderable := range g.Renderables {
		segments = append(segments, console.Render(renderable, &options)...)
	}
	return segments
}

// Measure implements [Measurable], mirroring Group.__rich_measure__.
func (g *Group) Measure(console Console, options geometry.ConsoleOptions) Measurement {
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
	ProcessRenderables(renderables []geometry.RenderableType) []geometry.RenderableType
}

// RenderHookFunc adapts a function to the [RenderHook] interface.
type RenderHookFunc func(renderables []geometry.RenderableType) []geometry.RenderableType

// ProcessRenderables calls f(renderables).
func (f RenderHookFunc) ProcessRenderables(renderables []geometry.RenderableType) []geometry.RenderableType {
	if f == nil {
		return renderables
	}
	return f(renderables)
}

// consoleTruthy reports whether a prompt value is truthy in the Python sense.
func Truthy(value any) bool {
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

// consoleIsASCII reports whether every rune in text is ASCII.
func ConsoleIsASCII(text string) bool {
	for _, character := range text {
		if character > 127 {
			return false
		}
	}
	return true
}
