package richtest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func segTestStyle(t *testing.T, definition string) *stylepkg.Style {
	t.Helper()
	style, err := stylepkg.ParseStyle(definition)
	if err != nil {
		t.Fatalf("ParseStyle(%q) failed: %v", definition, err)
	}
	return &style
}

func segTestPtr(style stylepkg.Style) *stylepkg.Style {
	return &style
}

func segTestHome() core.ControlCode {
	return core.NewControlCode(core.ControlTypeHome, 0)
}

func segTestAssertSegments(t *testing.T, got, want []core.Segment) {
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

func segTestAssertLines(t *testing.T, got, want [][]core.Segment) {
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

func TestControlTypeValues(t *testing.T) {
	want := []struct {
		controlType core.ControlType
		name        string
		value       int
	}{
		{core.ControlTypeBell, "BELL", 1},
		{core.ControlTypeCarriageReturn, "CARRIAGE_RETURN", 2},
		{core.ControlTypeHome, "HOME", 3},
		{core.ControlTypeClear, "CLEAR", 4},
		{core.ControlTypeShowCursor, "SHOW_CURSOR", 5},
		{core.ControlTypeHideCursor, "HIDE_CURSOR", 6},
		{core.ControlTypeEnableAltScreen, "ENABLE_ALT_SCREEN", 7},
		{core.ControlTypeDisableAltScreen, "DISABLE_ALT_SCREEN", 8},
		{core.ControlTypeCursorUp, "CURSOR_UP", 9},
		{core.ControlTypeCursorDown, "CURSOR_DOWN", 10},
		{core.ControlTypeCursorForward, "CURSOR_FORWARD", 11},
		{core.ControlTypeCursorBackward, "CURSOR_BACKWARD", 12},
		{core.ControlTypeCursorMoveToColumn, "CURSOR_MOVE_TO_COLUMN", 13},
		{core.ControlTypeCursorMoveTo, "CURSOR_MOVE_TO", 14},
		{core.ControlTypeEraseInLine, "ERASE_IN_LINE", 15},
		{core.ControlTypeSetWindowTitle, "SET_WINDOW_TITLE", 16},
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
	if got := core.ControlType(0).Name(); got != "" {
		t.Errorf("Name() of 0: got %q, want empty", got)
	}
	if got := core.ControlType(99).Name(); got != "" {
		t.Errorf("Name() of 99: got %q, want empty", got)
	}
	if got := core.ControlType(99).Repr(); got != "<ControlType: 99>" {
		t.Errorf("Repr() of 99: got %q", got)
	}
	if got := core.ControlType(99).String(); got != "99" {
		t.Errorf("String() of 99: got %q", got)
	}
}

func TestControlCode(t *testing.T) {
	home := core.NewControlCode(core.ControlTypeHome, 0)
	if home.Type != core.ControlTypeHome {
		t.Errorf("Type: got %v, want HOME", home.Type)
	}
	if !home.Equal(core.ControlCode{Type: core.ControlTypeHome, Params: []any{0}}) {
		t.Errorf("Equal: expected equal control codes")
	}
	if home.Equal(core.ControlCode{Type: core.ControlTypeHome}) {
		t.Errorf("Equal: different parameter counts should differ")
	}
	if home.Equal(core.NewControlCode(core.ControlTypeClear, 0)) {
		t.Errorf("Equal: different types should differ")
	}
	if home.Equal(core.NewControlCode(core.ControlTypeHome, 1)) {
		t.Errorf("Equal: different parameter values should differ")
	}
	if core.NewControlCode(core.ControlTypeSetWindowTitle, "a").Equal(core.NewControlCode(core.ControlTypeSetWindowTitle, "b")) {
		t.Errorf("Equal: different string parameters should differ")
	}
	if !core.NewControlCode(core.ControlTypeBell).Equal(core.ControlCode{Type: core.ControlTypeBell}) {
		t.Errorf("Equal: nil and empty params should differ in length only")
	}

	cases := []struct {
		code core.ControlCode
		repr string
	}{
		{core.NewControlCode(core.ControlTypeBell), "(<ControlType.BELL: 1>,)"},
		{core.NewControlCode(core.ControlTypeHome, 0), "(<ControlType.HOME: 3>, 0)"},
		{core.NewControlCode(core.ControlTypeCursorMoveTo, 5, 10), "(<ControlType.CURSOR_MOVE_TO: 14>, 5, 10)"},
		{core.NewControlCode(core.ControlTypeSetWindowTitle, "hi"), "(<ControlType.SET_WINDOW_TITLE: 16>, 'hi')"},
		{core.NewControlCode(core.ControlTypeSetWindowTitle, nil), "(<ControlType.SET_WINDOW_TITLE: 16>, None)"},
		{core.NewControlCode(core.ControlTypeBell, true), "(<ControlType.BELL: 1>, True)"},
		{core.NewControlCode(core.ControlTypeBell, false), "(<ControlType.BELL: 1>, False)"},
		{core.NewControlCode(core.ControlTypeBell, 1.5), "(<ControlType.BELL: 1>, 1.5)"},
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

func TestSegmentCellLength(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name    string
		segment core.Segment
		want    int
	}{
		{"empty", core.Segment{}, 0},
		{"ascii", core.Segment{Text: "foo"}, 3},
		{"styled", core.Segment{Text: "foo", Style: bold}, 3},
		{"wide", core.Segment{Text: "あい"}, 4},
		{"emoji", core.Segment{Text: "💩"}, 2},
		{"control", core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome()}}, 0},
		{"empty control list", core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{}}, 3},
		{"control text", core.Segment{Text: "\x1b[H", Control: []core.ControlCode{{Type: core.ControlTypeHome}}}, 0},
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
	if (core.Segment{Text: "foo", Style: bold}).IsControl() {
		t.Errorf("segment without control list should not be a control segment")
	}
	if !(core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{}}).IsControl() {
		t.Errorf("segment with empty non-nil control list should be a control segment")
	}
	if !(core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome()}}).IsControl() {
		t.Errorf("segment with control codes should be a control segment")
	}
}

func TestSegmentBool(t *testing.T) {
	if !(core.Segment{Text: "foo"}).Bool() {
		t.Errorf("segment with text should be true")
	}
	if (core.Segment{}).Bool() {
		t.Errorf("segment without text should be false")
	}
	if (core.Segment{Text: "", Control: []core.ControlCode{segTestHome()}}).Bool() {
		t.Errorf("segment without text should be false even with control codes")
	}
}

func TestSegmentEqual(t *testing.T) {
	bold := segTestStyle(t, "bold")
	a := core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome()}}
	b := core.Segment{Text: "foo", Style: segTestStyle(t, "bold"), Control: []core.ControlCode{segTestHome()}}
	if !a.Equal(b) {
		t.Errorf("equal segments should compare equal")
	}
	if a.Equal(core.Segment{Text: "foo", Style: bold}) {
		t.Errorf("nil control should differ from non-nil control")
	}
	if (core.Segment{Text: "foo"}).Equal(core.Segment{Text: "foo", Style: segTestPtr(stylepkg.NullStyle())}) {
		t.Errorf("nil style should differ from NullStyle instance")
	}
	if !(core.Segment{Text: "foo"}).Equal(core.Segment{Text: "foo", Control: nil}) {
		t.Errorf("identical segments should be equal")
	}
	if a.Equal(core.Segment{Text: "bar", Style: bold, Control: []core.ControlCode{segTestHome()}}) {
		t.Errorf("different text should differ")
	}
	if a.Equal(core.Segment{Text: "foo", Style: segTestStyle(t, "italic"), Control: []core.ControlCode{segTestHome()}}) {
		t.Errorf("different style should differ")
	}
	if a.Equal(core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome(), segTestHome()}}) {
		t.Errorf("different control length should differ")
	}
	if a.Equal(core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{core.NewControlCode(core.ControlTypeHome, 1)}}) {
		t.Errorf("different control code should differ")
	}
}

func TestSegmentRepr(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		segment core.Segment
		want    string
	}{
		{core.Segment{Text: "foo"}, "Segment('foo')"},
		{
			core.Segment{Text: "foo", Control: []core.ControlCode{segTestHome()}},
			"Segment('foo', None, [(<ControlType.HOME: 3>, 0)])",
		},
		{core.Segment{Text: "foo", Style: bold}, "Segment('foo', Style(bold=True))"},
		{core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{}}, "Segment('foo', Style(bold=True), [])"},
		{core.Segment{Text: "foo", Control: []core.ControlCode{}}, "Segment('foo', None, [])"},
		{core.Segment{Text: "a\nb"}, "Segment('a\\nb')"},
		{
			core.Segment{Text: "foo", Control: []core.ControlCode{
				{Type: core.ControlTypeBell},
				core.NewControlCode(core.ControlTypeCursorMoveTo, 1, 2),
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
	if got := core.SegmentLine(); !got.Equal(core.Segment{Text: "\n"}) {
		t.Errorf("SegmentLine(): got %s, want newline segment", got.Repr())
	}
	if got := core.Line(); !got.Equal(core.Segment{Text: "\n"}) {
		t.Errorf("Line(): got %s, want newline segment", got.Repr())
	}
}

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
			left, right := core.SplitCells(core.Segment{Text: tc.text}, tc.cut)
			if left.Text != tc.left {
				t.Errorf("left text: got %q, want %q", left.Text, tc.left)
			}
			if right.Text != tc.right {
				t.Errorf("right text: got %q, want %q", right.Text, tc.right)
			}
			if got, want := cells.CellLen(left.Text)+cells.CellLen(right.Text), cells.CellLen(tc.text); got != want && tc.cut <= want {
				// When the cut is within the text the total width is preserved.
				t.Errorf("cell width not preserved: got %d, want %d", got, want)
			}
		})
	}
}

func TestSplitCellsPreservesStyleAndControl(t *testing.T) {
	bold := segTestStyle(t, "bold")
	segment := core.Segment{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome()}}
	left, right := core.SplitCells(segment, 2)
	segTestAssertSegments(t, []core.Segment{left, right}, []core.Segment{
		{Text: "fo", Style: bold, Control: []core.ControlCode{segTestHome()}},
		{Text: "o", Style: bold, Control: []core.ControlCode{segTestHome()}},
	})

	// A wide-character segment with control codes has cell length 0, so every
	// non-negative cut returns the original segment and an empty segment.
	controlSegment := core.Segment{Text: "\x1b[1A", Control: []core.ControlCode{segTestHome()}}
	for _, cut := range []int{0, 1, 2} {
		left, right = core.SplitCells(controlSegment, cut)
		if !left.Equal(controlSegment) {
			t.Errorf("cut %d: left = %s, want original segment", cut, left.Repr())
		}
		if !right.Equal(core.Segment{Text: "", Control: []core.ControlCode{segTestHome()}}) {
			t.Errorf("cut %d: right = %s, want empty control segment", cut, right.Repr())
		}
	}

	// Split at or beyond the end returns the original segment and an empty one
	// carrying style and control.
	left, right = core.SplitCells(segment, 3)
	if !left.Equal(segment) {
		t.Errorf("cut 3: left = %s", left.Repr())
	}
	if !right.Equal(core.Segment{Text: "", Style: bold, Control: []core.ControlCode{segTestHome()}}) {
		t.Errorf("cut 3: right = %s", right.Repr())
	}
}

func TestSplitCellsNegativePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("expected panic for negative cut")
		}
	}()
	core.SplitCells(core.Segment{Text: "foo"}, -1)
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
		segment := core.Segment{Text: text}
		cellLength := segment.CellLength()
		for position := 0; position <= cellLength; position++ {
			left, right := core.SplitCells(segment, position)
			if got := cells.CellLen(left.Text); got != position {
				t.Errorf("text %q position %d: left cell len %d", text, position, got)
			}
			if got := cells.CellLen(right.Text); got != cellLength-position {
				t.Errorf("text %q position %d: right cell len %d, want %d", text, position, got, cellLength-position)
			}
		}
	}
}

func TestSplitCellsDoublesAndSingles(t *testing.T) {
	doubles := core.Segment{Text: strings.Repeat("早", 20)}
	for position := 1; position < doubles.CellLength(); position++ {
		left, right := core.SplitCells(doubles, position)
		if cells.CellLen(left.Text) != position {
			t.Fatalf("doubles position %d: left cell len %d", position, cells.CellLen(left.Text))
		}
		if cells.CellLen(right.Text) != doubles.CellLength()-position {
			t.Fatalf("doubles position %d: right cell len %d", position, cells.CellLen(right.Text))
		}
	}
	singles := core.Segment{Text: strings.Repeat("A", 20)}
	for position := 1; position < singles.CellLength(); position++ {
		left, right := core.SplitCells(singles, position)
		if left.Text != singles.Text[:position] {
			t.Fatalf("singles position %d: left %q", position, left.Text)
		}
		if right.Text != singles.Text[position:] {
			t.Fatalf("singles position %d: right %q", position, right.Text)
		}
	}
}

func TestApplyStyle(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []core.Segment{
		{Text: "foo"},
		{Text: "bar", Style: bold},
	}

	// No style at all returns the input unchanged.
	got := core.ApplyStyle(segments, nil, nil)
	if len(got) != len(segments) || &got[0] != &segments[0] {
		t.Errorf("ApplyStyle with no styles should return the input slice unchanged")
	}
	got = core.ApplyStyle(segments, segTestPtr(stylepkg.NullStyle()), segTestPtr(stylepkg.NullStyle()))
	if &got[0] != &segments[0] {
		t.Errorf("ApplyStyle with null styles should return the input slice unchanged")
	}

	segTestAssertSegments(t, core.ApplyStyle(segments, italic, nil), []core.Segment{
		{Text: "foo", Style: italic},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})
	segTestAssertSegments(t, core.ApplyStyle(segments, nil, italic), []core.Segment{
		{Text: "foo", Style: italic},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})
	segTestAssertSegments(t, core.ApplyStyle(segments, bold, italic), []core.Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic")},
		{Text: "bar", Style: segTestStyle(t, "bold italic")},
	})

	// Control segments are never styled.
	controlled := []core.Segment{{Text: "foo", Style: bold, Control: []core.ControlCode{segTestHome()}}}
	segTestAssertSegments(t, core.ApplyStyle(controlled, italic, nil), []core.Segment{
		{Text: "foo", Style: nil, Control: []core.ControlCode{segTestHome()}},
	})
	segTestAssertSegments(t, core.ApplyStyle(controlled, nil, italic), []core.Segment{
		{Text: "foo", Style: nil, Control: []core.ControlCode{segTestHome()}},
	})

	// A segment with an empty (non-nil) control list counts as plain text for
	// styling and keeps its control list.
	emptyControl := []core.Segment{{Text: "foo", Style: bold, Control: []core.ControlCode{}}}
	segTestAssertSegments(t, core.ApplyStyle(emptyControl, italic, nil), []core.Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []core.ControlCode{}},
	})
	segTestAssertSegments(t, core.ApplyStyle(emptyControl, nil, italic), []core.Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []core.ControlCode{}},
	})
	segTestAssertSegments(t, core.ApplyStyle([]core.Segment{{Text: "foo", Control: []core.ControlCode{}}}, bold, italic), []core.Segment{
		{Text: "foo", Style: segTestStyle(t, "bold italic"), Control: []core.ControlCode{}},
	})
}

func TestFilterControl(t *testing.T) {
	home := segTestHome()
	segments := []core.Segment{
		{Text: "foo"},
		{Text: "bar", Control: []core.ControlCode{home}},
		{Text: "baz", Control: []core.ControlCode{}},
	}
	segTestAssertSegments(t, core.FilterControl(segments), []core.Segment{{Text: "foo"}, {Text: "baz", Control: []core.ControlCode{}}})
	segTestAssertSegments(t, core.FilterControl(segments, false), []core.Segment{{Text: "foo"}, {Text: "baz", Control: []core.ControlCode{}}})
	segTestAssertSegments(t, core.FilterControl(segments, true), []core.Segment{{Text: "bar", Control: []core.ControlCode{home}}})
	segTestAssertSegments(t, core.FilterControl(nil), []core.Segment{})
	if got := core.FilterControl(nil); got == nil {
		t.Errorf("FilterControl(nil) should return a non-nil slice")
	}
}

func TestSplitLines(t *testing.T) {
	home := segTestHome()
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name     string
		segments []core.Segment
		want     [][]core.Segment
	}{
		{
			"upstream",
			[]core.Segment{{Text: "Hello\nWorld"}},
			[][]core.Segment{{{Text: "Hello"}}, {{Text: "World"}}},
		},
		{
			"trailing newline",
			[]core.Segment{{Text: "Hello\n"}},
			[][]core.Segment{{{Text: "Hello"}}},
		},
		{
			"single newline",
			[]core.Segment{{Text: "\n"}},
			[][]core.Segment{{}},
		},
		{
			"leading newline",
			[]core.Segment{{Text: "\nfoo"}},
			[][]core.Segment{{}, {{Text: "foo"}}},
		},
		{
			"consecutive newlines",
			[]core.Segment{{Text: "a\n\nb"}},
			[][]core.Segment{{{Text: "a"}}, {}, {{Text: "b"}}},
		},
		{
			"empty text segment",
			[]core.Segment{{Text: ""}},
			[][]core.Segment{{{Text: ""}}},
		},
		{
			"style preserved",
			[]core.Segment{{Text: "a\nb", Style: bold}, {Text: "c", Style: bold}},
			[][]core.Segment{{{Text: "a", Style: bold}}, {{Text: "b", Style: bold}, {Text: "c", Style: bold}}},
		},
		{
			"control segment not split",
			[]core.Segment{{Text: "a\nb", Control: []core.ControlCode{home}}},
			[][]core.Segment{{{Text: "a\nb", Control: []core.ControlCode{home}}}},
		},
		{
			"empty control list treated as text",
			[]core.Segment{{Text: "Hello\n", Control: []core.ControlCode{}}, {Text: "X"}},
			[][]core.Segment{{{Text: "Hello"}}, {{Text: "X"}}},
		},
		{
			"empty input",
			nil,
			[][]core.Segment{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.SplitLines(tc.segments)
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
		segments []core.Segment
		want     []core.LineTerminator
	}{
		{
			"upstream",
			[]core.Segment{{Text: "Hello\nWorld"}},
			[]core.LineTerminator{
				{Line: []core.Segment{{Text: "Hello"}}, NewLine: true},
				{Line: []core.Segment{{Text: "World"}}, NewLine: false},
			},
		},
		{
			"single line",
			[]core.Segment{{Text: "Hello"}},
			[]core.LineTerminator{{Line: []core.Segment{{Text: "Hello"}}, NewLine: false}},
		},
		{
			"trailing newline",
			[]core.Segment{{Text: "Hello\n"}},
			[]core.LineTerminator{{Line: []core.Segment{{Text: "Hello"}}, NewLine: true}},
		},
		{
			"only newline",
			[]core.Segment{{Text: "\n"}},
			[]core.LineTerminator{{Line: []core.Segment{}, NewLine: true}},
		},
		{
			"consecutive newlines",
			[]core.Segment{{Text: "a\n\nb"}},
			[]core.LineTerminator{
				{Line: []core.Segment{{Text: "a"}}, NewLine: true},
				{Line: []core.Segment{}, NewLine: true},
				{Line: []core.Segment{{Text: "b"}}, NewLine: false},
			},
		},
		{
			"control segment with newline",
			[]core.Segment{{Text: "Hello\n", Control: []core.ControlCode{home}}, {Text: "X\n"}},
			[]core.LineTerminator{
				{Line: []core.Segment{{Text: "Hello\n", Control: []core.ControlCode{home}}, {Text: "X"}}, NewLine: true},
			},
		},
		{
			"empty input",
			nil,
			[]core.LineTerminator{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.SplitLinesTerminator(tc.segments)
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
		segments []core.Segment
		length   int
		opts     []core.SegmentOption
		want     [][]core.Segment
	}{
		{
			name:     "upstream",
			segments: []core.Segment{{Text: "Hello\nWorld!\n"}, {Text: "foo"}},
			length:   4,
			want: [][]core.Segment{
				{{Text: "Hell"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
				{{Text: "foo"}, {Text: " "}},
			},
		},
		{
			name:     "style padding",
			segments: []core.Segment{{Text: "Hello\nWorld!\n"}, {Text: "foo"}},
			length:   4,
			opts:     []core.SegmentOption{core.WithSegmentStyle(padStyle)},
			want: [][]core.Segment{
				{{Text: "Hell"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
				{{Text: "foo"}, {Text: " ", Style: padStyle}},
			},
		},
		{
			name:     "pad false",
			segments: []core.Segment{{Text: "Hi\nWorld\n"}},
			length:   4,
			opts:     []core.SegmentOption{core.WithSegmentPad(false)},
			want: [][]core.Segment{
				{{Text: "Hi"}, {Text: "\n"}},
				{{Text: "Worl"}, {Text: "\n"}},
			},
		},
		{
			name:     "include new lines false",
			segments: []core.Segment{{Text: "Hello\nX\n"}},
			length:   4,
			opts:     []core.SegmentOption{core.WithSegmentIncludeNewLines(false)},
			want: [][]core.Segment{
				{{Text: "Hell"}},
				{{Text: "X"}, {Text: "   "}},
			},
		},
		{
			name:     "control segment",
			segments: []core.Segment{{Text: "Hi", Control: []core.ControlCode{home}}},
			length:   4,
			want:     [][]core.Segment{{{Text: "Hi", Control: []core.ControlCode{home}}, {Text: "    "}}},
		},
		{
			name:     "style preserved in split pieces",
			segments: []core.Segment{{Text: "a\nb", Style: bold}},
			length:   3,
			opts:     []core.SegmentOption{core.WithSegmentPad(false)},
			want: [][]core.Segment{
				{{Text: "a", Style: bold}, {Text: "\n"}},
				{{Text: "b", Style: bold}},
			},
		},
		{
			name:     "no trailing line when no content",
			segments: []core.Segment{{Text: "abc\n"}},
			length:   4,
			opts:     []core.SegmentOption{core.WithSegmentPad(false)},
			want:     [][]core.Segment{{{Text: "abc"}, {Text: "\n"}}},
		},
		{
			name:     "empty segments",
			segments: nil,
			length:   4,
			want:     [][]core.Segment{},
		},
		{
			name:     "new line only segments",
			segments: []core.Segment{{Text: ""}},
			length:   4,
			opts:     []core.SegmentOption{core.WithSegmentPad(false)},
			want:     [][]core.Segment{{{Text: ""}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.SplitAndCropLines(tc.segments, tc.length, tc.opts...)
			if got == nil {
				t.Errorf("SplitAndCropLines returned nil slice")
			}
			segTestAssertLines(t, got, tc.want)
		})
	}
}

func TestAdjustLineLength(t *testing.T) {
	foo := segTestStyle(t, "red")
	bar := segTestStyle(t, "green")
	home := segTestHome()
	cases := []struct {
		name   string
		line   []core.Segment
		length int
		opts   []core.SegmentOption
		want   []core.Segment
	}{
		{
			name:   "pad with style",
			line:   []core.Segment{{Text: "Hello", Style: foo}},
			length: 10,
			opts:   []core.SegmentOption{core.WithSegmentStyle(bar)},
			want:   []core.Segment{{Text: "Hello", Style: foo}, {Text: "     ", Style: bar}},
		},
		{
			name:   "crop across segments",
			line:   []core.Segment{{Text: "H"}, {Text: "ello, World!"}},
			length: 5,
			want:   []core.Segment{{Text: "H"}, {Text: "ello"}},
		},
		{
			name:   "exact length",
			line:   []core.Segment{{Text: "Hello"}},
			length: 5,
			want:   []core.Segment{{Text: "Hello"}},
		},
		{
			name:   "pad false short line",
			line:   []core.Segment{{Text: "Hello"}},
			length: 5,
			opts:   []core.SegmentOption{core.WithSegmentPad(false)},
			want:   []core.Segment{{Text: "Hello"}},
		},
		{
			name:   "pad false shorter than length",
			line:   []core.Segment{{Text: "Hi"}},
			length: 10,
			opts:   []core.SegmentOption{core.WithSegmentPad(false)},
			want:   []core.Segment{{Text: "Hi"}},
		},
		{
			name:   "crop to zero",
			line:   []core.Segment{{Text: "Hello"}},
			length: 0,
			want:   []core.Segment{{Text: ""}},
		},
		{
			name:   "crop exactly on segment boundary",
			line:   []core.Segment{{Text: "Hi"}, {Text: "There"}},
			length: 2,
			want:   []core.Segment{{Text: "Hi"}},
		},
		{
			name:   "crop into second segment",
			line:   []core.Segment{{Text: "Hi"}, {Text: "There"}},
			length: 3,
			want:   []core.Segment{{Text: "Hi"}, {Text: "T"}},
		},
		{
			name:   "control segment does not consume cells",
			line:   []core.Segment{{Text: "Hi"}, {Text: "", Control: []core.ControlCode{home}}},
			length: 3,
			want:   []core.Segment{{Text: "Hi"}, {Text: "", Control: []core.ControlCode{home}}, {Text: " "}},
		},
		{
			name:   "empty control list counts as empty text",
			line:   []core.Segment{{Text: "Hi"}, {Text: "", Control: []core.ControlCode{}}},
			length: 2,
			want:   []core.Segment{{Text: "Hi"}, {Text: "", Control: []core.ControlCode{}}},
		},
		{
			name:   "empty line padded",
			line:   nil,
			length: 3,
			want:   []core.Segment{{Text: "   "}},
		},
		{
			name:   "empty line pad false",
			line:   nil,
			length: 3,
			opts:   []core.SegmentOption{core.WithSegmentPad(false)},
			want:   []core.Segment{},
		},
		{
			name:   "wide characters cropped",
			line:   []core.Segment{{Text: "あいう"}},
			length: 3,
			want:   []core.Segment{{Text: "あ "}},
		},
		{
			name:   "wide characters padded",
			line:   []core.Segment{{Text: "あ"}},
			length: 4,
			want:   []core.Segment{{Text: "あ"}, {Text: "  "}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.AdjustLineLength(tc.line, tc.length, tc.opts...)
			if got == nil {
				t.Errorf("AdjustLineLength returned nil slice")
			}
			segTestAssertSegments(t, got, tc.want)
		})
	}

	// Padding uses the exact style pointer supplied.
	padded := core.AdjustLineLength([]core.Segment{{Text: "a"}}, 2, core.WithSegmentStyle(bar))
	if padded[1].Style != bar {
		t.Errorf("padding style should be the supplied style pointer")
	}
}

func TestGetLineLength(t *testing.T) {
	home := segTestHome()
	cases := []struct {
		name string
		line []core.Segment
		want int
	}{
		{"upstream", []core.Segment{{Text: "foo"}, {Text: "bar"}}, 6},
		{"empty", nil, 0},
		{"wide", []core.Segment{{Text: "あい"}}, 4},
		{"control ignored", []core.Segment{{Text: "foo", Control: []core.ControlCode{home}}, {Text: "bar"}}, 3},
		{"empty control counted", []core.Segment{{Text: "foo", Control: []core.ControlCode{}}}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.GetLineLength(tc.line); got != tc.want {
				t.Errorf("GetLineLength(): got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGetShape(t *testing.T) {
	cases := []struct {
		name  string
		lines [][]core.Segment
		want  geometry.Size
	}{
		{"empty", nil, geometry.Size{Width: 0, Height: 0}},
		{"upstream one line", [][]core.Segment{{{Text: "Hello"}}}, geometry.Size{Width: 5, Height: 1}},
		{"upstream two lines", [][]core.Segment{{{Text: "Hello"}}, {{Text: "World!"}}}, geometry.Size{Width: 6, Height: 2}},
		{"wide", [][]core.Segment{{{Text: "あ"}}, {{Text: "a"}}}, geometry.Size{Width: 2, Height: 2}},
		{"control", [][]core.Segment{{{Text: "abc", Control: []core.ControlCode{segTestHome()}}}}, geometry.Size{Width: 0, Height: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.GetShape(tc.lines); got != tc.want {
				t.Errorf("GetShape(): got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSetShape(t *testing.T) {
	bold := segTestStyle(t, "bold")
	cases := []struct {
		name  string
		lines [][]core.Segment
		width int
		opts  []core.SegmentOption
		want  [][]core.Segment
	}{
		{
			name:  "upstream default height",
			lines: [][]core.Segment{{{Text: "Hello"}}},
			width: 10,
			want:  [][]core.Segment{{{Text: "Hello"}, {Text: "     "}}},
		},
		{
			name:  "upstream height two",
			lines: [][]core.Segment{{{Text: "Hello"}}},
			width: 10,
			opts:  []core.SegmentOption{core.WithSegmentHeight(2)},
			want: [][]core.Segment{
				{{Text: "Hello"}, {Text: "     "}},
				{{Text: "          "}},
			},
		},
		{
			name:  "height zero means no change",
			lines: [][]core.Segment{{{Text: "Hello"}}},
			width: 3,
			opts:  []core.SegmentOption{core.WithSegmentHeight(0)},
			want:  [][]core.Segment{{{Text: "Hel"}}},
		},
		{
			// Python replaces the contents of lines[:height] with all adjusted
			// lines, so a height smaller than the line count does not truncate.
			name:  "height smaller than line count",
			lines: [][]core.Segment{{{Text: "Hello"}}, {{Text: "World!"}}},
			width: 10,
			opts:  []core.SegmentOption{core.WithSegmentHeight(1)},
			want: [][]core.Segment{
				{{Text: "Hello"}, {Text: "     "}},
				{{Text: "World!"}, {Text: "    "}},
			},
		},
		{
			name:  "negative height",
			lines: [][]core.Segment{{{Text: "Hello"}}, {{Text: "World!"}}},
			width: 3,
			opts:  []core.SegmentOption{core.WithSegmentHeight(-1)},
			want:  [][]core.Segment{{{Text: "Hel"}}, {{Text: "Wor"}}},
		},
		{
			name:  "style and new lines",
			lines: [][]core.Segment{{{Text: "Hi"}}},
			width: 4,
			opts:  []core.SegmentOption{core.WithSegmentHeight(2), core.WithSegmentStyle(bold), core.WithSegmentNewLines(true)},
			want: [][]core.Segment{
				{{Text: "Hi"}, {Text: "  ", Style: bold}},
				{{Text: "    \n", Style: bold}},
			},
		},
		{
			name:  "empty lines",
			lines: nil,
			width: 3,
			opts:  []core.SegmentOption{core.WithSegmentHeight(2), core.WithSegmentPad(false)},
			want:  nil, // checked separately below
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.SetShape(tc.lines, tc.width, tc.opts...)
			if tc.name == "empty lines" {
				if len(got) != 2 {
					t.Fatalf("expected 2 blank lines, got %d", len(got))
				}
				segTestAssertLines(t, got, [][]core.Segment{
					{{Text: "   "}},
					{{Text: "   "}},
				})
				return
			}
			segTestAssertLines(t, got, tc.want)
		})
	}
}

func TestSimplify(t *testing.T) {
	red := segTestStyle(t, "red")
	blue := segTestStyle(t, "blue")
	bold := segTestStyle(t, "bold")
	home := segTestHome()

	cases := []struct {
		name     string
		segments []core.Segment
		want     []core.Segment
	}{
		{
			"plain",
			[]core.Segment{{Text: "Hello"}, {Text: " "}, {Text: "World!"}},
			[]core.Segment{{Text: "Hello World!"}},
		},
		{
			"styled",
			[]core.Segment{{Text: "Hello", Style: red}, {Text: " ", Style: red}, {Text: "World!", Style: blue}},
			[]core.Segment{{Text: "Hello ", Style: red}, {Text: "World!", Style: blue}},
		},
		{
			"empty",
			[]core.Segment{},
			[]core.Segment{},
		},
		{
			"equal styles different instances",
			[]core.Segment{{Text: "a", Style: bold}, {Text: "b", Style: segTestStyle(t, "bold")}},
			[]core.Segment{{Text: "ab", Style: bold}},
		},
		{
			"control segment merged with plain segment",
			[]core.Segment{{Text: "a", Control: []core.ControlCode{home}}, {Text: "b"}},
			[]core.Segment{{Text: "ab"}},
		},
		{
			"control segments not merged",
			[]core.Segment{
				{Text: "a", Control: []core.ControlCode{home}},
				{Text: "b", Control: []core.ControlCode{{Type: core.ControlTypeBell}}},
				{Text: "c"},
			},
			[]core.Segment{
				{Text: "a", Control: []core.ControlCode{home}},
				{Text: "bc"},
			},
		},
		{
			"empty control list merged",
			[]core.Segment{{Text: "a", Control: []core.ControlCode{}}, {Text: "b"}},
			[]core.Segment{{Text: "ab"}},
		},
		{
			"null style and nil style are different",
			[]core.Segment{{Text: "a", Style: segTestPtr(stylepkg.NullStyle())}, {Text: "b"}},
			[]core.Segment{{Text: "a", Style: segTestPtr(stylepkg.NullStyle())}, {Text: "b"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := core.Simplify(tc.segments)
			if got == nil {
				t.Errorf("Simplify returned nil slice")
			}
			segTestAssertSegments(t, got, tc.want)
		})
	}
}

func TestStripStyles(t *testing.T) {
	bold := segTestStyle(t, "bold")
	home := segTestHome()
	segments := []core.Segment{{Text: "foo", Style: bold}}
	segTestAssertSegments(t, core.StripStyles(segments), []core.Segment{{Text: "foo"}})

	segTestAssertSegments(t,
		core.StripStyles([]core.Segment{{Text: "foo", Style: bold, Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo", Control: []core.ControlCode{}}})
	segTestAssertSegments(t,
		core.StripStyles([]core.Segment{{Text: "bar", Style: bold, Control: []core.ControlCode{home}}}),
		[]core.Segment{{Text: "bar", Control: []core.ControlCode{home}}})
}

func TestStripLinks(t *testing.T) {
	boldLink := segTestStyle(t, "bold link https://www.example.org")
	bold := segTestStyle(t, "bold")
	home := segTestHome()
	segments := []core.Segment{{Text: "foo", Style: boldLink}}
	segTestAssertSegments(t, core.StripLinks(segments), []core.Segment{{Text: "foo", Style: bold}})

	// Control segments are unchanged.
	segTestAssertSegments(t,
		core.StripLinks([]core.Segment{{Text: "foo", Style: boldLink, Control: []core.ControlCode{home}}}),
		[]core.Segment{{Text: "foo", Style: boldLink, Control: []core.ControlCode{home}}})
	// Segments without a style are unchanged.
	segTestAssertSegments(t,
		core.StripLinks([]core.Segment{{Text: "foo"}}),
		[]core.Segment{{Text: "foo"}})
	segTestAssertSegments(t,
		core.StripLinks([]core.Segment{{Text: "foo", Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo", Control: []core.ControlCode{}}})
	// A styled segment with an empty control list drops the empty control list.
	segTestAssertSegments(t,
		core.StripLinks([]core.Segment{{Text: "foo", Style: boldLink, Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo", Style: bold}})
	// The null style behaves like no style (result style nil).
	segTestAssertSegments(t,
		core.StripLinks([]core.Segment{{Text: "foo", Style: segTestPtr(stylepkg.NullStyle()), Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo"}})
}

func TestRemoveColor(t *testing.T) {
	boldRed := segTestStyle(t, "bold red")
	bold := segTestStyle(t, "bold")
	segments := []core.Segment{
		{Text: "foo", Style: boldRed},
		{Text: "bar"},
	}
	segTestAssertSegments(t, core.RemoveColor(segments), []core.Segment{
		{Text: "foo", Style: bold},
		{Text: "bar"},
	})

	// Control list is preserved.
	segTestAssertSegments(t,
		core.RemoveColor([]core.Segment{{Text: "foo", Style: boldRed, Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo", Style: bold, Control: []core.ControlCode{}}})
	// Null style becomes nil style.
	segTestAssertSegments(t,
		core.RemoveColor([]core.Segment{{Text: "foo", Style: segTestPtr(stylepkg.NullStyle()), Control: []core.ControlCode{}}}),
		[]core.Segment{{Text: "foo", Control: []core.ControlCode{}}})
	// Links survive removing color (without_color keeps the link).
	withLink := segTestStyle(t, "bold red link https://example.org")
	got := core.RemoveColor([]core.Segment{{Text: "foo", Style: withLink}})
	if len(got) != 1 || got[0].Style == nil || got[0].Style.Link == nil || *got[0].Style.Link != "https://example.org" {
		t.Errorf("RemoveColor should preserve links: %s", got[0].Repr())
	}
	if got[0].Style.Color != nil || got[0].Style.Bgcolor != nil {
		t.Errorf("RemoveColor should strip colors: %s", got[0].Repr())
	}
}

func TestDivide(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []core.Segment{
		{Text: "Hello", Style: bold},
		{Text: " World!", Style: italic},
	}

	segTestAssertLines(t, core.Divide(segments, []int{}), [][]core.Segment{})
	segTestAssertLines(t, core.Divide(nil, []int{1}), [][]core.Segment{{}})
	segTestAssertLines(t, core.Divide(segments, []int{1}), [][]core.Segment{{{Text: "H", Style: bold}}})
	segTestAssertLines(t, core.Divide(segments, []int{1, 2}), [][]core.Segment{
		{{Text: "H", Style: bold}},
		{{Text: "e", Style: bold}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{1, 2, 12}), [][]core.Segment{
		{{Text: "H", Style: bold}},
		{{Text: "e", Style: bold}},
		{{Text: "llo", Style: bold}, {Text: " World!", Style: italic}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{4, 20}), [][]core.Segment{
		{{Text: "Hell", Style: bold}},
		{{Text: "o", Style: bold}, {Text: " World!", Style: italic}},
	})
}

func TestDivideEmoji(t *testing.T) {
	bold := segTestStyle(t, "bold")
	italic := segTestStyle(t, "italic")
	segments := []core.Segment{
		{Text: "Hello", Style: bold},
		{Text: "💩💩💩", Style: italic},
	}
	segTestAssertLines(t, core.Divide(segments, []int{7}), [][]core.Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩", Style: italic}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{8}), [][]core.Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩 ", Style: italic}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{9}), [][]core.Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩💩", Style: italic}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{8, 11}), [][]core.Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩 ", Style: italic}},
		{{Text: " 💩", Style: italic}},
	})
	segTestAssertLines(t, core.Divide(segments, []int{9, 11}), [][]core.Segment{
		{{Text: "Hello", Style: bold}, {Text: "💩💩", Style: italic}},
		{{Text: "💩", Style: italic}},
	})
}

func TestDivideEdge(t *testing.T) {
	segments := []core.Segment{{Text: "foo"}, {Text: "bar"}, {Text: "baz"}}
	segTestAssertLines(t, core.Divide(segments, []int{1, 3, 9}), [][]core.Segment{
		{{Text: "f"}},
		{{Text: "oo"}},
		{{Text: "bar"}, {Text: "baz"}},
	})

	boxSegments := []core.Segment{
		{Text: "╭─"},
		{Text: "────── Placeholder ───────"},
		{Text: "─╮"},
	}
	got := core.Divide(boxSegments, []int{30, 60})
	segTestAssertLines(t, got, [][]core.Segment{boxSegments, {}})

	// Zero cuts yield empty portions.
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "Hello"}}, []int{0, 0}), [][]core.Segment{{}, {}})
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "Hello"}}, []int{0, 1}), [][]core.Segment{{}, {{Text: "H"}}})
	// Negative cut is treated as the sentinel meaning "no more cuts".
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "Hello"}}, []int{-1}), [][]core.Segment{})
	// Empty text segments are skipped.
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "Hello"}, {Text: ""}}, []int{5}), [][]core.Segment{{{Text: "Hello"}}})
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "Hello"}, {Text: ""}}, []int{2}), [][]core.Segment{{{Text: "He"}}})
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: ""}}, []int{1}), [][]core.Segment{{}})
	// Wide characters.
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "あい"}}, []int{1, 3}), [][]core.Segment{
		{{Text: " "}},
		{{Text: "  "}},
	})
	// Newline text is measured by cell length (newline has zero width).
	segTestAssertLines(t, core.Divide([]core.Segment{{Text: "a\nb"}}, []int{1}), [][]core.Segment{{{Text: "a"}}})
}

func TestDivideWithControlSegments(t *testing.T) {
	home := segTestHome()
	ctrl := func() core.Segment {
		return core.Segment{Text: "X", Control: []core.ControlCode{home}}
	}
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{2}),
		[][]core.Segment{{{Text: "ab"}}})
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{1, 3}),
		[][]core.Segment{
			{{Text: "a"}},
			{{Text: "b"}, ctrl(), {Text: "c"}},
		})
	segTestAssertLines(t,
		core.Divide([]core.Segment{ctrl(), {Text: "cd"}}, []int{1}),
		[][]core.Segment{{ctrl(), {Text: "c"}}})
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, ctrl()}, []int{2}),
		[][]core.Segment{{{Text: "ab"}}})
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, ctrl()}, []int{1, 2}),
		[][]core.Segment{{{Text: "a"}}, {{Text: "b"}}})
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, ctrl(), {Text: "cd"}}, []int{0, 2}),
		[][]core.Segment{{}, {{Text: "ab"}}})
	// Empty control segments with empty text are skipped entirely.
	emptyCtrl := core.Segment{Text: "", Control: []core.ControlCode{home}}
	segTestAssertLines(t,
		core.Divide([]core.Segment{{Text: "ab"}, emptyCtrl, {Text: "cd"}}, []int{3}),
		[][]core.Segment{{{Text: "ab"}, {Text: "c"}}})
}

func TestSegmentsRenderable(t *testing.T) {
	segments := core.NewSegments([]core.Segment{{Text: "foo"}})
	got := segments.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{{Text: "foo"}})

	segments = core.NewSegments([]core.Segment{{Text: "foo"}}, true)
	got = segments.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{{Text: "foo"}, {Text: "\n"}})

	// Value literal is also a Renderable.
	var renderable core.Renderable = core.Segments{Segments: []core.Segment{{Text: "a"}, {Text: "b"}}, NewLines: true}
	got = renderable.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{
		{Text: "a"}, {Text: "\n"},
		{Text: "b"}, {Text: "\n"},
	})

	// The constructor copies the slice.
	input := []core.Segment{{Text: "foo"}}
	segments = core.NewSegments(input)
	input[0] = core.Segment{Text: "changed"}
	segTestAssertSegments(t, segments.Render(nil, geometry.ConsoleOptions{}), []core.Segment{{Text: "foo"}})

	// Empty renders nothing.
	got = core.NewSegments(nil).Render(nil, geometry.ConsoleOptions{})
	if len(got) != 0 || got == nil {
		t.Errorf("empty Segments should render an empty non-nil slice, got %#v", got)
	}
}

func TestSegmentLinesRenderable(t *testing.T) {
	lines := [][]core.Segment{
		{{Text: "hello"}, {Text: " "}, {Text: "world"}},
		{{Text: "foo"}},
	}
	segmentLines := core.NewSegmentLines(lines)
	got := segmentLines.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{
		{Text: "hello"}, {Text: " "}, {Text: "world"}, {Text: "foo"},
	})

	segmentLines = core.NewSegmentLines(lines, true)
	got = segmentLines.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{
		{Text: "hello"}, {Text: " "}, {Text: "world"}, {Text: "\n"},
		{Text: "foo"}, {Text: "\n"},
	})

	var renderable core.Renderable = core.SegmentLines{Lines: lines, NewLines: true}
	got = renderable.Render(nil, geometry.ConsoleOptions{})
	if len(got) != 6 {
		t.Errorf("SegmentLines literal render: got %d segments, want 6", len(got))
	}

	// The constructor copies the outer slice.
	input := [][]core.Segment{{{Text: "first"}}}
	segmentLines = core.NewSegmentLines(input)
	input[0] = []core.Segment{{Text: "changed"}}
	segTestAssertSegments(t, segmentLines.Render(nil, geometry.ConsoleOptions{}), []core.Segment{{Text: "first"}})

	empty := core.NewSegmentLines(nil).Render(nil, geometry.ConsoleOptions{})
	if len(empty) != 0 || empty == nil {
		t.Errorf("empty SegmentLines should render an empty non-nil slice, got %#v", empty)
	}
}

func TestAlignTop(t *testing.T) {
	null := segTestPtr(stylepkg.NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]core.Segment{{{Text: "X"}}}

	// No extra lines returns a copy.
	got := core.AlignTop(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []core.Segment{{Text: "changed"}}
	if !lines[0][0].Equal(core.Segment{Text: "X"}) {
		t.Errorf("AlignTop should copy the outer slice")
	}

	segTestAssertLines(t, core.AlignTop(lines, 3, 3, null), [][]core.Segment{
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, core.AlignTop(lines, 3, 3, bold, true), [][]core.Segment{
		{{Text: "X"}},
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
	})
	// Cropping when height is smaller.
	segTestAssertLines(t, core.AlignTop([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]core.Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, core.AlignTop([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]core.Segment{
		{{Text: "X"}},
	})
}

func TestAlignMiddle(t *testing.T) {
	null := segTestPtr(stylepkg.NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]core.Segment{{{Text: "X"}}}

	got := core.AlignMiddle(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []core.Segment{{Text: "changed"}}
	if !lines[0][0].Equal(core.Segment{Text: "X"}) {
		t.Errorf("AlignMiddle should copy the outer slice")
	}

	segTestAssertLines(t, core.AlignMiddle(lines, 3, 3, null), [][]core.Segment{
		{{Text: "   ", Style: null}},
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, core.AlignMiddle(lines, 3, 2, null), [][]core.Segment{
		{{Text: "X"}},
		{{Text: "   ", Style: null}},
	})
	segTestAssertLines(t, core.AlignMiddle(lines, 3, 4, bold, true), [][]core.Segment{
		{{Text: "   \n", Style: bold}},
		{{Text: "X"}},
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
	})
	// Cropping.
	segTestAssertLines(t, core.AlignMiddle([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]core.Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, core.AlignMiddle([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]core.Segment{
		{{Text: "X"}},
	})
}

func TestAlignBottom(t *testing.T) {
	null := segTestPtr(stylepkg.NullStyle())
	bold := segTestStyle(t, "bold")
	lines := [][]core.Segment{{{Text: "X"}}}

	got := core.AlignBottom(lines, 3, 1, null)
	segTestAssertLines(t, got, lines)
	got[0] = []core.Segment{{Text: "changed"}}
	if !lines[0][0].Equal(core.Segment{Text: "X"}) {
		t.Errorf("AlignBottom should copy the outer slice")
	}

	segTestAssertLines(t, core.AlignBottom(lines, 3, 3, null), [][]core.Segment{
		{{Text: "   ", Style: null}},
		{{Text: "   ", Style: null}},
		{{Text: "X"}},
	})
	segTestAssertLines(t, core.AlignBottom(lines, 3, 3, bold, true), [][]core.Segment{
		{{Text: "   \n", Style: bold}},
		{{Text: "   \n", Style: bold}},
		{{Text: "X"}},
	})
	// Cropping.
	segTestAssertLines(t, core.AlignBottom([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, 1, null), [][]core.Segment{
		{{Text: "X"}},
	})
	segTestAssertLines(t, core.AlignBottom([][]core.Segment{{{Text: "X"}}, {{Text: "Y"}}}, 3, -1, null), [][]core.Segment{
		{{Text: "X"}},
	})
}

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
		if got := core.StripControlCodes(tc.text); got != tc.want {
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
		if got := core.EscapeControlCodes(tc.text); got != tc.want {
			t.Errorf("EscapeControlCodes(%q): got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestStripAndEscapeTables(t *testing.T) {
	if !reflect.DeepEqual(core.StripControlCodePoints, []rune{7, 8, 11, 12, 13}) {
		t.Errorf("StripControlCodePoints: got %v", core.StripControlCodePoints)
	}
	wantEscape := map[rune]string{7: `\a`, 8: `\b`, 11: `\v`, 12: `\f`, 13: `\r`}
	if !reflect.DeepEqual(core.ControlEscape, wantEscape) {
		t.Errorf("ControlEscape: got %v, want %v", core.ControlEscape, wantEscape)
	}
}

func TestControlCodesFormatTable(t *testing.T) {
	if len(core.ControlCodesFormat) != 16 {
		t.Errorf("ControlCodesFormat has %d entries, want 16", len(core.ControlCodesFormat))
	}
	for controlType := core.ControlType(1); controlType <= 16; controlType++ {
		if _, ok := core.ControlCodesFormat[controlType]; !ok {
			t.Errorf("ControlCodesFormat missing %s", controlType.Name())
		}
	}

	cases := []struct {
		code   core.ControlCode
		format string
	}{
		{core.NewControlCode(core.ControlTypeBell), "\x07"},
		{core.NewControlCode(core.ControlTypeCarriageReturn), "\r"},
		{core.NewControlCode(core.ControlTypeHome), "\x1b[H"},
		{core.NewControlCode(core.ControlTypeClear), "\x1b[2J"},
		{core.NewControlCode(core.ControlTypeEnableAltScreen), "\x1b[?1049h"},
		{core.NewControlCode(core.ControlTypeDisableAltScreen), "\x1b[?1049l"},
		{core.NewControlCode(core.ControlTypeShowCursor), "\x1b[?25h"},
		{core.NewControlCode(core.ControlTypeHideCursor), "\x1b[?25l"},
		{core.NewControlCode(core.ControlTypeCursorUp, 3), "\x1b[3A"},
		{core.NewControlCode(core.ControlTypeCursorDown, 4), "\x1b[4B"},
		{core.NewControlCode(core.ControlTypeCursorForward, 5), "\x1b[5C"},
		{core.NewControlCode(core.ControlTypeCursorBackward, 6), "\x1b[6D"},
		{core.NewControlCode(core.ControlTypeCursorMoveToColumn, 0), "\x1b[1G"},
		{core.NewControlCode(core.ControlTypeCursorMoveToColumn, 5), "\x1b[6G"},
		{core.NewControlCode(core.ControlTypeCursorMoveTo, 5, 10), "\x1b[11;6H"},
		{core.NewControlCode(core.ControlTypeCursorMoveTo, 0, 0), "\x1b[1;1H"},
		{core.NewControlCode(core.ControlTypeEraseInLine, 2), "\x1b[2K"},
		{core.NewControlCode(core.ControlTypeEraseInLine, 0), "\x1b[0K"},
		{core.NewControlCode(core.ControlTypeSetWindowTitle, "hello"), "\x1b]0;hello\x07"},
		{core.NewControlCode(core.ControlTypeSetWindowTitle, "🚀 Loading"), "\x1b]0;🚀 Loading\x07"},
	}
	for _, tc := range cases {
		if got := core.FormatControlCode(tc.code); got != tc.format {
			t.Errorf("FormatControlCode(%s): got %q, want %q", tc.code.Repr(), got, tc.format)
		}
		if got := tc.code.Format(); got != tc.format {
			t.Errorf("ControlCode.Format(%s): got %q, want %q", tc.code.Repr(), got, tc.format)
		}
		formatter := core.ControlCodesFormat[tc.code.Type]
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
		if got := core.FormatControlCode(core.NewControlCode(core.ControlTypeCursorUp, tc.param)); got != tc.want {
			t.Errorf("parameter %T: got %q, want %q", tc.param, got, tc.want)
		}
	}
	// Non-string titles are converted like Python f-strings.
	if got := core.FormatControlCode(core.NewControlCode(core.ControlTypeSetWindowTitle, 42)); got != "\x1b]0;42\x07" {
		t.Errorf("int title: got %q", got)
	}
	if got := core.FormatControlCode(core.NewControlCode(core.ControlTypeSetWindowTitle, nil)); got != "\x1b]0;None\x07" {
		t.Errorf("nil title: got %q", got)
	}
}

func TestFormatControlCodePanics(t *testing.T) {
	cases := []struct {
		name string
		code core.ControlCode
	}{
		{"unknown type", core.NewControlCode(core.ControlType(99))},
		{"missing int parameter", core.NewControlCode(core.ControlTypeCursorUp)},
		{"missing second parameter", core.NewControlCode(core.ControlTypeCursorMoveTo, 1)},
		{"wrong parameter type", core.NewControlCode(core.ControlTypeCursorUp, "x")},
		{"missing title", core.NewControlCode(core.ControlTypeSetWindowTitle)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("expected panic for %s", tc.name)
				}
			}()
			core.FormatControlCode(tc.code)
		})
	}
}

func TestControl(t *testing.T) {
	home := []core.ControlCode{{Type: core.ControlTypeHome}}
	cases := []struct {
		name    string
		control *core.Control
		text    string
		codes   []core.ControlCode
	}{
		{
			"bell",
			core.ControlBell(),
			"\x07",
			[]core.ControlCode{{Type: core.ControlTypeBell}},
		},
		{
			"home",
			core.ControlHome(),
			"\x1b[H",
			home,
		},
		{
			"clear",
			core.ControlClear(),
			"\x1b[2J",
			[]core.ControlCode{{Type: core.ControlTypeClear}},
		},
		{
			"show cursor",
			core.ControlShowCursor(true),
			"\x1b[?25h",
			[]core.ControlCode{{Type: core.ControlTypeShowCursor}},
		},
		{
			"hide cursor",
			core.ControlShowCursor(false),
			"\x1b[?25l",
			[]core.ControlCode{{Type: core.ControlTypeHideCursor}},
		},
		{
			"alt screen enable",
			core.ControlAltScreen(true),
			"\x1b[?1049h\x1b[H",
			[]core.ControlCode{{Type: core.ControlTypeEnableAltScreen}, {Type: core.ControlTypeHome}},
		},
		{
			"alt screen disable",
			core.ControlAltScreen(false),
			"\x1b[?1049l",
			[]core.ControlCode{{Type: core.ControlTypeDisableAltScreen}},
		},
		{
			"title",
			core.ControlTitle("hello"),
			"\x1b]0;hello\x07",
			[]core.ControlCode{core.NewControlCode(core.ControlTypeSetWindowTitle, "hello")},
		},
		{
			"move to",
			core.ControlMoveTo(5, 10),
			"\x1b[11;6H",
			[]core.ControlCode{core.NewControlCode(core.ControlTypeCursorMoveTo, 5, 10)},
		},
		{
			"move",
			core.ControlMove(3, 4),
			"\x1b[3C\x1b[4B",
			[]core.ControlCode{
				core.NewControlCode(core.ControlTypeCursorForward, 3),
				core.NewControlCode(core.ControlTypeCursorDown, 4),
			},
		},
		{
			"move negative",
			core.ControlMove(-3, -4),
			"\x1b[3D\x1b[4A",
			[]core.ControlCode{
				core.NewControlCode(core.ControlTypeCursorBackward, 3),
				core.NewControlCode(core.ControlTypeCursorUp, 4),
			},
		},
		{
			"move zero",
			core.ControlMove(0, 0),
			"",
			[]core.ControlCode{},
		},
		{
			"move to column with y",
			core.ControlMoveToColumn(10, 20),
			"\x1b[11G\x1b[20B",
			[]core.ControlCode{
				core.NewControlCode(core.ControlTypeCursorMoveToColumn, 10),
				core.NewControlCode(core.ControlTypeCursorDown, 20),
			},
		},
		{
			"move to column negative y",
			core.ControlMoveToColumn(10, -20),
			"\x1b[11G\x1b[20A",
			[]core.ControlCode{
				core.NewControlCode(core.ControlTypeCursorMoveToColumn, 10),
				core.NewControlCode(core.ControlTypeCursorUp, 20),
			},
		},
		{
			"move to column default y",
			core.ControlMoveToColumn(5),
			"\x1b[6G",
			[]core.ControlCode{core.NewControlCode(core.ControlTypeCursorMoveToColumn, 5)},
		},
		{
			"move to column zero y",
			core.ControlMoveToColumn(5, 0),
			"\x1b[6G",
			[]core.ControlCode{core.NewControlCode(core.ControlTypeCursorMoveToColumn, 5)},
		},
		{
			"empty",
			core.NewControl(),
			"",
			[]core.ControlCode{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.control.String() != tc.text {
				t.Errorf("String(): got %q, want %q", tc.control.String(), tc.text)
			}
			want := core.Segment{Text: tc.text, Control: tc.codes}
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
	control := core.ControlMove(0, 0)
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
	control := core.ControlBell()
	got := control.Render(nil, geometry.ConsoleOptions{})
	segTestAssertSegments(t, got, []core.Segment{control.Segment})

	// An empty control renders nothing.
	empty := core.NewControl()
	got = empty.Render(nil, geometry.ConsoleOptions{})
	if len(got) != 0 || got == nil {
		t.Errorf("empty Control should render an empty non-nil slice, got %#v", got)
	}

	// Both Control and *Control satisfy Renderable.
	var _ = core.Control.Render
	var renderable core.Renderable = control
	if len(renderable.Render(nil, geometry.ConsoleOptions{})) != 1 {
		t.Errorf("Renderable control should render one segment")
	}
}

func TestNewControlMixedCodes(t *testing.T) {
	control := core.NewControl(core.ControlTypeCarriageReturn, core.NewControlCode(core.ControlTypeEraseInLine, 2))
	want := core.Segment{
		Text: "\r\x1b[2K",
		Control: []core.ControlCode{
			{Type: core.ControlTypeCarriageReturn},
			core.NewControlCode(core.ControlTypeEraseInLine, 2),
		},
	}
	if !control.Segment.Equal(want) {
		t.Errorf("mixed codes: got %s, want %s", control.Segment.Repr(), want.Repr())
	}

	// Pointer control codes are accepted too.
	code := core.NewControlCode(core.ControlTypeCursorUp, 1)
	control = core.NewControl(&code)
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
		{"nil pointer", (*core.ControlCode)(nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("expected panic for %s code", tc.name)
				}
			}()
			core.NewControl(tc.code)
		})
	}
}

func TestControlReprAndString(t *testing.T) {
	control := core.ControlTitle("hello")
	if got := control.String(); got != "\x1b]0;hello\x07" {
		t.Errorf("String(): got %q", got)
	}
	if got := control.Segment.Repr(); got != "Segment('\\x1b]0;hello\\x07', None, [(<ControlType.SET_WINDOW_TITLE: 16>, 'hello')])" {
		t.Errorf("Segment.Repr(): got %q", got)
	}
}
