package rich

// Port of rich/constrain.py.

// Constrain constrains the width of a renderable to a given number of
// characters. It mirrors rich.constrain.Constrain.
//
// Width is the maximum width (in characters) to render. A nil Width is the Go
// equivalent of Python's width=None and renders the renderable without
// constraining it.
type Constrain struct {
	// Renderable is the wrapped renderable.
	Renderable RenderableType
	// Width is the maximum width, or nil for no constraint.
	Width *int
}

// NewConstrain creates a Constrain with the given width. When width is omitted
// the Python default of 80 is used. Use a Constrain literal with a nil Width
// (or set Width to nil afterwards) for Python's width=None.
func NewConstrain(renderable RenderableType, width ...int) *Constrain {
	limit := 80
	if len(width) > 0 {
		limit = width[0]
	}
	return &Constrain{Renderable: renderable, Width: &limit}
}

// Render renders the wrapped renderable with its width constrained. It
// implements [Renderable] and mirrors Constrain.__rich_console__.
func (c Constrain) Render(console *Console, options ConsoleOptions) []Segment {
	if c.Width == nil {
		return console.Render(c.Renderable, &options)
	}
	width := *c.Width
	if options.MaxWidth < width {
		width = options.MaxWidth
	}
	childOptions := options.UpdateWidth(width)
	return console.Render(c.Renderable, &childOptions)
}

// Measure returns the measurement of the wrapped renderable, measured with the
// constrained width. It implements [Measurable] and mirrors
// Constrain.__rich_measure__.
func (c Constrain) Measure(console *Console, options ConsoleOptions) Measurement {
	if c.Width != nil {
		options = options.UpdateWidth(*c.Width)
	}
	return Measurement{}.Get(console, options, c.Renderable)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (c Constrain) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), c, include, exclude)
}

var (
	_ Renderable = Constrain{}
	_ Measurable = Constrain{}
)
