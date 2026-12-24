package box

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/chhongzh/go-rich/geometry"
)

// BoxRowLevel identifies the horizontal rule drawn by [Box.GetRow].
//
// It is an alias for any so that callers may pass the Python-style level names
// as strings (for example "head", "row", "mid", "foot" or the BoxRow*
// constants), the integer encodings 0..3 (head, row, mid, foot, see the
// BoxLevel* constants), or any named string/integer type with those values.
// A nil level defaults to "row", matching Python's default.
type BoxRowLevel = any //nolint:revive // exported name is part of the established public API

// The Python-style string levels accepted by [Box.GetRow].
const (
	BoxRowHead = "head"
	BoxRowRow  = "row"
	BoxRowMid  = "mid"
	BoxRowFoot = "foot"
)

// Integer encodings of the levels accepted by [Box.GetRow].
const (
	BoxLevelHead = iota
	BoxLevelRow
	BoxLevelMid
	BoxLevelFoot
)

// ErrBoxInvalidRowLevel is the error value panicked by [Box.GetRow] when the
// requested level is not one of "head", "row", "mid" or "foot" (or an integer
// equivalent). It carries the same message as Python's ValueError.
var ErrBoxInvalidRowLevel = errors.New("level must be 'head', 'row' or 'foot'")

// Box defines characters to render boxes.
//
//	┌─┬┐ top
//	│ ││ head
//	├─┼┤ head_row
//	│ ││ mid
//	├─┼┤ row
//	├─┼┤ foot_row
//	│ ││ foot
//	└─┴┘ bottom
//
// Each exported field corresponds to the Python attribute of the same name
// (converted to PascalCase). The fourth character of the head, mid and foot
// lines (which Python ignores) is not stored.
type Box struct {
	// Top edge.
	TopLeft    string
	Top        string
	TopDivider string
	TopRight   string

	// Header side borders.
	HeadLeft     string
	HeadVertical string
	HeadRight    string

	// Header separator row.
	HeadRowLeft       string
	HeadRowHorizontal string
	HeadRowCross      string
	HeadRowRight      string

	// Row side borders (the "mid" style).
	MidLeft     string
	MidVertical string
	MidRight    string

	// Body row separator.
	RowLeft       string
	RowHorizontal string
	RowCross      string
	RowRight      string

	// Footer separator row.
	FootRowLeft       string
	FootRowHorizontal string
	FootRowCross      string
	FootRowRight      string

	// Footer side borders.
	FootLeft     string
	FootVertical string
	FootRight    string

	// Bottom edge.
	BottomLeft    string
	Bottom        string
	BottomDivider string
	BottomRight   string

	// ASCII is true if this box uses ASCII characters only.
	ASCII bool

	// box is the original definition string returned by String.
	box string
}

// BoxOption configures a Box constructed with [NewBox] or [ParseBox].
type BoxOption func(*Box) //nolint:revive // exported name is part of the established public API

// WithBoxASCII marks a box as using only ASCII characters (Python's
// keyword-only “ascii“ argument of Box.__init__).
func WithBoxASCII(ascii bool) BoxOption {
	return func(box *Box) { box.ASCII = ascii }
}

// NewBox builds a Box from its 8-line, 4-column character definition, e.g.
//
//	NewBox("┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n")
//
// It panics if the definition is malformed, mirroring the ValueError raised by
// Python's Box constructor. Use [ParseBox] to receive an error instead.
func NewBox(definition string, opts ...BoxOption) Box {
	box, err := ParseBox(definition, opts...)
	if err != nil {
		panic(err)
	}
	return box
}

// ParseBox builds a Box from its 8-line, 4-column character definition,
// returning an error if the definition is malformed.
func ParseBox(definition string, opts ...BoxOption) (Box, error) {
	lines := BoxSplitLines(definition)
	if len(lines) != 8 {
		return Box{}, fmt.Errorf("box definition must have 8 lines, got %d", len(lines))
	}
	chars := make([][]rune, 8)
	for index, line := range lines {
		runes := []rune(line)
		if len(runes) != 4 {
			return Box{}, fmt.Errorf("box definition line %d must have 4 characters, got %d", index+1, len(runes))
		}
		chars[index] = runes
	}

	// Python unpacks each line into four characters; the second character of
	// the head, mid and foot lines is ignored.
	box := Box{
		box: definition,

		TopLeft:    string(chars[0][0]),
		Top:        string(chars[0][1]),
		TopDivider: string(chars[0][2]),
		TopRight:   string(chars[0][3]),

		HeadLeft:     string(chars[1][0]),
		HeadVertical: string(chars[1][2]),
		HeadRight:    string(chars[1][3]),

		HeadRowLeft:       string(chars[2][0]),
		HeadRowHorizontal: string(chars[2][1]),
		HeadRowCross:      string(chars[2][2]),
		HeadRowRight:      string(chars[2][3]),

		MidLeft:     string(chars[3][0]),
		MidVertical: string(chars[3][2]),
		MidRight:    string(chars[3][3]),

		RowLeft:       string(chars[4][0]),
		RowHorizontal: string(chars[4][1]),
		RowCross:      string(chars[4][2]),
		RowRight:      string(chars[4][3]),

		FootRowLeft:       string(chars[5][0]),
		FootRowHorizontal: string(chars[5][1]),
		FootRowCross:      string(chars[5][2]),
		FootRowRight:      string(chars[5][3]),

		FootLeft:     string(chars[6][0]),
		FootVertical: string(chars[6][2]),
		FootRight:    string(chars[6][3]),

		BottomLeft:    string(chars[7][0]),
		Bottom:        string(chars[7][1]),
		BottomDivider: string(chars[7][2]),
		BottomRight:   string(chars[7][3]),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&box)
		}
	}
	return box, nil
}

// String returns the original definition string of the box (Python __str__).
func (b Box) String() string {
	return b.box
}

// GoString returns the Python repr equivalent: "Box(...)".
func (b Box) GoString() string {
	return "Box(...)"
}

// Repr returns the Python repr equivalent: "Box(...)".
func (b Box) Repr() string {
	return "Box(...)"
}

// Substitute returns another Box if this one won't render due to platform
// issues.
//
// options is the ConsoleOptions used in rendering. safe (default true)
// substitutes the box for one that is known to render on the platform
// (currently only relevant on legacy Windows consoles). When the console
// encoding is not UTF-*, non-ASCII boxes are replaced with ASCII, exactly as in
// Python.
func (b Box) Substitute(options geometry.ConsoleOptions, safe ...bool) Box {
	useSafe := true
	if len(safe) > 0 {
		useSafe = safe[0]
	}
	box := b
	if options.LegacyWindows && useSafe {
		if replacement, ok := LegacyWindowsSubstitutions[box]; ok {
			box = replacement
		}
	}
	if options.AsciiOnly() && !box.ASCII {
		box = ASCII
	}
	return box
}

// GetPlainHeadedBox returns the equivalent box that does not use
// header-specific border characters, or the box itself if it already
// satisfies that criterion.
func (b Box) GetPlainHeadedBox() Box {
	if replacement, ok := PlainHeadedSubstitutions[b]; ok {
		return replacement
	}
	return b
}

// GetTop returns the top edge of a simple box for the given column widths.
func (b Box) GetTop(widths []int) string {
	var out strings.Builder
	out.WriteString(b.TopLeft)
	for index, width := range widths {
		out.WriteString(BoxRepeat(b.Top, width))
		if index < len(widths)-1 {
			out.WriteString(b.TopDivider)
		}
	}
	out.WriteString(b.TopRight)
	return out.String()
}

// GetRow returns a horizontal row of a box (the head, row, mid or foot
// separator) for the given column widths.
//
// level accepts "head", "row", "mid" or "foot" (or the BoxRow* constants, the
// integer equivalents BoxLevelHead..BoxLevelFoot, or nil which defaults to
// "row"). edge controls whether the left and right borders are included and
// defaults to true. An invalid level panics with [ErrBoxInvalidRowLevel],
// mirroring Python's ValueError.
func (b Box) GetRow(widths []int, level BoxRowLevel, edge ...bool) string {
	useEdge := true
	if len(edge) > 0 {
		useEdge = edge[0]
	}

	var left, horizontal, cross, right string
	switch boxLevelName(level) {
	case BoxRowHead:
		left = b.HeadRowLeft
		horizontal = b.HeadRowHorizontal
		cross = b.HeadRowCross
		right = b.HeadRowRight
	case BoxRowRow:
		left = b.RowLeft
		horizontal = b.RowHorizontal
		cross = b.RowCross
		right = b.RowRight
	case BoxRowMid:
		left = b.MidLeft
		horizontal = " "
		cross = b.MidVertical
		right = b.MidRight
	case BoxRowFoot:
		left = b.FootRowLeft
		horizontal = b.FootRowHorizontal
		cross = b.FootRowCross
		right = b.FootRowRight
	default:
		panic(ErrBoxInvalidRowLevel)
	}

	var out strings.Builder
	if useEdge {
		out.WriteString(left)
	}
	for index, width := range widths {
		out.WriteString(BoxRepeat(horizontal, width))
		if index < len(widths)-1 {
			out.WriteString(cross)
		}
	}
	if useEdge {
		out.WriteString(right)
	}
	return out.String()
}

// GetBottom returns the bottom edge of a simple box for the given column
// widths.
func (b Box) GetBottom(widths []int) string {
	var out strings.Builder
	out.WriteString(b.BottomLeft)
	for index, width := range widths {
		out.WriteString(BoxRepeat(b.Bottom, width))
		if index < len(widths)-1 {
			out.WriteString(b.BottomDivider)
		}
	}
	out.WriteString(b.BottomRight)
	return out.String()
}

// boxRepeat mirrors Python's “text * width“: a non-positive repeat count
// yields the empty string instead of panicking.
func BoxRepeat(text string, width int) string { //nolint:revive // exported name is part of the established public API
	if width <= 0 || text == "" {
		return ""
	}
	return strings.Repeat(text, width)
}

// boxLevelName normalises the level argument of GetRow into one of the
// BoxRow* string constants. It returns "" for unsupported values, which the
// caller turns into a panic.
func boxLevelName(level any) string {
	if level == nil {
		return BoxRowRow
	}
	value := reflect.ValueOf(level)
	switch value.Kind() {
	case reflect.String:
		return value.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return boxLevelFromInt(int(value.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		levelValue := value.Uint()
		if levelValue > BoxLevelFoot {
			return ""
		}
		return boxLevelFromInt(int(levelValue)) //nolint:gosec // levelValue is bounded to 0..3 above
	default:
		return ""
	}
}

func boxLevelFromInt(level int) string {
	switch level {
	case BoxLevelHead:
		return BoxRowHead
	case BoxLevelRow:
		return BoxRowRow
	case BoxLevelMid:
		return BoxRowMid
	case BoxLevelFoot:
		return BoxRowFoot
	default:
		return ""
	}
}

// boxSplitLines mirrors Python's str.splitlines for the line boundaries that
// can appear in box definitions (\n, \r\n, \r and the other Unicode line
// separators). A trailing line break does not produce a final empty line.
func BoxSplitLines(text string) []string { //nolint:revive // exported name is part of the established public API
	if text == "" {
		return nil
	}
	runes := []rune(text)
	var lines []string
	buffer := make([]rune, 0, len(runes))
	hasContent := false
	for index := 0; index < len(runes); index++ {
		r := runes[index]
		switch r {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			lines = append(lines, string(buffer))
			buffer = buffer[:0]
			hasContent = false
		case '\r':
			lines = append(lines, string(buffer))
			buffer = buffer[:0]
			hasContent = false
			if index+1 < len(runes) && runes[index+1] == '\n' {
				index++
			}
		default:
			buffer = append(buffer, r)
			hasContent = true
		}
	}
	if hasContent {
		lines = append(lines, string(buffer))
	}
	return lines
}

// Box drawing constants. Names match rich.box exactly.
var (
	ASCII = NewBox(
		"+--+\n"+
			"| ||\n"+
			"|-+|\n"+
			"| ||\n"+
			"|-+|\n"+
			"|-+|\n"+
			"| ||\n"+
			"+--+\n",
		WithBoxASCII(true),
	)

	ASCII2 = NewBox(
		"+-++\n"+
			"| ||\n"+
			"+-++\n"+
			"| ||\n"+
			"+-++\n"+
			"+-++\n"+
			"| ||\n"+
			"+-++\n",
		WithBoxASCII(true),
	)

	ASCII_DOUBLE_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"+-++\n"+
			"| ||\n"+
			"+=++\n"+
			"| ||\n"+
			"+-++\n"+
			"+-++\n"+
			"| ||\n"+
			"+-++\n",
		WithBoxASCII(true),
	)

	SQUARE = NewBox(
		"┌─┬┐\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"└─┴┘\n",
	)

	SQUARE_DOUBLE_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"┌─┬┐\n" +
			"│ ││\n" +
			"╞═╪╡\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"└─┴┘\n",
	)

	MINIMAL = NewBox(
		"  ╷ \n" +
			"  │ \n" +
			"╶─┼╴\n" +
			"  │ \n" +
			"╶─┼╴\n" +
			"╶─┼╴\n" +
			"  │ \n" +
			"  ╵ \n",
	)

	MINIMAL_HEAVY_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"  ╷ \n" +
			"  │ \n" +
			"╺━┿╸\n" +
			"  │ \n" +
			"╶─┼╴\n" +
			"╶─┼╴\n" +
			"  │ \n" +
			"  ╵ \n",
	)

	MINIMAL_DOUBLE_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"  ╷ \n" +
			"  │ \n" +
			" ═╪ \n" +
			"  │ \n" +
			" ─┼ \n" +
			" ─┼ \n" +
			"  │ \n" +
			"  ╵ \n",
	)

	SIMPLE = NewBox(
		"    \n" +
			"    \n" +
			" ── \n" +
			"    \n" +
			"    \n" +
			" ── \n" +
			"    \n" +
			"    \n",
	)

	SIMPLE_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"    \n" +
			"    \n" +
			" ── \n" +
			"    \n" +
			"    \n" +
			"    \n" +
			"    \n" +
			"    \n",
	)

	SIMPLE_HEAVY = NewBox( //nolint:revive // Python-compatible constant name
		"    \n" +
			"    \n" +
			" ━━ \n" +
			"    \n" +
			"    \n" +
			" ━━ \n" +
			"    \n" +
			"    \n",
	)

	HORIZONTALS = NewBox(
		" ── \n" +
			"    \n" +
			" ── \n" +
			"    \n" +
			" ── \n" +
			" ── \n" +
			"    \n" +
			" ── \n",
	)

	ROUNDED = NewBox(
		"╭─┬╮\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"╰─┴╯\n",
	)

	HEAVY = NewBox(
		"┏━┳┓\n" +
			"┃ ┃┃\n" +
			"┣━╋┫\n" +
			"┃ ┃┃\n" +
			"┣━╋┫\n" +
			"┣━╋┫\n" +
			"┃ ┃┃\n" +
			"┗━┻┛\n",
	)

	HEAVY_EDGE = NewBox( //nolint:revive // Python-compatible constant name
		"┏━┯┓\n" +
			"┃ │┃\n" +
			"┠─┼┨\n" +
			"┃ │┃\n" +
			"┠─┼┨\n" +
			"┠─┼┨\n" +
			"┃ │┃\n" +
			"┗━┷┛\n",
	)

	HEAVY_HEAD = NewBox( //nolint:revive // Python-compatible constant name
		"┏━┳┓\n" +
			"┃ ┃┃\n" +
			"┡━╇┩\n" +
			"│ ││\n" +
			"├─┼┤\n" +
			"├─┼┤\n" +
			"│ ││\n" +
			"└─┴┘\n",
	)

	DOUBLE = NewBox(
		"╔═╦╗\n" +
			"║ ║║\n" +
			"╠═╬╣\n" +
			"║ ║║\n" +
			"╠═╬╣\n" +
			"╠═╬╣\n" +
			"║ ║║\n" +
			"╚═╩╝\n",
	)

	DOUBLE_EDGE = NewBox( //nolint:revive // Python-compatible constant name
		"╔═╤╗\n" +
			"║ │║\n" +
			"╟─┼╢\n" +
			"║ │║\n" +
			"╟─┼╢\n" +
			"╟─┼╢\n" +
			"║ │║\n" +
			"╚═╧╝\n",
	)

	MARKDOWN = NewBox(
		"    \n"+
			"| ||\n"+
			"|-||\n"+
			"| ||\n"+
			"|-||\n"+
			"|-||\n"+
			"| ||\n"+
			"    \n",
		WithBoxASCII(true),
	)
)

// LegacyWindowsSubstitutions maps boxes that don't render with raster fonts on
// legacy Windows consoles to equivalent boxes that do.
var LegacyWindowsSubstitutions = map[Box]Box{
	ROUNDED:            SQUARE,
	MINIMAL_HEAVY_HEAD: MINIMAL,
	SIMPLE_HEAVY:       SIMPLE,
	HEAVY:              SQUARE,
	HEAVY_EDGE:         SQUARE,
	HEAVY_HEAD:         SQUARE,
}

// PlainHeadedSubstitutions maps headed boxes to their headerless equivalents.
var PlainHeadedSubstitutions = map[Box]Box{
	HEAVY_HEAD:          SQUARE,
	SQUARE_DOUBLE_HEAD:  SQUARE,
	MINIMAL_DOUBLE_HEAD: MINIMAL,
	MINIMAL_HEAVY_HEAD:  MINIMAL,
	ASCII_DOUBLE_HEAD:   ASCII2,
}

// Python-style aliases for the substitution maps, matching rich.box names.
var (
	LEGACY_WINDOWS_SUBSTITUTIONS = LegacyWindowsSubstitutions //nolint:revive // Python-compatible constant name
	PLAIN_HEADED_SUBSTITUTIONS   = PlainHeadedSubstitutions   //nolint:revive // Python-compatible constant name
)
