package rich

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

type textTestExpectedLine struct {
	Plain string
	Spans []core.Span
}

func textTestBoolPtr(value bool) *bool { return &value }

func textTestIntPtr(value int) *int { return &value }

func textTestFormatSpan(span core.Span) string {
	return fmt.Sprintf("Span(%d, %d, %s)", span.Start, span.End, core.TextStyleRepr(span.Style))
}

func textTestFormatSpans(spans []core.Span) string {
	parts := make([]string, len(spans))
	for index, span := range spans {
		parts[index] = textTestFormatSpan(span)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func textTestAssertSpans(t *testing.T, label string, got, want []core.Span) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: spans = %s, want %s", label, textTestFormatSpans(got), textTestFormatSpans(want))
	}
	for index := range want {
		if got[index].Start != want[index].Start || got[index].End != want[index].End ||
			!core.TextStyleEqual(got[index].Style, want[index].Style) {
			t.Fatalf("%s: span %d = %s, want %s", label, index,
				textTestFormatSpan(got[index]), textTestFormatSpan(want[index]))
		}
	}
}

func textTestAssertLines(t *testing.T, label string, got *core.Lines, want []textTestExpectedLine) {
	t.Helper()
	if got.Len() != len(want) {
		plains := make([]string, got.Len())
		for index, line := range got.All() {
			plains[index] = fmt.Sprintf("%q", line.Plain())
		}
		t.Fatalf("%s: got %d lines %v, want %d lines", label, got.Len(), plains, len(want))
	}
	for index, expected := range want {
		line := got.GetItem(index)
		if line.Plain() != expected.Plain {
			t.Fatalf("%s: line %d plain = %q, want %q", label, index, line.Plain(), expected.Plain)
		}
		textTestAssertSpans(t, fmt.Sprintf("%s line %d", label, index), line.Spans(), expected.Spans)
	}
}

func textTestAssertSegment(t *testing.T, label string, got core.Segment, wantText string, wantStyle *stylepkg.Style) {
	t.Helper()
	if got.Text != wantText {
		t.Fatalf("%s: segment text = %q, want %q", label, got.Text, wantText)
	}
	if (got.Style == nil) != (wantStyle == nil) {
		t.Fatalf("%s: segment style presence mismatch for %q: got %v, want %v", label, wantText, got.Style, wantStyle)
	}
	if got.Style != nil && !got.Style.Equal(*wantStyle) {
		t.Fatalf("%s: segment style = %s, want %s", label, got.Style.String(), wantStyle.String())
	}
}

func textTestStylePtr(style stylepkg.Style) *stylepkg.Style { return &style }

func TestTextSpanBasics(t *testing.T) {
	span := core.Span{Start: 1, End: 10, Style: "foo"}
	if !span.Bool() {
		t.Fatal("Span(1, 10) should be truthy")
	}
	if (core.Span{Start: 10, End: 10, Style: "foo"}).Bool() {
		t.Fatal("Span(10, 10) should be falsy")
	}
	if got, want := span.Repr(), "Span(1, 10, 'foo')"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if got, want := core.NewSpan(1, 10, stylepkg.NewStyle(stylepkg.WithBold(true))).Repr(), "Span(1, 10, Style(bold=True))"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if got, want := core.NewSpan(0, 1, nil).Repr(), "Span(0, 1, None)"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if !span.Equal(core.Span{Start: 1, End: 10, Style: "foo"}) {
		t.Fatal("identical spans should be equal")
	}
	if span.Equal(core.Span{Start: 1, End: 10, Style: "bar"}) {
		t.Fatal("spans with different styles should not be equal")
	}
	if span.Equal(core.Span{Start: 1, End: 10, Style: stylepkg.NewStyle(stylepkg.WithBold(true))}) {
		t.Fatal(`string style "foo" must not equal a Style value`)
	}
	if !core.NewSpan(0, 1, stylepkg.NewStyle(stylepkg.WithBold(true))).Equal(core.NewSpan(0, 1, stylepkg.MustParseStyle("bold"))) {
		t.Fatal("equal Style values should produce equal spans")
	}
}

func TestTextSpanOperations(t *testing.T) {
	span := core.Span{Start: 5, End: 10, Style: "foo"}

	if first, second := span.Split(2); first != span || second != nil {
		t.Fatalf("Split before start = (%v, %v)", first, second)
	}
	if first, second := span.Split(15); first != span || second != nil {
		t.Fatalf("Split after end = (%v, %v)", first, second)
	}
	first, second := span.Split(7)
	if first != (core.Span{Start: 5, End: 7, Style: "foo"}) {
		t.Fatalf("Split(7) first = %v", first)
	}
	if second == nil || *second != (core.Span{Start: 7, End: 10, Style: "foo"}) {
		t.Fatalf("Split(7) second = %v", second)
	}
	if first, second := (core.Span{Start: 0, End: 10, Style: "foo"}).Split(5); first != (core.Span{Start: 0, End: 5, Style: "foo"}) || second == nil || *second != (core.Span{Start: 5, End: 10, Style: "foo"}) {
		t.Fatalf("Split(5) = (%v, %v)", first, second)
	}

	if got := span.Move(2); got != (core.Span{Start: 7, End: 12, Style: "foo"}) {
		t.Fatalf("Move(2) = %v", got)
	}
	if got := span.RightCrop(15); got != span {
		t.Fatalf("RightCrop(15) = %v", got)
	}
	if got := span.RightCrop(7); got != (core.Span{Start: 5, End: 7, Style: "foo"}) {
		t.Fatalf("RightCrop(7) = %v", got)
	}
	if got := span.Extend(0); got != span {
		t.Fatalf("Extend(0) = %v", got)
	}
	if got := span.Extend(2); got != (core.Span{Start: 5, End: 12, Style: "foo"}) {
		t.Fatalf("Extend(2) = %v", got)
	}
}

func TestTextNewTextDefaults(t *testing.T) {
	text := core.NewText("foo")
	if text.Plain() != "foo" || text.Len() != 3 || !text.Bool() || text.String() != "foo" {
		t.Fatalf("unexpected basic state: plain=%q len=%d", text.Plain(), text.Len())
	}
	if got := text.Repr(); got != "<text 'foo' [] ''>" {
		t.Fatalf("Repr() = %q", got)
	}
	if text.Style() != "" || text.Justify() != nil || text.Overflow() != nil || text.NoWrap() != nil || text.TabSize() != nil {
		t.Fatal("unexpected default settings")
	}
	if text.End() != "\n" {
		t.Fatalf("default End() = %q, want newline", text.End())
	}
	if len(text.Spans()) != 0 {
		t.Fatalf("default spans = %v", text.Spans())
	}
	if text.CellLen() != 3 {
		t.Fatalf("CellLen() = %d", text.CellLen())
	}
	if core.NewText("😀").CellLen() != 2 {
		t.Fatal("emoji cell length should be 2")
	}
	if core.NewText("").Bool() {
		t.Fatal("empty text should be falsy")
	}
	if core.NewText("").Len() != 0 {
		t.Fatal("empty text length should be 0")
	}
}

func TestTextNewTextSanitizesControlCodes(t *testing.T) {
	text := core.NewText("foo\rbar")
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q, want foobar", text.Plain())
	}
	text.Append("\x08")
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() after control-only append = %q", text.Plain())
	}
}

func TestTextNewTextOptions(t *testing.T) {
	text := core.NewText("hello", core.WithTextStyle("bold"), core.WithTextJustify(geometry.JustifyCenter), core.WithTextOverflow(geometry.OverflowEllipsis), core.WithTextNoWrap(true), core.WithTextEnd(""), core.WithTextTabSize(4), core.WithTextSpans(core.Span{Start: 0, End: 2, Style: "red"}))
	if text.Style() != "bold" {
		t.Fatalf("Style() = %v", text.Style())
	}
	if justify := text.Justify(); justify == nil || *justify != geometry.JustifyCenter {
		t.Fatalf("Justify() = %v", justify)
	}
	if overflow := text.Overflow(); overflow == nil || *overflow != geometry.OverflowEllipsis {
		t.Fatalf("Overflow() = %v", overflow)
	}
	if noWrap := text.NoWrap(); noWrap == nil || !*noWrap {
		t.Fatalf("NoWrap() = %v", noWrap)
	}
	if text.End() != "" {
		t.Fatalf("End() = %q", text.End())
	}
	if tabSize := text.TabSize(); tabSize == nil || *tabSize != 4 {
		t.Fatalf("TabSize() = %v", tabSize)
	}
	textTestAssertSpans(t, "initial spans", text.Spans(), []core.Span{{Start: 0, End: 2, Style: "red"}})
}

func TestTextAccessorCopies(t *testing.T) {
	text := core.NewText("hello")
	justify := geometry.JustifyRight
	text.SetJustify(&justify)
	justify = geometry.JustifyLeft
	if got := text.Justify(); got == nil || *got != geometry.JustifyRight {
		t.Fatalf("SetJustify should copy its argument, got %v", got)
	}
	got := text.Justify()
	*got = geometry.JustifyFull
	if again := text.Justify(); again == nil || *again != geometry.JustifyRight {
		t.Fatalf("Justify should return a copy, got %v", again)
	}
	text.SetJustify(nil)
	if text.Justify() != nil {
		t.Fatal("SetJustify(nil) should clear")
	}

	overflow := geometry.OverflowCrop
	text.SetOverflow(&overflow)
	overflow = geometry.OverflowIgnore
	if got := text.Overflow(); got == nil || *got != geometry.OverflowCrop {
		t.Fatalf("Overflow() = %v", got)
	}
	text.SetOverflow(nil)
	if text.Overflow() != nil {
		t.Fatal("SetOverflow(nil) should clear")
	}

	text.SetNoWrap(textTestBoolPtr(true))
	if got := text.NoWrap(); got == nil || !*got {
		t.Fatalf("NoWrap() = %v", got)
	}
	text.SetNoWrap(nil)
	if text.NoWrap() != nil {
		t.Fatal("SetNoWrap(nil) should clear")
	}

	text.SetEnd("!")
	if text.End() != "!" {
		t.Fatalf("End() = %q", text.End())
	}
	text.SetTabSize(2)
	if got := text.TabSize(); got == nil || *got != 2 {
		t.Fatalf("TabSize() = %v", got)
	}
	text.SetStyle(nil)
	if text.Style() != "" {
		t.Fatalf("SetStyle(nil) should normalize to empty string, got %v", text.Style())
	}
}

func TestTextPlainSetter(t *testing.T) {
	text := core.NewText("foo")
	text.Append("bar")
	text.Append("baz")
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	text.SetPlain("bar")
	if text.String() != "bar" || text.Len() != 3 {
		t.Fatalf("after SetPlain: %q len=%d", text.Plain(), text.Len())
	}

	text = core.NewText("")
	text.Append("Hello, World", "bold")
	text.SetPlain("Hello")
	if text.Plain() != "Hello" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "trimmed spans", text.Spans(), []core.Span{{Start: 0, End: 5, Style: "bold"}})

	// Growing the text must not touch existing spans.
	text = core.NewText("Hello")
	text.Stylize("bold")
	text.SetPlain("Hello World")
	textTestAssertSpans(t, "grown spans", text.Spans(), []core.Span{{Start: 0, End: 5, Style: "bold"}})
}

func TestTextSetSpansCopiesSlice(t *testing.T) {
	spans := []core.Span{{Start: 0, End: 2, Style: "red"}}
	text := core.NewText("hello")
	text.SetSpans(spans)
	spans[0] = core.Span{Start: 1, End: 1, Style: "blue"}
	textTestAssertSpans(t, "SetSpans copy", text.Spans(), []core.Span{{Start: 0, End: 2, Style: "red"}})
	if len(core.NewText("x").Spans()) != 0 {
		t.Fatal("fresh text should have no spans")
	}
}

func TestTextAdd(t *testing.T) {
	text, err := core.NewText("foo").Add(core.NewText("bar", core.WithTextStyle("red")))
	if err != nil {
		t.Fatalf("Add(Text) error: %v", err)
	}
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "Add(Text)", text.Spans(), []core.Span{{Start: 3, End: 6, Style: "red"}})

	text, err = core.NewText("foo").Add("bar")
	if err != nil {
		t.Fatalf("Add(string) error: %v", err)
	}
	if text.Plain() != "foobar" || len(text.Spans()) != 0 {
		t.Fatalf("Add(string) = %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}

	original := core.NewText("keep")
	if _, err := original.Add(1); err == nil {
		t.Fatal("Add(int) should return an error (NotImplemented)")
	}
	if original.Plain() != "keep" {
		t.Fatal("Add must not modify the receiver")
	}
	var nilText *core.Text
	if _, err := original.Add(nilText); err == nil {
		t.Fatal("Add(nil *Text) should return an error")
	}
}

func TestTextEqual(t *testing.T) {
	if !core.NewText("foo").Equal(core.NewText("foo")) {
		t.Fatal("identical texts should be equal")
	}
	if core.NewText("foo").Equal(core.NewText("bar")) {
		t.Fatal("different plain texts should not be equal")
	}
	a := core.NewText("foo")
	a.Stylize("bold")
	b := core.NewText("foo")
	if a.Equal(b) {
		t.Fatal("spans must be compared")
	}
	b.Stylize("bold")
	if !a.Equal(b) {
		t.Fatal("equal spans should compare equal")
	}
	// Base style is not part of equality.
	c := core.NewText("foo", core.WithTextStyle("red"))
	if !c.Equal(core.NewText("foo")) {
		t.Fatal("base style should not affect equality")
	}
	if a.Equal(nil) {
		t.Fatal("nil comparison should be false")
	}
	// Style values compare by their parsed meaning, strings do not equal Styles.
	d := core.NewText("foo")
	d.Stylize(stylepkg.NewStyle(stylepkg.WithBold(true)))
	e := core.NewText("foo")
	e.Stylize("bold")
	if d.Equal(e) {
		t.Fatal(`a Style value must not equal the string "bold"`)
	}
	f := core.NewText("foo")
	f.Stylize(stylepkg.MustParseStyle("bold"))
	if !d.Equal(f) {
		t.Fatal("equal Style values should compare equal")
	}
	// Unicode offsets.
	if !core.NewText("わさび").Equal(core.NewText("わさび")) {
		t.Fatal("unicode texts should be equal")
	}
}

func TestTextContains(t *testing.T) {
	text := core.NewText("foobar")
	if !text.Contains("foo") || text.Contains("foo ") || !text.Contains(core.NewText("bar")) || text.Contains(nil) {
		t.Fatal("Contains returned unexpected result")
	}
	if text.Contains(1) {
		t.Fatal("Contains(int) should be false")
	}
	if (core.NewText("")).Contains("") != true {
		t.Fatal("empty substring should be contained")
	}
	var nilText *core.Text
	if text.Contains(nilText) {
		t.Fatal("nil Text should not be contained")
	}
}

func TestTextStylize(t *testing.T) {
	text := core.NewText("Hello, World!")
	text.Stylize("bold", 7, 11)
	textTestAssertSpans(t, "basic", text.Spans(), []core.Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize("bold", 20, 25)
	textTestAssertSpans(t, "out of range", text.Spans(), []core.Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize("", 0, 2)
	text.Stylize(nil, 0, 2)
	textTestAssertSpans(t, "falsy styles", text.Spans(), []core.Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize(stylepkg.NewStyle(), 0, 2)
	textTestAssertSpans(t, "null Style", text.Spans(), []core.Span{{Start: 7, End: 11, Style: "bold"}})
}

func TestTextStylizeRanges(t *testing.T) {
	tests := []struct {
		name string
		text string
		args []int
		want []core.Span
	}{
		{name: "no range", text: "abc", args: nil, want: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{name: "start only", text: "abc", args: []int{1}, want: []core.Span{{Start: 1, End: 3, Style: "red"}}},
		{name: "negative both", text: "Hello, World!", args: []int{-6, -1}, want: []core.Span{{Start: 7, End: 12, Style: "red"}}},
		{name: "negative start", text: "abc", args: []int{-2}, want: []core.Span{{Start: 1, End: 3, Style: "red"}}},
		{name: "negative start beyond", text: "abc", args: []int{-5, 2}, want: []core.Span{{Start: -2, End: 2, Style: "red"}}},
		{name: "end clamped", text: "abc", args: []int{0, 5}, want: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{name: "start after end", text: "abc", args: []int{2, 1}, want: nil},
		{name: "end before zero", text: "abc", args: []int{0, -10}, want: nil},
		{name: "start at length", text: "abc", args: []int{3, 5}, want: nil},
		{name: "empty text", text: "", args: []int{0, 0}, want: nil},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			text := core.NewText(testCase.text)
			text.Stylize("red", testCase.args...)
			textTestAssertSpans(t, testCase.name, text.Spans(), testCase.want)
		})
	}
	text := core.NewText("abc")
	text.Stylize("red", -3, -1)
	textTestAssertSpans(t, "negative range", text.Spans(), []core.Span{{Start: 0, End: 2, Style: "red"}})

	text = core.NewText("abc")
	text.Stylize(stylepkg.NewStyle(stylepkg.WithBold(true)), 0, 1)
	textTestAssertSpans(t, "Style value", text.Spans(), []core.Span{{Start: 0, End: 1, Style: stylepkg.NewStyle(stylepkg.WithBold(true))}})

	text = core.NewText("abc")
	text.Stylize(stylepkg.Style{}, 0, 1)
	textTestAssertSpans(t, "zero Style is null and skipped", text.Spans(), nil)
}

func TestTextStylizeBefore(t *testing.T) {
	text := core.NewText("Hello, World!")
	text.Stylize("bold", 0, 5)
	text.StylizeBefore("italic", 2, 7)
	textTestAssertSpans(t, "stylize before", text.Spans(), []core.Span{
		{Start: 2, End: 7, Style: "italic"},
		{Start: 0, End: 5, Style: "bold"},
	})

	text = core.NewText("Hello")
	text.Stylize("bold", 0, 2)
	text.StylizeBefore("italic", 0, 4)
	text.StylizeBefore("red")
	textTestAssertSpans(t, "multiple before", text.Spans(), []core.Span{
		{Start: 0, End: 5, Style: "red"},
		{Start: 0, End: 4, Style: "italic"},
		{Start: 0, End: 2, Style: "bold"},
	})
	text.StylizeBefore("", 0, 1)
	textTestAssertSpans(t, "falsy before", text.Spans(), []core.Span{
		{Start: 0, End: 5, Style: "red"},
		{Start: 0, End: 4, Style: "italic"},
		{Start: 0, End: 2, Style: "bold"},
	})
}

func TestTextApplyMeta(t *testing.T) {
	text := core.NewText("foobar")
	text.ApplyMeta(map[string]any{"foo": "bar"}, 1, 3)
	if len(text.Spans()) != 1 {
		t.Fatalf("spans = %s", textTestFormatSpans(text.Spans()))
	}
	span := text.Spans()[0]
	if span.Start != 1 || span.End != 3 {
		t.Fatalf("span offsets = %d, %d", span.Start, span.End)
	}
	style, ok := span.Style.(stylepkg.Style)
	if !ok {
		t.Fatalf("span style type = %T, want Style", span.Style)
	}
	if style.Meta["foo"] != "bar" {
		t.Fatalf("span meta = %v", style.Meta)
	}
	// Offsets outside the meta range have no meta.
	if meta := text.GetStyleAtOffset(nil, 0).Meta; len(meta) != 0 {
		t.Fatalf("meta at 0 = %v", meta)
	}
	if meta := text.GetStyleAtOffset(nil, 1).Meta; meta["foo"] != "bar" {
		t.Fatalf("meta at 1 = %v", meta)
	}
	if meta := text.GetStyleAtOffset(nil, 2).Meta; meta["foo"] != "bar" {
		t.Fatalf("meta at 2 = %v", meta)
	}
	if meta := text.GetStyleAtOffset(nil, 3).Meta; len(meta) != 0 {
		t.Fatalf("meta at 3 = %v", meta)
	}
	// Empty meta is falsy and adds no span.
	empty := core.NewText("abc")
	empty.ApplyMeta(map[string]any{})
	if len(empty.Spans()) != 0 {
		t.Fatalf("empty meta added spans: %s", textTestFormatSpans(empty.Spans()))
	}
}

func TestTextOn(t *testing.T) {
	text := core.NewText("foo")
	result := text.On(map[string]any{"foo": "bar"}, map[string]any{"click": "CLICK"})
	if result != text {
		t.Fatal("On should return the text for chaining")
	}
	for offset := 0; offset < 3; offset++ {
		meta := text.GetStyleAtOffset(nil, offset).Meta
		if meta["foo"] != "bar" || meta["@click"] != "CLICK" {
			t.Fatalf("meta at %d = %v", offset, meta)
		}
	}
	// The caller's meta map is updated in place, as in Python.
	meta := map[string]any{"foo": "bar"}
	core.NewText("x").On(meta, map[string]any{"click": "X"})
	if meta["@click"] != "X" {
		t.Fatalf("meta map was not updated: %v", meta)
	}
	// No meta and no handlers: nothing happens.
	plain := core.NewText("x")
	plain.On(nil)
	if len(plain.Spans()) != 0 {
		t.Fatalf("On(nil) added spans: %s", textTestFormatSpans(plain.Spans()))
	}
}

func TestTextGetStyleAtOffset(t *testing.T) {
	text := core.NewText("Hello World")
	text.Stylize("bold", 6, 11)
	if style := text.GetStyleAtOffset(nil, 0); !style.IsNull() || style.String() != "none" {
		t.Fatalf("style at 0 = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, 6); style.String() != "bold" {
		t.Fatalf("style at 6 = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, -1); style.String() != "bold" {
		t.Fatalf("style at -1 = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, 5); !style.IsNull() {
		t.Fatalf("style at 5 = %s", style.String())
	}

	// Base style is combined with spans in span order.
	text = core.NewText("abc", core.WithTextStyle("red"))
	text.Stylize("bold", 0, 3)
	text.Stylize("italic", 1, 2)
	if style := text.GetStyleAtOffset(nil, 1); style.String() != "bold italic red" {
		t.Fatalf("combined style = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, 0); style.String() != "bold red" {
		t.Fatalf("combined style = %s", style.String())
	}
	// Style values are used as-is.
	text = core.NewText("abc")
	text.Stylize(stylepkg.NewStyle(stylepkg.WithBold(true)), 0, 1)
	if style := text.GetStyleAtOffset(nil, 0); !style.Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Fatalf("style = %s", style.String())
	}
	// Invalid style names fall back to the default (null) style.
	text = core.NewText("abc")
	text.Spans()
	text.SetSpans([]core.Span{{Start: 0, End: 1, Style: "not a valid style"}})
	if style := text.GetStyleAtOffset(nil, 0); !style.IsNull() {
		t.Fatalf("invalid style should fall back to null, got %s", style.String())
	}
	// Short style names resolve like Style.parse.
	text = core.NewText("abc")
	text.Stylize("b", 0, 1)
	if style := text.GetStyleAtOffset(nil, 0); !style.Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Fatalf(`style "b" should equal bold, got %s`, style.String())
	}
}

func TestTextExtendStyle(t *testing.T) {
	text := core.NewText("")
	text.Append("foo", "red")
	text.Append(" ")
	text.Append("bar", "bold")
	text.ExtendStyle(0)
	if text.Plain() != "foo bar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "extend 0", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 7, Style: "bold"}})
	text.ExtendStyle(-1)
	if text.Plain() != "foo bar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "extend -1", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 7, Style: "bold"}})
	text.ExtendStyle(2)
	if text.Plain() != "foo bar  " || text.Len() != 9 {
		t.Fatalf("Plain() = %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "extend 2", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 9, Style: "bold"}})

	// Without spans, trailing spaces are simply appended.
	plain := core.NewText("foo")
	plain.Stylize("red", 0, 3)
	plain.SetSpans(nil)
	plain.ExtendStyle(2)
	if plain.Plain() != "foo  " || len(plain.Spans()) != 0 {
		t.Fatalf("plain extend = %q %s", plain.Plain(), textTestFormatSpans(plain.Spans()))
	}

	// A span that does not reach the end is not extended.
	partial := core.NewText("abc")
	partial.Stylize("red", 0, 1)
	partial.ExtendStyle(2)
	textTestAssertSpans(t, "partial", partial.Spans(), []core.Span{{Start: 0, End: 1, Style: "red"}})
	if partial.Plain() != "abc  " {
		t.Fatalf("Plain() = %q", partial.Plain())
	}
}

func TestTextRemoveSuffix(t *testing.T) {
	text := core.NewText("Hello World")
	text.Stylize("bold")
	text.RemoveSuffix("World")
	if text.Plain() != "Hello " {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "after remove suffix", text.Spans(), []core.Span{{Start: 0, End: 6, Style: "bold"}})
	text.RemoveSuffix("nope")
	if text.Plain() != "Hello " {
		t.Fatalf("Plain() after non-matching suffix = %q", text.Plain())
	}
	unicode := core.NewText("héllo😀")
	unicode.RemoveSuffix("😀")
	if unicode.Plain() != "héllo" {
		t.Fatalf("Plain() = %q", unicode.Plain())
	}
}

func TestTextHighlightRegex(t *testing.T) {
	text := core.NewText("peek-a-boo")
	if count := text.HighlightRegex("NEVER_MATCH", "red"); count != 0 || len(text.Spans()) != 0 {
		t.Fatalf("non-matching: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}
	count := text.HighlightRegex(`[a|e|o]+`, "red")
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}
	textTestAssertSpans(t, "peek-a-boo", text.Spans(), []core.Span{
		{Start: 1, End: 3, Style: "red"},
		{Start: 5, End: 6, Style: "red"},
		{Start: 8, End: 10, Style: "red"},
	})

	text = core.NewText("Ada Lovelace, Alan Turing")
	count = text.HighlightRegex(`(?P<yellow>[A-Za-z]+)[ ]+(?P<red>[A-Za-z]+)(?P<NEVER_MATCH>NEVER_MATCH)*`, nil)
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	textTestAssertSpans(t, "named groups", text.Spans(), []core.Span{
		{Start: 0, End: 3, Style: "yellow"},
		{Start: 4, End: 12, Style: "red"},
		{Start: 14, End: 18, Style: "yellow"},
		{Start: 19, End: 25, Style: "red"},
	})

	// Compiled regexp.
	compiled := regexp.MustCompile(`[a|e|o]+`)
	text = core.NewText("peek-a-boo")
	if count := text.HighlightRegex(compiled, "red"); count != 3 {
		t.Fatalf("compiled count = %d", count)
	}
	textTestAssertSpans(t, "compiled", text.Spans(), []core.Span{
		{Start: 1, End: 3, Style: "red"},
		{Start: 5, End: 6, Style: "red"},
		{Start: 8, End: 10, Style: "red"},
	})

	// Callable style receives the matched text.
	text = core.NewText("Vulnerability CVE-2018-6543 detected")
	count = text.HighlightRegex(`CVE-\d{4}-\d+`, func(match string) geometry.StyleType {
		return "bold yellow link https://cve.mitre.org/cgi-bin/cvekey.cgi?keyword=" + match
	})
	if count != 1 || len(text.Spans()) != 1 {
		t.Fatalf("callable count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}
	span := text.Spans()[0]
	if span.Start != 14 || span.End != 27 {
		t.Fatalf("callable span = %d:%d", span.Start, span.End)
	}
	if span.Style != "bold yellow link https://cve.mitre.org/cgi-bin/cvekey.cgi?keyword=CVE-2018-6543" {
		t.Fatalf("callable span style = %v", span.Style)
	}

	// Callable returning nil adds no span but still counts.
	text = core.NewText("abc")
	count = text.HighlightRegex("b", func(string) geometry.StyleType { return nil })
	if count != 1 || len(text.Spans()) != 0 {
		t.Fatalf("nil callback: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}

	// Empty style string is falsy and adds no whole-match span.
	text = core.NewText("peek-a-boo")
	count = text.HighlightRegex(`Z+`, "")
	if count != 0 || len(text.Spans()) != 0 {
		t.Fatalf("empty style: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}

	// stylePrefix applies to named groups.
	text = core.NewText("Ada Lovelace")
	text.HighlightRegex(`(?P<name>[A-Za-z]+)`, nil, "hl.")
	textTestAssertSpans(t, "stylePrefix", text.Spans(), []core.Span{
		{Start: 0, End: 3, Style: "hl.name"},
		{Start: 4, End: 12, Style: "hl.name"},
	})

	// Offsets are character offsets even with multi-byte text.
	text = core.NewText("éé CVE-2020-1234 ù")
	text.HighlightRegex(`(?P<id>CVE-\d{4}-\d+)`, nil)
	textTestAssertSpans(t, "unicode offsets", text.Spans(), []core.Span{{Start: 3, End: 16, Style: "id"}})
}

func TestTextHighlightWords(t *testing.T) {
	text := core.NewText("Do NOT! touch anything!")
	count := text.HighlightWords([]string{"NOT", "!"}, "red")
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}
	textTestAssertSpans(t, "NOT!", text.Spans(), []core.Span{
		{Start: 3, End: 6, Style: "red"},
		{Start: 6, End: 7, Style: "red"},
		{Start: 22, End: 23, Style: "red"},
	})

	// Regex escaping test.
	text = core.NewText("[o|u]aeiou")
	count = text.HighlightWords([]string{"[a|e|i]", "[o|u]"}, "red")
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	textTestAssertSpans(t, "escaped", text.Spans(), []core.Span{{Start: 0, End: 5, Style: "red"}})

	text = core.NewText("AB Ab aB ab")
	if count := text.HighlightWords([]string{"AB"}, "red"); count != 1 {
		t.Fatalf("case-sensitive count = %d", count)
	}
	textTestAssertSpans(t, "case-sensitive", text.Spans(), []core.Span{{Start: 0, End: 2, Style: "red"}})

	text = core.NewText("AB Ab aB ab")
	if count := text.HighlightWords([]string{"AB"}, "red", false); count != 4 {
		t.Fatalf("case-insensitive count = %d", count)
	}

	// Unicode offsets are character offsets.
	text = core.NewText("é NOT é")
	text.HighlightWords([]string{"NOT"}, "red")
	textTestAssertSpans(t, "unicode", text.Spans(), []core.Span{{Start: 2, End: 5, Style: "red"}})
}

func TestTextRStripAndRStripEnd(t *testing.T) {
	text := core.NewText("Hello, World!    ")
	text.RStrip()
	if text.Plain() != "Hello, World!" || text.Len() != 13 {
		t.Fatalf("RStrip: %q len=%d", text.Plain(), text.Len())
	}
	text = core.NewText("Hello, World!    ")
	text.RStripEnd(14)
	if text.Plain() != "Hello, World! " {
		t.Fatalf("RStripEnd: %q", text.Plain())
	}
	// Nothing removed if the excess is not whitespace.
	text = core.NewText("Hello, World!")
	text.RStripEnd(5)
	if text.Plain() != "Hello, World!" {
		t.Fatalf("RStripEnd non-whitespace: %q", text.Plain())
	}
	// Unicode whitespace (non-breaking space is whitespace in Python's \s).
	text = core.NewText("abc\u00a0\u00a0")
	text.RStripEnd(3)
	if text.Plain() != "abc" {
		t.Fatalf("RStripEnd nbsp: %q", text.Plain())
	}
}

func TestTextSetLength(t *testing.T) {
	text := core.NewText("Hello")
	text.SetLength(5)
	if !text.Equal(core.NewText("Hello")) {
		t.Fatal("SetLength to same length changed text")
	}
	text = core.NewText("Hello")
	text.SetLength(10)
	if text.Plain() != "Hello     " {
		t.Fatalf("SetLength pad: %q", text.Plain())
	}
	text = core.NewText("Hello World")
	text.Stylize("bold", 0, 5)
	text.Stylize("italic", 7, 9)
	text.SetLength(3)
	expected := core.NewText("")
	expected.Append("Hel", "bold")
	if !text.Equal(expected) {
		t.Fatalf("SetLength crop: %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}
}

func TestTextTrimSpans(t *testing.T) {
	text := core.NewText("Hello")
	text.SetSpans([]core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 6, Style: "green"}, {Start: 6, End: 9, Style: "blue"}})
	text.TrimSpans()
	textTestAssertSpans(t, "trim", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 5, Style: "green"}})

	// A span starting exactly at the end is dropped.
	text = core.NewText("abc")
	text.SetSpans([]core.Span{{Start: 3, End: 5, Style: "red"}})
	text.TrimSpans()
	if len(text.Spans()) != 0 {
		t.Fatalf("trim boundary: %s", textTestFormatSpans(text.Spans()))
	}
}

func TestTextPad(t *testing.T) {
	text := core.NewText("foo")
	text.Stylize("red", 0, 1)
	text.Pad(2)
	if text.Plain() != "  foo  " {
		t.Fatalf("Pad: %q", text.Plain())
	}
	textTestAssertSpans(t, "Pad shifts spans", text.Spans(), []core.Span{{Start: 2, End: 3, Style: "red"}})

	text = core.NewText("foo")
	text.PadLeft(3, "X")
	if text.Plain() != "XXXfoo" {
		t.Fatalf("PadLeft: %q", text.Plain())
	}
	text = core.NewText("foo")
	text.PadRight(3, "X")
	if text.Plain() != "fooXXX" {
		t.Fatalf("PadRight: %q", text.Plain())
	}
	// Zero count is a no-op.
	text = core.NewText("foo")
	text.Pad(0)
	text.PadLeft(0)
	text.PadRight(0)
	if text.Plain() != "foo" {
		t.Fatalf("zero pads changed text: %q", text.Plain())
	}
	// Span shifting for pad_left.
	text = core.NewText("foo")
	text.Stylize("bold")
	text.PadLeft(2)
	textTestAssertSpans(t, "PadLeft spans", text.Spans(), []core.Span{{Start: 2, End: 5, Style: "bold"}})
}

func TestTextAlign(t *testing.T) {
	tests := []struct {
		align geometry.AlignMethod
		width int
		want  string
	}{
		{align: geometry.AlignLeft, width: 10, want: "foo       "},
		{align: geometry.AlignRight, width: 10, want: "       foo"},
		{align: geometry.AlignCenter, width: 10, want: "   foo    "},
		{align: geometry.AlignCenter, width: 4, want: "foo "},
		{align: geometry.AlignRight, width: 2, want: "fo"},
		{align: geometry.AlignLeft, width: 3, want: "foo"},
	}
	for _, testCase := range tests {
		text := core.NewText("foo")
		text.Align(testCase.align, testCase.width)
		if text.Plain() != testCase.want {
			t.Fatalf("Align(%s, %d) = %q, want %q", testCase.align, testCase.width, text.Plain(), testCase.want)
		}
	}
	text := core.NewText("foo")
	text.Align(geometry.AlignCenter, 8, ".")
	if text.Plain() != "..foo..." {
		t.Fatalf("Align with character: %q", text.Plain())
	}
	// Truncation honours the text's overflow.
	text = core.NewText("abcdef", core.WithTextOverflow(geometry.OverflowEllipsis))
	text.Align(geometry.AlignLeft, 5)
	if text.Plain() != "abcd…" {
		t.Fatalf("Align ellipsis: %q", text.Plain())
	}
}

func TestTextAppend(t *testing.T) {
	text := core.NewText("foo")
	if got := text.Append("bar"); got != text {
		t.Fatal("Append should return the text for chaining")
	}
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	text.Append(core.NewText("baz", core.WithTextStyle("bold")))
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "append", text.Spans(), []core.Span{{Start: 6, End: 9, Style: "bold"}})

	styled := core.NewText("foo")
	styled.Append("bar", "red")
	textTestAssertSpans(t, "append string style", styled.Spans(), []core.Span{{Start: 3, End: 6, Style: "red"}})

	// Appending empty strings or Texts does nothing.
	empty := core.NewText("x")
	empty.Append("")
	empty.Append(core.NewText(""))
	if empty.Plain() != "x" || len(empty.Spans()) != 0 {
		t.Fatalf("empty append changed text: %q %s", empty.Plain(), textTestFormatSpans(empty.Spans()))
	}
	// Control codes stripped from appended strings.
	ctrl := core.NewText("a")
	ctrl.Append("\r\nb", "red")
	if ctrl.Plain() != "a\nb" {
		t.Fatalf("control strip: %q", ctrl.Plain())
	}
	textTestAssertSpans(t, "control strip spans", ctrl.Spans(), []core.Span{{Start: 1, End: 3, Style: "red"}})

	// Appending a Text value (not pointer) is supported too.
	value := core.NewText("v", core.WithTextStyle("italic"))
	holder := core.NewText("p")
	holder.Append(*value)
	if holder.Plain() != "pv" {
		t.Fatalf("append value plain = %q", holder.Plain())
	}
	textTestAssertSpans(t, "append value", holder.Spans(), []core.Span{{Start: 1, End: 2, Style: "italic"}})
}

func TestTextAppendPanics(t *testing.T) {
	cases := []struct {
		name string
		call func()
	}{
		{
			name: "Text with style",
			call: func() {
				text := core.NewText("foo")
				text.Append(core.NewText("foo"), "bar")
			},
		},
		{
			name: "unsupported type",
			call: func() {
				text := core.NewText("foo")
				text.Append(1)
			},
		},
		{
			name: "nil Text",
			call: func() {
				var nilText *core.Text
				text := core.NewText("foo")
				text.Append(nilText)
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			testCase.call()
		})
	}
	// Empty Text with a style is allowed (Python only validates when len(text)).
	text := core.NewText("foo")
	text.Append(core.NewText(""), "bar")
	if text.Plain() != "foo" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
}

func TestTextAppendSelfRegression(t *testing.T) {
	a := core.NewText("one", core.WithTextStyle("blue"))
	a.Append(a)
	if a.Plain() != "oneone" {
		t.Fatalf("Plain() = %q", a.Plain())
	}
	textTestAssertSpans(t, "self append", a.Spans(), []core.Span{{Start: 3, End: 6, Style: "blue"}, {Start: 6, End: 9, Style: "blue"}})

	b := core.NewText("two", core.WithTextStyle("blue"))
	b.AppendText(b)
	if b.Plain() != "twotwo" {
		t.Fatalf("Plain() = %q", b.Plain())
	}
	textTestAssertSpans(t, "self append text", b.Spans(), []core.Span{{Start: 3, End: 6, Style: "blue"}, {Start: 6, End: 9, Style: "blue"}})

	c := core.NewText("x")
	c.Stylize("bold")
	c.Append(c)
	textTestAssertSpans(t, "self append styled", c.Spans(), []core.Span{{Start: 0, End: 1, Style: "bold"}, {Start: 1, End: 2, Style: "bold"}})
}

func TestTextAppendText(t *testing.T) {
	text := core.NewText("foo")
	text.AppendText(core.NewText("bar", core.WithTextStyle("bold")))
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "append text", text.Spans(), []core.Span{{Start: 3, End: 6, Style: "bold"}})

	// Appending empty styled text adds a zero-length span (as in Python).
	empty := core.NewText("x")
	empty.AppendText(core.NewText("", core.WithTextStyle("red")))
	textTestAssertSpans(t, "empty styled text", empty.Spans(), []core.Span{{Start: 1, End: 1, Style: "red"}})

	// Spans of the appended text are offset.
	source := core.NewText("ab")
	source.Stylize("red", 0, 1)
	target := core.NewText("Z")
	target.AppendText(source)
	textTestAssertSpans(t, "offset spans", target.Spans(), []core.Span{{Start: 1, End: 2, Style: "red"}})
}

func TestTextAppendTokens(t *testing.T) {
	text := core.NewText("")
	result := text.AppendTokens(
		core.TextToken{Text: "hello", Style: "red"},
		core.TextToken{Text: "\r\nworld", Style: "bold"},
		core.TextToken{Text: "!", Style: nil},
	)
	if result != text {
		t.Fatal("AppendTokens should return the text")
	}
	if text.Plain() != "hello\nworld!" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "tokens", text.Spans(), []core.Span{{Start: 0, End: 5, Style: "red"}, {Start: 5, End: 11, Style: "bold"}})

	// Appending tokens to non-empty text offsets spans.
	text = core.NewText("abc", core.WithTextStyle("red"))
	text.Stylize("italic", 0, 1)
	text.AppendTokens(core.TextToken{Text: "de", Style: "blue"})
	if text.Plain() != "abcde" || text.Len() != 5 {
		t.Fatalf("Plain()=%q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "tokens offset", text.Spans(), []core.Span{{Start: 0, End: 1, Style: "italic"}, {Start: 3, End: 5, Style: "blue"}})
}

func TestTextCopyStyles(t *testing.T) {
	source := core.NewText("abc")
	source.Stylize("red", 0, 2)
	target := core.NewText("xyz")
	target.CopyStyles(source)
	textTestAssertSpans(t, "copy styles", target.Spans(), []core.Span{{Start: 0, End: 2, Style: "red"}})
}

func TestTextCopyAndBlankCopy(t *testing.T) {
	text := core.NewText("Hello", core.WithTextStyle("red"), core.WithTextEnd("!"), core.WithTextTabSize(4))
	text.Stylize("bold", 0, 2)
	copied := text.Copy()
	if copied == text {
		t.Fatal("Copy should return a new instance")
	}
	if !copied.Equal(text) {
		t.Fatalf("copy not equal: %q %s", copied.Plain(), textTestFormatSpans(copied.Spans()))
	}
	if copied.Style() != "red" || copied.End() != "!" || copied.TabSize() == nil || *copied.TabSize() != 4 {
		t.Fatalf("copy metadata: style=%v end=%q tab=%v", copied.Style(), copied.End(), copied.TabSize())
	}
	// Mutating the copy does not affect the original.
	copied.Stylize("italic", 0, 1)
	if len(text.Spans()) != 1 {
		t.Fatal("copy shares span storage with original")
	}
	copied.SetPlain("changed")
	if text.Plain() != "Hello" {
		t.Fatal("copy shares text storage with original")
	}

	blank := text.BlankCopy("x")
	if blank.Plain() != "x" || len(blank.Spans()) != 0 {
		t.Fatalf("BlankCopy: %q %s", blank.Plain(), textTestFormatSpans(blank.Spans()))
	}
	if blank.Style() != "red" || blank.End() != "!" || blank.TabSize() == nil || *blank.TabSize() != 4 {
		t.Fatalf("BlankCopy metadata: style=%v end=%q tab=%v", blank.Style(), blank.End(), blank.TabSize())
	}
	if defaultBlank := text.BlankCopy(); defaultBlank.Plain() != "" {
		t.Fatalf("BlankCopy() plain = %q", defaultBlank.Plain())
	}
	// Copy carries justify and overflow too.
	justify := geometry.JustifyCenter
	overflow := geometry.OverflowEllipsis
	meta := core.NewText("m")
	meta.SetJustify(&justify)
	meta.SetOverflow(&overflow)
	meta.SetNoWrap(textTestBoolPtr(true))
	copiedMeta := meta.Copy()
	if copiedMeta.Justify() == nil || *copiedMeta.Justify() != geometry.JustifyCenter ||
		copiedMeta.Overflow() == nil || *copiedMeta.Overflow() != geometry.OverflowEllipsis ||
		copiedMeta.NoWrap() == nil || !*copiedMeta.NoWrap() {
		t.Fatal("Copy did not preserve metadata")
	}
}

func TestTextJoin(t *testing.T) {
	text := core.NewText("bar").Join(core.NewText("foo", core.WithTextStyle("red")), core.NewText("baz", core.WithTextStyle("blue")))
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "join", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 6, End: 9, Style: "blue"}})

	text = core.NewText("-").Join(core.NewText("a"), core.NewText("b"), core.NewText("c"))
	if text.Plain() != "a-b-c" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	if len(text.Spans()) != 0 {
		t.Fatalf("spans = %s", textTestFormatSpans(text.Spans()))
	}

	text = core.NewText("").Join(core.NewText("a"), core.NewText("b"))
	if text.Plain() != "ab" || len(text.Spans()) != 0 {
		t.Fatalf("empty joiner: %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}

	text = core.NewText(",").Join()
	if text.Plain() != "" || text.Len() != 0 || len(text.Spans()) != 0 {
		t.Fatalf("join empty: %q %d %s", text.Plain(), text.Len(), textTestFormatSpans(text.Spans()))
	}

	// The separator's own style and spans are carried into the result.
	separator := core.NewText("|", core.WithTextStyle("bold"))
	separator.Stylize("red", 0, 1)
	joined := separator.Join(core.NewText("a"), core.NewText("b"))
	if joined.Plain() != "a|b" {
		t.Fatalf("Plain() = %q", joined.Plain())
	}
	textTestAssertSpans(t, "separator spans", joined.Spans(), []core.Span{
		{Start: 1, End: 2, Style: "bold"},
		{Start: 1, End: 2, Style: "red"},
	})

	// Joining single line and empty lines.
	single := core.NewText("|").Join(core.NewText("solo"))
	if single.Plain() != "solo" {
		t.Fatalf("single join: %q", single.Plain())
	}
	withEmpty := core.NewText("|").Join(core.NewText(""), core.NewText("b"))
	if withEmpty.Plain() != "|b" {
		t.Fatalf("join with empty first: %q", withEmpty.Plain())
	}
	// Joiner metadata is copied onto the result.
	styledJoiner := core.NewText("\n", core.WithTextStyle("red"), core.WithTextJustify(geometry.JustifyRight), core.WithTextEnd(""), core.WithTextTabSize(2))
	styledJoiner.Stylize("bold", 0, 1)
	result := styledJoiner.Join(core.NewText("a"), core.NewText("b"))
	if result.Plain() != "a\nb" || result.Style() != "red" || result.Justify() == nil || *result.Justify() != geometry.JustifyRight || result.End() != "" || result.TabSize() == nil || *result.TabSize() != 2 {
		t.Fatalf("join metadata: %q style=%v justify=%v end=%q tab=%v", result.Plain(), result.Style(), result.Justify(), result.End(), result.TabSize())
	}
	textTestAssertSpans(t, "joiner spans", result.Spans(), []core.Span{
		{Start: 1, End: 2, Style: "red"},
		{Start: 1, End: 2, Style: "bold"},
	})
}

func TestTextSplit(t *testing.T) {
	text := core.NewText("")
	text.Append("foo", "red")
	text.Append("\n")
	text.Append("bar", "green")
	text.Append("\n")
	split := text.Split("\n")
	if split.Len() != 2 {
		t.Fatalf("split len = %d", split.Len())
	}
	textTestAssertLines(t, "split", split, []textTestExpectedLine{
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []core.Span{{Start: 0, End: 3, Style: "green"}}},
	})

	single := core.NewText("foo").Split("\n")
	if single.Len() != 1 || !single.GetItem(0).Equal(core.NewText("foo")) {
		t.Fatal("split without separator should return a copy")
	}

	styled := core.NewText("Hello\nWorld")
	styled.Stylize("red")
	styled.Stylize("bold", 6)
	textTestAssertLines(t, "split no options", styled.Split("\n"), []textTestExpectedLine{
		{Plain: "Hello", Spans: []core.Span{{Start: 0, End: 5, Style: "red"}}},
		{Plain: "World", Spans: []core.Span{{Start: 0, End: 5, Style: "red"}, {Start: 0, End: 5, Style: "bold"}}},
	})
	textTestAssertLines(t, "split include separator", styled.Split("\n", core.SplitOptions{IncludeSeparator: true}), []textTestExpectedLine{
		{Plain: "Hello\n", Spans: []core.Span{{Start: 0, End: 6, Style: "red"}}},
		{Plain: "World", Spans: []core.Span{{Start: 0, End: 5, Style: "red"}, {Start: 0, End: 5, Style: "bold"}}},
	})

	trailing := core.NewText("")
	trailing.Append("foo\n", "red")
	trailing.Append("bar\n", "green")
	textTestAssertLines(t, "trailing default", trailing.Split("\n"), []textTestExpectedLine{
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []core.Span{{Start: 0, End: 3, Style: "green"}}},
	})
	textTestAssertLines(t, "trailing include sep", trailing.Split("\n", core.SplitOptions{IncludeSeparator: true}), []textTestExpectedLine{
		{Plain: "foo\n", Spans: []core.Span{{Start: 0, End: 4, Style: "red"}}},
		{Plain: "bar\n", Spans: []core.Span{{Start: 0, End: 4, Style: "green"}}},
	})
	textTestAssertLines(t, "trailing allow blank", trailing.Split("\n", core.SplitOptions{AllowBlank: true}), []textTestExpectedLine{
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []core.Span{{Start: 0, End: 3, Style: "green"}}},
		{Plain: "", Spans: nil},
	})
	textTestAssertLines(t, "trailing both", trailing.Split("\n", core.SplitOptions{IncludeSeparator: true, AllowBlank: true}), []textTestExpectedLine{
		{Plain: "foo\n", Spans: []core.Span{{Start: 0, End: 4, Style: "red"}}},
		{Plain: "bar\n", Spans: []core.Span{{Start: 0, End: 4, Style: "green"}}},
		{Plain: "", Spans: nil},
	})
}

func TestTextSplitEdgeCases(t *testing.T) {
	// Only separators.
	lines := core.NewText("\n").Split("\n")
	if lines.Len() != 1 || lines.GetItem(0).Plain() != "" {
		t.Fatalf(`"\n".Split("\n") -> %s`, lines.Repr())
	}
	lines = core.NewText("\n\n").Split("\n")
	if lines.Len() != 2 {
		t.Fatalf(`"\n\n".Split("\n") len = %d`, lines.Len())
	}
	// Multi-character separator.
	lines = core.NewText("a--b--c").Split("--")
	if lines.Len() != 3 || lines.GetItem(0).Plain() != "a" || lines.GetItem(2).Plain() != "c" {
		t.Fatalf("multi-char split: %s", lines.Repr())
	}
	lines = core.NewText("a--b--").Split("--", core.SplitOptions{IncludeSeparator: true})
	if lines.Len() != 2 || lines.GetItem(0).Plain() != "a--" || lines.GetItem(1).Plain() != "b--" {
		t.Fatalf("multi-char include separator: %s", lines.Repr())
	}
	// Unicode separators and spans.
	text := core.NewText("é→ü→ö")
	text.Stylize("red", 2, 3)
	lines = text.Split("→")
	if lines.Len() != 3 || lines.GetItem(0).Plain() != "é" || lines.GetItem(1).Plain() != "ü" || lines.GetItem(2).Plain() != "ö" {
		t.Fatalf("unicode split: %s", lines.Repr())
	}
	textTestAssertSpans(t, "unicode split spans", lines.GetItem(1).Spans(), []core.Span{{Start: 0, End: 1, Style: "red"}})

	// Split copies justify and overflow onto the lines.
	justify := geometry.JustifyCenter
	overflow := geometry.OverflowCrop
	meta := core.NewText("a\nb", core.WithTextStyle("bold"))
	meta.SetJustify(&justify)
	meta.SetOverflow(&overflow)
	copied := meta.Split("\n")
	for _, line := range copied.All() {
		if line.Style() != "bold" || line.Justify() == nil || *line.Justify() != geometry.JustifyCenter ||
			line.Overflow() == nil || *line.Overflow() != geometry.OverflowCrop {
			t.Fatalf("split line metadata: style=%v justify=%v overflow=%v", line.Style(), line.Justify(), line.Overflow())
		}
	}
}

func TestTextSplitLines(t *testing.T) {
	text := core.NewText("one\ntwo\n")
	lines := text.SplitLines(core.SplitOptions{AllowBlank: true})
	if lines.Len() != 3 || lines.GetItem(2).Plain() != "" {
		t.Fatalf("SplitLines: %s", lines.Repr())
	}
	lines = text.SplitLines()
	if lines.Len() != 2 {
		t.Fatalf("SplitLines default: %s", lines.Repr())
	}
}

func TestTextDivide(t *testing.T) {
	lines := core.NewText("foo").Divide()
	if lines.Len() != 1 || !lines.GetItem(0).Equal(core.NewText("foo")) {
		t.Fatal("Divide() should return a single copy")
	}

	text := core.NewText("")
	text.Append("foo", "bold")
	lines = text.Divide(1, 2)
	textTestAssertLines(t, "divide foo", lines, []textTestExpectedLine{
		{Plain: "f", Spans: []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{Plain: "o", Spans: []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{Plain: "o", Spans: []core.Span{{Start: 0, End: 1, Style: "bold"}}},
	})

	text = core.NewText("")
	text.Append("foo", "red")
	text.Append("bar", "green")
	text.Append("baz", "blue")
	textTestAssertLines(t, "divide 8", text.Divide(8), []textTestExpectedLine{
		{Plain: "foobarba", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 6, Style: "green"}, {Start: 6, End: 8, Style: "blue"}}},
		{Plain: "z", Spans: []core.Span{{Start: 0, End: 1, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide 1", text.Divide(1), []textTestExpectedLine{
		{Plain: "f", Spans: []core.Span{{Start: 0, End: 1, Style: "red"}}},
		{Plain: "oobarbaz", Spans: []core.Span{{Start: 0, End: 2, Style: "red"}, {Start: 2, End: 5, Style: "green"}, {Start: 5, End: 8, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide 3", text.Divide(3), []textTestExpectedLine{
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "barbaz", Spans: []core.Span{{Start: 0, End: 3, Style: "green"}, {Start: 3, End: 6, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide boundaries", text.Divide(0, 3, 6, 9), []textTestExpectedLine{
		{Plain: "", Spans: nil},
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []core.Span{{Start: 0, End: 3, Style: "green"}}},
		{Plain: "baz", Spans: []core.Span{{Start: 0, End: 3, Style: "blue"}}},
		{Plain: "", Spans: nil},
	})
	textTestAssertLines(t, "divide duplicate offsets", text.Divide(2, 2, 4), []textTestExpectedLine{
		{Plain: "fo", Spans: []core.Span{{Start: 0, End: 2, Style: "red"}}},
		{Plain: "", Spans: nil},
		{Plain: "ob", Spans: []core.Span{{Start: 0, End: 1, Style: "red"}, {Start: 1, End: 2, Style: "green"}}},
		{Plain: "arbaz", Spans: []core.Span{{Start: 0, End: 2, Style: "green"}, {Start: 2, End: 5, Style: "blue"}}},
	})

	// No spans: simple slices.
	plain := core.NewText("abcdef")
	textTestAssertLines(t, "divide plain", plain.Divide(2, 4), []textTestExpectedLine{
		{Plain: "ab"}, {Plain: "cd"}, {Plain: "ef"},
	})

	// Unicode offsets.
	uni := core.NewText("わさびです")
	uni.Stylize("red", 1, 3)
	textTestAssertLines(t, "divide unicode", uni.Divide(2), []textTestExpectedLine{
		{Plain: "わさ", Spans: []core.Span{{Start: 1, End: 2, Style: "red"}}},
		{Plain: "びです", Spans: []core.Span{{Start: 0, End: 1, Style: "red"}}},
	})
}

func TestTextRightCrop(t *testing.T) {
	text := core.NewText("")
	text.Append("foobar", "red")
	text.RightCrop(3)
	if text.Plain() != "foo" || text.Len() != 3 {
		t.Fatalf("RightCrop: %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "right crop", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}})

	// Default is one character.
	text = core.NewText("abc")
	text.Stylize("bold")
	text.RightCrop()
	if text.Plain() != "ab" || text.Len() != 2 {
		t.Fatalf("RightCrop default: %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "right crop default", text.Spans(), []core.Span{{Start: 0, End: 2, Style: "bold"}})
}

func TestTextWrap(t *testing.T) {
	femaleMechanic := "👩\u200d🔧"
	tests := []struct {
		name  string
		text  string
		width int
		opts  core.WrapOptions
		want  []string
	}{
		{name: "wrap 3", text: "foo bar baz", width: 3, want: []string{"foo", "bar", "baz"}},
		{name: "wrap 4 left", text: "foo bar baz", width: 4, opts: core.WrapOptions{Justify: geometry.JustifyLeft}, want: []string{"foo ", "bar ", "baz "}},
		{name: "wrapped word longer than width", text: "1234 12345678", width: 7, want: []string{"1234 ", "1234567", "8"}},
		{name: "cjk", text: "わさび", width: 4, want: []string{"わさ", "び"}},
		{name: "cjk mid character", text: "わさび", width: 3, want: []string{"わ", "さ", "び"}},
		{name: "cjk mixed", text: "123ありがとうございました", width: 8, want: []string{"123あり", "がとうご", "ざいまし", "た"}},
		{name: "long", text: "abracadabra", width: 4, opts: core.WrapOptions{Justify: geometry.JustifyLeft}, want: []string{"abra", "cada", "bra "}},
		{name: "long multi codepoint", text: strings.Repeat(femaleMechanic, 5), width: 4, opts: core.WrapOptions{Justify: geometry.JustifyLeft}, want: []string{
			strings.Repeat(femaleMechanic, 2),
			strings.Repeat(femaleMechanic, 2),
			femaleMechanic + "  ",
		}},
		{name: "overflow ellipsis", text: "Some more words", width: 4, opts: core.WrapOptions{Overflow: geometry.OverflowEllipsis}, want: []string{"Some", "more", "wor…"}},
		{name: "overflow long", text: strings.Repeat("bigword", 10), width: 4, opts: core.WrapOptions{Overflow: geometry.OverflowEllipsis}, want: []string{"big…"}},
		{name: "long words", text: "XX 12345678912", width: 4, want: []string{"XX ", "1234", "5678", "912"}},
		{name: "long words 2", text: "Hello, World...123", width: 10, want: []string{"Hello, ", "World...12", "3"}},
		{name: "long words followed by other words", text: "123 12345678 123 123", width: 6, want: []string{"123 ", "123456", "78 123", "123"}},
		{name: "long word after full line word", text: "123456 12345678 123 123", width: 6, want: []string{"123456", "123456", "78 123", "123"}},
		{name: "multiple consecutive spaces", text: "123456    12345678 123 123", width: 6, want: []string{"123456", "123456", "78 123", "123"}},
		{name: "multi codepoint", text: strings.Repeat(femaleMechanic, 6) + " " + strings.Repeat(femaleMechanic, 4), width: 12, want: []string{
			strings.Repeat(femaleMechanic, 6),
			strings.Repeat(femaleMechanic, 4),
		}},
		{name: "long words justify left", text: "X 123456789", width: 4, opts: core.WrapOptions{Justify: geometry.JustifyLeft}, want: []string{"X   ", "1234", "5678", "9   "}},
		{name: "leading and trailing whitespace", text: "   123  456 789   ", width: 4, want: []string{"   1", "23  ", "456 ", "789 "}},
		{name: "tabs", text: "foo\tbar", width: 4, opts: core.WrapOptions{Justify: geometry.JustifyLeft}, want: []string{"foo ", "bar "}},
		{name: "center", text: "foo bar baz", width: 10, opts: core.WrapOptions{Justify: geometry.JustifyCenter}, want: []string{" foo bar  ", "   baz    "}},
		{name: "right", text: "foo bar baz", width: 10, opts: core.WrapOptions{Justify: geometry.JustifyRight}, want: []string{"   foo bar", "       baz"}},
		{name: "full", text: "foo bar baz qux", width: 12, opts: core.WrapOptions{Justify: geometry.JustifyFull}, want: []string{"foo bar  baz", "qux"}},
		{name: "full single line", text: " foo  bar ", width: 12, opts: core.WrapOptions{Justify: geometry.JustifyFull}, want: []string{" foo  bar "}},
		{name: "full no padding", text: "foo bar baz", width: 4, opts: core.WrapOptions{Justify: geometry.JustifyFull}, want: []string{"foo", "bar", "baz"}},
		{name: "full exact width", text: "X Y Z W", width: 8, opts: core.WrapOptions{Justify: geometry.JustifyFull}, want: []string{"X Y Z W"}},
		{name: "no wrap crops", text: "hello", width: 3, opts: core.WrapOptions{NoWrap: textTestBoolPtr(true)}, want: []string{"hel"}},
		{name: "no wrap ellipsis", text: "hello", width: 3, opts: core.WrapOptions{NoWrap: textTestBoolPtr(true), Overflow: geometry.OverflowEllipsis}, want: []string{"he…"}},
		{name: "overflow ignore", text: "hello", width: 3, opts: core.WrapOptions{Overflow: geometry.OverflowIgnore}, want: []string{"hello"}},
		{name: "no wrap overflow ignore", text: "hello world", width: 3, opts: core.WrapOptions{NoWrap: textTestBoolPtr(true), Overflow: geometry.OverflowIgnore}, want: []string{"hello world"}},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			lines := core.NewText(testCase.text).Wrap(nil, testCase.width, testCase.opts)
			if lines.Len() != len(testCase.want) {
				plains := make([]string, lines.Len())
				for index, line := range lines.All() {
					plains[index] = line.Plain()
				}
				t.Fatalf("got %d lines %q, want %q", lines.Len(), plains, testCase.want)
			}
			for index, want := range testCase.want {
				if got := lines.GetItem(index).Plain(); got != want {
					t.Fatalf("line %d = %q, want %q", index, got, want)
				}
			}
		})
	}
}

func TestTextWrapUsesTextSettings(t *testing.T) {
	text := core.NewText("foo bar baz")
	text.SetJustify(justifyPtrForTextTest(geometry.JustifyLeft))
	lines := text.Wrap(nil, 4)
	want := []string{"foo ", "bar ", "baz "}
	for index, expected := range want {
		if got := lines.GetItem(index).Plain(); got != expected {
			t.Fatalf("line %d = %q, want %q", index, got, expected)
		}
	}

	// Options override the text's justify.
	center := core.NewText("foo bar baz")
	center.SetJustify(justifyPtrForTextTest(geometry.JustifyCenter))
	lines = center.Wrap(nil, 10, core.WrapOptions{Justify: geometry.JustifyRight})
	if lines.GetItem(0).Plain() != "   foo bar" {
		t.Fatalf("option justify did not override text justify: %q", lines.GetItem(0).Plain())
	}

	// overflow from the text is used when no option is given.
	ellipsis := core.NewText("Some more words", core.WithTextOverflow(geometry.OverflowEllipsis))
	lines = ellipsis.Wrap(nil, 4)
	if lines.GetItem(2).Plain() != "wor…" {
		t.Fatalf("text overflow: %q", lines.GetItem(2).Plain())
	}

	// tab size from the text is only used via explicit ExpandTabs; Wrap takes
	// the tab size option (default 8).
	tabbed := core.NewText("a\tb")
	lines = tabbed.Wrap(nil, 4, core.WrapOptions{TabSize: 4})
	if lines.GetItem(0).Plain() != "a   " || lines.GetItem(1).Plain() != "b" {
		t.Fatalf("tab size option: %q", lines.GetItem(0).Plain())
	}
	lines = core.NewText("a\tb").Wrap(nil, 10)
	if lines.GetItem(0).Plain() != "a       b" {
		t.Fatalf("default tab size: %q", lines.GetItem(0).Plain())
	}
}

func TestTextWrapSpans(t *testing.T) {
	text := core.NewText("foo bar baz")
	text.SetStyle("b")
	lines := text.Wrap(nil, 4, core.WrapOptions{Justify: geometry.JustifyFull})
	textTestAssertLines(t, "wrap styled full", lines, []textTestExpectedLine{
		{Plain: "foo", Spans: []core.Span{{Start: 0, End: 3, Style: "b"}}},
		{Plain: "bar", Spans: []core.Span{{Start: 0, End: 3, Style: "b"}}},
		{Plain: "baz"},
	})

	// Spans survive wrapping.
	spanned := core.NewText("hello world")
	spanned.Stylize("bold", 0, 5)
	lines = spanned.Wrap(nil, 7)
	textTestAssertLines(t, "wrap spans", lines, []textTestExpectedLine{
		{Plain: "hello ", Spans: []core.Span{{Start: 0, End: 5, Style: "bold"}}},
		{Plain: "world"},
	})

	// Styled text wrapping with full justification: the space style matches
	// the surrounding words when they agree, otherwise the line's style.
	mixed := core.NewText("")
	mixed.Append("foo", "red")
	mixed.Append(" bar", "blue")
	mixed.Append(" baz", "red")
	// With a single line, full justification skips the only line.
	lines = mixed.Wrap(nil, 13, core.WrapOptions{Justify: geometry.JustifyFull})
	textTestAssertLines(t, "wrap mixed single line", lines, []textTestExpectedLine{
		{Plain: "foo bar baz", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 7, Style: "blue"}, {Start: 7, End: 11, Style: "red"}}},
	})
	// With multiple lines, the first line is fully justified.
	lines = mixed.Wrap(nil, 8, core.WrapOptions{Justify: geometry.JustifyFull})
	textTestAssertLines(t, "wrap mixed full", lines, []textTestExpectedLine{
		{Plain: "foo  bar", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 5, End: 8, Style: "blue"}}},
		{Plain: "baz", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
	})
}

func TestTextFit(t *testing.T) {
	text := core.NewText("Hello\nWorld")
	lines := text.Fit(3)
	textTestAssertLines(t, "fit", lines, []textTestExpectedLine{
		{Plain: "Hel"}, {Plain: "Wor"},
	})
	// Short lines are padded.
	short := core.NewText("ab\ncde")
	lines = short.Fit(5)
	textTestAssertLines(t, "fit pad", lines, []textTestExpectedLine{
		{Plain: "ab   "}, {Plain: "cde  "},
	})
	// Trailing newline does not add an extra line (split drops blanks).
	lines = core.NewText("a\n").Fit(2)
	if lines.Len() != 1 || lines.GetItem(0).Plain() != "a " {
		t.Fatalf("fit trailing newline: %s", lines.Repr())
	}
}

func TestTextExpandTabs(t *testing.T) {
	tests := []struct {
		text string
		size int
		want string
	}{
		{text: "\tHello\tWorld", size: 8, want: "        Hello   World"},
		{text: "\tHello\tWorld", size: 4, want: "    Hello   World"},
		{text: ".\t..\t...\t....\t", size: 4, want: ".   ..  ... ....    "},
		{text: "No Tabs", size: 4, want: "No Tabs"},
		{text: "", size: 4, want: ""},
		{text: "\t", size: 4, want: "    "},
		{text: "\tbar", size: 4, want: "    bar"},
		{text: "foo\tbar", size: 4, want: "foo bar"},
		{text: "foo\nbar\nbaz", size: 4, want: "foo\nbar\nbaz"},
	}
	for _, testCase := range tests {
		text := core.NewText(testCase.text, core.WithTextTabSize(testCase.size))
		text.ExpandTabs()
		if text.Plain() != testCase.want {
			t.Fatalf("ExpandTabs(%q, %d) = %q, want %q", testCase.text, testCase.size, text.Plain(), testCase.want)
		}
	}
	// Explicit tab size overrides the text's setting.
	text := core.NewText("\tHello\tWorld", core.WithTextTabSize(8))
	text.ExpandTabs(4)
	if text.Plain() != "    Hello   World" {
		t.Fatalf("explicit tab size: %q", text.Plain())
	}
	// Without any tab size, 8 is used.
	text = core.NewText("\tx")
	text.ExpandTabs()
	if text.Plain() != "        x" {
		t.Fatalf("default tab size: %q", text.Plain())
	}
	// Style is untouched when there are no tabs.
	styled := core.NewText("No Tabs", core.WithTextStyle("bold"))
	styled.ExpandTabs()
	if styled.Plain() != "No Tabs" || styled.Style() != "bold" {
		t.Fatalf("no tabs: %q style=%v", styled.Plain(), styled.Style())
	}
}

func TestTextExpandTabsSpans(t *testing.T) {
	tests := []struct {
		name  string
		text  *core.Text
		size  int
		want  string
		spans []core.Span
	}{
		{
			name:  "bold foo tab bar",
			text:  styleTextForTabsTest("bold", "foo\tbar"),
			size:  4,
			want:  "foo bar",
			spans: []core.Span{{Start: 0, End: 4, Style: "bold"}, {Start: 4, End: 7, Style: "bold"}},
		},
		{
			name:  "bold tab bar",
			text:  styleTextForTabsTest("bold", "\tbar"),
			size:  4,
			want:  "    bar",
			spans: []core.Span{{Start: 0, End: 4, Style: "bold"}, {Start: 4, End: 7, Style: "bold"}},
		},
		{
			name:  "bold x tab y",
			text:  styleTextForTabsTest("bold", "X\tY"),
			size:  8,
			want:  "X       Y",
			spans: []core.Span{{Start: 0, End: 8, Style: "bold"}, {Start: 8, End: 9, Style: "bold"}},
		},
		{
			name:  "emoji tab",
			text:  styleTextForTabsTest("bold", "💩\t💩"),
			size:  8,
			want:  "💩      💩",
			spans: []core.Span{{Start: 0, End: 7, Style: "bold"}, {Start: 7, End: 8, Style: "bold"}},
		},
		{
			name:  "emoji x4 tab",
			text:  styleTextForTabsTest("bold", "💩💩💩💩\t💩"),
			size:  8,
			want:  "💩💩💩💩        💩",
			spans: []core.Span{{Start: 0, End: 12, Style: "bold"}, {Start: 12, End: 13, Style: "bold"}},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			testCase.text.ExpandTabs(testCase.size)
			if testCase.text.Plain() != testCase.want {
				t.Fatalf("Plain() = %q, want %q", testCase.text.Plain(), testCase.want)
			}
			textTestAssertSpans(t, testCase.name, testCase.text.Spans(), testCase.spans)
		})
	}

	// Multiple spans across lines (upstream case).
	multi := core.NewText("")
	multi.Append("foo\tbar\n", "red")
	multi.Append("egg\tbaz", "green")
	multi.ExpandTabs(8)
	if multi.Plain() != "foo     bar\negg     baz" {
		t.Fatalf("Plain() = %q", multi.Plain())
	}
	textTestAssertSpans(t, "multi span", multi.Spans(), []core.Span{
		{Start: 0, End: 8, Style: "red"},
		{Start: 8, End: 12, Style: "red"},
		{Start: 12, End: 20, Style: "green"},
		{Start: 20, End: 23, Style: "green"},
	})

	// A span starting after the tab is preserved.
	after := core.NewText("\tbar")
	after.Stylize("bold", 1, 4)
	after.ExpandTabs(4)
	if after.Plain() != "    bar" {
		t.Fatalf("Plain() = %q", after.Plain())
	}
	textTestAssertSpans(t, "span after tab", after.Spans(), []core.Span{{Start: 4, End: 7, Style: "bold"}})
}

func styleTextForTabsTest(style, text string) *core.Text {
	result := core.NewText(text)
	result.Stylize(style)
	return result
}

func TestTextTruncate(t *testing.T) {
	tests := []struct {
		input    string
		width    int
		overflow geometry.OverflowMethod
		want     string
	}{
		{input: "Hello", width: 10, want: "Hello"},
		{input: "Hello", width: 5, want: "Hello"},
		{input: "Hello", width: 4, overflow: geometry.OverflowEllipsis, want: "Hel…"},
		{input: "Hello", width: 3, overflow: geometry.OverflowEllipsis, want: "He…"},
		{input: "Hello", width: 2, overflow: geometry.OverflowEllipsis, want: "H…"},
		{input: "Hello", width: 1, overflow: geometry.OverflowEllipsis, want: "…"},
		{input: "Hello", width: 4, want: "Hell"},
		{input: "Hello", width: 3, overflow: geometry.OverflowIgnore, want: "Hello"},
	}
	for _, testCase := range tests {
		text := core.NewText(testCase.input)
		text.Truncate(testCase.width, core.TruncateOptions{Overflow: testCase.overflow})
		if text.Plain() != testCase.want {
			t.Fatalf("Truncate(%q, %d, %q) = %q, want %q", testCase.input, testCase.width, testCase.overflow, text.Plain(), testCase.want)
		}
	}
}

func TestTextTruncatePad(t *testing.T) {
	tests := []struct {
		input string
		width int
		ov    geometry.OverflowMethod
		want  string
	}{
		{input: "Hello", width: 5, ov: geometry.OverflowEllipsis, want: "Hello"},
		{input: "Hello", width: 10, ov: geometry.OverflowEllipsis, want: "Hello     "},
		{input: "Hello", width: 3, ov: geometry.OverflowEllipsis, want: "He…"},
		{input: "Hello", width: 3, want: "Hel"},
		{input: "hello", width: 3, ov: geometry.OverflowIgnore, want: "hello"},
	}
	for _, testCase := range tests {
		text := core.NewText(testCase.input)
		text.Truncate(testCase.width, core.TruncateOptions{Overflow: testCase.ov, Pad: true})
		if text.Plain() != testCase.want {
			t.Fatalf("Truncate pad(%q, %d, %q) = %q, want %q", testCase.input, testCase.width, testCase.ov, text.Plain(), testCase.want)
		}
	}
}

func TestTextTruncateSpans(t *testing.T) {
	text := core.NewText("Hello World")
	text.Stylize("bold", 0, 5)
	text.Truncate(3, core.TruncateOptions{Overflow: geometry.OverflowEllipsis})
	if text.Plain() != "He…" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "truncate spans", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "bold"}})

	// The text's own overflow is used when no option is supplied.
	ellipsis := core.NewText("Hello", core.WithTextOverflow(geometry.OverflowEllipsis))
	ellipsis.Truncate(4)
	if ellipsis.Plain() != "Hel…" {
		t.Fatalf("text overflow: %q", ellipsis.Plain())
	}
	// Ignore overflow leaves the text alone even when padding is requested.
	ignore := core.NewText("Hello", core.WithTextOverflow(geometry.OverflowIgnore))
	ignore.Truncate(3, core.TruncateOptions{Pad: true})
	if ignore.Plain() != "Hello" {
		t.Fatalf("ignore overflow: %q", ignore.Plain())
	}
}

func TestTextDetectIndentation(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{text: "foo\n    bar\n    ", want: 4},
		{text: "foo\n    bar\n      baz\n    ", want: 2},
		{text: "", want: 1},
		{text: " ", want: 1},
		{text: "a\n b", want: 1},
		{text: "\ta\n\tb", want: 1},
		{text: "  a\n    b", want: 2},
		{text: " no newline", want: 1},
	}
	for _, testCase := range tests {
		if got := core.NewText(testCase.text).DetectIndentation(); got != testCase.want {
			t.Fatalf("DetectIndentation(%q) = %d, want %d", testCase.text, got, testCase.want)
		}
	}
}

func TestTextWithIndentGuides(t *testing.T) {
	source := "for a in range(10):\n    print(a)\n\nfoo = [\n    1,\n    {\n        2\n    }\n]\n\n"
	result := core.NewText(source).WithIndentGuides()
	want := "for a in range(10):\n│   print(a)\n\nfoo = [\n│   1,\n│   {\n│   │   2\n│   }\n]\n\n"
	if result.Plain() != want {
		t.Fatalf("WithIndentGuides plain = %q, want %q", result.Plain(), want)
	}
	// Original untouched.
	if core.NewText(source).Plain() == result.Plain() {
		t.Fatal("source text should not be modified")
	}
	// Explicit options.
	custom := core.NewText(source).WithIndentGuides(core.IndentGuidesOptions{
		IndentSize: textTestIntPtr(4),
		Character:  ".",
		Style:      "red",
	})
	wantCustom := "for a in range(10):\n.   print(a)\n\nfoo = [\n.   1,\n.   {\n.   .   2\n.   }\n]\n\n"
	if custom.Plain() != wantCustom {
		t.Fatalf("custom guides plain = %q, want %q", custom.Plain(), wantCustom)
	}
	// Guide spans are styled.
	foundGuide := false
	for _, span := range custom.Spans() {
		if span.Style == "red" && span.End > span.Start {
			foundGuide = true
		}
	}
	if !foundGuide {
		t.Fatalf("expected red guide spans, got %s", textTestFormatSpans(custom.Spans()))
	}
	// Tabs are expanded before guides are added.
	tabbed := core.NewText("a\n\tb")
	guided := tabbed.WithIndentGuides(core.IndentGuidesOptions{IndentSize: textTestIntPtr(4)})
	if guided.Plain() != "a\n│   │   b" {
		t.Fatalf("tabbed guides = %q", guided.Plain())
	}
}

func TestTextGetItemAndSlice(t *testing.T) {
	text := core.NewText("")
	text.Append("foo ")
	text.Stylize("red")
	text.Append("bar")
	text.Stylize("bold", 4, 7)

	first := text.GetItem(0)
	if first.Plain() != "f" || first.End() != "" {
		t.Fatalf("GetItem(0) = %q end=%q", first.Plain(), first.End())
	}
	textTestAssertSpans(t, "GetItem(0)", first.Spans(), []core.Span{{Start: 0, End: 1, Style: "red"}})

	fourth := text.GetItem(4)
	if fourth.Plain() != "b" {
		t.Fatalf("GetItem(4) = %q", fourth.Plain())
	}
	textTestAssertSpans(t, "GetItem(4)", fourth.Spans(), []core.Span{{Start: 0, End: 1, Style: "bold"}})

	// Python quirk: negative indexes return the character without spans.
	last := text.GetItem(-1)
	if last.Plain() != "r" || len(last.Spans()) != 0 {
		t.Fatalf("GetItem(-1) = %q %s", last.Plain(), textTestFormatSpans(last.Spans()))
	}
	if alias := text.Index(4); !alias.Equal(fourth) {
		t.Fatal("Index should alias GetItem")
	}

	slices := []struct {
		start, stop int
		plain       string
		spans       []core.Span
	}{
		{start: 0, stop: 3, plain: "foo", spans: []core.Span{{Start: 0, End: 3, Style: "red"}}},
		{start: 0, stop: 4, plain: "foo ", spans: []core.Span{{Start: 0, End: 4, Style: "red"}}},
		{start: 0, stop: 5, plain: "foo b", spans: []core.Span{{Start: 0, End: 4, Style: "red"}, {Start: 4, End: 5, Style: "bold"}}},
		{start: 4, stop: 7, plain: "bar", spans: []core.Span{{Start: 0, End: 3, Style: "bold"}}},
		{start: 4, stop: 100, plain: "bar", spans: []core.Span{{Start: 0, End: 3, Style: "bold"}}},
		{start: -2, stop: 100, plain: "ar", spans: []core.Span{{Start: 0, End: 2, Style: "bold"}}},
		{start: 4, stop: 2, plain: "", spans: nil},
		{start: 2, stop: 4, plain: "o ", spans: []core.Span{{Start: 0, End: 2, Style: "red"}}},
		{start: 0, stop: 0, plain: "", spans: nil},
		{start: 10, stop: 20, plain: "", spans: nil},
	}
	for _, testCase := range slices {
		got := text.GetItemSlice(testCase.start, testCase.stop)
		if got.Plain() != testCase.plain {
			t.Fatalf("GetItemSlice(%d, %d) = %q, want %q", testCase.start, testCase.stop, got.Plain(), testCase.plain)
		}
		textTestAssertSpans(t, fmt.Sprintf("slice(%d,%d)", testCase.start, testCase.stop), got.Spans(), testCase.spans)
		if got.End() != "\n" {
			t.Fatalf("slice end = %q, want newline", got.End())
		}
	}
	if got := text.Slice(0, 3); got.Plain() != "foo" {
		t.Fatalf("Slice = %q", got.Plain())
	}

	// Step != 1 is unsupported.
	if _, err := text.GetItemStep(0, 3, 2); err == nil || err.Error() != "slices with step!=1 are not supported" {
		t.Fatalf("GetItemStep error = %v", err)
	}
	if got, err := text.GetItemStep(0, 3, 1); err != nil || got.Plain() != "foo" {
		t.Fatalf("GetItemStep step 1 = %v, %v", got, err)
	}
}

func TestTextGetItemPanics(t *testing.T) {
	text := core.NewText("abc")
	for _, index := range []int{3, -4, 100} {
		index := index
		t.Run(fmt.Sprintf("index %d", index), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			text.GetItem(index)
		})
	}
}

func TestTextMarkup(t *testing.T) {
	if got := core.NewText("").Markup(); got != "" {
		t.Fatalf("empty markup = %q", got)
	}
	if got := core.NewText("foo").Markup(); got != "foo" {
		t.Fatalf("markup = %q", got)
	}
	if got := core.NewText("foo", core.WithTextStyle("bold")).Markup(); got != "[bold]foo[/bold]" {
		t.Fatalf("markup = %q", got)
	}
	styled := core.NewText("foo bar")
	styled.Stylize("red", 4, 7)
	styled.SetStyle("bold")
	if got := styled.Markup(); got != "[bold]foo [red]bar[/red][/bold]" {
		t.Fatalf("markup = %q", got)
	}
	if got := core.NewText("[bold]foo").Markup(); got != `\[bold]foo` {
		t.Fatalf("markup = %q", got)
	}
	if got := core.NewText("foo [red]bar[/red]").Markup(); got != `foo \[red]bar\[/red]` {
		t.Fatalf("markup = %q", got)
	}
	if got := core.NewText(`a\\[bold]x`).Markup(); got != `a\\\\\[bold]x` {
		t.Fatalf("markup = %q", got)
	}
	if got := core.NewText("trailing\\").Markup(); got != `trailing\\` {
		t.Fatalf("markup trailing backslash = %q", got)
	}
	// Style values are rendered with their style definition.
	fromStyle := core.NewText("x")
	fromStyle.Stylize(stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red")))
	if got := fromStyle.Markup(); got != "[bold red]x[/bold red]" {
		t.Fatalf("markup with Style = %q", got)
	}
	// Overlapping spans close in insertion order.
	overlap := core.NewText("abc")
	overlap.Stylize("bold", 0, 2)
	overlap.Stylize("italic", 1, 3)
	if got := overlap.Markup(); got != "[bold]a[italic]b[/bold]c[/italic]" {
		t.Fatalf("overlap markup = %q", got)
	}
}

func TestTextRenderSegments(t *testing.T) {
	text := core.NewText("foo bar")
	text.Stylize("red", 0, 3)
	segments := text.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "render.0", segments[0], "foo", textTestStylePtr(stylepkg.NewStyle(stylepkg.WithColor("red"))))
	textTestAssertSegment(t, "render.1", segments[1], " bar", textTestStylePtr(stylepkg.NullStyle()))

	segments = text.RenderSegments(nil, "\n")
	if len(segments) != 3 {
		t.Fatalf("segments with end = %v", segments)
	}
	textTestAssertSegment(t, "render end", segments[2], "\n", nil)

	// No spans: a single unstyled segment.
	plain := core.NewText("foo bar baz")
	segments = plain.RenderSegments(nil)
	if len(segments) != 1 {
		t.Fatalf("plain segments = %v", segments)
	}
	textTestAssertSegment(t, "plain", segments[0], "foo bar baz", nil)
	segments = plain.RenderSegments(nil, "x")
	if len(segments) != 2 {
		t.Fatalf("plain segments with end = %v", segments)
	}
	textTestAssertSegment(t, "plain end", segments[1], "x", nil)

	// Empty text: rendered as one empty segment (or just the end).
	segments = core.NewText("").RenderSegments(nil)
	if len(segments) != 1 || segments[0].Text != "" || segments[0].Style != nil {
		t.Fatalf("empty segments = %v", segments)
	}
	segments = core.NewText("").RenderSegments(nil, "x")
	if len(segments) != 2 {
		t.Fatalf("empty segments with end = %v", segments)
	}
	textTestAssertSegment(t, "empty end", segments[1], "x", nil)

	// Overlapping spans combine styles.
	overlap := core.NewText("abc", core.WithTextSpans(
		core.Span{Start: 0, End: 1, Style: "red"},
		core.Span{Start: 0, End: 2, Style: "bold"},
		core.Span{Start: 1, End: 3, Style: "italic"},
	))
	segments = overlap.RenderSegments(nil)
	if len(segments) != 3 {
		t.Fatalf("overlap segments = %v", segments)
	}
	textTestAssertSegment(t, "overlap 0", segments[0], "a", textTestStylePtr(stylepkg.MustParseStyle("bold red")))
	textTestAssertSegment(t, "overlap 1", segments[1], "b", textTestStylePtr(stylepkg.MustParseStyle("bold italic")))
	textTestAssertSegment(t, "overlap 2", segments[2], "c", textTestStylePtr(stylepkg.MustParseStyle("italic")))

	// Without spans the base style is not applied (matching Python's early
	// return in Text.render); with spans it combines with the span styles.
	base := core.NewText("foo bar")
	base.SetStyle(stylepkg.MustParseStyle("bold"))
	segments = base.RenderSegments(nil)
	if len(segments) != 1 || segments[0].Style != nil {
		t.Fatalf("base style without spans = %v", segments)
	}
	base.Stylize("italic", 0, 1)
	segments = base.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("base style segments = %v", segments)
	}
	textTestAssertSegment(t, "base style 0", segments[0], "f", textTestStylePtr(stylepkg.MustParseStyle("bold italic")))
	textTestAssertSegment(t, "base style 1", segments[1], "oo bar", textTestStylePtr(stylepkg.MustParseStyle("bold")))

	// Null style string renders as null style (not nil), one segment per
	// span boundary.
	nullStyled := core.NewText("ab")
	nullStyled.Stylize("none", 0, 1)
	segments = nullStyled.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("null style segments = %v", segments)
	}
	textTestAssertSegment(t, "null style a", segments[0], "a", textTestStylePtr(stylepkg.NullStyle()))
	textTestAssertSegment(t, "null style b", segments[1], "b", textTestStylePtr(stylepkg.NullStyle()))

	// Spans with invalid style strings fall back to the null style.
	invalid := core.NewText("ab")
	invalid.SetSpans([]core.Span{{Start: 0, End: 1, Style: "not-a-style"}})
	segments = invalid.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("invalid style segments = %v", segments)
	}
	textTestAssertSegment(t, "invalid style a", segments[0], "a", textTestStylePtr(stylepkg.NullStyle()))
}

func textTestConsoleOptions(width int) geometry.ConsoleOptions {
	return geometry.ConsoleOptions{Size: geometry.Size{Width: width, Height: 25}, MinWidth: 1, MaxWidth: width, IsTerminal: true, Encoding: "utf-8", MaxHeight: 25}
}

func textTestRenderSimple(t *testing.T, text *core.Text, options geometry.ConsoleOptions) []core.Segment {
	t.Helper()
	return text.Render(nil, options)
}

func TestTextRender(t *testing.T) {
	tests := []struct {
		name    string
		text    *core.Text
		width   int
		justify *geometry.JustifyMethod
		over    *geometry.OverflowMethod
		noWrap  *bool
		want    string
	}{
		{name: "fold", text: core.NewText("hello world"), width: 5, want: "hello\nworld\n"},
		{name: "center text setting", text: func() *core.Text {
			txt := core.NewText("hello world")
			txt.SetJustify(justifyPtrForTextTest(geometry.JustifyCenter))
			return txt
		}(), width: 10, want: "  hello   \n  world   \n"},
		{name: "full text setting", text: func() *core.Text {
			txt := core.NewText("foo bar baz")
			txt.SetJustify(justifyPtrForTextTest(geometry.JustifyFull))
			return txt
		}(), width: 8, want: "foo  bar\nbaz\n"},
		{name: "no wrap option", text: core.NewText("hello world"), width: 5, noWrap: textTestBoolPtr(true), want: "hello\n"},
		{name: "no wrap ellipsis", text: core.NewText("hello world"), width: 5, noWrap: textTestBoolPtr(true), over: textOverflowPtrForTest(geometry.OverflowEllipsis), want: "hell…\n"},
		{name: "overflow option", text: core.NewText("hello world"), width: 5, over: textOverflowPtrForTest(geometry.OverflowEllipsis), want: "hello\nworld\n"},
		{name: "tabs default", text: core.NewText("hello\tworld"), width: 20, want: "hello   world\n"},
		{name: "tabs text size", text: core.NewText("hello\tworld", core.WithTextTabSize(4)), width: 20, want: "hello   world\n"},
		{name: "multi lines", text: core.NewText("foo\nbar"), width: 80, want: "foo\nbar\n"},
		{name: "empty end", text: core.NewText("foo", core.WithTextEnd("")), width: 80, want: "foo"},
		{name: "option justify", text: core.NewText("foo"), width: 10, justify: justifyPtrForTextTest(geometry.JustifyCenter), want: "   foo    \n"},
		{name: "text justify wins", text: func() *core.Text {
			txt := core.NewText("foo")
			txt.SetJustify(justifyPtrForTextTest(geometry.JustifyRight))
			return txt
		}(), width: 10, justify: justifyPtrForTextTest(geometry.JustifyCenter), want: "       foo\n"},
		{name: "text overflow", text: core.NewText("foo bar baz", core.WithTextOverflow(geometry.OverflowEllipsis)), width: 8, want: "foo bar \nbaz\n"},
		{name: "cjk", text: core.NewText("わさび"), width: 4, want: "わさ\nび\n"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			options := textTestConsoleOptions(testCase.width)
			options.Justify = testCase.justify
			options.Overflow = testCase.over
			options.NoWrap = testCase.noWrap
			segments := textTestRenderSimple(t, testCase.text, options)
			got := ""
			for _, segment := range segments {
				got += segment.Text
			}
			if got != testCase.want {
				t.Fatalf("rendered %q, want %q", got, testCase.want)
			}
		})
	}
}

func textOverflowPtrForTest(value geometry.OverflowMethod) *geometry.OverflowMethod { return &value }

func justifyPtrForTextTest(value geometry.JustifyMethod) *geometry.JustifyMethod { return &value }

func TestTextRenderStyledSegments(t *testing.T) {
	// Style spans across wrapped lines: the newline between lines carries the
	// null style, the trailing end newline is unstyled (nil).
	text := core.NewText("hello")
	text.Stylize("bold", 0, 5)
	segments := text.Render(nil, textTestConsoleOptions(3))
	if len(segments) != 4 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "styled line 1", segments[0], "hel", textTestStylePtr(stylepkg.MustParseStyle("bold")))
	textTestAssertSegment(t, "styled newline", segments[1], "\n", textTestStylePtr(stylepkg.NullStyle()))
	textTestAssertSegment(t, "styled line 2", segments[2], "lo", textTestStylePtr(stylepkg.MustParseStyle("bold")))
	textTestAssertSegment(t, "styled end", segments[3], "\n", nil)

	// Base style only.
	styled := core.NewText(" hello world ", core.WithTextStyle("white on blue"))
	segments = styled.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 2 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "base style seg", segments[0], " hello world ", textTestStylePtr(stylepkg.MustParseStyle("white on blue")))
	textTestAssertSegment(t, "base style end", segments[1], "\n", nil)

	// Text with empty end and spans.
	emptyEnd := core.NewText("Hello", core.WithTextEnd(""))
	emptyEnd.Stylize("bold")
	segments = emptyEnd.Render(nil, textTestConsoleOptions(10))
	if len(segments) != 1 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "empty end", segments[0], "Hello", textTestStylePtr(stylepkg.MustParseStyle("bold")))

	// Full justification with mixed styles.
	full := core.NewText("foo bar baz")
	full.SetJustify(justifyPtrForTextTest(geometry.JustifyFull))
	segments = full.Render(nil, textTestConsoleOptions(20))
	if len(segments) != 2 {
		t.Fatalf("full justify single line segments = %v", segments)
	}
	textTestAssertSegment(t, "full justify line", segments[0], "foo bar baz", nil)
	textTestAssertSegment(t, "full justify end", segments[1], "\n", nil)
}

func TestTextMeasure(t *testing.T) {
	measurement := core.NewText("Hello World!\nfoobarbaz").Measure(nil, geometry.ConsoleOptions{})
	if measurement.Minimum != 9 || measurement.Maximum != 12 {
		t.Fatalf("measurement = %+v, want 9,12", measurement)
	}
	measurement = core.NewText(" "+"\n"+"  "+"\n"+"   ").Measure(nil, geometry.ConsoleOptions{})
	if measurement.Minimum != 3 || measurement.Maximum != 3 {
		t.Fatalf("measurement = %+v, want 3,3", measurement)
	}
	measurement = core.NewText("").Measure(nil, geometry.ConsoleOptions{})
	if measurement.Minimum != 0 || measurement.Maximum != 0 {
		t.Fatalf("empty measurement = %+v", measurement)
	}
	measurement = core.NewText("wide  words").Measure(nil, geometry.ConsoleOptions{})
	if measurement.Minimum != 5 || measurement.Maximum != 11 {
		t.Fatalf("measurement = %+v, want 5,11", measurement)
	}
}

func TestTextStyledAndAssemble(t *testing.T) {
	styled := core.TextStyled("foo", "bold red")
	if styled.Style() != "" || styled.Plain() != "foo" {
		t.Fatalf("style=%v plain=%q", styled.Style(), styled.Plain())
	}
	textTestAssertSpans(t, "styled", styled.Spans(), []core.Span{{Start: 0, End: 3, Style: "bold red"}})

	styledWithOptions := core.TextStyled("foo", "bold", core.WithTextJustify(geometry.JustifyCenter), core.WithTextOverflow(geometry.OverflowCrop))
	if styledWithOptions.Justify() == nil || *styledWithOptions.Justify() != geometry.JustifyCenter ||
		styledWithOptions.Overflow() == nil || *styledWithOptions.Overflow() != geometry.OverflowCrop {
		t.Fatal("TextStyled options not applied")
	}

	assembled := core.TextAssemble([]any{"foo", core.TextPart{Text: "bar", Style: "bold"}})
	if assembled.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", assembled.Plain())
	}
	textTestAssertSpans(t, "assemble", assembled.Spans(), []core.Span{{Start: 3, End: 6, Style: "bold"}})
	// Assemble defaults tab_size to 8.
	if tabSize := assembled.TabSize(); tabSize == nil || *tabSize != 8 {
		t.Fatalf("assemble tab size = %v", tabSize)
	}

	// Text parts and mixed parts.
	inner := core.NewText("!</", core.WithTextStyle("italic"))
	assembled = core.TextAssemble([]any{
		"a",
		inner,
		core.TextPart{Text: "b", Style: "red"},
		core.TextPart{Text: "c"},
	}, core.WithTextStyle("bold"), core.WithTextMeta(map[string]any{"key": "value"}))
	if assembled.Plain() != "a!</bc" {
		t.Fatalf("Plain() = %q", assembled.Plain())
	}
	textTestAssertSpans(t, "assemble mixed", assembled.Spans(), []core.Span{
		{Start: 1, End: 4, Style: "italic"},
		{Start: 4, End: 5, Style: "red"},
		{Start: 0, End: 6, Style: stylepkg.StyleFromMeta(map[string]any{"key": "value"})},
	})
	if assembled.Style() != "bold" {
		t.Fatalf("style = %v", assembled.Style())
	}
	// Assemble with empty meta: no span.
	noMeta := core.TextAssemble([]any{"x"}, core.WithTextMeta(map[string]any{}))
	if len(noMeta.Spans()) != 0 {
		t.Fatalf("empty meta spans = %s", textTestFormatSpans(noMeta.Spans()))
	}
	// Option tab size overrides default.
	customTab := core.TextAssemble([]any{"\tx"}, core.WithTextTabSize(4))
	if tabSize := customTab.TabSize(); tabSize == nil || *tabSize != 4 {
		t.Fatalf("custom tab size = %v", tabSize)
	}
}

func TestTextPartStyleFalsy(t *testing.T) {
	assembled := core.TextAssemble([]any{core.TextPart{Text: "abc", Style: ""}})
	if assembled.Plain() != "abc" || len(assembled.Spans()) != 0 {
		t.Fatalf("falsy part style: %q %s", assembled.Plain(), textTestFormatSpans(assembled.Spans()))
	}
}

func TestTextLinesBasics(t *testing.T) {
	lines := core.NewLines(core.NewText("foo"), core.NewText("bar"))
	if lines.Len() != 2 {
		t.Fatalf("Len() = %d", lines.Len())
	}
	if lines.GetItem(0).Plain() != "foo" || lines.GetItem(-1).Plain() != "bar" {
		t.Fatal("GetItem returned wrong line")
	}
	lines.Append(core.NewText("baz"))
	if lines.Len() != 3 || lines.GetItem(2).Plain() != "baz" {
		t.Fatal("Append failed")
	}
	lines.Extend([]*core.Text{core.NewText("qux")})
	if lines.Len() != 4 || lines.GetItem(3).Plain() != "qux" {
		t.Fatal("Extend failed")
	}
	lines.SetItem(1, core.NewText("BAR"))
	if lines.GetItem(1).Plain() != "BAR" {
		t.Fatal("SetItem failed")
	}
	lines.SetItem(-1, core.NewText("QUX"))
	if lines.GetItem(3).Plain() != "QUX" {
		t.Fatal("SetItem negative failed")
	}
	popped := lines.Pop()
	if popped.Plain() != "QUX" || lines.Len() != 3 {
		t.Fatalf("Pop() = %q len=%d", popped.Plain(), lines.Len())
	}
	popped = lines.Pop(0)
	if popped.Plain() != "foo" || lines.Len() != 2 || lines.GetItem(0).Plain() != "BAR" {
		t.Fatalf("Pop(0) = %q", popped.Plain())
	}
	if !strings.HasPrefix(lines.Repr(), "Lines([<text ") {
		t.Fatalf("Repr() = %q", lines.Repr())
	}
	sliced := lines.Slice(0, 1)
	if len(sliced) != 1 || sliced[0].Plain() != "BAR" {
		t.Fatalf("Slice = %v", sliced)
	}
	if got := lines.Slice(-1, 10); len(got) != 1 || got[0].Plain() != "baz" {
		t.Fatalf("Slice negative = %v", got)
	}
	if got := lines.Slice(5, 6); len(got) != 0 {
		t.Fatalf("Slice out of range = %v", got)
	}
	// All shares the underlying slice.
	all := lines.All()
	if len(all) != lines.Len() {
		t.Fatal("All returned wrong length")
	}
	empty := core.NewLines()
	if empty.Len() != 0 || !strings.HasPrefix(empty.Repr(), "Lines([") {
		t.Fatal("empty Lines")
	}
}

func TestTextLinesJustify(t *testing.T) {
	lines := core.NewLines(core.NewText("foo", core.WithTextStyle("b")), core.NewText("test", core.WithTextStyle("b")))
	lines.Justify(nil, 10, core.JustifyOptions{Justify: geometry.JustifyLeft})
	textTestAssertLines(t, "left", lines, []textTestExpectedLine{{Plain: "foo       "}, {Plain: "test      "}})
	lines.Justify(nil, 10, core.JustifyOptions{Justify: geometry.JustifyCenter})
	textTestAssertLines(t, "center", lines, []textTestExpectedLine{{Plain: "   foo    "}, {Plain: "   test   "}})
	lines.Justify(nil, 10, core.JustifyOptions{Justify: geometry.JustifyRight})
	textTestAssertLines(t, "right", lines, []textTestExpectedLine{{Plain: "       foo"}, {Plain: "      test"}})

	// Defaults: justify "left", overflow "fold".
	defaulted := core.NewLines(core.NewText("foo"))
	defaulted.Justify(nil, 5)
	if defaulted.GetItem(0).Plain() != "foo  " {
		t.Fatalf("default justify = %q", defaulted.GetItem(0).Plain())
	}
	// Unknown justify method is a no-op.
	noop := core.NewLines(core.NewText("foo"))
	noop.Justify(nil, 5, core.JustifyOptions{Justify: geometry.JustifyDefault})
	if noop.GetItem(0).Plain() != "foo" {
		t.Fatalf("default justify method changed text: %q", noop.GetItem(0).Plain())
	}
}

func TestTextLinesJustifyFull(t *testing.T) {
	lines := core.NewLines(core.NewText("foo bar", core.WithTextStyle("b")), core.NewText("test", core.WithTextStyle("b")))
	lines.Justify(nil, 7, core.JustifyOptions{Justify: geometry.JustifyFull})
	// The last line is not justified.
	if lines.GetItem(1).Plain() != "test" || lines.GetItem(1).Style() != "b" {
		t.Fatalf("last line = %q style=%v", lines.GetItem(1).Plain(), lines.GetItem(1).Style())
	}
	first := lines.GetItem(0)
	if first.Plain() != "foo bar" {
		t.Fatalf("full first line = %q", first.Plain())
	}
	textTestAssertSpans(t, "full spans", first.Spans(), []core.Span{
		{Start: 0, End: 3, Style: "b"},
		{Start: 3, End: 4, Style: stylepkg.MustParseStyle("bold")},
		{Start: 4, End: 7, Style: "b"},
	})

	// Differently styled words: spaces use the line style when styles differ.
	mixed := core.NewText("")
	mixed.Append("foo", "red")
	mixed.Append(" bar", "blue")
	mixed.Append(" baz", "red")
	lines = core.NewLines(mixed, core.NewText("end"))
	lines.Justify(nil, 13, core.JustifyOptions{Justify: geometry.JustifyFull})
	textTestAssertLines(t, "full mixed", lines, []textTestExpectedLine{
		{Plain: "foo  bar  baz", Spans: []core.Span{{Start: 0, End: 3, Style: "red"}, {Start: 5, End: 8, Style: "blue"}, {Start: 10, End: 13, Style: "red"}}},
		{Plain: "end"},
	})

	// A single line needs no justification.
	single := core.NewLines(core.NewText("just me"))
	single.Justify(nil, 20, core.JustifyOptions{Justify: geometry.JustifyFull})
	if single.GetItem(0).Plain() != "just me" {
		t.Fatalf("single full line = %q", single.GetItem(0).Plain())
	}
}

func TestTextLinesJustifyOverflow(t *testing.T) {
	lines := core.NewLines(core.NewText("abcdef"))
	lines.Justify(nil, 4, core.JustifyOptions{Justify: geometry.JustifyLeft, Overflow: geometry.OverflowEllipsis})
	if lines.GetItem(0).Plain() != "abc…" {
		t.Fatalf("ellipsis justify = %q", lines.GetItem(0).Plain())
	}
	// Center with truncation.
	center := core.NewLines(core.NewText("abcdef"))
	center.Justify(nil, 4, core.JustifyOptions{Justify: geometry.JustifyCenter, Overflow: geometry.OverflowEllipsis})
	// Truncate to "abc…" (4 cells), rstrip, then pad: (4-4)//2 = 0.
	if center.GetItem(0).Plain() != "abc…" {
		t.Fatalf("center ellipsis = %q", center.GetItem(0).Plain())
	}
}

func TestTextLinesRender(t *testing.T) {
	lines := core.NewLines(core.NewText("foo"), core.NewText("bar"))
	segments := lines.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 4 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "lines 0", segments[0], "foo", nil)
	textTestAssertSegment(t, "lines 0 end", segments[1], "\n", nil)
	textTestAssertSegment(t, "lines 1", segments[2], "bar", nil)
	textTestAssertSegment(t, "lines 1 end", segments[3], "\n", nil)
}

func TestTextRenderables(t *testing.T) {
	text := core.NewText("foo")
	renderables := core.NewRenderables(text)
	if renderables.Len() != 1 || len(renderables.All()) != 1 {
		t.Fatalf("renderables len=%d", renderables.Len())
	}
	renderables.Append(core.NewText("barbaz"))
	if renderables.Len() != 2 {
		t.Fatal("Append failed")
	}
	measurement := renderables.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 6 || measurement.Maximum != 6 {
		t.Fatalf("measurement = %+v, want 6,6", measurement)
	}
	segments := renderables.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 4 || segments[0].Text != "foo" || segments[1].Text != "\n" || segments[2].Text != "barbaz" || segments[3].Text != "\n" {
		t.Fatalf("segments = %v", segments)
	}

	empty := core.NewRenderables()
	measurement = empty.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 1 || measurement.Maximum != 1 {
		t.Fatalf("empty measurement = %+v, want 1,1", measurement)
	}
	if segments := empty.Render(nil, textTestConsoleOptions(80)); len(segments) != 0 {
		t.Fatalf("empty render = %v", segments)
	}
	// Strings and segments are accepted by the nil-console fallback.
	mixed := core.NewRenderables("plain", core.Segment{Text: "seg"})
	measurement = mixed.Measure(nil, geometry.ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 5 || measurement.Maximum != 80 {
		t.Fatalf("mixed measurement = %+v", measurement)
	}
	segments = mixed.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 3 || segments[0].Text != "plain" || segments[1].Text != "\n" || segments[2].Text != "seg" {
		t.Fatalf("mixed segments = %v", segments)
	}
}

func TestTextPanics(t *testing.T) {
	cases := []struct {
		name string
		call func()
	}{
		{
			name: "split empty separator",
			call: func() { core.NewText("abc").Split("") },
		},
		{
			name: "pad invalid character",
			call: func() { core.NewText("abc").Pad(2, "ab") },
		},
		{
			name: "pad empty character",
			call: func() { core.NewText("abc").PadLeft(2, "") },
		},
		{
			name: "padRight invalid character",
			call: func() { core.NewText("abc").PadRight(2, "xy") },
		},
		{
			name: "lines getitem out of range",
			call: func() { core.NewLines(core.NewText("a")).GetItem(2) },
		},
		{
			name: "lines getitem negative out of range",
			call: func() { core.NewLines(core.NewText("a")).GetItem(-2) },
		},
		{
			name: "lines setitem out of range",
			call: func() { core.NewLines(core.NewText("a")).SetItem(5, core.NewText("b")) },
		},
		{
			name: "lines pop empty",
			call: func() { core.NewLines().Pop() },
		},
		{
			name: "assemble unsupported part",
			call: func() { core.TextAssemble([]any{42}) },
		},
		{
			name: "stylize too many range args",
			call: func() { core.NewText("abc").Stylize("red", 0, 1, 2) },
		},
		{
			name: "highlight regex invalid pattern",
			call: func() { core.NewText("abc").HighlightRegex("(", "red") },
		},
		{
			name: "highlight regex unsupported pattern type",
			call: func() { core.NewText("abc").HighlightRegex(42, "red") },
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			testCase.call()
		})
	}
}

func TestTextPadCharacterPreservedWhenNoPadding(t *testing.T) {
	// Align with no excess space does not validate the character argument.
	text := core.NewText("foo")
	text.Align(geometry.AlignLeft, 3, "invalid")
	if text.Plain() != "foo" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
}

func TestTextStringAndReprWithSpans(t *testing.T) {
	text := core.NewText("Hello")
	text.Stylize("bold", 0, 2)
	if text.String() != "Hello" {
		t.Fatalf("String() = %q", text.String())
	}
	if got, want := text.Repr(), "<text 'Hello' [Span(0, 2, 'bold')] ''>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	styled := core.NewText("foo", core.WithTextStyle("bold"))
	if got, want := styled.Repr(), "<text 'foo' [] 'bold'>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	styleValue := core.NewText("foo", core.WithTextStyle(stylepkg.NewStyle(stylepkg.WithBold(true))))
	if got, want := styleValue.Repr(), "<text 'foo' [] Style(bold=True)>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
}

func TestTextZeroValueText(t *testing.T) {
	var text core.Text
	if text.Plain() != "" || text.Len() != 0 || text.Bool() || text.End() != "\n" || text.Style() != "" {
		t.Fatalf("zero value text: plain=%q len=%d end=%q style=%v", text.Plain(), text.Len(), text.End(), text.Style())
	}
	text.Append("foo", "red")
	if text.Plain() != "foo" || text.Len() != 3 {
		t.Fatalf("appending to zero value: %q %d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "zero value append", text.Spans(), []core.Span{{Start: 0, End: 3, Style: "red"}})
	if got := text.RenderSegments(nil); len(got) != 1 || got[0].Text != "foo" {
		t.Fatalf("zero value render: %v", got)
	}
}

func TestTextMeasureAndRenderableInterfaces(t *testing.T) {
	var renderable core.Renderable = core.NewText("x")
	var measurable core.Measurable = core.NewText("x")
	if _, ok := renderable.(*core.Text); !ok {
		t.Fatal("Text should implement Renderable")
	}
	if _, ok := measurable.(*core.Text); !ok {
		t.Fatal("Text should implement Measurable")
	}
}

func TestTextStyleValueKinds(t *testing.T) {
	bold := stylepkg.NewStyle(stylepkg.WithBold(true))
	italic := stylepkg.NewStyle(stylepkg.WithItalic(true))

	text := core.NewText("ab", core.WithTextStyle(&bold))
	text.Stylize(&italic, 0, 1)
	if style := text.GetStyleAtOffset(nil, 0); style.String() != "bold italic" {
		t.Fatalf("style at 0 = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, 1); style.String() != "bold" {
		t.Fatalf("style at 1 = %s", style.String())
	}
	if got, want := text.Markup(), "[bold][italic]a[/italic]b[/bold]"; got != want {
		t.Fatalf("Markup() = %q, want %q", got, want)
	}
	segments := text.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "pointer style 0", segments[0], "a", textTestStylePtr(stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithItalic(true))))
	textTestAssertSegment(t, "pointer style 1", segments[1], "b", textTestStylePtr(bold))

	spans := text.Spans()
	if _, ok := spans[0].Style.(*stylepkg.Style); !ok {
		t.Fatalf("span style type = %T, want *Style", spans[0].Style)
	}
	if got, want := spans[0].Repr(), "Span(0, 1, Style(italic=True))"; got != want {
		t.Fatalf("span Repr() = %q, want %q", got, want)
	}

	// Pointer and value Styles compare equal when they describe the same style.
	pointerStyled := core.NewText("x")
	pointerStyled.Stylize(&italic)
	valueStyled := core.NewText("x")
	valueStyled.Stylize(italic)
	if !pointerStyled.Equal(valueStyled) {
		t.Fatal("pointer Style should equal an equal value Style")
	}

	// Typed nil *Style values are handled without panicking.
	var nilStyle *stylepkg.Style
	withNil := core.NewText("x")
	withNil.SetSpans([]core.Span{{Start: 0, End: 1, Style: nilStyle}})
	if withNil.Equal(core.NewText("x")) {
		t.Fatal("a span with a nil *Style must not equal no span")
	}
	withNilAgain := core.NewText("x")
	withNilAgain.SetSpans([]core.Span{{Start: 0, End: 1, Style: nilStyle}})
	if !withNil.Equal(withNilAgain) || withNil.Equal(core.NewText("x", core.WithTextSpans(core.Span{Start: 0, End: 1, Style: nil}))) {
		t.Fatal("nil *Style equality rules")
	}
	if style := withNil.GetStyleAtOffset(nil, 0); !style.IsNull() {
		t.Fatalf("nil *Style should resolve to null, got %s", style.String())
	}
	if segments := withNil.RenderSegments(nil); len(segments) != 1 || segments[0].Style == nil || !segments[0].Style.IsNull() {
		t.Fatalf("nil *Style render: %v", segments)
	}

	// nil style option is normalized to the empty definition.
	if got := core.NewText("x", core.WithTextStyle(nil)).Style(); got != "" {
		t.Fatalf("nil style option = %v", got)
	}

	// Style helpers accept other style values gracefully.
	if got := core.NewSpan(0, 1, 42).Repr(); got != "Span(0, 1, 42)" {
		t.Fatalf("int style Repr() = %q", got)
	}
	if got := core.TextStyleString(42); got != "42" {
		t.Fatalf("textStyleString(42) = %q", got)
	}
	if got := core.TextStyleRepr(42); got != "42" {
		t.Fatalf("textStyleRepr(42) = %q", got)
	}
	if !core.TextStyleTruthy(42) {
		t.Fatal("non-empty non-style values should be truthy")
	}
	if !core.TextStyleEqual(42, 42) || core.TextStyleEqual(42, 43) {
		t.Fatal("textStyleEqual fallback comparison failed")
	}
	// HighlightRegex with a *Style callback result.
	highlighted := core.NewText("abc")
	highlighted.HighlightRegex("b", func(string) geometry.StyleType { return &italic })
	if len(highlighted.Spans()) != 1 {
		t.Fatalf("highlight pointer style spans = %s", textTestFormatSpans(highlighted.Spans()))
	}
	if _, ok := highlighted.Spans()[0].Style.(*stylepkg.Style); !ok {
		t.Fatal("callback pointer style was not preserved")
	}
	// HighlightRegex with func(string) (StyleType, bool) returning false.
	second := core.NewText("abc")
	if count := second.HighlightRegex("b", func(string) (geometry.StyleType, bool) { return "red", false }); count != 1 || len(second.Spans()) != 0 {
		t.Fatalf("optional callback: count=%d spans=%s", count, textTestFormatSpans(second.Spans()))
	}
	if count := second.HighlightRegex("b", func(string) (geometry.StyleType, bool) { return "red", true }); count != 1 || len(second.Spans()) != 1 {
		t.Fatalf("optional callback true: count=%d spans=%s", count, textTestFormatSpans(second.Spans()))
	}
	// HighlightRegex with an unparsable pattern type panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for unsupported pattern type")
			}
		}()
		core.NewText("abc").HighlightRegex(42, "red")
	}()
}

func TestTextWithIndentGuidesRemainder(t *testing.T) {
	source := "a\n   b\n     c\n\n      d\n"

	// Auto-detected indent size: gcd of even indents (0 and 6) = 6.
	auto := core.NewText(source).WithIndentGuides()
	if want := "a\n   b\n     c\n│     \n│     d\n"; auto.Plain() != want {
		t.Fatalf("auto guides = %q, want %q", auto.Plain(), want)
	}
	textTestAssertSpans(t, "auto guide spans", auto.Spans(), []core.Span{
		{Start: 2, End: 5, Style: "dim green"},
		{Start: 7, End: 12, Style: "dim green"},
		{Start: 14, End: 20, Style: "dim green"},
		{Start: 21, End: 27, Style: "dim green"},
		{Start: 29, End: 29, Style: "dim green"},
	})

	indent3 := core.NewText(source).WithIndentGuides(core.IndentGuidesOptions{IndentSize: textTestIntPtr(3)})
	if want := "a\n│  b\n│    c\n│  │  \n│  │  d\n"; indent3.Plain() != want {
		t.Fatalf("indent3 guides = %q, want %q", indent3.Plain(), want)
	}

	multi := core.NewText(source).WithIndentGuides(core.IndentGuidesOptions{IndentSize: textTestIntPtr(4), Character: ">>"})
	if want := "a\n   b\n>>    \n>>     \n>>     \n"; multi.Plain() != want {
		t.Fatalf("multi guides = %q, want %q", multi.Plain(), want)
	}
}
