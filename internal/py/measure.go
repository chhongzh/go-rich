package py

import (
	"strings"
)

// stripTextControlCodes removes the control codes that rich strips when it
// constructs a Text from a string (STRIP_CONTROL_CODES in rich/control.py).
func StripTextControlCodes(text string) string {
	needsStrip := false
	for _, character := range text {
		switch character {
		case 7, 8, 11, 12, 13:
			needsStrip = true
		}
		if needsStrip {
			break
		}
	}
	if !needsStrip {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text))
	for _, character := range text {
		switch character {
		case 7, 8, 11, 12, 13:
			continue
		}
		builder.WriteRune(character)
	}
	return builder.String()
}

// splitPyWords mirrors Python's str.split() with no arguments.
func SplitWords(text string) []string {
	runes := []rune(text)
	words := make([]string, 0)
	position := 0
	for position < len(runes) {
		for position < len(runes) && IsSpace(runes[position]) {
			position++
		}
		start := position
		for position < len(runes) && !IsSpace(runes[position]) {
			position++
		}
		if position > start {
			words = append(words, string(runes[start:position]))
		}
	}
	return words
}

// pySplitLines mirrors Python's str.splitlines().
func SplitLines(text string) []string {
	if text == "" {
		return []string{}
	}
	runes := []rune(text)
	lines := make([]string, 0)
	lineStart := 0
	index := 0
	for index < len(runes) {
		character := runes[index]
		if IsLineBreak(character) {
			lines = append(lines, string(runes[lineStart:index]))
			if character == '\r' && index+1 < len(runes) && runes[index+1] == '\n' {
				index++
			}
			index++
			lineStart = index
			continue
		}
		index++
	}
	if lineStart < len(runes) {
		lines = append(lines, string(runes[lineStart:]))
	}
	return lines
}

// isPyLineBreak reports whether r is a line boundary for Python's splitlines().
func IsLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}
