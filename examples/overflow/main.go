// Port of ref/rich/examples/overflow.py
//
// Demonstrates the overflow methods of Console.print.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	console := rich.NewConsole(rich.WithWidth(14))
	supercali := "supercalifragilisticexpialidocious"

	overflowMethods := []rich.OverflowMethod{
		rich.OverflowFold,
		rich.OverflowCrop,
		rich.OverflowEllipsis,
	}
	for _, overflow := range overflowMethods {
		console.Rule(string(overflow))
		console.PrintWith(
			[]any{supercali},
			rich.WithPrintOverflow(overflow),
			rich.WithPrintStyle("bold blue"),
		)
		console.Print()
	}
}
