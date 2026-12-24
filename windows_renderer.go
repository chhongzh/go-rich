package rich

// Port of rich/_windows_renderer.py.
//
// legacy_windows_render makes appropriate Windows Console API calls based on
// the segments in a buffer. In Python the function takes a LegacyWindowsTerm;
// in Go it accepts the [WindowsTerminal] interface, which
// [LegacyWindowsTerm] implements and tests can mock.

// WindowsTerminal is the interface used by [LegacyWindowsRender]. It is
// satisfied by [LegacyWindowsTerm] and mirrors the methods the Python
// renderer calls on it.
type WindowsTerminal interface {
	WriteText(text string)
	WriteStyled(text string, style *Style)
	MoveCursorTo(newPosition WindowsCoordinates)
	MoveCursorUp()
	MoveCursorDown()
	MoveCursorForward()
	MoveCursorBackward()
	MoveCursorToColumn(column int)
	HideCursor()
	ShowCursor()
	EraseEndOfLine()
	EraseStartOfLine()
	EraseLine()
	SetTitle(title string)
}

// LegacyWindowsRender makes appropriate Windows Console API calls based on
// the segments in buffer. It mirrors rich._windows_renderer.legacy_windows_render.
func LegacyWindowsRender(buffer []Segment, term WindowsTerminal) {
	for _, segment := range buffer {
		if len(segment.Control) == 0 {
			if segment.Style != nil && !segment.Style.IsNull() {
				term.WriteStyled(segment.Text, segment.Style)
			} else {
				term.WriteText(segment.Text)
			}
			continue
		}
		for _, controlCode := range segment.Control {
			switch controlCode.Type {
			case ControlTypeCursorMoveTo:
				x, y := legacyWindowsIntParam(controlCode, 0), legacyWindowsIntParam(controlCode, 1)
				term.MoveCursorTo(WindowsCoordinates{Row: y - 1, Col: x - 1})
			case ControlTypeCarriageReturn:
				term.WriteText("\r")
			case ControlTypeHome:
				term.MoveCursorTo(WindowsCoordinates{Row: 0, Col: 0})
			case ControlTypeCursorUp:
				term.MoveCursorUp()
			case ControlTypeCursorDown:
				term.MoveCursorDown()
			case ControlTypeCursorForward:
				term.MoveCursorForward()
			case ControlTypeCursorBackward:
				term.MoveCursorBackward()
			case ControlTypeCursorMoveToColumn:
				column := legacyWindowsIntParam(controlCode, 0)
				term.MoveCursorToColumn(column - 1)
			case ControlTypeHideCursor:
				term.HideCursor()
			case ControlTypeShowCursor:
				term.ShowCursor()
			case ControlTypeEraseInLine:
				switch legacyWindowsIntParam(controlCode, 0) {
				case 0:
					term.EraseEndOfLine()
				case 1:
					term.EraseStartOfLine()
				case 2:
					term.EraseLine()
				}
			case ControlTypeSetWindowTitle:
				term.SetTitle(legacyWindowsStringParam(controlCode, 0))
			}
		}
	}
}

// legacyWindowsIntParam returns the nth parameter of a control code as an
// int, or 0 when it is missing or not numeric.
func legacyWindowsIntParam(code ControlCode, index int) int {
	if index < 0 || index >= len(code.Params) {
		return 0
	}
	switch value := code.Params[index].(type) {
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
	case float64:
		return int(value)
	case float32:
		return int(value)
	}
	return 0
}

// legacyWindowsStringParam returns the nth parameter of a control code as a
// string, or "" when it is missing or not a string.
func legacyWindowsStringParam(code ControlCode, index int) string {
	if index < 0 || index >= len(code.Params) {
		return ""
	}
	if value, ok := code.Params[index].(string); ok {
		return value
	}
	return ""
}
