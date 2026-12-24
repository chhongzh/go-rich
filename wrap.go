package rich

// Port of rich/_wrap.py.

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Word is a word match produced by Words: the rune start index (inclusive),
// the rune end index (exclusive) and the matched text. A "word" may include
// the actual word and any whitespace to its right (and any leading whitespace).
type Word struct {
	Start int
	End   int
	Text  string
}

// isPySpace reports whether r is whitespace according to Python's \s / str.isspace.
// Go's unicode.IsSpace covers the Unicode White_Space property; Python also
// treats the file/group/record/unit separators (U+001C..U+001F) as whitespace.
func isPySpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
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
		for position < len(runes) && isPySpace(runes[position]) {
			position++
		}
		if position >= len(runes) {
			// Only whitespace remains, which cannot match r"\s*\S+\s*".
			break
		}
		for position < len(runes) && !isPySpace(runes[position]) {
			position++
		}
		for position < len(runes) && isPySpace(runes[position]) {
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
		wordLength := CellLen(strings.TrimRightFunc(word.Text, isPySpace))
		remainingSpace := width - cellOffset
		wordFitsRemainingSpace := remainingSpace >= wordLength

		if wordFitsRemainingSpace {
			// Simplest case - the word fits within the remaining width for this line.
			cellOffset += CellLen(word.Text)
			continue
		}

		// Not enough space remaining for this word on the current line.
		if wordLength > width {
			// The word doesn't fit on any line, so we can't simply place it on
			// the next line.
			if fold {
				// Fold the word across multiple lines.
				foldedWord := ChopCells(word.Text, width)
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
			} else {
				// Folding isn't allowed, so crop the word.
				if start != 0 {
					breakPositions = append(breakPositions, start)
				}
				cellOffset = CellLen(word.Text)
			}
		} else if cellOffset != 0 && start != 0 {
			// The word doesn't fit within the remaining space on the current
			// line, but it *can* fit on to the next (empty) line.
			breakPositions = append(breakPositions, start)
			cellOffset = CellLen(word.Text)
		}
	}

	return breakPositions
}
