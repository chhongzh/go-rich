package rich

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

type textTestExpectedLine struct {
	Plain string
	Spans []Span
}

func textTestBoolPtr(value bool) *bool { return &value }

func textTestIntPtr(value int) *int { return &value }

func textTestFormatSpan(span Span) string {
	return fmt.Sprintf("Span(%d, %d, %s)", span.Start, span.End, textStyleRepr(span.Style))
}

func textTestFormatSpans(spans []Span) string {
	parts := make([]string, len(spans))
	for index, span := range spans {
		parts[index] = textTestFormatSpan(span)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func textTestAssertSpans(t *testing.T, label string, got, want []Span) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: spans = %s, want %s", label, textTestFormatSpans(got), textTestFormatSpans(want))
	}
	for index := range want {
		if got[index].Start != want[index].Start || got[index].End != want[index].End ||
			!textStyleEqual(got[index].Style, want[index].Style) {
			t.Fatalf("%s: span %d = %s, want %s", label, index,
				textTestFormatSpan(got[index]), textTestFormatSpan(want[index]))
		}
	}
}

func textTestAssertLines(t *testing.T, label string, got *Lines, want []textTestExpectedLine) {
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

func textTestAssertSegment(t *testing.T, label string, got Segment, wantText string, wantStyle *Style) {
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

func textTestStylePtr(style Style) *Style { return &style }

// ---------------------------------------------------------------------------
// Span
// ---------------------------------------------------------------------------

func TestTextSpanBasics(t *testing.T) {
	span := Span{Start: 1, End: 10, Style: "foo"}
	if !span.Bool() {
		t.Fatal("Span(1, 10) should be truthy")
	}
	if (Span{Start: 10, End: 10, Style: "foo"}).Bool() {
		t.Fatal("Span(10, 10) should be falsy")
	}
	if got, want := span.Repr(), "Span(1, 10, 'foo')"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if got, want := NewSpan(1, 10, NewStyle(WithBold(true))).Repr(), "Span(1, 10, Style(bold=True))"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if got, want := NewSpan(0, 1, nil).Repr(), "Span(0, 1, None)"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	if !span.Equal(Span{Start: 1, End: 10, Style: "foo"}) {
		t.Fatal("identical spans should be equal")
	}
	if span.Equal(Span{Start: 1, End: 10, Style: "bar"}) {
		t.Fatal("spans with different styles should not be equal")
	}
	if span.Equal(Span{Start: 1, End: 10, Style: NewStyle(WithBold(true))}) {
		t.Fatal(`string style "foo" must not equal a Style value`)
	}
	if !NewSpan(0, 1, NewStyle(WithBold(true))).Equal(NewSpan(0, 1, MustParseStyle("bold"))) {
		t.Fatal("equal Style values should produce equal spans")
	}
}

func TestTextSpanOperations(t *testing.T) {
	span := Span{Start: 5, End: 10, Style: "foo"}

	if first, second := span.Split(2); first != span || second != nil {
		t.Fatalf("Split before start = (%v, %v)", first, second)
	}
	if first, second := span.Split(15); first != span || second != nil {
		t.Fatalf("Split after end = (%v, %v)", first, second)
	}
	first, second := span.Split(7)
	if first != (Span{Start: 5, End: 7, Style: "foo"}) {
		t.Fatalf("Split(7) first = %v", first)
	}
	if second == nil || *second != (Span{Start: 7, End: 10, Style: "foo"}) {
		t.Fatalf("Split(7) second = %v", second)
	}
	if first, second := (Span{Start: 0, End: 10, Style: "foo"}).Split(5); first != (Span{Start: 0, End: 5, Style: "foo"}) || second == nil || *second != (Span{Start: 5, End: 10, Style: "foo"}) {
		t.Fatalf("Split(5) = (%v, %v)", first, second)
	}

	if got := span.Move(2); got != (Span{Start: 7, End: 12, Style: "foo"}) {
		t.Fatalf("Move(2) = %v", got)
	}
	if got := span.RightCrop(15); got != span {
		t.Fatalf("RightCrop(15) = %v", got)
	}
	if got := span.RightCrop(7); got != (Span{Start: 5, End: 7, Style: "foo"}) {
		t.Fatalf("RightCrop(7) = %v", got)
	}
	if got := span.Extend(0); got != span {
		t.Fatalf("Extend(0) = %v", got)
	}
	if got := span.Extend(2); got != (Span{Start: 5, End: 12, Style: "foo"}) {
		t.Fatalf("Extend(2) = %v", got)
	}
}

// ---------------------------------------------------------------------------
// Construction and basic accessors
// ---------------------------------------------------------------------------

func TestTextNewTextDefaults(t *testing.T) {
	text := NewText("foo")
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
	if NewText("😀").CellLen() != 2 {
		t.Fatal("emoji cell length should be 2")
	}
	if NewText("").Bool() {
		t.Fatal("empty text should be falsy")
	}
	if NewText("").Len() != 0 {
		t.Fatal("empty text length should be 0")
	}
}

func TestTextNewTextSanitizesControlCodes(t *testing.T) {
	text := NewText("foo\rbar")
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q, want foobar", text.Plain())
	}
	text.Append("\x08")
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() after control-only append = %q", text.Plain())
	}
}

func TestTextNewTextOptions(t *testing.T) {
	text := NewText("hello", WithTextStyle("bold"), WithTextJustify(JustifyCenter), WithTextOverflow(OverflowEllipsis), WithTextNoWrap(true), WithTextEnd(""), WithTextTabSize(4), WithTextSpans(Span{0, 2, "red"}))
	if text.Style() != "bold" {
		t.Fatalf("Style() = %v", text.Style())
	}
	if justify := text.Justify(); justify == nil || *justify != JustifyCenter {
		t.Fatalf("Justify() = %v", justify)
	}
	if overflow := text.Overflow(); overflow == nil || *overflow != OverflowEllipsis {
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
	textTestAssertSpans(t, "initial spans", text.Spans(), []Span{{Start: 0, End: 2, Style: "red"}})
}

func TestTextAccessorCopies(t *testing.T) {
	text := NewText("hello")
	justify := JustifyRight
	text.SetJustify(&justify)
	justify = JustifyLeft
	if got := text.Justify(); got == nil || *got != JustifyRight {
		t.Fatalf("SetJustify should copy its argument, got %v", got)
	}
	got := text.Justify()
	*got = JustifyFull
	if again := text.Justify(); again == nil || *again != JustifyRight {
		t.Fatalf("Justify should return a copy, got %v", again)
	}
	text.SetJustify(nil)
	if text.Justify() != nil {
		t.Fatal("SetJustify(nil) should clear")
	}

	overflow := OverflowCrop
	text.SetOverflow(&overflow)
	overflow = OverflowIgnore
	if got := text.Overflow(); got == nil || *got != OverflowCrop {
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
	text := NewText("foo")
	text.Append("bar")
	text.Append("baz")
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	text.SetPlain("bar")
	if text.String() != "bar" || text.Len() != 3 {
		t.Fatalf("after SetPlain: %q len=%d", text.Plain(), text.Len())
	}

	text = NewText("")
	text.Append("Hello, World", "bold")
	text.SetPlain("Hello")
	if text.Plain() != "Hello" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "trimmed spans", text.Spans(), []Span{{Start: 0, End: 5, Style: "bold"}})

	// Growing the text must not touch existing spans.
	text = NewText("Hello")
	text.Stylize("bold")
	text.SetPlain("Hello World")
	textTestAssertSpans(t, "grown spans", text.Spans(), []Span{{Start: 0, End: 5, Style: "bold"}})
}

func TestTextSetSpansCopiesSlice(t *testing.T) {
	spans := []Span{{Start: 0, End: 2, Style: "red"}}
	text := NewText("hello")
	text.SetSpans(spans)
	spans[0] = Span{Start: 1, End: 1, Style: "blue"}
	textTestAssertSpans(t, "SetSpans copy", text.Spans(), []Span{{Start: 0, End: 2, Style: "red"}})
	if len(NewText("x").Spans()) != 0 {
		t.Fatal("fresh text should have no spans")
	}
}

// ---------------------------------------------------------------------------
// Operators: Add, Equal, Contains
// ---------------------------------------------------------------------------

func TestTextAdd(t *testing.T) {
	text, err := NewText("foo").Add(NewText("bar", WithTextStyle("red")))
	if err != nil {
		t.Fatalf("Add(Text) error: %v", err)
	}
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "Add(Text)", text.Spans(), []Span{{Start: 3, End: 6, Style: "red"}})

	text, err = NewText("foo").Add("bar")
	if err != nil {
		t.Fatalf("Add(string) error: %v", err)
	}
	if text.Plain() != "foobar" || len(text.Spans()) != 0 {
		t.Fatalf("Add(string) = %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}

	original := NewText("keep")
	if _, err := original.Add(1); err == nil {
		t.Fatal("Add(int) should return an error (NotImplemented)")
	}
	if original.Plain() != "keep" {
		t.Fatal("Add must not modify the receiver")
	}
	var nilText *Text
	if _, err := original.Add(nilText); err == nil {
		t.Fatal("Add(nil *Text) should return an error")
	}
}

func TestTextEqual(t *testing.T) {
	if !NewText("foo").Equal(NewText("foo")) {
		t.Fatal("identical texts should be equal")
	}
	if NewText("foo").Equal(NewText("bar")) {
		t.Fatal("different plain texts should not be equal")
	}
	a := NewText("foo")
	a.Stylize("bold")
	b := NewText("foo")
	if a.Equal(b) {
		t.Fatal("spans must be compared")
	}
	b.Stylize("bold")
	if !a.Equal(b) {
		t.Fatal("equal spans should compare equal")
	}
	// Base style is not part of equality.
	c := NewText("foo", WithTextStyle("red"))
	if !c.Equal(NewText("foo")) {
		t.Fatal("base style should not affect equality")
	}
	if a.Equal(nil) {
		t.Fatal("nil comparison should be false")
	}
	// Style values compare by their parsed meaning, strings do not equal Styles.
	d := NewText("foo")
	d.Stylize(NewStyle(WithBold(true)))
	e := NewText("foo")
	e.Stylize("bold")
	if d.Equal(e) {
		t.Fatal(`a Style value must not equal the string "bold"`)
	}
	f := NewText("foo")
	f.Stylize(MustParseStyle("bold"))
	if !d.Equal(f) {
		t.Fatal("equal Style values should compare equal")
	}
	// Unicode offsets.
	if !NewText("わさび").Equal(NewText("わさび")) {
		t.Fatal("unicode texts should be equal")
	}
}

func TestTextContains(t *testing.T) {
	text := NewText("foobar")
	if !text.Contains("foo") || text.Contains("foo ") || !text.Contains(NewText("bar")) || text.Contains(nil) {
		t.Fatal("Contains returned unexpected result")
	}
	if text.Contains(1) {
		t.Fatal("Contains(int) should be false")
	}
	if (NewText("")).Contains("") != true {
		t.Fatal("empty substring should be contained")
	}
	var nilText *Text
	if text.Contains(nilText) {
		t.Fatal("nil Text should not be contained")
	}
}

// ---------------------------------------------------------------------------
// Stylize / StylizeBefore / ApplyMeta / On
// ---------------------------------------------------------------------------

func TestTextStylize(t *testing.T) {
	text := NewText("Hello, World!")
	text.Stylize("bold", 7, 11)
	textTestAssertSpans(t, "basic", text.Spans(), []Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize("bold", 20, 25)
	textTestAssertSpans(t, "out of range", text.Spans(), []Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize("", 0, 2)
	text.Stylize(nil, 0, 2)
	textTestAssertSpans(t, "falsy styles", text.Spans(), []Span{{Start: 7, End: 11, Style: "bold"}})
	text.Stylize(NewStyle(), 0, 2)
	textTestAssertSpans(t, "null Style", text.Spans(), []Span{{Start: 7, End: 11, Style: "bold"}})
}

func TestTextStylizeRanges(t *testing.T) {
	tests := []struct {
		name string
		text string
		args []int
		want []Span
	}{
		{name: "no range", text: "abc", args: nil, want: []Span{{Start: 0, End: 3, Style: "red"}}},
		{name: "start only", text: "abc", args: []int{1}, want: []Span{{Start: 1, End: 3, Style: "red"}}},
		{name: "negative both", text: "Hello, World!", args: []int{-6, -1}, want: []Span{{Start: 7, End: 12, Style: "red"}}},
		{name: "negative start", text: "abc", args: []int{-2}, want: []Span{{Start: 1, End: 3, Style: "red"}}},
		{name: "negative start beyond", text: "abc", args: []int{-5, 2}, want: []Span{{Start: -2, End: 2, Style: "red"}}},
		{name: "end clamped", text: "abc", args: []int{0, 5}, want: []Span{{Start: 0, End: 3, Style: "red"}}},
		{name: "start after end", text: "abc", args: []int{2, 1}, want: nil},
		{name: "end before zero", text: "abc", args: []int{0, -10}, want: nil},
		{name: "start at length", text: "abc", args: []int{3, 5}, want: nil},
		{name: "empty text", text: "", args: []int{0, 0}, want: nil},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			text := NewText(testCase.text)
			text.Stylize("red", testCase.args...)
			textTestAssertSpans(t, testCase.name, text.Spans(), testCase.want)
		})
	}
	text := NewText("abc")
	text.Stylize("red", -3, -1)
	textTestAssertSpans(t, "negative range", text.Spans(), []Span{{Start: 0, End: 2, Style: "red"}})

	text = NewText("abc")
	text.Stylize(NewStyle(WithBold(true)), 0, 1)
	textTestAssertSpans(t, "Style value", text.Spans(), []Span{{Start: 0, End: 1, Style: NewStyle(WithBold(true))}})

	text = NewText("abc")
	text.Stylize(Style{}, 0, 1)
	textTestAssertSpans(t, "zero Style is null and skipped", text.Spans(), nil)
}

func TestTextStylizeBefore(t *testing.T) {
	text := NewText("Hello, World!")
	text.Stylize("bold", 0, 5)
	text.StylizeBefore("italic", 2, 7)
	textTestAssertSpans(t, "stylize before", text.Spans(), []Span{
		{Start: 2, End: 7, Style: "italic"},
		{Start: 0, End: 5, Style: "bold"},
	})

	text = NewText("Hello")
	text.Stylize("bold", 0, 2)
	text.StylizeBefore("italic", 0, 4)
	text.StylizeBefore("red")
	textTestAssertSpans(t, "multiple before", text.Spans(), []Span{
		{Start: 0, End: 5, Style: "red"},
		{Start: 0, End: 4, Style: "italic"},
		{Start: 0, End: 2, Style: "bold"},
	})
	text.StylizeBefore("", 0, 1)
	textTestAssertSpans(t, "falsy before", text.Spans(), []Span{
		{Start: 0, End: 5, Style: "red"},
		{Start: 0, End: 4, Style: "italic"},
		{Start: 0, End: 2, Style: "bold"},
	})
}

func TestTextApplyMeta(t *testing.T) {
	text := NewText("foobar")
	text.ApplyMeta(map[string]any{"foo": "bar"}, 1, 3)
	if len(text.Spans()) != 1 {
		t.Fatalf("spans = %s", textTestFormatSpans(text.Spans()))
	}
	span := text.Spans()[0]
	if span.Start != 1 || span.End != 3 {
		t.Fatalf("span offsets = %d, %d", span.Start, span.End)
	}
	style, ok := span.Style.(Style)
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
	empty := NewText("abc")
	empty.ApplyMeta(map[string]any{})
	if len(empty.Spans()) != 0 {
		t.Fatalf("empty meta added spans: %s", textTestFormatSpans(empty.Spans()))
	}
}

func TestTextOn(t *testing.T) {
	text := NewText("foo")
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
	NewText("x").On(meta, map[string]any{"click": "X"})
	if meta["@click"] != "X" {
		t.Fatalf("meta map was not updated: %v", meta)
	}
	// No meta and no handlers: nothing happens.
	plain := NewText("x")
	plain.On(nil)
	if len(plain.Spans()) != 0 {
		t.Fatalf("On(nil) added spans: %s", textTestFormatSpans(plain.Spans()))
	}
}

// ---------------------------------------------------------------------------
// Style lookup, extend style, suffix removal
// ---------------------------------------------------------------------------

func TestTextGetStyleAtOffset(t *testing.T) {
	text := NewText("Hello World")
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
	text = NewText("abc", WithTextStyle("red"))
	text.Stylize("bold", 0, 3)
	text.Stylize("italic", 1, 2)
	if style := text.GetStyleAtOffset(nil, 1); style.String() != "bold italic red" {
		t.Fatalf("combined style = %s", style.String())
	}
	if style := text.GetStyleAtOffset(nil, 0); style.String() != "bold red" {
		t.Fatalf("combined style = %s", style.String())
	}
	// Style values are used as-is.
	text = NewText("abc")
	text.Stylize(NewStyle(WithBold(true)), 0, 1)
	if style := text.GetStyleAtOffset(nil, 0); !style.Equal(NewStyle(WithBold(true))) {
		t.Fatalf("style = %s", style.String())
	}
	// Invalid style names fall back to the default (null) style.
	text = NewText("abc")
	text.Spans()
	text.SetSpans([]Span{{Start: 0, End: 1, Style: "not a valid style"}})
	if style := text.GetStyleAtOffset(nil, 0); !style.IsNull() {
		t.Fatalf("invalid style should fall back to null, got %s", style.String())
	}
	// Short style names resolve like Style.parse.
	text = NewText("abc")
	text.Stylize("b", 0, 1)
	if style := text.GetStyleAtOffset(nil, 0); !style.Equal(NewStyle(WithBold(true))) {
		t.Fatalf(`style "b" should equal bold, got %s`, style.String())
	}
}

func TestTextExtendStyle(t *testing.T) {
	text := NewText("")
	text.Append("foo", "red")
	text.Append(" ")
	text.Append("bar", "bold")
	text.ExtendStyle(0)
	if text.Plain() != "foo bar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "extend 0", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 7, Style: "bold"}})
	text.ExtendStyle(-1)
	if text.Plain() != "foo bar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "extend -1", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 7, Style: "bold"}})
	text.ExtendStyle(2)
	if text.Plain() != "foo bar  " || text.Len() != 9 {
		t.Fatalf("Plain() = %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "extend 2", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}, {Start: 4, End: 9, Style: "bold"}})

	// Without spans, trailing spaces are simply appended.
	plain := NewText("foo")
	plain.Stylize("red", 0, 3)
	plain.SetSpans(nil)
	plain.ExtendStyle(2)
	if plain.Plain() != "foo  " || len(plain.Spans()) != 0 {
		t.Fatalf("plain extend = %q %s", plain.Plain(), textTestFormatSpans(plain.Spans()))
	}

	// A span that does not reach the end is not extended.
	partial := NewText("abc")
	partial.Stylize("red", 0, 1)
	partial.ExtendStyle(2)
	textTestAssertSpans(t, "partial", partial.Spans(), []Span{{Start: 0, End: 1, Style: "red"}})
	if partial.Plain() != "abc  " {
		t.Fatalf("Plain() = %q", partial.Plain())
	}
}

func TestTextRemoveSuffix(t *testing.T) {
	text := NewText("Hello World")
	text.Stylize("bold")
	text.RemoveSuffix("World")
	if text.Plain() != "Hello " {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "after remove suffix", text.Spans(), []Span{{Start: 0, End: 6, Style: "bold"}})
	text.RemoveSuffix("nope")
	if text.Plain() != "Hello " {
		t.Fatalf("Plain() after non-matching suffix = %q", text.Plain())
	}
	unicode := NewText("héllo😀")
	unicode.RemoveSuffix("😀")
	if unicode.Plain() != "héllo" {
		t.Fatalf("Plain() = %q", unicode.Plain())
	}
}

// ---------------------------------------------------------------------------
// Highlighting
// ---------------------------------------------------------------------------

func TestTextHighlightRegex(t *testing.T) {
	text := NewText("peek-a-boo")
	if count := text.HighlightRegex("NEVER_MATCH", "red"); count != 0 || len(text.Spans()) != 0 {
		t.Fatalf("non-matching: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}
	count := text.HighlightRegex(`[a|e|o]+`, "red")
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}
	textTestAssertSpans(t, "peek-a-boo", text.Spans(), []Span{
		{Start: 1, End: 3, Style: "red"},
		{Start: 5, End: 6, Style: "red"},
		{Start: 8, End: 10, Style: "red"},
	})

	text = NewText("Ada Lovelace, Alan Turing")
	count = text.HighlightRegex(`(?P<yellow>[A-Za-z]+)[ ]+(?P<red>[A-Za-z]+)(?P<NEVER_MATCH>NEVER_MATCH)*`, nil)
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	textTestAssertSpans(t, "named groups", text.Spans(), []Span{
		{Start: 0, End: 3, Style: "yellow"},
		{Start: 4, End: 12, Style: "red"},
		{Start: 14, End: 18, Style: "yellow"},
		{Start: 19, End: 25, Style: "red"},
	})

	// Compiled regexp.
	compiled := regexp.MustCompile(`[a|e|o]+`)
	text = NewText("peek-a-boo")
	if count := text.HighlightRegex(compiled, "red"); count != 3 {
		t.Fatalf("compiled count = %d", count)
	}
	textTestAssertSpans(t, "compiled", text.Spans(), []Span{
		{Start: 1, End: 3, Style: "red"},
		{Start: 5, End: 6, Style: "red"},
		{Start: 8, End: 10, Style: "red"},
	})

	// Callable style receives the matched text.
	text = NewText("Vulnerability CVE-2018-6543 detected")
	count = text.HighlightRegex(`CVE-\d{4}-\d+`, func(match string) StyleType {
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
	text = NewText("abc")
	count = text.HighlightRegex("b", func(string) StyleType { return nil })
	if count != 1 || len(text.Spans()) != 0 {
		t.Fatalf("nil callback: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}

	// Empty style string is falsy and adds no whole-match span.
	text = NewText("peek-a-boo")
	count = text.HighlightRegex(`Z+`, "")
	if count != 0 || len(text.Spans()) != 0 {
		t.Fatalf("empty style: count=%d spans=%s", count, textTestFormatSpans(text.Spans()))
	}

	// stylePrefix applies to named groups.
	text = NewText("Ada Lovelace")
	text.HighlightRegex(`(?P<name>[A-Za-z]+)`, nil, "hl.")
	textTestAssertSpans(t, "stylePrefix", text.Spans(), []Span{
		{Start: 0, End: 3, Style: "hl.name"},
		{Start: 4, End: 12, Style: "hl.name"},
	})

	// Offsets are character offsets even with multi-byte text.
	text = NewText("éé CVE-2020-1234 ù")
	text.HighlightRegex(`(?P<id>CVE-\d{4}-\d+)`, nil)
	textTestAssertSpans(t, "unicode offsets", text.Spans(), []Span{{Start: 3, End: 16, Style: "id"}})
}

func TestTextHighlightWords(t *testing.T) {
	text := NewText("Do NOT! touch anything!")
	count := text.HighlightWords([]string{"NOT", "!"}, "red")
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}
	textTestAssertSpans(t, "NOT!", text.Spans(), []Span{
		{Start: 3, End: 6, Style: "red"},
		{Start: 6, End: 7, Style: "red"},
		{Start: 22, End: 23, Style: "red"},
	})

	// Regex escaping test.
	text = NewText("[o|u]aeiou")
	count = text.HighlightWords([]string{"[a|e|i]", "[o|u]"}, "red")
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	textTestAssertSpans(t, "escaped", text.Spans(), []Span{{Start: 0, End: 5, Style: "red"}})

	text = NewText("AB Ab aB ab")
	if count := text.HighlightWords([]string{"AB"}, "red"); count != 1 {
		t.Fatalf("case-sensitive count = %d", count)
	}
	textTestAssertSpans(t, "case-sensitive", text.Spans(), []Span{{Start: 0, End: 2, Style: "red"}})

	text = NewText("AB Ab aB ab")
	if count := text.HighlightWords([]string{"AB"}, "red", false); count != 4 {
		t.Fatalf("case-insensitive count = %d", count)
	}

	// Unicode offsets are character offsets.
	text = NewText("é NOT é")
	text.HighlightWords([]string{"NOT"}, "red")
	textTestAssertSpans(t, "unicode", text.Spans(), []Span{{Start: 2, End: 5, Style: "red"}})
}

// ---------------------------------------------------------------------------
// Trimming, lengths, padding, alignment
// ---------------------------------------------------------------------------

func TestTextRStripAndRStripEnd(t *testing.T) {
	text := NewText("Hello, World!    ")
	text.RStrip()
	if text.Plain() != "Hello, World!" || text.Len() != 13 {
		t.Fatalf("RStrip: %q len=%d", text.Plain(), text.Len())
	}
	text = NewText("Hello, World!    ")
	text.RStripEnd(14)
	if text.Plain() != "Hello, World! " {
		t.Fatalf("RStripEnd: %q", text.Plain())
	}
	// Nothing removed if the excess is not whitespace.
	text = NewText("Hello, World!")
	text.RStripEnd(5)
	if text.Plain() != "Hello, World!" {
		t.Fatalf("RStripEnd non-whitespace: %q", text.Plain())
	}
	// Unicode whitespace (non-breaking space is whitespace in Python's \s).
	text = NewText("abc\u00a0\u00a0")
	text.RStripEnd(3)
	if text.Plain() != "abc" {
		t.Fatalf("RStripEnd nbsp: %q", text.Plain())
	}
}

func TestTextSetLength(t *testing.T) {
	text := NewText("Hello")
	text.SetLength(5)
	if !text.Equal(NewText("Hello")) {
		t.Fatal("SetLength to same length changed text")
	}
	text = NewText("Hello")
	text.SetLength(10)
	if text.Plain() != "Hello     " {
		t.Fatalf("SetLength pad: %q", text.Plain())
	}
	text = NewText("Hello World")
	text.Stylize("bold", 0, 5)
	text.Stylize("italic", 7, 9)
	text.SetLength(3)
	expected := NewText("")
	expected.Append("Hel", "bold")
	if !text.Equal(expected) {
		t.Fatalf("SetLength crop: %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}
}

func TestTextTrimSpans(t *testing.T) {
	text := NewText("Hello")
	text.SetSpans([]Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 6, Style: "green"}, {Start: 6, End: 9, Style: "blue"}})
	text.TrimSpans()
	textTestAssertSpans(t, "trim", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 5, Style: "green"}})

	// A span starting exactly at the end is dropped.
	text = NewText("abc")
	text.SetSpans([]Span{{Start: 3, End: 5, Style: "red"}})
	text.TrimSpans()
	if len(text.Spans()) != 0 {
		t.Fatalf("trim boundary: %s", textTestFormatSpans(text.Spans()))
	}
}

func TestTextPad(t *testing.T) {
	text := NewText("foo")
	text.Stylize("red", 0, 1)
	text.Pad(2)
	if text.Plain() != "  foo  " {
		t.Fatalf("Pad: %q", text.Plain())
	}
	textTestAssertSpans(t, "Pad shifts spans", text.Spans(), []Span{{Start: 2, End: 3, Style: "red"}})

	text = NewText("foo")
	text.PadLeft(3, "X")
	if text.Plain() != "XXXfoo" {
		t.Fatalf("PadLeft: %q", text.Plain())
	}
	text = NewText("foo")
	text.PadRight(3, "X")
	if text.Plain() != "fooXXX" {
		t.Fatalf("PadRight: %q", text.Plain())
	}
	// Zero count is a no-op.
	text = NewText("foo")
	text.Pad(0)
	text.PadLeft(0)
	text.PadRight(0)
	if text.Plain() != "foo" {
		t.Fatalf("zero pads changed text: %q", text.Plain())
	}
	// Span shifting for pad_left.
	text = NewText("foo")
	text.Stylize("bold")
	text.PadLeft(2)
	textTestAssertSpans(t, "PadLeft spans", text.Spans(), []Span{{Start: 2, End: 5, Style: "bold"}})
}

func TestTextAlign(t *testing.T) {
	tests := []struct {
		align AlignMethod
		width int
		want  string
	}{
		{align: AlignLeft, width: 10, want: "foo       "},
		{align: AlignRight, width: 10, want: "       foo"},
		{align: AlignCenter, width: 10, want: "   foo    "},
		{align: AlignCenter, width: 4, want: "foo "},
		{align: AlignRight, width: 2, want: "fo"},
		{align: AlignLeft, width: 3, want: "foo"},
	}
	for _, testCase := range tests {
		text := NewText("foo")
		text.Align(testCase.align, testCase.width)
		if text.Plain() != testCase.want {
			t.Fatalf("Align(%s, %d) = %q, want %q", testCase.align, testCase.width, text.Plain(), testCase.want)
		}
	}
	text := NewText("foo")
	text.Align(AlignCenter, 8, ".")
	if text.Plain() != "..foo..." {
		t.Fatalf("Align with character: %q", text.Plain())
	}
	// Truncation honours the text's overflow.
	text = NewText("abcdef", WithTextOverflow(OverflowEllipsis))
	text.Align(AlignLeft, 5)
	if text.Plain() != "abcd…" {
		t.Fatalf("Align ellipsis: %q", text.Plain())
	}
}

// ---------------------------------------------------------------------------
// Append family
// ---------------------------------------------------------------------------

func TestTextAppend(t *testing.T) {
	text := NewText("foo")
	if got := text.Append("bar"); got != text {
		t.Fatal("Append should return the text for chaining")
	}
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	text.Append(NewText("baz", WithTextStyle("bold")))
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "append", text.Spans(), []Span{{Start: 6, End: 9, Style: "bold"}})

	styled := NewText("foo")
	styled.Append("bar", "red")
	textTestAssertSpans(t, "append string style", styled.Spans(), []Span{{Start: 3, End: 6, Style: "red"}})

	// Appending empty strings or Texts does nothing.
	empty := NewText("x")
	empty.Append("")
	empty.Append(NewText(""))
	if empty.Plain() != "x" || len(empty.Spans()) != 0 {
		t.Fatalf("empty append changed text: %q %s", empty.Plain(), textTestFormatSpans(empty.Spans()))
	}
	// Control codes stripped from appended strings.
	ctrl := NewText("a")
	ctrl.Append("\r\nb", "red")
	if ctrl.Plain() != "a\nb" {
		t.Fatalf("control strip: %q", ctrl.Plain())
	}
	textTestAssertSpans(t, "control strip spans", ctrl.Spans(), []Span{{Start: 1, End: 3, Style: "red"}})

	// Appending a Text value (not pointer) is supported too.
	value := NewText("v", WithTextStyle("italic"))
	holder := NewText("p")
	holder.Append(*value)
	if holder.Plain() != "pv" {
		t.Fatalf("append value plain = %q", holder.Plain())
	}
	textTestAssertSpans(t, "append value", holder.Spans(), []Span{{Start: 1, End: 2, Style: "italic"}})
}

func TestTextAppendPanics(t *testing.T) {
	cases := []struct {
		name string
		call func()
	}{
		{
			name: "Text with style",
			call: func() {
				text := NewText("foo")
				text.Append(NewText("foo"), "bar")
			},
		},
		{
			name: "unsupported type",
			call: func() {
				text := NewText("foo")
				text.Append(1)
			},
		},
		{
			name: "nil Text",
			call: func() {
				var nilText *Text
				text := NewText("foo")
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
	text := NewText("foo")
	text.Append(NewText(""), "bar")
	if text.Plain() != "foo" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
}

func TestTextAppendSelfRegression(t *testing.T) {
	a := NewText("one", WithTextStyle("blue"))
	a.Append(a)
	if a.Plain() != "oneone" {
		t.Fatalf("Plain() = %q", a.Plain())
	}
	textTestAssertSpans(t, "self append", a.Spans(), []Span{{Start: 3, End: 6, Style: "blue"}, {Start: 6, End: 9, Style: "blue"}})

	b := NewText("two", WithTextStyle("blue"))
	b.AppendText(b)
	if b.Plain() != "twotwo" {
		t.Fatalf("Plain() = %q", b.Plain())
	}
	textTestAssertSpans(t, "self append text", b.Spans(), []Span{{Start: 3, End: 6, Style: "blue"}, {Start: 6, End: 9, Style: "blue"}})

	c := NewText("x")
	c.Stylize("bold")
	c.Append(c)
	textTestAssertSpans(t, "self append styled", c.Spans(), []Span{{Start: 0, End: 1, Style: "bold"}, {Start: 1, End: 2, Style: "bold"}})
}

func TestTextAppendText(t *testing.T) {
	text := NewText("foo")
	text.AppendText(NewText("bar", WithTextStyle("bold")))
	if text.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "append text", text.Spans(), []Span{{Start: 3, End: 6, Style: "bold"}})

	// Appending empty styled text adds a zero-length span (as in Python).
	empty := NewText("x")
	empty.AppendText(NewText("", WithTextStyle("red")))
	textTestAssertSpans(t, "empty styled text", empty.Spans(), []Span{{Start: 1, End: 1, Style: "red"}})

	// Spans of the appended text are offset.
	source := NewText("ab")
	source.Stylize("red", 0, 1)
	target := NewText("Z")
	target.AppendText(source)
	textTestAssertSpans(t, "offset spans", target.Spans(), []Span{{Start: 1, End: 2, Style: "red"}})
}

func TestTextAppendTokens(t *testing.T) {
	text := NewText("")
	result := text.AppendTokens(
		TextToken{Text: "hello", Style: "red"},
		TextToken{Text: "\r\nworld", Style: "bold"},
		TextToken{Text: "!", Style: nil},
	)
	if result != text {
		t.Fatal("AppendTokens should return the text")
	}
	if text.Plain() != "hello\nworld!" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "tokens", text.Spans(), []Span{{Start: 0, End: 5, Style: "red"}, {Start: 5, End: 11, Style: "bold"}})

	// Appending tokens to non-empty text offsets spans.
	text = NewText("abc", WithTextStyle("red"))
	text.Stylize("italic", 0, 1)
	text.AppendTokens(TextToken{Text: "de", Style: "blue"})
	if text.Plain() != "abcde" || text.Len() != 5 {
		t.Fatalf("Plain()=%q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "tokens offset", text.Spans(), []Span{{Start: 0, End: 1, Style: "italic"}, {Start: 3, End: 5, Style: "blue"}})
}

func TestTextCopyStyles(t *testing.T) {
	source := NewText("abc")
	source.Stylize("red", 0, 2)
	target := NewText("xyz")
	target.CopyStyles(source)
	textTestAssertSpans(t, "copy styles", target.Spans(), []Span{{Start: 0, End: 2, Style: "red"}})
}

// ---------------------------------------------------------------------------
// Copying and joining
// ---------------------------------------------------------------------------

func TestTextCopyAndBlankCopy(t *testing.T) {
	text := NewText("Hello", WithTextStyle("red"), WithTextEnd("!"), WithTextTabSize(4))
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
	justify := JustifyCenter
	overflow := OverflowEllipsis
	meta := NewText("m")
	meta.SetJustify(&justify)
	meta.SetOverflow(&overflow)
	meta.SetNoWrap(textTestBoolPtr(true))
	copiedMeta := meta.Copy()
	if copiedMeta.Justify() == nil || *copiedMeta.Justify() != JustifyCenter ||
		copiedMeta.Overflow() == nil || *copiedMeta.Overflow() != OverflowEllipsis ||
		copiedMeta.NoWrap() == nil || !*copiedMeta.NoWrap() {
		t.Fatal("Copy did not preserve metadata")
	}
}

func TestTextJoin(t *testing.T) {
	text := NewText("bar").Join(NewText("foo", WithTextStyle("red")), NewText("baz", WithTextStyle("blue")))
	if text.Plain() != "foobarbaz" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "join", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}, {Start: 6, End: 9, Style: "blue"}})

	text = NewText("-").Join(NewText("a"), NewText("b"), NewText("c"))
	if text.Plain() != "a-b-c" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	if len(text.Spans()) != 0 {
		t.Fatalf("spans = %s", textTestFormatSpans(text.Spans()))
	}

	text = NewText("").Join(NewText("a"), NewText("b"))
	if text.Plain() != "ab" || len(text.Spans()) != 0 {
		t.Fatalf("empty joiner: %q %s", text.Plain(), textTestFormatSpans(text.Spans()))
	}

	text = NewText(",").Join()
	if text.Plain() != "" || text.Len() != 0 || len(text.Spans()) != 0 {
		t.Fatalf("join empty: %q %d %s", text.Plain(), text.Len(), textTestFormatSpans(text.Spans()))
	}

	// The separator's own style and spans are carried into the result.
	separator := NewText("|", WithTextStyle("bold"))
	separator.Stylize("red", 0, 1)
	joined := separator.Join(NewText("a"), NewText("b"))
	if joined.Plain() != "a|b" {
		t.Fatalf("Plain() = %q", joined.Plain())
	}
	textTestAssertSpans(t, "separator spans", joined.Spans(), []Span{
		{Start: 1, End: 2, Style: "bold"},
		{Start: 1, End: 2, Style: "red"},
	})

	// Joining single line and empty lines.
	single := NewText("|").Join(NewText("solo"))
	if single.Plain() != "solo" {
		t.Fatalf("single join: %q", single.Plain())
	}
	withEmpty := NewText("|").Join(NewText(""), NewText("b"))
	if withEmpty.Plain() != "|b" {
		t.Fatalf("join with empty first: %q", withEmpty.Plain())
	}
	// Joiner metadata is copied onto the result.
	styledJoiner := NewText("\n", WithTextStyle("red"), WithTextJustify(JustifyRight), WithTextEnd(""), WithTextTabSize(2))
	styledJoiner.Stylize("bold", 0, 1)
	result := styledJoiner.Join(NewText("a"), NewText("b"))
	if result.Plain() != "a\nb" || result.Style() != "red" || result.Justify() == nil || *result.Justify() != JustifyRight || result.End() != "" || result.TabSize() == nil || *result.TabSize() != 2 {
		t.Fatalf("join metadata: %q style=%v justify=%v end=%q tab=%v", result.Plain(), result.Style(), result.Justify(), result.End(), result.TabSize())
	}
	textTestAssertSpans(t, "joiner spans", result.Spans(), []Span{
		{Start: 1, End: 2, Style: "red"},
		{Start: 1, End: 2, Style: "bold"},
	})
}

// ---------------------------------------------------------------------------
// Splitting and dividing
// ---------------------------------------------------------------------------

func TestTextSplit(t *testing.T) {
	text := NewText("")
	text.Append("foo", "red")
	text.Append("\n")
	text.Append("bar", "green")
	text.Append("\n")
	split := text.Split("\n")
	if split.Len() != 2 {
		t.Fatalf("split len = %d", split.Len())
	}
	textTestAssertLines(t, "split", split, []textTestExpectedLine{
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []Span{{Start: 0, End: 3, Style: "green"}}},
	})

	single := NewText("foo").Split("\n")
	if single.Len() != 1 || !single.GetItem(0).Equal(NewText("foo")) {
		t.Fatal("split without separator should return a copy")
	}

	styled := NewText("Hello\nWorld")
	styled.Stylize("red")
	styled.Stylize("bold", 6)
	textTestAssertLines(t, "split no options", styled.Split("\n"), []textTestExpectedLine{
		{Plain: "Hello", Spans: []Span{{Start: 0, End: 5, Style: "red"}}},
		{Plain: "World", Spans: []Span{{Start: 0, End: 5, Style: "red"}, {Start: 0, End: 5, Style: "bold"}}},
	})
	textTestAssertLines(t, "split include separator", styled.Split("\n", SplitOptions{IncludeSeparator: true}), []textTestExpectedLine{
		{Plain: "Hello\n", Spans: []Span{{Start: 0, End: 6, Style: "red"}}},
		{Plain: "World", Spans: []Span{{Start: 0, End: 5, Style: "red"}, {Start: 0, End: 5, Style: "bold"}}},
	})

	trailing := NewText("")
	trailing.Append("foo\n", "red")
	trailing.Append("bar\n", "green")
	textTestAssertLines(t, "trailing default", trailing.Split("\n"), []textTestExpectedLine{
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []Span{{Start: 0, End: 3, Style: "green"}}},
	})
	textTestAssertLines(t, "trailing include sep", trailing.Split("\n", SplitOptions{IncludeSeparator: true}), []textTestExpectedLine{
		{Plain: "foo\n", Spans: []Span{{Start: 0, End: 4, Style: "red"}}},
		{Plain: "bar\n", Spans: []Span{{Start: 0, End: 4, Style: "green"}}},
	})
	textTestAssertLines(t, "trailing allow blank", trailing.Split("\n", SplitOptions{AllowBlank: true}), []textTestExpectedLine{
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []Span{{Start: 0, End: 3, Style: "green"}}},
		{Plain: "", Spans: nil},
	})
	textTestAssertLines(t, "trailing both", trailing.Split("\n", SplitOptions{IncludeSeparator: true, AllowBlank: true}), []textTestExpectedLine{
		{Plain: "foo\n", Spans: []Span{{Start: 0, End: 4, Style: "red"}}},
		{Plain: "bar\n", Spans: []Span{{Start: 0, End: 4, Style: "green"}}},
		{Plain: "", Spans: nil},
	})
}

func TestTextSplitEdgeCases(t *testing.T) {
	// Only separators.
	lines := NewText("\n").Split("\n")
	if lines.Len() != 1 || lines.GetItem(0).Plain() != "" {
		t.Fatalf(`"\n".Split("\n") -> %s`, lines.Repr())
	}
	lines = NewText("\n\n").Split("\n")
	if lines.Len() != 2 {
		t.Fatalf(`"\n\n".Split("\n") len = %d`, lines.Len())
	}
	// Multi-character separator.
	lines = NewText("a--b--c").Split("--")
	if lines.Len() != 3 || lines.GetItem(0).Plain() != "a" || lines.GetItem(2).Plain() != "c" {
		t.Fatalf("multi-char split: %s", lines.Repr())
	}
	lines = NewText("a--b--").Split("--", SplitOptions{IncludeSeparator: true})
	if lines.Len() != 2 || lines.GetItem(0).Plain() != "a--" || lines.GetItem(1).Plain() != "b--" {
		t.Fatalf("multi-char include separator: %s", lines.Repr())
	}
	// Unicode separators and spans.
	text := NewText("é→ü→ö")
	text.Stylize("red", 2, 3)
	lines = text.Split("→")
	if lines.Len() != 3 || lines.GetItem(0).Plain() != "é" || lines.GetItem(1).Plain() != "ü" || lines.GetItem(2).Plain() != "ö" {
		t.Fatalf("unicode split: %s", lines.Repr())
	}
	textTestAssertSpans(t, "unicode split spans", lines.GetItem(1).Spans(), []Span{{Start: 0, End: 1, Style: "red"}})

	// Split copies justify and overflow onto the lines.
	justify := JustifyCenter
	overflow := OverflowCrop
	meta := NewText("a\nb", WithTextStyle("bold"))
	meta.SetJustify(&justify)
	meta.SetOverflow(&overflow)
	copied := meta.Split("\n")
	for _, line := range copied.All() {
		if line.Style() != "bold" || line.Justify() == nil || *line.Justify() != JustifyCenter ||
			line.Overflow() == nil || *line.Overflow() != OverflowCrop {
			t.Fatalf("split line metadata: style=%v justify=%v overflow=%v", line.Style(), line.Justify(), line.Overflow())
		}
	}
}

func TestTextSplitLines(t *testing.T) {
	text := NewText("one\ntwo\n")
	lines := text.SplitLines(SplitOptions{AllowBlank: true})
	if lines.Len() != 3 || lines.GetItem(2).Plain() != "" {
		t.Fatalf("SplitLines: %s", lines.Repr())
	}
	lines = text.SplitLines()
	if lines.Len() != 2 {
		t.Fatalf("SplitLines default: %s", lines.Repr())
	}
}

func TestTextDivide(t *testing.T) {
	lines := NewText("foo").Divide()
	if lines.Len() != 1 || !lines.GetItem(0).Equal(NewText("foo")) {
		t.Fatal("Divide() should return a single copy")
	}

	text := NewText("")
	text.Append("foo", "bold")
	lines = text.Divide(1, 2)
	textTestAssertLines(t, "divide foo", lines, []textTestExpectedLine{
		{Plain: "f", Spans: []Span{{Start: 0, End: 1, Style: "bold"}}},
		{Plain: "o", Spans: []Span{{Start: 0, End: 1, Style: "bold"}}},
		{Plain: "o", Spans: []Span{{Start: 0, End: 1, Style: "bold"}}},
	})

	text = NewText("")
	text.Append("foo", "red")
	text.Append("bar", "green")
	text.Append("baz", "blue")
	textTestAssertLines(t, "divide 8", text.Divide(8), []textTestExpectedLine{
		{Plain: "foobarba", Spans: []Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 6, Style: "green"}, {Start: 6, End: 8, Style: "blue"}}},
		{Plain: "z", Spans: []Span{{Start: 0, End: 1, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide 1", text.Divide(1), []textTestExpectedLine{
		{Plain: "f", Spans: []Span{{Start: 0, End: 1, Style: "red"}}},
		{Plain: "oobarbaz", Spans: []Span{{Start: 0, End: 2, Style: "red"}, {Start: 2, End: 5, Style: "green"}, {Start: 5, End: 8, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide 3", text.Divide(3), []textTestExpectedLine{
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "barbaz", Spans: []Span{{Start: 0, End: 3, Style: "green"}, {Start: 3, End: 6, Style: "blue"}}},
	})
	textTestAssertLines(t, "divide boundaries", text.Divide(0, 3, 6, 9), []textTestExpectedLine{
		{Plain: "", Spans: nil},
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{Plain: "bar", Spans: []Span{{Start: 0, End: 3, Style: "green"}}},
		{Plain: "baz", Spans: []Span{{Start: 0, End: 3, Style: "blue"}}},
		{Plain: "", Spans: nil},
	})
	textTestAssertLines(t, "divide duplicate offsets", text.Divide(2, 2, 4), []textTestExpectedLine{
		{Plain: "fo", Spans: []Span{{Start: 0, End: 2, Style: "red"}}},
		{Plain: "", Spans: nil},
		{Plain: "ob", Spans: []Span{{Start: 0, End: 1, Style: "red"}, {Start: 1, End: 2, Style: "green"}}},
		{Plain: "arbaz", Spans: []Span{{Start: 0, End: 2, Style: "green"}, {Start: 2, End: 5, Style: "blue"}}},
	})

	// No spans: simple slices.
	plain := NewText("abcdef")
	textTestAssertLines(t, "divide plain", plain.Divide(2, 4), []textTestExpectedLine{
		{Plain: "ab"}, {Plain: "cd"}, {Plain: "ef"},
	})

	// Unicode offsets.
	uni := NewText("わさびです")
	uni.Stylize("red", 1, 3)
	textTestAssertLines(t, "divide unicode", uni.Divide(2), []textTestExpectedLine{
		{Plain: "わさ", Spans: []Span{{Start: 1, End: 2, Style: "red"}}},
		{Plain: "びです", Spans: []Span{{Start: 0, End: 1, Style: "red"}}},
	})
}

func TestTextRightCrop(t *testing.T) {
	text := NewText("")
	text.Append("foobar", "red")
	text.RightCrop(3)
	if text.Plain() != "foo" || text.Len() != 3 {
		t.Fatalf("RightCrop: %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "right crop", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}})

	// Default is one character.
	text = NewText("abc")
	text.Stylize("bold")
	text.RightCrop()
	if text.Plain() != "ab" || text.Len() != 2 {
		t.Fatalf("RightCrop default: %q len=%d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "right crop default", text.Spans(), []Span{{Start: 0, End: 2, Style: "bold"}})
}

// ---------------------------------------------------------------------------
// Wrapping, fitting
// ---------------------------------------------------------------------------

func TestTextWrap(t *testing.T) {
	femaleMechanic := "👩\u200d🔧"
	tests := []struct {
		name  string
		text  string
		width int
		opts  WrapOptions
		want  []string
	}{
		{name: "wrap 3", text: "foo bar baz", width: 3, want: []string{"foo", "bar", "baz"}},
		{name: "wrap 4 left", text: "foo bar baz", width: 4, opts: WrapOptions{Justify: JustifyLeft}, want: []string{"foo ", "bar ", "baz "}},
		{name: "wrapped word longer than width", text: "1234 12345678", width: 7, want: []string{"1234 ", "1234567", "8"}},
		{name: "cjk", text: "わさび", width: 4, want: []string{"わさ", "び"}},
		{name: "cjk mid character", text: "わさび", width: 3, want: []string{"わ", "さ", "び"}},
		{name: "cjk mixed", text: "123ありがとうございました", width: 8, want: []string{"123あり", "がとうご", "ざいまし", "た"}},
		{name: "long", text: "abracadabra", width: 4, opts: WrapOptions{Justify: JustifyLeft}, want: []string{"abra", "cada", "bra "}},
		{name: "long multi codepoint", text: strings.Repeat(femaleMechanic, 5), width: 4, opts: WrapOptions{Justify: JustifyLeft}, want: []string{
			strings.Repeat(femaleMechanic, 2),
			strings.Repeat(femaleMechanic, 2),
			femaleMechanic + "  ",
		}},
		{name: "overflow ellipsis", text: "Some more words", width: 4, opts: WrapOptions{Overflow: OverflowEllipsis}, want: []string{"Some", "more", "wor…"}},
		{name: "overflow long", text: strings.Repeat("bigword", 10), width: 4, opts: WrapOptions{Overflow: OverflowEllipsis}, want: []string{"big…"}},
		{name: "long words", text: "XX 12345678912", width: 4, want: []string{"XX ", "1234", "5678", "912"}},
		{name: "long words 2", text: "Hello, World...123", width: 10, want: []string{"Hello, ", "World...12", "3"}},
		{name: "long words followed by other words", text: "123 12345678 123 123", width: 6, want: []string{"123 ", "123456", "78 123", "123"}},
		{name: "long word after full line word", text: "123456 12345678 123 123", width: 6, want: []string{"123456", "123456", "78 123", "123"}},
		{name: "multiple consecutive spaces", text: "123456    12345678 123 123", width: 6, want: []string{"123456", "123456", "78 123", "123"}},
		{name: "multi codepoint", text: strings.Repeat(femaleMechanic, 6) + " " + strings.Repeat(femaleMechanic, 4), width: 12, want: []string{
			strings.Repeat(femaleMechanic, 6),
			strings.Repeat(femaleMechanic, 4),
		}},
		{name: "long words justify left", text: "X 123456789", width: 4, opts: WrapOptions{Justify: JustifyLeft}, want: []string{"X   ", "1234", "5678", "9   "}},
		{name: "leading and trailing whitespace", text: "   123  456 789   ", width: 4, want: []string{"   1", "23  ", "456 ", "789 "}},
		{name: "tabs", text: "foo\tbar", width: 4, opts: WrapOptions{Justify: JustifyLeft}, want: []string{"foo ", "bar "}},
		{name: "center", text: "foo bar baz", width: 10, opts: WrapOptions{Justify: JustifyCenter}, want: []string{" foo bar  ", "   baz    "}},
		{name: "right", text: "foo bar baz", width: 10, opts: WrapOptions{Justify: JustifyRight}, want: []string{"   foo bar", "       baz"}},
		{name: "full", text: "foo bar baz qux", width: 12, opts: WrapOptions{Justify: JustifyFull}, want: []string{"foo bar  baz", "qux"}},
		{name: "full single line", text: " foo  bar ", width: 12, opts: WrapOptions{Justify: JustifyFull}, want: []string{" foo  bar "}},
		{name: "full no padding", text: "foo bar baz", width: 4, opts: WrapOptions{Justify: JustifyFull}, want: []string{"foo", "bar", "baz"}},
		{name: "full exact width", text: "X Y Z W", width: 8, opts: WrapOptions{Justify: JustifyFull}, want: []string{"X Y Z W"}},
		{name: "no wrap crops", text: "hello", width: 3, opts: WrapOptions{NoWrap: textTestBoolPtr(true)}, want: []string{"hel"}},
		{name: "no wrap ellipsis", text: "hello", width: 3, opts: WrapOptions{NoWrap: textTestBoolPtr(true), Overflow: OverflowEllipsis}, want: []string{"he…"}},
		{name: "overflow ignore", text: "hello", width: 3, opts: WrapOptions{Overflow: OverflowIgnore}, want: []string{"hello"}},
		{name: "no wrap overflow ignore", text: "hello world", width: 3, opts: WrapOptions{NoWrap: textTestBoolPtr(true), Overflow: OverflowIgnore}, want: []string{"hello world"}},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			lines := NewText(testCase.text).Wrap(nil, testCase.width, testCase.opts)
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
	text := NewText("foo bar baz")
	text.SetJustify(justifyPtrForTextTest(JustifyLeft))
	lines := text.Wrap(nil, 4)
	want := []string{"foo ", "bar ", "baz "}
	for index, expected := range want {
		if got := lines.GetItem(index).Plain(); got != expected {
			t.Fatalf("line %d = %q, want %q", index, got, expected)
		}
	}

	// Options override the text's justify.
	center := NewText("foo bar baz")
	center.SetJustify(justifyPtrForTextTest(JustifyCenter))
	lines = center.Wrap(nil, 10, WrapOptions{Justify: JustifyRight})
	if lines.GetItem(0).Plain() != "   foo bar" {
		t.Fatalf("option justify did not override text justify: %q", lines.GetItem(0).Plain())
	}

	// overflow from the text is used when no option is given.
	ellipsis := NewText("Some more words", WithTextOverflow(OverflowEllipsis))
	lines = ellipsis.Wrap(nil, 4)
	if lines.GetItem(2).Plain() != "wor…" {
		t.Fatalf("text overflow: %q", lines.GetItem(2).Plain())
	}

	// tab size from the text is only used via explicit ExpandTabs; Wrap takes
	// the tab size option (default 8).
	tabbed := NewText("a\tb")
	lines = tabbed.Wrap(nil, 4, WrapOptions{TabSize: 4})
	if lines.GetItem(0).Plain() != "a   " || lines.GetItem(1).Plain() != "b" {
		t.Fatalf("tab size option: %q", lines.GetItem(0).Plain())
	}
	lines = NewText("a\tb").Wrap(nil, 10)
	if lines.GetItem(0).Plain() != "a       b" {
		t.Fatalf("default tab size: %q", lines.GetItem(0).Plain())
	}
}

func TestTextWrapSpans(t *testing.T) {
	text := NewText("foo bar baz")
	text.SetStyle("b")
	lines := text.Wrap(nil, 4, WrapOptions{Justify: JustifyFull})
	textTestAssertLines(t, "wrap styled full", lines, []textTestExpectedLine{
		{Plain: "foo", Spans: []Span{{Start: 0, End: 3, Style: "b"}}},
		{Plain: "bar", Spans: []Span{{Start: 0, End: 3, Style: "b"}}},
		{Plain: "baz"},
	})

	// Spans survive wrapping.
	spanned := NewText("hello world")
	spanned.Stylize("bold", 0, 5)
	lines = spanned.Wrap(nil, 7)
	textTestAssertLines(t, "wrap spans", lines, []textTestExpectedLine{
		{Plain: "hello ", Spans: []Span{{Start: 0, End: 5, Style: "bold"}}},
		{Plain: "world"},
	})

	// Styled text wrapping with full justification: the space style matches
	// the surrounding words when they agree, otherwise the line's style.
	mixed := NewText("")
	mixed.Append("foo", "red")
	mixed.Append(" bar", "blue")
	mixed.Append(" baz", "red")
	// With a single line, full justification skips the only line.
	lines = mixed.Wrap(nil, 13, WrapOptions{Justify: JustifyFull})
	textTestAssertLines(t, "wrap mixed single line", lines, []textTestExpectedLine{
		{Plain: "foo bar baz", Spans: []Span{{Start: 0, End: 3, Style: "red"}, {Start: 3, End: 7, Style: "blue"}, {Start: 7, End: 11, Style: "red"}}},
	})
	// With multiple lines, the first line is fully justified.
	lines = mixed.Wrap(nil, 8, WrapOptions{Justify: JustifyFull})
	textTestAssertLines(t, "wrap mixed full", lines, []textTestExpectedLine{
		{Plain: "foo  bar", Spans: []Span{{Start: 0, End: 3, Style: "red"}, {Start: 5, End: 8, Style: "blue"}}},
		{Plain: "baz", Spans: []Span{{Start: 0, End: 3, Style: "red"}}},
	})
}

func TestTextFit(t *testing.T) {
	text := NewText("Hello\nWorld")
	lines := text.Fit(3)
	textTestAssertLines(t, "fit", lines, []textTestExpectedLine{
		{Plain: "Hel"}, {Plain: "Wor"},
	})
	// Short lines are padded.
	short := NewText("ab\ncde")
	lines = short.Fit(5)
	textTestAssertLines(t, "fit pad", lines, []textTestExpectedLine{
		{Plain: "ab   "}, {Plain: "cde  "},
	})
	// Trailing newline does not add an extra line (split drops blanks).
	lines = NewText("a\n").Fit(2)
	if lines.Len() != 1 || lines.GetItem(0).Plain() != "a " {
		t.Fatalf("fit trailing newline: %s", lines.Repr())
	}
}

// ---------------------------------------------------------------------------
// Tabs
// ---------------------------------------------------------------------------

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
		text := NewText(testCase.text, WithTextTabSize(testCase.size))
		text.ExpandTabs()
		if text.Plain() != testCase.want {
			t.Fatalf("ExpandTabs(%q, %d) = %q, want %q", testCase.text, testCase.size, text.Plain(), testCase.want)
		}
	}
	// Explicit tab size overrides the text's setting.
	text := NewText("\tHello\tWorld", WithTextTabSize(8))
	text.ExpandTabs(4)
	if text.Plain() != "    Hello   World" {
		t.Fatalf("explicit tab size: %q", text.Plain())
	}
	// Without any tab size, 8 is used.
	text = NewText("\tx")
	text.ExpandTabs()
	if text.Plain() != "        x" {
		t.Fatalf("default tab size: %q", text.Plain())
	}
	// Style is untouched when there are no tabs.
	styled := NewText("No Tabs", WithTextStyle("bold"))
	styled.ExpandTabs()
	if styled.Plain() != "No Tabs" || styled.Style() != "bold" {
		t.Fatalf("no tabs: %q style=%v", styled.Plain(), styled.Style())
	}
}

func TestTextExpandTabsSpans(t *testing.T) {
	tests := []struct {
		name  string
		text  *Text
		size  int
		want  string
		spans []Span
	}{
		{
			name:  "bold foo tab bar",
			text:  styleTextForTabsTest("bold", "foo\tbar"),
			size:  4,
			want:  "foo bar",
			spans: []Span{{Start: 0, End: 4, Style: "bold"}, {Start: 4, End: 7, Style: "bold"}},
		},
		{
			name:  "bold tab bar",
			text:  styleTextForTabsTest("bold", "\tbar"),
			size:  4,
			want:  "    bar",
			spans: []Span{{Start: 0, End: 4, Style: "bold"}, {Start: 4, End: 7, Style: "bold"}},
		},
		{
			name:  "bold x tab y",
			text:  styleTextForTabsTest("bold", "X\tY"),
			size:  8,
			want:  "X       Y",
			spans: []Span{{Start: 0, End: 8, Style: "bold"}, {Start: 8, End: 9, Style: "bold"}},
		},
		{
			name:  "emoji tab",
			text:  styleTextForTabsTest("bold", "💩\t💩"),
			size:  8,
			want:  "💩      💩",
			spans: []Span{{Start: 0, End: 7, Style: "bold"}, {Start: 7, End: 8, Style: "bold"}},
		},
		{
			name:  "emoji x4 tab",
			text:  styleTextForTabsTest("bold", "💩💩💩💩\t💩"),
			size:  8,
			want:  "💩💩💩💩        💩",
			spans: []Span{{Start: 0, End: 12, Style: "bold"}, {Start: 12, End: 13, Style: "bold"}},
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
	multi := NewText("")
	multi.Append("foo\tbar\n", "red")
	multi.Append("egg\tbaz", "green")
	multi.ExpandTabs(8)
	if multi.Plain() != "foo     bar\negg     baz" {
		t.Fatalf("Plain() = %q", multi.Plain())
	}
	textTestAssertSpans(t, "multi span", multi.Spans(), []Span{
		{Start: 0, End: 8, Style: "red"},
		{Start: 8, End: 12, Style: "red"},
		{Start: 12, End: 20, Style: "green"},
		{Start: 20, End: 23, Style: "green"},
	})

	// A span starting after the tab is preserved.
	after := NewText("\tbar")
	after.Stylize("bold", 1, 4)
	after.ExpandTabs(4)
	if after.Plain() != "    bar" {
		t.Fatalf("Plain() = %q", after.Plain())
	}
	textTestAssertSpans(t, "span after tab", after.Spans(), []Span{{Start: 4, End: 7, Style: "bold"}})
}

func styleTextForTabsTest(style, text string) *Text {
	result := NewText(text)
	result.Stylize(style)
	return result
}

// ---------------------------------------------------------------------------
// Truncation
// ---------------------------------------------------------------------------

func TestTextTruncate(t *testing.T) {
	tests := []struct {
		input    string
		width    int
		overflow OverflowMethod
		want     string
	}{
		{input: "Hello", width: 10, want: "Hello"},
		{input: "Hello", width: 5, want: "Hello"},
		{input: "Hello", width: 4, overflow: OverflowEllipsis, want: "Hel…"},
		{input: "Hello", width: 3, overflow: OverflowEllipsis, want: "He…"},
		{input: "Hello", width: 2, overflow: OverflowEllipsis, want: "H…"},
		{input: "Hello", width: 1, overflow: OverflowEllipsis, want: "…"},
		{input: "Hello", width: 4, want: "Hell"},
		{input: "Hello", width: 3, overflow: OverflowIgnore, want: "Hello"},
	}
	for _, testCase := range tests {
		text := NewText(testCase.input)
		text.Truncate(testCase.width, TruncateOptions{Overflow: testCase.overflow})
		if text.Plain() != testCase.want {
			t.Fatalf("Truncate(%q, %d, %q) = %q, want %q", testCase.input, testCase.width, testCase.overflow, text.Plain(), testCase.want)
		}
	}
}

func TestTextTruncatePad(t *testing.T) {
	tests := []struct {
		input string
		width int
		ov    OverflowMethod
		want  string
	}{
		{input: "Hello", width: 5, ov: OverflowEllipsis, want: "Hello"},
		{input: "Hello", width: 10, ov: OverflowEllipsis, want: "Hello     "},
		{input: "Hello", width: 3, ov: OverflowEllipsis, want: "He…"},
		{input: "Hello", width: 3, want: "Hel"},
		{input: "hello", width: 3, ov: OverflowIgnore, want: "hello"},
	}
	for _, testCase := range tests {
		text := NewText(testCase.input)
		text.Truncate(testCase.width, TruncateOptions{Overflow: testCase.ov, Pad: true})
		if text.Plain() != testCase.want {
			t.Fatalf("Truncate pad(%q, %d, %q) = %q, want %q", testCase.input, testCase.width, testCase.ov, text.Plain(), testCase.want)
		}
	}
}

func TestTextTruncateSpans(t *testing.T) {
	text := NewText("Hello World")
	text.Stylize("bold", 0, 5)
	text.Truncate(3, TruncateOptions{Overflow: OverflowEllipsis})
	if text.Plain() != "He…" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
	textTestAssertSpans(t, "truncate spans", text.Spans(), []Span{{Start: 0, End: 3, Style: "bold"}})

	// The text's own overflow is used when no option is supplied.
	ellipsis := NewText("Hello", WithTextOverflow(OverflowEllipsis))
	ellipsis.Truncate(4)
	if ellipsis.Plain() != "Hel…" {
		t.Fatalf("text overflow: %q", ellipsis.Plain())
	}
	// Ignore overflow leaves the text alone even when padding is requested.
	ignore := NewText("Hello", WithTextOverflow(OverflowIgnore))
	ignore.Truncate(3, TruncateOptions{Pad: true})
	if ignore.Plain() != "Hello" {
		t.Fatalf("ignore overflow: %q", ignore.Plain())
	}
}

// ---------------------------------------------------------------------------
// Indentation
// ---------------------------------------------------------------------------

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
		if got := NewText(testCase.text).DetectIndentation(); got != testCase.want {
			t.Fatalf("DetectIndentation(%q) = %d, want %d", testCase.text, got, testCase.want)
		}
	}
}

func TestTextWithIndentGuides(t *testing.T) {
	source := "for a in range(10):\n    print(a)\n\nfoo = [\n    1,\n    {\n        2\n    }\n]\n\n"
	result := NewText(source).WithIndentGuides()
	want := "for a in range(10):\n│   print(a)\n\nfoo = [\n│   1,\n│   {\n│   │   2\n│   }\n]\n\n"
	if result.Plain() != want {
		t.Fatalf("WithIndentGuides plain = %q, want %q", result.Plain(), want)
	}
	// Original untouched.
	if NewText(source).Plain() == result.Plain() {
		t.Fatal("source text should not be modified")
	}
	// Explicit options.
	custom := NewText(source).WithIndentGuides(IndentGuidesOptions{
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
	tabbed := NewText("a\n\tb")
	guided := tabbed.WithIndentGuides(IndentGuidesOptions{IndentSize: textTestIntPtr(4)})
	if guided.Plain() != "a\n│   │   b" {
		t.Fatalf("tabbed guides = %q", guided.Plain())
	}
}

// ---------------------------------------------------------------------------
// Indexing and slicing
// ---------------------------------------------------------------------------

func TestTextGetItemAndSlice(t *testing.T) {
	text := NewText("")
	text.Append("foo ")
	text.Stylize("red")
	text.Append("bar")
	text.Stylize("bold", 4, 7)

	first := text.GetItem(0)
	if first.Plain() != "f" || first.End() != "" {
		t.Fatalf("GetItem(0) = %q end=%q", first.Plain(), first.End())
	}
	textTestAssertSpans(t, "GetItem(0)", first.Spans(), []Span{{Start: 0, End: 1, Style: "red"}})

	fourth := text.GetItem(4)
	if fourth.Plain() != "b" {
		t.Fatalf("GetItem(4) = %q", fourth.Plain())
	}
	textTestAssertSpans(t, "GetItem(4)", fourth.Spans(), []Span{{Start: 0, End: 1, Style: "bold"}})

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
		spans       []Span
	}{
		{start: 0, stop: 3, plain: "foo", spans: []Span{{Start: 0, End: 3, Style: "red"}}},
		{start: 0, stop: 4, plain: "foo ", spans: []Span{{Start: 0, End: 4, Style: "red"}}},
		{start: 0, stop: 5, plain: "foo b", spans: []Span{{Start: 0, End: 4, Style: "red"}, {Start: 4, End: 5, Style: "bold"}}},
		{start: 4, stop: 7, plain: "bar", spans: []Span{{Start: 0, End: 3, Style: "bold"}}},
		{start: 4, stop: 100, plain: "bar", spans: []Span{{Start: 0, End: 3, Style: "bold"}}},
		{start: -2, stop: 100, plain: "ar", spans: []Span{{Start: 0, End: 2, Style: "bold"}}},
		{start: 4, stop: 2, plain: "", spans: nil},
		{start: 2, stop: 4, plain: "o ", spans: []Span{{Start: 0, End: 2, Style: "red"}}},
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
	text := NewText("abc")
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

// ---------------------------------------------------------------------------
// Markup
// ---------------------------------------------------------------------------

func TestTextMarkup(t *testing.T) {
	if got := NewText("").Markup(); got != "" {
		t.Fatalf("empty markup = %q", got)
	}
	if got := NewText("foo").Markup(); got != "foo" {
		t.Fatalf("markup = %q", got)
	}
	if got := NewText("foo", WithTextStyle("bold")).Markup(); got != "[bold]foo[/bold]" {
		t.Fatalf("markup = %q", got)
	}
	styled := NewText("foo bar")
	styled.Stylize("red", 4, 7)
	styled.SetStyle("bold")
	if got := styled.Markup(); got != "[bold]foo [red]bar[/red][/bold]" {
		t.Fatalf("markup = %q", got)
	}
	if got := NewText("[bold]foo").Markup(); got != `\[bold]foo` {
		t.Fatalf("markup = %q", got)
	}
	if got := NewText("foo [red]bar[/red]").Markup(); got != `foo \[red]bar\[/red]` {
		t.Fatalf("markup = %q", got)
	}
	if got := NewText(`a\\[bold]x`).Markup(); got != `a\\\\\[bold]x` {
		t.Fatalf("markup = %q", got)
	}
	if got := NewText("trailing\\").Markup(); got != `trailing\\` {
		t.Fatalf("markup trailing backslash = %q", got)
	}
	// Style values are rendered with their style definition.
	fromStyle := NewText("x")
	fromStyle.Stylize(NewStyle(WithBold(true), WithColor("red")))
	if got := fromStyle.Markup(); got != "[bold red]x[/bold red]" {
		t.Fatalf("markup with Style = %q", got)
	}
	// Overlapping spans close in insertion order.
	overlap := NewText("abc")
	overlap.Stylize("bold", 0, 2)
	overlap.Stylize("italic", 1, 3)
	if got := overlap.Markup(); got != "[bold]a[italic]b[/bold]c[/italic]" {
		t.Fatalf("overlap markup = %q", got)
	}
}

// ---------------------------------------------------------------------------
// Rendering
// ---------------------------------------------------------------------------

func TestTextRenderSegments(t *testing.T) {
	text := NewText("foo bar")
	text.Stylize("red", 0, 3)
	segments := text.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "render.0", segments[0], "foo", textTestStylePtr(NewStyle(WithColor("red"))))
	textTestAssertSegment(t, "render.1", segments[1], " bar", textTestStylePtr(NullStyle()))

	segments = text.RenderSegments(nil, "\n")
	if len(segments) != 3 {
		t.Fatalf("segments with end = %v", segments)
	}
	textTestAssertSegment(t, "render end", segments[2], "\n", nil)

	// No spans: a single unstyled segment.
	plain := NewText("foo bar baz")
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
	segments = NewText("").RenderSegments(nil)
	if len(segments) != 1 || segments[0].Text != "" || segments[0].Style != nil {
		t.Fatalf("empty segments = %v", segments)
	}
	segments = NewText("").RenderSegments(nil, "x")
	if len(segments) != 2 {
		t.Fatalf("empty segments with end = %v", segments)
	}
	textTestAssertSegment(t, "empty end", segments[1], "x", nil)

	// Overlapping spans combine styles.
	overlap := NewText("abc", WithTextSpans(
		Span{Start: 0, End: 1, Style: "red"},
		Span{Start: 0, End: 2, Style: "bold"},
		Span{Start: 1, End: 3, Style: "italic"},
	))
	segments = overlap.RenderSegments(nil)
	if len(segments) != 3 {
		t.Fatalf("overlap segments = %v", segments)
	}
	textTestAssertSegment(t, "overlap 0", segments[0], "a", textTestStylePtr(MustParseStyle("bold red")))
	textTestAssertSegment(t, "overlap 1", segments[1], "b", textTestStylePtr(MustParseStyle("bold italic")))
	textTestAssertSegment(t, "overlap 2", segments[2], "c", textTestStylePtr(MustParseStyle("italic")))

	// Without spans the base style is not applied (matching Python's early
	// return in Text.render); with spans it combines with the span styles.
	base := NewText("foo bar")
	base.SetStyle(MustParseStyle("bold"))
	segments = base.RenderSegments(nil)
	if len(segments) != 1 || segments[0].Style != nil {
		t.Fatalf("base style without spans = %v", segments)
	}
	base.Stylize("italic", 0, 1)
	segments = base.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("base style segments = %v", segments)
	}
	textTestAssertSegment(t, "base style 0", segments[0], "f", textTestStylePtr(MustParseStyle("bold italic")))
	textTestAssertSegment(t, "base style 1", segments[1], "oo bar", textTestStylePtr(MustParseStyle("bold")))

	// Null style string renders as null style (not nil), one segment per
	// span boundary.
	nullStyled := NewText("ab")
	nullStyled.Stylize("none", 0, 1)
	segments = nullStyled.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("null style segments = %v", segments)
	}
	textTestAssertSegment(t, "null style a", segments[0], "a", textTestStylePtr(NullStyle()))
	textTestAssertSegment(t, "null style b", segments[1], "b", textTestStylePtr(NullStyle()))

	// Spans with invalid style strings fall back to the null style.
	invalid := NewText("ab")
	invalid.SetSpans([]Span{{Start: 0, End: 1, Style: "not-a-style"}})
	segments = invalid.RenderSegments(nil)
	if len(segments) != 2 {
		t.Fatalf("invalid style segments = %v", segments)
	}
	textTestAssertSegment(t, "invalid style a", segments[0], "a", textTestStylePtr(NullStyle()))
}

func textTestConsoleOptions(width int) ConsoleOptions {
	return ConsoleOptions{Size: Size{Width: width, Height: 25}, MinWidth: 1, MaxWidth: width, IsTerminal: true, Encoding: "utf-8", MaxHeight: 25}
}

func textTestRenderSimple(t *testing.T, text *Text, options ConsoleOptions) []Segment {
	t.Helper()
	return text.Render(nil, options)
}

func TestTextRender(t *testing.T) {
	tests := []struct {
		name    string
		text    *Text
		width   int
		justify *JustifyMethod
		over    *OverflowMethod
		noWrap  *bool
		want    string
	}{
		{name: "fold", text: NewText("hello world"), width: 5, want: "hello\nworld\n"},
		{name: "center text setting", text: func() *Text {
			txt := NewText("hello world")
			txt.SetJustify(justifyPtrForTextTest(JustifyCenter))
			return txt
		}(), width: 10, want: "  hello   \n  world   \n"},
		{name: "full text setting", text: func() *Text {
			txt := NewText("foo bar baz")
			txt.SetJustify(justifyPtrForTextTest(JustifyFull))
			return txt
		}(), width: 8, want: "foo  bar\nbaz\n"},
		{name: "no wrap option", text: NewText("hello world"), width: 5, noWrap: textTestBoolPtr(true), want: "hello\n"},
		{name: "no wrap ellipsis", text: NewText("hello world"), width: 5, noWrap: textTestBoolPtr(true), over: textOverflowPtrForTest(OverflowEllipsis), want: "hell…\n"},
		{name: "overflow option", text: NewText("hello world"), width: 5, over: textOverflowPtrForTest(OverflowEllipsis), want: "hello\nworld\n"},
		{name: "tabs default", text: NewText("hello\tworld"), width: 20, want: "hello   world\n"},
		{name: "tabs text size", text: NewText("hello\tworld", WithTextTabSize(4)), width: 20, want: "hello   world\n"},
		{name: "multi lines", text: NewText("foo\nbar"), width: 80, want: "foo\nbar\n"},
		{name: "empty end", text: NewText("foo", WithTextEnd("")), width: 80, want: "foo"},
		{name: "option justify", text: NewText("foo"), width: 10, justify: justifyPtrForTextTest(JustifyCenter), want: "   foo    \n"},
		{name: "text justify wins", text: func() *Text {
			txt := NewText("foo")
			txt.SetJustify(justifyPtrForTextTest(JustifyRight))
			return txt
		}(), width: 10, justify: justifyPtrForTextTest(JustifyCenter), want: "       foo\n"},
		{name: "text overflow", text: NewText("foo bar baz", WithTextOverflow(OverflowEllipsis)), width: 8, want: "foo bar \nbaz\n"},
		{name: "cjk", text: NewText("わさび"), width: 4, want: "わさ\nび\n"},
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

func textOverflowPtrForTest(value OverflowMethod) *OverflowMethod { return &value }

func justifyPtrForTextTest(value JustifyMethod) *JustifyMethod { return &value }

func TestTextRenderStyledSegments(t *testing.T) {
	// Style spans across wrapped lines: the newline between lines carries the
	// null style, the trailing end newline is unstyled (nil).
	text := NewText("hello")
	text.Stylize("bold", 0, 5)
	segments := text.Render(nil, textTestConsoleOptions(3))
	if len(segments) != 4 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "styled line 1", segments[0], "hel", textTestStylePtr(MustParseStyle("bold")))
	textTestAssertSegment(t, "styled newline", segments[1], "\n", textTestStylePtr(NullStyle()))
	textTestAssertSegment(t, "styled line 2", segments[2], "lo", textTestStylePtr(MustParseStyle("bold")))
	textTestAssertSegment(t, "styled end", segments[3], "\n", nil)

	// Base style only.
	styled := NewText(" hello world ", WithTextStyle("white on blue"))
	segments = styled.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 2 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "base style seg", segments[0], " hello world ", textTestStylePtr(MustParseStyle("white on blue")))
	textTestAssertSegment(t, "base style end", segments[1], "\n", nil)

	// Text with empty end and spans.
	emptyEnd := NewText("Hello", WithTextEnd(""))
	emptyEnd.Stylize("bold")
	segments = emptyEnd.Render(nil, textTestConsoleOptions(10))
	if len(segments) != 1 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "empty end", segments[0], "Hello", textTestStylePtr(MustParseStyle("bold")))

	// Full justification with mixed styles.
	full := NewText("foo bar baz")
	full.SetJustify(justifyPtrForTextTest(JustifyFull))
	segments = full.Render(nil, textTestConsoleOptions(20))
	if len(segments) != 2 {
		t.Fatalf("full justify single line segments = %v", segments)
	}
	textTestAssertSegment(t, "full justify line", segments[0], "foo bar baz", nil)
	textTestAssertSegment(t, "full justify end", segments[1], "\n", nil)
}

func TestTextMeasure(t *testing.T) {
	measurement := NewText("Hello World!\nfoobarbaz").Measure(nil, ConsoleOptions{})
	if measurement.Minimum != 9 || measurement.Maximum != 12 {
		t.Fatalf("measurement = %+v, want 9,12", measurement)
	}
	measurement = NewText(" "+"\n"+"  "+"\n"+"   ").Measure(nil, ConsoleOptions{})
	if measurement.Minimum != 3 || measurement.Maximum != 3 {
		t.Fatalf("measurement = %+v, want 3,3", measurement)
	}
	measurement = NewText("").Measure(nil, ConsoleOptions{})
	if measurement.Minimum != 0 || measurement.Maximum != 0 {
		t.Fatalf("empty measurement = %+v", measurement)
	}
	measurement = NewText("wide  words").Measure(nil, ConsoleOptions{})
	if measurement.Minimum != 5 || measurement.Maximum != 11 {
		t.Fatalf("measurement = %+v, want 5,11", measurement)
	}
}

// ---------------------------------------------------------------------------
// Assemble, styled, parts
// ---------------------------------------------------------------------------

func TestTextStyledAndAssemble(t *testing.T) {
	styled := TextStyled("foo", "bold red")
	if styled.Style() != "" || styled.Plain() != "foo" {
		t.Fatalf("style=%v plain=%q", styled.Style(), styled.Plain())
	}
	textTestAssertSpans(t, "styled", styled.Spans(), []Span{{Start: 0, End: 3, Style: "bold red"}})

	styledWithOptions := TextStyled("foo", "bold", WithTextJustify(JustifyCenter), WithTextOverflow(OverflowCrop))
	if styledWithOptions.Justify() == nil || *styledWithOptions.Justify() != JustifyCenter ||
		styledWithOptions.Overflow() == nil || *styledWithOptions.Overflow() != OverflowCrop {
		t.Fatal("TextStyled options not applied")
	}

	assembled := TextAssemble([]any{"foo", TextPart{Text: "bar", Style: "bold"}})
	if assembled.Plain() != "foobar" {
		t.Fatalf("Plain() = %q", assembled.Plain())
	}
	textTestAssertSpans(t, "assemble", assembled.Spans(), []Span{{Start: 3, End: 6, Style: "bold"}})
	// Assemble defaults tab_size to 8.
	if tabSize := assembled.TabSize(); tabSize == nil || *tabSize != 8 {
		t.Fatalf("assemble tab size = %v", tabSize)
	}

	// Text parts and mixed parts.
	inner := NewText("!</", WithTextStyle("italic"))
	assembled = TextAssemble([]any{
		"a",
		inner,
		TextPart{Text: "b", Style: "red"},
		TextPart{Text: "c"},
	}, WithTextStyle("bold"), WithTextMeta(map[string]any{"key": "value"}))
	if assembled.Plain() != "a!</bc" {
		t.Fatalf("Plain() = %q", assembled.Plain())
	}
	textTestAssertSpans(t, "assemble mixed", assembled.Spans(), []Span{
		{Start: 1, End: 4, Style: "italic"},
		{Start: 4, End: 5, Style: "red"},
		{Start: 0, End: 6, Style: StyleFromMeta(map[string]any{"key": "value"})},
	})
	if assembled.Style() != "bold" {
		t.Fatalf("style = %v", assembled.Style())
	}
	// Assemble with empty meta: no span.
	noMeta := TextAssemble([]any{"x"}, WithTextMeta(map[string]any{}))
	if len(noMeta.Spans()) != 0 {
		t.Fatalf("empty meta spans = %s", textTestFormatSpans(noMeta.Spans()))
	}
	// Option tab size overrides default.
	customTab := TextAssemble([]any{"\tx"}, WithTextTabSize(4))
	if tabSize := customTab.TabSize(); tabSize == nil || *tabSize != 4 {
		t.Fatalf("custom tab size = %v", tabSize)
	}
}

func TestTextPartStyleFalsy(t *testing.T) {
	assembled := TextAssemble([]any{TextPart{Text: "abc", Style: ""}})
	if assembled.Plain() != "abc" || len(assembled.Spans()) != 0 {
		t.Fatalf("falsy part style: %q %s", assembled.Plain(), textTestFormatSpans(assembled.Spans()))
	}
}

// ---------------------------------------------------------------------------
// Lines container
// ---------------------------------------------------------------------------

func TestTextLinesBasics(t *testing.T) {
	lines := NewLines(NewText("foo"), NewText("bar"))
	if lines.Len() != 2 {
		t.Fatalf("Len() = %d", lines.Len())
	}
	if lines.GetItem(0).Plain() != "foo" || lines.GetItem(-1).Plain() != "bar" {
		t.Fatal("GetItem returned wrong line")
	}
	lines.Append(NewText("baz"))
	if lines.Len() != 3 || lines.GetItem(2).Plain() != "baz" {
		t.Fatal("Append failed")
	}
	lines.Extend([]*Text{NewText("qux")})
	if lines.Len() != 4 || lines.GetItem(3).Plain() != "qux" {
		t.Fatal("Extend failed")
	}
	lines.SetItem(1, NewText("BAR"))
	if lines.GetItem(1).Plain() != "BAR" {
		t.Fatal("SetItem failed")
	}
	lines.SetItem(-1, NewText("QUX"))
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
	empty := NewLines()
	if empty.Len() != 0 || !strings.HasPrefix(empty.Repr(), "Lines([") {
		t.Fatal("empty Lines")
	}
}

func TestTextLinesJustify(t *testing.T) {
	lines := NewLines(NewText("foo", WithTextStyle("b")), NewText("test", WithTextStyle("b")))
	lines.Justify(nil, 10, JustifyOptions{Justify: JustifyLeft})
	textTestAssertLines(t, "left", lines, []textTestExpectedLine{{Plain: "foo       "}, {Plain: "test      "}})
	lines.Justify(nil, 10, JustifyOptions{Justify: JustifyCenter})
	textTestAssertLines(t, "center", lines, []textTestExpectedLine{{Plain: "   foo    "}, {Plain: "   test   "}})
	lines.Justify(nil, 10, JustifyOptions{Justify: JustifyRight})
	textTestAssertLines(t, "right", lines, []textTestExpectedLine{{Plain: "       foo"}, {Plain: "      test"}})

	// Defaults: justify "left", overflow "fold".
	defaulted := NewLines(NewText("foo"))
	defaulted.Justify(nil, 5)
	if defaulted.GetItem(0).Plain() != "foo  " {
		t.Fatalf("default justify = %q", defaulted.GetItem(0).Plain())
	}
	// Unknown justify method is a no-op.
	noop := NewLines(NewText("foo"))
	noop.Justify(nil, 5, JustifyOptions{Justify: JustifyDefault})
	if noop.GetItem(0).Plain() != "foo" {
		t.Fatalf("default justify method changed text: %q", noop.GetItem(0).Plain())
	}
}

func TestTextLinesJustifyFull(t *testing.T) {
	lines := NewLines(NewText("foo bar", WithTextStyle("b")), NewText("test", WithTextStyle("b")))
	lines.Justify(nil, 7, JustifyOptions{Justify: JustifyFull})
	// The last line is not justified.
	if lines.GetItem(1).Plain() != "test" || lines.GetItem(1).Style() != "b" {
		t.Fatalf("last line = %q style=%v", lines.GetItem(1).Plain(), lines.GetItem(1).Style())
	}
	first := lines.GetItem(0)
	if first.Plain() != "foo bar" {
		t.Fatalf("full first line = %q", first.Plain())
	}
	textTestAssertSpans(t, "full spans", first.Spans(), []Span{
		{Start: 0, End: 3, Style: "b"},
		{Start: 3, End: 4, Style: MustParseStyle("bold")},
		{Start: 4, End: 7, Style: "b"},
	})

	// Differently styled words: spaces use the line style when styles differ.
	mixed := NewText("")
	mixed.Append("foo", "red")
	mixed.Append(" bar", "blue")
	mixed.Append(" baz", "red")
	lines = NewLines(mixed, NewText("end"))
	lines.Justify(nil, 13, JustifyOptions{Justify: JustifyFull})
	textTestAssertLines(t, "full mixed", lines, []textTestExpectedLine{
		{Plain: "foo  bar  baz", Spans: []Span{{Start: 0, End: 3, Style: "red"}, {Start: 5, End: 8, Style: "blue"}, {Start: 10, End: 13, Style: "red"}}},
		{Plain: "end"},
	})

	// A single line needs no justification.
	single := NewLines(NewText("just me"))
	single.Justify(nil, 20, JustifyOptions{Justify: JustifyFull})
	if single.GetItem(0).Plain() != "just me" {
		t.Fatalf("single full line = %q", single.GetItem(0).Plain())
	}
}

func TestTextLinesJustifyOverflow(t *testing.T) {
	lines := NewLines(NewText("abcdef"))
	lines.Justify(nil, 4, JustifyOptions{Justify: JustifyLeft, Overflow: OverflowEllipsis})
	if lines.GetItem(0).Plain() != "abc…" {
		t.Fatalf("ellipsis justify = %q", lines.GetItem(0).Plain())
	}
	// Center with truncation.
	center := NewLines(NewText("abcdef"))
	center.Justify(nil, 4, JustifyOptions{Justify: JustifyCenter, Overflow: OverflowEllipsis})
	// Truncate to "abc…" (4 cells), rstrip, then pad: (4-4)//2 = 0.
	if center.GetItem(0).Plain() != "abc…" {
		t.Fatalf("center ellipsis = %q", center.GetItem(0).Plain())
	}
}

func TestTextLinesRender(t *testing.T) {
	lines := NewLines(NewText("foo"), NewText("bar"))
	segments := lines.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 4 {
		t.Fatalf("segments = %v", segments)
	}
	textTestAssertSegment(t, "lines 0", segments[0], "foo", nil)
	textTestAssertSegment(t, "lines 0 end", segments[1], "\n", nil)
	textTestAssertSegment(t, "lines 1", segments[2], "bar", nil)
	textTestAssertSegment(t, "lines 1 end", segments[3], "\n", nil)
}

// ---------------------------------------------------------------------------
// Renderables container
// ---------------------------------------------------------------------------

func TestTextRenderables(t *testing.T) {
	text := NewText("foo")
	renderables := NewRenderables(text)
	if renderables.Len() != 1 || len(renderables.All()) != 1 {
		t.Fatalf("renderables len=%d", renderables.Len())
	}
	renderables.Append(NewText("barbaz"))
	if renderables.Len() != 2 {
		t.Fatal("Append failed")
	}
	measurement := renderables.Measure(nil, ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 6 || measurement.Maximum != 6 {
		t.Fatalf("measurement = %+v, want 6,6", measurement)
	}
	segments := renderables.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 4 || segments[0].Text != "foo" || segments[1].Text != "\n" || segments[2].Text != "barbaz" || segments[3].Text != "\n" {
		t.Fatalf("segments = %v", segments)
	}

	empty := NewRenderables()
	measurement = empty.Measure(nil, ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 1 || measurement.Maximum != 1 {
		t.Fatalf("empty measurement = %+v, want 1,1", measurement)
	}
	if segments := empty.Render(nil, textTestConsoleOptions(80)); len(segments) != 0 {
		t.Fatalf("empty render = %v", segments)
	}
	// Strings and segments are accepted by the nil-console fallback.
	mixed := NewRenderables("plain", Segment{Text: "seg"})
	measurement = mixed.Measure(nil, ConsoleOptions{MaxWidth: 80})
	if measurement.Minimum != 5 || measurement.Maximum != 80 {
		t.Fatalf("mixed measurement = %+v", measurement)
	}
	segments = mixed.Render(nil, textTestConsoleOptions(80))
	if len(segments) != 3 || segments[0].Text != "plain" || segments[1].Text != "\n" || segments[2].Text != "seg" {
		t.Fatalf("mixed segments = %v", segments)
	}
}

// ---------------------------------------------------------------------------
// Panic / error cases
// ---------------------------------------------------------------------------

func TestTextPanics(t *testing.T) {
	cases := []struct {
		name string
		call func()
	}{
		{
			name: "split empty separator",
			call: func() { NewText("abc").Split("") },
		},
		{
			name: "pad invalid character",
			call: func() { NewText("abc").Pad(2, "ab") },
		},
		{
			name: "pad empty character",
			call: func() { NewText("abc").PadLeft(2, "") },
		},
		{
			name: "padRight invalid character",
			call: func() { NewText("abc").PadRight(2, "xy") },
		},
		{
			name: "lines getitem out of range",
			call: func() { NewLines(NewText("a")).GetItem(2) },
		},
		{
			name: "lines getitem negative out of range",
			call: func() { NewLines(NewText("a")).GetItem(-2) },
		},
		{
			name: "lines setitem out of range",
			call: func() { NewLines(NewText("a")).SetItem(5, NewText("b")) },
		},
		{
			name: "lines pop empty",
			call: func() { NewLines().Pop() },
		},
		{
			name: "assemble unsupported part",
			call: func() { TextAssemble([]any{42}) },
		},
		{
			name: "stylize too many range args",
			call: func() { NewText("abc").Stylize("red", 0, 1, 2) },
		},
		{
			name: "highlight regex invalid pattern",
			call: func() { NewText("abc").HighlightRegex("(", "red") },
		},
		{
			name: "highlight regex unsupported pattern type",
			call: func() { NewText("abc").HighlightRegex(42, "red") },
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
	text := NewText("foo")
	text.Align(AlignLeft, 3, "invalid")
	if text.Plain() != "foo" {
		t.Fatalf("Plain() = %q", text.Plain())
	}
}

// ---------------------------------------------------------------------------
// Misc coverage: String, Repr, CellLen, Text.Overflow etc.
// ---------------------------------------------------------------------------

func TestTextStringAndReprWithSpans(t *testing.T) {
	text := NewText("Hello")
	text.Stylize("bold", 0, 2)
	if text.String() != "Hello" {
		t.Fatalf("String() = %q", text.String())
	}
	if got, want := text.Repr(), "<text 'Hello' [Span(0, 2, 'bold')] ''>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	styled := NewText("foo", WithTextStyle("bold"))
	if got, want := styled.Repr(), "<text 'foo' [] 'bold'>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
	styleValue := NewText("foo", WithTextStyle(NewStyle(WithBold(true))))
	if got, want := styleValue.Repr(), "<text 'foo' [] Style(bold=True)>"; got != want {
		t.Fatalf("Repr() = %q, want %q", got, want)
	}
}

func TestTextZeroValueText(t *testing.T) {
	var text Text
	if text.Plain() != "" || text.Len() != 0 || text.Bool() || text.End() != "\n" || text.Style() != "" {
		t.Fatalf("zero value text: plain=%q len=%d end=%q style=%v", text.Plain(), text.Len(), text.End(), text.Style())
	}
	text.Append("foo", "red")
	if text.Plain() != "foo" || text.Len() != 3 {
		t.Fatalf("appending to zero value: %q %d", text.Plain(), text.Len())
	}
	textTestAssertSpans(t, "zero value append", text.Spans(), []Span{{Start: 0, End: 3, Style: "red"}})
	if got := text.RenderSegments(nil); len(got) != 1 || got[0].Text != "foo" {
		t.Fatalf("zero value render: %v", got)
	}
}

func TestTextMeasureAndRenderableInterfaces(t *testing.T) {
	var renderable Renderable = NewText("x")
	var measurable Measurable = NewText("x")
	if _, ok := renderable.(*Text); !ok {
		t.Fatal("Text should implement Renderable")
	}
	if _, ok := measurable.(*Text); !ok {
		t.Fatal("Text should implement Measurable")
	}
}

func TestTextStyleValueKinds(t *testing.T) {
	bold := NewStyle(WithBold(true))
	italic := NewStyle(WithItalic(true))

	text := NewText("ab", WithTextStyle(&bold))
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
	textTestAssertSegment(t, "pointer style 0", segments[0], "a", textTestStylePtr(NewStyle(WithBold(true), WithItalic(true))))
	textTestAssertSegment(t, "pointer style 1", segments[1], "b", textTestStylePtr(bold))

	spans := text.Spans()
	if _, ok := spans[0].Style.(*Style); !ok {
		t.Fatalf("span style type = %T, want *Style", spans[0].Style)
	}
	if got, want := spans[0].Repr(), "Span(0, 1, Style(italic=True))"; got != want {
		t.Fatalf("span Repr() = %q, want %q", got, want)
	}

	// Pointer and value Styles compare equal when they describe the same style.
	pointerStyled := NewText("x")
	pointerStyled.Stylize(&italic)
	valueStyled := NewText("x")
	valueStyled.Stylize(italic)
	if !pointerStyled.Equal(valueStyled) {
		t.Fatal("pointer Style should equal an equal value Style")
	}

	// Typed nil *Style values are handled without panicking.
	var nilStyle *Style
	withNil := NewText("x")
	withNil.SetSpans([]Span{{Start: 0, End: 1, Style: nilStyle}})
	if withNil.Equal(NewText("x")) {
		t.Fatal("a span with a nil *Style must not equal no span")
	}
	withNilAgain := NewText("x")
	withNilAgain.SetSpans([]Span{{Start: 0, End: 1, Style: nilStyle}})
	if !withNil.Equal(withNilAgain) || withNil.Equal(NewText("x", WithTextSpans(Span{0, 1, nil}))) {
		t.Fatal("nil *Style equality rules")
	}
	if style := withNil.GetStyleAtOffset(nil, 0); !style.IsNull() {
		t.Fatalf("nil *Style should resolve to null, got %s", style.String())
	}
	if segments := withNil.RenderSegments(nil); len(segments) != 1 || segments[0].Style == nil || !segments[0].Style.IsNull() {
		t.Fatalf("nil *Style render: %v", segments)
	}

	// nil style option is normalized to the empty definition.
	if got := NewText("x", WithTextStyle(nil)).Style(); got != "" {
		t.Fatalf("nil style option = %v", got)
	}

	// Style helpers accept other style values gracefully.
	if got := NewSpan(0, 1, 42).Repr(); got != "Span(0, 1, 42)" {
		t.Fatalf("int style Repr() = %q", got)
	}
	if got := textStyleString(42); got != "42" {
		t.Fatalf("textStyleString(42) = %q", got)
	}
	if got := textStyleRepr(42); got != "42" {
		t.Fatalf("textStyleRepr(42) = %q", got)
	}
	if !textStyleTruthy(42) {
		t.Fatal("non-empty non-style values should be truthy")
	}
	if !textStyleEqual(42, 42) || textStyleEqual(42, 43) {
		t.Fatal("textStyleEqual fallback comparison failed")
	}
	// HighlightRegex with a *Style callback result.
	highlighted := NewText("abc")
	highlighted.HighlightRegex("b", func(string) StyleType { return &italic })
	if len(highlighted.Spans()) != 1 {
		t.Fatalf("highlight pointer style spans = %s", textTestFormatSpans(highlighted.Spans()))
	}
	if _, ok := highlighted.Spans()[0].Style.(*Style); !ok {
		t.Fatal("callback pointer style was not preserved")
	}
	// HighlightRegex with func(string) (StyleType, bool) returning false.
	second := NewText("abc")
	if count := second.HighlightRegex("b", func(string) (StyleType, bool) { return "red", false }); count != 1 || len(second.Spans()) != 0 {
		t.Fatalf("optional callback: count=%d spans=%s", count, textTestFormatSpans(second.Spans()))
	}
	if count := second.HighlightRegex("b", func(string) (StyleType, bool) { return "red", true }); count != 1 || len(second.Spans()) != 1 {
		t.Fatalf("optional callback true: count=%d spans=%s", count, textTestFormatSpans(second.Spans()))
	}
	// HighlightRegex with an unparsable pattern type panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for unsupported pattern type")
			}
		}()
		NewText("abc").HighlightRegex(42, "red")
	}()
}

func TestTextWithIndentGuidesRemainder(t *testing.T) {
	source := "a\n   b\n     c\n\n      d\n"

	// Auto-detected indent size: gcd of even indents (0 and 6) = 6.
	auto := NewText(source).WithIndentGuides()
	if want := "a\n   b\n     c\n│     \n│     d\n"; auto.Plain() != want {
		t.Fatalf("auto guides = %q, want %q", auto.Plain(), want)
	}
	textTestAssertSpans(t, "auto guide spans", auto.Spans(), []Span{
		{Start: 2, End: 5, Style: "dim green"},
		{Start: 7, End: 12, Style: "dim green"},
		{Start: 14, End: 20, Style: "dim green"},
		{Start: 21, End: 27, Style: "dim green"},
		{Start: 29, End: 29, Style: "dim green"},
	})

	indent3 := NewText(source).WithIndentGuides(IndentGuidesOptions{IndentSize: textTestIntPtr(3)})
	if want := "a\n│  b\n│    c\n│  │  \n│  │  d\n"; indent3.Plain() != want {
		t.Fatalf("indent3 guides = %q, want %q", indent3.Plain(), want)
	}

	multi := NewText(source).WithIndentGuides(IndentGuidesOptions{IndentSize: textTestIntPtr(4), Character: ">>"})
	if want := "a\n   b\n>>    \n>>     \n>>     \n"; multi.Plain() != want {
		t.Fatalf("multi guides = %q, want %q", multi.Plain(), want)
	}
}
