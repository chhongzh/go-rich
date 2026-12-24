package core

import (
	"regexp"
	"strings"

	"github.com/chhongzh/go-rich/color"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// reAnsi is the Go equivalent of Python's rich.ansi.re_ansi.
var reAnsi = regexp.MustCompile(`(?:\x1b[0-?])|(?:\x1b\](.*?)\x1b\\)|(?:\x1b([(@-Z\\-_]|\[[0-?]*[ -/]*[@-~]))`)

// AnsiToken is the result of tokenizing a string containing ANSI codes.
// It mirrors rich.ansi._AnsiToken. Plain holds literal text; SGR holds the
// parameters of a Select Graphic Rendition sequence (without the CSI/m
// wrapper); OSC holds the payload of an Operating System Command sequence.
// SGR and OSC are nil when the token does not carry that kind of sequence.
type AnsiToken struct {
	Plain string
	SGR   *string
	OSC   *string
}

// ansiTokenString returns a pointer to a copy of s.
func AnsiTokenString(s string) *string {
	return &s
}

// AnsiTokenize tokenizes a string in to plain text and ANSI codes.
// It mirrors rich.ansi._ansi_tokenize.
func AnsiTokenize(ansiText string) []AnsiToken {
	tokens := make([]AnsiToken, 0, 8)
	position := 0
	for _, match := range reAnsi.FindAllStringSubmatchIndex(ansiText, -1) {
		start, end := match[0], match[1]
		// Group 1 is the OSC payload, group 2 is the SGR payload.
		var osc *string
		if match[2] >= 0 {
			osc = AnsiTokenString(ansiText[match[2]:match[3]])
		}
		var sgr *string
		if match[4] >= 0 {
			sgr = AnsiTokenString(ansiText[match[4]:match[5]])
		}
		if start > position {
			tokens = append(tokens, AnsiToken{Plain: ansiText[position:start]})
		}
		if sgr != nil {
			if *sgr == "(" {
				position = end + 1
				continue
			}
			if strings.HasSuffix(*sgr, "m") {
				payload := (*sgr)[1 : len(*sgr)-1]
				tokens = append(tokens, AnsiToken{SGR: &payload, OSC: osc})
			}
		} else {
			tokens = append(tokens, AnsiToken{OSC: osc})
		}
		position = end
	}
	if position < len(ansiText) {
		tokens = append(tokens, AnsiToken{Plain: ansiText[position:]})
	}
	return tokens
}

// SGRStyleMap maps SGR codes to rich style definitions.
// It mirrors rich.ansi.SGR_STYLE_MAP.
var SGRStyleMap = map[int]string{
	1:   "bold",
	2:   "dim",
	3:   "italic",
	4:   "underline",
	5:   "blink",
	6:   "blink2",
	7:   "reverse",
	8:   "conceal",
	9:   "strike",
	21:  "underline2",
	22:  "not dim not bold",
	23:  "not italic",
	24:  "not underline",
	25:  "not blink",
	26:  "not blink2",
	27:  "not reverse",
	28:  "not conceal",
	29:  "not strike",
	30:  "color(0)",
	31:  "color(1)",
	32:  "color(2)",
	33:  "color(3)",
	34:  "color(4)",
	35:  "color(5)",
	36:  "color(6)",
	37:  "color(7)",
	39:  "default",
	40:  "on color(0)",
	41:  "on color(1)",
	42:  "on color(2)",
	43:  "on color(3)",
	44:  "on color(4)",
	45:  "on color(5)",
	46:  "on color(6)",
	47:  "on color(7)",
	49:  "on default",
	51:  "frame",
	52:  "encircle",
	53:  "overline",
	54:  "not frame not encircle",
	55:  "not overline",
	90:  "color(8)",
	91:  "color(9)",
	92:  "color(10)",
	93:  "color(11)",
	94:  "color(12)",
	95:  "color(13)",
	96:  "color(14)",
	97:  "color(15)",
	100: "on color(8)",
	101: "on color(9)",
	102: "on color(10)",
	103: "on color(11)",
	104: "on color(12)",
	105: "on color(13)",
	106: "on color(14)",
	107: "on color(15)",
}

// AnsiDecoder translates ANSI codes in to styled Text.
type AnsiDecoder struct {
	style stylepkg.Style
}

// NewAnsiDecoder creates a new AnsiDecoder with a null style.
func NewAnsiDecoder() *AnsiDecoder {
	return &AnsiDecoder{style: stylepkg.NullStyle()}
}

// Style returns the decoder's current style.
func (d *AnsiDecoder) Style() stylepkg.Style {
	return d.style
}

// SetStyle sets the decoder's current style.
func (d *AnsiDecoder) SetStyle(style stylepkg.Style) {
	d.style = style
}

// ansiSplitLinesAfterNewline mirrors Python's re.split(r"(?<=\n)", text):
// it splits after each newline, keeping the newline on the preceding chunk.
func ansiSplitLinesAfterNewline(text string) []string {
	if text == "" {
		return []string{""}
	}
	var parts []string
	start := 0
	for index := 0; index < len(text); index++ {
		if text[index] == '\n' {
			parts = append(parts, text[start:index+1])
			start = index + 1
		}
	}
	parts = append(parts, text[start:])
	return parts
}

// Decode decodes ANSI codes in to an iterable of lines of Text. Each yielded
// line has its trailing newline removed. It mirrors AnsiDecoder.decode.
func (d *AnsiDecoder) Decode(terminalText string) []*Text {
	parts := ansiSplitLinesAfterNewline(terminalText)
	result := make([]*Text, 0, len(parts))
	for _, line := range parts {
		result = append(result, d.DecodeLine(strings.TrimRight(line, "\n")))
	}
	return result
}

// DecodeLine decodes a single line containing ANSI codes in to a Text
// instance marked up according to the ANSI codes. It mirrors
// AnsiDecoder.decode_line.
func (d *AnsiDecoder) DecodeLine(line string) *Text {
	text := NewText("")
	// Python: line = line.rsplit("\r", 1)[-1]
	if index := strings.LastIndex(line, "\r"); index >= 0 {
		line = line[index+1:]
	}
	for _, token := range AnsiTokenize(line) {
		switch {
		case token.Plain != "":
			text.Append(token.Plain, d.style)
		case token.OSC != nil:
			osc := *token.OSC
			if strings.HasPrefix(osc, "8;") {
				// _params, semicolon, link = osc[2:].partition(";")
				rest := osc[2:]
				semicolon := strings.Index(rest, ";")
				if semicolon >= 0 {
					link := rest[semicolon+1:]
					var linkPtr *string
					if link != "" {
						linkPtr = &link
					}
					d.style = d.style.UpdateLink(linkPtr)
				}
			}
		case token.SGR != nil:
			d.decodeSGR(*token.SGR)
		}
	}
	return text
}

// decodeSGR applies a semi-colon separated SGR parameter string to the
// decoder's current style.
func (d *AnsiDecoder) decodeSGR(sgr string) {
	// Translate in to semi-colon separated codes. Invalid codes are ignored
	// because we want to be lenient.
	codes := make([]int, 0, 4)
	for _, codeText := range strings.Split(sgr, ";") {
		if codeText == "" {
			codes = append(codes, 0)
			continue
		}
		if !ansiAllDigits(codeText) {
			continue
		}
		value := ansiClampCode(codeText)
		codes = append(codes, value)
	}
	for index := 0; index < len(codes); index++ {
		code := codes[index]
		switch {
		case code == 0:
			d.style = stylepkg.NullStyle()
		case SGRStyleMap[code] != "":
			parsed, err := stylepkg.ParseStyle(SGRStyleMap[code])
			if err == nil {
				d.style = d.style.Add(&parsed)
			}
		case code == 38:
			// Foreground
			index++
			if index >= len(codes) {
				return
			}
			colorType := codes[index]
			if colorType == 5 {
				index++
				if index >= len(codes) {
					return
				}
				style := stylepkg.StyleFromColor(color.ColorFromAnsi(codes[index]))
				d.style = d.style.Add(&style)
			} else if colorType == 2 {
				if index+3 >= len(codes) {
					return
				}
				style := stylepkg.StyleFromColor(color.ColorFromRGB(float64(codes[index+1]), float64(codes[index+2]), float64(codes[index+3])))
				index += 3
				d.style = d.style.Add(&style)
			}
		case code == 48:
			// Background
			index++
			if index >= len(codes) {
				return
			}
			colorType := codes[index]
			if colorType == 5 {
				index++
				if index >= len(codes) {
					return
				}
				style := stylepkg.StyleFromColor(nil, color.ColorFromAnsi(codes[index]))
				d.style = d.style.Add(&style)
			} else if colorType == 2 {
				if index+3 >= len(codes) {
					return
				}
				style := stylepkg.StyleFromColor(nil, color.ColorFromRGB(float64(codes[index+1]), float64(codes[index+2]), float64(codes[index+3])))
				index += 3
				d.style = d.style.Add(&style)
			}
		}
	}
}

// ansiAllDigits reports whether s is non-empty and consists solely of ASCII
// decimal digits.
func ansiAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for index := 0; index < len(s); index++ {
		if s[index] < '0' || s[index] > '9' {
			return false
		}
	}
	return true
}

// ansiClampCode parses a decimal digit string and clamps it to 255, mirroring
// Python's min(255, int(code)).
func ansiClampCode(s string) int {
	value := 0
	for index := 0; index < len(s); index++ {
		digit := int(s[index] - '0')
		value = value*10 + digit
		if value >= 255 {
			return 255
		}
	}
	return value
}

// AnsiDecode decodes a string containing ANSI escape codes in to a slice of
// styled Text lines. It is the package level equivalent of creating an
// [AnsiDecoder] and calling Decode.
func AnsiDecode(text string) []*Text {
	return NewAnsiDecoder().Decode(text)
}

// AnsiDecodeLine decodes a single line containing ANSI codes in to a styled
// Text instance.
func AnsiDecodeLine(line string) *Text {
	return NewAnsiDecoder().DecodeLine(line)
}
