package rich

import (
	"strings"
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
)

func TestMeasurementSpan(t *testing.T) {
	measurement := core.Measurement{Minimum: 10, Maximum: 100}
	if got := measurement.Span(); got != 90 {
		t.Errorf("Span() = %d, want 90", got)
	}
	if got := (core.Measurement{Minimum: 5, Maximum: 5}).Span(); got != 0 {
		t.Errorf("Span() = %d, want 0", got)
	}
	if got := (core.Measurement{Minimum: 10, Maximum: 5}).Span(); got != -5 {
		t.Errorf("Span() = %d, want -5", got)
	}
}

func TestMeasurementNormalize(t *testing.T) {
	tests := []struct {
		in   core.Measurement
		want core.Measurement
	}{
		{core.Measurement{Minimum: -5, Maximum: 10}, core.Measurement{Minimum: 0, Maximum: 10}},
		{core.Measurement{Minimum: 10, Maximum: 5}, core.Measurement{Minimum: 5, Maximum: 5}},
		{core.Measurement{Minimum: -10, Maximum: -5}, core.Measurement{Minimum: 0, Maximum: 0}},
		{core.Measurement{Minimum: 5, Maximum: -5}, core.Measurement{Minimum: 0, Maximum: 0}},
		{core.Measurement{Minimum: 0, Maximum: 0}, core.Measurement{Minimum: 0, Maximum: 0}},
		{core.Measurement{Minimum: 20, Maximum: 100}, core.Measurement{Minimum: 20, Maximum: 100}},
	}
	for _, tt := range tests {
		if got := tt.in.Normalize(); got != tt.want {
			t.Errorf("Measurement%v.Normalize() = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestMeasurementWithMaximum(t *testing.T) {
	tests := []struct {
		in    core.Measurement
		width int
		want  core.Measurement
	}{
		{core.Measurement{Minimum: 20, Maximum: 100}, 50, core.Measurement{Minimum: 20, Maximum: 50}},
		{core.Measurement{Minimum: 20, Maximum: 100}, 10, core.Measurement{Minimum: 10, Maximum: 10}},
		{core.Measurement{Minimum: -5, Maximum: 10}, 50, core.Measurement{Minimum: -5, Maximum: 10}},
		{core.Measurement{Minimum: -10, Maximum: -5}, 50, core.Measurement{Minimum: -10, Maximum: -5}},
		{core.Measurement{Minimum: 5, Maximum: -5}, 50, core.Measurement{Minimum: 5, Maximum: -5}},
		{core.Measurement{Minimum: 20, Maximum: 100}, 200, core.Measurement{Minimum: 20, Maximum: 100}},
	}
	for _, tt := range tests {
		if got := tt.in.WithMaximum(tt.width); got != tt.want {
			t.Errorf("Measurement%v.WithMaximum(%d) = %v, want %v", tt.in, tt.width, got, tt.want)
		}
	}
}

func TestMeasurementWithMinimum(t *testing.T) {
	tests := []struct {
		in    core.Measurement
		width int
		want  core.Measurement
	}{
		{core.Measurement{Minimum: 20, Maximum: 100}, 30, core.Measurement{Minimum: 30, Maximum: 100}},
		{core.Measurement{Minimum: 20, Maximum: 100}, 10, core.Measurement{Minimum: 20, Maximum: 100}},
		{core.Measurement{Minimum: 20, Maximum: 100}, -5, core.Measurement{Minimum: 20, Maximum: 100}},
		{core.Measurement{Minimum: -5, Maximum: 10}, 30, core.Measurement{Minimum: 30, Maximum: 30}},
		{core.Measurement{Minimum: 10, Maximum: 5}, 30, core.Measurement{Minimum: 30, Maximum: 30}},
		{core.Measurement{Minimum: 5, Maximum: -5}, -5, core.Measurement{Minimum: 5, Maximum: 0}},
	}
	for _, tt := range tests {
		if got := tt.in.WithMinimum(tt.width); got != tt.want {
			t.Errorf("Measurement%v.WithMinimum(%d) = %v, want %v", tt.in, tt.width, got, tt.want)
		}
	}
}

func TestMeasurementClamp(t *testing.T) {
	measurement := core.Measurement{Minimum: 20, Maximum: 100}
	tests := []struct {
		minWidth *int
		maxWidth *int
		want     core.Measurement
	}{
		{richTestInt(10), richTestInt(50), core.Measurement{Minimum: 20, Maximum: 50}},
		{richTestInt(30), richTestInt(50), core.Measurement{Minimum: 30, Maximum: 50}},
		{nil, richTestInt(50), core.Measurement{Minimum: 20, Maximum: 50}},
		{richTestInt(30), nil, core.Measurement{Minimum: 30, Maximum: 100}},
		{nil, nil, core.Measurement{Minimum: 20, Maximum: 100}},
		{richTestInt(150), richTestInt(50), core.Measurement{Minimum: 50, Maximum: 50}},
	}
	for _, tt := range tests {
		if got := measurement.Clamp(tt.minWidth, tt.maxWidth); got != tt.want {
			t.Errorf("Clamp(%v, %v) = %v, want %v", tt.minWidth, tt.maxWidth, got, tt.want)
		}
	}
}

func richTestOptions(maxWidth int) geometry.ConsoleOptions {
	return geometry.ConsoleOptions{MaxWidth: maxWidth, Size: geometry.Size{Width: maxWidth, Height: 25}}
}

func TestMeasurementGetStrings(t *testing.T) {
	tests := []struct {
		text     string
		maxWidth int
		want     core.Measurement
	}{
		{"", 80, core.Measurement{Minimum: 0, Maximum: 0}},
		{"hello", 80, core.Measurement{Minimum: 5, Maximum: 5}},
		{"hello world", 80, core.Measurement{Minimum: 5, Maximum: 11}},
		{"hello  world", 80, core.Measurement{Minimum: 5, Maximum: 12}},
		{"  hello  ", 80, core.Measurement{Minimum: 5, Maximum: 9}},
		{"a\nbb\nccc", 80, core.Measurement{Minimum: 3, Maximum: 3}},
		{"a\n", 80, core.Measurement{Minimum: 1, Maximum: 1}},
		{"\n", 80, core.Measurement{Minimum: 0, Maximum: 0}},
		{"a\r\nbb", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"中文 测试", 80, core.Measurement{Minimum: 4, Maximum: 9}},
		{strings.Repeat("x", 100), 80, core.Measurement{Minimum: 80, Maximum: 80}},
		{"foo\u00a0bar", 80, core.Measurement{Minimum: 3, Maximum: 7}},
		{"abc\tdef", 80, core.Measurement{Minimum: 3, Maximum: 6}},
		{"a\tb", 80, core.Measurement{Minimum: 1, Maximum: 2}},
		{"a\vb", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"a\fb", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"a\rb", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"a\x07b", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"a\x08b", 80, core.Measurement{Minimum: 2, Maximum: 2}},
		{"a\u2028b", 80, core.Measurement{Minimum: 1, Maximum: 1}},
		{"a\u0085b", 80, core.Measurement{Minimum: 1, Maximum: 1}},
		{"a\x1cb", 80, core.Measurement{Minimum: 1, Maximum: 1}},
		{"one two three four five six seven eight nine ten eleven twelve thirteen", 80, core.Measurement{Minimum: 8, Maximum: 71}},
		{"hello world", 3, core.Measurement{Minimum: 3, Maximum: 3}},
		{"hello world", 5, core.Measurement{Minimum: 5, Maximum: 5}},
		{"hello world", 11, core.Measurement{Minimum: 5, Maximum: 11}},
		{"hello", 0, core.Measurement{Minimum: 0, Maximum: 0}},
		{"hello", -5, core.Measurement{Minimum: 0, Maximum: 0}},
	}
	for _, tt := range tests {
		options := richTestOptions(tt.maxWidth)
		got := core.Measurement{}.Get(nil, options, tt.text)
		if got != tt.want {
			t.Errorf("Measurement.Get(%q, maxWidth=%d) = %v, want %v", tt.text, tt.maxWidth, got, tt.want)
		}
		if wrapper := core.MeasureGet(nil, options, tt.text); wrapper != tt.want {
			t.Errorf("MeasureGet(%q, maxWidth=%d) = %v, want %v", tt.text, tt.maxWidth, wrapper, tt.want)
		}
	}
}

type testMeasurableRenderable struct {
	measurement core.Measurement
}

func (r testMeasurableRenderable) Render(console *consolepkg.Console, options geometry.ConsoleOptions) []core.Segment {
	return nil
}

func (r testMeasurableRenderable) Measure(console *consolepkg.Console, options geometry.ConsoleOptions) core.Measurement {
	return r.measurement
}

type testRenderableOnly struct{}

func (testRenderableOnly) Render(console *consolepkg.Console, options geometry.ConsoleOptions) []core.Segment {
	return nil
}

type testMeasurableOnly struct{}

func (testMeasurableOnly) Measure(console *consolepkg.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 1, Maximum: 2}
}

func TestMeasurementGetMeasurable(t *testing.T) {
	tests := []struct {
		measurement core.Measurement
		maxWidth    int
		want        core.Measurement
	}{
		{core.Measurement{Minimum: 3, Maximum: 3}, 80, core.Measurement{Minimum: 3, Maximum: 3}},
		{core.Measurement{Minimum: 0, Maximum: 0}, 80, core.Measurement{Minimum: 0, Maximum: 0}},
		{core.Measurement{Minimum: -5, Maximum: 100}, 50, core.Measurement{Minimum: 0, Maximum: 50}},
		{core.Measurement{Minimum: -5, Maximum: 100}, 200, core.Measurement{Minimum: 0, Maximum: 100}},
		{core.Measurement{Minimum: 10, Maximum: 5}, 80, core.Measurement{Minimum: 5, Maximum: 5}},
		{core.Measurement{Minimum: 100, Maximum: 200}, 10, core.Measurement{Minimum: 10, Maximum: 10}},
		{core.Measurement{Minimum: 3, Maximum: 5}, 4, core.Measurement{Minimum: 3, Maximum: 4}},
	}
	for _, tt := range tests {
		renderable := testMeasurableRenderable{measurement: tt.measurement}
		got := core.Measurement{}.Get(nil, richTestOptions(tt.maxWidth), renderable)
		if got != tt.want {
			t.Errorf("Get(measureable %v, maxWidth=%d) = %v, want %v", tt.measurement, tt.maxWidth, got, tt.want)
		}
	}
}

func TestMeasurementGetRenderableOnly(t *testing.T) {
	got := core.Measurement{}.Get(nil, richTestOptions(42), testRenderableOnly{})
	if got != (core.Measurement{Minimum: 0, Maximum: 42}) {
		t.Errorf("Get(renderable only) = %v, want {0 42}", got)
	}
	// When max_width < 1 the measurement short-circuits to zero.
	got = core.Measurement{}.Get(nil, richTestOptions(0), testRenderableOnly{})
	if got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("Get(renderable only, maxWidth=0) = %v, want {0 0}", got)
	}
}

func TestMeasurementGetSegment(t *testing.T) {
	if got := (core.Measurement{}).Get(nil, richTestOptions(30), core.Segment{}); got != (core.Measurement{Minimum: 0, Maximum: 30}) {
		t.Errorf("Get(Segment) = %v, want {0 30}", got)
	}
	if got := (core.Measurement{}).Get(nil, richTestOptions(30), &core.Segment{}); got != (core.Measurement{Minimum: 0, Maximum: 30}) {
		t.Errorf("Get(*Segment) = %v, want {0 30}", got)
	}
}

func richAssertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected panic", name)
		}
	}()
	fn()
}

func TestMeasurementGetNotRenderable(t *testing.T) {
	richAssertPanics(t, "nil", func() {
		core.Measurement{}.Get(nil, richTestOptions(80), nil)
	})
	richAssertPanics(t, "int", func() {
		core.Measurement{}.Get(nil, richTestOptions(80), 42)
	})
	richAssertPanics(t, "struct", func() {
		core.Measurement{}.Get(nil, richTestOptions(80), struct{}{})
	})
	// Measurable without Renderable is not a renderable in rich's protocol.
	richAssertPanics(t, "measurable only", func() {
		core.Measurement{}.Get(nil, richTestOptions(80), testMeasurableOnly{})
	})
	// max_width < 1 short circuits before checking renderability.
	if got := (core.Measurement{}).Get(nil, richTestOptions(0), nil); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("Get(nil, maxWidth=0) = %v, want {0 0}", got)
	}
}

func TestMeasureRenderables(t *testing.T) {
	options := richTestOptions(80)
	if got := core.MeasureRenderables(nil, options); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("MeasureRenderables() = %v, want {0 0}", got)
	}
	if got := core.MeasureRenderables(nil, options, ""); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("MeasureRenderables(\"\") = %v, want {0 0}", got)
	}
	if got := core.MeasureRenderables(nil, richTestOptions(0), "hello"); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("MeasureRenderables(\"hello\", width 0) = %v, want {0 0}", got)
	}
	if got := core.MeasureRenderables(nil, options, "foo", "hello world"); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("MeasureRenderables(foo, hello world) = %v, want {5 11}", got)
	}
	// Mix measurable renderables and strings: minimum is the max of minimums,
	// maximum is the max of maximums.
	mixed := core.MeasureRenderables(nil, options,
		testMeasurableRenderable{measurement: core.Measurement{Minimum: 2, Maximum: 20}},
		"hello world",
		testMeasurableRenderable{measurement: core.Measurement{Minimum: 7, Maximum: 8}},
	)
	if mixed != (core.Measurement{Minimum: 7, Maximum: 20}) {
		t.Errorf("MeasureRenderables(mixed) = %v, want {7 20}", mixed)
	}
	// Slice expansion works with the variadic signature.
	renderables := []geometry.RenderableType{"foo", "hello world"}
	if got := core.MeasureRenderables(nil, options, renderables...); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("MeasureRenderables(renderables...) = %v, want {5 11}", got)
	}
}

func TestMeasureRenderablesAllZeroMeasurements(t *testing.T) {
	options := richTestOptions(80)
	got := core.MeasureRenderables(nil, options,
		testMeasurableRenderable{measurement: core.Measurement{Minimum: 0, Maximum: 0}},
		testMeasurableRenderable{measurement: core.Measurement{Minimum: 0, Maximum: 0}},
	)
	if got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Errorf("MeasureRenderables(zeros) = %v, want {0 0}", got)
	}
}

func TestMeasurePlainTextHelpers(t *testing.T) {
	lines := py.SplitLines("a\nbb\r\nccc\rd\x0be\u2028f")
	want := []string{"a", "bb", "ccc", "d", "e", "f"}
	if len(lines) != len(want) {
		t.Fatalf("pySplitLines = %q, want %q", lines, want)
	}
	for index := range want {
		if lines[index] != want[index] {
			t.Errorf("pySplitLines[%d] = %q, want %q", index, lines[index], want[index])
		}
	}
	if got := py.SplitLines(""); len(got) != 0 {
		t.Errorf("pySplitLines(\"\") = %q, want empty", got)
	}
	if got := py.StripTextControlCodes("a\x07b\x08c\x0bd\x0ce\rf"); got != "abcdef" {
		t.Errorf("stripTextControlCodes = %q, want abcdef", got)
	}
	if got := py.StripTextControlCodes("plain"); got != "plain" {
		t.Errorf("stripTextControlCodes(plain) = %q", got)
	}
}
