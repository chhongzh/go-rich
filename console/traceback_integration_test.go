package console_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/traceback"
)

// newTracebackTestConsole returns a plain-text console writing into buffer.
func newTracebackTestConsole(buffer *bytes.Buffer) *console.Console {
	return console.NewConsole(
		console.WithFile(buffer),
		console.WithWidth(100),
		console.WithNoColor(true),
		console.WithForceTerminal(false),
	)
}

// assertGoTracebackHeader checks the Go-native header markers of a rendered
// traceback: panics are headed "panic: " and errors "error: ".
func assertGoTracebackHeader(t *testing.T, output string) {
	t.Helper()
	if !strings.Contains(output, "panic: ") && !strings.Contains(output, "error: ") {
		t.Fatalf("traceback output missing Go-native panic/error header:\n%s", output)
	}
}

func TestPrintPanicRendersGoStack(t *testing.T) {
	var buffer bytes.Buffer
	newTracebackTestConsole(&buffer).PrintPanic("boom value")

	output := buffer.String()
	if !strings.Contains(output, "boom value") {
		t.Fatalf("panic output does not contain the recovered value:\n%s", output)
	}
	if !strings.Contains(output, "traceback") && !strings.Contains(output, "console") {
		t.Fatalf("panic output does not contain Go stack frames:\n%s", output)
	}
	if !strings.Contains(output, ".go:") {
		t.Fatalf("panic output does not contain Go source file locations:\n%s", output)
	}
	assertGoTracebackHeader(t, output)
}

func TestPrintPanicUsesExplicitStack(t *testing.T) {
	var buffer bytes.Buffer
	stack := []byte("goroutine 1 [running]:\nexample.com/demo.divide(...)\n\tC:/src/demo/divide.go:12\nmain.main()\n\tC:/src/demo/main.go:8 +0x1d\n")
	newTracebackTestConsole(&buffer).PrintPanic("boom", console.WithPrintTracebackStack(stack))

	output := buffer.String()
	if !strings.Contains(output, "example.com/demo.divide") || !strings.Contains(output, "main.main") {
		t.Fatalf("panic output does not contain the explicit stack frames:\n%s", output)
	}
	assertGoTracebackHeader(t, output)
}

func TestPrintErrorRendersMessageAndStack(t *testing.T) {
	var buffer bytes.Buffer
	panicErr := traceback.NewPanicErrorWithStack("integer divide by zero", []byte(
		"goroutine 1 [running]:\nexample.com/demo.divide(...)\n\tC:/src/demo/divide.go:12\nmain.main()\n\tC:/src/demo/main.go:8 +0x1d\n",
	))
	wrapped := fmt.Errorf("request failed: %w", panicErr)

	newTracebackTestConsole(&buffer).PrintError(wrapped)

	output := buffer.String()
	if !strings.Contains(output, "request failed") {
		t.Fatalf("error output does not contain the outermost message:\n%s", output)
	}
	if !strings.Contains(output, "example.com/demo.divide") {
		t.Fatalf("error output does not contain the carried stack frames:\n%s", output)
	}
	assertGoTracebackHeader(t, output)
}

func TestPrintErrorPlainError(t *testing.T) {
	var buffer bytes.Buffer
	newTracebackTestConsole(&buffer).PrintError(fmt.Errorf("plain failure"))

	output := buffer.String()
	if !strings.Contains(output, "plain failure") {
		t.Fatalf("error output does not contain the error message:\n%s", output)
	}
	assertGoTracebackHeader(t, output)
}
