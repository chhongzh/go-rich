package color

// Console color system sentinels.
//
// ColorSystem values 1..4 are defined in color.go and match rich.color.
// The two sentinels below extend that enum for Go callers:.
const (
	// ColorSystemNone disables colors (Python's color_system=None).
	ColorSystemNone ColorSystem = 0
	// ColorSystemAuto asks the console to detect the color system from the
	// terminal and the environment (Python's color_system="auto").
	ColorSystemAuto ColorSystem = -1
)
