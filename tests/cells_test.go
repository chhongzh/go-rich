package richtest

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/internal/unicodedata"
)

func TestGetCharacterCellSize(t *testing.T) {
	tests := []struct {
		name string
		char rune
		want int
	}{
		{"nul", 0, 0},
		{"zwj", '\u200d', 0},
		{"ascii", 'a', 1},
		{"pile of poo", '💩', 2},
		{"beyond last table entry", rune(917999 + 1), 0},
		{"cjk", '中', 2},
		{"hiragana", 'あ', 2},
		{"del", 0x7f, 0},
		{"c1 control", 0x9f, 0},
		{"nbsp", 0xa0, 1},
		{"latin1 e acute", 'é', 1},
		{"unit separator", 0x1f, 0},
		{"nerd font private use", '\U000f024d', 1},
		{"box drawing", '┌', 1},
		{"braille", '⠁', 1},
		{"greek", 'α', 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cells.GetCharacterCellSize(tt.char); got != tt.want {
				t.Errorf("GetCharacterCellSize(%q) = %d, want %d", tt.char, got, tt.want)
			}
			if got := cells.GetCharacterCellSize(tt.char, "auto"); got != tt.want {
				t.Errorf("GetCharacterCellSize(%q, auto) = %d, want %d", tt.char, got, tt.want)
			}
			if got := cells.GetCharacterCellSize(tt.char, "latest"); got != tt.want {
				t.Errorf("GetCharacterCellSize(%q, latest) = %d, want %d", tt.char, got, tt.want)
			}
			if got := cells.GetCharacterCellSize(tt.char, "17.0.0"); got != tt.want {
				t.Errorf("GetCharacterCellSize(%q, 17.0.0) = %d, want %d", tt.char, got, tt.want)
			}
		})
	}
}

func TestGetCharacterCellSizeUnicodeVersions(t *testing.T) {
	t.Setenv("UNICODE_VERSION", "")
	// U+1F600 (grinning face) was one cell wide in early unicode versions and
	// became two cells wide later.
	if got := cells.GetCharacterCellSize('😀', "4.1.0"); got != 1 {
		t.Errorf("😀 in 4.1.0 = %d, want 1", got)
	}
	if got := cells.GetCharacterCellSize('😀', "17.0.0"); got != 2 {
		t.Errorf("😀 in 17.0.0 = %d, want 2", got)
	}
	// U+0600 (Arabic number sign) was zero width in old tables, one cell now.
	if got := cells.GetCharacterCellSize(0x0600, "4.1.0"); got != 0 {
		t.Errorf("U+0600 in 4.1.0 = %d, want 0", got)
	}
	if got := cells.GetCharacterCellSize(0x0600, "17.0.0"); got != 1 {
		t.Errorf("U+0600 in 17.0.0 = %d, want 1", got)
	}
}

func TestLoadCellTableAllVersions(t *testing.T) {
	if len(unicodedata.UnicodeVersions) != 21 {
		t.Fatalf("expected 21 unicode versions, got %d", len(unicodedata.UnicodeVersions))
	}
	for _, version := range unicodedata.UnicodeVersions {
		table := cells.LoadCellTable(version)
		if table == nil {
			t.Fatalf("LoadCellTable(%q) returned nil", version)
		}
		if table.UnicodeVersion != version {
			t.Errorf("LoadCellTable(%q).UnicodeVersion = %q", version, table.UnicodeVersion)
		}
		if len(table.Widths) == 0 {
			t.Errorf("LoadCellTable(%q) has no widths", version)
		}
		if len(table.NarrowToWide) != 213 {
			t.Errorf("LoadCellTable(%q) narrow_to_wide has %d entries, want 213", version, len(table.NarrowToWide))
		}
	}
}

func TestUnicodeVersionSelection(t *testing.T) {
	tests := []struct {
		versionIn string
		want      string
	}{
		// Lower versions pick the first (4.1.0).
		{"0", "4.1.0"},
		{"1", "4.1.0"},
		{"1.0", "4.1.0"},
		{"1.0.0", "4.1.0"},
		{"4.0.0", "4.1.0"},
		{"4.0.2", "4.1.0"},
		{"4.1.0", "4.1.0"},
		{"4.1.1", "4.1.0"},
		{"4.2.1", "4.1.0"},
		// Nearest version lower.
		{"5", "5.0.0"},
		{"5.0", "5.0.0"},
		{"5.0.0", "5.0.0"},
		{"5.0.1", "5.0.0"},
		{"5.1.0", "5.1.0"},
		{"5.1.1", "5.1.0"},
		{"12.1.0", "12.1.0"},
		{"12.1.5", "12.1.0"},
		{"12.2.0", "12.1.0"},
		// Maximum version if greater than the maximum.
		{"17.0.0", "17.0.0"},
		{"17.0.1", "17.0.0"},
		{"17.1.0", "17.0.0"},
		{"18.0.0", "17.0.0"},
		// Invalid versions load the latest unicode data.
		{"foo", "17.0.0"},
		{"a.b.c", "17.0.0"},
		{"1.2.3a", "17.0.0"},
		{"latest", "17.0.0"},
	}
	for _, tt := range tests {
		if got := cells.ResolveUnicodeVersion(tt.versionIn); got != tt.want {
			t.Errorf("ResolveUnicodeVersion(%q) = %q, want %q", tt.versionIn, got, tt.want)
		}
		if got := cells.LoadCellTable(tt.versionIn).UnicodeVersion; got != tt.want {
			t.Errorf("LoadCellTable(%q).UnicodeVersion = %q, want %q", tt.versionIn, got, tt.want)
		}
	}
}

func TestResolveUnicodeVersionAuto(t *testing.T) {
	t.Setenv("UNICODE_VERSION", "13.0.0")
	if got := cells.ResolveUnicodeVersion("auto"); got != "13.0.0" {
		t.Errorf("auto with UNICODE_VERSION=13.0.0 = %q, want 13.0.0", got)
	}
	t.Setenv("UNICODE_VERSION", "not-a-version")
	if got := cells.ResolveUnicodeVersion("auto"); got != "17.0.0" {
		t.Errorf("auto with invalid UNICODE_VERSION = %q, want 17.0.0", got)
	}
	t.Setenv("UNICODE_VERSION", "")
	if got := cells.ResolveUnicodeVersion("auto"); got != "17.0.0" {
		t.Errorf("auto with empty UNICODE_VERSION = %q, want 17.0.0", got)
	}
}

func TestParseUnicodeVersion(t *testing.T) {
	tests := []struct {
		input   string
		want    [3]int
		wantErr bool
	}{
		{"1", [3]int{1, 0, 0}, false},
		{"1.0", [3]int{1, 0, 0}, false},
		{"1.2", [3]int{1, 2, 0}, false},
		{"1.2.3", [3]int{1, 2, 3}, false},
		{"1.2.3.4", [3]int{1, 2, 3}, false},
		{" 5 . 2 ", [3]int{5, 2, 0}, false},
		{"1_0.0.0", [3]int{10, 0, 0}, false},
		{"", [3]int{}, true},
		{"foo", [3]int{}, true},
		{"1.2.3a", [3]int{}, true},
		{"a.b.c", [3]int{}, true},
		{"1..2", [3]int{}, true},
		{"1_.2", [3]int{}, true},
		{"1__0", [3]int{}, true},
		{"_1", [3]int{}, true},
	}
	for _, tt := range tests {
		got, err := cells.ParseUnicodeVersion(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseUnicodeVersion(%q) expected error, got %v", tt.input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseUnicodeVersion(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseUnicodeVersion(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestLoadCellTableDefault(t *testing.T) {
	t.Setenv("UNICODE_VERSION", "")
	if got := cells.LoadCellTable().UnicodeVersion; got != "17.0.0" {
		t.Errorf("LoadCellTable() = %q, want 17.0.0", got)
	}
	if got := cells.LoadCellTable("auto").UnicodeVersion; got != "17.0.0" {
		t.Errorf("LoadCellTable(auto) = %q, want 17.0.0", got)
	}
}

func TestCellLenLongAndShortStrings(t *testing.T) {
	// Long strings don't use the cached implementation.
	if got := cells.CellLen(strings.Repeat("abc", 200)); got != 600 {
		t.Errorf("CellLen(abc*200) = %d, want 600", got)
	}
	if got := cells.CellLen(strings.Repeat("a", 512)); got != 512 {
		t.Errorf("CellLen(a*512) = %d, want 512", got)
	}
	// Short strings use the cached implementation.
	if got := cells.CellLen(strings.Repeat("abc", 100)); got != 300 {
		t.Errorf("CellLen(abc*100) = %d, want 300", got)
	}
	if got := cells.CellLen(strings.Repeat("a", 511)); got != 511 {
		t.Errorf("CellLen(a*511) = %d, want 511", got)
	}
	// CachedCellLen always caches.
	if got := cells.CachedCellLen("abc"); got != 3 {
		t.Errorf("CachedCellLen(abc) = %d, want 3", got)
	}
	if got := cells.CachedCellLen("abc"); got != 3 {
		t.Errorf("CachedCellLen(abc) second call = %d, want 3", got)
	}
}

func TestCellLen(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"中文", 4},
		{"ありがとう", 10},
		{"💩", 2},
		{"👩\u200d🔧", 2},
		{"a👩\u200d🔧b", 4},
		{"⬇", 1},
		{"⬇️", 2},
		{"♻", 1},
		{"♻️", 2},
		{"♻♻️", 3},
		{"\ufe0f", 0},
		{"\u200d", 0},
		{"1\u200d", 1},
		{"1\u200d2", 1},
		{"\x1b", 0},
		{"\U000f024d", 1},
		{"日本語abc", 9},
	}
	for _, tt := range tests {
		if got := cells.CellLen(tt.text); got != tt.want {
			t.Errorf("CellLen(%q) = %d, want %d", tt.text, got, tt.want)
		}
		if got := cells.CachedCellLen(tt.text); got != tt.want {
			t.Errorf("CachedCellLen(%q) = %d, want %d", tt.text, got, tt.want)
		}
	}
	// Non printable characters should report a width of 0.
	for ordinal := 0; ordinal < 31; ordinal++ {
		if got := cells.CellLen(string(rune(ordinal))); got != 0 {
			t.Errorf("CellLen(%d) = %d, want 0", ordinal, got)
		}
	}
}

func TestIsSingleCellWidths(t *testing.T) {
	printable := ""
	for r := rune(32); r < 127; r++ {
		printable += string(r)
	}
	if !cells.IsSingleCellWidths(printable) {
		t.Error("printable ASCII should be single cell")
	}
	if !cells.IsSingleCellWidths("") {
		t.Error("empty string should be single cell")
	}
	const box = "┌─┬┐│ ││├─┼┤│ ││├─┼┤├─┼┤│ ││└─┴┘"
	if !cells.IsSingleCellWidths(box) {
		t.Error("box drawing characters should be single cell")
	}
	for _, character := range "💩😽" {
		if cells.IsSingleCellWidths(string(character)) {
			t.Errorf("%q should not be single cell", character)
		}
	}
	for _, character := range "わさび" {
		if cells.IsSingleCellWidths(string(character)) {
			t.Errorf("%q should not be single cell", character)
		}
	}
}

func TestSetCellSize(t *testing.T) {
	tests := []struct {
		text  string
		total int
		want  string
	}{
		{"foo", 0, ""},
		{"f", 0, ""},
		{"", 0, ""},
		{"😽😽", 0, ""},
		{"foo", 2, "fo"},
		{"foo", 3, "foo"},
		{"foo", 4, "foo "},
		{"😽😽", 4, "😽😽"},
		{"😽😽", 3, "😽 "},
		{"😽😽", 2, "😽"},
		{"😽😽", 1, " "},
		{"😽😽", 5, "😽😽 "},
		{"", 5, "     "},
	}
	for _, tt := range tests {
		if got := cells.SetCellSize(tt.text, tt.total); got != tt.want {
			t.Errorf("SetCellSize(%q, %d) = %q, want %q", tt.text, tt.total, got, tt.want)
		}
	}
}

func TestSetCellSizeInfinite(t *testing.T) {
	const thai = "เป็นเกมที่ต้องมีความอดทนมากที่สุดตั้งเเต่เคยเล่นมา"
	for size := 0; size < 38; size++ {
		result := cells.SetCellSize(thai, size)
		if got := cells.CellLen(result); got != size {
			t.Errorf("CellLen(SetCellSize(thai, %d)) = %d, want %d (result %q)", size, got, size, result)
		}
	}
}

func TestSplitText(t *testing.T) {
	const fm = "👩\u200d🔧"
	tests := []struct {
		text  string
		pos   int
		left  string
		right string
	}{
		// Edge cases.
		{"", -1, "", ""},
		{"x", -1, "", "x"},
		{"x", 1, "x", ""},
		{"x", 2, "x", ""},
		{"", 0, "", ""},
		{"", 1, "", ""},
		{"a", 0, "", "a"},
		{"a", 1, "a", ""},
		// Simple double width character.
		{"💩", 0, "", "💩"},
		{"💩", 1, " ", " "},
		{"💩", 2, "💩", ""},
		{"💩x", 1, " ", " x"},
		{"💩x", 2, "💩", "x"},
		{"💩x", 3, "💩x", ""},
		// Multi-codepoint emoji.
		{fm, 0, "", fm},
		{fm, 1, " ", " "},
		{fm, 2, fm, ""},
		{fm + "x", 1, " ", " x"},
		{fm + "x", 2, fm, "x"},
		{fm + "x", 3, fm + "x", ""},
		// More edge cases.
		{"xxxxxxxxxxxxxxx💩💩", 10, "xxxxxxxxxx", "xxxxx💩💩"},
		{"xxxxxxxxxxxxxxx💩💩", 15, "xxxxxxxxxxxxxxx", "💩💩"},
		{"xxxxxxxxxxxxxxx💩💩", 16, "xxxxxxxxxxxxxxx ", " 💩"},
		{"💩💩", 3, "💩 ", " "},
		{"💩💩xxxxxxxxxx", 2, "💩", "💩xxxxxxxxxx"},
		{"💩💩xxxxxxxxxx", 3, "💩 ", " xxxxxxxxxx"},
		{"💩💩xxxxxxxxxx", 4, "💩💩", "xxxxxxxxxx"},
		{"a💩", 2, "a ", " "},
		{"a💩", 3, "a💩", ""},
		// Negative offsets on a double width string.
		{"💩", -2, "", "💩"},
		// Negative offsets on single-cell strings follow Python slicing.
		{"abc", -2, "a", "bc"},
	}
	for _, tt := range tests {
		left, right := cells.SplitText(tt.text, tt.pos)
		if left != tt.left || right != tt.right {
			t.Errorf("SplitText(%q, %d) = (%q, %q), want (%q, %q)", tt.text, tt.pos, left, right, tt.left, tt.right)
		}
	}
}

func TestSplitTextBeyondLength(t *testing.T) {
	// Upstream raises IndexError for these; the Go port returns the whole text.
	for _, tt := range []struct {
		text string
		pos  int
	}{
		{"💩", 3},
		{"💩💩", 5},
		{"💩x", 4},
		{"a💩", 4},
	} {
		left, right := cells.SplitText(tt.text, tt.pos)
		if left != tt.text || right != "" {
			t.Errorf("SplitText(%q, %d) = (%q, %q), want (%q, %q)", tt.text, tt.pos, left, right, tt.text, "")
		}
	}
	// All zero-width text: upstream divides by zero; the Go port returns the text.
	left, right := cells.SplitText("\x1b", 1)
	if left != "\x1b" || right != "" {
		t.Errorf("SplitText(ESC, 1) = (%q, %q), want (ESC, empty)", left, right)
	}
}

func TestChopCells(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  []string
	}{
		{"abcdefghijk", 3, []string{"abc", "def", "ghi", "jk"}},
		{"ありがとう", 3, []string{"あ", "り", "が", "と", "う"}},
		{"あ1り234が5と6う78", 3, []string{"あ1", "り2", "34", "が5", "と6", "う7", "8"}},
		{"", 3, []string{}},
		{"\x1b", 3, []string{}},
		{"\x1b\x1b", 3, []string{}},
		{"\x1b\x1b\x1b", 3, []string{}},
		{"\x1b\x1b\x1b\x1b", 3, []string{}},
		{"abcdefghijklmnopqrstuvwxyz", 10, []string{"abcdefghij", "klmnopqrst", "uvwxyz"}},
		{"", 0, []string{}},
	}
	for _, tt := range tests {
		got := cells.ChopCells(tt.text, tt.width)
		if !slices.Equal(got, tt.want) {
			t.Errorf("ChopCells(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
		}
	}
	// A negative width produces no lines (Python's range with a negative step).
	if got := cells.ChopCells("abc", -1); len(got) != 0 {
		t.Errorf("ChopCells(abc, -1) = %q, want empty", got)
	}
	// Non single-cell text with width 0 matches the upstream quirk.
	if got := cells.ChopCells("あり", 0); !slices.Equal(got, []string{"", "あ", "り"}) {
		t.Errorf("ChopCells(あり, 0) = %q", got)
	}
}

func TestSplitGraphemes(t *testing.T) {
	tests := []struct {
		text   string
		spans  []unicodedata.CellSpan
		length int
	}{
		{"", []unicodedata.CellSpan{}, 0},
		{"a", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}}, 1},
		{"ab", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}, {Start: 1, End: 2, Width: 1}}, 2},
		{"💩", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 2}}, 2},
		{"わさび", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 2}, {Start: 1, End: 2, Width: 2}, {Start: 2, End: 3, Width: 2}}, 6},
		{"👩\u200d🔧", []unicodedata.CellSpan{{Start: 0, End: 3, Width: 2}}, 2},
		{"a👩\u200d🔧", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}, {Start: 1, End: 4, Width: 2}}, 3},
		{"a👩\u200d🔧b", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}, {Start: 1, End: 4, Width: 2}, {Start: 4, End: 5, Width: 1}}, 4},
		{"⬇", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}}, 1},
		{"⬇️", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 2}}, 2},
		{"♻", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}}, 1},
		{"♻️", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 2}}, 2},
		{"♻♻️", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 1}, {Start: 1, End: 3, Width: 2}}, 3},
		{"\x1b", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 0}}, 0},
		{"\x1b\x1b", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 0}}, 0},
		{"\ufe0f", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 0}}, 0},
		{"\ufe0f\ufe0f", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 0}}, 0},
		{"\u200d", []unicodedata.CellSpan{{Start: 0, End: 1, Width: 0}}, 0},
		{"\u200d\u200d", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 0}}, 0},
		{"\x1b\ufe0f", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 0}}, 0},
		{"\u200d\ufe0f", []unicodedata.CellSpan{{Start: 0, End: 2, Width: 0}}, 0},
	}
	for _, tt := range tests {
		spans, cellLength := cells.SplitGraphemes(tt.text)
		if !reflect.DeepEqual(spans, tt.spans) {
			t.Errorf("SplitGraphemes(%q) spans = %v, want %v", tt.text, spans, tt.spans)
		}
		if cellLength != tt.length {
			t.Errorf("SplitGraphemes(%q) cell length = %d, want %d", tt.text, cellLength, tt.length)
		}
		if got := cells.CellLen(tt.text); got != tt.length {
			t.Errorf("CellLen(%q) = %d, want %d", tt.text, got, tt.length)
		}
	}
}
