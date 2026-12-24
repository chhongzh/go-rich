package py

import (
	"unicode"
)

// isPySpace reports whether r is whitespace according to Python's \s / str.isspace.
// Go's unicode.IsSpace covers the Unicode White_Space property; Python also
// treats the file/group/record/unit separators (U+001C..U+001F) as whitespace.
func IsSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}
