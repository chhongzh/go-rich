// Port of ref/rich/examples/padding.py
//
// Demonstrates the Padding renderable.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richpadding "github.com/chhongzh/go-rich/padding"
)

func main() {
	test := richpadding.NewPadding(
		"Hello",
		[]int{2, 4},
		richpadding.WithPaddingStyle("on blue"),
		richpadding.WithPaddingExpand(false),
	)
	richconsole.Print(test)
}
