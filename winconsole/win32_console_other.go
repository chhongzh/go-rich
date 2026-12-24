//go:build !windows

package winconsole

// Non-Windows stubs for the Win32 console API wrappers declared in
// win32_console.go. They let the package compile on every platform; the
// exported API behaves as if no console were attached.

func win32GetStdHandle(handles ...int) uintptr {
	return 0
}

func win32GetConsoleMode(stdHandle uintptr) (int, error) {
	return 0, &LegacyWindowsError{Message: "Unable to get legacy Windows Console Mode"}
}

func win32FillConsoleOutputCharacter(stdHandle uintptr, char string, length int, start WindowsCoordinates) int {
	return 0
}

func win32FillConsoleOutputAttribute(stdHandle uintptr, attributes int, length int, start WindowsCoordinates) int {
	return 0
}

func win32SetConsoleTextAttribute(stdHandle uintptr, attributes int) bool {
	return false
}

func win32GetConsoleScreenBufferInfo(stdHandle uintptr) ConsoleScreenBufferInfo {
	return ConsoleScreenBufferInfo{}
}

func win32SetConsoleCursorPosition(stdHandle uintptr, coords WindowsCoordinates) bool {
	return false
}

func win32GetConsoleCursorInfo(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
	return false
}

func win32SetConsoleCursorInfo(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
	return false
}

func win32SetConsoleTitle(title string) bool {
	return false
}

func windowsVersionInfo() (major, build uint32) {
	return 0, 0
}
