// Port of ref/rich/examples/exception.py
//
// Basic example to show how to print a traceback of an exception.
//
// Go errors do not carry tracebacks or locals, so the divideBy function returns
// a ZeroDivisionError that records the relevant frames (and their locals) in
// the shape rich's Traceback expects.
package main

import (
	"runtime"
	"strconv"
	"strings"

	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richtraceback "github.com/chhongzh/go-rich/traceback"
)

var console = richconsole.NewConsole()

// ZeroDivisionError mirrors Python's ZeroDivisionError.
type ZeroDivisionError struct {
	frames []richtraceback.Frame
}

// Error implements the error interface.
func (e *ZeroDivisionError) Error() string { return "division by zero" }

// TracebackFrames returns the frames captured when the error was created.
func (e *ZeroDivisionError) TracebackFrames() []richtraceback.Frame { return e.frames }

// toFloat converts one of the number literals in DIVIDES to a float64.
func toFloat(value any) float64 {
	switch typed := value.(type) {
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case float64:
		return typed
	default:
		panic("rich example: unsupported number")
	}
}

// pythonNumberString formats a number the way Python's str() does for the
// literals used in DIVIDES.
func pythonNumberString(value any) string {
	switch typed := value.(type) {
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return pythonFloatString(typed)
	default:
		return ""
	}
}

// pythonFloatString formats a float like Python's str(): integral floats keep
// a trailing ".0" (for example 5.0 rather than 5).
func pythonFloatString(value float64) string {
	text := strconv.FormatFloat(value, 'g', -1, 64)
	if !strings.ContainsAny(text, ".eE") {
		text += ".0"
	}
	return text
}

// divideByLocals holds the locals shown for the divide_by frame. Struct fields
// map to local variable names via fields.FieldsOf.
type divideByLocals struct {
	Number  any
	Divisor any
}

// divideAllLocals holds the locals shown for the divide_all frame. Result is
// omitted until the first successful division has assigned it, matching
// Python's unbound local.
type divideAllLocals struct {
	Divides []richcore.Tuple
	Number  any
	Divisor any
	Result  any `rich:"result,omitempty"`
}

// newZeroDivisionError captures the divide_by and divide_all frames along with
// the local variables Python's traceback would display.
//
//go:noinline
func newZeroDivisionError(number, divisor any, divides []richcore.Tuple, result any) *ZeroDivisionError {
	pcs := make([]uintptr, 32)
	count := runtime.Callers(2, pcs)
	captured := make(map[string]richtraceback.Frame, 2)
	iter := runtime.CallersFrames(pcs[:count])
	for {
		frame, more := iter.Next()
		switch frame.Function {
		case "main.divideBy", "main.divideAll":
			captured[frame.Function] = richtraceback.Frame{
				Filename: frame.File,
				Lineno:   frame.Line,
				Name:     frame.Function,
			}
		}
		if !more {
			break
		}
	}

	divideByFrame := captured["main.divideBy"]
	divideByFrame.Name = "divide_by"
	divideByFrame = divideByFrame.WithLocals(divideByLocals{
		Number:  number,
		Divisor: divisor,
	})

	divideAllFrame := captured["main.divideAll"]
	divideAllFrame.Name = "divide_all"
	divideAllFrame = divideAllFrame.WithLocals(divideAllLocals{
		Divides: divides,
		Number:  number,
		Divisor: divisor,
		Result:  result,
	})

	// Outermost frame first, as in a Python traceback.
	return &ZeroDivisionError{frames: []richtraceback.Frame{divideAllFrame, divideByFrame}}
}

// divideBy mirrors divide_by: it returns a ZeroDivisionError when divisor is 0.
//
//go:noinline
func divideBy(number, divisor any, divides []richcore.Tuple, result any) (float64, error) {
	// Will throw a ZeroDivisionError if divisor is 0
	divisorValue := toFloat(divisor)
	if divisorValue == 0 {
		return 0, newZeroDivisionError(number, divisor, divides, result)
	}
	value := toFloat(number) / divisorValue
	return value, nil
}

// divideAll mirrors divide_all: it does something impossible every day.
//
//go:noinline
func divideAll(divides []richcore.Tuple) {
	var result any
	for _, pair := range divides {
		number, divisor := pair[0], pair[1]
		console.Print("dividing " + pythonNumberString(number) + " by " + pythonNumberString(divisor))
		value, err := divideBy(number, divisor, divides, result)
		if err != nil {
			console.PrintException(
				err,
				richconsole.WithPrintExceptionExtraLines(8),
				richconsole.WithPrintExceptionShowLocals(true),
			)
		} else {
			result = value
			console.Print(" = " + pythonFloatString(value))
		}
	}
}

var divides = []richcore.Tuple{
	{1000, 200},
	{10000, 500},
	{1, 0},
	{0, 1000000},
	{3.1427, 2},
	{888, 0},
	{int64(1) << 32, int64(1) << 16},
}

func main() {
	divideAll(divides)
}
