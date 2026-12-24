package rich

import (
	"bytes"
	"strings"
	"testing"
)

// This file tests the basic layout renderables: Align, VerticalCenter,
// Constrain, Padding, Rule, Panel and Columns.
//
// Unless noted otherwise, expected values were captured from the Python rich
// oracle in ref/rich using:
//
//	PYTHONPATH=ref/rich python -c '...'
//
// with a console configured like smokeTestConsole (force_terminal=True,
// color_system="truecolor", legacy_windows=False, _environ={},
// highlight=False) so that the ANSI output matches exactly.

// layoutRecover calls fn and returns the recovered panic value (nil when fn
// returned normally).
func layoutRecover(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

// layoutExpectPanic calls fn and fails the test if it does not panic.
func layoutExpectPanic(t *testing.T, label string, fn func()) (recovered any) {
	t.Helper()
	recovered = layoutRecover(fn)
	if recovered == nil {
		t.Errorf("%s: expected a panic, but none occurred", label)
	}
	return recovered
}

// layoutErrorText converts a recovered panic value to its message text.
func layoutErrorText(recovered any) string {
	switch value := recovered.(type) {
	case error:
		return value.Error()
	case string:
		return value
	default:
		return ""
	}
}

// layoutPrint prints objects with smokeTestConsole and the given print
// options.
func layoutPrint(width int, objects []any, opts ...PrintOption) string {
	console, buffer := smokeTestConsole(width)
	console.PrintWith(objects, opts...)
	return buffer.String()
}

// layoutPrintWithHeight prints objects with a height option, mirroring
// console.print(obj, height=height).
func layoutPrintWithHeight(width int, objects []any, height int) string {
	return layoutPrint(width, objects, WithPrintHeight(height))
}

// layoutPlainConsole builds a console with colors disabled, mirroring the
// Python oracle Console(file=io.StringIO(), width=..., legacy_windows=False,
// _environ={}, highlight=False) whose auto color system resolves to None.
func layoutPlainConsole(width int, opts ...ConsoleOption) (*Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []ConsoleOption{
		WithFile(buffer),
		WithColorSystem(nil),
		WithWidth(width),
		WithLegacyWindows(false),
		WithEnviron(map[string]string{}),
		WithHighlight(false),
	}
	return NewConsole(append(base, opts...)...), buffer
}

// layoutPlainPrint prints objects on a plain (no color) console.
func layoutPlainPrint(width int, objects []any, opts ...ConsoleOption) string {
	console, buffer := layoutPlainConsole(width, opts...)
	console.Print(objects...)
	return buffer.String()
}

// ---------------------------------------------------------------------------
// Align
// ---------------------------------------------------------------------------

func TestLayoutAlignConstruction(t *testing.T) {
	for _, align := range []AlignMethod{AlignLeft, AlignCenter, AlignRight} {
		aligned := NewAlign("foo", align)
		if aligned.Renderable != "foo" {
			t.Errorf("Renderable = %#v, want foo", aligned.Renderable)
		}
		if aligned.Align != align {
			t.Errorf("Align = %q, want %q", aligned.Align, align)
		}
		if !aligned.Pad {
			t.Errorf("Pad = false, want true (default)")
		}
		if aligned.Vertical != "" {
			t.Errorf("Vertical = %q, want empty", aligned.Vertical)
		}
		if aligned.Style != nil {
			t.Errorf("Style = %#v, want nil", aligned.Style)
		}
		if aligned.Width != nil || aligned.Height != nil {
			t.Errorf("Width/Height = %v/%v, want nil/nil", aligned.Width, aligned.Height)
		}
	}

	// The left/center/right helpers mirror the Python classmethods.
	left := NewAlignLeft("foo")
	if left.Align != AlignLeft || left.Renderable != "foo" || !left.Pad {
		t.Errorf("NewAlignLeft = %+v", left)
	}
	center := NewAlignCenter("foo")
	if center.Align != AlignCenter || center.Renderable != "foo" {
		t.Errorf("NewAlignCenter = %+v", center)
	}
	right := NewAlignRight("foo")
	if right.Align != AlignRight || right.Renderable != "foo" {
		t.Errorf("NewAlignRight = %+v", right)
	}

	// Options set the keyword-only arguments.
	styled := NewAlign("foo", AlignCenter,
		WithAlignStyle("on blue"),
		WithAlignVertical(VerticalAlignMiddle),
		WithAlignPad(false),
		WithAlignWidth(20),
		WithAlignHeight(5),
	)
	if styled.Style != "on blue" {
		t.Errorf("Style = %#v, want on blue", styled.Style)
	}
	if styled.Vertical != VerticalAlignMiddle {
		t.Errorf("Vertical = %q, want middle", styled.Vertical)
	}
	if styled.Pad {
		t.Error("Pad = true, want false")
	}
	if styled.Width == nil || *styled.Width != 20 {
		t.Errorf("Width = %v, want 20", styled.Width)
	}
	if styled.Height == nil || *styled.Height != 5 {
		t.Errorf("Height = %v, want 5", styled.Height)
	}

	// All valid vertical alignments are accepted, including the empty
	// string used for Python's None.
	for _, vertical := range []VerticalAlignMethod{"", VerticalAlignTop, VerticalAlignMiddle, VerticalAlignBottom} {
		aligned := NewAlign("foo", AlignLeft, WithAlignVertical(vertical))
		if aligned.Vertical != vertical {
			t.Errorf("Vertical = %q, want %q", aligned.Vertical, vertical)
		}
	}

	// nil options are ignored.
	if got := NewAlign("foo", AlignLeft, nil); got.Align != AlignLeft {
		t.Errorf("NewAlign with nil option = %+v", got)
	}
}

func TestLayoutAlignValidation(t *testing.T) {
	// Python: Align("foo", None) / "middle" / "" / "LEFT" raise ValueError.
	for _, align := range []AlignMethod{"middle", "", "LEFT", "none", "top"} {
		align := align
		recovered := layoutExpectPanic(t, "align "+string(align), func() {
			NewAlign("foo", align)
		})
		message := layoutErrorText(recovered)
		want := `invalid value for align, expected "left", "center", or "right" (not ` + colorPyRepr(string(align)) + `)`
		if message != want {
			t.Errorf("align %q panic message = %q, want %q", align, message, want)
		}
	}

	recovered := layoutExpectPanic(t, "vertical somewhere", func() {
		NewAlign("foo", AlignLeft, WithAlignVertical("somewhere"))
	})
	want := `invalid value for vertical, expected "top", "middle", or "bottom" (not 'somewhere')`
	if message := layoutErrorText(recovered); message != want {
		t.Errorf("vertical panic message = %q, want %q", message, want)
	}
}

func TestLayoutAlignRepr(t *testing.T) {
	cases := []struct {
		align *Align
		want  string
	}{
		{NewAlign("foo", AlignLeft), "Align('foo', 'left')"},
		{NewAlign("foo", AlignCenter), "Align('foo', 'center')"},
		{NewAlign("foo", AlignRight), "Align('foo', 'right')"},
		{NewAlign(nil, AlignLeft), "Align(None, 'left')"},
		{NewAlign(NewText("foo"), AlignCenter), "Align(<text 'foo' [] ''>, 'center')"},
	}
	for _, item := range cases {
		if got := item.align.Repr(); got != item.want {
			t.Errorf("Repr() = %q, want %q", got, item.want)
		}
	}
}

func TestLayoutAlignRender(t *testing.T) {
	cases := []struct {
		name   string
		build  func() RenderableType
		width  int
		height int // 0 means no print height
		want   string
	}{
		{
			name:  "left",
			build: func() RenderableType { return NewAlign("foo", AlignLeft) },
			width: 10,
			want:  "foo       \n",
		},
		{
			name:  "center",
			build: func() RenderableType { return NewAlign("foo", AlignCenter) },
			width: 10,
			want:  "   foo    \n",
		},
		{
			name:  "right",
			build: func() RenderableType { return NewAlign("foo", AlignRight) },
			width: 10,
			want:  "       foo\n",
		},
		{
			name:   "top",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignTop)) },
			width:  10,
			height: 5,
			want:   "foo       \n          \n          \n          \n          \n",
		},
		{
			name:   "middle",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle)) },
			width:  10,
			height: 5,
			want:   "          \n          \nfoo       \n          \n          \n",
		},
		{
			name:   "bottom",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignBottom)) },
			width:  10,
			height: 5,
			want:   "          \n          \n          \n          \nfoo       \n",
		},
		{
			name: "center middle multiline",
			build: func() RenderableType {
				return NewAlign("foo\nbar", AlignCenter, WithAlignVertical(VerticalAlignMiddle))
			},
			width:  10,
			height: 5,
			want:   "          \n   foo    \n   bar    \n          \n          \n",
		},
		{
			name:  "fit",
			build: func() RenderableType { return NewAlign("foobarbaze", AlignCenter) },
			width: 10,
			want:  "foobarbaze\n",
		},
		{
			name:  "no pad center",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignPad(false)) },
			width: 10,
			want:  "   foo\n",
		},
		{
			name:  "no pad left",
			build: func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignPad(false)) },
			width: 10,
			want:  "foo\n",
		},
		{
			name:  "no pad right",
			build: func() RenderableType { return NewAlign("foo", AlignRight, WithAlignPad(false)) },
			width: 10,
			want:  "       foo\n",
		},
		{
			name: "no pad vertical middle",
			build: func() RenderableType {
				return NewAlign("foo", AlignCenter, WithAlignVertical(VerticalAlignMiddle), WithAlignPad(false))
			},
			width:  10,
			height: 5,
			want:   "\n\n   foo\n\n\n",
		},
		{
			name: "width 30",
			build: func() RenderableType {
				words := "Deep in the human unconscious is a pervasive need for a logical universe that makes sense. But the real universe is always one step beyond logic"
				return NewAlign(words, AlignCenter, WithAlignWidth(30))
			},
			width: 40,
			want: "     Deep in the human unconscious      \n" +
				"     is a pervasive need for a          \n" +
				"     logical universe that makes        \n" +
				"     sense. But the real universe       \n" +
				"     is always one step beyond          \n" +
				"     logic                              \n",
		},
		{
			name:  "width 5 center",
			build: func() RenderableType { return NewAlign("hello world", AlignCenter, WithAlignWidth(5)) },
			width: 20,
			want:  "       hello        \n       world        \n",
		},
		{
			name:  "width 5 right",
			build: func() RenderableType { return NewAlign("hello world", AlignRight, WithAlignWidth(5)) },
			width: 20,
			want:  "               hello\n               world\n",
		},
		{
			name:   "height kwarg middle",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle)) },
			width:  10,
			height: 4,
			want:   "          \nfoo       \n          \n          \n",
		},
		{
			name: "width and height",
			build: func() RenderableType {
				return NewAlign("foo", AlignCenter, WithAlignWidth(6), WithAlignHeight(4), WithAlignVertical(VerticalAlignMiddle))
			},
			width: 10,
			want:  "      \n   foo    \n      \n      \n",
		},
		{
			name:  "width zero",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignWidth(0)) },
			width: 10,
			want:  "",
		},
		{
			name: "width zero vertical middle",
			build: func() RenderableType {
				return NewAlign("foo", AlignCenter, WithAlignWidth(0), WithAlignVertical(VerticalAlignMiddle))
			},
			width:  10,
			height: 4,
			want:   "          \n          \n          \n          \n",
		},
		{
			name:  "narrow wraps",
			build: func() RenderableType { return NewAlign("foobar", AlignCenter) },
			width: 3,
			want:  "foo\nbar\n",
		},
		{
			name:  "multiline right",
			build: func() RenderableType { return NewAlign("a\nbb\nccc", AlignRight) },
			width: 6,
			want:  "   a  \n   bb \n   ccc\n",
		},
		{
			name:  "empty",
			build: func() RenderableType { return NewAlign("", AlignCenter) },
			width: 6,
			want:  "",
		},
		{
			name:   "empty vertical middle",
			build:  func() RenderableType { return NewAlign("", AlignCenter, WithAlignVertical(VerticalAlignMiddle)) },
			width:  6,
			height: 3,
			want:   "      \n      \n      \n",
		},
		{
			name:   "height 1 middle",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle)) },
			width:  10,
			height: 1,
			want:   "foo       \n",
		},
		{
			name:   "height smaller than content middle",
			build:  func() RenderableType { return NewAlign("foo\nbar", AlignLeft, WithAlignVertical(VerticalAlignMiddle)) },
			width:  10,
			height: 1,
			want:   "foo       \nbar       \n",
		},
		{
			name:   "height 3 bottom",
			build:  func() RenderableType { return NewAlign("foo\nbar", AlignLeft, WithAlignVertical(VerticalAlignBottom)) },
			width:  10,
			height: 3,
			want:   "          \nfoo       \nbar       \n",
		},
		{
			name: "height zero falls back to options height",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle), WithAlignHeight(0))
			},
			width:  10,
			height: 4,
			want:   "          \nfoo       \n          \n          \n",
		},
		{
			name: "height zero bottom falls back to options height",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignBottom), WithAlignHeight(0))
			},
			width:  10,
			height: 4,
			want:   "          \n          \n          \nfoo       \n",
		},
		{
			name: "negative height",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle), WithAlignHeight(-1))
			},
			width:  10,
			height: 4,
			want:   "foo       \n",
		},
		{
			name: "negative height bottom",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignBottom), WithAlignHeight(-1))
			},
			width:  10,
			height: 4,
			want:   "foo       \n",
		},
		{
			name: "negative height top",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignTop), WithAlignHeight(-1))
			},
			width:  10,
			height: 4,
			want:   "foo       \n",
		},
		{
			name:   "options height zero",
			build:  func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignVertical(VerticalAlignMiddle)) },
			width:  10,
			height: 0,
			want:   "foo       \n",
		},
		{
			name:  "width greater than measured",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignWidth(20)) },
			width: 10,
			want:  "   foo    \n",
		},
		{
			name:  "width equal to measured",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignWidth(3)) },
			width: 10,
			want:  "   foo    \n",
		},
		{
			name:  "emoji center",
			build: func() RenderableType { return NewAlign(":smile:", AlignCenter) },
			width: 10,
			want:  "    😄    \n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			var got string
			if item.height > 0 || item.name == "options height zero" {
				got = layoutPrintWithHeight(item.width, []any{item.build()}, item.height)
			} else {
				got = smokeTestPrint(item.width, []any{item.build()})
			}
			if got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutAlignStyle(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		opts  []PrintOption
		want  string
	}{
		{
			name:  "right",
			build: func() RenderableType { return NewAlign("foo", AlignRight, WithAlignStyle("on blue")) },
			width: 10,
			want:  "\x1b[44m       \x1b[0m\x1b[44mfoo\x1b[0m\n",
		},
		{
			name:  "left",
			build: func() RenderableType { return NewAlign("foo", AlignLeft, WithAlignStyle("on blue")) },
			width: 10,
			want:  "\x1b[44mfoo\x1b[0m\x1b[44m       \x1b[0m\n",
		},
		{
			name:  "center",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignStyle("on blue")) },
			width: 10,
			want:  "\x1b[44m   \x1b[0m\x1b[44mfoo\x1b[0m\x1b[44m    \x1b[0m\n",
		},
		{
			name: "center vertical middle",
			build: func() RenderableType {
				return NewAlign("foo", AlignCenter, WithAlignVertical(VerticalAlignMiddle), WithAlignStyle("on red"))
			},
			width: 10,
			opts:  []PrintOption{WithPrintHeight(5)},
			want: "\x1b[41m          \x1b[0m\n" +
				"\x1b[41m          \x1b[0m\n" +
				"\x1b[41m   \x1b[0m\x1b[41mfoo\x1b[0m\x1b[41m    \x1b[0m\n" +
				"\x1b[41m          \x1b[0m\n" +
				"\x1b[41m          \x1b[0m\n",
		},
		{
			name:  "style none",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignStyle("none")) },
			width: 10,
			want:  "   foo    \n",
		},
		{
			name:  "style empty",
			build: func() RenderableType { return NewAlign("foo", AlignCenter, WithAlignStyle("")) },
			width: 10,
			want:  "   foo    \n",
		},
		{
			name: "pad false left",
			build: func() RenderableType {
				return NewAlign("foo", AlignLeft, WithAlignStyle("on blue"), WithAlignPad(false))
			},
			width: 10,
			want:  "\x1b[44mfoo\x1b[0m\n",
		},
		{
			name: "vertical middle no pad",
			build: func() RenderableType {
				return NewAlign("foo", AlignCenter, WithAlignVertical(VerticalAlignMiddle), WithAlignStyle("on blue"), WithAlignPad(false))
			},
			width: 10,
			opts:  []PrintOption{WithPrintHeight(3)},
			want:  "\n\x1b[44m   \x1b[0m\x1b[44mfoo\x1b[0m\n\n",
		},
		{
			name:  "exact fit with style",
			build: func() RenderableType { return NewAlign("foobarbaz", AlignCenter, WithAlignStyle("on blue")) },
			width: 10,
			want:  "\x1b[44mfoobarbaz\x1b[0m\x1b[44m \x1b[0m\n",
		},
		{
			name:  "text renderable",
			build: func() RenderableType { return NewAlign(NewText("foo", WithTextStyle("bold")), AlignRight) },
			width: 10,
			want:  "       \x1b[1mfoo\x1b[0m\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			got := layoutPrint(item.width, []any{item.build()}, item.opts...)
			if got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutAlignMeasure(t *testing.T) {
	console, _ := smokeTestConsole(20)
	cases := []struct {
		name  string
		build func() RenderableType
		want  Measurement
	}{
		{"foo bar left", func() RenderableType { return NewAlign("foo bar", AlignLeft) }, Measurement{3, 7}},
		{"foo", func() RenderableType { return NewAlign("foo", AlignCenter) }, Measurement{3, 3}},
		{"text", func() RenderableType { return NewAlign(NewText("hello world"), AlignRight) }, Measurement{5, 11}},
		{"width ignored", func() RenderableType { return NewAlign("foo bar", AlignLeft, WithAlignWidth(2)) }, Measurement{3, 7}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			options := console.Options()
			got := item.build().(Measurable).Measure(console, options)
			if got != item.want {
				t.Errorf("Measure = %+v, want %+v", got, item.want)
			}
			if got := console.Measure(item.build(), nil); got != item.want {
				t.Errorf("console.Measure = %+v, want %+v", got, item.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// VerticalCenter
// ---------------------------------------------------------------------------

func TestLayoutVerticalCenterConstruction(t *testing.T) {
	vc := NewVerticalCenter("foo")
	if vc.Renderable != "foo" || vc.Style != nil {
		t.Errorf("NewVerticalCenter = %+v", vc)
	}
	styled := NewVerticalCenter("foo", "on blue")
	if styled.Style != "on blue" {
		t.Errorf("Style = %#v, want on blue", styled.Style)
	}
	if got := vc.Repr(); got != "VerticalCenter('foo')" {
		t.Errorf("Repr = %q, want VerticalCenter('foo')", got)
	}
	if got := NewVerticalCenter(NewText("x")).Repr(); got != "VerticalCenter(<text 'x' [] ''>)" {
		t.Errorf("Repr(Text) = %q", got)
	}
}

func TestLayoutVerticalCenterRender(t *testing.T) {
	// Python oracle: Console(color_system=None, height=6); print(VerticalCenter("foo"))
	// -> "   \n   \nfoo\n   \n   \n   \n"
	console, buffer := smokeTestConsole(6, WithHeight(6))
	console.Print(NewVerticalCenter("foo"))
	if got, want := buffer.String(), "   \n   \nfoo\n   \n   \n   \n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// With style: blank lines are styled, the content is not.
	console, buffer = smokeTestConsole(6, WithHeight(6))
	console.Print(NewVerticalCenter("foo", "on blue"))
	want := "\x1b[44m   \x1b[0m\n\x1b[44m   \x1b[0m\nfoo\n\x1b[44m   \x1b[0m\n\x1b[44m   \x1b[0m\n\x1b[44m   \x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Errorf("styled got %q, want %q", got, want)
	}

	// Multiline content.
	console, buffer = smokeTestConsole(6, WithHeight(5))
	console.Print(NewVerticalCenter("foo\nbar"))
	if got, want := buffer.String(), "   \nfoo\nbar\n   \n   \n"; got != want {
		t.Errorf("multiline got %q, want %q", got, want)
	}

	// Measure matches the wrapped renderable.
	measureConsole, _ := smokeTestConsole(10, WithHeight(6))
	if got := NewVerticalCenter("foo").Measure(measureConsole, measureConsole.Options()); got != (Measurement{3, 3}) {
		t.Errorf("Measure = %+v, want {3 3}", got)
	}

	// A console height of one leaves no room for blank lines.
	console, buffer = smokeTestConsole(6, WithHeight(1))
	console.Print(NewVerticalCenter("foo"))
	if got, want := buffer.String(), "foo\n"; got != want {
		t.Errorf("height 1 got %q, want %q", got, want)
	}

	// A console height of two puts the content at the top (floor division).
	console, buffer = smokeTestConsole(6, WithHeight(2))
	console.Print(NewVerticalCenter("foo"))
	if got, want := buffer.String(), "foo\n   \n"; got != want {
		t.Errorf("height 2 got %q, want %q", got, want)
	}

	// A console height of three centers the content.
	console, buffer = smokeTestConsole(6, WithHeight(3))
	console.Print(NewVerticalCenter("foo"))
	if got, want := buffer.String(), "   \nfoo\n   \n"; got != want {
		t.Errorf("height 3 got %q, want %q", got, want)
	}

	// The print height option takes precedence over the console height.
	console, buffer = smokeTestConsole(6, WithHeight(10))
	console.PrintWith([]any{NewVerticalCenter("foo")}, WithPrintHeight(5))
	if got, want := buffer.String(), "   \n   \nfoo\n   \n   \n"; got != want {
		t.Errorf("print height 5 got %q, want %q", got, want)
	}

	// A print height of zero falls back to the console height (Python's
	// `options.height or options.size.height`).
	console, buffer = smokeTestConsole(6, WithHeight(10))
	console.PrintWith([]any{NewVerticalCenter("foo")}, WithPrintHeight(0))
	if got, want := buffer.String(), "   \n   \n   \n   \nfoo\n   \n   \n   \n   \n   \n"; got != want {
		t.Errorf("print height 0 got %q, want %q", got, want)
	}

	// The content wraps to the console width and the blank line uses the
	// content width from Segment.get_shape.
	console, buffer = smokeTestConsole(2, WithHeight(3))
	console.Print(NewVerticalCenter("foo"))
	if got, want := buffer.String(), "fo\no\n  \n"; got != want {
		t.Errorf("narrow got %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// Constrain
// ---------------------------------------------------------------------------

func TestLayoutConstrainConstruction(t *testing.T) {
	constrained := NewConstrain("foo")
	if constrained.Renderable != "foo" {
		t.Errorf("Renderable = %#v, want foo", constrained.Renderable)
	}
	if constrained.Width == nil || *constrained.Width != 80 {
		t.Errorf("Width = %v, want default 80", constrained.Width)
	}
	width := 12
	custom := NewConstrain("foo", width)
	if custom.Width == nil || *custom.Width != 12 {
		t.Errorf("Width = %v, want 12", custom.Width)
	}
	// A literal with a nil width is Python's width=None.
	unbounded := &Constrain{Renderable: "foo"}
	if unbounded.Width != nil {
		t.Errorf("Width = %v, want nil", unbounded.Width)
	}
}

func TestLayoutConstrainRender(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		want  string
	}{
		{
			name:  "constrain 8",
			build: func() RenderableType { return NewConstrain("hello world this is long", 8) },
			width: 20,
			want:  "hello \nworld \nthis is \nlong\n",
		},
		{
			name:  "width greater than options",
			build: func() RenderableType { return NewConstrain("hello world", 40) },
			width: 20,
			want:  "hello world\n",
		},
		{
			name:  "width nil",
			build: func() RenderableType { return &Constrain{Renderable: "hello world"} },
			width: 20,
			want:  "hello world\n",
		},
		{
			name:  "width zero",
			build: func() RenderableType { return NewConstrain("hello world", 0) },
			width: 20,
			want:  "",
		},
		{
			name:  "negative width",
			build: func() RenderableType { return NewConstrain("hello world", -5) },
			width: 20,
			want:  "",
		},
		{
			name:  "default width 80",
			build: func() RenderableType { return NewConstrain(strings.Repeat("x", 100)) },
			width: 100,
			want:  strings.Repeat("x", 80) + "\n" + strings.Repeat("x", 20) + "\n",
		},
		{
			name:  "width 5",
			build: func() RenderableType { return NewConstrain("hello world", 5) },
			width: 20,
			want:  "hello\nworld\n",
		},
		{
			name:  "text renderable",
			build: func() RenderableType { return NewConstrain(NewText("hello world", WithTextStyle("bold")), 5) },
			width: 20,
			want:  "\x1b[1mhello\x1b[0m\n\x1b[1mworld\x1b[0m\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := smokeTestPrint(item.width, []any{item.build()}); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutConstrainSegments(t *testing.T) {
	console, _ := smokeTestConsole(20)
	options := ConsoleOptions{
		Size:       Size{Width: 20, Height: 25},
		MaxHeight:  25,
		MinWidth:   20,
		MaxWidth:   20,
		IsTerminal: true,
		Encoding:   "utf-8",
	}
	// Python oracle: [(s.text, str(s.style)) for s in console.render(Constrain("hello world", 5), opts)]
	got := smokeTestFormatSegments(NewConstrain("hello world", 5).Render(console, options))
	if want := `{hello\nworld|None},{\n|None}`; got != want {
		t.Errorf("segments = %s, want %s", got, want)
	}
	got = smokeTestFormatSegments((&Constrain{Renderable: "hello world"}).Render(console, options))
	if want := `{hello world|None},{\n|None}`; got != want {
		t.Errorf("segments(nil width) = %s, want %s", got, want)
	}
}

func TestLayoutConstrainMeasure(t *testing.T) {
	// Python oracle: test_width_of_none
	console := NewConsole(WithWidth(80))
	unbounded := &Constrain{Renderable: NewText("foo")}
	if got := unbounded.Measure(console, console.Options()); got != (Measurement{3, 3}) {
		t.Errorf("Measure(nil width) = %+v, want {3 3}", got)
	}

	cases := []struct {
		name      string
		constrain *Constrain
		maxWidth  int
		want      Measurement
	}{
		{"width 5", NewConstrain("hello world", 5), 80, Measurement{5, 5}},
		{"width 40 clamped", NewConstrain("hello world", 40), 20, Measurement{5, 11}},
		{"width nil", &Constrain{Renderable: "hello world"}, 20, Measurement{5, 11}},
		{"default width", NewConstrain("hello world"), 20, Measurement{5, 11}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			options := console.Options()
			options = options.UpdateWidth(item.maxWidth)
			if got := item.constrain.Measure(console, options); got != item.want {
				t.Errorf("Measure = %+v, want %+v", got, item.want)
			}
			if got := console.Measure(item.constrain, &options); got != item.want {
				t.Errorf("console.Measure = %+v, want %+v", got, item.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Padding
// ---------------------------------------------------------------------------

func TestLayoutPaddingUnpack(t *testing.T) {
	cases := []struct {
		name string
		pad  PaddingDimensions
		want [4]int // top, right, bottom, left
	}{
		{"int", 3, [4]int{3, 3, 3, 3}},
		{"one", [1]int{3}, [4]int{3, 3, 3, 3}},
		{"two", [2]int{3, 4}, [4]int{3, 4, 3, 4}},
		{"four", [4]int{3, 4, 5, 6}, [4]int{3, 4, 5, 6}},
		{"slice one", []int{3}, [4]int{3, 3, 3, 3}},
		{"slice two", []int{3, 4}, [4]int{3, 4, 3, 4}},
		{"slice four", []int{3, 4, 5, 6}, [4]int{3, 4, 5, 6}},
		{"nil", nil, [4]int{0, 0, 0, 0}},
		{"zero", 0, [4]int{0, 0, 0, 0}},
		{"negative", -1, [4]int{-1, -1, -1, -1}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			top, right, bottom, left := UnpackPadding(item.pad)
			got := [4]int{top, right, bottom, left}
			if got != item.want {
				t.Errorf("UnpackPadding(%#v) = %v, want %v", item.pad, got, item.want)
			}
		})
	}

	// Invalid lengths mirror the Python ValueError message.
	for _, item := range []struct {
		pad  PaddingDimensions
		want string
	}{
		{[3]int{1, 2, 3}, "1, 2 or 4 integers required for padding; 3 given"},
		{[]int{1, 2, 3}, "1, 2 or 4 integers required for padding; 3 given"},
		{[]int{}, "1, 2 or 4 integers required for padding; 0 given"},
		{[5]int{1, 2, 3, 4, 5}, "1, 2 or 4 integers required for padding; 5 given"},
	} {
		pad := item.pad
		recovered := layoutExpectPanic(t, "unpack", func() { UnpackPadding(pad) })
		if message := layoutErrorText(recovered); message != item.want {
			t.Errorf("UnpackPadding(%#v) panic = %q, want %q", pad, message, item.want)
		}
	}

	// Non integer values are rejected.
	layoutExpectPanic(t, "string padding", func() { UnpackPadding("abc") })
	layoutExpectPanic(t, "float padding", func() { UnpackPadding(1.5) })
	layoutExpectPanic(t, "float slice", func() { UnpackPadding([]float64{1, 2}) })
}

func TestLayoutPaddingConstruction(t *testing.T) {
	padding := NewPadding("foo", [2]int{1, 2})
	if padding.Renderable != "foo" {
		t.Errorf("Renderable = %#v, want foo", padding.Renderable)
	}
	if padding.Top != 1 || padding.Right != 2 || padding.Bottom != 1 || padding.Left != 2 {
		t.Errorf("padding = (%d,%d,%d,%d), want (1,2,1,2)", padding.Top, padding.Right, padding.Bottom, padding.Left)
	}
	if padding.Style != "none" {
		t.Errorf("Style = %#v, want none", padding.Style)
	}
	if !padding.Expand {
		t.Error("Expand = false, want true")
	}
	if got := padding.Repr(); got != "Padding('foo', (1,2,1,2))" {
		t.Errorf("Repr = %q", got)
	}

	options := NewPadding("foo", 1, WithPaddingStyle("on blue"), WithPaddingExpand(false))
	if options.Style != "on blue" || options.Expand {
		t.Errorf("options = %+v", options)
	}
	if got := NewPadding("foo", 1, nil); got.Top != 1 {
		t.Errorf("NewPadding with nil option = %+v", got)
	}

	// Padding.indent
	indent := NewPaddingIndent("test", 4)
	if indent.Top != 0 || indent.Right != 0 || indent.Bottom != 0 || indent.Left != 4 {
		t.Errorf("indent = (%d,%d,%d,%d), want (0,0,0,4)", indent.Top, indent.Right, indent.Bottom, indent.Left)
	}
	if indent.Expand {
		t.Error("indent Expand = true, want false")
	}
	if indent.Style != "none" {
		t.Errorf("indent Style = %#v, want none", indent.Style)
	}
	if indent.Renderable != "test" {
		t.Errorf("indent Renderable = %#v", indent.Renderable)
	}
}

func TestLayoutPaddingRender(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		opts  []PrintOption
		want  string
	}{
		{
			name:  "expand false",
			build: func() RenderableType { return NewPadding("foo", 1, WithPaddingExpand(false)) },
			width: 100,
			want:  "     \n foo \n     \n",
		},
		{
			name:  "expand true",
			build: func() RenderableType { return NewPadding("foo", 1) },
			width: 10,
			want:  "          \n foo      \n          \n",
		},
		{
			name:  "tuple",
			build: func() RenderableType { return NewPadding("foo", [4]int{1, 2, 0, 3}) },
			width: 10,
			want:  "          \n   foo    \n",
		},
		{
			name:  "multiline",
			build: func() RenderableType { return NewPadding("foo\nbar", [4]int{1, 2, 1, 1}) },
			width: 10,
			want:  "          \n foo      \n bar      \n          \n",
		},
		{
			name:  "long text wraps",
			build: func() RenderableType { return NewPadding("hello world this is long", 1) },
			width: 10,
			want:  "          \n hello    \n world    \n this is  \n long     \n          \n",
		},
		{
			name:  "top only",
			build: func() RenderableType { return NewPadding("foo", [4]int{1, 0, 0, 0}) },
			width: 6,
			want:  "      \nfoo   \n",
		},
		{
			name:  "bottom only",
			build: func() RenderableType { return NewPadding("foo", [4]int{0, 0, 1, 0}) },
			width: 6,
			want:  "foo   \n      \n",
		},
		{
			name:  "left only",
			build: func() RenderableType { return NewPadding("foo", [4]int{0, 0, 0, 1}) },
			width: 6,
			want:  " foo  \n",
		},
		{
			name:  "right only",
			build: func() RenderableType { return NewPadding("foo", [4]int{0, 1, 0, 0}) },
			width: 6,
			want:  "foo   \n",
		},
		{
			name:  "zero padding",
			build: func() RenderableType { return NewPadding("foo", 0) },
			width: 6,
			want:  "foo   \n",
		},
		{
			name:  "expand false wide",
			build: func() RenderableType { return NewPadding("hello world foo", 1, WithPaddingExpand(false)) },
			width: 6,
			want:  "      \n hell \n o    \n worl \n d    \n foo  \n      \n",
		},
		{
			name:  "expand false exact",
			build: func() RenderableType { return NewPadding("hello", 1, WithPaddingExpand(false)) },
			width: 10,
			want:  "       \n hello \n       \n",
		},
		{
			name:  "wrapped with vertical padding",
			build: func() RenderableType { return NewPadding("foo", 2) },
			width: 6,
			want:  "      \n      \n  fo  \n  o   \n      \n      \n",
		},
		{
			name:  "nested",
			build: func() RenderableType { return NewPadding(NewPadding("foo", 1), [2]int{1, 0}) },
			width: 10,
			want:  "          \n          \n foo      \n          \n          \n",
		},
		{
			name:  "print height 5",
			build: func() RenderableType { return NewPadding("foo", [4]int{1, 0, 0, 0}) },
			width: 10,
			opts:  []PrintOption{WithPrintHeight(5)},
			want:  "          \nfoo       \n          \n          \n          \n",
		},
		{
			name:  "print height 5 with vertical padding",
			build: func() RenderableType { return NewPadding("foo", 1) },
			width: 10,
			opts:  []PrintOption{WithPrintHeight(5)},
			want:  "          \n foo      \n          \n          \n          \n",
		},
		{
			name:  "print height 3 with vertical padding",
			build: func() RenderableType { return NewPadding("foo", [2]int{1, 1}) },
			width: 8,
			opts:  []PrintOption{WithPrintHeight(3)},
			want:  "        \n foo    \n        \n",
		},
		{
			name:  "print height 1 with vertical padding",
			build: func() RenderableType { return NewPadding("foo", [2]int{1, 1}) },
			width: 8,
			opts:  []PrintOption{WithPrintHeight(1)},
			want:  "        \n        \n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := layoutPrint(item.width, []any{item.build()}, item.opts...); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPaddingStyle(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		want  string
	}{
		{
			name:  "style on blue",
			build: func() RenderableType { return NewPadding("foo", [2]int{1, 1}, WithPaddingStyle("on blue")) },
			width: 10,
			want: "\x1b[44m          \x1b[0m\n" +
				"\x1b[44m \x1b[0m\x1b[44mfoo\x1b[0m\x1b[44m     \x1b[0m\x1b[44m \x1b[0m\n" +
				"\x1b[44m          \x1b[0m\n",
		},
		{
			name: "style red Style value",
			build: func() RenderableType {
				style, err := ParseStyle("red")
				if err != nil {
					t.Fatal(err)
				}
				return NewPadding("foo", [2]int{1, 1}, WithPaddingStyle(style))
			},
			width: 10,
			want: "\x1b[31m          \x1b[0m\n" +
				"\x1b[31m \x1b[0m\x1b[31mfoo\x1b[0m\x1b[31m     \x1b[0m\x1b[31m \x1b[0m\n" +
				"\x1b[31m          \x1b[0m\n",
		},
		{
			name: "style expand false",
			build: func() RenderableType {
				return NewPadding("foo", 1, WithPaddingStyle("on blue"), WithPaddingExpand(false))
			},
			width: 20,
			want: "\x1b[44m     \x1b[0m\n" +
				"\x1b[44m \x1b[0m\x1b[44mfoo\x1b[0m\x1b[44m \x1b[0m\n" +
				"\x1b[44m     \x1b[0m\n",
		},
		{
			name:  "text content",
			build: func() RenderableType { return NewPadding(NewText("foo", WithTextStyle("bold")), [2]int{0, 1}) },
			width: 8,
			want:  " \x1b[1mfoo\x1b[0m    \n",
		},
		{
			name:  "markup content",
			build: func() RenderableType { return NewPadding("[bold]foo[/bold]", 1) },
			width: 8,
			want:  "        \n \x1b[1mfoo\x1b[0m    \n        \n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := smokeTestPrint(item.width, []any{item.build()}); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPaddingSegments(t *testing.T) {
	// Python oracle (test_padding.py::test_rich_console):
	// Padding("test renderable", style=Style(color="red")) with a 20 wide
	// options yields Segment("test renderable", style=red),
	// Segment("     ", style=red), Segment("\n", style=None).
	console, _ := smokeTestConsole(80)
	style, err := ParseStyle("red")
	if err != nil {
		t.Fatal(err)
	}
	options := ConsoleOptions{
		Size:          Size{Width: 80, Height: 25},
		MaxHeight:     25,
		LegacyWindows: false,
		MinWidth:      10,
		MaxWidth:      20,
		IsTerminal:    false,
		Encoding:      "utf-8",
	}
	padding := NewPadding("test renderable", 0, WithPaddingStyle(style))
	segments := padding.Render(console, options)
	got := smokeTestFormatSegments(segments)
	want := `{test renderable|red},{     |red},{\n|None}`
	if got != want {
		t.Errorf("segments = %s, want %s", got, want)
	}
	if len(segments) != 3 {
		t.Fatalf("len(segments) = %d, want 3", len(segments))
	}
	if segments[2].Style != nil {
		t.Errorf("newline segment style = %v, want nil", segments[2].Style)
	}
}

func TestLayoutPaddingMeasure(t *testing.T) {
	console := NewConsole(WithWidth(50))
	cases := []struct {
		name  string
		build func() RenderableType
		width int // options max width; 0 means console default
		want  Measurement
	}{
		{"padding 1", func() RenderableType { return NewPadding("foo", 1) }, 0, Measurement{5, 5}},
		{"padding 0,2", func() RenderableType { return NewPadding("foo bar", [2]int{0, 2}) }, 0, Measurement{7, 11}},
		{"padding 0,2 expand false", func() RenderableType { return NewPadding("foo bar", [2]int{0, 2}, WithPaddingExpand(false)) }, 0, Measurement{7, 11}},
		{"padding 0,1", func() RenderableType { return NewPadding("hello world", [2]int{0, 1}) }, 0, Measurement{7, 13}},
		{"narrow max width 3", func() RenderableType { return NewPadding("foo", [2]int{0, 2}) }, 3, Measurement{3, 3}},
		{"narrow max width 4", func() RenderableType { return NewPadding("foo", [2]int{0, 2}) }, 4, Measurement{4, 4}},
		{"max width equal to extra", func() RenderableType { return NewPadding("foo", [2]int{0, 2}) }, 4, Measurement{4, 4}},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			options := console.Options()
			if item.width > 0 {
				options = options.UpdateWidth(item.width)
			}
			got := item.build().(Measurable).Measure(console, options)
			if got != item.want {
				t.Errorf("Measure = %+v, want %+v", got, item.want)
			}
		})
	}

	// Padding wider than the maximum width: max_width - extra_width < 1.
	options := console.Options().UpdateWidth(2)
	if got := NewPadding("foo", 1).Measure(console, options); got != (Measurement{2, 2}) {
		t.Errorf("Measure(max width 2) = %+v, want {2 2}", got)
	}
	options = console.Options().UpdateWidth(0)
	if got := NewPadding("foo", 0).Measure(console, options); got != (Measurement{0, 0}) {
		t.Errorf("Measure(max width 0) = %+v, want {0 0}", got)
	}
}

// ---------------------------------------------------------------------------
// Rule
// ---------------------------------------------------------------------------

func TestLayoutRuleConstruction(t *testing.T) {
	rule := NewRule("foo")
	if rule.Title != "foo" {
		t.Errorf("Title = %#v, want foo", rule.Title)
	}
	if rule.Characters != "─" {
		t.Errorf("Characters = %q, want ─", rule.Characters)
	}
	if rule.Style != "rule.line" {
		t.Errorf("Style = %#v, want rule.line", rule.Style)
	}
	if rule.End != "\n" {
		t.Errorf("End = %q, want newline", rule.End)
	}
	if rule.Align != AlignCenter {
		t.Errorf("Align = %q, want center", rule.Align)
	}

	custom := NewRule(NewText("t"),
		WithRuleCharacters("+*"),
		WithRuleStyle("bold"),
		WithRuleEnd("!"),
		WithRuleAlign(AlignLeft),
	)
	if custom.Characters != "+*" || custom.Style != "bold" || custom.End != "!" || custom.Align != AlignLeft {
		t.Errorf("custom = %+v", custom)
	}
	if _, ok := custom.Title.(*Text); !ok {
		t.Errorf("Title = %#v, want *Text", custom.Title)
	}

	// nil options are ignored.
	if got := NewRule("foo", nil); got.Characters != "─" {
		t.Errorf("NewRule with nil option = %+v", got)
	}

	// A nil or empty title is falsy, as in Python.
	for _, title := range []RenderableType{nil, "", NewText("")} {
		got := NewRule(title)
		if consoleTruthy(got.Title) {
			t.Errorf("title %#v should be falsy", title)
		}
	}

	if got := NewRule("foo").Repr(); got != "Rule('foo', '─')" {
		t.Errorf("Repr = %q, want Rule('foo', '─')", got)
	}
	if got := NewRule("").Repr(); got != "Rule('', '─')" {
		t.Errorf("Repr(empty) = %q, want Rule('', '─')", got)
	}
	if got := NewRule(NewText("foo")).Repr(); got != "Rule(<text 'foo' [] ''>, '─')" {
		t.Errorf("Repr(Text) = %q", got)
	}
}

func TestLayoutRuleValidation(t *testing.T) {
	// Python: Rule(characters="") raises ValueError.
	for _, characters := range []string{"", "\u200b"} {
		characters := characters
		recovered := layoutExpectPanic(t, "characters "+characters, func() {
			NewRule("foo", WithRuleCharacters(characters))
		})
		want := "'characters' argument must have a cell width of at least 1"
		if message := layoutErrorText(recovered); message != want {
			t.Errorf("characters %q panic = %q, want %q", characters, message, want)
		}
	}

	// Python: console.rule("foo", align="foo") raises ValueError.
	for _, align := range []AlignMethod{"foo", "", "center ", "LEFT"} {
		align := align
		recovered := layoutExpectPanic(t, "align "+string(align), func() {
			NewRule("foo", WithRuleAlign(align))
		})
		want := `invalid value for align, expected "left", "center", "right" (not ` + colorPyRepr(string(align)) + `)`
		if message := layoutErrorText(recovered); message != want {
			t.Errorf("align %q panic = %q, want %q", align, message, want)
		}
	}
}

func TestLayoutRuleRender(t *testing.T) {
	// Python oracle: test_rule.py::test_rule
	console, buffer := smokeTestConsole(16)
	console.Print(NewRule(""))
	console.Print(NewRule("foo"))
	console.Print(NewRule(NewText("foo", WithTextStyle("bold"))))
	console.Print(NewRule("foobarbazeggfoobarbazegg"))
	want := "\x1b[92m────────────────\x1b[0m\n" +
		"\x1b[92m───── \x1b[0mfoo\x1b[92m ──────\x1b[0m\n" +
		"\x1b[92m───── \x1b[0m\x1b[1mfoo\x1b[0m\x1b[92m ──────\x1b[0m\n" +
		"\x1b[92m─ \x1b[0mfoobarbazeg…\x1b[92m ─\x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Errorf("test_rule output = %q, want %q", got, want)
	}

	cases := []struct {
		name  string
		build func() RenderableType
		width int
		want  string
	}{
		{
			name:  "cjk title",
			build: func() RenderableType { return NewRule("欢迎！") },
			width: 16,
			want:  "──── 欢迎！ ────\n",
		},
		{
			name:  "characters empty title",
			build: func() RenderableType { return NewRule("", WithRuleCharacters("+*")) },
			width: 16,
			want:  "+*+*+*+*+*+*+*+*\n",
		},
		{
			name:  "characters with title",
			build: func() RenderableType { return NewRule("foo", WithRuleCharacters("+*")) },
			width: 16,
			want:  "+*+*+ foo +*+*+*\n",
		},
		{
			name:  "characters dots",
			build: func() RenderableType { return NewRule("", WithRuleCharacters(".,")) },
			width: 16,
			want:  ".,.,.,.,.,.,.,.,\n",
		},
		{
			name:  "title align left",
			build: func() RenderableType { return NewRule("foo", WithRuleAlign(AlignLeft)) },
			width: 10,
			want:  "foo ──────\n",
		},
		{
			name:  "title align right",
			build: func() RenderableType { return NewRule("foo", WithRuleAlign(AlignRight)) },
			width: 10,
			want:  "────── foo\n",
		},
		{
			name:  "title align center",
			build: func() RenderableType { return NewRule("foo", WithRuleAlign(AlignCenter)) },
			width: 10,
			want:  "── foo ───\n",
		},
		{
			name:  "long title left",
			build: func() RenderableType { return NewRule("abcdefghij", WithRuleAlign(AlignLeft)) },
			width: 8,
			want:  "abcde… ─\n",
		},
		{
			name:  "long title right",
			build: func() RenderableType { return NewRule("abcdefghij", WithRuleAlign(AlignRight)) },
			width: 8,
			want:  "─ abcde…\n",
		},
		{
			name:  "long title center",
			build: func() RenderableType { return NewRule("abcdefghij", WithRuleAlign(AlignCenter)) },
			width: 8,
			want:  "─ abc… ─\n",
		},
		{
			name:  "width 1",
			build: func() RenderableType { return NewRule("foo") },
			width: 1,
			want:  "─\n",
		},
		{
			name:  "width 2",
			build: func() RenderableType { return NewRule("foo") },
			width: 2,
			want:  "──\n",
		},
		{
			name:  "width 3",
			build: func() RenderableType { return NewRule("foo") },
			width: 3,
			want:  "───\n",
		},
		{
			name:  "width 4",
			build: func() RenderableType { return NewRule("foo") },
			width: 4,
			want:  "────\n",
		},
		{
			name:  "width 5",
			build: func() RenderableType { return NewRule("foo") },
			width: 5,
			want:  "─ … ─\n",
		},
		{
			name:  "width 6",
			build: func() RenderableType { return NewRule("foo") },
			width: 6,
			want:  "─ f… ─\n",
		},
		{
			name:  "width 7",
			build: func() RenderableType { return NewRule("foo") },
			width: 7,
			want:  "─ foo ─\n",
		},
		{
			name:  "width 8",
			build: func() RenderableType { return NewRule("foo") },
			width: 8,
			want:  "─ foo ──\n",
		},
		{
			name:  "width 3 center",
			build: func() RenderableType { return NewRule("Hello!", WithRuleAlign(AlignCenter)) },
			width: 3,
			want:  "───\n",
		},
		{
			name:  "width 3 left",
			build: func() RenderableType { return NewRule("Hello!", WithRuleAlign(AlignLeft)) },
			width: 3,
			want:  "… ─\n",
		},
		{
			name:  "width 3 right",
			build: func() RenderableType { return NewRule("Hello!", WithRuleAlign(AlignRight)) },
			width: 3,
			want:  "─ …\n",
		},
		{
			name:  "width 4 center",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignCenter)) },
			width: 4,
			want:  "────\n",
		},
		{
			name:  "width 2 left",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignLeft)) },
			width: 2,
			want:  "──\n",
		},
		{
			name:  "width 2 right",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignRight)) },
			width: 2,
			want:  "──\n",
		},
		{
			name:  "width 5 center",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignCenter)) },
			width: 5,
			want:  "─ … ─\n",
		},
		{
			name:  "width 5 left",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignLeft)) },
			width: 5,
			want:  "AB… ─\n",
		},
		{
			name:  "width 5 right",
			build: func() RenderableType { return NewRule("ABCD", WithRuleAlign(AlignRight)) },
			width: 5,
			want:  "─ AB…\n",
		},
		{
			name:  "title newline",
			build: func() RenderableType { return NewRule("foo\nbar") },
			width: 16,
			want:  "\x1b[92m─── \x1b[0mfoo bar\x1b[92m ────\x1b[0m\n",
		},
		{
			name:  "title tab",
			build: func() RenderableType { return NewRule("a\tb") },
			width: 16,
			want:  "\x1b[92m── \x1b[0ma       b\x1b[92m ───\x1b[0m\n",
		},
		{
			name:  "title emoji",
			build: func() RenderableType { return NewRule(":smile:") },
			width: 20,
			want:  "──────── 😄 ────────\n",
		},
		{
			name:  "title markup",
			build: func() RenderableType { return NewRule("[bold]hi[/bold]") },
			width: 16,
			want:  "\x1b[92m────── \x1b[0m\x1b[1mhi\x1b[0m\x1b[92m ──────\x1b[0m\n",
		},
		{
			name:  "title text style",
			build: func() RenderableType { return NewRule(NewText("title", WithTextStyle("red"))) },
			width: 16,
			want:  "\x1b[92m──── \x1b[0m\x1b[31mtitle\x1b[0m\x1b[92m ─────\x1b[0m\n",
		},
		{
			name:  "end exclamation",
			build: func() RenderableType { return NewRule("foo", WithRuleEnd("!")) },
			width: 16,
			want:  "\x1b[92m───── \x1b[0mfoo\x1b[92m ──────\x1b[0m!",
		},
		{
			name:  "end empty",
			build: func() RenderableType { return NewRule("foo", WithRuleEnd("")) },
			width: 16,
			want:  "\x1b[92m───── \x1b[0mfoo\x1b[92m ──────\x1b[0m",
		},
		{
			name:  "style none",
			build: func() RenderableType { return NewRule("foo", WithRuleStyle("none")) },
			width: 16,
			want:  "───── foo ──────\n",
		},
		{
			name:  "style custom",
			build: func() RenderableType { return NewRule("foo", WithRuleStyle("bold red")) },
			width: 16,
			want:  "\x1b[1;31m───── \x1b[0mfoo\x1b[1;31m ──────\x1b[0m\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			var got string
			switch {
			case item.name == "end exclamation":
				// The rule is exactly the console width, so the "!" end is
				// cropped by print unless cropping is disabled.
				got = layoutPrint(item.width, []any{item.build()}, WithPrintCrop(false))
			case strings.Contains(item.want, "\x1b["):
				got = smokeTestPrint(item.width, []any{item.build()})
			default:
				got = layoutPlainPrint(item.width, []any{item.build()})
			}
			if got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutRuleEndCroppedByPrint(t *testing.T) {
	// Python oracle: console.print(Rule("foo", end="!")) at width 16 crops
	// the end character because the rule fills the width.
	if got := smokeTestPrint(16, []any{NewRule("foo", WithRuleEnd("!"))}); got != "\x1b[92m───── \x1b[0mfoo\x1b[92m ──────\x1b[0m" {
		t.Errorf("cropped got %q", got)
	}
}

func TestLayoutRuleAlign(t *testing.T) {
	// Python oracle: test_rule.py::test_rule_align (no colors).
	console, buffer := layoutPlainConsole(16)
	console.Print(NewRule("foo"))
	console.Print(NewRule("foo", WithRuleAlign(AlignLeft)))
	console.Print(NewRule("foo", WithRuleAlign(AlignCenter)))
	console.Print(NewRule("foo", WithRuleAlign(AlignRight)))
	console.Print(NewRule(""))
	want := "───── foo ──────\n" +
		"foo ────────────\n" +
		"───── foo ──────\n" +
		"──────────── foo\n" +
		"────────────────\n"
	if got := buffer.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLayoutRuleASCIISubstitution(t *testing.T) {
	// Python oracle: with encoding="ascii", the title path substitutes "-"
	// for non-ASCII characters, while the no-title path uses self.characters.
	console, _ := layoutPlainConsole(16)
	options := ConsoleOptions{
		Size:       Size{Width: 16, Height: 25},
		MaxHeight:  25,
		MinWidth:   16,
		MaxWidth:   16,
		IsTerminal: true,
		Encoding:   "ascii",
	}
	cases := []struct {
		name string
		rule *Rule
		want string
	}{
		{
			name: "no title",
			rule: NewRule(""),
			want: `{────────────────|bright_green},{\n|None}`,
		},
		{
			name: "title",
			rule: NewRule("foo"),
			want: `{----- |bright_green},{foo|none},{ ------|bright_green},{\n|None}`,
		},
		{
			name: "title left",
			rule: NewRule("foo", WithRuleAlign(AlignLeft)),
			want: `{foo|none},{ |none},{------------|bright_green},{\n|None}`,
		},
		{
			name: "ascii characters",
			rule: NewRule("foo", WithRuleCharacters("+*")),
			want: `{+*+*+ |bright_green},{foo|none},{ +*+*+*|bright_green},{\n|None}`,
		},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got := smokeTestFormatSegments(item.rule.Render(console, options))
			if got != item.want {
				t.Errorf("segments = %s, want %s", got, item.want)
			}
		})
	}

	// UTF-8 encoding keeps the unicode characters.
	utf8Options := options
	utf8Options.Encoding = "utf-8"
	got := smokeTestFormatSegments(NewRule("").Render(console, utf8Options))
	if want := `{────────────────|bright_green},{\n|None}`; got != want {
		t.Errorf("utf8 segments = %s, want %s", got, want)
	}
}

func TestLayoutRuleMeasure(t *testing.T) {
	console, _ := smokeTestConsole(80)
	if got := NewRule("foo").Measure(console, console.Options()); got != (Measurement{1, 1}) {
		t.Errorf("Measure = %+v, want {1 1}", got)
	}
	if got := NewRule("").Measure(console, console.Options()); got != (Measurement{1, 1}) {
		t.Errorf("Measure(no title) = %+v, want {1 1}", got)
	}
	if got := console.Measure(NewRule("foo"), nil); got != (Measurement{1, 1}) {
		t.Errorf("console.Measure = %+v, want {1 1}", got)
	}
}

// ---------------------------------------------------------------------------
// Panel
// ---------------------------------------------------------------------------

func TestLayoutPanelConstruction(t *testing.T) {
	panel := NewPanel("hi")
	if panel.Renderable != "hi" {
		t.Errorf("Renderable = %#v, want hi", panel.Renderable)
	}
	if panel.Box != ROUNDED {
		t.Errorf("Box = %+v, want ROUNDED", panel.Box)
	}
	if panel.Title != nil {
		t.Errorf("Title = %#v, want nil", panel.Title)
	}
	if panel.TitleAlign != AlignCenter {
		t.Errorf("TitleAlign = %q, want center", panel.TitleAlign)
	}
	if panel.Subtitle != nil {
		t.Errorf("Subtitle = %#v, want nil", panel.Subtitle)
	}
	if panel.SubtitleAlign != AlignCenter {
		t.Errorf("SubtitleAlign = %q, want center", panel.SubtitleAlign)
	}
	if panel.SafeBox != nil {
		t.Errorf("SafeBox = %v, want nil", panel.SafeBox)
	}
	if !panel.Expand {
		t.Error("Expand = false, want true")
	}
	if panel.Style != "none" {
		t.Errorf("Style = %#v, want none", panel.Style)
	}
	if panel.BorderStyle != "none" {
		t.Errorf("BorderStyle = %#v, want none", panel.BorderStyle)
	}
	if panel.Width != nil || panel.Height != nil {
		t.Errorf("Width/Height = %v/%v, want nil/nil", panel.Width, panel.Height)
	}
	if top, right, bottom, left := UnpackPadding(panel.Padding); top != 0 || right != 1 || bottom != 0 || left != 1 {
		t.Errorf("Padding = (%d,%d,%d,%d), want (0,1,0,1)", top, right, bottom, left)
	}
	if panel.Highlight {
		t.Error("Highlight = true, want false")
	}

	custom := NewPanel("hi",
		WithPanelBox(DOUBLE),
		WithPanelTitle("T"),
		WithPanelTitleAlign(AlignLeft),
		WithPanelSubtitle("S"),
		WithPanelSubtitleAlign(AlignRight),
		WithPanelSafeBox(false),
		WithPanelExpand(false),
		WithPanelStyle("on blue"),
		WithPanelBorderStyle("red"),
		WithPanelWidth(20),
		WithPanelHeight(5),
		WithPanelPadding(1),
		WithPanelHighlight(true),
	)
	if custom.Box != DOUBLE {
		t.Errorf("Box = %+v, want DOUBLE", custom.Box)
	}
	if custom.Title != "T" || custom.TitleAlign != AlignLeft {
		t.Errorf("Title = %#v / %q", custom.Title, custom.TitleAlign)
	}
	if custom.Subtitle != "S" || custom.SubtitleAlign != AlignRight {
		t.Errorf("Subtitle = %#v / %q", custom.Subtitle, custom.SubtitleAlign)
	}
	if custom.SafeBox == nil || *custom.SafeBox {
		t.Errorf("SafeBox = %v, want false", custom.SafeBox)
	}
	if custom.Expand {
		t.Error("Expand = true, want false")
	}
	if custom.Style != "on blue" || custom.BorderStyle != "red" {
		t.Errorf("Style/BorderStyle = %#v/%#v", custom.Style, custom.BorderStyle)
	}
	if custom.Width == nil || *custom.Width != 20 {
		t.Errorf("Width = %v, want 20", custom.Width)
	}
	if custom.Height == nil || *custom.Height != 5 {
		t.Errorf("Height = %v, want 5", custom.Height)
	}
	if top, right, bottom, left := UnpackPadding(custom.Padding); top != 1 || right != 1 || bottom != 1 || left != 1 {
		t.Errorf("Padding = (%d,%d,%d,%d), want all 1", top, right, bottom, left)
	}
	if !custom.Highlight {
		t.Error("Highlight = false, want true")
	}

	// Panel.fit sets expand=False.
	fit := NewPanelFit("hi", WithPanelTitle("T"))
	if fit.Expand {
		t.Error("NewPanelFit Expand = true, want false")
	}
	if fit.Title != "T" {
		t.Errorf("NewPanelFit Title = %#v, want T", fit.Title)
	}
	if forced := NewPanelFit("hi", WithPanelExpand(true)); forced.Expand {
		t.Error("NewPanelFit with WithPanelExpand(true) Expand = true, want false")
	}

	// nil options are ignored.
	if got := NewPanel("hi", nil); got.Box != ROUNDED {
		t.Errorf("NewPanel with nil option = %+v", got)
	}
}

func TestLayoutPanelRender(t *testing.T) {
	// Python oracle: test_panel.py::test_render_panel
	cases := []struct {
		name  string
		build func() RenderableType
		want  string
	}{
		{
			name:  "default",
			build: func() RenderableType { return NewPanel("Hello, World", WithPanelPadding(0)) },
			want:  "╭────────────────────────────────────────────────╮\n│Hello, World                                    │\n╰────────────────────────────────────────────────╯\n",
		},
		{
			name:  "expand false",
			build: func() RenderableType { return NewPanel("Hello, World", WithPanelExpand(false), WithPanelPadding(0)) },
			want:  "╭────────────╮\n│Hello, World│\n╰────────────╯\n",
		},
		{
			name:  "fit",
			build: func() RenderableType { return NewPanelFit("Hello, World", WithPanelPadding(0)) },
			want:  "╭────────────╮\n│Hello, World│\n╰────────────╯\n",
		},
		{
			name:  "fixed width",
			build: func() RenderableType { return NewPanel("Hello, World", WithPanelWidth(8), WithPanelPadding(0)) },
			want:  "╭──────╮\n│Hello,│\n│World │\n╰──────╯\n",
		},
		{
			name: "nested",
			build: func() RenderableType {
				return NewPanel(NewPanel("Hello, World", WithPanelPadding(0)), WithPanelPadding(0))
			},
			want: "╭────────────────────────────────────────────────╮\n" +
				"│╭──────────────────────────────────────────────╮│\n" +
				"││Hello, World                                  ││\n" +
				"│╰──────────────────────────────────────────────╯│\n" +
				"╰────────────────────────────────────────────────╯\n",
		},
		{
			name:  "title",
			build: func() RenderableType { return NewPanel("Hello, World", WithPanelTitle("FOO"), WithPanelPadding(0)) },
			want:  "╭───────────────────── FOO ──────────────────────╮\n│Hello, World                                    │\n╰────────────────────────────────────────────────╯\n",
		},
		{
			name:  "subtitle",
			build: func() RenderableType { return NewPanel("Hello, World", WithPanelSubtitle("FOO"), WithPanelPadding(0)) },
			want:  "╭────────────────────────────────────────────────╮\n│Hello, World                                    │\n╰───────────────────── FOO ──────────────────────╯\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := smokeTestPrint(50, []any{item.build()}); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPanelMeasure(t *testing.T) {
	console, _ := smokeTestConsole(50)
	cases := []struct {
		name  string
		build func() RenderableType
		width int // 0 means console default
		want  Measurement
	}{
		{"expand false", func() RenderableType { return NewPanel("Hello, World", WithPanelExpand(false)) }, 0, Measurement{16, 16}},
		{"fixed width", func() RenderableType { return NewPanel("Hello World", WithPanelWidth(20)) }, 0, Measurement{20, 20}},
		{"default", func() RenderableType { return NewPanel("Hello, World") }, 0, Measurement{16, 16}},
		{"title", func() RenderableType { return NewPanel("Hello, World", WithPanelTitle("FOO")) }, 0, Measurement{16, 16}},
		{"long title", func() RenderableType { return NewPanel("Hi", WithPanelTitle("A very long title indeed")) }, 0, Measurement{30, 30}},
		{"narrow options", func() RenderableType { return NewPanel("Hello, World") }, 5, Measurement{5, 5}},
		{"padding", func() RenderableType { return NewPanel("Hello, World", WithPanelPadding([4]int{1, 2, 3, 4})) }, 0, Measurement{20, 20}},
		{"fit title", func() RenderableType { return NewPanelFit("hi", WithPanelTitle("A very long title")) }, 0, Measurement{23, 23}},
		{"width beats title", func() RenderableType { return NewPanel("hi", WithPanelTitle("A very long title"), WithPanelWidth(10)) }, 0, Measurement{10, 10}},
		{"padding zero", func() RenderableType { return NewPanel("hi", WithPanelPadding(0)) }, 0, Measurement{4, 4}},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			options := console.Options()
			if item.width > 0 {
				options = options.UpdateWidth(item.width)
			}
			got := item.build().(Measurable).Measure(console, options)
			if got != item.want {
				t.Errorf("Measure = %+v, want %+v", got, item.want)
			}
		})
	}
}

func TestLayoutPanelRenderLines(t *testing.T) {
	// Python oracle: test_panel.py::test_render_size
	console, _ := smokeTestConsole(63, WithHeight(46))
	options := console.Options().UpdateDimensions(80, 4)
	lines := console.RenderLines(NewPanel("foo", WithPanelTitle("Hello")), &options)
	titleText := strings.Repeat("─", 34) + " Hello " + strings.Repeat("─", 35)
	wantLines := []string{
		"{╭─|none},{" + titleText + "|None},{─╮|none}",
		"{│|none},{ |none},{foo|None},{" + strings.Repeat(" ", 73) + "|None},{ |none},{│|none}",
		"{│|none},{ |none},{" + strings.Repeat(" ", 76) + "|None},{ |none},{│|none}",
		"{╰" + strings.Repeat("─", 78) + "╯|none}",
	}
	if got := smokeTestFormatSegmentLines(lines); got != strings.Join(wantLines, ";") {
		t.Errorf("lines = %s\nwant   %s", got, strings.Join(wantLines, ";"))
	}
	if len(lines) != 4 {
		t.Fatalf("len(lines) = %d, want 4", len(lines))
	}
}

func TestLayoutPanelTitleStyles(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		want  string
	}{
		{
			name: "title and subtitle text styles",
			build: func() RenderableType {
				return NewPanel("Hello, World",
					WithPanelTitle(NewText("title", WithTextStyle("red"))),
					WithPanelSubtitle(NewText("subtitle", WithTextStyle("magenta bold"))),
				)
			},
			want: "╭────────────────────\x1b[31m title \x1b[0m─────────────────────╮\n" +
				"│ Hello, World                                   │\n" +
				"╰───────────────────\x1b[1;35m subtitle \x1b[0m───────────────────╯\n",
		},
		{
			name: "title text with border color",
			build: func() RenderableType {
				return NewPanel("Hello, World",
					WithPanelBorderStyle("blue"),
					WithPanelTitle(NewText("title", WithTextStyle("red"))),
					WithPanelSubtitle(NewText("subtitle", WithTextStyle("magenta bold"))),
				)
			},
			want: "\x1b[34m╭─\x1b[0m\x1b[34m───────────────────\x1b[0m\x1b[31m title \x1b[0m\x1b[34m────────────────────\x1b[0m\x1b[34m─╮\x1b[0m\n" +
				"\x1b[34m│\x1b[0m Hello, World                                   \x1b[34m│\x1b[0m\n" +
				"\x1b[34m╰─\x1b[0m\x1b[34m──────────────────\x1b[0m\x1b[1;35m subtitle \x1b[0m\x1b[34m──────────────────\x1b[0m\x1b[34m─╯\x1b[0m\n",
		},
		{
			name: "title text with panel background",
			build: func() RenderableType {
				return NewPanel("Hello, World",
					WithPanelStyle("on blue"),
					WithPanelTitle(NewText("title", WithTextStyle("red"))),
					WithPanelSubtitle(NewText("subtitle", WithTextStyle("magenta bold"))),
				)
			},
			want: "\x1b[44m╭─\x1b[0m\x1b[44m───────────────────\x1b[0m\x1b[31;44m title \x1b[0m\x1b[44m────────────────────\x1b[0m\x1b[44m─╮\x1b[0m\n" +
				"\x1b[44m│\x1b[0m\x1b[44m \x1b[0m\x1b[44mHello, World\x1b[0m\x1b[44m                                  \x1b[0m\x1b[44m \x1b[0m\x1b[44m│\x1b[0m\n" +
				"\x1b[44m╰─\x1b[0m\x1b[44m──────────────────\x1b[0m\x1b[1;35;44m subtitle \x1b[0m\x1b[44m──────────────────\x1b[0m\x1b[44m─╯\x1b[0m\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := smokeTestPrint(50, []any{item.build()}); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPanelOptions(t *testing.T) {
	// Cases rendered on a plain console (no colors).
	plainCases := []struct {
		name  string
		build func() RenderableType
		width int
		want  string
	}{
		{
			name: "title align left",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("T"), WithPanelTitleAlign(AlignLeft), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ T ──────────────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "title align right",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("T"), WithPanelTitleAlign(AlignRight), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭────────────── T ─╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "title align center",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("T"), WithPanelTitleAlign(AlignCenter), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─────── T ────────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "subtitle align left",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelSubtitle("S"), WithPanelSubtitleAlign(AlignLeft), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭──────────────────╮\n│hi                │\n╰─ S ──────────────╯\n",
		},
		{
			name: "subtitle align right",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelSubtitle("S"), WithPanelSubtitleAlign(AlignRight), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭──────────────────╮\n│hi                │\n╰────────────── S ─╯\n",
		},
		{
			name: "long title",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("A very long title that overflows"), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ A very long tit─╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "long title left",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("A very long title that overflows"), WithPanelTitleAlign(AlignLeft), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ A very long tit─╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "long title right",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("A very long title that overflows"), WithPanelTitleAlign(AlignRight), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ A very long tit─╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name:  "title newline tab",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("a\nb\tc"), WithPanelPadding(0)) },
			width: 20,
			want:  "╭─── a b     c ────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name:  "width 4",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width: 4,
			want:  "╭──╮\n│hi│\n╰──╯\n",
		},
		{
			name:  "width 3",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width: 3,
			want:  "╭─╮\n│h│\n│i│\n╰─╯\n",
		},
		{
			name:  "width 2",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width: 2,
			want:  "╭╮\n╰╯\n",
		},
		{
			name:  "width 1",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width: 1,
			want:  "╭\n╰\n",
		},
		{
			name:  "width 5",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width: 5,
			want:  "╭─ ─╮\n│hi │\n╰───╯\n",
		},
		{
			name: "fixed width 8 long title",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("Long title"), WithPanelWidth(8), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ Long title ─╮\n│hi            │\n╰──────────────╯\n",
		},
		{
			name: "fixed width 10 long title",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("Long title"), WithPanelWidth(10), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─ Long title ─╮\n│hi            │\n╰──────────────╯\n",
		},
		{
			name: "expand false long content",
			build: func() RenderableType {
				return NewPanel("hello world foo bar", WithPanelExpand(false), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭──────────────────╮\n│hello world foo   │\n│bar               │\n╰──────────────────╯\n",
		},
		{
			name:  "box double",
			build: func() RenderableType { return NewPanel("hi", WithPanelBox(DOUBLE), WithPanelPadding(0)) },
			width: 10,
			want:  "╔════════╗\n║hi      ║\n╚════════╝\n",
		},
		{
			name:  "box square",
			build: func() RenderableType { return NewPanel("hi", WithPanelBox(SQUARE), WithPanelPadding(0)) },
			width: 10,
			want:  "┌────────┐\n│hi      │\n└────────┘\n",
		},
		{
			name:  "box ascii",
			build: func() RenderableType { return NewPanel("hi", WithPanelBox(ASCII), WithPanelPadding(0)) },
			width: 10,
			want:  "+--------+\n|hi      |\n+--------+\n",
		},
		{
			name:  "box minimal",
			build: func() RenderableType { return NewPanel("hi", WithPanelBox(MINIMAL), WithPanelPadding(0)) },
			width: 10,
			want:  "          \n hi       \n          \n",
		},
		{
			name:  "padding int",
			build: func() RenderableType { return NewPanel("hi", WithPanelPadding(1)) },
			width: 10,
			want:  "╭────────╮\n│        │\n│ hi     │\n│        │\n╰────────╯\n",
		},
		{
			name:  "padding tuple",
			build: func() RenderableType { return NewPanel("hi", WithPanelPadding([4]int{1, 2, 0, 1})) },
			width: 12,
			want:  "╭──────────╮\n│          │\n│ hi       │\n╰──────────╯\n",
		},
		{
			name:  "cjk",
			build: func() RenderableType { return NewPanel("你好", WithPanelTitle("标题"), WithPanelPadding(0)) },
			width: 12,
			want:  "╭── 标题 ──╮\n│你好      │\n╰──────────╯\n",
		},
		{
			name:  "height",
			build: func() RenderableType { return NewPanel("hi", WithPanelHeight(5), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│hi      │\n│        │\n│        │\n╰────────╯\n",
		},
		{
			name: "height title",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelHeight(5), WithPanelTitle("T"), WithPanelPadding(0))
			},
			width: 10,
			want:  "╭── T ───╮\n│hi      │\n│        │\n│        │\n╰────────╯\n",
		},
		{
			name:  "empty title",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle(""), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│hi      │\n╰────────╯\n",
		},
		{
			name:  "empty text title",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle(NewText("")), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│hi      │\n╰────────╯\n",
		},
		{
			name:  "empty content",
			build: func() RenderableType { return NewPanel("", WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│        │\n╰────────╯\n",
		},
		{
			name: "title wider than panel",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("ABCDEFGHIJKLMNOPQRSTUVWXYZ"), WithPanelPadding(0))
			},
			width: 10,
			want:  "╭─ ABCDE─╮\n│hi      │\n╰────────╯\n",
		},
		{
			name:  "subtitle only",
			build: func() RenderableType { return NewPanel("hi", WithPanelSubtitle("SUB"), WithPanelPadding(0)) },
			width: 12,
			want:  "╭──────────╮\n│hi        │\n╰── SUB ───╯\n",
		},
		{
			name: "title and subtitle",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("T"), WithPanelSubtitle("S"), WithPanelPadding(0))
			},
			width: 12,
			want:  "╭─── T ────╮\n│hi        │\n╰─── S ────╯\n",
		},
		{
			name:  "safe box true",
			build: func() RenderableType { return NewPanel("hi", WithPanelSafeBox(true), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│hi      │\n╰────────╯\n",
		},
		{
			name:  "safe box false",
			build: func() RenderableType { return NewPanel("hi", WithPanelSafeBox(false), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│hi      │\n╰────────╯\n",
		},
		{
			name:  "title forces width",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle("A very long title"), WithPanelPadding(0)) },
			width: 30,
			want:  "╭──── A very long title ─────╮\n│hi                          │\n╰────────────────────────────╯\n",
		},
		{
			name: "fit title",
			build: func() RenderableType {
				return NewPanelFit("hi", WithPanelTitle("A very long title"), WithPanelPadding(0))
			},
			width: 30,
			want:  "╭─ A very long title ─╮\n│hi                   │\n╰─────────────────────╯\n",
		},
		{
			name:  "fit long content",
			build: func() RenderableType { return NewPanelFit("hello world foo", WithPanelPadding(0)) },
			width: 8,
			want:  "╭──────╮\n│hello │\n│world │\n│foo   │\n╰──────╯\n",
		},
		{
			name:  "title emoji",
			build: func() RenderableType { return NewPanel("hi", WithPanelTitle(":smile:"), WithPanelPadding(0)) },
			width: 20,
			want:  "╭─────── 😄 ───────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name:  "padding child",
			build: func() RenderableType { return NewPanel(NewPadding("foo", 1), WithPanelPadding(0)) },
			width: 12,
			want:  "╭──────────╮\n│          │\n│ foo      │\n│          │\n╰──────────╯\n",
		},
		{
			name:  "text child",
			build: func() RenderableType { return NewPanel(NewText("foo", WithTextStyle("bold")), WithPanelPadding(0)) },
			width: 10,
			want:  "╭────────╮\n│foo     │\n╰────────╯\n",
		},
		{
			name:  "style none",
			build: func() RenderableType { return NewPanel("hi", WithPanelPadding(0)) },
			width: 8,
			want:  "╭──────╮\n│hi    │\n╰──────╯\n",
		},
	}
	for _, item := range plainCases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := layoutPlainPrint(item.width, []any{item.build()}); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}

	// Print height cases (plain console).
	heightCases := []struct {
		name   string
		build  func() RenderableType
		width  int
		height int
		want   string
	}{
		{
			name:   "print height",
			build:  func() RenderableType { return NewPanel("hi", WithPanelPadding(0)) },
			width:  10,
			height: 6,
			want:   "╭────────╮\n│hi      │\n│        │\n│        │\n│        │\n╰────────╯\n",
		},
		{
			name:   "print height with title",
			build:  func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			width:  10,
			height: 5,
			want:   "╭── T ───╮\n│hi      │\n│        │\n│        │\n╰────────╯\n",
		},
	}
	for _, item := range heightCases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			console, buffer := layoutPlainConsole(item.width)
			console.PrintWith([]any{item.build()}, WithPrintHeight(item.height))
			if got := buffer.String(); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPanelColorStyles(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		opts  []PrintOption
		want  string
	}{
		{
			name:  "panel style",
			build: func() RenderableType { return NewPanel("hi", WithPanelStyle("on blue"), WithPanelPadding(0)) },
			width: 8,
			want: "\x1b[44m╭──────╮\x1b[0m\n" +
				"\x1b[44m│\x1b[0m\x1b[44mhi\x1b[0m\x1b[44m    \x1b[0m\x1b[44m│\x1b[0m\n" +
				"\x1b[44m╰──────╯\x1b[0m\n",
		},
		{
			name:  "border style",
			build: func() RenderableType { return NewPanel("hi", WithPanelBorderStyle("red"), WithPanelPadding(0)) },
			width: 8,
			want: "\x1b[31m╭──────╮\x1b[0m\n" +
				"\x1b[31m│\x1b[0mhi    \x1b[31m│\x1b[0m\n" +
				"\x1b[31m╰──────╯\x1b[0m\n",
		},
		{
			name: "style and border style",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelStyle("on blue"), WithPanelBorderStyle("red"), WithPanelPadding(0))
			},
			width: 8,
			want: "\x1b[31;44m╭──────╮\x1b[0m\n" +
				"\x1b[31;44m│\x1b[0m\x1b[44mhi\x1b[0m\x1b[44m    \x1b[0m\x1b[31;44m│\x1b[0m\n" +
				"\x1b[31;44m╰──────╯\x1b[0m\n",
		},
		{
			name: "title markup",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle("[bold red]T[/bold red]"), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─────── \x1b[1;31mT\x1b[0m ────────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name: "title text align left",
			build: func() RenderableType {
				return NewPanel("hi", WithPanelTitle(NewText("T", WithTextStyle("red"))), WithPanelTitleAlign(AlignLeft), WithPanelPadding(0))
			},
			width: 20,
			want:  "╭─\x1b[31m T \x1b[0m──────────────╮\n│hi                │\n╰──────────────────╯\n",
		},
		{
			name:  "highlight content",
			build: func() RenderableType { return NewPanel("foo 123 bar", WithPanelHighlight(true), WithPanelPadding(0)) },
			width: 20,
			want:  "╭──────────────────╮\n│foo \x1b[1;36m123\x1b[0m bar       │\n╰──────────────────╯\n",
		},
		{
			name:  "no highlight content",
			build: func() RenderableType { return NewPanel("foo 123 bar", WithPanelPadding(0)) },
			width: 20,
			want:  "╭──────────────────╮\n│foo 123 bar       │\n╰──────────────────╯\n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			if got := layoutPrint(item.width, []any{item.build()}, item.opts...); got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutPanelASCIIAndLegacyWindows(t *testing.T) {
	console, _ := smokeTestConsole(10)
	baseOptions := ConsoleOptions{
		Size:       Size{Width: 10, Height: 25},
		MaxHeight:  25,
		MinWidth:   10,
		MaxWidth:   10,
		IsTerminal: true,
		Encoding:   "utf-8",
	}

	asciiOptions := baseOptions
	asciiOptions.Encoding = "ascii"
	cases := []struct {
		name    string
		build   func() RenderableType
		options ConsoleOptions
		want    string
	}{
		{
			name:    "ascii content",
			build:   func() RenderableType { return NewPanel("hi", WithPanelPadding(0)) },
			options: asciiOptions,
			want:    `{+--------+|none},{\n|None},{||none},{hi|None},{      |None},{||none},{\n|None},{+--------+|none},{\n|None}`,
		},
		{
			name:    "ascii title",
			build:   func() RenderableType { return NewPanel("hi", WithPanelTitle("T"), WithPanelPadding(0)) },
			options: asciiOptions,
			want:    `{+-|none},{- T --|None},{-+|none},{\n|None},{||none},{hi|None},{      |None},{||none},{\n|None},{+--------+|none},{\n|None}`,
		},
		{
			name:    "legacy windows safe box",
			build:   func() RenderableType { return NewPanel("hi", WithPanelPadding(0)) },
			options: func() ConsoleOptions { o := baseOptions; o.LegacyWindows = true; return o }(),
			want:    `{┌────────┐|none},{\n|None},{│|none},{hi|None},{      |None},{│|none},{\n|None},{└────────┘|none},{\n|None}`,
		},
		{
			name:    "legacy windows safe box false",
			build:   func() RenderableType { return NewPanel("hi", WithPanelSafeBox(false), WithPanelPadding(0)) },
			options: func() ConsoleOptions { o := baseOptions; o.LegacyWindows = true; return o }(),
			want:    `{╭────────╮|none},{\n|None},{│|none},{hi|None},{      |None},{│|none},{\n|None},{╰────────╯|none},{\n|None}`,
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			got := smokeTestFormatSegments(console.Render(item.build(), &item.options))
			if got != item.want {
				t.Errorf("segments = %s\nwant       %s", got, item.want)
			}
		})
	}
}

func TestLayoutPanelTitleMarkupError(t *testing.T) {
	recovered := layoutExpectPanic(t, "invalid markup title", func() {
		panel := NewPanel("hi", WithPanelTitle("[/bold]"))
		smokeTestPrint(20, []any{panel})
	})
	if recovered == nil {
		return
	}
	if message := layoutErrorText(recovered); !strings.Contains(message, "closing tag") {
		t.Errorf("unexpected panic message: %q", message)
	}
}

// ---------------------------------------------------------------------------
// Columns
// ---------------------------------------------------------------------------

// layoutColumnsData is the data used by the Columns tests (COLUMN_DATA in
// ref/rich/tests/test_columns.py).
var layoutColumnsData = []RenderableType{
	"Ursus americanus",
	"American buffalo",
	"Bison bison",
	"American crow",
	"Corvus brachyrhynchos",
	"American marten",
	"Martes americana",
	"American racer",
	"Coluber constrictor",
	"American woodcock",
	"Scolopax minor",
	"Anaconda (unidentified)",
	"Eunectes sp.",
	"Andean goose",
	"Chloephaga melanoptera",
	"Ant",
	"Anteater, australian spiny",
	"Tachyglossus aculeatus",
	"Anteater, giant",
}

// layoutColumnsItems is the smaller list of items used by the Columns case
// table.
var layoutColumnsItems = []RenderableType{
	"alpha",
	"beta",
	"gamma",
	"delta",
	"epsilon",
	"zeta",
	"eta",
}

func TestLayoutColumnsConstruction(t *testing.T) {
	renderables := []RenderableType{"a", "b"}
	columns := NewColumns(renderables)
	if len(columns.Renderables) != 2 {
		t.Fatalf("Renderables = %#v", columns.Renderables)
	}
	// The input slice is copied, as in Python's list(renderables or []).
	renderables[0] = "changed"
	if columns.Renderables[0] != "a" {
		t.Errorf("Renderables share the input slice: %#v", columns.Renderables)
	}
	if columns.Width != nil {
		t.Errorf("Width = %v, want nil", columns.Width)
	}
	if top, right, bottom, left := UnpackPadding(columns.Padding); top != 0 || right != 1 || bottom != 0 || left != 1 {
		t.Errorf("Padding = (%d,%d,%d,%d), want (0,1,0,1)", top, right, bottom, left)
	}
	if columns.Expand || columns.Equal || columns.ColumnFirst || columns.RightToLeft {
		t.Errorf("default flags = %+v", columns)
	}
	if columns.Align != "" {
		t.Errorf("Align = %q, want empty", columns.Align)
	}
	if columns.Title != nil {
		t.Errorf("Title = %#v, want nil", columns.Title)
	}

	columns.AddRenderable("c")
	if len(columns.Renderables) != 3 || columns.Renderables[2] != "c" {
		t.Errorf("AddRenderable = %#v", columns.Renderables)
	}

	custom := NewColumns(nil,
		WithColumnsWidth(12),
		WithColumnsPadding(1),
		WithColumnsExpand(true),
		WithColumnsEqual(true),
		WithColumnsColumnFirst(true),
		WithColumnsRightToLeft(true),
		WithColumnsAlign(AlignCenter),
		WithColumnsTitle("T"),
	)
	if custom.Width == nil || *custom.Width != 12 {
		t.Errorf("Width = %v, want 12", custom.Width)
	}
	if top, right, bottom, left := UnpackPadding(custom.Padding); top != 1 || right != 1 || bottom != 1 || left != 1 {
		t.Errorf("Padding = (%d,%d,%d,%d), want all 1", top, right, bottom, left)
	}
	if !custom.Expand || !custom.Equal || !custom.ColumnFirst || !custom.RightToLeft {
		t.Errorf("flags = %+v", custom)
	}
	if custom.Align != AlignCenter {
		t.Errorf("Align = %q, want center", custom.Align)
	}
	if custom.Title != "T" {
		t.Errorf("Title = %#v, want T", custom.Title)
	}
	// nil options are ignored.
	if got := NewColumns(nil, nil); got.Padding == nil {
		t.Error("NewColumns with nil option lost the default padding")
	}
}

func TestLayoutColumnsRender(t *testing.T) {
	// Python oracle: test_columns.py::render()
	console, buffer := layoutPlainConsole(100)
	console.Rule("empty")
	console.Print(NewColumns(nil))
	columns := NewColumns(layoutColumnsData)
	columns.AddRenderable("Myrmecophaga tridactyla")
	console.Rule("optimal")
	console.Print(columns)
	console.Rule("optimal, expand")
	columns.Expand = true
	console.Print(columns)
	console.Rule("column first, optimal")
	columns.ColumnFirst = true
	columns.Expand = false
	console.Print(columns)
	console.Rule("column first, right to left")
	columns.RightToLeft = true
	console.Print(columns)
	console.Rule("equal columns, expand")
	columns.Equal = true
	columns.Expand = true
	console.Print(columns)
	console.Rule("fixed width")
	width := 16
	columns.Width = &width
	columns.Expand = false
	console.Print(columns)
	console.Print()
	want := `────────────────────────────────────────────── empty ───────────────────────────────────────────────
───────────────────────────────────────────── optimal ──────────────────────────────────────────────
Ursus americanus           American buffalo       Bison bison            American crow          
Corvus brachyrhynchos      American marten        Martes americana       American racer         
Coluber constrictor        American woodcock      Scolopax minor         Anaconda (unidentified)
Eunectes sp.               Andean goose           Chloephaga melanoptera Ant                    
Anteater, australian spiny Tachyglossus aculeatus Anteater, giant        Myrmecophaga tridactyla
───────────────────────────────────────── optimal, expand ──────────────────────────────────────────
Ursus americanus             American buffalo        Bison bison             American crow          
Corvus brachyrhynchos        American marten         Martes americana        American racer         
Coluber constrictor          American woodcock       Scolopax minor          Anaconda (unidentified)
Eunectes sp.                 Andean goose            Chloephaga melanoptera  Ant                    
Anteater, australian spiny   Tachyglossus aculeatus  Anteater, giant         Myrmecophaga tridactyla
────────────────────────────────────── column first, optimal ───────────────────────────────────────
Ursus americanus      American marten     Scolopax minor          Ant                       
American buffalo      Martes americana    Anaconda (unidentified) Anteater, australian spiny
Bison bison           American racer      Eunectes sp.            Tachyglossus aculeatus    
American crow         Coluber constrictor Andean goose            Anteater, giant           
Corvus brachyrhynchos American woodcock   Chloephaga melanoptera  Myrmecophaga tridactyla   
─────────────────────────────────── column first, right to left ────────────────────────────────────
Ant                        Scolopax minor          American marten     Ursus americanus     
Anteater, australian spiny Anaconda (unidentified) Martes americana    American buffalo     
Tachyglossus aculeatus     Eunectes sp.            American racer      Bison bison          
Anteater, giant            Andean goose            Coluber constrictor American crow        
Myrmecophaga tridactyla    Chloephaga melanoptera  American woodcock   Corvus brachyrhynchos
────────────────────────────────────── equal columns, expand ───────────────────────────────────────
Chloephaga melanoptera                American racer                    Ursus americanus            
Ant                                   Coluber constrictor               American buffalo            
Anteater, australian spiny            American woodcock                 Bison bison                 
Tachyglossus aculeatus                Scolopax minor                    American crow               
Anteater, giant                       Anaconda (unidentified)           Corvus brachyrhynchos       
Myrmecophaga tridactyla               Eunectes sp.                      American marten             
                                      Andean goose                      Martes americana            
─────────────────────────────────────────── fixed width ────────────────────────────────────────────
Anteater,        Eunectes sp.     Coluber          Corvus           Ursus americanus
australian spiny                  constrictor      brachyrhynchos                   
Tachyglossus     Andean goose     American         American marten  American buffalo
aculeatus                         woodcock                                          
Anteater, giant  Chloephaga       Scolopax minor   Martes americana Bison bison     
                 melanoptera                                                        
Myrmecophaga     Ant              Anaconda         American racer   American crow   
tridactyla                        (unidentified)                                    

`
	if got := buffer.String(); got != want {
		t.Errorf("Columns render mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestLayoutColumnsAlign(t *testing.T) {
	// Python oracle: test_columns_align.py::render()
	console, buffer := layoutPlainConsole(100)
	panel := NewPanelFit("foo", WithPanelBox(SQUARE), WithPanelPadding(0))
	columns := NewColumns([]RenderableType{panel, panel, panel, panel}, WithColumnsExpand(true))
	console.Rule("no align")
	console.Print(columns)
	columns.Align = AlignLeft
	console.Rule("left align")
	console.Print(columns)
	columns.Align = AlignCenter
	console.Rule("center align")
	console.Print(columns)
	columns.Align = AlignRight
	console.Rule("right align")
	console.Print(columns)
	want := `───────────────────────────────────────────── no align ─────────────────────────────────────────────
┌───┐                      ┌───┐                     ┌───┐                     ┌───┐                
│foo│                      │foo│                     │foo│                     │foo│                
└───┘                      └───┘                     └───┘                     └───┘                
──────────────────────────────────────────── left align ────────────────────────────────────────────
┌───┐                      ┌───┐                     ┌───┐                     ┌───┐                
│foo│                      │foo│                     │foo│                     │foo│                
└───┘                      └───┘                     └───┘                     └───┘                
─────────────────────────────────────────── center align ───────────────────────────────────────────
          ┌───┐                      ┌───┐                     ┌───┐                   ┌───┐        
          │foo│                      │foo│                     │foo│                   │foo│        
          └───┘                      └───┘                     └───┘                   └───┘        
─────────────────────────────────────────── right align ────────────────────────────────────────────
                     ┌───┐                     ┌───┐                     ┌───┐                 ┌───┐
                     │foo│                     │foo│                     │foo│                 │foo│
                     └───┘                     └───┘                     └───┘                 └───┘
`
	if got := buffer.String(); got != want {
		t.Errorf("Columns align mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestLayoutColumnsCases(t *testing.T) {
	cases := []struct {
		name  string
		build func() RenderableType
		width int
		ansi  bool
		want  string
	}{
		{
			name:  "basic",
			build: func() RenderableType { return NewColumns(layoutColumnsItems) },
			width: 30,
			ansi:  false,
			want:  "alpha beta gamma delta epsilon\nzeta  eta                     \n",
		},
		{
			name:  "padding zero",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsPadding(0)) },
			width: 30,
			ansi:  false,
			want:  "alphabetagammadeltaepsilonzeta\neta                           \n",
		},
		{
			name:  "padding 0 2",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsPadding([2]int{0, 2})) },
			width: 40,
			ansi:  false,
			want:  "alpha  beta  gamma  delta  epsilon  zeta\neta                                     \n",
		},
		{
			name:  "padding 1 1",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsPadding([2]int{1, 1})) },
			width: 30,
			ansi:  false,
			want:  "alpha beta gamma delta epsilon\n                              \nzeta  eta                     \n",
		},
		{
			name:  "padding 4",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsPadding([4]int{1, 2, 0, 1})) },
			width: 30,
			ansi:  false,
			want:  "alpha    beta  gamma  delta\n                           \n                           \nepsilon  zeta  eta         \n",
		},
		{
			name:  "equal",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsEqual(true)) },
			width: 30,
			ansi:  false,
			want:  "alpha beta    gamma\ndelta epsilon zeta \neta                \n",
		},
		{
			name: "equal expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsEqual(true), WithColumnsExpand(true))
			},
			width: 30,
			ansi:  false,
			want:  "alpha     beta         gamma  \ndelta     epsilon      zeta   \neta                           \n",
		},
		{
			name:  "expand",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsExpand(true)) },
			width: 30,
			ansi:  false,
			want:  "alpha beta gamma delta epsilon\nzeta  eta                     \n",
		},
		{
			name:  "column first",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsColumnFirst(true)) },
			width: 30,
			ansi:  false,
			want:  "alpha gamma epsilon zeta eta\nbeta  delta                 \n",
		},
		{
			name: "column first 3 col",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "b", "c", "d", "e"}, WithColumnsColumnFirst(true))
			},
			width: 20,
			ansi:  false,
			want:  "a b c d e\n",
		},
		{
			name:  "right to left",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsRightToLeft(true)) },
			width: 30,
			ansi:  false,
			want:  "epsilon delta gamma beta alpha\n                    eta  zeta \n",
		},
		{
			name: "right to left odd",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "b", "c", "d", "e"}, WithColumnsRightToLeft(true))
			},
			width: 20,
			ansi:  false,
			want:  "e d c b a\n",
		},
		{
			name:  "title string",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsTitle("My Title")) },
			width: 30,
			ansi:  false,
			want:  "           My Title           \nalpha beta gamma delta epsilon\nzeta  eta                     \n",
		},
		{
			name: "title text",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsTitle(NewText("My Title", WithTextStyle("bold"))))
			},
			width: 30,
			ansi:  false,
			want:  "           My Title           \nalpha beta gamma delta epsilon\nzeta  eta                     \n",
		},
		{
			name: "title expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsTitle("My Title"), WithColumnsExpand(true))
			},
			width: 30,
			ansi:  false,
			want:  "           My Title           \nalpha beta gamma delta epsilon\nzeta  eta                     \n",
		},
		{
			name:  "fixed width",
			build: func() RenderableType { return NewColumns(layoutColumnsItems, WithColumnsWidth(8)) },
			width: 30,
			ansi:  false,
			want:  "alpha    beta     gamma   \ndelta    epsilon  zeta    \neta                       \n",
		},
		{
			name: "fixed width padding",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsWidth(8), WithColumnsPadding([2]int{0, 2}))
			},
			width: 40,
			ansi:  false,
			want:  "alpha     beta      gamma     delta   \nepsilon   zeta      eta               \n",
		},
		{
			name: "align left",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc"}, WithColumnsAlign(AlignLeft))
			},
			width: 20,
			ansi:  false,
			want:  "a bb ccc\n",
		},
		{
			name: "align center",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc"}, WithColumnsAlign(AlignCenter))
			},
			width: 20,
			ansi:  false,
			want:  "a bb ccc\n",
		},
		{
			name: "align right",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc"}, WithColumnsAlign(AlignRight))
			},
			width: 20,
			ansi:  false,
			want:  "a bb ccc\n",
		},
		{
			name: "align expand center",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc"}, WithColumnsAlign(AlignCenter), WithColumnsExpand(true))
			},
			width: 20,
			ansi:  false,
			want:  " a     bb      ccc  \n",
		},
		{
			name: "align expand right",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc"}, WithColumnsAlign(AlignRight), WithColumnsExpand(true))
			},
			width: 20,
			ansi:  false,
			want:  "   a      bb     ccc\n",
		},
		{
			name:  "single",
			build: func() RenderableType { return NewColumns([]RenderableType{"only"}) },
			width: 20,
			ansi:  false,
			want:  "only\n",
		},
		{
			name:  "empty",
			build: func() RenderableType { return NewColumns(nil) },
			width: 20,
			ansi:  false,
			want:  "",
		},
		{
			name:  "empty with title",
			build: func() RenderableType { return NewColumns(nil, WithColumnsTitle("T")) },
			width: 20,
			ansi:  false,
			want:  "",
		},
		{
			name:  "markup strings",
			build: func() RenderableType { return NewColumns([]RenderableType{"[bold]x[/bold]", "plain"}) },
			width: 20,
			ansi:  true,
			want:  "\u001b[1mx\u001b[0m plain\n",
		},
		{
			name: "text items",
			build: func() RenderableType {
				return NewColumns([]RenderableType{NewText("foo", WithTextStyle("bold")), NewText("bar", WithTextStyle("red"))})
			},
			width: 20,
			ansi:  true,
			want:  "\u001b[1mfoo\u001b[0m \u001b[31mbar\u001b[0m\n",
		},
		{
			name: "panel items",
			build: func() RenderableType {
				return NewColumns([]RenderableType{NewPanelFit("a", WithPanelPadding(0)), NewPanelFit("bb", WithPanelPadding(0))})
			},
			width: 20,
			ansi:  false,
			want:  "╭─╮ ╭──╮\n│a│ │bb│\n╰─╯ ╰──╯\n",
		},
		{
			name:  "narrow",
			build: func() RenderableType { return NewColumns(layoutColumnsItems) },
			width: 5,
			ansi:  false,
			want:  "alpha\nbeta \ngamma\ndelta\nepsi…\nzeta \neta  \n",
		},
		{
			name:  "narrow 2",
			build: func() RenderableType { return NewColumns([]RenderableType{"abcdefgh", "ij"}) },
			width: 6,
			ansi:  false,
			want:  "abcde…\nij    \n",
		},
		{
			name: "mixed",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"short", "a much longer item here", "mid"}, WithColumnsPadding([2]int{0, 1}))
			},
			width: 40,
			ansi:  false,
			want:  "short a much longer item here mid\n",
		},
		{
			name: "padding left only",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "b", "c"}, WithColumnsPadding([4]int{0, 0, 0, 2}))
			},
			width: 20,
			ansi:  false,
			want:  "a  b  c\n",
		},
		{
			name: "padding right only",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "b", "c"}, WithColumnsPadding([4]int{0, 2, 0, 0}))
			},
			width: 20,
			ansi:  false,
			want:  "a  b  c\n",
		},
		{
			name: "wide item",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "b", "a very very very very long item"}, WithColumnsPadding([2]int{0, 1}))
			},
			width: 20,
			ansi:  false,
			want:  "a                   \nb                   \na very very very    \nvery long item      \n",
		},
		{
			name: "column first equal",
			build: func() RenderableType {
				return NewColumns([]RenderableType{"a", "bb", "ccc", "dddd", "e"}, WithColumnsColumnFirst(true), WithColumnsEqual(true))
			},
			width: 20,
			ansi:  false,
			want:  "a  ccc dddd e\nbb           \n",
		},
		{
			name: "column first equal expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsColumnFirst(true), WithColumnsEqual(true), WithColumnsExpand(true))
			},
			width: 40,
			ansi:  false,
			want:  "alpha    gamma    epsilon    zeta   eta \nbeta     delta                          \n",
		},
		{
			name: "column first rtl expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsColumnFirst(true), WithColumnsRightToLeft(true), WithColumnsExpand(true))
			},
			width: 40,
			ansi:  false,
			want:  "eta  zeta epsilon delta gamma beta alpha\n",
		},
		{
			name: "rtl expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsRightToLeft(true), WithColumnsExpand(true))
			},
			width: 40,
			ansi:  false,
			want:  "eta  zeta epsilon delta gamma beta alpha\n",
		},
		{
			name: "equal column first",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsEqual(true), WithColumnsColumnFirst(true))
			},
			width: 30,
			ansi:  false,
			want:  "alpha delta   zeta\nbeta  epsilon eta \ngamma             \n",
		},
		{
			name: "padding 1 1 equal expand",
			build: func() RenderableType {
				return NewColumns(layoutColumnsItems, WithColumnsPadding([2]int{1, 1}), WithColumnsEqual(true), WithColumnsExpand(true))
			},
			width: 30,
			ansi:  false,
			want:  "alpha     beta         gamma  \n                              \ndelta     epsilon      zeta   \n                              \neta                           \n",
		},
	}
	for _, item := range cases {
		item := item
		t.Run(item.name, func(t *testing.T) {
			var got string
			if item.ansi {
				got = layoutPrint(item.width, []any{item.build()})
			} else {
				got = layoutPlainPrint(item.width, []any{item.build()})
			}
			if got != item.want {
				t.Errorf("got %q, want %q", got, item.want)
			}
		})
	}
}

func TestLayoutColumnsMeasurement(t *testing.T) {
	// Python's Columns defines no __rich_measure__, so Measurement.get falls
	// back to (0, max_width).
	console, _ := smokeTestConsole(40)
	options := console.Options()
	columns := NewColumns(layoutColumnsItems)
	if got := (Measurement{}).Get(console, options, columns); got != (Measurement{0, 40}) {
		t.Errorf("Measurement.Get = %+v, want {0 40}", got)
	}
	if _, ok := any(columns).(Measurable); ok {
		t.Error("Columns should not implement Measurable")
	}

	// An empty Columns renders no segments.
	empty := NewColumns(nil)
	if got := empty.Render(console, options); len(got) != 0 {
		t.Errorf("NewColumns(nil).Render = %v, want nil", got)
	}
}

// ---------------------------------------------------------------------------
// Shared helpers and Jupyter support
// ---------------------------------------------------------------------------

func TestLayoutRenderableReprHelper(t *testing.T) {
	textValue := *NewText("foo")
	cases := []struct {
		name  string
		value RenderableType
		want  string
	}{
		{"nil", nil, "None"},
		{"nil text pointer", (*Text)(nil), "None"},
		{"string", "foo", "'foo'"},
		{"string with quote", "it's", `"it's"`},
		{"text pointer", NewText("foo"), "<text 'foo' [] ''>"},
		{"text value", textValue, "<text 'foo' [] ''>"},
		{"renderable with Repr", NewRule("x"), "Rule('x', '─')"},
		{"int", 42, "42"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := layoutRenderableRepr(item.value); got != item.want {
				t.Errorf("layoutRenderableRepr = %q, want %q", got, item.want)
			}
		})
	}

	if got := NewAlign(textValue, AlignLeft).Repr(); got != "Align(<text 'foo' [] ''>, 'left')" {
		t.Errorf("Align(Text value).Repr = %q", got)
	}
	if got := NewAlign(NewRule("x"), AlignCenter).Repr(); got != "Align(Rule('x', '─'), 'center')" {
		t.Errorf("Align(Rule).Repr = %q", got)
	}
	if got := NewPadding(NewRule("x"), [2]int{0, 1}).Repr(); got != "Padding(Rule('x', '─'), (0,1,0,1))" {
		t.Errorf("Padding(Rule).Repr = %q", got)
	}
}

func TestLayoutReprMimeBundle(t *testing.T) {
	renderables := []struct {
		name       string
		renderable any
	}{
		{"Align", NewAlign("foo", AlignCenter)},
		{"VerticalCenter", NewVerticalCenter("foo")},
		{"Padding", NewPadding("foo", 1)},
		{"Constrain", NewConstrain("foo", 10)},
		{"Rule", NewRule("foo")},
		{"Panel", NewPanel("foo")},
		{"Columns", NewColumns([]RenderableType{"foo"})},
	}
	for _, item := range renderables {
		item := item
		t.Run(item.name, func(t *testing.T) {
			bundler, ok := item.renderable.(interface {
				ReprMimeBundle(include, exclude []string) map[string]string
			})
			if !ok {
				t.Fatalf("%T has no ReprMimeBundle method", item.renderable)
			}
			bundle := bundler.ReprMimeBundle(nil, nil)
			if _, ok := bundle["text/plain"]; !ok {
				t.Errorf("bundle missing text/plain: %#v", bundle)
			}
			if _, ok := bundle["text/html"]; !ok {
				t.Errorf("bundle missing text/html: %#v", bundle)
			}
			if !strings.Contains(bundle["text/html"], "<pre") {
				t.Errorf("text/html = %q, want a <pre> block", bundle["text/html"])
			}
			// include/exclude filtering mirrors the Jupyter MIME bundle.
			onlyPlain := bundler.ReprMimeBundle([]string{"text/plain"}, nil)
			if len(onlyPlain) != 1 || onlyPlain["text/plain"] == "" {
				t.Errorf("include text/plain = %#v", onlyPlain)
			}
			noHTML := bundler.ReprMimeBundle(nil, []string{"text/html"})
			if len(noHTML) != 1 {
				t.Errorf("exclude text/html = %#v", noHTML)
			}
			if _, ok := noHTML["text/html"]; ok {
				t.Errorf("exclude text/html still contains text/html: %#v", noHTML)
			}
		})
	}
}

func TestLayoutExtraEdgeCases(t *testing.T) {
	// Padding unpack accepts unsigned integer slices.
	if top, right, bottom, left := UnpackPadding([]uint{3}); top != 3 || right != 3 || bottom != 3 || left != 3 {
		t.Errorf("UnpackPadding([]uint{3}) = (%d,%d,%d,%d)", top, right, bottom, left)
	}

	// A Text value (not pointer) is accepted as a Panel title and Rule title.
	textValue := *NewText("T", WithTextStyle("red"))
	got := layoutPlainPrint(20, []any{NewPanel("hi", WithPanelTitle(textValue), WithPanelPadding(0))})
	want := "╭─────── T ────────╮\n│hi                │\n╰──────────────────╯\n"
	if got != want {
		t.Errorf("Panel with Text value title = %q, want %q", got, want)
	}

	rule := NewRule(*NewText("foo"))
	if got := layoutPlainPrint(16, []any{rule}); got != "───── foo ──────\n" {
		t.Errorf("Rule with Text value title = %q", got)
	}

	// Unsupported Panel title types panic.
	recovered := layoutExpectPanic(t, "panel title type", func() {
		panel := NewPanel("hi", WithPanelTitle(42))
		layoutPlainPrint(20, []any{panel})
	})
	if message := layoutErrorText(recovered); !strings.Contains(message, "panel title must be a string or *Text") {
		t.Errorf("unexpected panic message: %q", message)
	}

	// A Rule title that is neither a string nor a Text is converted with
	// str() (the Go counterpart of console.render_str).
	if got := layoutPlainPrint(16, []any{NewRule(42)}); got != "────── 42 ──────\n" {
		t.Errorf("Rule with int title = %q", got)
	}
}
