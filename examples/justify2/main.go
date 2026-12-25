// Port of ref/rich/examples/justify2.py
//
// This example demonstrates the justify argument to print.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richpanel "github.com/chhongzh/go-rich/panel"
)

func main() {
	console := richconsole.NewConsole(richconsole.WithWidth(20))

	style := "bold white on blue"
	panel := richpanel.NewPanel("Rich", richpanel.WithPanelStyle("on red"), richpanel.WithPanelExpand(false))
	console.PrintWith([]any{panel}, richcore.WithPrintStyle(style))
	console.PrintWith([]any{panel}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyLeft))
	console.PrintWith([]any{panel}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyCenter))
	console.PrintWith([]any{panel}, richcore.WithPrintStyle(style), richcore.WithPrintJustify(richgeometry.JustifyRight))
}
