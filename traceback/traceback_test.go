package traceback

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"unicode/utf8"

	consolepkg "github.com/chhongzh/go-rich/console"
)

// panicDivideByZero panics with an integer division by zero at runtime.
func panicDivideByZero() {
	zero := strings.Count("abc", "x")
	_ = 1 / zero
}

func capturePanic(fn func()) (recovered any, stack []byte) {
	defer func() {
		if value := recover(); value != nil {
			recovered = value
			stack = debug.Stack()
		}
	}()
	fn()
	return nil, nil
}

func renderTraceback(t *testing.T, tb *Traceback) string {
	t.Helper()
	console, buffer := exportTestConsole(consolepkg.WithWidth(100), consolepkg.WithColorSystem(nil))
	console.Print(tb)
	return buffer.String()
}

func writeSourceFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write source file: %v", err)
	}
	return path
}

func TestParseGoStack(t *testing.T) {
	stack := []byte("goroutine 1 [running]:\n" +
		"main.divide(0x2, 0x0)\n" +
		"\tC:/proj/main.go:10 +0x25\n" +
		"main.main()\n" +
		"\tC:/proj/main.go:20 +0x15\n" +
		"created by main.init\n" +
		"\tC:/proj/main.go:5 +0x1\n")
	frames := ParseGoStack(stack)
	if len(frames) != 2 {
		t.Fatalf("frames = %d, want 2: %+v", len(frames), frames)
	}
	if frames[0].Name != "main.divide" || frames[0].Filename != "C:/proj/main.go" || frames[0].Lineno != 10 {
		t.Errorf("frame 0 = %+v", frames[0])
	}
	if frames[1].Name != "main.main" || frames[1].Filename != "C:/proj/main.go" || frames[1].Lineno != 20 {
		t.Errorf("frame 1 = %+v", frames[1])
	}
	if got := ParseGoStack(nil); got != nil {
		t.Errorf("ParseGoStack(nil) = %+v, want nil", got)
	}
}

func TestExtractPanicRealPanic(t *testing.T) {
	recovered, stack := capturePanic(panicDivideByZero)
	if recovered == nil {
		t.Fatal("panicDivideByZero did not panic")
	}
	trace := ExtractPanic(recovered, stack)
	if trace.Message != "panic: runtime error: integer divide by zero" {
		t.Fatalf("Message = %q", trace.Message)
	}
	if len(trace.Frames) == 0 {
		t.Fatal("ExtractPanic returned no frames")
	}
	found := false
	for _, frame := range trace.Frames {
		if !strings.Contains(frame.Name, "panicDivideByZero") {
			continue
		}
		found = true
		if frame.Filename == "" || frame.Lineno <= 0 {
			t.Fatalf("frame missing source position: %+v", frame)
		}
		lines, ok := TracebackReadLines(frame.Filename)
		if !ok || frame.Lineno > len(lines) {
			t.Fatalf("cannot read source %s:%d", frame.Filename, frame.Lineno)
		}
		if !strings.Contains(lines[frame.Lineno-1], "1 / zero") {
			t.Errorf("source line = %q, want division", lines[frame.Lineno-1])
		}
	}
	if !found {
		t.Fatalf("panicDivideByZero frame missing: %+v", trace.Frames)
	}
	if len(trace.Causes) != 0 {
		t.Errorf("Causes = %+v, want none", trace.Causes)
	}
}

func TestExtractPanicValues(t *testing.T) {
	stack := []byte("main.foo()\n\tloop.go:29 +0x10\n")
	cases := []struct {
		name    string
		value   any
		message string
	}{
		{"string", "boom", "panic: string: boom"},
		{"int", 42, "panic: int: 42"},
		{"error", errors.New("runtime error: bad"), "panic: runtime error: bad"},
		{"nil", nil, "panic: <nil>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			trace := ExtractPanic(tc.value, stack)
			if trace.Message != tc.message {
				t.Errorf("Message = %q, want %q", trace.Message, tc.message)
			}
			if len(trace.Frames) != 1 || trace.Frames[0].Name != "main.foo" {
				t.Errorf("Frames = %+v", trace.Frames)
			}
		})
	}
}

func TestExtractPanicProvider(t *testing.T) {
	stack := []byte("main.foo()\n\tloop.go:29 +0x10\nmain.bar()\n\tloop.go:30 +0x20\n")
	panicErr := NewPanicErrorWithStack("boom", stack)
	for name, trace := range map[string]*Trace{
		"ExtractPanic":       ExtractPanic(panicErr, nil),
		"ExtractError":       ExtractError(panicErr),
		"TracebackFromPanic": TracebackFromPanic(panicErr, nil).Trace,
		"TracebackFromError": TracebackFromError(panicErr).Trace,
	} {
		if trace.Message != "panic: string: boom" {
			t.Errorf("%s Message = %q", name, trace.Message)
		}
		if len(trace.Frames) != 2 || trace.Frames[0].Name != "main.foo" || trace.Frames[1].Name != "main.bar" {
			t.Errorf("%s Frames = %+v", name, trace.Frames)
		}
	}

	// An explicit stack overrides the carrier's stack.
	override := []byte("override.fn()\n\tloop.go:31 +0x1\n")
	trace := ExtractPanic(panicErr, override)
	if len(trace.Frames) != 1 || trace.Frames[0].Name != "override.fn" {
		t.Errorf("explicit stack frames = %+v", trace.Frames)
	}

	// WithExtractFrames overrides the carrier's stack too.
	trace = ExtractError(panicErr, WithExtractFrames([]Frame{{Filename: "loop.go", Lineno: 29, Name: "override"}}))
	if len(trace.Frames) != 1 || trace.Frames[0].Name != "override" {
		t.Errorf("WithExtractFrames frames = %+v", trace.Frames)
	}
}

type stackBytesError struct {
	message string
	stack   []byte
}

func (e stackBytesError) Error() string      { return e.message }
func (e stackBytesError) StackTrace() []byte { return e.stack }

func TestExtractErrorFramesFromStackTrace(t *testing.T) {
	stack := []byte("pkg.work()\n\twork.go:12 +0x5\n")
	trace := ExtractError(stackBytesError{message: "failed", stack: stack})
	if trace.Message != "error: failed" {
		t.Fatalf("Message = %q", trace.Message)
	}
	if len(trace.Frames) != 1 || trace.Frames[0].Name != "pkg.work" || trace.Frames[0].Lineno != 12 {
		t.Fatalf("Frames = %+v", trace.Frames)
	}
}

func TestExtractErrorCauses(t *testing.T) {
	root := errors.New("root")
	inner := fmt.Errorf("inner: %w", root)
	outer := fmt.Errorf("outer: %w", inner)
	trace := ExtractError(outer)
	if trace.Message != "error: outer: inner: root" {
		t.Fatalf("Message = %q", trace.Message)
	}
	if len(trace.Causes) != 1 || trace.Causes[0].Message != "inner: root" {
		t.Fatalf("Causes = %+v", trace.Causes)
	}
	if len(trace.Causes[0].Causes) != 1 || trace.Causes[0].Causes[0].Message != "root" {
		t.Fatalf("nested causes = %+v", trace.Causes[0].Causes)
	}

	joined := errors.Join(errors.New("left"), errors.New("right"))
	joinedTrace := ExtractError(fmt.Errorf("wrapped: %w", joined))
	if joinedTrace.Message != "error: wrapped: left\nright" {
		t.Fatalf("joined Message = %q", joinedTrace.Message)
	}
	if len(joinedTrace.Causes) != 1 {
		t.Fatalf("joined causes = %d, want 1", len(joinedTrace.Causes))
	}
	innerCauses := joinedTrace.Causes[0].Causes
	if len(innerCauses) != 2 || innerCauses[0].Message != "left" || innerCauses[1].Message != "right" {
		t.Fatalf("joined inner causes = %+v", innerCauses)
	}

	// Panic values that are errors keep their Unwrap chain as causes.
	panicErr := NewPanicErrorWithStack(fmt.Errorf("mid: %w", root), []byte("main.foo()\n\tloop.go:29 +0x10\n"))
	panicTrace := ExtractError(panicErr)
	if panicTrace.Message != "panic: mid: root" {
		t.Fatalf("panic wrapping Message = %q", panicTrace.Message)
	}
	if len(panicTrace.Causes) != 1 || panicTrace.Causes[0].Message != "root" {
		t.Fatalf("panic wrapping Causes = %+v", panicTrace.Causes)
	}
}

// selfUnwrapError unwraps to itself, exercising cycle protection.
type selfUnwrapError struct{}

func (selfUnwrapError) Error() string   { return "self" }
func (e selfUnwrapError) Unwrap() error { return e }

func TestExtractErrorCycle(t *testing.T) {
	trace := ExtractError(selfUnwrapError{})
	if trace.Message != "error: self" {
		t.Fatalf("Message = %q", trace.Message)
	}
	if len(trace.Causes) != 0 {
		t.Fatalf("Causes = %+v, want none", trace.Causes)
	}
}

func TestExtractOptions(t *testing.T) {
	stack := []byte("main.a()\n\tC:/proj/keep/a.go:1 +0x1\n" +
		"main.b()\n\tC:/proj/skip/b.go:2 +0x1\n" +
		"main.c()\n\tC:/proj/skip/c.go:3 +0x1\n" +
		"main.d()\n\tC:/proj/keep/d.go:4 +0x1\n")
	frames := ParseGoStack(stack)
	if len(frames) != 4 {
		t.Fatalf("frames = %d", len(frames))
	}

	suppressed := ExtractPanic("boom", stack, WithExtractSuppress("C:/proj/skip"))
	if len(suppressed.Frames) != 2 || suppressed.Frames[0].Name != "main.a" || suppressed.Frames[1].Name != "main.d" {
		t.Errorf("suppressed frames = %+v", suppressed.Frames)
	}

	limited := ExtractPanic("boom", stack, WithExtractMaxFrames(2))
	if len(limited.Frames) != 2 || limited.Frames[1].Name != "main.b" {
		t.Errorf("limited frames = %+v", limited.Frames)
	}

	// A negative max frames keeps all frames.
	unlimited := ExtractPanic("boom", stack, WithExtractMaxFrames(-1))
	if len(unlimited.Frames) != 4 {
		t.Errorf("unlimited frames = %d, want 4", len(unlimited.Frames))
	}
}

func TestPanicErrorMethods(t *testing.T) {
	inner := errors.New("inner")
	err := NewPanicErrorWithStack(inner, []byte("main.f()\n\tloop.go:1 +0x1\n"))
	if err.Error() != "panic: inner" {
		t.Errorf("Error() = %q", err.Error())
	}
	if !errors.Is(err, inner) {
		t.Error("errors.Is(err, inner) = false")
	}
	if got, ok := err.PanicValue().(error); !ok || !errors.Is(got, inner) {
		t.Errorf("PanicValue() = %v", err.PanicValue())
	}
	if len(err.PanicStack()) == 0 || len(err.StackTrace()) == 0 {
		t.Error("PanicStack/StackTrace empty")
	}
	original := []byte("stack")
	copied := NewPanicErrorWithStack("x", original)
	original[0] = 'X'
	if copied.PanicStack()[0] != 's' {
		t.Error("NewPanicErrorWithStack did not copy the stack")
	}
	var nilErr *PanicError
	if nilErr.Error() != "panic: <nil>" || nilErr.PanicValue() != nil || nilErr.PanicStack() != nil || nilErr.Unwrap() != nil {
		t.Error("nil *PanicError methods not nil-safe")
	}
}

func TestRenderPanicTraceback(t *testing.T) {
	recovered, stack := capturePanic(panicDivideByZero)
	tb := TracebackFromPanic(recovered, stack, WithTracebackWidth(80), WithTracebackExtraLines(0))
	out := renderTraceback(t, tb)
	for _, want := range []string{
		"Panic traceback",
		"panicDivideByZero",
		"panic: ",
		"runtime error: integer divide by zero",
		"1 / zero",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderErrorWithCauses(t *testing.T) {
	root := errors.New("root cause")
	err := fmt.Errorf("outer: %w", root)
	out := renderTraceback(t, TracebackFromError(err, WithTracebackWidth(80), WithTracebackExtraLines(0)))
	for _, want := range []string{"error: outer: root cause", "caused by: root cause"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderFramesAndSource(t *testing.T) {
	path := writeSourceFile(t, "sample.go", "package main\n\nfunc one() int {\n\tzero := 0\n\treturn 1 / zero\n}\n")
	trace := &Trace{
		Message: "error: failed",
		Frames:  []Frame{{Filename: path, Lineno: 5, Name: "main.one"}},
	}
	out := renderTraceback(t, NewTraceback(trace, WithTracebackWidth(80), WithTracebackExtraLines(1)))
	for _, want := range []string{"Error traceback", "sample.go", "main.one", "return 1 / zero"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderSuppress(t *testing.T) {
	path := writeSourceFile(t, "sample.go", "package main\nfunc main() {}\n")
	frames := []Frame{{Filename: path, Lineno: 2, Name: "main.main"}}
	plain := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackExtraLines(1)))
	if !strings.Contains(plain, "func main() {}") {
		t.Fatalf("unsuppressed output missing source:\n%s", plain)
	}
	suppressed := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames},
		WithTracebackExtraLines(1), WithTracebackSuppress(filepath.Dir(path))))
	if strings.Contains(suppressed, "func main() {}") {
		t.Errorf("suppressed output contains source:\n%s", suppressed)
	}
	if !strings.Contains(suppressed, "main.main") {
		t.Errorf("suppressed output missing frame header:\n%s", suppressed)
	}
}

func TestRenderMaxFramesElision(t *testing.T) {
	frames := make([]Frame, 10)
	for index := range frames {
		frames[index] = Frame{Filename: "nonexistent.go", Lineno: index + 1, Name: fmt.Sprintf("main.f%d", index)}
	}
	out := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackMaxFrames(4)))
	if !strings.Contains(out, "... 6 frames hidden ...") {
		t.Errorf("output missing elision:\n%s", out)
	}
	for _, hidden := range []string{"main.f2", "main.f5", "main.f7"} {
		if strings.Contains(out, hidden) {
			t.Errorf("hidden frame %q rendered:\n%s", hidden, out)
		}
	}
	for _, visible := range []string{"main.f0", "main.f1", "main.f8", "main.f9"} {
		if !strings.Contains(out, visible) {
			t.Errorf("visible frame %q missing:\n%s", visible, out)
		}
	}
	if WithTracebackMaxFrames(0) == nil {
		t.Fatal("nil option")
	}
	noLimit := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackMaxFrames(0)))
	if strings.Contains(noLimit, "frames hidden") {
		t.Errorf("no-limit output elided frames:\n%s", noLimit)
	}
}

func TestRenderWordWrap(t *testing.T) {
	path := writeSourceFile(t, "wrap.go", "package main\nvar text = \"alpha beta gamma delta epsilon zeta eta theta\"\n")
	frames := []Frame{{Filename: path, Lineno: 2, Name: "main.init"}}
	base := []TracebackOption{WithTracebackExtraLines(0), WithTracebackCodeWidth(18)}
	noWrap := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames}, append(base, WithTracebackWordWrap(false))...))
	wrapped := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames}, append(base, WithTracebackWordWrap(true))...))
	if noWrap == wrapped {
		t.Errorf("word wrap made no difference:\n%s", noWrap)
	}
	if strings.Contains(noWrap, "theta") {
		t.Errorf("unwrapped output was not clipped:\n%s", noWrap)
	}
	if !strings.Contains(wrapped, "theta") {
		t.Errorf("wrapped output lost the tail:\n%s", wrapped)
	}
}

func TestRenderTheme(t *testing.T) {
	path := writeSourceFile(t, "theme.go", "package main\nfunc main() {}\n")
	frames := []Frame{{Filename: path, Lineno: 2, Name: "main.main"}}
	consoleA, bufferA := exportTestConsole(consolepkg.WithWidth(80))
	consoleB, bufferB := exportTestConsole(consolepkg.WithWidth(80))
	consoleA.Print(NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackExtraLines(0), WithTracebackTheme("ansi_dark")))
	consoleB.Print(NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackExtraLines(0), WithTracebackTheme("ansi_light")))
	if bufferA.String() == bufferB.String() {
		t.Error("theme change produced identical output")
	}
	if GetTracebackTheme("unknown").Name != "ansi_dark" {
		t.Errorf("unknown theme fell back to %q", GetTracebackTheme("unknown").Name)
	}
}

func TestRenderWidth(t *testing.T) {
	path := writeSourceFile(t, "wide.go", "package main\nvar text = \""+strings.Repeat("word ", 30)+"\"\n")
	frames := []Frame{{Filename: path, Lineno: 2, Name: "main.init"}}
	out := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames},
		WithTracebackWidth(30), WithTracebackExtraLines(0), WithTracebackIndentGuides(false)))
	maxWidth := 0
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if width := utf8.RuneCountInString(line); width > maxWidth {
			maxWidth = width
		}
	}
	if maxWidth > 30 {
		t.Errorf("render width = %d, want <= 30:\n%s", maxWidth, out)
	}
	// A negative width removes the constraint.
	tb := NewTraceback(&Trace{Message: "error: boom", Frames: frames}, WithTracebackWidth(-1), WithTracebackCodeWidth(-1))
	if tb.Width != nil || tb.CodeWidth != nil {
		t.Error("negative width should clear the constraint")
	}
}

func TestNewTracebackNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewTraceback(nil) did not panic")
		}
	}()
	NewTraceback(nil)
}

func TestInstallTraceback(t *testing.T) {
	console, buffer := exportTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	handler := InstallTraceback(
		WithInstallConsole(console),
		WithInstallWidth(70),
		WithInstallCodeWidth(60),
		WithInstallExtraLines(0),
		WithInstallTheme("ansi_dark"),
		WithInstallWordWrap(true),
		WithInstallIndentGuides(false),
		WithInstallSuppress("/no/such/path"),
		WithInstallMaxFrames(10),
	)
	handler("boom", []byte("main.boom()\n\tsample.go:1 +0x1\n"))
	out := buffer.String()
	for _, want := range []string{"Panic traceback", "panic: string: boom", "main.boom"} {
		if !strings.Contains(out, want) {
			t.Errorf("installed handler output missing %q:\n%s", want, out)
		}
	}

	buffer.Reset()
	handler("captured", nil)
	out = buffer.String()
	if !strings.Contains(out, "panic: string: captured") || !strings.Contains(out, "Panic traceback") {
		t.Errorf("handler with nil stack output:\n%s", out)
	}
}

func TestConsolePrintPanicAndError(t *testing.T) {
	console, buffer := exportTestConsole(consolepkg.WithWidth(90), consolepkg.WithColorSystem(nil))
	stack := []byte("main.handler()\n\tC:/proj/handler.go:7 +0x9\n")

	console.PrintPanic("boom", consolepkg.WithPrintTracebackStack(stack))
	out := buffer.String()
	for _, want := range []string{"Panic traceback", "panic: string: boom", "main.handler"} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintPanic output missing %q:\n%s", want, out)
		}
	}

	buffer.Reset()
	console.PrintPanic("wrapped", consolepkg.WithPrintTracebackStack(stack),
		consolepkg.WithPrintTracebackWidth(60),
		consolepkg.WithPrintTracebackCodeWidth(50),
		consolepkg.WithPrintTracebackExtraLines(1),
		consolepkg.WithPrintTracebackTheme("ansi_light"),
		consolepkg.WithPrintTracebackWordWrap(true),
		consolepkg.WithPrintTracebackIndentGuides(false),
		consolepkg.WithPrintTracebackSuppress("/no/such"),
		consolepkg.WithPrintTracebackMaxFrames(20),
	)
	if got := buffer.String(); !strings.Contains(got, "panic: string: wrapped") {
		t.Errorf("PrintPanic with options output:\n%s", got)
	}

	buffer.Reset()
	err := fmt.Errorf("outer: %w", errors.New("inner"))
	console.PrintError(err, consolepkg.WithPrintTracebackStack(stack))
	out = buffer.String()
	for _, want := range []string{"Error traceback", "error: outer: inner", "caused by: inner", "main.handler"} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintError output missing %q:\n%s", want, out)
		}
	}

	buffer.Reset()
	carried := NewPanicErrorWithStack("carried boom", []byte("main.foo()\n\tloop.go:29 +0x10\n"))
	console.PrintPanic(carried)
	if got := buffer.String(); !strings.Contains(got, "loop.go:29 in main.foo") || !strings.Contains(got, "carried boom") {
		t.Errorf("PrintPanic did not use the carried stack:\n%s", got)
	}

	if printErr := console.TryPrintError(nil); printErr == nil {
		t.Error("TryPrintError(nil) returned nil error")
	}
	buffer.Reset()
	if printErr := console.TryPrintPanic("try", consolepkg.WithPrintTracebackStack(stack)); printErr != nil {
		t.Errorf("TryPrintPanic error = %v", printErr)
	}
	if got := buffer.String(); !strings.Contains(got, "panic: string: try") {
		t.Errorf("TryPrintPanic output:\n%s", got)
	}
}

func TestRenderZeroValueHelpers(t *testing.T) {
	console, _ := exportTestConsole(consolepkg.WithWidth(80))
	options := console.Options()
	var stackRenderable tracebackStackRenderable
	if got := stackRenderable.Render(console, options); got != nil {
		t.Errorf("zero renderable = %+v", got)
	}
	if got := stackRenderable.Measure(console, options); got.Minimum != 0 || got.Maximum != options.MaxWidth {
		t.Errorf("stack renderable measure = %+v", got)
	}
	var body tracebackStackBody
	if got := body.Render(console, options); got != nil {
		t.Errorf("zero body = %+v", got)
	}
	if got := body.Measure(console, options); got.Minimum != 0 || got.Maximum != options.MaxWidth {
		t.Errorf("body measure = %+v", got)
	}
	segments := TracebackSegments{{Text: "abcd"}, {Text: "\n"}, {Text: "xy"}}
	if got := segments.Measure(console, options); got.Minimum != 4 || got.Maximum != 4 {
		t.Errorf("segments measure = %+v", got)
	}
	if len(segments.Render(console, options)) != 3 {
		t.Error("segments render mismatch")
	}
}

func TestRenderEmptyAndUnusualFrames(t *testing.T) {
	out := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom"}))
	if !strings.Contains(out, "error: boom") || strings.Contains(out, "traceback") {
		t.Errorf("message-only output:\n%s", out)
	}
	out = renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: []Frame{{Filename: "<autogenerated>", Lineno: 1, Name: "gen"}}}))
	if !strings.Contains(out, "<autogenerated>:1 in gen") {
		t.Errorf("pseudo-file frame output:\n%s", out)
	}
	missingOut := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: []Frame{{Filename: filepath.Join(t.TempDir(), "missing.go"), Lineno: 3, Name: "main.missing"}}}))
	if !strings.Contains(missingOut, "main.missing") {
		t.Errorf("missing file frame output:\n%s", missingOut)
	}
	// Files without a trailing newline and CRLF sources render cleanly.
	crlf := writeSourceFile(t, "crlf.go", "package main\r\nfunc main() {\r\n\tpanic(\"x\")\r\n}")
	out = renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: []Frame{{Filename: crlf, Lineno: 3, Name: "main.main"}}}, WithTracebackExtraLines(1)))
	if !strings.Contains(out, `panic("x")`) {
		t.Errorf("crlf source output:\n%s", out)
	}
}

func TestRenderIndentGuides(t *testing.T) {
	path := writeSourceFile(t, "guides.go", "package main\nfunc f() {\n\tif true {\n\t\tprintln(1)\n\t}\n}\n")
	frames := []Frame{{Filename: path, Lineno: 4, Name: "main.f"}}
	withGuides := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames},
		WithTracebackExtraLines(3), WithTracebackCodeWidth(40), WithTracebackIndentGuides(true)))
	withoutGuides := renderTraceback(t, NewTraceback(&Trace{Message: "error: boom", Frames: frames},
		WithTracebackExtraLines(3), WithTracebackCodeWidth(40), WithTracebackIndentGuides(false)))
	if withGuides == withoutGuides {
		t.Error("indent guides made no difference")
	}
}

func TestExtractErrorNilAndFormattingFailure(t *testing.T) {
	trace := ExtractError(nil)
	if trace.Message != "error: <nil>" {
		t.Errorf("ExtractError(nil) Message = %q", trace.Message)
	}
	trace = ExtractPanic(errors.New("boom"), nil)
	if trace.Message != "panic: boom" {
		t.Errorf("ExtractPanic(error) Message = %q", trace.Message)
	}
}
