// Go-native counterpart of rich's exception example.
//
// Go has no Python exceptions: failures surface as panics (recovered with
// recover() and a runtime/debug.Stack() dump) or as error values. This example
// shows both beautified by rich's traceback renderer.
package main

import (
	"errors"
	"fmt"
	"runtime/debug"

	richconsole "github.com/chhongzh/go-rich/console"
	richtraceback "github.com/chhongzh/go-rich/traceback"
)

var console = richconsole.NewConsole()

// divideBy panics with runtime error: integer divide by zero when divisor is
// zero, exactly like any Go program doing integer division.
//
//go:noinline
func divideBy(number, divisor int) int {
	return number / divisor
}

// divideAll divides each pair of numbers; the second pair divides by zero.
//
//go:noinline
func divideAll(divides [][2]int) {
	for _, pair := range divides {
		console.Print(fmt.Sprintf("dividing %d by %d", pair[0], pair[1]))
		console.Print(fmt.Sprintf(" = %d", divideBy(pair[0], pair[1])))
	}
}

// recoverPanic converts a recovered panic value and its stack into a
// *traceback.PanicError so it can be passed to console.PrintError.
func recoverPanic(recovered any, stack []byte) error {
	return richtraceback.NewPanicErrorWithStack(recovered, stack)
}

func demoPanic() {
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			console.PrintPanic(
				recovered,
				richconsole.WithPrintTracebackStack(stack),
				richconsole.WithPrintTracebackExtraLines(8),
				richconsole.WithPrintTracebackWidth(100),
			)
		}
	}()
	divideAll([][2]int{{1000, 200}, {10000, 500}, {1, 0}})
}

func demoError() {
	err := fmt.Errorf("export failed: %w", errors.New("connection reset by peer"))
	console.PrintError(err, richconsole.WithPrintTracebackWidth(100))
}

func main() {
	demoPanic()
	demoError()

	// The same panic can be rendered as an error carrying its stack.
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				err := recoverPanic(recovered, debug.Stack())
				console.PrintError(
					err,
					richconsole.WithPrintTracebackExtraLines(4),
					richconsole.WithPrintTracebackWidth(100),
				)
			}
		}()
		panic("export failed: disk full")
	}()
}
