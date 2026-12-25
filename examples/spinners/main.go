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

	richcolumns "github.com/chhongzh/go-rich/columns"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richlive "github.com/chhongzh/go-rich/live"
	richpanel "github.com/chhongzh/go-rich/panel"
	richspinner "github.com/chhongzh/go-rich/spinner"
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

	spinnerNames := make([]string, 0, len(richspinner.SPINNERS))
	for spinnerName := range richspinner.SPINNERS {
		spinnerNames = append(spinnerNames, spinnerName)
	}
	sort.Strings(spinnerNames)

	renderables := make([]richgeometry.RenderableType, 0, len(spinnerNames))
	for _, spinnerName := range spinnerNames {
		text := richcore.NewText("'"+spinnerName+"'", richcore.WithTextStyle("green"))
		renderables = append(renderables, richspinner.NewSpinner(spinnerName, richspinner.WithSpinnerText(text)))
	}
	allSpinners := richcolumns.NewColumns(
		renderables,
		richcolumns.WithColumnsColumnFirst(true),
		richcolumns.WithColumnsExpand(true),
	)

	live := richlive.NewLive(
		richpanel.NewPanel(allSpinners, richpanel.WithPanelTitle("Spinners"), richpanel.WithPanelBorderStyle("blue")),
		richlive.WithLiveRefreshPerSecond(20),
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
