// Port of ref/rich/examples/padding.py
//
// Demonstrates the Padding renderable.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	test := rich.NewPadding(
		"Hello",
		[]int{2, 4},
		rich.WithPaddingStyle("on blue"),
		rich.WithPaddingExpand(false),
	)
	rich.Print(test)
}
