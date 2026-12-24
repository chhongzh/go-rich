package rich

import "github.com/chhongzh/go-rich/core"

// Legacy render protocol interfaces.
//
// Renderable and Measurable keep the original signature, which takes a
// concrete *Console. They are retained for callers (and renderable types)
// written against the single-package API, such as go-textualize. Renderables
// in this module's subpackages implement core.Renderable, whose console
// parameter is the core.Console interface; the concrete Console implements
// core.Console and dispatches to both protocols.

// Renderable is the legacy render protocol with a concrete *Console parameter.
type Renderable interface {
	Render(console *Console, options ConsoleOptions) []Segment
}

// Measurable is the legacy measure protocol with a concrete *Console parameter.
type Measurable interface {
	Measure(console *Console, options ConsoleOptions) Measurement
}

// RichRenderable is the legacy alias for [Renderable].
//
//nolint:revive // legacy exported alias kept for API compatibility with go-textualize.
type RichRenderable = Renderable

// consoleArg converts a legacy concrete console argument to the interface used
// by the split packages. A nil *Console stays a nil interface so callers can
// still detect a missing console.
func consoleArg(console *Console) core.Console {
	if console == nil {
		return nil
	}
	return console
}

// consoleArgs converts a slice of legacy console arguments, preserving nil
// elements as nil interfaces.
func consoleArgs(consoles ...*Console) []core.Console {
	if len(consoles) == 0 {
		return nil
	}
	out := make([]core.Console, len(consoles))
	for i, console := range consoles {
		if console != nil {
			out[i] = console
		}
	}
	return out
}

// legacyRenderableAdapter presents a core.Renderable through the legacy
// concrete-console protocol. It is used by facade functions (such as
// RenderScope) whose original signature returned the legacy [Renderable].
type legacyRenderableAdapter struct {
	renderable core.Renderable
}

func wrapLegacyRenderable(renderable core.Renderable) Renderable {
	return legacyRenderableAdapter{renderable: renderable}
}

func (a legacyRenderableAdapter) Render(console *Console, options ConsoleOptions) []Segment {
	return a.renderable.Render(consoleArg(console), options)
}

func (a legacyRenderableAdapter) Measure(console *Console, options ConsoleOptions) Measurement {
	return (Measurement{}).Get(consoleArg(console), options, a.renderable)
}
