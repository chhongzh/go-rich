package richtest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/traceback"
)

// RuntimeError is an error whose Go type name matches Python's built-in
// RuntimeError so that rendered tracebacks can be compared with the Python
// rich oracle output.
type RuntimeError string

// Error implements error.
func (e RuntimeError) Error() string { return string(e) }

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
		{"error with panicking Error", brokenErr, "panic: <exception str() failed>", brokenErr, brokenErr},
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
		wantType   string
		wantValue  string
		wantError  string
		wantFrame  string
		wantSource string
	}{
		{
			name:       "divide by zero",
			fn:         richPanicDivideByZero,
			wantType:   "errorString",
			wantValue:  "runtime error: integer divide by zero",
			wantError:  "panic: runtime error: integer divide by zero",
			wantFrame:  "richPanicDivideByZero",
			wantSource: "one / zero",
		},
		{
			name:       "nil dereference",
			fn:         func() { richPanicNilDeref() },
			wantType:   "errorString",
			wantValue:  "runtime error: invalid memory address or nil pointer dereference",
			wantError:  "panic: runtime error: invalid memory address or nil pointer dereference",
			wantFrame:  "richPanicNilDeref",
			wantSource: "return *pointer",
		},
		{
			name:       "string panic",
			fn:         richPanicMessage,
			wantType:   "string",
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
			if len(trace.Stacks) != 1 {
				t.Fatalf("ExtractError stacks = %d, want 1 (recovered error duplicated?)", len(trace.Stacks))
			}
			stack := trace.Stacks[0]
			if stack.ExcType != tc.wantType || stack.ExcValue != tc.wantValue {
				t.Errorf("stack = %s: %q, want %s: %q", stack.ExcType, stack.ExcValue, tc.wantType, tc.wantValue)
			}

			// Frames must match the captured stack exactly: no duplicates,
			// no lost frames.
			expected := traceback.TracebackProcessFrames(traceback.ParseGoStack(panicErr.PanicStack()), traceback.DefaultExtractConfig())
			if len(stack.Frames) != len(expected) {
				t.Fatalf("frames = %d (%v), want %d (%v)", len(stack.Frames), richPanicFrameNames(stack.Frames), len(expected), richPanicFrameNames(expected))
			}
			for index := range expected {
				if stack.Frames[index].Name != expected[index].Name ||
					stack.Frames[index].Filename != expected[index].Filename ||
					stack.Frames[index].Lineno != expected[index].Lineno {
					t.Errorf("frame %d = %+v, want %+v", index, stack.Frames[index], expected[index])
				}
			}

			hits := 0
			testFrame := false
			for _, frame := range stack.Frames {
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
				t.Errorf("frames containing %q = %d, want 1: %v", tc.wantFrame, hits, richPanicFrameNames(stack.Frames))
			}
			if !testFrame {
				t.Errorf("frames missing the test function: %v", richPanicFrameNames(stack.Frames))
			}

			// TracebackFromException and ExtractError agree.
			tb := traceback.TracebackFromException(panicErr)
			if !reflect.DeepEqual(tb.Trace, trace) {
				t.Errorf("TracebackFromException trace differs from ExtractError:\ngot:  %+v\nwant: %+v", tb.Trace, trace)
			}
		})
	}
}

func TestPanicProviderExtraction(t *testing.T) {
	stack := []byte("main.foo()\n\tloop.go:29 +0x10\nmain.bar()\n\tloop.go:30 +0x20\n")
	nestedStack := []byte("nested.fn()\n\tloop.go:31 +0x30\n")

	cases := []struct {
		name       string
		err        error
		wantType   string
		wantValue  string
		wantFrames []string
	}{
		{
			name:       "carrier string",
			err:        richPanicCarrier{value: "boom", stack: stack, message: "carrier"},
			wantType:   "string",
			wantValue:  "boom",
			wantFrames: []string{"main.foo", "main.bar"},
		},
		{
			name:       "carrier error",
			err:        richPanicCarrier{value: errors.New("inner"), stack: stack, message: "carrier"},
			wantType:   "errorString",
			wantValue:  "inner",
			wantFrames: []string{"main.foo", "main.bar"},
		},
		{
			name:       "panic error",
			err:        traceback.NewPanicErrorWithStack("boom", stack),
			wantType:   "string",
			wantValue:  "boom",
			wantFrames: []string{"main.foo", "main.bar"},
		},
		{
			name:       "panic error wrapping error",
			err:        traceback.NewPanicErrorWithStack(errors.New("inner"), stack),
			wantType:   "errorString",
			wantValue:  "inner",
			wantFrames: []string{"main.foo", "main.bar"},
		},
		{
			name: "nested carrier uses inner stack",
			err: richPanicCarrier{
				value:   richPanicCarrier{value: "nested", stack: nestedStack, message: "inner"},
				stack:   nil,
				message: "outer",
			},
			wantType:   "string",
			wantValue:  "nested",
			wantFrames: []string{"nested.fn"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			traces := map[string]*traceback.Trace{
				"ExtractError":           traceback.ExtractError(tc.err),
				"TracebackFromException": traceback.TracebackFromException(tc.err).Trace,
				"ExtractPanic":           traceback.ExtractPanic(tc.err, nil),
				"TracebackFromPanic":     traceback.TracebackFromPanic(tc.err, nil).Trace,
			}
			for source, trace := range traces {
				if len(trace.Stacks) != 1 {
					t.Fatalf("%s stacks = %d, want 1", source, len(trace.Stacks))
				}
				info := trace.Stacks[0]
				if info.ExcType != tc.wantType || info.ExcValue != tc.wantValue {
					t.Errorf("%s stack = %s: %q, want %s: %q", source, info.ExcType, info.ExcValue, tc.wantType, tc.wantValue)
				}
				if got := richPanicFrameNames(info.Frames); !reflect.DeepEqual(got, tc.wantFrames) {
					t.Errorf("%s frames = %v, want %v", source, got, tc.wantFrames)
				}
				if source == "ExtractError" {
					if len(info.Frames) == 2 {
						if filepath.Base(info.Frames[0].Filename) != "loop.go" || info.Frames[0].Lineno != 29 {
							t.Errorf("frame 0 = %+v", info.Frames[0])
						}
						if filepath.Base(info.Frames[1].Filename) != "loop.go" || info.Frames[1].Lineno != 30 {
							t.Errorf("frame 1 = %+v", info.Frames[1])
						}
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
	if got := richPanicFrameNames(trace.Stacks[0].Frames); !reflect.DeepEqual(got, []string{"override.fn"}) {
		t.Errorf("explicit stack frames = %v, want [override.fn]", got)
	}

	// WithExtractFrames overrides the carrier's stack as well.
	trace = traceback.ExtractError(
		traceback.NewPanicErrorWithStack("boom", stack),
		traceback.WithExtractFrames([]traceback.Frame{{Filename: "loop.go", Lineno: 29, Name: "override"}}),
	)
	if got := richPanicFrameNames(trace.Stacks[0].Frames); !reflect.DeepEqual(got, []string{"override"}) {
		t.Errorf("WithExtractFrames frames = %v, want [override]", got)
	}

	// A carrier without a stack falls back to the recovered error's frames.
	ownFrames := &uiFramesError{
		msg:    "own",
		frames: []traceback.Frame{{Filename: "loop.go", Lineno: 29, Name: "provider.own"}},
	}
	trace = traceback.ExtractError(traceback.NewPanicErrorWithStack(ownFrames, nil))
	if len(trace.Stacks) != 1 {
		t.Fatalf("fallback stacks = %d, want 1", len(trace.Stacks))
	}
	info := trace.Stacks[0]
	if info.ExcType != "uiFramesError" || info.ExcValue != "own" {
		t.Errorf("fallback stack = %s: %q", info.ExcType, info.ExcValue)
	}
	if got := richPanicFrameNames(info.Frames); !reflect.DeepEqual(got, []string{"provider.own"}) {
		t.Errorf("fallback frames = %v, want [provider.own]", got)
	}

	// A panic carrier used as a cause keeps its own stack and does not repeat
	// the recovered error as its cause.
	wrapped := fmt.Errorf("outer: %w", richPanicCarrier{value: "boom", stack: stack, message: "carrier"})
	trace = traceback.ExtractError(wrapped)
	if len(trace.Stacks) != 2 {
		t.Fatalf("wrapped carrier stacks = %d, want 2", len(trace.Stacks))
	}
	if trace.Stacks[0].ExcType != "wrapError" || trace.Stacks[0].ExcValue != "outer: carrier" || trace.Stacks[0].IsCause {
		t.Errorf("wrapper stack = %+v", trace.Stacks[0])
	}
	cause := trace.Stacks[1]
	if cause.ExcType != "string" || cause.ExcValue != "boom" || !cause.IsCause {
		t.Errorf("panic cause stack = %+v", cause)
	}
	if got := richPanicFrameNames(cause.Frames); !reflect.DeepEqual(got, []string{"main.foo", "main.bar"}) {
		t.Errorf("panic cause frames = %v, want [main.foo main.bar]", got)
	}

	// A recovered wrapping error keeps its own cause chain after the panic
	// stack, without duplicating the panic frames.
	root := errors.New("root")
	panicErr := traceback.NewPanicErrorWithStack(fmt.Errorf("mid: %w", root), stack)
	trace = traceback.ExtractError(panicErr)
	if len(trace.Stacks) != 2 {
		t.Fatalf("recovered wrapping error stacks = %d, want 2", len(trace.Stacks))
	}
	if trace.Stacks[0].ExcValue != "mid: root" || trace.Stacks[0].IsCause {
		t.Errorf("outer panic stack = %+v", trace.Stacks[0])
	}
	if got := richPanicFrameNames(trace.Stacks[0].Frames); !reflect.DeepEqual(got, []string{"main.foo", "main.bar"}) {
		t.Errorf("outer panic frames = %v", got)
	}
	if trace.Stacks[1].ExcValue != "root" || !trace.Stacks[1].IsCause || len(trace.Stacks[1].Frames) != 0 {
		t.Errorf("cause stack = %+v", trace.Stacks[1])
	}

	// A nil carrier still renders without panicking.
	var nilPanic *traceback.PanicError
	trace = traceback.ExtractError(nilPanic)
	if len(trace.Stacks) != 1 || trace.Stacks[0].ExcType != "None" {
		t.Errorf("nil carrier trace = %+v", trace)
	}
}

func TestPanicErrorTracebackMatchesPythonOracle(t *testing.T) {
	requireTracebackSources(t)
	want, ok := tbOracleCases["B_plain"]
	if !ok {
		t.Fatal("missing Python oracle case B_plain")
	}
	// The oracle output was produced by Python rich 15.1.0 for a traceback
	// with a single frame loop.go:28 in rich.LoopFirst and the exception
	// RuntimeError: bad. Feeding the same data through a PanicError must lay
	// out the panels, source lines and exception line identically.
	panicErr := traceback.NewPanicErrorWithStack(
		RuntimeError("bad"),
		[]byte("rich.LoopFirst()\n\tloop.go:28 +0x10\n"),
	)
	tb := traceback.TracebackFromException(panicErr, traceback.WithTracebackWidth(80), traceback.WithTracebackExtraLines(1))
	got := tbRenderWith(t, false, 80, tb)

	// Extraction normalizes the relative stack filename to an absolute path,
	// as Python rich does for frames extracted from real tracebacks. Normalize
	// it back to the oracle's relative path (keeping the panel line width) so
	// the remaining layout can be compared exactly.
	absPath, err := filepath.Abs("loop.go")
	if err != nil {
		t.Fatalf("filepath.Abs(loop.go): %v", err)
	}
	got = richPanicNormalizeFilename(got, absPath, "loop.go")
	if got != want {
		t.Fatalf("PanicError traceback differs from Python rich oracle:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// richPanicNormalizeFilename replaces a normalized absolute filename in a
// rendered panel with the oracle's relative filename, padding the panel line to
// keep its width.
func richPanicNormalizeFilename(rendered, absPath, relative string) string {
	lines := strings.Split(rendered, "\n")
	for index, line := range lines {
		if !strings.Contains(line, absPath) {
			continue
		}
		replaced := strings.ReplaceAll(line, absPath, relative)
		padding := utf8.RuneCountInString(line) - utf8.RuneCountInString(replaced)
		if padding <= 0 {
			lines[index] = replaced
			continue
		}
		if strings.HasSuffix(replaced, "│") {
			replaced = strings.TrimSuffix(replaced, "│") + strings.Repeat(" ", padding) + "│"
		} else {
			replaced += strings.Repeat(" ", padding)
		}
		lines[index] = replaced
	}
	return strings.Join(lines, "\n")
}

func TestPanicErrorPrintException(t *testing.T) {
	requireTracebackSources(t)
	loopStack := []byte("main.foo()\n\tloop.go:29 +0x10\n")
	realPanic := capturePanicError(richPanicMessage)

	cases := []struct {
		name string
		args []any
		want []string
	}{
		{
			name: "panic error direct",
			args: []any{realPanic, consolepkg.WithPrintExceptionWidth(120), consolepkg.WithPrintExceptionExtraLines(0)},
			want: []string{
				"Traceback (most recent call last)",
				"rich_panic_test.go",
				"richPanicMessage",
				`panic("panic message from helper")`,
				"string: panic message from helper",
				"TestPanicErrorPrintException",
			},
		},
		{
			name: "panic error option",
			args: []any{
				consolepkg.WithPrintExceptionError(realPanic),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"rich_panic_test.go",
				"richPanicMessage",
				"string: panic message from helper",
			},
		},
		{
			name: "panic option captures stack",
			args: []any{
				consolepkg.WithPrintExceptionPanic("recovered boom", nil),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"Traceback (most recent call last)",
				"rich_panic_test.go",
				"TestPanicErrorPrintException",
				"string: recovered boom",
			},
		},
		{
			name: "panic option explicit stack",
			args: []any{
				consolepkg.WithPrintExceptionPanic("stack boom", loopStack),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"loop.go:29 in main.foo",
				"First: index == 0,",
				"string: stack boom",
			},
		},
		{
			name: "panic option uses carried panic error stack",
			args: []any{
				consolepkg.WithPrintExceptionPanic(traceback.NewPanicErrorWithStack("carried stack boom", loopStack), nil),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"loop.go:29 in main.foo",
				"First: index == 0,",
				"string: carried stack boom",
			},
		},
		{
			name: "panic option error value",
			args: []any{
				consolepkg.WithPrintExceptionPanic(errors.New("panic error value"), nil),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"rich_panic_test.go",
				"errorString: panic error value",
			},
		},
		{
			name: "error with stack option",
			args: []any{
				consolepkg.WithPrintExceptionError(errors.New("stacked error")),
				consolepkg.WithPrintExceptionStack(loopStack),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{
				"loop.go:29 in main.foo",
				"First: index == 0,",
				"errorString: stacked error",
			},
		},
		{
			name: "error default",
			args: []any{
				errors.New("default error"),
				consolepkg.WithPrintExceptionWidth(120),
				consolepkg.WithPrintExceptionExtraLines(0),
			},
			want: []string{"errorString: default error"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := uiTestConsole(consolepkg.WithWidth(120))
			console.PrintException(tc.args...)
			out := buffer.String()
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("PrintException output missing %q:\n%s", want, out)
				}
			}
			if strings.Contains(out, "PanicError:") {
				t.Errorf("PrintException rendered the bare carrier error:\n%s", out)
			}
		})
	}
}

func TestConsoleTryPrintException(t *testing.T) {
	const missingMessage = "Value for 'trace' required if not called in except: block"
	console, buffer := uiTestConsole(consolepkg.WithWidth(80))

	// TryPrintException returns a *ConsoleError instead of panicking.
	err := console.TryPrintException()
	var consoleErr *core.ConsoleError
	if !errors.As(err, &consoleErr) {
		t.Fatalf("TryPrintException() error = %v, want *ConsoleError", err)
	}
	if consoleErr.Message != missingMessage {
		t.Errorf("TryPrintException() message = %q, want %q", consoleErr.Message, missingMessage)
	}

	// PrintException keeps panicking with the same *ConsoleError for
	// compatibility with existing callers and tests.
	func() {
		defer func() {
			recovered, ok := recover().(*core.ConsoleError)
			if !ok || recovered.Message != missingMessage {
				t.Fatalf("PrintException() panic = %v, want *ConsoleError %q", recovered, missingMessage)
			}
		}()
		console.PrintException()
	}()

	// Unsupported arguments follow the same split.
	err = console.TryPrintException(42)
	consoleErr = nil
	if !errors.As(err, &consoleErr) || !strings.Contains(consoleErr.Message, "unsupported PrintException argument int") {
		t.Errorf("TryPrintException(42) error = %v", err)
	}
	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("PrintException(42) did not panic")
			}
		}()
		console.PrintException(42)
	}()
	if buffer.Len() != 0 {
		t.Fatalf("failed PrintException calls wrote output: %q", buffer.String())
	}

	// The success path returns nil and renders the traceback.
	successConsole, successBuffer := uiTestConsole(consolepkg.WithWidth(120))
	if err := successConsole.TryPrintException(
		errors.New("try boom"),
		consolepkg.WithPrintExceptionWidth(120),
		consolepkg.WithPrintExceptionExtraLines(0),
	); err != nil {
		t.Fatalf("TryPrintException(err) = %v", err)
	}
	if got := successBuffer.String(); !strings.Contains(got, "errorString: try boom") {
		t.Fatalf("TryPrintException output = %q", got)
	}
}

func TestInstallTracebackNilStack(t *testing.T) {
	requireTracebackSources(t)
	loopStack := []byte("main.foo()\n\tloop.go:29 +0x10\n")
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
				"Traceback (most recent call last)",
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"handler(tc.recovered, tc.stack)",
				"string: install boom",
			},
		},
		{
			name:      "empty stack captured",
			recovered: "empty boom",
			stack:     []byte{},
			want: []string{
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"string: empty boom",
			},
		},
		{
			name:      "explicit stack",
			recovered: "stack boom",
			stack:     loopStack,
			want: []string{
				"loop.go:29 in main.foo",
				"First: index == 0,",
				"string: stack boom",
			},
		},
		{
			name:      "panic error carries stack",
			recovered: traceback.NewPanicErrorWithStack("carried boom", loopStack),
			stack:     nil,
			want: []string{
				"loop.go:29 in main.foo",
				"First: index == 0,",
				"string: carried boom",
			},
		},
		{
			name:      "error with nil stack",
			recovered: errors.New("handler error"),
			stack:     nil,
			want: []string{
				"rich_panic_test.go",
				"TestInstallTracebackNilStack",
				"errorString: handler error",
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
