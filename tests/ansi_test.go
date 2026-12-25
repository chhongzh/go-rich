package richtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func ansiTestFormatSpans(spans []core.Span) string {
	return smokeTestFormatSpans(spans)
}

func TestAnsiTokenize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []core.AnsiToken
	}{
		{
			name:  "sgr and text",
			input: "\x1b[1mBold\x1b[0m",
			want: []core.AnsiToken{
				{SGR: core.AnsiTokenString("1")},
				{Plain: "Bold"},
				{SGR: core.AnsiTokenString("0")},
			},
		},
		{
			name:  "plain",
			input: "plain",
			want:  []core.AnsiToken{{Plain: "plain"}},
		},
		{
			name:  "osc link",
			input: "a\x1b]8;;https://x\x1b\\b\x1b]8;;\x1b\\c",
			want: []core.AnsiToken{
				{Plain: "a"},
				{OSC: core.AnsiTokenString("8;;https://x")},
				{Plain: "b"},
				{OSC: core.AnsiTokenString("8;;")},
				{Plain: "c"},
			},
		},
		{
			name:  "charset sequence skipped with following char",
			input: "\x1b(Bplain",
			want:  []core.AnsiToken{{Plain: "plain"}},
		},
		{
			name:  "private mode sequence",
			input: "\x1b[?25lhidden",
			want:  []core.AnsiToken{{Plain: "hidden"}},
		},
		{
			name:  "two byte escape with no payload",
			input: "a\x1b7b",
			want: []core.AnsiToken{
				{Plain: "a"},
				{},
				{Plain: "b"},
			},
		},
		{
			name:  "erase display sequence",
			input: "\x1b[2Jclear",
			want:  []core.AnsiToken{{Plain: "clear"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := core.AnsiTokenize(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("AnsiTokenize(%q) returned %d tokens (%v), want %d (%v)",
					tt.input, len(got), got, len(tt.want), tt.want)
			}
			for index := range tt.want {
				if got[index].Plain != tt.want[index].Plain {
					t.Errorf("token %d plain = %q, want %q", index, got[index].Plain, tt.want[index].Plain)
				}
				if !ansiTokenStringEqual(got[index].SGR, tt.want[index].SGR) {
					t.Errorf("token %d sgr = %s, want %s", index, ansiTokenStringRepr(got[index].SGR), ansiTokenStringRepr(tt.want[index].SGR))
				}
				if !ansiTokenStringEqual(got[index].OSC, tt.want[index].OSC) {
					t.Errorf("token %d osc = %s, want %s", index, ansiTokenStringRepr(got[index].OSC), ansiTokenStringRepr(tt.want[index].OSC))
				}
			}
		})
	}
}

func ansiTokenStringEqual(left, right *string) bool {
	if (left == nil) != (right == nil) {
		return false
	}
	return left == nil || *left == *right
}

func ansiTokenStringRepr(value *string) string {
	if value == nil {
		return "None"
	}
	return fmt.Sprintf("%q", *value)
}

func TestAnsiSGRStyleMap(t *testing.T) {
	// Python oracle: len(SGR_STYLE_MAP) == 57 and the exact key/value pairs.
	if len(core.SGRStyleMap) != 57 {
		t.Fatalf("len(SGRStyleMap) = %d, want 57", len(core.SGRStyleMap))
	}
	want := map[int]string{
		1: "bold", 2: "dim", 3: "italic", 4: "underline", 5: "blink", 6: "blink2",
		7: "reverse", 8: "conceal", 9: "strike", 21: "underline2",
		22: "not dim not bold", 23: "not italic", 24: "not underline",
		25: "not blink", 26: "not blink2", 27: "not reverse", 28: "not conceal",
		29: "not strike", 30: "color(0)", 31: "color(1)", 32: "color(2)",
		33: "color(3)", 34: "color(4)", 35: "color(5)", 36: "color(6)",
		37: "color(7)", 39: "default", 40: "on color(0)", 41: "on color(1)",
		42: "on color(2)", 43: "on color(3)", 44: "on color(4)", 45: "on color(5)",
		46: "on color(6)", 47: "on color(7)", 49: "on default", 51: "frame",
		52: "encircle", 53: "overline", 54: "not frame not encircle",
		55: "not overline", 90: "color(8)", 91: "color(9)", 92: "color(10)",
		93: "color(11)", 94: "color(12)", 95: "color(13)", 96: "color(14)",
		97: "color(15)", 100: "on color(8)", 101: "on color(9)", 102: "on color(10)",
		103: "on color(11)", 104: "on color(12)", 105: "on color(13)",
		106: "on color(14)", 107: "on color(15)",
	}
	for code, style := range want {
		if got, ok := core.SGRStyleMap[code]; !ok || got != style {
			t.Errorf("SGRStyleMap[%d] = %q (present=%v), want %q", code, got, ok, style)
		}
	}
}

func TestAnsiDecodeLineCases(t *testing.T) {
	// Python oracle:
	//   d = AnsiDecoder(); t = d.decode_line(case)
	//   (t.plain, [(s.start, s.end, str(s.style)) for s in t.spans], str(d.style))
	tests := []struct {
		name      string
		input     string
		wantPlain string
		wantSpans string
		wantStyle string
	}{
		{"bold", "\x1b[1mBold\x1b[0m", "Bold", "[Span(0, 4, bold)]", "none"},
		{"standard color", "\x1b[31mred\x1b[0m", "red", "[Span(0, 3, color(1))]", "none"},
		{"bright color", "\x1b[91mbright\x1b[0m", "bright", "[Span(0, 6, color(9))]", "none"},
		{"256 foreground", "\x1b[38;5;208morange\x1b[0m", "orange", "[Span(0, 6, color(208))]", "none"},
		{"truecolor foreground", "\x1b[38;2;1;2;3mrgb\x1b[0m", "rgb", "[Span(0, 3, #010203)]", "none"},
		{"256 background", "\x1b[48;5;196mbg\x1b[0m", "bg", "[Span(0, 2, on color(196))]", "none"},
		{"truecolor background", "\x1b[48;2;4;5;6mbg\x1b[0m", "bg", "[Span(0, 2, on #040506)]", "none"},
		{"multiple attributes", "\x1b[1;3;4mstyles\x1b[0m", "styles", "[Span(0, 6, bold italic underline)]", "none"},
		{"not dim not bold", "\x1b[22mnot bold\x1b[0m", "not bold", "[Span(0, 8, not bold not dim)]", "none"},
		{"empty sgr resets", "\x1b[mreset\x1b[0m", "reset", "[]", "none"},
		{"clamped code ignored", "\x1b[999mclamp\x1b[0m", "clamp", "[]", "none"},
		{"invalid code ignored", "\x1b[31;999;1mx\x1b[0m", "x", "[Span(0, 1, bold color(1))]", "none"},
		{"truncated 256", "\x1b[38;5mtrunc\x1b[0m", "trunc", "[]", "none"},
		{"truncated truecolor", "\x1b[38;2;1;2mtrunc\x1b[0m", "trunc", "[]", "none"},
		{"unknown color type", "\x1b[38;9munknown\x1b[0m", "unknown", "[]", "none"},
		{"carriage return", "a\rb", "b", "[]", "none"},
		{"charset sequence", "\x1b(Bplain", "plain", "[]", "none"},
		{"private mode sequence", "\x1b[?25lhidden", "hidden", "[]", "none"},
		{"erase display", "x\x1b[2Jclear", "xclear", "[]", "none"},
		{"default foreground", "\x1b[31mbad\x1b[39mdefault", "baddefault", "[Span(0, 3, color(1)), Span(3, 10, default)]", "default"},
		{"compound style", "\x1b[31;1mstill\x1b[0m", "still", "[Span(0, 5, bold color(1))]", "none"},
		{"link", "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\", "link", "[Span(0, 4, link https://example.com)]", "none"},
		{"link with params", "\x1b]8;id=42;https://example.com\x1b\\link\x1b]8;;\x1b\\", "link", "[Span(0, 4, link https://example.com)]", "none"},
		{"malformed link params ignored", "\x1b]8;id=42\x1b\\link\x1b]8;;\x1b\\", "link", "[]", "none"},
		{"truncated 256 background", "\x1b[48;5mtrunc\x1b[0m", "trunc", "[]", "none"},
		{"truncated truecolor background", "\x1b[48;2;1;2mtrunc\x1b[0m", "trunc", "[]", "none"},
		{"unknown background color type", "\x1b[48;9munknown\x1b[0m", "unknown", "[]", "none"},
		{"empty code then bold", "\x1b[;1mx\x1b[0m", "x", "[Span(0, 1, bold)]", "none"},
		{"non m terminator ignored", "\x1b[31;xm\x1b[0m", "m", "[]", "none"},
		{"invalid code removed before final byte", "\x1b[38;5;abc\x1b[0m", "bc", "[]", "none"},
		{"256 background color", "\x1b[48;5;208mbg\x1b[0m", "bg", "[Span(0, 2, on color(208))]", "none"},
		{"clamped rgb components", "\x1b[38;2;300;2;3mrgb\x1b[0m", "rgb", "[Span(0, 3, #ff0203)]", "none"},
		{"clamped rgb background components", "\x1b[48;2;300;2;3mrgb\x1b[0m", "rgb", "[Span(0, 3, on #ff0203)]", "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoder := core.NewAnsiDecoder()
			text := decoder.DecodeLine(tt.input)
			if got := text.Plain(); got != tt.wantPlain {
				t.Errorf("DecodeLine(%q).Plain() = %q, want %q", tt.input, got, tt.wantPlain)
			}
			if got := ansiTestFormatSpans(text.Spans()); got != tt.wantSpans {
				t.Errorf("DecodeLine(%q).Spans() = %s, want %s", tt.input, got, tt.wantSpans)
			}
			if got := decoder.Style().String(); got != tt.wantStyle {
				t.Errorf("DecodeLine(%q) final style = %q, want %q", tt.input, got, tt.wantStyle)
			}
		})
	}
}

func TestAnsiDecodeLineLinks(t *testing.T) {
	// Python oracle:
	//   t = AnsiDecoder().decode_line("before\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\after")
	//   t.plain == 'beforelinkafter'
	//   first span: (6, 10, 'link https://example.com')
	// Python also records a trailing null-style span (10, 15, 'none') because
	// Style.update_link keeps the internal _null flag false after clearing a
	// link. Go styles are value types without that flag, so the trailing null
	// span is omitted; the rendered output is identical.
	decoder := core.NewAnsiDecoder()
	text := decoder.DecodeLine("before\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\after")
	if got, want := text.Plain(), "beforelinkafter"; got != want {
		t.Errorf("plain = %q, want %q", got, want)
	}
	if got := ansiTestFormatSpans(text.Spans()); got != "[Span(6, 10, link https://example.com)]" {
		t.Errorf("spans = %s, want [Span(6, 10, link https://example.com)]", got)
	}
	if got := decoder.Style().String(); got != "none" {
		t.Errorf("final style = %q, want %q", got, "none")
	}
}

func TestAnsiDecodeMultiLine(t *testing.T) {
	// Python oracle:
	//   AnsiDecoder().decode("line1\nline2\n") -> ['line1', 'line2', '']
	//   AnsiDecoder().decode("") -> ['']
	//   AnsiDecoder().decode("\n") -> ['', '']
	//   AnsiDecoder().decode("a\nb") -> ['a', 'b']
	tests := []struct {
		input string
		want  []string
	}{
		{"line1\nline2\n", []string{"line1", "line2", ""}},
		{"", []string{""}},
		{"\n", []string{"", ""}},
		{"a\nb", []string{"a", "b"}},
		// Python oracle: AnsiDecoder().decode("a\r\nb") -> ['', 'b'] because
		// each line is split at its last carriage return.
		{"a\r\nb", []string{"", "b"}},
	}
	for _, tt := range tests {
		lines := core.AnsiDecode(tt.input)
		got := make([]string, len(lines))
		for index, line := range lines {
			got[index] = line.Plain()
		}
		if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
			t.Errorf("AnsiDecode(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestAnsiDecodeStatePersistsAcrossLines(t *testing.T) {
	// Python oracle:
	//   list(AnsiDecoder().decode("\x1b[31mred\nstill red\x1b[0m"))
	//   -> [('red', [(0, 3, 'color(1)')]), ('still red', [(0, 9, 'color(1)')])]
	decoder := core.NewAnsiDecoder()
	lines := decoder.Decode("\x1b[31mred\nstill red\x1b[0m")
	if len(lines) != 2 {
		t.Fatalf("decoded %d lines, want 2", len(lines))
	}
	if got := lines[0].Plain(); got != "red" {
		t.Errorf("line 0 plain = %q, want %q", got, "red")
	}
	if got := ansiTestFormatSpans(lines[0].Spans()); got != "[Span(0, 3, color(1))]" {
		t.Errorf("line 0 spans = %s, want [Span(0, 3, color(1))]", got)
	}
	if got := lines[1].Plain(); got != "still red" {
		t.Errorf("line 1 plain = %q, want %q", got, "still red")
	}
	if got := ansiTestFormatSpans(lines[1].Spans()); got != "[Span(0, 9, color(1))]" {
		t.Errorf("line 1 spans = %s, want [Span(0, 9, color(1))]", got)
	}
	if got := decoder.Style().String(); got != "none" {
		t.Errorf("final style = %q, want %q", got, "none")
	}
}

func TestAnsiDecoderStyleAccessors(t *testing.T) {
	decoder := core.NewAnsiDecoder()
	if !decoder.Style().IsNull() {
		t.Error("new decoder style should be null")
	}
	bold := stylepkg.MustParseStyle("bold")
	decoder.SetStyle(bold)
	if got := decoder.Style().String(); got != "bold" {
		t.Errorf("Style() after SetStyle = %q, want %q", got, "bold")
	}
	// A pre-set style is used for following plain text.
	text := decoder.DecodeLine("plain")
	if got := ansiTestFormatSpans(text.Spans()); got != "[Span(0, 5, bold)]" {
		t.Errorf("DecodeLine with preset style spans = %s, want [Span(0, 5, bold)]", got)
	}
}

func TestAnsiDecodeHelpers(t *testing.T) {
	if got := core.AnsiDecodeLine("\x1b[1mBold\x1b[0m").Plain(); got != "Bold" {
		t.Errorf("AnsiDecodeLine plain = %q, want %q", got, "Bold")
	}
	lines := core.AnsiDecode("a\nb")
	if len(lines) != 2 || lines[0].Plain() != "a" || lines[1].Plain() != "b" {
		t.Errorf("AnsiDecode(\"a\\nb\") = %v, want [a b]", lines)
	}
}

// TestAnsiDecodeUpstreamDecode mirrors ref/rich/tests/test_ansi.py::test_decode.
func TestAnsiDecodeUpstreamDecode(t *testing.T) {
	// Python oracle capture (with a fixed link id so the test is deterministic):
	//   'Hello\n\x1b[1mfoo\x1b[0m\n\x1b]8;id=1234;http://example.org\x1b\\bar\x1b]8;;\x1b\\\n\x1b[38;2;255;0;0;48;5;200mred\x1b[0m\n\x1b[38;5;200;48;2;255;0;0mred\x1b[0m\n'
	capture := "Hello\n\x1b[1mfoo\x1b[0m\n\x1b]8;id=1234;http://example.org\x1b\\bar\x1b]8;;\x1b\\\n\x1b[38;2;255;0;0;48;5;200mred\x1b[0m\n\x1b[38;5;200;48;2;255;0;0mred\x1b[0m\n"
	lines := core.AnsiDecode(capture)
	tests := []struct {
		plain string
		spans string
	}{
		{"Hello", "[]"},
		{"foo", "[Span(0, 3, bold)]"},
		{"bar", "[Span(0, 3, link http://example.org)]"},
		{"red", "[Span(0, 3, #ff0000 on color(200))]"},
		{"red", "[Span(0, 3, color(200) on #ff0000)]"},
		{"", "[]"},
	}
	if len(lines) != len(tests) {
		t.Fatalf("decoded %d lines, want %d", len(lines), len(tests))
	}
	for index, tt := range tests {
		if got := lines[index].Plain(); got != tt.plain {
			t.Errorf("line %d plain = %q, want %q", index, got, tt.plain)
		}
		if got := ansiTestFormatSpans(lines[index].Spans()); got != tt.spans {
			t.Errorf("line %d spans = %s, want %s", index, got, tt.spans)
		}
	}
}

// TestAnsiDecodeUpstreamExample mirrors ref/rich/tests/test_ansi.py::test_decode_example.
func TestAnsiDecodeUpstreamExample(t *testing.T) {
	ansiText := "\x1b[01m\x1b[KC:\\Users\\stefa\\AppData\\Local\\Temp\\tmp3ydingba:\x1b[m\x1b[K In function '\x1b[01m\x1b[Kmain\x1b[m\x1b[K':\n\x1b[01m\x1b[KC:\\Users\\stefa\\AppData\\Local\\Temp\\tmp3ydingba:3:5:\x1b[m\x1b[K \x1b[01;35m\x1b[Kwarning: \x1b[m\x1b[Kunused variable '\x1b[01m\x1b[Ka\x1b[m\x1b[K' [\x1b[01;35m\x1b[K-Wunused-variable\x1b[m\x1b[K]\n    3 | int \x1b[01;35m\x1b[Ka\x1b[m\x1b[K=1;\n      |     \x1b[01;35m\x1b[K^\x1b[m\x1b[K\n"
	text := core.TextFromAnsi(ansiText)
	console, buffer := smokeTestConsole(80)
	console.Print(text)
	const want = "\x1b[1mC:\\Users\\stefa\\AppData\\Local\\Temp\\tmp3ydingba:\x1b[0m In function '\x1b[1mmain\x1b[0m':\n\x1b[1mC:\\Users\\stefa\\AppData\\Local\\Temp\\tmp3ydingba:3:5:\x1b[0m \x1b[1;35mwarning: \x1b[0munused variable '\x1b[1ma\x1b[0m' \n[\x1b[1;35m-Wunused-variable\x1b[0m]\n    3 | int \x1b[1;35ma\x1b[0m=1;\n      |     \x1b[1;35m^\x1b[0m\n\n"
	if got := buffer.String(); got != want {
		t.Errorf("decoded example print = %q, want %q", got, want)
	}
}

// TestAnsiDecodeUpstreamNewlines mirrors ref/rich/tests/test_ansi.py::test_decode_newlines.
func TestAnsiDecodeUpstreamNewlines(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"\n", "\n"},
		{"\n\n", "\n\n"},
		{"Hello", "Hello"},
		{"\nHello", "\nHello"},
		{"Hello\n", "Hello\n"},
		{"Hello\n\n", "Hello\n\n"},
		{"Hello\nWorld", "Hello\nWorld"},
		{"Hello\n\nWorld", "Hello\n\nWorld"},
		{"Hello\nWorld\n", "Hello\nWorld\n"},
		{"Hello\nWorld\n\n", "Hello\nWorld\n\n"},
		{"\nHello\nWorld\n\n", "\nHello\nWorld\n\n"},
	}
	for _, tt := range tests {
		if got := core.TextFromAnsi(tt.input).Plain(); got != tt.want {
			t.Errorf("TextFromAnsi(%q).Plain() = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestAnsiDecodeUpstreamIssue2688 mirrors ref/rich/tests/test_ansi.py::test_decode_issue_2688.
func TestAnsiDecodeUpstreamIssue2688(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"\x1b[31mFound 4 errors in 2 files (checked 18 source files)\x1b(B\x1b[m\n", "Found 4 errors in 2 files (checked 18 source files)\n"},
		{"Hallo", "Hallo"},
		{"\x1b(BHallo", "Hallo"},
		{"\x1b(JHallo", "Hallo"},
		{"\x1b(BHal\x1b(Jlo", "Hallo"},
	}
	for _, tt := range tests {
		if got := core.TextFromAnsi(tt.input).Plain(); got != tt.want {
			t.Errorf("TextFromAnsi(%q).Plain() = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestAnsiDecodeUpstreamPrivateEscapes mirrors ref/rich/tests/test_ansi.py::test_strip_private_escape_sequences.
func TestAnsiDecodeUpstreamPrivateEscapes(t *testing.T) {
	for _, code := range "0123456789:;<=>?" {
		input := fmt.Sprintf("\x1b%cx", code)
		got := smokeTestPrint(80, []any{core.TextFromAnsi(input)})
		if got != "x\n" {
			t.Errorf("TextFromAnsi(%q) print = %q, want %q", input, got, "x\n")
		}
	}
}
