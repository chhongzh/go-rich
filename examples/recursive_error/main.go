// Go-native counterpart of ref/rich/examples/recursive_error.py
//
// Demonstrates rich tracebacks for a deep Go call chain. Rich can exclude
// frames in the middle to avoid huge tracebacks.
package main

import (
	"fmt"
	"runtime/debug"

	richconsole "github.com/chhongzh/go-rich/console"
	_ "github.com/chhongzh/go-rich/traceback"
)

// recursionLimit is the depth at which the alternating call chain panics,
// producing a stack with a few hundred Go frames.
const recursionLimit = 120

//go:noinline
func foo(n int) {
	if n >= recursionLimit {
		panic(fmt.Sprintf("recursion limit reached at depth %d", n))
	}
	bar(n + 1)
}

//go:noinline
func bar(n int) {
	if n >= recursionLimit {
		panic(fmt.Sprintf("recursion limit reached at depth %d", n))
	}
	foo(n + 1)
}

func main() {
	console := richconsole.NewConsole()
	defer func() {
		if recovered := recover(); recovered != nil {
			// max frames keeps the top 10 and bottom 10 frames and elides the
			// middle of the deep stack.
			console.PrintPanic(
				recovered,
				richconsole.WithPrintTracebackStack(debug.Stack()),
				richconsole.WithPrintTracebackMaxFrames(20),
				richconsole.WithPrintTracebackWidth(100),
			)
		}
	}()
	foo(0)
}
