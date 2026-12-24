package style

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"

	colorpkg "github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/geometry"
)

// StyleSyntaxError is returned by [ParseStyle] when a style definition is
// malformed.
//
// It is the Go equivalent of rich.errors.StyleSyntaxError. Error messages
// mirror the Python ones, for example:
//
//	unable to parse 'nothing' as background color; 'nothing' is not a valid color
type StyleSyntaxError struct { //nolint:revive // exported name is part of the established public API
	Message string
}

// Error implements the error interface.
func (e *StyleSyntaxError) Error() string {
	return e.Message
}

func newStyleSyntaxError(message string) error {
	return &StyleSyntaxError{Message: message}
}

// StyleStackError is returned by [StyleStack.Pop] when the stack would become
// empty.
//
// In Python this situation surfaces as an IndexError from the underlying list.
type StyleStackError struct { //nolint:revive // exported name is part of the established public API
	Message string
}

// Error implements the error interface.
func (e *StyleStackError) Error() string {
	return e.Message
}

// Canonical style attribute names, shared by [StyleAttributes],
// [StyleAttributeNames] and [DefaultStyles].
const (
	styleAttrBold      = "bold"
	styleAttrItalic    = "italic"
	styleAttrUnderline = "underline"
	styleAttrReverse   = "reverse"
	styleAttrStrike    = "strike"
)

// StyleAttributes maps style attribute names and their short aliases on to the
// canonical attribute name. It mirrors Style.STYLE_ATTRIBUTES in rich.style.
var StyleAttributes = map[string]string{
	"dim":              "dim",
	"d":                "dim",
	styleAttrBold:      styleAttrBold,
	"b":                styleAttrBold,
	styleAttrItalic:    styleAttrItalic,
	"i":                styleAttrItalic,
	styleAttrUnderline: styleAttrUnderline,
	"u":                styleAttrUnderline,
	"blink":            "blink",
	"blink2":           "blink2",
	styleAttrReverse:   styleAttrReverse,
	"r":                styleAttrReverse,
	"conceal":          "conceal",
	"c":                "conceal",
	styleAttrStrike:    styleAttrStrike,
	"s":                styleAttrStrike,
	"underline2":       "underline2",
	"uu":               "underline2",
	"frame":            "frame",
	"encircle":         "encircle",
	"overline":         "overline",
	"o":                "overline",
}

// styleAttributeNames lists style attributes in bit order (bold is bit 0,
// overline is bit 12).
var StyleAttributeNames = [13]string{
	styleAttrBold,
	"dim",
	styleAttrItalic,
	styleAttrUnderline,
	"blink",
	"blink2",
	styleAttrReverse,
	"conceal",
	styleAttrStrike,
	"underline2",
	"frame",
	"encircle",
	"overline",
}

// styleSGR maps each style attribute bit on to its ANSI SGR parameter, the Go
// equivalent of Style._style_map.
var styleSGR = [13]string{
	"1",  // bold
	"2",  // dim
	"3",  // italic
	"4",  // underline
	"5",  // blink
	"6",  // blink2
	"7",  // reverse
	"8",  // conceal
	"9",  // strike
	"21", // underline2
	"51", // frame
	"52", // encircle
	"53", // overline
}

// Style is a terminal style.
//
// A terminal style consists of a color (Color), a background color (Bgcolor),
// and a number of attributes, such as bold or italic. Attributes have three
// states: they can either be on (*bool pointing to true), off (*bool pointing
// to false), or not set (nil, meaning inherit).
//
// The zero value of Style is the null style (see [NullStyle]), which has no
// effect. Build styles with [NewStyle] and options, [ParseStyle], or one of
// the constructors such as [StyleFromColor] and [StyleFromMeta].
//
// Because Meta is a map, Style values cannot be compared with ==. Use [Style.Equal]
// (or reflect.DeepEqual) to test equality; [Style.String] returns the style
// definition and [Style.Repr] returns the Python repr form.
type Style struct {
	// Color is the foreground color, or nil if it is not set.
	Color *colorpkg.Color
	// Bgcolor is the background color, or nil if it is not set.
	Bgcolor *colorpkg.Color

	// Bold enables bold text.
	Bold *bool
	// Dim enables dim text.
	Dim *bool
	// Italic enables italic text.
	Italic *bool
	// Underline enables underlined text.
	Underline *bool
	// Blink enables blinking text.
	Blink *bool
	// Blink2 enables fast blinking text.
	Blink2 *bool
	// Reverse enables reverse text.
	Reverse *bool
	// Conceal enables concealed text.
	Conceal *bool
	// Strike enables strikethrough text.
	Strike *bool
	// Underline2 enables doubly underlined text.
	Underline2 *bool
	// Frame enables framed text.
	Frame *bool
	// Encircle enables encircled text.
	Encircle *bool
	// Overline enables overlined text.
	Overline *bool

	// Link is the link URL, or nil if it is not set.
	Link *string
	// Meta is a mapping of meta data (for example {"@click": handler}).
	// It is nil when no meta data was supplied.
	Meta map[string]any
}

// StyleOption configures a [Style] constructed with [NewStyle].
type StyleOption func(*Style) //nolint:revive // exported name is part of the established public API

// styleCoerceOptionalColor converts a Go-side color value (nil, Color, *Color
// or a color definition string) into an optional *Color. Invalid strings panic
// with a *ColorParseError, mirroring the exception raised by rich.style.Style.
func StyleCoerceOptionalColor(value any) *colorpkg.Color { //nolint:revive // exported name is part of the established public API
	switch v := value.(type) {
	case nil:
		return nil
	case colorpkg.Color:
		c := v
		return &c
	case *colorpkg.Color:
		if v == nil {
			return nil
		}
		c := *v
		return &c
	case string:
		c, err := colorpkg.ParseColor(v)
		if err != nil {
			panic(err)
		}
		return &c
	default:
		panic(fmt.Sprintf("rich: unsupported color type %T", value))
	}
}

// WithColor sets the foreground color of a style. It accepts nil, a [Color], a
// *Color, or a color definition string (as accepted by [ParseColor]). An
// invalid string panics with a *ColorParseError.
func WithColor(color any) StyleOption {
	return func(style *Style) {
		style.Color = StyleCoerceOptionalColor(color)
	}
}

// WithBgcolor sets the background color of a style. It accepts the same
// values as [WithColor].
func WithBgcolor(bgcolor any) StyleOption {
	return func(style *Style) {
		style.Bgcolor = StyleCoerceOptionalColor(bgcolor)
	}
}

// WithBold sets the bold attribute (true is bold, false is "not bold").
func WithBold(bold bool) StyleOption {
	return func(style *Style) { style.Bold = &bold }
}

// WithDim sets the dim attribute.
func WithDim(dim bool) StyleOption {
	return func(style *Style) { style.Dim = &dim }
}

// WithItalic sets the italic attribute.
func WithItalic(italic bool) StyleOption {
	return func(style *Style) { style.Italic = &italic }
}

// WithUnderline sets the underline attribute.
func WithUnderline(underline bool) StyleOption {
	return func(style *Style) { style.Underline = &underline }
}

// WithBlink sets the blink attribute.
func WithBlink(blink bool) StyleOption {
	return func(style *Style) { style.Blink = &blink }
}

// WithBlink2 sets the blink2 (fast blink) attribute.
func WithBlink2(blink2 bool) StyleOption {
	return func(style *Style) { style.Blink2 = &blink2 }
}

// WithReverse sets the reverse attribute.
func WithReverse(reverse bool) StyleOption {
	return func(style *Style) { style.Reverse = &reverse }
}

// WithConceal sets the conceal attribute.
func WithConceal(conceal bool) StyleOption {
	return func(style *Style) { style.Conceal = &conceal }
}

// WithStrike sets the strike (strikethrough) attribute.
func WithStrike(strike bool) StyleOption {
	return func(style *Style) { style.Strike = &strike }
}

// WithUnderline2 sets the underline2 (double underline) attribute.
func WithUnderline2(underline2 bool) StyleOption {
	return func(style *Style) { style.Underline2 = &underline2 }
}

// WithFrame sets the frame attribute.
func WithFrame(frame bool) StyleOption {
	return func(style *Style) { style.Frame = &frame }
}

// WithEncircle sets the encircle attribute.
func WithEncircle(encircle bool) StyleOption {
	return func(style *Style) { style.Encircle = &encircle }
}

// WithOverline sets the overline attribute.
func WithOverline(overline bool) StyleOption {
	return func(style *Style) { style.Overline = &overline }
}

// WithLink sets the link URL of a style.
func WithLink(link string) StyleOption {
	return func(style *Style) { style.Link = &link }
}

// WithMeta sets the meta data of a style. The map is copied so later changes
// to the caller's map do not affect the style.
func WithMeta(meta map[string]any) StyleOption {
	return func(style *Style) { style.Meta = styleCloneMeta(meta) }
}

// NewStyle creates a Style from options.
//
// With no options the result is the null style, equivalent to Python's
// Style(). Unset attributes remain nil (inherit).
func NewStyle(opts ...StyleOption) Style {
	var style Style
	for _, opt := range opts {
		if opt != nil {
			opt(&style)
		}
	}
	return style
}

// NullStyle returns the null style: a style with no colors, attributes, links
// or meta data. It is equivalent to Python's Style.null() / NULL_STYLE.
func NullStyle() Style {
	return Style{}
}

// StyleFromColor creates a new style with colors and no attributes.
//
// color and the optional bgcolor accept the same values as [WithColor] (nil,
// Color, *Color or a color definition string). It mirrors Python's
// Style.from_color(color=None, bgcolor=None).
func StyleFromColor(color any, bgcolor ...any) Style { //nolint:revive // exported name is part of the established public API
	var background any
	if len(bgcolor) > 0 {
		background = bgcolor[0]
	}
	return Style{
		Color:   StyleCoerceOptionalColor(color),
		Bgcolor: StyleCoerceOptionalColor(background),
	}
}

// StyleFromMeta creates a new style with meta data and nothing else.
//
// It mirrors Python's Style.from_meta(meta). Like Python, the result carries a
// link id even though it has no link, as long as meta data is present.
func StyleFromMeta(meta map[string]any) Style { //nolint:revive // exported name is part of the established public API
	return Style{Meta: styleCloneMeta(meta)}
}

// StyleOn creates a blank style with meta information, where each handler key
// is stored under an "@"-prefixed name. It mirrors Python's
// Style.on(meta=None, **handlers):
//
//	StyleOn(nil, map[string]any{"click": handler}) // Meta: {"@click": handler}
//
// Unlike Python, the caller's meta map is not modified; a new map is built.
func StyleOn(meta map[string]any, handlers map[string]any) Style { //nolint:revive // exported name is part of the established public API
	merged := make(map[string]any, len(meta)+len(handlers))
	for key, value := range meta {
		merged[key] = value
	}
	for key, value := range handlers {
		merged["@"+key] = value
	}
	return StyleFromMeta(merged)
}

// MustParseStyle is like [ParseStyle] but panics with a *StyleSyntaxError if
// the style definition is invalid. It is convenient for package level
// definitions and tests.
func MustParseStyle(styleDefinition string) Style {
	style, err := ParseStyle(styleDefinition)
	if err != nil {
		panic(err)
	}
	return style
}

// styleCloneMeta returns a shallow copy of meta, preserving the distinction
// between a nil map and an empty map.
func styleCloneMeta(meta map[string]any) map[string]any {
	if meta == nil {
		return nil
	}
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}

func StyleBoolTrue(value *bool) bool { //nolint:revive // exported name is part of the established public API
	return value != nil && *value
}

func StyleLinkTruthy(link *string) bool { //nolint:revive // exported name is part of the established public API
	return link != nil && *link != ""
}

func styleCloneBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func styleCloneString(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func styleCloneColor(value *colorpkg.Color) *colorpkg.Color {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

// styleAttributePointers returns pointers to the 13 tri-state attributes in bit
// order (bold first, overline last).
func (s Style) styleAttributePointers() [13]*bool {
	return [13]*bool{
		s.Bold, s.Dim, s.Italic, s.Underline, s.Blink, s.Blink2, s.Reverse,
		s.Conceal, s.Strike, s.Underline2, s.Frame, s.Encircle, s.Overline,
	}
}

func (s *Style) styleSetAttributePointers(pointers *[13]*bool) {
	s.Bold = pointers[0]
	s.Dim = pointers[1]
	s.Italic = pointers[2]
	s.Underline = pointers[3]
	s.Blink = pointers[4]
	s.Blink2 = pointers[5]
	s.Reverse = pointers[6]
	s.Conceal = pointers[7]
	s.Strike = pointers[8]
	s.Underline2 = pointers[9]
	s.Frame = pointers[10]
	s.Encircle = pointers[11]
	s.Overline = pointers[12]
}

// styleAttributes returns the bit mask of attributes that are on.
func (s Style) styleAttributes() uint16 {
	var mask uint16
	pointers := s.styleAttributePointers()
	for index, pointer := range pointers {
		if StyleBoolTrue(pointer) {
			mask |= 1 << uint(index)
		}
	}
	return mask
}

// styleSetAttributes returns the bit mask of attributes that have been set
// (either on or off).
func (s Style) styleSetAttributes() uint16 {
	var mask uint16
	pointers := s.styleAttributePointers()
	for index, pointer := range pointers {
		if pointer != nil {
			mask |= 1 << uint(index)
		}
	}
	return mask
}

// styleClone returns a copy of the style whose pointer fields and meta map are
// independent from the original.
func (s Style) styleClone() Style {
	return Style{
		Color:      styleCloneColor(s.Color),
		Bgcolor:    styleCloneColor(s.Bgcolor),
		Bold:       styleCloneBool(s.Bold),
		Dim:        styleCloneBool(s.Dim),
		Italic:     styleCloneBool(s.Italic),
		Underline:  styleCloneBool(s.Underline),
		Blink:      styleCloneBool(s.Blink),
		Blink2:     styleCloneBool(s.Blink2),
		Reverse:    styleCloneBool(s.Reverse),
		Conceal:    styleCloneBool(s.Conceal),
		Strike:     styleCloneBool(s.Strike),
		Underline2: styleCloneBool(s.Underline2),
		Frame:      styleCloneBool(s.Frame),
		Encircle:   styleCloneBool(s.Encircle),
		Overline:   styleCloneBool(s.Overline),
		Link:       styleCloneString(s.Link),
		Meta:       styleCloneMeta(s.Meta),
	}
}

// IsNull reports whether the style has no attributes, colors, links or meta
// data. It mirrors Python's bool(style) == False (the internal _null flag).
func (s Style) IsNull() bool {
	if s.styleSetAttributes() != 0 || s.Color != nil || s.Bgcolor != nil {
		return false
	}
	if StyleLinkTruthy(s.Link) || len(s.Meta) > 0 {
		return false
	}
	return true
}

// String returns the style definition: the Python __str__ of Style.
//
// Attributes are emitted in bit order, with "not " prefixed to attributes that
// are explicitly off, followed by the color name, "on <bgcolor>", and
// "link <url>". The null style renders as "none".
func (s Style) String() string {
	set := s.styleSetAttributes()
	attributes := s.styleAttributes()
	parts := make([]string, 0, 6)
	for index, name := range StyleAttributeNames {
		bit := uint16(1) << uint(index)
		if set&bit == 0 {
			continue
		}
		if attributes&bit != 0 {
			parts = append(parts, name)
		} else {
			parts = append(parts, "not "+name)
		}
	}
	if s.Color != nil {
		parts = append(parts, s.Color.Name)
	}
	if s.Bgcolor != nil {
		parts = append(parts, "on", s.Bgcolor.Name)
	}
	if StyleLinkTruthy(s.Link) {
		parts = append(parts, "link", *s.Link)
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, " ")
}

// Repr returns the Python repr form of the style, for example:
//
//	Style(color=Color('red', ColorType.STANDARD, number=1), bold=True)
//
// Like Python's __rich_repr__, only fields that differ from their None default
// are shown. Note that upstream Python omits overline from the repr; that
// behavior is replicated here for byte-for-byte compatibility. Meta maps are
// rendered with sorted keys because Go maps are unordered.
func (s Style) Repr() string {
	parts := make([]string, 0, 5)
	if s.Color != nil {
		parts = append(parts, "color="+s.Color.String())
	}
	if s.Bgcolor != nil {
		parts = append(parts, "bgcolor="+s.Bgcolor.String())
	}
	// Upstream __rich_repr__ yields bold..encircle, then link and meta. It
	// does not yield overline.
	displayed := [12]*bool{
		s.Bold, s.Dim, s.Italic, s.Underline, s.Blink, s.Blink2,
		s.Reverse, s.Conceal, s.Strike, s.Underline2, s.Frame, s.Encircle,
	}
	for index, pointer := range displayed {
		if pointer == nil {
			continue
		}
		value := "False"
		if *pointer {
			value = "True"
		}
		parts = append(parts, StyleAttributeNames[index]+"="+value)
	}
	if s.Link != nil {
		parts = append(parts, "link="+colorpkg.ColorPyRepr(*s.Link))
	}
	if s.Meta != nil {
		parts = append(parts, "meta="+StylePyValueRepr(s.Meta))
	}
	return "Style(" + strings.Join(parts, ", ") + ")"
}

// GoString returns the Python repr form of the style (see [Style.Repr]).
func (s Style) GoString() string {
	return s.Repr()
}

// LinkID returns the identifier used in OSC 8 hyperlink escape sequences.
//
// Python derives the id from a process-wide counter and the hash of the pickled
// meta data. Go has no reliable hash of arbitrary values, so this port uses a
// deterministic FNV-1a hash of the link URL and a canonical encoding of the
// meta data. The result is a non-empty decimal string whenever the style has a
// link or meta data, and "" otherwise, like Python's Style.link_id.
func (s Style) LinkID() string {
	hasLink := StyleLinkTruthy(s.Link)
	if !hasLink && len(s.Meta) == 0 {
		return ""
	}
	h := fnv.New64a()
	if hasLink {
		_, _ = h.Write([]byte(*s.Link))
	} else {
		_, _ = h.Write([]byte("<none>"))
	}
	_, _ = h.Write([]byte{0})
	var canonical strings.Builder
	styleWriteMetaCanonical(&canonical, s.Meta)
	_, _ = h.Write([]byte(canonical.String()))
	return strconv.FormatUint(h.Sum64(), 10)
}

// Hash returns a hash value for the style that is consistent with [Style.Equal]:
// two equal styles always produce the same hash. It is the Go equivalent of
// Python's hash(style).
func (s Style) Hash() uint64 {
	h := fnv.New64a()
	var buffer strings.Builder

	if s.Color == nil {
		buffer.WriteString("c:nil;")
	} else {
		buffer.WriteString("c:")
		buffer.WriteString(styleColorKey(*s.Color))
	}
	if s.Bgcolor == nil {
		buffer.WriteString("bg:nil;")
	} else {
		buffer.WriteString("bg:")
		buffer.WriteString(styleColorKey(*s.Bgcolor))
	}
	fmt.Fprintf(&buffer, "a:%x;sa:%x;", s.styleAttributes(), s.styleSetAttributes())
	if s.Link == nil {
		buffer.WriteString("l:nil;")
	} else {
		buffer.WriteString("l:")
		buffer.WriteString(strconv.Quote(*s.Link))
		buffer.WriteByte(';')
	}
	if s.Meta == nil {
		buffer.WriteString("m:nil;")
	} else {
		buffer.WriteString("m:")
		styleWriteMetaCanonical(&buffer, s.Meta)
		buffer.WriteByte(';')
	}
	_, _ = h.Write([]byte(buffer.String()))
	return h.Sum64()
}

func styleColorKey(c colorpkg.Color) string {
	return strconv.Quote(c.Name) + "," + strconv.Itoa(int(c.Type)) + "," +
		strconv.Itoa(c.Number) + "," + strconv.FormatBool(c.HasTriplet) + "," +
		strconv.Itoa(int(c.Triplet.Red)) + "," +
		strconv.Itoa(int(c.Triplet.Green)) + "," +
		strconv.Itoa(int(c.Triplet.Blue))
}

// Equal reports whether two styles are equal, mirroring Python's Style.__eq__.
//
// Colors, attributes (including whether each attribute was explicitly set),
// link and meta data are all compared. Map key order is ignored.
func (s Style) Equal(other Style) bool {
	if !styleColorPtrEqual(s.Color, other.Color) || !styleColorPtrEqual(s.Bgcolor, other.Bgcolor) {
		return false
	}
	if s.styleAttributes() != other.styleAttributes() || s.styleSetAttributes() != other.styleSetAttributes() {
		return false
	}
	if !styleStringPtrEqual(s.Link, other.Link) {
		return false
	}
	return styleMetaEqual(s.Meta, other.Meta)
}

func styleColorPtrEqual(a, b *colorpkg.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	// Compare the public fields the way Python's Color NamedTuple equality
	// does: name, type, number and triplet.
	if a.Name != b.Name || a.Type != b.Type || a.Number != b.Number {
		return false
	}
	if a.HasTriplet != b.HasTriplet {
		return false
	}
	return a.Triplet == b.Triplet
}

func styleStringPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func styleMetaEqual(a, b map[string]any) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	if len(a) != len(b) {
		return false
	}
	for key, aValue := range a {
		bValue, ok := b[key]
		if !ok || !styleMetaValueEqual(aValue, bValue) {
			return false
		}
	}
	return true
}

func styleMetaValueEqual(a, b any) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	// reflect.DeepEqual considers two non-nil functions unequal; compare
	// function pointers instead, which is what Python's handler meta expects.
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	if va.IsValid() && vb.IsValid() && va.Kind() == reflect.Func && vb.Kind() == reflect.Func && va.Type() == vb.Type() {
		return va.Pointer() == vb.Pointer()
	}
	return false
}

// styleWriteMetaCanonical writes a deterministic representation of meta to b.
func styleWriteMetaCanonical(b *strings.Builder, meta map[string]any) {
	if meta == nil {
		b.WriteString("None")
		return
	}
	keys := make([]string, 0, len(meta))
	for key := range meta {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	b.WriteByte('{')
	for _, key := range keys {
		b.WriteString(strconv.Quote(key))
		b.WriteByte(':')
		styleWriteMetaValue(b, meta[key])
		b.WriteByte(',')
	}
	b.WriteByte('}')
}

func styleWriteMetaValue(b *strings.Builder, value any) {
	if value == nil {
		b.WriteString("null")
		return
	}
	// encoding/json sorts map keys and produces deterministic output for all
	// JSON-compatible values.
	if data, err := json.Marshal(value); err == nil {
		b.Write(data)
		return
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Func:
		fmt.Fprintf(b, "func:%x", rv.Pointer())
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			b.WriteString("null")
			return
		}
		styleWriteMetaValue(b, rv.Elem().Interface())
	case reflect.Slice, reflect.Array:
		b.WriteByte('[')
		for index := 0; index < rv.Len(); index++ {
			if index > 0 {
				b.WriteByte(',')
			}
			styleWriteMetaValue(b, rv.Index(index).Interface())
		}
		b.WriteByte(']')
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			keys := rv.MapKeys()
			names := make([]string, len(keys))
			for index, key := range keys {
				names[index] = key.String()
			}
			sort.Strings(names)
			b.WriteByte('{')
			for index, name := range names {
				if index > 0 {
					b.WriteByte(',')
				}
				b.WriteString(strconv.Quote(name))
				b.WriteByte(':')
				styleWriteMetaValue(b, rv.MapIndex(reflect.ValueOf(name).Convert(rv.Type().Key())).Interface())
			}
			b.WriteByte('}')
		} else {
			fmt.Fprintf(b, "%T:%v", value, value)
		}
	default:
		fmt.Fprintf(b, "%T:%v", value, value)
	}
}

// stylePyValueRepr produces a Python-like repr for common meta data values.
func StylePyValueRepr(value any) string { //nolint:revive // exported name is part of the established public API
	if value == nil {
		return "None"
	}
	switch v := value.(type) {
	case string:
		return colorpkg.ColorPyRepr(v)
	case bool:
		if v {
			return "True"
		}
		return "False"
	case float64:
		return StylePyFloatRepr(v)
	case float32:
		return StylePyFloatRepr(float64(v))
	case map[string]any:
		return stylePyMapRepr(v)
	case []any:
		parts := make([]string, len(v))
		for index, item := range v {
			parts[index] = StylePyValueRepr(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return StylePyFloatRepr(rv.Float())
	case reflect.Slice, reflect.Array:
		parts := make([]string, rv.Len())
		for index := 0; index < rv.Len(); index++ {
			parts[index] = StylePyValueRepr(rv.Index(index).Interface())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			names := make([]string, 0, rv.Len())
			for _, key := range rv.MapKeys() {
				names = append(names, key.String())
			}
			sort.Strings(names)
			parts := make([]string, len(names))
			for index, name := range names {
				keyValue := reflect.ValueOf(name).Convert(rv.Type().Key())
				parts[index] = colorpkg.ColorPyRepr(name) + ": " + StylePyValueRepr(rv.MapIndex(keyValue).Interface())
			}
			return "{" + strings.Join(parts, ", ") + "}"
		}
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return "None"
		}
		return StylePyValueRepr(rv.Elem().Interface())
	case reflect.Func:
		return fmt.Sprintf("<function %x>", rv.Pointer())
	}
	return fmt.Sprint(value)
}

func stylePyMapRepr(meta map[string]any) string {
	keys := make([]string, 0, len(meta))
	for key := range meta {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for index, key := range keys {
		parts[index] = colorpkg.ColorPyRepr(key) + ": " + StylePyValueRepr(meta[key])
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func StylePyFloatRepr(value float64) string { //nolint:revive // exported name is part of the established public API
	switch {
	case math.IsNaN(value):
		return "nan"
	case math.IsInf(value, 1):
		return "inf"
	case math.IsInf(value, -1):
		return "-inf"
	}
	formatted := strconv.FormatFloat(value, 'g', -1, 64)
	if !strings.ContainsAny(formatted, ".eEnN") {
		formatted += ".0"
	}
	return formatted
}

// NormalizeStyle normalizes a style definition so that styles with the same
// effect have the same string representation. If the definition cannot be
// parsed, the stripped, lower-cased input is returned, like Python's
// Style.normalize.
func NormalizeStyle(style string) string {
	parsed, err := ParseStyle(style)
	if err == nil {
		return parsed.String()
	}
	return strings.ToLower(strings.TrimSpace(style))
}

// PickFirst returns the first non-nil style value.
//
// It mirrors Python's Style.pick_first(*values) and returns an error when no
// value is supplied, matching the ValueError raised by Python in that case.
func PickFirst(values ...geometry.StyleType) (geometry.StyleType, error) {
	for _, value := range values {
		if !styleValueIsNone(value) {
			return value, nil
		}
	}
	return nil, errors.New("expected at least one non-None style")
}

func styleValueIsNone(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

// ParseStyle parses a style definition such as "bold red on black" or
// "not italic link https://example.org".
//
// It mirrors Python's Style.parse. Invalid definitions return a
// *StyleSyntaxError. Note that, as in Python, the special definition "none" is
// lower-case only (although other style words are matched case-insensitively),
// and an empty or whitespace-only definition yields the null style.
func ParseStyle(styleDefinition string) (Style, error) {
	if strings.TrimSpace(styleDefinition) == "none" || styleDefinition == "" {
		return NullStyle(), nil
	}

	var color *colorpkg.Color
	var bgcolor *colorpkg.Color
	var link *string
	attributes := make(map[string]bool)

	tokens := strings.Fields(styleDefinition)
	for index := 0; index < len(tokens); index++ {
		word := strings.ToLower(tokens[index])
		switch word {
		case "on":
			index++
			if index >= len(tokens) {
				return Style{}, newStyleSyntaxError("color expected after 'on'")
			}
			raw := tokens[index]
			parsed, err := colorpkg.ParseColor(raw)
			if err != nil {
				return Style{}, newStyleSyntaxError(fmt.Sprintf(
					"unable to parse %s as background color; %s", colorpkg.ColorPyRepr(raw), err.Error()))
			}
			bgcolor = &parsed

		case "not":
			index++
			if index >= len(tokens) {
				return Style{}, newStyleSyntaxError("expected style attribute after 'not', found ''")
			}
			// As in Python, the attribute word after "not" is not lower-cased.
			raw := tokens[index]
			attribute, ok := StyleAttributes[raw]
			if !ok {
				return Style{}, newStyleSyntaxError(fmt.Sprintf(
					"expected style attribute after 'not', found %s", colorpkg.ColorPyRepr(raw)))
			}
			attributes[attribute] = false

		case "link":
			index++
			if index >= len(tokens) {
				return Style{}, newStyleSyntaxError("URL expected after 'link'")
			}
			// The URL keeps its original case.
			raw := tokens[index]
			link = &raw

		default:
			if attribute, ok := StyleAttributes[word]; ok {
				attributes[attribute] = true
				continue
			}
			parsed, err := colorpkg.ParseColor(word)
			if err != nil {
				return Style{}, newStyleSyntaxError(fmt.Sprintf(
					"unable to parse %s as color; %s", colorpkg.ColorPyRepr(word), err.Error()))
			}
			color = &parsed
		}
	}

	style := Style{Color: color, Bgcolor: bgcolor, Link: link}
	if len(attributes) > 0 {
		pointers := [13]*bool{}
		for index, name := range StyleAttributeNames {
			if value, ok := attributes[name]; ok {
				v := value
				pointers[index] = &v
			}
		}
		style.styleSetAttributePointers(&pointers)
	}
	return style, nil
}

// GetAnsiCodes returns the ANSI SGR parameter string for this style rendered
// with the given color system, without the escape sequence wrapper.
//
// Python's Style caches the first result regardless of color system; this port
// computes the correct codes for the requested color system every time.
func (s Style) GetAnsiCodes(colorSystem colorpkg.ColorSystem) string {
	sgr := make([]string, 0, 8)
	attributes := s.styleAttributes() & s.styleSetAttributes()
	for bit := 0; bit < 13; bit++ {
		if attributes&(uint16(1)<<uint(bit)) != 0 {
			sgr = append(sgr, styleSGR[bit])
		}
	}
	if s.Color != nil {
		sgr = append(sgr, s.Color.Downgrade(colorSystem).GetAnsiCodes()...)
	}
	if s.Bgcolor != nil {
		sgr = append(sgr, s.Bgcolor.Downgrade(colorSystem).GetAnsiCodes(false)...)
	}
	return strings.Join(sgr, ";")
}

// Render renders text with this style's ANSI codes.
//
// colorSystem 0 corresponds to Python's color_system=None and disables ANSI
// codes (the text is returned unchanged, without a hyperlink). Links are
// wrapped in OSC 8 sequences unless legacyWindows is true.
func (s Style) Render(text string, colorSystem colorpkg.ColorSystem, legacyWindows bool) string {
	if text == "" || colorSystem == 0 {
		return text
	}
	attributes := s.GetAnsiCodes(colorSystem)
	rendered := text
	if attributes != "" {
		rendered = "\x1b[" + attributes + "m" + text + "\x1b[0m"
	}
	if StyleLinkTruthy(s.Link) && !legacyWindows {
		rendered = "\x1b]8;id=" + s.LinkID() + ";" + *s.Link + "\x1b\\" + rendered + "\x1b]8;;\x1b\\"
	}
	return rendered
}

// GetHTMLStyle returns a CSS style rule equivalent to this style, used when
// exporting HTML. A nil theme uses [DefaultTerminalTheme].
//
// It mirrors Python's Style.get_html_style(theme=None).
func (s Style) GetHTMLStyle(theme *colorpkg.TerminalTheme) string {
	if theme == nil {
		theme = colorpkg.DefaultTerminalTheme
	}
	css := make([]string, 0, 8)

	color := s.Color
	bgcolor := s.Bgcolor
	if StyleBoolTrue(s.Reverse) {
		color, bgcolor = bgcolor, color
	}
	if StyleBoolTrue(s.Dim) {
		foregroundColor := theme.ForegroundColor
		if color != nil {
			foregroundColor = color.GetTruecolor(theme)
		}
		blended := colorpkg.BlendRGB(foregroundColor, theme.BackgroundColor, 0.5)
		blendedColor := colorpkg.ColorFromTriplet(blended)
		color = &blendedColor
	}
	if color != nil {
		themeColor := color.GetTruecolor(theme)
		css = append(css, "color: "+themeColor.Hex())
		css = append(css, "text-decoration-color: "+themeColor.Hex())
	}
	if bgcolor != nil {
		themeColor := bgcolor.GetTruecolor(theme, false)
		css = append(css, "background-color: "+themeColor.Hex())
	}
	if StyleBoolTrue(s.Bold) {
		css = append(css, "font-weight: bold")
	}
	if StyleBoolTrue(s.Italic) {
		css = append(css, "font-style: italic")
	}
	if StyleBoolTrue(s.Underline) {
		css = append(css, "text-decoration: underline")
	}
	if StyleBoolTrue(s.Strike) {
		css = append(css, "text-decoration: line-through")
	}
	if StyleBoolTrue(s.Overline) {
		css = append(css, "text-decoration: overline")
	}
	return strings.Join(css, "; ")
}

// Test writes text rendered with this style (truecolor) to standard output,
// followed by a newline. When text is omitted or empty the style definition
// (String) is used. It mirrors Python's Style.test and is intended for
// debugging only.
func (s Style) Test(text ...string) {
	value := ""
	if len(text) > 0 {
		value = text[0]
	}
	if value == "" {
		value = s.String()
	}
	fmt.Fprintln(os.Stdout, s.Render(value, colorpkg.ColorSystemTruecolor, false))
}

// TransparentBackground reports whether the style specifies a transparent
// background (no background color, or the default background color).
func (s Style) TransparentBackground() bool {
	return s.Bgcolor == nil || s.Bgcolor.IsDefault()
}

// BackgroundStyle returns a style with only the background color of this
// style.
func (s Style) BackgroundStyle() Style {
	return Style{Bgcolor: styleCloneColor(s.Bgcolor)}
}

// WithoutColor returns a copy of the style with foreground and background
// colors (and meta data) removed. Links and attributes are preserved.
func (s Style) WithoutColor() Style {
	if s.IsNull() {
		return NullStyle()
	}
	result := s.styleClone()
	result.Color = nil
	result.Bgcolor = nil
	result.Meta = nil
	return result
}

// ClearMetaAndLinks returns a copy of the style with link and meta information
// removed. Attributes and colors are preserved.
func (s Style) ClearMetaAndLinks() Style {
	if s.IsNull() {
		return NullStyle()
	}
	result := s.styleClone()
	result.Link = nil
	result.Meta = nil
	return result
}

// UpdateLink returns a copy of the style with a different link value (nil
// removes the link).
func (s Style) UpdateLink(link *string) Style {
	result := s.styleClone()
	if link == nil {
		result.Link = nil
	} else {
		result.Link = styleCloneString(link)
	}
	return result
}

// Copy returns a copy of the style with identical attributes, colors, link and
// meta data. The null style is returned unchanged.
func (s Style) Copy() Style {
	if s.IsNull() {
		return NullStyle()
	}
	return s.styleClone()
}

// Add combines this style with another one, where the other style takes
// precedence for every attribute, color and link it sets. It mirrors Python's
// Style.__add__ (a nil style is accepted and ignored).
func (s Style) Add(other *Style) Style {
	if other == nil || other.IsNull() {
		return s
	}
	if s.IsNull() {
		return other.styleClone()
	}

	result := Style{}
	if other.Color != nil {
		result.Color = other.Color
	} else {
		result.Color = s.Color
	}
	if other.Bgcolor != nil {
		result.Bgcolor = other.Bgcolor
	} else {
		result.Bgcolor = s.Bgcolor
	}
	sPointers := s.styleAttributePointers()
	oPointers := other.styleAttributePointers()
	var pointers [13]*bool
	for index := range pointers {
		if oPointers[index] != nil {
			pointers[index] = oPointers[index]
		} else {
			pointers[index] = sPointers[index]
		}
	}
	result.styleSetAttributePointers(&pointers)
	if StyleLinkTruthy(other.Link) {
		result.Link = other.Link
	} else {
		result.Link = s.Link
	}
	switch {
	case s.Meta != nil && other.Meta != nil:
		merged := make(map[string]any, len(s.Meta)+len(other.Meta))
		for key, value := range s.Meta {
			merged[key] = value
		}
		for key, value := range other.Meta {
			merged[key] = value
		}
		result.Meta = merged
	case s.Meta != nil:
		result.Meta = styleCloneMeta(s.Meta)
	default:
		result.Meta = styleCloneMeta(other.Meta)
	}
	return result.styleClone()
}

// Combine combines styles and returns the result. It mirrors Python's
// Style.combine: each subsequent style is added on top of the previous ones.
//
// As in Python (which raises StopIteration), Combine panics when called with no
// styles.
func Combine(styles ...Style) Style {
	if len(styles) == 0 {
		panic("rich: Combine requires at least one style")
	}
	result := styles[0]
	for index := 1; index < len(styles); index++ {
		next := styles[index]
		result = result.Add(&next)
	}
	return result
}

// Chain combines styles from its arguments into a single style. It mirrors
// Python's Style.chain.
//
// As in Python (which raises StopIteration), Chain panics when called with no
// styles.
func Chain(styles ...Style) Style {
	if len(styles) == 0 {
		panic("rich: Chain requires at least one style")
	}
	result := styles[0]
	for index := 1; index < len(styles); index++ {
		next := styles[index]
		result = result.Add(&next)
	}
	return result
}

// StyleStack is a stack of styles, used while walking nested renderables.
//
// Each push stores the current style combined with the pushed style, so the
// stack entries are cumulative. It mirrors rich.style.StyleStack.
type StyleStack struct { //nolint:revive // exported name is part of the established public API
	stack []Style
}

// NewStyleStack creates a StyleStack with the given default style on the
// bottom of the stack.
func NewStyleStack(defaultStyle Style) *StyleStack {
	return &StyleStack{stack: []Style{defaultStyle}}
}

// Current returns the style at the top of the stack.
func (s *StyleStack) Current() Style {
	if len(s.stack) == 0 {
		return NullStyle()
	}
	return s.stack[len(s.stack)-1]
}

// Push pushes a new style on to the stack, combined with the current style.
func (s *StyleStack) Push(style Style) {
	combined := s.Current().Add(&style)
	s.stack = append(s.stack, combined)
}

// Pop removes the top style from the stack and returns the new current style.
//
// In Python, popping the last remaining style raises IndexError because the
// stack becomes empty. Here an error of type *StyleStackError is returned and
// the stack is left unchanged.
func (s *StyleStack) Pop() (Style, error) {
	if len(s.stack) == 0 {
		return NullStyle(), &StyleStackError{Message: "pop from empty list"}
	}
	if len(s.stack) == 1 {
		return NullStyle(), &StyleStackError{Message: "list index out of range"}
	}
	s.stack = s.stack[:len(s.stack)-1]
	return s.stack[len(s.stack)-1], nil
}

// String returns the repr form of the stack, e.g.
// "<stylestack [Style(), Style(bold=True)]>".
func (s *StyleStack) String() string {
	parts := make([]string, len(s.stack))
	for index, style := range s.stack {
		parts[index] = style.Repr()
	}
	return "<stylestack [" + strings.Join(parts, ", ") + "]>"
}

// Repr returns the repr form of the stack (same as [StyleStack.String]).
func (s *StyleStack) Repr() string {
	return s.String()
}
