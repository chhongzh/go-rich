package markdown

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/box"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	rulepkg "github.com/chhongzh/go-rich/rule"
	stylepkg "github.com/chhongzh/go-rich/style"
	syntaxpkg "github.com/chhongzh/go-rich/syntax"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// MarkdownToken is a token produced by the Markdown parser. It mirrors the
// markdown_it.token.Token class used by rich.markdown.
//
//nolint:revive // MarkdownToken is the established exported API name.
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

type mdReference struct {
	Title string
	Href  string
	Map   []int
}

type mdEnv struct {
	references map[string]mdReference
}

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
	indentLoop:
		for first < last && lineIndent < indent {
			ch := s.src[first]
			switch {
			case mdIsStrSpace(ch):
				if ch == '\t' {
					lineIndent += 4 - (lineIndent+s.bsCount[line])%4
				} else {
					lineIndent++
				}
			case first-lineStart < s.tShift[line]:
				lineIndent++
			default:
				break indentLoop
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

func mdIsMdASCIIPunct(r rune) bool {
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
			if err == nil && code >= 0 && code <= unicode.MaxRune && mdIsValidEntityCode(int(code)) {
				return index + 2 + len(match), string(rune(code)), true
			}
			// markdown-it's replaceEntityPattern leaves invalid numeric
			// references unchanged in unescapeAll.
			return 0, "", false
		}
		if match := mdEntityDecimalRe.FindString(rest); match != "" && len(rest) > len(match) && rest[len(match)] == ';' {
			code, err := strconv.ParseInt(match[1:], 10, 64)
			if err == nil && code >= 0 && code <= unicode.MaxRune && mdIsValidEntityCode(int(code)) {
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
		fmt.Fprintf(&builder, "%%%02X", ch)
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
		switch {
		case code == state.Marker:
			state.Pos = pos + 1
			state.Str += mdUnescapeAll(string(src[start:pos]))
			state.OK = true
			return state
		case code == '(' && state.Marker == ')':
			return state
		case code == '\\' && pos+1 < maximum:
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

type mdBlockRuleFunc func(state *mdBlockState, startLine, endLine int, silent bool) bool

type mdBlockRule struct {
	name string
	fn   mdBlockRuleFunc
	alt  map[string]bool
}

var mdBlockRules []mdBlockRule

// Rule names and token type names shared by the rule table and parser state.
const (
	mdParagraph     = "paragraph"
	mdBlockquote    = "blockquote"
	mdList          = "list"
	mdReferenceName = "reference"
	mdFence         = "fence"
	mdText          = "text"
)

func init() {
	mdBlockRules = []mdBlockRule{
		{"table", mdRuleTable, map[string]bool{mdParagraph: true, mdReferenceName: true}},
		{"code", mdRuleCode, map[string]bool{}},
		{mdFence, mdRuleFence, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true, mdList: true}},
		{mdBlockquote, mdRuleBlockquote, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true, mdList: true}},
		{"hr", mdRuleHr, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true, mdList: true}},
		{mdList, mdRuleList, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true}},
		{mdReferenceName, mdRuleReference, map[string]bool{}},
		{"html_block", mdRuleHTMLBlock, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true}},
		{"heading", mdRuleHeading, map[string]bool{mdParagraph: true, mdReferenceName: true, mdBlockquote: true}},
		{"lheading", mdRuleLHeading, map[string]bool{}},
		{mdParagraph, mdRuleParagraph, map[string]bool{}},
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

func mdRuleCode(state *mdBlockState, startLine, endLine int, _ bool) bool {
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
	token := state.push(mdFence, "code", 0)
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
	pos, initial, offset, adjustTab, spaceAfterMarker := mdBlockquoteMarker(state, startLine, pos)
	oldBMarks := []int{state.bMarks[startLine]}
	state.bMarks[startLine] = pos
	pos, offset = mdBlockquoteIndent(state, startLine, pos, maximum, offset, adjustTab)
	oldBSCount := []int{state.bsCount[startLine]}
	mdBlockquoteSetBSCount(state, startLine, spaceAfterMarker)
	lastLineEmpty := pos >= maximum
	oldSCount := []int{state.sCount[startLine]}
	state.sCount[startLine] = offset - initial
	oldTShift := []int{state.tShift[startLine]}
	state.tShift[startLine] = pos - state.bMarks[startLine]

	terminatorRules := mdBlockGetRules(mdBlockquote)
	oldParentType := state.parentType
	state.parentType = mdBlockquote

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
			pos, initial, offset, adjustTab, spaceAfterMarker = mdBlockquoteMarker(state, nextLine, pos)
			oldBMarks = append(oldBMarks, state.bMarks[nextLine])
			state.bMarks[nextLine] = pos
			pos, offset = mdBlockquoteIndent(state, nextLine, pos, maximum, offset, adjustTab)
			lastLineEmpty = pos >= maximum
			oldBSCount = append(oldBSCount, state.bsCount[nextLine])
			mdBlockquoteSetBSCount(state, nextLine, spaceAfterMarker)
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
		if mdBlockTerminated(state, terminatorRules, nextLine, endLine) {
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

	token := state.push("blockquote_open", mdBlockquote, 1)
	token.Markup = ">"
	lines := []int{startLine, 0}
	token.Map = lines

	mdBlockTokenize(state, startLine, nextLine)

	closeToken := state.push("blockquote_close", mdBlockquote, -1)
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

// mdBlockquoteMarker computes the indentation after the ">" marker on line at
// pos, advancing pos past any marker whitespace (" " or a tab). It returns the
// updated pos, the initial indent, the offset, whether tab expansion is
// adjusted and whether there was a space after the marker.
func mdBlockquoteMarker(state *mdBlockState, line, pos int) (int, int, int, bool, bool) {
	initial := state.sCount[line] + 1
	offset := initial
	hasNext := pos < len(state.src)
	var nextChar byte
	if hasNext {
		nextChar = state.src[pos]
	}
	adjustTab := false
	spaceAfterMarker := false
	if hasNext && nextChar == ' ' {
		pos++
		initial++
		offset++
		spaceAfterMarker = true
	} else if hasNext && nextChar == '\t' {
		spaceAfterMarker = true
		if (state.bsCount[line]+offset)%4 == 3 {
			pos++
			initial++
			offset++
		} else {
			adjustTab = true
		}
	}
	return pos, initial, offset, adjustTab, spaceAfterMarker
}

// mdBlockquoteIndent advances pos over whitespace following a blockquote
// marker, updating offset for tab stops.
func mdBlockquoteIndent(state *mdBlockState, line, pos, maximum, offset int, adjustTab bool) (int, int) {
	adjust := 0
	if adjustTab {
		adjust = 1
	}
	for pos < maximum && mdIsStrSpace(state.src[pos]) {
		if state.src[pos] == '\t' {
			offset += 4 - (offset+state.bsCount[line]+adjust)%4
		} else {
			offset++
		}
		pos++
	}
	return pos, offset
}

// mdBlockquoteSetBSCount updates bsCount for a blockquote line after its
// marker.
func mdBlockquoteSetBSCount(state *mdBlockState, line int, spaceAfterMarker bool) {
	spaceAfter := 0
	if spaceAfterMarker {
		spaceAfter = 1
	}
	state.bsCount[line] = state.sCount[line] + 1 + spaceAfter
}

// mdBlockTerminated reports whether any of the terminator rules matches the
// given line.
func mdBlockTerminated(state *mdBlockState, rules []mdBlockRuleFunc, nextLine, endLine int) bool {
	for _, rule := range rules {
		if rule(state, nextLine, endLine, true) {
			return true
		}
	}
	return false
}

func mdRuleHr(state *mdBlockState, startLine, _ int, silent bool) bool {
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

func mdRuleHeading(state *mdBlockState, startLine, _ int, silent bool) bool {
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

func mdRuleLHeading(state *mdBlockState, startLine, endLine int, _ bool) bool {
	level := 0
	nextLine := startLine + 1
	terminatorRules := mdBlockGetRules(mdParagraph)
	if state.isCodeBlock(startLine) {
		return false
	}
	oldParentType := state.parentType
	state.parentType = mdParagraph
	var marker byte
	for nextLine < endLine && !state.isEmpty(nextLine) {
		if state.sCount[nextLine]-state.blkIndent > 3 {
			nextLine++
			continue
		}
		if state.sCount[nextLine] >= state.blkIndent {
			if candidate, ok := mdSetextUnderline(state, nextLine); ok {
				if candidate == '=' {
					level = 1
				} else {
					level = 2
				}
				marker = candidate
				break
			}
		}
		if state.sCount[nextLine] < 0 {
			nextLine++
			continue
		}
		if mdBlockTerminated(state, terminatorRules, nextLine, endLine) {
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

// mdSetextUnderline reports whether the line is a setext heading underline
// ("===" or "---") and returns its underline character.
func mdSetextUnderline(state *mdBlockState, line int) (byte, bool) {
	pos := state.bMarks[line] + state.tShift[line]
	maximum := state.eMarks[line]
	if pos >= maximum {
		return 0, false
	}
	candidate := state.src[pos]
	if candidate != '-' && candidate != '=' {
		return 0, false
	}
	pos = state.skipCharsStr(pos, candidate)
	pos = state.skipSpaces(pos)
	if pos < maximum {
		return 0, false
	}
	return candidate, true
}

func mdRuleParagraph(state *mdBlockState, startLine, _ int, _ bool) bool {
	nextLine := startLine + 1
	terminatorRules := mdBlockGetRules(mdParagraph)
	endLine := state.lineMax
	oldParentType := state.parentType
	state.parentType = mdParagraph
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
	"address", "article", "aside", "base", "basefont", mdBlockquote, "body",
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

var mdHTMLOpenCloseTagRe = regexp.MustCompile(`^(?:` + mdHTMLOpenTag + `|` + mdHTMLCloseTag + `)[\t\n\f\r ]*$`)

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
	if silent && state.parentType == mdParagraph && state.sCount[startLine] >= state.blkIndent {
		isTerminatingParagraph = true
	}
	isOrdered := false
	markerValue := 0
	posAfterMarker := mdSkipOrderedListMarker(state, startLine)
	if posAfterMarker >= 0 {
		isOrdered = true
		numberStart := state.bMarks[startLine] + state.tShift[startLine]
		value, _ := strconv.Atoi(state.src[numberStart : posAfterMarker-1])
		markerValue = value
		if isTerminatingParagraph && markerValue != 1 {
			return false
		}
	} else {
		posAfterMarker = mdSkipBulletListMarker(state, startLine)
		if posAfterMarker < 0 {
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
	terminatorRules := mdBlockGetRules(mdList)
	oldParentType := state.parentType
	state.parentType = mdList

	for nextLine < endLine {
		maximum := state.eMarks[nextLine]
		initial := state.sCount[nextLine] + posAfterMarker - (state.bMarks[startLine] + state.tShift[startLine])
		contentStart, offset := mdListMarkerSpaces(state, nextLine, posAfterMarker, maximum, initial)
		indentAfterMarker := 1
		if contentStart < maximum {
			indentAfterMarker = offset - initial
		}
		if indentAfterMarker > 4 {
			indentAfterMarker = 1
		}
		indent := initial + indentAfterMarker

		newNextLine, itemLines, itemTight, itemPrevEmptyEnd := mdListRenderItem(state, startLine, endLine, contentStart, offset, indent, markerChar, isOrdered, posAfterMarker)
		if !itemTight || prevEmptyEnd {
			tight = false
		}
		prevEmptyEnd = itemPrevEmptyEnd
		nextLine = newNextLine
		startLine = nextLine
		itemLines[1] = nextLine
		if nextLine >= endLine || state.sCount[nextLine] < state.blkIndent || state.isCodeBlock(startLine) {
			break
		}
		if mdBlockTerminated(state, terminatorRules, nextLine, endLine) {
			break
		}
		posAfterMarker = mdNextListMarker(state, nextLine, isOrdered)
		if posAfterMarker < 0 || markerChar != state.src[posAfterMarker-1] {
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

// mdListMarkerSpaces advances over the whitespace following a list marker,
// updating offset for tab stops. It returns the index of the first content
// character and the updated offset.
func mdListMarkerSpaces(state *mdBlockState, line, pos, maximum, offset int) (int, int) {
	for pos < maximum && (state.src[pos] == '\t' || state.src[pos] == ' ') {
		if state.src[pos] == '\t' {
			offset += 4 - (offset+state.bsCount[line])%4
		} else {
			offset++
		}
		pos++
	}
	return pos, offset
}

// mdNextListMarker returns the position after the list marker on the given
// line, or -1 when the line does not start an item of the same list kind.
func mdNextListMarker(state *mdBlockState, line int, isOrdered bool) int {
	if isOrdered {
		return mdSkipOrderedListMarker(state, line)
	}
	return mdSkipBulletListMarker(state, line)
}

// mdListRenderItem pushes a list_item_open token, tokenizes the item's block
// content and pushes list_item_close. It returns the state.line after the item,
// the item's source line range, the item's tightness and whether the item
// ended with an empty line.
func mdListRenderItem(state *mdBlockState, startLine, endLine, contentStart, offset, indent int, markerChar byte, isOrdered bool, posAfterMarker int) (int, []int, bool, bool) {
	maximum := state.eMarks[startLine]
	itemToken := state.push("list_item_open", "li", 1)
	itemToken.Markup = string(markerChar)
	itemLines := []int{startLine, 0}
	itemToken.Map = itemLines
	if isOrdered {
		itemStart := state.bMarks[startLine] + state.tShift[startLine]
		itemToken.Info = state.src[itemStart : posAfterMarker-1]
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

	itemTight := state.tight
	prevEmptyEnd := (state.line-startLine) > 1 && state.isEmpty(state.line-1)

	state.blkIndent = state.listIndent
	state.listIndent = oldListIndent
	state.tShift[startLine] = oldTShift
	state.sCount[startLine] = oldSCount
	state.tight = oldTight

	closeToken := state.push("list_item_close", "li", -1)
	closeToken.Markup = string(markerChar)
	return state.line, itemLines, itemTight, prevEmptyEnd
}

func mdGetNextLine(state *mdBlockState, nextLine int) (string, bool) {
	endLine := state.lineMax
	if nextLine >= endLine || state.isEmpty(nextLine) {
		return "", false
	}
	isContinuation := state.isCodeBlock(nextLine) || state.sCount[nextLine] < 0
	if !isContinuation {
		terminatorRules := mdBlockGetRules(mdReferenceName)
		oldParentType := state.parentType
		state.parentType = mdReferenceName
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

func mdRuleReference(state *mdBlockState, startLine, _ int, silent bool) bool {
	pos := state.bMarks[startLine] + state.tShift[startLine]
	maximum := state.eMarks[startLine]
	nextLine := startLine + 1
	if state.isCodeBlock(startLine) {
		return false
	}
	if pos >= len(state.src) || state.src[pos] != '[' {
		return false
	}
	rawEnd := min(maximum+1, len(state.src))
	raw := state.src[pos:rawEnd]
	runes := []rune(raw)
	maxRunes := len(runes)
	runePos := 1
	labelEnd := -1
labelLoop:
	for runePos < maxRunes {
		switch runes[runePos] {
		case '[':
			return false
		case ']':
			labelEnd = runePos
			break labelLoop
		case '\n':
			runes, maxRunes, nextLine = mdAppendNextLine(state, runes, maxRunes, nextLine)
		case '\\':
			runePos++
			if runePos < maxRunes && runes[runePos] == '\n' {
				runes, maxRunes, nextLine = mdAppendNextLine(state, runes, maxRunes, nextLine)
			}
		}
		runePos++
	}
	if labelEnd < 0 || labelEnd+1 >= maxRunes || runes[labelEnd+1] != ':' {
		return false
	}
	runes, maxRunes, runePos, nextLine = mdSkipDefinitionSpace(state, runes, labelEnd+2, maxRunes, nextLine)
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
	runes, maxRunes, runePos, nextLine = mdSkipDefinitionSpace(state, runes, runePos, maxRunes, nextLine)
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
	var title string
	if runePos < maxRunes && start != runePos && titleRes.OK {
		title = titleRes.Str
		runePos = titleRes.Pos
	} else {
		runePos = destEndPos
		nextLine = destEndLineNo
	}
	runePos = mdSkipSpacesRunes(runes, runePos, maxRunes)
	if runePos < maxRunes && runes[runePos] != '\n' && title != "" {
		title = ""
		runePos = destEndPos
		nextLine = destEndLineNo
		runePos = mdSkipSpacesRunes(runes, runePos, maxRunes)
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

// mdAppendNextLine appends the next continuation line to runes when one is
// available and advances nextLine.
func mdAppendNextLine(state *mdBlockState, runes []rune, maxRunes, nextLine int) ([]rune, int, int) {
	lineContent, ok := mdGetNextLine(state, nextLine)
	if !ok {
		return runes, maxRunes, nextLine
	}
	runes = append(runes, []rune(lineContent)...)
	return runes, len(runes), nextLine + 1
}

// mdSkipDefinitionSpace advances over whitespace, including continuation
// lines, between the parts of a link reference definition.
func mdSkipDefinitionSpace(state *mdBlockState, runes []rune, runePos, maxRunes, nextLine int) ([]rune, int, int, int) {
	for runePos < maxRunes {
		switch runes[runePos] {
		case '\n':
			runes, maxRunes, nextLine = mdAppendNextLine(state, runes, maxRunes, nextLine)
		case '\t', ' ':
			// skip
		default:
			return runes, maxRunes, runePos, nextLine
		}
		runePos++
	}
	return runes, maxRunes, runePos, nextLine
}

// mdSkipSpacesRunes advances over tabs and spaces in runes.
func mdSkipSpacesRunes(runes []rune, runePos, maxRunes int) int {
	for runePos < maxRunes && (runes[runePos] == '\t' || runes[runePos] == ' ') {
		runePos++
	}
	return runePos
}

var mdTableHeaderLineRe = regexp.MustCompile(`^:?-+:?$`)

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
	var ch byte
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
	aligns, ok := mdTableDelimiterAligns(state, nextLine)
	if !ok {
		return false
	}
	lineText := mdTrim(mdTableGetLine(state, startLine))
	if !strings.Contains(lineText, "|") {
		return false
	}
	if state.isCodeBlock(startLine) {
		return false
	}
	columns := mdTrimEmptyTableEdges(mdEscapedSplit(lineText))
	columnCount := len(columns)
	if columnCount == 0 || columnCount != len(aligns) {
		return false
	}
	if silent {
		return true
	}
	oldParentType := state.parentType
	state.parentType = "table"
	terminatorRules := mdBlockGetRules(mdBlockquote)

	tableToken := state.push("table_open", "table", 1)
	tableLines := []int{startLine, 0}
	tableToken.Map = tableLines

	mdTableRenderHeader(state, startLine, columns, aligns)

	autocompletedCells := 0
	nextLine = startLine + 2
	for nextLine < endLine {
		if state.sCount[nextLine] < state.blkIndent {
			break
		}
		if mdBlockTerminated(state, terminatorRules, nextLine, endLine) {
			break
		}
		lineText = mdTrim(mdTableGetLine(state, nextLine))
		if lineText == "" || state.isCodeBlock(nextLine) {
			break
		}
		columns = mdTrimEmptyTableEdges(mdEscapedSplit(lineText))
		autocompletedCells += columnCount - len(columns)
		if autocompletedCells > mdMaxAutocompletedCells {
			break
		}
		if nextLine == startLine+2 {
			tbodyToken := state.push("tbody_open", "tbody", 1)
			tbodyLines = []int{startLine + 2, 0}
			tbodyToken.Map = tbodyLines
		}
		mdTableRenderRow(state, nextLine, columnCount, columns, aligns)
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

// mdTableDelimiterAligns validates the table delimiter line (the "|---|"
// row) and returns the alignment of each column.
func mdTableDelimiterAligns(state *mdBlockState, line int) ([]string, bool) {
	pos := state.bMarks[line] + state.tShift[line]
	maximum := state.eMarks[line]
	if pos >= maximum {
		return nil, false
	}
	firstCh := state.src[pos]
	pos++
	if firstCh != '|' && firstCh != '-' && firstCh != ':' {
		return nil, false
	}
	if pos >= maximum {
		return nil, false
	}
	secondCh := state.src[pos]
	pos++
	if secondCh != '|' && secondCh != '-' && secondCh != ':' && !mdIsStrSpace(secondCh) {
		return nil, false
	}
	if firstCh == '-' && mdIsStrSpace(secondCh) {
		return nil, false
	}
	for pos < maximum {
		ch := state.src[pos]
		if ch != '|' && ch != '-' && ch != ':' && !mdIsStrSpace(ch) {
			return nil, false
		}
		pos++
	}
	columns := strings.Split(mdTableGetLine(state, line), "|")
	aligns := make([]string, 0, len(columns))
	for index, column := range columns {
		trimmed := mdTrim(column)
		if trimmed == "" {
			if index == 0 || index == len(columns)-1 {
				continue
			}
			return nil, false
		}
		align, ok := mdTableAlign(trimmed)
		if !ok {
			return nil, false
		}
		aligns = append(aligns, align)
	}
	return aligns, true
}

// mdTableAlign parses one table delimiter cell and returns its alignment ("",
// "left", "center" or "right"), or false when the cell is not a valid
// delimiter.
func mdTableAlign(trimmed string) (string, bool) {
	if !mdTableHeaderLineRe.MatchString(trimmed) {
		return "", false
	}
	last := trimmed[len(trimmed)-1]
	first := trimmed[0]
	switch {
	case last == ':' && first == ':':
		return "center", true
	case last == ':':
		return "right", true
	case first == ':':
		return "left", true
	}
	return "", true
}

// mdTrimEmptyTableEdges removes empty leading and trailing cells produced by
// enclosing pipe characters.
func mdTrimEmptyTableEdges(columns []string) []string {
	if len(columns) > 0 && columns[0] == "" {
		columns = columns[1:]
	}
	if len(columns) > 0 && columns[len(columns)-1] == "" {
		columns = columns[:len(columns)-1]
	}
	return columns
}

// mdSetAlignAttr sets the text-align style attribute of a table cell token.
func mdSetAlignAttr(token *MarkdownToken, align string) {
	if align != "" {
		token.Attrs = map[string]any{"style": "text-align:" + align}
	}
}

// mdTableRenderHeader pushes the thead tokens for the header row.
func mdTableRenderHeader(state *mdBlockState, startLine int, columns, aligns []string) {
	theadToken := state.push("thead_open", "thead", 1)
	theadToken.Map = []int{startLine, startLine + 1}

	trToken := state.push("tr_open", "tr", 1)
	trToken.Map = []int{startLine, startLine + 1}

	for index := range columns {
		thToken := state.push("th_open", "th", 1)
		mdSetAlignAttr(thToken, aligns[index])
		inline := state.push("inline", "", 0)
		inline.Map = []int{startLine, startLine + 1}
		inline.Content = mdTrim(columns[index])
		inline.Children = []*MarkdownToken{}
		state.push("th_close", "th", -1)
	}
	state.push("tr_close", "tr", -1)
	state.push("thead_close", "thead", -1)
}

// mdTableRenderRow pushes the tokens for one body row of a table.
func mdTableRenderRow(state *mdBlockState, line, columnCount int, columns, aligns []string) {
	rowToken := state.push("tr_open", "tr", 1)
	rowToken.Map = []int{line, line + 1}
	for index := 0; index < columnCount; index++ {
		tdToken := state.push("td_open", "td", 1)
		mdSetAlignAttr(tdToken, aligns[index])
		inline := state.push("inline", "", 0)
		inline.Map = []int{line, line + 1}
		if index < len(columns) {
			inline.Content = mdTrim(columns[index])
		}
		inline.Children = []*MarkdownToken{}
		state.push("td_close", "td", -1)
	}
	state.push("tr_close", "tr", -1)
}

func mdParseSource(src string) []*MarkdownToken {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.ReplaceAll(src, "\x00", "\uFFFD")
	if src == "" {
		return []*MarkdownToken{}
	}
	tokens := make([]*MarkdownToken, 0, 16)
	state := newMDBlockState(src, &mdEnv{}, tokens)
	mdBlockTokenize(state, state.line, state.lineMax)
	tokens = state.tokens
	for _, token := range tokens {
		if token.Type == "inline" {
			if token.Children == nil {
				token.Children = []*MarkdownToken{}
			}
			token.Children = mdInlineParse(token.Content, state.env, token.Children)
		}
	}
	mdTextJoin(tokens)
	return tokens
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
			token.Type = mdText
		}
		if token.Type == mdText && len(newTokens) > 0 && newTokens[len(newTokens)-1].Type == mdText {
			parts := []string{newTokens[len(newTokens)-1].Content, token.Content}
			index++
			for index < len(tokens) {
				next := tokens[index]
				if next.Type == "text_special" {
					next.Type = mdText
				}
				if next.Type != mdText {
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

func (s *mdInlineState) pushPending() {
	token := mdNewToken(mdText, "", 0)
	token.Content = string(s.pending)
	token.Level = s.pendingLevel
	s.tokens = append(s.tokens, token)
	s.tokensMeta = append(s.tokensMeta, nil)
	s.pending = s.pending[:0]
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
	isLastPunct := mdIsMdASCIIPunct(lastChar) || mdIsPunctRune(lastChar)
	isNextPunct := mdIsMdASCIIPunct(nextChar) || mdIsPunctRune(nextChar)
	isLastWhite := mdIsWhiteSpaceRune(lastChar)
	isNextWhite := mdIsWhiteSpaceRune(nextChar)

	leftFlanking := !isNextWhite && (!isNextPunct || isLastWhite || isLastPunct)
	rightFlanking := !isLastWhite && (!isLastPunct || isNextWhite || isNextPunct)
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
		matchEnd, matchStart := mdFindBacktickClose(state.src, pos, maximum, openerLength)
		if matchStart >= 0 {
			mdPushCodeInline(state, marker, pos, matchStart, silent)
			state.pos = matchEnd
			return true
		}
	}
	if !silent {
		state.appendPending(marker...)
	}
	state.pos = pos
	return true
}

// mdFindBacktickClose finds the closing backtick run for a code span opened by
// openerLength backticks after pos. It returns the position after the closing
// run and the index where it starts, or -1, -1 when no close is found.
func mdFindBacktickClose(src []rune, pos, maximum, openerLength int) (int, int) {
	matchEnd := pos
	for {
		matchStart := -1
		for index := matchEnd; index < len(src); index++ {
			if src[index] == '`' {
				matchStart = index
				break
			}
		}
		if matchStart < 0 || matchStart >= maximum {
			return -1, -1
		}
		matchEnd = matchStart + 1
		for matchEnd < len(src) && src[matchEnd] == '`' {
			matchEnd++
		}
		if matchEnd > maximum {
			return -1, -1
		}
		if matchEnd-matchStart == openerLength {
			return matchEnd, matchStart
		}
	}
}

// mdPushCodeInline pushes the code_inline token for a matched backtick span.
func mdPushCodeInline(state *mdInlineState, marker []rune, pos, matchStart int, silent bool) {
	if silent {
		return
	}
	token := state.push("code_inline", "code", 0)
	token.Markup = string(marker)
	content := strings.ReplaceAll(string(state.src[pos:matchStart]), "\n", " ")
	if strings.HasPrefix(content, " ") && strings.HasSuffix(content, " ") && strings.Trim(content, " ") != "" {
		content = content[1 : len(content)-1]
	}
	token.Content = content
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
		token := state.push(mdText, "", 0)
		token.Content = string(ch)
		length--
	}
	for i := 0; i < length; i += 2 {
		token := state.push(mdText, "", 0)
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
		token := state.push(mdText, "", 0)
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
	oldPos := state.pos
	maximum := state.posMax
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
		tail, ok := mdParseInlineLinkTail(state, pos+1, maximum)
		if !ok {
			return false
		}
		parseReference = false
		pos = tail.next
		href = tail.href
		title = tail.title
		if pos >= maximum || state.src[pos] != ')' {
			parseReference = true
		}
		pos++
	}
	if parseReference {
		resolvedPos, refHref, refTitle, ok := mdResolveLinkReference(state, pos, maximum, labelEnd, labelStart)
		if !ok {
			state.pos = oldPos
			return false
		}
		pos = resolvedPos
		href = refHref
		title = refTitle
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

// mdParsedLink is the destination and optional title parsed from the
// parenthesized part of an inline link or image.
type mdParsedLink struct {
	next  int
	href  string
	title string
}

// mdParseInlineLinkTail parses the destination and optional title of an inline
// link after the opening parenthesis. The ok result is false when the input
// ends before the destination. The closing ')' is not consumed: next points at
// it when present.
func mdParseInlineLinkTail(state *mdInlineState, pos, maximum int) (mdParsedLink, bool) {
	pos = mdInlineSkipLinkSpace(state, pos)
	if pos >= maximum {
		return mdParsedLink{}, false
	}
	result := mdParsedLink{}
	res := mdParseLinkDestinationRunes(state.src, pos, state.posMax)
	if res.OK {
		href := mdNormalizeLink(res.Str)
		if mdValidateLink(href) {
			pos = res.Pos
			result.href = href
		}
		start := pos
		pos = mdInlineSkipLinkSpace(state, pos)
		titleRes := mdParseLinkTitleRunes(state.src, pos, state.posMax, nil)
		if pos < maximum && start != pos && titleRes.OK {
			result.title = titleRes.Str
			pos = titleRes.Pos
			pos = mdInlineSkipLinkSpace(state, pos)
		}
	}
	result.next = pos
	return result, true
}

// mdParseInlineImageTail parses the destination and optional title of an inline
// image after the opening parenthesis. The ok result is false when the input
// ends before the destination or the closing ')' is missing.
func mdParseInlineImageTail(state *mdInlineState, pos, maximum int) (mdParsedLink, bool) {
	pos = mdInlineSkipLinkSpace(state, pos)
	if pos >= maximum {
		return mdParsedLink{}, false
	}
	result := mdParsedLink{}
	res := mdParseLinkDestinationRunes(state.src, pos, state.posMax)
	if res.OK {
		href := mdNormalizeLink(res.Str)
		if mdValidateLink(href) {
			pos = res.Pos
			result.href = href
		}
	}
	start := pos
	pos = mdInlineSkipLinkSpace(state, pos)
	titleRes := mdParseLinkTitleRunes(state.src, pos, state.posMax, nil)
	if pos < maximum && start != pos && titleRes.OK {
		result.title = titleRes.Str
		pos = titleRes.Pos
		pos = mdInlineSkipLinkSpace(state, pos)
	}
	if pos >= maximum || state.src[pos] != ')' {
		return mdParsedLink{}, false
	}
	result.next = pos + 1
	return result, true
}

// mdResolveLinkReference resolves the reference part of a link or image (a
// "[label]" or collapsed reference) against the document references. It
// returns the position after the reference, the resolved href and title, and
// whether the reference was found.
func mdResolveLinkReference(state *mdInlineState, pos, maximum, labelEnd, labelStart int) (int, string, string, bool) {
	if state.env.references == nil {
		return pos, "", "", false
	}
	label := ""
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
		return pos, "", "", false
	}
	return pos, ref.Href, ref.Title, true
}

func mdInlineRuleImage(state *mdInlineState, silent bool) bool {
	var href, title string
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
		tail, ok := mdParseInlineImageTail(state, pos+1, maximum)
		if !ok {
			state.pos = oldPos
			return false
		}
		pos = tail.next
		href = tail.href
		title = tail.title
	} else {
		resolvedPos, refHref, refTitle, ok := mdResolveLinkReference(state, pos, maximum, labelEnd, labelStart)
		if !ok {
			state.pos = oldPos
			return false
		}
		pos = resolvedPos
		href = refHref
		title = refTitle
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
			text := state.push(mdText, "", 0)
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
			text := state.push(mdText, "", 0)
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
		return mdInlineEntityDigital(state, pos, silent)
	}
	return mdInlineEntityNamed(state, pos, silent)
}

// mdInlineEntityDigital parses a numeric character reference such as "&#123;"
// or "&#x1F600;".
func mdInlineEntityDigital(state *mdInlineState, pos int, silent bool) bool {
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
		content := "\uFFFD"
		if code >= 0 && code <= unicode.MaxRune && mdIsValidEntityCode(int(code)) {
			content = string(rune(code))
		}
		token := state.push("text_special", "", 0)
		token.Content = content
		token.Markup = match[0]
		token.Info = "entity"
	}
	state.pos += utf8RuneCount(match[0])
	return true
}

// mdInlineEntityNamed parses a named character reference such as "&amp;".
func mdInlineEntityNamed(state *mdInlineState, pos int, silent bool) bool {
	rest := string(state.src[pos:])
	match := mdEntityNamedRe.FindStringSubmatch(rest)
	if match == nil {
		return false
	}
	name := match[1]
	decoded := html.UnescapeString("&" + name + ";")
	if decoded == "&"+name+";" {
		return false
	}
	if !silent {
		token := state.push("text_special", "", 0)
		token.Content = decoded
		token.Markup = match[0]
		token.Info = "entity"
	}
	state.pos += utf8RuneCount(match[0])
	return true
}

func mdProcessDelimiters(_ *mdInlineState, delimiters []*mdDelimiter) {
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
		if state.tokens[endDelim.Token-1].Type == mdText && state.tokens[endDelim.Token-1].Content == "~" {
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
		if token.Type == mdText && curr+1 < maximum && state.tokens[curr+1].Type == mdText {
			parts := []string{token.Content}
			curr++
			for curr < maximum && state.tokens[curr].Type == mdText {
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

// MarkdownElement is the interface implemented by markdown elements. It
// mirrors rich.markdown.MarkdownElement.
//
//nolint:revive // MarkdownElement is the established exported API name.
type MarkdownElement interface {
	Render(console core.Console, options geometry.ConsoleOptions) []core.Segment
	NewLine() bool
	OnEnter(context *MarkdownContext)
	OnText(context *MarkdownContext, text any)
	OnLeave(context *MarkdownContext)
	OnChildClose(context *MarkdownContext, child MarkdownElement) bool
}

// MarkdownElementFactory creates a markdown element for a token.
//
//nolint:revive // MarkdownElementFactory is the established exported API name.
type MarkdownElementFactory func(markdown *Markdown, token *MarkdownToken) MarkdownElement

// markdownElementBase provides the default methods of MarkdownElement.
type markdownElementBase struct{}

func (markdownElementBase) NewLine() bool { return true }

func (markdownElementBase) OnEnter(*MarkdownContext) {}

func (markdownElementBase) OnText(*MarkdownContext, any) {}

func (markdownElementBase) OnLeave(*MarkdownContext) {}

func (markdownElementBase) OnChildClose(*MarkdownContext, MarkdownElement) bool { return true }

func (markdownElementBase) Render(core.Console, geometry.ConsoleOptions) []core.Segment { return nil }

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
	Style stylepkg.Style
	// Text is the text accumulated for the element.
	Text *core.Text
}

// OnEnter enters the element's style and creates its text.
func (t *TextElement) OnEnter(context *MarkdownContext) {
	t.Style = context.EnterStyle(t.StyleName)
	t.Text = core.NewText("", core.WithTextJustify(geometry.JustifyLeft))
}

// OnText appends a string (with the current style) or a [Text] to the element.
func (t *TextElement) OnText(context *MarkdownContext, text any) {
	if t.Text == nil {
		t.Text = core.NewText("", core.WithTextJustify(geometry.JustifyLeft))
	}
	switch value := text.(type) {
	case string:
		t.Text.Append(value, context.CurrentStyle())
	case *core.Text:
		if value != nil {
			t.Text.AppendText(value)
		}
	case core.Text:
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
	Justify geometry.JustifyMethod
}

// NewParagraph creates a Paragraph with the given justification.
func NewParagraph(justify geometry.JustifyMethod) *Paragraph {
	paragraph := &Paragraph{Justify: justify}
	paragraph.StyleName = "markdown.paragraph"
	return paragraph
}

// Render implements [MarkdownElement].
func (p *Paragraph) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	justify := p.Justify
	p.Text.SetJustify(&justify)
	return console.Render(p.Text, &options)
}

// HeadingFormat is the format of a heading. It mirrors
// rich.markdown.HeadingFormat.
type HeadingFormat struct {
	Justify geometry.JustifyMethod
	Style   string
}

// DefaultHeadingFormat returns a HeadingFormat with the Python defaults.
func DefaultHeadingFormat() HeadingFormat {
	return HeadingFormat{Justify: geometry.JustifyLeft, Style: ""}
}

// HeadingLevelAlign maps heading tags to their alignment. It mirrors
// Heading.LEVEL_ALIGN.
var HeadingLevelAlign = map[string]geometry.JustifyMethod{
	"h1": geometry.JustifyCenter,
	"h2": geometry.JustifyLeft,
	"h3": geometry.JustifyLeft,
	"h4": geometry.JustifyLeft,
	"h5": geometry.JustifyLeft,
	"h6": geometry.JustifyLeft,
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
	h.Text = core.NewText("")
	context.EnterStyle(h.StyleName)
}

// Render implements [MarkdownElement].
func (h *Heading) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	text := h.Text.Copy()
	justify, ok := HeadingLevelAlign[h.Tag]
	if !ok {
		justify = geometry.JustifyLeft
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
func (c *CodeBlock) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	code := strings.TrimRightFunc(c.Text.Plain(), unicode.IsSpace)
	syntax := syntaxpkg.NewSyntax(
		code,
		c.LexerName,
		syntaxpkg.WithSyntaxTheme(c.Theme),
		syntaxpkg.WithSyntaxWordWrap(true),
		syntaxpkg.WithSyntaxPadding(1),
	)
	return console.Render(syntax, &options)
}

// BlockQuote is a block quote element. It mirrors rich.markdown.BlockQuote.
type BlockQuote struct {
	TextElement
	// Elements holds the child elements of the quote.
	Elements *core.Renderables
}

// NewBlockQuote creates an empty BlockQuote.
func NewBlockQuote() *BlockQuote {
	blockQuote := &BlockQuote{Elements: core.NewRenderables()}
	blockQuote.StyleName = "markdown.block_quote"
	return blockQuote
}

// OnChildClose collects the child element instead of rendering it.
func (b *BlockQuote) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	b.Elements.Append(child)
	return false
}

// Render implements [MarkdownElement].
func (b *BlockQuote) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	renderOptions := options.UpdateWidth(options.MaxWidth - 4)
	lines := console.RenderLines(b.Elements, &renderOptions, core.WithRenderLinesStyle(b.Style))
	style := b.Style
	newLine := core.SegmentLine()
	padding := core.Segment{Text: "▌ ", Style: &style}
	segments := make([]core.Segment, 0, len(lines)*6)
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
func (h *HorizontalRule) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	style := console.GetStyle("markdown.hr", stylepkg.NullStyle())
	rule := rulepkg.NewRule(nil, rulepkg.WithRuleStyle(style), rulepkg.WithRuleCharacters("-"))
	segments := console.Render(rule, &options)
	segments = append(segments, console.Render(core.NewText(""), &options)...)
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
func (t *TableElement) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	switch value := child.(type) {
	case *TableHeaderElement:
		t.Header = value
	case *TableBodyElement:
		t.Body = value
	default:
		panic(&core.ConsoleError{Message: "Couldn't process markdown table."})
	}
	return false
}

// Render implements [MarkdownElement].
func (t *TableElement) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	table := tablepkg.NewTable(
		tablepkg.WithTableBox(box.SIMPLE),
		tablepkg.WithTablePadEdge(false),
		tablepkg.WithTableStyle("markdown.table.border"),
		tablepkg.WithTableShowEdge(true),
		tablepkg.WithTableCollapsePadding(true),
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
			rowContent := make([]geometry.RenderableType, 0, len(row.Cells))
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
func (t *TableHeaderElement) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	row, ok := child.(*TableRowElement)
	if !ok {
		panic(&core.ConsoleError{Message: "Couldn't process markdown table."})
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
func (t *TableBodyElement) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	row, ok := child.(*TableRowElement)
	if !ok {
		panic(&core.ConsoleError{Message: "Couldn't process markdown table."})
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
func (t *TableRowElement) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	cell, ok := child.(*TableDataElement)
	if !ok {
		panic(&core.ConsoleError{Message: "Couldn't process markdown table."})
	}
	t.Cells = append(t.Cells, cell)
	return false
}

// TableDataElement is the element for td and th. It mirrors
// rich.markdown.TableDataElement.
type TableDataElement struct {
	markdownElementBase
	// Content is the text of the cell.
	Content *core.Text
	// Justify is the justification of the cell.
	Justify geometry.JustifyMethod
}

// NewTableDataElement creates a TableDataElement with the given justification.
func NewTableDataElement(justify geometry.JustifyMethod) *TableDataElement {
	return &TableDataElement{
		Content: core.NewText("", core.WithTextJustify(justify)),
		Justify: justify,
	}
}

// OnText appends text to the cell.
func (t *TableDataElement) OnText(context *MarkdownContext, text any) {
	switch value := text.(type) {
	case string:
		t.Content.Append(value, context.CurrentStyle())
	case *core.Text:
		if value != nil {
			t.Content.AppendText(value)
		}
	case core.Text:
		copied := value
		t.Content.AppendText(&copied)
	}
}

func mdTableDataJustify(token *MarkdownToken) geometry.JustifyMethod {
	style := token.AttrString("style", "")
	if strings.Contains(style, "text-align:right") {
		return geometry.JustifyRight
	}
	if strings.Contains(style, "text-align:center") {
		return geometry.JustifyCenter
	}
	if strings.Contains(style, "text-align:left") {
		return geometry.JustifyLeft
	}
	return geometry.JustifyDefault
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
func (l *ListElement) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	item, ok := child.(*ListItem)
	if !ok {
		panic(&core.ConsoleError{Message: "Couldn't process markdown list."})
	}
	l.Items = append(l.Items, item)
	return false
}

// Render implements [MarkdownElement].
func (l *ListElement) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	segments := make([]core.Segment, 0, len(l.Items)*8)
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
	Elements *core.Renderables
}

// NewListItem creates an empty ListItem.
func NewListItem() *ListItem {
	item := &ListItem{Elements: core.NewRenderables()}
	item.StyleName = "markdown.item"
	return item
}

// OnChildClose collects the child elements of the item.
func (l *ListItem) OnChildClose(_ *MarkdownContext, child MarkdownElement) bool {
	l.Elements.Append(child)
	return false
}

// RenderBullet renders the list item with a bullet.
func (l *ListItem) RenderBullet(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	renderOptions := options.UpdateWidth(options.MaxWidth - 3)
	lines := console.RenderLines(l.Elements, &renderOptions, core.WithRenderLinesStyle(l.Style))
	bulletStyle := console.GetStyle("markdown.item.bullet", stylepkg.NullStyle())
	bullet := core.Segment{Text: " • ", Style: &bulletStyle}
	padding := core.Segment{Text: "   ", Style: &bulletStyle}
	newLine := core.SegmentLine()
	segments := make([]core.Segment, 0, len(lines)*5)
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
func (l *ListItem) RenderNumber(console core.Console, options geometry.ConsoleOptions, number, lastNumber int) []core.Segment {
	numberWidth := len(strconv.Itoa(lastNumber)) + 2
	renderOptions := options.UpdateWidth(options.MaxWidth - numberWidth)
	lines := console.RenderLines(l.Elements, &renderOptions, core.WithRenderLinesStyle(l.Style))
	numberStyle := console.GetStyle("markdown.item.number", stylepkg.NullStyle())
	newLine := core.SegmentLine()
	padding := core.Segment{Text: strings.Repeat(" ", numberWidth), Style: &numberStyle}
	numeral := core.Segment{Text: syntaxpkg.SyntaxRjust(strconv.Itoa(number), numberWidth-1) + " ", Style: &numberStyle}
	segments := make([]core.Segment, 0, len(lines)*5)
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
	link.Text = core.NewText(text)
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
	i.Text = core.NewText("", core.WithTextJustify(geometry.JustifyLeft))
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
func (i *ImageItem) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	linkStyle := stylepkg.NullStyle()
	linkValue := ""
	if i.Link != nil {
		linkValue = *i.Link
	}
	if linkValue == "" {
		linkValue = i.Destination
	}
	if linkValue != "" {
		linkStyle = stylepkg.NewStyle(stylepkg.WithLink(linkValue))
	}
	title := i.Text
	if title == nil || title.Len() == 0 {
		title = core.NewText(mdImageTitle(i.Destination))
	}
	if i.Hyperlinks {
		title.Stylize(linkStyle)
	}
	text := core.TextAssemble([]any{"🌆 ", title, " "}, core.WithTextEnd(""))
	return console.Render(text, &options)
}

// MarkdownContext manages the console render state. It mirrors
// rich.markdown.MarkdownContext.
//
//nolint:revive // MarkdownContext is the established exported API name.
type MarkdownContext struct {
	// Console is the console rendering the markdown.
	Console core.Console
	// Options are the console options for the render.
	Options geometry.ConsoleOptions
	// StyleStack is the stack of active styles.
	StyleStack *stylepkg.StyleStack
	// Stack is the stack of active elements; the top is the last element.
	Stack []MarkdownElement

	syntax *syntaxpkg.Syntax
}

// NewMarkdownContext creates a MarkdownContext. When inlineCodeLexer is not
// empty, inline code and fenced code passed through [MarkdownContext.OnText]
// is highlighted with it using inlineCodeTheme (default "monokai").
func NewMarkdownContext(console core.Console, options geometry.ConsoleOptions, style stylepkg.Style, inlineCodeLexer string, inlineCodeTheme ...string) *MarkdownContext {
	theme := "monokai"
	if len(inlineCodeTheme) > 0 && inlineCodeTheme[0] != "" {
		theme = inlineCodeTheme[0]
	}
	context := &MarkdownContext{
		Console:    console,
		Options:    options,
		StyleStack: stylepkg.NewStyleStack(style),
	}
	if inlineCodeLexer != "" {
		context.syntax = syntaxpkg.NewSyntax("", inlineCodeLexer, syntaxpkg.WithSyntaxTheme(theme))
	}
	return context
}

// CurrentStyle returns the current combined style.
func (c *MarkdownContext) CurrentStyle() stylepkg.Style {
	return c.StyleStack.Current()
}

// Push pushes an element on to the element stack.
func (c *MarkdownContext) Push(element MarkdownElement) {
	c.Stack = append(c.Stack, element)
}

// Pop removes and returns the top element of the element stack.
func (c *MarkdownContext) Pop() MarkdownElement {
	if len(c.Stack) == 0 {
		panic(&core.ConsoleError{Message: "pop from empty stack"})
	}
	element := c.Stack[len(c.Stack)-1]
	c.Stack = c.Stack[:len(c.Stack)-1]
	return element
}

// Top returns the top element of the element stack.
func (c *MarkdownContext) Top() MarkdownElement {
	if len(c.Stack) == 0 {
		panic(&core.ConsoleError{Message: "top from empty stack"})
	}
	return c.Stack[len(c.Stack)-1]
}

// OnText passes text to the element on top of the stack, highlighting it when
// inline code highlighting is enabled. It mirrors MarkdownContext.on_text.
func (c *MarkdownContext) OnText(text string, nodeType string) {
	if (nodeType == mdFence || nodeType == "code_inline") && c.syntax != nil {
		highlightText := c.syntax.Highlight(text)
		highlightText.RStrip()
		assembled := core.TextAssemble([]any{highlightText}, core.WithTextStyle(c.StyleStack.Current()))
		c.Top().OnText(c, assembled)
		return
	}
	c.Top().OnText(c, text)
}

// EnterStyle enters a style context. styleName may be a style name string or
// a [Style].
func (c *MarkdownContext) EnterStyle(styleName any) stylepkg.Style {
	style := c.Console.GetStyle(styleName, stylepkg.NullStyle())
	c.StyleStack.Push(style)
	return c.CurrentStyle()
}

// LeaveStyle leaves the current style context and returns the popped style.
func (c *MarkdownContext) LeaveStyle() stylepkg.Style {
	if popped, ok := c.StyleStack.PopRaw(); ok {
		return popped
	}
	return stylepkg.NullStyle()
}

// MarkdownElements maps markdown-it token types to element factories. It
// mirrors Markdown.elements.
var MarkdownElements = map[string]MarkdownElementFactory{
	"paragraph_open": func(markdown *Markdown, _ *MarkdownToken) MarkdownElement {
		justify := geometry.JustifyLeft
		if markdown.Justify != nil && *markdown.Justify != "" {
			justify = *markdown.Justify
		}
		return NewParagraph(justify)
	},
	"heading_open": func(_ *Markdown, token *MarkdownToken) MarkdownElement {
		return NewHeading(token.Tag)
	},
	mdFence: func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		info := token.Info
		lexerName := info
		if index := strings.Index(info, " "); index >= 0 {
			lexerName = info[:index]
		}
		if lexerName == "" {
			lexerName = mdText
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
			lexerName = mdText
		}
		return NewCodeBlock(lexerName, markdown.CodeTheme)
	},
	"blockquote_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewBlockQuote()
	},
	"hr": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewHorizontalRule()
	},
	"bullet_list_open": func(_ *Markdown, token *MarkdownToken) MarkdownElement {
		return NewListElement(token.Type, mdTokenListStart(token))
	},
	"ordered_list_open": func(_ *Markdown, token *MarkdownToken) MarkdownElement {
		return NewListElement(token.Type, mdTokenListStart(token))
	},
	"list_item_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewListItem()
	},
	"image": func(markdown *Markdown, token *MarkdownToken) MarkdownElement {
		return NewImageItem(token.AttrString("src", ""), markdown.Hyperlinks)
	},
	"table_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewTableElement()
	},
	"tbody_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewTableBodyElement()
	},
	"thead_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewTableHeaderElement()
	},
	"tr_open": func(_ *Markdown, _ *MarkdownToken) MarkdownElement {
		return NewTableRowElement()
	},
	"td_open": func(_ *Markdown, token *MarkdownToken) MarkdownElement {
		return NewTableDataElement(mdTableDataJustify(token))
	},
	"th_open": func(_ *Markdown, token *MarkdownToken) MarkdownElement {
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
	Justify *geometry.JustifyMethod
	// Style is the style applied to the markdown.
	Style geometry.StyleType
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

// MarkdownOptions holds the options used to configure a [Markdown].
//
//nolint:revive // MarkdownOptions is the established exported API name.
type MarkdownOptions struct {
	codeTheme       string
	justify         *geometry.JustifyMethod
	style           geometry.StyleType
	hyperlinks      bool
	inlineCodeLexer *string
	inlineCodeTheme string
}

// MarkdownOption configures a [Markdown] created with [NewMarkdown].
//
//nolint:revive // MarkdownOption is the established exported API name.
type MarkdownOption func(*MarkdownOptions)

// WithMarkdownCodeTheme sets the Pygments theme of code blocks (default
// "monokai").
func WithMarkdownCodeTheme(theme string) MarkdownOption {
	return func(options *MarkdownOptions) { options.codeTheme = theme }
}

// WithMarkdownJustify sets the justification of paragraphs.
func WithMarkdownJustify(justify geometry.JustifyMethod) MarkdownOption {
	return func(options *MarkdownOptions) {
		value := justify
		options.justify = &value
	}
}

// WithMarkdownStyle sets the style applied to the markdown.
func WithMarkdownStyle(style geometry.StyleType) MarkdownOption {
	return func(options *MarkdownOptions) { options.style = style }
}

// WithMarkdownHyperlinks enables or disables clickable links (default true).
func WithMarkdownHyperlinks(hyperlinks bool) MarkdownOption {
	return func(options *MarkdownOptions) { options.hyperlinks = hyperlinks }
}

// WithMarkdownInlineCodeLexer sets the lexer used to highlight inline code.
func WithMarkdownInlineCodeLexer(lexer string) MarkdownOption {
	return func(options *MarkdownOptions) {
		value := lexer
		options.inlineCodeLexer = &value
	}
}

// WithMarkdownInlineCodeTheme sets the theme used for inline code
// highlighting. An empty theme falls back to the code theme.
func WithMarkdownInlineCodeTheme(theme string) MarkdownOption {
	return func(options *MarkdownOptions) { options.inlineCodeTheme = theme }
}

// NewMarkdown creates a Markdown renderable from markup.
func NewMarkdown(markup string, opts ...MarkdownOption) *Markdown {
	options := MarkdownOptions{
		codeTheme:  "monokai",
		style:      "none",
		hyperlinks: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	parsed := mdParseSource(markup)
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
	tokens := mdParseSource(markup)
	return tokens
}

func mdFlattenTokens(tokens []*MarkdownToken) []*MarkdownToken {
	out := make([]*MarkdownToken, 0, len(tokens))
	var walk func(tokens []*MarkdownToken)
	walk = func(tokens []*MarkdownToken) {
		for _, token := range tokens {
			isFence := token.Type == mdFence
			isImage := token.Tag == "img"
			if len(token.Children) > 0 && !isImage && !isFence {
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
func (m *Markdown) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	style := console.GetStyle(m.Style, stylepkg.NullStyle())
	options = options.Update(geometry.WithOptionsHeight(nil))
	inlineCodeLexer := ""
	if m.InlineCodeLexer != nil {
		inlineCodeLexer = *m.InlineCodeLexer
	}
	renderer := &mdRenderState{
		markdown:        m,
		console:         console,
		context:         NewMarkdownContext(console, options, style, inlineCodeLexer, m.InlineCodeTheme),
		elements:        m.Elements,
		inlineStyleTags: m.Inlines,
		newLineSegment:  core.SegmentLine(),
		segments:        make([]core.Segment, 0, 128),
	}
	if renderer.elements == nil {
		renderer.elements = MarkdownElements
	}
	if renderer.inlineStyleTags == nil {
		renderer.inlineStyleTags = MarkdownInlines
	}
	for _, token := range mdFlattenTokens(m.Parsed) {
		renderer.renderToken(token)
	}
	return renderer.segments
}

// mdRenderState holds the state of an in-progress Markdown render.
type mdRenderState struct {
	markdown        *Markdown
	console         core.Console
	context         *MarkdownContext
	elements        map[string]MarkdownElementFactory
	inlineStyleTags map[string]bool
	segments        []core.Segment
	newLine         bool
	newLineSegment  core.Segment
}

// renderToken renders a single markdown token.
func (r *mdRenderState) renderToken(token *MarkdownToken) {
	nodeType := token.Type
	tag := token.Tag
	entering := token.Nesting == 1
	exiting := token.Nesting == -1
	selfClosing := token.Nesting == 0

	switch {
	case nodeType == mdText:
		r.context.OnText(token.Content, nodeType)
	case nodeType == "hardbreak":
		r.context.OnText("\n", nodeType)
	case nodeType == "softbreak":
		r.context.OnText(" ", nodeType)
	case nodeType == "link_open":
		r.renderLinkOpen(token)
	case nodeType == "html_inline":
		r.renderHTMLInline(token)
	case nodeType == "link_close":
		r.renderLinkClose(nodeType)
	case r.inlineStyleTags[tag] && nodeType != mdFence && nodeType != "code_block":
		r.renderInlineStyle(token, nodeType, tag, entering, exiting)
	default:
		r.renderElement(token, nodeType, entering, exiting, selfClosing)
	}
}

// renderLinkOpen handles a link_open token.
func (r *mdRenderState) renderLinkOpen(token *MarkdownToken) {
	href := token.AttrString("href", "")
	if r.markdown.Hyperlinks {
		linkStyle := r.console.GetStyle("markdown.link_url", stylepkg.NullStyle())
		link := stylepkg.NewStyle(stylepkg.WithLink(href))
		linkStyle = linkStyle.Add(&link)
		r.context.EnterStyle(linkStyle)
		return
	}
	text := token.Content
	url := token.AttrString("href", "#")
	r.context.Push(NewLink(text, url))
}

// renderHTMLInline handles the HTML tags that markdown understands directly
// (keyboard shortcut tags); other inline HTML is ignored.
func (r *mdRenderState) renderHTMLInline(token *MarkdownToken) {
	if token.Content == "<kbd>" {
		kbdStyle := r.console.GetStyle("markdown.kbd", stylepkg.MustParseStyle("bold"))
		r.context.EnterStyle(kbdStyle)
		return
	}
	if token.Content == "</kbd>" {
		r.context.LeaveStyle()
	}
}

// renderLinkClose handles a link_close token, rendering the URL as plain text
// after the link text when hyperlinks are disabled.
func (r *mdRenderState) renderLinkClose(nodeType string) {
	if r.markdown.Hyperlinks {
		r.context.LeaveStyle()
		return
	}
	element := r.context.Pop()
	link, ok := element.(*Link)
	if !ok {
		panic(&core.ConsoleError{Message: "Couldn't process markdown link."})
	}
	linkStyle := r.console.GetStyle("markdown.link", stylepkg.NullStyle())
	r.context.EnterStyle(linkStyle)
	r.context.OnText(link.Text.Plain(), nodeType)
	r.context.LeaveStyle()
	r.context.OnText(" (", nodeType)
	linkURLStyle := r.console.GetStyle("markdown.link_url", stylepkg.NullStyle())
	r.context.EnterStyle(linkURLStyle)
	r.context.OnText(link.Href, nodeType)
	r.context.LeaveStyle()
	r.context.OnText(")", nodeType)
}

// renderInlineStyle applies the markdown.<tag> inline style around the token.
func (r *mdRenderState) renderInlineStyle(token *MarkdownToken, nodeType, tag string, entering, exiting bool) {
	switch {
	case entering:
		r.context.EnterStyle("markdown." + tag)
	case exiting:
		r.context.LeaveStyle()
	default:
		r.context.EnterStyle("markdown." + tag)
		if token.Content != "" {
			r.context.OnText(token.Content, nodeType)
		}
		r.context.LeaveStyle()
	}
}

// renderElement handles block elements through their registered
// [MarkdownElement] implementation.
func (r *mdRenderState) renderElement(token *MarkdownToken, nodeType string, entering, exiting, selfClosing bool) {
	var element MarkdownElement
	if factory, ok := r.elements[nodeType]; ok && factory != nil {
		element = factory(r.markdown, token)
	} else {
		element = &UnknownElement{}
	}
	if entering || selfClosing {
		r.context.Push(element)
		element.OnEnter(r.context)
	}
	if exiting {
		element = r.context.Pop()
		r.renderClosedElement(element, true)
	} else if selfClosing {
		r.context.Pop()
		element.OnText(r.context, token.Content)
		r.renderClosedElement(element, nodeType != "inline")
	}
	if exiting || selfClosing {
		element.OnLeave(r.context)
		r.newLine = element.NewLine()
	}
}

// renderClosedElement renders an element that has just been closed, appending
// a newline first when the previous element requested one.
func (r *mdRenderState) renderClosedElement(element MarkdownElement, includeNewLine bool) {
	shouldRender := len(r.context.Stack) == 0 || r.context.Top().OnChildClose(r.context, element)
	if !shouldRender {
		return
	}
	if r.newLine && includeNewLine {
		r.segments = append(r.segments, r.newLineSegment)
	}
	opts := r.context.Options
	r.segments = append(r.segments, r.console.Render(element, &opts)...)
}

// Compile-time interface checks.
var (
	_ core.Renderable = (*Markdown)(nil)
)
