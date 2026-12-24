package core

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	cellspkg "github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// Span is a marked up region in some text. It mirrors rich.text.Span (a
// NamedTuple of start, end and style).
type Span struct {
	// Start is the span start index (inclusive, in characters).
	Start int
	// End is the span end index (exclusive, in characters).
	End int
	// Style is the style associated with the span: a style definition string,
	// a Style (or *Style) value.
	Style geometry.StyleType
}

// NewSpan creates a Span.
func NewSpan(start, end int, style geometry.StyleType) Span {
	return Span{Start: start, End: end, Style: style}
}

// Repr returns the Python repr of the span, e.g. "Span(0, 5, 'bold')".
func (s Span) Repr() string {
	return fmt.Sprintf("Span(%d, %d, %s)", s.Start, s.End, TextStyleRepr(s.Style))
}

// Bool reports whether the span covers at least one character. It mirrors
// Span.__bool__.
func (s Span) Bool() bool {
	return s.End > s.Start
}

// Split splits a span in two at a given offset. The second returned span is
// nil when the offset is outside the span. It mirrors Span.split.
func (s Span) Split(offset int) (Span, *Span) {
	if offset < s.Start {
		return s, nil
	}
	if offset >= s.End {
		return s, nil
	}
	span1 := Span{Start: s.Start, End: min(s.End, offset), Style: s.Style}
	span2 := Span{Start: span1.End, End: s.End, Style: s.Style}
	return span1, &span2
}

// Move returns a new span with start and end moved by offset. It mirrors
// Span.move.
func (s Span) Move(offset int) Span {
	return Span{Start: s.Start + offset, End: s.End + offset, Style: s.Style}
}

// RightCrop crops the span at the given offset. It mirrors Span.right_crop.
func (s Span) RightCrop(offset int) Span {
	if offset >= s.End {
		return s
	}
	return Span{Start: s.Start, End: min(offset, s.End), Style: s.Style}
}

// Extend extends the span by the given number of characters. It mirrors
// Span.extend.
func (s Span) Extend(cells int) Span {
	if cells != 0 {
		return Span{Start: s.Start, End: s.End + cells, Style: s.Style}
	}
	return s
}

// Equal reports whether two spans have the same start, end and style.
func (s Span) Equal(other Span) bool {
	return s.Start == other.Start && s.End == other.End && TextStyleEqual(s.Style, other.Style)
}

// textOptions accumulates the keyword arguments accepted by the Text
// constructors.
type TextOptions struct {
	style        geometry.StyleType
	justify      *geometry.JustifyMethod
	overflow     *geometry.OverflowMethod
	noWrap       *bool
	end          *string
	tabSize      *int
	spans        []Span
	meta         map[string]any
	emoji        *bool
	emojiVariant *EmojiVariant
}

// TextOption is a functional option accepted by [NewText], [TextFromMarkup],
// [TextFromAnsi], [TextStyled] and [TextAssemble]. It stands in for the keyword
// arguments of the Python constructors.
type TextOption func(*TextOptions)

// WithTextStyle sets the base style for the text.
func WithTextStyle(style geometry.StyleType) TextOption {
	return func(o *TextOptions) { o.style = style }
}

// WithTextJustify sets the justify method for the text.
func WithTextJustify(justify geometry.JustifyMethod) TextOption {
	return func(o *TextOptions) {
		value := justify
		o.justify = &value
	}
}

// WithTextOverflow sets the overflow method for the text.
func WithTextOverflow(overflow geometry.OverflowMethod) TextOption {
	return func(o *TextOptions) {
		value := overflow
		o.overflow = &value
	}
}

// WithTextNoWrap sets whether text wrapping is disabled.
func WithTextNoWrap(noWrap bool) TextOption {
	return func(o *TextOptions) {
		value := noWrap
		o.noWrap = &value
	}
}

// WithTextEnd sets the character appended when the text is rendered by a
// console. It defaults to "\n".
func WithTextEnd(end string) TextOption {
	return func(o *TextOptions) {
		value := end
		o.end = &value
	}
}

// WithTextTabSize sets the number of spaces per tab. A value of 0 means "use
// the console tab size" at render time (it is the Go equivalent of an
// unspecified tab size).
func WithTextTabSize(tabSize int) TextOption {
	return func(o *TextOptions) {
		value := tabSize
		o.tabSize = &value
	}
}

// WithTextSpans sets the initial spans of the text.
func WithTextSpans(spans ...Span) TextOption {
	return func(o *TextOptions) { o.spans = append(o.spans, spans...) }
}

// WithTextMeta applies meta data to the whole text. It is used by
// [TextAssemble].
func WithTextMeta(meta map[string]any) TextOption {
	return func(o *TextOptions) { o.meta = meta }
}

// WithTextEmoji enables or disables emoji replacement for [TextFromMarkup].
func WithTextEmoji(emoji bool) TextOption {
	return func(o *TextOptions) {
		value := emoji
		o.emoji = &value
	}
}

// WithTextEmojiVariant sets the emoji variant ("text" or "emoji") for
// [TextFromMarkup].
func WithTextEmojiVariant(variant EmojiVariant) TextOption {
	return func(o *TextOptions) {
		value := variant
		o.emojiVariant = &value
	}
}

// TextPart is a string with an optional style, used by [TextAssemble]. It is
// the Go equivalent of the (text, style) tuple accepted by Text.assemble.
type TextPart struct {
	// Text is the string content of the part.
	Text string
	// Style is the style applied to the part (a style definition string,
	// Style or nil for no style).
	Style geometry.StyleType
}

func applyTextOptions(options []TextOption) TextOptions {
	var accumulated TextOptions
	for _, option := range options {
		if option != nil {
			option(&accumulated)
		}
	}
	return accumulated
}

// NewText creates a Text instance with a base unstyled string. It mirrors
// rich.text.Text.__init__: control codes are stripped from the text.
func NewText(text string, options ...TextOption) *Text {
	opts := applyTextOptions(options)
	sanitized := StripControlCodes(text)
	t := &Text{
		text:  []string{sanitized},
		style: textNormalizeStyle(opts.style),
		spans: []Span{},
	}
	t.length = utf8.RuneCountInString(sanitized)
	t.SetJustify(opts.justify)
	t.SetOverflow(opts.overflow)
	t.SetNoWrap(opts.noWrap)
	if opts.end != nil {
		t.SetEnd(*opts.end)
	}
	if opts.tabSize != nil {
		t.SetTabSize(*opts.tabSize)
	}
	if len(opts.spans) > 0 {
		t.spans = append(t.spans, opts.spans...)
	}
	return t
}

// TextFromMarkup creates a Text instance from a string containing console
// markup. It mirrors Text.from_markup and calls [RenderMarkup].
func TextFromMarkup(text string, options ...TextOption) (*Text, error) {
	opts := applyTextOptions(options)
	style := textNormalizeStyle(opts.style)
	emoji := true
	if opts.emoji != nil {
		emoji = *opts.emoji
	}
	var emojiVariant EmojiVariant
	if opts.emojiVariant != nil {
		emojiVariant = *opts.emojiVariant
	}
	rendered, err := RenderMarkup(text, style, emoji, emojiVariant)
	if err != nil {
		return nil, err
	}
	// As in Python, the constructor arguments are assigned unconditionally
	// (justify and overflow default to nil, end defaults to "\n").
	rendered.SetJustify(opts.justify)
	rendered.SetOverflow(opts.overflow)
	if opts.end != nil {
		rendered.SetEnd(*opts.end)
	} else {
		rendered.SetEnd("\n")
	}
	if opts.noWrap != nil {
		rendered.SetNoWrap(opts.noWrap)
	}
	if opts.tabSize != nil {
		rendered.SetTabSize(*opts.tabSize)
	}
	if opts.meta != nil {
		rendered.ApplyMeta(opts.meta)
	}
	return rendered, nil
}

// TextFromAnsi creates a Text object from a string containing ANSI escape
// codes. It mirrors Text.from_ansi and calls [AnsiDecode].
func TextFromAnsi(text string, options ...TextOption) *Text {
	opts := applyTextOptions(options)
	joiner := NewText("\n")
	joiner.style = textNormalizeStyle(opts.style)
	joiner.SetJustify(opts.justify)
	joiner.SetOverflow(opts.overflow)
	joiner.SetNoWrap(opts.noWrap)
	if opts.end != nil {
		joiner.SetEnd(*opts.end)
	}
	if opts.tabSize != nil {
		joiner.SetTabSize(*opts.tabSize)
	} else {
		joiner.SetTabSize(8)
	}
	lines := AnsiDecode(text)
	return joiner.Join(lines...)
}

// TextStyled constructs a Text instance with a style applied to the entire
// string as a span. A style applied in this way is not used to pad the text
// when it is justified. It mirrors Text.styled.
func TextStyled(text string, style geometry.StyleType, options ...TextOption) *Text {
	styled := NewText(text, options...)
	styled.Stylize(style)
	return styled
}

// TextAssemble constructs a Text instance by combining strings, Texts and
// styled parts. Each part may be a string, a *Text (or Text), or a [TextPart].
// It mirrors Text.assemble.
func TextAssemble(parts []any, options ...TextOption) *Text {
	opts := applyTextOptions(options)
	text := NewText("", options...)
	if text.tabSize == nil {
		text.SetTabSize(8)
	}
	for _, part := range parts {
		switch value := part.(type) {
		case string:
			text.Append(value)
		case *Text:
			text.Append(value)
		case Text:
			text.Append(value)
		case TextPart:
			text.Append(value.Text, value.Style)
		default:
			panic(fmt.Sprintf("rich: TextAssemble: unsupported part type %T", part))
		}
	}
	if len(opts.meta) > 0 {
		text.ApplyMeta(opts.meta)
	}
	return text
}

// Text is a string with color and style. It mirrors rich.text.Text.
//
// The state of a Text is private; use the accessor methods ([Text.Plain],
// [Text.Spans], [Text.Justify], [Text.Overflow], [Text.NoWrap], [Text.End],
// [Text.TabSize], [Text.Style] and their Set counterparts) to read or modify
// it. The zero value is an empty text.
type Text struct {
	text     []string
	style    geometry.StyleType
	justify  *geometry.JustifyMethod
	overflow *geometry.OverflowMethod
	noWrap   *bool
	end      *string
	tabSize  *int
	spans    []Span
	length   int
}

// Plain gets the text as a single string. It mirrors the Text.plain property.
func (t *Text) Plain() string {
	if len(t.text) != 1 {
		t.text = []string{strings.Join(t.text, "")}
	}
	return t.text[0]
}

// SetPlain sets the text to a new value. Control codes are stripped and spans
// beyond the new end of the text are trimmed. It mirrors the plain setter.
func (t *Text) SetPlain(newText string) {
	if newText == t.Plain() {
		return
	}
	sanitized := StripControlCodes(newText)
	t.text = []string{sanitized}
	oldLength := t.length
	t.length = utf8.RuneCountInString(sanitized)
	if oldLength > t.length {
		t.TrimSpans()
	}
}

// Spans gets the internal list of spans. It mirrors the Text.spans property,
// which returns a reference to the internal list.
func (t *Text) Spans() []Span {
	if t.spans == nil {
		return []Span{}
	}
	return t.spans
}

// SetSpans sets the spans (copying the slice). It mirrors the spans setter.
func (t *Text) SetSpans(spans []Span) {
	t.spans = append([]Span{}, spans...)
}

// Style gets the base style of the text. It mirrors the Text.style attribute.
func (t *Text) Style() geometry.StyleType {
	if t.style == nil {
		return ""
	}
	return t.style
}

// SetStyle sets the base style of the text.
func (t *Text) SetStyle(style geometry.StyleType) {
	t.style = textNormalizeStyle(style)
}

// Justify gets the justify method, or nil when unset. It mirrors Text.justify.
func (t *Text) Justify() *geometry.JustifyMethod {
	if t.justify == nil {
		return nil
	}
	value := *t.justify
	return &value
}

// SetJustify sets the justify method; nil clears it.
func (t *Text) SetJustify(justify *geometry.JustifyMethod) {
	if justify == nil {
		t.justify = nil
		return
	}
	value := *justify
	t.justify = &value
}

// Overflow gets the overflow method, or nil when unset. It mirrors
// Text.overflow.
func (t *Text) Overflow() *geometry.OverflowMethod {
	if t.overflow == nil {
		return nil
	}
	value := *t.overflow
	return &value
}

// SetOverflow sets the overflow method; nil clears it.
func (t *Text) SetOverflow(overflow *geometry.OverflowMethod) {
	if overflow == nil {
		t.overflow = nil
		return
	}
	value := *overflow
	t.overflow = &value
}

// NoWrap gets the no_wrap setting, or nil when unset. It mirrors Text.no_wrap.
func (t *Text) NoWrap() *bool {
	if t.noWrap == nil {
		return nil
	}
	value := *t.noWrap
	return &value
}

// SetNoWrap sets the no_wrap setting; nil clears it.
func (t *Text) SetNoWrap(noWrap *bool) {
	if noWrap == nil {
		t.noWrap = nil
		return
	}
	value := *noWrap
	t.noWrap = &value
}

// End gets the character appended when the text is rendered. It defaults to
// "\n". It mirrors Text.end.
func (t *Text) End() string {
	if t.end == nil {
		return "\n"
	}
	return *t.end
}

// SetEnd sets the end character.
func (t *Text) SetEnd(end string) {
	value := end
	t.end = &value
}

// TabSize gets the number of spaces per tab, or nil when unset (in which case
// the console tab size is used). It mirrors Text.tab_size.
func (t *Text) TabSize() *int {
	if t.tabSize == nil {
		return nil
	}
	value := *t.tabSize
	return &value
}

// SetTabSize sets the number of spaces per tab.
func (t *Text) SetTabSize(tabSize int) {
	value := tabSize
	t.tabSize = &value
}

// Len returns the number of characters (code points) in the text. It mirrors
// Text.__len__.
func (t *Text) Len() int {
	return t.length
}

// Bool reports whether the text is non-empty. It mirrors Text.__bool__.
func (t *Text) Bool() bool {
	return t.length != 0
}

// String returns the plain text. It mirrors Text.__str__.
func (t *Text) String() string {
	return t.Plain()
}

// Repr returns the Python repr of the text, e.g. "<text 'foo' [] ”>".
func (t *Text) Repr() string {
	parts := make([]string, len(t.spans))
	for index, span := range t.spans {
		parts[index] = span.Repr()
	}
	return fmt.Sprintf("<text %s [%s] %s>", color.ColorPyRepr(t.Plain()), strings.Join(parts, ", "), TextStyleRepr(t.Style()))
}

// CellLen returns the number of terminal cells required to render this text.
// It mirrors the Text.cell_len property.
func (t *Text) CellLen() int {
	return cellspkg.CellLen(t.Plain())
}

// Markup returns console markup which renders this Text. It mirrors the
// Text.markup property (including rich's markup escaping rules).
func (t *Text) Markup() string {
	plain := t.Plain()
	type markupSpan struct {
		offset  int
		closing bool
		style   geometry.StyleType
	}
	markupSpans := make([]markupSpan, 0, len(t.spans)*2+2)
	markupSpans = append(markupSpans, markupSpan{0, false, t.Style()})
	for _, span := range t.spans {
		markupSpans = append(markupSpans, markupSpan{span.Start, false, span.Style})
	}
	for _, span := range t.spans {
		markupSpans = append(markupSpans, markupSpan{span.End, true, span.Style})
	}
	markupSpans = append(markupSpans, markupSpan{utf8.RuneCountInString(plain), true, t.Style()})
	sort.SliceStable(markupSpans, func(i, j int) bool {
		left, right := markupSpans[i], markupSpans[j]
		if left.offset != right.offset {
			return left.offset < right.offset
		}
		if left.closing != right.closing {
			return !left.closing
		}
		return false
	})
	var builder strings.Builder
	position := 0
	for _, item := range markupSpans {
		if item.offset > position {
			builder.WriteString(textEscapeMarkup(textSliceRunes(plain, position, item.offset)))
			position = item.offset
		}
		if TextStyleTruthy(item.style) {
			builder.WriteString("[")
			if item.closing {
				builder.WriteString("/")
			}
			builder.WriteString(TextStyleString(item.style))
			builder.WriteString("]")
		}
	}
	return builder.String()
}

// BlankCopy returns a new Text with copied metadata (base style, justify,
// overflow, no_wrap, end and tab_size) but not the string or spans. The
// optional argument supplies the plain text (default ""). It mirrors
// Text.blank_copy.
func (t *Text) BlankCopy(plain ...string) *Text {
	text := ""
	if len(plain) > 0 {
		text = plain[0]
	}
	copied := NewText(text)
	copied.style = t.Style()
	copied.SetJustify(t.justify)
	copied.SetOverflow(t.overflow)
	copied.SetNoWrap(t.noWrap)
	if t.end != nil {
		copied.SetEnd(*t.end)
	}
	if t.tabSize != nil {
		copied.SetTabSize(*t.tabSize)
	}
	return copied
}

// Copy returns a copy of this instance (plain text, metadata and spans). It
// mirrors Text.copy.
func (t *Text) Copy() *Text {
	copied := t.BlankCopy(t.Plain())
	copied.spans = append([]Span{}, t.spans...)
	return copied
}

// stylizeRange normalizes the optional [start, end] arguments shared by
// Stylize, StylizeBefore and ApplyMeta. A missing start means 0 and a missing
// end means "to the end of the text" (represented by nil).
func stylizeRange(length int, rangeArgs []int) (int, *int) {
	start := 0
	var end *int
	if len(rangeArgs) > 0 {
		start = rangeArgs[0]
	}
	if len(rangeArgs) > 1 {
		value := rangeArgs[1]
		end = &value
	}
	if len(rangeArgs) > 2 {
		panic("rich: Stylize accepts at most start and end offsets")
	}
	if start < 0 {
		start = length + start
	}
	var resolvedEnd int
	if end == nil {
		resolvedEnd = length
	} else {
		resolvedEnd = *end
		if resolvedEnd < 0 {
			resolvedEnd = length + resolvedEnd
		}
	}
	if start >= length || resolvedEnd <= start {
		return -1, nil
	}
	return start, &resolvedEnd
}

// Stylize applies a style to the text, or a portion of the text. Optional
// arguments are start (default 0) and end (default: end of text); negative
// offsets count from the end. It mirrors Text.stylize.
func (t *Text) Stylize(style geometry.StyleType, rangeArgs ...int) {
	if !TextStyleTruthy(style) {
		return
	}
	length := t.Len()
	start, end := stylizeRange(length, rangeArgs)
	if end == nil {
		return
	}
	t.spans = append(t.spans, Span{Start: start, End: min(length, *end), Style: style})
}

// StylizeBefore applies a style to the text, or a portion of the text, before
// other styles already present. Optional arguments are as for [Text.Stylize].
// It mirrors Text.stylize_before.
func (t *Text) StylizeBefore(style geometry.StyleType, rangeArgs ...int) {
	if !TextStyleTruthy(style) {
		return
	}
	length := t.Len()
	start, end := stylizeRange(length, rangeArgs)
	if end == nil {
		return
	}
	span := Span{Start: start, End: min(length, *end), Style: style}
	t.spans = append([]Span{span}, t.spans...)
}

// ApplyMeta applies meta data to the text, or a portion of the text. Optional
// arguments are start and end as for [Text.Stylize]. It mirrors Text.apply_meta.
func (t *Text) ApplyMeta(meta map[string]any, rangeArgs ...int) {
	t.Stylize(stylepkg.StyleFromMeta(meta), rangeArgs...)
}

// On applies event handlers (used by the Textual project). Keys of handlers
// are prefixed with "@" and merged into meta. It mirrors Text.on and returns
// the text for chaining. As in Python, a non-nil meta map is modified in place.
func (t *Text) On(meta map[string]any, handlers ...map[string]any) *Text {
	if meta == nil {
		meta = map[string]any{}
	}
	for _, handlerSet := range handlers {
		for key, value := range handlerSet {
			meta["@"+key] = value
		}
	}
	t.Stylize(stylepkg.StyleFromMeta(meta))
	return t
}

// RemoveSuffix removes a suffix if it exists. It mirrors Text.remove_suffix.
func (t *Text) RemoveSuffix(suffix string) {
	if strings.HasSuffix(t.Plain(), suffix) {
		t.RightCrop(utf8.RuneCountInString(suffix))
	}
}

// GetStyleAtOffset returns the combined style of the character at the given
// offset (negative offsets count from the end). It mirrors
// Text.get_style_at_offset.
func (t *Text) GetStyleAtOffset(console Console, offset int) stylepkg.Style {
	if offset < 0 {
		offset = t.Len() + offset
	}
	style := textConsoleGetStyle(console, t.Style()).Copy()
	for _, span := range t.spans {
		if span.End > offset && offset >= span.Start {
			spanStyle := textConsoleGetStyle(console, span.Style, stylepkg.NullStyle())
			style = style.Add(&spanStyle)
		}
	}
	return style
}

// ExtendStyle extends the text by the given number of spaces where the spaces
// have the same style as the last character. It mirrors Text.extend_style.
func (t *Text) ExtendStyle(spaces int) {
	if spaces <= 0 {
		return
	}
	newSpaces := strings.Repeat(" ", spaces)
	if len(t.spans) > 0 {
		endOffset := t.Len()
		for index := range t.spans {
			if t.spans[index].End >= endOffset {
				t.spans[index] = t.spans[index].Extend(spaces)
			}
		}
		t.text = append(t.text, newSpaces)
		t.length += spaces
	} else {
		t.SetPlain(t.Plain() + newSpaces)
	}
}

// HighlightRegex highlights text with a regular expression, where named groups
// are translated to styles. reHighlight may be a pattern string or a compiled
// *regexp.Regexp. style may be nil, a style definition/Style, or a callback
// func(string) StyleType which receives the matched text (the Go equivalent of
// Python's GetStyleCallable). Optional stylePrefix is prepended to named group
// styles. It mirrors Text.highlight_regex and returns the number of matches.
//
// Note that Go regular expressions use RE2 syntax rather than Python's re
// syntax; named groups use the same (?P<name>...) form.
func (t *Text) HighlightRegex(reHighlight any, style any, stylePrefix ...string) int {
	var compiled *regexp.Regexp
	switch value := reHighlight.(type) {
	case string:
		pattern, err := regexp.Compile(value)
		if err != nil {
			panic(err)
		}
		compiled = pattern
	case *regexp.Regexp:
		if value == nil {
			panic("rich: HighlightRegex: nil regular expression")
		}
		compiled = value
	default:
		panic(fmt.Sprintf("rich: HighlightRegex: expected string or *regexp.Regexp, got %T", reHighlight))
	}

	prefix := ""
	if len(stylePrefix) > 0 {
		prefix = stylePrefix[0]
	}

	var styleFunc func(string) geometry.StyleType
	var styleValue geometry.StyleType
	hasStyle := false
	switch value := style.(type) {
	case nil:
		hasStyle = false
	case func(string) geometry.StyleType:
		if value != nil {
			styleFunc = value
			hasStyle = true
		}
	case func(string) (geometry.StyleType, bool):
		if value != nil {
			styleFunc = func(match string) geometry.StyleType {
				result, ok := value(match)
				if !ok {
					return nil
				}
				return result
			}
			hasStyle = true
		}
	default:
		styleValue = style
		hasStyle = TextStyleTruthy(style)
	}

	plain := t.Plain()
	byteToRune := textByteRuneOffsets(plain)
	names := compiled.SubexpNames()
	count := 0
	for _, match := range compiled.FindAllStringSubmatchIndex(plain, -1) {
		start := byteToRune[match[0]]
		end := byteToRune[match[1]]
		if hasStyle {
			var matchStyle geometry.StyleType
			if styleFunc != nil {
				matchStyle = styleFunc(plain[match[0]:match[1]])
			} else {
				matchStyle = styleValue
			}
			if matchStyle != nil && end > start {
				t.spans = append(t.spans, Span{Start: start, End: end, Style: matchStyle})
			}
		}
		count++
		for groupIndex := 1; groupIndex < len(names); groupIndex++ {
			name := names[groupIndex]
			if name == "" {
				continue
			}
			groupStart := match[2*groupIndex]
			groupEnd := match[2*groupIndex+1]
			if groupStart != -1 && groupEnd > groupStart {
				t.spans = append(t.spans, Span{
					Start: byteToRune[groupStart],
					End:   byteToRune[groupEnd],
					Style: prefix + name,
				})
			}
		}
	}
	return count
}

// HighlightWords highlights words with a style. It mirrors
// Text.highlight_words: optional caseSensitive defaults to true. It returns
// the number of matches.
func (t *Text) HighlightWords(words []string, style geometry.StyleType, caseSensitive ...bool) int {
	sensitive := true
	if len(caseSensitive) > 0 {
		sensitive = caseSensitive[0]
	}
	quoted := make([]string, len(words))
	for index, word := range words {
		quoted[index] = regexp.QuoteMeta(word)
	}
	pattern := strings.Join(quoted, "|")
	if !sensitive {
		pattern = "(?i)" + pattern
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	plain := t.Plain()
	byteToRune := textByteRuneOffsets(plain)
	count := 0
	for _, match := range compiled.FindAllStringIndex(plain, -1) {
		t.spans = append(t.spans, Span{
			Start: byteToRune[match[0]],
			End:   byteToRune[match[1]],
			Style: style,
		})
		count++
	}
	return count
}

// RStrip strips whitespace from the end of the text. It mirrors Text.rstrip.
func (t *Text) RStrip() {
	t.SetPlain(strings.TrimRightFunc(t.Plain(), py.IsSpace))
}

// RStripEnd removes whitespace beyond a certain width at the end of the text.
// It mirrors Text.rstrip_end.
func (t *Text) RStripEnd(size int) {
	textLength := t.Len()
	if textLength <= size {
		return
	}
	excess := textLength - size
	runes := []rune(t.Plain())
	start := len(runes)
	for start > 0 && py.IsSpace(runes[start-1]) {
		start--
	}
	whitespaceCount := len(runes) - start
	if whitespaceCount > 0 {
		t.RightCrop(min(whitespaceCount, excess))
	}
}

// SetLength sets a new length of the text, clipping or padding as required. It
// mirrors Text.set_length.
func (t *Text) SetLength(newLength int) {
	length := t.Len()
	if length == newLength {
		return
	}
	if length < newLength {
		t.PadRight(newLength - length)
	} else {
		t.RightCrop(length - newLength)
	}
}

// Render implements [Renderable]. It is the Go equivalent of
// Text.__rich_console__: the text is wrapped and justified according to the
// console options and the text's own justify, overflow, no_wrap and tab_size
// settings, and each line is rendered followed by the text's end character.
func (t *Text) Render(console Console, options geometry.ConsoleOptions) []Segment {
	tabSize := 8
	if t.tabSize != nil {
		tabSize = *t.tabSize
	} else if console != nil {
		tabSize = console.GetTabSize()
	}
	justify := geometry.JustifyDefault
	if t.justify != nil && *t.justify != "" {
		justify = *t.justify
	} else if options.Justify != nil && *options.Justify != "" {
		justify = *options.Justify
	}
	overflow := geometry.OverflowFold
	if t.overflow != nil && *t.overflow != "" {
		overflow = *t.overflow
	} else if options.Overflow != nil && *options.Overflow != "" {
		overflow = *options.Overflow
	}
	noWrap := textPickBool(t.noWrap, options.NoWrap)
	lines := t.Wrap(console, options.MaxWidth, WrapOptions{
		Justify:  justify,
		Overflow: overflow,
		TabSize:  tabSize,
		NoWrap:   &noWrap,
	})
	allLines := NewText("\n").Join(lines.All()...)
	return allLines.RenderSegments(console, t.End())
}

// RenderSegments renders the text as segments, optionally ending with end
// (which is only emitted when non-empty). It mirrors Text.render(console, end)
// from Python.
func (t *Text) RenderSegments(console Console, end ...string) []Segment {
	endText := ""
	if len(end) > 0 {
		endText = end[0]
	}
	text := t.Plain()
	segments := make([]Segment, 0)
	if len(t.spans) == 0 {
		segments = append(segments, Segment{Text: text})
		if endText != "" {
			segments = append(segments, Segment{Text: endText})
		}
		return segments
	}

	type spanEvent struct {
		offset  int
		leaving bool
		styleID int
	}
	styleMap := make(map[int]stylepkg.Style, len(t.spans)+1)
	events := make([]spanEvent, 0, len(t.spans)*2+2)
	events = append(events, spanEvent{0, false, 0})
	for index, span := range t.spans {
		styleMap[index+1] = textConsoleGetStyle(console, span.Style, stylepkg.NullStyle())
		events = append(events, spanEvent{span.Start, false, index + 1})
	}
	for index, span := range t.spans {
		events = append(events, spanEvent{span.End, true, index + 1})
	}
	events = append(events, spanEvent{utf8.RuneCountInString(text), true, 0})
	styleMap[0] = textConsoleGetStyle(console, t.Style(), stylepkg.NullStyle())

	sort.SliceStable(events, func(i, j int) bool {
		left, right := events[i], events[j]
		if left.offset != right.offset {
			return left.offset < right.offset
		}
		if left.leaving != right.leaving {
			return !left.leaving
		}
		return left.styleID < right.styleID
	})

	stack := make([]int, 0, len(t.spans)+1)
	getCurrentStyle := func() stylepkg.Style {
		ids := append([]int(nil), stack...)
		sort.Ints(ids)
		styles := make([]stylepkg.Style, len(ids))
		for index, id := range ids {
			styles[index] = styleMap[id]
		}
		return stylepkg.Combine(styles...)
	}

	for index := 0; index+1 < len(events); index++ {
		current := events[index]
		next := events[index+1]
		if current.leaving {
			found := false
			for position, id := range stack {
				if id == current.styleID {
					stack = append(stack[:position], stack[position+1:]...)
					found = true
					break
				}
			}
			if !found {
				panic("rich: RenderSegments: style stack underflow")
			}
		} else {
			stack = append(stack, current.styleID)
		}
		if next.offset > current.offset {
			currentStyle := getCurrentStyle()
			segments = append(segments, Segment{
				Text:  textSliceRunes(text, current.offset, next.offset),
				Style: &currentStyle,
			})
		}
	}
	if endText != "" {
		segments = append(segments, Segment{Text: endText})
	}
	return segments
}

// Measure implements [Measurable]. It returns the minimum (longest word) and
// maximum (longest line) cell widths of the text. It mirrors
// Text.__rich_measure__.
func (t *Text) Measure(_ Console, _ geometry.ConsoleOptions) Measurement {
	text := t.Plain()
	lines := py.SplitLines(text)
	maxTextWidth := 0
	for _, line := range lines {
		if width := cellspkg.CellLen(line); width > maxTextWidth {
			maxTextWidth = width
		}
	}
	minTextWidth := maxTextWidth
	words := py.SplitWords(text)
	if len(words) > 0 {
		minTextWidth = 0
		for _, word := range words {
			if width := cellspkg.CellLen(word); width > minTextWidth {
				minTextWidth = width
			}
		}
	}
	return Measurement{Minimum: minTextWidth, Maximum: maxTextWidth}
}

// Join joins the given Text instances with this instance as the separator. It
// mirrors Text.join.
func (t *Text) Join(lines ...*Text) *Text {
	newText := t.BlankCopy()
	offset := 0
	addLine := func(line *Text) {
		newText.text = append(newText.text, line.text...)
		if TextStyleTruthy(line.style) {
			newText.spans = append(newText.spans, Span{Start: offset, End: offset + line.Len(), Style: line.style})
		}
		for _, span := range line.spans {
			newText.spans = append(newText.spans, Span{
				Start: offset + span.Start,
				End:   offset + span.End,
				Style: span.Style,
			})
		}
		offset += line.Len()
	}
	if t.Plain() != "" {
		for index, line := range lines {
			addLine(line)
			if index < len(lines)-1 {
				addLine(t)
			}
		}
	} else {
		for _, line := range lines {
			addLine(line)
		}
	}
	newText.length = offset
	return newText
}

// ExpandTabs converts tabs to spaces. The optional argument is the tab size;
// without it the text's tab_size is used, falling back to 8. It mirrors
// Text.expand_tabs.
func (t *Text) ExpandTabs(tabSize ...int) {
	if !strings.Contains(t.Plain(), "\t") {
		return
	}
	size := 8
	if len(tabSize) > 0 {
		size = tabSize[0]
	} else if t.tabSize != nil {
		size = *t.tabSize
	}

	newText := make([]*Text, 0)
	for _, line := range t.SplitLines(SplitOptions{IncludeSeparator: true}).All() {
		if !strings.Contains(line.Plain(), "\t") {
			newText = append(newText, line)
			continue
		}
		cellPosition := 0
		parts := line.Split("\t", SplitOptions{IncludeSeparator: true})
		for _, part := range parts.All() {
			if strings.HasSuffix(part.Plain(), "\t") {
				lastIndex := len(part.text) - 1
				runes := []rune(part.text[lastIndex])
				part.text[lastIndex] = string(runes[:len(runes)-1]) + " "
				cellPosition += part.CellLen()
				tabRemainder := cellPosition % size
				if tabRemainder != 0 {
					spaces := size - tabRemainder
					part.ExtendStyle(spaces)
					cellPosition += spaces
				}
			} else {
				cellPosition += part.CellLen()
			}
			newText = append(newText, part)
		}
	}

	result := NewText("").Join(newText...)
	plain := result.Plain()
	t.text = []string{plain}
	t.length = utf8.RuneCountInString(plain)
	t.spans = append([]Span{}, result.spans...)
}

// TruncateOptions configures [Text.Truncate]. The zero value selects the
// Python defaults: use the text's overflow setting (or "fold") and no padding.
type TruncateOptions struct {
	// Overflow is "crop", "fold", "ellipsis" or "ignore"; empty means use the
	// text's overflow setting, then "fold".
	Overflow geometry.OverflowMethod
	// Pad pads with spaces when the text is shorter than the maximum width.
	Pad bool
}

// Truncate truncates the text if it is longer than a given width (in cells).
// It mirrors Text.truncate.
func (t *Text) Truncate(maxWidth int, options ...TruncateOptions) {
	overflow := geometry.OverflowFold
	pad := false
	if len(options) > 0 {
		pad = options[0].Pad
		if options[0].Overflow != "" {
			overflow = options[0].Overflow
		} else if t.overflow != nil && *t.overflow != "" {
			overflow = *t.overflow
		}
	} else if t.overflow != nil && *t.overflow != "" {
		overflow = *t.overflow
	}
	if overflow == geometry.OverflowIgnore {
		return
	}
	length := cellspkg.CellLen(t.Plain())
	if length > maxWidth {
		if overflow == geometry.OverflowEllipsis {
			t.SetPlain(cellspkg.SetCellSize(t.Plain(), maxWidth-1) + "…")
		} else {
			t.SetPlain(cellspkg.SetCellSize(t.Plain(), maxWidth))
		}
	}
	if pad && length < maxWidth {
		spaces := maxWidth - length
		newPlain := t.Plain() + strings.Repeat(" ", spaces)
		t.text = []string{newPlain}
		t.length = utf8.RuneCountInString(newPlain)
	}
}

// TrimSpans removes or modifies any spans that are over the end of the text.
// It mirrors Text._trim_spans.
func (t *Text) TrimSpans() {
	maxOffset := utf8.RuneCountInString(t.Plain())
	spans := make([]Span, 0, len(t.spans))
	for _, span := range t.spans {
		if span.Start >= maxOffset {
			continue
		}
		if span.End < maxOffset {
			spans = append(spans, span)
		} else {
			spans = append(spans, Span{Start: span.Start, End: min(maxOffset, span.End), Style: span.Style})
		}
	}
	t.spans = spans
}

// Pad pads left and right with a given number of characters. The optional
// character must be a single character and defaults to " ". It mirrors
// Text.pad.
func (t *Text) Pad(count int, character ...string) {
	ch := textPadCharacter(character)
	if count != 0 {
		padCharacters := TextPyRepeat(ch, count)
		t.SetPlain(padCharacters + t.Plain() + padCharacters)
		for index := range t.spans {
			t.spans[index] = Span{
				Start: t.spans[index].Start + count,
				End:   t.spans[index].End + count,
				Style: t.spans[index].Style,
			}
		}
	}
}

// PadLeft pads the left with a given character. The optional character must be
// a single character and defaults to " ". It mirrors Text.pad_left.
func (t *Text) PadLeft(count int, character ...string) {
	ch := textPadCharacter(character)
	if count != 0 {
		t.SetPlain(TextPyRepeat(ch, count) + t.Plain())
		for index := range t.spans {
			t.spans[index] = Span{
				Start: t.spans[index].Start + count,
				End:   t.spans[index].End + count,
				Style: t.spans[index].Style,
			}
		}
	}
}

// PadRight pads the right with a given character. The optional character must
// be a single character and defaults to " ". It mirrors Text.pad_right.
func (t *Text) PadRight(count int, character ...string) {
	ch := textPadCharacter(character)
	if count != 0 {
		t.SetPlain(t.Plain() + TextPyRepeat(ch, count))
	}
}

// Align aligns text to a given width by truncating and padding. The optional
// character defaults to " ". It mirrors Text.align.
func (t *Text) Align(align geometry.AlignMethod, width int, character ...string) {
	t.Truncate(width)
	excessSpace := width - cellspkg.CellLen(t.Plain())
	if excessSpace != 0 {
		switch align {
		case geometry.AlignLeft:
			t.PadRight(excessSpace, character...)
		case geometry.AlignCenter:
			left := py.FloorDivInt(excessSpace, 2)
			t.PadLeft(left, character...)
			t.PadRight(excessSpace-left, character...)
		default:
			t.PadLeft(excessSpace, character...)
		}
	}
}

// Append adds text with an optional style, and returns the text for chaining.
// text may be a string, *Text or Text. Passing a style with a Text is an error
// (as in Python it panics, mirroring ValueError). It mirrors Text.append.
func (t *Text) Append(text any, style ...geometry.StyleType) *Text {
	switch value := text.(type) {
	case string:
		if utf8.RuneCountInString(value) > 0 {
			sanitized := StripControlCodes(value)
			t.text = append(t.text, sanitized)
			offset := t.Len()
			textLength := utf8.RuneCountInString(sanitized)
			if len(style) > 0 && TextStyleTruthy(style[0]) {
				t.spans = append(t.spans, Span{Start: offset, End: offset + textLength, Style: style[0]})
			}
			t.length += textLength
		}
		return t
	case *Text:
		if value == nil {
			panic("rich: Only str or Text can be appended to Text")
		}
		if value.Len() > 0 {
			if len(style) > 0 && style[0] != nil {
				panic("rich: style must not be set when appending Text instance")
			}
			return t.appendTextInternal(value)
		}
		return t
	case Text:
		if value.Len() > 0 {
			if len(style) > 0 && style[0] != nil {
				panic("rich: style must not be set when appending Text instance")
			}
			return t.appendTextInternal(&value)
		}
		return t
	default:
		panic("rich: Only str or Text can be appended to Text")
	}
}

// AppendText appends another Text instance. It mirrors Text.append_text.
func (t *Text) AppendText(text *Text) *Text {
	return t.appendTextInternal(text)
}

func (t *Text) appendTextInternal(text *Text) *Text {
	textLength := t.length
	if TextStyleTruthy(text.style) {
		t.spans = append(t.spans, Span{Start: textLength, End: textLength + text.Len(), Style: text.style})
	}
	plain := text.Plain()
	t.text = append(t.text, plain)
	sourceSpans := append([]Span(nil), text.spans...)
	for _, span := range sourceSpans {
		t.spans = append(t.spans, Span{
			Start: span.Start + textLength,
			End:   span.End + textLength,
			Style: span.Style,
		})
	}
	t.length += text.Len()
	return t
}

// TextToken is a string and style pair accepted by [Text.AppendTokens].
type TextToken struct {
	// Text is the content to append.
	Text string
	// Style is the style applied to the content (nil or empty for none).
	Style geometry.StyleType
}

// AppendTokens appends an iterable of content and style pairs, returning the
// text for chaining. Control codes are stripped from the content. It mirrors
// Text.append_tokens.
func (t *Text) AppendTokens(tokens ...TextToken) *Text {
	offset := t.Len()
	for _, token := range tokens {
		content := StripControlCodes(token.Text)
		t.text = append(t.text, content)
		contentLength := utf8.RuneCountInString(content)
		if TextStyleTruthy(token.Style) {
			t.spans = append(t.spans, Span{Start: offset, End: offset + contentLength, Style: token.Style})
		}
		offset += contentLength
	}
	t.length = offset
	return t
}

// CopyStyles copies spans from another Text instance. The texts must be the
// same length (this is not checked, as in Python). It mirrors Text.copy_styles.
func (t *Text) CopyStyles(text *Text) {
	t.spans = append(t.spans, text.spans...)
}

// SplitOptions configures [Text.Split] and [Text.SplitLines].
type SplitOptions struct {
	// IncludeSeparator keeps the separator at the end of each line.
	IncludeSeparator bool
	// AllowBlank keeps a trailing blank line when the text ends with the
	// separator.
	AllowBlank bool
}

// Split splits rich text into lines, preserving styles. It mirrors Text.split.
// The separator must not be empty (an empty separator panics, mirroring the
// Python assertion).
func (t *Text) Split(separator string, options ...SplitOptions) *Lines {
	if separator == "" {
		panic("rich: separator must not be empty")
	}
	var opts SplitOptions
	if len(options) > 0 {
		opts = options[0]
	}
	text := t.Plain()
	matches := textFindAllRunes(text, separator)
	if len(matches) == 0 {
		return NewLines(t.Copy())
	}

	offsets := make([]int, 0, len(matches)*2)
	if opts.IncludeSeparator {
		for _, match := range matches {
			offsets = append(offsets, match[1])
		}
	} else {
		for _, match := range matches {
			offsets = append(offsets, match[0], match[1])
		}
	}
	lines := t.Divide(offsets...)
	if !opts.IncludeSeparator {
		filtered := make([]*Text, 0, lines.Len())
		for _, line := range lines.All() {
			if line.Plain() != separator {
				filtered = append(filtered, line)
			}
		}
		lines = NewLines(filtered...)
	}
	if !opts.AllowBlank && strings.HasSuffix(text, separator) {
		lines.Pop()
	}
	return lines
}

// SplitLines splits the text on "\n", preserving styles. It is equivalent to
// Python's Text.split() with the default separator.
func (t *Text) SplitLines(options ...SplitOptions) *Lines {
	return t.Split("\n", options...)
}

// Divide divides text into a number of lines at the given character offsets.
// It mirrors Text.divide.
func (t *Text) Divide(offsets ...int) *Lines {
	if len(offsets) == 0 {
		return NewLines(t.Copy())
	}
	text := t.Plain()
	textLength := utf8.RuneCountInString(text)
	divideOffsets := make([]int, 0, len(offsets)+2)
	divideOffsets = append(divideOffsets, 0)
	divideOffsets = append(divideOffsets, offsets...)
	divideOffsets = append(divideOffsets, textLength)
	lineCount := len(divideOffsets) - 1

	type lineRange struct{ start, end int }
	ranges := make([]lineRange, lineCount)
	lines := make([]*Text, 0, lineCount)
	for index := 0; index < lineCount; index++ {
		ranges[index] = lineRange{divideOffsets[index], divideOffsets[index+1]}
		line := NewText(textSliceRunes(text, ranges[index].start, ranges[index].end))
		line.style = t.Style()
		line.SetJustify(t.justify)
		line.SetOverflow(t.overflow)
		lines = append(lines, line)
	}
	newLines := NewLines(lines...)
	if len(t.spans) == 0 {
		return newLines
	}

	for _, span := range t.spans {
		spanStart, spanEnd, spanStyle := span.Start, span.End, span.Style
		lowerBound := 0
		upperBound := lineCount
		startLineNo := py.FloorDivInt(lowerBound+upperBound, 2)
		var lineStart, lineEnd int
	searchStart:
		for {
			lineRangeAt := ranges[startLineNo]
			lineStart, lineEnd = lineRangeAt.start, lineRangeAt.end
			switch {
			case spanStart < lineStart:
				upperBound = startLineNo - 1
			case spanStart > lineEnd:
				lowerBound = startLineNo + 1
			default:
				break searchStart
			}
			startLineNo = py.FloorDivInt(lowerBound+upperBound, 2)
		}

		var endLineNo int
		if spanEnd < lineEnd {
			endLineNo = startLineNo
		} else {
			endLineNo = startLineNo
			lowerBound = startLineNo
			upperBound = lineCount
		searchEnd:
			for {
				lineRangeAt := ranges[endLineNo]
				lineStart, lineEnd = lineRangeAt.start, lineRangeAt.end
				switch {
				case spanEnd < lineStart:
					upperBound = endLineNo - 1
				case spanEnd > lineEnd:
					lowerBound = endLineNo + 1
				default:
					break searchEnd
				}
				endLineNo = py.FloorDivInt(lowerBound+upperBound, 2)
			}
		}

		for lineNo := startLineNo; lineNo <= endLineNo; lineNo++ {
			lineRangeAt := ranges[lineNo]
			newStart := max(0, spanStart-lineRangeAt.start)
			newEnd := min(spanEnd-lineRangeAt.start, lineRangeAt.end-lineRangeAt.start)
			if newEnd > newStart {
				newLines.lines[lineNo].spans = append(newLines.lines[lineNo].spans, Span{
					Start: newStart,
					End:   newEnd,
					Style: spanStyle,
				})
			}
		}
	}
	return newLines
}

// RightCrop removes a number of characters from the end of the text (one by
// default). It mirrors Text.right_crop.
func (t *Text) RightCrop(amount ...int) {
	crop := 1
	if len(amount) > 0 {
		crop = amount[0]
	}
	plain := t.Plain()
	maxOffset := utf8.RuneCountInString(plain) - crop
	spans := make([]Span, 0, len(t.spans))
	for _, span := range t.spans {
		if span.Start >= maxOffset {
			continue
		}
		if span.End < maxOffset {
			spans = append(spans, span)
		} else {
			spans = append(spans, Span{Start: span.Start, End: min(maxOffset, span.End), Style: span.Style})
		}
	}
	t.spans = spans
	t.text = []string{textSliceRunes(plain, 0, -crop)}
	t.length -= crop
}

// WrapOptions configures [Text.Wrap]. The zero value selects the Python
// defaults: inherit justify/overflow/no_wrap from the Text, tab size 8.
type WrapOptions struct {
	// Justify overrides the text's justify ("default", "left", "center",
	// "full" or "right"); empty means use the text's own setting.
	Justify geometry.JustifyMethod
	// Overflow overrides the text's overflow ("crop", "fold", "ellipsis" or
	// "ignore"); empty means use the text's own setting.
	Overflow geometry.OverflowMethod
	// TabSize is the number of spaces per tab; zero means 8.
	TabSize int
	// NoWrap overrides the text's no_wrap setting.
	NoWrap *bool
}

// Wrap word wraps the text to the given width (in cells). It mirrors
// Text.wrap.
func (t *Text) Wrap(console Console, width int, options ...WrapOptions) *Lines {
	var opts WrapOptions
	if len(options) > 0 {
		opts = options[0]
	}
	wrapJustify := geometry.JustifyDefault
	if opts.Justify != "" {
		wrapJustify = opts.Justify
	} else if t.justify != nil && *t.justify != "" {
		wrapJustify = *t.justify
	}
	wrapOverflow := geometry.OverflowFold
	if opts.Overflow != "" {
		wrapOverflow = opts.Overflow
	} else if t.overflow != nil && *t.overflow != "" {
		wrapOverflow = *t.overflow
	}
	tabSize := opts.TabSize
	if tabSize == 0 {
		tabSize = 8
	}
	noWrap := textPickBool(opts.NoWrap, t.noWrap) || opts.Overflow == geometry.OverflowIgnore

	lines := NewLines()
	for _, line := range t.SplitLines(SplitOptions{AllowBlank: true}).All() {
		if strings.Contains(line.Plain(), "\t") {
			line.ExpandTabs(tabSize)
		}
		var newLines *Lines
		if noWrap {
			if opts.Overflow == geometry.OverflowIgnore {
				lines.Append(line)
				continue
			}
			newLines = NewLines(line)
		} else {
			offsets := cellspkg.DivideLine(line.Plain(), width, wrapOverflow == geometry.OverflowFold)
			newLines = line.Divide(offsets...)
			for _, wrapped := range newLines.All() {
				wrapped.RStripEnd(width)
			}
		}
		newLines.Justify(console, width, JustifyOptions{Justify: wrapJustify, Overflow: wrapOverflow})
		for _, wrapped := range newLines.All() {
			wrapped.Truncate(width, TruncateOptions{Overflow: wrapOverflow})
		}
		lines.Extend(newLines.All())
	}
	return lines
}

// Fit fits the text into a given width by chopping it into lines (one per
// newline-delimited input line, padded with spaces or cropped). It mirrors
// Text.fit.
func (t *Text) Fit(width int) *Lines {
	lines := NewLines()
	for _, line := range t.SplitLines().All() {
		line.SetLength(width)
		lines.Append(line)
	}
	return lines
}

// DetectIndentation auto-detects the indentation of code: the greatest common
// divisor of the even leading-space counts. It mirrors Text.detect_indentation.
func (t *Text) DetectIndentation() int {
	plain := t.Plain()
	indentations := make(map[int]struct{})
	for _, line := range strings.Split(plain, "\n") {
		count := 0
		for _, character := range line {
			if character != ' ' {
				break
			}
			count++
		}
		indentations[count] = struct{}{}
	}
	result := 0
	found := false
	for indentation := range indentations {
		if indentation%2 != 0 {
			continue
		}
		if !found {
			result = indentation
			found = true
		} else {
			result = textGCD(result, indentation)
		}
	}
	if !found || result == 0 {
		return 1
	}
	return result
}

// IndentGuidesOptions configures [Text.WithIndentGuides]. The zero value uses
// the Python defaults: auto-detected indent size, character "│" and style
// "dim green".
type IndentGuidesOptions struct {
	// IndentSize is the size of indentation, or nil to auto-detect.
	IndentSize *int
	// Character is the character used for indentation (default "│").
	Character string
	// Style is the style of the indent guides (default "dim green").
	Style geometry.StyleType
}

// WithIndentGuides returns a copy of the text with indent guide lines added.
// It mirrors Text.with_indent_guides.
func (t *Text) WithIndentGuides(options ...IndentGuidesOptions) *Text {
	var opts IndentGuidesOptions
	if len(options) > 0 {
		opts = options[0]
	}
	indentSize := t.DetectIndentation()
	if opts.IndentSize != nil {
		indentSize = *opts.IndentSize
	}
	character := opts.Character
	if character == "" {
		character = "│"
	}
	var style geometry.StyleType = "dim green"
	if opts.Style != nil {
		style = opts.Style
	}

	text := t.Copy()
	text.ExpandTabs()
	indentLine := character + TextPyRepeat(" ", indentSize-1)

	newLines := make([]*Text, 0)
	blankLines := 0
	for _, line := range text.SplitLines(SplitOptions{AllowBlank: true}).All() {
		plain := line.Plain()
		indentLen := 0
		for _, r := range plain {
			if r != ' ' {
				break
			}
			indentLen++
		}
		if indentLen >= utf8.RuneCountInString(plain) {
			// `^( *)(.*)$` matched but group 2 is empty: a blank line.
			blankLines++
			continue
		}
		quotient := py.FloorDivInt(indentLen, indentSize)
		remainder := indentLen - quotient*indentSize
		newIndent := TextPyRepeat(indentLine, quotient) + TextPyRepeat(" ", remainder)
		newIndentLen := utf8.RuneCountInString(newIndent)
		runes := []rune(plain)
		tail := ""
		if newIndentLen < len(runes) {
			tail = string(runes[newIndentLen:])
		}
		line.SetPlain(newIndent + tail)
		line.Stylize(style, 0, newIndentLen)
		if blankLines > 0 {
			for index := 0; index < blankLines; index++ {
				newLines = append(newLines, NewText(newIndent, WithTextStyle(style)))
			}
			blankLines = 0
		}
		newLines = append(newLines, line)
	}
	if blankLines > 0 {
		for index := 0; index < blankLines; index++ {
			newLines = append(newLines, NewText("", WithTextStyle(style)))
		}
	}
	return text.BlankCopy("\n").Join(newLines...)
}

// Equal reports whether two texts have the same plain text and spans. As in
// Python, the base style and other attributes are not compared. It mirrors
// Text.__eq__.
func (t *Text) Equal(other *Text) bool {
	if other == nil {
		return false
	}
	if t.Plain() != other.Plain() {
		return false
	}
	if len(t.spans) != len(other.spans) {
		return false
	}
	for index := range t.spans {
		left, right := t.spans[index], other.spans[index]
		if left.Start != right.Start || left.End != right.End || !TextStyleEqual(left.Style, right.Style) {
			return false
		}
	}
	return true
}

// Contains reports whether a string or Text is contained in the plain text. It
// mirrors Text.__contains__: values of other types are never contained.
func (t *Text) Contains(other any) bool {
	switch value := other.(type) {
	case string:
		return strings.Contains(t.Plain(), value)
	case *Text:
		if value == nil {
			return false
		}
		return strings.Contains(t.Plain(), value.Plain())
	case Text:
		return strings.Contains(t.Plain(), value.Plain())
	default:
		return false
	}
}

// Add concatenates this text with another string or Text and returns a new
// Text (leaving this one unchanged). Unsupported operand types return an
// error, mirroring Python's NotImplemented. It mirrors Text.__add__.
func (t *Text) Add(other any) (*Text, error) {
	switch value := other.(type) {
	case string:
		result := t.Copy()
		result.Append(value)
		return result, nil
	case *Text:
		if value == nil {
			return nil, fmt.Errorf("rich: unsupported operand type %T for Text.Add", other)
		}
		result := t.Copy()
		result.Append(value)
		return result, nil
	case Text:
		result := t.Copy()
		result.Append(value)
		return result, nil
	default:
		return nil, fmt.Errorf("rich: unsupported operand type %T for Text.Add", other)
	}
}

// GetItem returns a one-character Text at the given offset, with spans
// adjusted relative to the character. Negative offsets count from the end.
// Out-of-range offsets panic, mirroring IndexError. It mirrors Text.__getitem__
// with an integer index.
func (t *Text) GetItem(index int) *Text {
	plain := t.Plain()
	runes := []rune(plain)
	offset := index
	resolved := index
	if resolved < 0 {
		resolved += len(runes)
	}
	if resolved < 0 || resolved >= len(runes) {
		panic("rich: string index out of range")
	}
	character := string(runes[resolved])
	spans := make([]Span, 0)
	for _, span := range t.spans {
		if span.End > offset && offset >= span.Start {
			spans = append(spans, Span{Start: 0, End: 1, Style: span.Style})
		}
	}
	result := NewText(character, WithTextSpans(spans...))
	result.SetEnd("")
	return result
}

// Index returns the one-character Text at the given offset. It is an alias for
// [Text.GetItem].
func (t *Text) Index(index int) *Text {
	return t.GetItem(index)
}

// GetItemSlice returns the Text between start and stop using Python slice
// semantics (negative indexes are supported). It mirrors Text.__getitem__ with
// a step-1 slice.
func (t *Text) GetItemSlice(start, stop int) *Text {
	length := utf8.RuneCountInString(t.Plain())
	resolvedStart, resolvedStop := textSliceIndices(length, start, stop)
	lines := t.Divide(resolvedStart, resolvedStop)
	return lines.GetItem(1)
}

// GetItemStep mirrors Text.__getitem__ with a slice that has an explicit step.
// As in Python, only step 1 is supported; any other step returns an error
// ("slices with step!=1 are not supported").
func (t *Text) GetItemStep(start, stop, step int) (*Text, error) {
	if step != 1 {
		return nil, fmt.Errorf("slices with step!=1 are not supported")
	}
	return t.GetItemSlice(start, stop), nil
}

// Slice returns the Text between start and stop (equivalent to
// [Text.GetItemSlice]).
func (t *Text) Slice(start, stop int) *Text {
	return t.GetItemSlice(start, stop)
}

// textNormalizeStyle maps nil to the empty style definition used by Python.
func textNormalizeStyle(style geometry.StyleType) geometry.StyleType {
	if style == nil {
		return ""
	}
	return style
}

// textStyleTruthy reports whether a style value would be truthy in Python: the
// empty string, nil and a null Style are false.
func TextStyleTruthy(style geometry.StyleType) bool {
	switch value := style.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case stylepkg.Style:
		return !value.IsNull()
	case *stylepkg.Style:
		return value != nil && !value.IsNull()
	default:
		return true
	}
}

// textStyleEqual compares two style values. Style values are compared with
// Style.Equal; other values with reflect.DeepEqual.
func TextStyleEqual(left, right geometry.StyleType) bool {
	switch lhs := left.(type) {
	case nil:
		return right == nil
	case string:
		rhs, ok := right.(string)
		return ok && lhs == rhs
	case stylepkg.Style:
		switch rhs := right.(type) {
		case stylepkg.Style:
			return lhs.Equal(rhs)
		case *stylepkg.Style:
			return rhs != nil && lhs.Equal(*rhs)
		}
	case *stylepkg.Style:
		switch rhs := right.(type) {
		case stylepkg.Style:
			return lhs != nil && lhs.Equal(rhs)
		case *stylepkg.Style:
			if lhs == nil || rhs == nil {
				return lhs == nil && rhs == nil
			}
			return lhs.Equal(*rhs)
		}
	default:
		return reflect.DeepEqual(left, right)
	}
	return false
}

// textStyleString returns Python's str(style) for a style value.
func TextStyleString(style geometry.StyleType) string {
	switch value := style.(type) {
	case string:
		return value
	case stylepkg.Style:
		return value.String()
	case *stylepkg.Style:
		if value == nil {
			return pyNone
		}
		return value.String()
	default:
		return fmt.Sprint(style)
	}
}

// textStyleRepr returns Python's repr(style) for a style value.
func TextStyleRepr(style geometry.StyleType) string {
	switch value := style.(type) {
	case nil:
		return pyNone
	case string:
		return color.ColorPyRepr(value)
	case stylepkg.Style:
		return value.Repr()
	case *stylepkg.Style:
		if value == nil {
			return pyNone
		}
		return value.Repr()
	default:
		return fmt.Sprint(style)
	}
}

// textPickBool returns the first non-nil boolean, or false if all are nil. It
// mirrors rich._pick.pick_bool.
func textPickBool(values ...*bool) bool {
	for _, value := range values {
		if value != nil {
			return *value
		}
	}
	return false
}

// textPyRepeat mirrors Python's `text * count`, returning "" for count <= 0.
func TextPyRepeat(text string, count int) string {
	if count <= 0 || text == "" {
		return ""
	}
	return strings.Repeat(text, count)
}

// textPadCharacter validates the optional pad character argument.
func textPadCharacter(character []string) string {
	value := " "
	if len(character) > 0 {
		value = character[0]
	}
	if utf8.RuneCountInString(value) != 1 {
		panic("rich: Character must be a string of length 1")
	}
	return value
}

// textSliceIndices resolves Python's slice(start, stop, 1).indices(length).
func textSliceIndices(length, start, stop int) (int, int) {
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	} else if start > length {
		start = length
	}
	if stop < 0 {
		stop += length
		if stop < 0 {
			stop = 0
		}
	} else if stop > length {
		stop = length
	}
	return start, stop
}

// textSliceRunes mirrors Python's text[start:stop] for explicit integer bounds.
func textSliceRunes(text string, start, stop int) string {
	runes := []rune(text)
	from, to := textSliceIndices(len(runes), start, stop)
	if to <= from {
		return ""
	}
	return string(runes[from:to])
}

// textByteRuneOffsets maps every byte offset of s to its character offset. It
// is used to convert regexp match offsets (bytes) to span offsets (runes).
func textByteRuneOffsets(s string) []int {
	offsets := make([]int, len(s)+1)
	runeIndex := 0
	for index := 0; index < len(s); {
		offsets[index] = runeIndex
		_, size := utf8.DecodeRuneInString(s[index:])
		for inner := 1; inner < size; inner++ {
			offsets[index+inner] = runeIndex
		}
		index += size
		runeIndex++
	}
	offsets[len(s)] = runeIndex
	return offsets
}

// textFindAllRunes finds all non-overlapping occurrences of separator in text
// and returns their character offsets as {start, end} pairs. It mirrors
// Python's re.finditer(re.escape(separator), text).
func textFindAllRunes(text, separator string) [][2]int {
	if separator == "" {
		return nil
	}
	byteToRune := textByteRuneOffsets(text)
	matches := make([][2]int, 0)
	position := 0
	for position <= len(text) {
		found := strings.Index(text[position:], separator)
		if found < 0 {
			break
		}
		byteStart := position + found
		byteEnd := byteStart + len(separator)
		matches = append(matches, [2]int{byteToRune[byteStart], byteToRune[byteEnd]})
		position = byteEnd
	}
	return matches
}

// textGCD returns the greatest common divisor of two non-negative integers
// (math.gcd semantics).
func textGCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// textConsoleGetStyle resolves a style using the console when available,
// falling back to the default theme/styles when console is nil. It mirrors
// Console.get_style(name, default=...).
func textConsoleGetStyle(console Console, style geometry.StyleType, defaults ...stylepkg.Style) stylepkg.Style {
	if console != nil {
		return console.GetStyle(style, defaults...)
	}
	return textFallbackGetStyle(style, defaults...)
}

// textFallbackGetStyle resolves a style without a console. It mirrors the
// default console's get_style: a Style is returned as-is, a theme name is
// looked up in [DefaultStyles], otherwise the definition is parsed. Invalid
// definitions return the first default style (or panic when there is none).
func textFallbackGetStyle(style geometry.StyleType, defaults ...stylepkg.Style) stylepkg.Style {
	var defaultStyle *stylepkg.Style
	if len(defaults) > 0 {
		value := defaults[0]
		defaultStyle = &value
	}
	withDefault := func() stylepkg.Style {
		if defaultStyle != nil {
			return *defaultStyle
		}
		return stylepkg.NullStyle()
	}
	switch value := style.(type) {
	case nil:
		return withDefault()
	case stylepkg.Style:
		return value
	case *stylepkg.Style:
		if value == nil {
			return withDefault()
		}
		return *value
	case string:
		if stored, ok := stylepkg.DefaultStyles[value]; ok {
			if stored.Link != nil && *stored.Link != "" {
				return stored.Copy()
			}
			return stored
		}
		parsed, err := stylepkg.ParseStyle(value)
		if err != nil {
			if defaultStyle != nil {
				return *defaultStyle
			}
			panic(err)
		}
		if parsed.Link != nil && *parsed.Link != "" {
			return parsed.Copy()
		}
		return parsed
	default:
		return withDefault()
	}
}

// textEscapeMarkupRegex is the pattern used by rich.markup.escape.
var textEscapeMarkupRegex = regexp.MustCompile(`(\\*)(\[[a-z#/@][^[]*?)`)

// textEscapeMarkup escapes text so that it won't be interpreted as console
// markup. It mirrors rich.markup.escape.
func textEscapeMarkup(markup string) string {
	matches := textEscapeMarkupRegex.FindAllStringSubmatchIndex(markup, -1)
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

var (
	_ Renderable = (*Text)(nil)
	_ Measurable = (*Text)(nil)
)
