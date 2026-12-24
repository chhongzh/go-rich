package unicodedata

// CellSpan is a triple of (start, end, width). It is used both for entries in
// the unicode width tables (a codepoint range and its cell width) and for
// grapheme spans returned by SplitGraphemes (rune start/end indices and the
// cell length of the grapheme).
type CellSpan struct {
	Start int
	End   int
	Width int
}

// CellTable contains unicode data required to measure the cell widths of glyphs.
type CellTable struct {
	// UnicodeVersion is the concrete unicode version of the table, e.g. "17.0.0".
	UnicodeVersion string
	// Widths is a sorted list of codepoint ranges with widths other than 1
	// (characters not covered by any range are one cell wide).
	Widths []CellSpan
	// NarrowToWide is the set of characters that become double width when
	// followed by variation selector 16 (U+FE0F).
	NarrowToWide map[rune]struct{}
}
