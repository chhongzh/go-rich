// Port of ref/rich/examples/dynamic_progress.py
//
// Demonstrates how to create a dynamic group of progress bars, showing
// multi-level progress for multiple tasks (installing apps in the example),
// each of which consisting of multiple steps.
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

// stepActions specifies the action performed by each step.
var stepActions = []string{"downloading", "configuring", "building", "installing"}

type app struct {
	name      string
	stepTimes []int
}

// appFields holds the template fields for one app's progress bar. Field names
// map to {task.fields[name]}; using a struct makes typos compile-time errors.
type appFields struct {
	Name string
}

// stepFields holds the template fields for a single step's progress bar
// ({task.fields[action]} and {task.fields[name]}).
type stepFields struct {
	Action string
	Name   string
}

// apps specifies how long each step takes for that app.
var apps = []app{
	{"one", []int{2, 1, 4, 2}},
	{"two", []int{1, 3, 8, 4}},
	{"three", []int{2, 1, 3, 2}},
}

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
	// progress bar for current app showing only elapsed time,
	// which will stay visible when app is installed
	currentAppProgress := rich.NewProgress(rich.AsProgressColumns(
		rich.NewTimeElapsedColumn(),
		rich.NewTextColumn("{task.description}"),
	))

	// progress bars for single app steps (will be hidden when step is done)
	stepProgress := rich.NewProgress(rich.AsProgressColumns(
		rich.NewTextColumn("  "),
		rich.NewTimeElapsedColumn(),
		rich.NewTextColumn("[bold purple]{task.fields[action]}"),
		rich.NewSpinnerColumn(rich.WithSpinnerColumnName("simpleDots")),
	))

	// progress bar for current app (progress in steps)
	appStepsProgress := rich.NewProgress(rich.AsProgressColumns(
		rich.NewTextColumn("[bold blue]Progress for app {task.fields[name]}: {task.percentage:.0f}%"),
		rich.NewBarColumn(),
		rich.NewTextColumn("({task.completed} of {task.total} steps done)"),
	))

	// overall progress bar
	overallProgress := rich.NewProgress(rich.AsProgressColumns(
		rich.NewTimeElapsedColumn(),
		rich.NewBarColumn(),
		rich.NewTextColumn("{task.description}"),
	))

	// group of progress bars; some are always visible, others will disappear
	// when progress is complete
	progressGroup := rich.NewGroup(
		rich.NewPanel(rich.NewGroup(currentAppProgress, stepProgress, appStepsProgress)),
		overallProgress,
	)

	// create overall progress bar
	overallTaskID := overallProgress.AddTask("", rich.WithAddTaskTotalValue(float64(len(apps))))

	live := rich.NewLive(progressGroup)
	live.Enter()
	defer live.Exit()

	for idx, app := range apps {
		// update message on overall progress bar
		topDescr := fmt.Sprintf("[bold #AAAAAA](%d out of %d apps installed)", idx, len(apps))
		overallProgress.Update(overallTaskID, rich.WithUpdateDescription(topDescr))

		// add progress bar for steps of this app, and run the steps
		currentTaskID := currentAppProgress.AddTask(fmt.Sprintf("Installing app %s", app.name))
		appStepsTaskID := appStepsProgress.AddTaskOf(
			"",
			appFields{Name: app.name},
			rich.WithAddTaskTotalValue(float64(len(app.stepTimes))),
		)
		if !runSteps(ctx, app.name, app.stepTimes, appStepsTaskID, stepProgress, appStepsProgress) {
			return
		}

		// stop and hide steps progress bar for this specific app
		appStepsProgress.Update(appStepsTaskID, rich.WithUpdateVisible(false))
		currentAppProgress.StopTask(currentTaskID)
		currentAppProgress.Update(
			currentTaskID,
			rich.WithUpdateDescription(fmt.Sprintf("[bold green]App %s installed!", app.name)),
		)

		// increase overall progress now this task is done
		overallProgress.Update(overallTaskID, rich.WithUpdateAdvance(1))
	}

	// final update for message on overall progress bar
	overallProgress.Update(
		overallTaskID,
		rich.WithUpdateDescription(fmt.Sprintf("[bold green]%d apps installed, done!", len(apps))),
	)
}

// runSteps runs steps for a single app, and updates corresponding progress
// bars. It returns false if the context was cancelled before all steps
// completed.
func runSteps(
	ctx context.Context,
	name string,
	stepTimes []int,
	appStepsTaskID rich.TaskID,
	stepProgress, appStepsProgress *rich.Progress,
) bool {
	for idx, stepTime := range stepTimes {
		// add progress bar for this step (time elapsed + spinner)
		action := stepActions[idx]
		stepTaskID := stepProgress.AddTaskOf(
			"",
			stepFields{Name: name, Action: action},
		)

		// run steps, update progress
		for i := 0; i < stepTime; i++ {
			if !sleepOrDone(ctx, 500*time.Millisecond) {
				return false
			}
			stepProgress.Update(stepTaskID, rich.WithUpdateAdvance(1))
		}

		// stop and hide progress bar for this step when done
		stepProgress.StopTask(stepTaskID)
		stepProgress.Update(stepTaskID, rich.WithUpdateVisible(false))

		// also update progress bar for current app when step is done
		appStepsProgress.Update(appStepsTaskID, rich.WithUpdateAdvance(1))
	}
	return true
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
