// Port of ref/rich/examples/table.py
//
// Demonstrates how to render a table.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richtable "github.com/chhongzh/go-rich/table"
)

func main() {
	table := richtable.NewTable(richtable.WithTableTitle("Star Wars Movies"))

	table.AddColumn("Released", richtable.WithColumnStyle("cyan"), richtable.WithColumnNoWrap(true))
	table.AddColumn("Title", richtable.WithColumnStyle("magenta"))
	table.AddColumn("Box Office", richtable.WithColumnJustify(richgeometry.JustifyRight), richtable.WithColumnStyle("green"))

	table.AddRow("Dec 20, 2019", "Star Wars: The Rise of Skywalker", "$952,110,690")
	table.AddRow("May 25, 2018", "Solo: A Star Wars Story", "$393,151,347")
	table.AddRow("Dec 15, 2017", "Star Wars Ep. V111: The Last Jedi", "$1,332,539,889")
	table.AddRow("Dec 16, 2016", "Rogue One: A Star Wars Story", "$1,332,439,889")

	console := richconsole.NewConsole()
	console.PrintWith([]any{table}, richcore.WithPrintJustify(richgeometry.JustifyCenter))
}
