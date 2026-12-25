// Port of ref/rich/examples/status.py
//
// Demonstrates Console.status, which displays a status spinner while work is
// in progress.
package main

import (
	"flag"
	"fmt"
	"time"

	richconsole "github.com/chhongzh/go-rich/console"
)

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = until all tasks complete; non-terminal runs default to 2s)")
	flag.Parse()

	console := richconsole.NewConsole()
	console.Print()

	tasks := make([]string, 0, 10)
	for n := 1; n <= 10; n++ {
		tasks = append(tasks, fmt.Sprintf("task %d", n))
	}

	runFor := *duration
	if runFor <= 0 && !console.IsTerminal() {
		runFor = 2 * time.Second
	}
	start := time.Now()

	status := console.Status("[bold green]Working on tasks...")
	status.Start()
	defer status.Stop()
	for len(tasks) > 0 {
		if runFor > 0 && time.Since(start) >= runFor {
			break
		}
		task := tasks[0]
		tasks = tasks[1:]
		time.Sleep(time.Second)
		console.Log(task + " complete")
	}
}
