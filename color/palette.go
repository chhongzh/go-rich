package color

import (
	"math"
)

// Palette is a palette of available colors.
//
// It is the Go equivalent of rich.palette.Palette. It is defined as a slice of
// ColorTriplet so that Go indexing (palette[i]) mirrors Python's
// Palette.__getitem__.
type Palette []ColorTriplet

// NewPalette creates a Palette from the given colors.
func NewPalette(colors []ColorTriplet) Palette {
	return Palette(append([]ColorTriplet(nil), colors...))
}

// Get returns the color at number.
//
// It matches Python's “Palette.__getitem__“; an out of range index panics
// (the Go analogue of Python's IndexError).
func (p Palette) Get(number int) ColorTriplet {
	return p[number]
}

// Len returns the number of colors in the palette (Python's “len(palette)“).
func (p Palette) Len() int {
	return len(p)
}

// Match finds the index of the color in the palette that most closely matches
// the given color.
//
// The distance metric is the weighted RGB (redmean) formula used by Python
// rich. If the palette is empty, Match returns -1.
func (p Palette) Match(color ColorTriplet) int {
	if len(p) == 0 {
		return -1
	}
	red1, green1, blue1 := int(color.Red), int(color.Green), int(color.Blue)

	distance := func(index int) float64 {
		c := p[index]
		red2, green2, blue2 := int(c.Red), int(c.Green), int(c.Blue)
		redMean := (red1 + red2) / 2
		red := red1 - red2
		green := green1 - green2
		blue := blue1 - blue2
		return math.Sqrt(float64(
			(((512 + redMean) * red * red) >> 8) +
				4*green*green +
				(((767 - redMean) * blue * blue) >> 8),
		))
	}

	minIndex := 0
	minDistance := distance(0)
	for index := 1; index < len(p); index++ {
		if d := distance(index); d < minDistance {
			minIndex = index
			minDistance = d
		}
	}
	return minIndex
}
