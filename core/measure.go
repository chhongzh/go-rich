package core

import (
	"fmt"

	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
)

// Measurement stores the minimum and maximum widths (in characters) required to
// render an object.
type Measurement struct {
	// Minimum is the minimum number of cells required to render.
	Minimum int
	// Maximum is the maximum number of cells required to render.
	Maximum int
}

// Span gets the difference between maximum and minimum.
func (m Measurement) Span() int {
	return m.Maximum - m.Minimum
}

// Normalize gets a measurement that ensures that minimum <= maximum and
// minimum >= 0.
func (m Measurement) Normalize() Measurement {
	minimum, maximum := m.Minimum, m.Maximum
	minimum = min(max(0, minimum), maximum)
	return Measurement{
		Minimum: max(0, minimum),
		Maximum: max(0, max(minimum, maximum)),
	}
}

// WithMaximum gets a Measurement where the widths are <= width.
func (m Measurement) WithMaximum(width int) Measurement {
	return Measurement{
		Minimum: min(m.Minimum, width),
		Maximum: min(m.Maximum, width),
	}
}

// WithMinimum gets a Measurement where the widths are >= width.
func (m Measurement) WithMinimum(width int) Measurement {
	width = max(0, width)
	return Measurement{
		Minimum: max(m.Minimum, width),
		Maximum: max(m.Maximum, width),
	}
}

// Clamp clamps a measurement within the specified range.
//
// A nil minWidth means no minimum and a nil maxWidth means no maximum.
func (m Measurement) Clamp(minWidth *int, maxWidth *int) Measurement {
	measurement := m
	if minWidth != nil {
		measurement = measurement.WithMinimum(*minWidth)
	}
	if maxWidth != nil {
		measurement = measurement.WithMaximum(*maxWidth)
	}
	return measurement
}

// Get gets a measurement for a renderable.
//
// It mirrors Measurement.get in Python: strings are converted with
// console.render_str (so markup and emoji are parsed before measuring; a nil
// console falls back to measuring plain text), objects implementing Measurable
// are asked for their measurement, and other renderables measure as
// (0, options.MaxWidth). Objects that are not renderable panic, the Go
// equivalent of Python raising NotRenderableError.
func (m Measurement) Get(console Console, options geometry.ConsoleOptions, renderable geometry.RenderableType) Measurement {
	maxWidth := options.MaxWidth
	if maxWidth < 1 {
		return Measurement{0, 0}
	}

	if text, ok := renderable.(string); ok {
		if console != nil {
			// Python converts strings with console.render_str(markup=options.markup,
			// highlight=False) before measuring, so markup and emoji are stripped.
			return console.MeasureText(text, options)
		}
		renderWidth := measurePlainText(text).Normalize().WithMaximum(maxWidth)
		if renderWidth.Maximum < 1 {
			return Measurement{0, 0}
		}
		return renderWidth.Normalize()
	}

	switch renderable.(type) {
	case Segment, *Segment:
		return Measurement{0, maxWidth}
	}

	_, isRenderable := renderable.(Renderable)
	if !isRenderable {
		if measured, ok := measureLegacyRenderable(console, options, renderable); ok {
			return measured
		}
		panic(fmt.Sprintf(
			"Unable to get render width for %v; a str, Segment, or object with __rich_console__ method is required",
			renderable,
		))
	}
	if measurable, ok := renderable.(Measurable); ok {
		renderWidth := measurable.Measure(console, options).Normalize().WithMaximum(maxWidth)
		if renderWidth.Maximum < 1 {
			return Measurement{0, 0}
		}
		return renderWidth.Normalize()
	}
	return Measurement{0, maxWidth}
}

// MeasureGet is a package-level convenience wrapper around Measurement.Get.
func MeasureGet(console Console, options geometry.ConsoleOptions, renderable geometry.RenderableType) Measurement {
	return Measurement{}.Get(console, options, renderable)
}

// MeasureRenderables gets a measurement that would fit a number of renderables.
func MeasureRenderables(console Console, options geometry.ConsoleOptions, renderables ...geometry.RenderableType) Measurement {
	if len(renderables) == 0 {
		return Measurement{0, 0}
	}
	minimum := 0
	maximum := 0
	for index, renderable := range renderables {
		measurement := Measurement{}.Get(console, options, renderable)
		if index == 0 || measurement.Minimum > minimum {
			minimum = measurement.Minimum
		}
		if index == 0 || measurement.Maximum > maximum {
			maximum = measurement.Maximum
		}
	}
	return Measurement{Minimum: minimum, Maximum: maximum}
}

// measurePlainText mirrors Text.__rich_measure__ for the text rich builds from
// a string: control codes are stripped (as Text.__init__ does) and the escaped
// markup is not parsed.
func measurePlainText(text string) Measurement {
	text = py.StripTextControlCodes(text)
	lines := py.SplitLines(text)
	maxTextWidth := 0
	for _, line := range lines {
		if width := cells.CellLen(line); width > maxTextWidth {
			maxTextWidth = width
		}
	}
	minTextWidth := 0
	words := py.SplitWords(text)
	if len(words) > 0 {
		for _, word := range words {
			if width := cells.CellLen(word); width > minTextWidth {
				minTextWidth = width
			}
		}
	} else {
		minTextWidth = maxTextWidth
	}
	return Measurement{Minimum: minTextWidth, Maximum: maxTextWidth}
}
