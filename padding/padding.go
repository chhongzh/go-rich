package padding

import (
	"fmt"
	"math"
	"reflect"

	"github.com/chhongzh/go-rich/align"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/jupyter"
	stylepkg "github.com/chhongzh/go-rich/style"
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
type PaddingDimensions = any //nolint:revive // exported name is part of the established public API

// Padding draws space around content. It mirrors rich.padding.Padding.
type Padding struct {
	// Renderable is the renderable to pad.
	Renderable geometry.RenderableType
	// Top, Right, Bottom and Left are the padding on each side, in cells.
	Top    int
	Right  int
	Bottom int
	Left   int
	// Style is the style applied to the padding characters.
	Style geometry.StyleType
	// Expand expands the padding to fit the available width when true.
	Expand bool
}

// PaddingOption configures a [Padding] created with [NewPadding].
type PaddingOption func(*Padding) //nolint:revive // exported name is part of the established public API

// WithPaddingStyle sets the style applied to the padding characters.
func WithPaddingStyle(style geometry.StyleType) PaddingOption {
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
			panic(&core.ConsoleError{Message: fmt.Sprintf(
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
		size := element.Uint()
		if size > uint64(math.MaxInt) {
			return math.MaxInt
		}
		return int(size) //nolint:gosec // size is bounded to math.MaxInt above
	default:
		panic(fmt.Sprintf("rich: padding values must be integers, got %s", element.Kind()))
	}
}

// NewPadding creates a Padding around renderable with the given padding. The
// default options are style "none" and expand=true.
func NewPadding(renderable geometry.RenderableType, pad PaddingDimensions, opts ...PaddingOption) *Padding {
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
func NewPaddingIndent(renderable geometry.RenderableType, level int) *Padding {
	return NewPadding(renderable, [4]int{0, 0, 0, level}, WithPaddingExpand(false))
}

// Repr returns the Python repr of the Padding.
func (p Padding) Repr() string {
	return fmt.Sprintf(
		"Padding(%s, (%d,%d,%d,%d))",
		align.LayoutRenderableRepr(p.Renderable), p.Top, p.Right, p.Bottom, p.Left,
	)
}

// Render implements [Renderable] and mirrors Padding.__rich_console__.
func (p Padding) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	style := console.GetStyle(p.Style)
	width := options.MaxWidth
	if !p.Expand {
		maximum := core.Measurement{}.Get(console, options, p.Renderable).Maximum
		width = min(maximum+p.Left+p.Right, options.MaxWidth)
	}
	renderOptions := options.UpdateWidth(width - p.Left - p.Right)
	if renderOptions.Height != nil {
		height := *renderOptions.Height - p.Top - p.Bottom
		renderOptions = renderOptions.Update(geometry.WithOptionsHeight(&height))
	}
	lines := console.RenderLines(
		p.Renderable,
		&renderOptions,
		core.WithRenderLinesStyle(style),
		core.WithRenderLinesPad(true),
	)

	leftText := core.TextPyRepeat(" ", p.Left)
	rightText := core.TextPyRepeat(" ", p.Right)
	segments := make([]core.Segment, 0)
	segments = appendBlankLines(segments, p.Top, width, &style)
	rightSegments := make([]core.Segment, 0, 2)
	if p.Right != 0 {
		rightSegments = append(rightSegments, core.Segment{Text: rightText, Style: &style})
	}
	rightSegments = append(rightSegments, core.Line())
	for _, line := range lines {
		if p.Left != 0 {
			segments = append(segments, core.Segment{Text: leftText, Style: &style})
		}
		segments = append(segments, line...)
		segments = append(segments, rightSegments...)
	}
	segments = appendBlankLines(segments, p.Bottom, width, &style)
	return segments
}

// appendBlankLines appends count blank lines of width cells to segments.
func appendBlankLines(segments []core.Segment, count, width int, style *stylepkg.Style) []core.Segment {
	if count == 0 {
		return segments
	}
	blank := core.Segment{Text: core.TextPyRepeat(" ", width) + "\n", Style: style}
	for range count {
		segments = append(segments, blank)
	}
	return segments
}

// Measure implements [Measurable] and mirrors Padding.__rich_measure__.
func (p Padding) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	maxWidth := options.MaxWidth
	extraWidth := p.Left + p.Right
	if maxWidth-extraWidth < 1 {
		return core.Measurement{Minimum: maxWidth, Maximum: maxWidth}
	}
	measurement := core.Measurement{}.Get(console, options, p.Renderable)
	measurement = core.Measurement{
		Minimum: measurement.Minimum + extraWidth,
		Maximum: measurement.Maximum + extraWidth,
	}
	measurement = measurement.WithMaximum(maxWidth)
	return measurement
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (p Padding) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), p, include, exclude)
}

var (
	_ core.Renderable = Padding{}
	_ core.Measurable = Padding{}
)
