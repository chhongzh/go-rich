// Port of ref/rich/examples/save_table_svg.py
//
// Demonstrates how to export a SVG.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richtable "github.com/chhongzh/go-rich/table"
)

func main() {
	output := flag.String("output", "table.svg", "path of the SVG file to write")
	open := flag.Bool("open", true, "open the SVG in the default web browser (only when stdout is a terminal)")
	flag.Parse()

	table := richtable.NewTable(richtable.WithTableTitle("Star Wars Movies"))

	table.AddColumn("Released", richtable.WithColumnStyle("cyan"), richtable.WithColumnNoWrap(true))
	table.AddColumn("Title", richtable.WithColumnStyle("magenta"))
	table.AddColumn("Box Office", richtable.WithColumnJustify(richgeometry.JustifyRight), richtable.WithColumnStyle("green"))

	table.AddRow("Dec 20, 2019", "Star Wars: The Rise of Skywalker", "$952,110,690")
	table.AddRow("May 25, 2018", "Solo: A Star Wars Story", "$393,151,347")
	table.AddRow("Dec 15, 2017", "Star Wars Ep. V111: The Last Jedi", "$1,332,539,889")
	table.AddRow("Dec 16, 2016", "Rogue One: A Star Wars Story", "$1,332,439,889")

	console := richconsole.NewConsole(richconsole.WithRecord(true))
	console.PrintWith([]any{table}, richcore.WithPrintJustify(richgeometry.JustifyCenter))
	if err := console.SaveSVG(*output, richconsole.WithExportSVGTitle("save_table_svg.py")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Python opens the generated file in a web browser via webbrowser.open.
	// To avoid launching a browser during non-interactive runs, only open it
	// when stdout is a terminal (pass -open=false to disable, or run in a
	// terminal to enable).
	if *open && console.IsTerminal() {
		openBrowser(*output)
	}
}

// openBrowser opens path in the system's default browser, mirroring
// webbrowser.open(f"file://{os.path.abspath(path)}"). Errors are ignored, as
// in Python when no browser is available.
func openBrowser(path string) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return
	}
	url := "file://" + abs
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
