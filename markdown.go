package rich

// Port of rich/markdown.py together with a Go port of the markdown-it-py
// parser subset used by rich (CommonMark preset with the table and
// strikethrough extensions enabled).

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ---------------------------------------------------------------------------
// Tokens
// ---------------------------------------------------------------------------

// MarkdownToken is a token produced by the Markdown parser. It mirrors the
// markdown_it.token.Token class used by rich.markdown.
type MarkdownToken struct {
	// Type is the token type, e.g. "paragraph_open" or "text".
	Type string
	// Tag is the HTML tag name, e.g. "p".
	Tag string
	// Nesting is 1 for an opening token, -1 for a closing token and 0 for a
	// self-closing token.
	Nesting int
	// Attrs are the HTML attributes of the token.
	Attrs map[string]any
	// Map is the source [line_begin, line_end] range, or nil.
	Map []int
	// Level is the nesting level of the token.
	Level int
	// Children holds child tokens for inline and image tokens.
	Children []*MarkdownToken
	// Content is the inner content of self-closing tokens.
	Content string
	// Markup is the markup that produced the token ("*", "`", "```", ...).
	Markup string
	// Info is extra info (fence language, ordered list item number, ...).
	Info string
	// Meta is an arbitrary per-token metadata map.
	Meta map[string]any
	// Block is true for block-level tokens.
	Block bool
	// Hidden is true for tokens that should be hidden (tight list paragraphs).
	Hidden bool
}

func mdNewToken(tokenType, tag string, nesting int) *MarkdownToken {
	return &MarkdownToken{
		Type:    tokenType,
		Tag:     tag,
		Nesting: nesting,
		Attrs:   map[string]any{},
		Meta:    map[string]any{},
	}
}

// AttrSet sets an attribute, mirroring Token.attrSet.
func (t *MarkdownToken) AttrSet(name string, value any) {
	if t.Attrs == nil {
		t.Attrs = map[string]any{}
	}
	t.Attrs[name] = value
}

// AttrGet gets an attribute value, or nil if it is not set.
func (t *MarkdownToken) AttrGet(name string) any {
	if t.Attrs == nil {
		return nil
	}
	return t.Attrs[name]
}

// AttrString gets an attribute as a string, returning fallback when unset.
func (t *MarkdownToken) AttrString(name, fallback string) string {
	value := t.AttrGet(name)
	if value == nil {
		return fallback
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

// ---------------------------------------------------------------------------
// Parser environment and link references
// ---------------------------------------------------------------------------

type mdReference struct {
	Title string
	Href  string
	Map   []int
}

type mdEnv struct {
	references map[string]mdReference
}

// ---------------------------------------------------------------------------
// Block state
// ---------------------------------------------------------------------------

type mdBlockState struct {
	src     string
	env     *mdEnv
	tokens  []*MarkdownToken
	bMarks  []int
	eMarks  []int
	tShift  []int
	sCount  []int
	bsCount []int

	blkIndent  int
	line       int
	lineMax    int
	tight      bool
	ddIndent   int
	listIndent int
	parentType string
	level      int
}

func mdIsStrSpace(ch byte) bool {
	return ch == ' ' || ch == '\t'
}

func newMDBlockState(src string, env *mdEnv, tokens []*MarkdownToken) *mdBlockState {
	state := &mdBlockState{
		src:        src,
		env:        env,
		tokens:     tokens,
		ddIndent:   -1,
		listIndent: -1,
		parentType: "root",
	}
	start := 0
	length := len(src)
	for start < length {
		end := strings.IndexByte(src[start:], '\n')
		if end < 0 {
			end = length
		} else {
			end += start
		}
		indent := 0
		offset := 0
		pos := start
		for pos < end {
			character := src[pos]
			if !mdIsStrSpace(character) {
				break
			}
			indent++
			if character == '\t' {
				offset += 4 - offset%4
			} else {
				offset++
			}
			pos++
		}
		if pos == end && end == length {
			break
		}
		state.bMarks = append(state.bMarks, start)
		state.eMarks = append(state.eMarks, end)
		state.tShift = append(state.tShift, indent)
		state.sCount = append(state.sCount, offset)
		state.bsCount = append(state.bsCount, 0)
		if end < length {
			start = end + 1
		} else {
			start = length
		}
	}
	state.bMarks = append(state.bMarks, length)
	state.eMarks = append(state.eMarks, length)
	state.tShift = append(state.tShift, 0)
	state.sCount = append(state.sCount, 0)
	state.bsCount = append(state.bsCount, 0)
	state.lineMax = len(state.bMarks) - 1
	return state
}

func (s *mdBlockState) push(tokenType, tag string, nesting int) *MarkdownToken {
	token := mdNewToken(tokenType, tag, nesting)
	token.Block = true
	if nesting < 0 {
		s.level--
	}
	token.Level = s.level
	if nesting > 0 {
		s.level++
	}
	s.tokens = append(s.tokens, token)
	return token
}

func (s *mdBlockState) isEmpty(line int) bool {
	return s.bMarks[line]+s.tShift[line] >= s.eMarks[line]
}

func (s *mdBlockState) skipEmptyLines(fromPos int) int {
	for fromPos < s.lineMax {
		if s.bMarks[fromPos]+s.tShift[fromPos] < s.eMarks[fromPos] {
			break
		}
		fromPos++
	}
	return fromPos
}

func (s *mdBlockState) skipSpaces(pos int) int {
	for pos < len(s.src) && mdIsStrSpace(s.src[pos]) {
		pos++
	}
	return pos
}

func (s *mdBlockState) skipSpacesBack(pos, minimum int) int {
	if pos <= minimum {
		return pos
	}
	for pos > minimum {
		pos--
		if !mdIsStrSpace(s.src[pos]) {
			return pos + 1
		}
	}
	return pos
}

func (s *mdBlockState) skipCharsStr(pos int, ch byte) int {
	for pos < len(s.src) && s.src[pos] == ch {
		pos++
	}
	return pos
}

func (s *mdBlockState) skipCharsStrBack(pos int, ch byte, minimum int) int {
	if pos <= minimum {
		return pos
	}
	for pos > minimum {
		pos--
		if ch != s.src[pos] {
			return pos + 1
		}
	}
	return pos
}

func (s *mdBlockState) getLines(begin, end, indent int, keepLastLF bool) string {
	if begin >= end {
		return ""
	}
	queue := make([]string, 0, end-begin)
	line := begin
	for line < end {
		lineIndent := 0
		lineStart := s.bMarks[line]
		first := lineStart
		last := s.eMarks[line]
		if line+1 < end || keepLastLF {
			last = s.eMarks[line] + 1
		}
		for first < last && lineIndent < indent {
			ch := s.src[first]
			if mdIsStrSpace(ch) {
				if ch == '\t' {
					lineIndent += 4 - (lineIndent+s.bsCount[line])%4
				} else {
					lineIndent++
				}
			} else if first-lineStart < s.tShift[line] {
				lineIndent++
			} else {
				break
			}
			first++
		}
		if lineIndent > indent {
			queue = append(queue, strings.Repeat(" ", lineIndent-indent)+s.src[first:last])
		} else {
			queue = append(queue, s.src[first:last])
		}
		line++
	}
	return strings.Join(queue, "")
}

func (s *mdBlockState) isCodeBlock(line int) bool {
	return s.sCount[line]-s.blkIndent >= 4
}

// ---------------------------------------------------------------------------
// CommonMark / markdown-it utility functions
// ---------------------------------------------------------------------------

const mdTrimChars = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000"

func mdIsTrimRune(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

func mdTrim(value string) string {
	return strings.TrimFunc(value, mdIsTrimRune)
}

func mdNormalizeReference(value string) string {
	trimmed := mdTrim(value)
	var builder strings.Builder
	lastSpace := false
	for _, r := range trimmed {
		if mdIsTrimRune(r) {
			if !lastSpace {
				builder.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		lastSpace = false
		builder.WriteRune(r)
	}
	return strings.ToUpper(strings.ToLower(builder.String()))
}

func mdIsWhiteSpaceRune(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x202F, 0x205F, 0x3000:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

func mdIsMdAsciiPunct(r rune) bool {
	switch r {
	case '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
		':', ';', '<', '=', '>', '?', '@', '[', '\\', ']', '^', '_', '`', '{', '|', '}', '~':
		return true
	}
	return false
}

func mdIsPunctRune(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

// mdUnescapeAll mirrors markdown-it's unescapeAll.
func mdUnescapeAll(value string) string {
	if !strings.ContainsAny(value, "\\&") {
		return value
	}
	var builder strings.Builder
	index := 0
	for index < len(value) {
		ch := value[index]
		if ch == '\\' && index+1 < len(value) && strings.ContainsRune(`!"#$%&'()*+,-./:;<=>?@[\]^_`+"`"+`{|}~`, rune(value[index+1])) {
			builder.WriteByte(value[index+1])
			index += 2
			continue
		}
		if ch == '&' {
			if end, replacement, ok := mdReplaceEntityAt(value, index); ok {
				builder.WriteString(replacement)
				index = end
				continue
			}
		}
		builder.WriteByte(ch)
		index++
	}
	return builder.String()
}

var (
	mdEntityNameRe    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{1,31}`)
	mdEntityDecimalRe = regexp.MustCompile(`^#[0-9]{1,8}`)
	mdEntityHexRe     = regexp.MustCompile(`^#[xX][0-9a-fA-F]{1,8}`)
)

func mdIsValidEntityCode(code int) bool {
	if code >= 0xD800 && code <= 0xDFFF {
		return false
	}
	if code >= 0xFDD0 && code <= 0xFDEF {
		return false
	}
	if (code&0xFFFF) == 0xFFFF || (code&0xFFFF) == 0xFFFE {
		return false
	}
	if code >= 0x00 && code <= 0x08 {
		return false
	}
	if code == 0x0B {
		return false
	}
	if code >= 0x0E && code <= 0x1F {
		return false
	}
	if code >= 0x7F && code <= 0x9F {
		return false
	}
	return code <= 0x10FFFF
}

// mdReplaceEntityAt parses an entity starting at value[index] (which must be
// '&'). It returns the index after the entity, the replacement text and true
// on success.
func mdReplaceEntityAt(value string, index int) (int, string, bool) {
	rest := value[index+1:]
	if len(rest) == 0 {
		return 0, "", false
	}
	if rest[0] == '#' {
		if match := mdEntityHexRe.FindString(rest); match != "" && len(rest) > len(match) && rest[len(match)] == ';' {
			code, err := strconv.ParseInt(match[2:], 16, 64)
			if err == nil && mdIsValidEntityCode(int(code)) {
				return index + 2 + len(match), string(rune(code)), true
			}
			// markdown-it's replaceEntityPattern leaves invalid numeric
			// references unchanged in unescapeAll.
			return 0, "", false
		}
		if match := mdEntityDecimalRe.FindString(rest); match != "" && len(rest) > len(match) && rest[len(match)] == ';' {
			code, err := strconv.ParseInt(match[1:], 10, 64)
			if err == nil && mdIsValidEntityCode(int(code)) {
				return index + 2 + len(match), string(rune(code)), true
			}
			return 0, "", false
		}
		return 0, "", false
	}
	match := mdEntityNameRe.FindString(rest)
	if match == "" || len(rest) <= len(match) || rest[len(match)] != ';' {
		return 0, "", false
	}
	name := rest[:len(match)]
	// html.UnescapeString only replaces known entities; append a sentinel to
	// check whether the named entity was recognised.
	decoded := html.UnescapeString("&" + name + ";")
	if decoded == "&"+name+";" {
		return 0, "", false
	}
	return index + 1 + len(name) + 1, decoded, true
}

// mdValidateLink mirrors markdown-it's validateLink.
func mdValidateLink(url string) bool {
	lower := strings.ToLower(strings.TrimSpace(url))
	bad := regexp.MustCompile(`^(vbscript|javascript|file|data):`)
	if !bad.MatchString(lower) {
		return true
	}
	good := regexp.MustCompile(`^data:image/(gif|png|jpeg|webp);`)
	return good.MatchString(lower)
}

// mdNormalizeLink mirrors markdown-it's normalizeLink (mdurl encoding).
func mdNormalizeLink(url string) string {
	return mdEncodeURL(url, ";/?:@&=+$,#")
}

// mdNormalizeLinkText mirrors markdown-it's normalizeLinkText.
func mdNormalizeLinkText(url string) string {
	return mdDecodeURL(url, ";/?:@&=+$,#%")
}

func mdIsHexDigit(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// mdEncodeURL percent-encodes a URL like mdurl.encode.
func mdEncodeURL(value string, exclude string) string {
	var builder strings.Builder
	for index := 0; index < len(value); {
		ch := value[index]
		if ch == '%' && index+2 < len(value) && mdIsHexDigit(value[index+1]) && mdIsHexDigit(value[index+2]) {
			builder.WriteString(value[index : index+3])
			index += 3
			continue
		}
		if mdURLByteSafe(ch) || strings.IndexByte(exclude, ch) >= 0 {
			builder.WriteByte(ch)
			index++
			continue
		}
		builder.WriteString(fmt.Sprintf("%%%02X", ch))
		index++
	}
	return builder.String()
}

func mdURLByteSafe(ch byte) bool {
	if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
		return true
	}
	switch ch {
	case '-', '_', '.', '!', '~', '*', '\'', '(', ')':
		return true
	}
	return false
}

// mdDecodeURL percent-decodes a URL like mdurl.decode. Runs of consecutive
// percent escapes are decoded together so UTF-8 sequences are handled the same
// way as mdurl (and kept escapes are canonicalized to uppercase hex).
func mdDecodeURL(value string, keep string) string {
	var builder strings.Builder
	for index := 0; index < len(value); {
		if value[index] == '%' && index+2 < len(value) && mdIsHexDigit(value[index+1]) && mdIsHexDigit(value[index+2]) {
			end := index + 3
			for end+2 < len(value) && value[end] == '%' && mdIsHexDigit(value[end+1]) && mdIsHexDigit(value[end+2]) {
				end += 3
			}
			builder.WriteString(mdDecodePercentRun(value[index:end], keep))
			index = end
			continue
		}
		builder.WriteByte(value[index])
		index++
	}
	return builder.String()
}

func mdHexValue(ch byte) byte {
	switch {
	case ch >= '0' && ch <= '9':
		return ch - '0'
	case ch >= 'a' && ch <= 'f':
		return ch - 'a' + 10
	default:
		return ch - 'A' + 10
	}
}

func mdDecodePercentRun(seq string, keep string) string {
	var builder strings.Builder
	byteAt := func(pos int) byte {
		return mdHexValue(seq[pos+1])<<4 | mdHexValue(seq[pos+2])
	}
	writeByte := func(value byte) {
		if value < 0x80 {
			if strings.IndexByte(keep, value) >= 0 {
				fmt.Fprintf(&builder, "%%%02X", value)
			} else {
				builder.WriteByte(value)
			}
		}
	}
	for index := 0; index < len(seq); {
		b1 := byteAt(index)
		if b1 < 0x80 {
			writeByte(b1)
			index += 3
			continue
		}
		if (b1&0xE0) == 0xC0 && index+3 < len(seq) {
			b2 := byteAt(index + 3)
			if (b2 & 0xC0) == 0x80 {
				all := []byte{b1, b2}
				if utf8.Valid(all) {
					builder.Write(all)
				} else {
					builder.WriteString("\uFFFD\uFFFD")
				}
				index += 6
				continue
			}
		}
		if (b1&0xF0) == 0xE0 && index+6 < len(seq) {
			b2 := byteAt(index + 3)
			b3 := byteAt(index + 6)
			if (b2&0xC0) == 0x80 && (b3&0xC0) == 0x80 {
				all := []byte{b1, b2, b3}
				if utf8.Valid(all) {
					builder.Write(all)
				} else {
					builder.WriteString("\uFFFD\uFFFD\uFFFD")
				}
				index += 9
				continue
			}
		}
		if (b1&0xF8) == 0xF0 && index+9 < len(seq) {
			b2 := byteAt(index + 3)
			b3 := byteAt(index + 6)
			b4 := byteAt(index + 9)
			if (b2&0xC0) == 0x80 && (b3&0xC0) == 0x80 && (b4&0xC0) == 0x80 {
				all := []byte{b1, b2, b3, b4}
				if utf8.Valid(all) {
					builder.Write(all)
				} else {
					builder.WriteString("\uFFFD\uFFFD\uFFFD\uFFFD")
				}
				index += 12
				continue
			}
		}
		builder.WriteString("\uFFFD")
		index += 3
	}
	return builder.String()
}

// ---------------------------------------------------------------------------
// Link destination / label / title helpers
// ---------------------------------------------------------------------------

type mdLinkDestination struct {
	OK  bool
	Pos int
	Str string
}

func mdCharCodeAtRunes(src []rune, pos int) int {
	if pos < 0 || pos >= len(src) {
		return -1
	}
	return int(src[pos])
}

func mdParseLinkDestinationRunes(src []rune, pos, maximum int) mdLinkDestination {
	result := mdLinkDestination{}
	start := pos
	if mdCharCodeAtRunes(src, pos) == '<' {
		pos++
		for pos < maximum {
			code := int(src[pos])
			if code == '\n' || code == '<' {
				return result
			}
			if code == '>' {
				result.Pos = pos + 1
				result.Str = mdUnescapeAll(string(src[start+1 : pos]))
				result.OK = true
				return result
			}
			if code == '\\' && pos+1 < maximum {
				pos += 2
				continue
			}
			pos++
		}
		return result
	}
	level := 0
	for pos < maximum {
		code := int(src[pos])
		if code == ' ' {
			break
		}
		if code < 0x20 || code == 0x7F {
			break
		}
		if code == '\\' && pos+1 < maximum {
			if int(src[pos+1]) == ' ' {
				break
			}
			pos += 2
			continue
		}
		if code == '(' {
			level++
			if level > 32 {
				return result
			}
		}
		if code == ')' {
			if level == 0 {
				break
			}
			level--
		}
		pos++
	}
	if start == pos {
		return result
	}
	if level != 0 {
		return result
	}
	result.Str = mdUnescapeAll(string(src[start:pos]))
	result.Pos = pos
	result.OK = true
	return result
}

func mdParseLinkDestination(value string, pos, maximum int) mdLinkDestination {
	return mdParseLinkDestinationRunes([]rune(value), pos, maximum)
}

type mdLinkTitleState struct {
	OK          bool
	CanContinue bool
	Pos         int
	Str         string
	Marker      rune
}

func mdParseLinkTitleRunes(src []rune, start, maximum int, prev *mdLinkTitleState) mdLinkTitleState {
	pos := start
	state := mdLinkTitleState{}
	if prev != nil {
		state.Str = prev.Str
		state.Marker = prev.Marker
	} else {
		if pos >= maximum {
			return state
		}
		marker := src[pos]
		if marker != '"' && marker != '\'' && marker != '(' {
			return state
		}
		start++
		pos++
		if marker == '(' {
			marker = ')'
		}
		state.Marker = marker
	}
	for pos < maximum {
		code := src[pos]
		if code == state.Marker {
			state.Pos = pos + 1
			state.Str += mdUnescapeAll(string(src[start:pos]))
			state.OK = true
			return state
		} else if code == '(' && state.Marker == ')' {
			return state
		} else if code == '\\' && pos+1 < maximum {
			pos++
		}
		pos++
	}
	state.CanContinue = true
	state.Str += mdUnescapeAll(string(src[start:pos]))
	return state
}

func mdParseLinkTitle(value string, start, maximum int, prev *mdLinkTitleState) mdLinkTitleState {
	return mdParseLinkTitleRunes([]rune(value), start, maximum, prev)
}

// ---------------------------------------------------------------------------
// Block rules
// ---------------------------------------------------------------------------

type mdBlockRuleFunc func(state *mdBlockState, startLine, endLine int, silent bool) bool

type mdBlockRule struct {
	name string
	fn   mdBlockRuleFunc
	alt  map[string]bool
}

var mdBlockRules []mdBlockRule

func init() {
	mdBlockRules = []mdBlockRule{
		{"table", mdRuleTable, map[string]bool{"paragraph": true, "reference": true}},
		{"code", mdRuleCode, map[string]bool{}},
		{"fence", mdRuleFence, map[string]bool{"paragraph": true, "reference": true, "blockquote": true, "list": true}},
		{"blockquote", mdRuleBlockquote, map[string]bool{"paragraph": true, "reference": true, "blockquote": true, "list": true}},
		{"hr", mdRuleHr, map[string]bool{"paragraph": true, "reference": true, "blockquote": true, "list": true}},
		{"list", mdRuleList, map[string]bool{"paragraph": true, "reference": true, "blockquote": true}},
		{"reference", mdRuleReference, map[string]bool{}},
		{"html_block", mdRuleHTMLBlock, map[string]bool{"paragraph": true, "reference": true, "blockquote": true}},
		{"heading", mdRuleHeading, map[string]bool{"paragraph": true, "reference": true, "blockquote": true}},
		{"lheading", mdRuleLHeading, map[string]bool{}},
		{"paragraph", mdRuleParagraph, map[string]bool{}},
	}
}

func mdBlockGetRules(name string) []mdBlockRuleFunc {
	rules := make([]mdBlockRuleFunc, 0, len(mdBlockRules))
	for _, rule := range mdBlockRules {
		if name == "" || rule.alt[name] {
			rules = append(rules, rule.fn)
		}
	}
	return rules
}

func mdBlockTokenize(state *mdBlockState, startLine, endLine int) {
	rules := mdBlockGetRules("")
	line := startLine
	hasEmptyLines := false
	for line < endLine {
		state.line = line
		line = state.skipEmptyLines(line)
		state.line = line
		if line >= endLine {
			break
		}
		if state.sCount[line] < state.blkIndent {
			break
		}
		if state.level >= 20 {
			state.line = endLine
			break
		}
		matched := false
		for _, rule := range rules {
			if rule(state, line, endLine, false) {
				if state.line <= line {
					panic("rich: markdown block rule didn't increment state.line")
				}
				matched = true
				break
			}
		}
		if !matched {
			panic("rich: none of the markdown block rules matched")
		}
		state.tight = !hasEmptyLines
		line = state.line
		if line-1 < endLine && state.isEmpty(line-1) {
			hasEmptyLines = true
		}
		if line < endLine && state.isEmpty(line) {
			hasEmptyLines = true
			line++
			state.line = line
		}
	}
}

func mdRuleCode(state *mdBlockState, startLine, endLine int, silent bool) bool {
	if !state.isCodeBlock(startLine) {
		return false
	}
	nextLine := startLine + 1
	last := nextLine
	for nextLine < endLine {
		if state.isEmpty(nextLine) {
			nextLine++
			continue
		}
		if state.isCodeBlock(nextLine) {
			nextLine++
			last = nextLine
			continue
		}
		break
	}
	state.line = last
	token := state.push("code_block", "code", 0)
	token.Content = state.getLines(startLine, last, 4+state.blkIndent, false) + "\n"
	token.Map = []int{startLine, state.line}
	return true
}

func mdRuleFence(state *mdBlockState, startLine, endLine int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos+3 > maximum {
		return false
	}
	marker := state.src[pos]
	if marker != '~' && marker != '`' {
		return false
	}
	mem := pos
	pos = state.skipCharsStr(pos, marker)
	length := pos - mem
	if length < 3 {
		return false
	}
	markup := state.src[mem:pos]
	params := state.src[pos:maximum]
	if marker == '`' && strings.IndexByte(params, '`') >= 0 {
		return false
	}
	if silent {
		return true
	}
	haveEndMarker := false
	nextLine := startLine
	for {
		nextLine++
		if nextLine >= endLine {
			break
		}
		pos = state.bMarks[nextLine] + state.tShift[nextLine]
		mem = pos
		maximum = state.eMarks[nextLine]
		if pos < maximum && state.sCount[nextLine] < state.blkIndent {
			break
		}
		if pos >= len(state.src) || state.src[pos] != marker {
			continue
		}
		if state.isCodeBlock(nextLine) {
			continue
		}
		pos = state.skipCharsStr(pos, marker)
		if pos-mem < length {
			continue
		}
		pos = state.skipSpaces(pos)
		if pos < maximum {
			continue
		}
		haveEndMarker = true
		break
	}
	length = state.sCount[startLine]
	if haveEndMarker {
		state.line = nextLine + 1
	} else {
		state.line = nextLine
	}
	token := state.push("fence", "code", 0)
	token.Info = params
	token.Content = state.getLines(startLine+1, nextLine, length, true)
	token.Markup = markup
	token.Map = []int{startLine, state.line}
	return true
}

func mdRuleBlockquote(state *mdBlockState, startLine, endLine int, silent bool) bool {
	oldLineMax := state.lineMax
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) || state.src[pos] != '>' {
		return false
	}
	pos++
	if silent {
		return true
	}
	initial := state.sCount[startLine] + 1
	offset := initial
	var secondChar byte
	hasSecond := pos < len(state.src)
	if hasSecond {
		secondChar = state.src[pos]
	}
	adjustTab := false
	spaceAfterMarker := false
	if hasSecond && secondChar == ' ' {
		pos++
		initial++
		offset++
		adjustTab = false
		spaceAfterMarker = true
	} else if hasSecond && secondChar == '\t' {
		spaceAfterMarker = true
		if (state.bsCount[startLine]+offset)%4 == 3 {
			pos++
			initial++
			offset++
			adjustTab = false
		} else {
			adjustTab = true
		}
	}
	oldBMarks := []int{state.bMarks[startLine]}
	state.bMarks[startLine] = pos
	for pos < maximum {
		ch := state.src[pos]
		if mdIsStrSpace(ch) {
			if ch == '\t' {
				adjust := 0
				if adjustTab {
					adjust = 1
				}
				offset += 4 - (offset+state.bsCount[startLine]+adjust)%4
			} else {
				offset++
			}
		} else {
			break
		}
		pos++
	}
	oldBSCount := []int{state.bsCount[startLine]}
	spaceAfter := 0
	if spaceAfterMarker {
		spaceAfter = 1
	}
	state.bsCount[startLine] = state.sCount[startLine] + 1 + spaceAfter
	lastLineEmpty := pos >= maximum
	oldSCount := []int{state.sCount[startLine]}
	state.sCount[startLine] = offset - initial
	oldTShift := []int{state.tShift[startLine]}
	state.tShift[startLine] = pos - state.bMarks[startLine]

	terminatorRules := mdBlockGetRules("blockquote")
	oldParentType := state.parentType
	state.parentType = "blockquote"

	nextLine := startLine + 1
	for nextLine < endLine {
		isOutdented := state.sCount[nextLine] < state.blkIndent
		pos = state.bMarks[nextLine] + state.tShift[nextLine]
		maximum = state.eMarks[nextLine]
		if pos >= maximum {
			break
		}
		evaluatesTrue := state.src[pos] == '>' && !isOutdented
		pos++
		if evaluatesTrue {
			initial = state.sCount[nextLine] + 1
			offset = initial
			var nextChar byte
			hasNext := pos < len(state.src)
			if hasNext {
				nextChar = state.src[pos]
			}
			adjustTab = false
			spaceAfterMarker = false
			if hasNext && nextChar == ' ' {
				pos++
				initial++
				offset++
				adjustTab = false
				spaceAfterMarker = true
			} else if hasNext && nextChar == '\t' {
				spaceAfterMarker = true
				if (state.bsCount[nextLine]+offset)%4 == 3 {
					pos++
					initial++
					offset++
					adjustTab = false
				} else {
					adjustTab = true
				}
			}
			oldBMarks = append(oldBMarks, state.bMarks[nextLine])
			state.bMarks[nextLine] = pos
			for pos < maximum {
				ch := state.src[pos]
				if mdIsStrSpace(ch) {
					if ch == '\t' {
						adjust := 0
						if adjustTab {
							adjust = 1
						}
						offset += 4 - (offset+state.bsCount[nextLine]+adjust)%4
					} else {
						offset++
					}
				} else {
					break
				}
				pos++
			}
			lastLineEmpty = pos >= maximum
			oldBSCount = append(oldBSCount, state.bsCount[nextLine])
			spaceAfter := 0
			if spaceAfterMarker {
				spaceAfter = 1
			}
			state.bsCount[nextLine] = state.sCount[nextLine] + 1 + spaceAfter
			oldSCount = append(oldSCount, state.sCount[nextLine])
			state.sCount[nextLine] = offset - initial
			oldTShift = append(oldTShift, state.tShift[nextLine])
			state.tShift[nextLine] = pos - state.bMarks[nextLine]
			nextLine++
			continue
		}
		if lastLineEmpty {
			break
		}
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		if terminate {
			state.lineMax = nextLine
			if state.blkIndent != 0 {
				oldBMarks = append(oldBMarks, state.bMarks[nextLine])
				oldBSCount = append(oldBSCount, state.bsCount[nextLine])
				oldTShift = append(oldTShift, state.tShift[nextLine])
				oldSCount = append(oldSCount, state.sCount[nextLine])
				state.sCount[nextLine] -= state.blkIndent
			}
			break
		}
		oldBMarks = append(oldBMarks, state.bMarks[nextLine])
		oldBSCount = append(oldBSCount, state.bsCount[nextLine])
		oldTShift = append(oldTShift, state.tShift[nextLine])
		oldSCount = append(oldSCount, state.sCount[nextLine])
		state.sCount[nextLine] = -1
		nextLine++
	}

	oldIndent := state.blkIndent
	state.blkIndent = 0

	token := state.push("blockquote_open", "blockquote", 1)
	token.Markup = ">"
	lines := []int{startLine, 0}
	token.Map = lines

	mdBlockTokenize(state, startLine, nextLine)

	closeToken := state.push("blockquote_close", "blockquote", -1)
	closeToken.Markup = ">"

	state.lineMax = oldLineMax
	state.parentType = oldParentType
	lines[1] = state.line

	for index, item := range oldTShift {
		state.bMarks[index+startLine] = oldBMarks[index]
		state.tShift[index+startLine] = item
		state.sCount[index+startLine] = oldSCount[index]
		state.bsCount[index+startLine] = oldBSCount[index]
	}
	state.blkIndent = oldIndent
	return true
}

func mdRuleHr(state *mdBlockState, startLine, endLine int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) {
		return false
	}
	marker := state.src[pos]
	pos++
	if marker != '*' && marker != '-' && marker != '_' {
		return false
	}
	cnt := 1
	for pos < maximum {
		ch := state.src[pos]
		pos++
		if ch != marker && !mdIsStrSpace(ch) {
			return false
		}
		if ch == marker {
			cnt++
		}
	}
	if cnt < 3 {
		return false
	}
	if silent {
		return true
	}
	state.line = startLine + 1
	token := state.push("hr", "hr", 0)
	token.Map = []int{startLine, state.line}
	token.Markup = strings.Repeat(string(marker), cnt+1)
	return true
}

func mdRuleHeading(state *mdBlockState, startLine, endLine int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) {
		return false
	}
	ch := state.src[pos]
	if ch != '#' || pos >= maximum {
		return false
	}
	level := 1
	pos++
	var next byte
	hasNext := pos < len(state.src)
	if hasNext {
		next = state.src[pos]
	}
	for hasNext && next == '#' && pos < maximum && level <= 6 {
		level++
		pos++
		hasNext = pos < len(state.src)
		if hasNext {
			next = state.src[pos]
		}
	}
	if level > 6 || (pos < maximum && !mdIsStrSpace(next)) {
		return false
	}
	if silent {
		return true
	}
	maximum = state.skipSpacesBack(maximum, pos)
	tmp := state.skipCharsStrBack(maximum, '#', pos)
	if tmp > pos && mdIsStrSpace(state.src[tmp-1]) {
		maximum = tmp
	}
	state.line = startLine + 1
	markup := "########"[:level]
	token := state.push("heading_open", "h"+strconv.Itoa(level), 1)
	token.Markup = markup
	token.Map = []int{startLine, state.line}

	inline := state.push("inline", "", 0)
	inline.Content = mdTrim(state.src[pos:maximum])
	inline.Map = []int{startLine, state.line}
	inline.Children = []*MarkdownToken{}

	closeToken := state.push("heading_close", "h"+strconv.Itoa(level), -1)
	closeToken.Markup = markup
	return true
}

func mdRuleLHeading(state *mdBlockState, startLine, endLine int, silent bool) bool {
	level := 0
	nextLine := startLine + 1
	terminatorRules := mdBlockGetRules("paragraph")
	if state.isCodeBlock(startLine) {
		return false
	}
	oldParentType := state.parentType
	state.parentType = "paragraph"
	var marker byte
	for nextLine < endLine && !state.isEmpty(nextLine) {
		if state.sCount[nextLine]-state.blkIndent > 3 {
			nextLine++
			continue
		}
		if state.sCount[nextLine] >= state.blkIndent {
			pos := state.bMarks[nextLine] + state.tShift[nextLine]
			maximum := state.eMarks[nextLine]
			if pos < maximum {
				candidate := state.src[pos]
				if candidate == '-' || candidate == '=' {
					pos = state.skipCharsStr(pos, candidate)
					pos = state.skipSpaces(pos)
					if pos >= maximum {
						if candidate == '=' {
							level = 1
						} else {
							level = 2
						}
						marker = candidate
						break
					}
				}
			}
		}
		if state.sCount[nextLine] < 0 {
			nextLine++
			continue
		}
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		if terminate {
			break
		}
		nextLine++
	}
	if level == 0 {
		return false
	}
	content := mdTrim(state.getLines(startLine, nextLine, state.blkIndent, false))
	state.line = nextLine + 1
	markup := string(marker)
	token := state.push("heading_open", "h"+strconv.Itoa(level), 1)
	token.Markup = markup
	token.Map = []int{startLine, state.line}

	inline := state.push("inline", "", 0)
	inline.Content = content
	inline.Map = []int{startLine, state.line - 1}
	inline.Children = []*MarkdownToken{}

	closeToken := state.push("heading_close", "h"+strconv.Itoa(level), -1)
	closeToken.Markup = markup
	state.parentType = oldParentType
	return true
}

func mdRuleParagraph(state *mdBlockState, startLine, endLine int, silent bool) bool {
	nextLine := startLine + 1
	terminatorRules := mdBlockGetRules("paragraph")
	endLine = state.lineMax
	oldParentType := state.parentType
	state.parentType = "paragraph"
	for nextLine < endLine {
		if state.isEmpty(nextLine) {
			break
		}
		if state.sCount[nextLine]-state.blkIndent > 3 {
			nextLine++
			continue
		}
		if state.sCount[nextLine] < 0 {
			nextLine++
			continue
		}
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		if terminate {
			break
		}
		nextLine++
	}
	content := mdTrim(state.getLines(startLine, nextLine, state.blkIndent, false))
	state.line = nextLine
	token := state.push("paragraph_open", "p", 1)
	token.Map = []int{startLine, state.line}
	inline := state.push("inline", "", 0)
	inline.Content = content
	inline.Map = []int{startLine, state.line}
	inline.Children = []*MarkdownToken{}
	state.push("paragraph_close", "p", -1)
	state.parentType = oldParentType
	return true
}

// HTML block sequences.
var mdHTMLBlockSequences = []struct {
	open  *regexp.Regexp
	close *regexp.Regexp
	term  bool
}{
	{
		regexp.MustCompile(`(?i)^<(?:(?:script|pre|style|textarea))(?:[\t\n\f\r ]|>|$)`),
		regexp.MustCompile(`(?i)</(?:script|pre|style|textarea)>`),
		true,
	},
	{regexp.MustCompile(`^<!--`), regexp.MustCompile(`-->`), true},
	{regexp.MustCompile(`^<\?`), regexp.MustCompile(`\?>`), true},
	{regexp.MustCompile(`^<![A-Za-z]`), regexp.MustCompile(`>`), true},
	{regexp.MustCompile(`^<!\[CDATA\[`), regexp.MustCompile(`\]\]>`), true},
	{
		regexp.MustCompile(`(?i)^</?(?:` + strings.Join(mdHTMLBlockNames, "|") + `)(?:[\t\n\f\r ]|/?>|$)`),
		regexp.MustCompile(`^$`),
		true,
	},
	{mdHTMLOpenCloseTagRe, regexp.MustCompile(`^$`), false},
}

var mdHTMLBlockNames = []string{
	"address", "article", "aside", "base", "basefont", "blockquote", "body",
	"caption", "center", "col", "colgroup", "dd", "details", "dialog", "dir",
	"div", "dl", "dt", "fieldset", "figcaption", "figure", "footer", "form",
	"frame", "frameset", "h1", "h2", "h3", "h4", "h5", "h6", "head", "header",
	"hr", "html", "iframe", "legend", "li", "link", "main", "menu", "menuitem",
	"nav", "noframes", "ol", "optgroup", "option", "p", "param", "search",
	"section", "summary", "table", "tbody", "td", "tfoot", "th", "thead",
	"title", "tr", "track", "ul",
}

const mdHTMLAttrName = `[a-zA-Z_:][a-zA-Z0-9:._-]*`
const mdHTMLUnquoted = `[^"'=<>` + "`" + `\x00-\x20]+`
const mdHTMLSingleQuoted = `'[^']*'`
const mdHTMLDoubleQuoted = `"[^"]*"`
const mdHTMLAttrValue = `(?:` + mdHTMLUnquoted + `|` + mdHTMLSingleQuoted + `|` + mdHTMLDoubleQuoted + `)`
const mdHTMLAttribute = `(?:[\t\n\f\r ]+` + mdHTMLAttrName + `(?:[\t\n\f\r ]*=[\t\n\f\r ]*` + mdHTMLAttrValue + `)?)`
const mdHTMLOpenTag = `<[A-Za-z][A-Za-z0-9\-]*` + mdHTMLAttribute + `*[\t\n\f\r ]*/?>`
const mdHTMLCloseTag = `<\/[A-Za-z][A-Za-z0-9\-]*[\t\n\f\r ]*>`
const mdHTMLComment = `<!---?>|<!--(?:[^-]|-[^-]|--[^>])*-->`
const mdHTMLProcessing = `<\?[\s\S]*?\?>`
const mdHTMLDeclaration = `<![A-Za-z][^>]*>`
const mdHTMLCdata = `<!\[CDATA\[[\s\S]*?\]\]>`

var (
	mdHTMLTagRe          = regexp.MustCompile(`(?:` + mdHTMLOpenTag + `|` + mdHTMLCloseTag + `|` + mdHTMLComment + `|` + mdHTMLProcessing + `|` + mdHTMLDeclaration + `|` + mdHTMLCdata + `)`)
	mdHTMLOpenCloseTagRe = regexp.MustCompile(`^(?:` + mdHTMLOpenTag + `|` + mdHTMLCloseTag + `)[\t\n\f\r ]*$`)
)

func mdRuleHTMLBlock(state *mdBlockState, startLine, endLine int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) || state.src[pos] != '<' {
		return false
	}
	lineText := state.src[pos:maximum]
	seqIndex := -1
	for index, sequence := range mdHTMLBlockSequences {
		if sequence.open.MatchString(lineText) {
			seqIndex = index
			break
		}
	}
	if seqIndex < 0 {
		return false
	}
	sequence := mdHTMLBlockSequences[seqIndex]
	if silent {
		return sequence.term
	}
	nextLine := startLine + 1
	endsOnBlankLine := sequence.close.MatchString("")
	if !sequence.close.MatchString(lineText) {
		for nextLine < endLine {
			if state.sCount[nextLine] < state.blkIndent && (endsOnBlankLine || !state.isEmpty(nextLine)) {
				break
			}
			pos = state.bMarks[nextLine] + state.tShift[nextLine]
			maximum = state.eMarks[nextLine]
			lineText = state.src[pos:maximum]
			if sequence.close.MatchString(lineText) {
				if len(lineText) != 0 {
					nextLine++
				}
				break
			}
			nextLine++
		}
	}
	state.line = nextLine
	token := state.push("html_block", "", 0)
	token.Map = []int{startLine, nextLine}
	token.Content = state.getLines(startLine, nextLine, state.blkIndent, true)
	return true
}

func mdSkipBulletListMarker(state *mdBlockState, startLine int) int {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	if pos >= len(state.src) {
		return -1
	}
	marker := state.src[pos]
	pos++
	if marker != '*' && marker != '-' && marker != '+' {
		return -1
	}
	if pos < maximum {
		ch := state.src[pos]
		if !mdIsStrSpace(ch) {
			return -1
		}
	}
	return pos
}

func mdSkipOrderedListMarker(state *mdBlockState, startLine int) int {
	start := state.bMarks[startLine] + state.tShift[startLine]
	pos := start
	maximum := state.eMarks[startLine]
	if pos+1 >= maximum {
		return -1
	}
	ch := state.src[pos]
	pos++
	if ch < '0' || ch > '9' {
		return -1
	}
	for {
		if pos >= maximum {
			return -1
		}
		ch = state.src[pos]
		pos++
		if ch >= '0' && ch <= '9' {
			if pos-start >= 10 {
				return -1
			}
			continue
		}
		if ch == ')' || ch == '.' {
			break
		}
		return -1
	}
	if pos < maximum {
		ch = state.src[pos]
		if !mdIsStrSpace(ch) {
			return -1
		}
	}
	return pos
}

func mdMarkTightParagraphs(state *mdBlockState, idx int) {
	level := state.level + 2
	length := len(state.tokens) - 2
	i := idx + 2
	for i < length {
		if state.tokens[i].Level == level && state.tokens[i].Type == "paragraph_open" {
			state.tokens[i+2].Hidden = true
			state.tokens[i].Hidden = true
			i += 2
		}
		i++
	}
}

func mdRuleList(state *mdBlockState, startLine, endLine int, silent bool) bool {
	isTerminatingParagraph := false
	tight := true
	if state.isCodeBlock(startLine) {
		return false
	}
	if state.listIndent >= 0 && state.sCount[startLine]-state.listIndent >= 4 && state.sCount[startLine] < state.blkIndent {
		return false
	}
	if silent && state.parentType == "paragraph" && state.sCount[startLine] >= state.blkIndent {
		isTerminatingParagraph = true
	}
	isOrdered := false
	markerValue := 0
	var start int
	posAfterMarker := mdSkipOrderedListMarker(state, startLine)
	if posAfterMarker >= 0 {
		isOrdered = true
		start = state.bMarks[startLine] + state.tShift[startLine]
		value, _ := strconv.Atoi(state.src[start : posAfterMarker-1])
		markerValue = value
		if isTerminatingParagraph && markerValue != 1 {
			return false
		}
	} else {
		posAfterMarker = mdSkipBulletListMarker(state, startLine)
		if posAfterMarker >= 0 {
			isOrdered = false
		} else {
			return false
		}
	}
	if isTerminatingParagraph && state.skipSpaces(posAfterMarker) >= state.eMarks[startLine] {
		return false
	}
	markerChar := state.src[posAfterMarker-1]
	if silent {
		return true
	}
	listTokIdx := len(state.tokens)
	var listToken *MarkdownToken
	if isOrdered {
		listToken = state.push("ordered_list_open", "ol", 1)
		if markerValue != 1 {
			listToken.Attrs = map[string]any{"start": markerValue}
		}
	} else {
		listToken = state.push("bullet_list_open", "ul", 1)
	}
	listLines := []int{startLine, 0}
	listToken.Map = listLines
	listToken.Markup = string(markerChar)

	nextLine := startLine
	prevEmptyEnd := false
	terminatorRules := mdBlockGetRules("list")
	oldParentType := state.parentType
	state.parentType = "list"

	for nextLine < endLine {
		pos := posAfterMarker
		maximum := state.eMarks[nextLine]
		initial := state.sCount[nextLine] + posAfterMarker - (state.bMarks[startLine] + state.tShift[startLine])
		offset := initial
		for pos < maximum {
			ch := state.src[pos]
			if ch == '\t' {
				offset += 4 - (offset+state.bsCount[nextLine])%4
			} else if ch == ' ' {
				offset++
			} else {
				break
			}
			pos++
		}
		contentStart := pos
		indentAfterMarker := 1
		if contentStart < maximum {
			indentAfterMarker = offset - initial
		}
		if indentAfterMarker > 4 {
			indentAfterMarker = 1
		}
		indent := initial + indentAfterMarker

		itemToken := state.push("list_item_open", "li", 1)
		itemToken.Markup = string(markerChar)
		itemLines := []int{startLine, 0}
		itemToken.Map = itemLines
		if isOrdered {
			itemToken.Info = state.src[start : posAfterMarker-1]
		}

		oldTight := state.tight
		oldTShift := state.tShift[startLine]
		oldSCount := state.sCount[startLine]
		oldListIndent := state.listIndent
		state.listIndent = state.blkIndent
		state.blkIndent = indent
		state.tight = true
		state.tShift[startLine] = contentStart - state.bMarks[startLine]
		state.sCount[startLine] = offset

		if contentStart >= maximum && state.isEmpty(startLine+1) {
			state.line = min(state.line+2, endLine)
		} else {
			mdBlockTokenize(state, startLine, endLine)
		}

		if !state.tight || prevEmptyEnd {
			tight = false
		}
		prevEmptyEnd = (state.line-startLine) > 1 && state.isEmpty(state.line-1)

		state.blkIndent = state.listIndent
		state.listIndent = oldListIndent
		state.tShift[startLine] = oldTShift
		state.sCount[startLine] = oldSCount
		state.tight = oldTight

		closeToken := state.push("list_item_close", "li", -1)
		closeToken.Markup = string(markerChar)

		nextLine = state.line
		startLine = nextLine
		itemLines[1] = nextLine
		if nextLine >= endLine {
			break
		}
		if state.sCount[nextLine] < state.blkIndent {
			break
		}
		if state.isCodeBlock(startLine) {
			break
		}
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		if terminate {
			break
		}
		if isOrdered {
			posAfterMarker = mdSkipOrderedListMarker(state, nextLine)
			if posAfterMarker < 0 {
				break
			}
			start = state.bMarks[nextLine] + state.tShift[nextLine]
		} else {
			posAfterMarker = mdSkipBulletListMarker(state, nextLine)
			if posAfterMarker < 0 {
				break
			}
		}
		if markerChar != state.src[posAfterMarker-1] {
			break
		}
	}

	var closeListToken *MarkdownToken
	if isOrdered {
		closeListToken = state.push("ordered_list_close", "ol", -1)
	} else {
		closeListToken = state.push("bullet_list_close", "ul", -1)
	}
	closeListToken.Markup = string(markerChar)
	listLines[1] = nextLine
	state.line = nextLine
	state.parentType = oldParentType
	if tight {
		mdMarkTightParagraphs(state, listTokIdx)
	}
	return true
}

func mdGetNextLine(state *mdBlockState, nextLine int) (string, bool) {
	endLine := state.lineMax
	if nextLine >= endLine || state.isEmpty(nextLine) {
		return "", false
	}
	isContinuation := false
	if state.isCodeBlock(nextLine) {
		isContinuation = true
	}
	if state.sCount[nextLine] < 0 {
		isContinuation = true
	}
	if !isContinuation {
		terminatorRules := mdBlockGetRules("reference")
		oldParentType := state.parentType
		state.parentType = "reference"
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		state.parentType = oldParentType
		if terminate {
			return "", false
		}
	}
	pos := state.bMarks[nextLine] + state.tShift[nextLine]
	maximum := state.eMarks[nextLine]
	if maximum+1 <= len(state.src) {
		return state.src[pos : maximum+1], true
	}
	return state.src[pos:maximum], true
}

func mdRuleReference(state *mdBlockState, startLine, endLine int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	nextLine := startLine + 1
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) || state.src[pos] != '[' {
		return false
	}
	rawEnd := maximum + 1
	if rawEnd > len(state.src) {
		rawEnd = len(state.src)
	}
	raw := state.src[pos:rawEnd]
	runes := []rune(raw)
	maxRunes := len(runes)
	runePos := 1
	labelEnd := -1
	for runePos < maxRunes {
		ch := runes[runePos]
		if ch == '[' {
			return false
		} else if ch == ']' {
			labelEnd = runePos
			break
		} else if ch == '\n' {
			if lineContent, ok := mdGetNextLine(state, nextLine); ok {
				runes = append(runes, []rune(lineContent)...)
				maxRunes = len(runes)
				nextLine++
			}
		} else if ch == '\\' {
			runePos++
			if runePos < maxRunes && runes[runePos] == '\n' {
				if lineContent, ok := mdGetNextLine(state, nextLine); ok {
					runes = append(runes, []rune(lineContent)...)
					maxRunes = len(runes)
					nextLine++
				}
			}
		}
		runePos++
	}
	if labelEnd < 0 || labelEnd+1 >= maxRunes || runes[labelEnd+1] != ':' {
		return false
	}
	runePos = labelEnd + 2
	for runePos < maxRunes {
		ch := runes[runePos]
		if ch == '\n' {
			if lineContent, ok := mdGetNextLine(state, nextLine); ok {
				runes = append(runes, []rune(lineContent)...)
				maxRunes = len(runes)
				nextLine++
			}
		} else if ch == '\t' || ch == ' ' {
			// skip
		} else {
			break
		}
		runePos++
	}
	destRes := mdParseLinkDestinationRunes(runes, runePos, maxRunes)
	if !destRes.OK {
		return false
	}
	href := mdNormalizeLink(destRes.Str)
	if !mdValidateLink(href) {
		return false
	}
	runePos = destRes.Pos
	destEndPos := runePos
	destEndLineNo := nextLine

	start := runePos
	for runePos < maxRunes {
		ch := runes[runePos]
		if ch == '\n' {
			if lineContent, ok := mdGetNextLine(state, nextLine); ok {
				runes = append(runes, []rune(lineContent)...)
				maxRunes = len(runes)
				nextLine++
			}
		} else if ch == '\t' || ch == ' ' {
			// skip
		} else {
			break
		}
		runePos++
	}
	titleRes := mdParseLinkTitleRunes(runes, runePos, maxRunes, nil)
	for titleRes.CanContinue {
		lineContent, ok := mdGetNextLine(state, nextLine)
		if !ok {
			break
		}
		runes = append(runes, []rune(lineContent)...)
		runePos = maxRunes
		maxRunes = len(runes)
		nextLine++
		titleRes = mdParseLinkTitleRunes(runes, runePos, maxRunes, &titleRes)
	}
	title := ""
	if runePos < maxRunes && start != runePos && titleRes.OK {
		title = titleRes.Str
		runePos = titleRes.Pos
	} else {
		title = ""
		runePos = destEndPos
		nextLine = destEndLineNo
	}
	for runePos < maxRunes {
		ch := runes[runePos]
		if ch != '\t' && ch != ' ' {
			break
		}
		runePos++
	}
	if runePos < maxRunes && runes[runePos] != '\n' && title != "" {
		title = ""
		runePos = destEndPos
		nextLine = destEndLineNo
		for runePos < maxRunes {
			ch := runes[runePos]
			if ch != '\t' && ch != ' ' {
				break
			}
			runePos++
		}
	}
	if runePos < maxRunes && runes[runePos] != '\n' {
		return false
	}
	label := mdNormalizeReference(string(runes[1:labelEnd]))
	if label == "" {
		return false
	}
	if silent {
		return true
	}
	if state.env.references == nil {
		state.env.references = map[string]mdReference{}
	}
	state.line = nextLine
	if _, exists := state.env.references[label]; !exists {
		state.env.references[label] = mdReference{Title: title, Href: href, Map: []int{startLine, state.line}}
	}
	return true
}

var (
	mdTableHeaderLineRe     = regexp.MustCompile(`^:?-+:?$`)
	mdTableEnclosingPipesRe = regexp.MustCompile(`^\||\|$`)
)

const mdMaxAutocompletedCells = 0x10000

func mdTableGetLine(state *mdBlockState, line int) string {
	pos := state.bMarks[line] + state.tShift[line]
	maximum := state.eMarks[line]
	return state.src[pos:maximum]
}

func mdEscapedSplit(value string) []string {
	result := make([]string, 0, 4)
	pos := 0
	maximum := len(value)
	isEscaped := false
	lastPos := 0
	current := ""
	var ch byte = 0
	if pos < maximum {
		ch = value[pos]
	}
	for pos < maximum {
		if ch == '|' {
			if !isEscaped {
				result = append(result, current+value[lastPos:pos])
				current = ""
				lastPos = pos + 1
			} else {
				current += value[lastPos : pos-1]
				lastPos = pos
			}
		}
		isEscaped = ch == '\\'
		pos++
		if pos < maximum {
			ch = value[pos]
		} else {
			ch = 0
		}
	}
	result = append(result, current+value[lastPos:])
	return result
}

func mdRuleTable(state *mdBlockState, startLine, endLine int, silent bool) bool {
	var tbodyLines []int
	if startLine+2 > endLine {
		return false
	}
	nextLine := startLine + 1
	if state.sCount[nextLine] < state.blkIndent {
		return false
	}
	if state.isCodeBlock(nextLine) {
		return false
	}
	pos := state.bMarks[nextLine] + state.tShift[nextLine]
	if pos >= state.eMarks[nextLine] {
		return false
	}
	firstCh := state.src[pos]
	pos++
	if firstCh != '|' && firstCh != '-' && firstCh != ':' {
		return false
	}
	if pos >= state.eMarks[nextLine] {
		return false
	}
	secondCh := state.src[pos]
	pos++
	if secondCh != '|' && secondCh != '-' && secondCh != ':' && !mdIsStrSpace(secondCh) {
		return false
	}
	if firstCh == '-' && mdIsStrSpace(secondCh) {
		return false
	}
	for pos < state.eMarks[nextLine] {
		ch := state.src[pos]
		if ch != '|' && ch != '-' && ch != ':' && !mdIsStrSpace(ch) {
			return false
		}
		pos++
	}
	lineText := mdTableGetLine(state, startLine+1)
	columns := strings.Split(lineText, "|")
	aligns := make([]string, 0, len(columns))
	for index, column := range columns {
		trimmed := mdTrim(column)
		if trimmed == "" {
			if index == 0 || index == len(columns)-1 {
				continue
			}
			return false
		}
		if !mdTableHeaderLineRe.MatchString(trimmed) {
			return false
		}
		last := trimmed[len(trimmed)-1]
		first := trimmed[0]
		if last == ':' {
			if first == ':' {
				aligns = append(aligns, "center")
			} else {
				aligns = append(aligns, "right")
			}
		} else if first == ':' {
			aligns = append(aligns, "left")
		} else {
			aligns = append(aligns, "")
		}
	}
	lineText = mdTrim(mdTableGetLine(state, startLine))
	if !strings.Contains(lineText, "|") {
		return false
	}
	if state.isCodeBlock(startLine) {
		return false
	}
	columns = mdEscapedSplit(lineText)
	if len(columns) > 0 && columns[0] == "" {
		columns = columns[1:]
	}
	if len(columns) > 0 && columns[len(columns)-1] == "" {
		columns = columns[:len(columns)-1]
	}
	columnCount := len(columns)
	if columnCount == 0 || columnCount != len(aligns) {
		return false
	}
	if silent {
		return true
	}
	oldParentType := state.parentType
	state.parentType = "table"
	terminatorRules := mdBlockGetRules("blockquote")

	tableToken := state.push("table_open", "table", 1)
	tableLines := []int{startLine, 0}
	tableToken.Map = tableLines

	theadToken := state.push("thead_open", "thead", 1)
	theadToken.Map = []int{startLine, startLine + 1}

	trToken := state.push("tr_open", "tr", 1)
	trToken.Map = []int{startLine, startLine + 1}

	for index := range columns {
		thToken := state.push("th_open", "th", 1)
		if aligns[index] != "" {
			thToken.Attrs = map[string]any{"style": "text-align:" + aligns[index]}
		}
		inline := state.push("inline", "", 0)
		inline.Map = []int{startLine, startLine + 1}
		inline.Content = mdTrim(columns[index])
		inline.Children = []*MarkdownToken{}
		state.push("th_close", "th", -1)
	}
	state.push("tr_close", "tr", -1)
	state.push("thead_close", "thead", -1)

	autocompletedCells := 0
	nextLine = startLine + 2
	for nextLine < endLine {
		if state.sCount[nextLine] < state.blkIndent {
			break
		}
		terminate := false
		for _, rule := range terminatorRules {
			if rule(state, nextLine, endLine, true) {
				terminate = true
				break
			}
		}
		if terminate {
			break
		}
		lineText = mdTrim(mdTableGetLine(state, nextLine))
		if lineText == "" {
			break
		}
		if state.isCodeBlock(nextLine) {
			break
		}
		columns = mdEscapedSplit(lineText)
		if len(columns) > 0 && columns[0] == "" {
			columns = columns[1:]
		}
		if len(columns) > 0 && columns[len(columns)-1] == "" {
			columns = columns[:len(columns)-1]
		}
		autocompletedCells += columnCount - len(columns)
		if autocompletedCells > mdMaxAutocompletedCells {
			break
		}
		if nextLine == startLine+2 {
			tbodyToken := state.push("tbody_open", "tbody", 1)
			tbodyLines = []int{startLine + 2, 0}
			tbodyToken.Map = tbodyLines
		}
		rowToken := state.push("tr_open", "tr", 1)
		rowToken.Map = []int{nextLine, nextLine + 1}
		for index := 0; index < columnCount; index++ {
			tdToken := state.push("td_open", "td", 1)
			if aligns[index] != "" {
				tdToken.Attrs = map[string]any{"style": "text-align:" + aligns[index]}
			}
			inline := state.push("inline", "", 0)
			inline.Map = []int{nextLine, nextLine + 1}
			if index < len(columns) && columns[index] != "" {
				inline.Content = mdTrim(columns[index])
			} else {
				inline.Content = ""
			}
			inline.Children = []*MarkdownToken{}
			state.push("td_close", "td", -1)
		}
		state.push("tr_close", "tr", -1)
		nextLine++
	}
	if tbodyLines != nil {
		state.push("tbody_close", "tbody", -1)
		tbodyLines[1] = nextLine
	}
	state.push("table_close", "table", -1)
	tableLines[1] = nextLine
	state.parentType = oldParentType
	state.line = nextLine
	return true
}

// ---------------------------------------------------------------------------
// Top-level source parsing (normalize, block, inline, text_join)
// ---------------------------------------------------------------------------

func mdParseSource(src string) ([]*MarkdownToken, *mdEnv) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.ReplaceAll(src, "\x00", "\uFFFD")
	env := &mdEnv{}
	if src == "" {
		return []*MarkdownToken{}, env
	}
	tokens := make([]*MarkdownToken, 0, 16)
	state := newMDBlockState(src, env, tokens)
	mdBlockTokenize(state, state.line, state.lineMax)
	tokens = state.tokens
	for _, token := range tokens {
		if token.Type == "inline" {
			if token.Children == nil {
				token.Children = []*MarkdownToken{}
			}
			token.Children = mdInlineParse(token.Content, env, token.Children)
		}
	}
	mdTextJoin(tokens)
	return tokens, env
}

// mdTextJoin mirrors rules_core.text_join: converts text_special to text and
// joins adjacent text tokens, including inside image children.
func mdTextJoin(tokens []*MarkdownToken) {
	for _, token := range tokens {
		if token.Type != "inline" {
			continue
		}
		for _, child := range token.Children {
			if len(child.Children) > 0 {
				child.Children = mdJoinTextTokens(child.Children)
			}
		}
		token.Children = mdJoinTextTokens(token.Children)
	}
}

func mdJoinTextTokens(tokens []*MarkdownToken) []*MarkdownToken {
	newTokens := make([]*MarkdownToken, 0, len(tokens))
	index := 0
	for index < len(tokens) {
		token := tokens[index]
		if token.Type == "text_special" {
			token.Type = "text"
		}
		if token.Type == "text" && len(newTokens) > 0 && newTokens[len(newTokens)-1].Type == "text" {
			parts := []string{newTokens[len(newTokens)-1].Content, token.Content}
			index++
			for index < len(tokens) {
				next := tokens[index]
				if next.Type == "text_special" {
					next.Type = "text"
				}
				if next.Type != "text" {
					break
				}
				parts = append(parts, next.Content)
				index++
			}
			newTokens[len(newTokens)-1].Content = strings.Join(parts, "")
		} else {
			newTokens = append(newTokens, token)
			index++
		}
	}
	return newTokens
}

// ---------------------------------------------------------------------------
// Inline state and rules
// ---------------------------------------------------------------------------

type mdDelimiter struct {
	Marker rune
	Length int
	Token  int
	End    int
	Open   bool
	Close  bool
}

type mdDelimiterList struct {
	items []*mdDelimiter
}

type mdTokenMeta struct {
	delimiters *mdDelimiterList
}

type mdInlineState struct {
	src        []rune
	env        *mdEnv
	tokens     []*MarkdownToken
	tokensMeta []*mdTokenMeta

	pos          int
	posMax       int
	level        int
	pending      []rune
	pendingLevel int
	cache        map[int]int

	delimiters     *mdDelimiterList
	prevDelimiters []*mdDelimiterList

	backticks        map[int]int
	backticksScanned bool
	linkLevel        int
}

func (s *mdInlineState) appendPending(runes ...rune) {
	s.pending = append(s.pending, runes...)
}

func (s *mdInlineState) pushPending() *MarkdownToken {
	token := mdNewToken("text", "", 0)
	token.Content = string(s.pending)
	token.Level = s.pendingLevel
	s.tokens = append(s.tokens, token)
	s.tokensMeta = append(s.tokensMeta, nil)
	s.pending = s.pending[:0]
	return token
}

func (s *mdInlineState) push(tokenType, tag string, nesting int) *MarkdownToken {
	if len(s.pending) > 0 {
		s.pushPending()
	}
	token := mdNewToken(tokenType, tag, nesting)
	var meta *mdTokenMeta
	if nesting < 0 {
		s.level--
		if len(s.prevDelimiters) > 0 {
			s.delimiters = s.prevDelimiters[len(s.prevDelimiters)-1]
			s.prevDelimiters = s.prevDelimiters[:len(s.prevDelimiters)-1]
		}
	}
	token.Level = s.level
	if nesting > 0 {
		s.level++
		s.prevDelimiters = append(s.prevDelimiters, s.delimiters)
		s.delimiters = &mdDelimiterList{}
		meta = &mdTokenMeta{delimiters: s.delimiters}
	}
	s.pendingLevel = s.level
	s.tokens = append(s.tokens, token)
	s.tokensMeta = append(s.tokensMeta, meta)
	return token
}

func (s *mdInlineState) scanDelims(start int, canSplitWord bool) (bool, bool, int) {
	pos := start
	maximum := s.posMax
	marker := s.src[start]
	lastChar := rune(' ')
	if start > 0 {
		lastChar = s.src[start-1]
	}
	for pos < maximum && s.src[pos] == marker {
		pos++
	}
	count := pos - start
	nextChar := rune(' ')
	if pos < maximum {
		nextChar = s.src[pos]
	}
	isLastPunct := mdIsMdAsciiPunct(lastChar) || mdIsPunctRune(lastChar)
	isNextPunct := mdIsMdAsciiPunct(nextChar) || mdIsPunctRune(nextChar)
	isLastWhite := mdIsWhiteSpaceRune(lastChar)
	isNextWhite := mdIsWhiteSpaceRune(nextChar)

	leftFlanking := !(isNextWhite || (isNextPunct && !(isLastWhite || isLastPunct)))
	rightFlanking := !(isLastWhite || (isLastPunct && !(isNextWhite || isNextPunct)))
	canOpen := leftFlanking && (canSplitWord || !rightFlanking || isLastPunct)
	canClose := rightFlanking && (canSplitWord || !leftFlanking || isNextPunct)
	return canOpen, canClose, count
}

type mdInlineRuleFunc func(state *mdInlineState, silent bool) bool

var mdInlineRules []mdInlineRuleFunc

func init() {
	mdInlineRules = []mdInlineRuleFunc{
		mdInlineRuleText,
		mdInlineRuleNewline,
		mdInlineRuleEscape,
		mdInlineRuleBackticks,
		mdInlineRuleStrikethrough,
		mdInlineRuleEmphasis,
		mdInlineRuleLink,
		mdInlineRuleImage,
		mdInlineRuleAutolink,
		mdInlineRuleHTMLInline,
		mdInlineRuleEntity,
	}
}

type mdInlineRule2Func func(state *mdInlineState)

var mdInlineRules2 = []mdInlineRule2Func{
	mdInlineLinkPairs,
	mdInlineStrikethroughPostProcess,
	mdInlineEmphasisPostProcess,
	mdFragmentsJoin,
}

func mdInlineParse(src string, env *mdEnv, out []*MarkdownToken) []*MarkdownToken {
	runes := []rune(src)
	state := &mdInlineState{
		src:        runes,
		env:        env,
		tokens:     out,
		tokensMeta: make([]*mdTokenMeta, len(out)),
		posMax:     len(runes),
		cache:      map[int]int{},
		delimiters: &mdDelimiterList{},
		backticks:  map[int]int{},
	}
	mdInlineTokenize(state)
	for _, rule := range mdInlineRules2 {
		rule(state)
	}
	return state.tokens
}

func mdInlineSkipToken(state *mdInlineState) {
	ok := false
	pos := state.pos
	if end, cached := state.cache[pos]; cached {
		state.pos = end
		return
	}
	if state.level < 20 {
		for _, rule := range mdInlineRules {
			state.level++
			ok = rule(state, true)
			state.level--
			if ok {
				if state.pos <= pos {
					panic("rich: markdown inline rule didn't increment state.pos")
				}
				break
			}
		}
	} else {
		state.pos = state.posMax
	}
	if !ok {
		state.pos++
	}
	state.cache[pos] = state.pos
}

func mdInlineTokenize(state *mdInlineState) {
	end := state.posMax
	for state.pos < end {
		pos := state.pos
		ok := false
		if state.level < 20 {
			for _, rule := range mdInlineRules {
				ok = rule(state, false)
				if ok {
					if state.pos <= pos {
						panic("rich: markdown inline rule didn't increment state.pos")
					}
					break
				}
			}
		}
		if ok {
			if state.pos >= end {
				break
			}
			continue
		}
		state.appendPending(state.src[state.pos])
		state.pos++
	}
	if len(state.pending) > 0 {
		state.pushPending()
	}
}

var mdInlineTerminators = map[rune]bool{
	'\n': true, '!': true, '#': true, '$': true, '%': true, '&': true, '*': true,
	'+': true, '-': true, ':': true, '<': true, '=': true, '>': true, '@': true,
	'[': true, '\\': true, ']': true, '^': true, '_': true, '`': true, '{': true,
	'}': true, '~': true,
}

func mdInlineRuleText(state *mdInlineState, silent bool) bool {
	pos := state.pos
	posMax := state.posMax
	for pos < posMax && !mdInlineTerminators[state.src[pos]] {
		pos++
	}
	if pos == state.pos {
		return false
	}
	if !silent {
		state.appendPending(state.src[state.pos:pos]...)
	}
	state.pos = pos
	return true
}

func mdInlineRuleNewline(state *mdInlineState, silent bool) bool {
	pos := state.pos
	if state.src[pos] != '\n' {
		return false
	}
	pmax := len(state.pending) - 1
	maximum := state.posMax
	if !silent {
		if pmax >= 0 && state.pending[pmax] == ' ' {
			if pmax >= 1 && state.pending[pmax-1] == ' ' {
				ws := pmax - 1
				for ws >= 1 && state.pending[ws-1] == ' ' {
					ws--
				}
				state.pending = state.pending[:ws]
				state.push("hardbreak", "br", 0)
			} else {
				state.pending = state.pending[:pmax]
				state.push("softbreak", "br", 0)
			}
		} else {
			state.push("softbreak", "br", 0)
		}
	}
	pos++
	for pos < maximum && mdIsStrSpaceRune(state.src[pos]) {
		pos++
	}
	state.pos = pos
	return true
}

func mdIsStrSpaceRune(r rune) bool {
	return r == ' ' || r == '\t'
}

const mdEscapedChars = `!"#$%&'()*+,-./:;<=>?@[\]^_` + "`" + `{|}~`

func mdInlineRuleEscape(state *mdInlineState, silent bool) bool {
	pos := state.pos
	maximum := state.posMax
	if state.src[pos] != '\\' {
		return false
	}
	pos++
	if pos >= maximum {
		return false
	}
	ch1 := state.src[pos]
	if ch1 == '\n' {
		if !silent {
			state.push("hardbreak", "br", 0)
		}
		pos++
		for pos < maximum {
			if !mdIsStrSpaceRune(state.src[pos]) {
				break
			}
			pos++
		}
		state.pos = pos
		return true
	}
	escapedStr := string(ch1)
	origStr := "\\" + escapedStr
	if !silent {
		token := state.push("text_special", "", 0)
		if strings.ContainsRune(mdEscapedChars, ch1) {
			token.Content = escapedStr
		} else {
			token.Content = origStr
		}
		token.Markup = origStr
		token.Info = "escape"
	}
	state.pos = pos + 1
	return true
}

func mdBuildLastRuns(src []rune) map[int]int {
	lastRuns := map[int]int{}
	pos := 0
	for pos < len(src) {
		start := -1
		for index := pos; index < len(src); index++ {
			if src[index] == '`' {
				start = index
				break
			}
		}
		if start < 0 {
			break
		}
		pos = start + 1
		for pos < len(src) && src[pos] == '`' {
			pos++
		}
		lastRuns[pos-start] = start
	}
	return lastRuns
}

func mdInlineRuleBackticks(state *mdInlineState, silent bool) bool {
	start := state.pos
	if state.src[start] != '`' {
		return false
	}
	maximum := state.posMax
	pos := start + 1
	for pos < maximum && state.src[pos] == '`' {
		pos++
	}
	marker := state.src[start:pos]
	openerLength := len(marker)
	if !state.backticksScanned {
		state.backticks = mdBuildLastRuns(state.src)
		state.backticksScanned = true
	}
	if last, ok := state.backticks[openerLength]; ok && last >= pos {
		matchEnd := pos
		for {
			matchStart := -1
			for index := matchEnd; index < len(state.src); index++ {
				if state.src[index] == '`' {
					matchStart = index
					break
				}
			}
			if matchStart < 0 || matchStart >= maximum {
				break
			}
			matchEnd = matchStart + 1
			for matchEnd < len(state.src) && state.src[matchEnd] == '`' {
				matchEnd++
			}
			if matchEnd > maximum {
				break
			}
			if matchEnd-matchStart == openerLength {
				if !silent {
					token := state.push("code_inline", "code", 0)
					token.Markup = string(marker)
					content := strings.ReplaceAll(string(state.src[pos:matchStart]), "\n", " ")
					if strings.HasPrefix(content, " ") && strings.HasSuffix(content, " ") && strings.Trim(content, " ") != "" {
						content = content[1 : len(content)-1]
					}
					token.Content = content
				}
				state.pos = matchEnd
				return true
			}
		}
	}
	if !silent {
		state.appendPending(marker...)
	}
	state.pos = pos
	return true
}

func mdInlineRuleStrikethrough(state *mdInlineState, silent bool) bool {
	start := state.pos
	ch := state.src[start]
	if silent {
		return false
	}
	if ch != '~' {
		return false
	}
	canOpen, canClose, scannedLength := state.scanDelims(state.pos, true)
	length := scannedLength
	if length < 2 {
		return false
	}
	if length%2 == 1 {
		token := state.push("text", "", 0)
		token.Content = string(ch)
		length--
	}
	for i := 0; i < length; i += 2 {
		token := state.push("text", "", 0)
		token.Content = string(ch) + string(ch)
		state.delimiters.items = append(state.delimiters.items, &mdDelimiter{
			Marker: ch,
			Length: 0,
			Token:  len(state.tokens) - 1,
			End:    -1,
			Open:   canOpen,
			Close:  canClose,
		})
	}
	state.pos += scannedLength
	return true
}

func mdInlineRuleEmphasis(state *mdInlineState, silent bool) bool {
	start := state.pos
	marker := state.src[start]
	if silent {
		return false
	}
	if marker != '_' && marker != '*' {
		return false
	}
	canOpen, canClose, length := state.scanDelims(state.pos, marker == '*')
	for i := 0; i < length; i++ {
		token := state.push("text", "", 0)
		token.Content = string(marker)
		state.delimiters.items = append(state.delimiters.items, &mdDelimiter{
			Marker: marker,
			Length: length,
			Token:  len(state.tokens) - 1,
			End:    -1,
			Open:   canOpen,
			Close:  canClose,
		})
	}
	state.pos += length
	return true
}

func mdParseLinkLabel(state *mdInlineState, start int, disableNested bool) int {
	labelEnd := -1
	oldPos := state.pos
	found := false
	state.pos = start + 1
	level := 1
	for state.pos < state.posMax {
		marker := state.src[state.pos]
		if marker == ']' {
			level--
			if level == 0 {
				found = true
				break
			}
		}
		prevPos := state.pos
		mdInlineSkipToken(state)
		if marker == '[' {
			if prevPos == state.pos-1 {
				level++
			} else if disableNested {
				state.pos = oldPos
				return -1
			}
		}
	}
	if found {
		labelEnd = state.pos
	}
	state.pos = oldPos
	return labelEnd
}

func mdInlineSkipLinkSpace(state *mdInlineState, pos int) int {
	maximum := state.posMax
	for pos < maximum {
		ch := state.src[pos]
		if ch != ' ' && ch != '\t' && ch != '\n' {
			break
		}
		pos++
	}
	return pos
}

func mdInlineRuleLink(state *mdInlineState, silent bool) bool {
	href := ""
	title := ""
	label := ""
	oldPos := state.pos
	maximum := state.posMax
	start := state.pos
	parseReference := true

	if state.src[state.pos] != '[' {
		return false
	}
	labelStart := state.pos + 1
	labelEnd := mdParseLinkLabel(state, state.pos, true)
	if labelEnd < 0 {
		return false
	}
	pos := labelEnd + 1
	if pos < maximum && state.src[pos] == '(' {
		parseReference = false
		pos = mdInlineSkipLinkSpace(state, pos+1)
		if pos >= maximum {
			return false
		}
		start = pos
		res := mdParseLinkDestinationRunes(state.src, pos, state.posMax)
		if res.OK {
			href = mdNormalizeLink(res.Str)
			if mdValidateLink(href) {
				pos = res.Pos
			} else {
				href = ""
			}
			start = pos
			pos = mdInlineSkipLinkSpace(state, pos)
			titleRes := mdParseLinkTitleRunes(state.src, pos, state.posMax, nil)
			if pos < maximum && start != pos && titleRes.OK {
				title = titleRes.Str
				pos = titleRes.Pos
				pos = mdInlineSkipLinkSpace(state, pos)
			}
		}
		if pos >= maximum || state.src[pos] != ')' {
			parseReference = true
		}
		pos++
	}
	if parseReference {
		if state.env.references == nil {
			return false
		}
		if pos < maximum && state.src[pos] == '[' {
			start = pos + 1
			pos = mdParseLinkLabel(state, pos, false)
			if pos >= 0 {
				label = string(state.src[start:pos])
				pos++
			} else {
				pos = labelEnd + 1
			}
		} else {
			pos = labelEnd + 1
		}
		if label == "" {
			label = string(state.src[labelStart:labelEnd])
		}
		label = mdNormalizeReference(label)
		ref, ok := state.env.references[label]
		if !ok {
			state.pos = oldPos
			return false
		}
		href = ref.Href
		title = ref.Title
	}
	if !silent {
		state.pos = labelStart
		state.posMax = labelEnd
		token := state.push("link_open", "a", 1)
		token.Attrs = map[string]any{"href": href}
		if title != "" {
			token.AttrSet("title", title)
		}
		state.linkLevel++
		mdInlineTokenize(state)
		state.linkLevel--
		state.push("link_close", "a", -1)
	}
	state.pos = pos
	state.posMax = maximum
	return true
}

func mdInlineRuleImage(state *mdInlineState, silent bool) bool {
	label := ""
	href := ""
	title := ""
	oldPos := state.pos
	maximum := state.posMax
	if state.src[state.pos] != '!' {
		return false
	}
	if state.pos+1 < state.posMax && state.src[state.pos+1] != '[' {
		return false
	}
	labelStart := state.pos + 2
	labelEnd := mdParseLinkLabel(state, state.pos+1, false)
	if labelEnd < 0 {
		return false
	}
	pos := labelEnd + 1
	if pos < maximum && state.src[pos] == '(' {
		pos = mdInlineSkipLinkSpace(state, pos+1)
		if pos >= maximum {
			return false
		}
		res := mdParseLinkDestinationRunes(state.src, pos, state.posMax)
		if res.OK {
			href = mdNormalizeLink(res.Str)
			if mdValidateLink(href) {
				pos = res.Pos
			} else {
				href = ""
			}
		}
		start := pos
		pos = mdInlineSkipLinkSpace(state, pos)
		titleRes := mdParseLinkTitleRunes(state.src, pos, state.posMax, nil)
		if pos < maximum && start != pos && titleRes.OK {
			title = titleRes.Str
			pos = titleRes.Pos
			pos = mdInlineSkipLinkSpace(state, pos)
		}
		if pos >= maximum || state.src[pos] != ')' {
			state.pos = oldPos
			return false
		}
		pos++
	} else {
		if state.env.references == nil {
			return false
		}
		if pos < maximum && state.src[pos] == '[' {
			start := pos + 1
			pos = mdParseLinkLabel(state, pos, false)
			if pos >= 0 {
				label = string(state.src[start:pos])
				pos++
			} else {
				pos = labelEnd + 1
			}
		} else {
			pos = labelEnd + 1
		}
		if label == "" {
			label = string(state.src[labelStart:labelEnd])
		}
		label = mdNormalizeReference(label)
		ref, ok := state.env.references[label]
		if !ok {
			state.pos = oldPos
			return false
		}
		href = ref.Href
		title = ref.Title
	}
	if !silent {
		content := string(state.src[labelStart:labelEnd])
		children := mdInlineParse(content, state.env, nil)
		token := state.push("image", "img", 0)
		token.Attrs = map[string]any{"src": href, "alt": ""}
		if len(children) > 0 {
			token.Children = children
		}
		token.Content = content
		if title != "" {
			token.AttrSet("title", title)
		}
	}
	state.pos = pos
	state.posMax = maximum
	return true
}

var (
	mdEmailRe    = regexp.MustCompile(`^([a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*)$`)
	mdAutolinkRe = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.\-]{1,31}):([^<>\x00-\x20]*)$`)
)

func mdInlineRuleAutolink(state *mdInlineState, silent bool) bool {
	pos := state.pos
	if state.src[pos] != '<' {
		return false
	}
	start := state.pos
	maximum := state.posMax
	for {
		pos++
		if pos >= maximum {
			return false
		}
		ch := state.src[pos]
		if ch == '<' {
			return false
		}
		if ch == '>' {
			break
		}
	}
	url := string(state.src[start+1 : pos])
	runeLength := pos - start - 1
	if mdAutolinkRe.MatchString(url) {
		fullURL := mdNormalizeLink(url)
		if !mdValidateLink(fullURL) {
			return false
		}
		if !silent {
			token := state.push("link_open", "a", 1)
			token.Attrs = map[string]any{"href": fullURL}
			token.Markup = "autolink"
			token.Info = "auto"
			text := state.push("text", "", 0)
			text.Content = mdNormalizeLinkText(url)
			closeToken := state.push("link_close", "a", -1)
			closeToken.Markup = "autolink"
			closeToken.Info = "auto"
		}
		state.pos += runeLength + 2
		return true
	}
	if mdEmailRe.MatchString(url) {
		fullURL := mdNormalizeLink("mailto:" + url)
		if !mdValidateLink(fullURL) {
			return false
		}
		if !silent {
			token := state.push("link_open", "a", 1)
			token.Attrs = map[string]any{"href": fullURL}
			token.Markup = "autolink"
			token.Info = "auto"
			text := state.push("text", "", 0)
			text.Content = mdNormalizeLinkText(url)
			closeToken := state.push("link_close", "a", -1)
			closeToken.Markup = "autolink"
			closeToken.Info = "auto"
		}
		state.pos += runeLength + 2
		return true
	}
	return false
}

var (
	mdHTMLTagStartRe = regexp.MustCompile(`^(?:` + mdHTMLOpenTag + `|` + mdHTMLCloseTag + `|` + mdHTMLComment + `|` + mdHTMLProcessing + `|` + mdHTMLDeclaration + `|` + mdHTMLCdata + `)`)
	mdLinkOpenRe     = regexp.MustCompile(`(?i)^<a[>\s]`)
	mdLinkCloseRe    = regexp.MustCompile(`(?i)^</a\s*>`)
)

func mdIsASCIILetter(r rune) bool {
	lower := r | 0x20
	return lower >= 'a' && lower <= 'z'
}

func mdInlineRuleHTMLInline(state *mdInlineState, silent bool) bool {
	pos := state.pos
	maximum := state.posMax
	if state.src[pos] != '<' || pos+2 >= maximum {
		return false
	}
	ch := state.src[pos+1]
	if ch != '!' && ch != '?' && ch != '/' && !mdIsASCIILetter(ch) {
		return false
	}
	rest := string(state.src[pos:])
	match := mdHTMLTagStartRe.FindString(rest)
	if match == "" {
		return false
	}
	if !silent {
		token := state.push("html_inline", "", 0)
		token.Content = match
		if mdLinkOpenRe.MatchString(match) {
			state.linkLevel++
		}
		if mdLinkCloseRe.MatchString(match) {
			state.linkLevel--
		}
	}
	state.pos += utf8RuneCount(match)
	return true
}

func utf8RuneCount(value string) int {
	count := 0
	for range value {
		count++
	}
	return count
}

var (
	mdEntityDigitalRe = regexp.MustCompile(`(?i)^&#(x[a-f0-9]{1,6}|[0-9]{1,7});`)
	mdEntityNamedRe   = regexp.MustCompile(`(?i)^&([a-z][a-z0-9]{1,31});`)
)

func mdInlineRuleEntity(state *mdInlineState, silent bool) bool {
	pos := state.pos
	maximum := state.posMax
	if state.src[pos] != '&' {
		return false
	}
	if pos+1 >= maximum {
		return false
	}
	if state.src[pos+1] == '#' {
		rest := string(state.src[pos:])
		match := mdEntityDigitalRe.FindStringSubmatch(rest)
		if match == nil {
			return false
		}
		if !silent {
			group := match[1]
			var code int64
			if group[0] == 'x' || group[0] == 'X' {
				code, _ = strconv.ParseInt(group[1:], 16, 64)
			} else {
				code, _ = strconv.ParseInt(group, 10, 64)
			}
			token := state.push("text_special", "", 0)
			if mdIsValidEntityCode(int(code)) {
				token.Content = string(rune(code))
			} else {
				token.Content = "\uFFFD"
			}
			token.Markup = match[0]
			token.Info = "entity"
		}
		state.pos += utf8RuneCount(match[0])
		return true
	}
	rest := string(state.src[pos:])
	match := mdEntityNamedRe.FindStringSubmatch(rest)
	if match != nil {
		name := match[1]
		decoded := html.UnescapeString("&" + name + ";")
		if decoded != "&"+name+";" {
			if !silent {
				token := state.push("text_special", "", 0)
				token.Content = decoded
				token.Markup = match[0]
				token.Info = "entity"
			}
			state.pos += utf8RuneCount(match[0])
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Inline post-processing (balance_pairs, strikethrough, emphasis, join)
// ---------------------------------------------------------------------------

func mdProcessDelimiters(state *mdInlineState, delimiters []*mdDelimiter) {
	if len(delimiters) == 0 {
		return
	}
	openersBottom := map[rune][6]int{}
	maximum := len(delimiters)
	headerIdx := 0
	lastTokenIdx := -2
	jumps := make([]int, 0, maximum)
	closerIdx := 0
	for closerIdx < maximum {
		closer := delimiters[closerIdx]
		jumps = append(jumps, 0)
		if delimiters[headerIdx].Marker != closer.Marker || lastTokenIdx != closer.Token-1 {
			headerIdx = closerIdx
		}
		lastTokenIdx = closer.Token
		if !closer.Close {
			closerIdx++
			continue
		}
		bounds, ok := openersBottom[closer.Marker]
		if !ok {
			bounds = [6]int{-1, -1, -1, -1, -1, -1}
			openersBottom[closer.Marker] = bounds
		}
		index := closer.Length % 3
		if closer.Open {
			index += 3
		}
		minOpenerIdx := bounds[index]
		openerIdx := headerIdx - jumps[headerIdx] - 1
		newMinOpenerIdx := openerIdx
		for openerIdx > minOpenerIdx {
			opener := delimiters[openerIdx]
			if opener.Marker != closer.Marker {
				openerIdx -= jumps[openerIdx] + 1
				continue
			}
			if opener.Open && opener.End < 0 {
				isOddMatch := false
				if (opener.Close || closer.Open) && (opener.Length+closer.Length)%3 == 0 && (opener.Length%3 != 0 || closer.Length%3 != 0) {
					isOddMatch = true
				}
				if !isOddMatch {
					lastJump := 0
					if openerIdx > 0 && !delimiters[openerIdx-1].Open {
						lastJump = jumps[openerIdx-1] + 1
					}
					jumps[closerIdx] = closerIdx - openerIdx + lastJump
					jumps[openerIdx] = lastJump
					closer.Open = false
					opener.End = closerIdx
					opener.Close = false
					newMinOpenerIdx = -1
					lastTokenIdx = -2
					break
				}
			}
			openerIdx -= jumps[openerIdx] + 1
		}
		if newMinOpenerIdx != -1 {
			index = closer.Length % 3
			if closer.Open {
				index += 3
			}
			bounds = openersBottom[closer.Marker]
			bounds[index] = newMinOpenerIdx
			openersBottom[closer.Marker] = bounds
		}
		closerIdx++
	}
}

func mdInlineLinkPairs(state *mdInlineState) {
	maximum := len(state.tokensMeta)
	mdProcessDelimiters(state, state.delimiters.items)
	for curr := 0; curr < maximum; curr++ {
		meta := state.tokensMeta[curr]
		if meta != nil && meta.delimiters != nil {
			mdProcessDelimiters(state, meta.delimiters.items)
		}
	}
}

func mdStrikethroughPostProcessDelimiters(state *mdInlineState, delimiters []*mdDelimiter) {
	loneMarkers := make([]int, 0)
	maximum := len(delimiters)
	for i := 0; i < maximum; i++ {
		startDelim := delimiters[i]
		if startDelim.Marker != '~' {
			continue
		}
		if startDelim.End == -1 {
			continue
		}
		endDelim := delimiters[startDelim.End]
		markup := state.tokens[startDelim.Token].Content
		token := state.tokens[startDelim.Token]
		token.Type = "s_open"
		token.Tag = "s"
		token.Nesting = 1
		token.Markup = markup
		token.Content = ""
		token = state.tokens[endDelim.Token]
		token.Type = "s_close"
		token.Tag = "s"
		token.Nesting = -1
		token.Markup = markup
		token.Content = ""
		if state.tokens[endDelim.Token-1].Type == "text" && state.tokens[endDelim.Token-1].Content == "~" {
			loneMarkers = append(loneMarkers, endDelim.Token-1)
		}
	}
	for len(loneMarkers) > 0 {
		i := loneMarkers[len(loneMarkers)-1]
		loneMarkers = loneMarkers[:len(loneMarkers)-1]
		j := i + 1
		for j < len(state.tokens) && state.tokens[j].Type == "s_close" {
			j++
		}
		j--
		if i != j {
			state.tokens[i], state.tokens[j] = state.tokens[j], state.tokens[i]
		}
	}
}

func mdInlineStrikethroughPostProcess(state *mdInlineState) {
	maximum := len(state.tokensMeta)
	mdStrikethroughPostProcessDelimiters(state, state.delimiters.items)
	for curr := 0; curr < maximum; curr++ {
		meta := state.tokensMeta[curr]
		if meta != nil && meta.delimiters != nil {
			mdStrikethroughPostProcessDelimiters(state, meta.delimiters.items)
		}
	}
}

func mdEmphasisPostProcessDelimiters(state *mdInlineState, delimiters []*mdDelimiter) {
	i := len(delimiters) - 1
	for i >= 0 {
		startDelim := delimiters[i]
		if startDelim.Marker != '_' && startDelim.Marker != '*' {
			i--
			continue
		}
		if startDelim.End == -1 {
			i--
			continue
		}
		endDelim := delimiters[startDelim.End]
		isStrong := i > 0 &&
			delimiters[i-1].End == startDelim.End+1 &&
			delimiters[i-1].Marker == startDelim.Marker &&
			delimiters[i-1].Token == startDelim.Token-1 &&
			delimiters[startDelim.End+1].Token == endDelim.Token+1
		ch := string(startDelim.Marker)
		token := state.tokens[startDelim.Token]
		if isStrong {
			token.Type = "strong_open"
			token.Tag = "strong"
			token.Nesting = 1
			token.Markup = ch + ch
		} else {
			token.Type = "em_open"
			token.Tag = "em"
			token.Nesting = 1
			token.Markup = ch
		}
		token.Content = ""
		token = state.tokens[endDelim.Token]
		if isStrong {
			token.Type = "strong_close"
			token.Tag = "strong"
			token.Nesting = -1
			token.Markup = ch + ch
		} else {
			token.Type = "em_close"
			token.Tag = "em"
			token.Nesting = -1
			token.Markup = ch
		}
		token.Content = ""
		if isStrong {
			state.tokens[delimiters[i-1].Token].Content = ""
			state.tokens[delimiters[startDelim.End+1].Token].Content = ""
			i--
		}
		i--
	}
}

func mdInlineEmphasisPostProcess(state *mdInlineState) {
	maximum := len(state.tokensMeta)
	mdEmphasisPostProcessDelimiters(state, state.delimiters.items)
	for curr := 0; curr < maximum; curr++ {
		meta := state.tokensMeta[curr]
		if meta != nil && meta.delimiters != nil {
			mdEmphasisPostProcessDelimiters(state, meta.delimiters.items)
		}
	}
}

func mdFragmentsJoin(state *mdInlineState) {
	level := 0
	maximum := len(state.tokens)
	curr := 0
	last := 0
	for curr < maximum {
		token := state.tokens[curr]
		if token.Nesting < 0 {
			level--
		}
		token.Level = level
		if token.Nesting > 0 {
			level++
		}
		if token.Type == "text" && curr+1 < maximum && state.tokens[curr+1].Type == "text" {
			parts := []string{token.Content}
			curr++
			for curr < maximum && state.tokens[curr].Type == "text" {
				parts = append(parts, state.tokens[curr].Content)
				curr++
			}
			merged := state.tokens[curr-1]
			merged.Content = strings.Join(parts, "")
			merged.Level = level
			state.tokens[last] = merged
			last++
			continue
		}
		if curr != last {
			state.tokens[last] = state.tokens[curr]
		}
		last++
		curr++
	}
	if curr != last {
		state.tokens = state.tokens[:last]
	}
}

// ---------------------------------------------------------------------------
// Markdown elements
// ---------------------------------------------------------------------------

// MarkdownElement is the interface implemented by markdown elements. It
// mirrors rich.markdown.MarkdownElement.
type MarkdownElement interface {
	Render(console *Console, options ConsoleOptions) []Segment
	NewLine() bool
	OnEnter(context *MarkdownContext)
	OnText(context *MarkdownContext, text any)
	OnLeave(context *MarkdownContext)
	OnChildClose(context *MarkdownContext, child MarkdownElement) bool
}

// MarkdownElementFactory creates a markdown element for a token.
type MarkdownElementFactory func(markdown *Markdown, token *MarkdownToken) MarkdownElement

// markdownElementBase provides the default methods of MarkdownElement.
type markdownElementBase struct{}

func (markdownElementBase) NewLine() bool                                       { return true }
func (markdownElementBase) OnEnter(*MarkdownContext)                            {}
func (markdownElementBase) OnText(*MarkdownContext, any)                        {}
func (markdownElementBase) OnLeave(*MarkdownContext)                            {}
func (markdownElementBase) OnChildClose(*MarkdownContext, MarkdownElement) bool { return true }
func (markdownElementBase) Render(*Console, ConsoleOptions) []Segment           { return nil }

// UnknownElement is an element with no rendering. It mirrors
// rich.markdown.UnknownElement.
type UnknownElement struct {
	markdownElementBase
}

// TextElement is the base for elements that render text. It mirrors
// rich.markdown.TextElement.
type TextElement struct {
	markdownElementBase
	// StyleName is the name of the style entered when the element is entered.
	StyleName string
	// Style is the combined style current when the element was entered.
	Style Style
	// Text is the text accumulated for the element.
	Text *Text
}

// OnEnter enters the element's style and creates its text.
func (t *TextElement) OnEnter(context *MarkdownContext) {
	t.Style = context.EnterStyle(t.StyleName)
	t.Text = NewText("", WithTextJustify(JustifyLeft))
}

// OnText appends a string (with the current style) or a [Text] to the element.
func (t *TextElement) OnText(context *MarkdownContext, text any) {
	if t.Text == nil {
		t.Text = NewText("", WithTextJustify(JustifyLeft))
	}
	switch value := text.(type) {
	case string:
		t.Text.Append(value, context.CurrentStyle())
	case *Text:
		if value != nil {
			t.Text.AppendText(value)
		}
	case Text:
		copied := value
		t.Text.AppendText(&copied)
	}
}

// OnLeave leaves the element's style.
func (t *TextElement) OnLeave(context *MarkdownContext) {
	context.LeaveStyle()
}

// Paragraph is a paragraph element. It mirrors rich.markdown.Paragraph.
type Paragraph struct {
	TextElement
	// Justify is the justification of the paragraph.
	Justify JustifyMethod
}

// NewParagraph creates a Paragraph with the given justification.
func NewParagraph(justify JustifyMethod) *Paragraph {
	paragraph := &Paragraph{Justify: justify}
	paragraph.StyleName = "markdown.paragraph"
	return paragraph
}

// Render implements [MarkdownElement].
func (p *Paragraph) Render(console *Console, options ConsoleOptions) []Segment {
	justify := p.Justify
	p.Text.SetJustify(&justify)
	return console.Render(p.Text, &options)
}

// HeadingFormat is the format of a heading. It mirrors
// rich.markdown.HeadingFormat.
type HeadingFormat struct {
	Justify JustifyMethod
	Style   string
}

// DefaultHeadingFormat returns a HeadingFormat with the Python defaults.
func DefaultHeadingFormat() HeadingFormat {
	return HeadingFormat{Justify: JustifyLeft, Style: ""}
}

// HeadingLevelAlign maps heading tags to their alignment. It mirrors
// Heading.LEVEL_ALIGN.
var HeadingLevelAlign = map[string]JustifyMethod{
	"h1": JustifyCenter,
	"h2": JustifyLeft,
	"h3": JustifyLeft,
	"h4": JustifyLeft,
	"h5": JustifyLeft,
	"h6": JustifyLeft,
}

// Heading is a heading element. It mirrors rich.markdown.Heading.
type Heading struct {
	TextElement
	// Tag is the heading tag: "h1" to "h6".
	Tag string
}

// NewHeading creates a Heading for the given tag.
func NewHeading(tag string) *Heading {
	heading := &Heading{Tag: tag}
	heading.StyleName = "markdown." + tag
	return heading
}

// OnEnter enters the heading style without storing the style on the element,
// matching rich.markdown.Heading.on_enter.
func (h *Heading) OnEnter(context *MarkdownContext) {
	h.Text = NewText("")
	context.EnterStyle(h.StyleName)
}

// Render implements [MarkdownElement].
func (h *Heading) Render(console *Console, options ConsoleOptions) []Segment {
	text := h.Text.Copy()
	justify, ok := HeadingLevelAlign[h.Tag]
	if !ok {
		justify = JustifyLeft
	}
	text.SetJustify(&justify)
	return console.Render(text, &options)
}

// CodeBlock is a code block with syntax highlighting. It mirrors
// rich.markdown.CodeBlock.
type CodeBlock struct {
	TextElement
	// LexerName is the Pygments lexer name of the code block.
	LexerName string
	// Theme is the syntax theme name.
	Theme string
}

// NewCodeBlock creates a CodeBlock.
func NewCodeBlock(lexerName, theme string) *CodeBlock {
	codeBlock := &CodeBlock{LexerName: lexerName, Theme: theme}
	codeBlock.StyleName = "markdown.code_block"
	return codeBlock
}

// Render implements [MarkdownElement].
func (c *CodeBlock) Render(console *Console, options ConsoleOptions) []Segment {
	code := strings.TrimRightFunc(c.Text.Plain(), unicode.IsSpace)
	syntax := NewSyntax(
		code,
		c.LexerName,
		WithSyntaxTheme(c.Theme),
		WithSyntaxWordWrap(true),
		WithSyntaxPadding(1),
	)
	return console.Render(syntax, &options)
}

// BlockQuote is a block quote element. It mirrors rich.markdown.BlockQuote.
type BlockQuote struct {
	TextElement
	// Elements holds the child elements of the quote.
	Elements *Renderables
}

// NewBlockQuote creates an empty BlockQuote.
func NewBlockQuote() *BlockQuote {
	blockQuote := &BlockQuote{Elements: NewRenderables()}
	blockQuote.StyleName = "markdown.block_quote"
	return blockQuote
}

// OnChildClose collects the child element instead of rendering it.
func (b *BlockQuote) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	b.Elements.Append(child)
	return false
}

// Render implements [MarkdownElement].
func (b *BlockQuote) Render(console *Console, options ConsoleOptions) []Segment {
	renderOptions := options.UpdateWidth(options.MaxWidth - 4)
	lines := console.RenderLines(b.Elements, &renderOptions, WithRenderLinesStyle(b.Style))
	style := b.Style
	newLine := SegmentLine()
	padding := Segment{Text: "▌ ", Style: &style}
	segments := make([]Segment, 0, len(lines)*6)
	for _, line := range lines {
		segments = append(segments, padding)
		segments = append(segments, line...)
		segments = append(segments, newLine)
	}
	return segments
}

// HorizontalRule is a horizontal rule element. It mirrors
// rich.markdown.HorizontalRule.
type HorizontalRule struct {
	markdownElementBase
}

// NewHorizontalRule creates a HorizontalRule.
func NewHorizontalRule() *HorizontalRule {
	return &HorizontalRule{}
}

// NewLine returns false: a horizontal rule does not force a blank line after
// itself.
func (HorizontalRule) NewLine() bool { return false }

// Render implements [MarkdownElement].
func (h *HorizontalRule) Render(console *Console, options ConsoleOptions) []Segment {
	style := console.GetStyle("markdown.hr", NullStyle())
	rule := NewRule(nil, WithRuleStyle(style), WithRuleCharacters("-"))
	segments := console.Render(rule, &options)
	segments = append(segments, console.Render(NewText(""), &options)...)
	return segments
}

// TableElement is the element for a markdown table. It mirrors
// rich.markdown.TableElement.
type TableElement struct {
	markdownElementBase
	// Header is the table header element, or nil.
	Header *TableHeaderElement
	// Body is the table body element, or nil.
	Body *TableBodyElement
}

// NewTableElement creates an empty TableElement.
func NewTableElement() *TableElement {
	return &TableElement{}
}

// OnChildClose collects the header or body element.
func (t *TableElement) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	switch value := child.(type) {
	case *TableHeaderElement:
		t.Header = value
	case *TableBodyElement:
		t.Body = value
	default:
		panic(&ConsoleError{Message: "Couldn't process markdown table."})
	}
	return false
}

// Render implements [MarkdownElement].
func (t *TableElement) Render(console *Console, options ConsoleOptions) []Segment {
	table := NewTable(
		WithTableBox(SIMPLE),
		WithTablePadEdge(false),
		WithTableStyle("markdown.table.border"),
		WithTableShowEdge(true),
		WithTableCollapsePadding(true),
	)
	if t.Header != nil && t.Header.Row != nil {
		for _, column := range t.Header.Row.Cells {
			heading := column.Content.Copy()
			heading.Stylize("markdown.table.header")
			table.AddColumn(heading)
		}
	}
	if t.Body != nil {
		for _, row := range t.Body.Rows {
			rowContent := make([]RenderableType, 0, len(row.Cells))
			for _, element := range row.Cells {
				rowContent = append(rowContent, element.Content)
			}
			table.AddRow(rowContent...)
		}
	}
	return console.Render(table, &options)
}

// TableHeaderElement is the element for thead. It mirrors
// rich.markdown.TableHeaderElement.
type TableHeaderElement struct {
	markdownElementBase
	// Row is the header row.
	Row *TableRowElement
}

// NewTableHeaderElement creates an empty TableHeaderElement.
func NewTableHeaderElement() *TableHeaderElement {
	return &TableHeaderElement{}
}

// OnChildClose collects the header row.
func (t *TableHeaderElement) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	row, ok := child.(*TableRowElement)
	if !ok {
		panic(&ConsoleError{Message: "Couldn't process markdown table."})
	}
	t.Row = row
	return false
}

// TableBodyElement is the element for tbody. It mirrors
// rich.markdown.TableBodyElement.
type TableBodyElement struct {
	markdownElementBase
	// Rows are the body rows.
	Rows []*TableRowElement
}

// NewTableBodyElement creates an empty TableBodyElement.
func NewTableBodyElement() *TableBodyElement {
	return &TableBodyElement{}
}

// OnChildClose collects a body row.
func (t *TableBodyElement) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	row, ok := child.(*TableRowElement)
	if !ok {
		panic(&ConsoleError{Message: "Couldn't process markdown table."})
	}
	t.Rows = append(t.Rows, row)
	return false
}

// TableRowElement is the element for tr. It mirrors
// rich.markdown.TableRowElement.
type TableRowElement struct {
	markdownElementBase
	// Cells are the cells of the row.
	Cells []*TableDataElement
}

// NewTableRowElement creates an empty TableRowElement.
func NewTableRowElement() *TableRowElement {
	return &TableRowElement{}
}

// OnChildClose collects a table cell.
func (t *TableRowElement) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	cell, ok := child.(*TableDataElement)
	if !ok {
		panic(&ConsoleError{Message: "Couldn't process markdown table."})
	}
	t.Cells = append(t.Cells, cell)
	return false
}

// TableDataElement is the element for td and th. It mirrors
// rich.markdown.TableDataElement.
type TableDataElement struct {
	markdownElementBase
	// Content is the text of the cell.
	Content *Text
	// Justify is the justification of the cell.
	Justify JustifyMethod
}

// NewTableDataElement creates a TableDataElement with the given justification.
func NewTableDataElement(justify JustifyMethod) *TableDataElement {
	return &TableDataElement{
		Content: NewText("", WithTextJustify(justify)),
		Justify: justify,
	}
}

// OnText appends text to the cell.
func (t *TableDataElement) OnText(context *MarkdownContext, text any) {
	switch value := text.(type) {
	case string:
		t.Content.Append(value, context.CurrentStyle())
	case *Text:
		if value != nil {
			t.Content.AppendText(value)
		}
	case Text:
		copied := value
		t.Content.AppendText(&copied)
	}
}

func mdTableDataJustify(token *MarkdownToken) JustifyMethod {
	style := token.AttrString("style", "")
	if strings.Contains(style, "text-align:right") {
		return JustifyRight
	}
	if strings.Contains(style, "text-align:center") {
		return JustifyCenter
	}
	if strings.Contains(style, "text-align:left") {
		return JustifyLeft
	}
	return JustifyDefault
}

// ListElement is a bullet or ordered list. It mirrors rich.markdown.ListElement.
type ListElement struct {
	markdownElementBase
	// Items are the list items.
	Items []*ListItem
	// ListType is the token type: "bullet_list_open" or "ordered_list_open".
	ListType string
	// ListStart is the first number of an ordered list, or nil for 1.
	ListStart *int
}

// NewListElement creates a ListElement. listStart may be nil (meaning 1).
func NewListElement(listType string, listStart *int) *ListElement {
	return &ListElement{ListType: listType, ListStart: listStart}
}

// OnChildClose collects list items.
func (l *ListElement) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	item, ok := child.(*ListItem)
	if !ok {
		panic(&ConsoleError{Message: "Couldn't process markdown list."})
	}
	l.Items = append(l.Items, item)
	return false
}

// Render implements [MarkdownElement].
func (l *ListElement) Render(console *Console, options ConsoleOptions) []Segment {
	segments := make([]Segment, 0, len(l.Items)*8)
	if l.ListType == "bullet_list_open" {
		for _, item := range l.Items {
			segments = append(segments, item.RenderBullet(console, options)...)
		}
		return segments
	}
	number := 1
	if l.ListStart != nil {
		number = *l.ListStart
	}
	lastNumber := number + len(l.Items)
	for index, item := range l.Items {
		segments = append(segments, item.RenderNumber(console, options, number+index, lastNumber)...)
	}
	return segments
}

// ListItem is an item in a list. It mirrors rich.markdown.ListItem.
type ListItem struct {
	TextElement
	// Elements holds the child elements of the item.
	Elements *Renderables
}

// NewListItem creates an empty ListItem.
func NewListItem() *ListItem {
	item := &ListItem{Elements: NewRenderables()}
	item.StyleName = "markdown.item"
	return item
}

// OnChildClose collects the child elements of the item.
func (l *ListItem) OnChildClose(context *MarkdownContext, child MarkdownElement) bool {
	l.Elements.Append(child)
	return false
}

// RenderBullet renders the list item with a bullet.
func (l *ListItem) RenderBullet(console *Console, options ConsoleOptions) []Segment {
	renderOptions := options.UpdateWidth(options.MaxWidth - 3)
	lines := console.RenderLines(l.Elements, &renderOptions, WithRenderLinesStyle(l.Style))
	bulletStyle := console.GetStyle("markdown.item.bullet", NullStyle())
	bullet := Segment{Text: " • ", Style: &bulletStyle}
	padding := Segment{Text: "   ", Style: &bulletStyle}
	newLine := SegmentLine()
	segments := make([]Segment, 0, len(lines)*5)
	for index, line := range lines {
		if index == 0 {
			segments = append(segments, bullet)
		} else {
			segments = append(segments, padding)
		}
		segments = append(segments, line...)
		segments = append(segments, newLine)
	}
	return segments
}

// RenderNumber renders the list item with a number.
func (l *ListItem) RenderNumber(console *Console, options ConsoleOptions, number, lastNumber int) []Segment {
	numberWidth := len(strconv.Itoa(lastNumber)) + 2
	renderOptions := options.UpdateWidth(options.MaxWidth - numberWidth)
	lines := console.RenderLines(l.Elements, &renderOptions, WithRenderLinesStyle(l.Style))
	numberStyle := console.GetStyle("markdown.item.number", NullStyle())
	newLine := SegmentLine()
	padding := Segment{Text: strings.Repeat(" ", numberWidth), Style: &numberStyle}
	numeral := Segment{Text: syntaxRjust(strconv.Itoa(number), numberWidth-1) + " ", Style: &numberStyle}
	segments := make([]Segment, 0, len(lines)*5)
	for index, line := range lines {
		if index == 0 {
			segments = append(segments, numeral)
		} else {
			segments = append(segments, padding)
		}
		segments = append(segments, line...)
		segments = append(segments, newLine)
	}
	return segments
}

// Link is a link element used when hyperlinks are disabled. It mirrors
// rich.markdown.Link.
type Link struct {
	TextElement
	// Href is the link destination.
	Href string
}

// NewLink creates a Link.
func NewLink(text, href string) *Link {
	link := &Link{Href: href}
	link.Text = NewText(text)
	return link
}

// ImageItem renders a placeholder for an image. It mirrors
// rich.markdown.ImageItem.
type ImageItem struct {
	TextElement
	// Destination is the image source URL.
	Destination string
	// Hyperlinks enables rendering the image title as a hyperlink.
	Hyperlinks bool
	// Link is the link of the surrounding style, if any.
	Link *string
}

// NewImageItem creates an ImageItem.
func NewImageItem(destination string, hyperlinks bool) *ImageItem {
	item := &ImageItem{Destination: destination, Hyperlinks: hyperlinks}
	item.StyleName = "none"
	return item
}

// NewLine returns false: an image does not force a blank line after itself.
func (i *ImageItem) NewLine() bool { return false }

// OnEnter records the surrounding link and enters the image style.
func (i *ImageItem) OnEnter(context *MarkdownContext) {
	link := context.CurrentStyle().Link
	if link != nil {
		value := *link
		i.Link = &value
	} else {
		i.Link = nil
	}
	i.Text = NewText("", WithTextJustify(JustifyLeft))
	i.TextElement.OnEnter(context)
}

func mdImageTitle(destination string) string {
	trimmed := strings.Trim(destination, "/")
	if index := strings.LastIndex(trimmed, "/"); index >= 0 {
		return trimmed[index+1:]
	}
	return trimmed
}

// Render implements [MarkdownElement].
func (i *ImageItem) Render(console *Console, options ConsoleOptions) []Segment {
	linkStyle := NullStyle()
	linkValue := ""
	if i.Link != nil {
		linkValue = *i.Link
	}
	if linkValue == "" {
		linkValue = i.Destination
	}
	if linkValue != "" {
		linkStyle = NewStyle(WithLink(linkValue))
	}
	title := i.Text
	if title == nil || title.Len() == 0 {
		title = NewText(mdImageTitle(i.Destination))
	}
	if i.Hyperlinks {
		title.Stylize(linkStyle)
	}
	text := TextAssemble([]any{"🌆 ", title, " "}, WithTextEnd(""))
	return console.Render(text, &options)
}

// ---------------------------------------------------------------------------
// MarkdownContext
// ---------------------------------------------------------------------------

// MarkdownContext manages the console render state. It mirrors
// rich.markdown.MarkdownContext.
type MarkdownContext struct {
	// Console is the console rendering the markdown.
	Console *Console
	// Options are the console options for the render.
	Options ConsoleOptions
	// StyleStack is the stack of active styles.
	StyleStack *StyleStack
	// Stack is the stack of active elements; the top is the last element.
	Stack []MarkdownElement

	syntax *Syntax
}

// NewMarkdownContext creates a MarkdownContext. When inlineCodeLexer is not
// empty, inline code and fenced code passed through [MarkdownContext.OnText]
// is highlighted with it using inlineCodeTheme (default "monokai").
func NewMarkdownContext(console *Console, options ConsoleOptions, style Style, inlineCodeLexer string, inlineCodeTheme ...string) *MarkdownContext {
	theme := "monokai"
	if len(inlineCodeTheme) > 0 && inlineCodeTheme[0] != "" {
		theme = inlineCodeTheme[0]
	}
	context := &MarkdownContext{
		Console:    console,
		Options:    options,
		StyleStack: NewStyleStack(style),
	}
	if inlineCodeLexer != "" {
		context.syntax = NewSyntax("", inlineCodeLexer, WithSyntaxTheme(theme))
	}
	return context
}

// CurrentStyle returns the current combined style.
func (c *MarkdownContext) CurrentStyle() Style {
	return c.StyleStack.Current()
}

// Push pushes an element on to the element stack.
func (c *MarkdownContext) Push(element MarkdownElement) {
	c.Stack = append(c.Stack, element)
}

// Pop removes and returns the top element of the element stack.
func (c *MarkdownContext) Pop() MarkdownElement {
	if len(c.Stack) == 0 {
		panic(&ConsoleError{Message: "pop from empty stack"})
	}
	element := c.Stack[len(c.Stack)-1]
	c.Stack = c.Stack[:len(c.Stack)-1]
	return element
}

// Top returns the top element of the element stack.
func (c *MarkdownContext) Top() MarkdownElement {
	if len(c.Stack) == 0 {
		panic(&ConsoleError{Message: "top from empty stack"})
	}
	return c.Stack[len(c.Stack)-1]
}

// OnText passes text to the element on top of the stack, highlighting it when
// inline code highlighting is enabled. It mirrors MarkdownContext.on_text.
func (c *MarkdownContext) OnText(text string, nodeType string) {
	if (nodeType == "fence" || nodeType == "code_inline") && c.syntax != nil {
		highlightText := c.syntax.Highlight(text)
		highlightText.RStrip()
		assembled := TextAssemble([]any{highlightText}, WithTextStyle(c.StyleStack.Current()))
		c.Top().OnText(c, assembled)
		return
	}
	c.Top().OnText(c, text)
}

// EnterStyle enters a style context. styleName may be a style name string or
// a [Style].
func (c *MarkdownContext) EnterStyle(styleName any) Style {
	style := c.Console.GetStyle(styleName, NullStyle())
	c.StyleStack.Push(style)
	return c.CurrentStyle()
}

// LeaveStyle leaves the current style context and returns the popped style.
func (c *MarkdownContext) LeaveStyle() Style {
	if len(c.StyleStack.stack) == 0 {
		return NullStyle()
	}
	popped := c.StyleStack.stack[len(c.StyleStack.stack)-1]
	c.StyleStack.stack = c.StyleStack.stack[:len(c.StyleStack.stack)-1]
	return popped
}

// ---------------------------------------------------------------------------
// Markdown elements registry
// ---------------------------------------------------------------------------

// MarkdownElements maps markdown-it token types to element factories. It
// mirrors Markdown.elements.
var MarkdownElements = map[string]MarkdownElementFactory{
	"paragraph_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		justify := JustifyLeft
		if markdown.Justify != nil && *markdown.Justify != "" {
			justify = *markdown.Justify
		}
		return NewParagraph(justify)
	},
	"heading_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewHeading(token.Tag)
	},
	"fence": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		info := token.Info
		lexerName := info
		if index := strings.Index(info, " "); index >= 0 {
			lexerName = info[:index]
		}
		if lexerName == "" {
			lexerName = "text"
		}
		return NewCodeBlock(lexerName, markdown.CodeTheme)
	},
	"code_block": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		info := token.Info
		lexerName := info
		if index := strings.Index(info, " "); index >= 0 {
			lexerName = info[:index]
		}
		if lexerName == "" {
			lexerName = "text"
		}
		return NewCodeBlock(lexerName, markdown.CodeTheme)
	},
	"blockquote_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewBlockQuote()
	},
	"hr": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewHorizontalRule()
	},
	"bullet_list_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewListElement(token.Type, mdTokenListStart(token))
	},
	"ordered_list_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewListElement(token.Type, mdTokenListStart(token))
	},
	"list_item_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewListItem()
	},
	"image": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewImageItem(token.AttrString("src", ""), markdown.Hyperlinks)
	},
	"table_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableElement()
	},
	"tbody_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableBodyElement()
	},
	"thead_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableHeaderElement()
	},
	"tr_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableRowElement()
	},
	"td_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableDataElement(mdTableDataJustify(token))
	},
	"th_open": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableDataElement(mdTableDataJustify(token))
	},
}

// MarkdownInlines is the set of inline tag names that map to styles. It
// mirrors Markdown.inlines.
var MarkdownInlines = map[string]bool{
	"em":     true,
	"strong": true,
	"code":   true,
	"s":      true,
}

func mdTokenListStart(token *MarkdownToken) *int {
	start := 1
	if value := token.AttrGet("start"); value != nil {
		switch number := value.(type) {
		case int:
			start = number
		case int64:
			start = int(number)
		case float64:
			start = int(number)
		case string:
			if parsed, err := strconv.Atoi(number); err == nil {
				start = parsed
			}
		}
	}
	return &start
}

// ---------------------------------------------------------------------------
// Markdown
// ---------------------------------------------------------------------------

// Markdown is a renderable for Markdown. It mirrors rich.markdown.Markdown.
type Markdown struct {
	// Markup is the original markdown source.
	Markup string
	// Parsed is the token stream parsed from Markup.
	Parsed []*MarkdownToken
	// CodeTheme is the Pygments theme for code blocks.
	CodeTheme string
	// Justify is the justification for paragraphs, or nil to use the
	// console default.
	Justify *JustifyMethod
	// Style is the style applied to the markdown.
	Style StyleType
	// Hyperlinks enables clickable links.
	Hyperlinks bool
	// InlineCodeLexer is the lexer used to highlight inline code, or nil.
	InlineCodeLexer *string
	// InlineCodeTheme is the theme used for inline code highlighting.
	InlineCodeTheme string
	// Elements overrides the token type to element mapping, or nil to use
	// [MarkdownElements].
	Elements map[string]MarkdownElementFactory
	// Inlines overrides the inline tag set, or nil to use [MarkdownInlines].
	Inlines map[string]bool
}

type markdownOptions struct {
	codeTheme       string
	justify         *JustifyMethod
	style           StyleType
	hyperlinks      bool
	inlineCodeLexer *string
	inlineCodeTheme string
}

// MarkdownOption configures a [Markdown] created with [NewMarkdown].
type MarkdownOption func(*markdownOptions)

// WithMarkdownCodeTheme sets the Pygments theme of code blocks (default
// "monokai").
func WithMarkdownCodeTheme(theme string) MarkdownOption {
	return func(options *markdownOptions) { options.codeTheme = theme }
}

// WithMarkdownJustify sets the justification of paragraphs.
func WithMarkdownJustify(justify JustifyMethod) MarkdownOption {
	return func(options *markdownOptions) {
		value := justify
		options.justify = &value
	}
}

// WithMarkdownStyle sets the style applied to the markdown.
func WithMarkdownStyle(style StyleType) MarkdownOption {
	return func(options *markdownOptions) { options.style = style }
}

// WithMarkdownHyperlinks enables or disables clickable links (default true).
func WithMarkdownHyperlinks(hyperlinks bool) MarkdownOption {
	return func(options *markdownOptions) { options.hyperlinks = hyperlinks }
}

// WithMarkdownInlineCodeLexer sets the lexer used to highlight inline code.
func WithMarkdownInlineCodeLexer(lexer string) MarkdownOption {
	return func(options *markdownOptions) {
		value := lexer
		options.inlineCodeLexer = &value
	}
}

// WithMarkdownInlineCodeTheme sets the theme used for inline code
// highlighting. An empty theme falls back to the code theme.
func WithMarkdownInlineCodeTheme(theme string) MarkdownOption {
	return func(options *markdownOptions) { options.inlineCodeTheme = theme }
}

// NewMarkdown creates a Markdown renderable from markup.
func NewMarkdown(markup string, opts ...MarkdownOption) *Markdown {
	options := markdownOptions{
		codeTheme:  "monokai",
		style:      "none",
		hyperlinks: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	parsed, _ := mdParseSource(markup)
	inlineCodeTheme := options.inlineCodeTheme
	if inlineCodeTheme == "" {
		inlineCodeTheme = options.codeTheme
	}
	return &Markdown{
		Markup:          markup,
		Parsed:          parsed,
		CodeTheme:       options.codeTheme,
		Justify:         options.justify,
		Style:           options.style,
		Hyperlinks:      options.hyperlinks,
		InlineCodeLexer: options.inlineCodeLexer,
		InlineCodeTheme: inlineCodeTheme,
	}
}

// ParseMarkdown parses markup into markdown-it compatible tokens without
// wrapping them in a Markdown renderable.
func ParseMarkdown(markup string) []*MarkdownToken {
	tokens, _ := mdParseSource(markup)
	return tokens
}

func mdFlattenTokens(tokens []*MarkdownToken) []*MarkdownToken {
	out := make([]*MarkdownToken, 0, len(tokens))
	var walk func(tokens []*MarkdownToken)
	walk = func(tokens []*MarkdownToken) {
		for _, token := range tokens {
			isFence := token.Type == "fence"
			isImage := token.Tag == "img"
			if len(token.Children) > 0 && !(isImage || isFence) {
				walk(token.Children)
			} else {
				out = append(out, token)
			}
		}
	}
	walk(tokens)
	return out
}

// Render implements [Renderable]. It mirrors Markdown.__rich_console__.
func (m *Markdown) Render(console *Console, options ConsoleOptions) []Segment {
	style := console.GetStyle(m.Style, NullStyle())
	options = options.Update(WithOptionsHeight(nil))
	inlineCodeLexer := ""
	if m.InlineCodeLexer != nil {
		inlineCodeLexer = *m.InlineCodeLexer
	}
	context := NewMarkdownContext(console, options, style, inlineCodeLexer, m.InlineCodeTheme)
	elements := m.Elements
	if elements == nil {
		elements = MarkdownElements
	}
	inlineStyleTags := m.Inlines
	if inlineStyleTags == nil {
		inlineStyleTags = MarkdownInlines
	}
	newLine := false
	newLineSegment := SegmentLine()
	segments := make([]Segment, 0, 128)

	for _, token := range mdFlattenTokens(m.Parsed) {
		nodeType := token.Type
		tag := token.Tag
		entering := token.Nesting == 1
		exiting := token.Nesting == -1
		selfClosing := token.Nesting == 0

		switch {
		case nodeType == "text":
			context.OnText(token.Content, nodeType)
		case nodeType == "hardbreak":
			context.OnText("\n", nodeType)
		case nodeType == "softbreak":
			context.OnText(" ", nodeType)
		case nodeType == "link_open":
			href := token.AttrString("href", "")
			if m.Hyperlinks {
				linkStyle := console.GetStyle("markdown.link_url", NullStyle())
				link := NewStyle(WithLink(href))
				linkStyle = linkStyle.Add(&link)
				context.EnterStyle(linkStyle)
			} else {
				text := token.Content
				url := token.AttrString("href", "#")
				context.Push(NewLink(text, url))
			}
		case nodeType == "html_inline":
			if token.Content == "<kbd>" {
				kbdStyle := console.GetStyle("markdown.kbd", MustParseStyle("bold"))
				context.EnterStyle(kbdStyle)
			} else if token.Content == "</kbd>" {
				context.LeaveStyle()
			} else {
				continue
			}
		case nodeType == "link_close":
			if m.Hyperlinks {
				context.LeaveStyle()
			} else {
				element := context.Pop()
				link, ok := element.(*Link)
				if !ok {
					panic(&ConsoleError{Message: "Couldn't process markdown link."})
				}
				linkStyle := console.GetStyle("markdown.link", NullStyle())
				context.EnterStyle(linkStyle)
				context.OnText(link.Text.Plain(), nodeType)
				context.LeaveStyle()
				context.OnText(" (", nodeType)
				linkURLStyle := console.GetStyle("markdown.link_url", NullStyle())
				context.EnterStyle(linkURLStyle)
				context.OnText(link.Href, nodeType)
				context.LeaveStyle()
				context.OnText(")", nodeType)
			}
		case inlineStyleTags[tag] && nodeType != "fence" && nodeType != "code_block":
			if entering {
				context.EnterStyle("markdown." + tag)
			} else if exiting {
				context.LeaveStyle()
			} else {
				context.EnterStyle("markdown." + tag)
				if token.Content != "" {
					context.OnText(token.Content, nodeType)
				}
				context.LeaveStyle()
			}
		default:
			var element MarkdownElement
			if factory, ok := elements[nodeType]; ok && factory != nil {
				element = factory(m, token)
			} else {
				element = &UnknownElement{}
			}
			if entering || selfClosing {
				context.Push(element)
				element.OnEnter(context)
			}
			if exiting {
				element = context.Pop()
				shouldRender := len(context.Stack) == 0 || context.Top().OnChildClose(context, element)
				if shouldRender {
					if newLine {
						segments = append(segments, newLineSegment)
					}
					opts := context.Options
					segments = append(segments, console.Render(element, &opts)...)
				}
			} else if selfClosing {
				context.Pop()
				element.OnText(context, token.Content)
				shouldRender := len(context.Stack) == 0 || context.Top().OnChildClose(context, element)
				if shouldRender {
					if newLine && nodeType != "inline" {
						segments = append(segments, newLineSegment)
					}
					opts := context.Options
					segments = append(segments, console.Render(element, &opts)...)
				}
			}
			if exiting || selfClosing {
				element.OnLeave(context)
				newLine = element.NewLine()
			}
		}
	}
	return segments
}

// Compile-time interface checks.
var (
	_ Renderable = (*Markdown)(nil)
)
