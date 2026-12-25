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

	richlive "github.com/chhongzh/go-rich/live"
	richpanel "github.com/chhongzh/go-rich/panel"
	richprogress "github.com/chhongzh/go-rich/progress"
	richtable "github.com/chhongzh/go-rich/table"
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
	jobProgress := richprogress.NewProgress(richprogress.AsProgressColumns(
		"{task.description}",
		richprogress.NewSpinnerColumn(),
		richprogress.NewBarColumn(),
		richprogress.NewTextColumn("[progress.percentage]{task.percentage:>3.0f}%"),
	))
	job1 := jobProgress.AddTask("[green]Cooking")
	job2 := jobProgress.AddTask("[magenta]Baking", richprogress.WithAddTaskTotalValue(200))
	job3 := jobProgress.AddTask("[cyan]Mixing", richprogress.WithAddTaskTotalValue(400))
	_ = job1
	_ = job2
	_ = job3

	total := 0.0
	for _, task := range jobProgress.Tasks() {
		if task.Total != nil {
			total += *task.Total
		}
	}
	overallProgress := richprogress.NewProgress(nil)
	overallTask := overallProgress.AddTask("All Jobs", richprogress.WithAddTaskTotalValue(float64(int(total))))

	progressTable := richtable.NewTableGrid()
	progressTable.AddRow(
		richpanel.NewPanelFit(
			overallProgress,
			richpanel.WithPanelTitle("Overall Progress"),
			richpanel.WithPanelBorderStyle("green"),
			richpanel.WithPanelPadding([2]int{2, 2}),
		),
		richpanel.NewPanelFit(
			jobProgress,
			richpanel.WithPanelTitle("[b]Jobs"),
			richpanel.WithPanelBorderStyle("red"),
			richpanel.WithPanelPadding([2]int{1, 2}),
		),
	)

	live := richlive.NewLive(progressTable, richlive.WithLiveRefreshPerSecond(10))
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
		overallProgress.Update(overallTask, richprogress.WithUpdateCompleted(completed))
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
