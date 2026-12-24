package rich

// Port of rich/padding.py.

import (
	"fmt"
	"reflect"
)

// PaddingDimensions describes padding around content, in CSS order (top,
// right, bottom, left). It mirrors rich.padding.PaddingDimensions and may be:
//
//   - an int, used for all four sides,
//   - an array or slice with 1 element, used for all four sides,
//   - an array or slice with 2 elements (top/bottom, left/right),
//   - an array or slice with 4 elements (top, right, bottom, left).
//
// For example 1, [2]int{1, 2} or []int{0, 1, 0, 2}. A nil value means no
// padding.
type PaddingDimensions = any

// Padding draws space around content. It mirrors rich.padding.Padding.
type Padding struct {
	// Renderable is the renderable to pad.
	Renderable RenderableType
	// Top, Right, Bottom and Left are the padding on each side, in cells.
	Top    int
	Right  int
	Bottom int
	Left   int
	// Style is the style applied to the padding characters.
	Style StyleType
	// Expand expands the padding to fit the available width when true.
	Expand bool
}

// PaddingOption configures a [Padding] created with [NewPadding].
type PaddingOption func(*Padding)

// WithPaddingStyle sets the style applied to the padding characters.
func WithPaddingStyle(style StyleType) PaddingOption {
	return func(padding *Padding) { padding.Style = style }
}

// WithPaddingExpand sets whether the padding expands to fit the available
// width.
func WithPaddingExpand(expand bool) PaddingOption {
	return func(padding *Padding) { padding.Expand = expand }
}

// UnpackPadding unpacks padding specified in CSS style. It mirrors
// Padding.unpack and returns top, right, bottom and left. It panics with a
// *[ConsoleError] if pad does not have 1, 2 or 4 integers, mirroring the
// ValueError raised by Python.
func UnpackPadding(pad PaddingDimensions) (top, right, bottom, left int) {
	switch value := pad.(type) {
	case nil:
		return 0, 0, 0, 0
	case int:
		return value, value, value, value
	}
	value := reflect.ValueOf(pad)
	if value.Kind() == reflect.Array || value.Kind() == reflect.Slice {
		switch value.Len() {
		case 1:
			padAll := paddingIntAt(value, 0)
			return padAll, padAll, padAll, padAll
		case 2:
			padTop, padRight := paddingIntAt(value, 0), paddingIntAt(value, 1)
			return padTop, padRight, padTop, padRight
		case 4:
			return paddingIntAt(value, 0), paddingIntAt(value, 1), paddingIntAt(value, 2), paddingIntAt(value, 3)
		default:
			panic(&ConsoleError{Message: fmt.Sprintf(
				"1, 2 or 4 integers required for padding; %d given", value.Len(),
			)})
		}
	}
	panic(fmt.Sprintf("rich: padding must be an int or an array or slice of ints, got %T", pad))
}

// paddingIntAt reads an integer element of a padding array or slice.
func paddingIntAt(value reflect.Value, index int) int {
	element := value.Index(index)
	switch element.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(element.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return int(element.Uint())
	default:
		panic(fmt.Sprintf("rich: padding values must be integers, got %s", element.Kind()))
	}
}

// NewPadding creates a Padding around renderable with the given padding. The
// default options are style "none" and expand=true.
func NewPadding(renderable RenderableType, pad PaddingDimensions, opts ...PaddingOption) *Padding {
	top, right, bottom, left := UnpackPadding(pad)
	padding := &Padding{
		Renderable: renderable,
		Top:        top,
		Right:      right,
		Bottom:     bottom,
		Left:       left,
		Style:      "none",
		Expand:     true,
	}
	for _, option := range opts {
		if option != nil {
			option(padding)
		}
	}
	return padding
}

// NewPaddingIndent creates a Padding that renders an indent of level
// characters. It mirrors the Padding.indent classmethod.
func NewPaddingIndent(renderable RenderableType, level int) *Padding {
	return NewPadding(renderable, [4]int{0, 0, 0, level}, WithPaddingExpand(false))
}

// Repr returns the Python repr of the Padding.
func (p Padding) Repr() string {
	return fmt.Sprintf(
		"Padding(%s, (%d,%d,%d,%d))",
		layoutRenderableRepr(p.Renderable), p.Top, p.Right, p.Bottom, p.Left,
	)
}

// Render implements [Renderable] and mirrors Padding.__rich_console__.
func (p Padding) Render(console *Console, options ConsoleOptions) []Segment {
	style := console.GetStyle(p.Style)
	var width int
	if p.Expand {
		width = options.MaxWidth
	} else {
		maximum := Measurement{}.Get(console, options, p.Renderable).Maximum
		width = min(maximum+p.Left+p.Right, options.MaxWidth)
	}
	renderOptions := options.UpdateWidth(width - p.Left - p.Right)
	if renderOptions.Height != nil {
		height := *renderOptions.Height - p.Top - p.Bottom
		renderOptions = renderOptions.Update(WithOptionsHeight(&height))
	}
	lines := console.RenderLines(
		p.Renderable,
		&renderOptions,
		WithRenderLinesStyle(style),
		WithRenderLinesPad(true),
	)

	leftText := textPyRepeat(" ", p.Left)
	rightText := textPyRepeat(" ", p.Right)
	segments := make([]Segment, 0)
	if p.Top != 0 {
		blank := Segment{Text: textPyRepeat(" ", width) + "\n", Style: &style}
		for index := 0; index < p.Top; index++ {
			segments = append(segments, blank)
		}
	}
	rightSegments := make([]Segment, 0, 2)
	if p.Right != 0 {
		rightSegments = append(rightSegments, Segment{Text: rightText, Style: &style})
	}
	rightSegments = append(rightSegments, Line())
	for _, line := range lines {
		if p.Left != 0 {
			segments = append(segments, Segment{Text: leftText, Style: &style})
		}
		segments = append(segments, line...)
		segments = append(segments, rightSegments...)
	}
	if p.Bottom != 0 {
		blank := Segment{Text: textPyRepeat(" ", width) + "\n", Style: &style}
		for index := 0; index < p.Bottom; index++ {
			segments = append(segments, blank)
		}
	}
	return segments
}

// Measure implements [Measurable] and mirrors Padding.__rich_measure__.
func (p Padding) Measure(console *Console, options ConsoleOptions) Measurement {
	maxWidth := options.MaxWidth
	extraWidth := p.Left + p.Right
	if maxWidth-extraWidth < 1 {
		return Measurement{Minimum: maxWidth, Maximum: maxWidth}
	}
	measurement := Measurement{}.Get(console, options, p.Renderable)
	measurement = Measurement{
		Minimum: measurement.Minimum + extraWidth,
		Maximum: measurement.Maximum + extraWidth,
	}
	measurement = measurement.WithMaximum(maxWidth)
	return measurement
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (p Padding) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), p, include, exclude)
}

var (
	_ Renderable = Padding{}
	_ Measurable = Padding{}
)
