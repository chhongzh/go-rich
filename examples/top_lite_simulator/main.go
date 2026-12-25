// Port of ref/rich/examples/top_lite_simulator.py
//
// Lite simulation of the top linux command.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"time"

	richbox "github.com/chhongzh/go-rich/box"
	richconsole "github.com/chhongzh/go-rich/console"
	richlive "github.com/chhongzh/go-rich/live"
	richtable "github.com/chhongzh/go-rich/table"
)

type process struct {
	pid         int
	command     string
	cpuPercent  float64
	memory      int
	startTime   time.Time
	threadCount int
	state       string
}

func (p process) memoryStr() string {
	if p.memory > 1e6 {
		return strconv.Itoa(int(float64(p.memory)/1e6)) + "M"
	}
	if p.memory > 1e3 {
		return strconv.Itoa(int(float64(p.memory)/1e3)) + "K"
	}
	return strconv.Itoa(p.memory)
}

func (p process) timeStr(now time.Time) string {
	return formatTimedelta(now.Sub(p.startTime))
}

// formatTimedelta formats a duration like Python's str(datetime.timedelta).
func formatTimedelta(d time.Duration) string {
	negative := d < 0
	if negative {
		d = -d
	}
	totalMicros := d.Microseconds()
	micros := totalMicros % 1_000_000
	totalSeconds := totalMicros / 1_000_000
	seconds := totalSeconds % 60
	totalMinutes := totalSeconds / 60
	minutes := totalMinutes % 60
	hours := (totalMinutes / 60) % 24
	days := totalMinutes / (60 * 24)

	var b strings.Builder
	if negative {
		b.WriteString("-")
	}
	if days != 0 {
		fmt.Fprintf(&b, "%d day", days)
		if days != 1 {
			b.WriteString("s")
		}
		b.WriteString(", ")
	}
	fmt.Fprintf(&b, "%d:%02d:%02d", hours, minutes, seconds)
	if micros != 0 {
		fmt.Fprintf(&b, ".%06d", micros)
	}
	return b.String()
}

func generateProcess(pid int, now time.Time) process {
	memory := rand.Intn(200-10+1) + 10 //nolint:gosec // simulation data, not security sensitive
	state := "sleeping"
	if rand.Intn(11) < 8 { //nolint:gosec // simulation data, not security sensitive
		state = "running"
	}
	seconds := rand.Intn(501) //nolint:gosec // simulation data, not security sensitive
	return process{
		pid:         pid,
		command:     fmt.Sprintf("Process %d", pid),
		cpuPercent:  rand.Float64() * 20, //nolint:gosec // simulation data, not security sensitive
		memory:      memory * memory * memory,
		startTime:   now.Add(-time.Duration(seconds*seconds) * time.Second),
		threadCount: rand.Intn(32) + 1, //nolint:gosec // simulation data, not security sensitive
		state:       state,
	}
}

func createProcessTable(height int) *richtable.Table {
	now := time.Now()
	processes := make([]process, 0, max(height, 0))
	for pid := 0; pid < height; pid++ {
		processes = append(processes, generateProcess(pid, now))
	}
	sort.SliceStable(processes, func(i, j int) bool {
		return processes[i].cpuPercent > processes[j].cpuPercent
	})
	table := richtable.NewTable(
		"PID", "Command", "CPU %", "Memory", "Time", "Thread #", "State",
		richtable.WithTableBox(richbox.SIMPLE),
	)
	for _, p := range processes {
		table.AddRow(
			strconv.Itoa(p.pid),
			p.command,
			strconv.FormatFloat(p.cpuPercent, 'f', 1, 64),
			p.memoryStr(),
			p.timeStr(time.Now()),
			strconv.Itoa(p.threadCount),
			p.state,
		)
	}
	return table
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

	console := richconsole.NewConsole()
	live := richlive.NewLive(
		nil,
		richlive.WithLiveConsole(console),
		richlive.WithLiveScreen(true),
		richlive.WithLiveAutoRefresh(false),
	)
	live.Enter()
	defer live.Exit()

	for {
		live.Update(createProcessTable(console.Size().Height-4), true)
		if !sleepOrDone(ctx, time.Second) {
			break
		}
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
