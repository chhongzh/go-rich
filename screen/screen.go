package screen

import (
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
)

// Screen is a renderable that fills the terminal screen and crops excess. It
// mirrors rich.screen.Screen.
//
// Python stores the child renderables as a Group in the `renderable`
// attribute; Go callers can set Renderable to any renderable type (multiple
// renderables passed to [NewScreen] are rendered in sequence).
type Screen struct {
	// Renderable is the child renderable. When nil nothing is drawn and the
	// screen is filled with blank lines.
	Renderable geometry.RenderableType
	// Style is an optional background style applied to the screen and its
	// padding.
	Style geometry.StyleType
	// ApplicationMode emits "\n\r" instead of "\n" between lines, which is
	// useful for full screen applications which manage their own cursor.
	ApplicationMode bool
}

// screenGroup renders a sequence of renderables, mirroring the Group that
// Python's Screen stores. Group itself is expected to be provided by the
// containers module; Screen only needs the sequential rendering behaviour.
type ScreenGroup struct { //nolint:revive // established public API name
	Renderables []geometry.RenderableType
}

func (g ScreenGroup) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if len(g.Renderables) == 0 {
		return nil
	}
	segments := make([]core.Segment, 0, len(g.Renderables))
	for _, renderable := range g.Renderables {
		segments = append(segments, console.Render(renderable, &options)...)
	}
	return segments
}

func (g ScreenGroup) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.MeasureRenderables(console, options, g.Renderables...)
}

// ScreenOption configures a [Screen] created with [NewScreenWith].
type ScreenOption func(*Screen) //nolint:revive // established public API name

// WithScreenStyle sets the optional background style (Python's style
// keyword argument).
func WithScreenStyle(style geometry.StyleType) ScreenOption {
	return func(screen *Screen) { screen.Style = style }
}

// WithScreenApplicationMode enables or disables application mode (Python's
// application_mode keyword argument).
func WithScreenApplicationMode(enabled bool) ScreenOption {
	return func(screen *Screen) { screen.ApplicationMode = enabled }
}

// WithScreenRenderables adds child renderables (Python's *renderables
// positional arguments).
func WithScreenRenderables(renderables ...geometry.RenderableType) ScreenOption {
	return func(screen *Screen) {
		screen.setRenderables(append(ScreenRenderables(screen), renderables...))
	}
}

// NewScreen creates a Screen from one or more child renderables. It mirrors
// rich.screen.Screen(*renderables). Set the Style and ApplicationMode fields
// (or use [NewScreenWith]) for the keyword-only arguments.
func NewScreen(renderables ...geometry.RenderableType) *Screen {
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
func ScreenRenderables(screen *Screen) []geometry.RenderableType { //nolint:revive // established public API name
	switch value := screen.Renderable.(type) {
	case nil:
		return nil
	case ScreenGroup:
		return append([]geometry.RenderableType(nil), value.Renderables...)
	case *ScreenGroup:
		if value == nil {
			return nil
		}
		return append([]geometry.RenderableType(nil), value.Renderables...)
	default:
		return []geometry.RenderableType{value}
	}
}

// setRenderables stores renderables on a Screen, mirroring Group(*renderables).
func (s *Screen) setRenderables(renderables []geometry.RenderableType) {
	switch len(renderables) {
	case 0:
		s.Renderable = nil
	case 1:
		s.Renderable = renderables[0]
	default:
		s.Renderable = ScreenGroup{Renderables: append([]geometry.RenderableType(nil), renderables...)}
	}
}

// Render implements [Renderable]. It mirrors Screen.__rich_console__: the
// child renderable is rendered to lines of exactly the options size, shaped
// to fill the screen, and joined with newlines (or "\n\r" in application
// mode).
func (s *Screen) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	width := options.Size.Width
	height := options.Size.Height
	style := console.ResolveOptionalStyle(s.Style)
	renderOptions := options.WithWidth(width).WithHeight(&height)
	lines := console.RenderLines(
		s.Renderable,
		&renderOptions,
		core.WithRenderLinesStyle(style),
		core.WithRenderLinesPad(true),
	)
	lines = core.SetShape(lines, width, core.WithSegmentHeight(height), core.WithSegmentStyle(style))
	newLine := core.Line()
	if s.ApplicationMode {
		newLine = core.Segment{Text: "\n\r"}
	}
	result := make([]core.Segment, 0)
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
func (s *Screen) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	if options.MaxWidth < 1 {
		return core.Measurement{Minimum: 0, Maximum: 0}
	}
	return core.Measurement{Minimum: 0, Maximum: options.MaxWidth}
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
type ScreenContext struct { //nolint:revive // established public API name
	// Console is the console used to update the screen.
	Console core.Console
	// HideCursor hides the cursor while the alternate screen is active.
	HideCursor bool
	// Screen is the Screen renderable updated by [ScreenContext.Update].
	Screen *Screen

	changed bool
}

// NewScreenContext creates a ScreenContext for console. hideCursor controls
// whether the cursor is hidden while active, and style is the optional
// background style for the screen (pass "" or nil for none).
func NewScreenContext(console core.Console, hideCursor bool, style geometry.StyleType) *ScreenContext {
	if console == nil {
		console = core.GetConsole()
	}
	return &ScreenContext{
		Console:    console,
		HideCursor: hideCursor,
		Screen:     NewScreenWith(WithScreenStyle(style)),
	}
}

// ScreenUpdateOption configures [ScreenContext.Update].
type ScreenUpdateOption func(*ScreenUpdateOptions) //nolint:revive // established public API name

type ScreenUpdateOptions struct { //nolint:revive // established public API name
	style    geometry.StyleType
	setStyle bool
}

// WithScreenUpdateStyle replaces the screen style for an update (Python's
// style argument). Passing nil is the same as omitting the option.
func WithScreenUpdateStyle(style geometry.StyleType) ScreenUpdateOption {
	return func(options *ScreenUpdateOptions) {
		options.style = style
		options.setStyle = style != nil
	}
}

// Update replaces the screen content (when renderables is non-empty),
// optionally replaces the style, and prints the screen without a trailing
// newline. It mirrors ScreenContext.update(*renderables, style=None).
func (c *ScreenContext) Update(renderables []geometry.RenderableType, opts ...ScreenUpdateOption) {
	if len(renderables) > 0 {
		c.Screen.setRenderables(renderables)
	}
	options := ScreenUpdateOptions{}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if options.setStyle {
		c.Screen.Style = options.style
	}
	c.Console.PrintWith([]any{c.Screen}, core.WithPrintEnd(""))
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
	_ core.Renderable = (*Screen)(nil)
	_ core.Measurable = (*Screen)(nil)
)
