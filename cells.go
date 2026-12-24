package rich

// Port of rich/cells.py.
//
// The unicode width tables live in unicode_data.go (generated from the upstream
// data files by tools/gen_unicode_data.py).  All string indices used by the
// API (spans, break positions, cell positions) are codepoint (rune) indices,
// matching Python's str indexing.

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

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

// singleCellUnicodeRanges are ranges of unicode ordinals that produce a
// 1-cell wide character. This is non-exhaustive, but covers most common
// Western characters (mirrors _SINGLE_CELL_UNICODE_RANGES).
var singleCellUnicodeRanges = [][2]rune{
	{0x20, 0x7E},       // Latin (excluding non-printable)
	{0xA0, 0xAC},       //
	{0xAE, 0x002FF},    //
	{0x00370, 0x00482}, // Greek / Cyrillic
	{0x02500, 0x025FC}, // Box drawing, box elements, geometric shapes
	{0x02800, 0x028FF}, // Braille
}

func isSingleCellRune(r rune) bool {
	for _, rng := range singleCellUnicodeRanges {
		if r >= rng[0] && r <= rng[1] {
			return true
		}
	}
	return false
}

// isSingleCellWidths reports whether every character in text is in the
// single-cell set (the Go equivalent of _is_single_cell_widths).
func isSingleCellWidths(text string) bool {
	for _, r := range text {
		if !isSingleCellRune(r) {
			return false
		}
	}
	return true
}

// unicodeVersionOrDefault resolves the optional variadic unicodeVersion
// parameter used throughout this package. An omitted value means "auto".
func unicodeVersionOrDefault(unicodeVersion []string) string {
	if len(unicodeVersion) > 0 {
		return unicodeVersion[0]
	}
	return "auto"
}

// ParseUnicodeVersion parses a version string into a tuple of 3 integers.
// It mirrors _parse_version in rich._unicode_data: missing components default
// to zero, extra components are truncated, and badly formatted strings return
// an error.
func ParseUnicodeVersion(version string) ([3]int, error) {
	parts := strings.Split(version, ".")
	numbers := make([]int, len(parts))
	for index, part := range parts {
		number, ok := parsePythonInt(part)
		if !ok {
			return [3]int{}, fmt.Errorf("unicode version string '%s' is badly formatted", version)
		}
		numbers[index] = number
	}
	for len(numbers) < 3 {
		numbers = append(numbers, 0)
	}
	return [3]int{numbers[0], numbers[1], numbers[2]}, nil
}

// parsePythonInt parses a base-10 integer the way Python's int(str) does:
// surrounding whitespace is ignored and single underscores may separate digits.
func parsePythonInt(text string) (int, bool) {
	text = strings.TrimFunc(text, isPySpace)
	if text == "" {
		return 0, false
	}
	negative := false
	if text[0] == '+' || text[0] == '-' {
		negative = text[0] == '-'
		text = text[1:]
	}
	if text == "" {
		return 0, false
	}
	var digits strings.Builder
	digits.Grow(len(text))
	previousUnderscore := false
	for index := 0; index < len(text); index++ {
		character := text[index]
		if character == '_' {
			if digits.Len() == 0 || previousUnderscore || index == len(text)-1 {
				return 0, false
			}
			previousUnderscore = true
			continue
		}
		if character < '0' || character > '9' {
			return 0, false
		}
		previousUnderscore = false
		digits.WriteByte(character)
	}
	if digits.Len() == 0 {
		return 0, false
	}
	value, err := strconv.ParseInt(digits.String(), 10, 64)
	if err != nil {
		return 0, false
	}
	if negative {
		value = -value
	}
	if value > math.MaxInt || value < math.MinInt {
		return 0, false
	}
	return int(value), true
}

var resolvedVersionCache sync.Map // map[string]string

// ResolveUnicodeVersion implements the fallback logic of
// rich._unicode_data.load and returns the concrete unicode version that would
// be selected for the given unicodeVersion ("auto", "latest", or a version
// string).
func ResolveUnicodeVersion(unicodeVersion string) string {
	cacheKey := unicodeVersion
	if unicodeVersion == "auto" {
		// Rich caches the resolved table for "auto". Including the environment
		// value in the cache key keeps UNICODE_VERSION changes observable.
		cacheKey = "auto\x00" + os.Getenv("UNICODE_VERSION")
	}
	if cached, ok := resolvedVersionCache.Load(cacheKey); ok {
		return cached.(string)
	}
	resolved := resolveUnicodeVersionUncached(unicodeVersion)
	resolvedVersionCache.Store(cacheKey, resolved)
	return resolved
}

func resolveUnicodeVersionUncached(unicodeVersion string) string {
	switch unicodeVersion {
	case "auto":
		envVersion, ok := os.LookupEnv("UNICODE_VERSION")
		if !ok {
			envVersion = "latest"
		}
		if _, err := ParseUnicodeVersion(envVersion); err != nil {
			// The environment variable is invalid; fall back to latest.
			envVersion = "latest"
		}
		unicodeVersion = envVersion
	case "latest":
		return UnicodeVersionsLatest
	}
	if unicodeVersion == "latest" {
		return UnicodeVersionsLatest
	}
	versionNumbers, err := ParseUnicodeVersion(unicodeVersion)
	if err != nil {
		versionNumbers, _ = ParseUnicodeVersion(UnicodeVersionsLatest)
	}
	version := fmt.Sprintf("%d.%d.%d", versionNumbers[0], versionNumbers[1], versionNumbers[2])
	if _, ok := unicodeVersionSet[version]; ok {
		return version
	}
	// Pick the nearest lower version, mirroring bisect.bisect_left on VERSION_ORDER.
	position := sort.Search(len(unicodeVersionOrder), func(index int) bool {
		order := unicodeVersionOrder[index]
		if order[0] != versionNumbers[0] {
			return order[0] >= versionNumbers[0]
		}
		if order[1] != versionNumbers[1] {
			return order[1] >= versionNumbers[1]
		}
		return order[2] >= versionNumbers[2]
	})
	if position > 0 {
		position--
	}
	return unicodeVersionOrderStrings[position]
}

// LoadCellTable loads the CellTable for the given unicode version.
// unicodeVersion may be "auto" (the default when omitted), "latest", or a
// version string such as "15.0.0".
func LoadCellTable(unicodeVersion ...string) *CellTable {
	version := ResolveUnicodeVersion(unicodeVersionOrDefault(unicodeVersion))
	return unicodeCellTables[version]
}

// getCharacterCellSizeUncached implements the binary search of
// get_character_cell_size.
func getCharacterCellSizeUncached(codepoint rune, version string) int {
	cp := int(codepoint)
	if (cp != 0 && cp < 32) || (cp >= 0x07F && cp < 0x0A0) {
		return 0
	}
	table := LoadCellTable(version).Widths
	if len(table) == 0 {
		return 1
	}
	lastEntry := table[len(table)-1]
	if cp > lastEntry.End {
		return 1
	}
	lowerBound := 0
	upperBound := len(table) - 1
	for lowerBound <= upperBound {
		index := (lowerBound + upperBound) >> 1
		entry := table[index]
		if cp < entry.Start {
			upperBound = index - 1
		} else if cp > entry.End {
			lowerBound = index + 1
		} else {
			return entry.Width
		}
	}
	return 1
}

const characterCellSizeCacheLimit = 4096

type characterCellSizeKey struct {
	character rune
	version   string
}

var (
	characterCellSizeMu    sync.RWMutex
	characterCellSizeCache = make(map[characterCellSizeKey]int)
)

// GetCharacterCellSize gets the cell size of a character.
//
// unicodeVersion may be "auto" (default), "latest" or a concrete version.
// Returns the number of cells (0, 1 or 2) occupied by that character.
func GetCharacterCellSize(character rune, unicodeVersion ...string) int {
	version := unicodeVersionOrDefault(unicodeVersion)
	key := characterCellSizeKey{character: character, version: version}

	characterCellSizeMu.RLock()
	size, ok := characterCellSizeCache[key]
	characterCellSizeMu.RUnlock()
	if ok {
		return size
	}

	size = getCharacterCellSizeUncached(character, version)

	characterCellSizeMu.Lock()
	if len(characterCellSizeCache) >= characterCellSizeCacheLimit {
		characterCellSizeCache = make(map[characterCellSizeKey]int)
	}
	characterCellSizeCache[key] = size
	characterCellSizeMu.Unlock()
	return size
}

const cellLenCacheLimit = 4096

type cellLenKey struct {
	text    string
	version string
}

var (
	cellLenMu    sync.RWMutex
	cellLenCache = make(map[cellLenKey]int)
)

// CachedCellLen gets the number of cells required to display text, always
// using (and populating) the cache.
func CachedCellLen(text string, unicodeVersion ...string) int {
	version := unicodeVersionOrDefault(unicodeVersion)
	key := cellLenKey{text: text, version: version}

	cellLenMu.RLock()
	size, ok := cellLenCache[key]
	cellLenMu.RUnlock()
	if ok {
		return size
	}

	size = cellLenUncached(text, version)

	cellLenMu.Lock()
	if len(cellLenCache) >= cellLenCacheLimit {
		cellLenCache = make(map[cellLenKey]int)
	}
	cellLenCache[key] = size
	cellLenMu.Unlock()
	return size
}

// CellLen gets the cell length of a string (length as it appears in the terminal).
func CellLen(text string, unicodeVersion ...string) int {
	version := unicodeVersionOrDefault(unicodeVersion)
	if utf8.RuneCountInString(text) < 512 {
		return CachedCellLen(text, version)
	}
	return cellLenUncached(text, version)
}

func cellLenUncached(text string, version string) int {
	if isSingleCellWidths(text) {
		return utf8.RuneCountInString(text)
	}

	// "\u200d" is zero width joiner, "\ufe0f" is variation selector 16.
	if !strings.ContainsRune(text, '\u200d') && !strings.ContainsRune(text, '\ufe0f') {
		total := 0
		for _, character := range text {
			total += GetCharacterCellSize(character, version)
		}
		return total
	}

	cellTable := LoadCellTable(version)
	totalWidth := 0
	lastMeasured := rune(-1)

	runes := []rune(text)
	index := 0
	for index < len(runes) {
		character := runes[index]
		if character == '\u200d' || character == '\ufe0f' {
			if character == '\u200d' {
				// Zero width joiner: skip the character it joins.
				index++
			} else if lastMeasured >= 0 {
				if _, ok := cellTable.NarrowToWide[lastMeasured]; ok {
					totalWidth++
				}
				lastMeasured = -1
			}
		} else {
			if width := GetCharacterCellSize(character, version); width != 0 {
				lastMeasured = character
				totalWidth += width
			}
		}
		index++
	}
	return totalWidth
}

// SplitGraphemes divides text into spans that define a single grapheme and
// additionally returns the cell length of the whole string.
//
// The returned spans cover every rune index in the string, with no gaps.
// A span is a CellSpan whose Start and End are rune indices and whose Width is
// the cell length of the grapheme (which may be zero).
func SplitGraphemes(text string, unicodeVersion ...string) ([]CellSpan, int) {
	version := unicodeVersionOrDefault(unicodeVersion)
	cellTable := LoadCellTable(version)
	runes := []rune(text)
	codepointCount := len(runes)
	index := 0
	lastMeasured := rune(-1)

	totalWidth := 0
	spans := make([]CellSpan, 0, codepointCount)
	for index < codepointCount {
		character := runes[index]
		if character == '\u200d' || character == '\ufe0f' {
			if len(spans) == 0 {
				// ZWJ or variation selector at the beginning of the string.
				spans = append(spans, CellSpan{Start: index, End: index + 1, Width: 0})
				index++
				continue
			}
			if character == '\u200d' {
				// Zero width joiner. The condition handles a ZWJ at the end of
				// the string with nothing to join.
				if index < codepointCount-1 {
					index += 2
				} else {
					index++
				}
				spans[len(spans)-1].End = index
			} else {
				// Variation selector 16.
				index++
				last := &spans[len(spans)-1]
				if lastMeasured >= 0 {
					if _, ok := cellTable.NarrowToWide[lastMeasured]; ok {
						lastMeasured = -1
						last.Width++
						totalWidth++
					}
					last.End = index
				} else {
					// No previous character to change the size of.
					last.End = index
				}
			}
			continue
		}

		if characterWidth := GetCharacterCellSize(character, version); characterWidth != 0 {
			lastMeasured = character
			spans = append(spans, CellSpan{Start: index, End: index + 1, Width: characterWidth})
			index++
			totalWidth += characterWidth
		} else {
			// Character has zero width.
			if len(spans) > 0 {
				// Zero width characters are associated with the previous character.
				index++
				spans[len(spans)-1].End = index
			} else {
				// A zero width character with no prior spans.
				spans = append(spans, CellSpan{Start: index, End: index + 1, Width: 0})
				index++
			}
		}
	}
	return spans, totalWidth
}

// pySliceStop normalises the stop/start index of Python's text[:k] / text[k:]
// slicing, including its negative index semantics.
func pySliceStop(length, position int) int {
	if position < 0 {
		position += length
		if position < 0 {
			return 0
		}
		return position
	}
	if position > length {
		return length
	}
	return position
}

func splitTextByCell(text string, cellPosition int, version string) (string, string) {
	if cellPosition <= 0 {
		return "", text
	}

	spans, cellLength := SplitGraphemes(text, version)
	if cellLength == 0 {
		// Upstream divides by zero here; degrade gracefully instead of panicking.
		return text, ""
	}

	runes := []rune(text)

	// Guess initial offset.
	offset := int(float64(cellPosition) / float64(cellLength) * float64(len(spans)))
	if offset > len(spans) {
		offset = len(spans)
	}
	leftSize := 0
	for index := 0; index < offset; index++ {
		leftSize += spans[index].Width
	}

	for {
		if leftSize == cellPosition {
			if offset >= len(spans) {
				return text, ""
			}
			splitIndex := spans[offset].Start
			return string(runes[:splitIndex]), string(runes[splitIndex:])
		}
		if leftSize < cellPosition {
			if offset >= len(spans) {
				// Position is beyond the cell length of the text.
				// Upstream raises IndexError here; return the whole text instead.
				return text, ""
			}
			span := spans[offset]
			if leftSize+span.Width > cellPosition {
				return string(runes[:span.Start]) + " ", " " + string(runes[span.End:])
			}
			offset++
			leftSize += span.Width
		} else {
			if offset <= 0 {
				return "", text
			}
			span := spans[offset-1]
			if leftSize-span.Width < cellPosition {
				return string(runes[:span.Start]) + " ", " " + string(runes[span.End:])
			}
			offset--
			leftSize -= span.Width
		}
	}
}

// SplitText splits text by cell position.
//
// If the cell position falls within a double width character, it is converted
// to two spaces. The returned strings are the left and right halves.
func SplitText(text string, cellPosition int, unicodeVersion ...string) (string, string) {
	if isSingleCellWidths(text) {
		runes := []rune(text)
		split := pySliceStop(len(runes), cellPosition)
		return string(runes[:split]), string(runes[split:])
	}
	return splitTextByCell(text, cellPosition, unicodeVersionOrDefault(unicodeVersion))
}

// SetCellSize adjusts a string by cropping or padding with spaces such that it
// fits within the given number of cells.
func SetCellSize(text string, total int, unicodeVersion ...string) string {
	if isSingleCellWidths(text) {
		size := utf8.RuneCountInString(text)
		if size < total {
			return text + strings.Repeat(" ", total-size)
		}
		runes := []rune(text)
		return string(runes[:pySliceStop(len(runes), total)])
	}
	if total <= 0 {
		return ""
	}
	// Upstream calls cell_len(text) without forwarding the unicode version.
	cellSize := CellLen(text)
	if cellSize == total {
		return text
	}
	if cellSize < total {
		return text + strings.Repeat(" ", total-cellSize)
	}
	left, _ := splitTextByCell(text, total, unicodeVersionOrDefault(unicodeVersion))
	return left
}

// ChopCells splits text into lines such that each line fits within the
// available (cell) width.
//
// The returned list contains strings whose cell width is less than or equal to
// width (a double-width character that would overflow moves to the next line).
func ChopCells(text string, width int, unicodeVersion ...string) []string {
	if isSingleCellWidths(text) {
		if width <= 0 {
			// Python raises ValueError for width == 0 and returns [] for
			// negative widths; avoid an infinite loop in either case.
			return []string{}
		}
		runes := []rune(text)
		lines := make([]string, 0, (len(runes)+width-1)/width)
		for index := 0; index < len(runes); index += width {
			end := index + width
			if end > len(runes) {
				end = len(runes)
			}
			lines = append(lines, string(runes[index:end]))
		}
		return lines
	}

	version := unicodeVersionOrDefault(unicodeVersion)
	spans, _ := SplitGraphemes(text, version)
	runes := []rune(text)
	lineSize := 0 // Size of line in cells
	lines := make([]string, 0, len(runes))
	lineOffset := 0 // Offset (in codepoints) of start of line
	for _, span := range spans {
		if lineSize+span.Width > width {
			lines = append(lines, string(runes[lineOffset:span.Start]))
			lineOffset = span.Start
			lineSize = 0
		}
		lineSize += span.Width
	}
	if lineSize != 0 {
		lines = append(lines, string(runes[lineOffset:]))
	}
	return lines
}
