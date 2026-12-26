package color

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ColorSystem is one of the color systems supported by terminals.
//
// It mirrors rich.color.ColorSystem (a Python IntEnum).
type ColorSystem int //nolint:revive // exported name is part of the established public API

const (
	// ColorSystemStandard is the standard 16 color ANSI system.
	ColorSystemStandard ColorSystem = 1
	// ColorSystemEightBit is the 256 color (8-bit) ANSI system.
	ColorSystemEightBit ColorSystem = 2
	// ColorSystemTruecolor is the 24-bit RGB color system.
	ColorSystemTruecolor ColorSystem = 3
	// ColorSystemWindows is the legacy Windows console color system.
	ColorSystemWindows ColorSystem = 4

	// ColorSystemTrueColor is an alias for ColorSystemTruecolor.
	ColorSystemTrueColor = ColorSystemTruecolor
)

// Name returns the Python enum member name, e.g. "EIGHT_BIT".
func (s ColorSystem) Name() string {
	switch s {
	case ColorSystemStandard:
		return "STANDARD"
	case ColorSystemEightBit:
		return "EIGHT_BIT"
	case ColorSystemTruecolor:
		return "TRUECOLOR"
	case ColorSystemWindows:
		return "WINDOWS"
	case ColorSystemNone, ColorSystemAuto:
		return ""
	}
	return ""
}

// Repr returns the Python repr of the enum, e.g. "ColorSystem.EIGHT_BIT".
func (s ColorSystem) Repr() string {
	if name := s.Name(); name != "" {
		return "ColorSystem." + name
	}
	return fmt.Sprintf("ColorSystem(%d)", int(s))
}

// String returns the Python str() of the enum, e.g. "ColorSystem.EIGHT_BIT".
// Python overrides __str__ to return repr for ColorSystem.
func (s ColorSystem) String() string {
	return s.Repr()
}

// ColorType is the type of color stored in a Color.
//
// It mirrors rich.color.ColorType (a Python IntEnum).
type ColorType int //nolint:revive // exported name is part of the established public API

const (
	// ColorTypeDefault is the terminal's default color.
	ColorTypeDefault ColorType = 0
	// ColorTypeStandard is a standard ANSI color (0-15).
	ColorTypeStandard ColorType = 1
	// ColorTypeEightBit is an 8-bit ANSI color (0-255).
	ColorTypeEightBit ColorType = 2
	// ColorTypeTruecolor is a 24-bit RGB color.
	ColorTypeTruecolor ColorType = 3
	// ColorTypeWindows is a legacy Windows console color.
	ColorTypeWindows ColorType = 4

	// ColorTypeTrueColor is an alias for ColorTypeTruecolor.
	ColorTypeTrueColor = ColorTypeTruecolor
)

// Name returns the Python enum member name, e.g. "TRUECOLOR".
func (t ColorType) Name() string {
	switch t {
	case ColorTypeDefault:
		return "DEFAULT"
	case ColorTypeStandard:
		return "STANDARD"
	case ColorTypeEightBit:
		return "EIGHT_BIT"
	case ColorTypeTruecolor:
		return "TRUECOLOR"
	case ColorTypeWindows:
		return "WINDOWS"
	}
	return ""
}

// Repr returns the Python repr of the enum, e.g. "ColorType.TRUECOLOR".
func (t ColorType) Repr() string {
	if name := t.Name(); name != "" {
		return "ColorType." + name
	}
	return fmt.Sprintf("ColorType(%d)", int(t))
}

// String returns the Python str() of the enum. Python's IntEnum str is the
// integer value (e.g. "3" for TRUECOLOR).
func (t ColorType) String() string {
	return strconv.Itoa(int(t))
}

// ANSIColorNames maps lower case ANSI color names to their color numbers.
//
// It mirrors rich.color.ANSI_COLOR_NAMES.
var ANSIColorNames = map[string]int{
	"black":               0,
	"red":                 1,
	"green":               2,
	"yellow":              3,
	"blue":                4,
	"magenta":             5,
	"cyan":                6,
	"white":               7,
	"bright_black":        8,
	"bright_red":          9,
	"bright_green":        10,
	"bright_yellow":       11,
	"bright_blue":         12,
	"bright_magenta":      13,
	"bright_cyan":         14,
	"bright_white":        15,
	"grey0":               16,
	"gray0":               16,
	"navy_blue":           17,
	"dark_blue":           18,
	"blue3":               20,
	"blue1":               21,
	"dark_green":          22,
	"deep_sky_blue4":      25,
	"dodger_blue3":        26,
	"dodger_blue2":        27,
	"green4":              28,
	"spring_green4":       29,
	"turquoise4":          30,
	"deep_sky_blue3":      32,
	"dodger_blue1":        33,
	"green3":              40,
	"spring_green3":       41,
	"dark_cyan":           36,
	"light_sea_green":     37,
	"deep_sky_blue2":      38,
	"deep_sky_blue1":      39,
	"spring_green2":       47,
	"cyan3":               43,
	"dark_turquoise":      44,
	"turquoise2":          45,
	"green1":              46,
	"spring_green1":       48,
	"medium_spring_green": 49,
	"cyan2":               50,
	"cyan1":               51,
	"dark_red":            88,
	"deep_pink4":          125,
	"purple4":             55,
	"purple3":             56,
	"blue_violet":         57,
	"orange4":             94,
	"grey37":              59,
	"gray37":              59,
	"medium_purple4":      60,
	"slate_blue3":         62,
	"royal_blue1":         63,
	"chartreuse4":         64,
	"dark_sea_green4":     71,
	"pale_turquoise4":     66,
	"steel_blue":          67,
	"steel_blue3":         68,
	"cornflower_blue":     69,
	"chartreuse3":         76,
	"cadet_blue":          73,
	"sky_blue3":           74,
	"steel_blue1":         81,
	"pale_green3":         114,
	"sea_green3":          78,
	"aquamarine3":         79,
	"medium_turquoise":    80,
	"chartreuse2":         112,
	"sea_green2":          83,
	"sea_green1":          85,
	"aquamarine1":         122,
	"dark_slate_gray2":    87,
	"dark_magenta":        91,
	"dark_violet":         128,
	"purple":              129,
	"light_pink4":         95,
	"plum4":               96,
	"medium_purple3":      98,
	"slate_blue1":         99,
	"yellow4":             106,
	"wheat4":              101,
	"grey53":              102,
	"gray53":              102,
	"light_slate_grey":    103,
	"light_slate_gray":    103,
	"medium_purple":       104,
	"light_slate_blue":    105,
	"dark_olive_green3":   149,
	"dark_sea_green":      108,
	"light_sky_blue3":     110,
	"sky_blue2":           111,
	"dark_sea_green3":     150,
	"dark_slate_gray3":    116,
	"sky_blue1":           117,
	"chartreuse1":         118,
	"light_green":         120,
	"pale_green1":         156,
	"dark_slate_gray1":    123,
	"red3":                160,
	"medium_violet_red":   126,
	"magenta3":            164,
	"dark_orange3":        166,
	"indian_red":          167,
	"hot_pink3":           168,
	"medium_orchid3":      133,
	"medium_orchid":       134,
	"medium_purple2":      140,
	"dark_goldenrod":      136,
	"light_salmon3":       173,
	"rosy_brown":          138,
	"grey63":              139,
	"gray63":              139,
	"medium_purple1":      141,
	"gold3":               178,
	"dark_khaki":          143,
	"navajo_white3":       144,
	"grey69":              145,
	"gray69":              145,
	"light_steel_blue3":   146,
	"light_steel_blue":    147,
	"yellow3":             184,
	"dark_sea_green2":     157,
	"light_cyan3":         152,
	"light_sky_blue1":     153,
	"green_yellow":        154,
	"dark_olive_green2":   155,
	"dark_sea_green1":     193,
	"pale_turquoise1":     159,
	"deep_pink3":          162,
	"magenta2":            200,
	"hot_pink2":           169,
	"orchid":              170,
	"medium_orchid1":      207,
	"orange3":             172,
	"light_pink3":         174,
	"pink3":               175,
	"plum3":               176,
	"violet":              177,
	"light_goldenrod3":    179,
	"tan":                 180,
	"misty_rose3":         181,
	"thistle3":            182,
	"plum2":               183,
	"khaki3":              185,
	"light_goldenrod2":    222,
	"light_yellow3":       187,
	"grey84":              188,
	"gray84":              188,
	"light_steel_blue1":   189,
	"yellow2":             190,
	"dark_olive_green1":   192,
	"honeydew2":           194,
	"light_cyan1":         195,
	"red1":                196,
	"deep_pink2":          197,
	"deep_pink1":          199,
	"magenta1":            201,
	"orange_red1":         202,
	"indian_red1":         204,
	"hot_pink":            206,
	"dark_orange":         208,
	"salmon1":             209,
	"light_coral":         210,
	"pale_violet_red1":    211,
	"orchid2":             212,
	"orchid1":             213,
	"orange1":             214,
	"sandy_brown":         215,
	"light_salmon1":       216,
	"light_pink1":         217,
	"pink1":               218,
	"plum1":               219,
	"gold1":               220,
	"navajo_white1":       223,
	"misty_rose1":         224,
	"thistle1":            225,
	"yellow1":             226,
	"light_goldenrod1":    227,
	"khaki1":              228,
	"wheat1":              229,
	"cornsilk1":           230,
	"grey100":             231,
	"gray100":             231,
	"grey3":               232,
	"gray3":               232,
	"grey7":               233,
	"gray7":               233,
	"grey11":              234,
	"gray11":              234,
	"grey15":              235,
	"gray15":              235,
	"grey19":              236,
	"gray19":              236,
	"grey23":              237,
	"gray23":              237,
	"grey27":              238,
	"gray27":              238,
	"grey30":              239,
	"gray30":              239,
	"grey35":              240,
	"gray35":              240,
	"grey39":              241,
	"gray39":              241,
	"grey42":              242,
	"gray42":              242,
	"grey46":              243,
	"gray46":              243,
	"grey50":              244,
	"gray50":              244,
	"grey54":              245,
	"gray54":              245,
	"grey58":              246,
	"gray58":              246,
	"grey62":              247,
	"gray62":              247,
	"grey66":              248,
	"gray66":              248,
	"grey70":              249,
	"gray70":              249,
	"grey74":              250,
	"gray74":              250,
	"grey78":              251,
	"gray78":              251,
	"grey82":              252,
	"gray82":              252,
	"grey85":              253,
	"gray85":              253,
	"grey89":              254,
	"gray89":              254,
	"grey93":              255,
	"gray93":              255,
}

// AnsiColorNames is an alias for ANSIColorNames.
var AnsiColorNames = ANSIColorNames

// ColorParseError is returned when a color definition could not be parsed.
type ColorParseError struct { //nolint:revive // exported name is part of the established public API
	Message string
}

// Error implements the error interface.
func (e *ColorParseError) Error() string {
	return e.Message
}

// reColorPattern is the Go equivalent of rich.color.RE_COLOR:
//
//	^#([0-9a-f]{6})$|color\(([0-9]{1,3})\)$|rgb\(([\d\s,]+)\)$
var reColorPattern = regexp.MustCompile(`^(?:#([0-9a-f]{6})|color\(([0-9]{1,3})\)|rgb\(([\d\s\v,]+)\))$`)

// Color is a terminal color definition.
//
// It mirrors rich.color.Color (a NamedTuple). Number == -1 means Python None;
// HasTriplet reports whether Triplet holds a value (Python triplet is not None).
type Color struct {
	// Name is the name of the color (typically the input to ParseColor).
	Name string
	// Type is the type of the color.
	Type ColorType
	// Number is the color number if this is a standard or 8-bit color, or -1.
	Number int
	// Triplet is a triplet of color components if this is an RGB color.
	Triplet ColorTriplet
	// HasTriplet is true if Triplet holds a color triplet.
	HasTriplet bool
}

// System returns the native color system for this color.
func (c Color) System() ColorSystem {
	if c.Type == ColorTypeDefault {
		return ColorSystemStandard
	}
	return ColorSystem(c.Type)
}

// IsSystemDefined reports whether the color is ultimately defined by the system.
func (c Color) IsSystemDefined() bool {
	system := c.System()
	return system != ColorSystemEightBit && system != ColorSystemTruecolor
}

// IsDefault reports whether this is the default color.
func (c Color) IsDefault() bool {
	return c.Type == ColorTypeDefault
}

// GetTruecolor returns an equivalent color triplet for this color.
//
// theme is an optional terminal theme; nil uses DefaultTerminalTheme.
// foreground selects the foreground (true, the default) or background (false)
// color when this color is the default color.
//
// It matches rich.color.Color.get_truecolor(theme=None, foreground=True).
func (c Color) GetTruecolor(theme *TerminalTheme, foreground ...bool) ColorTriplet {
	if theme == nil {
		theme = DefaultTerminalTheme
	}
	fg := true
	if len(foreground) > 0 {
		fg = foreground[0]
	}
	switch c.Type {
	case ColorTypeTruecolor:
		return c.Triplet
	case ColorTypeEightBit:
		return EightBitPalette[c.Number]
	case ColorTypeStandard:
		return theme.AnsiColors[c.Number]
	case ColorTypeWindows:
		return WindowsPalette[c.Number]
	default: // ColorTypeDefault
		if fg {
			return theme.ForegroundColor
		}
		return theme.BackgroundColor
	}
}

// GetTrueColor is an alias for GetTruecolor.
func (c Color) GetTrueColor(theme *TerminalTheme, foreground ...bool) ColorTriplet {
	return c.GetTruecolor(theme, foreground...)
}

// GetAnsiCodes returns the ANSI escape codes for this color.
//
// foreground selects foreground (true, the default) or background (false)
// codes. It matches rich.color.Color.get_ansi_codes(foreground=True).
func (c Color) GetAnsiCodes(foreground ...bool) []string {
	fg := true
	if len(foreground) > 0 {
		fg = foreground[0]
	}
	switch c.Type {
	case ColorTypeDefault:
		if fg {
			return []string{"39"}
		}
		return []string{"49"}

	case ColorTypeWindows, ColorTypeStandard:
		fore, back := 30, 40
		if c.Number >= 8 {
			fore, back = 82, 92
		}
		if fg {
			return []string{strconv.Itoa(fore + c.Number)}
		}
		return []string{strconv.Itoa(back + c.Number)}

	case ColorTypeEightBit:
		if fg {
			return []string{"38", "5", strconv.Itoa(c.Number)}
		}
		return []string{"48", "5", strconv.Itoa(c.Number)}

	default: // ColorTypeTruecolor
		base := "38"
		if !fg {
			base = "48"
		}
		return []string{
			base,
			"2",
			strconv.Itoa(int(c.Triplet.Red)),
			strconv.Itoa(int(c.Triplet.Green)),
			strconv.Itoa(int(c.Triplet.Blue)),
		}
	}
}

// GetANSICodes is an alias for GetAnsiCodes.
func (c Color) GetANSICodes(foreground ...bool) []string {
	return c.GetAnsiCodes(foreground...)
}

// Downgrade downgrades a color to a color system with fewer colors.
func (c Color) Downgrade(system ColorSystem) Color {
	if c.Type == ColorTypeDefault || int(c.Type) == int(system) {
		return c
	}
	selfSystem := c.System()

	// Convert to 8-bit color from truecolor color.
	if system == ColorSystemEightBit && selfSystem == ColorSystemTruecolor {
		normalizedRed, normalizedGreen, normalizedBlue := c.Triplet.Normalized()
		_, l, s := colorRGBToHLS(normalizedRed, normalizedGreen, normalizedBlue)
		// If saturation is under 15% assume it is grayscale.
		if s < 0.15 {
			gray := int(math.RoundToEven(l * 25.0))
			var colorNumber int
			switch gray {
			case 0:
				colorNumber = 16
			case 25:
				colorNumber = 231
			default:
				colorNumber = 231 + gray
			}
			return Color{Name: c.Name, Type: ColorTypeEightBit, Number: colorNumber}
		}

		colorNumber := 16 +
			36*int(math.RoundToEven(colorSixLevel(float64(c.Triplet.Red)))) +
			6*int(math.RoundToEven(colorSixLevel(float64(c.Triplet.Green)))) +
			int(math.RoundToEven(colorSixLevel(float64(c.Triplet.Blue))))
		return Color{Name: c.Name, Type: ColorTypeEightBit, Number: colorNumber}
	}

	// Convert to standard from truecolor or 8-bit.
	if system == ColorSystemStandard {
		var triplet ColorTriplet
		if selfSystem == ColorSystemTruecolor {
			triplet = c.Triplet
		} else { // selfSystem == ColorSystemEightBit
			triplet = EightBitPalette[c.Number]
		}
		colorNumber := StandardPalette.Match(triplet)
		return Color{Name: c.Name, Type: ColorTypeStandard, Number: colorNumber}
	}

	if system == ColorSystemWindows {
		var triplet ColorTriplet
		if selfSystem == ColorSystemTruecolor {
			triplet = c.Triplet
		} else { // selfSystem == ColorSystemEightBit
			if c.Number < 16 {
				return Color{Name: c.Name, Type: ColorTypeWindows, Number: c.Number}
			}
			triplet = EightBitPalette[c.Number]
		}
		colorNumber := WindowsPalette.Match(triplet)
		return Color{Name: c.Name, Type: ColorTypeWindows, Number: colorNumber}
	}

	return c
}

// String returns the Python repr of the Color, e.g.
// "Color('red', ColorType.STANDARD, number=1)".
func (c Color) String() string {
	var b strings.Builder
	b.WriteString("Color(")
	b.WriteString(ColorPyRepr(c.Name))
	b.WriteString(", ")
	b.WriteString(c.Type.Repr())
	if c.Number != -1 && (c.Type != ColorTypeDefault || c.Number != 0) {
		fmt.Fprintf(&b, ", number=%d", c.Number)
	}
	if c.HasTriplet {
		fmt.Fprintf(&b, ", triplet=ColorTriplet(red=%d, green=%d, blue=%d)",
			c.Triplet.Red, c.Triplet.Green, c.Triplet.Blue)
	}
	b.WriteString(")")
	return b.String()
}

// colorByteFromInt converts a value to an 8-bit color component, clamping
// values outside the 0 to 255 range.
func colorByteFromInt(value int) uint8 {
	switch {
	case value < 0:
		return 0
	case value > 255:
		return 255
	default:
		return uint8(value) //nolint:gosec // value is explicitly clamped to 0..255 above
	}
}

// colorSixLevel maps a 0 to 255 color component to its 6-level cube position
// in the 8-bit palette downgrade.
func colorSixLevel(component float64) float64 {
	if component >= 95 {
		return 1 + (component-95)/40
	}
	return component / 95
}

// ColorFromAnsi creates a Color from its 8-bit ANSI number.
//
// number should be between 0 and 255 inclusive.
func ColorFromAnsi(number int) Color { //nolint:revive // exported name is part of the established public API
	colorType := ColorTypeEightBit
	if number < 16 {
		colorType = ColorTypeStandard
	}
	return Color{
		Name:   fmt.Sprintf("color(%d)", number),
		Type:   colorType,
		Number: number,
	}
}

// ColorFromANSI is an alias for ColorFromAnsi.
func ColorFromANSI(number int) Color { //nolint:revive // exported name is part of the established public API
	return ColorFromAnsi(number)
}

// ColorFromTriplet creates a truecolor RGB color from a triplet of values.
func ColorFromTriplet(triplet ColorTriplet) Color { //nolint:revive // exported name is part of the established public API
	return Color{
		Name:       triplet.Hex(),
		Type:       ColorTypeTruecolor,
		Number:     -1,
		Triplet:    triplet,
		HasTriplet: true,
	}
}

// ColorFromRGB creates a truecolor from three color components in the range
// 0 to 255. Float components are truncated toward zero, as Python int() does.
func ColorFromRGB(red, green, blue float64) Color { //nolint:revive // exported name is part of the established public API
	return ColorFromTriplet(ColorTriplet{
		Red:   colorByteFromInt(int(red)),
		Green: colorByteFromInt(int(green)),
		Blue:  colorByteFromInt(int(blue)),
	})
}

// ColorFromRgb is an alias for ColorFromRGB.
func ColorFromRgb(red, green, blue float64) Color { //nolint:revive // exported name is part of the established public API
	return ColorFromRGB(red, green, blue)
}

// DefaultColor returns a Color instance representing the default color.
func DefaultColor() Color {
	return Color{Name: "default", Type: ColorTypeDefault, Number: -1}
}

// ParseColor parses a color definition.
//
// It accepts: "default", ANSI color names, "#rrggbb", "color(n)" and
// "rgb(r,g,b)". It returns a *ColorParseError when the color is invalid.
func ParseColor(color string) (Color, error) {
	originalColor := color
	color = strings.ToLower(strings.TrimSpace(color))

	if color == "default" {
		return Color{Name: color, Type: ColorTypeDefault, Number: -1}, nil
	}

	if colorNumber, ok := ANSIColorNames[color]; ok {
		colorType := ColorTypeEightBit
		if colorNumber < 16 {
			colorType = ColorTypeStandard
		}
		return Color{Name: color, Type: colorType, Number: colorNumber}, nil
	}

	colorMatch := reColorPattern.FindStringSubmatch(color)
	if colorMatch == nil {
		return Color{}, &ColorParseError{
			Message: fmt.Sprintf("%s is not a valid color", ColorPyRepr(originalColor)),
		}
	}

	color24, color8, colorRGB := colorMatch[1], colorMatch[2], colorMatch[3]
	if color24 != "" {
		triplet := ColorTriplet{
			Red:   colorParseHexByte(color24[0:2]),
			Green: colorParseHexByte(color24[2:4]),
			Blue:  colorParseHexByte(color24[4:6]),
		}
		return Color{
			Name:       color,
			Type:       ColorTypeTruecolor,
			Number:     -1,
			Triplet:    triplet,
			HasTriplet: true,
		}, nil
	}

	if color8 != "" {
		number, _ := strconv.Atoi(color8)
		if number > 255 {
			return Color{}, &ColorParseError{
				Message: fmt.Sprintf("color number must be <= 255 in %s", ColorPyRepr(color)),
			}
		}
		colorType := ColorTypeEightBit
		if number < 16 {
			colorType = ColorTypeStandard
		}
		return Color{Name: color, Type: colorType, Number: number}, nil
	}

	// colorRGB is set: parse "r,g,b".
	components := strings.Split(colorRGB, ",")
	if len(components) != 3 {
		return Color{}, &ColorParseError{
			Message: fmt.Sprintf("expected three components in %s", ColorPyRepr(originalColor)),
		}
	}
	var values [3]int
	var overflow [3]bool
	for index, component := range components {
		value, isOverflow, ok := ColorParseDecimalInt(component)
		if !ok {
			// Python's int() raises ValueError here.
			return Color{}, &ColorParseError{
				Message: fmt.Sprintf("invalid literal for int() with base 10: %s", ColorPyRepr(component)),
			}
		}
		values[index] = value
		overflow[index] = isOverflow
	}
	for index := range values {
		if overflow[index] || values[index] > 255 {
			return Color{}, &ColorParseError{
				Message: fmt.Sprintf("color components must be <= 255 in %s", ColorPyRepr(originalColor)),
			}
		}
	}
	triplet := ColorTriplet{Red: colorByteFromInt(values[0]), Green: colorByteFromInt(values[1]), Blue: colorByteFromInt(values[2])}
	return Color{
		Name:       color,
		Type:       ColorTypeTruecolor,
		Number:     -1,
		Triplet:    triplet,
		HasTriplet: true,
	}, nil
}

// ParseRGBHex parses six hex characters into an RGB triplet.
//
// It matches rich.color.parse_rgb_hex; unlike Python's assertion, invalid input
// is reported through the returned error.
func ParseRGBHex(hexColor string) (ColorTriplet, error) {
	if len(hexColor) != 6 {
		return ColorTriplet{}, fmt.Errorf("must be 6 characters")
	}
	var bytes [3]uint8
	for index := 0; index < 3; index++ {
		pair := hexColor[index*2 : index*2+2]
		for i := 0; i < len(pair); i++ {
			if !isColorHexDigit(pair[i]) {
				return ColorTriplet{}, fmt.Errorf("invalid literal for int() with base 16: %s", ColorPyRepr(pair))
			}
		}
		bytes[index] = colorParseHexByte(pair)
	}
	return ColorTriplet{Red: bytes[0], Green: bytes[1], Blue: bytes[2]}, nil
}

// ParseRgbHex is an alias for ParseRGBHex.
func ParseRgbHex(hexColor string) (ColorTriplet, error) {
	return ParseRGBHex(hexColor)
}

// BlendRGB blends one RGB color into another.
//
// crossFade defaults to 0.5 when omitted. It matches rich.color.blend_rgb.
func BlendRGB(color1, color2 ColorTriplet, crossFade ...float64) ColorTriplet {
	fade := 0.5
	if len(crossFade) > 0 {
		fade = crossFade[0]
	}
	r1, g1, b1 := float64(color1.Red), float64(color1.Green), float64(color1.Blue)
	r2, g2, b2 := float64(color2.Red), float64(color2.Green), float64(color2.Blue)
	return ColorTriplet{
		Red:   colorByteFromInt(int(r1 + (r2-r1)*fade)),
		Green: colorByteFromInt(int(g1 + (g2-g1)*fade)),
		Blue:  colorByteFromInt(int(b1 + (b2-b1)*fade)),
	}
}

// BlendRgb is an alias for BlendRGB.
func BlendRgb(color1, color2 ColorTriplet, crossFade ...float64) ColorTriplet {
	return BlendRGB(color1, color2, crossFade...)
}

// colorRGBToHLS converts RGB components (in the 0 to 1 range) to hue, lightness and
// saturation. It mirrors Python's colorsys.rgb_to_hls.
func colorRGBToHLS(r, g, b float64) (h, l, s float64) {
	maxc := math.Max(r, math.Max(g, b))
	minc := math.Min(r, math.Min(g, b))
	sumc := maxc + minc
	rangec := maxc - minc
	l = sumc / 2.0
	if minc == maxc {
		return 0.0, l, 0.0
	}
	if l <= 0.5 {
		s = rangec / sumc
	} else {
		s = rangec / (2.0 - maxc - minc)
	}
	rc := (maxc - r) / rangec
	gc := (maxc - g) / rangec
	bc := (maxc - b) / rangec
	switch {
	case r == maxc:
		h = bc - gc
	case g == maxc:
		h = 2.0 + rc - bc
	default:
		h = 4.0 + gc - rc
	}
	h = math.Mod(h/6.0, 1.0)
	if h < 0 {
		h += 1.0
	}
	return h, l, s
}

// colorParseDecimalInt parses a base-10 integer the way Python's int(s) does for
// strings admitted by the rgb() color pattern: decimal digits with optional
// surrounding whitespace and single underscores between digits. It reports
// overflow (rather than failing) for values that do not fit in an int.
func ColorParseDecimalInt(s string) (value int, overflow bool, ok bool) { //nolint:revive // exported name is part of the established public API
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false, false
	}
	previousUnderscore := true // a leading underscore is not allowed
	for index, r := range s {
		switch {
		case r >= '0' && r <= '9':
			if !overflow {
				if value > (1<<30)/10 {
					overflow = true
				} else {
					value = value*10 + int(r-'0')
				}
			}
			previousUnderscore = false
		case r == '_':
			if previousUnderscore || index == len(s)-1 {
				return 0, false, false
			}
			previousUnderscore = true
		default:
			return 0, false, false
		}
	}
	return value, overflow, true
}

// colorParseHexByte parses two hex characters into a byte.
func colorParseHexByte(s string) uint8 {
	return colorHexNibble(s[0])<<4 | colorHexNibble(s[1])
}

// colorHexNibble returns the value of an ASCII hex digit (input must be valid).
func colorHexNibble(b byte) uint8 {
	switch {
	case b >= '0' && b <= '9':
		return b - '0'
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10
	default:
		return b - 'A' + 10
	}
}

// isColorHexDigit reports whether b is an ASCII hex digit.
func isColorHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// colorPyRepr formats a string the way Python's repr() does. It is used to
// build error messages that match Python rich exactly.
func ColorPyRepr(s string) string { //nolint:revive // exported name is part of the established public API
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(byte(quote))
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			switch {
			case r == quote:
				b.WriteByte('\\')
				b.WriteRune(r)
			case r < 0x20 || r == 0x7f:
				fmt.Fprintf(&b, `\x%02x`, r)
			case r >= 0x80 && !unicode.IsPrint(r):
				switch {
				case r <= 0xff:
					fmt.Fprintf(&b, `\x%02x`, r)
				case r <= 0xffff:
					fmt.Fprintf(&b, `\u%04x`, r)
				default:
					fmt.Fprintf(&b, `\U%08x`, r)
				}
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte(byte(quote))
	return b.String()
}
