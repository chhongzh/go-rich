package rich

// Port of rich/screen.py (plus the ScreenContext helper from console.py).
//
// Screen is a renderable that fills the terminal screen with a child
// renderable and crops any excess. ScreenContext enables the alternate screen
// buffer, optionally hides the cursor and lets callers update the screen
// until it is exited.

// Screen is a renderable that fills the terminal screen and crops excess. It
// mirrors rich.screen.Screen.
//
// Python stores the child renderables as a Group in the `renderable`
// attribute; Go callers can set Renderable to any renderable type (multiple
// renderables passed to [NewScreen] are rendered in sequence).
type Screen struct {
	// Renderable is the child renderable. When nil nothing is drawn and the
	// screen is filled with blank lines.
	Renderable RenderableType
	// Style is an optional background style applied to the screen and its
	// padding.
	Style StyleType
	// ApplicationMode emits "\n\r" instead of "\n" between lines, which is
	// useful for full screen applications which manage their own cursor.
	ApplicationMode bool
}

// screenGroup renders a sequence of renderables, mirroring the Group that
// Python's Screen stores. Group itself is expected to be provided by the
// containers module; Screen only needs the sequential rendering behaviour.
type screenGroup struct {
	Renderables []RenderableType
}

func (g screenGroup) Render(console *Console, options ConsoleOptions) []Segment {
	var segments []Segment
	for _, renderable := range g.Renderables {
		segments = append(segments, console.Render(renderable, &options)...)
	}
	return segments
}

func (g screenGroup) Measure(console *Console, options ConsoleOptions) Measurement {
	return MeasureRenderables(console, options, g.Renderables...)
}

// ScreenOption configures a [Screen] created with [NewScreenWith].
type ScreenOption func(*Screen)

// WithScreenStyle sets the optional background style (Python's style
// keyword argument).
func WithScreenStyle(style StyleType) ScreenOption {
	return func(screen *Screen) { screen.Style = style }
}

// WithScreenApplicationMode enables or disables application mode (Python's
// application_mode keyword argument).
func WithScreenApplicationMode(enabled bool) ScreenOption {
	return func(screen *Screen) { screen.ApplicationMode = enabled }
}

// WithScreenRenderables adds child renderables (Python's *renderables
// positional arguments).
func WithScreenRenderables(renderables ...RenderableType) ScreenOption {
	return func(screen *Screen) {
		screen.setRenderables(append(screenRenderables(screen), renderables...))
	}
}

// NewScreen creates a Screen from one or more child renderables. It mirrors
// rich.screen.Screen(*renderables). Set the Style and ApplicationMode fields
// (or use [NewScreenWith]) for the keyword-only arguments.
func NewScreen(renderables ...RenderableType) *Screen {
	screen := &Screen{}
	screen.setRenderables(renderables)
	return screen
}

// NewScreenWith creates a Screen configured by options, including
// [WithScreenRenderables], [WithScreenStyle] and
// [WithScreenApplicationMode].
func NewScreenWith(opts ...ScreenOption) *Screen {
	screen := &Screen{}
	for _, option := range opts {
		if option != nil {
			option(screen)
		}
	}
	return screen
}

// screenRenderables returns the renderables currently held by a Screen.
func screenRenderables(screen *Screen) []RenderableType {
	switch value := screen.Renderable.(type) {
	case nil:
		return nil
	case screenGroup:
		return append([]RenderableType(nil), value.Renderables...)
	case *screenGroup:
		if value == nil {
			return nil
		}
		return append([]RenderableType(nil), value.Renderables...)
	default:
		return []RenderableType{value}
	}
}

// setRenderables stores renderables on a Screen, mirroring Group(*renderables).
func (s *Screen) setRenderables(renderables []RenderableType) {
	switch len(renderables) {
	case 0:
		s.Renderable = nil
	case 1:
		s.Renderable = renderables[0]
	default:
		s.Renderable = screenGroup{Renderables: append([]RenderableType(nil), renderables...)}
	}
}

// Render implements [Renderable]. It mirrors Screen.__rich_console__: the
// child renderable is rendered to lines of exactly the options size, shaped
// to fill the screen, and joined with newlines (or "\n\r" in application
// mode).
func (s *Screen) Render(console *Console, options ConsoleOptions) []Segment {
	width := options.Size.Width
	height := options.Size.Height
	style := console.resolveOptionalStyle(s.Style)
	renderOptions := options.WithWidth(width).WithHeight(&height)
	lines := console.RenderLines(
		s.Renderable,
		&renderOptions,
		WithRenderLinesStyle(style),
		WithRenderLinesPad(true),
	)
	lines = SetShape(lines, width, WithSegmentHeight(height), WithSegmentStyle(style))
	newLine := Line()
	if s.ApplicationMode {
		newLine = Segment{Text: "\n\r"}
	}
	result := make([]Segment, 0)
	for index, line := range lines {
		result = append(result, line...)
		if index < len(lines)-1 {
			result = append(result, newLine)
		}
	}
	return result
}

// Measure implements [Measurable]. Python's Screen has no __rich_measure__;
// the default measurement (maximum width) is returned for compatibility with
// the Console.Measure protocol.
func (s *Screen) Measure(console *Console, options ConsoleOptions) Measurement {
	if options.MaxWidth < 1 {
		return Measurement{Minimum: 0, Maximum: 0}
	}
	return Measurement{Minimum: 0, Maximum: options.MaxWidth}
}

// ScreenContext enables and disables alternate screen mode around a Screen.
// It mirrors rich.console.ScreenContext.
//
// In Python it is a context manager created by Console.screen(); in Go use
// [NewScreenContext], [ScreenContext.Enter] and [ScreenContext.Exit]
// (typically with defer):
//
//	ctx := rich.NewScreenContext(console, true, "")
//	ctx.Enter()
//	defer ctx.Exit()
//	ctx.Update([]rich.RenderableType{"hello"})
type ScreenContext struct {
	// Console is the console used to update the screen.
	Console *Console
	// HideCursor hides the cursor while the alternate screen is active.
	HideCursor bool
	// Screen is the Screen renderable updated by [ScreenContext.Update].
	Screen *Screen

	changed bool
}

// NewScreenContext creates a ScreenContext for console. hideCursor controls
// whether the cursor is hidden while active, and style is the optional
// background style for the screen (pass "" or nil for none).
func NewScreenContext(console *Console, hideCursor bool, style StyleType) *ScreenContext {
	if console == nil {
		console = GetConsole()
	}
	return &ScreenContext{
		Console:    console,
		HideCursor: hideCursor,
		Screen:     NewScreenWith(WithScreenStyle(style)),
	}
}

// ScreenUpdateOption configures [ScreenContext.Update].
type ScreenUpdateOption func(*screenUpdateOptions)

type screenUpdateOptions struct {
	style    StyleType
	setStyle bool
}

// WithScreenUpdateStyle replaces the screen style for an update (Python's
// style argument). Passing nil is the same as omitting the option.
func WithScreenUpdateStyle(style StyleType) ScreenUpdateOption {
	return func(options *screenUpdateOptions) {
		options.style = style
		options.setStyle = style != nil
	}
}

// Update replaces the screen content (when renderables is non-empty),
// optionally replaces the style, and prints the screen without a trailing
// newline. It mirrors ScreenContext.update(*renderables, style=None).
func (c *ScreenContext) Update(renderables []RenderableType, opts ...ScreenUpdateOption) {
	if len(renderables) > 0 {
		c.Screen.setRenderables(renderables)
	}
	options := screenUpdateOptions{}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if options.setStyle {
		c.Screen.Style = options.style
	}
	c.Console.PrintWith([]any{c.Screen}, WithPrintEnd(""))
}

// Enter enables the alternate screen and, if requested and supported, hides
// the cursor. It returns the context for chaining. It mirrors
// ScreenContext.__enter__.
func (c *ScreenContext) Enter() *ScreenContext {
	c.changed = c.Console.SetAltScreen(true)
	if c.changed && c.HideCursor {
		c.Console.ShowCursor(false)
	}
	return c
}

// Exit disables the alternate screen and restores the cursor if [Enter]
// changed the terminal state. It mirrors ScreenContext.__exit__.
func (c *ScreenContext) Exit() {
	if c.changed {
		c.Console.SetAltScreen(false)
		if c.HideCursor {
			c.Console.ShowCursor(true)
		}
		c.changed = false
	}
}

// Changed reports whether entering the context enabled the alternate screen.
func (c *ScreenContext) Changed() bool {
	return c.changed
}

// Compile-time checks.
var (
	_ Renderable = (*Screen)(nil)
	_ Measurable = (*Screen)(nil)
)
