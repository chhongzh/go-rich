package cells

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/internal/unicodedata"
)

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
func IsSingleCellWidths(text string) bool {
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
	numbers := make([]int, 0, 3)
	for index, part := range parts {
		number, ok := parsePythonInt(part)
		if !ok {
			return [3]int{}, fmt.Errorf("unicode version string '%s' is badly formatted", version)
		}
		if index < 3 {
			numbers = append(numbers, number)
		}
	}
	for len(numbers) < 3 {
		numbers = append(numbers, 0)
	}
	return [3]int{numbers[0], numbers[1], numbers[2]}, nil
}

// parsePythonInt parses a base-10 integer the way Python's int(str) does:
// surrounding whitespace is ignored and single underscores may separate digits.
func parsePythonInt(text string) (int, bool) {
	text = strings.TrimFunc(text, py.IsSpace)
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

var resolvedVersionCache sync.Map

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
		if resolved, isString := cached.(string); isString {
			return resolved
		}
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
		return unicodedata.UnicodeVersionsLatest
	}
	if unicodeVersion == "latest" {
		return unicodedata.UnicodeVersionsLatest
	}
	versionNumbers, err := ParseUnicodeVersion(unicodeVersion)
	if err != nil {
		versionNumbers, _ = ParseUnicodeVersion(unicodedata.UnicodeVersionsLatest)
	}
	version := fmt.Sprintf("%d.%d.%d", versionNumbers[0], versionNumbers[1], versionNumbers[2])
	if _, ok := unicodedata.UnicodeVersionSet[version]; ok {
		return version
	}
	// Pick the nearest lower version, mirroring bisect.bisect_left on VERSION_ORDER.
	position := sort.Search(len(unicodedata.UnicodeVersionOrder), func(index int) bool {
		order := unicodedata.UnicodeVersionOrder[index]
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
	return unicodedata.UnicodeVersionOrderStrings[position]
}

// LoadCellTable loads the CellTable for the given unicode version.
// unicodeVersion may be "auto" (the default when omitted), "latest", or a
// version string such as "15.0.0".
func LoadCellTable(unicodeVersion ...string) *unicodedata.CellTable {
	version := ResolveUnicodeVersion(unicodeVersionOrDefault(unicodeVersion))
	return unicodedata.UnicodeCellTables[version]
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
		switch {
		case cp < entry.Start:
			upperBound = index - 1
		case cp > entry.End:
			lowerBound = index + 1
		default:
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
	if IsSingleCellWidths(text) {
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
func SplitGraphemes(text string, unicodeVersion ...string) ([]unicodedata.CellSpan, int) {
	version := unicodeVersionOrDefault(unicodeVersion)
	cellTable := LoadCellTable(version)
	runes := []rune(text)
	scanner := graphemeScanner{
		cellTable:      cellTable,
		spans:          make([]unicodedata.CellSpan, 0, len(runes)),
		codepointCount: len(runes),
		lastMeasured:   -1,
	}
	for scanner.index < scanner.codepointCount {
		character := runes[scanner.index]
		if character == '\u200d' || character == '\ufe0f' {
			scanner.handleJoinerOrSelector(character)
			continue
		}
		if characterWidth := GetCharacterCellSize(character, version); characterWidth != 0 {
			scanner.lastMeasured = character
			scanner.spans = append(scanner.spans,
				unicodedata.CellSpan{Start: scanner.index, End: scanner.index + 1, Width: characterWidth})
			scanner.index++
			scanner.totalWidth += characterWidth
		} else {
			// Character has zero width.
			scanner.handleZeroWidthCharacter()
		}
	}
	return scanner.spans, scanner.totalWidth
}

// graphemeScanner holds the state used while splitting text into graphemes.
type graphemeScanner struct {
	cellTable      *unicodedata.CellTable
	spans          []unicodedata.CellSpan
	codepointCount int
	index          int
	lastMeasured   rune
	totalWidth     int
}

// handleJoinerOrSelector handles a zero width joiner or variation selector 16
// at the current rune index.
func (g *graphemeScanner) handleJoinerOrSelector(character rune) {
	if len(g.spans) == 0 {
		// ZWJ or variation selector at the beginning of the string.
		g.spans = append(g.spans, unicodedata.CellSpan{Start: g.index, End: g.index + 1, Width: 0})
		g.index++
		return
	}
	if character == '\u200d' {
		g.handleZeroWidthJoiner()
		return
	}
	g.handleVariationSelector()
}

// handleZeroWidthJoiner handles a zero width joiner at the current rune index.
func (g *graphemeScanner) handleZeroWidthJoiner() {
	if g.index < g.codepointCount-1 {
		g.index += 2
	} else {
		// ZWJ at the end of the string with nothing to join.
		g.index++
	}
	g.spans[len(g.spans)-1].End = g.index
}

// handleVariationSelector handles variation selector 16 at the current rune
// index.
func (g *graphemeScanner) handleVariationSelector() {
	g.index++
	last := &g.spans[len(g.spans)-1]
	if _, ok := g.cellTable.NarrowToWide[g.lastMeasured]; g.lastMeasured >= 0 && ok {
		g.lastMeasured = -1
		last.Width++
		g.totalWidth++
	}
	last.End = g.index
}

// handleZeroWidthCharacter associates a zero width character with the previous
// span, or starts a new zero width span when there is no previous character.
func (g *graphemeScanner) handleZeroWidthCharacter() {
	if len(g.spans) > 0 {
		// Zero width characters are associated with the previous character.
		g.index++
		g.spans[len(g.spans)-1].End = g.index
		return
	}
	// A zero width character with no prior spans.
	g.spans = append(g.spans, unicodedata.CellSpan{Start: g.index, End: g.index + 1, Width: 0})
	g.index++
}

// pySliceStop normalises the stop/start index of Python's text[:k] / text[k:]
// slicing, including its negative index semantics.
func PySliceStop(length, position int) int {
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
	if IsSingleCellWidths(text) {
		runes := []rune(text)
		split := PySliceStop(len(runes), cellPosition)
		return string(runes[:split]), string(runes[split:])
	}
	return splitTextByCell(text, cellPosition, unicodeVersionOrDefault(unicodeVersion))
}

// SetCellSize adjusts a string by cropping or padding with spaces such that it
// fits within the given number of cells.
func SetCellSize(text string, total int, unicodeVersion ...string) string {
	if IsSingleCellWidths(text) {
		size := utf8.RuneCountInString(text)
		if size < total {
			return text + strings.Repeat(" ", total-size)
		}
		runes := []rune(text)
		return string(runes[:PySliceStop(len(runes), total)])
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
	if IsSingleCellWidths(text) {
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
