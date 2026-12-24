// Port of ref/rich/examples/spinners.py
//
// Display every spinner in rich.spinner.SPINNERS in a live panel.
package main

import (
	"context"
	"flag"
	"io"
	"os"
	"os/signal"
	"sort"
	"time"

	"github.com/chhongzh/go-rich"
)

func main() {
	durationFlag := flag.Duration("duration", 0, "maximum run time (0 = run until done or interrupted)")
	flag.Parse()

	duration := *durationFlag
	if duration == 0 && !flagWasSet("duration") && !isTerminal() {
		duration = 3 * time.Second
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, duration)
		defer cancel()
	}

	spinnerNames := make([]string, 0, len(rich.SPINNERS))
	for spinnerName := range rich.SPINNERS {
		spinnerNames = append(spinnerNames, spinnerName)
	}
	sort.Strings(spinnerNames)

	renderables := make([]rich.RenderableType, 0, len(spinnerNames))
	for _, spinnerName := range spinnerNames {
		text := rich.NewText("'"+spinnerName+"'", rich.WithTextStyle("green"))
		renderables = append(renderables, rich.NewSpinner(spinnerName, rich.WithSpinnerText(text)))
	}
	allSpinners := rich.NewColumns(
		renderables,
		rich.WithColumnsColumnFirst(true),
		rich.WithColumnsExpand(true),
	)

	live := rich.NewLive(
		rich.NewPanel(allSpinners, rich.WithPanelTitle("Spinners"), rich.WithPanelBorderStyle("blue")),
		rich.WithLiveRefreshPerSecond(20),
	)
	live.Enter()
	defer live.Exit()

	for sleepOrDone(ctx, 100*time.Millisecond) {
	}
}

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// Character devices such as NUL (Windows) or /dev/null are seekable,
	// whereas terminals are not.
	if _, err := os.Stdout.Seek(0, io.SeekCurrent); err == nil {
		return false
	}
	return true
}

func flagWasSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
