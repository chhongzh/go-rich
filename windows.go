package rich

// Port of rich/_windows.py.
//
// Python tries to import ctypes and the Win32 console API and falls back to
// returning default (false) features when it can't. Go always compiles; the
// implementation checks runtime.GOOS and calls the wrappers in
// win32_console.go, which are stubs on non-Windows systems.

import "runtime"

// WindowsVersionInfo returns the Windows major version and build number. It
// is a variable so tests can substitute a fixed Windows version.
var WindowsVersionInfo = windowsVersionInfo

// WindowsConsoleFeatures describes the Windows features available. It mirrors
// rich._windows.WindowsConsoleFeatures.
type WindowsConsoleFeatures struct {
	// VT reports whether the console supports VT codes.
	VT bool
	// Truecolor reports whether the console supports truecolor.
	Truecolor bool
}

// GetWindowsConsoleFeatures returns the Windows console features. It mirrors
// rich._windows.get_windows_console_features: on non-Windows systems (or when
// the console API fails) both features are false; otherwise VT support is
// detected from the console output mode and truecolor requires a modern
// Windows 10 build (>= 15063) when VT is available.
func GetWindowsConsoleFeatures() WindowsConsoleFeatures {
	if runtime.GOOS != "windows" {
		return WindowsConsoleFeatures{}
	}
	handle := GetStdHandle()
	consoleMode, err := GetConsoleMode(handle)
	success := err == nil
	vt := success && consoleMode&ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0
	truecolor := false
	if vt {
		major, build := WindowsVersionInfo()
		truecolor = major > 10 || (major == 10 && build >= 15063)
	}
	return WindowsConsoleFeatures{VT: vt, Truecolor: truecolor}
}

// IsLegacyWindows reports whether the process is running on Windows without
// virtual terminal processing support, the condition under which rich uses
// its legacy Windows renderer. It mirrors the WINDOWS / _detect_legacy_windows
// logic of rich.console.
func IsLegacyWindows() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	return !GetWindowsConsoleFeatures().VT
}
