package rich

// Port of rich/segment.py.
//
// Segment is the last representation of renderable output before it is
// converted in to strings with ANSI escape codes. Everything in this file
// mirrors the Python module of the same name; Python's classmethods are
// exposed as package level functions (SplitCells, SplitLines, ApplyStyle, ...).

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ControlType is the type of a non-printable control code which typically
// translates to an ANSI escape sequence.
//
// It mirrors rich.segment.ControlType (a Python IntEnum).
type ControlType int

const (
	// ControlTypeBell rings the terminal bell ("\x07").
	ControlTypeBell ControlType = 1
	// ControlTypeCarriageReturn returns the cursor to column 0 ("\r").
	ControlTypeCarriageReturn ControlType = 2
	// ControlTypeHome moves the cursor to the home position ("\x1b[H").
	ControlTypeHome ControlType = 3
	// ControlTypeClear clears the screen ("\x1b[2J").
	ControlTypeClear ControlType = 4
	// ControlTypeShowCursor shows the cursor ("\x1b[?25h").
	ControlTypeShowCursor ControlType = 5
	// ControlTypeHideCursor hides the cursor ("\x1b[?25l").
	ControlTypeHideCursor ControlType = 6
	// ControlTypeEnableAltScreen enables the alternate screen buffer ("\x1b[?1049h").
	ControlTypeEnableAltScreen ControlType = 7
	// ControlTypeDisableAltScreen disables the alternate screen buffer ("\x1b[?1049l").
	ControlTypeDisableAltScreen ControlType = 8
	// ControlTypeCursorUp moves the cursor up n lines ("\x1b[nA").
	ControlTypeCursorUp ControlType = 9
	// ControlTypeCursorDown moves the cursor down n lines ("\x1b[nB").
	ControlTypeCursorDown ControlType = 10
	// ControlTypeCursorForward moves the cursor forward n columns ("\x1b[nC").
	ControlTypeCursorForward ControlType = 11
	// ControlTypeCursorBackward moves the cursor backward n columns ("\x1b[nD").
	ControlTypeCursorBackward ControlType = 12
	// ControlTypeCursorMoveToColumn moves the cursor to a column ("\x1b[n+1G").
	ControlTypeCursorMoveToColumn ControlType = 13
	// ControlTypeCursorMoveTo moves the cursor to an absolute (x, y) position ("\x1b[y+1;x+1H").
	ControlTypeCursorMoveTo ControlType = 14
	// ControlTypeEraseInLine erases part of the current line ("\x1b[nK").
	ControlTypeEraseInLine ControlType = 15
	// ControlTypeSetWindowTitle sets the terminal window title ("\x1b]0;title\x07").
	ControlTypeSetWindowTitle ControlType = 16
)

// Name returns the Python enum member name, e.g. "CURSOR_UP".
func (t ControlType) Name() string {
	switch t {
	case ControlTypeBell:
		return "BELL"
	case ControlTypeCarriageReturn:
		return "CARRIAGE_RETURN"
	case ControlTypeHome:
		return "HOME"
	case ControlTypeClear:
		return "CLEAR"
	case ControlTypeShowCursor:
		return "SHOW_CURSOR"
	case ControlTypeHideCursor:
		return "HIDE_CURSOR"
	case ControlTypeEnableAltScreen:
		return "ENABLE_ALT_SCREEN"
	case ControlTypeDisableAltScreen:
		return "DISABLE_ALT_SCREEN"
	case ControlTypeCursorUp:
		return "CURSOR_UP"
	case ControlTypeCursorDown:
		return "CURSOR_DOWN"
	case ControlTypeCursorForward:
		return "CURSOR_FORWARD"
	case ControlTypeCursorBackward:
		return "CURSOR_BACKWARD"
	case ControlTypeCursorMoveToColumn:
		return "CURSOR_MOVE_TO_COLUMN"
	case ControlTypeCursorMoveTo:
		return "CURSOR_MOVE_TO"
	case ControlTypeEraseInLine:
		return "ERASE_IN_LINE"
	case ControlTypeSetWindowTitle:
		return "SET_WINDOW_TITLE"
	}
	return ""
}

// Repr returns the Python repr of the enum member, e.g. "<ControlType.HOME: 3>".
func (t ControlType) Repr() string {
	if name := t.Name(); name != "" {
		return fmt.Sprintf("<ControlType.%s: %d>", name, int(t))
	}
	return fmt.Sprintf("<ControlType: %d>", int(t))
}

// String returns the Python str() of the IntEnum, which is the integer value
// (e.g. "3" for ControlTypeHome).
func (t ControlType) String() string {
	return strconv.Itoa(int(t))
}

// ControlCode is a control code: a ControlType plus its parameters.
//
// Python represents a control code as a tuple of the form (ControlType,),
// (ControlType, int|str) or (ControlType, int, int). In Go it is a struct with
// the control type and a parameter slice.
type ControlCode struct {
	// Type is the kind of control code.
	Type ControlType
	// Params holds the parameters of the control code (zero, one or two
	// values; typically int or string).
	Params []any
}

// NewControlCode creates a ControlCode with the given parameters.
func NewControlCode(controlType ControlType, params ...any) ControlCode {
	return ControlCode{Type: controlType, Params: params}
}

// String returns the Python str() of the control code (its tuple repr), e.g.
// "(<ControlType.HOME: 3>, 0)".
func (c ControlCode) String() string {
	return c.Repr()
}

// Repr returns the Python tuple repr of the control code, for example
// "(<ControlType.CURSOR_MOVE_TO: 14>, 5, 10)".
func (c ControlCode) Repr() string {
	var builder strings.Builder
	builder.WriteByte('(')
	builder.WriteString(c.Type.Repr())
	for _, param := range c.Params {
		builder.WriteString(", ")
		builder.WriteString(controlParamRepr(param))
	}
	if len(c.Params) == 0 {
		// Python prints a trailing comma for one element tuples.
		builder.WriteByte(',')
	}
	builder.WriteByte(')')
	return builder.String()
}

// Equal reports whether two control codes have the same type and parameters.
func (c ControlCode) Equal(other ControlCode) bool {
	if c.Type != other.Type {
		return false
	}
	if len(c.Params) != len(other.Params) {
		return false
	}
	for index := range c.Params {
		if !reflect.DeepEqual(c.Params[index], other.Params[index]) {
			return false
		}
	}
	return true
}

// Format returns the terminal escape sequence represented by this control
// code. It is the Go equivalent of indexing CONTROL_CODES_FORMAT in Python.
func (c ControlCode) Format() string {
	return FormatControlCode(c)
}

// controlParamRepr formats a control code parameter the way Python's repr()
// does for values typically used as control parameters (ints and strings).
func controlParamRepr(value any) string {
	switch typed := value.(type) {
	case string:
		return colorPyRepr(typed)
	case nil:
		return "None"
	case bool:
		if typed {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(value)
	}
}

// Segment is a piece of text with an associated style. Segments are produced
// by the Console render process and are ultimately converted in to strings to
// be written to the terminal.
//
// It mirrors rich.segment.Segment (a NamedTuple with text, style and control
// fields).
type Segment struct {
	// Text is the text of the segment.
	Text string
	// Style is the style to apply to the text, or nil for no style.
	Style *Style
	// Control is the sequence of control codes, or nil if this is not a
	// control segment. A non-nil empty slice behaves like Python's empty
	// list: IsControl reports true but the segment still has cell length.
	Control []ControlCode
}

// CellLength returns the number of terminal cells required to display the
// segment's text. Control segments (those with at least one control code)
// have a cell length of zero. It mirrors Segment.cell_length.
func (s Segment) CellLength() int {
	if len(s.Control) > 0 {
		return 0
	}
	return CellLen(s.Text)
}

// IsControl reports whether the segment contains control codes. It mirrors
// Segment.is_control, which tests `self.control is not None`, so a segment
// with an empty but non-nil Control slice is also a control segment.
func (s Segment) IsControl() bool {
	return s.Control != nil
}

// Bool reports whether the segment contains text. It mirrors Python's
// Segment.__bool__.
func (s Segment) Bool() bool {
	return s.Text != ""
}

// Equal reports whether two segments are identical, comparing text, style and
// control codes. A nil Control slice (Python None) is distinct from an empty
// non-nil Control slice (Python []).
func (s Segment) Equal(other Segment) bool {
	if s.Text != other.Text {
		return false
	}
	if !stylePointerEqual(s.Style, other.Style) {
		return false
	}
	if (s.Control == nil) != (other.Control == nil) {
		return false
	}
	if len(s.Control) != len(other.Control) {
		return false
	}
	for index := range s.Control {
		if !s.Control[index].Equal(other.Control[index]) {
			return false
		}
	}
	return true
}

// Repr returns the Python repr of the segment, e.g. "Segment('foo')" or
// "Segment('foo', Style(bold=True), [(<ControlType.HOME: 3>, 0)])".
// Trailing default fields are omitted, as Python 3.13+ does for NamedTuple.
func (s Segment) Repr() string {
	var builder strings.Builder
	builder.WriteString("Segment(")
	builder.WriteString(colorPyRepr(s.Text))
	if s.Control == nil {
		if s.Style != nil {
			builder.WriteString(", ")
			builder.WriteString(s.Style.Repr())
		}
	} else {
		builder.WriteString(", ")
		if s.Style == nil {
			builder.WriteString("None")
		} else {
			builder.WriteString(s.Style.Repr())
		}
		builder.WriteString(", [")
		for index, code := range s.Control {
			if index > 0 {
				builder.WriteString(", ")
			}
			builder.WriteString(code.Repr())
		}
		builder.WriteString("]")
	}
	builder.WriteByte(')')
	return builder.String()
}

// GoString returns the Python repr form of the segment (see [Segment.Repr]).
func (s Segment) GoString() string {
	return s.Repr()
}

// stylePointerEqual compares two optional styles with Python equality
// semantics: nil only equals nil, and two non-nil styles are compared by
// value.
func stylePointerEqual(a, b *Style) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

// segmentCloneSegments returns a non-nil copy of the given segment slice.
func segmentCloneSegments(segments []Segment) []Segment {
	result := make([]Segment, len(segments))
	copy(result, segments)
	return result
}

// SegmentLine returns a new line segment ("\n"). It mirrors Segment.line().
func SegmentLine() Segment {
	return Segment{Text: "\n"}
}

// Line is an alias for [SegmentLine], returning a new line segment.
func Line() Segment {
	return Segment{Text: "\n"}
}

// SplitCells splits a segment in to two segments at the specified cell
// position.
//
// If the cut point falls in the middle of a 2-cell wide character then it is
// replaced by two spaces, to preserve the display width of the parent segment.
// It mirrors Segment.split_cells and panics if cut is negative (Python asserts
// cut >= 0).
func SplitCells(segment Segment, cut int) (Segment, Segment) {
	if cut < 0 {
		panic("rich: SplitCells requires cut >= 0")
	}
	style, control := segment.Style, segment.Control
	if isSingleCellWidths(segment.Text) {
		// Fast path with all 1 cell characters.
		runes := []rune(segment.Text)
		if cut >= len(runes) {
			return segment, Segment{Text: "", Style: style, Control: control}
		}
		return Segment{Text: string(runes[:cut]), Style: style, Control: control},
			Segment{Text: string(runes[cut:]), Style: style, Control: control}
	}
	return splitCellsSlow(segment, cut)
}

// splitCellsSlow is the slow path of SplitCells for text containing
// multi-cell characters. It mirrors Segment._split_cells.
func splitCellsSlow(segment Segment, cut int) (Segment, Segment) {
	text, style, control := segment.Text, segment.Style, segment.Control
	cellLength := segment.CellLength()
	if cut >= cellLength {
		return segment, Segment{Text: "", Style: style, Control: control}
	}

	runes := []rune(text)
	characterCellSize := func(index int) int {
		return GetCharacterCellSize(runes[index])
	}

	pos := int((float64(cut) / float64(cellLength)) * float64(len(runes)))
	for {
		before := string(runes[:pos])
		cellPos := CellLen(before)
		outBy := cellPos - cut
		if outBy == 0 {
			return Segment{Text: before, Style: style, Control: control},
				Segment{Text: string(runes[pos:]), Style: style, Control: control}
		}
		if outBy == -1 && pos < len(runes) && characterCellSize(pos) == 2 {
			return Segment{Text: string(runes[:pos]) + " ", Style: style, Control: control},
				Segment{Text: " " + string(runes[pos+1:]), Style: style, Control: control}
		}
		if outBy == 1 && pos > 0 && characterCellSize(pos-1) == 2 {
			return Segment{Text: string(runes[:pos-1]) + " ", Style: style, Control: control},
				Segment{Text: " " + string(runes[pos:]), Style: style, Control: control}
		}
		if cellPos < cut {
			pos++
		} else {
			pos--
		}
	}
}

// SegmentOption configures the optional arguments of the functions that
// mirror Python classmethods with keyword arguments (AdjustLineLength,
// SplitAndCropLines and SetShape).
type SegmentOption func(*segmentOptions)

type segmentOptions struct {
	style           *Style
	pad             bool
	includeNewLines bool
	newLines        bool
	height          int
}

// defaultSegmentOptions returns the Python default values: no style, pad
// enabled and new lines included.
func defaultSegmentOptions() segmentOptions {
	return segmentOptions{pad: true, includeNewLines: true}
}

func resolveSegmentOptions(opts []SegmentOption) segmentOptions {
	options := defaultSegmentOptions()
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return options
}

// WithSegmentStyle sets the style used for padding (Python's `style` kwarg).
func WithSegmentStyle(style *Style) SegmentOption {
	return func(options *segmentOptions) {
		options.style = style
	}
}

// WithSegmentPad enables or disables padding of short lines (Python's `pad`
// kwarg). The default is true.
func WithSegmentPad(pad bool) SegmentOption {
	return func(options *segmentOptions) {
		options.pad = pad
	}
}

// WithSegmentIncludeNewLines controls whether SplitAndCropLines appends a
// newline segment to each line (Python's `include_new_lines` kwarg). The
// default is true.
func WithSegmentIncludeNewLines(includeNewLines bool) SegmentOption {
	return func(options *segmentOptions) {
		options.includeNewLines = includeNewLines
	}
}

// WithSegmentNewLines controls whether padded lines include a newline
// character (Python's `new_lines` kwarg). The default is false.
func WithSegmentNewLines(newLines bool) SegmentOption {
	return func(options *segmentOptions) {
		options.newLines = newLines
	}
}

// WithSegmentHeight sets the desired height for SetShape (Python's `height`
// argument). A height of zero is treated as len(lines), matching Python's
// `height or len(lines)`.
func WithSegmentHeight(height int) SegmentOption {
	return func(options *segmentOptions) {
		options.height = height
	}
}

// ApplyStyle applies style(s) to a slice of segments.
//
// It returns segments where the style is replaced by
// style + segment.style + postStyle. Control segments (those with at least
// one control code) are never styled. When both styles are nil or null the
// input slice is returned unchanged. It mirrors Segment.apply_style.
func ApplyStyle(segments []Segment, style *Style, postStyle *Style) []Segment {
	hasStyle := style != nil && !style.IsNull()
	hasPostStyle := postStyle != nil && !postStyle.IsNull()
	if !hasStyle && !hasPostStyle {
		return segments
	}

	result := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		text, segmentStyle, control := segment.Text, segment.Style, segment.Control
		isControl := len(control) > 0
		var newStyle *Style
		if !isControl {
			if hasStyle {
				combined := style.Add(segmentStyle)
				newStyle = &combined
			} else {
				newStyle = segmentStyle
			}
			if hasPostStyle {
				if newStyle != nil && !newStyle.IsNull() {
					combined := newStyle.Add(postStyle)
					newStyle = &combined
				} else {
					combined := postStyle.Copy()
					newStyle = &combined
				}
			}
		}
		result = append(result, Segment{Text: text, Style: newStyle, Control: control})
	}
	return result
}

// FilterControl filters segments by their is_control state (whether they have
// at least one control code).
//
// When isControl is true only control segments are returned; otherwise only
// non-control segments are returned. It mirrors Segment.filter_control.
func FilterControl(segments []Segment, isControl ...bool) []Segment {
	wantControl := segmentBoolArg(isControl, false)
	result := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		if (len(segment.Control) > 0) == wantControl {
			result = append(result, segment)
		}
	}
	return result
}

// partitionNewline splits text at the first newline, mirroring Python's
// str.partition("\n"): it returns the text before the newline, whether a
// newline was found, and the remaining text.
func partitionNewline(text string) (string, bool, string) {
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return text[:index], true, text[index+1:]
	}
	return text, false, ""
}

// SplitLines splits a sequence of segments in to a list of lines.
//
// It mirrors Segment.split_lines. Segments containing a newline character
// (and no control codes) are split; every line is returned as a non-nil slice
// of segments.
func SplitLines(segments []Segment) [][]Segment {
	result := make([][]Segment, 0)
	line := make([]Segment, 0)

	for _, segment := range segments {
		if strings.ContainsRune(segment.Text, '\n') && len(segment.Control) == 0 {
			text := segment.Text
			for text != "" {
				before, newLine, rest := partitionNewline(text)
				text = rest
				if before != "" {
					line = append(line, Segment{Text: before, Style: segment.Style})
				}
				if newLine {
					result = append(result, line)
					line = make([]Segment, 0)
				}
			}
			continue
		}
		line = append(line, segment)
	}
	if len(line) > 0 {
		result = append(result, line)
	}
	return result
}

// LineTerminator is a line of segments and whether it was terminated by a
// newline. It is the Go equivalent of the tuples yielded by
// Segment.split_lines_terminator.
type LineTerminator struct {
	// Line holds the segments of the line.
	Line []Segment
	// NewLine is true if the line was terminated by "\n".
	NewLine bool
}

// SplitLinesTerminator splits a sequence of segments in to lines, recording
// whether each line was terminated by a newline.
//
// It mirrors Segment.split_lines_terminator.
func SplitLinesTerminator(segments []Segment) []LineTerminator {
	result := make([]LineTerminator, 0)
	line := make([]Segment, 0)

	for _, segment := range segments {
		if strings.ContainsRune(segment.Text, '\n') && len(segment.Control) == 0 {
			text := segment.Text
			for text != "" {
				before, newLine, rest := partitionNewline(text)
				text = rest
				if before != "" {
					line = append(line, Segment{Text: before, Style: segment.Style})
				}
				if newLine {
					result = append(result, LineTerminator{Line: line, NewLine: true})
					line = make([]Segment, 0)
				}
			}
			continue
		}
		line = append(line, segment)
	}
	if len(line) > 0 {
		result = append(result, LineTerminator{Line: line, NewLine: false})
	}
	return result
}

// SplitAndCropLines splits segments in to lines, and crops lines greater than
// a given cell length, padding shorter lines with spaces.
//
// It mirrors Segment.split_and_crop_lines. Options: [WithSegmentStyle] sets
// the style of padding, [WithSegmentPad] enables/disables padding (default
// true) and [WithSegmentIncludeNewLines] controls whether a newline segment is
// appended to each newline terminated line (default true).
func SplitAndCropLines(segments []Segment, length int, opts ...SegmentOption) [][]Segment {
	options := resolveSegmentOptions(opts)
	result := make([][]Segment, 0)
	line := make([]Segment, 0)
	newLineSegment := Segment{Text: "\n"}

	for _, segment := range segments {
		if strings.ContainsRune(segment.Text, '\n') && len(segment.Control) == 0 {
			text := segment.Text
			for text != "" {
				before, newLine, rest := partitionNewline(text)
				text = rest
				if before != "" {
					line = append(line, Segment{Text: before, Style: segment.Style})
				}
				if newLine {
					cropped := adjustLineLengthWithOptions(line, length, options)
					if options.includeNewLines {
						cropped = append(cropped, newLineSegment)
					}
					result = append(result, cropped)
					line = make([]Segment, 0)
				}
			}
			continue
		}
		line = append(line, segment)
	}
	if len(line) > 0 {
		result = append(result, adjustLineLengthWithOptions(line, length, options))
	}
	return result
}

// AdjustLineLength adjusts a line to a given width (cropping or padding as
// required). Options: [WithSegmentStyle] sets the style of padding and
// [WithSegmentPad] enables/disables padding (default true).
//
// It mirrors Segment.adjust_line_length.
func AdjustLineLength(line []Segment, length int, opts ...SegmentOption) []Segment {
	return adjustLineLengthWithOptions(line, length, resolveSegmentOptions(opts))
}

func adjustLineLengthWithOptions(line []Segment, length int, options segmentOptions) []Segment {
	lineLength := 0
	for _, segment := range line {
		lineLength += segment.CellLength()
	}

	if lineLength < length {
		if options.pad {
			result := make([]Segment, len(line), len(line)+1)
			copy(result, line)
			return append(result, Segment{
				Text:  strings.Repeat(" ", length-lineLength),
				Style: options.style,
			})
		}
		return segmentCloneSegments(line)
	}
	if lineLength > length {
		result := make([]Segment, 0, len(line))
		lineLength = 0
		for _, segment := range line {
			segmentLength := segment.CellLength()
			if lineLength+segmentLength < length || len(segment.Control) > 0 {
				result = append(result, segment)
				lineLength += segmentLength
			} else {
				text := SetCellSize(segment.Text, length-lineLength)
				result = append(result, Segment{Text: text, Style: segment.Style})
				break
			}
		}
		return result
	}
	return segmentCloneSegments(line)
}

// GetLineLength returns the length of a line of segments in terminal cells.
// The line is assumed not to contain newline characters. It mirrors
// Segment.get_line_length.
func GetLineLength(line []Segment) int {
	total := 0
	for _, segment := range line {
		if len(segment.Control) == 0 {
			total += CellLen(segment.Text)
		}
	}
	return total
}

// GetShape returns the shape (enclosing rectangle) of a list of lines: the
// maximum line length and the number of lines. It mirrors Segment.get_shape.
func GetShape(lines [][]Segment) Size {
	maxWidth := 0
	for _, line := range lines {
		if width := GetLineLength(line); width > maxWidth {
			maxWidth = width
		}
	}
	return Size{Width: maxWidth, Height: len(lines)}
}

// SetShape sets the shape of a list of lines (enclosing rectangle).
//
// Every line is adjusted to width (cropping or padding), and if there are
// fewer lines than the desired height, blank lines are appended. The desired
// height is set with [WithSegmentHeight] (zero, the default, means no change,
// matching Python's `height or len(lines)`), the padding style with
// [WithSegmentStyle] and whether padded lines end in "\n" with
// [WithSegmentNewLines]. It mirrors Segment.set_shape.
func SetShape(lines [][]Segment, width int, opts ...SegmentOption) [][]Segment {
	options := resolveSegmentOptions(opts)
	height := options.height
	if height == 0 {
		height = len(lines)
	}

	blankText := strings.Repeat(" ", width)
	if options.newLines {
		blankText += "\n"
	}
	blank := []Segment{{Text: blankText, Style: options.style}}

	shapedLines := make([][]Segment, 0, segmentMaxInt(height, len(lines)))
	for _, line := range lines {
		shapedLines = append(shapedLines, AdjustLineLength(line, width, WithSegmentStyle(options.style)))
	}
	for len(shapedLines) < height {
		shapedLines = append(shapedLines, segmentCloneSegments(blank))
	}
	return shapedLines
}

// segmentMaxInt returns the larger of two ints.
func segmentMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// segmentBoolArg returns the first value of an optional boolean argument, or
// the default when it is omitted.
func segmentBoolArg(values []bool, defaultValue bool) bool {
	if len(values) > 0 {
		return values[0]
	}
	return defaultValue
}

// segmentIntArg returns the first value of an optional int argument, or the
// default when it is omitted.
func segmentIntArg(values []int, defaultValue int) int {
	if len(values) > 0 {
		return values[0]
	}
	return defaultValue
}

// pyFloorDivInt returns Python's floor division (//) for integers.
func pyFloorDivInt(a, b int) int {
	quotient := a / b
	remainder := a % b
	if remainder != 0 && (remainder < 0) != (b < 0) {
		quotient--
	}
	return quotient
}

// segmentAlignBlank returns the blank padding line used by the alignment functions.
func segmentAlignBlank(width int, style *Style, newLines bool) []Segment {
	text := strings.Repeat(" ", width)
	if newLines {
		text += "\n"
	}
	return []Segment{{Text: text, Style: style}}
}

// AlignTop aligns lines to the top, adding extra blank lines to the bottom as
// required. Lines beyond height are cropped. It mirrors Segment.align_top.
func AlignTop(lines [][]Segment, width, height int, style *Style, newLines ...bool) [][]Segment {
	extraLines := height - len(lines)
	if extraLines == 0 {
		return segmentCloneLines(lines)
	}
	base := segmentCloneLines(lines[:pySliceStop(len(lines), height)])
	blank := segmentAlignBlank(width, style, segmentBoolArg(newLines, false))
	for index := 0; index < extraLines; index++ {
		base = append(base, segmentCloneSegments(blank))
	}
	return base
}

// AlignBottom aligns lines to the bottom, adding extra blank lines above as
// required. Lines beyond height are cropped. It mirrors Segment.align_bottom.
func AlignBottom(lines [][]Segment, width, height int, style *Style, newLines ...bool) [][]Segment {
	extraLines := height - len(lines)
	if extraLines == 0 {
		return segmentCloneLines(lines)
	}
	base := segmentCloneLines(lines[:pySliceStop(len(lines), height)])
	blank := segmentAlignBlank(width, style, segmentBoolArg(newLines, false))
	result := make([][]Segment, 0, len(base)+segmentMaxInt(extraLines, 0))
	for index := 0; index < extraLines; index++ {
		result = append(result, segmentCloneSegments(blank))
	}
	return append(result, base...)
}

// AlignMiddle aligns lines to the middle, adding extra blank lines above and
// below as required. Lines beyond height are cropped. It mirrors
// Segment.align_middle.
func AlignMiddle(lines [][]Segment, width, height int, style *Style, newLines ...bool) [][]Segment {
	extraLines := height - len(lines)
	if extraLines == 0 {
		return segmentCloneLines(lines)
	}
	base := segmentCloneLines(lines[:pySliceStop(len(lines), height)])
	blank := segmentAlignBlank(width, style, segmentBoolArg(newLines, false))
	topLines := pyFloorDivInt(extraLines, 2)
	bottomLines := extraLines - topLines
	result := make([][]Segment, 0, len(base)+segmentMaxInt(extraLines, 0))
	for index := 0; index < topLines; index++ {
		result = append(result, segmentCloneSegments(blank))
	}
	result = append(result, base...)
	for index := 0; index < bottomLines; index++ {
		result = append(result, segmentCloneSegments(blank))
	}
	return result
}

// segmentCloneLines returns a copy of the outer slice of lines.
func segmentCloneLines(lines [][]Segment) [][]Segment {
	result := make([][]Segment, len(lines))
	copy(result, lines)
	return result
}

// Simplify combines contiguous segments with the same style in to a single
// segment, producing a possibly smaller slice that renders the same way.
//
// It mirrors Segment.simplify. As in Python, a control segment may be merged
// with a following plain segment when the styles compare equal.
func Simplify(segments []Segment) []Segment {
	result := make([]Segment, 0, len(segments))
	if len(segments) == 0 {
		return result
	}
	last := segments[0]
	for _, segment := range segments[1:] {
		if stylePointerEqual(last.Style, segment.Style) && len(segment.Control) == 0 {
			last = Segment{Text: last.Text + segment.Text, Style: last.Style}
		} else {
			result = append(result, last)
			last = segment
		}
	}
	result = append(result, last)
	return result
}

// StripLinks removes all links from the styles of an iterable of segments.
//
// It mirrors Segment.strip_links. Segments with control codes or with no
// style are returned unchanged.
func StripLinks(segments []Segment) []Segment {
	result := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		if len(segment.Control) > 0 || segment.Style == nil {
			result = append(result, segment)
			continue
		}
		var newStyle *Style
		if !segment.Style.IsNull() {
			updated := segment.Style.UpdateLink(nil)
			newStyle = &updated
		}
		result = append(result, Segment{Text: segment.Text, Style: newStyle})
	}
	return result
}

// StripStyles removes all styles from an iterable of segments, replacing them
// with nil. Control codes are preserved. It mirrors Segment.strip_styles.
func StripStyles(segments []Segment) []Segment {
	result := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		result = append(result, Segment{Text: segment.Text, Style: nil, Control: segment.Control})
	}
	return result
}

// RemoveColor removes all color from an iterable of segments. It mirrors
// Segment.remove_color.
func RemoveColor(segments []Segment) []Segment {
	result := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		if segment.Style != nil && !segment.Style.IsNull() {
			colorless := segment.Style.WithoutColor()
			result = append(result, Segment{Text: segment.Text, Style: &colorless, Control: segment.Control})
		} else {
			result = append(result, Segment{Text: segment.Text, Style: nil, Control: segment.Control})
		}
	}
	return result
}

// Divide divides a slice of segments in to portions at the given cell
// positions (cuts). It mirrors Segment.divide.
func Divide(segments []Segment, cuts []int) [][]Segment {
	result := make([][]Segment, 0)
	splitSegments := make([]Segment, 0)
	cutIndex := 0
	nextCut := func() int {
		if cutIndex < len(cuts) {
			cut := cuts[cutIndex]
			cutIndex++
			return cut
		}
		return -1
	}

	var cut int
	for {
		cut = nextCut()
		if cut == -1 {
			return result
		}
		if cut != 0 {
			break
		}
		result = append(result, make([]Segment, 0))
	}
	pos := 0

	for _, segment := range segments {
		text, control := segment.Text, segment.Control
		for text != "" {
			var endPos int
			if len(control) > 0 {
				endPos = pos
			} else {
				endPos = pos + CachedCellLen(text)
			}
			if endPos < cut {
				splitSegments = append(splitSegments, segment)
				pos = endPos
				break
			}
			if endPos == cut {
				splitSegments = append(splitSegments, segment)
				result = append(result, segmentCloneSegments(splitSegments))
				splitSegments = make([]Segment, 0)
				pos = endPos

				cut = nextCut()
				if cut == -1 {
					// splitSegments was cleared above, so there is nothing
					// left to yield (mirrors the `if split_segments` check in
					// Python, which is always false here).
					return result
				}
				break
			}

			// endPos > cut: split the segment at the cut position.
			before, after := SplitCells(segment, cut-pos)
			segment = after
			text, control = segment.Text, segment.Control
			splitSegments = append(splitSegments, before)
			result = append(result, segmentCloneSegments(splitSegments))
			splitSegments = make([]Segment, 0)
			pos = cut

			cut = nextCut()
			if cut == -1 {
				// splitSegments was cleared above, so there is nothing left to
				// yield.
				return result
			}
		}
	}
	result = append(result, segmentCloneSegments(splitSegments))
	return result
}

// Segments is a simple renderable to render an iterable of segments. This
// type may be useful if you want to print segments outside of a Render
// method. It mirrors rich.segment.Segments.
type Segments struct {
	// Segments are the segments to render.
	Segments []Segment
	// NewLines adds a newline after each segment when true.
	NewLines bool
}

// NewSegments creates a Segments renderable, copying the segments slice.
func NewSegments(segments []Segment, newLines ...bool) *Segments {
	return &Segments{
		Segments: segmentCloneSegments(segments),
		NewLines: segmentBoolArg(newLines, false),
	}
}

// Render renders the segments, optionally inserting a newline after each.
func (s Segments) Render(console *Console, options ConsoleOptions) []Segment {
	if s.NewLines {
		line := SegmentLine()
		result := make([]Segment, 0, len(s.Segments)*2)
		for _, segment := range s.Segments {
			result = append(result, segment, line)
		}
		return result
	}
	return segmentCloneSegments(s.Segments)
}

// SegmentLines is a simple renderable containing a number of lines of
// segments. It mirrors rich.segment.SegmentLines.
type SegmentLines struct {
	// Lines are the lines of segments to render.
	Lines [][]Segment
	// NewLines inserts a newline after each line when true.
	NewLines bool
}

// NewSegmentLines creates a SegmentLines renderable, copying the outer slice
// of lines.
func NewSegmentLines(lines [][]Segment, newLines ...bool) *SegmentLines {
	return &SegmentLines{
		Lines:    segmentCloneLines(lines),
		NewLines: segmentBoolArg(newLines, false),
	}
}

// Render renders the lines, optionally inserting a newline after each line.
func (s SegmentLines) Render(console *Console, options ConsoleOptions) []Segment {
	result := make([]Segment, 0)
	newLine := SegmentLine()
	for _, line := range s.Lines {
		result = append(result, line...)
		if s.NewLines {
			result = append(result, newLine)
		}
	}
	return result
}

// Compile-time interface checks.
var (
	_ Renderable = Segments{}
	_ Renderable = SegmentLines{}
)
