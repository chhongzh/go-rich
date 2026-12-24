package rich

import (
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	tests := []struct {
		text string
		want []Word
	}{
		{"", []Word{}},
		{"   ", []Word{}},
		{"a", []Word{{0, 1, "a"}}},
		{"a b", []Word{{0, 2, "a "}, {2, 3, "b"}}},
		{"  hello  world ", []Word{{0, 9, "  hello  "}, {9, 15, "world "}}},
		{"a\tb\nc", []Word{{0, 2, "a\t"}, {2, 4, "b\n"}, {4, 5, "c"}}},
		{"こんにちは 世界", []Word{{0, 6, "こんにちは "}, {6, 8, "世界"}}},
		{"x\u00a0y z", []Word{{0, 2, "x\u00a0"}, {2, 4, "y "}, {4, 5, "z"}}},
		{"a\n", []Word{{0, 2, "a\n"}}},
		{"\n a", []Word{{0, 3, "\n a"}}},
		{"😀😀 😀", []Word{{0, 3, "😀😀 "}, {3, 4, "😀"}}},
	}
	for _, tt := range tests {
		got := Words(tt.text)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Words(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

func TestDivideLine(t *testing.T) {
	tests := []struct {
		text  string
		width int
		fold  bool
		want  []int
	}{
		{"", 10, true, []int{}},
		{"   ", 10, true, []int{}},
		{"abc", 10, true, []int{}},
		{"abc", 2, true, []int{2}},
		{"abc", 2, false, []int{}},
		{"hello world", 5, true, []int{6}},
		{"hello world", 5, false, []int{6}},
		{"hello world", 11, true, []int{}},
		{"hello world", 11, false, []int{}},
		{"hello world", 6, true, []int{6}},
		{"  hello  world ", 5, true, []int{5, 9}},
		{"foobar", 4, true, []int{4}},
		{"foobar", 4, false, []int{}},
		{"foo barbaz", 4, true, []int{4, 8}},
		{"foo barbaz", 4, false, []int{4}},
		{"a b c d e f", 2, true, []int{2, 4, 6, 8, 10}},
		{"a b c d e f", 2, false, []int{2, 4, 6, 8, 10}},
		{"こんにちは世界", 5, true, []int{2, 4, 6}},
		{"こんにちは世界", 5, false, []int{}},
		{"こんにちは世界", 4, true, []int{2, 4, 6}},
		{"hello こんにちは world", 6, true, []int{6, 9, 12}},
		{"hello こんにちは world", 6, false, []int{6, 12}},
		{"😀😀😀", 3, true, []int{1, 2}},
		{"😀😀😀", 4, true, []int{2}},
		{"ab 😀😀😀 cd", 5, true, []int{3, 5}},
		{"supercalifragilisticexpialidocious", 10, true, []int{10, 20, 30}},
		{"supercalifragilisticexpialidocious", 10, false, []int{}},
		{"a\tb\nc", 3, true, []int{}},
		{"x\u00a0y z", 3, true, []int{4}},
		{"12345 abcdefghijklmnopqrstuvwyxzABCDEFGHIJKLMNOPQRSTUVWXYZ 12345", 10, true, []int{6, 16, 26, 36, 46, 56}},
		{"12345 abcdefghijklmnopqrstuvwyxzABCDEFGHIJKLMNOPQRSTUVWXYZ 12345", 10, false, []int{6, 59}},
	}
	for _, tt := range tests {
		got := DivideLine(tt.text, tt.width, tt.fold)
		if !slices.Equal(got, tt.want) {
			t.Errorf("DivideLine(%q, %d, %v) = %v, want %v", tt.text, tt.width, tt.fold, got, tt.want)
		}
	}
}

func TestDivideLineNoFoldDoesNotSplitShortWords(t *testing.T) {
	// A long word is not folded, but a later word that fits on its own line is.
	got := DivideLine("abcdefghijklmnopqrstuvwxyz short", 10, false)
	want := []int{27}
	if !slices.Equal(got, want) {
		t.Errorf("DivideLine = %v, want %v", got, want)
	}
}

// --- loop.go tests ---

func TestLoopFirst(t *testing.T) {
	if got := LoopFirst([]string{}); len(got) != 0 {
		t.Errorf("LoopFirst([]) = %v, want empty", got)
	}
	values := []string{"apples", "oranges", "pears", "lemons"}
	got := LoopFirst(values)
	want := []LoopItem[string]{
		{First: true, Index: 0, Value: "apples"},
		{First: false, Index: 1, Value: "oranges"},
		{First: false, Index: 2, Value: "pears"},
		{First: false, Index: 3, Value: "lemons"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("LoopFirst = %v, want %v", got, want)
	}
}

func TestLoopLast(t *testing.T) {
	if got := LoopLast([]int{}); len(got) != 0 {
		t.Errorf("LoopLast([]) = %v, want empty", got)
	}
	values := []string{"apples", "oranges", "pears", "lemons"}
	got := LoopLast(values)
	want := []LoopItem[string]{
		{Last: false, Index: 0, Value: "apples"},
		{Last: false, Index: 1, Value: "oranges"},
		{Last: false, Index: 2, Value: "pears"},
		{Last: true, Index: 3, Value: "lemons"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("LoopLast = %v, want %v", got, want)
	}
	// Single item is both first and last in Python; LoopLast flags it as last.
	single := LoopLast([]string{"only"})
	if len(single) != 1 || !single[0].Last || single[0].Value != "only" {
		t.Errorf("LoopLast(single) = %v", single)
	}
}

func TestLoopFirstLast(t *testing.T) {
	if got := LoopFirstLast([]string{}); len(got) != 0 {
		t.Errorf("LoopFirstLast([]) = %v, want empty", got)
	}
	values := []string{"apples", "oranges", "pears", "lemons"}
	got := LoopFirstLast(values)
	want := []LoopItem[string]{
		{First: true, Last: false, Index: 0, Value: "apples"},
		{First: false, Last: false, Index: 1, Value: "oranges"},
		{First: false, Last: false, Index: 2, Value: "pears"},
		{First: false, Last: true, Index: 3, Value: "lemons"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("LoopFirstLast = %v, want %v", got, want)
	}
	single := LoopFirstLast([]int{7})
	if len(single) != 1 || !single[0].First || !single[0].Last || single[0].Index != 0 || single[0].Value != 7 {
		t.Errorf("LoopFirstLast(single) = %v", single)
	}
}

// --- ratio.go tests ---

func richTestInt(value int) *int {
	return &value
}

func richTestEdge(size *int, ratio, minimumSize int) RatioEdge {
	return RatioEdge{Size: size, Ratio: ratio, MinimumSize: minimumSize}
}

func TestRatioReduce(t *testing.T) {
	tests := []struct {
		total    int
		ratios   []int
		maximums []int
		values   []int
		want     []int
	}{
		{20, []int{2, 4}, []int{20, 20}, []int{5, 5}, []int{-2, -8}},
		{20, []int{2, 4}, []int{1, 1}, []int{5, 5}, []int{4, 4}},
		{20, []int{2, 4}, []int{1, 1}, []int{2, 2}, []int{1, 1}},
		{3, []int{2, 4}, []int{3, 3}, []int{2, 2}, []int{1, 0}},
		{3, []int{2, 4}, []int{3, 3}, []int{0, 0}, []int{-1, -2}},
		{3, []int{0, 0}, []int{3, 3}, []int{4, 4}, []int{4, 4}},
		// Python's round() rounds half to even.
		{5, []int{1, 1}, []int{10, 10}, []int{10, 10}, []int{8, 7}},
		{3, []int{1, 1}, []int{10, 10}, []int{10, 10}, []int{8, 9}},
		{7, []int{1, 2}, []int{10, 10}, []int{10, 10}, []int{8, 5}},
		{20, []int{1, 2, 3}, []int{10, 20, 30}, []int{100, 100, 100}, []int{97, 93, 90}},
	}
	for _, tt := range tests {
		got := RatioReduce(tt.total, tt.ratios, tt.maximums, tt.values)
		if !slices.Equal(got, tt.want) {
			t.Errorf("RatioReduce(%d, %v, %v, %v) = %v, want %v",
				tt.total, tt.ratios, tt.maximums, tt.values, got, tt.want)
		}
	}
	// A slot with a zero maximum keeps its value and contributes no ratio.
	got := RatioReduce(10, []int{1, 1}, []int{0, 10}, []int{7, 7})
	if !slices.Equal(got, []int{7, -3}) {
		t.Errorf("RatioReduce with zero maximum = %v, want [7 -3]", got)
	}
	// Mismatched lengths are truncated like Python's zip.
	got = RatioReduce(10, []int{1, 1, 1}, []int{10, 10}, []int{10, 10, 10})
	if len(got) != 2 {
		t.Errorf("RatioReduce zip truncation length = %d, want 2", len(got))
	}
}

func TestRatioResolve(t *testing.T) {
	tests := []struct {
		name  string
		total int
		edges []RatioEdge
		want  []int
	}{
		{"empty", 100, nil, []int{}},
		{"fixed then flexible", 100, []RatioEdge{
			{Size: richTestInt(100), Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{100, 1}},
		{"single flexible", 100, []RatioEdge{
			{Size: nil, Ratio: 1},
		}, []int{100}},
		{"two equal", 100, []RatioEdge{
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{50, 50}},
		{"fixed and two equal", 100, []RatioEdge{
			{Size: richTestInt(20), Ratio: 1},
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{20, 40, 40}},
		{"fixed and two ratio", 100, []RatioEdge{
			{Size: richTestInt(40), Ratio: 1},
			{Size: nil, Ratio: 2},
			{Size: nil, Ratio: 1},
		}, []int{40, 40, 20}},
		{"minimum constraint", 100, []RatioEdge{
			{Size: richTestInt(40), Ratio: 1},
			{Size: nil, Ratio: 2},
			{Size: nil, Ratio: 1, MinimumSize: 25},
		}, []int{40, 35, 25}},
		{"thirds", 100, []RatioEdge{
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{33, 33, 34}},
		{"no room for flexible", 50, []RatioEdge{
			{Size: richTestInt(30), Ratio: 1},
			{Size: nil, Ratio: 1, MinimumSize: 10},
			{Size: richTestInt(30), Ratio: 1},
		}, []int{30, 10, 30}},
		{"thirds 110", 110, []RatioEdge{
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{36, 37, 37}},
		{"zero size is flexible", 100, []RatioEdge{
			{Size: richTestInt(0), Ratio: 1},
			{Size: nil, Ratio: 1},
		}, []int{50, 50}},
		{"minimum larger than total", 10, []RatioEdge{
			{Size: nil, Ratio: 1, MinimumSize: 20},
			{Size: nil, Ratio: 1, MinimumSize: 20},
		}, []int{20, 20}},
		{"zero value defaults", 100, []RatioEdge{
			{},
			{},
		}, []int{50, 50}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RatioResolve(tt.total, tt.edges)
			if !slices.Equal(got, tt.want) {
				t.Errorf("RatioResolve(%d, %v) = %v, want %v", tt.total, tt.edges, got, tt.want)
			}
			sum := 0
			for _, size := range got {
				sum += size
			}
			wantSum := 0
			for _, size := range tt.want {
				wantSum += size
			}
			if wantSum == tt.total && sum != tt.total {
				t.Errorf("RatioResolve(%d) sums to %d", tt.total, sum)
			}
		})
	}
}

func TestRatioDistribute(t *testing.T) {
	tests := []struct {
		total    int
		ratios   []int
		minimums []int
		want     []int
	}{
		{10, []int{1}, nil, []int{10}},
		{10, []int{1, 1}, nil, []int{5, 5}},
		{12, []int{1, 3}, nil, []int{3, 9}},
		{0, []int{1, 3}, nil, []int{0, 0}},
		{0, []int{1, 3}, []int{1, 1}, []int{1, 1}},
		{10, []int{1, 0}, nil, []int{10, 0}},
		{10, []int{1, 1, 1}, nil, []int{4, 3, 3}},
		{100, []int{1, 2, 3}, []int{10, 0, 20}, []int{25, 0, 75}},
		{10, []int{2, 3}, []int{}, []int{}},
	}
	for _, tt := range tests {
		var got []int
		if tt.minimums == nil {
			got = RatioDistribute(tt.total, tt.ratios)
		} else {
			got = RatioDistribute(tt.total, tt.ratios, tt.minimums)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("RatioDistribute(%d, %v, %v) = %v, want %v",
				tt.total, tt.ratios, tt.minimums, got, tt.want)
		}
	}
}

func TestRatioDistributePanicsOnZeroRatios(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for zero ratios")
		}
	}()
	RatioDistribute(10, []int{0, 0})
}
