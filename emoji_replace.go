package rich

// Port of rich/_emoji_replace.py.

import (
	"regexp"
	"strings"
)

// Variation selectors appended for the explicit "text" and "emoji" variants.
const (
	// emojiTextSelector is U+FE0E VARIATION SELECTOR-15 (text presentation).
	emojiTextSelector = "\ufe0e"
	// emojiEmojiSelector is U+FE0F VARIATION SELECTOR-16 (emoji presentation).
	emojiEmojiSelector = "\ufe0f"
)

// emojiRe matches emoji codes such as ":warning:", ":warning-text:" and
// ":warning-emoji:". It mirrors the regular expression compiled in
// rich/_emoji_replace.py:
//
//	:(\S*?)(?:(?:\-)(emoji|text))?:
//
// Python's \S matches any character that is not whitespace according to
// str.isspace(), which is broader than Go's Perl \S class (it also includes
// vertical tab, U+001C..U+001F, U+0085 and every Unicode Z* separator), so the
// negated character class below spells out the Python whitespace characters.
var emojiRe = regexp.MustCompile(`:([^\t\n\v\f\r \x1c-\x1f\x85\x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}]*?)(?:(?:\-)(emoji|text))?:`)

// emojiReplaceVariants mirrors the local variants dictionary created by
// rich/_emoji_replace.py. It is intentionally separate from [EmojiVariants],
// which mirrors Emoji.VARIANTS in rich.emoji.
var emojiReplaceVariants = map[string]string{
	EmojiVariantText:  emojiTextSelector,
	EmojiVariantEmoji: emojiEmojiSelector,
}

// EmojiReplace replaces emoji codes in text with their unicode characters.
// It mirrors _emoji_replace in rich/_emoji_replace.py.
//
// A code is a colon-delimited emoji name, optionally followed by "-emoji" or
// "-text" to select an emoji (U+FE0F) or text (U+FE0E) variation selector.
// Names are matched case-insensitively; unknown names are left in the text
// unchanged. If the defaultVariant argument is given, it is used for codes
// that do not carry an explicit variant: "emoji" appends U+FE0F, "text"
// appends U+FE0E and any other (or empty) value appends nothing. Without a
// default variant no selector is appended.
//
// Examples:
//
//	EmojiReplace("my code is :pile_of_poo:")        // "my code is 💩"
//	EmojiReplace(":warning-text:", "emoji")         // "⚠︎" (explicit wins)
//	EmojiReplace(":warning-foo:")                   // ":warning-foo:"
func EmojiReplace(text string, defaultVariant ...EmojiVariant) string {
	if !strings.ContainsRune(text, ':') {
		return text
	}

	// Mirrors: variants.get(default_variant, "") if default_variant else ""
	defaultCode := ""
	if len(defaultVariant) > 0 && defaultVariant[0] != "" {
		defaultCode = emojiReplaceVariants[defaultVariant[0]]
	}

	matches := emojiRe.FindAllStringSubmatchIndex(text, -1)
	if matches == nil {
		return text
	}

	var builder strings.Builder
	builder.Grow(len(text))
	last := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		emojiCode := text[start:end]
		emojiName := text[match[2]:match[3]]
		variant := ""
		if match[4] >= 0 {
			variant = text[match[4]:match[5]]
		}
		builder.WriteString(text[last:start])
		if char, ok := EmojiCodes[strings.ToLower(emojiName)]; ok {
			variantCode := defaultCode
			if variant != "" {
				variantCode = emojiReplaceVariants[variant]
			}
			builder.WriteString(char)
			builder.WriteString(variantCode)
		} else {
			// Unknown emoji: the whole code is returned unchanged.
			builder.WriteString(emojiCode)
		}
		last = end
	}
	builder.WriteString(text[last:])
	return builder.String()
}
