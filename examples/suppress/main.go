// Go-native counterpart of ref/rich/examples/suppress.py
//
// Installs the rich traceback handler with the Go runtime's source directory
// suppressed, then panics with an integer divide by zero. Frame source for
// suppressed paths is omitted from the beautified panic traceback.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"runtime/debug"

	richtraceback "github.com/chhongzh/go-rich/traceback"
)

// name would be echoed by the greeting loop; like the upstream example,
// hello panics before reaching it.
var name string

// hello simulates the CLI command. It panics with an integer divide by zero
// before the (never reached) greeting loop.
func hello(count int) {
	one := 1
	zero := 0
	_ = one / zero
	for x := 0; x < count; x++ {
		fmt.Printf("Hello %s!\n", name)
	}
}

func main() {
	count := flag.Int("count", 1, "Number of greetings.")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: suppress [OPTIONS]")
		fmt.Fprintln(flag.CommandLine.Output())
		fmt.Fprintln(flag.CommandLine.Output(), "Options:")
		fmt.Fprintln(flag.CommandLine.Output(), "  --count INTEGER  Number of greetings. [default: 1]")
		fmt.Fprintln(flag.CommandLine.Output(), "  --help           Show this message and exit.")
	}
	flag.Parse()

	// Suppress the Go runtime library sources so only user frames show code.
	goroot := build.Default.GOROOT
	installOptions := make([]richtraceback.TracebackInstallOption, 0, 1)
	if goroot != "" {
		installOptions = append(installOptions, richtraceback.WithInstallSuppress(goroot))
	}
	handler := richtraceback.InstallTraceback(installOptions...)
	defer func() {
		if recovered := recover(); recovered != nil {
			stack := debug.Stack()
			// Go stack frames use forward slashes on Windows, while the
			// suppress option is normalized with OS separators; rewrite the
			// runtime prefix so the suppressed paths match.
			if goroot != "" {
				stack = bytes.ReplaceAll(stack, []byte(filepath.ToSlash(goroot)), []byte(goroot))
			}
			handler(recovered, stack)
			os.Exit(1)
		}
	}()

	hello(*count)
}
