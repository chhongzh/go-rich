// Port of ref/rich/examples/jobs.py
//
// A demonstration of progress with a current task and overall progress.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/chhongzh/go-rich"
)

var jobs = []int{100, 150, 25, 70, 110, 90}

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
	progress := rich.NewProgress(nil, rich.WithProgressAutoRefresh(false))
	total := 0
	for _, job := range jobs {
		total += job
	}
	masterTask := progress.AddTask("overall", rich.WithAddTaskTotalValue(float64(total)))
	jobsTask := progress.AddTask("jobs")

	progress.Console().Print(
		rich.NewPanel(
			"[bold blue]A demonstration of progress with a current task and overall progress.",
			rich.WithPanelPadding(1),
		),
	)

	progress.Enter()
	defer progress.Exit()

	for jobNo, job := range jobs {
		progress.Console().Log(fmt.Sprintf("Starting job #%d", jobNo))
		if !sleepOrDone(ctx, 200*time.Millisecond) {
			return
		}
		progress.Reset(
			jobsTask,
			rich.WithResetTotal(float64(job)),
			rich.WithResetDescription(fmt.Sprintf("job [bold yellow]#%d", jobNo)),
		)
		progress.StartTask(jobsTask)
		sequence := make([]int, job)
		for i := range sequence {
			sequence[i] = i
		}
		for range rich.ProgressTrack[int](progress, sequence, rich.WithTrackTaskID(jobsTask)) {
			if !sleepOrDone(ctx, 10*time.Millisecond) {
				return
			}
		}
		progress.Advance(masterTask, float64(job))
		progress.Console().Log(fmt.Sprintf("Job #%d is complete", jobNo))
	}
	progress.Console().Log(
		rich.NewPanel(
			":sparkle: All done! :sparkle:",
			rich.WithPanelBorderStyle("green"),
			rich.WithPanelPadding(1),
		),
	)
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
