package rich

// Port of rich/live_render.py.
//
// LiveRender is a renderable that may be updated (used by rich.live.Live and
// rich.progress.Progress). It records the shape of its last render so that the
// cursor may be moved back to the start of the display on the next update.

// VerticalOverflowMethod is the vertical overflow method of a live display:
// one of "crop", "ellipsis" or "visible". It mirrors
// rich.live_render.VerticalOverflowMethod.
type VerticalOverflowMethod string

const (
	// VerticalOverflowCrop crops the renderable to the available height.
	VerticalOverflowCrop VerticalOverflowMethod = "crop"
	// VerticalOverflowEllipsis crops the renderable and shows an ellipsis on
	// the last line.
	VerticalOverflowEllipsis VerticalOverflowMethod = "ellipsis"
	// VerticalOverflowVisible allows the renderable to overflow the height.
	VerticalOverflowVisible VerticalOverflowMethod = "visible"
)

// LiveRender creates a renderable that may be updated. It mirrors
// rich.live_render.LiveRender.
//
//	renderable (RenderableType): Any renderable object.
//	style (StyleType, optional): An optional style to apply to the renderable. Defaults to "".
//	vertical_overflow (VerticalOverflowMethod, optional): How to handle a renderable taller than the console. Defaults to "ellipsis".
type LiveRender struct {
	// Renderable is the renderable to display.
	Renderable RenderableType
	// Style is an optional style applied to the renderable.
	Style StyleType
	// VerticalOverflow is how to handle renderables taller than the console.
	VerticalOverflow VerticalOverflowMethod

	shape *Size
}

// LiveRenderOption configures a [LiveRender] created with [NewLiveRender].
type LiveRenderOption func(*LiveRender)

// WithLiveRenderStyle sets the style applied to the renderable (Python's
// style argument).
func WithLiveRenderStyle(style StyleType) LiveRenderOption {
	return func(liveRender *LiveRender) {
		liveRender.Style = style
	}
}

// WithLiveRenderVerticalOverflow sets the vertical overflow method (Python's
// vertical_overflow argument).
func WithLiveRenderVerticalOverflow(verticalOverflow VerticalOverflowMethod) LiveRenderOption {
	return func(liveRender *LiveRender) {
		liveRender.VerticalOverflow = verticalOverflow
	}
}

// NewLiveRender creates a LiveRender for renderable. It mirrors
// rich.live_render.LiveRender(renderable, style="",
// vertical_overflow="ellipsis").
func NewLiveRender(renderable RenderableType, opts ...LiveRenderOption) *LiveRender {
	liveRender := &LiveRender{
		Renderable:       renderable,
		Style:            "",
		VerticalOverflow: VerticalOverflowEllipsis,
	}
	for _, option := range opts {
		if option != nil {
			option(liveRender)
		}
	}
	return liveRender
}

// LastRenderHeight returns the number of lines in the last render (may be 0 if
// nothing was rendered). It mirrors LiveRender.last_render_height.
func (l *LiveRender) LastRenderHeight() int {
	if l.shape == nil {
		return 0
	}
	return l.shape.Height
}

// Shape returns the shape of the last render and whether a render has
// happened. It exposes the private _shape attribute of the Python class.
func (l *LiveRender) Shape() (Size, bool) {
	if l.shape == nil {
		return Size{}, false
	}
	return *l.shape, true
}

// SetShape sets the recorded shape of the last render. It is the Go
// equivalent of assigning to the private _shape attribute in Python.
func (l *LiveRender) SetShape(shape *Size) {
	l.shape = shape
}

// SetRenderable sets a new renderable. It mirrors LiveRender.set_renderable.
func (l *LiveRender) SetRenderable(renderable RenderableType) {
	l.Renderable = renderable
}

// PositionCursor returns control codes to move the cursor to the beginning of
// the live render. It mirrors LiveRender.position_cursor.
func (l *LiveRender) PositionCursor() *Control {
	if l.shape == nil {
		return NewControl()
	}
	height := l.shape.Height
	codes := make([]any, 0, 2+2*max(0, height-1))
	codes = append(codes, ControlTypeCarriageReturn, NewControlCode(ControlTypeEraseInLine, 2))
	for index := 0; index < height-1; index++ {
		codes = append(codes, NewControlCode(ControlTypeCursorUp, 1), NewControlCode(ControlTypeEraseInLine, 2))
	}
	return NewControl(codes...)
}

// RestoreCursor returns control codes to clear the render and restore the
// cursor to its previous position. It mirrors LiveRender.restore_cursor.
func (l *LiveRender) RestoreCursor() *Control {
	if l.shape == nil {
		return NewControl()
	}
	height := l.shape.Height
	codes := make([]any, 0, 1+2*max(0, height))
	codes = append(codes, ControlTypeCarriageReturn)
	for index := 0; index < height; index++ {
		codes = append(codes, NewControlCode(ControlTypeCursorUp, 1), NewControlCode(ControlTypeEraseInLine, 2))
	}
	return NewControl(codes...)
}

// Render implements [Renderable]. It mirrors LiveRender.__rich_console__.
func (l *LiveRender) Render(console *Console, options ConsoleOptions) []Segment {
	renderable := l.Renderable
	style := console.GetStyle(l.Style)
	lines := console.RenderLines(renderable, &options, WithRenderLinesStyle(style), WithRenderLinesPad(false))
	shape := GetShape(lines)

	height := shape.Height
	availableHeight := options.Size.Height
	if height > availableHeight {
		switch l.VerticalOverflow {
		case VerticalOverflowCrop:
			keep := availableHeight
			if keep < 0 {
				keep = 0
			}
			if keep > len(lines) {
				keep = len(lines)
			}
			lines = lines[:keep]
			shape = GetShape(lines)
		case VerticalOverflowEllipsis:
			keep := availableHeight - 1
			if keep < 0 {
				keep = 0
			}
			if keep > len(lines) {
				keep = len(lines)
			}
			lines = append([][]Segment(nil), lines[:keep]...)
			overflowText := NewText(
				"...",
				WithTextOverflow(OverflowCrop),
				WithTextJustify(JustifyCenter),
				WithTextEnd(""),
				WithTextStyle("live.ellipsis"),
			)
			lines = append(lines, console.Render(overflowText, &options))
			shape = GetShape(lines)
		}
	}
	recorded := shape
	l.shape = &recorded

	newLine := Line()
	segments := make([]Segment, 0)
	for index, line := range lines {
		segments = append(segments, line...)
		if index < len(lines)-1 {
			segments = append(segments, newLine)
		}
	}
	return segments
}

// Compile-time interface check.
var _ Renderable = (*LiveRender)(nil)
