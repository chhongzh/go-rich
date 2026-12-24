package rich

// Port of rich/control.py.
//
// Control codes are non-printable sequences that typically move the cursor or
// modify the terminal state. This file provides the Control renderable which
// inserts one or more control codes, the formatting table for control codes
// and helpers to strip or escape control characters in text.

import (
	"fmt"
	"strconv"
	"strings"
)

// StripControlCodePoints are the codepoints removed by [StripControlCodes].
// It mirrors STRIP_CONTROL_CODES in rich.control: bell, backspace, vertical
// tab, form feed and carriage return.
var StripControlCodePoints = []rune{7, 8, 11, 12, 13}

// ControlEscape maps stripped control codepoints to their escaped textual
// representation. It mirrors CONTROL_ESCAPE in rich.control.
var ControlEscape = map[rune]string{
	7:  `\a`,
	8:  `\b`,
	11: `\v`,
	12: `\f`,
	13: `\r`,
}

// StripControlCodes removes control codes from text. It mirrors
// strip_control_codes.
func StripControlCodes(text string) string {
	if !containsControlCodePoint(text) {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text))
	for _, character := range text {
		if isControlCodePoint(character) {
			continue
		}
		builder.WriteRune(character)
	}
	return builder.String()
}

// EscapeControlCodes replaces control codes in text with their "escaped"
// equivalent (for example "\r" becomes "\\r"). It mirrors
// escape_control_codes.
func EscapeControlCodes(text string) string {
	if !containsControlCodePoint(text) {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text))
	for _, character := range text {
		if replacement, ok := ControlEscape[character]; ok {
			builder.WriteString(replacement)
		} else {
			builder.WriteRune(character)
		}
	}
	return builder.String()
}

// isControlCodePoint reports whether the rune is one of the stripped control
// codepoints.
func isControlCodePoint(character rune) bool {
	switch character {
	case 7, 8, 11, 12, 13:
		return true
	}
	return false
}

// containsControlCodePoint reports whether text contains any of the stripped
// control codepoints.
func containsControlCodePoint(text string) bool {
	for _, character := range text {
		if isControlCodePoint(character) {
			return true
		}
	}
	return false
}

// ControlCodesFormat maps each ControlType to a function which formats its
// parameters as the corresponding terminal escape sequence. It mirrors
// CONTROL_CODES_FORMAT in rich.control.
//
// The functions receive the control code parameters as positional arguments:
// CURSOR_UP, CURSOR_DOWN, CURSOR_FORWARD, CURSOR_BACKWARD,
// CURSOR_MOVE_TO_COLUMN and ERASE_IN_LINE expect one integer parameter,
// CURSOR_MOVE_TO expects two integer parameters (x, y) and SET_WINDOW_TITLE
// expects a title. Other control codes ignore their parameters.
var ControlCodesFormat = map[ControlType]func(params ...any) string{
	ControlTypeBell: func(params ...any) string {
		return "\x07"
	},
	ControlTypeCarriageReturn: func(params ...any) string {
		return "\r"
	},
	ControlTypeHome: func(params ...any) string {
		return "\x1b[H"
	},
	ControlTypeClear: func(params ...any) string {
		return "\x1b[2J"
	},
	ControlTypeEnableAltScreen: func(params ...any) string {
		return "\x1b[?1049h"
	},
	ControlTypeDisableAltScreen: func(params ...any) string {
		return "\x1b[?1049l"
	},
	ControlTypeShowCursor: func(params ...any) string {
		return "\x1b[?25h"
	},
	ControlTypeHideCursor: func(params ...any) string {
		return "\x1b[?25l"
	},
	ControlTypeCursorUp: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)) + "A"
	},
	ControlTypeCursorDown: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)) + "B"
	},
	ControlTypeCursorForward: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)) + "C"
	},
	ControlTypeCursorBackward: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)) + "D"
	},
	ControlTypeCursorMoveToColumn: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)+1) + "G"
	},
	ControlTypeEraseInLine: func(params ...any) string {
		return "\x1b[" + strconv.Itoa(controlIntParam(params, 0)) + "K"
	},
	ControlTypeCursorMoveTo: func(params ...any) string {
		x := controlIntParam(params, 0)
		y := controlIntParam(params, 1)
		return "\x1b[" + strconv.Itoa(y+1) + ";" + strconv.Itoa(x+1) + "H"
	},
	ControlTypeSetWindowTitle: func(params ...any) string {
		return "\x1b]0;" + controlStringParam(params, 0) + "\x07"
	},
}

// FormatControlCode returns the terminal escape sequence for a control code.
// It is the Go equivalent of `CONTROL_CODES_FORMAT[code](*params)` and panics
// if the control type has no formatter or a parameter is missing or of the
// wrong type.
func FormatControlCode(code ControlCode) string {
	formatter, ok := ControlCodesFormat[code.Type]
	if !ok {
		panic(fmt.Sprintf("rich: no formatter for control type %d", int(code.Type)))
	}
	return formatter(code.Params...)
}

// controlIntParam extracts an integer parameter for a control code formatter.
func controlIntParam(params []any, index int) int {
	if index >= len(params) {
		panic(fmt.Sprintf("rich: control code is missing parameter %d", index))
	}
	switch value := params[index].(type) {
	case int:
		return value
	case int8:
		return int(value)
	case int16:
		return int(value)
	case int32:
		return int(value)
	case int64:
		return int(value)
	case uint:
		return int(value)
	case uint8:
		return int(value)
	case uint16:
		return int(value)
	case uint32:
		return int(value)
	case uint64:
		return int(value)
	case uintptr:
		return int(value)
	}
	panic(fmt.Sprintf("rich: control code parameter %d must be an integer, got %T", index, params[index]))
}

// controlStringParam extracts a string parameter for a control code
// formatter. Non-string values are converted with fmt.Sprint, which mirrors
// Python's f-string str() conversion.
func controlStringParam(params []any, index int) string {
	if index >= len(params) {
		panic(fmt.Sprintf("rich: control code is missing parameter %d", index))
	}
	value := params[index]
	if text, ok := value.(string); ok {
		return text
	}
	if value == nil {
		return "None"
	}
	return fmt.Sprint(value)
}

// Control is a renderable that inserts control codes (non printable, but may
// move the cursor).
//
// It mirrors rich.control.Control. Construct one with [NewControl] or one of
// the helper constructors such as [ControlBell], [ControlHome] or
// [ControlMoveTo].
type Control struct {
	// Segment is the rendered control segment containing the escape sequences
	// in Text and the control codes in Control.
	Segment Segment
}

// NewControl creates a Control from control codes. Each code may be a
// [ControlType] (a bare control type without parameters) or a [ControlCode]
// (a control type with parameters). It mirrors `Control(*codes)` where each
// argument is a ControlType or a ControlCode tuple.
func NewControl(codes ...any) *Control {
	controlCodes := make([]ControlCode, 0, len(codes))
	for _, code := range codes {
		switch value := code.(type) {
		case ControlType:
			controlCodes = append(controlCodes, ControlCode{Type: value})
		case ControlCode:
			controlCodes = append(controlCodes, value)
		case *ControlCode:
			if value == nil {
				panic("rich: control code must not be nil")
			}
			controlCodes = append(controlCodes, *value)
		default:
			panic(fmt.Sprintf("rich: invalid control code %v (%T); expected ControlType or ControlCode", code, code))
		}
	}

	var builder strings.Builder
	for _, controlCode := range controlCodes {
		builder.WriteString(FormatControlCode(controlCode))
	}
	return &Control{
		Segment: Segment{
			Text:    builder.String(),
			Style:   nil,
			Control: controlCodes,
		},
	}
}

// ControlBell rings the 'bell'. It mirrors Control.bell().
func ControlBell() *Control {
	return NewControl(ControlTypeBell)
}

// ControlHome moves the cursor to the 'home' position. It mirrors
// Control.home().
func ControlHome() *Control {
	return NewControl(ControlTypeHome)
}

// ControlMove moves the cursor relative to the current position: x is the
// horizontal offset and y the vertical offset. It mirrors Control.move().
func ControlMove(x, y int) *Control {
	codes := make([]any, 0, 2)
	if x != 0 {
		controlType := ControlTypeCursorBackward
		if x > 0 {
			controlType = ControlTypeCursorForward
		}
		codes = append(codes, NewControlCode(controlType, controlAbs(x)))
	}
	if y != 0 {
		controlType := ControlTypeCursorUp
		if y > 0 {
			controlType = ControlTypeCursorDown
		}
		codes = append(codes, NewControlCode(controlType, controlAbs(y)))
	}
	return NewControl(codes...)
}

// ControlMoveToColumn moves to the given column (x), optionally adding an
// offset to the row (y). It mirrors Control.move_to_column(x, y=0).
func ControlMoveToColumn(x int, y ...int) *Control {
	offset := segmentIntArg(y, 0)
	if offset != 0 {
		controlType := ControlTypeCursorUp
		if offset > 0 {
			controlType = ControlTypeCursorDown
		}
		return NewControl(
			NewControlCode(ControlTypeCursorMoveToColumn, x),
			NewControlCode(controlType, controlAbs(offset)),
		)
	}
	return NewControl(NewControlCode(ControlTypeCursorMoveToColumn, x))
}

// ControlMoveTo moves the cursor to the absolute position (x, y). It mirrors
// Control.move_to(x, y).
func ControlMoveTo(x, y int) *Control {
	return NewControl(NewControlCode(ControlTypeCursorMoveTo, x, y))
}

// ControlClear clears the screen. It mirrors Control.clear().
func ControlClear() *Control {
	return NewControl(ControlTypeClear)
}

// ControlShowCursor shows or hides the cursor. It mirrors
// Control.show_cursor(show).
func ControlShowCursor(show bool) *Control {
	if show {
		return NewControl(ControlTypeShowCursor)
	}
	return NewControl(ControlTypeHideCursor)
}

// ControlAltScreen enables or disables the alternate screen buffer. Enabling
// it also homes the cursor. It mirrors Control.alt_screen(enable).
func ControlAltScreen(enable bool) *Control {
	if enable {
		return NewControl(ControlTypeEnableAltScreen, ControlTypeHome)
	}
	return NewControl(ControlTypeDisableAltScreen)
}

// ControlTitle sets the terminal window title. It mirrors Control.title().
func ControlTitle(title string) *Control {
	return NewControl(NewControlCode(ControlTypeSetWindowTitle, title))
}

// controlAbs returns the absolute value of an int.
func controlAbs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// String returns the rendered escape sequence of the control. It mirrors
// Control.__str__.
func (c Control) String() string {
	return c.Segment.Text
}

// Render renders the control: the control segment if it contains text,
// otherwise nothing. It mirrors Control.__rich_console__.
func (c Control) Render(console *Console, options ConsoleOptions) []Segment {
	if c.Segment.Text != "" {
		return []Segment{c.Segment}
	}
	return []Segment{}
}

// Compile-time interface checks.
var _ Renderable = Control{}
