//go:build windows

package winconsole

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	win32Kernel32 = syscall.NewLazyDLL("kernel32.dll")
	win32Ntdll    = syscall.NewLazyDLL("ntdll.dll")

	win32ProcGetStdHandle                = win32Kernel32.NewProc("GetStdHandle")
	win32ProcGetConsoleMode              = win32Kernel32.NewProc("GetConsoleMode")
	win32ProcFillConsoleOutputCharacterW = win32Kernel32.NewProc("FillConsoleOutputCharacterW")
	win32ProcFillConsoleOutputAttribute  = win32Kernel32.NewProc("FillConsoleOutputAttribute")
	win32ProcSetConsoleTextAttribute     = win32Kernel32.NewProc("SetConsoleTextAttribute")
	win32ProcGetConsoleScreenBufferInfo  = win32Kernel32.NewProc("GetConsoleScreenBufferInfo")
	win32ProcSetConsoleCursorPosition    = win32Kernel32.NewProc("SetConsoleCursorPosition")
	win32ProcGetConsoleCursorInfo        = win32Kernel32.NewProc("GetConsoleCursorInfo")
	win32ProcSetConsoleCursorInfo        = win32Kernel32.NewProc("SetConsoleCursorInfo")
	win32ProcSetConsoleTitleW            = win32Kernel32.NewProc("SetConsoleTitleW")
	win32ProcRtlGetVersion               = win32Ntdll.NewProc("RtlGetVersion")
)

// win32HandleBits returns the 32-bit bit pattern of a Win32 handle constant
// such as STDOUT (-11), which is passed to the API as a DWORD.
func win32HandleBits(handle int) uint32 {
	return uint32(int32(handle)) //nolint:gosec // Win32 pseudo handles are 32-bit two's complement values
}

// win32GetStdHandle calls GetStdHandle; the optional handle defaults to STDOUT.
func win32GetStdHandle(handles ...int) uintptr {
	handle := STDOUT
	if len(handles) > 0 {
		handle = handles[0]
	}
	result, _, _ := win32ProcGetStdHandle.Call(uintptr(win32HandleBits(handle)))
	return result
}

// win32GetConsoleMode calls GetConsoleMode.
func win32GetConsoleMode(stdHandle uintptr) (int, error) {
	var mode uint32
	success, _, _ := win32ProcGetConsoleMode.Call(stdHandle, uintptr(unsafe.Pointer(&mode)))
	if success == 0 {
		return 0, &LegacyWindowsError{Message: "Unable to get legacy Windows Console Mode"}
	}
	return int(mode), nil
}

// win32FillConsoleOutputCharacter calls FillConsoleOutputCharacterW.
func win32FillConsoleOutputCharacter(stdHandle uintptr, char string, length int, start WindowsCoordinates) int {
	codeUnits := utf16.Encode([]rune(char))
	var character uintptr = ' '
	if len(codeUnits) > 0 {
		character = uintptr(codeUnits[0])
	}
	var written uint32
	_, _, _ = win32ProcFillConsoleOutputCharacterW.Call(
		stdHandle,
		character,
		uintptr(clampUint32(length)),
		start.CoordPacked(),
		uintptr(unsafe.Pointer(&written)),
	)
	return int(written)
}

// win32FillConsoleOutputAttribute calls FillConsoleOutputAttribute.
func win32FillConsoleOutputAttribute(stdHandle uintptr, attributes int, length int, start WindowsCoordinates) int {
	var written uint32
	_, _, _ = win32ProcFillConsoleOutputAttribute.Call(
		stdHandle,
		uintptr(clampUint16(attributes)),
		uintptr(clampUint32(length)),
		start.CoordPacked(),
		uintptr(unsafe.Pointer(&written)),
	)
	return int(written)
}

// win32SetConsoleTextAttribute calls SetConsoleTextAttribute.
func win32SetConsoleTextAttribute(stdHandle uintptr, attributes int) bool {
	success, _, _ := win32ProcSetConsoleTextAttribute.Call(stdHandle, uintptr(clampUint16(attributes)))
	return success != 0
}

// win32RawScreenBufferInfo is the Win32 CONSOLE_SCREEN_BUFFER_INFO layout.
type win32RawScreenBufferInfo struct {
	SizeX      int16
	SizeY      int16
	CursorX    int16
	CursorY    int16
	Attributes uint16
	Left       int16
	Top        int16
	Right      int16
	Bottom     int16
	MaxX       int16
	MaxY       int16
}

// win32GetConsoleScreenBufferInfo calls GetConsoleScreenBufferInfo.
func win32GetConsoleScreenBufferInfo(stdHandle uintptr) ConsoleScreenBufferInfo {
	var info win32RawScreenBufferInfo
	success, _, _ := win32ProcGetConsoleScreenBufferInfo.Call(stdHandle, uintptr(unsafe.Pointer(&info)))
	if success == 0 {
		return ConsoleScreenBufferInfo{}
	}
	return ConsoleScreenBufferInfo{
		Size:           WindowsCoordinates{Row: int(info.SizeY), Col: int(info.SizeX)},
		CursorPosition: WindowsCoordinates{Row: int(info.CursorY), Col: int(info.CursorX)},
		Attributes:     info.Attributes,
		Window: SmallRect{
			Left:   info.Left,
			Top:    info.Top,
			Right:  info.Right,
			Bottom: info.Bottom,
		},
		MaximumWindowSize: WindowsCoordinates{Row: int(info.MaxY), Col: int(info.MaxX)},
	}
}

// win32SetConsoleCursorPosition calls SetConsoleCursorPosition.
func win32SetConsoleCursorPosition(stdHandle uintptr, coords WindowsCoordinates) bool {
	success, _, _ := win32ProcSetConsoleCursorPosition.Call(stdHandle, coords.CoordPacked())
	return success != 0
}

// win32RawCursorInfo is the Win32 CONSOLE_CURSOR_INFO layout.
type win32RawCursorInfo struct {
	Size    uint32
	Visible int32
}

// win32GetConsoleCursorInfo calls GetConsoleCursorInfo.
func win32GetConsoleCursorInfo(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
	var info win32RawCursorInfo
	success, _, _ := win32ProcGetConsoleCursorInfo.Call(stdHandle, uintptr(unsafe.Pointer(&info)))
	if success == 0 {
		return false
	}
	if cursorInfo != nil {
		cursorInfo.Size = info.Size
		cursorInfo.Visible = info.Visible != 0
	}
	return true
}

// win32SetConsoleCursorInfo calls SetConsoleCursorInfo.
func win32SetConsoleCursorInfo(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
	if cursorInfo == nil {
		return false
	}
	info := win32RawCursorInfo{Size: cursorInfo.Size}
	if cursorInfo.Visible {
		info.Visible = 1
	}
	success, _, _ := win32ProcSetConsoleCursorInfo.Call(stdHandle, uintptr(unsafe.Pointer(&info)))
	return success != 0
}

// win32SetConsoleTitle calls SetConsoleTitleW.
func win32SetConsoleTitle(title string) bool {
	titlePointer, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	success, _, _ := win32ProcSetConsoleTitleW.Call(uintptr(unsafe.Pointer(titlePointer)))
	return success != 0
}

// win32RawOSVersionInfo is the RTL_OSVERSIONINFOW layout.
type win32RawOSVersionInfo struct {
	Size         uint32
	MajorVersion uint32
	MinorVersion uint32
	BuildNumber  uint32
	PlatformID   uint32
	CSDVersion   [128]uint16
}

// windowsVersionInfo returns the major version and build number of Windows
// using RtlGetVersion, or (0, 0) if it is unavailable.
func windowsVersionInfo() (major, build uint32) {
	if err := win32ProcRtlGetVersion.Find(); err != nil {
		return 0, 0
	}
	var info win32RawOSVersionInfo
	info.Size = uint32(unsafe.Sizeof(info))
	status, _, _ := win32ProcRtlGetVersion.Call(uintptr(unsafe.Pointer(&info)))
	if status != 0 { // STATUS_SUCCESS is 0
		return 0, 0
	}
	return info.MajorVersion, info.BuildNumber
}
