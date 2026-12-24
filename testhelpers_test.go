package rich

import (
	"bytes"

	"github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
)

func consoleTestPanic(fn func()) (recovered any) {
	defer func() {
		recovered = recover()
	}()
	fn()
	return nil
}

func liveProgressTestConsole(opts ...console.ConsoleOption) (*console.Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []console.ConsoleOption{
		console.WithForceTerminal(true),
		console.WithWidth(80),
		console.WithHeight(25),
		console.WithColorSystem("truecolor"),
		console.WithLegacyWindows(false),
		console.WithEnviron(map[string]string{}),
		console.WithFile(buffer),
	}
	return console.NewConsole(append(base, opts...)...), buffer
}

func liveProgressRenderConsole(c *console.Console, renderable any) string {
	buffer := &bytes.Buffer{}
	c.File = buffer
	c.PrintWith([]any{renderable}, core.WithPrintEnd(""))
	return buffer.String()
}

func ptrFloat(value float64) *float64 { return &value }
