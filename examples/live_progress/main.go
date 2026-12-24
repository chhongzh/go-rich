// Port of ref/rich/examples/live_progress.py
//
// Demonstrates the use of multiple Progress instances in a single Live
// display.
package main

import (
	"context"
	"flag"
	"io"
	"os"
	"os/signal"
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
	run(ctx)
}

func run(ctx context.Context) {
	jobProgress := rich.NewProgress(rich.AsProgressColumns(
		"{task.description}",
		rich.NewSpinnerColumn(),
		rich.NewBarColumn(),
		rich.NewTextColumn("[progress.percentage]{task.percentage:>3.0f}%"),
	))
	job1 := jobProgress.AddTask("[green]Cooking")
	job2 := jobProgress.AddTask("[magenta]Baking", rich.WithAddTaskTotalValue(200))
	job3 := jobProgress.AddTask("[cyan]Mixing", rich.WithAddTaskTotalValue(400))
	_ = job1
	_ = job2
	_ = job3

	total := 0.0
	for _, task := range jobProgress.Tasks() {
		if task.Total != nil {
			total += *task.Total
		}
	}
	overallProgress := rich.NewProgress(nil)
	overallTask := overallProgress.AddTask("All Jobs", rich.WithAddTaskTotalValue(float64(int(total))))

	progressTable := rich.NewTableGrid()
	progressTable.AddRow(
		rich.NewPanelFit(
			overallProgress,
			rich.WithPanelTitle("Overall Progress"),
			rich.WithPanelBorderStyle("green"),
			rich.WithPanelPadding([2]int{2, 2}),
		),
		rich.NewPanelFit(
			jobProgress,
			rich.WithPanelTitle("[b]Jobs"),
			rich.WithPanelBorderStyle("red"),
			rich.WithPanelPadding([2]int{1, 2}),
		),
	)

	live := rich.NewLive(progressTable, rich.WithLiveRefreshPerSecond(10))
	live.Enter()
	defer live.Exit()

	for !overallProgress.Finished() {
		if !sleepOrDone(ctx, 100*time.Millisecond) {
			break
		}
		for _, job := range jobProgress.Tasks() {
			if !job.Finished() {
				jobProgress.Advance(job.ID)
			}
		}
		completed := 0.0
		for _, task := range jobProgress.Tasks() {
			completed += task.Completed
		}
		overallProgress.Update(overallTask, rich.WithUpdateCompleted(completed))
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
