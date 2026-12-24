package align

import (
	"fmt"
	"strings"

	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/constrain"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/jupyter"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// Align aligns a renderable by adding spaces if necessary. It mirrors
// rich.align.Align.
//
// Vertical is one of "top", "middle" or "bottom"; the zero value "" is the Go
// equivalent of Python's vertical=None (no vertical alignment).
type Align struct {
	// Renderable is the renderable to align.
	Renderable geometry.RenderableType
	// Align is one of "left", "center" or "right".
	Align geometry.AlignMethod
	// Style is an optional style applied to the background padding.
	Style geometry.StyleType
	// Vertical is an optional vertical alignment ("top", "middle" or "bottom").
	// The empty string means no vertical alignment (Python's None).
	Vertical geometry.VerticalAlignMethod
	// Pad pads the right with spaces when true.
	Pad bool
	// Width restricts the contents to the given width, or nil for the default
	// width.
	Width *int
	// Height sets the height of the aligned renderable, or nil to fit to the
	// contents.
	Height *int
}

// AlignOption configures an [Align] created with [NewAlign] or one of its
// helpers.
type AlignOption func(*Align) //nolint:revive // exported name is part of the established public API

// WithAlignStyle sets the optional style applied to the background padding.
func WithAlignStyle(style geometry.StyleType) AlignOption {
	return func(align *Align) { align.Style = style }
}

// WithAlignVertical sets the vertical alignment: "top", "middle" or "bottom".
func WithAlignVertical(vertical geometry.VerticalAlignMethod) AlignOption {
	return func(align *Align) { align.Vertical = vertical }
}

// WithAlignPad sets whether the right of the renderable is padded with spaces.
func WithAlignPad(pad bool) AlignOption {
	return func(align *Align) { align.Pad = pad }
}

// WithAlignWidth restricts the contents to the given width.
func WithAlignWidth(width int) AlignOption {
	return func(align *Align) { align.Width = &width }
}

// WithAlignHeight sets the height of the aligned renderable.
func WithAlignHeight(height int) AlignOption {
	return func(align *Align) { align.Height = &height }
}

// NewAlign creates an Align for renderable. align must be "left", "center" or
// "right"; any other value panics with a *[ConsoleError], mirroring the
// ValueError raised by Python. The default options are pad=true and no
// vertical alignment.
func NewAlign(renderable geometry.RenderableType, align geometry.AlignMethod, opts ...AlignOption) *Align {
	if align != geometry.AlignLeft && align != geometry.AlignCenter && align != geometry.AlignRight {
		panic(&core.ConsoleError{Message: fmt.Sprintf(
			`invalid value for align, expected "left", "center", or "right" (not %s)`,
			color.ColorPyRepr(string(align)),
		)})
	}
	aligned := &Align{
		Renderable: renderable,
		Align:      align,
		Pad:        true,
	}
	for _, option := range opts {
		if option != nil {
			option(aligned)
		}
	}
	if aligned.Vertical != "" &&
		aligned.Vertical != geometry.VerticalAlignTop &&
		aligned.Vertical != geometry.VerticalAlignMiddle &&
		aligned.Vertical != geometry.VerticalAlignBottom {
		panic(&core.ConsoleError{Message: fmt.Sprintf(
			`invalid value for vertical, expected "top", "middle", or "bottom" (not %s)`,
			color.ColorPyRepr(string(aligned.Vertical)),
		)})
	}
	return aligned
}

// NewAlignLeft creates an Align that aligns renderable to the left. It mirrors
// the Align.left classmethod.
func NewAlignLeft(renderable geometry.RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, geometry.AlignLeft, opts...)
}

// NewAlignCenter creates an Align that aligns renderable to the center. It
// mirrors the Align.center classmethod.
func NewAlignCenter(renderable geometry.RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, geometry.AlignCenter, opts...)
}

// NewAlignRight creates an Align that aligns renderable to the right. It
// mirrors the Align.right classmethod.
func NewAlignRight(renderable geometry.RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, geometry.AlignRight, opts...)
}

// Repr returns the Python repr of the Align, e.g. "Align('foo', 'left')".
func (a Align) Repr() string {
	return fmt.Sprintf("Align(%s, %s)", LayoutRenderableRepr(a.Renderable), color.ColorPyRepr(string(a.Align)))
}

// Render implements [Renderable] and mirrors Align.__rich_console__.
func (a Align) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	width := console.Measure(a.Renderable, &options).Maximum
	limit := width
	if a.Width != nil && *a.Width < limit {
		limit = *a.Width
	}
	resetOptions := options.ResetHeight()
	constrained := constrain.Constrain{Renderable: a.Renderable, Width: &limit}
	rendered := console.Render(constrained, &resetOptions)
	lines := core.SplitLines(rendered)
	shape := core.GetShape(lines)
	width, height := shape.Width, shape.Height
	lines = core.SetShape(lines, width, core.WithSegmentHeight(height))
	newLine := core.Line()
	excessSpace := options.MaxWidth - width
	var style *stylepkg.Style
	if a.Style != nil {
		resolved := console.GetStyle(a.Style)
		style = &resolved
	}

	segments := a.renderHorizontal(make([]core.Segment, 0), lines, excessSpace, style, newLine)

	blankWidth := options.MaxWidth
	if a.Width != nil && *a.Width != 0 {
		blankWidth = *a.Width
	}
	var blankLine core.Segment
	if a.Pad {
		blankLine = core.Segment{Text: core.TextPyRepeat(" ", blankWidth) + "\n", Style: style}
	} else {
		blankLine = core.Segment{Text: "\n"}
	}

	var verticalHeight *int
	if a.Height != nil && *a.Height != 0 {
		verticalHeight = a.Height
	} else {
		verticalHeight = options.Height
	}
	if a.Vertical != "" && verticalHeight != nil {
		segments = applyVerticalAlignment(segments, a.Vertical, *verticalHeight, height, blankLine)
	}

	if core.TextStyleTruthy(a.Style) {
		resolved := console.GetStyle(a.Style)
		segments = core.ApplyStyle(segments, &resolved, nil)
	}
	return segments
}

// renderHorizontal appends each line with horizontal padding according to
// a.Align and returns the resulting segments.
func (a Align) renderHorizontal(segments []core.Segment, lines [][]core.Segment, excessSpace int, style *stylepkg.Style, newLine core.Segment) []core.Segment {
	if excessSpace <= 0 {
		// Exact fit.
		for _, line := range lines {
			segments = append(segments, line...)
			segments = append(segments, newLine)
		}
		return segments
	}
	switch a.Align {
	case geometry.AlignLeft:
		// Pad on the right.
		var pad *core.Segment
		if a.Pad {
			value := core.Segment{Text: strings.Repeat(" ", excessSpace), Style: style}
			pad = &value
		}
		for _, line := range lines {
			segments = append(segments, line...)
			if pad != nil {
				segments = append(segments, *pad)
			}
			segments = append(segments, newLine)
		}
	case geometry.AlignCenter:
		// Pad left and right.
		left := py.FloorDivInt(excessSpace, 2)
		pad := core.Segment{Text: strings.Repeat(" ", left), Style: style}
		var padRight *core.Segment
		if a.Pad {
			value := core.Segment{Text: strings.Repeat(" ", excessSpace-left), Style: style}
			padRight = &value
		}
		for _, line := range lines {
			if left > 0 {
				segments = append(segments, pad)
			}
			segments = append(segments, line...)
			if padRight != nil && padRight.Text != "" {
				segments = append(segments, *padRight)
			}
			segments = append(segments, newLine)
		}
	case geometry.AlignRight:
		// Padding on the left (the pad flag is not consulted, as in Python).
		pad := core.Segment{Text: strings.Repeat(" ", excessSpace), Style: style}
		for _, line := range lines {
			segments = append(segments, pad)
			segments = append(segments, line...)
			segments = append(segments, newLine)
		}
	}
	return segments
}

// applyVerticalAlignment adds blank lines above and/or below segments according
// to vertical and the available verticalHeight.
func applyVerticalAlignment(segments []core.Segment, vertical geometry.VerticalAlignMethod, verticalHeight, height int, blankLine core.Segment) []core.Segment {
	switch vertical {
	case geometry.VerticalAlignTop:
		bottomSpace := verticalHeight - height
		return append(segments, makeBlankLines(blankLine, bottomSpace)...)
	case geometry.VerticalAlignMiddle:
		topSpace := py.FloorDivInt(verticalHeight-height, 2)
		bottomSpace := verticalHeight - topSpace - height
		combined := makeBlankLines(blankLine, topSpace)
		combined = append(combined, segments...)
		return append(combined, makeBlankLines(blankLine, bottomSpace)...)
	default: // bottom
		topSpace := verticalHeight - height
		combined := makeBlankLines(blankLine, topSpace)
		return append(combined, segments...)
	}
}

// makeBlankLines returns count copies of blankLine.
func makeBlankLines(blankLine core.Segment, count int) []core.Segment {
	result := make([]core.Segment, 0, max(0, count))
	for index := 0; index < count; index++ {
		result = append(result, blankLine)
	}
	return result
}

// Measure implements [Measurable] and mirrors Align.__rich_measure__.
func (a Align) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{}.Get(console, options, a.Renderable)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (a Align) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), a, include, exclude)
}

// VerticalCenter vertically aligns a renderable.
//
// Deprecated: this class mirrors Python's deprecated rich.align.VerticalCenter;
// prefer [Align] with vertical "middle".
type VerticalCenter struct {
	// Renderable is the renderable to align.
	Renderable geometry.RenderableType
	// Style is an optional style applied to the background.
	Style geometry.StyleType
}

// NewVerticalCenter creates a VerticalCenter for renderable. An optional style
// may be given as the second argument.
func NewVerticalCenter(renderable geometry.RenderableType, style ...geometry.StyleType) *VerticalCenter {
	vc := &VerticalCenter{Renderable: renderable}
	if len(style) > 0 {
		vc.Style = style[0]
	}
	return vc
}

// Repr returns the Python repr of the VerticalCenter.
func (v VerticalCenter) Repr() string {
	return fmt.Sprintf("VerticalCenter(%s)", LayoutRenderableRepr(v.Renderable))
}

// Render implements [Renderable] and mirrors VerticalCenter.__rich_console__.
func (v VerticalCenter) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	var style *stylepkg.Style
	if v.Style != nil {
		resolved := console.GetStyle(v.Style)
		style = &resolved
	}
	resetOptions := options.ResetHeight()
	lines := console.RenderLines(v.Renderable, &resetOptions, core.WithRenderLinesPad(false))
	shape := core.GetShape(lines)
	width := shape.Width
	newLine := core.Line()
	height := options.Size.Height
	if options.Height != nil && *options.Height != 0 {
		height = *options.Height
	}
	topSpace := py.FloorDivInt(height-len(lines), 2)
	bottomSpace := height - topSpace - len(lines)
	blankLine := core.Segment{Text: core.TextPyRepeat(" ", width), Style: style}

	segments := make([]core.Segment, 0, len(lines)+max(0, topSpace)+max(0, bottomSpace))
	for index := 0; index < topSpace; index++ {
		segments = append(segments, blankLine, newLine)
	}
	for _, line := range lines {
		segments = append(segments, line...)
		segments = append(segments, newLine)
	}
	for index := 0; index < bottomSpace; index++ {
		segments = append(segments, blankLine, newLine)
	}
	return segments
}

// Measure implements [Measurable] and mirrors VerticalCenter.__rich_measure__.
func (v VerticalCenter) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{}.Get(console, options, v.Renderable)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (v VerticalCenter) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), v, include, exclude)
}

// layoutRenderableRepr formats a renderable the way Python's repr would for
// the common renderable values used by the layout renderables (strings, Text
// and nil).
func LayoutRenderableRepr(value geometry.RenderableType) string {
	switch typed := value.(type) {
	case nil:
		return "None"
	case string:
		return color.ColorPyRepr(typed)
	case *core.Text:
		if typed == nil {
			return "None"
		}
		return typed.Repr()
	case core.Text:
		return typed.Repr()
	default:
		if reprer, ok := value.(interface{ Repr() string }); ok {
			return reprer.Repr()
		}
		return core.HighlighterValueRepr(value)
	}
}

var (
	_ core.Renderable = Align{}
	_ core.Measurable = Align{}
	_ core.Renderable = VerticalCenter{}
	_ core.Measurable = VerticalCenter{}
)
