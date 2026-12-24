package rich

// Port of rich/highlighter.py.
//
// A Highlighter applies styles to a Text instance by adding spans. Rich
// ships with a highlighter for repr-like output, a JSON highlighter, an
// ISO 8601 date/time highlighter, and a no-op highlighter.
//
// Python rich expresses highlighters as callables (Text -> Text) subclassing
// Highlighter. In Go highlighters implement the Highlighter interface whose
// Highlight method modifies a *Text in place, and the package level [Highlight]
// function provides the equivalent of calling a highlighter (accepting a
// string, *Text or Text and returning a new *Text).

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Highlighter is the interface implemented by objects that add highlighting
// spans to a Text. It mirrors the abstract rich.highlighter.Highlighter class
// (its Highlight method is the Go counterpart of “highlight“).
type Highlighter interface {
	// Highlight applies highlighting in place to text.
	Highlight(text *Text)
}

// HighlighterFunc adapts a function to the Highlighter interface.
type HighlighterFunc func(text *Text)

// Highlight calls the function, implementing Highlighter.
func (f HighlighterFunc) Highlight(text *Text) {
	if f != nil {
		f(text)
	}
}

// Highlight applies a highlighter to a string or Text instance and returns a
// new highlighted Text. It mirrors Highlighter.__call__.
//
// A string is converted to a new Text, and a Text (or *Text) is copied, so
// the original is never modified. Any other type returns an error (the Go
// equivalent of the TypeError raised by Python).
func Highlight(highlighter Highlighter, text any) (*Text, error) {
	var highlightText *Text
	switch value := text.(type) {
	case string:
		highlightText = NewText(value)
	case *Text:
		if value == nil {
			return nil, fmt.Errorf("str or Text instance required, not None")
		}
		highlightText = value.Copy()
	case Text:
		highlightText = value.Copy()
	default:
		return nil, fmt.Errorf("str or Text instance required, not %s", highlighterValueRepr(text))
	}
	highlighter.Highlight(highlightText)
	return highlightText, nil
}

// highlighterValueRepr formats an invalid input value for the error message
// raised by [Highlight], approximating Python's repr.
func highlighterValueRepr(value any) string {
	switch value.(type) {
	case nil, bool, int, float64, complex128, string, Bytes, ellipsisType, Tuple:
		return markupValueRepr(value)
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		parts := make([]string, rv.Len())
		for index := range parts {
			parts[index] = highlighterValueRepr(rv.Index(index).Interface())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return fmt.Sprintf("%v", value)
}

// ApplyHighlighter is an alias for [Highlight].
func ApplyHighlighter(highlighter Highlighter, text any) (*Text, error) {
	return Highlight(highlighter, text)
}

// NullHighlighter is a highlighter that doesn't highlight. It may be used to
// disable highlighting entirely. It mirrors rich.highlighter.NullHighlighter.
type NullHighlighter struct{}

// NewNullHighlighter returns a NullHighlighter.
func NewNullHighlighter() *NullHighlighter { return &NullHighlighter{} }

// Highlight implements Highlighter. Nothing to do.
func (NullHighlighter) Highlight(text *Text) {}

// RegexHighlighter applies highlighting from a list of regular expressions.
// It mirrors rich.highlighter.RegexHighlighter.
//
// Each pattern is applied in turn with [Text.HighlightRegex]; named capture
// groups become styles prefixed with BaseStyle. Patterns are Go regular
// expressions (RE2 syntax); lookaround assertions are not supported by Go's
// regexp package (the built-in highlighters implement the lookbehinds used by
// Python rich explicitly).
type RegexHighlighter struct {
	// BaseStyle is prepended to the style for every named group (Python's
	// base_style class attribute).
	BaseStyle string
	// Highlights is the ordered list of regular expressions to apply (Python's
	// highlights class attribute).
	Highlights []string
}

// NewRegexHighlighter creates a RegexHighlighter with the given patterns.
// The optional baseStyle defaults to "".
func NewRegexHighlighter(highlights []string, baseStyle ...string) *RegexHighlighter {
	h := &RegexHighlighter{Highlights: append([]string(nil), highlights...)}
	if len(baseStyle) > 0 {
		h.BaseStyle = baseStyle[0]
	}
	return h
}

// Highlight applies every regular expression in Highlights in order, using
// BaseStyle as the style prefix. It mirrors RegexHighlighter.highlight.
func (h RegexHighlighter) Highlight(text *Text) {
	for _, pattern := range h.Highlights {
		text.HighlightRegex(pattern, nil, h.BaseStyle)
	}
}

// ---------------------------------------------------------------------------
// Lookbehind-aware regex matching
//
// Go's regexp package implements RE2, which has no lookaround assertions.
// Several Python rich highlighter patterns use negative lookbehinds such as
// (?<!\w), (?<![\\\w]) and (?<!\\) before a closing quote (the latter inside
// a lazy repetition). Those patterns are adapted here:
//
//   - A leading negative lookbehind on the start position becomes an explicit
//     check on the character before the match (highlightBranch.check).
//   - (?<!\\) before a closing quote is rewritten as an equivalent RE2
//     expression: the content is either empty or ends with a non-backslash
//     character, e.g. b?'(?:[^\n]*?[^\n\\])?'.
//
// Matches are located by first scanning with the combined (assertion-free)
// pattern to find the earliest candidate start position, then trying each
// branch at that position in Python alternation order with its assertion
// applied. Named group spans are added in group definition order, and the
// scan advances exactly as Python's re.finditer does.
// ---------------------------------------------------------------------------

// lookbehindCheck reports whether a match at a position is allowed given the
// character immediately before it.
type lookbehindCheck func(prev rune, hasPrev bool) bool

func notWordBefore(prev rune, hasPrev bool) bool {
	return !hasPrev || !pyWordRune(prev)
}

func notBackslashOrWordBefore(prev rune, hasPrev bool) bool {
	return !hasPrev || (prev != '\\' && !pyWordRune(prev))
}

// endCheck reports whether a match ending before next (or at the end of the
// text when hasNext is false) satisfies a trailing zero-width assertion.
type endCheck func(next rune, hasNext bool) bool

func notWordAfter(next rune, hasNext bool) bool {
	return !hasNext || !pyWordRune(next)
}

// matchPythonNumber matches the Python number pattern
//
//	\-?[0-9]+\.?[0-9]*(e[-+]?\d+?)?\b
//
// at byte offset position and returns the byte offset just after the match.
// It reproduces Python's greedy matching and backtracking together with a
// Unicode-aware \b word boundary, which RE2 cannot express.
func matchPythonNumber(plain string, position int) (int, bool) {
	i := position
	if i < len(plain) && plain[i] == '-' {
		i++
	}
	digitStart := i
	for i < len(plain) && isASCIIDigit(plain[i]) {
		i++
	}
	if i == digitStart {
		return 0, false
	}
	maxBase := i
	if i < len(plain) && plain[i] == '.' {
		j := i + 1
		for j < len(plain) && isASCIIDigit(plain[j]) {
			j++
		}
		maxBase = j
	}
	// Optional exponent: the lazy digits only ever satisfy \b at the end of
	// the digit run, because an intermediate digit is next to a word char.
	if maxBase < len(plain) && plain[maxBase] == 'e' {
		k := maxBase + 1
		if k < len(plain) && (plain[k] == '+' || plain[k] == '-') {
			k++
		}
		first := k
		for k < len(plain) && isASCIIDigit(plain[k]) {
			k++
		}
		if k > first && pyWordBoundaryAt(plain, k) {
			return k, true
		}
	}
	// Backtrack over the base digits / fractional part (longest first).
	for end := maxBase; end > digitStart; end-- {
		if pyWordBoundaryAt(plain, end) {
			return end, true
		}
	}
	return 0, false
}

// pyWordRune reports whether r is a Python re \w character (letters, numbers
// and underscore).
func pyWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// pyWordBoundaryAt reports whether position index is a Python re \b word
// boundary: the characters on either side differ in word-ness (the start and
// end of the string count as non-word).
func pyWordBoundaryAt(s string, index int) bool {
	prevWord := false
	if index > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:index])
		prevWord = pyWordRune(r)
	}
	nextWord := false
	if index < len(s) {
		r, _ := utf8.DecodeRuneInString(s[index:])
		nextWord = pyWordRune(r)
	}
	return prevWord != nextWord
}

type highlightBranch struct {
	pattern   string
	re        *regexp.Regexp
	check     lookbehindCheck
	checkEnd  endCheck
	custom    func(plain string, position int) (int, bool)
	groupName string
}

// lookaroundPattern is a regular expression made of ordered alternatives that
// may each carry a lookbehind assertion on their start position.
type lookaroundPattern struct {
	combined *regexp.Regexp
	branches []highlightBranch
}

type branchSpec struct {
	pattern   string
	check     lookbehindCheck
	checkEnd  endCheck
	custom    func(plain string, position int) (int, bool)
	groupName string
}

func newLookaroundPattern(specs []branchSpec) *lookaroundPattern {
	parts := make([]string, len(specs))
	branches := make([]highlightBranch, len(specs))
	for index, spec := range specs {
		parts[index] = spec.pattern
		branch := highlightBranch{
			pattern:   spec.pattern,
			check:     spec.check,
			checkEnd:  spec.checkEnd,
			custom:    spec.custom,
			groupName: spec.groupName,
		}
		if spec.custom == nil {
			branch.re = regexp.MustCompile(`\A(?:` + spec.pattern + `)`)
		}
		branches[index] = branch
	}
	return &lookaroundPattern{
		combined: regexp.MustCompile(strings.Join(parts, "|")),
		branches: branches,
	}
}

// nextMatch finds the first match starting at or after the byte offset
// cursor. It returns the byte offset of the match, the matching branch index
// and the anchored sub-match indexes (relative to the match start), or -1
// when there is no match.
func (p *lookaroundPattern) nextMatch(plain string, cursor int) (int, int, []int) {
	for cursor <= len(plain) {
		loc := p.combined.FindStringSubmatchIndex(plain[cursor:])
		if loc == nil {
			return -1, -1, nil
		}
		if loc[0] == loc[1] {
			// Empty overall match: skip one character to make progress.
			if cursor+loc[0] >= len(plain) {
				return -1, -1, nil
			}
			_, size := utf8.DecodeRuneInString(plain[cursor+loc[0]:])
			cursor += loc[0] + size
			continue
		}
		position := cursor + loc[0]
		var prev rune
		hasPrev := position > 0
		if hasPrev {
			prev, _ = utf8.DecodeLastRuneInString(plain[:position])
		}
		for index := range p.branches {
			branch := &p.branches[index]
			if branch.check != nil && !branch.check(prev, hasPrev) {
				continue
			}
			if branch.custom != nil {
				if end, ok := branch.custom(plain, position); ok && end > position {
					return position, index, []int{0, end - position}
				}
				continue
			}
			match := branch.re.FindStringSubmatchIndex(plain[position:])
			if match == nil {
				continue
			}
			if branch.checkEnd != nil {
				endPos := position + match[1]
				if endPos >= len(plain) {
					if !branch.checkEnd(0, false) {
						continue
					}
				} else {
					next, _ := utf8.DecodeRuneInString(plain[endPos:])
					if !branch.checkEnd(next, true) {
						continue
					}
				}
			}
			return position, index, match
		}
		if position >= len(plain) {
			return -1, -1, nil
		}
		_, size := utf8.DecodeRuneInString(plain[position:])
		cursor = position + size
	}
	return -1, -1, nil
}

// highlight applies the pattern to text, appending a span for every non-empty
// named group, prefixed with prefix. Spans are appended in match order and
// group definition order, like Text.HighlightRegex. It returns the number of
// matches.
func (p *lookaroundPattern) highlight(text *Text, prefix string) int {
	plain := text.Plain()
	byteToRune := textByteRuneOffsets(plain)
	cursor := 0
	count := 0
	for cursor <= len(plain) {
		position, branchIndex, match := p.nextMatch(plain, cursor)
		if position < 0 {
			break
		}
		branch := &p.branches[branchIndex]
		if branch.custom != nil {
			if branch.groupName != "" && match[1] > 0 {
				text.spans = append(text.spans, Span{
					Start: byteToRune[position],
					End:   byteToRune[position+match[1]],
					Style: prefix + branch.groupName,
				})
			}
		} else {
			names := branch.re.SubexpNames()
			for groupIndex := 1; groupIndex < len(names); groupIndex++ {
				name := names[groupIndex]
				if name == "" {
					continue
				}
				groupStart, groupEnd := match[2*groupIndex], match[2*groupIndex+1]
				if groupStart >= 0 && groupEnd > groupStart {
					text.spans = append(text.spans, Span{
						Start: byteToRune[position+groupStart],
						End:   byteToRune[position+groupEnd],
						Style: prefix + name,
					})
				}
			}
		}
		count++
		matchEnd := position + match[1]
		if matchEnd > position {
			cursor = matchEnd
		} else {
			if position >= len(plain) {
				break
			}
			_, size := utf8.DecodeRuneInString(plain[position:])
			cursor = position + size
		}
	}
	return count
}

// findAllRanges returns the character (rune) offsets of every match of the
// pattern in plain. It mirrors re.finditer over the pattern.
func (p *lookaroundPattern) findAllRanges(plain string) [][2]int {
	byteToRune := textByteRuneOffsets(plain)
	ranges := make([][2]int, 0)
	cursor := 0
	for cursor <= len(plain) {
		position, _, match := p.nextMatch(plain, cursor)
		if position < 0 {
			break
		}
		ranges = append(ranges, [2]int{byteToRune[position], byteToRune[position+match[1]]})
		matchEnd := position + match[1]
		if matchEnd > position {
			cursor = matchEnd
		} else {
			if position >= len(plain) {
				break
			}
			_, size := utf8.DecodeRuneInString(plain[position:])
			cursor = position + size
		}
	}
	return ranges
}

// ---------------------------------------------------------------------------
// ReprHighlighter
// ---------------------------------------------------------------------------

// Regular expressions used by ReprHighlighter. They are adapted from
// rich.highlighter.ReprHighlighter.highlights for Go's RE2 engine: \w is
// spelled out as Unicode letters, numbers and underscore, and the negative
// lookbehind assertions that RE2 cannot express are applied by the matcher
// (see lookaroundPattern).
const (
	reprTagPattern    = `(?P<tag_start><)(?P<tag_name>[-\p{L}\p{N}_.:|]*)(?P<tag_contents>[\w\W]*)(?P<tag_end>>)`
	reprAttribPattern = `(?P<attrib_name>[\p{L}\p{N}_]{1,50})=(?P<attrib_value>"?[\p{L}\p{N}_]+"?)?`
	reprBracePattern  = `(?P<brace>[][{}()])`

	reprIPv4Pattern     = `(?P<ipv4>[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})`
	reprIPv6Pattern     = `(?P<ipv6>([A-Fa-f0-9]{1,4}::?){1,7}[A-Fa-f0-9]{1,4})`
	reprEUI64Pattern    = `(?P<eui64>(?:[0-9A-Fa-f]{1,2}-){7}[0-9A-Fa-f]{1,2}|(?:[0-9A-Fa-f]{1,2}:){7}[0-9A-Fa-f]{1,2}|(?:[0-9A-Fa-f]{4}\.){3}[0-9A-Fa-f]{4})`
	reprEUI48Pattern    = `(?P<eui48>(?:[0-9A-Fa-f]{1,2}-){5}[0-9A-Fa-f]{1,2}|(?:[0-9A-Fa-f]{1,2}:){5}[0-9A-Fa-f]{1,2}|(?:[0-9A-Fa-f]{4}\.){2}[0-9A-Fa-f]{4})`
	reprUUIDPattern     = `(?P<uuid>[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12})`
	reprCallPattern     = `(?P<call>[\p{L}\p{N}_.]*?)\(`
	reprBoolPattern     = `\b(?P<bool_true>True)\b|\b(?P<bool_false>False)\b|\b(?P<none>None)\b`
	reprEllipsisPattern = `(?P<ellipsis>\.\.\.)`
	// Python: (?P<number_complex>(?<!\w)(?:\-?[0-9]+\.?[0-9]*(?:e[-+]?\d+?)?)(?:[-+](?:[0-9]+\.?[0-9]*(?:e[-+]?\d+)?))?j)
	reprNumberComplexPattern = `(?P<number_complex>(?:\-?[0-9]+\.?[0-9]*(?:e[-+]?\d+?)?)(?:[-+](?:[0-9]+\.?[0-9]*(?:e[-+]?\d+)?))?j)`
	// Python: (?P<number>(?<!\w)\-?[0-9]+\.?[0-9]*(e[-+]?\d+?)?\b|0x[0-9a-fA-F]*)
	reprNumberPattern    = `(?P<number>\-?[0-9]+\.?[0-9]*(e[-+]?\d+?)?\b)`
	reprNumberCandidate  = `(?P<number>\-?[0-9]+\.?[0-9]*(e[-+]?\d+?)?)`
	reprHexNumberPattern = `(?P<number>0x[0-9a-fA-F]*)`
	// Python: (?P<path>\B(/[-\w._+]+)*\/)(?P<filename>[-\w._+]*)?
	reprPathPattern = `(?P<path>(/[-\p{L}\p{N}._+]+)*\/)(?P<filename>[-\p{L}\p{N}._+]*)?`
	// Python: (?P<str>b?'''.*?(?<!\\)'''|b?'.*?(?<!\\)'|b?""".*?(?<!\\)"""|b?".*?(?<!\\)")
	reprStringPattern = `(?P<str>b?'''(?:[^\n]*?[^\n\\])??'''|b?'(?:[^\n]*?[^\n\\])??'|b?"""(?:[^\n]*?[^\n\\])??"""|b?"(?:[^\n]*?[^\n\\])??")`
	// The URL character class contains a backtick, so this pattern uses a
	// quoted Go string rather than a raw string.
	reprURLPattern = "(?P<url>(file|https|http|ws|wss)://[-0-9a-zA-Z$_+!`(),.?/;:&=%#~@]*)"
)

// reprBaseStyle is the default style prefix used by ReprHighlighter.
const reprBaseStyle = "repr."

// ReprCombinedPattern is the RE2 adaptation of the combined regular
// expression in ReprHighlighter.highlights. The negative lookbehind assertions
// of the Python pattern are not expressible in RE2; ReprHighlighter.Highlight
// applies them explicitly (see lookaroundPattern).
var ReprCombinedPattern = strings.Join([]string{
	reprIPv4Pattern,
	reprIPv6Pattern,
	reprEUI64Pattern,
	reprEUI48Pattern,
	reprUUIDPattern,
	reprCallPattern,
	reprBoolPattern,
	reprEllipsisPattern,
	reprNumberComplexPattern,
	reprNumberPattern,
	reprHexNumberPattern,
	reprPathPattern,
	reprStringPattern,
	reprURLPattern,
}, "|")

// ReprHighlights holds the regular expressions used by ReprHighlighter, in the
// order they are applied. They are the Go/RE2 adaptations of the patterns in
// rich.highlighter.ReprHighlighter.highlights. Note that ReprCombinedPattern
// omits the lookbehind assertions of the Python original; use
// ReprHighlighter.Highlight for exact matching behaviour.
var ReprHighlights = []string{
	reprTagPattern,
	reprAttribPattern,
	reprBracePattern,
	ReprCombinedPattern,
}

var reprTagRE = regexp.MustCompile(reprTagPattern)
var reprAttribRE = regexp.MustCompile(reprAttribPattern)
var reprBraceRE = regexp.MustCompile(reprBracePattern)

var reprCombinedMatcher = newLookaroundPattern([]branchSpec{
	{pattern: reprIPv4Pattern},
	{pattern: reprIPv6Pattern},
	{pattern: reprEUI64Pattern},
	{pattern: reprEUI48Pattern},
	{pattern: reprUUIDPattern},
	{pattern: reprCallPattern},
	// Python's \b(?P<bool_true>True)\b|... is split into branches whose word
	// boundaries are checked with Python's Unicode-aware \b semantics.
	{pattern: `(?P<bool_true>True)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: `(?P<bool_false>False)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: `(?P<none>None)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: reprEllipsisPattern},
	{pattern: reprNumberComplexPattern, check: notWordBefore},
	{pattern: reprNumberCandidate, check: notWordBefore, custom: matchPythonNumber, groupName: "number"},
	{pattern: reprHexNumberPattern},
	{pattern: reprPathPattern, check: notWordBefore},
	{pattern: reprStringPattern, check: notBackslashOrWordBefore},
	{pattern: reprURLPattern},
})

// ReprHighlighter highlights the text typically produced from __repr__
// methods. It mirrors rich.highlighter.ReprHighlighter.
//
// The zero value is ready to use with the default "repr." style prefix and
// patterns. Setting BaseStyle (non-empty) or Highlights (non-nil) overrides
// the defaults; custom Highlights must be RE2-compatible patterns.
type ReprHighlighter struct {
	// BaseStyle overrides the default "repr." prefix when non-empty.
	BaseStyle string
	// Highlights overrides the default patterns when non-nil. Custom patterns
	// are applied with Text.HighlightRegex and must be RE2-compatible.
	Highlights []string
}

// NewReprHighlighter returns a ReprHighlighter using the default patterns.
func NewReprHighlighter() *ReprHighlighter { return &ReprHighlighter{} }

// Highlight applies the repr highlighting patterns to text. It mirrors
// ReprHighlighter.highlight.
func (h ReprHighlighter) Highlight(text *Text) {
	baseStyle := h.BaseStyle
	if baseStyle == "" {
		baseStyle = reprBaseStyle
	}
	if h.Highlights != nil {
		for _, pattern := range h.Highlights {
			text.HighlightRegex(pattern, nil, baseStyle)
		}
		return
	}
	for _, compiled := range []*regexp.Regexp{reprTagRE, reprAttribRE, reprBraceRE} {
		text.HighlightRegex(compiled, nil, baseStyle)
	}
	reprCombinedMatcher.highlight(text, baseStyle)
}

// ---------------------------------------------------------------------------
// JSONHighlighter
// ---------------------------------------------------------------------------

// JSONStrPattern is the RE2 adaptation of JSONHighlighter.JSON_STR: a JSON
// string literal (with optional b prefix). The negative lookbehinds of the
// Python original are applied by JSONHighlighter.Highlight (see
// lookaroundPattern).
const JSONStrPattern = `(?P<str>b?"(?:[^\n]*?[^\n\\])??")`

const (
	jsonBracePattern     = `(?P<brace>[\{\[\(\)\]\}])`
	jsonBoolPattern      = `\b(?P<bool_true>true)\b|\b(?P<bool_false>false)\b|\b(?P<null>null)\b`
	jsonNumberPattern    = `(?P<number>\-?[0-9]+\.?[0-9]*(e[\-\+]?\d+?)?\b)`
	jsonNumberCandidate  = `(?P<number>\-?[0-9]+\.?[0-9]*(e[\-\+]?\d+?)?)`
	jsonHexNumberPattern = `(?P<number>0x[0-9a-fA-F]*)`
)

// JSONCombinedPattern is the RE2 adaptation of the combined regular
// expression in JSONHighlighter.highlights (with the lookbehind assertions
// applied by JSONHighlighter.Highlight).
var JSONCombinedPattern = strings.Join([]string{
	jsonBracePattern,
	jsonBoolPattern,
	jsonNumberPattern,
	jsonHexNumberPattern,
	JSONStrPattern,
}, "|")

// JSONHighlights holds the regular expression used by JSONHighlighter. It is
// the Go/RE2 adaptation of rich.highlighter.JSONHighlighter.highlights; see
// JSONCombinedPattern for caveats about lookbehind assertions.
var JSONHighlights = []string{JSONCombinedPattern}

// JSONWhitespace is the set of characters treated as whitespace when looking
// for a JSON key after a string. It mirrors
// JSONHighlighter.JSON_WHITESPACE.
var JSONWhitespace = map[rune]bool{
	' ':  true,
	'\n': true,
	'\r': true,
	'\t': true,
}

var jsonCombinedMatcher = newLookaroundPattern([]branchSpec{
	{pattern: jsonBracePattern},
	{pattern: `(?P<bool_true>true)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: `(?P<bool_false>false)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: `(?P<null>null)`, check: notWordBefore, checkEnd: notWordAfter},
	{pattern: jsonNumberCandidate, check: notWordBefore, custom: matchPythonNumber, groupName: "number"},
	{pattern: jsonHexNumberPattern},
	{pattern: JSONStrPattern, check: notBackslashOrWordBefore},
})

var jsonStrMatcher = newLookaroundPattern([]branchSpec{
	{pattern: JSONStrPattern, check: notBackslashOrWordBefore},
})

const jsonBaseStyle = "json."

// JSONHighlighter highlights JSON. It mirrors rich.highlighter.JSONHighlighter.
//
// The zero value is ready to use with the default "json." style prefix.
type JSONHighlighter struct {
	// BaseStyle overrides the default "json." prefix when non-empty.
	BaseStyle string
	// Highlights overrides the default patterns when non-nil. Custom patterns
	// are applied with Text.HighlightRegex and must be RE2-compatible.
	Highlights []string
}

// NewJSONHighlighter returns a JSONHighlighter using the default patterns.
func NewJSONHighlighter() *JSONHighlighter { return &JSONHighlighter{} }

// Highlight applies JSON highlighting to text, including highlighting JSON
// keys. It mirrors JSONHighlighter.highlight.
func (h JSONHighlighter) Highlight(text *Text) {
	baseStyle := h.BaseStyle
	if baseStyle == "" {
		baseStyle = jsonBaseStyle
	}
	if h.Highlights != nil {
		for _, pattern := range h.Highlights {
			text.HighlightRegex(pattern, nil, baseStyle)
		}
	} else {
		jsonCombinedMatcher.highlight(text, baseStyle)
	}
	highlightJSONKeys(text)
}

// highlightJSONKeys marks JSON strings followed (ignoring whitespace) by a
// colon as "json.key" spans. It mirrors the additional pass in
// JSONHighlighter.highlight.
func highlightJSONKeys(text *Text) {
	plain := text.Plain()
	runes := []rune(plain)
	for _, match := range jsonStrMatcher.findAllRanges(plain) {
		start, end := match[0], match[1]
		cursor := end
		for cursor < len(runes) {
			char := runes[cursor]
			cursor++
			if char == ':' {
				text.spans = append(text.spans, Span{Start: start, End: end, Style: "json.key"})
				break
			} else if JSONWhitespace[char] {
				continue
			}
			break
		}
	}
}

// ---------------------------------------------------------------------------
// ISO8601Highlighter
// ---------------------------------------------------------------------------

// ISO8601Highlights holds the regular expressions used by ISO8601Highlighter,
// in the order they are applied. They are the Go/RE2 adaptations of the
// patterns in rich.highlighter.ISO8601Highlighter.highlights:
//
//   - Python's "$" also matches just before a trailing newline; it is written
//     as (?:\n?\z) so the multi-line patterns match the same strings.
//   - The two conditional groups "(?(hyphen)-)" / "(?(hyphen):)" in the
//     calendar date-time pattern are expressed as two alternatives (one with
//     hyphens present, one without).
var ISO8601Highlights = []string{
	// Dates
	`^(?P<year>[0-9]{4})-(?P<month>1[0-2]|0[1-9])(?:\n?\z)`,
	`^(?P<date>(?P<year>[0-9]{4})(?P<month>1[0-2]|0[1-9])(?P<day>3[01]|0[1-9]|[12][0-9]))(?:\n?\z)`,
	`^(?P<date>(?P<year>[0-9]{4})-?(?P<day>36[0-6]|3[0-5][0-9]|[12][0-9]{2}|0[1-9][0-9]|00[1-9]))(?:\n?\z)`,
	// Weeks
	`^(?P<date>(?P<year>[0-9]{4})-?W(?P<week>5[0-3]|[1-4][0-9]|0[1-9]))(?:\n?\z)`,
	`^(?P<date>(?P<year>[0-9]{4})-?W(?P<week>5[0-3]|[1-4][0-9]|0[1-9])-?(?P<day>[1-7]))(?:\n?\z)`,
	// Times
	`^(?P<time>(?P<hour>2[0-3]|[01][0-9]):?(?P<minute>[0-5][0-9]))(?:\n?\z)`,
	`^(?P<time>(?P<hour>2[0-3]|[01][0-9])(?P<minute>[0-5][0-9])(?P<second>[0-5][0-9]))(?:\n?\z)`,
	`^(?P<timezone>(Z|[+-](?:2[0-3]|[01][0-9])(?::?(?:[0-5][0-9]))?))(?:\n?\z)`,
	`^(?P<time>(?P<hour>2[0-3]|[01][0-9])(?P<minute>[0-5][0-9])(?P<second>[0-5][0-9]))(?P<timezone>Z|[+-](?:2[0-3]|[01][0-9])(?::?(?:[0-5][0-9]))?)(?:\n?\z)`,
	// Date and Time (hyphens and colons present, or both absent)
	`^(?:(?P<date>(?P<year>[0-9]{4})(?P<hyphen>-)(?P<month>1[0-2]|0[1-9])-(?P<day>3[01]|0[1-9]|[12][0-9])) (?P<time>(?P<hour>2[0-3]|[01][0-9]):(?P<minute>[0-5][0-9]):(?P<second>[0-5][0-9]))|(?P<date>(?P<year>[0-9]{4})(?P<month>1[0-2]|0[1-9])(?P<day>3[01]|0[1-9]|[12][0-9])) (?P<time>(?P<hour>2[0-3]|[01][0-9])(?P<minute>[0-5][0-9])(?P<second>[0-5][0-9])))(?:\n?\z)`,
	// XML Schema dates and times
	`^(?P<date>(?P<year>-?(?:[1-9][0-9]*)?[0-9]{4})-(?P<month>1[0-2]|0[1-9])-(?P<day>3[01]|0[1-9]|[12][0-9]))(?P<timezone>Z|[+-](?:2[0-3]|[01][0-9]):[0-5][0-9])?(?:\n?\z)`,
	`^(?P<time>(?P<hour>2[0-3]|[01][0-9]):(?P<minute>[0-5][0-9]):(?P<second>[0-5][0-9])(?P<frac>\.[0-9]+)?)(?P<timezone>Z|[+-](?:2[0-3]|[01][0-9]):[0-5][0-9])?(?:\n?\z)`,
	`^(?P<date>(?P<year>-?(?:[1-9][0-9]*)?[0-9]{4})-(?P<month>1[0-2]|0[1-9])-(?P<day>3[01]|0[1-9]|[12][0-9]))T(?P<time>(?P<hour>2[0-3]|[01][0-9]):(?P<minute>[0-5][0-9]):(?P<second>[0-5][0-9])(?P<ms>\.[0-9]+)?)(?P<timezone>Z|[+-](?:2[0-3]|[01][0-9]):[0-5][0-9])?(?:\n?\z)`,
}

const iso8601BaseStyle = "iso8601."

// ISO8601Highlighter highlights ISO8601 date time strings. It mirrors
// rich.highlighter.ISO8601Highlighter.
//
// The zero value is ready to use with the default "iso8601." style prefix.
type ISO8601Highlighter struct {
	// BaseStyle overrides the default "iso8601." prefix when non-empty.
	BaseStyle string
	// Highlights overrides the default patterns when non-nil. Custom patterns
	// are applied with Text.HighlightRegex and must be RE2-compatible.
	Highlights []string
}

// NewISO8601Highlighter returns an ISO8601Highlighter using the default
// patterns.
func NewISO8601Highlighter() *ISO8601Highlighter { return &ISO8601Highlighter{} }

// Highlight applies the ISO 8601 highlighting patterns to text. It mirrors
// ISO8601Highlighter.highlight.
func (h ISO8601Highlighter) Highlight(text *Text) {
	baseStyle := h.BaseStyle
	if baseStyle == "" {
		baseStyle = iso8601BaseStyle
	}
	patterns := h.Highlights
	if patterns == nil {
		patterns = ISO8601Highlights
	}
	for _, pattern := range patterns {
		text.HighlightRegex(pattern, nil, baseStyle)
	}
}

var (
	_ Highlighter = NullHighlighter{}
	_ Highlighter = RegexHighlighter{}
	_ Highlighter = ReprHighlighter{}
	_ Highlighter = JSONHighlighter{}
	_ Highlighter = ISO8601Highlighter{}
	_ Highlighter = HighlighterFunc(nil)
)
