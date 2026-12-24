package traceback

import (
	"bytes"

	"github.com/chhongzh/go-rich/console"
)

func exportTestConsole(opts ...console.ConsoleOption) (*console.Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []console.ConsoleOption{
		console.WithFile(buffer),
		console.WithColorSystem("truecolor"),
		console.WithEnviron(map[string]string{}),
		console.WithLegacyWindows(false),
	}
	return console.NewConsole(append(base, opts...)...), buffer
}
