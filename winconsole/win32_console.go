package winconsole

import (
	"io"
	"math"
	"unicode/utf8"

	colorpkg "github.com/chhongzh/go-rich/color"
	stylepkg "github.com/chhongzh/go-rich/style"
)

const (
	// STDOUT is the standard output device identifier (STD_OUTPUT_HANDLE).
	STDOUT = -11
	// ENABLE_VIRTUAL_TERMINAL_PROCESSING is the console mode flag which
	// enables VT100 escape sequences.
	ENABLE_VIRTUAL_TERMINAL_PROCESSING = 4 //nolint:revive // Python-compatible constant name
)

// LegacyWindowsError is raised when a legacy Windows Console API call fails.
// It mirrors rich._win32_console.LegacyWindowsError.
type LegacyWindowsError struct {
	Message string
}

// Error implements error.
func (e *LegacyWindowsError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return "LegacyWindowsError"
	}
	return e.Message
}

// COORD is the Win32 COORD structure: coordinates in the Windows Console API
// are (X, Y), where X is the column and Y is the row.
type COORD struct {
	X int16
	Y int16
}

// WindowsCoordinates holds coordinates in the Windows Console API. Python
// notes that coordinates are (y, x), not (x, y); this type prevents that
// confusion. Rows and columns are indexed from 0.
//
// It mirrors rich._win32_console.WindowsCoordinates.
type WindowsCoordinates struct {
	Row int
	Col int
}

// NewWindowsCoordinates creates a WindowsCoordinates with the given row and
// column.
func NewWindowsCoordinates(row, col int) WindowsCoordinates {
	return WindowsCoordinates{Row: row, Col: col}
}

// FromParam converts WindowsCoordinates into a COORD structure (X=col,
// Y=row). It mirrors WindowsCoordinates.from_param, which ctypes calls to
// perform the conversion.
func (c WindowsCoordinates) FromParam() COORD {
	return COORD{X: clampInt16(c.Col), Y: clampInt16(c.Row)}
}

// coordPacked returns the COORD structure packed into a uintptr for passing to
// Win32 functions by value (X in the low 16 bits, Y in the high 16 bits).
func (c WindowsCoordinates) CoordPacked() uintptr {
	return uintptr(clampUint16(c.Col)) | uintptr(clampUint16(c.Row))<<16
}

// clampInt16 clamps value to the signed 16-bit range used by Win32 COORD.
func clampInt16(value int) int16 {
	switch {
	case value < math.MinInt16:
		return math.MinInt16
	case value > math.MaxInt16:
		return math.MaxInt16
	default:
		return int16(value) //nolint:gosec // value is explicitly bounded above
	}
}

// clampUint16 clamps value to the unsigned 16-bit range.
func clampUint16(value int) uint16 {
	switch {
	case value < 0:
		return 0
	case value > math.MaxUint16:
		return math.MaxUint16
	default:
		return uint16(value) //nolint:gosec // value is explicitly bounded above
	}
}

// clampUint32 clamps value to the unsigned 32-bit range.
func clampUint32(value int) uint32 {
	switch {
	case value < 0:
		return 0
	case int64(value) > int64(math.MaxUint32):
		return math.MaxUint32
	default:
		return uint32(value) //nolint:gosec // value is explicitly bounded above
	}
}

// SmallRect is the Win32 SMALL_RECT structure.
type SmallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

// ConsoleScreenBufferInfo holds information about a console screen buffer.
// It mirrors rich._win32_console.CONSOLE_SCREEN_BUFFER_INFO, with Go field
// names for the Win32 members:
//
//	dwSize               -> Size
//	dwCursorPosition     -> CursorPosition
//	wAttributes          -> Attributes
//	srWindow             -> Window
//	dwMaximumWindowSize  -> MaximumWindowSize
type ConsoleScreenBufferInfo struct {
	Size              WindowsCoordinates
	CursorPosition    WindowsCoordinates
	Attributes        uint16
	Window            SmallRect
	MaximumWindowSize WindowsCoordinates
}

// ConsoleCursorInfo holds cursor visibility and size information. It mirrors
// rich._win32_console.CONSOLE_CURSOR_INFO:
//
//	dwSize   -> Size
//	bVisible -> Visible
type ConsoleCursorInfo struct {
	Size    uint32
	Visible bool
}

// Win32 console API functions. They are variables so tests can substitute
// implementations; their default values call the real Windows API on Windows
// and return zero values elsewhere.
var (
	// GetStdHandle retrieves a handle to the specified standard device.
	// The optional handle argument defaults to STDOUT.
	GetStdHandle = win32GetStdHandle
	// GetConsoleMode retrieves the current output mode of a console screen
	// buffer, returning a *LegacyWindowsError on failure.
	GetConsoleMode = win32GetConsoleMode
	// FillConsoleOutputCharacter writes a character to the console screen
	// buffer a specified number of times, beginning at start.
	FillConsoleOutputCharacter = win32FillConsoleOutputCharacter
	// FillConsoleOutputAttribute sets the character attributes for a
	// specified number of cells beginning at start.
	FillConsoleOutputAttribute = win32FillConsoleOutputAttribute
	// SetConsoleTextAttribute sets the colour attributes for text written
	// after the call.
	SetConsoleTextAttribute = win32SetConsoleTextAttribute
	// GetConsoleScreenBufferInfo retrieves information about a console
	// screen buffer.
	GetConsoleScreenBufferInfo = win32GetConsoleScreenBufferInfo
	// SetConsoleCursorPosition sets the cursor position in the console
	// screen buffer.
	SetConsoleCursorPosition = win32SetConsoleCursorPosition
	// GetConsoleCursorInfo fills cursorInfo with the cursor visibility and
	// size.
	GetConsoleCursorInfo = win32GetConsoleCursorInfo
	// SetConsoleCursorInfo sets the cursor visibility and size.
	SetConsoleCursorInfo = win32SetConsoleCursorInfo
	// SetConsoleTitle sets the title of the current console window.
	SetConsoleTitle = win32SetConsoleTitle
)

// LegacyWindowsTermBrightBit is the intensity bit added to ANSI colors for
// bold text. It mirrors LegacyWindowsTerm.BRIGHT_BIT.
const LegacyWindowsTermBrightBit = 8

// LegacyWindowsAnsiToWindows maps ANSI color numbers (indices) to Windows
// Console API color numbers (values). It mirrors
// LegacyWindowsTerm.ANSI_TO_WINDOWS.
var LegacyWindowsAnsiToWindows = []int{
	0,  // black
	4,  // red
	2,  // green
	6,  // yellow
	1,  // blue
	5,  // magenta
	3,  // cyan
	7,  // white
	8,  // bright black (grey)
	12, // bright red
	10, // bright green
	14, // bright yellow
	9,  // bright blue
	13, // bright magenta
	11, // bright cyan
	15, // bright white
}

// LegacyWindowsTerm allows interaction with the legacy Windows Console API.
// It should only be used where virtual terminal processing is not available.
// It mirrors rich._win32_console.LegacyWindowsTerm.
type LegacyWindowsTerm struct {
	// Handle is the console output handle (from GetStdHandle(STDOUT)).
	Handle uintptr
	// DefaultText is the default console text attributes (wAttributes).
	DefaultText int
	// DefaultFore is the default foreground color (0-7).
	DefaultFore int
	// DefaultBack is the default background color (0-7).
	DefaultBack int
	// DefaultAttrs is the default foreground and background combined
	// (fore | back<<4).
	DefaultAttrs int
	// File is the file output is written to.
	File io.Writer
}

// NewLegacyWindowsTerm creates a LegacyWindowsTerm writing to file. It
// queries the standard output handle and the current screen buffer
// attributes, as Python's LegacyWindowsTerm.__init__ does.
func NewLegacyWindowsTerm(file io.Writer) *LegacyWindowsTerm {
	handle := GetStdHandle(STDOUT)
	defaultText := int(GetConsoleScreenBufferInfo(handle).Attributes)
	term := &LegacyWindowsTerm{
		Handle:      handle,
		DefaultText: defaultText,
		File:        file,
	}
	term.DefaultFore = defaultText & 7
	term.DefaultBack = (defaultText >> 4) & 7
	term.DefaultAttrs = term.DefaultFore | (term.DefaultBack << 4)
	return term
}

// CursorPosition returns the current position of the cursor (0-based). It
// mirrors the cursor_position property.
func (t *LegacyWindowsTerm) CursorPosition() WindowsCoordinates {
	return GetConsoleScreenBufferInfo(t.Handle).CursorPosition
}

// ScreenSize returns the current size of the console screen buffer in
// character columns and rows (Col is the width, Row is the height). It mirrors
// the screen_size property.
func (t *LegacyWindowsTerm) ScreenSize() WindowsCoordinates {
	return GetConsoleScreenBufferInfo(t.Handle).Size
}

// WriteText writes text directly to the terminal without modifying styles
// and flushes it. It mirrors LegacyWindowsTerm.write_text.
func (t *LegacyWindowsTerm) WriteText(text string) {
	if t.File == nil {
		return
	}
	_, _ = io.WriteString(t.File, text)
	if flusher, ok := t.File.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
}

// WriteStyled writes styled text to the terminal, setting the console text
// attributes before the text and restoring the default attributes afterwards.
// It mirrors LegacyWindowsTerm.write_styled.
func (t *LegacyWindowsTerm) WriteStyled(text string, style *stylepkg.Style) {
	if style == nil {
		t.WriteText(text)
		return
	}
	color := style.Color
	bgcolor := style.Bgcolor
	if stylepkg.StyleBoolTrue(style.Reverse) {
		color, bgcolor = bgcolor, color
	}

	fore := t.DefaultFore
	if color != nil {
		fore = color.Downgrade(colorpkg.ColorSystemWindows).Number
		if fore < 0 {
			// Default to ANSI 7: White.
			fore = 7
		}
		if stylepkg.StyleBoolTrue(style.Bold) {
			fore |= LegacyWindowsTermBrightBit
		}
		if stylepkg.StyleBoolTrue(style.Dim) {
			fore &^= LegacyWindowsTermBrightBit
		}
		fore = LegacyWindowsANSIToWindows(fore)
	}

	back := t.DefaultBack
	if bgcolor != nil {
		back = bgcolor.Downgrade(colorpkg.ColorSystemWindows).Number
		if back < 0 {
			// Default to ANSI 0: Black.
			back = 0
		}
		back = LegacyWindowsANSIToWindows(back)
	}

	SetConsoleTextAttribute(t.Handle, fore|(back<<4))
	t.WriteText(text)
	SetConsoleTextAttribute(t.Handle, t.DefaultText)
}

// legacyWindowsANSIToWindows looks up an ANSI color number in
// LegacyWindowsAnsiToWindows, falling back to white (7) for out-of-range
// values.
func LegacyWindowsANSIToWindows(ansi int) int {
	if ansi >= 0 && ansi < len(LegacyWindowsAnsiToWindows) {
		return LegacyWindowsAnsiToWindows[ansi]
	}
	return 7
}

// MoveCursorTo sets the position of the cursor. Negative rows or columns are
// ignored. It mirrors LegacyWindowsTerm.move_cursor_to.
func (t *LegacyWindowsTerm) MoveCursorTo(newPosition WindowsCoordinates) {
	if newPosition.Col < 0 || newPosition.Row < 0 {
		return
	}
	SetConsoleCursorPosition(t.Handle, newPosition)
}

// EraseLine erases all content on the line the cursor is currently on. It
// mirrors LegacyWindowsTerm.erase_line.
func (t *LegacyWindowsTerm) EraseLine() {
	screenSize := t.ScreenSize()
	cursorPosition := t.CursorPosition()
	cellsToErase := screenSize.Col
	start := WindowsCoordinates{Row: cursorPosition.Row, Col: 0}
	FillConsoleOutputCharacter(t.Handle, " ", cellsToErase, start)
	FillConsoleOutputAttribute(t.Handle, t.DefaultAttrs, cellsToErase, start)
}

// EraseEndOfLine erases all content from the cursor position to the end of
// the line. It mirrors LegacyWindowsTerm.erase_end_of_line.
func (t *LegacyWindowsTerm) EraseEndOfLine() {
	cursorPosition := t.CursorPosition()
	cellsToErase := t.ScreenSize().Col - cursorPosition.Col
	FillConsoleOutputCharacter(t.Handle, " ", cellsToErase, cursorPosition)
	FillConsoleOutputAttribute(t.Handle, t.DefaultAttrs, cellsToErase, cursorPosition)
}

// EraseStartOfLine erases all content from the cursor position to the start
// of the line. It mirrors LegacyWindowsTerm.erase_start_of_line.
func (t *LegacyWindowsTerm) EraseStartOfLine() {
	cursorPosition := t.CursorPosition()
	start := WindowsCoordinates{Row: cursorPosition.Row, Col: 0}
	FillConsoleOutputCharacter(t.Handle, " ", cursorPosition.Col, start)
	FillConsoleOutputAttribute(t.Handle, t.DefaultAttrs, cursorPosition.Col, start)
}

// MoveCursorUp moves the cursor up a single cell. It mirrors
// LegacyWindowsTerm.move_cursor_up.
func (t *LegacyWindowsTerm) MoveCursorUp() {
	cursorPosition := t.CursorPosition()
	SetConsoleCursorPosition(t.Handle, WindowsCoordinates{
		Row: cursorPosition.Row - 1,
		Col: cursorPosition.Col,
	})
}

// MoveCursorDown moves the cursor down a single cell. It mirrors
// LegacyWindowsTerm.move_cursor_down.
func (t *LegacyWindowsTerm) MoveCursorDown() {
	cursorPosition := t.CursorPosition()
	SetConsoleCursorPosition(t.Handle, WindowsCoordinates{
		Row: cursorPosition.Row + 1,
		Col: cursorPosition.Col,
	})
}

// MoveCursorForward moves the cursor forward a single cell, wrapping to the
// next line when required. It mirrors LegacyWindowsTerm.move_cursor_forward.
func (t *LegacyWindowsTerm) MoveCursorForward() {
	cursorPosition := t.CursorPosition()
	row, col := cursorPosition.Row, cursorPosition.Col
	if col == t.ScreenSize().Col-1 {
		row++
		col = 0
	} else {
		col++
	}
	SetConsoleCursorPosition(t.Handle, WindowsCoordinates{Row: row, Col: col})
}

// MoveCursorToColumn moves the cursor to the zero-based column index, staying
// on the same row. It mirrors LegacyWindowsTerm.move_cursor_to_column.
func (t *LegacyWindowsTerm) MoveCursorToColumn(column int) {
	row := t.CursorPosition().Row
	SetConsoleCursorPosition(t.Handle, WindowsCoordinates{Row: row, Col: column})
}

// MoveCursorBackward moves the cursor backward a single cell, wrapping to the
// previous line when required. It mirrors
// LegacyWindowsTerm.move_cursor_backward.
func (t *LegacyWindowsTerm) MoveCursorBackward() {
	cursorPosition := t.CursorPosition()
	row, col := cursorPosition.Row, cursorPosition.Col
	if col == 0 {
		row--
		col = t.ScreenSize().Col - 1
	} else {
		col--
	}
	SetConsoleCursorPosition(t.Handle, WindowsCoordinates{Row: row, Col: col})
}

// HideCursor hides the cursor, preserving its size. It mirrors
// LegacyWindowsTerm.hide_cursor.
func (t *LegacyWindowsTerm) HideCursor() {
	currentCursorSize := t.cursorSize()
	SetConsoleCursorInfo(t.Handle, &ConsoleCursorInfo{Size: clampUint32(currentCursorSize), Visible: false})
}

// ShowCursor shows the cursor, preserving its size. It mirrors
// LegacyWindowsTerm.show_cursor.
func (t *LegacyWindowsTerm) ShowCursor() {
	currentCursorSize := t.cursorSize()
	SetConsoleCursorInfo(t.Handle, &ConsoleCursorInfo{Size: clampUint32(currentCursorSize), Visible: true})
}

// SetTitle sets the title of the terminal window. As in Python, the title
// must be shorter than 255 characters; a longer title panics (Python raises
// AssertionError).
func (t *LegacyWindowsTerm) SetTitle(title string) {
	if utf8.RuneCountInString(title) >= 255 {
		panic("Console title must be less than 255 characters")
	}
	SetConsoleTitle(title)
}

// cursorSize returns the percentage of the character cell that is filled by
// the cursor. It mirrors LegacyWindowsTerm._get_cursor_size.
func (t *LegacyWindowsTerm) cursorSize() int {
	cursorInfo := ConsoleCursorInfo{}
	GetConsoleCursorInfo(t.Handle, &cursorInfo)
	return int(cursorInfo.Size)
}

// Compile-time interface check (defined in windows_renderer.go).
var _ WindowsTerminal = (*LegacyWindowsTerm)(nil)
