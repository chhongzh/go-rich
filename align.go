package rich

// Port of rich/align.py.

import (
	"fmt"
	"strings"
)

// Align aligns a renderable by adding spaces if necessary. It mirrors
// rich.align.Align.
//
// Vertical is one of "top", "middle" or "bottom"; the zero value "" is the Go
// equivalent of Python's vertical=None (no vertical alignment).
type Align struct {
	// Renderable is the renderable to align.
	Renderable RenderableType
	// Align is one of "left", "center" or "right".
	Align AlignMethod
	// Style is an optional style applied to the background padding.
	Style StyleType
	// Vertical is an optional vertical alignment ("top", "middle" or "bottom").
	// The empty string means no vertical alignment (Python's None).
	Vertical VerticalAlignMethod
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
type AlignOption func(*Align)

// WithAlignStyle sets the optional style applied to the background padding.
func WithAlignStyle(style StyleType) AlignOption {
	return func(align *Align) { align.Style = style }
}

// WithAlignVertical sets the vertical alignment: "top", "middle" or "bottom".
func WithAlignVertical(vertical VerticalAlignMethod) AlignOption {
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
func NewAlign(renderable RenderableType, align AlignMethod, opts ...AlignOption) *Align {
	if align != AlignLeft && align != AlignCenter && align != AlignRight {
		panic(&ConsoleError{Message: fmt.Sprintf(
			`invalid value for align, expected "left", "center", or "right" (not %s)`,
			colorPyRepr(string(align)),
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
		aligned.Vertical != VerticalAlignTop &&
		aligned.Vertical != VerticalAlignMiddle &&
		aligned.Vertical != VerticalAlignBottom {
		panic(&ConsoleError{Message: fmt.Sprintf(
			`invalid value for vertical, expected "top", "middle", or "bottom" (not %s)`,
			colorPyRepr(string(aligned.Vertical)),
		)})
	}
	return aligned
}

// NewAlignLeft creates an Align that aligns renderable to the left. It mirrors
// the Align.left classmethod.
func NewAlignLeft(renderable RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, AlignLeft, opts...)
}

// NewAlignCenter creates an Align that aligns renderable to the center. It
// mirrors the Align.center classmethod.
func NewAlignCenter(renderable RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, AlignCenter, opts...)
}

// NewAlignRight creates an Align that aligns renderable to the right. It
// mirrors the Align.right classmethod.
func NewAlignRight(renderable RenderableType, opts ...AlignOption) *Align {
	return NewAlign(renderable, AlignRight, opts...)
}

// Repr returns the Python repr of the Align, e.g. "Align('foo', 'left')".
func (a Align) Repr() string {
	return fmt.Sprintf("Align(%s, %s)", layoutRenderableRepr(a.Renderable), colorPyRepr(string(a.Align)))
}

// Render implements [Renderable] and mirrors Align.__rich_console__.
func (a Align) Render(console *Console, options ConsoleOptions) []Segment {
	width := console.Measure(a.Renderable, &options).Maximum
	limit := width
	if a.Width != nil && *a.Width < limit {
		limit = *a.Width
	}
	resetOptions := options.ResetHeight()
	constrained := Constrain{Renderable: a.Renderable, Width: &limit}
	rendered := console.Render(constrained, &resetOptions)
	lines := SplitLines(rendered)
	shape := GetShape(lines)
	width, height := shape.Width, shape.Height
	lines = SetShape(lines, width, WithSegmentHeight(height))
	newLine := Line()
	excessSpace := options.MaxWidth - width
	var style *Style
	if a.Style != nil {
		resolved := console.GetStyle(a.Style)
		style = &resolved
	}

	segments := make([]Segment, 0)
	if excessSpace <= 0 {
		// Exact fit.
		for _, line := range lines {
			segments = append(segments, line...)
			segments = append(segments, newLine)
		}
	} else {
		switch a.Align {
		case AlignLeft:
			// Pad on the right.
			var pad *Segment
			if a.Pad {
				value := Segment{Text: strings.Repeat(" ", excessSpace), Style: style}
				pad = &value
			}
			for _, line := range lines {
				segments = append(segments, line...)
				if pad != nil {
					segments = append(segments, *pad)
				}
				segments = append(segments, newLine)
			}
		case AlignCenter:
			// Pad left and right.
			left := pyFloorDivInt(excessSpace, 2)
			pad := Segment{Text: strings.Repeat(" ", left), Style: style}
			var padRight *Segment
			if a.Pad {
				value := Segment{Text: strings.Repeat(" ", excessSpace-left), Style: style}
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
		case AlignRight:
			// Padding on the left (the pad flag is not consulted, as in
			// Python).
			pad := Segment{Text: strings.Repeat(" ", excessSpace), Style: style}
			for _, line := range lines {
				segments = append(segments, pad)
				segments = append(segments, line...)
				segments = append(segments, newLine)
			}
		}
	}

	blankWidth := options.MaxWidth
	if a.Width != nil && *a.Width != 0 {
		blankWidth = *a.Width
	}
	var blankLine Segment
	if a.Pad {
		blankLine = Segment{Text: textPyRepeat(" ", blankWidth) + "\n", Style: style}
	} else {
		blankLine = Segment{Text: "\n"}
	}
	blankLines := func(count int) []Segment {
		result := make([]Segment, 0)
		for index := 0; index < count; index++ {
			result = append(result, blankLine)
		}
		return result
	}

	var verticalHeight *int
	if a.Height != nil && *a.Height != 0 {
		verticalHeight = a.Height
	} else {
		verticalHeight = options.Height
	}
	if a.Vertical != "" && verticalHeight != nil {
		switch a.Vertical {
		case VerticalAlignTop:
			bottomSpace := *verticalHeight - height
			segments = append(segments, blankLines(bottomSpace)...)
		case VerticalAlignMiddle:
			topSpace := pyFloorDivInt(*verticalHeight-height, 2)
			bottomSpace := *verticalHeight - topSpace - height
			combined := blankLines(topSpace)
			combined = append(combined, segments...)
			combined = append(combined, blankLines(bottomSpace)...)
			segments = combined
		default: // bottom
			topSpace := *verticalHeight - height
			combined := blankLines(topSpace)
			combined = append(combined, segments...)
			segments = combined
		}
	}

	if textStyleTruthy(a.Style) {
		resolved := console.GetStyle(a.Style)
		segments = ApplyStyle(segments, &resolved, nil)
	}
	return segments
}

// Measure implements [Measurable] and mirrors Align.__rich_measure__.
func (a Align) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{}.Get(console, options, a.Renderable)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (a Align) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), a, include, exclude)
}

// VerticalCenter vertically aligns a renderable.
//
// Deprecated: this class mirrors Python's deprecated rich.align.VerticalCenter;
// prefer [Align] with vertical "middle".
type VerticalCenter struct {
	// Renderable is the renderable to align.
	Renderable RenderableType
	// Style is an optional style applied to the background.
	Style StyleType
}

// NewVerticalCenter creates a VerticalCenter for renderable. An optional style
// may be given as the second argument.
func NewVerticalCenter(renderable RenderableType, style ...StyleType) *VerticalCenter {
	vc := &VerticalCenter{Renderable: renderable}
	if len(style) > 0 {
		vc.Style = style[0]
	}
	return vc
}

// Repr returns the Python repr of the VerticalCenter.
func (v VerticalCenter) Repr() string {
	return fmt.Sprintf("VerticalCenter(%s)", layoutRenderableRepr(v.Renderable))
}

// Render implements [Renderable] and mirrors VerticalCenter.__rich_console__.
func (v VerticalCenter) Render(console *Console, options ConsoleOptions) []Segment {
	var style *Style
	if v.Style != nil {
		resolved := console.GetStyle(v.Style)
		style = &resolved
	}
	resetOptions := options.ResetHeight()
	lines := console.RenderLines(v.Renderable, &resetOptions, WithRenderLinesPad(false))
	shape := GetShape(lines)
	width := shape.Width
	newLine := Line()
	height := options.Size.Height
	if options.Height != nil && *options.Height != 0 {
		height = *options.Height
	}
	topSpace := pyFloorDivInt(height-len(lines), 2)
	bottomSpace := height - topSpace - len(lines)
	blankLine := Segment{Text: textPyRepeat(" ", width), Style: style}

	segments := make([]Segment, 0, len(lines)+max(0, topSpace)+max(0, bottomSpace))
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
func (v VerticalCenter) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{}.Get(console, options, v.Renderable)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (v VerticalCenter) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), v, include, exclude)
}

// layoutRenderableRepr formats a renderable the way Python's repr would for
// the common renderable values used by the layout renderables (strings, Text
// and nil).
func layoutRenderableRepr(value RenderableType) string {
	switch typed := value.(type) {
	case nil:
		return "None"
	case string:
		return colorPyRepr(typed)
	case *Text:
		if typed == nil {
			return "None"
		}
		return typed.Repr()
	case Text:
		return typed.Repr()
	default:
		if reprer, ok := value.(interface{ Repr() string }); ok {
			return reprer.Repr()
		}
		return highlighterValueRepr(value)
	}
}

var (
	_ Renderable = Align{}
	_ Measurable = Align{}
	_ Renderable = VerticalCenter{}
	_ Measurable = VerticalCenter{}
)
