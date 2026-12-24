package rich

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// boxTestOptions builds ConsoleOptions mirroring the upstream test_box.py helper.
func boxTestOptions(legacyWindows bool, encoding string) ConsoleOptions {
	return ConsoleOptions{
		Size:          Size{Width: 80, Height: 25},
		LegacyWindows: legacyWindows,
		MinWidth:      1,
		MaxWidth:      100,
		IsTerminal:    true,
		Encoding:      encoding,
		MaxHeight:     25,
	}
}

// boxAllConstants lists every exported box constant in rich.box.
func boxAllConstants() []struct {
	name string
	box  Box
} {
	return []struct {
		name string
		box  Box
	}{
		{"ASCII", ASCII},
		{"ASCII2", ASCII2},
		{"ASCII_DOUBLE_HEAD", ASCII_DOUBLE_HEAD},
		{"SQUARE", SQUARE},
		{"SQUARE_DOUBLE_HEAD", SQUARE_DOUBLE_HEAD},
		{"MINIMAL", MINIMAL},
		{"MINIMAL_HEAVY_HEAD", MINIMAL_HEAVY_HEAD},
		{"MINIMAL_DOUBLE_HEAD", MINIMAL_DOUBLE_HEAD},
		{"SIMPLE", SIMPLE},
		{"SIMPLE_HEAD", SIMPLE_HEAD},
		{"SIMPLE_HEAVY", SIMPLE_HEAVY},
		{"HORIZONTALS", HORIZONTALS},
		{"ROUNDED", ROUNDED},
		{"HEAVY", HEAVY},
		{"HEAVY_EDGE", HEAVY_EDGE},
		{"HEAVY_HEAD", HEAVY_HEAD},
		{"DOUBLE", DOUBLE},
		{"DOUBLE_EDGE", DOUBLE_EDGE},
		{"MARKDOWN", MARKDOWN},
	}
}

// boxFieldsOf concatenates every character field of a Box in a fixed order so
// its parsed definition can be compared against the Python oracle.
func boxFieldsOf(b Box) string {
	return strings.Join([]string{
		b.TopLeft, b.Top, b.TopDivider, b.TopRight,
		b.HeadLeft, b.HeadVertical, b.HeadRight,
		b.HeadRowLeft, b.HeadRowHorizontal, b.HeadRowCross, b.HeadRowRight,
		b.MidLeft, b.MidVertical, b.MidRight,
		b.RowLeft, b.RowHorizontal, b.RowCross, b.RowRight,
		b.FootRowLeft, b.FootRowHorizontal, b.FootRowCross, b.FootRowRight,
		b.FootLeft, b.FootVertical, b.FootRight,
		b.BottomLeft, b.Bottom, b.BottomDivider, b.BottomRight,
	}, "")
}

func TestBoxString(t *testing.T) {
	want := "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n"
	if got := ASCII.String(); got != want {
		t.Errorf("ASCII.String() = %q, want %q", got, want)
	}
	if got := fmt.Sprint(ASCII); got != want {
		t.Errorf("fmt.Sprint(ASCII) = %q, want %q", got, want)
	}
}

func TestBoxRepr(t *testing.T) {
	if got := ASCII.GoString(); got != "Box(...)" {
		t.Errorf("ASCII.GoString() = %q, want %q", got, "Box(...)")
	}
	if got := ASCII.Repr(); got != "Box(...)" {
		t.Errorf("ASCII.Repr() = %q, want %q", got, "Box(...)")
	}
	if got := fmt.Sprintf("%#v", ASCII); got != "Box(...)" {
		t.Errorf("fmt.Sprintf(%#v, ASCII) = %q, want %q", "#v", got, "Box(...)")
	}
}

func TestBoxGetTopUpstream(t *testing.T) {
	if got, want := HEAVY.GetTop([]int{1, 2}), "┏━┳━━┓"; got != want {
		t.Errorf("HEAVY.GetTop([1, 2]) = %q, want %q", got, want)
	}
}

func TestBoxGetRowUpstream(t *testing.T) {
	if got, want := DOUBLE.GetRow([]int{3, 2, 1}, "head"), "╠═══╬══╬═╣"; got != want {
		t.Errorf("DOUBLE.GetRow([3, 2, 1], head) = %q, want %q", got, want)
	}
	if got, want := ASCII.GetRow([]int{1, 2, 3}, "row"), "|-+--+---|"; got != want {
		t.Errorf("ASCII.GetRow([1, 2, 3], row) = %q, want %q", got, want)
	}
	if got, want := ROUNDED.GetRow([]int{2, 1, 3}, "foot"), "├──┼─┼───┤"; got != want {
		t.Errorf("ROUNDED.GetRow([2, 1, 3], foot) = %q, want %q", got, want)
	}
	mustPanicBoxError(t, ErrBoxInvalidRowLevel, func() {
		ROUNDED.GetRow([]int{1, 2, 3}, "FOO")
	})
}

func TestBoxGetBottomUpstream(t *testing.T) {
	if got, want := HEAVY.GetBottom([]int{1, 2, 3}), "┗━┻━━┻━━━┛"; got != want {
		t.Errorf("HEAVY.GetBottom([1, 2, 3]) = %q, want %q", got, want)
	}
}

func mustPanicBoxError(t *testing.T, want error, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		recovered := recover()
		if recovered == nil {
			t.Fatalf("expected panic with %v, got no panic", want)
		}
		err, ok := recovered.(error)
		if !ok {
			t.Fatalf("panic value %#v is not an error", recovered)
		}
		if !errors.Is(err, want) {
			t.Fatalf("panic error = %v, want %v", err, want)
		}
	}()
	fn()
}

func TestBoxGetRowLevels(t *testing.T) {
	type namedLevel string
	type namedLevelInt int

	tests := []struct {
		name  string
		box   Box
		level any
		want  string
	}{
		{"head string", HEAVY_HEAD, "head", "┡━╇━━┩"},
		{"row string", HEAVY_HEAD, "row", "├─┼──┤"},
		{"mid string", HEAVY_HEAD, "mid", "│ │  │"},
		{"foot string", SIMPLE, "foot", " ──── "},
		{"head constant", HEAVY_HEAD, BoxRowHead, "┡━╇━━┩"},
		{"row constant", HEAVY_HEAD, BoxRowRow, "├─┼──┤"},
		{"mid constant", HEAVY_HEAD, BoxRowMid, "│ │  │"},
		{"foot constant", SIMPLE, BoxRowFoot, " ──── "},
		{"head int constant", HEAVY_HEAD, BoxLevelHead, "┡━╇━━┩"},
		{"row int constant", HEAVY_HEAD, BoxLevelRow, "├─┼──┤"},
		{"mid int constant", HEAVY_HEAD, BoxLevelMid, "│ │  │"},
		{"foot int constant", SIMPLE, BoxLevelFoot, " ──── "},
		{"head literal int", HEAVY_HEAD, 0, "┡━╇━━┩"},
		{"row literal int", HEAVY_HEAD, 1, "├─┼──┤"},
		{"mid literal int", HEAVY_HEAD, 2, "│ │  │"},
		{"foot literal int", SIMPLE, 3, " ──── "},
		{"nil defaults to row", HEAVY_HEAD, nil, "├─┼──┤"},
		{"named string type", HEAVY_HEAD, namedLevel("head"), "┡━╇━━┩"},
		{"named int type", HEAVY_HEAD, namedLevelInt(BoxLevelMid), "│ │  │"},
		{"uint8 level", SIMPLE, uint8(BoxLevelFoot), " ──── "},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.box.GetRow([]int{1, 2}, test.level); got != test.want {
				t.Errorf("GetRow([1, 2], %#v) = %q, want %q", test.level, got, test.want)
			}
		})
	}

	invalidLevels := []any{"FOO", "", "HEAD", "head ", -1, 4, 100, int64(-2), uint8(4), 1.5, struct{}{}, true}
	for _, level := range invalidLevels {
		level := level
		t.Run(fmt.Sprintf("invalid %#v", level), func(t *testing.T) {
			mustPanicBoxError(t, ErrBoxInvalidRowLevel, func() {
				ROUNDED.GetRow([]int{1, 2, 3}, level)
			})
		})
	}
}

func TestBoxGetRowEdge(t *testing.T) {
	tests := []struct {
		name string
		box  Box
		args []bool
		want string
	}{
		{"default edge true", SQUARE, nil, "├─┼──┤"},
		{"explicit edge true", SQUARE, []bool{true}, "├─┼──┤"},
		{"edge false", SQUARE, []bool{false}, "─┼──"},
		{"head edge false", HEAVY_HEAD, []bool{false}, "━╇━━"},
		{"mid edge false", HEAVY_HEAD, []bool{false}, " │  "},
	}
	levels := []any{"row", "row", "row", "head", "mid"}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got string
			if len(test.args) == 0 {
				got = test.box.GetRow([]int{1, 2}, levels[index])
			} else {
				got = test.box.GetRow([]int{1, 2}, levels[index], test.args[0])
			}
			if got != test.want {
				t.Errorf("GetRow([1, 2], %v, %v) = %q, want %q", levels[index], test.args, got, test.want)
			}
		})
	}
}

func TestBoxSubstitute(t *testing.T) {
	utf8 := boxTestOptions(false, "utf-8")
	legacyUTF8 := boxTestOptions(true, "utf-8")
	legacyASCII := boxTestOptions(true, "ascii")
	asciiOnly := boxTestOptions(false, "ascii")
	emptyEncoding := boxTestOptions(false, "")
	upperUTF8 := boxTestOptions(false, "UTF-8")

	same := []Box{
		ROUNDED, MINIMAL_HEAVY_HEAD, SIMPLE_HEAVY, HEAVY, HEAVY_EDGE, HEAVY_HEAD,
		ASCII, ASCII2, ASCII_DOUBLE_HEAD, SQUARE, SQUARE_DOUBLE_HEAD, MINIMAL,
		MINIMAL_DOUBLE_HEAD, SIMPLE, SIMPLE_HEAD, HORIZONTALS, DOUBLE,
		DOUBLE_EDGE, MARKDOWN,
	}

	// Upstream test_box_substitute_for_same_box.
	for _, box := range same {
		if got := box.Substitute(utf8, true); got != box {
			t.Errorf("box %q substituted unexpectedly on utf-8: got %q", box.String(), got.String())
		}
		// safe defaults to true.
		if got := box.Substitute(utf8); got != box {
			t.Errorf("box %q.Substitute(options) = %q, want unchanged", box.String(), got.String())
		}
	}

	// Upstream test_box_substitute_for_different_box_legacy_windows.
	legacyWant := []struct {
		in, want Box
	}{
		{ROUNDED, SQUARE},
		{MINIMAL_HEAVY_HEAD, MINIMAL},
		{SIMPLE_HEAVY, SIMPLE},
		{HEAVY, SQUARE},
		{HEAVY_EDGE, SQUARE},
		{HEAVY_HEAD, SQUARE},
		{ASCII, ASCII},
		{ASCII2, ASCII2},
		{ASCII_DOUBLE_HEAD, ASCII_DOUBLE_HEAD},
		{SQUARE, SQUARE},
		{SQUARE_DOUBLE_HEAD, SQUARE_DOUBLE_HEAD},
		{MINIMAL, MINIMAL},
		{MINIMAL_DOUBLE_HEAD, MINIMAL_DOUBLE_HEAD},
		{SIMPLE, SIMPLE},
		{SIMPLE_HEAD, SIMPLE_HEAD},
		{HORIZONTALS, HORIZONTALS},
		{DOUBLE, DOUBLE},
		{DOUBLE_EDGE, DOUBLE_EDGE},
		{MARKDOWN, MARKDOWN},
	}
	for _, test := range legacyWant {
		if got := test.in.Substitute(legacyUTF8, true); got != test.want {
			t.Errorf("legacy-windows substitute %q = %q, want %q", test.in.String(), got.String(), test.want.String())
		}
		if got := test.in.Substitute(legacyUTF8); got != test.want {
			t.Errorf("legacy-windows substitute (default safe) %q = %q, want %q", test.in.String(), got.String(), test.want.String())
		}
	}

	// safe=False disables the legacy-windows substitutions.
	for _, box := range same {
		if got := box.Substitute(legacyUTF8, false); got != box {
			t.Errorf("safe=false substitute %q = %q, want unchanged", box.String(), got.String())
		}
	}

	// ASCII encoding substitutions (upstream test_box_substitute_for_different_box_ascii_encoding).
	asciiWant := []struct {
		in, want Box
	}{
		{ROUNDED, ASCII},
		{MINIMAL_HEAVY_HEAD, ASCII},
		{SIMPLE_HEAVY, ASCII},
		{HEAVY, ASCII},
		{HEAVY_EDGE, ASCII},
		{HEAVY_HEAD, ASCII},
		{SQUARE, ASCII},
		{SQUARE_DOUBLE_HEAD, ASCII},
		{MINIMAL, ASCII},
		{MINIMAL_DOUBLE_HEAD, ASCII},
		{SIMPLE, ASCII},
		{SIMPLE_HEAD, ASCII},
		{HORIZONTALS, ASCII},
		{DOUBLE, ASCII},
		{DOUBLE_EDGE, ASCII},
		{ASCII, ASCII},
		{ASCII2, ASCII2},
		{ASCII_DOUBLE_HEAD, ASCII_DOUBLE_HEAD},
		{MARKDOWN, MARKDOWN},
	}
	for _, options := range []struct {
		name string
		opts ConsoleOptions
	}{
		{"legacy windows + ascii", legacyASCII},
		{"non legacy + ascii", asciiOnly},
	} {
		for _, test := range asciiWant {
			if got := test.in.Substitute(options.opts, true); got != test.want {
				t.Errorf("%s substitute %q = %q, want %q", options.name, test.in.String(), got.String(), test.want.String())
			}
			if got := test.in.Substitute(options.opts, false); got != test.want {
				t.Errorf("%s substitute (safe=false) %q = %q, want %q", options.name, test.in.String(), got.String(), test.want.String())
			}
		}
	}

	// An empty encoding is treated as ascii_only.
	if got := SQUARE.Substitute(emptyEncoding, true); got != ASCII {
		t.Errorf("empty encoding SQUARE -> %q, want ASCII", got.String())
	}
	if got := ASCII_DOUBLE_HEAD.Substitute(emptyEncoding, true); got != ASCII_DOUBLE_HEAD {
		t.Errorf("empty encoding ASCII_DOUBLE_HEAD -> %q, want ASCII_DOUBLE_HEAD", got.String())
	}
	// Python checks startswith("utf") case-sensitively, so "UTF-8" is ascii-only.
	if got := SQUARE.Substitute(upperUTF8, true); got != ASCII {
		t.Errorf("UTF-8 encoding SQUARE -> %q, want ASCII", got.String())
	}
	// utf-16 also starts with "utf" and counts as unicode.
	if got := SQUARE.Substitute(boxTestOptions(false, "utf-16"), true); got != SQUARE {
		t.Errorf("utf-16 encoding SQUARE -> %q, want SQUARE", got.String())
	}
}

func TestBoxGetPlainHeadedBox(t *testing.T) {
	substitutions := map[string]string{
		"HEAVY_HEAD":          "SQUARE",
		"SQUARE_DOUBLE_HEAD":  "SQUARE",
		"MINIMAL_DOUBLE_HEAD": "MINIMAL",
		"MINIMAL_HEAVY_HEAD":  "MINIMAL",
		"ASCII_DOUBLE_HEAD":   "ASCII2",
	}
	byName := make(map[string]Box)
	for _, item := range boxAllConstants() {
		byName[item.name] = item.box
	}
	for _, item := range boxAllConstants() {
		want := item.box
		if target, ok := substitutions[item.name]; ok {
			want = byName[target]
		}
		if got := item.box.GetPlainHeadedBox(); got != want {
			t.Errorf("%s.GetPlainHeadedBox() = %q, want %q", item.name, got.String(), want.String())
		}
	}
}

func TestBoxSubstitutionMaps(t *testing.T) {
	wantLegacy := map[Box]Box{
		ROUNDED:            SQUARE,
		MINIMAL_HEAVY_HEAD: MINIMAL,
		SIMPLE_HEAVY:       SIMPLE,
		HEAVY:              SQUARE,
		HEAVY_EDGE:         SQUARE,
		HEAVY_HEAD:         SQUARE,
	}
	if !reflect.DeepEqual(LegacyWindowsSubstitutions, wantLegacy) {
		t.Errorf("LegacyWindowsSubstitutions = %#v, want %#v", LegacyWindowsSubstitutions, wantLegacy)
	}
	if !reflect.DeepEqual(LEGACY_WINDOWS_SUBSTITUTIONS, wantLegacy) {
		t.Errorf("LEGACY_WINDOWS_SUBSTITUTIONS = %#v, want %#v", LEGACY_WINDOWS_SUBSTITUTIONS, wantLegacy)
	}

	wantPlain := map[Box]Box{
		HEAVY_HEAD:          SQUARE,
		SQUARE_DOUBLE_HEAD:  SQUARE,
		MINIMAL_DOUBLE_HEAD: MINIMAL,
		MINIMAL_HEAVY_HEAD:  MINIMAL,
		ASCII_DOUBLE_HEAD:   ASCII2,
	}
	if !reflect.DeepEqual(PlainHeadedSubstitutions, wantPlain) {
		t.Errorf("PlainHeadedSubstitutions = %#v, want %#v", PlainHeadedSubstitutions, wantPlain)
	}
	if !reflect.DeepEqual(PLAIN_HEADED_SUBSTITUTIONS, wantPlain) {
		t.Errorf("PLAIN_HEADED_SUBSTITUTIONS = %#v, want %#v", PLAIN_HEADED_SUBSTITUTIONS, wantPlain)
	}
}

func TestBoxFieldsAscii(t *testing.T) {
	asciiFlag := map[string]bool{
		"ASCII":               true,
		"ASCII2":              true,
		"ASCII_DOUBLE_HEAD":   true,
		"MARKDOWN":            true,
		"SQUARE":              false,
		"SQUARE_DOUBLE_HEAD":  false,
		"MINIMAL":             false,
		"MINIMAL_HEAVY_HEAD":  false,
		"MINIMAL_DOUBLE_HEAD": false,
		"SIMPLE":              false,
		"SIMPLE_HEAD":         false,
		"SIMPLE_HEAVY":        false,
		"HORIZONTALS":         false,
		"ROUNDED":             false,
		"HEAVY":               false,
		"HEAVY_EDGE":          false,
		"HEAVY_HEAD":          false,
		"DOUBLE":              false,
		"DOUBLE_EDGE":         false,
	}
	for _, item := range boxAllConstants() {
		want, ok := asciiFlag[item.name]
		if !ok {
			t.Fatalf("missing ascii expectation for %s", item.name)
		}
		if item.box.ASCII != want {
			t.Errorf("%s.ASCII = %v, want %v", item.name, item.box.ASCII, want)
		}
	}
}

func TestBoxOracle(t *testing.T) {
	if len(boxOracleCases) == 0 {
		t.Fatal("oracle table is empty")
	}
	seen := make(map[string]bool)
	for index, test := range boxOracleCases {
		test := test
		seen[test.name] = true
		t.Run(fmt.Sprintf("%02d_%s_widths_%v", index, test.name, test.widths), func(t *testing.T) {
			if got := test.box.String(); got != test.str {
				t.Errorf("String() = %q, want %q", got, test.str)
			}
			if got := boxFieldsOf(test.box); got != test.fields {
				t.Errorf("fields = %q, want %q", got, test.fields)
			}
			if test.box.ASCII != test.ascii {
				t.Errorf("ASCII = %v, want %v", test.box.ASCII, test.ascii)
			}
			if got := test.box.GetTop(test.widths); got != test.top {
				t.Errorf("GetTop(%v) = %q, want %q", test.widths, got, test.top)
			}
			if got := test.box.GetBottom(test.widths); got != test.bottom {
				t.Errorf("GetBottom(%v) = %q, want %q", test.widths, got, test.bottom)
			}
			if got := test.box.GetRow(test.widths, "head"); got != test.head {
				t.Errorf("GetRow(%v, head) = %q, want %q", test.widths, got, test.head)
			}
			if got := test.box.GetRow(test.widths, "row"); got != test.row {
				t.Errorf("GetRow(%v, row) = %q, want %q", test.widths, got, test.row)
			}
			if got := test.box.GetRow(test.widths, "mid"); got != test.mid {
				t.Errorf("GetRow(%v, mid) = %q, want %q", test.widths, got, test.mid)
			}
			if got := test.box.GetRow(test.widths, "foot"); got != test.foot {
				t.Errorf("GetRow(%v, foot) = %q, want %q", test.widths, got, test.foot)
			}
			if got := test.box.GetRow(test.widths, BoxLevelHead); got != test.head {
				t.Errorf("GetRow(%v, BoxLevelHead) = %q, want %q", test.widths, got, test.head)
			}
			if got := test.box.GetRow(test.widths, BoxLevelRow); got != test.row {
				t.Errorf("GetRow(%v, BoxLevelRow) = %q, want %q", test.widths, got, test.row)
			}
			if got := test.box.GetRow(test.widths, BoxLevelMid); got != test.mid {
				t.Errorf("GetRow(%v, BoxLevelMid) = %q, want %q", test.widths, got, test.mid)
			}
			if got := test.box.GetRow(test.widths, BoxLevelFoot); got != test.foot {
				t.Errorf("GetRow(%v, BoxLevelFoot) = %q, want %q", test.widths, got, test.foot)
			}
			if got := test.box.GetRow(test.widths, nil); got != test.row {
				t.Errorf("GetRow(%v, nil) = %q, want %q", test.widths, got, test.row)
			}
			if got := test.box.GetRow(test.widths, "head", false); got != test.headNoEdge {
				t.Errorf("GetRow(%v, head, false) = %q, want %q", test.widths, got, test.headNoEdge)
			}
			if got := test.box.GetRow(test.widths, "row", false); got != test.rowNoEdge {
				t.Errorf("GetRow(%v, row, false) = %q, want %q", test.widths, got, test.rowNoEdge)
			}
			if got := test.box.GetRow(test.widths, "mid", false); got != test.midNoEdge {
				t.Errorf("GetRow(%v, mid, false) = %q, want %q", test.widths, got, test.midNoEdge)
			}
			if got := test.box.GetRow(test.widths, "foot", false); got != test.footNoEdge {
				t.Errorf("GetRow(%v, foot, false) = %q, want %q", test.widths, got, test.footNoEdge)
			}
		})
	}
	for _, item := range boxAllConstants() {
		if !seen[item.name] {
			t.Errorf("oracle table does not cover box %s", item.name)
		}
	}
	if len(seen) != len(boxAllConstants()) {
		t.Errorf("oracle table covers %d boxes, want %d", len(seen), len(boxAllConstants()))
	}
}

func TestParseBoxCustom(t *testing.T) {
	definition := "1234\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"
	box, err := ParseBox(definition)
	if err != nil {
		t.Fatalf("ParseBox returned error: %v", err)
	}
	fieldChecks := []struct {
		name string
		got  string
		want string
	}{
		{"TopLeft", box.TopLeft, "1"},
		{"Top", box.Top, "2"},
		{"TopDivider", box.TopDivider, "3"},
		{"TopRight", box.TopRight, "4"},
		{"HeadLeft", box.HeadLeft, "5"},
		{"HeadVertical", box.HeadVertical, "7"},
		{"HeadRight", box.HeadRight, "8"},
		{"HeadRowLeft", box.HeadRowLeft, "9"},
		{"HeadRowHorizontal", box.HeadRowHorizontal, "a"},
		{"HeadRowCross", box.HeadRowCross, "b"},
		{"HeadRowRight", box.HeadRowRight, "c"},
		{"MidLeft", box.MidLeft, "d"},
		{"MidVertical", box.MidVertical, "f"},
		{"MidRight", box.MidRight, "g"},
		{"RowLeft", box.RowLeft, "h"},
		{"RowHorizontal", box.RowHorizontal, "i"},
		{"RowCross", box.RowCross, "j"},
		{"RowRight", box.RowRight, "k"},
		{"FootRowLeft", box.FootRowLeft, "l"},
		{"FootRowHorizontal", box.FootRowHorizontal, "m"},
		{"FootRowCross", box.FootRowCross, "n"},
		{"FootRowRight", box.FootRowRight, "o"},
		{"FootLeft", box.FootLeft, "p"},
		{"FootVertical", box.FootVertical, "r"},
		{"FootRight", box.FootRight, "s"},
		{"BottomLeft", box.BottomLeft, "t"},
		{"Bottom", box.Bottom, "u"},
		{"BottomDivider", box.BottomDivider, "v"},
		{"BottomRight", box.BottomRight, "w"},
	}
	for _, check := range fieldChecks {
		if check.got != check.want {
			t.Errorf("%s = %q, want %q", check.name, check.got, check.want)
		}
	}
	if box.ASCII {
		t.Error("ASCII should default to false")
	}
	if got := box.String(); got != definition {
		t.Errorf("String() = %q, want %q", got, definition)
	}
	if got, want := box.GetTop([]int{2}), "1224"; got != want {
		t.Errorf("GetTop([2]) = %q, want %q", got, want)
	}
	if got, want := box.GetRow([]int{2}, "head"), "9aac"; got != want {
		t.Errorf("GetRow([2], head) = %q, want %q", got, want)
	}
	if got, want := box.GetRow([]int{2}, "row"), "hiik"; got != want {
		t.Errorf("GetRow([2], row) = %q, want %q", got, want)
	}
	if got, want := box.GetRow([]int{2}, "mid"), "d  g"; got != want {
		t.Errorf("GetRow([2], mid) = %q, want %q", got, want)
	}
	if got, want := box.GetRow([]int{2}, "foot"), "lmmo"; got != want {
		t.Errorf("GetRow([2], foot) = %q, want %q", got, want)
	}
	if got, want := box.GetBottom([]int{2}), "tuuw"; got != want {
		t.Errorf("GetBottom([2]) = %q, want %q", got, want)
	}

	// WithBoxASCII and nil options.
	asciiBox, err := ParseBox(definition, nil, WithBoxASCII(true))
	if err != nil {
		t.Fatalf("ParseBox with options returned error: %v", err)
	}
	if !asciiBox.ASCII {
		t.Error("WithBoxASCII(true) did not set ASCII")
	}
	if asciiBox.GetTop([]int{1}) != "124" {
		t.Errorf("asciiBox.GetTop([1]) = %q, want 124", asciiBox.GetTop([]int{1}))
	}
	if got := NewBox(definition, WithBoxASCII(true)); !got.ASCII {
		t.Error("NewBox did not apply WithBoxASCII(true)")
	}
	if got := NewBox(definition, WithBoxASCII(false)); got.ASCII {
		t.Error("NewBox(WithBoxASCII(false)).ASCII = true, want false")
	}
}

func TestParseBoxMultiByteRunes(t *testing.T) {
	definition := "🙂─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n"
	box, err := ParseBox(definition)
	if err != nil {
		t.Fatalf("ParseBox returned error: %v", err)
	}
	if box.TopLeft != "🙂" || box.Top != "─" || box.TopDivider != "┬" || box.TopRight != "┐" {
		t.Errorf("parsed top chars = %q %q %q %q", box.TopLeft, box.Top, box.TopDivider, box.TopRight)
	}
	if got, want := box.GetTop([]int{1}), "🙂─┐"; got != want {
		t.Errorf("GetTop([1]) = %q, want %q", got, want)
	}
}

func TestParseBoxRoundTrip(t *testing.T) {
	seen := make(map[Box]bool)
	for _, test := range boxOracleCases {
		parsed, err := ParseBox(test.str, WithBoxASCII(test.ascii))
		if err != nil {
			t.Fatalf("ParseBox(%q) returned error: %v", test.name, err)
		}
		if parsed != test.box {
			t.Errorf("ParseBox(%q) != %s constant", test.name, test.name)
		}
		if got := boxFieldsOf(parsed); got != test.fields {
			t.Errorf("ParseBox(%q) fields = %q, want %q", test.name, got, test.fields)
		}

		// Python str.splitlines also accepts CRLF line endings.
		crlf := strings.ReplaceAll(test.str, "\n", "\r\n")
		parsedCRLF, err := ParseBox(crlf)
		if err != nil {
			t.Fatalf("ParseBox(CRLF %q) returned error: %v", test.name, err)
		}
		if got := boxFieldsOf(parsedCRLF); got != test.fields {
			t.Errorf("ParseBox(CRLF %q) fields = %q, want %q", test.name, got, test.fields)
		}
		if got := parsedCRLF.String(); got != crlf {
			t.Errorf("ParseBox(CRLF %q).String() = %q, want %q", test.name, got, crlf)
		}

		// Trailing newline is optional.
		noTrailing := strings.TrimSuffix(test.str, "\n")
		parsedNoTrailing, err := ParseBox(noTrailing)
		if err != nil {
			t.Fatalf("ParseBox(no trailing newline %q) returned error: %v", test.name, err)
		}
		if got := boxFieldsOf(parsedNoTrailing); got != test.fields {
			t.Errorf("ParseBox(no trailing newline %q) fields = %q, want %q", test.name, got, test.fields)
		}
		if got := parsedNoTrailing.String(); got != noTrailing {
			t.Errorf("ParseBox(no trailing newline %q).String() = %q, want %q", test.name, got, noTrailing)
		}

		seen[test.box] = true
	}
	if len(seen) != len(boxAllConstants()) {
		t.Errorf("round-trip covered %d distinct boxes, want %d", len(seen), len(boxAllConstants()))
	}
}

func TestParseBoxInvalid(t *testing.T) {
	valid := "1234\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"
	tests := []struct {
		name       string
		definition string
	}{
		{"empty", ""},
		{"seven lines", "1234\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\n"},
		{"nine lines", valid + "1234\n"},
		{"extra blank line", valid + "\n"},
		{"short line", "123\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"},
		{"long line", "12345\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"},
		{"empty interior line", "1234\n\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"},
		{"last short line", "1234\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuv\n"},
		{"multi rune short line", "🙂🙂🙂\n5678\n9abc\ndefg\nhijk\nlmno\npqrs\ntuvw\n"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseBox(test.definition)
			if err == nil {
				t.Fatalf("ParseBox(%q) succeeded with %#v, want error", test.definition, got)
			}
			if !strings.Contains(err.Error(), "box definition") {
				t.Errorf("error %q does not mention box definition", err.Error())
			}
			if got != (Box{}) {
				t.Errorf("ParseBox on invalid input returned non-zero Box: %#v", got)
			}

			var recovered any
			func() {
				defer func() { recovered = recover() }()
				NewBox(test.definition)
			}()
			if recovered == nil {
				t.Fatalf("NewBox(%q) did not panic", test.definition)
			}
			if message := fmt.Sprint(recovered); !strings.Contains(message, "box definition") {
				t.Errorf("NewBox panic = %q, want message mentioning box definition", message)
			}
		})
	}
}

func TestBoxSplitLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single", "a", []string{"a"}},
		{"trailing newline", "a\n", []string{"a"}},
		{"only newline", "\n", []string{""}},
		{"two trailing newlines", "a\n\n", []string{"a", ""}},
		{"crlf", "a\r\nb", []string{"a", "b"}},
		{"cr", "a\rb", []string{"a", "b"}},
		{"double cr", "a\r\rb", []string{"a", "", "b"}},
		{"vertical tab", "a\vb", []string{"a", "b"}},
		{"form feed", "a\fb", []string{"a", "b"}},
		{"file separator", "a\x1cb", []string{"a", "b"}},
		{"group separator", "a\x1db", []string{"a", "b"}},
		{"record separator", "a\x1eb", []string{"a", "b"}},
		{"next line", "a\u0085b", []string{"a", "b"}},
		{"line separator", "a\u2028b", []string{"a", "b"}},
		{"paragraph separator", "a\u2029b", []string{"a", "b"}},
		{"two newlines", "\n\n", []string{"", ""}},
		{"crlf blank line", "a\r\n\r\nb", []string{"a", "", "b"}},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			if got := boxSplitLines(test.in); !reflect.DeepEqual(got, test.want) {
				t.Errorf("boxSplitLines(%q) = %#v, want %#v", test.in, got, test.want)
			}
		})
	}
}

func TestBoxZeroValue(t *testing.T) {
	var zero Box
	if got := zero.String(); got != "" {
		t.Errorf("zero.String() = %q, want empty", got)
	}
	if got := zero.GoString(); got != "Box(...)" {
		t.Errorf("zero.GoString() = %q, want Box(...)", got)
	}
	if got := zero.GetTop([]int{2, 3}); got != "" {
		t.Errorf("zero.GetTop = %q, want empty", got)
	}
	if got := zero.GetRow([]int{2, 3}, "row"); got != "" {
		t.Errorf("zero.GetRow = %q, want empty", got)
	}
	if got := zero.GetBottom([]int{1}); got != "" {
		t.Errorf("zero.GetBottom = %q, want empty", got)
	}
	if got := zero.GetPlainHeadedBox(); got != zero {
		t.Errorf("zero.GetPlainHeadedBox = %#v, want zero", got)
	}
	if got := zero.Substitute(boxTestOptions(false, "utf-8"), true); got != zero {
		t.Errorf("zero.Substitute(utf-8) = %#v, want zero", got)
	}
	if got := zero.Substitute(boxTestOptions(false, "ascii"), true); got != ASCII {
		t.Errorf("zero.Substitute(ascii) = %q, want ASCII", got.String())
	}
}

func TestBoxRepeat(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"x", 3, "xxx"},
		{"x", 0, ""},
		{"x", -1, ""},
		{"", 5, ""},
		{"─", 2, "──"},
		{"ab", 2, "abab"},
	}
	for _, test := range tests {
		if got := boxRepeat(test.text, test.width); got != test.want {
			t.Errorf("boxRepeat(%q, %d) = %q, want %q", test.text, test.width, got, test.want)
		}
	}
}

func TestBoxNegativeAndZeroWidths(t *testing.T) {
	// Python's str * negative returns "", so columns with non-positive widths
	// contribute nothing but still render their dividers.
	if got, want := SQUARE.GetTop([]int{-1, 2}), "┌┬──┐"; got != want {
		t.Errorf("SQUARE.GetTop([-1, 2]) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetTop([]int{0, 0}), "┌┬┐"; got != want {
		t.Errorf("SQUARE.GetTop([0, 0]) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetRow([]int{0, 0}, "row"), "├┼┤"; got != want {
		t.Errorf("SQUARE.GetRow([0, 0], row) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetBottom([]int{0, 0}), "└┴┘"; got != want {
		t.Errorf("SQUARE.GetBottom([0, 0]) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetTop(nil), "┌┐"; got != want {
		t.Errorf("SQUARE.GetTop(nil) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetRow(nil, "row"), "├┤"; got != want {
		t.Errorf("SQUARE.GetRow(nil, row) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetRow(nil, "row", false), ""; got != want {
		t.Errorf("SQUARE.GetRow(nil, row, false) = %q, want %q", got, want)
	}
	if got, want := SQUARE.GetBottom(nil), "└┘"; got != want {
		t.Errorf("SQUARE.GetBottom(nil) = %q, want %q", got, want)
	}
}

// boxOracleCases is generated from ref/rich/rich/box.py (Python oracle).
var boxOracleCases = []struct {
	name                                         string
	box                                          Box
	str, fields                                  string
	ascii                                        bool
	widths                                       []int
	top, bottom                                  string
	head, row, mid, foot                         string
	headNoEdge, rowNoEdge, midNoEdge, footNoEdge string
}{
	{name: "ASCII", box: ASCII, str: "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n", fields: "+--+||||-+|||||-+||-+||||+--+", ascii: true, widths: []int{3, 2, 1},
		top: "+--------+", bottom: "+--------+",
		head: "|---+--+-|", row: "|---+--+-|", mid: "|   |  | |", foot: "|---+--+-|",
		headNoEdge: "---+--+-", rowNoEdge: "---+--+-", midNoEdge: "   |  | ", footNoEdge: "---+--+-"},
	{name: "ASCII", box: ASCII, str: "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n", fields: "+--+||||-+|||||-+||-+||||+--+", ascii: true, widths: []int{1, 2},
		top: "+----+", bottom: "+----+",
		head: "|-+--|", row: "|-+--|", mid: "| |  |", foot: "|-+--|",
		headNoEdge: "-+--", rowNoEdge: "-+--", midNoEdge: " |  ", footNoEdge: "-+--"},
	{name: "ASCII", box: ASCII, str: "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n", fields: "+--+||||-+|||||-+||-+||||+--+", ascii: true, widths: []int{},
		top: "++", bottom: "++",
		head: "||", row: "||", mid: "||", foot: "||",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII", box: ASCII, str: "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n", fields: "+--+||||-+|||||-+||-+||||+--+", ascii: true, widths: []int{0},
		top: "++", bottom: "++",
		head: "||", row: "||", mid: "||", foot: "||",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII", box: ASCII, str: "+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n", fields: "+--+||||-+|||||-+||-+||||+--+", ascii: true, widths: []int{-1, 2},
		top: "+---+", bottom: "+---+",
		head: "|+--|", row: "|+--|", mid: "||  |", foot: "|+--|",
		headNoEdge: "+--", rowNoEdge: "+--", midNoEdge: "|  ", footNoEdge: "+--"},
	{name: "ASCII2", box: ASCII2, str: "+-++\n| ||\n+-++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+-++|||+-+++-++|||+-++", ascii: true, widths: []int{3, 2, 1},
		top: "+---+--+-+", bottom: "+---+--+-+",
		head: "+---+--+-+", row: "+---+--+-+", mid: "|   |  | |", foot: "+---+--+-+",
		headNoEdge: "---+--+-", rowNoEdge: "---+--+-", midNoEdge: "   |  | ", footNoEdge: "---+--+-"},
	{name: "ASCII2", box: ASCII2, str: "+-++\n| ||\n+-++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+-++|||+-+++-++|||+-++", ascii: true, widths: []int{1, 2},
		top: "+-+--+", bottom: "+-+--+",
		head: "+-+--+", row: "+-+--+", mid: "| |  |", foot: "+-+--+",
		headNoEdge: "-+--", rowNoEdge: "-+--", midNoEdge: " |  ", footNoEdge: "-+--"},
	{name: "ASCII2", box: ASCII2, str: "+-++\n| ||\n+-++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+-++|||+-+++-++|||+-++", ascii: true, widths: []int{},
		top: "++", bottom: "++",
		head: "++", row: "++", mid: "||", foot: "++",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII2", box: ASCII2, str: "+-++\n| ||\n+-++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+-++|||+-+++-++|||+-++", ascii: true, widths: []int{0},
		top: "++", bottom: "++",
		head: "++", row: "++", mid: "||", foot: "++",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII2", box: ASCII2, str: "+-++\n| ||\n+-++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+-++|||+-+++-++|||+-++", ascii: true, widths: []int{-1, 2},
		top: "++--+", bottom: "++--+",
		head: "++--+", row: "++--+", mid: "||  |", foot: "++--+",
		headNoEdge: "+--", rowNoEdge: "+--", midNoEdge: "|  ", footNoEdge: "+--"},
	{name: "ASCII_DOUBLE_HEAD", box: ASCII_DOUBLE_HEAD, str: "+-++\n| ||\n+=++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+=++|||+-+++-++|||+-++", ascii: true, widths: []int{3, 2, 1},
		top: "+---+--+-+", bottom: "+---+--+-+",
		head: "+===+==+=+", row: "+---+--+-+", mid: "|   |  | |", foot: "+---+--+-+",
		headNoEdge: "===+==+=", rowNoEdge: "---+--+-", midNoEdge: "   |  | ", footNoEdge: "---+--+-"},
	{name: "ASCII_DOUBLE_HEAD", box: ASCII_DOUBLE_HEAD, str: "+-++\n| ||\n+=++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+=++|||+-+++-++|||+-++", ascii: true, widths: []int{1, 2},
		top: "+-+--+", bottom: "+-+--+",
		head: "+=+==+", row: "+-+--+", mid: "| |  |", foot: "+-+--+",
		headNoEdge: "=+==", rowNoEdge: "-+--", midNoEdge: " |  ", footNoEdge: "-+--"},
	{name: "ASCII_DOUBLE_HEAD", box: ASCII_DOUBLE_HEAD, str: "+-++\n| ||\n+=++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+=++|||+-+++-++|||+-++", ascii: true, widths: []int{},
		top: "++", bottom: "++",
		head: "++", row: "++", mid: "||", foot: "++",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII_DOUBLE_HEAD", box: ASCII_DOUBLE_HEAD, str: "+-++\n| ||\n+=++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+=++|||+-+++-++|||+-++", ascii: true, widths: []int{0},
		top: "++", bottom: "++",
		head: "++", row: "++", mid: "||", foot: "++",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ASCII_DOUBLE_HEAD", box: ASCII_DOUBLE_HEAD, str: "+-++\n| ||\n+=++\n| ||\n+-++\n+-++\n| ||\n+-++\n", fields: "+-++|||+=++|||+-+++-++|||+-++", ascii: true, widths: []int{-1, 2},
		top: "++--+", bottom: "++--+",
		head: "++==+", row: "++--+", mid: "||  |", foot: "++--+",
		headNoEdge: "+==", rowNoEdge: "+--", midNoEdge: "|  ", footNoEdge: "+--"},
	{name: "SQUARE", box: SQUARE, str: "┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││├─┼┤│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{3, 2, 1},
		top: "┌───┬──┬─┐", bottom: "└───┴──┴─┘",
		head: "├───┼──┼─┤", row: "├───┼──┼─┤", mid: "│   │  │ │", foot: "├───┼──┼─┤",
		headNoEdge: "───┼──┼─", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "SQUARE", box: SQUARE, str: "┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││├─┼┤│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{1, 2},
		top: "┌─┬──┐", bottom: "└─┴──┘",
		head: "├─┼──┤", row: "├─┼──┤", mid: "│ │  │", foot: "├─┼──┤",
		headNoEdge: "─┼──", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "SQUARE", box: SQUARE, str: "┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││├─┼┤│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{},
		top: "┌┐", bottom: "└┘",
		head: "├┤", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SQUARE", box: SQUARE, str: "┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││├─┼┤│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{0},
		top: "┌┐", bottom: "└┘",
		head: "├┤", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SQUARE", box: SQUARE, str: "┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││├─┼┤│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{-1, 2},
		top: "┌┬──┐", bottom: "└┴──┘",
		head: "├┼──┤", row: "├┼──┤", mid: "││  │", foot: "├┼──┤",
		headNoEdge: "┼──", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "SQUARE_DOUBLE_HEAD", box: SQUARE_DOUBLE_HEAD, str: "┌─┬┐\n│ ││\n╞═╪╡\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││╞═╪╡│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{3, 2, 1},
		top: "┌───┬──┬─┐", bottom: "└───┴──┴─┘",
		head: "╞═══╪══╪═╡", row: "├───┼──┼─┤", mid: "│   │  │ │", foot: "├───┼──┼─┤",
		headNoEdge: "═══╪══╪═", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "SQUARE_DOUBLE_HEAD", box: SQUARE_DOUBLE_HEAD, str: "┌─┬┐\n│ ││\n╞═╪╡\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││╞═╪╡│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{1, 2},
		top: "┌─┬──┐", bottom: "└─┴──┘",
		head: "╞═╪══╡", row: "├─┼──┤", mid: "│ │  │", foot: "├─┼──┤",
		headNoEdge: "═╪══", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "SQUARE_DOUBLE_HEAD", box: SQUARE_DOUBLE_HEAD, str: "┌─┬┐\n│ ││\n╞═╪╡\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││╞═╪╡│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{},
		top: "┌┐", bottom: "└┘",
		head: "╞╡", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SQUARE_DOUBLE_HEAD", box: SQUARE_DOUBLE_HEAD, str: "┌─┬┐\n│ ││\n╞═╪╡\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││╞═╪╡│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{0},
		top: "┌┐", bottom: "└┘",
		head: "╞╡", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SQUARE_DOUBLE_HEAD", box: SQUARE_DOUBLE_HEAD, str: "┌─┬┐\n│ ││\n╞═╪╡\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┌─┬┐│││╞═╪╡│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{-1, 2},
		top: "┌┬──┐", bottom: "└┴──┘",
		head: "╞╪══╡", row: "├┼──┤", mid: "││  │", foot: "├┼──┤",
		headNoEdge: "╪══", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "MINIMAL", box: MINIMAL, str: "  ╷ \n  │ \n╶─┼╴\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╶─┼╴ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{3, 2, 1},
		top: "    ╷  ╷  ", bottom: "    ╵  ╵  ",
		head: "╶───┼──┼─╴", row: "╶───┼──┼─╴", mid: "    │  │  ", foot: "╶───┼──┼─╴",
		headNoEdge: "───┼──┼─", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "MINIMAL", box: MINIMAL, str: "  ╷ \n  │ \n╶─┼╴\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╶─┼╴ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{1, 2},
		top: "  ╷   ", bottom: "  ╵   ",
		head: "╶─┼──╴", row: "╶─┼──╴", mid: "  │   ", foot: "╶─┼──╴",
		headNoEdge: "─┼──", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "MINIMAL", box: MINIMAL, str: "  ╷ \n  │ \n╶─┼╴\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╶─┼╴ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "╶╴", row: "╶╴", mid: "  ", foot: "╶╴",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL", box: MINIMAL, str: "  ╷ \n  │ \n╶─┼╴\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╶─┼╴ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "╶╴", row: "╶╴", mid: "  ", foot: "╶╴",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL", box: MINIMAL, str: "  ╷ \n  │ \n╶─┼╴\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╶─┼╴ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{-1, 2},
		top: " ╷   ", bottom: " ╵   ",
		head: "╶┼──╴", row: "╶┼──╴", mid: " │   ", foot: "╶┼──╴",
		headNoEdge: "┼──", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "MINIMAL_HEAVY_HEAD", box: MINIMAL_HEAVY_HEAD, str: "  ╷ \n  │ \n╺━┿╸\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╺━┿╸ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{3, 2, 1},
		top: "    ╷  ╷  ", bottom: "    ╵  ╵  ",
		head: "╺━━━┿━━┿━╸", row: "╶───┼──┼─╴", mid: "    │  │  ", foot: "╶───┼──┼─╴",
		headNoEdge: "━━━┿━━┿━", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "MINIMAL_HEAVY_HEAD", box: MINIMAL_HEAVY_HEAD, str: "  ╷ \n  │ \n╺━┿╸\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╺━┿╸ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{1, 2},
		top: "  ╷   ", bottom: "  ╵   ",
		head: "╺━┿━━╸", row: "╶─┼──╴", mid: "  │   ", foot: "╶─┼──╴",
		headNoEdge: "━┿━━", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "MINIMAL_HEAVY_HEAD", box: MINIMAL_HEAVY_HEAD, str: "  ╷ \n  │ \n╺━┿╸\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╺━┿╸ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "╺╸", row: "╶╴", mid: "  ", foot: "╶╴",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL_HEAVY_HEAD", box: MINIMAL_HEAVY_HEAD, str: "  ╷ \n  │ \n╺━┿╸\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╺━┿╸ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "╺╸", row: "╶╴", mid: "  ", foot: "╶╴",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL_HEAVY_HEAD", box: MINIMAL_HEAVY_HEAD, str: "  ╷ \n  │ \n╺━┿╸\n  │ \n╶─┼╴\n╶─┼╴\n  │ \n  ╵ \n", fields: "  ╷  │ ╺━┿╸ │ ╶─┼╴╶─┼╴ │   ╵ ", ascii: false, widths: []int{-1, 2},
		top: " ╷   ", bottom: " ╵   ",
		head: "╺┿━━╸", row: "╶┼──╴", mid: " │   ", foot: "╶┼──╴",
		headNoEdge: "┿━━", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "MINIMAL_DOUBLE_HEAD", box: MINIMAL_DOUBLE_HEAD, str: "  ╷ \n  │ \n ═╪ \n  │ \n ─┼ \n ─┼ \n  │ \n  ╵ \n", fields: "  ╷  │  ═╪  │  ─┼  ─┼  │   ╵ ", ascii: false, widths: []int{3, 2, 1},
		top: "    ╷  ╷  ", bottom: "    ╵  ╵  ",
		head: " ═══╪══╪═ ", row: " ───┼──┼─ ", mid: "    │  │  ", foot: " ───┼──┼─ ",
		headNoEdge: "═══╪══╪═", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "MINIMAL_DOUBLE_HEAD", box: MINIMAL_DOUBLE_HEAD, str: "  ╷ \n  │ \n ═╪ \n  │ \n ─┼ \n ─┼ \n  │ \n  ╵ \n", fields: "  ╷  │  ═╪  │  ─┼  ─┼  │   ╵ ", ascii: false, widths: []int{1, 2},
		top: "  ╷   ", bottom: "  ╵   ",
		head: " ═╪══ ", row: " ─┼── ", mid: "  │   ", foot: " ─┼── ",
		headNoEdge: "═╪══", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "MINIMAL_DOUBLE_HEAD", box: MINIMAL_DOUBLE_HEAD, str: "  ╷ \n  │ \n ═╪ \n  │ \n ─┼ \n ─┼ \n  │ \n  ╵ \n", fields: "  ╷  │  ═╪  │  ─┼  ─┼  │   ╵ ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL_DOUBLE_HEAD", box: MINIMAL_DOUBLE_HEAD, str: "  ╷ \n  │ \n ═╪ \n  │ \n ─┼ \n ─┼ \n  │ \n  ╵ \n", fields: "  ╷  │  ═╪  │  ─┼  ─┼  │   ╵ ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MINIMAL_DOUBLE_HEAD", box: MINIMAL_DOUBLE_HEAD, str: "  ╷ \n  │ \n ═╪ \n  │ \n ─┼ \n ─┼ \n  │ \n  ╵ \n", fields: "  ╷  │  ═╪  │  ─┼  ─┼  │   ╵ ", ascii: false, widths: []int{-1, 2},
		top: " ╷   ", bottom: " ╵   ",
		head: " ╪══ ", row: " ┼── ", mid: " │   ", foot: " ┼── ",
		headNoEdge: "╪══", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "SIMPLE", box: SIMPLE, str: "    \n    \n ── \n    \n    \n ── \n    \n    \n", fields: "        ──         ──        ", ascii: false, widths: []int{3, 2, 1},
		top: "          ", bottom: "          ",
		head: " ──────── ", row: "          ", mid: "          ", foot: " ──────── ",
		headNoEdge: "────────", rowNoEdge: "        ", midNoEdge: "        ", footNoEdge: "────────"},
	{name: "SIMPLE", box: SIMPLE, str: "    \n    \n ── \n    \n    \n ── \n    \n    \n", fields: "        ──         ──        ", ascii: false, widths: []int{1, 2},
		top: "      ", bottom: "      ",
		head: " ──── ", row: "      ", mid: "      ", foot: " ──── ",
		headNoEdge: "────", rowNoEdge: "    ", midNoEdge: "    ", footNoEdge: "────"},
	{name: "SIMPLE", box: SIMPLE, str: "    \n    \n ── \n    \n    \n ── \n    \n    \n", fields: "        ──         ──        ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE", box: SIMPLE, str: "    \n    \n ── \n    \n    \n ── \n    \n    \n", fields: "        ──         ──        ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE", box: SIMPLE, str: "    \n    \n ── \n    \n    \n ── \n    \n    \n", fields: "        ──         ──        ", ascii: false, widths: []int{-1, 2},
		top: "     ", bottom: "     ",
		head: " ─── ", row: "     ", mid: "     ", foot: " ─── ",
		headNoEdge: "───", rowNoEdge: "   ", midNoEdge: "   ", footNoEdge: "───"},
	{name: "SIMPLE_HEAD", box: SIMPLE_HEAD, str: "    \n    \n ── \n    \n    \n    \n    \n    \n", fields: "        ──                   ", ascii: false, widths: []int{3, 2, 1},
		top: "          ", bottom: "          ",
		head: " ──────── ", row: "          ", mid: "          ", foot: "          ",
		headNoEdge: "────────", rowNoEdge: "        ", midNoEdge: "        ", footNoEdge: "        "},
	{name: "SIMPLE_HEAD", box: SIMPLE_HEAD, str: "    \n    \n ── \n    \n    \n    \n    \n    \n", fields: "        ──                   ", ascii: false, widths: []int{1, 2},
		top: "      ", bottom: "      ",
		head: " ──── ", row: "      ", mid: "      ", foot: "      ",
		headNoEdge: "────", rowNoEdge: "    ", midNoEdge: "    ", footNoEdge: "    "},
	{name: "SIMPLE_HEAD", box: SIMPLE_HEAD, str: "    \n    \n ── \n    \n    \n    \n    \n    \n", fields: "        ──                   ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE_HEAD", box: SIMPLE_HEAD, str: "    \n    \n ── \n    \n    \n    \n    \n    \n", fields: "        ──                   ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE_HEAD", box: SIMPLE_HEAD, str: "    \n    \n ── \n    \n    \n    \n    \n    \n", fields: "        ──                   ", ascii: false, widths: []int{-1, 2},
		top: "     ", bottom: "     ",
		head: " ─── ", row: "     ", mid: "     ", foot: "     ",
		headNoEdge: "───", rowNoEdge: "   ", midNoEdge: "   ", footNoEdge: "   "},
	{name: "SIMPLE_HEAVY", box: SIMPLE_HEAVY, str: "    \n    \n ━━ \n    \n    \n ━━ \n    \n    \n", fields: "        ━━         ━━        ", ascii: false, widths: []int{3, 2, 1},
		top: "          ", bottom: "          ",
		head: " ━━━━━━━━ ", row: "          ", mid: "          ", foot: " ━━━━━━━━ ",
		headNoEdge: "━━━━━━━━", rowNoEdge: "        ", midNoEdge: "        ", footNoEdge: "━━━━━━━━"},
	{name: "SIMPLE_HEAVY", box: SIMPLE_HEAVY, str: "    \n    \n ━━ \n    \n    \n ━━ \n    \n    \n", fields: "        ━━         ━━        ", ascii: false, widths: []int{1, 2},
		top: "      ", bottom: "      ",
		head: " ━━━━ ", row: "      ", mid: "      ", foot: " ━━━━ ",
		headNoEdge: "━━━━", rowNoEdge: "    ", midNoEdge: "    ", footNoEdge: "━━━━"},
	{name: "SIMPLE_HEAVY", box: SIMPLE_HEAVY, str: "    \n    \n ━━ \n    \n    \n ━━ \n    \n    \n", fields: "        ━━         ━━        ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE_HEAVY", box: SIMPLE_HEAVY, str: "    \n    \n ━━ \n    \n    \n ━━ \n    \n    \n", fields: "        ━━         ━━        ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "SIMPLE_HEAVY", box: SIMPLE_HEAVY, str: "    \n    \n ━━ \n    \n    \n ━━ \n    \n    \n", fields: "        ━━         ━━        ", ascii: false, widths: []int{-1, 2},
		top: "     ", bottom: "     ",
		head: " ━━━ ", row: "     ", mid: "     ", foot: " ━━━ ",
		headNoEdge: "━━━", rowNoEdge: "   ", midNoEdge: "   ", footNoEdge: "━━━"},
	{name: "HORIZONTALS", box: HORIZONTALS, str: " ── \n    \n ── \n    \n ── \n ── \n    \n ── \n", fields: " ──     ──     ──  ──     ── ", ascii: false, widths: []int{3, 2, 1},
		top: " ──────── ", bottom: " ──────── ",
		head: " ──────── ", row: " ──────── ", mid: "          ", foot: " ──────── ",
		headNoEdge: "────────", rowNoEdge: "────────", midNoEdge: "        ", footNoEdge: "────────"},
	{name: "HORIZONTALS", box: HORIZONTALS, str: " ── \n    \n ── \n    \n ── \n ── \n    \n ── \n", fields: " ──     ──     ──  ──     ── ", ascii: false, widths: []int{1, 2},
		top: " ──── ", bottom: " ──── ",
		head: " ──── ", row: " ──── ", mid: "      ", foot: " ──── ",
		headNoEdge: "────", rowNoEdge: "────", midNoEdge: "    ", footNoEdge: "────"},
	{name: "HORIZONTALS", box: HORIZONTALS, str: " ── \n    \n ── \n    \n ── \n ── \n    \n ── \n", fields: " ──     ──     ──  ──     ── ", ascii: false, widths: []int{},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HORIZONTALS", box: HORIZONTALS, str: " ── \n    \n ── \n    \n ── \n ── \n    \n ── \n", fields: " ──     ──     ──  ──     ── ", ascii: false, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "  ", row: "  ", mid: "  ", foot: "  ",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HORIZONTALS", box: HORIZONTALS, str: " ── \n    \n ── \n    \n ── \n ── \n    \n ── \n", fields: " ──     ──     ──  ──     ── ", ascii: false, widths: []int{-1, 2},
		top: " ─── ", bottom: " ─── ",
		head: " ─── ", row: " ─── ", mid: "     ", foot: " ─── ",
		headNoEdge: "───", rowNoEdge: "───", midNoEdge: "   ", footNoEdge: "───"},
	{name: "ROUNDED", box: ROUNDED, str: "╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n", fields: "╭─┬╮│││├─┼┤│││├─┼┤├─┼┤│││╰─┴╯", ascii: false, widths: []int{3, 2, 1},
		top: "╭───┬──┬─╮", bottom: "╰───┴──┴─╯",
		head: "├───┼──┼─┤", row: "├───┼──┼─┤", mid: "│   │  │ │", foot: "├───┼──┼─┤",
		headNoEdge: "───┼──┼─", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "ROUNDED", box: ROUNDED, str: "╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n", fields: "╭─┬╮│││├─┼┤│││├─┼┤├─┼┤│││╰─┴╯", ascii: false, widths: []int{1, 2},
		top: "╭─┬──╮", bottom: "╰─┴──╯",
		head: "├─┼──┤", row: "├─┼──┤", mid: "│ │  │", foot: "├─┼──┤",
		headNoEdge: "─┼──", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "ROUNDED", box: ROUNDED, str: "╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n", fields: "╭─┬╮│││├─┼┤│││├─┼┤├─┼┤│││╰─┴╯", ascii: false, widths: []int{},
		top: "╭╮", bottom: "╰╯",
		head: "├┤", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ROUNDED", box: ROUNDED, str: "╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n", fields: "╭─┬╮│││├─┼┤│││├─┼┤├─┼┤│││╰─┴╯", ascii: false, widths: []int{0},
		top: "╭╮", bottom: "╰╯",
		head: "├┤", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "ROUNDED", box: ROUNDED, str: "╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n", fields: "╭─┬╮│││├─┼┤│││├─┼┤├─┼┤│││╰─┴╯", ascii: false, widths: []int{-1, 2},
		top: "╭┬──╮", bottom: "╰┴──╯",
		head: "├┼──┤", row: "├┼──┤", mid: "││  │", foot: "├┼──┤",
		headNoEdge: "┼──", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "HEAVY", box: HEAVY, str: "┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n", fields: "┏━┳┓┃┃┃┣━╋┫┃┃┃┣━╋┫┣━╋┫┃┃┃┗━┻┛", ascii: false, widths: []int{3, 2, 1},
		top: "┏━━━┳━━┳━┓", bottom: "┗━━━┻━━┻━┛",
		head: "┣━━━╋━━╋━┫", row: "┣━━━╋━━╋━┫", mid: "┃   ┃  ┃ ┃", foot: "┣━━━╋━━╋━┫",
		headNoEdge: "━━━╋━━╋━", rowNoEdge: "━━━╋━━╋━", midNoEdge: "   ┃  ┃ ", footNoEdge: "━━━╋━━╋━"},
	{name: "HEAVY", box: HEAVY, str: "┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n", fields: "┏━┳┓┃┃┃┣━╋┫┃┃┃┣━╋┫┣━╋┫┃┃┃┗━┻┛", ascii: false, widths: []int{1, 2},
		top: "┏━┳━━┓", bottom: "┗━┻━━┛",
		head: "┣━╋━━┫", row: "┣━╋━━┫", mid: "┃ ┃  ┃", foot: "┣━╋━━┫",
		headNoEdge: "━╋━━", rowNoEdge: "━╋━━", midNoEdge: " ┃  ", footNoEdge: "━╋━━"},
	{name: "HEAVY", box: HEAVY, str: "┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n", fields: "┏━┳┓┃┃┃┣━╋┫┃┃┃┣━╋┫┣━╋┫┃┃┃┗━┻┛", ascii: false, widths: []int{},
		top: "┏┓", bottom: "┗┛",
		head: "┣┫", row: "┣┫", mid: "┃┃", foot: "┣┫",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY", box: HEAVY, str: "┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n", fields: "┏━┳┓┃┃┃┣━╋┫┃┃┃┣━╋┫┣━╋┫┃┃┃┗━┻┛", ascii: false, widths: []int{0},
		top: "┏┓", bottom: "┗┛",
		head: "┣┫", row: "┣┫", mid: "┃┃", foot: "┣┫",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY", box: HEAVY, str: "┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n", fields: "┏━┳┓┃┃┃┣━╋┫┃┃┃┣━╋┫┣━╋┫┃┃┃┗━┻┛", ascii: false, widths: []int{-1, 2},
		top: "┏┳━━┓", bottom: "┗┻━━┛",
		head: "┣╋━━┫", row: "┣╋━━┫", mid: "┃┃  ┃", foot: "┣╋━━┫",
		headNoEdge: "╋━━", rowNoEdge: "╋━━", midNoEdge: "┃  ", footNoEdge: "╋━━"},
	{name: "HEAVY_EDGE", box: HEAVY_EDGE, str: "┏━┯┓\n┃ │┃\n┠─┼┨\n┃ │┃\n┠─┼┨\n┠─┼┨\n┃ │┃\n┗━┷┛\n", fields: "┏━┯┓┃│┃┠─┼┨┃│┃┠─┼┨┠─┼┨┃│┃┗━┷┛", ascii: false, widths: []int{3, 2, 1},
		top: "┏━━━┯━━┯━┓", bottom: "┗━━━┷━━┷━┛",
		head: "┠───┼──┼─┨", row: "┠───┼──┼─┨", mid: "┃   │  │ ┃", foot: "┠───┼──┼─┨",
		headNoEdge: "───┼──┼─", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "HEAVY_EDGE", box: HEAVY_EDGE, str: "┏━┯┓\n┃ │┃\n┠─┼┨\n┃ │┃\n┠─┼┨\n┠─┼┨\n┃ │┃\n┗━┷┛\n", fields: "┏━┯┓┃│┃┠─┼┨┃│┃┠─┼┨┠─┼┨┃│┃┗━┷┛", ascii: false, widths: []int{1, 2},
		top: "┏━┯━━┓", bottom: "┗━┷━━┛",
		head: "┠─┼──┨", row: "┠─┼──┨", mid: "┃ │  ┃", foot: "┠─┼──┨",
		headNoEdge: "─┼──", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "HEAVY_EDGE", box: HEAVY_EDGE, str: "┏━┯┓\n┃ │┃\n┠─┼┨\n┃ │┃\n┠─┼┨\n┠─┼┨\n┃ │┃\n┗━┷┛\n", fields: "┏━┯┓┃│┃┠─┼┨┃│┃┠─┼┨┠─┼┨┃│┃┗━┷┛", ascii: false, widths: []int{},
		top: "┏┓", bottom: "┗┛",
		head: "┠┨", row: "┠┨", mid: "┃┃", foot: "┠┨",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY_EDGE", box: HEAVY_EDGE, str: "┏━┯┓\n┃ │┃\n┠─┼┨\n┃ │┃\n┠─┼┨\n┠─┼┨\n┃ │┃\n┗━┷┛\n", fields: "┏━┯┓┃│┃┠─┼┨┃│┃┠─┼┨┠─┼┨┃│┃┗━┷┛", ascii: false, widths: []int{0},
		top: "┏┓", bottom: "┗┛",
		head: "┠┨", row: "┠┨", mid: "┃┃", foot: "┠┨",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY_EDGE", box: HEAVY_EDGE, str: "┏━┯┓\n┃ │┃\n┠─┼┨\n┃ │┃\n┠─┼┨\n┠─┼┨\n┃ │┃\n┗━┷┛\n", fields: "┏━┯┓┃│┃┠─┼┨┃│┃┠─┼┨┠─┼┨┃│┃┗━┷┛", ascii: false, widths: []int{-1, 2},
		top: "┏┯━━┓", bottom: "┗┷━━┛",
		head: "┠┼──┨", row: "┠┼──┨", mid: "┃│  ┃", foot: "┠┼──┨",
		headNoEdge: "┼──", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "HEAVY_HEAD", box: HEAVY_HEAD, str: "┏━┳┓\n┃ ┃┃\n┡━╇┩\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┏━┳┓┃┃┃┡━╇┩│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{3, 2, 1},
		top: "┏━━━┳━━┳━┓", bottom: "└───┴──┴─┘",
		head: "┡━━━╇━━╇━┩", row: "├───┼──┼─┤", mid: "│   │  │ │", foot: "├───┼──┼─┤",
		headNoEdge: "━━━╇━━╇━", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "HEAVY_HEAD", box: HEAVY_HEAD, str: "┏━┳┓\n┃ ┃┃\n┡━╇┩\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┏━┳┓┃┃┃┡━╇┩│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{1, 2},
		top: "┏━┳━━┓", bottom: "└─┴──┘",
		head: "┡━╇━━┩", row: "├─┼──┤", mid: "│ │  │", foot: "├─┼──┤",
		headNoEdge: "━╇━━", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "HEAVY_HEAD", box: HEAVY_HEAD, str: "┏━┳┓\n┃ ┃┃\n┡━╇┩\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┏━┳┓┃┃┃┡━╇┩│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{},
		top: "┏┓", bottom: "└┘",
		head: "┡┩", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY_HEAD", box: HEAVY_HEAD, str: "┏━┳┓\n┃ ┃┃\n┡━╇┩\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┏━┳┓┃┃┃┡━╇┩│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{0},
		top: "┏┓", bottom: "└┘",
		head: "┡┩", row: "├┤", mid: "││", foot: "├┤",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "HEAVY_HEAD", box: HEAVY_HEAD, str: "┏━┳┓\n┃ ┃┃\n┡━╇┩\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n", fields: "┏━┳┓┃┃┃┡━╇┩│││├─┼┤├─┼┤│││└─┴┘", ascii: false, widths: []int{-1, 2},
		top: "┏┳━━┓", bottom: "└┴──┘",
		head: "┡╇━━┩", row: "├┼──┤", mid: "││  │", foot: "├┼──┤",
		headNoEdge: "╇━━", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "DOUBLE", box: DOUBLE, str: "╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n", fields: "╔═╦╗║║║╠═╬╣║║║╠═╬╣╠═╬╣║║║╚═╩╝", ascii: false, widths: []int{3, 2, 1},
		top: "╔═══╦══╦═╗", bottom: "╚═══╩══╩═╝",
		head: "╠═══╬══╬═╣", row: "╠═══╬══╬═╣", mid: "║   ║  ║ ║", foot: "╠═══╬══╬═╣",
		headNoEdge: "═══╬══╬═", rowNoEdge: "═══╬══╬═", midNoEdge: "   ║  ║ ", footNoEdge: "═══╬══╬═"},
	{name: "DOUBLE", box: DOUBLE, str: "╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n", fields: "╔═╦╗║║║╠═╬╣║║║╠═╬╣╠═╬╣║║║╚═╩╝", ascii: false, widths: []int{1, 2},
		top: "╔═╦══╗", bottom: "╚═╩══╝",
		head: "╠═╬══╣", row: "╠═╬══╣", mid: "║ ║  ║", foot: "╠═╬══╣",
		headNoEdge: "═╬══", rowNoEdge: "═╬══", midNoEdge: " ║  ", footNoEdge: "═╬══"},
	{name: "DOUBLE", box: DOUBLE, str: "╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n", fields: "╔═╦╗║║║╠═╬╣║║║╠═╬╣╠═╬╣║║║╚═╩╝", ascii: false, widths: []int{},
		top: "╔╗", bottom: "╚╝",
		head: "╠╣", row: "╠╣", mid: "║║", foot: "╠╣",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "DOUBLE", box: DOUBLE, str: "╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n", fields: "╔═╦╗║║║╠═╬╣║║║╠═╬╣╠═╬╣║║║╚═╩╝", ascii: false, widths: []int{0},
		top: "╔╗", bottom: "╚╝",
		head: "╠╣", row: "╠╣", mid: "║║", foot: "╠╣",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "DOUBLE", box: DOUBLE, str: "╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n", fields: "╔═╦╗║║║╠═╬╣║║║╠═╬╣╠═╬╣║║║╚═╩╝", ascii: false, widths: []int{-1, 2},
		top: "╔╦══╗", bottom: "╚╩══╝",
		head: "╠╬══╣", row: "╠╬══╣", mid: "║║  ║", foot: "╠╬══╣",
		headNoEdge: "╬══", rowNoEdge: "╬══", midNoEdge: "║  ", footNoEdge: "╬══"},
	{name: "DOUBLE_EDGE", box: DOUBLE_EDGE, str: "╔═╤╗\n║ │║\n╟─┼╢\n║ │║\n╟─┼╢\n╟─┼╢\n║ │║\n╚═╧╝\n", fields: "╔═╤╗║│║╟─┼╢║│║╟─┼╢╟─┼╢║│║╚═╧╝", ascii: false, widths: []int{3, 2, 1},
		top: "╔═══╤══╤═╗", bottom: "╚═══╧══╧═╝",
		head: "╟───┼──┼─╢", row: "╟───┼──┼─╢", mid: "║   │  │ ║", foot: "╟───┼──┼─╢",
		headNoEdge: "───┼──┼─", rowNoEdge: "───┼──┼─", midNoEdge: "   │  │ ", footNoEdge: "───┼──┼─"},
	{name: "DOUBLE_EDGE", box: DOUBLE_EDGE, str: "╔═╤╗\n║ │║\n╟─┼╢\n║ │║\n╟─┼╢\n╟─┼╢\n║ │║\n╚═╧╝\n", fields: "╔═╤╗║│║╟─┼╢║│║╟─┼╢╟─┼╢║│║╚═╧╝", ascii: false, widths: []int{1, 2},
		top: "╔═╤══╗", bottom: "╚═╧══╝",
		head: "╟─┼──╢", row: "╟─┼──╢", mid: "║ │  ║", foot: "╟─┼──╢",
		headNoEdge: "─┼──", rowNoEdge: "─┼──", midNoEdge: " │  ", footNoEdge: "─┼──"},
	{name: "DOUBLE_EDGE", box: DOUBLE_EDGE, str: "╔═╤╗\n║ │║\n╟─┼╢\n║ │║\n╟─┼╢\n╟─┼╢\n║ │║\n╚═╧╝\n", fields: "╔═╤╗║│║╟─┼╢║│║╟─┼╢╟─┼╢║│║╚═╧╝", ascii: false, widths: []int{},
		top: "╔╗", bottom: "╚╝",
		head: "╟╢", row: "╟╢", mid: "║║", foot: "╟╢",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "DOUBLE_EDGE", box: DOUBLE_EDGE, str: "╔═╤╗\n║ │║\n╟─┼╢\n║ │║\n╟─┼╢\n╟─┼╢\n║ │║\n╚═╧╝\n", fields: "╔═╤╗║│║╟─┼╢║│║╟─┼╢╟─┼╢║│║╚═╧╝", ascii: false, widths: []int{0},
		top: "╔╗", bottom: "╚╝",
		head: "╟╢", row: "╟╢", mid: "║║", foot: "╟╢",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "DOUBLE_EDGE", box: DOUBLE_EDGE, str: "╔═╤╗\n║ │║\n╟─┼╢\n║ │║\n╟─┼╢\n╟─┼╢\n║ │║\n╚═╧╝\n", fields: "╔═╤╗║│║╟─┼╢║│║╟─┼╢╟─┼╢║│║╚═╧╝", ascii: false, widths: []int{-1, 2},
		top: "╔╤══╗", bottom: "╚╧══╝",
		head: "╟┼──╢", row: "╟┼──╢", mid: "║│  ║", foot: "╟┼──╢",
		headNoEdge: "┼──", rowNoEdge: "┼──", midNoEdge: "│  ", footNoEdge: "┼──"},
	{name: "MARKDOWN", box: MARKDOWN, str: "    \n| ||\n|-||\n| ||\n|-||\n|-||\n| ||\n    \n", fields: "    ||||-||||||-|||-|||||    ", ascii: true, widths: []int{3, 2, 1},
		top: "          ", bottom: "          ",
		head: "|---|--|-|", row: "|---|--|-|", mid: "|   |  | |", foot: "|---|--|-|",
		headNoEdge: "---|--|-", rowNoEdge: "---|--|-", midNoEdge: "   |  | ", footNoEdge: "---|--|-"},
	{name: "MARKDOWN", box: MARKDOWN, str: "    \n| ||\n|-||\n| ||\n|-||\n|-||\n| ||\n    \n", fields: "    ||||-||||||-|||-|||||    ", ascii: true, widths: []int{1, 2},
		top: "      ", bottom: "      ",
		head: "|-|--|", row: "|-|--|", mid: "| |  |", foot: "|-|--|",
		headNoEdge: "-|--", rowNoEdge: "-|--", midNoEdge: " |  ", footNoEdge: "-|--"},
	{name: "MARKDOWN", box: MARKDOWN, str: "    \n| ||\n|-||\n| ||\n|-||\n|-||\n| ||\n    \n", fields: "    ||||-||||||-|||-|||||    ", ascii: true, widths: []int{},
		top: "  ", bottom: "  ",
		head: "||", row: "||", mid: "||", foot: "||",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MARKDOWN", box: MARKDOWN, str: "    \n| ||\n|-||\n| ||\n|-||\n|-||\n| ||\n    \n", fields: "    ||||-||||||-|||-|||||    ", ascii: true, widths: []int{0},
		top: "  ", bottom: "  ",
		head: "||", row: "||", mid: "||", foot: "||",
		headNoEdge: "", rowNoEdge: "", midNoEdge: "", footNoEdge: ""},
	{name: "MARKDOWN", box: MARKDOWN, str: "    \n| ||\n|-||\n| ||\n|-||\n|-||\n| ||\n    \n", fields: "    ||||-||||||-|||-|||||    ", ascii: true, widths: []int{-1, 2},
		top: "     ", bottom: "     ",
		head: "||--|", row: "||--|", mid: "||  |", foot: "||--|",
		headNoEdge: "|--", rowNoEdge: "|--", midNoEdge: "|  ", footNoEdge: "|--"},
}
