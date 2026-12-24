package core

import (
	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// EmojiVariant is the Go equivalent of Python's EmojiVariant literal: either
// "emoji" (emoji presentation, U+FE0F) or "text" (text presentation, U+FE0E).
//
// Like the Python Literal alias it is an alias for string rather than a
// defined type, so plain strings and the EmojiVariant constants are
// interchangeable. The zero value "" represents Python's None (no explicit
// variant).
type EmojiVariant = string

// Emoji variant names accepted by [Emoji] and [EmojiReplace].
const (
	EmojiVariantText  EmojiVariant = "text"
	EmojiVariantEmoji EmojiVariant = "emoji"
)

// EmojiVariants maps emoji variant names to their variation selector
// characters. It mirrors the VARIANTS class attribute of rich.emoji.Emoji.
var EmojiVariants = map[string]string{
	EmojiVariantText:  emojiTextSelector,
	EmojiVariantEmoji: emojiEmojiSelector,
}

// NoEmoji is the error returned by [NewEmoji] when there is no emoji with the
// requested name. It is the Go equivalent of the NoEmoji exception in
// rich.emoji.
type NoEmoji struct {
	// Name is the emoji name that could not be found.
	Name string
}

// Error implements the error interface. The message matches the Python
// exception text, for example: No emoji called 'ambivalent_bunny'.
func (e *NoEmoji) Error() string {
	return "No emoji called " + color.ColorPyRepr(e.Name)
}

// Emoji is a single emoji character, optionally styled and rendered with an
// explicit variation selector. It mirrors rich.emoji.Emoji.
type Emoji struct {
	// Name is the emoji name as supplied to [NewEmoji], for example
	// "pile_of_poo".
	Name string
	// Style is the style used when the emoji is rendered. It may be a [Style],
	// a style definition string as accepted by [Console.GetStyle], or nil,
	// which selects the default "none" style.
	Style geometry.StyleType
	// Variant is the requested presentation variant, either
	// [EmojiVariantEmoji], [EmojiVariantText], or "" for none (Python None).
	Variant EmojiVariant

	// char is the resolved unicode character(s) of the emoji, including any
	// variation selector (Python's _char slot).
	char string
}

// NewEmoji creates an [Emoji] for name with an optional style and variant.
//
// It mirrors Emoji(name, style="none", variant=None) in rich.emoji. style may
// be a [Style], a style definition string, or nil to select the default
// "none" style. variant may be omitted (or "") for no explicit variant, or
// [EmojiVariantEmoji] / [EmojiVariantText] to append the corresponding
// variation selector. As in Python, an unknown variant name simply appends
// nothing.
//
// NewEmoji returns a *[NoEmoji] error if name is not a known emoji name.
func NewEmoji(name string, style geometry.StyleType, variant ...EmojiVariant) (*Emoji, error) {
	char, ok := EmojiCodes[name]
	if !ok {
		return nil, &NoEmoji{Name: name}
	}
	if style == nil {
		style = "none"
	}
	emojiVariant := EmojiVariant("")
	if len(variant) > 0 {
		emojiVariant = variant[0]
	}
	if emojiVariant != "" {
		char += EmojiVariants[emojiVariant]
	}
	return &Emoji{
		Name:    name,
		Style:   style,
		Variant: emojiVariant,
		char:    char,
	}, nil
}

// Char returns the unicode character(s) for the emoji, including any
// variation selector requested through Variant. It mirrors the _char
// attribute of rich.emoji.Emoji.
func (e Emoji) Char() string {
	return e.char
}

// String returns the unicode character(s) for the emoji. It mirrors
// Emoji.__str__.
func (e Emoji) String() string {
	return e.char
}

// Repr returns the Python repr of the emoji, for example "<emoji 'pile_of_poo'>".
// It mirrors Emoji.__repr__.
func (e Emoji) Repr() string {
	return "<emoji " + color.ColorPyRepr(e.Name) + ">"
}

// GoString returns the Python repr form of the emoji (see [Emoji.Repr]).
func (e Emoji) GoString() string {
	return e.Repr()
}

// Replace replaces emoji codes in text with their unicode characters. It
// mirrors the Emoji.replace class method and is equivalent to
// [EmojiReplace] without a default variant.
func (Emoji) Replace(text string) string {
	return EmojiReplace(text)
}

// Render renders the emoji as a single segment with the style resolved from
// console. It mirrors Emoji.__rich_console__ and implements [Renderable].
//
// If console is nil the style is resolved without a console: a [Style] value
// is used as-is, a style definition string is parsed with [ParseStyle], and
// anything that cannot be resolved (including "none") yields the null style.
func (e Emoji) Render(console Console, options geometry.ConsoleOptions) []Segment {
	style := e.Style
	if style == nil {
		style = "none"
	}
	var segmentStyle stylepkg.Style
	if console != nil {
		segmentStyle = console.GetStyle(style)
	} else {
		segmentStyle = emojiResolveStyle(style)
	}
	return []Segment{{Text: e.char, Style: &segmentStyle}}
}

// emojiResolveStyle resolves an emoji style without a console, mirroring the
// common cases of Console.get_style for standalone rendering and tests.
func emojiResolveStyle(style geometry.StyleType) stylepkg.Style {
	switch value := style.(type) {
	case stylepkg.Style:
		return value
	case *stylepkg.Style:
		if value != nil {
			return *value
		}
	case string:
		if parsed, err := stylepkg.ParseStyle(value); err == nil {
			return parsed
		}
	}
	return stylepkg.NullStyle()
}

// Compile-time interface check.
var _ Renderable = Emoji{}
