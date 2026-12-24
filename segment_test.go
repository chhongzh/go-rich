package rich

import (
	"reflect"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func segTestStyle(t *testing.T, definition string) *Style {
	t.Helper()
	style, err := ParseStyle(definition)
	if err != nil {
		t.Fatalf("ParseStyle(%q) failed: %v", definition, err)
	}
	return &style
}

func segTestPtr(style Style) *Style {
	return &style
}

func segTestHome() ControlCode {
	return NewControlCode(ControlTypeHome, 0)
}

func segTestAssertSegments(t *testing.T, got, want []Segment) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("segment count: got %d (%#v), want %d (%#v)", len(got), got, len(want), want)
	}
	for index := range want {
		if !got[index].Equal(want[index]) {
			t.Errorf("segment %d:\n got: %s\nwant: %s", index, got[index].Repr(), want[index].Repr())
		}
	}
}

func segTestAssertLines(t *testing.T, got, want [][]Segment) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("line count: got %d (%#v), want %d (%#v)", len(got), got, len(want), want)
	}
	for index := range want {
		if len(got[index]) != len(want[index]) {
			t.Fatalf("line %d segment count: got %d (%#v), want %d (%#v)",
				index, len(got[index]), got[index], len(want[index]), want[index])
		}
		for segmentIndex := range want[index] {
			if !got[index][segmentIndex].Equal(want[index][segmentIndex]) {
				t.Errorf("line %d segment %d:\n got: %s\nwant: %s",
					index, segmentIndex,
					got[index][segmentIndex].Repr(), want[index][segmentIndex].Repr())
			}
		}
	}
}

// ---------------------------------------------------------------------------
// ControlType
// ---------------------------------------------------------------------------

func TestControlTypeValues(t *testing.T) {
	want := []struct {
		controlType ControlType
		name        string
		value       int
	}{
		{ControlTypeBell, "BELL", 1},
		{ControlTypeCarriageReturn, "CARRIAGE_RETURN", 2},
		{ControlTypeHome, "HOME", 3},
		{ControlTypeClear, "CLEAR", 4},
		{ControlTypeShowCursor, "SHOW_CURSOR", 5},
		{ControlTypeHideCursor, "HIDE_CURSOR", 6},
		{ControlTypeEnableAltScreen, "ENABLE_ALT_SCREEN", 7},
		{ControlTypeDisableAltScreen, "DISABLE_ALT_SCREEN", 8},
		{ControlTypeCursorUp, "CURSOR_UP", 9},
		{ControlTypeCursorDown, "CURSOR_DOWN", 10},
		{ControlTypeCursorForward, "CURSOR_FORWARD", 11},
		{ControlTypeCursorBackward, "CURSOR_BACKWARD", 12},
		{ControlTypeCursorMoveToColumn, "CURSOR_MOVE_TO_COLUMN", 13},
		{ControlTypeCursorMoveTo, "CURSOR_MOVE_TO", 14},
		{ControlTypeEraseInLine, "ERASE_IN_LINE", 15},
		{ControlTypeSetWindowTitle, "SET_WINDOW_TITLE", 16},
	}
	for _, tc := range want {
		if int(tc.controlType) != tc.value {
			t.Errorf("value of %s: got %d, want %d", tc.name, int(tc.controlType), tc.value)
		}
		if got := tc.controlType.Name(); got != tc.name {
			t.Errorf("Name() of %d: got %q, want %q", tc.value, got, tc.name)
		}
		wantRepr := "<ControlType." + tc.name + ": " + itoa(tc.value) + ">"
		if got := tc.controlType.Repr(); got != wantRepr {
			t.Errorf("Repr() of %s: got %q, want %q", tc.name, got, wantRepr)
		}
		if got := tc.controlType.String(); got != itoa(tc.value) {
			t.Errorf("String() of %s: got %q, want %q", tc.name, got, itoa(tc.value))
		}
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

func TestControlTypeUnknown(t *testing.T) {
	if got := ControlType(0).Name(); got != "" {
		t.Errorf("Name() of 0: got %q, want empty", got)
	}
	if got := ControlType(99).Name(); got != "" {
		t.Errorf("Name() of 99: got %q, want empty", got)
	}
	if got := ControlType(99).Repr(); got != "<ControlType: 99>" {
		t.Errorf("Repr() of 99: got %q", got)
	}
	if got := ControlType(99).String(); got != "99" {
		t.Errorf("String() of 99: got %q", got)
	}
}

func TestControlCode(t *testing.T) {
	home := NewControlCode(ControlTypeHome, 0)
	if home.Type != ControlTypeHome {
		t.Errorf("Type: got %v, want HOME", home.Type)
	}
	if !home.Equal(ControlCode{Type: ControlTypeHome, Params: []any{0}}) {
		t.Errorf("Equal: expected equal control codes")
	}
	if home.Equal(ControlCode{Type: ControlTypeHome}) {
		t.Errorf("Equal: different parameter counts should differ")
	}
	if home.Equal(NewControlCode(ControlTypeClear, 0)) {
		t.Errorf("Equal: different types should differ")
	}
	if home.Equal(NewControlCode(ControlTypeHome, 1)) {
		t.Errorf("Equal: different parameter values should differ")
	}
	if NewControlCode(ControlTypeSetWindowTitle, "a").Equal(NewControlCode(ControlTypeSetWindowTitle, "b")) {
		t.Errorf("Equal: different string parameters should differ")
	}
	if !NewControlCode(ControlTypeBell).Equal(ControlCode{Type: ControlTypeBell}) {
		t.Errorf("Equal: nil and empty params should differ in length only")
	}

	cases := []struct {
		code ControlCode
		repr string
	}{
		{NewControlCode(ControlTypeBell), "(<ControlType.BELL: 1>,)"},
		{NewControlCode(ControlTypeHome, 0), "(<ControlType.HOME: 3>, 0)"},
		{NewControlCode(ControlTypeCursorMoveTo, 5, 10), "(<ControlType.CURSOR_MOVE_TO: 14>, 5, 10)"},
		{NewControlCode(ControlTypeSetWindowTitle, "hi"), "(<ControlType.SET_WINDOW_TITLE: 16>, 'hi')"},
		{NewControlCode(ControlTypeSetWindowTitle, nil), "(<ControlType.SET_WINDOW_TITLE: 16>, None)"},
		{NewControlCode(ControlTypeBell, true), "(<ControlType.BELL: 1>, True)"},
		{NewControlCode(ControlTypeBell, false), "(<ControlType.BELL: 1>, False)"},
		{NewControlCode(ControlTypeBell, 1.5), "(<ControlType.BELL: 1>, 1.5)"},
	}
	for _, tc := range cases {
		if got := tc.code.Repr(); got != tc.repr {
			t.Errorf("Repr() of %+v: got %q, want %q", tc.code, got, tc.repr)
		}
		if got := tc.code.String(); got != tc.repr {
			t.Errorf("String() of %+v: got %q, want %q", tc.code, got, tc.repr)
		}
	}
}

// ---------------------------------------------------------------------------
// Segment basics
// ---------------------------------------------------------------------------

func TestSegmentCellLength(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name    string
		segment Segment
		want    int
	}{
		{"empty", Segment{}, 0},
		{"ascii", Segment{Text: "foo"}, 3},
		{"styled", Segment{Text: "foo", Style: bold}, 3},
		{"wide", Segment{Text: "あい"}, 4},
		{"emoji", Segment{Text: "💩"}, 2},
		{"control", Segment{Text: "foo", Style: bold, Control: []ControlCode{segTestHome()}}, 0},
		{"empty control list", Segment{Text: "foo", Style: bold, Control: []ControlCode{}}, 3},
		{"control text", Segment{Text: "\x1b[H", Control: []ControlCode{{Type: ControlTypeHome}}}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.segment.CellLength(); got != tc.want {
				t.Errorf("CellLength(): got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSegmentIsControl(t *testing.T) {
	bold := segTestStyle(t, "bold")
	if (Segment{Text: "foo", Style: bold}).IsControl() {
		t.Errorf("segment without control list should not be a control segment")
	}
	if !(Segment{Text: "foo", Style: bold, Control: []ControlCode{}}).IsControl() {
		t.Errorf("segment with empty non-nil control list should be a control segment")
	}
	if !(Segment{Text: "foo", Style: bold, Control: []ControlCode{segTestHome()}}).IsControl() {
		t.Errorf("segment with control codes should be a control segment")
	}
}

func TestSegmentBool(t *testing.T) {
	if !(Segment{Text: "foo"}).Bool() {
		t.Errorf("segment with text should be true")
	}
	if (Segment{}).Bool() {
		t.Errorf("segment without text should be false")
	}
	if (Segment{Text: "", Control: []ControlCode{segTestHome()}}).Bool() {
		t.Errorf("segment without text should be false even with control codes")
	}
}

func TestSegmentEqual(t *testing.T) {
	bold := segTestStyle(t, "bold")
	a := Segment{Text: "foo", Style: bold, Control: []ControlCode{segTestHome()}}
	b := Segment{Text: "foo", Style: segTestStyle(t, "bold"), Control: []ControlCode{segTestHome()}}
	if !a.Equal(b) {
		t.Errorf("equal segments should compare equal")
	}
	if a.Equal(Segment{Text: "foo", Style: bold}) {
		t.Errorf("nil control should differ from non-nil control")
	}
	if (Segment{Text: "foo"}).Equal(Segment{Text: "foo", Style: segTestPtr(NullStyle())}) {
		t.Errorf("nil style should differ from NullStyle instance")
	}
	if !(Segment{Text: "foo"}).Equal(Segment{Text: "foo", Control: nil}) {
		t.Errorf("identical segments should be equal")
	}
	if a.Equal(Segment{Text: "bar", Style: bold, Control: []ControlCode{segTestHome()}}) {
		t.Errorf("different text should differ")
	}
	if a.Equal(Segment{Text: "foo", Style: segTestStyle(t, "italic"), Control: []ControlCode{segTestHome()}}) {
		t.Errorf("different style should differ")
	}
	if a.Equal(Segment{Text: "foo", Style: bold, Control: []ControlCode{segTestHome(), segTestHome()}}) {
		t.Errorf("different control length should differ")
	}
	if a.Equal(Segment{Text: "foo", Style: bold, Control: []ControlCode{NewControlCode(ControlTypeHome, 1)}}) {
		t.Errorf("different control code should differ")
	}
}

func TestSegmentRepr(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		segment Segment
		want    string
	}{
		{Segment{Text: "foo"}, "Segment('foo')"},
		{
			Segment{Text: "foo", Control: []ControlCode{segTestHome()}},
			"Segment('foo', None, [(<ControlType.HOME: 3>, 0)])",
		},
		{Segment{Text: "foo", Style: bold}, "Segment('foo', Style(bold=True))"},
		{Segment{Text: "foo", Style: bold, Control: []ControlCode{}}, "Segment('foo', Style(bold=True), [])"},
		{Segment{Text: "foo", Control: []ControlCode{}}, "Segment('foo', None, [])"},
		{Segment{Text: "a\nb"}, "Segment('a\\nb')"},
		{
			Segment{Text: "foo", Control: []ControlCode{
				{Type: ControlTypeBell},
				NewControlCode(ControlTypeCursorMoveTo, 1, 2),
			}},
			"Segment('foo', None, [(<ControlType.BELL: 1>,), (<ControlType.CURSOR_MOVE_TO: 14>, 1, 2)])",
		},
	}
	for _, tc := range cases {
		if got := tc.segment.Repr(); got != tc.want {
			t.Errorf("Repr() (%#v):\n got: %s\nwant: %s", tc.segment, got, tc.want)
		}
		if got := tc.segment.GoString(); got != tc.want {
			t.Errorf("GoString():\n got: %s\nwant: %s", got, tc.want)
		}
	}
}

func TestSegmentLine(t *testing.T) {
	if got := SegmentLine(); !got.Equal(Segment{Text: "\n"}) {
		t.Errorf("SegmentLine(): got %s, want newline segment", got.Repr())
	}
	if got := Line(); !got.Equal(Segment{Text: "\n"}) {
		t.Errorf("Line(): got %s, want newline segment", got.Repr())
	}
}

// ---------------------------------------------------------------------------
// SplitCells
// ---------------------------------------------------------------------------

func TestSplitCells(t *testing.T) {
	cases := []struct {
		text  string
		cut   int
		left  string
		right string
	}{
		{"XX", 4, "XX", ""},
		{"X", 1, "X", ""},
		{"💩", 1, " ", " "},
		{"XY", 1, "X", "Y"},
		{"💩X", 1, " ", " X"},
		{"💩💩", 1, " ", " 💩"},
		{"X💩Y", 2, "X ", " Y"},
		{"X💩YZ", 2, "X ", " YZ"},
		{"X💩💩Z", 2, "X ", " 💩Z"},
		{"X💩💩Z", 3, "X💩", "💩Z"},
		{"X💩💩Z", 4, "X💩 ", " Z"},
		{"X💩💩Z", 5, "X💩💩", "Z"},
		{"X💩💩Z", 6, "X💩💩Z", ""},
		{"XYZABC💩💩", 6, "XYZABC", "💩💩"},
		{"XYZABC💩💩", 7, "XYZABC ", " 💩"},
		{"XYZABC💩💩", 8, "XYZABC💩", "💩"},
		{"XYZABC💩💩", 9, "XYZABC💩 ", " "},
		{"XYZABC💩💩", 10, "XYZABC💩💩", ""},
		{"💩💩💩💩💩", 3, "💩 ", " 💩💩💩"},
		{"💩💩💩💩💩", 4, "💩💩", "💩💩💩"},
		{"💩X💩Y💩Z💩A💩", 4, "💩X ", " Y💩Z💩A💩"},
		{"XYZABC", 4, "XYZA", "BC"},
		{"XYZABC", 5, "XYZAB", "C"},
		{"a1あ１１bcdaef", 9, "a1あ１１b", "cdaef"},
		{"foo", 0, "", "foo"},
		{"foo", 3, "foo", ""},
		{"foo", 5, "foo", ""},
		{"", 0, "", ""},
		{"あ", 0, "", "あ"},
		{"あ", 1, " ", " "},
		{"あ", 2, "あ", ""},
		{"あ", 5, "あ", ""},
		{"あい", 1, " ", " い"},
		{"あい", 2, "あ", "い"},
		{"あい", 3, "あ ", " "},
	}
	for _, tc := range cases {
		name := "split_" + tc.text + "_at_" + itoa(tc.cut)
		t.Run(name, func(t *testing.T) {
			left, right := SplitCells(Segment{Text: tc.text}, tc.cut)
			if left.Text != tc.left {
				t.Errorf("left text: got %q, want %q", left.Text, tc.left)
			}
			if right.Text != tc.right {
				t.Errorf("right text: got %q, want %q", right.Text, tc.right)
			}
			if got, want := CellLen(left.Text)+CellLen(right.Text), CellLen(tc.text); got != want && tc.cut <= want {
				// When the cut is within the text the total width is preserved.
				t.Errorf("cell width not preserved: got %d, want %d", got, want)
			}
		})
	}
}

func TestSplitCellsPreservesStyleAndControl(t *testing.T) {
	bold := segTestStyle(t, "bold")
	segment := Segment{Text: "foo", Style: bold, Control: []ControlCode{segTestHome()}}
	left, right := SplitCells(segment, 2)
	segTestAssertSegments(t, []Segment{left, right}, []Segment{
		{Text: "fo", Style: bold, Control: []ControlCode{segTestHome()}},
		{Text: "o", Style: bold, Control: []ControlCode{segTestHome()}},
	})

	// A wide-character segment with control codes has cell length 0, so every
	// non-negative cut returns the original segment and an empty segment.
	controlSegment := Segment{Text: "\x1b[1A", Control: []ControlCode{segTestHome()}}
	for _, cut := range []int{0, 1, 2} {
		left, right = SplitCells(controlSegment, cut)
		if !left.Equal(controlSegment) {
			t.Errorf("cut %d: left = %s, want original segment", cut, left.Repr())
		}
		if !right.Equal(Segment{Text: "", Control: []ControlCode{segTestHome()}}) {
			t.Errorf("cut %d: right = %s, want empty control segment", cut, right.Repr())
		}
	}

	// Split at or beyond the end returns the original segment and an empty one
	// carrying style and control.
	left, right = SplitCells(segment, 3)
	if !left.Equal(segment) {
		t.Errorf("cut 3: left = %s", left.Repr())
	}
	if !right.Equal(Segment{Text: "", Style: bold, Control: []ControlCode{segTestHome()}}) {
		t.Errorf("cut 3: right = %s", right.Repr())
	}
}

func TestSplitCellsNegativePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("expected panic for negative cut")
		}
	}()
	SplitCells(Segment{Text: "foo"}, -1)
}

func TestSplitCellsMixedWideText(t *testing.T) {
	// Mirrors test_split_cells_mixed: splitting at every cell position keeps
	// the cell widths exact.
	texts := []string{
		"早乙女リリエル (CV: 徳井青）",
		"メイド・イン・きゅんクチュアリ☆    ",
		"TVアニメ「メルクストーリア -無気力少年と瓶の中の少女-」 主題歌CD",
		"南無阿弥JKうらめしや?！     ",
		"メルク (CV: 水瀬いのり)     ",
		" メルク (CV: 水瀬いのり)     ",
		"  メルク (CV: 水瀬いのり)     ",
		"  メルク (CV: 水瀬いのり)      ",
	}
	for _, text := range texts {
		segment := Segment{Text: text}
		cellLength := segment.CellLength()
		for position := 0; position <= cellLength; position++ {
			left, right := SplitCells(segment, position)
			if got := CellLen(left.Text); got != position {
				t.Errorf("text %q position %d: left cell len %d", text, position, got)
			}
			if got := CellLen(right.Text); got != cellLength-position {
				t.Errorf("text %q position %d: right cell len %d, want %d", text, position, got, cellLength-position)
			}
		}
	}
}

func TestSplitCellsDoublesAndSingles(t *testing.T) {
	doubles := Segment{Text: strings.Repeat("早", 20)}
	for position := 1; position < doubles.CellLength(); position++ {
		left, right := SplitCells(doubles, position)
		if CellLen(left.Text) != position {
			t.Fatalf("doubles position %d: left cell len %d", position, CellLen(left.Text))
		}
		if CellLen(right.Text) != doubles.CellLength()-position {
			t.Fatalf("doubles position %d: right cell len %d", position, CellLen(right.Text))
		}
	}
	singles := Segment{Text: strings.Repeat("A", 20)}
	for position := 1; position < singles.CellLength(); position++ {
		left, right := SplitCells(singles, position)
		if left.Text != singles.Text[:position] {
			t.Fatalf("singles position %d: left %q", position, left.Text)
		}
		if right.Text != singles.Text[position:] {
			t.Fatalf("singles position %d: right %q", position, right.Text)
		}
	}
}

// ---------------------------------------------------------------------------
// ApplyStyle / FilterControl
// ---------------------------------------------------------------------------

func TestApplyStyle(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []Segment{
		{Text: "foo"},
		{Text: "bar", Style: bold},
	}

	// No style at all returns the input unchanged.
	got := ApplyStyle(segments, nil, nil)
	if len(got) != len(segments) || &got[0] != &segments[0] {
		t.Errorf("ApplyStyle with no styles should return the input slice unchanged")
	}
	got = ApplyStyle(segments, segTestPtr(NullStyle()), segTestPtr(NullStyle()))
	if &got[0] != &segments[0] {
		t.Errorf("ApplyStyle with null styles should return the input slice unchanged")
	}

	segTestAssertSegments(t, ApplyStyle(segments, italic, nil), []Segment{
		{Text: "foo", Style: italic},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})
	segTestAssertSegments(t, ApplyStyle(segments, nil, italic), []Segment{
		{Text: "foo", Style: italic},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})
	segTestAssertSegments(t, ApplyStyle(segments, bold, italic), []Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic")},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})

	// Control segments are never styled.
	controlled := []Segment{{Text: "foo", Style: bold, Control: []ControlCode{segTestHome()}}}
	segTestAssertSegments(t, ApplyStyle(controlled, italic, nil), []Segment{
		{Text: "foo", Style: nil, Control: []ControlCode{segTestHome()}},
	})
	segTestAssertSegments(t, ApplyStyle(controlled, nil, italic), []Segment{
		{Text: "foo", Style: nil, Control: []ControlCode{segTestHome()}},
	})

	// A segment with an empty (non-nil) control list counts as plain text for
	// styling and keeps its control list.
	emptyControl := []Segment{{Text: "foo", Style: bold, Control: []ControlCode{}}}
	segTestAssertSegments(t, ApplyStyle(emptyControl, italic, nil), []Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []ControlCode{}},
	})
	segTestAssertSegments(t, ApplyStyle(emptyControl, nil, italic), []Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []ControlCode{}},
	})
	segTestAssertSegments(t, ApplyStyle([]Segment{{Text: "foo", Control: []ControlCode{}}}, bold, italic), []Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []ControlCode{}},
	})
}

func TestFilterControl(t *testing.T) {
	home := segTestHome()
	segments := []Segment{
		{Text: "foo"},
		{Text: "bar", Control: []ControlCode{home}},
		{Text: "baz", Control: []ControlCode{}},
	}
	segTestAssertSegments(t, FilterControl(segments), []Segment{{Text: "foo"}, {Text: "baz", Control: []ControlCode{}}})
	segTestAssertSegments(t, FilterControl(segments, false), []Segment{{Text: "foo"}, {Text: "baz", Control: []ControlCode{}}})
	segTestAssertSegments(t, FilterControl(segments, true), []Segment{{Text: "bar", Control: []ControlCode{home}}})
	segTestAssertSegments(t, FilterControl(nil), []Segment{})
	if got := FilterControl(nil); got == nil {
		t.Errorf("FilterControl(nil) should return a non-nil slice")
	}
}

// ---------------------------------------------------------------------------
// SplitLines / SplitLinesTerminator / SplitAndCropLines
// ---------------------------------------------------------------------------

func TestSplitLines(t *testing.T) {
	home := segTestHome()
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name     string
		segments []Segment
		want     [][]Segment
	}{
		{
			"upstream",
			[]Segment{{Text: "Hello\nWorld"}},
			[][]Segment{{{Text: "Hello"}}, {{Text: "World"}}},
		},
		{
			"trailing newline",
			[]Segment{{Text: "Hello\n"}},
			[][]Segment{{{Text: "Hello"}}},
		},
		{
			"single newline",
			[]Segment{{Text: "\n"}},
			[][]Segment{{}},
		},
		{
			"leading newline",
			[]Segment{{Text: "\nfoo"}},
			[][]Segment{{}, {{Text: "foo"}}},
		},
		{
			"consecutive newlines",
			[]Segment{{Text: "a\n\nb"}},
			[][]Segment{{{Text: "a"}}, {}, {{Text: "b"}}},
		},
		{
			"empty text segment",
			[]Segment{{Text: ""}},
			[][]Segment{{{Text: ""}}},
		},
		{
			"style preserved",
			[]Segment{{Text: "a\nb", Style: bold}, {Text: "c", Style: bold}},
			[][]Segment{{{Text: "a", Style: bold}}, {{Text: "b", Style: bold}, {Text: "c", Style: bold}}},
		},
		{
			"control segment not split",
			[]Segment{{Text: "a\nb", Control: []ControlCode{home}}},
			[][]Segment{{{Text: "a\nb", Control: []ControlCode{home}}}},
		},
		{
			"empty control list treated as text",
			[]Segment{{Text: "Hello\n", Control: []ControlCode{}}, {Text: "X"}},
			[][]Segment{{{Text: "Hello"}}, {{Text: "X"}}},
		},
		{
			"empty input",
			nil,
			[][]Segment{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitLines(tc.segments)
			if got == nil {
				t.Errorf("SplitLines returned nil slice")
			}
			segTestAssertLines(t, got, tc.want)
		})
	}
}

func TestSplitLinesTerminator(t *testing.T) {
	home := segTestHome()
	cases := []struct {
		name     string
		segments []Segment
		want     []LineTerminator
	}{
		{
			"upstream",
			[]Segment{{Text: "Hello\nWorld"}},
			[]LineTerminator{
				{Line: []Segment{{Text: "Hello"}}, NewLine: true},
				{Line: []Segment{{Text: "World"}}, NewLine: false},
			},
		},
		{
			"single line",
			[]Segment{{Text: "Hello"}},
			[]LineTerminator{{Line: []Segment{{Text: "Hello"}}, NewLine: false}},
		},
		{
			"trailing newline",
			[]Segment{{Text: "Hello\n"}},
			[]LineTerminator{{Line: []Segment{{Text: "Hello"}}, NewLine: true}},
		},
		{
			"only newline",
			[]Segment{{Text: "\n"}},
			[]LineTerminator{{Line: []Segment{}, NewLine: true}},
		},
		{
			"consecutive newlines",
			[]Segment{{Text: "a\n\nb"}},
			[]LineTerminator{
				{Line: []Segment{{Text: "a"}}, NewLine: true},
				{Line: []Segment{}, NewLine: true},
				{Line: []Segment{{Text: "b"}}, NewLine: false},
			},
		},
		{
			"control segment with newline",
			[]Segment{{Text: "Hello\n", Control: []ControlCode{home}}, {Text: "X\n"}},
			[]LineTerminator{
				{Line: []Segment{{Text: "Hello\n", Control: []ControlCode{home}}, {Text: "X"}}, NewLine: true},
			},
		},
		{
			"empty input",
			nil,
			[]LineTerminator{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitLinesTerminator(tc.segments)
			if len(got) != len(tc.want) {
				t.Fatalf("count: got %d (%#v), want %d", len(got), got, len(tc.want))
			}
			for index := range tc.want {
				if got[index].NewLine != tc.want[index].NewLine {
					t.Errorf("entry %d NewLine: got %v, want %v", index, got[index].NewLine, tc.want[index].NewLine)
				}
				segTestAssertSegments(t, got[index].Line, tc.want[index].Line)
			}
		})
	}
}

func TestSplitAndCropLines(t *testing.T) {
	padStyle := segTestStyle(t, "green")
	bold := segTestStyle(t, "bold")
	home := segTestHome()
	cases := []struct {
		name     string
		segments []Segment
		length   int
		opts     []SegmentOption
		want     [][]Segment
	}{
		{
			name:     "upstream",
			segments: []Segment{{Text: "Hello\nWorld!\n"}, {Text: "foo"}},
			length:   4,
			want: [][]Segment{
				{{Text: "Hell"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
				{{Text: "foo"}, {Text: " "}},
			},
		},
		{
			name:     "style padding",
			segments: []Segment{{Text: "Hello\nWorld!\n"}, {Text: "foo"}},
			length:   4,
			opts:     []SegmentOption{WithSegmentStyle(padStyle)},
			want: [][]Segment{
				{{Text: "Hell"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
				{{Text: "foo"}, {Text: " ", Style: padStyle}},
			},
		},
		{
			name:     "pad false",
			segments: []Segment{{Text: "Hi\nWorld\n"}},
			length:   4,
			opts:     []SegmentOption{WithSegmentPad(false)},
			want: [][]Segment{
				{{Text: "Hi"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
			},
		},
		{
			name:     "include new lines false",
			segments: []Segment{{Text: "Hello\nX\n"}},
			length:   4,
			opts:     []SegmentOption{WithSegmentIncludeNewLines(false)},
			want: [][]Segment{
				{{Text: "Hell"}},
				{{Text: "X"}, {Text: "   "}},
			},
		},
		{
			name:     "control segment",
			segments: []Segment{{Text: "Hi", Control: []ControlCode{home}}},
			length:   4,
			want:     [][]Segment{{{Text: "Hi", Control: []ControlCode{home}}, {Text: "    "}}},
		},
		{
			name:     "style preserved in split pieces",
			segments: []Segment{{Text: "a\nb", Style: bold}},
			length:   3,
			opts:     []SegmentOption{WithSegmentPad(false)},
			want: [][]Segment{
				{{Text: "a", Style: bold}, {Text: "\n"}},
				{{Text: "b", Style: bold}},
			},
		},
		{
			name:     "no trailing line when no content",
			segments: []Segment{{Text: "abc\n"}},
			length:   4,
			opts:     []SegmentOption{WithSegmentPad(false)},
			want:     [][]Segment{{{Text: "abc"}, {Text: "\n"}}},
		},
		{
			name:     "empty segments",
			segments: nil,
			length:   4,
			want:     [][]Segment{},
		},
		{
			name:     "new line only segments",
			segments: []Segment{{Text: ""}},
			length:   4,
			opts:     []SegmentOption{WithSegmentPad(false)},
			want:     [][]Segment{{{Text: ""}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitAndCropLines(tc.segments, tc.length, tc.opts...)
			if got == nil {
				t.Errorf("SplitAndCropLines returned nil slice")
			}
			segTestAssertLines(t, got, tc.want)
		})
	}
}

// ---------------------------------------------------------------------------
// AdjustLineLength
// ---------------------------------------------------------------------------

func TestAdjustLineLength(t *testing.T) {
	foo := segTestStyle(t, "red")
	bar := segTestStyle(t, "green")
	home := segTestHome()
	cases := []struct {
		name   string
		line   []Segment
		length int
		opts   []SegmentOption
		want   []Segment
	}{
		{
			name:   "pad with style",
			line:   []Segment{{Text: "Hello", Style: foo}},
			length: 10,
			opts:   []SegmentOption{WithSegmentStyle(bar)},
			want:   []Segment{{Text: "Hello", Style: foo}, {Text: "     ", Style: bar}},
		},
		{
			name:   "crop across segments",
			line:   []Segment{{Text: "H"}, {Text: "ello, World!"}},
			length: 5,
			want:   []Segment{{Text: "H"}, {Text: "ello"}},
		},
		{
			name:   "exact length",
			line:   []Segment{{Text: "Hello"}},
			length: 5,
			want:   []Segment{{Text: "Hello"}},
		},
		{
			name:   "pad false short line",
			line:   []Segment{{Text: "Hello"}},
			length: 5,
			opts:   []SegmentOption{WithSegmentPad(false)},
			want:   []Segment{{Text: "Hello"}},
		},
		{
			name:   "pad false shorter than length",
			line:   []Segment{{Text: "Hi"}},
			length: 10,
			opts:   []SegmentOption{WithSegmentPad(false)},
			want:   []Segment{{Text: "Hi"}},
		},
		{
			name:   "crop to zero",
			line:   []Segment{{Text: "Hello"}},
			length: 0,
			want:   []Segment{{Text: ""}},
		},
		{
			name:   "crop exactly on segment boundary",
			line:   []Segment{{Text: "Hi"}, {Text: "There"}},
			length: 2,
			want:   []Segment{{Text: "Hi"}},
		},
		{
			name:   "crop into second segment",
			line:   []Segment{{Text: "Hi"}, {Text: "There"}},
			length: 3,
			want:   []Segment{{Text: "Hi"}, {Text: "T"}},
		},
		{
			name:   "control segment does not consume cells",
			line:   []Segment{{Text: "Hi"}, {Text: "", Control: []ControlCode{home}}},
			length: 3,
			want:   []Segment{{Text: "Hi"}, {Text: "", Control: []ControlCode{home}}, {Text: " "}},
		},
		{
			name:   "empty control list counts as empty text",
			line:   []Segment{{Text: "Hi"}, {Text: "", Control: []ControlCode{}}},
			length: 2,
			want:   []Segment{{Text: "Hi"}, {Text: "", Control: []ControlCode{}}},
		},
		{
			name:   "empty line padded",
			line:   nil,
			length: 3,
			want:   []Segment{{Text: "   "}},
		},
		{
			name:   "empty line pad false",
			line:   nil,
			length: 3,
			opts:   []SegmentOption{WithSegmentPad(false)},
			want:   []Segment{},
		},
		{
			name:   "wide characters cropped",
			line:   []Segment{{Text: "あいう"}},
			length: 3,
			want:   []Segment{{Text: "あ "}},
		},
		{
			name:   "wide characters padded",
			line:   []Segment{{Text: "あ"}},
			length: 4,
			want:   []Segment{{Text: "あ"}, {Text: "  "}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := AdjustLineLength(tc.line, tc.length, tc.opts...)
			if got == nil {
				t.Errorf("AdjustLineLength returned nil slice")
			}
			segTestAssertSegments(t, got, tc.want)
		})
	}

	// Padding uses the exact style pointer supplied.
	padded := AdjustLineLength([]Segment{{Text: "a"}}, 2, WithSegmentStyle(bar))
	if padded[1].Style != bar {
		t.Errorf("padding style should be the supplied style pointer")
	}
}

// ---------------------------------------------------------------------------
// GetLineLength / GetShape / SetShape
// ---------------------------------------------------------------------------

func TestGetLineLength(t *testing.T) {
	home := segTestHome()
	cases := []struct {
		name string
		line []Segment
		want int
	}{
		{"upstream", []Segment{{Text: "foo"}, {Text: "bar"}}, 6},
		{"empty", nil, 0},
		{"wide", []Segment{{Text: "あい"}}, 4},
		{"control ignored", []Segment{{Text: "foo", Control: []ControlCode{home}}, {Text: "bar"}}, 3},
		{"empty control counted", []Segment{{Text: "foo", Control: []ControlCode{}}}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GetLineLength(tc.line); got != tc.want {
				t.Errorf("GetLineLength(): got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGetShape(t *testing.T) {
	cases := []struct {
		name  string
		lines [][]Segment
		want  Size
	}{
		{"empty", nil, Size{0, 0}},
		{"upstream one line", [][]Segment{{{Text: "Hello"}}}, Size{5, 1}},
		{"upstream two lines", [][]Segment{{{Text: "Hello"}}, {{Text: "World!"}}}, Size{6, 2}},
		{"wide", [][]Segment{{{Text: "あ"}}, {{Text: "a"}}}, Size{2, 2}},
		{"control", [][]Segment{{{Text: "abc", Control: []ControlCode{segTestHome()}}}}, Size{0, 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GetShape(tc.lines); got != tc.want {
				t.Errorf("GetShape(): got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSetShape(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name  string
		lines [][]Segment
		width int
		opts  []SegmentOption
		want  [][]Segment
	}{
		{
			name:  "upstream default height",
			lines: [][]Segment{{{Text: "Hello"}}},
			width: 10,
			want:  [][]Segment{{{Text: "Hello"}, {Text: "     "}}},
		},
		{
			name:  "upstream height two",
			lines: [][]Segment{{{Text: "Hello"}}},
			width: 10,
			opts:  []SegmentOption{WithSegmentHeight(2)},
			want: [][]Segment{
				{{Text: "Hello"}, {Text: "     "}},
				{{Text: "          "}},
			},
		},
		{
			name:  "height zero means no change",
			lines: [][]Segment{{{Text: "Hello"}}},
			width: 3,
			opts:  []SegmentOption{WithSegmentHeight(0)},
			want:  [][]Segment{{{Text: "Hel"}}},
		},
		{
			// Python replaces the contents of lines[:height] with all adjusted
			// lines, so a height smaller than the line count does not truncate.
			name:  "height smaller than line count",
			lines: [][]Segment{{{Text: "Hello"}}, {{Text: "World!"}}},
			width: 10,
			opts:  []SegmentOption{WithSegmentHeight(1)},
			want: [][]Segment{
				{{Text: "Hello"}, {Text: "     "}},
				{{Text: "World!"}, {Text: "    "}},
			},
		},
		{
			name:  "negative height",
			lines: [][]Segment{{{Text: "Hello"}}, {{Text: "World!"}}},
			width: 3,
			opts:  []SegmentOption{WithSegmentHeight(-1)},
			want:  [][]Segment{{{Text: "Hel"}}, {{Text: "Wor"}}},
		},
		{
			name:  "style and new lines",
			lines: [][]Segment{{{Text: "Hi"}}},
			width: 4,
			opts:  []SegmentOption{WithSegmentHeight(2), WithSegmentStyle(bold), WithSegmentNewLines(true)},
			want: [][]Segment{
				{{Text: "Hi"}, {Text: "  ", Style: bold}},
				{{Text: "    \n", Style: bold}},
			},
		},
		{
			name:  "empty lines",
			lines: nil,
			width: 3,
			opts:  []SegmentOption{WithSegmentHeight(2), WithSegmentPad(false)},
			want:  nil, // checked separately below
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SetShape(tc.lines, tc.width, tc.opts...)
			if tc.name == "empty lines" {
				if len(got) != 2 {
					t.Fatalf("expected 2 blank lines, got %d", len(got))
				}
				segTestAssertLines(t, got, [][]Segment{
					{{Text: "   "}},
					{{Text: "   "}},
				})
				return
			}
			segTestAssertLines(t, got, tc.want)
		})
	}
}

// ---------------------------------------------------------------------------
// Simplify
// ---------------------------------------------------------------------------

func TestSimplify(t *testing.T) {
	red := segTestStyle(t, "red")
	blue := segTestStyle(t, "blue")
	bold := segTestStyle(t, "bold")
	home := segTestHome()

	cases := []struct {
		name     string
		segments []Segment
		want     []Segment
	}{
		{
			"plain",
			[]Segment{{Text: "Hello"}, {Text: " "}, {Text: "World!"}},
			[]Segment{{Text: "Hello World!"}},
		},
		{
			"styled",
			[]Segment{{Text: "Hello", Style: red}, {Text: " ", Style: red}, {Text: "World!", Style: blue}},
			[]Segment{{Text: "Hello ", Style: red}, {Text: "World!", Style: blue}},
		},
		{
			"empty",
			[]Segment{},
			[]Segment{},
		},
		{
			"equal styles different instances",
			[]Segment{{Text: "a", Style: bold}, {Text: "b", Style: segTestStyle(t, "bold")}},
			[]Segment{{Text: "ab", Style: bold}},
		},
		{
			"control segment merged with plain segment",
			[]Segment{{Text: "a", Control: []ControlCode{home}}, {Text: "b"}},
			[]Segment{{Text: "ab"}},
		},
		{
			"control segments not merged",
			[]Segment{
				{Text: "a", Control: []ControlCode{home}},
				{Text: "b", Control: []ControlCode{{Type: ControlTypeBell}}},
				{Text: "c"},
			},
			[]Segment{
				{Text: "a", Control: []ControlCode{home}},
				{Text: "bc"},
			},
		},
		{
			"empty control list merged",
			[]Segment{{Text: "a", Control: []ControlCode{}}, {Text: "b"}},
			[]Segment{{Text: "ab"}},
		},
		{
			"null style and nil style are different",
			[]Segment{{Text: "a", Style: segTestPtr(NullStyle())}, {Text: "b"}},
			[]Segment{{Text: "a", Style: segTestPtr(NullStyle())}, {Text: "b"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Simplify(tc.segments)
			if got == nil {
				t.Errorf("Simplify returned nil slice")
			}
			segTestAssertSegments(t, got, tc.want)
		})
	}
}

// ---------------------------------------------------------------------------
// StripLinks / StripStyles / RemoveColor
// ---------------------------------------------------------------------------

func TestStripStyles(t *testing.T) {
	bold := segTestStyle(t, "bold")
	home := segTestHome()
	segments := []Segment{{Text: "foo", Style: bold}}
	segTestAssertSegments(t, StripStyles(segments), []Segment{{Text: "foo"}})

	segTestAssertSegments(t,
		StripStyles([]Segment{{Text: "foo", Style: bold, Control: []ControlCode{}}}),
		[]Segment{{Text: "foo", Control: []ControlCode{}}})
	segTestAssertSegments(t,
		StripStyles([]Segment{{Text: "bar", Style: bold, Control: []ControlCode{home}}}),
		[]Segment{{Text: "bar", Control: []ControlCode{home}}})
}

func TestStripLinks(t *testing.T) {
	boldLink := segTestStyle(t, "bold link https://www.example.org")
	bold := segTestStyle(t, "bold")
	home := segTestHome()
	segments := []Segment{{Text: "foo", Style: boldLink}}
	segTestAssertSegments(t, StripLinks(segments), []Segment{{Text: "foo", Style: bold}})

	// Control segments are unchanged.
	segTestAssertSegments(t,
		StripLinks([]Segment{{Text: "foo", Style: boldLink, Control: []ControlCode{home}}}),
		[]Segment{{Text: "foo", Style: boldLink, Control: []ControlCode{home}}})
	// Segments without a style are unchanged.
	segTestAssertSegments(t,
		StripLinks([]Segment{{Text: "foo"}}),
		[]Segment{{Text: "foo"}})
	segTestAssertSegments(t,
		StripLinks([]Segment{{Text: "foo", Control: []ControlCode{}}}),
		[]Segment{{Text: "foo", Control: []ControlCode{}}})
	// A styled segment with an empty control list drops the empty control list.
	segTestAssertSegments(t,
		StripLinks([]Segment{{Text: "foo", Style: boldLink, Control: []ControlCode{}}}),
		[]Segment{{Text: "foo", Style: bold}})
	// The null style behaves like no style (result style nil).
	segTestAssertSegments(t,
		StripLinks([]Segment{{Text: "foo", Style: segTestPtr(NullStyle()), Control: []ControlCode{}}}),
		[]Segment{{Text: "foo"}})
}

func TestRemoveColor(t *testing.T) {
	boldRed := segTestStyle(t, "bold red")
	bold := segTestStyle(t, "bold")
	segments := []Segment{
		{Text: "foo", Style: boldRed},
		{Text: "bar"},
	}
	segTestAssertSegments(t, RemoveColor(segments), []Segment{
		{Text: "foo", Style: bold},
		{Text: "bar"},
	})

	// Control list is preserved.
	segTestAssertSegments(t,
		RemoveColor([]Segment{{Text: "foo", Style: boldRed, Control: []ControlCode{}}}),
		[]Segment{{Text: "foo", Style: bold, Control: []ControlCode{}}})
	// Null style becomes nil style.
	segTestAssertSegments(t,
		RemoveColor([]Segment{{Text: "foo", Style: segTestPtr(NullStyle()), Control: []ControlCode{}}}),
		[]Segment{{Text: "foo", Control: []ControlCode{}}})
	// Links survive removing color (without_color keeps the link).
	withLink := segTestStyle(t, "bold red link https://example.org")
	got := RemoveColor([]Segment{{Text: "foo", Style: withLink}})
	if len(got) != 1 || got[0].Style == nil || got[0].Style.Link == nil || *got[0].Style.Link != "https://example.org" {
		t.Errorf("RemoveColor should preserve links: %s", got[0].Repr())
	}
	if got[0].Style.Color != nil || got[0].Style.Bgcolor != nil {
		t.Errorf("RemoveColor should strip colors: %s", got[0].Repr())
	}
}

// ---------------------------------------------------------------------------
// Divide
// ---------------------------------------------------------------------------

func TestDivide(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []Segment{
		{Text: "Hello", Style: bold},
		{Text: " World!", Style: italic},
	}

	segTestAssertLines(t, Divide(segments, []int{}), [][]Segment{})
	segTestAssertLines(t, Divide(nil, []int{1}), [][]Segment{{}})
	segTestAssertLines(t, Divide(segments, []int{1}), [][]Segment{{{Text: "H", Style: bold}}})
	segTestAssertLines(t, Divide(segments, []int{1, 2}), [][]Segment{
		{{Text: "H", Style: bold}},
		{{Text: "e", Style: bold}},
	})
	segTestAssertLines(t, Divide(segments, []int{1, 2, 12}), [][]Segment{
		{{Text: "H", Style: bold}},
		{{Text: "e", Style: bold}},
		{{Text: "llo", Style: bold}, {Text: " World!", Style: italic}},
	})
	segTestAssertLines(t, Divide(segments, []int{4, 20}), [][]Segment{
		{{Text: "Hell", Style: bold}},
		{{Text: "o", Style: bold}, {Text: " World!", Style: italic}},
	})
}

func TestDivideEmoji(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []Segment{
		{Text: "Hello", Style: bold},
		{Text: "💩💩💩", Style: italic},
	}
	segTestAssertLines(t, Divide(segments, []int{7}), [][]Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩", Style: italic}},
	})
	segTestAssertLines(t, Divide(segments, []int{8}), [][]Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩 ", Style: italic}},
	})
	segTestAssertLines(t, Divide(segments, []int{9}), [][]Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩💩", Style: italic}},
	})
	segTestAssertLines(t, Divide(segments, []int{8, 11}), [][]Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩 ", Style: italic}},
		{{Text: " 💩", Style: italic}},
	})
	segTestAssertLines(t, Divide(segments, []int{9, 11}), [][]Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩💩", Style: italic}},
		{{Text: "💩", Style: italic}},
	})
}

func TestDivideEdge(t *testing.T) {
	segments := []Segment{{Text: "foo"}, {Text: "bar"}, {Text: "baz"}}
	segTestAssertLines(t, Divide(segments, []int{1, 3, 9}), [][]Segment{
		{{Text: "f"}},
		{{Text: "oo"}},
		{{Text: "bar"}, {Text: "baz"}},
	})

	boxSegments := []Segment{
		{Text: "╭─"},
		{Text: "────── Placeholder ───────"},
		{Text: "─╮"},
	}
	got := Divide(boxSegments, []int{30, 60})
	segTestAssertLines(t, got, [][]Segment{boxSegments, {}})

	// Zero cuts yield empty portions.
	segTestAssertLines(t, Divide([]Segment{{Text: "Hello"}}, []int{0, 0}), [][]Segment{{}, {}})
	segTestAssertLines(t, Divide([]Segment{{Text: "Hello"}}, []int{0, 1}), [][]Segment{{}, {{Text: "H"}}})
	// Negative cut is treated as the sentinel meaning "no more cuts".
	segTestAssertLines(t, Divide([]Segment{{Text: "Hello"}}, []int{-1}), [][]Segment{})
	// Empty text segments are skipped.
	segTestAssertLines(t, Divide([]Segment{{Text: "Hello"}, {Text: ""}}, []int{5}), [][]Segment{{{Text: "Hello"}}})
	segTestAssertLines(t, Divide([]Segment{{Text: "Hello"}, {Text: ""}}, []int{2}), [][]Segment{{{Text: "He"}}})
	segTestAssertLines(t, Divide([]Segment{{Text: ""}}, []int{1}), [][]Segment{{}})
	// Wide characters.
	segTestAssertLines(t, Divide([]Segment{{Text: "あい"}}, []int{1, 3}), [][]Segment{
		{{Text: " "}},
		{{Text: "  "}},
	})
	// Newline text is measured by cell length (newline has zero width).
	segTestAssertLines(t, Divide([]Segment{{Text: "a\nb"}}, []int{1}), [][]Segment{{{Text: "a"}}})
}

func TestDivideWithControlSegments(t *testing.T) {
	home := segTestHome()
	ctrl := func() Segment {
		return Segment{Text: "X", Control: []ControlCode{home}}
	}
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{2}),
		[][]Segment{{{Text: "ab"}}})
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{1, 3}),
		[][]Segment{
			{{Text: "a"}},
			{{Text: "b"}, ctrl(), {Text: "c"}},
		})
	segTestAssertLines(t,
		Divide([]Segment{ctrl(), {Text: "cd"}}, []int{1}),
		[][]Segment{{ctrl(), {Text: "c"}}})
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, ctrl()}, []int{2}),
		[][]Segment{{{Text: "ab"}}})
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, ctrl()}, []int{1, 2}),
		[][]Segment{{{Text: "a"}}, {{Text: "b"}}})
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{0, 2}),
		[][]Segment{{}, {{Text: "ab"}}})
	// Empty control segments with empty text are skipped entirely.
	emptyCtrl := Segment{Text: "", Control: []ControlCode{home}}
	segTestAssertLines(t,
		Divide([]Segment{{Text: "ab"}, emptyCtrl, {Text: "cd"}}, []int{3}),
		[][]Segment{{{Text: "ab"}, {Text: "c"}}})
}

// ---------------------------------------------------------------------------
// Segments / SegmentLines renderables
// ---------------------------------------------------------------------------

func TestSegmentsRenderable(t *testing.T) {
	segments := NewSegments([]Segment{{Text: "foo"}})
	got := segments.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{{Text: "foo"}})

	segments = NewSegments([]Segment{{Text: "foo"}}, true)
	got = segments.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{{Text: "foo"}, {Text: "\n"}})

	// Value literal is also a Renderable.
	var renderable Renderable = Segments{Segments: []Segment{{Text: "a"}, {Text: "b"}}, NewLines: true}
	got = renderable.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{
		{Text: "a"}, {Text: "\n"},
		{Text: "b"}, {Text: "\n"},
	})

	// The constructor copies the slice.
	input := []Segment{{Text: "foo"}}
	segments = NewSegments(input)
	input[0] = Segment{Text: "changed"}
	segTestAssertSegments(t, segments.Render(nil, ConsoleOptions{}), []Segment{{Text: "foo"}})

	// Empty renders nothing.
	got = NewSegments(nil).Render(nil, ConsoleOptions{})
	if len(got) != 0 || got == nil {
		t.Errorf("empty Segments should render an empty non-nil slice, got %#v", got)
	}
}

func TestSegmentLinesRenderable(t *testing.T) {
	lines := [][]Segment{
		{{Text: "hello"}, {Text: " "}, {Text: "world"}},
		{{Text: "foo"}},
	}
	segmentLines := NewSegmentLines(lines)
	got := segmentLines.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{
		{Text: "hello"}, {Text: " "}, {Text: "world"}, {Text: "foo"},
	})

	segmentLines = NewSegmentLines(lines, true)
	got = segmentLines.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{
		{Text: "hello"}, {Text: " "}, {Text: "world"}, {Text: "\n"},
		{Text: "foo"}, {Text: "\n"},
	})

	var renderable Renderable = SegmentLines{Lines: lines, NewLines: true}
	got = renderable.Render(nil, ConsoleOptions{})
	if len(got) != 6 {
		t.Errorf("SegmentLines literal render: got %d segments, want 6", len(got))
	}

	// The constructor copies the outer slice.
	input := [][]Segment{{{Text: "first"}}}
	segmentLines = NewSegmentLines(input)
	input[0] = []Segment{{Text: "changed"}}
	segTestAssertSegments(t, segmentLines.Render(nil, ConsoleOptions{}), []Segment{{Text: "first"}})

	empty := NewSegmentLines(nil).Render(nil, ConsoleOptions{})
	if len(empty) != 0 || empty == nil {
		t.Errorf("empty SegmentLines should render an empty non-nil slice, got %#v", empty)
	}
}

// ---------------------------------------------------------------------------
// AlignTop / AlignMiddle / AlignBottom
// ---------------------------------------------------------------------------

func TestAlignTop(t *testing.T) {
	null := segTestPtr(NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]Segment{{{Text: "X"}}}

	// No extra lines returns a copy.
	got := AlignTop(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []Segment{{Text: "changed"}}
	if !lines[0][0].Equal(Segment{Text: "X"}) {
		t.Errorf("AlignTop should copy the outer slice")
	}

	segTestAssertLines(t, AlignTop(lines, 3, 3, null), [][]Segment{
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, AlignTop(lines, 3, 3, bold, true), [][]Segment{
		{{Text: "X"}},
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
	})
	// Cropping when height is smaller.
	segTestAssertLines(t, AlignTop([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, AlignTop([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]Segment{
		{{Text: "X"}},
	})
}

func TestAlignMiddle(t *testing.T) {
	null := segTestPtr(NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]Segment{{{Text: "X"}}}

	got := AlignMiddle(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []Segment{{Text: "changed"}}
	if !lines[0][0].Equal(Segment{Text: "X"}) {
		t.Errorf("AlignMiddle should copy the outer slice")
	}

	segTestAssertLines(t, AlignMiddle(lines, 3, 3, null), [][]Segment{
		{{Text: "   ", Style: null}},
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, AlignMiddle(lines, 3, 2, null), [][]Segment{
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, AlignMiddle(lines, 3, 4, bold, true), [][]Segment{
		{{Text: "   \n", Style: bold}},
		{{Text: "X"}},
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
	})
	// Cropping.
	segTestAssertLines(t, AlignMiddle([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, AlignMiddle([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]Segment{
		{{Text: "X"}},
	})
}

func TestAlignBottom(t *testing.T) {
	null := segTestPtr(NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]Segment{{{Text: "X"}}}

	got := AlignBottom(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []Segment{{Text: "changed"}}
	if !lines[0][0].Equal(Segment{Text: "X"}) {
		t.Errorf("AlignBottom should copy the outer slice")
	}

	segTestAssertLines(t, AlignBottom(lines, 3, 3, null), [][]Segment{
		{{Text: "   ", Style: null}},
		{{Text: "   ", Style: null}},
		{{Text: "X"}},
	})
	segTestAssertLines(t, AlignBottom(lines, 3, 3, bold, true), [][]Segment{
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
		{{Text: "X"}},
	})
	// Cropping.
	segTestAssertLines(t, AlignBottom([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, AlignBottom([][]Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]Segment{
		{{Text: "X"}},
	})
}

// ---------------------------------------------------------------------------
// control.py: ControlType formatting and helpers
// ---------------------------------------------------------------------------

func TestStripControlCodes(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"", ""},
		{"foo\rbar", "foobar"},
		{"Fear is the mind killer", "Fear is the mind killer"},
		{"\x07\x08\x0b\x0c\x0d", ""},
		{"a\x07b\x08c\x0bd\x0ce\x0df", "abcdef"},
		{"\x1b[31mred\x1b[0m", "\x1b[31mred\x1b[0m"},
		{"héllo\rwörld", "héllowörld"},
	}
	for _, tc := range cases {
		if got := StripControlCodes(tc.text); got != tc.want {
			t.Errorf("StripControlCodes(%q): got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestEscapeControlCodes(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"", ""},
		{"foo\rbar", `foo\rbar`},
		{"Fear is the mind killer", "Fear is the mind killer"},
		{"\x07", `\a`},
		{"\x08", `\b`},
		{"\x0b", `\v`},
		{"\x0c", `\f`},
		{"\x0d", `\r`},
		{"a\x07b\x08c\x0bd\x0ce\x0df", `a\ab\bc\vd\fe\rf`},
		{"héllo\nworld", "héllo\nworld"},
	}
	for _, tc := range cases {
		if got := EscapeControlCodes(tc.text); got != tc.want {
			t.Errorf("EscapeControlCodes(%q): got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestStripAndEscapeTables(t *testing.T) {
	if !reflect.DeepEqual(StripControlCodePoints, []rune{7, 8, 11, 12, 13}) {
		t.Errorf("StripControlCodePoints: got %v", StripControlCodePoints)
	}
	wantEscape := map[rune]string{7: `\a`, 8: `\b`, 11: `\v`, 12: `\f`, 13: `\r`}
	if !reflect.DeepEqual(ControlEscape, wantEscape) {
		t.Errorf("ControlEscape: got %v, want %v", ControlEscape, wantEscape)
	}
}

func TestControlCodesFormatTable(t *testing.T) {
	if len(ControlCodesFormat) != 16 {
		t.Errorf("ControlCodesFormat has %d entries, want 16", len(ControlCodesFormat))
	}
	for controlType := ControlType(1); controlType <= 16; controlType++ {
		if _, ok := ControlCodesFormat[controlType]; !ok {
			t.Errorf("ControlCodesFormat missing %s", controlType.Name())
		}
	}

	cases := []struct {
		code   ControlCode
		format string
	}{
		{NewControlCode(ControlTypeBell), "\x07"},
		{NewControlCode(ControlTypeCarriageReturn), "\r"},
		{NewControlCode(ControlTypeHome), "\x1b[H"},
		{NewControlCode(ControlTypeClear), "\x1b[2J"},
		{NewControlCode(ControlTypeEnableAltScreen), "\x1b[?1049h"},
		{NewControlCode(ControlTypeDisableAltScreen), "\x1b[?1049l"},
		{NewControlCode(ControlTypeShowCursor), "\x1b[?25h"},
		{NewControlCode(ControlTypeHideCursor), "\x1b[?25l"},
		{NewControlCode(ControlTypeCursorUp, 3), "\x1b[3A"},
		{NewControlCode(ControlTypeCursorDown, 4), "\x1b[4B"},
		{NewControlCode(ControlTypeCursorForward, 5), "\x1b[5C"},
		{NewControlCode(ControlTypeCursorBackward, 6), "\x1b[6D"},
		{NewControlCode(ControlTypeCursorMoveToColumn, 0), "\x1b[1G"},
		{NewControlCode(ControlTypeCursorMoveToColumn, 5), "\x1b[6G"},
		{NewControlCode(ControlTypeCursorMoveTo, 5, 10), "\x1b[11;6H"},
		{NewControlCode(ControlTypeCursorMoveTo, 0, 0), "\x1b[1;1H"},
		{NewControlCode(ControlTypeEraseInLine, 2), "\x1b[2K"},
		{NewControlCode(ControlTypeEraseInLine, 0), "\x1b[0K"},
		{NewControlCode(ControlTypeSetWindowTitle, "hello"), "\x1b]0;hello\x07"},
		{NewControlCode(ControlTypeSetWindowTitle, "🚀 Loading"), "\x1b]0;🚀 Loading\x07"},
	}
	for _, tc := range cases {
		if got := FormatControlCode(tc.code); got != tc.format {
			t.Errorf("FormatControlCode(%s): got %q, want %q", tc.code.Repr(), got, tc.format)
		}
		if got := tc.code.Format(); got != tc.format {
			t.Errorf("ControlCode.Format(%s): got %q, want %q", tc.code.Repr(), got, tc.format)
		}
		formatter := ControlCodesFormat[tc.code.Type]
		if got := formatter(tc.code.Params...); got != tc.format {
			t.Errorf("ControlCodesFormat[%s]: got %q, want %q", tc.code.Type.Name(), got, tc.format)
		}
	}
}

func TestControlParamConversions(t *testing.T) {
	// Integer parameter kinds are accepted.
	intCases := []struct {
		param any
		want  string
	}{
		{int(2), "\x1b[2A"},
		{int8(2), "\x1b[2A"},
		{int16(2), "\x1b[2A"},
		{int32(2), "\x1b[2A"},
		{int64(2), "\x1b[2A"},
		{uint(2), "\x1b[2A"},
		{uint8(2), "\x1b[2A"},
		{uint16(2), "\x1b[2A"},
		{uint32(2), "\x1b[2A"},
		{uint64(2), "\x1b[2A"},
		{uintptr(2), "\x1b[2A"},
	}
	for _, tc := range intCases {
		if got := FormatControlCode(NewControlCode(ControlTypeCursorUp, tc.param)); got != tc.want {
			t.Errorf("parameter %T: got %q, want %q", tc.param, got, tc.want)
		}
	}
	// Non-string titles are converted like Python f-strings.
	if got := FormatControlCode(NewControlCode(ControlTypeSetWindowTitle, 42)); got != "\x1b]0;42\x07" {
		t.Errorf("int title: got %q", got)
	}
	if got := FormatControlCode(NewControlCode(ControlTypeSetWindowTitle, nil)); got != "\x1b]0;None\x07" {
		t.Errorf("nil title: got %q", got)
	}
}

func TestFormatControlCodePanics(t *testing.T) {
	cases := []struct {
		name string
		code ControlCode
	}{
		{"unknown type", NewControlCode(ControlType(99))},
		{"missing int parameter", NewControlCode(ControlTypeCursorUp)},
		{"missing second parameter", NewControlCode(ControlTypeCursorMoveTo, 1)},
		{"wrong parameter type", NewControlCode(ControlTypeCursorUp, "x")},
		{"missing title", NewControlCode(ControlTypeSetWindowTitle)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("expected panic for %s", tc.name)
				}
			}()
			FormatControlCode(tc.code)
		})
	}
}

// ---------------------------------------------------------------------------
// Control
// ---------------------------------------------------------------------------

func TestControl(t *testing.T) {
	home := []ControlCode{{Type: ControlTypeHome}}
	cases := []struct {
		name    string
		control *Control
		text    string
		codes   []ControlCode
	}{
		{
			"bell",
			ControlBell(),
			"\x07",
			[]ControlCode{{Type: ControlTypeBell}},
		},
		{
			"home",
			ControlHome(),
			"\x1b[H",
			home,
		},
		{
			"clear",
			ControlClear(),
			"\x1b[2J",
			[]ControlCode{{Type: ControlTypeClear}},
		},
		{
			"show cursor",
			ControlShowCursor(true),
			"\x1b[?25h",
			[]ControlCode{{Type: ControlTypeShowCursor}},
		},
		{
			"hide cursor",
			ControlShowCursor(false),
			"\x1b[?25l",
			[]ControlCode{{Type: ControlTypeHideCursor}},
		},
		{
			"alt screen enable",
			ControlAltScreen(true),
			"\x1b[?1049h\x1b[H",
			[]ControlCode{{Type: ControlTypeEnableAltScreen}, {Type: ControlTypeHome}},
		},
		{
			"alt screen disable",
			ControlAltScreen(false),
			"\x1b[?1049l",
			[]ControlCode{{Type: ControlTypeDisableAltScreen}},
		},
		{
			"title",
			ControlTitle("hello"),
			"\x1b]0;hello\x07",
			[]ControlCode{NewControlCode(ControlTypeSetWindowTitle, "hello")},
		},
		{
			"move to",
			ControlMoveTo(5, 10),
			"\x1b[11;6H",
			[]ControlCode{NewControlCode(ControlTypeCursorMoveTo, 5, 10)},
		},
		{
			"move",
			ControlMove(3, 4),
			"\x1b[3C\x1b[4B",
			[]ControlCode{
				NewControlCode(ControlTypeCursorForward, 3),
				NewControlCode(ControlTypeCursorDown, 4),
			},
		},
		{
			"move negative",
			ControlMove(-3, -4),
			"\x1b[3D\x1b[4A",
			[]ControlCode{
				NewControlCode(ControlTypeCursorBackward, 3),
				NewControlCode(ControlTypeCursorUp, 4),
			},
		},
		{
			"move zero",
			ControlMove(0, 0),
			"",
			[]ControlCode{},
		},
		{
			"move to column with y",
			ControlMoveToColumn(10, 20),
			"\x1b[11G\x1b[20B",
			[]ControlCode{
				NewControlCode(ControlTypeCursorMoveToColumn, 10),
				NewControlCode(ControlTypeCursorDown, 20),
			},
		},
		{
			"move to column negative y",
			ControlMoveToColumn(10, -20),
			"\x1b[11G\x1b[20A",
			[]ControlCode{
				NewControlCode(ControlTypeCursorMoveToColumn, 10),
				NewControlCode(ControlTypeCursorUp, 20),
			},
		},
		{
			"move to column default y",
			ControlMoveToColumn(5),
			"\x1b[6G",
			[]ControlCode{NewControlCode(ControlTypeCursorMoveToColumn, 5)},
		},
		{
			"move to column zero y",
			ControlMoveToColumn(5, 0),
			"\x1b[6G",
			[]ControlCode{NewControlCode(ControlTypeCursorMoveToColumn, 5)},
		},
		{
			"empty",
			NewControl(),
			"",
			[]ControlCode{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.control.String() != tc.text {
				t.Errorf("String(): got %q, want %q", tc.control.String(), tc.text)
			}
			want := Segment{Text: tc.text, Control: tc.codes}
			if !tc.control.Segment.Equal(want) {
				t.Errorf("Segment:\n got: %s\nwant: %s", tc.control.Segment.Repr(), want.Repr())
			}
			if tc.control.Segment.IsControl() != true {
				t.Errorf("control segment should report IsControl() == true")
			}
			if tc.codes == nil {
				t.Errorf("expected non-nil control codes")
			}
		})
	}
}

func TestControlMoveZeroCodesNonNil(t *testing.T) {
	control := ControlMove(0, 0)
	if control.Segment.Control == nil || len(control.Segment.Control) != 0 {
		t.Errorf("ControlMove(0, 0) should have a non-nil empty control list, got %#v", control.Segment.Control)
	}
	if !control.Segment.IsControl() {
		t.Errorf("ControlMove(0, 0).Segment.IsControl() should be true (control is [])")
	}
	if control.Segment.CellLength() != 0 {
		t.Errorf("ControlMove(0, 0).Segment.CellLength() should be 0")
	}
}

func TestControlRender(t *testing.T) {
	control := ControlBell()
	got := control.Render(nil, ConsoleOptions{})
	segTestAssertSegments(t, got, []Segment{control.Segment})

	// An empty control renders nothing.
	empty := NewControl()
	got = empty.Render(nil, ConsoleOptions{})
	if len(got) != 0 || got == nil {
		t.Errorf("empty Control should render an empty non-nil slice, got %#v", got)
	}

	// Both Control and *Control satisfy Renderable.
	var _ Renderable = Control{}
	var renderable Renderable = control
	if len(renderable.Render(nil, ConsoleOptions{})) != 1 {
		t.Errorf("Renderable control should render one segment")
	}
}

func TestNewControlMixedCodes(t *testing.T) {
	control := NewControl(ControlTypeCarriageReturn, NewControlCode(ControlTypeEraseInLine, 2))
	want := Segment{
		Text: "\r\x1b[2K",
		Control: []ControlCode{
			{Type: ControlTypeCarriageReturn},
			NewControlCode(ControlTypeEraseInLine, 2),
		},
	}
	if !control.Segment.Equal(want) {
		t.Errorf("mixed codes: got %s, want %s", control.Segment.Repr(), want.Repr())
	}

	// Pointer control codes are accepted too.
	code := NewControlCode(ControlTypeCursorUp, 1)
	control = NewControl(&code)
	if control.Segment.Text != "\x1b[1A" {
		t.Errorf("pointer code: got %q", control.Segment.Text)
	}
}

func TestNewControlInvalidPanics(t *testing.T) {
	cases := []struct {
		name string
		code any
	}{
		{"nil", nil},
		{"string", "bell"},
		{"int", 3},
		{"nil pointer", (*ControlCode)(nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("expected panic for %s code", tc.name)
				}
			}()
			NewControl(tc.code)
		})
	}
}

func TestControlReprAndString(t *testing.T) {
	control := ControlTitle("hello")
	if got := control.String(); got != "\x1b]0;hello\x07" {
		t.Errorf("String(): got %q", got)
	}
	if got := control.Segment.Repr(); got != "Segment('\\x1b]0;hello\\x07', None, [(<ControlType.SET_WINDOW_TITLE: 16>, 'hello')])" {
		t.Errorf("Segment.Repr(): got %q", got)
	}
}
