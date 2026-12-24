package rich

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// This file is the foundation smoke test. Every expected value below was
// captured from the Python rich oracle in ref/rich using:
//
//	PYTHONPATH=ref/rich python -c '...'
//
// with a Console configured like smokeTestConsole:
//
//	Console(file=io.StringIO(), force_terminal=True,
//	        color_system="truecolor", width=..., legacy_windows=False,
//	        _environ={}, highlight=False)
//
// The oracle process must be fresh (one per color system) because Python's
// Style.parse / Style._ansi caches leak across color systems in one process.

// smokeTestConsole builds a console matching the Python oracle configuration.
func smokeTestConsole(width int, opts ...ConsoleOption) (*Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []ConsoleOption{
		WithFile(buffer),
		WithForceTerminal(true),
		WithColorSystem("truecolor"),
		WithWidth(width),
		WithLegacyWindows(false),
		WithEnviron(map[string]string{}),
		WithHighlight(false),
	}
	return NewConsole(append(base, opts...)...), buffer
}

// smokeTestPrint prints objects with the oracle console and returns the
// captured output.
func smokeTestPrint(width int, objects []any, opts ...ConsoleOption) string {
	console, buffer := smokeTestConsole(width, opts...)
	console.Print(objects...)
	return buffer.String()
}

// smokeTestLines returns the plain text of every line in a Lines value.
func smokeTestLines(lines *Lines) []string {
	all := lines.All()
	result := make([]string, len(all))
	for index, line := range all {
		result[index] = line.Plain()
	}
	return result
}

func smokeTestCheckLines(t *testing.T, label string, got *Lines, want []string) {
	t.Helper()
	gotLines := smokeTestLines(got)
	if strings.Join(gotLines, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("%s: lines = %q, want %q", label, gotLines, want)
	}
}

// smokeTestSpanStyleString renders a span's style the way Python's str(style)
// does for the style definitions used in these tests.
func smokeTestSpanStyleString(style StyleType) string {
	switch value := style.(type) {
	case nil:
		return "None"
	case string:
		return value
	case Style:
		return value.String()
	case *Style:
		if value == nil {
			return "None"
		}
		return value.String()
	default:
		return fmt.Sprintf("%v", value)
	}
}

func smokeTestFormatSpans(spans []Span) string {
	parts := make([]string, len(spans))
	for index, span := range spans {
		parts[index] = fmt.Sprintf("Span(%d, %d, %s)", span.Start, span.End, smokeTestSpanStyleString(span.Style))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func smokeTestStyleName(style *Style) string {
	if style == nil {
		return "None"
	}
	return style.String()
}

// smokeTestFormatSegmentLines renders lines of segments as
// "{text|style},{text|style};{text|style}", matching the oracle dumps below.
func smokeTestFormatSegmentLines(lines [][]Segment) string {
	lineParts := make([]string, len(lines))
	for lineIndex, line := range lines {
		segmentParts := make([]string, len(line))
		for segmentIndex, segment := range line {
			text := strings.ReplaceAll(segment.Text, "\n", `\n`)
			segmentParts[segmentIndex] = "{" + text + "|" + smokeTestStyleName(segment.Style) + "}"
		}
		lineParts[lineIndex] = strings.Join(segmentParts, ",")
	}
	return strings.Join(lineParts, ";")
}

func smokeTestFormatSegments(segments []Segment) string {
	parts := make([]string, len(segments))
	for index, segment := range segments {
		text := strings.ReplaceAll(segment.Text, "\n", `\n`)
		parts[index] = "{" + text + "|" + smokeTestStyleName(segment.Style) + "}"
	}
	return strings.Join(parts, ",")
}

// ---------------------------------------------------------------------------
// Text plain render
// ---------------------------------------------------------------------------

func TestSmokeTextPlainRender(t *testing.T) {
	// Python oracle: console.print(Text("Hello, World!"))
	const want = "Hello, World!\n"
	if got := smokeTestPrint(30, []any{NewText("Hello, World!")}); got != want {
		t.Errorf("plain Text print = %q, want %q", got, want)
	}

	// The same renderable rendered to segments and joined must agree.
	// Python oracle: list(console.render(Text("Hello, World!"), console.options))
	//   -> [Segment('Hello, World!'), Segment('\n')]
	console, _ := smokeTestConsole(30)
	segments := console.Render(NewText("Hello, World!"), nil)
	var builder strings.Builder
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	if got := builder.String(); got != "Hello, World!\n" {
		t.Errorf("Text render segments = %q, want %q", got, "Hello, World!\n")
	}
}

// ---------------------------------------------------------------------------
// Text with spans and styles
// ---------------------------------------------------------------------------

func TestSmokeTextSpansAndStyles(t *testing.T) {
	// Python oracle:
	//   t = Text("Hello World")
	//   t.stylize("bold red", 0, 5)
	//   t.stylize("italic blue on white", 6, 11)
	//   t.append(" !", "underline green")
	//   console.print(t)
	const want = "\x1b[1;31mHello\x1b[0m \x1b[3;34;47mWorld\x1b[0m\x1b[4;32m !\x1b[0m\n"

	text := NewText("Hello World")
	text.Stylize("bold red", 0, 5)
	text.Stylize("italic blue on white", 6, 11)
	text.Append(" !", "underline green")
	if got := smokeTestPrint(30, []any{text}); got != want {
		t.Errorf("styled Text print = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// Markup rendering (styles, emoji, escaping, links)
// ---------------------------------------------------------------------------

func TestSmokeMarkupRendering(t *testing.T) {
	// Python oracle (highlight=False, emoji enabled):
	//   console.print("[bold red]Hello[/] [italic cyan]World[/] :smile: \\[escaped] [underline]under[/]")
	const wantStyled = "\x1b[1;31mHello\x1b[0m \x1b[3;36mWorld\x1b[0m \U0001F604 [escaped] \x1b[4munder\x1b[0m\n"
	got := smokeTestPrint(80, []any{`[bold red]Hello[/] [italic cyan]World[/] :smile: \[escaped] [underline]under[/]`})
	if got != wantStyled {
		t.Errorf("markup render = %q, want %q", got, wantStyled)
	}

	tests := []struct {
		name   string
		markup string
		want   string
	}{
		{
			name:   "escaped open and close tags",
			markup: `\[bold]not bold\[/]`,
			want:   "[bold]not bold[/]\n",
		},
		{
			name:   "escaped backslash before tag",
			markup: `\\[bold]backslash[/]`,
			want:   "\\\x1b[1mbackslash\x1b[0m\n",
		},
		{
			name:   "double backslash then tag",
			markup: `[bold]a \\[b] c[/bold]`,
			want:   "\x1b[1ma \\\x1b[0m\x1b[1m c\x1b[0m\n",
		},
		{
			name:   "nested styles",
			markup: `[bold]a [red]b[/red] c[/bold]`,
			want:   "\x1b[1ma \x1b[0m\x1b[1;31mb\x1b[0m\x1b[1m c\x1b[0m\n",
		},
		{
			name:   "emoji codes",
			markup: `[bold]x[/bold] :thumbs_up: :warning:`,
			want:   "\x1b[1mx\x1b[0m \U0001F44D \u26a0\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := smokeTestPrint(80, []any{tt.markup}); got != tt.want {
				t.Errorf("markup %q = %q, want %q", tt.markup, got, tt.want)
			}
		})
	}

	// Hyperlinks use a process-specific id in Python, so normalize the id and
	// compare the OSC 8 structure. Oracle:
	//   console.print("[link=https://example.com]link[/link]")
	//   -> '\x1b]8;id=6245934;https://example.com\x1b\\link\x1b]8;;\x1b\\\n'
	linkIDPattern := regexp.MustCompile(`id=[0-9]+`)
	linkGot := smokeTestPrint(80, []any{`[link=https://example.com]link[/link]`})
	linkWant := "\x1b]8;id=6245934;https://example.com\x1b\\link\x1b]8;;\x1b\\\n"
	if linkIDPattern.ReplaceAllString(linkGot, "id=ID") != linkIDPattern.ReplaceAllString(linkWant, "id=ID") {
		t.Errorf("link markup = %q, want %q (ids normalized)", linkGot, linkWant)
	}
}

// ---------------------------------------------------------------------------
// Text wrapping and justification
// ---------------------------------------------------------------------------

func TestSmokeTextWrappingAndJustification(t *testing.T) {
	const sentence = "The quick brown fox jumps over the lazy dog"

	// Python oracle: t.wrap(console, 20, justify=...)
	wrapTests := []struct {
		justify JustifyMethod
		want    []string
	}{
		{JustifyLeft, []string{"The quick brown fox ", "jumps over the lazy ", "dog                 "}},
		{JustifyCenter, []string{"The quick brown fox ", "jumps over the lazy ", "        dog         "}},
		{JustifyRight, []string{" The quick brown fox", " jumps over the lazy", "                 dog"}},
		{JustifyFull, []string{"The quick brown  fox", "jumps over the  lazy", "dog"}},
	}
	for _, tt := range wrapTests {
		t.Run("wrap-"+string(tt.justify), func(t *testing.T) {
			console, _ := smokeTestConsole(20)
			lines := NewText(sentence).Wrap(console, 20, WrapOptions{Justify: tt.justify})
			smokeTestCheckLines(t, "wrap "+string(tt.justify), lines, tt.want)
		})
	}

	// Python oracle: console.print(sentence, justify=...)
	printTests := []struct {
		justify JustifyMethod
		want    string
	}{
		{JustifyLeft, "The quick brown fox \njumps over the lazy \ndog                 \n"},
		{JustifyCenter, "The quick brown fox \njumps over the lazy \n        dog         \n"},
		{JustifyRight, " The quick brown fox\n jumps over the lazy\n                 dog\n"},
		{JustifyFull, "The quick brown  fox\njumps over the  lazy\ndog\n"},
	}
	for _, tt := range printTests {
		t.Run("print-"+string(tt.justify), func(t *testing.T) {
			console, buffer := smokeTestConsole(20)
			console.PrintWith([]any{sentence}, WithPrintJustify(tt.justify))
			if got := buffer.String(); got != tt.want {
				t.Errorf("print justify %q = %q, want %q", tt.justify, got, tt.want)
			}
		})
	}

	// Python oracle: t.wrap(c, 10, justify="left", overflow=overflow, no_wrap=no_wrap)
	// for Text("Hello World").
	boolPtr := func(value bool) *bool { return &value }
	overflowTests := []struct {
		overflow OverflowMethod
		noWrap   bool
		want     []string
	}{
		{OverflowFold, true, []string{"Hello Worl"}},
		{OverflowFold, false, []string{"Hello     ", "World     "}},
		{OverflowCrop, true, []string{"Hello Worl"}},
		{OverflowCrop, false, []string{"Hello     ", "World     "}},
		{OverflowEllipsis, true, []string{"Hello Wor…"}},
		{OverflowEllipsis, false, []string{"Hello     ", "World     "}},
		{OverflowIgnore, true, []string{"Hello World"}},
		{OverflowIgnore, false, []string{"Hello World"}},
	}
	for _, tt := range overflowTests {
		t.Run(fmt.Sprintf("overflow-%s-%v", tt.overflow, tt.noWrap), func(t *testing.T) {
			console, _ := smokeTestConsole(10)
			lines := NewText("Hello World").Wrap(console, 10, WrapOptions{
				Justify:  JustifyLeft,
				Overflow: tt.overflow,
				NoWrap:   boolPtr(tt.noWrap),
			})
			smokeTestCheckLines(t, fmt.Sprintf("overflow %s no_wrap=%v", tt.overflow, tt.noWrap), lines, tt.want)
		})
	}

	// Python oracle: styled text wrapped at width 12 keeps spans aligned to
	// the wrapped lines:
	//   t = Text(sentence); t.stylize("bold red", 4, 9)
	//   t.wrap(console, 12, justify="left")
	//   -> ['The quick   ', 'brown fox   ', 'jumps over  ', 'the lazy dog']
	//   with spans [Span(4, 9, 'bold red')] on the first line only.
	console, _ := smokeTestConsole(12)
	styled := NewText(sentence)
	styled.Stylize("bold red", 4, 9)
	lines := styled.Wrap(console, 12, WrapOptions{Justify: JustifyLeft})
	wantLines := []string{"The quick   ", "brown fox   ", "jumps over  ", "the lazy dog"}
	smokeTestCheckLines(t, "styled wrap", lines, wantLines)
	if got := smokeTestFormatSpans(lines.GetItem(0).Spans()); got != "[Span(4, 9, bold red)]" {
		t.Errorf("styled wrap line 0 spans = %s, want [Span(4, 9, bold red)]", got)
	}
	for index := 1; index < lines.Len(); index++ {
		if got := smokeTestFormatSpans(lines.GetItem(index).Spans()); got != "[]" {
			t.Errorf("styled wrap line %d spans = %s, want []", index, got)
		}
	}
}

// ---------------------------------------------------------------------------
// Segment split / crop
// ---------------------------------------------------------------------------

func TestSmokeSegmentSplitAndCrop(t *testing.T) {
	// Python oracle:
	//   Segment("Hello World", Style.parse("bold red")).split_cells(5)
	//   -> ('Hello', 'bold red', ' World', 'bold red')
	boldRed := MustParseStyle("bold red")
	segment := Segment{Text: "Hello World", Style: &boldRed}
	left, right := SplitCells(segment, 5)
	if left.Text != "Hello" || right.Text != " World" {
		t.Errorf("SplitCells(5) = (%q, %q), want (%q, %q)", left.Text, right.Text, "Hello", " World")
	}
	if smokeTestStyleName(left.Style) != "bold red" || smokeTestStyleName(right.Style) != "bold red" {
		t.Errorf("SplitCells(5) styles = (%s, %s), want (bold red, bold red)",
			smokeTestStyleName(left.Style), smokeTestStyleName(right.Style))
	}

	italic := MustParseStyle("italic")
	segments := func() []Segment {
		return []Segment{
			{Text: "Hello World\n"},
			{Text: "Foo Bar Baz", Style: &italic},
		}
	}

	// Python oracle: list(Segment.split_and_crop_lines(segments, 8))
	//   -> [[('Hello Wo', None), ('\n', None)], [('Foo Bar ', 'italic')]]
	cropped := SplitAndCropLines(segments(), 8)
	const wantCropped = "{Hello Wo|None},{\\n|None};{Foo Bar |italic}"
	if got := smokeTestFormatSegmentLines(cropped); got != wantCropped {
		t.Errorf("SplitAndCropLines(8) = %s, want %s", got, wantCropped)
	}

	// Python oracle: Segment.split_and_crop_lines(segments, 8, include_new_lines=False)
	//   -> [[('Hello Wo', None)], [('Foo Bar ', 'italic')]]
	croppedNoNewLines := SplitAndCropLines(segments(), 8, WithSegmentIncludeNewLines(false))
	const wantCroppedNoNewLines = "{Hello Wo|None};{Foo Bar |italic}"
	if got := smokeTestFormatSegmentLines(croppedNoNewLines); got != wantCroppedNoNewLines {
		t.Errorf("SplitAndCropLines(8, include_new_lines=false) = %s, want %s", got, wantCroppedNoNewLines)
	}

	// Python oracle: Segment.adjust_line_length(segments, 12)
	//   -> [('Hello World\n', None), ('F', 'italic')]
	adjusted := AdjustLineLength(segments(), 12)
	const wantAdjusted = "{Hello World\\n|None},{F|italic}"
	if got := smokeTestFormatSegments(adjusted); got != wantAdjusted {
		t.Errorf("AdjustLineLength(12) = %s, want %s", got, wantAdjusted)
	}

	// Python oracle: Segment.adjust_line_length([Segment("Hello", style)], 8, style=bold)
	// pads the short line with a styled space segment.
	short := []Segment{{Text: "Hello", Style: &italic}}
	padded := AdjustLineLength(short, 8, WithSegmentStyle(&boldRed))
	const wantPadded = "{Hello|italic},{   |bold red}"
	if got := smokeTestFormatSegments(padded); got != wantPadded {
		t.Errorf("AdjustLineLength(8, pad) = %s, want %s", got, wantPadded)
	}

	// Python oracle: list(Segment.split_lines(segments))
	//   -> [[('Hello World', None)], [('Foo Bar Baz', 'italic')]]
	splitLines := SplitLines(segments())
	const wantSplitLines = "{Hello World|None};{Foo Bar Baz|italic}"
	if got := smokeTestFormatSegmentLines(splitLines); got != wantSplitLines {
		t.Errorf("SplitLines = %s, want %s", got, wantSplitLines)
	}
}

// ---------------------------------------------------------------------------
// Color downgrade and ANSI codes
// ---------------------------------------------------------------------------

func TestSmokeColorDowngradeAndAnsiCodes(t *testing.T) {
	// Python oracle:
	//   for s in (TRUECOLOR, EIGHT_BIT, STANDARD):
	//       c = Color.parse("#ff8800").downgrade(s)
	//       print(c.name, c.type.name, c.number, "".join(c.get_ansi_codes()))
	//   TRUECOLOR '#ff8800' 'TRUECOLOR' None 3822551360
	//   EIGHT_BIT '#ff8800' 'EIGHT_BIT' 208 385208
	//   STANDARD  '#ff8800' 'STANDARD' 9 91
	base, err := ParseColor("#ff8800")
	if err != nil {
		t.Fatalf("ParseColor(#ff8800) error = %v", err)
	}
	tests := []struct {
		system ColorSystem
		name   string
		typ    string
		number int
		codes  string
	}{
		{ColorSystemTruecolor, "#ff8800", "TRUECOLOR", -1, "3822551360"},
		{ColorSystemEightBit, "#ff8800", "EIGHT_BIT", 208, "385208"},
		{ColorSystemStandard, "#ff8800", "STANDARD", 9, "91"},
	}
	for _, tt := range tests {
		downgraded := base.Downgrade(tt.system)
		if downgraded.Name != tt.name || downgraded.Type.Name() != tt.typ || downgraded.Number != tt.number {
			t.Errorf("downgrade(%v) = (%q, %s, %d), want (%q, %s, %d)",
				tt.system, downgraded.Name, downgraded.Type.Name(), downgraded.Number,
				tt.name, tt.typ, tt.number)
		}
		if got := strings.Join(downgraded.GetAnsiCodes(), ""); got != tt.codes {
			t.Errorf("downgrade(%v) ansi codes = %q, want %q", tt.system, got, tt.codes)
		}
	}

	// Python oracle (fresh Style per call):
	//   Style.parse(style_def).render("X", color_system=system)
	styleTests := []struct {
		definition string
		system     ColorSystem
		want       string
	}{
		{"bold red on blue", ColorSystemTruecolor, "\x1b[1;31;44mX\x1b[0m"},
		{"bold red on blue", ColorSystemEightBit, "\x1b[1;31;44mX\x1b[0m"},
		{"bold red on blue", ColorSystemStandard, "\x1b[1;31;44mX\x1b[0m"},
		{"italic #ff8800 on #00ff00", ColorSystemTruecolor, "\x1b[3;38;2;255;136;0;48;2;0;255;0mX\x1b[0m"},
		{"italic #ff8800 on #00ff00", ColorSystemEightBit, "\x1b[3;38;5;208;48;5;46mX\x1b[0m"},
		{"italic #ff8800 on #00ff00", ColorSystemStandard, "\x1b[3;91;42mX\x1b[0m"},
		{"underline2 strike", ColorSystemTruecolor, "\x1b[9;21mX\x1b[0m"},
		{"underline2 strike", ColorSystemEightBit, "\x1b[9;21mX\x1b[0m"},
		{"underline2 strike", ColorSystemStandard, "\x1b[9;21mX\x1b[0m"},
	}
	for _, tt := range styleTests {
		style, parseErr := ParseStyle(tt.definition)
		if parseErr != nil {
			t.Fatalf("ParseStyle(%q) error = %v", tt.definition, parseErr)
		}
		if got := style.Render("X", tt.system, false); got != tt.want {
			t.Errorf("Style(%q).Render(%v) = %q, want %q", tt.definition, tt.system, got, tt.want)
		}
	}

	// Python oracle (one fresh process per color system):
	//   Console(color_system=system).print("[bold #ff8800 on #00ff00]hi[/]")
	consoleTests := []struct {
		system string
		want   string
	}{
		{"truecolor", "\x1b[1;38;2;255;136;0;48;2;0;255;0mhi\x1b[0m\n"},
		{"256", "\x1b[1;38;5;208;48;5;46mhi\x1b[0m\n"},
		{"standard", "\x1b[1;91;42mhi\x1b[0m\n"},
		{"windows", "\x1b[1;33;102mhi\x1b[0m\n"},
	}
	for _, tt := range consoleTests {
		got := smokeTestPrint(30, []any{"[bold #ff8800 on #00ff00]hi[/]"}, WithColorSystem(tt.system))
		if got != tt.want {
			t.Errorf("console color system %q = %q, want %q", tt.system, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Box rendering
// ---------------------------------------------------------------------------

func TestSmokeBoxRendering(t *testing.T) {
	// Python oracle:
	//   b = rich.box.<NAME>
	//   b.get_top([10, 5]), b.get_row([10, 5], "head"), b.get_row([10, 5], "row"),
	//   b.get_row([10, 5], "foot"), b.get_bottom([10, 5])
	tests := []struct {
		name   string
		box    Box
		top    string
		head   string
		row    string
		foot   string
		bottom string
	}{
		{
			name:   "ROUNDED",
			box:    ROUNDED,
			top:    "╭──────────┬─────╮",
			head:   "├──────────┼─────┤",
			row:    "├──────────┼─────┤",
			foot:   "├──────────┼─────┤",
			bottom: "╰──────────┴─────╯",
		},
		{
			name:   "HEAVY",
			box:    HEAVY,
			top:    "┏━━━━━━━━━━┳━━━━━┓",
			head:   "┣━━━━━━━━━━╋━━━━━┫",
			row:    "┣━━━━━━━━━━╋━━━━━┫",
			foot:   "┣━━━━━━━━━━╋━━━━━┫",
			bottom: "┗━━━━━━━━━━┻━━━━━┛",
		},
		{
			name:   "ASCII",
			box:    ASCII,
			top:    "+----------------+",
			head:   "|----------+-----|",
			row:    "|----------+-----|",
			foot:   "|----------+-----|",
			bottom: "+----------------+",
		},
		{
			name:   "DOUBLE",
			box:    DOUBLE,
			top:    "╔══════════╦═════╗",
			head:   "╠══════════╬═════╣",
			row:    "╠══════════╬═════╣",
			foot:   "╠══════════╬═════╣",
			bottom: "╚══════════╩═════╝",
		},
	}
	widths := []int{10, 5}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.box.GetTop(widths); got != tt.top {
				t.Errorf("%s.GetTop = %q, want %q", tt.name, got, tt.top)
			}
			if got := tt.box.GetRow(widths, "head"); got != tt.head {
				t.Errorf("%s.GetRow(head) = %q, want %q", tt.name, got, tt.head)
			}
			if got := tt.box.GetRow(widths, "row"); got != tt.row {
				t.Errorf("%s.GetRow(row) = %q, want %q", tt.name, got, tt.row)
			}
			if got := tt.box.GetRow(widths, "foot"); got != tt.foot {
				t.Errorf("%s.GetRow(foot) = %q, want %q", tt.name, got, tt.foot)
			}
			if got := tt.box.GetBottom(widths); got != tt.bottom {
				t.Errorf("%s.GetBottom = %q, want %q", tt.name, got, tt.bottom)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ANSI decoding (TextFromAnsi / AnsiDecode), used by Text.from_ansi
// ---------------------------------------------------------------------------

func TestSmokeAnsiDecode(t *testing.T) {
	// Python oracle:
	//   t = Text.from_ansi("\x1b[1;31mHello\x1b[0m World")
	//   -> t.plain == 'Hello World'
	//   -> str(t.spans[0].style) == 'bold color(1)'
	//   console.print(t) -> '\x1b[1;31mHello\x1b[0m World\n'
	//   AnsiDecoder().decode("\x1b[38;5;208mone\x1b[0m\ntwo")
	//   -> 2 lines, first span style 'color(208)'
	text := TextFromAnsi("\x1b[1;31mHello\x1b[0m World")
	if got, want := text.Plain(), "Hello World"; got != want {
		t.Errorf("TextFromAnsi plain = %q, want %q", got, want)
	}
	if got := smokeTestFormatSpans(text.Spans()); got != "[Span(0, 5, bold color(1))]" {
		t.Errorf("TextFromAnsi spans = %s, want [Span(0, 5, bold color(1))]", got)
	}
	got := smokeTestPrint(30, []any{TextFromAnsi("\x1b[1;31mHello\x1b[0m World")})
	const want = "\x1b[1;31mHello\x1b[0m World\n"
	if got != want {
		t.Errorf("TextFromAnsi print = %q, want %q", got, want)
	}

	// 256-color and truecolor SGR sequences, plus line splitting.
	lines := AnsiDecode("\x1b[38;5;208mone\x1b[0m\ntwo")
	if len(lines) != 2 {
		t.Fatalf("AnsiDecode lines = %d, want 2", len(lines))
	}
	if got := lines[0].Plain(); got != "one" {
		t.Errorf("AnsiDecode line 0 plain = %q, want %q", got, "one")
	}
	if got := smokeTestFormatSpans(lines[0].Spans()); got != "[Span(0, 3, color(208))]" {
		t.Errorf("AnsiDecode line 0 spans = %s, want [Span(0, 3, color(208))]", got)
	}
	if got := lines[1].Plain(); got != "two" {
		t.Errorf("AnsiDecode line 1 plain = %q, want %q", got, "two")
	}
}

func TestSmokeConsolePrintAndCapture(t *testing.T) {
	console, buffer := smokeTestConsole(40)
	console.Print("[bold red]Hello[/] [green]World[/]")
	const want = "\x1b[1;31mHello\x1b[0m \x1b[32mWorld\x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Fatalf("Console.Print = %q, want %q", got, want)
	}
	buffer.Reset()
	captured := console.Capture(func() {
		console.Print("captured")
	})
	if captured != "captured\n" || buffer.Len() != 0 {
		t.Fatalf("Capture = %q buffer = %q", captured, buffer.String())
	}
}

func TestSmokeConsoleRecordAndExport(t *testing.T) {
	console, _ := smokeTestConsole(40, WithRecord(true))
	console.Print("[bold red]Hello[/]")
	if got := console.ExportText(); got != "Hello\n" {
		t.Fatalf("ExportText = %q, want %q", got, "Hello\n")
	}
	if got := console.ExportText(); got != "" {
		t.Fatalf("ExportText after clear = %q, want empty", got)
	}
}
