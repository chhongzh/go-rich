package rich

import (
	"testing"
)

func TestStyledConstruction(t *testing.T) {
	styled := NewStyled("foo", "on red")
	if styled == nil {
		t.Fatal("NewStyled returned nil")
	}
	if styled.Renderable != "foo" {
		t.Errorf("Renderable = %#v, want foo", styled.Renderable)
	}
	if styled.Style != "on red" {
		t.Errorf("Style = %#v, want on red", styled.Style)
	}

	value := Styled{Renderable: "bar", Style: "bold"}
	if value.Renderable != "bar" || value.Style != "bold" {
		t.Errorf("literal Styled = %+v", value)
	}
	var zero Styled
	if zero.Renderable != nil || zero.Style != nil {
		t.Errorf("zero Styled = %+v", zero)
	}

	// Value and pointer both satisfy Renderable and Measurable.
	var _ Renderable = Styled{}
	var _ Measurable = Styled{}
	var _ Renderable = (*Styled)(nil)
	var _ Measurable = (*Styled)(nil)
}

// styledTestMeasurable records how Measure is invoked and returns a fixed
// measurement.
type styledTestMeasurable struct {
	measureCalls int
	renderCalls  int
	console      *Console
	options      ConsoleOptions
	measurement  Measurement
	segments     []Segment
}

func (m *styledTestMeasurable) Measure(console *Console, options ConsoleOptions) Measurement {
	m.measureCalls++
	m.console = console
	m.options = options
	return m.measurement
}

func (m *styledTestMeasurable) Render(console *Console, options ConsoleOptions) []Segment {
	m.renderCalls++
	return m.segments
}

func TestStyledMeasure(t *testing.T) {
	// Strings are measured directly by Measurement.Get without touching the
	// console, so a nil console is safe here.
	styled := NewStyled("foo", "on red")
	if got := styled.Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{3, 3}) {
		t.Errorf("Measure(foo) = %+v, want {3 3}", got)
	}

	styled = NewStyled("hello world", "bold")
	if got := styled.Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{5, 11}) {
		t.Errorf("Measure(hello world) = %+v, want {5 11}", got)
	}

	// The width is clamped by MaxWidth and normalized.
	if got := styled.Measure(nil, ConsoleOptions{MaxWidth: 2}); got != (Measurement{2, 2}) {
		t.Errorf("Measure(hello world, MaxWidth=2) = %+v, want {2 2}", got)
	}

	// Empty strings and a non-positive MaxWidth produce zero measurements.
	if got := NewStyled("", "bold").Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{0, 0}) {
		t.Errorf("Measure(empty) = %+v, want {0 0}", got)
	}
	if got := styled.Measure(nil, ConsoleOptions{MaxWidth: 0}); got != (Measurement{0, 0}) {
		t.Errorf("Measure(MaxWidth=0) = %+v, want {0 0}", got)
	}
	if got := styled.Measure(nil, ConsoleOptions{MaxWidth: -5}); got != (Measurement{0, 0}) {
		t.Errorf("Measure(MaxWidth=-5) = %+v, want {0 0}", got)
	}

	// Segments are measured as a range up to MaxWidth.
	if got := NewStyled(Segment{Text: "hello"}, "bold").Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{0, 80}) {
		t.Errorf("Measure(Segment) = %+v, want {0 80}", got)
	}

	// Text renderables measure via Text.Measure.
	text := NewText("hello world")
	if got := NewStyled(text, "bold").Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{5, 11}) {
		t.Errorf("Measure(Text) = %+v, want {5 11}", got)
	}

	// A Custom Measurable receives the console and options unchanged.
	inner := &styledTestMeasurable{measurement: Measurement{Minimum: 4, Maximum: 9}}
	options := ConsoleOptions{MaxWidth: 20, MaxHeight: 5}
	got := NewStyled(inner, "bold").Measure(nil, options)
	if got != (Measurement{4, 9}) {
		t.Errorf("Measure(custom) = %+v, want {4 9}", got)
	}
	if inner.measureCalls != 1 || inner.renderCalls != 0 {
		t.Errorf("call counts: measure=%d render=%d", inner.measureCalls, inner.renderCalls)
	}
	if inner.options != options {
		t.Errorf("options = %+v, want %+v", inner.options, options)
	}

	// MaxWidth clamps custom measurements as well.
	if got = NewStyled(inner, "bold").Measure(nil, ConsoleOptions{MaxWidth: 6}); got != (Measurement{4, 6}) {
		t.Errorf("Measure(custom, clamped) = %+v, want {4 6}", got)
	}

	// Styled forwards Measure directly to the wrapped renderable; a renderable
	// that is not measurable or renderable causes Measurement.Get to panic.
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Error("Measure(int) did not panic")
		}
	}()
	NewStyled(42, "bold").Measure(nil, ConsoleOptions{MaxWidth: 10})
}

func TestStyledMeasureUnwrapsNested(t *testing.T) {
	// Styled around Styled measures the innermost renderable.
	inner := NewStyled("foo", "bold")
	outer := NewStyled(inner, "red")
	if got := outer.Measure(nil, ConsoleOptions{MaxWidth: 80}); got != (Measurement{3, 3}) {
		t.Errorf("nested Measure = %+v, want {3 3}", got)
	}
}
