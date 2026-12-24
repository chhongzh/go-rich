package rich

// Port of rich/errors.py, plus the console-specific errors defined in
// rich/console.py.
//
// The errors defined alongside their modules elsewhere in the package
// (StyleSyntaxError, StyleStackError, MarkupError, ColorParseError,
// ThemeConfigError, ThemeStackError, NoEmoji, ...) are not repeated here.
// Every error in this package is a struct carrying the human readable
// message, mirroring the Python exceptions one to one.

// ConsoleError is an error in console operation.
//
// It mirrors rich.errors.ConsoleError, the base class of the console related
// exceptions. Like the other error types in this package it is a plain struct
// holding a message.
type ConsoleError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *ConsoleError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// StyleError is an error in styles.
//
// It mirrors rich.errors.StyleError, the base class of MissingStyle.
type StyleError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *StyleError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// MissingStyle is raised when a style name is neither a style in the current
// theme nor a valid style definition.
//
// It mirrors rich.errors.MissingStyle. The message matches the Python one,
// for example:
//
//	Failed to get style 'nosuchstyle'; unable to parse 'nosuchstyle' as color; 'nosuchstyle' is not a valid color
type MissingStyle struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *MissingStyle) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// NotRenderableError is raised when an object can not be rendered by a
// console: it is neither a string nor a [Renderable].
//
// It mirrors rich.errors.NotRenderableError.
type NotRenderableError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *NotRenderableError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// LiveError is an error related to the Live display.
//
// It mirrors rich.errors.LiveError and is reserved for the live display port.
type LiveError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *LiveError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// NoAltScreen is raised when alternative screen mode was required but the
// console is not in alt screen mode.
//
// It mirrors rich.errors.NoAltScreen.
type NoAltScreen struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *NoAltScreen) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// CaptureError is an error in the capture context.
//
// It mirrors the CaptureError raised by rich.console.Capture when the
// captured result is requested before the capture has finished.
type CaptureError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *CaptureError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// Compile-time checks that all error types implement error.
var (
	_ error = (*ConsoleError)(nil)
	_ error = (*StyleError)(nil)
	_ error = (*MissingStyle)(nil)
	_ error = (*NotRenderableError)(nil)
	_ error = (*LiveError)(nil)
	_ error = (*NoAltScreen)(nil)
	_ error = (*CaptureError)(nil)
)
