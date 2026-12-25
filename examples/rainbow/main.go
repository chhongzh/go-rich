// Port of ref/rich/examples/rainbow.py
//
// This example demonstrates how to write a custom highlighter.
package main

import (
	"fmt"
	"math/rand/v2"

	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
)

func main() {
	// RainbowHighlighter applies a random 256-color style to every character.
	rainbow := richcore.HighlighterFunc(func(text *richcore.Text) {
		for index := 0; index < text.Len(); index++ {
			text.Stylize(fmt.Sprintf("color(%d)", rand.IntN(255-16+1)+16), index, index+1) //nolint:gosec // non-cryptographic randomness for display colors
		}
	})

	highlighted, err := richcore.Highlight(rainbow, "I must not fear. Fear is the mind-killer.")
	if err != nil {
		panic(err)
	}
	richconsole.Print(highlighted)
}
