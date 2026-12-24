// Port of ref/rich/examples/justify.py
//
// This example demonstrates the justify argument to print.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	console := rich.NewConsole(rich.WithWidth(20))

	style := "bold white on blue"
	console.PrintWith([]any{"Rich"}, rich.WithPrintStyle(style))
	console.PrintWith([]any{"Rich"}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyLeft))
	console.PrintWith([]any{"Rich"}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyCenter))
	console.PrintWith([]any{"Rich"}, rich.WithPrintStyle(style), rich.WithPrintJustify(rich.JustifyRight))
}
