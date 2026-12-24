// Port of ref/rich/examples/screen.py
//
// Demonstration of Console.screen().
package main

import (
	"flag"
	"time"

	rich "github.com/chhongzh/go-rich"
)

func main() {
	duration := flag.Duration("duration", 0, "how long to display the screen (0 = 5s, or 2s when stdout is not a terminal)")
	flag.Parse()

	console := rich.NewConsole()

	runFor := *duration
	if runFor == 0 {
		runFor = 5 * time.Second
		if !console.IsTerminal() {
			runFor = 2 * time.Second
		}
	}

	screen := console.Screen("bold white on red")
	screen.Enter()
	defer screen.Exit()

	text := rich.NewAlignCenter("[blink]Don't Panic![/blink]", rich.WithAlignVertical(rich.VerticalAlignMiddle))
	screen.Update([]rich.RenderableType{rich.NewPanel(text)})
	time.Sleep(runFor)
}
