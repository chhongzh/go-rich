// Port of ref/rich/examples/table.py
//
// Demonstrates how to render a table.
package main

import (
	rich "github.com/chhongzh/go-rich"
)

func main() {
	table := rich.NewTable(rich.WithTableTitle("Star Wars Movies"))

	table.AddColumn("Released", rich.WithColumnStyle("cyan"), rich.WithColumnNoWrap(true))
	table.AddColumn("Title", rich.WithColumnStyle("magenta"))
	table.AddColumn("Box Office", rich.WithColumnJustify(rich.JustifyRight), rich.WithColumnStyle("green"))

	table.AddRow("Dec 20, 2019", "Star Wars: The Rise of Skywalker", "$952,110,690")
	table.AddRow("May 25, 2018", "Solo: A Star Wars Story", "$393,151,347")
	table.AddRow("Dec 15, 2017", "Star Wars Ep. V111: The Last Jedi", "$1,332,539,889")
	table.AddRow("Dec 16, 2016", "Rogue One: A Star Wars Story", "$1,332,439,889")

	console := rich.NewConsole()
	console.PrintWith([]any{table}, rich.WithPrintJustify(rich.JustifyCenter))
}
