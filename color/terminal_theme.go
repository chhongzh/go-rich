package color

// TerminalTheme is a color theme used when exporting console content.
//
// It is the Go equivalent of rich.terminal_theme.TerminalTheme.
type TerminalTheme struct {
	// BackgroundColor is the background color.
	BackgroundColor ColorTriplet
	// ForegroundColor is the foreground (text) color.
	ForegroundColor ColorTriplet
	// AnsiColors is the palette of 16 ANSI colors (normal followed by bright).
	AnsiColors Palette
}

// NewTerminalTheme creates a TerminalTheme.
//
// background and foreground are single colors. normal is a list of 8 normal
// intensity colors. bright is an optional list of 8 bright colors; when
// omitted or empty it repeats normal, matching Python's `bright or normal`.
func NewTerminalTheme(background, foreground ColorTriplet, normal []ColorTriplet, bright ...[]ColorTriplet) *TerminalTheme {
	brightColors := normal
	if len(bright) > 0 && len(bright[0]) > 0 {
		brightColors = bright[0]
	}
	ansiColors := make(Palette, 0, len(normal)+len(brightColors))
	ansiColors = append(ansiColors, normal...)
	ansiColors = append(ansiColors, brightColors...)
	return &TerminalTheme{
		BackgroundColor: background,
		ForegroundColor: foreground,
		AnsiColors:      ansiColors,
	}
}

// DefaultTerminalTheme is the default terminal theme used by rich.
var DefaultTerminalTheme = NewTerminalTheme(
	ColorTriplet{255, 255, 255}, // background
	ColorTriplet{0, 0, 0},       // foreground
	[]ColorTriplet{
		{0, 0, 0},
		{128, 0, 0},
		{0, 128, 0},
		{128, 128, 0},
		{0, 0, 128},
		{128, 0, 128},
		{0, 128, 128},
		{192, 192, 192},
	},
	[]ColorTriplet{
		{128, 128, 128},
		{255, 0, 0},
		{0, 255, 0},
		{255, 255, 0},
		{0, 0, 255},
		{255, 0, 255},
		{0, 255, 255},
		{255, 255, 255},
	},
)

// Monokai is the Monokai terminal theme.
var Monokai = NewTerminalTheme(
	ColorTriplet{12, 12, 12},    // background
	ColorTriplet{217, 217, 217}, // foreground
	[]ColorTriplet{
		{26, 26, 26},
		{244, 0, 95},
		{152, 224, 36},
		{253, 151, 31},
		{157, 101, 255},
		{244, 0, 95},
		{88, 209, 235},
		{196, 197, 181},
		{98, 94, 76},
	},
	[]ColorTriplet{
		{244, 0, 95},
		{152, 224, 36},
		{224, 213, 97},
		{157, 101, 255},
		{244, 0, 95},
		{88, 209, 235},
		{246, 246, 239},
	},
)

// DimmedMonokai is the dimmed Monokai terminal theme.
var DimmedMonokai = NewTerminalTheme(
	ColorTriplet{25, 25, 25},    // background
	ColorTriplet{185, 188, 186}, // foreground
	[]ColorTriplet{
		{58, 61, 67},
		{190, 63, 72},
		{135, 154, 59},
		{197, 166, 53},
		{79, 118, 161},
		{133, 92, 141},
		{87, 143, 164},
		{185, 188, 186},
		{136, 137, 135},
	},
	[]ColorTriplet{
		{251, 0, 31},
		{15, 114, 47},
		{196, 112, 51},
		{24, 109, 227},
		{251, 0, 103},
		{46, 112, 109},
		{253, 255, 185},
	},
)

// NightOwlish is the Night Owlish terminal theme.
var NightOwlish = NewTerminalTheme(
	ColorTriplet{255, 255, 255}, // background
	ColorTriplet{64, 63, 83},    // foreground
	[]ColorTriplet{
		{1, 22, 39},
		{211, 66, 62},
		{42, 162, 152},
		{218, 170, 1},
		{72, 118, 214},
		{64, 63, 83},
		{8, 145, 106},
		{122, 129, 129},
		{122, 129, 129},
	},
	[]ColorTriplet{
		{247, 110, 110},
		{73, 208, 197},
		{218, 194, 107},
		{92, 167, 228},
		{105, 112, 152},
		{0, 201, 144},
		{152, 159, 177},
	},
)

// SVGExportTheme is the terminal theme used when exporting SVG.
var SVGExportTheme = NewTerminalTheme(
	ColorTriplet{41, 41, 41},    // background
	ColorTriplet{197, 200, 198}, // foreground
	[]ColorTriplet{
		{75, 78, 85},
		{204, 85, 90},
		{152, 168, 75},
		{208, 179, 68},
		{96, 138, 177},
		{152, 114, 159},
		{104, 160, 179},
		{197, 200, 198},
		{154, 155, 153},
	},
	[]ColorTriplet{
		{255, 38, 39},
		{0, 130, 61},
		{208, 132, 66},
		{25, 132, 233},
		{255, 44, 122},
		{57, 130, 128},
		{253, 253, 197},
	},
)

// SvgExportTheme is an alias for SVGExportTheme.
var SvgExportTheme = SVGExportTheme
