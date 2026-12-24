package winconsole

import (
	"math"

	"github.com/chhongzh/go-rich/core"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// WindowsTerminal is the interface used by [LegacyWindowsRender]. It is
// satisfied by [LegacyWindowsTerm] and mirrors the methods the Python
// renderer calls on it.
type WindowsTerminal interface {
	WriteText(text string)
	WriteStyled(text string, style *stylepkg.Style)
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
func LegacyWindowsRender(buffer []core.Segment, term WindowsTerminal) {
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
			case core.ControlTypeCursorMoveTo:
				x, y := LegacyWindowsIntParam(controlCode, 0), LegacyWindowsIntParam(controlCode, 1)
				term.MoveCursorTo(WindowsCoordinates{Row: y - 1, Col: x - 1})
			case core.ControlTypeCarriageReturn:
				term.WriteText("\r")
			case core.ControlTypeHome:
				term.MoveCursorTo(WindowsCoordinates{Row: 0, Col: 0})
			case core.ControlTypeCursorUp:
				term.MoveCursorUp()
			case core.ControlTypeCursorDown:
				term.MoveCursorDown()
			case core.ControlTypeCursorForward:
				term.MoveCursorForward()
			case core.ControlTypeCursorBackward:
				term.MoveCursorBackward()
			case core.ControlTypeCursorMoveToColumn:
				column := LegacyWindowsIntParam(controlCode, 0)
				term.MoveCursorToColumn(column - 1)
			case core.ControlTypeHideCursor:
				term.HideCursor()
			case core.ControlTypeShowCursor:
				term.ShowCursor()
			case core.ControlTypeEraseInLine:
				switch LegacyWindowsIntParam(controlCode, 0) {
				case 0:
					term.EraseEndOfLine()
				case 1:
					term.EraseStartOfLine()
				case 2:
					term.EraseLine()
				}
			case core.ControlTypeSetWindowTitle:
				term.SetTitle(LegacyWindowsStringParam(controlCode, 0))
			case core.ControlTypeBell, core.ControlTypeClear,
				core.ControlTypeEnableAltScreen, core.ControlTypeDisableAltScreen:
				// No legacy Windows console equivalent; Python ignores these too.
			}
		}
	}
}

// legacyWindowsIntParam returns the nth parameter of a control code as an
// int, or 0 when it is missing or not numeric.
func LegacyWindowsIntParam(code core.ControlCode, index int) int {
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
		if value > math.MaxInt {
			return math.MaxInt
		}
		return int(value) //nolint:gosec // value is bounded by math.MaxInt above
	case float64:
		return int(value)
	case float32:
		return int(value)
	}
	return 0
}

// legacyWindowsStringParam returns the nth parameter of a control code as a
// string, or "" when it is missing or not a string.
func LegacyWindowsStringParam(code core.ControlCode, index int) string {
	if index < 0 || index >= len(code.Params) {
		return ""
	}
	if value, ok := code.Params[index].(string); ok {
		return value
	}
	return ""
}
