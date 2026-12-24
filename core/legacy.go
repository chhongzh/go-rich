package core

import "github.com/chhongzh/go-rich/geometry"

// LegacyMeasureFunc measures a renderable that implements the legacy
// Measurable protocol (with a concrete *console.Console parameter).
type LegacyMeasureFunc func(console Console, options geometry.ConsoleOptions) Measurement

var (
	legacyRenderableCheck func(any) bool
	legacyMeasureHook     func(any) (bool, LegacyMeasureFunc)
)

// SetLegacyRenderableCheck registers the probe used by IsRenderable and
// IsRichRenderable to recognize renderables implementing the legacy protocol.
func SetLegacyRenderableCheck(check func(any) bool) {
	legacyRenderableCheck = check
}

func checkLegacyRenderable(value any) bool {
	if legacyRenderableCheck == nil {
		return false
	}
	return legacyRenderableCheck(value)
}

// SetLegacyMeasureHook registers the probe used by Measurement.Get to measure
// renderables implementing the legacy protocol.
func SetLegacyMeasureHook(hook func(any) (bool, LegacyMeasureFunc)) {
	legacyMeasureHook = hook
}

// measureLegacyRenderable measures renderable when it implements the legacy
// protocol. It reports false when renderable is not a legacy renderable.
func measureLegacyRenderable(console Console, options geometry.ConsoleOptions, renderable any) (Measurement, bool) {
	if legacyMeasureHook == nil {
		return Measurement{}, false
	}
	ok, measure := legacyMeasureHook(renderable)
	if !ok {
		return Measurement{}, false
	}
	maxWidth := options.MaxWidth
	if measure == nil {
		return Measurement{0, maxWidth}, true
	}
	renderWidth := measure(console, options).Normalize().WithMaximum(maxWidth)
	if renderWidth.Maximum < 1 {
		return Measurement{0, 0}, true
	}
	return renderWidth.Normalize(), true
}

// LegacyRenderFunc renders a renderable that implements the legacy protocol
// (with a concrete *console.Console parameter). It reports false when the
// value is not a legacy renderable.
type LegacyRenderFunc func(console Console, options geometry.ConsoleOptions, renderable any) ([]Segment, bool)

var legacyRenderHook LegacyRenderFunc

// SetLegacyRenderHook registers the hook used by core containers to render
// legacy renderables without a console.
func SetLegacyRenderHook(hook LegacyRenderFunc) {
	legacyRenderHook = hook
}

func renderLegacyRenderable(console Console, options geometry.ConsoleOptions, renderable any) ([]Segment, bool) {
	if legacyRenderHook == nil {
		return nil, false
	}
	return legacyRenderHook(console, options, renderable)
}
