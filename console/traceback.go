package console

import (
	"runtime/debug"

	"github.com/chhongzh/go-rich/core"
)

// PrintTracebackOption configures [Console.PrintPanic] and
// [Console.PrintError].
type PrintTracebackOption func(*PrintTracebackOptions)

// PrintTracebackOptions holds the parsed options for rendering a panic or
// error traceback.
type PrintTracebackOptions struct {
	panicValue   any
	stack        []byte
	hasStack     bool
	width        int
	codeWidth    int
	extraLines   int
	theme        string
	wordWrap     bool
	indentGuides bool
	suppress     []string
	maxFrames    int
}

func defaultPrintTracebackOptions() PrintTracebackOptions {
	return PrintTracebackOptions{
		width:        100,
		codeWidth:    88,
		extraLines:   3,
		indentGuides: true,
		maxFrames:    100,
	}
}

// WithPrintTracebackWidth sets the number of characters used to render the
// traceback (default 100).
func WithPrintTracebackWidth(width int) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.width = width }
}

// WithPrintTracebackCodeWidth sets the width of the code snippet column
// (default 88).
func WithPrintTracebackCodeWidth(width int) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.codeWidth = width }
}

// WithPrintTracebackExtraLines sets the number of extra source lines shown
// around a frame (default 3).
func WithPrintTracebackExtraLines(extraLines int) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.extraLines = extraLines }
}

// WithPrintTracebackTheme sets the traceback theme name.
func WithPrintTracebackTheme(theme string) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.theme = theme }
}

// WithPrintTracebackWordWrap enables word wrapping of long traceback lines.
func WithPrintTracebackWordWrap(wordWrap bool) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.wordWrap = wordWrap }
}

// WithPrintTracebackIndentGuides enables the vertical guides that mark nested
// frames (default true).
func WithPrintTracebackIndentGuides(indentGuides bool) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.indentGuides = indentGuides }
}

// WithPrintTracebackSuppress excludes modules or paths from the traceback.
func WithPrintTracebackSuppress(suppress ...string) PrintTracebackOption {
	return func(options *PrintTracebackOptions) {
		options.suppress = append([]string(nil), suppress...)
	}
}

// WithPrintTracebackMaxFrames limits the number of frames displayed (0 for no
// limit; default 100).
func WithPrintTracebackMaxFrames(maxFrames int) PrintTracebackOption {
	return func(options *PrintTracebackOptions) { options.maxFrames = maxFrames }
}

// WithPrintTracebackStack supplies the Go stack trace used to render the
// traceback, in the format produced by runtime/debug.Stack. With
// [Console.PrintPanic] it replaces the stack captured at the recover site;
// with [Console.PrintError] it supplies the frames for the outermost error.
func WithPrintTracebackStack(stack []byte) PrintTracebackOption {
	return func(options *PrintTracebackOptions) {
		options.stack = stack
		options.hasStack = stack != nil
	}
}

// PrintPanic prints a rendered traceback for a value recovered from a panic.
// When no stack is supplied with [WithPrintTracebackStack], the Go stack is
// captured with runtime/debug.Stack at the call site:
//
//	defer func() {
//		if recovered := recover(); recovered != nil {
//			console.PrintPanic(recovered)
//		}
//	}()
//
// It panics with a *core.ConsoleError when traceback support is not
// registered; use [Console.TryPrintPanic] to get that error as a return value
// instead.
func (c *Console) PrintPanic(recovered any, opts ...PrintTracebackOption) {
	if err := c.TryPrintPanic(recovered, opts...); err != nil {
		panic(err)
	}
}

// TryPrintPanic is the error-returning form of [Console.PrintPanic].
func (c *Console) TryPrintPanic(recovered any, opts ...PrintTracebackOption) error {
	options := defaultPrintTracebackOptions()
	options.panicValue = recovered
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if !options.hasStack {
		options.stack = debug.Stack()
		options.hasStack = true
	}
	hooks := core.GetTracebackHooks()
	if hooks.PrintPanic == nil {
		return tracebackNotRegisteredError()
	}
	return hooks.PrintPanic(c, core.PrintTracebackOptions{
		PanicValue:   options.panicValue,
		Stack:        options.stack,
		HasStack:     options.hasStack,
		Width:        options.width,
		CodeWidth:    options.codeWidth,
		ExtraLines:   options.extraLines,
		Theme:        options.theme,
		WordWrap:     options.wordWrap,
		IndentGuides: options.indentGuides,
		Suppress:     options.suppress,
		MaxFrames:    options.maxFrames,
	})
}

// PrintError prints a rendered traceback for err, including the Go stack
// frames the error carries (for example a *traceback.PanicError). Errors
// without a stack render as a message with their Unwrap chain.
//
// It panics with a *core.ConsoleError when err is nil or traceback support is
// not registered; use [Console.TryPrintError] to get that error as a return
// value instead.
func (c *Console) PrintError(err error, opts ...PrintTracebackOption) {
	if printErr := c.TryPrintError(err, opts...); printErr != nil {
		panic(printErr)
	}
}

// TryPrintError is the error-returning form of [Console.PrintError].
func (c *Console) TryPrintError(err error, opts ...PrintTracebackOption) error {
	if err == nil {
		return &core.ConsoleError{Message: "rich: PrintError requires a non-nil error"}
	}
	options := defaultPrintTracebackOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	hooks := core.GetTracebackHooks()
	if hooks.PrintError == nil {
		return tracebackNotRegisteredError()
	}
	return hooks.PrintError(c, core.PrintTracebackOptions{
		Err:          err,
		Stack:        options.stack,
		HasStack:     options.hasStack,
		Width:        options.width,
		CodeWidth:    options.codeWidth,
		ExtraLines:   options.extraLines,
		Theme:        options.theme,
		WordWrap:     options.wordWrap,
		IndentGuides: options.indentGuides,
		Suppress:     options.suppress,
		MaxFrames:    options.maxFrames,
	})
}

// tracebackNotRegisteredError reports that no traceback hooks are installed.
func tracebackNotRegisteredError() error {
	return &core.ConsoleError{Message: "rich: traceback support is not registered (import github.com/chhongzh/go-rich/traceback)"}
}
