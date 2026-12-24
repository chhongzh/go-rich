package rich

// Port of rich/measure.py.

import (
	"fmt"
	"strings"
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
func (m Measurement) Get(console *Console, options ConsoleOptions, renderable RenderableType) Measurement {
	maxWidth := options.MaxWidth
	if maxWidth < 1 {
		return Measurement{0, 0}
	}

	if text, ok := renderable.(string); ok {
		if console != nil {
			// Python converts strings with console.render_str(markup=options.markup,
			// highlight=False) before measuring, so markup and emoji are stripped.
			highlight := false
			rendered := console.renderStr(text, renderStrOptions{
				markup:    options.Markup,
				highlight: &highlight,
			})
			renderWidth := rendered.Measure(console, options).Normalize().WithMaximum(maxWidth)
			if renderWidth.Maximum < 1 {
				return Measurement{0, 0}
			}
			return renderWidth.Normalize()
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
func MeasureGet(console *Console, options ConsoleOptions, renderable RenderableType) Measurement {
	return Measurement{}.Get(console, options, renderable)
}

// MeasureRenderables gets a measurement that would fit a number of renderables.
func MeasureRenderables(console *Console, options ConsoleOptions, renderables ...RenderableType) Measurement {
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
	text = stripTextControlCodes(text)
	lines := pySplitLines(text)
	maxTextWidth := 0
	for _, line := range lines {
		if width := CellLen(line); width > maxTextWidth {
			maxTextWidth = width
		}
	}
	minTextWidth := 0
	words := splitPyWords(text)
	if len(words) > 0 {
		for _, word := range words {
			if width := CellLen(word); width > minTextWidth {
				minTextWidth = width
			}
		}
	} else {
		minTextWidth = maxTextWidth
	}
	return Measurement{Minimum: minTextWidth, Maximum: maxTextWidth}
}

// stripTextControlCodes removes the control codes that rich strips when it
// constructs a Text from a string (STRIP_CONTROL_CODES in rich/control.py).
func stripTextControlCodes(text string) string {
	needsStrip := false
	for _, character := range text {
		switch character {
		case 7, 8, 11, 12, 13:
			needsStrip = true
		}
		if needsStrip {
			break
		}
	}
	if !needsStrip {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text))
	for _, character := range text {
		switch character {
		case 7, 8, 11, 12, 13:
			continue
		}
		builder.WriteRune(character)
	}
	return builder.String()
}

// splitPyWords mirrors Python's str.split() with no arguments.
func splitPyWords(text string) []string {
	runes := []rune(text)
	words := make([]string, 0)
	position := 0
	for position < len(runes) {
		for position < len(runes) && isPySpace(runes[position]) {
			position++
		}
		start := position
		for position < len(runes) && !isPySpace(runes[position]) {
			position++
		}
		if position > start {
			words = append(words, string(runes[start:position]))
		}
	}
	return words
}

// pySplitLines mirrors Python's str.splitlines().
func pySplitLines(text string) []string {
	if text == "" {
		return []string{}
	}
	runes := []rune(text)
	lines := make([]string, 0)
	lineStart := 0
	index := 0
	for index < len(runes) {
		character := runes[index]
		if isPyLineBreak(character) {
			lines = append(lines, string(runes[lineStart:index]))
			if character == '\r' && index+1 < len(runes) && runes[index+1] == '\n' {
				index++
			}
			index++
			lineStart = index
			continue
		}
		index++
	}
	if lineStart < len(runes) {
		lines = append(lines, string(runes[lineStart:]))
	}
	return lines
}

// isPyLineBreak reports whether r is a line boundary for Python's splitlines().
func isPyLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}
