// Port of ref/rich/examples/justify.py
//
// This example demonstrates the justify argument to print.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
)

func main() {
	console := richconsole.NewConsole(richconsole.WithWidth(20))

	style := "bold white on blue"
	console.PrintWith([]any{"Rich"}, richcore.WithPrintStyle(style))
	console.PrintWith([]any{"Rich"}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyLeft))
	console.PrintWith([]any{"Rich"}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyCenter))
	console.PrintWith([]any{"Rich"}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyRight))
}
