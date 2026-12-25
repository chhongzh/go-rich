package console

import (
	"errors"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
)

// stubTracebackHooks installs hooks that record the forwarded options and
// restores the previous hooks when the test ends.
func stubTracebackHooks(t *testing.T, hooks core.TracebackHooks) {
	t.Helper()
	previous := core.GetTracebackHooks()
	core.SetTracebackHooks(hooks)
	t.Cleanup(func() { core.SetTracebackHooks(previous) })
}

func TestPrintPanicForwardsOptionsAndCapturesStack(t *testing.T) {
	var got core.PrintTracebackOptions
	var gotConsole core.Console
	stubTracebackHooks(t, core.TracebackHooks{
		PrintPanic: func(console core.Console, options core.PrintTracebackOptions) error {
			gotConsole = console
			got = options
			return nil
		},
	})
	c := NewConsole()

	c.PrintPanic("boom",
		WithPrintTracebackWidth(80),
		WithPrintTracebackCodeWidth(70),
		WithPrintTracebackExtraLines(5),
		WithPrintTracebackTheme("monokai"),
		WithPrintTracebackWordWrap(true),
		WithPrintTracebackIndentGuides(false),
		WithPrintTracebackSuppress("github.com/chhongzh/go-rich/internal"),
		WithPrintTracebackMaxFrames(20),
	)

	if gotConsole != c {
		t.Fatalf("hook console = %v, want the calling console", gotConsole)
	}
	if got.PanicValue != "boom" {
		t.Fatalf("PanicValue = %v, want boom", got.PanicValue)
	}
	if !got.HasStack || len(got.Stack) == 0 {
		t.Fatalf("Panic stack was not captured: hasStack=%v len=%d", got.HasStack, len(got.Stack))
	}
	if !strings.Contains(string(got.Stack), "TestPrintPanicForwardsOptionsAndCapturesStack") {
		t.Fatalf("captured stack does not contain the calling test frame:\n%s", got.Stack)
	}
	if got.Width != 80 || got.CodeWidth != 70 || got.ExtraLines != 5 {
		t.Fatalf("width options = (%d, %d, %d), want (80, 70, 5)", got.Width, got.CodeWidth, got.ExtraLines)
	}
	if got.Theme != "monokai" || !got.WordWrap || got.IndentGuides {
		t.Fatalf("style options = theme=%q wordWrap=%v indentGuides=%v", got.Theme, got.WordWrap, got.IndentGuides)
	}
	if len(got.Suppress) != 1 || got.Suppress[0] != "github.com/chhongzh/go-rich/internal" {
		t.Fatalf("Suppress = %v, want one entry", got.Suppress)
	}
	if got.MaxFrames != 20 {
		t.Fatalf("MaxFrames = %d, want 20", got.MaxFrames)
	}
}

func TestPrintPanicDefaults(t *testing.T) {
	var got core.PrintTracebackOptions
	stubTracebackHooks(t, core.TracebackHooks{
		PrintPanic: func(_ core.Console, options core.PrintTracebackOptions) error {
			got = options
			return nil
		},
	})

	NewConsole().PrintPanic(errors.New("crashed"))

	if got.Width != 100 || got.CodeWidth != 88 || got.ExtraLines != 3 || got.MaxFrames != 100 {
		t.Fatalf("defaults = width %d codeWidth %d extraLines %d maxFrames %d, want 100, 88, 3, 100",
			got.Width, got.CodeWidth, got.ExtraLines, got.MaxFrames)
	}
	if got.WordWrap {
		t.Fatal("WordWrap default should be false")
	}
	if !got.IndentGuides {
		t.Fatal("IndentGuides default should be true")
	}
	if got.Theme != "" || len(got.Suppress) != 0 {
		t.Fatalf("Theme = %q, Suppress = %v, want defaults", got.Theme, got.Suppress)
	}
	if !got.HasStack || len(got.Stack) == 0 {
		t.Fatal("default panic traceback should capture a stack")
	}
}

func TestPrintPanicExplicitStack(t *testing.T) {
	var got core.PrintTracebackOptions
	stubTracebackHooks(t, core.TracebackHooks{
		PrintPanic: func(_ core.Console, options core.PrintTracebackOptions) error {
			got = options
			return nil
		},
	})
	stack := []byte("goroutine 1 [running]:\nmain.main()\n\tC:/src/main.go:10 +0x1d\n")

	NewConsole().PrintPanic("boom", WithPrintTracebackStack(stack))

	if !got.HasStack {
		t.Fatal("HasStack should be true for an explicit stack")
	}
	if string(got.Stack) != string(stack) {
		t.Fatalf("Stack = %q, want the explicit stack", got.Stack)
	}
}

func TestPrintPanicNilStackCaptures(t *testing.T) {
	var got core.PrintTracebackOptions
	stubTracebackHooks(t, core.TracebackHooks{
		PrintPanic: func(_ core.Console, options core.PrintTracebackOptions) error {
			got = options
			return nil
		},
	})

	NewConsole().PrintPanic("boom", WithPrintTracebackStack(nil))

	if !got.HasStack || len(got.Stack) == 0 {
		t.Fatalf("a nil stack option should capture a stack: hasStack=%v len=%d", got.HasStack, len(got.Stack))
	}
}

func TestTryPrintPanicWithoutHooks(t *testing.T) {
	stubTracebackHooks(t, core.TracebackHooks{})
	c := NewConsole()

	err := c.TryPrintPanic("boom")
	if err == nil {
		t.Fatal("TryPrintPanic without hooks should return an error")
	}
	if !strings.Contains(err.Error(), "traceback support is not registered") {
		t.Fatalf("error = %q, want registration hint", err)
	}
	var consoleErr *core.ConsoleError
	if !errors.As(err, &consoleErr) {
		t.Fatalf("error type = %T, want *core.ConsoleError", err)
	}

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("PrintPanic without hooks should panic")
		}
		if _, ok := recovered.(*core.ConsoleError); !ok {
			t.Fatalf("panic value = %T, want *core.ConsoleError", recovered)
		}
	}()
	c.PrintPanic("boom")
}

func TestTryPrintPanicPropagatesHookError(t *testing.T) {
	sentinel := errors.New("render failed")
	stubTracebackHooks(t, core.TracebackHooks{
		PrintPanic: func(_ core.Console, _ core.PrintTracebackOptions) error {
			return sentinel
		},
	})
	c := NewConsole()

	if err := c.TryPrintPanic("boom"); !errors.Is(err, sentinel) {
		t.Fatalf("TryPrintPanic error = %v, want sentinel", err)
	}

	defer func() {
		recovered := recover()
		if !errors.Is(asError(recovered), sentinel) {
			t.Fatalf("PrintPanic panic = %v, want sentinel", recovered)
		}
	}()
	c.PrintPanic("boom")
}

func TestPrintErrorForwardsOptions(t *testing.T) {
	var got core.PrintTracebackOptions
	stubTracebackHooks(t, core.TracebackHooks{
		PrintError: func(_ core.Console, options core.PrintTracebackOptions) error {
			got = options
			return nil
		},
	})
	sentinel := errors.New("disk full")
	stack := []byte("goroutine 1 [running]:\ndisk.Fill()\n\tC:/src/disk.go:7 +0x10\n")

	NewConsole().PrintError(sentinel,
		WithPrintTracebackWidth(60),
		WithPrintTracebackStack(stack),
	)

	if !errors.Is(got.Err, sentinel) {
		t.Fatalf("Err = %v, want sentinel", got.Err)
	}
	if got.PanicValue != nil {
		t.Fatalf("PanicValue = %v, want nil for PrintError", got.PanicValue)
	}
	if got.Width != 60 || got.CodeWidth != 88 || got.ExtraLines != 3 || got.MaxFrames != 100 {
		t.Fatalf("options = width %d codeWidth %d extraLines %d maxFrames %d", got.Width, got.CodeWidth, got.ExtraLines, got.MaxFrames)
	}
	if !got.IndentGuides || got.WordWrap {
		t.Fatalf("IndentGuides=%v WordWrap=%v, want true, false", got.IndentGuides, got.WordWrap)
	}
	if !got.HasStack || string(got.Stack) != string(stack) {
		t.Fatalf("Stack = %q (hasStack=%v), want explicit stack", got.Stack, got.HasStack)
	}
}

func TestPrintErrorWithoutStackDoesNotCapture(t *testing.T) {
	var got core.PrintTracebackOptions
	stubTracebackHooks(t, core.TracebackHooks{
		PrintError: func(_ core.Console, options core.PrintTracebackOptions) error {
			got = options
			return nil
		},
	})

	NewConsole().PrintError(errors.New("plain"))

	if got.HasStack || len(got.Stack) != 0 {
		t.Fatalf("PrintError without a stack option should not capture a stack: hasStack=%v len=%d", got.HasStack, len(got.Stack))
	}
}

func TestTryPrintErrorNil(t *testing.T) {
	stubTracebackHooks(t, core.TracebackHooks{
		PrintError: func(_ core.Console, _ core.PrintTracebackOptions) error {
			t.Fatal("hook should not be called for a nil error")
			return nil
		},
	})
	c := NewConsole()

	err := c.TryPrintError(nil)
	if err == nil {
		t.Fatal("TryPrintError(nil) should return an error")
	}
	if !strings.Contains(err.Error(), "non-nil error") {
		t.Fatalf("error = %q, want non-nil hint", err)
	}
	var consoleErr *core.ConsoleError
	if !errors.As(err, &consoleErr) {
		t.Fatalf("error type = %T, want *core.ConsoleError", err)
	}

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("PrintError(nil) should panic")
		}
		if _, ok := recovered.(*core.ConsoleError); !ok {
			t.Fatalf("panic value = %T, want *core.ConsoleError", recovered)
		}
	}()
	c.PrintError(nil)
}

func TestTryPrintErrorWithoutHooks(t *testing.T) {
	stubTracebackHooks(t, core.TracebackHooks{})
	c := NewConsole()

	err := c.TryPrintError(errors.New("boom"))
	if err == nil || !strings.Contains(err.Error(), "traceback support is not registered") {
		t.Fatalf("TryPrintError error = %v, want registration hint", err)
	}

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("PrintError without hooks should panic")
		}
		if _, ok := recovered.(*core.ConsoleError); !ok {
			t.Fatalf("panic value = %T, want *core.ConsoleError", recovered)
		}
	}()
	c.PrintError(errors.New("boom"))
}

// asError converts a recovered panic value to an error for comparison.
func asError(recovered any) error {
	err, _ := recovered.(error)
	return err
}
