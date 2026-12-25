// Port of ref/rich/examples/recursive_error.py
//
// Demonstrates Rich tracebacks for recursion errors.
//
// Rich can exclude frames in the middle to avoid huge tracebacks.
package main

import (
	"runtime"
	"strings"

	richconsole "github.com/chhongzh/go-rich/console"
	richtraceback "github.com/chhongzh/go-rich/traceback"
)

// recursionLimit is chosen so the captured traceback has 1000 frames, like
// Python's default recursion limit (999 recursive calls plus <module>).
const recursionLimit = 998

// RecursionError mirrors Python's RecursionError. Go cannot recover from a
// stack overflow, so recursion stops at recursionLimit and returns this error.
type RecursionError struct {
	frames []richtraceback.Frame
}

// Error implements the error interface.
func (e *RecursionError) Error() string { return "maximum recursion depth exceeded" }

// TracebackFrames returns the frames captured at the recursion limit.
func (e *RecursionError) TracebackFrames() []richtraceback.Frame { return e.frames }

// frameName converts a Go function name ("main.foo") to the Python-like name
// used in the traceback ("foo", or "<module>" for main).
func frameName(function string) string {
	name := function
	if index := strings.LastIndex(name, "."); index >= 0 {
		name = name[index+1:]
	}
	if name == "main" {
		return "<module>"
	}
	return name
}

// captureFrames returns the current Go call stack as rich frames, outermost
// first (like a Python traceback), with runtime frames removed.
//
//go:noinline
func captureFrames() []richtraceback.Frame {
	pcs := make([]uintptr, 4096)
	count := runtime.Callers(2, pcs)
	frames := make([]richtraceback.Frame, 0, count)
	iter := runtime.CallersFrames(pcs[:count])
	for {
		frame, more := iter.Next()
		if frame.Function != "" && !strings.HasPrefix(frame.Function, "runtime.") {
			frames = append(frames, richtraceback.Frame{
				Filename: frame.File,
				Lineno:   frame.Line,
				Name:     frameName(frame.Function),
			})
		}
		if !more {
			break
		}
	}
	for left, right := 0, len(frames)-1; left < right; left, right = left+1, right-1 {
		frames[left], frames[right] = frames[right], frames[left]
	}
	return frames
}

//go:noinline
func foo(n int) error {
	if n >= recursionLimit {
		return &RecursionError{frames: captureFrames()}
	}
	return bar(n + 1)
}

//go:noinline
func bar(n int) error {
	if n >= recursionLimit {
		return &RecursionError{frames: captureFrames()}
	}
	return foo(n + 1)
}

func main() {
	console := richconsole.NewConsole()
	if err := foo(0); err != nil {
		console.PrintException(err, richconsole.WithPrintExceptionMaxFrames(20))
	}
}
