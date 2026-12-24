package rich

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// highlighterTestSpans highlights input with h and returns the spans.
func highlighterTestSpans(h Highlighter, input string) []Span {
	text := NewText(input)
	h.Highlight(text)
	return text.Spans()
}

// highlighterTestFormat formats spans for readable failure messages.
func highlighterTestFormat(spans []Span) []string {
	formatted := make([]string, len(spans))
	for index, span := range spans {
		formatted[index] = fmt.Sprintf("Span(%d, %d, %s)", span.Start, span.End, textStyleString(span.Style))
	}
	return formatted
}

func highlighterTestCheck(t *testing.T, name string, h Highlighter, input string, want []Span) {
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
	text := NewText("hello")
	NullHighlighter{}.Highlight(text)
	if text.Plain() != "hello" || len(text.Spans()) != 0 {
		t.Fatalf("NullHighlighter modified text: plain=%q spans=%v", text.Plain(), text.Spans())
	}
	var h Highlighter = NewNullHighlighter()
	h.Highlight(text)
	var fn Highlighter = HighlighterFunc(func(text *Text) {
		text.Stylize("bold")
	})
	fn.Highlight(text)
	if len(text.Spans()) != 1 || text.Spans()[0].Start != 0 || text.Spans()[0].End != 5 {
		t.Fatalf("HighlighterFunc did not run: %v", text.Spans())
	}
	var nilFunc HighlighterFunc
	other := NewText("x")
	nilFunc.Highlight(other)
}

func TestHighlightCall(t *testing.T) {
	// A string is converted to a new Text.
	text, err := Highlight(ReprHighlighter{}, "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text.Plain() != "1" {
		t.Fatalf("plain = %q", text.Plain())
	}
	if want := []Span{{0, 1, "repr.number"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("spans = %v, want %v", highlighterTestFormat(text.Spans()), highlighterTestFormat(want))
	}

	// A *Text is copied, not modified.
	original := NewText("1")
	copied, err := Highlight(ReprHighlighter{}, original)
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
	value := *NewText("2")
	valueCopy, err := Highlight(ReprHighlighter{}, value)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(value.Spans()) != 0 || len(valueCopy.Spans()) != 1 {
		t.Fatalf("value copy behaviour wrong: original=%v copy=%v", value.Spans(), valueCopy.Spans())
	}

	// ApplyHighlighter is an alias.
	alias, err := ApplyHighlighter(ReprHighlighter{}, "3")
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
		{(*Text)(nil), "str or Text instance required, not None"},
	}
	for _, test := range errorCases {
		if _, err := Highlight(NullHighlighter{}, test.input); err == nil {
			t.Errorf("Highlight(%#v): expected error", test.input)
		} else if err.Error() != test.want {
			t.Errorf("Highlight(%#v) error = %q, want %q", test.input, err.Error(), test.want)
		}
	}
}

func TestRegexHighlighter(t *testing.T) {
	h := NewRegexHighlighter([]string{`(?P<word>[a-z]+)`, `(?P<num>[0-9]+)`}, "my.")
	if h.BaseStyle != "my." || len(h.Highlights) != 2 {
		t.Fatalf("unexpected highlighter: %+v", h)
	}
	text := NewText("abc 123 def")
	h.Highlight(text)
	// RegexHighlighter applies each pattern in order (as Python's
	// Text.highlight_regex does), so spans are not sorted by position.
	want := []Span{
		{0, 3, "my.word"},
		{8, 11, "my.word"},
		{4, 7, "my.num"},
	}
	if !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("spans = %v", highlighterTestFormat(text.Spans()))
	}

	// Value (not pointer) satisfies Highlighter, and zero value is a no-op.
	var zero RegexHighlighter
	noop := NewText("abc")
	zero.Highlight(noop)
	if len(noop.Spans()) != 0 {
		t.Fatalf("zero RegexHighlighter added spans: %v", noop.Spans())
	}

	// NewRegexHighlighter copies the highlights slice.
	patterns := []string{`(?P<x>a)`}
	copied := NewRegexHighlighter(patterns)
	patterns[0] = `(?P<x>b)`
	text = NewText("a")
	copied.Highlight(text)
	if len(text.Spans()) != 1 || text.Spans()[0].Style != "x" {
		t.Fatalf("highlights slice was not copied: %v", text.Spans())
	}
}

// highlighterTestReprCases mirrors the cases in ref/rich/tests/test_highlighter.py
// plus additional oracle-checked edge cases.
var highlighterTestReprCases = []struct {
	input string
	spans []Span
}{
	{"", nil},
	{" ", nil},
	{"<foo>", []Span{{0, 1, "repr.tag_start"}, {1, 4, "repr.tag_name"}, {4, 5, "repr.tag_end"}}},
	{"<foo: 23>", []Span{{0, 1, "repr.tag_start"}, {1, 5, "repr.tag_name"}, {5, 8, "repr.tag_contents"}, {8, 9, "repr.tag_end"}, {6, 8, "repr.number"}}},
	{"<foo: <bar: 23>>", []Span{{0, 1, "repr.tag_start"}, {1, 5, "repr.tag_name"}, {5, 15, "repr.tag_contents"}, {15, 16, "repr.tag_end"}, {12, 14, "repr.number"}}},
	{"False True None", []Span{{0, 5, "repr.bool_false"}, {6, 10, "repr.bool_true"}, {11, 15, "repr.none"}}},
	{"foo=bar", []Span{{0, 3, "repr.attrib_name"}, {4, 7, "repr.attrib_value"}}},
	{`foo="bar"`, []Span{{0, 3, "repr.attrib_name"}, {4, 9, "repr.attrib_value"}, {4, 9, "repr.str"}}},
	{"<Permission.WRITE|READ: 3>", []Span{{0, 1, "repr.tag_start"}, {1, 23, "repr.tag_name"}, {23, 25, "repr.tag_contents"}, {25, 26, "repr.tag_end"}, {24, 25, "repr.number"}}},
	{"( )", []Span{{0, 1, "repr.brace"}, {2, 3, "repr.brace"}}},
	{"[ ]", []Span{{0, 1, "repr.brace"}, {2, 3, "repr.brace"}}},
	{"{ }", []Span{{0, 1, "repr.brace"}, {2, 3, "repr.brace"}}},
	{" 1 ", []Span{{1, 2, "repr.number"}}},
	{" 1.2 ", []Span{{1, 4, "repr.number"}}},
	{" 0xff ", []Span{{1, 5, "repr.number"}}},
	{" 1e10 ", []Span{{1, 5, "repr.number"}}},
	{" 1j ", []Span{{1, 3, "repr.number_complex"}}},
	{" 3.14j ", []Span{{1, 6, "repr.number_complex"}}},
	{" (3.14+2.06j) ", []Span{{1, 2, "repr.brace"}, {12, 13, "repr.brace"}, {2, 12, "repr.number_complex"}}},
	{" (3+2j) ", []Span{{1, 2, "repr.brace"}, {6, 7, "repr.brace"}, {2, 6, "repr.number_complex"}}},
	{" (123456.4321-1234.5678j) ", []Span{{1, 2, "repr.brace"}, {24, 25, "repr.brace"}, {2, 24, "repr.number_complex"}}},
	{" (-123123-2.1312342342423422e+25j) ", []Span{{1, 2, "repr.brace"}, {33, 34, "repr.brace"}, {2, 33, "repr.number_complex"}}},
	{" /foo ", []Span{{1, 2, "repr.path"}, {2, 5, "repr.filename"}}},
	{" /foo/bar.html ", []Span{{1, 6, "repr.path"}, {6, 14, "repr.filename"}}},
	{"01-23-45-67-89-AB", []Span{{0, 17, "repr.eui48"}}},
	{"01-23-45-FF-FE-67-89-AB", []Span{{0, 23, "repr.eui64"}}},
	{"01:23:45:67:89:AB", []Span{{0, 17, "repr.ipv6"}}},
	{"01:23:45:FF:FE:67:89:AB", []Span{{0, 23, "repr.ipv6"}}},
	{"0123.4567.89AB", []Span{{0, 14, "repr.eui48"}}},
	{"0123.45FF.FE67.89AB", []Span{{0, 19, "repr.eui64"}}},
	{"ed-ed-ed-ed-ed-ed", []Span{{0, 17, "repr.eui48"}}},
	{"ED-ED-ED-ED-ED-ED", []Span{{0, 17, "repr.eui48"}}},
	{"Ed-Ed-Ed-Ed-Ed-Ed", []Span{{0, 17, "repr.eui48"}}},
	{"0-00-1-01-2-02", []Span{{0, 14, "repr.eui48"}}},
	{" https://example.org ", []Span{{1, 20, "repr.url"}}},
	{" http://example.org ", []Span{{1, 19, "repr.url"}}},
	{" http://example.org/index.html ", []Span{{1, 30, "repr.url"}}},
	{" http://example.org/index.html#anchor ", []Span{{1, 37, "repr.url"}}},
	{"https://www.youtube.com/@LinusTechTips", []Span{{0, 38, "repr.url"}}},
	{" http://example.org/index.html?param1=value1 ", []Span{{31, 37, "repr.attrib_name"}, {38, 44, "repr.attrib_value"}, {1, 44, "repr.url"}}},
	{" http://example.org/~folder ", []Span{{1, 27, "repr.url"}}},
	{"No place like 127.0.0.1", []Span{{14, 23, "repr.ipv4"}}},
	{"''", []Span{{0, 2, "repr.str"}}},
	{"'hello'", []Span{{0, 7, "repr.str"}}},
	{"'''hello'''", []Span{{0, 11, "repr.str"}}},
	{`""`, []Span{{0, 2, "repr.str"}}},
	{`"hello"`, []Span{{0, 7, "repr.str"}}},
	{`"""hello"""`, []Span{{0, 11, "repr.str"}}},
	{`\'foo'`, nil},
	{"it's no 'string'", []Span{{8, 16, "repr.str"}}},
	{"78351748-9b32-4e08-ad3e-7e9ff124d541", []Span{{0, 36, "repr.uuid"}}},
	// Additional oracle-checked cases.
	{"foo(1)", []Span{{3, 4, "repr.brace"}, {5, 6, "repr.brace"}, {0, 3, "repr.call"}, {4, 5, "repr.number"}}},
	{"a(1)", []Span{{1, 2, "repr.brace"}, {3, 4, "repr.brace"}, {0, 1, "repr.call"}, {2, 3, "repr.number"}}},
	{"x1", nil},
	{"a-1", []Span{{2, 3, "repr.number"}}},
	{"x0xff", []Span{{1, 5, "repr.number"}}},
	{"12.", []Span{{0, 2, "repr.number"}}},
	{"12.x", []Span{{0, 3, "repr.number"}}},
	{"1.a", []Span{{0, 2, "repr.number"}}},
	{"'''a'''", []Span{{0, 7, "repr.str"}}},
	{"''''", []Span{{0, 2, "repr.str"}, {2, 4, "repr.str"}}},
	{"b'abc'", []Span{{0, 6, "repr.str"}}},
	{`"a\"b"`, []Span{{0, 6, "repr.str"}}},
	{`'a\'b'`, []Span{{0, 6, "repr.str"}}},
	{"x 'a' y", []Span{{2, 5, "repr.str"}}},
	{"<a b='c'>", []Span{{0, 1, "repr.tag_start"}, {1, 2, "repr.tag_name"}, {2, 8, "repr.tag_contents"}, {8, 9, "repr.tag_end"}, {3, 4, "repr.attrib_name"}, {5, 8, "repr.str"}}},
	{"Trueé", nil},
	{"True é", []Span{{0, 4, "repr.bool_true"}}},
	{"xTrue", nil},
	{"1é", nil},
	{"é1", nil},
	{"1e2a", nil},
	{"1E2", nil},
	{"12._", []Span{{0, 3, "repr.number"}}},
	{"...", []Span{{0, 3, "repr.ellipsis"}}},
	{"file:///tmp/x", []Span{{0, 13, "repr.url"}}},
	{"/foo/bar", []Span{{0, 5, "repr.path"}, {5, 8, "repr.filename"}}},
	{" /foo/bar/baz?foo=bar+egg&egg=baz", []Span{{14, 17, "repr.attrib_name"}, {18, 21, "repr.attrib_value"}, {26, 29, "repr.attrib_name"}, {30, 33, "repr.attrib_value"}, {1, 10, "repr.path"}, {10, 13, "repr.filename"}}},
	{"foo/bar/baz", nil},
	{"héllo 123", []Span{{6, 9, "repr.number"}}},
}

func TestReprHighlighter(t *testing.T) {
	h := ReprHighlighter{}
	for _, test := range highlighterTestReprCases {
		highlighterTestCheck(t, "ReprHighlighter", h, test.input, test.spans)
	}
	// Constructors and pointer/value interface compatibility.
	var _ Highlighter = NewReprHighlighter()
	highlighterTestCheck(t, "NewReprHighlighter", NewReprHighlighter(), "1", []Span{{0, 1, "repr.number"}})
}

func TestReprHighlighterCustom(t *testing.T) {
	h := ReprHighlighter{BaseStyle: "custom."}
	text := NewText("1")
	h.Highlight(text)
	if want := []Span{{0, 1, "custom.number"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("BaseStyle override: got %v", highlighterTestFormat(text.Spans()))
	}

	custom := ReprHighlighter{Highlights: []string{`(?P<letters>[a-z]+)`}}
	text = NewText("abc 123")
	custom.Highlight(text)
	if want := []Span{{0, 3, "repr.letters"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("Highlights override: got %v", highlighterTestFormat(text.Spans()))
	}
}

var highlighterTestJSONCases = []struct {
	input string
	spans []Span
}{
	{`"abc"`, []Span{{0, 5, "json.str"}}},
	{`""`, []Span{{0, 2, "json.str"}}},
	{`{"a": "b", "c": 1}`, []Span{{0, 1, "json.brace"}, {1, 4, "json.str"}, {6, 9, "json.str"}, {11, 14, "json.str"}, {16, 17, "json.number"}, {17, 18, "json.brace"}, {1, 4, "json.key"}, {11, 14, "json.key"}}},
	{`  "k" : "v"`, []Span{{2, 5, "json.str"}, {8, 11, "json.str"}, {2, 5, "json.key"}}},
	{`"a\"b"`, []Span{{0, 6, "json.str"}}},
	{`"a\\"`, nil},
	{`{"key": "value"}`, []Span{{0, 1, "json.brace"}, {1, 6, "json.str"}, {8, 15, "json.str"}, {15, 16, "json.brace"}, {1, 6, "json.key"}}},
	{`{"key":"value"}`, []Span{{0, 1, "json.brace"}, {1, 6, "json.str"}, {7, 14, "json.str"}, {14, 15, "json.brace"}, {1, 6, "json.key"}}},
	{`[1, 2.5, -3e10, true, false, null]`, []Span{{0, 1, "json.brace"}, {1, 2, "json.number"}, {4, 7, "json.number"}, {9, 14, "json.number"}, {16, 20, "json.bool_true"}, {22, 27, "json.bool_false"}, {29, 33, "json.null"}, {33, 34, "json.brace"}}},
	{`"\u1234"`, []Span{{0, 8, "json.str"}}},
	{`"a" : "b" : "c"`, []Span{{0, 3, "json.str"}, {6, 9, "json.str"}, {12, 15, "json.str"}, {0, 3, "json.key"}, {6, 9, "json.key"}}},
	{`"a"x:`, []Span{{0, 3, "json.str"}}},
	{`"a"::1`, []Span{{0, 3, "json.str"}, {5, 6, "json.number"}, {0, 3, "json.key"}}},
	{"\"a\"\t:\n1", []Span{{0, 3, "json.str"}, {6, 7, "json.number"}, {0, 3, "json.key"}}},
	{`"a"  x : 1`, []Span{{0, 3, "json.str"}, {9, 10, "json.number"}}},
	{"\"a\"\n : 1", []Span{{0, 3, "json.str"}, {7, 8, "json.number"}, {0, 3, "json.key"}}},
	{`"a"\u003a`, []Span{{0, 3, "json.str"}}},
	{`{"arr": [1, 2, {"nested": true}], "s": "x"}`, []Span{{0, 1, "json.brace"}, {1, 6, "json.str"}, {8, 9, "json.brace"}, {9, 10, "json.number"}, {12, 13, "json.number"}, {15, 16, "json.brace"}, {16, 24, "json.str"}, {26, 30, "json.bool_true"}, {30, 31, "json.brace"}, {31, 32, "json.brace"}, {34, 37, "json.str"}, {39, 42, "json.str"}, {42, 43, "json.brace"}, {1, 6, "json.key"}, {16, 24, "json.key"}, {34, 37, "json.key"}}},
	{`{}`, []Span{{0, 1, "json.brace"}, {1, 2, "json.brace"}}},
	{`[]`, []Span{{0, 1, "json.brace"}, {1, 2, "json.brace"}}},
	{`null`, []Span{{0, 4, "json.null"}}},
	{`false`, []Span{{0, 5, "json.bool_false"}}},
	{`true`, []Span{{0, 4, "json.bool_true"}}},
	{`0x1f`, []Span{{0, 4, "json.number"}}},
	{`-1.5e-3`, []Span{{0, 7, "json.number"}}},
	{`123abc`, nil},
	{`trueé`, nil},
	{`étrue`, nil},
	{`  `, nil},
	{``, nil},
	{`b"x": 1`, []Span{{0, 4, "json.str"}, {6, 7, "json.number"}, {0, 4, "json.key"}}},
	{`é:"x"`, []Span{{2, 5, "json.str"}}},
	{`"x":é`, []Span{{0, 3, "json.str"}, {0, 3, "json.key"}}},
	{`"é": 1`, []Span{{0, 3, "json.str"}, {5, 6, "json.number"}, {0, 3, "json.key"}}},
}

func TestJSONHighlighter(t *testing.T) {
	h := JSONHighlighter{}
	for _, test := range highlighterTestJSONCases {
		highlighterTestCheck(t, "JSONHighlighter", h, test.input, test.spans)
	}

	// The upstream test used json.dumps with and without indentation.
	indented := "{\n    \"name\": \"apple\",\n    \"count\": 1\n}"
	expectedIndented := []Span{
		{0, 1, "json.brace"},
		{6, 12, "json.str"},
		{14, 21, "json.str"},
		{27, 34, "json.str"},
		{36, 37, "json.number"},
		{38, 39, "json.brace"},
		{6, 12, "json.key"},
		{27, 34, "json.key"},
	}
	highlighterTestCheck(t, "JSONHighlighter indented", h, indented, expectedIndented)

	compact := `{"name": "apple", "count": 1}`
	expectedCompact := []Span{
		{0, 1, "json.brace"},
		{1, 7, "json.str"},
		{9, 16, "json.str"},
		{18, 25, "json.str"},
		{27, 28, "json.number"},
		{28, 29, "json.brace"},
		{1, 7, "json.key"},
		{18, 25, "json.key"},
	}
	highlighterTestCheck(t, "JSONHighlighter compact", h, compact, expectedCompact)

	// A round trip through encoding/json should highlight identically to a
	// freshly constructed Text (smoke check that every key is found).
	payload, err := json.Marshal(map[string]any{"name": "apple", "count": 1})
	if err != nil {
		t.Fatal(err)
	}
	text := NewText(string(payload))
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
	custom := JSONHighlighter{BaseStyle: "j."}
	text = NewText(`"a": 1`)
	custom.Highlight(text)
	want := []Span{{0, 3, "j.str"}, {5, 6, "j.number"}, {0, 3, "json.key"}}
	if !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("JSON BaseStyle override: got %v", highlighterTestFormat(text.Spans()))
	}
	custom = JSONHighlighter{Highlights: []string{`(?P<word>true)`}}
	text = NewText("true")
	custom.Highlight(text)
	if want := []Span{{0, 4, "json.word"}}; !reflect.DeepEqual(text.Spans(), want) {
		t.Fatalf("JSON Highlights override: got %v", highlighterTestFormat(text.Spans()))
	}
	var _ Highlighter = NewJSONHighlighter()
}

var highlighterTestISO8601Cases = []struct {
	input string
	spans []Span
}{
	{"2008-08", []Span{{0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}}},
	{"2008-08-30", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}, {8, 10, "iso8601.day"}}},
	{"20080830", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {4, 6, "iso8601.month"}, {6, 8, "iso8601.day"}}},
	{"2008-243", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 8, "iso8601.day"}}},
	{"2008243", []Span{{0, 7, "iso8601.date"}, {0, 4, "iso8601.year"}, {4, 7, "iso8601.day"}}},
	{"2008-W35", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {6, 8, "iso8601.week"}}},
	{"2008W35", []Span{{0, 7, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.week"}}},
	{"2008-W35-6", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {6, 8, "iso8601.week"}, {9, 10, "iso8601.day"}}},
	{"2008W356", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.week"}, {7, 8, "iso8601.day"}}},
	{"17:21", []Span{{0, 5, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}}},
	{"1721", []Span{{0, 4, "iso8601.time"}, {0, 2, "iso8601.hour"}, {2, 4, "iso8601.minute"}}},
	{"172159", []Span{{0, 6, "iso8601.time"}, {0, 2, "iso8601.hour"}, {2, 4, "iso8601.minute"}, {4, 6, "iso8601.second"}}},
	{"Z", []Span{{0, 1, "iso8601.timezone"}}},
	{"+07", []Span{{0, 3, "iso8601.timezone"}}},
	{"+07:00", []Span{{0, 6, "iso8601.timezone"}}},
	{"17:21:59+07:00", []Span{{0, 8, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}, {6, 8, "iso8601.second"}, {8, 14, "iso8601.timezone"}}},
	{"172159+0700", []Span{{0, 6, "iso8601.time"}, {0, 2, "iso8601.hour"}, {2, 4, "iso8601.minute"}, {4, 6, "iso8601.second"}, {6, 11, "iso8601.timezone"}}},
	{"172159+07", []Span{{0, 6, "iso8601.time"}, {0, 2, "iso8601.hour"}, {2, 4, "iso8601.minute"}, {4, 6, "iso8601.second"}, {6, 9, "iso8601.timezone"}}},
	{"2008-08-30 17:21:59", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {4, 5, "iso8601.hyphen"}, {5, 7, "iso8601.month"}, {8, 10, "iso8601.day"}, {11, 19, "iso8601.time"}, {11, 13, "iso8601.hour"}, {14, 16, "iso8601.minute"}, {17, 19, "iso8601.second"}}},
	{"20080830 172159", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {4, 6, "iso8601.month"}, {6, 8, "iso8601.day"}, {9, 15, "iso8601.time"}, {9, 11, "iso8601.hour"}, {11, 13, "iso8601.minute"}, {13, 15, "iso8601.second"}}},
	{"2008-08-30+07:00", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}, {8, 10, "iso8601.day"}, {10, 16, "iso8601.timezone"}}},
	{"01:45:36", []Span{{0, 8, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}, {6, 8, "iso8601.second"}}},
	{"01:45:36.123+07:00", []Span{{0, 12, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}, {6, 8, "iso8601.second"}, {8, 12, "iso8601.frac"}, {12, 18, "iso8601.timezone"}}},
	{"2008-08-30T01:45:36", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}, {8, 10, "iso8601.day"}, {11, 19, "iso8601.time"}, {11, 13, "iso8601.hour"}, {14, 16, "iso8601.minute"}, {17, 19, "iso8601.second"}}},
	{"2008-08-30T01:45:36.123Z", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}, {8, 10, "iso8601.day"}, {11, 23, "iso8601.time"}, {11, 13, "iso8601.hour"}, {14, 16, "iso8601.minute"}, {17, 19, "iso8601.second"}, {19, 23, "iso8601.ms"}, {23, 24, "iso8601.timezone"}}},
	// Additional oracle-checked cases.
	{"2008-08\n", []Span{{0, 4, "iso8601.year"}, {5, 7, "iso8601.month"}}},
	{"2008-08\nx", nil},
	{"2008-08-30 17:21", nil},
	{"2008-08-30 172159", nil},
	{"20080830 17:21:59", nil},
	{"01:45:36.123", []Span{{0, 12, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}, {6, 8, "iso8601.second"}, {8, 12, "iso8601.frac"}}},
	{"2008-W53-7", []Span{{0, 10, "iso8601.date"}, {0, 4, "iso8601.year"}, {6, 8, "iso8601.week"}, {9, 10, "iso8601.day"}}},
	{"2008-366", []Span{{0, 8, "iso8601.date"}, {0, 4, "iso8601.year"}, {5, 8, "iso8601.day"}}},
	{"00:00", []Span{{0, 5, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}}},
	{"24:00", nil},
	{"99", nil},
	{"2008-13", nil},
	{"2008-00", nil},
	{"-2008-08-30", []Span{{0, 11, "iso8601.date"}, {0, 5, "iso8601.year"}, {6, 8, "iso8601.month"}, {9, 11, "iso8601.day"}}},
	{"12345-08-30", []Span{{0, 11, "iso8601.date"}, {0, 5, "iso8601.year"}, {6, 8, "iso8601.month"}, {9, 11, "iso8601.day"}}},
	{"01:45:36.123456789Z", []Span{{0, 18, "iso8601.time"}, {0, 2, "iso8601.hour"}, {3, 5, "iso8601.minute"}, {6, 8, "iso8601.second"}, {8, 18, "iso8601.frac"}, {18, 19, "iso8601.timezone"}}},
	{"17:21:59z", nil},
}

func TestISO8601Highlighter(t *testing.T) {
	h := ISO8601Highlighter{}
	for _, test := range highlighterTestISO8601Cases {
		highlighterTestCheck(t, "ISO8601Highlighter", h, test.input, test.spans)
	}
	custom := ISO8601Highlighter{BaseStyle: "iso."}
	highlighterTestCheck(t, "ISO8601 BaseStyle", custom, "17:21", []Span{{0, 5, "iso.time"}, {0, 2, "iso.hour"}, {3, 5, "iso.minute"}})
	var _ Highlighter = NewISO8601Highlighter()
}

func TestISO8601HighlighterWholeStringOnly(t *testing.T) {
	// The ISO 8601 patterns are anchored: they only highlight a string that is
	// entirely a date/time.
	h := ISO8601Highlighter{}
	for _, input := range []string{"date 2008-08-30", "2008-08-30 trailing", "x17:21", "17:21x"} {
		if spans := highlighterTestSpans(h, input); len(spans) != 0 {
			t.Errorf("%q: expected no spans, got %v", input, highlighterTestFormat(spans))
		}
	}
}

func TestHighlighterUnicodeOffsets(t *testing.T) {
	// Spans are character offsets even when multibyte runes precede a match.
	highlighterTestCheck(t, "ReprHighlighter unicode", ReprHighlighter{}, "héllo 123 \"x\"", []Span{
		{6, 9, "repr.number"},
		{10, 13, "repr.str"},
	})
	highlighterTestCheck(t, "JSONHighlighter unicode", JSONHighlighter{}, `{"é": "ü"}`, []Span{
		{0, 1, "json.brace"},
		{1, 4, "json.str"},
		{6, 9, "json.str"},
		{9, 10, "json.brace"},
		{1, 4, "json.key"},
	})
}

func TestHighlighterExportedPatterns(t *testing.T) {
	for _, pattern := range append(append(append([]string{}, ReprHighlights...), JSONHighlights...), ISO8601Highlights...) {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Errorf("exported pattern does not compile: %v: %s", err, pattern)
		}
	}
	if _, err := regexp.Compile(ReprCombinedPattern); err != nil {
		t.Errorf("ReprCombinedPattern does not compile: %v", err)
	}
	if _, err := regexp.Compile(JSONCombinedPattern); err != nil {
		t.Errorf("JSONCombinedPattern does not compile: %v", err)
	}
	if _, err := regexp.Compile(JSONStrPattern); err != nil {
		t.Errorf("JSONStrPattern does not compile: %v", err)
	}
	if len(ReprHighlights) != 4 {
		t.Errorf("expected 4 ReprHighlights, got %d", len(ReprHighlights))
	}
	if len(JSONHighlights) != 1 || len(ISO8601Highlights) != 13 {
		t.Errorf("unexpected highlight counts: json=%d iso=%d", len(JSONHighlights), len(ISO8601Highlights))
	}
	for _, whitespace := range []rune{' ', '\n', '\r', '\t'} {
		if !JSONWhitespace[whitespace] {
			t.Errorf("JSONWhitespace missing %q", whitespace)
		}
	}
	if JSONWhitespace['x'] {
		t.Error("JSONWhitespace should not contain 'x'")
	}
}

func TestJSONHighlighterLongInputs(t *testing.T) {
	// Exercise the lookaround matcher over longer inputs with many candidates.
	input := strings.Repeat(`"key": 123, `, 50)
	spans := highlighterTestSpans(JSONHighlighter{}, input)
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
