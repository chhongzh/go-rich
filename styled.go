package rich

// Port of rich/styled.py.

// Styled applies a style to a renderable. It mirrors rich.styled.Styled.
//
// The style is applied to every segment produced by rendering the wrapped
// renderable, and the measurement of the wrapped renderable is used as is.
type Styled struct {
	// Renderable is the wrapped renderable.
	Renderable RenderableType
	// Style is the style applied across the entire renderable. It may be a
	// style definition string or a Style value.
	Style StyleType
}

// NewStyled creates a Styled that applies style to renderable.
func NewStyled(renderable RenderableType, style StyleType) *Styled {
	return &Styled{Renderable: renderable, Style: style}
}

// Render renders the wrapped renderable and applies the style to every
// segment. It implements [Renderable] and mirrors Styled.__rich_console__.
func (s Styled) Render(console *Console, options ConsoleOptions) []Segment {
	style := console.GetStyle(s.Style)
	renderedSegments := console.Render(s.Renderable, &options)
	return ApplyStyle(renderedSegments, &style, nil)
}

// Measure returns the measurement of the wrapped renderable. It implements
// [Measurable] and mirrors Styled.__rich_measure__.
func (s Styled) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{}.Get(console, options, s.Renderable)
}

var (
	_ Renderable = Styled{}
	_ Measurable = Styled{}
)
