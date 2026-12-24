package traceback

import "github.com/chhongzh/go-rich/core"

type tracebackHookImpl struct{}

func (tracebackHookImpl) PrintException(console core.Console, options core.PrintExceptionOptions) error {
	tracebackOpts := []TracebackOption{
		WithTracebackWidth(options.Width),
		WithTracebackExtraLines(options.ExtraLines),
		WithTracebackTheme(options.Theme),
		WithTracebackWordWrap(options.WordWrap),
		WithTracebackShowLocals(options.ShowLocals),
		WithTracebackSuppress(options.Suppress...),
		WithTracebackMaxFrames(options.MaxFrames),
	}
	switch {
	case options.HasPanic:
		stack := options.Stack
		if len(stack) == 0 {
			if _, carried := tracebackUnwrapPanicProvider(options.PanicValue, nil); len(carried) == 0 {
				stack = tracebackCaptureStack()
			}
		}
		console.Print(TracebackFromPanic(options.PanicValue, stack, tracebackOpts...))
	case options.Err != nil:
		if options.HasStack && len(options.Stack) > 0 {
			console.Print(TracebackFromPanic(options.Err, options.Stack, tracebackOpts...))
		} else {
			console.Print(TracebackFromException(options.Err, tracebackOpts...))
		}
	default:
		return &core.ConsoleError{Message: "Value for 'trace' required if not called in except: block"}
	}
	return nil
}

func init() {
	core.SetTracebackHooks(core.TracebackHooks{PrintException: tracebackHookImpl{}.PrintException})
}
