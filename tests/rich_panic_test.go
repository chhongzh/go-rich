package richtest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/traceback"
)

// richPanicCarrier is a user error that implements TracebackPanicProvider
// directly instead of using *PanicError.
type richPanicCarrier struct {
	value   any
	stack   []byte
	message string
}

// Error implements error.
func (c richPanicCarrier) Error() string { return c.message }

// PanicValue returns the recovered panic value.
func (c richPanicCarrier) PanicValue() any { return c.value }

// PanicStack returns the captured stack.
func (c richPanicCarrier) PanicStack() []byte { return c.stack }

// richPanicBrokenError panics when its message is requested.
type richPanicBrokenError struct{}

// Error panics.
func (richPanicBrokenError) Error() string { panic("message failed") }

//go:noinline
func richPanicDivideByZero() {
	one := 1
	zero := 0
	_ = one / zero
}

//go:noinline
func richPanicNilDeref() int {
	var pointer *int
	return *pointer //nolint:govet // intentionally dereferences nil to trigger the runtime panic under test.
}

//go:noinline
func richPanicMessage() {
	panic("panic message from helper")
}

// capturePanicError runs fn and returns a PanicError built in the deferred
// recover so NewPanicError captures the real panicking call stack.
func capturePanicError(fn func()) (result *traceback.PanicError) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = traceback.NewPanicError(recovered)
		}
	}()
	fn()
	return nil
}

// richPanicLineAt returns the source line at a 1-based line number.
func richPanicLineAt(t *testing.T, filename string, lineno int) string {
	t.Helper()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("read frame source %q: %v", filename, err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if lineno < 1 || lineno > len(lines) {
		t.Fatalf("line %d out of range for %q (%d lines)", lineno, filename, len(lines))
	}
	return lines[lineno-1]
}

// richPanicFrameNames returns the function names of frames.
func richPanicFrameNames(frames []traceback.Frame) []string {
	names := make([]string, len(frames))
	for index, frame := range frames {
		names[index] = frame.Name
	}
	return names
}

func TestPanicErrorMethods(t *testing.T) {
	baseErr := errors.New("boom")
	wrappedErr := fmt.Errorf("outer: %w", baseErr)
	brokenErr := richPanicBrokenError{}
	stack := []byte("main.foo()\n\tloop.go:29 +0x10\n")

	cases := []struct {
		name       string
		value      any
		wantError  string
		wantUnwrap error
		wantIs     error
	}{
		{"nil value", nil, "panic: <nil>", nil, nil},
		{"string value", "boom", "panic: string: boom", nil, nil},
		{"int value", 42, "panic: int: 42", nil, nil},
		{"slice value", []int{1, 2}, "panic: []int: [1 2]", nil, nil},
		{"error value", baseErr, "panic: boom", baseErr, baseErr},
		{"wrapped error value", wrappedErr, "panic: outer: boom", wrappedErr, baseErr},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			panicErr := traceback.NewPanicErrorWithStack(tc.value, stack)
			if got := panicErr.Error(); got != tc.wantError {
				t.Errorf("Error() = %q, want %q", got, tc.wantError)
			}
			if !reflect.DeepEqual(panicErr.PanicValue(), tc.value) {
				t.Errorf("PanicValue() = %#v, want %#v", panicErr.PanicValue(), tc.value)
			}
			if !bytes.Equal(panicErr.PanicStack(), stack) {
				t.Errorf("PanicStack() = %q, want %q", panicErr.PanicStack(), stack)
			}
			if !bytes.Equal(panicErr.StackTrace(), stack) {
				t.Errorf("StackTrace() = %q, want %q", panicErr.StackTrace(), stack)
			}
			unwrapped := panicErr.Unwrap()
			if tc.wantUnwrap == nil {
				if unwrapped != nil {
					t.Errorf("Unwrap() = %v, want nil", unwrapped)
				}
			} else if !errors.Is(unwrapped, tc.wantUnwrap) {
				t.Errorf("Unwrap() = %v, want %v", unwrapped, tc.wantUnwrap)
			}
			if tc.wantIs != nil {
				if !errors.Is(panicErr, tc.wantIs) {
					t.Errorf("errors.Is(panicErr, %v) = false, want true", tc.wantIs)
				}
			} else if errors.Is(panicErr, baseErr) {
				t.Errorf("errors.Is(panicErr, baseErr) = true for non-error panic value")
			}
		})
	}

	// An error whose Error method panics still produces a safe message.
	broken := traceback.NewPanicErrorWithStack(brokenErr, stack)
	if got := broken.Error(); !strings.HasPrefix(got, "panic: ") || got == "panic: " {
		t.Errorf("broken Error() = %q, want a panic: prefix", got)
	}
	if !errors.Is(broken, brokenErr) {
		t.Error("errors.Is(broken, brokenErr) = false, want true")
	}

	// NewPanicErrorWithStack copies the stack slice.
	original := []byte("main.foo()\n\tloop.go:29 +0x10\n")
	copied := traceback.NewPanicErrorWithStack("x", original)
	original[0] = 'X'
	if !bytes.Equal(copied.PanicStack(), stack) {
		t.Errorf("PanicStack() aliases the caller's slice: %q", copied.PanicStack())
	}

	// NewPanicError captures the live stack.
	live := traceback.NewPanicError("live")
	if len(live.PanicStack()) == 0 {
		t.Fatal("NewPanicError did not capture a stack")
	}
	if !bytes.Contains(live.PanicStack(), []byte("TestPanicErrorMethods")) {
		t.Errorf("captured stack missing test frame:\n%s", live.PanicStack())
	}
	if !bytes.Contains(live.PanicStack(), []byte("NewPanicError")) {
		t.Errorf("captured stack missing NewPanicError frame:\n%s", live.PanicStack())
	}
	if live.Error() != "panic: string: live" {
		t.Errorf("live Error() = %q", live.Error())
	}

	// A nil *PanicError is safe to call.
	var nilPanic *traceback.PanicError
	if nilPanic.Error() != "panic: <nil>" {
		t.Errorf("nil Error() = %q", nilPanic.Error())
	}
	if nilPanic.PanicValue() != nil || nilPanic.PanicStack() != nil || nilPanic.StackTrace() != nil || nilPanic.Unwrap() != nil {
		t.Errorf("nil receiver methods returned non-nil values")
	}
}

func TestPanicErrorExtractionRealPanics(t *testing.T) {
	cases := []struct {
		name       string
		fn         func()
		wantValue  string
		wantError  string
		wantFrame  string
		wantSource string
	}{
		{
			name:       "divide by zero",
			fn:         richPanicDivideByZero,
			wantValue:  "runtime error: integer divide by zero",
			wantError:  "panic: runtime error: integer divide by zero",
			wantFrame:  "richPanicDivideByZero",
			wantSource: "one / zero",
		},
		{
			name:       "nil dereference",
			fn:         func() { richPanicNilDeref() },
			wantValue:  "runtime error: invalid memory address or nil pointer dereference",
			wantError:  "panic: runtime error: invalid memory address or nil pointer dereference",
			wantFrame:  "richPanicNilDeref",
			wantSource: "return *pointer",
		},
		{
			name:       "string panic",
			fn:         richPanicMessage,
			wantValue:  "panic message from helper",
			wantError:  "panic: string: panic message from helper",
			wantFrame:  "richPanicMessage",
			wantSource: `panic("panic message from helper")`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			panicErr := capturePanicError(tc.fn)
			if panicErr == nil {
				t.Fatal("function did not panic")
			}
			if got := panicErr.Error(); got != tc.wantError {
				t.Errorf("Error() = %q, want %q", got, tc.wantError)
			}

			trace := traceback.ExtractError(panicErr)
			if trace == nil {
				t.Fatal("ExtractError returned nil")
			}
			if !strings.Contains(trace.Message, tc.wantValue) {
				t.Errorf("Message = %q, want it to contain %q", trace.Message, tc.wantValue)
			}
			if len(trace.Causes) != 0 {
				t.Errorf("Causes = %d, want 0 (recovered error duplicated?)", len(trace.Causes))
			}

			// Frames must match the captured Go stack exactly: no duplicates,
			// no lost frames.
			expected := traceback.ParseGoStack(panicErr.PanicStack())
			if len(trace.Frames) != len(expected) {
				t.Fatalf("frames = %d (%v), want %d (%v)", len(trace.Frames), richPanicFrameNames(trace.Frames), len(expected), richPanicFrameNames(expected))
			}
			for index := range expected {
				if trace.Frames[index].Name != expected[index].Name ||
					filepath.Clean(trace.Frames[index].Filename) != filepath.Clean(expected[index].Filename) ||
					trace.Frames[index].Lineno != expected[index].Lineno {
					t.Errorf("frame %d = %+v, want %+v", index, trace.Frames[index], expected[index])
				}
			}

			hits := 0
			testFrame := false
			for _, frame := range trace.Frames {
				if strings.Contains(frame.Name, tc.wantFrame) {
					hits++
					if frame.Filename == "" || frame.Lineno <= 0 {
						t.Errorf("frame %q missing source position: %+v", tc.wantFrame, frame)
						continue
					}
					line := richPanicLineAt(t, frame.Filename, frame.Lineno)
					if !strings.Contains(line, tc.wantSource) {
						t.Errorf("frame %q source line = %q, want it to contain %q", tc.wantFrame, line, tc.wantSource)
					}
				}
				if strings.Contains(frame.Name, "TestPanicErrorExtractionRealPanics") {
					testFrame = true
				}
				if strings.HasPrefix(frame.Name, "created by") {
					t.Errorf("created-by line parsed as frame: %+v", frame)
				}
			}
			if hits != 1 {
				t.Errorf("frames containing %q = %d, want 1: %v", tc.wantFrame, hits, richPanicFrameNames(trace.Frames))
			}
			if !testFrame {
				t.Errorf("frames missing the test function: %v", richPanicFrameNames(trace.Frames))
			}

			// TracebackFromError and ExtractError agree.
			tb := traceback.TracebackFromError(panicErr)
			if !reflect.DeepEqual(tb.Trace, trace) {
				t.Errorf("TracebackFromError trace differs from ExtractError:\ngot:  %+v\nwant: %+v", tb.Trace, trace)
			}
		})
	}
}

func TestPanicProviderExtraction(t *testing.T) {
	stack := []byte("main.foo()\n\tloop.go:29 +0x10\nmain.bar()\n\tloop.go:30 +0x20\n")
	nestedStack := []byte("nested.fn()\n\tloop.go:31 +0x30\n")
	ownStack := []byte("provider.own()\n\tloop.go:31 +0x40\n")

	cases := []struct {
		name        string
		err         error
		wantMessage string
		wantFrames  []string
	}{
		{
			name:        "carrier string",
			err:         richPanicCarrier{value: "boom", stack: stack, message: "carrier"},
			wantMessage: "boom",
			wantFrames:  []string{"main.foo", "main.bar"},
		},
		{
			name:        "carrier error",
			err:         richPanicCarrier{value: errors.New("inner"), stack: stack, message: "carrier"},
			wantMessage: "inner",
			wantFrames:  []string{"main.foo", "main.bar"},
		},
		{
			name:        "panic error",
			err:         traceback.NewPanicErrorWithStack("boom", stack),
			wantMessage: "boom",
			wantFrames:  []string{"main.foo", "main.bar"},
		},
		{
			name:        "panic error wrapping error",
			err:         traceback.NewPanicErrorWithStack(errors.New("inner"), stack),
			wantMessage: "inner",
			wantFrames:  []string{"main.foo", "main.bar"},
		},
		{
			name: "nested carrier uses inner stack",
			err: richPanicCarrier{
				value:   richPanicCarrier{value: "nested", stack: nestedStack, message: "inner"},
				stack:   nil,
				message: "outer",
			},
			wantMessage: "nested",
			wantFrames:  []string{"nested.fn"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			traces := map[string]*traceback.Trace{
				"ExtractError":       traceback.ExtractError(tc.err),
				"TracebackFromError": traceback.TracebackFromError(tc.err).Trace,
				"ExtractPanic":       traceback.ExtractPanic(tc.err, nil),
				"TracebackFromPanic": traceback.TracebackFromPanic(tc.err, nil).Trace,
			}
			for source, trace := range traces {
				if trace == nil {
					t.Fatalf("%s returned nil trace", source)
				}
				if !strings.Contains(trace.Message, tc.wantMessage) {
					t.Errorf("%s message = %q, want it to contain %q", source, trace.Message, tc.wantMessage)
				}
				if got := richPanicFrameNames(trace.Frames); !reflect.DeepEqual(got, tc.wantFrames) {
					t.Errorf("%s frames = %v, want %v", source, got, tc.wantFrames)
				}
				if source == "ExtractError" && len(trace.Frames) == 2 {
					if filepath.Base(richPanicFrameFilename(trace.Frames[0])) != "loop.go" || trace.Frames[0].Lineno != 29 {
						t.Errorf("frame 0 = %+v", trace.Frames[0])
					}
					if filepath.Base(richPanicFrameFilename(trace.Frames[1])) != "loop.go" || trace.Frames[1].Lineno != 30 {
						t.Errorf("frame 1 = %+v", trace.Frames[1])
					}
				}
			}
		})
	}

	// An explicit stack supplied to ExtractPanic overrides the carrier's stack.
	explicitStack := []byte("override.fn()\n\tloop.go:31 +0x1\n")
	trace := traceback.ExtractPanic(
		richPanicCarrier{value: "boom", stack: stack, message: "carrier"},
		explicitStack,
	)
	if got := richPanicFrameNames(trace.Frames); !reflect.DeepEqual(got, []string{"override.fn"}) {
		t.Errorf("explicit stack frames = %v, want [override.fn]", got)
	}

	// WithExtractFrames overrides the carrier's stack as well.
	trace = traceback.ExtractError(
		traceback.NewPanicErrorWithStack("boom", stack),
		traceback.WithExtractFrames([]traceback.Frame{{Filename: "loop.go", Lineno: 29, Name: "override"}}),
	)
	if got := richPanicFrameNames(trace.Frames); !reflect.DeepEqual(got, []string{"override"}) {
		t.Errorf("WithExtractFrames frames = %v, want [override]", got)
	}

	// A carrier without a stack falls back to the recovered error's stack.
	own := uiStackError{msg: "own", stack: ownStack}
	trace = traceback.ExtractError(traceback.NewPanicErrorWithStack(own, nil))
	if trace == nil {
		t.Fatal("fallback trace is nil")
	}
	if !strings.Contains(trace.Message, "own") {
		t.Errorf("fallback message = %q", trace.Message)
	}
	if got := richPanicFrameNames(trace.Frames); !reflect.DeepEqual(got, []string{"provider.own"}) {
		t.Errorf("fallback frames = %v, want [provider.own]", got)
	}

	// A panic carrier used as a cause keeps its own stack and does not repeat
	// the recovered error as its cause.
	wrapped := fmt.Errorf("outer: %w", richPanicCarrier{value: "boom", stack: stack, message: "carrier"})
	trace = traceback.ExtractError(wrapped)
	if len(trace.Causes) != 1 {
		t.Fatalf("wrapped carrier causes = %d, want 1", len(trace.Causes))
	}
	if !strings.Contains(trace.Message, "outer: carrier") {
		t.Errorf("wrapper message = %q", trace.Message)
	}
	cause := trace.Causes[0]
	if !strings.Contains(cause.Message, "boom") {
		t.Errorf("panic cause message = %q", cause.Message)
	}
	if got := richPanicFrameNames(cause.Frames); !reflect.DeepEqual(got, []string{"main.foo", "main.bar"}) {
		t.Errorf("panic cause frames = %v, want [main.foo main.bar]", got)
	}

	// A recovered wrapping error keeps its own cause chain after the panic
	// stack, without duplicating the panic frames.
	root := errors.New("root")
	panicErr := traceback.NewPanicErrorWithStack(fmt.Errorf("mid: %w", root), stack)
	trace = traceback.ExtractError(panicErr)
	if len(trace.Causes) != 1 {
		t.Fatalf("recovered wrapping error causes = %d, want 1", len(trace.Causes))
	}
	if !strings.Contains(trace.Message, "mid: root") {
		t.Errorf("outer panic message = %q", trace.Message)
	}
	if got := richPanicFrameNames(trace.Frames); !reflect.DeepEqual(got, []string{"main.foo", "main.bar"}) {
		t.Errorf("outer panic frames = %v", got)
	}
	if !strings.Contains(trace.Causes[0].Message, "root") || len(trace.Causes[0].Frames) != 0 {
		t.Errorf("cause trace = %+v", trace.Causes[0])
	}

	// A nil carrier still renders without panicking.
	var nilPanic *traceback.PanicError
	trace = traceback.ExtractError(nilPanic)
	if trace == nil {
		t.Fatal("nil carrier trace is nil")
	}
}

// richPanicFrameFilename returns the filename of a frame.
func richPanicFrameFilename(frame traceback.Frame) string { return frame.Filename }

// debugStack captures the current goroutine stack, like runtime/debug.Stack.
func debugStack() []byte { return debug.Stack() }

// uiStackError supplies a Go stack trace for ExtractError.
type uiStackError struct {
	msg   string
	stack []byte
}

// Error implements error.
func (e uiStackError) Error() string { return e.msg }

// StackTrace returns the captured Go stack.
func (e uiStackError) StackTrace() []byte { return e.stack }

// RuntimeError is an error whose Go type name matches Python's built-in
// RuntimeError used by the Go-native traceback layout test.
type RuntimeError string

// Error implements error.
func (e RuntimeError) Error() string { return string(e) }

func TestPanicErrorTracebackRender(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	panicErr := traceback.NewPanicErrorWithStack(
		RuntimeError("bad"),
		tracebackStack("rich.LoopFirst", path),
	)
	tb := traceback.TracebackFromError(panicErr, traceback.WithTracebackWidth(100), traceback.WithTracebackExtraLines(1))
	got := tbRenderWith(t, false, 100, tb)
	for _, want := range []string{
		"s.go:2 in rich.LoopFirst",
		"First: index == 0,",
		"bad",
		"╭",
		"╰",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered traceback missing %q:\n%s", want, got)
		}
	}
}

func TestConsolePrintPanicAndPrintError(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	loopStack := tracebackStack("main.foo", path)
	realPanic := capturePanicError(richPanicMessage)

	t.Run("PrintPanic with real panic and explicit stack", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		// Recover a fresh panic to get its value and stack.
		var value any
		var stack []byte
		func() {
			defer func() {
				value = recover()
				stack = debugStack()
			}()
			richPanicMessage()
		}()
		console.PrintPanic(
			value,
			consolepkg.WithPrintTracebackStack(stack),
			consolepkg.WithPrintTracebackWidth(120),
			consolepkg.WithPrintTracebackExtraLines(0),
		)
		out := buffer.String()
		for _, want := range []string{
			"richPanicMessage",
			`panic("panic message from helper")`,
			"panic message from helper",
			"TestConsolePrintPanicAndPrintError",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintPanic captures stack when none given", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintPanic("recovered boom", consolepkg.WithPrintTracebackExtraLines(0))
		out := buffer.String()
		for _, want := range []string{
			"rich_panic_test.go",
			"TestConsolePrintPanicAndPrintError",
			"recovered boom",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintPanic with explicit loop stack", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintPanic(
			"stack boom",
			consolepkg.WithPrintTracebackStack(loopStack),
			consolepkg.WithPrintTracebackWidth(120),
			consolepkg.WithPrintTracebackExtraLines(0),
		)
		out := buffer.String()
		for _, want := range []string{"s.go:2", "main.foo", "First: index == 0,", "stack boom"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintPanic with carried panic error stack", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintPanic(
			traceback.NewPanicErrorWithStack("carried stack boom", loopStack),
			consolepkg.WithPrintTracebackWidth(120),
			consolepkg.WithPrintTracebackExtraLines(0),
		)
		out := buffer.String()
		for _, want := range []string{"s.go:2", "main.foo", "First: index == 0,", "carried stack boom"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintError with a plain Go error", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintError(errors.New("default error"), consolepkg.WithPrintTracebackExtraLines(0))
		out := buffer.String()
		if !strings.Contains(out, "default error") {
			t.Errorf("PrintError output = %q", out)
		}
	})

	t.Run("PrintError with stack option", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintError(
			errors.New("stacked error"),
			consolepkg.WithPrintTracebackStack(loopStack),
			consolepkg.WithPrintTracebackWidth(120),
			consolepkg.WithPrintTracebackExtraLines(0),
		)
		out := buffer.String()
		for _, want := range []string{"s.go:2", "main.foo", "First: index == 0,", "stacked error"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintError output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintError with wrapped error", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		root := errors.New("root cause")
		console.PrintError(fmt.Errorf("outer: %w", root), consolepkg.WithPrintTracebackWidth(120), consolepkg.WithPrintTracebackExtraLines(0))
		out := buffer.String()
		for _, want := range []string{"outer: root cause", "caused by", "root cause"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintError chain output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintError with panic error value", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintError(realPanic, consolepkg.WithPrintTracebackWidth(120), consolepkg.WithPrintTracebackExtraLines(0))
		out := buffer.String()
		for _, want := range []string{"richPanicMessage", "panic message from helper"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintError output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintPanic with error value", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintPanic(errors.New("panic error value"), consolepkg.WithPrintTracebackExtraLines(0))
		out := buffer.String()
		for _, want := range []string{"rich_panic_test.go", "panic error value"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("PrintPanic options are applied", func(t *testing.T) {
		console, buffer := uiTestConsole(consolepkg.WithWidth(120))
		console.PrintPanic(
			"options boom",
			consolepkg.WithPrintTracebackStack(loopStack),
			consolepkg.WithPrintTracebackWidth(70),
			consolepkg.WithPrintTracebackCodeWidth(30),
			consolepkg.WithPrintTracebackExtraLines(1),
			consolepkg.WithPrintTracebackTheme("ansi_light"),
			consolepkg.WithPrintTracebackWordWrap(true),
			consolepkg.WithPrintTracebackIndentGuides(false),
			consolepkg.WithPrintTracebackSuppress("does-not-match"),
			consolepkg.WithPrintTracebackMaxFrames(4),
		)
		out := buffer.String()
		for _, want := range []string{"options boom", "s.go:2", "main.foo"} {
			if !strings.Contains(out, want) {
				t.Errorf("PrintPanic with options missing %q:\n%s", want, out)
			}
		}
	})
}

func TestConsoleTryPrintPanicAndError(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	loopStack := tracebackStack("main.foo", path)

	// TryPrintPanic renders the traceback and returns nil.
	successConsole, successBuffer := uiTestConsole(consolepkg.WithWidth(120))
	if err := successConsole.TryPrintPanic(
		"try panic",
		consolepkg.WithPrintTracebackStack(loopStack),
		consolepkg.WithPrintTracebackWidth(120),
		consolepkg.WithPrintTracebackExtraLines(0),
	); err != nil {
		t.Fatalf("TryPrintPanic() = %v", err)
	}
	if got := successBuffer.String(); !strings.Contains(got, "try panic") || !strings.Contains(got, "s.go:2") {
		t.Fatalf("TryPrintPanic output = %q", got)
	}

	// TryPrintError renders the error and returns nil.
	errorConsole, errorBuffer := uiTestConsole(consolepkg.WithWidth(120))
	if err := errorConsole.TryPrintError(
		errors.New("try boom"),
		consolepkg.WithPrintTracebackWidth(120),
		consolepkg.WithPrintTracebackExtraLines(0),
	); err != nil {
		t.Fatalf("TryPrintError() = %v", err)
	}
	if got := errorBuffer.String(); !strings.Contains(got, "try boom") {
		t.Fatalf("TryPrintError output = %q", got)
	}

	// Errors are reported as *core.ConsoleError for a nil error.
	nilConsole, nilBuffer := uiTestConsole(consolepkg.WithWidth(120))
	if err := nilConsole.TryPrintError(nil); err == nil {
		t.Error("TryPrintError(nil) = nil, want error")
	} else {
		var consoleErr *core.ConsoleError
		if !errors.As(err, &consoleErr) {
			t.Errorf("TryPrintError(nil) error = %T, want *core.ConsoleError", err)
		}
	}
	if nilBuffer.Len() != 0 {
		t.Fatalf("failed TryPrintError wrote output: %q", nilBuffer.String())
	}
}

func TestInstallTracebackNilStack(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	loopStack := tracebackStack("main.foo", path)
	cases := []struct {
		name      string
		recovered any
		stack     []byte
		want      []string
	}{
		{
			name:      "nil stack captured",
			recovered: "install boom",
			stack:     nil,
			want: []string{
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"handler(tc.recovered, tc.stack)",
				"install boom",
			},
		},
		{
			name:      "empty stack captured",
			recovered: "empty boom",
			stack:     []byte{},
			want: []string{
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"empty boom",
			},
		},
		{
			name:      "explicit stack",
			recovered: "stack boom",
			stack:     loopStack,
			want: []string{
				"s.go:2",
				"main.foo",
				"First: index == 0,",
				"stack boom",
			},
		},
		{
			name:      "panic error carries stack",
			recovered: traceback.NewPanicErrorWithStack("carried boom", loopStack),
			stack:     nil,
			want: []string{
				"s.go:2",
				"main.foo",
				"First: index == 0,",
				"carried boom",
			},
		},
		{
			name:      "error with nil stack",
			recovered: errors.New("handler error"),
			stack:     nil,
			want: []string{
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"handler error",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := uiTestConsole(consolepkg.WithWidth(120))
			handler := traceback.InstallTraceback(
				traceback.WithInstallConsole(console),
				traceback.WithInstallWidth(120),
				traceback.WithInstallExtraLines(0),
			)
			handler(tc.recovered, tc.stack)
			out := buffer.String()
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("handler output missing %q:\n%s", want, out)
				}
			}
			if strings.Contains(out, "PanicError:") {
				t.Errorf("handler rendered the bare carrier error:\n%s", out)
			}
		})
	}
}
