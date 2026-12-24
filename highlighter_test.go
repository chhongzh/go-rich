package rich

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
)

// highlighterTestSpans highlights input with h and returns the spans.
func highlighterTestSpans(h core.Highlighter, input string) []core.Span {
	text := core.NewText(input)
	h.Highlight(text)
	return text.Spans()
}

// highlighterTestFormat formats spans for readable failure messages.
func highlighterTestFormat(spans []core.Span) []string {
	formatted := make([]string, len(spans))
	for index, span := range spans {
		formatted[index] = fmt.Sprintf("Span(%d, %d, %s)", span.Start, span.End, core.TextStyleString(span.Style))
	}
	return formatted
}

func highlighterTestCheck(t *testing.T, name string, h core.Highlighter, input string, want []core.Span) {
	t.Helper()
	got := highlighterTestSpans(h, input)
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s(%q):\n got  %v\n want %v", name, input, highlighterTestFormat(got), highlighterTestFormat(want))
	}
}

func TestNullHighlighter(t *testing.T) {
	text := core.NewText("hello")
	core.NullHighlighter{}.Highlight(text)
	if text.Plain() != "hello" || len(text.Spans()) != 0 {
		t.Fatalf("NullHighlighter modified text: plain=%q spans=%v", text.Plain(), text.Spans())
	}
	var h core.Highlighter = core.NewNullHighlighter()
	h.Highlight(text)
	var fn core.Highlighter = core.HighlighterFunc(func(text *core.Text) {
		text.Stylize("bold")
	})
	fn.Highlight(text)
	if len(text.Spans()) != 1 || text.Spans()[0].Start != 0 || text.Spans()[0].End != 5 {
		t.Fatalf("HighlighterFunc did not run: %v", text.Spans())
	}
	var nilFunc core.HighlighterFunc
	other := core.NewText("x")
	nilFunc.Highlight(other)
}

func TestHighlightCall(t *testing.T) {
	// A string is converted to a new Text.
	text, err := core.Highlight(core.ReprHighlighter{}, "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text.Plain() != "1" {
		t.Fatalf("plain = %q", text.Plain())
	}
	if want := []core.Span{{Start: 0, End: 1, Style: "repr.number"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("spans = %v, want %v", highlighterTestFormat(text.Spans()), highlighterTestFormat(want))
	}

	// A *Text is copied, not modified.
	original := core.NewText("1")
	copied, err := core.Highlight(core.ReprHighlighter{}, original)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(original.Spans()) != 0 {
		t.Fatalf("original was modified: %v", original.Spans())
	}
	if len(copied.Spans()) != 1 || copied.Spans()[0].Style != "repr.number" {
		t.Fatalf("copied spans = %v", copied.Spans())
	}

	// A Text value is also copied.
	value := *core.NewText("2")
	valueCopy, err := core.Highlight(core.ReprHighlighter{}, value)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(value.Spans()) != 0 || len(valueCopy.Spans()) != 1 {
		t.Fatalf("value copy behaviour wrong: original=%v copy=%v", value.Spans(), valueCopy.Spans())
	}

	// ApplyHighlighter is an alias.
	alias, err := core.ApplyHighlighter(core.ReprHighlighter{}, "3")
	if err != nil || len(alias.Spans()) != 1 {
		t.Fatalf("ApplyHighlighter failed: %v %v", alias, err)
	}

	// Wrong types return an error mirroring Python's TypeError message.
	errorCases := []struct {
		input any
		want  string
	}{
		{42, "str or Text instance required, not 42"},
		{[]string{"a"}, "str or Text instance required, not ['a']"},
		{[]int{1, 2}, "str or Text instance required, not [1, 2]"},
		{true, "str or Text instance required, not True"},
		{1.5, "str or Text instance required, not 1.5"},
		{nil, "str or Text instance required, not None"},
		{(*core.Text)(nil), "str or Text instance required, not None"},
	}
	for _, test := range errorCases {
		if _, err := core.Highlight(core.NullHighlighter{}, test.input); err == nil {
			t.Errorf("Highlight(%#v): expected error", test.input)
		} else if err.Error() != test.want {
			t.Errorf("Highlight(%#v) error = %q, want %q", test.input, err.Error(), test.want)
		}
	}
}

func TestRegexHighlighter(t *testing.T) {
	h := core.NewRegexHighlighter([]string{`(?P<word>[a-z]+)`, `(?P<num>[0-9]+)`}, "my.")
	if h.BaseStyle != "my." || len(h.Highlights) != 2 {
		t.Fatalf("unexpected highlighter: %+v", h)
	}
	text := core.NewText("abc 123 def")
	h.Highlight(text)
	// RegexHighlighter applies each pattern in order (as Python's
	// Text.highlight_regex does), so spans are not sorted by position.
	want := []core.Span{
		{Start: 0, End: 3, Style: "my.word"},
		{Start: 8, End: 11, Style: "my.word"},
		{Start: 4, End: 7, Style: "my.num"},
	}
	if !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("spans = %v", highlighterTestFormat(text.Spans()))
	}

	// Value (not pointer) satisfies Highlighter, and zero value is a no-op.
	var zero core.RegexHighlighter
	noop := core.NewText("abc")
	zero.Highlight(noop)
	if len(noop.Spans()) != 0 {
		t.Fatalf("zero RegexHighlighter added spans: %v", noop.Spans())
	}

	// NewRegexHighlighter copies the highlights slice.
	patterns := []string{`(?P<x>a)`}
	copied := core.NewRegexHighlighter(patterns)
	patterns[0] = `(?P<x>b)`
	text = core.NewText("a")
	copied.Highlight(text)
	if len(text.Spans()) != 1 || text.Spans()[0].Style != "x" {
		t.Fatalf("highlights slice was not copied: %v", text.Spans())
	}
}

// highlighterTestReprCases mirrors the cases in ref/rich/tests/test_highlighter.py
// plus additional oracle-checked edge cases.
var highlighterTestReprCases = []struct {
	input string
	spans []core.Span
}{
	{"", nil},
	{" ", nil},
	{"<foo>", []core.Span{{Start: 0, End: 1, Style: "repr.tag_start"}, {Start: 1, End: 4, Style: "repr.tag_name"}, {Start: 4, End: 5, Style: "repr.tag_end"}}},
	{"<foo: 23>", []core.Span{{Start: 0, End: 1, Style: "repr.tag_start"}, {Start: 1, End: 5, Style: "repr.tag_name"}, {Start: 5, End: 8, Style: "repr.tag_contents"}, {Start: 8, End: 9, Style: "repr.tag_end"}, {Start: 6, End: 8, Style: "repr.number"}}},
	{"<foo: <bar: 23>>", []core.Span{{Start: 0, End: 1, Style: "repr.tag_start"}, {Start: 1, End: 5, Style: "repr.tag_name"}, {Start: 5, End: 15, Style: "repr.tag_contents"}, {Start: 15, End: 16, Style: "repr.tag_end"}, {Start: 12, End: 14, Style: "repr.number"}}},
	{"False True None", []core.Span{{Start: 0, End: 5, Style: "repr.bool_false"}, {Start: 6, End: 10, Style: "repr.bool_true"}, {Start: 11, End: 15, Style: "repr.none"}}},
	{"foo=bar", []core.Span{{Start: 0, End: 3, Style: "repr.attrib_name"}, {Start: 4, End: 7, Style: "repr.attrib_value"}}},
	{`foo="bar"`, []core.Span{{Start: 0, End: 3, Style: "repr.attrib_name"}, {Start: 4, End: 9, Style: "repr.attrib_value"}, {Start: 4, End: 9, Style: "repr.str"}}},
	{"<Permission.WRITE|READ: 3>", []core.Span{{Start: 0, End: 1, Style: "repr.tag_start"}, {Start: 1, End: 23, Style: "repr.tag_name"}, {Start: 23, End: 25, Style: "repr.tag_contents"}, {Start: 25, End: 26, Style: "repr.tag_end"}, {Start: 24, End: 25, Style: "repr.number"}}},
	{"( )", []core.Span{{Start: 0, End: 1, Style: "repr.brace"}, {Start: 2, End: 3, Style: "repr.brace"}}},
	{"[ ]", []core.Span{{Start: 0, End: 1, Style: "repr.brace"}, {Start: 2, End: 3, Style: "repr.brace"}}},
	{"{ }", []core.Span{{Start: 0, End: 1, Style: "repr.brace"}, {Start: 2, End: 3, Style: "repr.brace"}}},
	{" 1 ", []core.Span{{Start: 1, End: 2, Style: "repr.number"}}},
	{" 1.2 ", []core.Span{{Start: 1, End: 4, Style: "repr.number"}}},
	{" 0xff ", []core.Span{{Start: 1, End: 5, Style: "repr.number"}}},
	{" 1e10 ", []core.Span{{Start: 1, End: 5, Style: "repr.number"}}},
	{" 1j ", []core.Span{{Start: 1, End: 3, Style: "repr.number_complex"}}},
	{" 3.14j ", []core.Span{{Start: 1, End: 6, Style: "repr.number_complex"}}},
	{" (3.14+2.06j) ", []core.Span{{Start: 1, End: 2, Style: "repr.brace"}, {Start: 12, End: 13, Style: "repr.brace"}, {Start: 2, End: 12, Style: "repr.number_complex"}}},
	{" (3+2j) ", []core.Span{{Start: 1, End: 2, Style: "repr.brace"}, {Start: 6, End: 7, Style: "repr.brace"}, {Start: 2, End: 6, Style: "repr.number_complex"}}},
	{" (123456.4321-1234.5678j) ", []core.Span{{Start: 1, End: 2, Style: "repr.brace"}, {Start: 24, End: 25, Style: "repr.brace"}, {Start: 2, End: 24, Style: "repr.number_complex"}}},
	{" (-123123-2.1312342342423422e+25j) ", []core.Span{{Start: 1, End: 2, Style: "repr.brace"}, {Start: 33, End: 34, Style: "repr.brace"}, {Start: 2, End: 33, Style: "repr.number_complex"}}},
	{" /foo ", []core.Span{{Start: 1, End: 2, Style: "repr.path"}, {Start: 2, End: 5, Style: "repr.filename"}}},
	{" /foo/bar.html ", []core.Span{{Start: 1, End: 6, Style: "repr.path"}, {Start: 6, End: 14, Style: "repr.filename"}}},
	{"01-23-45-67-89-AB", []core.Span{{Start: 0, End: 17, Style: "repr.eui48"}}},
	{"01-23-45-FF-FE-67-89-AB", []core.Span{{Start: 0, End: 23, Style: "repr.eui64"}}},
	{"01:23:45:67:89:AB", []core.Span{{Start: 0, End: 17, Style: "repr.ipv6"}}},
	{"01:23:45:FF:FE:67:89:AB", []core.Span{{Start: 0, End: 23, Style: "repr.ipv6"}}},
	{"0123.4567.89AB", []core.Span{{Start: 0, End: 14, Style: "repr.eui48"}}},
	{"0123.45FF.FE67.89AB", []core.Span{{Start: 0, End: 19, Style: "repr.eui64"}}},
	{"ed-ed-ed-ed-ed-ed", []core.Span{{Start: 0, End: 17, Style: "repr.eui48"}}},
	{"ED-ED-ED-ED-ED-ED", []core.Span{{Start: 0, End: 17, Style: "repr.eui48"}}},
	{"Ed-Ed-Ed-Ed-Ed-Ed", []core.Span{{Start: 0, End: 17, Style: "repr.eui48"}}},
	{"0-00-1-01-2-02", []core.Span{{Start: 0, End: 14, Style: "repr.eui48"}}},
	{" https://example.org ", []core.Span{{Start: 1, End: 20, Style: "repr.url"}}},
	{" http://example.org ", []core.Span{{Start: 1, End: 19, Style: "repr.url"}}},
	{" http://example.org/index.html ", []core.Span{{Start: 1, End: 30, Style: "repr.url"}}},
	{" http://example.org/index.html#anchor ", []core.Span{{Start: 1, End: 37, Style: "repr.url"}}},
	{"https://www.youtube.com/@LinusTechTips", []core.Span{{Start: 0, End: 38, Style: "repr.url"}}},
	{" http://example.org/index.html?param1=value1 ", []core.Span{{Start: 31, End: 37, Style: "repr.attrib_name"}, {Start: 38, End: 44, Style: "repr.attrib_value"}, {Start: 1, End: 44, Style: "repr.url"}}},
	{" http://example.org/~folder ", []core.Span{{Start: 1, End: 27, Style: "repr.url"}}},
	{"No place like 127.0.0.1", []core.Span{{Start: 14, End: 23, Style: "repr.ipv4"}}},
	{"''", []core.Span{{Start: 0, End: 2, Style: "repr.str"}}},
	{"'hello'", []core.Span{{Start: 0, End: 7, Style: "repr.str"}}},
	{"'''hello'''", []core.Span{{Start: 0, End: 11, Style: "repr.str"}}},
	{`""`, []core.Span{{Start: 0, End: 2, Style: "repr.str"}}},
	{`"hello"`, []core.Span{{Start: 0, End: 7, Style: "repr.str"}}},
	{`"""hello"""`, []core.Span{{Start: 0, End: 11, Style: "repr.str"}}},
	{`\'foo'`, nil},
	{"it's no 'string'", []core.Span{{Start: 8, End: 16, Style: "repr.str"}}},
	{"78351748-9b32-4e08-ad3e-7e9ff124d541", []core.Span{{Start: 0, End: 36, Style: "repr.uuid"}}},
	// Additional oracle-checked cases.
	{"foo(1)", []core.Span{{Start: 3, End: 4, Style: "repr.brace"}, {Start: 5, End: 6, Style: "repr.brace"}, {Start: 0, End: 3, Style: "repr.call"}, {Start: 4, End: 5, Style: "repr.number"}}},
	{"a(1)", []core.Span{{Start: 1, End: 2, Style: "repr.brace"}, {Start: 3, End: 4, Style: "repr.brace"}, {Start: 0, End: 1, Style: "repr.call"}, {Start: 2, End: 3, Style: "repr.number"}}},
	{"x1", nil},
	{"a-1", []core.Span{{Start: 2, End: 3, Style: "repr.number"}}},
	{"x0xff", []core.Span{{Start: 1, End: 5, Style: "repr.number"}}},
	{"12.", []core.Span{{Start: 0, End: 2, Style: "repr.number"}}},
	{"12.x", []core.Span{{Start: 0, End: 3, Style: "repr.number"}}},
	{"1.a", []core.Span{{Start: 0, End: 2, Style: "repr.number"}}},
	{"'''a'''", []core.Span{{Start: 0, End: 7, Style: "repr.str"}}},
	{"''''", []core.Span{{Start: 0, End: 2, Style: "repr.str"}, {Start: 2, End: 4, Style: "repr.str"}}},
	{"b'abc'", []core.Span{{Start: 0, End: 6, Style: "repr.str"}}},
	{`"a\"b"`, []core.Span{{Start: 0, End: 6, Style: "repr.str"}}},
	{`'a\'b'`, []core.Span{{Start: 0, End: 6, Style: "repr.str"}}},
	{"x 'a' y", []core.Span{{Start: 2, End: 5, Style: "repr.str"}}},
	{"<a b='c'>", []core.Span{{Start: 0, End: 1, Style: "repr.tag_start"}, {Start: 1, End: 2, Style: "repr.tag_name"}, {Start: 2, End: 8, Style: "repr.tag_contents"}, {Start: 8, End: 9, Style: "repr.tag_end"}, {Start: 3, End: 4, Style: "repr.attrib_name"}, {Start: 5, End: 8, Style: "repr.str"}}},
	{"Trueé", nil},
	{"True é", []core.Span{{Start: 0, End: 4, Style: "repr.bool_true"}}},
	{"xTrue", nil},
	{"1é", nil},
	{"é1", nil},
	{"1e2a", nil},
	{"1E2", nil},
	{"12._", []core.Span{{Start: 0, End: 3, Style: "repr.number"}}},
	{"...", []core.Span{{Start: 0, End: 3, Style: "repr.ellipsis"}}},
	{"file:///tmp/x", []core.Span{{Start: 0, End: 13, Style: "repr.url"}}},
	{"/foo/bar", []core.Span{{Start: 0, End: 5, Style: "repr.path"}, {Start: 5, End: 8, Style: "repr.filename"}}},
	{" /foo/bar/baz?foo=bar+egg&egg=baz", []core.Span{{Start: 14, End: 17, Style: "repr.attrib_name"}, {Start: 18, End: 21, Style: "repr.attrib_value"}, {Start: 26, End: 29, Style: "repr.attrib_name"}, {Start: 30, End: 33, Style: "repr.attrib_value"}, {Start: 1, End: 10, Style: "repr.path"}, {Start: 10, End: 13, Style: "repr.filename"}}},
	{"foo/bar/baz", nil},
	{"héllo 123", []core.Span{{Start: 6, End: 9, Style: "repr.number"}}},
}

func TestReprHighlighter(t *testing.T) {
	h := core.ReprHighlighter{}
	for _, test := range highlighterTestReprCases {
		highlighterTestCheck(t, "ReprHighlighter", h, test.input, test.spans)
	}
	// Constructors and pointer/value interface compatibility.
	var _ core.Highlighter = core.NewReprHighlighter()
	highlighterTestCheck(t, "NewReprHighlighter", core.NewReprHighlighter(), "1", []core.Span{{Start: 0, End: 1, Style: "repr.number"}})
}

func TestReprHighlighterCustom(t *testing.T) {
	h := core.ReprHighlighter{BaseStyle: "custom."}
	text := core.NewText("1")
	h.Highlight(text)
	if want := []core.Span{{Start: 0, End: 1, Style: "custom.number"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("BaseStyle override: got %v", highlighterTestFormat(text.Spans()))
	}

	custom := core.ReprHighlighter{Highlights: []string{`(?P<letters>[a-z]+)`}}
	text = core.NewText("abc 123")
	custom.Highlight(text)
	if want := []core.Span{{Start: 0, End: 3, Style: "repr.letters"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("Highlights override: got %v", highlighterTestFormat(text.Spans()))
	}
}

var highlighterTestJSONCases = []struct {
	input string
	spans []core.Span
}{
	{`"abc"`, []core.Span{{Start: 0, End: 5, Style: "json.str"}}},
	{`""`, []core.Span{{Start: 0, End: 2, Style: "json.str"}}},
	{`{"a": "b", "c": 1}`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 4, Style: "json.str"}, {Start: 6, End: 9, Style: "json.str"}, {Start: 11, End: 14, Style: "json.str"}, {Start: 16, End: 17, Style: "json.number"}, {Start: 17, End: 18, Style: "json.brace"}, {Start: 1, End: 4, Style: "json.key"}, {Start: 11, End: 14, Style: "json.key"}}},
	{`  "k" : "v"`, []core.Span{{Start: 2, End: 5, Style: "json.str"}, {Start: 8, End: 11, Style: "json.str"}, {Start: 2, End: 5, Style: "json.key"}}},
	{`"a\"b"`, []core.Span{{Start: 0, End: 6, Style: "json.str"}}},
	{`"a\\"`, nil},
	{`{"key": "value"}`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.str"}, {Start: 8, End: 15, Style: "json.str"}, {Start: 15, End: 16, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.key"}}},
	{`{"key":"value"}`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.str"}, {Start: 7, End: 14, Style: "json.str"}, {Start: 14, End: 15, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.key"}}},
	{`[1, 2.5, -3e10, true, false, null]`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 2, Style: "json.number"}, {Start: 4, End: 7, Style: "json.number"}, {Start: 9, End: 14, Style: "json.number"}, {Start: 16, End: 20, Style: "json.bool_true"}, {Start: 22, End: 27, Style: "json.bool_false"}, {Start: 29, End: 33, Style: "json.null"}, {Start: 33, End: 34, Style: "json.brace"}}},
	{`"\u1234"`, []core.Span{{Start: 0, End: 8, Style: "json.str"}}},
	{`"a" : "b" : "c"`, []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 6, End: 9, Style: "json.str"}, {Start: 12, End: 15, Style: "json.str"}, {Start: 0, End: 3, Style: "json.key"}, {Start: 6, End: 9, Style: "json.key"}}},
	{`"a"x:`, []core.Span{{Start: 0, End: 3, Style: "json.str"}}},
	{`"a"::1`, []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 5, End: 6, Style: "json.number"}, {Start: 0, End: 3, Style: "json.key"}}},
	{"\"a\"\t:\n1", []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 6, End: 7, Style: "json.number"}, {Start: 0, End: 3, Style: "json.key"}}},
	{`"a"  x : 1`, []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 9, End: 10, Style: "json.number"}}},
	{"\"a\"\n : 1", []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 7, End: 8, Style: "json.number"}, {Start: 0, End: 3, Style: "json.key"}}},
	{`"a"\u003a`, []core.Span{{Start: 0, End: 3, Style: "json.str"}}},
	{`{"arr": [1, 2, {"nested": true}], "s": "x"}`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.str"}, {Start: 8, End: 9, Style: "json.brace"}, {Start: 9, End: 10, Style: "json.number"}, {Start: 12, End: 13, Style: "json.number"}, {Start: 15, End: 16, Style: "json.brace"}, {Start: 16, End: 24, Style: "json.str"}, {Start: 26, End: 30, Style: "json.bool_true"}, {Start: 30, End: 31, Style: "json.brace"}, {Start: 31, End: 32, Style: "json.brace"}, {Start: 34, End: 37, Style: "json.str"}, {Start: 39, End: 42, Style: "json.str"}, {Start: 42, End: 43, Style: "json.brace"}, {Start: 1, End: 6, Style: "json.key"}, {Start: 16, End: 24, Style: "json.key"}, {Start: 34, End: 37, Style: "json.key"}}},
	{`{}`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 2, Style: "json.brace"}}},
	{`[]`, []core.Span{{Start: 0, End: 1, Style: "json.brace"}, {Start: 1, End: 2, Style: "json.brace"}}},
	{`null`, []core.Span{{Start: 0, End: 4, Style: "json.null"}}},
	{`false`, []core.Span{{Start: 0, End: 5, Style: "json.bool_false"}}},
	{`true`, []core.Span{{Start: 0, End: 4, Style: "json.bool_true"}}},
	{`0x1f`, []core.Span{{Start: 0, End: 4, Style: "json.number"}}},
	{`-1.5e-3`, []core.Span{{Start: 0, End: 7, Style: "json.number"}}},
	{`123abc`, nil},
	{`trueé`, nil},
	{`étrue`, nil},
	{`  `, nil},
	{``, nil},
	{`b"x": 1`, []core.Span{{Start: 0, End: 4, Style: "json.str"}, {Start: 6, End: 7, Style: "json.number"}, {Start: 0, End: 4, Style: "json.key"}}},
	{`é:"x"`, []core.Span{{Start: 2, End: 5, Style: "json.str"}}},
	{`"x":é`, []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 0, End: 3, Style: "json.key"}}},
	{`"é": 1`, []core.Span{{Start: 0, End: 3, Style: "json.str"}, {Start: 5, End: 6, Style: "json.number"}, {Start: 0, End: 3, Style: "json.key"}}},
}

func TestJSONHighlighter(t *testing.T) {
	h := core.JSONHighlighter{}
	for _, test := range highlighterTestJSONCases {
		highlighterTestCheck(t, "JSONHighlighter", h, test.input, test.spans)
	}

	// The upstream test used json.dumps with and without indentation.
	indented := "{\n    \"name\": \"apple\",\n    \"count\": 1\n}"
	expectedIndented := []core.Span{
		{Start: 0, End: 1, Style: "json.brace"},
		{Start: 6, End: 12, Style: "json.str"},
		{Start: 14, End: 21, Style: "json.str"},
		{Start: 27, End: 34, Style: "json.str"},
		{Start: 36, End: 37, Style: "json.number"},
		{Start: 38, End: 39, Style: "json.brace"},
		{Start: 6, End: 12, Style: "json.key"},
		{Start: 27, End: 34, Style: "json.key"},
	}
	highlighterTestCheck(t, "JSONHighlighter indented", h, indented, expectedIndented)

	compact := `{"name": "apple", "count": 1}`
	expectedCompact := []core.Span{
		{Start: 0, End: 1, Style: "json.brace"},
		{Start: 1, End: 7, Style: "json.str"},
		{Start: 9, End: 16, Style: "json.str"},
		{Start: 18, End: 25, Style: "json.str"},
		{Start: 27, End: 28, Style: "json.number"},
		{Start: 28, End: 29, Style: "json.brace"},
		{Start: 1, End: 7, Style: "json.key"},
		{Start: 18, End: 25, Style: "json.key"},
	}
	highlighterTestCheck(t, "JSONHighlighter compact", h, compact, expectedCompact)

	// A round trip through encoding/json should highlight identically to a
	// freshly constructed Text (smoke check that every key is found).
	payload, err := json.Marshal(map[string]any{"name": "apple", "count": 1})
	if err != nil {
		t.Fatal(err)
	}
	text := core.NewText(string(payload))
	h.Highlight(text)
	keySpans := 0
	for _, span := range text.Spans() {
		if span.Style == "json.key" {
			keySpans++
		}
	}
	if keySpans != 2 {
		t.Fatalf("expected 2 json.key spans, got %d", keySpans)
	}

	// Custom base style and highlights override.
	custom := core.JSONHighlighter{BaseStyle: "j."}
	text = core.NewText(`"a": 1`)
	custom.Highlight(text)
	want := []core.Span{{Start: 0, End: 3, Style: "j.str"}, {Start: 5, End: 6, Style: "j.number"}, {Start: 0, End: 3, Style: "json.key"}}
	if !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("JSON BaseStyle override: got %v", highlighterTestFormat(text.Spans()))
	}
	custom = core.JSONHighlighter{Highlights: []string{`(?P<word>true)`}}
	text = core.NewText("true")
	custom.Highlight(text)
	if want := []core.Span{{Start: 0, End: 4, Style: "json.word"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("JSON Highlights override: got %v", highlighterTestFormat(text.Spans()))
	}
	var _ core.Highlighter = core.NewJSONHighlighter()
}

var highlighterTestISO8601Cases = []struct {
	input string
	spans []core.Span
}{
	{"2008-08", []core.Span{{Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}}},
	{"2008-08-30", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}, {Start: 8, End: 10, Style: "iso8601.day"}}},
	{"20080830", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 4, End: 6, Style: "iso8601.month"}, {Start: 6, End: 8, Style: "iso8601.day"}}},
	{"2008-243", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 8, Style: "iso8601.day"}}},
	{"2008243", []core.Span{{Start: 0, End: 7, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 4, End: 7, Style: "iso8601.day"}}},
	{"2008-W35", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 6, End: 8, Style: "iso8601.week"}}},
	{"2008W35", []core.Span{{Start: 0, End: 7, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.week"}}},
	{"2008-W35-6", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 6, End: 8, Style: "iso8601.week"}, {Start: 9, End: 10, Style: "iso8601.day"}}},
	{"2008W356", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.week"}, {Start: 7, End: 8, Style: "iso8601.day"}}},
	{"17:21", []core.Span{{Start: 0, End: 5, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}}},
	{"1721", []core.Span{{Start: 0, End: 4, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 2, End: 4, Style: "iso8601.minute"}}},
	{"172159", []core.Span{{Start: 0, End: 6, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 2, End: 4, Style: "iso8601.minute"}, {Start: 4, End: 6, Style: "iso8601.second"}}},
	{"Z", []core.Span{{Start: 0, End: 1, Style: "iso8601.timezone"}}},
	{"+07", []core.Span{{Start: 0, End: 3, Style: "iso8601.timezone"}}},
	{"+07:00", []core.Span{{Start: 0, End: 6, Style: "iso8601.timezone"}}},
	{"17:21:59+07:00", []core.Span{{Start: 0, End: 8, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}, {Start: 6, End: 8, Style: "iso8601.second"}, {Start: 8, End: 14, Style: "iso8601.timezone"}}},
	{"172159+0700", []core.Span{{Start: 0, End: 6, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 2, End: 4, Style: "iso8601.minute"}, {Start: 4, End: 6, Style: "iso8601.second"}, {Start: 6, End: 11, Style: "iso8601.timezone"}}},
	{"172159+07", []core.Span{{Start: 0, End: 6, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 2, End: 4, Style: "iso8601.minute"}, {Start: 4, End: 6, Style: "iso8601.second"}, {Start: 6, End: 9, Style: "iso8601.timezone"}}},
	{"2008-08-30 17:21:59", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 4, End: 5, Style: "iso8601.hyphen"}, {Start: 5, End: 7, Style: "iso8601.month"}, {Start: 8, End: 10, Style: "iso8601.day"}, {Start: 11, End: 19, Style: "iso8601.time"}, {Start: 11, End: 13, Style: "iso8601.hour"}, {Start: 14, End: 16, Style: "iso8601.minute"}, {Start: 17, End: 19, Style: "iso8601.second"}}},
	{"20080830 172159", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 4, End: 6, Style: "iso8601.month"}, {Start: 6, End: 8, Style: "iso8601.day"}, {Start: 9, End: 15, Style: "iso8601.time"}, {Start: 9, End: 11, Style: "iso8601.hour"}, {Start: 11, End: 13, Style: "iso8601.minute"}, {Start: 13, End: 15, Style: "iso8601.second"}}},
	{"2008-08-30+07:00", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}, {Start: 8, End: 10, Style: "iso8601.day"}, {Start: 10, End: 16, Style: "iso8601.timezone"}}},
	{"01:45:36", []core.Span{{Start: 0, End: 8, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}, {Start: 6, End: 8, Style: "iso8601.second"}}},
	{"01:45:36.123+07:00", []core.Span{{Start: 0, End: 12, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}, {Start: 6, End: 8, Style: "iso8601.second"}, {Start: 8, End: 12, Style: "iso8601.frac"}, {Start: 12, End: 18, Style: "iso8601.timezone"}}},
	{"2008-08-30T01:45:36", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}, {Start: 8, End: 10, Style: "iso8601.day"}, {Start: 11, End: 19, Style: "iso8601.time"}, {Start: 11, End: 13, Style: "iso8601.hour"}, {Start: 14, End: 16, Style: "iso8601.minute"}, {Start: 17, End: 19, Style: "iso8601.second"}}},
	{"2008-08-30T01:45:36.123Z", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}, {Start: 8, End: 10, Style: "iso8601.day"}, {Start: 11, End: 23, Style: "iso8601.time"}, {Start: 11, End: 13, Style: "iso8601.hour"}, {Start: 14, End: 16, Style: "iso8601.minute"}, {Start: 17, End: 19, Style: "iso8601.second"}, {Start: 19, End: 23, Style: "iso8601.ms"}, {Start: 23, End: 24, Style: "iso8601.timezone"}}},
	// Additional oracle-checked cases.
	{"2008-08\n", []core.Span{{Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 7, Style: "iso8601.month"}}},
	{"2008-08\nx", nil},
	{"2008-08-30 17:21", nil},
	{"2008-08-30 172159", nil},
	{"20080830 17:21:59", nil},
	{"01:45:36.123", []core.Span{{Start: 0, End: 12, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}, {Start: 6, End: 8, Style: "iso8601.second"}, {Start: 8, End: 12, Style: "iso8601.frac"}}},
	{"2008-W53-7", []core.Span{{Start: 0, End: 10, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 6, End: 8, Style: "iso8601.week"}, {Start: 9, End: 10, Style: "iso8601.day"}}},
	{"2008-366", []core.Span{{Start: 0, End: 8, Style: "iso8601.date"}, {Start: 0, End: 4, Style: "iso8601.year"}, {Start: 5, End: 8, Style: "iso8601.day"}}},
	{"00:00", []core.Span{{Start: 0, End: 5, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}}},
	{"24:00", nil},
	{"99", nil},
	{"2008-13", nil},
	{"2008-00", nil},
	{"-2008-08-30", []core.Span{{Start: 0, End: 11, Style: "iso8601.date"}, {Start: 0, End: 5, Style: "iso8601.year"}, {Start: 6, End: 8, Style: "iso8601.month"}, {Start: 9, End: 11, Style: "iso8601.day"}}},
	{"12345-08-30", []core.Span{{Start: 0, End: 11, Style: "iso8601.date"}, {Start: 0, End: 5, Style: "iso8601.year"}, {Start: 6, End: 8, Style: "iso8601.month"}, {Start: 9, End: 11, Style: "iso8601.day"}}},
	{"01:45:36.123456789Z", []core.Span{{Start: 0, End: 18, Style: "iso8601.time"}, {Start: 0, End: 2, Style: "iso8601.hour"}, {Start: 3, End: 5, Style: "iso8601.minute"}, {Start: 6, End: 8, Style: "iso8601.second"}, {Start: 8, End: 18, Style: "iso8601.frac"}, {Start: 18, End: 19, Style: "iso8601.timezone"}}},
	{"17:21:59z", nil},
}

func TestISO8601Highlighter(t *testing.T) {
	h := core.ISO8601Highlighter{}
	for _, test := range highlighterTestISO8601Cases {
		highlighterTestCheck(t, "ISO8601Highlighter", h, test.input, test.spans)
	}
	custom := core.ISO8601Highlighter{BaseStyle: "iso."}
	highlighterTestCheck(t, "ISO8601 BaseStyle", custom, "17:21", []core.Span{{Start: 0, End: 5, Style: "iso.time"}, {Start: 0, End: 2, Style: "iso.hour"}, {Start: 3, End: 5, Style: "iso.minute"}})
	var _ core.Highlighter = core.NewISO8601Highlighter()
}

func TestISO8601HighlighterWholeStringOnly(t *testing.T) {
	// The ISO 8601 patterns are anchored: they only highlight a string that is
	// entirely a date/time.
	h := core.ISO8601Highlighter{}
	for _, input := range []string{"date 2008-08-30", "2008-08-30 trailing", "x17:21", "17:21x"} {
		if spans := highlighterTestSpans(h, input); len(spans) != 0 {
			t.Errorf("%q: expected no spans, got %v", input, highlighterTestFormat(spans))
		}
	}
}

func TestHighlighterUnicodeOffsets(t *testing.T) {
	// Spans are character offsets even when multibyte runes precede a match.
	highlighterTestCheck(t, "ReprHighlighter unicode", core.ReprHighlighter{}, "héllo 123 \"x\"", []core.Span{
		{Start: 6, End: 9, Style: "repr.number"},
		{Start: 10, End: 13, Style: "repr.str"},
	})
	highlighterTestCheck(t, "JSONHighlighter unicode", core.JSONHighlighter{}, `{"é": "ü"}`, []core.Span{
		{Start: 0, End: 1, Style: "json.brace"},
		{Start: 1, End: 4, Style: "json.str"},
		{Start: 6, End: 9, Style: "json.str"},
		{Start: 9, End: 10, Style: "json.brace"},
		{Start: 1, End: 4, Style: "json.key"},
	})
}

func TestHighlighterExportedPatterns(t *testing.T) {
	for _, pattern := range append(append(append([]string{}, core.ReprHighlights...), core.JSONHighlights...), core.ISO8601Highlights...) {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Errorf("exported pattern does not compile: %v: %s", err, pattern)
		}
	}
	if _, err := regexp.Compile(core.ReprCombinedPattern); err != nil {
		t.Errorf("ReprCombinedPattern does not compile: %v", err)
	}
	if _, err := regexp.Compile(core.JSONCombinedPattern); err != nil {
		t.Errorf("JSONCombinedPattern does not compile: %v", err)
	}
	if _, err := regexp.Compile(core.JSONStrPattern); err != nil {
		t.Errorf("JSONStrPattern does not compile: %v", err)
	}
	if len(core.ReprHighlights) != 4 {
		t.Errorf("expected 4 ReprHighlights, got %d", len(core.ReprHighlights))
	}
	if len(core.JSONHighlights) != 1 || len(core.ISO8601Highlights) != 13 {
		t.Errorf("unexpected highlight counts: json=%d iso=%d", len(core.JSONHighlights), len(core.ISO8601Highlights))
	}
	for _, whitespace := range []rune{' ', '\n', '\r', '\t'} {
		if !core.JSONWhitespace[whitespace] {
			t.Errorf("JSONWhitespace missing %q", whitespace)
		}
	}
	if core.JSONWhitespace['x'] {
		t.Error("JSONWhitespace should not contain 'x'")
	}
}

func TestJSONHighlighterLongInputs(t *testing.T) {
	// Exercise the lookaround matcher over longer inputs with many candidates.
	input := strings.Repeat(`"key": 123, `, 50)
	spans := highlighterTestSpans(core.JSONHighlighter{}, input)
	keys := 0
	numbers := 0
	for _, span := range spans {
		switch span.Style {
		case "json.key":
			keys++
		case "json.number":
			numbers++
		}
	}
	if keys != 50 || numbers != 50 {
		t.Fatalf("expected 50 keys and numbers, got keys=%d numbers=%d", keys, numbers)
	}
}
