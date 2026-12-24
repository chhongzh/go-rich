// Port of ref/rich/examples/bars.py
//
// Use Bar to renderer a sort-of circle.
package main

import (
	"math"

	"github.com/chhongzh/go-rich"
)

const size = 40

func main() {
	for row := 0; row < size; row++ {
		y := (float64(row)/float64(size-1))*2 - 1
		x := math.Sqrt(1 - y*y)
		color := rich.ColorFromRGB((1+y)*127.5, 0, 0)
		bar := rich.NewBar(2, 1-x, 1+x, rich.WithBarWidth(size*2), rich.WithBarColor(color))
		rich.Print(rich.NewAlignCenter(bar))
	}
}
