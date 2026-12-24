package traceback

import (
	"errors"
	"strings"
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
)

func TestConsolePrintException(t *testing.T) {
	console, buffer := exportTestConsole(consolepkg.WithWidth(40), consolepkg.WithColorSystem(nil))
	func() {
		defer func() {
			recovered, ok := recover().(*core.ConsoleError)
			if !ok || recovered.Error() != "Value for 'trace' required if not called in except: block" {
				t.Fatalf("PrintException panic = %v", recovered)
			}
		}()
		console.PrintException()
	}()
	err := errors.New("boom")
	console.PrintException(
		consolepkg.WithPrintExceptionError(err),
		consolepkg.WithPrintExceptionWidth(30),
		consolepkg.WithPrintExceptionExtraLines(5),
		consolepkg.WithPrintExceptionTheme("monokai"),
		consolepkg.WithPrintExceptionWordWrap(true),
		consolepkg.WithPrintExceptionShowLocals(true),
		consolepkg.WithPrintExceptionSuppress("mod"),
		consolepkg.WithPrintExceptionMaxFrames(10),
	)
	if got := buffer.String(); !strings.Contains(got, "boom") {
		t.Fatalf("PrintException output = %q", got)
	}
}

func TestConsolePrintExceptionDirectError(t *testing.T) {
	console, buffer := exportTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	console.PrintException(errors.New("direct boom"))
	if got := buffer.String(); !strings.Contains(got, "direct boom") {
		t.Fatalf("PrintException(err) output = %q", got)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("PrintException with unsupported argument did not panic")
			}
		}()
		console.PrintException(42)
	}()
}
