// Port of ref/rich/examples/suppress.py
//
// Python's example installs the rich traceback handler suppressing the click
// library and then divides by zero. Go has no click, so this port implements
// the same command with the standard flag package and suppresses the Go
// runtime's source directory instead.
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

// name would be the value echoed by the greeting loop; like the Python
// example, hello fails before reaching it.
var name string

// hello mirrors the click command in suppress.py. It divides by zero before
// the (never reached) greeting loop.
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

	// install(suppress=[click]): suppress the Go runtime library sources.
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
