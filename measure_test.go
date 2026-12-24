package rich

import (
	"strings"
	"testing"
)

func TestMeasurementSpan(t *testing.T) {
	measurement := Measurement{10, 100}
	if got := measurement.Span(); got != 90 {
		t.Errorf("Span() = %d, want 90", got)
	}
	if got := (Measurement{5, 5}).Span(); got != 0 {
		t.Errorf("Span() = %d, want 0", got)
	}
	if got := (Measurement{10, 5}).Span(); got != -5 {
		t.Errorf("Span() = %d, want -5", got)
	}
}

func TestMeasurementNormalize(t *testing.T) {
	tests := []struct {
		in   Measurement
		want Measurement
	}{
		{Measurement{-5, 10}, Measurement{0, 10}},
		{Measurement{10, 5}, Measurement{5, 5}},
		{Measurement{-10, -5}, Measurement{0, 0}},
		{Measurement{5, -5}, Measurement{0, 0}},
		{Measurement{0, 0}, Measurement{0, 0}},
		{Measurement{20, 100}, Measurement{20, 100}},
	}
	for _, tt := range tests {
		if got := tt.in.Normalize(); got != tt.want {
			t.Errorf("Measurement%v.Normalize() = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestMeasurementWithMaximum(t *testing.T) {
	tests := []struct {
		in    Measurement
		width int
		want  Measurement
	}{
		{Measurement{20, 100}, 50, Measurement{20, 50}},
		{Measurement{20, 100}, 10, Measurement{10, 10}},
		{Measurement{-5, 10}, 50, Measurement{-5, 10}},
		{Measurement{-10, -5}, 50, Measurement{-10, -5}},
		{Measurement{5, -5}, 50, Measurement{5, -5}},
		{Measurement{20, 100}, 200, Measurement{20, 100}},
	}
	for _, tt := range tests {
		if got := tt.in.WithMaximum(tt.width); got != tt.want {
			t.Errorf("Measurement%v.WithMaximum(%d) = %v, want %v", tt.in, tt.width, got, tt.want)
		}
	}
}

func TestMeasurementWithMinimum(t *testing.T) {
	tests := []struct {
		in    Measurement
		width int
		want  Measurement
	}{
		{Measurement{20, 100}, 30, Measurement{30, 100}},
		{Measurement{20, 100}, 10, Measurement{20, 100}},
		{Measurement{20, 100}, -5, Measurement{20, 100}},
		{Measurement{-5, 10}, 30, Measurement{30, 30}},
		{Measurement{10, 5}, 30, Measurement{30, 30}},
		{Measurement{5, -5}, -5, Measurement{5, 0}},
	}
	for _, tt := range tests {
		if got := tt.in.WithMinimum(tt.width); got != tt.want {
			t.Errorf("Measurement%v.WithMinimum(%d) = %v, want %v", tt.in, tt.width, got, tt.want)
		}
	}
}

func TestMeasurementClamp(t *testing.T) {
	measurement := Measurement{20, 100}
	tests := []struct {
		minWidth *int
		maxWidth *int
		want     Measurement
	}{
		{richTestInt(10), richTestInt(50), Measurement{20, 50}},
		{richTestInt(30), richTestInt(50), Measurement{30, 50}},
		{nil, richTestInt(50), Measurement{20, 50}},
		{richTestInt(30), nil, Measurement{30, 100}},
		{nil, nil, Measurement{20, 100}},
		{richTestInt(150), richTestInt(50), Measurement{50, 50}},
	}
	for _, tt := range tests {
		if got := measurement.Clamp(tt.minWidth, tt.maxWidth); got != tt.want {
			t.Errorf("Clamp(%v, %v) = %v, want %v", tt.minWidth, tt.maxWidth, got, tt.want)
		}
	}
}

func richTestOptions(maxWidth int) ConsoleOptions {
	return ConsoleOptions{MaxWidth: maxWidth, Size: Size{Width: maxWidth, Height: 25}}
}

func TestMeasurementGetStrings(t *testing.T) {
	tests := []struct {
		text     string
		maxWidth int
		want     Measurement
	}{
		{"", 80, Measurement{0, 0}},
		{"hello", 80, Measurement{5, 5}},
		{"hello world", 80, Measurement{5, 11}},
		{"hello  world", 80, Measurement{5, 12}},
		{"  hello  ", 80, Measurement{5, 9}},
		{"a\nbb\nccc", 80, Measurement{3, 3}},
		{"a\n", 80, Measurement{1, 1}},
		{"\n", 80, Measurement{0, 0}},
		{"a\r\nbb", 80, Measurement{2, 2}},
		{"中文 测试", 80, Measurement{4, 9}},
		{strings.Repeat("x", 100), 80, Measurement{80, 80}},
		{"foo\u00a0bar", 80, Measurement{3, 7}},
		{"abc\tdef", 80, Measurement{3, 6}},
		{"a\tb", 80, Measurement{1, 2}},
		{"a\vb", 80, Measurement{2, 2}},
		{"a\fb", 80, Measurement{2, 2}},
		{"a\rb", 80, Measurement{2, 2}},
		{"a\x07b", 80, Measurement{2, 2}},
		{"a\x08b", 80, Measurement{2, 2}},
		{"a\u2028b", 80, Measurement{1, 1}},
		{"a\u0085b", 80, Measurement{1, 1}},
		{"a\x1cb", 80, Measurement{1, 1}},
		{"one two three four five six seven eight nine ten eleven twelve thirteen", 80, Measurement{8, 71}},
		{"hello world", 3, Measurement{3, 3}},
		{"hello world", 5, Measurement{5, 5}},
		{"hello world", 11, Measurement{5, 11}},
		{"hello", 0, Measurement{0, 0}},
		{"hello", -5, Measurement{0, 0}},
	}
	for _, tt := range tests {
		options := richTestOptions(tt.maxWidth)
		got := Measurement{}.Get(nil, options, tt.text)
		if got != tt.want {
			t.Errorf("Measurement.Get(%q, maxWidth=%d) = %v, want %v", tt.text, tt.maxWidth, got, tt.want)
		}
		if wrapper := MeasureGet(nil, options, tt.text); wrapper != tt.want {
			t.Errorf("MeasureGet(%q, maxWidth=%d) = %v, want %v", tt.text, tt.maxWidth, wrapper, tt.want)
		}
	}
}

type testMeasurableRenderable struct {
	measurement Measurement
}

func (r testMeasurableRenderable) Render(console *Console, options ConsoleOptions) []Segment {
	return nil
}

func (r testMeasurableRenderable) Measure(console *Console, options ConsoleOptions) Measurement {
	return r.measurement
}

type testRenderableOnly struct{}

func (testRenderableOnly) Render(console *Console, options ConsoleOptions) []Segment {
	return nil
}

type testMeasurableOnly struct{}

func (testMeasurableOnly) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{1, 2}
}

func TestMeasurementGetMeasurable(t *testing.T) {
	tests := []struct {
		measurement Measurement
		maxWidth    int
		want        Measurement
	}{
		{Measurement{3, 3}, 80, Measurement{3, 3}},
		{Measurement{0, 0}, 80, Measurement{0, 0}},
		{Measurement{-5, 100}, 50, Measurement{0, 50}},
		{Measurement{-5, 100}, 200, Measurement{0, 100}},
		{Measurement{10, 5}, 80, Measurement{5, 5}},
		{Measurement{100, 200}, 10, Measurement{10, 10}},
		{Measurement{3, 5}, 4, Measurement{3, 4}},
	}
	for _, tt := range tests {
		renderable := testMeasurableRenderable{measurement: tt.measurement}
		got := Measurement{}.Get(nil, richTestOptions(tt.maxWidth), renderable)
		if got != tt.want {
			t.Errorf("Get(measureable %v, maxWidth=%d) = %v, want %v", tt.measurement, tt.maxWidth, got, tt.want)
		}
	}
}

func TestMeasurementGetRenderableOnly(t *testing.T) {
	got := Measurement{}.Get(nil, richTestOptions(42), testRenderableOnly{})
	if got != (Measurement{0, 42}) {
		t.Errorf("Get(renderable only) = %v, want {0 42}", got)
	}
	// When max_width < 1 the measurement short-circuits to zero.
	got = Measurement{}.Get(nil, richTestOptions(0), testRenderableOnly{})
	if got != (Measurement{0, 0}) {
		t.Errorf("Get(renderable only, maxWidth=0) = %v, want {0 0}", got)
	}
}

func TestMeasurementGetSegment(t *testing.T) {
	if got := (Measurement{}).Get(nil, richTestOptions(30), Segment{}); got != (Measurement{0, 30}) {
		t.Errorf("Get(Segment) = %v, want {0 30}", got)
	}
	if got := (Measurement{}).Get(nil, richTestOptions(30), &Segment{}); got != (Measurement{0, 30}) {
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
		Measurement{}.Get(nil, richTestOptions(80), nil)
	})
	richAssertPanics(t, "int", func() {
		Measurement{}.Get(nil, richTestOptions(80), 42)
	})
	richAssertPanics(t, "struct", func() {
		Measurement{}.Get(nil, richTestOptions(80), struct{}{})
	})
	// Measurable without Renderable is not a renderable in rich's protocol.
	richAssertPanics(t, "measurable only", func() {
		Measurement{}.Get(nil, richTestOptions(80), testMeasurableOnly{})
	})
	// max_width < 1 short circuits before checking renderability.
	if got := (Measurement{}).Get(nil, richTestOptions(0), nil); got != (Measurement{0, 0}) {
		t.Errorf("Get(nil, maxWidth=0) = %v, want {0 0}", got)
	}
}

func TestMeasureRenderables(t *testing.T) {
	options := richTestOptions(80)
	if got := MeasureRenderables(nil, options); got != (Measurement{0, 0}) {
		t.Errorf("MeasureRenderables() = %v, want {0 0}", got)
	}
	if got := MeasureRenderables(nil, options, ""); got != (Measurement{0, 0}) {
		t.Errorf("MeasureRenderables(\"\") = %v, want {0 0}", got)
	}
	if got := MeasureRenderables(nil, richTestOptions(0), "hello"); got != (Measurement{0, 0}) {
		t.Errorf("MeasureRenderables(\"hello\", width 0) = %v, want {0 0}", got)
	}
	if got := MeasureRenderables(nil, options, "foo", "hello world"); got != (Measurement{5, 11}) {
		t.Errorf("MeasureRenderables(foo, hello world) = %v, want {5 11}", got)
	}
	// Mix measurable renderables and strings: minimum is the max of minimums,
	// maximum is the max of maximums.
	mixed := MeasureRenderables(nil, options,
		testMeasurableRenderable{measurement: Measurement{2, 20}},
		"hello world",
		testMeasurableRenderable{measurement: Measurement{7, 8}},
	)
	if mixed != (Measurement{7, 20}) {
		t.Errorf("MeasureRenderables(mixed) = %v, want {7 20}", mixed)
	}
	// Slice expansion works with the variadic signature.
	renderables := []RenderableType{"foo", "hello world"}
	if got := MeasureRenderables(nil, options, renderables...); got != (Measurement{5, 11}) {
		t.Errorf("MeasureRenderables(renderables...) = %v, want {5 11}", got)
	}
}

func TestMeasureRenderablesAllZeroMeasurements(t *testing.T) {
	options := richTestOptions(80)
	got := MeasureRenderables(nil, options,
		testMeasurableRenderable{measurement: Measurement{0, 0}},
		testMeasurableRenderable{measurement: Measurement{0, 0}},
	)
	if got != (Measurement{0, 0}) {
		t.Errorf("MeasureRenderables(zeros) = %v, want {0 0}", got)
	}
}

func TestMeasurePlainTextHelpers(t *testing.T) {
	lines := pySplitLines("a\nbb\r\nccc\rd\x0be\u2028f")
	want := []string{"a", "bb", "ccc", "d", "e", "f"}
	if len(lines) != len(want) {
		t.Fatalf("pySplitLines = %q, want %q", lines, want)
	}
	for index := range want {
		if lines[index] != want[index] {
			t.Errorf("pySplitLines[%d] = %q, want %q", index, lines[index], want[index])
		}
	}
	if got := pySplitLines(""); len(got) != 0 {
		t.Errorf("pySplitLines(\"\") = %q, want empty", got)
	}
	if got := stripTextControlCodes("a\x07b\x08c\x0bd\x0ce\rf"); got != "abcdef" {
		t.Errorf("stripTextControlCodes = %q, want abcdef", got)
	}
	if got := stripTextControlCodes("plain"); got != "plain" {
		t.Errorf("stripTextControlCodes(plain) = %q", got)
	}
}
