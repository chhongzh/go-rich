package richtest

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	colorpkg "github.com/chhongzh/go-rich/color"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func styleTestBoolPtr(value bool) *bool { return &value }

func styleTestStringPtr(value string) *string { return &value }

func styleTestMustParse(t *testing.T, definition string) stylepkg.Style {
	t.Helper()
	style, err := stylepkg.ParseStyle(definition)
	if err != nil {
		t.Fatalf("ParseStyle(%q) returned unexpected error: %v", definition, err)
	}
	return style
}

func styleTestEqual(t *testing.T, got, want stylepkg.Style) {
	t.Helper()
	if !got.Equal(want) {
		t.Fatalf("styles differ:\n got: %s (%s)\nwant: %s (%s)",
			got.Repr(), got, want.Repr(), want)
	}
}

func styleTestPanicValue(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

func styleTestExpectPanic(t *testing.T, name string, fn func()) any {
	t.Helper()
	recovered := styleTestPanicValue(fn)
	if recovered == nil {
		t.Fatalf("%s: expected panic, but call returned normally", name)
	}
	return recovered
}

func styleTestAllAttributeOptions() []stylepkg.StyleOption {
	return []stylepkg.StyleOption{
		stylepkg.WithColor("red"),
		stylepkg.WithBgcolor("black"),
		stylepkg.WithBold(true),
		stylepkg.WithDim(true),
		stylepkg.WithItalic(true),
		stylepkg.WithUnderline(true),
		stylepkg.WithBlink(true),
		stylepkg.WithBlink2(true),
		stylepkg.WithReverse(true),
		stylepkg.WithConceal(true),
		stylepkg.WithStrike(true),
		stylepkg.WithUnderline2(true),
		stylepkg.WithFrame(true),
		stylepkg.WithEncircle(true),
		stylepkg.WithOverline(true),
	}
}

func TestStyleString(t *testing.T) {
	cases := []struct {
		name  string
		style stylepkg.Style
		want  string
	}{
		{"null", stylepkg.NewStyle(), "none"},
		{"null style", stylepkg.NullStyle(), "none"},
		{"zero value", stylepkg.Style{}, "none"},
		{"bold", stylepkg.NewStyle(stylepkg.WithBold(true)), "bold"},
		{"not bold", stylepkg.NewStyle(stylepkg.WithBold(false)), "not bold"},
		{"red not bold", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(false)), "not bold red"},
		{"red not bold italic", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(false), stylepkg.WithItalic(true)), "not bold italic red"},
		{"bold red", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)), "bold red"},
		{"bold red on black", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("black"), stylepkg.WithBold(true)), "bold red on black"},
		{
			"all attributes",
			stylepkg.NewStyle(styleTestAllAttributeOptions()...),
			"bold dim italic underline blink blink2 reverse conceal strike underline2 frame encircle overline red on black",
		},
		{"link", stylepkg.NewStyle(stylepkg.WithLink("foo")), "link foo"},
		{"empty link is ignored", stylepkg.NewStyle(stylepkg.WithLink("")), "none"},
		{"default colors", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), "default on default"},
		{"rgb", stylepkg.NewStyle(stylepkg.WithColor("rgb(1,2,3)")), "rgb(1,2,3)"},
		{"on only", stylepkg.NewStyle(stylepkg.WithBgcolor("red")), "on red"},
		{"link and color", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("https://example.org")), "red link https://example.org"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
		})
	}

	falseOptions := []struct {
		name string
		opt  stylepkg.StyleOption
	}{
		{"bold", stylepkg.WithBold(false)},
		{"dim", stylepkg.WithDim(false)},
		{"italic", stylepkg.WithItalic(false)},
		{"underline", stylepkg.WithUnderline(false)},
		{"blink", stylepkg.WithBlink(false)},
		{"blink2", stylepkg.WithBlink2(false)},
		{"reverse", stylepkg.WithReverse(false)},
		{"conceal", stylepkg.WithConceal(false)},
		{"strike", stylepkg.WithStrike(false)},
		{"underline2", stylepkg.WithUnderline2(false)},
		{"frame", stylepkg.WithFrame(false)},
		{"encircle", stylepkg.WithEncircle(false)},
		{"overline", stylepkg.WithOverline(false)},
	}
	for _, tc := range falseOptions {
		style := stylepkg.NewStyle(tc.opt)
		if got, want := style.String(), "not "+tc.name; got != want {
			t.Errorf("With%s(false): String() = %q, want %q", tc.name, got, want)
		}
		if style.IsNull() {
			t.Errorf("With%s(false): explicit false attribute should not be a null style", tc.name)
		}
	}
}

func TestStyleParse(t *testing.T) {
	cases := []struct {
		definition string
		want       stylepkg.Style
	}{
		{"", stylepkg.NullStyle()},
		{"   ", stylepkg.NullStyle()},
		{"none", stylepkg.NullStyle()},
		{"  none  ", stylepkg.NullStyle()},
		{"red", stylepkg.NewStyle(stylepkg.WithColor("red"))},
		{"RED", stylepkg.NewStyle(stylepkg.WithColor("red"))},
		{"not bold", stylepkg.NewStyle(stylepkg.WithBold(false))},
		{"bold red on black", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("black"), stylepkg.WithBold(true))},
		{"bold link https://example.org", stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithLink("https://example.org"))},
		{"on red", stylepkg.NewStyle(stylepkg.WithBgcolor("red"))},
		{"ON RED", stylepkg.NewStyle(stylepkg.WithBgcolor("red"))},
		{"red ON BLUE", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue"))},
		{"LINK HTTP://X/AbC", stylepkg.NewStyle(stylepkg.WithLink("HTTP://X/AbC"))},
		{"link https://a b", stylepkg.NewStyle(stylepkg.WithLink("https://a"), stylepkg.WithBold(true))},
		{"bold not bold", stylepkg.NewStyle(stylepkg.WithBold(false))},
		{"not bold bold", stylepkg.NewStyle(stylepkg.WithBold(true))},
		{"not uu", stylepkg.NewStyle(stylepkg.WithUnderline2(false))},
		{"not u", stylepkg.NewStyle(stylepkg.WithUnderline(false))},
		{"not o", stylepkg.NewStyle(stylepkg.WithOverline(false))},
		{"red bold blue", stylepkg.NewStyle(stylepkg.WithColor("blue"), stylepkg.WithBold(true))},
		{"DIM", stylepkg.NewStyle(stylepkg.WithDim(true))},
		{"Not bold", stylepkg.NewStyle(stylepkg.WithBold(false))},
		{"rgb(1,2,3) on #ff0000", stylepkg.NewStyle(stylepkg.WithColor("rgb(1,2,3)"), stylepkg.WithBgcolor("#ff0000"))},
		{"bright_red", stylepkg.NewStyle(stylepkg.WithColor("bright_red"))},
		{"color(200)", stylepkg.NewStyle(stylepkg.WithColor("color(200)"))},
		{"underline2 frame encircle overline", stylepkg.NewStyle(stylepkg.WithUnderline2(true), stylepkg.WithFrame(true), stylepkg.WithEncircle(true), stylepkg.WithOverline(true))},
		{"link a link b", stylepkg.NewStyle(stylepkg.WithLink("b"))},
		{"b i u r c s d o", stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithItalic(true), stylepkg.WithUnderline(true), stylepkg.WithReverse(true), stylepkg.WithConceal(true), stylepkg.WithStrike(true), stylepkg.WithDim(true), stylepkg.WithOverline(true))},
		{"red on blue", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue"))},
		{"default on default", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default"))},
		{"#ff0000", stylepkg.NewStyle(stylepkg.WithColor("#ff0000"))},
	}
	for _, tc := range cases {
		t.Run(tc.definition, func(t *testing.T) {
			got, err := stylepkg.ParseStyle(tc.definition)
			if err != nil {
				t.Fatalf("ParseStyle(%q) error: %v", tc.definition, err)
			}
			styleTestEqual(t, got, tc.want)
			if got.String() != tc.want.String() {
				t.Errorf("ParseStyle(%q).String() = %q, want %q", tc.definition, got.String(), tc.want.String())
			}
		})
	}
}

func TestStyleParseErrors(t *testing.T) {
	cases := []struct {
		definition string
		want       string
	}{
		{"on", "color expected after 'on'"},
		{"red on", "color expected after 'on'"},
		{"on nothing", "unable to parse 'nothing' as background color; 'nothing' is not a valid color"},
		{"rgb(999,999,999)", "unable to parse 'rgb(999,999,999)' as color; color components must be <= 255 in 'rgb(999,999,999)'"},
		{"not monkey", "expected style attribute after 'not', found 'monkey'"},
		{"not", "expected style attribute after 'not', found ''"},
		{"not BOLD", "expected style attribute after 'not', found 'BOLD'"},
		{"link", "URL expected after 'link'"},
		{"NONE", "unable to parse 'none' as color; 'none' is not a valid color"},
		{"none bold", "unable to parse 'none' as color; 'none' is not a valid color"},
		{"red on rgb(999,0,0)", "unable to parse 'rgb(999,0,0)' as background color; color components must be <= 255 in 'rgb(999,0,0)'"},
		{"rgb(1,2)", "unable to parse 'rgb(1,2)' as color; expected three components in 'rgb(1,2)'"},
		{"rgb(1,2,300)", "unable to parse 'rgb(1,2,300)' as color; color components must be <= 255 in 'rgb(1,2,300)'"},
		{"rgb(a,b,c)", "unable to parse 'rgb(a,b,c)' as color; 'rgb(a,b,c)' is not a valid color"},
		{"color(300)", "unable to parse 'color(300)' as color; color number must be <= 255 in 'color(300)'"},
		{"color(1", "unable to parse 'color(1' as color; 'color(1' is not a valid color"},
		{"#ff00", "unable to parse '#ff00' as color; '#ff00' is not a valid color"},
	}
	for _, tc := range cases {
		t.Run(tc.definition, func(t *testing.T) {
			_, err := stylepkg.ParseStyle(tc.definition)
			if err == nil {
				t.Fatalf("ParseStyle(%q) expected error, got nil", tc.definition)
			}
			var syntaxError *stylepkg.StyleSyntaxError
			if !errors.As(err, &syntaxError) {
				t.Fatalf("ParseStyle(%q) error type = %T, want *StyleSyntaxError", tc.definition, err)
			}
			if err.Error() != tc.want {
				t.Errorf("ParseStyle(%q) error = %q, want %q", tc.definition, err.Error(), tc.want)
			}
			if syntaxError.Message != tc.want {
				t.Errorf("StyleSyntaxError.Message = %q, want %q", syntaxError.Message, tc.want)
			}
		})
	}
}

func TestStyleAnsiCodesAllAttributes(t *testing.T) {
	style := stylepkg.NewStyle(styleTestAllAttributeOptions()...)
	want := "1;2;3;4;5;6;7;8;9;21;51;52;53;31;40"
	systems := []struct {
		name   string
		system colorpkg.ColorSystem
	}{
		{"standard", colorpkg.ColorSystemStandard},
		{"eight bit", colorpkg.ColorSystemEightBit},
		{"truecolor", colorpkg.ColorSystemTruecolor},
		{"windows", colorpkg.ColorSystemWindows},
	}
	for _, tc := range systems {
		if got := style.GetAnsiCodes(tc.system); got != want {
			t.Errorf("GetAnsiCodes(%s) = %q, want %q", tc.name, got, want)
		}
	}

	attributeCases := []struct {
		name string
		opt  stylepkg.StyleOption
		sgr  string
	}{
		{"bold", stylepkg.WithBold(true), "1"},
		{"dim", stylepkg.WithDim(true), "2"},
		{"italic", stylepkg.WithItalic(true), "3"},
		{"underline", stylepkg.WithUnderline(true), "4"},
		{"blink", stylepkg.WithBlink(true), "5"},
		{"blink2", stylepkg.WithBlink2(true), "6"},
		{"reverse", stylepkg.WithReverse(true), "7"},
		{"conceal", stylepkg.WithConceal(true), "8"},
		{"strike", stylepkg.WithStrike(true), "9"},
		{"underline2", stylepkg.WithUnderline2(true), "21"},
		{"frame", stylepkg.WithFrame(true), "51"},
		{"encircle", stylepkg.WithEncircle(true), "52"},
		{"overline", stylepkg.WithOverline(true), "53"},
	}
	for _, tc := range attributeCases {
		if got := stylepkg.NewStyle(tc.opt).GetAnsiCodes(colorpkg.ColorSystemTruecolor); got != tc.sgr {
			t.Errorf("%s: GetAnsiCodes = %q, want %q", tc.name, got, tc.sgr)
		}
	}

	offCases := []struct {
		name string
		opt  stylepkg.StyleOption
	}{
		{"bold", stylepkg.WithBold(false)},
		{"dim", stylepkg.WithDim(false)},
		{"italic", stylepkg.WithItalic(false)},
		{"underline", stylepkg.WithUnderline(false)},
		{"blink", stylepkg.WithBlink(false)},
		{"blink2", stylepkg.WithBlink2(false)},
		{"reverse", stylepkg.WithReverse(false)},
		{"conceal", stylepkg.WithConceal(false)},
		{"strike", stylepkg.WithStrike(false)},
		{"underline2", stylepkg.WithUnderline2(false)},
		{"frame", stylepkg.WithFrame(false)},
		{"encircle", stylepkg.WithEncircle(false)},
		{"overline", stylepkg.WithOverline(false)},
	}
	for _, tc := range offCases {
		if got := stylepkg.NewStyle(tc.opt).GetAnsiCodes(colorpkg.ColorSystemTruecolor); got != "" {
			t.Errorf("%s off: GetAnsiCodes = %q, want empty", tc.name, got)
		}
	}

	if got := stylepkg.NullStyle().GetAnsiCodes(colorpkg.ColorSystemTruecolor); got != "" {
		t.Errorf("null style GetAnsiCodes = %q, want empty", got)
	}
}

func TestStyleAnsiCodesColors(t *testing.T) {
	cases := []struct {
		name      string
		style     stylepkg.Style
		standard  string
		eightBit  string
		truecolor string
		windows   string
	}{
		{
			"red on blue",
			stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue")),
			"31;44", "31;44", "31;44", "31;44",
		},
		{
			"hash and rgb",
			stylepkg.NewStyle(stylepkg.WithColor("#ff0000"), stylepkg.WithBgcolor("rgb(10,20,30)")),
			"31;40", "38;5;196;48;5;16", "38;2;255;0;0;48;2;10;20;30", "31;40",
		},
		{
			"gray truecolor",
			stylepkg.NewStyle(stylepkg.WithColor("rgb(128,128,128)")),
			"37", "38;5;244", "38;2;128;128;128", "90",
		},
		{
			"magenta truecolor",
			stylepkg.NewStyle(stylepkg.WithColor("rgb(255,0,255)")),
			"95", "38;5;201", "38;2;255;0;255", "95",
		},
		{
			"eight bit color(200)",
			stylepkg.NewStyle(stylepkg.WithColor("color(200)")),
			"35", "38;5;200", "38;5;200", "95",
		},
		{
			"grey50 on bright red",
			stylepkg.NewStyle(stylepkg.WithColor("grey50"), stylepkg.WithBgcolor("bright_red")),
			"37;101", "38;5;244;101", "38;5;244;101", "90;101",
		},
		{
			"default colors",
			stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")),
			"39;49", "39;49", "39;49", "39;49",
		},
		{
			"bright cyan on grey23",
			stylepkg.NewStyle(stylepkg.WithColor("bright_cyan"), stylepkg.WithBgcolor("grey23")),
			"96;100", "96;48;5;237", "96;48;5;237", "96;40",
		},
		{
			"green truecolor on near white",
			stylepkg.NewStyle(stylepkg.WithColor("rgb(10,200,30)"), stylepkg.WithBgcolor("rgb(240,240,240)")),
			"32;107", "38;5;40;48;5;255", "38;2;10;200;30;48;2;240;240;240", "92;107",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checks := []struct {
				system colorpkg.ColorSystem
				want   string
			}{
				{colorpkg.ColorSystemStandard, tc.standard},
				{colorpkg.ColorSystemEightBit, tc.eightBit},
				{colorpkg.ColorSystemTruecolor, tc.truecolor},
				{colorpkg.ColorSystemWindows, tc.windows},
			}
			for _, check := range checks {
				if got := tc.style.GetAnsiCodes(check.system); got != check.want {
					t.Errorf("GetAnsiCodes(%v) = %q, want %q", check.system, got, check.want)
				}
			}
		})
	}
}

func TestStyleRender(t *testing.T) {
	t.Run("color system none", func(t *testing.T) {
		if got := stylepkg.NewStyle(stylepkg.WithColor("red")).Render("foo", 0, false); got != "foo" {
			t.Fatalf("Render with no color system = %q, want %q", got, "foo")
		}
	})
	t.Run("empty text", func(t *testing.T) {
		if got := stylepkg.NewStyle(stylepkg.WithColor("red")).Render("", colorpkg.ColorSystemTruecolor, false); got != "" {
			t.Fatalf("Render empty text = %q, want empty", got)
		}
	})
	t.Run("null style", func(t *testing.T) {
		if got := stylepkg.NullStyle().Render("foo", colorpkg.ColorSystemTruecolor, false); got != "foo" {
			t.Fatalf("Render null = %q, want %q", got, "foo")
		}
	})
	t.Run("red bold on black", func(t *testing.T) {
		style := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("black"), stylepkg.WithBold(true))
		want := "\x1b[1;31;40mfoo\x1b[0m"
		if got := style.Render("foo", colorpkg.ColorSystemTruecolor, false); got != want {
			t.Fatalf("Render = %q, want %q", got, want)
		}
	})
	t.Run("truecolor downgraded", func(t *testing.T) {
		style := stylepkg.NewStyle(stylepkg.WithColor("#ff0000"))
		if got, want := style.Render("x", colorpkg.ColorSystemEightBit, false), "\x1b[38;5;196mx\x1b[0m"; got != want {
			t.Errorf("eight bit Render = %q, want %q", got, want)
		}
		if got, want := style.Render("x", colorpkg.ColorSystemStandard, false), "\x1b[31mx\x1b[0m"; got != want {
			t.Errorf("standard Render = %q, want %q", got, want)
		}
		if got, want := style.Render("x", colorpkg.ColorSystemTruecolor, false), "\x1b[38;2;255;0;0mx\x1b[0m"; got != want {
			t.Errorf("truecolor Render = %q, want %q", got, want)
		}
	})
	t.Run("link", func(t *testing.T) {
		style := stylepkg.NewStyle(stylepkg.WithLink("https://x"))
		linkID := style.LinkID()
		if linkID == "" {
			t.Fatal("linked style has empty LinkID")
		}
		want := "\x1b]8;id=" + linkID + ";https://x\x1b\\foo\x1b]8;;\x1b\\"
		if got := style.Render("foo", colorpkg.ColorSystemTruecolor, false); got != want {
			t.Fatalf("Render link = %q, want %q", got, want)
		}
	})
	t.Run("link legacy windows", func(t *testing.T) {
		if got := stylepkg.NewStyle(stylepkg.WithLink("https://x")).Render("foo", colorpkg.ColorSystemTruecolor, true); got != "foo" {
			t.Fatalf("legacy Render = %q, want %q", got, "foo")
		}
	})
	t.Run("link with attributes", func(t *testing.T) {
		style := stylepkg.NewStyle(stylepkg.WithLink("https://x"), stylepkg.WithBold(true))
		linkID := style.LinkID()
		want := "\x1b]8;id=" + linkID + ";https://x\x1b\\\x1b[1mfoo\x1b[0m\x1b]8;;\x1b\\"
		if got := style.Render("foo", colorpkg.ColorSystemTruecolor, false); got != want {
			t.Fatalf("Render link bold = %q, want %q", got, want)
		}
	})
	t.Run("empty link ignored", func(t *testing.T) {
		if got := stylepkg.NewStyle(stylepkg.WithLink("")).Render("foo", colorpkg.ColorSystemTruecolor, false); got != "foo" {
			t.Fatalf("Render empty link = %q, want %q", got, "foo")
		}
	})
	t.Run("no color system skips link", func(t *testing.T) {
		if got := stylepkg.NewStyle(stylepkg.WithLink("https://x"), stylepkg.WithBold(true)).Render("foo", 0, false); got != "foo" {
			t.Fatalf("Render without color system = %q, want %q", got, "foo")
		}
	})
}

func TestStyleGetHTMLStyle(t *testing.T) {
	cases := []struct {
		name  string
		style stylepkg.Style
		theme *colorpkg.TerminalTheme
		want  string
	}{
		{
			"upstream example",
			stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithDim(true), stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue"), stylepkg.WithBold(true), stylepkg.WithItalic(true), stylepkg.WithUnderline(true), stylepkg.WithStrike(true), stylepkg.WithOverline(true)),
			nil,
			"color: #7f7fbf; text-decoration-color: #7f7fbf; background-color: #800000; font-weight: bold; font-style: italic; text-decoration: underline; text-decoration: line-through; text-decoration: overline",
		},
		{"red", stylepkg.NewStyle(stylepkg.WithColor("red")), nil, "color: #800000; text-decoration-color: #800000"},
		{"bgcolor red", stylepkg.NewStyle(stylepkg.WithBgcolor("red")), nil, "background-color: #800000"},
		{"dim red", stylepkg.NewStyle(stylepkg.WithDim(true), stylepkg.WithColor("red")), nil, "color: #bf7f7f; text-decoration-color: #bf7f7f"},
		{"dim only", stylepkg.NewStyle(stylepkg.WithDim(true)), nil, "color: #7f7f7f; text-decoration-color: #7f7f7f"},
		{"reverse color", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithColor("red")), nil, "background-color: #800000"},
		{"reverse bgcolor", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithBgcolor("red")), nil, "color: #800000; text-decoration-color: #800000"},
		{"reverse both", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue")), nil, "color: #000080; text-decoration-color: #000080; background-color: #800000"},
		{"color default", stylepkg.NewStyle(stylepkg.WithColor("default")), nil, "color: #000000; text-decoration-color: #000000"},
		{"bgcolor default", stylepkg.NewStyle(stylepkg.WithBgcolor("default")), nil, "background-color: #ffffff"},
		{"both default", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), nil, "color: #000000; text-decoration-color: #000000; background-color: #ffffff"},
		{"eight bit colors", stylepkg.NewStyle(stylepkg.WithColor("color(200)"), stylepkg.WithBgcolor("grey23")), nil, "color: #ff00d7; text-decoration-color: #ff00d7; background-color: #3a3a3a"},
		{"hex color", stylepkg.NewStyle(stylepkg.WithColor("#123456")), nil, "color: #123456; text-decoration-color: #123456"},
		{"dim truecolor", stylepkg.NewStyle(stylepkg.WithDim(true), stylepkg.WithColor("#ff0000"), stylepkg.WithBgcolor("#00ff00")), nil, "color: #ff7f7f; text-decoration-color: #ff7f7f; background-color: #00ff00"},
		{"link ignored", stylepkg.NewStyle(stylepkg.WithLink("http://x")), nil, ""},
		{"unsupported attributes ignored", stylepkg.NewStyle(stylepkg.WithConceal(true), stylepkg.WithBlink(true), stylepkg.WithFrame(true), stylepkg.WithEncircle(true), stylepkg.WithUnderline2(true)), nil, ""},
		{"reverse dim bright cyan on yellow", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithDim(true), stylepkg.WithColor("bright_cyan"), stylepkg.WithBgcolor("yellow"), stylepkg.WithBold(true)), nil, "color: #bfbf7f; text-decoration-color: #bfbf7f; background-color: #00ffff; font-weight: bold"},
		{"reverse default", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), nil, "color: #000000; text-decoration-color: #000000; background-color: #ffffff"},
		{"reverse dim default", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithDim(true), stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), nil, "color: #7f7f7f; text-decoration-color: #7f7f7f; background-color: #ffffff"},
		{"monokai red", stylepkg.NewStyle(stylepkg.WithColor("red")), colorpkg.Monokai, "color: #f4005f; text-decoration-color: #f4005f"},
		{"monokai bg blue", stylepkg.NewStyle(stylepkg.WithBgcolor("blue")), colorpkg.Monokai, "background-color: #9d65ff"},
		{"monokai dim red", stylepkg.NewStyle(stylepkg.WithDim(true), stylepkg.WithColor("red")), colorpkg.Monokai, "color: #800635; text-decoration-color: #800635"},
		{"monokai dim", stylepkg.NewStyle(stylepkg.WithDim(true)), colorpkg.Monokai, "color: #727272; text-decoration-color: #727272"},
		{"monokai defaults", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), colorpkg.Monokai, "color: #d9d9d9; text-decoration-color: #d9d9d9; background-color: #0c0c0c"},
		{"monokai reverse bright green on yellow", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithColor("bright_green"), stylepkg.WithBgcolor("yellow")), colorpkg.Monokai, "color: #fd971f; text-decoration-color: #fd971f; background-color: #98e024"},
		{"svg red", stylepkg.NewStyle(stylepkg.WithColor("red")), colorpkg.SVGExportTheme, "color: #cc555a; text-decoration-color: #cc555a"},
		{"svg bg blue", stylepkg.NewStyle(stylepkg.WithBgcolor("blue")), colorpkg.SVGExportTheme, "background-color: #608ab1"},
		{"svg dim red", stylepkg.NewStyle(stylepkg.WithDim(true), stylepkg.WithColor("red")), colorpkg.SVGExportTheme, "color: #7a3f41; text-decoration-color: #7a3f41"},
		{"svg dim", stylepkg.NewStyle(stylepkg.WithDim(true)), colorpkg.SVGExportTheme, "color: #777877; text-decoration-color: #777877"},
		{"svg defaults", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), colorpkg.SVGExportTheme, "color: #c5c8c6; text-decoration-color: #c5c8c6; background-color: #292929"},
		{"svg reverse bright green on yellow", stylepkg.NewStyle(stylepkg.WithReverse(true), stylepkg.WithColor("bright_green"), stylepkg.WithBgcolor("yellow")), colorpkg.SVGExportTheme, "color: #d0b344; text-decoration-color: #d0b344; background-color: #00823d"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.GetHTMLStyle(tc.theme); got != tc.want {
				t.Fatalf("GetHTMLStyle() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStyleRepr(t *testing.T) {
	cases := []struct {
		name  string
		style stylepkg.Style
		want  string
	}{
		{"null", stylepkg.Style{}, "Style()"},
		{"red", stylepkg.NewStyle(stylepkg.WithColor("red")), "Style(color=Color('red', ColorType.STANDARD, number=1))"},
		{"hex bgcolor", stylepkg.NewStyle(stylepkg.WithBgcolor("#ff0000")), "Style(bgcolor=Color('#ff0000', ColorType.TRUECOLOR, triplet=ColorTriplet(red=255, green=0, blue=0)))"},
		{"bold red", stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red")), "Style(color=Color('red', ColorType.STANDARD, number=1), bold=True)"},
		{"explicit false", stylepkg.NewStyle(stylepkg.WithBold(false), stylepkg.WithDim(false), stylepkg.WithColor("red")), "Style(color=Color('red', ColorType.STANDARD, number=1), bold=False, dim=False)"},
		{"overline omitted upstream", stylepkg.NewStyle(stylepkg.WithOverline(true)), "Style()"},
		{"link", stylepkg.NewStyle(stylepkg.WithLink("http://x")), "Style(link='http://x')"},
		{"empty link", stylepkg.NewStyle(stylepkg.WithLink("")), "Style(link='')"},
		{"meta single", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"foo": "bar"})), "Style(meta={'foo': 'bar'})"},
		{"meta sorted", stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithMeta(map[string]any{"foo": "bar", "egg": "baz"})), "Style(bold=True, meta={'egg': 'baz', 'foo': 'bar'})"},
		{"meta empty", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})), "Style(meta={})"},
		{"default colors", stylepkg.NewStyle(stylepkg.WithColor("default"), stylepkg.WithBgcolor("default")), "Style(color=Color('default', ColorType.DEFAULT), bgcolor=Color('default', ColorType.DEFAULT))"},
		{"rgb color", stylepkg.NewStyle(stylepkg.WithColor("rgb(1,2,3)")), "Style(color=Color('rgb(1,2,3)', ColorType.TRUECOLOR, triplet=ColorTriplet(red=1, green=2, blue=3)))"},
		{
			"complex meta",
			stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"c": nil, "b": true, "a": 1, "d": 1.5, "e": []any{1, 2}, "f": map[string]any{"x": "y"}})),
			"Style(meta={'a': 1, 'b': True, 'c': None, 'd': 1.5, 'e': [1, 2], 'f': {'x': 'y'}})",
		},
		{
			"all attributes except overline",
			stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue"), stylepkg.WithBold(true), stylepkg.WithDim(true), stylepkg.WithItalic(true), stylepkg.WithUnderline(true), stylepkg.WithBlink(true), stylepkg.WithBlink2(true), stylepkg.WithReverse(true), stylepkg.WithConceal(true), stylepkg.WithStrike(true), stylepkg.WithUnderline2(true), stylepkg.WithFrame(true), stylepkg.WithEncircle(true), stylepkg.WithOverline(true), stylepkg.WithLink("http://x")),
			"Style(color=Color('red', ColorType.STANDARD, number=1), bgcolor=Color('blue', ColorType.STANDARD, number=4), bold=True, dim=True, italic=True, underline=True, blink=True, blink2=True, reverse=True, conceal=True, strike=True, underline2=True, frame=True, encircle=True, link='http://x')",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.Repr(); got != tc.want {
				t.Fatalf("Repr() = %q, want %q", got, tc.want)
			}
			if got := tc.style.GoString(); got != tc.want {
				t.Fatalf("GoString() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStyleEquality(t *testing.T) {
	redBold := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"))
	styleTestEqual(t, redBold, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red")))
	styleTestEqual(t, redBold, styleTestMustParse(t, "bold red"))
	if redBold.Equal(stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("green"))) {
		t.Error("bold red should not equal bold green")
	}
	if stylepkg.NewStyle().Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Error("null style should not equal bold style")
	}

	cases := []struct {
		name  string
		a, b  stylepkg.Style
		equal bool
	}{
		{"nulls", stylepkg.Style{}, stylepkg.NullStyle(), true},
		{"explicit false differs from unset", stylepkg.NewStyle(stylepkg.WithBold(false)), stylepkg.NewStyle(), false},
		{"false equals false", stylepkg.NewStyle(stylepkg.WithBold(false)), stylepkg.NewStyle(stylepkg.WithBold(false)), true},
		{"true differs from false", stylepkg.NewStyle(stylepkg.WithBold(true)), stylepkg.NewStyle(stylepkg.WithBold(false)), false},
		{"empty link differs from nil link", stylepkg.NewStyle(stylepkg.WithLink("")), stylepkg.NewStyle(), false},
		{"links equal", stylepkg.NewStyle(stylepkg.WithLink("a")), stylepkg.NewStyle(stylepkg.WithLink("a")), true},
		{"links differ", stylepkg.NewStyle(stylepkg.WithLink("a")), stylepkg.NewStyle(stylepkg.WithLink("b")), false},
		{"empty meta differs from nil meta", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})), stylepkg.NewStyle(), false},
		{"empty meta equals empty meta", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})), stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})), true},
		{"meta order ignored", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1, "b": 2})), stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"b": 2, "a": 1})), true},
		{"meta values differ", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1})), stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 2})), false},
		{"meta keys differ", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1})), stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"b": 1})), false},
		{"default color differs from nil", stylepkg.NewStyle(stylepkg.WithColor("default")), stylepkg.NewStyle(), false},
		{"red parsed forms equal", stylepkg.NewStyle(stylepkg.WithColor("RED")), stylepkg.NewStyle(stylepkg.WithColor("rgb(255,0,0)")), false},
		{"background differs", stylepkg.NewStyle(stylepkg.WithBgcolor("red")), stylepkg.NewStyle(stylepkg.WithBgcolor("blue")), false},
		{"link id ignored in equality", stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("same")), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("same")), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Equal(tc.b); got != tc.equal {
				t.Fatalf("Equal() = %v, want %v", got, tc.equal)
			}
			if got := tc.b.Equal(tc.a); got != tc.equal {
				t.Fatalf("symmetric Equal() = %v, want %v", got, tc.equal)
			}
			if tc.equal {
				if tc.a.Hash() != tc.b.Hash() {
					t.Errorf("equal styles have different hashes: %d != %d", tc.a.Hash(), tc.b.Hash())
				}
			}
		})
	}

	// Function meta values compare by function pointer.
	handler := func() {}
	withHandler1 := stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"@click": handler}))
	withHandler2 := stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"@click": handler}))
	styleTestEqual(t, withHandler1, withHandler2)
	otherHandler := func() {}
	if withHandler1.Equal(stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"@click": otherHandler}))) {
		t.Error("different function handlers should not compare equal")
	}
	if withHandler1.Hash() != withHandler2.Hash() {
		t.Error("equal handler styles should hash equally")
	}
}

func TestStyleHashDeterministic(t *testing.T) {
	a := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"), stylepkg.WithMeta(map[string]any{"a": 1, "b": "two"}), stylepkg.WithLink("http://x"))
	b := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"), stylepkg.WithMeta(map[string]any{"b": "two", "a": 1}), stylepkg.WithLink("http://x"))
	if a.Hash() != b.Hash() {
		t.Fatalf("equivalent styles hash differently: %d != %d", a.Hash(), b.Hash())
	}
	firstHash, secondHash := a.Hash(), a.Hash()
	if firstHash != secondHash {
		t.Fatal("hash is not deterministic")
	}
}

func TestStyleAdd(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithColor("red"))
		b := stylepkg.NewStyle(stylepkg.WithBold(true))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)))
		// operands unchanged
		styleTestEqual(t, a, stylepkg.NewStyle(stylepkg.WithColor("red")))
		styleTestEqual(t, b, stylepkg.NewStyle(stylepkg.WithBold(true)))
	})
	t.Run("other color overrides", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true))
		b := stylepkg.NewStyle(stylepkg.WithColor("blue"))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithColor("blue"), stylepkg.WithBold(true)))
	})
	t.Run("explicit false overrides true", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBold(true))
		b := stylepkg.NewStyle(stylepkg.WithBold(false))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithBold(false)))
	})
	t.Run("true overrides explicit false", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBold(false))
		b := stylepkg.NewStyle(stylepkg.WithBold(true))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithBold(true)))
	})
	t.Run("unset attribute inherits", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithItalic(true))
		b := stylepkg.NewStyle(stylepkg.WithItalic(false))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithItalic(false)))
	})
	t.Run("bgcolor override", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBgcolor("red"))
		b := stylepkg.NewStyle(stylepkg.WithBgcolor("blue"))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithBgcolor("blue")))
		bgOnly := stylepkg.NewStyle(stylepkg.WithBold(true))
		styleTestEqual(t, a.Add(&bgOnly), stylepkg.NewStyle(stylepkg.WithBgcolor("red"), stylepkg.WithBold(true)))
	})
	t.Run("links", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithLink("a"))
		b := stylepkg.NewStyle(stylepkg.WithLink("b"))
		styleTestEqual(t, a.Add(&b), stylepkg.NewStyle(stylepkg.WithLink("b")))
		empty := stylepkg.NewStyle(stylepkg.WithLink(""))
		styleTestEqual(t, a.Add(&empty), stylepkg.NewStyle(stylepkg.WithLink("a")))
		red := stylepkg.NewStyle(stylepkg.WithColor("red"))
		styleTestEqual(t, a.Add(&red), stylepkg.NewStyle(stylepkg.WithLink("a"), stylepkg.WithColor("red")))
		styleTestEqual(t, red.Add(&a), stylepkg.NewStyle(stylepkg.WithLink("a"), stylepkg.WithColor("red")))
	})
	t.Run("meta merge", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithMeta(map[string]any{"foo": "bar"}))
		b := stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"egg": "baz"}))
		got := a.Add(&b)
		if got.Meta["foo"] != "bar" || got.Meta["egg"] != "baz" {
			t.Fatalf("merged meta = %#v", got.Meta)
		}
		styleTestEqual(t, got, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithMeta(map[string]any{"foo": "bar", "egg": "baz"})))
		override := stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"foo": "other"}))
		got = a.Add(&override)
		if got.Meta["foo"] != "other" {
			t.Fatalf("meta override failed: %#v", got.Meta)
		}
	})
	t.Run("nil and null", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithColor("red"))
		styleTestEqual(t, a.Add(nil), a)
		styleTestEqual(t, a.Add(&stylepkg.Style{}), a)
		styleTestEqual(t, stylepkg.NullStyle().Add(&a), a)
		null := stylepkg.NullStyle().Add(nil)
		if !null.IsNull() {
			t.Error("null + nil should be null")
		}
	})
	t.Run("result is independent", func(t *testing.T) {
		a := stylepkg.NewStyle(stylepkg.WithBold(true))
		b := stylepkg.NewStyle(stylepkg.WithColor("red"))
		result := a.Add(&b)
		*result.Bold = false
		if !*a.Bold {
			t.Error("mutating combined style changed operand")
		}
		*result.Color = colorpkg.Color{Name: "mutated", Type: colorpkg.ColorTypeDefault, Number: -1}
		if a.Color != nil || b.Color.Name != "red" {
			t.Error("mutating combined color changed operand")
		}
	})
}

func TestStyleCombineAndChain(t *testing.T) {
	red := stylepkg.NewStyle(stylepkg.WithColor("red"))
	bold := stylepkg.NewStyle(stylepkg.WithBold(true))
	underline := stylepkg.NewStyle(stylepkg.WithUnderline(true))

	styleTestEqual(t, stylepkg.Combine(red, bold), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)))
	styleTestEqual(t, stylepkg.Chain(red, bold), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)))
	styleTestEqual(t, stylepkg.Combine(red, bold, underline), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true), stylepkg.WithUnderline(true)))
	styleTestEqual(t, stylepkg.Chain(red, bold, underline), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true), stylepkg.WithUnderline(true)))
	styleTestEqual(t, stylepkg.Combine(red), red)
	styleTestEqual(t, stylepkg.Chain(bold), bold)

	// Later styles win.
	styleTestEqual(t, stylepkg.Combine(stylepkg.NewStyle(stylepkg.WithBold(true)), stylepkg.NewStyle(stylepkg.WithBold(false))), stylepkg.NewStyle(stylepkg.WithBold(false)))

	// Links are combined too.
	combined := stylepkg.Combine(stylepkg.NewStyle(stylepkg.WithLink("a")), stylepkg.NewStyle(stylepkg.WithColor("red")))
	styleTestEqual(t, combined, stylepkg.NewStyle(stylepkg.WithLink("a"), stylepkg.WithColor("red")))

	if recovered := styleTestPanicValue(func() { stylepkg.Combine() }); recovered == nil {
		t.Error("Combine() with no styles should panic")
	}
	if recovered := styleTestPanicValue(func() { stylepkg.Chain() }); recovered == nil {
		t.Error("Chain() with no styles should panic")
	}
}

func TestStyleCopy(t *testing.T) {
	original := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("black"), stylepkg.WithItalic(true), stylepkg.WithLink("http://x"), stylepkg.WithMeta(map[string]any{"a": 1}))
	copied := original.Copy()
	styleTestEqual(t, copied, original)
	if copied.String() != original.String() {
		t.Fatalf("copy string = %q, want %q", copied.String(), original.String())
	}
	if copied.LinkID() != original.LinkID() {
		t.Fatalf("copy LinkID = %q, want %q", copied.LinkID(), original.LinkID())
	}
	if !reflect.DeepEqual(original, copied) {
		t.Fatal("copy should be DeepEqual to original")
	}
	// Mutating the copy must not change the original.
	*copied.Italic = false
	copied.Meta["a"] = 2
	*copied.Link = "other"
	if !*original.Italic || original.Meta["a"] != 1 || *original.Link != "http://x" {
		t.Error("mutating copy affected original")
	}
	if !stylepkg.NullStyle().Copy().IsNull() {
		t.Error("copy of null style should be null")
	}
	if !stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})).Copy().IsNull() {
		t.Error("copy of empty-meta style should be null")
	}
}

func TestStyleWithoutColor(t *testing.T) {
	style := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue"))
	colorless := style.WithoutColor()
	if colorless.Color != nil || colorless.Bgcolor != nil {
		t.Errorf("WithoutColor kept colors: %s", colorless.Repr())
	}
	if colorless.IsNull() {
		t.Error("without_color result with bold should not be null")
	}
	if colorless.Bold == nil || !*colorless.Bold {
		t.Error("WithoutColor lost bold attribute")
	}
	styleTestEqual(t, colorless, stylepkg.NewStyle(stylepkg.WithBold(true)))

	linkStyle := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("http://x"), stylepkg.WithMeta(map[string]any{"a": 1}))
	noColor := linkStyle.WithoutColor()
	if noColor.Color != nil || noColor.Bgcolor != nil || noColor.Meta != nil {
		t.Errorf("WithoutColor did not drop colors/meta: %s", noColor.Repr())
	}
	if noColor.Link == nil || *noColor.Link != "http://x" {
		t.Error("WithoutColor should preserve link")
	}
	if !stylepkg.NullStyle().WithoutColor().IsNull() {
		t.Error("null style without_color should be null")
	}
}

func TestStyleClearMetaAndLinks(t *testing.T) {
	style := styleTestMustParse(t, "bold red on black link https://example.org")
	withMeta := style.Add(&stylepkg.Style{Meta: map[string]any{"@click": "CLICK"}})
	if withMeta.Meta["@click"] != "CLICK" {
		t.Fatalf("meta = %#v", withMeta.Meta)
	}
	if withMeta.Link == nil || *withMeta.Link != "https://example.org" {
		t.Fatalf("link = %v", withMeta.Link)
	}
	if !styleTestMustParse(t, "bold").Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Fatal("unexpected parse result")
	}

	cleared := withMeta.ClearMetaAndLinks()
	if len(cleared.Meta) != 0 || cleared.Link != nil {
		t.Errorf("ClearMetaAndLinks kept link/meta: %s", cleared.Repr())
	}
	styleTestEqual(t, cleared, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red"), stylepkg.WithBgcolor("black")))
	if cleared.LinkID() != "" {
		t.Errorf("cleared LinkID = %q, want empty", cleared.LinkID())
	}
	if *cleared.Bold != true {
		t.Error("ClearMetaAndLinks lost bold")
	}
	if cleared.Italic != nil {
		t.Error("ClearMetaAndLinks set italic")
	}
	if !stylepkg.NullStyle().ClearMetaAndLinks().IsNull() {
		t.Error("null style cleared should be null")
	}
}

func TestStyleUpdateLink(t *testing.T) {
	style := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("http://a"), stylepkg.WithMeta(map[string]any{"x": 1}))
	updated := style.UpdateLink(styleTestStringPtr("http://b"))
	if updated.Link == nil || *updated.Link != "http://b" {
		t.Fatalf("UpdateLink link = %v", updated.Link)
	}
	if updated.Color == nil || updated.Color.Name != "red" || updated.Meta["x"] != 1 {
		t.Errorf("UpdateLink lost fields: %s", updated.Repr())
	}
	if style.Link == nil || *style.Link != "http://a" {
		t.Error("UpdateLink mutated original")
	}
	if updated.LinkID() == "" {
		t.Error("UpdateLink result with link should have link id")
	}

	removed := style.UpdateLink(nil)
	if removed.Link != nil {
		t.Errorf("UpdateLink(nil) link = %v", removed.Link)
	}
	styleTestEqual(t, removed, stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithMeta(map[string]any{"x": 1})))
	// Meta data still results in a deterministic link id (like Python, which
	// derives the id from meta data as well as the link).
	removedLinkID, secondRemovedLinkID := removed.LinkID(), removed.LinkID()
	if removedLinkID == "" || removedLinkID != secondRemovedLinkID {
		t.Errorf("LinkID after removing link while keeping meta = %q", removedLinkID)
	}

	noMeta := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("http://a"))
	plainRemoved := noMeta.UpdateLink(nil)
	if plainRemoved.Link != nil {
		t.Errorf("UpdateLink(nil) link = %v", plainRemoved.Link)
	}
	styleTestEqual(t, plainRemoved, stylepkg.NewStyle(stylepkg.WithColor("red")))
	if plainRemoved.LinkID() != "" {
		t.Errorf("LinkID after removing link = %q, should be empty", plainRemoved.LinkID())
	}

	empty := noMeta.UpdateLink(styleTestStringPtr(""))
	if empty.Link == nil || *empty.Link != "" {
		t.Errorf("UpdateLink(\"\") link = %v", empty.Link)
	}
	if empty.LinkID() != "" {
		t.Errorf("LinkID after empty link = %q, should be empty", empty.LinkID())
	}

	added := stylepkg.NullStyle().UpdateLink(styleTestStringPtr("http://new"))
	if added.Link == nil || *added.Link != "http://new" || added.IsNull() {
		t.Errorf("UpdateLink on null = %s", added.Repr())
	}
}

func TestStyleBackgroundHelpers(t *testing.T) {
	style := stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("yellow"), stylepkg.WithBgcolor("red"))
	bg := style.BackgroundStyle()
	styleTestEqual(t, bg, stylepkg.NewStyle(stylepkg.WithBgcolor("red")))
	if bg.Color != nil || bg.Bold != nil {
		t.Errorf("BackgroundStyle kept other fields: %s", bg.Repr())
	}
	nullBG := stylepkg.NewStyle(stylepkg.WithBold(true)).BackgroundStyle()
	if !nullBG.IsNull() {
		t.Error("BackgroundStyle without bgcolor should be null")
	}

	cases := []struct {
		name  string
		style stylepkg.Style
		want  bool
	}{
		{"nil bgcolor", stylepkg.NullStyle(), true},
		{"default bgcolor", stylepkg.NewStyle(stylepkg.WithBgcolor("default")), true},
		{"red bgcolor", stylepkg.NewStyle(stylepkg.WithBgcolor("red")), false},
		{"black bgcolor", stylepkg.NewStyle(stylepkg.WithBgcolor("#000000")), false},
		{"bold only", stylepkg.NewStyle(stylepkg.WithBold(true)), true},
	}
	for _, tc := range cases {
		if got := tc.style.TransparentBackground(); got != tc.want {
			t.Errorf("%s: TransparentBackground() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStyleIsNull(t *testing.T) {
	cases := []struct {
		name  string
		style stylepkg.Style
		want  bool
	}{
		{"zero", stylepkg.Style{}, true},
		{"new style", stylepkg.NewStyle(), true},
		{"null style", stylepkg.NullStyle(), true},
		{"bold true", stylepkg.NewStyle(stylepkg.WithBold(true)), false},
		{"bold false", stylepkg.NewStyle(stylepkg.WithBold(false)), false},
		{"color", stylepkg.NewStyle(stylepkg.WithColor("red")), false},
		{"bgcolor", stylepkg.NewStyle(stylepkg.WithBgcolor("red")), false},
		{"link", stylepkg.NewStyle(stylepkg.WithLink("http://x")), false},
		{"empty link", stylepkg.NewStyle(stylepkg.WithLink("")), true},
		{"meta", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1})), false},
		{"empty meta", stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{})), true},
		{"from meta nil", stylepkg.StyleFromMeta(nil), true},
		{"from meta empty", stylepkg.StyleFromMeta(map[string]any{}), true},
		{"from meta value", stylepkg.StyleFromMeta(map[string]any{"a": 1}), false},
		{"from color nil", stylepkg.StyleFromColor(nil, nil), true},
		{"from color", stylepkg.StyleFromColor("red", nil), false},
	}
	for _, tc := range cases {
		if got := tc.style.IsNull(); got != tc.want {
			t.Errorf("%s: IsNull() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStyleLinkID(t *testing.T) {
	digits := regexp.MustCompile(`^[0-9]+$`)
	for _, style := range []stylepkg.Style{stylepkg.NullStyle(), stylepkg.NewStyle(stylepkg.WithColor("red")), stylepkg.NewStyle(stylepkg.WithLink("")), stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{}))} {
		if got := style.LinkID(); got != "" {
			t.Errorf("%s: LinkID() = %q, want empty", style.Repr(), got)
		}
	}
	linked := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("https://example.org"))
	linkID := linked.LinkID()
	if len(linkID) <= 1 {
		t.Fatalf("LinkID() = %q, want length > 1", linkID)
	}
	if !digits.MatchString(linkID) {
		t.Fatalf("LinkID() = %q, want only digits (OSC 8 id regex)", linkID)
	}
	if again := linked.Copy().LinkID(); again != linkID {
		t.Errorf("Copy().LinkID() = %q, want deterministic %q", again, linkID)
	}
	if other := stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithLink("https://other.org")).LinkID(); other == linkID {
		t.Errorf("different links produced same LinkID %q", linkID)
	}
	// Parsing the same definition yields the same deterministic id.
	parsed := styleTestMustParse(t, "red link https://example.org")
	styleTestEqual(t, parsed, linked)
	if parsed.LinkID() != linkID {
		t.Errorf("parsed LinkID() = %q, want %q", parsed.LinkID(), linkID)
	}
	// Meta data without a link still yields a link id (Python behavior).
	metaStyle := stylepkg.StyleFromMeta(map[string]any{"foo": "bar"})
	if metaStyle.LinkID() == "" || !digits.MatchString(metaStyle.LinkID()) {
		t.Errorf("meta style LinkID() = %q, want non-empty digits", metaStyle.LinkID())
	}
	if stylepkg.StyleFromMeta(map[string]any{"foo": "bar"}).LinkID() != metaStyle.LinkID() {
		t.Error("meta LinkID is not deterministic")
	}
	if stylepkg.StyleFromMeta(map[string]any{"foo": "baz"}).LinkID() == metaStyle.LinkID() {
		t.Error("different meta produced same LinkID")
	}
	// Styles constructed as struct literals still get a deterministic id.
	literal := stylepkg.Style{Link: styleTestStringPtr("https://example.org")}
	if literal.LinkID() == "" || !digits.MatchString(literal.LinkID()) {
		t.Errorf("literal LinkID() = %q, want non-empty digits", literal.LinkID())
	}
	literalLinkID, secondLiteralLinkID := literal.LinkID(), literal.LinkID()
	if literalLinkID != secondLiteralLinkID {
		t.Error("literal LinkID is not deterministic")
	}
}

func TestStyleNormalize(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"BOLD Red", "bold red"},
		{"  Blah  ", "blah"},
		{"none", "none"},
		{"", "none"},
		{"red on blue", "red on blue"},
		{"not BOLD", "not bold"},
		{"not italic", "not italic"},
		{"RGB(1,2,3)", "rgb(1,2,3)"},
		{"  BOLD   red  ", "bold red"},
		{"rr", "rr"},
	}
	for _, tc := range cases {
		if got := stylepkg.NormalizeStyle(tc.input); got != tc.want {
			t.Errorf("NormalizeStyle(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestPickFirst(t *testing.T) {
	value, err := stylepkg.PickFirst(nil, "bold", "red")
	if err != nil || value != "bold" {
		t.Fatalf("PickFirst(nil, bold, red) = %v, %v", value, err)
	}
	style := stylepkg.NewStyle(stylepkg.WithBold(true))
	value, err = stylepkg.PickFirst(nil, style)
	if err != nil {
		t.Fatalf("PickFirst(nil, style) error: %v", err)
	}
	if picked, ok := value.(stylepkg.Style); !ok || !picked.Equal(style) {
		t.Fatalf("PickFirst(nil, style) = %v, want style", value)
	}
	var nilPtr *stylepkg.Style
	value, err = stylepkg.PickFirst(nil, nilPtr, "fallback")
	if err != nil || value != "fallback" {
		t.Fatalf("PickFirst should skip typed nil pointer, got %v, %v", value, err)
	}
	empty := ""
	value, err = stylepkg.PickFirst(empty, "second")
	if err != nil || value != "" {
		t.Fatalf("PickFirst should return empty string (non-None), got %v, %v", value, err)
	}
	if _, err := stylepkg.PickFirst(); err == nil {
		t.Fatal("PickFirst() should return an error")
	}
	if _, err := stylepkg.PickFirst(nil, nil); err == nil {
		t.Fatal("PickFirst(nil, nil) should return an error")
	}
}

func TestStyleConstructors(t *testing.T) {
	t.Run("StyleFromColor", func(t *testing.T) {
		red := colorpkg.ColorFromTriplet(colorpkg.ColorTriplet{Red: 1, Green: 2, Blue: 3})
		fromValue := stylepkg.StyleFromColor(red, nil)
		if fromValue.Color == nil || !reflect.DeepEqual(*fromValue.Color, red) {
			t.Errorf("StyleFromColor(Color) = %s", fromValue.Repr())
		}
		if fromValue.Bgcolor != nil {
			t.Error("StyleFromColor unexpected bgcolor")
		}
		if fromValue.IsNull() {
			t.Error("StyleFromColor with color should not be null")
		}
		if fromValue.LinkID() != "" {
			t.Error("StyleFromColor should not have a link id")
		}
		fromPointer := stylepkg.StyleFromColor(&red, nil)
		styleTestEqual(t, fromValue, fromPointer)
		fromString := stylepkg.StyleFromColor("red", "blue")
		styleTestEqual(t, fromString, stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBgcolor("blue")))
		if !stylepkg.StyleFromColor(nil, nil).IsNull() {
			t.Error("StyleFromColor(nil, nil) should be null")
		}
		var nilColor *colorpkg.Color
		if !stylepkg.StyleFromColor(nilColor, nilColor).IsNull() {
			t.Error("StyleFromColor(typed nil) should be null")
		}
		if got := stylepkg.StyleFromColor("default", nil); got.Color == nil || !got.Color.IsDefault() {
			t.Errorf("StyleFromColor(default) = %s", got.Repr())
		}
	})
	t.Run("StyleFromMeta", func(t *testing.T) {
		style := stylepkg.StyleFromMeta(map[string]any{"foo": "bar"})
		if style.Meta["foo"] != "bar" {
			t.Fatalf("Meta = %#v", style.Meta)
		}
		if style.Color != nil || style.Bold != nil {
			t.Errorf("StyleFromMeta should only set meta: %s", style.Repr())
		}
		if style.LinkID() == "" {
			t.Error("StyleFromMeta should produce a link id")
		}
		if style.IsNull() {
			t.Error("StyleFromMeta with data should not be null")
		}
		meta := map[string]any{"a": 1}
		style = stylepkg.StyleFromMeta(meta)
		meta["a"] = 2
		if style.Meta["a"] != 1 {
			t.Error("StyleFromMeta should copy meta")
		}
	})
	t.Run("StyleOn", func(t *testing.T) {
		meta := map[string]any{"foo": "bar"}
		style := stylepkg.StyleOn(meta, map[string]any{"click": "CLICK"})
		if style.Meta["foo"] != "bar" || style.Meta["@click"] != "CLICK" {
			t.Fatalf("StyleOn meta = %#v", style.Meta)
		}
		if _, ok := meta["@click"]; ok {
			t.Error("StyleOn should not mutate the caller's meta map")
		}
		combined := style.Add(&stylepkg.Style{Color: styleTestColorPtr("red")})
		if combined.Meta["foo"] != "bar" || combined.Meta["@click"] != "CLICK" {
			t.Errorf("combined meta = %#v", combined.Meta)
		}
		if combined.Color == nil || combined.Color.Name != "red" {
			t.Errorf("combined color = %v", combined.Color)
		}
		empty := stylepkg.StyleOn(nil, nil)
		if !empty.IsNull() || empty.Meta == nil {
			t.Errorf("StyleOn(nil, nil) = %s / %#v", empty.Repr(), empty.Meta)
		}
	})
	t.Run("WithColor variants", func(t *testing.T) {
		red := colorpkg.ColorFromTriplet(colorpkg.ColorTriplet{Red: 255, Green: 0, Blue: 0})
		styleTestEqual(t, stylepkg.NewStyle(stylepkg.WithColor(red)), stylepkg.NewStyle(stylepkg.WithColor("#ff0000")))
		styleTestEqual(t, stylepkg.NewStyle(stylepkg.WithColor(&red)), stylepkg.NewStyle(stylepkg.WithColor("#ff0000")))
		styleTestEqual(t, stylepkg.NewStyle(stylepkg.WithColor("red")), stylepkg.NewStyle(stylepkg.WithColor("RED")))
		var nilColor *colorpkg.Color
		if !stylepkg.NewStyle(stylepkg.WithColor(nilColor)).IsNull() {
			t.Error("WithColor(typed nil) should leave color unset")
		}
		if !stylepkg.NewStyle(stylepkg.WithColor(nil)).IsNull() {
			t.Error("WithColor(nil) should leave color unset")
		}
		if !stylepkg.NewStyle(stylepkg.WithBgcolor(nil)).IsNull() {
			t.Error("WithBgcolor(nil) should leave color unset")
		}
		// Color passed by value is copied.
		style := stylepkg.NewStyle(stylepkg.WithColor(red))
		red.Triplet.Red = 0
		if style.Color.Triplet.Red != 255 {
			t.Error("WithColor should copy the Color value")
		}
	})
	t.Run("WithColor panics", func(t *testing.T) {
		recovered := styleTestExpectPanic(t, "invalid color string", func() {
			stylepkg.NewStyle(stylepkg.WithColor("not-a-color"))
		})
		var colorErr *colorpkg.ColorParseError
		if !errors.As(styleTestErrorFromPanic(recovered), &colorErr) {
			t.Fatalf("panic value = %T, want *ColorParseError", recovered)
		}
		recovered = styleTestExpectPanic(t, "unsupported color type", func() {
			stylepkg.NewStyle(stylepkg.WithColor(42))
		})
		if _, ok := recovered.(string); !ok {
			t.Fatalf("panic value = %#v, want string explanation", recovered)
		}
		recovered = styleTestExpectPanic(t, "invalid bgcolor string", func() {
			stylepkg.NewStyle(stylepkg.WithBgcolor("bogus"))
		})
		if _, ok := recovered.(*colorpkg.ColorParseError); !ok {
			t.Fatalf("panic value = %T, want *ColorParseError", recovered)
		}
	})
	t.Run("WithMeta copies", func(t *testing.T) {
		meta := map[string]any{"a": 1}
		style := stylepkg.NewStyle(stylepkg.WithMeta(meta))
		meta["a"] = 2
		if style.Meta["a"] != 1 {
			t.Error("WithMeta should copy the map")
		}
	})
	t.Run("MustParseStyle", func(t *testing.T) {
		style := stylepkg.MustParseStyle("bold red")
		styleTestEqual(t, style, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red")))
		recovered := styleTestExpectPanic(t, "MustParseStyle invalid", func() {
			stylepkg.MustParseStyle("not monkey")
		})
		if _, ok := recovered.(*stylepkg.StyleSyntaxError); !ok {
			t.Fatalf("panic value = %T, want *StyleSyntaxError", recovered)
		}
	})
}

func styleTestErrorFromPanic(recovered any) error {
	if err, ok := recovered.(error); ok {
		return err
	}
	return nil
}

func styleTestColorPtr(value string) *colorpkg.Color {
	color, err := colorpkg.ParseColor(value)
	if err != nil {
		panic(err)
	}
	return &color
}

func TestStyleAttributesMap(t *testing.T) {
	if len(stylepkg.StyleAttributes) != 22 {
		t.Fatalf("len(StyleAttributes) = %d, want 22", len(stylepkg.StyleAttributes))
	}
	want := map[string]string{
		"dim": "dim", "d": "dim",
		"bold": "bold", "b": "bold",
		"italic": "italic", "i": "italic",
		"underline": "underline", "u": "underline",
		"blink": "blink", "blink2": "blink2",
		"reverse": "reverse", "r": "reverse",
		"conceal": "conceal", "c": "conceal",
		"strike": "strike", "s": "strike",
		"underline2": "underline2", "uu": "underline2",
		"frame": "frame", "encircle": "encircle",
		"overline": "overline", "o": "overline",
	}
	if !reflect.DeepEqual(stylepkg.StyleAttributes, want) {
		t.Errorf("StyleAttributes = %#v, want %#v", stylepkg.StyleAttributes, want)
	}
	known := make(map[string]bool)
	for _, name := range stylepkg.StyleAttributeNames {
		known[name] = true
	}
	for alias, canonical := range stylepkg.StyleAttributes {
		if !known[canonical] {
			t.Errorf("alias %q maps to unknown attribute %q", alias, canonical)
		}
	}
}

func TestStyleStack(t *testing.T) {
	stack := stylepkg.NewStyleStack(stylepkg.NewStyle(stylepkg.WithColor("red")))
	styleTestEqual(t, stack.Current(), stylepkg.NewStyle(stylepkg.WithColor("red")))
	wantRepr := "<stylestack [Style(color=Color('red', ColorType.STANDARD, number=1))]>"
	if got := stack.String(); got != wantRepr {
		t.Fatalf("stack String() = %q, want %q", got, wantRepr)
	}
	if got := stack.Repr(); got != wantRepr {
		t.Fatalf("stack Repr() = %q, want %q", got, wantRepr)
	}

	stack.Push(stylepkg.NewStyle(stylepkg.WithBold(true)))
	styleTestEqual(t, stack.Current(), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)))
	wantRepr = "<stylestack [Style(color=Color('red', ColorType.STANDARD, number=1)), Style(color=Color('red', ColorType.STANDARD, number=1), bold=True)]>"
	if got := stack.String(); got != wantRepr {
		t.Fatalf("stack after push = %q, want %q", got, wantRepr)
	}

	stack.Push(stylepkg.NewStyle(stylepkg.WithBold(false), stylepkg.WithItalic(true)))
	styleTestEqual(t, stack.Current(), stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(false), stylepkg.WithItalic(true)))

	popped, err := stack.Pop()
	if err != nil {
		t.Fatalf("Pop() error: %v", err)
	}
	styleTestEqual(t, popped, stylepkg.NewStyle(stylepkg.WithColor("red"), stylepkg.WithBold(true)))
	styleTestEqual(t, stack.Current(), popped)

	popped, err = stack.Pop()
	if err != nil {
		t.Fatalf("second Pop() error: %v", err)
	}
	styleTestEqual(t, popped, stylepkg.NewStyle(stylepkg.WithColor("red")))
	styleTestEqual(t, stack.Current(), stylepkg.NewStyle(stylepkg.WithColor("red")))

	// Popping the default style fails and leaves the stack untouched.
	_, err = stack.Pop()
	if err == nil {
		t.Fatal("Pop() on default style should return an error")
	}
	var stackErr *stylepkg.StyleStackError
	if !errors.As(err, &stackErr) {
		t.Fatalf("Pop() error type = %T, want *StyleStackError", err)
	}
	if stackErr.Message != "list index out of range" {
		t.Errorf("Pop() error message = %q", stackErr.Message)
	}
	styleTestEqual(t, stack.Current(), stylepkg.NewStyle(stylepkg.WithColor("red")))

	// Pushing a linked style preserves the link and its id.
	linkStack := stylepkg.NewStyleStack(stylepkg.NullStyle())
	linkStack.Push(stylepkg.NewStyle(stylepkg.WithLink("http://x")))
	if linkStack.Current().Link == nil || *linkStack.Current().Link != "http://x" {
		t.Fatalf("link stack current = %s", linkStack.Current().Repr())
	}
	linkStack.Push(stylepkg.NewStyle(stylepkg.WithBold(true)))
	if linkStack.Current().Link == nil || linkStack.Current().LinkID() == "" {
		t.Fatalf("link lost after push: %s", linkStack.Current().Repr())
	}

	// A zero-value stack should be safe.
	var zeroStack stylepkg.StyleStack
	if !zeroStack.Current().IsNull() {
		t.Error("zero stack current should be null")
	}
	if _, err := zeroStack.Pop(); err == nil {
		t.Error("zero stack Pop should return an error")
	}
	if recovered := styleTestPanicValue(func() { zeroStack.Push(stylepkg.NewStyle(stylepkg.WithBold(true))) }); recovered != nil {
		t.Errorf("zero stack Push panicked: %v", recovered)
	}
}

const styleOracleDefaultStyles = `none|none|
reset|not bold not dim not italic not underline not blink not blink2 not reverse not conceal not strike default on default|39;49
dim|dim|2
bright|not dim|
bold|bold|1
strong|bold|1
code|bold reverse|1;7
italic|italic|3
emphasize|italic|3
underline|underline|4
blink|blink|5
blink2|blink2|6
reverse|reverse|7
strike|strike|9
black|black|30
red|red|31
green|green|32
yellow|yellow|33
magenta|magenta|35
cyan|cyan|36
white|white|37
inspect.attr|italic yellow|3;33
inspect.attr.dunder|dim italic yellow|2;3;33
inspect.callable|bold red|1;31
inspect.async_def|italic bright_cyan|3;96
inspect.def|italic bright_cyan|3;96
inspect.class|italic bright_cyan|3;96
inspect.error|bold red|1;31
inspect.equals|none|
inspect.help|cyan|36
inspect.doc|dim|2
inspect.value.border|green|32
live.ellipsis|bold red|1;31
layout.tree.row|not dim red|31
layout.tree.column|not dim blue|34
logging.keyword|bold yellow|1;33
logging.level.notset|dim|2
logging.level.debug|green|32
logging.level.info|blue|34
logging.level.warning|yellow|33
logging.level.error|bold red|1;31
logging.level.critical|bold reverse red|1;7;31
log.level|none|
log.time|dim cyan|2;36
log.message|none|
log.path|dim|2
repr.ellipsis|yellow|33
repr.indent|dim green|2;32
repr.error|bold red|1;31
repr.str|not bold not italic green|32
repr.brace|bold|1
repr.comma|bold|1
repr.ipv4|bold bright_green|1;92
repr.ipv6|bold bright_green|1;92
repr.eui48|bold bright_green|1;92
repr.eui64|bold bright_green|1;92
repr.tag_start|bold|1
repr.tag_name|bold bright_magenta|1;95
repr.tag_contents|default|39
repr.tag_end|bold|1
repr.attrib_name|not italic yellow|33
repr.attrib_equal|bold|1
repr.attrib_value|not italic magenta|35
repr.number|bold not italic cyan|1;36
repr.number_complex|bold not italic cyan|1;36
repr.bool_true|italic bright_green|3;92
repr.bool_false|italic bright_red|3;91
repr.none|italic magenta|3;35
repr.url|not bold not italic underline bright_blue|4;94
repr.uuid|not bold bright_yellow|93
repr.call|bold magenta|1;35
repr.path|magenta|35
repr.filename|bright_magenta|95
rule.line|bright_green|92
rule.text|none|
json.brace|bold|1
json.bool_true|italic bright_green|3;92
json.bool_false|italic bright_red|3;91
json.null|italic magenta|3;35
json.number|bold not italic cyan|1;36
json.str|not bold not italic green|32
json.key|bold blue|1;34
prompt|none|
prompt.choices|bold magenta|1;35
prompt.default|bold cyan|1;36
prompt.invalid|red|31
prompt.invalid.choice|red|31
pretty|none|
scope.border|blue|34
scope.key|italic yellow|3;33
scope.key.special|dim italic yellow|2;3;33
scope.equals|red|31
table.header|bold|1
table.footer|bold|1
table.cell|none|
table.title|italic|3
table.caption|dim italic|2;3
traceback.error|italic red|3;31
traceback.border.syntax_error|bright_red|91
traceback.border|red|31
traceback.text|none|
traceback.title|bold red|1;31
traceback.exc_type|bold bright_red|1;91
traceback.exc_value|none|
traceback.offset|bold bright_red|1;91
traceback.error_range|bold underline|1;4
traceback.note|bold green|1;32
traceback.group.border|magenta|35
bar.back|grey23|38;5;237
bar.complete|rgb(249,38,114)|38;2;249;38;114
bar.finished|rgb(114,156,31)|38;2;114;156;31
bar.pulse|rgb(249,38,114)|38;2;249;38;114
progress.description|none|
progress.filesize|green|32
progress.filesize.total|green|32
progress.download|green|32
progress.elapsed|yellow|33
progress.percentage|magenta|35
progress.remaining|cyan|36
progress.data.speed|red|31
progress.spinner|green|32
status.spinner|green|32
tree|none|
tree.line|none|
markdown.paragraph|none|
markdown.text|none|
markdown.em|italic|3
markdown.emph|italic|3
markdown.strong|bold|1
markdown.code|bold cyan on black|1;36;40
markdown.code_block|cyan on black|36;40
markdown.block_quote|magenta|35
markdown.list|cyan|36
markdown.item|none|
markdown.item.bullet|bold|1
markdown.item.number|cyan|36
markdown.hr|dim|2
markdown.h1.border|none|
markdown.h1|bold underline|1;4
markdown.h2|underline magenta|4;35
markdown.h3|bold magenta|1;35
markdown.h4|italic magenta|3;35
markdown.h5|italic|3
markdown.h6|dim|2
markdown.h7|dim italic|2;3
markdown.link|bright_blue|94
markdown.link_url|underline blue|4;34
markdown.s|strike|9
markdown.table.border|cyan|36
markdown.table.header|not bold cyan|36
markdown.kbd|bold bright_yellow|1;93
iso8601.date|blue|34
iso8601.time|magenta|35
iso8601.timezone|yellow|33`

func TestDefaultStylesMatchPythonOracle(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(styleOracleDefaultStyles), "\n")
	if len(lines) != 154 {
		t.Fatalf("oracle has %d lines, want 154", len(lines))
	}
	if len(stylepkg.DefaultStyles) != len(lines) {
		t.Fatalf("len(DefaultStyles) = %d, want %d", len(stylepkg.DefaultStyles), len(lines))
	}
	seen := make(map[string]bool, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			t.Fatalf("bad oracle line: %q", line)
		}
		name, wantString, wantANSI := parts[0], parts[1], parts[2]
		seen[name] = true
		style, ok := stylepkg.DefaultStyles[name]
		if !ok {
			t.Errorf("DefaultStyles missing entry %q", name)
			continue
		}
		if got := style.String(); got != wantString {
			t.Errorf("DefaultStyles[%q].String() = %q, want %q", name, got, wantString)
		}
		if got := style.GetAnsiCodes(colorpkg.ColorSystemTruecolor); got != wantANSI {
			t.Errorf("DefaultStyles[%q].GetAnsiCodes() = %q, want %q", name, got, wantANSI)
		}
		// Every default style except the "reset" style is built from
		// attributes and/or colors only; none should be empty unless the
		// Python style definition was empty.
		if wantString == "none" && !style.IsNull() {
			t.Errorf("DefaultStyles[%q] should be null", name)
		}
	}
	for name := range stylepkg.DefaultStyles {
		if !seen[name] {
			t.Errorf("DefaultStyles has unexpected entry %q", name)
		}
	}
	if len(stylepkg.DEFAULT_STYLES) != len(stylepkg.DefaultStyles) {
		t.Errorf("DEFAULT_STYLES alias has different length")
	}
	if !stylepkg.DEFAULT_STYLES["red"].Equal(stylepkg.DefaultStyles["red"]) {
		t.Error("DEFAULT_STYLES alias does not match DefaultStyles")
	}
}

func TestThemeNew(t *testing.T) {
	t.Run("inherit default", func(t *testing.T) {
		theme := stylepkg.NewTheme(nil)
		if len(theme.Styles) != len(stylepkg.DefaultStyles) {
			t.Fatalf("len(theme.Styles) = %d, want %d", len(theme.Styles), len(stylepkg.DefaultStyles))
		}
		if !theme.Styles["dim"].Equal(stylepkg.NewStyle(stylepkg.WithDim(true))) {
			t.Errorf("theme dim = %s", theme.Styles["dim"].Repr())
		}
		// The map is copied: changing the theme must not touch DefaultStyles.
		theme.Styles["red"] = stylepkg.NewStyle(stylepkg.WithBold(true))
		if !stylepkg.DefaultStyles["red"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Error("modifying theme styles mutated DefaultStyles")
		}
	})
	t.Run("inherit true explicit", func(t *testing.T) {
		theme := stylepkg.NewTheme(map[string]string{"warning": "red"}, true)
		if !theme.Styles["warning"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Errorf("warning = %s", theme.Styles["warning"].Repr())
		}
		if _, ok := theme.Styles["dim"]; !ok {
			t.Error("inherited dim style missing")
		}
	})
	t.Run("no inherit", func(t *testing.T) {
		theme := stylepkg.NewTheme(map[string]string{"warning": "red"}, false)
		if len(theme.Styles) != 1 {
			t.Fatalf("len(theme.Styles) = %d, want 1", len(theme.Styles))
		}
		if !theme.Styles["warning"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Errorf("warning = %s", theme.Styles["warning"].Repr())
		}
	})
	t.Run("nil styles no inherit", func(t *testing.T) {
		theme := stylepkg.NewTheme(nil, false)
		if theme.Styles == nil || len(theme.Styles) != 0 {
			t.Fatalf("styles = %#v, want empty non-nil map", theme.Styles)
		}
	})
	t.Run("accepted style map types", func(t *testing.T) {
		warning := stylepkg.MustParseStyle("bold yellow")
		theme := stylepkg.NewTheme(map[string]stylepkg.Style{"warning": warning, "x": stylepkg.NewStyle(stylepkg.WithBold(true))}, false)
		if !theme.Styles["warning"].Equal(warning) {
			t.Errorf("warning = %s", theme.Styles["warning"].Repr())
		}
		if !theme.Styles["x"].Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
			t.Errorf("x = %s", theme.Styles["x"].Repr())
		}

		pointerStyle := stylepkg.MustParseStyle("red")
		theme = stylepkg.NewTheme(map[string]*stylepkg.Style{"warning": &pointerStyle}, false)
		if !theme.Styles["warning"].Equal(pointerStyle) {
			t.Errorf("pointer style = %s", theme.Styles["warning"].Repr())
		}

		theme = stylepkg.NewTheme(map[string]any{"a": "italic", "b": stylepkg.MustParseStyle("underline")}, false)
		if !theme.Styles["a"].Equal(stylepkg.NewStyle(stylepkg.WithItalic(true))) || !theme.Styles["b"].Equal(stylepkg.NewStyle(stylepkg.WithUnderline(true))) {
			t.Errorf("any map styles = %#v", theme.Styles)
		}

		source := stylepkg.NewTheme(map[string]stylepkg.Style{"a": stylepkg.NewStyle(stylepkg.WithBold(true))}, false)
		theme = stylepkg.NewTheme(source, false)
		if !theme.Styles["a"].Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
			t.Errorf("Theme value styles = %#v", theme.Styles)
		}
		theme = stylepkg.NewTheme(source, true)
		if _, ok := theme.Styles["dim"]; !ok {
			t.Error("inherit with Theme value did not include default styles")
		}
	})
	t.Run("invalid styles panic", func(t *testing.T) {
		recovered := styleTestExpectPanic(t, "bad string style", func() {
			stylepkg.NewTheme(map[string]string{"bad": "not monkey"}, false)
		})
		if _, ok := recovered.(*stylepkg.StyleSyntaxError); !ok {
			t.Fatalf("panic value = %T, want *StyleSyntaxError", recovered)
		}
		recovered = styleTestExpectPanic(t, "bad any style", func() {
			stylepkg.NewTheme(map[string]any{"bad": 123}, false)
		})
		if _, ok := recovered.(string); !ok {
			t.Fatalf("panic value = %#v, want string", recovered)
		}
		recovered = styleTestExpectPanic(t, "unsupported type", func() {
			stylepkg.NewTheme(42, false)
		})
		if _, ok := recovered.(string); !ok {
			t.Fatalf("panic value = %#v, want string", recovered)
		}
		recovered = styleTestExpectPanic(t, "nil style pointer", func() {
			stylepkg.NewTheme(map[string]*stylepkg.Style{"nil": nil}, false)
		})
		if _, ok := recovered.(error); !ok {
			t.Fatalf("panic value = %#v, want error", recovered)
		}
	})
}

func TestThemeConfig(t *testing.T) {
	theme := stylepkg.NewTheme(map[string]string{"warning": "red", "b": "bold"}, false)
	want := "[styles]\nb = bold\nwarning = red"
	if got := theme.Config(); got != want {
		t.Fatalf("Config() = %q, want %q", got, want)
	}
	if got := stylepkg.NewTheme(nil, false).Config(); got != "[styles]\n" {
		t.Fatalf("empty Config() = %q, want %q", got, "[styles]\n")
	}

	defaultTheme := stylepkg.NewTheme(nil)
	config := defaultTheme.Config()
	if !strings.HasPrefix(config, "[styles]\nbar.back = grey23\nbar.complete = rgb(249,38,114)\n") {
		t.Errorf("default theme config does not start with sorted entries: %q", config[:80])
	}
	withWarning := stylepkg.NewTheme(map[string]string{"warning": "red"}, true)
	if !strings.Contains(withWarning.Config(), "warning = red\n") {
		t.Error("theme config should contain warning = red followed by newline")
	}

	// Round trip the complete default theme through Config and ThemeFromString.
	loaded, err := stylepkg.ThemeFromString(config)
	if err != nil {
		t.Fatalf("ThemeFromString(config) error: %v", err)
	}
	if len(loaded.Styles) != len(defaultTheme.Styles) {
		t.Fatalf("round-tripped theme has %d styles, want %d", len(loaded.Styles), len(defaultTheme.Styles))
	}
	for name, style := range defaultTheme.Styles {
		got, ok := loaded.Styles[name]
		if !ok {
			t.Errorf("round-tripped theme missing %q", name)
			continue
		}
		if !got.Equal(style) {
			t.Errorf("round-tripped style %q = %s, want %s", name, got.Repr(), style.Repr())
		}
	}
}

func TestThemeFromFile(t *testing.T) {
	t.Run("read and from string", func(t *testing.T) {
		theme := stylepkg.NewTheme(map[string]string{"warning": "red"}, true)
		config := theme.Config()

		loaded, err := stylepkg.ThemeFromFile(strings.NewReader(config), "theme.cfg")
		if err != nil {
			t.Fatalf("ThemeFromFile error: %v", err)
		}
		if len(loaded.Styles) != len(theme.Styles) {
			t.Fatalf("loaded %d styles, want %d", len(loaded.Styles), len(theme.Styles))
		}
		if !loaded.Styles["warning"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Errorf("warning = %s", loaded.Styles["warning"].Repr())
		}

		dir := t.TempDir()
		path := filepath.Join(dir, "theme.cfg")
		if writeErr := os.WriteFile(path, []byte(config), 0o644); writeErr != nil {
			t.Fatalf("WriteFile error: %v", writeErr)
		}
		fromPath, err := stylepkg.ThemeRead(path)
		if err != nil {
			t.Fatalf("ThemeRead error: %v", err)
		}
		if len(fromPath.Styles) != len(theme.Styles) {
			t.Fatalf("ThemeRead loaded %d styles, want %d", len(fromPath.Styles), len(theme.Styles))
		}
		if !fromPath.Styles["warning"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Errorf("ThemeRead warning = %s", fromPath.Styles["warning"].Repr())
		}
		if _, err := stylepkg.ThemeRead(filepath.Join(dir, "missing.cfg")); err == nil {
			t.Error("ThemeRead missing file should return an error")
		}
	})
	t.Run("inherit false", func(t *testing.T) {
		theme, err := stylepkg.ThemeFromString("[styles]\nwarning = red\n", false)
		if err != nil {
			t.Fatalf("ThemeFromString error: %v", err)
		}
		if len(theme.Styles) != 1 {
			t.Fatalf("len(styles) = %d, want 1", len(theme.Styles))
		}
		if !theme.Styles["warning"].Equal(stylepkg.NewStyle(stylepkg.WithColor("red"))) {
			t.Errorf("warning = %s", theme.Styles["warning"].Repr())
		}
	})
	t.Run("nil reader", func(t *testing.T) {
		if _, err := stylepkg.ThemeFromFile(nil, "x"); err == nil {
			t.Error("ThemeFromFile(nil) should return an error")
		}
	})
}

func TestThemeConfigParser(t *testing.T) {
	success := []struct {
		name   string
		config string
		want   map[string]string
	}{
		{"lowercase option names", "[styles]\nWARNING = red\n", map[string]string{"warning": "red"}},
		{"uppercase color value", "[styles]\nwarning = RED\n", map[string]string{"warning": "red"}},
		{"multiline value", "[styles]\nwarning = bold\n  red\n", map[string]string{"warning": "bold red"}},
		{"colon delimiter", "[styles]\nwarning: red\n", map[string]string{"warning": "red"}},
		{"indented option with continuation", "[styles]\n  warning = bold\n    red\n", map[string]string{"warning": "bold red"}},
		{"comments ignored", "# header comment\n; another comment\n[styles]\n# inside\nwarning = red\n", map[string]string{"warning": "red"}},
		{"default section inherited", "[DEFAULT]\nfoo = red\n[styles]\nwarning = blue\n", map[string]string{"foo": "red", "warning": "blue"}},
		{"default section interpolation", "[DEFAULT]\nfoo = red\n[styles]\nwarning = %(foo)s bold\n", map[string]string{"foo": "red", "warning": "red bold"}},
		{"interpolation in section", "[styles]\nbase = red\nwarning = %(base)s bold\n", map[string]string{"base": "red", "warning": "red bold"}},
		{"interpolation key case insensitive", "[styles]\nBase = red\nwarning = %(BASE)s\n", map[string]string{"base": "red", "warning": "red"}},
		{"section override default", "[DEFAULT]\nfoo = red\n[styles]\nfoo = blue\n", map[string]string{"foo": "blue"}},
		{"empty styles section", "[styles]\n\n", map[string]string{}},
		{"crlf line endings", "[styles]\r\nwarning = red\r\n", map[string]string{"warning": "red"}},
		{"blank value", "[styles]\nwarning =\n", map[string]string{"warning": ""}},
		{"duplicate keys in different sections ok", "[other]\nwarning = blue\n[styles]\nwarning = red\n", map[string]string{"warning": "red"}},
	}
	for _, tc := range success {
		t.Run(tc.name, func(t *testing.T) {
			theme, err := stylepkg.ThemeFromString(tc.config, false)
			if err != nil {
				t.Fatalf("ThemeFromString error: %v", err)
			}
			if len(theme.Styles) != len(tc.want) {
				t.Fatalf("got styles %v, want %v", theme.Styles, tc.want)
			}
			for name, definition := range tc.want {
				got, ok := theme.Styles[name]
				if !ok {
					t.Errorf("missing style %q", name)
					continue
				}
				want, err := stylepkg.ParseStyle(definition)
				if err != nil {
					t.Fatalf("test setup: ParseStyle(%q): %v", definition, err)
				}
				if !got.Equal(want) {
					t.Errorf("style %q = %s, want %s", name, got.Repr(), want.Repr())
				}
			}
		})
	}

	errorCases := []struct {
		name   string
		config string
		kind   string
	}{
		{"duplicate option", "[styles]\nwarning = blue\nwarning = red\n", "DuplicateOptionError"},
		{"duplicate section", "[styles]\nwarning = bold red\n[styles]\nx = blue\n", "DuplicateSectionError"},
		{"missing section header", "warning = red\n", "MissingSectionHeaderError"},
		{"missing styles section", "[other]\nwarning = red\n", "NoSectionError"},
		{"bad interpolation", "[styles]\nwarning = 100% red\n", "InterpolationSyntaxError"},
		{"missing interpolation key", "[styles]\nwarning = %(missing)s\n", "InterpolationMissingOptionError"},
		{"bad interpolation reference", "[styles]\nwarning = %(foo)x\n", "InterpolationSyntaxError"},
		{"no delimiter", "[styles]\nwarning red\n", "ParsingError"},
		{"duplicate default option", "[DEFAULT]\na = red\na = blue\n[styles]\nx = red\n", "DuplicateOptionError"},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := stylepkg.ThemeFromString(tc.config, false)
			if err == nil {
				t.Fatalf("ThemeFromString(%q) expected error", tc.config)
			}
			var configErr *stylepkg.ThemeConfigError
			if !errors.As(err, &configErr) {
				t.Fatalf("error type = %T, want *ThemeConfigError (%v)", err, err)
			}
			if configErr.Kind != tc.kind {
				t.Errorf("error kind = %q, want %q (message: %s)", configErr.Kind, tc.kind, configErr.Message)
			}
		})
	}

	t.Run("invalid style in file returns StyleSyntaxError", func(t *testing.T) {
		_, err := stylepkg.ThemeFromString("[styles]\nwarning = not monkey\n", false)
		var syntaxError *stylepkg.StyleSyntaxError
		if !errors.As(err, &syntaxError) {
			t.Fatalf("error = %v (%T), want *StyleSyntaxError", err, err)
		}
	})
	t.Run("semantic error messages match configparser", func(t *testing.T) {
		_, err := stylepkg.ThemeFromString("[styles]\nwarning = 100% red\n", false)
		if err == nil || err.Error() != "'%' must be followed by '%' or '(', found: '% red'" {
			t.Fatalf("interpolation error = %v", err)
		}
		_, err = stylepkg.ThemeFromString("[other]\nx = red\n", false)
		if err == nil || err.Error() != "No section: 'styles'" {
			t.Fatalf("no section error = %v", err)
		}
	})
	t.Run("source appears in errors", func(t *testing.T) {
		_, err := stylepkg.ThemeFromFile(strings.NewReader("[other]\nx = red\n"), "mytheme.cfg")
		if err == nil {
			t.Fatal("expected error")
		}
		_, err = stylepkg.ThemeFromFile(strings.NewReader("bad line\n"), "mytheme.cfg")
		if err == nil || !strings.Contains(err.Error(), "mytheme.cfg") {
			t.Fatalf("error should include source: %v", err)
		}
		_, err = stylepkg.ThemeFromString("[styles]\na = red\na = blue\n", false)
		if err == nil || !strings.Contains(err.Error(), "<string>") {
			t.Fatalf("error should include default source: %v", err)
		}
	})
	t.Run("interpolation helper", func(t *testing.T) {
		resolved, err := stylepkg.ThemeInterpolate("100%% and %(x)s", map[string]string{"x": "yes"}, 0)
		if err != nil || resolved != "100% and yes" {
			t.Fatalf("themeInterpolate = %q, %v", resolved, err)
		}
		resolved, err = stylepkg.ThemeInterpolate("%(a)s", map[string]string{"a": "%(b)s", "b": "done"}, 0)
		if err != nil || resolved != "done" {
			t.Fatalf("nested themeInterpolate = %q, %v", resolved, err)
		}
		if _, err := stylepkg.ThemeInterpolate("no percent", nil, 0); err != nil {
			t.Fatalf("themeInterpolate without percent error: %v", err)
		}
		if _, err := stylepkg.ThemeInterpolate("%(a)s", map[string]string{"a": "x"}, stylepkg.ThemeMaxInterpolationDepth+1); err == nil {
			t.Fatal("expected interpolation depth error")
		}
	})
}

func TestThemeStack(t *testing.T) {
	theme := stylepkg.NewTheme(map[string]string{"warning": "red"}, false)
	stack := stylepkg.NewThemeStack(theme)
	if stack.Depth() != 1 {
		t.Fatalf("Depth() = %d, want 1", stack.Depth())
	}
	got, ok := stack.Get("warning")
	if !ok || !got.Equal(stylepkg.MustParseStyle("red")) {
		t.Fatalf("Get(warning) = %s, %v", got.Repr(), ok)
	}
	if _, ok := stack.Get("missing"); ok {
		t.Error("Get(missing) should not be found")
	}
	if stack.Lookup("missing") != nil {
		t.Error("Lookup(missing) should be nil")
	}
	if lookup := stack.Lookup("warning"); lookup == nil || !lookup.Equal(stylepkg.MustParseStyle("red")) {
		t.Errorf("Lookup(warning) = %v", lookup)
	}
	if stack.Current() == nil {
		t.Error("Current() should return top styles")
	}

	newTheme := stylepkg.NewTheme(map[string]string{"warning": "bold yellow", "extra": "blue"}, false)
	stack.PushTheme(newTheme)
	if stack.Depth() != 2 {
		t.Fatalf("Depth() after push = %d, want 2", stack.Depth())
	}
	got, _ = stack.Get("warning")
	if !got.Equal(stylepkg.MustParseStyle("bold yellow")) {
		t.Errorf("Get(warning) after push = %s", got.Repr())
	}
	got, _ = stack.Get("extra")
	if !got.Equal(stylepkg.MustParseStyle("blue")) {
		t.Errorf("Get(extra) after push = %s", got.Repr())
	}
	if _, ok := stack.Get("dim"); ok {
		t.Error("inherit=false push should not include default styles")
	}

	if err := stack.PopTheme(); err != nil {
		t.Fatalf("PopTheme error: %v", err)
	}
	got, _ = stack.Get("warning")
	if !got.Equal(stylepkg.MustParseStyle("red")) {
		t.Errorf("Get(warning) after pop = %s", got.Repr())
	}
	if _, ok := stack.Get("extra"); ok {
		t.Error("extra should be gone after pop")
	}
	if err := stack.PopTheme(); err == nil {
		t.Fatal("PopTheme on base should return an error")
	} else {
		var stackErr *stylepkg.ThemeStackError
		if !errors.As(err, &stackErr) {
			t.Fatalf("PopTheme error type = %T, want *ThemeStackError", err)
		}
		if err.Error() != "Unable to pop base theme" {
			t.Errorf("PopTheme error = %q", err.Error())
		}
	}
	if stack.Depth() != 1 {
		t.Errorf("Depth() after failed pop = %d, want 1", stack.Depth())
	}

	t.Run("inherit true keeps current styles", func(t *testing.T) {
		base := stylepkg.NewTheme(map[string]string{"a": "red", "b": "red"}, false)
		s := stylepkg.NewThemeStack(base)
		s.PushTheme(stylepkg.NewTheme(map[string]string{"b": "blue", "c": "green"}, false), true)
		bValue, _ := s.Get("b")
		cValue, okC := s.Get("c")
		aValue, okA := s.Get("a")
		if !okA || !aValue.Equal(stylepkg.MustParseStyle("red")) {
			t.Errorf("a = %s, %v", aValue.Repr(), okA)
		}
		if !bValue.Equal(stylepkg.MustParseStyle("blue")) {
			t.Errorf("b = %s", bValue.Repr())
		}
		if !okC || !cValue.Equal(stylepkg.MustParseStyle("green")) {
			t.Errorf("c = %s, %v", cValue.Repr(), okC)
		}
	})

	t.Run("inherit false replaces", func(t *testing.T) {
		s := stylepkg.NewThemeStack(stylepkg.NewTheme(map[string]string{"a": "red"}, false))
		s.PushTheme(stylepkg.NewTheme(map[string]string{"b": "blue"}, false), false)
		if _, ok := s.Get("a"); ok {
			t.Error("a should not be inherited")
		}
		if bValue, ok := s.Get("b"); !ok || !bValue.Equal(stylepkg.MustParseStyle("blue")) {
			t.Errorf("b = %s, %v", bValue.Repr(), ok)
		}
	})

	t.Run("nil theme", func(t *testing.T) {
		s := stylepkg.NewThemeStack(nil)
		if _, ok := s.Get("x"); ok {
			t.Error("nil base theme should have no styles")
		}
		s.PushTheme(nil)
		if s.Depth() != 2 {
			t.Errorf("Depth() = %d, want 2", s.Depth())
		}
		if err := s.PopTheme(); err != nil {
			t.Errorf("PopTheme error: %v", err)
		}
	})
}

func TestThemeStackGetAfterMultiplePops(t *testing.T) {
	base := stylepkg.NewTheme(map[string]string{"a": "red", "b": "blue"}, false)
	stack := stylepkg.NewThemeStack(base)
	first := stylepkg.NewTheme(map[string]string{"a": "bold red", "b": "yellow"}, true)
	second := stylepkg.NewTheme(map[string]string{"a": "underline green", "b": "magenta"}, true)
	stack.PushTheme(first)
	stack.PushTheme(second)
	if stack.Depth() != 3 {
		t.Fatalf("Depth() = %d, want 3", stack.Depth())
	}
	got, _ := stack.Get("a")
	if !got.Equal(stylepkg.MustParseStyle("underline green")) {
		t.Errorf("a = %s", got.Repr())
	}
	got, _ = stack.Get("b")
	if !got.Equal(stylepkg.MustParseStyle("magenta")) {
		t.Errorf("b = %s", got.Repr())
	}
	if err := stack.PopTheme(); err != nil {
		t.Fatalf("PopTheme: %v", err)
	}
	got, _ = stack.Get("a")
	if !got.Equal(stylepkg.MustParseStyle("bold red")) {
		t.Errorf("a after pop = %s", got.Repr())
	}
	got, _ = stack.Get("b")
	if !got.Equal(stylepkg.MustParseStyle("yellow")) {
		t.Errorf("b after pop = %s", got.Repr())
	}
	if err := stack.PopTheme(); err != nil {
		t.Fatalf("PopTheme: %v", err)
	}
	got, _ = stack.Get("a")
	if !got.Equal(stylepkg.MustParseStyle("red")) {
		t.Errorf("a after second pop = %s", got.Repr())
	}
	got, _ = stack.Get("b")
	if !got.Equal(stylepkg.MustParseStyle("blue")) {
		t.Errorf("b after second pop = %s", got.Repr())
	}
	if err := stack.PopTheme(); err == nil {
		t.Fatal("expected base pop error")
	}
	if stack.Depth() != 1 {
		t.Errorf("Depth() = %d, want 1", stack.Depth())
	}
	// Pushing with inherit=false over an inherited stack starts fresh from
	// the new theme only.
	stack.PushTheme(stylepkg.NewTheme(map[string]string{"c": "cyan"}, false), false)
	if _, ok := stack.Get("a"); ok {
		t.Error("inherit=false push should not keep a")
	}
	if cValue, ok := stack.Get("c"); !ok || !cValue.Equal(stylepkg.MustParseStyle("cyan")) {
		t.Errorf("c = %s, %v", cValue.Repr(), ok)
	}
}

func TestStyleColorFieldEditing(t *testing.T) {
	// Exported fields allow direct construction, matching the documented
	// struct contract.
	style := stylepkg.Style{
		Color: colorPtrForTest("red"),
		Bold:  styleTestBoolPtr(true),
	}
	if got, want := style.String(), "bold red"; got != want {
		t.Fatalf("literal style String() = %q, want %q", got, want)
	}
	styleTestEqual(t, style, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("red")))
	if got, want := style.GetAnsiCodes(colorpkg.ColorSystemTruecolor), "1;31"; got != want {
		t.Fatalf("literal style GetAnsiCodes = %q, want %q", got, want)
	}
}

func colorPtrForTest(value string) *colorpkg.Color {
	color, err := colorpkg.ParseColor(value)
	if err != nil {
		panic(err)
	}
	return &color
}

type styleTestNamedFloat float64

type styleTestFailingReader struct{}

func (styleTestFailingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failure")
}

func TestStyleHashBranches(t *testing.T) {
	styles := []stylepkg.Style{
		stylepkg.NullStyle(),
		stylepkg.NewStyle(stylepkg.WithColor("red")),
		stylepkg.NewStyle(stylepkg.WithBgcolor("blue")),
		stylepkg.NewStyle(stylepkg.WithLink("http://x")),
		stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1})),
		stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithBgcolor("red"), stylepkg.WithMeta(map[string]any{"a": 1}), stylepkg.WithLink("http://x")),
	}
	for _, style := range styles {
		firstHash, secondHash := style.Hash(), style.Hash()
		if firstHash != secondHash {
			t.Errorf("%s: hash not deterministic", style.Repr())
		}
	}
}

func TestStyleColorAndMetaEqualityBranches(t *testing.T) {
	base := colorpkg.Color{Name: "x", Type: colorpkg.ColorTypeStandard, Number: 1}
	basePtr := base
	if !(stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: &basePtr}) {
		t.Error("identical colors should compare equal")
	}
	nameDiff := base
	nameDiff.Name = "y"
	if (stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: &nameDiff}) {
		t.Error("different color names should not compare equal")
	}
	typeDiff := base
	typeDiff.Type = colorpkg.ColorTypeEightBit
	if (stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: &typeDiff}) {
		t.Error("different color types should not compare equal")
	}
	numberDiff := base
	numberDiff.Number = 2
	if (stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: &numberDiff}) {
		t.Error("different color numbers should not compare equal")
	}
	triplet := base
	triplet.HasTriplet = true
	if (stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: &triplet}) {
		t.Error("colors differing only in HasTriplet should not compare equal")
	}
	if (stylepkg.Style{Color: nil}).Equal(stylepkg.Style{Color: &base}) || (stylepkg.Style{Color: &base}).Equal(stylepkg.Style{Color: nil}) {
		t.Error("nil color should not equal a color")
	}
	bgA := base
	bgB := base
	if !(stylepkg.Style{Bgcolor: &bgA}).Equal(stylepkg.Style{Bgcolor: &bgB}) {
		t.Error("identical bgcolors should compare equal")
	}
	if (stylepkg.Style{Bgcolor: &bgA}).Equal(stylepkg.Style{Bgcolor: &nameDiff}) {
		t.Error("different bgcolors should not compare equal")
	}

	if stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1})).Equal(stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1, "b": 2}))) {
		t.Error("metas of different lengths should not compare equal")
	}
	if !stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"a": 1, "b": 2})).Equal(stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"b": 2, "a": 1}))) {
		t.Error("meta maps should compare independent of key order")
	}
}

func TestStyleHashAndLinkIDNonJSONMeta(t *testing.T) {
	handler := func() {}
	complexValue := complex(1, 2)
	nonStringMap := map[bool]int{true: 1}
	chanValue := make(chan int)

	cases := []struct {
		name string
		meta map[string]any
	}{
		{"function", map[string]any{"@click": handler}},
		{"slice with function", map[string]any{"handlers": []any{handler}}},
		{"string map with function", map[string]any{"handlers": map[string]any{"f": handler}}},
		{"non string key map", map[string]any{"m": nonStringMap}},
		{"complex value", map[string]any{"c": complexValue}},
		{"chan value", map[string]any{"ch": chanValue}},
		{"pointer", map[string]any{"p": &complexValue}},
		{"nil pointer", map[string]any{"p": (*int)(nil)}},
		{"nil meta value", map[string]any{"none": nil}},
		{"slice with two functions", map[string]any{"handlers": []any{handler, handler}}},
		{"string map with two functions", map[string]any{"handlers": map[string]any{"f": handler, "g": handler}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := stylepkg.NewStyle(stylepkg.WithMeta(tc.meta))
			b := stylepkg.NewStyle(stylepkg.WithMeta(tc.meta))
			if a.LinkID() == "" || a.LinkID() != b.LinkID() {
				t.Errorf("LinkID not deterministic: %q vs %q", a.LinkID(), b.LinkID())
			}
			if a.Hash() != b.Hash() {
				t.Errorf("Hash not deterministic: %d vs %d", a.Hash(), b.Hash())
			}
			if a.Repr() == "" {
				t.Error("empty repr")
			}
		})
	}
}

func TestStyleReprMetaValueKinds(t *testing.T) {
	handler := func() {}
	value := 5
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"int", 7, "7"},
		{"int8", int8(-3), "-3"},
		{"uint", uint(9), "9"},
		{"float32", float32(1.5), "1.5"},
		{"float integer", 1.0, "1.0"},
		{"float exponent", 1e20, "1e+20"},
		{"float nan", math.NaN(), "nan"},
		{"float inf", math.Inf(1), "inf"},
		{"float minus inf", math.Inf(-1), "-inf"},
		{"typed slice", []int{1, 2}, "[1, 2]"},
		{"array", [2]string{"a", "b"}, "['a', 'b']"},
		{"typed map", map[string]int{"k": 1}, "{'k': 1}"},
		{"non string map", map[int]int{1: 2}, "map[1:2]"},
		{"pointer", &value, "5"},
		{"nil pointer", (*int)(nil), "None"},
		{"func", handler, ""},
		{"struct", struct{ X int }{3}, "{3}"},
		{"empty string", "", "''"},
		{"bool false", false, "False"},
		{"named float", styleTestNamedFloat(1.25), "1.25"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stylepkg.StylePyValueRepr(tc.value)
			if tc.name == "func" {
				if !strings.HasPrefix(got, "<function ") {
					t.Errorf("func repr = %q", got)
				}
				return
			}
			if got != tc.want {
				t.Errorf("stylePyValueRepr(%#v) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}

	style := stylepkg.NewStyle(stylepkg.WithMeta(map[string]any{"handler": handler}))
	if !strings.Contains(style.Repr(), "meta={'handler': <function ") {
		t.Errorf("func meta repr = %s", style.Repr())
	}
}

func TestStyleTestDebugOutput(t *testing.T) {
	// Style.Test mirrors Python's debugging helper and writes to stdout.
	stylepkg.NewStyle(stylepkg.WithColor("red")).Test("hello")
	stylepkg.NewStyle(stylepkg.WithBold(true)).Test()
}

func TestStyleErrorsErrorMethod(t *testing.T) {
	stackErr := &stylepkg.StyleStackError{Message: "boom"}
	if stackErr.Error() != "boom" {
		t.Errorf("StyleStackError.Error() = %q", stackErr.Error())
	}
	syntaxErr := &stylepkg.StyleSyntaxError{Message: "syntax"}
	if syntaxErr.Error() != "syntax" {
		t.Errorf("StyleSyntaxError.Error() = %q", syntaxErr.Error())
	}
}

func TestThemeAdditionalBranches(t *testing.T) {
	t.Run("theme value merge", func(t *testing.T) {
		source := stylepkg.Theme{Styles: map[string]stylepkg.Style{"a": stylepkg.NewStyle(stylepkg.WithBold(true))}}
		theme := stylepkg.NewTheme(source, false)
		if !theme.Styles["a"].Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
			t.Errorf("styles = %#v", theme.Styles)
		}
	})
	t.Run("any map value kinds", func(t *testing.T) {
		pointerStyle := stylepkg.MustParseStyle("italic")
		theme := stylepkg.NewTheme(map[string]any{"a": &pointerStyle}, false)
		if !theme.Styles["a"].Equal(pointerStyle) {
			t.Errorf("pointer style = %s", theme.Styles["a"].Repr())
		}
		recovered := styleTestExpectPanic(t, "nil pointer style in any map", func() {
			stylepkg.NewTheme(map[string]any{"a": (*stylepkg.Style)(nil)}, false)
		})
		if _, ok := recovered.(string); !ok {
			t.Fatalf("panic value = %#v, want string", recovered)
		}
		recovered = styleTestExpectPanic(t, "nil value in any map", func() {
			stylepkg.NewTheme(map[string]any{"a": nil}, false)
		})
		if _, ok := recovered.(string); !ok {
			t.Fatalf("panic value = %#v, want string", recovered)
		}
		recovered = styleTestExpectPanic(t, "invalid string in any map", func() {
			stylepkg.NewTheme(map[string]any{"a": "not monkey"}, false)
		})
		if _, ok := recovered.(*stylepkg.StyleSyntaxError); !ok {
			t.Fatalf("panic value = %T, want *StyleSyntaxError", recovered)
		}
	})
	t.Run("nil theme pointer merge", func(t *testing.T) {
		var nilTheme *stylepkg.Theme
		theme := stylepkg.NewTheme(nilTheme, false)
		if len(theme.Styles) != 0 {
			t.Errorf("nil theme pointer should add nothing, got %#v", theme.Styles)
		}
	})
	t.Run("failing reader", func(t *testing.T) {
		if _, err := stylepkg.ThemeFromFile(styleTestFailingReader{}, "src"); err == nil || err.Error() != "read failure" {
			t.Fatalf("ThemeFromFile error = %v", err)
		}
	})
	t.Run("empty source placeholder", func(t *testing.T) {
		_, err := stylepkg.ThemeFromFile(strings.NewReader("bad line\n"), "")
		if err == nil || !strings.Contains(err.Error(), "<???>") {
			t.Fatalf("error should use default source placeholder: %v", err)
		}
	})
	t.Run("empty option name", func(t *testing.T) {
		_, err := stylepkg.ThemeFromString("[styles]\n = red\n", false)
		var configErr *stylepkg.ThemeConfigError
		if !errors.As(err, &configErr) || configErr.Kind != "ParsingError" {
			t.Fatalf("error = %v (%T), want ParsingError", err, err)
		}
	})
	t.Run("nested interpolation failure", func(t *testing.T) {
		_, err := stylepkg.ThemeInterpolate("%(a)s", map[string]string{"a": "%(missing)s"}, 0)
		var configErr *stylepkg.ThemeConfigError
		if !errors.As(err, &configErr) || configErr.Kind != "InterpolationMissingOptionError" {
			t.Fatalf("error = %v (%T), want InterpolationMissingOptionError", err, err)
		}
	})
	t.Run("empty theme stack", func(t *testing.T) {
		stack := &stylepkg.ThemeStack{}
		if stack.Depth() != 0 {
			t.Errorf("Depth() = %d, want 0", stack.Depth())
		}
		if _, ok := stack.Get("x"); ok {
			t.Error("empty stack Get should not find anything")
		}
		if stack.Lookup("x") != nil {
			t.Error("empty stack Lookup should be nil")
		}
		if stack.Current() != nil {
			t.Error("empty stack Current should be nil")
		}
		stack.PushTheme(stylepkg.NewTheme(map[string]string{"a": "red"}, false))
		if stack.Depth() != 1 {
			t.Errorf("Depth() after push = %d, want 1", stack.Depth())
		}
		if err := stack.PopTheme(); err == nil {
			t.Error("pop on single-entry stack should error")
		}
	})
}
