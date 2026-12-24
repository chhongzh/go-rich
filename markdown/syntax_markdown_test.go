package markdown

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/panel"
	stylepkg "github.com/chhongzh/go-rich/style"
	syntaxpkg "github.com/chhongzh/go-rich/syntax"
)

// syntaxTestRender mirrors ref/rich/tests/render.py: a 100 column, truecolor,
// non-legacy-windows console that prints the renderable.
func syntaxTestRender(t *testing.T, renderable geometry.RenderableType) string {
	t.Helper()
	var buffer bytes.Buffer
	console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(100), consolepkg.WithForceTerminal(true), consolepkg.WithLegacyWindows(false))
	console.Print(renderable)
	return buffer.String()
}

var testLinkIDRe = regexp.MustCompile(`id=[\d.\-]*?;.*?\x1b`)

// markdownTestRender mirrors the render helper in ref/rich/tests/test_markdown.py.
func markdownTestRender(t *testing.T, renderable geometry.RenderableType) string {
	t.Helper()
	output := syntaxTestRender(t, renderable)
	return testLinkIDRe.ReplaceAllString(output, "id=0;foo\x1b")
}

// markdownTestRenderPlain renders with colors disabled and returns the plain
// text output.
func markdownTestRenderPlain(t *testing.T, renderable geometry.RenderableType) string {
	t.Helper()
	var buffer bytes.Buffer
	console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(100), consolepkg.WithColorSystem("none"), consolepkg.WithForceTerminal(true))
	console.Print(renderable)
	return buffer.String()
}

const syntaxTestCode = `def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:
    """Iterate and generate a tuple with a flag for first and last value."""
    iter_values = iter(values)
    try:
        previous_value = next(iter_values)
    except StopIteration:
        return
    first = True
    for value in iter_values:
        yield first, False, previous_value
        first = False
        previous_value = value
    yield first, True, previous_value`

const markdownTestDocument = `Heading
=======

Sub-heading
-----------

### Heading

#### H4 Heading

##### H5 Heading

###### H6 Heading


Paragraphs are separated
by a blank line.

Two spaces at the end of a line
produces a line break.

Text attributes _italic_,
**bold**, ` + "`monospace`" + `.

Horizontal rule:

---

Bullet list:

  * apples
  * oranges
  * pears

Numbered list:

  1. lather
  2. rinse
  3. repeat

An [example](http://example.com).

> Markdown uses email-style > characters for blockquoting.
>
> Lorem ipsum

![progress](https://github.com/textualize/rich/raw/master/imgs/progress.gif)


` + "```" + `
a=1
` + "```" + `

` + "```python" + `
import this
` + "```" + `

` + "```somelang" + `
foobar
` + "```" + `

    import this


1. List item

       Code block
`

func syntaxTestIntPtr(value int) *int { return &value }

func syntaxTestStrPtr(value string) *string { return &value }

func syntaxTestPanic(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

// syntaxTestDiff returns a compact description of the first byte difference
// between two strings.
func syntaxTestDiff(got, want string) string {
	limit := len(got)
	if len(want) < limit {
		limit = len(want)
	}
	for index := 0; index < limit; index++ {
		if got[index] != want[index] {
			start := index - 40
			if start < 0 {
				start = 0
			}
			gotEnd := index + 80
			if gotEnd > len(got) {
				gotEnd = len(got)
			}
			wantEnd := index + 80
			if wantEnd > len(want) {
				wantEnd = len(want)
			}
			return fmt.Sprintf("first diff at byte %d\ngot:  %q\nwant: %q", index, got[start:gotEnd], want[start:wantEnd])
		}
	}
	return fmt.Sprintf("length differs: got %d, want %d", len(got), len(want))
}

// syntaxTestStyleText normalises a StyleType to the style string form.
func syntaxTestStyleText(style geometry.StyleType) string {
	switch value := style.(type) {
	case nil:
		return "none"
	case stylepkg.Style:
		return value.String()
	case *stylepkg.Style:
		if value == nil {
			return "none"
		}
		return value.String()
	case string:
		return stylepkg.MustParseStyle(value).String()
	default:
		return fmt.Sprint(value)
	}
}

type syntaxTestLineRange struct {
	start *int
	end   *int
}

type syntaxTestRange struct {
	start  [2]int
	end    [2]int
	style  string
	before bool
}

type syntaxRenderCase struct {
	name            string
	code            string
	lexer           string
	theme           string
	dedent          bool
	lineNumbers     bool
	startLine       *int
	lineRange       *syntaxTestLineRange
	highlightLines  []int
	codeWidth       *int
	tabSize         *int
	wordWrap        bool
	backgroundColor *string
	indentGuides    bool
	padding         any
	width           int
	colorSystem     string
	noWrap          bool
	legacyWindows   bool
	panelFit        bool
	stylize         []syntaxTestRange
	want            string
}

func (tc syntaxRenderCase) options() []syntaxpkg.SyntaxOption {
	options := make([]syntaxpkg.SyntaxOption, 0, 12)
	if tc.theme != "" {
		options = append(options, syntaxpkg.WithSyntaxTheme(tc.theme))
	}
	if tc.dedent {
		options = append(options, syntaxpkg.WithSyntaxDedent(true))
	}
	if tc.lineNumbers {
		options = append(options, syntaxpkg.WithSyntaxLineNumbers(true))
	}
	if tc.startLine != nil {
		options = append(options, syntaxpkg.WithSyntaxStartLine(*tc.startLine))
	}
	if tc.lineRange != nil {
		options = append(options, syntaxpkg.WithSyntaxLineRangePtrs(tc.lineRange.start, tc.lineRange.end))
	}
	if len(tc.highlightLines) > 0 {
		options = append(options, syntaxpkg.WithSyntaxHighlightLines(tc.highlightLines...))
	}
	if tc.codeWidth != nil {
		options = append(options, syntaxpkg.WithSyntaxCodeWidth(*tc.codeWidth))
	}
	if tc.tabSize != nil {
		options = append(options, syntaxpkg.WithSyntaxTabSize(*tc.tabSize))
	}
	if tc.wordWrap {
		options = append(options, syntaxpkg.WithSyntaxWordWrap(true))
	}
	if tc.backgroundColor != nil {
		options = append(options, syntaxpkg.WithSyntaxBackgroundColor(*tc.backgroundColor))
	}
	if tc.indentGuides {
		options = append(options, syntaxpkg.WithSyntaxIndentGuides(true))
	}
	if tc.padding != nil {
		options = append(options, syntaxpkg.WithSyntaxPadding(tc.padding))
	}
	return options
}

func syntaxTestRenderCase(t *testing.T, tc syntaxRenderCase) string {
	t.Helper()
	syntax := syntaxpkg.NewSyntax(tc.code, tc.lexer, tc.options()...)
	for _, run := range tc.stylize {
		style := stylepkg.MustParseStyle(run.style)
		styleBefore := run.before
		syntax.StylizeRange(style, syntaxpkg.SyntaxPosition{Line: run.start[0], Column: run.start[1]}, syntaxpkg.SyntaxPosition{Line: run.end[0], Column: run.end[1]}, styleBefore)
	}
	var renderable geometry.RenderableType = syntax
	if tc.panelFit {
		renderable = panel.NewPanelFit(syntax, panel.WithPanelPadding(0))
	}
	width := tc.width
	if width == 0 {
		width = 100
	}
	colorSystem := tc.colorSystem
	if colorSystem == "" {
		colorSystem = "truecolor"
	}
	var buffer bytes.Buffer
	console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(width), consolepkg.WithColorSystem(colorSystem), consolepkg.WithForceTerminal(true), consolepkg.WithLegacyWindows(tc.legacyWindows))
	if tc.noWrap {
		console.PrintWith([]any{renderable}, core.WithPrintNoWrap(true))
	} else {
		console.Print(renderable)
	}
	return buffer.String()
}

func syntaxTestFindRenderCase(t *testing.T, name string) syntaxRenderCase {
	t.Helper()
	for _, tc := range syntaxRenderCases {
		if tc.name == name {
			return tc
		}
	}
	t.Fatalf("syntax render case %q not found", name)
	return syntaxRenderCase{}
}

type syntaxTestSpan struct {
	start int
	end   int
	style string
}

type syntaxHighlightCase struct {
	name            string
	theme           string
	backgroundColor string
	lineRange       *syntaxTestLineRange
	stylize         []syntaxTestRange
	wantPlain       string
	wantStyle       string
	wantSpans       []syntaxTestSpan
}

type syntaxTestToken struct {
	Type syntaxpkg.TokenType
	Text string
}

type syntaxLexerCase struct {
	name  string
	lexer string
	code  string
	want  string
}

type syntaxLexerOptionCase struct {
	name     string
	lexer    string
	code     string
	stripNL  bool
	ensureNL bool
	tabSize  int
	want     string
}

func syntaxTestDecodeTokens(encoded string) []syntaxTestToken {
	if encoded == "" {
		return nil
	}
	parts := strings.Split(encoded, "\x00")
	tokens := make([]syntaxTestToken, 0, len(parts)/2)
	for index := 0; index+1 < len(parts); index += 2 {
		tokens = append(tokens, syntaxTestToken{Type: syntaxpkg.TokenType(parts[index]), Text: parts[index+1]})
	}
	return tokens
}

func syntaxTestCompareTokens(t *testing.T, name string, got []syntaxpkg.SyntaxToken, wantEncoded string) {
	t.Helper()
	want := syntaxTestDecodeTokens(wantEncoded)
	if len(got) != len(want) {
		t.Errorf("%s: got %d tokens, want %d", name, len(got), len(want))
	}
	limit := len(got)
	if len(want) < limit {
		limit = len(want)
	}
	for index := 0; index < limit; index++ {
		if got[index].Type.String() != string(want[index].Type) || got[index].Text != want[index].Text {
			t.Errorf("%s: token %d got (%s, %q), want (%s, %q)",
				name, index, got[index].Type, got[index].Text, want[index].Type, want[index].Text)
			return
		}
	}
}

type markdownRenderCase struct {
	name            string
	markup          string
	codeTheme       string
	justify         string
	style           string
	noHyperlinks    bool
	inlineCodeLexer string
	inlineCodeTheme string
	want            string
}

type markdownParserCase struct {
	name   string
	markup string
	want   string
}

func markdownTestQuote(value string) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, r := range value {
		switch r {
		case '\\':
			builder.WriteString(`\\`)
		case '"':
			builder.WriteString(`\"`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&builder, "\\x%02x", r)
			} else {
				builder.WriteRune(r)
			}
		}
	}
	builder.WriteByte('"')
	return builder.String()
}

func markdownTestFormatAttr(value any) string {
	switch v := value.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(v)
	case string:
		return markdownTestQuote(v)
	case nil:
		return markdownTestQuote("None")
	default:
		return markdownTestQuote(fmt.Sprint(v))
	}
}

func markdownTestDumpToken(builder *strings.Builder, token *MarkdownToken, depth int) {
	keys := make([]string, 0, len(token.Attrs))
	for key := range token.Attrs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	attrParts := make([]string, 0, len(keys))
	for _, key := range keys {
		attrParts = append(attrParts, key+"="+markdownTestFormatAttr(token.Attrs[key]))
	}
	mapText := "none"
	if token.Map != nil {
		if len(token.Map) >= 2 {
			mapText = fmt.Sprintf("%d-%d", token.Map[0], token.Map[1])
		} else if len(token.Map) == 1 {
			mapText = fmt.Sprintf("%d", token.Map[0])
		} else {
			mapText = ""
		}
	}
	hidden := "false"
	if token.Hidden {
		hidden = "true"
	}
	builder.WriteString(strings.Repeat("  ", depth))
	fmt.Fprintf(builder, "%s|tag=%s|nest=%d|attrs=%s|map=%s|level=%d|hidden=%s|markup=%s|info=%s|content=%s\n",
		token.Type, token.Tag, token.Nesting, strings.Join(attrParts, ";"), mapText, token.Level, hidden,
		markdownTestQuote(token.Markup), markdownTestQuote(token.Info), markdownTestQuote(token.Content))
	for _, child := range token.Children {
		markdownTestDumpToken(builder, child, depth+1)
	}
}

func markdownTestDumpTokens(tokens []*MarkdownToken) string {
	var builder strings.Builder
	for _, token := range tokens {
		markdownTestDumpToken(&builder, token, 0)
	}
	return builder.String()
}

func markdownTestEncodeUTF16(text string, bigEndian bool) []byte {
	var out []byte
	writeUnit := func(unit uint16) {
		if bigEndian {
			out = append(out, byte(unit>>8), byte(unit))
		} else {
			out = append(out, byte(unit), byte(unit>>8))
		}
	}
	for _, r := range text {
		if r > 0xFFFF {
			r -= 0x10000
			writeUnit(uint16(0xD800 + (r >> 10)))
			writeUnit(uint16(0xDC00 + (r & 0x3FF)))
			continue
		}
		writeUnit(uint16(r))
	}
	return out
}

var syntaxRenderCases = []syntaxRenderCase{
	{
		name: "blank_lines",
		code: "\n" +
			"\n" +
			"import this\n" +
			"\n",
		lexer:       "python",
		theme:       "ascii_light",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m1 \x1b[0m\x1b[48;2;248;248;248m                              \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m2 \x1b[0m\x1b[48;2;248;248;248m                              \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m3 \x1b[0m\x1b[1;38;2;0;128;0;48;2;248;248;248mimport\x1b[0m\x1b[38;2;187;18" +
			"7;187;48;2;248;248;248m \x1b[0m\x1b[1;38;2;0;0;255;48;2;248;248;248mthis\x1b[0m\x1b[48;2;248;248;248m                   \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m4 \x1b[0m\x1b[48;2;248;248;248m                              \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m5 \x1b[0m\x1b[48;2;248;248;248m                              \x1b[0m\n",
	},
	{
		name: "panel_line_range",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:       "python",
		theme:       "monokai",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(10)},
		codeWidth:   syntaxTestIntPtr(60),
		wordWrap:    true,
		panelFit:    true,
		want: "╭─────────────────────────────────────────────────────────────────╮\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;1" +
			"16;48;2;39;40;34m\"\"\"Iterate and generate a tuple with a flag for first \x1b[0m\x1b[48;2;39;40;34m  \x1b[0m│\n" +
			"│\x1b[48;2;39;40;34m     \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34mand last value.\"\"\"\x1b[0m\x1b[48;2;39;40;34m                                          \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;2" +
			"42;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m" +
			" \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34miter\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalues\x1b[0m\x1b[38;2;248;248" +
			";242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                              \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mtry\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                    \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 5 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;2" +
			"48;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39" +
			";40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mnext\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[" +
			"38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 6 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mexcept\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mStopIteration\x1b[0m\x1b[38;2;248;248;242;48;2;39" +
			";40;34m:\x1b[0m\x1b[48;2;39;40;34m                                   \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 7 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;2" +
			"17;239;48;2;39;40;34mreturn\x1b[0m\x1b[48;2;39;40;34m                                              \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 8 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;2" +
			"42;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b" +
			"[38;2;102;217;239;48;2;39;40;34mTrue\x1b[0m\x1b[48;2;39;40;34m                                            \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 9 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mfor\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[" +
			"0m\x1b[38;2;255;70;137;48;2;39;40;34min\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248" +
			";242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                               \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m10 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;2" +
			"17;239;48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;" +
			"34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mFalse\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248" +
			";242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m│\n" +
			"╰─────────────────────────────────────────────────────────────────╯\n",
	},
	{
		name: "panel_indent_guides",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:        "python",
		theme:        "monokai",
		lineNumbers:  true,
		lineRange:    &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(10)},
		codeWidth:    syntaxTestIntPtr(60),
		wordWrap:     true,
		indentGuides: true,
		panelFit:     true,
		want: "╭─────────────────────────────────────────────────────────────────╮\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 2 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;230;2" +
			"19;116;48;2;39;40;34m\"\"\"Iterate and generate a tuple with a flag for first \x1b[0m\x1b[48;2;39;40;34m  \x1b[0m│\n" +
			"│\x1b[48;2;39;40;34m     \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34mand last value.\"\"\"\x1b[0m\x1b[48;2;39;40;34m                                          \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 3 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;248;2" +
			"48;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40" +
			";34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34miter\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalues\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                              \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 4 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;102;2" +
			"17;239;48;2;39;40;34mtry\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                    \x1b[0m│" +
			"\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 5 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   │   \x1b[0m\x1b[38;2" +
			";248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;4" +
			"8;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mnext\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values" +
			"\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 6 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;102;2" +
			"17;239;48;2;39;40;34mexcept\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mStopIteration\x1b[0m\x1b[38;2;248;248;242;48;" +
			"2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                   \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 7 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   │   \x1b[0m\x1b[38;2" +
			";102;217;239;48;2;39;40;34mreturn\x1b[0m\x1b[48;2;39;40;34m                                              \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 8 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;248;2" +
			"48;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b" +
			"[0m\x1b[38;2;102;217;239;48;2;39;40;34mTrue\x1b[0m\x1b[48;2;39;40;34m                                            \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 9 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   \x1b[0m\x1b[38;2;102;2" +
			"17;239;48;2;39;40;34mfor\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34" +
			"m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34min\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                               \x1b[0m│\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m10 \x1b[0m\x1b[2;38;2;149;144;119;48;2;39;40;34m│   │   \x1b[0m\x1b[38;2" +
			";102;217;239;48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;" +
			"39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mFalse\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;2" +
			"48;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m│\n" +
			"╰─────────────────────────────────────────────────────────────────╯\n",
	},
	{
		name: "ansi_indent_guides",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:        "python",
		theme:        "ansi_light",
		codeWidth:    syntaxTestIntPtr(60),
		indentGuides: true,
		want: "\x1b[34mdef\x1b[0m\x1b[37m \x1b[0m\x1b[32mloop_first_last\x1b[0m(values: Iterable[T]) -> Iterable[Tuple[\x1b[36mb\x1b[0m\n" +
			"\x1b[2;37m│   \x1b[0m\x1b[33m\"\"\"Iterate and generate a tuple with a flag for first an\x1b[0m\n" +
			"\x1b[2m│   \x1b[0miter_values = \x1b[36miter\x1b[0m(values)\n" +
			"\x1b[2m│   \x1b[0m\x1b[34mtry\x1b[0m:\n" +
			"\x1b[2m│   │   \x1b[0mprevious_value = \x1b[36mnext\x1b[0m(iter_values)\n" +
			"\x1b[2m│   \x1b[0m\x1b[34mexcept\x1b[0m \x1b[36mStopIteration\x1b[0m:\n" +
			"\x1b[2m│   │   \x1b[0m\x1b[34mreturn\x1b[0m\n" +
			"\x1b[2m│   \x1b[0mfirst = \x1b[34mTrue\x1b[0m\n" +
			"\x1b[2m│   \x1b[0m\x1b[34mfor\x1b[0m value \x1b[35min\x1b[0m iter_values:\n" +
			"\x1b[2m│   │   \x1b[0m\x1b[34myield\x1b[0m first, \x1b[34mFalse\x1b[0m, previous_value\n" +
			"\x1b[2m│   │   \x1b[0mfirst = \x1b[34mFalse\x1b[0m\n" +
			"\x1b[2m│   │   \x1b[0mprevious_value = value\n" +
			"\x1b[2m│   \x1b[0m\x1b[34myield\x1b[0m first, \x1b[34mTrue\x1b[0m, previous_value\n",
	},
	{
		name: "line_range_guides",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:        "python",
		theme:        "ansi_light",
		lineRange:    &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(3)},
		codeWidth:    syntaxTestIntPtr(60),
		indentGuides: true,
		want: "\x1b[2;37m│   \x1b[0m\x1b[33m\"\"\"Iterate and generate a tuple with a flag for first an\x1b[0m\n" +
			"\x1b[2m│   \x1b[0miter_values = \x1b[36miter\x1b[0m(values)\n",
	},
	{
		name: "simple",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:     "python",
		theme:     "monokai",
		codeWidth: syntaxTestIntPtr(60),
		want: "\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mloop_first_last\x1b[0m\x1b[38;2;248;" +
			"248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalues\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34" +
			"m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mIterable\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m[\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mT\x1b[0m\x1b[38;2;248;24" +
			"8;242;48;2;39;40;34m]\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m-\x1b[0m\x1b[" +
			"38;2;255;70;137;48;2;39;40;34m>\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mIterable\x1b[0m\x1b[38;2;248;248;242;48;" +
			"2;39;40;34m[\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mTuple\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m[\x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mb\x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"\"\"Iterate and generate a tuple with a flag for first an\x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70" +
			";137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34miter\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m" +
			"\x1b[38;2;248;248;242;48;2;39;40;34mvalues\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                              \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mtry\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                    \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2" +
			";255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mnext\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;3" +
			"4m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mexcept\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;" +
			"48;2;39;40;34mStopIteration\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                   \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mreturn\x1b[0m\x1b[48;2;39;40;34m                                              \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;4" +
			"8;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mTrue\x1b[0m\x1b[48;2;39;40;34m                           " +
			"                 \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mfor\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34mvalue\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34min\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;" +
			"2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                               \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;" +
			"242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mFals" +
			"e\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[48;2;3" +
			"9;40;34m                  \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;1" +
			"37;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mFalse\x1b[0m\x1b[48;2;39;40;34m                      " +
			"                 \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2" +
			";255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\x1b[48;2;39;40;34m             " +
			"                 \x1b[0m\n" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;" +
			"48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mTrue\x1b[0m" +
			"\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\x1b[48;2;39;40;" +
			"34m                       \x1b[0m\n",
	},
	{
		name: "option_no_wrap",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:           "python",
		lineNumbers:     true,
		lineRange:       &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(10)},
		codeWidth:       syntaxTestIntPtr(60),
		backgroundColor: syntaxTestStrPtr("red"),
		noWrap:          true,
		want: "\x1b[1;39;41m  \x1b[0m\x1b[39;41m 2 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;230;219;116;41m\"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 3 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;248;248;242;41miter_values\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;1" +
			"37;41m=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;166;226;46;41miter\x1b[0m\x1b[38;2;248;248;242;41m(\x1b[0m\x1b[38;2;248;248;242;41mvalues\x1b[0m\x1b[38;2;248;248" +
			";242;41m)\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 4 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;102;217;239;41mtry\x1b[0m\x1b[38;2;248;248;242;41m:\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 5 \x1b[0m\x1b[38;2;248;248;242;41m        \x1b[0m\x1b[38;2;248;248;242;41mprevious_value\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;2" +
			"55;70;137;41m=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;166;226;46;41mnext\x1b[0m\x1b[38;2;248;248;242;41m(\x1b[0m\x1b[38;2;248;248;242;41miter_values\x1b[0m\x1b[" +
			"38;2;248;248;242;41m)\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 6 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;102;217;239;41mexcept\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;166;226;46;41mStopIteration\x1b[0m\x1b[38;2;248;248;242;41m:\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 7 \x1b[0m\x1b[38;2;248;248;242;41m        \x1b[0m\x1b[38;2;102;217;239;41mreturn\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 8 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;248;248;242;41mfirst\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;137;41m" +
			"=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;102;217;239;41mTrue\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m 9 \x1b[0m\x1b[38;2;248;248;242;41m    \x1b[0m\x1b[38;2;102;217;239;41mfor\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;248;248;242;41mv" +
			"alue\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;137;41min\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;248;248;242;41miter_values\x1b[0m\x1b[38;2;248;248" +
			";242;41m:\x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m10 \x1b[0m\x1b[38;2;248;248;242;41m        \x1b[0m\x1b[38;2;102;217;239;41myield\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;248;248;24" +
			"2;41mfirst\x1b[0m\x1b[38;2;248;248;242;41m,\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;102;217;239;41mFalse\x1b[0m\x1b[38;2;248;248;242;41m,\x1b[0m\x1b[38;2;248;248" +
			";242;41m \x1b[0m\x1b[38;2;248;248;242;41mprevious_value\x1b[0m\n",
	},
	{
		name: "highlight_ranges",
		code: "def loop_first_last(values: Iterable[T]) -> Iterable[Tuple[bool, bool, T]]:\n" +
			"    \"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\n" +
			"    iter_values = iter(values)\n" +
			"    try:\n" +
			"        previous_value = next(iter_values)\n" +
			"    except StopIteration:\n" +
			"        return\n" +
			"    first = True\n" +
			"    for value in iter_values:\n" +
			"        yield first, False, previous_value\n" +
			"        first = False\n" +
			"        previous_value = value\n" +
			"    yield first, True, previous_value",
		lexer:       "python",
		lineNumbers: true,
		noWrap:      true,
		stylize:     []syntaxTestRange{{start: [2]int{1, 1}, end: [2]int{1, 2}, style: "overline", before: false}, {start: [2]int{1, 9}, end: [2]int{1, 19}, style: "underline", before: false}, {start: [2]int{1, 14}, end: [2]int{3, 22}, style: "bold", before: false}, {start: [2]int{9, 8}, end: [2]int{9, 16}, style: "strike", before: false}, {start: [2]int{6, 11}, end: [2]int{6, 24}, style: "reverse", before: false}, {start: [2]int{10, 19}, end: [2]int{10, 300}, style: "bold", before: false}, {start: [2]int{1, 1}, end: [2]int{30, 2}, style: "bold", before: false}},
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34md\x1b[0m\x1b[53;38;2;102;217;239;" +
			"48;2;39;40;34me\x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mloop_\x1b[0m\x1b[4;" +
			"38;2;166;226;46;48;2;39;40;34mfirst\x1b[0m\x1b[1;4;38;2;166;226;46;48;2;39;40;34m_last\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[1;38;2;248;248" +
			";242;48;2;39;40;34mvalues\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40" +
			";34mIterable\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m[\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34mT\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m]\x1b[0m\x1b[1;" +
			"38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;255;70;137;48;2;39;40;34m-\x1b[0m\x1b[1;38;2;255;70;137;48;2;" +
			"39;40;34m>\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34mIterable\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m[\x1b[0" +
			"m\x1b[1;38;2;248;248;242;48;2;39;40;34mTuple\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m[\x1b[0m\x1b[1;38;2;166;226;46;48;2;39;40;34mbool\x1b[0m\x1b[1;38;2;248;" +
			"248;242;48;2;39;40;34m,\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;166;226;46;48;2;39;40;34mbool\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40" +
			";34m,\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34mT\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m]\x1b[0m\x1b[1;38;2;24" +
			"8;248;242;48;2;39;40;34m]\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m:\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 2 \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[1;38;2;230;219;" +
			"116;48;2;39;40;34m\"\"\"Iterate and generate a tuple with a flag for first and last value.\"\"\"\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 3 \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[1;38;2;248;248;" +
			"242;48;2;39;40;34miter_values\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[1;38;2;248;248;242;48;2;39" +
			";40;34m \x1b[0m\x1b[1;38;2;166;226;46;48;2;39;40;34miter\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalues\x1b[0m\x1b[38;" +
			"2;248;248;242;48;2;39;40;34m)\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mtry\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 5 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;" +
			"242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40" +
			";34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mnext\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;" +
			"2;248;248;242;48;2;39;40;34m)\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 6 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;" +
			"48;2;39;40;34mexcept\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[7;38;2;166;226;46;48;2;39;40;34mStopIteration\x1b[0m\x1b[38;2;248;248;242;48;2;39;" +
			"40;34m:\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 7 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mreturn\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 8 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;" +
			"48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38" +
			";2;102;217;239;48;2;39;40;34mTrue\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 9 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;" +
			"48;2;39;40;34mfor\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[9;38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\x1b[9;38;2;248;248;242;48;2;39;40;34m \x1b" +
			"[0m\x1b[9;38;2;255;70;137;48;2;39;40;34min\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34miter_values\x1b[0m\x1b[38;2;248;" +
			"248;242;48;2;39;40;34m:\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m10 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;" +
			"239;48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;3" +
			"4m,\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;102;217;239;48;2;39;40;34mFalse\x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[1;38;2;" +
			"248;248;242;48;2;39;40;34m \x1b[0m\x1b[1;38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m11 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;" +
			"242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m" +
			"\x1b[38;2;102;217;239;48;2;39;40;34mFalse\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m12 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;248;248;" +
			"242;48;2;39;40;34mprevious_value\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40" +
			";34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m13 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;" +
			"48;2;39;40;34myield\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfirst\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0" +
			"m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mTrue\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;" +
			"2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mprevious_value\x1b[0m\n",
	},
	{
		name:            "background_padding",
		code:            "x = 1",
		lexer:           "python",
		backgroundColor: syntaxTestStrPtr("red"),
		padding:         []int{1, 3},
		want: "\x1b[41m                                                                                                    \x1b[0m\n" +
			"\x1b[41m   \x1b[0m\x1b[38;2;248;248;242;41mx\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;137;41m=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;174;129;255;41" +
			"m1\x1b[0m\x1b[41m                                                                                         \x1b[0m\x1b[41m   \x1b[0m\n" +
			"\x1b[41m                                                                                                    \x1b[0m\n",
	},
	{
		name:        "padding_wrap_plain",
		code:        "'Hello, World. This should wrap.'",
		lexer:       "python",
		wordWrap:    true,
		padding:     []int{0, 3},
		width:       24,
		colorSystem: "none",
		want: "   'Hello, World.       \n" +
			"   This should wrap.'   \n",
	},
	{
		name:        "padding_plain",
		code:        "x = 1",
		lexer:       "python",
		padding:     []int{1, 3},
		width:       20,
		colorSystem: "none",
		want: "                    \n" +
			"   x = 1            \n" +
			"                    \n",
	},
	{
		name: "unknown_theme",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:           "python",
		theme:           "foo",
		lineNumbers:     true,
		lineRange:       &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(4)},
		codeWidth:       syntaxTestIntPtr(40),
		wordWrap:        true,
		backgroundColor: syntaxTestStrPtr("red"),
		want: "\x1b[1;39;41m  \x1b[0m\x1b[39;41m2 \x1b[0m\x1b[38;2;187;187;187;41m    \x1b[0m\x1b[3;38;2;186;33;33;41m\"\"\"doc\"\"\"\x1b[0m\x1b[41m                           \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m3 \x1b[0m\x1b[38;2;0;0;0;41m    \x1b[0m\x1b[1;38;2;0;128;0;41mif\x1b[0m\x1b[38;2;0;0;0;41m \x1b[0m\x1b[38;2;0;0;0;41mx\x1b[0m\x1b[38;2;0;0;0;41m:\x1b[0m\x1b[41m                               \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m4 \x1b[0m\x1b[38;2;0;0;0;41m        \x1b[0m\x1b[1;38;2;0;128;0;41mreturn\x1b[0m\x1b[38;2;0;0;0;41m \x1b[0m\x1b[38;2;0;0;0;41mx\x1b[0m\x1b[38;2;0;0" +
			";0;41m \x1b[0m\x1b[38;2;102;102;102;41m+\x1b[0m\x1b[38;2;0;0;0;41m \x1b[0m\x1b[38;2;102;102;102;41m1\x1b[0m\x1b[41m                    \x1b[0m\n",
	},
	{
		name: "highlight_lines_wrap",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:          "python",
		lineNumbers:    true,
		highlightLines: []int{2, 4},
		codeWidth:      syntaxTestIntPtr(20),
		wordWrap:       true,
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m           \x1b[0m\n" +
			"\x1b[31m❱ \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m       \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m           \x1b[0m\n" +
			"\x1b[31m❱ \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mreturn\x1b[" +
			"0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;3" +
			"9;40;34m+\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m5 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m0\x1b[0m\x1b[48;2;39;40;34m        \x1b[0m\n",
	},
	{
		name: "start_line_range",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		startLine:   syntaxTestIntPtr(5),
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(4)},
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m6 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;4" +
			"8;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m7 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m8 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0" +
			"m\x1b[38;2;255;70;137;48;2;39;40;34m+\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m          " +
			"\x1b[0m\n",
	},
	{
		name: "line_range_open_start",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: nil, end: syntaxTestIntPtr(3)},
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;4" +
			"8;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n",
	},
	{
		name: "line_range_open_end",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(3), end: nil},
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0" +
			"m\x1b[38;2;255;70;137;48;2;39;40;34m+\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m          " +
			"\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m5 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m0\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m\n",
	},
	{
		name: "line_range_beyond",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(50), end: syntaxTestIntPtr(60)},
		codeWidth:   syntaxTestIntPtr(30),
		want:        "",
	},
	{
		name: "indent_guides_padding",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:        "python",
		theme:        "ansi_light",
		codeWidth:    syntaxTestIntPtr(30),
		indentGuides: true,
		padding:      1,
		want: "                                                                                                    \n" +
			" \x1b[34mdef\x1b[0m\x1b[37m \x1b[0m\x1b[32mf\x1b[0m(x):                                                                                          \n" +
			" \x1b[2;37m│   \x1b[0m\x1b[33m\"\"\"doc\"\"\"\x1b[0m                                                                                      \n" +
			" \x1b[2m│   \x1b[0m\x1b[34mif\x1b[0m x:                                                                                          \n" +
			" \x1b[2m│   │   \x1b[0m\x1b[34mreturn\x1b[0m x + \x1b[34m1\x1b[0m                                                                               \n" +
			" \x1b[2m│   \x1b[0m\x1b[34mreturn\x1b[0m \x1b[34m0\x1b[0m                                                                                       \n" +
			"                                                                                                    \n",
	},
	{
		name: "legacy_windows",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:          "python",
		lineNumbers:    true,
		highlightLines: []int{2},
		codeWidth:      syntaxTestIntPtr(30),
		legacyWindows:  true,
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                     \x1b[0m\n" +
			"\x1b[31m> \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0" +
			"m\x1b[38;2;255;70;137;48;2;39;40;34m+\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m          " +
			"\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m5 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m0\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m\n",
	},
	{
		name: "go_syntax",
		code: "package main\n" +
			"\n" +
			"import \"fmt\"\n" +
			"\n" +
			"// comment\n" +
			"func main() {\n" +
			"\tx := 42\n" +
			"\tfmt.Println(\"hello\", x)\n" +
			"}\n",
		lexer:       "go",
		theme:       "monokai",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(40),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 1 \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34mpackage\x1b[0m\x1b[38;2;248;248;24" +
			"2;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mmain\x1b[0m\x1b[48;2;39;40;34m                            \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 2 \x1b[0m\x1b[48;2;39;40;34m                                        \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 3 \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34mimport\x1b[0m\x1b[38;2;248;248;242" +
			";48;2;39;40;34m \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"fmt\"\x1b[0m\x1b[48;2;39;40;34m                            \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 4 \x1b[0m\x1b[48;2;39;40;34m                                        \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 5 \x1b[0m\x1b[38;2;149;144;119;48;2;39;40;34m// comment\x1b[0m\x1b[48;2;39;40;34m                              \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 6 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mfunc\x1b[0m\x1b[38;2;248;248;242;" +
			"48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mmain\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[38;" +
			"2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m{\x1b[0m\x1b[48;2;39;40;34m                           \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 7 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;166;226;46;4" +
			"8;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m:=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;1" +
			"74;129;255;48;2;39;40;34m42\x1b[0m\x1b[48;2;39;40;34m                             \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 8 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;166;226;46;4" +
			"8;2;39;40;34mfmt\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m.\x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mPrintln\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b" +
			"[38;2;230;219;116;48;2;39;40;34m\"hello\"\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;" +
			"2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m             \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m 9 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m}\x1b[0m\x1b[48;2;39;40;34m                                       \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m10 \x1b[0m\x1b[48;2;39;40;34m                                        \x1b[0m\n",
	},
	{
		name:        "json_syntax",
		code:        "{\"a\": 1, \"b\": [true, null]}\n",
		lexer:       "json",
		theme:       "github-dark",
		lineNumbers: true,
		want: "\x1b[1;38;2;208;215;221;48;2;13;17;23m  \x1b[0m\x1b[38;2;78;83;89;48;2;13;17;23m1 \x1b[0m\x1b[38;2;230;237;243;48;2;13;17;23m{\x1b[0m\x1b[38;2;126;231;135;48;2;1" +
			"3;17;23m\"a\"\x1b[0m\x1b[38;2;230;237;243;48;2;13;17;23m:\x1b[0m\x1b[38;2;110;118;129;48;2;13;17;23m \x1b[0m\x1b[38;2;165;214;255;48;2;13;17;23m1\x1b[0m\x1b[38;2;230;" +
			"237;243;48;2;13;17;23m,\x1b[0m\x1b[38;2;110;118;129;48;2;13;17;23m \x1b[0m\x1b[38;2;126;231;135;48;2;13;17;23m\"b\"\x1b[0m\x1b[38;2;230;237;243;48;2;13;17;23m:\x1b" +
			"[0m\x1b[38;2;110;118;129;48;2;13;17;23m \x1b[0m\x1b[38;2;230;237;243;48;2;13;17;23m[\x1b[0m\x1b[38;2;121;192;255;48;2;13;17;23mtrue\x1b[0m\x1b[38;2;230;237;243;4" +
			"8;2;13;17;23m,\x1b[0m\x1b[38;2;110;118;129;48;2;13;17;23m \x1b[0m\x1b[38;2;121;192;255;48;2;13;17;23mnull\x1b[0m\x1b[38;2;230;237;243;48;2;13;17;23m]}\x1b[0m\x1b[48" +
			";2;13;17;23m                                                                     \x1b[0m\n" +
			"\x1b[1;38;2;208;215;221;48;2;13;17;23m  \x1b[0m\x1b[38;2;78;83;89;48;2;13;17;23m2 \x1b[0m\x1b[48;2;13;17;23m                                                                                                \x1b[0m\n",
	},
	{
		name: "bash_syntax",
		code: "#!/bin/bash\n" +
			"echo \"hello $USER\"\n" +
			"for i in 1 2; do echo $i; done\n",
		lexer: "bash",
		theme: "monokai",
		want: "\x1b[38;2;149;144;119;48;2;39;40;34m#!/bin/bash\x1b[0m\x1b[48;2;39;40;34m                                                                                         \x1b[0m\n" +
			"\x1b[38;2;166;226;46;48;2;39;40;34mecho\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"\x1b[0m\x1b[38;2;230;219;116;48;2;" +
			"39;40;34mhello \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m$USER\x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"\x1b[0m\x1b[48;2;39;40;34m                         " +
			"                                                         \x1b[0m\n" +
			"\x1b[38;2;102;217;239;48;2;39;40;34mfor\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mi\x1b[0m\x1b[38;2;248;248;242;48;2;" +
			"39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34min\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[38;2;248;" +
			"248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m2\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m;\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0" +
			"m\x1b[38;2;102;217;239;48;2;39;40;34mdo\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mecho\x1b[0m\x1b[38;2;248;248;242;48;" +
			"2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m$i\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m;\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;10" +
			"2;217;239;48;2;39;40;34mdone\x1b[0m\x1b[48;2;39;40;34m                                                                      \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n",
	},
	{
		name: "unknown_lexer",
		code: "some text\n" +
			"second line\n",
		lexer:       "nosuchlexer",
		theme:       "monokai",
		lineNumbers: true,
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34msome text\x1b[0m\x1b[48;2;39;40;34" +
			"m                                                                                       \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34msecond line\x1b[0m\x1b[48;2;39;40;" +
			"34m                                                                                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[48;2;39;40;34m                                                                                                \x1b[0m\n",
	},
	{
		name:  "no_trailing_newline",
		code:  "x = 1",
		lexer: "python",
		theme: "ansi_light",
		want:  "x = \x1b[34m1\x1b[0m\n",
	},
	{
		name:     "panel_empty",
		code:     "",
		lexer:    "python",
		panelFit: true,
		want: "╭╮\n" +
			"╰╯\n",
	},
	{
		name: "dedent",
		code: "    def f():\n" +
			"        return 1\n",
		lexer:       "python",
		dedent:      true,
		lineNumbers: true,
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                                                        \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m                         " +
			"                                                           \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[48;2;39;40;34m                                                                                                \x1b[0m\n",
	},
	{
		name: "tabsize2",
		code: "if x:\n" +
			"\treturn 1\n",
		lexer:        "python",
		tabSize:      syntaxTestIntPtr(2),
		indentGuides: true,
		want: "\x1b[38;2;102;217;239;48;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;3" +
			"9;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                                                               \x1b[0m\n" +
			"\x1b[2;38;2;149;144;119;48;2;39;40;34m│ \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;2" +
			"55;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m                                                                                          \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n",
	},
	{
		name:        "word_wrap_long",
		code:        "value = some_function(argument_one, argument_two, argument_three, argument_four)\n",
		lexer:       "python",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(30),
		wordWrap:    true,
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mvalue\x1b[0m\x1b[38;2;248;248;242;" +
			"48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[48;2;39;40;34m                      \x1b[0m\n" +
			"\x1b[48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34msome_function\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;4" +
			"0;34margument_one\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[48;2;39;40;34m  \x1b[0m\n" +
			"\x1b[48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34margument_two\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40" +
			";34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34margument_three\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m,\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m    \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34margument_four\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[48;2;39;40;34m                \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[48;2;39;40;34m                              \x1b[0m\n",
	},
	{
		name: "padding_four",
		code: "def f():\n" +
			"    return 1",
		lexer:       "python",
		lineNumbers: true,
		padding:     []int{1, 2, 3, 4},
		want: "\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m    \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b" +
			"[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;" +
			"39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                                                                        " +
			"          \x1b[0m\x1b[48;2;39;40;34m  \x1b[0m\n" +
			"\x1b[48;2;39;40;34m    \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    " +
			"\x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m " +
			"                                                                             \x1b[0m\x1b[48;2;39;40;34m  \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n",
	},
	{
		name:    "padding_negative",
		code:    "x = 1",
		lexer:   "python",
		padding: -1,
		want: "\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;" +
			"40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m                                                                           " +
			"                    \x1b[0m\n",
	},
	{
		name: "ansi_highlight_lines",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:          "python",
		theme:          "ansi_light",
		lineNumbers:    true,
		highlightLines: []int{2, 4},
		codeWidth:      syntaxTestIntPtr(30),
		want: "  \x1b[2m1 \x1b[0m\x1b[34mdef\x1b[0m\x1b[37m \x1b[0m\x1b[32mf\x1b[0m(x):\n" +
			"\x1b[31m❱ \x1b[0m2 \x1b[37m    \x1b[0m\x1b[33m\"\"\"doc\"\"\"\x1b[0m\n" +
			"  \x1b[2m3 \x1b[0m    \x1b[34mif\x1b[0m x:\n" +
			"\x1b[31m❱ \x1b[0m4         \x1b[34mreturn\x1b[0m x + \x1b[34m1\x1b[0m\n" +
			"  \x1b[2m5 \x1b[0m    \x1b[34mreturn\x1b[0m \x1b[34m0\x1b[0m\n",
	},
	{
		name: "ansi_background_numbers",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:           "python",
		theme:           "ansi_light",
		lineNumbers:     true,
		codeWidth:       syntaxTestIntPtr(30),
		backgroundColor: syntaxTestStrPtr("red"),
		want: "\x1b[1;39;41m  \x1b[0m\x1b[39;41m1 \x1b[0m\x1b[34;41mdef\x1b[0m\x1b[37;41m \x1b[0m\x1b[32;41mf\x1b[0m\x1b[41m(x):\x1b[0m\x1b[41m                     \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m2 \x1b[0m\x1b[37;41m    \x1b[0m\x1b[33;41m\"\"\"doc\"\"\"\x1b[0m\x1b[41m                 \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m3 \x1b[0m\x1b[41m    \x1b[0m\x1b[34;41mif\x1b[0m\x1b[41m x:\x1b[0m\x1b[41m                     \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m4 \x1b[0m\x1b[41m        \x1b[0m\x1b[34;41mreturn\x1b[0m\x1b[41m x + \x1b[0m\x1b[34;41m1\x1b[0m\x1b[41m          \x1b[0m\n" +
			"\x1b[1;39;41m  \x1b[0m\x1b[39;41m5 \x1b[0m\x1b[41m    \x1b[0m\x1b[34;41mreturn\x1b[0m\x1b[41m \x1b[0m\x1b[34;41m0\x1b[0m\x1b[41m                  \x1b[0m\n",
	},
	{
		name: "panel_background_padding",
		code: "x = 1\n" +
			"y = 2",
		lexer:           "python",
		backgroundColor: syntaxTestStrPtr("red"),
		padding:         []int{1, 2},
		panelFit:        true,
		want: "╭─────────╮\n" +
			"│\x1b[41m         \x1b[0m│\n" +
			"│\x1b[41m  \x1b[0m\x1b[38;2;248;248;242;41mx\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;137;41m=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;174;129;255;41m1\x1b[0m\x1b[41m  \x1b[0m│\n" +
			"│\x1b[41m  \x1b[0m\x1b[38;2;248;248;242;41my\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;255;70;137;41m=\x1b[0m\x1b[38;2;248;248;242;41m \x1b[0m\x1b[38;2;174;129;255;41m2\x1b[0m\x1b[41m  \x1b[0m│\n" +
			"│\x1b[41m         \x1b[0m│\n" +
			"╰─────────╯\n",
	},
	{
		name: "panel_highlight",
		code: "x = 1\n" +
			"y = 2",
		lexer:          "python",
		lineNumbers:    true,
		highlightLines: []int{2},
		indentGuides:   true,
		panelFit:       true,
		want: "╭─────────╮\n" +
			"│\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;4" +
			"8;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m│\n" +
			"│\x1b[31m❱ \x1b[0m\x1b[1;38;2;227;227;221;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34my\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;" +
			"255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m2\x1b[0m│\n" +
			"╰─────────╯\n",
	},
	{
		name:        "color_standard",
		code:        "x = 1  # hi\n",
		lexer:       "python",
		theme:       "monokai",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(20),
		colorSystem: "standard",
		want: "\x1b[40m  \x1b[0m\x1b[2;40m1 \x1b[0m\x1b[97;40mx\x1b[0m\x1b[97;40m \x1b[0m\x1b[91;40m=\x1b[0m\x1b[97;40m \x1b[0m\x1b[37;40m1\x1b[0m\x1b[97;40m  \x1b[0m\x1b[37;40m# hi\x1b[0m\x1b[40m         \x1b[0m\n" +
			"\x1b[40m  \x1b[0m\x1b[2;40m2 \x1b[0m\x1b[40m                    \x1b[0m\n",
	},
	{
		name:        "color_256",
		code:        "x = 1  # hi\n",
		lexer:       "python",
		theme:       "monokai",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(20),
		colorSystem: "256",
		want: "\x1b[1;38;5;253;48;5;235m  \x1b[0m\x1b[38;5;241;48;5;235m1 \x1b[0m\x1b[38;5;231;48;5;235mx\x1b[0m\x1b[38;5;231;48;5;235m \x1b[0m\x1b[38;5;204;48;5;235m=\x1b[0m\x1b[38;5;231;" +
			"48;5;235m \x1b[0m\x1b[38;5;141;48;5;235m1\x1b[0m\x1b[38;5;231;48;5;235m  \x1b[0m\x1b[38;5;244;48;5;235m# hi\x1b[0m\x1b[48;5;235m         \x1b[0m\n" +
			"\x1b[1;38;5;253;48;5;235m  \x1b[0m\x1b[38;5;241;48;5;235m2 \x1b[0m\x1b[48;5;235m                    \x1b[0m\n",
	},
	{
		name:        "color_windows",
		code:        "x = 1  # hi\n",
		lexer:       "python",
		theme:       "monokai",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(20),
		colorSystem: "windows",
		want: "\x1b[40m  \x1b[0m\x1b[2;40m1 \x1b[0m\x1b[97;40mx\x1b[0m\x1b[97;40m \x1b[0m\x1b[91;40m=\x1b[0m\x1b[97;40m \x1b[0m\x1b[37;40m1\x1b[0m\x1b[97;40m  \x1b[0m\x1b[90;40m# hi\x1b[0m\x1b[40m         \x1b[0m\n" +
			"\x1b[40m  \x1b[0m\x1b[2;40m2 \x1b[0m\x1b[40m                    \x1b[0m\n",
	},
	{
		name:        "color_none",
		code:        "x = 1  # hi\n",
		lexer:       "python",
		theme:       "monokai",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(20),
		colorSystem: "none",
		want: "  1 x = 1  # hi         \n" +
			"  2                     \n",
	},
	{
		name: "theme_emacs",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		theme:       "emacs",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m1 \x1b[0m\x1b[1;38;2;170;34;255;48;2;248;248;248mdef\x1b[0m\x1b[38;2;187;18" +
			"7;187;48;2;248;248;248m \x1b[0m\x1b[38;2;0;160;0;48;2;248;248;248mf\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m(\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;" +
			"2;0;0;0;48;2;248;248;248m)\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m:\x1b[0m\x1b[48;2;248;248;248m                     \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m2 \x1b[0m\x1b[38;2;187;187;187;48;2;248;248;248m    \x1b[0m\x1b[3;38;2;187;" +
			"68;68;48;2;248;248;248m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;248;248;248m                 \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m3 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m    \x1b[0m\x1b[1;38;2;170;34;255" +
			";48;2;248;248;248mif\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m:\x1b[0m\x1b[48;2;248;" +
			"248;248m                     \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m4 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m        \x1b[0m\x1b[1;38;2;170;34" +
			";255;48;2;248;248;248mreturn\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[3" +
			"8;2;102;102;102;48;2;248;248;248m+\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m1\x1b[0m\x1b[48;2;248;248;248m       " +
			"   \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m5 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m    \x1b[0m\x1b[1;38;2;170;34;255" +
			";48;2;248;248;248mreturn\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m0\x1b[0m\x1b[48;2;248;248;248m                 " +
			" \x1b[0m\n",
	},
	{
		name: "theme_default",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		theme:       "default",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m1 \x1b[0m\x1b[1;38;2;0;128;0;48;2;248;248;248mdef\x1b[0m\x1b[38;2;187;187;1" +
			"87;48;2;248;248;248m \x1b[0m\x1b[38;2;0;0;255;48;2;248;248;248mf\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m(\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;0" +
			";0;0;48;2;248;248;248m)\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m:\x1b[0m\x1b[48;2;248;248;248m                     \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m2 \x1b[0m\x1b[38;2;187;187;187;48;2;248;248;248m    \x1b[0m\x1b[3;38;2;186;" +
			"33;33;48;2;248;248;248m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;248;248;248m                 \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m3 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m    \x1b[0m\x1b[1;38;2;0;128;0;48" +
			";2;248;248;248mif\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m:\x1b[0m\x1b[48;2;248;248" +
			";248m                     \x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m4 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m        \x1b[0m\x1b[1;38;2;0;128;" +
			"0;48;2;248;248;248mreturn\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2" +
			";102;102;102;48;2;248;248;248m+\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m1\x1b[0m\x1b[48;2;248;248;248m          " +
			"\x1b[0m\n" +
			"\x1b[1;38;2;24;24;24;48;2;248;248;248m  \x1b[0m\x1b[38;2;173;173;173;48;2;248;248;248m5 \x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m    \x1b[0m\x1b[1;38;2;0;128;0;48" +
			";2;248;248;248mreturn\x1b[0m\x1b[38;2;0;0;0;48;2;248;248;248m \x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m0\x1b[0m\x1b[48;2;248;248;248m                  \x1b[" +
			"0m\n",
	},
	{
		name: "theme_dracula",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		theme:       "dracula",
		lineNumbers: true,
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;223;48;2;40;42;54m  \x1b[0m\x1b[38;2;102;103;110;48;2;40;42;54m1 \x1b[0m\x1b[38;2;255;121;198;48;2;40;42;54mdef\x1b[0m\x1b[38;2;248;248;242;4" +
			"8;2;40;42;54m \x1b[0m\x1b[38;2;80;250;123;48;2;40;42;54mf\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m(\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54mx\x1b[0m\x1b[38;2;24" +
			"8;248;242;48;2;40;42;54m)\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m:\x1b[0m\x1b[48;2;40;42;54m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;223;48;2;40;42;54m  \x1b[0m\x1b[38;2;102;103;110;48;2;40;42;54m2 \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m    \x1b[0m\x1b[38;2;189;147;249;" +
			"48;2;40;42;54m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;40;42;54m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;223;48;2;40;42;54m  \x1b[0m\x1b[38;2;102;103;110;48;2;40;42;54m3 \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m    \x1b[0m\x1b[38;2;255;121;198;" +
			"48;2;40;42;54mif\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54mx\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m:\x1b[0m\x1b[48;2" +
			";40;42;54m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;223;48;2;40;42;54m  \x1b[0m\x1b[38;2;102;103;110;48;2;40;42;54m4 \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m        \x1b[0m\x1b[38;2;255;121;" +
			"198;48;2;40;42;54mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54mx\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m \x1b[" +
			"0m\x1b[38;2;255;121;198;48;2;40;42;54m+\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m \x1b[0m\x1b[38;2;255;184;108;48;2;40;42;54m1\x1b[0m\x1b[48;2;40;42;54m        " +
			"  \x1b[0m\n" +
			"\x1b[1;38;2;227;227;223;48;2;40;42;54m  \x1b[0m\x1b[38;2;102;103;110;48;2;40;42;54m5 \x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m    \x1b[0m\x1b[38;2;255;121;198;" +
			"48;2;40;42;54mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;40;42;54m \x1b[0m\x1b[38;2;255;184;108;48;2;40;42;54m0\x1b[0m\x1b[48;2;40;42;54m                  \x1b[0m\n",
	},
	{
		name: "line_range_zero_start",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(0), end: syntaxTestIntPtr(3)},
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;4" +
			"8;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n",
	},
	{
		name: "start_line_zero",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		startLine:   syntaxTestIntPtr(0),
		codeWidth:   syntaxTestIntPtr(30),
		want: "\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m0 \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mdef\x1b[0m\x1b[38;2;248;248;242;48" +
			";2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mf\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248" +
			";248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m1 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;230;219;116;4" +
			"8;2;39;40;34m\"\"\"doc\"\"\"\x1b[0m\x1b[48;2;39;40;34m                 \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m2 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mif\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m:\x1b[0m\x1b[48;2;" +
			"39;40;34m                     \x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m3 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m        \x1b[0m\x1b[38;2;102;217;2" +
			"39;48;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0" +
			"m\x1b[38;2;255;70;137;48;2;39;40;34m+\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m          " +
			"\x1b[0m\n" +
			"\x1b[1;38;2;227;227;221;48;2;39;40;34m  \x1b[0m\x1b[38;2;101;102;96;48;2;39;40;34m4 \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m    \x1b[0m\x1b[38;2;102;217;239;4" +
			"8;2;39;40;34mreturn\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m0\x1b[0m\x1b[48;2;39;40;34m                  \x1b[0m\n",
	},
	{
		name: "line_range_reversed",
		code: "def f(x):\n" +
			"    \"\"\"doc\"\"\"\n" +
			"    if x:\n" +
			"        return x + 1\n" +
			"    return 0",
		lexer:       "python",
		lineNumbers: true,
		lineRange:   &syntaxTestLineRange{start: syntaxTestIntPtr(4), end: syntaxTestIntPtr(2)},
		codeWidth:   syntaxTestIntPtr(30),
		want:        "",
	},
}

var syntaxHighlightCases = []syntaxHighlightCase{
	{
		name:      "monokai",
		theme:     "monokai",
		wantPlain: "def f(x):\n    return x + 1\n",
		wantStyle: "on #272822",
		wantSpans: []syntaxTestSpan{{start: 0, end: 3, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 3, end: 4, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 4, end: 5, style: "not bold not italic not underline #a6e22e on #272822"}, {start: 5, end: 6, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 6, end: 7, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 7, end: 8, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 8, end: 9, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 9, end: 10, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 10, end: 14, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 14, end: 20, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 20, end: 21, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 21, end: 22, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 22, end: 23, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 23, end: 24, style: "not bold not italic not underline #ff4689 on #272822"}, {start: 24, end: 25, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 25, end: 26, style: "not bold not italic not underline #ae81ff on #272822"}, {start: 26, end: 27, style: "not bold not italic not underline #f8f8f2 on #272822"}},
	},
	{
		name:      "monokai_range2",
		theme:     "monokai",
		lineRange: &syntaxTestLineRange{start: syntaxTestIntPtr(2), end: syntaxTestIntPtr(2)},
		wantPlain: "def f(x):\n    return x + 1\n",
		wantStyle: "on #272822",
		wantSpans: []syntaxTestSpan{{start: 10, end: 14, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 14, end: 20, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 20, end: 21, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 21, end: 22, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 22, end: 23, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 23, end: 24, style: "not bold not italic not underline #ff4689 on #272822"}, {start: 24, end: 25, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 25, end: 26, style: "not bold not italic not underline #ae81ff on #272822"}, {start: 26, end: 27, style: "not bold not italic not underline #f8f8f2 on #272822"}},
	},
	{
		name:            "bgred",
		theme:           "monokai",
		backgroundColor: "red",
		wantPlain:       "def f(x):\n    return x + 1\n",
		wantStyle:       "on red",
		wantSpans:       []syntaxTestSpan{{start: 0, end: 3, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 3, end: 4, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 4, end: 5, style: "not bold not italic not underline #a6e22e on #272822"}, {start: 5, end: 6, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 6, end: 7, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 7, end: 8, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 8, end: 9, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 9, end: 10, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 10, end: 14, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 14, end: 20, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 20, end: 21, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 21, end: 22, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 22, end: 23, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 23, end: 24, style: "not bold not italic not underline #ff4689 on #272822"}, {start: 24, end: 25, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 25, end: 26, style: "not bold not italic not underline #ae81ff on #272822"}, {start: 26, end: 27, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 0, end: 27, style: "on red"}},
	},
	{
		name:      "ansi_light",
		theme:     "ansi_light",
		wantPlain: "def f(x):\n    return x + 1\n",
		wantStyle: "none",
		wantSpans: []syntaxTestSpan{{start: 0, end: 3, style: "blue"}, {start: 3, end: 4, style: "white"}, {start: 4, end: 5, style: "green"}, {start: 9, end: 10, style: "white"}, {start: 14, end: 20, style: "blue"}, {start: 25, end: 26, style: "blue"}, {start: 26, end: 27, style: "white"}},
	},
	{
		name:      "stylize_before",
		theme:     "monokai",
		stylize:   []syntaxTestRange{{start: [2]int{2, 4}, end: [2]int{2, 10}, style: "bold", before: true}, {start: [2]int{1, 0}, end: [2]int{1, 3}, style: "underline", before: false}},
		wantPlain: "def f(x):\n    return x + 1\n",
		wantStyle: "on #272822",
		wantSpans: []syntaxTestSpan{{start: 14, end: 20, style: "bold"}, {start: 0, end: 3, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 3, end: 4, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 4, end: 5, style: "not bold not italic not underline #a6e22e on #272822"}, {start: 5, end: 6, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 6, end: 7, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 7, end: 8, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 8, end: 9, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 9, end: 10, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 10, end: 14, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 14, end: 20, style: "not bold not italic not underline #66d9ef on #272822"}, {start: 20, end: 21, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 21, end: 22, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 22, end: 23, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 23, end: 24, style: "not bold not italic not underline #ff4689 on #272822"}, {start: 24, end: 25, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 25, end: 26, style: "not bold not italic not underline #ae81ff on #272822"}, {start: 26, end: 27, style: "not bold not italic not underline #f8f8f2 on #272822"}, {start: 0, end: 3, style: "underline"}},
	},
}

var syntaxLexerCases = []syntaxLexerCase{
	{
		name:  "python",
		lexer: "python",
		code: "#!/usr/bin/env python3\n" +
			"# comment\n" +
			"\"\"\"doc\"\"\"\n" +
			"import os\n" +
			"@dec(1)\n" +
			"class Foo(Bar):\n" +
			"    x = 0xFF + 1_000 - 3.14e-2j\n" +
			"    async def m(self, *a, **k) -> str:\n" +
			"        s = f\"{self.x!r:>10}\"\n" +
			"        return [i for i in range(10) if i is not None]\n",
		want: "Token.Comment.Hashbang\x00#!/usr/bin/env python3\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Single\x00# comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Literal.String.Doc\x00\"\"\"doc\"\"\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Namespace\x00import\x00Token.Text.Whitespace\x00 \x00Token.Name.Namespace\x00os\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Decorator\x00@dec\x00Token.Punctuation\x00(\x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00class\x00Token.Text.Whitespace\x00 \x00Token.Name.Class\x00Foo\x00Token.Punctuation\x00(\x00Token.Name\x00Bar\x00Token.Punctuation\x00)\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00    \x00Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Hex\x000xFF\x00Token.Text\x00 \x00Token.Operator\x00+\x00Token.T" +
			"ext\x00 \x00Token.Literal.Number.Integer\x001_000\x00Token.Text\x00 \x00Token.Operator\x00-\x00Token.Text\x00 \x00Token.Literal.Number.Float\x003.14e-2\x00Token.Name\x00j\x00Token.Te" +
			"xt.Whitespace\x00\n" +
			"\x00Token.Text\x00    \x00Token.Keyword\x00async\x00Token.Text\x00 \x00Token.Keyword\x00def\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00m\x00Token.Punctuation\x00(\x00Token." +
			"Name.Builtin.Pseudo\x00self\x00Token.Punctuation\x00,\x00Token.Text\x00 \x00Token.Operator\x00*\x00Token.Name\x00a\x00Token.Punctuation\x00,\x00Token.Text\x00 \x00Token.Operator\x00*\x00To" +
			"ken.Operator\x00*\x00Token.Name\x00k\x00Token.Punctuation\x00)\x00Token.Text\x00 \x00Token.Operator\x00-\x00Token.Operator\x00>\x00Token.Text\x00 \x00Token.Name.Builtin\x00str\x00Token.Pun" +
			"ctuation\x00:\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00        \x00Token.Name\x00s\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.String.Affix\x00f\x00Token.Literal.String.Double\x00\"\x00Toke" +
			"n.Literal.String.Interpol\x00{\x00Token.Name.Builtin.Pseudo\x00self\x00Token.Operator\x00.\x00Token.Name\x00x\x00Token.Literal.String.Interpol\x00!r:\x00Token.Literal.Str" +
			"ing.Double\x00>10\x00Token.Literal.String.Interpol\x00}\x00Token.Literal.String.Double\x00\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00        \x00Token.Keyword\x00return\x00Token.Text\x00 \x00Token.Punctuation\x00[\x00Token.Name\x00i\x00Token.Text\x00 \x00Token.Keyword\x00for\x00Token.Text\x00 \x00Token.Na" +
			"me\x00i\x00Token.Text\x00 \x00Token.Operator.Word\x00in\x00Token.Text\x00 \x00Token.Name.Builtin\x00range\x00Token.Punctuation\x00(\x00Token.Literal.Number.Integer\x0010\x00Token.Pun" +
			"ctuation\x00)\x00Token.Text\x00 \x00Token.Keyword\x00if\x00Token.Text\x00 \x00Token.Name\x00i\x00Token.Text\x00 \x00Token.Operator.Word\x00is\x00Token.Text\x00 \x00Token.Operator.Word\x00not\x00" +
			"Token.Text\x00 \x00Token.Keyword.Constant\x00None\x00Token.Punctuation\x00]\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "go",
		lexer: "go",
		code: "// comment\n" +
			"package main\n" +
			"\n" +
			"import \"fmt\"\n" +
			"\n" +
			"type P struct {\n" +
			"\tX int `json:\"x\"`\n" +
			"}\n" +
			"\n" +
			"func (p *P) Move(dx int) (int, error) {\n" +
			"\tconst pi = 3.14\n" +
			"\tb := []byte(`raw`)\n" +
			"\tgo func() { fmt.Println(\"hi\", 'a', 0x1F) }()\n" +
			"\treturn 0, nil\n" +
			"}\n",
		want: "Token.Comment.Single\x00// comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Namespace\x00package\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00main\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Namespace\x00import\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00\"fmt\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00type\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00P\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00struct\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\t\x00Token.Name.Other\x00X\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00int\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00`json:\"x\"`\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00func\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00Token.Name.Other\x00p\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00*\x00Toke" +
			"n.Name.Other\x00P\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00Move\x00Token.Punctuation\x00(\x00Token.Name.Other\x00dx\x00Token.Text.Whitespa" +
			"ce\x00 \x00Token.Keyword.Type\x00int\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00Token.Keyword.Type\x00int\x00Token.Punctuation\x00,\x00Token" +
			".Text.Whitespace\x00 \x00Token.Keyword.Type\x00error\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\t\x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00pi\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00" +
			"=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x003.14\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\t\x00Token.Name.Other\x00b\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00:=\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Punc" +
			"tuation\x00]\x00Token.Keyword.Type\x00byte\x00Token.Punctuation\x00(\x00Token.Literal.String\x00`raw`\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\t\x00Token.Keyword\x00go\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00func\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Tok" +
			"en.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00fmt\x00Token.Punctuation\x00.\x00Token.Name.Other\x00Println\x00Token.Pun" +
			"ctuation\x00(\x00Token.Literal.String\x00\"hi\"\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Char\x00'a'\x00Token.Punctuation\x00,\x00Token.Tex" +
			"t.Whitespace\x00 \x00Token.Literal.Number.Hex\x000x1F\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Punctuation\x00(\x00Token.Punct" +
			"uation\x00)\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\t\x00Token.Keyword\x00return\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x000\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00nil\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "javascript",
		lexer: "javascript",
		code: "// comment\n" +
			"/* multi\n" +
			"   line */\n" +
			"const x = 42, u = `t ${x + 1} end`;\n" +
			"function foo(a, ...rest) {\n" +
			"  if (a === null) return /regex[a-z]+/g.test(s);\n" +
			"  const obj = {key: \"v\", m() {}};\n" +
			"  label: for (const y of [1, 2]) { if (y) continue label; }\n" +
			"}\n" +
			"class Bar extends Foo { static c = 0; #p = 1; }\n",
		want: "Token.Text\x00\x00Token.Comment.Single\x00// comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00/* multi\n" +
			"   line */\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00x\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 " +
			"\x00Token.Literal.Number.Float\x0042\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00u\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token" +
			".Text.Whitespace\x00 \x00Token.Literal.String.Backtick\x00`\x00Token.Literal.String.Backtick\x00t \x00Token.Literal.String.Interpol\x00${\x00Token.Name.Other\x00x\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001\x00Token.Literal.String.Interpol\x00}\x00Token.Literal.Stri" +
			"ng.Backtick\x00 end\x00Token.Literal.String.Backtick\x00`\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00function\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00foo\x00Token.Punctuation\x00(\x00Token.Name.Other\x00a\x00Token.Punctuation\x00,\x00" +
			"Token.Text.Whitespace\x00 \x00Token.Punctuation\x00...\x00Token.Name.Other\x00rest\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Te" +
			"xt.Whitespace\x00\n" +
			"  \x00Token.Keyword\x00if\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00Token.Name.Other\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00===\x00Token.Text.Whi" +
			"tespace\x00 \x00Token.Keyword.Constant\x00null\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00return\x00Token.Text.Whitespace\x00 \x00Token.Literal" +
			".String.Regex\x00/regex[a-z]+/g\x00Token.Punctuation\x00.\x00Token.Name.Other\x00test\x00Token.Punctuation\x00(\x00Token.Name.Other\x00s\x00Token.Punctuation\x00)\x00Token.Punc" +
			"tuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00obj\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespa" +
			"ce\x00 \x00Token.Punctuation\x00{\x00Token.Name.Other\x00key\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"v\"\x00Token.Punctuation\x00,\x00T" +
			"oken.Text.Whitespace\x00 \x00Token.Name.Other\x00m\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Punctuat" +
			"ion\x00}\x00Token.Punctuation\x00}\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Other\x00label\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00for\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00Token.Keywo" +
			"rd.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00y\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00of\x00Token.Text.Whitespace\x00 \x00Token.Punct" +
			"uation\x00[\x00Token.Literal.Number.Float\x001\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x002\x00Token.Punctuation\x00]\x00Token.Pun" +
			"ctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00if\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00" +
			"Token.Name.Other\x00y\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00continue\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00label\x00Token.P" +
			"unctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00class\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00Bar\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00extends\x00Token.Text.White" +
			"space\x00 \x00Token.Name.Other\x00Foo\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00static\x00Token.Text.Whitespace\x00" +
			" \x00Token.Name.Other\x00c\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x000\x00Token.Punctuation\x00;\x00Token" +
			".Text.Whitespace\x00 \x00Token.Name\x00#p\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001\x00Token.Punctua" +
			"tion\x00;\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "typescript",
		lexer: "typescript",
		code: "interface User { name: string; age?: number; }\n" +
			"type ID = string | number;\n" +
			"enum Color { Red, Green = \"green\" }\n" +
			"class Store<T extends object> {\n" +
			"  private items: T[] = [];\n" +
			"  get length(): number { return this.items.length; }\n" +
			"}\n" +
			"const greet = (u: User): string => `Hello ${u.name}`;\n",
		want: "Token.Keyword.Declaration\x00interface\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00User\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whi" +
			"tespace\x00 \x00Token.Name.Other\x00name\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00string\x00Token.Punctuation\x00;\x00Token.Text.Whitespace" +
			"\x00 \x00Token.Name.Other\x00age?\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00number\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Toke" +
			"n.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Reserved\x00type\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00ID\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00To" +
			"ken.Keyword.Type\x00string\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00|\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00number\x00Token.Punctuation\x00;\x00Token" +
			".Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00enum\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00Color\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whites" +
			"pace\x00 \x00Token.Name.Other\x00Red\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00Green\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"green\"\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00class\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00Store\x00Token.Operator\x00<\x00Token.Name.Other\x00T\x00Token.Text.Whitespace\x00 \x00" +
			"Token.Keyword\x00extends\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00object\x00Token.Operator\x00>\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Tex" +
			"t.Whitespace\x00\n" +
			"  \x00Token.Keyword\x00private\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00items\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00T\x00Token." +
			"Punctuation\x00[\x00Token.Punctuation\x00]\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Punctuation\x00]\x00T" +
			"oken.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Other\x00get\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00length\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Token.Operator\x00:\x00Token.Text." +
			"Whitespace\x00 \x00Token.Keyword.Type\x00number\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00return\x00Token.Text.W" +
			"hitespace\x00 \x00Token.Keyword\x00this\x00Token.Punctuation\x00.\x00Token.Name.Other\x00items\x00Token.Punctuation\x00.\x00Token.Name.Other\x00length\x00Token.Punctuation\x00;\x00To" +
			"ken.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00greet\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespa" +
			"ce\x00 \x00Token.Punctuation\x00(\x00Token.Name.Other\x00u\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00User\x00Token.Punctuation\x00)\x00Token.Opera" +
			"tor\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00string\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00=>\x00Token.Text.Whitespace\x00 \x00Token.Literal.S" +
			"tring.Backtick\x00`\x00Token.Literal.String.Backtick\x00Hello \x00Token.Literal.String.Interpol\x00${\x00Token.Name.Other\x00u\x00Token.Punctuation\x00.\x00Token.Name.Oth" +
			"er\x00name\x00Token.Literal.String.Interpol\x00}\x00Token.Literal.String.Backtick\x00`\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "rust",
		lexer: "rust",
		code: "// comment\n" +
			"use std::fmt;\n" +
			"#[derive(Debug)]\n" +
			"struct Point { x: f64, y: i32 }\n" +
			"fn first<'a>(s: &'a str) -> &'a str { s }\n" +
			"fn main() {\n" +
			"    let r = r#\"raw \"string\"\"#;\n" +
			"    let r2 = br###\"raw \"## bytes\"###;\n" +
			"    let f = 1.5e-3 + 0x1F + 10u32;\n" +
			"    println!(\"{}\", r);\n" +
			"}\n",
		want: "Token.Comment.Single\x00// comment\n" +
			"\x00Token.Keyword\x00use\x00Token.Text.Whitespace\x00 \x00Token.Name\x00std\x00Token.Punctuation\x00::\x00Token.Name\x00fmt\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Preproc\x00#[\x00Token.Comment.Preproc\x00derive(Debug)\x00Token.Comment.Preproc\x00]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00struct\x00Token.Text.Whitespace\x00 \x00Token.Name.Class\x00Point\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Tok" +
			"en.Name\x00x\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00f64\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name\x00y\x00Token." +
			"Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00i32\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00fn\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00first\x00Token.Operator\x00<\x00Token.Operator\x00'\x00Token.Name.Attribute\x00a\x00Token.Operator\x00" +
			">\x00Token.Punctuation\x00(\x00Token.Name\x00s\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Pseudo\x00&\x00Token.Operator\x00'\x00Token.Name.Attribute\x00" +
			"a\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00str\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00->\x00Token.Text.Whitespace\x00 \x00To" +
			"ken.Keyword.Pseudo\x00&\x00Token.Operator\x00'\x00Token.Name.Attribute\x00a\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00str\x00Token.Text.Whitespace\x00 \x00Token.Pu" +
			"nctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Name\x00s\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00fn\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00main\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00r\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.String\x00r#\"raw \"string\"\"#\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00r2\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Tok" +
			"en.Text.Whitespace\x00 \x00Token.Literal.String\x00br###\"raw \"## bytes\"###\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00f\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001.5e-3\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number." +
			"Hex\x000x1F\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x0010\x00Token.Keyword\x00u32\x00Token.Punctuatio" +
			"n\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Name.Function.Magic\x00println!\x00Token.Punctuation\x00(\x00Token.Literal.String\x00\"\x00Token.Literal.String\x00{}\x00Token.Lite" +
			"ral.String\x00\"\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name\x00r\x00Token.Punctuation\x00)\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "bash",
		lexer: "bash",
		code: "#!/bin/bash\n" +
			"# comment\n" +
			"name=\"world\"\n" +
			"echo \"hello $name ${name:-x}\" | grep -q 'w.*d'\n" +
			"for i in 1 2; do echo $i; done\n" +
			"cat <<EOF\n" +
			"line $name\n" +
			"EOF\n" +
			"cat <<-'END'\n" +
			"\tliteral $name\n" +
			"\tEND\n",
		want: "Token.Comment.Hashbang\x00#!/bin/bash\n" +
			"\x00Token.Comment.Single\x00# comment\n" +
			"\x00Token.Name.Variable\x00name\x00Token.Operator\x00=\x00Token.Literal.String.Double\x00\"world\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Builtin\x00echo\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00hello \x00Token.Name.Variable\x00$name\x00" +
			"Token.Literal.String.Double\x00 \x00Token.Literal.String.Interpol\x00${\x00Token.Name.Variable\x00name\x00Token.Keyword\x00:-\x00Token.Name.Variable\x00x\x00Token.Literal" +
			".String.Interpol\x00}\x00Token.Literal.String.Double\x00\"\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00|\x00Token.Text.Whitespace\x00 \x00Token.Text\x00grep\x00Token.T" +
			"ext.Whitespace\x00 \x00Token.Text\x00-q\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Single\x00'w.*d'\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00for\x00Token.Text.Whitespace\x00 \x00Token.Text\x00i\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00in\x00Token.Text.Whitespace\x00 \x00Token.Literal.Numbe" +
			"r\x001\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number\x002\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00do\x00Token.Text.Whitespace\x00 \x00Toke" +
			"n.Name.Builtin\x00echo\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00$i\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00done\x00Token.Text" +
			".Whitespace\x00\n" +
			"\x00Token.Text\x00cat\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00<<EOF\n" +
			"line $name\n" +
			"EOF\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00cat\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00<<-'END'\n" +
			"\tliteral $name\n" +
			"\tEND\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "html",
		lexer: "html",
		code: "<!DOCTYPE html>\n" +
			"<!-- comment -->\n" +
			"<html lang=\"en\">\n" +
			"<head><style>body { color: red; }</style></head>\n" +
			"<body><a href=\"x?a=1&amp;b=2\">Hi</a>\n" +
			"<script>var x = 1;</script>\n" +
			"</body></html>\n",
		want: "Token.Comment.Preproc\x00<!DOCTYPE html>\x00Token.Text\x00\n" +
			"\x00Token.Comment.Multiline\x00<!-- comment -->\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00html\x00Token.Text\x00 \x00Token.Name.Attribute\x00lang\x00Token.Operator\x00=\x00Token.Literal.String\x00\"en\"\x00Token.Punctuation\x00>\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00head\x00Token.Punctuation\x00>\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00style\x00Token.Punctuation\x00>\x00Token.Name.Tag\x00bod" +
			"y\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00color\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token." +
			"Keyword.Constant\x00red\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Punctuation\x00<\x00Token.Punctuation\x00/\x00Token.Name.Tag\x00" +
			"style\x00Token.Punctuation\x00>\x00Token.Punctuation\x00<\x00Token.Punctuation\x00/\x00Token.Name.Tag\x00head\x00Token.Punctuation\x00>\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00body\x00Token.Punctuation\x00>\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00a\x00Token.Text\x00 \x00Token.Name.Attribute\x00href\x00Tok" +
			"en.Operator\x00=\x00Token.Literal.String\x00\"x?a=1&amp;b=2\"\x00Token.Punctuation\x00>\x00Token.Text\x00Hi\x00Token.Punctuation\x00<\x00Token.Punctuation\x00/\x00Token.Name.Tag\x00" +
			"a\x00Token.Punctuation\x00>\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00<\x00Token.Name.Tag\x00script\x00Token.Punctuation\x00>\x00Token.Keyword.Declaration\x00var\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00x\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001\x00Token.Punctuation\x00;\x00Token.Punctuation\x00<\x00Token.Punc" +
			"tuation\x00/\x00Token.Name.Tag\x00script\x00Token.Punctuation\x00>\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00<\x00Token.Punctuation\x00/\x00Token.Name.Tag\x00body\x00Token.Punctuation\x00>\x00Token.Punctuation\x00<\x00Token.Punctuation\x00/\x00Token.Name.Tag\x00html\x00Token.Punctuation\x00>\x00Token.Text\x00\n",
	},
	{
		name:  "css",
		lexer: "css",
		code: "/* comment */\n" +
			"body, .cls > a:hover {\n" +
			"  color: #fff;\n" +
			"  background: rgba(0, 0, 0, 0.5);\n" +
			"  margin: 10px 2em;\n" +
			"}\n" +
			"@media (max-width: 600px) { #id { display: none !important; } }\n",
		want: "Token.Comment\x00/* comment */\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Tag\x00body\x00Token.Operator\x00,\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00.\x00Token.Name.Class\x00cls\x00Token.Text.Whitespace\x00 \x00Token.Operato" +
			"r\x00>\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00a\x00Token.Punctuation\x00:\x00Token.Name.Decorator\x00hover\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Toke" +
			"n.Text.Whitespace\x00\n" +
			"  \x00Token.Keyword\x00color\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Hex\x00#fff\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Keyword\x00background\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Name.Builtin\x00rgba\x00Token.Punctuation\x00(\x00Token.Literal.Number.Int" +
			"eger\x000\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x000\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal." +
			"Number.Integer\x000\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x000.5\x00Token.Punctuation\x00)\x00Token.Punctuation\x00;\x00Token.Te" +
			"xt.Whitespace\x00\n" +
			"  \x00Token.Keyword\x00margin\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x0010\x00Token.Keyword.Type\x00px\x00Token.Text.Whitesp" +
			"ace\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Keyword.Type\x00em\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00@\x00Token.Keyword\x00media\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00(\x00Token.Name.Tag\x00max-width\x00Token.Operator\x00:\x00Token.Text.White" +
			"space\x00 \x00Token.Name.Tag\x00600px\x00Token.Operator\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00#\x00Token." +
			"Name.Namespace\x00id\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00display\x00Token.Punctuation\x00:\x00Token.Text.W" +
			"hitespace\x00 \x00Token.Keyword.Constant\x00none\x00Token.Text.Whitespace\x00 \x00Token.Comment.Preproc\x00!important\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 " +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "toml",
		lexer: "toml",
		code: "# comment\n" +
			"title = \"TOML Example\"\n" +
			"[owner]\n" +
			"name = 'Tom'\n" +
			"dob = 1979-05-27T07:32:00Z\n" +
			"nums = [1, 2.5, 0x1F]\n" +
			"flag = true\n" +
			"inline = { a = 1, b = \"x\" }\n" +
			"[[products]]\n",
		want: "Token.Comment.Single\x00# comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00title\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double" +
			"\x00TOML Example\x00Token.Literal.String.Double\x00\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00[\x00Token.Keyword\x00owner\x00Token.Keyword\x00]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00name\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Single\x00'\x00Token.Literal.String.Single\x00Tom'\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00dob\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Date\x001979-05-27T07:32:00Z\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00nums\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Literal.Number.Integer\x001\x00Token.P" +
			"unctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x002.5\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Hex\x000x1" +
			"F\x00Token.Punctuation\x00]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00flag\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00true\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00inline\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00 \x00Token.Name\x00a" +
			"\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00,\x00Token.Text.Whitespac" +
			"e\x00 \x00Token.Name\x00b\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Doub" +
			"le\x00x\x00Token.Literal.String.Double\x00\"\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00[[\x00Token.Keyword\x00products\x00Token.Keyword\x00]]\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "sql",
		lexer: "sql",
		code: "-- comment\n" +
			"SELECT id, name FROM users u\n" +
			"WHERE u.age >= 18 AND name LIKE 'A%'\n" +
			"ORDER BY created DESC; /* block */\n" +
			"CREATE TABLE t (id INTEGER PRIMARY KEY, amount DECIMAL(10, 2));\n" +
			"INSERT INTO t VALUES (1, 3.14), (2, NULL);\n",
		want: "Token.Comment.Single\x00-- comment\n" +
			"\x00Token.Keyword\x00SELECT\x00Token.Text.Whitespace\x00 \x00Token.Name\x00id\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name\x00name\x00Token.Text.Whitespac" +
			"e\x00 \x00Token.Keyword\x00FROM\x00Token.Text.Whitespace\x00 \x00Token.Name\x00users\x00Token.Text.Whitespace\x00 \x00Token.Name\x00u\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00WHERE\x00Token.Text.Whitespace\x00 \x00Token.Name\x00u\x00Token.Punctuation\x00.\x00Token.Name\x00age\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00>\x00Token." +
			"Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x0018\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00AND\x00Token.Text.Whitespace\x00 \x00Token.N" +
			"ame\x00name\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00LIKE\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Single\x00'A%'\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00ORDER\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00BY\x00Token.Text.Whitespace\x00 \x00Token.Name\x00created\x00Token.Text.Whitespace\x00 \x00Token.Keywo" +
			"rd\x00DESC\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Comment.Multiline\x00/*\x00Token.Comment.Multiline\x00 block \x00Token.Comment.Multiline\x00*/\x00To" +
			"ken.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00CREATE\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00TABLE\x00Token.Text.Whitespace\x00 \x00Token.Name\x00t\x00Token.Text.Whitespace\x00 \x00Token.Punctua" +
			"tion\x00(\x00Token.Name\x00id\x00Token.Text.Whitespace\x00 \x00Token.Name.Builtin\x00INTEGER\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00PRIMARY\x00Token.Text.Whitespace\x00" +
			" \x00Token.Keyword\x00KEY\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name\x00amount\x00Token.Text.Whitespace\x00 \x00Token.Name.Builtin\x00DECIMAL\x00Token.P" +
			"unctuation\x00(\x00Token.Literal.Number.Integer\x0010\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Punctuation\x00)\x00" +
			"Token.Punctuation\x00)\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00INSERT\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00INTO\x00Token.Text.Whitespace\x00 \x00Token.Name\x00t\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00" +
			"VALUES\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00(\x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal." +
			"Number.Integer\x003\x00Token.Punctuation\x00.\x00Token.Literal.Number.Integer\x0014\x00Token.Punctuation\x00)\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.P" +
			"unctuation\x00(\x00Token.Literal.Number.Integer\x002\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00NULL\x00Token.Punctuation\x00)\x00Token.Punctua" +
			"tion\x00;\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "java",
		lexer: "java",
		code: "package p;\n" +
			"import java.util.*;\n" +
			"/* comment */\n" +
			"@Deprecated\n" +
			"public class Main<T extends Number> {\n" +
			"    private static final int N = 0x1F;\n" +
			"    public static void main(String[] args) {\n" +
			"        String s = \"hi\\n\" + 'a';\n" +
			"        long l = 1_000L; double d = 2.5e-3; boolean b = true;\n" +
			"        System.out.println(s + l + d + b + null);\n" +
			"    }\n" +
			"}\n",
		want: "Token.Keyword.Namespace\x00package\x00Token.Text.Whitespace\x00 \x00Token.Name.Namespace\x00p\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Namespace\x00import\x00Token.Text.Whitespace\x00 \x00Token.Name.Namespace\x00java.util.*\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00/* comment */\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Decorator\x00@Deprecated\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00public\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00class\x00Token.Text\x00 \x00Token.Name.Class\x00Main\x00Token.Operator\x00" +
			"<\x00Token.Name\x00T\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00extends\x00Token.Text.Whitespace\x00 \x00Token.Name\x00Number\x00Token.Operator\x00>\x00Token.Te" +
			"xt.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00private\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00static\x00Token.Text.Whitespace" +
			"\x00 \x00Token.Keyword.Declaration\x00final\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00int\x00Token.Text.Whitespace\x00 \x00Token.Name\x00N\x00Token.Text.Whitespace" +
			"\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Hex\x000x1F\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00public\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Declaration\x00static\x00Token.Text.Whitespace\x00" +
			" \x00Token.Keyword.Type\x00void\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00main\x00Token.Punctuation\x00(\x00Token.Name\x00String\x00Token.Operator\x00[\x00Token.Oper" +
			"ator\x00]\x00Token.Text.Whitespace\x00 \x00Token.Name\x00args\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00        \x00Token.Name\x00String\x00Token.Text.Whitespace\x00 \x00Token.Name\x00s\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.W" +
			"hitespace\x00 \x00Token.Literal.String\x00\"\x00Token.Literal.String\x00hi\x00Token.Literal.String\x00\\\x00Token.Literal.String\x00n\x00Token.Literal.String\x00\"\x00Token.Text.W" +
			"hitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Char\x00'a'\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00        \x00Token.Keyword.Type\x00long\x00Token.Text.Whitespace\x00 \x00Token.Name\x00l\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token." +
			"Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x001_000L\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00double\x00Token.Text.White" +
			"space\x00 \x00Token.Name\x00d\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x002.5e-3\x00Token.Punctuation\x00;\x00" +
			"Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00boolean\x00Token.Text.Whitespace\x00 \x00Token.Name\x00b\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text." +
			"Whitespace\x00 \x00Token.Keyword.Constant\x00true\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00        \x00Token.Name\x00System\x00Token.Punctuation\x00.\x00Token.Name.Attribute\x00out\x00Token.Punctuation\x00.\x00Token.Name.Attribute\x00prin" +
			"tln\x00Token.Punctuation\x00(\x00Token.Name\x00s\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Name\x00l\x00Token.Text.Whitespace\x00 \x00T" +
			"oken.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Name\x00d\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Name\x00b\x00Token.Tex" +
			"t.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00null\x00Token.Punctuation\x00)\x00Token.Punctuation\x00;\x00Token.Text.White" +
			"space\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "markdown",
		lexer: "markdown",
		code: "# Title\n" +
			"\n" +
			"Some *em* and **strong** and `code` and [link](http://x.com).\n" +
			"\n" +
			"- item\n" +
			"> quote\n" +
			"\n" +
			"```python\n" +
			"x = 1\n" +
			"```\n" +
			"\n" +
			"    indented\n",
		want: "Token.Generic.Heading\x00# Title\x00Token.Text\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00Some\x00Token.Text\x00 \x00Token.Generic.Emph\x00*em*\x00Token.Text\x00 \x00Token.Text\x00and\x00Token.Text\x00 \x00Token.Generic.Strong\x00**strong**\x00Token.Text\x00 \x00" +
			"Token.Text\x00and\x00Token.Text\x00 \x00Token.Literal.String.Backtick\x00`code`\x00Token.Text\x00 \x00Token.Text\x00and\x00Token.Text\x00 \x00Token.Text\x00[\x00Token.Name.Tag\x00link\x00T" +
			"oken.Text\x00]\x00Token.Text\x00(\x00Token.Name.Attribute\x00http://x.com\x00Token.Text\x00)\x00Token.Text\x00.\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00-\x00Token.Text.Whitespace\x00 \x00Token.Text\x00item\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00> \x00Token.Generic.Emph\x00quote\n" +
			"\x00Token.Literal.String.Backtick\x00\n" +
			"```\x00Token.Literal.String.Backtick\x00python\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Literal.String.Backtick\x00```\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00 \x00Token.Text\x00 \x00Token.Text\x00 \x00Token.Text\x00 \x00Token.Text\x00indented\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "xml",
		lexer: "xml",
		code: "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" +
			"<!-- comment -->\n" +
			"<root attr=\"value\" ns:attr='x'>\n" +
			"  <child>text &amp; more</child>\n" +
			"  <![CDATA[raw <data>]]>\n" +
			"</root>\n",
		want: "Token.Comment.Preproc\x00<?xml version=\"1.0\" encoding=\"UTF-8\"?>\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00<!-- comment -->\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Tag\x00<root\x00Token.Text.Whitespace\x00 \x00Token.Name.Attribute\x00attr=\x00Token.Literal.String\x00\"value\"\x00Token.Text.Whitespace\x00 \x00Token.Name.Att" +
			"ribute\x00ns:attr=\x00Token.Literal.String\x00'x'\x00Token.Name.Tag\x00>\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Tag\x00<child\x00Token.Name.Tag\x00>\x00Token.Text\x00text\x00Token.Text.Whitespace\x00 \x00Token.Name.Entity\x00&amp;\x00Token.Text.Whitespace\x00 \x00Token.Text\x00more\x00Token.Name.Tag\x00</child>\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Comment.Preproc\x00<![CDATA[raw <data>]]>\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Tag\x00</root>\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "ini",
		lexer: "ini",
		code: "; comment\n" +
			"[section]\n" +
			"key = value\n" +
			"name=Tom\n" +
			"# hash comment\n" +
			"[other \"sub\"]\n" +
			"num = 42\n",
		want: "Token.Comment.Single\x00; comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00[section]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Attribute\x00key\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00value\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Attribute\x00name\x00Token.Operator\x00=\x00Token.Literal.String\x00Tom\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Single\x00# hash comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00[other \"sub\"]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name.Attribute\x00num\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x0042\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "diff",
		lexer: "diff",
		code: "diff --git a/f b/f\n" +
			"index 123..456 100644\n" +
			"--- a/f\n" +
			"+++ b/f\n" +
			"@@ -1,3 +1,3 @@\n" +
			" context\n" +
			"-old line\n" +
			"+new line\n",
		want: "Token.Generic.Heading\x00diff --git a/f b/f\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Heading\x00index 123..456 100644\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Deleted\x00--- a/f\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Inserted\x00+++ b/f\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Subheading\x00@@ -1,3 +1,3 @@\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00 \x00Token.Text\x00context\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Deleted\x00-old line\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Generic.Inserted\x00+new line\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "docker",
		lexer: "docker",
		code: "# comment\n" +
			"FROM golang:1.22 AS build\n" +
			"WORKDIR /src\n" +
			"ENV GOOS=linux \\\n" +
			"    GOARCH=amd64\n" +
			"COPY . .\n" +
			"RUN go build -o /app ./cmd/app\n" +
			"CMD [\"/app\"]\n",
		want: "Token.Comment\x00# comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00FROM\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00golang:1.22\x00Token.Text.Whitespace\x00 \x00Token.Keyword\x00AS\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00build\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00WORKDIR\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00/src\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00ENV\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00GOOS\x00Token.Operator\x00=\x00Token.Text\x00linux\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Escape\x00\\\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Name.Variable\x00GOARCH\x00Token.Operator\x00=\x00Token.Text\x00amd64\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00COPY\x00Token.Text.Whitespace\x00 \x00Token.Text\x00.\x00Token.Text.Whitespace\x00 \x00Token.Text\x00.\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00RUN\x00Token.Text.Whitespace\x00 \x00Token.Text\x00go\x00Token.Text.Whitespace\x00 \x00Token.Text\x00build\x00Token.Text.Whitespace\x00 \x00Token.Text\x00-o\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Text\x00/app\x00Token.Text.Whitespace\x00 \x00Token.Text\x00./cmd/app\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword\x00CMD\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Literal.String.Double\x00\"/app\"\x00Token.Punctuation\x00]\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "powershell",
		lexer: "powershell",
		code: "# comment\n" +
			"<# block #>\n" +
			"param([string]$Name = \"World\")\n" +
			"$items = @(1, 2, 3)\n" +
			"foreach ($i in $items) {\n" +
			"    Write-Host \"Hello $Name $($i + 1)\"\n" +
			"}\n" +
			"Get-ChildItem -Path C:\\Temp -Filter *.log\n" +
			"$hash = @{ a = 1; b = $true }\n",
		want: "Token.Comment\x00# comment\x00Token.Text\x00\n" +
			"\x00Token.Comment.Multiline\x00<#\x00Token.Comment.Multiline\x00 block \x00Token.Comment.Multiline\x00#>\x00Token.Text\x00\n" +
			"\x00Token.Keyword\x00param\x00Token.Punctuation\x00(\x00Token.Name.Constant\x00[string]\x00Token.Name.Variable\x00$Name\x00Token.Text\x00 \x00Token.Punctuation\x00=\x00Token.Text\x00" +
			" \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00World\x00Token.Literal.String.Double\x00\"\x00Token.Punctuation\x00)\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$items\x00Token.Text\x00 \x00Token.Punctuation\x00=\x00Token.Text\x00 \x00Token.Punctuation\x00@\x00Token.Punctuation\x00(\x00Token.Name\x001\x00Token.Punctua" +
			"tion\x00,\x00Token.Text\x00 \x00Token.Name\x002\x00Token.Punctuation\x00,\x00Token.Text\x00 \x00Token.Name\x003\x00Token.Punctuation\x00)\x00Token.Text\x00\n" +
			"\x00Token.Keyword\x00foreach\x00Token.Text\x00 \x00Token.Punctuation\x00(\x00Token.Name.Variable\x00$i\x00Token.Text\x00 \x00Token.Keyword\x00in\x00Token.Text\x00 \x00Token.Name.Variabl" +
			"e\x00$items\x00Token.Punctuation\x00)\x00Token.Text\x00 \x00Token.Punctuation\x00{\x00Token.Text\x00\n" +
			"    \x00Token.Name.Builtin\x00Write-Host\x00Token.Text\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00Hello \x00Token.Literal.String.Double" +
			"\x00$\x00Token.Literal.String.Double\x00Name \x00Token.Punctuation\x00$(\x00Token.Name.Variable\x00$i\x00Token.Text\x00 \x00Token.Punctuation\x00+\x00Token.Text\x00 \x00Token.Name\x001\x00" +
			"Token.Punctuation\x00)\x00Token.Literal.String.Double\x00\"\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text\x00\n" +
			"\x00Token.Name.Builtin\x00Get-ChildItem\x00Token.Text\x00 \x00Token.Name\x00-Path\x00Token.Text\x00 \x00Token.Name\x00C\x00Token.Punctuation\x00:\x00Token.Punctuation\x00\\\x00Token.Name" +
			"\x00Temp\x00Token.Text\x00 \x00Token.Name\x00-Filter\x00Token.Text\x00 \x00Token.Punctuation\x00*\x00Token.Punctuation\x00.\x00Token.Name\x00log\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$hash\x00Token.Text\x00 \x00Token.Punctuation\x00=\x00Token.Text\x00 \x00Token.Punctuation\x00@\x00Token.Punctuation\x00{\x00Token.Text\x00 \x00Token.Name\x00a\x00T" +
			"oken.Text\x00 \x00Token.Punctuation\x00=\x00Token.Text\x00 \x00Token.Name\x001\x00Token.Punctuation\x00;\x00Token.Text\x00 \x00Token.Name\x00b\x00Token.Text\x00 \x00Token.Punctuation\x00=\x00Tok" +
			"en.Text\x00 \x00Token.Name.Variable\x00$true\x00Token.Text\x00 \x00Token.Punctuation\x00}\x00Token.Text\x00\n",
	},
	{
		name:  "lua",
		lexer: "lua",
		code: "-- comment\n" +
			"--[==[ long\n" +
			"comment ]==]\n" +
			"local s = [=[long string]=]\n" +
			"function add(a, b)\n" +
			"    return a + b, \"x\", 'y'\n" +
			"end\n" +
			"local n = 0xFF + 3.14 - 2\n" +
			"if n ~= nil and not false then print(add(1, 2)) end\n",
		want: "Token.Comment.Single\x00-- comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00--[==[ long\n" +
			"comment ]==]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00local\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00s\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespac" +
			"e\x00 \x00Token.Literal.String\x00[=[long string]=]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Reserved\x00function\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00add\x00Token.Punctuation\x00(\x00Token.Name.Variable\x00a\x00Token.Punctuation" +
			"\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00b\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00\n" +
			"    \x00Token.Keyword.Reserved\x00return\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitesp" +
			"ace\x00 \x00Token.Name.Variable\x00b\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00x\x00Token.Li" +
			"teral.String.Double\x00\"\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Single\x00'\x00Token.Literal.String.Single\x00y\x00Token.Literal." +
			"String.Single\x00'\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Reserved\x00end\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00local\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00n\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespac" +
			"e\x00 \x00Token.Literal.Number.Hex\x000xFF\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x003.14\x00Token.Tex" +
			"t.Whitespace\x00 \x00Token.Operator\x00-\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Reserved\x00if\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00n\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00~=\x00Token.Text.Whitespace\x00 \x00T" +
			"oken.Keyword.Constant\x00nil\x00Token.Text.Whitespace\x00 \x00Token.Operator.Word\x00and\x00Token.Text.Whitespace\x00 \x00Token.Operator.Word\x00not\x00Token.Text.Whitesp" +
			"ace\x00 \x00Token.Keyword.Constant\x00false\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Reserved\x00then\x00Token.Text.Whitespace\x00 \x00Token.Name.Builtin\x00print\x00Toke" +
			"n.Punctuation\x00(\x00Token.Name.Function\x00add\x00Token.Punctuation\x00(\x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token" +
			".Literal.Number.Integer\x002\x00Token.Punctuation\x00))\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Reserved\x00end\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "php",
		lexer: "php",
		code: "<?php\n" +
			"// comment\n" +
			"namespace App;\n" +
			"class Foo extends Bar {\n" +
			"    public function greet($name) {\n" +
			"        $x = strlen($name) + 42;\n" +
			"        return \"Hello $name\" . strtoupper($name);\n" +
			"    }\n" +
			"}\n" +
			"$text = <<<EOT\n" +
			"heredoc $name\n" +
			"EOT;\n" +
			"$now = <<<'NOW'\n" +
			"raw $name\n" +
			"NOW;\n" +
			"?>\n",
		want: "Token.Comment.Preproc\x00<?php\x00Token.Text\x00\n" +
			"\x00Token.Comment.Single\x00// comment\n" +
			"\x00Token.Keyword\x00namespace\x00Token.Text\x00 \x00Token.Name.Other\x00App\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"\x00Token.Keyword\x00class\x00Token.Text\x00 \x00Token.Name.Class\x00Foo\x00Token.Text\x00 \x00Token.Keyword\x00extends\x00Token.Text\x00 \x00Token.Name.Other\x00Bar\x00Token.Text\x00 \x00Token.Punctuation\x00{\x00Token.Text\x00\n" +
			"    \x00Token.Keyword\x00public\x00Token.Text\x00 \x00Token.Keyword\x00function\x00Token.Text\x00 \x00Token.Name.Function\x00greet\x00Token.Punctuation\x00(\x00Token.Name.Variable" +
			"\x00$name\x00Token.Punctuation\x00)\x00Token.Text\x00 \x00Token.Punctuation\x00{\x00Token.Text\x00\n" +
			"        \x00Token.Name.Variable\x00$x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Name.Builtin\x00strlen\x00Token.Punctuation\x00(\x00Token.Name.Variable" +
			"\x00$name\x00Token.Punctuation\x00)\x00Token.Text\x00 \x00Token.Operator\x00+\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x0042\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"        \x00Token.Keyword\x00return\x00Token.Text\x00 \x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00Hello \x00Token.Literal.String.Interpol\x00$n" +
			"ame\x00Token.Literal.String.Double\x00\"\x00Token.Text\x00 \x00Token.Operator\x00.\x00Token.Text\x00 \x00Token.Name.Builtin\x00strtoupper\x00Token.Punctuation\x00(\x00Token.Name.Va" +
			"riable\x00$name\x00Token.Punctuation\x00);\x00Token.Text\x00\n" +
			"    \x00Token.Punctuation\x00}\x00Token.Text\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$text\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.String\x00<<<\x00Token.Literal.String.Delimiter\x00EOT\x00Token.Literal.String\x00\n" +
			"heredoc $name\n" +
			"\x00Token.Literal.String.Delimiter\x00EOT\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$now\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.String\x00<<<\x00Token.Literal.String\x00'\x00Token.Literal.String.Delimiter\x00NOW\x00Token.Literal.String\x00'\n" +
			"raw $name\n" +
			"\x00Token.Literal.String.Delimiter\x00NOW\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"\x00Token.Comment.Preproc\x00?>\x00Token.Other\x00\n",
	},
	{
		name:  "json",
		lexer: "json",
		code:  "{\"name\": \"rich\", \"count\": 3, \"ratio\": -1.5e2, \"ok\": true, \"nil\": null, \"list\": [1, \"a\\nb\"]}\n",
		want: "Token.Punctuation\x00{\x00Token.Name.Tag\x00\"name\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"rich\"\x00Token.Punctuation\x00," +
			"\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"count\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x003\x00Token.Punctuation" +
			"\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"ratio\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x00-1.5e2\x00Token.Punctu" +
			"ation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"ok\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00true\x00Token.Punctuatio" +
			"n\x00,\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"nil\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00null\x00Token.Punctuation\x00," +
			"\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"list\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Literal.Number.Integer\x00" +
			"1\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"a\\nb\"\x00Token.Punctuation\x00]}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "text",
		lexer: "text",
		code: "plain text\n" +
			"second line\t\n",
		want: "Token.Text\x00plain text\n" +
			"second line\t\n",
	},
	{
		name:  "rust_raw_hashes",
		lexer: "rust",
		code: "fn main() {\n" +
			"    let a = r###\"a \"## b\"###;\n" +
			"    let b = br#\"x\"#;\n" +
			"    let c = 1.0e10 + 0.5 + 12.;\n" +
			"}\n",
		want: "Token.Keyword\x00fn\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00main\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.String\x00r###\"a \"## b\"###\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00b\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.String\x00br#\"x\"#\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00    \x00Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name\x00c\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Toke" +
			"n.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001.0e10\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number." +
			"Float\x000.5\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x0012.\x00Token.Punctuation\x00;\x00Token.Text.Whi" +
			"tespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "bash_heredoc_variants",
		lexer: "bash",
		code: "cat <<\"DOUBLE\"\n" +
			"x $HOME\n" +
			"DOUBLE\n" +
			"cat <<-PLAIN\n" +
			"\tbody\n" +
			"\tPLAIN\n",
		want: "Token.Text\x00cat\x00Token.Text.Whitespace\x00 \x00Token.Text\x00<\x00Token.Text\x00<\x00Token.Literal.String.Double\x00\"DOUBLE\"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00x\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00$HOME\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00DOUBLE\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text\x00cat\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00<<-PLAIN\n" +
			"\tbody\n" +
			"\tPLAIN\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "lua_long_brackets",
		lexer: "lua",
		code: "--[=[ level one ]=]\n" +
			"local a = [==[ str ]==]\n" +
			"local b = [[plain]]\n" +
			"--[[ level zero ]]\n",
		want: "Token.Comment.Multiline\x00--[=[ level one ]=]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00local\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespac" +
			"e\x00 \x00Token.Literal.String\x00[==[ str ]==]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00local\x00Token.Text.Whitespace\x00 \x00Token.Name.Variable\x00b\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00[[plain]]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00--[[ level zero ]]\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "php_heredoc_indent",
		lexer: "php",
		code: "<?php\n" +
			"$text = <<<EOT\n" +
			"    indented body\n" +
			"    EOT;\n" +
			"$now = <<<'NOW'\n" +
			"raw\n" +
			"NOW;\n" +
			"echo strlen(\"x\");\n",
		want: "Token.Comment.Preproc\x00<?php\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$text\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.String\x00<<<\x00Token.Literal.String.Delimiter\x00EOT\x00Token.Literal.String\x00\n" +
			"    indented body\n" +
			"    \x00Token.Literal.String.Delimiter\x00EOT\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"\x00Token.Name.Variable\x00$now\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.String\x00<<<\x00Token.Literal.String\x00'\x00Token.Literal.String.Delimiter\x00NOW\x00Token.Literal.String\x00'\n" +
			"raw\n" +
			"\x00Token.Literal.String.Delimiter\x00NOW\x00Token.Punctuation\x00;\x00Token.Text\x00\n" +
			"\x00Token.Keyword\x00echo\x00Token.Text\x00 \x00Token.Name.Builtin\x00strlen\x00Token.Punctuation\x00(\x00Token.Literal.String.Double\x00\"\x00Token.Literal.String.Double\x00x\x00T" +
			"oken.Literal.String.Double\x00\"\x00Token.Punctuation\x00);\x00Token.Text\x00\n",
	},
	{
		name:  "markdown_fence_variants",
		lexer: "markdown",
		code: "```\n" +
			"plain\n" +
			"```\n" +
			"```go\n" +
			"var x = 1\n" +
			"```\n" +
			"```nosuchlang\n" +
			"foo bar\n" +
			"```\n",
		want: "Token.Literal.String.Backtick\x00```\n" +
			"plain\n" +
			"```\n" +
			"\x00Token.Literal.String.Backtick\x00```\x00Token.Literal.String.Backtick\x00go\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00var\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00x\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Literal.String.Backtick\x00```\n" +
			"\x00Token.Literal.String.Backtick\x00```\x00Token.Literal.String.Backtick\x00nosuchlang\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Literal.String\x00foo bar\n" +
			"\x00Token.Literal.String.Backtick\x00```\n",
	},
	{
		name:  "javascript_template_regex",
		lexer: "javascript",
		code: "const a = `x ${`y ${1 + 2}`} z`;\n" +
			"const b = /a\\/b[/]+/gi;\n" +
			"const c = a / 2 / 3;\n",
		want: "Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00" +
			"Token.Literal.String.Backtick\x00`\x00Token.Literal.String.Backtick\x00x \x00Token.Literal.String.Interpol\x00${\x00Token.Literal.String.Backtick\x00`\x00Token.Lite" +
			"ral.String.Backtick\x00y \x00Token.Literal.String.Interpol\x00${\x00Token.Literal.Number.Float\x001\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00+\x00Token.Text.Whi" +
			"tespace\x00 \x00Token.Literal.Number.Float\x002\x00Token.Literal.String.Interpol\x00}\x00Token.Literal.String.Backtick\x00`\x00Token.Literal.String.Interpol\x00}\x00Token" +
			".Literal.String.Backtick\x00 z\x00Token.Literal.String.Backtick\x00`\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00b\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 " +
			"\x00Token.Literal.String.Regex\x00/a\\/b[/]+/gi\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Keyword.Declaration\x00const\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00c\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 " +
			"\x00Token.Name.Other\x00a\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00/\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x002\x00Token.Text.Whitespace\x00 \x00To" +
			"ken.Operator\x00/\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x003\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "json_escapes",
		lexer: "json",
		code: "{\n" +
			"  \"esc\": \"a\\\"b\\\\c\\u00e9\",\n" +
			"  \"nums\": [0, -1, 1.0, 1e-5, 2E+3],\n" +
			"  \"empty\": {},\n" +
			"  \"arr\": []\n" +
			"}\n",
		want: "Token.Punctuation\x00{\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Tag\x00\"esc\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.String.Double\x00\"a\\\"b\\\\c\\u00e9\"\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Tag\x00\"nums\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[\x00Token.Literal.Number.Integer\x000\x00Token.Punctuation\x00,\x00" +
			"Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x00-1\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001.0\x00Token.Pun" +
			"ctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001e-5\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x002E" +
			"+3\x00Token.Punctuation\x00],\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Tag\x00\"empty\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{},\x00Token.Text.Whitespace\x00\n" +
			"  \x00Token.Name.Tag\x00\"arr\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00[]\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "json_comments_whitespace",
		lexer: "json",
		code: "// line comment\n" +
			"{\"a\": 1, /* block */ \"b\": [true, false, null]}\n" +
			"/* multi\n" +
			"line */\n",
		want: "Token.Comment.Single\x00// line comment\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Punctuation\x00{\x00Token.Name.Tag\x00\"a\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00,\x00Token" +
			".Text.Whitespace\x00 \x00Token.Comment.Multiline\x00/* block */\x00Token.Text.Whitespace\x00 \x00Token.Name.Tag\x00\"b\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00" +
			" \x00Token.Punctuation\x00[\x00Token.Keyword.Constant\x00true\x00Token.Punctuation\x00,\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00false\x00Token.Punctuation" +
			"\x00,\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Constant\x00null\x00Token.Punctuation\x00]}\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Comment.Multiline\x00/* multi\n" +
			"line */\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "json_invalid_tokens",
		lexer: "json",
		code:  "{\"unterminated: \"ok\", bad: 1, \"esc\": \"\\u12\", \"num\": 1., \".x\": 01}\n",
		want: "Token.Punctuation\x00{\x00Token.Literal.String.Double\x00\"unterminated: \"\x00Token.Error\x00o\x00Token.Error\x00k\x00Token.Literal.String.Double\x00\", bad: 1, \"\x00Token." +
			"Error\x00e\x00Token.Error\x00s\x00Token.Error\x00c\x00Token.Literal.String.Double\x00\": \"\x00Token.Error\x00\\\x00Token.Error\x00u\x00Token.Literal.Number.Integer\x0012\x00Token.Liter" +
			"al.String.Double\x00\", \"\x00Token.Keyword.Constant\x00nu\x00Token.Error\x00m\x00Token.Literal.String.Double\x00\": 1., \"\x00Token.Error\x00.\x00Token.Error\x00x\x00Token.Error\x00\"" +
			": 01}\n",
	},
	{
		name:  "json_escapes_more",
		lexer: "json",
		code:  "\"\\u00e9 \\t \\\" \\\\ \\/ \\b \\f \\r\"\n",
		want:  "Token.Literal.String.Double\x00\"\\u00e9 \\t \\\" \\\\ \\/ \\b \\f \\r\"\x00Token.Text.Whitespace\x00\n",
	},
}

var syntaxLexerOptionCases = []syntaxLexerOptionCase{
	{
		name:  "bom_crlf_s1_e1_t0",
		lexer: "python",
		code: "\ufeffx = 1\r\n" +
			"y = 2\r",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want: "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00y\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "bom_crlf_s1_e1_t4",
		lexer: "python",
		code: "\ufeffx = 1\r\n" +
			"y = 2\r",
		stripNL:  true,
		ensureNL: true,
		tabSize:  4,
		want: "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00y\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "bom_crlf_s1_e1_t8",
		lexer: "python",
		code: "\ufeffx = 1\r\n" +
			"y = 2\r",
		stripNL:  true,
		ensureNL: true,
		tabSize:  8,
		want: "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00y\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x002\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "lead_trail_s1_e1_t0",
		lexer: "python",
		code: "\n" +
			"\n" +
			"x = 1\n" +
			"\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "lead_trail_s1_e0_t0",
		lexer: "python",
		code: "\n" +
			"\n" +
			"x = 1\n" +
			"\n",
		stripNL:  true,
		ensureNL: false,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001",
	},
	{
		name:  "lead_trail_s0_e1_t0",
		lexer: "python",
		code: "\n" +
			"\n" +
			"x = 1\n" +
			"\n",
		stripNL:  false,
		ensureNL: true,
		tabSize:  0,
		want: "Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "lead_trail_s0_e0_t0",
		lexer: "python",
		code: "\n" +
			"\n" +
			"x = 1\n" +
			"\n",
		stripNL:  false,
		ensureNL: false,
		tabSize:  0,
		want: "Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "no_nl_s1_e1_t0",
		lexer:    "python",
		code:     "x = 1",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "no_nl_s1_e0_t0",
		lexer:    "python",
		code:     "x = 1",
		stripNL:  true,
		ensureNL: false,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001",
	},
	{
		name:     "no_nl_s0_e1_t0",
		lexer:    "python",
		code:     "x = 1",
		stripNL:  false,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "no_nl_s0_e0_t0",
		lexer:    "python",
		code:     "x = 1",
		stripNL:  false,
		ensureNL: false,
		tabSize:  0,
		want:     "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001",
	},
	{
		name:     "tabs_s1_e1_t0",
		lexer:    "python",
		code:     "\tx\t=\t1\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text\x00\t\x00Token.Name\x00x\x00Token.Text\x00\t\x00Token.Operator\x00=\x00Token.Text\x00\t\x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "tabs_s1_e1_t4",
		lexer:    "python",
		code:     "\tx\t=\t1\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  4,
		want:     "Token.Text\x00    \x00Token.Name\x00x\x00Token.Text\x00   \x00Token.Operator\x00=\x00Token.Text\x00   \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "tabs_s1_e1_t8",
		lexer:    "python",
		code:     "\tx\t=\t1\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  8,
		want:     "Token.Text\x00        \x00Token.Name\x00x\x00Token.Text\x00       \x00Token.Operator\x00=\x00Token.Text\x00       \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "tabs_mid_s1_e1_t0",
		lexer:    "python",
		code:     "a\tbb\tccc\td\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Name\x00a\x00Token.Text\x00\t\x00Token.Name\x00bb\x00Token.Text\x00\t\x00Token.Name\x00ccc\x00Token.Text\x00\t\x00Token.Name\x00d\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "tabs_mid_s1_e1_t4",
		lexer:    "python",
		code:     "a\tbb\tccc\td\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  4,
		want:     "Token.Name\x00a\x00Token.Text\x00   \x00Token.Name\x00bb\x00Token.Text\x00  \x00Token.Name\x00ccc\x00Token.Text\x00 \x00Token.Name\x00d\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "tabs_mid_s1_e1_t8",
		lexer:    "python",
		code:     "a\tbb\tccc\td\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  8,
		want:     "Token.Name\x00a\x00Token.Text\x00       \x00Token.Name\x00bb\x00Token.Text\x00      \x00Token.Name\x00ccc\x00Token.Text\x00     \x00Token.Name\x00d\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "empty_s1_e1_t0",
		lexer:    "python",
		code:     "",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text.Whitespace\x00\n",
	},
	{
		name:     "empty_s1_e0_t0",
		lexer:    "python",
		code:     "",
		stripNL:  true,
		ensureNL: false,
		tabSize:  0,
		want:     "",
	},
	{
		name:     "empty_s0_e1_t0",
		lexer:    "python",
		code:     "",
		stripNL:  false,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text.Whitespace\x00\n",
	},
	{
		name:     "empty_s0_e0_t0",
		lexer:    "python",
		code:     "",
		stripNL:  false,
		ensureNL: false,
		tabSize:  0,
		want:     "",
	},
	{
		name:     "spaces_s1_e1_t0",
		lexer:    "python",
		code:     "   ",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text\x00   \x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "spaces_s1_e0_t0",
		lexer:    "python",
		code:     "   ",
		stripNL:  true,
		ensureNL: false,
		tabSize:  0,
		want:     "Token.Text\x00   ",
	},
	{
		name:     "spaces_s0_e1_t0",
		lexer:    "python",
		code:     "   ",
		stripNL:  false,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text\x00   \x00Token.Text.Whitespace\x00\n",
	},
	{
		name:     "spaces_s0_e0_t0",
		lexer:    "python",
		code:     "   ",
		stripNL:  false,
		ensureNL: false,
		tabSize:  0,
		want:     "Token.Text\x00   ",
	},
	{
		name:  "nl_only_s1_e1_t0",
		lexer: "python",
		code: "\n" +
			"\n",
		stripNL:  true,
		ensureNL: true,
		tabSize:  0,
		want:     "Token.Text.Whitespace\x00\n",
	},
	{
		name:  "nl_only_s1_e0_t0",
		lexer: "python",
		code: "\n" +
			"\n",
		stripNL:  true,
		ensureNL: false,
		tabSize:  0,
		want:     "",
	},
	{
		name:  "nl_only_s0_e1_t0",
		lexer: "python",
		code: "\n" +
			"\n",
		stripNL:  false,
		ensureNL: true,
		tabSize:  0,
		want: "Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "nl_only_s0_e0_t0",
		lexer: "python",
		code: "\n" +
			"\n",
		stripNL:  false,
		ensureNL: false,
		tabSize:  0,
		want: "Token.Text.Whitespace\x00\n" +
			"\x00Token.Text.Whitespace\x00\n",
	},
}

var syntaxLexerAliasCases = []syntaxLexerCase{
	{
		name:  "py",
		lexer: "py",
		code:  "x = 1\n",
		want:  "Token.Name\x00x\x00Token.Text\x00 \x00Token.Operator\x00=\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "js",
		lexer: "js",
		code:  "let x = 1;\n",
		want: "Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00x\x00Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00To" +
			"ken.Literal.Number.Float\x001\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "ts",
		lexer: "ts",
		code:  "let x: number = 1;\n",
		want: "Token.Keyword.Declaration\x00let\x00Token.Text.Whitespace\x00 \x00Token.Name.Other\x00x\x00Token.Operator\x00:\x00Token.Text.Whitespace\x00 \x00Token.Keyword.Type\x00number\x00" +
			"Token.Text.Whitespace\x00 \x00Token.Operator\x00=\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Float\x001\x00Token.Punctuation\x00;\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "rs",
		lexer: "rs",
		code:  "fn main() {}\n",
		want:  "Token.Keyword\x00fn\x00Token.Text.Whitespace\x00 \x00Token.Name.Function\x00main\x00Token.Punctuation\x00(\x00Token.Punctuation\x00)\x00Token.Text.Whitespace\x00 \x00Token.Punctuation\x00{\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "sh",
		lexer: "sh",
		code:  "echo hi\n",
		want:  "Token.Name.Builtin\x00echo\x00Token.Text.Whitespace\x00 \x00Token.Text\x00hi\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "shell",
		lexer: "shell",
		code:  "echo hi\n",
		want:  "Token.Name.Builtin\x00echo\x00Token.Text.Whitespace\x00 \x00Token.Text\x00hi\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "md",
		lexer: "md",
		code:  "# Hi\n",
		want:  "Token.Generic.Heading\x00# Hi\x00Token.Text\x00\n",
	},
	{
		name:  "php5",
		lexer: "php5",
		code:  "<?php echo 1;\n",
		want:  "Token.Comment.Preproc\x00<?php\x00Token.Text\x00 \x00Token.Keyword\x00echo\x00Token.Text\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00;\x00Token.Text\x00\n",
	},
	{
		name:  "ps1",
		lexer: "ps1",
		code:  "$x = 1\n",
		want:  "Token.Name.Variable\x00$x\x00Token.Text\x00 \x00Token.Punctuation\x00=\x00Token.Text\x00 \x00Token.Name\x001\x00Token.Text\x00\n",
	},
	{
		name:  "dockerfile",
		lexer: "dockerfile",
		code:  "FROM scratch\n",
		want:  "Token.Keyword\x00FROM\x00Token.Text.Whitespace\x00 \x00Token.Literal.String\x00scratch\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "json_object",
		lexer: "json-object",
		code:  "{\"a\": 1}\n",
		want:  "Token.Punctuation\x00{\x00Token.Name.Tag\x00\"a\"\x00Token.Punctuation\x00:\x00Token.Text.Whitespace\x00 \x00Token.Literal.Number.Integer\x001\x00Token.Punctuation\x00}\x00Token.Text.Whitespace\x00\n",
	},
	{
		name:  "gray",
		lexer: "text",
		code:  "hello\n",
		want:  "Token.Text\x00hello\n",
	},
}

var markdownRenderCases = []markdownRenderCase{
	{
		name: "document",
		markup: "Heading\n" +
			"=======\n" +
			"\n" +
			"Sub-heading\n" +
			"-----------\n" +
			"\n" +
			"### Heading\n" +
			"\n" +
			"#### H4 Heading\n" +
			"\n" +
			"##### H5 Heading\n" +
			"\n" +
			"###### H6 Heading\n" +
			"\n" +
			"\n" +
			"Paragraphs are separated\n" +
			"by a blank line.\n" +
			"\n" +
			"Two spaces at the end of a line\n" +
			"produces a line break.\n" +
			"\n" +
			"Text attributes _italic_,\n" +
			"**bold**, `monospace`.\n" +
			"\n" +
			"Horizontal rule:\n" +
			"\n" +
			"---\n" +
			"\n" +
			"Bullet list:\n" +
			"\n" +
			"  * apples\n" +
			"  * oranges\n" +
			"  * pears\n" +
			"\n" +
			"Numbered list:\n" +
			"\n" +
			"  1. lather\n" +
			"  2. rinse\n" +
			"  3. repeat\n" +
			"\n" +
			"An [example](http://example.com).\n" +
			"\n" +
			"> Markdown uses email-style > characters for blockquoting.\n" +
			">\n" +
			"> Lorem ipsum\n" +
			"\n" +
			"![progress](https://github.com/textualize/rich/raw/master/imgs/progress.gif)\n" +
			"\n" +
			"\n" +
			"```\n" +
			"a=1\n" +
			"```\n" +
			"\n" +
			"```python\n" +
			"import this\n" +
			"```\n" +
			"\n" +
			"```somelang\n" +
			"foobar\n" +
			"```\n" +
			"\n" +
			"    import this\n" +
			"\n" +
			"\n" +
			"1. List item\n" +
			"\n" +
			"       Code block\n",
		want: "                                              \x1b[1;4mHeading\x1b[0m                                               \n" +
			"\n" +
			"\x1b[4;35mSub-heading\x1b[0m                                                                                         \n" +
			"\n" +
			"\x1b[1;35mHeading\x1b[0m                                                                                             \n" +
			"\n" +
			"\x1b[3;35mH4 Heading\x1b[0m                                                                                          \n" +
			"\n" +
			"\x1b[3mH5 Heading\x1b[0m                                                                                          \n" +
			"\n" +
			"\x1b[2mH6 Heading\x1b[0m                                                                                          \n" +
			"\n" +
			"Paragraphs are separated by a blank line.                                                           \n" +
			"\n" +
			"Two spaces at the end of a line produces a line break.                                              \n" +
			"\n" +
			"Text attributes \x1b[3mitalic\x1b[0m, \x1b[1mbold\x1b[0m, \x1b[1;36;40mmonospace\x1b[0m.                                                            \n" +
			"\n" +
			"Horizontal rule:                                                                                    \n" +
			"\n" +
			"\x1b[2m----------------------------------------------------------------------------------------------------\x1b[0m\n" +
			"\n" +
			"Bullet list:                                                                                        \n" +
			"\n" +
			"\x1b[1m • \x1b[0mapples                                                                                           \n" +
			"\x1b[1m • \x1b[0moranges                                                                                          \n" +
			"\x1b[1m • \x1b[0mpears                                                                                            \n" +
			"\n" +
			"Numbered list:                                                                                      \n" +
			"\n" +
			"\x1b[36m 1 \x1b[0mlather                                                                                           \n" +
			"\x1b[36m 2 \x1b[0mrinse                                                                                            \n" +
			"\x1b[36m 3 \x1b[0mrepeat                                                                                           \n" +
			"\n" +
			"An \x1b]8;id=0;foo\x1b\\\x1b[4;34mexample\x1b[0m\x1b]8;;\x1b\\.                                                                                         \n" +
			"\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35mMarkdown uses email-style > characters for blockquoting.\x1b[0m\x1b[35m                                        \x1b[0m\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35mLorem ipsum\x1b[0m\x1b[35m                                                                                     \x1b[0m\n" +
			"\n" +
			"🌆 \x1b]8;id=0;foo\x1b\\progress\x1b]8;;\x1b\\                                                                                         \n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34ma=1\x1b[0m\x1b[48;2;39;40;34m                                                                                               \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34mimport\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mthis\x1b[" +
			"0m\x1b[48;2;39;40;34m                                                                                       \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mfoobar\x1b[0m\x1b[48;2;39;40;34m                                                                                            \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mimport this\x1b[0m\x1b[48;2;39;40;34m                                                                                       \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[36m 1 \x1b[0mList item                                                                                        \n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m                                                                                                 \x1b[0m\n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mCode block\x1b[0m\x1b[48;2;39;40;34m                                            " +
			"                                         \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m                                                                                                 \x1b[0m\n",
	},
	{
		name:            "inline_code",
		markup:          "inline `import this` code",
		inlineCodeLexer: "python",
		inlineCodeTheme: "emacs",
		want: "inline \x1b[1;38;2;170;34;255;48;2;248;248;248mimport\x1b[0m\x1b[38;2;187;187;187;48;2;248;248;248m \x1b[0m\x1b[1;38;2;0;0;255;48;2;248;248;248mthis\x1b[0m co" +
			"de                                                                             \n",
	},
	{
		name: "table1",
		markup: "| Year |                      Title                       | Director          |  Box Office (USD) |\n" +
			"|------|:------------------------------------------------:|:------------------|------------------:|\n" +
			"| 1982 |            *E.T. the Extra-Terrestrial*          | Steven Spielberg  |    $792.9 million |\n" +
			"| 1980 |  Star Wars: Episode V – The Empire Strikes Back  | Irvin Kershner    |    $538.4 million |\n" +
			"| 1983 |    Star Wars: Episode VI – Return of the Jedi    | Richard Marquand  |    $475.1 million |\n" +
			"| 1981 |             Raiders of the Lost Ark              | Steven Spielberg  |    $389.9 million |\n" +
			"| 1984 |       Indiana Jones and the Temple of Doom       | Steven Spielberg  |    $333.1 million |\n",
		want: "\n" +
			"\x1b[36m                                                                                          \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mYear\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[1m                    \x1b[0m\x1b[36mTitle\x1b[0m\x1b[1m                     \x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mDir" +
			"ector\x1b[0m\x1b[1m        \x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mBox Office (USD)\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ──────────────────────────────────────────────────────────────────────────────────────── \x1b[0m\n" +
			"\x1b[36m \x1b[0m1982 \x1b[36m \x1b[0m          \x1b[3mE.T. the Extra-Terrestrial\x1b[0m           \x1b[36m \x1b[0mSteven Spielberg \x1b[36m \x1b[0m  $792.9 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m1980 \x1b[36m \x1b[0mStar Wars: Episode V – The Empire Strikes Back \x1b[36m \x1b[0mIrvin Kershner   \x1b[36m \x1b[0m  $538.4 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m1983 \x1b[36m \x1b[0m  Star Wars: Episode VI – Return of the Jedi   \x1b[36m \x1b[0mRichard Marquand \x1b[36m \x1b[0m  $475.1 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m1981 \x1b[36m \x1b[0m           Raiders of the Lost Ark             \x1b[36m \x1b[0mSteven Spielberg \x1b[36m \x1b[0m  $389.9 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m1984 \x1b[36m \x1b[0m     Indiana Jones and the Temple of Doom      \x1b[36m \x1b[0mSteven Spielberg \x1b[36m \x1b[0m  $333.1 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m                                                                                          \x1b[0m\n",
	},
	{
		name: "table2",
		markup: "| Year | This **column** displays _the_ movie _title_ ~~description~~ | Director          |  Box Office (USD) |\n" +
			"|------|:----------------------------------------------------------:|:------------------|------------------:|\n" +
			"| 1982 | *E.T. the Extra-Terrestrial* ([Wikipedia article](https://en.wikipedia.org/wiki/E.T._the_Extra-Terrestrial)) | Steven Spielberg  |    $792.9 million |\n" +
			"| 1980 |  Star Wars: Episode V – The *Empire* **Strikes** ~~Back~~  | Irvin Kershner    |    $538.4 million |\n",
		want: "\n" +
			"\x1b[36m                                                                                            \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mYear\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mThis \x1b[0m\x1b[36mcolumn\x1b[0m\x1b[36m displays \x1b[0m\x1b[3;36mthe\x1b[0m\x1b[36m movie \x1b[0m\x1b[3;36mtitle\x1b[0m\x1b[36" +
			"m \x1b[0m\x1b[9;36mdescription\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mDirector\x1b[0m\x1b[1m        \x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mBox Office (USD)\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ────────────────────────────────────────────────────────────────────────────────────────── \x1b[0m\n" +
			"\x1b[36m \x1b[0m1982 \x1b[36m \x1b[0m \x1b[3mE.T. the Extra-Terrestrial\x1b[0m (\x1b]8;id=0;foo\x1b\\\x1b[4;34mWikipedia article\x1b[0m\x1b]8;;\x1b\\)  \x1b[36m \x1b[0mSteven Spielberg \x1b[36m \x1b[0m  $792.9 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m1980 \x1b[36m \x1b[0m Star Wars: Episode V – The \x1b[3mEmpire\x1b[0m \x1b[1mStrikes\x1b[0m \x1b[9mBack\x1b[0m  \x1b[36m \x1b[0mIrvin Kershner   \x1b[36m \x1b[0m  $538.4 million\x1b[36m \x1b[0m\n" +
			"\x1b[36m                                                                                            \x1b[0m\n",
	},
	{
		name: "table3",
		markup: "| left | center | right |\n" +
			"| :- | :-: | -: |\n" +
			"| This is a long row | because it contains | a fairly long sentence. |\n" +
			"| a*b* _c_ ~~d~~ e | a*b* _c_ ~~d~~ e | a*b* _c_ ~~d~~ e |",
		want: "\n" +
			"\x1b[36m                                                                  \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mleft\x1b[0m\x1b[1m              \x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[1m      \x1b[0m\x1b[36mcenter\x1b[0m\x1b[1m       \x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[1m                  \x1b[0m\x1b[36mright\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ──────────────────────────────────────────────────────────────── \x1b[0m\n" +
			"\x1b[36m \x1b[0mThis is a long row \x1b[36m \x1b[0mbecause it contains \x1b[36m \x1b[0ma fairly long sentence.\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0ma\x1b[3mb\x1b[0m \x1b[3mc\x1b[0m \x1b[9md\x1b[0m e           \x1b[36m \x1b[0m     a\x1b[3mb\x1b[0m \x1b[3mc\x1b[0m \x1b[9md\x1b[0m e       \x1b[36m \x1b[0m               a\x1b[3mb\x1b[0m \x1b[3mc\x1b[0m \x1b[9md\x1b[0m e\x1b[36m \x1b[0m\n" +
			"\x1b[36m                                                                  \x1b[0m\n",
	},
	{
		name: "table4",
		markup: "| Simple | Table |\n" +
			"| ------ | ----- ",
		want: "\n" +
			"\x1b[36m               \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mSimple\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mTable\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ───────────── \x1b[0m\n" +
			"\x1b[36m               \x1b[0m\n",
	},
	{
		name: "table5",
		markup: "| First Header  |               |\n" +
			"| ------------- | ------------- |\n" +
			"| Content Cell  | Content Cell  |\n" +
			"|               | Content Cell  |\n",
		want: "\n" +
			"\x1b[36m                            \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mFirst Header\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[1m            \x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ────────────────────────── \x1b[0m\n" +
			"\x1b[36m \x1b[0mContent Cell \x1b[36m \x1b[0mContent Cell\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m             \x1b[36m \x1b[0mContent Cell\x1b[36m \x1b[0m\n" +
			"\x1b[36m                            \x1b[0m\n",
	},
	{
		name: "table_inline_code",
		markup: "| Col |\n" +
			"|---|\n" +
			"| `print('hello');` |\n",
		inlineCodeLexer: "python",
		inlineCodeTheme: "monokai",
		want: "\n" +
			"\x1b[36m                 \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mCol\x1b[0m\x1b[1m            \x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ─────────────── \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mprint\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m(\x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m'\x1b[0m\x1b[38;2;230;21" +
			"9;116;48;2;39;40;34mhello\x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m'\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m;\x1b" +
			"[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m                 \x1b[0m\n",
	},
	{
		name: "hyperlinks_false",
		markup: "An [example](http://example.com) and [ref][r] plus <http://auto.link> and ![img](a/b.png).\n" +
			"\n" +
			"[r]: http://ref.example.com \"Title\"\n",
		noHyperlinks: true,
		want: "🌆 img An \x1b[94mexample\x1b[0m (\x1b[4;34mhttp://example.com\x1b[0m) and \x1b[94mref\x1b[0m (\x1b[4;34mhttp://ref.example.com\x1b[0m) plus \x1b[94mhttp://auto.link\x1b[0m       \n" +
			"(\x1b[4;34mhttp://auto.link\x1b[0m) and .                                                                            \n",
	},
	{
		name:    "justify_full",
		markup:  "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.\n",
		justify: "full",
		want: "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut  labore\n" +
			"et dolore magna aliqua.\n",
	},
	{
		name: "justify_center",
		markup: "centered text\n" +
			"\n" +
			"## heading\n",
		justify: "center",
		want: "                                           centered text                                            \n" +
			"\n" +
			"\x1b[4;35mheading\x1b[0m                                                                                             \n",
	},
	{
		name: "style",
		markup: "# Title\n" +
			"\n" +
			"Some *styled* text.\n",
		style: "bold red",
		want: "                                               \x1b[1;4;31mTitle\x1b[0m                                                \n" +
			"\n" +
			"\x1b[1;31mSome \x1b[0m\x1b[1;3;31mstyled\x1b[0m\x1b[1;31m text.\x1b[0m                                                                                   \n",
	},
	{
		name: "code_theme",
		markup: "```python\n" +
			"import this\n" +
			"```\n",
		codeTheme: "emacs",
		want: "\x1b[48;2;248;248;248m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;248;248;248m \x1b[0m\x1b[1;38;2;170;34;255;48;2;248;248;248mimport\x1b[0m\x1b[38;2;187;187;187;48;2;248;248;248m \x1b[0m\x1b[1;38;2;0;0;255;48;2;248;24" +
			"8;248mthis\x1b[0m\x1b[48;2;248;248;248m                                                                                       \x1b[0m\x1b[48;2;248;248;2" +
			"48m \x1b[0m\n" +
			"\x1b[48;2;248;248;248m                                                                                                    \x1b[0m\n",
	},
	{
		name:            "inline_code_option",
		markup:          "inline `import this` code and `x=1`\n",
		inlineCodeLexer: "python",
		inlineCodeTheme: "emacs",
		want: "inline \x1b[1;38;2;170;34;255;48;2;248;248;248mimport\x1b[0m\x1b[38;2;187;187;187;48;2;248;248;248m \x1b[0m\x1b[1;38;2;0;0;255;48;2;248;248;248mthis\x1b[0m co" +
			"de and \x1b[38;2;0;0;0;48;2;248;248;248mx\x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m=\x1b[0m\x1b[38;2;102;102;102;48;2;248;248;248m1\x1b[0m                " +
			"                                                     \n",
	},
	{
		name: "inline_code_default_theme",
		markup: "| Col |\n" +
			"|---|\n" +
			"| `x = 1` |\n",
		codeTheme:       "monokai",
		inlineCodeLexer: "python",
		want: "\n" +
			"\x1b[36m       \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36mCol\x1b[0m\x1b[1m  \x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ───── \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;24" +
			"2;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m       \x1b[0m\n",
	},
	{
		name:            "inline_code_go",
		markup:          "call `fmt.Println(\"hi\")` now\n",
		inlineCodeLexer: "go",
		inlineCodeTheme: "monokai",
		want: "call \x1b[38;2;166;226;46;48;2;39;40;34mfmt\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m.\x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34mPrintln\x1b[0m\x1b[38;2;248;248;" +
			"242;48;2;39;40;34m(\x1b[0m\x1b[38;2;230;219;116;48;2;39;40;34m\"hi\"\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m)\x1b[0m now                                  " +
			"                                        \n",
	},
	{
		name: "hyperlinks_false_image",
		markup: "![alt](https://example.com/path/pic.png)\n" +
			"\n" +
			"![alt2]()\n",
		noHyperlinks: true,
		want: "🌆 alt                                                                                              \n" +
			"\n" +
			"🌆 alt2                                                                                             \n",
	},
	{
		name:   "image_link",
		markup: "[![progress](img.gif)](http://example.com)\n",
		want:   "🌆 \x1b]8;id=0;foo\x1b\\\x1b[4;34mprogress\x1b[0m\x1b]8;;\x1b\\                                                                                         \n",
	},
	{
		name:   "emphasis",
		markup: "a *b* c **d** e ***f*** g _h_ __i__ ___j___ k *a **b** c* d **a *b* c** e a_b_c a*b*c `a*b*c` ~~x~~ ~y~ ~~~z~~~ ~~a~~b~~c~~ ~~*a*~~\n",
		want: "a \x1b[3mb\x1b[0m c \x1b[1md\x1b[0m e \x1b[1;3mf\x1b[0m g \x1b[3mh\x1b[0m \x1b[1mi\x1b[0m \x1b[1;3mj\x1b[0m k \x1b[3ma \x1b[0m\x1b[1;3mb\x1b[0m\x1b[3m c\x1b[0m d \x1b[1ma \x1b[0m\x1b[1;3mb\x1b[0m\x1b[1m c\x1b[0m " +
			"e a_b_c a\x1b[3mb\x1b[0mc \x1b[1;36;40ma*b*c\x1b[0m \x1b[9mx\x1b[0m ~y~ ~\x1b[9mz\x1b[0m~ \x1b[9ma\x1b[0mb\x1b[9mc\x1b[0m \x1b[3;9ma\x1b[0m                               \n",
	},
	{
		name: "links",
		markup: "[a](http://example.com 'title') [b](<http://ex.com/a b>) [c](foo bar) [ref][r] [shortcut] [collapsed][] <http://auto.link/path> <foo@bar.com> ![alt *x*](img.png 't') [bad](javascript:alert(1))\n" +
			"\n" +
			"[r]: http://ref.example.com \"Ref Title\"\n" +
			"[shortcut]: /short\n" +
			"[collapsed]: /coll\n",
		want: "🌆 \x1b]8;id=0;foo\x1b\\alt *x*\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34ma\x1b[0m\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34mb\x1b[0m\x1b]8;;\x1b\\ [c](foo bar) \x1b]8;id=0;foo\x1b\\\x1b[4;34mref\x1b" +
			"[0m\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34mshortcut\x1b[0m\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34mcollapsed\x1b[0m\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34mhttp://auto.link/path\x1b[0m" +
			"\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34mfoo@bar.com\x1b[0m\x1b]8;;\x1b\\                \n" +
			"[bad](javascript:alert(1))                                                                          \n",
	},
	{
		name: "code_spans",
		markup: "`` a ` b `` ` `` `  spaced  ` `a\n" +
			"b` `unclosed\n",
		want: "\x1b[1;36;40ma ` b\x1b[0m \x1b[1;36;40m``\x1b[0m  spaced  \x1b[1;36;40m \x1b[0ma b\x1b[1;36;40m \x1b[0munclosed                                                                     \n",
	},
	{
		name: "html",
		markup: "<div>\n" +
			"hello\n" +
			"</div>\n" +
			"\n" +
			"<span>inline</span> text <kbd>Ctrl</kbd> and <kbd>C</kbd>\n" +
			"\n" +
			"<!-- comment\n" +
			"still -->\n" +
			"\n" +
			"paragraph <b>bold</b>\n",
		want: "\n" +
			"inline text \x1b[1;93mCtrl\x1b[0m and \x1b[1;93mC\x1b[0m                                                                              \n" +
			"\n" +
			"\n" +
			"paragraph bold                                                                                      \n",
	},
	{
		name: "fences",
		markup: "```python extra info\n" +
			"x = 1\n" +
			"```\n" +
			"\n" +
			"~~~js\n" +
			"let y = 2;\n" +
			"~~~\n" +
			"\n" +
			"````\n" +
			"```\n" +
			"````\n" +
			"\n" +
			"```unclosed\n" +
			"code\n",
		want: "\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2" +
			";248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m1\x1b[0m\x1b[48;2;39;40;34m                                                      " +
			"                                       \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mlet\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;34my\x1b[0m\x1b[38" +
			";2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;3" +
			"4m2\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m;\x1b[0m\x1b[48;2;39;40;34m                                                                               " +
			"         \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m```\x1b[0m\x1b[48;2;39;40;34m                                                                                               \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mcode\x1b[0m\x1b[48;2;39;40;34m                                                                                              \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n",
	},
	{
		name: "lists",
		markup: "- a\n" +
			"- b\n" +
			"\n" +
			"- c\n" +
			"\n" +
			"1. one\n" +
			"2. two\n" +
			"\n" +
			"3. three\n" +
			"4. four\n" +
			"\n" +
			"- outer\n" +
			"  - inner\n" +
			"    - deep\n" +
			"  - inner2\n" +
			"- second\n" +
			"\n" +
			"1. first\n" +
			"   - sub\n" +
			"2. second\n",
		want: "\n" +
			"\x1b[1m • \x1b[0ma                                                                                                \n" +
			"\x1b[1m • \x1b[0mb                                                                                                \n" +
			"\x1b[1m • \x1b[0mc                                                                                                \n" +
			"\n" +
			"\x1b[36m 1 \x1b[0mone                                                                                              \n" +
			"\x1b[36m 2 \x1b[0mtwo                                                                                              \n" +
			"\x1b[36m 3 \x1b[0mthree                                                                                            \n" +
			"\x1b[36m 4 \x1b[0mfour                                                                                             \n" +
			"\n" +
			"\x1b[1m • \x1b[0mouter                                                                                            \n" +
			"\x1b[1m   \x1b[0m\x1b[1m • \x1b[0minner                                                                                         \n" +
			"\x1b[1m   \x1b[0m\x1b[1m   \x1b[0m\x1b[1m • \x1b[0mdeep                                                                                       \n" +
			"\x1b[1m   \x1b[0m\x1b[1m • \x1b[0minner2                                                                                        \n" +
			"\x1b[1m • \x1b[0msecond                                                                                           \n" +
			"\n" +
			"\x1b[36m 1 \x1b[0mfirst                                                                                            \n" +
			"\x1b[36m   \x1b[0m\x1b[1m • \x1b[0msub                                                                                           \n" +
			"\x1b[36m 2 \x1b[0msecond                                                                                           \n",
	},
	{
		name: "blockquote",
		markup: "> quote\n" +
			"> more\n" +
			"\n" +
			"> second\n" +
			"lazy continuation\n" +
			"\n" +
			"> > nested\n" +
			"> - list in quote\n" +
			"> - two\n",
		want: "\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35mquote\x1b[0m\x1b[35m \x1b[0m\x1b[35mmore\x1b[0m\x1b[35m                                                                                      \x1b[0m\n" +
			"\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35msecond\x1b[0m\x1b[35m \x1b[0m\x1b[35mlazy continuation\x1b[0m\x1b[35m                                                                        \x1b[0m\n" +
			"\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35m▌ \x1b[0m\x1b[35mnested\x1b[0m\x1b[35m                                                                                      \x1b[0m\x1b[35m  \x1b[0m\n" +
			"\x1b[35m▌ \x1b[0m\x1b[1;35m • \x1b[0m\x1b[35mlist in quote\x1b[0m\x1b[35m                                                                                \x1b[0m\n" +
			"\x1b[35m▌ \x1b[0m\x1b[1;35m • \x1b[0m\x1b[35mtwo\x1b[0m\x1b[35m                                                                                          \x1b[0m\n",
	},
	{
		name: "tables_misc",
		markup: "| a | b |\n" +
			"|---|---|\n" +
			"| 1 | 2 |\n" +
			"| 3 |\n" +
			"| 4 | 5 | 6 |\n" +
			"\n" +
			"para\n" +
			"\n" +
			" a | b\n" +
			"- | -\n" +
			"1 | 2\n",
		want: "\n" +
			"\x1b[36m      \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36ma\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mb\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ──── \x1b[0m\n" +
			"\x1b[36m \x1b[0m1 \x1b[36m \x1b[0m2\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m3 \x1b[36m \x1b[0m \x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m4 \x1b[36m \x1b[0m5\x1b[36m \x1b[0m\n" +
			"\x1b[36m      \x1b[0m\n" +
			"\n" +
			"para                                                                                                \n" +
			"\n" +
			"a | b                                                                                               \n" +
			"\n" +
			"\x1b[1m • \x1b[0m| - 1 | 2                                                                                        \n",
	},
	{
		name:   "escapes_entities",
		markup: "\\*not em\\* &amp; &#65; &#x41; &copy; &unknown; &amp &lt;tag&gt; \\# \\[x\\] \\\\ `code`\n",
		want:   "*not em* & A A © &unknown; &amp <tag> # [x] \\ \x1b[1;36;40mcode\x1b[0m                                                  \n",
	},
	{
		name: "task_markup",
		markup: "- [ ] todo\n" +
			"- [x] done\n" +
			"- [X] done too\n",
		want: "\n" +
			"\x1b[1m • \x1b[0m[ ] todo                                                                                         \n" +
			"\x1b[1m • \x1b[0m[x] done                                                                                         \n" +
			"\x1b[1m • \x1b[0m[X] done too                                                                                     \n",
	},
	{
		name: "nested_mix",
		markup: "1. First\n" +
			"   > quote\n" +
			"   > more\n" +
			"\n" +
			"   - nested\n" +
			"     paragraph\n" +
			"2. Second\n" +
			"   ```js\n" +
			"   let x = \"a\";\n" +
			"   ```\n",
		want: "\n" +
			"\x1b[36m 1 \x1b[0mFirst                                                                                            \n" +
			"\x1b[36m   \x1b[0m\x1b[35m▌ \x1b[0m\x1b[35mquote\x1b[0m\x1b[35m \x1b[0m\x1b[35mmore\x1b[0m\x1b[35m                                                                                   \x1b[0m  \n" +
			"\x1b[36m   \x1b[0m\x1b[1m • \x1b[0mnested paragraph                                                                              \n" +
			"\x1b[36m 2 \x1b[0mSecond                                                                                           \n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m                                                                                                 \x1b[0m\n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;102;217;239;48;2;39;40;34mlet\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;166;226;46;48;2;39;40;" +
			"34mx\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;230;219;116;" +
			"48;2;39;40;34m\"a\"\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m;\x1b[0m\x1b[48;2;39;40;34m                                                                 " +
			"                  \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[36m   \x1b[0m\x1b[48;2;39;40;34m                                                                                                 \x1b[0m\n",
	},
	{
		name: "cjk_table",
		markup: "| 名字 | 色 |\n" +
			"|:---:|---:|\n" +
			"| 红色 | *好* |\n" +
			"| 😀 | **棒** |\n",
		want: "\n" +
			"\x1b[36m          \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36m名字\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36m色\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ──────── \x1b[0m\n" +
			"\x1b[36m \x1b[0m红色 \x1b[36m \x1b[0m\x1b[3m好\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m \x1b[0m 😀  \x1b[36m \x1b[0m\x1b[1m棒\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m          \x1b[0m\n",
	},
	{
		name: "reference_multiline",
		markup: "[foo]: /url\n" +
			"  \"title\"\n" +
			"\n" +
			"[foo]\n",
		want: "\x1b]8;id=0;foo\x1b\\\x1b[4;34mfoo\x1b[0m\x1b]8;;\x1b\\                                                                                                 \n",
	},
	{
		name: "reference_dest_multiline",
		markup: "[foo]:\n" +
			"  /url\n" +
			"  'title'\n" +
			"\n" +
			"[foo]\n",
		want: "\x1b]8;id=0;foo\x1b\\\x1b[4;34mfoo\x1b[0m\x1b]8;;\x1b\\                                                                                                 \n",
	},
	{
		name: "reference_image",
		markup: "[![alt][img]][link]\n" +
			"\n" +
			"[img]: img.png \"I\"\n" +
			"[link]: http://x.com\n",
		want: "🌆 \x1b]8;id=0;foo\x1b\\\x1b[4;34malt\x1b[0m\x1b]8;;\x1b\\                                                                                              \n",
	},
	{
		name: "link_multiline_title",
		markup: "[x](http://e.com \"multi\n" +
			"line\") and [y](<a b> 't')\n",
		want: "\x1b]8;id=0;foo\x1b\\\x1b[4;34mx\x1b[0m\x1b]8;;\x1b\\ and \x1b]8;id=0;foo\x1b\\\x1b[4;34my\x1b[0m\x1b]8;;\x1b\\                                                                                             \n",
	},
	{
		name:   "link_destination_escapes",
		markup: "[x](a\\\\)b) [y](foo%20bar) [z](javascript:alert(1)) [w](data:image/png;base64,xx)\n",
		want:   "\x1b]8;id=0;foo\x1b\\\x1b[4;34mx\x1b[0m\x1b]8;;\x1b\\b) \x1b]8;id=0;foo\x1b\\\x1b[4;34my\x1b[0m\x1b]8;;\x1b\\ [z](javascript:alert(1)) \x1b]8;id=0;foo\x1b\\\x1b[4;34mw\x1b[0m\x1b]8;;\x1b\\                                                                    \n",
	},
	{
		name:   "image_nested",
		markup: "![a *b* c](url \"title\")\n",
		want:   "🌆 \x1b]8;id=0;foo\x1b\\a *b* c\x1b]8;;\x1b\\                                                                                          \n",
	},
	{
		name: "html_blocks_types",
		markup: "<!-- c -->\n" +
			"\n" +
			"<?pi x?>\n" +
			"\n" +
			"<![CDATA[raw]]>\n" +
			"\n" +
			"<!DOCTYPE html>\n" +
			"\n" +
			"<script>var x = \"</script>\"?</script>\n" +
			"\n" +
			"<div>\n" +
			"**not strong**\n" +
			"</div>\n",
		want: "\n" +
			"\n" +
			"\n" +
			"\n" +
			"\n",
	},
	{
		name: "lists_tabs",
		markup: "-\titem\n" +
			"\t- nested\n" +
			"\n" +
			"1.\tone\n" +
			"\t1.\ttwo\n",
		want: "\n" +
			"\x1b[1m • \x1b[0mitem                                                                                             \n" +
			"\x1b[1m   \x1b[0m\x1b[1m • \x1b[0mnested                                                                                        \n" +
			"\n" +
			"\x1b[36m 1 \x1b[0mone                                                                                              \n" +
			"\x1b[36m   \x1b[0m\x1b[36m 1 \x1b[0mtwo                                                                                           \n",
	},
	{
		name: "blockquote_lazy",
		markup: "> a\n" +
			"lazy\n" +
			"> b\n" +
			"\n" +
			"> > nested\n" +
			"\n" +
			"> - item\n" +
			">   cont\n",
		want: "\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35ma\x1b[0m\x1b[35m \x1b[0m\x1b[35mlazy\x1b[0m\x1b[35m \x1b[0m\x1b[35mb\x1b[0m\x1b[35m                                                                                        \x1b[0m\n" +
			"\n" +
			"\x1b[35m▌ \x1b[0m\x1b[35m▌ \x1b[0m\x1b[35mnested\x1b[0m\x1b[35m                                                                                      \x1b[0m\x1b[35m  \x1b[0m\n" +
			"\n" +
			"\x1b[35m▌ \x1b[0m\x1b[1;35m • \x1b[0m\x1b[35mitem\x1b[0m\x1b[35m \x1b[0m\x1b[35mcont\x1b[0m\x1b[35m                                                                                    \x1b[0m\n",
	},
	{
		name: "code_fence_indent",
		markup: "  ```\n" +
			"  x = 1\n" +
			"  ```\n" +
			"\n" +
			"~~~python\n" +
			"y = 2\n" +
			"~~~\n",
		want: "\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34mx = 1\x1b[0m\x1b[48;2;39;40;34m                                                                                             \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n" +
			"\x1b[48;2;39;40;34m \x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34my\x1b[0m\x1b[38;2;248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;255;70;137;48;2;39;40;34m=\x1b[0m\x1b[38;2" +
			";248;248;242;48;2;39;40;34m \x1b[0m\x1b[38;2;174;129;255;48;2;39;40;34m2\x1b[0m\x1b[48;2;39;40;34m                                                      " +
			"                                       \x1b[0m\x1b[48;2;39;40;34m \x1b[0m\n" +
			"\x1b[48;2;39;40;34m                                                                                                    \x1b[0m\n",
	},
	{
		name: "table_escaped_pipe",
		markup: "| a \\| b | c |\n" +
			"|---|---|\n" +
			"| `x` | y |\n",
		want: "\n" +
			"\x1b[36m          \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[36ma | b\x1b[0m\x1b[1m \x1b[0m\x1b[36m \x1b[0m\x1b[36mc\x1b[0m\x1b[36m \x1b[0m\n" +
			"\x1b[36m ──────── \x1b[0m\n" +
			"\x1b[36m \x1b[0m\x1b[1;36;40mx\x1b[0m     \x1b[36m \x1b[0my\x1b[36m \x1b[0m\n" +
			"\x1b[36m          \x1b[0m\n",
	},
	{
		name: "task_markup",
		markup: "- [x] done\n" +
			"- [ ] todo\n",
		want: "\n" +
			"\x1b[1m • \x1b[0m[x] done                                                                                         \n" +
			"\x1b[1m • \x1b[0m[ ] todo                                                                                         \n",
	},
	{
		name: "thematic_and_heading_edges",
		markup: "***\n" +
			"\n" +
			"___\n" +
			"\n" +
			"- - -\n" +
			"\n" +
			"####### no\n" +
			"\n" +
			"#no\n" +
			"\n" +
			"# \n",
		want: "\x1b[2m----------------------------------------------------------------------------------------------------\x1b[0m\n" +
			"\n" +
			"\x1b[2m----------------------------------------------------------------------------------------------------\x1b[0m\n" +
			"\n" +
			"\x1b[2m----------------------------------------------------------------------------------------------------\x1b[0m\n" +
			"\n" +
			"####### no                                                                                          \n" +
			"\n" +
			"#no                                                                                                 \n" +
			"\n" +
			"                                                                                                    \n",
	},
	{
		name: "ordered_paren",
		markup: "1) one\n" +
			"2) two\n" +
			"\n" +
			"1234567890. too long\n",
		want: "\n" +
			"\x1b[36m 1 \x1b[0mone                                                                                              \n" +
			"\x1b[36m 2 \x1b[0mtwo                                                                                              \n" +
			"\n" +
			"1234567890. too long                                                                                \n",
	},
	{
		name:   "entities_links_invalid",
		markup: "[x](a&#0;b \"&#0; &#65; &amp; &unknown; &Amp;\") [y](url \"&#x10FFFF;\") &#0; &amp; &#xD800; &#999999999;\n",
		want:   "\x1b]8;id=0;foo\x1b\\\x1b[4;34mx\x1b[0m\x1b]8;;\x1b\\ \x1b]8;id=0;foo\x1b\\\x1b[4;34my\x1b[0m\x1b]8;;\x1b\\ � & � &#999999999;                                                                              \n",
	},
	{
		name:   "autolink_percent",
		markup: "<http://example.com/a%2fb%20c%E2%82%AC> and <http://x/%C3%A9> and <http://x/%ZZ> and <a%41@b.com>\n",
		want: "\x1b]8;id=0;foo\x1b\\\x1b[4;34mhttp://example.com/a%2Fb c€\x1b[0m\x1b]8;;\x1b\\ and \x1b]8;id=0;foo\x1b\\\x1b[4;34mhttp://x/é\x1b[0m\x1b]8;;\x1b\\ and \x1b]8;id=0;foo\x1b\\\x1b[4;34mhttp:" +
			"//x/%ZZ\x1b[0m\x1b]8;;\x1b\\ and \x1b]8;id=0;foo\x1b\\\x1b[4;34maA@b.com\x1b[0m\x1b]8;;\x1b\\                            \n",
	},
}

var markdownParserCases = []markdownParserCase{
	{
		name: "headings",
		markup: "# Title\n" +
			"\n" +
			"Sub\n" +
			"---\n",
		want: "heading_open|tag=h1|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"#\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"Title\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"Title\"\n" +
			"heading_close|tag=h1|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"#\"|info=\"\"|content=\"\"\n" +
			"heading_open|tag=h2|nest=1|attrs=|map=2-4|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"Sub\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"Sub\"\n" +
			"heading_close|tag=h2|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "paragraph_inline",
		markup: "Some *em* and **strong** and `code` and ~~strike~~ and [link](http://x.com \"t\") and ![img](a.png).\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"Some *em* and **strong** and `code` and ~~strike~~ and [link](http://x.com \\\"t\\\") and ![img](a.png).\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"Some \"\n" +
			"  em_open|tag=em|nest=1|attrs=|map=none|level=0|hidden=false|markup=\"*\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"em\"\n" +
			"  em_close|tag=em|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"*\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  strong_open|tag=strong|nest=1|attrs=|map=none|level=0|hidden=false|markup=\"**\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"strong\"\n" +
			"  strong_close|tag=strong|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"**\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  code_inline|tag=code|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"`\"|info=\"\"|content=\"code\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  s_open|tag=s|nest=1|attrs=|map=none|level=0|hidden=false|markup=\"~~\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"strike\"\n" +
			"  s_close|tag=s|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"~~\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x.com\";title=\"t\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"link\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  image|tag=img|nest=0|attrs=alt=\"\";src=\"a.png\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"img\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"img\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\".\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "breaks",
		markup: "a  \n" +
			"b\\\n" +
			"c\n" +
			"d\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-4|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-4|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"a  \\nb\\\\\\nc\\nd\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  hardbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"  hardbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"c\"\n" +
			"  softbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"d\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "escapes_entities",
		markup: "\\*not\\* &amp; &#65; &copy; &unknown;\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\\\\*not\\\\* &amp; &#65; &copy; &unknown;\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\\\\*\"|info=\"escape\"|content=\"*not* & A © &unknown;\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "lists",
		markup: "- a\n" +
			"- b\n" +
			"\n" +
			"3. three\n" +
			"4. four\n",
		want: "bullet_list_open|tag=ul|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=1-3|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=1-2|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=1-2|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"ordered_list_open|tag=ol|nest=1|attrs=start=3|map=3-5|level=0|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=3-4|level=1|hidden=false|markup=\".\"|info=\"3\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=3-4|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=3-4|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"three\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"three\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=4-5|level=1|hidden=false|markup=\".\"|info=\"4\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=4-5|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=4-5|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"four\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"four\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"ordered_list_close|tag=ol|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "blockquote",
		markup: "> quote\n" +
			">\n" +
			"> - item\n",
		want: "blockquote_open|tag=blockquote|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"quote\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"quote\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"bullet_list_open|tag=ul|nest=1|attrs=|map=2-3|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=2-3|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=2-3|level=3|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"item\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"item\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=3|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"blockquote_close|tag=blockquote|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "fence",
		markup: "```python extra\n" +
			"x = 1\n" +
			"```\n",
		want: "fence|tag=code|nest=0|attrs=|map=0-3|level=0|hidden=false|markup=\"```\"|info=\"python extra\"|content=\"x = 1\\n\"\n",
	},
	{
		name: "indented_code",
		markup: "    code\n" +
			"    more\n",
		want: "code_block|tag=code|nest=0|attrs=|map=0-2|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"code\\nmore\\n\"\n",
	},
	{
		name:   "hr",
		markup: "---\n",
		want:   "hr|tag=hr|nest=0|attrs=|map=0-1|level=0|hidden=false|markup=\"----\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "table",
		markup: "| a | b |\n" +
			"|:--|--:|\n" +
			"| 1 | 2 |\n",
		want: "table_open|tag=table|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_open|tag=thead|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=0-1|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"th_open|tag=th|nest=1|attrs=style=\"text-align:left\"|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"th_close|tag=th|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"th_open|tag=th|nest=1|attrs=style=\"text-align:right\"|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"th_close|tag=th|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_close|tag=thead|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_open|tag=tbody|nest=1|attrs=|map=2-3|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=2-3|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"td_open|tag=td|nest=1|attrs=style=\"text-align:left\"|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"1\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"1\"\n" +
			"td_close|tag=td|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"td_open|tag=td|nest=1|attrs=style=\"text-align:right\"|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"2\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"2\"\n" +
			"td_close|tag=td|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_close|tag=tbody|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"table_close|tag=table|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "html",
		markup: "<div>\n" +
			"**x**\n" +
			"</div>\n" +
			"\n" +
			"<span>y</span>\n",
		want: "html_block|tag=|nest=0|attrs=|map=0-3|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<div>\\n**x**\\n</div>\\n\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=4-5|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=4-5|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"<span>y</span>\"\n" +
			"  html_inline|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<span>\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"  html_inline|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"</span>\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "reference",
		markup: "[a][r]\n" +
			"\n" +
			"[r]: http://x.com \"T\"\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[a][r]\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x.com\";title=\"T\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "autolink",
		markup: "<http://x.com> <a@b.com>\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"<http://x.com> <a@b.com>\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x.com\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"http://x.com\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"mailto:a@b.com\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"a@b.com\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "image_link",
		markup: "[![alt](i.png)](http://x.com)\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[![alt](i.png)](http://x.com)\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x.com\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  image|tag=img|nest=0|attrs=alt=\"\";src=\"i.png\"|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"alt\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"alt\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "empty",
		markup: "",
		want:   "",
	},
	{
		name: "nested_list",
		markup: "- a\n" +
			"  - b\n" +
			"    1. c\n",
		want: "bullet_list_open|tag=ul|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=0-3|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"bullet_list_open|tag=ul|nest=1|attrs=|map=1-3|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=1-3|level=3|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=1-2|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=1-2|level=5|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"ordered_list_open|tag=ol|nest=1|attrs=|map=2-3|level=4|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=2-3|level=5|hidden=false|markup=\".\"|info=\"1\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=2-3|level=6|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=7|hidden=false|markup=\"\"|info=\"\"|content=\"c\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"c\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=6|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=5|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"ordered_list_close|tag=ol|nest=-1|attrs=|map=none|level=4|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "table_code",
		markup: "| a |\n" +
			"|---|\n" +
			"| `x` |\n",
		want: "table_open|tag=table|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_open|tag=thead|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=0-1|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"th_open|tag=th|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"th_close|tag=th|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_close|tag=thead|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_open|tag=tbody|nest=1|attrs=|map=2-3|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=2-3|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"td_open|tag=td|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"`x`\"\n" +
			"  code_inline|tag=code|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"`\"|info=\"\"|content=\"x\"\n" +
			"td_close|tag=td|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_close|tag=tbody|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"table_close|tag=table|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "reference_multiline",
		markup: "[foo]: /url\n" +
			"  \"title\"\n" +
			"\n" +
			"[foo]\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=3-4|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=3-4|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[foo]\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"/url\";title=\"title\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"foo\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "reference_dest_multiline",
		markup: "[foo]:\n" +
			"  /url\n" +
			"  'title'\n" +
			"\n" +
			"[foo]\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=4-5|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=4-5|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[foo]\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"/url\";title=\"title\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"foo\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "reference_image",
		markup: "[![alt][img]][link]\n" +
			"\n" +
			"[img]: img.png \"I\"\n" +
			"[link]: http://x.com\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[![alt][img]][link]\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x.com\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  image|tag=img|nest=0|attrs=alt=\"\";src=\"img.png\";title=\"I\"|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"alt\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"alt\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "link_multiline_title",
		markup: "[x](http://e.com \"multi\n" +
			"line\") and [y](<a b> 't')\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-2|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-2|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[x](http://e.com \\\"multi\\nline\\\") and [y](<a b> 't')\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://e.com\";title=\"multi\\nline\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"x\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"a%20b\";title=\"t\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "link_destination_escapes",
		markup: "[x](a\\\\)b) [y](foo%20bar) [z](javascript:alert(1)) [w](data:image/png;base64,xx)\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[x](a\\\\\\\\)b) [y](foo%20bar) [z](javascript:alert(1)) [w](data:image/png;base64,xx)\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"a%5C\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"x\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b) \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"foo%20bar\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" [z](javascript:alert(1)) \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"data:image/png;base64,xx\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"w\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "image_nested",
		markup: "![a *b* c](url \"title\")\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"![a *b* c](url \\\"title\\\")\"\n" +
			"  image|tag=img|nest=0|attrs=alt=\"\";src=\"url\";title=\"title\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a *b* c\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a \"\n" +
			"    em_open|tag=em|nest=1|attrs=|map=none|level=0|hidden=false|markup=\"*\"|info=\"\"|content=\"\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"    em_close|tag=em|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"*\"|info=\"\"|content=\"\"\n" +
			"    text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" c\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "html_blocks_types",
		markup: "<!-- c -->\n" +
			"\n" +
			"<?pi x?>\n" +
			"\n" +
			"<![CDATA[raw]]>\n" +
			"\n" +
			"<!DOCTYPE html>\n" +
			"\n" +
			"<script>var x = \"</script>\"?</script>\n" +
			"\n" +
			"<div>\n" +
			"**not strong**\n" +
			"</div>\n",
		want: "html_block|tag=|nest=0|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<!-- c -->\\n\"\n" +
			"html_block|tag=|nest=0|attrs=|map=2-3|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<?pi x?>\\n\"\n" +
			"html_block|tag=|nest=0|attrs=|map=4-5|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<![CDATA[raw]]>\\n\"\n" +
			"html_block|tag=|nest=0|attrs=|map=6-7|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<!DOCTYPE html>\\n\"\n" +
			"html_block|tag=|nest=0|attrs=|map=8-9|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<script>var x = \\\"</script>\\\"?</script>\\n\"\n" +
			"html_block|tag=|nest=0|attrs=|map=10-13|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"<div>\\n**not strong**\\n</div>\\n\"\n",
	},
	{
		name: "lists_tabs",
		markup: "-\titem\n" +
			"\t- nested\n" +
			"\n" +
			"1.\tone\n" +
			"\t1.\ttwo\n",
		want: "bullet_list_open|tag=ul|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=0-3|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"item\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"item\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"bullet_list_open|tag=ul|nest=1|attrs=|map=1-3|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=1-3|level=3|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=1-2|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=1-2|level=5|hidden=false|markup=\"\"|info=\"\"|content=\"nested\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"nested\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"ordered_list_open|tag=ol|nest=1|attrs=|map=3-5|level=0|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=3-5|level=1|hidden=false|markup=\".\"|info=\"1\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=3-4|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=3-4|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"one\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"one\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"ordered_list_open|tag=ol|nest=1|attrs=|map=4-5|level=2|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=4-5|level=3|hidden=false|markup=\".\"|info=\"1\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=4-5|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=4-5|level=5|hidden=false|markup=\"\"|info=\"\"|content=\"two\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"two\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=4|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"ordered_list_close|tag=ol|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n" +
			"ordered_list_close|tag=ol|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\".\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "blockquote_lazy",
		markup: "> a\n" +
			"lazy\n" +
			"> b\n" +
			"\n" +
			"> > nested\n" +
			"\n" +
			"> - item\n" +
			">   cont\n",
		want: "blockquote_open|tag=blockquote|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-3|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-3|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"a\\nlazy\\nb\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a\"\n" +
			"  softbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"lazy\"\n" +
			"  softbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"b\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"blockquote_close|tag=blockquote|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"blockquote_open|tag=blockquote|nest=1|attrs=|map=4-5|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"blockquote_open|tag=blockquote|nest=1|attrs=|map=4-5|level=1|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=4-5|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=4-5|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"nested\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"nested\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"blockquote_close|tag=blockquote|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"blockquote_close|tag=blockquote|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"blockquote_open|tag=blockquote|nest=1|attrs=|map=6-8|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n" +
			"bullet_list_open|tag=ul|nest=1|attrs=|map=6-8|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=6-8|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=6-8|level=3|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=6-8|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"item\\ncont\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"item\"\n" +
			"  softbreak|tag=br|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"cont\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=3|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"blockquote_close|tag=blockquote|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\">\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "code_fence_indent",
		markup: "  ```\n" +
			"  x = 1\n" +
			"  ```\n" +
			"\n" +
			"~~~python\n" +
			"y = 2\n" +
			"~~~\n",
		want: "fence|tag=code|nest=0|attrs=|map=0-3|level=0|hidden=false|markup=\"```\"|info=\"\"|content=\"x = 1\\n\"\n" +
			"fence|tag=code|nest=0|attrs=|map=4-7|level=0|hidden=false|markup=\"~~~\"|info=\"python\"|content=\"y = 2\\n\"\n",
	},
	{
		name: "table_escaped_pipe",
		markup: "| a \\| b | c |\n" +
			"|---|---|\n" +
			"| `x` | y |\n",
		want: "table_open|tag=table|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_open|tag=thead|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=0-1|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"th_open|tag=th|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"a | b\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"a | b\"\n" +
			"th_close|tag=th|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"th_open|tag=th|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"c\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"c\"\n" +
			"th_close|tag=th|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"thead_close|tag=thead|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_open|tag=tbody|nest=1|attrs=|map=2-3|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_open|tag=tr|nest=1|attrs=|map=2-3|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"td_open|tag=td|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"`x`\"\n" +
			"  code_inline|tag=code|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"`\"|info=\"\"|content=\"x\"\n" +
			"td_close|tag=td|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"td_open|tag=td|nest=1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=2-3|level=4|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"td_close|tag=td|nest=-1|attrs=|map=none|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tr_close|tag=tr|nest=-1|attrs=|map=none|level=2|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"tbody_close|tag=tbody|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"table_close|tag=table|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "task_markup",
		markup: "- [x] done\n" +
			"- [ ] todo\n",
		want: "bullet_list_open|tag=ul|nest=1|attrs=|map=0-2|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"[x] done\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"[x] done\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=1-2|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=1-2|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=1-2|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"[ ] todo\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"[ ] todo\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n" +
			"bullet_list_close|tag=ul|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"-\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "thematic_and_heading_edges",
		markup: "***\n" +
			"\n" +
			"___\n" +
			"\n" +
			"- - -\n" +
			"\n" +
			"####### no\n" +
			"\n" +
			"#no\n" +
			"\n" +
			"# \n",
		want: "hr|tag=hr|nest=0|attrs=|map=0-1|level=0|hidden=false|markup=\"****\"|info=\"\"|content=\"\"\n" +
			"hr|tag=hr|nest=0|attrs=|map=2-3|level=0|hidden=false|markup=\"____\"|info=\"\"|content=\"\"\n" +
			"hr|tag=hr|nest=0|attrs=|map=4-5|level=0|hidden=false|markup=\"----\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=6-7|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=6-7|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"####### no\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"####### no\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=8-9|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=8-9|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"#no\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"#no\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"heading_open|tag=h1|nest=1|attrs=|map=10-11|level=0|hidden=false|markup=\"#\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=10-11|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"heading_close|tag=h1|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"#\"|info=\"\"|content=\"\"\n",
	},
	{
		name: "ordered_paren",
		markup: "1) one\n" +
			"2) two\n" +
			"\n" +
			"1234567890. too long\n",
		want: "ordered_list_open|tag=ol|nest=1|attrs=|map=0-3|level=0|hidden=false|markup=\")\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=0-1|level=1|hidden=false|markup=\")\"|info=\"1\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"one\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"one\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\")\"|info=\"\"|content=\"\"\n" +
			"list_item_open|tag=li|nest=1|attrs=|map=1-3|level=1|hidden=false|markup=\")\"|info=\"2\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=1-2|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=1-2|level=3|hidden=false|markup=\"\"|info=\"\"|content=\"two\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"two\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=2|hidden=true|markup=\"\"|info=\"\"|content=\"\"\n" +
			"list_item_close|tag=li|nest=-1|attrs=|map=none|level=1|hidden=false|markup=\")\"|info=\"\"|content=\"\"\n" +
			"ordered_list_close|tag=ol|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\")\"|info=\"\"|content=\"\"\n" +
			"paragraph_open|tag=p|nest=1|attrs=|map=3-4|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=3-4|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"1234567890. too long\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"1234567890. too long\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "entities_links_invalid",
		markup: "[x](a&#0;b \"&#0; &#65; &amp; &unknown; &Amp;\") [y](url \"&#x10FFFF;\") &#0; &amp; &#xD800; &#999999999;\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"[x](a&#0;b \\\"&#0; &#65; &amp; &unknown; &Amp;\\\") [y](url \\\"&#x10FFFF;\\\") &#0; &amp; &#xD800; &#999999999;\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"a&#0;b\";title=\"&#0; A & &unknown; &Amp;\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"x\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"url\";title=\"&#x10FFFF;\"|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"y\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" � & � &#999999999;\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
	{
		name:   "autolink_percent",
		markup: "<http://example.com/a%2fb%20c%E2%82%AC> and <http://x/%C3%A9> and <http://x/%ZZ> and <a%41@b.com>\n",
		want: "paragraph_open|tag=p|nest=1|attrs=|map=0-1|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n" +
			"inline|tag=|nest=0|attrs=|map=0-1|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"<http://example.com/a%2fb%20c%E2%82%AC> and <http://x/%C3%A9> and <http://x/%ZZ> and <a%41@b.com>\"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://example.com/a%2fb%20c%E2%82%AC\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"http://example.com/a%2Fb c€\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x/%C3%A9\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"http://x/é\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"http://x/%25ZZ\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"http://x/%ZZ\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\" and \"\n" +
			"  link_open|tag=a|nest=1|attrs=href=\"mailto:a%41@b.com\"|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"  text|tag=|nest=0|attrs=|map=none|level=1|hidden=false|markup=\"\"|info=\"\"|content=\"aA@b.com\"\n" +
			"  link_close|tag=a|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"autolink\"|info=\"auto\"|content=\"\"\n" +
			"paragraph_close|tag=p|nest=-1|attrs=|map=none|level=0|hidden=false|markup=\"\"|info=\"\"|content=\"\"\n",
	},
}

const syntaxTestCustomThemeWant = "\x1b[1;38;2;155;187;219;48;2;16;32;48m  \x1b[0m\x1b[1;38;2;62;83;105;48;2;16;32;48m1 \x1b[0m\x1b[1;3;38;2;255;0;0;48;2;0;17;34mdef\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m \x1b[0m\x1b" +
	"[1;38;2;0;255;0;48;2;16;32;48mf\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m(\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48mx\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m)\x1b[0m\x1b[1;3" +
	"8;2;171;205;239;48;2;16;32;48m:\x1b[0m\x1b[48;2;16;32;48m                               \x1b[0m\n\x1b[1;38;2;155;187;219;48;2;16;32;48m  \x1b[0m\x1b[1;38;2;62;83;105;48;2;16;32;48" +
	"m2 \x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m    \x1b[0m\x1b[38;2;119;119;119;48;2;16;32;48m# c\x1b[0m\x1b[48;2;16;32;48m                                 \x1b[0m\n\x1b[1;38;2;155;187" +
	";219;48;2;16;32;48m  \x1b[0m\x1b[1;38;2;62;83;105;48;2;16;32;48m3 \x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m    \x1b[0m\x1b[1;3;38;2;255;0;0;48;2;0;17;34mreturn\x1b[0m\x1b[1;38;2;17" +
	"1;205;239;48;2;16;32;48m \x1b[0m\x1b[1;38;2;0;255;0;48;2;16;32;48m'\x1b[0m\x1b[1;38;2;0;255;0;48;2;16;32;48ms\x1b[0m\x1b[1;38;2;0;255;0;48;2;16;32;48m'\x1b[0m\x1b[1;38;2;171;205;239;48" +
	";2;16;32;48m \x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m+\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m \x1b[0m\x1b[1;4;38;2;18;52;86;48;2;127;0;0m42\x1b[0m\x1b[1;38;2;171;205;239;48;" +
	"2;16;32;48m \x1b[0m\x1b[1;38;2;0;255;255;48;2;16;32;48mand\x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48m \x1b[0m\x1b[1;38;2;0;255;255;48;2;16;32;48mnot\x1b[0m\x1b[1;38;2;171;205;239;48;" +
	"2;16;32;48m \x1b[0m\x1b[1;38;2;171;205;239;48;2;16;32;48mx\x1b[0m\x1b[48;2;16;32;48m           \x1b[0m\n\x1b[1;38;2;155;187;219;48;2;16;32;48m  \x1b[0m\x1b[1;38;2;62;83;105;48;2;16;32;4" +
	"8m4 \x1b[0m\x1b[48;2;16;32;48m                                        \x1b[0m\n"

func TestSyntaxRenderCases(t *testing.T) {
	for _, tc := range syntaxRenderCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := syntaxTestRenderCase(t, tc)
			if got != tc.want {
				t.Errorf("%s: %s", tc.name, syntaxTestDiff(got, tc.want))
			}
		})
	}
}

func TestSyntaxRenderWithLexerInstance(t *testing.T) {
	simple := syntaxTestFindRenderCase(t, "simple")
	lexer := syntaxpkg.SyntaxGetLexer("python")
	if lexer == nil {
		t.Fatal("python lexer not found")
	}
	for _, tc := range []struct {
		name      string
		newSyntax func() *syntaxpkg.Syntax
	}{
		{
			name: "direct",
			newSyntax: func() *syntaxpkg.Syntax {
				return syntaxpkg.NewSyntax(simple.code, lexer, simple.options()...)
			},
		},
		{
			name: "option",
			newSyntax: func() *syntaxpkg.Syntax {
				options := append([]syntaxpkg.SyntaxOption{syntaxpkg.WithSyntaxLexer(lexer)}, simple.options()...)
				return syntaxpkg.NewSyntax(simple.code, nil, options...)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			syntax := tc.newSyntax()
			if syntax.Lexer() != lexer {
				t.Fatalf("Lexer() did not return the supplied lexer instance")
			}
			var buffer bytes.Buffer
			console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(100), consolepkg.WithColorSystem("truecolor"), consolepkg.WithForceTerminal(true), consolepkg.WithLegacyWindows(false))
			console.Print(syntax)
			if got := buffer.String(); got != simple.want {
				t.Errorf("%s: %s", tc.name, syntaxTestDiff(got, simple.want))
			}
		})
	}
}

func TestSyntaxMeasure(t *testing.T) {
	console := consolepkg.NewConsole(consolepkg.WithFile(io.Discard), consolepkg.WithEnviron(map[string]string{}))
	cases := []struct {
		name   string
		syntax *syntaxpkg.Syntax
		want   core.Measurement
	}{
		{"plain", syntaxpkg.NewSyntax("Hello, World", "python"), core.Measurement{Minimum: 0, Maximum: 12}},
		{"line_numbers", syntaxpkg.NewSyntax("Hello, World", "python", syntaxpkg.WithSyntaxLineNumbers(true)), core.Measurement{Minimum: 3, Maximum: 16}},
		{"code_width_line_numbers", syntaxpkg.NewSyntax("Hello, World", "python", syntaxpkg.WithSyntaxCodeWidth(20), syntaxpkg.WithSyntaxLineNumbers(true)), core.Measurement{Minimum: 3, Maximum: 24}},
		{"empty_code_width_line_numbers", syntaxpkg.NewSyntax("", "python", syntaxpkg.WithSyntaxCodeWidth(20), syntaxpkg.WithSyntaxLineNumbers(true)), core.Measurement{Minimum: 3, Maximum: 24}},
		{"padding", syntaxpkg.NewSyntax("Hello, World", "python", syntaxpkg.WithSyntaxPadding([2]int{1, 3})), core.Measurement{Minimum: 0, Maximum: 18}},
		{"code_width", syntaxpkg.NewSyntax("Hello, World", "python", syntaxpkg.WithSyntaxCodeWidth(20)), core.Measurement{Minimum: 0, Maximum: 21}},
		{"multi_line_padding", syntaxpkg.NewSyntax("a\nbb\nccc", "python", syntaxpkg.WithSyntaxPadding([4]int{1, 2, 3, 4})), core.Measurement{Minimum: 0, Maximum: 9}},
		{"line_numbers_start_line", syntaxpkg.NewSyntax("a\nb\n", "python", syntaxpkg.WithSyntaxStartLine(100), syntaxpkg.WithSyntaxLineNumbers(true)), core.Measurement{Minimum: 5, Maximum: 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.syntax.Measure(console, console.Options()); got != tc.want {
				t.Errorf("Measure() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

const syntaxHighlightCode = "def f(x):\n    return x + 1\n"

func TestSyntaxHighlightCases(t *testing.T) {
	for _, tc := range syntaxHighlightCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			options := []syntaxpkg.SyntaxOption{syntaxpkg.WithSyntaxTheme(tc.theme)}
			if tc.backgroundColor != "" {
				options = append(options, syntaxpkg.WithSyntaxBackgroundColor(tc.backgroundColor))
			}
			syntax := syntaxpkg.NewSyntax(syntaxHighlightCode, "python", options...)
			for _, run := range tc.stylize {
				syntax.StylizeRange(stylepkg.MustParseStyle(run.style), syntaxpkg.SyntaxPosition{Line: run.start[0], Column: run.start[1]}, syntaxpkg.SyntaxPosition{Line: run.end[0], Column: run.end[1]}, run.before)
			}
			var ranges []syntaxpkg.SyntaxLineRange
			if tc.lineRange != nil {
				var lineRange syntaxpkg.SyntaxLineRange
				if tc.lineRange.start != nil {
					value := *tc.lineRange.start
					lineRange.Start = &value
				}
				if tc.lineRange.end != nil {
					value := *tc.lineRange.end
					lineRange.End = &value
				}
				ranges = append(ranges, lineRange)
			}
			text := syntax.Highlight(syntaxHighlightCode, ranges...)
			if text.Plain() != tc.wantPlain {
				t.Errorf("Plain() = %q, want %q", text.Plain(), tc.wantPlain)
			}
			if got, want := syntaxTestStyleText(text.Style()), stylepkg.MustParseStyle(tc.wantStyle).String(); got != want {
				t.Errorf("Style() = %q, want %q", got, want)
			}
			spans := text.Spans()
			if len(spans) != len(tc.wantSpans) {
				t.Fatalf("got %d spans, want %d", len(spans), len(tc.wantSpans))
			}
			for index, wantSpan := range tc.wantSpans {
				span := spans[index]
				if span.Start != wantSpan.start || span.End != wantSpan.end {
					t.Errorf("span %d range = (%d, %d), want (%d, %d)", index, span.Start, span.End, wantSpan.start, wantSpan.end)
				}
				if got, want := syntaxTestStyleText(span.Style), stylepkg.MustParseStyle(wantSpan.style).String(); got != want {
					t.Errorf("span %d style = %q, want %q", index, got, want)
				}
			}
		})
	}
}

func TestSyntaxDefaultsAndOptions(t *testing.T) {
	syntax := syntaxpkg.NewSyntax("x = 1", "python")
	if syntax.Code != "x = 1" {
		t.Errorf("Code = %q", syntax.Code)
	}
	if syntax.Dedent || syntax.LineNumbers || syntax.WordWrap || syntax.IndentGuides {
		t.Errorf("unexpected default flags: dedent=%v lineNumbers=%v wordWrap=%v indentGuides=%v",
			syntax.Dedent, syntax.LineNumbers, syntax.WordWrap, syntax.IndentGuides)
	}
	if syntax.StartLine != 1 || syntax.TabSize != 4 {
		t.Errorf("StartLine=%d TabSize=%d, want 1 and 4", syntax.StartLine, syntax.TabSize)
	}
	if syntax.LineRange != nil || syntax.CodeWidth != nil || syntax.BackgroundColor != nil {
		t.Errorf("unexpected default optional fields")
	}
	if syntax.HighlightLines == nil || len(syntax.HighlightLines) != 0 {
		t.Errorf("HighlightLines = %#v, want non-nil empty map", syntax.HighlightLines)
	}
	if syntax.Padding != [4]int{} {
		t.Errorf("Padding = %v, want zero", syntax.Padding)
	}
	if !syntax.BackgroundStyle.IsNull() {
		t.Errorf("BackgroundStyle = %v, want null", syntax.BackgroundStyle)
	}
	theme, ok := syntax.Theme().(*syntaxpkg.PygmentsSyntaxTheme)
	if !ok || theme.StyleName() != "monokai" {
		t.Errorf("Theme() = %#v, want monokai PygmentsSyntaxTheme", syntax.Theme())
	}
	lexer := syntax.Lexer()
	if lexer == nil || lexer.LexerName() != "Python" {
		t.Fatalf("Lexer() = %#v, want Python", lexer)
	}
	if def := syntax.DefaultLexer(); def == nil || def.LexerName() != "Text only" {
		t.Errorf("DefaultLexer() = %#v, want Text only", def)
	}

	configured := syntaxpkg.NewSyntax(
		"x = 1",
		"python",
		syntaxpkg.WithSyntaxDedent(true),
		syntaxpkg.WithSyntaxLineNumbers(true),
		syntaxpkg.WithSyntaxStartLine(5),
		syntaxpkg.WithSyntaxHighlightLines(2),
		syntaxpkg.WithSyntaxHighlightLines(4),
		syntaxpkg.WithSyntaxCodeWidth(20),
		syntaxpkg.WithSyntaxTabSize(2),
		syntaxpkg.WithSyntaxWordWrap(true),
		syntaxpkg.WithSyntaxBackgroundColor("red"),
		syntaxpkg.WithSyntaxIndentGuides(true),
		syntaxpkg.WithSyntaxPadding(1),
	)
	if !configured.Dedent || !configured.LineNumbers || !configured.WordWrap || !configured.IndentGuides {
		t.Errorf("configured flags not set: %+v", configured)
	}
	if configured.StartLine != 5 || configured.TabSize != 2 {
		t.Errorf("StartLine=%d TabSize=%d", configured.StartLine, configured.TabSize)
	}
	if configured.CodeWidth == nil || *configured.CodeWidth != 20 {
		t.Errorf("CodeWidth = %v, want 20", configured.CodeWidth)
	}
	if configured.BackgroundColor == nil || *configured.BackgroundColor != "red" {
		t.Errorf("BackgroundColor = %v, want red", configured.BackgroundColor)
	}
	if configured.BackgroundStyle.Bgcolor == nil || configured.BackgroundStyle.Bgcolor.Name != "red" {
		t.Errorf("BackgroundStyle = %v, want on red", configured.BackgroundStyle)
	}
	if !configured.HighlightLines[2] || !configured.HighlightLines[4] || len(configured.HighlightLines) != 2 {
		t.Errorf("HighlightLines = %#v, want {2, 4}", configured.HighlightLines)
	}
	if configured.Padding != [4]int{1, 1, 1, 1} {
		t.Errorf("Padding = %v, want all ones", configured.Padding)
	}
	if configured.LineRange != nil {
		t.Errorf("LineRange = %#v, want nil", configured.LineRange)
	}
}

func TestSyntaxLexerWiring(t *testing.T) {
	syntax := syntaxpkg.NewSyntax("", "python", syntaxpkg.WithSyntaxTabSize(2))
	lexer := syntax.Lexer()
	if lexer == nil {
		t.Fatal("Lexer() is nil")
	}
	tokens := lexer.GetTokens("\nx\t=\t1")
	var plain strings.Builder
	for _, token := range tokens {
		plain.WriteString(token.Text)
	}
	if got := plain.String(); got != "\nx = 1\n" {
		t.Errorf("Lexer().GetTokens() joined = %q, want %q", got, "\nx = 1\n")
	}

	for _, lexerValue := range []any{nil, "", "nosuchlexer"} {
		if got := syntaxpkg.NewSyntax("x", lexerValue).Lexer(); got != nil {
			t.Errorf("NewSyntax lexer %#v: Lexer() = %#v, want nil", lexerValue, got)
		}
	}
	unknown := syntaxpkg.NewSyntax("hello world", "nosuchlexer", syntaxpkg.WithSyntaxTheme("monokai"))
	highlight := unknown.Highlight("hello world")
	if highlight.Plain() != "hello world\n" {
		t.Errorf("unknown lexer Highlight plain = %q", highlight.Plain())
	}
	if got := unknown.DefaultLexer(); got == nil || got.LexerName() != "Text only" {
		t.Errorf("unknown DefaultLexer() = %#v", got)
	}
}

func TestSyntaxLineRangeOptions(t *testing.T) {
	lineRange := syntaxpkg.NewSyntaxLineRange(2, 5)
	if lineRange.Start == nil || *lineRange.Start != 2 || lineRange.End == nil || *lineRange.End != 5 {
		t.Errorf("NewSyntaxLineRange(2, 5) = %#v", lineRange)
	}
	syntax := syntaxpkg.NewSyntax("a\nb\nc\nd\n", "text", syntaxpkg.WithSyntaxLineRange(1, 3))
	if syntax.LineRange == nil || syntax.LineRange.Start == nil || *syntax.LineRange.Start != 1 ||
		syntax.LineRange.End == nil || *syntax.LineRange.End != 3 {
		t.Errorf("WithSyntaxLineRange(1, 3): %#v", syntax.LineRange)
	}
	openStart := syntaxpkg.NewSyntax("a\nb\nc\n", "text", syntaxpkg.WithSyntaxLineRange(-1, 2))
	if openStart.LineRange == nil || openStart.LineRange.Start != nil ||
		openStart.LineRange.End == nil || *openStart.LineRange.End != 2 {
		t.Errorf("WithSyntaxLineRange(-1, 2): %#v", openStart.LineRange)
	}
	openEnd := syntaxpkg.NewSyntax("a\nb\nc\n", "text", syntaxpkg.WithSyntaxLineRange(2, -1))
	if openEnd.LineRange == nil || openEnd.LineRange.Start == nil || *openEnd.LineRange.Start != 2 ||
		openEnd.LineRange.End != nil {
		t.Errorf("WithSyntaxLineRange(2, -1): %#v", openEnd.LineRange)
	}
	unbounded := syntaxpkg.NewSyntax("a\nb\n", "text", syntaxpkg.WithSyntaxLineRangePtrs(nil, nil))
	if unbounded.LineRange == nil || unbounded.LineRange.Start != nil || unbounded.LineRange.End != nil {
		t.Errorf("WithSyntaxLineRangePtrs(nil, nil): %#v", unbounded.LineRange)
	}
	start := 3
	end := 4
	pointers := syntaxpkg.NewSyntax("a\nb\nc\nd\n", "text", syntaxpkg.WithSyntaxLineRangePtrs(&start, &end))
	if pointers.LineRange == nil || pointers.LineRange.Start == nil || *pointers.LineRange.Start != 3 ||
		pointers.LineRange.End == nil || *pointers.LineRange.End != 4 {
		t.Errorf("WithSyntaxLineRangePtrs(3, 4): %#v", pointers.LineRange)
	}
	// The option copies the values rather than retaining the caller's pointers.
	start = 99
	if *pointers.LineRange.Start != 3 {
		t.Errorf("WithSyntaxLineRangePtrs retained caller pointer: %d", *pointers.LineRange.Start)
	}
}

func TestSyntaxPaddingOptions(t *testing.T) {
	valid := []struct {
		name string
		pad  any
		want [4]int
	}{
		{"int", 3, [4]int{3, 3, 3, 3}},
		{"array1", [1]int{2}, [4]int{2, 2, 2, 2}},
		{"array2", [2]int{1, 2}, [4]int{1, 2, 1, 2}},
		{"array4", [4]int{1, 2, 3, 4}, [4]int{1, 2, 3, 4}},
		{"slice1", []int{2}, [4]int{2, 2, 2, 2}},
		{"slice2", []int{1, 2}, [4]int{1, 2, 1, 2}},
		{"slice4", []int{1, 2, 3, 4}, [4]int{1, 2, 3, 4}},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			syntax := syntaxpkg.NewSyntax("x", "python", syntaxpkg.WithSyntaxPadding(tc.pad))
			if syntax.Padding != tc.want {
				t.Errorf("Padding = %v, want %v", syntax.Padding, tc.want)
			}
		})
	}

	invalid := []struct {
		name string
		pad  any
	}{
		{"slice0", []int{}},
		{"slice3", []int{1, 2, 3}},
		{"array3", [3]int{1, 2, 3}},
		{"string", "bad"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			recovered := syntaxTestPanic(func() {
				syntaxpkg.NewSyntax("x", "python", syntaxpkg.WithSyntaxPadding(tc.pad))
			})
			if recovered == nil {
				t.Fatalf("WithSyntaxPadding(%#v) did not panic", tc.pad)
			}
			if message, ok := recovered.(string); !ok || !strings.Contains(message, "1, 2 or 4 integers required for padding") {
				t.Errorf("panic = %#v, want padding message", recovered)
			}
		})
	}
}

func TestSyntaxLexerTokens(t *testing.T) {
	for _, tc := range syntaxLexerCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			lexer := syntaxpkg.SyntaxGetLexer(tc.lexer)
			if lexer == nil {
				t.Fatalf("SyntaxGetLexer(%q) is nil", tc.lexer)
			}
			syntaxTestCompareTokens(t, tc.name, lexer.GetTokens(tc.code), tc.want)
		})
	}
}

func TestSyntaxLexerOptionCases(t *testing.T) {
	for _, tc := range syntaxLexerOptionCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			lexer := syntaxpkg.SyntaxGetLexer(tc.lexer,
				syntaxpkg.WithSyntaxLexerStripNL(tc.stripNL),
				syntaxpkg.WithSyntaxLexerEnsureNL(tc.ensureNL),
				syntaxpkg.WithSyntaxLexerTabSize(tc.tabSize))
			if lexer == nil {
				t.Fatalf("SyntaxGetLexer(%q) is nil", tc.lexer)
			}
			syntaxTestCompareTokens(t, tc.name, lexer.GetTokens(tc.code), tc.want)
		})
	}
}

func TestSyntaxLexerAliasCases(t *testing.T) {
	for _, tc := range syntaxLexerAliasCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			lexer := syntaxpkg.SyntaxGetLexer(tc.lexer)
			if lexer == nil {
				t.Fatalf("SyntaxGetLexer(%q) is nil", tc.lexer)
			}
			syntaxTestCompareTokens(t, tc.name, lexer.GetTokens(tc.code), tc.want)
		})
	}
}

func TestSyntaxLexerRegistry(t *testing.T) {
	if lexer := syntaxpkg.SyntaxGetLexer(""); lexer != nil {
		t.Errorf("SyntaxGetLexer(\"\") = %#v, want nil", lexer)
	}
	if lexer := syntaxpkg.SyntaxGetLexer("nosuchlexer"); lexer != nil {
		t.Errorf("SyntaxGetLexer(nosuchlexer) = %#v, want nil", lexer)
	}
	for _, name := range []string{"Python", "PYTHON", "Go", "JSON", "Markdown", "HTML+Django"} {
		if lexer := syntaxpkg.SyntaxGetLexer(name); lexer == nil {
			t.Errorf("SyntaxGetLexer(%q) is nil", name)
		}
	}

	expected := []struct {
		name      string
		lexerName string
		aliases   []string
	}{
		{"python", "Python", []string{"bazel", "py", "py3", "pyi", "python", "python3", "sage", "starlark"}},
		{"go", "Go", []string{"go", "golang"}},
		{"javascript", "JavaScript", []string{"javascript", "js"}},
		{"typescript", "TypeScript", []string{"ts", "typescript"}},
		{"rust", "Rust", []string{"rs", "rust"}},
		{"bash", "Bash", []string{"bash", "ksh", "openrc", "sh", "shell", "zsh"}},
		{"html", "HTML", []string{"html"}},
		{"css", "CSS", []string{"css"}},
		{"toml", "TOML", []string{"toml"}},
		{"sql", "SQL", []string{"sql"}},
		{"java", "Java", []string{"java"}},
		{"markdown", "Markdown", []string{"markdown", "md"}},
		{"xml", "XML", []string{"xml"}},
		{"ini", "INI", []string{"cfg", "dosini", "ini"}},
		{"diff", "Diff", []string{"diff", "udiff"}},
		{"docker", "Docker", []string{"docker", "dockerfile"}},
		{"powershell", "PowerShell", []string{"posh", "powershell", "ps1", "psm1", "pwsh"}},
		{"lua", "Lua", []string{"lua"}},
		{"php", "PHP", []string{"php", "php3", "php4", "php5"}},
		{"json", "JSON", []string{"json", "json-object"}},
		{"text", "Text only", []string{"text"}},
		{"rhtml", "RHTML", []string{"html+erb", "html+ruby", "rhtml"}},
		{"html+django", "HTML+Django/Jinja", []string{"html+django", "html+jinja", "htmldjango"}},
	}
	for _, entry := range expected {
		t.Run(entry.name, func(t *testing.T) {
			lexer := syntaxpkg.SyntaxGetLexer(entry.name)
			if lexer == nil {
				t.Fatalf("SyntaxGetLexer(%q) is nil", entry.name)
			}
			if got := lexer.LexerName(); got != entry.lexerName {
				t.Errorf("LexerName() = %q, want %q", got, entry.lexerName)
			}
			aliases := append([]string(nil), lexer.LexerAliases()...)
			sort.Strings(aliases)
			if strings.Join(aliases, ",") != strings.Join(entry.aliases, ",") {
				t.Errorf("LexerAliases() = %v, want %v", aliases, entry.aliases)
			}
			for _, alias := range entry.aliases {
				aliasLexer := syntaxpkg.SyntaxGetLexer(alias)
				if aliasLexer == nil || aliasLexer.LexerName() != entry.lexerName {
					t.Errorf("SyntaxGetLexer(%q) = %#v, want %q", alias, aliasLexer, entry.lexerName)
				}
			}
			// LexerAliases returns a defensive copy.
			aliasesCopy := lexer.LexerAliases()
			if len(aliasesCopy) > 0 {
				aliasesCopy[0] = "mutated"
				if got := lexer.LexerAliases(); got[0] == "mutated" {
					t.Errorf("LexerAliases() returned the internal slice")
				}
			}
		})
	}
}

func TestTokenType(t *testing.T) {
	if got := syntaxpkg.NewTokenType(); got != syntaxpkg.TokenRoot {
		t.Errorf("NewTokenType() = %q, want Token", got)
	}
	if got := syntaxpkg.NewTokenType("Token", "Name", "Function"); got != syntaxpkg.TokenNameFunction {
		t.Errorf("NewTokenType = %q", got)
	}
	if got := syntaxpkg.NewTokenType("foo", "bar"); got != syntaxpkg.TokenType("Token.foo.bar") {
		t.Errorf("NewTokenType(foo, bar) = %q", got)
	}
	if got := syntaxpkg.TokenNameFunction.Parts(); strings.Join(got, ",") != "Token,Name,Function" {
		t.Errorf("Parts() = %v", got)
	}
	if parent, ok := syntaxpkg.TokenNameFunction.Parent(); !ok || parent != syntaxpkg.TokenName {
		t.Errorf("Parent() = %q, %v", parent, ok)
	}
	if _, ok := syntaxpkg.TokenRoot.Parent(); ok {
		t.Errorf("TokenRoot.Parent() reported a parent")
	}
	if got := syntaxpkg.TokenType("").Parts(); got != nil {
		t.Errorf("empty Parts() = %v, want nil", got)
	}
	if got := syntaxpkg.TokenKeyword.String(); got != "Token.Keyword" {
		t.Errorf("String() = %q", got)
	}
}

func TestSyntaxThemeRegistry(t *testing.T) {
	if syntaxpkg.DefaultSyntaxTheme != "monokai" || syntaxpkg.DEFAULT_THEME != syntaxpkg.DefaultSyntaxTheme {
		t.Errorf("default theme constants = %q, %q", syntaxpkg.DefaultSyntaxTheme, syntaxpkg.DEFAULT_THEME)
	}
	if syntaxpkg.NumbersColumnDefaultPadding != 2 || syntaxpkg.NUMBERS_COLUMN_DEFAULT_PADDING != syntaxpkg.NumbersColumnDefaultPadding {
		t.Errorf("numbers padding constants = %d, %d", syntaxpkg.NumbersColumnDefaultPadding, syntaxpkg.NUMBERS_COLUMN_DEFAULT_PADDING)
	}
	if len(syntaxpkg.RichSyntaxThemes) != 2 {
		t.Errorf("RichSyntaxThemes has %d entries, want 2", len(syntaxpkg.RichSyntaxThemes))
	}
	if _, ok := syntaxpkg.RichSyntaxThemes["ansi_light"]; !ok {
		t.Errorf("RichSyntaxThemes is missing ansi_light")
	}
	if _, ok := syntaxpkg.RichSyntaxThemes["ansi_dark"]; !ok {
		t.Errorf("RichSyntaxThemes is missing ansi_dark")
	}
	if syntaxpkg.ANSI_LIGHT[syntaxpkg.TokenKeyword].String() != "blue" || syntaxpkg.ANSI_DARK[syntaxpkg.TokenKeyword].String() != "bright_blue" {
		t.Errorf("ANSI theme keyword styles = %q, %q", syntaxpkg.ANSI_LIGHT[syntaxpkg.TokenKeyword].String(), syntaxpkg.ANSI_DARK[syntaxpkg.TokenKeyword].String())
	}

	styles := []string{
		"abap", "algol", "algol_nu", "arduino", "autumn", "borland", "bw", "coffee",
		"colorful", "default", "dracula", "emacs", "friendly", "friendly_grayscale",
		"fruity", "github-dark", "gruvbox-dark", "gruvbox-light", "igor", "inkpot",
		"lightbulb", "lilypond", "lovelace", "manni", "material", "monokai", "murphy",
		"native", "night-owl", "nord", "nord-darker", "one-dark", "paraiso-dark",
		"paraiso-light", "pastie", "perldoc", "rainbow_dash", "rrt", "sas",
		"solarized-dark", "solarized-light", "staroffice", "stata-dark", "stata-light",
		"tango", "trac", "vim", "vs", "xcode", "zenburn",
	}
	backgrounds := map[string]string{
		"default":     "#f8f8f8",
		"emacs":       "#f8f8f8",
		"monokai":     "#272822",
		"dracula":     "#282a36",
		"github-dark": "#0d1117",
	}
	for _, name := range styles {
		theme := syntaxpkg.SyntaxGetTheme(name)
		pygmentsTheme, ok := theme.(*syntaxpkg.PygmentsSyntaxTheme)
		if !ok {
			t.Errorf("SyntaxGetTheme(%q) = %T, want *PygmentsSyntaxTheme", name, theme)
			continue
		}
		if pygmentsTheme.StyleName() != name {
			t.Errorf("StyleName() = %q, want %q", pygmentsTheme.StyleName(), name)
		}
		bg := pygmentsTheme.GetBackgroundStyle()
		if bg.Bgcolor == nil {
			t.Errorf("theme %q has nil background color", name)
			continue
		}
		if want, ok := backgrounds[name]; ok && bg.Bgcolor.Name != want {
			t.Errorf("theme %q background = %q, want %q", name, bg.Bgcolor.Name, want)
		}
	}

	// Unknown Pygments theme names fall back to "default".
	unknown := syntaxpkg.SyntaxGetTheme("definitely-not-a-theme")
	unknownPygments, ok := unknown.(*syntaxpkg.PygmentsSyntaxTheme)
	if !ok {
		t.Fatalf("unknown theme = %T", unknown)
	}
	if bg := unknownPygments.GetBackgroundStyle(); bg.Bgcolor == nil || bg.Bgcolor.Name != "#f8f8f8" {
		t.Errorf("unknown theme background = %v, want #f8f8f8", bg)
	}
	if got := syntaxpkg.NewPygmentsSyntaxTheme(nil).GetBackgroundStyle(); got.Bgcolor == nil || got.Bgcolor.Name != "#f8f8f8" {
		t.Errorf("nil theme background = %v", got)
	}
	if got := syntaxpkg.NewPygmentsSyntaxTheme(syntaxpkg.PygmentsStyle{}).GetBackgroundStyle(); got.Bgcolor == nil || got.Bgcolor.Name != "#ffffff" {
		t.Errorf("empty PygmentsStyle background = %v, want #ffffff", got)
	}
	if got := syntaxpkg.NewPygmentsSyntaxTheme("monokai").GetStyleForToken(syntaxpkg.TokenType("abc")); !got.IsNull() {
		t.Errorf("unknown token style = %v, want null", got)
	}

	monokai := syntaxpkg.NewPygmentsSyntaxTheme("monokai")
	for tokenType, want := range map[syntaxpkg.TokenType]string{
		syntaxpkg.TokenKeyword:         "not bold not italic not underline #66d9ef on #272822",
		syntaxpkg.TokenText:            "not bold not italic not underline #f8f8f2 on #272822",
		syntaxpkg.TokenNameFunction:    "not bold not italic not underline #a6e22e on #272822",
		syntaxpkg.TokenComment:         "not bold not italic not underline #959077 on #272822",
		syntaxpkg.TokenStringDoc:       "not bold not italic not underline #e6db74 on #272822",
		syntaxpkg.TokenNumberInteger:   "not bold not italic not underline #ae81ff on #272822",
		syntaxpkg.TokenKeywordConstant: "not bold not italic not underline #66d9ef on #272822",
	} {
		if got, wantStyle := syntaxTestStyleText(monokai.GetStyleForToken(tokenType)), stylepkg.MustParseStyle(want).String(); got != wantStyle {
			t.Errorf("monokai %s style = %q, want %q", tokenType, got, wantStyle)
		}
	}

	existing := syntaxpkg.NewPygmentsSyntaxTheme("dracula")
	if syntaxpkg.NewPygmentsSyntaxTheme(existing) != existing || syntaxpkg.SyntaxGetTheme(existing) != existing {
		t.Errorf("existing *PygmentsSyntaxTheme was not returned as-is")
	}
	custom := syntaxpkg.PygmentsStyle{
		Name:            "mine",
		BackgroundColor: "#010203",
		Styles:          map[syntaxpkg.TokenType]string{syntaxpkg.TokenKeyword: "bold #abcdef"},
	}
	customTheme, ok := syntaxpkg.SyntaxGetTheme(&custom).(*syntaxpkg.PygmentsSyntaxTheme)
	if !ok {
		t.Fatalf("custom theme type = %T", syntaxpkg.SyntaxGetTheme(&custom))
	}
	if customTheme.StyleName() != "mine" {
		t.Errorf("custom StyleName() = %q, want mine", customTheme.StyleName())
	}
	if bg := customTheme.GetBackgroundStyle(); bg.Bgcolor == nil || bg.Bgcolor.Name != "#010203" {
		t.Errorf("custom theme background = %v, want #010203", bg)
	}
	if got := syntaxTestStyleText(customTheme.GetStyleForToken(syntaxpkg.TokenKeyword)); got != stylepkg.MustParseStyle("bold not italic not underline #abcdef on #010203").String() {
		t.Errorf("custom keyword style = %q", got)
	}

	// ANSI theme lookup is hierarchical and the background is null.
	ansiTheme, ok := syntaxpkg.SyntaxGetTheme("ansi_light").(*syntaxpkg.ANSISyntaxTheme)
	if !ok {
		t.Fatalf("ansi_light theme type = %T", syntaxpkg.SyntaxGetTheme("ansi_light"))
	}
	if !ansiTheme.GetBackgroundStyle().IsNull() {
		t.Errorf("ansi_light background = %v, want null", ansiTheme.GetBackgroundStyle())
	}
	if got := ansiTheme.GetStyleForToken(syntaxpkg.TokenNameFunctionMagic); got.String() != "green" {
		t.Errorf("ansi_light Token.Name.Function.Magic = %q, want green", got.String())
	}
	if got := ansiTheme.GetStyleForToken(syntaxpkg.TokenNameBuiltinPseudo); got.String() != "cyan" {
		t.Errorf("ansi_light Token.Name.Builtin.Pseudo = %q, want cyan", got.String())
	}
	if got := ansiTheme.GetStyleForToken(syntaxpkg.TokenType("Token.Unknown.Deep")); !got.IsNull() {
		t.Errorf("ansi_light unknown token = %v, want null", got)
	}

	// NewANSISyntaxTheme copies the map and caches lookups per hierarchy.
	styleMap := map[syntaxpkg.TokenType]stylepkg.Style{syntaxpkg.NewTokenType("foo", "bar"): stylepkg.MustParseStyle("red")}
	theme := syntaxpkg.NewANSISyntaxTheme(styleMap)
	if got := theme.GetStyleForToken(syntaxpkg.NewTokenType("foo", "bar", "baz")); got.String() != "red" {
		t.Errorf("hierarchical lookup = %q, want red", got.String())
	}
	if got := theme.GetStyleForToken(syntaxpkg.NewTokenType("foo")); !got.IsNull() {
		t.Errorf("parent lookup = %q, want null", got.String())
	}
	if got := theme.GetStyleForToken(syntaxpkg.NewTokenType("other")); !got.IsNull() {
		t.Errorf("missing lookup = %q, want null", got.String())
	}
	styleMap[syntaxpkg.NewTokenType("foo", "bar")] = stylepkg.MustParseStyle("blue")
	if got := theme.GetStyleForToken(syntaxpkg.NewTokenType("foo", "bar")); got.String() != "red" {
		t.Errorf("theme did not copy style map: %q", got.String())
	}
	if got := theme.GetBackgroundStyle(); !got.IsNull() {
		t.Errorf("ANSISyntaxTheme background = %v, want null", got)
	}
}

func TestSyntaxNumberStylesAndLineColor(t *testing.T) {
	syntax := syntaxpkg.NewSyntax(syntaxTestCode, "python", syntaxpkg.WithSyntaxTheme("monokai"), syntaxpkg.WithSyntaxLineNumbers(true))

	truecolor := syntaxMarkdownTestConsole(&bytes.Buffer{})
	bg, number, highlight := syntax.GetNumberStyles(truecolor)
	if got, want := syntaxTestStyleText(bg), stylepkg.MustParseStyle("on #272822").String(); got != want {
		t.Errorf("truecolor background style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(number), stylepkg.MustParseStyle("not bold not italic not underline #656660 on #272822").String(); got != want {
		t.Errorf("truecolor number style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(highlight), stylepkg.MustParseStyle("bold not italic not underline #e3e3dd on #272822").String(); got != want {
		t.Errorf("truecolor highlight style = %q, want %q", got, want)
	}

	var buffer bytes.Buffer
	windows := syntaxMarkdownTestConsole(&buffer, consolepkg.WithColorSystem("windows"))
	bg, number, highlight = syntax.GetNumberStyles(windows)
	if got, want := syntaxTestStyleText(bg), stylepkg.MustParseStyle("on #272822").String(); got != want {
		t.Errorf("windows background style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(number), stylepkg.MustParseStyle("dim on #272822").String(); got != want {
		t.Errorf("windows number style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(highlight), stylepkg.MustParseStyle("not dim on #272822").String(); got != want {
		t.Errorf("windows highlight style = %q, want %q", got, want)
	}

	standard := syntaxMarkdownTestConsole(&buffer, consolepkg.WithColorSystem("standard"))
	_, number, _ = syntax.GetNumberStyles(standard)
	if got, want := syntaxTestStyleText(number), stylepkg.MustParseStyle("dim on #272822").String(); got != want {
		t.Errorf("standard number style = %q, want %q", got, want)
	}

	ansiSyntax := syntaxpkg.NewSyntax(syntaxTestCode, "python", syntaxpkg.WithSyntaxTheme("ansi_light"), syntaxpkg.WithSyntaxLineNumbers(true))
	ansiBG, ansiNumber, ansiHighlight := ansiSyntax.GetNumberStyles(truecolor)
	if got, want := syntaxTestStyleText(ansiBG), stylepkg.MustParseStyle("none").String(); got != want {
		t.Errorf("ansi background style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(ansiNumber), stylepkg.MustParseStyle("dim").String(); got != want {
		t.Errorf("ansi number style = %q, want %q", got, want)
	}
	if got, want := syntaxTestStyleText(ansiHighlight), stylepkg.MustParseStyle("none").String(); got != want {
		t.Errorf("ansi highlight style = %q, want %q", got, want)
	}

	if got := syntax.GetLineNumbersColor(); got.Name != "#656660" {
		t.Errorf("monokai line number color = %q, want #656660", got.Name)
	}
	if got := syntax.GetLineNumbersColor(0.9); got.Name != "#e3e3dd" {
		t.Errorf("monokai highlight line number color = %q, want #e3e3dd", got.Name)
	}
	if got := ansiSyntax.GetLineNumbersColor(); got.Name != "default" || got.Type != color.ColorTypeDefault {
		t.Errorf("ansi line number color = %v, want default", got)
	}
	if got := ansiSyntax.GetLineNumbersColor(0.9); got.Name != "default" || got.Type != color.ColorTypeDefault {
		t.Errorf("ansi highlight line number color = %v, want default", got)
	}
	red := syntaxpkg.NewSyntax(syntaxTestCode, "python", syntaxpkg.WithSyntaxTheme("monokai"), syntaxpkg.WithSyntaxBackgroundColor("red"), syntaxpkg.WithSyntaxLineNumbers(true))
	if got := red.GetLineNumbersColor(); got.Name != "default" || got.Type != color.ColorTypeDefault {
		t.Errorf("system background line number color = %v, want default", got)
	}

	// A theme with a null background also yields the default line color.
	nullBGTheme := syntaxTestTheme{background: stylepkg.NullStyle()}
	nullSyntax := syntaxpkg.NewSyntax("x = 1", "python", syntaxpkg.WithSyntaxTheme(nullBGTheme), syntaxpkg.WithSyntaxLineNumbers(true))
	if got := nullSyntax.GetLineNumbersColor(); got.Name != "default" || got.Type != color.ColorTypeDefault {
		t.Errorf("null background line number color = %v, want default", got)
	}
}

// syntaxTestTheme is a minimal SyntaxTheme used to exercise edge cases.
type syntaxTestTheme struct {
	background stylepkg.Style
	styles     map[syntaxpkg.TokenType]stylepkg.Style
}

func (t syntaxTestTheme) GetStyleForToken(tokenType syntaxpkg.TokenType) stylepkg.Style {
	if style, ok := t.styles[tokenType]; ok {
		return style
	}
	return stylepkg.NullStyle()
}

func (t syntaxTestTheme) GetBackgroundStyle() stylepkg.Style { return t.background }

func TestSyntaxCustomPygmentsTheme(t *testing.T) {
	style := syntaxpkg.PygmentsStyle{
		BackgroundColor: "#102030",
		Styles: map[syntaxpkg.TokenType]string{
			syntaxpkg.TokenRoot:         "bold #abcdef",
			syntaxpkg.TokenKeyword:      "italic #ff0000 bg:#001122",
			syntaxpkg.TokenNameFunction: "noinherit #00ff00",
			syntaxpkg.TokenString:       "#0f0",
			syntaxpkg.TokenComment:      "nobold noitalic nounderline #777",
			syntaxpkg.TokenNumber:       "underline #123456 bg:ansired",
			syntaxpkg.TokenOperatorWord: "ansibrightcyan",
		},
	}
	code := "def f(x):\n    # c\n    return 's' + 42 and not x\n"
	syntax := syntaxpkg.NewSyntax(code, "python", syntaxpkg.WithSyntaxTheme(&style), syntaxpkg.WithSyntaxLineNumbers(true), syntaxpkg.WithSyntaxCodeWidth(40))
	var buffer bytes.Buffer
	console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(60))
	console.Print(syntax)
	if got := buffer.String(); got != syntaxTestCustomThemeWant {
		t.Errorf("custom theme output: %s", syntaxTestDiff(got, syntaxTestCustomThemeWant))
	}

	// Passing the PygmentsStyle value directly is equivalent.
	syntaxValue := syntaxpkg.NewSyntax(code, "python", syntaxpkg.WithSyntaxTheme(style), syntaxpkg.WithSyntaxLineNumbers(true), syntaxpkg.WithSyntaxCodeWidth(40))
	var valueBuffer bytes.Buffer
	valueConsole := syntaxMarkdownTestConsole(&valueBuffer, consolepkg.WithWidth(60))
	valueConsole.Print(syntaxValue)
	if got := valueBuffer.String(); got != syntaxTestCustomThemeWant {
		t.Errorf("custom theme value output: %s", syntaxTestDiff(got, syntaxTestCustomThemeWant))
	}
	// SyntaxGetTheme accepts the PygmentsStyle directly.
	if theme, ok := syntaxpkg.SyntaxGetTheme(style).(*syntaxpkg.PygmentsSyntaxTheme); !ok || theme.GetBackgroundStyle().Bgcolor == nil ||
		theme.GetBackgroundStyle().Bgcolor.Name != "#102030" {
		t.Errorf("SyntaxGetTheme(PygmentsStyle) = %#v", syntaxpkg.SyntaxGetTheme(style))
	}
}

func TestSyntaxFromPath(t *testing.T) {
	directory := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		path := directory + "/" + name
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	pythonPath := write("example.py", []byte("import this\n"))
	fromPython, err := syntaxpkg.SyntaxFromPath(pythonPath)
	if err != nil {
		t.Fatal(err)
	}
	if fromPython.Code != "import this\n" {
		t.Errorf("python code = %q", fromPython.Code)
	}
	if lexer := fromPython.Lexer(); lexer == nil || lexer.LexerName() != "Python" {
		t.Errorf("python lexer = %#v", lexer)
	}

	// Passing an empty lexer override also triggers guessing.
	fromBlank, err := syntaxpkg.SyntaxFromPath(pythonPath, syntaxpkg.WithSyntaxLexer(""))
	if err != nil {
		t.Fatal(err)
	}
	if lexer := fromBlank.Lexer(); lexer == nil || lexer.LexerName() != "Python" {
		t.Errorf("empty override lexer = %#v", lexer)
	}

	unknownPath := write("example.nosuchtype", []byte("import this\n"))
	fromUnknown, err := syntaxpkg.SyntaxFromPath(unknownPath)
	if err != nil {
		t.Fatal(err)
	}
	if fromUnknown.Code != "import this\n" || fromUnknown.Lexer() != nil {
		t.Errorf("unknown path: code=%q lexer=%#v", fromUnknown.Code, fromUnknown.Lexer())
	}

	fromRust, err := syntaxpkg.SyntaxFromPath(unknownPath, syntaxpkg.WithSyntaxLexer("rust"))
	if err != nil {
		t.Fatal(err)
	}
	if fromRust.Code != "import this\n" || fromRust.Lexer() == nil || fromRust.Lexer().LexerName() != "Rust" {
		t.Errorf("rust override: code=%q lexer=%#v", fromRust.Code, fromRust.Lexer())
	}

	fromBlah, err := syntaxpkg.SyntaxFromPath(unknownPath, syntaxpkg.WithSyntaxLexer("blah"))
	if err != nil {
		t.Fatal(err)
	}
	if fromBlah.Code != "import this\n" || fromBlah.Lexer() != nil {
		t.Errorf("invalid override: code=%q lexer=%#v", fromBlah.Code, fromBlah.Lexer())
	}

	if _, err := syntaxpkg.SyntaxFromPath(directory + "/missing.py"); err == nil {
		t.Errorf("SyntaxFromPath(missing) returned no error")
	}
}

func TestSyntaxFromPathEncoding(t *testing.T) {
	directory := t.TempDir()
	text := "import this\r\nx = \"é\"\rnext\r"
	write := func(name string, data []byte) string {
		t.Helper()
		path := directory + "/" + name
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	utf8sig := append([]byte{0xEF, 0xBB, 0xBF}, []byte("import this\r\n")...)
	utf8Invalid := []byte("import this\nx = \"\xe9\"\n")
	latin := []byte("import this\nx = \"\xe9\"\n")
	utf16LE := markdownTestEncodeUTF16(text, false)
	utf16BE := markdownTestEncodeUTF16(text, true)
	utf16BOMLE := append([]byte{0xFF, 0xFE}, utf16LE...)
	utf16BOMBE := append([]byte{0xFE, 0xFF}, utf16BE...)
	cases := []struct {
		name     string
		data     []byte
		encoding string
		want     string
		wantErr  bool
	}{
		{"utf8", []byte("import this\r\nx = 1\r"), "", "import this\nx = 1\n", false},
		{"utf8sig", utf8sig, "utf-8-sig", "import this\n", false},
		{"utf8bomkeep", utf8sig, "utf-8", "\ufeffimport this\n", false},
		{"utf8invalid", utf8Invalid, "utf-8", "", true},
		{"latin", latin, "latin-1", "import this\nx = \"é\"\n", false},
		{"latin1underscore", latin, "latin_1", "import this\nx = \"é\"\n", false},
		{"ascii", []byte("abc\n"), "ascii", "abc\n", false},
		{"asciierr", latin, "ascii", "", true},
		{"utf16le", utf16LE, "utf-16-le", "import this\nx = \"é\"\nnext\n", false},
		{"utf16be", utf16BE, "utf-16-be", "import this\nx = \"é\"\nnext\n", false},
		{"utf16bomle", utf16BOMLE, "utf-16", "import this\nx = \"é\"\nnext\n", false},
		{"utf16bombe", utf16BOMBE, "utf-16", "import this\nx = \"é\"\nnext\n", false},
		{"utf16nobom", utf16LE, "utf-16", "import this\nx = \"é\"\nnext\n", false},
		{"unknown", []byte("abc\n"), "nosuch", "", true},
	}
	for index, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := write("f"+strconv.Itoa(index)+".txt", tc.data)
			options := []syntaxpkg.SyntaxOption{}
			if tc.encoding != "" {
				options = append(options, syntaxpkg.WithSyntaxEncoding(tc.encoding))
			}
			syntax, err := syntaxpkg.SyntaxFromPath(path, options...)
			if tc.wantErr {
				if err == nil {
					t.Errorf("%s: expected an error", tc.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if syntax.Code != tc.want {
				t.Errorf("%s: code = %q, want %q", tc.name, syntax.Code, tc.want)
			}
		})
	}
}

func TestSyntaxGuessLexer(t *testing.T) {
	cases := []struct {
		path string
		code *string
		want string
	}{
		{"banana.py", nil, "python"},
		{"banana.py", syntaxTestStrPtr("import this"), "python"},
		{"banana.html", syntaxTestStrPtr("<a href='#'>hello</a>"), "html"},
		{"banana.html", syntaxTestStrPtr("<%= @foo %>"), "rhtml"},
		{"banana.html", syntaxTestStrPtr("{{something|filter:3}}"), "html+django"},
		{"foo.nosuchtype", nil, "default"},
		{"x.go", nil, "go"},
		{"x.json", nil, "json"},
		{"x.md", nil, "markdown"},
		{"x.txt", nil, "default"},
		{"x.txt", syntaxTestStrPtr("hello"), "text"},
		{"x.unknownext", syntaxTestStrPtr("import this"), "default"},
		{"x.py", nil, "python"},
		{"x.PY", nil, "python"},
		{"Makefile", nil, "default"},
		{"Makefile", syntaxTestStrPtr("all:\n\techo hi\n"), "make"},
		{"x.j2", nil, "default"},
		{"x.j2", syntaxTestStrPtr("{{ x }}"), "default"},
		{"x.jinja2", nil, "default"},
		{"x.html.j2", syntaxTestStrPtr("{% x %}"), "html+django"},
		{"x.jinja", nil, "django"},
		{"x.jinja", syntaxTestStrPtr("{% x %}"), "django"},
		{"x.html", syntaxTestStrPtr("{% x %}"), "html"},
		{"dockerfile", syntaxTestStrPtr("FROM scratch\n"), "default"},
		{"Dockerfile", syntaxTestStrPtr("FROM scratch\n"), "docker"},
		{"UPPER.HTML", nil, "html"},
		{"UPPER.HTML", syntaxTestStrPtr("<b>x</b>"), "html"},
		{"x.c", nil, "c"},
		{"x.c", syntaxTestStrPtr("#include <stdio.h>\n"), "c"},
		{"x.rb", nil, "ruby"},
		{"x.yaml", nil, "yaml"},
		{"x.yml", syntaxTestStrPtr("a: 1\n"), "yaml"},
		{"x.sh", nil, "bash"},
		{"x.sql", syntaxTestStrPtr("select 1"), "tsql"},
		{"x.xml", nil, "xml"},
		{"x.css", nil, "css"},
		{"x.js", nil, "javascript"},
		{"x.ts", nil, "typescript"},
		{"x.rs", nil, "rust"},
		{"x.php", syntaxTestStrPtr("<?php echo 1;"), "php"},
		{"x.lua", nil, "lua"},
		{"x.diff", nil, "diff"},
		{"x.ini", nil, "ini"},
		{"x.toml", nil, "toml"},
		{"x.ps1", nil, "powershell"},
		{"x.md", syntaxTestStrPtr("# hi"), "markdown"},
		{"x.pyw", nil, "default"},
		{"x.html", syntaxTestStrPtr("<!DOCTYPE html><html></html>"), "html"},
		{"x.htm", syntaxTestStrPtr("<div>x</div>"), "html"},
		{"x.rhtml", nil, "rhtml"},
		{"x.html.jinja2", nil, "default"},
		{"x.html.jinja2", syntaxTestStrPtr("{{ x }}"), "html+django"},
		{"x.j2", syntaxTestStrPtr("import this"), "default"},
		{"x", syntaxTestStrPtr("import this"), "default"},
		{"x", syntaxTestStrPtr(""), "default"},
		{"dir\\sub\\file.py", nil, "python"},
		{"index.html", syntaxTestStrPtr("#set($x = 1)\n#end\n"), "html"},
		{"index.html", syntaxTestStrPtr("${x}\n"), "html+genshi"},
		{"index.html", syntaxTestStrPtr("{if $x}a{/if}\n"), "html+smarty"},
		{"index.html", syntaxTestStrPtr("<?lasso foo ?>\n"), "html+lasso"},
		{"index.html", syntaxTestStrPtr("local(x = 1)\n"), "html+lasso"},
		{"index.html", syntaxTestStrPtr("{% block x %}{% endblock %}\n"), "html+django"},
		{"index.html", syntaxTestStrPtr("<% $x %>\n"), "rhtml"},
		{"index.html", syntaxTestStrPtr("<?php echo 1; ?>\n"), "html+php"},
		{"index.html", syntaxTestStrPtr("$evoque\n"), "html+evoque"},
		{"index.html", syntaxTestStrPtr("#macro(x) #end\n"), "html"},
		{"index.html", syntaxTestStrPtr("<!DOCTYPE html><html></html>\n"), "html"},
		{"x.js", syntaxTestStrPtr("{% block x %}\n"), "javascript+django"},
		{"x.js", syntaxTestStrPtr("<% x %>\n"), "javascript+ruby"},
		{"x.js", syntaxTestStrPtr("${x}\n"), "js+genshitext"},
		{"x.js", syntaxTestStrPtr("<?php echo 1; ?>\n"), "javascript+php"},
		{"x.js", syntaxTestStrPtr("{if $x}{/if}\n"), "javascript+smarty"},
		{"x.js", syntaxTestStrPtr("<?lasso x ?>\n"), "javascript+lasso"},
		{"x.js", syntaxTestStrPtr("var x = 1;\n"), "javascript"},
		{"x.css", syntaxTestStrPtr("{% block x %}\n"), "css+django"},
		{"x.css", syntaxTestStrPtr("body { color: red; }\n"), "css+lasso"},
		{"x.css", syntaxTestStrPtr("<?php echo 1; ?>\n"), "css+php"},
		{"x.css", syntaxTestStrPtr("a { padding: 1px; }\n"), "css+lasso"},
		{"x.css", syntaxTestStrPtr("{if $x}{/if}\n"), "css+smarty"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?><a/>\n"), "xml"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?>{% block x %}\n"), "xml+django"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?><% x %>\n"), "xml+ruby"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?><?php echo 1; ?>\n"), "xml+php"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?>{if $x}{/if}\n"), "xml+smarty"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?><?lasso x ?>\n"), "xml+lasso"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?>#set($x = 1)\n"), "xml"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?>$evoque\n"), "xml+evoque"},
		{"x.xml", syntaxTestStrPtr("<xsl:stylesheet><xsl:template/></xsl:stylesheet>\n"), "xml"},
		{"x.xml", syntaxTestStrPtr("<?xml version=\"1.0\"?><root/>\n"), "xml"},
		{"x.pl", syntaxTestStrPtr("my $x = 1;\n"), "perl"},
		{"x.pl", syntaxTestStrPtr("foo :- bar.\n"), "prolog"},
		{"x.pl", syntaxTestStrPtr("#!/usr/bin/perl\nmy $x;\n"), "perl"},
		{"x.h", syntaxTestStrPtr("#include <stdio.h>\n"), "c"},
		{"x.h", syntaxTestStrPtr("#include <iostream>\nusing namespace std;\n"), "c"},
		{"x.m", syntaxTestStrPtr("@\"hello\"\n"), "objective-c"},
		{"x.m", syntaxTestStrPtr("@123\n"), "objective-c"},
		{"x.h", syntaxTestStrPtr("#ifdef X\n#endif\n"), "c"},
		{"CMakeLists.txt", syntaxTestStrPtr("cmake_minimum_required(VERSION 3.10)\n"), "cmake"},
		{"Makefile", syntaxTestStrPtr("$(VAR)\nall:\n\techo hi\n"), "make"},
		{"x.rb", syntaxTestStrPtr("#!/usr/bin/env ruby\nputs 1\n"), "ruby"},
	}
	for _, tc := range cases {
		name := tc.path
		if tc.code != nil {
			name += ":" + *tc.code
		}
		t.Run(name, func(t *testing.T) {
			var got string
			if tc.code == nil {
				got = syntaxpkg.SyntaxGuessLexer(tc.path)
			} else {
				got = syntaxpkg.SyntaxGuessLexer(tc.path, *tc.code)
			}
			if got != tc.want {
				t.Errorf("SyntaxGuessLexer(%q, %v) = %q, want %q", tc.path, tc.code, got, tc.want)
			}
		})
	}
}

func TestMarkdownRenderCases(t *testing.T) {
	for _, tc := range markdownRenderCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			options := []MarkdownOption{}
			if tc.codeTheme != "" {
				options = append(options, WithMarkdownCodeTheme(tc.codeTheme))
			}
			if tc.justify != "" {
				options = append(options, WithMarkdownJustify(geometry.JustifyMethod(tc.justify)))
			}
			if tc.style != "" {
				options = append(options, WithMarkdownStyle(tc.style))
			}
			if tc.noHyperlinks {
				options = append(options, WithMarkdownHyperlinks(false))
			}
			if tc.inlineCodeLexer != "" {
				options = append(options, WithMarkdownInlineCodeLexer(tc.inlineCodeLexer))
			}
			if tc.inlineCodeTheme != "" {
				options = append(options, WithMarkdownInlineCodeTheme(tc.inlineCodeTheme))
			}
			markdown := NewMarkdown(tc.markup, options...)
			got := markdownTestRender(t, markdown)
			if got != tc.want {
				t.Errorf("%s: %s", tc.name, syntaxTestDiff(got, tc.want))
			}
		})
	}
}

func TestMarkdownParserCases(t *testing.T) {
	for _, tc := range markdownParserCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := markdownTestDumpTokens(ParseMarkdown(tc.markup))
			if got != tc.want {
				t.Errorf("%s: %s", tc.name, syntaxTestDiff(got, tc.want))
			}
		})
	}
}

func TestMarkdownDefaultsAndOptions(t *testing.T) {
	markdown := NewMarkdown("hello")
	if markdown.Markup != "hello" {
		t.Errorf("Markup = %q", markdown.Markup)
	}
	if markdown.CodeTheme != "monokai" {
		t.Errorf("CodeTheme = %q, want monokai", markdown.CodeTheme)
	}
	if markdown.Style != "none" {
		t.Errorf("Style = %#v, want none", markdown.Style)
	}
	if !markdown.Hyperlinks {
		t.Errorf("Hyperlinks = false, want true")
	}
	if markdown.Justify != nil {
		t.Errorf("Justify = %v, want nil", markdown.Justify)
	}
	if markdown.InlineCodeLexer != nil {
		t.Errorf("InlineCodeLexer = %v, want nil", markdown.InlineCodeLexer)
	}
	if markdown.InlineCodeTheme != "monokai" {
		t.Errorf("InlineCodeTheme = %q, want monokai", markdown.InlineCodeTheme)
	}
	if markdown.Elements != nil || markdown.Inlines != nil {
		t.Errorf("default Elements/Inlines should be nil overrides")
	}
	if len(markdown.Parsed) == 0 {
		t.Errorf("Parsed is empty")
	}

	configured := NewMarkdown(
		"hello",
		WithMarkdownCodeTheme("emacs"),
		WithMarkdownJustify(geometry.JustifyCenter),
		WithMarkdownStyle("bold red"),
		WithMarkdownHyperlinks(false),
		WithMarkdownInlineCodeLexer("python"),
		WithMarkdownInlineCodeTheme("dracula"),
	)
	if configured.CodeTheme != "emacs" {
		t.Errorf("CodeTheme = %q", configured.CodeTheme)
	}
	if configured.Justify == nil || *configured.Justify != geometry.JustifyCenter {
		t.Errorf("Justify = %v, want center", configured.Justify)
	}
	if configured.Style != "bold red" {
		t.Errorf("Style = %#v", configured.Style)
	}
	if configured.Hyperlinks {
		t.Errorf("Hyperlinks = true, want false")
	}
	if configured.InlineCodeLexer == nil || *configured.InlineCodeLexer != "python" {
		t.Errorf("InlineCodeLexer = %v", configured.InlineCodeLexer)
	}
	if configured.InlineCodeTheme != "dracula" {
		t.Errorf("InlineCodeTheme = %q", configured.InlineCodeTheme)
	}

	// An explicit empty inline code lexer stays non-nil but disables highlighting.
	emptyLexer := NewMarkdown("hello", WithMarkdownCodeTheme("emacs"), WithMarkdownInlineCodeLexer(""))
	if emptyLexer.InlineCodeLexer == nil || *emptyLexer.InlineCodeLexer != "" {
		t.Errorf("empty InlineCodeLexer = %v, want pointer to empty string", emptyLexer.InlineCodeLexer)
	}
	if emptyLexer.InlineCodeTheme != "emacs" {
		t.Errorf("empty lexer InlineCodeTheme = %q, want fallback emacs", emptyLexer.InlineCodeTheme)
	}

	// An empty inline code theme falls back to the code theme.
	emptyTheme := NewMarkdown("hello", WithMarkdownCodeTheme("emacs"), WithMarkdownInlineCodeTheme(""))
	if emptyTheme.InlineCodeTheme != "emacs" {
		t.Errorf("empty InlineCodeTheme = %q, want fallback emacs", emptyTheme.InlineCodeTheme)
	}

	if tokens := ParseMarkdown(""); len(tokens) != 0 {
		t.Errorf("ParseMarkdown(\"\") = %#v, want empty", tokens)
	}
	if tokens := ParseMarkdown("hello"); len(tokens) == 0 {
		t.Errorf("ParseMarkdown(hello) returned no tokens")
	}
}

func TestMarkdownRegistries(t *testing.T) {
	if got := DefaultHeadingFormat(); got != (HeadingFormat{Justify: geometry.JustifyLeft, Style: ""}) {
		t.Errorf("DefaultHeadingFormat() = %+v", got)
	}
	if len(HeadingLevelAlign) != 6 {
		t.Errorf("HeadingLevelAlign has %d entries, want 6", len(HeadingLevelAlign))
	}
	for _, tag := range []string{"h1", "h2", "h3", "h4", "h5", "h6"} {
		align, ok := HeadingLevelAlign[tag]
		if !ok {
			t.Errorf("HeadingLevelAlign missing %q", tag)
		}
		want := geometry.JustifyLeft
		if tag == "h1" {
			want = geometry.JustifyCenter
		}
		if align != want {
			t.Errorf("HeadingLevelAlign[%q] = %q, want %q", tag, align, want)
		}
	}

	elementKeys := []string{
		"paragraph_open", "heading_open", "fence", "code_block", "blockquote_open", "hr",
		"bullet_list_open", "ordered_list_open", "list_item_open", "image",
		"table_open", "tbody_open", "thead_open", "tr_open", "td_open", "th_open",
	}
	if len(MarkdownElements) != len(elementKeys) {
		t.Errorf("MarkdownElements has %d entries, want %d", len(MarkdownElements), len(elementKeys))
	}
	for _, key := range elementKeys {
		if MarkdownElements[key] == nil {
			t.Errorf("MarkdownElements[%q] is nil", key)
		}
	}
	if _, ok := MarkdownElements["unknown"]; ok {
		t.Errorf("MarkdownElements unexpectedly has unknown key")
	}

	if len(MarkdownInlines) != 4 {
		t.Errorf("MarkdownInlines has %d entries, want 4", len(MarkdownInlines))
	}
	for _, tag := range []string{"em", "strong", "code", "s"} {
		if !MarkdownInlines[tag] {
			t.Errorf("MarkdownInlines[%q] = false, want true", tag)
		}
	}

	// Exercise the registry factories directly.
	markdown := NewMarkdown("x", WithMarkdownCodeTheme("emacs"))
	fence := MarkdownElements["fence"](markdown, &MarkdownToken{Type: "fence", Info: "python extra"}).(*CodeBlock)
	if fence.LexerName != "python" || fence.Theme != "emacs" {
		t.Errorf("fence factory = %+v", fence)
	}
	plainFence := MarkdownElements["fence"](markdown, &MarkdownToken{Type: "fence"}).(*CodeBlock)
	if plainFence.LexerName != "text" {
		t.Errorf("plain fence LexerName = %q, want text", plainFence.LexerName)
	}
	codeBlock := MarkdownElements["code_block"](markdown, &MarkdownToken{Type: "code_block", Info: "go"}).(*CodeBlock)
	if codeBlock.LexerName != "go" || codeBlock.Theme != "emacs" {
		t.Errorf("code_block factory = %+v", codeBlock)
	}
	paragraph := MarkdownElements["paragraph_open"](markdown, &MarkdownToken{Type: "paragraph_open"}).(*Paragraph)
	if paragraph.Justify != geometry.JustifyLeft {
		t.Errorf("default paragraph justify = %q", paragraph.Justify)
	}
	centered := NewMarkdown("x", WithMarkdownJustify(geometry.JustifyCenter))
	paragraph = MarkdownElements["paragraph_open"](centered, &MarkdownToken{Type: "paragraph_open"}).(*Paragraph)
	if paragraph.Justify != geometry.JustifyCenter {
		t.Errorf("configured paragraph justify = %q", paragraph.Justify)
	}
	heading := MarkdownElements["heading_open"](markdown, &MarkdownToken{Type: "heading_open", Tag: "h3"}).(*Heading)
	if heading.Tag != "h3" || heading.StyleName != "markdown.h3" {
		t.Errorf("heading factory = %+v", heading)
	}
	listStart := MarkdownElements["ordered_list_open"](markdown, &MarkdownToken{Type: "ordered_list_open", Attrs: map[string]any{"start": 5}}).(*ListElement)
	if listStart.ListStart == nil || *listStart.ListStart != 5 {
		t.Errorf("ordered_list factory start = %v", listStart.ListStart)
	}
	bullet := MarkdownElements["bullet_list_open"](markdown, &MarkdownToken{Type: "bullet_list_open"}).(*ListElement)
	if bullet.ListType != "bullet_list_open" || bullet.ListStart == nil || *bullet.ListStart != 1 {
		t.Errorf("bullet_list factory = %+v", bullet)
	}
	image := MarkdownElements["image"](markdown, &MarkdownToken{Type: "image", Attrs: map[string]any{"src": "a/b.png"}}).(*ImageItem)
	if image.Destination != "a/b.png" || !image.Hyperlinks {
		t.Errorf("image factory = %+v", image)
	}
	noLinks := NewMarkdown("x", WithMarkdownHyperlinks(false))
	image = MarkdownElements["image"](noLinks, &MarkdownToken{Type: "image", Attrs: map[string]any{"src": "a.png"}}).(*ImageItem)
	if image.Hyperlinks {
		t.Errorf("image factory hyperlinks = true, want false")
	}
	tableData := MarkdownElements["th_open"](markdown, &MarkdownToken{Type: "th_open", Attrs: map[string]any{"style": "text-align:right"}}).(*TableDataElement)
	if tableData.Justify != geometry.JustifyRight {
		t.Errorf("th factory justify = %q, want right", tableData.Justify)
	}
}

func TestMarkdownTokenAndAttributes(t *testing.T) {
	token := &MarkdownToken{Type: "text"}
	if token.AttrGet("missing") != nil {
		t.Errorf("AttrGet on nil map returned non-nil")
	}
	if got := token.AttrString("missing", "fallback"); got != "fallback" {
		t.Errorf("AttrString fallback = %q", got)
	}
	token.AttrSet("name", "value")
	if got := token.AttrGet("name"); got != "value" {
		t.Errorf("AttrGet = %v", got)
	}
	if got := token.AttrString("name", "fallback"); got != "value" {
		t.Errorf("AttrString = %q", got)
	}
	token.AttrSet("number", 42)
	if got := token.AttrString("number", "fallback"); got != "42" {
		t.Errorf("AttrString(int) = %q, want 42", got)
	}
	token.AttrSet("flag", true)
	if got := token.AttrString("flag", "fallback"); got != "true" {
		t.Errorf("AttrString(bool) = %q, want true", got)
	}
	token.AttrSet("nothing", nil)
	if got := token.AttrString("nothing", "fallback"); got != "fallback" {
		t.Errorf("AttrString(nil) = %q, want fallback", got)
	}

	// Explicit nil map is handled by AttrSet.
	empty := &MarkdownToken{}
	empty.AttrSet("a", "b")
	if got := empty.AttrGet("a"); got != "b" {
		t.Errorf("AttrSet on nil map = %v", got)
	}

	// Ordered list start attribute.
	ordered := markdownTestFindToken(ParseMarkdown("3. three\n4. four\n"), "ordered_list_open")
	if ordered == nil {
		t.Fatal("ordered_list_open token not found")
	}
	if got := ordered.AttrGet("start"); got != 3 {
		t.Errorf("ordered_list_open start = %#v (%T), want int 3", got, got)
	}
	if got := ordered.AttrString("start", ""); got != "3" {
		t.Errorf("ordered_list_open AttrString(start) = %q, want 3", got)
	}

	// Table alignment styles.
	tableTokens := ParseMarkdown("| a | b |\n|:--|--:|\n| 1 | 2 |\n")
	headers := markdownTestCollectTokens(tableTokens, "th_open")
	if len(headers) != 2 {
		t.Fatalf("got %d th_open tokens, want 2", len(headers))
	}
	if got := headers[0].AttrString("style", ""); got != "text-align:left" {
		t.Errorf("first th style = %q", got)
	}
	if got := headers[1].AttrString("style", ""); got != "text-align:right" {
		t.Errorf("second th style = %q", got)
	}
	cells := markdownTestCollectTokens(tableTokens, "td_open")
	if len(cells) != 2 {
		t.Fatalf("got %d td_open tokens, want 2", len(cells))
	}
	if got := cells[0].AttrString("style", ""); got != "text-align:left" {
		t.Errorf("first td style = %q", got)
	}
	if got := cells[1].AttrString("style", ""); got != "text-align:right" {
		t.Errorf("second td style = %q", got)
	}

	// Links, images and autolinks.
	inlineTokens := ParseMarkdown("[x](http://e.com \"T\") ![alt](img.png \"It\") <http://x.com> <a@b.com>")
	links := markdownTestCollectTokens(inlineTokens, "link_open")
	if len(links) != 3 {
		t.Fatalf("got %d link_open tokens, want 3", len(links))
	}
	if got := links[0].AttrString("href", ""); got != "http://e.com" {
		t.Errorf("link href = %q", got)
	}
	if got := links[0].AttrString("title", ""); got != "T" {
		t.Errorf("link title = %q", got)
	}
	if got := links[1].AttrString("href", ""); got != "http://x.com" {
		t.Errorf("autolink href = %q", got)
	}
	if links[1].AttrGet("title") != nil {
		t.Errorf("autolink title = %v, want nil", links[1].AttrGet("title"))
	}
	if got := links[2].AttrString("href", ""); got != "mailto:a@b.com" {
		t.Errorf("email autolink href = %q", got)
	}
	images := markdownTestCollectTokens(inlineTokens, "image")
	if len(images) != 1 {
		t.Fatalf("got %d image tokens, want 1", len(images))
	}
	if got := images[0].AttrString("src", ""); got != "img.png" {
		t.Errorf("image src = %q", got)
	}
	if got := images[0].AttrString("alt", "missing"); got != "" {
		t.Errorf("image alt = %q, want empty", got)
	}
	if got := images[0].AttrString("title", ""); got != "It" {
		t.Errorf("image title = %q", got)
	}
}

func markdownTestFindToken(tokens []*MarkdownToken, tokenType string) *MarkdownToken {
	for _, token := range tokens {
		if token.Type == tokenType {
			return token
		}
		if found := markdownTestFindToken(token.Children, tokenType); found != nil {
			return found
		}
	}
	return nil
}

func markdownTestCollectTokens(tokens []*MarkdownToken, tokenType string) []*MarkdownToken {
	var found []*MarkdownToken
	for _, token := range tokens {
		if token.Type == tokenType {
			found = append(found, token)
		}
		if len(token.Children) > 0 {
			found = append(found, markdownTestCollectTokens(token.Children, tokenType)...)
		}
	}
	return found
}

func markdownTestContext(t *testing.T, inlineCodeLexer, inlineCodeTheme string) (*MarkdownContext, core.Console) {
	t.Helper()
	var buffer bytes.Buffer
	console := syntaxMarkdownTestConsole(&buffer, consolepkg.WithWidth(100), consolepkg.WithForceTerminal(true))
	options := console.Options()
	return NewMarkdownContext(console, options, stylepkg.NullStyle(), inlineCodeLexer, inlineCodeTheme), console
}

func markdownTestSegmentsText(segments []core.Segment) string {
	var builder strings.Builder
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	return builder.String()
}

func TestMarkdownContextStack(t *testing.T) {
	context, console := markdownTestContext(t, "", "")
	if got := context.CurrentStyle().String(); got != "none" {
		t.Errorf("base CurrentStyle = %q, want none", got)
	}
	if recovered := syntaxTestPanic(func() { context.Top() }); recovered == nil {
		t.Errorf("Top() on empty stack did not panic")
	}
	if recovered := syntaxTestPanic(func() { context.Pop() }); recovered == nil {
		t.Errorf("Pop() on empty stack did not panic")
	}
	element := NewParagraph(geometry.JustifyLeft)
	context.Push(element)
	if got := context.Top(); got != element {
		t.Errorf("Top() = %#v, want pushed element", got)
	}
	if got := context.Pop(); got != element {
		t.Errorf("Pop() = %#v, want pushed element", got)
	}
	if len(context.Stack) != 0 {
		t.Errorf("Stack length = %d after Pop", len(context.Stack))
	}

	// Style stack operations.
	styleContext := NewMarkdownContext(console, console.Options(), stylepkg.MustParseStyle("red"), "")
	stacked := styleContext.EnterStyle("bold")
	if got, want := stacked.String(), stylepkg.MustParseStyle("bold red").String(); got != want {
		t.Errorf("EnterStyle(bold) = %q, want %q", got, want)
	}
	if got := styleContext.CurrentStyle().String(); got != stylepkg.MustParseStyle("bold red").String() {
		t.Errorf("CurrentStyle after push = %q", got)
	}
	if popped := styleContext.LeaveStyle(); popped.String() != stylepkg.MustParseStyle("bold red").String() {
		t.Errorf("LeaveStyle() = %q, want popped style", popped.String())
	}
	if got := styleContext.CurrentStyle().String(); got != "red" {
		t.Errorf("CurrentStyle after LeaveStyle = %q, want red", got)
	}
	styleContext.EnterStyle(stylepkg.MustParseStyle("underline"))
	if got, want := styleContext.CurrentStyle().String(), stylepkg.MustParseStyle("underline red").String(); got != want {
		t.Errorf("EnterStyle(Style) = %q, want %q", got, want)
	}
	styleContext.LeaveStyle()
	if got := styleContext.EnterStyle("no.such.style"); got.String() != "red" {
		t.Errorf("EnterStyle(unknown) = %q, want red", got.String())
	}
	styleContext.LeaveStyle()

	empty := NewMarkdownContext(console, console.Options(), stylepkg.NullStyle(), "")
	empty.LeaveStyle()
	if got := empty.LeaveStyle(); !got.IsNull() {
		t.Errorf("LeaveStyle on empty stack = %v, want null", got)
	}
	if got := empty.CurrentStyle(); !got.IsNull() {
		t.Errorf("CurrentStyle on empty stack = %v, want null", got)
	}
}

func TestMarkdownContextOnText(t *testing.T) {
	context, _ := markdownTestContext(t, "", "")
	element := &TextElement{StyleName: "markdown.paragraph"}
	element.OnEnter(context)
	context.Push(element)
	context.OnText("plain", "text")
	context.OnText(" and inline", "code_inline")
	context.OnText(" and fence", "fence")
	context.Pop()
	element.OnLeave(context)
	if got := element.Text.Plain(); got != "plain and inline and fence" {
		t.Errorf("text without syntax = %q", got)
	}
	if len(element.Text.Spans()) != 0 {
		t.Errorf("text without syntax has %d spans, want 0", len(element.Text.Spans()))
	}
	if context.StyleStack.Depth() != 1 {
		t.Errorf("style stack depth = %d after leave, want 1", context.StyleStack.Depth())
	}

	highlighted, _ := markdownTestContext(t, "python", "monokai")
	inlineElement := &TextElement{StyleName: "markdown.paragraph"}
	inlineElement.OnEnter(highlighted)
	highlighted.Push(inlineElement)
	highlighted.OnText("import this", "code_inline")
	highlighted.Pop()
	inlineElement.OnLeave(highlighted)
	if got := inlineElement.Text.Plain(); got != "import this" {
		t.Errorf("highlighted code_inline plain = %q", got)
	}
	if len(inlineElement.Text.Spans()) == 0 {
		t.Errorf("highlighted code_inline has no spans")
	}

	fenceElement := &TextElement{StyleName: "markdown.code_block"}
	fenceElement.OnEnter(highlighted)
	highlighted.Push(fenceElement)
	highlighted.OnText("x = 1", "fence")
	highlighted.Pop()
	fenceElement.OnLeave(highlighted)
	if got := fenceElement.Text.Plain(); got != "x = 1" {
		t.Errorf("highlighted fence plain = %q", got)
	}
	if len(fenceElement.Text.Spans()) == 0 {
		t.Errorf("highlighted fence has no spans")
	}

	// Theme defaults to monokai and an empty lexer produces no syntax highlighter.
	defaultTheme, _ := markdownTestContext(t, "python", "")
	if defaultTheme.syntax == nil {
		t.Errorf("context with lexer has nil syntax")
	}
	noSyntax, _ := markdownTestContext(t, "", "emacs")
	if noSyntax.syntax != nil {
		t.Errorf("context without lexer has non-nil syntax")
	}
}

func TestMarkdownTextElements(t *testing.T) {
	context, console := markdownTestContext(t, "", "")

	paragraph := NewParagraph(geometry.JustifyCenter)
	if paragraph.StyleName != "markdown.paragraph" || paragraph.Justify != geometry.JustifyCenter {
		t.Errorf("NewParagraph = %+v", paragraph)
	}
	if paragraph.Text != nil {
		t.Errorf("paragraph Text should be nil before OnEnter")
	}
	paragraph.OnEnter(context)
	if paragraph.Text == nil {
		t.Fatal("paragraph Text is nil after OnEnter")
	}
	paragraph.OnText(context, "hello ")
	textValue := *core.NewText("big")
	paragraph.OnText(context, &textValue)
	paragraph.OnText(context, *core.NewText("!"))
	paragraph.OnText(context, nil)
	paragraph.OnLeave(context)
	if got := paragraph.Text.Plain(); got != "hello big!" {
		t.Errorf("paragraph plain = %q, want %q", got, "hello big!")
	}
	options := console.Options()
	rendered := markdownTestSegmentsText(paragraph.Render(console, options))
	if !strings.Contains(rendered, "hello big!") {
		t.Errorf("paragraph render = %q", rendered)
	}

	unentered := NewParagraph(geometry.JustifyLeft)
	unentered.OnText(context, "late")
	if unentered.Text == nil || unentered.Text.Plain() != "late" {
		t.Errorf("OnText before OnEnter = %#v", unentered.Text)
	}

	heading := NewHeading("h1")
	if heading.Tag != "h1" || heading.StyleName != "markdown.h1" {
		t.Errorf("NewHeading = %+v", heading)
	}
	if heading.Text != nil {
		t.Errorf("heading Text should be nil before OnEnter")
	}
	heading.OnEnter(context)
	if context.StyleStack.Depth() != 2 {
		t.Errorf("heading OnEnter style stack depth = %d, want 2", context.StyleStack.Depth())
	}
	heading.OnText(context, "Title")
	heading.OnLeave(context)
	if context.StyleStack.Depth() != 1 {
		t.Errorf("heading OnLeave style stack depth = %d, want 1", context.StyleStack.Depth())
	}
	if got := heading.Text.Plain(); got != "Title" {
		t.Errorf("heading plain = %q", got)
	}
	rendered = markdownTestSegmentsText(heading.Render(console, options))
	if !strings.Contains(rendered, "Title") {
		t.Errorf("heading render = %q", rendered)
	}
	unknownHeading := NewHeading("h9")
	unknownHeading.OnEnter(context)
	unknownHeading.OnText(context, "Odd")
	unknownHeading.OnLeave(context)
	if rendered := markdownTestSegmentsText(unknownHeading.Render(console, options)); !strings.Contains(rendered, "Odd") {
		t.Errorf("unknown heading render = %q", rendered)
	}

	codeBlock := NewCodeBlock("python", "monokai")
	if codeBlock.LexerName != "python" || codeBlock.Theme != "monokai" || codeBlock.StyleName != "markdown.code_block" {
		t.Errorf("NewCodeBlock = %+v", codeBlock)
	}
	codeBlock.OnEnter(context)
	codeBlock.OnText(context, "x = 1\n")
	codeBlock.OnLeave(context)
	if got := codeBlock.Text.Plain(); got != "x = 1\n" {
		t.Errorf("code block plain = %q", got)
	}
	codeSegments := codeBlock.Render(console, options)
	if len(codeSegments) == 0 {
		t.Errorf("code block render returned no segments")
	}
	if rendered := markdownTestSegmentsText(codeSegments); !strings.Contains(rendered, "x") {
		t.Errorf("code block render = %q", rendered)
	}

	rule := NewHorizontalRule()
	if rule.NewLine() {
		t.Errorf("HorizontalRule.NewLine() = true, want false")
	}
	ruleSegments := rule.Render(console, options)
	if rendered := markdownTestSegmentsText(ruleSegments); !strings.Contains(rendered, "-") {
		t.Errorf("horizontal rule render = %q", rendered)
	}
}

func TestMarkdownBlockQuoteListAndTable(t *testing.T) {
	context, console := markdownTestContext(t, "", "")
	options := console.Options()

	quote := NewBlockQuote()
	if quote.Elements == nil || quote.StyleName != "markdown.block_quote" {
		t.Errorf("NewBlockQuote = %+v", quote)
	}
	quote.OnEnter(context)
	quoted := NewParagraph(geometry.JustifyLeft)
	quoted.Text = core.NewText("quoted text")
	if quote.OnChildClose(context, quoted) {
		t.Errorf("BlockQuote.OnChildClose returned true")
	}
	quote.OnLeave(context)
	if quote.Elements.Len() != 1 {
		t.Errorf("BlockQuote elements = %d, want 1", quote.Elements.Len())
	}
	quoteSegments := quote.Render(console, options)
	if len(quoteSegments) == 0 || quoteSegments[0].Text != "▌ " {
		t.Errorf("block quote first segment = %#v", quoteSegments)
	}
	if rendered := markdownTestSegmentsText(quoteSegments); !strings.Contains(rendered, "quoted text") {
		t.Errorf("block quote render = %q", rendered)
	}

	item := NewListItem()
	if item.Elements == nil || item.StyleName != "markdown.item" {
		t.Errorf("NewListItem = %+v", item)
	}
	item.OnEnter(context)
	itemParagraph := NewParagraph(geometry.JustifyLeft)
	itemParagraph.OnEnter(context)
	itemParagraph.OnText(context, "entry")
	itemParagraph.OnLeave(context)
	if item.OnChildClose(context, itemParagraph) {
		t.Errorf("ListItem.OnChildClose returned true")
	}
	item.OnLeave(context)
	if item.Elements.Len() != 1 {
		t.Errorf("ListItem elements = %d, want 1", item.Elements.Len())
	}

	bulletList := NewListElement("bullet_list_open", nil)
	if bulletList.ListType != "bullet_list_open" || bulletList.ListStart != nil {
		t.Errorf("NewListElement = %+v", bulletList)
	}
	if bulletList.OnChildClose(context, item) {
		t.Errorf("ListElement.OnChildClose returned true")
	}
	if len(bulletList.Items) != 1 {
		t.Errorf("bullet list items = %d, want 1", len(bulletList.Items))
	}
	bulletRendered := markdownTestSegmentsText(bulletList.Render(console, options))
	if !strings.Contains(bulletRendered, "entry") || !strings.Contains(bulletRendered, "•") {
		t.Errorf("bullet list render = %q", bulletRendered)
	}
	bulletSegments := item.RenderBullet(console, options)
	if len(bulletSegments) == 0 || bulletSegments[0].Text != " • " {
		t.Errorf("RenderBullet first segment = %#v", bulletSegments)
	}

	start := 3
	orderedList := NewListElement("ordered_list_open", &start)
	if orderedList.OnChildClose(context, item) {
		t.Errorf("ordered ListElement.OnChildClose returned true")
	}
	orderedRendered := markdownTestSegmentsText(orderedList.Render(console, options))
	if !strings.Contains(orderedRendered, "3") || !strings.Contains(orderedRendered, "entry") {
		t.Errorf("ordered list render = %q", orderedRendered)
	}
	numberSegments := item.RenderNumber(console, options, 7, 9)
	if len(numberSegments) == 0 || !strings.Contains(numberSegments[0].Text, "7") {
		t.Errorf("RenderNumber first segment = %#v", numberSegments)
	}

	// Table elements assembled manually.
	table := NewTableElement()
	header := NewTableHeaderElement()
	headerRow := NewTableRowElement()
	headerCell := NewTableDataElement(geometry.JustifyCenter)
	headerCell.OnText(context, "Head")
	if headerCell.Content.Plain() != "Head" || headerCell.Justify != geometry.JustifyCenter {
		t.Errorf("header cell = %+v", headerCell)
	}
	if headerRow.OnChildClose(context, headerCell) {
		t.Errorf("TableRowElement.OnChildClose returned true")
	}
	if header.OnChildClose(context, headerRow) {
		t.Errorf("TableHeaderElement.OnChildClose returned true")
	}
	if table.OnChildClose(context, header) {
		t.Errorf("TableElement.OnChildClose(header) returned true")
	}
	body := NewTableBodyElement()
	bodyRow := NewTableRowElement()
	bodyCell := NewTableDataElement(geometry.JustifyRight)
	bodyCell.OnText(context, core.NewText("B"))
	bodyCell.OnText(context, *core.NewText("2"))
	bodyCell.OnText(context, nil)
	if got := bodyCell.Content.Plain(); got != "B2" {
		t.Errorf("body cell plain = %q", got)
	}
	bodyRow.OnChildClose(context, bodyCell)
	body.OnChildClose(context, bodyRow)
	table.OnChildClose(context, body)
	if len(body.Rows) != 1 || len(header.Row.Cells) != 1 || len(table.Header.Row.Cells) != 1 {
		t.Errorf("table assembly failed: header=%#v body=%#v", header, body)
	}
	tableRendered := markdownTestSegmentsText(table.Render(console, options))
	if !strings.Contains(tableRendered, "Head") || !strings.Contains(tableRendered, "B2") {
		t.Errorf("table render = %q", tableRendered)
	}

	// Table justification attribute parsing.
	justifyCases := []struct {
		style string
		want  geometry.JustifyMethod
	}{
		{"text-align:right", geometry.JustifyRight},
		{"text-align:center", geometry.JustifyCenter},
		{"text-align:left", geometry.JustifyLeft},
		{"", geometry.JustifyDefault},
		{"color:red", geometry.JustifyDefault},
	}
	for _, tc := range justifyCases {
		token := &MarkdownToken{Type: "td_open", Attrs: map[string]any{"style": tc.style}}
		if got := mdTableDataJustify(token); got != tc.want {
			t.Errorf("mdTableDataJustify(%q) = %q, want %q", tc.style, got, tc.want)
		}
	}

	// Wrong child types panic with a console error.
	badChild := NewParagraph(geometry.JustifyLeft)
	panicCases := []struct {
		name string
		fn   func()
	}{
		{"table", func() { table.OnChildClose(context, badChild) }},
		{"header", func() { header.OnChildClose(context, badChild) }},
		{"body", func() { body.OnChildClose(context, badChild) }},
		{"row", func() { headerRow.OnChildClose(context, badChild) }},
		{"list", func() { bulletList.OnChildClose(context, badChild) }},
	}
	for _, tc := range panicCases {
		t.Run("panic_"+tc.name, func(t *testing.T) {
			if recovered := syntaxTestPanic(tc.fn); recovered == nil {
				t.Errorf("%s OnChildClose did not panic", tc.name)
			}
		})
	}
}

func TestMarkdownLinkAndImage(t *testing.T) {
	context, console := markdownTestContext(t, "", "")
	options := console.Options()

	link := NewLink("example", "http://example.com")
	if link.Text == nil || link.Text.Plain() != "example" || link.Href != "http://example.com" {
		t.Errorf("NewLink = %+v", link)
	}

	image := NewImageItem("/path/to/progress.gif", true)
	if image.NewLine() {
		t.Errorf("ImageItem.NewLine() = true, want false")
	}
	if image.Destination != "/path/to/progress.gif" || !image.Hyperlinks || image.StyleName != "none" {
		t.Errorf("NewImageItem = %+v", image)
	}
	image.OnEnter(context)
	if image.Link != nil {
		t.Errorf("image Link = %v, want nil without link style", *image.Link)
	}
	image.OnText(context, "alt text")
	image.OnLeave(context)
	if got := image.Text.Plain(); got != "alt text" {
		t.Errorf("image text = %q", got)
	}
	rendered := markdownTestSegmentsText(image.Render(console, options))
	if !strings.Contains(rendered, "🌆 ") || !strings.Contains(rendered, "alt text") {
		t.Errorf("image render = %q", rendered)
	}
	// With hyperlinks enabled the image links to its destination when there is
	// no surrounding link style.
	imageLink := ""
	for _, segment := range image.Render(console, options) {
		if segment.Style != nil && segment.Style.Link != nil {
			imageLink = *segment.Style.Link
		}
	}
	if imageLink != "/path/to/progress.gif" {
		t.Errorf("image hyperlink = %q, want /path/to/progress.gif", imageLink)
	}

	// Image without alt text falls back to the last path component.
	fallback := NewImageItem("a/b/picture.png", false)
	fallback.OnEnter(context)
	fallback.OnLeave(context)
	fallbackRendered := markdownTestSegmentsText(fallback.Render(console, options))
	if !strings.Contains(fallbackRendered, "picture.png") {
		t.Errorf("fallback image render = %q", fallbackRendered)
	}
	for _, segment := range fallback.Render(console, options) {
		if segment.Style != nil && segment.Style.Link != nil {
			t.Errorf("non-hyperlink image rendered a link: %v", segment.Style)
		}
	}

	// Image inside an active link picks up the link URL.
	linkContext, _ := markdownTestContext(t, "", "")
	linkContext.EnterStyle(stylepkg.NewStyle(stylepkg.WithLink("http://link.example/")))
	linked := NewImageItem("img.png", true)
	linked.OnEnter(linkContext)
	if linked.Link == nil || *linked.Link != "http://link.example/" {
		t.Errorf("linked image Link = %v, want http://link.example/", linked.Link)
	}
	linked.OnLeave(linkContext)

	titleCases := map[string]string{
		"/path/to/progress.gif": "progress.gif",
		"picture.png":           "picture.png",
		"https://x/y/z/":        "z",
		"/":                     "",
		"":                      "",
	}
	for destination, want := range titleCases {
		if got := mdImageTitle(destination); got != want {
			t.Errorf("mdImageTitle(%q) = %q, want %q", destination, got, want)
		}
	}
}

func TestMarkdownUnknownElement(t *testing.T) {
	element := &UnknownElement{}
	var console core.Console
	var options geometry.ConsoleOptions
	if !element.NewLine() {
		t.Errorf("UnknownElement.NewLine() = false, want true")
	}
	if element.Render(console, options) != nil {
		t.Errorf("UnknownElement.Render returned segments")
	}
	element.OnEnter(nil)
	element.OnText(nil, "text")
	element.OnLeave(nil)
	if !element.OnChildClose(nil, nil) {
		t.Errorf("UnknownElement.OnChildClose() = false, want true")
	}
}

type markdownTestCustomElement struct {
	markdownElementBase
	text strings.Builder
}

func (e *markdownTestCustomElement) OnText(context *MarkdownContext, text any) {
	fmt.Fprint(&e.text, text)
}

func (e *markdownTestCustomElement) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	return []core.Segment{{Text: "CUSTOM:" + e.text.String()}}
}

func TestMarkdownCustomElementsAndInlines(t *testing.T) {
	markdown := NewMarkdown("Hello world\n")
	markdown.Elements = map[string]MarkdownElementFactory{
		"paragraph_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
			return &markdownTestCustomElement{}
		},
	}
	output := markdownTestRenderPlain(t, markdown)
	if !strings.Contains(output, "CUSTOM:Hello world") {
		t.Errorf("custom element output = %q", output)
	}

	// Removing the default paragraph mapping falls back to UnknownElement.
	unknownMarkdown := NewMarkdown("Hidden text\n")
	unknownMarkdown.Elements = map[string]MarkdownElementFactory{}
	output = markdownTestRenderPlain(t, unknownMarkdown)
	if strings.Contains(output, "Hidden text") {
		t.Errorf("UnknownElement rendered text: %q", output)
	}

	// Inlines can be overridden: removing "em" from the inline tag set makes
	// emphasis tokens fall through to UnknownElement.
	inlineMarkdown := NewMarkdown("*em* plain\n")
	inlineMarkdown.Inlines = map[string]bool{"strong": true}
	output = markdownTestRenderPlain(t, inlineMarkdown)
	if strings.Contains(output, "em") {
		t.Errorf("overridden Inlines still rendered em text: %q", output)
	}
	if !strings.Contains(output, "plain") {
		t.Errorf("overridden Inlines output missing plain text: %q", output)
	}

	// Keeping "em" enabled renders the emphasis text.
	defaultInline := NewMarkdown("*em* plain\n")
	output = markdownTestRenderPlain(t, defaultInline)
	if !strings.Contains(output, "em") || !strings.Contains(output, "plain") {
		t.Errorf("default inline output = %q", output)
	}
}

func TestMarkdownUnescapeAll(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"plain", "plain", "plain"},
		{"escapes", `\*foo\*`, "*foo*"},
		{"backslash", `\\`, `\`},
		{"backslash_plain", `\a`, `\a`},
		{"named_amp", "&amp;", "&"},
		{"decimal", "&#65;", "A"},
		{"hex_lower", "&#x41;", "A"},
		{"hex_upper", "&#X41;", "A"},
		{"invalid_zero", "&#0;", "&#0;"},
		{"invalid_surrogate", "&#xD800;", "&#xD800;"},
		{"invalid_large_decimal", "&#999999999;", "&#999999999;"},
		{"unknown_named", "&unknown;", "&unknown;"},
		{"empty_named", "&;", "&;"},
		{"amp_end", "&", "&"},
		{"amp_no_semicolon", "&amp", "&amp"},
		{"hex_invalid", "&#xZZ;", "&#xZZ;"},
		{"hex_no_semicolon", "&#x41", "&#x41"},
		{"mixed", `a\*b&amp;c`, "a*b&c"},
		{"copy", "&copy;", "\u00a9"},
		{"notin", "&notin;", "\u2209"},
		{"emoji", "&#x1F600;", "\U0001F600"},
		{"max_invalid", "&#x10FFFF;", "&#x10FFFF;"},
		{"out_of_range", "&#x110000;", "&#x110000;"},
		{"amp_lt_gt", "&amp;&lt;&gt;", "&<>"},
		{"escaped_amp", `\&amp;`, "&amp;"},
		{"double_amp", "&&amp;", "&&"},
		{"case_AMP", "&AMP;", "&"},
		{"case_Amp", "&Amp;", "&Amp;"},
		{"case_COPY", "&COPY;", "\u00a9"},
		{"case_Copy", "&Copy;", "&Copy;"},
		{"not_equal_tilde", "&NotEqualTilde;", "\u2242\u0338"},
		{"notinva", "&notinva;", "\u2209"},
		{"not", "&not;", "\u00ac"},
		{"digits_eight", "&#12345678;", "&#12345678;"},
		{"hex_eight", "&#x12345678;", "&#x12345678;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mdUnescapeAll(tc.input); got != tc.want {
				t.Errorf("mdUnescapeAll(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestMarkdownEntityHelpers(t *testing.T) {
	validity := map[int]bool{
		0: false, 1: false, 8: false, 9: true, 10: true, 11: false,
		12: true, 13: true, 14: false, 31: false, 32: true,
		127: false, 128: false, 159: false, 160: true,
		0x10000: true, 0x1F600: true,
		0xD800: false, 0xDFFF: false, 0xFDD0: false, 0xFDEF: false,
		0xFFFE: false, 0xFFFF: false, 0x10FFFF: false, 0x110000: false, -1: false,
	}
	for code, want := range validity {
		if got := mdIsValidEntityCode(code); got != want {
			t.Errorf("mdIsValidEntityCode(%d) = %v, want %v", code, got, want)
		}
	}

	replacementCases := []struct {
		name     string
		value    string
		index    int
		wantEnd  int
		wantText string
		wantOK   bool
	}{
		{"named", "x&amp;y", 1, 6, "&", true},
		{"decimal", "&#65;", 0, 5, "A", true},
		{"hex", "&#x41;", 0, 6, "A", true},
		{"hex_upper", "&#X41;", 0, 6, "A", true},
		{"invalid_zero", "&#0;", 0, 0, "", false},
		{"invalid_surrogate", "&#xD800;", 0, 0, "", false},
		{"unknown_named", "&unknown;", 0, 0, "", false},
		{"amp_only", "&", 0, 0, "", false},
		{"amp_at_end", "a&", 1, 0, "", false},
		{"missing_semicolon", "&amp", 0, 0, "", false},
		{"empty_named", "&;", 0, 0, "", false},
		{"named_prefix", "&amp;x", 0, 5, "&", true},
		{"max_invalid", "&#x10FFFF;", 0, 0, "", false},
	}
	for _, tc := range replacementCases {
		t.Run(tc.name, func(t *testing.T) {
			end, text, ok := mdReplaceEntityAt(tc.value, tc.index)
			if ok != tc.wantOK {
				t.Fatalf("mdReplaceEntityAt(%q, %d) ok = %v, want %v", tc.value, tc.index, ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if end != tc.wantEnd || text != tc.wantText {
				t.Errorf("mdReplaceEntityAt(%q, %d) = (%d, %q), want (%d, %q)",
					tc.value, tc.index, end, text, tc.wantEnd, tc.wantText)
			}
		})
	}

	for _, ch := range []byte{'0', '9', 'a', 'f', 'A', 'F'} {
		if !mdIsHexDigit(ch) {
			t.Errorf("mdIsHexDigit(%q) = false, want true", ch)
		}
	}
	for _, ch := range []byte{'/', ':', 'g', 'G', 'z', '%', ' '} {
		if mdIsHexDigit(ch) {
			t.Errorf("mdIsHexDigit(%q) = true, want false", ch)
		}
	}
}

func TestMarkdownURLHelpers(t *testing.T) {
	validateCases := []struct {
		url  string
		want bool
	}{
		{"http://example.com", true},
		{"javascript:alert(1)", false},
		{"JaVaScRiPt:alert(1)", false},
		{"  javascript:alert(1)", false},
		{"vbscript:msgbox(1)", false},
		{"file:///etc/passwd", false},
		{"data:text/html,x", false},
		{"data:image/png;base64,xx", true},
		{"data:image/svg+xml,x", false},
		{"DATA:IMAGE/JPEG;base64,xx", true},
		{"data:image/webp;base64,x", true},
		{"data:image/gif;base64,x", true},
		{"mailto:a@b.com", true},
		{"/relative", true},
	}
	for _, tc := range validateCases {
		if got := mdValidateLink(tc.url); got != tc.want {
			t.Errorf("mdValidateLink(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}

	encodeCases := []struct {
		value string
		want  string
	}{
		{"", ""},
		{"http://example.com/a b", "http://example.com/a%20b"},
		{"a%20b", "a%20b"},
		{"a%2fb", "a%2fb"},
		{"a%2Fb", "a%2Fb"},
		{"a%ZZb", "a%25ZZb"},
		{"caf\u00e9", "caf%C3%A9"},
		{"a[b]c", "a%5Bb%5Dc"},
		{`a\b`, "a%5Cb"},
		{"x?y=1&z=2#frag", "x?y=1&z=2#frag"},
		{"mailto:user@example.com", "mailto:user@example.com"},
		{"a+b", "a+b"},
		{"100%", "100%25"},
		{"a-b_c.d!e~f*g'h(i)", "a-b_c.d!e~f*g'h(i)"},
	}
	for _, tc := range encodeCases {
		if got := mdEncodeURL(tc.value, ";/?:@&=+$,#"); got != tc.want {
			t.Errorf("mdEncodeURL(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
	decodeCases := []struct {
		value string
		want  string
	}{
		{"a%20b", "a b"},
		{"a%2Fb", "a%2Fb"},
		{"a%2fb", "a%2Fb"},
		{"a%41b", "aAb"},
		{"a%25b", "a%25b"},
		{"a%ZZb", "a%ZZb"},
		{"caf%C3%A9", "caf\u00e9"},
		{"100%", "100%"},
		{"a%3Fb", "a%3Fb"},
		{"plain", "plain"},
		{"%00", "\x00"},
		{"%C3%A9", "\u00e9"},
		{"%E2%82%AC", "\u20ac"},
		{"%C3%28", "\uFFFD("},
		{"%E9", "\uFFFD"},
		{"%C0%80", "\uFFFD\uFFFD"},
		{"%FF", "\uFFFD"},
		{"%F0%9F%98%80", "\U0001F600"},
		{"a%2fb%41", "a%2FbA"},
		{"%25", "%25"},
		{"%2525", "%2525"},
		{"%41%42", "AB"},
		{"%2g", "%2g"},
		{"%%41", "%A"},
		{"a%C3", "a\uFFFD"},
		{"%ED%A0%80", "\uFFFD\uFFFD\uFFFD"},
		{"%E0%80%80", "\uFFFD\uFFFD\uFFFD"},
	}
	for _, tc := range decodeCases {
		if got := mdDecodeURL(tc.value, ";/?:@&=+$,#%"); got != tc.want {
			t.Errorf("mdDecodeURL(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}

	if got := mdNormalizeLink("http://example.com/a b"); got != "http://example.com/a%20b" {
		t.Errorf("mdNormalizeLink = %q", got)
	}
	if got := mdNormalizeLink("caf\u00e9"); got != "caf%C3%A9" {
		t.Errorf("mdNormalizeLink unicode = %q", got)
	}
	if got := mdNormalizeLinkText("a%20b%2Fc"); got != "a b%2Fc" {
		t.Errorf("mdNormalizeLinkText = %q", got)
	}
	if got := mdNormalizeLinkText("caf%C3%A9"); got != "caf\u00e9" {
		t.Errorf("mdNormalizeLinkText unicode = %q", got)
	}
	if got := mdNormalizeLinkText("100%"); got != "100%" {
		t.Errorf("mdNormalizeLinkText trailing percent = %q", got)
	}
	if got := mdNormalizeLinkText("a%25b"); got != "a%25b" {
		t.Errorf("mdNormalizeLinkText escaped percent = %q", got)
	}
	if got := mdNormalizeLinkText("a%2fb"); got != "a%2Fb" {
		t.Errorf("mdNormalizeLinkText canonical escape = %q", got)
	}
}

func TestMarkdownLinkDestinationAndTitleHelpers(t *testing.T) {
	destinationCases := []struct {
		name    string
		value   string
		wantOK  bool
		wantPos int
		wantStr string
	}{
		{"angle_escape", `<a\>b>`, true, 6, "a>b"},
		{"balanced", "a(b)c", true, 5, "a(b)c"},
		{"unbalanced", "a(b", false, 0, ""},
		{"space", "a b", true, 1, "a"},
		{"escaped_paren", `a\)b`, true, 4, "a)b"},
		{"angle_space", "<a b>", true, 5, "a b"},
		{"angle_escaped_space", `<a\ b>`, true, 6, `a\ b`},
		{"escaped_open", `a\(b)`, true, 4, "a(b"},
		{"empty_parens", "()", true, 2, "()"},
		{"empty_angle", "<>", true, 2, ""},
		{"newline", "a\nb", true, 1, "a"},
		{"escaped_newline", "a\\\nb", true, 4, "a\\\nb"},
		{"too_deep", "(((((((((((((((((((((((((((((((((((((((", false, 0, ""},
		{"angle_newline", "<a\nb>", false, 0, ""},
		{"angle_unclosed", "<abc", false, 0, ""},
	}
	for _, tc := range destinationCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, runes := range []bool{false, true} {
				var result mdLinkDestination
				if runes {
					src := []rune(tc.value)
					result = mdParseLinkDestinationRunes(src, 0, len(src))
				} else {
					result = mdParseLinkDestination(tc.value, 0, len(tc.value))
				}
				if result.OK != tc.wantOK || result.Pos != tc.wantPos || result.Str != tc.wantStr {
					t.Errorf("runes=%v: got (%v, %d, %q), want (%v, %d, %q)",
						runes, result.OK, result.Pos, result.Str, tc.wantOK, tc.wantPos, tc.wantStr)
				}
			}
		})
	}

	titleCases := []struct {
		name         string
		value        string
		wantOK       bool
		wantContinue bool
		wantPos      int
		wantStr      string
		wantMarker   rune
	}{
		{"double", `"title"`, true, false, 7, "title", '"'},
		{"single", `'title'`, true, false, 7, "title", '\''},
		{"paren", `(title)`, true, false, 7, "title", ')'},
		{"escaped_quote", `"a\"b"`, true, false, 6, `a"b`, '"'},
		{"newline", "\"a\nb\"", true, false, 5, "a\nb", '"'},
		{"empty", `""`, true, false, 2, "", '"'},
		{"unclosed", `"unclosed`, false, true, 0, "unclosed", '"'},
		{"nested_paren", `(a(b))`, false, false, 0, "", ')'},
		{"nested_paren2", `(a(b)`, false, false, 0, "", ')'},
		{"invalid_start", `abc"`, false, false, 0, "", 0},
		{"empty_input", "", false, false, 0, "", 0},
	}
	for _, tc := range titleCases {
		t.Run(tc.name, func(t *testing.T) {
			src := []rune(tc.value)
			got := mdParseLinkTitle(tc.value, 0, len(src), nil)
			gotRunes := mdParseLinkTitleRunes(src, 0, len(src), nil)
			for _, result := range []mdLinkTitleState{got, gotRunes} {
				if result.OK != tc.wantOK || result.CanContinue != tc.wantContinue || result.Pos != tc.wantPos ||
					result.Str != tc.wantStr || result.Marker != tc.wantMarker {
					t.Errorf("got (%v, %v, %d, %q, %q), want (%v, %v, %d, %q, %q)",
						result.OK, result.CanContinue, result.Pos, result.Str, result.Marker,
						tc.wantOK, tc.wantContinue, tc.wantPos, tc.wantStr, tc.wantMarker)
				}
			}
		})
	}

	// Continuation of an unclosed title across a new line.
	first := mdParseLinkTitleRunes([]rune(`"abc`), 0, 4, nil)
	if first.OK || !first.CanContinue || first.Str != "abc" || first.Marker != '"' {
		t.Fatalf("first title state = %+v", first)
	}
	continuedRunes := []rune("\"abc\ndef\"")
	continued := mdParseLinkTitleRunes(continuedRunes, 4, len(continuedRunes), &first)
	if !continued.OK || continued.CanContinue || continued.Pos != 9 || continued.Str != "abc\ndef" || continued.Marker != '"' {
		t.Errorf("continued title state = %+v", continued)
	}
	unclosedRunes := []rune("\"abc\ndef")
	unclosed := mdParseLinkTitleRunes(unclosedRunes, 4, len(unclosedRunes), &first)
	if unclosed.OK || !unclosed.CanContinue || unclosed.Str != "abc\ndef" || unclosed.Marker != '"' {
		t.Errorf("unclosed continued title state = %+v", unclosed)
	}

	src := []rune("abc")
	if got := mdCharCodeAtRunes(src, 1); got != int('b') {
		t.Errorf("mdCharCodeAtRunes valid = %d", got)
	}
	for _, pos := range []int{-1, 3, 100} {
		if got := mdCharCodeAtRunes(src, pos); got != -1 {
			t.Errorf("mdCharCodeAtRunes(%d) = %d, want -1", pos, got)
		}
	}
}

func TestMarkdownUtilityHelpers(t *testing.T) {
	if got := mdTrim(" \t\nhello\u00a0\u2003 "); got != "hello" {
		t.Errorf("mdTrim = %q", got)
	}
	if got := mdTrim(""); got != "" {
		t.Errorf("mdTrim empty = %q", got)
	}
	referenceCases := map[string]string{
		"  Foo   Bar\t":  "FOO BAR",
		"foo\u00a0bar":   "FOO BAR",
		"":               "",
		"  A \u2003 B  ": "A B",
		"Already":        "ALREADY",
	}
	for input, want := range referenceCases {
		if got := mdNormalizeReference(input); got != want {
			t.Errorf("mdNormalizeReference(%q) = %q, want %q", input, got, want)
		}
	}
	trimRunes := map[rune]bool{
		' ': true, '\t': true, '\n': true, '\u00a0': true, '\u2003': true, '\u3000': true,
		'a': false, '\u200b': false,
	}
	for r, want := range trimRunes {
		if got := mdIsTrimRune(r); got != want {
			t.Errorf("mdIsTrimRune(%q) = %v, want %v", r, got, want)
		}
	}
	whiteSpaceRunes := map[rune]bool{
		' ': true, '\t': true, '\u202f': true, '\u205f': true, '\u3000': true,
		'a': false, '\u200b': false, '\u2028': false,
	}
	for r, want := range whiteSpaceRunes {
		if got := mdIsWhiteSpaceRune(r); got != want {
			t.Errorf("mdIsWhiteSpaceRune(%q) = %v, want %v", r, got, want)
		}
	}
	if !mdIsMdAsciiPunct('*') || mdIsMdAsciiPunct('a') || mdIsMdAsciiPunct('\u00e9') {
		t.Errorf("mdIsMdAsciiPunct results are wrong")
	}
	if !mdIsPunctRune('!') || !mdIsPunctRune('$') || mdIsPunctRune('a') {
		t.Errorf("mdIsPunctRune results are wrong")
	}

	listStartCases := []struct {
		name  string
		attrs map[string]any
		want  int
	}{
		{"nil_attrs", nil, 1},
		{"empty_attrs", map[string]any{}, 1},
		{"int", map[string]any{"start": 3}, 3},
		{"int64", map[string]any{"start": int64(4)}, 4},
		{"float64", map[string]any{"start": 5.9}, 5},
		{"string", map[string]any{"start": "7"}, 7},
		{"bad_string", map[string]any{"start": "bad"}, 1},
		{"bool", map[string]any{"start": true}, 1},
	}
	for _, tc := range listStartCases {
		token := &MarkdownToken{Type: "ordered_list_open", Attrs: tc.attrs}
		got := mdTokenListStart(token)
		if got == nil || *got != tc.want {
			t.Errorf("%s: mdTokenListStart = %v, want %d", tc.name, got, tc.want)
		}
	}

	var base markdownElementBase
	if !base.NewLine() {
		t.Errorf("base.NewLine() = false")
	}
	base.OnEnter(nil)
	base.OnText(nil, "ignored")
	base.OnLeave(nil)
	if !base.OnChildClose(nil, nil) {
		t.Errorf("base.OnChildClose() = false")
	}
	if base.Render(nil, geometry.ConsoleOptions{}) != nil {
		t.Errorf("base.Render() returned segments")
	}
}

func TestSyntaxDedentAndExpandTabs(t *testing.T) {
	dedentCases := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"    a\n    b\n", "a\nb\n"},
		{"  a\n    b\n", "a\n  b\n"},
		{"\n  a\n \n", "\na\n\n"},
		{"    a\n\tb\n", "    a\n\tb\n"},
		{"\ta\n\t b\n", "a\n b\n"},
		{"a\n  b\n", "a\n  b\n"},
		{"   \n\t\n", "\n\n"},
		{"  a\n\n    b", "a\n\n  b"},
	}
	for _, tc := range dedentCases {
		if got := syntaxpkg.SyntaxDedent(tc.input); got != tc.want {
			t.Errorf("syntaxDedent(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
	expandCases := []struct {
		input   string
		tabSize int
		want    string
	}{
		{"", 4, ""},
		{"\tx", 0, "x"},
		{"\tx", 2, "  x"},
		{"\tx", 4, "    x"},
		{"a\tb", 0, "ab"},
		{"a\tb", 2, "a b"},
		{"a\tb", 4, "a   b"},
		{"abcd\te", 0, "abcde"},
		{"abcd\te", 2, "abcd  e"},
		{"abcd\te", 4, "abcd    e"},
		{"a\t\tb", 0, "ab"},
		{"a\t\tb", 2, "a   b"},
		{"a\t\tb", 4, "a       b"},
		{"a\n\tx", 0, "a\nx"},
		{"a\n\tx", 2, "a\n  x"},
		{"a\n\tx", 4, "a\n    x"},
		{"a\r\tx", 0, "a\rx"},
		{"a\r\tx", 2, "a\r  x"},
		{"a\r\tx", 4, "a\r    x"},
		{"a\x08\tx", 2, "a\x08  x"},
		{"a\x08\tx", 4, "a\x08  x"},
		{"ab\x08\tx", 4, "ab\x08 x"},
		{"abc\x08\tx", 4, "abc\x08    x"},
		{"a\x0b\tx", 4, "a\x0b  x"},
		{"no tabs here\n", 4, "no tabs here\n"},
	}
	for _, tc := range expandCases {
		if got := syntaxpkg.SyntaxExpandTabs(tc.input, tc.tabSize); got != tc.want {
			t.Errorf("syntaxExpandTabs(%q, %d) = %q, want %q", tc.input, tc.tabSize, got, tc.want)
		}
	}
}

func TestSyntaxCodeIndexForPosition(t *testing.T) {
	offsets := []int{0, 4, 8, 9} // "abc\ndef\n"
	cases := []struct {
		name   string
		line   int
		column int
		want   int
		wantOK bool
	}{
		{"line1_col0", 1, 0, 0, true},
		{"line1_col2", 1, 2, 2, true},
		{"line1_end", 1, 3, 3, true},
		{"line1_clamp", 1, 10, 3, true},
		{"line1_negative", 1, -5, 0, true},
		{"line2_col0", 2, 0, 4, true},
		{"line2_col2", 2, 2, 6, true},
		{"line2_clamp", 2, 10, 7, true},
		{"line3_col0", 3, 0, 8, true},
		{"line3_clamp", 3, 5, 8, true},
		{"line0", 0, 0, 0, false},
		{"line4", 4, 0, 0, false},
		{"line_negative", -1, 0, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := syntaxpkg.SyntaxCodeIndexForPosition(offsets, syntaxpkg.SyntaxPosition{Line: tc.line, Column: tc.column})
			if ok != tc.wantOK || got != tc.want {
				t.Errorf("got (%d, %v), want (%d, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestSyntaxThemeEdgeCases(t *testing.T) {
	var nilPygments *syntaxpkg.PygmentsSyntaxTheme
	if nilPygments.StyleName() != "" {
		t.Errorf("nil PygmentsSyntaxTheme.StyleName() = %q", nilPygments.StyleName())
	}
	if !nilPygments.GetStyleForToken(syntaxpkg.TokenKeyword).IsNull() {
		t.Errorf("nil PygmentsSyntaxTheme.GetStyleForToken() is not null")
	}
	if !nilPygments.GetBackgroundStyle().IsNull() {
		t.Errorf("nil PygmentsSyntaxTheme.GetBackgroundStyle() is not null")
	}
	var nilANSI *syntaxpkg.ANSISyntaxTheme
	if !nilANSI.GetStyleForToken(syntaxpkg.TokenKeyword).IsNull() {
		t.Errorf("nil ANSISyntaxTheme.GetStyleForToken() is not null")
	}

	if got := syntaxpkg.NewPygmentsSyntaxTheme(42); got.GetBackgroundStyle().Bgcolor == nil || got.GetBackgroundStyle().Bgcolor.Name != "#f8f8f8" {
		t.Errorf("NewPygmentsSyntaxTheme(42) background = %v", got.GetBackgroundStyle())
	}
	if got := syntaxpkg.NewPygmentsSyntaxTheme((*syntaxpkg.PygmentsStyle)(nil)); got.GetBackgroundStyle().Bgcolor == nil || got.GetBackgroundStyle().Bgcolor.Name != "#f8f8f8" {
		t.Errorf("NewPygmentsSyntaxTheme(nil *PygmentsStyle) background = %v", got.GetBackgroundStyle())
	}
	if got, ok := syntaxpkg.SyntaxGetTheme(nil).(*syntaxpkg.PygmentsSyntaxTheme); !ok || got.GetBackgroundStyle().Bgcolor == nil || got.GetBackgroundStyle().Bgcolor.Name != "#f8f8f8" {
		t.Errorf("SyntaxGetTheme(nil) = %#v", syntaxpkg.SyntaxGetTheme(nil))
	}
	if got, ok := syntaxpkg.SyntaxGetTheme((*syntaxpkg.PygmentsStyle)(nil)).(*syntaxpkg.PygmentsSyntaxTheme); !ok || got.GetBackgroundStyle().Bgcolor == nil || got.GetBackgroundStyle().Bgcolor.Name != "#f8f8f8" {
		t.Errorf("SyntaxGetTheme(nil *PygmentsStyle) = %#v", syntaxpkg.SyntaxGetTheme((*syntaxpkg.PygmentsStyle)(nil)))
	}
	if got, ok := syntaxpkg.SyntaxGetTheme(42).(*syntaxpkg.PygmentsSyntaxTheme); !ok || got.GetBackgroundStyle().Bgcolor == nil || got.GetBackgroundStyle().Bgcolor.Name != "#f8f8f8" {
		t.Errorf("SyntaxGetTheme(42) = %#v", syntaxpkg.SyntaxGetTheme(42))
	}
	named := syntaxpkg.PygmentsStyle{Name: "named"}
	if got, ok := syntaxpkg.SyntaxGetTheme(named).(*syntaxpkg.PygmentsSyntaxTheme); !ok || got.StyleName() != "named" {
		t.Errorf("SyntaxGetTheme(named) = %#v", syntaxpkg.SyntaxGetTheme(named))
	}
	ansi := syntaxpkg.NewANSISyntaxTheme(map[syntaxpkg.TokenType]stylepkg.Style{})
	if got := syntaxpkg.SyntaxGetTheme(ansi); got != ansi {
		t.Errorf("SyntaxGetTheme(existing ANSI theme) did not return the same instance")
	}

	rootTheme := syntaxpkg.NewANSISyntaxTheme(map[syntaxpkg.TokenType]stylepkg.Style{syntaxpkg.TokenRoot: stylepkg.MustParseStyle("bold")})
	if got := rootTheme.GetStyleForToken(syntaxpkg.TokenNameVariable); got.String() != "bold" {
		t.Errorf("root style fallback = %q, want bold", got.String())
	}
}

type syntaxTestCustomLexer struct {
	name    string
	aliases []string
	tokens  []syntaxpkg.SyntaxToken
}

func (l *syntaxTestCustomLexer) LexerName() string { return l.name }

func (l *syntaxTestCustomLexer) LexerAliases() []string { return l.aliases }

func (l *syntaxTestCustomLexer) GetTokens(string) []syntaxpkg.SyntaxToken {
	return l.tokens
}

func TestSyntaxCustomLexerInterface(t *testing.T) {
	lexer := &syntaxTestCustomLexer{
		name:    "Custom",
		aliases: []string{"custom"},
		tokens:  []syntaxpkg.SyntaxToken{{Type: syntaxpkg.TokenKeyword, Text: "hello"}},
	}
	syntax := syntaxpkg.NewSyntax("hello", lexer, syntaxpkg.WithSyntaxTheme("monokai"))
	if syntax.Lexer() != lexer {
		t.Errorf("Lexer() did not return custom lexer")
	}
	text := syntax.Highlight("hello")
	if text.Plain() != "hello" {
		t.Errorf("custom lexer plain = %q", text.Plain())
	}
	if spans := text.Spans(); len(spans) != 1 || spans[0].Start != 0 || spans[0].End != 5 {
		t.Errorf("custom lexer spans = %#v", text.Spans())
	}
}

func TestSyntaxFromPathUTF16Surrogates(t *testing.T) {
	directory := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		path := directory + "/" + name
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	validText := "import this\nx = \"\U0001F600\"\n"
	for _, tc := range []struct {
		name      string
		data      []byte
		bigEndian bool
		encoding  string
	}{
		{"le_emoji", markdownTestEncodeUTF16(validText, false), false, "utf-16-le"},
		{"be_emoji", markdownTestEncodeUTF16(validText, true), true, "utf-16-be"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			syntax, err := syntaxpkg.SyntaxFromPath(write(tc.name+".txt", tc.data), syntaxpkg.WithSyntaxEncoding(tc.encoding))
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if syntax.Code != validText {
				t.Errorf("%s: code = %q, want %q", tc.name, syntax.Code, validText)
			}
		})
	}

	invalid := []struct {
		name string
		data []byte
		enc  string
	}{
		{"le_bad_high", []byte{0x00, 0xD8, 0x41, 0x00}, "utf-16-le"},
		{"le_bad_low", []byte{0x00, 0xDC, 0x41, 0x00}, "utf-16-le"},
		{"le_trailing_high", []byte{0x41, 0x00, 0x00, 0xD8}, "utf-16-le"},
		{"le_odd", []byte{0x41, 0x00, 0x42}, "utf-16-le"},
		{"be_bad_pair", []byte{0xD8, 0x00, 0x00, 0x41}, "utf-16-be"},
		{"be_bad_low", []byte{0xDC, 0x00, 0x00, 0x41}, "utf-16-be"},
		{"be_odd", []byte{0x00, 0x41, 0x00}, "utf-16-be"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := syntaxpkg.SyntaxFromPath(write(tc.name+".txt", tc.data), syntaxpkg.WithSyntaxEncoding(tc.enc)); err == nil {
				t.Errorf("%s: expected error", tc.name)
			}
		})
	}
}

// syntaxMarkdownTestConsole builds a console writing to w with a fixed,
// deterministic configuration: truecolor, no environment variables and no
// legacy Windows quirks.
func syntaxMarkdownTestConsole(w io.Writer, opts ...consolepkg.ConsoleOption) core.Console {
	base := []consolepkg.ConsoleOption{
		consolepkg.WithFile(w),
		consolepkg.WithColorSystem("truecolor"),
		consolepkg.WithEnviron(map[string]string{}),
		consolepkg.WithLegacyWindows(false),
	}
	return consolepkg.NewConsole(append(base, opts...)...)
}
