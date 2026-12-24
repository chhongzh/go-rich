// Port of ref/rich/examples/fullscreen.py
//
// Demonstrates a Rich "application" using the Layout and Live classes.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"strings"
	"time"

	rich "github.com/chhongzh/go-rich"
)

// pythonCtime formats t like Python's datetime.ctime().
func pythonCtime(t time.Time) string {
	return t.Format("Mon Jan _2 15:04:05 2006")
}

// makeLayout defines the layout.
func makeLayout() *rich.Layout {
	layout := rich.NewLayout(nil, rich.WithLayoutName("root"))

	layout.Split([]any{
		rich.NewLayout(nil, rich.WithLayoutName("header"), rich.WithLayoutSize(3)),
		rich.NewLayout(nil, rich.WithLayoutName("main"), rich.WithLayoutRatio(1)),
		rich.NewLayout(nil, rich.WithLayoutName("footer"), rich.WithLayoutSize(7)),
	})
	layout.GetItem("main").SplitRow(
		rich.NewLayout(nil, rich.WithLayoutName("side")),
		rich.NewLayout(nil, rich.WithLayoutName("body"), rich.WithLayoutRatio(2), rich.WithLayoutMinimumSize(60)),
	)
	layout.GetItem("side").Split([]any{
		rich.NewLayout(nil, rich.WithLayoutName("box1")),
		rich.NewLayout(nil, rich.WithLayoutName("box2")),
	})
	return layout
}

// makeSponsorMessage returns some example content.
func makeSponsorMessage() *rich.Panel {
	sponsorMessage := rich.NewTableGrid(rich.WithTablePadding(1))
	sponsorMessage.AddColumn("", rich.WithColumnStyle("green"), rich.WithColumnJustify(rich.JustifyRight))
	sponsorMessage.AddColumn("", rich.WithColumnNoWrap(true))
	sponsorMessage.AddRow(
		"Twitter",
		"[u blue link=https://twitter.com/textualize]https://twitter.com/textualize",
	)
	sponsorMessage.AddRow(
		"CEO",
		"[u blue link=https://twitter.com/willmcgugan]https://twitter.com/willmcgugan",
	)
	sponsorMessage.AddRow(
		"Textualize", "[u blue link=https://www.textualize.io]https://www.textualize.io",
	)

	message := rich.NewTableGrid(rich.WithTablePadding(1))
	message.AddColumn("")
	message.AddColumn("", rich.WithColumnNoWrap(true))
	message.AddRow(sponsorMessage)

	messagePanel := rich.NewPanel(
		rich.NewAlignCenter(
			rich.NewGroup("\n", rich.NewAlignCenter(sponsorMessage)),
			rich.WithAlignVertical(rich.VerticalAlignMiddle),
		),
		rich.WithPanelBox(rich.ROUNDED),
		rich.WithPanelPadding([2]int{1, 2}),
		rich.WithPanelTitle("[b red]Thanks for trying out Rich!"),
		rich.WithPanelBorderStyle("bright_blue"),
	)
	return messagePanel
}

// header displays a header with a clock.
type header struct{}

func (header) Render(console *rich.Console, options rich.ConsoleOptions) []rich.Segment {
	grid := rich.NewTableGrid(rich.WithTableExpand(true))
	grid.AddColumn("", rich.WithColumnJustify(rich.JustifyCenter), rich.WithColumnRatio(1))
	grid.AddColumn("", rich.WithColumnJustify(rich.JustifyRight))
	grid.AddRow(
		"[b]Rich[/b] Layout application",
		strings.ReplaceAll(pythonCtime(time.Now()), ":", "[blink]:[/]"),
	)
	panel := rich.NewPanel(grid, rich.WithPanelStyle("white on blue"))
	return panel.Render(console, options)
}

func makeSyntax() *rich.Syntax {
	code := `def ratio_resolve(total: int, edges: List[Edge]) -> List[int]:
    sizes = [(edge.size or None) for edge in edges]

    # While any edges haven't been calculated
    while any(size is None for size in sizes):
        # Get flexible edges and index to map these back on to sizes list
        flexible_edges = [
            (index, edge)
            for index, (size, edge) in enumerate(zip(sizes, edges))
            if size is None
        ]
        # Remaining space in total
        remaining = total - sum(size or 0 for size in sizes)
        if remaining <= 0:
            # No room for flexible edges
            sizes[:] = [(size or 0) for size in sizes]
            break
        # Calculate number of characters in a ratio portion
        portion = remaining / sum((edge.ratio or 1) for _, edge in flexible_edges)

        # If any edges will be less than their minimum, replace size with the minimum
        for index, edge in flexible_edges:
            if portion * edge.ratio <= edge.minimum_size:
                sizes[index] = edge.minimum_size
                break
        else:
            # Distribute flexible space and compensate for rounding error
            # Since edge sizes can only be integers we need to add the remainder
            # to the following line
            _modf = modf
            remainder = 0.0
            for index, edge in flexible_edges:
                remainder, size = _modf(portion * edge.ratio + remainder)
                sizes[index] = int(size)
            break
    # Sizes now contains integers only
    return cast(List[int], sizes)
    `
	syntax := rich.NewSyntax(code, "python", rich.WithSyntaxLineNumbers(true))
	return syntax
}

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = until all jobs finish; defaults to 3s when stdout is not a terminal)")
	flag.Parse()

	console := rich.NewConsole()

	jobProgress := rich.NewProgress(rich.AsProgressColumns(
		"{task.description}",
		rich.NewSpinnerColumn(),
		rich.NewBarColumn(),
		rich.NewTextColumn("[progress.percentage]{task.percentage:>3.0f}%"),
	))
	jobProgress.AddTask("[green]Cooking")
	jobProgress.AddTask("[magenta]Baking", rich.WithAddTaskTotalValue(200))
	jobProgress.AddTask("[cyan]Mixing", rich.WithAddTaskTotalValue(400))

	total := 0.0
	for _, task := range jobProgress.Tasks() {
		if task.Total != nil {
			total += *task.Total
		}
	}
	overallProgress := rich.NewProgress(nil)
	overallTask := overallProgress.AddTask("All Jobs", rich.WithAddTaskTotalValue(float64(int(total))))

	progressTable := rich.NewTableGrid(rich.WithTableExpand(true))
	progressTable.AddRow(
		rich.NewPanel(
			overallProgress,
			rich.WithPanelTitle("Overall Progress"),
			rich.WithPanelBorderStyle("green"),
			rich.WithPanelPadding([2]int{2, 2}),
		),
		rich.NewPanel(
			jobProgress,
			rich.WithPanelTitle("[b]Jobs"),
			rich.WithPanelBorderStyle("red"),
			rich.WithPanelPadding([2]int{1, 2}),
		),
	)

	layout := makeLayout()
	layout.GetItem("header").Update(header{})
	layout.GetItem("body").Update(makeSponsorMessage())
	layout.GetItem("box2").Update(rich.NewPanel(makeSyntax(), rich.WithPanelBorderStyle("green")))
	layout.GetItem("box1").Update(rich.NewPanel(layout.Tree(), rich.WithPanelBorderStyle("red")))
	layout.GetItem("footer").Update(progressTable)

	runFor := *duration
	if runFor == 0 && !console.IsTerminal() {
		runFor = 3 * time.Second
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	live := rich.NewLive(
		layout,
		rich.WithLiveConsole(console),
		rich.WithLiveRefreshPerSecond(10),
		rich.WithLiveScreen(true),
	)
	live.Enter()
	defer live.Exit()

	start := time.Now()
	for !overallProgress.Finished() {
		if ctx.Err() != nil {
			break
		}
		if runFor > 0 && time.Since(start) >= runFor {
			break
		}
		time.Sleep(100 * time.Millisecond)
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
