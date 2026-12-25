// Port of ref/rich/examples/screen.py
//
// Demonstration of Console.screen().
package main

import (
	"flag"
	"time"

	richalign "github.com/chhongzh/go-rich/align"
	richconsole "github.com/chhongzh/go-rich/console"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richpanel "github.com/chhongzh/go-rich/panel"
)

func main() {
	duration := flag.Duration("duration", 0, "how long to display the screen (0 = 5s, or 2s when stdout is not a terminal)")
	flag.Parse()

	console := richconsole.NewConsole()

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

	text := richalign.NewAlignCenter("[blink]Don't Panic![/blink]", richalign.WithAlignVertical(richgeometry.VerticalAlignMiddle))
	screen.Update([]richgeometry.RenderableType{richpanel.NewPanel(text)})
	time.Sleep(runFor)
}
