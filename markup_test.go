package rich

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func markupTestTextToken(position int, text string) MarkupToken {
	return MarkupToken{Position: position, Text: text}
}

func markupTestTagToken(position int, name string) MarkupToken {
	tag := NewTag(name)
	return MarkupToken{Position: position, Tag: &tag}
}

func markupTestTagParamsToken(position int, name, parameters string) MarkupToken {
	tag := NewTag(name, parameters)
	return MarkupToken{Position: position, Tag: &tag}
}

func markupTestFormatSpans(spans []Span) []string {
	formatted := make([]string, len(spans))
	for index, span := range spans {
		formatted[index] = fmt.Sprintf("Span(%d, %d, %#v)", span.Start, span.End, span.Style)
	}
	return formatted
}

func markupTestCheck(t *testing.T, markup string, emoji bool, variant EmojiVariant, wantPlain string, wantSpans []Span, wantErr string) {
	t.Helper()
	got, err := RenderMarkup(markup, "", emoji, variant)
	if wantErr != "" {
		if err == nil {
			t.Fatalf("RenderMarkup(%q): expected error %q, got text %q", markup, wantErr, got.Plain())
		}
		var markupErr *MarkupError
		if !errors.As(err, &markupErr) {
			t.Fatalf("RenderMarkup(%q): error type %T, want *MarkupError (%v)", markup, err, err)
		}
		if markupErr.Error() != wantErr {
			t.Errorf("RenderMarkup(%q): error = %q, want %q", markup, markupErr.Error(), wantErr)
		}
		if got != nil {
			t.Errorf("RenderMarkup(%q): expected nil text on error, got %q", markup, got.Plain())
		}
		return
	}
	if err != nil {
		t.Fatalf("RenderMarkup(%q): unexpected error: %v", markup, err)
	}
	if got.Plain() != wantPlain {
		t.Errorf("RenderMarkup(%q): plain = %q, want %q", markup, got.Plain(), wantPlain)
	}
	wantText := NewText(wantPlain)
	wantText.SetSpans(wantSpans)
	if !got.Equal(wantText) {
		t.Errorf("RenderMarkup(%q): spans = %v, want %v", markup, markupTestFormatSpans(got.Spans()), markupTestFormatSpans(wantSpans))
	}
}

func TestMarkupErrorType(t *testing.T) {
	err := &MarkupError{Message: "boom"}
	if err.Error() != "boom" {
		t.Errorf("Error() = %q", err.Error())
	}
	var nilErr *MarkupError
	if nilErr.Error() != "" {
		t.Errorf("nil Error() = %q", nilErr.Error())
	}
	var wrapped error = err
	var target *MarkupError
	if !errors.As(wrapped, &target) || target != err {
		t.Error("errors.As failed for *MarkupError")
	}
}

func TestMarkupTag(t *testing.T) {
	tag := NewTag("bold")
	if tag.Name != "bold" || tag.Parameters != nil {
		t.Fatalf("NewTag(bold) = %+v", tag)
	}
	if tag.String() != "bold" {
		t.Errorf("String() = %q", tag.String())
	}
	if tag.Markup() != "[bold]" {
		t.Errorf("Markup() = %q", tag.Markup())
	}

	params := "https://example.org"
	link := NewTag("link", params)
	if link.Parameters == nil || *link.Parameters != params {
		t.Fatalf("link parameters = %v", link.Parameters)
	}
	if link.String() != "link https://example.org" {
		t.Errorf("link String() = %q", link.String())
	}
	if link.Markup() != "[link=https://example.org]" {
		t.Errorf("link Markup() = %q", link.Markup())
	}

	empty := NewTag("bold", "")
	if empty.Parameters == nil || *empty.Parameters != "" {
		t.Fatalf("empty parameters not preserved: %v", empty.Parameters)
	}
	if empty.String() != "bold " {
		t.Errorf("empty String() = %q", empty.String())
	}
	if empty.Markup() != "[bold=]" {
		t.Errorf("empty Markup() = %q", empty.Markup())
	}

	literal := Tag{Name: "/bold"}
	if literal.String() != "/bold" || literal.Markup() != "[/bold]" {
		t.Errorf("literal tag = %q / %q", literal.String(), literal.Markup())
	}
	var zero Tag
	if zero.String() != "" || zero.Markup() != "[]" {
		t.Errorf("zero tag = %q / %q", zero.String(), zero.Markup())
	}
}

func TestMarkupRETags(t *testing.T) {
	matchAtStart := func(s string) []string {
		indices := RETags.FindStringSubmatchIndex(s)
		if len(indices) == 0 || indices[0] != 0 {
			return nil
		}
		return RETags.FindStringSubmatch(s)
	}

	matchCases := []struct {
		input  string
		groups []string
	}{
		{"[true]", []string{"[true]", "[true]", "", "true"}},
		{"[false]", []string{"[false]", "[false]", "", "false"}},
		{"[none]", []string{"[none]", "[none]", "", "none"}},
		{"[color(1)]", []string{"[color(1)]", "[color(1)]", "", "color(1)"}},
		{"[#ff00ff]", []string{"[#ff00ff]", "[#ff00ff]", "", "#ff00ff"}},
		{"[/]", []string{"[/]", "[/]", "", "/"}},
		{"[@]", []string{"[@]", "[@]", "", "@"}},
		{"[@foo]", []string{"[@foo]", "[@foo]", "", "@foo"}},
		{"[@foo=bar]", []string{"[@foo=bar]", "[@foo=bar]", "", "@foo=bar"}},
		{"[a-b]", []string{"[a-b]", "[a-b]", "", "a-b"}},
		{`\[bold]`, []string{`\[bold]`, `\[bold]`, `\`, "bold"}},
		{`\\[bold]`, []string{`\\[bold]`, `\\[bold]`, `\\`, "bold"}},
		{"[bold red]x[/bold red]", []string{"[bold red]", "[bold red]", "", "bold red"}},
	}
	for _, test := range matchCases {
		got := matchAtStart(test.input)
		if !reflect.DeepEqual(got, test.groups) {
			t.Errorf("RETags at start of %q = %v, want %v", test.input, got, test.groups)
		}
	}

	// Mirrors test_re_no_match from the upstream test suite. Note that
	// "x[a]" does contain a tag, just not at the start of the string.
	nonMatches := []string{"[True]", "[False]", "[None]", "[1]", "[2]", "[]", "[Bold]", "[*]", "x[a]"}
	for _, input := range nonMatches {
		if got := matchAtStart(input); got != nil {
			t.Errorf("RETags unexpectedly matched at start of %q: %v", input, got)
		}
	}
	if got := RETags.FindString("x[a]"); got != "[a]" {
		t.Errorf("RETags.FindString(x[a]) = %q", got)
	}

	// Multiple tags are located independently.
	all := RETags.FindAllString("[bold]x[red]y[/]", -1)
	wantAll := []string{"[bold]", "[red]", "[/]"}
	if !reflect.DeepEqual(all, wantAll) {
		t.Errorf("FindAllString = %v, want %v", all, wantAll)
	}
}

func TestMarkupREHandler(t *testing.T) {
	cases := []struct {
		input string
		want  []string // nil means no match
	}{
		{"click", []string{"click", "click", ""}},
		{"click()", []string{"click()", "click", "()"}},
		{"click('a', 1)", []string{"click('a', 1)", "click", "('a', 1)"}},
		{"foo.bar", []string{"foo.bar", "foo.bar", ""}},
		{"_x1", []string{"_x1", "_x1", ""}},
		{"händler", []string{"händler", "händler", ""}},
		{"", []string{"", "", ""}},
		{"1.5", []string{"1.5", "1.5", ""}},
		{"...", []string{"...", "...", ""}},
		{"True", []string{"True", "True", ""}},
		{"alert", []string{"alert", "alert", ""}},
		{"a-b", nil},
		{"a b", nil},
	}
	for _, test := range cases {
		got := REHandler.FindStringSubmatch(test.input)
		if test.want == nil {
			if got != nil {
				t.Errorf("REHandler(%q) = %v, want no match", test.input, got)
			}
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("REHandler(%q) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestMarkupParse(t *testing.T) {
	cases := []struct {
		markup string
		want   []MarkupToken
	}{
		{"", []MarkupToken{}},
		{"hello", []MarkupToken{markupTestTextToken(0, "hello")}},
		{"[bold]Hello[/bold]", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(11, "Hello"), // position is where the closing tag starts
			markupTestTagToken(11, "/bold"),
		}},
		{"[bold]Hello", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(6, "Hello"),
		}},
		{"hello [bold]world[/]", []MarkupToken{
			markupTestTextToken(6, "hello "),
			markupTestTagToken(6, "bold"),
			markupTestTextToken(17, "world"),
			markupTestTagToken(17, "/"),
		}},
		{`\[bold]not bold`, []MarkupToken{
			markupTestTextToken(0, "[bold]"),
			markupTestTextToken(7, "not bold"),
		}},
		{`\\[bold]literal backslashes and tag`, []MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTagToken(2, "bold"),
			markupTestTextToken(8, "literal backslashes and tag"),
		}},
		{`\\\[bold]`, []MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTextToken(2, "[bold]"),
		}},
		{`a\b`, []MarkupToken{markupTestTextToken(0, `a\b`)}},
		{"[bold red]x[/bold red]", []MarkupToken{
			markupTestTagToken(0, "bold red"),
			markupTestTextToken(11, "x"),
			markupTestTagToken(11, "/bold red"),
		}},
		{"[link=https://example.org]text[/link]", []MarkupToken{
			markupTestTagParamsToken(0, "link", "https://example.org"),
			markupTestTextToken(30, "text"),
			markupTestTagToken(30, "/link"),
		}},
		{"[@click='alert(1)']Click[/]", []MarkupToken{
			markupTestTagParamsToken(0, "@click", "'alert(1)'"),
			markupTestTextToken(24, "Click"),
			markupTestTagToken(24, "/"),
		}},
		{"[@click]Click[/]", []MarkupToken{
			markupTestTagToken(0, "@click"),
			markupTestTextToken(13, "Click"),
			markupTestTagToken(13, "/"),
		}},
		{"[@click=]Click[/]", []MarkupToken{
			markupTestTagParamsToken(0, "@click", ""),
			markupTestTextToken(14, "Click"),
			markupTestTagToken(14, "/"),
		}},
		{"x[bold]y", []MarkupToken{
			markupTestTextToken(1, "x"),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(7, "y"),
		}},
		// Positions are character (rune) offsets, not byte offsets.
		{"é[bold]x[/bold]", []MarkupToken{
			markupTestTextToken(1, "é"),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(8, "x"),
			markupTestTagToken(8, "/bold"),
		}},
		{"[bold][red]x[/red][/bold]", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "red"),
			markupTestTextToken(12, "x"),
			markupTestTagToken(12, "/red"),
			markupTestTagToken(18, "/bold"),
		}},
		{"[bold][/]", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "/"),
		}},
		{"[/]", []MarkupToken{markupTestTagToken(0, "/")}},
		{"[/bold]", []MarkupToken{markupTestTagToken(0, "/bold")}},
		{"[bold]x[/bold]y", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(7, "x"),
			markupTestTagToken(7, "/bold"),
			markupTestTextToken(14, "y"),
		}},
		{"[bold red]é[/]", []MarkupToken{
			markupTestTagToken(0, "bold red"),
			markupTestTextToken(11, "é"),
			markupTestTagToken(11, "/"),
		}},
		{"[Bold]", []MarkupToken{markupTestTextToken(0, "[Bold]")}},
		{"[[bold]]", []MarkupToken{
			markupTestTextToken(1, "["),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(7, "]"),
		}},
		{"[bold=red]x[/]", []MarkupToken{
			markupTestTagParamsToken(0, "bold", "red"),
			markupTestTextToken(11, "x"),
			markupTestTagToken(11, "/"),
		}},
		{"[bold=]x[/]", []MarkupToken{
			markupTestTagParamsToken(0, "bold", ""),
			markupTestTextToken(8, "x"),
			markupTestTagToken(8, "/"),
		}},
		{"[=x]", []MarkupToken{markupTestTextToken(0, "[=x]")}},
		{"[bold][bold]x[/bold]y[/bold]", []MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "bold"),
			markupTestTextToken(13, "x"),
			markupTestTagToken(13, "/bold"),
			markupTestTextToken(21, "y"),
			markupTestTagToken(21, "/bold"),
		}},
		{"[red]x[/RED]", []MarkupToken{
			markupTestTagToken(0, "red"),
			markupTestTextToken(6, "x"),
			markupTestTagToken(6, "/RED"),
		}},
		{`\\\[red]x`, []MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTextToken(2, "[red]"),
			markupTestTextToken(8, "x"),
		}},
		{"a[b", []MarkupToken{markupTestTextToken(0, "a[b")}},
		{"[a]", []MarkupToken{markupTestTagToken(0, "a")}},
		// Upstream test_parse case.
		{`[foo]hello[/foo][bar]world[/]\[escaped]`, []MarkupToken{
			markupTestTagToken(0, "foo"),
			markupTestTextToken(10, "hello"),
			markupTestTagToken(10, "/foo"),
			markupTestTagToken(16, "bar"),
			markupTestTextToken(26, "world"),
			markupTestTagToken(26, "/"),
			markupTestTextToken(29, "[escaped]"),
		}},
	}

	for _, test := range cases {
		got := ParseMarkup(test.markup)
		if len(got) == 0 && len(test.want) == 0 {
			// Also ensure an empty result is an empty slice, not nil? Only
			// length matters for equivalence with Python's iterable.
			if reflect.DeepEqual(TokenizeMarkup(test.markup), got) == false {
				t.Errorf("TokenizeMarkup(%q) differs from ParseMarkup", test.markup)
			}
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("ParseMarkup(%q) =\n %#v\nwant\n %#v", test.markup, got, test.want)
			continue
		}
		if !reflect.DeepEqual(TokenizeMarkup(test.markup), got) {
			t.Errorf("TokenizeMarkup(%q) differs from ParseMarkup", test.markup)
		}
		for _, token := range got {
			if token.Tag != nil && token.IsText() {
				t.Errorf("ParseMarkup(%q): tag token reported IsText", test.markup)
			}
			if token.Tag == nil && !token.IsText() {
				t.Errorf("ParseMarkup(%q): text token reported !IsText", test.markup)
			}
		}
	}
}

func TestMarkupEscape(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"hello", "hello"},
		{"foo[bar]", `foo\[bar]`},
		{`foo\[bar]`, `foo\\\[bar]`},
		{"[5]", "[5]"},
		{`\[5]`, `\[5]`},
		{"[@foo]", `\[@foo]`},
		{"[@]", `\[@]`},
		{"[nil, [nil]]", `[nil, \[nil]]`},
		{`C:\`, `C:\\`},
		{"[bold]", `\[bold]`},
		{"[bold]x[/bold]", `\[bold]x\[/bold]`},
		{`\[bold]`, `\\\[bold]`},
		{`\\[bold]`, `\\\\\[bold]`},
		{`abc\`, `abc\\`},
		{`abc\\`, `abc\\`},
		{`abc\\\`, `abc\\\`},
		{`a\b`, `a\b`},
		{"[", "["},
		{"[1]", "[1]"},
		{"[red", "[red"},
		{`\x[red]`, `\x\[red]`},
		{"[red][blue]", `\[red]\[blue]`},
		{"é[red]", `é\[red]`},
		{`[red]C:\\[/red]`, `\[red]C:\\\\\[/red]`},
		{`[[x]]`, `[\[x]]`},
		{`a [b] \[c]`, `a \[b] \\\[c]`},
	}
	for _, test := range cases {
		if got := EscapeMarkup(test.input); got != test.want {
			t.Errorf("EscapeMarkup(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestMarkupEscapeRoundTrip(t *testing.T) {
	// Embedded in a styled tag, escape followed by render recovers the
	// original text exactly (including trailing backslashes).
	values := []string{
		"foo[bar]",
		`foo\[bar]`,
		"[5]",
		"[@foo]",
		"[@]",
		"[nil, [nil]]",
		`C:\`,
		"[bold]",
		"[bold]x[/bold]",
		`[red]C:\\[/red]`,
		"hello",
		"a ] b [ c",
		`[[x]]`,
	}
	for _, value := range values {
		markup := "[red]" + EscapeMarkup(value) + "[/red]"
		got, err := RenderMarkup(markup, "", false, "")
		if err != nil {
			t.Errorf("RenderMarkup(%q): unexpected error: %v", markup, err)
			continue
		}
		want := NewText(value)
		want.SetSpans([]Span{{Start: 0, End: want.Len(), Style: "red"}})
		if !got.Equal(want) {
			t.Errorf("round trip %q via %q: plain=%q spans=%v, want plain=%q spans=%v",
				value, markup, got.Plain(), markupTestFormatSpans(got.Spans()), value, markupTestFormatSpans(want.Spans()))
		}
	}
}

func TestMarkupRender(t *testing.T) {
	cases := []struct {
		markup string
		plain  string
		spans  []Span
	}{
		{"[bold]FOO[/bold]", "FOO", []Span{{0, 3, "bold"}}},
		{`[[1], [1,2,3,4], ["hello"], [None], [False], [True]] []`, `[[1], [1,2,3,4], ["hello"], [None], [False], [True]] []`, nil},
		{"[link=foo]FOO[/link]", "FOO", []Span{{0, 3, "link foo"}}},
		{"[green]X[blue]Y[/blue]Z[/green]", "XYZ", []Span{{0, 3, "green"}, {1, 2, "blue"}}},
		{"[green]X[bold]Y[/green]Z[/bold]", "XYZ", []Span{{0, 2, "green"}, {1, 3, "bold"}}},
		{"[red][blue]B[/blue]R[/red]", "BR", []Span{{0, 2, "red"}, {0, 1, "blue"}}},
		{"[bold]X[/]Y", "XY", []Span{{0, 1, "bold"}}},
		{"[green]X[bold]Y[/]Z[/]", "XYZ", []Span{{0, 3, "green"}, {1, 2, "bold"}}},
		{"[dim white][url=[/]", "[url=", []Span{{0, 5, "dim white"}}},
		{`\\[bold]FOO`, `\FOO`, []Span{{1, 4, "bold"}}},
		{`\[bold]FOO`, "[bold]FOO", nil},
		{`\\[bold]some text[/]`, `\some text`, []Span{{1, 10, "bold"}}},
		{`\\\[bold]some text\[/]`, `\[bold]some text[/]`, nil},
		{`\\`, `\\`, nil},
		{`\\\\`, `\\\\`, nil},
		{"[bold]unclosed", "unclosed", []Span{{0, 8, "bold"}}},
		{"[red]a[bold]b[/red]c[/bold]", "abc", []Span{{0, 2, "red"}, {1, 3, "bold"}}},
		{"[red]é[/red]", "é", []Span{{0, 1, "red"}}},
		{"é[red]x[/red]", "éx", []Span{{1, 2, "red"}}},
		{"[#ff0000]x[/#ff0000]", "x", []Span{{0, 1, "#ff0000"}}},
		{"[bold red on blue]x[/]", "x", []Span{{0, 1, "bold red on blue"}}},
		{":smile: [bold]x[/]", ":smile: x", []Span{{8, 9, "bold"}}},
		{"[bold]:smile:[/]", ":smile:", []Span{{0, 7, "bold"}}},
		{`[a\b]x[/a\b]`, "x", []Span{{0, 1, `a\b`}}},
		{"[a=b=c]x[/a=b=c]", "x", []Span{{0, 1, "a b=c"}}},
		{"[ / ]", "[ / ]", nil},
		{"[bold][/bold]", "", []Span{{0, 0, "bold"}}},
		{"[red][/]", "", []Span{{0, 0, "red"}}},
		{"[red]x[/red][blue]y[/blue]", "xy", []Span{{0, 1, "red"}, {1, 2, "blue"}}},
		{"[a]x[/a][b]y[/b]", "xy", []Span{{0, 1, "a"}, {1, 2, "bold"}}},
		{"[b]x[/b]", "x", []Span{{0, 1, "bold"}}},
		{"[red][red]x[/red]y[/red]", "xy", []Span{{0, 2, "red"}, {0, 1, "red"}}},
		{"[red][bold]x", "x", []Span{{0, 1, "red"}, {0, 1, "bold"}}},
		{"[red]x[/ red ]", "x", []Span{{0, 1, "red"}}},
		{"[red]x[/RED]", "x", []Span{{0, 1, "red"}}},
		{"[bold=1]x[/bold=1]", "x", []Span{{0, 1, "bold 1"}}},
		{"[bold=1]x[/bold]", "x", []Span{{0, 1, "bold 1"}}},
		{"[bold]x[/bold=1]", "x", []Span{{0, 1, "bold"}}},
		{"[bold=]x[/]", "x", []Span{{0, 1, "bold "}}},
		{"[color(1)]x[/color(1)]", "x", []Span{{0, 1, "color(1)"}}},
		{"[not bold]x[/]", "x", []Span{{0, 1, "not bold"}}},
		{"[#ff0000 on #00ff00]x[/]", "x", []Span{{0, 1, "#ff0000 on #00ff00"}}},
		{"[bold underline]x[/]", "x", []Span{{0, 1, "bold underline"}}},
		{"[red]x[bold]y[/]", "xy", []Span{{0, 2, "red"}, {1, 2, "bold"}}},
		{"[]", "[]", nil},
		{"[bold]", "", []Span{{0, 0, "bold"}}},
		{"[bold][/bold]x", "x", []Span{{0, 0, "bold"}}},
		{"x[bold][/bold]y", "xy", []Span{{1, 1, "bold"}}},
		{"[red]x[/]", "x", []Span{{0, 1, "red"}}},
		// Ordering when several spans start at the same offset.
		{"[a][b][c]x[/c][/b][/a]", "x", []Span{{0, 1, "a"}, {0, 1, "bold"}, {0, 1, "conceal"}}},
		{"[a]x[b]y[c]z[/c][/b][/a]", "xyz", []Span{{0, 3, "a"}, {1, 3, "bold"}, {2, 3, "conceal"}}},
		{"[a][/][b][/]", "", []Span{{0, 0, "bold"}, {0, 0, "a"}}},
	}
	for _, test := range cases {
		markupTestCheck(t, test.markup, false, "", test.plain, test.spans, "")
	}
}

func TestMarkupRenderBaseStyle(t *testing.T) {
	text, err := RenderMarkup("[bold]x[/]", "red", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := textStyleString(text.Style()); got != "red" {
		t.Errorf("base style = %q, want red", got)
	}
	if want := ([]Span{{0, 1, "bold"}}); !reflect.DeepEqual(text.Spans(), want) {
		t.Errorf("spans = %v", text.Spans())
	}

	style := NewStyle(WithBold(true))
	text, err = RenderMarkup("plain", style, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if !textStyleEqual(text.Style(), style) {
		t.Errorf("base style = %#v, want %#v", text.Style(), style)
	}

	text, err = RenderMarkup("plain", nil, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if textStyleString(text.Style()) != "" {
		t.Errorf("nil base style = %q, want empty", textStyleString(text.Style()))
	}

	// Fast path (no "[" in markup) and slow path both keep the base style.
	for _, markup := range []string{"plain", "[bold]plain[/]"} {
		text, err = RenderMarkup(markup, "blue on white", false, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := textStyleString(text.Style()); got != "blue on white" {
			t.Errorf("RenderMarkup(%q) base style = %q", markup, got)
		}
	}
}

func TestMarkupRenderErrors(t *testing.T) {
	cases := []struct {
		markup string
		errMsg string
	}{
		{"foo[/]", `closing tag '[/]' at position 3 has nothing to close`},
		{"foo[/bar]", `closing tag '[/bar]' at position 3 doesn't match any open tag`},
		{"[foo]hello[/bar]", `closing tag '[/bar]' at position 10 doesn't match any open tag`},
		{"[red]x[/red][/red]", `closing tag '[/red]' at position 12 doesn't match any open tag`},
		{"[bold]x[/bold][/bold]", `closing tag '[/bold]' at position 14 doesn't match any open tag`},
		{"[/ ]", `closing tag '[/]' at position 0 has nothing to close`},
		{"[/]", `closing tag '[/]' at position 0 has nothing to close`},
		{"[/bold]", `closing tag '[/bold]' at position 0 doesn't match any open tag`},
		{"[=]x[/]", `closing tag '[/]' at position 4 has nothing to close`},
		{"[red]x[/blue]", `closing tag '[/blue]' at position 6 doesn't match any open tag`},
		{"é[red]x[/blue]", `closing tag '[/blue]' at position 7 doesn't match any open tag`},
	}
	for _, test := range cases {
		markupTestCheck(t, test.markup, false, "", "", nil, test.errMsg)
	}
}

func TestMarkupRenderEmoji(t *testing.T) {
	cases := []struct {
		markup  string
		emoji   bool
		variant EmojiVariant
		plain   string
		spans   []Span
	}{
		{":smile:", false, "", ":smile:", nil},
		{":smile:", false, EmojiVariantText, ":smile:", nil},
		{":smile:", false, EmojiVariantEmoji, ":smile:", nil},
		{":smile:", true, "", "😄", nil},
		{":smile:", true, EmojiVariantText, "\U0001F604\uFE0E", nil},
		{":smile:", true, EmojiVariantEmoji, "\U0001F604\uFE0F", nil},
		{":smile-emoji:", true, "", "\U0001F604\uFE0F", nil},
		{":smile-emoji:", true, EmojiVariantText, "\U0001F604\uFE0F", nil},
		{":smile-text:", true, "", "\U0001F604\uFE0E", nil},
		{":smile-text:", true, EmojiVariantEmoji, "\U0001F604\uFE0E", nil},
		{":heart:", true, "", "\u2764", nil},
		{":heart:", true, EmojiVariantText, "\u2764\uFE0E", nil},
		{":heart:", true, EmojiVariantEmoji, "\u2764\uFE0F", nil},
		{":warning:\n:+1:", true, "", "\u26A0\n\U0001F44D", nil},
		{":warning:", true, EmojiVariantText, "\u26A0\uFE0E", nil},
		{":warning:", true, EmojiVariantEmoji, "\u26A0\uFE0F", nil},
		{":+1:", true, EmojiVariantText, "\U0001F44D\uFE0E", nil},
		{":+1:", true, EmojiVariantEmoji, "\U0001F44D\uFE0F", nil},
		{":notanemoji:", true, "", ":notanemoji:", nil},
		{"hello", true, EmojiVariantEmoji, "hello", nil},
		// When markup contains "[" the slow path does not apply the variant.
		{":smile: [bold]x[/]", false, "", ":smile: x", []Span{{8, 9, "bold"}}},
		{":smile: [bold]x[/]", true, "", "😄 x", []Span{{2, 3, "bold"}}},
		{":smile: [bold]x[/]", true, EmojiVariantText, "😄 x", []Span{{2, 3, "bold"}}},
		{":smile: [bold]x[/]", true, EmojiVariantEmoji, "😄 x", []Span{{2, 3, "bold"}}},
		{"[bold]:smile:[/]", false, "", ":smile:", []Span{{0, 7, "bold"}}},
		{"[bold]:smile:[/]", true, "", "😄", []Span{{0, 1, "bold"}}},
		{"[bold]:smile:[/]", true, EmojiVariantEmoji, "😄", []Span{{0, 1, "bold"}}},
		{"[bold] :smile:[/]", true, EmojiVariantText, " 😄", []Span{{0, 2, "bold"}}},
		{":smile-text: [red]x[/]", true, EmojiVariantEmoji, "\U0001F604\uFE0E x", []Span{{3, 4, "red"}}},
		{`\[bold] :smile:`, true, EmojiVariantText, "[bold] 😄", nil},
		{`\[bold] :smile:`, false, "", "[bold] :smile:", nil},
		{":smile:[bold]x[/]", true, "", "😄x", []Span{{1, 2, "bold"}}},
	}
	for _, test := range cases {
		markupTestCheck(t, test.markup, test.emoji, test.variant, test.plain, test.spans, "")
	}
}

func TestMarkupRenderMeta(t *testing.T) {
	cases := []struct {
		markup string
		key    string
		value  any
	}{
		{"[@click]x[/]", "@click", Tuple{}},
		{"[@click]x[/@click]", "@click", Tuple{}},
		{"[@click=]x[/]", "@click", Tuple{}},
		{"[@click=]x[/@click]", "@click", Tuple{}},
		{"[@click=close]x[/]", "@click", Tuple{"close", Tuple{}}},
		{"[@click=close()]x[/]", "@click", Tuple{"close", Tuple{}}},
		{"[@click=close('dialog')]x[/]", "@click", Tuple{"close", Tuple{"dialog"}}},
		{"[@click=close('dialog', 3)]x[/]", "@click", Tuple{"close", Tuple{"dialog", 3}}},
		{"[@click=(1, 2, 3)]x[/]", "@click", Tuple{1, 2, 3}},
		{"[@click=dot.name()]x[/]", "@click", Tuple{"dot.name", Tuple{}}},
		{"[@click=alert(1)]x[/]", "@click", Tuple{"alert", Tuple{1}}},
		{"[@click=alert(1,2)]x[/]", "@click", Tuple{"alert", Tuple{1, 2}}},
		{"[@click=alert]x[/]", "@click", Tuple{"alert", Tuple{}}},
		{"[@click=1.5]x[/]", "@click", Tuple{"1.5", Tuple{}}},
		{"[@click=1]x[/]", "@click", Tuple{"1", Tuple{}}},
		{"[@click=1,2]x[/]", "@click", Tuple{1, 2}},
		{"[@click=True]x[/]", "@click", Tuple{"True", Tuple{}}},
		{"[@click=(True)]x[/]", "@click", true},
		{"[@click=(None)]x[/]", "@click", nil},
		{"[@click='hello']x[/]", "@click", "hello"},
		{"[@click={'a': (1, 2), 'b': 3}]x[/]", "@click", map[string]any{"a": Tuple{1, 2}, "b": 3}},
		{"[@click={(1, 2)}]x[/]", "@click", Set{Tuple{1, 2}}},
		{"[@click=(1+2j)]x[/]", "@click", complex(1, 2)},
		{"[@click=1+2j]x[/]", "@click", complex(1, 2)},
		{"[@click=b'abc']x[/]", "@click", Bytes("abc")},
		{"[@click=(...)]x[/]", "@click", Ellipsis},
		{"[@click=(1,)]x[/]", "@click", Tuple{1}},
		{"[@click=()]x[/]", "@click", Tuple{}},
		{"[@click=0x10]x[/]", "@click", Tuple{"0x10", Tuple{}}},
		{"[@click=(0x10)]x[/]", "@click", 16},
		{"[@click=-1]x[/]", "@click", -1},
		{"[@click=(-1, +2)]x[/]", "@click", Tuple{-1, 2}},
		{"[@click=(1.5, -2.5e3)]x[/]", "@click", Tuple{1.5, -2500.0}},
		{"[@click=foo(1,2,3)]x[/]", "@click", Tuple{"foo", Tuple{1, 2, 3}}},
		{"[@click=foo(1,)]x[/]", "@click", Tuple{"foo", Tuple{1}}},
		{"[@click={}]x[/]", "@click", map[string]any{}},
		{"[@click=set()]x[/]", "@click", Tuple{"set", Tuple{}}},
		{"[@click=foo('a\\'b')]x[/]", "@click", Tuple{"foo", Tuple{"a'b"}}},
		{"[@click={1: 22}]x[/]", "@click", map[any]any{1: 22}},
		{"[@click={(1, 2): 'x'}]x[/]", "@click", map[any]any{TupleKey("(1, 2)"): "x"}},
		{"[@click={True: 1}]x[/]", "@click", map[any]any{true: 1}},
		{"[@foo=bar]x[/]", "@foo", Tuple{"bar", Tuple{}}},
		{"[@click][/]", "@click", Tuple{}},
	}
	for _, test := range cases {
		got, err := RenderMarkup(test.markup, "", false, "")
		if err != nil {
			t.Errorf("RenderMarkup(%q): unexpected error: %v", test.markup, err)
			continue
		}
		if len(got.Spans()) != 1 {
			t.Errorf("RenderMarkup(%q): got %d spans (%v), want 1", test.markup, len(got.Spans()), got.Spans())
			continue
		}
		span := got.Spans()[0]
		style, ok := span.Style.(Style)
		if !ok {
			t.Errorf("RenderMarkup(%q): style type %T, want rich.Style", test.markup, span.Style)
			continue
		}
		if len(style.Meta) != 1 {
			t.Errorf("RenderMarkup(%q): meta map = %#v, want exactly one entry", test.markup, style.Meta)
			continue
		}
		value, exists := style.Meta[test.key]
		if !exists {
			t.Errorf("RenderMarkup(%q): meta missing key %q: %#v", test.markup, test.key, style.Meta)
			continue
		}
		if !reflect.DeepEqual(value, test.value) {
			t.Errorf("RenderMarkup(%q): meta[%q] = %#v, want %#v", test.markup, test.key, value, test.value)
		}
	}

	// Span ranges for meta tags.
	text, err := RenderMarkup("foo[@click=close]bar[/]baz", "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "foobarbaz" {
		t.Fatalf("plain = %q", text.Plain())
	}
	if len(text.Spans()) != 1 || text.Spans()[0].Start != 3 || text.Spans()[0].End != 6 {
		t.Fatalf("spans = %v, want one span 3..6", text.Spans())
	}

	// Explicit and implicit closing tags; multiple meta spans.
	text, err = RenderMarkup("[@click=close('dialog', 3)]x[/][@click=other]y[/]", "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "xy" || len(text.Spans()) != 2 {
		t.Fatalf("plain=%q spans=%v", text.Plain(), text.Spans())
	}
	if text.Spans()[0].Start != 0 || text.Spans()[0].End != 1 || text.Spans()[1].Start != 1 || text.Spans()[1].End != 2 {
		t.Fatalf("spans ranges = %v", text.Spans())
	}

	// Nested meta tags produce spans ordered by start; equal start order is
	// reversed creation order followed by a stable sort by start.
	text, err = RenderMarkup("[@a]x[@b]y[/]z[/]", "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "xyz" || len(text.Spans()) != 2 {
		t.Fatalf("plain=%q spans=%v", text.Plain(), text.Spans())
	}
	first := text.Spans()[0]
	second := text.Spans()[1]
	if first.Start != 0 || first.End != 3 || second.Start != 1 || second.End != 2 {
		t.Fatalf("nested spans ranges = %v", text.Spans())
	}
	firstStyle := first.Style.(Style)
	secondStyle := second.Style.(Style)
	if !reflect.DeepEqual(firstStyle.Meta, map[string]any{"@a": Tuple{}}) {
		t.Errorf("first meta = %#v", firstStyle.Meta)
	}
	if !reflect.DeepEqual(secondStyle.Meta, map[string]any{"@b": Tuple{}}) {
		t.Errorf("second meta = %#v", secondStyle.Meta)
	}
}

func TestMarkupRenderMetaErrors(t *testing.T) {
	cases := []struct {
		markup string
		errMsg string
	}{
		{
			`[@click=sdfwer(sfs)]foo[/]`,
			`error parsing 'sdfwer(sfs)'; malformed node or string on line 1: Name(id='sfs', ctx=Load())`,
		},
		{
			`[@click='view.toggle]foo[/]`,
			`error parsing "'view.toggle" in "'view.toggle"; unterminated string literal (detected at line 1)`,
		},
		{
			`[@click=alert(1+]x[/]`,
			`error parsing 'alert(1+' in 'alert(1+'; '(' was never closed`,
		},
		{
			`[@click=1/0]x[/]`,
			`error parsing '1/0'; malformed node or string on line 1: BinOp(left=Constant(value=1, kind=None), op=Div(), right=Constant(value=0, kind=None))`,
		},
		{
			`[@click=)]x[/]`,
			`error parsing ')' in ')'; unmatched ')'`,
		},
		{
			`[@click=(1,2]x[/]`,
			`error parsing '(1,2' in '(1,2'; '(' was never closed`,
		},
		{
			`[@click=1 2]x[/]`,
			`error parsing '1 2' in '1 2'; invalid syntax`,
		},
		{
			`[@click=foo(,)]x[/]`,
			`error parsing '(,)' in 'foo(,)'; invalid syntax`,
		},
		{
			`[@click=foo(1 2)]x[/]`,
			`error parsing '(1 2)' in 'foo(1 2)'; invalid syntax. Perhaps you forgot a comma?`,
		},
		{
			`[@click=foo(*args)]x[/]`,
			`error parsing '(*args)' in 'foo(*args)'; cannot use starred expression here`,
		},
		{
			`[@click=foo bar]x[/]`,
			`error parsing 'foo bar' in 'foo bar'; invalid syntax`,
		},
		{
			`[@click=foo()()]x[/]`,
			`error parsing 'foo()()'; malformed node or string on line 1: Call(func=Tuple(elts=[], ctx=Load()), args=[], keywords=[])`,
		},
		{
			`[@click={1:}]x[/]`,
			`error parsing '{1:}' in '{1:}'; expression expected after dictionary key and ':'`,
		},
		{
			`[@click={1:2, 3}]x[/]`,
			`error parsing '{1:2, 3}' in '{1:2, 3}'; ':' expected after dictionary key`,
		},
	}
	for _, test := range cases {
		markupTestCheck(t, test.markup, false, "", "", nil, test.errMsg)
	}
}

func TestMarkupLiteralEvalValues(t *testing.T) {
	cases := []struct {
		source string
		want   any
	}{
		{"1", 1},
		{"-1", -1},
		{"+1", 1},
		{"0", 0},
		{"0x10", 16},
		{"0o10", 8},
		{"0b101", 5},
		{"1_000", 1000},
		{"1.5", 1.5},
		{"1e3", 1000.0},
		{"1E-2", 0.01},
		{".5", 0.5},
		{"5.", 5.0},
		{"1_0.2_5e1_0", 102500000000.0},
		{"2j", complex(0, 2)},
		{"1+2j", complex(1, 2)},
		{"-1-2j", complex(-1, -2)},
		{"1.5-2.5j", complex(1.5, -2.5)},
		{"1e2+3j", complex(100, 3)},
		{"-1+2j", complex(-1, 2)},
		{"1.5+2j", complex(1.5, 2)},
		{"1-2j", complex(1, -2)},
		{"True", true},
		{"False", false},
		{"None", nil},
		{"...", Ellipsis},
		{"'hello'", "hello"},
		{`'a\nb'`, "a\nb"},
		{`'\u00e9'`, "é"},
		{`r'\n'`, `\n`},
		{"b'abc'", Bytes("abc")},
		{`"x"`, "x"},
		{"'''a\nb'''", "a\nb"},
		{"'a' 'b'", "ab"},
		{"()", Tuple{}},
		{"(1,)", Tuple{1}},
		{"(1,2)", Tuple{1, 2}},
		{"1,2", Tuple{1, 2}},
		{"1,", Tuple{1}},
		{"(1,(2,3))", Tuple{1, Tuple{2, 3}}},
		{"[]", []any{}},
		{"[1]", []any{1}},
		{"[1,2]", []any{1, 2}},
		{"[1,[2]]", []any{1, []any{2}}},
		{"{}", map[string]any{}},
		{"{'a':1}", map[string]any{"a": 1}},
		{"{'a':1, 'b':2}", map[string]any{"a": 1, "b": 2}},
		{"{1:'a'}", map[any]any{1: "a"}},
		{"{(1,2): 'x'}", map[any]any{TupleKey("(1, 2)"): "x"}},
		{"{True: 1}", map[any]any{true: 1}},
		{"set()", Set{}},
		{"{1,2}", Set{1, 2}},
		{"{1,2,1}", Set{1, 2}},
		{"{(1,2)}", Set{Tuple{1, 2}}},
		{"{'a'}", Set{"a"}},
	}
	for _, test := range cases {
		got, err := markupLiteralEval(test.source)
		if err != nil {
			t.Errorf("markupLiteralEval(%q): unexpected error: %v", test.source, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("markupLiteralEval(%q) = %#v, want %#v", test.source, got, test.want)
		}
	}
}

func TestMarkupLiteralEvalErrors(t *testing.T) {
	cases := []struct {
		source string
		errMsg string
	}{
		{
			"sdfwer(sfs)",
			`malformed node or string on line 1: Call(func=Name(id='sdfwer', ctx=Load()), args=[Name(id='sfs', ctx=Load())], keywords=[])`,
		},
		{
			"1/0",
			`malformed node or string on line 1: BinOp(left=Constant(value=1, kind=None), op=Div(), right=Constant(value=0, kind=None))`,
		},
		{
			"foo()()",
			`malformed node or string on line 1: Call(func=Call(func=Name(id='foo', ctx=Load(...)), args=[], keywords=[]), args=[], keywords=[])`,
		},
		{
			"f'x'",
			`malformed node or string on line 1: JoinedStr(values=[Constant(value='x', kind=None)])`,
		},
		{
			"[1,2] + [3]",
			`malformed node or string on line 1: BinOp(left=List(elts=[Constant(value=1, kind=None), Constant(value=2, kind=None)], ctx=Load()), op=Add(), right=List(elts=[Constant(value=3, kind=None)], ctx=Load()))`,
		},
		{
			"{1:2}[1]",
			`malformed node or string on line 1: Subscript(value=Dict(keys=[Constant(value=1, kind=None)], values=[Constant(value=2, kind=None)]), slice=Constant(value=1, kind=None), ctx=Load())`,
		},
		{
			"lambda x: x",
			`malformed node or string on line 1: Lambda(args=arguments(posonlyargs=[], args=[arg(arg='x', annotation=None, type_comment=None)], vararg=None, kwonlyargs=[], kw_defaults=[], kwarg=None, defaults=[]), body=Name(id='x', ctx=Load()))`,
		},
		{
			"x if y else z",
			`malformed node or string on line 1: IfExp(test=Name(id='y', ctx=Load()), body=Name(id='x', ctx=Load()), orelse=Name(id='z', ctx=Load()))`,
		},
		{
			"not True",
			`malformed node or string on line 1: UnaryOp(op=Not(), operand=Constant(value=True, kind=None))`,
		},
		{
			"1 < 2",
			`malformed node or string on line 1: Compare(left=Constant(value=1, kind=None), ops=[Lt()], comparators=[Constant(value=2, kind=None)])`,
		},
		{
			"'a'.upper()",
			`malformed node or string on line 1: Call(func=Attribute(value=Constant(value='a', kind=None), attr='upper', ctx=Load()), args=[], keywords=[])`,
		},
		{
			"getattr(...)",
			`malformed node or string on line 1: Call(func=Name(id='getattr', ctx=Load()), args=[Constant(value=Ellipsis, kind=None)], keywords=[])`,
		},
		{
			"True+2j",
			`malformed node or string on line 1: BinOp(left=Constant(value=True, kind=None), op=Add(), right=Constant(value=2j, kind=None))`,
		},
		{
			"False+2j",
			`malformed node or string on line 1: BinOp(left=Constant(value=False, kind=None), op=Add(), right=Constant(value=2j, kind=None))`,
		},
		{
			"+True",
			`malformed node or string on line 1: UnaryOp(op=UAdd(), operand=Constant(value=True, kind=None))`,
		},
		{
			"-True",
			`malformed node or string on line 1: UnaryOp(op=USub(), operand=Constant(value=True, kind=None))`,
		},
		{
			"1+True*2j",
			`malformed node or string on line 1: BinOp(left=Constant(value=1, kind=None), op=Add(), right=BinOp(left=Constant(value=True, kind=None), op=Mult(), right=Constant(value=2j, kind=None)))`,
		},
		{
			"2j + 3",
			`malformed node or string on line 1: BinOp(left=Constant(value=2j, kind=None), op=Add(), right=Constant(value=3, kind=None))`,
		},
		{
			"1j+2",
			`malformed node or string on line 1: BinOp(left=Constant(value=1j, kind=None), op=Add(), right=Constant(value=2, kind=None))`,
		},
		{
			"()()",
			`malformed node or string on line 1: Call(func=Tuple(elts=[], ctx=Load()), args=[], keywords=[])`,
		},
		{
			"f'{1}'",
			`malformed node or string on line 1: JoinedStr(values=[FormattedValue(value=Constant(value=1, kind=None), conversion=-1, format_spec=None)])`,
		},
		{")", `unmatched ')'`},
		{"(1,2", `'(' was never closed`},
		{"[1", `'[' was never closed`},
		{"{1:2", `'{' was never closed`},
		{"1 2", `invalid syntax`},
		{"1, 2 3", `invalid syntax`},
		{"foo(1 2)", `invalid syntax. Perhaps you forgot a comma?`},
		{"x = 1", `invalid syntax`},
		{"01", `leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers`},
		{"0x", `invalid hexadecimal literal`},
		{"0o9", `invalid digit '9' in octal literal`},
		{"0b2", `invalid digit '2' in binary literal`},
		{"1__2", `invalid decimal literal`},
		{"'abc", `unterminated string literal (detected at line 1)`},
		{"'''abc", `unterminated triple-quoted string literal (detected at line 1)`},
		{"{1 2}", `invalid syntax. Perhaps you forgot a comma?`},
		{"{1:}", `expression expected after dictionary key and ':'`},
		{"{1:2, 3}", `':' expected after dictionary key`},
		{"1 +", `invalid syntax`},
		{"1+", `invalid syntax`},
		{"[1,2,] x", `invalid syntax`},
		{"(", `'(' was never closed`},
		{"[1,2]]", `unmatched ']'`},
		{"{1:2}}", `unmatched '}'`},
		{"1..2", `invalid syntax`},
		{"..2", `invalid syntax`},
		{"1e", `invalid decimal literal`},
		{"1e+", `invalid decimal literal`},
		{"0x1g", `invalid hexadecimal literal`},
		{"0o78", `invalid digit '8' in octal literal`},
		{"0b102", `invalid digit '2' in binary literal`},
		{"2jj", `invalid imaginary literal`},
		{"{[1]: 2}", `cannot use 'list' as a dict key (unhashable type: 'list')`},
		{"{{1}: 2}", `cannot use 'set' as a dict key (unhashable type: 'set')`},
		{"{(1,[2]): 2}", `cannot use 'tuple' as a dict key (unhashable type: 'list')`},
		{"{1, [2]}", `cannot use 'list' as a set element (unhashable type: 'list')`},
		{"{1, {2}}", `cannot use 'set' as a set element (unhashable type: 'set')`},
		{"{1, (2, {3})}", `cannot use 'tuple' as a set element (unhashable type: 'set')`},
		{"{[1]}", `cannot use 'list' as a set element (unhashable type: 'list')`},
		{"{{1:2}: 3}", `cannot use 'dict' as a dict key (unhashable type: 'dict')`},
	}
	for _, test := range cases {
		got, err := markupLiteralEval(test.source)
		if err == nil {
			t.Errorf("markupLiteralEval(%q) = %#v, want error %q", test.source, got, test.errMsg)
			continue
		}
		if err.Error() != test.errMsg {
			t.Errorf("markupLiteralEval(%q) error = %q, want %q", test.source, err.Error(), test.errMsg)
		}
	}
}

func TestMarkupTextFromMarkup(t *testing.T) {
	text, err := TextFromMarkup("[bold]hi[/]")
	if err != nil {
		t.Fatal(err)
	}
	want := NewText("hi")
	want.SetSpans([]Span{{0, 2, "bold"}})
	if !text.Equal(want) {
		t.Errorf("TextFromMarkup plain=%q spans=%v", text.Plain(), text.Spans())
	}

	text, err = TextFromMarkup(":smile:", WithTextEmoji(false))
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != ":smile:" {
		t.Errorf("emoji disabled plain = %q", text.Plain())
	}

	text, err = TextFromMarkup(":heart:", WithTextEmojiVariant(EmojiVariantText))
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "\u2764\uFE0E" {
		t.Errorf("emoji variant plain = %q", text.Plain())
	}

	text, err = TextFromMarkup(":smile:")
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "😄" {
		t.Errorf("default emoji plain = %q", text.Plain())
	}

	if _, err := TextFromMarkup("foo[/]"); err == nil {
		t.Error("TextFromMarkup(foo[/]) expected error")
	} else {
		var markupErr *MarkupError
		if !errors.As(err, &markupErr) {
			t.Errorf("TextFromMarkup error type = %T", err)
		}
	}
}

func TestMarkupEscapeLargeAndMixed(t *testing.T) {
	// A larger property-style check: escaping arbitrary text and embedding
	// it in a tag round trips without introducing extra tags.
	inputs := []string{
		strings.Repeat("[bold]", 10),
		strings.Repeat(`\`, 5) + "[red]",
		"héllo [wörld] 世界",
		"[@click=close]x[/]",
		"a[b]c[d]e",
		`a\[b]c\\[d]e`,
	}
	for _, input := range inputs {
		escaped := EscapeMarkup(input)
		got, err := RenderMarkup("[red]"+escaped+"[/red]", "", false, "")
		if err != nil {
			t.Errorf("round trip %q: %v", input, err)
			continue
		}
		want := NewText(input)
		want.SetSpans([]Span{{0, want.Len(), "red"}})
		if !got.Equal(want) {
			t.Errorf("round trip %q: got plain=%q spans=%v, want plain=%q spans=%v",
				input, got.Plain(), markupTestFormatSpans(got.Spans()), want.Plain(), markupTestFormatSpans(want.Spans()))
		}
	}
}
