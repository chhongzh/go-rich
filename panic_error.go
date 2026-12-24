package rich

// Go panic support for the rich traceback renderer.
//
// Go panics are recovered as plain values. A deferred recover has no traceback
// object, so the stack has to be captured explicitly while unwinding.
// PanicError bundles a recovered panic value with that captured stack and
// implements error, which lets recovered panics flow through the ordinary
// error APIs:
//
//	func() {
//		defer func() {
//			if recovered := recover(); recovered != nil {
//				console.PrintException(rich.NewPanicError(recovered))
//			}
//		}()
//		risky()
//	}()
//
// [ExtractError], [TracebackFromException], [ExtractPanic] and
// [TracebackFromPanic] recognize *PanicError (and any error implementing
// [TracebackPanicProvider]) and render the captured stack with the panic
// value's type and message as the exception.

import "runtime/debug"

// PanicError wraps a value recovered from a Go panic together with the stack
// captured at the panic. It implements error so it can be returned, wrapped
// and passed to [Console.PrintException], [TracebackFromException] and
// [ExtractError].
type PanicError struct {
	// Value is the recovered panic value.
	Value any
	// Stack is the stack trace captured when the panic was recovered, in the
	// format produced by runtime/debug.Stack.
	Stack []byte
}

var (
	_ error                  = (*PanicError)(nil)
	_ TracebackPanicProvider = (*PanicError)(nil)
)

// NewPanicError creates a PanicError for a recovered panic value and captures
// the current goroutine's stack with runtime/debug.Stack.
//
// Call it from the deferred function that calls recover(); the captured stack
// then includes the panicking call stack:
//
//	defer func() {
//		if recovered := recover(); recovered != nil {
//			err := rich.NewPanicError(recovered)
//			// ...
//		}
//	}()
func NewPanicError(recovered any) *PanicError {
	return &PanicError{Value: recovered, Stack: debug.Stack()}
}

// NewPanicErrorWithStack creates a PanicError with an existing stack trace,
// typically obtained with runtime/debug.Stack in a deferred recover. The stack
// is copied so later mutation of the caller's slice does not affect the error.
// A nil stack leaves the stack empty, in which case extraction uses the
// frames of the recovered error, if any.
func NewPanicErrorWithStack(recovered any, stack []byte) *PanicError {
	if stack != nil {
		stack = append([]byte(nil), stack...)
	}
	return &PanicError{Value: recovered, Stack: stack}
}

// Error implements error. The message includes the panic type and value. When
// the recovered value is an error its Error() message is used directly and
// may be unwrapped with [PanicError.Unwrap].
func (e *PanicError) Error() string {
	if e == nil || e.Value == nil {
		return "panic: <nil>"
	}
	if err, ok := e.Value.(error); ok {
		return "panic: " + tracebackSafeErrorString(err)
	}
	return "panic: " + tracebackValueTypeName(e.Value) + ": " + tracebackSafeString(e.Value)
}

// Unwrap returns the recovered value as an error when it implements error,
// otherwise nil. This makes errors.Is and errors.As work through a
// PanicError.
func (e *PanicError) Unwrap() error {
	if e == nil {
		return nil
	}
	err, _ := e.Value.(error)
	return err
}

// PanicValue returns the recovered panic value. It is nil for a nil receiver.
func (e *PanicError) PanicValue() any {
	if e == nil {
		return nil
	}
	return e.Value
}

// PanicStack returns the stack captured at the panic. It is nil for a nil
// receiver or when the PanicError was created without a stack.
func (e *PanicError) PanicStack() []byte {
	if e == nil {
		return nil
	}
	return e.Stack
}

// StackTrace returns the captured stack. It is an alias of [PanicError.PanicStack]
// for callers expecting a StackTrace method on errors.
func (e *PanicError) StackTrace() []byte {
	return e.PanicStack()
}
