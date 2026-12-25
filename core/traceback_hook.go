package core

// PrintTracebackOptions carries the parsed options of Console.PrintPanic and
// Console.PrintError.
type PrintTracebackOptions struct {
	// Err is the error to render for Console.PrintError.
	Err error
	// PanicValue is the value recovered from a panic for Console.PrintPanic.
	PanicValue any
	// Stack is the Go stack trace in the format produced by runtime/debug.Stack.
	Stack []byte
	// HasStack reports whether Stack was supplied explicitly.
	HasStack   bool
	Width      int
	CodeWidth  int
	ExtraLines int
	Theme      string
	WordWrap   bool
	// IndentGuides controls the vertical guides that mark nested frames.
	IndentGuides bool
	Suppress     []string
	MaxFrames    int
}

// TracebackHooks are installed by the traceback package so that
// Console.PrintPanic and Console.PrintError can render tracebacks without the
// console package importing traceback.
type TracebackHooks struct {
	PrintPanic func(console Console, options PrintTracebackOptions) error
	PrintError func(console Console, options PrintTracebackOptions) error
}

var tracebackHooks TracebackHooks

// SetTracebackHooks installs the traceback hooks.
func SetTracebackHooks(hooks TracebackHooks) {
	tracebackHooks = hooks
}

// GetTracebackHooks returns the installed traceback hooks.
func GetTracebackHooks() TracebackHooks {
	return tracebackHooks
}
