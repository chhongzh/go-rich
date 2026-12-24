package core

// PrintExceptionOptions carries the parsed arguments of Console.PrintException.
type PrintExceptionOptions struct {
	Err        error
	HasPanic   bool
	PanicValue any
	Stack      []byte
	HasStack   bool
	Width      int
	ExtraLines int
	Theme      string
	WordWrap   bool
	ShowLocals bool
	Suppress   []string
	MaxFrames  int
}

// TracebackHooks are installed by the traceback package so that
// Console.PrintException can render tracebacks without the console package
// importing traceback.
type TracebackHooks struct {
	PrintException func(console Console, options PrintExceptionOptions) error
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
