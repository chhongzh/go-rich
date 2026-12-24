package traceback

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/columns"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/constrain"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/fields"
	"github.com/chhongzh/go-rich/geometry"
	panelpkg "github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/scope"
	stylepkg "github.com/chhongzh/go-rich/style"
	syntaxpkg "github.com/chhongzh/go-rich/syntax"
)

// LocalsMaxLength is the default maximum length of containers in locals
// before abbreviating. It mirrors traceback.LOCALS_MAX_LENGTH.
const LocalsMaxLength = 10

// LocalsMaxString is the default maximum length of strings in locals before
// truncating. It mirrors traceback.LOCALS_MAX_STRING.
const LocalsMaxString = 80

// tracebackNone is the display name of Python's None.
const tracebackNone = "None"

// tracebackNumberFloatToken is the Pygments token type of float literals.
//
//nolint:gosec // G101 false positive: a Pygments token type name, not a credential.
const tracebackNumberFloatToken = "Token.Literal.Number.Float"

// InstructionRange is the source range of the last executed instruction of a
// frame (Python 3.11's last_instruction).
type InstructionRange struct {
	// Start is the start of the range.
	Start syntaxpkg.SyntaxPosition
	// End is the end of the range.
	End syntaxpkg.SyntaxPosition
}

// Frame is a single frame in a traceback stack. It mirrors traceback.Frame.
type Frame struct {
	// Filename is the source file name.
	Filename string
	// Lineno is the 1-based line number.
	Lineno int
	// Name is the function name.
	Name string
	// Line is reserved for compatibility with Python's Frame.line.
	Line string
	// Locals holds the local variables of the frame, or nil when they are
	// not available. In Python these are pretty.Node trees; the Go port keeps
	// the raw values and pretty-prints them when rendering.
	Locals map[string]any
	// LastInstruction is the range of the last executed instruction, used to
	// underline the failing expression.
	LastInstruction *InstructionRange
}

// WithLocals returns a copy of the frame whose Locals are the fields of value
// converted by [FieldsOf]. It lets callers describe frame locals with a typed
// struct instead of a map literal:
//
//	frame = frame.WithLocals(divideLocals{Number: n, Divisor: d})
func (f Frame) WithLocals[T any](locals T) Frame {
	f.Locals = fields.FieldsOf(locals)
	return f
}

// TracebackSyntaxError describes a syntax error in a traceback. It mirrors
// the private traceback._SyntaxError dataclass.
//
//nolint:revive // Exported name is part of the public API.
type TracebackSyntaxError struct {
	// Offset is the 1-based column offset of the error.
	Offset int
	// Filename is the source file name.
	Filename string
	// Line is the offending source line.
	Line string
	// Lineno is the 1-based line number.
	Lineno int
	// Msg is the error message.
	Msg string
	// Notes holds additional notes attached to the exception.
	Notes []string
}

// TracebackStack is one exception in a traceback chain. It mirrors traceback.Stack.
//
//nolint:revive // Exported name is part of the public API.
type TracebackStack struct {
	// ExcType is the exception type name.
	ExcType string
	// ExcValue is the string value of the exception.
	ExcValue string
	// SyntaxError is set for syntax errors.
	SyntaxError *TracebackSyntaxError
	// IsCause is true when this stack is the explicit cause of the next one.
	IsCause bool
	// Frames are the frames of the stack, most recent call last.
	Frames []Frame
	// Notes are the exception notes.
	Notes []string
	// IsGroup is true for an exception group.
	IsGroup bool
	// Exceptions holds the traces of the sub-exceptions of a group.
	Exceptions []*Trace
}

// Trace is a chain of stacks. It mirrors traceback.Trace.
type Trace struct {
	// Stacks are the stacks, with the final exception first and its causes
	// following.
	Stacks []*TracebackStack
}

// TracebackTheme maps token names to styles and provides a background style.
// It is the Go counterpart of rich.syntax.SyntaxTheme used by Traceback.
//
//nolint:revive // Exported name is part of the public API.
type TracebackTheme struct {
	// Name is the theme name: "ansi_dark" or "ansi_light".
	Name string
	// Styles maps token names ("Token.Keyword", ...) to styles.
	Styles map[string]stylepkg.Style
}

// tracebackTokenStyle builds a token style map from a compact definition.
func tracebackTokenStyle(definitions map[string]stylepkg.Style) map[string]stylepkg.Style {
	return definitions
}

// ANSI color names used by the traceback syntax themes.
const (
	tracebackColorBrightBlack   = "bright_black"
	tracebackColorWhite         = "white"
	tracebackColorBrightCyan    = "bright_cyan"
	tracebackColorCyan          = "cyan"
	tracebackColorBrightBlue    = "bright_blue"
	tracebackColorBlue          = "blue"
	tracebackColorBrightMagenta = "bright_magenta"
	tracebackColorMagenta       = "magenta"
	tracebackColorBrightGreen   = "bright_green"
	tracebackColorGreen         = "green"
	tracebackColorBrightRed     = "bright_red"
	tracebackColorRed           = "red"
	tracebackColorYellow        = "yellow"
)

// tracebackTokenSpec describes one token style in the ANSI syntax themes. The
// dark and light themes differ only in their color names.
type tracebackTokenSpec struct {
	token     string
	dark      string
	light     string
	dim       bool
	underline bool
	bold      bool
}

// tracebackAnsiTokenSpecs lists the token styles shared by the ANSI themes.
//
//nolint:gosec // G101 false positive: Pygments token type names, not credentials.
var tracebackAnsiTokenSpecs = []tracebackTokenSpec{
	{token: "Token"},
	{token: "Token.Text.Whitespace", dark: tracebackColorBrightBlack, light: tracebackColorWhite},
	{token: "Token.Comment", dim: true},
	{token: "Token.Comment.Preproc", dark: tracebackColorBrightCyan, light: tracebackColorCyan},
	{token: "Token.Keyword", dark: tracebackColorBrightBlue, light: tracebackColorBlue},
	{token: "Token.Keyword.Type", dark: tracebackColorBrightCyan, light: tracebackColorCyan},
	{token: "Token.Operator.Word", dark: tracebackColorBrightMagenta, light: tracebackColorMagenta},
	{token: "Token.Name.Builtin", dark: tracebackColorBrightCyan, light: tracebackColorCyan},
	{token: "Token.Name.Function", dark: tracebackColorBrightGreen, light: tracebackColorGreen},
	{token: "Token.Name.Namespace", dark: tracebackColorBrightCyan, light: tracebackColorCyan, underline: true},
	{token: "Token.Name.Class", dark: tracebackColorBrightGreen, light: tracebackColorGreen, underline: true},
	{token: "Token.Name.Exception", dark: tracebackColorBrightCyan, light: tracebackColorCyan},
	{token: "Token.Name.Decorator", dark: tracebackColorBrightMagenta, light: tracebackColorMagenta, bold: true},
	{token: "Token.Name.Variable", dark: tracebackColorBrightRed, light: tracebackColorRed},
	{token: "Token.Name.Constant", dark: tracebackColorBrightRed, light: tracebackColorRed},
	{token: "Token.Name.Attribute", dark: tracebackColorBrightCyan, light: tracebackColorCyan},
	{token: "Token.Name.Tag", dark: tracebackColorBrightBlue, light: tracebackColorBrightBlue},
	{token: "Token.Literal.String", dark: tracebackColorYellow, light: tracebackColorYellow},
	{token: "Token.Literal.Number", dark: tracebackColorBrightBlue, light: tracebackColorBlue},
	{token: "Token.Generic.Deleted", dark: tracebackColorBrightRed, light: tracebackColorRed},
	{token: "Token.Generic.Inserted", dark: tracebackColorBrightGreen, light: tracebackColorGreen},
	{token: "Token.Generic.Heading", bold: true},
	{token: "Token.Generic.Subheading", dark: tracebackColorBrightMagenta, light: tracebackColorMagenta, bold: true},
	{token: "Token.Generic.Prompt", bold: true},
	{token: "Token.Generic.Error", dark: tracebackColorBrightRed, light: tracebackColorRed},
	{token: "Token.Error", dark: tracebackColorRed, light: tracebackColorRed, underline: true},
}

// tracebackAnsiStyles builds the token styles of the dark or light ANSI theme.
func tracebackAnsiStyles(light bool) map[string]stylepkg.Style {
	styles := make(map[string]stylepkg.Style, len(tracebackAnsiTokenSpecs))
	for _, spec := range tracebackAnsiTokenSpecs {
		colorName := spec.dark
		if light {
			colorName = spec.light
		}
		opts := make([]stylepkg.StyleOption, 0, 4)
		if colorName != "" {
			opts = append(opts, stylepkg.WithColor(colorName))
		}
		if spec.dim {
			opts = append(opts, stylepkg.WithDim(true))
		}
		if spec.underline {
			opts = append(opts, stylepkg.WithUnderline(true))
		}
		if spec.bold {
			opts = append(opts, stylepkg.WithBold(true))
		}
		styles[spec.token] = stylepkg.NewStyle(opts...)
	}
	return tracebackTokenStyle(styles)
}

func tracebackAnsiDarkStyles() map[string]stylepkg.Style {
	return tracebackAnsiStyles(false)
}

func tracebackAnsiLightStyles() map[string]stylepkg.Style {
	return tracebackAnsiStyles(true)
}

// GetTracebackTheme returns the syntax theme for a traceback. An empty name
// selects "ansi_dark" (Python's default when theme is None). The ANSI themes
// mirror rich.syntax.ANSI_DARK and ANSI_LIGHT; other Pygments theme names are
// not available in the Go port and fall back to ansi_dark.
func GetTracebackTheme(name string) *TracebackTheme {
	switch name {
	case "ansi_light":
		return &TracebackTheme{Name: "ansi_light", Styles: tracebackAnsiLightStyles()}
	case "", "ansi_dark":
		return &TracebackTheme{Name: "ansi_dark", Styles: tracebackAnsiDarkStyles()}
	default:
		return &TracebackTheme{Name: "ansi_dark", Styles: tracebackAnsiDarkStyles()}
	}
}

// GetStyleForToken looks up the style for a Pygments-style token name. Styles
// form a hierarchy: "Token.Literal.String.Double" falls back to
// "Token.Literal.String", "Token.Literal", "Token" and finally the null style.
// It mirrors ANSISyntaxTheme.get_style_for_token.
func (t *TracebackTheme) GetStyleForToken(token string) stylepkg.Style {
	if t == nil {
		return stylepkg.NullStyle()
	}
	name := token
	for name != "" {
		if style, ok := t.Styles[name]; ok {
			return style
		}
		index := strings.LastIndexByte(name, '.')
		if index < 0 {
			break
		}
		name = name[:index]
	}
	return stylepkg.NullStyle()
}

// GetBackgroundStyle returns the background style of the theme. The ANSI
// themes have a transparent (null) background.
func (t *TracebackTheme) GetBackgroundStyle() stylepkg.Style {
	return stylepkg.NullStyle()
}

// Traceback is a renderable that renders a traceback. It mirrors
// rich.traceback.Traceback.
type Traceback struct {
	// Trace is the extracted trace.
	Trace *Trace
	// Width is the maximum width in characters, or nil for no constraint
	// (Python's width=None). Defaults to 100.
	Width *int
	// CodeWidth is the width of the source code column, or nil to use all
	// available width (Python's code_width=None). Defaults to 88.
	CodeWidth *int
	// ExtraLines is the number of additional source lines to render around
	// the failing line. Defaults to 3.
	ExtraLines int
	// Theme is the syntax theme. Defaults to ansi_dark.
	Theme *TracebackTheme
	// WordWrap enables word wrapping of long source lines.
	WordWrap bool
	// ShowLocals enables display of local variables.
	ShowLocals bool
	// IndentGuides enables indent guides in code and locals.
	IndentGuides bool
	// LocalsMaxLength is the maximum length of containers before
	// abbreviating, or nil for no limit. Defaults to 10.
	LocalsMaxLength *int
	// LocalsMaxString is the maximum length of strings before truncating, or
	// nil to disable. Defaults to 80.
	LocalsMaxString *int
	// LocalsMaxDepth is the maximum depth of nested locals, or nil to disable.
	LocalsMaxDepth *int
	// LocalsHideDunder hides locals prefixed with double underscore.
	LocalsHideDunder bool
	// LocalsHideSunder hides locals prefixed with single underscore.
	LocalsHideSunder bool
	// LocalsOverflow is how overflowing locals are handled, or nil to disable.
	LocalsOverflow *geometry.OverflowMethod
	// Suppress lists absolute paths or modules to exclude from the traceback.
	Suppress []string
	// MaxFrames is the maximum number of frames to show (0 for no limit).
	// Values between 1 and 3 are raised to 4, as in Python.
	MaxFrames int
}

// TracebackOption configures a [Traceback]. It stands in for the keyword
// arguments of the Traceback constructor.
//
//nolint:revive // Exported name is part of the public API.
type TracebackOption func(*Traceback)

// WithTracebackWidth sets the maximum width of the traceback. A negative
// width means Python's width=None (no constraint).
func WithTracebackWidth(width int) TracebackOption {
	return func(tb *Traceback) {
		if width < 0 {
			tb.Width = nil
		} else {
			value := width
			tb.Width = &value
		}
	}
}

// WithTracebackCodeWidth sets the width of the source code column. A negative
// width means Python's code_width=None.
func WithTracebackCodeWidth(width int) TracebackOption {
	return func(tb *Traceback) {
		if width < 0 {
			tb.CodeWidth = nil
		} else {
			value := width
			tb.CodeWidth = &value
		}
	}
}

// WithTracebackExtraLines sets the number of extra source lines to show.
func WithTracebackExtraLines(extraLines int) TracebackOption {
	return func(tb *Traceback) { tb.ExtraLines = extraLines }
}

// WithTracebackTheme sets the syntax theme name. "ansi_dark" and "ansi_light"
// are supported; other names fall back to ansi_dark.
func WithTracebackTheme(theme string) TracebackOption {
	return func(tb *Traceback) { tb.Theme = GetTracebackTheme(theme) }
}

// WithTracebackWordWrap enables or disables word wrapping of source lines.
func WithTracebackWordWrap(wordWrap bool) TracebackOption {
	return func(tb *Traceback) { tb.WordWrap = wordWrap }
}

// WithTracebackShowLocals enables or disables display of local variables.
func WithTracebackShowLocals(showLocals bool) TracebackOption {
	return func(tb *Traceback) { tb.ShowLocals = showLocals }
}

// WithTracebackIndentGuides enables or disables indent guides.
func WithTracebackIndentGuides(indentGuides bool) TracebackOption {
	return func(tb *Traceback) { tb.IndentGuides = indentGuides }
}

// WithTracebackLocalsMaxLength sets the maximum length of containers in
// locals. A negative value means Python's None (no limit).
func WithTracebackLocalsMaxLength(maxLength int) TracebackOption {
	return func(tb *Traceback) { tb.LocalsMaxLength = tracebackOptionalLimit(maxLength) }
}

// WithTracebackLocalsMaxString sets the maximum length of strings in locals.
// A negative value means Python's None (no limit).
func WithTracebackLocalsMaxString(maxString int) TracebackOption {
	return func(tb *Traceback) { tb.LocalsMaxString = tracebackOptionalLimit(maxString) }
}

// WithTracebackLocalsMaxDepth sets the maximum depth of nested locals. A
// negative value means Python's None (no limit).
func WithTracebackLocalsMaxDepth(maxDepth int) TracebackOption {
	return func(tb *Traceback) { tb.LocalsMaxDepth = tracebackOptionalLimit(maxDepth) }
}

// WithTracebackLocalsHideDunder enables or disables hiding locals prefixed
// with double underscore (default true).
func WithTracebackLocalsHideDunder(hide bool) TracebackOption {
	return func(tb *Traceback) { tb.LocalsHideDunder = hide }
}

// WithTracebackLocalsHideSunder enables or disables hiding locals prefixed
// with single underscore (default false).
func WithTracebackLocalsHideSunder(hide bool) TracebackOption {
	return func(tb *Traceback) { tb.LocalsHideSunder = hide }
}

// WithTracebackLocalsOverflow sets how overflowing locals are handled.
func WithTracebackLocalsOverflow(overflow geometry.OverflowMethod) TracebackOption {
	return func(tb *Traceback) {
		value := overflow
		tb.LocalsOverflow = &value
	}
}

// WithTracebackSuppress excludes paths or modules from the traceback. Paths
// are converted to absolute, cleaned paths as in Python.
func WithTracebackSuppress(paths ...string) TracebackOption {
	return func(tb *Traceback) { tb.Suppress = append([]string(nil), paths...) }
}

// WithTracebackMaxFrames sets the maximum number of frames to show (0 for no
// limit). Values between 1 and 3 are raised to 4, as in Python.
func WithTracebackMaxFrames(maxFrames int) TracebackOption {
	return func(tb *Traceback) { tb.MaxFrames = maxFrames }
}

// tracebackOptionalLimit converts a negative limit to nil (Python's None).
func tracebackOptionalLimit(limit int) *int {
	if limit < 0 {
		return nil
	}
	value := limit
	return &value
}

// defaultTraceback returns a Traceback with the Python defaults.
func defaultTraceback() *Traceback {
	width := 100
	codeWidth := 88
	maxLength := LocalsMaxLength
	maxString := LocalsMaxString
	return &Traceback{
		Width:            &width,
		CodeWidth:        &codeWidth,
		ExtraLines:       3,
		Theme:            GetTracebackTheme(""),
		IndentGuides:     true,
		LocalsMaxLength:  &maxLength,
		LocalsMaxString:  &maxString,
		LocalsHideDunder: true,
		MaxFrames:        100,
	}
}

// applyTracebackOptions applies options and normalizes the traceback the way
// Traceback.__init__ does (suppress paths and max_frames).
func applyTracebackOptions(tb *Traceback, opts []TracebackOption) {
	for _, option := range opts {
		if option != nil {
			option(tb)
		}
	}
	normalized := make([]string, 0, len(tb.Suppress))
	for _, path := range tb.Suppress {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		normalized = append(normalized, filepath.Clean(path))
	}
	tb.Suppress = normalized
	if tb.MaxFrames > 0 {
		tb.MaxFrames = max(4, tb.MaxFrames)
	} else {
		tb.MaxFrames = 0
	}
}

// NewTraceback creates a Traceback from an extracted trace. A nil trace
// panics, mirroring the ValueError raised by rich.traceback.Traceback when it
// is constructed outside an except block.
func NewTraceback(trace *Trace, opts ...TracebackOption) *Traceback {
	if trace == nil {
		panic(errors.New("Value for 'trace' required if not called in except: block")) //nolint:staticcheck // Mirrors Python rich's ValueError message.
	}
	tb := defaultTraceback()
	tb.Trace = trace
	applyTracebackOptions(tb, opts)
	return tb
}

// TracebackFromException creates a Traceback from an error. It is the Go
// counterpart of Traceback.from_exception (Go errors carry no traceback
// object, so the trace is extracted with [ExtractError]). A *PanicError or any
// [TracebackPanicProvider] is rendered using its captured stack and the panic
// value's type and message.
//
//nolint:revive // Exported name is part of the public API.
func TracebackFromException(err error, opts ...TracebackOption) *Traceback {
	tb := defaultTraceback()
	applyTracebackOptions(tb, opts)
	tb.Trace = extractErrorWithConfig(err, tb.extractConfig())
	return tb
}

// TracebackFromPanic creates a Traceback from a recovered panic value and a
// stack trace, typically obtained with debug.Stack() in a deferred recover.
// It is the Go counterpart of Traceback.from_exception for panics. A
// *PanicError (or any [TracebackPanicProvider]) is unwrapped and its captured
// stack is used when stack is empty.
//
//nolint:revive // Exported name is part of the public API.
func TracebackFromPanic(recovered any, stack []byte, opts ...TracebackOption) *Traceback {
	tb := defaultTraceback()
	applyTracebackOptions(tb, opts)
	tb.Trace = extractPanicWithConfig(recovered, stack, tb.extractConfig())
	return tb
}

// extractConfig returns the extraction settings implied by the traceback.
func (tb *Traceback) extractConfig() ExtractConfig {
	return ExtractConfig{
		showLocals:       tb.ShowLocals,
		localsMaxLength:  tb.LocalsMaxLength,
		localsMaxString:  tb.LocalsMaxString,
		localsMaxDepth:   tb.LocalsMaxDepth,
		localsHideDunder: tb.LocalsHideDunder,
		localsHideSunder: tb.LocalsHideSunder,
	}
}

// extractConfig holds the options of extraction.
type ExtractConfig struct {
	showLocals       bool
	localsMaxLength  *int
	localsMaxString  *int
	localsMaxDepth   *int
	localsHideDunder bool
	localsHideSunder bool
	frames           []Frame
	hasFrames        bool
}

// ExtractOption configures [ExtractError] and [ExtractPanic].
type ExtractOption func(*ExtractConfig)

// WithExtractShowLocals enables or disables extraction of local variables.
func WithExtractShowLocals(showLocals bool) ExtractOption {
	return func(config *ExtractConfig) { config.showLocals = showLocals }
}

// WithExtractLocalsMaxLength sets the maximum length of containers in locals.
// A negative value means no limit.
func WithExtractLocalsMaxLength(maxLength int) ExtractOption {
	return func(config *ExtractConfig) { config.localsMaxLength = tracebackOptionalLimit(maxLength) }
}

// WithExtractLocalsMaxString sets the maximum length of strings in locals. A
// negative value means no limit.
func WithExtractLocalsMaxString(maxString int) ExtractOption {
	return func(config *ExtractConfig) { config.localsMaxString = tracebackOptionalLimit(maxString) }
}

// WithExtractLocalsMaxDepth sets the maximum depth of nested locals. A
// negative value means no limit.
func WithExtractLocalsMaxDepth(maxDepth int) ExtractOption {
	return func(config *ExtractConfig) { config.localsMaxDepth = tracebackOptionalLimit(maxDepth) }
}

// WithExtractLocalsHideDunder enables or disables hiding locals prefixed with
// double underscore (default true).
func WithExtractLocalsHideDunder(hide bool) ExtractOption {
	return func(config *ExtractConfig) { config.localsHideDunder = hide }
}

// WithExtractLocalsHideSunder enables or disables hiding locals prefixed with
// single underscore (default false).
func WithExtractLocalsHideSunder(hide bool) ExtractOption {
	return func(config *ExtractConfig) { config.localsHideSunder = hide }
}

// WithExtractFrames supplies explicit frames for the extracted stack. It is a
// Go extension used to attach frames (and locals) to an error that does not
// carry its own stack.
func WithExtractFrames(frames []Frame) ExtractOption {
	return func(config *ExtractConfig) {
		config.frames = frames
		config.hasFrames = true
	}
}

// defaultExtractConfig returns the Python defaults.
func DefaultExtractConfig() ExtractConfig {
	maxLength := LocalsMaxLength
	maxString := LocalsMaxString
	return ExtractConfig{
		localsMaxLength:  &maxLength,
		localsMaxString:  &maxString,
		localsHideDunder: true,
	}
}

func applyExtractOptions(opts []ExtractOption) ExtractConfig {
	config := DefaultExtractConfig()
	for _, option := range opts {
		if option != nil {
			option(&config)
		}
	}
	return config
}

// tracebackFramesProvider may be implemented by an error to provide frames.
type tracebackFramesProvider interface {
	TracebackFrames() []Frame
}

// tracebackStackTracer is the pkg/errors StackTrace convention.
type tracebackStackTracer interface {
	StackTrace() []uintptr
}

// tracebackNotesProvider may be implemented by an error to provide notes.
type tracebackNotesProvider interface {
	TracebackNotes() []string
}

// TracebackPanicProvider is implemented by errors that carry a recovered panic
// value and the stack captured at the panic. *PanicError implements it, and
// any user error type can implement it to be rendered as a rich traceback:
//
//	type MyPanic struct {
//		value any
//		stack []byte
//	}
//	func (p MyPanic) Error() string      { return "my panic" }
//	func (p MyPanic) PanicValue() any    { return p.value }
//	func (p MyPanic) PanicStack() []byte { return p.stack }
//
// [ExtractError], [TracebackFromException], [ExtractPanic] and
// [TracebackFromPanic] build the traceback frames from PanicStack and use the
// type and message of PanicValue as the exception, instead of the bare
// "panic: ..." string of the carrier error.
//
//nolint:revive // Exported name is part of the public API.
type TracebackPanicProvider interface {
	// PanicValue returns the value recovered from the panic.
	PanicValue() any
	// PanicStack returns the stack captured at the panic, in the format
	// produced by runtime/debug.Stack.
	PanicStack() []byte
}

// tracebackUnwrapPanicProvider unwraps nested panic carriers, returning the
// innermost panic value and the first non-empty stack found along the way. A
// non-empty stack supplied by the caller takes precedence over the carrier's
// own stack.
func tracebackUnwrapPanicProvider(value any, stack []byte) (any, []byte) {
	for depth := 0; depth < 16; depth++ {
		provider, ok := value.(TracebackPanicProvider)
		if !ok {
			return value, stack
		}
		if len(stack) == 0 {
			stack = provider.PanicStack()
		}
		value = provider.PanicValue()
	}
	return value, stack
}

// tracebackIsPanicProvider reports whether value implements
// [TracebackPanicProvider].
func tracebackIsPanicProvider(value any) bool {
	_, ok := value.(TracebackPanicProvider)
	return ok
}

// tracebackPanicTypeValue returns the exception type and message for a
// recovered panic value. Errors keep their Go type name and Error() message;
// other values use their Go type name and string form.
func tracebackPanicTypeValue(value any) (excType, excValue string) {
	if err, ok := value.(error); ok {
		return TracebackErrorTypeName(err), TracebackSafeErrorString(err)
	}
	return TracebackValueTypeName(value), TracebackSafeString(value)
}

// ExtractError extracts traceback information from an error. It is the Go
// counterpart of Traceback.extract.
//
// Frames come from the first of: frames supplied with [WithExtractFrames], the
// PanicStack of a [TracebackPanicProvider] (for example *PanicError), a
// TracebackFrames() []Frame method, a StackTrace() []uintptr method
// (runtime.CallersFrames), or nothing. A *PanicError or any
// [TracebackPanicProvider] at the head of the chain renders its panic value's
// type and message with its captured stack; one appearing as a cause is
// rendered the same way without duplicating the recovered error as its cause.
// Unwrap() error chains become cause stacks; Unwrap() []error chains
// (errors.Join) become exception groups.
func ExtractError(err error, opts ...ExtractOption) *Trace {
	return extractErrorWithConfig(err, applyExtractOptions(opts))
}

// extractErrorWithConfig implements ExtractError with an explicit config.
func extractErrorWithConfig(err error, config ExtractConfig) *Trace {
	if _, ok := err.(TracebackPanicProvider); ok {
		return extractPanicWithConfig(err, nil, config)
	}
	return extractErrorChain(err, config, 0)
}

// extractErrorChain extracts an error and its cause chain.
func extractErrorChain(err error, config ExtractConfig, depth int) *Trace {
	if depth > 100 {
		return &Trace{Stacks: []*TracebackStack{{
			ExcType:  TracebackErrorTypeName(err),
			ExcValue: TracebackSafeErrorString(err),
		}}}
	}
	stacks := make([]*TracebackStack, 0, 2)
	visited := make([]error, 0, 4)
	current := err
	isCause := false
	for step := 0; step < 1000 && current != nil; step++ {
		if step > 0 && tracebackErrorVisited(visited, current) {
			break
		}
		panicProvider, isPanic := current.(TracebackPanicProvider)
		excType := TracebackErrorTypeName(current)
		excValue := TracebackSafeErrorString(current)
		panicValue := any(current)
		if isPanic {
			panicValue, _ = tracebackUnwrapPanicProvider(panicProvider.PanicValue(), nil)
			excType, excValue = tracebackPanicTypeValue(panicValue)
		}
		stack := &TracebackStack{
			ExcType:  excType,
			ExcValue: excValue,
			IsCause:  isCause,
		}
		notesSource := any(current)
		if isPanic {
			notesSource = panicValue
		}
		if notes, ok := notesSource.(tracebackNotesProvider); ok {
			stack.Notes = append([]string(nil), notes.TracebackNotes()...)
		} else if isPanic {
			if notes, ok := current.(tracebackNotesProvider); ok {
				stack.Notes = append([]string(nil), notes.TracebackNotes()...)
			}
		}
		if joined, ok := current.(interface{ Unwrap() []error }); ok {
			children := joined.Unwrap()
			if len(children) > 0 {
				stack.IsGroup = true
				for _, child := range children {
					if child == nil || tracebackErrorVisited(visited, child) {
						continue
					}
					visited = append(visited, child)
					stack.Exceptions = append(stack.Exceptions, extractErrorChain(child, config, depth+1))
				}
				stack.Frames = tracebackExtractFrames(current, config, len(stacks) == 0)
				stacks = append(stacks, stack)
				break
			}
		}
		stack.Frames = tracebackExtractFrames(current, config, len(stacks) == 0)
		stacks = append(stacks, stack)

		visited = append(visited, current)
		// A panic carrier's Unwrap leads to the recovered error, which is
		// already the displayed exception; follow the recovered error's own
		// cause chain instead so the same exception is not shown twice.
		if isPanic {
			inner, ok := panicValue.(error)
			if !ok {
				break
			}
			cause := errors.Unwrap(inner)
			if cause == nil || TracebackSameError(cause, inner) || tracebackErrorVisited(visited, cause) {
				break
			}
			current = cause
			isCause = true
			continue
		}
		cause := errors.Unwrap(current)
		if cause == nil || TracebackSameError(cause, current) || tracebackErrorVisited(visited, cause) {
			break
		}
		current = cause
		// Go's Unwrap chain is the closest analogue of Python's explicit
		// __cause__ chain.
		isCause = true
	}
	return &Trace{Stacks: stacks}
}

// tracebackErrorVisited reports whether err is in visited.
func tracebackErrorVisited(visited []error, err error) bool {
	if err == nil {
		return false
	}
	for _, seen := range visited {
		if TracebackSameError(seen, err) {
			return true
		}
	}
	return false
}

// tracebackSameError compares two errors safely, even when they are not
// comparable (for example structs containing slices).
//
//nolint:revive // Exported name is part of the public API.
func TracebackSameError(left, right error) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	leftType := reflect.TypeOf(left)
	rightType := reflect.TypeOf(right)
	if leftType != rightType {
		return false
	}
	if leftType.Comparable() {
		return errors.Is(left, right)
	}
	leftValue := reflect.ValueOf(left)
	rightValue := reflect.ValueOf(right)
	if leftValue.Kind() == reflect.Pointer && rightValue.Kind() == reflect.Pointer {
		return leftValue.Pointer() == rightValue.Pointer()
	}
	return reflect.DeepEqual(left, right)
}

// tracebackErrorTypeName returns a Python-like class name for an error.
//
//nolint:revive // Exported name is part of the public API.
func TracebackErrorTypeName(err error) string {
	if err == nil {
		return tracebackNone
	}
	return TracebackTypeNameOf(reflect.TypeOf(err))
}

// tracebackTypeNameOf returns the short name of a type.
//
//nolint:revive // Exported name is part of the public API.
func TracebackTypeNameOf(t reflect.Type) string {
	if t == nil {
		return tracebackNone
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Name() != "" {
		return t.Name()
	}
	return t.String()
}

// tracebackValueTypeName returns the short type name of any value.
//
//nolint:revive // Exported name is part of the public API.
func TracebackValueTypeName(value any) string {
	if value == nil {
		return tracebackNone
	}
	return TracebackTypeNameOf(reflect.TypeOf(value))
}

// tracebackSafeErrorString returns err.Error(), recovering from panics like
// Python's safe_str.
//
//nolint:revive // Exported name is part of the public API.
func TracebackSafeErrorString(err error) (result string) {
	if err == nil {
		return ""
	}
	defer func() {
		if recover() != nil {
			result = "<exception str() failed>"
		}
	}()
	return err.Error()
}

// tracebackSafeString returns str(value), recovering from panics.
//
//nolint:revive // Exported name is part of the public API.
func TracebackSafeString(value any) (result string) {
	defer func() {
		if recover() != nil {
			result = "<exception str() failed>"
		}
	}()
	switch typed := value.(type) {
	case nil:
		return tracebackNone
	case string:
		return typed
	case error:
		return typed.Error()
	default:
		return fmt.Sprint(value)
	}
}

// tracebackExtractFrames obtains the frames for one error.
func tracebackExtractFrames(err error, config ExtractConfig, first bool) []Frame {
	var frames []Frame
	switch {
	case config.hasFrames && first:
		frames = append([]Frame(nil), config.frames...)
	default:
		if provider, ok := err.(TracebackPanicProvider); ok {
			frames = tracebackPanicProviderFrames(provider, config)
		}
		if len(frames) == 0 {
			if provider, ok := err.(tracebackFramesProvider); ok {
				frames = append([]Frame(nil), provider.TracebackFrames()...)
			} else if tracer, ok := err.(tracebackStackTracer); ok {
				frames = tracebackFramesFromPCs(tracer.StackTrace())
			}
		}
	}
	return TracebackProcessFrames(frames, config)
}

// tracebackPanicProviderFrames returns the frames of a panic carrier from its
// captured stack. When the stack is empty it falls back to the frames of the
// recovered error, if the panic value is an error that supplies them.
func tracebackPanicProviderFrames(provider TracebackPanicProvider, config ExtractConfig) []Frame {
	value, stack := tracebackUnwrapPanicProvider(provider, nil)
	if frames := ParseGoStack(stack); len(frames) > 0 {
		return frames
	}
	if err, ok := value.(error); ok && !tracebackIsPanicProvider(err) {
		return tracebackExtractFrames(err, config, false)
	}
	return nil
}

// tracebackFramesFromPCs converts runtime program counters to frames.
func tracebackFramesFromPCs(pcs []uintptr) []Frame {
	frames := make([]Frame, 0, len(pcs))
	iter := runtime.CallersFrames(pcs)
	for {
		frame, more := iter.Next()
		if frame.Function != "" || frame.File != "" {
			frames = append(frames, Frame{
				Filename: frame.File,
				Lineno:   frame.Line,
				Name:     frame.Function,
			})
		}
		if !more {
			break
		}
	}
	return frames
}

// tracebackProcessFrames normalizes filenames, honours the
// _rich_traceback_omit/_rich_traceback_guard locals flags and filters locals.
//
//nolint:revive // Exported name is part of the public API.
func TracebackProcessFrames(frames []Frame, config ExtractConfig) []Frame {
	result := make([]Frame, 0, len(frames))
	for _, frame := range frames {
		if frame.Filename != "" && !strings.HasPrefix(frame.Filename, "<") && !filepath.IsAbs(frame.Filename) {
			if abs, err := filepath.Abs(frame.Filename); err == nil {
				frame.Filename = abs
			}
		}
		if tracebackLocalFlag(frame.Locals, "_rich_traceback_omit") {
			continue
		}
		if frame.Filename == "" {
			frame.Filename = "?"
		}
		guard := tracebackLocalFlag(frame.Locals, "_rich_traceback_guard")
		if config.showLocals {
			frame.Locals = tracebackFilterLocals(frame.Locals, config)
		} else {
			frame.Locals = nil
		}
		result = append(result, frame)
		if guard {
			result = result[:0]
		}
	}
	return result
}

// tracebackLocalFlag reports whether locals[key] is truthy.
func tracebackLocalFlag(locals map[string]any, key string) bool {
	if locals == nil {
		return false
	}
	value, ok := locals[key]
	if !ok {
		return false
	}
	return core.Truthy(value)
}

// tracebackFilterLocals applies locals_hide_dunder and locals_hide_sunder and
// removes function values, mirroring Traceback.extract's get_locals.
func tracebackFilterLocals(locals map[string]any, config ExtractConfig) map[string]any {
	if locals == nil {
		return nil
	}
	filtered := make(map[string]any, len(locals))
	for key, value := range locals {
		if config.localsHideDunder && strings.HasPrefix(key, "__") {
			continue
		}
		if config.localsHideSunder && strings.HasPrefix(key, "_") {
			continue
		}
		if value != nil && reflect.TypeOf(value).Kind() == reflect.Func {
			continue
		}
		filtered[key] = value
	}
	return filtered
}

// ExtractPanic extracts traceback information from a recovered panic value
// and a stack trace (for example debug.Stack()). It is the Go counterpart of
// Traceback.extract for panics. A *PanicError or any [TracebackPanicProvider]
// is unwrapped automatically, using its PanicValue and PanicStack.
func ExtractPanic(recovered any, stack []byte, opts ...ExtractOption) *Trace {
	return extractPanicWithConfig(recovered, stack, applyExtractOptions(opts))
}

// extractPanicWithConfig implements ExtractPanic with an explicit config.
func extractPanicWithConfig(recovered any, stack []byte, config ExtractConfig) *Trace {
	// A recovered *PanicError (or any TracebackPanicProvider) carries the panic
	// value and stack itself; unwrap it so the render shows the panic value's
	// type and message rather than the carrier's "panic: ..." string.
	recovered, stack = tracebackUnwrapPanicProvider(recovered, stack)
	panicFrames := TracebackProcessFrames(ParseGoStack(stack), config)
	if config.hasFrames {
		panicFrames = TracebackProcessFrames(append([]Frame(nil), config.frames...), config)
	}
	if err, ok := recovered.(error); ok {
		trace := extractErrorChain(err, config, 0)
		if len(trace.Stacks) > 0 && len(panicFrames) > 0 {
			trace.Stacks[0].Frames = panicFrames
		}
		return trace
	}
	stackInfo := &TracebackStack{
		ExcType:  TracebackValueTypeName(recovered),
		ExcValue: TracebackSafeString(recovered),
		Frames:   panicFrames,
	}
	if provider, ok := recovered.(tracebackNotesProvider); ok {
		stackInfo.Notes = append([]string(nil), provider.TracebackNotes()...)
	}
	return &Trace{Stacks: []*TracebackStack{stackInfo}}
}

// tracebackCaptureStack captures the current goroutine's stack in the format
// produced by runtime/debug.Stack. It is the single stack capture entry point
// used by the traceback and console code.
func tracebackCaptureStack() []byte {
	return debug.Stack()
}

// parseGoStack parses the output of debug.Stack() (or runtime.Stack) into
// frames. Frames created by "created by" lines are ignored.
func ParseGoStack(stack []byte) []Frame {
	if len(stack) == 0 {
		return nil
	}
	text := strings.ReplaceAll(string(stack), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	frames := make([]Frame, 0, len(lines)/2)
	for index := 0; index < len(lines); index++ {
		line := lines[index]
		if strings.HasPrefix(line, "created by ") {
			if index+1 < len(lines) && strings.HasPrefix(lines[index+1], "\t") {
				index++
			}
			continue
		}
		if !strings.HasPrefix(line, "\t") && index+1 < len(lines) && strings.HasPrefix(lines[index+1], "\t") {
			location := strings.TrimSpace(lines[index+1])
			if plus := strings.Index(location, " +0x"); plus >= 0 {
				location = location[:plus]
			}
			filename, lineno := TracebackSplitFileLine(location)
			name := line
			if paren := strings.LastIndexByte(name, '('); paren >= 0 {
				name = name[:paren]
			}
			frames = append(frames, Frame{
				Filename: filename,
				Lineno:   lineno,
				Name:     name,
			})
			index++
		}
	}
	return frames
}

// tracebackSplitFileLine splits "file:line" (Windows drive letters allowed).
//
//nolint:revive // Exported name is part of the public API.
func TracebackSplitFileLine(location string) (string, int) {
	colon := strings.LastIndexByte(location, ':')
	if colon < 0 {
		return location, 0
	}
	lineno, err := strconv.Atoi(location[colon+1:])
	if err != nil {
		return location, 0
	}
	return location[:colon], lineno
}

// TracebackHandler handles a recovered panic value and stack. It is returned
// by [InstallTraceback].
//
//nolint:revive // Exported name is part of the public API.
type TracebackHandler func(recovered any, stack []byte)

// TracebackInstallOption configures [InstallTraceback]. It stands in for the
// keyword arguments of rich.traceback.install.
//
//nolint:revive // Exported name is part of the public API.
type TracebackInstallOption func(*InstallTracebackOptions)

type InstallTracebackOptions struct {
	console          core.Console
	width            int
	codeWidth        int
	extraLines       int
	theme            string
	wordWrap         bool
	showLocals       bool
	localsMaxLength  int
	localsMaxString  int
	localsMaxDepth   *int
	localsHideDunder bool
	localsHideSunder *bool
	localsOverflow   *geometry.OverflowMethod
	indentGuides     bool
	suppress         []string
	maxFrames        int
}

// WithInstallConsole sets the console used by the handler. The default is a
// console writing to standard error.
func WithInstallConsole(console core.Console) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.console = console }
}

// WithInstallWidth sets the traceback width (default 100).
func WithInstallWidth(width int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.width = width }
}

// WithInstallCodeWidth sets the source code width (default 88).
func WithInstallCodeWidth(codeWidth int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.codeWidth = codeWidth }
}

// WithInstallExtraLines sets the number of extra source lines (default 3).
func WithInstallExtraLines(extraLines int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.extraLines = extraLines }
}

// WithInstallTheme sets the syntax theme name.
func WithInstallTheme(theme string) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.theme = theme }
}

// WithInstallWordWrap enables or disables word wrapping.
func WithInstallWordWrap(wordWrap bool) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.wordWrap = wordWrap }
}

// WithInstallShowLocals enables or disables display of locals.
func WithInstallShowLocals(showLocals bool) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.showLocals = showLocals }
}

// WithInstallLocalsMaxLength sets the maximum length of containers in locals.
func WithInstallLocalsMaxLength(maxLength int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.localsMaxLength = maxLength }
}

// WithInstallLocalsMaxString sets the maximum length of strings in locals.
func WithInstallLocalsMaxString(maxString int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.localsMaxString = maxString }
}

// WithInstallLocalsMaxDepth sets the maximum depth of nested locals.
func WithInstallLocalsMaxDepth(maxDepth int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.localsMaxDepth = tracebackOptionalLimit(maxDepth) }
}

// WithInstallLocalsHideDunder enables or disables hiding double underscore
// locals (default true).
func WithInstallLocalsHideDunder(hide bool) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.localsHideDunder = hide }
}

// WithInstallLocalsHideSunder enables or disables hiding single underscore
// locals (default false).
func WithInstallLocalsHideSunder(hide bool) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.localsHideSunder = tracebackOptionalBool(hide) }
}

// WithInstallLocalsOverflow sets how overflowing locals are handled.
func WithInstallLocalsOverflow(overflow geometry.OverflowMethod) TracebackInstallOption {
	return func(options *InstallTracebackOptions) {
		value := overflow
		options.localsOverflow = &value
	}
}

// WithInstallIndentGuides enables or disables indent guides (default true).
func WithInstallIndentGuides(indentGuides bool) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.indentGuides = indentGuides }
}

// WithInstallSuppress excludes paths or modules from the traceback.
func WithInstallSuppress(paths ...string) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.suppress = append([]string(nil), paths...) }
}

// WithInstallMaxFrames sets the maximum number of frames (default 100, 0 for
// no limit).
func WithInstallMaxFrames(maxFrames int) TracebackInstallOption {
	return func(options *InstallTracebackOptions) { options.maxFrames = maxFrames }
}

// tracebackOptionalBool returns a pointer to a bool.
func tracebackOptionalBool(value bool) *bool {
	return &value
}

// InstallTraceback creates a rich traceback handler. It is the Go counterpart
// of rich.traceback.install; it is named InstallTraceback because
// rich.pretty.install is exported as [Install].
//
// Go cannot replace a global exception hook, so the returned handler is meant
// to be called from a deferred recover. The handler accepts the recovered
// panic value and a stack captured with debug.Stack. If stack is nil or empty
// and the recovered value does not carry its own stack (for example a
// *PanicError), the handler captures the stack itself with debug.Stack before
// rendering:
//
//	handler := rich.InstallTraceback()
//	defer func() {
//		if recovered := recover(); recovered != nil {
//			handler(recovered, nil)
//		}
//	}()
//
// Passing debug.Stack() from the deferred function, as in
//
//	InstallTraceback()(recovered, debug.Stack())
//
// is equivalent and keeps the capture site explicit.
func InstallTraceback(opts ...TracebackInstallOption) TracebackHandler {
	options := InstallTracebackOptions{
		width:            100,
		codeWidth:        88,
		extraLines:       3,
		localsMaxLength:  LocalsMaxLength,
		localsMaxString:  LocalsMaxString,
		localsHideDunder: true,
		indentGuides:     true,
		maxFrames:        100,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	tracebackConsole := options.console
	if tracebackConsole == nil {
		tracebackConsole = consolepkg.NewConsole(consolepkg.WithStderr(true))
	}
	hideSunder := false
	if options.localsHideSunder != nil {
		hideSunder = *options.localsHideSunder
	} else if tracebackConsole.IsJupyter() {
		hideSunder = true
	}
	tracebackOpts := []TracebackOption{
		WithTracebackWidth(options.width),
		WithTracebackCodeWidth(options.codeWidth),
		WithTracebackExtraLines(options.extraLines),
		WithTracebackTheme(options.theme),
		WithTracebackWordWrap(options.wordWrap),
		WithTracebackShowLocals(options.showLocals),
		WithTracebackLocalsMaxLength(options.localsMaxLength),
		WithTracebackLocalsMaxString(options.localsMaxString),
		WithTracebackLocalsHideDunder(options.localsHideDunder),
		WithTracebackLocalsHideSunder(hideSunder),
		WithTracebackIndentGuides(options.indentGuides),
		WithTracebackSuppress(options.suppress...),
		WithTracebackMaxFrames(options.maxFrames),
	}
	if options.localsMaxDepth != nil {
		tracebackOpts = append(tracebackOpts, WithTracebackLocalsMaxDepth(*options.localsMaxDepth))
	}
	if options.localsOverflow != nil {
		tracebackOpts = append(tracebackOpts, WithTracebackLocalsOverflow(*options.localsOverflow))
	}
	return func(recovered any, stack []byte) {
		if len(stack) == 0 {
			// Prefer a stack carried by the recovered value (for example a
			// *PanicError); otherwise capture the current stack here.
			if _, carried := tracebackUnwrapPanicProvider(recovered, nil); len(carried) == 0 {
				stack = debug.Stack()
			}
		}
		traceback := TracebackFromPanic(recovered, stack, tracebackOpts...)
		tracebackConsole.Print(traceback)
	}
}

// ensure unicode and utf8 imports are used by the tokenizers below.
var (
	_ = unicode.IsSpace
	_ = utf8.RuneLen
)

// PathHighlighter highlights a path, dimming the directory and emboldening the
// file name. It mirrors rich.traceback.PathHighlighter.
type PathHighlighter struct {
	core.RegexHighlighter
}

// NewPathHighlighter creates a PathHighlighter with the default pattern.
func NewPathHighlighter() PathHighlighter {
	return PathHighlighter{RegexHighlighter: core.RegexHighlighter{
		Highlights: []string{`(?P<dim>.*/)(?P<bold>.+)`},
	}}
}

// Apply returns a highlighted copy of text.
func (h PathHighlighter) Apply(text *core.Text) *core.Text {
	if text == nil {
		return nil
	}
	copied := text.Copy()
	h.Highlight(copied)
	return copied
}

// tracebackHighlightString mirrors calling a Highlighter on a string.
func tracebackHighlightString(highlighter core.Highlighter, value string) *core.Text {
	text := core.NewText(value)
	if highlighter != nil {
		highlighter.Highlight(text)
	}
	return text
}

// tracebackStackRenderable renders a stack lazily so that it is rendered with
// the options of its container (for example a sub-exception panel).
//
//nolint:revive // Exported name is part of the public API.
type TracebackStackRenderable struct {
	tb         *Traceback
	stack      *TracebackStack
	last       bool
	background stylepkg.Style
}

// Render implements [Renderable].
func (r TracebackStackRenderable) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	return r.tb.renderStack(console, options, r.stack, r.last, r.background)
}

// Measure implements [Measurable].
func (r TracebackStackRenderable) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 0, Maximum: options.MaxWidth}
}

// tracebackStackBody lazily renders the frames of a stack inside its panel.
//
//nolint:revive // Exported name is part of the public API.
type TracebackStackBody struct {
	tb    *Traceback
	stack *TracebackStack
}

// Render implements [Renderable].
func (b TracebackStackBody) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	return b.tb.renderStackFrames(console, options, b.stack)
}

// Measure implements [Measurable].
func (b TracebackStackBody) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 0, Maximum: options.MaxWidth}
}

// tracebackSegments wraps already rendered segments as a renderable.
//
//nolint:revive // Exported name is part of the public API.
type TracebackSegments []core.Segment

// Render implements [Renderable].
func (s TracebackSegments) Render(_ core.Console, _ geometry.ConsoleOptions) []core.Segment {
	return []core.Segment(s)
}

// Measure implements [Measurable].
func (s TracebackSegments) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	maxWidth := 0
	for _, line := range core.SplitLines([]core.Segment(s)) {
		if width := core.GetLineLength(line); width > maxWidth {
			maxWidth = width
		}
	}
	if maxWidth > options.MaxWidth {
		maxWidth = options.MaxWidth
	}
	return core.Measurement{Minimum: maxWidth, Maximum: maxWidth}
}

// Render implements [Renderable], mirroring Traceback.__rich_console__.
func (tb *Traceback) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil {
		console = core.GetConsole()
	}
	theme := tb.Theme
	if theme == nil {
		theme = GetTracebackTheme("")
	}
	backgroundStyle := theme.GetBackgroundStyle()
	out := make([]core.Segment, 0)
	var stacks []*TracebackStack
	if tb.Trace != nil {
		stacks = tb.Trace.Stacks
	}
	for index := len(stacks) - 1; index >= 0; index-- {
		last := index == 0
		out = append(out, tb.renderStack(console, options, stacks[index], last, backgroundStyle)...)
	}
	return out
}

// renderStack renders a single stack, mirroring the render_stack generator
// inside Traceback.__rich_console__.
func (tb *Traceback) renderStack(console core.Console, options geometry.ConsoleOptions, stack *TracebackStack, last bool, backgroundStyle stylepkg.Style) []core.Segment {
	if stack == nil {
		return nil
	}
	out := make([]core.Segment, 0)
	width := tb.Width
	if len(stack.Frames) > 0 {
		// Note: Python pushes a traceback theme with console.use_theme around
		// the yielded panel, but the @group wrapper consumes the generator
		// eagerly, so the theme is already popped when the panel renders. The
		// Go port renders without pushing the theme to match the output.
		body := TracebackStackBody{tb: tb, stack: stack}
		panel := panelpkg.NewPanel(body,
			panelpkg.WithPanelTitle("[traceback.title]Traceback [dim](most recent call last)"),
			panelpkg.WithPanelStyle(backgroundStyle),
			panelpkg.WithPanelBorderStyle("traceback.border"),
			panelpkg.WithPanelExpand(true),
			panelpkg.WithPanelPadding([2]int{0, 1}),
		)
		var renderable geometry.RenderableType = panel
		if width != nil {
			renderable = constrain.NewConstrain(panel, *width)
		}
		out = append(out, console.Render(renderable, &options)...)
	}
	switch {
	case stack.SyntaxError != nil:
		syntaxBody := TracebackSegments(tb.renderSyntaxError(console, options, stack.SyntaxError))
		panelOpts := []panelpkg.PanelOption{
			panelpkg.WithPanelStyle(backgroundStyle),
			panelpkg.WithPanelBorderStyle("traceback.border.syntax_error"),
			panelpkg.WithPanelExpand(true),
			panelpkg.WithPanelPadding([2]int{0, 1}),
		}
		if width != nil {
			panelOpts = append(panelOpts, panelpkg.WithPanelWidth(*width))
		}
		panel := panelpkg.NewPanel(syntaxBody, panelOpts...)
		var renderable geometry.RenderableType = panel
		if width != nil {
			renderable = constrain.NewConstrain(panel, *width)
		}
		out = append(out, console.Render(renderable, &options)...)
		message := tracebackHighlightString(core.NewReprHighlighter(), stack.SyntaxError.Msg)
		excText := core.TextAssemble([]any{
			core.TextPart{Text: stack.ExcType + ": ", Style: "traceback.exc_type"},
			message,
		})
		out = append(out, console.Render(excText, &options)...)
	case stack.ExcValue != "":
		message := tracebackHighlightString(core.NewReprHighlighter(), stack.ExcValue)
		excText := core.TextAssemble([]any{
			core.TextPart{Text: stack.ExcType + ": ", Style: "traceback.exc_type"},
			message,
		})
		out = append(out, console.Render(excText, &options)...)
	default:
		excText := core.TextAssemble([]any{
			core.TextPart{Text: stack.ExcType, Style: "traceback.exc_type"},
		})
		out = append(out, console.Render(excText, &options)...)
	}
	for _, note := range stack.Notes {
		noteText := core.TextAssemble([]any{
			core.TextPart{Text: "[NOTE] ", Style: "traceback.note"},
			tracebackHighlightString(core.NewReprHighlighter(), note),
		})
		out = append(out, console.Render(noteText, &options)...)
	}
	if stack.IsGroup {
		for groupIndex, groupException := range stack.Exceptions {
			if groupException == nil {
				continue
			}
			grouped := make([]geometry.RenderableType, 0, len(groupException.Stacks))
			for index, groupStack := range groupException.Stacks {
				grouped = append(grouped, TracebackStackRenderable{
					tb:         tb,
					stack:      groupStack,
					last:       index == len(groupException.Stacks)-1,
					background: backgroundStyle,
				})
			}
			out = append(out, console.Render("", &options)...)
			panel := panelpkg.NewPanel(core.NewGroup(grouped...),
				panelpkg.WithPanelTitle(fmt.Sprintf("Sub-exception #%d", groupIndex+1)),
				panelpkg.WithPanelBorderStyle("traceback.group.border"),
			)
			var renderable geometry.RenderableType = panel
			if width != nil {
				renderable = constrain.NewConstrain(panel, *width)
			}
			out = append(out, console.Render(renderable, &options)...)
		}
	}
	if !last {
		markup := "\n[i]During handling of the above exception, another exception occurred:\n"
		if stack.IsCause {
			markup = "\n[i]The above exception was the direct cause of the following exception:\n"
		}
		message, err := core.TextFromMarkup(markup)
		if err != nil {
			panic(err)
		}
		out = append(out, console.Render(message, &options)...)
	}
	return out
}

// renderSyntaxError renders a syntax error block, mirroring
// Traceback._render_syntax_error.
func (tb *Traceback) renderSyntaxError(console core.Console, options geometry.ConsoleOptions, syntaxError *TracebackSyntaxError) []core.Segment {
	highlighter := core.NewReprHighlighter()
	pathHighlighter := NewPathHighlighter()
	out := make([]core.Segment, 0)
	if syntaxError.Filename != "<stdin>" && TracebackFileExists(syntaxError.Filename) {
		text := core.TextAssemble([]any{
			core.TextPart{Text: " " + syntaxError.Filename, Style: "pygments.string"},
			core.TextPart{Text: ":", Style: "pygments.text"},
			core.TextPart{Text: strconv.Itoa(syntaxError.Lineno), Style: "pygments.number"},
		}, core.WithTextStyle("pygments.text"))
		out = append(out, console.Render(pathHighlighter.Apply(text), &options)...)
	}
	syntaxErrorText := tracebackHighlightString(highlighter, strings.TrimRightFunc(syntaxError.Line, unicode.IsSpace))
	noWrap := true
	syntaxErrorText.SetNoWrap(&noWrap)
	offset := syntaxError.Offset - 1
	if offset > syntaxErrorText.Len() {
		offset = syntaxErrorText.Len()
	}
	if offset < 0 {
		offset = 0
	}
	syntaxErrorText.Stylize("bold underline", offset, offset)
	marker, err := core.TextFromMarkup("\n"+strings.Repeat(" ", offset)+"[traceback.offset]▲[/]", core.WithTextStyle("pygments.text"))
	if err != nil {
		panic(err)
	}
	syntaxErrorText.Append(marker)
	out = append(out, console.Render(syntaxErrorText, &options)...)
	return out
}

// tracebackLimitValue converts an optional limit to the negative "no limit"
// convention used by RenderScope.
func tracebackLimitValue(limit *int) int {
	if limit == nil {
		return -1
	}
	return *limit
}

// renderLocalsRenderable returns the locals scope renderable for a frame, or
// nil when the frame has no locals.
func (tb *Traceback) renderLocalsRenderable(frame Frame) geometry.RenderableType {
	if len(frame.Locals) == 0 {
		return nil
	}
	opts := []scope.ScopeOption{
		scope.WithScopeTitle("locals"),
		scope.WithScopeIndentGuides(tb.IndentGuides),
		scope.WithScopeMaxLength(tracebackLimitValue(tb.LocalsMaxLength)),
		scope.WithScopeMaxString(tracebackLimitValue(tb.LocalsMaxString)),
		scope.WithScopeMaxDepth(tracebackLimitValue(tb.LocalsMaxDepth)),
	}
	if tb.LocalsOverflow != nil {
		opts = append(opts, scope.WithScopeOverflow(*tb.LocalsOverflow))
	}
	return scope.RenderScope(frame.Locals, opts...)
}

// syntaxLineColumns is one (line, column1, column2) range yielded by
// traceback._iter_syntax_lines.
type SyntaxLineColumns struct {
	Line    int
	Column1 int
	Column2 int
}

// tracebackIterSyntaxLines mirrors _iter_syntax_lines.
//
//nolint:revive // Exported name is part of the public API.
func TracebackIterSyntaxLines(start, end syntaxpkg.SyntaxPosition) []SyntaxLineColumns {
	result := make([]SyntaxLineColumns, 0)
	if start.Line == end.Line {
		return append(result, SyntaxLineColumns{start.Line, start.Column, end.Column})
	}
	for line := start.Line; line <= end.Line; line++ {
		switch line {
		case start.Line:
			result = append(result, SyntaxLineColumns{line, start.Column, -1})
		case end.Line:
			result = append(result, SyntaxLineColumns{line, 0, end.Column})
		default:
			result = append(result, SyntaxLineColumns{line, 0, -1})
		}
	}
	return result
}

// renderStackFrames renders the frames, source lines and locals of a stack,
// mirroring Traceback._render_stack.
func (tb *Traceback) renderStackFrames(console core.Console, options geometry.ConsoleOptions, stack *TracebackStack) []core.Segment {
	out := make([]core.Segment, 0)
	pathHighlighter := NewPathHighlighter()
	excludeStart, excludeEnd, hasExclusion := tb.frameExclusion(len(stack.Frames))

	excluded := false
	for frameIndex, frame := range stack.Frames {
		if hasExclusion && frameIndex >= excludeStart && frameIndex < excludeEnd {
			excluded = true
			continue
		}
		if excluded {
			hidden := core.NewText(fmt.Sprintf("\n... %d frames hidden ...", excludeEnd-excludeStart),
				core.WithTextJustify(geometry.JustifyCenter), core.WithTextStyle("traceback.error"))
			out = append(out, console.Render(hidden, &options)...)
			excluded = false
		}
		out = append(out, tb.renderFrame(console, options, pathHighlighter, frame, frameIndex)...)
	}
	return out
}

// frameExclusion returns the half-open range of frames hidden by MaxFrames.
// hasExclusion is false when no frames are hidden.
func (tb *Traceback) frameExclusion(frameCount int) (start, end int, hasExclusion bool) {
	if tb.MaxFrames == 0 {
		return 0, 0, false
	}
	half := tb.MaxFrames / 2
	start = half
	end = frameCount - half
	return start, end, end > start
}

// isSuppressed reports whether filename matches one of the suppressed paths.
func (tb *Traceback) isSuppressed(filename string) bool {
	for _, path := range tb.Suppress {
		if strings.HasPrefix(filename, path) {
			return true
		}
	}
	return false
}

// renderFrame renders one frame: its header, optional locals and source code.
func (tb *Traceback) renderFrame(console core.Console, options geometry.ConsoleOptions, pathHighlighter PathHighlighter, frame Frame, frameIndex int) []core.Segment {
	out := make([]core.Segment, 0)
	suppressed := tb.isSuppressed(frame.Filename)
	text := frameHeaderText(frame, pathHighlighter)
	if !strings.HasPrefix(frame.Filename, "<") && frameIndex != 0 {
		out = append(out, console.Render("", &options)...)
	}
	out = append(out, console.Render(text, &options)...)
	if strings.HasPrefix(frame.Filename, "<") {
		if localsRenderable := tb.renderLocalsRenderable(frame); localsRenderable != nil {
			out = append(out, console.Render(localsRenderable, &options)...)
		}
		return out
	}
	if suppressed {
		return out
	}
	codeLines, ok := TracebackReadLines(frame.Filename)
	if !ok {
		return out
	}
	code := strings.Join(codeLines, "")
	if code == "" {
		return out
	}
	syntax := tb.buildFrameSyntax(frame, code, codeLines)
	out = append(out, console.Render("", &options)...)
	var renderable geometry.RenderableType = syntax
	if localsRenderable := tb.renderLocalsRenderable(frame); localsRenderable != nil {
		renderable = columns.NewColumns([]geometry.RenderableType{syntax, localsRenderable}, columns.WithColumnsPadding(1))
	}
	out = append(out, console.Render(renderable, &options)...)
	return out
}

// frameHeaderText builds the "file:line in function" header of a frame.
func frameHeaderText(frame Frame, pathHighlighter PathHighlighter) *core.Text {
	if TracebackFileExists(frame.Filename) {
		filenameText := pathHighlighter.Apply(core.NewText(frame.Filename, core.WithTextStyle("pygments.string")))
		return core.TextAssemble([]any{
			filenameText,
			core.TextPart{Text: ":", Style: "pygments.text"},
			core.TextPart{Text: strconv.Itoa(frame.Lineno), Style: "pygments.number"},
			" in ",
			core.TextPart{Text: frame.Name, Style: "pygments.function"},
		}, core.WithTextStyle("pygments.text"))
	}
	return core.TextAssemble([]any{
		"in ",
		core.TextPart{Text: frame.Name, Style: "pygments.function"},
		core.TextPart{Text: ":", Style: "pygments.text"},
		core.TextPart{Text: strconv.Itoa(frame.Lineno), Style: "pygments.number"},
	}, core.WithTextStyle("pygments.text"))
}

// buildFrameSyntax creates the highlighted source view of a frame.
func (tb *Traceback) buildFrameSyntax(frame Frame, code string, codeLines []string) *TracebackSyntax {
	syntax := &TracebackSyntax{
		Code:           code,
		Lexer:          GuessLexer(frame.Filename, code),
		Theme:          tb.Theme,
		LineNumbers:    true,
		StartLine:      1,
		LineRange:      &TracebackLineRange{Start: frame.Lineno - tb.ExtraLines, End: frame.Lineno + tb.ExtraLines},
		HighlightLines: map[int]bool{frame.Lineno: true},
		CodeWidth:      tb.CodeWidth,
		TabSize:        4,
		WordWrap:       tb.WordWrap,
		IndentGuides:   tb.IndentGuides,
	}
	if frame.LastInstruction != nil {
		stylizeLastInstruction(syntax, frame.LastInstruction, codeLines)
	}
	return syntax
}

// stylizeLastInstruction underlines the last executed instruction of a frame.
func stylizeLastInstruction(syntax *TracebackSyntax, instruction *InstructionRange, codeLines []string) {
	for _, lineRange := range TracebackIterSyntaxLines(instruction.Start, instruction.End) {
		line1, column1, column2 := lineRange.Line, lineRange.Column1, lineRange.Column2
		if line1-1 < 0 || line1-1 >= len(codeLines) {
			continue
		}
		line := codeLines[line1-1]
		if column1 == 0 {
			column1 = utf8.RuneCountInString(line) - utf8.RuneCountInString(strings.TrimLeftFunc(line, unicode.IsSpace))
		}
		if column2 == -1 {
			column2 = utf8.RuneCountInString(line)
		}
		syntax.StylizeRange("traceback.error_range",
			syntaxpkg.SyntaxPosition{Line: line1, Column: column1},
			syntaxpkg.SyntaxPosition{Line: line1, Column: column2},
			false)
	}
}

// tracebackFileExists mirrors os.path.exists.
//
//nolint:revive // Exported name is part of the public API.
func TracebackFileExists(filename string) bool {
	if filename == "" {
		return false
	}
	_, err := os.Stat(filename)
	return err == nil
}

// tracebackReadLines reads a file like linecache.getlines: universal newlines
// are normalized to "\n" and each line keeps its trailing newline. ok is false
// when the file cannot be read.
//
//nolint:revive // Exported name is part of the public API.
func TracebackReadLines(filename string) ([]string, bool) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, false
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return nil, true
	}
	lines := make([]string, 0, strings.Count(text, "\n")+1)
	for len(text) > 0 {
		index := strings.IndexByte(text, '\n')
		if index < 0 {
			lines = append(lines, text)
			break
		}
		lines = append(lines, text[:index+1])
		text = text[index+1:]
	}
	return lines, true
}

// tracebackLineRange is the inclusive line range rendered by tracebackSyntax.
// A zero Start or End means open in that direction.
//
//nolint:revive // Exported name is part of the public API.
type TracebackLineRange struct {
	Start int
	End   int
}

// tracebackStylizedRange is a style to apply to a code range.
type tracebackStylizedRange struct {
	Style       geometry.StyleType
	Start       syntaxpkg.SyntaxPosition
	End         syntaxpkg.SyntaxPosition
	StyleBefore bool
}

// tracebackSyntax renders a slice of source code with line numbers, syntax
// highlighting, indent guides and highlighted lines. It is the subset of
// rich.syntax.Syntax used by Traceback.
//
//nolint:revive // Exported name is part of the public API.
type TracebackSyntax struct {
	Code           string
	Lexer          string
	Theme          *TracebackTheme
	LineNumbers    bool
	StartLine      int
	LineRange      *TracebackLineRange
	HighlightLines map[int]bool
	CodeWidth      *int
	TabSize        int
	WordWrap       bool
	IndentGuides   bool

	stylizedRanges []tracebackStylizedRange
}

// StylizeRange adds a style to a range of code. Line numbers are 1-based and
// columns are 0-based. It mirrors Syntax.stylize_range.
func (s *TracebackSyntax) StylizeRange(style geometry.StyleType, start, end syntaxpkg.SyntaxPosition, styleBefore bool) {
	s.stylizedRanges = append(s.stylizedRanges, tracebackStylizedRange{
		Style:       style,
		Start:       start,
		End:         end,
		StyleBefore: styleBefore,
	})
}

// tracebackToken is a token produced by the built-in tokenizers.
//
//nolint:revive // Exported name is part of the public API.
type TracebackToken struct {
	Type string
	Text string
}

// numbersColumnWidth returns the width of the line numbers column.
func (s *TracebackSyntax) numbersColumnWidth() int {
	if !s.LineNumbers {
		return 0
	}
	return utf8.RuneCountInString(strconv.Itoa(s.StartLine+strings.Count(s.Code, "\n"))) + 2
}

// Measure implements [Measurable], mirroring Syntax.__rich_measure__.
func (s *TracebackSyntax) Measure(_ core.Console, _ geometry.ConsoleOptions) core.Measurement {
	numbersColumnWidth := s.numbersColumnWidth()
	if s.CodeWidth != nil {
		width := *s.CodeWidth + numbersColumnWidth + 1
		return core.Measurement{Minimum: numbersColumnWidth, Maximum: width}
	}
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(s.Code, "\r\n", "\n"), "\r", "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	} else if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	maxWidth := 0
	for _, line := range lines {
		if width := cells.CellLen(line); width > maxWidth {
			maxWidth = width
		}
	}
	width := numbersColumnWidth + maxWidth
	if s.LineNumbers {
		width++
	}
	return core.Measurement{Minimum: numbersColumnWidth, Maximum: width}
}

// Render implements [Renderable] for tracebackSyntax.
func (s *TracebackSyntax) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil {
		console = core.GetConsole()
	}
	theme := s.Theme
	if theme == nil {
		theme = GetTracebackTheme("")
	}
	baseStyle := theme.GetBackgroundStyle()
	transparent := baseStyle.TransparentBackground()
	tabSize := s.TabSize
	if tabSize <= 0 {
		tabSize = 4
	}
	numbersColumnWidth := s.numbersColumnWidth()
	codeWidth := s.codeWidth(options.MaxWidth, numbersColumnWidth)

	endsOnNL := strings.HasSuffix(s.Code, "\n")
	processed := s.Code
	if !endsOnNL {
		processed += "\n"
	}
	processed = TracebackExpandTabs(processed, tabSize)

	text := s.highlight(processed, theme)
	lines, lineOffset, ok := s.selectLines(text, endsOnNL)
	if !ok {
		return nil
	}
	if s.IndentGuides && !options.AsciiOnly() {
		lines = tracebackIndentGuides(lines, baseStyle, theme, tabSize)
	}

	renderOptions := options.UpdateWidth(codeWidth)
	newLine := core.Segment{Text: "\n"}
	linePointer := "❱ "
	if options.LegacyWindows {
		linePointer = "> "
	}
	backgroundStyle := baseStyle
	numberStyle, highlightNumberStyle := tracebackNumberStyles(console, baseStyle, transparent)

	out := make([]core.Segment, 0, len(lines)*8)
	lineNo := s.StartLine + lineOffset
	for _, line := range lines {
		wrappedLines := s.wrapLine(console, line, renderOptions, options.NoWrap, backgroundStyle, transparent)
		if s.LineNumbers {
			out = appendNumberedLines(out, wrappedLines, lineNo, numbersColumnWidth, s.HighlightLines[lineNo], linePointer, newLine, backgroundStyle, numberStyle, highlightNumberStyle)
		} else {
			out = appendPlainLines(out, wrappedLines, newLine)
		}
		lineNo++
	}
	return out
}

// codeWidth computes the width available to the source code.
func (s *TracebackSyntax) codeWidth(maxWidth, numbersColumnWidth int) int {
	var codeWidth int
	switch {
	case s.CodeWidth != nil:
		codeWidth = *s.CodeWidth
	case s.LineNumbers:
		codeWidth = maxWidth - numbersColumnWidth - 1
	default:
		codeWidth = maxWidth
	}
	if codeWidth < 0 {
		codeWidth = 0
	}
	return codeWidth
}

// selectLines returns the lines within LineRange and the number of leading
// lines skipped. ok is false when the line range starts past the end.
func (s *TracebackSyntax) selectLines(text *core.Text, endsOnNL bool) (lines []*core.Text, lineOffset int, ok bool) {
	lines = text.SplitLines(core.SplitOptions{AllowBlank: endsOnNL}).All()
	if s.LineRange == nil {
		return lines, 0, true
	}
	startLine, endLine := s.LineRange.Start, s.LineRange.End
	if startLine > 1 {
		lineOffset = startLine - 1
	}
	if lineOffset > len(lines) {
		return nil, 0, false
	}
	end := len(lines)
	if endLine != 0 && endLine < end {
		end = endLine
	}
	if end < lineOffset {
		end = lineOffset
	}
	return lines[lineOffset:end], lineOffset, true
}

// tracebackIndentGuides renders the indent guide characters on the lines.
func tracebackIndentGuides(lines []*core.Text, baseStyle stylepkg.Style, theme *TracebackTheme, tabSize int) []*core.Text {
	commentStyle := theme.GetStyleForToken("Token.Comment")
	dim := stylepkg.NewStyle(stylepkg.WithDim(true))
	italicFalse := stylepkg.NewStyle(stylepkg.WithItalic(false))
	guideBase := baseStyle.Add(&commentStyle).Add(&dim).Add(&baseStyle)
	guideStyle := guideBase.Add(&italicFalse)
	joined := core.NewText("\n").Join(lines...)
	indentSize := tabSize
	guided := joined.WithIndentGuides(core.IndentGuidesOptions{
		IndentSize: &indentSize,
		Style:      guideStyle,
	})
	return guided.Split("\n", core.SplitOptions{AllowBlank: true}).All()
}

// tracebackNumberStyles returns the styles of plain and highlighted line numbers.
func tracebackNumberStyles(console core.Console, baseStyle stylepkg.Style, transparent bool) (numberStyle, highlightNumberStyle stylepkg.Style) {
	if transparent {
		return stylepkg.NewStyle(stylepkg.WithDim(true)), stylepkg.NullStyle()
	}
	colorSystem := console.ColorSystem()
	if colorSystem == color.ColorSystemEightBit || colorSystem == color.ColorSystemTruecolor {
		return baseStyle, baseStyle
	}
	dim := stylepkg.NewStyle(stylepkg.WithDim(true))
	return baseStyle.Add(&dim), baseStyle
}

// wrapLine wraps a single source line to the render width.
func (s *TracebackSyntax) wrapLine(console core.Console, line *core.Text, renderOptions geometry.ConsoleOptions, noWrap *bool, backgroundStyle stylepkg.Style, transparent bool) [][]core.Segment {
	if s.WordWrap {
		justifyLeft := geometry.JustifyLeft
		wrapOptions := renderOptions.Update(geometry.WithOptionsHeight(nil), geometry.WithOptionsJustify(&justifyLeft))
		return console.RenderLines(line, &wrapOptions,
			core.WithRenderLinesStyle(backgroundStyle), core.WithRenderLinesPad(!transparent))
	}
	segments := line.RenderSegments(console, "")
	if noWrap != nil && *noWrap {
		return [][]core.Segment{segments}
	}
	return [][]core.Segment{core.AdjustLineLength(segments, renderOptions.MaxWidth,
		core.WithSegmentStyle(&backgroundStyle), core.WithSegmentPad(!transparent))}
}

// appendNumberedLines appends wrapped lines prefixed with line numbers.
func appendNumberedLines(out []core.Segment, wrappedLines [][]core.Segment, lineNo, numbersColumnWidth int, highlighted bool, linePointer string, newLine core.Segment, backgroundStyle, numberStyle, highlightNumberStyle stylepkg.Style) []core.Segment {
	leftPad := core.Segment{Text: strings.Repeat(" ", numbersColumnWidth) + " ", Style: &backgroundStyle}
	for index, wrappedLine := range wrappedLines {
		if index == 0 {
			out = append(out, numberedLinePrefix(lineNo, numbersColumnWidth, highlighted, linePointer, numberStyle, highlightNumberStyle)...)
		} else {
			out = append(out, leftPad)
		}
		out = append(out, wrappedLine...)
		out = append(out, newLine)
	}
	return out
}

// numberedLinePrefix returns the pointer and line number segments of a line.
func numberedLinePrefix(lineNo, numbersColumnWidth int, highlighted bool, linePointer string, numberStyle, highlightNumberStyle stylepkg.Style) []core.Segment {
	numberText := strconv.Itoa(lineNo)
	if padding := numbersColumnWidth - 2 - utf8.RuneCountInString(numberText); padding > 0 {
		numberText = strings.Repeat(" ", padding) + numberText
	}
	lineColumn := numberText + " "
	highlightStyle := highlightNumberStyle
	if highlighted {
		pointerStyle := stylepkg.NewStyle(stylepkg.WithColor("red"))
		return []core.Segment{
			{Text: linePointer, Style: &pointerStyle},
			{Text: lineColumn, Style: &highlightStyle},
		}
	}
	plainNumberStyle := numberStyle
	return []core.Segment{
		{Text: "  ", Style: &highlightStyle},
		{Text: lineColumn, Style: &plainNumberStyle},
	}
}

// appendPlainLines appends wrapped lines without line numbers.
func appendPlainLines(out []core.Segment, wrappedLines [][]core.Segment, newLine core.Segment) []core.Segment {
	for _, wrappedLine := range wrappedLines {
		out = append(out, wrappedLine...)
		out = append(out, newLine)
	}
	return out
}

// highlight tokenizes code and returns a Text with a span per token. Tokens
// before line_range.Start are included without styling and tokens after
// line_range.End are omitted, mirroring Syntax.highlight.
func (s *TracebackSyntax) highlight(code string, theme *TracebackTheme) *core.Text {
	baseStyle := theme.GetBackgroundStyle()
	justify := geometry.JustifyDefault
	if !baseStyle.TransparentBackground() {
		justify = geometry.JustifyLeft
	}
	tabSize := s.TabSize
	if tabSize <= 0 {
		tabSize = 4
	}
	noWrap := !s.WordWrap
	text := core.NewText("",
		core.WithTextStyle(baseStyle),
		core.WithTextJustify(justify),
		core.WithTextNoWrap(noWrap),
		core.WithTextTabSize(tabSize),
	)

	startLine, endLine := 0, 0
	if s.LineRange != nil {
		startLine, endLine = s.LineRange.Start, s.LineRange.End
	}
	lineStart := 0
	if startLine > 1 {
		lineStart = startLine - 1
	}

	tokens := TracebackTokenize(s.Lexer, code)
	pieces := make([]TracebackToken, 0, len(tokens)+8)
	for _, token := range tokens {
		remaining := token.Text
		for remaining != "" {
			if index := strings.IndexByte(remaining, '\n'); index >= 0 {
				pieces = append(pieces, TracebackToken{Type: token.Type, Text: remaining[:index+1]})
				remaining = remaining[index+1:]
			} else {
				pieces = append(pieces, TracebackToken{Type: token.Type, Text: remaining})
				remaining = ""
			}
		}
	}

	textTokens := make([]core.TextToken, 0, len(pieces))
	lineNo := 0
	for _, piece := range pieces {
		var style geometry.StyleType
		if lineNo >= lineStart {
			style = theme.GetStyleForToken(piece.Type)
		}
		textTokens = append(textTokens, core.TextToken{Text: piece.Text, Style: style})
		if strings.HasSuffix(piece.Text, "\n") {
			lineNo++
			if lineNo >= lineStart && endLine != 0 && lineNo >= endLine {
				break
			}
		}
	}
	text.AppendTokens(textTokens...)

	if len(s.stylizedRanges) > 0 {
		s.applyStylizedRanges(text)
	}
	return text
}

// applyStylizedRanges applies stylize_range ranges to the highlighted text,
// mirroring Syntax._apply_stylized_ranges.
func (s *TracebackSyntax) applyStylizedRanges(text *core.Text) {
	code := text.Plain()
	offsets := []int{0}
	runeIndex := 0
	for _, r := range code {
		if r == '\n' {
			offsets = append(offsets, runeIndex+1)
		}
		runeIndex++
	}
	offsets = append(offsets, text.Len()+1)
	for _, stylized := range s.stylizedRanges {
		start, startOK := TracebackCodeIndex(offsets, stylized.Start)
		end, endOK := TracebackCodeIndex(offsets, stylized.End)
		if startOK && endOK {
			if stylized.StyleBefore {
				text.StylizeBefore(stylized.Style, start, end)
			} else {
				text.Stylize(stylized.Style, start, end)
			}
		}
	}
}

// tracebackCodeIndex mirrors _get_code_index_for_syntax_position.
//
//nolint:revive // Exported name is part of the public API.
func TracebackCodeIndex(newlinesOffsets []int, position syntaxpkg.SyntaxPosition) (int, bool) {
	lineNumber := position.Line
	column := position.Column
	if lineNumber > len(newlinesOffsets) || len(newlinesOffsets) < lineNumber+1 {
		return 0, false
	}
	lineIndex := lineNumber - 1
	if lineIndex < 0 {
		return 0, false
	}
	lineLength := newlinesOffsets[lineIndex+1] - newlinesOffsets[lineIndex] - 1
	if column > lineLength {
		column = lineLength
	}
	if column < 0 {
		column = 0
	}
	return newlinesOffsets[lineIndex] + column, true
}

// tracebackExpandTabs mirrors Python's str.expandtabs.
//
//nolint:revive // Exported name is part of the public API.
func TracebackExpandTabs(text string, tabSize int) string {
	if tabSize <= 0 {
		tabSize = 8
	}
	if !strings.ContainsRune(text, '\t') {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text) + 8)
	column := 0
	for _, r := range text {
		switch r {
		case '\t':
			spaces := tabSize - column%tabSize
			builder.WriteString(strings.Repeat(" ", spaces))
			column += spaces
		case '\n', '\r':
			builder.WriteRune(r)
			column = 0
		default:
			builder.WriteRune(r)
			column++
		}
	}
	return builder.String()
}

// tracebackLexerExtensions maps a file extension to a lexer name. Python
// guesses a lexer with Pygments for other extensions; the Go port only knows
// Python and Go and falls back to plain text.
var tracebackLexerExtensions = map[string]string{
	"":     "text",
	".py":  "python",
	".pxd": "cython",
	".pyx": "cython",
	".pxi": "pyrex",
	".go":  "go",
}

// GuessLexer guesses a lexer name from a filename and source code. It mirrors
// Traceback._guess_lexer, returning "python" for Python files (and Python
// hashbangs), "go" for Go files, "cython"/"pyrex" for Cython files and "text"
// otherwise.
func GuessLexer(filename, code string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		firstLine := code
		if index := strings.IndexByte(code, '\n'); index >= 0 {
			firstLine = code[:index]
		}
		if strings.HasPrefix(firstLine, "#!") && strings.Contains(strings.ToLower(firstLine), "python") {
			return "python"
		}
	}
	if lexer, ok := tracebackLexerExtensions[ext]; ok {
		return lexer
	}
	return "text"
}

// _guess_lexer is the method form of [GuessLexer].
func (tb *Traceback) GuessLexer(filename, code string) string {
	return GuessLexer(filename, code)
}

// tracebackTokenize dispatches to the built-in tokenizers.
//
//nolint:revive // Exported name is part of the public API.
func TracebackTokenize(lexer, code string) []TracebackToken {
	switch lexer {
	case "python", "py", "py3", "cython", "pyrex":
		return tracebackTokenizePython(code)
	case "go", "golang":
		return tracebackTokenizeGo(code)
	default:
		return []TracebackToken{{Type: "Token.Text", Text: code}}
	}
}

var tracebackGoNamespaceKeywords = map[string]bool{"import": true, "package": true}

var tracebackGoDeclarationKeywords = map[string]bool{
	"var": true, "func": true, "struct": true, "type": true, "interface": true, "const": true,
}

var tracebackGoKeywords = map[string]bool{
	"break": true, "default": true, "select": true, "case": true, "defer": true, "go": true,
	"else": true, "goto": true, "switch": true, "fallthrough": true, "if": true, "range": true,
	"continue": true, "for": true, "return": true,
}

var tracebackGoConstants = map[string]bool{"true": true, "false": true, "iota": true, "nil": true}

var tracebackGoBuiltins = map[string]bool{
	"print": true, "println": true, "panic": true, "recover": true, "close": true, "complex": true,
	"real": true, "imag": true, "len": true, "cap": true, "append": true, "copy": true,
	"delete": true, "new": true, "make": true, "min": true, "max": true, "clear": true,
}

var tracebackGoTypes = map[string]bool{
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"float32": true, "float64": true, "map": true, "chan": true,
	"complex64": true, "complex128": true, "byte": true, "rune": true,
	"string": true, "bool": true, "error": true, "uintptr": true, "any": true, "comparable": true,
}

func tracebackGoIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func tracebackGoIdentContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// tracebackTokenizeGo tokenizes Go source following the rules of Pygments'
// GoLexer.
func tracebackTokenizeGo(code string) []TracebackToken {
	runes := []rune(code)
	tokens := make([]TracebackToken, 0, len(runes)/3+4)
	emit := func(typ string, start, end int) {
		tokens = append(tokens, TracebackToken{Type: typ, Text: string(runes[start:end])})
	}
	for i := 0; i < len(runes); {
		i = tracebackScanGoToken(runes, i, emit)
	}
	return tokens
}

// tracebackScanGoToken scans one Go token at i, emits it and returns the next
// index.
func tracebackScanGoToken(runes []rune, i int, emit func(typ string, start, end int)) int {
	n := len(runes)
	r := runes[i]
	switch {
	case r == '\n':
		emit("Token.Text.Whitespace", i, i+1)
		return i + 1
	case tracebackIsGoWhitespace(r):
		end := i + 1
		for end < n && tracebackIsGoWhitespace(runes[end]) {
			end++
		}
		emit("Token.Text.Whitespace", i, end)
		return end
	case r == '\\' && i+1 < n && runes[i+1] == '\n':
		emit("Token.Text", i, i+1)
		emit("Token.Text.Whitespace", i+1, i+2)
		return i + 2
	case r == '/' && i+1 < n && runes[i+1] == '/':
		end := i
		for end < n && runes[end] != '\n' {
			end++
		}
		emit("Token.Comment.Single", i, end)
		return end
	case r == '/' && i+1 < n && runes[i+1] == '*':
		return tracebackScanGoBlockComment(runes, i, emit)
	case tracebackGoIdentStart(r):
		return tracebackScanGoWord(runes, i, emit)
	case tracebackIsDecimalRune(r) || (r == '.' && i+1 < n && tracebackIsDecimalRune(runes[i+1])):
		if typ, end := tracebackScanGoNumber(runes, i); end > i {
			emit(typ, i, end)
			return end
		}
	case r == '\'':
		if end := tracebackScanGoCharLiteral(runes, i); end > i {
			emit("Token.Literal.String.Char", i, end)
			return end
		}
	case r == '`':
		end := i + 1
		for end < n && runes[end] != '`' {
			end++
		}
		if end < n {
			end++
		}
		emit("Token.Literal.String", i, end)
		return end
	case r == '"':
		return tracebackScanGoString(runes, i, emit)
	}
	return tracebackScanGoSymbol(runes, i, emit)
}

// tracebackIsGoWhitespace reports whether r is Go horizontal whitespace.
func tracebackIsGoWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\r' || r == '\f' || r == '\v'
}

// tracebackScanGoBlockComment scans a /* ... */ comment.
func tracebackScanGoBlockComment(runes []rune, i int, emit func(typ string, start, end int)) int {
	n := len(runes)
	start := i
	i += 2
	for i+1 < n && (runes[i] != '*' || runes[i+1] != '/') {
		i++
	}
	if i+1 < n {
		i += 2
	} else {
		i = n
	}
	emit("Token.Comment.Multiline", start, i)
	return i
}

// tracebackScanGoWord scans an identifier or keyword.
func tracebackScanGoWord(runes []rune, i int, emit func(typ string, start, end int)) int {
	n := len(runes)
	end := i + 1
	for end < n && tracebackGoIdentContinue(runes[end]) {
		end++
	}
	word := string(runes[i:end])
	switch {
	case tracebackGoNamespaceKeywords[word]:
		emit("Token.Keyword.Namespace", i, end)
	case tracebackGoDeclarationKeywords[word]:
		emit("Token.Keyword.Declaration", i, end)
	case tracebackGoKeywords[word]:
		emit("Token.Keyword", i, end)
	case tracebackGoConstants[word]:
		emit("Token.Keyword.Constant", i, end)
	case tracebackGoBuiltins[word] && end < n && runes[end] == '(':
		emit("Token.Name.Builtin", i, end)
		emit("Token.Punctuation", end, end+1)
		return end + 1
	case tracebackGoTypes[word]:
		emit("Token.Keyword.Type", i, end)
	default:
		emit("Token.Name.Other", i, end)
	}
	return end
}

// tracebackScanGoString scans an interpreted string literal.
func tracebackScanGoString(runes []rune, i int, emit func(typ string, start, end int)) int {
	n := len(runes)
	start := i
	i++
	for i < n && runes[i] != '"' && runes[i] != '\n' {
		if runes[i] == '\\' && i+1 < n {
			i += 2
		} else {
			i++
		}
	}
	if i < n && runes[i] == '"' {
		i++
	}
	emit("Token.Literal.String", start, i)
	return i
}

// tracebackScanGoSymbol scans an operator, punctuation mark or invalid rune.
func tracebackScanGoSymbol(runes []rune, i int, emit func(typ string, start, end int)) int {
	if opLen := tracebackGoOperatorLen(runes, i); opLen > 0 {
		emit("Token.Operator", i, i+opLen)
		return i + opLen
	}
	if punctLen := tracebackGoPunctuationLen(runes, i); punctLen > 0 {
		emit("Token.Punctuation", i, i+punctLen)
		return i + punctLen
	}
	emit("Token.Error", i, i+1)
	return i + 1
}

var tracebackGoOperators = []string{
	"<<=", ">>=", "<<", ">>", "<=", ">=", "&^=", "&^", "+=", "-=", "*=", "/=", "%=",
	"&=", "|=", "^=", "&&", "||", "<-", "++", "--", "==", "!=", ":=",
}

func tracebackGoOperatorLen(runes []rune, i int) int {
	for _, op := range tracebackGoOperators {
		if tracebackHasRunePrefix(runes, i, op) {
			return len([]rune(op))
		}
	}
	switch runes[i] {
	case '+', '-', '*', '/', '%', '&', '!', '=', '<', '>', '|', '^':
		return 1
	}
	return 0
}

func tracebackGoPunctuationLen(runes []rune, i int) int {
	if tracebackHasRunePrefix(runes, i, "...") {
		return 3
	}
	switch runes[i] {
	case '(', ')', '[', ']', '{', '}', '.', ',', ';', ':', '~':
		return 1
	}
	return 0
}

func tracebackHasRunePrefix(runes []rune, i int, prefix string) bool {
	prefixRunes := []rune(prefix)
	if i+len(prefixRunes) > len(runes) {
		return false
	}
	for offset, r := range prefixRunes {
		if runes[i+offset] != r {
			return false
		}
	}
	return true
}

func tracebackIsDecimalRune(r rune) bool { return r >= '0' && r <= '9' }

func tracebackIsHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// tracebackScanGoDigits scans digits matching Pygments' \d(_?\d)* style.
func tracebackScanGoDigits(runes []rune, i int, pred func(rune) bool) int {
	n := len(runes)
	if i >= n || !pred(runes[i]) {
		return i
	}
	i++
	for i < n {
		if pred(runes[i]) {
			i++
			continue
		}
		if runes[i] == '_' && i+1 < n && pred(runes[i+1]) {
			i += 2
			continue
		}
		break
	}
	return i
}

// tracebackScanGoExponent scans [eE][+-]?\d(_?\d)*.
func tracebackScanGoExponent(runes []rune, i int) int {
	n := len(runes)
	if i >= n || (runes[i] != 'e' && runes[i] != 'E') {
		return i
	}
	j := i + 1
	if j < n && (runes[j] == '+' || runes[j] == '-') {
		j++
	}
	k := tracebackScanGoDigits(runes, j, tracebackIsDecimalRune)
	if k == j {
		return i
	}
	return k
}

// tracebackScanGoNumber scans a Go numeric literal.
func tracebackScanGoNumber(runes []rune, i int) (string, int) {
	n := len(runes)
	if runes[i] == '0' && i+1 < n {
		switch runes[i+1] {
		case 'x', 'X':
			j := tracebackScanGoDigits(runes, i+2, tracebackIsHexRune)
			if j > i+2 {
				return "Token.Literal.Number.Hex", j
			}
		case 'b', 'B':
			j := tracebackScanGoDigits(runes, i+2, func(r rune) bool { return r == '0' || r == '1' })
			if j > i+2 {
				return "Token.Literal.Number.Bin", j
			}
		case 'o', 'O':
			j := tracebackScanGoDigits(runes, i+2, func(r rune) bool { return r >= '0' && r <= '7' })
			if j > i+2 {
				return "Token.Literal.Number.Oct", j
			}
		default:
			if runes[i+1] >= '0' && runes[i+1] <= '7' {
				j := tracebackScanGoDigits(runes, i+1, func(r rune) bool { return r >= '0' && r <= '7' })
				return "Token.Literal.Number.Oct", j
			}
		}
	}
	if runes[i] == '.' {
		j := tracebackScanGoDigits(runes, i+1, tracebackIsDecimalRune)
		if k := tracebackScanGoExponent(runes, j); k > j {
			j = k
		}
		if j < n && runes[j] == 'i' {
			j++
			return "Token.Literal.Number", j
		}
		return tracebackNumberFloatToken, j
	}
	j := tracebackScanGoDigits(runes, i, tracebackIsDecimalRune)
	if runes[i] == '0' && i+1 < n && runes[i+1] >= '0' && runes[i+1] <= '9' {
		// Decimal literals don't start with a zero; Pygments matches just "0".
		j = i + 1
	}
	isFloat := false
	if j < n && runes[j] == '.' {
		j++
		j = tracebackScanGoDigits(runes, j, tracebackIsDecimalRune)
		if k := tracebackScanGoExponent(runes, j); k > j {
			j = k
		}
		isFloat = true
	} else if k := tracebackScanGoExponent(runes, j); k > j {
		j = k
		isFloat = true
	}
	if j < n && runes[j] == 'i' {
		return "Token.Literal.Number", j + 1
	}
	if isFloat {
		return tracebackNumberFloatToken, j
	}
	return "Token.Literal.Number.Integer", j
}

// tracebackScanGoCharLiteral scans a Go rune literal, returning the end index
// or i when there is no valid literal.
func tracebackScanGoCharLiteral(runes []rune, i int) int {
	n := len(runes)
	if i >= n || runes[i] != '\'' {
		return i
	}
	j := i + 1
	if j < n && runes[j] == '\\' {
		j++
		if j >= n {
			return i
		}
		switch c := runes[j]; {
		case strings.ContainsRune("'\"\\abfnrtv", c):
			j++
		case c == 'x':
			j += 1 + 2
		case c >= '0' && c <= '7':
			j++
			count := 0
			for j < n && count < 2 && runes[j] >= '0' && runes[j] <= '7' {
				j++
				count++
			}
		case c == 'u':
			j += 1 + 4
		case c == 'U':
			j += 1 + 8
		default:
			return i
		}
	} else {
		if j >= n || runes[j] == '\\' || runes[j] == '\'' || runes[j] == '\n' {
			return i
		}
		j++
	}
	if j < n && runes[j] == '\'' {
		return j + 1
	}
	return i
}

type tracebackPyState int

const (
	tracebackPyStateRoot tracebackPyState = iota
	tracebackPyStateFuncName
	tracebackPyStateClassName
	tracebackPyStateImport
	tracebackPyStateFromImport
)

var tracebackPyKeywords = map[string]bool{
	"assert": true, "async": true, "await": true, "break": true, "continue": true, "del": true,
	"elif": true, "else": true, "except": true, "finally": true, "for": true, "global": true,
	"if": true, "lambda": true, "pass": true, "raise": true, "nonlocal": true, "return": true,
	"try": true, "while": true, "yield": true, "as": true, "with": true,
}

var tracebackPyConstants = map[string]bool{"True": true, "False": true, tracebackNone: true}

var tracebackPyOperatorWords = map[string]bool{"in": true, "is": true, "and": true, "or": true, "not": true}

var tracebackPyPseudo = map[string]bool{"self": true, "Ellipsis": true, "NotImplemented": true, "cls": true}

var tracebackPyLowerKeywords = map[string]bool{
	"and": true, "as": true, "assert": true, "async": true, "await": true, "break": true,
	"class": true, "continue": true, "def": true, "del": true, "elif": true, "else": true,
	"except": true, "finally": true, "for": true, "from": true, "global": true, "if": true,
	"import": true, "in": true, "is": true, "lambda": true, "nonlocal": true, "not": true,
	"or": true, "pass": true, "raise": true, "return": true, "try": true, "while": true,
	"with": true, "yield": true,
}

var (
	tracebackPyBuiltinSet   map[string]bool
	tracebackPyExceptionSet map[string]bool
	tracebackPyMagicFuncSet map[string]bool
	tracebackPyMagicVarSet  map[string]bool
)

func init() {
	build := func(names []string) map[string]bool {
		set := make(map[string]bool, len(names))
		for _, name := range names {
			set[name] = true
		}
		return set
	}
	tracebackPyBuiltinSet = build(pythonBuiltins)
	tracebackPyExceptionSet = build(pythonExceptions)
	tracebackPyMagicFuncSet = build(pythonMagicFuncs)
	tracebackPyMagicVarSet = build(pythonMagicVars)
}

func tracebackPyIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func tracebackPyIdentContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func tracebackPyScanIdent(runes []rune, i int) int {
	n := len(runes)
	i++
	for i < n && tracebackPyIdentContinue(runes[i]) {
		i++
	}
	return i
}

func tracebackPyIsQuote(r rune) bool { return r == '\'' || r == '"' }

// tracebackPyFindTripleEnd finds the end of a triple-quoted string, returning
// the index just after the closing delimiter or -1.
func tracebackPyFindTripleEnd(runes []rune, start int, delim string) int {
	n := len(runes)
	for k := start; k < n; k++ {
		if runes[k] == '\\' {
			k++
			continue
		}
		if tracebackHasRunePrefix(runes, k, delim) {
			return k + len([]rune(delim))
		}
	}
	return -1
}

// tracebackPyEscapeEnd returns the index after an escape sequence.
func tracebackPyEscapeEnd(content []rune, i int) int {
	n := len(content)
	if i+1 >= n {
		return i + 1
	}
	c := content[i+1]
	switch {
	case strings.ContainsRune(`\abfnrtv"'`, c):
		return i + 2
	case c == '\n':
		return i + 2
	case c == 'x':
		if i+4 <= n {
			return i + 4
		}
		return n
	case c >= '0' && c <= '7':
		j := i + 2
		count := 0
		for j < n && count < 2 && content[j] >= '0' && content[j] <= '7' {
			j++
			count++
		}
		return j
	case c == 'u':
		if i+6 <= n {
			return i + 6
		}
		return n
	case c == 'U':
		if i+10 <= n {
			return i + 10
		}
		return n
	case c == 'N':
		if i+2 < n && content[i+2] == '{' {
			for j := i + 3; j < n; j++ {
				if content[j] == '}' {
					return j + 1
				}
			}
			return n
		}
		return i + 2
	default:
		return i + 2
	}
}

// tracebackPySplitStringContent splits the content of a string literal into
// tokens the way Pygments does (chunks, escapes, quotes, interpolation).
func tracebackPySplitStringContent(content []rune, tokType string, isRaw, isF bool) []TracebackToken {
	if isF {
		return tracebackPySplitFStringContent(content, tokType)
	}
	return tracebackPySplitPlainStringContent(content, tokType, isRaw)
}

// tracebackPySplitFStringContent splits the content of an f-string.
func tracebackPySplitFStringContent(content []rune, tokType string) []TracebackToken {
	n := len(content)
	tokens := make([]TracebackToken, 0, len(content)/2+2)
	emit := func(typ, text string) {
		tokens = append(tokens, TracebackToken{Type: typ, Text: text})
	}
	for i := 0; i < n; {
		switch content[i] {
		case '{':
			tokens, i = tracebackPyScanInterpolation(content, i, tokens)
		case '}':
			if i+1 < n && content[i+1] == '}' {
				emit("Token.Literal.String.Escape", "}}")
				i += 2
			} else {
				emit("Token.Literal.String.Interpol", "}")
				i++
			}
		case '\n':
			emit(tokType, "\n")
			i++
		case '\\':
			end := tracebackPyEscapeEnd(content, i)
			emit("Token.Literal.String.Escape", string(content[i:end]))
			i = end
		case '\'', '"':
			emit(tokType, string(content[i]))
			i++
		default:
			start := i
			for i < n && !tracebackPyFStringStop(content[i]) {
				i++
			}
			if i > start {
				emit(tokType, string(content[start:i]))
			}
		}
	}
	return tokens
}

// tracebackPyFStringStop reports whether r ends a plain chunk of an f-string.
func tracebackPyFStringStop(r rune) bool {
	return r == '\n' || r == '\\' || r == '\'' || r == '"' || r == '{' || r == '}'
}

// tracebackPyScanInterpolation scans a {...} replacement field of an f-string.
func tracebackPyScanInterpolation(content []rune, i int, tokens []TracebackToken) ([]TracebackToken, int) {
	n := len(content)
	if i+1 < n && content[i+1] == '{' {
		tokens = append(tokens, TracebackToken{Type: "Token.Literal.String.Escape", Text: "{{"})
		return tokens, i + 2
	}
	tokens = append(tokens, TracebackToken{Type: "Token.Literal.String.Interpol", Text: "{"})
	depth := 1
	j := i + 1
	for j < n && depth > 0 {
		switch content[j] {
		case '{':
			depth++
		case '}':
			depth--
		}
		if depth == 0 {
			break
		}
		j++
	}
	if j > i+1 {
		tokens = append(tokens, tracebackTokenizePython(string(content[i+1:j]))...)
	}
	if j < n {
		tokens = append(tokens, TracebackToken{Type: "Token.Literal.String.Interpol", Text: "}"})
		return tokens, j + 1
	}
	return tokens, n
}

// tracebackPySplitPlainStringContent splits the content of a plain string.
func tracebackPySplitPlainStringContent(content []rune, tokType string, isRaw bool) []TracebackToken {
	n := len(content)
	tokens := make([]TracebackToken, 0, len(content)/2+2)
	emit := func(typ, text string) {
		tokens = append(tokens, TracebackToken{Type: typ, Text: text})
	}
	for i := 0; i < n; {
		r := content[i]
		switch r {
		case '\n':
			emit(tokType, "\n")
			i++
		case '\\':
			if isRaw {
				emit(tokType, "\\")
				i++
				if i < n {
					emit(tokType, string(content[i]))
					i++
				}
				continue
			}
			end := tracebackPyEscapeEnd(content, i)
			emit("Token.Literal.String.Escape", string(content[i:end]))
			i = end
		case '\'', '"':
			emit(tokType, string(r))
			i++
		case '%':
			emit(tokType, "%")
			i++
		case '{':
			if i+1 < n && content[i+1] == '{' {
				emit(tokType, "{{")
				i += 2
			} else {
				emit(tokType, "{")
				i++
			}
		default:
			start := i
			for i < n && !tracebackPyPlainStringStop(content[i]) {
				i++
			}
			if i > start {
				emit(tokType, string(content[start:i]))
			}
		}
	}
	return tokens
}

// tracebackPyPlainStringStop reports whether r ends a plain chunk of a string.
func tracebackPyPlainStringStop(r rune) bool {
	return r == '\n' || r == '\\' || r == '\'' || r == '"' || r == '%' || r == '{'
}

// tracebackPyScanString tries to scan a Python string literal at i.
func tracebackPyScanString(runes []rune, i int) ([]TracebackToken, int, bool) {
	n := len(runes)
	prefix := ""
	quotePos := i
	if i+2 < n {
		candidate := strings.ToLower(string(runes[i : i+2]))
		switch candidate {
		case "rb", "br", "rf", "fr", "rt", "tr":
			if tracebackPyIsQuote(runes[i+2]) {
				prefix = string(runes[i : i+2])
				quotePos = i + 2
			}
		}
	}
	if prefix == "" && i < n && tracebackPyIsQuote(runes[i]) {
		quotePos = i
	}
	if prefix == "" && i+1 < n && strings.ContainsRune("rRuUbBfFtT", runes[i]) && tracebackPyIsQuote(runes[i+1]) {
		prefix = string(runes[i : i+1])
		quotePos = i + 1
	}
	if quotePos >= n || !tracebackPyIsQuote(runes[quotePos]) {
		return nil, i, false
	}
	quote := runes[quotePos]
	triple := quotePos+2 < n && runes[quotePos+1] == quote && runes[quotePos+2] == quote
	delim := string(quote)
	if triple {
		delim = strings.Repeat(delim, 3)
	}
	delimLen := len([]rune(delim))
	lowerPrefix := strings.ToLower(prefix)
	isRaw := strings.ContainsRune(lowerPrefix, 'r')
	isF := strings.ContainsRune(lowerPrefix, 'f') || strings.ContainsRune(lowerPrefix, 't')
	tokType := "Token.Literal.String.Double"
	if quote == '\'' {
		tokType = "Token.Literal.String.Single"
	}
	tokens := make([]TracebackToken, 0, 6)
	if prefix != "" {
		tokens = append(tokens, TracebackToken{Type: "Token.Literal.String.Affix", Text: prefix})
	}
	contentStart := quotePos + delimLen
	end := -1
	for k := contentStart; k < n; k++ {
		if runes[k] == '\\' {
			k++
			continue
		}
		if tracebackHasRunePrefix(runes, k, delim) {
			end = k
			break
		}
		if !triple && runes[k] == '\n' {
			break
		}
	}
	if end < 0 {
		// Unterminated string: consume the rest of the line.
		e := contentStart
		for e < n && runes[e] != '\n' {
			e++
		}
		if e > contentStart {
			tokens = append(tokens, TracebackToken{Type: tokType, Text: string(runes[quotePos:e])})
		}
		return tokens, e, true
	}
	tokens = append(tokens, TracebackToken{Type: tokType, Text: string(runes[quotePos : quotePos+delimLen])})
	tokens = append(tokens, tracebackPySplitStringContent(runes[contentStart:end], tokType, isRaw, isF)...)
	tokens = append(tokens, TracebackToken{Type: tokType, Text: string(runes[end : end+delimLen])})
	return tokens, end + delimLen, true
}

// tracebackPyScanUnderscoreDigits scans digits matching \d(_?\d)*.
func tracebackPyScanUnderscoreDigits(runes []rune, i int, pred func(rune) bool, allowLeadingUnderscore bool) int {
	n := len(runes)
	j := i
	if allowLeadingUnderscore && j < n && runes[j] == '_' {
		j++
	}
	if j >= n || !pred(runes[j]) {
		return i
	}
	j++
	for j < n {
		if pred(runes[j]) {
			j++
			continue
		}
		if runes[j] == '_' && j+1 < n && pred(runes[j+1]) {
			j += 2
			continue
		}
		break
	}
	return j
}

// tracebackPyScanExponent scans [eE][+-]?\d(_?\d)*.
func tracebackPyScanExponent(runes []rune, i int) int {
	n := len(runes)
	if i >= n || (runes[i] != 'e' && runes[i] != 'E') {
		return i
	}
	j := i + 1
	if j < n && (runes[j] == '+' || runes[j] == '-') {
		j++
	}
	k := tracebackPyScanUnderscoreDigits(runes, j, tracebackIsDecimalRune, false)
	if k == j {
		return i
	}
	return k
}

// tracebackPyScanNumber scans a Python numeric literal.
func tracebackPyScanNumber(runes []rune, i int) (string, int) {
	n := len(runes)
	if runes[i] == '.' {
		k := tracebackPyScanUnderscoreDigits(runes, i+1, tracebackIsDecimalRune, false)
		if e := tracebackPyScanExponent(runes, k); e > k {
			k = e
		}
		return tracebackNumberFloatToken, k
	}
	if runes[i] == '0' && i+1 < n {
		switch runes[i+1] {
		case 'x', 'X':
			j := tracebackPyScanUnderscoreDigits(runes, i+2, tracebackIsHexRune, true)
			if j > i+2 {
				return "Token.Literal.Number.Hex", j
			}
		case 'b', 'B':
			j := tracebackPyScanUnderscoreDigits(runes, i+2, func(r rune) bool { return r == '0' || r == '1' }, true)
			if j > i+2 {
				return "Token.Literal.Number.Bin", j
			}
		case 'o', 'O':
			j := tracebackPyScanUnderscoreDigits(runes, i+2, func(r rune) bool { return r >= '0' && r <= '7' }, true)
			if j > i+2 {
				return "Token.Literal.Number.Oct", j
			}
		}
	}
	j := tracebackPyScanUnderscoreDigits(runes, i, tracebackIsDecimalRune, false)
	if j < n && runes[j] == '.' {
		k := tracebackPyScanUnderscoreDigits(runes, j+1, tracebackIsDecimalRune, false)
		if e := tracebackPyScanExponent(runes, k); e > k {
			k = e
		}
		return tracebackNumberFloatToken, k
	}
	if k := tracebackPyScanExponent(runes, j); k > j {
		if k < n && runes[k] == 'j' {
			k++
		}
		return tracebackNumberFloatToken, k
	}
	return "Token.Literal.Number.Integer", j
}

// tracebackPyClassifyWord classifies an identifier in expression context.
func tracebackPyClassifyWord(word string, prevRune rune) string {
	switch {
	case tracebackPyKeywords[word]:
		return "Token.Keyword"
	case tracebackPyConstants[word]:
		return "Token.Keyword.Constant"
	case tracebackPyOperatorWords[word]:
		return "Token.Operator.Word"
	}
	if prevRune != '.' {
		if tracebackPyBuiltinSet[word] {
			return "Token.Name.Builtin"
		}
		if tracebackPyPseudo[word] {
			return "Token.Name.Builtin.Pseudo"
		}
		if tracebackPyExceptionSet[word] {
			return "Token.Name.Exception"
		}
	}
	if tracebackPyMagicVarSet[word] {
		return "Token.Name.Variable.Magic"
	}
	return "Token.Name"
}

// tracebackPySoftKeywordOK reports whether match/case at i is a soft keyword.
func tracebackPySoftKeywordOK(runes []rune, i int) bool {
	n := len(runes)
	j := i
	for j < n && (runes[j] == ' ' || runes[j] == '\t') {
		j++
	}
	if j < n {
		if strings.ContainsRune(":,;=^&|@~)]}", runes[j]) {
			return false
		}
		if tracebackPyIdentStart(runes[j]) {
			k := tracebackPyScanIdent(runes, j)
			if tracebackPyLowerKeywords[string(runes[j:k])] {
				return false
			}
		}
	}
	return true
}

var tracebackPyMultiOperators = []string{"!=", "==", "<<", ">>", ":="}

func tracebackPyOperatorLen(runes []rune, i int) int {
	for _, op := range tracebackPyMultiOperators {
		if tracebackHasRunePrefix(runes, i, op) {
			return len(op)
		}
	}
	switch runes[i] {
	case '-', '~', '+', '/', '*', '%', '=', '<', '>', '&', '^', '|', '.':
		return 1
	}
	return 0
}

// tracebackPyLexer holds the scanning state of the Python tokenizer.
type tracebackPyLexer struct {
	runes       []rune
	n           int
	tokens      []TracebackToken
	state       tracebackPyState
	atLineStart bool
	stmtStart   bool
	prevRune    rune
	i           int
}

// emit appends a token of the given type and text.
func (l *tracebackPyLexer) emit(typ, text string) {
	l.tokens = append(l.tokens, TracebackToken{Type: typ, Text: text})
}

// tracebackTokenizePython tokenizes Python source following the rules of
// Pygments' PythonLexer for the common constructs (keywords, builtins,
// strings, numbers, comments, decorators, imports and function/class names).
func tracebackTokenizePython(code string) []TracebackToken {
	runes := []rune(code)
	lexer := &tracebackPyLexer{
		runes:       runes,
		n:           len(runes),
		tokens:      make([]TracebackToken, 0, len(runes)/3+8),
		atLineStart: true,
		stmtStart:   true,
	}
	for lexer.i < lexer.n {
		if lexer.state == tracebackPyStateRoot {
			lexer.scanRoot()
		} else {
			lexer.scanState()
		}
	}
	return lexer.tokens
}

// scanState scans one token while in a non-root state.
func (l *tracebackPyLexer) scanState() {
	switch l.state {
	case tracebackPyStateFuncName:
		l.scanFuncName()
	case tracebackPyStateClassName:
		l.scanClassName()
	case tracebackPyStateImport:
		l.scanImportState()
	case tracebackPyStateFromImport:
		l.scanFromImportState()
	case tracebackPyStateRoot:
		// Root state is handled by scanRoot.
	default:
		l.state = tracebackPyStateRoot
	}
}

// scanFuncName scans the function name after a def keyword.
func (l *tracebackPyLexer) scanFuncName() {
	if !tracebackPyIdentStart(l.runes[l.i]) {
		l.state = tracebackPyStateRoot
		return
	}
	start := l.i
	l.i = tracebackPyScanIdent(l.runes, l.i)
	word := string(l.runes[start:l.i])
	if tracebackPyMagicFuncSet[word] {
		l.emit("Token.Name.Function.Magic", word)
	} else {
		l.emit("Token.Name.Function", word)
	}
	l.state = tracebackPyStateRoot
	l.atLineStart = false
	l.prevRune = l.runes[l.i-1]
}

// scanClassName scans the class name after a class keyword.
func (l *tracebackPyLexer) scanClassName() {
	if !tracebackPyIdentStart(l.runes[l.i]) {
		l.state = tracebackPyStateRoot
		return
	}
	start := l.i
	l.i = tracebackPyScanIdent(l.runes, l.i)
	l.emit("Token.Name.Class", string(l.runes[start:l.i]))
	l.state = tracebackPyStateRoot
	l.atLineStart = false
	l.prevRune = l.runes[l.i-1]
}

// scanImportState scans the module path of an import statement.
func (l *tracebackPyLexer) scanImportState() {
	r := l.runes[l.i]
	switch {
	case r == ' ' || r == '\t':
		j := tracebackPySkipSpaces(l.runes, l.i)
		if tracebackPyHasWordAt(l.runes, j, "as") {
			l.emit("Token.Text.Whitespace", string(l.runes[l.i:j]))
			l.emit("Token.Keyword", "as")
			k := tracebackPySkipSpaces(l.runes, j+2)
			if k > j+2 {
				l.emit("Token.Text.Whitespace", string(l.runes[j+2:k]))
			}
			l.i = k
			l.prevRune = 's'
			return
		}
	case r == '.':
		l.emit("Token.Name.Namespace", ".")
		l.i++
		l.prevRune = '.'
		return
	case tracebackPyIdentStart(r):
		start := l.i
		l.i = tracebackPyScanIdent(l.runes, l.i)
		l.emit("Token.Name.Namespace", string(l.runes[start:l.i]))
		l.prevRune = l.runes[l.i-1]
		return
	case r == ',':
		l.emit("Token.Operator", ",")
		l.i++
		start := l.i
		l.i = tracebackPySkipSpaces(l.runes, l.i)
		if l.i > start {
			l.emit("Token.Text.Whitespace", string(l.runes[start:l.i]))
		}
		l.prevRune = ','
		return
	}
	l.state = tracebackPyStateRoot
}

// scanFromImportState scans the module path of a from ... import statement.
func (l *tracebackPyLexer) scanFromImportState() {
	r := l.runes[l.i]
	switch {
	case r == ' ' || r == '\t':
		j := tracebackPySkipSpaces(l.runes, l.i)
		end := j + len("import")
		if end <= l.n && string(l.runes[j:end]) == "import" && (end == l.n || !tracebackPyIdentContinue(l.runes[end])) {
			l.emit("Token.Text.Whitespace", string(l.runes[l.i:j]))
			l.emit("Token.Keyword.Namespace", "import")
			l.i = end
			l.state = tracebackPyStateRoot
			l.prevRune = 't'
			return
		}
	case r == '.':
		l.emit("Token.Name.Namespace", ".")
		l.i++
		l.prevRune = '.'
		return
	case tracebackPyIdentStart(r):
		start := l.i
		l.i = tracebackPyScanIdent(l.runes, l.i)
		word := string(l.runes[start:l.i])
		if word == tracebackNone {
			l.emit("Token.Keyword.Constant", word)
			l.state = tracebackPyStateRoot
		} else {
			l.emit("Token.Name.Namespace", word)
		}
		l.prevRune = l.runes[l.i-1]
		return
	}
	l.state = tracebackPyStateRoot
}

// scanRoot scans one token in the root state.
func (l *tracebackPyLexer) scanRoot() {
	if l.scanRootLineBreak() {
		return
	}
	if l.atLineStart && l.scanRootLineStart() {
		return
	}
	if l.scanRootToken() {
		return
	}
	l.emit("Token.Error", string(l.runes[l.i]))
	l.prevRune = l.runes[l.i]
	l.i++
}

// scanRootLineBreak scans a newline or carriage return in the root state.
func (l *tracebackPyLexer) scanRootLineBreak() bool {
	switch l.runes[l.i] {
	case '\n':
		l.emit("Token.Text.Whitespace", "\n")
		l.i++
		l.atLineStart = true
		l.stmtStart = true
		l.prevRune = '\n'
		return true
	case '\r':
		l.emit("Token.Text.Whitespace", "\r")
		l.i++
		return true
	}
	return false
}

// scanRootLineStart handles indentation and docstrings at the start of a line.
// It returns true when the rune was consumed.
func (l *tracebackPyLexer) scanRootLineStart() bool {
	runes := l.runes
	i := l.i
	j := tracebackPySkipSpaces(runes, i)
	k := j
	for k < l.n && k-j < 2 && strings.ContainsRune("rRuUbB", runes[k]) {
		k++
	}
	if l.scanRootDocstring(i, j, k) {
		return true
	}
	if runes[i] == ' ' || runes[i] == '\t' {
		l.i = tracebackPySkipSpaces(runes, i)
		l.emit("Token.Text", string(runes[i:l.i]))
		l.atLineStart = false
		return true
	}
	l.atLineStart = false
	return false
}

// scanRootDocstring scans a triple-quoted docstring starting at k, with
// indentation runes[i:j] and optional string prefix runes[j:k].
func (l *tracebackPyLexer) scanRootDocstring(i, j, k int) bool {
	if k+3 > l.n {
		return false
	}
	delim := string(l.runes[k : k+3])
	if delim != `"""` && delim != `'''` {
		return false
	}
	end := tracebackPyFindTripleEnd(l.runes, k+3, delim)
	if end <= 0 {
		return false
	}
	if j > i {
		l.emit("Token.Text.Whitespace", string(l.runes[i:j]))
	}
	if k > j {
		l.emit("Token.Literal.String.Affix", string(l.runes[j:k]))
	}
	l.emit("Token.Literal.String.Doc", string(l.runes[k:end]))
	l.i = end
	l.atLineStart = false
	l.stmtStart = false
	l.prevRune = 0
	return true
}

// scanRootToken scans a token in the root state, returning false when the
// rune is not recognized.
func (l *tracebackPyLexer) scanRootToken() bool {
	r := l.runes[l.i]
	switch r {
	case '#':
		l.scanComment()
		return true
	case '\\':
		l.scanBackslash()
		return true
	case ' ', '\t':
		l.scanRootWhitespace()
		return true
	case '@':
		l.scanDecorator()
		return true
	}
	if l.scanString() {
		return true
	}
	if (tracebackIsDecimalRune(r) || (r == '.' && l.i+1 < l.n && tracebackIsDecimalRune(l.runes[l.i+1]))) && l.scanNumber() {
		return true
	}
	if tracebackPyIdentStart(r) {
		l.scanIdentifier()
		return true
	}
	if l.scanOperator() {
		return true
	}
	if strings.ContainsRune("[]{}:(),;", r) {
		l.emit("Token.Punctuation", string(r))
		l.i++
		l.prevRune = r
		l.atLineStart = false
		l.stmtStart = false
		return true
	}
	return false
}

// scanComment scans a comment up to the end of the line.
func (l *tracebackPyLexer) scanComment() {
	start := l.i
	for l.i < l.n && l.runes[l.i] != '\n' {
		l.i++
	}
	typ := "Token.Comment.Single"
	if start == 0 && l.i-start >= 2 && l.runes[start+1] == '!' {
		typ = "Token.Comment.Hashbang"
	}
	l.emit(typ, string(l.runes[start:l.i]))
	l.prevRune = l.runes[l.i-1]
}

// scanBackslash scans a line continuation or a stray backslash.
func (l *tracebackPyLexer) scanBackslash() {
	if l.i+1 < l.n && l.runes[l.i+1] == '\n' {
		l.emit("Token.Text", "\\\n")
		l.i += 2
		l.atLineStart = true
		l.stmtStart = true
		return
	}
	l.emit("Token.Text", "\\")
	l.i++
	l.prevRune = '\\'
}

// scanRootWhitespace scans horizontal whitespace in the root state.
func (l *tracebackPyLexer) scanRootWhitespace() {
	start := l.i
	l.i = tracebackPySkipSpaces(l.runes, l.i)
	l.emit("Token.Text", string(l.runes[start:l.i]))
	l.prevRune = ' '
}

// scanString scans a string literal in the root state.
func (l *tracebackPyLexer) scanString() bool {
	strTokens, next, ok := tracebackPyScanString(l.runes, l.i)
	if !ok {
		return false
	}
	l.tokens = append(l.tokens, strTokens...)
	l.i = next
	l.atLineStart = false
	l.stmtStart = false
	l.prevRune = 0
	return true
}

// scanNumber scans a numeric literal in the root state.
func (l *tracebackPyLexer) scanNumber() bool {
	typ, end := tracebackPyScanNumber(l.runes, l.i)
	if end <= l.i {
		return false
	}
	l.emit(typ, string(l.runes[l.i:end]))
	l.i = end
	l.prevRune = l.runes[l.i-1]
	l.atLineStart = false
	l.stmtStart = false
	return true
}

// scanDecorator scans a decorator name or a matrix multiplication operator.
func (l *tracebackPyLexer) scanDecorator() {
	if l.i+1 < l.n && tracebackPyIdentStart(l.runes[l.i+1]) {
		start := l.i
		l.i = tracebackPyScanIdent(l.runes, l.i+1)
		l.emit("Token.Name.Decorator", string(l.runes[start:l.i]))
		l.prevRune = l.runes[l.i-1]
		l.atLineStart = false
		l.stmtStart = false
		return
	}
	l.emit("Token.Operator", "@")
	l.i++
	l.prevRune = '@'
	l.atLineStart = false
	l.stmtStart = false
}

// scanIdentifier scans an identifier or keyword in the root state.
func (l *tracebackPyLexer) scanIdentifier() {
	start := l.i
	l.i = tracebackPyScanIdent(l.runes, l.i)
	word := string(l.runes[start:l.i])
	if l.scanImportKeyword(word) || l.scanDefClassKeyword(word) {
		return
	}
	if word == "yield" && l.scanYieldFrom(start) {
		return
	}
	if (word == "match" || word == "case") && l.stmtStart && tracebackPySoftKeywordOK(l.runes, l.i) {
		l.scanSoftKeyword(word)
		return
	}
	l.emit(tracebackPyClassifyWord(word, l.prevRune), word)
	l.prevRune = l.runes[l.i-1]
	l.atLineStart = false
	l.stmtStart = false
}

// scanImportKeyword handles the from and import keywords.
func (l *tracebackPyLexer) scanImportKeyword(word string) bool {
	if word != "from" && word != "import" {
		return false
	}
	if l.i >= l.n || (l.runes[l.i] != ' ' && l.runes[l.i] != '\t') {
		return false
	}
	l.emit("Token.Keyword.Namespace", word)
	wsStart := l.i
	l.i = tracebackPySkipSpaces(l.runes, l.i)
	l.emit("Token.Text.Whitespace", string(l.runes[wsStart:l.i]))
	if word == "from" {
		l.state = tracebackPyStateFromImport
	} else {
		l.state = tracebackPyStateImport
	}
	l.prevRune = ' '
	l.atLineStart = false
	l.stmtStart = false
	return true
}

// scanDefClassKeyword handles the def and class keywords.
func (l *tracebackPyLexer) scanDefClassKeyword(word string) bool {
	if word != "def" && word != "class" {
		return false
	}
	if l.i >= l.n || (l.runes[l.i] != ' ' && l.runes[l.i] != '\t') {
		return false
	}
	l.emit("Token.Keyword", word)
	wsStart := l.i
	l.i = tracebackPySkipSpaces(l.runes, l.i)
	l.emit("Token.Text.Whitespace", string(l.runes[wsStart:l.i]))
	if word == "def" {
		l.state = tracebackPyStateFuncName
	} else {
		l.state = tracebackPyStateClassName
	}
	l.prevRune = ' '
	l.atLineStart = false
	l.stmtStart = false
	return true
}

// scanYieldFrom handles the yield from expression.
func (l *tracebackPyLexer) scanYieldFrom(start int) bool {
	j := tracebackPySkipSpaces(l.runes, l.i)
	if !tracebackPyHasWordAtIdent(l.runes, j, "from") {
		return false
	}
	l.emit("Token.Keyword", string(l.runes[start:j+4]))
	l.i = j + 4
	l.prevRune = 'm'
	l.stmtStart = false
	return true
}

// scanSoftKeyword handles the match and case soft keywords.
func (l *tracebackPyLexer) scanSoftKeyword(word string) {
	l.emit("Token.Keyword", word)
	j := tracebackPySkipSpaces(l.runes, l.i)
	if j > l.i {
		l.emit("Token.Text.Whitespace", string(l.runes[l.i:j]))
		l.i = j
	}
	if l.i < l.n && l.runes[l.i] == '_' && (l.i+1 == l.n || !tracebackPyIdentContinue(l.runes[l.i+1])) {
		l.emit("Token.Keyword", "_")
		l.i++
	}
	l.prevRune = l.runes[l.i-1]
	l.atLineStart = false
	l.stmtStart = false
}

// scanOperator scans an operator in the root state.
func (l *tracebackPyLexer) scanOperator() bool {
	opLen := tracebackPyOperatorLen(l.runes, l.i)
	if opLen <= 0 {
		return false
	}
	l.emit("Token.Operator", string(l.runes[l.i:l.i+opLen]))
	l.i += opLen
	l.prevRune = l.runes[l.i-1]
	l.atLineStart = false
	l.stmtStart = false
	return true
}

// tracebackPySkipSpaces returns the index after any spaces and tabs at i.
func tracebackPySkipSpaces(runes []rune, i int) int {
	for i < len(runes) && (runes[i] == ' ' || runes[i] == '\t') {
		i++
	}
	return i
}

// tracebackPyHasWordAt reports whether word appears at j followed by the end of
// the input or a space or tab.
func tracebackPyHasWordAt(runes []rune, j int, word string) bool {
	end := j + len(word)
	if end > len(runes) || string(runes[j:end]) != word {
		return false
	}
	return end == len(runes) || runes[end] == ' ' || runes[end] == '\t'
}

// tracebackPyHasWordAtIdent reports whether word appears at j followed by the
// end of the input or a rune that cannot continue an identifier.
func tracebackPyHasWordAtIdent(runes []rune, j int, word string) bool {
	end := j + len(word)
	if end > len(runes) || string(runes[j:end]) != word {
		return false
	}
	return end == len(runes) || !tracebackPyIdentContinue(runes[end])
}

// Name lists used by the Python tokenizer, taken from Pygments' PythonLexer.
var pythonBuiltins = []string{
	"__import__", "abs", "aiter", "all", "any", "bin", "bool", "bytearray", "breakpoint", "bytes",
	"callable", "chr", "classmethod", "compile", "complex", "delattr", "dict", "dir", "divmod",
	"enumerate", "eval", "filter", "float", "format", "frozendict", "frozenset", "getattr", "globals",
	"hasattr", "hash", "hex", "id", "input", "int", "isinstance", "issubclass", "iter", "len", "list",
	"locals", "map", "max", "memoryview", "min", "next", "object", "oct", "open", "ord", "pow",
	"print", "property", "range", "repr", "reversed", "round", "sentinel", "set", "setattr", "slice",
	"sorted", "staticmethod", "str", "sum", "super", "tuple", "type", "vars", "zip",
}

var pythonExceptions = []string{
	"ArithmeticError", "AssertionError", "AttributeError", "BaseException", "BufferError",
	"BytesWarning", "DeprecationWarning", "EOFError", "EnvironmentError", "Exception",
	"FloatingPointError", "FutureWarning", "GeneratorExit", "IOError", "ImportError", "ImportWarning",
	"IndentationError", "IndexError", "KeyError", "KeyboardInterrupt", "LookupError", "MemoryError",
	"NameError", "NotImplementedError", "OSError", "OverflowError", "PendingDeprecationWarning",
	"ReferenceError", "ResourceWarning", "RuntimeError", "RuntimeWarning", "StopIteration",
	"SyntaxError", "SyntaxWarning", "SystemError", "SystemExit", "TabError", "TypeError",
	"UnboundLocalError", "UnicodeDecodeError", "UnicodeEncodeError", "UnicodeError",
	"UnicodeTranslateError", "UnicodeWarning", "UserWarning", "ValueError", "VMSError", "Warning",
	"WindowsError", "ZeroDivisionError", "BlockingIOError", "ChildProcessError", "ConnectionError",
	"BrokenPipeError", "ConnectionAbortedError", "ConnectionRefusedError", "ConnectionResetError",
	"FileExistsError", "FileNotFoundError", "InterruptedError", "IsADirectoryError",
	"NotADirectoryError", "PermissionError", "ProcessLookupError", "TimeoutError",
	"StopAsyncIteration", "ModuleNotFoundError", "RecursionError", "EncodingWarning",
}

var pythonMagicFuncs = []string{
	"__abs__", "__add__", "__aenter__", "__aexit__", "__aiter__", "__and__", "__anext__", "__await__",
	"__bool__", "__bytes__", "__call__", "__complex__", "__contains__", "__del__", "__delattr__",
	"__delete__", "__delitem__", "__dir__", "__divmod__", "__enter__", "__eq__", "__exit__",
	"__float__", "__floordiv__", "__format__", "__ge__", "__get__", "__getattr__", "__getattribute__",
	"__getitem__", "__gt__", "__hash__", "__iadd__", "__iand__", "__ifloordiv__", "__ilshift__",
	"__imatmul__", "__imod__", "__imul__", "__index__", "__init__", "__instancecheck__", "__int__",
	"__invert__", "__ior__", "__ipow__", "__irshift__", "__isub__", "__iter__", "__itruediv__",
	"__ixor__", "__le__", "__len__", "__length_hint__", "__lshift__", "__lt__", "__matmul__",
	"__missing__", "__mod__", "__mul__", "__ne__", "__neg__", "__new__", "__next__", "__or__",
	"__pos__", "__pow__", "__prepare__", "__radd__", "__rand__", "__rdivmod__", "__repr__",
	"__reversed__", "__rfloordiv__", "__rlshift__", "__rmatmul__", "__rmod__", "__rmul__", "__ror__",
	"__round__", "__rpow__", "__rrshift__", "__rshift__", "__rsub__", "__rtruediv__", "__rxor__",
	"__set__", "__setattr__", "__setitem__", "__str__", "__sub__", "__subclasscheck__", "__truediv__",
	"__xor__",
}

var pythonMagicVars = []string{
	"__annotations__", "__bases__", "__class__", "__closure__", "__code__", "__defaults__",
	"__dict__", "__doc__", "__file__", "__func__", "__globals__", "__kwdefaults__", "__module__",
	"__mro__", "__name__", "__objclass__", "__qualname__", "__self__", "__slots__", "__weakref__",
}
