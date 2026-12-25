// Port of ref/rich/examples/overflow.py
//
// Demonstrates the overflow methods of Console.print.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
)

func main() {
	console := richconsole.NewConsole(richconsole.WithWidth(14))
	supercali := "supercalifragilisticexpialidocious"

	overflowMethods := []richgeometry.OverflowMethod{
		richgeometry.OverflowFold,
		richgeometry.OverflowCrop,
		richgeometry.OverflowEllipsis,
	}
	for _, overflow := range overflowMethods {
		console.Rule(string(overflow))
		console.PrintWith(
			[]any{supercali},
			richcore.WithPrintOverflow(overflow),
			richcore.WithPrintStyle("bold blue"),
		)
		console.Print()
	}
}
