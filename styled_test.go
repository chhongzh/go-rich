package rich

import (
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	styledpkg "github.com/chhongzh/go-rich/styled"
)

func TestStyledConstruction(t *testing.T) {
	styled := styledpkg.NewStyled("foo", "on red")
	if styled == nil {
		t.Fatal("NewStyled returned nil")
	}
	if styled.Renderable != "foo" {
		t.Errorf("Renderable = %#v, want foo", styled.Renderable)
	}
	if styled.Style != "on red" {
		t.Errorf("Style = %#v, want on red", styled.Style)
	}

	value := styledpkg.Styled{Renderable: "bar", Style: "bold"}
	if value.Renderable != "bar" || value.Style != "bold" {
		t.Errorf("literal Styled = %+v", value)
	}
	var zero styledpkg.Styled
	if zero.Renderable != nil || zero.Style != nil {
		t.Errorf("zero Styled = %+v", zero)
	}

	// Value and pointer both satisfy Renderable and Measurable.
	var _ = styledpkg.Styled.Render
	var _ = styledpkg.Styled.Measure
	var _ = (*styledpkg.Styled).Render
	var _ = (*styledpkg.Styled).Measure
}

// styledTestMeasurable records how Measure is invoked and returns a fixed
// measurement.
type styledTestMeasurable struct {
	measureCalls int
	renderCalls  int
	console      *consolepkg.Console
	options      geometry.ConsoleOptions
	measurement  core.Measurement
	segments     []core.Segment
}

func (m *styledTestMeasurable) Measure(console *consolepkg.Console, options geometry.ConsoleOptions) core.Measurement {
	m.measureCalls++
	m.console = console
	m.options = options
	return m.measurement
}

func (m *styledTestMeasurable) Render(console *consolepkg.Console, options geometry.ConsoleOptions) []core.Segment {
	m.renderCalls++
	return m.segments
}

func TestStyledMeasure(t *testing.T) {
	// Strings are measured directly by Measurement.Get without touching the
	// console, so a nil console is safe here.
	styled := styledpkg.NewStyled("foo", "on red")
	if got := styled.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 3, Maximum: 3}) {
		t.Errorf("Measure(foo) = %+v, want {3 3}", got)
	}

	styled = styledpkg.NewStyled("hello world", "bold")
	if got := styled.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("Measure(hello world) = %+v, want {5 11}", got)
	}

	// The width is clamped by MaxWidth and normalized.
	if got := styled.Measure(nil, geometry.ConsoleOptions{MaxWidth: 2}); got != (core.Measurement{Minimum: 2, Maximum: 2}) {
		t.Errorf("Measure(hello world, MaxWidth=2) = %+v, want {2 2}", got)
	}

	// Empty strings and a non-positive MaxWidth produce zero measurements.
	if got := styledpkg.NewStyled("", "bold").Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("Measure(empty) = %+v, want {0 0}", got)
	}
	if got := styled.Measure(nil, geometry.ConsoleOptions{MaxWidth: 0}); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("Measure(MaxWidth=0) = %+v, want {0 0}", got)
	}
	if got := styled.Measure(nil, geometry.ConsoleOptions{MaxWidth: -5}); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("Measure(MaxWidth=-5) = %+v, want {0 0}", got)
	}

	// Segments are measured as a range up to MaxWidth.
	if got := styledpkg.NewStyled(core.Segment{Text: "hello"}, "bold").Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 0, Maximum: 80}) {
		t.Errorf("Measure(Segment) = %+v, want {0 80}", got)
	}

	// Text renderables measure via Text.Measure.
	text := core.NewText("hello world")
	if got := styledpkg.NewStyled(text, "bold").Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("Measure(Text) = %+v, want {5 11}", got)
	}

	// A Custom Measurable receives the console and options unchanged.
	inner := &styledTestMeasurable{measurement: core.Measurement{Minimum: 4, Maximum: 9}}
	options := geometry.ConsoleOptions{MaxWidth: 20, MaxHeight: 5}
	got := styledpkg.NewStyled(inner, "bold").Measure(nil, options)
	if got != (core.Measurement{Minimum: 4, Maximum: 9}) {
		t.Errorf("Measure(custom) = %+v, want {4 9}", got)
	}
	if inner.measureCalls != 1 || inner.renderCalls != 0 {
		t.Errorf("call counts: measure=%d render=%d", inner.measureCalls, inner.renderCalls)
	}
	if inner.options != options {
		t.Errorf("options = %+v, want %+v", inner.options, options)
	}

	// MaxWidth clamps custom measurements as well.
	if got = styledpkg.NewStyled(inner, "bold").Measure(nil, geometry.ConsoleOptions{MaxWidth: 6}); got != (core.Measurement{Minimum: 4, Maximum: 6}) {
		t.Errorf("Measure(custom, clamped) = %+v, want {4 6}", got)
	}

	// Styled forwards Measure directly to the wrapped renderable; a renderable
	// that is not measurable or renderable causes Measurement.Get to panic.
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Error("Measure(int) did not panic")
		}
	}()
	styledpkg.NewStyled(42, "bold").Measure(nil, geometry.ConsoleOptions{MaxWidth: 10})
}

func TestStyledMeasureUnwrapsNested(t *testing.T) {
	// Styled around Styled measures the innermost renderable.
	inner := styledpkg.NewStyled("foo", "bold")
	outer := styledpkg.NewStyled(inner, "red")
	if got := outer.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80}); got != (core.Measurement{Minimum: 3, Maximum: 3}) {
		t.Errorf("nested Measure = %+v, want {3 3}", got)
	}
}
