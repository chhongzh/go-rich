// Port of ref/rich/examples/table_movie.py
//
// Same as the table_movie.py but uses Live to update.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"time"

	richalign "github.com/chhongzh/go-rich/align"
	richbox "github.com/chhongzh/go-rich/box"
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richlive "github.com/chhongzh/go-rich/live"
	richtable "github.com/chhongzh/go-rich/table"
)

var tableData = [][]string{
	{
		"May 25, 1977",
		"Star Wars Ep. [b]IV[/]: [i]A New Hope",
		"$11,000,000",
		"$1,554,475",
		"$775,398,007",
	},
	{
		"May 21, 1980",
		"Star Wars Ep. [b]V[/]: [i]The Empire Strikes Back",
		"$23,000,000",
		"$4,910,483",
		"$547,969,004",
	},
	{
		"May 25, 1983",
		"Star Wars Ep. [b]VI[/b]: [i]Return of the Jedi",
		"$32,500,000",
		"$23,019,618",
		"$475,106,177",
	},
	{
		"May 19, 1999",
		"Star Wars Ep. [b]I[/b]: [i]The phantom Menace",
		"$115,000,000",
		"$64,810,870",
		"$1,027,044,677",
	},
	{
		"May 16, 2002",
		"Star Wars Ep. [b]II[/b]: [i]Attack of the Clones",
		"$115,000,000",
		"$80,027,814",
		"$656,695,615",
	},
	{
		"May 19, 2005",
		"Star Wars Ep. [b]III[/b]: [i]Revenge of the Sith",
		"$115,500,000",
		"$380,270,577",
		"$848,998,877",
	},
}

const beatTime = 40 * time.Millisecond

// stopAnimation is panicked to abort the animation when the duration elapses.
type stopAnimation struct{}

func main() {
	duration := flag.Duration("duration", 0, "how long to run (0 = full animation; defaults to 3s when stdout is not a terminal)")
	flag.Parse()

	console := richconsole.NewConsole()

	runFor := *duration
	if runFor == 0 && !console.IsTerminal() {
		runFor = 3 * time.Second
	}

	table := richtable.NewTable(richtable.WithTableShowFooter(false))
	tableCentered := richalign.NewAlignCenter(table)

	console.Clear()

	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stopSignals()

	live := richlive.NewLive(
		tableCentered,
		richlive.WithLiveConsole(console),
		richlive.WithLiveScreen(false),
		richlive.WithLiveRefreshPerSecond(20),
	)
	live.Enter()
	defer live.Exit()

	var deadline time.Time
	if runFor > 0 {
		deadline = time.Now().Add(runFor)
	}
	// beat mirrors the Python beat context manager: the body has already run
	// when beat is called, so it sleeps for length beats. It panics with
	// stopAnimation when the duration or an interrupt is reached.
	beat := func(length int) {
		if ctx.Err() != nil || (!deadline.IsZero() && !time.Now().Before(deadline)) {
			panic(stopAnimation{})
		}
		time.Sleep(time.Duration(length) * beatTime)
		if ctx.Err() != nil || (!deadline.IsZero() && !time.Now().Before(deadline)) {
			panic(stopAnimation{})
		}
	}

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				if _, ok := recovered.(stopAnimation); !ok {
					panic(recovered)
				}
			}
		}()

		table.AddColumn("Release Date", richtable.WithColumnNoWrap(true))
		beat(10)

		titleFooter, err := richcore.TextFromMarkup("[b]Total", richcore.WithTextJustify(richgeometry.JustifyRight))
		if err != nil {
			panic(err)
		}
		table.AddColumn("Title", richtable.WithColumnFooter(titleFooter))
		beat(10)

		table.AddColumn("Budget", richtable.WithColumnFooter("[u]$412,000,000"), richtable.WithColumnNoWrap(true))
		beat(10)

		table.AddColumn("Opening Weekend", richtable.WithColumnFooter("[u]$577,703,455"), richtable.WithColumnNoWrap(true))
		beat(10)

		table.AddColumn("Box Office", richtable.WithColumnFooter("[u]$4,331,212,357"), richtable.WithColumnNoWrap(true))
		beat(10)

		table.Title = "Star Wars Box Office"
		beat(10)

		table.Title = "[not italic]:popcorn:[/] Star Wars Box Office [not italic]:popcorn:[/]"
		beat(10)

		table.Caption = "Made with Rich"
		beat(10)

		table.Caption = "Made with [b]Rich[/b]"
		beat(10)

		table.Caption = "Made with [b magenta not dim]Rich[/]"
		beat(10)

		for _, row := range tableData {
			table.AddRow(row[0], row[1], row[2], row[3], row[4])
			beat(10)
		}

		table.ShowFooter = true
		beat(10)

		_ = console.Measure(table, nil).Maximum

		table.Columns[2].Justify = richgeometry.JustifyRight
		beat(10)

		table.Columns[3].Justify = richgeometry.JustifyRight
		beat(10)

		table.Columns[4].Justify = richgeometry.JustifyRight
		beat(10)

		table.Columns[2].HeaderStyle = "bold red"
		beat(10)

		table.Columns[3].HeaderStyle = "bold green"
		beat(10)

		table.Columns[4].HeaderStyle = "bold blue"
		beat(10)

		table.Columns[2].Style = "red"
		beat(10)

		table.Columns[3].Style = "green"
		beat(10)

		table.Columns[4].Style = "blue"
		beat(10)

		table.Columns[0].Style = "cyan"
		table.Columns[0].HeaderStyle = "bold cyan"
		beat(10)

		table.Columns[1].Style = "magenta"
		table.Columns[1].HeaderStyle = "bold magenta"
		beat(10)

		table.Columns[2].FooterStyle = "bright_red"
		beat(10)

		table.Columns[3].FooterStyle = "bright_green"
		beat(10)

		table.Columns[4].FooterStyle = "bright_blue"
		beat(10)

		table.RowStyles = []richgeometry.StyleType{"none", "dim"}
		beat(10)

		table.BorderStyle = "bright_yellow"
		beat(10)

		for _, boxStyle := range []richbox.Box{richbox.SQUARE, richbox.MINIMAL, richbox.SIMPLE, richbox.SIMPLE_HEAD} {
			value := boxStyle
			table.Box = &value
			beat(10)
		}

		table.PadEdge = false
		beat(10)

		originalWidth := console.Measure(table, nil).Maximum

		for width := originalWidth; width < console.Width(); width += 2 {
			value := width
			table.Width = &value
			beat(1)
		}

		for width := console.Width(); width > originalWidth; width -= 2 {
			value := width
			table.Width = &value
			beat(1)
		}

		for width := originalWidth; width > 90; width -= 2 {
			value := width
			table.Width = &value
			beat(1)
		}

		for width := 90; width < originalWidth+1; width += 2 {
			value := width
			table.Width = &value
			beat(1)
		}

		table.Width = nil
		beat(2)
	}()
}
