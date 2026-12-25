// Port of ref/rich/examples/bars.py
//
// Use Bar to renderer a sort-of circle.
package main

import (
	"math"

	richalign "github.com/chhongzh/go-rich/align"
	richbar "github.com/chhongzh/go-rich/bar"
	richcolor "github.com/chhongzh/go-rich/color"
	richconsole "github.com/chhongzh/go-rich/console"
)

const size = 40

func main() {
	for row := 0; row < size; row++ {
		y := (float64(row)/float64(size-1))*2 - 1
		x := math.Sqrt(1 - y*y)
		color := richcolor.ColorFromRGB((1+y)*127.5, 0, 0)
		bar := richbar.NewBar(2, 1-x, 1+x, richbar.WithBarWidth(size*2), richbar.WithBarColor(color))
		richconsole.Print(richalign.NewAlignCenter(bar))
	}
}
