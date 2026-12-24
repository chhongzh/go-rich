package core

import (
	"github.com/chhongzh/go-rich/geometry"
)

// Renderable is the Go equivalent of Python's __rich_console__ protocol.
// Implementations return the segments that make up the rendered output.
type Renderable interface {
	Render(console Console, options geometry.ConsoleOptions) []Segment
}

// Measurable is the Go equivalent of Python's __rich_measure__ protocol.
type Measurable interface {
	Measure(console Console, options geometry.ConsoleOptions) Measurement
}
