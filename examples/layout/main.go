// Port of ref/rich/examples/layout.py
//
// Demonstrates a dynamic Layout.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"time"

	richalign "github.com/chhongzh/go-rich/align"
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richlayout "github.com/chhongzh/go-rich/layout"
	richlive "github.com/chhongzh/go-rich/live"
)

// pythonCtime formats t like Python's datetime.ctime(), e.g.
// "Mon Jan  2 15:04:05 2006".
func pythonCtime(t time.Time) string {
	return t.Format("Mon Jan _2 15:04:05 2006")
}

// clock renders the time in the center of the screen.
type clock struct{}

func (clock) Render(console richcore.Console, options richgeometry.ConsoleOptions) []richcore.Segment {
	text := richcore.NewText(
		pythonCtime(time.Now()),
		richcore.WithTextStyle("bold magenta"),
		richcore.WithTextJustify(richgeometry.JustifyCenter),
	)
	return text.Render(console, options)
}

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = until interrupted; defaults to 3s when stdout is not a terminal)")
	flag.Parse()

	console := richconsole.NewConsole()
	layout := richlayout.NewLayout(nil)

	layout.Split([]any{
		richlayout.NewLayout(nil, richlayout.WithLayoutName("header"), richlayout.WithLayoutSize(1)),
		richlayout.NewLayout(nil, richlayout.WithLayoutRatio(1), richlayout.WithLayoutName("main")),
		richlayout.NewLayout(nil, richlayout.WithLayoutSize(10), richlayout.WithLayoutName("footer")),
	})

	layout.GetItem("main").SplitRow(
		richlayout.NewLayout(nil, richlayout.WithLayoutName("side")),
		richlayout.NewLayout(nil, richlayout.WithLayoutName("body"), richlayout.WithLayoutRatio(2)),
	)

	layout.GetItem("side").Split([]any{richlayout.NewLayout(nil), richlayout.NewLayout(nil)})

	layout.GetItem("body").Update(
		richalign.NewAlignCenter(
			richcore.NewText(
				"This is a demonstration of richlayout.Layout\n\nHit Ctrl+C to exit",
				richcore.WithTextJustify(richgeometry.JustifyCenter),
			),
			richalign.WithAlignVertical(richgeometry.VerticalAlignMiddle),
		),
	)

	layout.GetItem("header").Update(clock{})

	runFor := *duration
	if runFor == 0 && !console.IsTerminal() {
		runFor = 3 * time.Second
	}

	live := richlive.NewLive(
		layout,
		richlive.WithLiveConsole(console),
		richlive.WithLiveScreen(true),
		richlive.WithLiveRedirectStderr(false),
	)
	live.Enter()
	defer live.Exit()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var deadline <-chan time.Time
	if runFor > 0 {
		timer := time.NewTimer(runFor)
		defer timer.Stop()
		deadline = timer.C
	}
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-deadline:
			break loop
		case <-ticker.C:
		}
	}
}
