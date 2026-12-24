package rich

// Port of rich/pretty.py.
//
// Pretty pretty prints Go values in a Python-like repr format, expanding
// containers on to multiple lines when they do not fit within the available
// width.
//
// Go has no Python object model, so the traversal maps Go constructs to their
// closest Python counterparts:
//
//   - nil, bools, integers, floats, complex numbers and strings are formatted
//     like Python's repr() (including Python's float repr rules).
//   - slices and arrays are rendered like lists, maps like dicts (keys are
//     sorted by their repr because Go map iteration order is unspecified),
//     and []byte like Python bytes.
//   - structs are rendered like Python dataclasses:
//     TypeName(field=value, ...). Only exported fields are shown; a field may
//     be hidden with the struct tag `rich:"-"` or renamed with
//     `rich:"name"`.
//   - pointers are dereferenced (nil pointers render as None).
//   - values implementing [RichReprProvider] (the Go counterpart of
//     __rich_repr__) and [AngularRichReprProvider] are rendered from the
//     arguments they yield, exactly like rich's rich repr protocol.
//   - values implementing `Repr() string` (the Go convention used across this
//     package for __repr__) are rendered with that string.
//   - errors render as TypeName('message'), struct/pointer values implementing
//     fmt.Stringer use String(), functions render as <function name>, and
//     reflect.Type values render as <class 'name'>.
//   - the Python-model types defined by this package ([Tuple], [Set],
//     [Bytes] and [Ellipsis]) render as their Python counterparts.
//
// Python's attrs support and namedtuple detection have no Go counterpart;
// dataclasses map to structs.

import (
	"fmt"
	"iter"
	"math"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PrettyOption configures [Pretty], [PrettyRepr], [Traverse], [Pprint],
// [Install] and [PrettyNode.Render]. It stands in for the keyword arguments
// of rich.pretty's constructors and functions; options which do not apply to
// a function are ignored.
type PrettyOption func(*prettyOptions)

type prettyOptions struct {
	highlighter     Highlighter
	indentSize      int
	indentSizeSet   bool
	justify         *JustifyMethod
	overflow        *OverflowMethod
	overflowSet     bool
	noWrap          *bool
	indentGuides    bool
	indentGuidesSet bool
	maxLength       *int
	maxString       *int
	maxDepth        *int
	expandAll       bool
	margin          int
	insertLine      bool
	maxWidth        int
	console         *Console
}

// resolvePrettyOptions applies the options over the Python defaults:
// indent_size=4, max_width=80, no_wrap=False.
func resolvePrettyOptions(opts []PrettyOption) prettyOptions {
	noWrap := false
	options := prettyOptions{
		indentSize: 4,
		noWrap:     &noWrap,
		maxWidth:   80,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return options
}

// WithPrettyHighlighter sets the highlighter applied to the pretty output
// (Python's highlighter argument). A nil highlighter selects the
// ReprHighlighter default.
func WithPrettyHighlighter(highlighter Highlighter) PrettyOption {
	return func(options *prettyOptions) { options.highlighter = highlighter }
}

// WithPrettyIndentSize sets the number of spaces used for indentation
// (default 4).
func WithPrettyIndentSize(indentSize int) PrettyOption {
	return func(options *prettyOptions) {
		options.indentSize = indentSize
		options.indentSizeSet = true
	}
}

// WithPrettyJustify sets the justify method of the rendered text (Python's
// justify argument; nil uses the console options).
func WithPrettyJustify(justify JustifyMethod) PrettyOption {
	return func(options *prettyOptions) {
		value := justify
		options.justify = &value
	}
}

// WithPrettyOverflow sets the overflow method of the rendered text (Python's
// overflow argument; nil uses the console options).
func WithPrettyOverflow(overflow OverflowMethod) PrettyOption {
	return func(options *prettyOptions) {
		value := overflow
		options.overflow = &value
		options.overflowSet = true
	}
}

// WithPrettyNoWrap sets the no_wrap setting of the rendered text (Python's
// no_wrap argument; default false).
func WithPrettyNoWrap(noWrap bool) PrettyOption {
	return func(options *prettyOptions) {
		value := noWrap
		options.noWrap = &value
	}
}

// WithPrettyIndentGuides enables or disables indentation guides (default
// false for Pretty, true for Pprint).
func WithPrettyIndentGuides(indentGuides bool) PrettyOption {
	return func(options *prettyOptions) {
		options.indentGuides = indentGuides
		options.indentGuidesSet = true
	}
}

// WithPrettyMaxLength sets the maximum number of items shown in a container
// before abbreviating with "... +N" (Python's max_length; nil, the default,
// means no abbreviation).
func WithPrettyMaxLength(maxLength int) PrettyOption {
	return func(options *prettyOptions) {
		value := maxLength
		options.maxLength = &value
	}
}

// WithPrettyMaxString sets the maximum length of strings before truncating
// with "+N" (Python's max_string; nil, the default, disables truncation).
func WithPrettyMaxString(maxString int) PrettyOption {
	return func(options *prettyOptions) {
		value := maxString
		options.maxString = &value
	}
}

// WithPrettyMaxDepth sets the maximum depth of nested data structures
// (Python's max_depth; nil, the default, means no maximum).
func WithPrettyMaxDepth(maxDepth int) PrettyOption {
	return func(options *prettyOptions) {
		value := maxDepth
		options.maxDepth = &value
	}
}

// WithPrettyExpandAll expands all containers regardless of available width
// (Python's expand_all, default false).
func WithPrettyExpandAll(expandAll bool) PrettyOption {
	return func(options *prettyOptions) { options.expandAll = expandAll }
}

// WithPrettyMargin subtracts a margin from the available width to force
// containers to expand earlier (Python's margin, default 0).
func WithPrettyMargin(margin int) PrettyOption {
	return func(options *prettyOptions) { options.margin = margin }
}

// WithPrettyInsertLine inserts a new line before multi-line output (Python's
// insert_line, default false).
func WithPrettyInsertLine(insertLine bool) PrettyOption {
	return func(options *prettyOptions) { options.insertLine = insertLine }
}

// WithPrettyMaxWidth sets the maximum width used by [PrettyRepr] and
// [PrettyNode.Render] (default 80).
func WithPrettyMaxWidth(maxWidth int) PrettyOption {
	return func(options *prettyOptions) { options.maxWidth = maxWidth }
}

// WithPrettyConsole sets the console used by [Pprint] and [Install]. A nil
// console selects the global console.
func WithPrettyConsole(console *Console) PrettyOption {
	return func(options *prettyOptions) { options.console = console }
}

// ---------------------------------------------------------------------------
// Pretty
// ---------------------------------------------------------------------------

// Pretty is a renderable that pretty prints a value. It mirrors
// rich.pretty.Pretty.
type Pretty struct {
	// Object is the value to pretty print (Python's _object).
	Object any
	// Highlighter is applied to the output (default ReprHighlighter).
	Highlighter Highlighter
	// IndentSize is the number of spaces in an indent (default 4).
	IndentSize int
	// Justify is the justify method, or nil for the console default.
	Justify *JustifyMethod
	// Overflow is the overflow method, or nil for the console default.
	Overflow *OverflowMethod
	// NoWrap disables wrapping when true (default false).
	NoWrap *bool
	// IndentGuides enables indentation guides (default false).
	IndentGuides bool
	// MaxLength is the maximum number of container items, or nil for no limit.
	MaxLength *int
	// MaxString is the maximum string length before truncating, or nil for no
	// limit.
	MaxString *int
	// MaxDepth is the maximum nesting depth, or nil for no limit.
	MaxDepth *int
	// ExpandAll expands all containers regardless of width (default false).
	ExpandAll bool
	// Margin is subtracted from the available width (default 0).
	Margin int
	// InsertLine inserts a new line before multi-line output (default false).
	InsertLine bool

	// indentSizeSet records that IndentSize was set explicitly (allowing an
	// explicit indent_size=0, which Python accepts). The zero value of a
	// directly constructed Pretty defaults to an indent size of 4.
	indentSizeSet bool
}

// NewPretty creates a Pretty renderable for obj, applying the Python defaults
// and any options.
func NewPretty(obj any, opts ...PrettyOption) *Pretty {
	options := resolvePrettyOptions(opts)
	highlighter := options.highlighter
	if highlighter == nil {
		highlighter = NewReprHighlighter()
	}
	return &Pretty{
		Object:        obj,
		Highlighter:   highlighter,
		IndentSize:    options.indentSize,
		Justify:       options.justify,
		Overflow:      options.overflow,
		NoWrap:        options.noWrap,
		IndentGuides:  options.indentGuides,
		MaxLength:     options.maxLength,
		MaxString:     options.maxString,
		MaxDepth:      options.maxDepth,
		ExpandAll:     options.expandAll,
		Margin:        options.margin,
		InsertLine:    options.insertLine,
		indentSizeSet: options.indentSizeSet,
	}
}

// prettyIndentSize returns the indent size, defaulting the zero value to 4
// unless it was set explicitly.
func (p *Pretty) prettyIndentSize() int {
	if p.IndentSize == 0 && !p.indentSizeSet {
		return 4
	}
	return p.IndentSize
}

// prettyPickBool returns the first non-nil bool, or false when both are nil.
// It mirrors rich._pick.pick_bool (Go returns false instead of raising when no
// value is given).
func prettyPickBool(values ...*bool) bool {
	for _, value := range values {
		if value != nil {
			return *value
		}
	}
	return false
}

// Render implements [Renderable] and mirrors Pretty.__rich_console__.
func (p *Pretty) Render(console *Console, options ConsoleOptions) []Segment {
	indentSize := p.prettyIndentSize()
	prettyStr := prettyRender(p.Object, options.MaxWidth-p.Margin, indentSize, p.MaxLength, p.MaxString, p.MaxDepth, p.ExpandAll)

	textOptions := []TextOption{WithTextStyle("pretty")}
	justify := p.Justify
	if justify == nil || *justify == "" {
		justify = options.Justify
	}
	if justify != nil && *justify != "" {
		textOptions = append(textOptions, WithTextJustify(*justify))
	}
	overflow := p.Overflow
	if overflow == nil || *overflow == "" {
		overflow = options.Overflow
	}
	if overflow != nil && *overflow != "" {
		textOptions = append(textOptions, WithTextOverflow(*overflow))
	}
	textOptions = append(textOptions, WithTextNoWrap(prettyPickBool(p.NoWrap, options.NoWrap)))

	prettyText := TextFromAnsi(prettyStr, textOptions...)
	if prettyText.Bool() {
		if p.Highlighter != nil {
			if highlighted, err := Highlight(p.Highlighter, prettyText); err == nil {
				prettyText = highlighted
			}
		}
	} else {
		prettyText = NewText(
			fmt.Sprintf("%T.__repr__ returned empty string", p.Object),
			WithTextStyle("dim italic"),
		)
	}
	if p.IndentGuides && !options.AsciiOnly() {
		prettyText = prettyText.WithIndentGuides(IndentGuidesOptions{
			IndentSize: &indentSize,
			Style:      "repr.indent",
		})
	}
	segments := make([]Segment, 0)
	if p.InsertLine && strings.Contains(prettyText.Plain(), "\n") {
		segments = append(segments, console.Render("", &options)...)
	}
	segments = append(segments, console.Render(prettyText, &options)...)
	return segments
}

// Measure implements [Measurable] and mirrors Pretty.__rich_measure__.
func (p *Pretty) Measure(console *Console, options ConsoleOptions) Measurement {
	prettyStr := prettyRender(
		p.Object,
		options.MaxWidth,
		p.prettyIndentSize(),
		p.MaxLength,
		p.MaxString,
		p.MaxDepth,
		p.ExpandAll,
	)
	textWidth := 0
	if prettyStr != "" {
		for _, line := range pySplitLines(prettyStr) {
			if width := CellLen(line); width > textWidth {
				textWidth = width
			}
		}
	}
	return Measurement{Minimum: textWidth, Maximum: textWidth}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (p *Pretty) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), p, include, exclude)
}

// ---------------------------------------------------------------------------
// Node
// ---------------------------------------------------------------------------

// PrettyNode is a node in a repr tree. It may be atomic or a container. It
// mirrors rich.pretty.Node.
//
// As in Python, an empty KeySeparator or Separator is treated as the Python
// dataclass default (": " and ", " respectively) so that the Go zero value
// behaves like Node().
type PrettyNode struct {
	// KeyRepr is the repr of the key (for dict items and named fields).
	KeyRepr string
	// ValueRepr is the repr of an atomic value.
	ValueRepr string
	// OpenBrace is the opening brace of a container.
	OpenBrace string
	// CloseBrace is the closing brace of a container.
	CloseBrace string
	// Empty is the representation of an empty container.
	Empty string
	// Last indicates this is the last child of its parent.
	Last bool
	// IsTuple marks a tuple (so a single element gets a trailing comma).
	IsTuple bool
	// IsNamedTuple marks a named tuple.
	IsNamedTuple bool
	// Children are the child nodes of a container, or nil for an atomic node.
	Children []*PrettyNode
	// KeySeparator separates a key from its value (default ": ").
	KeySeparator string
	// Separator separates the children of a container (default ", ").
	Separator string
}

// NewPrettyNode creates an empty PrettyNode with the Python default
// separators (": " and ", ").
func NewPrettyNode() *PrettyNode {
	return &PrettyNode{KeySeparator: ": ", Separator: ", "}
}

// newPrettyNodeWith creates a node from a template, filling in the Python
// default separators when they are empty.
func newPrettyNodeWith(node PrettyNode) *PrettyNode {
	if node.KeySeparator == "" {
		node.KeySeparator = ": "
	}
	if node.Separator == "" {
		node.Separator = ", "
	}
	return &node
}

// prettyNodeKeySeparator returns the node's key separator, defaulting to ": ".
func prettyNodeKeySeparator(node *PrettyNode) string {
	if node.KeySeparator == "" {
		return ": "
	}
	return node.KeySeparator
}

// prettyNodeSeparator returns the node's separator, defaulting to ", ".
func prettyNodeSeparator(node *PrettyNode) string {
	if node.Separator == "" {
		return ", "
	}
	return node.Separator
}

// IterTokens generates the tokens for this node, passing each to write. It
// mirrors Node.iter_tokens.
func (n *PrettyNode) IterTokens(write func(string)) {
	if n == nil || write == nil {
		return
	}
	if n.KeyRepr != "" {
		write(n.KeyRepr)
		write(prettyNodeKeySeparator(n))
	}
	if n.ValueRepr != "" {
		write(n.ValueRepr)
		return
	}
	if n.Children != nil {
		if len(n.Children) > 0 {
			write(n.OpenBrace)
			if n.IsTuple && !n.IsNamedTuple && len(n.Children) == 1 {
				n.Children[0].IterTokens(write)
				write(",")
			} else {
				for _, child := range n.Children {
					child.IterTokens(write)
					if !child.Last {
						write(prettyNodeSeparator(n))
					}
				}
			}
			write(n.CloseBrace)
		} else {
			write(n.Empty)
		}
	}
}

// Tokens returns the tokens of the node as a slice. It is a Go convenience
// wrapper around [PrettyNode.IterTokens].
func (n *PrettyNode) Tokens() []string {
	tokens := make([]string, 0, 8)
	n.IterTokens(func(token string) { tokens = append(tokens, token) })
	return tokens
}

// CheckLength reports whether the node fits within a limit, given the length
// of the line before it. It mirrors Node.check_length.
func (n *PrettyNode) CheckLength(startLength, maxLength int) bool {
	totalLength := startLength
	fits := true
	n.IterTokens(func(token string) {
		if !fits {
			return
		}
		totalLength += CellLen(token)
		if totalLength > maxLength {
			fits = false
		}
	})
	return fits
}

// String returns the single-line repr of the node. It mirrors Node.__str__.
func (n *PrettyNode) String() string {
	var builder strings.Builder
	n.IterTokens(func(token string) { builder.WriteString(token) })
	return builder.String()
}

// Render renders the node to a pretty repr. Options [WithPrettyMaxWidth]
// (default 80), [WithPrettyIndentSize] (default 4) and [WithPrettyExpandAll]
// (default false) are honored. It mirrors Node.render.
func (n *PrettyNode) Render(opts ...PrettyOption) string {
	options := resolvePrettyOptions(opts)
	return n.renderWith(options.maxWidth, options.indentSize, options.expandAll)
}

// prettyOutputLine is a line in repr output. It mirrors rich.pretty._Line.
type prettyOutputLine struct {
	node       *PrettyNode
	text       string
	suffix     string
	whitespace string
	expanded   bool
	last       bool
}

// expandable reports whether the line may be expanded.
func (l *prettyOutputLine) expandable() bool {
	return l.node != nil && len(l.node.Children) > 0
}

// checkLength reports whether this line fits within a given number of cells.
func (l *prettyOutputLine) checkLength(maxLength int) bool {
	startLength := utf8.RuneCountInString(l.whitespace) + CellLen(l.text) + CellLen(l.suffix)
	return l.node.CheckLength(startLength, maxLength)
}

// expand expands the line by adding its children on their own lines.
func (l *prettyOutputLine) expand(indentSize int) []prettyOutputLine {
	node := l.node
	whitespace := l.whitespace
	lines := make([]prettyOutputLine, 0, len(node.Children)+2)
	if node.KeyRepr != "" {
		lines = append(lines, prettyOutputLine{
			text:       node.KeyRepr + prettyNodeKeySeparator(node) + node.OpenBrace,
			whitespace: whitespace,
		})
	} else {
		lines = append(lines, prettyOutputLine{text: node.OpenBrace, whitespace: whitespace})
	}
	childWhitespace := whitespace + strings.Repeat(" ", indentSize)
	tupleOfOne := node.IsTuple && len(node.Children) == 1
	for index, child := range node.Children {
		last := index == len(node.Children)-1
		separator := prettyNodeSeparator(node)
		if tupleOfOne {
			separator = ","
		}
		lines = append(lines, prettyOutputLine{
			node:       child,
			whitespace: childWhitespace,
			suffix:     separator,
			last:       last && !tupleOfOne,
		})
	}
	lines = append(lines, prettyOutputLine{
		text:       node.CloseBrace,
		whitespace: whitespace,
		suffix:     l.suffix,
		last:       l.last,
	})
	return lines
}

// String returns the line as text.
func (l *prettyOutputLine) String() string {
	nodeText := ""
	if l.node != nil {
		nodeText = l.node.String()
	}
	if l.last {
		return l.whitespace + l.text + nodeText
	}
	return l.whitespace + l.text + nodeText + strings.TrimRightFunc(l.suffix, unicode.IsSpace)
}

// renderWith renders the node using the given settings.
func (n *PrettyNode) renderWith(maxWidth, indentSize int, expandAll bool) string {
	lines := []prettyOutputLine{{node: n}}
	for lineNo := 0; lineNo < len(lines); lineNo++ {
		line := &lines[lineNo]
		if line.expandable() && !line.expanded {
			if expandAll || !line.checkLength(maxWidth) {
				expanded := line.expand(indentSize)
				replacement := make([]prettyOutputLine, 0, len(lines)-1+len(expanded))
				replacement = append(replacement, lines[:lineNo]...)
				replacement = append(replacement, expanded...)
				replacement = append(replacement, lines[lineNo+1:]...)
				lines = replacement
			}
		}
	}
	parts := make([]string, len(lines))
	for index := range lines {
		parts[index] = lines[index].String()
	}
	return strings.Join(parts, "\n")
}

// ---------------------------------------------------------------------------
// Traversal
// ---------------------------------------------------------------------------

// prettyVisitKey identifies a reference value for cycle detection. The kind
// and length are included because a pointer to the first element of a slice
// shares its address with the slice data.
type prettyVisitKey struct {
	ptr    uintptr
	kind   reflect.Kind
	length int
}

// prettyTraverser holds the state used while traversing a value.
type prettyTraverser struct {
	maxLength *int
	maxString *int
	maxDepth  *int
	visited   map[prettyVisitKey]bool
}

// prettyReachedMaxDepth reports whether the traversal has reached maxDepth.
func (t *prettyTraverser) reachedMaxDepth(depth int) bool {
	return t.maxDepth != nil && depth >= *t.maxDepth
}

// prettyUnwrapInterface unwraps interface values, returning nil when the
// interface or any wrapped interface is nil.
func prettyUnwrapInterface(value any) any {
	for {
		if value == nil {
			return nil
		}
		rv := reflect.ValueOf(value)
		if rv.Kind() != reflect.Interface {
			return value
		}
		if rv.IsNil() {
			return nil
		}
		value = rv.Elem().Interface()
	}
}

// prettyTypeName returns the Python-like class name of a value: the Go type
// name with any pointer indirection removed.
func prettyTypeName(value any) string {
	t := reflect.TypeOf(value)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return "NoneType"
	}
	if name := t.Name(); name != "" {
		return name
	}
	return t.String()
}

// prettyToRepr formats an atomic value like Python's repr(). maxString applies
// to strings and bytes.
func prettyToRepr(value any, maxString *int) string {
	if value == nil {
		return "None"
	}
	if typed, ok := value.(reflect.Type); ok {
		return "<class '" + typed.String() + "'>"
	}
	switch typed := value.(type) {
	case nil:
		return "None"
	case bool:
		if typed {
			return "True"
		}
		return "False"
	case string:
		return prettyStringRepr(typed, maxString)
	case Bytes:
		return prettyBytesRepr(string(typed), maxString)
	case ellipsisType:
		return "Ellipsis"
	case error:
		return prettyErrorRepr(typed)
	case interface{ Repr() string }:
		return typed.Repr()
	}
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return "None"
	}
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Chan:
		if rv.IsNil() {
			return "None"
		}
	case reflect.Map:
		if rv.IsNil() {
			return "{}"
		}
	case reflect.Slice:
		if rv.IsNil() {
			if rv.Type().Elem().Kind() == reflect.Uint8 {
				return "b''"
			}
			return "[]"
		}
	}
	if stringer, ok := value.(fmt.Stringer); ok && (rv.Kind() == reflect.Struct || (rv.Kind() == reflect.Pointer && rv.Elem().Kind() == reflect.Struct)) {
		return stringer.String()
	}
	switch rv.Kind() {
	case reflect.Bool:
		if rv.Bool() {
			return "True"
		}
		return "False"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return prettyPyFloatRepr(rv.Float())
	case reflect.Complex64, reflect.Complex128:
		return markupComplexRepr(rv.Complex())
	case reflect.String:
		return prettyStringRepr(rv.String(), maxString)
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return prettyBytesRepr(string(rv.Bytes()), maxString)
		}
	case reflect.Func:
		if fn := runtime.FuncForPC(rv.Pointer()); fn != nil {
			return "<function " + fn.Name() + ">"
		}
		return "<function>"
	}
	return fmt.Sprintf("%v", value)
}

// prettyErrorRepr formats an error like a Python exception repr:
// TypeName('message').
func prettyErrorRepr(err error) string {
	if err == nil {
		return "None"
	}
	rv := reflect.ValueOf(err)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if rv.IsNil() {
			return "None"
		}
	}
	return prettyTypeName(err) + "(" + colorPyRepr(err.Error()) + ")"
}

// prettyStringRepr formats a string like Python's repr, applying the
// max_string truncation.
func prettyStringRepr(value string, maxString *int) string {
	if maxString != nil {
		limit := *maxString
		if limit < 0 {
			limit = 0
		}
		runes := []rune(value)
		if len(runes) > limit {
			return colorPyRepr(string(runes[:limit])) + "+" + strconv.Itoa(len(runes)-limit)
		}
	}
	return colorPyRepr(value)
}

// prettyBytesRepr formats a byte string like Python's bytes repr, applying
// the max_string truncation.
func prettyBytesRepr(value string, maxString *int) string {
	if maxString != nil {
		limit := *maxString
		if limit < 0 {
			limit = 0
		}
		if len(value) > limit {
			return "b" + prettyBytesLiteral(value[:limit]) + "+" + strconv.Itoa(len(value)-limit)
		}
	}
	return "b" + prettyBytesLiteral(value)
}

// prettyBytesLiteral returns the quoted Python repr of a byte string.
func prettyBytesLiteral(value string) string {
	quote := byte('\'')
	if strings.IndexByte(value, '\'') >= 0 && strings.IndexByte(value, '"') < 0 {
		quote = '"'
	}
	var builder strings.Builder
	builder.WriteByte(quote)
	for index := 0; index < len(value); index++ {
		character := value[index]
		switch character {
		case '\\':
			builder.WriteString(`\\`)
		case '\t':
			builder.WriteString(`\t`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		default:
			switch {
			case character == quote:
				builder.WriteByte('\\')
				builder.WriteByte(character)
			case character < 0x20 || character >= 0x7f:
				fmt.Fprintf(&builder, `\x%02x`, character)
			default:
				builder.WriteByte(character)
			}
		}
	}
	builder.WriteByte(quote)
	return builder.String()
}

// prettyPyFloatRepr formats a float the way Python's repr() does: the shortest
// representation that round-trips, using fixed notation when the decimal
// exponent is in [-4, 16) and scientific notation otherwise.
func prettyPyFloatRepr(value float64) string {
	switch {
	case math.IsNaN(value):
		return "nan"
	case math.IsInf(value, 1):
		return "inf"
	case math.IsInf(value, -1):
		return "-inf"
	case value == 0:
		if math.Signbit(value) {
			return "-0.0"
		}
		return "0.0"
	}
	negative := math.Signbit(value)
	abs := math.Abs(value)
	scientific := strconv.FormatFloat(abs, 'e', -1, 64)
	exponentIndex := strings.IndexByte(scientific, 'e')
	mantissa := scientific[:exponentIndex]
	exponent, _ := strconv.Atoi(scientific[exponentIndex+1:])
	digits := strings.Replace(mantissa, ".", "", 1)

	var result string
	if exponent >= -4 && exponent < 16 {
		var integerPart, fractionPart string
		if exponent >= 0 {
			if len(digits) <= exponent+1 {
				integerPart = digits + strings.Repeat("0", exponent+1-len(digits))
				fractionPart = "0"
			} else {
				integerPart = digits[:exponent+1]
				fractionPart = digits[exponent+1:]
			}
		} else {
			integerPart = "0"
			fractionPart = strings.Repeat("0", -exponent-1) + digits
		}
		result = integerPart + "." + fractionPart
	} else {
		mantissaOut := digits[:1]
		if len(digits) > 1 {
			mantissaOut += "." + digits[1:]
		}
		sign := "+"
		if exponent < 0 {
			sign = "-"
			exponent = -exponent
		}
		exponentText := strconv.Itoa(exponent)
		if len(exponentText) < 2 {
			exponentText = "0" + exponentText
		}
		result = mantissaOut + "e" + sign + exponentText
	}
	if negative {
		result = "-" + result
	}
	return result
}

// prettyCallRichRepr calls provider.RichRepr(), returning false if it panics.
// Python ignores exceptions raised by __rich_repr__ and falls back to the
// other traversal strategies.
func prettyCallRichRepr(provider RichReprProvider) (args []RichReprArg, ok bool) {
	defer func() {
		if recover() != nil {
			args = nil
			ok = false
		}
	}()
	return provider.RichRepr(), true
}

// prettyAngular reports whether a rich repr provider is angular.
func prettyAngular(value any) bool {
	if provider, ok := value.(AngularRichReprProvider); ok {
		return provider.RichReprAngular()
	}
	return false
}

// prettyArgKeyed reports whether an arg has a key (Python's key is not None).
func prettyArgKeyed(arg RichReprArg) bool {
	return arg.HasKey || arg.Key != ""
}

// traverseRichRepr builds a node from the arguments of a rich repr provider.
func (t *prettyTraverser) traverseRichRepr(value any, args []RichReprArg, depth int, root bool) *PrettyNode {
	angular := prettyAngular(value)
	className := prettyTypeName(value)
	filtered := make([]RichReprArg, 0, len(args))
	for _, arg := range args {
		if arg.HasDefault && reflect.DeepEqual(arg.Default, arg.Value) {
			continue
		}
		filtered = append(filtered, arg)
	}
	if len(filtered) == 0 {
		valueRepr := className + "()"
		if angular {
			valueRepr = "<" + className + ">"
		}
		return newPrettyNodeWith(PrettyNode{ValueRepr: valueRepr, Children: []*PrettyNode{}, Last: root})
	}
	if t.reachedMaxDepth(depth) {
		valueRepr := className + "(...)"
		if angular {
			valueRepr = "<" + className + "...>"
		}
		return newPrettyNodeWith(PrettyNode{ValueRepr: valueRepr})
	}
	node := PrettyNode{
		OpenBrace:  className + "(",
		CloseBrace: ")",
		Children:   make([]*PrettyNode, 0, len(filtered)),
		Last:       root,
	}
	if angular {
		node.OpenBrace = "<" + className + " "
		node.CloseBrace = ">"
		node.Separator = " "
	}
	for index, arg := range filtered {
		child := t.traverse(arg.Value, depth+1, false)
		child.Last = index == len(filtered)-1
		if prettyArgKeyed(arg) {
			child.KeyRepr = arg.Key
			child.KeySeparator = "="
		}
		node.Children = append(node.Children, child)
	}
	return newPrettyNodeWith(node)
}

// prettyField is a struct field exposed to the pretty printer.
type prettyField struct {
	name  string
	value any
}

// prettyStructFields returns the exported fields of a struct value, honoring
// the `rich` struct tag ("-" hides a field, a name renames it).
func prettyStructFields(rv reflect.Value) []prettyField {
	structType := rv.Type()
	fields := make([]prettyField, 0, rv.NumField())
	for index := 0; index < rv.NumField(); index++ {
		fieldType := structType.Field(index)
		if fieldType.PkgPath != "" {
			continue // unexported
		}
		name := fieldType.Name
		if tag, ok := fieldType.Tag.Lookup("rich"); ok {
			if tag == "-" {
				continue
			}
			if comma := strings.IndexByte(tag, ','); comma >= 0 {
				tag = tag[:comma]
			}
			if tag != "" {
				name = tag
			}
		}
		fields = append(fields, prettyField{name: name, value: rv.Field(index).Interface()})
	}
	return fields
}

// traverseStruct builds a dataclass-like node for a struct value.
func (t *prettyTraverser) traverseStruct(value any, rv reflect.Value, depth int, root bool) *PrettyNode {
	className := prettyTypeName(value)
	if t.reachedMaxDepth(depth) {
		return newPrettyNodeWith(PrettyNode{ValueRepr: className + "(...)"})
	}
	fields := prettyStructFields(rv)
	node := PrettyNode{
		OpenBrace:  className + "(",
		CloseBrace: ")",
		Empty:      className + "()",
		Children:   make([]*PrettyNode, 0, len(fields)),
		Last:       root,
	}
	for index, field := range fields {
		child := t.traverse(field.value, depth+1, false)
		child.KeyRepr = field.name
		child.KeySeparator = "="
		child.Last = index == len(fields)-1
		node.Children = append(node.Children, child)
	}
	return newPrettyNodeWith(node)
}

// traverseSequence builds a list, tuple or set node for a slice or array.
func (t *prettyTraverser) traverseSequence(rv reflect.Value, depth int, root bool, isTuple, isSet bool) *PrettyNode {
	openBrace, closeBrace, empty := "[", "]", "[]"
	if isTuple {
		openBrace, closeBrace, empty = "(", ")", "()"
	}
	if isSet {
		openBrace, closeBrace, empty = "{", "}", "set()"
	}
	if t.reachedMaxDepth(depth) {
		return newPrettyNodeWith(PrettyNode{ValueRepr: openBrace + "..." + closeBrace})
	}
	length := rv.Len()
	if length == 0 {
		return newPrettyNodeWith(PrettyNode{
			Empty:    empty,
			Children: []*PrettyNode{},
			Last:     root,
			IsTuple:  isTuple,
		})
	}
	limit := length
	if t.maxLength != nil && *t.maxLength < limit {
		limit = *t.maxLength
		if limit < 0 {
			limit = 0
		}
	}
	lastItemIndex := length - 1
	children := make([]*PrettyNode, 0, limit+1)
	if isSet {
		// Go has no sets and Python sets have no defined order; sort the
		// elements by their repr for deterministic output.
		nodes := make([]*PrettyNode, 0, length)
		for index := 0; index < length; index++ {
			nodes = append(nodes, t.traverse(rv.Index(index).Interface(), depth+1, false))
		}
		sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].String() < nodes[j].String() })
		if limit < len(nodes) {
			nodes = nodes[:limit]
		}
		for index, child := range nodes {
			child.Last = index == lastItemIndex
			children = append(children, child)
		}
	} else {
		for index := 0; index < limit; index++ {
			child := t.traverse(rv.Index(index).Interface(), depth+1, false)
			child.Last = index == lastItemIndex
			children = append(children, child)
		}
	}
	if t.maxLength != nil && length > *t.maxLength {
		children = append(children, newPrettyNodeWith(PrettyNode{
			ValueRepr: fmt.Sprintf("... +%d", length-*t.maxLength),
			Last:      true,
		}))
	}
	return newPrettyNodeWith(PrettyNode{
		OpenBrace:  openBrace,
		CloseBrace: closeBrace,
		Children:   children,
		Last:       root,
		IsTuple:    isTuple,
	})
}

// traverseMap builds a dict node for a map. Go map iteration order is
// unspecified, so entries are sorted by their key repr.
func (t *prettyTraverser) traverseMap(rv reflect.Value, depth int, root bool) *PrettyNode {
	if t.reachedMaxDepth(depth) {
		return newPrettyNodeWith(PrettyNode{ValueRepr: "{...}"})
	}
	if rv.IsNil() || rv.Len() == 0 {
		return newPrettyNodeWith(PrettyNode{Empty: "{}", Children: []*PrettyNode{}, Last: root})
	}
	type prettyMapEntry struct {
		keyRepr string
		value   any
	}
	entries := make([]prettyMapEntry, 0, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		key := iter.Key().Interface()
		entries = append(entries, prettyMapEntry{
			keyRepr: t.keyRepr(key),
			value:   iter.Value().Interface(),
		})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].keyRepr < entries[j].keyRepr })
	length := len(entries)
	limit := length
	if t.maxLength != nil && *t.maxLength < limit {
		limit = *t.maxLength
		if limit < 0 {
			limit = 0
		}
	}
	lastItemIndex := length - 1
	children := make([]*PrettyNode, 0, limit+1)
	for index := 0; index < limit; index++ {
		child := t.traverse(entries[index].value, depth+1, false)
		child.KeyRepr = entries[index].keyRepr
		child.Last = index == lastItemIndex
		children = append(children, child)
	}
	if t.maxLength != nil && length > *t.maxLength {
		children = append(children, newPrettyNodeWith(PrettyNode{
			ValueRepr: fmt.Sprintf("... +%d", length-*t.maxLength),
			Last:      true,
		}))
	}
	return newPrettyNodeWith(PrettyNode{
		OpenBrace:  "{",
		CloseBrace: "}",
		Children:   children,
		Last:       root,
	})
}

// keyRepr formats a map key like Python's repr(). Composite keys are rendered
// as a single-line pretty repr.
func (t *prettyTraverser) keyRepr(key any) string {
	switch key.(type) {
	case nil, bool, string, Bytes, ellipsisType:
		return prettyToRepr(key, t.maxString)
	}
	if _, ok := key.(reflect.Type); ok {
		return prettyToRepr(key, t.maxString)
	}
	rv := reflect.ValueOf(key)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.String:
		return prettyToRepr(key, t.maxString)
	}
	child := &prettyTraverser{
		maxLength: t.maxLength,
		maxString: t.maxString,
		maxDepth:  t.maxDepth,
		visited:   make(map[prettyVisitKey]bool),
	}
	return child.traverse(key, 0, true).String()
}

// traverse walks the value depth first and returns its repr tree node.
func (t *prettyTraverser) traverse(value any, depth int, root bool) *PrettyNode {
	// Types are atomic (Python's <class 'X'>).
	if _, ok := value.(reflect.Type); ok {
		return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
	}
	value = prettyUnwrapInterface(value)
	if value == nil {
		return newPrettyNodeWith(PrettyNode{ValueRepr: "None", Last: root})
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Pointer && rv.IsNil() {
		return newPrettyNodeWith(PrettyNode{ValueRepr: "None", Last: root})
	}
	if ordered, ok := value.(orderedMap); ok {
		return t.traverseOrderedMap(ordered, depth, root)
	}

	// Track reference identity for cycle detection.
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return newPrettyNodeWith(PrettyNode{ValueRepr: "None", Last: root})
		}
		key := prettyVisitKey{ptr: rv.Pointer(), kind: rv.Kind()}
		if t.visited[key] {
			return newPrettyNodeWith(PrettyNode{ValueRepr: "..."})
		}
		t.visited[key] = true
		defer delete(t.visited, key)
	case reflect.Map:
		if !rv.IsNil() {
			key := prettyVisitKey{ptr: rv.Pointer(), kind: rv.Kind()}
			if t.visited[key] {
				return newPrettyNodeWith(PrettyNode{ValueRepr: "..."})
			}
			t.visited[key] = true
			defer delete(t.visited, key)
		}
	case reflect.Slice:
		if !rv.IsNil() && rv.Len() > 0 {
			key := prettyVisitKey{ptr: rv.Pointer(), kind: rv.Kind(), length: rv.Len()}
			if t.visited[key] {
				return newPrettyNodeWith(PrettyNode{ValueRepr: "..."})
			}
			t.visited[key] = true
			defer delete(t.visited, key)
		}
	}

	// Values with a rich repr (__rich_repr__). As in Python, a panicking
	// RichRepr falls through to the other strategies.
	if provider, ok := value.(RichReprProvider); ok {
		if args, ok := prettyCallRichRepr(provider); ok {
			return t.traverseRichRepr(value, args, depth, root)
		}
	}

	// Pointers are dereferenced. Textual representations implemented on the
	// pointer type itself are honored first.
	if rv.Kind() == reflect.Pointer {
		if _, ok := value.(error); ok {
			return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
		}
		if _, ok := value.(interface{ Repr() string }); ok {
			return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
		}
		if _, ok := value.(fmt.Stringer); ok && rv.Elem().Kind() == reflect.Struct {
			return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
		}
		return t.traverse(rv.Elem().Interface(), depth, root)
	}

	// Atomic values with a custom textual representation.
	if _, ok := value.(error); ok {
		return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
	}
	if _, ok := value.(interface{ Repr() string }); ok {
		return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
	}
	if _, ok := value.(fmt.Stringer); ok && rv.Kind() == reflect.Struct {
		return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
	}

	switch value.(type) {
	case Tuple:
		return t.traverseSequence(rv, depth, root, true, false)
	case Set:
		return t.traverseSequence(rv, depth, root, false, true)
	}

	switch rv.Kind() {
	case reflect.Struct:
		return t.traverseStruct(value, rv, depth, root)
	case reflect.Map:
		return t.traverseMap(rv, depth, root)
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
			bytesValue := ""
			if !rv.IsNil() {
				bytesValue = string(rv.Bytes())
			}
			return newPrettyNodeWith(PrettyNode{ValueRepr: prettyBytesRepr(bytesValue, t.maxString), Last: root})
		}
		return t.traverseSequence(rv, depth, root, false, false)
	default:
		return newPrettyNodeWith(PrettyNode{ValueRepr: prettyToRepr(value, t.maxString), Last: root})
	}
}

// prettyTraverseWithOptions traverses obj using resolved options.
func prettyTraverseWithOptions(obj any, options prettyOptions) *PrettyNode {
	traverser := &prettyTraverser{
		maxLength: options.maxLength,
		maxString: options.maxString,
		maxDepth:  options.maxDepth,
		visited:   make(map[prettyVisitKey]bool),
	}
	return traverser.traverse(obj, 0, true)
}

// Traverse traverses a value and generates a repr tree. Options
// [WithPrettyMaxLength], [WithPrettyMaxString] and [WithPrettyMaxDepth] are
// honored. It mirrors rich.pretty.traverse.
func Traverse(obj any, opts ...PrettyOption) *PrettyNode {
	return prettyTraverseWithOptions(obj, resolvePrettyOptions(opts))
}

// prettyRender renders obj (or a node) with the given settings.
func prettyRender(obj any, maxWidth, indentSize int, maxLength, maxString, maxDepth *int, expandAll bool) string {
	var node *PrettyNode
	switch value := obj.(type) {
	case *PrettyNode:
		if value != nil {
			node = value
		}
	case PrettyNode:
		copied := value
		node = &copied
	}
	if node == nil {
		node = prettyTraverseWithOptions(obj, prettyOptions{
			maxLength: maxLength,
			maxString: maxString,
			maxDepth:  maxDepth,
		})
	}
	return node.renderWith(maxWidth, indentSize, expandAll)
}

// PrettyRepr prettifies a repr string by expanding on to new lines to fit
// within a given width. It mirrors rich.pretty.pretty_repr.
//
// Options [WithPrettyMaxWidth] (default 80), [WithPrettyIndentSize] (default
// 4), [WithPrettyMaxLength], [WithPrettyMaxString], [WithPrettyMaxDepth] and
// [WithPrettyExpandAll] are honored. obj may also be a *PrettyNode (or
// PrettyNode), in which case it is rendered directly.
func PrettyRepr(obj any, opts ...PrettyOption) string {
	options := resolvePrettyOptions(opts)
	var node *PrettyNode
	switch value := obj.(type) {
	case *PrettyNode:
		if value != nil {
			node = value
		}
	case PrettyNode:
		copied := value
		node = &copied
	}
	if node == nil {
		node = prettyTraverseWithOptions(obj, options)
	}
	return node.renderWith(options.maxWidth, options.indentSize, options.expandAll)
}

// Pprint pretty prints a value to a console. It mirrors rich.pretty.pprint.
//
// Options [WithPrettyConsole] (default the global console),
// [WithPrettyIndentGuides] (default true), [WithPrettyMaxLength],
// [WithPrettyMaxString], [WithPrettyMaxDepth], [WithPrettyExpandAll] and
// [WithPrettyHighlighter] are honored. The output is printed with overflow
// "ignore" and soft wrapping, as in Python.
func Pprint(obj any, opts ...PrettyOption) {
	options := resolvePrettyOptions(opts)
	console := options.console
	if console == nil {
		console = GetConsole()
	}
	indentGuides := true
	if options.indentGuidesSet {
		indentGuides = options.indentGuides
	}
	overflow := OverflowIgnore
	pretty := NewPretty(obj,
		WithPrettyHighlighter(options.highlighter),
		WithPrettyIndentSize(options.indentSize),
		WithPrettyIndentGuides(indentGuides),
		withPrettyMaxLengthPtr(options.maxLength),
		withPrettyMaxStringPtr(options.maxString),
		withPrettyMaxDepthPtr(options.maxDepth),
		WithPrettyExpandAll(options.expandAll),
		WithPrettyOverflow(overflow),
	)
	console.PrintWith([]any{pretty}, WithPrintSoftWrap(true))
}

// withPrettyMaxLengthPtr sets the max_length pointer directly (used internally
// to forward a possibly nil limit).
func withPrettyMaxLengthPtr(maxLength *int) PrettyOption {
	return func(options *prettyOptions) { options.maxLength = maxLength }
}

// withPrettyMaxStringPtr sets the max_string pointer directly.
func withPrettyMaxStringPtr(maxString *int) PrettyOption {
	return func(options *prettyOptions) { options.maxString = maxString }
}

// withPrettyMaxDepthPtr sets the max_depth pointer directly.
func withPrettyMaxDepthPtr(maxDepth *int) PrettyOption {
	return func(options *prettyOptions) { options.maxDepth = maxDepth }
}

// Install returns a display hook function which pretty prints non-nil values
// to console, mirroring the sys.displayhook replacement installed by
// rich.pretty.install. In Go there is no REPL displayhook, so the returned
// function must be called by the application (for example from a REPL loop).
//
// The hook uses overflow "ignore" and the max_length, max_string, max_depth,
// expand_all and indent_guides options supplied to Install (as in Python, the
// default for indent_guides is false here).
func Install(console *Console, opts ...PrettyOption) func(any) {
	options := resolvePrettyOptions(opts)
	if console == nil {
		console = options.console
	}
	if console == nil {
		console = GetConsole()
	}
	overflow := OverflowIgnore
	if options.overflowSet && options.overflow != nil && *options.overflow != "" {
		overflow = *options.overflow
	}
	return func(value any) {
		if value == nil {
			return
		}
		if IsRichRenderable(value) {
			console.Print(value)
			return
		}
		pretty := NewPretty(value,
			WithPrettyHighlighter(options.highlighter),
			WithPrettyIndentSize(options.indentSize),
			WithPrettyIndentGuides(options.indentGuides),
			withPrettyMaxLengthPtr(options.maxLength),
			withPrettyMaxStringPtr(options.maxString),
			withPrettyMaxDepthPtr(options.maxDepth),
			WithPrettyExpandAll(options.expandAll),
			WithPrettyOverflow(overflow),
		)
		console.Print(pretty)
	}
}

// OrderedMapEntry is a single key/value pair in an [OrderedMap].
type OrderedMapEntry[K comparable, V any] struct {
	Key   K
	Value V
}

// OrderedMap is an insertion-ordered map with typed keys and values. It
// complements Go's unordered map where output order matters: [Pretty] renders
// entries in insertion order and [NewJSONFromData] encodes them in insertion
// order. Set updates a value in place, and [OrderedMap.All] iterates entries in
// order for a range-over-func loop:
//
//	m := rich.NewOrderedMap[string, int]().Set("a", 1).Set("b", 2)
//	for key, value := range m.All() {
//		...
//	}
//
// The zero value is an empty map ready for use. A nil *OrderedMap is treated
// as empty by readers and as a no-op by Set and Delete. Like other maps with
// internal state, an OrderedMap must not be copied after first use: pass the
// *OrderedMap returned by NewOrderedMap.
type OrderedMap[K comparable, V any] struct {
	entries []OrderedMapEntry[K, V]
	index   map[K]int
}

// NewOrderedMap creates an empty OrderedMap.
func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{}
}

// ensureIndex builds the key index when it is missing.
func (m *OrderedMap[K, V]) ensureIndex() {
	if m.index != nil {
		return
	}
	m.index = make(map[K]int, len(m.entries))
	for position, entry := range m.entries {
		if _, exists := m.index[entry.Key]; !exists {
			m.index[entry.Key] = position
		}
	}
}

// Set inserts or updates a value, preserving the insertion order of keys.
// Updating an existing key replaces its value in place. It returns the map for
// chaining.
func (m *OrderedMap[K, V]) Set(key K, value V) *OrderedMap[K, V] {
	if m == nil {
		return m
	}
	m.ensureIndex()
	if position, ok := m.index[key]; ok {
		m.entries[position].Value = value
		return m
	}
	m.index[key] = len(m.entries)
	m.entries = append(m.entries, OrderedMapEntry[K, V]{Key: key, Value: value})
	return m
}

// Get returns the value for key and whether it was present.
func (m *OrderedMap[K, V]) Get(key K) (V, bool) {
	var zero V
	if m == nil || m.index == nil {
		return zero, false
	}
	position, ok := m.index[key]
	if !ok {
		return zero, false
	}
	return m.entries[position].Value, true
}

// Delete removes key, preserving the order of the remaining keys, and reports
// whether the key was present.
func (m *OrderedMap[K, V]) Delete(key K) bool {
	if m == nil || m.index == nil {
		return false
	}
	position, ok := m.index[key]
	if !ok {
		return false
	}
	last := len(m.entries) - 1
	copy(m.entries[position:], m.entries[position+1:])
	var zero OrderedMapEntry[K, V]
	m.entries[last] = zero
	m.entries = m.entries[:last]
	delete(m.index, key)
	for index := position; index < len(m.entries); index++ {
		m.index[m.entries[index].Key] = index
	}
	return true
}

// Len returns the number of entries. It is 0 for a nil map.
func (m *OrderedMap[K, V]) Len() int {
	if m == nil {
		return 0
	}
	return len(m.entries)
}

// Empty reports whether the map has no entries.
func (m *OrderedMap[K, V]) Empty() bool {
	return m.Len() == 0
}

// Clear removes all entries.
func (m *OrderedMap[K, V]) Clear() {
	if m == nil {
		return
	}
	m.entries = nil
	m.index = nil
}

// All returns an iterator over key/value pairs in insertion order.
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if m == nil {
			return
		}
		for _, entry := range m.entries {
			if !yield(entry.Key, entry.Value) {
				return
			}
		}
	}
}

// Keys returns an iterator over keys in insertion order.
func (m *OrderedMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if m == nil {
			return
		}
		for _, entry := range m.entries {
			if !yield(entry.Key) {
				return
			}
		}
	}
}

// Values returns an iterator over values in insertion order.
func (m *OrderedMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if m == nil {
			return
		}
		for _, entry := range m.entries {
			if !yield(entry.Value) {
				return
			}
		}
	}
}

// orderedMap is implemented by every OrderedMap[K, V] instantiation so that
// Pretty and the JSON encoder can render entries in order without knowing the
// type parameters.
type orderedMap interface {
	orderedEntries() iter.Seq2[any, any]
	orderedIdentity() uintptr
}

// orderedEntries iterates over the entries with erased types.
func (m *OrderedMap[K, V]) orderedEntries() iter.Seq2[any, any] {
	return func(yield func(any, any) bool) {
		if m == nil {
			return
		}
		for _, entry := range m.entries {
			if !yield(entry.Key, entry.Value) {
				return
			}
		}
	}
}

// orderedIdentity returns the pointer identity of the map, or 0 for a nil map,
// so Pretty can detect reference cycles.
func (m *OrderedMap[K, V]) orderedIdentity() uintptr {
	if m == nil {
		return 0
	}
	return reflect.ValueOf(m).Pointer()
}

// traverseOrderedMap builds a dict node for an OrderedMap, preserving
// insertion order.
func (t *prettyTraverser) traverseOrderedMap(ordered orderedMap, depth int, root bool) *PrettyNode {
	if t.reachedMaxDepth(depth) {
		return newPrettyNodeWith(PrettyNode{ValueRepr: "{...}"})
	}
	if identity := ordered.orderedIdentity(); identity != 0 {
		visitKey := prettyVisitKey{ptr: identity, kind: reflect.Pointer}
		if t.visited[visitKey] {
			return newPrettyNodeWith(PrettyNode{ValueRepr: "..."})
		}
		t.visited[visitKey] = true
		defer delete(t.visited, visitKey)
	}
	var entries []OrderedMapEntry[any, any]
	for key, value := range ordered.orderedEntries() {
		entries = append(entries, OrderedMapEntry[any, any]{Key: key, Value: value})
	}
	if len(entries) == 0 {
		return newPrettyNodeWith(PrettyNode{Empty: "{}", Children: []*PrettyNode{}, Last: root})
	}
	length := len(entries)
	limit := length
	if t.maxLength != nil && *t.maxLength < limit {
		limit = *t.maxLength
		if limit < 0 {
			limit = 0
		}
	}
	lastItemIndex := length - 1
	children := make([]*PrettyNode, 0, limit+1)
	for index := 0; index < limit; index++ {
		entry := entries[index]
		child := t.traverse(entry.Value, depth+1, false)
		child.KeyRepr = t.keyRepr(entry.Key)
		child.Last = index == lastItemIndex
		children = append(children, child)
	}
	if t.maxLength != nil && length > *t.maxLength {
		children = append(children, newPrettyNodeWith(PrettyNode{
			ValueRepr: fmt.Sprintf("... +%d", length-*t.maxLength),
			Last:      true,
		}))
	}
	return newPrettyNodeWith(PrettyNode{
		OpenBrace:  "{",
		CloseBrace: "}",
		Children:   children,
		Last:       root,
	})
}

// IsExpandable reports whether an object may be expanded by the pretty
// printer. It mirrors rich.pretty.is_expandable, adapted to Go values:
// structs (other than types with a custom Repr/Stringer), maps, ordered maps,
// slices (other than []byte) and arrays are expandable, as are values
// implementing [RichReprProvider] or `Repr() string`.
func IsExpandable(obj any) bool {
	if obj == nil {
		return false
	}
	if ordered, ok := obj.(orderedMap); ok {
		return ordered.orderedIdentity() != 0
	}
	if _, ok := obj.(reflect.Type); ok {
		return false
	}
	if _, ok := obj.(error); ok {
		return false
	}
	if _, ok := obj.(RichReprProvider); ok {
		return true
	}
	if _, ok := obj.(interface{ Repr() string }); ok {
		return true
	}
	rv := reflect.ValueOf(obj)
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return false
		}
		if _, ok := obj.(fmt.Stringer); ok && rv.Elem().Kind() == reflect.Struct {
			return false
		}
		return IsExpandable(rv.Elem().Interface())
	case reflect.Map, reflect.Array:
		return true
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return false
		}
		return true
	case reflect.Struct:
		if _, ok := obj.(fmt.Stringer); ok {
			return false
		}
		return true
	}
	return false
}

var (
	_ Renderable = (*Pretty)(nil)
	_ Measurable = (*Pretty)(nil)
)
