package cells

import (
	"strings"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/internal/py"
)

// Word is a word match produced by Words: the rune start index (inclusive),
// the rune end index (exclusive) and the matched text. A "word" may include
// the actual word and any whitespace to its right (and any leading whitespace).
type Word struct {
	Start int
	End   int
	Text  string
}

// Words returns each word from the text as a Word containing (start_index,
// end_index, word). A "word" in this context may include the actual word and
// any whitespace to the right. It mirrors the regular expression r"\s*\S+\s*".
func Words(text string) []Word {
	runes := []rune(text)
	words := make([]Word, 0)
	position := 0
	for position < len(runes) {
		start := position
		for position < len(runes) && py.IsSpace(runes[position]) {
			position++
		}
		if position >= len(runes) {
			// Only whitespace remains, which cannot match r"\s*\S+\s*".
			break
		}
		for position < len(runes) && !py.IsSpace(runes[position]) {
			position++
		}
		for position < len(runes) && py.IsSpace(runes[position]) {
			position++
		}
		words = append(words, Word{
			Start: start,
			End:   position,
			Text:  string(runes[start:position]),
		})
	}
	return words
}

// DivideLine, given a string of text and a width (measured in cells), returns
// a list of cell offsets (rune indices) at which the string should be split in
// order for it to fit within the given width.
//
// If fold is true, words longer than width will be folded onto a new line.
// If fold is false, words longer than width are left to be cropped by the
// caller.
func DivideLine(text string, width int, fold bool) []int {
	breakPositions := make([]int, 0)
	cellOffset := 0

	for _, word := range Words(text) {
		start := word.Start
		wordLength := CellLen(strings.TrimRightFunc(word.Text, py.IsSpace))
		if width-cellOffset >= wordLength {
			// Simplest case - the word fits within the remaining width for this line.
			cellOffset += CellLen(word.Text)
			continue
		}

		// Not enough space remaining for this word on the current line.
		switch {
		case wordLength > width && fold:
			// The word doesn't fit on any line, so fold it across multiple lines.
			breakPositions, cellOffset = foldLongWord(breakPositions, word.Text, start, width, cellOffset)
		case wordLength > width:
			// The word doesn't fit on any line and folding isn't allowed, so crop it.
			if start != 0 {
				breakPositions = append(breakPositions, start)
			}
			cellOffset = CellLen(word.Text)
		case cellOffset != 0 && start != 0:
			// The word doesn't fit within the remaining space on the current
			// line, but it *can* fit on to the next (empty) line.
			breakPositions = append(breakPositions, start)
			cellOffset = CellLen(word.Text)
		}
	}

	return breakPositions
}

// foldLongWord folds a word longer than width across multiple lines, appending
// the break positions and returning the new break positions and cell offset.
func foldLongWord(breakPositions []int, wordText string, start, width, cellOffset int) ([]int, int) {
	foldedWord := ChopCells(wordText, width)
	for _, item := range LoopLast(foldedWord) {
		if start != 0 {
			breakPositions = append(breakPositions, start)
		}
		if item.Last {
			cellOffset = CellLen(item.Value)
		} else {
			start += utf8.RuneCountInString(item.Value)
		}
	}
	return breakPositions, cellOffset
}
