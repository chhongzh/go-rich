package richtest

import (
	"bytes"

	"github.com/chhongzh/go-rich/console"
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
	base := make([]console.ConsoleOption, 0, 7+len(opts))
	base = append(base,
		console.WithForceTerminal(true),
		console.WithWidth(80),
		console.WithHeight(25),
		console.WithColorSystem("truecolor"),
		console.WithLegacyWindows(false),
		console.WithEnviron(map[string]string{}),
		console.WithFile(buffer),
	)
	return console.NewConsole(append(base, opts...)...), buffer
}

func ptrFloat(value float64) *float64 { return &value }
