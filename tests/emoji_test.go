package richtest

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func TestEmojiCodesTable(t *testing.T) {
	// rich 15.1.0 ships 3608 emoji entries.
	if len(core.EmojiCodes) != 3608 {
		t.Fatalf("len(EmojiCodes) = %d, want 3608", len(core.EmojiCodes))
	}

	// EMOJI is declared as an alias of the same map; spot checks below also
	// read through EMOJI.
	if len(core.EMOJI) != len(core.EmojiCodes) {
		t.Errorf("len(EMOJI) = %d, want %d", len(core.EMOJI), len(core.EmojiCodes))
	}

	// Every key is lower case and every value is non-empty; this matches the
	// Python table, whose keys are all lower case.
	for name, char := range core.EmojiCodes {
		if name != strings.ToLower(name) {
			t.Errorf("EmojiCodes key %q is not lower case", name)
		}
		if char == "" {
			t.Errorf("EmojiCodes[%q] is empty", name)
		}
	}
}

func TestEmojiCodesSpotChecks(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"pile_of_poo", "\U0001f4a9"},
		{"warning", "\u26a0"},
		{"thumbs_up", "\U0001f44d"},
		{"+1", "\U0001f44d"},
		{"smiley", "\U0001f603"},
		{"a", "\U0001f170"},
		{"b", "\U0001f171"},
		{"o", "\u2b55"},
		{"x", "\u274c"},
		{"information", "\u2139"},
		{"female_sign", "\u2640"},
		{"regional_indicator_a", "\U0001f1e6"},
		{"1st_place_medal", "\U0001f947"},
		{"bald_man", "\U0001f468\u200d\U0001f9b2"},
		{"blond-haired_man", "\U0001f471\u200d\u2642\ufe0f"},
		{"england", "\U0001f3f4\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f"},
		{"c\u00f4te_d\u2019ivoire", "\U0001f1e8\U0001f1ee"},
		{"s\u00e3o_tom\u00e9_&_pr\u00edncipe", "\U0001f1f8\U0001f1f9"},
		{"man\u2019s_shoe", "\U0001f45e"},
		{"congo_-_brazzaville", "\U0001f1e8\U0001f1ec"},
	}
	for _, test := range tests {
		if got, ok := core.EmojiCodes[test.name]; !ok {
			t.Errorf("EmojiCodes[%q] missing", test.name)
		} else if got != test.want {
			t.Errorf("EmojiCodes[%q] = %q, want %q", test.name, got, test.want)
		}
		if got, ok := core.EMOJI[test.name]; !ok || got != test.want {
			t.Errorf("EMOJI[%q] = %q, %v, want %q, true", test.name, got, ok, test.want)
		}
	}
}

func TestEmojiReplace(t *testing.T) {
	// Expected values were produced with Python rich 15.1.0's _emoji_replace.
	tests := []struct {
		text string
		want string
	}{
		{text: "", want: ""},
		{text: "hello", want: "hello"},
		{text: "my code is :pile_of_poo:", want: "my code is \U0001f4a9"},
		{text: ":pile_of_poo:", want: "\U0001f4a9"},
		{text: ":PILE_OF_POO:", want: "\U0001f4a9"},
		{text: ":Warning:", want: "\u26a0"},
		{text: ":warning:", want: "\u26a0"},
		{text: ":warning-text:", want: "\u26a0\ufe0e"},
		{text: ":warning-emoji:", want: "\u26a0\ufe0f"},
		{text: ":warning-foo:", want: ":warning-foo:"},
		{text: ":warning-emoji-text:", want: ":warning-emoji-text:"},
		{text: ":warning-text-emoji:", want: ":warning-text-emoji:"},
		{text: ":warning--emoji:", want: ":warning--emoji:"},
		{text: "::", want: "::"},
		{text: ":::", want: ":::"},
		{text: ":a:b:", want: "\U0001f170b:"},
		{text: "a:b:c", want: "a\U0001f171c"},
		{text: ":foo:bar:", want: ":foo:bar:"},
		{text: ":thumbs_up:", want: "\U0001f44d"},
		{text: ":+1:", want: "\U0001f44d"},
		{text: ":c\u00f4te_d\u2019ivoire:", want: "\U0001f1e8\U0001f1ee"},
		{text: ":C\u00d4TE_D\u2019IVOIRE:", want: "\U0001f1e8\U0001f1ee"},
		{text: ":man\u2019s_shoe:", want: "\U0001f45e"},
		{text: ":s\u00e3o_tom\u00e9_&_pr\u00edncipe:", want: "\U0001f1f8\U0001f1f9"},
		{text: ":\u00a0pile_of_poo\u00a0:", want: ":\u00a0pile_of_poo\u00a0:"},
		{text: ":pile\u00a0of_poo:", want: ":pile\u00a0of_poo:"},
		{text: ":pile of poo:", want: ":pile of poo:"},
		{text: ":warning-emoji::pile_of_poo:", want: "\u26a0\ufe0f\U0001f4a9"},
		{text: "x:warning:y:pile_of_poo:z", want: "x\u26a0y\U0001f4a9z"},
		{text: ":warning: :warning-text: :warning-emoji:", want: "\u26a0 \u26a0\ufe0e \u26a0\ufe0f"},
		{text: "\\:warning:", want: "\\\u26a0"},
		{text: ":warning\\:", want: ":warning\\:"},
		{text: ":warning-emoji", want: ":warning-emoji"},
		{text: ":1st_place_medal::2nd_place_medal:", want: "\U0001f947\U0001f948"},
		{text: ":regional_indicator_a:", want: "\U0001f1e6"},
		{text: ":\u263a:", want: ":\u263a:"},
		{text: ":\u263a-emoji:", want: ":\u263a-emoji:"},
		{text: ":\u2640:", want: ":\u2640:"},
		{text: ":female_sign:", want: "\u2640"},
		{text: ":\nwarning:", want: ":\nwarning:"},
		{text: ":warning\n:", want: ":warning\n:"},
		{text: ":warning-\t:", want: ":warning-\t:"},
		{text: ":a-b:", want: ":a-b:"},
		{text: ":-:", want: ":-:"},
		{text: ":-emoji:", want: ":-emoji:"},
		{text: ":-text:", want: ":-text:"},
		{text: ":bald_man:", want: "\U0001f468\u200d\U0001f9b2"},
		{text: ":england:", want: "\U0001f3f4\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f"},
		{text: ":blond-haired_man:", want: "\U0001f471\u200d\u2642\ufe0f"},
		{text: ":warning:-emoji:", want: "\u26a0-emoji:"},
		{text: ":warning:-text:", want: "\u26a0-text:"},
		{text: "a :warning: b", want: "a \u26a0 b"},
		{text: ":pile_of_poo::warning:", want: "\U0001f4a9\u26a0"},
		{text: ":warning::warning:", want: "\u26a0\u26a0"},
		{text: "no colons", want: "no colons"},
		{text: "colon:only", want: "colon:only"},
		{text: ":warning", want: ":warning"},
		{text: "warning:", want: "warning:"},
		{text: ":warn ing:", want: ":warn ing:"},
		{text: ":warning-emoji :", want: ":warning-emoji :"},
		{text: ":foo :warning:", want: ":foo \u26a0"},
		{text: ":pile_of_poo :warning:", want: ":pile_of_poo \u26a0"},
		{text: ":warning :pile_of_poo:", want: ":warning \U0001f4a9"},
		{text: ":a: :b: :o: :x:", want: "\U0001f170 \U0001f171 \u2b55 \u274c"},
		{text: ":warning:\ufe0e", want: "\u26a0\ufe0e"},
		{text: ":warning-emoji::pile_of_poo::warning-text:", want: "\u26a0\ufe0f\U0001f4a9\u26a0\ufe0e"},
	}
	for _, test := range tests {
		if got := core.EmojiReplace(test.text); got != test.want {
			t.Errorf("EmojiReplace(%q) = %q, want %q", test.text, got, test.want)
		}
		if got := core.EmojiReplace(test.text, ""); got != test.want {
			t.Errorf("EmojiReplace(%q, \"\") = %q, want %q", test.text, got, test.want)
		}
	}
}

func TestEmojiReplaceDefaultVariant(t *testing.T) {
	tests := []struct {
		text    string
		variant *string
		want    string
	}{
		{text: ":warning:", variant: nil, want: "\u26a0"},
		{text: ":warning-emoji:", variant: nil, want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: nil, want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: nil, want: "\U0001f4a9"},
		{text: ":warning:", variant: emojiTestString(""), want: "\u26a0"},
		{text: ":warning-emoji:", variant: emojiTestString(""), want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: emojiTestString(""), want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: emojiTestString(""), want: "\U0001f4a9"},
		{text: ":warning:", variant: emojiTestString("emoji"), want: "\u26a0\ufe0f"},
		{text: ":warning-emoji:", variant: emojiTestString("emoji"), want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: emojiTestString("emoji"), want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: emojiTestString("emoji"), want: "\U0001f4a9\ufe0f"},
		{text: ":warning:", variant: emojiTestString("text"), want: "\u26a0\ufe0e"},
		{text: ":warning-emoji:", variant: emojiTestString("text"), want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: emojiTestString("text"), want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: emojiTestString("text"), want: "\U0001f4a9\ufe0e"},
		{text: ":warning:", variant: emojiTestString("foo"), want: "\u26a0"},
		{text: ":warning-emoji:", variant: emojiTestString("foo"), want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: emojiTestString("foo"), want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: emojiTestString("foo"), want: "\U0001f4a9"},
		{text: ":warning:", variant: emojiTestString("EMOJI"), want: "\u26a0"},
		{text: ":warning-emoji:", variant: emojiTestString("EMOJI"), want: "\u26a0\ufe0f"},
		{text: ":warning-text:", variant: emojiTestString("EMOJI"), want: "\u26a0\ufe0e"},
		{text: ":pile_of_poo:", variant: emojiTestString("EMOJI"), want: "\U0001f4a9"},
	}
	for _, test := range tests {
		var got string
		var variant string
		if test.variant == nil {
			got = core.EmojiReplace(test.text)
		} else {
			variant = *test.variant
			got = core.EmojiReplace(test.text, variant)
		}
		if got != test.want {
			t.Errorf("EmojiReplace(%q, %s) = %q, want %q", test.text, emojiTestVariantLabel(test.variant), got, test.want)
		}
		// The EmojiVariant constants are plain strings too.
		if test.variant != nil {
			if got := core.EmojiReplace(test.text, variant); got != test.want {
				t.Errorf("EmojiReplace(%q, EmojiVariant(%q)) = %q, want %q", test.text, variant, got, test.want)
			}
		}
	}
}

func TestEmojiReplaceVariantConstants(t *testing.T) {
	if got := core.EmojiReplace(":warning:", core.EmojiVariantEmoji); got != "\u26a0\ufe0f" {
		t.Errorf("EmojiReplace with EmojiVariantEmoji = %q", got)
	}
	if got := core.EmojiReplace(":warning:", core.EmojiVariantText); got != "\u26a0\ufe0e" {
		t.Errorf("EmojiReplace with EmojiVariantText = %q", got)
	}
}

// TestEmojiReplaceWhitespaceMatchesPython checks that the regex treats exactly
// the characters Python's str.isspace() considers whitespace as separators:
// the lazy name group cannot contain them, so scanning restarts at the next
// colon. Characters that Python does not treat as whitespace (even invisible
// ones such as U+200B or U+FEFF) are allowed inside an emoji code and can
// therefore consume a following ":warning:" as part of an unknown code.
func TestEmojiReplaceWhitespaceMatchesPython(t *testing.T) {
	tests := []struct {
		char  string
		space bool
	}{
		{char: "\t", space: true},
		{char: "\n", space: true},
		{char: "\x0b", space: true},
		{char: "\x0c", space: true},
		{char: "\r", space: true},
		{char: " ", space: true},
		{char: "\x1c", space: true},
		{char: "\x1d", space: true},
		{char: "\x1e", space: true},
		{char: "\x1f", space: true},
		{char: "\u0085", space: true},
		{char: "\u00a0", space: true},
		{char: "\u1680", space: true},
		{char: "\u2000", space: true},
		{char: "\u2005", space: true},
		{char: "\u200a", space: true},
		{char: "\u2028", space: true},
		{char: "\u2029", space: true},
		{char: "\u202f", space: true},
		{char: "\u205f", space: true},
		{char: "\u3000", space: true},
		{char: "\u180e", space: false},
		{char: "\u200b", space: false},
		{char: "\u200c", space: false},
		{char: "\u200d", space: false},
		{char: "\ufeff", space: false},
		{char: "\x7f", space: false},
		{char: "\x00", space: false},
		{char: "\u2060", space: false},
	}
	for _, test := range tests {
		input := ":foo" + test.char + ":warning:"
		var want string
		if test.space {
			// ":foo<space>:" cannot be a code, so :warning: is replaced.
			want = ":foo" + test.char + "\u26a0"
		} else {
			// The invisible character is part of the name, so the first code
			// swallows up through ":warning:" as one unknown code.
			want = input
		}
		if got := core.EmojiReplace(input); got != want {
			t.Errorf("EmojiReplace(%q) = %q, want %q (U+%04X isspace=%v)",
				input, got, want, []rune(test.char)[0], test.space)
		}
	}
}

// TestEmojiReplaceAllCodes checks every entry of the generated table and all
// of its explicit and default variants.
func TestEmojiReplaceAllCodes(t *testing.T) {
	failures := 0
	fail := func(format string, args ...any) {
		failures++
		if failures <= 10 {
			t.Errorf(format, args...)
		}
	}
	for name, char := range core.EmojiCodes {
		if got := core.EmojiReplace(":" + name + ":"); got != char {
			fail("EmojiReplace(:%s:) = %q, want %q", name, got, char)
		}
		if got := core.EmojiReplace(":" + strings.ToUpper(name) + ":"); got != char {
			fail("EmojiReplace(:%s:) (upper) = %q, want %q", strings.ToUpper(name), got, char)
		}
		if got := core.EmojiReplace("a:" + name + ":b"); got != "a"+char+"b" {
			fail("EmojiReplace(a:%s:b) = %q, want %q", name, got, "a"+char+"b")
		}
		if got := core.EmojiReplace(":" + name + "-emoji:"); got != char+"\ufe0f" {
			fail("EmojiReplace(:%s-emoji:) = %q, want %q", name, got, char+"\ufe0f")
		}
		if got := core.EmojiReplace(":" + name + "-text:"); got != char+"\ufe0e" {
			fail("EmojiReplace(:%s-text:) = %q, want %q", name, got, char+"\ufe0e")
		}
		if got := core.EmojiReplace(":"+name+":", core.EmojiVariantEmoji); got != char+"\ufe0f" {
			fail("EmojiReplace(:%s:, emoji) = %q, want %q", name, got, char+"\ufe0f")
		}
		if got := core.EmojiReplace(":"+name+":", core.EmojiVariantText); got != char+"\ufe0e" {
			fail("EmojiReplace(:%s:, text) = %q, want %q", name, got, char+"\ufe0e")
		}
	}
	if failures > 10 {
		t.Errorf("%d total failures (only first 10 shown)", failures)
	}
}

func TestEmojiVariantsMap(t *testing.T) {
	want := map[string]string{
		"text":  "\ufe0e",
		"emoji": "\ufe0f",
	}
	if !reflect.DeepEqual(core.EmojiVariants, want) {
		t.Errorf("EmojiVariants = %#v, want %#v", core.EmojiVariants, want)
	}
	if core.EmojiVariantText != "text" || core.EmojiVariantEmoji != "emoji" {
		t.Errorf("EmojiVariant constants = %q, %q", core.EmojiVariantText, core.EmojiVariantEmoji)
	}
}

func TestNewEmoji(t *testing.T) {
	boldRed := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"))
	tests := []struct {
		name        string
		argName     string
		style       geometry.StyleType
		variant     []core.EmojiVariant
		wantChar    string
		wantVariant core.EmojiVariant
		wantStyle   geometry.StyleType
	}{
		{
			name:      "defaults",
			argName:   "pile_of_poo",
			wantChar:  "\U0001f4a9",
			wantStyle: "none",
		},
		{
			name:      "warning without variant",
			argName:   "warning",
			wantChar:  "\u26a0",
			wantStyle: "none",
		},
		{
			name:        "emoji variant",
			argName:     "warning",
			variant:     []core.EmojiVariant{core.EmojiVariantEmoji},
			wantChar:    "\u26a0\ufe0f",
			wantVariant: "emoji",
			wantStyle:   "none",
		},
		{
			name:        "text variant",
			argName:     "warning",
			variant:     []core.EmojiVariant{core.EmojiVariantText},
			wantChar:    "\u26a0\ufe0e",
			wantVariant: "text",
			wantStyle:   "none",
		},
		{
			name:        "unknown variant appends nothing",
			argName:     "warning",
			variant:     []core.EmojiVariant{"foo"},
			wantChar:    "\u26a0",
			wantVariant: "foo",
			wantStyle:   "none",
		},
		{
			name:        "variant names are case sensitive",
			argName:     "warning",
			variant:     []core.EmojiVariant{"EMOJI"},
			wantChar:    "\u26a0",
			wantVariant: "EMOJI",
			wantStyle:   "none",
		},
		{
			name:        "string style and variant",
			argName:     "warning",
			style:       "bold red",
			variant:     []core.EmojiVariant{"emoji"},
			wantChar:    "\u26a0\ufe0f",
			wantVariant: "emoji",
			wantStyle:   "bold red",
		},
		{
			name:        "Style value",
			argName:     "warning",
			style:       boldRed,
			variant:     []core.EmojiVariant{core.EmojiVariantText},
			wantChar:    "\u26a0\ufe0e",
			wantVariant: "text",
			wantStyle:   boldRed,
		},
		{
			name:      "multi codepoint",
			argName:   "bald_man",
			wantChar:  "\U0001f468\u200d\U0001f9b2",
			wantStyle: "none",
		},
		{
			name:      "plus one",
			argName:   "+1",
			wantChar:  "\U0001f44d",
			wantStyle: "none",
		},
		{
			name:      "non ascii name",
			argName:   "c\u00f4te_d\u2019ivoire",
			wantChar:  "\U0001f1e8\U0001f1ee",
			wantStyle: "none",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			emoji, err := core.NewEmoji(test.argName, test.style, test.variant...)
			if err != nil {
				t.Fatalf("NewEmoji(%q) returned error: %v", test.argName, err)
			}
			if emoji == nil {
				t.Fatal("NewEmoji returned nil emoji with nil error")
			}
			if emoji.Name != test.argName {
				t.Errorf("Name = %q, want %q", emoji.Name, test.argName)
			}
			if emoji.Char() != test.wantChar {
				t.Errorf("Char() = %q, want %q", emoji.Char(), test.wantChar)
			}
			if emoji.String() != test.wantChar {
				t.Errorf("String() = %q, want %q", emoji.String(), test.wantChar)
			}
			if emoji.Variant != test.wantVariant {
				t.Errorf("Variant = %q, want %q", emoji.Variant, test.wantVariant)
			}
			if !reflect.DeepEqual(emoji.Style, test.wantStyle) {
				t.Errorf("Style = %#v, want %#v", emoji.Style, test.wantStyle)
			}
		})
	}
}

func TestNewEmojiNoEmoji(t *testing.T) {
	tests := []struct {
		name    string
		wantMsg string
	}{
		{name: "ambivalent_bunny", wantMsg: "No emoji called 'ambivalent_bunny'"},
		{name: "", wantMsg: "No emoji called ''"},
		{name: "Warning", wantMsg: "No emoji called 'Warning'"},
		{name: "PILE_OF_POO", wantMsg: "No emoji called 'PILE_OF_POO'"},
		{name: "pile_of_poo ", wantMsg: "No emoji called 'pile_of_poo '"},
		{name: "not_an_emoji", wantMsg: "No emoji called 'not_an_emoji'"},
		{name: "a'b", wantMsg: `No emoji called "a'b"`},
		{name: `a"b`, wantMsg: `No emoji called 'a"b'`},
		{name: `a'b"c`, wantMsg: `No emoji called 'a\'b"c'`},
		{name: `a\nb`, wantMsg: `No emoji called 'a\\nb'`},
		{name: "tab\tname", wantMsg: `No emoji called 'tab\tname'`},
		{name: "line\nbreak", wantMsg: `No emoji called 'line\nbreak'`},
		{name: "C\u00d4TE_D\u2019IVOIRE", wantMsg: "No emoji called 'C\u00d4TE_D\u2019IVOIRE'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			emoji, err := core.NewEmoji(test.name, nil)
			if emoji != nil {
				t.Errorf("NewEmoji(%q) returned non-nil emoji", test.name)
			}
			if err == nil {
				t.Fatalf("NewEmoji(%q) returned nil error", test.name)
			}
			if err.Error() != test.wantMsg {
				t.Errorf("error = %q, want %q", err.Error(), test.wantMsg)
			}
			var noEmoji *core.NoEmoji
			if !errors.As(err, &noEmoji) {
				t.Fatalf("error is %T, want *NoEmoji", err)
			}
			if noEmoji.Name != test.name {
				t.Errorf("NoEmoji.Name = %q, want %q", noEmoji.Name, test.name)
			}
			// The concrete error type also works with errors.As target.
			if _, ok := errors.AsType[*core.NoEmoji](err); !ok {
				t.Errorf("error type = %T, want *NoEmoji", err)
			}
		})
	}
}

func TestEmojiStringAndRepr(t *testing.T) {
	poo, err := core.NewEmoji("pile_of_poo", nil)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	if got := poo.String(); got != "\U0001f4a9" {
		t.Errorf("String() = %q", got)
	}
	if got := poo.Repr(); got != "<emoji 'pile_of_poo'>" {
		t.Errorf("Repr() = %q, want %q", got, "<emoji 'pile_of_poo'>")
	}
	if got := poo.GoString(); got != poo.Repr() {
		t.Errorf("GoString() = %q, want %q", got, poo.Repr())
	}

	warning, err := core.NewEmoji("warning", nil, core.EmojiVariantEmoji)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	if got := warning.Repr(); got != "<emoji 'warning'>" {
		t.Errorf("Repr() = %q for emoji with variant", got)
	}
	// __str__ includes the variation selector.
	if got := warning.String(); got != "\u26a0\ufe0f" {
		t.Errorf("String() = %q, want %q", got, "\u26a0\ufe0f")
	}

	// fmt uses String for %v/%s and GoString for %#v.
	if got := fmt.Sprintf("%v", poo); got != "\U0001f4a9" {
		t.Errorf("fmt %%v = %q", got)
	}
	if got := warning.String(); got != "\u26a0\ufe0f" {
		t.Errorf("fmt %%s = %q", got)
	}
	if got := fmt.Sprintf("%#v", poo); got != "<emoji 'pile_of_poo'>" {
		t.Errorf("fmt %%#v = %q", got)
	}

	// Python repr quoting for names that contain quotes or backslashes.
	quoted := []struct {
		name string
		want string
	}{
		{"pile_of_poo", "<emoji 'pile_of_poo'>"},
		{"c\u00f4te_d\u2019ivoire", "<emoji 'c\u00f4te_d\u2019ivoire'>"},
		{"a'b", `<emoji "a'b">`},
		{`a"b`, `<emoji 'a"b'>`},
		{`a'b"c`, `<emoji 'a\'b"c'>`},
	}
	for _, test := range quoted {
		emoji := core.Emoji{Name: test.name}
		if got := emoji.Repr(); got != test.want {
			t.Errorf("Emoji{Name: %q}.Repr() = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestEmojiReplaceMethod(t *testing.T) {
	poo, err := core.NewEmoji("pile_of_poo", nil)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	// Emoji.replace is a class method in Python; the Go method ignores the
	// receiver so it works on any Emoji value.
	if got := poo.Replace("my code is :pile_of_poo:"); got != "my code is \U0001f4a9" {
		t.Errorf("Replace() = %q", got)
	}
	if got := (core.Emoji{}).Replace(":warning:"); got != "\u26a0" {
		t.Errorf("zero Emoji.Replace() = %q", got)
	}
	if got := poo.Replace(":warning-text:"); got != "\u26a0\ufe0e" {
		t.Errorf("Replace() with variant code = %q", got)
	}
	// Like Emoji.replace in Python, no default variant is applied.
	if got := poo.Replace(":warning:"); got != "\u26a0" {
		t.Errorf("Replace() applied a default variant: %q", got)
	}
}

func TestEmojiRender(t *testing.T) {
	// Passing a nil console exercises the standalone style resolution: a
	// default emoji renders with the null style, matching Python's
	// Segment("💩", console.get_style("none")) -> Segment('💩', Style()).
	poo, err := core.NewEmoji("pile_of_poo", nil)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	segments := poo.Render(nil, geometry.ConsoleOptions{})
	if len(segments) != 1 {
		t.Fatalf("len(segments) = %d, want 1", len(segments))
	}
	segment := segments[0]
	if segment.Text != "\U0001f4a9" {
		t.Errorf("segment.Text = %q, want %q", segment.Text, "\U0001f4a9")
	}
	if segment.Style == nil {
		t.Fatal("segment.Style is nil, want null Style")
	}
	if !segment.Style.IsNull() {
		t.Errorf("segment.Style = %#v, want null style", *segment.Style)
	}
	if segment.IsControl() {
		t.Errorf("segment unexpectedly a control segment")
	}

	// A string style definition is parsed, and the emoji variant selector is
	// included in the rendered text.
	warning, err := core.NewEmoji("warning", "bold red", core.EmojiVariantEmoji)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	wantStyle, err := stylepkg.ParseStyle("bold red")
	if err != nil {
		t.Fatalf("ParseStyle: %v", err)
	}
	segments = warning.Render(nil, geometry.ConsoleOptions{Size: geometry.Size{Width: 80, Height: 24}})
	if len(segments) != 1 {
		t.Fatalf("len(segments) = %d, want 1", len(segments))
	}
	if segments[0].Text != "\u26a0\ufe0f" {
		t.Errorf("segment.Text = %q, want %q", segments[0].Text, "\u26a0\ufe0f")
	}
	if segments[0].Style == nil || !segments[0].Style.Equal(wantStyle) {
		t.Errorf("segment.Style = %#v, want %#v", segments[0].Style, wantStyle)
	}

	// A Style value is used as-is.
	bold := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"))
	styled, err := core.NewEmoji("warning", bold)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	segments = styled.Render(nil, geometry.ConsoleOptions{})
	if len(segments) != 1 || segments[0].Style == nil || !segments[0].Style.Equal(bold) {
		t.Errorf("Render with Style value = %#v, want style %#v", segments, bold)
	}

	// A pointer to a Style is also accepted, matching Go conventions.
	styledPtr, err := core.NewEmoji("warning", &bold)
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	ptrSegments := styledPtr.Render(nil, geometry.ConsoleOptions{})
	if len(ptrSegments) != 1 || ptrSegments[0].Style == nil || !ptrSegments[0].Style.Equal(bold) {
		t.Errorf("Render with *Style value = %#v, want style %#v", ptrSegments, bold)
	}

	// "none" and empty/nil styles yield the null style.
	for _, style := range []geometry.StyleType{nil, "none", "", " "} {
		emoji, newErr := core.NewEmoji("warning", style)
		if newErr != nil {
			t.Fatalf("NewEmoji(style=%#v): %v", style, newErr)
		}
		nullSegments := emoji.Render(nil, geometry.ConsoleOptions{})
		if len(nullSegments) != 1 || nullSegments[0].Style == nil || !nullSegments[0].Style.IsNull() {
			t.Errorf("Render(style=%#v) = %#v, want null style", style, nullSegments)
		}
	}

	// An unparseable style falls back to the null style when no console is
	// available (a console would raise MissingStyle here).
	invalid, err := core.NewEmoji("warning", "not a style at all")
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	segments = invalid.Render(nil, geometry.ConsoleOptions{})
	if len(segments) != 1 || segments[0].Style == nil || !segments[0].Style.IsNull() {
		t.Errorf("Render(invalid style) = %#v, want null style", segments)
	}

	// Zero-value Emoji renders an empty-text segment with the null style.
	zero := core.Emoji{}.Render(nil, geometry.ConsoleOptions{})
	if len(zero) != 1 || zero[0].Text != "" || zero[0].Style == nil || !zero[0].Style.IsNull() {
		t.Errorf("zero Emoji Render = %#v", zero)
	}

	// Both Emoji and *Emoji implement Renderable.
	var _ = core.Emoji.Render
	var _ = (*core.Emoji).Render
}

func TestEmojiRenderReturnsFreshSegment(t *testing.T) {
	// Python yields a new Segment on each render; mutating a returned segment
	// must not affect the Emoji or later renders.
	poo, err := core.NewEmoji("pile_of_poo", "bold")
	if err != nil {
		t.Fatalf("NewEmoji: %v", err)
	}
	first := poo.Render(nil, geometry.ConsoleOptions{})
	if len(first) != 1 {
		t.Fatalf("len(segments) = %d, want 1", len(first))
	}
	first[0].Text = "changed"
	if got := poo.Char(); got != "\U0001f4a9" {
		t.Errorf("Char() changed after mutating rendered segment: %q", got)
	}
	second := poo.Render(nil, geometry.ConsoleOptions{})
	if second[0].Text != "\U0001f4a9" {
		t.Errorf("second render text = %q, want %q", second[0].Text, "\U0001f4a9")
	}
}

func emojiTestString(value string) *string { return &value }

func emojiTestVariantLabel(variant *string) string {
	if variant == nil {
		return "(no variant)"
	}
	return fmt.Sprintf("%q", *variant)
}
