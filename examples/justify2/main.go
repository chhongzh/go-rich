// Port of ref/rich/examples/justify2.py
//
// This example demonstrates the justify argument to print.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	console := rich.NewConsole(rich.WithWidth(20))

	style := "bold white on blue"
	panel := rich.NewPanel("Rich", rich.WithPanelStyle("on red"), rich.WithPanelExpand(false))
	console.PrintWith([]any{panel}, rich.WithPrintStyle(style))
	console.PrintWith([]any{panel}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyLeft))
	console.PrintWith([]any{panel}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyCenter))
	console.PrintWith([]any{panel}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyRight))
}
