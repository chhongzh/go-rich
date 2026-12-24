package rich

// This file defines the shared protocol types that every ported module uses.
// Keep it small and stable: all renderables in the package implement Renderable.

// JustifyMethod is the equivalent of Python's JustifyMethod literal.
type JustifyMethod string

const (
	JustifyDefault JustifyMethod = "default"
	JustifyLeft    JustifyMethod = "left"
	JustifyCenter  JustifyMethod = "center"
	JustifyRight   JustifyMethod = "right"
	JustifyFull    JustifyMethod = "full"
)

// OverflowMethod is the equivalent of Python's OverflowMethod literal.
type OverflowMethod string

const (
	OverflowFold     OverflowMethod = "fold"
	OverflowCrop     OverflowMethod = "crop"
	OverflowEllipsis OverflowMethod = "ellipsis"
	OverflowIgnore   OverflowMethod = "ignore"
)

// AlignMethod is the horizontal alignment method used by Align and Text.Align.
type AlignMethod string

const (
	AlignLeft   AlignMethod = "left"
	AlignCenter AlignMethod = "center"
	AlignRight  AlignMethod = "right"
)

// VerticalAlignMethod is the vertical alignment method used by Align.
type VerticalAlignMethod string

const (
	VerticalAlignTop    VerticalAlignMethod = "top"
	VerticalAlignMiddle VerticalAlignMethod = "middle"
	VerticalAlignBottom VerticalAlignMethod = "bottom"
)

// Size is the equivalent of Python's ConsoleDimensions.
type Size struct {
	Width  int
	Height int
}

// ConsoleDimensions is an alias for Size, matching the Python name.
type ConsoleDimensions = Size

// Region defines a rectangular region of the screen.
type Region struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Renderable is the Go equivalent of Python's __rich_console__ protocol.
// Implementations return the segments that make up the rendered output.
type Renderable interface {
	Render(console *Console, options ConsoleOptions) []Segment
}

// Measurable is the Go equivalent of Python's __rich_measure__ protocol.
type Measurable interface {
	Measure(console *Console, options ConsoleOptions) Measurement
}

// RenderableType is any value that can be rendered: string, Renderable, nil.
type RenderableType = any

// StyleType is any value that can be used as a style: Style or string.
type StyleType = any

// ConsoleOptions is the equivalent of rich.console.ConsoleOptions.
type ConsoleOptions struct {
	Size          Size
	LegacyWindows bool
	MinWidth      int
	MaxWidth      int
	IsTerminal    bool
	Encoding      string
	MaxHeight     int
	Justify       *JustifyMethod
	Overflow      *OverflowMethod
	NoWrap        *bool
	Highlight     *bool
	Markup        *bool
	Height        *int
}

// AsciiOnly reports whether the options encoding is not utf-*.
func (o ConsoleOptions) AsciiOnly() bool {
	return len(o.Encoding) < 3 || o.Encoding[:3] != "utf"
}

// Copy returns a copy of the options.
func (o ConsoleOptions) Copy() ConsoleOptions {
	return o
}

// WithWidth returns a copy with min_width and max_width set to width.
func (o ConsoleOptions) WithWidth(width int) ConsoleOptions {
	if width < 0 {
		width = 0
	}
	o.MinWidth = width
	o.MaxWidth = width
	return o
}

// WithHeight returns a copy with max_height and height updated.
func (o ConsoleOptions) WithHeight(height *int) ConsoleOptions {
	if height != nil {
		h := *height
		if h < 0 {
			h = 0
		}
		o.MaxHeight = h
		o.Height = &h
	} else {
		o.Height = nil
	}
	return o
}
