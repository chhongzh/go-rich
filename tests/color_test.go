package richtest

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	colorpkg "github.com/chhongzh/go-rich/color"
)

// colorOracleLines returns the non-empty lines of an oracle data block.
func colorOracleLines(data string) []string {
	data = strings.TrimSpace(data)
	if data == "" {
		return nil
	}
	lines := strings.Split(data, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}

// mustColorOracleTriplet parses "r,g,b" into a ColorTriplet.
func mustColorOracleTriplet(t *testing.T, value string) colorpkg.ColorTriplet {
	t.Helper()
	parts := strings.Split(value, ",")
	if len(parts) != 3 {
		t.Fatalf("invalid triplet in oracle: %q", value)
	}
	var components [3]uint8
	for index, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 || number > 255 {
			t.Fatalf("invalid triplet component in oracle: %q", value)
		}
		components[index] = uint8(number)
	}
	return colorpkg.ColorTriplet{Red: components[0], Green: components[1], Blue: components[2]}
}

func joinColorCodes(codes []string) string {
	return strings.Join(codes, ";")
}

func TestColorTripletBasics(t *testing.T) {
	tests := []struct {
		triplet colorpkg.ColorTriplet
		hex     string
		rgb     string
		str     string
	}{
		{colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}, "#ffffff", "rgb(255,255,255)", "ColorTriplet(red=255, green=255, blue=255)"},
		{colorpkg.ColorTriplet{Red: 0, Green: 255, Blue: 0}, "#00ff00", "rgb(0,255,0)", "ColorTriplet(red=0, green=255, blue=0)"},
		{colorpkg.ColorTriplet{Red: 0x10, Green: 0x20, Blue: 0x30}, "#102030", "rgb(16,32,48)", "ColorTriplet(red=16, green=32, blue=48)"},
		{colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}, "#010203", "rgb(1,2,3)", "ColorTriplet(red=1, green=2, blue=3)"},
		{colorpkg.ColorTriplet{}, "#000000", "rgb(0,0,0)", "ColorTriplet(red=0, green=0, blue=0)"},
	}
	for _, tt := range tests {
		if got := tt.triplet.Hex(); got != tt.hex {
			t.Errorf("Hex(%v) = %q, want %q", tt.triplet, got, tt.hex)
		}
		if got := tt.triplet.RGB(); got != tt.rgb {
			t.Errorf("RGB(%v) = %q, want %q", tt.triplet, got, tt.rgb)
		}
		if got := tt.triplet.String(); got != tt.str {
			t.Errorf("String(%v) = %q, want %q", tt.triplet, got, tt.str)
		}
	}
}

func TestColorTripletNormalized(t *testing.T) {
	r, g, b := (colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}).Normalized()
	if r != 1.0 || g != 1.0 || b != 1.0 {
		t.Errorf("Normalized(255,255,255) = (%v,%v,%v), want (1,1,1)", r, g, b)
	}
	r, g, b = (colorpkg.ColorTriplet{Red: 0, Green: 255, Blue: 0}).Normalized()
	if r != 0.0 || g != 1.0 || b != 0.0 {
		t.Errorf("Normalized(0,255,0) = (%v,%v,%v), want (0,1,0)", r, g, b)
	}
	r, g, b = (colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}).Normalized()
	if math.Abs(r-1.0/255.0) > 1e-15 || math.Abs(g-2.0/255.0) > 1e-15 || math.Abs(b-3.0/255.0) > 1e-15 {
		t.Errorf("Normalized(1,2,3) = (%v,%v,%v)", r, g, b)
	}
	r2, g2, b2 := (colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}).Normalize()
	if r2 != r || g2 != g || b2 != b {
		t.Errorf("Normalize alias does not match Normalized")
	}
}

func TestColorTripletBlend(t *testing.T) {
	color1 := colorpkg.ColorTriplet{Red: 10, Green: 20, Blue: 30}
	color2 := colorpkg.ColorTriplet{Red: 30, Green: 40, Blue: 50}
	tests := []struct {
		crossFade []float64
		want      colorpkg.ColorTriplet
	}{
		{nil, colorpkg.ColorTriplet{Red: 20, Green: 30, Blue: 40}},
		{[]float64{0.5}, colorpkg.ColorTriplet{Red: 20, Green: 30, Blue: 40}},
		{[]float64{0.25}, colorpkg.ColorTriplet{Red: 15, Green: 25, Blue: 35}},
		{[]float64{0.33}, colorpkg.ColorTriplet{Red: 16, Green: 26, Blue: 36}},
		{[]float64{0}, colorpkg.ColorTriplet{Red: 10, Green: 20, Blue: 30}},
		{[]float64{1}, colorpkg.ColorTriplet{Red: 30, Green: 40, Blue: 50}},
	}
	for _, tt := range tests {
		if got := colorpkg.BlendRGB(color1, color2, tt.crossFade...); got != tt.want {
			t.Errorf("BlendRGB(fade=%v) = %v, want %v", tt.crossFade, got, tt.want)
		}
		if got := colorpkg.BlendRgb(color1, color2, tt.crossFade...); got != tt.want {
			t.Errorf("BlendRgb alias (fade=%v) = %v, want %v", tt.crossFade, got, tt.want)
		}
		if got := color1.Blend(color2, tt.crossFade...); got != tt.want {
			t.Errorf("ColorTriplet.Blend(fade=%v) = %v, want %v", tt.crossFade, got, tt.want)
		}
	}
	// int() truncates toward zero, Python does not round.
	if got := colorpkg.BlendRGB(colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}, colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}); got != (colorpkg.ColorTriplet{Red: 127, Green: 127, Blue: 127}) {
		t.Errorf("BlendRGB midpoint = %v, want {127,127,127}", got)
	}
}

func TestColorSystemAndColorTypeEnums(t *testing.T) {
	systems := []struct {
		value  colorpkg.ColorSystem
		number int
		name   string
		repr   string
		str    string
	}{
		{colorpkg.ColorSystemStandard, 1, "STANDARD", "ColorSystem.STANDARD", "ColorSystem.STANDARD"},
		{colorpkg.ColorSystemEightBit, 2, "EIGHT_BIT", "ColorSystem.EIGHT_BIT", "ColorSystem.EIGHT_BIT"},
		{colorpkg.ColorSystemTruecolor, 3, "TRUECOLOR", "ColorSystem.TRUECOLOR", "ColorSystem.TRUECOLOR"},
		{colorpkg.ColorSystemWindows, 4, "WINDOWS", "ColorSystem.WINDOWS", "ColorSystem.WINDOWS"},
	}
	for _, tt := range systems {
		if int(tt.value) != tt.number {
			t.Errorf("%v value = %d, want %d", tt.value, int(tt.value), tt.number)
		}
		if got := tt.value.Name(); got != tt.name {
			t.Errorf("%d.Name() = %q, want %q", tt.number, got, tt.name)
		}
		if got := tt.value.Repr(); got != tt.repr {
			t.Errorf("%d.Repr() = %q, want %q", tt.number, got, tt.repr)
		}
		if got := tt.value.String(); got != tt.str {
			t.Errorf("%d.String() = %q, want %q", tt.number, got, tt.str)
		}
	}
	if colorpkg.ColorSystemTrueColor != colorpkg.ColorSystemTruecolor {
		t.Error("ColorSystemTrueColor alias does not match ColorSystemTruecolor")
	}

	types := []struct {
		value  colorpkg.ColorType
		number int
		name   string
		repr   string
		str    string
	}{
		{colorpkg.ColorTypeDefault, 0, "DEFAULT", "ColorType.DEFAULT", "0"},
		{colorpkg.ColorTypeStandard, 1, "STANDARD", "ColorType.STANDARD", "1"},
		{colorpkg.ColorTypeEightBit, 2, "EIGHT_BIT", "ColorType.EIGHT_BIT", "2"},
		{colorpkg.ColorTypeTruecolor, 3, "TRUECOLOR", "ColorType.TRUECOLOR", "3"},
		{colorpkg.ColorTypeWindows, 4, "WINDOWS", "ColorType.WINDOWS", "4"},
	}
	for _, tt := range types {
		if int(tt.value) != tt.number {
			t.Errorf("%v value = %d, want %d", tt.value, int(tt.value), tt.number)
		}
		if got := tt.value.Name(); got != tt.name {
			t.Errorf("%d.Name() = %q, want %q", tt.number, got, tt.name)
		}
		if got := tt.value.Repr(); got != tt.repr {
			t.Errorf("%d.Repr() = %q, want %q", tt.number, got, tt.repr)
		}
		if got := tt.value.String(); got != tt.str {
			t.Errorf("%d.String() = %q, want %q", tt.number, got, tt.str)
		}
	}
	if colorpkg.ColorTypeTrueColor != colorpkg.ColorTypeTruecolor {
		t.Error("ColorTypeTrueColor alias does not match ColorTypeTruecolor")
	}
}

func TestANSIColorNames(t *testing.T) {
	entries := strings.Fields(colorOracleNames)
	if len(colorpkg.ANSIColorNames) != len(entries) {
		t.Fatalf("len(ANSIColorNames) = %d, want %d", len(colorpkg.ANSIColorNames), len(entries))
	}
	for _, entry := range entries {
		name, numberText, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("malformed oracle entry %q", entry)
		}
		number, err := strconv.Atoi(numberText)
		if err != nil {
			t.Fatalf("malformed oracle number %q", entry)
		}
		got, exists := colorpkg.ANSIColorNames[name]
		if !exists {
			t.Errorf("ANSIColorNames missing %q", name)
			continue
		}
		if got != number {
			t.Errorf("ANSIColorNames[%q] = %d, want %d", name, got, number)
		}
		if alias, exists := colorpkg.AnsiColorNames[name]; !exists || alias != got {
			t.Errorf("AnsiColorNames alias[%q] = %d (exists=%v), want %d", name, alias, exists, got)
		}
	}
}

func TestParseColorNamedColors(t *testing.T) {
	for _, entry := range strings.Fields(colorOracleNames) {
		name, numberText, _ := strings.Cut(entry, "=")
		number, _ := strconv.Atoi(numberText)
		colorType := colorpkg.ColorTypeEightBit
		if number < 16 {
			colorType = colorpkg.ColorTypeStandard
		}
		want := colorpkg.Color{Name: name, Type: colorType, Number: number}
		got, err := colorpkg.ParseColor(name)
		if err != nil {
			t.Errorf("ParseColor(%q) error = %v", name, err)
			continue
		}
		if got != want {
			t.Errorf("ParseColor(%q) = %+v, want %+v", name, got, want)
		}
		if got.HasTriplet {
			t.Errorf("ParseColor(%q).HasTriplet = true, want false", name)
		}
	}
}

func TestParseColorNumberedColors(t *testing.T) {
	for number := 0; number <= 255; number++ {
		input := fmt.Sprintf("color(%d)", number)
		colorType := colorpkg.ColorTypeEightBit
		if number < 16 {
			colorType = colorpkg.ColorTypeStandard
		}
		want := colorpkg.Color{Name: input, Type: colorType, Number: number}
		got, err := colorpkg.ParseColor(input)
		if err != nil {
			t.Errorf("ParseColor(%q) error = %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParseColor(%q) = %+v, want %+v", input, got, want)
		}
	}
	// color(001) keeps the original (normalized) text as its name.
	got, err := colorpkg.ParseColor("color(001)")
	if err != nil {
		t.Fatalf("ParseColor(color(001)) error = %v", err)
	}
	want := colorpkg.Color{Name: "color(001)", Type: colorpkg.ColorTypeStandard, Number: 1}
	if got != want {
		t.Errorf("ParseColor(color(001)) = %+v, want %+v", got, want)
	}
}

func TestParseColorSyntaxAndRepr(t *testing.T) {
	tests := []struct {
		input      string
		want       colorpkg.Color
		wantString string
	}{
		{
			"default",
			colorpkg.Color{Name: "default", Type: colorpkg.ColorTypeDefault, Number: -1},
			"Color('default', ColorType.DEFAULT)",
		},
		{
			" Default ",
			colorpkg.Color{Name: "default", Type: colorpkg.ColorTypeDefault, Number: -1},
			"Color('default', ColorType.DEFAULT)",
		},
		{
			" RED ",
			colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeStandard, Number: 1},
			"Color('red', ColorType.STANDARD, number=1)",
		},
		{
			"red",
			colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeStandard, Number: 1},
			"Color('red', ColorType.STANDARD, number=1)",
		},
		{
			"bright_red",
			colorpkg.Color{Name: "bright_red", Type: colorpkg.ColorTypeStandard, Number: 9},
			"Color('bright_red', ColorType.STANDARD, number=9)",
		},
		{
			"yellow4",
			colorpkg.Color{Name: "yellow4", Type: colorpkg.ColorTypeEightBit, Number: 106},
			"Color('yellow4', ColorType.EIGHT_BIT, number=106)",
		},
		{
			"color(16)",
			colorpkg.Color{Name: "color(16)", Type: colorpkg.ColorTypeEightBit, Number: 16},
			"Color('color(16)', ColorType.EIGHT_BIT, number=16)",
		},
		{
			"color(17)",
			colorpkg.Color{Name: "color(17)", Type: colorpkg.ColorTypeEightBit, Number: 17},
			"Color('color(17)', ColorType.EIGHT_BIT, number=17)",
		},
		{
			"color(255)",
			colorpkg.Color{Name: "color(255)", Type: colorpkg.ColorTypeEightBit, Number: 255},
			"Color('color(255)', ColorType.EIGHT_BIT, number=255)",
		},
		{
			"#112233",
			colorpkg.Color{Name: "#112233", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 0x11, Green: 0x22, Blue: 0x33}, HasTriplet: true},
			"Color('#112233', ColorType.TRUECOLOR, triplet=ColorTriplet(red=17, green=34, blue=51))",
		},
		{
			"#ABCDEF",
			colorpkg.Color{Name: "#abcdef", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 0xAB, Green: 0xCD, Blue: 0xEF}, HasTriplet: true},
			"Color('#abcdef', ColorType.TRUECOLOR, triplet=ColorTriplet(red=171, green=205, blue=239))",
		},
		{
			"rgb(90,100,110)",
			colorpkg.Color{Name: "rgb(90,100,110)", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 90, Green: 100, Blue: 110}, HasTriplet: true},
			"Color('rgb(90,100,110)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=90, green=100, blue=110))",
		},
		{
			"rgb( 1 , 2 , 3 )",
			colorpkg.Color{Name: "rgb( 1 , 2 , 3 )", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}, HasTriplet: true},
			"Color('rgb( 1 , 2 , 3 )', ColorType.TRUECOLOR, triplet=ColorTriplet(red=1, green=2, blue=3))",
		},
		{
			"RGB(1,2,3)",
			colorpkg.Color{Name: "rgb(1,2,3)", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}, HasTriplet: true},
			"Color('rgb(1,2,3)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=1, green=2, blue=3))",
		},
		{
			"rgb(1,\v2,3)",
			colorpkg.Color{Name: "rgb(1,\v2,3)", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}, HasTriplet: true},
			"Color('rgb(1,\\x0b2,3)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=1, green=2, blue=3))",
		},
		{
			"rgb(0,0,0)",
			colorpkg.Color{Name: "rgb(0,0,0)", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}, HasTriplet: true},
			"Color('rgb(0,0,0)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=0, green=0, blue=0))",
		},
		{
			"rgb(255,255,255)",
			colorpkg.Color{Name: "rgb(255,255,255)", Type: colorpkg.ColorTypeTruecolor, Number: -1, Triplet: colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}, HasTriplet: true},
			"Color('rgb(255,255,255)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=255, green=255, blue=255))",
		},
	}
	for _, tt := range tests {
		got, err := colorpkg.ParseColor(tt.input)
		if err != nil {
			t.Errorf("ParseColor(%q) error = %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseColor(%q) = %+v, want %+v", tt.input, got, tt.want)
		}
		if got.String() != tt.wantString {
			t.Errorf("ParseColor(%q).String() = %q, want %q", tt.input, got.String(), tt.wantString)
		}
	}
}

func TestParseColorErrors(t *testing.T) {
	tests := []struct {
		input   string
		message string
	}{
		{"256", "'256' is not a valid color"},
		{"color(256)", "color number must be <= 255 in 'color(256)'"},
		{"COLOR(256)", "color number must be <= 255 in 'color(256)'"},
		{"rgb(999,0,0)", "color components must be <= 255 in 'rgb(999,0,0)'"},
		{" RGB(999,0,0) ", "color components must be <= 255 in ' RGB(999,0,0) '"},
		{"rgb(256,0,0)", "color components must be <= 255 in 'rgb(256,0,0)'"},
		{"rgb(999999999999999999999,0,0)", "color components must be <= 255 in 'rgb(999999999999999999999,0,0)'"},
		{"rgb(0,0)", "expected three components in 'rgb(0,0)'"},
		{"rgb(0,0,0,0)", "expected three components in 'rgb(0,0,0,0)'"},
		{"rgb(1,2,3,)", "expected three components in 'rgb(1,2,3,)'"},
		{"nosuchcolor", "'nosuchcolor' is not a valid color"},
		{"#xxyyzz", "'#xxyyzz' is not a valid color"},
		{"", "'' is not a valid color"},
		{"rgb(1,2,a)", "'rgb(1,2,a)' is not a valid color"},
		{"color(-1)", "'color(-1)' is not a valid color"},
		{"#fff", "'#fff' is not a valid color"},
		{"rgb(1_0,2,3)", "'rgb(1_0,2,3)' is not a valid color"},
		{"it's bad", `"it's bad" is not a valid color`},
		{`both ' and "`, `'both \' and "' is not a valid color`},
		// Python raises ValueError for empty/non-numeric rgb components; Go
		// reports the equivalent message as a ColorParseError.
		{"rgb(,1,2)", "invalid literal for int() with base 10: ''"},
		{"rgb(1,,2)", "invalid literal for int() with base 10: ''"},
		{"rgb(1, 2 3,4)", "invalid literal for int() with base 10: ' 2 3'"},
	}
	for _, tt := range tests {
		got, err := colorpkg.ParseColor(tt.input)
		if err == nil {
			t.Errorf("ParseColor(%q) = %+v, want error", tt.input, got)
			continue
		}
		if got != (colorpkg.Color{}) {
			t.Errorf("ParseColor(%q) returned non-zero Color %+v on error", tt.input, got)
		}
		if err.Error() != tt.message {
			t.Errorf("ParseColor(%q) error = %q, want %q", tt.input, err.Error(), tt.message)
		}
		var parseErr *colorpkg.ColorParseError
		if !errors.As(err, &parseErr) {
			t.Errorf("ParseColor(%q) error type = %T, want *ColorParseError", tt.input, err)
			continue
		}
		if parseErr.Message != tt.message {
			t.Errorf("ParseColor(%q) ColorParseError.Message = %q, want %q", tt.input, parseErr.Message, tt.message)
		}
	}
}

func TestColorPyRepr(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"red", "'red'"},
		{"it's bad", `"it's bad"`},
		{`both ' and "`, `'both \' and "'`},
		{`a\b`, `'a\\b'`},
		{"a\nb", `'a\nb'`},
		{"a\tb", `'a\tb'`},
		{"a\rb", `'a\rb'`},
		{"\x00\x1f\x7f", `'\x00\x1f\x7f'`},
		{"héllo", "'héllo'"},
		{"\u0080", `'\x80'`},
		{"\u2028", `'\u2028'`},
		{"\U0001F600", "'😀'"},
		{"\U000E0001", `'\U000e0001'`},
		{"\u00a0", `'\xa0'`},
		{"\x0b\x0c", `'\x0b\x0c'`},
	}
	for _, tt := range tests {
		if got := colorpkg.ColorPyRepr(tt.input); got != tt.want {
			t.Errorf("colorPyRepr(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGetAnsiCodes(t *testing.T) {
	for _, line := range colorOracleLines(colorOracleANSI) {
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			t.Fatalf("malformed oracle line %q", line)
		}
		name, wantForeground, wantBackground := parts[0], parts[1], parts[2]
		color, err := colorpkg.ParseColor(name)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", name, err)
		}
		if got := joinColorCodes(color.GetAnsiCodes()); got != wantForeground {
			t.Errorf("%s GetAnsiCodes() = %q, want %q", name, got, wantForeground)
		}
		if got := joinColorCodes(color.GetAnsiCodes(true)); got != wantForeground {
			t.Errorf("%s GetAnsiCodes(true) = %q, want %q", name, got, wantForeground)
		}
		if got := joinColorCodes(color.GetAnsiCodes(false)); got != wantBackground {
			t.Errorf("%s GetAnsiCodes(false) = %q, want %q", name, got, wantBackground)
		}
		if got := joinColorCodes(color.GetANSICodes()); got != wantForeground {
			t.Errorf("%s GetANSICodes() = %q, want %q", name, got, wantForeground)
		}
	}

	for _, line := range colorOracleLines(colorOracleColorANSI) {
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			t.Fatalf("malformed oracle line %q", line)
		}
		number, _ := strconv.Atoi(parts[0])
		color := colorpkg.ColorFromAnsi(number)
		if got := joinColorCodes(color.GetAnsiCodes()); got != parts[1] {
			t.Errorf("color(%d) GetAnsiCodes() = %q, want %q", number, got, parts[1])
		}
		if got := joinColorCodes(color.GetAnsiCodes(false)); got != parts[2] {
			t.Errorf("color(%d) GetAnsiCodes(false) = %q, want %q", number, got, parts[2])
		}
	}

	tests := []struct {
		input      string
		foreground string
		background string
	}{
		{"default", "39", "49"},
		{"#ff0000", "38;2;255;0;0", "48;2;255;0;0"},
		{"#010203", "38;2;1;2;3", "48;2;1;2;3"},
		{"rgb(90,100,110)", "38;2;90;100;110", "48;2;90;100;110"},
	}
	for _, tt := range tests {
		color, err := colorpkg.ParseColor(tt.input)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", tt.input, err)
		}
		if got := joinColorCodes(color.GetAnsiCodes()); got != tt.foreground {
			t.Errorf("%s GetAnsiCodes() = %q, want %q", tt.input, got, tt.foreground)
		}
		if got := joinColorCodes(color.GetAnsiCodes(false)); got != tt.background {
			t.Errorf("%s GetAnsiCodes(false) = %q, want %q", tt.input, got, tt.background)
		}
	}

	windowsTests := []struct {
		number     int
		foreground string
		background string
	}{
		{1, "31", "41"},
		{9, "91", "101"},
		{15, "97", "107"},
	}
	for _, tt := range windowsTests {
		color := colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeWindows, Number: tt.number}
		if got := joinColorCodes(color.GetAnsiCodes()); got != tt.foreground {
			t.Errorf("windows(%d) GetAnsiCodes() = %q, want %q", tt.number, got, tt.foreground)
		}
		if got := joinColorCodes(color.GetAnsiCodes(false)); got != tt.background {
			t.Errorf("windows(%d) GetAnsiCodes(false) = %q, want %q", tt.number, got, tt.background)
		}
	}
}

func TestGetTruecolor(t *testing.T) {
	for _, line := range colorOracleLines(colorOracleTruecolor) {
		parts := strings.Split(line, "|")
		if len(parts) != 2 {
			t.Fatalf("malformed oracle line %q", line)
		}
		name := parts[0]
		want := mustColorOracleTriplet(t, parts[1])
		color, err := colorpkg.ParseColor(name)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", name, err)
		}
		if got := color.GetTruecolor(nil); got != want {
			t.Errorf("%s GetTruecolor(nil) = %v, want %v", name, got, want)
		}
		if got := color.GetTruecolor(colorpkg.DefaultTerminalTheme); got != want {
			t.Errorf("%s GetTruecolor(DefaultTerminalTheme) = %v, want %v", name, got, want)
		}
		if got := color.GetTruecolor(nil, true); got != want {
			t.Errorf("%s GetTruecolor(nil, true) = %v, want %v", name, got, want)
		}
		if got := color.GetTruecolor(nil, false); got != want {
			t.Errorf("%s GetTruecolor(nil, false) = %v, want %v", name, got, want)
		}
		if got := color.GetTrueColor(nil); got != want {
			t.Errorf("%s GetTrueColor(nil) = %v, want %v", name, got, want)
		}
	}

	specials := []struct {
		input      string
		foreground colorpkg.ColorTriplet
		background colorpkg.ColorTriplet
	}{
		{"default", colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}, colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}},
		{"#ff0000", colorpkg.ColorTriplet{Red: 255, Green: 0, Blue: 0}, colorpkg.ColorTriplet{Red: 255, Green: 0, Blue: 0}},
		{"#00ff00", colorpkg.ColorTriplet{Red: 0, Green: 255, Blue: 0}, colorpkg.ColorTriplet{Red: 0, Green: 255, Blue: 0}},
		{"#0000ff", colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 255}, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 255}},
		{"#404142", colorpkg.ColorTriplet{Red: 64, Green: 65, Blue: 66}, colorpkg.ColorTriplet{Red: 64, Green: 65, Blue: 66}},
		{"#123456", colorpkg.ColorTriplet{Red: 18, Green: 52, Blue: 86}, colorpkg.ColorTriplet{Red: 18, Green: 52, Blue: 86}},
		{"rgb(90,100,110)", colorpkg.ColorTriplet{Red: 90, Green: 100, Blue: 110}, colorpkg.ColorTriplet{Red: 90, Green: 100, Blue: 110}},
		{"color(0)", colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}},
		{"color(15)", colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}, colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}},
		{"color(16)", colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}},
		{"color(255)", colorpkg.ColorTriplet{Red: 238, Green: 238, Blue: 238}, colorpkg.ColorTriplet{Red: 238, Green: 238, Blue: 238}},
	}
	for _, tt := range specials {
		color, err := colorpkg.ParseColor(tt.input)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", tt.input, err)
		}
		if got := color.GetTruecolor(nil); got != tt.foreground {
			t.Errorf("%s GetTruecolor() = %v, want %v", tt.input, got, tt.foreground)
		}
		if got := color.GetTruecolor(nil, false); got != tt.background {
			t.Errorf("%s GetTruecolor(foreground=false) = %v, want %v", tt.input, got, tt.background)
		}
	}

	windowsTests := []struct {
		number int
		want   colorpkg.ColorTriplet
	}{
		{1, colorpkg.ColorTriplet{Red: 197, Green: 15, Blue: 31}},
		{9, colorpkg.ColorTriplet{Red: 231, Green: 72, Blue: 86}},
		{15, colorpkg.ColorTriplet{Red: 242, Green: 242, Blue: 242}},
	}
	for _, tt := range windowsTests {
		color := colorpkg.Color{Name: "x", Type: colorpkg.ColorTypeWindows, Number: tt.number}
		if got := color.GetTruecolor(nil); got != tt.want {
			t.Errorf("windows(%d) GetTruecolor() = %v, want %v", tt.number, got, tt.want)
		}
	}

	// Custom theme: red maps to ansi_colors[1]; bright colors repeat normal
	// when bright is not supplied; DEFAULT uses the theme's foreground and
	// background.
	normal := []colorpkg.ColorTriplet{
		{Red: 10, Green: 0, Blue: 0}, {Red: 11, Green: 0, Blue: 0}, {Red: 12, Green: 0, Blue: 0}, {Red: 13, Green: 0, Blue: 0},
		{Red: 14, Green: 0, Blue: 0}, {Red: 15, Green: 0, Blue: 0}, {Red: 16, Green: 0, Blue: 0}, {Red: 17, Green: 0, Blue: 0},
	}
	theme := colorpkg.NewTerminalTheme(colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}, colorpkg.ColorTriplet{Red: 4, Green: 5, Blue: 6}, normal)
	red, _ := colorpkg.ParseColor("red")
	if got := red.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 11, Green: 0, Blue: 0}) {
		t.Errorf("red GetTruecolor(custom theme) = %v, want {11,0,0}", got)
	}
	brightRed, _ := colorpkg.ParseColor("bright_red")
	if got := brightRed.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 11, Green: 0, Blue: 0}) {
		t.Errorf("bright_red GetTruecolor(custom theme) = %v, want {11,0,0}", got)
	}
	defaultColor := colorpkg.DefaultColor()
	if got := defaultColor.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 4, Green: 5, Blue: 6}) {
		t.Errorf("default GetTruecolor(custom theme) = %v, want {4,5,6}", got)
	}
	if got := defaultColor.GetTruecolor(theme, false); got != (colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}) {
		t.Errorf("default GetTruecolor(custom theme, false) = %v, want {1,2,3}", got)
	}
	// Standard colors use the theme's ansi colors; 8-bit and truecolor colors
	// do not consult the theme.
	standardNine, _ := colorpkg.ParseColor("color(9)")
	if got := standardNine.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 11, Green: 0, Blue: 0}) {
		t.Errorf("color(9) GetTruecolor(custom theme) = %v, want {11,0,0}", got)
	}
	eightBit, _ := colorpkg.ParseColor("color(196)")
	if got := eightBit.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 255, Green: 0, Blue: 0}) {
		t.Errorf("color(196) GetTruecolor(custom theme) = %v, want {255,0,0}", got)
	}
	truecolor, _ := colorpkg.ParseColor("#010203")
	if got := truecolor.GetTruecolor(theme); got != (colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}) {
		t.Errorf("#010203 GetTruecolor(custom theme) = %v, want {1,2,3}", got)
	}
}

func TestDowngradeNamedColors(t *testing.T) {
	for _, line := range colorOracleLines(colorOracleDowngradeNames) {
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			t.Fatalf("malformed oracle line %q", line)
		}
		name := parts[0]
		standardType, standardNumber := parseColorOracleTypeNumber(t, parts[1])
		windowsType, windowsNumber := parseColorOracleTypeNumber(t, parts[2])
		color, err := colorpkg.ParseColor(name)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", name, err)
		}
		wantStandard := colorpkg.Color{Name: name, Type: standardType, Number: standardNumber}
		if got := color.Downgrade(colorpkg.ColorSystemStandard); got != wantStandard {
			t.Errorf("%s Downgrade(STANDARD) = %+v, want %+v", name, got, wantStandard)
		}
		wantWindows := colorpkg.Color{Name: name, Type: windowsType, Number: windowsNumber}
		if got := color.Downgrade(colorpkg.ColorSystemWindows); got != wantWindows {
			t.Errorf("%s Downgrade(WINDOWS) = %+v, want %+v", name, got, wantWindows)
		}
		// Named colors are already at most 8-bit, so other targets return self.
		if got := color.Downgrade(colorpkg.ColorSystemEightBit); got != color {
			t.Errorf("%s Downgrade(EIGHT_BIT) = %+v, want %+v", name, got, color)
		}
		if got := color.Downgrade(colorpkg.ColorSystemTruecolor); got != color {
			t.Errorf("%s Downgrade(TRUECOLOR) = %+v, want %+v", name, got, color)
		}
		if got := color.Downgrade(0); got != color {
			t.Errorf("%s Downgrade(0) = %+v, want %+v", name, got, color)
		}
	}
}

func parseColorOracleTypeNumber(t *testing.T, value string) (colorpkg.ColorType, int) {
	t.Helper()
	typeText, numberText, ok := strings.Cut(value, ":")
	if !ok {
		t.Fatalf("malformed type:number %q", value)
	}
	colorType, err := strconv.Atoi(typeText)
	if err != nil {
		t.Fatalf("malformed type in %q: %v", value, err)
	}
	number, err := strconv.Atoi(numberText)
	if err != nil {
		t.Fatalf("malformed number in %q: %v", value, err)
	}
	return colorpkg.ColorType(colorType), number
}

func TestDowngradeNumberOfColors(t *testing.T) {
	for _, line := range colorOracleLines(colorOracleDowngradeColors) {
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			t.Fatalf("malformed oracle line %q", line)
		}
		number, _ := strconv.Atoi(parts[0])
		standardNumber, _ := strconv.Atoi(parts[1])
		windowsNumber, _ := strconv.Atoi(parts[2])
		eightBitNumber, _ := strconv.Atoi(parts[3])
		color := colorpkg.ColorFromAnsi(number)

		wantStandard := colorpkg.Color{Name: color.Name, Type: colorpkg.ColorTypeStandard, Number: standardNumber}
		if got := color.Downgrade(colorpkg.ColorSystemStandard); got != wantStandard {
			t.Errorf("color(%d) Downgrade(STANDARD) = %+v, want %+v", number, got, wantStandard)
		}
		wantWindows := colorpkg.Color{Name: color.Name, Type: colorpkg.ColorTypeWindows, Number: windowsNumber}
		if got := color.Downgrade(colorpkg.ColorSystemWindows); got != wantWindows {
			t.Errorf("color(%d) Downgrade(WINDOWS) = %+v, want %+v", number, got, wantWindows)
		}
		eightBit := color.Downgrade(colorpkg.ColorSystemEightBit)
		if eightBit.Number != eightBitNumber {
			t.Errorf("color(%d) Downgrade(EIGHT_BIT).Number = %d, want %d", number, eightBit.Number, eightBitNumber)
		}
		if eightBit.Type != color.Type || eightBit.Name != color.Name {
			t.Errorf("color(%d) Downgrade(EIGHT_BIT) = %+v, want %+v", number, eightBit, color)
		}
		if got := color.Downgrade(colorpkg.ColorSystemTruecolor); got != color {
			t.Errorf("color(%d) Downgrade(TRUECOLOR) = %+v, want %+v", number, got, color)
		}
		// Parsed form is identical to the constructor.
		if parsed, err := colorpkg.ParseColor(fmt.Sprintf("color(%d)", number)); err != nil || parsed != color {
			t.Errorf("ParseColor(color(%d)) = %+v, %v; want %+v", number, parsed, err, color)
		}
	}
}

func TestDowngradeTruecolor(t *testing.T) {
	check := func(line string) {
		t.Helper()
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			t.Fatalf("malformed oracle line %q", line)
		}
		triplet := mustColorOracleTriplet(t, parts[0])
		eightBitNumber, _ := strconv.Atoi(parts[1])
		standardNumber, _ := strconv.Atoi(parts[2])
		windowsNumber, _ := strconv.Atoi(parts[3])
		color := colorpkg.ColorFromTriplet(triplet)

		wantEightBit := colorpkg.Color{Name: color.Name, Type: colorpkg.ColorTypeEightBit, Number: eightBitNumber}
		if got := color.Downgrade(colorpkg.ColorSystemEightBit); got != wantEightBit {
			t.Errorf("%v Downgrade(EIGHT_BIT) = %+v, want %+v", triplet, got, wantEightBit)
		}
		wantStandard := colorpkg.Color{Name: color.Name, Type: colorpkg.ColorTypeStandard, Number: standardNumber}
		if got := color.Downgrade(colorpkg.ColorSystemStandard); got != wantStandard {
			t.Errorf("%v Downgrade(STANDARD) = %+v, want %+v", triplet, got, wantStandard)
		}
		wantWindows := colorpkg.Color{Name: color.Name, Type: colorpkg.ColorTypeWindows, Number: windowsNumber}
		if got := color.Downgrade(colorpkg.ColorSystemWindows); got != wantWindows {
			t.Errorf("%v Downgrade(WINDOWS) = %+v, want %+v", triplet, got, wantWindows)
		}
		if got := color.Downgrade(colorpkg.ColorSystemTruecolor); got != color {
			t.Errorf("%v Downgrade(TRUECOLOR) = %+v, want %+v", triplet, got, color)
		}
	}
	for _, line := range colorOracleLines(colorOracleRGB) {
		check(line)
	}
	// Rounding tie cases: Python round() is round-half-to-even, both for the
	// grayscale bucket (l * 25) and the 6x6x6 cube levels.
	const roundingTies = `
25,26,26|233|0|0
76,77,77|239|8|8
127,128,128|243|7|8
178,179,179|249|7|7
229,230,230|253|15|15
115,0,0|88|1|1
155,0,0|88|1|1
195,0,0|160|1|1
235,0,0|160|1|1
0,115,0|28|2|2
0,0,115|18|4|0
115,115,0|100|3|3
115,0,115|90|5|5
0,115,115|30|6|8
0,255,115|48|10|10
255,0,115|198|5|13
115,0,255|93|5|5
255,195,115|222|11|11
195,115,255|177|13|7
95,95,95|240|8|8
96,95,95|240|8|8
94,95,95|240|8|8
12,12,13|232|0|0
50,51,52|236|8|0
176,177,178|248|7|7
`
	for _, line := range colorOracleLines(roundingTies) {
		check(line)
	}
}

func TestDowngradeEdgeCases(t *testing.T) {
	defaultColor := colorpkg.DefaultColor()
	for _, system := range []colorpkg.ColorSystem{colorpkg.ColorSystemStandard, colorpkg.ColorSystemEightBit, colorpkg.ColorSystemTruecolor, colorpkg.ColorSystemWindows, 0} {
		if got := defaultColor.Downgrade(system); got != defaultColor {
			t.Errorf("default Downgrade(%d) = %+v, want %+v", system, got, defaultColor)
		}
	}
	// Upstream rich test: Color.parse("color(9)").downgrade(0) is unchanged.
	nine, _ := colorpkg.ParseColor("color(9)")
	if got := nine.Downgrade(0); got != nine {
		t.Errorf("color(9) Downgrade(0) = %+v, want %+v", got, nine)
	}
	// Windows colors downgrade to STANDARD using the 8-bit palette entry.
	winRed := colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeWindows, Number: 1}
	want := colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeStandard, Number: 1}
	if got := winRed.Downgrade(colorpkg.ColorSystemStandard); got != want {
		t.Errorf("windows red Downgrade(STANDARD) = %+v, want %+v", got, want)
	}
	winNine := colorpkg.Color{Name: "x", Type: colorpkg.ColorTypeWindows, Number: 9}
	wantNine := colorpkg.Color{Name: "x", Type: colorpkg.ColorTypeStandard, Number: 1}
	if got := winNine.Downgrade(colorpkg.ColorSystemStandard); got != wantNine {
		t.Errorf("windows 9 Downgrade(STANDARD) = %+v, want %+v", got, wantNine)
	}
	if got := winRed.Downgrade(colorpkg.ColorSystemEightBit); got != winRed {
		t.Errorf("windows red Downgrade(EIGHT_BIT) = %+v, want %+v", got, winRed)
	}
}

func TestColorPropertiesAndConstructors(t *testing.T) {
	type properties struct {
		input           string
		system          colorpkg.ColorSystem
		isDefault       bool
		isSystemDefined bool
	}
	tests := []properties{
		{"default", colorpkg.ColorSystemStandard, true, true},
		{"red", colorpkg.ColorSystemStandard, false, true},
		{"bright_white", colorpkg.ColorSystemStandard, false, true},
		{"color(9)", colorpkg.ColorSystemStandard, false, true},
		{"color(16)", colorpkg.ColorSystemEightBit, false, false},
		{"yellow4", colorpkg.ColorSystemEightBit, false, false},
		{"#ff0000", colorpkg.ColorSystemTruecolor, false, false},
		{"rgb(1,2,3)", colorpkg.ColorSystemTruecolor, false, false},
	}
	for _, tt := range tests {
		color, err := colorpkg.ParseColor(tt.input)
		if err != nil {
			t.Fatalf("ParseColor(%q) error = %v", tt.input, err)
		}
		if got := color.System(); got != tt.system {
			t.Errorf("%s System() = %v, want %v", tt.input, got, tt.system)
		}
		if got := color.IsDefault(); got != tt.isDefault {
			t.Errorf("%s IsDefault() = %v, want %v", tt.input, got, tt.isDefault)
		}
		if got := color.IsSystemDefined(); got != tt.isSystemDefined {
			t.Errorf("%s IsSystemDefined() = %v, want %v", tt.input, got, tt.isSystemDefined)
		}
	}
	windows := colorpkg.Color{Name: "red", Type: colorpkg.ColorTypeWindows, Number: 1}
	if got := windows.System(); got != colorpkg.ColorSystemWindows {
		t.Errorf("windows System() = %v, want WINDOWS", got)
	}
	if !windows.IsSystemDefined() || windows.IsDefault() {
		t.Errorf("windows IsSystemDefined=%v IsDefault=%v, want true/false", windows.IsSystemDefined(), windows.IsDefault())
	}

	// ColorFromAnsi
	fromAnsi := []struct {
		number int
		want   colorpkg.Color
	}{
		{0, colorpkg.Color{Name: "color(0)", Type: colorpkg.ColorTypeStandard, Number: 0}},
		{1, colorpkg.Color{Name: "color(1)", Type: colorpkg.ColorTypeStandard, Number: 1}},
		{15, colorpkg.Color{Name: "color(15)", Type: colorpkg.ColorTypeStandard, Number: 15}},
		{16, colorpkg.Color{Name: "color(16)", Type: colorpkg.ColorTypeEightBit, Number: 16}},
		{255, colorpkg.Color{Name: "color(255)", Type: colorpkg.ColorTypeEightBit, Number: 255}},
	}
	for _, tt := range fromAnsi {
		if got := colorpkg.ColorFromAnsi(tt.number); got != tt.want {
			t.Errorf("ColorFromAnsi(%d) = %+v, want %+v", tt.number, got, tt.want)
		}
		if got := colorpkg.ColorFromANSI(tt.number); got != tt.want {
			t.Errorf("ColorFromANSI(%d) = %+v, want %+v", tt.number, got, tt.want)
		}
	}

	// ColorFromTriplet / ColorFromRGB / ColorFromRgb
	wantTripletColor := colorpkg.Color{
		Name:       "#102030",
		Type:       colorpkg.ColorTypeTruecolor,
		Number:     -1,
		Triplet:    colorpkg.ColorTriplet{Red: 0x10, Green: 0x20, Blue: 0x30},
		HasTriplet: true,
	}
	if got := colorpkg.ColorFromTriplet(colorpkg.ColorTriplet{Red: 0x10, Green: 0x20, Blue: 0x30}); got != wantTripletColor {
		t.Errorf("ColorFromTriplet = %+v, want %+v", got, wantTripletColor)
	}
	if got := colorpkg.ColorFromRGB(0x10, 0x20, 0x30); got != wantTripletColor {
		t.Errorf("ColorFromRGB = %+v, want %+v", got, wantTripletColor)
	}
	if got := colorpkg.ColorFromRgb(0x10, 0x20, 0x30); got != wantTripletColor {
		t.Errorf("ColorFromRgb = %+v, want %+v", got, wantTripletColor)
	}
	// Float components are truncated toward zero.
	if got := colorpkg.ColorFromRGB(16.99, 32.5, 47.999); got.Triplet != (colorpkg.ColorTriplet{Red: 16, Green: 32, Blue: 47}) {
		t.Errorf("ColorFromRGB truncation = %v, want {16,32,47}", got.Triplet)
	}
	if got := wantTripletColor.String(); got != "Color('#102030', ColorType.TRUECOLOR, triplet=ColorTriplet(red=16, green=32, blue=48))" {
		t.Errorf("ColorFromTriplet String = %q", got)
	}

	// DefaultColor
	wantDefault := colorpkg.Color{Name: "default", Type: colorpkg.ColorTypeDefault, Number: -1}
	if got := colorpkg.DefaultColor(); got != wantDefault {
		t.Errorf("DefaultColor() = %+v, want %+v", got, wantDefault)
	}
	if got := colorpkg.DefaultColor().String(); got != "Color('default', ColorType.DEFAULT)" {
		t.Errorf("DefaultColor().String() = %q", got)
	}
}

func TestColorStringQuoting(t *testing.T) {
	tests := []struct {
		color colorpkg.Color
		want  string
	}{
		{
			colorpkg.Color{Name: "it's", Type: colorpkg.ColorTypeStandard, Number: 1},
			`Color("it's", ColorType.STANDARD, number=1)`,
		},
		{
			colorpkg.Color{Name: `both ' and "`, Type: colorpkg.ColorTypeDefault, Number: -1},
			`Color('both \' and "', ColorType.DEFAULT)`,
		},
		{
			colorpkg.Color{Name: "win", Type: colorpkg.ColorTypeWindows, Number: 3},
			"Color('win', ColorType.WINDOWS, number=3)",
		},
		{
			colorpkg.Color{Name: "x", Type: colorpkg.ColorTypeEightBit, Number: 100},
			"Color('x', ColorType.EIGHT_BIT, number=100)",
		},
	}
	for _, tt := range tests {
		if got := tt.color.String(); got != tt.want {
			t.Errorf("Color.String() = %q, want %q", got, tt.want)
		}
	}
	// The zero value behaves like the default color type in String().
	if got := (colorpkg.Color{}).String(); got != "Color('', ColorType.DEFAULT)" {
		t.Errorf("zero Color String() = %q", got)
	}
}

func TestPalettes(t *testing.T) {
	if len(colorpkg.StandardPalette) != 16 {
		t.Errorf("len(StandardPalette) = %d, want 16", len(colorpkg.StandardPalette))
	}
	if len(colorpkg.WindowsPalette) != 16 {
		t.Errorf("len(WindowsPalette) = %d, want 16", len(colorpkg.WindowsPalette))
	}
	if len(colorpkg.EightBitPalette) != 256 {
		t.Errorf("len(EightBitPalette) = %d, want 256", len(colorpkg.EightBitPalette))
	}
	spotChecks := []struct {
		palette colorpkg.Palette
		index   int
		want    colorpkg.ColorTriplet
	}{
		{colorpkg.StandardPalette, 0, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}},
		{colorpkg.StandardPalette, 1, colorpkg.ColorTriplet{Red: 170, Green: 0, Blue: 0}},
		{colorpkg.StandardPalette, 7, colorpkg.ColorTriplet{Red: 170, Green: 170, Blue: 170}},
		{colorpkg.StandardPalette, 8, colorpkg.ColorTriplet{Red: 85, Green: 85, Blue: 85}},
		{colorpkg.StandardPalette, 15, colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}},
		{colorpkg.WindowsPalette, 0, colorpkg.ColorTriplet{Red: 12, Green: 12, Blue: 12}},
		{colorpkg.WindowsPalette, 1, colorpkg.ColorTriplet{Red: 197, Green: 15, Blue: 31}},
		{colorpkg.WindowsPalette, 15, colorpkg.ColorTriplet{Red: 242, Green: 242, Blue: 242}},
		{colorpkg.EightBitPalette, 16, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}},
		{colorpkg.EightBitPalette, 17, colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 95}},
		{colorpkg.EightBitPalette, 231, colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}},
		{colorpkg.EightBitPalette, 232, colorpkg.ColorTriplet{Red: 8, Green: 8, Blue: 8}},
		{colorpkg.EightBitPalette, 255, colorpkg.ColorTriplet{Red: 238, Green: 238, Blue: 238}},
	}
	for _, tt := range spotChecks {
		if got := tt.palette.Get(tt.index); got != tt.want {
			t.Errorf("palette[%d] = %v, want %v", tt.index, got, tt.want)
		}
		if got := tt.palette[tt.index]; got != tt.want {
			t.Errorf("palette[%d] (index) = %v, want %v", tt.index, got, tt.want)
		}
	}

	for _, line := range colorOracleLines(colorOracleMatch) {
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			t.Fatalf("malformed oracle line %q", line)
		}
		color := mustColorOracleTriplet(t, parts[0])
		standardIndex, _ := strconv.Atoi(parts[1])
		windowsIndex, _ := strconv.Atoi(parts[2])
		eightBitIndex, _ := strconv.Atoi(parts[3])
		if got := colorpkg.StandardPalette.Match(color); got != standardIndex {
			t.Errorf("StandardPalette.Match(%v) = %d, want %d", color, got, standardIndex)
		}
		if got := colorpkg.WindowsPalette.Match(color); got != windowsIndex {
			t.Errorf("WindowsPalette.Match(%v) = %d, want %d", color, got, windowsIndex)
		}
		if got := colorpkg.EightBitPalette.Match(color); got != eightBitIndex {
			t.Errorf("EightBitPalette.Match(%v) = %d, want %d", color, got, eightBitIndex)
		}
	}

	// Ties resolve to the earlier index, matching Python min().
	tiePalette := colorpkg.Palette{{Red: 0, Green: 0, Blue: 0}, {Red: 2, Green: 0, Blue: 0}}
	if got := tiePalette.Match(colorpkg.ColorTriplet{Red: 1, Green: 0, Blue: 0}); got != 0 {
		t.Errorf("tie match = %d, want 0", got)
	}

	// NewPalette copies its input and exposes Len/Get.
	source := []colorpkg.ColorTriplet{{Red: 1, Green: 2, Blue: 3}, {Red: 4, Green: 5, Blue: 6}}
	palette := colorpkg.NewPalette(source)
	source[0] = colorpkg.ColorTriplet{Red: 9, Green: 9, Blue: 9}
	if got := palette.Get(0); got != (colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}) {
		t.Errorf("NewPalette did not copy input: got %v", got)
	}
	if palette.Len() != 2 {
		t.Errorf("Len() = %d, want 2", palette.Len())
	}
	if got := colorpkg.Palette(nil).Match(colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3}); got != -1 {
		t.Errorf("empty palette Match = %d, want -1", got)
	}
}

func TestPaletteGetPanicsOutOfRange(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Palette.Get out of range did not panic")
		}
	}()
	colorpkg.StandardPalette.Get(16)
}

func TestTerminalThemes(t *testing.T) {
	themes := map[string]*colorpkg.TerminalTheme{
		"DEFAULT_TERMINAL_THEME": colorpkg.DefaultTerminalTheme,
		"MONOKAI":                colorpkg.Monokai,
		"DIMMED_MONOKAI":         colorpkg.DimmedMonokai,
		"NIGHT_OWLISH":           colorpkg.NightOwlish,
		"SVG_EXPORT_THEME":       colorpkg.SVGExportTheme,
	}
	seen := map[string]bool{}
	for _, line := range colorOracleLines(colorOracleThemes) {
		parts := strings.Split(line, "|")
		if len(parts) != 5 {
			t.Fatalf("malformed oracle line %q", line)
		}
		name := parts[0]
		seen[name] = true
		theme, ok := themes[name]
		if !ok || theme == nil {
			t.Errorf("missing theme for oracle entry %q", name)
			continue
		}
		wantBackground := mustColorOracleTriplet(t, parts[1])
		wantForeground := mustColorOracleTriplet(t, parts[2])
		if theme.BackgroundColor != wantBackground {
			t.Errorf("%s background = %v, want %v", name, theme.BackgroundColor, wantBackground)
		}
		if theme.ForegroundColor != wantForeground {
			t.Errorf("%s foreground = %v, want %v", name, theme.ForegroundColor, wantForeground)
		}
		colorParts := strings.Split(parts[3], ";")
		if len(theme.AnsiColors) != len(colorParts) {
			t.Errorf("%s len(AnsiColors) = %d, want %d", name, len(theme.AnsiColors), len(colorParts))
			continue
		}
		for index, colorPart := range colorParts {
			want := mustColorOracleTriplet(t, colorPart)
			if got := theme.AnsiColors[index]; got != want {
				t.Errorf("%s AnsiColors[%d] = %v, want %v", name, index, got, want)
			}
		}
		count, _ := strconv.Atoi(parts[4])
		if len(theme.AnsiColors) != count {
			t.Errorf("%s oracle count mismatch", name)
		}
	}
	for name := range themes {
		if !seen[name] {
			t.Errorf("theme %s was not covered by oracle data", name)
		}
	}
	if colorpkg.SvgExportTheme != colorpkg.SVGExportTheme {
		t.Error("SvgExportTheme alias does not match SVGExportTheme")
	}
}

func TestNewTerminalTheme(t *testing.T) {
	normal := []colorpkg.ColorTriplet{{Red: 1, Green: 1, Blue: 1}, {Red: 2, Green: 2, Blue: 2}}
	theme := colorpkg.NewTerminalTheme(colorpkg.ColorTriplet{Red: 10, Green: 10, Blue: 10}, colorpkg.ColorTriplet{Red: 20, Green: 20, Blue: 20}, normal)
	if theme.BackgroundColor != (colorpkg.ColorTriplet{Red: 10, Green: 10, Blue: 10}) {
		t.Errorf("background = %v", theme.BackgroundColor)
	}
	if theme.ForegroundColor != (colorpkg.ColorTriplet{Red: 20, Green: 20, Blue: 20}) {
		t.Errorf("foreground = %v", theme.ForegroundColor)
	}
	wantRepeated := colorpkg.Palette{{Red: 1, Green: 1, Blue: 1}, {Red: 2, Green: 2, Blue: 2}, {Red: 1, Green: 1, Blue: 1}, {Red: 2, Green: 2, Blue: 2}}
	if len(theme.AnsiColors) != len(wantRepeated) {
		t.Fatalf("len(AnsiColors) = %d, want %d", len(theme.AnsiColors), len(wantRepeated))
	}
	for index := range wantRepeated {
		if theme.AnsiColors[index] != wantRepeated[index] {
			t.Errorf("AnsiColors[%d] = %v, want %v", index, theme.AnsiColors[index], wantRepeated[index])
		}
	}
	// bright omitted vs explicitly empty behave the same.
	emptyBright := colorpkg.NewTerminalTheme(colorpkg.ColorTriplet{Red: 10, Green: 10, Blue: 10}, colorpkg.ColorTriplet{Red: 20, Green: 20, Blue: 20}, normal, []colorpkg.ColorTriplet{})
	if len(emptyBright.AnsiColors) != len(wantRepeated) {
		t.Errorf("empty bright len = %d, want %d", len(emptyBright.AnsiColors), len(wantRepeated))
	}
	// Explicit bright colors are appended after normal.
	bright := []colorpkg.ColorTriplet{{Red: 3, Green: 3, Blue: 3}, {Red: 4, Green: 4, Blue: 4}}
	withBright := colorpkg.NewTerminalTheme(colorpkg.ColorTriplet{Red: 10, Green: 10, Blue: 10}, colorpkg.ColorTriplet{Red: 20, Green: 20, Blue: 20}, normal, bright)
	wantWithBright := colorpkg.Palette{{Red: 1, Green: 1, Blue: 1}, {Red: 2, Green: 2, Blue: 2}, {Red: 3, Green: 3, Blue: 3}, {Red: 4, Green: 4, Blue: 4}}
	if len(withBright.AnsiColors) != len(wantWithBright) {
		t.Fatalf("with bright len = %d", len(withBright.AnsiColors))
	}
	for index := range wantWithBright {
		if withBright.AnsiColors[index] != wantWithBright[index] {
			t.Errorf("AnsiColors[%d] = %v, want %v", index, withBright.AnsiColors[index], wantWithBright[index])
		}
	}
	// The constructor copies its inputs.
	normal[0] = colorpkg.ColorTriplet{Red: 9, Green: 9, Blue: 9}
	bright[0] = colorpkg.ColorTriplet{Red: 9, Green: 9, Blue: 9}
	if theme.AnsiColors[0] != (colorpkg.ColorTriplet{Red: 1, Green: 1, Blue: 1}) {
		t.Errorf("theme aliased normal slice")
	}
	if withBright.AnsiColors[2] != (colorpkg.ColorTriplet{Red: 3, Green: 3, Blue: 3}) {
		t.Errorf("theme aliased bright slice")
	}
}

func TestParseRGBHex(t *testing.T) {
	valid := []struct {
		input string
		want  colorpkg.ColorTriplet
	}{
		{"aabbcc", colorpkg.ColorTriplet{Red: 0xAA, Green: 0xBB, Blue: 0xCC}},
		{"AABBCC", colorpkg.ColorTriplet{Red: 0xAA, Green: 0xBB, Blue: 0xCC}},
		{"000000", colorpkg.ColorTriplet{Red: 0, Green: 0, Blue: 0}},
		{"ffffff", colorpkg.ColorTriplet{Red: 255, Green: 255, Blue: 255}},
		{"102030", colorpkg.ColorTriplet{Red: 0x10, Green: 0x20, Blue: 0x30}},
	}
	for _, tt := range valid {
		got, err := colorpkg.ParseRGBHex(tt.input)
		if err != nil {
			t.Errorf("ParseRGBHex(%q) error = %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseRGBHex(%q) = %v, want %v", tt.input, got, tt.want)
		}
		alias, err := colorpkg.ParseRgbHex(tt.input)
		if err != nil || alias != tt.want {
			t.Errorf("ParseRgbHex(%q) = %v, %v; want %v", tt.input, alias, err, tt.want)
		}
	}
	invalid := []struct {
		input   string
		message string
	}{
		{"aabbc", "must be 6 characters"},
		{"aabbccd", "must be 6 characters"},
		{"#aabbcc", "must be 6 characters"},
		{"", "must be 6 characters"},
		{"zzzzzz", "invalid literal for int() with base 16: 'zz'"},
		{"aabbcg", "invalid literal for int() with base 16: 'cg'"},
	}
	for _, tt := range invalid {
		if got, err := colorpkg.ParseRGBHex(tt.input); err == nil {
			t.Errorf("ParseRGBHex(%q) = %v, want error", tt.input, got)
		} else if err.Error() != tt.message {
			t.Errorf("ParseRGBHex(%q) error = %q, want %q", tt.input, err.Error(), tt.message)
		}
	}
}

func TestEnumUnknownValues(t *testing.T) {
	system := colorpkg.ColorSystem(99)
	if got := system.Name(); got != "" {
		t.Errorf("ColorSystem(99).Name() = %q, want empty", got)
	}
	if got := system.Repr(); got != "ColorSystem(99)" {
		t.Errorf("ColorSystem(99).Repr() = %q", got)
	}
	if got := system.String(); got != "ColorSystem(99)" {
		t.Errorf("ColorSystem(99).String() = %q", got)
	}
	colorType := colorpkg.ColorType(9)
	if got := colorType.Name(); got != "" {
		t.Errorf("ColorType(9).Name() = %q, want empty", got)
	}
	if got := colorType.Repr(); got != "ColorType(9)" {
		t.Errorf("ColorType(9).Repr() = %q", got)
	}
	if got := colorType.String(); got != "9" {
		t.Errorf("ColorType(9).String() = %q, want \"9\"", got)
	}
}

func TestParseDecimalInt(t *testing.T) {
	tests := []struct {
		input    string
		value    int
		overflow bool
		ok       bool
	}{
		{"0", 0, false, true},
		{"1", 1, false, true},
		{" 255 ", 255, false, true},
		{"001", 1, false, true},
		{"1_0", 10, false, true},
		{"1_000_000", 1000000, false, true},
		{"000000000000000000000000255", 255, false, true},
		{"9999999999", 0, true, true},
		{"99999999999999999999", 0, true, true},
		{"", 0, false, false},
		{"   ", 0, false, false},
		{"_1", 0, false, false},
		{"1_", 0, false, false},
		{"1__0", 0, false, false},
		{"1 2", 0, false, false},
		{"a", 0, false, false},
	}
	for _, tt := range tests {
		value, overflow, ok := colorpkg.ColorParseDecimalInt(tt.input)
		if ok != tt.ok || overflow != tt.overflow {
			t.Errorf("colorParseDecimalInt(%q) = (%d, overflow=%v, ok=%v), want (overflow=%v, ok=%v)",
				tt.input, value, overflow, ok, tt.overflow, tt.ok)
			continue
		}
		if ok && !overflow && value != tt.value {
			t.Errorf("colorParseDecimalInt(%q) value = %d, want %d", tt.input, value, tt.value)
		}
	}
}

const colorOracleNames = `black=0 red=1 green=2 yellow=3 blue=4 magenta=5 cyan=6 white=7 bright_black=8 bright_red=9 bright_green=10 bright_yellow=11 bright_blue=12 bright_magenta=13 bright_cyan=14 bright_white=15 grey0=16 gray0=16 navy_blue=17 dark_blue=18 blue3=20 blue1=21 dark_green=22 deep_sky_blue4=25 dodger_blue3=26 dodger_blue2=27 green4=28 spring_green4=29 turquoise4=30 deep_sky_blue3=32 dodger_blue1=33 green3=40 spring_green3=41 dark_cyan=36 light_sea_green=37 deep_sky_blue2=38 deep_sky_blue1=39 spring_green2=47 cyan3=43 dark_turquoise=44 turquoise2=45 green1=46 spring_green1=48 medium_spring_green=49 cyan2=50 cyan1=51 dark_red=88 deep_pink4=125 purple4=55 purple3=56 blue_violet=57 orange4=94 grey37=59 gray37=59 medium_purple4=60 slate_blue3=62 royal_blue1=63 chartreuse4=64 dark_sea_green4=71 pale_turquoise4=66 steel_blue=67 steel_blue3=68 cornflower_blue=69 chartreuse3=76 cadet_blue=73 sky_blue3=74 steel_blue1=81 pale_green3=114 sea_green3=78 aquamarine3=79 medium_turquoise=80 chartreuse2=112 sea_green2=83 sea_green1=85 aquamarine1=122 dark_slate_gray2=87 dark_magenta=91 dark_violet=128 purple=129 light_pink4=95 plum4=96 medium_purple3=98 slate_blue1=99 yellow4=106 wheat4=101 grey53=102 gray53=102 light_slate_grey=103 light_slate_gray=103 medium_purple=104 light_slate_blue=105 dark_olive_green3=149 dark_sea_green=108 light_sky_blue3=110 sky_blue2=111 dark_sea_green3=150 dark_slate_gray3=116 sky_blue1=117 chartreuse1=118 light_green=120 pale_green1=156 dark_slate_gray1=123 red3=160 medium_violet_red=126 magenta3=164 dark_orange3=166 indian_red=167 hot_pink3=168 medium_orchid3=133 medium_orchid=134 medium_purple2=140 dark_goldenrod=136 light_salmon3=173 rosy_brown=138 grey63=139 gray63=139 medium_purple1=141 gold3=178 dark_khaki=143 navajo_white3=144 grey69=145 gray69=145 light_steel_blue3=146 light_steel_blue=147 yellow3=184 dark_sea_green2=157 light_cyan3=152 light_sky_blue1=153 green_yellow=154 dark_olive_green2=155 dark_sea_green1=193 pale_turquoise1=159 deep_pink3=162 magenta2=200 hot_pink2=169 orchid=170 medium_orchid1=207 orange3=172 light_pink3=174 pink3=175 plum3=176 violet=177 light_goldenrod3=179 tan=180 misty_rose3=181 thistle3=182 plum2=183 khaki3=185 light_goldenrod2=222 light_yellow3=187 grey84=188 gray84=188 light_steel_blue1=189 yellow2=190 dark_olive_green1=192 honeydew2=194 light_cyan1=195 red1=196 deep_pink2=197 deep_pink1=199 magenta1=201 orange_red1=202 indian_red1=204 hot_pink=206 dark_orange=208 salmon1=209 light_coral=210 pale_violet_red1=211 orchid2=212 orchid1=213 orange1=214 sandy_brown=215 light_salmon1=216 light_pink1=217 pink1=218 plum1=219 gold1=220 navajo_white1=223 misty_rose1=224 thistle1=225 yellow1=226 light_goldenrod1=227 khaki1=228 wheat1=229 cornsilk1=230 grey100=231 gray100=231 grey3=232 gray3=232 grey7=233 gray7=233 grey11=234 gray11=234 grey15=235 gray15=235 grey19=236 gray19=236 grey23=237 gray23=237 grey27=238 gray27=238 grey30=239 gray30=239 grey35=240 gray35=240 grey39=241 gray39=241 grey42=242 gray42=242 grey46=243 gray46=243 grey50=244 gray50=244 grey54=245 gray54=245 grey58=246 gray58=246 grey62=247 gray62=247 grey66=248 gray66=248 grey70=249 gray70=249 grey74=250 gray74=250 grey78=251 gray78=251 grey82=252 gray82=252 grey85=253 gray85=253 grey89=254 gray89=254 grey93=255 gray93=255`

const colorOracleANSI = `black|30|40
red|31|41
green|32|42
yellow|33|43
blue|34|44
magenta|35|45
cyan|36|46
white|37|47
bright_black|90|100
bright_red|91|101
bright_green|92|102
bright_yellow|93|103
bright_blue|94|104
bright_magenta|95|105
bright_cyan|96|106
bright_white|97|107
grey0|38;5;16|48;5;16
gray0|38;5;16|48;5;16
navy_blue|38;5;17|48;5;17
dark_blue|38;5;18|48;5;18
blue3|38;5;20|48;5;20
blue1|38;5;21|48;5;21
dark_green|38;5;22|48;5;22
deep_sky_blue4|38;5;25|48;5;25
dodger_blue3|38;5;26|48;5;26
dodger_blue2|38;5;27|48;5;27
green4|38;5;28|48;5;28
spring_green4|38;5;29|48;5;29
turquoise4|38;5;30|48;5;30
deep_sky_blue3|38;5;32|48;5;32
dodger_blue1|38;5;33|48;5;33
green3|38;5;40|48;5;40
spring_green3|38;5;41|48;5;41
dark_cyan|38;5;36|48;5;36
light_sea_green|38;5;37|48;5;37
deep_sky_blue2|38;5;38|48;5;38
deep_sky_blue1|38;5;39|48;5;39
spring_green2|38;5;47|48;5;47
cyan3|38;5;43|48;5;43
dark_turquoise|38;5;44|48;5;44
turquoise2|38;5;45|48;5;45
green1|38;5;46|48;5;46
spring_green1|38;5;48|48;5;48
medium_spring_green|38;5;49|48;5;49
cyan2|38;5;50|48;5;50
cyan1|38;5;51|48;5;51
dark_red|38;5;88|48;5;88
deep_pink4|38;5;125|48;5;125
purple4|38;5;55|48;5;55
purple3|38;5;56|48;5;56
blue_violet|38;5;57|48;5;57
orange4|38;5;94|48;5;94
grey37|38;5;59|48;5;59
gray37|38;5;59|48;5;59
medium_purple4|38;5;60|48;5;60
slate_blue3|38;5;62|48;5;62
royal_blue1|38;5;63|48;5;63
chartreuse4|38;5;64|48;5;64
dark_sea_green4|38;5;71|48;5;71
pale_turquoise4|38;5;66|48;5;66
steel_blue|38;5;67|48;5;67
steel_blue3|38;5;68|48;5;68
cornflower_blue|38;5;69|48;5;69
chartreuse3|38;5;76|48;5;76
cadet_blue|38;5;73|48;5;73
sky_blue3|38;5;74|48;5;74
steel_blue1|38;5;81|48;5;81
pale_green3|38;5;114|48;5;114
sea_green3|38;5;78|48;5;78
aquamarine3|38;5;79|48;5;79
medium_turquoise|38;5;80|48;5;80
chartreuse2|38;5;112|48;5;112
sea_green2|38;5;83|48;5;83
sea_green1|38;5;85|48;5;85
aquamarine1|38;5;122|48;5;122
dark_slate_gray2|38;5;87|48;5;87
dark_magenta|38;5;91|48;5;91
dark_violet|38;5;128|48;5;128
purple|38;5;129|48;5;129
light_pink4|38;5;95|48;5;95
plum4|38;5;96|48;5;96
medium_purple3|38;5;98|48;5;98
slate_blue1|38;5;99|48;5;99
yellow4|38;5;106|48;5;106
wheat4|38;5;101|48;5;101
grey53|38;5;102|48;5;102
gray53|38;5;102|48;5;102
light_slate_grey|38;5;103|48;5;103
light_slate_gray|38;5;103|48;5;103
medium_purple|38;5;104|48;5;104
light_slate_blue|38;5;105|48;5;105
dark_olive_green3|38;5;149|48;5;149
dark_sea_green|38;5;108|48;5;108
light_sky_blue3|38;5;110|48;5;110
sky_blue2|38;5;111|48;5;111
dark_sea_green3|38;5;150|48;5;150
dark_slate_gray3|38;5;116|48;5;116
sky_blue1|38;5;117|48;5;117
chartreuse1|38;5;118|48;5;118
light_green|38;5;120|48;5;120
pale_green1|38;5;156|48;5;156
dark_slate_gray1|38;5;123|48;5;123
red3|38;5;160|48;5;160
medium_violet_red|38;5;126|48;5;126
magenta3|38;5;164|48;5;164
dark_orange3|38;5;166|48;5;166
indian_red|38;5;167|48;5;167
hot_pink3|38;5;168|48;5;168
medium_orchid3|38;5;133|48;5;133
medium_orchid|38;5;134|48;5;134
medium_purple2|38;5;140|48;5;140
dark_goldenrod|38;5;136|48;5;136
light_salmon3|38;5;173|48;5;173
rosy_brown|38;5;138|48;5;138
grey63|38;5;139|48;5;139
gray63|38;5;139|48;5;139
medium_purple1|38;5;141|48;5;141
gold3|38;5;178|48;5;178
dark_khaki|38;5;143|48;5;143
navajo_white3|38;5;144|48;5;144
grey69|38;5;145|48;5;145
gray69|38;5;145|48;5;145
light_steel_blue3|38;5;146|48;5;146
light_steel_blue|38;5;147|48;5;147
yellow3|38;5;184|48;5;184
dark_sea_green2|38;5;157|48;5;157
light_cyan3|38;5;152|48;5;152
light_sky_blue1|38;5;153|48;5;153
green_yellow|38;5;154|48;5;154
dark_olive_green2|38;5;155|48;5;155
dark_sea_green1|38;5;193|48;5;193
pale_turquoise1|38;5;159|48;5;159
deep_pink3|38;5;162|48;5;162
magenta2|38;5;200|48;5;200
hot_pink2|38;5;169|48;5;169
orchid|38;5;170|48;5;170
medium_orchid1|38;5;207|48;5;207
orange3|38;5;172|48;5;172
light_pink3|38;5;174|48;5;174
pink3|38;5;175|48;5;175
plum3|38;5;176|48;5;176
violet|38;5;177|48;5;177
light_goldenrod3|38;5;179|48;5;179
tan|38;5;180|48;5;180
misty_rose3|38;5;181|48;5;181
thistle3|38;5;182|48;5;182
plum2|38;5;183|48;5;183
khaki3|38;5;185|48;5;185
light_goldenrod2|38;5;222|48;5;222
light_yellow3|38;5;187|48;5;187
grey84|38;5;188|48;5;188
gray84|38;5;188|48;5;188
light_steel_blue1|38;5;189|48;5;189
yellow2|38;5;190|48;5;190
dark_olive_green1|38;5;192|48;5;192
honeydew2|38;5;194|48;5;194
light_cyan1|38;5;195|48;5;195
red1|38;5;196|48;5;196
deep_pink2|38;5;197|48;5;197
deep_pink1|38;5;199|48;5;199
magenta1|38;5;201|48;5;201
orange_red1|38;5;202|48;5;202
indian_red1|38;5;204|48;5;204
hot_pink|38;5;206|48;5;206
dark_orange|38;5;208|48;5;208
salmon1|38;5;209|48;5;209
light_coral|38;5;210|48;5;210
pale_violet_red1|38;5;211|48;5;211
orchid2|38;5;212|48;5;212
orchid1|38;5;213|48;5;213
orange1|38;5;214|48;5;214
sandy_brown|38;5;215|48;5;215
light_salmon1|38;5;216|48;5;216
light_pink1|38;5;217|48;5;217
pink1|38;5;218|48;5;218
plum1|38;5;219|48;5;219
gold1|38;5;220|48;5;220
navajo_white1|38;5;223|48;5;223
misty_rose1|38;5;224|48;5;224
thistle1|38;5;225|48;5;225
yellow1|38;5;226|48;5;226
light_goldenrod1|38;5;227|48;5;227
khaki1|38;5;228|48;5;228
wheat1|38;5;229|48;5;229
cornsilk1|38;5;230|48;5;230
grey100|38;5;231|48;5;231
gray100|38;5;231|48;5;231
grey3|38;5;232|48;5;232
gray3|38;5;232|48;5;232
grey7|38;5;233|48;5;233
gray7|38;5;233|48;5;233
grey11|38;5;234|48;5;234
gray11|38;5;234|48;5;234
grey15|38;5;235|48;5;235
gray15|38;5;235|48;5;235
grey19|38;5;236|48;5;236
gray19|38;5;236|48;5;236
grey23|38;5;237|48;5;237
gray23|38;5;237|48;5;237
grey27|38;5;238|48;5;238
gray27|38;5;238|48;5;238
grey30|38;5;239|48;5;239
gray30|38;5;239|48;5;239
grey35|38;5;240|48;5;240
gray35|38;5;240|48;5;240
grey39|38;5;241|48;5;241
gray39|38;5;241|48;5;241
grey42|38;5;242|48;5;242
gray42|38;5;242|48;5;242
grey46|38;5;243|48;5;243
gray46|38;5;243|48;5;243
grey50|38;5;244|48;5;244
gray50|38;5;244|48;5;244
grey54|38;5;245|48;5;245
gray54|38;5;245|48;5;245
grey58|38;5;246|48;5;246
gray58|38;5;246|48;5;246
grey62|38;5;247|48;5;247
gray62|38;5;247|48;5;247
grey66|38;5;248|48;5;248
gray66|38;5;248|48;5;248
grey70|38;5;249|48;5;249
gray70|38;5;249|48;5;249
grey74|38;5;250|48;5;250
gray74|38;5;250|48;5;250
grey78|38;5;251|48;5;251
gray78|38;5;251|48;5;251
grey82|38;5;252|48;5;252
gray82|38;5;252|48;5;252
grey85|38;5;253|48;5;253
gray85|38;5;253|48;5;253
grey89|38;5;254|48;5;254
gray89|38;5;254|48;5;254
grey93|38;5;255|48;5;255
gray93|38;5;255|48;5;255`

const colorOracleTruecolor = `black|0,0,0
red|128,0,0
green|0,128,0
yellow|128,128,0
blue|0,0,128
magenta|128,0,128
cyan|0,128,128
white|192,192,192
bright_black|128,128,128
bright_red|255,0,0
bright_green|0,255,0
bright_yellow|255,255,0
bright_blue|0,0,255
bright_magenta|255,0,255
bright_cyan|0,255,255
bright_white|255,255,255
grey0|0,0,0
gray0|0,0,0
navy_blue|0,0,95
dark_blue|0,0,135
blue3|0,0,215
blue1|0,0,255
dark_green|0,95,0
deep_sky_blue4|0,95,175
dodger_blue3|0,95,215
dodger_blue2|0,95,255
green4|0,135,0
spring_green4|0,135,95
turquoise4|0,135,135
deep_sky_blue3|0,135,215
dodger_blue1|0,135,255
green3|0,215,0
spring_green3|0,215,95
dark_cyan|0,175,135
light_sea_green|0,175,175
deep_sky_blue2|0,175,215
deep_sky_blue1|0,175,255
spring_green2|0,255,95
cyan3|0,215,175
dark_turquoise|0,215,215
turquoise2|0,215,255
green1|0,255,0
spring_green1|0,255,135
medium_spring_green|0,255,175
cyan2|0,255,215
cyan1|0,255,255
dark_red|135,0,0
deep_pink4|175,0,95
purple4|95,0,175
purple3|95,0,215
blue_violet|95,0,255
orange4|135,95,0
grey37|95,95,95
gray37|95,95,95
medium_purple4|95,95,135
slate_blue3|95,95,215
royal_blue1|95,95,255
chartreuse4|95,135,0
dark_sea_green4|95,175,95
pale_turquoise4|95,135,135
steel_blue|95,135,175
steel_blue3|95,135,215
cornflower_blue|95,135,255
chartreuse3|95,215,0
cadet_blue|95,175,175
sky_blue3|95,175,215
steel_blue1|95,215,255
pale_green3|135,215,135
sea_green3|95,215,135
aquamarine3|95,215,175
medium_turquoise|95,215,215
chartreuse2|135,215,0
sea_green2|95,255,95
sea_green1|95,255,175
aquamarine1|135,255,215
dark_slate_gray2|95,255,255
dark_magenta|135,0,175
dark_violet|175,0,215
purple|175,0,255
light_pink4|135,95,95
plum4|135,95,135
medium_purple3|135,95,215
slate_blue1|135,95,255
yellow4|135,175,0
wheat4|135,135,95
grey53|135,135,135
gray53|135,135,135
light_slate_grey|135,135,175
light_slate_gray|135,135,175
medium_purple|135,135,215
light_slate_blue|135,135,255
dark_olive_green3|175,215,95
dark_sea_green|135,175,135
light_sky_blue3|135,175,215
sky_blue2|135,175,255
dark_sea_green3|175,215,135
dark_slate_gray3|135,215,215
sky_blue1|135,215,255
chartreuse1|135,255,0
light_green|135,255,135
pale_green1|175,255,135
dark_slate_gray1|135,255,255
red3|215,0,0
medium_violet_red|175,0,135
magenta3|215,0,215
dark_orange3|215,95,0
indian_red|215,95,95
hot_pink3|215,95,135
medium_orchid3|175,95,175
medium_orchid|175,95,215
medium_purple2|175,135,215
dark_goldenrod|175,135,0
light_salmon3|215,135,95
rosy_brown|175,135,135
grey63|175,135,175
gray63|175,135,175
medium_purple1|175,135,255
gold3|215,175,0
dark_khaki|175,175,95
navajo_white3|175,175,135
grey69|175,175,175
gray69|175,175,175
light_steel_blue3|175,175,215
light_steel_blue|175,175,255
yellow3|215,215,0
dark_sea_green2|175,255,175
light_cyan3|175,215,215
light_sky_blue1|175,215,255
green_yellow|175,255,0
dark_olive_green2|175,255,95
dark_sea_green1|215,255,175
pale_turquoise1|175,255,255
deep_pink3|215,0,135
magenta2|255,0,215
hot_pink2|215,95,175
orchid|215,95,215
medium_orchid1|255,95,255
orange3|215,135,0
light_pink3|215,135,135
pink3|215,135,175
plum3|215,135,215
violet|215,135,255
light_goldenrod3|215,175,95
tan|215,175,135
misty_rose3|215,175,175
thistle3|215,175,215
plum2|215,175,255
khaki3|215,215,95
light_goldenrod2|255,215,135
light_yellow3|215,215,175
grey84|215,215,215
gray84|215,215,215
light_steel_blue1|215,215,255
yellow2|215,255,0
dark_olive_green1|215,255,135
honeydew2|215,255,215
light_cyan1|215,255,255
red1|255,0,0
deep_pink2|255,0,95
deep_pink1|255,0,175
magenta1|255,0,255
orange_red1|255,95,0
indian_red1|255,95,135
hot_pink|255,95,215
dark_orange|255,135,0
salmon1|255,135,95
light_coral|255,135,135
pale_violet_red1|255,135,175
orchid2|255,135,215
orchid1|255,135,255
orange1|255,175,0
sandy_brown|255,175,95
light_salmon1|255,175,135
light_pink1|255,175,175
pink1|255,175,215
plum1|255,175,255
gold1|255,215,0
navajo_white1|255,215,175
misty_rose1|255,215,215
thistle1|255,215,255
yellow1|255,255,0
light_goldenrod1|255,255,95
khaki1|255,255,135
wheat1|255,255,175
cornsilk1|255,255,215
grey100|255,255,255
gray100|255,255,255
grey3|8,8,8
gray3|8,8,8
grey7|18,18,18
gray7|18,18,18
grey11|28,28,28
gray11|28,28,28
grey15|38,38,38
gray15|38,38,38
grey19|48,48,48
gray19|48,48,48
grey23|58,58,58
gray23|58,58,58
grey27|68,68,68
gray27|68,68,68
grey30|78,78,78
gray30|78,78,78
grey35|88,88,88
gray35|88,88,88
grey39|98,98,98
gray39|98,98,98
grey42|108,108,108
gray42|108,108,108
grey46|118,118,118
gray46|118,118,118
grey50|128,128,128
gray50|128,128,128
grey54|138,138,138
gray54|138,138,138
grey58|148,148,148
gray58|148,148,148
grey62|158,158,158
gray62|158,158,158
grey66|168,168,168
gray66|168,168,168
grey70|178,178,178
gray70|178,178,178
grey74|188,188,188
gray74|188,188,188
grey78|198,198,198
gray78|198,198,198
grey82|208,208,208
gray82|208,208,208
grey85|218,218,218
gray85|218,218,218
grey89|228,228,228
gray89|228,228,228
grey93|238,238,238
gray93|238,238,238`

const colorOracleDowngradeNames = `black|1:0|4:0
red|1:1|4:1
green|1:2|4:2
yellow|1:3|4:3
blue|1:4|4:4
magenta|1:5|4:5
cyan|1:6|4:6
white|1:7|4:7
bright_black|1:8|4:8
bright_red|1:9|4:9
bright_green|1:10|4:10
bright_yellow|1:11|4:11
bright_blue|1:12|4:12
bright_magenta|1:13|4:13
bright_cyan|1:14|4:14
bright_white|1:15|4:15
grey0|1:0|4:0
gray0|1:0|4:0
navy_blue|1:4|4:0
dark_blue|1:4|4:4
blue3|1:4|4:4
blue1|1:4|4:4
dark_green|1:2|4:2
deep_sky_blue4|1:6|4:4
dodger_blue3|1:12|4:4
dodger_blue2|1:12|4:12
green4|1:2|4:2
spring_green4|1:6|4:2
turquoise4|1:6|4:6
deep_sky_blue3|1:6|4:6
dodger_blue1|1:12|4:12
green3|1:2|4:10
spring_green3|1:10|4:10
dark_cyan|1:6|4:6
light_sea_green|1:6|4:6
deep_sky_blue2|1:6|4:6
deep_sky_blue1|1:6|4:6
spring_green2|1:10|4:10
cyan3|1:6|4:14
dark_turquoise|1:6|4:14
turquoise2|1:14|4:14
green1|1:2|4:10
spring_green1|1:10|4:14
medium_spring_green|1:6|4:14
cyan2|1:14|4:14
cyan1|1:14|4:14
dark_red|1:1|4:1
deep_pink4|1:5|4:13
purple4|1:5|4:5
purple3|1:5|4:5
blue_violet|1:12|4:5
orange4|1:3|4:3
grey37|1:8|4:8
gray37|1:8|4:8
medium_purple4|1:8|4:8
slate_blue3|1:12|4:12
royal_blue1|1:12|4:12
chartreuse4|1:3|4:2
dark_sea_green4|1:10|4:8
pale_turquoise4|1:8|4:8
steel_blue|1:7|4:6
steel_blue3|1:12|4:6
cornflower_blue|1:12|4:12
chartreuse3|1:10|4:10
cadet_blue|1:7|4:14
sky_blue3|1:7|4:6
steel_blue1|1:14|4:14
pale_green3|1:7|4:14
sea_green3|1:10|4:14
aquamarine3|1:7|4:14
medium_turquoise|1:14|4:14
chartreuse2|1:10|4:3
sea_green2|1:10|4:14
sea_green1|1:14|4:14
aquamarine1|1:14|4:14
dark_slate_gray2|1:14|4:14
dark_magenta|1:5|4:5
dark_violet|1:5|4:13
purple|1:5|4:13
light_pink4|1:8|4:8
plum4|1:8|4:8
medium_purple3|1:12|4:12
slate_blue1|1:12|4:12
yellow4|1:3|4:3
wheat4|1:8|4:8
grey53|1:7|4:8
gray53|1:7|4:8
light_slate_grey|1:7|4:8
light_slate_gray|1:7|4:8
medium_purple|1:7|4:6
light_slate_blue|1:12|4:12
dark_olive_green3|1:7|4:11
dark_sea_green|1:7|4:8
light_sky_blue3|1:7|4:14
sky_blue2|1:7|4:14
dark_sea_green3|1:7|4:7
dark_slate_gray3|1:7|4:14
sky_blue1|1:14|4:14
chartreuse1|1:10|4:10
light_green|1:10|4:14
pale_green1|1:11|4:11
dark_slate_gray1|1:14|4:14
red3|1:1|4:1
medium_violet_red|1:5|4:13
magenta3|1:5|4:13
dark_orange3|1:3|4:3
indian_red|1:9|4:9
hot_pink3|1:9|4:9
medium_orchid3|1:7|4:8
medium_orchid|1:13|4:8
medium_purple2|1:7|4:7
dark_goldenrod|1:3|4:3
light_salmon3|1:9|4:9
rosy_brown|1:7|4:8
grey63|1:7|4:8
gray63|1:7|4:8
medium_purple1|1:7|4:7
gold3|1:3|4:3
dark_khaki|1:7|4:8
navajo_white3|1:7|4:7
grey69|1:7|4:7
gray69|1:7|4:7
light_steel_blue3|1:7|4:7
light_steel_blue|1:7|4:7
yellow3|1:11|4:3
dark_sea_green2|1:7|4:7
light_cyan3|1:7|4:7
light_sky_blue1|1:15|4:7
green_yellow|1:11|4:3
dark_olive_green2|1:11|4:11
dark_sea_green1|1:15|4:11
pale_turquoise1|1:15|4:15
deep_pink3|1:5|4:13
magenta2|1:5|4:13
hot_pink2|1:13|4:9
orchid|1:13|4:9
medium_orchid1|1:13|4:7
orange3|1:3|4:3
light_pink3|1:7|4:9
pink3|1:7|4:7
plum3|1:7|4:7
violet|1:13|4:7
light_goldenrod3|1:7|4:3
tan|1:7|4:7
misty_rose3|1:7|4:7
thistle3|1:7|4:7
plum2|1:7|4:7
khaki3|1:11|4:11
light_goldenrod2|1:11|4:11
light_yellow3|1:7|4:7
grey84|1:15|4:7
gray84|1:15|4:7
light_steel_blue1|1:15|4:15
yellow2|1:11|4:3
dark_olive_green1|1:11|4:11
honeydew2|1:15|4:15
light_cyan1|1:15|4:15
red1|1:1|4:1
deep_pink2|1:9|4:1
deep_pink1|1:5|4:13
magenta1|1:13|4:13
orange_red1|1:9|4:9
indian_red1|1:9|4:9
hot_pink|1:13|4:9
dark_orange|1:9|4:3
salmon1|1:9|4:9
light_coral|1:9|4:9
pale_violet_red1|1:13|4:7
orchid2|1:13|4:7
orchid1|1:13|4:7
orange1|1:11|4:3
sandy_brown|1:11|4:11
light_salmon1|1:7|4:11
light_pink1|1:7|4:7
pink1|1:7|4:7
plum1|1:15|4:7
gold1|1:11|4:3
navajo_white1|1:15|4:11
misty_rose1|1:15|4:15
thistle1|1:15|4:15
yellow1|1:11|4:3
light_goldenrod1|1:11|4:11
khaki1|1:11|4:11
wheat1|1:15|4:11
cornsilk1|1:15|4:15
grey100|1:15|4:15
gray100|1:15|4:15
grey3|1:0|4:0
gray3|1:0|4:0
grey7|1:0|4:0
gray7|1:0|4:0
grey11|1:0|4:0
gray11|1:0|4:0
grey15|1:0|4:0
gray15|1:0|4:0
grey19|1:8|4:0
gray19|1:8|4:0
grey23|1:8|4:0
gray23|1:8|4:0
grey27|1:8|4:8
gray27|1:8|4:8
grey30|1:8|4:8
gray30|1:8|4:8
grey35|1:8|4:8
gray35|1:8|4:8
grey39|1:8|4:8
gray39|1:8|4:8
grey42|1:8|4:8
gray42|1:8|4:8
grey46|1:8|4:8
gray46|1:8|4:8
grey50|1:7|4:8
gray50|1:7|4:8
grey54|1:7|4:8
gray54|1:7|4:8
grey58|1:7|4:8
gray58|1:7|4:8
grey62|1:7|4:8
gray62|1:7|4:8
grey66|1:7|4:7
gray66|1:7|4:7
grey70|1:7|4:7
gray70|1:7|4:7
grey74|1:7|4:7
gray74|1:7|4:7
grey78|1:7|4:7
gray78|1:7|4:7
grey82|1:7|4:7
gray82|1:7|4:7
grey85|1:15|4:7
gray85|1:15|4:7
grey89|1:15|4:15
gray89|1:15|4:15
grey93|1:15|4:15
gray93|1:15|4:15`

const colorOracleDowngradeColors = `0|0|0|0
1|1|1|1
2|2|2|2
3|3|3|3
4|4|4|4
5|5|5|5
6|6|6|6
7|7|7|7
8|8|8|8
9|9|9|9
10|10|10|10
11|11|11|11
12|12|12|12
13|13|13|13
14|14|14|14
15|15|15|15
16|0|0|16
17|4|0|17
18|4|4|18
19|4|4|19
20|4|4|20
21|4|4|21
22|2|2|22
23|8|8|23
24|8|4|24
25|6|4|25
26|12|4|26
27|12|12|27
28|2|2|28
29|6|2|29
30|6|6|30
31|6|6|31
32|6|6|32
33|12|12|33
34|2|2|34
35|6|2|35
36|6|6|36
37|6|6|37
38|6|6|38
39|6|6|39
40|2|10|40
41|10|10|41
42|6|14|42
43|6|14|43
44|6|14|44
45|14|14|45
46|2|10|46
47|10|10|47
48|10|14|48
49|6|14|49
50|14|14|50
51|14|14|51
52|1|0|52
53|5|5|53
54|5|5|54
55|5|5|55
56|5|5|56
57|12|5|57
58|3|2|58
59|8|8|59
60|8|8|60
61|12|8|61
62|12|12|62
63|12|12|63
64|3|2|64
65|8|8|65
66|8|8|66
67|7|6|67
68|12|6|68
69|12|12|69
70|2|2|70
71|10|8|71
72|7|8|72
73|7|14|73
74|7|6|74
75|14|6|75
76|10|10|76
77|10|10|77
78|10|14|78
79|7|14|79
80|14|14|80
81|14|14|81
82|10|10|82
83|10|14|83
84|10|14|84
85|14|14|85
86|14|14|86
87|14|14|87
88|1|1|88
89|5|5|89
90|5|5|90
91|5|5|91
92|5|5|92
93|5|13|93
94|3|3|94
95|8|8|95
96|8|8|96
97|12|8|97
98|12|12|98
99|12|12|99
100|3|3|100
101|8|8|101
102|7|8|102
103|7|8|103
104|7|6|104
105|12|12|105
106|3|3|106
107|7|8|107
108|7|8|108
109|7|14|109
110|7|14|110
111|7|14|111
112|10|3|112
113|10|14|113
114|7|14|114
115|7|14|115
116|7|14|116
117|14|14|117
118|10|10|118
119|10|14|119
120|10|14|120
121|14|14|121
122|14|14|122
123|14|14|123
124|1|1|124
125|5|13|125
126|5|13|126
127|5|13|127
128|5|13|128
129|5|13|129
130|3|3|130
131|9|9|131
132|9|8|132
133|7|8|133
134|13|8|134
135|13|12|135
136|3|3|136
137|7|8|137
138|7|8|138
139|7|8|139
140|7|7|140
141|7|7|141
142|3|3|142
143|7|8|143
144|7|7|144
145|7|7|145
146|7|7|146
147|7|7|147
148|11|3|148
149|7|11|149
150|7|7|150
151|7|7|151
152|7|7|152
153|15|7|153
154|11|3|154
155|11|11|155
156|11|11|156
157|7|7|157
158|15|7|158
159|15|15|159
160|1|1|160
161|5|1|161
162|5|13|162
163|5|13|163
164|5|13|164
165|5|13|165
166|3|3|166
167|9|9|167
168|9|9|168
169|13|9|169
170|13|9|170
171|13|7|171
172|3|3|172
173|9|9|173
174|7|9|174
175|7|7|175
176|7|7|176
177|13|7|177
178|3|3|178
179|7|3|179
180|7|7|180
181|7|7|181
182|7|7|182
183|7|7|183
184|11|3|184
185|11|11|185
186|11|11|186
187|7|7|187
188|15|7|188
189|15|15|189
190|11|3|190
191|11|11|191
192|11|11|192
193|15|11|193
194|15|15|194
195|15|15|195
196|1|1|196
197|9|1|197
198|5|13|198
199|5|13|199
200|5|13|200
201|13|13|201
202|9|9|202
203|9|9|203
204|9|9|204
205|13|9|205
206|13|9|206
207|13|7|207
208|9|3|208
209|9|9|209
210|9|9|210
211|13|7|211
212|13|7|212
213|13|7|213
214|11|3|214
215|11|11|215
216|7|11|216
217|7|7|217
218|7|7|218
219|15|7|219
220|11|3|220
221|11|11|221
222|11|11|222
223|15|11|223
224|15|15|224
225|15|15|225
226|11|3|226
227|11|11|227
228|11|11|228
229|15|11|229
230|15|15|230
231|15|15|231
232|0|0|232
233|0|0|233
234|0|0|234
235|0|0|235
236|8|0|236
237|8|0|237
238|8|8|238
239|8|8|239
240|8|8|240
241|8|8|241
242|8|8|242
243|8|8|243
244|7|8|244
245|7|8|245
246|7|8|246
247|7|8|247
248|7|7|248
249|7|7|249
250|7|7|250
251|7|7|251
252|7|7|252
253|15|7|253
254|15|15|254
255|15|15|255`

const colorOracleRGB = `0,0,0|16|0|0
255,255,255|231|15|15
255,0,0|196|1|1
0,255,0|46|2|10
0,0,255|21|4|4
128,128,128|244|7|8
64,63,83|238|8|8
12,12,12|232|0|0
41,41,41|235|0|0
1,22,39|16|0|0
170,85,0|130|3|3
85,85,85|239|8|8
17,17,17|233|0|0
34,34,34|234|0|0
51,51,51|236|8|0
68,68,68|238|8|8
102,102,102|241|8|8
119,119,119|243|8|8
136,136,136|244|7|8
153,153,153|246|7|8
170,170,170|248|7|7
187,187,187|249|7|7
204,204,204|251|7|7
221,221,221|253|15|7
238,238,238|254|15|15
252,97,46|202|9|9
110,244,77|83|10|10
196,48,84|167|9|9
174,83,245|135|13|12
118,47,23|88|3|1
219,50,117|168|9|9
89,60,80|59|8|8
243,163,137|216|7|7
53,37,15|52|0|0
2,18,5|16|0|0
56,61,41|58|8|0
240,217,116|222|11|11
195,102,215|170|13|8
22,35,16|16|0|0
84,7,24|52|0|0
153,95,243|99|12|12
238,53,45|202|9|9
20,11,252|21|4|4
0,230,236|45|14|14
203,73,33|166|3|9
192,231,198|152|7|7
47,97,7|22|8|2
217,46,95|161|9|9
193,105,4|130|3|3
163,70,140|132|5|5
105,92,68|59|8|8
119,105,200|98|12|12
171,45,127|126|5|5
173,140,241|141|7|7
234,189,124|180|7|11
140,135,37|100|3|3
219,225,161|187|7|11
208,124,180|175|7|7
64,141,39|64|2|2
42,162,36|34|2|2
220,29,36|160|1|1
78,106,231|62|12|12
125,95,101|242|8|8
169,110,71|131|3|8
188,224,75|149|11|11
131,137,44|100|3|8
103,209,81|77|10|10
33,165,161|37|6|6
68,24,56|53|8|0
94,183,249|75|14|14
101,1,96|53|5|5
39,1,241|21|4|4
252,151,59|209|9|3
80,80,131|60|8|8
212,234,201|188|15|7
230,4,193|163|5|13
156,33,16|124|1|1
146,183,130|108|7|8
251,182,249|219|15|7
66,251,192|85|14|14
238,245,162|229|11|11
32,137,160|31|6|6
159,71,147|132|5|5
235,194,221|182|15|7
165,84,42|130|3|9
212,209,247|189|15|7
245,132,207|212|13|7
216,159,134|180|7|7
115,248,20|118|10|10
151,137,174|103|7|8
159,254,221|158|14|14
39,18,171|19|4|4
230,189,3|178|11|3
19,127,213|32|6|6
168,13,184|127|5|13
106,111,125|242|8|8
187,151,120|138|7|8
243,32,145|198|9|9
115,45,175|91|5|5
88,165,217|74|7|6
63,190,119|72|6|8
161,41,128|126|5|5
242,83,140|204|9|9
238,25,56|197|9|1
249,88,52|203|9|9
172,176,45|142|7|3
184,72,137|132|9|9
124,23,62|89|1|1
203,141,4|172|3|3
128,39,85|89|8|5
108,192,149|72|7|14
42,123,124|30|8|8
243,209,131|222|11|11
111,76,126|60|8|8
24,142,107|29|6|8
160,208,235|152|7|7
233,221,163|187|11|11
254,118,104|209|9|9
101,76,148|60|8|8
251,120,80|209|9|9
58,110,8|58|8|2
242,251,130|228|11|11
232,149,80|173|9|3
160,73,245|135|12|5
104,242,74|83|10|10
141,254,137|120|10|14
146,154,145|246|7|8
108,64,114|59|8|8
202,18,26|160|1|1
155,18,49|89|1|1
180,80,6|130|3|1
105,217,186|79|14|14
156,105,4|130|3|3
147,230,78|113|10|3
143,28,192|91|5|5
249,52,194|205|13|9
191,23,139|126|5|13
40,14,227|20|4|4
63,108,138|60|8|8
191,165,3|142|3|3
220,232,73|185|11|11
9,5,70|17|0|0
22,40,5|16|0|0
99,184,208|74|7|14
142,120,47|100|3|8
104,108,145|60|8|8
139,223,69|113|10|3
43,210,137|42|6|14
133,230,246|117|14|14
153,194,56|107|10|3
161,28,240|129|5|13
167,29,73|125|1|1
251,26,2|196|1|1
153,36,76|89|1|1
60,253,154|84|10|14
3,88,90|23|8|8
54,171,22|70|2|2
227,65,121|168|9|9
154,32,222|92|5|5
224,253,223|194|15|15
161,64,6|130|3|1
204,2,201|164|5|13
76,229,13|76|10|10
0,172,102|35|6|2
193,82,5|130|3|9
23,9,112|17|4|0
83,51,191|61|12|5
206,208,7|184|11|3
218,74,187|169|13|9
172,166,125|144|7|8
242,121,126|210|9|9
199,36,195|164|5|13
233,126,199|176|13|7
131,113,147|244|8|8
173,67,252|135|13|5`

const colorOracleMatch = `0,0,0|0|0|0
255,255,255|15|15|15
255,0,0|1|1|9
0,255,0|2|10|10
0,0,255|4|4|12
128,128,128|7|8|8
64,63,83|8|8|238
12,12,12|0|0|232
41,41,41|0|0|235
1,22,39|0|0|233
170,85,0|3|3|130
85,85,85|8|8|240
17,17,17|0|0|233
34,34,34|0|0|235
51,51,51|8|0|236
68,68,68|8|8|238
102,102,102|8|8|241
119,119,119|8|8|243
136,136,136|7|8|102
153,153,153|7|8|246
170,170,170|7|7|248
187,187,187|7|7|250
204,204,204|7|7|252
221,221,221|15|7|253
238,238,238|15|15|255
252,97,46|9|9|202
110,244,77|10|10|83
196,48,84|9|9|167
174,83,245|13|12|135
118,47,23|3|1|1
219,50,117|9|9|168
89,60,80|8|8|239
243,163,137|7|7|216
53,37,15|0|0|235
2,18,5|0|0|232
56,61,41|8|0|237
240,217,116|11|11|222
195,102,215|13|8|134
22,35,16|0|0|234
84,7,24|0|0|52
153,95,243|12|12|99
238,53,45|9|9|202
20,11,252|4|4|12
0,230,236|14|14|45
203,73,33|3|9|166
192,231,198|7|7|152
47,97,7|8|2|22
217,46,95|9|9|161
193,105,4|3|3|130
163,70,140|5|5|132
105,92,68|8|8|240
119,105,200|12|12|98
171,45,127|5|5|126
173,140,241|7|7|141
234,189,124|7|11|180
140,135,37|3|3|100
219,225,161|7|11|187
208,124,180|7|7|175
64,141,39|2|2|64
42,162,36|2|2|34
220,29,36|1|1|160
78,106,231|12|12|62
125,95,101|8|8|95
169,110,71|3|8|131
188,224,75|11|11|149
131,137,44|3|8|100
103,209,81|10|10|77
33,165,161|6|6|37
68,24,56|8|0|236
94,183,249|14|14|75
101,1,96|5|5|53
39,1,241|4|4|12
252,151,59|9|3|209
80,80,131|8|8|60
212,234,201|15|7|253
230,4,193|5|13|163
156,33,16|1|1|124
146,183,130|7|8|108
251,182,249|15|7|219
66,251,192|14|14|85
238,245,162|11|11|229
32,137,160|6|6|31
159,71,147|5|5|132
235,194,221|15|7|182
165,84,42|3|9|130
212,209,247|15|7|189
245,132,207|13|7|212
216,159,134|7|7|180
115,248,20|10|10|82
151,137,174|7|8|103
159,254,221|14|14|158
39,18,171|4|4|19
230,189,3|11|3|178
19,127,213|6|6|32
168,13,184|5|13|127
106,111,125|8|8|243
187,151,120|7|8|138
243,32,145|9|9|198
115,45,175|5|5|55
88,165,217|7|6|74
63,190,119|6|8|72
161,41,128|5|5|126
242,83,140|9|9|204
238,25,56|9|1|197
249,88,52|9|9|203
172,176,45|7|3|142
184,72,137|9|9|132
124,23,62|1|1|89
203,141,4|3|3|172
128,39,85|8|5|89
108,192,149|7|14|72
42,123,124|8|8|6
243,209,131|11|11|222
111,76,126|8|8|60
24,142,107|6|8|29
160,208,235|7|7|152
233,221,163|11|11|187
254,118,104|9|9|209
101,76,148|8|8|60
251,120,80|9|9|209
58,110,8|8|2|58
242,251,130|11|11|228
232,149,80|9|3|173
160,73,245|12|5|135
104,242,74|10|10|83
141,254,137|10|14|120
146,154,145|7|8|246
108,64,114|8|8|240
202,18,26|1|1|160
155,18,49|1|1|125
180,80,6|3|1|130
105,217,186|14|14|79
156,105,4|3|3|130
147,230,78|10|3|113
143,28,192|5|5|91
249,52,194|13|9|205
191,23,139|5|13|126
40,14,227|4|4|20
63,108,138|8|8|60
191,165,3|3|3|142
220,232,73|11|11|185
9,5,70|0|0|17
22,40,5|0|0|234
99,184,208|7|14|74
142,120,47|3|8|3
104,108,145|8|8|60
139,223,69|10|3|113
43,210,137|6|14|42
133,230,246|14|14|117
153,194,56|10|3|107
161,28,240|5|13|129
167,29,73|1|1|125
251,26,2|1|1|9
153,36,76|1|1|89
60,253,154|10|14|84
3,88,90|8|8|23
54,171,22|2|2|70
227,65,121|9|9|168
154,32,222|5|5|92
224,253,223|15|15|194
161,64,6|3|1|130
204,2,201|5|13|164
76,229,13|10|10|76
0,172,102|6|2|35
193,82,5|3|9|130
23,9,112|4|0|4
83,51,191|12|5|61
206,208,7|11|3|184
218,74,187|13|9|169
172,166,125|7|8|144
242,121,126|9|9|210
199,36,195|5|13|163
233,126,199|13|7|176
131,113,147|8|8|96
173,67,252|13|5|135`

const colorOracleThemes = `DEFAULT_TERMINAL_THEME|255,255,255|0,0,0|0,0,0;128,0,0;0,128,0;128,128,0;0,0,128;128,0,128;0,128,128;192,192,192;128,128,128;255,0,0;0,255,0;255,255,0;0,0,255;255,0,255;0,255,255;255,255,255|16
MONOKAI|12,12,12|217,217,217|26,26,26;244,0,95;152,224,36;253,151,31;157,101,255;244,0,95;88,209,235;196,197,181;98,94,76;244,0,95;152,224,36;224,213,97;157,101,255;244,0,95;88,209,235;246,246,239|16
DIMMED_MONOKAI|25,25,25|185,188,186|58,61,67;190,63,72;135,154,59;197,166,53;79,118,161;133,92,141;87,143,164;185,188,186;136,137,135;251,0,31;15,114,47;196,112,51;24,109,227;251,0,103;46,112,109;253,255,185|16
NIGHT_OWLISH|255,255,255|64,63,83|1,22,39;211,66,62;42,162,152;218,170,1;72,118,214;64,63,83;8,145,106;122,129,129;122,129,129;247,110,110;73,208,197;218,194,107;92,167,228;105,112,152;0,201,144;152,159,177|16
SVG_EXPORT_THEME|41,41,41|197,200,198|75,78,85;204,85,90;152,168,75;208,179,68;96,138,177;152,114,159;104,160,179;197,200,198;154,155,153;255,38,39;0,130,61;208,132,66;25,132,233;255,44,122;57,130,128;253,253,197|16`

const colorOracleColorANSI = `0|30|40
1|31|41
7|37|47
8|90|100
9|91|101
15|97|107
16|38;5;16|48;5;16
17|38;5;17|48;5;17
100|38;5;100|48;5;100
231|38;5;231|48;5;231
232|38;5;232|48;5;232
255|38;5;255|48;5;255`
