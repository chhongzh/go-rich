package console

import (
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
)

// MeasureText measures a string the way Measurement.Get does when a console is
// available: markup and emoji are parsed and highlighting is disabled.
func (c *Console) MeasureText(text string, options geometry.ConsoleOptions) core.Measurement {
	maxWidth := options.MaxWidth
	if maxWidth < 1 {
		return core.Measurement{Minimum: 0, Maximum: 0}
	}
	highlight := false
	rendered := c.renderStr(text, core.RenderStrOptions{
		Markup:    options.Markup,
		Highlight: &highlight,
	})
	renderWidth := rendered.Measure(c, options).Normalize().WithMaximum(maxWidth)
	if renderWidth.Maximum < 1 {
		return core.Measurement{Minimum: 0, Maximum: 0}
	}
	return renderWidth.Normalize()
}

// BeginBuffer enters a buffered output context. It is the interface method
// counterpart of the private enterBuffer used by other packages.
func (c *Console) BeginBuffer() {
	c.enterBuffer()
}

// EndBuffer leaves a buffered output context.
func (c *Console) EndBuffer() {
	c.exitBuffer()
}

// TakeBuffer removes and returns the current output buffer.
func (c *Console) TakeBuffer() []core.Segment {
	c.mu.Lock()
	defer c.mu.Unlock()
	buffer := append([]core.Segment(nil), c.buffer...)
	c.buffer = c.buffer[:0]
	return buffer
}

// ClearBuffer discards the current output buffer.
func (c *Console) ClearBuffer() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.buffer = c.buffer[:0]
}

// LiveStack returns a copy of the live display stack.
func (c *Console) LiveStack() []any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]any(nil), c.liveStack...)
}

// GetTabSize returns the configured tab size.
func (c *Console) GetTabSize() int {
	return c.TabSize
}

// SafeBoxEnabled reports whether safe box characters are enabled.
func (c *Console) SafeBoxEnabled() bool {
	return c.SafeBox
}

// GetTimeNow returns the current time in seconds from the console clock, or 0
// when no clock is configured.
func (c *Console) GetTimeNow() float64 {
	if c.GetTime != nil {
		return c.GetTime()
	}
	return 0
}

// ConsoleFrom converts a core.Console interface value to the concrete
// *Console when it holds one, and returns nil otherwise.
func ConsoleFrom(console core.Console) *Console { //nolint:revive // established public helper name
	if console == nil {
		return nil
	}
	c, _ := console.(*Console)
	return c
}

func init() {
	core.SetConsoleProvider(func() core.Console { return GetConsole() })
	core.SetLegacyRenderableCheck(func(value any) bool {
		_, ok := value.(interface {
			Render(*Console, geometry.ConsoleOptions) []core.Segment
		})
		return ok
	})
	core.SetLegacyRenderHook(func(console core.Console, options geometry.ConsoleOptions, renderable any) ([]core.Segment, bool) {
		legacy, ok := renderable.(interface {
			Render(*Console, geometry.ConsoleOptions) []core.Segment
		})
		if !ok {
			return nil, false
		}
		var c *Console
		if console != nil {
			c, _ = console.(*Console)
		}
		return legacy.Render(c, options), true
	})
	core.SetLegacyMeasureHook(func(renderable any) (bool, core.LegacyMeasureFunc) {
		if _, ok := renderable.(interface {
			Render(*Console, geometry.ConsoleOptions) []core.Segment
		}); !ok {
			return false, nil
		}
		if measurable, ok := renderable.(interface {
			Measure(*Console, geometry.ConsoleOptions) core.Measurement
		}); ok {
			return true, func(console core.Console, options geometry.ConsoleOptions) core.Measurement {
				var c *Console
				if console != nil {
					c, _ = console.(*Console)
				}
				return measurable.Measure(c, options)
			}
		}
		return true, nil
	})
}
