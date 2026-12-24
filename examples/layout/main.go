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

	rich "github.com/chhongzh/go-rich"
)

// pythonCtime formats t like Python's datetime.ctime(), e.g.
// "Mon Jan  2 15:04:05 2006".
func pythonCtime(t time.Time) string {
	return t.Format("Mon Jan _2 15:04:05 2006")
}

// clock renders the time in the center of the screen.
type clock struct{}

func (clock) Render(console *rich.Console, options rich.ConsoleOptions) []rich.Segment {
	text := rich.NewText(
		pythonCtime(time.Now()),
		rich.WithTextStyle("bold magenta"),
		rich.WithTextJustify(rich.JustifyCenter),
	)
	return text.Render(console, options)
}

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = until interrupted; defaults to 3s when stdout is not a terminal)")
	flag.Parse()

	console := rich.NewConsole()
	layout := rich.NewLayout(nil)

	layout.Split([]any{
		rich.NewLayout(nil, rich.WithLayoutName("header"), rich.WithLayoutSize(1)),
		rich.NewLayout(nil, rich.WithLayoutRatio(1), rich.WithLayoutName("main")),
		rich.NewLayout(nil, rich.WithLayoutSize(10), rich.WithLayoutName("footer")),
	})

	layout.GetItem("main").SplitRow(
		rich.NewLayout(nil, rich.WithLayoutName("side")),
		rich.NewLayout(nil, rich.WithLayoutName("body"), rich.WithLayoutRatio(2)),
	)

	layout.GetItem("side").Split([]any{rich.NewLayout(nil), rich.NewLayout(nil)})

	layout.GetItem("body").Update(
		rich.NewAlignCenter(
			rich.NewText(
				"This is a demonstration of rich.Layout\n\nHit Ctrl+C to exit",
				rich.WithTextJustify(rich.JustifyCenter),
			),
			rich.WithAlignVertical(rich.VerticalAlignMiddle),
		),
	)

	layout.GetItem("header").Update(clock{})

	runFor := *duration
	if runFor == 0 && !console.IsTerminal() {
		runFor = 3 * time.Second
	}

	live := rich.NewLive(
		layout,
		rich.WithLiveConsole(console),
		rich.WithLiveScreen(true),
		rich.WithLiveRedirectStderr(false),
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
