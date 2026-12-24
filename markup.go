package rich

// Port of rich/markup.py.
//
// Rich "console markup" is a lightweight tag language embedded in strings,
// for example "[bold red]Hello[/bold red]". This file parses such strings in
// to [Text] instances with spans. Escaping and error messages follow the
// Python implementation.

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MarkupError is returned when console markup is badly formatted. It mirrors
// rich.errors.MarkupError (which derives from ConsoleError).
type MarkupError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *MarkupError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func newMarkupError(format string, args ...any) *MarkupError {
	return &MarkupError{Message: fmt.Sprintf(format, args...)}
}

// RETags is the regular expression that locates markup tags (and their
// backslash escapes) in a string. It mirrors rich.markup.RE_TAGS:
//
//	((\\*)\[([a-z#/@][^[]*?)])
//
// The sub-matches are, in order: the full match including any backslashes,
// the run of backslashes, and the tag name (with optional "=parameters").
var RETags = regexp.MustCompile(`((\\*)\[([a-z#/@][^[]*?)])`)

// REHandler matches an event handler tag parameter such as "click" or
// "click('dialog', 3)". It mirrors rich.markup.RE_HANDLER. Group 1 is the
// dotted handler name and group 2 is the argument list including parentheses.
//
// Python's \w matches Unicode word characters; the class below spells out the
// equivalent set for Go's RE2 engine.
var REHandler = regexp.MustCompile(`^([\p{L}\p{N}_.]*?)(\(.*?\))?$`)

// Tag is a tag in console markup, for example "bold" or "link=https://...".
// It mirrors rich.markup.Tag (a NamedTuple).
type Tag struct {
	// Name is the tag name, for example "bold".
	Name string
	// Parameters is the text after the first "=" in the tag, or nil when the
	// tag has no parameters (Python's None).
	Parameters *string
}

// NewTag creates a Tag. The parameters argument is optional; when omitted the
// tag has no parameters (Python's parameters=None).
func NewTag(name string, parameters ...string) Tag {
	tag := Tag{Name: name}
	if len(parameters) > 0 {
		value := parameters[0]
		tag.Parameters = &value
	}
	return tag
}

// String returns the string representation of the tag: the name, followed by
// a space and the parameters when present. It mirrors Tag.__str__.
func (t Tag) String() string {
	if t.Parameters == nil {
		return t.Name
	}
	return t.Name + " " + *t.Parameters
}

// Markup returns the markup representation of the tag, for example "[bold]"
// or "[link=https://example.org]". It mirrors the Tag.markup property.
func (t Tag) Markup() string {
	if t.Parameters == nil {
		return "[" + t.Name + "]"
	}
	return "[" + t.Name + "=" + *t.Parameters + "]"
}

// MarkupToken is an element yielded while parsing console markup. Exactly one
// of Text (a run of plain text) or Tag (a markup tag) is populated. It is the
// Go equivalent of the (position, text, tag) tuples produced by
// rich.markup._parse.
type MarkupToken struct {
	// Position is the character (rune) offset in the markup where the token
	// starts. For a tag it is the offset of the "[" (after any backslashes).
	Position int
	// Text is the plain text of the token. It is empty for tag tokens.
	Text string
	// Tag is the parsed tag, or nil for plain text tokens.
	Tag *Tag
}

// IsText reports whether the token carries plain text rather than a tag.
func (t MarkupToken) IsText() bool { return t.Tag == nil }

// ParseMarkup parses markup in to a slice of tokens. It mirrors
// rich.markup._parse.
//
// Each token holds the rune position where it occurred, either some plain
// text or a tag. Backslash escapes are resolved: an escaped tag is returned as
// plain text and pairs of backslashes are returned as literal backslashes.
func ParseMarkup(markup string) []MarkupToken {
	tokens := make([]MarkupToken, 0)
	byteToRune := textByteRuneOffsets(markup)
	position := 0 // byte offset of the next unconsumed character

	for _, match := range RETags.FindAllStringSubmatchIndex(markup, -1) {
		startByte, endByte := match[0], match[1]
		startRune := byteToRune[startByte]
		if startByte > position {
			tokens = append(tokens, MarkupToken{
				Position: startRune,
				Text:     markup[position:startByte],
			})
		}
		fullText := markup[startByte:endByte]
		escapes := markup[match[4]:match[5]]
		tagText := markup[match[6]:match[7]]

		if escapes != "" {
			backslashes := len(escapes) / 2
			escaped := len(escapes) % 2
			if backslashes > 0 {
				// Literal backslashes.
				tokens = append(tokens, MarkupToken{
					Position: startRune,
					Text:     strings.Repeat("\\", backslashes),
				})
				startRune += backslashes * 2
			}
			if escaped == 1 {
				// Escape of tag: the tag text is literal.
				tokens = append(tokens, MarkupToken{
					Position: startRune,
					Text:     fullText[len(escapes):],
				})
				position = endByte
				continue
			}
		}

		name, equals, parameters := partitionString(tagText, "=")
		tag := Tag{Name: name}
		if equals {
			value := parameters
			tag.Parameters = &value
		}
		tagCopy := tag
		tokens = append(tokens, MarkupToken{
			Position: startRune,
			Tag:      &tagCopy,
		})
		position = endByte
	}
	if position < len(markup) {
		tokens = append(tokens, MarkupToken{
			Position: byteToRune[position],
			Text:     markup[position:],
		})
	}
	return tokens
}

// TokenizeMarkup is an alias for [ParseMarkup]. It is provided for callers
// that think of markup parsing as tokenization; rich.markup._parse is the
// authoritative implementation.
func TokenizeMarkup(markup string) []MarkupToken {
	return ParseMarkup(markup)
}

// partitionString mirrors Python's str.partition: it splits s around the
// first occurrence of sep.
func partitionString(s, sep string) (before string, found bool, after string) {
	if index := strings.Index(s, sep); index >= 0 {
		return s[:index], true, s[index+len(sep):]
	}
	return s, false, ""
}

// markupEscapeRegex is the pattern used by rich.markup.escape. Unlike
// RE_TAGS it has no outer capture group; group 1 is the run of backslashes
// and group 2 is the complete tag-like text (including the closing "]").
var markupEscapeRegex = regexp.MustCompile(`(\\*)(\[[a-z#/@][^[]*?\])`)

// EscapeMarkup escapes text so that it won't be interpreted as markup. It
// mirrors rich.markup.escape.
//
// Square brackets that would start a tag are escaped with a backslash and any
// existing backslashes before them are doubled. A single trailing backslash is
// also doubled so that the escaped text can be safely embedded in markup.
func EscapeMarkup(markup string) string {
	matches := markupEscapeRegex.FindAllStringSubmatchIndex(markup, -1)
	if len(matches) > 0 {
		var builder strings.Builder
		last := 0
		for _, match := range matches {
			builder.WriteString(markup[last:match[0]])
			backslashes := markup[match[2]:match[3]]
			builder.WriteString(backslashes)
			builder.WriteString(backslashes)
			builder.WriteString(`\`)
			builder.WriteString(markup[match[4]:match[5]])
			last = match[1]
		}
		builder.WriteString(markup[last:])
		markup = builder.String()
	}
	if strings.HasSuffix(markup, `\`) && !strings.HasSuffix(markup, `\\`) {
		return markup + `\`
	}
	return markup
}

// RenderMarkup renders console markup in to a Text instance. It mirrors
// rich.markup.render.
//
// style is used as the base style of the returned text. When emoji is true,
// emoji codes such as ":smile:" are replaced with their unicode characters;
// emojiVariant ("text", "emoji" or "") selects the variation selector used for
// emoji codes without an explicit variant. In strings that contain tags the
// variant is not applied, matching Python rich.
//
// A *MarkupError is returned if the markup is malformed.
func RenderMarkup(markup string, style StyleType, emoji bool, emojiVariant EmojiVariant) (*Text, error) {
	if !strings.ContainsRune(markup, '[') {
		if emoji {
			return NewText(EmojiReplace(markup, emojiVariant), WithTextStyle(style)), nil
		}
		return NewText(markup, WithTextStyle(style)), nil
	}

	text := NewText("", WithTextStyle(style))
	spans := make([]Span, 0)
	type styleStackEntry struct {
		start int
		tag   Tag
	}
	var styleStack []styleStackEntry

	popStyle := func(styleName string) (styleStackEntry, bool) {
		for index := len(styleStack) - 1; index >= 0; index-- {
			if styleStack[index].tag.Name == styleName {
				entry := styleStack[index]
				styleStack = append(styleStack[:index], styleStack[index+1:]...)
				return entry, true
			}
		}
		return styleStackEntry{}, false
	}

	for _, token := range ParseMarkup(markup) {
		if token.Tag == nil {
			// Handle open brace escapes, where the brace is not part of a tag.
			plainText := strings.ReplaceAll(token.Text, `\[`, "[")
			if emoji {
				plainText = EmojiReplace(plainText)
			}
			text.Append(plainText)
			continue
		}

		tag := token.Tag
		if strings.HasPrefix(tag.Name, "/") {
			// Closing tag.
			styleName := strings.TrimFunc(tag.Name[1:], unicode.IsSpace)
			var start int
			var openTag Tag
			if styleName != "" {
				// Explicit close.
				styleName = NormalizeStyle(styleName)
				entry, ok := popStyle(styleName)
				if !ok {
					return nil, newMarkupError(
						"closing tag '%s' at position %d doesn't match any open tag",
						tag.Markup(), token.Position,
					)
				}
				start, openTag = entry.start, entry.tag
			} else {
				// Implicit close.
				if len(styleStack) == 0 {
					return nil, newMarkupError(
						"closing tag '[/]' at position %d has nothing to close",
						token.Position,
					)
				}
				entry := styleStack[len(styleStack)-1]
				styleStack = styleStack[:len(styleStack)-1]
				start, openTag = entry.start, entry.tag
			}

			if strings.HasPrefix(openTag.Name, "@") {
				metaParams, err := markupMetaParams(openTag)
				if err != nil {
					return nil, err
				}
				metaStyle := NewStyle(WithMeta(map[string]any{openTag.Name: metaParams}))
				spans = append(spans, Span{Start: start, End: text.Len(), Style: metaStyle})
			} else {
				spanStyle := openTag.String()
				if spanStyle != "" {
					spans = append(spans, Span{Start: start, End: text.Len(), Style: spanStyle})
				}
			}
			continue
		}

		// Opening tag.
		normalized := NormalizeStyle(tag.Name)
		styleStack = append(styleStack, styleStackEntry{
			start: text.Len(),
			tag:   Tag{Name: normalized, Parameters: tag.Parameters},
		})
	}

	// Close any unclosed tags at the end of the text.
	textLength := text.Len()
	for len(styleStack) > 0 {
		entry := styleStack[len(styleStack)-1]
		styleStack = styleStack[:len(styleStack)-1]
		if spanStyle := entry.tag.String(); spanStyle != "" {
			spans = append(spans, Span{Start: entry.start, End: textLength, Style: spanStyle})
		}
	}

	// Python: sorted(spans[::-1], key=attrgetter("start")). The reverse means
	// spans with the same start offset end up in reverse creation order.
	for i, j := 0, len(spans)-1; i < j; i, j = i+1, j-1 {
		spans[i], spans[j] = spans[j], spans[i]
	}
	sort.SliceStable(spans, func(i, j int) bool {
		return spans[i].Start < spans[j].Start
	})
	text.SetSpans(spans)
	return text, nil
}

// markupMetaParams evaluates the parameters of an event tag (a tag whose name
// starts with "@") and returns the value stored in the span style's meta map.
// It mirrors the literal_eval handling in rich.markup.render.
func markupMetaParams(openTag Tag) (any, error) {
	if openTag.Parameters == nil || *openTag.Parameters == "" {
		return Tuple{}, nil
	}
	handlerName := ""
	parameters := strings.TrimFunc(*openTag.Parameters, unicode.IsSpace)
	if match := REHandler.FindStringSubmatch(parameters); match != nil {
		handlerName = match[1]
		if match[2] == "" {
			parameters = "()"
		} else {
			parameters = match[2]
		}
	}

	value, err := markupLiteralEval(parameters)
	if err != nil {
		if syntaxErr, ok := err.(*markupSyntaxError); ok {
			return nil, newMarkupError(
				"error parsing %s in %s; %s",
				colorPyRepr(parameters), colorPyRepr(*openTag.Parameters), syntaxErr.msg,
			)
		}
		return nil, newMarkupError("error parsing %s; %s", colorPyRepr(*openTag.Parameters), err.Error())
	}

	if handlerName != "" {
		var args any
		if tuple, ok := value.(Tuple); ok {
			args = tuple
		} else {
			args = Tuple{value}
		}
		return Tuple{handlerName, args}, nil
	}
	return value, nil
}

// ---------------------------------------------------------------------------
// A small Python literal evaluator, equivalent to ast.literal_eval for the
// parameter values accepted by event tags.
// ---------------------------------------------------------------------------

// Tuple is the Go representation of a Python tuple produced by literal
// evaluation of markup event parameters (for example ("close", ("dialog",))).
type Tuple []any

// Set is the Go representation of a Python set produced by literal evaluation
// of markup event parameters.
type Set []any

// ellipsisType is the type of the Ellipsis sentinel returned for the literal
// "...".
type ellipsisType struct{}

// Ellipsis is the value of the "..." literal (Python's Ellipsis).
var Ellipsis = ellipsisType{}

func (ellipsisType) String() string { return "Ellipsis" }

// markupSyntaxError represents a Python SyntaxError raised while parsing a
// literal. In markup rendering it produces an error message that quotes both
// the offending parameter and the original tag parameters.
type markupSyntaxError struct {
	msg string
}

func (e *markupSyntaxError) Error() string { return e.msg }

// markupLiteralError represents the ValueError raised by ast.literal_eval
// when the source parses but is not a literal (for example a function call or
// a variable name).
type markupLiteralError struct {
	msg string
}

func (e *markupLiteralError) Error() string { return e.msg }

// Kind tags for parsed literal nodes, used to apply ast.literal_eval's type
// rules for unary and binary operations.
const (
	literalKindOther = iota
	literalKindInt
	literalKindFloat
	literalKindComplex
	literalKindBool
	literalKindString
	literalKindBytes
)

type binaryOp struct {
	token   string
	astName string
}

// Bytes is the Go representation of a Python bytes literal. A defined string
// type is used (rather than []byte) so that bytes values are comparable and
// hashable, like Python bytes objects.
type Bytes string

// TupleKey is a comparable key representing a Python tuple used as a dict key
// in a literal expression. Go maps require comparable keys, so tuples used as
// dict keys are encoded as TupleKey values (the Python-like repr of the tuple).
type TupleKey string

// literalNode is a minimal Python AST node used by the literal evaluator. It
// records enough structure to mirror ast.literal_eval's conversion rules and
// to produce error messages in the same "malformed node or string on line 1:
// <repr>" form as Python.
type literalNode struct {
	nodeType   string
	constValue any
	constKind  int
	// Name, or the attribute name of Attribute.
	name string
	// Tuple, List, Set, Call arguments and BoolOp values.
	elts []literalNode
	// Dict keys and values.
	keys   []literalNode
	values []literalNode
	// Call function.
	funcNode *literalNode
	// Attribute value or Subscript value.
	valueNode *literalNode
	// Subscript slice.
	sliceNode *literalNode
	// UnaryOp operand.
	operand *literalNode
	// BinOp / Compare left operand, or IfExp body.
	left *literalNode
	// BinOp right operand.
	right *literalNode
	// IfExp branches.
	test   *literalNode
	orelse *literalNode
	// Compare operators and comparators.
	ops         []string
	comparators []literalNode
	// Operator name (Add, USub, Not, ...).
	op string
	// Call keyword arguments (nodes of type "keyword").
	keywords []literalNode
	// FormattedValue fields.
	conversion int
	formatSpec *literalNode
	// Description for nodes without a structured representation (Lambda, ...).
	rawDesc string
}

func constantNode(value any, kind int) literalNode {
	return literalNode{nodeType: "Constant", constValue: value, constKind: kind}
}

func tupleNode(elements []literalNode) literalNode {
	return literalNode{nodeType: "Tuple", elts: elements}
}

// astReprDepthLimit is the nesting depth at which Python's ast repr
// abbreviates nested nodes as "Type(...)".
const astReprDepthLimit = 3

// astDesc returns Python's repr() of the equivalent ast node. It is used in
// the error message raised for expressions that are not literals. Python's
// ast AST.__repr__ abbreviates nodes nested three levels deep and abbreviates
// sequences with three or more elements to their first and last element.
func (n *literalNode) astDesc() string { return n.astDescAt(0) }

func (n *literalNode) astDescAt(depth int) string {
	if n == nil {
		return "None"
	}
	if depth >= astReprDepthLimit {
		return n.nodeType + "(...)"
	}
	child := depth + 1
	sequence := func(nodes []literalNode) string {
		return markupNodeListDescAt(nodes, child)
	}
	operator := func(name string) string {
		if child >= astReprDepthLimit {
			return name + "(...)"
		}
		return name + "()"
	}
	ctxDesc := operator("Load")
	switch n.nodeType {
	case "Constant":
		return "Constant(value=" + markupPyRepr(n.constValue) + ", kind=None)"
	case "Name":
		return "Name(id=" + colorPyRepr(n.name) + ", ctx=" + ctxDesc + ")"
	case "Attribute":
		return "Attribute(value=" + n.valueNode.astDescAt(child) + ", attr=" + colorPyRepr(n.name) + ", ctx=" + ctxDesc + ")"
	case "Subscript":
		return "Subscript(value=" + n.valueNode.astDescAt(child) + ", slice=" + n.sliceNode.astDescAt(child) + ", ctx=" + ctxDesc + ")"
	case "Call":
		keywords := make([]string, len(n.keywords))
		for index := range n.keywords {
			keywords[index] = n.keywords[index].astDescAt(child)
		}
		return "Call(func=" + n.funcNode.astDescAt(child) + ", args=[" + sequence(n.elts) + "], keywords=[" + strings.Join(keywords, ", ") + "])"
	case "keyword":
		return "keyword(arg=" + colorPyRepr(n.name) + ", value=" + n.valueNode.astDescAt(child) + ")"
	case "UnaryOp":
		return "UnaryOp(op=" + operator(n.op) + ", operand=" + n.operand.astDescAt(child) + ")"
	case "BinOp":
		return "BinOp(left=" + n.left.astDescAt(child) + ", op=" + operator(n.op) + ", right=" + n.right.astDescAt(child) + ")"
	case "BoolOp":
		return "BoolOp(op=" + operator(n.op) + ", values=[" + sequence(n.elts) + "])"
	case "Compare":
		opParts := make([]string, len(n.ops))
		for index, op := range n.ops {
			opParts[index] = operator(op)
		}
		opsDesc := strings.Join(opParts, ", ")
		if len(n.ops) > 2 {
			opsDesc = opParts[0] + ", ..., " + opParts[len(opParts)-1]
		}
		return "Compare(left=" + n.left.astDescAt(child) + ", ops=[" + opsDesc + "], comparators=[" + sequence(n.comparators) + "])"
	case "IfExp":
		return "IfExp(test=" + n.test.astDescAt(child) + ", body=" + n.left.astDescAt(child) + ", orelse=" + n.orelse.astDescAt(child) + ")"
	case "Tuple":
		return "Tuple(elts=[" + sequence(n.elts) + "], ctx=" + ctxDesc + ")"
	case "List":
		return "List(elts=[" + sequence(n.elts) + "], ctx=" + ctxDesc + ")"
	case "Set":
		return "Set(elts=[" + sequence(n.elts) + "])"
	case "Dict":
		return "Dict(keys=[" + sequence(n.keys) + "], values=[" + sequence(n.values) + "])"
	case "JoinedStr":
		return "JoinedStr(values=[" + sequence(n.elts) + "])"
	case "Starred":
		return "Starred(value=" + n.valueNode.astDescAt(child) + ", ctx=" + ctxDesc + ")"
	case "FormattedValue":
		spec := "None"
		if n.formatSpec != nil {
			spec = n.formatSpec.astDescAt(child)
		}
		return "FormattedValue(value=" + n.valueNode.astDescAt(child) + ", conversion=" + strconv.Itoa(n.conversion) + ", format_spec=" + spec + ")"
	case "Lambda":
		return n.rawDesc
	}
	return n.rawDesc
}

func markupNodeListDescAt(nodes []literalNode, depth int) string {
	if len(nodes) > 2 {
		return nodes[0].astDescAt(depth) + ", ..., " + nodes[len(nodes)-1].astDescAt(depth)
	}
	parts := make([]string, len(nodes))
	for index := range nodes {
		parts[index] = nodes[index].astDescAt(depth)
	}
	return strings.Join(parts, ", ")
}

// markupPyRepr formats a literal value the way Python's repr does (for the
// value types produced by the literal evaluator).
func markupPyRepr(value any) string {
	switch v := value.(type) {
	case nil:
		return "None"
	case bool:
		if v {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(v)
	case float64:
		return stylePyFloatRepr(v)
	case complex128:
		return markupComplexRepr(v)
	case string:
		return colorPyRepr(v)
	case Bytes:
		return "b" + colorPyRepr(string(v))
	case ellipsisType:
		return "Ellipsis"
	default:
		return fmt.Sprint(value)
	}
}

func markupComplexRepr(value complex128) string {
	realPart, imagPart := real(value), imag(value)
	component := func(f float64) string {
		return strings.TrimSuffix(stylePyFloatRepr(f), ".0")
	}
	if realPart == 0 && !math.Signbit(realPart) {
		return component(imagPart) + "j"
	}
	sign := "+"
	if imagPart < 0 || (imagPart == 0 && math.Signbit(imagPart)) {
		sign = "-"
		imagPart = -imagPart
	}
	return "(" + component(realPart) + sign + component(imagPart) + "j)"
}

func newMalformedError(node *literalNode) error {
	return &markupLiteralError{msg: "malformed node or string on line 1: " + node.astDesc()}
}

// convertLiteralNode mirrors ast.literal_eval's _convert_literal: it turns a
// parsed expression node in to a Go value, or returns the error that Python
// raises for a non-literal expression.
func convertLiteralNode(node *literalNode) (any, error) {
	switch node.nodeType {
	case "Constant":
		return node.constValue, nil
	case "Tuple":
		values := make(Tuple, len(node.elts))
		for index := range node.elts {
			value, err := convertLiteralNode(&node.elts[index])
			if err != nil {
				return nil, err
			}
			values[index] = value
		}
		return values, nil
	case "List":
		values := make([]any, len(node.elts))
		for index := range node.elts {
			value, err := convertLiteralNode(&node.elts[index])
			if err != nil {
				return nil, err
			}
			values[index] = value
		}
		return values, nil
	case "Set":
		values := make(Set, 0, len(node.elts))
		for index := range node.elts {
			value, err := convertLiteralNode(&node.elts[index])
			if err != nil {
				return nil, err
			}
			if err := markupCheckHashable(value, "set element"); err != nil {
				return nil, err
			}
			duplicate := false
			for _, existing := range values {
				if reflect.DeepEqual(existing, value) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				values = append(values, value)
			}
		}
		return values, nil
	case "Dict":
		convertedKeys := make([]any, len(node.keys))
		convertedValues := make([]any, len(node.values))
		allStrings := true
		for index := range node.keys {
			key, err := convertLiteralNode(&node.keys[index])
			if err != nil {
				return nil, err
			}
			value, err := convertLiteralNode(&node.values[index])
			if err != nil {
				return nil, err
			}
			if err := markupCheckHashable(key, "dict key"); err != nil {
				return nil, err
			}
			if _, ok := key.(string); !ok {
				allStrings = false
			}
			convertedKeys[index] = key
			convertedValues[index] = value
		}
		if allStrings {
			result := make(map[string]any, len(convertedKeys))
			for index, key := range convertedKeys {
				result[key.(string)] = convertedValues[index]
			}
			return result, nil
		}
		result := make(map[any]any, len(convertedKeys))
		for index, key := range convertedKeys {
			mapKey, err := markupDictKey(key)
			if err != nil {
				return nil, err
			}
			result[mapKey] = convertedValues[index]
		}
		return result, nil
	case "UnaryOp":
		if (node.op == "UAdd" || node.op == "USub") && node.operand.nodeType == "Constant" {
			switch value := node.operand.constValue.(type) {
			case int:
				if node.op == "USub" {
					value = -value
				}
				return value, nil
			case float64:
				if node.op == "USub" {
					value = -value
				}
				return value, nil
			case complex128:
				if node.op == "USub" {
					value = -value
				}
				return value, nil
			}
		}
		return nil, newMalformedError(node)
	case "BinOp":
		if node.op != "Add" && node.op != "Sub" {
			return nil, newMalformedError(node)
		}
		if node.left.nodeType != "Constant" && node.left.nodeType != "UnaryOp" {
			return nil, newMalformedError(node)
		}
		if node.right.nodeType != "Constant" || node.right.constKind != literalKindComplex {
			return nil, newMalformedError(node)
		}
		leftValue, err := convertLiteralNode(node.left)
		if err != nil {
			return nil, err
		}
		var leftComplex complex128
		switch value := leftValue.(type) {
		case int:
			leftComplex = complex(float64(value), 0)
		case float64:
			leftComplex = complex(value, 0)
		default:
			return nil, newMalformedError(node)
		}
		rightComplex, ok := node.right.constValue.(complex128)
		if !ok {
			return nil, newMalformedError(node)
		}
		if node.op == "Add" {
			return leftComplex + rightComplex, nil
		}
		return leftComplex - rightComplex, nil
	case "Call":
		if node.funcNode != nil && node.funcNode.nodeType == "Name" &&
			node.funcNode.name == "set" && len(node.elts) == 0 {
			return Set{}, nil
		}
		return nil, newMalformedError(node)
	}
	return nil, newMalformedError(node)
}

// markupUnhashableKind returns the type name of the first unhashable value
// contained in value (recursing in to tuples), and whether value is hashable.
func markupUnhashableKind(value any) (string, bool) {
	switch v := value.(type) {
	case nil, bool, int, float64, complex128, string, Bytes:
		return "", true
	case Tuple:
		for _, element := range v {
			if inner, ok := markupUnhashableKind(element); !ok {
				return inner, false
			}
		}
		return "", true
	}
	return markupPyTypeName(value), false
}

// markupCheckHashable validates that a converted literal can be used as a
// Python set element or dict key. The messages mirror Python 3.15.
func markupCheckHashable(value any, context string) error {
	if offending, ok := markupUnhashableKind(value); !ok {
		outer := markupPyTypeName(value)
		return &markupLiteralError{msg: "cannot use '" + outer + "' as a " + context + " (unhashable type: '" + offending + "')"}
	}
	return nil
}

// markupDictKey converts a hashable Python literal in to a comparable Go map
// key. Tuples are encoded as TupleKey values (their Python-like repr).
func markupDictKey(value any) (any, error) {
	if tuple, ok := value.(Tuple); ok {
		return TupleKey(markupValueRepr(tuple)), nil
	}
	return value, nil
}

// markupValueRepr formats nested Tuple values (Python repr) for TupleKey.
func markupValueRepr(value any) string {
	switch v := value.(type) {
	case Tuple:
		parts := make([]string, len(v))
		for index, element := range v {
			parts[index] = markupValueRepr(element)
		}
		if len(v) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	default:
		return markupPyRepr(value)
	}
}

type markupLiteralParser struct {
	src        string
	pos        int
	openDelims []byte
}

// unclosedDelimiterError reports EOF while one or more brackets are still
// open, matching CPython's tokenizer message for the innermost opener.
func (p *markupLiteralParser) unclosedDelimiterError() error {
	if len(p.openDelims) > 0 {
		last := p.openDelims[len(p.openDelims)-1]
		return &markupSyntaxError{msg: "'" + string(last) + "' was never closed"}
	}
	return &markupSyntaxError{msg: "invalid syntax"}
}

// unmatchedDelimiterError reports a stray closing bracket at the top level.
func unmatchedDelimiterError(c byte) error {
	return &markupSyntaxError{msg: "unmatched '" + string(c) + "'"}
}

// markupLiteralEval evaluates a Python literal expression. It mirrors
// ast.literal_eval for the expressions accepted there.
func markupLiteralEval(source string) (any, error) {
	parser := &markupLiteralParser{src: source}
	parser.skipSpace()
	if parser.eof() {
		return nil, &markupSyntaxError{msg: "invalid syntax"}
	}
	node, err := parser.parseTopExpression()
	if err != nil {
		return nil, err
	}
	parser.skipSpace()
	if !parser.eof() {
		switch parser.peek() {
		case ')', ']', '}':
			return nil, unmatchedDelimiterError(parser.peek())
		}
		return nil, &markupSyntaxError{msg: "invalid syntax"}
	}
	return convertLiteralNode(&node)
}

func (p *markupLiteralParser) eof() bool { return p.pos >= len(p.src) }

func (p *markupLiteralParser) peek() byte {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

func (p *markupLiteralParser) skipSpace() {
	for p.pos < len(p.src) {
		if p.src[p.pos] == '\\' && p.pos+1 < len(p.src) {
			// Explicit line continuation.
			if p.src[p.pos+1] == '\n' {
				p.pos += 2
				continue
			}
			if p.src[p.pos+1] == '\r' && p.pos+2 < len(p.src) && p.src[p.pos+2] == '\n' {
				p.pos += 3
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(p.src[p.pos:])
		if !unicode.IsSpace(r) {
			break
		}
		p.pos += size
	}
}

// peekKeyword reports whether the source at the current position starts with
// the given keyword (not followed by an identifier character).
func (p *markupLiteralParser) peekKeyword(keyword string) bool {
	if !strings.HasPrefix(p.src[p.pos:], keyword) {
		return false
	}
	next := p.pos + len(keyword)
	if next < len(p.src) {
		r, _ := utf8.DecodeRuneInString(p.src[next:])
		if isIdentifierContinue(r) {
			return false
		}
	}
	return true
}

// matchKeyword skips whitespace and consumes keyword if present.
func (p *markupLiteralParser) matchKeyword(keyword string) bool {
	p.skipSpace()
	if p.peekKeyword(keyword) {
		p.pos += len(keyword)
		return true
	}
	return false
}

// startsExpression reports whether the current character can start an
// expression (used for Python's "Perhaps you forgot a comma?" hint).
func (p *markupLiteralParser) startsExpression() bool {
	if p.eof() {
		return false
	}
	c := p.peek()
	if c >= '0' && c <= '9' {
		return true
	}
	switch c {
	case '\'', '"', '.', '(', '[', '{', '+', '-', '~':
		return true
	}
	r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
	return r == '_' || unicode.IsLetter(r)
}

// unexpectedTokenError produces the syntax error used when a separator is
// missing inside brackets or parentheses.
func (p *markupLiteralParser) unexpectedTokenError() error {
	if p.peek() == '=' && !strings.HasPrefix(p.src[p.pos:], "==") {
		return &markupSyntaxError{msg: "invalid syntax. Maybe you meant '==' or ':=' instead of '='?"}
	}
	if p.startsExpression() {
		return &markupSyntaxError{msg: "invalid syntax. Perhaps you forgot a comma?"}
	}
	return &markupSyntaxError{msg: "invalid syntax"}
}

// parseTopExpression parses an expression, including a bare tuple such as
// "1, 2" or "1," which Python accepts at the top level.
func (p *markupLiteralParser) parseTopExpression() (literalNode, error) {
	first, err := p.parseExpression()
	if err != nil {
		return literalNode{}, err
	}
	p.skipSpace()
	if p.peek() != ',' {
		return first, nil
	}
	elements := []literalNode{first}
	for p.peek() == ',' {
		p.pos++
		p.skipSpace()
		if p.eof() || p.peek() == ')' || p.peek() == ']' || p.peek() == '}' {
			break
		}
		element, err := p.parseExpression()
		if err != nil {
			return literalNode{}, err
		}
		elements = append(elements, element)
		p.skipSpace()
	}
	return tupleNode(elements), nil
}

// parseExpression parses an expression, including Python's conditional
// expression ("a if b else c").
func (p *markupLiteralParser) parseExpression() (literalNode, error) {
	body, err := p.parseOr()
	if err != nil {
		return literalNode{}, err
	}
	save := p.pos
	if p.matchKeyword("if") {
		test, err := p.parseOr()
		if err != nil {
			return literalNode{}, err
		}
		if !p.matchKeyword("else") {
			return literalNode{}, &markupSyntaxError{msg: "expected 'else' after 'if' expression"}
		}
		orelse, err := p.parseExpression()
		if err != nil {
			return literalNode{}, err
		}
		bodyNode := body
		testNode := test
		orelseNode := orelse
		return literalNode{nodeType: "IfExp", left: &bodyNode, test: &testNode, orelse: &orelseNode}, nil
	}
	p.pos = save
	return body, nil
}

func (p *markupLiteralParser) parseOr() (literalNode, error) {
	first, err := p.parseAnd()
	if err != nil {
		return literalNode{}, err
	}
	values := []literalNode{first}
	for {
		save := p.pos
		if !p.matchKeyword("or") {
			p.pos = save
			break
		}
		value, err := p.parseAnd()
		if err != nil {
			return literalNode{}, err
		}
		values = append(values, value)
	}
	if len(values) == 1 {
		return first, nil
	}
	return literalNode{nodeType: "BoolOp", op: "Or", elts: values}, nil
}

func (p *markupLiteralParser) parseAnd() (literalNode, error) {
	first, err := p.parseNot()
	if err != nil {
		return literalNode{}, err
	}
	values := []literalNode{first}
	for {
		save := p.pos
		if !p.matchKeyword("and") {
			p.pos = save
			break
		}
		value, err := p.parseNot()
		if err != nil {
			return literalNode{}, err
		}
		values = append(values, value)
	}
	if len(values) == 1 {
		return first, nil
	}
	return literalNode{nodeType: "BoolOp", op: "And", elts: values}, nil
}

func (p *markupLiteralParser) parseNot() (literalNode, error) {
	save := p.pos
	if p.matchKeyword("not") {
		operand, err := p.parseNot()
		if err != nil {
			return literalNode{}, err
		}
		operandNode := operand
		return literalNode{nodeType: "UnaryOp", op: "Not", operand: &operandNode}, nil
	}
	p.pos = save
	return p.parseComparison()
}

func (p *markupLiteralParser) parseComparison() (literalNode, error) {
	left, err := p.parseBitOr()
	if err != nil {
		return literalNode{}, err
	}
	ops := []string{}
	comparators := []literalNode{}
	for {
		save := p.pos
		p.skipSpace()
		rest := p.src[p.pos:]
		op := ""
		switch {
		case strings.HasPrefix(rest, "=="):
			op = "Eq"
			p.pos += 2
		case strings.HasPrefix(rest, "!="):
			op = "NotEq"
			p.pos += 2
		case strings.HasPrefix(rest, "<="):
			op = "LtE"
			p.pos += 2
		case strings.HasPrefix(rest, ">="):
			op = "GtE"
			p.pos += 2
		case strings.HasPrefix(rest, "<<"):
			// Shift operator, not a comparison.
		case strings.HasPrefix(rest, "<"):
			op = "Lt"
			p.pos++
		case strings.HasPrefix(rest, ">"):
			op = "Gt"
			p.pos++
		default:
			switch {
			case p.peekKeyword("in"):
				op = "In"
				p.pos += 2
			case p.peekKeyword("not"):
				p.pos += 3
				p.skipSpace()
				if p.peekKeyword("in") {
					op = "NotIn"
					p.pos += 2
				}
			case p.peekKeyword("is"):
				p.pos += 2
				p.skipSpace()
				if p.peekKeyword("not") {
					op = "IsNot"
					p.pos += 3
				} else {
					op = "Is"
				}
			}
		}
		if op == "" {
			p.pos = save
			break
		}
		comparator, err := p.parseBitOr()
		if err != nil {
			return literalNode{}, err
		}
		ops = append(ops, op)
		comparators = append(comparators, comparator)
	}
	if len(ops) == 0 {
		return left, nil
	}
	leftNode := left
	return literalNode{nodeType: "Compare", left: &leftNode, ops: ops, comparators: comparators}, nil
}

func (p *markupLiteralParser) parseLeftAssoc(next func() (literalNode, error), ops []binaryOp) (literalNode, error) {
	left, err := next()
	if err != nil {
		return literalNode{}, err
	}
	for {
		save := p.pos
		p.skipSpace()
		matched := ""
		for _, candidate := range ops {
			if !strings.HasPrefix(p.src[p.pos:], candidate.token) {
				continue
			}
			if candidate.token == "*" && strings.HasPrefix(p.src[p.pos:], "**") {
				continue
			}
			matched = candidate.astName
			p.pos += len(candidate.token)
			break
		}
		if matched == "" {
			p.pos = save
			break
		}
		p.skipSpace()
		right, err := next()
		if err != nil {
			return literalNode{}, err
		}
		leftNode := left
		rightNode := right
		left = literalNode{nodeType: "BinOp", left: &leftNode, right: &rightNode, op: matched}
	}
	return left, nil
}

func (p *markupLiteralParser) parseBitOr() (literalNode, error) {
	return p.parseLeftAssoc(p.parseBitXor, []binaryOp{{"|", "BitOr"}})
}

func (p *markupLiteralParser) parseBitXor() (literalNode, error) {
	return p.parseLeftAssoc(p.parseBitAnd, []binaryOp{{"^", "BitXor"}})
}

func (p *markupLiteralParser) parseBitAnd() (literalNode, error) {
	return p.parseLeftAssoc(p.parseShift, []binaryOp{{"&", "BitAnd"}})
}

func (p *markupLiteralParser) parseShift() (literalNode, error) {
	return p.parseLeftAssoc(p.parseArith, []binaryOp{{"<<", "LShift"}, {">>", "RShift"}})
}

func (p *markupLiteralParser) parseArith() (literalNode, error) {
	return p.parseLeftAssoc(p.parseTerm, []binaryOp{{"+", "Add"}, {"-", "Sub"}})
}

func (p *markupLiteralParser) parseTerm() (literalNode, error) {
	return p.parseLeftAssoc(p.parseUnary, []binaryOp{
		{"//", "FloorDiv"},
		{"*", "Mult"},
		{"/", "Div"},
		{"%", "Mod"},
		{"@", "MatMult"},
	})
}

func (p *markupLiteralParser) parseUnary() (literalNode, error) {
	p.skipSpace()
	switch p.peek() {
	case '+', '-', '~':
		symbol := p.peek()
		p.pos++
		operand, err := p.parseUnary()
		if err != nil {
			return literalNode{}, err
		}
		op := ""
		switch symbol {
		case '+':
			op = "UAdd"
		case '-':
			op = "USub"
		case '~':
			op = "Invert"
		}
		operandNode := operand
		return literalNode{nodeType: "UnaryOp", op: op, operand: &operandNode}, nil
	}
	return p.parsePower()
}

func (p *markupLiteralParser) parsePower() (literalNode, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return literalNode{}, err
	}
	save := p.pos
	p.skipSpace()
	if strings.HasPrefix(p.src[p.pos:], "**") {
		p.pos += 2
		p.skipSpace()
		exponent, err := p.parseUnary()
		if err != nil {
			return literalNode{}, err
		}
		baseNode := base
		exponentNode := exponent
		return literalNode{nodeType: "BinOp", left: &baseNode, right: &exponentNode, op: "Pow"}, nil
	}
	p.pos = save
	return base, nil
}

func (p *markupLiteralParser) parsePostfix() (literalNode, error) {
	node, err := p.parseAtom()
	if err != nil {
		return literalNode{}, err
	}
	for {
		save := p.pos
		p.skipSpace()
		switch p.peek() {
		case '(':
			p.pos++
			args, keywords, err := p.parseCallArgs()
			if err != nil {
				return literalNode{}, err
			}
			funcNode := node
			node = literalNode{nodeType: "Call", funcNode: &funcNode, elts: args, keywords: keywords}
			continue
		case '[':
			p.pos++
			p.openDelims = append(p.openDelims, '[')
			p.skipSpace()
			if p.eof() {
				p.openDelims = p.openDelims[:len(p.openDelims)-1]
				return literalNode{}, &markupSyntaxError{msg: "'[' was never closed"}
			}
			if p.peek() == ']' {
				p.openDelims = p.openDelims[:len(p.openDelims)-1]
				return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
			}
			sliceNode, err := p.parseExpression()
			if err != nil {
				p.openDelims = p.openDelims[:len(p.openDelims)-1]
				return literalNode{}, err
			}
			p.skipSpace()
			if p.peek() == ',' {
				elements := []literalNode{sliceNode}
				for p.peek() == ',' {
					p.pos++
					p.skipSpace()
					if p.eof() || p.peek() == ']' {
						break
					}
					element, err := p.parseExpression()
					if err != nil {
						p.openDelims = p.openDelims[:len(p.openDelims)-1]
						return literalNode{}, err
					}
					elements = append(elements, element)
					p.skipSpace()
				}
				sliceNode = tupleNode(elements)
			}
			if p.eof() {
				p.openDelims = p.openDelims[:len(p.openDelims)-1]
				return literalNode{}, &markupSyntaxError{msg: "'[' was never closed"}
			}
			if p.peek() != ']' {
				p.openDelims = p.openDelims[:len(p.openDelims)-1]
				return literalNode{}, p.unexpectedTokenError()
			}
			p.pos++
			p.openDelims = p.openDelims[:len(p.openDelims)-1]
			valueNode := node
			sliceCopy := sliceNode
			node = literalNode{nodeType: "Subscript", valueNode: &valueNode, sliceNode: &sliceCopy}
			continue
		case '.':
			p.pos++
			p.skipSpace()
			if p.eof() {
				return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
			}
			r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
			if !isIdentifierStart(r) {
				return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
			}
			name := p.readIdentifier()
			valueNode := node
			node = literalNode{nodeType: "Attribute", valueNode: &valueNode, name: name}
			continue
		}
		p.pos = save
		break
	}
	return node, nil
}

func (p *markupLiteralParser) parseCallArgs() ([]literalNode, []literalNode, error) {
	p.openDelims = append(p.openDelims, '(')
	defer func() { p.openDelims = p.openDelims[:len(p.openDelims)-1] }()
	args := make([]literalNode, 0)
	keywords := make([]literalNode, 0)
	p.skipSpace()
	if p.peek() == ')' {
		p.pos++
		return args, keywords, nil
	}
	for {
		p.skipSpace()
		if p.eof() {
			return nil, nil, &markupSyntaxError{msg: "'(' was never closed"}
		}
		if p.peek() == ')' {
			p.pos++
			return args, keywords, nil
		}
		if p.peek() == '*' {
			// Starred arguments are valid syntax but never literals; parse
			// them so the error message can describe the Call.
			star := "*"
			p.pos++
			if p.peek() == '*' {
				star = "**"
				p.pos++
			}
			p.skipSpace()
			value, err := p.parseExpression()
			if err != nil {
				return nil, nil, err
			}
			valueNode := value
			args = append(args, literalNode{nodeType: "Starred", op: star, valueNode: &valueNode})
		} else {
			arg, err := p.parseExpression()
			if err != nil {
				return nil, nil, err
			}
			p.skipSpace()
			if p.peek() == '=' && !strings.HasPrefix(p.src[p.pos:], "==") {
				if arg.nodeType != "Name" {
					return nil, nil, &markupSyntaxError{msg: "expression cannot contain assignment, perhaps you meant '=='?"}
				}
				p.pos++
				p.skipSpace()
				value, err := p.parseExpression()
				if err != nil {
					return nil, nil, err
				}
				valueNode := value
				keywords = append(keywords, literalNode{nodeType: "keyword", name: arg.name, valueNode: &valueNode})
			} else {
				args = append(args, arg)
			}
		}
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.pos++
		case ')':
			p.pos++
			return args, keywords, nil
		default:
			if p.eof() {
				return nil, nil, &markupSyntaxError{msg: "'(' was never closed"}
			}
			return nil, nil, p.unexpectedTokenError()
		}
	}
}

func (p *markupLiteralParser) parseAtom() (literalNode, error) {
	p.skipSpace()
	if p.eof() {
		return literalNode{}, p.unclosedDelimiterError()
	}
	c := p.peek()
	if c == ')' || c == ']' || c == '}' {
		return literalNode{}, unmatchedDelimiterError(c)
	}
	switch {
	case c == '(':
		return p.parseParen()
	case c == '[':
		return p.parseList()
	case c == '{':
		return p.parseBrace()
	case c == '.':
		if strings.HasPrefix(p.src[p.pos:], "...") {
			p.pos += 3
			return constantNode(Ellipsis, literalKindOther), nil
		}
		if p.pos+1 < len(p.src) && isASCIIDigit(p.src[p.pos+1]) {
			return p.parseNumber()
		}
		return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
	case c >= '0' && c <= '9':
		return p.parseNumber()
	case c == '\'' || c == '"':
		return p.parseString()
	}
	if prefix, ok := p.stringPrefixAt(p.pos); ok {
		p.pos += len(prefix)
		return p.parseStringWithPrefix(prefix)
	}
	r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
	if isIdentifierStart(r) {
		return p.parseNameOrKeyword()
	}
	return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
}

// parseParen parses "()", "(expr)" or "(a, b, ...)".
func (p *markupLiteralParser) parseParen() (literalNode, error) {
	p.pos++ // consume '('
	p.openDelims = append(p.openDelims, '(')
	defer func() { p.openDelims = p.openDelims[:len(p.openDelims)-1] }()
	p.skipSpace()
	if p.peek() == '*' {
		if strings.HasPrefix(p.src[p.pos:], "**") {
			return literalNode{}, &markupSyntaxError{msg: "cannot use dict unpacking here"}
		}
		return literalNode{}, &markupSyntaxError{msg: "cannot use starred expression here"}
	}
	if p.peek() == ')' {
		p.pos++
		return tupleNode(nil), nil
	}
	first, err := p.parseExpression()
	if err != nil {
		return literalNode{}, err
	}
	p.skipSpace()
	if p.peek() != ',' {
		if p.eof() {
			return literalNode{}, &markupSyntaxError{msg: "'(' was never closed"}
		}
		if p.peek() != ')' {
			return literalNode{}, p.unexpectedTokenError()
		}
		p.pos++
		return first, nil
	}
	elements := []literalNode{first}
	for p.peek() == ',' {
		p.pos++
		p.skipSpace()
		if p.eof() {
			return literalNode{}, &markupSyntaxError{msg: "'(' was never closed"}
		}
		if p.peek() == ')' {
			break
		}
		element, err := p.parseExpression()
		if err != nil {
			return literalNode{}, err
		}
		elements = append(elements, element)
		p.skipSpace()
		if p.peek() != ',' && p.peek() != ')' {
			if p.eof() {
				return literalNode{}, &markupSyntaxError{msg: "'(' was never closed"}
			}
			return literalNode{}, p.unexpectedTokenError()
		}
	}
	if p.peek() != ')' {
		return literalNode{}, &markupSyntaxError{msg: "'(' was never closed"}
	}
	p.pos++
	return tupleNode(elements), nil
}

// parseList parses "[...]".
func (p *markupLiteralParser) parseList() (literalNode, error) {
	p.pos++ // consume '['
	p.openDelims = append(p.openDelims, '[')
	defer func() { p.openDelims = p.openDelims[:len(p.openDelims)-1] }()
	elements := []literalNode{}
	for {
		p.skipSpace()
		if p.eof() {
			return literalNode{}, &markupSyntaxError{msg: "'[' was never closed"}
		}
		if p.peek() == ']' {
			p.pos++
			break
		}
		element, err := p.parseExpression()
		if err != nil {
			return literalNode{}, err
		}
		elements = append(elements, element)
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return literalNode{nodeType: "List", elts: elements}, nil
		default:
			if p.eof() {
				return literalNode{}, &markupSyntaxError{msg: "'[' was never closed"}
			}
			return literalNode{}, p.unexpectedTokenError()
		}
	}
	return literalNode{nodeType: "List", elts: elements}, nil
}

// parseBrace parses "{}", a dict literal or a set literal.
func (p *markupLiteralParser) parseBrace() (literalNode, error) {
	p.pos++ // consume '{'
	p.openDelims = append(p.openDelims, '{')
	defer func() { p.openDelims = p.openDelims[:len(p.openDelims)-1] }()
	p.skipSpace()
	if p.eof() {
		return literalNode{}, &markupSyntaxError{msg: "'{' was never closed"}
	}
	if p.peek() == '}' {
		p.pos++
		return literalNode{nodeType: "Dict"}, nil
	}
	first, err := p.parseExpression()
	if err != nil {
		return literalNode{}, err
	}
	p.skipSpace()
	if p.peek() == ':' {
		// Dict literal.
		p.pos++
		p.skipSpace()
		if p.eof() {
			return literalNode{}, &markupSyntaxError{msg: "'{' was never closed"}
		}
		if p.peek() == '}' || p.peek() == ',' {
			return literalNode{}, &markupSyntaxError{msg: "expression expected after dictionary key and ':'"}
		}
		firstValue, err := p.parseExpression()
		if err != nil {
			return literalNode{}, err
		}
		keys := []literalNode{first}
		values := []literalNode{firstValue}
		for {
			p.skipSpace()
			if p.eof() {
				return literalNode{}, &markupSyntaxError{msg: "'{' was never closed"}
			}
			switch p.peek() {
			case '}':
				p.pos++
				return literalNode{nodeType: "Dict", keys: keys, values: values}, nil
			case ',':
				p.pos++
				p.skipSpace()
				if p.peek() == '}' {
					p.pos++
					return literalNode{nodeType: "Dict", keys: keys, values: values}, nil
				}
				key, err := p.parseExpression()
				if err != nil {
					return literalNode{}, err
				}
				p.skipSpace()
				if p.peek() != ':' {
					if p.peek() == '=' {
						return literalNode{}, &markupSyntaxError{msg: "invalid syntax. Maybe you meant '==' or ':=' instead of '='?"}
					}
					if p.peek() == '}' || p.peek() == ',' || p.eof() {
						return literalNode{}, &markupSyntaxError{msg: "':' expected after dictionary key"}
					}
					return literalNode{}, p.unexpectedTokenError()
				}
				p.pos++
				p.skipSpace()
				if p.eof() {
					return literalNode{}, &markupSyntaxError{msg: "'{' was never closed"}
				}
				if p.peek() == '}' || p.peek() == ',' {
					return literalNode{}, &markupSyntaxError{msg: "expression expected after dictionary key and ':'"}
				}
				value, err := p.parseExpression()
				if err != nil {
					return literalNode{}, err
				}
				keys = append(keys, key)
				values = append(values, value)
			default:
				return literalNode{}, p.unexpectedTokenError()
			}
		}
	}
	// Set literal.
	elements := []literalNode{first}
	for {
		p.skipSpace()
		if p.eof() {
			return literalNode{}, &markupSyntaxError{msg: "'{' was never closed"}
		}
		switch p.peek() {
		case '}':
			p.pos++
			return literalNode{nodeType: "Set", elts: elements}, nil
		case ',':
			p.pos++
			p.skipSpace()
			if p.peek() == '}' {
				p.pos++
				return literalNode{nodeType: "Set", elts: elements}, nil
			}
			element, err := p.parseExpression()
			if err != nil {
				return literalNode{}, err
			}
			elements = append(elements, element)
		default:
			return literalNode{}, p.unexpectedTokenError()
		}
	}
}

// stringPrefixAt checks whether a string literal starts at position i,
// optionally with a prefix such as r, b, u or f. It returns the prefix and
// whether one was found.
func (p *markupLiteralParser) stringPrefixAt(i int) (string, bool) {
	if i >= len(p.src) {
		return "", false
	}
	if p.src[i] == '\'' || p.src[i] == '"' {
		return "", true
	}
	for _, length := range []int{2, 1} {
		if i+length < len(p.src) {
			prefix := strings.ToLower(p.src[i : i+length])
			if validStringPrefix(prefix) {
				quote := p.src[i+length]
				if quote == '\'' || quote == '"' {
					return prefix, true
				}
			}
		}
	}
	return "", false
}

func validStringPrefix(prefix string) bool {
	switch prefix {
	case "r", "u", "b", "f", "br", "rb", "fr", "rf":
		return true
	}
	return false
}

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func (p *markupLiteralParser) readIdentifier() string {
	start := p.pos
	for p.pos < len(p.src) {
		r, size := utf8.DecodeRuneInString(p.src[p.pos:])
		if !isIdentifierContinue(r) {
			break
		}
		p.pos += size
	}
	return p.src[start:p.pos]
}

// parseNameOrKeyword parses keywords (None, True, False, lambda) and names.
func (p *markupLiteralParser) parseNameOrKeyword() (literalNode, error) {
	name := p.readIdentifier()
	switch name {
	case "None":
		return constantNode(nil, literalKindOther), nil
	case "True":
		return constantNode(true, literalKindBool), nil
	case "False":
		return constantNode(false, literalKindBool), nil
	case "lambda":
		return p.parseLambda()
	case "and", "or", "not", "if", "else", "for", "in", "is", "while", "def",
		"class", "return", "yield", "import", "from", "as", "pass", "break",
		"continue", "try", "except", "finally", "with", "raise", "global",
		"nonlocal", "assert", "del", "async", "await":
		return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
	}
	return literalNode{nodeType: "Name", name: name}, nil
}

// parseLambda parses a lambda expression (only to describe it in error
// messages, as lambdas are never literals).
func (p *markupLiteralParser) parseLambda() (literalNode, error) {
	paramStart := p.pos
	depth := 0
	quote := byte(0)
	colonPos := -1
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if quote != 0 {
			if c == '\\' {
				p.pos += 2
				continue
			}
			if c == quote {
				quote = 0
			}
			p.pos++
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ':':
			if depth == 0 {
				colonPos = p.pos
			}
		}
		if colonPos >= 0 {
			p.pos = colonPos + 1
			break
		}
		p.pos++
	}
	if colonPos < 0 {
		return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
	}
	params := p.src[paramStart:colonPos]
	p.skipSpace()
	body, err := p.parseExpression()
	if err != nil {
		return literalNode{}, err
	}
	argsDesc, defaultsDesc := markupLambdaArguments(params)
	desc := "Lambda(args=arguments(posonlyargs=[], args=[" + argsDesc +
		"], vararg=None, kwonlyargs=[], kw_defaults=[], kwarg=None, defaults=[" + defaultsDesc +
		"]), body=" + body.astDesc() + ")"
	return literalNode{nodeType: "Lambda", rawDesc: desc}, nil
}

// markupSplitTopLevel splits s on sep at bracket/quote nesting depth zero.
func markupSplitTopLevel(s string, sep byte) []string {
	parts := make([]string, 0)
	start := 0
	depth := 0
	quote := byte(0)
	for index := 0; index < len(s); index++ {
		c := s[index]
		if quote != 0 {
			if c == '\\' {
				index++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		default:
			if c == sep && depth == 0 {
				parts = append(parts, s[start:index])
				start = index + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// markupDescForSource parses a short expression and returns its ast repr (or
// a Python repr of the raw text if it cannot be parsed).
func markupDescForSource(source string) string {
	trimmed := strings.TrimSpace(source)
	parser := &markupLiteralParser{src: trimmed}
	parser.skipSpace()
	node, err := parser.parseExpression()
	if err != nil || node.nodeType == "" {
		return colorPyRepr(trimmed)
	}
	return node.astDesc()
}

// markupLambdaArguments formats lambda parameters and defaults for the Lambda
// AST description.
func markupLambdaArguments(params string) (argsDesc, defaultsDesc string) {
	args := make([]string, 0)
	defaults := make([]string, 0)
	for _, rawParam := range markupSplitTopLevel(strings.TrimSpace(params), ',') {
		param := strings.TrimSpace(rawParam)
		if param == "" {
			continue
		}
		param = strings.TrimLeft(param, "*")
		param = strings.TrimSpace(param)
		if param == "" {
			continue
		}
		name := param
		annotation := "None"
		// Find top-level ':' and '='.
		depth := 0
		quote := byte(0)
		colonIndex, equalIndex := -1, -1
		for index := 0; index < len(param); index++ {
			c := param[index]
			if quote != 0 {
				if c == '\\' {
					index++
					continue
				}
				if c == quote {
					quote = 0
				}
				continue
			}
			switch c {
			case '\'', '"':
				quote = c
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				depth--
			case ':':
				if depth == 0 && colonIndex < 0 && equalIndex < 0 {
					colonIndex = index
				}
			case '=':
				if depth == 0 && equalIndex < 0 {
					equalIndex = index
				}
			}
		}
		nameEnd := len(param)
		if colonIndex >= 0 && colonIndex < nameEnd {
			nameEnd = colonIndex
		}
		if equalIndex >= 0 && equalIndex < nameEnd {
			nameEnd = equalIndex
		}
		name = strings.TrimSpace(param[:nameEnd])
		if colonIndex >= 0 {
			end := len(param)
			if equalIndex > colonIndex {
				end = equalIndex
			}
			annotation = markupDescForSource(param[colonIndex+1 : end])
		}
		if equalIndex >= 0 {
			defaults = append(defaults, markupDescForSource(param[equalIndex+1:]))
		}
		args = append(args, "arg(arg="+colorPyRepr(name)+", annotation="+annotation+", type_comment=None)")
	}
	return strings.Join(args, ", "), strings.Join(defaults, ", ")
}

// parseString scans a string literal whose optional prefix has already been
// classified.
func (p *markupLiteralParser) parseString() (literalNode, error) {
	prefix, ok := p.stringPrefixAt(p.pos)
	if !ok {
		return literalNode{}, &markupSyntaxError{msg: "invalid syntax"}
	}
	p.pos += len(prefix)
	return p.parseStringWithPrefix(prefix)
}

// parseStringWithPrefix parses one or more adjacent string literals (Python
// concatenates string literals separated only by whitespace).
func (p *markupLiteralParser) parseStringWithPrefix(prefix string) (literalNode, error) {
	first, err := p.parseOneString(prefix)
	if err != nil {
		return literalNode{}, err
	}
	value := first.constValue
	kind := first.constKind
	isFString := strings.Contains(prefix, "f")
	bytesMode := kind == literalKindBytes
	content := ""
	if isFString {
		content = value.(string)
	}
	for {
		save := p.pos
		p.skipSpace()
		nextPrefix, ok := p.stringPrefixAt(p.pos)
		if !ok {
			p.pos = save
			break
		}
		p.pos += len(nextPrefix)
		next, err := p.parseOneString(nextPrefix)
		if err != nil {
			return literalNode{}, err
		}
		if isFString || strings.Contains(nextPrefix, "f") {
			// Adjacent f-strings form a JoinedStr; only describe it roughly.
			if !isFString {
				content = value.(string)
				isFString = true
			}
			if next.constKind == literalKindBytes {
				return literalNode{}, &markupSyntaxError{msg: "cannot mix bytes and nonbytes literals"}
			}
			nextContent, _ := next.constValue.(string)
			content += nextContent
			continue
		}
		nextBytes := next.constKind == literalKindBytes
		if bytesMode != nextBytes {
			return literalNode{}, &markupSyntaxError{msg: "cannot mix bytes and nonbytes literals"}
		}
		if bytesMode {
			value = value.(Bytes) + next.constValue.(Bytes)
		} else {
			value = value.(string) + next.constValue.(string)
		}
	}
	if isFString {
		return markupFStringNode(content), nil
	}
	return constantNode(value, kind), nil
}

// markupFStringNode builds a JoinedStr node from the content of an f-string.
// Formatted fields are represented with FormattedValue nodes (which are never
// literals, exactly as in Python).
func markupFStringNode(content string) literalNode {
	values := make([]literalNode, 0)
	var literalText strings.Builder
	flush := func() {
		if literalText.Len() > 0 {
			values = append(values, constantNode(literalText.String(), literalKindString))
			literalText.Reset()
		}
	}
	for index := 0; index < len(content); {
		c := content[index]
		if c == '{' && index+1 < len(content) && content[index+1] == '{' {
			literalText.WriteByte('{')
			index += 2
			continue
		}
		if c == '}' && index+1 < len(content) && content[index+1] == '}' {
			literalText.WriteByte('}')
			index += 2
			continue
		}
		if c == '{' {
			depth := 1
			cursor := index + 1
			quote := byte(0)
			for cursor < len(content) && depth > 0 {
				ch := content[cursor]
				if quote != 0 {
					if ch == '\\' {
						cursor += 2
						continue
					}
					if ch == quote {
						quote = 0
					}
					cursor++
					continue
				}
				switch ch {
				case '\'', '"':
					quote = ch
				case '{':
					depth++
				case '}':
					depth--
					if depth == 0 {
						continue
					}
				}
				if depth == 0 {
					break
				}
				cursor++
			}
			field := content[index+1 : cursor]
			flush()
			values = append(values, markupFormattedValueNode(field))
			if cursor < len(content) {
				index = cursor + 1
			} else {
				index = cursor
			}
			continue
		}
		_, size := utf8.DecodeRuneInString(content[index:])
		literalText.WriteString(content[index : index+size])
		index += size
	}
	flush()
	return literalNode{nodeType: "JoinedStr", elts: values}
}

// markupFormattedValueNode builds a FormattedValue node for a replacement
// field in an f-string (for example "x", "x!r" or "x:>10").
func markupFormattedValueNode(field string) literalNode {
	trimmed := strings.TrimSpace(field)
	parser := &markupLiteralParser{src: trimmed}
	parser.skipSpace()
	var exprNode literalNode
	if parser.eof() {
		exprNode = literalNode{nodeType: "Name", name: ""}
	} else if node, err := parser.parseExpression(); err != nil {
		exprNode = literalNode{nodeType: "Name", name: trimmed}
	} else {
		exprNode = node
	}
	parser.skipSpace()
	conversion := -1
	if parser.peek() == '!' {
		parser.pos++
		if parser.pos < len(trimmed) {
			conversion = int(trimmed[parser.pos])
			parser.pos++
		}
		parser.skipSpace()
	}
	var formatSpec *literalNode
	if parser.peek() == ':' {
		specText := trimmed[parser.pos+1:]
		specNode := markupFStringNode(specText)
		formatSpec = &specNode
	}
	valueNode := exprNode
	return literalNode{
		nodeType:   "FormattedValue",
		valueNode:  &valueNode,
		conversion: conversion,
		formatSpec: formatSpec,
	}
}

func (p *markupLiteralParser) parseOneString(prefix string) (literalNode, error) {
	src := p.src
	quote := src[p.pos]
	triple := p.pos+2 < len(src) && src[p.pos+1] == quote && src[p.pos+2] == quote
	if triple {
		p.pos += 3
	} else {
		p.pos++
	}
	raw := strings.Contains(prefix, "r")
	bytesMode := strings.Contains(prefix, "b")
	unterminatedMessage := "unterminated string literal (detected at line 1)"
	if triple {
		unterminatedMessage = "unterminated triple-quoted string literal (detected at line 1)"
	}

	var builder strings.Builder
	var bytesBuilder []byte
	for {
		if p.pos >= len(src) {
			return literalNode{}, &markupSyntaxError{msg: unterminatedMessage}
		}
		c := src[p.pos]
		if triple {
			if c == quote && p.pos+2 < len(src) && src[p.pos+1] == quote && src[p.pos+2] == quote {
				p.pos += 3
				break
			}
		} else {
			if c == quote {
				p.pos++
				break
			}
			if c == '\n' {
				return literalNode{}, &markupSyntaxError{msg: unterminatedMessage}
			}
		}
		if c == '\\' {
			if raw {
				if p.pos+1 >= len(src) {
					return literalNode{}, &markupSyntaxError{msg: unterminatedMessage}
				}
				// In raw strings a backslash escapes the following quote (for
				// tokenizing purposes) but is retained verbatim.
				_, size := utf8.DecodeRuneInString(src[p.pos+1:])
				if bytesMode {
					bytesBuilder = append(bytesBuilder, '\\')
					bytesBuilder = append(bytesBuilder, src[p.pos+1:p.pos+1+size]...)
				} else {
					builder.WriteString(src[p.pos : p.pos+1+size])
				}
				p.pos += 1 + size
				continue
			}
			decoded, nextPos, err := decodePythonEscape(src, p.pos)
			if err != nil {
				return literalNode{}, err
			}
			if bytesMode {
				bytesBuilder = append(bytesBuilder, decoded...)
			} else {
				builder.Write(decoded)
			}
			p.pos = nextPos
			continue
		}
		if bytesMode {
			r, size := utf8.DecodeRuneInString(src[p.pos:])
			if r > 0x7f {
				return literalNode{}, &markupSyntaxError{msg: "bytes can only contain ASCII literal characters"}
			}
			bytesBuilder = append(bytesBuilder, byte(r))
			p.pos += size
			continue
		}
		_, size := utf8.DecodeRuneInString(src[p.pos:])
		builder.WriteString(src[p.pos : p.pos+size])
		p.pos += size
	}
	if bytesMode {
		return constantNode(Bytes(bytesBuilder), literalKindBytes), nil
	}
	return constantNode(builder.String(), literalKindString), nil
}

// decodePythonEscape decodes a backslash escape sequence in a non-raw Python
// string literal starting at the backslash at position pos.
func decodePythonEscape(src string, pos int) ([]byte, int, error) {
	if pos+1 >= len(src) {
		return nil, pos, &markupSyntaxError{msg: "unterminated string literal (detected at line 1)"}
	}
	c := src[pos+1]
	switch c {
	case '\\':
		return []byte{'\\'}, pos + 2, nil
	case '\'':
		return []byte{'\''}, pos + 2, nil
	case '"':
		return []byte{'"'}, pos + 2, nil
	case 'a':
		return []byte{0x07}, pos + 2, nil
	case 'b':
		return []byte{0x08}, pos + 2, nil
	case 'f':
		return []byte{0x0c}, pos + 2, nil
	case 'n':
		return []byte{'\n'}, pos + 2, nil
	case 'r':
		return []byte{'\r'}, pos + 2, nil
	case 't':
		return []byte{'\t'}, pos + 2, nil
	case 'v':
		return []byte{0x0b}, pos + 2, nil
	case '\n':
		// Line continuation.
		return nil, pos + 2, nil
	case '\r':
		if pos+2 < len(src) && src[pos+2] == '\n' {
			return nil, pos + 3, nil
		}
		return nil, pos + 2, nil
	case '0', '1', '2', '3', '4', '5', '6', '7':
		value := 0
		digits := 0
		index := pos + 1
		for digits < 3 && index < len(src) && src[index] >= '0' && src[index] <= '7' {
			value = value*8 + int(src[index]-'0')
			index++
			digits++
		}
		return []byte{byte(value)}, index, nil
	case 'x':
		if pos+3 >= len(src) {
			return nil, pos, &markupSyntaxError{msg: "truncated \\xXX escape"}
		}
		value, err := strconv.ParseUint(src[pos+2:pos+4], 16, 8)
		if err != nil {
			return nil, pos, &markupSyntaxError{msg: "truncated \\xXX escape"}
		}
		return []byte{byte(value)}, pos + 4, nil
	case 'u':
		if pos+5 >= len(src) {
			return nil, pos, &markupSyntaxError{msg: "truncated \\uXXXX escape"}
		}
		value, err := strconv.ParseUint(src[pos+2:pos+6], 16, 32)
		if err != nil {
			return nil, pos, &markupSyntaxError{msg: "truncated \\uXXXX escape"}
		}
		return []byte(string(rune(value))), pos + 6, nil
	case 'U':
		if pos+9 >= len(src) {
			return nil, pos, &markupSyntaxError{msg: "truncated \\UXXXXXXXX escape"}
		}
		value, err := strconv.ParseUint(src[pos+2:pos+10], 16, 32)
		if err != nil || value > unicode.MaxRune {
			return nil, pos, &markupSyntaxError{msg: "illegal Unicode character"}
		}
		return []byte(string(rune(value))), pos + 10, nil
	}
	// Unrecognized escape sequences are left unchanged (as Python does).
	_, size := utf8.DecodeRuneInString(src[pos+1:])
	return []byte(src[pos : pos+1+size]), pos + 1 + size, nil
}

// validDigitRun reports whether a run of digits and underscores is a valid
// Python numeric literal fragment: underscores may only appear between digits
// (optionally directly after a base prefix such as 0x).
func validDigitRun(run string, allowLeadingUnderscore bool) bool {
	if run == "" {
		return false
	}
	if run[0] == '_' {
		if !allowLeadingUnderscore {
			return false
		}
		run = run[1:]
		if run == "" || run[0] == '_' {
			return false
		}
	}
	if run[len(run)-1] == '_' {
		return false
	}
	previousUnderscore := false
	for index := 0; index < len(run); index++ {
		if run[index] == '_' {
			if previousUnderscore {
				return false
			}
			previousUnderscore = true
		} else {
			previousUnderscore = false
		}
	}
	return true
}

const leadingZerosMessage = "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers"

// parseNumber parses integer, floating point, imaginary and based literals.
func (p *markupLiteralParser) parseNumber() (literalNode, error) {
	src := p.src
	start := p.pos
	if src[p.pos] == '0' && p.pos+1 < len(src) {
		switch src[p.pos+1] {
		case 'x', 'X':
			p.pos += 2
			digitsStart := p.pos
			for p.pos < len(src) && (isHexDigit(src[p.pos]) || src[p.pos] == '_') {
				p.pos++
			}
			raw := src[digitsStart:p.pos]
			clean := strings.ReplaceAll(raw, "_", "")
			if !validDigitRun(raw, true) || len(clean) == 0 {
				return literalNode{}, &markupSyntaxError{msg: "invalid hexadecimal literal"}
			}
			value, err := strconv.ParseInt(clean, 16, 64)
			if err != nil || p.atNumberSuffix() {
				return literalNode{}, &markupSyntaxError{msg: "invalid hexadecimal literal"}
			}
			return constantNode(int(value), literalKindInt), nil
		case 'o', 'O':
			p.pos += 2
			digitsStart := p.pos
			for p.pos < len(src) && ((src[p.pos] >= '0' && src[p.pos] <= '7') || src[p.pos] == '_') {
				p.pos++
			}
			if p.pos < len(src) && (src[p.pos] == '8' || src[p.pos] == '9') {
				return literalNode{}, &markupSyntaxError{msg: "invalid digit '" + string(src[p.pos]) + "' in octal literal"}
			}
			raw := src[digitsStart:p.pos]
			clean := strings.ReplaceAll(raw, "_", "")
			if !validDigitRun(raw, true) || len(clean) == 0 {
				return literalNode{}, &markupSyntaxError{msg: "invalid octal literal"}
			}
			value, err := strconv.ParseInt(clean, 8, 64)
			if err != nil {
				return literalNode{}, &markupSyntaxError{msg: "invalid octal literal"}
			}
			if p.atNumberSuffix() {
				r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
				if r >= '0' && r <= '9' {
					return literalNode{}, &markupSyntaxError{msg: "invalid digit '" + string(r) + "' in octal literal"}
				}
				return literalNode{}, &markupSyntaxError{msg: "invalid octal literal"}
			}
			return constantNode(int(value), literalKindInt), nil
		case 'b', 'B':
			p.pos += 2
			digitsStart := p.pos
			for p.pos < len(src) && (src[p.pos] == '0' || src[p.pos] == '1' || src[p.pos] == '_') {
				p.pos++
			}
			if p.pos < len(src) && src[p.pos] >= '2' && src[p.pos] <= '9' {
				return literalNode{}, &markupSyntaxError{msg: "invalid digit '" + string(src[p.pos]) + "' in binary literal"}
			}
			raw := src[digitsStart:p.pos]
			clean := strings.ReplaceAll(raw, "_", "")
			if !validDigitRun(raw, true) || len(clean) == 0 {
				return literalNode{}, &markupSyntaxError{msg: "invalid binary literal"}
			}
			value, err := strconv.ParseInt(clean, 2, 64)
			if err != nil {
				return literalNode{}, &markupSyntaxError{msg: "invalid binary literal"}
			}
			if p.atNumberSuffix() {
				r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
				if r >= '0' && r <= '9' {
					return literalNode{}, &markupSyntaxError{msg: "invalid digit '" + string(r) + "' in binary literal"}
				}
				return literalNode{}, &markupSyntaxError{msg: "invalid binary literal"}
			}
			return constantNode(int(value), literalKindInt), nil
		}
	}

	isFloat := false
	// Integer part (may be empty for literals such as ".5").
	intStart := p.pos
	for p.pos < len(src) && (isASCIIDigit(src[p.pos]) || src[p.pos] == '_') {
		p.pos++
	}
	intRun := src[intStart:p.pos]
	fracRun := ""
	if p.pos < len(src) && src[p.pos] == '.' && !strings.HasPrefix(src[p.pos:], "...") {
		isFloat = true
		p.pos++
		fracStart := p.pos
		for p.pos < len(src) && (isASCIIDigit(src[p.pos]) || src[p.pos] == '_') {
			p.pos++
		}
		fracRun = src[fracStart:p.pos]
	}
	expRun := ""
	if p.pos < len(src) && (src[p.pos] == 'e' || src[p.pos] == 'E') {
		isFloat = true
		p.pos++
		if p.pos < len(src) && (src[p.pos] == '+' || src[p.pos] == '-') {
			p.pos++
		}
		expStart := p.pos
		for p.pos < len(src) && (isASCIIDigit(src[p.pos]) || src[p.pos] == '_') {
			p.pos++
		}
		expRun = src[expStart:p.pos]
		if expRun == "" {
			for p.pos < len(src) {
				r, size := utf8.DecodeRuneInString(src[p.pos:])
				if !isIdentifierContinue(r) {
					break
				}
				p.pos += size
			}
			return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
		}
	}
	if intRun != "" && !validDigitRun(intRun, false) {
		return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
	}
	if fracRun != "" && !validDigitRun(fracRun, false) {
		return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
	}
	if expRun != "" && !validDigitRun(expRun, false) {
		return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
	}
	nextIsImaginary := p.pos < len(src) && (src[p.pos] == 'j' || src[p.pos] == 'J')
	cleanInt := strings.ReplaceAll(intRun, "_", "")
	if !isFloat && !nextIsImaginary && len(cleanInt) > 1 && cleanInt[0] == '0' && strings.Trim(cleanInt, "0") != "" {
		return literalNode{}, &markupSyntaxError{msg: leadingZerosMessage}
	}
	imaginary := false
	if nextIsImaginary {
		imaginary = true
		p.pos++
		if p.pos < len(src) {
			r, _ := utf8.DecodeRuneInString(src[p.pos:])
			if isIdentifierContinue(r) {
				for p.pos < len(src) {
					r2, size := utf8.DecodeRuneInString(src[p.pos:])
					if !isIdentifierContinue(r2) {
						break
					}
					p.pos += size
				}
				return literalNode{}, &markupSyntaxError{msg: "invalid imaginary literal"}
			}
		}
	} else if p.pos < len(src) {
		r, _ := utf8.DecodeRuneInString(src[p.pos:])
		if isIdentifierContinue(r) {
			// Something like "123abc": not a valid literal.
			for p.pos < len(src) {
				r2, size := utf8.DecodeRuneInString(src[p.pos:])
				if !isIdentifierContinue(r2) {
					break
				}
				p.pos += size
			}
			return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
		}
	}
	text := strings.ReplaceAll(src[start:p.pos], "_", "")
	if imaginary {
		text = text[:len(text)-1]
	}
	if imaginary || isFloat {
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			// Out of range values become +/-Inf, as in Python's float().
			if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
				if strings.HasPrefix(text, "-") {
					value = math.Inf(-1)
				} else {
					value = math.Inf(1)
				}
			} else {
				return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
			}
		}
		if imaginary {
			return constantNode(complex(0, value), literalKindComplex), nil
		}
		return constantNode(value, literalKindFloat), nil
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			floatValue, floatErr := strconv.ParseFloat(text, 64)
			if floatErr == nil {
				return constantNode(floatValue, literalKindFloat), nil
			}
		}
		return literalNode{}, &markupSyntaxError{msg: "invalid decimal literal"}
	}
	return constantNode(int(value), literalKindInt), nil
}

func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

// atNumberSuffix reports whether the character at the current position is an
// identifier character, which makes a numeric literal invalid (for example
// "0x1fj").
func (p *markupLiteralParser) atNumberSuffix() bool {
	if p.pos >= len(p.src) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
	return isIdentifierContinue(r)
}

func markupPyTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case int:
		return "int"
	case float64:
		return "float"
	case complex128:
		return "complex"
	case string:
		return "str"
	case Bytes:
		return "bytes"
	case Tuple:
		return "tuple"
	case Set:
		return "set"
	case []any:
		return "list"
	case map[string]any, map[any]any:
		return "dict"
	case ellipsisType:
		return "ellipsis"
	default:
		return fmt.Sprintf("%T", value)
	}
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

var _ error = (*MarkupError)(nil)
