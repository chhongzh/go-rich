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

	richalign "github.com/chhongzh/go-rich/align"
	richbox "github.com/chhongzh/go-rich/box"
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richlayout "github.com/chhongzh/go-rich/layout"
	richlive "github.com/chhongzh/go-rich/live"
	richpanel "github.com/chhongzh/go-rich/panel"
	richprogress "github.com/chhongzh/go-rich/progress"
	richsyntax "github.com/chhongzh/go-rich/syntax"
	richtable "github.com/chhongzh/go-rich/table"
)

// pythonCtime formats t like Python's datetime.ctime().
func pythonCtime(t time.Time) string {
	return t.Format("Mon Jan _2 15:04:05 2006")
}

// makeLayout defines the layout.
func makeLayout() *richlayout.Layout {
	layout := richlayout.NewLayout(nil, richlayout.WithLayoutName("root"))

	layout.Split([]any{
		richlayout.NewLayout(nil, richlayout.WithLayoutName("header"), richlayout.WithLayoutSize(3)),
		richlayout.NewLayout(nil, richlayout.WithLayoutName("main"), richlayout.WithLayoutRatio(1)),
		richlayout.NewLayout(nil, richlayout.WithLayoutName("footer"), richlayout.WithLayoutSize(7)),
	})
	layout.GetItem("main").SplitRow(
		richlayout.NewLayout(nil, richlayout.WithLayoutName("side")),
		richlayout.NewLayout(nil, richlayout.WithLayoutName("body"), richlayout.WithLayoutRatio(2), richlayout.WithLayoutMinimumSize(60)),
	)
	layout.GetItem("side").Split([]any{
		richlayout.NewLayout(nil, richlayout.WithLayoutName("box1")),
		richlayout.NewLayout(nil, richlayout.WithLayoutName("box2")),
	})
	return layout
}

// makeSponsorMessage returns some example content.
func makeSponsorMessage() *richpanel.Panel {
	sponsorMessage := richtable.NewTableGrid(richtable.WithTablePadding(1))
	sponsorMessage.AddColumn("", richtable.WithColumnStyle("green"), richtable.WithColumnJustify(richgeometry.JustifyRight))
	sponsorMessage.AddColumn("", richtable.WithColumnNoWrap(true))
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

	message := richtable.NewTableGrid(richtable.WithTablePadding(1))
	message.AddColumn("")
	message.AddColumn("", richtable.WithColumnNoWrap(true))
	message.AddRow(sponsorMessage)

	messagePanel := richpanel.NewPanel(
		richalign.NewAlignCenter(
			richcore.NewGroup("\n", richalign.NewAlignCenter(sponsorMessage)),
			richalign.WithAlignVertical(richgeometry.VerticalAlignMiddle),
		),
		richpanel.WithPanelBox(richbox.ROUNDED),
		richpanel.WithPanelPadding([2]int{1, 2}),
		richpanel.WithPanelTitle("[b red]Thanks for trying out Rich!"),
		richpanel.WithPanelBorderStyle("bright_blue"),
	)
	return messagePanel
}

// header displays a header with a clock.
type header struct{}

func (header) Render(console richcore.Console, options richgeometry.ConsoleOptions) []richcore.Segment {
	grid := richtable.NewTableGrid(richtable.WithTableExpand(true))
	grid.AddColumn("", richtable.WithColumnJustify(richgeometry.JustifyCenter), richtable.WithColumnRatio(1))
	grid.AddColumn("", richtable.WithColumnJustify(richgeometry.JustifyRight))
	grid.AddRow(
		"[b]Rich[/b] Layout application",
		strings.ReplaceAll(pythonCtime(time.Now()), ":", "[blink]:[/]"),
	)
	panel := richpanel.NewPanel(grid, richpanel.WithPanelStyle("white on blue"))
	return panel.Render(console, options)
}

func makeSyntax() *richsyntax.Syntax {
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
	syntax := richsyntax.NewSyntax(code, "python", richsyntax.WithSyntaxLineNumbers(true))
	return syntax
}

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = until all jobs finish; defaults to 3s when stdout is not a terminal)")
	flag.Parse()

	console := richconsole.NewConsole()

	jobProgress := richprogress.NewProgress(richprogress.AsProgressColumns(
		"{task.description}",
		richprogress.NewSpinnerColumn(),
		richprogress.NewBarColumn(),
		richprogress.NewTextColumn("[progress.percentage]{task.percentage:>3.0f}%"),
	))
	jobProgress.AddTask("[green]Cooking")
	jobProgress.AddTask("[magenta]Baking", richprogress.WithAddTaskTotalValue(200))
	jobProgress.AddTask("[cyan]Mixing", richprogress.WithAddTaskTotalValue(400))

	total := 0.0
	for _, task := range jobProgress.Tasks() {
		if task.Total != nil {
			total += *task.Total
		}
	}
	overallProgress := richprogress.NewProgress(nil)
	overallTask := overallProgress.AddTask("All Jobs", richprogress.WithAddTaskTotalValue(float64(int(total))))

	progressTable := richtable.NewTableGrid(richtable.WithTableExpand(true))
	progressTable.AddRow(
		richpanel.NewPanel(
			overallProgress,
			richpanel.WithPanelTitle("Overall Progress"),
			richpanel.WithPanelBorderStyle("green"),
			richpanel.WithPanelPadding([2]int{2, 2}),
		),
		richpanel.NewPanel(
			jobProgress,
			richpanel.WithPanelTitle("[b]Jobs"),
			richpanel.WithPanelBorderStyle("red"),
			richpanel.WithPanelPadding([2]int{1, 2}),
		),
	)

	layout := makeLayout()
	layout.GetItem("header").Update(header{})
	layout.GetItem("body").Update(makeSponsorMessage())
	layout.GetItem("box2").Update(richpanel.NewPanel(makeSyntax(), richpanel.WithPanelBorderStyle("green")))
	layout.GetItem("box1").Update(richpanel.NewPanel(layout.Tree(), richpanel.WithPanelBorderStyle("red")))
	layout.GetItem("footer").Update(progressTable)

	runFor := *duration
	if runFor == 0 && !console.IsTerminal() {
		runFor = 3 * time.Second
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	live := richlive.NewLive(
		layout,
		richlive.WithLiveConsole(console),
		richlive.WithLiveRefreshPerSecond(10),
		richlive.WithLiveScreen(true),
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
		overallProgress.Update(overallTask, richprogress.WithUpdateCompleted(completed))
	}
}
