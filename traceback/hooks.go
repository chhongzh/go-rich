package traceback

import (
	"bytes"

	"github.com/chhongzh/go-rich/core"
)

// tracebackHookImpl installs the traceback rendering hooks on the console.
type tracebackHookImpl struct{}

// tracebackOptionsFromCore converts the console options into traceback
// options.
func tracebackOptionsFromCore(options core.PrintTracebackOptions) []TracebackOption {
	return []TracebackOption{
		WithTracebackWidth(options.Width),
		WithTracebackCodeWidth(options.CodeWidth),
		WithTracebackExtraLines(options.ExtraLines),
		WithTracebackTheme(options.Theme),
		WithTracebackWordWrap(options.WordWrap),
		WithTracebackIndentGuides(options.IndentGuides),
		WithTracebackSuppress(options.Suppress...),
		WithTracebackMaxFrames(options.MaxFrames),
	}
}

// tracebackStackCapturedByPrintPanic reports whether stack was captured on
// behalf of Console.PrintPanic instead of being supplied by the caller. A
// panic value that carries its own stack (for example a *PanicError) keeps
// that stack in this case.
func tracebackStackCapturedByPrintPanic(stack []byte) bool {
	return bytes.Contains(stack, []byte("console.(*Console).PrintPanic")) ||
		bytes.Contains(stack, []byte("console.(*Console).TryPrintPanic"))
}

// PrintPanic renders a recovered panic value.
func (tracebackHookImpl) PrintPanic(console core.Console, options core.PrintTracebackOptions) error {
	stack := options.Stack
	_, carried := tracebackUnwrapPanicProvider(options.PanicValue, nil)
	switch {
	case len(stack) == 0:
		// Prefer a stack carried by the panic value (for example a
		// *PanicError); otherwise capture the current stack here.
		if len(carried) == 0 {
			stack = tracebackCaptureStack()
		} else {
			stack = carried
		}
	case len(carried) > 0 && tracebackStackCapturedByPrintPanic(stack):
		// Console.PrintPanic captured the stack at its call site; a panic
		// value carrying the original stack is more accurate.
		stack = carried
	}
	console.Print(TracebackFromPanic(options.PanicValue, stack, tracebackOptionsFromCore(options)...))
	return nil
}

// PrintError renders an error and its cause chain.
func (tracebackHookImpl) PrintError(console core.Console, options core.PrintTracebackOptions) error {
	if options.Err == nil {
		return &core.ConsoleError{Message: "rich: PrintError requires a non-nil error"}
	}
	var extractOpts []ExtractOption
	if options.HasStack && len(options.Stack) > 0 {
		extractOpts = append(extractOpts, WithExtractFrames(ParseGoStack(options.Stack)))
	}
	trace := ExtractError(options.Err, extractOpts...)
	console.Print(NewTraceback(trace, tracebackOptionsFromCore(options)...))
	return nil
}

func init() {
	hooks := tracebackHookImpl{}
	core.SetTracebackHooks(core.TracebackHooks{
		PrintPanic: hooks.PrintPanic,
		PrintError: hooks.PrintError,
	})
}
