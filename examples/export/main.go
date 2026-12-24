// Port of ref/rich/examples/export.py
//
// Demonstrates export console output.
package main

import (
	"fmt"
	"os"

	rich "github.com/chhongzh/go-rich"
)

func printTable(console *rich.Console) {
	table := rich.NewTable(rich.WithTableTitle("Star Wars Movies"))

	table.AddColumn("Released", rich.WithColumnStyle("cyan"), rich.WithColumnNoWrap(true))
	table.AddColumn("Title", rich.WithColumnStyle("magenta"))
	table.AddColumn("Box Office", rich.WithColumnJustify(rich.JustifyRight), rich.WithColumnStyle("green"))

	table.AddRow("Dec 20, 2019", "Star Wars: The Rise of Skywalker", "$952,110,690")
	table.AddRow("May 25, 2018", "Solo: A Star Wars Story", "$393,151,347")
	table.AddRow("Dec 15, 2017", "Star Wars Ep. V111: The Last Jedi", "$1,332,539,889")
	table.AddRow("Dec 16, 2016", "Rogue One: A Star Wars Story", "$1,332,439,889")

	console.Print(table)
}

func writeFile(path, contents string) {
	if err := os.WriteFile(path, []byte(contents), 0o666); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	console := rich.NewConsole(rich.WithRecord(true))

	// Prints table
	printTable(console)

	// Get console output as text
	file1 := "table_export_plaintext.txt"
	text := console.ExportText()
	writeFile(file1, text)
	fmt.Printf("Exported console output as plain text to %s\n", file1)

	// Calling print_table again because console output buffer
	// is flushed once export function is called
	printTable(console)

	// Get console output as html
	// use clear=False so output is not flushed after export
	file2 := "table_export_html.html"
	html := console.ExportHTML(rich.WithExportHTMLClear(false))
	writeFile(file2, html)
	fmt.Printf("Exported console output as html to %s\n", file2)

	// Export text output to table_export_plaintext2.txt
	file3 := "table_export_plaintext2.txt"
	if err := console.SaveText(file3, rich.WithExportTextClear(false)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Exported console output as plain text to %s\n", file3)

	// Export html output to table_export_html2.html
	file4 := "table_export_html2.html"
	if err := console.SaveHTML(file4); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Exported console output as html to %s\n", file4)
}
