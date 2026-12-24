package rich

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func markupTestTextToken(position int, text string) core.MarkupToken {
	return core.MarkupToken{Position: position, Text: text}
}

func markupTestTagToken(position int, name string) core.MarkupToken {
	tag := core.NewTag(name)
	return core.MarkupToken{Position: position, Tag: &tag}
}

func markupTestTagParamsToken(position int, name, parameters string) core.MarkupToken {
	tag := core.NewTag(name, parameters)
	return core.MarkupToken{Position: position, Tag: &tag}
}

func markupTestFormatSpans(spans []core.Span) []string {
	formatted := make([]string, len(spans))
	for index, span := range spans {
		formatted[index] = fmt.Sprintf("Span(%d, %d, %#v)", span.Start, span.End, span.Style)
	}
	return formatted
}

func markupTestCheck(t *testing.T, markup string, emoji bool, variant core.EmojiVariant, wantPlain string, wantSpans []core.Span, wantErr string) {
	t.Helper()
	got, err := core.RenderMarkup(markup, "", emoji, variant)
	if wantErr != "" {
		if err == nil {
			t.Fatalf("RenderMarkup(%q): expected error %q, got text %q", markup, wantErr, got.Plain())
		}
		var markupErr *core.MarkupError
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
	wantText := core.NewText(wantPlain)
	wantText.SetSpans(wantSpans)
	if !got.Equal(wantText) {
		t.Errorf("RenderMarkup(%q): spans = %v, want %v", markup, markupTestFormatSpans(got.Spans()), markupTestFormatSpans(wantSpans))
	}
}

func TestMarkupErrorType(t *testing.T) {
	err := &core.MarkupError{Message: "boom"}
	if err.Error() != "boom" {
		t.Errorf("Error() = %q", err.Error())
	}
	var nilErr *core.MarkupError
	if nilErr.Error() != "" {
		t.Errorf("nil Error() = %q", nilErr.Error())
	}
	var wrapped error = err
	var target *core.MarkupError
	if !errors.As(wrapped, &target) || target != err {
		t.Error("errors.As failed for *MarkupError")
	}
}

func TestMarkupTag(t *testing.T) {
	tag := core.NewTag("bold")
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
	link := core.NewTag("link", params)
	if link.Parameters == nil || *link.Parameters != params {
		t.Fatalf("link parameters = %v", link.Parameters)
	}
	if link.String() != "link https://example.org" {
		t.Errorf("link String() = %q", link.String())
	}
	if link.Markup() != "[link=https://example.org]" {
		t.Errorf("link Markup() = %q", link.Markup())
	}

	empty := core.NewTag("bold", "")
	if empty.Parameters == nil || *empty.Parameters != "" {
		t.Fatalf("empty parameters not preserved: %v", empty.Parameters)
	}
	if empty.String() != "bold " {
		t.Errorf("empty String() = %q", empty.String())
	}
	if empty.Markup() != "[bold=]" {
		t.Errorf("empty Markup() = %q", empty.Markup())
	}

	literal := core.Tag{Name: "/bold"}
	if literal.String() != "/bold" || literal.Markup() != "[/bold]" {
		t.Errorf("literal tag = %q / %q", literal.String(), literal.Markup())
	}
	var zero core.Tag
	if zero.String() != "" || zero.Markup() != "[]" {
		t.Errorf("zero tag = %q / %q", zero.String(), zero.Markup())
	}
}

func TestMarkupRETags(t *testing.T) {
	matchAtStart := func(s string) []string {
		indices := core.RETags.FindStringSubmatchIndex(s)
		if len(indices) == 0 || indices[0] != 0 {
			return nil
		}
		return core.RETags.FindStringSubmatch(s)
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
	if got := core.RETags.FindString("x[a]"); got != "[a]" {
		t.Errorf("RETags.FindString(x[a]) = %q", got)
	}

	// Multiple tags are located independently.
	all := core.RETags.FindAllString("[bold]x[red]y[/]", -1)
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
		got := core.REHandler.FindStringSubmatch(test.input)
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
		want   []core.MarkupToken
	}{
		{"", []core.MarkupToken{}},
		{"hello", []core.MarkupToken{markupTestTextToken(0, "hello")}},
		{"[bold]Hello[/bold]", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(11, "Hello"), // position is where the closing tag starts
			markupTestTagToken(11, "/bold"),
		}},
		{"[bold]Hello", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(6, "Hello"),
		}},
		{"hello [bold]world[/]", []core.MarkupToken{
			markupTestTextToken(6, "hello "),
			markupTestTagToken(6, "bold"),
			markupTestTextToken(17, "world"),
			markupTestTagToken(17, "/"),
		}},
		{`\[bold]not bold`, []core.MarkupToken{
			markupTestTextToken(0, "[bold]"),
			markupTestTextToken(7, "not bold"),
		}},
		{`\\[bold]literal backslashes and tag`, []core.MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTagToken(2, "bold"),
			markupTestTextToken(8, "literal backslashes and tag"),
		}},
		{`\\\[bold]`, []core.MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTextToken(2, "[bold]"),
		}},
		{`a\b`, []core.MarkupToken{markupTestTextToken(0, `a\b`)}},
		{"[bold red]x[/bold red]", []core.MarkupToken{
			markupTestTagToken(0, "bold red"),
			markupTestTextToken(11, "x"),
			markupTestTagToken(11, "/bold red"),
		}},
		{"[link=https://example.org]text[/link]", []core.MarkupToken{
			markupTestTagParamsToken(0, "link", "https://example.org"),
			markupTestTextToken(30, "text"),
			markupTestTagToken(30, "/link"),
		}},
		{"[@click='alert(1)']Click[/]", []core.MarkupToken{
			markupTestTagParamsToken(0, "@click", "'alert(1)'"),
			markupTestTextToken(24, "Click"),
			markupTestTagToken(24, "/"),
		}},
		{"[@click]Click[/]", []core.MarkupToken{
			markupTestTagToken(0, "@click"),
			markupTestTextToken(13, "Click"),
			markupTestTagToken(13, "/"),
		}},
		{"[@click=]Click[/]", []core.MarkupToken{
			markupTestTagParamsToken(0, "@click", ""),
			markupTestTextToken(14, "Click"),
			markupTestTagToken(14, "/"),
		}},
		{"x[bold]y", []core.MarkupToken{
			markupTestTextToken(1, "x"),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(7, "y"),
		}},
		// Positions are character (rune) offsets, not byte offsets.
		{"é[bold]x[/bold]", []core.MarkupToken{
			markupTestTextToken(1, "é"),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(8, "x"),
			markupTestTagToken(8, "/bold"),
		}},
		{"[bold][red]x[/red][/bold]", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "red"),
			markupTestTextToken(12, "x"),
			markupTestTagToken(12, "/red"),
			markupTestTagToken(18, "/bold"),
		}},
		{"[bold][/]", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "/"),
		}},
		{"[/]", []core.MarkupToken{markupTestTagToken(0, "/")}},
		{"[/bold]", []core.MarkupToken{markupTestTagToken(0, "/bold")}},
		{"[bold]x[/bold]y", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTextToken(7, "x"),
			markupTestTagToken(7, "/bold"),
			markupTestTextToken(14, "y"),
		}},
		{"[bold red]é[/]", []core.MarkupToken{
			markupTestTagToken(0, "bold red"),
			markupTestTextToken(11, "é"),
			markupTestTagToken(11, "/"),
		}},
		{"[Bold]", []core.MarkupToken{markupTestTextToken(0, "[Bold]")}},
		{"[[bold]]", []core.MarkupToken{
			markupTestTextToken(1, "["),
			markupTestTagToken(1, "bold"),
			markupTestTextToken(7, "]"),
		}},
		{"[bold=red]x[/]", []core.MarkupToken{
			markupTestTagParamsToken(0, "bold", "red"),
			markupTestTextToken(11, "x"),
			markupTestTagToken(11, "/"),
		}},
		{"[bold=]x[/]", []core.MarkupToken{
			markupTestTagParamsToken(0, "bold", ""),
			markupTestTextToken(8, "x"),
			markupTestTagToken(8, "/"),
		}},
		{"[=x]", []core.MarkupToken{markupTestTextToken(0, "[=x]")}},
		{"[bold][bold]x[/bold]y[/bold]", []core.MarkupToken{
			markupTestTagToken(0, "bold"),
			markupTestTagToken(6, "bold"),
			markupTestTextToken(13, "x"),
			markupTestTagToken(13, "/bold"),
			markupTestTextToken(21, "y"),
			markupTestTagToken(21, "/bold"),
		}},
		{"[red]x[/RED]", []core.MarkupToken{
			markupTestTagToken(0, "red"),
			markupTestTextToken(6, "x"),
			markupTestTagToken(6, "/RED"),
		}},
		{`\\\[red]x`, []core.MarkupToken{
			markupTestTextToken(0, `\`),
			markupTestTextToken(2, "[red]"),
			markupTestTextToken(8, "x"),
		}},
		{"a[b", []core.MarkupToken{markupTestTextToken(0, "a[b")}},
		{"[a]", []core.MarkupToken{markupTestTagToken(0, "a")}},
		// Upstream test_parse case.
		{`[foo]hello[/foo][bar]world[/]\[escaped]`, []core.MarkupToken{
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
		got := core.ParseMarkup(test.markup)
		if len(got) == 0 && len(test.want) == 0 {
			// Also ensure an empty result is an empty slice, not nil? Only
			// length matters for equivalence with Python's iterable.
			if reflect.DeepEqual(core.TokenizeMarkup(test.markup), got) == false {
				t.Errorf("TokenizeMarkup(%q) differs from ParseMarkup", test.markup)
			}
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("ParseMarkup(%q) =\n %#v\nwant\n %#v", test.markup, got, test.want)
			continue
		}
		if !reflect.DeepEqual(core.TokenizeMarkup(test.markup), got) {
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
		if got := core.EscapeMarkup(test.input); got != test.want {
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
		markup := "[red]" + core.EscapeMarkup(value) + "[/red]"
		got, err := core.RenderMarkup(markup, "", false, "")
		if err != nil {
			t.Errorf("RenderMarkup(%q): unexpected error: %v", markup, err)
			continue
		}
		want := core.NewText(value)
		want.SetSpans([]core.Span{{Start: 0, End: want.Len(), Style: "red"}})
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
		spans  []core.Span
	}{
		{"[bold]FOO[/bold]", "FOO", []core.Span{{Start: 0, End: 3, Style: "bold"}}},
		{`[[1], [1,2,3,4], ["hello"], [None], [False], [True]] []`, `[[1], [1,2,3,4], ["hello"], [None], [False], [True]] []`, nil},
		{"[link=foo]FOO[/link]", "FOO", []core.Span{{Start: 0, End: 3, Style: "link foo"}}},
		{"[green]X[blue]Y[/blue]Z[/green]", "XYZ", []core.Span{{Start: 0, End: 3, Style: "green"}, {Start: 1, End: 2, Style: "blue"}}},
		{"[green]X[bold]Y[/green]Z[/bold]", "XYZ", []core.Span{{Start: 0, End: 2, Style: "green"}, {Start: 1, End: 3, Style: "bold"}}},
		{"[red][blue]B[/blue]R[/red]", "BR", []core.Span{{Start: 0, End: 2, Style: "red"}, {Start: 0, End: 1, Style: "blue"}}},
		{"[bold]X[/]Y", "XY", []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{"[green]X[bold]Y[/]Z[/]", "XYZ", []core.Span{{Start: 0, End: 3, Style: "green"}, {Start: 1, End: 2, Style: "bold"}}},
		{"[dim white][url=[/]", "[url=", []core.Span{{Start: 0, End: 5, Style: "dim white"}}},
		{`\\[bold]FOO`, `\FOO`, []core.Span{{Start: 1, End: 4, Style: "bold"}}},
		{`\[bold]FOO`, "[bold]FOO", nil},
		{`\\[bold]some text[/]`, `\some text`, []core.Span{{Start: 1, End: 10, Style: "bold"}}},
		{`\\\[bold]some text\[/]`, `\[bold]some text[/]`, nil},
		{`\\`, `\\`, nil},
		{`\\\\`, `\\\\`, nil},
		{"[bold]unclosed", "unclosed", []core.Span{{Start: 0, End: 8, Style: "bold"}}},
		{"[red]a[bold]b[/red]c[/bold]", "abc", []core.Span{{Start: 0, End: 2, Style: "red"}, {Start: 1, End: 3, Style: "bold"}}},
		{"[red]é[/red]", "é", []core.Span{{Start: 0, End: 1, Style: "red"}}},
		{"é[red]x[/red]", "éx", []core.Span{{Start: 1, End: 2, Style: "red"}}},
		{"[#ff0000]x[/#ff0000]", "x", []core.Span{{Start: 0, End: 1, Style: "#ff0000"}}},
		{"[bold red on blue]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "bold red on blue"}}},
		{":smile: [bold]x[/]", ":smile: x", []core.Span{{Start: 8, End: 9, Style: "bold"}}},
		{"[bold]:smile:[/]", ":smile:", []core.Span{{Start: 0, End: 7, Style: "bold"}}},
		{`[a\b]x[/a\b]`, "x", []core.Span{{Start: 0, End: 1, Style: `a\b`}}},
		{"[a=b=c]x[/a=b=c]", "x", []core.Span{{Start: 0, End: 1, Style: "a b=c"}}},
		{"[ / ]", "[ / ]", nil},
		{"[bold][/bold]", "", []core.Span{{Start: 0, End: 0, Style: "bold"}}},
		{"[red][/]", "", []core.Span{{Start: 0, End: 0, Style: "red"}}},
		{"[red]x[/red][blue]y[/blue]", "xy", []core.Span{{Start: 0, End: 1, Style: "red"}, {Start: 1, End: 2, Style: "blue"}}},
		{"[a]x[/a][b]y[/b]", "xy", []core.Span{{Start: 0, End: 1, Style: "a"}, {Start: 1, End: 2, Style: "bold"}}},
		{"[b]x[/b]", "x", []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{"[red][red]x[/red]y[/red]", "xy", []core.Span{{Start: 0, End: 2, Style: "red"}, {Start: 0, End: 1, Style: "red"}}},
		{"[red][bold]x", "x", []core.Span{{Start: 0, End: 1, Style: "red"}, {Start: 0, End: 1, Style: "bold"}}},
		{"[red]x[/ red ]", "x", []core.Span{{Start: 0, End: 1, Style: "red"}}},
		{"[red]x[/RED]", "x", []core.Span{{Start: 0, End: 1, Style: "red"}}},
		{"[bold=1]x[/bold=1]", "x", []core.Span{{Start: 0, End: 1, Style: "bold 1"}}},
		{"[bold=1]x[/bold]", "x", []core.Span{{Start: 0, End: 1, Style: "bold 1"}}},
		{"[bold]x[/bold=1]", "x", []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{"[bold=]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "bold "}}},
		{"[color(1)]x[/color(1)]", "x", []core.Span{{Start: 0, End: 1, Style: "color(1)"}}},
		{"[not bold]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "not bold"}}},
		{"[#ff0000 on #00ff00]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "#ff0000 on #00ff00"}}},
		{"[bold underline]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "bold underline"}}},
		{"[red]x[bold]y[/]", "xy", []core.Span{{Start: 0, End: 2, Style: "red"}, {Start: 1, End: 2, Style: "bold"}}},
		{"[]", "[]", nil},
		{"[bold]", "", []core.Span{{Start: 0, End: 0, Style: "bold"}}},
		{"[bold][/bold]x", "x", []core.Span{{Start: 0, End: 0, Style: "bold"}}},
		{"x[bold][/bold]y", "xy", []core.Span{{Start: 1, End: 1, Style: "bold"}}},
		{"[red]x[/]", "x", []core.Span{{Start: 0, End: 1, Style: "red"}}},
		// Ordering when several spans start at the same offset.
		{"[a][b][c]x[/c][/b][/a]", "x", []core.Span{{Start: 0, End: 1, Style: "a"}, {Start: 0, End: 1, Style: "bold"}, {Start: 0, End: 1, Style: "conceal"}}},
		{"[a]x[b]y[c]z[/c][/b][/a]", "xyz", []core.Span{{Start: 0, End: 3, Style: "a"}, {Start: 1, End: 3, Style: "bold"}, {Start: 2, End: 3, Style: "conceal"}}},
		{"[a][/][b][/]", "", []core.Span{{Start: 0, End: 0, Style: "bold"}, {Start: 0, End: 0, Style: "a"}}},
	}
	for _, test := range cases {
		markupTestCheck(t, test.markup, false, "", test.plain, test.spans, "")
	}
}

func TestMarkupRenderBaseStyle(t *testing.T) {
	text, err := core.RenderMarkup("[bold]x[/]", "red", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := core.TextStyleString(text.Style()); got != "red" {
		t.Errorf("base style = %q, want red", got)
	}
	if want := ([]core.Span{{Start: 0, End: 1, Style: "bold"}}); !reflect.DeepEqual(text.Spans(), want) {
		t.Errorf("spans = %v", text.Spans())
	}

	style := stylepkg.NewStyle(stylepkg.WithBold(true))
	text, err = core.RenderMarkup("plain", style, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if !core.TextStyleEqual(text.Style(), style) {
		t.Errorf("base style = %#v, want %#v", text.Style(), style)
	}

	text, err = core.RenderMarkup("plain", nil, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if core.TextStyleString(text.Style()) != "" {
		t.Errorf("nil base style = %q, want empty", core.TextStyleString(text.Style()))
	}

	// Fast path (no "[" in markup) and slow path both keep the base style.
	for _, markup := range []string{"plain", "[bold]plain[/]"} {
		text, err = core.RenderMarkup(markup, "blue on white", false, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := core.TextStyleString(text.Style()); got != "blue on white" {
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
		variant core.EmojiVariant
		plain   string
		spans   []core.Span
	}{
		{":smile:", false, "", ":smile:", nil},
		{":smile:", false, core.EmojiVariantText, ":smile:", nil},
		{":smile:", false, core.EmojiVariantEmoji, ":smile:", nil},
		{":smile:", true, "", "😄", nil},
		{":smile:", true, core.EmojiVariantText, "\U0001F604\uFE0E", nil},
		{":smile:", true, core.EmojiVariantEmoji, "\U0001F604\uFE0F", nil},
		{":smile-emoji:", true, "", "\U0001F604\uFE0F", nil},
		{":smile-emoji:", true, core.EmojiVariantText, "\U0001F604\uFE0F", nil},
		{":smile-text:", true, "", "\U0001F604\uFE0E", nil},
		{":smile-text:", true, core.EmojiVariantEmoji, "\U0001F604\uFE0E", nil},
		{":heart:", true, "", "\u2764", nil},
		{":heart:", true, core.EmojiVariantText, "\u2764\uFE0E", nil},
		{":heart:", true, core.EmojiVariantEmoji, "\u2764\uFE0F", nil},
		{":warning:\n:+1:", true, "", "\u26A0\n\U0001F44D", nil},
		{":warning:", true, core.EmojiVariantText, "\u26A0\uFE0E", nil},
		{":warning:", true, core.EmojiVariantEmoji, "\u26A0\uFE0F", nil},
		{":+1:", true, core.EmojiVariantText, "\U0001F44D\uFE0E", nil},
		{":+1:", true, core.EmojiVariantEmoji, "\U0001F44D\uFE0F", nil},
		{":notanemoji:", true, "", ":notanemoji:", nil},
		{"hello", true, core.EmojiVariantEmoji, "hello", nil},
		// When markup contains "[" the slow path does not apply the variant.
		{":smile: [bold]x[/]", false, "", ":smile: x", []core.Span{{Start: 8, End: 9, Style: "bold"}}},
		{":smile: [bold]x[/]", true, "", "😄 x", []core.Span{{Start: 2, End: 3, Style: "bold"}}},
		{":smile: [bold]x[/]", true, core.EmojiVariantText, "😄 x", []core.Span{{Start: 2, End: 3, Style: "bold"}}},
		{":smile: [bold]x[/]", true, core.EmojiVariantEmoji, "😄 x", []core.Span{{Start: 2, End: 3, Style: "bold"}}},
		{"[bold]:smile:[/]", false, "", ":smile:", []core.Span{{Start: 0, End: 7, Style: "bold"}}},
		{"[bold]:smile:[/]", true, "", "😄", []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{"[bold]:smile:[/]", true, core.EmojiVariantEmoji, "😄", []core.Span{{Start: 0, End: 1, Style: "bold"}}},
		{"[bold] :smile:[/]", true, core.EmojiVariantText, " 😄", []core.Span{{Start: 0, End: 2, Style: "bold"}}},
		{":smile-text: [red]x[/]", true, core.EmojiVariantEmoji, "\U0001F604\uFE0E x", []core.Span{{Start: 3, End: 4, Style: "red"}}},
		{`\[bold] :smile:`, true, core.EmojiVariantText, "[bold] 😄", nil},
		{`\[bold] :smile:`, false, "", "[bold] :smile:", nil},
		{":smile:[bold]x[/]", true, "", "😄x", []core.Span{{Start: 1, End: 2, Style: "bold"}}},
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
		{"[@click]x[/]", "@click", core.Tuple{}},
		{"[@click]x[/@click]", "@click", core.Tuple{}},
		{"[@click=]x[/]", "@click", core.Tuple{}},
		{"[@click=]x[/@click]", "@click", core.Tuple{}},
		{"[@click=close]x[/]", "@click", core.Tuple{"close", core.Tuple{}}},
		{"[@click=close()]x[/]", "@click", core.Tuple{"close", core.Tuple{}}},
		{"[@click=close('dialog')]x[/]", "@click", core.Tuple{"close", core.Tuple{"dialog"}}},
		{"[@click=close('dialog', 3)]x[/]", "@click", core.Tuple{"close", core.Tuple{"dialog", 3}}},
		{"[@click=(1, 2, 3)]x[/]", "@click", core.Tuple{1, 2, 3}},
		{"[@click=dot.name()]x[/]", "@click", core.Tuple{"dot.name", core.Tuple{}}},
		{"[@click=alert(1)]x[/]", "@click", core.Tuple{"alert", core.Tuple{1}}},
		{"[@click=alert(1,2)]x[/]", "@click", core.Tuple{"alert", core.Tuple{1, 2}}},
		{"[@click=alert]x[/]", "@click", core.Tuple{"alert", core.Tuple{}}},
		{"[@click=1.5]x[/]", "@click", core.Tuple{"1.5", core.Tuple{}}},
		{"[@click=1]x[/]", "@click", core.Tuple{"1", core.Tuple{}}},
		{"[@click=1,2]x[/]", "@click", core.Tuple{1, 2}},
		{"[@click=True]x[/]", "@click", core.Tuple{"True", core.Tuple{}}},
		{"[@click=(True)]x[/]", "@click", true},
		{"[@click=(None)]x[/]", "@click", nil},
		{"[@click='hello']x[/]", "@click", "hello"},
		{"[@click={'a': (1, 2), 'b': 3}]x[/]", "@click", map[string]any{"a": core.Tuple{1, 2}, "b": 3}},
		{"[@click={(1, 2)}]x[/]", "@click", core.Set{core.Tuple{1, 2}}},
		{"[@click=(1+2j)]x[/]", "@click", complex(1, 2)},
		{"[@click=1+2j]x[/]", "@click", complex(1, 2)},
		{"[@click=b'abc']x[/]", "@click", core.Bytes("abc")},
		{"[@click=(...)]x[/]", "@click", core.Ellipsis},
		{"[@click=(1,)]x[/]", "@click", core.Tuple{1}},
		{"[@click=()]x[/]", "@click", core.Tuple{}},
		{"[@click=0x10]x[/]", "@click", core.Tuple{"0x10", core.Tuple{}}},
		{"[@click=(0x10)]x[/]", "@click", 16},
		{"[@click=-1]x[/]", "@click", -1},
		{"[@click=(-1, +2)]x[/]", "@click", core.Tuple{-1, 2}},
		{"[@click=(1.5, -2.5e3)]x[/]", "@click", core.Tuple{1.5, -2500.0}},
		{"[@click=foo(1,2,3)]x[/]", "@click", core.Tuple{"foo", core.Tuple{1, 2, 3}}},
		{"[@click=foo(1,)]x[/]", "@click", core.Tuple{"foo", core.Tuple{1}}},
		{"[@click={}]x[/]", "@click", map[string]any{}},
		{"[@click=set()]x[/]", "@click", core.Tuple{"set", core.Tuple{}}},
		{"[@click=foo('a\\'b')]x[/]", "@click", core.Tuple{"foo", core.Tuple{"a'b"}}},
		{"[@click={1: 22}]x[/]", "@click", map[any]any{1: 22}},
		{"[@click={(1, 2): 'x'}]x[/]", "@click", map[any]any{core.TupleKey("(1, 2)"): "x"}},
		{"[@click={True: 1}]x[/]", "@click", map[any]any{true: 1}},
		{"[@foo=bar]x[/]", "@foo", core.Tuple{"bar", core.Tuple{}}},
		{"[@click][/]", "@click", core.Tuple{}},
	}
	for _, test := range cases {
		got, err := core.RenderMarkup(test.markup, "", false, "")
		if err != nil {
			t.Errorf("RenderMarkup(%q): unexpected error: %v", test.markup, err)
			continue
		}
		if len(got.Spans()) != 1 {
			t.Errorf("RenderMarkup(%q): got %d spans (%v), want 1", test.markup, len(got.Spans()), got.Spans())
			continue
		}
		span := got.Spans()[0]
		style, ok := span.Style.(stylepkg.Style)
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
	text, err := core.RenderMarkup("foo[@click=close]bar[/]baz", "", false, "")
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
	text, err = core.RenderMarkup("[@click=close('dialog', 3)]x[/][@click=other]y[/]", "", false, "")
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
	text, err = core.RenderMarkup("[@a]x[@b]y[/]z[/]", "", false, "")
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
	firstStyle := first.Style.(stylepkg.Style)
	secondStyle := second.Style.(stylepkg.Style)
	if !reflect.DeepEqual(firstStyle.Meta, map[string]any{"@a": core.Tuple{}}) {
		t.Errorf("first meta = %#v", firstStyle.Meta)
	}
	if !reflect.DeepEqual(secondStyle.Meta, map[string]any{"@b": core.Tuple{}}) {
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
		{"...", core.Ellipsis},
		{"'hello'", "hello"},
		{`'a\nb'`, "a\nb"},
		{`'\u00e9'`, "é"},
		{`r'\n'`, `\n`},
		{"b'abc'", core.Bytes("abc")},
		{`"x"`, "x"},
		{"'''a\nb'''", "a\nb"},
		{"'a' 'b'", "ab"},
		{"()", core.Tuple{}},
		{"(1,)", core.Tuple{1}},
		{"(1,2)", core.Tuple{1, 2}},
		{"1,2", core.Tuple{1, 2}},
		{"1,", core.Tuple{1}},
		{"(1,(2,3))", core.Tuple{1, core.Tuple{2, 3}}},
		{"[]", []any{}},
		{"[1]", []any{1}},
		{"[1,2]", []any{1, 2}},
		{"[1,[2]]", []any{1, []any{2}}},
		{"{}", map[string]any{}},
		{"{'a':1}", map[string]any{"a": 1}},
		{"{'a':1, 'b':2}", map[string]any{"a": 1, "b": 2}},
		{"{1:'a'}", map[any]any{1: "a"}},
		{"{(1,2): 'x'}", map[any]any{core.TupleKey("(1, 2)"): "x"}},
		{"{True: 1}", map[any]any{true: 1}},
		{"set()", core.Set{}},
		{"{1,2}", core.Set{1, 2}},
		{"{1,2,1}", core.Set{1, 2}},
		{"{(1,2)}", core.Set{core.Tuple{1, 2}}},
		{"{'a'}", core.Set{"a"}},
	}
	for _, test := range cases {
		got, err := core.MarkupLiteralEval(test.source)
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
		got, err := core.MarkupLiteralEval(test.source)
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
	text, err := core.TextFromMarkup("[bold]hi[/]")
	if err != nil {
		t.Fatal(err)
	}
	want := core.NewText("hi")
	want.SetSpans([]core.Span{{Start: 0, End: 2, Style: "bold"}})
	if !text.Equal(want) {
		t.Errorf("TextFromMarkup plain=%q spans=%v", text.Plain(), text.Spans())
	}

	text, err = core.TextFromMarkup(":smile:", core.WithTextEmoji(false))
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != ":smile:" {
		t.Errorf("emoji disabled plain = %q", text.Plain())
	}

	text, err = core.TextFromMarkup(":heart:", core.WithTextEmojiVariant(core.EmojiVariantText))
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "\u2764\uFE0E" {
		t.Errorf("emoji variant plain = %q", text.Plain())
	}

	text, err = core.TextFromMarkup(":smile:")
	if err != nil {
		t.Fatal(err)
	}
	if text.Plain() != "😄" {
		t.Errorf("default emoji plain = %q", text.Plain())
	}

	if _, err := core.TextFromMarkup("foo[/]"); err == nil {
		t.Error("TextFromMarkup(foo[/]) expected error")
	} else {
		var markupErr *core.MarkupError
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
		escaped := core.EscapeMarkup(input)
		got, err := core.RenderMarkup("[red]"+escaped+"[/red]", "", false, "")
		if err != nil {
			t.Errorf("round trip %q: %v", input, err)
			continue
		}
		want := core.NewText(input)
		want.SetSpans([]core.Span{{Start: 0, End: want.Len(), Style: "red"}})
		if !got.Equal(want) {
			t.Errorf("round trip %q: got plain=%q spans=%v, want plain=%q spans=%v",
				input, got.Plain(), markupTestFormatSpans(got.Spans()), want.Plain(), markupTestFormatSpans(want.Spans()))
		}
	}
}
