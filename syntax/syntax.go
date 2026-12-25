package syntax

import (
	"fmt"
	"os"
	pathpkg "path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/cells"
	colorpkg "github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	stylepkg "github.com/chhongzh/go-rich/style"
)

func synMergeStateMaps(parts ...map[string][]synRuleSpec) map[string][]synRuleSpec {
	if len(parts) == 1 {
		return parts[0]
	}
	merged := make(map[string][]synRuleSpec)
	for _, part := range parts {
		for key, rules := range part {
			merged[key] = rules
		}
	}
	return merged
}

// TokenType identifies a Pygments token type. It is a dot separated path
// starting with "Token", for example "Token.Name.Function". Parent types are
// found by dropping the final path component.
type TokenType string

// NewTokenType builds a TokenType from path components. If the first
// component is not "Token" it is prepended.
func NewTokenType(parts ...string) TokenType {
	if len(parts) == 0 {
		return TokenRoot
	}
	if parts[0] == "Token" {
		return TokenType(strings.Join(parts, "."))
	}
	return TokenType("Token." + strings.Join(parts, "."))
}

// Parts returns the path components of the token type.
func (t TokenType) Parts() []string {
	if t == "" {
		return nil
	}
	return strings.Split(string(t), ".")
}

// Parent returns the parent token type, or false when t has no parent.
func (t TokenType) Parent() (TokenType, bool) {
	index := strings.LastIndexByte(string(t), '.')
	if index < 0 {
		return "", false
	}
	return TokenType(string(t)[:index]), true
}

// String returns the token type path.
func (t TokenType) String() string {
	return string(t)
}

// Pygments standard token types. Number and String alias Literal.Number and
// Literal.String, matching Pygments.
//
//nolint:gosec // G101 false positive: these are Pygments token type names, not credentials.
const (
	TokenRoot                 TokenType = "Token"
	TokenText                 TokenType = "Token.Text"
	TokenWhitespace           TokenType = "Token.Text.Whitespace"
	TokenEscape               TokenType = "Token.Escape"
	TokenError                TokenType = "Token.Error"
	TokenOther                TokenType = "Token.Other"
	TokenKeyword              TokenType = "Token.Keyword"
	TokenKeywordConstant      TokenType = "Token.Keyword.Constant"
	TokenKeywordDeclaration   TokenType = "Token.Keyword.Declaration"
	TokenKeywordNamespace     TokenType = "Token.Keyword.Namespace"
	TokenKeywordPseudo        TokenType = "Token.Keyword.Pseudo"
	TokenKeywordReserved      TokenType = "Token.Keyword.Reserved"
	TokenKeywordType          TokenType = "Token.Keyword.Type"
	TokenName                 TokenType = "Token.Name"
	TokenNameAttribute        TokenType = "Token.Name.Attribute"
	TokenNameBuiltin          TokenType = "Token.Name.Builtin"
	TokenNameBuiltinPseudo    TokenType = "Token.Name.Builtin.Pseudo"
	TokenNameClass            TokenType = "Token.Name.Class"
	TokenNameConstant         TokenType = "Token.Name.Constant"
	TokenNameDecorator        TokenType = "Token.Name.Decorator"
	TokenNameEntity           TokenType = "Token.Name.Entity"
	TokenNameException        TokenType = "Token.Name.Exception"
	TokenNameFunction         TokenType = "Token.Name.Function"
	TokenNameFunctionMagic    TokenType = "Token.Name.Function.Magic"
	TokenNameProperty         TokenType = "Token.Name.Property"
	TokenNameLabel            TokenType = "Token.Name.Label"
	TokenNameNamespace        TokenType = "Token.Name.Namespace"
	TokenNameOther            TokenType = "Token.Name.Other"
	TokenNameTag              TokenType = "Token.Name.Tag"
	TokenNameVariable         TokenType = "Token.Name.Variable"
	TokenNameVariableClass    TokenType = "Token.Name.Variable.Class"
	TokenNameVariableGlobal   TokenType = "Token.Name.Variable.Global"
	TokenNameVariableInstance TokenType = "Token.Name.Variable.Instance"
	TokenNameVariableMagic    TokenType = "Token.Name.Variable.Magic"
	TokenLiteral              TokenType = "Token.Literal"
	TokenLiteralDate          TokenType = "Token.Literal.Date"
	TokenString               TokenType = "Token.Literal.String"
	TokenStringAffix          TokenType = "Token.Literal.String.Affix"
	TokenStringBacktick       TokenType = "Token.Literal.String.Backtick"
	TokenStringChar           TokenType = "Token.Literal.String.Char"
	TokenStringDelimiter      TokenType = "Token.Literal.String.Delimiter"
	TokenStringDoc            TokenType = "Token.Literal.String.Doc"
	TokenStringDouble         TokenType = "Token.Literal.String.Double"
	TokenStringEscape         TokenType = "Token.Literal.String.Escape"
	TokenStringHeredoc        TokenType = "Token.Literal.String.Heredoc"
	TokenStringInterpol       TokenType = "Token.Literal.String.Interpol"
	TokenStringOther          TokenType = "Token.Literal.String.Other"
	TokenStringRegex          TokenType = "Token.Literal.String.Regex"
	TokenStringSingle         TokenType = "Token.Literal.String.Single"
	TokenStringSymbol         TokenType = "Token.Literal.String.Symbol"
	TokenNumber               TokenType = "Token.Literal.Number"
	TokenNumberBin            TokenType = "Token.Literal.Number.Bin"
	TokenNumberFloat          TokenType = "Token.Literal.Number.Float"
	TokenNumberHex            TokenType = "Token.Literal.Number.Hex"
	TokenNumberInteger        TokenType = "Token.Literal.Number.Integer"
	TokenNumberIntegerLong    TokenType = "Token.Literal.Number.Integer.Long"
	TokenNumberOct            TokenType = "Token.Literal.Number.Oct"
	TokenOperator             TokenType = "Token.Operator"
	TokenOperatorWord         TokenType = "Token.Operator.Word"
	TokenPunctuation          TokenType = "Token.Punctuation"
	TokenPunctuationMarker    TokenType = "Token.Punctuation.Marker"
	TokenComment              TokenType = "Token.Comment"
	TokenCommentHashbang      TokenType = "Token.Comment.Hashbang"
	TokenCommentMultiline     TokenType = "Token.Comment.Multiline"
	TokenCommentPreproc       TokenType = "Token.Comment.Preproc"
	TokenCommentPreprocFile   TokenType = "Token.Comment.PreprocFile"
	TokenCommentSingle        TokenType = "Token.Comment.Single"
	TokenCommentSpecial       TokenType = "Token.Comment.Special"
	TokenGeneric              TokenType = "Token.Generic"
	TokenGenericDeleted       TokenType = "Token.Generic.Deleted"
	TokenGenericEmph          TokenType = "Token.Generic.Emph"
	TokenGenericError         TokenType = "Token.Generic.Error"
	TokenGenericHeading       TokenType = "Token.Generic.Heading"
	TokenGenericInserted      TokenType = "Token.Generic.Inserted"
	TokenGenericOutput        TokenType = "Token.Generic.Output"
	TokenGenericPrompt        TokenType = "Token.Generic.Prompt"
	TokenGenericStrong        TokenType = "Token.Generic.Strong"
	TokenGenericSubheading    TokenType = "Token.Generic.Subheading"
	TokenGenericEmphStrong    TokenType = "Token.Generic.EmphStrong"
	TokenGenericTraceback     TokenType = "Token.Generic.Traceback"
)

// DefaultSyntaxTheme is the default Pygments theme name used by Syntax.
const DefaultSyntaxTheme = "monokai"

// NumbersColumnDefaultPadding is the extra padding of the line number column.
const NumbersColumnDefaultPadding = 2

// Aliases matching the Python constant names.
const (
	DEFAULT_THEME                  = DefaultSyntaxTheme          //nolint:revive // Python constant name kept for API parity.
	NUMBERS_COLUMN_DEFAULT_PADDING = NumbersColumnDefaultPadding //nolint:revive // Python constant name kept for API parity.
)

// String constants shared by the built-in Pygments lexer tables. They
// avoid repeating the same Pygments theme color, lexer state name, filename
// glob and lexer alias throughout the lexer data.
const (
	synColorWhite = "#ffffff"

	synStateRoot   = "root"
	synStateString = "string"

	synGlobCSS   = "*.css"
	synGlobHTM   = "*.htm"
	synGlobHTML  = "*.html"
	synGlobInc   = "*.inc"
	synGlobJS    = "*.js"
	synGlobRL    = "*.rl"
	synGlobTPL   = "*.tpl"
	synGlobXHTML = "*.xhtml"
	synGlobXML   = "*.xml"
	synGlobXSLT  = "*.xslt"

	synAliasAmbientTalk        = "ambienttalk"
	synAliasAndroidBP          = "androidbp"
	synAliasApacheConf         = "apacheconf"
	synAliasBash               = "bash"
	synAliasBatch              = "batch"
	synAliasBlitzBasic         = "blitzbasic"
	synAliasBugs               = "bugs"
	synAliasCPPObjdump         = "cpp-objdump"
	synAliasCSSDjango          = "css+django"
	synAliasCSSGenshiText      = "css+genshitext"
	synAliasCSSRuby            = "css+ruby"
	synAliasCSharp             = "csharp"
	synAliasCoffeeScript       = "coffeescript"
	synAliasCommonLisp         = "common-lisp"
	synAliasCython             = "cython"
	synAliasDebSources         = "debsources"
	synAliasDelphi             = "delphi"
	synAliasDiff               = "diff"
	synAliasDocker             = "docker"
	synAliasDuel               = "duel"
	synAliasEarlGrey           = "earl-grey"
	synAliasElixir             = "elixir"
	synAliasEmacsLisp          = "emacs-lisp"
	synAliasFoxPro             = "foxpro"
	synAliasGenshi             = "genshi"
	synAliasGroff              = "groff"
	synAliasHTML               = "html"
	synAliasHTMLDjango         = "html+django"
	synAliasHTMLGenshi         = "html+genshi"
	synAliasHaxe               = "haxe"
	synAliasIgor               = "igor"
	synAliasJSGenshiText       = "js+genshitext"
	synAliasJSON               = "json"
	synAliasJava               = "java"
	synAliasJavaScript         = "javascript"
	synAliasJavaScriptCheetah  = "javascript+cheetah"
	synAliasJavaScriptDjango   = "javascript+django"
	synAliasJavaScriptLasso    = "javascript+lasso"
	synAliasJavaScriptPHP      = "javascript+php"
	synAliasJavaScriptRuby     = "javascript+ruby"
	synAliasJavaScriptSmarty   = "javascript+smarty"
	synAliasKConfig            = "kconfig"
	synAliasLasso              = "lasso"
	synAliasLiterateCryptol    = "literate-cryptol"
	synAliasLiterateHaskell    = "literate-haskell"
	synAliasLiterateIdris      = "literate-idris"
	synAliasMake               = "make"
	synAliasMarkdown           = "markdown"
	synAliasMathematica        = "mathematica"
	synAliasNSIS               = "nsis"
	synAliasObjectiveC         = "objective-c"
	synAliasObjectiveCPlusPlus = "objective-c++"
	synAliasObjectiveJ         = "objective-j"
	synAliasOpenEdge           = "openedge"
	synAliasPerl               = "perl"
	synAliasPerl6              = "perl6"
	synAliasPowerShell         = "powershell"
	synAliasPython             = "python"
	synAliasQlik               = "qlik"
	synAliasRHTML              = "rhtml"
	synAliasReStructuredText   = "restructuredtext"
	synAliasRuby               = "ruby"
	synAliasRust               = "rust"
	synAliasSPlus              = "splus"
	synAliasSmallTalk          = "smalltalk"
	synAliasSquidConf          = "squidconf"
	synAliasTOML               = "toml"
	synAliasTSQL               = "tsql"
	synAliasTeraTermMacro      = "teratermmacro"
	synAliasTerraform          = "terraform"
	synAliasText               = "text"
	synAliasTypeScript         = "typescript"
	synAliasVBNet              = "vb.net"
	synAliasXMLDjango          = "xml+django"
	synAliasXMLRuby            = "xml+ruby"
	synAliasXQuery             = "xquery"
	synAliasYAMLJinja          = "yaml+jinja"
)

// ANSI theme colors shared by the ANSILight and ANSIDark token style tables.
const (
	synANSIColorWhite      = "white"
	synANSIColorCyan       = "cyan"
	synANSIColorBlue       = "blue"
	synANSIColorMagenta    = "magenta"
	synANSIColorGreen      = "green"
	synANSIColorRed        = "red"
	synANSIColorYellow     = "yellow"
	synANSIColorBrightBlue = "bright_blue"
	synANSIColorBrightRed  = "bright_red"
)

// synANSIThemeEntry is one token style in the ANSI syntax themes.
type synANSIThemeEntry struct {
	token     TokenType
	color     string
	dim       bool
	bold      bool
	underline bool
}

// synANSIThemeEntries is the token style table shared by the ansi_light and
// ansi_dark syntax themes.
var synANSIThemeEntries = []synANSIThemeEntry{
	{token: TokenRoot},
	{token: TokenWhitespace, color: synANSIColorWhite},
	{token: TokenComment, dim: true},
	{token: TokenCommentPreproc, color: synANSIColorCyan},
	{token: TokenKeyword, color: synANSIColorBlue},
	{token: TokenKeywordType, color: synANSIColorCyan},
	{token: TokenOperatorWord, color: synANSIColorMagenta},
	{token: TokenNameBuiltin, color: synANSIColorCyan},
	{token: TokenNameFunction, color: synANSIColorGreen},
	{token: TokenNameNamespace, color: synANSIColorCyan, underline: true},
	{token: TokenNameClass, color: synANSIColorGreen, underline: true},
	{token: TokenNameException, color: synANSIColorCyan},
	{token: TokenNameDecorator, color: synANSIColorMagenta, bold: true},
	{token: TokenNameVariable, color: synANSIColorRed},
	{token: TokenNameConstant, color: synANSIColorRed},
	{token: TokenNameAttribute, color: synANSIColorCyan},
	{token: TokenNameTag, color: synANSIColorBrightBlue},
	{token: TokenString, color: synANSIColorYellow},
	{token: TokenNumber, color: synANSIColorBlue},
	{token: TokenGenericDeleted, color: synANSIColorBrightRed},
	{token: TokenGenericInserted, color: synANSIColorGreen},
	{token: TokenGenericHeading, bold: true},
	{token: TokenGenericSubheading, color: synANSIColorMagenta, bold: true},
	{token: TokenGenericPrompt, bold: true},
	{token: TokenGenericError, color: synANSIColorBrightRed},
	{token: TokenError, color: synANSIColorRed, underline: true},
}

// synANSIDarkColor maps a light theme color to its ansi_dark counterpart.
func synANSIDarkColor(color string) string {
	switch color {
	case synANSIColorWhite:
		return "bright_black"
	case synANSIColorBrightBlue, synANSIColorYellow, synANSIColorBrightRed:
		return color
	default:
		return "bright_" + color
	}
}

// synANSIThemeStyles builds the style map for an ANSI syntax theme.
func synANSIThemeStyles(dark bool) map[TokenType]stylepkg.Style {
	styles := make(map[TokenType]stylepkg.Style, len(synANSIThemeEntries))
	for _, entry := range synANSIThemeEntries {
		options := make([]stylepkg.StyleOption, 0, 3)
		if entry.color != "" {
			color := entry.color
			if dark {
				color = synANSIDarkColor(color)
			}
			options = append(options, stylepkg.WithColor(color))
		}
		if entry.dim {
			options = append(options, stylepkg.WithDim(true))
		}
		if entry.bold {
			options = append(options, stylepkg.WithBold(true))
		}
		if entry.underline {
			options = append(options, stylepkg.WithUnderline(true))
		}
		styles[entry.token] = stylepkg.NewStyle(options...)
	}
	return styles
}

// ANSILight is the "ansi_light" syntax theme (Pygments' terminal style).
var ANSILight = synANSIThemeStyles(false)

// ANSIDark is the "ansi_dark" syntax theme (Pygments' terminal style).
var ANSIDark = synANSIThemeStyles(true)

// RichSyntaxThemes maps the built-in ANSI syntax theme names to their styles.
var RichSyntaxThemes = map[string]map[TokenType]stylepkg.Style{
	"ansi_light": ANSILight,
	"ansi_dark":  ANSIDark,
}

// Aliases matching the Python constant names.
var (
	ANSI_LIGHT         = ANSILight        //nolint:revive // Python constant name kept for API parity.
	ANSI_DARK          = ANSIDark         //nolint:revive // Python constant name kept for API parity.
	RICH_SYNTAX_THEMES = RichSyntaxThemes //nolint:revive // Python constant name kept for API parity.
)

// SyntaxTheme is the interface for a syntax highlighting theme. It mirrors
// rich.syntax.SyntaxTheme.
type SyntaxTheme interface { //nolint:revive // exported name mirrors rich.syntax.
	// GetStyleForToken gets a style for a given Pygments token type.
	GetStyleForToken(tokenType TokenType) stylepkg.Style
	// GetBackgroundStyle gets the background style of the theme.
	GetBackgroundStyle() stylepkg.Style
}

// pygmentsTokenStyle is the resolved style of one token in a Pygments style.
type pygmentsTokenStyle struct {
	Color     string
	Bgcolor   string
	Bold      bool
	Italic    bool
	Underline bool
}

// pygmentsStyleDataEntry is one entry of the built-in Pygments style table.
type pygmentsStyleDataEntry struct {
	Background string
	Tokens     string
}

// pygmentsStyle is a resolved Pygments style.
type pygmentsStyle struct {
	name       string
	background string
	tokens     map[TokenType]pygmentsTokenStyle
}

var (
	pygmentsStylesMu    sync.Mutex
	pygmentsStylesCache = map[string]*pygmentsStyle{}
)

// getPygmentsStyle returns the resolved Pygments style for name. Unknown
// names fall back to the "default" style, mirroring PygmentsSyntaxTheme's
// ClassNotFound handling.
func getPygmentsStyle(name string) *pygmentsStyle {
	pygmentsStylesMu.Lock()
	defer pygmentsStylesMu.Unlock()
	if style, ok := pygmentsStylesCache[name]; ok {
		return style
	}
	entry, ok := pygmentsStyleData[name]
	if !ok {
		entry, ok = pygmentsStyleData["default"]
		if !ok {
			entry = pygmentsStyleDataEntry{Background: synColorWhite}
		}
	}
	style := &pygmentsStyle{
		name:       name,
		background: entry.Background,
		tokens:     make(map[TokenType]pygmentsTokenStyle),
	}
	for _, item := range strings.Split(entry.Tokens, ";") {
		if item == "" {
			continue
		}
		parts := strings.Split(item, "|")
		if len(parts) < 4 {
			continue
		}
		spec := pygmentsTokenStyle{Color: parts[1], Bgcolor: parts[2]}
		spec.Bold = strings.Contains(parts[3], "b")
		spec.Italic = strings.Contains(parts[3], "i")
		spec.Underline = strings.Contains(parts[3], "u")
		style.tokens[TokenType(parts[0])] = spec
	}
	pygmentsStylesCache[name] = style
	return style
}

// PygmentsStyle describes a custom Pygments-style theme. Styles maps token
// types to Pygments style definition strings such as "#f8f8f2 bg:#272822 bold"
// (the same syntax used by Pygments' Style.styles dictionary).
type PygmentsStyle struct {
	// Name is the style name.
	Name string
	// BackgroundColor is the default background color, for example "#ffffff".
	BackgroundColor string
	// Styles maps token types to Pygments style definitions.
	Styles map[TokenType]string
}

// resolvePygmentsStyle resolves raw Pygments style definitions into the
// inherited token style map used by Pygments' StyleMeta. It mirrors the
// StyleMeta style inheritance rules (including "noinherit", "nobold",
// "noitalic", "nounderline" and "bg:").
func resolvePygmentsStyle(custom PygmentsStyle) *pygmentsStyle {
	background := custom.BackgroundColor
	if background == "" {
		background = synColorWhite
	}
	order := make([]TokenType, 0, len(synStandardTokenPaths)+len(custom.Styles))
	seen := map[TokenType]bool{}
	var addToken func(TokenType)
	addToken = func(tok TokenType) {
		if seen[tok] {
			return
		}
		if parent, ok := tok.Parent(); ok {
			addToken(parent)
		}
		seen[tok] = true
		order = append(order, tok)
	}
	customTokens := make([]TokenType, 0, len(custom.Styles))
	for tok := range custom.Styles {
		customTokens = append(customTokens, tok)
	}
	sort.Slice(customTokens, func(i, j int) bool {
		left, right := customTokens[i], customTokens[j]
		leftDepth := len(left.Parts())
		rightDepth := len(right.Parts())
		if leftDepth != rightDepth {
			return leftDepth < rightDepth
		}
		return left < right
	})
	for _, tok := range customTokens {
		addToken(tok)
	}
	for _, tok := range synStandardTokenPaths {
		addToken(tok)
	}
	type rawStyle struct {
		color, bg               string
		bold, italic, underline bool
	}
	resolved := map[TokenType]rawStyle{}
	colorFormat := func(text string) string {
		if _, ok := pygmentsANSIColors[text]; ok {
			return text
		}
		if strings.HasPrefix(text, "#") {
			col := text[1:]
			if len(col) == 6 {
				return col
			}
			if len(col) == 3 {
				return string([]byte{col[0], col[0], col[1], col[1], col[2], col[2]})
			}
		}
		return text
	}
	for _, tok := range order {
		styledefs := strings.Fields(custom.Styles[tok])
		var base rawStyle
		parent, hasParent := tok.Parent()
		noInherit := false
		for _, d := range styledefs {
			if d == "noinherit" && tok != TokenRoot {
				noInherit = true
			}
		}
		if noInherit {
			base = resolved[TokenRoot]
		} else if hasParent {
			if p, ok := resolved[parent]; ok {
				base = p
			}
		}
		for _, d := range styledefs {
			switch {
			case d == "noinherit":
			case d == "bold":
				base.bold = true
			case d == "nobold":
				base.bold = false
			case d == "italic":
				base.italic = true
			case d == "noitalic":
				base.italic = false
			case d == "underline":
				base.underline = true
			case d == "nounderline":
				base.underline = false
			case strings.HasPrefix(d, "bg:"):
				base.bg = colorFormat(d[3:])
			case strings.HasPrefix(d, "border:"):
				// border is not used by rich
			case d == "roman" || d == "sans" || d == "mono":
				// font families are not used by rich
			default:
				base.color = colorFormat(d)
			}
		}
		resolved[tok] = base
	}
	style := &pygmentsStyle{name: custom.Name, background: background, tokens: make(map[TokenType]pygmentsTokenStyle, len(resolved))}
	for tok, raw := range resolved {
		style.tokens[tok] = pygmentsTokenStyle{
			Color:     resolvePygmentsANSIColor(raw.color),
			Bgcolor:   resolvePygmentsANSIColor(raw.bg),
			Bold:      raw.bold,
			Italic:    raw.italic,
			Underline: raw.underline,
		}
	}
	return style
}

// pygmentsANSIColors maps Pygments ANSI color names to RGB hex values.
var pygmentsANSIColors = map[string]string{
	"ansiblack":         "000000",
	"ansired":           "7f0000",
	"ansigreen":         "007f00",
	"ansiyellow":        "7f7fe0",
	"ansiblue":          "00007f",
	"ansimagenta":       "7f007f",
	"ansicyan":          "007f7f",
	"ansigray":          "e5e5e5",
	"ansibrightblack":   "555555",
	"ansibrightred":     "ff0000",
	"ansibrightgreen":   "00ff00",
	"ansibrightyellow":  "ffff00",
	"ansibrightblue":    "0000ff",
	"ansibrightmagenta": "ff00ff",
	"ansibrightcyan":    "00ffff",
	"ansiwhite":         "ffffff",
}

// pygmentsDeprecatedANSIColors maps deprecated "#ansi..." colors.
var pygmentsDeprecatedANSIColors = map[string]string{
	"#ansiblack":     "ansiblack",
	"#ansidarkred":   "ansired",
	"#ansidarkgreen": "ansigreen",
	"#ansibrown":     "ansiyellow",
	"#ansidarkblue":  "ansiblue",
	"#ansipurple":    "ansimagenta",
	"#ansiteal":      "ansicyan",
	"#ansilightgray": "ansigray",
	"#ansidarkgray":  "ansibrightblack",
	"#ansired":       "ansibrightred",
	"#ansigreen":     "ansibrightgreen",
	"#ansiyellow":    "ansibrightyellow",
	"#ansiblue":      "ansibrightblue",
	"#ansifuchsia":   "ansibrightmagenta",
	"#ansiturquoise": "ansibrightcyan",
	"#ansiwhite":     "ansiwhite",
}

func resolvePygmentsANSIColor(color string) string {
	if mapped, ok := pygmentsDeprecatedANSIColors[color]; ok {
		color = mapped
	}
	if mapped, ok := pygmentsANSIColors[color]; ok {
		return mapped
	}
	return color
}

// PygmentsSyntaxTheme is a syntax theme that delegates to a Pygments style.
// It mirrors rich.syntax.PygmentsSyntaxTheme.
type PygmentsSyntaxTheme struct {
	styleName       string
	style           *pygmentsStyle
	backgroundStyle stylepkg.Style
	styleCache      map[TokenType]stylepkg.Style
}

// NewPygmentsSyntaxTheme creates a PygmentsSyntaxTheme. The theme argument may
// be a theme name string (unknown names fall back to "default"), a
// [PygmentsStyle] value or pointer, or an existing *PygmentsSyntaxTheme.
func NewPygmentsSyntaxTheme(theme any) *PygmentsSyntaxTheme {
	var style *pygmentsStyle
	name := "default"
	switch value := theme.(type) {
	case nil:
		style = getPygmentsStyle("default")
	case string:
		name = value
		style = getPygmentsStyle(value)
	case PygmentsStyle:
		style = resolvePygmentsStyle(value)
		if value.Name != "" {
			name = value.Name
		}
	case *PygmentsStyle:
		if value == nil {
			style = getPygmentsStyle("default")
		} else {
			style = resolvePygmentsStyle(*value)
			if value.Name != "" {
				name = value.Name
			}
		}
	case *PygmentsSyntaxTheme:
		if value != nil {
			return value
		}
		style = getPygmentsStyle("default")
	default:
		style = getPygmentsStyle("default")
	}
	result := &PygmentsSyntaxTheme{
		styleName:  name,
		style:      style,
		styleCache: make(map[TokenType]stylepkg.Style, len(style.tokens)),
	}
	result.backgroundStyle = stylepkg.NewStyle(stylepkg.WithBgcolor(style.background))
	for tokenType, spec := range style.tokens {
		color := "#000000"
		if spec.Color != "" {
			color = "#" + spec.Color
		}
		bgcolor := style.background
		if spec.Bgcolor != "" {
			bgcolor = "#" + spec.Bgcolor
		}
		result.styleCache[tokenType] = stylepkg.NewStyle(
			stylepkg.WithColor(color),
			stylepkg.WithBgcolor(bgcolor),
			stylepkg.WithBold(spec.Bold),
			stylepkg.WithItalic(spec.Italic),
			stylepkg.WithUnderline(spec.Underline),
		)
	}
	return result
}

// StyleName returns the name of the Pygments style.
func (t *PygmentsSyntaxTheme) StyleName() string {
	if t == nil {
		return ""
	}
	return t.styleName
}

// GetStyleForToken gets a style from the Pygments style. Unknown token types
// return the null style, matching PygmentsSyntaxTheme's KeyError handling.
func (t *PygmentsSyntaxTheme) GetStyleForToken(tokenType TokenType) stylepkg.Style {
	if t == nil {
		return stylepkg.NullStyle()
	}
	if style, ok := t.styleCache[tokenType]; ok {
		return style
	}
	return stylepkg.NullStyle()
}

// GetBackgroundStyle returns the background style of the Pygments style.
func (t *PygmentsSyntaxTheme) GetBackgroundStyle() stylepkg.Style {
	if t == nil {
		return stylepkg.NullStyle()
	}
	return t.backgroundStyle
}

// ANSISyntaxTheme is a syntax theme using standard colors. It mirrors
// rich.syntax.ANSISyntaxTheme.
type ANSISyntaxTheme struct {
	// StyleMap maps token types to styles. Lookups walk up the token
	// hierarchy from most to least specific.
	StyleMap map[TokenType]stylepkg.Style

	missingStyle    stylepkg.Style
	backgroundStyle stylepkg.Style
	styleCache      map[TokenType]stylepkg.Style
	mu              sync.Mutex
}

// NewANSISyntaxTheme creates an ANSISyntaxTheme with the given style map.
func NewANSISyntaxTheme(styleMap map[TokenType]stylepkg.Style) *ANSISyntaxTheme {
	copied := make(map[TokenType]stylepkg.Style, len(styleMap))
	for key, value := range styleMap {
		copied[key] = value
	}
	return &ANSISyntaxTheme{
		StyleMap:     copied,
		missingStyle: stylepkg.NullStyle(),
		styleCache:   map[TokenType]stylepkg.Style{},
	}
}

// GetStyleForToken looks up a style in the style map. Styles form a
// hierarchy: for example "Token.Name.Function" falls back to "Token.Name",
// "Token" and finally the null style.
func (t *ANSISyntaxTheme) GetStyleForToken(tokenType TokenType) stylepkg.Style {
	if t == nil {
		return stylepkg.NullStyle()
	}
	t.mu.Lock()
	if style, ok := t.styleCache[tokenType]; ok {
		t.mu.Unlock()
		return style
	}
	t.mu.Unlock()
	token := tokenType
	style := t.missingStyle
	for token != "" {
		if found, ok := t.StyleMap[token]; ok {
			style = found
			break
		}
		parent, ok := token.Parent()
		if !ok {
			break
		}
		token = parent
	}
	t.mu.Lock()
	t.styleCache[tokenType] = style
	t.mu.Unlock()
	return style
}

// GetBackgroundStyle returns the background style (the null style).
func (t *ANSISyntaxTheme) GetBackgroundStyle() stylepkg.Style {
	return t.backgroundStyle
}

// SyntaxGetTheme gets a syntax theme instance. The name argument may be a
// [SyntaxTheme], a string naming a built-in ANSI theme ("ansi_light" or
// "ansi_dark") or a Pygments style name. It mirrors Syntax.get_theme.
func SyntaxGetTheme(name any) SyntaxTheme { //nolint:revive // exported name mirrors rich.syntax.
	switch value := name.(type) {
	case *PygmentsSyntaxTheme:
		return value
	case SyntaxTheme:
		return value
	case string:
		if styles, ok := RichSyntaxThemes[value]; ok {
			return NewANSISyntaxTheme(styles)
		}
		return NewPygmentsSyntaxTheme(value)
	case nil:
		return NewPygmentsSyntaxTheme("default")
	default:
		return NewPygmentsSyntaxTheme(value)
	}
}

// SyntaxToken is a token produced by a [SyntaxLexer].
type SyntaxToken struct { //nolint:revive // exported name mirrors rich.syntax.
	// Type is the Pygments token type.
	Type TokenType
	// Text is the token text.
	Text string
}

// SyntaxLexer is the interface implemented by syntax lexers. It mirrors the
// subset of the Pygments Lexer API used by rich.
type SyntaxLexer interface { //nolint:revive // exported name mirrors rich.syntax.
	// LexerName returns the human readable lexer name (Pygments Lexer.name).
	LexerName() string
	// LexerAliases returns the lexer aliases (Pygments Lexer.aliases).
	LexerAliases() []string
	// GetTokens splits code into tokens (Pygments Lexer.get_tokens).
	GetTokens(code string) []SyntaxToken
}

// syntaxLexerOptions mirrors the common Pygments lexer options.
type SyntaxLexerOptions struct { //nolint:revive // exported name mirrors rich.syntax.
	stripNL  bool
	stripAll bool
	ensureNL bool
	tabSize  int
}

func defaultSyntaxLexerOptions() SyntaxLexerOptions {
	return SyntaxLexerOptions{stripNL: true, ensureNL: true}
}

// SyntaxLexerOption configures a lexer created with [SyntaxGetLexer].
type SyntaxLexerOption func(*SyntaxLexerOptions) //nolint:revive // exported name mirrors rich.syntax.

// WithSyntaxLexerStripNL sets the stripnl lexer option (default true).
func WithSyntaxLexerStripNL(strip bool) SyntaxLexerOption {
	return func(options *SyntaxLexerOptions) { options.stripNL = strip }
}

// WithSyntaxLexerEnsureNL sets the ensurenl lexer option (default true).
func WithSyntaxLexerEnsureNL(ensure bool) SyntaxLexerOption {
	return func(options *SyntaxLexerOptions) { options.ensureNL = ensure }
}

// WithSyntaxLexerTabSize sets the tabsize lexer option (default 0, no
// expansion).
func WithSyntaxLexerTabSize(tabSize int) SyntaxLexerOption {
	return func(options *SyntaxLexerOptions) { options.tabSize = tabSize }
}

// preprocess applies Pygments' _preprocess_lexer_input to text.
func (o SyntaxLexerOptions) preprocess(text string) string {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if o.stripAll {
		text = strings.TrimFunc(text, py.IsSpace)
	} else if o.stripNL {
		text = strings.Trim(text, "\n")
	}
	if o.tabSize > 0 {
		text = SyntaxExpandTabs(text, o.tabSize)
	}
	if o.ensureNL && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text
}

// syntaxExpandTabs mirrors Python's str.expandtabs.
func SyntaxExpandTabs(s string, tabSize int) string { //nolint:revive // exported name mirrors rich.syntax.
	if !strings.Contains(s, "\t") {
		return s
	}
	var builder strings.Builder
	builder.Grow(len(s))
	column := 0
	for _, r := range s {
		switch r {
		case '\t':
			if tabSize > 0 {
				count := tabSize - column%tabSize
				builder.WriteString(strings.Repeat(" ", count))
				column += count
			}
		case '\n', '\r':
			builder.WriteRune(r)
			column = 0
		default:
			builder.WriteRune(r)
			column++
		}
	}
	return builder.String()
}

const (
	synSegConsume uint8 = iota
	synSegLookaheadPos
	synSegLookaheadNeg
	synSegLookbehindPos
	synSegLookbehindNeg
	synSegHeredoc
	synSegPHPHeredoc
	synSegLuaLongComment
	synSegLuaLongString
)

const (
	synActNone uint8 = iota
	synActToken
	synActByGroups
	synActUsing
	synActMarkdownCodeBlock
)

const (
	synNextNone uint8 = iota
	synNextPushList
	synNextPop
	synNextPushCur
)

// synSegSpec describes one segment of a translated lexer rule pattern.
type synSegSpec struct {
	kind   uint8
	any    string
	start  string
	bol    string
	mid    string
	groups int
}

// synActionSpec describes a lexer rule action.
type synActionSpec struct {
	kind   uint8
	token  TokenType
	groups []synActionSpec
	lexer  string
	stack  []string
}

// synNextSpec describes a lexer state transition.
type synNextSpec struct {
	kind   uint8
	n      int
	states []string
}

// synRuleSpec is a single lexer rule: pattern segments, action and state
// transition.
type synRuleSpec struct {
	action synActionSpec
	next   synNextSpec
	segs   []synSegSpec
}

// syntaxLexerSpec describes a regex lexer.
type syntaxLexerSpec struct {
	Name      string
	Aliases   []string
	Filenames []string
	States    map[string][]synRuleSpec
}

var synNoAction = synActionSpec{}

func synTok(t TokenType) synActionSpec {
	return synActionSpec{kind: synActToken, token: t}
}

func synBy(actions ...synActionSpec) synActionSpec {
	return synActionSpec{kind: synActByGroups, groups: actions}
}

func synUse(lexer string) synActionSpec {
	return synActionSpec{kind: synActUsing, lexer: lexer}
}

func synUseSelf() synActionSpec {
	return synActionSpec{kind: synActUsing}
}

// synMarkdownCodeBlock is the action of the Pygments MarkdownLexer
// _handle_codeblock callback: it emits the fence markup and highlights the
// fenced code with the lexer named by the language (or as a plain string).
func synMarkdownCodeBlock() synActionSpec {
	return synActionSpec{kind: synActMarkdownCodeBlock}
}

func synUseSelfStack(stack ...string) synActionSpec {
	return synActionSpec{kind: synActUsing, stack: stack}
}

var synNoNext = synNextSpec{}

func synPushList(states ...string) synNextSpec {
	return synNextSpec{kind: synNextPushList, states: states}
}

func synPop(n int) synNextSpec {
	return synNextSpec{kind: synNextPop, n: n}
}

func synPushCur() synNextSpec {
	return synNextSpec{kind: synNextPushCur}
}

func synSegAny(pattern string, groups int) synSegSpec {
	return synSegSpec{kind: synSegConsume, any: pattern, groups: groups}
}

func synSegAnchored(start, bol, mid string, groups int) synSegSpec {
	return synSegSpec{kind: synSegConsume, start: start, bol: bol, mid: mid, groups: groups}
}

func synSegLookahead(positive bool, pattern string) synSegSpec {
	kind := synSegLookaheadNeg
	if positive {
		kind = synSegLookaheadPos
	}
	return synSegSpec{kind: kind, any: pattern}
}

// synLookbehindDotPattern matches a literal dot at the end of a lookbehind
// window.
const synLookbehindDotPattern = `(?m)(?:\.)`

// synSegLookbehind matches a negative lookbehind for a dot, the lookbehind
// form used by the built-in lexer rules.
func synSegLookbehind() synSegSpec {
	return synSegSpec{kind: synSegLookbehindNeg, any: synLookbehindDotPattern}
}

// synSegBashHeredoc matches a Bash here-document (<<EOF ... EOF), the rule
// Pygments expresses with a backreference (which Go regexp does not support).
func synSegBashHeredoc() synSegSpec {
	return synSegSpec{kind: synSegHeredoc}
}

// synSegPHPHeredoc matches a PHP heredoc/nowdoc (<<<EOT ... EOT), which
// Pygments expresses with backreferences to the optional quote and the
// delimiter identifier.
func synSegPHPHeredocSpec() synSegSpec {
	return synSegSpec{kind: synSegPHPHeredoc, groups: 7}
}

// synSegLuaLongComment matches a Lua long comment (--[=[ ... ]=]), which
// Pygments expresses with a backreference to the level.
func synSegLuaLongCommentSpec() synSegSpec {
	return synSegSpec{kind: synSegLuaLongComment}
}

// synSegLuaLongString matches a Lua long string ([=[ ... ]=]), which Pygments
// expresses with a backreference to the level.
func synSegLuaLongStringSpec() synSegSpec {
	return synSegSpec{kind: synSegLuaLongString}
}

func synRule(action synActionSpec, next synNextSpec, segs ...synSegSpec) synRuleSpec {
	return synRuleSpec{action: action, next: next, segs: segs}
}

type synCompiledSeg struct {
	kind        uint8
	reAny       *regexp.Regexp
	reStart     *regexp.Regexp
	reBol       *regexp.Regexp
	reMid       *regexp.Regexp
	reAnyFull   *regexp.Regexp
	reStartFull *regexp.Regexp
	reBolFull   *regexp.Regexp
	reMidFull   *regexp.Regexp
	lbRe        *regexp.Regexp
	groupOffset int
	groups      int
}

type synCompiledRule struct {
	segs        []synCompiledSeg
	action      synActionSpec
	next        synNextSpec
	totalGroups int
}

type synCompiledLexer struct {
	spec   *syntaxLexerSpec
	states map[string][]synCompiledRule
}

func mustCompileSynRegex(pattern string) *regexp.Regexp {
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(fmt.Sprintf("rich: invalid syntax lexer regex %q: %v", pattern, err))
	}
	return re
}

func compileSyntaxLexer(spec *syntaxLexerSpec) *synCompiledLexer {
	lexer := &synCompiledLexer{
		spec:   spec,
		states: make(map[string][]synCompiledRule, len(spec.States)),
	}
	for stateName, rules := range spec.States {
		compiled := make([]synCompiledRule, 0, len(rules))
		for _, rule := range rules {
			compiledRule := synCompiledRule{action: rule.action, next: rule.next}
			offset := 1
			total := 0
			for _, seg := range rule.segs {
				compiledSeg := synCompiledSeg{kind: seg.kind, groupOffset: offset, groups: seg.groups}
				switch seg.kind {
				case synSegConsume:
					if seg.any != "" {
						compiledSeg.reAny = mustCompileSynRegex(seg.any)
						compiledSeg.reAnyFull = mustCompileSynRegex(`\A` + seg.any + `\z`)
					} else {
						compiledSeg.reStart = mustCompileSynRegex(seg.start)
						compiledSeg.reBol = mustCompileSynRegex(seg.bol)
						compiledSeg.reMid = mustCompileSynRegex(seg.mid)
						compiledSeg.reStartFull = mustCompileSynRegex(`\A` + seg.start + `\z`)
						compiledSeg.reBolFull = mustCompileSynRegex(`\A` + seg.bol + `\z`)
						compiledSeg.reMidFull = mustCompileSynRegex(`\A` + seg.mid + `\z`)
					}
				case synSegLookaheadPos, synSegLookaheadNeg:
					compiledSeg.reAny = mustCompileSynRegex(`\A` + seg.any)
				case synSegLookbehindPos, synSegLookbehindNeg:
					compiledSeg.lbRe = mustCompileSynRegex(`(?:` + seg.any + `)\z`)
				}
				offset += seg.groups
				total += seg.groups
				compiledRule.segs = append(compiledRule.segs, compiledSeg)
			}
			compiledRule.totalGroups = total
			compiled = append(compiled, compiledRule)
		}
		lexer.states[stateName] = compiled
	}
	return lexer
}

// segRegex picks the regex variant for a consume segment starting at cur.
func (r *synCompiledRule) segRegex(seg *synCompiledSeg, full bool, text string, cur int) *regexp.Regexp {
	if seg.reAny != nil {
		if full {
			return seg.reAnyFull
		}
		return seg.reAny
	}
	isStart := cur == 0
	isBol := cur == 0 || text[cur-1] == '\n'
	switch {
	case isStart:
		if full {
			return seg.reStartFull
		}
		return seg.reStart
	case isBol:
		if full {
			return seg.reBolFull
		}
		return seg.reBol
	default:
		if full {
			return seg.reMidFull
		}
		return seg.reMid
	}
}

func (r *synCompiledRule) fillGroups(seg *synCompiledSeg, base int, m []int, groups []int) {
	for g := 1; g <= seg.groups; g++ {
		if 2*g+1 >= len(m) {
			break
		}
		global := seg.groupOffset + g - 1
		if 2*global+1 >= len(groups) {
			break
		}
		if m[2*g] >= 0 {
			groups[2*global] = base + m[2*g]
			groups[2*global+1] = base + m[2*g+1]
		}
	}
}

// match tries to match the rule at pos. It fills groups (length
// 2*(totalGroups+1)) with absolute [start, end] pairs, or -1 for groups that
// did not participate, and returns the end position of the match.
//
// The matcher backtracks over consume segments when a later segment (usually
// a lookahead) fails, emulating the backtracking behaviour of Python's re
// module for the subset of patterns used by Pygments lexers.
func (r *synCompiledRule) match(text string, pos int, groups []int) (int, bool) {
	for index := range groups {
		groups[index] = -1
	}
	return r.matchFrom(text, 0, pos, groups)
}

func (r *synCompiledRule) matchFrom(text string, segIndex, cur int, groups []int) (int, bool) {
	if segIndex >= len(r.segs) {
		return cur, true
	}
	seg := &r.segs[segIndex]
	switch seg.kind {
	case synSegHeredoc:
		return r.matchBashHeredocSeg(text, segIndex, cur, groups)
	case synSegPHPHeredoc:
		return r.matchPHPHeredocSeg(text, segIndex, seg, cur, groups)
	case synSegLuaLongComment:
		return r.matchLuaLongSeg(text, segIndex, cur, groups, true)
	case synSegLuaLongString:
		return r.matchLuaLongSeg(text, segIndex, cur, groups, false)
	case synSegConsume:
		return r.matchConsumeSeg(text, segIndex, seg, cur, groups)
	case synSegLookaheadPos, synSegLookaheadNeg:
		return r.matchLookaheadSeg(text, segIndex, seg, cur, groups)
	case synSegLookbehindPos, synSegLookbehindNeg:
		return r.matchLookbehindSeg(text, segIndex, seg, cur, groups)
	}
	return 0, false
}

// matchBashHeredocSeg matches a Bash here-document segment and continues with
// the remaining segments.
func (r *synCompiledRule) matchBashHeredocSeg(text string, segIndex, cur int, groups []int) (int, bool) {
	end, ok := synMatchBashHeredoc(text, cur)
	if !ok {
		return 0, false
	}
	return r.matchFrom(text, segIndex+1, end, groups)
}

// matchPHPHeredocSeg matches a PHP heredoc segment, fills its seven capture
// groups and continues with the remaining segments.
func (r *synCompiledRule) matchPHPHeredocSeg(text string, segIndex int, seg *synCompiledSeg, cur int, groups []int) (int, bool) {
	end, spans, ok := synMatchPHPHeredoc(text, cur)
	if !ok {
		return 0, false
	}
	for index, span := range spans {
		if span[0] < 0 {
			continue
		}
		groupIndex := 2 * (seg.groupOffset + index)
		if groupIndex+1 < len(groups) {
			groups[groupIndex] = span[0]
			groups[groupIndex+1] = span[1]
		}
	}
	return r.matchFrom(text, segIndex+1, end, groups)
}

// matchLuaLongSeg matches a Lua long comment or long string segment and
// continues with the remaining segments.
func (r *synCompiledRule) matchLuaLongSeg(text string, segIndex, cur int, groups []int, comment bool) (int, bool) {
	end, ok := synMatchLuaLongBracket(text, cur, comment)
	if !ok {
		return 0, false
	}
	return r.matchFrom(text, segIndex+1, end, groups)
}

// matchAfterGroup fills the capture groups of seg and continues matching at
// nextSegIndex. Groups are restored when the continuation fails.
func (r *synCompiledRule) matchAfterGroup(text string, nextSegIndex, groupBase, nextPos int, seg *synCompiledSeg, m []int, hit bool, groups []int) (int, bool) {
	saved := append([]int(nil), groups...)
	if hit {
		r.fillGroups(seg, groupBase, m, groups)
	}
	if end, ok := r.matchFrom(text, nextSegIndex, nextPos, groups); ok {
		return end, true
	}
	copy(groups, saved)
	return 0, false
}

// matchConsumeSeg matches a consume segment. If a later segment fails it
// backtracks over shorter or longer full matches of this segment, emulating
// Python's re backtracking.
func (r *synCompiledRule) matchConsumeSeg(text string, segIndex int, seg *synCompiledSeg, cur int, groups []int) (int, bool) {
	re := r.segRegex(seg, false, text, cur)
	m := re.FindStringSubmatchIndex(text[cur:])
	if m == nil || m[0] != 0 {
		return 0, false
	}
	firstEnd := cur + m[1]
	if segIndex == len(r.segs)-1 {
		r.fillGroups(seg, cur, m, groups)
		return firstEnd, true
	}
	if end, ok := r.matchAfterGroup(text, segIndex+1, cur, firstEnd, seg, m, true, groups); ok {
		return end, true
	}
	// Backtrack: try other lengths of this segment that the pattern can
	// match in full, in the order Python's backtracking would try them.
	fullRe, candidates := r.consumeBacktrackCandidates(seg, text, cur, firstEnd)
	rest := text[cur:]
	for _, k := range candidates {
		sub := fullRe.FindStringSubmatchIndex(rest[:k])
		if sub == nil {
			continue
		}
		if end, ok := r.matchAfterGroup(text, segIndex+1, cur, cur+k, seg, sub, true, groups); ok {
			return end, true
		}
	}
	return 0, false
}

// consumeBacktrackCandidates returns the other lengths of text[cur:] that the
// segment's full-match regex can match, ordered the way Python's backtracking
// would try them.
func (r *synCompiledRule) consumeBacktrackCandidates(seg *synCompiledSeg, text string, cur, firstEnd int) (*regexp.Regexp, []int) {
	fullRe := r.segRegex(seg, true, text, cur)
	rest := text[cur:]
	firstLen := firstEnd - cur
	candidates := make([]int, 0, 8)
	maxLen := firstLen
	for k := 0; k <= len(rest); k++ {
		if k == firstLen {
			continue
		}
		if fullRe.MatchString(rest[:k]) {
			candidates = append(candidates, k)
			if k > maxLen {
				maxLen = k
			}
		}
	}
	if firstLen == maxLen && maxLen > 0 {
		// The pattern's first choice was the longest: greedy quantifiers
		// backtrack towards shorter matches.
		sort.Slice(candidates, func(i, j int) bool { return candidates[i] > candidates[j] })
	} else {
		sort.Ints(candidates)
	}
	return fullRe, candidates
}

// matchLookaheadSeg matches a positive or negative lookahead segment.
func (r *synCompiledRule) matchLookaheadSeg(text string, segIndex int, seg *synCompiledSeg, cur int, groups []int) (int, bool) {
	m := seg.reAny.FindStringSubmatchIndex(text[cur:])
	hit := m != nil && m[0] == 0
	switch seg.kind {
	case synSegLookaheadPos:
		if !hit {
			return 0, false
		}
	case synSegLookaheadNeg:
		if hit {
			return 0, false
		}
	}
	return r.matchAfterGroup(text, segIndex+1, cur, cur, seg, m, hit, groups)
}

// matchLookbehindSeg matches a positive or negative lookbehind segment.
func (r *synCompiledRule) matchLookbehindSeg(text string, segIndex int, seg *synCompiledSeg, cur int, groups []int) (int, bool) {
	tail := text[:cur]
	tailStart := 0
	if len(tail) > 512 {
		tailStart = len(tail) - 512
		tail = text[tailStart:cur]
	}
	m := seg.lbRe.FindStringSubmatchIndex(tail)
	hit := m != nil
	switch seg.kind {
	case synSegLookbehindPos:
		if !hit {
			return 0, false
		}
	case synSegLookbehindNeg:
		if hit {
			return 0, false
		}
	}
	return r.matchAfterGroup(text, segIndex+1, tailStart, cur, seg, m, hit, groups)
}

// synMatchBashHeredoc matches the Pygments BashLexer rule
// `<<-?\s*(\'?)\\?(\w+)[\w\W]+?\2` at cur without a regex backreference.
func synMatchBashHeredoc(text string, cur int) (int, bool) {
	length := len(text)
	if cur+2 > length || text[cur] != '<' || text[cur+1] != '<' {
		return 0, false
	}
	pos := cur + 2
	if pos < length && text[pos] == '-' {
		pos++
	}
	for pos < length {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if !unicode.IsSpace(r) {
			break
		}
		pos += size
	}
	if pos < length && text[pos] == '\'' {
		pos++
	}
	if pos < length && text[pos] == '\\' {
		pos++
	}
	delimStart := pos
	for pos < length {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		pos += size
	}
	if pos == delimStart {
		return 0, false
	}
	delimiter := text[delimStart:pos]
	// [\w\W]+? requires at least one character before the closing delimiter.
	if pos >= length {
		return 0, false
	}
	_, firstSize := utf8.DecodeRuneInString(text[pos:])
	search := pos + firstSize
	if search > length {
		return 0, false
	}
	index := strings.Index(text[search:], delimiter)
	if index < 0 {
		return 0, false
	}
	return search + index + len(delimiter), true
}

func synPHPIdentStart(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r >= 0x80
}

func synPHPIdentContinue(r rune) bool {
	return synPHPIdentStart(r) || (r >= '0' && r <= '9')
}

// synMatchPHPHeredoc matches a PHP heredoc/nowdoc at cur. It returns the end
// position and the spans of the seven capturing groups of Pygments' rule
// (<<<)(quote?)(ident)(quote newline body newline indent)(ident)(;?)(newline).
func synMatchPHPHeredoc(text string, cur int) (int, [7][2]int, bool) {
	var spans [7][2]int
	for index := range spans {
		spans[index] = [2]int{-1, -1}
	}
	length := len(text)
	if cur+3 > length || text[cur:cur+3] != "<<<" {
		return 0, spans, false
	}
	index := cur + 3
	quoteStart := index
	quote := byte(0)
	if index < length && (text[index] == '\'' || text[index] == '"') {
		quote = text[index]
		index++
	}
	identStart := index
	if index >= length {
		return 0, spans, false
	}
	r, size := utf8.DecodeRuneInString(text[index:])
	if !synPHPIdentStart(r) {
		return 0, spans, false
	}
	index += size
	for index < length {
		r, size = utf8.DecodeRuneInString(text[index:])
		if !synPHPIdentContinue(r) {
			break
		}
		index += size
	}
	identEnd := index
	if quote != 0 {
		if index >= length || text[index] != quote {
			return 0, spans, false
		}
		index++
	}
	if index >= length || text[index] != '\n' {
		return 0, spans, false
	}
	openNewline := index
	identifier := text[identStart:identEnd]
	bodyStart := identEnd
	for search := openNewline + 1; search < length; {
		offset := strings.IndexByte(text[search:], '\n')
		if offset < 0 {
			break
		}
		newline := search + offset
		pos := newline + 1
		for pos < length {
			r, size = utf8.DecodeRuneInString(text[pos:])
			if !unicode.IsSpace(r) {
				break
			}
			pos += size
		}
		if pos+len(identifier) <= length && strings.EqualFold(text[pos:pos+len(identifier)], identifier) {
			terminatorEnd := pos + len(identifier)
			afterSemicolon := terminatorEnd
			if afterSemicolon < length && text[afterSemicolon] == ';' {
				afterSemicolon++
			}
			if afterSemicolon < length && text[afterSemicolon] == '\n' {
				spans[0] = [2]int{cur, cur + 3}
				spans[1] = [2]int{quoteStart, identStart}
				spans[2] = [2]int{identStart, identEnd}
				spans[3] = [2]int{bodyStart, pos}
				spans[4] = [2]int{pos, terminatorEnd}
				spans[5] = [2]int{terminatorEnd, afterSemicolon}
				spans[6] = [2]int{afterSemicolon, afterSemicolon + 1}
				return afterSemicolon + 1, spans, true
			}
		}
		search = newline + 1
	}
	return 0, spans, false
}

// synMatchLuaLongBracket matches a Lua long comment (--[=*[ ... ]=*]) or long
// string ([=*[ ... ]=*]) at cur, where the closing bracket has the same number
// of '=' characters as the opening bracket.
func synMatchLuaLongBracket(text string, cur int, comment bool) (int, bool) {
	length := len(text)
	start := cur
	if comment {
		if cur+2 > length || text[cur] != '-' || text[cur+1] != '-' {
			return 0, false
		}
		start = cur + 2
	}
	if start >= length || text[start] != '[' {
		return 0, false
	}
	index := start + 1
	for index < length && text[index] == '=' {
		index++
	}
	if index >= length || text[index] != '[' {
		return 0, false
	}
	level := index - start - 1
	for position := index + 1; position < length; position++ {
		if text[position] != ']' {
			continue
		}
		cursor := position + 1
		equals := 0
		for cursor < length && text[cursor] == '=' {
			equals++
			cursor++
		}
		if equals == level && cursor < length && text[cursor] == ']' {
			return cursor + 1, true
		}
	}
	return 0, false
}

func synApplyNext(stack *[]string, next synNextSpec) {
	switch next.kind {
	case synNextPushList:
		for _, state := range next.states {
			switch state {
			case "#pop":
				if len(*stack) > 1 {
					*stack = (*stack)[:len(*stack)-1]
				}
			case "#push":
				*stack = append(*stack, (*stack)[len(*stack)-1])
			default:
				*stack = append(*stack, state)
			}
		}
	case synNextPop:
		n := next.n
		if n < 1 {
			return
		}
		if n >= len(*stack) {
			*stack = (*stack)[:1]
		} else {
			*stack = (*stack)[:len(*stack)-n]
		}
	case synNextPushCur:
		*stack = append(*stack, (*stack)[len(*stack)-1])
	}
}

// tokenize runs the lexer state machine over text (which must already be
// preprocessed) starting with initialStack (defaults to ["root"]).
func (l *synCompiledLexer) tokenize(text string, initialStack []string) []SyntaxToken {
	stack := make([]string, 0, 8)
	if len(initialStack) == 0 {
		stack = append(stack, synStateRoot)
	} else {
		stack = append(stack, initialStack...)
	}
	out := make([]SyntaxToken, 0, 64)
	pos := 0
	length := len(text)
	var groups []int
	idle := 0
	for {
		state := stack[len(stack)-1]
		rules := l.states[state]
		matched := false
		for index := range rules {
			rule := &rules[index]
			need := 2 * (rule.totalGroups + 1)
			if cap(groups) < need {
				groups = make([]int, need)
			} else {
				groups = groups[:need]
			}
			end, ok := rule.match(text, pos, groups)
			if !ok {
				continue
			}
			matched = true
			l.applyAction(rule.action, text, pos, end, groups, &out)
			oldPos := pos
			pos = end
			synApplyNext(&stack, rule.next)
			if pos == oldPos {
				idle++
				if idle > 1000 {
					return out
				}
			} else {
				idle = 0
			}
			break
		}
		if matched {
			continue
		}
		if pos >= length {
			break
		}
		if text[pos] == '\n' {
			stack = stack[:0]
			stack = append(stack, synStateRoot)
			out = append(out, SyntaxToken{Type: TokenWhitespace, Text: "\n"})
			pos++
			continue
		}
		_, size := utf8.DecodeRuneInString(text[pos:])
		if size == 0 {
			break
		}
		out = append(out, SyntaxToken{Type: TokenError, Text: text[pos : pos+size]})
		pos += size
	}
	return out
}

func (l *synCompiledLexer) applyAction(action synActionSpec, text string, pos, end int, groups []int, out *[]SyntaxToken) {
	switch action.kind {
	case synActNone:
	case synActToken:
		*out = append(*out, SyntaxToken{Type: action.token, Text: text[pos:end]})
	case synActByGroups:
		for index, groupAction := range action.groups {
			group := index + 1
			if groupAction.kind == synActNone {
				continue
			}
			if 2*group+1 >= len(groups) {
				continue
			}
			start, stop := groups[2*group], groups[2*group+1]
			if start < 0 || stop < 0 {
				continue
			}
			switch groupAction.kind {
			case synActToken:
				if stop > start {
					*out = append(*out, SyntaxToken{Type: groupAction.token, Text: text[start:stop]})
				}
			case synActUsing:
				l.applyUsing(groupAction, text[start:stop], out)
			case synActByGroups:
				l.applyAction(groupAction, text, start, stop, groups, out)
			}
		}
	case synActUsing:
		l.applyUsing(action, text[pos:end], out)
	case synActMarkdownCodeBlock:
		l.applyMarkdownCodeBlock(text, groups, out)
	}
}

// synGroupString returns the text of capturing group g (1-based) and whether
// it participated in the match.
func synGroupString(text string, groups []int, g int) (string, bool) {
	if g < 0 || 2*g+1 >= len(groups) {
		return "", false
	}
	start, stop := groups[2*g], groups[2*g+1]
	if start < 0 || stop < 0 || start > stop || stop > len(text) {
		return "", false
	}
	return text[start:stop], true
}

func (l *synCompiledLexer) applyMarkdownCodeBlock(text string, groups []int, out *[]SyntaxToken) {
	// Group indices match Pygments MarkdownLexer's _handle_codeblock regex:
	// initial=1, lang=2, afterlang=3, whitespace=4, extra=5, newline=6,
	// code=7, (unnamed inner group=8), terminator=9.
	initial, _ := synGroupString(text, groups, 1)
	*out = append(*out, SyntaxToken{Type: TokenStringBacktick, Text: initial})
	lang, _ := synGroupString(text, groups, 2)
	*out = append(*out, SyntaxToken{Type: TokenStringBacktick, Text: lang})
	if _, ok := synGroupString(text, groups, 3); ok {
		if whitespace, ok := synGroupString(text, groups, 4); ok {
			*out = append(*out, SyntaxToken{Type: TokenWhitespace, Text: whitespace})
		}
		if extra, ok := synGroupString(text, groups, 5); ok {
			*out = append(*out, SyntaxToken{Type: TokenText, Text: extra})
		}
	}
	if newline, ok := synGroupString(text, groups, 6); ok {
		*out = append(*out, SyntaxToken{Type: TokenWhitespace, Text: newline})
	}
	code, _ := synGroupString(text, groups, 7)
	lexerName := strings.TrimSpace(lang)
	var embedded SyntaxLexer
	if lexerName != "" {
		embedded = SyntaxGetLexer(lexerName)
	}
	if embedded == nil {
		*out = append(*out, SyntaxToken{Type: TokenString, Text: code})
	} else {
		*out = append(*out, embedded.GetTokens(code)...)
	}
	terminator, _ := synGroupString(text, groups, 9)
	*out = append(*out, SyntaxToken{Type: TokenStringBacktick, Text: terminator})
}

func (l *synCompiledLexer) applyUsing(action synActionSpec, text string, out *[]SyntaxToken) {
	stack := action.stack
	target := action.lexer
	var lexer *synCompiledLexer
	if target == "" {
		lexer = l
	} else {
		reg := lookupSyntaxLexerRegistration(target)
		if reg == nil {
			lexer = l
		} else {
			switch reg.kind {
			case syntaxLexerKindText:
				if text != "" {
					*out = append(*out, SyntaxToken{Type: TokenText, Text: text})
				}
				return
			case syntaxLexerKindJSON:
				if text != "" {
					*out = append(*out, syntaxJSONTokenize(text)...)
				}
				return
			default:
				lexer = compiledSyntaxLexer(reg.spec)
			}
		}
	}
	*out = append(*out, lexer.tokenize(text, stack)...)
}

const (
	syntaxLexerKindRegex uint8 = iota
	syntaxLexerKindText
	syntaxLexerKindJSON
)

type syntaxLexerRegistration struct {
	spec *syntaxLexerSpec
	kind uint8
}

var (
	syntaxLexerRegistryOnce sync.Once
	syntaxLexerRegistry     map[string]*syntaxLexerRegistration
	syntaxCompiledMu        sync.Mutex
	syntaxCompiledCache     = map[*syntaxLexerSpec]*synCompiledLexer{}
)

func compiledSyntaxLexer(spec *syntaxLexerSpec) *synCompiledLexer {
	syntaxCompiledMu.Lock()
	defer syntaxCompiledMu.Unlock()
	if compiled, ok := syntaxCompiledCache[spec]; ok {
		return compiled
	}
	compiled := compileSyntaxLexer(spec)
	syntaxCompiledCache[spec] = compiled
	return compiled
}

func initSyntaxLexerRegistry() {
	syntaxLexerRegistryOnce.Do(func() {
		syntaxLexerRegistry = make(map[string]*syntaxLexerRegistration, 128)
		add := func(spec *syntaxLexerSpec, kind uint8) {
			reg := &syntaxLexerRegistration{spec: spec, kind: kind}
			for _, alias := range spec.Aliases {
				syntaxLexerRegistry[strings.ToLower(alias)] = reg
			}
		}
		for _, spec := range syntaxLexerSpecs {
			add(spec, syntaxLexerKindRegex)
		}
		add(&syntaxLexerSpec{
			Name:    "Text only",
			Aliases: []string{synAliasText},
		}, syntaxLexerKindText)
		add(&syntaxLexerSpec{
			Name:      "JSON",
			Aliases:   []string{synAliasJSON, "json-object"},
			Filenames: []string{"*.json", "*.jsonl", "*.ndjson", "Pipfile.lock", "*.module", "*.xc"},
		}, syntaxLexerKindJSON)
		htmlSpec := syntaxLexerSpecs[synAliasHTML]
		if htmlSpec != nil {
			rhtml := &syntaxLexerSpec{
				Name:      "RHTML",
				Aliases:   []string{synAliasRHTML, "html+erb", "html+ruby"},
				Filenames: []string{"*.rhtml"},
				States:    htmlSpec.States,
			}
			add(rhtml, syntaxLexerKindRegex)
			djangoFilenames := append([]string{}, htmlSpec.Filenames...)
			djangoFilenames = append(djangoFilenames, "*.html.j2", "*.htm.j2", "*.xhtml.j2", "*.html.jinja2", "*.htm.jinja2", "*.xhtml.jinja2")
			django := &syntaxLexerSpec{
				Name:      "HTML+Django/Jinja",
				Aliases:   []string{synAliasHTMLDjango, "html+jinja", "htmldjango"},
				Filenames: djangoFilenames,
				States:    htmlSpec.States,
			}
			add(django, syntaxLexerKindRegex)
		}
	})
}

func lookupSyntaxLexerRegistration(name string) *syntaxLexerRegistration {
	initSyntaxLexerRegistry()
	return syntaxLexerRegistry[strings.ToLower(name)]
}

// syntaxRegexLexerInstance is a lexer instance backed by a compiled regex
// lexer.
type syntaxRegexLexerInstance struct {
	spec     *syntaxLexerSpec
	compiled *synCompiledLexer
	opts     SyntaxLexerOptions
}

func (l *syntaxRegexLexerInstance) LexerName() string { return l.spec.Name }

func (l *syntaxRegexLexerInstance) LexerAliases() []string {
	return append([]string(nil), l.spec.Aliases...)
}

var (
	synPHPBuiltinOnce sync.Once
	synPHPBuiltinSet  map[string]struct{}
)

func syntaxIsPHPBuiltin(name string) bool {
	synPHPBuiltinOnce.Do(func() {
		fields := strings.Fields(synPHPBuiltinFunctionNames)
		synPHPBuiltinSet = make(map[string]struct{}, len(fields))
		for _, field := range fields {
			synPHPBuiltinSet[field] = struct{}{}
		}
	})
	_, ok := synPHPBuiltinSet[name]
	return ok
}

func (l *syntaxRegexLexerInstance) GetTokens(code string) []SyntaxToken {
	text := l.opts.preprocess(code)
	tokens := l.compiled.tokenize(text, nil)
	if l.spec.Name == "PHP" {
		// Mirrors PhpLexer.get_tokens_unprocessed's function name highlighting.
		for index := range tokens {
			if tokens[index].Type == TokenNameOther && syntaxIsPHPBuiltin(tokens[index].Text) {
				tokens[index].Type = TokenNameBuiltin
			}
		}
	}
	return tokens
}

// syntaxTextLexer is the plain text lexer (Pygments TextLexer).
type syntaxTextLexer struct {
	opts SyntaxLexerOptions
}

func (l *syntaxTextLexer) LexerName() string { return "Text only" }

func (l *syntaxTextLexer) LexerAliases() []string { return []string{synAliasText} }

func (l *syntaxTextLexer) GetTokens(code string) []SyntaxToken {
	text := l.opts.preprocess(code)
	return []SyntaxToken{{Type: TokenText, Text: text}}
}

// syntaxJSONLexer is the JSON lexer (Pygments JsonLexer).
type syntaxJSONLexer struct {
	opts SyntaxLexerOptions
}

func (l *syntaxJSONLexer) LexerName() string { return "JSON" }

func (l *syntaxJSONLexer) LexerAliases() []string { return []string{synAliasJSON, "json-object"} }

func (l *syntaxJSONLexer) GetTokens(code string) []SyntaxToken {
	text := l.opts.preprocess(code)
	return syntaxJSONTokenize(text)
}

// SyntaxGetLexer returns a lexer by name or alias, or nil when the lexer is
// not known (Pygments' ClassNotFound). Options configure the common Pygments
// lexer options; the defaults are stripnl=true, ensurenl=true, tabsize=0.
func SyntaxGetLexer(name string, opts ...SyntaxLexerOption) SyntaxLexer { //nolint:revive // exported name mirrors rich.syntax.
	if name == "" {
		return nil
	}
	initSyntaxLexerRegistry()
	reg, ok := syntaxLexerRegistry[strings.ToLower(name)]
	if !ok {
		return nil
	}
	options := defaultSyntaxLexerOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	switch reg.kind {
	case syntaxLexerKindText:
		return &syntaxTextLexer{opts: options}
	case syntaxLexerKindJSON:
		return &syntaxJSONLexer{opts: options}
	default:
		return &syntaxRegexLexerInstance{spec: reg.spec, compiled: compiledSyntaxLexer(reg.spec), opts: options}
	}
}

func isJSONHex(character rune) bool {
	return (character >= '0' && character <= '9') || (character >= 'a' && character <= 'f') || (character >= 'A' && character <= 'F')
}

func isJSONWhitespace(character rune) bool {
	return character == ' ' || character == '\n' || character == '\r' || character == '\t'
}

// syntaxJSONQueueItem is a token buffered while a JSON string literal is
// completed, so that a following colon can retag it as an object tag name.
type syntaxJSONQueueItem struct {
	typ  TokenType
	text string
}

// syntaxJSONTokenizer holds the state of the JSON lexer state machine.
type syntaxJSONTokenizer struct {
	runes                        []rune
	out                          []SyntaxToken
	queue                        []syntaxJSONQueueItem
	start                        int
	inString                     bool
	inEscape                     bool
	inUnicodeEscape              int
	inWhitespace                 bool
	inConstant                   bool
	inNumber                     bool
	inFloat                      bool
	inPunctuation                bool
	inCommentSingle              bool
	inCommentMultiline           bool
	expectingSecondCommentOpener bool
	expectingSecondCommentCloser bool
}

func (t *syntaxJSONTokenizer) emit(typ TokenType, value string) {
	t.out = append(t.out, SyntaxToken{Type: typ, Text: value})
}

func (t *syntaxJSONTokenizer) flushQueue() {
	for _, item := range t.queue {
		t.emit(item.typ, item.text)
	}
	t.queue = t.queue[:0]
}

// flushQueueTagged emits buffered tokens, turning string keys that precede a
// colon into tag names.
func (t *syntaxJSONTokenizer) flushQueueTagged() {
	for _, item := range t.queue {
		if item.typ == TokenStringDouble {
			t.emit(TokenNameTag, item.text)
		} else {
			t.emit(item.typ, item.text)
		}
	}
	t.queue = t.queue[:0]
}

// appendPending emits the text from start to stop as typ, or buffers it when a
// string key is pending so a following colon can retag it.
func (t *syntaxJSONTokenizer) appendPending(typ TokenType, stop int, includeStop bool) {
	end := stop
	if includeStop {
		end = stop + 1
	}
	value := string(t.runes[t.start:end])
	if len(t.queue) > 0 {
		t.queue = append(t.queue, syntaxJSONQueueItem{typ: typ, text: value})
	} else {
		t.emit(typ, value)
	}
}

// step processes one rune, advancing the tokenizer state for it.
func (t *syntaxJSONTokenizer) step(character rune, stop int) {
	switch {
	case t.inString:
		t.stepString(character, stop)
		return
	case t.inWhitespace:
		if t.stepWhitespace(character, stop) {
			return
		}
	case t.inConstant:
		if t.stepConstant(character, stop) {
			return
		}
	case t.inNumber:
		if t.stepNumber(character, stop) {
			return
		}
	case t.inPunctuation:
		if t.stepPunctuation(character, stop) {
			return
		}
	case t.inCommentSingle:
		if t.stepCommentSingle(character, stop) {
			return
		}
	case t.inCommentMultiline:
		t.stepCommentMultiline(character, stop)
		return
	case t.expectingSecondCommentOpener:
		if t.stepCommentOpener(stop) {
			return
		}
	}
	t.start = stop
	t.stepStart(character)
}

func (t *syntaxJSONTokenizer) stepString(character rune, stop int) {
	switch {
	case t.inUnicodeEscape > 0:
		if isJSONHex(character) {
			t.inUnicodeEscape--
			if t.inUnicodeEscape == 0 {
				t.inEscape = false
			}
		} else {
			t.inUnicodeEscape = 0
			t.inEscape = false
		}
	case t.inEscape:
		if character == 'u' {
			t.inUnicodeEscape = 4
		} else {
			t.inEscape = false
		}
	case character == '\\':
		t.inEscape = true
	case character == '"':
		t.queue = append(t.queue, syntaxJSONQueueItem{TokenStringDouble, string(t.runes[t.start : stop+1])})
		t.inString = false
		t.inEscape = false
		t.inUnicodeEscape = 0
	}
}

func (t *syntaxJSONTokenizer) stepWhitespace(character rune, stop int) bool {
	if isJSONWhitespace(character) {
		return true
	}
	t.appendPending(TokenWhitespace, stop, false)
	t.inWhitespace = false
	return false
}

func (t *syntaxJSONTokenizer) stepConstant(character rune, stop int) bool {
	if strings.ContainsRune("truefalsenull", character) {
		return true
	}
	t.emit(TokenKeywordConstant, string(t.runes[t.start:stop]))
	t.inConstant = false
	return false
}

func (t *syntaxJSONTokenizer) stepNumber(character rune, stop int) bool {
	if (character >= '0' && character <= '9') || character == '-' {
		return true
	}
	if character == '.' || character == 'e' || character == 'E' || character == '+' {
		t.inFloat = true
		return true
	}
	if t.inFloat {
		t.emit(TokenNumberFloat, string(t.runes[t.start:stop]))
	} else {
		t.emit(TokenNumberInteger, string(t.runes[t.start:stop]))
	}
	t.inNumber = false
	t.inFloat = false
	return false
}

func (t *syntaxJSONTokenizer) stepPunctuation(character rune, stop int) bool {
	if character == '{' || character == '}' || character == '[' || character == ']' || character == ',' {
		return true
	}
	t.emit(TokenPunctuation, string(t.runes[t.start:stop]))
	t.inPunctuation = false
	return false
}

func (t *syntaxJSONTokenizer) stepCommentSingle(character rune, stop int) bool {
	if character != '\n' {
		return true
	}
	t.appendPending(TokenCommentSingle, stop, false)
	t.inCommentSingle = false
	return false
}

func (t *syntaxJSONTokenizer) stepCommentMultiline(character rune, stop int) {
	if character == '*' {
		t.expectingSecondCommentCloser = true
		return
	}
	if !t.expectingSecondCommentCloser {
		return
	}
	t.expectingSecondCommentCloser = false
	if character != '/' {
		return
	}
	t.appendPending(TokenCommentMultiline, stop, true)
	t.inCommentMultiline = false
}

func (t *syntaxJSONTokenizer) stepCommentOpener(stop int) bool {
	t.expectingSecondCommentOpener = false
	switch t.runes[stop] {
	case '/':
		t.inCommentSingle = true
		return true
	case '*':
		t.inCommentMultiline = true
		return true
	}
	t.flushQueue()
	t.emit(TokenError, string(t.runes[t.start:stop]))
	return false
}

func (t *syntaxJSONTokenizer) stepStart(character rune) {
	switch {
	case character == '"':
		t.inString = true
	case isJSONWhitespace(character):
		t.inWhitespace = true
	case character == 'f' || character == 'n' || character == 't':
		t.flushQueue()
		t.inConstant = true
	case (character >= '0' && character <= '9') || character == '-':
		t.flushQueue()
		t.inNumber = true
	case character == ':':
		t.flushQueueTagged()
		t.inPunctuation = true
	case character == '{' || character == '}' || character == '[' || character == ']' || character == ',':
		t.flushQueue()
		t.inPunctuation = true
	case character == '/':
		t.expectingSecondCommentOpener = true
	default:
		t.flushQueue()
		t.emit(TokenError, string(character))
	}
}

// finish yields any remaining buffered and unprocessed text.
func (t *syntaxJSONTokenizer) finish() {
	t.flushQueue()
	tail := string(t.runes[t.start:])
	switch {
	case t.inString:
		t.emit(TokenError, tail)
	case t.inFloat:
		t.emit(TokenNumberFloat, tail)
	case t.inNumber:
		t.emit(TokenNumberInteger, tail)
	case t.inConstant:
		t.emit(TokenKeywordConstant, tail)
	case t.inWhitespace:
		t.emit(TokenWhitespace, tail)
	case t.inPunctuation:
		t.emit(TokenPunctuation, tail)
	case t.inCommentSingle:
		t.emit(TokenCommentSingle, tail)
	case t.inCommentMultiline, t.expectingSecondCommentOpener:
		t.emit(TokenError, tail)
	}
}

// syntaxJSONTokenize is a direct port of Pygments' JsonLexer.get_tokens_unprocessed.
func syntaxJSONTokenize(text string) []SyntaxToken {
	tokenizer := &syntaxJSONTokenizer{
		runes: []rune(text),
		out:   make([]SyntaxToken, 0, 16),
		queue: make([]syntaxJSONQueueItem, 0, 4),
	}
	for stop, character := range tokenizer.runes {
		tokenizer.step(character, stop)
	}
	tokenizer.finish()
	return tokenizer.out
}

// SyntaxLineRange is the line_range argument of Syntax: a start and end line
// (both 1-based, inclusive). A nil Start or End indicates an open range in
// that direction.
type SyntaxLineRange struct { //nolint:revive // exported name mirrors rich.syntax.
	Start *int
	End   *int
}

// NewSyntaxLineRange returns a line range from start to end (inclusive).
func NewSyntaxLineRange(start, end int) SyntaxLineRange {
	return SyntaxLineRange{Start: &start, End: &end}
}

type syntaxHighlightRange struct {
	style       geometry.StyleType
	start       SyntaxPosition
	end         SyntaxPosition
	styleBefore bool
}

type SyntaxOptions struct { //nolint:revive // exported name mirrors rich.syntax.
	lexer           any
	theme           any
	dedent          bool
	lineNumbers     bool
	startLine       int
	lineRange       *SyntaxLineRange
	highlightLines  map[int]bool
	codeWidth       *int
	tabSize         int
	wordWrap        bool
	backgroundColor *string
	indentGuides    bool
	padding         [4]int
	encoding        string
}

// SyntaxOption configures a [Syntax] constructed with [NewSyntax] or
// [SyntaxFromPath].
type SyntaxOption func(*SyntaxOptions) //nolint:revive // exported name mirrors rich.syntax.

func DefaultSyntaxOptions() SyntaxOptions {
	return SyntaxOptions{theme: DefaultSyntaxTheme, startLine: 1, tabSize: 4}
}

// WithSyntaxLexer sets the lexer (a lexer name/alias or a [SyntaxLexer]).
func WithSyntaxLexer(lexer any) SyntaxOption {
	return func(options *SyntaxOptions) { options.lexer = lexer }
}

// WithSyntaxTheme sets the syntax theme: a theme name string, a
// [SyntaxTheme], or a [PygmentsStyle].
func WithSyntaxTheme(theme any) SyntaxOption {
	return func(options *SyntaxOptions) { options.theme = theme }
}

// WithSyntaxDedent enables stripping of initial whitespace.
func WithSyntaxDedent(dedent bool) SyntaxOption {
	return func(options *SyntaxOptions) { options.dedent = dedent }
}

// WithSyntaxLineNumbers enables rendering of line numbers.
func WithSyntaxLineNumbers(lineNumbers bool) SyntaxOption {
	return func(options *SyntaxOptions) { options.lineNumbers = lineNumbers }
}

// WithSyntaxStartLine sets the starting number for line numbers.
func WithSyntaxStartLine(startLine int) SyntaxOption {
	return func(options *SyntaxOptions) { options.startLine = startLine }
}

// WithSyntaxLineRange restricts rendering to the lines start to end
// (inclusive, 1-based). A negative value means an open range in that
// direction.
func WithSyntaxLineRange(start, end int) SyntaxOption {
	return func(options *SyntaxOptions) {
		rangeStart := start
		rangeEnd := end
		lr := &SyntaxLineRange{}
		if rangeStart >= 0 {
			lr.Start = &rangeStart
		}
		if rangeEnd >= 0 {
			lr.End = &rangeEnd
		}
		options.lineRange = lr
	}
}

// WithSyntaxLineRangePtrs sets the line range with optional bounds; nil means
// an open range in that direction.
func WithSyntaxLineRangePtrs(start, end *int) SyntaxOption {
	return func(options *SyntaxOptions) {
		lr := &SyntaxLineRange{}
		if start != nil {
			value := *start
			lr.Start = &value
		}
		if end != nil {
			value := *end
			lr.End = &value
		}
		options.lineRange = lr
	}
}

// WithSyntaxHighlightLines marks line numbers to highlight. Calls accumulate.
func WithSyntaxHighlightLines(lines ...int) SyntaxOption {
	return func(options *SyntaxOptions) {
		if options.highlightLines == nil {
			options.highlightLines = map[int]bool{}
		}
		for _, line := range lines {
			options.highlightLines[line] = true
		}
	}
}

// WithSyntaxCodeWidth sets the width of the code to render (not including
// line numbers). Without it the available width is used.
func WithSyntaxCodeWidth(width int) SyntaxOption {
	return func(options *SyntaxOptions) {
		value := width
		options.codeWidth = &value
	}
}

// WithSyntaxTabSize sets the number of spaces used for tabs.
func WithSyntaxTabSize(tabSize int) SyntaxOption {
	return func(options *SyntaxOptions) { options.tabSize = tabSize }
}

// WithSyntaxWordWrap enables word wrapping of code.
func WithSyntaxWordWrap(wordWrap bool) SyntaxOption {
	return func(options *SyntaxOptions) { options.wordWrap = wordWrap }
}

// WithSyntaxBackgroundColor overrides the background color of the syntax.
func WithSyntaxBackgroundColor(color string) SyntaxOption {
	return func(options *SyntaxOptions) {
		value := color
		options.backgroundColor = &value
	}
}

// WithSyntaxIndentGuides enables indent guides.
func WithSyntaxIndentGuides(indentGuides bool) SyntaxOption {
	return func(options *SyntaxOptions) { options.indentGuides = indentGuides }
}

// WithSyntaxEncoding sets the file encoding used by [SyntaxFromPath].
func WithSyntaxEncoding(encoding string) SyntaxOption {
	return func(options *SyntaxOptions) { options.encoding = encoding }
}

// syntaxUnpackPadding unpacks a CSS-style padding specification (int, or a
// slice/array of 1, 2 or 4 ints) into top, right, bottom, left.
func syntaxUnpackPadding(pad any) [4]int {
	switch value := pad.(type) {
	case int:
		return [4]int{value, value, value, value}
	case [1]int:
		return [4]int{value[0], value[0], value[0], value[0]}
	case [2]int:
		return [4]int{value[0], value[1], value[0], value[1]}
	case [4]int:
		return value
	case []int:
		switch len(value) {
		case 1:
			return [4]int{value[0], value[0], value[0], value[0]}
		case 2:
			return [4]int{value[0], value[1], value[0], value[1]}
		case 4:
			return [4]int{value[0], value[1], value[2], value[3]}
		default:
			panic(fmt.Sprintf("rich: 1, 2 or 4 integers required for padding; %d given", len(value)))
		}
	default:
		panic(fmt.Sprintf("rich: 1, 2 or 4 integers required for padding; %T given", pad))
	}
}

// WithSyntaxPadding sets the padding around the syntax (CSS style: 1, 2 or 4
// integers, or an int for uniform padding).
func WithSyntaxPadding(pad any) SyntaxOption {
	return func(options *SyntaxOptions) { options.padding = syntaxUnpackPadding(pad) }
}

// Syntax is a renderable to display syntax highlighted code. It mirrors
// rich.syntax.Syntax.
type Syntax struct {
	// Code is the code to highlight.
	Code string
	// Dedent enables stripping of initial whitespace.
	Dedent bool
	// LineNumbers enables rendering of line numbers.
	LineNumbers bool
	// StartLine is the starting number for line numbers.
	StartLine int
	// LineRange restricts rendering to a range of lines, or nil for all lines.
	LineRange *SyntaxLineRange
	// HighlightLines is the set of line numbers to highlight.
	HighlightLines map[int]bool
	// CodeWidth is the width of the code to render (not including line
	// numbers), or nil to use all available width.
	CodeWidth *int
	// TabSize is the size of tabs.
	TabSize int
	// WordWrap enables word wrapping.
	WordWrap bool
	// BackgroundColor overrides the theme background color, or nil to use the
	// theme color.
	BackgroundColor *string
	// BackgroundStyle is the style for the background color override.
	BackgroundStyle stylepkg.Style
	// IndentGuides enables indent guides.
	IndentGuides bool
	// Padding is the padding around the syntax: top, right, bottom, left.
	Padding [4]int

	lexer          any
	theme          SyntaxTheme
	stylizedRanges []syntaxHighlightRange
}

func newSyntaxFromOptions(code string, options SyntaxOptions) *Syntax {
	syntax := &Syntax{
		Code:            code,
		lexer:           options.lexer,
		Dedent:          options.dedent,
		LineNumbers:     options.lineNumbers,
		StartLine:       options.startLine,
		LineRange:       options.lineRange,
		HighlightLines:  options.highlightLines,
		CodeWidth:       options.codeWidth,
		TabSize:         options.tabSize,
		WordWrap:        options.wordWrap,
		BackgroundColor: options.backgroundColor,
		IndentGuides:    options.indentGuides,
		Padding:         options.padding,
	}
	if syntax.HighlightLines == nil {
		syntax.HighlightLines = map[int]bool{}
	}
	if options.backgroundColor != nil {
		syntax.BackgroundStyle = stylepkg.NewStyle(stylepkg.WithBgcolor(*options.backgroundColor))
	} else {
		syntax.BackgroundStyle = stylepkg.NullStyle()
	}
	syntax.theme = SyntaxGetTheme(options.theme)
	return syntax
}

// NewSyntax constructs a Syntax object to render syntax highlighted code.
// The lexer may be a lexer name/alias, a [SyntaxLexer], or nil.
func NewSyntax(code string, lexer any, opts ...SyntaxOption) *Syntax {
	options := DefaultSyntaxOptions()
	options.lexer = lexer
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return newSyntaxFromOptions(code, options)
}

// SyntaxFromPath constructs a Syntax object from a file. When no lexer is
// given it is auto-detected from the path and file content.
func SyntaxFromPath(path string, opts ...SyntaxOption) (*Syntax, error) { //nolint:revive // exported name mirrors rich.syntax.
	options := DefaultSyntaxOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("rich: failed to read %s: %w", path, err)
	}
	return SyntaxFromBytes(path, data, options)
}

// syntaxFromBytes decodes raw file contents and constructs a Syntax object,
// auto-detecting the lexer from path and code when needed. It is shared by
// [SyntaxFromPath] and [SyntaxFromFS].
func SyntaxFromBytes(path string, data []byte, options SyntaxOptions) (*Syntax, error) { //nolint:revive // exported name mirrors rich.syntax.
	code, err := syntaxDecodeFile(data, options.encoding)
	if err != nil {
		return nil, err
	}
	code = strings.ReplaceAll(strings.ReplaceAll(code, "\r\n", "\n"), "\r", "\n")
	if options.lexer == nil {
		options.lexer = SyntaxGuessLexer(path, code)
	} else if name, ok := options.lexer.(string); ok && name == "" {
		options.lexer = SyntaxGuessLexer(path, code)
	}
	return newSyntaxFromOptions(code, options), nil
}

func syntaxDecodeFile(data []byte, encoding string) (string, error) {
	normalized := strings.ToLower(strings.ReplaceAll(encoding, "_", "-"))
	switch normalized {
	case "", "utf-8", "utf8":
		if !utf8.Valid(data) {
			return "", fmt.Errorf("rich: invalid UTF-8 in file")
		}
		return string(data), nil
	case "utf-8-sig", "utf8-sig":
		if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
			data = data[3:]
		}
		if !utf8.Valid(data) {
			return "", fmt.Errorf("rich: invalid UTF-8 in file")
		}
		return string(data), nil
	case "ascii", "us-ascii":
		for _, b := range data {
			if b >= 0x80 {
				return "", fmt.Errorf("rich: invalid ASCII byte 0x%02x in file", b)
			}
		}
		return string(data), nil
	case "latin-1", "latin1", "iso-8859-1", "iso8859-1":
		var builder strings.Builder
		builder.Grow(len(data))
		for _, b := range data {
			builder.WriteRune(rune(b))
		}
		return builder.String(), nil
	case "utf-16", "utf16":
		if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
			return syntaxDecodeUTF16(data[2:], false)
		}
		if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
			return syntaxDecodeUTF16(data[2:], true)
		}
		return syntaxDecodeUTF16(data, false)
	case "utf-16-le", "utf16-le":
		return syntaxDecodeUTF16(data, false)
	case "utf-16-be", "utf16-be":
		return syntaxDecodeUTF16(data, true)
	default:
		return "", fmt.Errorf("rich: unknown encoding: %s", encoding)
	}
}

func syntaxDecodeUTF16(data []byte, bigEndian bool) (string, error) {
	if len(data)%2 != 0 {
		return "", fmt.Errorf("rich: truncated UTF-16 data")
	}
	units := make([]uint16, 0, len(data)/2)
	for index := 0; index < len(data); index += 2 {
		if bigEndian {
			units = append(units, uint16(data[index])<<8|uint16(data[index+1]))
		} else {
			units = append(units, uint16(data[index+1])<<8|uint16(data[index]))
		}
	}
	var builder strings.Builder
	builder.Grow(len(units))
	for index := 0; index < len(units); index++ {
		unit := units[index]
		switch {
		case unit >= 0xD800 && unit <= 0xDBFF:
			if index+1 >= len(units) || units[index+1] < 0xDC00 || units[index+1] > 0xDFFF {
				return "", fmt.Errorf("rich: invalid UTF-16 surrogate pair")
			}
			high := rune(unit)
			low := rune(units[index+1])
			builder.WriteRune(0x10000 + (high-0xD800)<<10 + (low - 0xDC00))
			index++
		case unit >= 0xDC00 && unit <= 0xDFFF:
			return "", fmt.Errorf("rich: invalid UTF-16 surrogate pair")
		default:
			builder.WriteRune(rune(unit))
		}
	}
	return builder.String(), nil
}

// SyntaxGuessLexer guesses the alias of the Pygments lexer to use based on a
// path and an optional string of code. It mirrors Syntax.guess_lexer.
func SyntaxGuessLexer(path string, code ...string) string { //nolint:revive // exported name mirrors rich.syntax.
	codeText := ""
	if len(code) > 0 {
		codeText = code[0]
	}
	if codeText != "" {
		if name, ok := syntaxGuessLexerNameForFilename(path, codeText); ok {
			return name
		}
	}
	if _, ext := syntaxSplitExt(path); ext != "" {
		extension := strings.ToLower(strings.TrimLeft(ext, "."))
		if extension != "" {
			if name, ok := syntaxGuessAliases[extension]; ok {
				return name
			}
		}
	}
	return "default"
}

// syntaxBaseName returns os.path.basename for both slash styles.
func syntaxBaseName(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if index := strings.LastIndexByte(p, '/'); index >= 0 {
		return p[index+1:]
	}
	return p
}

// syntaxSplitExt returns (root, ext) like os.path.splitext.
func syntaxSplitExt(p string) (string, string) {
	base := syntaxBaseName(p)
	index := strings.LastIndexByte(base, '.')
	if index <= 0 {
		return p, ""
	}
	ext := base[index:]
	return p[:len(p)-len(ext)], ext
}

// syntaxFnMatch matches a file name against a glob pattern like Pygments'
// _fn_matches (fnmatch.translate), which is case-sensitive.
func syntaxFnMatch(name, pattern string) bool {
	matched, err := pathpkg.Match(pattern, name)
	return err == nil && matched
}

var (
	syntaxGuessDoctypeLookupRe = regexp.MustCompile(`(?ms)<!DOCTYPE\s+([a-zA-Z_][a-zA-Z0-9]*(?:\s+[a-zA-Z_][a-zA-Z0-9]*\s+"[^"]*")?)[^>]*>`)
	syntaxGuessXMLDeclRe       = regexp.MustCompile(`(?i)^\s*<\?xml[^>]*\?>`)
	syntaxGuessOpenTagRe       = regexp.MustCompile(`(?i)<([a-zA-Z][a-zA-Z0-9._:-]*)(?:\s[^>]*)?>`)
	syntaxGuessDjangoBlockRe   = regexp.MustCompile(`\{%\s*(block|extends)`)
	syntaxGuessDjangoIfRe      = regexp.MustCompile(`\{%\s*if\s*.*?%\}`)
	syntaxGuessDjangoVarRe     = regexp.MustCompile(`\{\{.*?\}\}`)
	syntaxGuessGenshiExprRe    = regexp.MustCompile(`\$\{.*?\}`)
	syntaxGuessGenshiPyRe      = regexp.MustCompile(`py:(.*?)=["']`)
	syntaxGuessSmartyIfRe      = regexp.MustCompile(`\{if\s+.*?\}.*?\{/if\}`)
	syntaxGuessSmartyIncRe     = regexp.MustCompile(`\{include\s+file=.*?\}`)
	syntaxGuessSmartyForRe     = regexp.MustCompile(`\{foreach\s+.*?\}.*?\{/foreach\}`)
	syntaxGuessSmartyVarRe     = regexp.MustCompile(`\{\$.*?\}`)
	syntaxGuessLassoTagRe      = regexp.MustCompile(`(?i)<\?lasso`)
	syntaxGuessLassoLocalRe    = regexp.MustCompile(`(?i)local\(`)
	syntaxGuessLassoCSSRe      = regexp.MustCompile(`\w+:[^;]+;`)
	syntaxGuessVelocityMacroRe = regexp.MustCompile(`#\{?macro\}?\(.*?\).*?#\{?end\}?`)
	syntaxGuessVelocityIfRe    = regexp.MustCompile(`#\{?if\}?\(.+?\).*?#\{?end\}?`)
	syntaxGuessVelocityForRe   = regexp.MustCompile(`#\{?foreach\}?\(.+?\).*?#\{?end\}?`)
	syntaxGuessVelocityVarRe   = regexp.MustCompile(`\$!?\{?[a-zA-Z_]\w*(\([^)]*\))?(\.\w+(\([^)]*\))?)*\}?`)
	syntaxGuessTSQLDeclareRe   = regexp.MustCompile(`\bdeclare\s+@`)
	syntaxGuessTSQLBacktickRe  = regexp.MustCompile("`[a-zA-Z_]\\w*`")
	syntaxGuessTSQLBracketRe   = regexp.MustCompile(`\[[a-zA-Z_]\w*\]`)
	syntaxGuessTSQLVariableRe  = regexp.MustCompile(`@[a-zA-Z_]\w*\b`)
	syntaxGuessTSQLGoRe        = regexp.MustCompile(`\bgo\b`)
	syntaxGuessPerlVarRe       = regexp.MustCompile(`(?:my|our)\s+[$@%(]`)
	syntaxGuessCIncludeRe      = regexp.MustCompile(`(?m)^\s*#include [<"]`)
	syntaxGuessCIfdefRe        = regexp.MustCompile(`(?m)^\s*#ifn?def `)
	syntaxGuessCppIncludeRe    = regexp.MustCompile(`#include <[a-z_]+>`)
	syntaxGuessMakeVarRe       = regexp.MustCompile(`\$\([A-Z_]+\)`)
	syntaxGuessCMakeRe         = regexp.MustCompile(`(?mi)^[ \t]*CMAKE_MINIMUM_REQUIRED[ \t]*\([ \t]*VERSION[ \t]*\d+(\.\d+)*[ \t]*([ \t]FATAL_ERROR)?[ \t]*\)[ \t]*(#[^\n]*)?$`)
	syntaxGuessSplitPathRe     = regexp.MustCompile(`[/\\ ]`)
)

func syntaxGuessClampScore(score float64) float64 {
	if score <= 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func syntaxGuessHTMLDoctypeMatches(text string) bool {
	match := syntaxGuessDoctypeLookupRe.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(match[1])), synAliasHTML)
}

func syntaxGuessHasTag(text string) bool {
	lower := strings.ToLower(text)
	searchFrom := 0
	for searchFrom < len(lower) {
		loc := syntaxGuessOpenTagRe.FindStringSubmatchIndex(lower[searchFrom:])
		if loc == nil {
			return false
		}
		start := searchFrom + loc[0]
		name := lower[searchFrom+loc[2] : searchFrom+loc[3]]
		openEnd := searchFrom + loc[1]
		idx := openEnd
		for idx < len(lower) {
			closeIdx := strings.Index(lower[idx:], "</"+name)
			if closeIdx < 0 {
				break
			}
			pos := idx + closeIdx + 2 + len(name)
			for pos < len(lower) {
				r, size := utf8.DecodeRuneInString(lower[pos:])
				if !unicode.IsSpace(r) {
					break
				}
				pos += size
			}
			if pos < len(lower) && lower[pos] == '>' {
				return true
			}
			idx += closeIdx + 2
		}
		searchFrom = start + 1
	}
	return false
}

func syntaxGuessLooksLikeXML(text string) bool {
	if syntaxGuessXMLDeclRe.MatchString(text) {
		return true
	}
	if syntaxGuessDoctypeLookupRe.MatchString(text) {
		return true
	}
	runes := []rune(text)
	if len(runes) > 1000 {
		runes = runes[:1000]
	}
	return syntaxGuessHasTag(string(runes))
}

func syntaxGuessShebangMatches(text, regex string) bool {
	firstLine := text
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		firstLine = text[:index]
	}
	firstLine = strings.ToLower(firstLine)
	if !strings.HasPrefix(firstLine, "#!") {
		return false
	}
	parts := syntaxGuessSplitPathRe.Split(strings.TrimSpace(firstLine[2:]), -1)
	found := ""
	for _, part := range parts {
		if part != "" && !strings.HasPrefix(part, "-") {
			found = part
		}
	}
	if found == "" {
		return false
	}
	re, err := regexp.Compile(`(?i)^` + regex + `(\.(exe|cmd|bat|bin))?$`)
	if err != nil {
		return false
	}
	return re.MatchString(found)
}

func syntaxGuessDjangoScore(text string) float64 {
	score := 0.0
	if syntaxGuessDjangoBlockRe.MatchString(text) {
		score += 0.4
	}
	if syntaxGuessDjangoIfRe.MatchString(text) {
		score += 0.1
	}
	if syntaxGuessDjangoVarRe.MatchString(text) {
		score += 0.1
	}
	return score
}

func syntaxGuessErbScore(text string) float64 {
	if strings.Contains(text, "<%") && strings.Contains(text, "%>") {
		return 0.4
	}
	return 0
}

func syntaxGuessPhpScore(text string) float64 {
	if syntaxGuessShebangMatches(text, `php`) {
		return 1.0
	}
	for offset := 0; offset < len(text); {
		index := strings.Index(text[offset:], "<?")
		if index < 0 {
			break
		}
		pos := offset + index
		if !strings.HasPrefix(text[pos+2:], "xml") {
			return 0.3
		}
		offset = pos + 2
	}
	return 0
}

func syntaxGuessGenshiScore(text string, htmlBase bool) float64 {
	base := 0.0
	if htmlBase {
		if syntaxGuessHTMLDoctypeMatches(text) {
			base = 0.5
		}
	} else if syntaxGuessLooksLikeXML(text) {
		base = 0.45
	}
	score := base - 0.01
	if syntaxGuessGenshiExprRe.MatchString(text) {
		score += 0.2
	}
	if syntaxGuessGenshiPyRe.MatchString(text) {
		score += 0.2
	}
	return syntaxGuessClampScore(score)
}

func syntaxGuessSmartyScore(text string) float64 {
	score := 0.0
	if syntaxGuessSmartyIfRe.MatchString(text) {
		score += 0.15
	}
	if syntaxGuessSmartyIncRe.MatchString(text) {
		score += 0.15
	}
	if syntaxGuessSmartyForRe.MatchString(text) {
		score += 0.15
	}
	if syntaxGuessSmartyVarRe.MatchString(text) {
		score += 0.01
	}
	return syntaxGuessClampScore(score)
}

func syntaxGuessLassoScore(text string) float64 {
	score := 0.0
	if strings.Contains(text, "bin/lasso9") {
		score += 0.8
	}
	if syntaxGuessLassoTagRe.MatchString(text) {
		score += 0.4
	}
	if syntaxGuessLassoLocalRe.MatchString(text) {
		score += 0.4
	}
	return syntaxGuessClampScore(score)
}

func syntaxGuessVelocityScore(text string) float64 {
	score := 0.0
	if syntaxGuessVelocityMacroRe.MatchString(text) {
		score += 0.25
	}
	if syntaxGuessVelocityIfRe.MatchString(text) {
		score += 0.15
	}
	if syntaxGuessVelocityForRe.MatchString(text) {
		score += 0.15
	}
	if syntaxGuessVelocityVarRe.MatchString(text) {
		score += 0.01
	}
	return syntaxGuessClampScore(score)
}

func syntaxGuessTSQLScore(text string) float64 {
	if syntaxGuessTSQLDeclareRe.MatchString(text) {
		return 1.0
	}
	rating := 0.0
	backticks := len(syntaxGuessTSQLBacktickRe.FindAllString(text, -1))
	brackets := len(syntaxGuessTSQLBracketRe.FindAllString(text, -1))
	if backticks+brackets >= 1 {
		switch {
		case brackets >= 2*backticks:
			rating += 0.5
		case brackets > backticks:
			rating += 0.2
		case brackets > 0:
			rating += 0.1
		}
	}
	if syntaxGuessTSQLVariableRe.MatchString(text) {
		rating += 0.1
	}
	if syntaxGuessTSQLGoRe.MatchString(text) {
		rating += 0.1
	}
	return syntaxGuessClampScore(rating)
}

func syntaxGuessAnalyseText(alias, text string) float64 {
	if alias == synAliasText {
		return 0.01
	}
	if score, ok := syntaxGuessAnalyseHTML(alias, text); ok {
		return score
	}
	if score, ok := syntaxGuessAnalyseJS(alias, text); ok {
		return score
	}
	if score, ok := syntaxGuessAnalyseXML(alias, text); ok {
		return score
	}
	if score, ok := syntaxGuessAnalyseScript(alias, text); ok {
		return score
	}
	if score, ok := syntaxGuessAnalyseCompiled(alias, text); ok {
		return score
	}
	return 0
}

// syntaxGuessAddBase adds base to score when matched is true.
func syntaxGuessAddBase(score float64, matched bool, base float64) float64 {
	if matched {
		score += base
	}
	return score
}

// syntaxGuessAnalyseHTML mirrors the HTML-family analyse_text heuristics of
// Pygments' guess_lexer_for_filename.
func syntaxGuessAnalyseHTML(alias, text string) (float64, bool) {
	switch alias {
	case synAliasHTML:
		if syntaxGuessHTMLDoctypeMatches(text) {
			return 0.5, true
		}
	case synAliasHTMLDjango:
		score := syntaxGuessAddBase(syntaxGuessDjangoScore(text)-0.01, syntaxGuessHTMLDoctypeMatches(text), 0.5)
		return syntaxGuessClampScore(score), true
	case synAliasRHTML:
		score := syntaxGuessAddBase(syntaxGuessErbScore(text)-0.01, syntaxGuessHTMLDoctypeMatches(text), 0.5)
		return syntaxGuessClampScore(score), true
	case synAliasHTMLGenshi:
		return syntaxGuessGenshiScore(text, true), true
	case "html+php":
		score := syntaxGuessAddBase(syntaxGuessPhpScore(text)-0.01, syntaxGuessHTMLDoctypeMatches(text), 0.5)
		return syntaxGuessClampScore(score), true
	case "html+smarty":
		score := syntaxGuessAddBase(syntaxGuessSmartyScore(text)-0.01, syntaxGuessHTMLDoctypeMatches(text), 0.5)
		return syntaxGuessClampScore(score), true
	case "html+lasso":
		score := syntaxGuessAddBase(syntaxGuessLassoScore(text)-0.01, syntaxGuessHTMLDoctypeMatches(text), 0.5)
		return syntaxGuessClampScore(score), true
	case "html+evoque":
		return syntaxGuessAnalyseText("evoque", text), true
	case "html+velocity":
		return 0, true
	case synAliasGenshi:
		return syntaxGuessGenshiScore(text, false), true
	case "evoque":
		if strings.Contains(text, "$evoque") {
			return 1.0, true
		}
	default:
		return 0, false
	}
	return 0, true
}

// syntaxGuessAnalyseJS mirrors the JavaScript and CSS family analyse_text
// heuristics of Pygments' guess_lexer_for_filename.
func syntaxGuessAnalyseJS(alias, text string) (float64, bool) {
	switch alias {
	case synAliasJavaScriptDjango:
		return syntaxGuessClampScore(syntaxGuessDjangoScore(text) - 0.05), true
	case synAliasJavaScriptRuby:
		return syntaxGuessClampScore(syntaxGuessErbScore(text) - 0.05), true
	case synAliasJSGenshiText:
		return syntaxGuessClampScore(syntaxGuessGenshiScore(text, false) - 0.05), true
	case synAliasJavaScriptPHP:
		return syntaxGuessPhpScore(text), true
	case synAliasJavaScriptSmarty:
		return syntaxGuessClampScore(syntaxGuessSmartyScore(text) - 0.05), true
	case synAliasJavaScriptLasso:
		return syntaxGuessClampScore(syntaxGuessLassoScore(text) - 0.05), true
	case synAliasCSSDjango:
		return syntaxGuessClampScore(syntaxGuessDjangoScore(text) - 0.05), true
	case synAliasCSSRuby:
		return syntaxGuessClampScore(syntaxGuessErbScore(text) - 0.05), true
	case synAliasCSSGenshiText:
		return syntaxGuessClampScore(syntaxGuessGenshiScore(text, false) - 0.05), true
	case "css+php":
		return syntaxGuessClampScore(syntaxGuessPhpScore(text) - 0.05), true
	case "css+smarty":
		return syntaxGuessClampScore(syntaxGuessSmartyScore(text) - 0.05), true
	case "css+lasso":
		score := syntaxGuessLassoScore(text) - 0.05
		if syntaxGuessLassoCSSRe.MatchString(text) {
			score += 0.1
		}
		if strings.Contains(text, "padding:") {
			score += 0.1
		}
		return syntaxGuessClampScore(score), true
	default:
		return 0, false
	}
}

// syntaxGuessAnalyseXML mirrors the XML-family analyse_text heuristics of
// Pygments' guess_lexer_for_filename.
func syntaxGuessAnalyseXML(alias, text string) (float64, bool) {
	switch alias {
	case "xml":
		if syntaxGuessLooksLikeXML(text) {
			return 0.45, true
		}
	case synAliasXMLDjango:
		score := syntaxGuessAddBase(syntaxGuessDjangoScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case synAliasXMLRuby:
		score := syntaxGuessAddBase(syntaxGuessErbScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case "xml+php":
		score := syntaxGuessAddBase(syntaxGuessPhpScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case "xml+smarty":
		score := syntaxGuessAddBase(syntaxGuessSmartyScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case "xml+lasso":
		score := syntaxGuessAddBase(syntaxGuessLassoScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case "xml+velocity":
		score := syntaxGuessAddBase(syntaxGuessVelocityScore(text)-0.01, syntaxGuessLooksLikeXML(text), 0.4)
		return syntaxGuessClampScore(score), true
	case "xml+evoque":
		return syntaxGuessAnalyseText("evoque", text), true
	case "xslt":
		if syntaxGuessLooksLikeXML(text) && strings.Contains(text, "<xsl") {
			return 0.8, true
		}
	default:
		return 0, false
	}
	return 0, true
}

// syntaxGuessAnalyseScript mirrors the analyse_text heuristics for the
// scripting language lexers of Pygments' guess_lexer_for_filename.
func syntaxGuessAnalyseScript(alias, text string) (float64, bool) {
	switch alias {
	case "php":
		return syntaxGuessPhpScore(text), true
	case "smarty":
		return syntaxGuessSmartyScore(text), true
	case synAliasLasso:
		return syntaxGuessLassoScore(text), true
	case "velocity":
		return syntaxGuessVelocityScore(text), true
	case synAliasTSQL:
		return syntaxGuessTSQLScore(text), true
	case synAliasPerl:
		if syntaxGuessShebangMatches(text, synAliasPerl) {
			return 1.0, true
		}
		score := 0.0
		if syntaxGuessPerlVarRe.MatchString(text) {
			score += 0.9
		}
		if strings.Contains(text, ":=") {
			score /= 2
		}
		return syntaxGuessClampScore(score), true
	case synAliasRuby:
		if syntaxGuessShebangMatches(text, `ruby(1\.\d)?`) {
			return 1.0, true
		}
	default:
		return 0, false
	}
	return 0, true
}

// syntaxGuessAnalyseCompiled mirrors the analyse_text heuristics for the
// compiled language lexers of Pygments' guess_lexer_for_filename.
func syntaxGuessAnalyseCompiled(alias, text string) (float64, bool) {
	switch alias {
	case "prolog":
		if strings.Contains(text, ":-") {
			return 0.5, true
		}
	case "c":
		if syntaxGuessCIncludeRe.MatchString(text) || syntaxGuessCIfdefRe.MatchString(text) {
			return 0.1, true
		}
	case "cpp":
		if syntaxGuessCppIncludeRe.MatchString(text) {
			return 0.2, true
		}
		if strings.Contains(text, "using namespace ") {
			return 0.4, true
		}
	case synAliasObjectiveC:
		if strings.Contains(text, `@"`) {
			return 0.8, true
		}
		if regexp.MustCompile(`@[0-9]+`).MatchString(text) {
			return 0.7, true
		}
	case synAliasMake:
		if syntaxGuessMakeVarRe.MatchString(text) {
			return 0.1, true
		}
	case "cmake":
		if syntaxGuessCMakeRe.MatchString(text) {
			return 0.8, true
		}
	default:
		return 0, false
	}
	return 0, true
}

// syntaxGuessLexerNameForFilename mirrors guess_lexer_for_filename using the
// Pygments lexer metadata and analyse_text heuristics for common lexer
// families.
func syntaxGuessLexerNameForFilename(filename, code string) (string, bool) {
	base := syntaxBaseName(filename)
	type syntaxGuessCandidate struct {
		info    syntaxGuessLexerInfo
		primary bool
		score   float64
	}
	candidates := make([]syntaxGuessCandidate, 0, 8)
	for _, info := range syntaxGuessLexers {
		matched := false
		primary := false
		for _, pattern := range info.Filenames {
			if syntaxFnMatch(base, pattern) {
				matched = true
				primary = true
			}
		}
		for _, pattern := range info.AliasFilenames {
			if syntaxFnMatch(base, pattern) {
				matched = true
				primary = false
			}
		}
		if matched {
			candidates = append(candidates, syntaxGuessCandidate{info: info, primary: primary})
		}
	}
	if len(candidates) == 0 {
		return "", false
	}
	if len(candidates) == 1 {
		return candidates[0].info.Alias, true
	}
	for i := range candidates {
		candidates[i].score = syntaxGuessAnalyseText(candidates[i].info.Alias, code)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.score != b.score {
			return a.score < b.score
		}
		if a.primary != b.primary {
			return !a.primary
		}
		if a.info.Priority != b.info.Priority {
			return a.info.Priority < b.info.Priority
		}
		return a.info.ClassName < b.info.ClassName
	})
	return candidates[len(candidates)-1].info.Alias, true
}

// Lexer returns the lexer for this syntax, or nil if no lexer was found. It
// mirrors the Syntax.lexer property.
func (s *Syntax) Lexer() SyntaxLexer {
	if lexer, ok := s.lexer.(SyntaxLexer); ok {
		return lexer
	}
	name, ok := s.lexer.(string)
	if !ok || name == "" {
		return nil
	}
	return SyntaxGetLexer(name, WithSyntaxLexerStripNL(false), WithSyntaxLexerEnsureNL(true), WithSyntaxLexerTabSize(s.TabSize))
}

// DefaultLexer returns a Pygments Lexer to use if one is not specified or
// invalid (the plain text lexer).
func (s *Syntax) DefaultLexer() SyntaxLexer {
	return SyntaxGetLexer(synAliasText, WithSyntaxLexerStripNL(false), WithSyntaxLexerEnsureNL(true), WithSyntaxLexerTabSize(s.TabSize))
}

// Theme returns the syntax theme.
func (s *Syntax) Theme() SyntaxTheme {
	return s.theme
}

func (s *Syntax) getBaseStyle() stylepkg.Style {
	defaultStyle := s.theme.GetBackgroundStyle()
	return defaultStyle.Add(&s.BackgroundStyle)
}

func (s *Syntax) getTokenColor(tokenType TokenType) *colorpkg.Color {
	style := s.theme.GetStyleForToken(tokenType)
	return style.Color
}

// getLineNumbersColor computes the color of line numbers by blending the
// background and text colors. It mirrors Syntax._get_line_numbers_color.
func (s *Syntax) GetLineNumbersColor(blend ...float64) colorpkg.Color {
	fade := 0.3
	if len(blend) > 0 {
		fade = blend[0]
	}
	backgroundStyle := s.theme.GetBackgroundStyle().Add(&s.BackgroundStyle)
	backgroundColor := backgroundStyle.Bgcolor
	if backgroundColor == nil || backgroundColor.IsSystemDefined() {
		return colorpkg.DefaultColor()
	}
	foregroundColor := s.getTokenColor(TokenText)
	if foregroundColor == nil || foregroundColor.IsSystemDefined() {
		if foregroundColor == nil {
			return colorpkg.DefaultColor()
		}
		return *foregroundColor
	}
	newColor := colorpkg.BlendRGB(backgroundColor.GetTruecolor(nil), foregroundColor.GetTruecolor(nil), fade)
	return colorpkg.ColorFromTriplet(newColor)
}

// numbersColumnWidth returns the number of characters used to render the
// numbers column.
func (s *Syntax) numbersColumnWidth() int {
	columnWidth := 0
	if s.LineNumbers {
		columnWidth = len(strconv.Itoa(s.StartLine+strings.Count(s.Code, "\n"))) + NumbersColumnDefaultPadding
	}
	return columnWidth
}

// getNumberStyles returns background, number, and highlight styles for line
// numbers.
func (s *Syntax) GetNumberStyles(console core.Console) (stylepkg.Style, stylepkg.Style, stylepkg.Style) {
	backgroundStyle := s.getBaseStyle()
	if backgroundStyle.TransparentBackground() {
		return stylepkg.NullStyle(), stylepkg.NewStyle(stylepkg.WithDim(true)), stylepkg.NullStyle()
	}
	colorSystem := colorpkg.ColorSystemNone
	if console != nil {
		colorSystem = console.ColorSystem()
	}
	if colorSystem == colorpkg.ColorSystemEightBit || colorSystem == colorpkg.ColorSystemTruecolor {
		textStyle := s.theme.GetStyleForToken(TokenText)
		numberColor := s.GetLineNumbersColor()
		numberStyle := stylepkg.Chain(backgroundStyle, textStyle, stylepkg.NewStyle(stylepkg.WithColor(numberColor)), s.BackgroundStyle)
		highlightColor := s.GetLineNumbersColor(0.9)
		highlightNumberStyle := stylepkg.Chain(backgroundStyle, textStyle, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor(highlightColor)), s.BackgroundStyle)
		return backgroundStyle, numberStyle, highlightNumberStyle
	}
	dimStyle := stylepkg.NewStyle(stylepkg.WithDim(true))
	notDimStyle := stylepkg.NewStyle(stylepkg.WithDim(false))
	numberStyle := backgroundStyle.Add(&dimStyle)
	highlightNumberStyle := backgroundStyle.Add(&notDimStyle)
	return backgroundStyle, numberStyle, highlightNumberStyle
}

// processCode normalises the code so it always ends with a line return,
// dedents it if necessary and expands tabs. It mirrors Syntax._process_code.
func (s *Syntax) processCode(code string) (bool, string) {
	endsOnNL := strings.HasSuffix(code, "\n")
	processedCode := code
	if !endsOnNL {
		processedCode += "\n"
	}
	if s.Dedent {
		processedCode = SyntaxDedent(processedCode)
	}
	processedCode = SyntaxExpandTabs(processedCode, s.TabSize)
	return endsOnNL, processedCode
}

// syntaxDedent mirrors Python's textwrap.dedent.
func SyntaxDedent(text string) string { //nolint:revive // exported name mirrors rich.syntax.
	whitespaceOnly := regexp.MustCompile(`(?m)^[ \t]+$`)
	text = whitespaceOnly.ReplaceAllString(text, "")
	leading := regexp.MustCompile(`(?m)^([ \t]*)(?:[^ \t\n])`)
	matches := leading.FindAllStringSubmatchIndex(text, -1)
	margin := ""
	haveMargin := false
	for _, match := range matches {
		indent := text[match[2]:match[3]]
		switch {
		case !haveMargin:
			margin = indent
			haveMargin = true
		case strings.HasPrefix(indent, margin):
			// nothing to do
		case strings.HasPrefix(margin, indent):
			margin = indent
		default:
			limit := len(margin)
			if len(indent) < limit {
				limit = len(indent)
			}
			index := 0
			for index < limit && margin[index] == indent[index] {
				index++
			}
			margin = margin[:index]
		}
	}
	if margin != "" {
		prefix := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(margin))
		text = prefix.ReplaceAllString(text, "")
	}
	return text
}

// Highlight highlights code and returns a Text instance. An optional line
// range restricts highlighting to that range of lines.
func (s *Syntax) Highlight(code string, lineRange ...SyntaxLineRange) *core.Text {
	baseStyle := s.getBaseStyle()
	justify := geometry.JustifyDefault
	if !baseStyle.TransparentBackground() {
		justify = geometry.JustifyLeft
	}
	text := core.NewText(
		"",
		core.WithTextJustify(justify),
		core.WithTextStyle(baseStyle),
		core.WithTextTabSize(s.TabSize),
		core.WithTextNoWrap(!s.WordWrap),
	)
	var lineRangeValue *SyntaxLineRange
	if len(lineRange) > 0 {
		value := lineRange[0]
		lineRangeValue = &value
	}
	lexer := s.Lexer()
	if lexer == nil {
		lexer = s.DefaultLexer()
	}
	if lexer == nil {
		text.Append(code)
	} else {
		if lineRangeValue != nil {
			text.AppendTokens(s.highlightLineRangeTokens(lexer.GetTokens(code), lineRangeValue)...)
		} else {
			tokens := lexer.GetTokens(code)
			converted := make([]core.TextToken, 0, len(tokens))
			for _, token := range tokens {
				converted = append(converted, core.TextToken{Text: token.Text, Style: s.theme.GetStyleForToken(token.Type)})
			}
			text.AppendTokens(converted...)
		}
		if s.BackgroundColor != nil {
			text.Stylize("on " + *s.BackgroundColor)
		}
	}
	if len(s.stylizedRanges) > 0 {
		s.applyStylizedRanges(text)
	}
	return text
}

// highlightLineRangeTokens implements the line_range branch of Syntax.highlight.
func (s *Syntax) highlightLineRangeTokens(tokens []SyntaxToken, lineRange *SyntaxLineRange) []core.TextToken {
	type lineToken struct {
		typ  TokenType
		text string
	}
	lineTokens := make([]lineToken, 0, len(tokens)+4)
	for _, token := range tokens {
		remaining := token.Text
		for remaining != "" {
			index := strings.IndexByte(remaining, '\n')
			if index < 0 {
				lineTokens = append(lineTokens, lineToken{token.Type, remaining})
				remaining = ""
			} else {
				lineTokens = append(lineTokens, lineToken{token.Type, remaining[:index+1]})
				remaining = remaining[index+1:]
			}
		}
	}
	out := make([]core.TextToken, 0, len(lineTokens))
	lineNo := 0
	lineStart := 0
	if lineRange.Start != nil && *lineRange.Start != 0 {
		lineStart = *lineRange.Start - 1
		if lineStart < 0 {
			lineStart = 0
		}
	}
	index := 0
	for lineNo < lineStart && index < len(lineTokens) {
		token := lineTokens[index]
		index++
		out = append(out, core.TextToken{Text: token.text})
		if strings.HasSuffix(token.text, "\n") {
			lineNo++
		}
	}
	for ; index < len(lineTokens); index++ {
		token := lineTokens[index]
		out = append(out, core.TextToken{Text: token.text, Style: s.theme.GetStyleForToken(token.typ)})
		if strings.HasSuffix(token.text, "\n") {
			lineNo++
			if lineRange.End != nil && *lineRange.End != 0 && lineNo >= *lineRange.End {
				break
			}
		}
	}
	return out
}

// StylizeRange adds a custom style on a part of the code, applied to the
// syntax display when it is rendered. Line numbers are 1-based, while column
// indexes are 0-based.
func (s *Syntax) StylizeRange(style geometry.StyleType, start, end SyntaxPosition, styleBefore ...bool) {
	before := false
	if len(styleBefore) > 0 {
		before = styleBefore[0]
	}
	s.stylizedRanges = append(s.stylizedRanges, syntaxHighlightRange{
		style:       style,
		start:       start,
		end:         end,
		styleBefore: before,
	})
}

// syntaxCodeIndexForPosition returns the index of the code string for the
// given position, or false if the line number is out of range.
func SyntaxCodeIndexForPosition(newlinesOffsets []int, position SyntaxPosition) (int, bool) { //nolint:revive // exported name mirrors rich.syntax.
	linesCount := len(newlinesOffsets)
	lineNumber, columnIndex := position.Line, position.Column
	if lineNumber > linesCount || len(newlinesOffsets) < lineNumber+1 {
		return 0, false
	}
	lineIndex := lineNumber - 1
	if lineIndex < 0 {
		return 0, false
	}
	lineLength := newlinesOffsets[lineIndex+1] - newlinesOffsets[lineIndex] - 1
	if columnIndex > lineLength {
		columnIndex = lineLength
	}
	if columnIndex < 0 {
		columnIndex = 0
	}
	return newlinesOffsets[lineIndex] + columnIndex, true
}

// applyStylizedRanges applies stylized ranges to a text instance.
func (s *Syntax) applyStylizedRanges(text *core.Text) {
	code := text.Plain()
	runes := []rune(code)
	newlinesOffsets := make([]int, 0, 16)
	newlinesOffsets = append(newlinesOffsets, 0)
	for index, r := range runes {
		if r == '\n' {
			newlinesOffsets = append(newlinesOffsets, index+1)
		}
	}
	newlinesOffsets = append(newlinesOffsets, len(runes)+1)
	for _, stylizedRange := range s.stylizedRanges {
		start, startOK := SyntaxCodeIndexForPosition(newlinesOffsets, stylizedRange.start)
		end, endOK := SyntaxCodeIndexForPosition(newlinesOffsets, stylizedRange.end)
		if startOK && endOK {
			if stylizedRange.styleBefore {
				text.StylizeBefore(stylizedRange.style, start, end)
			} else {
				text.Stylize(stylizedRange.style, start, end)
			}
		}
	}
}

// Measure implements [Measurable]. It mirrors Syntax.__rich_measure__.
func (s *Syntax) Measure(_ core.Console, _ geometry.ConsoleOptions) core.Measurement {
	right := s.Padding[1]
	left := s.Padding[3]
	padding := left + right
	if s.CodeWidth != nil {
		width := *s.CodeWidth + s.numbersColumnWidth() + padding + 1
		return core.Measurement{Minimum: s.numbersColumnWidth(), Maximum: width}
	}
	lines := py.SplitLines(s.Code)
	width := 0
	if len(lines) > 0 {
		maxWidth := 0
		for _, line := range lines {
			if lineWidth := cells.CellLen(line); lineWidth > maxWidth {
				maxWidth = lineWidth
			}
		}
		width = maxWidth
	}
	width += s.numbersColumnWidth() + padding
	if s.LineNumbers {
		width++
	}
	return core.Measurement{Minimum: s.numbersColumnWidth(), Maximum: width}
}

// Render implements [Renderable]. It mirrors Syntax.__rich_console__.
func (s *Syntax) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	segments := s.getSyntax(console, options)
	if s.hasPadding() {
		return syntaxRenderPadding(console, options, segments, s.getBaseStyle(), s.Padding)
	}
	return segments
}

func (s *Syntax) hasPadding() bool {
	return s.Padding[0] != 0 || s.Padding[1] != 0 || s.Padding[2] != 0 || s.Padding[3] != 0
}

// syntaxRenderPadding replicates rich.padding.Padding for Syntax (expand=True).
func syntaxRenderPadding(console core.Console, options geometry.ConsoleOptions, content []core.Segment, style stylepkg.Style, padding [4]int) []core.Segment {
	top, right, bottom, left := padding[0], padding[1], padding[2], padding[3]
	width := options.MaxWidth
	renderOptions := options.UpdateWidth(width - left - right)
	if renderOptions.Height != nil {
		renderOptions = renderOptions.UpdateHeight(*renderOptions.Height - top - bottom)
	}
	lines := console.RenderLines(core.NewSegments(content), &renderOptions, core.WithRenderLinesStyle(style), core.WithRenderLinesPad(true))
	styleCopy := style
	capacity := len(lines)*(left+right+2) + top + bottom
	if capacity < 0 {
		capacity = 0
	}
	out := make([]core.Segment, 0, capacity)
	blank := core.Segment{Text: strings.Repeat(" ", width) + "\n", Style: &styleCopy}
	for index := 0; index < top; index++ {
		out = append(out, blank)
	}
	var leftSegment *core.Segment
	if left > 0 {
		value := core.Segment{Text: strings.Repeat(" ", left), Style: &styleCopy}
		leftSegment = &value
	}
	rightSegments := make([]core.Segment, 0, 2)
	if right > 0 {
		rightSegments = append(rightSegments, core.Segment{Text: strings.Repeat(" ", right), Style: &styleCopy})
	}
	rightSegments = append(rightSegments, core.SegmentLine())
	for _, line := range lines {
		if leftSegment != nil {
			out = append(out, *leftSegment)
		}
		out = append(out, line...)
		out = append(out, rightSegments...)
	}
	for index := 0; index < bottom; index++ {
		out = append(out, blank)
	}
	return out
}

func SyntaxRjust(value string, width int) string { //nolint:revive // exported name mirrors rich.syntax.
	if len([]rune(value)) >= width {
		return value
	}
	return strings.Repeat(" ", width-len([]rune(value))) + value
}

// syntaxLineNumberStyles groups the styles and markers used to render the line
// number column.
type syntaxLineNumberStyles struct {
	background      stylepkg.Style
	number          stylepkg.Style
	highlightNumber stylepkg.Style
	pointer         stylepkg.Style
	pointerText     string
	width           int
}

// codeWidth returns the width of the code, excluding line numbers and padding.
func (s *Syntax) codeWidth(options geometry.ConsoleOptions) int {
	horizontalPadding := s.Padding[3] + s.Padding[1]
	var codeWidth int
	if s.CodeWidth == nil {
		if s.LineNumbers {
			codeWidth = options.MaxWidth - s.numbersColumnWidth() - 1
		} else {
			codeWidth = options.MaxWidth
		}
		codeWidth -= horizontalPadding
	} else {
		codeWidth = *s.CodeWidth
	}
	if codeWidth < 0 {
		codeWidth = 0
	}
	return codeWidth
}

// highlightCode highlights code, applying the configured line range.
func (s *Syntax) highlightCode(code string) *core.Text {
	if s.LineRange != nil {
		return s.Highlight(code, *s.LineRange)
	}
	return s.Highlight(code)
}

// renderUnwrappedSyntax renders syntax without line numbers, word wrap or a
// line range, using the background style to pad and style each line.
func (s *Syntax) renderUnwrappedSyntax(console core.Console, options geometry.ConsoleOptions, codeWidth int, endsOnNL bool, text *core.Text, baseStyle stylepkg.Style) []core.Segment {
	if !endsOnNL {
		text.RemoveSuffix("\n")
	}
	commentStyle := s.theme.GetStyleForToken(TokenComment)
	dimStyle := stylepkg.NewStyle(stylepkg.WithDim(true))
	style := baseStyle.Add(&commentStyle).Add(&dimStyle).Add(&s.BackgroundStyle)
	if s.IndentGuides && !options.AsciiOnly() {
		tabSize := s.TabSize
		text = text.WithIndentGuides(core.IndentGuidesOptions{IndentSize: &tabSize, Style: style})
		crop := geometry.OverflowCrop
		text.SetOverflow(&crop)
	}
	if style.TransparentBackground() {
		renderOptions := options.UpdateWidth(codeWidth)
		return console.Render(text, &renderOptions)
	}
	renderOptions := options.UpdateWidth(codeWidth).Update(geometry.WithOptionsHeight(nil), geometry.WithOptionsJustify(justifyPtr(geometry.JustifyLeft)))
	syntaxLines := console.RenderLines(text, &renderOptions, core.WithRenderLinesStyle(s.BackgroundStyle), core.WithRenderLinesPad(true), core.WithRenderLinesNewLines(true))
	out := make([]core.Segment, 0, len(syntaxLines)*4)
	for _, syntaxLine := range syntaxLines {
		out = append(out, syntaxLine...)
	}
	return out
}

// lineRangeOffset returns the zero-based index of the first line of the
// configured line range.
func (s *Syntax) lineRangeOffset() int {
	if s.LineRange == nil || s.LineRange.Start == nil || *s.LineRange.Start == 0 {
		return 0
	}
	offset := *s.LineRange.Start - 1
	if offset < 0 {
		return 0
	}
	return offset
}

// splitSyntaxLines splits text into lines and slices them to the configured
// line range. It returns false when the range starts past the last line.
func (s *Syntax) splitSyntaxLines(text *core.Text, endsOnNL bool, lineOffset int) (*core.Lines, bool) {
	lines := text.Split("\n", core.SplitOptions{AllowBlank: endsOnNL})
	if s.LineRange == nil {
		return lines, true
	}
	if lineOffset > lines.Len() {
		return nil, false
	}
	end := lines.Len()
	if s.LineRange.End != nil {
		end = *s.LineRange.End
	}
	return core.NewLines(lines.Slice(lineOffset, end)...), true
}

// applyWrappedIndentGuides adds indent guides to all lines before wrapped
// rendering.
func (s *Syntax) applyWrappedIndentGuides(lines *core.Lines, baseStyle stylepkg.Style, asciiOnly bool) *core.Lines {
	if !s.IndentGuides || asciiOnly {
		return lines
	}
	commentStyle := s.theme.GetStyleForToken(TokenComment)
	dimStyle := stylepkg.NewStyle(stylepkg.WithDim(true))
	style := baseStyle.Add(&commentStyle).Add(&dimStyle).Add(&s.BackgroundStyle)
	italicFalse := stylepkg.NewStyle(stylepkg.WithItalic(false))
	guideStyle := style.Add(&italicFalse)
	tabSize := s.TabSize
	joined := core.NewText("\n").Join(lines.All()...)
	return joined.WithIndentGuides(core.IndentGuidesOptions{IndentSize: &tabSize, Style: guideStyle}).Split("\n", core.SplitOptions{AllowBlank: true})
}

// wrapSyntaxLine renders and wraps a single syntax line, returning its
// physical lines.
func (s *Syntax) wrapSyntaxLine(console core.Console, line *core.Text, renderOptions geometry.ConsoleOptions, backgroundStyle stylepkg.Style, transparentBackground, noWrap bool) [][]core.Segment {
	if s.WordWrap {
		wrapOptions := renderOptions.Update(geometry.WithOptionsHeight(nil), geometry.WithOptionsJustify(justifyPtr(geometry.JustifyLeft)))
		return console.RenderLines(line, &wrapOptions, core.WithRenderLinesStyle(backgroundStyle), core.WithRenderLinesPad(!transparentBackground))
	}
	segments := line.RenderSegments(console, "")
	if noWrap {
		return [][]core.Segment{segments}
	}
	return [][]core.Segment{core.AdjustLineLength(segments, renderOptions.MaxWidth, core.WithSegmentStyle(&backgroundStyle), core.WithSegmentPad(!transparentBackground))}
}

// appendSyntaxLine appends the segments for one logical line, including its
// line number column when line numbers are enabled.
func (s *Syntax) appendSyntaxLine(out []core.Segment, wrappedLines [][]core.Segment, lineNo int, newLine core.Segment, numbers syntaxLineNumberStyles) []core.Segment {
	if !s.LineNumbers {
		for _, wrappedLine := range wrappedLines {
			out = append(out, wrappedLine...)
			out = append(out, newLine)
		}
		return out
	}
	leftPad := core.Segment{Text: strings.Repeat(" ", numbers.width) + " ", Style: &numbers.background}
	for index, wrappedLine := range wrappedLines {
		if index == 0 {
			lineColumn := SyntaxRjust(strconv.Itoa(lineNo), numbers.width-2) + " "
			if s.HighlightLines[lineNo] {
				out = append(out, core.Segment{Text: numbers.pointerText, Style: &numbers.pointer})
				out = append(out, core.Segment{Text: lineColumn, Style: &numbers.highlightNumber})
			} else {
				out = append(out, core.Segment{Text: "  ", Style: &numbers.highlightNumber})
				out = append(out, core.Segment{Text: lineColumn, Style: &numbers.number})
			}
		} else {
			out = append(out, leftPad)
		}
		out = append(out, wrappedLine...)
		out = append(out, newLine)
	}
	return out
}

// getSyntax returns the segments for the Syntax object, excluding any
// vertical/horizontal padding. It mirrors Syntax._get_syntax.
func (s *Syntax) getSyntax(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	baseStyle := s.getBaseStyle()
	transparentBackground := baseStyle.TransparentBackground()
	codeWidth := s.codeWidth(options)
	endsOnNL, processedCode := s.processCode(s.Code)
	text := s.highlightCode(processedCode)
	if !s.LineNumbers && !s.WordWrap && s.LineRange == nil {
		return s.renderUnwrappedSyntax(console, options, codeWidth, endsOnNL, text, baseStyle)
	}

	lineOffset := s.lineRangeOffset()
	lines, ok := s.splitSyntaxLines(text, endsOnNL, lineOffset)
	if !ok {
		return nil
	}
	lines = s.applyWrappedIndentGuides(lines, baseStyle, options.AsciiOnly())

	renderOptions := options.UpdateWidth(codeWidth)
	newLine := core.SegmentLine()
	linePointer := "❱ "
	if options.LegacyWindows {
		linePointer = "> "
	}
	backgroundStyle, numberStyle, highlightNumberStyle := s.GetNumberStyles(console)
	numbers := syntaxLineNumberStyles{
		background:      backgroundStyle,
		number:          numberStyle,
		highlightNumber: highlightNumberStyle,
		pointer:         stylepkg.NewStyle(stylepkg.WithColor("red")),
		pointerText:     linePointer,
		width:           s.numbersColumnWidth(),
	}
	noWrap := options.NoWrap != nil && *options.NoWrap
	out := make([]core.Segment, 0, 64)
	lineNo := s.StartLine + lineOffset
	for _, line := range lines.All() {
		wrappedLines := s.wrapSyntaxLine(console, line, renderOptions, backgroundStyle, transparentBackground, noWrap)
		out = s.appendSyntaxLine(out, wrappedLines, lineNo, newLine, numbers)
		lineNo++
	}
	return out
}

func justifyPtr(justify geometry.JustifyMethod) *geometry.JustifyMethod {
	value := justify
	return &value
}

// Compile-time interface checks.
var (
	_ core.Renderable = (*Syntax)(nil)
	_ core.Measurable = (*Syntax)(nil)
)

// synBashCommonStateRules are the rules shared by the Bash lexer states root,
// curly, paren, math and backticks.
var synBashCommonStateRules = []synRuleSpec{
	synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:\b(if|fi|else|while|in|do|done|for|then|return|function|case|select|break|continue|until|esac|elif))`, 1), synSegLookahead(false, `(?m)(?:[\w#$?!*@-])`), synSegAny(`(?m)(?:(\s*))`, 1)),
	synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:\b(alias|bg|bind|builtin|caller|cd|command|compgen|complete|declare|dirs|disown|echo|enable|eval|exec|exit|export|false|fc|fg|getopts|hash|help|history|jobs|kill|let|local|logout|popd|printf|pushd|pwd|read|readonly|set|shift|shopt|source|suspend|test|time|times|trap|true|type|typeset|ulimit|umask|unalias|unset|wait))`, 1), synSegLookahead(true, "(?m)(?:[\\s)`])")),
	synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?m)(?:#!.+\n)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+\n)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+\n)`, 0)),
	synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*\n)`, 0)),
	synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\[\w\W])`, 0)),
	synRule(synBy(synTok(TokenNameVariable), synTok(TokenWhitespace), synTok(TokenOperator)), synNoNext, synSegAny(`(?m)(?:(\b\w+)(\s*)(\+?=))`, 3)),
	synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[\[\]{}()=])`, 0)),
	synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:<<<)`, 0)),
	synRule(synTok(TokenString), synNoNext, synSegBashHeredoc()),
	synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:&&|\|\|)`, 0)),
	synRule(synTok(TokenStringBacktick), synPushList(`backticks`), synSegAny("(?m)(?:`)", 0)),
	synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:(?s)\$?"(\\.|[^"\\$])*")`, 1)),
	synRule(synTok(TokenStringDouble), synPushList(synStateString), synSegAny(`(?m)(?:")`, 0)),
	synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:(?s)\$'(\\\\|\\[0-7]+|\\.|[^'\\])*')`, 1)),
	synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:(?s)'.*?')`, 0)),
	synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:;)`, 0)),
	synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:&)`, 0)),
	synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\|)`, 0)),
	synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
	synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+\b)`, 0)),
	synRule(synTok(TokenText), synNoNext, synSegAny("(?m)(?:[^=\\s\\[\\]{}()$\"\\'`\\\\<&|;]+)", 0)),
	synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:<)`, 0)),
	synRule(synTok(TokenKeyword), synPushList(`math`), synSegAny(`(?m)(?:\$\(\()`, 0)),
	synRule(synTok(TokenKeyword), synPushList(`paren`), synSegAny(`(?m)(?:\$\()`, 0)),
	synRule(synTok(TokenStringInterpol), synPushList(`curly`), synSegAny(`(?m)(?:\$\{#?)`, 0)),
	synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$[a-zA-Z_]\w*)`, 0)),
	synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$(?:\d+|[#$?!_*@-]))`, 0)),
	synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\$)`, 0)),
}

// synPHPCommonStateRules are the rules shared by the PHP lexer states php,
// variablevariable, attribute and attributeparams.
var synPHPCommonStateRules = []synRuleSpec{
	synRule(synTok(TokenText), synNoNext, synSegAny(`(?mis)(?:\s+)`, 0)),
	synRule(synTok(TokenPunctuation), synPushList(`attribute`), synSegAny(`(?mis)(?:#\[)`, 0)),
	synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?mis)(?:#.*?\n)`, 0)),
	synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?mis)(?://.*?\n)`, 0)),
	synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mis)(?:/\*\*/)`, 0)),
	synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?mis)(?:/\*\*.*?\*/)`, 0)),
	synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mis)(?:/\*.*?\*/)`, 0)),
	synRule(synBy(synTok(TokenOperator), synTok(TokenText), synTok(TokenNameAttribute)), synNoNext, synSegAny(`(?mis)(?:(->|::)(\s*)((?:[_a-z]|[^\x00-\x7f])(?:\w|[^\x00-\x7f])*))`, 3)),
	synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?mis)(?:[~!%^&*+=|:.<>/@-]+)`, 0)),
	synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?mis)(?:\?)`, 0)),
	synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?mis)(?:[\[\]{}();,]+)`, 0)),
	synRule(synBy(synTok(TokenKeyword), synTok(TokenText), synTok(TokenKeyword)), synNoNext, synSegAny(`(?mis)(?:(new)(\s+)(class)\b)`, 3)),
	synRule(synBy(synTok(TokenKeyword), synTok(TokenText)), synPushList(`classname`), synSegAny(`(?mis)(?:(class)(\s+))`, 2)),
	synRule(synBy(synTok(TokenKeyword), synTok(TokenText)), synNoNext, synSegAny(`(?mis)(?:(function)(\s*))`, 2), synSegLookahead(true, `(?mis)(?:\()`)),
	synRule(synBy(synTok(TokenKeyword), synTok(TokenText), synTok(TokenOperator), synTok(TokenText)), synPushList(`functionname`), synSegAny(`(?mis)(?:(function)(\s+)(&?)(\s*))`, 4)),
	synRule(synBy(synTok(TokenKeyword), synTok(TokenText), synTok(TokenNameConstant)), synNoNext, synSegAny(`(?mis)(?:(const)(\s+)((?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*))`, 3)),
	synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?mis)(?:(and|E_PARSE|old_function|E_ERROR|or|as|E_WARNING|parent|eval|PHP_OS|break|exit|case|extends|PHP_VERSION|cfunction|FALSE|print|for|require|continue|foreach|require_once|declare|return|default|static|do|switch|die|stdClass|echo|else|TRUE|elseif|var|empty|if|xor|enddeclare|include|virtual|endfor|include_once|while|endforeach|global|endif|list|endswitch|new|endwhile|not|array|E_ALL|NULL|final|php_user_filter|interface|implements|public|private|protected|abstract|clone|try|catch|throw|this|use|namespace|trait|yield( from)?|finally|match|readonly)\b)`, 2)),
	synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?mis)(?:(true|false|null)\b)`, 1)),
	synRule(synTok(TokenNameConstant), synNoNext, synSegAny(`(?mis)(?:(__(?:(?:CLASS|DIR|F(?:ILE|UNCTION)|LINE|METHOD|NAMESPACE|PROPERTY|TRAIT)__))\b)`, 1)),
	synRule(synTok(TokenNameVariable), synPushList(`variablevariable`), synSegAny(`(?mis)(?:\$\{)`, 0)),
	synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?mis)(?:\$+(?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*)`, 0)),
	synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?mis)(?:(?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*)`, 0)),
	synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?mis)(?:(\d+\.\d*|\d*\.\d+)(e[+-]?[0-9]+)?)`, 2)),
	synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?mis)(?:\d+e[+-]?[0-9]+)`, 0)),
	synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?mis)(?:0[0-7]+)`, 0)),
	synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?mis)(?:0x[a-f0-9]+)`, 0)),
	synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?mis)(?:\d+)`, 0)),
	synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?mis)(?:0b[01]+)`, 0)),
	synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?mis)(?:'([^'\\]*(?:\\.[^'\\]*)*)')`, 1)),
	synRule(synTok(TokenStringBacktick), synNoNext, synSegAny("(?mis)(?:`([^`\\\\]*(?:\\\\.[^`\\\\]*)*)`)", 1)),
	synRule(synTok(TokenStringDouble), synPushList(synStateString), synSegAny(`(?mis)(?:")`, 0)),
}

var syntaxLexerSpecs = map[string]*syntaxLexerSpec{
	synAliasPython:     synLexerSpecPython(),
	`go`:               synLexerSpecGo(),
	synAliasJavaScript: synLexerSpecJavaScript(),
	synAliasTypeScript: synLexerSpecTypeScript(),
	synAliasRust:       synLexerSpecRust(),
	synAliasBash:       synLexerSpecBash(),
	synAliasHTML:       synLexerSpecHTML(),
	`css`:              synLexerSpecCSS(),
	synAliasTOML:       synLexerSpecTOML(),
	`sql`:              synLexerSpecSQL(),
	synAliasJava:       synLexerSpecJava(),
	synAliasMarkdown:   synLexerSpecMarkdown(),
	`xml`:              synLexerSpecXML(),
	`ini`:              synLexerSpecINI(),
	synAliasDiff:       synLexerSpecDiff(),
	synAliasDocker:     synLexerSpecDocker(),
	synAliasPowerShell: synLexerSpecPowerShell(),
	`lua`:              synLexerSpecLua(),
	`php`:              synLexerSpecPHP(),
}

func synLexerSpecPython() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Python`,
		Aliases:   []string{synAliasPython, `py`, `sage`, `python3`, `py3`, `bazel`, `starlark`, `pyi`},
		Filenames: []string{`*.py`, `*.pyw`, `*.pyi`, `*.jy`, `*.sage`, `*.sc`, `SConstruct`, `SConscript`, `*.bzl`, `BUCK`, `BUILD`, `BUILD.bazel`, `WORKSPACE`, `*.tac`, `*.pye`},
		States:    synPythonStates(),
	}
}

func synPythonStates() map[string][]synRuleSpec {
	states := map[string][]synRuleSpec{}
	for _, part := range []map[string][]synRuleSpec{
		synPythonStatesCore(),
		synPythonStatesFStrings(),
		synPythonStatesStrings(),
		synPythonStatesNames(),
	} {
		for key, rules := range part {
			states[key] = rules
		}
	}
	return states
}

func synPythonStatesCore() map[string][]synRuleSpec {
	return synMergeStateMaps(
		synPythonStatesCorePart1(),
		synPythonStatesCorePart2(),
		synPythonStatesCorePart3(),
		synPythonStatesCorePart4(),
	)
}

func synPythonStatesCorePart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenStringAffix), synTok(TokenStringDoc)), synNoNext, synSegAnchored(`(?m)(?:(\s*)([rRuUbB]{0,2})("""[\s\S]*?"""))`, `(?m)(?:(\s*)([rRuUbB]{0,2})("""[\s\S]*?"""))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*)([rRuUbB]{0,2})("""[\s\S]*?"""))`, 3)),
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenStringAffix), synTok(TokenStringDoc)), synNoNext, synSegAnchored(`(?m)(?:(\s*)([rRuUbB]{0,2})('''[\s\S]*?'''))`, `(?m)(?:(\s*)([rRuUbB]{0,2})('''[\s\S]*?'''))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*)([rRuUbB]{0,2})('''[\s\S]*?'''))`, 3)),
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?m)(?:#!.+$)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+$)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+$)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*$)`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\\\n)`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\\)`, 0)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:s(?:(?:sert|ync)?)|wait)|break|continue|del|e(?:l(?:if|se)|xcept)|f(?:inally|or)|global|if|lambda|nonlocal|pass|r(?:aise|eturn)|try|w(?:hile|ith)|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
			synRule(synBy(synTok(TokenText), synTok(TokenKeyword)), synPushList(`soft-keywords-inner`), synSegAnchored(`(?m)(?:([ \t]*)(match|case)\b)`, `(?m)(?:([ \t]*)(match|case)\b)`, `(?m)(?:([^\x00-\x{10FFFF}][ \t]*)(match|case)\b)`, 2), synSegLookahead(false, `(?m)(?:[ \t]*(?:[:,;=^&|@~)\]}]|(?:and|as|assert|async|await|break|class|continue|def|del|elif|else|except|finally|for|from|global|if|import|in|is|lambda|nonlocal|not|or|pass|raise|return|try|while|with|yield)\b))`)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`funcname`), synSegAny(`(?m)(?:(def)((?:\s|\\\s)+))`, 2)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`classname`), synSegAny(`(?m)(?:(class)((?:\s|\\\s)+))`, 2)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace), synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`fromimport`), synSegAnchored(`(?m)(?:(lazy)((?:\s|\\\s)+)(from)((?:\s|\\\s)+))`, `(?m)(?:(lazy)((?:\s|\\\s)+)(from)((?:\s|\\\s)+))`, `(?m)(?:[^\x00-\x{10FFFF}](lazy)((?:\s|\\\s)+)(from)((?:\s|\\\s)+))`, 4)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace), synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`import`), synSegAnchored(`(?m)(?:(lazy)((?:\s|\\\s)+)(import)((?:\s|\\\s)+))`, `(?m)(?:(lazy)((?:\s|\\\s)+)(import)((?:\s|\\\s)+))`, `(?m)(?:[^\x00-\x{10FFFF}](lazy)((?:\s|\\\s)+)(import)((?:\s|\\\s)+))`, 4)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`fromimport`), synSegAny(`(?m)(?:(from)((?:\s|\\\s)+))`, 2)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`import`), synSegAny(`(?m)(?:(import)((?:\s|\\\s)+))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_0`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_1`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_2`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_3`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_4`), synSegAny(`(?m)(?:([fFtT])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_5`), synSegAny(`(?m)(?:([fFtT])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_6`), synSegAny(`(?m)(?:([fFtT])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_7`), synSegAny(`(?m)(?:([fFtT])('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`tdqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`tsqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`dqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`sqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_8`), synSegAny(`(?m)(?:([uU]?)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_9`), synSegAny(`(?m)(?:([uU]?)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_10`), synSegAny(`(?m)(?:([uU]?)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_11`), synSegAny(`(?m)(?:([uU]?)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_12`), synSegAny(`(?m)(?:([bB])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_13`), synSegAny(`(?m)(?:([bB])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_14`), synSegAny(`(?m)(?:([bB])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_15`), synSegAny(`(?m)(?:([bB])('))`, 2)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\S\n]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:(\d(?:_?\d)*\.(?:\d(?:_?\d)*)?|(?:\d(?:_?\d)*)?\.\d(?:_?\d)*)([eE][+-]?\d(?:_?\d)*)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*[eE][+-]?\d(?:_?\d)*j?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO](?:_?[0-7])+)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](?:_?[01])+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](?:_?[a-fA-F0-9])+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:!=|==|<<|>>|:=|[-~+/*%=<>&^|.])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\]{}:(),;[])`, 0)),
			synRule(synTok(TokenOperatorWord), synNoNext, synSegAny(`(?m)(?:(in|is|and|or|not)\b)`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:sync for|wait)|else|for|if|lambda|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(__import__|a(?:bs|iter|ll|ny)|b(?:in|ool|reakpoint|yte(?:array|s))|c(?:allable|hr|lassmethod|omp(?:ile|lex))|d(?:elattr|i(?:ct|r|vmod))|e(?:numerate|val)|f(?:ilter|(?:loa|orma|rozen(?:dic|se))t)|g(?:etattr|lobals)|h(?:as(?:attr|h)|ex)|i(?:d|n(?:(?:(?:pu)?)t)|s(?:instance|subclass)|ter)|l(?:en|ist|ocals)|m(?:a(?:[px])|emoryview|in)|next|o(?:bject|ct|pen|rd)|p(?:ow|r(?:int|operty))|r(?:ange|e(?:pr|versed)|ound)|s(?:e(?:ntinel|t(?:(?:attr)?))|lice|orted|t(?:aticmethod|r)|u(?:m|per))|t(?:(?:upl|yp)e)|vars|zip)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(self|Ellipsis|NotImplemented|cls)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(A(?:(?:rithmetic|ssertion|ttribute)Error)|B(?:aseException|lockingIOError|rokenPipeError|ufferError|ytesWarning)|C(?:(?:hildProcess|onnection(?:(?:Aborted|Re(?:fused|set))?))Error)|DeprecationWarning|E(?:OFError|n(?:codingWarning|vironmentError)|xception)|F(?:ile(?:(?:Exists|NotFound)Error)|loatingPointError|utureWarning)|GeneratorExit|I(?:OError|mport(?:Error|Warning)|(?:n(?:de(?:ntation|x)|terrupted)|sADirectory)Error)|Key(?:Error|boardInterrupt)|LookupError|M(?:(?:emory|oduleNotFound)Error)|N(?:(?:ame|ot(?:ADirectory|Implemented))Error)|O(?:(?:S|verflow)Error)|P(?:e(?:ndingDeprecationWarning|rmissionError)|rocessLookupError)|R(?:e(?:cursionError|ferenceError|sourceWarning)|untime(?:Error|Warning))|S(?:top(?:(?:(?:Async)?)Iteration)|y(?:ntax(?:Error|Warning)|stemE(?:rror|xit)))|T(?:(?:ab|imeout|ype)Error)|U(?:n(?:boundLocalError|icode(?:DecodeError|E(?:(?:(?:ncodeE)?)rror)|TranslateError|Warning))|serWarning)|V(?:(?:MS|alue)Error)|W(?:arning|indowsError)|ZeroDivisionError)\b)`, 1)),
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
			synRule(synTok(TokenNameVariableMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:annotations|bases|c(?:l(?:ass|osure)|ode)|d(?:efaults|ict|oc)|f(?:ile|unc)|globals|kwdefaults|m(?:odule|ro)|name|objclass|qualname|s(?:elf|lots)|weakref)__))\b)`, 1)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?m)(?:@[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:@)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
	}
}

func synPythonStatesCorePart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`keywords`: {
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:s(?:(?:sert|ync)?)|wait)|break|continue|del|e(?:l(?:if|se)|xcept)|f(?:inally|or)|global|if|lambda|nonlocal|pass|r(?:aise|eturn)|try|w(?:hile|ith)|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
		},
		`soft-keywords`: {
			synRule(synBy(synTok(TokenText), synTok(TokenKeyword)), synPushList(`soft-keywords-inner`), synSegAnchored(`(?m)(?:([ \t]*)(match|case)\b)`, `(?m)(?:([ \t]*)(match|case)\b)`, `(?m)(?:([^\x00-\x{10FFFF}][ \t]*)(match|case)\b)`, 2), synSegLookahead(false, `(?m)(?:[ \t]*(?:[:,;=^&|@~)\]}]|(?:and|as|assert|async|await|break|class|continue|def|del|elif|else|except|finally|for|from|global|if|import|in|is|lambda|nonlocal|not|or|pass|raise|return|try|while|with|yield)\b))`)),
		},
	}
}

func synPythonStatesCorePart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`expr`: {
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_0`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_1`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_2`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_3`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_4`), synSegAny(`(?m)(?:([fFtT])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_5`), synSegAny(`(?m)(?:([fFtT])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_6`), synSegAny(`(?m)(?:([fFtT])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_7`), synSegAny(`(?m)(?:([fFtT])('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`tdqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`tsqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`dqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`sqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_8`), synSegAny(`(?m)(?:([uU]?)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_9`), synSegAny(`(?m)(?:([uU]?)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_10`), synSegAny(`(?m)(?:([uU]?)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_11`), synSegAny(`(?m)(?:([uU]?)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_12`), synSegAny(`(?m)(?:([bB])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_13`), synSegAny(`(?m)(?:([bB])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_14`), synSegAny(`(?m)(?:([bB])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_15`), synSegAny(`(?m)(?:([bB])('))`, 2)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\S\n]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:(\d(?:_?\d)*\.(?:\d(?:_?\d)*)?|(?:\d(?:_?\d)*)?\.\d(?:_?\d)*)([eE][+-]?\d(?:_?\d)*)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*[eE][+-]?\d(?:_?\d)*j?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO](?:_?[0-7])+)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](?:_?[01])+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](?:_?[a-fA-F0-9])+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:!=|==|<<|>>|:=|[-~+/*%=<>&^|.])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\]{}:(),;[])`, 0)),
			synRule(synTok(TokenOperatorWord), synNoNext, synSegAny(`(?m)(?:(in|is|and|or|not)\b)`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:sync for|wait)|else|for|if|lambda|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(__import__|a(?:bs|iter|ll|ny)|b(?:in|ool|reakpoint|yte(?:array|s))|c(?:allable|hr|lassmethod|omp(?:ile|lex))|d(?:elattr|i(?:ct|r|vmod))|e(?:numerate|val)|f(?:ilter|(?:loa|orma|rozen(?:dic|se))t)|g(?:etattr|lobals)|h(?:as(?:attr|h)|ex)|i(?:d|n(?:(?:(?:pu)?)t)|s(?:instance|subclass)|ter)|l(?:en|ist|ocals)|m(?:a(?:[px])|emoryview|in)|next|o(?:bject|ct|pen|rd)|p(?:ow|r(?:int|operty))|r(?:ange|e(?:pr|versed)|ound)|s(?:e(?:ntinel|t(?:(?:attr)?))|lice|orted|t(?:aticmethod|r)|u(?:m|per))|t(?:(?:upl|yp)e)|vars|zip)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(self|Ellipsis|NotImplemented|cls)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(A(?:(?:rithmetic|ssertion|ttribute)Error)|B(?:aseException|lockingIOError|rokenPipeError|ufferError|ytesWarning)|C(?:(?:hildProcess|onnection(?:(?:Aborted|Re(?:fused|set))?))Error)|DeprecationWarning|E(?:OFError|n(?:codingWarning|vironmentError)|xception)|F(?:ile(?:(?:Exists|NotFound)Error)|loatingPointError|utureWarning)|GeneratorExit|I(?:OError|mport(?:Error|Warning)|(?:n(?:de(?:ntation|x)|terrupted)|sADirectory)Error)|Key(?:Error|boardInterrupt)|LookupError|M(?:(?:emory|oduleNotFound)Error)|N(?:(?:ame|ot(?:ADirectory|Implemented))Error)|O(?:(?:S|verflow)Error)|P(?:e(?:ndingDeprecationWarning|rmissionError)|rocessLookupError)|R(?:e(?:cursionError|ferenceError|sourceWarning)|untime(?:Error|Warning))|S(?:top(?:(?:(?:Async)?)Iteration)|y(?:ntax(?:Error|Warning)|stemE(?:rror|xit)))|T(?:(?:ab|imeout|ype)Error)|U(?:n(?:boundLocalError|icode(?:DecodeError|E(?:(?:(?:ncodeE)?)rror)|TranslateError|Warning))|serWarning)|V(?:(?:MS|alue)Error)|W(?:arning|indowsError)|ZeroDivisionError)\b)`, 1)),
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
			synRule(synTok(TokenNameVariableMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:annotations|bases|c(?:l(?:ass|osure)|ode)|d(?:efaults|ict|oc)|f(?:ile|unc)|globals|kwdefaults|m(?:odule|ro)|name|objclass|qualname|s(?:elf|lots)|weakref)__))\b)`, 1)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?m)(?:@[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:@)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
	}
}

func synPythonStatesCorePart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`rfstringescape`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
		},
		`tdqf`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`fstrings-double`: {
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`_tmp_0`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`tsqf`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
	}
}

func synPythonStatesFStrings() map[string][]synRuleSpec {
	return synMergeStateMaps(
		synPythonStatesFStringsPart1(),
		synPythonStatesFStringsPart2(),
		synPythonStatesFStringsPart3(),
	)
}

func synPythonStatesFStringsPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`fstrings-single`: {
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`_tmp_1`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`dqf`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`_tmp_2`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`sqf`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
	}
}

func synPythonStatesFStringsPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_3`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`fstringescape`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
		},
		`stringescape`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
		},
		`bytesescape`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
		},
		`_tmp_4`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
	}
}

func synPythonStatesFStringsPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_5`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`_tmp_6`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
		`_tmp_7`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\{\{)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\}\})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`expr-inside-fstring`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"{}\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
		},
	}
}

func synPythonStatesStrings() map[string][]synRuleSpec {
	return synMergeStateMaps(
		synPythonStatesStringsPart1(),
		synPythonStatesStringsPart2(),
		synPythonStatesStringsPart3(),
		synPythonStatesStringsPart4(),
	)
}

func synPythonStatesStringsPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`tdqs`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`strings-double`: {
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
		`_tmp_8`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`tsqs`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`strings-single`: {
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
	}
}

func synPythonStatesStringsPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_9`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`dqs`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
		`_tmp_10`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
		`sqs`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
	}
}

func synPythonStatesStringsPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_11`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\(N\{.*?\}|u[a-fA-F0-9]{4}|U[a-fA-F0-9]{8}))`, 1)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
		`_tmp_12`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`_tmp_13`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
		},
		`_tmp_14`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\"|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
	}
}

func synPythonStatesStringsPart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_15`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([\\abfnrtv"\']|\n|x[a-fA-F0-9]{2}|[0-7]{1,3}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\\\|\\'|\\\n)`, 0)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:%(\(\w+\))?[-#0 +]*([0-9]+|[*])?(\.([0-9]+|[*]))?[hlL]?[E-GXc-giorsaux%])`, 4)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?m)(?:\{((\w+)((\.\w+)|(\[[^\]]+\]))*)?(![sra])?(:(.?[<>=\^])?[-+ ]?#?0?(\d+)?,?(\.\d+)?[E-GXb-gnosx%]?)?\})`, 10)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\\'"%{\n]+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[\'"\\])`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:%|(\{{1,2}))`, 1)),
		},
	}
}

func synPythonStatesNames() map[string][]synRuleSpec {
	return synMergeStateMaps(
		synPythonStatesNamesPart1(),
		synPythonStatesNamesPart2(),
		synPythonStatesNamesPart3(),
		synPythonStatesNamesPart4(),
	)
}

func synPythonStatesNamesPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`numbers`: {
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:(\d(?:_?\d)*\.(?:\d(?:_?\d)*)?|(?:\d(?:_?\d)*)?\.\d(?:_?\d)*)([eE][+-]?\d(?:_?\d)*)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*[eE][+-]?\d(?:_?\d)*j?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO](?:_?[0-7])+)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](?:_?[01])+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](?:_?[a-fA-F0-9])+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*)`, 0)),
		},
		`expr-keywords`: {
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:sync for|wait)|else|for|if|lambda|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
		},
		`builtins`: {
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(__import__|a(?:bs|iter|ll|ny)|b(?:in|ool|reakpoint|yte(?:array|s))|c(?:allable|hr|lassmethod|omp(?:ile|lex))|d(?:elattr|i(?:ct|r|vmod))|e(?:numerate|val)|f(?:ilter|(?:loa|orma|rozen(?:dic|se))t)|g(?:etattr|lobals)|h(?:as(?:attr|h)|ex)|i(?:d|n(?:(?:(?:pu)?)t)|s(?:instance|subclass)|ter)|l(?:en|ist|ocals)|m(?:a(?:[px])|emoryview|in)|next|o(?:bject|ct|pen|rd)|p(?:ow|r(?:int|operty))|r(?:ange|e(?:pr|versed)|ound)|s(?:e(?:ntinel|t(?:(?:attr)?))|lice|orted|t(?:aticmethod|r)|u(?:m|per))|t(?:(?:upl|yp)e)|vars|zip)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(self|Ellipsis|NotImplemented|cls)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(A(?:(?:rithmetic|ssertion|ttribute)Error)|B(?:aseException|lockingIOError|rokenPipeError|ufferError|ytesWarning)|C(?:(?:hildProcess|onnection(?:(?:Aborted|Re(?:fused|set))?))Error)|DeprecationWarning|E(?:OFError|n(?:codingWarning|vironmentError)|xception)|F(?:ile(?:(?:Exists|NotFound)Error)|loatingPointError|utureWarning)|GeneratorExit|I(?:OError|mport(?:Error|Warning)|(?:n(?:de(?:ntation|x)|terrupted)|sADirectory)Error)|Key(?:Error|boardInterrupt)|LookupError|M(?:(?:emory|oduleNotFound)Error)|N(?:(?:ame|ot(?:ADirectory|Implemented))Error)|O(?:(?:S|verflow)Error)|P(?:e(?:ndingDeprecationWarning|rmissionError)|rocessLookupError)|R(?:e(?:cursionError|ferenceError|sourceWarning)|untime(?:Error|Warning))|S(?:top(?:(?:(?:Async)?)Iteration)|y(?:ntax(?:Error|Warning)|stemE(?:rror|xit)))|T(?:(?:ab|imeout|ype)Error)|U(?:n(?:boundLocalError|icode(?:DecodeError|E(?:(?:(?:ncodeE)?)rror)|TranslateError|Warning))|serWarning)|V(?:(?:MS|alue)Error)|W(?:arning|indowsError)|ZeroDivisionError)\b)`, 1)),
		},
		`magicfuncs`: {
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
		},
		`magicvars`: {
			synRule(synTok(TokenNameVariableMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:annotations|bases|c(?:l(?:ass|osure)|ode)|d(?:efaults|ict|oc)|f(?:ile|unc)|globals|kwdefaults|m(?:odule|ro)|name|objclass|qualname|s(?:elf|lots)|weakref)__))\b)`, 1)),
		},
		`name`: {
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?m)(?:@[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:@)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
	}
}

func synPythonStatesNamesPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`expr-inside-fstring`: {
			synRule(synTok(TokenPunctuation), synPushList(`expr-inside-fstring-inner`), synSegAny(`(?m)(?:[{([])`, 0)),
			synRule(synTok(TokenStringInterpol), synPop(1), synSegAny(`(?m)(?:(=\s*)?(![sraf])?\})`, 2)),
			synRule(synTok(TokenStringInterpol), synPop(1), synSegAny(`(?m)(?:(=\s*)?(![sraf])?:)`, 2)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_0`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_1`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_2`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_3`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_4`), synSegAny(`(?m)(?:([fFtT])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_5`), synSegAny(`(?m)(?:([fFtT])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_6`), synSegAny(`(?m)(?:([fFtT])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_7`), synSegAny(`(?m)(?:([fFtT])('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`tdqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`tsqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`dqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`sqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_8`), synSegAny(`(?m)(?:([uU]?)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_9`), synSegAny(`(?m)(?:([uU]?)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_10`), synSegAny(`(?m)(?:([uU]?)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_11`), synSegAny(`(?m)(?:([uU]?)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_12`), synSegAny(`(?m)(?:([bB])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_13`), synSegAny(`(?m)(?:([bB])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_14`), synSegAny(`(?m)(?:([bB])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_15`), synSegAny(`(?m)(?:([bB])('))`, 2)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\S\n]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:(\d(?:_?\d)*\.(?:\d(?:_?\d)*)?|(?:\d(?:_?\d)*)?\.\d(?:_?\d)*)([eE][+-]?\d(?:_?\d)*)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*[eE][+-]?\d(?:_?\d)*j?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO](?:_?[0-7])+)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](?:_?[01])+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](?:_?[a-fA-F0-9])+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:!=|==|<<|>>|:=|[-~+/*%=<>&^|.])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\]{}:(),;[])`, 0)),
			synRule(synTok(TokenOperatorWord), synNoNext, synSegAny(`(?m)(?:(in|is|and|or|not)\b)`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:sync for|wait)|else|for|if|lambda|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(__import__|a(?:bs|iter|ll|ny)|b(?:in|ool|reakpoint|yte(?:array|s))|c(?:allable|hr|lassmethod|omp(?:ile|lex))|d(?:elattr|i(?:ct|r|vmod))|e(?:numerate|val)|f(?:ilter|(?:loa|orma|rozen(?:dic|se))t)|g(?:etattr|lobals)|h(?:as(?:attr|h)|ex)|i(?:d|n(?:(?:(?:pu)?)t)|s(?:instance|subclass)|ter)|l(?:en|ist|ocals)|m(?:a(?:[px])|emoryview|in)|next|o(?:bject|ct|pen|rd)|p(?:ow|r(?:int|operty))|r(?:ange|e(?:pr|versed)|ound)|s(?:e(?:ntinel|t(?:(?:attr)?))|lice|orted|t(?:aticmethod|r)|u(?:m|per))|t(?:(?:upl|yp)e)|vars|zip)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(self|Ellipsis|NotImplemented|cls)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(A(?:(?:rithmetic|ssertion|ttribute)Error)|B(?:aseException|lockingIOError|rokenPipeError|ufferError|ytesWarning)|C(?:(?:hildProcess|onnection(?:(?:Aborted|Re(?:fused|set))?))Error)|DeprecationWarning|E(?:OFError|n(?:codingWarning|vironmentError)|xception)|F(?:ile(?:(?:Exists|NotFound)Error)|loatingPointError|utureWarning)|GeneratorExit|I(?:OError|mport(?:Error|Warning)|(?:n(?:de(?:ntation|x)|terrupted)|sADirectory)Error)|Key(?:Error|boardInterrupt)|LookupError|M(?:(?:emory|oduleNotFound)Error)|N(?:(?:ame|ot(?:ADirectory|Implemented))Error)|O(?:(?:S|verflow)Error)|P(?:e(?:ndingDeprecationWarning|rmissionError)|rocessLookupError)|R(?:e(?:cursionError|ferenceError|sourceWarning)|untime(?:Error|Warning))|S(?:top(?:(?:(?:Async)?)Iteration)|y(?:ntax(?:Error|Warning)|stemE(?:rror|xit)))|T(?:(?:ab|imeout|ype)Error)|U(?:n(?:boundLocalError|icode(?:DecodeError|E(?:(?:(?:ncodeE)?)rror)|TranslateError|Warning))|serWarning)|V(?:(?:MS|alue)Error)|W(?:arning|indowsError)|ZeroDivisionError)\b)`, 1)),
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
			synRule(synTok(TokenNameVariableMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:annotations|bases|c(?:l(?:ass|osure)|ode)|d(?:efaults|ict|oc)|f(?:ile|unc)|globals|kwdefaults|m(?:odule|ro)|name|objclass|qualname|s(?:elf|lots)|weakref)__))\b)`, 1)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?m)(?:@[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:@)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
	}
}

func synPythonStatesNamesPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`expr-inside-fstring-inner`: {
			synRule(synTok(TokenPunctuation), synPushList(`expr-inside-fstring-inner`), synSegAny(`(?m)(?:[{([])`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:[\])}])`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_0`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_1`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_2`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_3`), synSegAny(`(?mi)(?:(?i)(r[ft]|[ft]r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_4`), synSegAny(`(?m)(?:([fFtT])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_5`), synSegAny(`(?m)(?:([fFtT])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_6`), synSegAny(`(?m)(?:([fFtT])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_7`), synSegAny(`(?m)(?:([fFtT])('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`tdqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`tsqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`dqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`sqs`), synSegAny(`(?mi)(?:(?i)(rb|br|r)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_8`), synSegAny(`(?m)(?:([uU]?)("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_9`), synSegAny(`(?m)(?:([uU]?)('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_10`), synSegAny(`(?m)(?:([uU]?)("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_11`), synSegAny(`(?m)(?:([uU]?)('))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_12`), synSegAny(`(?m)(?:([bB])("""))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_13`), synSegAny(`(?m)(?:([bB])('''))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringDouble)), synPushList(`_tmp_14`), synSegAny(`(?m)(?:([bB])("))`, 2)),
			synRule(synBy(synTok(TokenStringAffix), synTok(TokenStringSingle)), synPushList(`_tmp_15`), synSegAny(`(?m)(?:([bB])('))`, 2)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\S\n]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:(\d(?:_?\d)*\.(?:\d(?:_?\d)*)?|(?:\d(?:_?\d)*)?\.\d(?:_?\d)*)([eE][+-]?\d(?:_?\d)*)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*[eE][+-]?\d(?:_?\d)*j?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO](?:_?[0-7])+)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](?:_?[01])+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](?:_?[a-fA-F0-9])+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d(?:_?\d)*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:!=|==|<<|>>|:=|[-~+/*%=<>&^|.])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\]{}:(),;[])`, 0)),
			synRule(synTok(TokenOperatorWord), synNoNext, synSegAny(`(?m)(?:(in|is|and|or|not)\b)`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:sync for|wait)|else|for|if|lambda|yield(?:(?: from)?))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:((?:Fals|Non|Tru)e)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(__import__|a(?:bs|iter|ll|ny)|b(?:in|ool|reakpoint|yte(?:array|s))|c(?:allable|hr|lassmethod|omp(?:ile|lex))|d(?:elattr|i(?:ct|r|vmod))|e(?:numerate|val)|f(?:ilter|(?:loa|orma|rozen(?:dic|se))t)|g(?:etattr|lobals)|h(?:as(?:attr|h)|ex)|i(?:d|n(?:(?:(?:pu)?)t)|s(?:instance|subclass)|ter)|l(?:en|ist|ocals)|m(?:a(?:[px])|emoryview|in)|next|o(?:bject|ct|pen|rd)|p(?:ow|r(?:int|operty))|r(?:ange|e(?:pr|versed)|ound)|s(?:e(?:ntinel|t(?:(?:attr)?))|lice|orted|t(?:aticmethod|r)|u(?:m|per))|t(?:(?:upl|yp)e)|vars|zip)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(self|Ellipsis|NotImplemented|cls)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegLookbehind(), synSegAny(`(?m)(?:(A(?:(?:rithmetic|ssertion|ttribute)Error)|B(?:aseException|lockingIOError|rokenPipeError|ufferError|ytesWarning)|C(?:(?:hildProcess|onnection(?:(?:Aborted|Re(?:fused|set))?))Error)|DeprecationWarning|E(?:OFError|n(?:codingWarning|vironmentError)|xception)|F(?:ile(?:(?:Exists|NotFound)Error)|loatingPointError|utureWarning)|GeneratorExit|I(?:OError|mport(?:Error|Warning)|(?:n(?:de(?:ntation|x)|terrupted)|sADirectory)Error)|Key(?:Error|boardInterrupt)|LookupError|M(?:(?:emory|oduleNotFound)Error)|N(?:(?:ame|ot(?:ADirectory|Implemented))Error)|O(?:(?:S|verflow)Error)|P(?:e(?:ndingDeprecationWarning|rmissionError)|rocessLookupError)|R(?:e(?:cursionError|ferenceError|sourceWarning)|untime(?:Error|Warning))|S(?:top(?:(?:(?:Async)?)Iteration)|y(?:ntax(?:Error|Warning)|stemE(?:rror|xit)))|T(?:(?:ab|imeout|ype)Error)|U(?:n(?:boundLocalError|icode(?:DecodeError|E(?:(?:(?:ncodeE)?)rror)|TranslateError|Warning))|serWarning)|V(?:(?:MS|alue)Error)|W(?:arning|indowsError)|ZeroDivisionError)\b)`, 1)),
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
			synRule(synTok(TokenNameVariableMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:annotations|bases|c(?:l(?:ass|osure)|ode)|d(?:efaults|ict|oc)|f(?:ile|unc)|globals|kwdefaults|m(?:odule|ro)|name|objclass|qualname|s(?:elf|lots)|weakref)__))\b)`, 1)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?m)(?:@[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:@)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
	}
}

func synPythonStatesNamesPart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`soft-keywords-inner`: {
			synRule(synBy(synTok(TokenWhitespace), synUseSelf(), synTok(TokenKeyword)), synNoNext, synSegAny(`(?m)(?:(\s+)([^\n_]*)(_\b))`, 3)),
			synRule(synNoAction, synPop(1)),
		},
		`funcname`: {
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(__(?:(?:a(?:bs|dd|e(?:nter|xit)|iter|n(?:d|ext)|wait)|b(?:ool|ytes)|c(?:all|o(?:mplex|ntains))|d(?:el(?:(?:attr|ete|item)?)|i(?:r|vmod))|e(?:nter|q|xit)|f(?:lo(?:at|ordiv)|ormat)|g(?:et(?:(?:attr(?:(?:ibute)?)|item)?)|[et])|hash|i(?:a(?:(?:[dn])d)|floordiv|lshift|m(?:atmul|od|ul)|n(?:dex|it|stancecheck|(?:(?:ver)?)t)|or|pow|rshift|sub|t(?:er|ruediv)|xor)|l(?:en(?:(?:gth_hint)?)|shift|[et])|m(?:atmul|issing|od|ul)|ne(?:(?:xt|[gw])?)|or|p(?:o(?:[sw])|repare)|r(?:a(?:(?:[dn])d)|divmod|e(?:pr|versed)|floordiv|lshift|m(?:atmul|od|ul)|o(?:r|und)|pow|rshift|s(?:hift|ub)|truediv|xor)|s(?:et(?:(?:attr|item)?)|tr|ub(?:(?:classcheck)?))|truediv|xor)__))\b)`, 1)),
			synRule(synTok(TokenNameFunction), synPop(1), synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		`classname`: {
			synRule(synTok(TokenNameClass), synPop(1), synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
		},
		`import`: {
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeyword), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\s+)(as)(\s+))`, 3)),
			synRule(synTok(TokenNameNamespace), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
			synRule(synTok(TokenNameNamespace), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\s*)(,)(\s*))`, 3)),
			synRule(synNoAction, synPop(1)),
		},
		`fromimport`: {
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeywordNamespace)), synPop(1), synSegAny(`(?m)(?:(\s+)(import)\b)`, 2)),
			synRule(synTok(TokenNameNamespace), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
			synRule(synTok(TokenKeywordConstant), synPop(1), synSegAny(`(?m)(?:None\b)`, 0)),
			synRule(synTok(TokenNameNamespace), synNoNext, synSegAny(`(?m)(?:[A-Z_a-zªµºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮͰ-ʹͶ-ͷͻ-ͽͿΆΈ-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԯԱ-Ֆՙՠ-ֈא-תׯ-ײؠ-يٮ-ٯٱ-ۓەۥ-ۦۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪߴ-ߵߺࠀ-ࠕࠚࠤࠨࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॱ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะาเ-ๆກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາຽເ-ໄໆໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៗៜᠠ-ᡸᢀ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᪧᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿᳩ-ᳬᳮ-ᳱᳵ-ᳶᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼⁱⁿₐ-ₜℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳮⳲ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ々-〇〡-〩〱-〵〸-〼ぁ-ゖゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘟꘪ-ꘫꙀ-ꙮꙿ-ꚝꚠ-ꛯꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧏꧠ-ꧤꧦ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫝꫠ-ꫪꫲ-ꫴꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹﹱﹳﹷﹹﹻﹽﹿ-ﻼＡ-Ｚａ-ｚｦ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍊𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑢠-𑣟𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭀-𖭃𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐𖾓-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𞠀-𞣄𞤀-𞥃𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀][0-9A-Z_a-zªµ·ºÀ-ÖØ-öø-ˁˆ-ˑˠ-ˤˬˮ̀-ʹͶ-ͷͻ-ͽͿΆ-ΊΌΎ-ΡΣ-ϵϷ-ҁ҃-҇Ҋ-ԯԱ-Ֆՙՠ-ֈ֑-ֽֿׁ-ׂׄ-ׇׅא-תׯ-ײؐ-ؚؠ-٩ٮ-ۓە-ۜ۟-۪ۨ-ۼۿܐ-݊ݍ-ޱ߀-ߵߺ߽ࠀ-࠭ࡀ-࡛ࡠ-ࡪࢠ-ࢴࢶ-ࢽ࣓-ࣣ࣡-ॣ०-९ॱ-ঃঅ-ঌএ-ঐও-নপ-রলশ-হ়-ৄে-ৈো-ৎৗড়-ঢ়য়-ৣ০-ৱৼ৾ਁ-ਃਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹ਼ਾ-ੂੇ-ੈੋ-੍ੑਖ਼-ੜਫ਼੦-ੵઁ-ઃઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હ઼-ૅે-ૉો-્ૐૠ-ૣ૦-૯ૹ-૿ଁ-ଃଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହ଼-ୄେ-ୈୋ-୍ୖ-ୗଡ଼-ଢ଼ୟ-ୣ୦-୯ୱஂ-ஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹா-ூெ-ைொ-்ௐௗ௦-௯ఀ-ఌఎ-ఐఒ-నప-హఽ-ౄె-ైొ-్ౕ-ౖౘ-ౚౠ-ౣ౦-౯ಀ-ಃಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹ಼-ೄೆ-ೈೊ-್ೕ-ೖೞೠ-ೣ೦-೯ೱ-ೲഀ-ഃഅ-ഌഎ-ഐഒ-ൄെ-ൈൊ-ൎൔ-ൗൟ-ൣ൦-൯ൺ-ൿං-ඃඅ-ඖක-නඳ-රලව-ෆ්ා-ුූෘ-ෟ෦-෯ෲ-ෳก-ฺเ-๎๐-๙ກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ູົ-ຽເ-ໄໆ່-ໍ໐-໙ໜ-ໟༀ༘-༙༠-༩༹༵༷༾-ཇཉ-ཬཱ-྄྆-ྗྙ-ྼ࿆က-၉ၐ-ႝႠ-ჅჇჍა-ჺჼ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፝-፟፩-፱ᎀ-ᎏᎠ-Ᏽᏸ-ᏽᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛮ-ᛸᜀ-ᜌᜎ-᜔ᜠ-᜴ᝀ-ᝓᝠ-ᝬᝮ-ᝰᝲ-ᝳក-៓ៗៜ-៝០-៩᠋-᠍᠐-᠙ᠠ-ᡸᢀ-ᢪᢰ-ᣵᤀ-ᤞᤠ-ᤫᤰ-᤻᥆-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉ᧐-᧚ᨀ-ᨛᨠ-ᩞ᩠-᩿᩼-᪉᪐-᪙ᪧ᪰-᪽ᬀ-ᭋ᭐-᭙᭫-᭳ᮀ-᯳ᰀ-᰷᱀-᱉ᱍ-ᱽᲀ-ᲈᲐ-ᲺᲽ-Ჿ᳐-᳔᳒-᳹ᴀ-᷹᷻-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‿-⁀⁔ⁱⁿₐ-ₜ⃐-⃥⃜⃡-⃰ℂℇℊ-ℓℕ℘-ℝℤΩℨK-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈⰀ-Ⱞⰰ-ⱞⱠ-ⳤⳫ-ⳳⴀ-ⴥⴧⴭⴰ-ⵧⵯ⵿-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞⷠ-ⷿ々-〇〡-〯〱-〵〸-〼ぁ-ゖ゙-゚ゝ-ゟァ-ヺー-ヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꒌꓐ-ꓽꔀ-ꘌꘐ-ꘫꙀ-꙯ꙴ-꙽ꙿ-꛱ꜗ-ꜟꜢ-ꞈꞋ-ꞹꟷ-ꠧꡀ-ꡳꢀ-ꣅ꣐-꣙꣠-ꣷꣻꣽ-꤭ꤰ-꥓ꥠ-ꥼꦀ-꧀ꧏ-꧙ꧠ-ꧾꨀ-ꨶꩀ-ꩍ꩐-꩙ꩠ-ꩶꩺ-ꫂꫛ-ꫝꫠ-ꫯꫲ-꫶ꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꬰ-ꭚꭜ-ꭥꭰ-ꯪ꯬-꯭꯰-꯹가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎ﬀ-ﬆﬓ-ﬗיִ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﱝﱤ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷹ︀-️︠-︯︳-︴﹍-﹏ﹱﹳﹷﹹﹻﹽﹿ-ﻼ０-９Ａ-Ｚ＿ａ-ｚｦ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐅀-𐅴𐇽𐊀-𐊜𐊠-𐋐𐋠𐌀-𐌟𐌭-𐍊𐍐-𐍺𐎀-𐎝𐎠-𐏃𐏈-𐏏𐏑-𐏕𐐀-𐒝𐒠-𐒩𐒰-𐓓𐓘-𐓻𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀-𐨃𐨅-𐨆𐨌-𐨓𐨕-𐨗𐨙-𐨵𐨸-𐨿𐨺𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫦𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐲀-𐲲𐳀-𐳲𐴀-𐴧𐴰-𐴹𐼀-𐼜𐼧𐼰-𐽐𑀀-𑁆𑁦-𑁯𑁿-𑂺𑃐-𑃨𑃰-𑃹𑄀-𑄴𑄶-𑄿𑅄-𑅆𑅐-𑅳𑅶𑆀-𑇄𑇉-𑇌𑇐-𑇚𑇜𑈀-𑈑𑈓-𑈷𑈾𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋪𑋰-𑋹𑌀-𑌃𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌻-𑍄𑍇-𑍈𑍋-𑍍𑍐𑍗𑍝-𑍣𑍦-𑍬𑍰-𑍴𑐀-𑑊𑑐-𑑙𑑞𑒀-𑓅𑓇𑓐-𑓙𑖀-𑖵𑖸-𑗀𑗘-𑗝𑘀-𑙀𑙄𑙐-𑙙𑚀-𑚷𑛀-𑛉𑜀-𑜚𑜝-𑜫𑜰-𑜹𑠀-𑠺𑢠-𑣩𑣿𑨀-𑨾𑩇𑩐-𑪃𑪆-𑪙𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰶𑰸-𑱀𑱐-𑱙𑱲-𑲏𑲒-𑲧𑲩-𑲶𑴀-𑴆𑴈-𑴉𑴋-𑴶𑴺𑴼-𑴽𑴿-𑵇𑵐-𑵙𑵠-𑵥𑵧-𑵨𑵪-𑶎𑶐-𑶑𑶓-𑶘𑶠-𑶩𑻠-𑻶𒀀-𒎙𒐀-𒑮𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖩠-𖩩𖫐-𖫭𖫰-𖫴𖬀-𖬶𖭀-𖭃𖭐-𖭙𖭣-𖭷𖭽-𖮏𖹀-𖹿𖼀-𖽄𖽐-𖽾𖾏-𖾟𖿠-𖿡𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𛲝-𛲞𝅥-𝅩𝅭-𝅲𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝐀-𝑔𝑖-𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒹𝒻𝒽-𝓃𝓅-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔞-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕒-𝚥𝚨-𝛀𝛂-𝛚𝛜-𝛺𝛼-𝜔𝜖-𝜴𝜶-𝝎𝝐-𝝮𝝰-𝞈𝞊-𝞨𝞪-𝟂𝟄-𝟋𝟎-𝟿𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞀪𞠀-𞣄𞣐-𞣖𞤀-𞥊𞥐-𞥙𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀󠄀-󠇯]*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
	}
}

func synLexerSpecGo() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Go`,
		Aliases:   []string{`go`, `golang`},
		Filenames: []string{`*.go`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
				synRule(synBy(synTok(TokenText), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\\)(\n))`, 2)),
				synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?://(.*?)$)`, 1)),
				synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?m)(?:/(\\\n)?[*][\s\S]*?[*](\\\n)?/)`, 2)),
				synRule(synTok(TokenKeywordNamespace), synNoNext, synSegAny(`(?m)(?:(import|package)\b)`, 1)),
				synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?m)(?:(var|func|struct|type|interface|const)\b)`, 1)),
				synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(break|c(?:(?:as|ontinu)e)|def(?:ault|er)|else|f(?:allthrough|or)|go(?:(?:to)?)|if|r(?:ange|eturn)|s(?:elect|witch))\b)`, 1)),
				synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(true|false|iota|nil)\b)`, 1)),
				synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(append|c(?:ap|l(?:ear|ose)|o(?:mplex|py))|delete|imag|len|m(?:a(?:ke|x)|in)|new|p(?:anic|rint(?:(?:ln)?))|re(?:al|cover))\b(\())`, 2)),
				synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?m)(?:(any|b(?:ool|yte)|c(?:han|omp(?:arable|lex(?:128|64)))|error|float(?:32|64)|int(?:(?:16|32|64|8)?)|map|rune|string|uint(?:(?:16|32|64|8|ptr)?))\b)`, 1)),
				synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+i)`, 0)),
				synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+\.\d*([Ee][-+]\d+)?i)`, 1)),
				synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\.\d+([Ee][-+]\d+)?i)`, 1)),
				synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+[Ee][-+]\d+i)`, 0)),
				synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\d+(\.\d+[eE][+\-]?\d+|\.\d*|[eE][+\-]?\d+))`, 1)),
				synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?m)(?:\.\d+([eE][+\-]?\d+)?)`, 1)),
				synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?m)(?:0[bB](_?[01])+)`, 1)),
				synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?m)(?:0[oO]?(_?[0-7])+)`, 1)),
				synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:0[xX](_?[0-9a-fA-F])+)`, 1)),
				synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:(0|[1-9](_?[0-9])*))`, 2)),
				synRule(synTok(TokenStringChar), synNoNext, synSegAny(`(?m)(?:'(\\['"\\abfnrtv]|\\x[0-9a-fA-F]{2}|\\[0-7]{1,3}|\\u[0-9a-fA-F]{4}|\\U[0-9a-fA-F]{8}|[^\\])')`, 1)),
				synRule(synTok(TokenString), synNoNext, synSegAny("(?m)(?:`[^`]*`)", 0)),
				synRule(synTok(TokenString), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
				synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:(<<=|>>=|<<|>>|<=|>=|&\^=|&\^|\+=|-=|\*=|/=|%=|&=|\|=|\^=|&&|\|\||<-|\+\+|--|==|!=|:=|[+\-*/%&!=<>|^]))`, 1)),
				synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:(\.\.\.|[()\[\]{}.,;:~]))`, 1)),
				synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?m)(?:[^\W\d]\w*)`, 0)),
			},
		},
	}
}

func synLexerSpecJavaScript() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `JavaScript`,
		Aliases:   []string{synAliasJavaScript, `js`},
		Filenames: []string{synGlobJS, `*.jsm`, `*.mjs`, `*.cjs`},
		States: synMergeStateMaps(
			synLexerSpecJavaScriptPart1(),
			synLexerSpecJavaScriptPart2(),
			synLexerSpecJavaScriptPart3(),
			synLexerSpecJavaScriptPart4(),
		),
	}
}

func synLexerSpecJavaScriptPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`commentsandwhitespace`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
		},
		`slashstartsregex`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenStringRegex), synPop(1), synSegAny(`(?ms)(?:/(\\.|[^[/\\\n]|\[(\\.|[^\]\\\n])*])+/([gimuysd]+\b|\B))`, 3)),
			synRule(synTok(TokenText), synPushList(`#pop`, `badregex`), synSegLookahead(true, `(?ms)(?:/)`)),
			synRule(synNoAction, synPop(1)),
		},
		`badregex`: {
			synRule(synTok(TokenWhitespace), synPop(1), synSegAny(`(?ms)(?:\n)`, 0)),
		},
	}
}

func synLexerSpecJavaScriptPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?ms)(?:#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, 0)),
			synRule(synTok(TokenText), synPushList(`slashstartsregex`), synSegAnchored(`(?ms)(?:)`, `(?ms)(?:)`, `(?ms)(?:[^\x00-\x{10FFFF}])`, 0), synSegLookahead(true, `(?ms)(?:\s|/|<!--)`)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?ms)(?:0[bB][01]+n?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?ms)(?:0[oO]?[0-7]+n?)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?ms)(?:0[xX][0-9a-fA-F]+n?)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?ms)(?:[0-9]+n)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?ms)(?:(\.[0-9]+|[0-9]+\.[0-9]*|[0-9]+)([eE][-+]?[0-9]+)?)`, 2)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:\.\.\.|=>)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\+\+)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:--)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:~)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?\?=?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?::)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\\)`, 0), synSegLookahead(true, `(?ms)(?:\n)`)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(<<|>>>?|==?|!=?|(?:\*\*|\|\||&&|[-<>+*%&|^/]))=?)`, 1)),
			synRule(synTok(TokenPunctuation), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:[{(\[;,])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:[})\].])`, 0)),
			synRule(synTok(TokenOperatorWord), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(typeof|instanceof|in|void|delete|new)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(constructor|from|as)\b)`, 1)),
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(for|in|while|do|break|return|continue|switch|case|default|if|else|throw|try|catch|finally|yield|await|async|this|of|static|export|import|debugger|extends|super)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(var|let|const|with|function|class)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:(abstract|boolean|byte|char|double|enum|final|float|goto|implements|int|interface|long|native|package|private|protected|public|short|synchronized|throws|transient|volatile)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?ms)(?:(true|false|null|NaN|Infinity|undefined)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?ms)(?:(Array|Boolean|Date|BigInt|Function|Math|ArrayBuffer|Number|Object|RegExp|String|Promise|Proxy|decodeURI|decodeURIComponent|encodeURI|encodeURIComponent|eval|isFinite|isNaN|parseFloat|parseInt|DataView|document|window|globalThis|global|arguments|Symbol|Intl|WeakSet|WeakMap|Set|Map|Reflect|JSON|Atomics|Int(?:8|16|32)Array|BigInt64Array|Float32Array|Float64Array|Uint8ClampedArray|Uint(?:8|16|32)Array|BigUint64Array)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegAny(`(?ms)(?:((?:Eval|Internal|Range|Reference|Syntax|Type|URI)?Error)\b)`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(super)(\s*)(\([\w,?.$\s]+\s*\)))`, 3)),
			synRule(synTok(TokenNameOther), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:([a-zA-Z_?.$][\w?.$]*))`, 1), synSegLookahead(true, `(?ms)(?:\(\) \{)`)),
			synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?ms)(?:(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenStringBacktick), synPushList(`interp`), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
		},
	}
}

func synLexerSpecJavaScriptPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`interp`: {
			synRule(synTok(TokenStringBacktick), synPop(1), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny(`(?ms)(?:\\.)`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`interp-inside`), synSegAny(`(?ms)(?:\$\{)`, 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny(`(?ms)(?:\$)`, 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny("(?ms)(?:[^`\\\\$]+)", 0)),
		},
	}
}

func synLexerSpecJavaScriptPart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`interp-inside`: {
			synRule(synTok(TokenStringInterpol), synPop(1), synSegAny(`(?ms)(?:\})`, 0)),
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?ms)(?:#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, 0)),
			synRule(synTok(TokenText), synPushList(`slashstartsregex`), synSegAnchored(`(?ms)(?:)`, `(?ms)(?:)`, `(?ms)(?:[^\x00-\x{10FFFF}])`, 0), synSegLookahead(true, `(?ms)(?:\s|/|<!--)`)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?ms)(?:0[bB][01]+n?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?ms)(?:0[oO]?[0-7]+n?)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?ms)(?:0[xX][0-9a-fA-F]+n?)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?ms)(?:[0-9]+n)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?ms)(?:(\.[0-9]+|[0-9]+\.[0-9]*|[0-9]+)([eE][-+]?[0-9]+)?)`, 2)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:\.\.\.|=>)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\+\+)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:--)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:~)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?\?=?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?::)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\\)`, 0), synSegLookahead(true, `(?ms)(?:\n)`)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(<<|>>>?|==?|!=?|(?:\*\*|\|\||&&|[-<>+*%&|^/]))=?)`, 1)),
			synRule(synTok(TokenPunctuation), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:[{(\[;,])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:[})\].])`, 0)),
			synRule(synTok(TokenOperatorWord), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(typeof|instanceof|in|void|delete|new)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(constructor|from|as)\b)`, 1)),
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(for|in|while|do|break|return|continue|switch|case|default|if|else|throw|try|catch|finally|yield|await|async|this|of|static|export|import|debugger|extends|super)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(var|let|const|with|function|class)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:(abstract|boolean|byte|char|double|enum|final|float|goto|implements|int|interface|long|native|package|private|protected|public|short|synchronized|throws|transient|volatile)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?ms)(?:(true|false|null|NaN|Infinity|undefined)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?ms)(?:(Array|Boolean|Date|BigInt|Function|Math|ArrayBuffer|Number|Object|RegExp|String|Promise|Proxy|decodeURI|decodeURIComponent|encodeURI|encodeURIComponent|eval|isFinite|isNaN|parseFloat|parseInt|DataView|document|window|globalThis|global|arguments|Symbol|Intl|WeakSet|WeakMap|Set|Map|Reflect|JSON|Atomics|Int(?:8|16|32)Array|BigInt64Array|Float32Array|Float64Array|Uint8ClampedArray|Uint(?:8|16|32)Array|BigUint64Array)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegAny(`(?ms)(?:((?:Eval|Internal|Range|Reference|Syntax|Type|URI)?Error)\b)`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(super)(\s*)(\([\w,?.$\s]+\s*\)))`, 3)),
			synRule(synTok(TokenNameOther), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:([a-zA-Z_?.$][\w?.$]*))`, 1), synSegLookahead(true, `(?ms)(?:\(\) \{)`)),
			synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?ms)(?:(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenStringBacktick), synPushList(`interp`), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
		},
	}
}

func synLexerSpecTypeScript() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `TypeScript`,
		Aliases:   []string{synAliasTypeScript, `ts`},
		Filenames: []string{`*.ts`},
		States: synMergeStateMaps(
			synLexerSpecTypeScriptPart1(),
			synLexerSpecTypeScriptPart2(),
			synLexerSpecTypeScriptPart3(),
		),
	}
}

func synLexerSpecTypeScriptPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(abstract|implements|private|protected|public|readonly)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(enum|interface|override)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(declare|type)\b)`, 1)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?ms)(?:\b(string|boolean|number)\b)`, 1)),
			synRule(synBy(synTok(TokenKeywordReserved), synTok(TokenWhitespace), synTok(TokenNameOther), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\b(module)(\s+)([\w?.$]+)(\s*))`, 4)),
			synRule(synBy(synTok(TokenNameOther), synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace), synTok(TokenKeywordType)), synNoNext, synSegAny(`(?ms)(?:([\w?.$]+)(\s*)(:)(\s*)([\w?.$]+))`, 5)),
			synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?ms)(?:@(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?ms)(?:#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, 0)),
			synRule(synTok(TokenText), synPushList(`slashstartsregex`), synSegAnchored(`(?ms)(?:)`, `(?ms)(?:)`, `(?ms)(?:[^\x00-\x{10FFFF}])`, 0), synSegLookahead(true, `(?ms)(?:\s|/|<!--)`)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?ms)(?:0[bB][01]+n?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?ms)(?:0[oO]?[0-7]+n?)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?ms)(?:0[xX][0-9a-fA-F]+n?)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?ms)(?:[0-9]+n)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?ms)(?:(\.[0-9]+|[0-9]+\.[0-9]*|[0-9]+)([eE][-+]?[0-9]+)?)`, 2)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:\.\.\.|=>)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\+\+)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:--)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:~)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?\?=?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?::)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\\)`, 0), synSegLookahead(true, `(?ms)(?:\n)`)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(<<|>>>?|==?|!=?|(?:\*\*|\|\||&&|[-<>+*%&|^/]))=?)`, 1)),
			synRule(synTok(TokenPunctuation), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:[{(\[;,])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:[})\].])`, 0)),
			synRule(synTok(TokenOperatorWord), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(typeof|instanceof|in|void|delete|new)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(constructor|from|as)\b)`, 1)),
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(for|in|while|do|break|return|continue|switch|case|default|if|else|throw|try|catch|finally|yield|await|async|this|of|static|export|import|debugger|extends|super)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(var|let|const|with|function|class)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:(abstract|boolean|byte|char|double|enum|final|float|goto|implements|int|interface|long|native|package|private|protected|public|short|synchronized|throws|transient|volatile)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?ms)(?:(true|false|null|NaN|Infinity|undefined)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?ms)(?:(Array|Boolean|Date|BigInt|Function|Math|ArrayBuffer|Number|Object|RegExp|String|Promise|Proxy|decodeURI|decodeURIComponent|encodeURI|encodeURIComponent|eval|isFinite|isNaN|parseFloat|parseInt|DataView|document|window|globalThis|global|arguments|Symbol|Intl|WeakSet|WeakMap|Set|Map|Reflect|JSON|Atomics|Int(?:8|16|32)Array|BigInt64Array|Float32Array|Float64Array|Uint8ClampedArray|Uint(?:8|16|32)Array|BigUint64Array)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegAny(`(?ms)(?:((?:Eval|Internal|Range|Reference|Syntax|Type|URI)?Error)\b)`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(super)(\s*)(\([\w,?.$\s]+\s*\)))`, 3)),
			synRule(synTok(TokenNameOther), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:([a-zA-Z_?.$][\w?.$]*))`, 1), synSegLookahead(true, `(?ms)(?:\(\) \{)`)),
			synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?ms)(?:(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenStringBacktick), synPushList(`interp`), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
		},
	}
}

func synLexerSpecTypeScriptPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`commentsandwhitespace`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
		},
		`slashstartsregex`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenStringRegex), synPop(1), synSegAny(`(?ms)(?:/(\\.|[^[/\\\n]|\[(\\.|[^\]\\\n])*])+/([gimuysd]+\b|\B))`, 3)),
			synRule(synTok(TokenText), synPushList(`#pop`, `badregex`), synSegLookahead(true, `(?ms)(?:/)`)),
			synRule(synNoAction, synPop(1)),
		},
		`badregex`: {
			synRule(synTok(TokenWhitespace), synPop(1), synSegAny(`(?ms)(?:\n)`, 0)),
		},
		`interp`: {
			synRule(synTok(TokenStringBacktick), synPop(1), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny(`(?ms)(?:\\.)`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`interp-inside`), synSegAny(`(?ms)(?:\$\{)`, 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny(`(?ms)(?:\$)`, 0)),
			synRule(synTok(TokenStringBacktick), synNoNext, synSegAny("(?ms)(?:[^`\\\\$]+)", 0)),
		},
	}
}

func synLexerSpecTypeScriptPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`interp-inside`: {
			synRule(synTok(TokenStringInterpol), synPop(1), synSegAny(`(?ms)(?:\})`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(abstract|implements|private|protected|public|readonly)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(enum|interface|override)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(declare|type)\b)`, 1)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?ms)(?:\b(string|boolean|number)\b)`, 1)),
			synRule(synBy(synTok(TokenKeywordReserved), synTok(TokenWhitespace), synTok(TokenNameOther), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\b(module)(\s+)([\w?.$]+)(\s*))`, 4)),
			synRule(synBy(synTok(TokenNameOther), synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace), synTok(TokenKeywordType)), synNoNext, synSegAny(`(?ms)(?:([\w?.$]+)(\s*)(:)(\s*)([\w?.$]+))`, 5)),
			synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?ms)(?:@(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?ms)(?:#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, `(?ms)(?:[^\x00-\x{10FFFF}]#! ?/.*?$)`, 0)),
			synRule(synTok(TokenText), synPushList(`slashstartsregex`), synSegAnchored(`(?ms)(?:)`, `(?ms)(?:)`, `(?ms)(?:[^\x00-\x{10FFFF}])`, 0), synSegLookahead(true, `(?ms)(?:\s|/|<!--)`)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?ms)(?:<!--)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?ms)(?://.*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?ms)(?:0[bB][01]+n?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?ms)(?:0[oO]?[0-7]+n?)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?ms)(?:0[xX][0-9a-fA-F]+n?)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?ms)(?:[0-9]+n)`, 0)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?ms)(?:(\.[0-9]+|[0-9]+\.[0-9]*|[0-9]+)([eE][-+]?[0-9]+)?)`, 2)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:\.\.\.|=>)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\+\+)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:--)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:~)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?\?=?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\?)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?::)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:\\)`, 0), synSegLookahead(true, `(?ms)(?:\n)`)),
			synRule(synTok(TokenOperator), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(<<|>>>?|==?|!=?|(?:\*\*|\|\||&&|[-<>+*%&|^/]))=?)`, 1)),
			synRule(synTok(TokenPunctuation), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:[{(\[;,])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:[})\].])`, 0)),
			synRule(synTok(TokenOperatorWord), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(typeof|instanceof|in|void|delete|new)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:\b(constructor|from|as)\b)`, 1)),
			synRule(synTok(TokenKeyword), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(for|in|while|do|break|return|continue|switch|case|default|if|else|throw|try|catch|finally|yield|await|async|this|of|static|export|import|debugger|extends|super)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(var|let|const|with|function|class)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?ms)(?:(abstract|boolean|byte|char|double|enum|final|float|goto|implements|int|interface|long|native|package|private|protected|public|short|synchronized|throws|transient|volatile)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?ms)(?:(true|false|null|NaN|Infinity|undefined)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?ms)(?:(Array|Boolean|Date|BigInt|Function|Math|ArrayBuffer|Number|Object|RegExp|String|Promise|Proxy|decodeURI|decodeURIComponent|encodeURI|encodeURIComponent|eval|isFinite|isNaN|parseFloat|parseInt|DataView|document|window|globalThis|global|arguments|Symbol|Intl|WeakSet|WeakMap|Set|Map|Reflect|JSON|Atomics|Int(?:8|16|32)Array|BigInt64Array|Float32Array|Float64Array|Uint8ClampedArray|Uint(?:8|16|32)Array|BigUint64Array)\b)`, 1)),
			synRule(synTok(TokenNameException), synNoNext, synSegAny(`(?ms)(?:((?:Eval|Internal|Range|Reference|Syntax|Type|URI)?Error)\b)`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:(super)(\s*)(\([\w,?.$\s]+\s*\)))`, 3)),
			synRule(synTok(TokenNameOther), synPushList(`slashstartsregex`), synSegAny(`(?ms)(?:([a-zA-Z_?.$][\w?.$]*))`, 1), synSegLookahead(true, `(?ms)(?:\(\) \{)`)),
			synRule(synTok(TokenNameOther), synNoNext, synSegAny(`(?ms)(?:(?:[$_A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮]|\\u[a-fA-F0-9]{4})(?:(?:[$A-ZÀ-ÖØ-ÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸ-ŹŻŽƁ-ƂƄƆ-ƇƉ-ƋƎ-ƑƓ-ƔƖ-ƘƜ-ƝƟ-ƠƢƤƦ-ƧƩƬƮ-ƯƱ-ƳƵƷ-ƸƼǄǇǊǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǴǶ-ǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺ-ȻȽ-ȾɁɃ-ɆɈɊɌɎͰͲͶͿΆΈ-ΊΌΎ-ΏΑ-ΡΣ-ΫϏϒ-ϔϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹ-ϺϽ-ЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀ-ӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱ-ՖႠ-ჅჇჍᎠ-ᏵᲐ-ᲺᲽ-ᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈ-ἏἘ-ἝἨ-ἯἸ-ἿὈ-ὍὙὛὝὟὨ-ὯᾸ-ΆῈ-ΉῘ-ΊῨ-ῬῸ-Ώℂℇℋ-ℍℐ-ℒℕℙ-ℝℤΩℨK-ℭℰ-ℳℾ-ℿⅅↃⰀ-ⰮⱠⱢ-ⱤⱧⱩⱫⱭ-ⱰⱲⱵⱾ-ⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽ-ꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪ-ꞮꞰ-ꞴꞶꞸＡ-Ｚ𐐀-𐐧𐒰-𐓓𐲀-𐲲𑢠-𑢿𖹀-𖹟𝐀-𝐙𝐴-𝑍𝑨-𝒁𝒜𝒞-𝒟𝒢𝒥-𝒦𝒩-𝒬𝒮-𝒵𝓐-𝓩𝔄-𝔅𝔇-𝔊𝔍-𝔔𝔖-𝔜𝔸-𝔹𝔻-𝔾𝕀-𝕄𝕆𝕊-𝕐𝕬-𝖅𝖠-𝖹𝗔-𝗭𝘈-𝘡𝘼-𝙕𝙰-𝚉𝚨-𝛀𝛢-𝛺𝜜-𝜴𝝖-𝝮𝞐-𝞨𝟊𞤀-𞤡a-zµß-öø-ÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķ-ĸĺļľŀłńņň-ŉŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżž-ƀƃƅƈƌ-ƍƒƕƙ-ƛƞơƣƥƨƪ-ƫƭưƴƶƹ-ƺƽ-ƿǆǉǌǎǐǒǔǖǘǚǜ-ǝǟǡǣǥǧǩǫǭǯ-ǰǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȡȣȥȧȩȫȭȯȱȳ-ȹȼȿ-ɀɂɇɉɋɍɏ-ʓʕ-ʯͱͳͷͻ-ͽΐά-ώϐ-ϑϕ-ϗϙϛϝϟϡϣϥϧϩϫϭϯ-ϳϵϸϻ-ϼа-џѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎ-ӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯՠ-ֈა-ჺჽ-ჿᏸ-ᏽᲀ-ᲈᴀ-ᴫᵫ-ᵷᵹ-ᶚḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕ-ẝẟạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿ-ἇἐ-ἕἠ-ἧἰ-ἷὀ-ὅὐ-ὗὠ-ὧὰ-ώᾀ-ᾇᾐ-ᾗᾠ-ᾧᾰ-ᾴᾶ-ᾷιῂ-ῄῆ-ῇῐ-ΐῖ-ῗῠ-ῧῲ-ῴῶ-ῷℊℎ-ℏℓℯℴℹℼ-ℽⅆ-ⅉⅎↄⰰ-ⱞⱡⱥ-ⱦⱨⱪⱬⱱⱳ-ⱴⱶ-ⱻⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣ-ⳤⳬⳮⳳⴀ-ⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯ-ꜱꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝱ-ꝸꝺꝼꝿꞁꞃꞅꞇꞌꞎꞑꞓ-ꞕꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞯꞵꞷꞹꟺꬰ-ꭚꭠ-ꭥꭰ-ꮿﬀ-ﬆﬓ-ﬗａ-ｚ𐐨-𐑏𐓘-𐓻𐳀-𐳲𑣀-𑣟𖹠-𖹿𝐚-𝐳𝑎-𝑔𝑖-𝑧𝒂-𝒛𝒶-𝒹𝒻𝒽-𝓃𝓅-𝓏𝓪-𝔃𝔞-𝔷𝕒-𝕫𝖆-𝖟𝖺-𝗓𝗮-𝘇𝘢-𝘻𝙖-𝙯𝚊-𝚥𝛂-𝛚𝛜-𝛡𝛼-𝜔𝜖-𝜛𝜶-𝝎𝝐-𝝕𝝰-𝞈𝞊-𝞏𝞪-𝟂𝟄-𝟉𝟋𞤢-𞥃ǅǈǋǲᾈ-ᾏᾘ-ᾟᾨ-ᾯᾼῌῼʰ-ˁˆ-ˑˠ-ˤˬˮʹͺՙـۥ-ۦߴ-ߵߺࠚࠤࠨॱๆໆჼៗᡃᪧᱸ-ᱽᴬ-ᵪᵸᶛ-ᶿⁱⁿₐ-ₜⱼ-ⱽⵯⸯ々〱-〵〻ゝ-ゞー-ヾꀕꓸ-ꓽꘌꙿꚜ-ꚝꜗ-ꜟꝰꞈꟸ-ꟹꧏꧦꩰꫝꫳ-ꫴꭜ-ꭟｰﾞ-ﾟ𖭀-𖭃𖾓-𖾟𖿠-𖿡ªºƻǀ-ǃʔא-תׯ-ײؠ-ؿف-يٮ-ٯٱ-ۓەۮ-ۯۺ-ۼۿܐܒ-ܯݍ-ޥޱߊ-ߪࠀ-ࠕࡀ-ࡘࡠ-ࡪࢠ-ࢴࢶ-ࢽऄ-हऽॐक़-ॡॲ-ঀঅ-ঌএ-ঐও-নপ-রলশ-হঽৎড়-ঢ়য়-ৡৰ-ৱৼਅ-ਊਏ-ਐਓ-ਨਪ-ਰਲ-ਲ਼ਵ-ਸ਼ਸ-ਹਖ਼-ੜਫ਼ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલ-ળવ-હઽૐૠ-ૡૹଅ-ଌଏ-ଐଓ-ନପ-ରଲ-ଳଵ-ହଽଡ଼-ଢ଼ୟ-ୡୱஃஅ-ஊஎ-ஐஒ-கங-சஜஞ-டண-தந-பம-ஹௐఅ-ఌఎ-ఐఒ-నప-హఽౘ-ౚౠ-ౡಀಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠ-ೡೱ-ೲഅ-ഌഎ-ഐഒ-ഺഽൎൔ-ൖൟ-ൡൺ-ൿඅ-ඖක-නඳ-රලව-ෆก-ะา-ำเ-ๅກ-ຂຄງ-ຈຊຍດ-ທນ-ຟມ-ຣລວສ-ຫອ-ະາ-ຳຽເ-ໄໜ-ໟༀཀ-ཇཉ-ཬྈ-ྌက-ဪဿၐ-ၕၚ-ၝၡၥ-ၦၮ-ၰၵ-ႁႎᄀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚᎀ-ᎏᐁ-ᙬᙯ-ᙿᚁ-ᚚᚠ-ᛪᛱ-ᛸᜀ-ᜌᜎ-ᜑᜠ-ᜱᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳៜᠠ-ᡂᡄ-ᡸᢀ-ᢄᢇ-ᢨᢪᢰ-ᣵᤀ-ᤞᥐ-ᥭᥰ-ᥴᦀ-ᦫᦰ-ᧉᨀ-ᨖᨠ-ᩔᬅ-ᬳᭅ-ᭋᮃ-ᮠᮮ-ᮯᮺ-ᯥᰀ-ᰣᱍ-ᱏᱚ-ᱷᳩ-ᳬᳮ-ᳱᳵ-ᳶℵ-ℸⴰ-ⵧⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ〆〼ぁ-ゖゟァ-ヺヿㄅ-ㄯㄱ-ㆎㆠ-ㆺㇰ-ㇿ㐀-䶵一-鿯ꀀ-ꀔꀖ-ꒌꓐ-ꓷꔀ-ꘋꘐ-ꘟꘪ-ꘫꙮꚠ-ꛥꞏꟷꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-ꡳꢂ-ꢳꣲ-ꣷꣻꣽ-ꣾꤊ-ꤥꤰ-ꥆꥠ-ꥼꦄ-ꦲꧠ-ꧤꧧ-ꧯꧺ-ꧾꨀ-ꨨꩀ-ꩂꩄ-ꩋꩠ-ꩯꩱ-ꩶꩺꩾ-ꪯꪱꪵ-ꪶꪹ-ꪽꫀꫂꫛ-ꫜꫠ-ꫪꫲꬁ-ꬆꬉ-ꬎꬑ-ꬖꬠ-ꬦꬨ-ꬮꯀ-ꯢ가-힣ힰ-ퟆퟋ-ퟻ豈-舘並-龎יִײַ-ﬨשׁ-זּטּ-לּמּנּ-סּףּ-פּצּ-ﮱﯓ-ﴽﵐ-ﶏﶒ-ﷇﷰ-ﷻﹰ-ﹴﹶ-ﻼｦ-ｯｱ-ﾝﾠ-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ𐀀-𐀋𐀍-𐀦𐀨-𐀺𐀼-𐀽𐀿-𐁍𐁐-𐁝𐂀-𐃺𐊀-𐊜𐊠-𐋐𐌀-𐌟𐌭-𐍀𐍂-𐍉𐍐-𐍵𐎀-𐎝𐎠-𐏃𐏈-𐏏𐑐-𐒝𐔀-𐔧𐔰-𐕣𐘀-𐜶𐝀-𐝕𐝠-𐝧𐠀-𐠅𐠈𐠊-𐠵𐠷-𐠸𐠼𐠿-𐡕𐡠-𐡶𐢀-𐢞𐣠-𐣲𐣴-𐣵𐤀-𐤕𐤠-𐤹𐦀-𐦷𐦾-𐦿𐨀𐨐-𐨓𐨕-𐨗𐨙-𐨵𐩠-𐩼𐪀-𐪜𐫀-𐫇𐫉-𐫤𐬀-𐬵𐭀-𐭕𐭠-𐭲𐮀-𐮑𐰀-𐱈𐴀-𐴣𐼀-𐼜𐼧𐼰-𐽅𑀃-𑀷𑂃-𑂯𑃐-𑃨𑄃-𑄦𑅄𑅐-𑅲𑅶𑆃-𑆲𑇁-𑇄𑇚𑇜𑈀-𑈑𑈓-𑈫𑊀-𑊆𑊈𑊊-𑊍𑊏-𑊝𑊟-𑊨𑊰-𑋞𑌅-𑌌𑌏-𑌐𑌓-𑌨𑌪-𑌰𑌲-𑌳𑌵-𑌹𑌽𑍐𑍝-𑍡𑐀-𑐴𑑇-𑑊𑒀-𑒯𑓄-𑓅𑓇𑖀-𑖮𑗘-𑗛𑘀-𑘯𑙄𑚀-𑚪𑜀-𑜚𑠀-𑠫𑣿𑨀𑨋-𑨲𑨺𑩐𑩜-𑪃𑪆-𑪉𑪝𑫀-𑫸𑰀-𑰈𑰊-𑰮𑱀𑱲-𑲏𑴀-𑴆𑴈-𑴉𑴋-𑴰𑵆𑵠-𑵥𑵧-𑵨𑵪-𑶉𑶘𑻠-𑻲𒀀-𒎙𒒀-𒕃𓀀-𓐮𔐀-𔙆𖠀-𖨸𖩀-𖩞𖫐-𖫭𖬀-𖬯𖭣-𖭷𖭽-𖮏𖼀-𖽄𖽐𗀀-𘟱𘠀-𘫲𛀀-𛄞𛅰-𛋻𛰀-𛱪𛱰-𛱼𛲀-𛲈𛲐-𛲙𞠀-𞣄𞸀-𞸃𞸅-𞸟𞸡-𞸢𞸤𞸧𞸩-𞸲𞸴-𞸷𞸹𞸻𞹂𞹇𞹉𞹋𞹍-𞹏𞹑-𞹒𞹔𞹗𞹙𞹛𞹝𞹟𞹡-𞹢𞹤𞹧-𞹪𞹬-𞹲𞹴-𞹷𞹹-𞹼𞹾𞺀-𞺉𞺋-𞺛𞺡-𞺣𞺥-𞺩𞺫-𞺻𠀀-𪛖𪜀-𫜴𫝀-𫠝𫠠-𬺡𬺰-𮯠丽-𪘀ᛮ-ᛰⅠ-ↂↅ-ↈ〇〡-〩〸-〺ꛦ-ꛯ𐅀-𐅴𐍁𐍊𐏑-𐏕𒐀-𒑮̀-ͯ҃-֑҇-ֽֿׁ-ׂׄ-ׇׅؐ-ًؚ-ٰٟۖ-ۜ۟-ۤۧ-۪ۨ-ܑۭܰ-݊ަ-ް߫-߽߳ࠖ-࠙ࠛ-ࠣࠥ-ࠧࠩ-࡙࠭-࡛࣓-ࣣ࣡-ंऺ़ु-ै्॑-ॗॢ-ॣঁ়ু-ৄ্ৢ-ৣ৾ਁ-ਂ਼ੁ-ੂੇ-ੈੋ-੍ੑੰ-ੱੵઁ-ં઼ુ-ૅે-ૈ્ૢ-ૣૺ-૿ଁ଼ିୁ-ୄ୍ୖୢ-ୣஂீ்ఀఄా-ీె-ైొ-్ౕ-ౖౢ-ౣಁ಼ಿೆೌ-್ೢ-ೣഀ-ഁ഻-഼ു-ൄ്ൢ-ൣ්ි-ුූัิ-ฺ็-๎ັິ-ູົ-ຼ່-ໍ༘-ཱ༹༙༵༷-ཾྀ-྄྆-྇ྍ-ྗྙ-ྼ࿆ိ-ူဲ-့္-်ွ-ှၘ-ၙၞ-ၠၱ-ၴႂႅ-ႆႍႝ፝-፟ᜒ-᜔ᜲ-᜴ᝒ-ᝓᝲ-ᝳ឴-឵ិ-ួំ៉-៓៝᠋-᠍ᢅ-ᢆᢩᤠ-ᤢᤧ-ᤨᤲ᤹-᤻ᨗ-ᨘᨛᩖᩘ-ᩞ᩠ᩢᩥ-ᩬᩳ-᩿᩼᪰-᪽ᬀ-ᬃ᬴ᬶ-ᬺᬼᭂ᭫-᭳ᮀ-ᮁᮢ-ᮥᮨ-ᮩ᮫-ᮭ᯦ᯨ-ᯩᯭᯯ-ᯱᰬ-ᰳᰶ-᰷᳐-᳔᳒-᳢᳠-᳨᳭᳴᳸-᳹᷀-᷹᷻-᷿⃐-⃥⃜⃡-⃰⳯-⵿⳱ⷠ-〪ⷿ-゙〭-゚꙯ꙴ-꙽ꚞ-ꚟ꛰-꛱ꠂ꠆ꠋꠥ-ꠦ꣄-ꣅ꣠-꣱ꣿꤦ-꤭ꥇ-ꥑꦀ-ꦂ꦳ꦶ-ꦹꦼꧥꨩ-ꨮꨱ-ꨲꨵ-ꨶꩃꩌꩼꪰꪲ-ꪴꪷ-ꪸꪾ-꪿꫁ꫬ-ꫭ꫶ꯥꯨ꯭ﬞ︀-️︠-𐇽𐋠︯𐍶-𐍺𐨁-𐨃𐨅-𐨆𐨌-𐨏𐨸-𐨿𐨺𐫥-𐫦𐴤-𐽆𐴧-𐽐𑀁𑀸-𑁆𑁿-𑂁𑂳-𑂶𑂹-𑂺𑄀-𑄂𑄧-𑄫𑄭-𑅳𑄴𑆀-𑆁𑆶-𑆾𑇉-𑇌𑈯-𑈱𑈴𑈶-𑈷𑈾𑋟𑋣-𑋪𑌀-𑌁𑌻-𑌼𑍀𑍦-𑍬𑍰-𑍴𑐸-𑐿𑑂-𑑄𑑆𑑞𑒳-𑒸𑒺𑒿-𑓀𑓂-𑓃𑖲-𑖵𑖼-𑖽𑖿-𑗀𑗜-𑗝𑘳-𑘺𑘽𑘿-𑙀𑚫𑚭𑚰-𑚵𑚷𑜝-𑜟𑜢-𑜥𑜧-𑜫𑠯-𑠷𑠹-𑠺𑨁-𑨊𑨳-𑨸𑨻-𑨾𑩇𑩑-𑩖𑩙-𑩛𑪊-𑪖𑪘-𑪙𑰰-𑰶𑰸-𑰽𑰿𑲒-𑲧𑲪-𑲰𑲲-𑲳𑲵-𑲶𑴱-𑴶𑴺𑴼-𑴽𑴿-𑵅𑵇𑶐-𑶑𑶕𑶗𑻳-𑻴𖫰-𖫴𖬰-𖬶𖾏-𖾒𛲝-𛲞𝅧-𝅩𝅻-𝆂𝆅-𝆋𝆪-𝆭𝉂-𝉄𝨀-𝨶𝨻-𝩬𝩵𝪄𝪛-𝪟𝪡-𝪯𞀀-𞀆𞀈-𞀘𞀛-𞀡𞀣-𞀤𞀦-𞣐𞀪-𞣖𞥄-𞥊󠄀-󠇯ःऻा-ीॉ-ौॎ-ॏং-ঃা-ীে-ৈো-ৌৗਃਾ-ੀઃા-ીૉો-ૌଂ-ଃାୀେ-ୈୋ-ୌୗா-ிு-ூெ-ைொ-ௌௗఁ-ఃు-ౄಂ-ಃಾೀ-ೄೇ-ೈೊ-ೋೕ-ೖം-ഃാ-ീെ-ൈൊ-ൌൗං-ඃා-ෑෘ-ෟෲ-ෳ༾-༿ཿါ-ာေးျ-ြၖ-ၗၢ-ၤၧ-ၭႃ-ႄႇ-ႌႏႚ-ႜាើ-ៅះ-ៈᤣ-ᤦᤩ-ᤫᤰ-ᤱᤳ-ᤸᨙ-ᨚᩕᩗᩡᩣ-ᩤᩭ-ᩲᬄᬵᬻᬽ-ᭁᭃ-᭄ᮂᮡᮦ-ᮧ᮪ᯧᯪ-ᯬᯮ᯲-᯳ᰤ-ᰫᰴ-ᰵ᳡ᳲ-ᳳ᳷〮-〯ꠣ-ꠤꠧꢀ-ꢁꢴ-ꣃꥒ-꥓ꦃꦴ-ꦵꦺ-ꦻꦽ-꧀ꨯ-ꨰꨳ-ꨴꩍꩻꩽꫫꫮ-ꫯꫵꯣ-ꯤꯦ-ꯧꯩ-ꯪ꯬𑀀𑀂𑂂𑂰-𑂲𑂷-𑂸𑄬𑅅-𑅆𑆂𑆳-𑆵𑆿-𑇀𑈬-𑈮𑈲-𑈳𑈵𑋠-𑋢𑌂-𑌃𑌾-𑌿𑍁-𑍄𑍇-𑍈𑍋-𑍍𑍗𑍢-𑍣𑐵-𑐷𑑀-𑑁𑑅𑒰-𑒲𑒹𑒻-𑒾𑓁𑖯-𑖱𑖸-𑖻𑖾𑘰-𑘲𑘻-𑘼𑘾𑚬𑚮-𑚯𑚶𑜠-𑜡𑜦𑠬-𑠮𑠸𑨹𑩗-𑩘𑪗𑰯𑰾𑲩𑲱𑲴𑶊-𑶎𑶓-𑶔𑶖𑻵-𑻶𖽑-𖽾𝅥-𝅦𝅭-𝅲0-9٠-٩۰-۹߀-߉०-९০-৯੦-੯૦-૯୦-୯௦-௯౦-౯೦-೯൦-൯෦-෯๐-๙໐-໙༠-༩၀-၉႐-႙០-៩᠐-᠙᥆-᥏᧐-᧙᪀-᪉᪐-᪙᭐-᭙᮰-᮹᱀-᱉᱐-᱙꘠-꘩꣐-꣙꤀-꤉꧐-꧙꧰-꧹꩐-꩙꯰-꯹０-９𐒠-𐒩𐴰-𐴹𑁦-𑁯𑃰-𑃹𑄶-𑄿𑇐-𑇙𑋰-𑋹𑑐-𑑙𑓐-𑓙𑙐-𑙙𑛀-𑛉𑜰-𑜹𑣠-𑣩𑱐-𑱙𑵐-𑵙𑶠-𑶩𖩠-𖩩𖭐-𖭙𝟎-𝟿𞥐-𞥙_‿-⁀⁔︳-︴﹍-﹏＿\x{200c}\x{200d}]|\\u[a-fA-F0-9]{4}))*)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenStringBacktick), synPushList(`interp`), synSegAny("(?ms)(?:`)", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:#[a-zA-Z_]\w*)`, 0)),
		},
	}
}

func synLexerSpecRust() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Rust`,
		Aliases:   []string{synAliasRust, `rs`},
		Filenames: []string{`*.rs`, `*.rs.in`},
		States: synMergeStateMaps(
			synLexerSpecRustPart1(),
			synLexerSpecRustPart2(),
			synLexerSpecRustPart3(),
			synLexerSpecRustPart4(),
		),
	}
}

func synLexerSpecRustPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?m)(?:#![^[\r\n].*$)`, 0)),
			synRule(synNoAction, synPushList(`base`)),
		},
	}
}

func synLexerSpecRustPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`base`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\n)`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?m)(?://!.*?\n)`, 0)),
			synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?m)(?:///(\n|[^/].*?\n))`, 1)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?://(.*?)\n)`, 1)),
			synRule(synTok(TokenStringDoc), synPushList(`doccomment`), synSegAny(`(?m)(?:/\*\*(\n|[^/*]))`, 1)),
			synRule(synTok(TokenStringDoc), synPushList(`doccomment`), synSegAny(`(?m)(?:/\*!)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPushList(`comment`), synSegAny(`(?m)(?:/\*)`, 0)),
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?m)(?:\$([a-zA-Z_]\w*|\(,?|\),?|,?))`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(a(?:s(?:(?:ync)?)|wait)|box|c(?:onst|rate)|dyn|e(?:lse|xtern)|for|i(?:mpl|[fn])|loop|m(?:atch|ove|ut)|pub|re(?:f|turn)|s(?:tatic|uper)|trait|(?:u(?:nsaf|s)|wh(?:er|il))e)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?m)(?:(abstract|become|do|final|macro|override|priv|t(?:ry|ypeof)|unsized|virtual|yield)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(true|false)\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegAny(`(?m)(?:self\b)`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`modname`), synSegAny(`(?m)(?:mod\b)`, 0)),
			synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?m)(?:let\b)`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`funcname`), synSegAny(`(?m)(?:fn\b)`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`typename`), synSegAny(`(?m)(?:(struct|enum|type|union)\b)`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenKeyword)), synNoNext, synSegAny(`(?m)(?:(default)(\s+)(type|fn)\b)`, 3)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?m)(?:(bool|char|f(?:32|64)|i(?:1(?:28|6)|32|64|8|size)|str|u(?:1(?:28|6)|32|64|8|size))\b)`, 1)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegAny(`(?m)(?:[sS]elf\b)`, 0)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:(As(?:Mut|Ref)|Box|C(?:lone|opy)|D(?:efault|oubleEndedIterator|rop)|E(?:q|rr|x(?:actSizeIterator|tend))|F(?:n(?:(?:Mut|Once)?)|rom)|I(?:n(?:to)(?:(?:Iterator)?)|terator)|None|O(?:k|ption|rd)|Partial(?:Eq|Ord)|Result|S(?:end|ized|ome|tring|ync)|To(?:Owned|String)|Unpin|Vec|drop)\b)`, 1)),
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?m)(?:(as(?:m|sert(?:(?:_(?:eq|ne))?))|c(?:fg|o(?:lumn|mpile_error|ncat(?:(?:_idents)?)))|d(?:bg|ebug_assert(?:(?:_(?:eq|ne))?))|e(?:nv|print(?:(?:ln)?))|f(?:ile|ormat(?:(?:_args(?:(?:_nl)?))?))|global_asm|i(?:nclude(?:(?:_(?:bytes|str))?)|s_(?:(?:a(?:arch64|rm)|mips(?:(?:64)?)|powerpc(?:(?:64)?)|x86)_feature_detected))|l(?:ine|lvm_asm|og_syntax)|m(?:a(?:(?:cro_rul|tch)es)|odule_path)|option_env|p(?:anic|rint(?:(?:ln)?))|stringify|t(?:hread_local|odo|race_macros)|un(?:implemented|reachable)|vec|write(?:(?:ln)?))!)`, 1)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:::\b)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`typename`), synSegAny(`(?m)(?:(?::|->))`, 0)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenNameLabel)), synNoNext, synSegAny(`(?m)(?:(break|continue)(\b\s*)('[A-Za-z_]\w*)?)`, 3)),
			synRule(synTok(TokenStringChar), synNoNext, synSegAny(`(?m)(?:'(\\['"\\nrt]|\\x[0-7][0-9a-fA-F]|\\0|\\u\{[0-9a-fA-F]{1,6}\}|.)')`, 1)),
			synRule(synTok(TokenStringChar), synNoNext, synSegAny(`(?m)(?:b'(\\['"\\nrt]|\\x[0-9a-fA-F]{2}|\\0|\\u\{[0-9a-fA-F]{1,6}\}|.)')`, 1)),
			synRule(synTok(TokenNumberBin), synPushList(`number_lit`), synSegAny(`(?m)(?:0b[01_]+)`, 0)),
			synRule(synTok(TokenNumberOct), synPushList(`number_lit`), synSegAny(`(?m)(?:0o[0-7_]+)`, 0)),
			synRule(synTok(TokenNumberHex), synPushList(`number_lit`), synSegAny(`(?m)(?:0[xX][0-9a-fA-F_]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synPushList(`number_lit`), synSegAny(`(?m)(?:[0-9][0-9_]*\.[0-9_]+[eE][+\-]?[0-9_]+)`, 0)),
			synRule(synTok(TokenNumberFloat), synPushList(`number_lit`), synSegAny(`(?m)(?:[0-9][0-9_]*\.[0-9_]*)`, 0), synSegLookahead(false, `(?m)(?:\.)`)),
			synRule(synTok(TokenNumberFloat), synPushList(`number_lit`), synSegAny(`(?m)(?:[0-9][0-9_]*[eE][+\-]?[0-9_]+)`, 0)),
			synRule(synTok(TokenNumberInteger), synPushList(`number_lit`), synSegAny(`(?m)(?:[0-9][0-9_]*)`, 0)),
			synRule(synTok(TokenString), synPushList(`bytestring`), synSegAny(`(?m)(?:b")`, 0)),
			synRule(synTok(TokenString), synPushList(synStateString), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:(?s)b?r(?:########".*?"########|#######".*?"#######|######".*?"######|#####".*?"#####|####".*?"####|###".*?"###|##".*?"##|#".*?"#|".*?"))`, 0)),
			synRule(synTok(TokenOperator), synPushList(`lifetime`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:\.\.=?)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[{}()\[\],.;])`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[+\-*/%&|<>^!~@=:?])`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:r#[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenCommentPreproc), synPushList(`attribute[`), synSegAny(`(?m)(?:#!?\[)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:#)`, 0)),
		},
	}
}

func synLexerSpecRustPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`comment`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?m)(?:[^*/]+)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPushCur(), synSegAny(`(?m)(?:/\*)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPop(1), synSegAny(`(?m)(?:\*/)`, 0)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?m)(?:[*/])`, 0)),
		},
		`doccomment`: {
			synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?m)(?:[^*/]+)`, 0)),
			synRule(synTok(TokenStringDoc), synPushCur(), synSegAny(`(?m)(?:/\*)`, 0)),
			synRule(synTok(TokenStringDoc), synPop(1), synSegAny(`(?m)(?:\*/)`, 0)),
			synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?m)(?:[*/])`, 0)),
		},
		`modname`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNameNamespace), synPop(1), synSegAny(`(?m)(?:[a-zA-Z_]\w*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		`funcname`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNameFunction), synPop(1), synSegAny(`(?m)(?:[a-zA-Z_]\w*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		`typename`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenKeywordPseudo), synNoNext, synSegAny(`(?m)(?:&)`, 0)),
			synRule(synTok(TokenOperator), synPushList(`lifetime`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:(As(?:Mut|Ref)|Box|C(?:lone|opy)|D(?:efault|oubleEndedIterator|rop)|E(?:q|rr|x(?:actSizeIterator|tend))|F(?:n(?:(?:Mut|Once)?)|rom)|I(?:n(?:to)(?:(?:Iterator)?)|terator)|None|O(?:k|ption|rd)|Partial(?:Eq|Ord)|Result|S(?:end|ized|ome|tring|ync)|To(?:Owned|String)|Unpin|Vec|drop)\b)`, 1)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?m)(?:(bool|char|f(?:32|64)|i(?:1(?:28|6)|32|64|8|size)|str|u(?:1(?:28|6)|32|64|8|size))\b)`, 1)),
			synRule(synTok(TokenNameClass), synPop(1), synSegAny(`(?m)(?:[a-zA-Z_]\w*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		`lifetime`: {
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:(static|_))`, 1)),
			synRule(synTok(TokenNameAttribute), synNoNext, synSegAny(`(?m)(?:[a-zA-Z_]+\w*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		`number_lit`: {
			synRule(synTok(TokenKeyword), synPop(1), synSegAny(`(?m)(?:[ui](8|16|32|64|size))`, 1)),
			synRule(synTok(TokenKeyword), synPop(1), synSegAny(`(?m)(?:f(32|64))`, 1)),
			synRule(synNoAction, synPop(1)),
		},
	}
}

func synLexerSpecRustPart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateString: {
			synRule(synTok(TokenString), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\['"\\nrt]|\\x[0-7][0-9a-fA-F]|\\0|\\u\{[0-9a-fA-F]{1,6}\})`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?m)(?:[^\\"]+)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?m)(?:\\)`, 0)),
		},
		`bytestring`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\x[89a-fA-F][0-9a-fA-F])`, 0)),
			synRule(synTok(TokenString), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\['"\\nrt]|\\x[0-7][0-9a-fA-F]|\\0|\\u\{[0-9a-fA-F]{1,6}\})`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?m)(?:[^\\"]+)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?m)(?:\\)`, 0)),
		},
		`attribute_common`: {
			synRule(synTok(TokenString), synPushList(synStateString), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenCommentPreproc), synPushList(`attribute[`), synSegAny(`(?m)(?:\[)`, 0)),
		},
		`attribute[`: {
			synRule(synTok(TokenString), synPushList(synStateString), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenCommentPreproc), synPushList(`attribute[`), synSegAny(`(?m)(?:\[)`, 0)),
			synRule(synTok(TokenCommentPreproc), synPop(1), synSegAny(`(?m)(?:\])`, 0)),
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?m)(?:[^"\]\[]+)`, 0)),
		},
	}
}

func synLexerSpecBash() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Bash`,
		Aliases:   []string{synAliasBash, `sh`, `ksh`, `zsh`, `shell`, `openrc`},
		Filenames: []string{`*.sh`, `*.ksh`, `*.bash`, `*.ebuild`, `*.eclass`, `*.exheres-0`, `*.exlib`, `*.zsh`, `.bashrc`, `bashrc`, `.bash_*`, `bash_*`, `zshrc`, `.zshrc`, `.kshrc`, `kshrc`, `PKGBUILD`},
		States: synMergeStateMaps(
			synLexerSpecBashPart1(),
			synLexerSpecBashPart2(),
		),
	}
}

func synLexerSpecBashPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: synBashCommonStateRules,
		`basic`: {
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:\b(if|fi|else|while|in|do|done|for|then|return|function|case|select|break|continue|until|esac|elif))`, 1), synSegLookahead(false, `(?m)(?:[\w#$?!*@-])`), synSegAny(`(?m)(?:(\s*))`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:\b(alias|bg|bind|builtin|caller|cd|command|compgen|complete|declare|dirs|disown|echo|enable|eval|exec|exit|export|false|fc|fg|getopts|hash|help|history|jobs|kill|let|local|logout|popd|printf|pushd|pwd|read|readonly|set|shift|shopt|source|suspend|test|time|times|trap|true|type|typeset|ulimit|umask|unalias|unset|wait))`, 1), synSegLookahead(true, "(?m)(?:[\\s)`])")),
			synRule(synTok(TokenCommentHashbang), synNoNext, synSegAnchored(`(?m)(?:#!.+\n)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+\n)`, `(?m)(?:[^\x00-\x{10FFFF}]#!.+\n)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*\n)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\[\w\W])`, 0)),
			synRule(synBy(synTok(TokenNameVariable), synTok(TokenWhitespace), synTok(TokenOperator)), synNoNext, synSegAny(`(?m)(?:(\b\w+)(\s*)(\+?=))`, 3)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[\[\]{}()=])`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:<<<)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegBashHeredoc()),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:&&|\|\|)`, 0)),
		},
		`data`: {
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:(?s)\$?"(\\.|[^"\\$])*")`, 1)),
			synRule(synTok(TokenStringDouble), synPushList(synStateString), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:(?s)\$'(\\\\|\\[0-7]+|\\.|[^'\\])*')`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?ms)(?:(?s)'.*?')`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:;)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:&)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\|)`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+\b)`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny("(?m)(?:[^=\\s\\[\\]{}()$\"\\'`\\\\<&|;]+)", 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:<)`, 0)),
		},
		`interp`: {
			synRule(synTok(TokenKeyword), synPushList(`math`), synSegAny(`(?m)(?:\$\(\()`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`paren`), synSegAny(`(?m)(?:\$\()`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`curly`), synSegAny(`(?m)(?:\$\{#?)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$(?:\d+|[#$?!_*@-]))`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\$)`, 0)),
		},
		synStateString: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?ms)(?:(?s)(\\\\|\\[0-7]+|\\.|[^"\\$])+)`, 1)),
			synRule(synTok(TokenKeyword), synPushList(`math`), synSegAny(`(?m)(?:\$\(\()`, 0)),
			synRule(synTok(TokenKeyword), synPushList(`paren`), synSegAny(`(?m)(?:\$\()`, 0)),
			synRule(synTok(TokenStringInterpol), synPushList(`curly`), synSegAny(`(?m)(?:\$\{#?)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$[a-zA-Z_]\w*)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\$(?:\d+|[#$?!_*@-]))`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\$)`, 0)),
		},
	}
}

func synLexerSpecBashPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`curly`: append([]synRuleSpec{
			synRule(synTok(TokenStringInterpol), synPop(1), synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?::-)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:\w+)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny("(?m)(?:[^}:\"\\'`$\\\\]+)", 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?::)`, 0)),
		}, synBashCommonStateRules...),
		`paren`: append([]synRuleSpec{
			synRule(synTok(TokenKeyword), synPop(1), synSegAny(`(?m)(?:\))`, 0)),
		}, synBashCommonStateRules...),
		`math`: append([]synRuleSpec{
			synRule(synTok(TokenKeyword), synPop(1), synSegAny(`(?m)(?:\)\))`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:\*\*|\|\||<<|>>|[-+*/%^|&<>])`, 0)),
			synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+#[\da-zA-Z]+)`, 0)),
			synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+#)`, 0), synSegLookahead(false, `(?m)(?: )`)),
			synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:0[xX][\da-fA-F]+)`, 0)),
			synRule(synTok(TokenNumber), synNoNext, synSegAny(`(?m)(?:\d+)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:[a-zA-Z_]\w*)`, 0)),
		}, synBashCommonStateRules...),
		`backticks`: append([]synRuleSpec{
			synRule(synTok(TokenStringBacktick), synPop(1), synSegAny("(?m)(?:`)", 0)),
		}, synBashCommonStateRules...),
	}
}

func synLexerSpecHTML() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `HTML`,
		Aliases:   []string{synAliasHTML},
		Filenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML, synGlobXSLT},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?mis)(?:[^<&]+)`, 0)),
				synRule(synTok(TokenNameEntity), synNoNext, synSegAny(`(?mis)(?:&\S*?;)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?mis)(?:<!\[CDATA\[.*?\]\]>)`, 0)),
				synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mis)(?:<!--.*?-->)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?mis)(?:<\?.*?\?>)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?mis)(?:<![^>]*>)`, 0)),
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag), synTok(TokenText)), synPushList(`script-content`, `tag`), synSegAny(`(?mis)(?:(<)(\s*)(script)(\s*))`, 4)),
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag), synTok(TokenText)), synPushList(`style-content`, `tag`), synSegAny(`(?mis)(?:(<)(\s*)(style)(\s*))`, 4)),
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag)), synPushList(`tag`), synSegAny(`(?mis)(?:(<)(\s*)([\w:.-]+))`, 3)),
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?mis)(?:(<)(\s*)(/)(\s*)([\w:.-]+)(\s*)(>))`, 7)),
			},
			`tag`: {
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?mis)(?:\s+)`, 0)),
				synRule(synBy(synTok(TokenNameAttribute), synTok(TokenOperator), synTok(TokenText)), synPushList(`attr`), synSegAny(`(?mis)(?:([\w:-]+\s*)(=)(\s*))`, 3)),
				synRule(synTok(TokenNameAttribute), synNoNext, synSegAny(`(?mis)(?:[\w:-]+)`, 0)),
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenPunctuation)), synPop(1), synSegAny(`(?mis)(?:(/?)(\s*)(>))`, 3)),
			},
			`script-content`: {
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenPunctuation)), synPop(1), synSegAny(`(?mis)(?:(<)(\s*)(/)(\s*)(script)(\s*)(>))`, 7)),
				synRule(synUse(synAliasJavaScript), synNoNext, synSegAny(`(?mis)(?:.+?)`, 0), synSegLookahead(true, `(?mis)(?:<\s*/\s*script\s*>)`)),
				synRule(synUse(synAliasJavaScript), synPop(1), synSegAny(`(?mis)(?:.+?\n)`, 0)),
				synRule(synUse(synAliasJavaScript), synPop(1), synSegAny(`(?mis)(?:.+)`, 0)),
			},
			`style-content`: {
				synRule(synBy(synTok(TokenPunctuation), synTok(TokenText), synTok(TokenPunctuation), synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenPunctuation)), synPop(1), synSegAny(`(?mis)(?:(<)(\s*)(/)(\s*)(style)(\s*)(>))`, 7)),
				synRule(synUse(`css`), synNoNext, synSegAny(`(?mis)(?:.+?)`, 0), synSegLookahead(true, `(?mis)(?:<\s*/\s*style\s*>)`)),
				synRule(synUse(`css`), synPop(1), synSegAny(`(?mis)(?:.+?\n)`, 0)),
				synRule(synUse(`css`), synPop(1), synSegAny(`(?mis)(?:.+)`, 0)),
			},
			`attr`: {
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?mis)(?:".*?")`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?mis)(?:'.*?')`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?mis)(?:[^\s>]+)`, 0)),
			},
		},
	}
}

func synLexerSpecCSS() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `CSS`,
		Aliases:   []string{`css`},
		Filenames: []string{synGlobCSS},
		States: synMergeStateMaps(
			synLexerSpecCSSPart1(),
			synLexerSpecCSSPart2(),
			synLexerSpecCSSPart3(),
			synLexerSpecCSSPart4(),
		),
	}
}

func synLexerSpecCSSPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`content`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameDecorator)), synNoNext, synSegAny(`(?m)(?:(:{1,2})([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameClass)), synNoNext, synSegAny(`(?m)(?:(\.)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameNamespace)), synNoNext, synSegAny(`(?m)(?:(#)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenKeyword)), synPushList(`atrule`), synSegAny(`(?m)(?:(@)([\w-]+))`, 2)),
			synRule(synTok(TokenNameTag), synNoNext, synSegAny(`(?m)(?:[\w-]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[~^*!%&$\[\]()<>|+=@:;,./?-])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
		},
		`basics`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`content`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameDecorator)), synNoNext, synSegAny(`(?m)(?:(:{1,2})([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameClass)), synNoNext, synSegAny(`(?m)(?:(\.)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameNamespace)), synNoNext, synSegAny(`(?m)(?:(#)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenKeyword)), synPushList(`atrule`), synSegAny(`(?m)(?:(@)([\w-]+))`, 2)),
			synRule(synTok(TokenNameTag), synNoNext, synSegAny(`(?m)(?:[\w-]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[~^*!%&$\[\]()<>|+=@:;,./?-])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
		},
		`atrule`: {
			synRule(synTok(TokenPunctuation), synPushList(`atcontent`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:;)`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`content`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameDecorator)), synNoNext, synSegAny(`(?m)(?:(:{1,2})([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameClass)), synNoNext, synSegAny(`(?m)(?:(\.)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameNamespace)), synNoNext, synSegAny(`(?m)(?:(#)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenKeyword)), synPushList(`atrule`), synSegAny(`(?m)(?:(@)([\w-]+))`, 2)),
			synRule(synTok(TokenNameTag), synNoNext, synSegAny(`(?m)(?:[\w-]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[~^*!%&$\[\]()<>|+=@:;,./?-])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
		},
	}
}

func synLexerSpecCSSPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`atcontent`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`content`), synSegAny(`(?m)(?:\{)`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameDecorator)), synNoNext, synSegAny(`(?m)(?:(:{1,2})([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameClass)), synNoNext, synSegAny(`(?m)(?:(\.)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameNamespace)), synNoNext, synSegAny(`(?m)(?:(#)([\w-]+))`, 2)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenKeyword)), synPushList(`atrule`), synSegAny(`(?m)(?:(@)([\w-]+))`, 2)),
			synRule(synTok(TokenNameTag), synNoNext, synSegAny(`(?m)(?:[\w-]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[~^*!%&$\[\]()<>|+=@:;,./?-])`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenPunctuation), synPop(2), synSegAny(`(?m)(?:\})`, 0)),
		},
		`content`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:\})`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:;)`, 0)),
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAnchored(`(?m)(?:@.*?$)`, `(?m)(?:@.*?$)`, `(?m)(?:[^\x00-\x{10FFFF}]@.*?$)`, 0)),
			synRule(synTok(TokenKeywordPseudo), synNoNext, synSegAny(`(?m)(?:((?:-(?:a(?:h|tsc)|hp|khtml|m(?:oz|s)|o|r(?:im|o)|tc|w(?:ap|ebkit)|xv)|mso|prince)-))`, 1)),
			synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenPunctuation)), synPushList(`value-start`), synSegAny(`(?m)(?:(-webkit-line-clamp|accent-color|align-content|align-items|align-self|alignment-baseline|all|animation|animation-delay|animation-direction|animation-duration|animation-fill-mode|animation-iteration-count|animation-name|animation-play-state|animation-timing-function|appearance|aspect-ratio|azimuth|backface-visibility|background|background-attachment|background-blend-mode|background-clip|background-color|background-image|background-origin|background-position|background-repeat|background-size|baseline-shift|baseline-source|block-ellipsis|block-size|block-step|block-step-align|block-step-insert|block-step-round|block-step-size|bookmark-label|bookmark-level|bookmark-state|border|border-block|border-block-color|border-block-end|border-block-end-color|border-block-end-style|border-block-end-width|border-block-start|border-block-start-color|border-block-start-style|border-block-start-width|border-block-style|border-block-width|border-bottom|border-bottom-color|border-bottom-left-radius|border-bottom-right-radius|border-bottom-style|border-bottom-width|border-boundary|border-collapse|border-color|border-end-end-radius|border-end-start-radius|border-image|border-image-outset|border-image-repeat|border-image-slice|border-image-source|border-image-width|border-inline|border-inline-color|border-inline-end|border-inline-end-color|border-inline-end-style|border-inline-end-width|border-inline-start|border-inline-start-color|border-inline-start-style|border-inline-start-width|border-inline-style|border-inline-width|border-left|border-left-color|border-left-style|border-left-width|border-radius|border-right|border-right-color|border-right-style|border-right-width|border-spacing|border-start-end-radius|border-start-start-radius|border-style|border-top|border-top-color|border-top-left-radius|border-top-right-radius|border-top-style|border-top-width|border-width|bottom|box-decoration-break|box-shadow|box-sizing|box-snap|break-after|break-before|break-inside|caption-side|caret|caret-color|caret-shape|chains|clear|clip|clip-path|clip-rule|color|color-adjust|color-interpolation-filters|color-scheme|column-count|column-fill|column-gap|column-rule|column-rule-color|column-rule-style|column-rule-width|column-span|column-width|columns|contain|contain-intrinsic-block-size|contain-intrinsic-height|contain-intrinsic-inline-size|contain-intrinsic-size|contain-intrinsic-width|container|container-name|container-type|content|content-visibility|continue|counter-increment|counter-reset|counter-set|cue|cue-after|cue-before|cursor|direction|display|dominant-baseline|elevation|empty-cells|fill|fill-break|fill-color|fill-image|fill-opacity|fill-origin|fill-position|fill-repeat|fill-rule|fill-size|filter|flex|flex-basis|flex-direction|flex-flow|flex-grow|flex-shrink|flex-wrap|float|float-defer|float-offset|float-reference|flood-color|flood-opacity|flow|flow-from|flow-into|font|font-family|font-feature-settings|font-kerning|font-language-override|font-optical-sizing|font-palette|font-size|font-size-adjust|font-stretch|font-style|font-synthesis|font-synthesis-small-caps|font-synthesis-style|font-synthesis-weight|font-variant|font-variant-alternates|font-variant-caps|font-variant-east-asian|font-variant-emoji|font-variant-ligatures|font-variant-numeric|font-variant-position|font-variation-settings|font-weight|footnote-display|footnote-policy|forced-color-adjust|gap|glyph-orientation-vertical|grid|grid-area|grid-auto-columns|grid-auto-flow|grid-auto-rows|grid-column|grid-column-end|grid-column-start|grid-row|grid-row-end|grid-row-start|grid-template|grid-template-areas|grid-template-columns|grid-template-rows|hanging-punctuation|height|hyphenate-character|hyphenate-limit-chars|hyphenate-limit-last|hyphenate-limit-lines|hyphenate-limit-zone|hyphens|image-orientation|image-rendering|image-resolution|initial-letter|initial-letter-align|initial-letter-wrap|inline-size|inline-sizing|input-security|inset|inset-block|inset-block-end|inset-block-start|inset-inline|inset-inline-end|inset-inline-start|isolation|justify-content|justify-items|justify-self|leading-trim|left|letter-spacing|lighting-color|line-break|line-clamp|line-grid|line-height|line-height-step|line-padding|line-snap|list-style|list-style-image|list-style-position|list-style-type|margin|margin-block|margin-block-end|margin-block-start|margin-bottom|margin-break|margin-inline|margin-inline-end|margin-inline-start|margin-left|margin-right|margin-top|margin-trim|marker|marker-end|marker-knockout-left|marker-knockout-right|marker-mid|marker-pattern|marker-segment|marker-side|marker-start|mask|mask-border|mask-border-mode|mask-border-outset|mask-border-repeat|mask-border-slice|mask-border-source|mask-border-width|mask-clip|mask-composite|mask-image|mask-mode|mask-origin|mask-position|mask-repeat|mask-size|mask-type|max-block-size|max-height|max-inline-size|max-lines|max-width|min-block-size|min-height|min-inline-size|min-intrinsic-sizing|min-width|mix-blend-mode|nav-down|nav-left|nav-right|nav-up|object-fit|object-overflow|object-position|object-view-box|offset|offset-anchor|offset-distance|offset-path|offset-position|offset-rotate|opacity|order|orphans|outline|outline-color|outline-offset|outline-style|outline-width|overflow|overflow-anchor|overflow-block|overflow-clip-margin|overflow-inline|overflow-wrap|overflow-x|overflow-y|overscroll-behavior|overscroll-behavior-block|overscroll-behavior-inline|overscroll-behavior-x|overscroll-behavior-y|padding|padding-block|padding-block-end|padding-block-start|padding-bottom|padding-inline|padding-inline-end|padding-inline-start|padding-left|padding-right|padding-top|page|page-break-after|page-break-before|page-break-inside|pause|pause-after|pause-before|perspective|perspective-origin|pitch|pitch-range|place-content|place-items|place-self|play-during|pointer-events|position|print-color-adjust|property-name|quotes|region-fragment|resize|rest|rest-after|rest-before|richness|right|rotate|row-gap|ruby-align|ruby-merge|ruby-overhang|ruby-position|running|scale|scroll-behavior|scroll-margin|scroll-margin-block|scroll-margin-block-end|scroll-margin-block-start|scroll-margin-bottom|scroll-margin-inline|scroll-margin-inline-end|scroll-margin-inline-start|scroll-margin-left|scroll-margin-right|scroll-margin-top|scroll-padding|scroll-padding-block|scroll-padding-block-end|scroll-padding-block-start|scroll-padding-bottom|scroll-padding-inline|scroll-padding-inline-end|scroll-padding-inline-start|scroll-padding-left|scroll-padding-right|scroll-padding-top|scroll-snap-align|scroll-snap-stop|scroll-snap-type|scrollbar-color|scrollbar-gutter|scrollbar-width|shape-image-threshold|shape-inside|shape-margin|shape-outside|spatial-navigation-action|spatial-navigation-contain|spatial-navigation-function|speak|speak-as|speak-header|speak-numeral|speak-punctuation|speech-rate|stress|string-set|stroke|stroke-align|stroke-alignment|stroke-break|stroke-color|stroke-dash-corner|stroke-dash-justify|stroke-dashadjust|stroke-dasharray|stroke-dashcorner|stroke-dashoffset|stroke-image|stroke-linecap|stroke-linejoin|stroke-miterlimit|stroke-opacity|stroke-origin|stroke-position|stroke-repeat|stroke-size|stroke-width|tab-size|table-layout|text-align|text-align-all|text-align-last|text-combine-upright|text-decoration|text-decoration-color|text-decoration-line|text-decoration-skip|text-decoration-skip-box|text-decoration-skip-ink|text-decoration-skip-inset|text-decoration-skip-self|text-decoration-skip-spaces|text-decoration-style|text-decoration-thickness|text-edge|text-emphasis|text-emphasis-color|text-emphasis-position|text-emphasis-skip|text-emphasis-style|text-group-align|text-indent|text-justify|text-orientation|text-overflow|text-shadow|text-space-collapse|text-space-trim|text-spacing|text-transform|text-underline-offset|text-underline-position|text-wrap|top|transform|transform-box|transform-origin|transform-style|transition|transition-delay|transition-duration|transition-property|transition-timing-function|translate|unicode-bidi|user-select|vertical-align|visibility|voice-balance|voice-duration|voice-family|voice-pitch|voice-range|voice-rate|voice-stress|voice-volume|volume|white-space|widows|width|will-change|word-boundary-detection|word-boundary-expansion|word-break|word-spacing|word-wrap|wrap-after|wrap-before|wrap-flow|wrap-inside|wrap-through|writing-mode|z-index)(\s*)(:))`, 3)),
			synRule(synBy(synTok(TokenNameVariable), synTok(TokenWhitespace), synTok(TokenPunctuation)), synPushList(`value-start`), synSegAny(`(?m)(?:([-]+[a-zA-Z_][\w-]*)(\s*)(:))`, 3)),
			synRule(synBy(synTok(TokenName), synTok(TokenWhitespace), synTok(TokenPunctuation)), synPushList(`value-start`), synSegAny(`(?m)(?:([a-zA-Z_][\w-]*)(\s*)(:))`, 3)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
		},
	}
}

func synLexerSpecCSSPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`value-start`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNameBuiltinPseudo), synNoNext, synSegAny(`(?m)(?:((?:-(?:a(?:h|tsc)|hp|khtml|m(?:oz|s)|o|r(?:im|o)|tc|w(?:ap|ebkit)|xv)|mso|prince)-))`, 1)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringDouble), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(".*?")(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringSingle), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()('.*?')(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringOther), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(.*?)(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation)), synPushList(`function-start`), synSegAny(`(?m)(?:(attr|blackness|blend|blenda|blur|brightness|calc|circle|color-mod|contrast|counter|cubic-bezier|device-cmyk|drop-shadow|ellipse|gray|grayscale|hsl|hsla|hue|hue-rotate|hwb|image|inset|invert|lightness|linear-gradient|matrix|matrix3d|opacity|perspective|polygon|radial-gradient|rect|repeating-linear-gradient|repeating-radial-gradient|rgb|rgba|rotate|rotate3d|rotateX|rotateY|rotateZ|saturate|saturation|scale|scale3d|scaleX|scaleY|scaleZ|sepia|shade|skewX|skewY|steps|tint|toggle|translate|translate3d|translateX|translateY|translateZ|whiteness)(\())`, 2)),
			synRule(synBy(synTok(TokenNameFunction), synTok(TokenPunctuation)), synPushList(`function-start`), synSegAny(`(?m)(?:([a-zA-Z_][\w-]+)(\())`, 2)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:bsolute|l(?:ias|l(?:(?:-(?:petite-caps|s(?:croll|mall-caps))|ow-end)?)|pha|ternate(?:(?:-reverse)?)|ways)|rmenian|uto|void(?:(?:-(?:column|page))?))|b(?:a(?:ckwards|(?:lanc|selin)e)|elow|l(?:(?:in|oc)k)|o(?:ld(?:(?:er)?)|rder-box|t(?:h|tom)|x-decoration)|reak-word)|c(?:apitalize|e(?:ll|nter)|ircle|l(?:ip|o(?:(?:n|se-quot)e))|o(?:l(?:-resize|lapse|or(?:(?:-(?:burn|dodge))?)|umn(?:(?:-reverse)?))|mpact|n(?:densed|t(?:ain(?:(?:er)?)|e(?:nt-box|xt-menu)))|py|ver)|r(?:isp-edges|osshair)|ur(?:rentColor|sive))|d(?:a(?:rken|shed)|e(?:cimal(?:(?:-leading-zero)?)|fault|scendants)|i(?:fference|gits|s(?:c|tribute))|o(?:t(?:(?:ted)?)|uble(?:(?:-circle)?)))|e(?:-resize|a(?:ch-line|se(?:(?:-(?:in(?:(?:-out)?)|out))?))|dges|llipsis|nd|w-resize|x(?:clusion|(?:pand|tra-(?:condens|expand))ed))|f(?:antasy|i(?:ll(?:(?:-box|ed)?)|rst|xed)|l(?:at|ex(?:(?:-(?:end|start))?)|ip)|or(?:ce-end|wards)|rom-image|ull-width)|g(?:eo(?:(?:metricPrecisio|rgia)n)|roove)|h(?:a(?:nging|rd-light)|elp|id(?:den|e)|orizontal|ue)|i(?:con|n(?:finite|herit|itial|k|line(?:(?:-(?:block|flex|table))?)|s(?:et|ide)|ter-word|vert)|solate|talic)|justify|l(?:a(?:rge(?:(?:r)?)|st)|eft|i(?:ghte(?:[nr])|ne(?:-through|ar)|st-item)|o(?:cal|ose|wer(?:-(?:alpha|greek|(?:lati|roma)n)|case))|tr|umin(?:ance|osity))|m(?:a(?:n(?:datory|ipulation|ual)|rgin-box|tch-parent)|edium|ixed|o(?:(?:nospac|v)e)|ultiply)|n(?:-resize|e(?:(?:(?:sw)?)-resize)|o(?:-(?:close-quote|drop|open-quote|repeat)|ne|rmal|t-allowed|wrap)|(?:wse|[sw])-resize)|o(?:b(?:jects|lique)|ff|n|p(?:en(?:(?:-quote)?)|timize(?:Legibility|Speed))|uts(?:et|ide)|ver(?:(?:l(?:ay|ine))?))|p(?:a(?:dding-box|ge|n-(?:down|left|right|up|[xy])|used)|etite-caps|ixelated|ointer|r(?:eserve-3d|o(?:gress|ximity)))|r(?:e(?:lative|peat(?:(?: no-repeat|-(?:[xy]))?)|ver(?:se|t))|i(?:dge|ght)|o(?:und|w(?:(?:-re(?:(?:siz|vers)e))?))|tl|u(?:by(?:(?:-(?:base(?:(?:-container)?)|text(?:(?:-container)?)))?)|n(?:-in|ning)))|s(?:-resize|a(?:ns-serif|turation)|c(?:ale-down|r(?:een|oll))|e(?:-resize|mi-(?:(?:condens|expand)ed)|parate|rif|same)|how|ideways(?:(?:-(?:(?:lef|righ)t))?)|lice|m(?:all(?:(?:-caps|er)?)|ooth)|nap|o(?:ft-light|lid)|pace(?:(?:-(?:around|between)|s)?)|quare|t(?:a(?:rt|tic)|ep-(?:end|start)|icky|r(?:etch|ict|oke-box)|yle)|w-resize)|t(?:able(?:(?:-(?:c(?:aption|ell|olumn(?:(?:-group)?))|footer-group|header-group|row(?:(?:-group)?)))?)|ext|hi(?:ck|n)|itling-caps|o(?:(?:p)?)|riangle)|u(?:ltra-(?:(?:condens|expand)ed)|n(?:der(?:(?:line)?)|icase|set)|p(?:per(?:-(?:alpha|(?:lati|roma)n)|case)|right)|se-glyph-orientation)|v(?:ertical(?:(?:-text)?)|i(?:ew-box|sible))|w(?:-resize|a(?:it|vy)|eight(?:(?: style)?)|rap(?:(?:-reverse)?))|x(?:-(?:large|small)|x-(?:large|small))|zoom-(?:in|out))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:bove|ural)|b(?:ehind|idi-override)|c(?:enter-(?:(?:lef|righ)t)|jk-ideographic|ontinuous|ro(?:p|ss))|embed|fa(?:r-(?:(?:lef|righ)t)|st(?:(?:er)?))|h(?:ebrew|i(?:gh(?:(?:er)?)|ragana(?:(?:-iroha)?)))|katakana(?:(?:-iroha)?)|l(?:andscape|e(?:ft(?:-side|wards)|vel)|o(?:ud|w(?:(?:er)?)))|m(?:essage-box|i(?:ddle|x))|narrower|once|p(?:ortrait|re(?:(?:-(?:line|wrap))?))|right(?:-side|wards)|s(?:ilent|low(?:(?:er)?)|mall-caption|oft|pell-out|(?:tatus-ba|upe)r)|text-(?:bottom|top)|wider|x-(?:fast|high|lo(?:ud|w)|soft)|yes)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:liceblue|ntiquewhite|qua(?:(?:marine)?)|zure)|b(?:eige|isque|l(?:a(?:ck|nchedalmond)|ue(?:(?:violet)?))|rown|urlywood)|c(?:adetblue|h(?:(?:artreus|ocolat)e)|or(?:al|n(?:flowerblue|silk))|(?:rimso|ya)n)|d(?:ark(?:blue|cyan|g(?:oldenrod|r(?:ay|e(?:en|y)))|khaki|magenta|o(?:livegreen|r(?:ange|chid))|red|s(?:almon|eagreen|late(?:blue|gr(?:(?:[ae])y)))|turquoise|violet)|eep(?:pink|skyblue)|imgr(?:(?:[ae])y)|odgerblue)|f(?:irebrick|loralwhite|orestgreen|uchsia)|g(?:ainsboro|hostwhite|old(?:(?:enrod)?)|r(?:ay|e(?:en(?:(?:yellow)?)|y)))|ho(?:neydew|tpink)|i(?:ndi(?:anred|go)|vory)|khaki|l(?:a(?:vender(?:(?:blush)?)|wngreen)|emonchiffon|i(?:ght(?:blue|c(?:oral|yan)|g(?:oldenrodyellow|r(?:ay|e(?:en|y)))|pink|s(?:almon|eagreen|kyblue|lategr(?:(?:[ae])y)|teelblue)|yellow)|me(?:(?:green)?)|nen))|m(?:a(?:genta|roon)|edium(?:aquamarine|blue|orchid|purple|s(?:eagreen|lateblue|pringgreen)|turquoise|violetred)|i(?:dnightblue|ntcream|styrose)|occasin)|nav(?:ajowhite|y)|o(?:l(?:dlace|ive(?:(?:drab)?))|r(?:ange(?:(?:red)?)|chid))|p(?:a(?:le(?:g(?:oldenrod|reen)|turquoise|violetred)|payawhip)|e(?:achpuff|ru)|ink|lum|(?:owderblu|urpl)e)|r(?:e(?:beccapurple|d)|o(?:sybrown|yalblue))|s(?:a(?:(?:ddlebrow|lmo|ndybrow)n)|ea(?:green|shell)|i(?:enna|lver)|kyblue|late(?:blue|gr(?:(?:[ae])y))|now|pringgreen|teelblue)|t(?:an|eal|histle|omato|ransparent|urquoise)|violet|wh(?:eat|ite(?:(?:smoke)?))|yellow(?:(?:green)?))\b)`, 1)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:(-webkit-line-clamp|a(?:ccent-color|l(?:ign(?:-(?:content|items|self)|ment-baseline)|l)|nimation(?:(?:-(?:d(?:elay|(?:irec|ura)tion)|fill-mode|iteration-count|name|play-state|timing-function))?)|ppearance|spect-ratio|zimuth)|b(?:a(?:ck(?:face-visibility|ground(?:(?:-(?:attachment|blend-mode|c(?:lip|olor)|image|origin|position|repeat|size))?))|seline-s(?:hift|ource))|lock-(?:ellipsis|s(?:ize|tep(?:(?:-(?:align|insert|round|size))?)))|o(?:okmark-(?:l(?:(?:ab|ev)el)|state)|rder(?:(?:-(?:b(?:lock(?:(?:-(?:color|end(?:(?:-(?:color|style|width))?)|st(?:art(?:(?:-(?:color|style|width))?)|yle)|width))?)|o(?:ttom(?:(?:-(?:color|left-radius|right-radius|style|width))?)|undary))|col(?:lapse|or)|end-(?:(?:end|start)-radius)|i(?:mage(?:(?:-(?:outset|repeat|s(?:(?:li|our)ce)|width))?)|nline(?:(?:-(?:color|end(?:(?:-(?:color|style|width))?)|st(?:art(?:(?:-(?:color|style|width))?)|yle)|width))?))|left(?:(?:-(?:color|style|width))?)|r(?:adius|ight(?:(?:-(?:color|style|width))?))|s(?:pacing|t(?:art-(?:(?:end|start)-radius)|yle))|top(?:(?:-(?:color|left-radius|right-radius|style|width))?)|width))?)|ttom|x-(?:decoration-break|s(?:hadow|izing|nap)))|reak-(?:after|(?:befor|insid)e))|c(?:a(?:ption-side|ret(?:(?:-(?:color|shape))?))|hains|l(?:ear|ip(?:(?:-(?:path|rule))?))|o(?:l(?:or(?:(?:-(?:adjust|interpolation-filters|scheme))?)|umn(?:-(?:count|fill|gap|rule(?:(?:-(?:color|style|width))?)|span|width)|s))|nt(?:ain(?:(?:-intrinsic-(?:block-size|height|inline-size|size|width)|er(?:(?:-(?:(?:nam|typ)e))?))?)|ent(?:(?:-visibility)?)|inue)|unter-(?:(?:incremen|(?:(?:re)?)se)t))|u(?:e(?:(?:-(?:after|before))?)|rsor))|d(?:i(?:rection|splay)|ominant-baseline)|e(?:levation|mpty-cells)|f(?:il(?:l(?:(?:-(?:break|color|image|o(?:pacity|rigin)|position|r(?:epeat|ule)|size))?)|ter)|l(?:ex(?:(?:-(?:basis|direction|flow|grow|shrink|wrap))?)|o(?:at(?:(?:-(?:defer|offset|reference))?)|od-(?:color|opacity)|w(?:(?:-(?:from|into))?)))|o(?:nt(?:(?:-(?:f(?:amily|eature-settings)|kerning|language-override|optical-sizing|palette|s(?:ize(?:(?:-adjust)?)|t(?:retch|yle)|ynthesis(?:(?:-(?:s(?:mall-caps|tyle)|weight))?))|varia(?:nt(?:(?:-(?:alternates|caps|e(?:ast-asian|moji)|ligatures|numeric|position))?)|tion-settings)|weight))?)|otnote-(?:(?:displa|polic)y)|rced-color-adjust))|g(?:ap|lyph-orientation-vertical|rid(?:(?:-(?:a(?:rea|uto-(?:columns|flow|rows))|column(?:(?:-(?:end|start))?)|row(?:(?:-(?:end|start))?)|template(?:(?:-(?:(?:area|column|row)s))?)))?))|h(?:anging-punctuation|eight|yphen(?:ate-(?:character|limit-(?:chars|l(?:ast|ines)|zone))|s))|i(?:mage-(?:orientation|re(?:ndering|solution))|n(?:itial-letter(?:(?:-(?:align|wrap))?)|line-siz(?:e|ing)|put-security|set(?:(?:-(?:block(?:(?:-(?:end|start))?)|inline(?:(?:-(?:end|start))?)))?))|solation)|justify-(?:content|items|self)|l(?:e(?:ading-trim|ft|tter-spacing)|i(?:ghting-color|ne-(?:break|clamp|grid|height(?:(?:-step)?)|padding|snap)|st-style(?:(?:-(?:image|position|type))?)))|m(?:a(?:r(?:gin(?:(?:-(?:b(?:lock(?:(?:-(?:end|start))?)|ottom|reak)|inline(?:(?:-(?:end|start))?)|left|right|t(?:op|rim)))?)|ker(?:(?:-(?:end|knockout-(?:(?:lef|righ)t)|mid|pattern|s(?:egment|ide|tart)))?))|sk(?:(?:-(?:border(?:(?:-(?:mode|outset|repeat|s(?:(?:li|our)ce)|width))?)|c(?:lip|omposite)|image|mode|origin|position|repeat|(?:siz|typ)e))?)|x-(?:block-size|height|inline-size|lines|width))|i(?:n-(?:block-size|height|in(?:line-size|trinsic-sizing)|width)|x-blend-mode))|nav-(?:down|left|right|up)|o(?:bject-(?:fit|overflow|position|view-box)|ffset(?:(?:-(?:anchor|distance|p(?:ath|osition)|rotate))?)|pacity|r(?:der|phans)|utline(?:(?:-(?:color|offset|style|width))?)|ver(?:flow(?:(?:-(?:anchor|block|clip-margin|inline|wrap|[xy]))?)|scroll-behavior(?:(?:-(?:block|inline|[xy]))?)))|p(?:a(?:dding(?:(?:-(?:b(?:lock(?:(?:-(?:end|start))?)|ottom)|inline(?:(?:-(?:end|start))?)|left|right|top))?)|ge(?:(?:-break-(?:after|(?:befor|insid)e))?)|use(?:(?:-(?:after|before))?))|erspective(?:(?:-origin)?)|itch(?:(?:-range)?)|la(?:ce-(?:content|items|self)|y-during)|o(?:inter-events|sition)|r(?:int-color-adjust|operty-name))|quotes|r(?:e(?:gion-fragment|s(?:ize|t(?:(?:-(?:after|before))?)))|i(?:chness|ght)|o(?:tate|w-gap)|u(?:by-(?:align|merge|overhang|position)|nning))|s(?:c(?:ale|roll(?:-(?:behavior|margin(?:(?:-(?:b(?:lock(?:(?:-(?:end|start))?)|ottom)|inline(?:(?:-(?:end|start))?)|left|right|top))?)|padding(?:(?:-(?:b(?:lock(?:(?:-(?:end|start))?)|ottom)|inline(?:(?:-(?:end|start))?)|left|right|top))?)|snap-(?:align|stop|type))|bar-(?:color|gutter|width)))|hape-(?:i(?:mage-threshold|nside)|margin|outside)|p(?:atial-navigation-(?:(?:actio|contai|functio)n)|e(?:ak(?:(?:-(?:as|header|numeral|punctuation))?)|ech-rate))|tr(?:ess|ing-set|oke(?:(?:-(?:align(?:(?:ment)?)|break|color|dash(?:-(?:corner|justify)|a(?:djust|rray)|corner|offset)|image|line(?:cap|join)|miterlimit|o(?:pacity|rigin)|position|repeat|size|width))?)))|t(?:ab(?:-size|le-layout)|ext-(?:align(?:(?:-(?:all|last))?)|combine-upright|decoration(?:(?:-(?:color|line|s(?:kip(?:(?:-(?:box|in(?:k|set)|s(?:elf|paces)))?)|tyle)|thickness))?)|e(?:dge|mphasis(?:(?:-(?:color|position|s(?:kip|tyle)))?))|group-align|indent|justify|o(?:rientation|verflow)|s(?:hadow|pac(?:e-(?:collapse|trim)|ing))|transform|underline-(?:offset|position)|wrap)|op|rans(?:form(?:(?:-(?:box|origin|style))?)|ition(?:(?:-(?:d(?:elay|uration)|property|timing-function))?)|late))|u(?:nicode-bidi|ser-select)|v(?:ertical-align|isibility|o(?:ice-(?:balance|duration|family|pitch|ra(?:(?:ng|t)e)|stress|volume)|lume))|w(?:hite-space|i(?:d(?:ows|th)|ll-change)|ord-(?:b(?:oundary-(?:(?:detect|expans)ion)|reak)|spacing|wrap)|r(?:ap-(?:after|before|flow|inside|through)|iting-mode))|z-index)\b)`, 1)),
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?m)(?:!important)`, 0)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:#[a-zA-Z0-9]{1,6})`, 0)),
			synRule(synTok(TokenNumberFloat), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]*[.][0-9]+)`, 0)),
			synRule(synTok(TokenNumberInteger), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[~^*!%&<>|+=@:./?-]+)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\[\](),]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[a-zA-Z_][\w-]*)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:;)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(2), synSegAny(`(?m)(?:\})`, 0)),
		},
		`urls`: {
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringDouble), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(".*?")(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringSingle), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()('.*?')(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringOther), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(.*?)(\)))`, 4)),
		},
		`numeric-values`: {
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:#[a-zA-Z0-9]{1,6})`, 0)),
			synRule(synTok(TokenNumberFloat), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]*[.][0-9]+)`, 0)),
			synRule(synTok(TokenNumberInteger), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]+)`, 0)),
		},
	}
}

func synLexerSpecCSSPart4() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`function-start`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:[-]+([A-Za-z][\w+]*[-]*)+)`, 1)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringDouble), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(".*?")(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringSingle), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()('.*?')(\)))`, 4)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation), synTok(TokenStringOther), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?m)(?:(url)(\()(.*?)(\)))`, 4)),
			synRule(synTok(TokenKeywordPseudo), synNoNext, synSegAny(`(?m)(?:((?:-(?:a(?:h|tsc)|hp|khtml|m(?:oz|s)|o|r(?:im|o)|tc|w(?:ap|ebkit)|xv)|mso|prince)-))`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:bsolute|l(?:ias|l(?:(?:-(?:petite-caps|s(?:croll|mall-caps))|ow-end)?)|pha|ternate(?:(?:-reverse)?)|ways)|rmenian|uto|void(?:(?:-(?:column|page))?))|b(?:a(?:ckwards|(?:lanc|selin)e)|elow|l(?:(?:in|oc)k)|o(?:ld(?:(?:er)?)|rder-box|t(?:h|tom)|x-decoration)|reak-word)|c(?:apitalize|e(?:ll|nter)|ircle|l(?:ip|o(?:(?:n|se-quot)e))|o(?:l(?:-resize|lapse|or(?:(?:-(?:burn|dodge))?)|umn(?:(?:-reverse)?))|mpact|n(?:densed|t(?:ain(?:(?:er)?)|e(?:nt-box|xt-menu)))|py|ver)|r(?:isp-edges|osshair)|ur(?:rentColor|sive))|d(?:a(?:rken|shed)|e(?:cimal(?:(?:-leading-zero)?)|fault|scendants)|i(?:fference|gits|s(?:c|tribute))|o(?:t(?:(?:ted)?)|uble(?:(?:-circle)?)))|e(?:-resize|a(?:ch-line|se(?:(?:-(?:in(?:(?:-out)?)|out))?))|dges|llipsis|nd|w-resize|x(?:clusion|(?:pand|tra-(?:condens|expand))ed))|f(?:antasy|i(?:ll(?:(?:-box|ed)?)|rst|xed)|l(?:at|ex(?:(?:-(?:end|start))?)|ip)|or(?:ce-end|wards)|rom-image|ull-width)|g(?:eo(?:(?:metricPrecisio|rgia)n)|roove)|h(?:a(?:nging|rd-light)|elp|id(?:den|e)|orizontal|ue)|i(?:con|n(?:finite|herit|itial|k|line(?:(?:-(?:block|flex|table))?)|s(?:et|ide)|ter-word|vert)|solate|talic)|justify|l(?:a(?:rge(?:(?:r)?)|st)|eft|i(?:ghte(?:[nr])|ne(?:-through|ar)|st-item)|o(?:cal|ose|wer(?:-(?:alpha|greek|(?:lati|roma)n)|case))|tr|umin(?:ance|osity))|m(?:a(?:n(?:datory|ipulation|ual)|rgin-box|tch-parent)|edium|ixed|o(?:(?:nospac|v)e)|ultiply)|n(?:-resize|e(?:(?:(?:sw)?)-resize)|o(?:-(?:close-quote|drop|open-quote|repeat)|ne|rmal|t-allowed|wrap)|(?:wse|[sw])-resize)|o(?:b(?:jects|lique)|ff|n|p(?:en(?:(?:-quote)?)|timize(?:Legibility|Speed))|uts(?:et|ide)|ver(?:(?:l(?:ay|ine))?))|p(?:a(?:dding-box|ge|n-(?:down|left|right|up|[xy])|used)|etite-caps|ixelated|ointer|r(?:eserve-3d|o(?:gress|ximity)))|r(?:e(?:lative|peat(?:(?: no-repeat|-(?:[xy]))?)|ver(?:se|t))|i(?:dge|ght)|o(?:und|w(?:(?:-re(?:(?:siz|vers)e))?))|tl|u(?:by(?:(?:-(?:base(?:(?:-container)?)|text(?:(?:-container)?)))?)|n(?:-in|ning)))|s(?:-resize|a(?:ns-serif|turation)|c(?:ale-down|r(?:een|oll))|e(?:-resize|mi-(?:(?:condens|expand)ed)|parate|rif|same)|how|ideways(?:(?:-(?:(?:lef|righ)t))?)|lice|m(?:all(?:(?:-caps|er)?)|ooth)|nap|o(?:ft-light|lid)|pace(?:(?:-(?:around|between)|s)?)|quare|t(?:a(?:rt|tic)|ep-(?:end|start)|icky|r(?:etch|ict|oke-box)|yle)|w-resize)|t(?:able(?:(?:-(?:c(?:aption|ell|olumn(?:(?:-group)?))|footer-group|header-group|row(?:(?:-group)?)))?)|ext|hi(?:ck|n)|itling-caps|o(?:(?:p)?)|riangle)|u(?:ltra-(?:(?:condens|expand)ed)|n(?:der(?:(?:line)?)|icase|set)|p(?:per(?:-(?:alpha|(?:lati|roma)n)|case)|right)|se-glyph-orientation)|v(?:ertical(?:(?:-text)?)|i(?:ew-box|sible))|w(?:-resize|a(?:it|vy)|eight(?:(?: style)?)|rap(?:(?:-reverse)?))|x(?:-(?:large|small)|x-(?:large|small))|zoom-(?:in|out))\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:bove|ural)|b(?:ehind|idi-override)|c(?:enter-(?:(?:lef|righ)t)|jk-ideographic|ontinuous|ro(?:p|ss))|embed|fa(?:r-(?:(?:lef|righ)t)|st(?:(?:er)?))|h(?:ebrew|i(?:gh(?:(?:er)?)|ragana(?:(?:-iroha)?)))|katakana(?:(?:-iroha)?)|l(?:andscape|e(?:ft(?:-side|wards)|vel)|o(?:ud|w(?:(?:er)?)))|m(?:essage-box|i(?:ddle|x))|narrower|once|p(?:ortrait|re(?:(?:-(?:line|wrap))?))|right(?:-side|wards)|s(?:ilent|low(?:(?:er)?)|mall-caption|oft|pell-out|(?:tatus-ba|upe)r)|text-(?:bottom|top)|wider|x-(?:fast|high|lo(?:ud|w)|soft)|yes)\b)`, 1)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(a(?:liceblue|ntiquewhite|qua(?:(?:marine)?)|zure)|b(?:eige|isque|l(?:a(?:ck|nchedalmond)|ue(?:(?:violet)?))|rown|urlywood)|c(?:adetblue|h(?:(?:artreus|ocolat)e)|or(?:al|n(?:flowerblue|silk))|(?:rimso|ya)n)|d(?:ark(?:blue|cyan|g(?:oldenrod|r(?:ay|e(?:en|y)))|khaki|magenta|o(?:livegreen|r(?:ange|chid))|red|s(?:almon|eagreen|late(?:blue|gr(?:(?:[ae])y)))|turquoise|violet)|eep(?:pink|skyblue)|imgr(?:(?:[ae])y)|odgerblue)|f(?:irebrick|loralwhite|orestgreen|uchsia)|g(?:ainsboro|hostwhite|old(?:(?:enrod)?)|r(?:ay|e(?:en(?:(?:yellow)?)|y)))|ho(?:neydew|tpink)|i(?:ndi(?:anred|go)|vory)|khaki|l(?:a(?:vender(?:(?:blush)?)|wngreen)|emonchiffon|i(?:ght(?:blue|c(?:oral|yan)|g(?:oldenrodyellow|r(?:ay|e(?:en|y)))|pink|s(?:almon|eagreen|kyblue|lategr(?:(?:[ae])y)|teelblue)|yellow)|me(?:(?:green)?)|nen))|m(?:a(?:genta|roon)|edium(?:aquamarine|blue|orchid|purple|s(?:eagreen|lateblue|pringgreen)|turquoise|violetred)|i(?:dnightblue|ntcream|styrose)|occasin)|nav(?:ajowhite|y)|o(?:l(?:dlace|ive(?:(?:drab)?))|r(?:ange(?:(?:red)?)|chid))|p(?:a(?:le(?:g(?:oldenrod|reen)|turquoise|violetred)|payawhip)|e(?:achpuff|ru)|ink|lum|(?:owderblu|urpl)e)|r(?:e(?:beccapurple|d)|o(?:sybrown|yalblue))|s(?:a(?:(?:ddlebrow|lmo|ndybrow)n)|ea(?:green|shell)|i(?:enna|lver)|kyblue|late(?:blue|gr(?:(?:[ae])y))|now|pringgreen|teelblue)|t(?:an|eal|histle|omato|ransparent|urquoise)|violet|wh(?:eat|ite(?:(?:smoke)?))|yellow(?:(?:green)?))\b)`, 1)),
			synRule(synBy(synTok(TokenNameBuiltin), synTok(TokenPunctuation)), synPushList(`function-start`), synSegAny(`(?m)(?:(attr|blackness|blend|blenda|blur|brightness|calc|circle|color-mod|contrast|counter|cubic-bezier|device-cmyk|drop-shadow|ellipse|gray|grayscale|hsl|hsla|hue|hue-rotate|hwb|image|inset|invert|lightness|linear-gradient|matrix|matrix3d|opacity|perspective|polygon|radial-gradient|rect|repeating-linear-gradient|repeating-radial-gradient|rgb|rgba|rotate|rotate3d|rotateX|rotateY|rotateZ|saturate|saturation|scale|scale3d|scaleX|scaleY|scaleZ|sepia|shade|skewX|skewY|steps|tint|toggle|translate|translate3d|translateX|translateY|translateZ|whiteness)(\())`, 2)),
			synRule(synBy(synTok(TokenNameFunction), synTok(TokenPunctuation)), synPushList(`function-start`), synSegAny(`(?m)(?:([a-zA-Z_][\w-]+)(\())`, 2)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?m)(?:/\*[\s\S]*?\*/)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?m)(?:#[a-zA-Z0-9]{1,6})`, 0)),
			synRule(synTok(TokenNumberFloat), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]*[.][0-9]+)`, 0)),
			synRule(synTok(TokenNumberInteger), synPushList(`numeric-end`), synSegAny(`(?m)(?:[+\-]?[0-9]+)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[*+/-])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:,)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:"(\\\\|\\[^\\]|[^"\\])*")`, 1)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:'(\\\\|\\[^\\]|[^'\\])*')`, 1)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[a-zA-Z_-]\w*)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:\))`, 0)),
		},
		`numeric-end`: {
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?m)(?:(Hz|c(?:[hm])|d(?:eg|p(?:cm|i|px))|e(?:[mx])|grad|in|kHz|m(?:[ms])|p(?:[ctx])|r(?:ad|em)|turn|v(?:m(?:ax|in)|[hw])|[qs])\b)`, 1)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?m)(?:%)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
	}
}

func synLexerSpecTOML() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `TOML`,
		Aliases:   []string{synAliasTOML},
		Filenames: []string{`*.toml`, `Pipfile`, `poetry.lock`},
		States: synMergeStateMaps(
			synLexerSpecTOMLPart1(),
			synLexerSpecTOMLPart2(),
		),
	}
}

func synLexerSpecTOMLPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Za-z0-9_-]+)`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`basic-string`), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`literal-string`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
			synRule(synBy(synTok(TokenOperator), synTok(TokenWhitespace)), synPushList(`value`), synSegAny(`(?m)(?:(=)(\s*))`, 2)),
			synRule(synTok(TokenKeyword), synPushList(`table-key`), synSegAny(`(?m)(?:\[\[?)`, 0)),
		},
		`key`: {
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Za-z0-9_-]+)`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`basic-string`), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`literal-string`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
		},
		`table-key`: {
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:[A-Za-z0-9_-]+)`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`basic-string`), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`literal-string`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
			synRule(synTok(TokenKeyword), synPop(1), synSegAny(`(?m)(?:\]\]?)`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:[ \t]+)`, 0)),
		},
		`value`: {
			synRule(synTok(TokenLiteralDate), synPop(1), synSegAny(`(?m)(?:\d\d\d\d-\d\d-\d\d([Tt ]\d\d:\d\d(:\d\d(\.\d+)?)?([Zz]|[+-]\d\d:\d\d)?)?)`, 4)),
			synRule(synTok(TokenLiteralDate), synPop(1), synSegAny(`(?m)(?:\d\d:\d\d(:\d\d(\.\d+)?)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synPop(1), synSegAny(`(?m)(?:[+-]?\d[0-9_]*[eE][+-]?\d[0-9_]*)`, 0)),
			synRule(synTok(TokenNumberFloat), synPop(1), synSegAny(`(?m)(?:[+-]?\d[0-9_]*\.\d[0-9_]*([eE][+-]?\d[0-9_]*)?)`, 1)),
			synRule(synTok(TokenNumberFloat), synPop(1), synSegAny(`(?m)(?:[+-]?(inf|nan))`, 1)),
			synRule(synTok(TokenNumberBin), synPop(1), synSegAny(`(?m)(?:-?0b[01_]+)`, 0)),
			synRule(synTok(TokenNumberOct), synPop(1), synSegAny(`(?m)(?:-?0o[0-7_]+)`, 0)),
			synRule(synTok(TokenNumberHex), synPop(1), synSegAny(`(?m)(?:-?0x[0-9a-fA-F_]+)`, 0)),
			synRule(synTok(TokenNumberInteger), synPop(1), synSegAny(`(?m)(?:[+-]?[0-9_]+)`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`#pop`, `multiline-basic-string`), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`#pop`, `basic-string`), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`#pop`, `multiline-literal-string`), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`#pop`, `literal-string`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenKeywordConstant), synPop(1), synSegAny(`(?m)(?:true|false)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`#pop`, `array`), synSegAny(`(?m)(?:\[)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`#pop`, `inline-table`), synSegAny(`(?m)(?:\{)`, 0)),
		},
	}
}

func synLexerSpecTOMLPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`array`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:,)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:\])`, 0)),
			synRule(synNoAction, synPushList(`value`)),
		},
		`inline-table`: {
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:#.*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?m)(?:[A-Za-z0-9_-]+)`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`basic-string`), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`literal-string`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\.)`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenWhitespace)), synPushList(`value`), synSegAny(`(?m)(?:(=)(\s*))`, 2)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:,)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:\})`, 0)),
		},
		`basic-string`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\x[0-9a-fA-F]{2}|\\u[0-9a-fA-F]{4}|\\U[0-9a-fA-F]{8})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\.)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^"\\]+)`, 0)),
		},
		`escapes`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\x[0-9a-fA-F]{2}|\\u[0-9a-fA-F]{4}|\\U[0-9a-fA-F]{8})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\.)`, 0)),
		},
		`literal-string`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:.*?')`, 0)),
		},
		`multiline-basic-string`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:""")`, 0)),
			synRule(synBy(synTok(TokenStringEscape), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\\)(\n))`, 2)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\x[0-9a-fA-F]{2}|\\u[0-9a-fA-F]{4}|\\U[0-9a-fA-F]{8})`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\.)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^"\\]+)`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:")`, 0)),
		},
		`multiline-literal-string`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:''')`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^']+)`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:')`, 0)),
		},
	}
}

func synLexerSpecSQL() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `SQL`,
		Aliases:   []string{`sql`},
		Filenames: []string{`*.sql`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?mi)(?:\s+)`, 0)),
				synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?mi)(?:--.*\n?)`, 0)),
				synRule(synTok(TokenCommentMultiline), synPushList(`multiline-comments`), synSegAny(`(?mi)(?:/\*)`, 0)),
				synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?mi)(?:( TEMP|A(?:B(?:ORT|S(?:(?:OLUTE)?))|CCESS|D(?:MIN|[AD])|FTER|GGREGATE|L(?:IAS|L(?:(?:OCATE)?)|TER)|N(?:ALY(?:(?:[SZ])E)|[DY])|RE|S(?:C|ENSITIVE|S(?:ERTION|IGNMENT)|YMMETRIC)|TOMIC|UTHORIZATION|VG|[ST])|B(?:A(?:CKWARD)|E(?:FORE|(?:GI|TWEE)N)|IT(?:VAR|_LENGTH)|OTH|READTH|Y)|C(?:A(?:CHE|LL(?:(?:ED)?)|RDINALITY|S(?:CADE(?:(?:D)?)|[ET])|TALOG(?:(?:_NAME)?))|H(?:A(?:IN|R(?:ACTER(?:ISTICS|_(?:LENGTH|SET_(?:CATALOG|NAME|SCHEMA)))|_LENGTH))|ECK(?:(?:ED|POINT)?))|L(?:ASS(?:(?:_ORIGIN)?)|O(?:B|SE)|USTER)|O(?:ALESCE|BOL|L(?:LAT(?:E|ION(?:(?:_(?:CATALOG|NAME|SCHEMA))?))|UMN(?:(?:_NAME)?))|M(?:M(?:AND_FUNCTION(?:(?:_CODE)?)|ENT|IT(?:(?:TED)?))|PLETION)|N(?:DITION_NUMBER|NECT(?:(?:ION(?:(?:_NAME)?))?)|STR(?:AINT(?:(?:S|_(?:CATALOG|NAME|SCHEMA))?)|UCTOR)|T(?:AINS|INUE)|VER(?:SION|T))|PY|RRESPONDING|UNT)|R(?:EATE(?:(?:DB|USER)?)|OSS)|U(?:BE|R(?:RENT(?:(?:_(?:DATE|PATH|ROLE|TIME(?:(?:STAMP)?)|USER))?)|SOR(?:(?:_NAME)?)))|YCLE)|D(?:A(?:T(?:A(?:(?:BASE)?)|ETIME_INTERVAL_(?:CODE|PRECISION))|Y)|E(?:ALLOCATE|CLARE|F(?:AULT(?:(?:S)?)|ERR(?:ABLE|ED)|INE(?:[DR]))|L(?:ETE|IMITER(?:(?:S)?))|REF|S(?:C(?:(?:RI(?:BE|PTOR))?)|TR(?:OY|UCTOR))|TERMINISTIC)|I(?:AGNOSTICS|CTIONARY|S(?:CONNECT|PATCH|TINCT))|O(?:(?:MAIN)?)|ROP|YNAMIC(?:(?:_FUNCTION(?:(?:_CODE)?))?))|E(?:ACH|LS(?:E|IF)|N(?:C(?:ODING|RYPTED)|D(?:(?:-EXEC)?))|QUALS|SCAPE|VERY|X(?:C(?:EPT(?:(?:ION)?)|LU(?:DING|SIVE))|EC(?:(?:UTE)?)|IST(?:ING|S)|PLAIN|T(?:ERNAL|RACT)))|F(?:A(?:LSE)|ETCH|I(?:NAL|RST)|O(?:R(?:(?:CE|EIGN|TRAN|WARD)?)|UND)|R(?:EE(?:(?:ZE)?)|OM)|U(?:LL|NCTION))|G(?:E(?:NERA(?:L|TED)|T)|LOBAL|O(?:(?:TO)?)|R(?:ANT(?:(?:ED)?)|OUP(?:(?:ING)?)))|H(?:A(?:NDLER|VING)|IERARCHY|O(?:LD|ST))|I(?:DENTITY|GNORE|LIKE|M(?:M(?:EDIATE(?:(?:LY)?)|UTABLE)|PL(?:EMENTATION|ICIT))|N(?:C(?:LUDING|REMENT)|D(?:EX|ITCATOR)|FIX|HERITS|ITIAL(?:IZE|LY)|NER|OUT|PUT|S(?:E(?:NSITIVE|RT)|T(?:ANTIABLE|EAD))|T(?:ERSECT|O)|VOKER)|S(?:NULL|OLATION)|TERATE|[FNS])|JOIN|KEY(?:(?:_(?:MEMBER|TYPE))?)|L(?:A(?:N(?:COMPILER|G(?:UAGE))|RGE|ST|TERAL)|E(?:ADING|FT|NGTH|SS|VEL)|I(?:KE|MIT|STEN)|O(?:AD|C(?:A(?:L(?:(?:TIME(?:(?:STAMP)?))?)|T(?:ION|OR))|K)|WER))|M(?:A(?:TCH|XVALUE|[PX])|E(?:SSAGE_(?:LENGTH|OCTET_LENGTH|TEXT)|THOD)|IN(?:(?:(?:UT|VALU)E)?)|O(?:D(?:(?:E|IF(?:IES|Y))?)|NTH|(?:[RV])E)|UMPS)|N(?:A(?:MES|T(?:(?:ION|UR)AL))|C(?:HAR|LOB)|E(?:W|XT)|O(?:(?:CREATE(?:DB|USER)|NE|T(?:(?:HING|IFY|NULL)?))?)|ULL(?:(?:ABLE|IF)?))|O(?:BJECT|CTET_LENGTH|FF(?:(?:SET)?)|IDS|LD|NLY|P(?:E(?:N|RAT(?:ION|OR))|TION(?:(?:S)?))|RD(?:ER|INALITY)|UT(?:(?:ER|PUT)?)|VER(?:LA(?:PS|Y)|RIDING)|WNER|[FNR])|P(?:A(?:D|R(?:AMETER(?:(?:S|_(?:MODE|NAME|ORDINAL_POSITION|SPECIFIC_(?:CATALOG|NAME|SCHEMA)))?)|TIAL)|SCAL)|E(?:NDANT|RIOD)|L(?:ACING|I)|OS(?:ITION|TFIX)|R(?:E(?:C(?:EEDS|ISION)|FIX|ORDER|(?:PAR|SERV)E)|I(?:MARY|OR|VILEGES)|OCEDUR(?:AL|E))|UBLIC)|R(?:E(?:AD(?:(?:S)?)|C(?:HECK|URSIVE)|F(?:(?:ERENC(?:ES|ING))?)|INDEX|LATIVE|NAME|P(?:(?:EATABL|LAC)E)|S(?:(?:E|T(?:AR|RIC)|UL)T)|TURN(?:(?:ED_(?:LENGTH|OCTET_LENGTH|SQLSTATE)|S)?)|VOKE)|IGHT|O(?:L(?:E|L(?:BACK|UP))|UTINE(?:(?:_(?:CATALOG|NAME|SCHEMA))?)|W(?:(?:S|_COUNT)?))|ULE)|S(?:AVE_POINT|C(?:ALE|HEMA(?:(?:_NAME)?)|OPE|ROLL)|E(?:ARCH|C(?:OND|URITY)|L(?:E(?:CT)|F)|NSITIVE|R(?:(?:IALIZABL|VER_NAM)E)|SSION(?:(?:_USER)?)|T(?:(?:OF|S)?))|H(?:ARE|OW)|I(?:M(?:ILAR|PLE)|ZE)|O(?:(?:M|URC)E)|P(?:ACE|ECIFIC(?:(?:(?:TYP|_NAM)E)?))|QL(?:(?:CODE|E(?:RROR|XCEPTION)|STATE|WARNINIG)?)|T(?:A(?:BLE|RT|T(?:E(?:(?:MENT)?)|I(?:C|STICS)))|D(?:IN|OUT)|ORAGE|R(?:ICT|UCTURE)|YPE)|U(?:B(?:CLASS_ORIGIN|LIST|STRING)|CCEEDS|M)|Y(?:MMETRIC|S(?:ID|TEM(?:(?:_USER)?))))|T(?:ABLE(?:(?:_NAME)?)|E(?:MP(?:LATE|ORARY)|RMINATE)|H(?:(?:[AE])N)|IME(?:(?:STAMP|ZONE_(?:HOUR|MINUTE))?)|O(?:(?:AST)?)|R(?:A(?:ILING|NS(?:ACTION(?:(?:S_(?:COMMITTED|ROLLED_BACK)|_ACTIVE)?)|FORM(?:(?:S)?)|LAT(?:E|ION)))|EAT|I(?:GGER(?:(?:_(?:CATALOG|NAME|SCHEMA))?)|M)|U(?:E|NCATE|STED))|YPE)|U(?:N(?:COMMITTED|DER|ENCRYPTED|I(?:ON|QUE)|KNOWN|LISTEN|N(?:AMED|EST)|TIL)|P(?:DATE|PER)|S(?:AGE|ER(?:(?:_DEFINED_TYPE_(?:CATALOG|NAME|SCHEMA))?)|ING))|V(?:A(?:CUUM|L(?:ID(?:(?:ATOR)?)|UES)|RIABLE)|ER(?:BOSE|SION(?:(?:ING|S)?))|IEW|OLATILE)|W(?:HE(?:N(?:(?:EVER)?)|RE)|ITH(?:(?:OUT)?)|ORK|RITE)|YEAR|ZONE|[CG])\b)`, 1)),
				synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?mi)(?:(ARRAY|B(?:I(?:GINT|NARY|T)|LOB|OOLEAN)|CHAR(?:(?:ACTER)?)|D(?:ATE|EC(?:(?:IMAL)?))|FLOAT|INT(?:(?:8|E(?:GER|RVAL))?)|NUM(?:BER|ERIC)|REAL|S(?:ERIAL(?:(?:8)?)|MALLINT)|TEXT|VAR(?:CHAR|YING))\b)`, 1)),
				synRule(synTok(TokenOperator), synNoNext, synSegAny("(?mi)(?:[+*/<>=~!@#%^&|`?-])", 0)),
				synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?mi)(?:[0-9]+)`, 0)),
				synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?mi)(?:'(''|[^'])*')`, 1)),
				synRule(synTok(TokenStringSymbol), synNoNext, synSegAny(`(?mi)(?:"(""|[^"])*")`, 1)),
				synRule(synTok(TokenName), synNoNext, synSegAny(`(?mi)(?:[a-z_][\w$]*)`, 0)),
				synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?mi)(?:[;:()\[\],.])`, 0)),
			},
			`multiline-comments`: {
				synRule(synTok(TokenCommentMultiline), synPushList(`multiline-comments`), synSegAny(`(?mi)(?:/\*)`, 0)),
				synRule(synTok(TokenCommentMultiline), synPop(1), synSegAny(`(?mi)(?:\*/)`, 0)),
				synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mi)(?:[^/*]+)`, 0)),
				synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mi)(?:[/*])`, 0)),
			},
		},
	}
}

func synLexerSpecJava() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Java`,
		Aliases:   []string{synAliasJava},
		Filenames: []string{`*.java`},
		States: synMergeStateMaps(
			synLexerSpecJavaPart1(),
			synLexerSpecJavaPart2(),
		),
	}
}

func synLexerSpecJavaPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synBy(synTok(TokenWhitespace), synUseSelf(), synTok(TokenKeywordDeclaration)), synPushList(`class`), synSegAnchored(`(?ms)(?:(\s*)((?:(?:public|private|protected|static|strictfp)(?:\s+))*)(record)\b)`, `(?ms)(?:(\s*)((?:(?:public|private|protected|static|strictfp)(?:\s+))*)(record)\b)`, `(?ms)(?:([^\x00-\x{10FFFF}]\s*)((?:(?:public|private|protected|static|strictfp)(?:\s+))*)(record)\b)`, 3)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:[^\S\n]+)`, 0)),
			synRule(synBy(synTok(TokenCommentSingle), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?ms)(?:(//.*?)(\n))`, 2)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:/\*.*?\*/)`, 0)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?ms)(?:(assert|break|case|catch|continue|default|do|else|finally|for|if|goto|instanceof|new|return|switch|this|throw|try|while)\b)`, 1)),
			synRule(synBy(synUseSelf(), synTok(TokenNameFunction), synTok(TokenWhitespace), synTok(TokenPunctuation)), synNoNext, synSegAny(`(?ms)(?:((?:(?:[^\W\d]|\$)[\w.\[\]$<>?]*\s+)+?)((?:[^\W\d]|\$)[\w$]*)(\s*)(\())`, 4)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?ms)(?:@[^\W\d][\w.]*)`, 0)),
			synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?ms)(?:(abstract|const|enum|exports|extends|final|implements|native|non-sealed|open|opens|permits|private|protected|provides|public|requires|sealed|static|strictfp|super|synchronized|throws|to|transient|transitive|uses|volatile|with|yield)\b)`, 1)),
			synRule(synTok(TokenKeywordType), synNoNext, synSegAny(`(?ms)(?:(boolean|byte|char|double|float|int|long|short|void)\b)`, 1)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`import`), synSegAny(`(?ms)(?:(package)(\s+))`, 2)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?ms)(?:(true|false|null)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`class`), synSegAny(`(?ms)(?:(class|interface)\b)`, 1)),
			synRule(synTok(TokenKeywordDeclaration), synPushList(`module`), synSegAny(`(?ms)(?:(module)\b)`, 1)),
			synRule(synBy(synTok(TokenKeywordDeclaration), synTok(TokenWhitespace)), synPushList(`var`), synSegAny(`(?ms)(?:(var)(\s+))`, 2)),
			synRule(synBy(synTok(TokenKeywordNamespace), synTok(TokenWhitespace)), synPushList(`import`), synSegAny(`(?ms)(?:(import(?:\s+(?:static|module))?)(\s+))`, 2)),
			synRule(synTok(TokenString), synPushList(`multiline_string`), synSegAny(`(?ms)(?:"""\n)`, 0)),
			synRule(synTok(TokenString), synPushList(synStateString), synSegAny(`(?ms)(?:")`, 0)),
			synRule(synTok(TokenStringChar), synNoNext, synSegAny(`(?ms)(?:'\\.'|'[^\\]'|'\\u[0-9a-fA-F]{4}')`, 0)),
			synRule(synBy(synTok(TokenPunctuation), synTok(TokenNameAttribute)), synNoNext, synSegAny(`(?ms)(?:(\.)((?:[^\W\d]|\$)[\w$]*))`, 2)),
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeyword), synTok(TokenPunctuation)), synNoNext, synSegAnchored(`(?ms)(?:(\s*)(default)(:))`, `(?ms)(?:(\s*)(default)(:))`, `(?ms)(?:[^\x00-\x{10FFFF}](\s*)(default)(:))`, 3)),
			synRule(synBy(synTok(TokenWhitespace), synTok(TokenNameLabel), synTok(TokenPunctuation)), synNoNext, synSegAnchored(`(?ms)(?:(\s*)((?:[^\W\d]|\$)[\w$]*)(:))`, `(?ms)(?:(\s*)((?:[^\W\d]|\$)[\w$]*)(:))`, `(?ms)(?:[^\x00-\x{10FFFF}](\s*)((?:[^\W\d]|\$)[\w$]*)(:))`, 3)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?ms)(?:([^\W\d]|\$)[\w$]*)`, 1)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?ms)(?:([0-9][0-9_]*\.([0-9][0-9_]*)?|\.[0-9][0-9_]*)([eE][+\-]?[0-9][0-9_]*)?[fFdD]?|[0-9][eE][+\-]?[0-9][0-9_]*[fFdD]?|[0-9]([eE][+\-]?[0-9][0-9_]*)?[fFdD]|0[xX]([0-9a-fA-F][0-9a-fA-F_]*\.?|([0-9a-fA-F][0-9a-fA-F_]*)?\.[0-9a-fA-F][0-9a-fA-F_]*)[pP][+\-]?[0-9][0-9_]*[fFdD]?)`, 6)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?ms)(?:0[xX][0-9a-fA-F][0-9a-fA-F_]*[lL]?)`, 0)),
			synRule(synTok(TokenNumberBin), synNoNext, synSegAny(`(?ms)(?:0[bB][01][01_]*[lL]?)`, 0)),
			synRule(synTok(TokenNumberOct), synNoNext, synSegAny(`(?ms)(?:0[0-7_]+[lL]?)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?ms)(?:0|[1-9][0-9_]*[lL]?)`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?ms)(?:[~^*!%&\[\]<>|+=/?-])`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?ms)(?:[{}();:.,])`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\n)`, 0)),
		},
		`class`: {
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenNameClass), synPop(1), synSegAny(`(?ms)(?:([^\W\d]|\$)[\w$]*)`, 1)),
		},
		`module`: {
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
			synRule(synTok(TokenNameClass), synPop(1), synSegAny(`(?ms)(?:([^\W\d]|\$)[\w$]*)`, 1)),
		},
		`var`: {
			synRule(synTok(TokenName), synPop(1), synSegAny(`(?ms)(?:([^\W\d]|\$)[\w$]*)`, 1)),
		},
	}
}

func synLexerSpecJavaPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`import`: {
			synRule(synTok(TokenNameNamespace), synPop(1), synSegAny(`(?ms)(?:[\w.]+\*?)`, 0)),
		},
		`multiline_string`: {
			synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:""")`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:")`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:[^\\"]+)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\\\)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\")`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\)`, 0)),
			synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:")`, 0)),
		},
		synStateString: {
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:[^\\"]+)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\\\)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\")`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegAny(`(?ms)(?:\\)`, 0)),
			synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:")`, 0)),
		},
	}
}

func synLexerSpecMarkdown() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Markdown`,
		Aliases:   []string{synAliasMarkdown, `md`},
		Filenames: []string{`*.md`, `*.markdown`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synBy(synTok(TokenGenericHeading), synTok(TokenText)), synNoNext, synSegAnchored(`(?m)(?:(#[^#].+)(\n))`, `(?m)(?:(#[^#].+)(\n))`, `(?m)(?:([^\x00-\x{10FFFF}]#[^#].+)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericSubheading), synTok(TokenText)), synNoNext, synSegAnchored(`(?m)(?:(#{2,6}[^#].+)(\n))`, `(?m)(?:(#{2,6}[^#].+)(\n))`, `(?m)(?:([^\x00-\x{10FFFF}]#{2,6}[^#].+)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericHeading), synTok(TokenText), synTok(TokenGenericHeading), synTok(TokenText)), synNoNext, synSegAnchored(`(?m)(?:(.+)(\n)(=+)(\n))`, `(?m)(?:(.+)(\n)(=+)(\n))`, `(?m)(?:[^\x00-\x{10FFFF}](.+)(\n)(=+)(\n))`, 4)),
				synRule(synBy(synTok(TokenGenericSubheading), synTok(TokenText), synTok(TokenGenericSubheading), synTok(TokenText)), synNoNext, synSegAnchored(`(?m)(?:(.+)(\n)(-+)(\n))`, `(?m)(?:(.+)(\n)(-+)(\n))`, `(?m)(?:[^\x00-\x{10FFFF}](.+)(\n)(-+)(\n))`, 4)),
				synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeyword), synTok(TokenKeyword), synUseSelfStack(synStateRoot, `inline`)), synNoNext, synSegAnchored(`(?m)(?:(\s*)([*-] )(\[[ xX]\])( .+\n))`, `(?m)(?:(\s*)([*-] )(\[[ xX]\])( .+\n))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*)([*-] )(\[[ xX]\])( .+\n))`, 4)),
				synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeyword), synTok(TokenWhitespace), synUseSelfStack(synStateRoot, `inline`)), synNoNext, synSegAnchored(`(?m)(?:(\s*)([*-])(\s)(.+\n))`, `(?m)(?:(\s*)([*-])(\s)(.+\n))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*)([*-])(\s)(.+\n))`, 4)),
				synRule(synBy(synTok(TokenWhitespace), synTok(TokenKeyword), synUseSelfStack(synStateRoot, `inline`)), synNoNext, synSegAnchored(`(?m)(?:(\s*)([0-9]+\.)( .+\n))`, `(?m)(?:(\s*)([0-9]+\.)( .+\n))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*)([0-9]+\.)( .+\n))`, 3)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenGenericEmph)), synNoNext, synSegAnchored(`(?m)(?:(\s*>\s)(.+\n))`, `(?m)(?:(\s*>\s)(.+\n))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*>\s)(.+\n))`, 2)),
				synRule(synTok(TokenStringBacktick), synNoNext, synSegAnchored("(?m)(?:(\\s*```\\n[\\w\\W]*?^\\s*```$\\n))", "(?m)(?:(\\s*```\\n[\\w\\W]*?^\\s*```$\\n))", "(?m)(?:[^\\x00-\\x{10FFFF}](\\s*```\\n[\\w\\W]*?^\\s*```$\\n))", 1)),
				synRule(synMarkdownCodeBlock(), synNoNext, synSegAnchored("(?m)(?:(?P<initial>\\s*```)(?P<lang>[\\w\\-]+)(?P<afterlang>(?P<whitespace>[^\\S\\n]+)(?P<extra>.*))?(?P<newline>\\n)(?P<code>([\\s\\S])*?)(?P<terminator>^\\s*```$\\n))", "(?m)(?:(?P<initial>\\s*```)(?P<lang>[\\w\\-]+)(?P<afterlang>(?P<whitespace>[^\\S\\n]+)(?P<extra>.*))?(?P<newline>\\n)(?P<code>([\\s\\S])*?)(?P<terminator>^\\s*```$\\n))", "(?m)(?:[^\\x00-\\x{10FFFF}](?P<initial>\\s*```)(?P<lang>[\\w\\-]+)(?P<afterlang>(?P<whitespace>[^\\S\\n]+)(?P<extra>.*))?(?P<newline>\\n)(?P<code>([\\s\\S])*?)(?P<terminator>^\\s*```$\\n))", 9)),
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\\.)`, 0)),
				synRule(synBy(synTok(TokenText), synTok(TokenStringBacktick)), synNoNext, synSegAny("(?m)(?:([^`]?)(`[^`\\n]+`))", 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmphStrong)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*\*\*[^* \n][^*\n]*\*\*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmphStrong)), synNoNext, synSegAny(`(?m)(?:([^_]?)(___[^_ \n][^_\n]*___))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericStrong)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*\*[^* \n][^*\n]*\*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericStrong)), synNoNext, synSegAny(`(?m)(?:([^_]?)(__[^_ \n][^_\n]*__))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmph)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*[^* \n][^*\n]*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmph)), synNoNext, synSegAny(`(?m)(?:([^_]?)(_[^_ \n][^_\n]*_))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericDeleted)), synNoNext, synSegAny(`(?m)(?:([^~]?)(~~[^~ \n][^~\n]*~~))`, 2)),
				synRule(synTok(TokenNameEntity), synNoNext, synSegAny(`(?m)(?:[@#][\w/:-]+)`, 0)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenText), synTok(TokenNameAttribute), synTok(TokenText)), synNoNext, synSegAny(`(?m)(?:(!?\[)([^\]]+)(\])(\()([^)]+)(\)))`, 6)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenText), synTok(TokenNameLabel), synTok(TokenText)), synNoNext, synSegAny(`(?m)(?:(\[)([^\]]+)(\])(\[)([^\]]*)(\]))`, 6)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameLabel), synTok(TokenText), synTok(TokenNameAttribute)), synNoNext, synSegAnchored(`(?m)(?:(\s*\[)([^\]]*)(\]:\s*)(.+))`, `(?m)(?:(\s*\[)([^\]]*)(\]:\s*)(.+))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*\[)([^\]]*)(\]:\s*)(.+))`, 4)),
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\\\s]+)`, 0)),
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:.)`, 0)),
			},
			`inline`: {
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:\\.)`, 0)),
				synRule(synBy(synTok(TokenText), synTok(TokenStringBacktick)), synNoNext, synSegAny("(?m)(?:([^`]?)(`[^`\\n]+`))", 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmphStrong)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*\*\*[^* \n][^*\n]*\*\*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmphStrong)), synNoNext, synSegAny(`(?m)(?:([^_]?)(___[^_ \n][^_\n]*___))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericStrong)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*\*[^* \n][^*\n]*\*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericStrong)), synNoNext, synSegAny(`(?m)(?:([^_]?)(__[^_ \n][^_\n]*__))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmph)), synNoNext, synSegAny(`(?m)(?:([^\*]?)(\*[^* \n][^*\n]*\*))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericEmph)), synNoNext, synSegAny(`(?m)(?:([^_]?)(_[^_ \n][^_\n]*_))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenGenericDeleted)), synNoNext, synSegAny(`(?m)(?:([^~]?)(~~[^~ \n][^~\n]*~~))`, 2)),
				synRule(synTok(TokenNameEntity), synNoNext, synSegAny(`(?m)(?:[@#][\w/:-]+)`, 0)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenText), synTok(TokenNameAttribute), synTok(TokenText)), synNoNext, synSegAny(`(?m)(?:(!?\[)([^\]]+)(\])(\()([^)]+)(\)))`, 6)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameTag), synTok(TokenText), synTok(TokenText), synTok(TokenNameLabel), synTok(TokenText)), synNoNext, synSegAny(`(?m)(?:(\[)([^\]]+)(\])(\[)([^\]]*)(\]))`, 6)),
				synRule(synBy(synTok(TokenText), synTok(TokenNameLabel), synTok(TokenText), synTok(TokenNameAttribute)), synNoNext, synSegAnchored(`(?m)(?:(\s*\[)([^\]]*)(\]:\s*)(.+))`, `(?m)(?:(\s*\[)([^\]]*)(\]:\s*)(.+))`, `(?m)(?:[^\x00-\x{10FFFF}](\s*\[)([^\]]*)(\]:\s*)(.+))`, 4)),
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:[^\\\s]+)`, 0)),
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?m)(?:.)`, 0)),
			},
		},
	}
}

func synLexerSpecXML() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `XML`,
		Aliases:   []string{`xml`},
		Filenames: []string{synGlobXML, `*.xsl`, `*.rss`, synGlobXSLT, `*.xsd`, `*.wsdl`, `*.wsf`, `*.xbrl`, `*.pom`, `*.svg`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenText), synNoNext, synSegAny(`(?ms)(?:[^<&\s]+)`, 0)),
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:[^<&\S]+)`, 0)),
				synRule(synTok(TokenNameEntity), synNoNext, synSegAny(`(?ms)(?:&\S*?;)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?ms)(?:<!\[CDATA\[.*?\]\]>)`, 0)),
				synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?ms)(?:<!--.*?-->)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?ms)(?:<\?.*?\?>)`, 0)),
				synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?ms)(?:<![^>]*>)`, 0)),
				synRule(synTok(TokenNameTag), synPushList(`tag`), synSegAny(`(?ms)(?:<\s*[\w:.-]+)`, 0)),
				synRule(synTok(TokenNameTag), synNoNext, synSegAny(`(?ms)(?:<\s*/\s*[\w:.-]+\s*>)`, 0)),
			},
			`tag`: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
				synRule(synTok(TokenNameAttribute), synPushList(`attr`), synSegAny(`(?ms)(?:[\w.:-]+\s*=)`, 0)),
				synRule(synTok(TokenNameTag), synPop(1), synSegAny(`(?ms)(?:/?\s*>)`, 0)),
			},
			`attr`: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?ms)(?:\s+)`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:".*?")`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:'.*?')`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?ms)(?:[^\s>]+)`, 0)),
			},
		},
	}
}

func synLexerSpecINI() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `INI`,
		Aliases:   []string{`ini`, `cfg`, `dosini`},
		Filenames: []string{`*.ini`, `*.cfg`, `*.inf`, `.editorconfig`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
				synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:[;#].*)`, 0)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\[.*?\])([ \t]*)$)`, 2)),
				synRule(synBy(synTok(TokenNameAttribute), synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace), synTok(TokenString)), synPushList(`quoted_value`), synSegAny(`(?m)(?:(.*?)([ \t]*)([=:])([ \t]*)(["']))`, 5)),
				synRule(synBy(synTok(TokenNameAttribute), synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace), synTok(TokenString), synTok(TokenText), synTok(TokenWhitespace)), synPushList(`value`), synSegAny(`(?m)(?:(.*?)([ \t]*)([=:])([ \t]*)([^;#\n]*)(\\)(\s+))`, 7)),
				synRule(synBy(synTok(TokenNameAttribute), synTok(TokenWhitespace), synTok(TokenOperator), synTok(TokenWhitespace), synTok(TokenString)), synNoNext, synSegAny(`(?m)(?:(.*?)([ \t]*)([=:])([ \t]*)([^ ;#\n]*(?: +[^ ;#\n]+)*))`, 5)),
				synRule(synTok(TokenNameAttribute), synNoNext, synSegAny(`(?m)(?:(.+?)$)`, 1)),
			},
			`quoted_value`: {
				synRule(synBy(synTok(TokenString), synTok(TokenString), synTok(TokenWhitespace)), synPop(1), synSegAny(`(?m)(?:([^"'\n]*)(["'])(\s*))`, 3)),
				synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:[;#].*)`, 0)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?m)(?:$)`, 0)),
			},
			`value`: {
				synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
				synRule(synBy(synTok(TokenWhitespace), synTok(TokenString), synTok(TokenText), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(\s*)(.*)(\\)([ \t]*))`, 4)),
				synRule(synTok(TokenString), synPop(1), synSegAny(`(?m)(?:.*$)`, 0)),
			},
		},
	}
}

func synLexerSpecDiff() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Diff`,
		Aliases:   []string{synAliasDiff, `udiff`},
		Filenames: []string{`*.diff`, `*.patch`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synBy(synTok(TokenWhitespace), synTok(TokenText), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:( )(.*)(\n))`, 3)),
				synRule(synBy(synTok(TokenGenericStrong), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(!.*|---)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericDeleted), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:((?:< |-).*)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericInserted), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:((?:> |\+).*)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericSubheading), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(@.*|\d(?:,\d+)?(?:a|c|d)\d+(?:,\d+)?)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericHeading), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:((?:[Ii]ndex|diff).*)(\n))`, 2)),
				synRule(synBy(synTok(TokenGenericHeading), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(=.*)(\n))`, 2)),
				synRule(synBy(synTok(TokenText), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?m)(?:(.*)(\n))`, 2)),
			},
		},
	}
}

func synLexerSpecDocker() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Docker`,
		Aliases:   []string{synAliasDocker, `dockerfile`},
		Filenames: []string{`Dockerfile`, `*.docker`},
		States: map[string][]synRuleSpec{
			synStateRoot: {
				synRule(synTok(TokenComment), synNoNext, synSegAny(`(?mi)(?:#.*)`, 0)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenString), synTok(TokenWhitespace), synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenString)), synNoNext, synSegAny(`(?mi)(?:(FROM)([ \t]*)(\S*)([ \t]*)(?:(AS)([ \t]*)(\S*))?)`, 7)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synUse(synAliasBash)), synNoNext, synSegAny(`(?mi)(?:(ONBUILD)(\s+)((?:\s*\\?\s*)))`, 3)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synUse(synAliasBash)), synNoNext, synSegAny(`(?mi)(?:(HEALTHCHECK)(\s+)(((?:\s*\\?\s*)--\w+=\w+(?:\s*\\?\s*))*))`, 4)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synUse(synAliasBash), synUse(synAliasJSON)), synNoNext, synSegAny(`(?mi)(?:(VOLUME|ENTRYPOINT|CMD|SHELL)(\s+)((?:\s*\\?\s*))(\[.*?\]))`, 4)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synUse(synAliasBash)), synNoNext, synSegAny(`(?mi)(?:(LABEL|ENV|ARG)(\s+)(((?:\s*\\?\s*)\w+=\w+(?:\s*\\?\s*))*))`, 4)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace), synTok(TokenString)), synNoNext, synSegAny(`(?mi)(?:((?:MAINTAINER|EXPOSE|WORKDIR|USER|STOPSIGNAL)|VOLUME)\b(\s+)(.*))`, 3)),
				synRule(synBy(synTok(TokenKeyword), synTok(TokenWhitespace)), synNoNext, synSegAny(`(?mi)(?:((?:RUN|CMD|ENTRYPOINT|ENV|ARG|LABEL|ADD|COPY))(\s+))`, 2)),
				synRule(synUse(synAliasBash), synNoNext, synSegAny(`(?mi)(?:(.*\\\n)*.+)`, 1)),
			},
		},
	}
}

func synLexerSpecPowerShell() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `PowerShell`,
		Aliases:   []string{synAliasPowerShell, `pwsh`, `posh`, `ps1`, `psm1`},
		Filenames: []string{`*.ps1`, `*.psm1`},
		States: synMergeStateMaps(
			synLexerSpecPowerShellPart1(),
			synLexerSpecPowerShellPart2(),
		),
	}
}

func synLexerSpecPowerShellPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenPunctuation), synPushList(`child`), synSegAny(`(?mis)(?:\()`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?mis)(?:\s+)`, 0)),
			synRule(synBy(synTok(TokenComment), synTok(TokenStringDoc), synTok(TokenComment)), synNoNext, synSegAnchored(`(?mis)(?:(\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, `(?mis)(?:(\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, `(?mis)(?:[^\x00-\x{10FFFF}](\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, 3)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?mis)(?:#[^\n]*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPushList(`multline`), synSegAny(`(?mis)(?:(&lt;|<)#)`, 1)),
			synRule(synTok(TokenStringHeredoc), synPushList(`heredoc-double`), synSegAny(`(?mis)(?:@"\n)`, 0)),
			synRule(synTok(TokenStringHeredoc), synNoNext, synSegAny(`(?mis)(?:@'\n.*?\n'@)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny("(?mis)(?:`[\\'\"$@-])", 0)),
			synRule(synTok(TokenStringDouble), synPushList(synStateString), synSegAny(`(?mis)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?mis)(?:'([^']|'')*')`, 1)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?mis)(?:(\$|@@|@)((global|script|private|env):)?\w+)`, 3)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?mis)(?:(while|validateset|validaterange|validatepattern|validatelength|validatecount|until|trap|switch|return|ref|process|param|parameter|in|if|global:|local:|function|foreach|for|finally|filter|end|elseif|else|dynamicparam|do|default|continue|cmdletbinding|break|begin|alias|\?|%|#script|#private|#local|#global|mandatory|parametersetname|position|valuefrompipeline|valuefrompipelinebypropertyname|valuefromremainingarguments|helpmessage|try|catch|throw)\b)`, 1)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?mis)(?:-(and|as|band|bnot|bor|bxor|casesensitive|ccontains|ceq|cge|cgt|cle|clike|clt|cmatch|cne|cnotcontains|cnotlike|cnotmatch|contains|creplace|eq|exact|f|file|ge|gt|icontains|ieq|ige|igt|ile|ilike|ilt|imatch|ine|inotcontains|inotlike|inotmatch|ireplace|is|isnot|le|like|lt|match|ne|not|notcontains|notlike|notmatch|or|regex|replace|wildcard)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?mis)(?:(write|where|watch|wait|use|update|unregister|unpublish|unprotect|unlock|uninstall|undo|unblock|trace|test|tee|take|sync|switch|suspend|submit|stop|step|start|split|sort|skip|show|set|send|select|search|scroll|save|revoke|resume|restore|restart|resolve|resize|reset|request|repair|rename|remove|register|redo|receive|read|push|publish|protect|pop|ping|out|optimize|open|new|move|mount|merge|measure|lock|limit|join|invoke|install|initialize|import|hide|group|grant|get|format|foreach|find|export|expand|exit|enter|enable|edit|dismount|disconnect|disable|deny|debug|cxnew|copy|convertto|convertfrom|convert|connect|confirm|compress|complete|compare|close|clear|checkpoint|block|backup|assert|approve|aggregate|add)-[a-z_]\w*\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?mis)(?:(ac|asnp|cat|cd|cfs|chdir|clc|clear|clhy|cli|clp|cls|clv|cnsn|compare|copy|cp|cpi|cpp|curl|cvpa|dbp|del|diff|dir|dnsn|ebp|echo|epal|epcsv|epsn|erase|etsn|exsn|fc|fhx|fl|foreach|ft|fw|gal|gbp|gc|gci|gcm|gcs|gdr|ghy|gi|gjb|gl|gm|gmo|gp|gps|gpv|group|gsn|gsnp|gsv|gu|gv|gwmi|h|history|icm|iex|ihy|ii|ipal|ipcsv|ipmo|ipsn|irm|ise|iwmi|iwr|kill|lp|ls|man|md|measure|mi|mount|move|mp|mv|nal|ndr|ni|nmo|npssc|nsn|nv|ogv|oh|popd|ps|pushd|pwd|r|rbp|rcjb|rcsn|rd|rdr|ren|ri|rjb|rm|rmdir|rmo|rni|rnp|rp|rsn|rsnp|rujb|rv|rvpa|rwmi|sajb|sal|saps|sasv|sbp|sc|select|set|shcm|si|sl|sleep|sls|sort|sp|spjb|spps|spsv|start|sujb|sv|swmi|tee|trcm|type|wget|where|wjb|write)\s)`, 1)),
			synRule(synTok(TokenNameConstant), synNoNext, synSegAny("(?mis)(?:\\[[a-z_\\[][\\w. `,\\[\\]]*\\])", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?mis)(?:-[a-z_]\w*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?mis)(?:\w+)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny("(?mis)(?:[.,;:@{}\\[\\]$()=+*/\\\\&%!~?^`|<>-])", 0)),
		},
		`child`: {
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?mis)(?:\))`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`child`), synSegAny(`(?mis)(?:\()`, 0)),
			synRule(synTok(TokenText), synNoNext, synSegAny(`(?mis)(?:\s+)`, 0)),
			synRule(synBy(synTok(TokenComment), synTok(TokenStringDoc), synTok(TokenComment)), synNoNext, synSegAnchored(`(?mis)(?:(\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, `(?mis)(?:(\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, `(?mis)(?:[^\x00-\x{10FFFF}](\s*#[#\s]*)(\.(?:component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))([^\n]*$))`, 3)),
			synRule(synTok(TokenComment), synNoNext, synSegAny(`(?mis)(?:#[^\n]*?$)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPushList(`multline`), synSegAny(`(?mis)(?:(&lt;|<)#)`, 1)),
			synRule(synTok(TokenStringHeredoc), synPushList(`heredoc-double`), synSegAny(`(?mis)(?:@"\n)`, 0)),
			synRule(synTok(TokenStringHeredoc), synNoNext, synSegAny(`(?mis)(?:@'\n.*?\n'@)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny("(?mis)(?:`[\\'\"$@-])", 0)),
			synRule(synTok(TokenStringDouble), synPushList(synStateString), synSegAny(`(?mis)(?:")`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?mis)(?:'([^']|'')*')`, 1)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?mis)(?:(\$|@@|@)((global|script|private|env):)?\w+)`, 3)),
			synRule(synTok(TokenKeyword), synNoNext, synSegAny(`(?mis)(?:(while|validateset|validaterange|validatepattern|validatelength|validatecount|until|trap|switch|return|ref|process|param|parameter|in|if|global:|local:|function|foreach|for|finally|filter|end|elseif|else|dynamicparam|do|default|continue|cmdletbinding|break|begin|alias|\?|%|#script|#private|#local|#global|mandatory|parametersetname|position|valuefrompipeline|valuefrompipelinebypropertyname|valuefromremainingarguments|helpmessage|try|catch|throw)\b)`, 1)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?mis)(?:-(and|as|band|bnot|bor|bxor|casesensitive|ccontains|ceq|cge|cgt|cle|clike|clt|cmatch|cne|cnotcontains|cnotlike|cnotmatch|contains|creplace|eq|exact|f|file|ge|gt|icontains|ieq|ige|igt|ile|ilike|ilt|imatch|ine|inotcontains|inotlike|inotmatch|ireplace|is|isnot|le|like|lt|match|ne|not|notcontains|notlike|notmatch|or|regex|replace|wildcard)\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?mis)(?:(write|where|watch|wait|use|update|unregister|unpublish|unprotect|unlock|uninstall|undo|unblock|trace|test|tee|take|sync|switch|suspend|submit|stop|step|start|split|sort|skip|show|set|send|select|search|scroll|save|revoke|resume|restore|restart|resolve|resize|reset|request|repair|rename|remove|register|redo|receive|read|push|publish|protect|pop|ping|out|optimize|open|new|move|mount|merge|measure|lock|limit|join|invoke|install|initialize|import|hide|group|grant|get|format|foreach|find|export|expand|exit|enter|enable|edit|dismount|disconnect|disable|deny|debug|cxnew|copy|convertto|convertfrom|convert|connect|confirm|compress|complete|compare|close|clear|checkpoint|block|backup|assert|approve|aggregate|add)-[a-z_]\w*\b)`, 1)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?mis)(?:(ac|asnp|cat|cd|cfs|chdir|clc|clear|clhy|cli|clp|cls|clv|cnsn|compare|copy|cp|cpi|cpp|curl|cvpa|dbp|del|diff|dir|dnsn|ebp|echo|epal|epcsv|epsn|erase|etsn|exsn|fc|fhx|fl|foreach|ft|fw|gal|gbp|gc|gci|gcm|gcs|gdr|ghy|gi|gjb|gl|gm|gmo|gp|gps|gpv|group|gsn|gsnp|gsv|gu|gv|gwmi|h|history|icm|iex|ihy|ii|ipal|ipcsv|ipmo|ipsn|irm|ise|iwmi|iwr|kill|lp|ls|man|md|measure|mi|mount|move|mp|mv|nal|ndr|ni|nmo|npssc|nsn|nv|ogv|oh|popd|ps|pushd|pwd|r|rbp|rcjb|rcsn|rd|rdr|ren|ri|rjb|rm|rmdir|rmo|rni|rnp|rp|rsn|rsnp|rujb|rv|rvpa|rwmi|sajb|sal|saps|sasv|sbp|sc|select|set|shcm|si|sl|sleep|sls|sort|sp|spjb|spps|spsv|start|sujb|sv|swmi|tee|trcm|type|wget|where|wjb|write)\s)`, 1)),
			synRule(synTok(TokenNameConstant), synNoNext, synSegAny("(?mis)(?:\\[[a-z_\\[][\\w. `,\\[\\]]*\\])", 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?mis)(?:-[a-z_]\w*)`, 0)),
			synRule(synTok(TokenName), synNoNext, synSegAny(`(?mis)(?:\w+)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny("(?mis)(?:[.,;:@{}\\[\\]$()=+*/\\\\&%!~?^`|<>-])", 0)),
		},
	}
}

func synLexerSpecPowerShellPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`multline`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mis)(?:[^#&.]+)`, 0)),
			synRule(synTok(TokenCommentMultiline), synPop(1), synSegAny(`(?mis)(?:#(>|&gt;))`, 1)),
			synRule(synTok(TokenStringDoc), synNoNext, synSegAny(`(?mis)(?:\.(component|description|example|externalhelp|forwardhelpcategory|forwardhelptargetname|functionality|inputs|link|notes|outputs|parameter|remotehelprunspace|role|synopsis))`, 1)),
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegAny(`(?mis)(?:[#&.])`, 0)),
		},
		synStateString: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny("(?mis)(?:`[0abfnrtv'\\\"$`])", 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny("(?mis)(?:[^$`\"]+)", 0)),
			synRule(synTok(TokenPunctuation), synPushList(`child`), synSegAny(`(?mis)(?:\$\()`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?mis)(?:"")`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny("(?mis)(?:[`$])", 0)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?mis)(?:")`, 0)),
		},
		`heredoc-double`: {
			synRule(synTok(TokenStringHeredoc), synPop(1), synSegAny(`(?mis)(?:\n"@)`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`child`), synSegAny(`(?mis)(?:\$\()`, 0)),
			synRule(synTok(TokenStringHeredoc), synNoNext, synSegAny(`(?mis)(?:[^@\n]+"])`, 0)),
			synRule(synTok(TokenStringHeredoc), synNoNext, synSegAny(`(?mis)(?:.)`, 0)),
		},
	}
}

func synLexerSpecLua() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `Lua`,
		Aliases:   []string{`lua`},
		Filenames: []string{`*.lua`, `*.wlua`},
		States: synMergeStateMaps(
			synLexerSpecLuaPart1(),
			synLexerSpecLuaPart2(),
			synLexerSpecLuaPart3(),
		),
	}
}

func synLexerSpecLuaPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenCommentPreproc), synNoNext, synSegAny(`(?m)(?:#!.*)`, 0)),
			synRule(synNoAction, synPushList(`base`)),
		},
		`ws`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
		},
		`base`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNumberHex), synNoNext, synSegAny(`(?mi)(?:(?i)0x[\da-f]*(\.[\da-f]*)?(p[+-]?\d+)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?mi)(?:(?i)(\d*\.\d+|\d+\.\d*)(e[+-]?\d+)?)`, 2)),
			synRule(synTok(TokenNumberFloat), synNoNext, synSegAny(`(?mi)(?:(?i)\d+e[+-]?\d+)`, 0)),
			synRule(synTok(TokenNumberInteger), synNoNext, synSegAny(`(?m)(?:\d+)`, 0)),
			synRule(synTok(TokenString), synNoNext, synSegLuaLongStringSpec()),
			synRule(synTok(TokenPunctuation), synPushList(`label`), synSegAny(`(?m)(?:::)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:\.{3})`, 0)),
			synRule(synTok(TokenOperator), synNoNext, synSegAny(`(?m)(?:[+\-*%^&|#]|//?|>>|<<|\.\.|[=~<>]=?)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[\[\]{}().,:;]+)`, 0)),
			synRule(synTok(TokenOperatorWord), synNoNext, synSegAny(`(?m)(?:(and|or|not)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synNoNext, synSegAny(`(?m)(?:(break|do|e(?:lse(?:(?:if)?)|nd)|for|i(?:[fn])|re(?:peat|turn)|then|until|while)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synPushList(`goto`), synSegAny(`(?m)(?:goto\b)`, 0)),
			synRule(synTok(TokenKeywordDeclaration), synNoNext, synSegAny(`(?m)(?:local\b)`, 0)),
			synRule(synTok(TokenKeywordConstant), synNoNext, synSegAny(`(?m)(?:(true|false|nil)\b)`, 1)),
			synRule(synTok(TokenKeywordReserved), synPushList(`funcname`), synSegAny(`(?m)(?:function\b)`, 0)),
			synRule(synTok(TokenNameBuiltin), synNoNext, synSegAny(`(?m)(?:(_(?:G|VERSION)|assert|bit32\.(?:arshift|b(?:and|not|or|test|xor)|extract|l(?:rotate|shift)|r(?:eplace|rotate|shift))|co(?:llectgarbage|routine\.(?:c(?:(?:los|reat)e)|isyieldable|r(?:esume|unning)|status|wrap|yield))|d(?:ebug\.(?:debug|get(?:hook|info|local|metatable|registry|u(?:(?:p|ser)value))|set(?:hook|local|(?:metatabl|u(?:(?:p|ser)valu))e)|traceback|upvalue(?:id|join))|ofile)|error|getmetatable|i(?:o\.(?:close|flush|input|lines|o(?:pen|utput)|popen|read|std(?:err|in|out)|(?:t(?:mpfil|yp)|writ)e)|pairs)|load(?:(?:file)?)|math\.(?:a(?:bs|cos|sin|tan(?:(?:2)?))|c(?:eil|os(?:(?:h)?))|deg|exp|f(?:loor|mod|rexp)|huge|l(?:dexp|og)|m(?:ax(?:(?:integer)?)|in(?:(?:integer)?)|odf)|p(?:i|ow)|ra(?:d|ndom(?:(?:seed)?))|s(?:in(?:(?:h)?)|qrt)|t(?:an(?:(?:h)?)|ointeger|ype)|ult)|next|os\.(?:clock|d(?:(?:at|ifftim)e)|ex(?:ecute|it)|getenv|(?:re(?:mov|nam)|setlocal|t(?:(?:i|mpna)m))e)|p(?:a(?:ckage\.(?:c(?:onfig|path)|load(?:ed|lib)|p(?:ath|reload)|search(?:ers|path))|irs)|call|rint)|r(?:aw(?:equal|get|len|set)|equire)|s(?:e(?:lect|tmetatable)|tring\.(?:byte|char|dump|f(?:ind|ormat)|g(?:match|sub)|l(?:en|ower)|match|pack(?:(?:size)?)|re(?:p|verse)|sub|u(?:npack|pper)))|t(?:able\.(?:concat|insert|move|pack|remove|sort|unpack)|o(?:number|string)|ype)|utf8\.(?:c(?:har(?:(?:pattern)?)|ode(?:point|s))|len|offset)|warn|xpcall)\b)`, 1)),
			synRule(synTok(TokenNameFunction), synNoNext, synSegAny(`(?m)(?:[A-Za-z_]\w*)`, 0), synSegLookahead(true, `(?m)(?:\s*\()`)),
			synRule(synTok(TokenNameVariable), synPushList(`varname`), synSegAny(`(?m)(?:[A-Za-z_]\w*)`, 0), synSegLookahead(true, `(?m)(?:\s*[.:])`)),
			synRule(synTok(TokenNameVariable), synPushList(`varname`), synSegAny(`(?m)(?:[A-Za-z_]\w*)`, 0), synSegLookahead(true, `(?m)(?:\s*<.+?>)`)),
			synRule(synTok(TokenNameVariable), synNoNext, synSegAny(`(?m)(?:[A-Za-z_]\w*)`, 0)),
			synRule(synTok(TokenStringSingle), synPushList(`_tmp_0`), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringDouble), synPushList(`_tmp_1`), synSegAny(`(?m)(?:")`, 0)),
		},
		`stringescape`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([abfnrtv\\"\']|[\r\n]{1,2}|z\s*|x[0-9a-fA-F]{2}|\d{1,3}|u\{[0-9a-fA-F]+\}))`, 1)),
		},
		`sqs`: {
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\']+)`, 0)),
		},
	}
}

func synLexerSpecLuaPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`_tmp_0`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([abfnrtv\\"\']|[\r\n]{1,2}|z\s*|x[0-9a-fA-F]{2}|\d{1,3}|u\{[0-9a-fA-F]+\}))`, 1)),
			synRule(synTok(TokenStringSingle), synPop(1), synSegAny(`(?m)(?:')`, 0)),
			synRule(synTok(TokenStringSingle), synNoNext, synSegAny(`(?m)(?:[^\\']+)`, 0)),
		},
		`dqs`: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\"]+)`, 0)),
		},
		`_tmp_1`: {
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?m)(?:\\([abfnrtv\\"\']|[\r\n]{1,2}|z\s*|x[0-9a-fA-F]{2}|\d{1,3}|u\{[0-9a-fA-F]+\}))`, 1)),
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?m)(?:")`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?m)(?:[^\\"]+)`, 0)),
		},
		`varname`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenOperator), synPop(1), synSegAny(`(?m)(?:\.\.)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[.:])`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`attribute`), synSegAny(`(?m)(?:<)`, 0)),
			synRule(synTok(TokenNameProperty), synNoNext, synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0), synSegLookahead(true, `(?m)(?:\s*[.:])`)),
			synRule(synTok(TokenNameFunction), synPop(1), synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0), synSegLookahead(true, `(?m)(?:\s*\()`)),
			synRule(synTok(TokenNameProperty), synPop(1), synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0)),
		},
		`funcname`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenPunctuation), synNoNext, synSegAny(`(?m)(?:[.:])`, 0)),
			synRule(synTok(TokenNameClass), synNoNext, synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0), synSegLookahead(true, `(?m)(?:\s*[.:])`)),
			synRule(synTok(TokenNameFunction), synPop(1), synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:\()`, 0)),
		},
		`goto`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenNameLabel), synPop(1), synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0)),
		},
	}
}

func synLexerSpecLuaPart3() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`label`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?m)(?:::)`, 0)),
			synRule(synTok(TokenNameLabel), synNoNext, synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0)),
		},
		`attribute`: {
			synRule(synTok(TokenCommentMultiline), synNoNext, synSegLuaLongCommentSpec()),
			synRule(synTok(TokenCommentSingle), synNoNext, synSegAny(`(?m)(?:(?:--.*$))`, 0)),
			synRule(synTok(TokenWhitespace), synNoNext, synSegAny(`(?m)(?:\s+)`, 0)),
			synRule(synTok(TokenPunctuation), synPop(2), synSegAny(`(?m)(?:>)`, 0)),
			synRule(synTok(TokenNameAttribute), synNoNext, synSegAny(`(?m)(?:(?:[^\W\d]\w*))`, 0)),
		},
	}
}

func synLexerSpecPHP() *syntaxLexerSpec {
	return &syntaxLexerSpec{
		Name:      `PHP`,
		Aliases:   []string{`php`, `php3`, `php4`, `php5`},
		Filenames: []string{`*.php`, `*.php[345]`, synGlobInc},
		States: synMergeStateMaps(
			synLexerSpecPHPPart1(),
			synLexerSpecPHPPart2(),
		),
	}
}

func synLexerSpecPHPPart1() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		synStateRoot: {
			synRule(synTok(TokenCommentPreproc), synPushList(`php`), synSegAny(`(?mis)(?:<\?(php)?)`, 1)),
			synRule(synTok(TokenOther), synNoNext, synSegAny(`(?mis)(?:[^<]+)`, 0)),
			synRule(synTok(TokenOther), synNoNext, synSegAny(`(?mis)(?:<)`, 0)),
		},
		`php`: append([]synRuleSpec{
			synRule(synTok(TokenCommentPreproc), synPop(1), synSegAny(`(?mis)(?:\?>)`, 0)),
			synRule(synBy(synTok(TokenString), synTok(TokenString), synTok(TokenStringDelimiter), synTok(TokenString), synTok(TokenStringDelimiter), synTok(TokenPunctuation), synTok(TokenText)), synNoNext, synSegPHPHeredocSpec()),
		}, synPHPCommonStateRules...),
		`magicconstants`: {
			synRule(synTok(TokenNameConstant), synNoNext, synSegAny(`(?mis)(?:(__(?:(?:CLASS|DIR|F(?:ILE|UNCTION)|LINE|METHOD|NAMESPACE|PROPERTY|TRAIT)__))\b)`, 1)),
		},
		`variablevariable`: append([]synRuleSpec{
			synRule(synTok(TokenNameVariable), synPop(1), synSegAny(`(?mis)(?:\})`, 0)),
			synRule(synTok(TokenCommentPreproc), synPop(1), synSegAny(`(?mis)(?:\?>)`, 0)),
		}, synPHPCommonStateRules...),
		`magicfuncs`: {
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?mis)(?:(__(?:c(?:all(?:(?:Static)?)|lone|onstruct)|de(?:bugInfo|struct)|get|i(?:nvoke|sset)|s(?:et(?:(?:_state)?)|leep)|toString|unset|wakeup))\b)`, 1)),
		},
		`classname`: {
			synRule(synTok(TokenNameClass), synPop(1), synSegAny(`(?mis)(?:(?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*)`, 0)),
		},
		`functionname`: {
			synRule(synTok(TokenNameFunctionMagic), synNoNext, synSegAny(`(?mis)(?:(__(?:c(?:all(?:(?:Static)?)|lone|onstruct)|de(?:bugInfo|struct)|get|i(?:nvoke|sset)|s(?:et(?:(?:_state)?)|leep)|toString|unset|wakeup))\b)`, 1)),
			synRule(synTok(TokenNameFunction), synPop(1), synSegAny(`(?mis)(?:(?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*)`, 0)),
			synRule(synNoAction, synPop(1)),
		},
		synStateString: {
			synRule(synTok(TokenStringDouble), synPop(1), synSegAny(`(?mis)(?:")`, 0)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?mis)(?:[^{$"\\]+)`, 0)),
			synRule(synTok(TokenStringEscape), synNoNext, synSegAny(`(?mis)(?:\\([nrt"$\\]|[0-7]{1,3}|x[0-9a-f]{1,2}))`, 1)),
			synRule(synTok(TokenStringInterpol), synNoNext, synSegAny(`(?mis)(?:\$(?:[_a-z]|[^\x00-\x7f])(?:\w|[^\x00-\x7f])*(\[\S+?\]|->(?:[_a-z]|[^\x00-\x7f])(?:\w|[^\x00-\x7f])*)?)`, 1)),
			synRule(synBy(synTok(TokenStringInterpol), synUseSelfStack(synStateRoot, `php`), synTok(TokenStringInterpol)), synNoNext, synSegAny(`(?mis)(?:(\{\$\{)(.*?)(\}\}))`, 3)),
			synRule(synBy(synTok(TokenStringInterpol), synUseSelfStack(synStateRoot, `php`), synTok(TokenStringInterpol)), synNoNext, synSegAny(`(?mis)(?:(\{)(\$.*?)(\}))`, 3)),
			synRule(synBy(synTok(TokenStringInterpol), synTok(TokenNameVariable), synTok(TokenStringInterpol)), synNoNext, synSegAny(`(?mis)(?:(\$\{)(\S+)(\}))`, 3)),
			synRule(synTok(TokenStringDouble), synNoNext, synSegAny(`(?mis)(?:[${\\])`, 0)),
		},
		`attribute`: append([]synRuleSpec{
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?mis)(?:\])`, 0)),
			synRule(synTok(TokenPunctuation), synPushList(`attributeparams`), synSegAny(`(?mis)(?:\()`, 0)),
			synRule(synTok(TokenNameDecorator), synNoNext, synSegAny(`(?mis)(?:(?:[\\_a-z]|[^\x00-\x7f])(?:[\\\w]|[^\x00-\x7f])*)`, 0)),
			synRule(synTok(TokenCommentPreproc), synPop(1), synSegAny(`(?mis)(?:\?>)`, 0)),
		}, synPHPCommonStateRules...),
	}
}

func synLexerSpecPHPPart2() map[string][]synRuleSpec {
	return map[string][]synRuleSpec{
		`attributeparams`: append([]synRuleSpec{
			synRule(synTok(TokenPunctuation), synPop(1), synSegAny(`(?mis)(?:\))`, 0)),
			synRule(synTok(TokenCommentPreproc), synPop(1), synSegAny(`(?mis)(?:\?>)`, 0)),
		}, synPHPCommonStateRules...),
	}
}

// synStandardTokenPaths lists all Pygments standard token types.
// synPHPBuiltinFunctionNames is the space separated set of PHP builtin function names
// recognised by the PHP lexer (Pygments funcnamehighlighting, excluding the unknown module).
const synPHPBuiltinFunctionNames = `__autoload __halt_compiler abs acos acosh addcslashes addslashes apache_child_terminate apache_get_modules apache_get_version apache_getenv apache_lookup_uri apache_note apache_request_headers apache_response_headers apache_setenv apcu_add apcu_cache_info apcu_cas apcu_clear_cache apcu_dec apcu_delete apcu_enabled apcu_entry apcu_exists apcu_fetch apcu_inc apcu_key_info apcu_sma_info apcu_store array array_change_key_case array_chunk array_column array_combine array_count_values array_diff array_diff_assoc array_diff_key array_diff_uassoc array_diff_ukey array_fill array_fill_keys array_filter array_flip array_intersect array_intersect_assoc array_intersect_key array_intersect_uassoc array_intersect_ukey array_is_list array_key_exists array_key_first array_key_last array_keys array_map array_merge array_merge_recursive array_multisort array_pad array_pop array_product array_push array_rand array_reduce array_replace array_replace_recursive array_reverse array_search array_shift array_slice array_splice array_sum array_udiff array_udiff_assoc array_udiff_uassoc array_uintersect array_uintersect_assoc array_uintersect_uassoc array_unique array_unshift array_values array_walk array_walk_recursive arsort asin asinh asort assert assert_options atan atan2 atanh base64_decode base64_encode base_convert basename bcadd bccomp bcdiv bcmod bcmul bcpow bcpowmod bcscale bcsqrt bcsub bin2hex bind_textdomain_codeset bindec bindtextdomain boolval bzclose bzcompress bzdecompress bzerrno bzerror bzerrstr bzflush bzopen bzread bzwrite cal_days_in_month cal_from_jd cal_info cal_to_jd call_user_func call_user_func_array ceil chdir checkdate checkdnsrr chgrp chmod chop chown chr chroot chunk_split class_alias class_exists class_implements class_parents class_uses clearstatcache cli_get_process_title cli_set_process_title closedir closelog com_create_guid com_event_sink com_get_active_object com_load_typelib com_message_pump com_print_typeinfo compact connection_aborted connection_status constant convert_cyr_string convert_uudecode convert_uuencode copy cos cosh count count_chars crc32 create_function crypt ctype_alnum ctype_alpha ctype_cntrl ctype_digit ctype_graph ctype_lower ctype_print ctype_punct ctype_space ctype_upper ctype_xdigit cubrid_bind cubrid_close_prepare cubrid_close_request cubrid_col_get cubrid_col_size cubrid_column_names cubrid_column_types cubrid_commit cubrid_connect cubrid_connect_with_url cubrid_current_oid cubrid_disconnect cubrid_drop cubrid_error_code cubrid_error_code_facility cubrid_error_msg cubrid_execute cubrid_fetch cubrid_free_result cubrid_get cubrid_get_autocommit cubrid_get_charset cubrid_get_class_name cubrid_get_client_info cubrid_get_db_parameter cubrid_get_query_timeout cubrid_get_server_info cubrid_insert_id cubrid_is_instance cubrid_lob2_bind cubrid_lob2_close cubrid_lob2_export cubrid_lob2_import cubrid_lob2_new cubrid_lob2_read cubrid_lob2_seek cubrid_lob2_seek64 cubrid_lob2_size cubrid_lob2_size64 cubrid_lob2_tell cubrid_lob2_tell64 cubrid_lob2_write cubrid_lob_close cubrid_lob_export cubrid_lob_get cubrid_lob_send cubrid_lob_size cubrid_lock_read cubrid_lock_write cubrid_move_cursor cubrid_next_result cubrid_num_cols cubrid_num_rows cubrid_pconnect cubrid_pconnect_with_url cubrid_prepare cubrid_put cubrid_rollback cubrid_schema cubrid_seq_drop cubrid_seq_insert cubrid_seq_put cubrid_set_add cubrid_set_autocommit cubrid_set_db_parameter cubrid_set_drop cubrid_set_query_timeout cubrid_version curl_close curl_copy_handle curl_errno curl_error curl_escape curl_exec curl_file_create curl_getinfo curl_init curl_multi_add_handle curl_multi_close curl_multi_errno curl_multi_exec curl_multi_getcontent curl_multi_info_read curl_multi_init curl_multi_remove_handle curl_multi_select curl_multi_setopt curl_multi_strerror curl_pause curl_reset curl_setopt curl_setopt_array curl_share_close curl_share_errno curl_share_init curl_share_setopt curl_share_strerror curl_strerror curl_unescape curl_version current date date_add date_create date_create_from_format date_create_immutable date_create_immutable_from_format date_date_set date_default_timezone_get date_default_timezone_set date_diff date_format date_get_last_errors date_interval_create_from_date_string date_interval_format date_isodate_set date_modify date_offset_get date_parse date_parse_from_format date_sub date_sun_info date_sunrise date_sunset date_time_set date_timestamp_get date_timestamp_set date_timezone_get date_timezone_set db2_autocommit db2_bind_param db2_client_info db2_close db2_column_privileges db2_columns db2_commit db2_conn_error db2_conn_errormsg db2_connect db2_cursor_type db2_escape_string db2_exec db2_execute db2_fetch_array db2_fetch_assoc db2_fetch_both db2_fetch_object db2_fetch_row db2_field_display_size db2_field_name db2_field_num db2_field_precision db2_field_scale db2_field_type db2_field_width db2_foreign_keys db2_free_result db2_free_stmt db2_get_option db2_last_insert_id db2_lob_read db2_next_result db2_num_fields db2_num_rows db2_pclose db2_pconnect db2_prepare db2_primary_keys db2_procedure_columns db2_procedures db2_result db2_rollback db2_server_info db2_set_option db2_special_columns db2_statistics db2_stmt_error db2_stmt_errormsg db2_table_privileges db2_tables dba_close dba_delete dba_exists dba_fetch dba_firstkey dba_handlers dba_insert dba_key_split dba_list dba_nextkey dba_open dba_optimize dba_popen dba_replace dba_sync dbase_add_record dbase_close dbase_create dbase_delete_record dbase_get_header_info dbase_get_record dbase_get_record_with_names dbase_numfields dbase_numrecords dbase_open dbase_pack dbase_replace_record dcgettext dcngettext debug_backtrace debug_print_backtrace debug_zval_dump decbin dechex decoct define defined deflate_add deflate_init deg2rad dgettext die dio_close dio_fcntl dio_open dio_read dio_seek dio_stat dio_tcsetattr dio_truncate dio_write dir dirname disk_free_space disk_total_space diskfreespace dl dngettext dns_check_record dns_get_mx dns_get_record dom_import_simplexml doubleval each easter_date easter_days echo eio_busy eio_cancel eio_chmod eio_chown eio_close eio_custom eio_dup2 eio_event_loop eio_fallocate eio_fchmod eio_fchown eio_fdatasync eio_fstat eio_fstatvfs eio_fsync eio_ftruncate eio_futime eio_get_event_stream eio_get_last_error eio_grp eio_grp_add eio_grp_cancel eio_grp_limit eio_init eio_link eio_lstat eio_mkdir eio_mknod eio_nop eio_npending eio_nready eio_nreqs eio_nthreads eio_open eio_poll eio_read eio_readahead eio_readdir eio_readlink eio_realpath eio_rename eio_rmdir eio_seek eio_sendfile eio_set_max_idle eio_set_max_parallel eio_set_max_poll_reqs eio_set_max_poll_time eio_set_min_parallel eio_stat eio_statvfs eio_symlink eio_sync eio_sync_file_range eio_syncfs eio_truncate eio_unlink eio_utime eio_write empty enchant_broker_describe enchant_broker_dict_exists enchant_broker_free enchant_broker_free_dict enchant_broker_get_dict_path enchant_broker_get_error enchant_broker_init enchant_broker_list_dicts enchant_broker_request_dict enchant_broker_request_pwl_dict enchant_broker_set_dict_path enchant_broker_set_ordering enchant_dict_add enchant_dict_add_to_personal enchant_dict_add_to_session enchant_dict_check enchant_dict_describe enchant_dict_get_error enchant_dict_is_added enchant_dict_is_in_session enchant_dict_quick_check enchant_dict_store_replacement enchant_dict_suggest end enum_exists error_clear_last error_get_last error_log error_reporting escapeshellarg escapeshellcmd eval exec exif_imagetype exif_read_data exif_tagname exif_thumbnail exit exp expect_expectl expect_popen explode expm1 expression extension_loaded extract ezmlm_hash fann_cascadetrain_on_data fann_cascadetrain_on_file fann_clear_scaling_params fann_copy fann_create_from_file fann_create_shortcut fann_create_shortcut_array fann_create_sparse fann_create_sparse_array fann_create_standard fann_create_standard_array fann_create_train fann_create_train_from_callback fann_descale_input fann_descale_output fann_descale_train fann_destroy fann_destroy_train fann_duplicate_train_data fann_get_MSE fann_get_activation_function fann_get_activation_steepness fann_get_bias_array fann_get_bit_fail fann_get_bit_fail_limit fann_get_cascade_activation_functions fann_get_cascade_activation_functions_count fann_get_cascade_activation_steepnesses fann_get_cascade_activation_steepnesses_count fann_get_cascade_candidate_change_fraction fann_get_cascade_candidate_limit fann_get_cascade_candidate_stagnation_epochs fann_get_cascade_max_cand_epochs fann_get_cascade_max_out_epochs fann_get_cascade_min_cand_epochs fann_get_cascade_min_out_epochs fann_get_cascade_num_candidate_groups fann_get_cascade_num_candidates fann_get_cascade_output_change_fraction fann_get_cascade_output_stagnation_epochs fann_get_cascade_weight_multiplier fann_get_connection_array fann_get_connection_rate fann_get_errno fann_get_errstr fann_get_layer_array fann_get_learning_momentum fann_get_learning_rate fann_get_network_type fann_get_num_input fann_get_num_layers fann_get_num_output fann_get_quickprop_decay fann_get_quickprop_mu fann_get_rprop_decrease_factor fann_get_rprop_delta_max fann_get_rprop_delta_min fann_get_rprop_delta_zero fann_get_rprop_increase_factor fann_get_sarprop_step_error_shift fann_get_sarprop_step_error_threshold_factor fann_get_sarprop_temperature fann_get_sarprop_weight_decay_shift fann_get_total_connections fann_get_total_neurons fann_get_train_error_function fann_get_train_stop_function fann_get_training_algorithm fann_init_weights fann_length_train_data fann_merge_train_data fann_num_input_train_data fann_num_output_train_data fann_print_error fann_randomize_weights fann_read_train_from_file fann_reset_MSE fann_reset_errno fann_reset_errstr fann_run fann_save fann_save_train fann_scale_input fann_scale_input_train_data fann_scale_output fann_scale_output_train_data fann_scale_train fann_scale_train_data fann_set_activation_function fann_set_activation_function_hidden fann_set_activation_function_layer fann_set_activation_function_output fann_set_activation_steepness fann_set_activation_steepness_hidden fann_set_activation_steepness_layer fann_set_activation_steepness_output fann_set_bit_fail_limit fann_set_callback fann_set_cascade_activation_functions fann_set_cascade_activation_steepnesses fann_set_cascade_candidate_change_fraction fann_set_cascade_candidate_limit fann_set_cascade_candidate_stagnation_epochs fann_set_cascade_max_cand_epochs fann_set_cascade_max_out_epochs fann_set_cascade_min_cand_epochs fann_set_cascade_min_out_epochs fann_set_cascade_num_candidate_groups fann_set_cascade_output_change_fraction fann_set_cascade_output_stagnation_epochs fann_set_cascade_weight_multiplier fann_set_error_log fann_set_input_scaling_params fann_set_learning_momentum fann_set_learning_rate fann_set_output_scaling_params fann_set_quickprop_decay fann_set_quickprop_mu fann_set_rprop_decrease_factor fann_set_rprop_delta_max fann_set_rprop_delta_min fann_set_rprop_delta_zero fann_set_rprop_increase_factor fann_set_sarprop_step_error_shift fann_set_sarprop_step_error_threshold_factor fann_set_sarprop_temperature fann_set_sarprop_weight_decay_shift fann_set_scaling_params fann_set_train_error_function fann_set_train_stop_function fann_set_training_algorithm fann_set_weight fann_set_weight_array fann_shuffle_train_data fann_subset_train_data fann_test fann_test_data fann_train fann_train_epoch fann_train_on_data fann_train_on_file fastcgi_finish_request fbird_add_user fbird_affected_rows fbird_backup fbird_blob_add fbird_blob_cancel fbird_blob_close fbird_blob_create fbird_blob_echo fbird_blob_get fbird_blob_import fbird_blob_info fbird_blob_open fbird_close fbird_commit fbird_commit_ret fbird_connect fbird_db_info fbird_delete_user fbird_drop_db fbird_errcode fbird_errmsg fbird_execute fbird_fetch_assoc fbird_fetch_object fbird_fetch_row fbird_field_info fbird_free_event_handler fbird_free_query fbird_free_result fbird_gen_id fbird_maintain_db fbird_modify_user fbird_name_result fbird_num_fields fbird_num_params fbird_param_info fbird_pconnect fbird_prepare fbird_query fbird_restore fbird_rollback fbird_rollback_ret fbird_server_info fbird_service_attach fbird_service_detach fbird_set_event_handler fbird_trans fbird_wait_event fclose fdatasync fdf_add_doc_javascript fdf_add_template fdf_close fdf_create fdf_enum_values fdf_errno fdf_error fdf_get_ap fdf_get_attachment fdf_get_encoding fdf_get_file fdf_get_flags fdf_get_opt fdf_get_status fdf_get_value fdf_get_version fdf_header fdf_next_field_name fdf_open fdf_open_string fdf_remove_item fdf_save fdf_save_string fdf_set_ap fdf_set_encoding fdf_set_file fdf_set_flags fdf_set_javascript_action fdf_set_on_import_javascript fdf_set_opt fdf_set_status fdf_set_submit_form_action fdf_set_target_frame fdf_set_value fdf_set_version fdiv feof fflush fgetc fgetcsv fgets fgetss file file_exists file_get_contents file_put_contents fileatime filectime filegroup fileinode filemtime fileowner fileperms filesize filetype filter_has_var filter_id filter_input filter_input_array filter_list filter_var filter_var_array finfo_buffer finfo_close finfo_file finfo_open finfo_set_flags floatval flock floor flush fmod fnmatch fopen forward_static_call forward_static_call_array fpassthru fprintf fputcsv fputs fread frenchtojd fscanf fseek fsockopen fstat fsync ftell ftok ftp_alloc ftp_append ftp_cdup ftp_chdir ftp_chmod ftp_close ftp_connect ftp_delete ftp_exec ftp_fget ftp_fput ftp_get ftp_get_option ftp_login ftp_mdtm ftp_mkdir ftp_mlsd ftp_nb_continue ftp_nb_fget ftp_nb_fput ftp_nb_get ftp_nb_put ftp_nlist ftp_pasv ftp_put ftp_pwd ftp_quit ftp_raw ftp_rawlist ftp_rename ftp_rmdir ftp_set_option ftp_site ftp_size ftp_ssl_connect ftp_systype ftruncate func_get_arg func_get_args func_num_args function_exists fwrite gc_collect_cycles gc_disable gc_enable gc_enabled gc_mem_caches gc_status gd_info geoip_asnum_by_name geoip_continent_code_by_name geoip_country_code3_by_name geoip_country_code_by_name geoip_country_name_by_name geoip_database_info geoip_db_avail geoip_db_filename geoip_db_get_all_info geoip_domain_by_name geoip_id_by_name geoip_isp_by_name geoip_netspeedcell_by_name geoip_org_by_name geoip_record_by_name geoip_region_by_name geoip_region_name_by_code geoip_setup_custom_directory geoip_time_zone_by_country_and_region getSession get_browser get_called_class get_cfg_var get_class get_class_methods get_class_vars get_current_user get_debug_type get_declared_classes get_declared_interfaces get_declared_traits get_defined_constants get_defined_functions get_defined_vars get_extension_funcs get_headers get_html_translation_table get_include_path get_included_files get_loaded_extensions get_magic_quotes_gpc get_magic_quotes_runtime get_mangled_object_vars get_meta_tags get_object_vars get_parent_class get_required_files get_resource_id get_resource_type get_resources getallheaders getcwd getdate getenv gethostbyaddr gethostbyname gethostbynamel gethostname getimagesize getimagesizefromstring getlastmod getmxrr getmygid getmyinode getmypid getmyuid getopt getprotobyname getprotobynumber getrandmax getrusage getservbyname getservbyport gettext gettimeofday gettype glob gmdate gmmktime gmp_abs gmp_add gmp_and gmp_binomial gmp_clrbit gmp_cmp gmp_com gmp_div gmp_div_q gmp_div_qr gmp_div_r gmp_divexact gmp_export gmp_fact gmp_gcd gmp_gcdext gmp_hamdist gmp_import gmp_init gmp_intval gmp_invert gmp_jacobi gmp_kronecker gmp_lcm gmp_legendre gmp_mod gmp_mul gmp_neg gmp_nextprime gmp_or gmp_perfect_power gmp_perfect_square gmp_popcount gmp_pow gmp_powm gmp_prob_prime gmp_random gmp_random_bits gmp_random_range gmp_random_seed gmp_root gmp_rootrem gmp_scan0 gmp_scan1 gmp_setbit gmp_sign gmp_sqrt gmp_sqrtrem gmp_strval gmp_sub gmp_testbit gmp_xor gmstrftime gnupg_adddecryptkey gnupg_addencryptkey gnupg_addsignkey gnupg_cleardecryptkeys gnupg_clearencryptkeys gnupg_clearsignkeys gnupg_decrypt gnupg_decryptverify gnupg_encrypt gnupg_encryptsign gnupg_export gnupg_getengineinfo gnupg_geterror gnupg_geterrorinfo gnupg_getprotocol gnupg_import gnupg_init gnupg_keyinfo gnupg_setarmor gnupg_seterrormode gnupg_setsignmode gnupg_sign gnupg_verify grapheme_extract grapheme_stripos grapheme_stristr grapheme_strlen grapheme_strpos grapheme_strripos grapheme_strrpos grapheme_strstr grapheme_substr gregoriantojd gzclose gzcompress gzdecode gzdeflate gzencode gzeof gzfile gzgetc gzgets gzgetss gzinflate gzopen gzpassthru gzputs gzread gzrewind gzseek gztell gzuncompress gzwrite hash hash_algos hash_copy hash_equals hash_file hash_final hash_hkdf hash_hmac hash_hmac_algos hash_hmac_file hash_init hash_pbkdf2 hash_update hash_update_file hash_update_stream header header_register_callback header_remove headers_list headers_sent hebrev hebrevc hex2bin hexdec highlight_file highlight_string hrtime html_entity_decode htmlentities htmlspecialchars htmlspecialchars_decode http_build_query http_response_code hypot ibase_add_user ibase_affected_rows ibase_backup ibase_blob_add ibase_blob_cancel ibase_blob_close ibase_blob_create ibase_blob_echo ibase_blob_get ibase_blob_import ibase_blob_info ibase_blob_open ibase_close ibase_commit ibase_commit_ret ibase_connect ibase_db_info ibase_delete_user ibase_drop_db ibase_errcode ibase_errmsg ibase_execute ibase_fetch_assoc ibase_fetch_object ibase_fetch_row ibase_field_info ibase_free_event_handler ibase_free_query ibase_free_result ibase_gen_id ibase_maintain_db ibase_modify_user ibase_name_result ibase_num_fields ibase_num_params ibase_param_info ibase_pconnect ibase_prepare ibase_query ibase_restore ibase_rollback ibase_rollback_ret ibase_server_info ibase_service_attach ibase_service_detach ibase_set_event_handler ibase_trans ibase_wait_event iconv iconv_get_encoding iconv_mime_decode iconv_mime_decode_headers iconv_mime_encode iconv_set_encoding iconv_strlen iconv_strpos iconv_strrpos iconv_substr idate idn_to_ascii idn_to_utf8 igbinary_serialize igbinary_unserialize ignore_user_abort image2wbmp image_type_to_extension image_type_to_mime_type imageaffine imageaffinematrixconcat imageaffinematrixget imagealphablending imageantialias imagearc imageavif imagebmp imagechar imagecharup imagecolorallocate imagecolorallocatealpha imagecolorat imagecolorclosest imagecolorclosestalpha imagecolorclosesthwb imagecolordeallocate imagecolorexact imagecolorexactalpha imagecolormatch imagecolorresolve imagecolorresolvealpha imagecolorset imagecolorsforindex imagecolorstotal imagecolortransparent imageconvolution imagecopy imagecopymerge imagecopymergegray imagecopyresampled imagecopyresized imagecreate imagecreatefromavif imagecreatefrombmp imagecreatefromgd imagecreatefromgd2 imagecreatefromgd2part imagecreatefromgif imagecreatefromjpeg imagecreatefrompng imagecreatefromstring imagecreatefromtga imagecreatefromwbmp imagecreatefromwebp imagecreatefromxbm imagecreatefromxpm imagecreatetruecolor imagecrop imagecropauto imagedashedline imagedestroy imageellipse imagefill imagefilledarc imagefilledellipse imagefilledpolygon imagefilledrectangle imagefilltoborder imagefilter imageflip imagefontheight imagefontwidth imageftbbox imagefttext imagegammacorrect imagegd imagegd2 imagegetclip imagegetinterpolation imagegif imagegrabscreen imagegrabwindow imageinterlace imageistruecolor imagejpeg imagelayereffect imageline imageloadfont imageopenpolygon imagepalettecopy imagepalettetotruecolor imagepng imagepolygon imagerectangle imageresolution imagerotate imagesavealpha imagescale imagesetbrush imagesetclip imagesetinterpolation imagesetpixel imagesetstyle imagesetthickness imagesettile imagestring imagestringup imagesx imagesy imagetruecolortopalette imagettfbbox imagettftext imagetypes imagewbmp imagewebp imagexbm imap_8bit imap_alerts imap_append imap_base64 imap_binary imap_body imap_bodystruct imap_check imap_clearflag_full imap_close imap_create imap_createmailbox imap_delete imap_deletemailbox imap_errors imap_expunge imap_fetch_overview imap_fetchbody imap_fetchheader imap_fetchmime imap_fetchstructure imap_fetchtext imap_gc imap_get_quota imap_get_quotaroot imap_getacl imap_getmailboxes imap_getsubscribed imap_header imap_headerinfo imap_headers imap_last_error imap_list imap_listmailbox imap_listscan imap_listsubscribed imap_lsub imap_mail imap_mail_compose imap_mail_copy imap_mail_move imap_mailboxmsginfo imap_mime_header_decode imap_msgno imap_mutf7_to_utf8 imap_num_msg imap_num_recent imap_open imap_ping imap_qprint imap_rename imap_renamemailbox imap_reopen imap_rfc822_parse_adrlist imap_rfc822_parse_headers imap_rfc822_write_address imap_savebody imap_scan imap_scanmailbox imap_search imap_set_quota imap_setacl imap_setflag_full imap_sort imap_status imap_subscribe imap_thread imap_timeout imap_uid imap_undelete imap_unsubscribe imap_utf7_decode imap_utf7_encode imap_utf8 imap_utf8_to_mutf7 implode in_array inet_ntop inet_pton inflate_add inflate_get_read_len inflate_get_status inflate_init ini_alter ini_get ini_get_all ini_restore ini_set inotify_add_watch inotify_init inotify_queue_len inotify_read inotify_rm_watch intdiv interface_exists intl_error_name intl_get_error_code intl_get_error_message intl_is_failure intval ip2long iptcembed iptcparse is_a is_array is_bool is_callable is_countable is_dir is_double is_executable is_file is_finite is_float is_infinite is_int is_integer is_iterable is_link is_long is_nan is_null is_numeric is_object is_readable is_real is_resource is_scalar is_soap_fault is_string is_subclass_of is_tainted is_uploaded_file is_writable is_writeable isset iterator_apply iterator_count iterator_to_array jddayofweek jdmonthname jdtofrench jdtogregorian jdtojewish jdtojulian jdtounix jewishtojd join jpeg2wbmp json_decode json_encode json_last_error json_last_error_msg juliantojd key key_exists krsort ksort lcfirst lcg_value lchgrp lchown ldap_8859_to_t61 ldap_add ldap_add_ext ldap_bind ldap_bind_ext ldap_close ldap_compare ldap_connect ldap_control_paged_result ldap_control_paged_result_response ldap_count_entries ldap_count_references ldap_delete ldap_delete_ext ldap_dn2ufn ldap_err2str ldap_errno ldap_error ldap_escape ldap_exop ldap_exop_passwd ldap_exop_refresh ldap_exop_whoami ldap_explode_dn ldap_first_attribute ldap_first_entry ldap_first_reference ldap_free_result ldap_get_attributes ldap_get_dn ldap_get_entries ldap_get_option ldap_get_values ldap_get_values_len ldap_list ldap_mod_add ldap_mod_add_ext ldap_mod_del ldap_mod_del_ext ldap_mod_replace ldap_mod_replace_ext ldap_modify ldap_modify_batch ldap_next_attribute ldap_next_entry ldap_next_reference ldap_parse_exop ldap_parse_reference ldap_parse_result ldap_read ldap_rename ldap_rename_ext ldap_sasl_bind ldap_search ldap_set_option ldap_set_rebind_proc ldap_sort ldap_start_tls ldap_t61_to_8859 ldap_unbind levenshtein libxml_clear_errors libxml_disable_entity_loader libxml_get_errors libxml_get_last_error libxml_set_external_entity_loader libxml_set_streams_context libxml_use_internal_errors link linkinfo list localeconv localtime log log10 log1p long2ip lstat ltrim lzf_compress lzf_decompress lzf_optimized_for mail mailparse_determine_best_xfer_encoding mailparse_msg_create mailparse_msg_extract_part mailparse_msg_extract_part_file mailparse_msg_extract_whole_part_file mailparse_msg_free mailparse_msg_get_part mailparse_msg_get_part_data mailparse_msg_get_structure mailparse_msg_parse mailparse_msg_parse_file mailparse_rfc822_parse_addresses mailparse_stream_encode mailparse_uudecode_all max mb_check_encoding mb_chr mb_convert_case mb_convert_encoding mb_convert_kana mb_convert_variables mb_decode_mimeheader mb_decode_numericentity mb_detect_encoding mb_detect_order mb_encode_mimeheader mb_encode_numericentity mb_encoding_aliases mb_ereg mb_ereg_match mb_ereg_replace mb_ereg_replace_callback mb_ereg_search mb_ereg_search_getpos mb_ereg_search_getregs mb_ereg_search_init mb_ereg_search_pos mb_ereg_search_regs mb_ereg_search_setpos mb_eregi mb_eregi_replace mb_get_info mb_http_input mb_http_output mb_internal_encoding mb_language mb_list_encodings mb_ord mb_output_handler mb_parse_str mb_preferred_mime_name mb_regex_encoding mb_regex_set_options mb_scrub mb_send_mail mb_split mb_str_split mb_strcut mb_strimwidth mb_stripos mb_stristr mb_strlen mb_strpos mb_strrchr mb_strrichr mb_strripos mb_strrpos mb_strstr mb_strtolower mb_strtoupper mb_strwidth mb_substitute_character mb_substr mb_substr_count mcrypt_create_iv mcrypt_decrypt mcrypt_enc_get_algorithms_name mcrypt_enc_get_block_size mcrypt_enc_get_iv_size mcrypt_enc_get_key_size mcrypt_enc_get_modes_name mcrypt_enc_get_supported_key_sizes mcrypt_enc_is_block_algorithm mcrypt_enc_is_block_algorithm_mode mcrypt_enc_is_block_mode mcrypt_enc_self_test mcrypt_encrypt mcrypt_generic mcrypt_generic_deinit mcrypt_generic_init mcrypt_get_block_size mcrypt_get_cipher_name mcrypt_get_iv_size mcrypt_get_key_size mcrypt_list_algorithms mcrypt_list_modes mcrypt_module_close mcrypt_module_get_algo_block_size mcrypt_module_get_algo_key_size mcrypt_module_get_supported_key_sizes mcrypt_module_is_block_algorithm mcrypt_module_is_block_algorithm_mode mcrypt_module_is_block_mode mcrypt_module_open mcrypt_module_self_test md5 md5_file mdecrypt_generic memcache_debug memory_get_peak_usage memory_get_usage metaphone method_exists mhash mhash_count mhash_get_block_size mhash_get_hash_name mhash_keygen_s2k microtime mime_content_type min mkdir mktime money_format move_uploaded_file mqseries_back mqseries_begin mqseries_close mqseries_cmit mqseries_conn mqseries_connx mqseries_disc mqseries_get mqseries_inq mqseries_open mqseries_put mqseries_put1 mqseries_set mqseries_strerror msg_get_queue msg_queue_exists msg_receive msg_remove_queue msg_send msg_set_queue msg_stat_queue mt_getrandmax mt_rand mt_srand mysql_affected_rows mysql_client_encoding mysql_close mysql_connect mysql_create_db mysql_data_seek mysql_db_name mysql_db_query mysql_drop_db mysql_errno mysql_error mysql_escape_string mysql_fetch_array mysql_fetch_assoc mysql_fetch_field mysql_fetch_lengths mysql_fetch_object mysql_fetch_row mysql_field_flags mysql_field_len mysql_field_name mysql_field_seek mysql_field_table mysql_field_type mysql_free_result mysql_get_client_info mysql_get_host_info mysql_get_proto_info mysql_get_server_info mysql_info mysql_insert_id mysql_list_dbs mysql_list_fields mysql_list_processes mysql_list_tables mysql_num_fields mysql_num_rows mysql_pconnect mysql_ping mysql_query mysql_real_escape_string mysql_result mysql_select_db mysql_set_charset mysql_stat mysql_tablename mysql_thread_id mysql_unbuffered_query mysqli_connect mysqli_execute mysqli_get_client_stats mysqli_get_links_stats mysqli_report natcasesort natsort net_get_interfaces next ngettext nl2br nl_langinfo number_format oauth_get_sbs oauth_urlencode ob_clean ob_end_clean ob_end_flush ob_flush ob_get_clean ob_get_contents ob_get_flush ob_get_length ob_get_level ob_get_status ob_gzhandler ob_iconv_handler ob_implicit_flush ob_list_handlers ob_start ob_tidyhandler oci_bind_array_by_name oci_bind_by_name oci_cancel oci_client_version oci_close oci_commit oci_connect oci_define_by_name oci_error oci_execute oci_fetch oci_fetch_all oci_fetch_array oci_fetch_assoc oci_fetch_object oci_fetch_row oci_field_is_null oci_field_name oci_field_precision oci_field_scale oci_field_size oci_field_type oci_field_type_raw oci_free_descriptor oci_free_statement oci_get_implicit_resultset oci_lob_copy oci_lob_is_equal oci_new_collection oci_new_connect oci_new_cursor oci_new_descriptor oci_num_fields oci_num_rows oci_parse oci_password_change oci_pconnect oci_register_taf_callback oci_result oci_rollback oci_server_version oci_set_action oci_set_call_timeout oci_set_client_identifier oci_set_client_info oci_set_db_operation oci_set_edition oci_set_module_name oci_set_prefetch oci_set_prefetch_lob oci_statement_type oci_unregister_taf_callback octdec odbc_autocommit odbc_binmode odbc_close odbc_close_all odbc_columnprivileges odbc_columns odbc_commit odbc_connect odbc_cursor odbc_data_source odbc_do odbc_error odbc_errormsg odbc_exec odbc_execute odbc_fetch_array odbc_fetch_into odbc_fetch_object odbc_fetch_row odbc_field_len odbc_field_name odbc_field_num odbc_field_precision odbc_field_scale odbc_field_type odbc_foreignkeys odbc_free_result odbc_gettypeinfo odbc_longreadlen odbc_next_result odbc_num_fields odbc_num_rows odbc_pconnect odbc_prepare odbc_primarykeys odbc_procedurecolumns odbc_procedures odbc_result odbc_result_all odbc_rollback odbc_setoption odbc_specialcolumns odbc_statistics odbc_tableprivileges odbc_tables opcache_compile_file opcache_get_configuration opcache_get_status opcache_invalidate opcache_is_script_cached opcache_reset openal_buffer_create openal_buffer_data openal_buffer_destroy openal_buffer_get openal_buffer_loadwav openal_context_create openal_context_current openal_context_destroy openal_context_process openal_context_suspend openal_device_close openal_device_open openal_listener_get openal_listener_set openal_source_create openal_source_destroy openal_source_get openal_source_pause openal_source_play openal_source_rewind openal_source_set openal_source_stop openal_stream opendir openlog openssl_cipher_iv_length openssl_cms_decrypt openssl_cms_encrypt openssl_cms_read openssl_cms_sign openssl_cms_verify openssl_csr_export openssl_csr_export_to_file openssl_csr_get_public_key openssl_csr_get_subject openssl_csr_new openssl_csr_sign openssl_decrypt openssl_dh_compute_key openssl_digest openssl_encrypt openssl_error_string openssl_free_key openssl_get_cert_locations openssl_get_cipher_methods openssl_get_curve_names openssl_get_md_methods openssl_get_privatekey openssl_get_publickey openssl_open openssl_pbkdf2 openssl_pkcs12_export openssl_pkcs12_export_to_file openssl_pkcs12_read openssl_pkcs7_decrypt openssl_pkcs7_encrypt openssl_pkcs7_read openssl_pkcs7_sign openssl_pkcs7_verify openssl_pkey_derive openssl_pkey_export openssl_pkey_export_to_file openssl_pkey_free openssl_pkey_get_details openssl_pkey_get_private openssl_pkey_get_public openssl_pkey_new openssl_private_decrypt openssl_private_encrypt openssl_public_decrypt openssl_public_encrypt openssl_random_pseudo_bytes openssl_seal openssl_sign openssl_spki_export openssl_spki_export_challenge openssl_spki_new openssl_spki_verify openssl_verify openssl_x509_check_private_key openssl_x509_checkpurpose openssl_x509_export openssl_x509_export_to_file openssl_x509_fingerprint openssl_x509_free openssl_x509_parse openssl_x509_read openssl_x509_verify ord output_add_rewrite_var output_reset_rewrite_vars pack parse_ini_file parse_ini_string parse_str parse_url passthru password_algos password_get_info password_hash password_needs_rehash password_verify pathinfo pclose pcntl_alarm pcntl_async_signals pcntl_errno pcntl_exec pcntl_fork pcntl_get_last_error pcntl_getpriority pcntl_setpriority pcntl_signal pcntl_signal_dispatch pcntl_signal_get_handler pcntl_sigprocmask pcntl_sigtimedwait pcntl_sigwaitinfo pcntl_strerror pcntl_wait pcntl_waitpid pcntl_wexitstatus pcntl_wifexited pcntl_wifsignaled pcntl_wifstopped pcntl_wstopsig pcntl_wtermsig pfsockopen pg_affected_rows pg_cancel_query pg_client_encoding pg_close pg_connect pg_connect_poll pg_connection_busy pg_connection_reset pg_connection_status pg_consume_input pg_convert pg_copy_from pg_copy_to pg_dbname pg_delete pg_end_copy pg_escape_bytea pg_escape_identifier pg_escape_literal pg_escape_string pg_execute pg_fetch_all pg_fetch_all_columns pg_fetch_array pg_fetch_assoc pg_fetch_object pg_fetch_result pg_fetch_row pg_field_is_null pg_field_name pg_field_num pg_field_prtlen pg_field_size pg_field_table pg_field_type pg_field_type_oid pg_flush pg_free_result pg_get_notify pg_get_pid pg_get_result pg_host pg_insert pg_last_error pg_last_notice pg_last_oid pg_lo_close pg_lo_create pg_lo_export pg_lo_import pg_lo_open pg_lo_read pg_lo_read_all pg_lo_seek pg_lo_tell pg_lo_truncate pg_lo_unlink pg_lo_write pg_meta_data pg_num_fields pg_num_rows pg_options pg_parameter_status pg_pconnect pg_ping pg_port pg_prepare pg_put_line pg_query pg_query_params pg_result_error pg_result_error_field pg_result_seek pg_result_status pg_select pg_send_execute pg_send_prepare pg_send_query pg_send_query_params pg_set_client_encoding pg_set_error_verbosity pg_socket pg_trace pg_transaction_status pg_tty pg_unescape_bytea pg_untrace pg_update pg_version php_ini_loaded_file php_ini_scanned_files php_sapi_name php_strip_whitespace php_uname phpcredits phpdbg_break_file phpdbg_break_function phpdbg_break_method phpdbg_break_next phpdbg_clear phpdbg_color phpdbg_end_oplog phpdbg_exec phpdbg_get_executable phpdbg_prompt phpdbg_start_oplog phpinfo phpversion pi png2wbmp popen pos posix_access posix_ctermid posix_errno posix_get_last_error posix_getcwd posix_getegid posix_geteuid posix_getgid posix_getgrgid posix_getgrnam posix_getgroups posix_getlogin posix_getpgid posix_getpgrp posix_getpid posix_getppid posix_getpwnam posix_getpwuid posix_getrlimit posix_getsid posix_getuid posix_initgroups posix_isatty posix_kill posix_mkfifo posix_mknod posix_setegid posix_seteuid posix_setgid posix_setpgid posix_setrlimit posix_setsid posix_setuid posix_strerror posix_times posix_ttyname posix_uname pow preg_filter preg_grep preg_last_error preg_last_error_msg preg_match preg_match_all preg_quote preg_replace preg_replace_callback preg_replace_callback_array preg_split prev print print_r printf proc_close proc_get_status proc_nice proc_open proc_terminate property_exists ps_add_bookmark ps_add_launchlink ps_add_locallink ps_add_note ps_add_pdflink ps_add_weblink ps_arc ps_arcn ps_begin_page ps_begin_pattern ps_begin_template ps_circle ps_clip ps_close ps_close_image ps_closepath ps_closepath_stroke ps_continue_text ps_curveto ps_delete ps_end_page ps_end_pattern ps_end_template ps_fill ps_fill_stroke ps_findfont ps_get_buffer ps_get_parameter ps_get_value ps_hyphenate ps_include_file ps_lineto ps_makespotcolor ps_moveto ps_new ps_open_file ps_open_image ps_open_image_file ps_open_memory_image ps_place_image ps_rect ps_restore ps_rotate ps_save ps_scale ps_set_border_color ps_set_border_dash ps_set_border_style ps_set_info ps_set_parameter ps_set_text_pos ps_set_value ps_setcolor ps_setdash ps_setflat ps_setfont ps_setgray ps_setlinecap ps_setlinejoin ps_setlinewidth ps_setmiterlimit ps_setoverprintmode ps_setpolydash ps_shading ps_shading_pattern ps_shfill ps_show ps_show2 ps_show_boxed ps_show_xy ps_show_xy2 ps_string_geometry ps_stringwidth ps_stroke ps_symbol ps_symbol_name ps_symbol_width ps_translate pspell_add_to_personal pspell_add_to_session pspell_check pspell_clear_session pspell_config_create pspell_config_data_dir pspell_config_dict_dir pspell_config_ignore pspell_config_mode pspell_config_personal pspell_config_repl pspell_config_runtogether pspell_config_save_repl pspell_new pspell_new_config pspell_new_personal pspell_save_wordlist pspell_store_replacement pspell_suggest putenv quoted_printable_decode quoted_printable_encode quotemeta rad2deg radius_acct_open radius_add_server radius_auth_open radius_close radius_config radius_create_request radius_cvt_addr radius_cvt_int radius_cvt_string radius_demangle radius_demangle_mppe_key radius_get_attr radius_get_tagged_attr_data radius_get_tagged_attr_tag radius_get_vendor_attr radius_put_addr radius_put_attr radius_put_int radius_put_string radius_put_vendor_addr radius_put_vendor_attr radius_put_vendor_int radius_put_vendor_string radius_request_authenticator radius_salt_encrypt_attr radius_send_request radius_server_secret radius_strerror rand random_bytes random_int range rar_wrapper_cache_stats rawurldecode rawurlencode read_exif_data readdir readfile readgzfile readline readline_add_history readline_callback_handler_install readline_callback_handler_remove readline_callback_read_char readline_clear_history readline_completion_function readline_info readline_list_history readline_on_new_line readline_read_history readline_redisplay readline_write_history readlink realpath realpath_cache_get realpath_cache_size recode recode_file recode_string register_shutdown_function register_tick_function rename reset restore_error_handler restore_exception_handler restore_include_path rewind rewinddir rmdir round rpmaddtag rpmdbinfo rpmdbsearch rpminfo rpmvercmp rrd_create rrd_error rrd_fetch rrd_first rrd_graph rrd_info rrd_last rrd_lastupdate rrd_restore rrd_tune rrd_update rrd_version rrd_xport rrdc_disconnect rsort rtrim runkit7_constant_add runkit7_constant_redefine runkit7_constant_remove runkit7_function_add runkit7_function_copy runkit7_function_redefine runkit7_function_remove runkit7_function_rename runkit7_import runkit7_method_add runkit7_method_copy runkit7_method_redefine runkit7_method_remove runkit7_method_rename runkit7_object_id runkit7_superglobals runkit7_zval_inspect sapi_windows_cp_conv sapi_windows_cp_get sapi_windows_cp_is_utf8 sapi_windows_cp_set sapi_windows_generate_ctrl_event sapi_windows_set_ctrl_handler sapi_windows_vt100_support scandir scoutapm_get_calls scoutapm_list_instrumented_functions seaslog_get_author seaslog_get_version sem_acquire sem_get sem_release sem_remove serialize session_abort session_cache_expire session_cache_limiter session_commit session_create_id session_decode session_destroy session_encode session_gc session_get_cookie_params session_id session_module_name session_name session_regenerate_id session_register_shutdown session_reset session_save_path session_set_cookie_params session_set_save_handler session_start session_status session_unset session_write_close set_error_handler set_exception_handler set_file_buffer set_include_path set_time_limit setcookie setlocale setrawcookie settype sha1 sha1_file shell_exec shm_attach shm_detach shm_get_var shm_has_var shm_put_var shm_remove shm_remove_var shmop_close shmop_delete shmop_open shmop_read shmop_size shmop_write show_source shuffle similar_text simplexml_import_dom simplexml_load_file simplexml_load_string sin sinh sizeof sleep snmp2_get snmp2_getnext snmp2_real_walk snmp2_set snmp2_walk snmp3_get snmp3_getnext snmp3_real_walk snmp3_set snmp3_walk snmp_get_quick_print snmp_get_valueretrieval snmp_read_mib snmp_set_enum_print snmp_set_oid_numeric_print snmp_set_oid_output_format snmp_set_quick_print snmp_set_valueretrieval snmpget snmpgetnext snmprealwalk snmpset snmpwalk snmpwalkoid socket_accept socket_addrinfo_bind socket_addrinfo_connect socket_addrinfo_explain socket_addrinfo_lookup socket_bind socket_clear_error socket_close socket_cmsg_space socket_connect socket_create socket_create_listen socket_create_pair socket_export_stream socket_get_option socket_get_status socket_getopt socket_getpeername socket_getsockname socket_import_stream socket_last_error socket_listen socket_read socket_recv socket_recvfrom socket_recvmsg socket_select socket_send socket_sendmsg socket_sendto socket_set_block socket_set_blocking socket_set_nonblock socket_set_option socket_set_timeout socket_setopt socket_shutdown socket_strerror socket_write socket_wsaprotocol_info_export socket_wsaprotocol_info_import socket_wsaprotocol_info_release sodium_add sodium_base642bin sodium_bin2base64 sodium_bin2hex sodium_compare sodium_crypto_aead_aes256gcm_decrypt sodium_crypto_aead_aes256gcm_encrypt sodium_crypto_aead_aes256gcm_is_available sodium_crypto_aead_aes256gcm_keygen sodium_crypto_aead_chacha20poly1305_decrypt sodium_crypto_aead_chacha20poly1305_encrypt sodium_crypto_aead_chacha20poly1305_ietf_decrypt sodium_crypto_aead_chacha20poly1305_ietf_encrypt sodium_crypto_aead_chacha20poly1305_ietf_keygen sodium_crypto_aead_chacha20poly1305_keygen sodium_crypto_aead_xchacha20poly1305_ietf_decrypt sodium_crypto_aead_xchacha20poly1305_ietf_encrypt sodium_crypto_aead_xchacha20poly1305_ietf_keygen sodium_crypto_auth sodium_crypto_auth_keygen sodium_crypto_auth_verify sodium_crypto_box sodium_crypto_box_keypair sodium_crypto_box_keypair_from_secretkey_and_publickey sodium_crypto_box_open sodium_crypto_box_publickey sodium_crypto_box_publickey_from_secretkey sodium_crypto_box_seal sodium_crypto_box_seal_open sodium_crypto_box_secretkey sodium_crypto_box_seed_keypair sodium_crypto_generichash sodium_crypto_generichash_final sodium_crypto_generichash_init sodium_crypto_generichash_keygen sodium_crypto_generichash_update sodium_crypto_kdf_derive_from_key sodium_crypto_kdf_keygen sodium_crypto_kx_client_session_keys sodium_crypto_kx_keypair sodium_crypto_kx_publickey sodium_crypto_kx_secretkey sodium_crypto_kx_seed_keypair sodium_crypto_kx_server_session_keys sodium_crypto_pwhash sodium_crypto_pwhash_scryptsalsa208sha256 sodium_crypto_pwhash_scryptsalsa208sha256_str sodium_crypto_pwhash_scryptsalsa208sha256_str_verify sodium_crypto_pwhash_str sodium_crypto_pwhash_str_needs_rehash sodium_crypto_pwhash_str_verify sodium_crypto_scalarmult sodium_crypto_scalarmult_base sodium_crypto_secretbox sodium_crypto_secretbox_keygen sodium_crypto_secretbox_open sodium_crypto_secretstream_xchacha20poly1305_init_pull sodium_crypto_secretstream_xchacha20poly1305_init_push sodium_crypto_secretstream_xchacha20poly1305_keygen sodium_crypto_secretstream_xchacha20poly1305_pull sodium_crypto_secretstream_xchacha20poly1305_push sodium_crypto_secretstream_xchacha20poly1305_rekey sodium_crypto_shorthash sodium_crypto_shorthash_keygen sodium_crypto_sign sodium_crypto_sign_detached sodium_crypto_sign_ed25519_pk_to_curve25519 sodium_crypto_sign_ed25519_sk_to_curve25519 sodium_crypto_sign_keypair sodium_crypto_sign_keypair_from_secretkey_and_publickey sodium_crypto_sign_open sodium_crypto_sign_publickey sodium_crypto_sign_publickey_from_secretkey sodium_crypto_sign_secretkey sodium_crypto_sign_seed_keypair sodium_crypto_sign_verify_detached sodium_crypto_stream sodium_crypto_stream_keygen sodium_crypto_stream_xor sodium_hex2bin sodium_increment sodium_memcmp sodium_memzero sodium_pad sodium_unpad solr_get_version sort soundex spl_autoload spl_autoload_call spl_autoload_extensions spl_autoload_functions spl_autoload_register spl_autoload_unregister spl_classes spl_object_hash spl_object_id sprintf sqlsrv_begin_transaction sqlsrv_cancel sqlsrv_client_info sqlsrv_close sqlsrv_commit sqlsrv_configure sqlsrv_connect sqlsrv_errors sqlsrv_execute sqlsrv_fetch sqlsrv_fetch_array sqlsrv_fetch_object sqlsrv_field_metadata sqlsrv_free_stmt sqlsrv_get_config sqlsrv_get_field sqlsrv_has_rows sqlsrv_next_result sqlsrv_num_fields sqlsrv_num_rows sqlsrv_prepare sqlsrv_query sqlsrv_rollback sqlsrv_rows_affected sqlsrv_send_stream_data sqlsrv_server_info sqrt srand sscanf ssdeep_fuzzy_compare ssdeep_fuzzy_hash ssdeep_fuzzy_hash_filename ssh2_auth_agent ssh2_auth_hostbased_file ssh2_auth_none ssh2_auth_password ssh2_auth_pubkey_file ssh2_connect ssh2_disconnect ssh2_exec ssh2_fetch_stream ssh2_fingerprint ssh2_forward_accept ssh2_forward_listen ssh2_methods_negotiated ssh2_poll ssh2_publickey_add ssh2_publickey_init ssh2_publickey_list ssh2_publickey_remove ssh2_scp_recv ssh2_scp_send ssh2_send_eof ssh2_sftp ssh2_sftp_chmod ssh2_sftp_lstat ssh2_sftp_mkdir ssh2_sftp_readlink ssh2_sftp_realpath ssh2_sftp_rename ssh2_sftp_rmdir ssh2_sftp_stat ssh2_sftp_symlink ssh2_sftp_unlink ssh2_shell ssh2_tunnel stat stomp_connect_error stomp_version str_contains str_ends_with str_getcsv str_ireplace str_pad str_repeat str_replace str_rot13 str_shuffle str_split str_starts_with str_word_count strcasecmp strchr strcmp strcoll strcspn stream_bucket_append stream_bucket_make_writeable stream_bucket_new stream_bucket_prepend stream_context_create stream_context_get_default stream_context_get_options stream_context_get_params stream_context_set_default stream_context_set_option stream_context_set_params stream_copy_to_stream stream_filter_append stream_filter_prepend stream_filter_register stream_filter_remove stream_get_contents stream_get_filters stream_get_line stream_get_meta_data stream_get_transports stream_get_wrappers stream_is_local stream_isatty stream_notification_callback stream_register_wrapper stream_resolve_include_path stream_select stream_set_blocking stream_set_chunk_size stream_set_read_buffer stream_set_timeout stream_set_write_buffer stream_socket_accept stream_socket_client stream_socket_enable_crypto stream_socket_get_name stream_socket_pair stream_socket_recvfrom stream_socket_sendto stream_socket_server stream_socket_shutdown stream_supports_lock stream_wrapper_register stream_wrapper_restore stream_wrapper_unregister strftime strip_tags stripcslashes stripos stripslashes stristr strlen strnatcasecmp strnatcmp strncasecmp strncmp strpbrk strpos strptime strrchr strrev strripos strrpos strspn strstr strtok strtolower strtotime strtoupper strtr strval substr substr_compare substr_count substr_replace svn_add svn_auth_get_parameter svn_auth_set_parameter svn_blame svn_cat svn_checkout svn_cleanup svn_client_version svn_commit svn_delete svn_diff svn_export svn_fs_abort_txn svn_fs_apply_text svn_fs_begin_txn2 svn_fs_change_node_prop svn_fs_check_path svn_fs_contents_changed svn_fs_copy svn_fs_delete svn_fs_dir_entries svn_fs_file_contents svn_fs_file_length svn_fs_is_dir svn_fs_is_file svn_fs_make_dir svn_fs_make_file svn_fs_node_created_rev svn_fs_node_prop svn_fs_props_changed svn_fs_revision_prop svn_fs_revision_root svn_fs_txn_root svn_fs_youngest_rev svn_import svn_log svn_ls svn_mkdir svn_repos_create svn_repos_fs svn_repos_fs_begin_txn_for_commit svn_repos_fs_commit_txn svn_repos_hotcopy svn_repos_open svn_repos_recover svn_revert svn_status svn_update swoole_async_dns_lookup swoole_async_read swoole_async_readfile swoole_async_set swoole_async_write swoole_async_writefile swoole_clear_error swoole_client_select swoole_cpu_num swoole_errno swoole_error_log swoole_event_add swoole_event_defer swoole_event_del swoole_event_exit swoole_event_set swoole_event_wait swoole_event_write swoole_get_local_ip swoole_last_error swoole_load_module swoole_select swoole_set_process_name swoole_strerror swoole_timer_after swoole_timer_exists swoole_timer_tick swoole_version symlink sys_get_temp_dir sys_getloadavg syslog system taint tan tanh tcpwrap_check tempnam textdomain tidy_access_count tidy_config_count tidy_error_count tidy_get_output tidy_warning_count time time_nanosleep time_sleep_until timezone_abbreviations_list timezone_identifiers_list timezone_location_get timezone_name_from_abbr timezone_name_get timezone_offset_get timezone_open timezone_transitions_get timezone_version_get tmpfile token_get_all token_name touch trader_acos trader_ad trader_add trader_adosc trader_adx trader_adxr trader_apo trader_aroon trader_aroonosc trader_asin trader_atan trader_atr trader_avgprice trader_bbands trader_beta trader_bop trader_cci trader_cdl2crows trader_cdl3blackcrows trader_cdl3inside trader_cdl3linestrike trader_cdl3outside trader_cdl3starsinsouth trader_cdl3whitesoldiers trader_cdlabandonedbaby trader_cdladvanceblock trader_cdlbelthold trader_cdlbreakaway trader_cdlclosingmarubozu trader_cdlconcealbabyswall trader_cdlcounterattack trader_cdldarkcloudcover trader_cdldoji trader_cdldojistar trader_cdldragonflydoji trader_cdlengulfing trader_cdleveningdojistar trader_cdleveningstar trader_cdlgapsidesidewhite trader_cdlgravestonedoji trader_cdlhammer trader_cdlhangingman trader_cdlharami trader_cdlharamicross trader_cdlhighwave trader_cdlhikkake trader_cdlhikkakemod trader_cdlhomingpigeon trader_cdlidentical3crows trader_cdlinneck trader_cdlinvertedhammer trader_cdlkicking trader_cdlkickingbylength trader_cdlladderbottom trader_cdllongleggeddoji trader_cdllongline trader_cdlmarubozu trader_cdlmatchinglow trader_cdlmathold trader_cdlmorningdojistar trader_cdlmorningstar trader_cdlonneck trader_cdlpiercing trader_cdlrickshawman trader_cdlrisefall3methods trader_cdlseparatinglines trader_cdlshootingstar trader_cdlshortline trader_cdlspinningtop trader_cdlstalledpattern trader_cdlsticksandwich trader_cdltakuri trader_cdltasukigap trader_cdlthrusting trader_cdltristar trader_cdlunique3river trader_cdlupsidegap2crows trader_cdlxsidegap3methods trader_ceil trader_cmo trader_correl trader_cos trader_cosh trader_dema trader_div trader_dx trader_ema trader_errno trader_exp trader_floor trader_get_compat trader_get_unstable_period trader_ht_dcperiod trader_ht_dcphase trader_ht_phasor trader_ht_sine trader_ht_trendline trader_ht_trendmode trader_kama trader_linearreg trader_linearreg_angle trader_linearreg_intercept trader_linearreg_slope trader_ln trader_log10 trader_ma trader_macd trader_macdext trader_macdfix trader_mama trader_mavp trader_max trader_maxindex trader_medprice trader_mfi trader_midpoint trader_midprice trader_min trader_minindex trader_minmax trader_minmaxindex trader_minus_di trader_minus_dm trader_mom trader_mult trader_natr trader_obv trader_plus_di trader_plus_dm trader_ppo trader_roc trader_rocp trader_rocr trader_rocr100 trader_rsi trader_sar trader_sarext trader_set_compat trader_set_unstable_period trader_sin trader_sinh trader_sma trader_sqrt trader_stddev trader_stoch trader_stochf trader_stochrsi trader_sub trader_sum trader_t3 trader_tan trader_tanh trader_tema trader_trange trader_trima trader_trix trader_tsf trader_typprice trader_ultosc trader_var trader_wclprice trader_willr trader_wma trait_exists trigger_error trim uasort ucfirst ucwords uksort umask uniqid unixtojd unlink unpack unregister_tick_function unserialize unset untaint uopz_add_function uopz_allow_exit uopz_backup uopz_compose uopz_copy uopz_del_function uopz_delete uopz_extend uopz_flags uopz_function uopz_get_exit_status uopz_get_hook uopz_get_mock uopz_get_property uopz_get_return uopz_get_static uopz_implement uopz_overload uopz_redefine uopz_rename uopz_restore uopz_set_hook uopz_set_mock uopz_set_property uopz_set_return uopz_set_static uopz_undefine uopz_unset_hook uopz_unset_mock uopz_unset_return urldecode urlencode use_soap_error_handler user_error usleep usort utf8_decode utf8_encode var_dump var_export var_representation variant_abs variant_add variant_and variant_cast variant_cat variant_cmp variant_date_from_timestamp variant_date_to_timestamp variant_div variant_eqv variant_fix variant_get_type variant_idiv variant_imp variant_int variant_mod variant_mul variant_neg variant_not variant_or variant_pow variant_round variant_set variant_set_type variant_sub variant_xor version_compare vfprintf virtual vprintf vsprintf wddx_add_vars wddx_deserialize wddx_packet_end wddx_packet_start wddx_serialize_value wddx_serialize_vars win32_continue_service win32_create_service win32_delete_service win32_get_last_control_message win32_pause_service win32_query_service_status win32_send_custom_control win32_set_service_exit_code win32_set_service_exit_mode win32_set_service_status win32_start_service win32_start_service_ctrl_dispatcher win32_stop_service wincache_fcache_fileinfo wincache_fcache_meminfo wincache_lock wincache_ocache_fileinfo wincache_ocache_meminfo wincache_refresh_if_changed wincache_rplist_fileinfo wincache_rplist_meminfo wincache_scache_info wincache_scache_meminfo wincache_ucache_add wincache_ucache_cas wincache_ucache_clear wincache_ucache_dec wincache_ucache_delete wincache_ucache_exists wincache_ucache_get wincache_ucache_inc wincache_ucache_info wincache_ucache_meminfo wincache_ucache_set wincache_unlock wordwrap xattr_get xattr_list xattr_remove xattr_set xattr_supported xdiff_file_bdiff xdiff_file_bdiff_size xdiff_file_bpatch xdiff_file_diff xdiff_file_diff_binary xdiff_file_merge3 xdiff_file_patch xdiff_file_patch_binary xdiff_file_rabdiff xdiff_string_bdiff xdiff_string_bdiff_size xdiff_string_bpatch xdiff_string_diff xdiff_string_diff_binary xdiff_string_merge3 xdiff_string_patch xdiff_string_patch_binary xdiff_string_rabdiff xhprof_disable xhprof_enable xhprof_sample_disable xhprof_sample_enable xml_error_string xml_get_current_byte_index xml_get_current_column_number xml_get_current_line_number xml_get_error_code xml_parse xml_parse_into_struct xml_parser_create xml_parser_create_ns xml_parser_free xml_parser_get_option xml_parser_set_option xml_set_character_data_handler xml_set_default_handler xml_set_element_handler xml_set_end_namespace_decl_handler xml_set_external_entity_ref_handler xml_set_notation_decl_handler xml_set_object xml_set_processing_instruction_handler xml_set_start_namespace_decl_handler xml_set_unparsed_entity_decl_handler xmlrpc_decode xmlrpc_decode_request xmlrpc_encode xmlrpc_encode_request xmlrpc_get_type xmlrpc_is_fault xmlrpc_parse_method_descriptions xmlrpc_server_add_introspection_data xmlrpc_server_call_method xmlrpc_server_create xmlrpc_server_destroy xmlrpc_server_register_introspection_callback xmlrpc_server_register_method xmlrpc_set_type yaml_emit yaml_emit_file yaml_parse yaml_parse_file yaml_parse_url yaz_addinfo yaz_ccl_conf yaz_ccl_parse yaz_close yaz_connect yaz_database yaz_element yaz_errno yaz_error yaz_es yaz_es_result yaz_get_option yaz_hits yaz_itemorder yaz_present yaz_range yaz_record yaz_scan yaz_scan_result yaz_schema yaz_search yaz_set_option yaz_sort yaz_syntax yaz_wait zend_thread_id zend_version zip_close zip_entry_close zip_entry_compressedsize zip_entry_compressionmethod zip_entry_filesize zip_entry_name zip_entry_open zip_entry_read zip_open zip_read zlib_decode zlib_encode zlib_get_coding_type zookeeper_dispatch`

var synStandardTokenPaths = []TokenType{
	TokenRoot,
	TokenText,
	TokenWhitespace,
	TokenEscape,
	TokenError,
	TokenOther,
	TokenKeyword,
	TokenKeywordConstant,
	TokenKeywordDeclaration,
	TokenKeywordNamespace,
	TokenKeywordPseudo,
	TokenKeywordReserved,
	TokenKeywordType,
	TokenName,
	TokenNameAttribute,
	TokenNameBuiltin,
	TokenNameBuiltinPseudo,
	TokenNameClass,
	TokenNameConstant,
	TokenNameDecorator,
	TokenNameEntity,
	TokenNameException,
	TokenNameFunction,
	TokenNameFunctionMagic,
	TokenNameProperty,
	TokenNameLabel,
	TokenNameNamespace,
	TokenNameOther,
	TokenNameTag,
	TokenNameVariable,
	TokenNameVariableClass,
	TokenNameVariableGlobal,
	TokenNameVariableInstance,
	TokenNameVariableMagic,
	TokenLiteral,
	TokenLiteralDate,
	TokenString,
	TokenStringAffix,
	TokenStringBacktick,
	TokenStringChar,
	TokenStringDelimiter,
	TokenStringDoc,
	TokenStringDouble,
	TokenStringEscape,
	TokenStringHeredoc,
	TokenStringInterpol,
	TokenStringOther,
	TokenStringRegex,
	TokenStringSingle,
	TokenStringSymbol,
	TokenNumber,
	TokenNumberBin,
	TokenNumberFloat,
	TokenNumberHex,
	TokenNumberInteger,
	TokenNumberIntegerLong,
	TokenNumberOct,
	TokenOperator,
	TokenOperatorWord,
	TokenPunctuation,
	TokenPunctuationMarker,
	TokenComment,
	TokenCommentHashbang,
	TokenCommentMultiline,
	TokenCommentPreproc,
	TokenCommentPreprocFile,
	TokenCommentSingle,
	TokenCommentSpecial,
	TokenGeneric,
	TokenGenericDeleted,
	TokenGenericEmph,
	TokenGenericError,
	TokenGenericHeading,
	TokenGenericInserted,
	TokenGenericOutput,
	TokenGenericPrompt,
	TokenGenericStrong,
	TokenGenericSubheading,
	TokenGenericEmphStrong,
	TokenGenericTraceback,
}

// pygmentsStyleData holds the resolved token styles of every built-in
// Pygments style (Pygments 2.21). Each entry is
// "Token.Path|color|bgcolor|flags" where flags is a subset of "biu".
// Tokens not listed have no color, no background and no attributes.
//
//nolint:gosec // G101 false positive: Pygments theme token tables are not credentials.
var pygmentsStyleData = map[string]pygmentsStyleDataEntry{
	`abap`:               {Background: synColorWhite, Tokens: `Token|||;Token.Comment|888888||i;Token.Comment.Special|888888||i;Token.Keyword|0000ff||;Token.Operator|||;Token.Operator.Word|0000ff||;Token.Name|000000||;Token.Literal|||;Token.Literal.Number|33aaff||;Token.Literal.String|55aa22||;Token.Error|FF0000||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|0000ff||;Token.Keyword.Declaration|0000ff||;Token.Keyword.Namespace|0000ff||;Token.Keyword.Pseudo|0000ff||;Token.Keyword.Reserved|0000ff||;Token.Keyword.Type|0000ff||;Token.Name.Attribute|000000||;Token.Name.Builtin|000000||;Token.Name.Builtin.Pseudo|000000||;Token.Name.Class|000000||;Token.Name.Constant|000000||;Token.Name.Decorator|000000||;Token.Name.Entity|000000||;Token.Name.Exception|000000||;Token.Name.Function|000000||;Token.Name.Function.Magic|000000||;Token.Name.Property|000000||;Token.Name.Label|000000||;Token.Name.Namespace|000000||;Token.Name.Other|000000||;Token.Name.Tag|000000||;Token.Name.Variable|000000||;Token.Name.Variable.Class|000000||;Token.Name.Variable.Global|000000||;Token.Name.Variable.Instance|000000||;Token.Name.Variable.Magic|000000||;Token.Literal.Date|||;Token.Literal.String.Affix|55aa22||;Token.Literal.String.Backtick|55aa22||;Token.Literal.String.Char|55aa22||;Token.Literal.String.Delimiter|55aa22||;Token.Literal.String.Doc|55aa22||;Token.Literal.String.Double|55aa22||;Token.Literal.String.Escape|55aa22||;Token.Literal.String.Heredoc|55aa22||;Token.Literal.String.Interpol|55aa22||;Token.Literal.String.Other|55aa22||;Token.Literal.String.Regex|55aa22||;Token.Literal.String.Single|55aa22||;Token.Literal.String.Symbol|55aa22||;Token.Literal.Number.Bin|33aaff||;Token.Literal.Number.Float|33aaff||;Token.Literal.Number.Hex|33aaff||;Token.Literal.Number.Integer|33aaff||;Token.Literal.Number.Integer.Long|33aaff||;Token.Literal.Number.Oct|33aaff||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|888888||i;Token.Comment.Multiline|888888||i;Token.Comment.Preproc|888888||i;Token.Comment.PreprocFile|888888||i;Token.Comment.Single|888888||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`algol`:              {Background: synColorWhite, Tokens: `Token|||;Token.Comment|888888||i;Token.Comment.Preproc|888888||b;Token.Comment.Special|888888||b;Token.Keyword|||bu;Token.Keyword.Declaration|||biu;Token.Name|||;Token.Name.Builtin|||bi;Token.Name.Builtin.Pseudo|||bi;Token.Name.Namespace|666666||bi;Token.Name.Class|666666||bi;Token.Name.Function|666666||bi;Token.Name.Variable|666666||bi;Token.Name.Constant|666666||bi;Token.Operator|||;Token.Operator.Word|||b;Token.Literal|||;Token.Literal.String|666666||i;Token.Error|||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|||bu;Token.Keyword.Namespace|||bu;Token.Keyword.Pseudo|||bu;Token.Keyword.Reserved|||bu;Token.Keyword.Type|||bu;Token.Name.Attribute|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function.Magic|666666||bi;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable.Class|666666||bi;Token.Name.Variable.Global|666666||bi;Token.Name.Variable.Instance|666666||bi;Token.Name.Variable.Magic|666666||bi;Token.Literal.Date|||;Token.Literal.String.Affix|666666||i;Token.Literal.String.Backtick|666666||i;Token.Literal.String.Char|666666||i;Token.Literal.String.Delimiter|666666||i;Token.Literal.String.Doc|666666||i;Token.Literal.String.Double|666666||i;Token.Literal.String.Escape|666666||i;Token.Literal.String.Heredoc|666666||i;Token.Literal.String.Interpol|666666||i;Token.Literal.String.Other|666666||i;Token.Literal.String.Regex|666666||i;Token.Literal.String.Single|666666||i;Token.Literal.String.Symbol|666666||i;Token.Literal.Number|||;Token.Literal.Number.Bin|||;Token.Literal.Number.Float|||;Token.Literal.Number.Hex|||;Token.Literal.Number.Integer|||;Token.Literal.Number.Integer.Long|||;Token.Literal.Number.Oct|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|888888||i;Token.Comment.Multiline|888888||i;Token.Comment.PreprocFile|888888||i;Token.Comment.Single|888888||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`algol_nu`:           {Background: synColorWhite, Tokens: `Token|||;Token.Comment|888888||i;Token.Comment.Preproc|888888||b;Token.Comment.Special|888888||b;Token.Keyword|||b;Token.Keyword.Declaration|||bi;Token.Name|||;Token.Name.Builtin|||bi;Token.Name.Builtin.Pseudo|||bi;Token.Name.Namespace|666666||bi;Token.Name.Class|666666||bi;Token.Name.Function|666666||bi;Token.Name.Variable|666666||bi;Token.Name.Constant|666666||bi;Token.Operator|||;Token.Operator.Word|||b;Token.Literal|||;Token.Literal.String|666666||i;Token.Error|||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|||b;Token.Keyword.Namespace|||b;Token.Keyword.Pseudo|||b;Token.Keyword.Reserved|||b;Token.Keyword.Type|||b;Token.Name.Attribute|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function.Magic|666666||bi;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable.Class|666666||bi;Token.Name.Variable.Global|666666||bi;Token.Name.Variable.Instance|666666||bi;Token.Name.Variable.Magic|666666||bi;Token.Literal.Date|||;Token.Literal.String.Affix|666666||i;Token.Literal.String.Backtick|666666||i;Token.Literal.String.Char|666666||i;Token.Literal.String.Delimiter|666666||i;Token.Literal.String.Doc|666666||i;Token.Literal.String.Double|666666||i;Token.Literal.String.Escape|666666||i;Token.Literal.String.Heredoc|666666||i;Token.Literal.String.Interpol|666666||i;Token.Literal.String.Other|666666||i;Token.Literal.String.Regex|666666||i;Token.Literal.String.Single|666666||i;Token.Literal.String.Symbol|666666||i;Token.Literal.Number|||;Token.Literal.Number.Bin|||;Token.Literal.Number.Float|||;Token.Literal.Number.Hex|||;Token.Literal.Number.Integer|||;Token.Literal.Number.Integer.Long|||;Token.Literal.Number.Oct|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|888888||i;Token.Comment.Multiline|888888||i;Token.Comment.PreprocFile|888888||i;Token.Comment.Single|888888||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`arduino`:            {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|||;Token.Error|a61717||;Token.Comment|95a5a6||;Token.Comment.Multiline|95a5a6||;Token.Comment.Preproc|728E00||;Token.Comment.Single|95a5a6||;Token.Comment.Special|95a5a6||;Token.Keyword|728E00||;Token.Keyword.Constant|00979D||;Token.Keyword.Declaration|728E00||;Token.Keyword.Namespace|728E00||;Token.Keyword.Pseudo|00979D||;Token.Keyword.Reserved|00979D||;Token.Keyword.Type|00979D||;Token.Operator|728E00||;Token.Operator.Word|728E00||;Token.Name|434f54||;Token.Name.Attribute|434f54||;Token.Name.Builtin|728E00||;Token.Name.Builtin.Pseudo|728E00||;Token.Name.Class|434f54||;Token.Name.Constant|434f54||;Token.Name.Decorator|434f54||;Token.Name.Entity|434f54||;Token.Name.Exception|434f54||;Token.Name.Function|D35400||;Token.Name.Property|434f54||;Token.Name.Label|434f54||;Token.Name.Namespace|434f54||;Token.Name.Other|728E00||;Token.Name.Tag|434f54||;Token.Name.Variable|434f54||;Token.Name.Variable.Class|434f54||;Token.Name.Variable.Global|434f54||;Token.Name.Variable.Instance|434f54||;Token.Literal|||;Token.Literal.Number|8A7B52||;Token.Literal.Number.Float|8A7B52||;Token.Literal.Number.Hex|8A7B52||;Token.Literal.Number.Integer|8A7B52||;Token.Literal.Number.Integer.Long|8A7B52||;Token.Literal.Number.Oct|8A7B52||;Token.Literal.String|7F8C8D||;Token.Literal.String.Backtick|7F8C8D||;Token.Literal.String.Char|7F8C8D||;Token.Literal.String.Doc|7F8C8D||;Token.Literal.String.Double|7F8C8D||;Token.Literal.String.Escape|7F8C8D||;Token.Literal.String.Heredoc|7F8C8D||;Token.Literal.String.Interpol|7F8C8D||;Token.Literal.String.Other|7F8C8D||;Token.Literal.String.Regex|7F8C8D||;Token.Literal.String.Single|7F8C8D||;Token.Literal.String.Symbol|7F8C8D||;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.Traceback|||;Token.Escape|||;Token.Other|||;Token.Name.Function.Magic|D35400||;Token.Name.Variable.Magic|434f54||;Token.Literal.Date|||;Token.Literal.String.Affix|7F8C8D||;Token.Literal.String.Delimiter|7F8C8D||;Token.Literal.Number.Bin|8A7B52||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|95a5a6||;Token.Comment.PreprocFile|95a5a6||;Token.Generic.EmphStrong|||`},
	`autumn`:             {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|aaaaaa||i;Token.Comment.Preproc|4c8317||;Token.Comment.Special|0000aa||i;Token.Keyword|0000aa||;Token.Keyword.Type|00aaaa||;Token.Operator|||;Token.Operator.Word|0000aa||;Token.Name|||;Token.Name.Builtin|00aaaa||;Token.Name.Function|00aa00||;Token.Name.Class|00aa00||u;Token.Name.Namespace|00aaaa||u;Token.Name.Variable|aa0000||;Token.Name.Constant|aa0000||;Token.Name.Entity|880000||b;Token.Name.Attribute|1e90ff||;Token.Name.Tag|1e90ff||b;Token.Name.Decorator|888888||;Token.Literal|||;Token.Literal.String|aa5500||;Token.Literal.String.Symbol|0000aa||;Token.Literal.String.Regex|009999||;Token.Literal.Number|009999||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|aa0000||;Token.Generic.Inserted|00aa00||;Token.Generic.Error|aa0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|555555||;Token.Generic.Output|888888||;Token.Generic.Traceback|aa0000||;Token.Error|FF0000|FFAAAA|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|0000aa||;Token.Keyword.Declaration|0000aa||;Token.Keyword.Namespace|0000aa||;Token.Keyword.Pseudo|0000aa||;Token.Keyword.Reserved|0000aa||;Token.Name.Builtin.Pseudo|00aaaa||;Token.Name.Exception|||;Token.Name.Function.Magic|00aa00||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Variable.Class|aa0000||;Token.Name.Variable.Global|aa0000||;Token.Name.Variable.Instance|aa0000||;Token.Name.Variable.Magic|aa0000||;Token.Literal.Date|||;Token.Literal.String.Affix|aa5500||;Token.Literal.String.Backtick|aa5500||;Token.Literal.String.Char|aa5500||;Token.Literal.String.Delimiter|aa5500||;Token.Literal.String.Doc|aa5500||;Token.Literal.String.Double|aa5500||;Token.Literal.String.Escape|aa5500||;Token.Literal.String.Heredoc|aa5500||;Token.Literal.String.Interpol|aa5500||;Token.Literal.String.Other|aa5500||;Token.Literal.String.Single|aa5500||;Token.Literal.Number.Bin|009999||;Token.Literal.Number.Float|009999||;Token.Literal.Number.Hex|009999||;Token.Literal.Number.Integer|009999||;Token.Literal.Number.Integer.Long|009999||;Token.Literal.Number.Oct|009999||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|aaaaaa||i;Token.Comment.Multiline|aaaaaa||i;Token.Comment.PreprocFile|aaaaaa||i;Token.Comment.Single|aaaaaa||i`},
	`borland`:            {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|008800||i;Token.Comment.Preproc|008080||;Token.Comment.Special|008800||b;Token.Literal|||;Token.Literal.String|0000FF||;Token.Literal.String.Char|800080||;Token.Literal.Number|0000FF||;Token.Keyword|000080||b;Token.Operator|||;Token.Operator.Word|||b;Token.Name|||;Token.Name.Tag|000080||b;Token.Name.Attribute|FF0000||;Token.Generic|||;Token.Generic.Heading|999999||;Token.Generic.Subheading|aaaaaa||;Token.Generic.Deleted|000000|ffdddd|;Token.Generic.Inserted|000000|ddffdd|;Token.Generic.Error|aa0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|555555||;Token.Generic.Output|888888||;Token.Generic.Traceback|aa0000||;Token.Error|a61717|e3d2d2|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|000080||b;Token.Keyword.Declaration|000080||b;Token.Keyword.Namespace|000080||b;Token.Keyword.Pseudo|000080||b;Token.Keyword.Reserved|000080||b;Token.Keyword.Type|000080||b;Token.Name.Builtin|||;Token.Name.Builtin.Pseudo|||;Token.Name.Class|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function|||;Token.Name.Function.Magic|||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|0000FF||;Token.Literal.String.Backtick|0000FF||;Token.Literal.String.Delimiter|0000FF||;Token.Literal.String.Doc|0000FF||;Token.Literal.String.Double|0000FF||;Token.Literal.String.Escape|0000FF||;Token.Literal.String.Heredoc|0000FF||;Token.Literal.String.Interpol|0000FF||;Token.Literal.String.Other|0000FF||;Token.Literal.String.Regex|0000FF||;Token.Literal.String.Single|0000FF||;Token.Literal.String.Symbol|0000FF||;Token.Literal.Number.Bin|0000FF||;Token.Literal.Number.Float|0000FF||;Token.Literal.Number.Hex|0000FF||;Token.Literal.Number.Integer|0000FF||;Token.Literal.Number.Integer.Long|0000FF||;Token.Literal.Number.Oct|0000FF||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|008800||i;Token.Comment.Multiline|008800||i;Token.Comment.PreprocFile|008800||i;Token.Comment.Single|008800||i`},
	`bw`:                 {Background: synColorWhite, Tokens: `Token|||;Token.Comment|||i;Token.Comment.Preproc|||;Token.Keyword|||b;Token.Keyword.Pseudo|||;Token.Keyword.Type|||;Token.Operator|||;Token.Operator.Word|||b;Token.Name|||;Token.Name.Class|||b;Token.Name.Namespace|||b;Token.Name.Exception|||b;Token.Name.Entity|||b;Token.Name.Tag|||b;Token.Literal|||;Token.Literal.String|||i;Token.Literal.String.Interpol|||bi;Token.Literal.String.Escape|||bi;Token.Generic|||;Token.Generic.Heading|||b;Token.Generic.Subheading|||b;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|||b;Token.Error|||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|||b;Token.Keyword.Declaration|||b;Token.Keyword.Namespace|||b;Token.Keyword.Reserved|||b;Token.Name.Attribute|||;Token.Name.Builtin|||;Token.Name.Builtin.Pseudo|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Function|||;Token.Name.Function.Magic|||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|||i;Token.Literal.String.Backtick|||i;Token.Literal.String.Char|||i;Token.Literal.String.Delimiter|||i;Token.Literal.String.Doc|||i;Token.Literal.String.Double|||i;Token.Literal.String.Heredoc|||i;Token.Literal.String.Other|||i;Token.Literal.String.Regex|||i;Token.Literal.String.Single|||i;Token.Literal.String.Symbol|||i;Token.Literal.Number|||;Token.Literal.Number.Bin|||;Token.Literal.Number.Float|||;Token.Literal.Number.Hex|||;Token.Literal.Number.Integer|||;Token.Literal.Number.Integer.Long|||;Token.Literal.Number.Oct|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|||i;Token.Comment.Multiline|||i;Token.Comment.PreprocFile|||i;Token.Comment.Single|||i;Token.Comment.Special|||i;Token.Generic.Deleted|||;Token.Generic.Error|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Traceback|||`},
	`coffee`:             {Background: `#262220`, Tokens: `Token|ddd0c0||;Token.Comment|70757A||;Token.Comment.Hashbang|8f9f9f||;Token.Comment.Preproc|fdd0c0||;Token.Comment.PreprocFile|c9b98f||;Token.Comment.Special|af5f5f||;Token.Error|af5f5f||;Token.Generic|ddd0c0||;Token.Generic.Deleted|bb6868||;Token.Generic.Emph|ddd0c0||i;Token.Generic.Error|af5f5f||;Token.Generic.Inserted|849155||;Token.Generic.Output|ddd0c0||;Token.Generic.Strong|ddd0c0||b;Token.Generic.Traceback|af5f5f||;Token.Keyword|919191||;Token.Keyword.Constant|875f5f||;Token.Keyword.Declaration|875f5f||;Token.Keyword.Namespace|875f5f||;Token.Keyword.Reserved|b46276||;Token.Keyword.Type|af875f||;Token.Literal|af875f||;Token.Name|ddd0c0||;Token.Name.Attribute|ddd0c0||;Token.Name.Builtin|ddd0c0||;Token.Name.Builtin.Pseudo|87afaf||;Token.Name.Class|875f5f||;Token.Name.Constant|af8787||;Token.Name.Decorator|fdd0c0||;Token.Name.Entity|ddd0c0||;Token.Name.Exception|877575||;Token.Name.Function|fdd0c0||;Token.Name.Function.Magic|fdd0c0||;Token.Name.Other|ddd0c0||;Token.Name.Property|dfaf87||;Token.Name.Tag|87afaf||;Token.Name.Variable|ddd0c0||;Token.Literal.Number|87afaf||;Token.Operator|878787||;Token.Operator.Word|878787||;Token.Punctuation|ddd0c0||;Token.Literal.String|c9b98f||;Token.Literal.String.Affix|dfaf87||;Token.Literal.String.Doc|878787||;Token.Literal.String.Escape|af5f5f||;Token.Literal.String.Interpol|af5f5f||;Token.Literal.String.Other|fdd0c0||;Token.Literal.String.Regex|af5f5f||;Token.Literal.String.Symbol|af5f5f||;Token.Text|ddd0c0||;Token.Text.Whitespace|ddd0c0||;Token.Escape|ddd0c0||;Token.Other|ddd0c0||;Token.Keyword.Pseudo|919191||;Token.Name.Label|ddd0c0||;Token.Name.Namespace|ddd0c0||;Token.Name.Variable.Class|ddd0c0||;Token.Name.Variable.Global|ddd0c0||;Token.Name.Variable.Instance|ddd0c0||;Token.Name.Variable.Magic|ddd0c0||;Token.Literal.Date|af875f||;Token.Literal.String.Backtick|c9b98f||;Token.Literal.String.Char|c9b98f||;Token.Literal.String.Delimiter|c9b98f||;Token.Literal.String.Double|c9b98f||;Token.Literal.String.Heredoc|c9b98f||;Token.Literal.String.Single|c9b98f||;Token.Literal.Number.Bin|87afaf||;Token.Literal.Number.Float|87afaf||;Token.Literal.Number.Hex|87afaf||;Token.Literal.Number.Integer|87afaf||;Token.Literal.Number.Integer.Long|87afaf||;Token.Literal.Number.Oct|87afaf||;Token.Punctuation.Marker|ddd0c0||;Token.Comment.Multiline|70757A||;Token.Comment.Single|70757A||;Token.Generic.Heading|ddd0c0||;Token.Generic.Prompt|ddd0c0||;Token.Generic.Subheading|ddd0c0||;Token.Generic.EmphStrong|ddd0c0||`},
	`colorful`:           {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|888888||;Token.Comment.Preproc|557799||;Token.Comment.Special|cc0000||b;Token.Keyword|008800||b;Token.Keyword.Pseudo|003388||b;Token.Keyword.Type|333399||b;Token.Operator|333333||;Token.Operator.Word|000000||b;Token.Name|||;Token.Name.Builtin|007020||;Token.Name.Function|0066BB||b;Token.Name.Class|BB0066||b;Token.Name.Namespace|0e84b5||b;Token.Name.Exception|FF0000||b;Token.Name.Variable|996633||;Token.Name.Variable.Instance|3333BB||;Token.Name.Variable.Class|336699||;Token.Name.Variable.Global|dd7700||b;Token.Name.Constant|003366||b;Token.Name.Label|997700||b;Token.Name.Entity|880000||b;Token.Name.Attribute|0000CC||;Token.Name.Tag|007700||;Token.Name.Decorator|555555||b;Token.Literal|||;Token.Literal.String||fff0f0|;Token.Literal.String.Char|0044DD||;Token.Literal.String.Doc|DD4422||;Token.Literal.String.Interpol||eeeeee|;Token.Literal.String.Escape|666666|fff0f0|b;Token.Literal.String.Regex|000000|fff0ff|;Token.Literal.String.Symbol|AA6600||;Token.Literal.String.Other|DD2200|fff0f0|;Token.Literal.Number|6600EE||b;Token.Literal.Number.Integer|0000DD||b;Token.Literal.Number.Float|6600EE||b;Token.Literal.Number.Hex|005588||b;Token.Literal.Number.Oct|4400EE||b;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|00A000||;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|c65d09||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|FF0000|FFAAAA|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|008800||b;Token.Keyword.Declaration|008800||b;Token.Keyword.Namespace|008800||b;Token.Keyword.Reserved|008800||b;Token.Name.Builtin.Pseudo|007020||;Token.Name.Function.Magic|0066BB||b;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Magic|996633||;Token.Literal.Date|||;Token.Literal.String.Affix||fff0f0|;Token.Literal.String.Backtick||fff0f0|;Token.Literal.String.Delimiter||fff0f0|;Token.Literal.String.Double||fff0f0|;Token.Literal.String.Heredoc||fff0f0|;Token.Literal.String.Single||fff0f0|;Token.Literal.Number.Bin|6600EE||b;Token.Literal.Number.Integer.Long|0000DD||b;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|888888||;Token.Comment.Multiline|888888||;Token.Comment.PreprocFile|888888||;Token.Comment.Single|888888||`},
	`default`:            {Background: `#f8f8f8`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|3D7B7B||i;Token.Comment.Preproc|9C6500||;Token.Keyword|008000||b;Token.Keyword.Pseudo|008000||;Token.Keyword.Type|B00040||;Token.Operator|666666||;Token.Operator.Word|AA22FF||b;Token.Name|||;Token.Name.Builtin|008000||;Token.Name.Function|0000FF||;Token.Name.Class|0000FF||b;Token.Name.Namespace|0000FF||b;Token.Name.Exception|CB3F38||b;Token.Name.Variable|19177C||;Token.Name.Constant|880000||;Token.Name.Label|767600||;Token.Name.Entity|717171||b;Token.Name.Attribute|687822||;Token.Name.Tag|008000||b;Token.Name.Decorator|AA22FF||;Token.Literal|||;Token.Literal.String|BA2121||;Token.Literal.String.Doc|BA2121||i;Token.Literal.String.Interpol|A45A77||b;Token.Literal.String.Escape|AA5D1F||b;Token.Literal.String.Regex|A45A77||;Token.Literal.String.Symbol|19177C||;Token.Literal.String.Other|008000||;Token.Literal.Number|666666||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|008400||;Token.Generic.Error|E40000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|000080||b;Token.Generic.Output|717171||;Token.Generic.Traceback|0044DD||;Token.Error|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|008000||b;Token.Keyword.Declaration|008000||b;Token.Keyword.Namespace|008000||b;Token.Keyword.Reserved|008000||b;Token.Name.Builtin.Pseudo|008000||;Token.Name.Function.Magic|0000FF||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|19177C||;Token.Name.Variable.Global|19177C||;Token.Name.Variable.Instance|19177C||;Token.Name.Variable.Magic|19177C||;Token.Literal.Date|||;Token.Literal.String.Affix|BA2121||;Token.Literal.String.Backtick|BA2121||;Token.Literal.String.Char|BA2121||;Token.Literal.String.Delimiter|BA2121||;Token.Literal.String.Double|BA2121||;Token.Literal.String.Heredoc|BA2121||;Token.Literal.String.Single|BA2121||;Token.Literal.Number.Bin|666666||;Token.Literal.Number.Float|666666||;Token.Literal.Number.Hex|666666||;Token.Literal.Number.Integer|666666||;Token.Literal.Number.Integer.Long|666666||;Token.Literal.Number.Oct|666666||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|3D7B7B||i;Token.Comment.Multiline|3D7B7B||i;Token.Comment.PreprocFile|3D7B7B||i;Token.Comment.Single|3D7B7B||i;Token.Comment.Special|3D7B7B||i`},
	`dracula`:            {Background: `#282a36`, Tokens: `Token|||;Token.Text|f8f8f2||;Token.Text.Whitespace|f8f8f2||;Token.Comment|6272a4||;Token.Comment.Preproc|ff79c6||;Token.Generic|f8f8f2||;Token.Generic.Deleted|8b080b||;Token.Generic.Emph|f8f8f2||u;Token.Generic.Heading|f8f8f2||b;Token.Generic.Inserted|f8f8f2||b;Token.Generic.Output|44475a||;Token.Generic.EmphStrong|f8f8f2||u;Token.Generic.Subheading|f8f8f2||b;Token.Error|f8f8f2||;Token.Keyword|ff79c6||;Token.Keyword.Constant|ff79c6||;Token.Keyword.Declaration|8be9fd||i;Token.Keyword.Type|8be9fd||;Token.Literal|f8f8f2||;Token.Name|f8f8f2||;Token.Name.Attribute|50fa7b||;Token.Name.Builtin|8be9fd||i;Token.Name.Builtin.Pseudo|f8f8f2||i;Token.Name.Class|50fa7b||;Token.Name.Function|50fa7b||;Token.Name.Label|8be9fd||i;Token.Name.Tag|ff79c6||;Token.Name.Variable|8be9fd||i;Token.Literal.Number|ffb86c||;Token.Operator|ff79c6||;Token.Other|f8f8f2||;Token.Punctuation|f8f8f2||;Token.Literal.String|bd93f9||;Token.Escape|||;Token.Keyword.Namespace|ff79c6||;Token.Keyword.Pseudo|ff79c6||;Token.Keyword.Reserved|ff79c6||;Token.Name.Constant|f8f8f2||;Token.Name.Decorator|f8f8f2||;Token.Name.Entity|f8f8f2||;Token.Name.Exception|f8f8f2||;Token.Name.Function.Magic|50fa7b||;Token.Name.Property|f8f8f2||;Token.Name.Namespace|f8f8f2||;Token.Name.Other|f8f8f2||;Token.Name.Variable.Class|8be9fd||i;Token.Name.Variable.Global|8be9fd||i;Token.Name.Variable.Instance|8be9fd||i;Token.Name.Variable.Magic|8be9fd||i;Token.Literal.Date|f8f8f2||;Token.Literal.String.Affix|bd93f9||;Token.Literal.String.Backtick|bd93f9||;Token.Literal.String.Char|bd93f9||;Token.Literal.String.Delimiter|bd93f9||;Token.Literal.String.Doc|bd93f9||;Token.Literal.String.Double|bd93f9||;Token.Literal.String.Escape|bd93f9||;Token.Literal.String.Heredoc|bd93f9||;Token.Literal.String.Interpol|bd93f9||;Token.Literal.String.Other|bd93f9||;Token.Literal.String.Regex|bd93f9||;Token.Literal.String.Single|bd93f9||;Token.Literal.String.Symbol|bd93f9||;Token.Literal.Number.Bin|ffb86c||;Token.Literal.Number.Float|ffb86c||;Token.Literal.Number.Hex|ffb86c||;Token.Literal.Number.Integer|ffb86c||;Token.Literal.Number.Integer.Long|ffb86c||;Token.Literal.Number.Oct|ffb86c||;Token.Operator.Word|ff79c6||;Token.Punctuation.Marker|f8f8f2||;Token.Comment.Hashbang|6272a4||;Token.Comment.Multiline|6272a4||;Token.Comment.PreprocFile|6272a4||;Token.Comment.Single|6272a4||;Token.Comment.Special|6272a4||;Token.Generic.Error|f8f8f2||;Token.Generic.Prompt|f8f8f2||;Token.Generic.Strong|f8f8f2||;Token.Generic.Traceback|f8f8f2||`},
	`emacs`:              {Background: `#f8f8f8`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|008800||i;Token.Comment.Preproc|008800||;Token.Comment.Special|008800||b;Token.Keyword|AA22FF||b;Token.Keyword.Pseudo|AA22FF||;Token.Keyword.Type|00BB00||b;Token.Operator|666666||;Token.Operator.Word|AA22FF||b;Token.Name|||;Token.Name.Builtin|AA22FF||;Token.Name.Function|00A000||;Token.Name.Class|0000FF||;Token.Name.Namespace|0000FF||b;Token.Name.Exception|D2413A||b;Token.Name.Variable|B8860B||;Token.Name.Constant|880000||;Token.Name.Label|A0A000||;Token.Name.Entity|999999||b;Token.Name.Attribute|BB4444||;Token.Name.Tag|008000||b;Token.Name.Decorator|AA22FF||;Token.Literal|||;Token.Literal.String|BB4444||;Token.Literal.String.Doc|BB4444||i;Token.Literal.String.Interpol|BB6688||b;Token.Literal.String.Escape|BB6622||b;Token.Literal.String.Regex|BB6688||;Token.Literal.String.Symbol|B8860B||;Token.Literal.String.Other|008000||;Token.Literal.Number|666666||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|00A000||;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|000080||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|AA22FF||b;Token.Keyword.Declaration|AA22FF||b;Token.Keyword.Namespace|AA22FF||b;Token.Keyword.Reserved|AA22FF||b;Token.Name.Builtin.Pseudo|AA22FF||;Token.Name.Function.Magic|00A000||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|B8860B||;Token.Name.Variable.Global|B8860B||;Token.Name.Variable.Instance|B8860B||;Token.Name.Variable.Magic|B8860B||;Token.Literal.Date|||;Token.Literal.String.Affix|BB4444||;Token.Literal.String.Backtick|BB4444||;Token.Literal.String.Char|BB4444||;Token.Literal.String.Delimiter|BB4444||;Token.Literal.String.Double|BB4444||;Token.Literal.String.Heredoc|BB4444||;Token.Literal.String.Single|BB4444||;Token.Literal.Number.Bin|666666||;Token.Literal.Number.Float|666666||;Token.Literal.Number.Hex|666666||;Token.Literal.Number.Integer|666666||;Token.Literal.Number.Integer.Long|666666||;Token.Literal.Number.Oct|666666||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|008800||i;Token.Comment.Multiline|008800||i;Token.Comment.PreprocFile|008800||i;Token.Comment.Single|008800||i`},
	`friendly`:           {Background: `#f0f0f0`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|60a0b0||i;Token.Comment.Preproc|007020||;Token.Comment.Special|60a0b0|fff0f0|;Token.Keyword|007020||b;Token.Keyword.Pseudo|007020||;Token.Keyword.Type|902000||;Token.Operator|666666||;Token.Operator.Word|007020||b;Token.Name|||;Token.Name.Builtin|007020||;Token.Name.Function|06287e||;Token.Name.Class|0e84b5||b;Token.Name.Namespace|0e84b5||b;Token.Name.Exception|007020||;Token.Name.Variable|bb60d5||;Token.Name.Constant|60add5||;Token.Name.Label|002070||b;Token.Name.Entity|d55537||b;Token.Name.Attribute|4070a0||;Token.Name.Tag|062873||b;Token.Name.Decorator|555555||b;Token.Literal|||;Token.Literal.String|4070a0||;Token.Literal.String.Doc|4070a0||i;Token.Literal.String.Interpol|70a0d0||i;Token.Literal.String.Escape|4070a0||b;Token.Literal.String.Regex|235388||;Token.Literal.String.Symbol|517918||;Token.Literal.String.Other|c65d09||;Token.Literal.Number|40a070||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|00A000||;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|c65d09||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|007020||b;Token.Keyword.Declaration|007020||b;Token.Keyword.Namespace|007020||b;Token.Keyword.Reserved|007020||b;Token.Name.Builtin.Pseudo|007020||;Token.Name.Function.Magic|06287e||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|bb60d5||;Token.Name.Variable.Global|bb60d5||;Token.Name.Variable.Instance|bb60d5||;Token.Name.Variable.Magic|bb60d5||;Token.Literal.Date|||;Token.Literal.String.Affix|4070a0||;Token.Literal.String.Backtick|4070a0||;Token.Literal.String.Char|4070a0||;Token.Literal.String.Delimiter|4070a0||;Token.Literal.String.Double|4070a0||;Token.Literal.String.Heredoc|4070a0||;Token.Literal.String.Single|4070a0||;Token.Literal.Number.Bin|40a070||;Token.Literal.Number.Float|40a070||;Token.Literal.Number.Hex|40a070||;Token.Literal.Number.Integer|40a070||;Token.Literal.Number.Integer.Long|40a070||;Token.Literal.Number.Oct|40a070||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|60a0b0||i;Token.Comment.Multiline|60a0b0||i;Token.Comment.PreprocFile|60a0b0||i;Token.Comment.Single|60a0b0||i`},
	`friendly_grayscale`: {Background: `#f0f0f0`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|959595||i;Token.Comment.Preproc|575757||;Token.Comment.Special|959595|F4F4F4|;Token.Keyword|575757||b;Token.Keyword.Pseudo|575757||;Token.Keyword.Type|4F4F4F||;Token.Operator|666666||;Token.Operator.Word|575757||b;Token.Name|||;Token.Name.Builtin|575757||;Token.Name.Function|3F3F3F||;Token.Name.Class|7E7E7E||b;Token.Name.Namespace|7E7E7E||b;Token.Name.Exception|575757||;Token.Name.Variable|9A9A9A||;Token.Name.Constant|A5A5A5||;Token.Name.Label|363636||b;Token.Name.Entity|848484||b;Token.Name.Attribute|707070||;Token.Name.Tag|3B3B3B||b;Token.Name.Decorator|555555||b;Token.Literal|||;Token.Literal.String|717171||;Token.Literal.String.Doc|717171||i;Token.Literal.String.Interpol|9F9F9F||i;Token.Literal.String.Escape|717171||b;Token.Literal.String.Regex|575757||;Token.Literal.String.Symbol|676767||;Token.Literal.String.Other|7E7E7E||;Token.Literal.Number|888888||;Token.Generic|||;Token.Generic.Heading|373737||b;Token.Generic.Subheading|5A5A5A||b;Token.Generic.Deleted|545454||;Token.Generic.Inserted|7D7D7D||;Token.Generic.Error|898989||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|7E7E7E||b;Token.Generic.Output|888888||;Token.Generic.Traceback|6D6D6D||;Token.Error|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|575757||b;Token.Keyword.Declaration|575757||b;Token.Keyword.Namespace|575757||b;Token.Keyword.Reserved|575757||b;Token.Name.Builtin.Pseudo|575757||;Token.Name.Function.Magic|3F3F3F||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|9A9A9A||;Token.Name.Variable.Global|9A9A9A||;Token.Name.Variable.Instance|9A9A9A||;Token.Name.Variable.Magic|9A9A9A||;Token.Literal.Date|||;Token.Literal.String.Affix|717171||;Token.Literal.String.Backtick|717171||;Token.Literal.String.Char|717171||;Token.Literal.String.Delimiter|717171||;Token.Literal.String.Double|717171||;Token.Literal.String.Heredoc|717171||;Token.Literal.String.Single|717171||;Token.Literal.Number.Bin|888888||;Token.Literal.Number.Float|888888||;Token.Literal.Number.Hex|888888||;Token.Literal.Number.Integer|888888||;Token.Literal.Number.Integer.Long|888888||;Token.Literal.Number.Oct|888888||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|959595||i;Token.Comment.Multiline|959595||i;Token.Comment.PreprocFile|959595||i;Token.Comment.Single|959595||i`},
	`fruity`:             {Background: `#111111`, Tokens: `Token|ffffff||;Token.Text|ffffff||;Token.Text.Whitespace|888888||;Token.Generic|ffffff||;Token.Generic.Output|444444|222222|;Token.Keyword|fb660a||b;Token.Keyword.Pseudo|fb660a||;Token.Literal|ffffff||;Token.Literal.Number|0086f7||b;Token.Name|ffffff||;Token.Name.Tag|fb660a||b;Token.Name.Variable|fb660a||;Token.Comment|008800|0f140f|i;Token.Name.Attribute|ff0086||b;Token.Literal.String|0086d2||;Token.Name.Function|ff0086||b;Token.Generic.Heading|ffffff||b;Token.Keyword.Type|cdcaa9||b;Token.Generic.Subheading|ffffff||b;Token.Name.Constant|0086d2||;Token.Comment.Preproc|ff0007|0f140f|bi;Token.Escape|ffffff||;Token.Error|ffffff||;Token.Other|ffffff||;Token.Keyword.Constant|fb660a||b;Token.Keyword.Declaration|fb660a||b;Token.Keyword.Namespace|fb660a||b;Token.Keyword.Reserved|fb660a||b;Token.Name.Builtin|ffffff||;Token.Name.Builtin.Pseudo|ffffff||;Token.Name.Class|ffffff||;Token.Name.Decorator|ffffff||;Token.Name.Entity|ffffff||;Token.Name.Exception|ffffff||;Token.Name.Function.Magic|ff0086||b;Token.Name.Property|ffffff||;Token.Name.Label|ffffff||;Token.Name.Namespace|ffffff||;Token.Name.Other|ffffff||;Token.Name.Variable.Class|fb660a||;Token.Name.Variable.Global|fb660a||;Token.Name.Variable.Instance|fb660a||;Token.Name.Variable.Magic|fb660a||;Token.Literal.Date|ffffff||;Token.Literal.String.Affix|0086d2||;Token.Literal.String.Backtick|0086d2||;Token.Literal.String.Char|0086d2||;Token.Literal.String.Delimiter|0086d2||;Token.Literal.String.Doc|0086d2||;Token.Literal.String.Double|0086d2||;Token.Literal.String.Escape|0086d2||;Token.Literal.String.Heredoc|0086d2||;Token.Literal.String.Interpol|0086d2||;Token.Literal.String.Other|0086d2||;Token.Literal.String.Regex|0086d2||;Token.Literal.String.Single|0086d2||;Token.Literal.String.Symbol|0086d2||;Token.Literal.Number.Bin|0086f7||b;Token.Literal.Number.Float|0086f7||b;Token.Literal.Number.Hex|0086f7||b;Token.Literal.Number.Integer|0086f7||b;Token.Literal.Number.Integer.Long|0086f7||b;Token.Literal.Number.Oct|0086f7||b;Token.Operator|ffffff||;Token.Operator.Word|ffffff||;Token.Punctuation|ffffff||;Token.Punctuation.Marker|ffffff||;Token.Comment.Hashbang|008800|0f140f|i;Token.Comment.Multiline|008800|0f140f|i;Token.Comment.PreprocFile|008800|0f140f|i;Token.Comment.Single|008800|0f140f|i;Token.Comment.Special|008800|0f140f|i;Token.Generic.Deleted|ffffff||;Token.Generic.Emph|ffffff||;Token.Generic.Error|ffffff||;Token.Generic.Inserted|ffffff||;Token.Generic.Prompt|ffffff||;Token.Generic.Strong|ffffff||;Token.Generic.EmphStrong|ffffff||;Token.Generic.Traceback|ffffff||`},
	`github-dark`:        {Background: `#0d1117`, Tokens: `Token|e6edf3||;Token.Error|f85149||;Token.Keyword|ff7b72||;Token.Keyword.Constant|79c0ff||;Token.Keyword.Pseudo|79c0ff||;Token.Name|e6edf3||;Token.Name.Class|f0883e||b;Token.Name.Constant|79c0ff||b;Token.Name.Decorator|d2a8ff||b;Token.Name.Entity|ffa657||;Token.Name.Exception|f0883e||b;Token.Name.Function|d2a8ff||b;Token.Name.Label|79c0ff||b;Token.Name.Namespace|ff7b72||;Token.Name.Property|79c0ff||;Token.Name.Tag|7ee787||;Token.Name.Variable|79c0ff||;Token.Literal|a5d6ff||;Token.Literal.Date|79c0ff||;Token.Literal.String|a5d6ff||;Token.Literal.String.Affix|79c0ff||;Token.Literal.String.Delimiter|79c0ff||;Token.Literal.String.Escape|79c0ff||;Token.Literal.String.Heredoc|79c0ff||;Token.Literal.String.Regex|79c0ff||;Token.Literal.Number|a5d6ff||;Token.Comment|8b949e||i;Token.Comment.Preproc|8b949e||bi;Token.Comment.Special|8b949e||bi;Token.Operator|ff7b72||b;Token.Generic|e6edf3||;Token.Generic.Deleted|ffa198|490202|;Token.Generic.Emph|e6edf3||i;Token.Generic.Error|ffa198||;Token.Generic.Heading|79c0ff||b;Token.Generic.Inserted|56d364|0f5323|;Token.Generic.Output|8b949e||;Token.Generic.Prompt|8b949e||;Token.Generic.Strong|e6edf3||b;Token.Generic.EmphStrong|e6edf3||bi;Token.Generic.Subheading|79c0ff||;Token.Generic.Traceback|ff7b72||;Token.Generic.Underline|e6edf3||u;Token.Text|e6edf3||;Token.Text.Whitespace|6e7681||;Token.Escape|e6edf3||;Token.Other|e6edf3||;Token.Keyword.Declaration|ff7b72||;Token.Keyword.Namespace|ff7b72||;Token.Keyword.Reserved|ff7b72||;Token.Keyword.Type|ff7b72||;Token.Name.Attribute|e6edf3||;Token.Name.Builtin|e6edf3||;Token.Name.Builtin.Pseudo|e6edf3||;Token.Name.Function.Magic|d2a8ff||b;Token.Name.Other|e6edf3||;Token.Name.Variable.Class|79c0ff||;Token.Name.Variable.Global|79c0ff||;Token.Name.Variable.Instance|79c0ff||;Token.Name.Variable.Magic|79c0ff||;Token.Literal.String.Backtick|a5d6ff||;Token.Literal.String.Char|a5d6ff||;Token.Literal.String.Doc|a5d6ff||;Token.Literal.String.Double|a5d6ff||;Token.Literal.String.Interpol|a5d6ff||;Token.Literal.String.Other|a5d6ff||;Token.Literal.String.Single|a5d6ff||;Token.Literal.String.Symbol|a5d6ff||;Token.Literal.Number.Bin|a5d6ff||;Token.Literal.Number.Float|a5d6ff||;Token.Literal.Number.Hex|a5d6ff||;Token.Literal.Number.Integer|a5d6ff||;Token.Literal.Number.Integer.Long|a5d6ff||;Token.Literal.Number.Oct|a5d6ff||;Token.Operator.Word|ff7b72||b;Token.Punctuation|e6edf3||;Token.Punctuation.Marker|e6edf3||;Token.Comment.Hashbang|8b949e||i;Token.Comment.Multiline|8b949e||i;Token.Comment.PreprocFile|8b949e||i;Token.Comment.Single|8b949e||i`},
	`gruvbox-dark`:       {Background: `#282828`, Tokens: `Token|dddddd||;Token.Comment|928374||i;Token.Comment.PreProc|8ec07c||i;Token.Comment.Special|ebdbb2||bi;Token.Keyword|fb4934||;Token.Operator|dddddd||;Token.Operator.Word|fb4934||;Token.Literal|dddddd||;Token.Literal.String|b8bb26||;Token.Literal.String.Escape|fe8019||;Token.Literal.Number|d3869b||;Token.Name|dddddd||;Token.Name.Builtin|fe8019||;Token.Name.Variable|83a598||;Token.Name.Constant|d3869b||;Token.Name.Class|8ec07c||;Token.Name.Function|8ec07c||;Token.Name.Namespace|8ec07c||;Token.Name.Exception|fb4934||;Token.Name.Tag|8ec07c||;Token.Name.Attribute|fabd2f||;Token.Name.Decorator|fb4934||;Token.Generic|dddddd||;Token.Generic.Heading|ebdbb2||b;Token.Generic.Subheading|ebdbb2||u;Token.Generic.Deleted|282828|fb4934|;Token.Generic.Inserted|282828|b8bb26|;Token.Generic.Error|fb4934||;Token.Generic.Emph|dddddd||i;Token.Generic.Strong|dddddd||b;Token.Generic.EmphStrong|dddddd||bi;Token.Generic.Prompt|a89984||;Token.Generic.Output|f2e5bc||;Token.Generic.Traceback|fb4934||;Token.Error|282828|fb4934|;Token.Text|dddddd||;Token.Text.Whitespace|dddddd||;Token.Escape|dddddd||;Token.Other|dddddd||;Token.Keyword.Constant|fb4934||;Token.Keyword.Declaration|fb4934||;Token.Keyword.Namespace|fb4934||;Token.Keyword.Pseudo|fb4934||;Token.Keyword.Reserved|fb4934||;Token.Keyword.Type|fb4934||;Token.Name.Builtin.Pseudo|fe8019||;Token.Name.Entity|dddddd||;Token.Name.Function.Magic|8ec07c||;Token.Name.Property|dddddd||;Token.Name.Label|dddddd||;Token.Name.Other|dddddd||;Token.Name.Variable.Class|83a598||;Token.Name.Variable.Global|83a598||;Token.Name.Variable.Instance|83a598||;Token.Name.Variable.Magic|83a598||;Token.Literal.Date|dddddd||;Token.Literal.String.Affix|b8bb26||;Token.Literal.String.Backtick|b8bb26||;Token.Literal.String.Char|b8bb26||;Token.Literal.String.Delimiter|b8bb26||;Token.Literal.String.Doc|b8bb26||;Token.Literal.String.Double|b8bb26||;Token.Literal.String.Heredoc|b8bb26||;Token.Literal.String.Interpol|b8bb26||;Token.Literal.String.Other|b8bb26||;Token.Literal.String.Regex|b8bb26||;Token.Literal.String.Single|b8bb26||;Token.Literal.String.Symbol|b8bb26||;Token.Literal.Number.Bin|d3869b||;Token.Literal.Number.Float|d3869b||;Token.Literal.Number.Hex|d3869b||;Token.Literal.Number.Integer|d3869b||;Token.Literal.Number.Integer.Long|d3869b||;Token.Literal.Number.Oct|d3869b||;Token.Punctuation|dddddd||;Token.Punctuation.Marker|dddddd||;Token.Comment.Hashbang|928374||i;Token.Comment.Multiline|928374||i;Token.Comment.Preproc|928374||i;Token.Comment.PreprocFile|928374||i;Token.Comment.Single|928374||i`},
	`gruvbox-light`:      {Background: `#fbf1c7`, Tokens: `Token|||;Token.Comment|928374||i;Token.Comment.PreProc|427b58||i;Token.Comment.Special|3c3836||bi;Token.Keyword|9d0006||;Token.Operator|||;Token.Operator.Word|9d0006||;Token.Literal|||;Token.Literal.String|79740e||;Token.Literal.String.Escape|af3a03||;Token.Literal.Number|8f3f71||;Token.Name|||;Token.Name.Builtin|af3a03||;Token.Name.Variable|076678||;Token.Name.Constant|8f3f71||;Token.Name.Class|427b58||;Token.Name.Function|427b58||;Token.Name.Namespace|427b58||;Token.Name.Exception|9d0006||;Token.Name.Tag|427b58||;Token.Name.Attribute|b57614||;Token.Name.Decorator|9d0006||;Token.Generic|||;Token.Generic.Heading|3c3836||b;Token.Generic.Subheading|3c3836||u;Token.Generic.Deleted|fbf1c7|9d0006|;Token.Generic.Inserted|fbf1c7|79740e|;Token.Generic.Error|9d0006||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.Prompt|7c6f64||;Token.Generic.Output|32302f||;Token.Generic.Traceback|9d0006||;Token.Error|fbf1c7|9d0006|;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|9d0006||;Token.Keyword.Declaration|9d0006||;Token.Keyword.Namespace|9d0006||;Token.Keyword.Pseudo|9d0006||;Token.Keyword.Reserved|9d0006||;Token.Keyword.Type|9d0006||;Token.Name.Builtin.Pseudo|af3a03||;Token.Name.Entity|||;Token.Name.Function.Magic|427b58||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Variable.Class|076678||;Token.Name.Variable.Global|076678||;Token.Name.Variable.Instance|076678||;Token.Name.Variable.Magic|076678||;Token.Literal.Date|||;Token.Literal.String.Affix|79740e||;Token.Literal.String.Backtick|79740e||;Token.Literal.String.Char|79740e||;Token.Literal.String.Delimiter|79740e||;Token.Literal.String.Doc|79740e||;Token.Literal.String.Double|79740e||;Token.Literal.String.Heredoc|79740e||;Token.Literal.String.Interpol|79740e||;Token.Literal.String.Other|79740e||;Token.Literal.String.Regex|79740e||;Token.Literal.String.Single|79740e||;Token.Literal.String.Symbol|79740e||;Token.Literal.Number.Bin|8f3f71||;Token.Literal.Number.Float|8f3f71||;Token.Literal.Number.Hex|8f3f71||;Token.Literal.Number.Integer|8f3f71||;Token.Literal.Number.Integer.Long|8f3f71||;Token.Literal.Number.Oct|8f3f71||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|928374||i;Token.Comment.Multiline|928374||i;Token.Comment.Preproc|928374||i;Token.Comment.PreprocFile|928374||i;Token.Comment.Single|928374||i;Token.Generic.EmphStrong|||`},
	synAliasIgor:         {Background: synColorWhite, Tokens: `Token|||;Token.Comment|FF0000||i;Token.Keyword|0000FF||;Token.Name|||;Token.Name.Function|C34E00||;Token.Name.Decorator|CC00A3||;Token.Name.Class|007575||;Token.Literal|||;Token.Literal.String|009C00||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Error|||;Token.Other|||;Token.Keyword.Constant|0000FF||;Token.Keyword.Declaration|0000FF||;Token.Keyword.Namespace|0000FF||;Token.Keyword.Pseudo|0000FF||;Token.Keyword.Reserved|0000FF||;Token.Keyword.Type|0000FF||;Token.Name.Attribute|||;Token.Name.Builtin|||;Token.Name.Builtin.Pseudo|||;Token.Name.Constant|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function.Magic|C34E00||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|009C00||;Token.Literal.String.Backtick|009C00||;Token.Literal.String.Char|009C00||;Token.Literal.String.Delimiter|009C00||;Token.Literal.String.Doc|009C00||;Token.Literal.String.Double|009C00||;Token.Literal.String.Escape|009C00||;Token.Literal.String.Heredoc|009C00||;Token.Literal.String.Interpol|009C00||;Token.Literal.String.Other|009C00||;Token.Literal.String.Regex|009C00||;Token.Literal.String.Single|009C00||;Token.Literal.String.Symbol|009C00||;Token.Literal.Number|||;Token.Literal.Number.Bin|||;Token.Literal.Number.Float|||;Token.Literal.Number.Hex|||;Token.Literal.Number.Integer|||;Token.Literal.Number.Integer.Long|||;Token.Literal.Number.Oct|||;Token.Operator|||;Token.Operator.Word|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|FF0000||i;Token.Comment.Multiline|FF0000||i;Token.Comment.Preproc|FF0000||i;Token.Comment.PreprocFile|FF0000||i;Token.Comment.Single|FF0000||i;Token.Comment.Special|FF0000||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`inkpot`:             {Background: `#1e1e27`, Tokens: `Token|||;Token.Text|cfbfad||;Token.Other|cfbfad||;Token.Text.Whitespace|434357||;Token.Comment|cd8b00||;Token.Comment.Preproc|409090||;Token.Comment.PreprocFile|ffcd8b|404040|;Token.Comment.Special|808bed||;Token.Keyword|808bed||;Token.Keyword.Pseudo|808bed||;Token.Keyword.Type|ff8bff||;Token.Operator|666666||;Token.Punctuation|cfbfad||;Token.Name|cfbfad||;Token.Name.Attribute|cfbfad||;Token.Name.Builtin|808bed||;Token.Name.Builtin.Pseudo|ffff00||;Token.Name.Class|ff8bff||;Token.Name.Constant|409090||;Token.Name.Decorator|409090||;Token.Name.Exception|ff0000||;Token.Name.Function|c080d0||;Token.Name.Label|808bed||;Token.Name.Namespace|ff0000||;Token.Name.Variable|cfbfad||;Token.Literal|||;Token.Literal.String|ffcd8b|404040|;Token.Literal.String.Doc|808bed|404040|;Token.Literal.Number|f0ad6d||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|00A000||;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|000080||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|ffffff|6e2e2e|;Token.Escape|||;Token.Keyword.Constant|808bed||;Token.Keyword.Declaration|808bed||;Token.Keyword.Namespace|808bed||;Token.Keyword.Reserved|808bed||;Token.Name.Entity|cfbfad||;Token.Name.Function.Magic|c080d0||;Token.Name.Property|cfbfad||;Token.Name.Other|cfbfad||;Token.Name.Tag|cfbfad||;Token.Name.Variable.Class|cfbfad||;Token.Name.Variable.Global|cfbfad||;Token.Name.Variable.Instance|cfbfad||;Token.Name.Variable.Magic|cfbfad||;Token.Literal.Date|||;Token.Literal.String.Affix|ffcd8b|404040|;Token.Literal.String.Backtick|ffcd8b|404040|;Token.Literal.String.Char|ffcd8b|404040|;Token.Literal.String.Delimiter|ffcd8b|404040|;Token.Literal.String.Double|ffcd8b|404040|;Token.Literal.String.Escape|ffcd8b|404040|;Token.Literal.String.Heredoc|ffcd8b|404040|;Token.Literal.String.Interpol|ffcd8b|404040|;Token.Literal.String.Other|ffcd8b|404040|;Token.Literal.String.Regex|ffcd8b|404040|;Token.Literal.String.Single|ffcd8b|404040|;Token.Literal.String.Symbol|ffcd8b|404040|;Token.Literal.Number.Bin|f0ad6d||;Token.Literal.Number.Float|f0ad6d||;Token.Literal.Number.Hex|f0ad6d||;Token.Literal.Number.Integer|f0ad6d||;Token.Literal.Number.Integer.Long|f0ad6d||;Token.Literal.Number.Oct|f0ad6d||;Token.Operator.Word|666666||;Token.Punctuation.Marker|cfbfad||;Token.Comment.Hashbang|cd8b00||;Token.Comment.Multiline|cd8b00||;Token.Comment.Single|cd8b00||`},
	`lightbulb`:          {Background: `#1d2331`, Tokens: `Token|d4d2c8||;Token.Comment|7e8aa1||;Token.Comment.Hashbang|f88f7f||i;Token.Comment.Preproc|FFAD66||b;Token.Comment.Special|7e8aa1||i;Token.Error|f88f7f||;Token.Generic|d4d2c8||;Token.Generic.Deleted|f88f7f|3d1e20|;Token.Generic.Emph|d4d2c8||i;Token.Generic.Error|f88f7f||;Token.Generic.Inserted|6ad4af|19362c|;Token.Generic.Output|7e8aa1||;Token.Generic.Strong|d4d2c8||b;Token.Generic.Traceback|f88f7f||;Token.Keyword|FFAD66||;Token.Keyword.Constant|FFAD66||;Token.Keyword.Declaration|FFAD66||;Token.Keyword.Namespace|FFAD66||;Token.Keyword.Reserved|FFAD66||;Token.Keyword.Type|73D0FF||;Token.Literal|D5FF80||;Token.Name|d4d2c8||;Token.Name.Attribute|FFD173||;Token.Name.Builtin|FFD173||;Token.Name.Builtin.Pseudo|5CCFE6||;Token.Name.Class|73D0FF||;Token.Name.Constant|FFD173||;Token.Name.Decorator|7e8aa1||bi;Token.Name.Entity|95E6CB||;Token.Name.Exception|73D0FF||;Token.Name.Function|FFD173||;Token.Name.Function.Magic|FFD173||;Token.Name.Other|d4d2c8||;Token.Name.Property|FFD173||;Token.Name.Tag|5CCFE6||;Token.Name.Variable|d4d2c8||;Token.Literal.Number|DFBFFF||;Token.Operator|FFAD66||;Token.Operator.Word|FFAD66||;Token.Punctuation|d4d2c8||;Token.Literal.String|D5FF80||;Token.Literal.String.Affix|F29E74||;Token.Literal.String.Doc|7e8aa1||;Token.Literal.String.Escape|95E6CB||;Token.Literal.String.Interpol|95E6CB||;Token.Literal.String.Other|95E6CB||;Token.Literal.String.Regex|95E6CB||;Token.Literal.String.Symbol|DFBFFF||;Token.Text|d4d2c8||;Token.Text.Whitespace|d4d2c8||;Token.Escape|d4d2c8||;Token.Other|d4d2c8||;Token.Keyword.Pseudo|FFAD66||;Token.Name.Label|d4d2c8||;Token.Name.Namespace|d4d2c8||;Token.Name.Variable.Class|d4d2c8||;Token.Name.Variable.Global|d4d2c8||;Token.Name.Variable.Instance|d4d2c8||;Token.Name.Variable.Magic|d4d2c8||;Token.Literal.Date|D5FF80||;Token.Literal.String.Backtick|D5FF80||;Token.Literal.String.Char|D5FF80||;Token.Literal.String.Delimiter|D5FF80||;Token.Literal.String.Double|D5FF80||;Token.Literal.String.Heredoc|D5FF80||;Token.Literal.String.Single|D5FF80||;Token.Literal.Number.Bin|DFBFFF||;Token.Literal.Number.Float|DFBFFF||;Token.Literal.Number.Hex|DFBFFF||;Token.Literal.Number.Integer|DFBFFF||;Token.Literal.Number.Integer.Long|DFBFFF||;Token.Literal.Number.Oct|DFBFFF||;Token.Punctuation.Marker|d4d2c8||;Token.Comment.Multiline|7e8aa1||;Token.Comment.PreprocFile|7e8aa1||;Token.Comment.Single|7e8aa1||;Token.Generic.Heading|d4d2c8||;Token.Generic.Prompt|d4d2c8||;Token.Generic.Subheading|d4d2c8||;Token.Generic.EmphStrong|d4d2c8||`},
	`lilypond`:           {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Keyword|||b;Token.Comment|A3AAB2||i;Token.Literal|||;Token.Literal.String|AB0909||;Token.Literal.String.Escape|C46C6C||;Token.Literal.String.Symbol|||;Token.Pitch|||;Token.Literal.Number|976806||;Token.ChordModifier|976806||;Token.Name|||;Token.Name.Lvalue|08547A||;Token.Name.BackslashReference|08547A||;Token.Name.Builtin|||;Token.Name.Builtin.MusicCommand|08547A||b;Token.Name.Builtin.PaperVariable|6C5A05||b;Token.Name.Builtin.HeaderVariable|6C5A05||b;Token.Name.Builtin.MusicFunction|08547A||b;Token.Name.Builtin.Clef|08547A||b;Token.Name.Builtin.Scale|08547A||b;Token.Name.Builtin.RepeatType|08547A||;Token.Name.Builtin.Dynamic|68175A||;Token.Name.Builtin.Articulation|68175A||;Token.Name.Builtin.SchemeFunction|A83401||b;Token.Name.Builtin.SchemeBuiltin|||b;Token.Name.Builtin.MarkupCommand|831E71||b;Token.Name.Builtin.Context|038B8B||b;Token.Name.Builtin.ContextProperty|038B8B||;Token.Name.Builtin.Grob|0C7441||b;Token.Name.Builtin.GrobProperty|0C7441||;Token.Name.Builtin.Translator|6200A4||b;Token.Text.Whitespace|||;Token.Escape|||;Token.Error|||;Token.Other|||;Token.Keyword.Constant|||b;Token.Keyword.Declaration|||b;Token.Keyword.Namespace|||b;Token.Keyword.Pseudo|||b;Token.Keyword.Reserved|||b;Token.Keyword.Type|||b;Token.Name.Attribute|||;Token.Name.Builtin.Pseudo|||;Token.Name.Class|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function|||;Token.Name.Function.Magic|||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|AB0909||;Token.Literal.String.Backtick|AB0909||;Token.Literal.String.Char|AB0909||;Token.Literal.String.Delimiter|AB0909||;Token.Literal.String.Doc|AB0909||;Token.Literal.String.Double|AB0909||;Token.Literal.String.Heredoc|AB0909||;Token.Literal.String.Interpol|AB0909||;Token.Literal.String.Other|AB0909||;Token.Literal.String.Regex|AB0909||;Token.Literal.String.Single|AB0909||;Token.Literal.Number.Bin|976806||;Token.Literal.Number.Float|976806||;Token.Literal.Number.Hex|976806||;Token.Literal.Number.Integer|976806||;Token.Literal.Number.Integer.Long|976806||;Token.Literal.Number.Oct|976806||;Token.Operator|||;Token.Operator.Word|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|A3AAB2||i;Token.Comment.Multiline|A3AAB2||i;Token.Comment.Preproc|A3AAB2||i;Token.Comment.PreprocFile|A3AAB2||i;Token.Comment.Single|A3AAB2||i;Token.Comment.Special|A3AAB2||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`lovelace`:           {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|a89028||;Token.Comment|888888||i;Token.Comment.Hashbang|287088||i;Token.Comment.Multiline|888888||i;Token.Comment.Preproc|289870||;Token.Keyword|2838b0||;Token.Keyword.Constant|444444||i;Token.Keyword.Declaration|2838b0||i;Token.Keyword.Type|2838b0||i;Token.Operator|666666||;Token.Operator.Word|a848a8||;Token.Punctuation|888888||;Token.Name|||;Token.Name.Attribute|388038||;Token.Name.Builtin|388038||;Token.Name.Builtin.Pseudo|388038||i;Token.Name.Class|287088||;Token.Name.Constant|b85820||;Token.Name.Decorator|287088||;Token.Name.Entity|709030||;Token.Name.Exception|908828||;Token.Name.Function|785840||;Token.Name.Function.Magic|b85820||;Token.Name.Label|289870||;Token.Name.Namespace|289870||;Token.Name.Tag|2838b0||;Token.Name.Variable|b04040||;Token.Name.Variable.Global|908828||;Token.Name.Variable.Magic|b85820||;Token.Literal|||;Token.Literal.String|b83838||;Token.Literal.String.Affix|444444||;Token.Literal.String.Char|a848a8||;Token.Literal.String.Delimiter|b85820||;Token.Literal.String.Doc|b85820||i;Token.Literal.String.Escape|709030||;Token.Literal.String.Interpol|b83838||u;Token.Literal.String.Other|a848a8||;Token.Literal.String.Regex|a848a8||;Token.Literal.Number|444444||;Token.Generic|||;Token.Generic.Deleted|c02828||;Token.Generic.Emph|||i;Token.Generic.Error|c02828||;Token.Generic.Heading|666666||;Token.Generic.Subheading|444444||;Token.Generic.Inserted|388038||;Token.Generic.Output|666666||;Token.Generic.Prompt|444444||;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Traceback|2838b0||;Token.Error||a848a8|;Token.Escape|||;Token.Other|||;Token.Keyword.Namespace|2838b0||;Token.Keyword.Pseudo|2838b0||;Token.Keyword.Reserved|2838b0||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|b04040||;Token.Name.Variable.Instance|b04040||;Token.Literal.Date|||;Token.Literal.String.Backtick|b83838||;Token.Literal.String.Double|b83838||;Token.Literal.String.Heredoc|b83838||;Token.Literal.String.Single|b83838||;Token.Literal.String.Symbol|b83838||;Token.Literal.Number.Bin|444444||;Token.Literal.Number.Float|444444||;Token.Literal.Number.Hex|444444||;Token.Literal.Number.Integer|444444||;Token.Literal.Number.Integer.Long|444444||;Token.Literal.Number.Oct|444444||;Token.Punctuation.Marker|888888||;Token.Comment.PreprocFile|888888||i;Token.Comment.Single|888888||i;Token.Comment.Special|888888||i`},
	`manni`:              {Background: `#f0f3f3`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|0099FF||i;Token.Comment.Preproc|009999||;Token.Comment.Special|0099FF||bi;Token.Keyword|006699||b;Token.Keyword.Pseudo|006699||;Token.Keyword.Type|007788||b;Token.Operator|555555||;Token.Operator.Word|000000||b;Token.Name|||;Token.Name.Builtin|336666||;Token.Name.Function|CC00FF||;Token.Name.Class|00AA88||b;Token.Name.Namespace|00CCFF||b;Token.Name.Exception|CC0000||b;Token.Name.Variable|003333||;Token.Name.Constant|336600||;Token.Name.Label|9999FF||;Token.Name.Entity|999999||b;Token.Name.Attribute|330099||;Token.Name.Tag|330099||b;Token.Name.Decorator|9999FF||;Token.Literal|||;Token.Literal.String|CC3300||;Token.Literal.String.Doc|CC3300||i;Token.Literal.String.Interpol|AA0000||;Token.Literal.String.Escape|CC3300||b;Token.Literal.String.Regex|33AAAA||;Token.Literal.String.Symbol|FFCC33||;Token.Literal.String.Other|CC3300||;Token.Literal.Number|FF6600||;Token.Generic|||;Token.Generic.Heading|003300||b;Token.Generic.Subheading|003300||b;Token.Generic.Deleted||FFCCCC|;Token.Generic.Inserted||CCFFCC|;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|000099||b;Token.Generic.Output|AAAAAA||;Token.Generic.Traceback|99CC66||;Token.Error|AA0000|FFAAAA|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|006699||b;Token.Keyword.Declaration|006699||b;Token.Keyword.Namespace|006699||b;Token.Keyword.Reserved|006699||b;Token.Name.Builtin.Pseudo|336666||;Token.Name.Function.Magic|CC00FF||;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Class|003333||;Token.Name.Variable.Global|003333||;Token.Name.Variable.Instance|003333||;Token.Name.Variable.Magic|003333||;Token.Literal.Date|||;Token.Literal.String.Affix|CC3300||;Token.Literal.String.Backtick|CC3300||;Token.Literal.String.Char|CC3300||;Token.Literal.String.Delimiter|CC3300||;Token.Literal.String.Double|CC3300||;Token.Literal.String.Heredoc|CC3300||;Token.Literal.String.Single|CC3300||;Token.Literal.Number.Bin|FF6600||;Token.Literal.Number.Float|FF6600||;Token.Literal.Number.Hex|FF6600||;Token.Literal.Number.Integer|FF6600||;Token.Literal.Number.Integer.Long|FF6600||;Token.Literal.Number.Oct|FF6600||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|0099FF||i;Token.Comment.Multiline|0099FF||i;Token.Comment.PreprocFile|0099FF||i;Token.Comment.Single|0099FF||i`},
	`material`:           {Background: `#263238`, Tokens: `Token|||;Token.Text|EEFFFF||;Token.Escape|89DDFF||;Token.Error|FF5370||;Token.Keyword|BB80B3||;Token.Keyword.Constant|89DDFF||;Token.Keyword.Declaration|BB80B3||;Token.Keyword.Namespace|89DDFF||i;Token.Keyword.Pseudo|89DDFF||;Token.Keyword.Type|BB80B3||;Token.Name|EEFFFF||;Token.Name.Attribute|BB80B3||;Token.Name.Builtin|82AAFF||;Token.Name.Builtin.Pseudo|89DDFF||;Token.Name.Class|FFCB6B||;Token.Name.Constant|EEFFFF||;Token.Name.Decorator|82AAFF||;Token.Name.Entity|89DDFF||;Token.Name.Exception|FFCB6B||;Token.Name.Function|82AAFF||;Token.Name.Function.Magic|82AAFF||;Token.Name.Label|82AAFF||;Token.Name.Property|FFCB6B||;Token.Name.Namespace|FFCB6B||;Token.Name.Other|EEFFFF||;Token.Name.Tag|FF5370||;Token.Name.Variable|89DDFF||;Token.Name.Variable.Class|89DDFF||;Token.Name.Variable.Global|89DDFF||;Token.Name.Variable.Instance|89DDFF||;Token.Name.Variable.Magic|82AAFF||;Token.Literal|C3E88D||;Token.Literal.Date|C3E88D||;Token.Literal.String|C3E88D||;Token.Literal.String.Affix|BB80B3||;Token.Literal.String.Backtick|C3E88D||;Token.Literal.String.Char|C3E88D||;Token.Literal.String.Delimiter|EEFFFF||;Token.Literal.String.Doc|546E7A||i;Token.Literal.String.Double|C3E88D||;Token.Literal.String.Escape|EEFFFF||;Token.Literal.String.Heredoc|C3E88D||;Token.Literal.String.Interpol|89DDFF||;Token.Literal.String.Other|C3E88D||;Token.Literal.String.Regex|89DDFF||;Token.Literal.String.Single|C3E88D||;Token.Literal.String.Symbol|89DDFF||;Token.Literal.Number|F78C6C||;Token.Operator|89DDFF||;Token.Operator.Word|89DDFF||i;Token.Punctuation|89DDFF||;Token.Comment|546E7A||i;Token.Generic|EEFFFF||;Token.Generic.Deleted|FF5370||;Token.Generic.Emph|89DDFF||;Token.Generic.Error|FF5370||;Token.Generic.Heading|C3E88D||;Token.Generic.Inserted|C3E88D||;Token.Generic.Output|546E7A||;Token.Generic.Prompt|FFCB6B||;Token.Generic.Strong|FF5370||;Token.Generic.EmphStrong|FFCB6B||;Token.Generic.Subheading|89DDFF||;Token.Generic.Traceback|FF5370||;Token.Text.Whitespace|EEFFFF||;Token.Other|||;Token.Keyword.Reserved|BB80B3||;Token.Literal.Number.Bin|F78C6C||;Token.Literal.Number.Float|F78C6C||;Token.Literal.Number.Hex|F78C6C||;Token.Literal.Number.Integer|F78C6C||;Token.Literal.Number.Integer.Long|F78C6C||;Token.Literal.Number.Oct|F78C6C||;Token.Punctuation.Marker|89DDFF||;Token.Comment.Hashbang|546E7A||i;Token.Comment.Multiline|546E7A||i;Token.Comment.Preproc|546E7A||i;Token.Comment.PreprocFile|546E7A||i;Token.Comment.Single|546E7A||i;Token.Comment.Special|546E7A||i`},
	`monokai`:            {Background: `#272822`, Tokens: `Token|f8f8f2||;Token.Text|f8f8f2||;Token.Text.Whitespace|f8f8f2||;Token.Error|ed007e|1e0010|;Token.Other|f8f8f2||;Token.Comment|959077||;Token.Comment.Multiline|959077||;Token.Comment.Preproc|959077||;Token.Comment.Single|959077||;Token.Comment.Special|959077||;Token.Keyword|66d9ef||;Token.Keyword.Constant|66d9ef||;Token.Keyword.Declaration|66d9ef||;Token.Keyword.Namespace|ff4689||;Token.Keyword.Pseudo|66d9ef||;Token.Keyword.Reserved|66d9ef||;Token.Keyword.Type|66d9ef||;Token.Operator|ff4689||;Token.Operator.Word|ff4689||;Token.Punctuation|f8f8f2||;Token.Name|f8f8f2||;Token.Name.Attribute|a6e22e||;Token.Name.Builtin|a6e22e||;Token.Name.Builtin.Pseudo|a6e22e||;Token.Name.Class|a6e22e||;Token.Name.Constant|66d9ef||;Token.Name.Decorator|a6e22e||;Token.Name.Entity|f8f8f2||;Token.Name.Exception|a6e22e||;Token.Name.Function|a6e22e||;Token.Name.Property|f8f8f2||;Token.Name.Label|f8f8f2||;Token.Name.Namespace|f8f8f2||;Token.Name.Other|a6e22e||;Token.Name.Tag|ff4689||;Token.Name.Variable|f8f8f2||;Token.Name.Variable.Class|f8f8f2||;Token.Name.Variable.Global|f8f8f2||;Token.Name.Variable.Instance|f8f8f2||;Token.Literal|ae81ff||;Token.Literal.Number|ae81ff||;Token.Literal.Number.Float|ae81ff||;Token.Literal.Number.Hex|ae81ff||;Token.Literal.Number.Integer|ae81ff||;Token.Literal.Number.Integer.Long|ae81ff||;Token.Literal.Number.Oct|ae81ff||;Token.Literal.Date|e6db74||;Token.Literal.String|e6db74||;Token.Literal.String.Backtick|e6db74||;Token.Literal.String.Char|e6db74||;Token.Literal.String.Doc|e6db74||;Token.Literal.String.Double|e6db74||;Token.Literal.String.Escape|ae81ff||;Token.Literal.String.Heredoc|e6db74||;Token.Literal.String.Interpol|e6db74||;Token.Literal.String.Other|e6db74||;Token.Literal.String.Regex|e6db74||;Token.Literal.String.Single|e6db74||;Token.Literal.String.Symbol|e6db74||;Token.Generic|f8f8f2||;Token.Generic.Deleted|ff4689||;Token.Generic.Emph|f8f8f2||i;Token.Generic.Error|ff4689||;Token.Generic.Heading|f8f8f2||;Token.Generic.Inserted|a6e22e||;Token.Generic.Output|66d9ef||;Token.Generic.Prompt|ff4689||b;Token.Generic.Strong|f8f8f2||b;Token.Generic.EmphStrong|f8f8f2||bi;Token.Generic.Subheading|959077||;Token.Generic.Traceback|66d9ef||;Token.Escape|f8f8f2||;Token.Name.Function.Magic|a6e22e||;Token.Name.Variable.Magic|f8f8f2||;Token.Literal.String.Affix|e6db74||;Token.Literal.String.Delimiter|e6db74||;Token.Literal.Number.Bin|ae81ff||;Token.Punctuation.Marker|f8f8f2||;Token.Comment.Hashbang|959077||;Token.Comment.PreprocFile|959077||`},
	`murphy`:             {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|666666||i;Token.Comment.Preproc|557799||;Token.Comment.Special|cc0000||bi;Token.Keyword|228899||b;Token.Keyword.Pseudo|0088ff||b;Token.Keyword.Type|6666ff||b;Token.Operator|333333||;Token.Operator.Word|000000||b;Token.Name|||;Token.Name.Builtin|007722||;Token.Name.Function|55eedd||b;Token.Name.Class|ee99ee||b;Token.Name.Namespace|0e84b5||b;Token.Name.Exception|FF0000||b;Token.Name.Variable|003366||;Token.Name.Variable.Instance|aaaaff||;Token.Name.Variable.Class|ccccff||;Token.Name.Variable.Global|ff8844||;Token.Name.Constant|55eedd||b;Token.Name.Label|997700||b;Token.Name.Entity|880000||;Token.Name.Attribute|000077||;Token.Name.Tag|007700||;Token.Name.Decorator|555555||b;Token.Literal|||;Token.Literal.String||e0e0ff|;Token.Literal.String.Char|8888FF||;Token.Literal.String.Doc|DD4422||;Token.Literal.String.Interpol||eeeeee|;Token.Literal.String.Escape|666666|e0e0ff|b;Token.Literal.String.Regex|000000|e0e0ff|;Token.Literal.String.Symbol|ffcc88||;Token.Literal.String.Other|ff8888|e0e0ff|;Token.Literal.Number|6600EE||b;Token.Literal.Number.Integer|6666ff||b;Token.Literal.Number.Float|6600EE||b;Token.Literal.Number.Hex|005588||b;Token.Literal.Number.Oct|4400EE||b;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|A00000||;Token.Generic.Inserted|00A000||;Token.Generic.Error|FF0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|c65d09||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|FF0000|FFAAAA|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|228899||b;Token.Keyword.Declaration|228899||b;Token.Keyword.Namespace|228899||b;Token.Keyword.Reserved|228899||b;Token.Name.Builtin.Pseudo|007722||;Token.Name.Function.Magic|55eedd||b;Token.Name.Property|||;Token.Name.Other|||;Token.Name.Variable.Magic|003366||;Token.Literal.Date|||;Token.Literal.String.Affix||e0e0ff|;Token.Literal.String.Backtick||e0e0ff|;Token.Literal.String.Delimiter||e0e0ff|;Token.Literal.String.Double||e0e0ff|;Token.Literal.String.Heredoc||e0e0ff|;Token.Literal.String.Single||e0e0ff|;Token.Literal.Number.Bin|6600EE||b;Token.Literal.Number.Integer.Long|6666ff||b;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|666666||i;Token.Comment.Multiline|666666||i;Token.Comment.PreprocFile|666666||i;Token.Comment.Single|666666||i`},
	`native`:             {Background: `#202020`, Tokens: `Token|d0d0d0||;Token.Text|d0d0d0||;Token.Text.Whitespace|666666||;Token.Comment|ababab||i;Token.Comment.Preproc|ff3a3a||b;Token.Comment.Special|e50808|520000|b;Token.Keyword|6ebf26||b;Token.Keyword.Pseudo|6ebf26||;Token.Operator|d0d0d0||;Token.Operator.Word|6ebf26||b;Token.Literal|d0d0d0||;Token.Literal.String|ed9d13||;Token.Literal.String.Other|ffa500||;Token.Literal.Number|51b2fd||;Token.Name|d0d0d0||;Token.Name.Builtin|2fbccd||;Token.Name.Variable|40ffff||;Token.Name.Constant|40ffff||;Token.Name.Class|71adff||u;Token.Name.Function|71adff||;Token.Name.Namespace|71adff||u;Token.Name.Exception|bbbbbb||;Token.Name.Tag|6ebf26||b;Token.Name.Attribute|bbbbbb||;Token.Name.Decorator|ffa500||;Token.Generic|d0d0d0||;Token.Generic.Heading|ffffff||b;Token.Generic.Subheading|ffffff||u;Token.Generic.Deleted|ff3a3a||;Token.Generic.Inserted|589819||;Token.Generic.Error|ff3a3a||;Token.Generic.Emph|d0d0d0||i;Token.Generic.Strong|d0d0d0||b;Token.Generic.EmphStrong|d0d0d0||bi;Token.Generic.Prompt|aaaaaa||;Token.Generic.Output|cccccc||;Token.Generic.Traceback|ff3a3a||;Token.Error|a61717|e3d2d2|;Token.Escape|d0d0d0||;Token.Other|d0d0d0||;Token.Keyword.Constant|6ebf26||b;Token.Keyword.Declaration|6ebf26||b;Token.Keyword.Namespace|6ebf26||b;Token.Keyword.Reserved|6ebf26||b;Token.Keyword.Type|6ebf26||b;Token.Name.Builtin.Pseudo|2fbccd||;Token.Name.Entity|d0d0d0||;Token.Name.Function.Magic|71adff||;Token.Name.Property|d0d0d0||;Token.Name.Label|d0d0d0||;Token.Name.Other|d0d0d0||;Token.Name.Variable.Class|40ffff||;Token.Name.Variable.Global|40ffff||;Token.Name.Variable.Instance|40ffff||;Token.Name.Variable.Magic|40ffff||;Token.Literal.Date|d0d0d0||;Token.Literal.String.Affix|ed9d13||;Token.Literal.String.Backtick|ed9d13||;Token.Literal.String.Char|ed9d13||;Token.Literal.String.Delimiter|ed9d13||;Token.Literal.String.Doc|ed9d13||;Token.Literal.String.Double|ed9d13||;Token.Literal.String.Escape|ed9d13||;Token.Literal.String.Heredoc|ed9d13||;Token.Literal.String.Interpol|ed9d13||;Token.Literal.String.Regex|ed9d13||;Token.Literal.String.Single|ed9d13||;Token.Literal.String.Symbol|ed9d13||;Token.Literal.Number.Bin|51b2fd||;Token.Literal.Number.Float|51b2fd||;Token.Literal.Number.Hex|51b2fd||;Token.Literal.Number.Integer|51b2fd||;Token.Literal.Number.Integer.Long|51b2fd||;Token.Literal.Number.Oct|51b2fd||;Token.Punctuation|d0d0d0||;Token.Punctuation.Marker|d0d0d0||;Token.Comment.Hashbang|ababab||i;Token.Comment.Multiline|ababab||i;Token.Comment.PreprocFile|ababab||i;Token.Comment.Single|ababab||i`},
	`night-owl`:          {Background: `#011627`, Tokens: `Token|d6deeb||;Token.Text|d6deeb||;Token.Text.Whitespace|d6deeb||;Token.Comment|637777||i;Token.Comment.Multiline|637777||i;Token.Comment.Preproc|7fdbca||i;Token.Comment.Single|637777||i;Token.Comment.Special|637777||i;Token.Keyword|c792ea||i;Token.Keyword.Constant|c792ea||i;Token.Keyword.Declaration|c792ea||i;Token.Keyword.Namespace|c792ea||i;Token.Keyword.Reserved|c792ea||i;Token.Keyword.Type|7fdbca||i;Token.Name|d6deeb||;Token.Name.Attribute|ecc48d||;Token.Name.Builtin|7fdbca||;Token.Name.Builtin.Pseudo|82aaff||i;Token.Name.Class|ecc48d||;Token.Name.Constant|f78c6c||;Token.Name.Decorator|82aaff||;Token.Name.Entity|f78c6c||;Token.Name.Exception|ef5350||;Token.Name.Function|82aaff||;Token.Name.Function.Magic|7fdbca||;Token.Name.Label|d6deeb||;Token.Name.Namespace|d6deeb||;Token.Name.Other|d6deeb||;Token.Name.Property|7fdbca||;Token.Name.Tag|ff869a||;Token.Name.Variable|d6deeb||;Token.Name.Variable.Class|ecc48d||;Token.Name.Variable.Global|f78c6c||;Token.Name.Variable.Instance|ecc48d||;Token.Literal|d6deeb||;Token.Literal.Number|f78c6c||;Token.Literal.Number.Float|f78c6c||;Token.Literal.Number.Hex|f78c6c||;Token.Literal.Number.Integer|f78c6c||;Token.Literal.Number.Oct|f78c6c||;Token.Literal.String|addb67||;Token.Literal.String.Affix|7fdbca||;Token.Literal.String.Char|addb67||;Token.Literal.String.Doc|637777||i;Token.Literal.String.Escape|ecc48d||;Token.Literal.String.Heredoc|addb67||;Token.Literal.String.Interpol|7fdbca||;Token.Literal.String.Other|addb67||;Token.Literal.String.Regex|7fdbca||;Token.Literal.String.Symbol|7fdbca||;Token.Operator|7fdbca||;Token.Operator.Word|c792ea||i;Token.Punctuation|d6deeb||;Token.Error|ef5350||;Token.Generic|d6deeb||;Token.Generic.Deleted|ef5350||;Token.Generic.Emph|d6deeb||i;Token.Generic.Error|ef5350||;Token.Generic.Heading|82aaff||b;Token.Generic.Inserted|addb67||;Token.Generic.Output|637777||;Token.Generic.Prompt|7fdbca||b;Token.Generic.Strong|d6deeb||b;Token.Generic.EmphStrong|d6deeb||bi;Token.Generic.Subheading|7fdbca||b;Token.Generic.Traceback|ef5350||;Token.Escape|d6deeb||;Token.Other|d6deeb||;Token.Keyword.Pseudo|c792ea||i;Token.Name.Variable.Magic|d6deeb||;Token.Literal.Date|d6deeb||;Token.Literal.String.Backtick|addb67||;Token.Literal.String.Delimiter|addb67||;Token.Literal.String.Double|addb67||;Token.Literal.String.Single|addb67||;Token.Literal.Number.Bin|f78c6c||;Token.Literal.Number.Integer.Long|f78c6c||;Token.Punctuation.Marker|d6deeb||;Token.Comment.Hashbang|637777||i;Token.Comment.PreprocFile|637777||i`},
	`nord`:               {Background: `#2E3440`, Tokens: `Token|d8dee9||;Token.Text|d8dee9||;Token.Text.Whitespace|d8dee9||;Token.Punctuation|eceff4||;Token.Comment|616e87||i;Token.Comment.Preproc|5e81ac||i;Token.Keyword|81a1c1||b;Token.Keyword.Pseudo|81a1c1||;Token.Keyword.Type|81a1c1||;Token.Operator|81a1c1||b;Token.Operator.Word|81a1c1||b;Token.Name|d8dee9||;Token.Name.Builtin|81a1c1||;Token.Name.Function|88c0d0||;Token.Name.Class|8fbcbb||;Token.Name.Namespace|8fbcbb||;Token.Name.Exception|bf616a||;Token.Name.Variable|d8dee9||;Token.Name.Constant|8fbcbb||;Token.Name.Entity|d08770||;Token.Name.Attribute|8fbcbb||;Token.Name.Tag|81a1c1||;Token.Name.Decorator|d08770||;Token.Literal|d8dee9||;Token.Literal.String|a3be8c||;Token.Literal.String.Doc|616e87||;Token.Literal.String.Interpol|a3be8c||;Token.Literal.String.Escape|ebcb8b||;Token.Literal.String.Regex|ebcb8b||;Token.Literal.String.Symbol|a3be8c||;Token.Literal.String.Other|a3be8c||;Token.Literal.Number|b48ead||;Token.Generic|d8dee9||;Token.Generic.Heading|88c0d0||b;Token.Generic.Subheading|88c0d0||b;Token.Generic.Deleted|bf616a||;Token.Generic.Inserted|a3be8c||;Token.Generic.Error|bf616a||;Token.Generic.Emph|d8dee9||i;Token.Generic.Strong|d8dee9||b;Token.Generic.EmphStrong|d8dee9||bi;Token.Generic.Prompt|616e88||b;Token.Generic.Output|d8dee9||;Token.Generic.Traceback|bf616a||;Token.Error|bf616a||;Token.Escape|d8dee9||;Token.Other|d8dee9||;Token.Keyword.Constant|81a1c1||b;Token.Keyword.Declaration|81a1c1||b;Token.Keyword.Namespace|81a1c1||b;Token.Keyword.Reserved|81a1c1||b;Token.Name.Builtin.Pseudo|81a1c1||;Token.Name.Function.Magic|88c0d0||;Token.Name.Property|d8dee9||;Token.Name.Label|d8dee9||;Token.Name.Other|d8dee9||;Token.Name.Variable.Class|d8dee9||;Token.Name.Variable.Global|d8dee9||;Token.Name.Variable.Instance|d8dee9||;Token.Name.Variable.Magic|d8dee9||;Token.Literal.Date|d8dee9||;Token.Literal.String.Affix|a3be8c||;Token.Literal.String.Backtick|a3be8c||;Token.Literal.String.Char|a3be8c||;Token.Literal.String.Delimiter|a3be8c||;Token.Literal.String.Double|a3be8c||;Token.Literal.String.Heredoc|a3be8c||;Token.Literal.String.Single|a3be8c||;Token.Literal.Number.Bin|b48ead||;Token.Literal.Number.Float|b48ead||;Token.Literal.Number.Hex|b48ead||;Token.Literal.Number.Integer|b48ead||;Token.Literal.Number.Integer.Long|b48ead||;Token.Literal.Number.Oct|b48ead||;Token.Punctuation.Marker|eceff4||;Token.Comment.Hashbang|616e87||i;Token.Comment.Multiline|616e87||i;Token.Comment.PreprocFile|616e87||i;Token.Comment.Single|616e87||i;Token.Comment.Special|616e87||i`},
	`nord-darker`:        {Background: `#242933`, Tokens: `Token|d8dee9||;Token.Text|d8dee9||;Token.Text.Whitespace|d8dee9||;Token.Punctuation|eceff4||;Token.Comment|616e87||i;Token.Comment.Preproc|5e81ac||i;Token.Keyword|81a1c1||b;Token.Keyword.Pseudo|81a1c1||;Token.Keyword.Type|81a1c1||;Token.Operator|81a1c1||b;Token.Operator.Word|81a1c1||b;Token.Name|d8dee9||;Token.Name.Builtin|81a1c1||;Token.Name.Function|88c0d0||;Token.Name.Class|8fbcbb||;Token.Name.Namespace|8fbcbb||;Token.Name.Exception|bf616a||;Token.Name.Variable|d8dee9||;Token.Name.Constant|8fbcbb||;Token.Name.Entity|d08770||;Token.Name.Attribute|8fbcbb||;Token.Name.Tag|81a1c1||;Token.Name.Decorator|d08770||;Token.Literal|d8dee9||;Token.Literal.String|a3be8c||;Token.Literal.String.Doc|616e87||;Token.Literal.String.Interpol|a3be8c||;Token.Literal.String.Escape|ebcb8b||;Token.Literal.String.Regex|ebcb8b||;Token.Literal.String.Symbol|a3be8c||;Token.Literal.String.Other|a3be8c||;Token.Literal.Number|b48ead||;Token.Generic|d8dee9||;Token.Generic.Heading|88c0d0||b;Token.Generic.Subheading|88c0d0||b;Token.Generic.Deleted|bf616a||;Token.Generic.Inserted|a3be8c||;Token.Generic.Error|bf616a||;Token.Generic.Emph|d8dee9||i;Token.Generic.Strong|d8dee9||b;Token.Generic.Prompt|616e88||b;Token.Generic.Output|d8dee9||;Token.Generic.Traceback|bf616a||;Token.Error|bf616a||;Token.Escape|d8dee9||;Token.Other|d8dee9||;Token.Keyword.Constant|81a1c1||b;Token.Keyword.Declaration|81a1c1||b;Token.Keyword.Namespace|81a1c1||b;Token.Keyword.Reserved|81a1c1||b;Token.Name.Builtin.Pseudo|81a1c1||;Token.Name.Function.Magic|88c0d0||;Token.Name.Property|d8dee9||;Token.Name.Label|d8dee9||;Token.Name.Other|d8dee9||;Token.Name.Variable.Class|d8dee9||;Token.Name.Variable.Global|d8dee9||;Token.Name.Variable.Instance|d8dee9||;Token.Name.Variable.Magic|d8dee9||;Token.Literal.Date|d8dee9||;Token.Literal.String.Affix|a3be8c||;Token.Literal.String.Backtick|a3be8c||;Token.Literal.String.Char|a3be8c||;Token.Literal.String.Delimiter|a3be8c||;Token.Literal.String.Double|a3be8c||;Token.Literal.String.Heredoc|a3be8c||;Token.Literal.String.Single|a3be8c||;Token.Literal.Number.Bin|b48ead||;Token.Literal.Number.Float|b48ead||;Token.Literal.Number.Hex|b48ead||;Token.Literal.Number.Integer|b48ead||;Token.Literal.Number.Integer.Long|b48ead||;Token.Literal.Number.Oct|b48ead||;Token.Punctuation.Marker|eceff4||;Token.Comment.Hashbang|616e87||i;Token.Comment.Multiline|616e87||i;Token.Comment.PreprocFile|616e87||i;Token.Comment.Single|616e87||i;Token.Comment.Special|616e87||i;Token.Generic.EmphStrong|d8dee9||`},
	`one-dark`:           {Background: `#282C34`, Tokens: `Token|ABB2BF||;Token.Punctuation|ABB2BF||;Token.Punctuation.Marker|ABB2BF||;Token.Keyword|C678DD||;Token.Keyword.Constant|E5C07B||;Token.Keyword.Declaration|C678DD||;Token.Keyword.Namespace|C678DD||;Token.Keyword.Reserved|C678DD||;Token.Keyword.Type|E5C07B||;Token.Name|E06C75||;Token.Name.Attribute|E06C75||;Token.Name.Builtin|E5C07B||;Token.Name.Class|E5C07B||;Token.Name.Function|61AFEF||b;Token.Name.Function.Magic|56B6C2||b;Token.Name.Other|E06C75||;Token.Name.Tag|E06C75||;Token.Name.Decorator|61AFEF||;Token.Name.Variable|E06C75||;Token.Name.Variable.Class|E06C75||;Token.Literal|ABB2BF||;Token.Literal.String|98C379||;Token.Literal.Number|D19A66||;Token.Operator|56B6C2||;Token.Comment|7F848E||;Token.Generic|ABB2BF||;Token.Generic.Heading|ABB2BF||b;Token.Generic.Subheading|ABB2BF||b;Token.Generic.Deleted|E06C75||;Token.Generic.Inserted|98C379||;Token.Generic.Error|E06C75||;Token.Generic.Emph|ABB2BF||i;Token.Generic.Strong|ABB2BF||b;Token.Generic.Output|E06C75||;Token.Generic.Traceback|E06C75||;Token.Text|ABB2BF||;Token.Text.Whitespace|ABB2BF||;Token.Escape|ABB2BF||;Token.Error|ABB2BF||;Token.Other|ABB2BF||;Token.Keyword.Pseudo|C678DD||;Token.Name.Builtin.Pseudo|E5C07B||;Token.Name.Constant|E06C75||;Token.Name.Entity|E06C75||;Token.Name.Exception|E06C75||;Token.Name.Property|E06C75||;Token.Name.Label|E06C75||;Token.Name.Namespace|E06C75||;Token.Name.Variable.Global|E06C75||;Token.Name.Variable.Instance|E06C75||;Token.Name.Variable.Magic|E06C75||;Token.Literal.Date|ABB2BF||;Token.Literal.String.Affix|98C379||;Token.Literal.String.Backtick|98C379||;Token.Literal.String.Char|98C379||;Token.Literal.String.Delimiter|98C379||;Token.Literal.String.Doc|98C379||;Token.Literal.String.Double|98C379||;Token.Literal.String.Escape|98C379||;Token.Literal.String.Heredoc|98C379||;Token.Literal.String.Interpol|98C379||;Token.Literal.String.Other|98C379||;Token.Literal.String.Regex|98C379||;Token.Literal.String.Single|98C379||;Token.Literal.String.Symbol|98C379||;Token.Literal.Number.Bin|D19A66||;Token.Literal.Number.Float|D19A66||;Token.Literal.Number.Hex|D19A66||;Token.Literal.Number.Integer|D19A66||;Token.Literal.Number.Integer.Long|D19A66||;Token.Literal.Number.Oct|D19A66||;Token.Operator.Word|56B6C2||;Token.Comment.Hashbang|7F848E||;Token.Comment.Multiline|7F848E||;Token.Comment.Preproc|7F848E||;Token.Comment.PreprocFile|7F848E||;Token.Comment.Single|7F848E||;Token.Comment.Special|7F848E||;Token.Generic.Prompt|ABB2BF||;Token.Generic.EmphStrong|ABB2BF||`},
	`paraiso-dark`:       {Background: `#2f1e2e`, Tokens: `Token|||;Token.Text|e7e9db||;Token.Text.Whitespace|e7e9db||;Token.Error|ef6155||;Token.Other|||;Token.Comment|776e71||;Token.Comment.Multiline|776e71||;Token.Comment.Preproc|776e71||;Token.Comment.Single|776e71||;Token.Comment.Special|776e71||;Token.Keyword|815ba4||;Token.Keyword.Constant|815ba4||;Token.Keyword.Declaration|815ba4||;Token.Keyword.Namespace|5bc4bf||;Token.Keyword.Pseudo|815ba4||;Token.Keyword.Reserved|815ba4||;Token.Keyword.Type|fec418||;Token.Operator|5bc4bf||;Token.Operator.Word|5bc4bf||;Token.Punctuation|e7e9db||;Token.Name|e7e9db||;Token.Name.Attribute|06b6ef||;Token.Name.Builtin|e7e9db||;Token.Name.Builtin.Pseudo|e7e9db||;Token.Name.Class|fec418||;Token.Name.Constant|ef6155||;Token.Name.Decorator|5bc4bf||;Token.Name.Entity|e7e9db||;Token.Name.Exception|ef6155||;Token.Name.Function|06b6ef||;Token.Name.Property|e7e9db||;Token.Name.Label|e7e9db||;Token.Name.Namespace|fec418||;Token.Name.Other|06b6ef||;Token.Name.Tag|5bc4bf||;Token.Name.Variable|ef6155||;Token.Name.Variable.Class|ef6155||;Token.Name.Variable.Global|ef6155||;Token.Name.Variable.Instance|ef6155||;Token.Literal|f99b15||;Token.Literal.Number|f99b15||;Token.Literal.Number.Float|f99b15||;Token.Literal.Number.Hex|f99b15||;Token.Literal.Number.Integer|f99b15||;Token.Literal.Number.Integer.Long|f99b15||;Token.Literal.Number.Oct|f99b15||;Token.Literal.Date|48b685||;Token.Literal.String|48b685||;Token.Literal.String.Backtick|48b685||;Token.Literal.String.Char|e7e9db||;Token.Literal.String.Doc|776e71||;Token.Literal.String.Double|48b685||;Token.Literal.String.Escape|f99b15||;Token.Literal.String.Heredoc|48b685||;Token.Literal.String.Interpol|f99b15||;Token.Literal.String.Other|48b685||;Token.Literal.String.Regex|48b685||;Token.Literal.String.Single|48b685||;Token.Literal.String.Symbol|48b685||;Token.Generic|||;Token.Generic.Deleted|ef6155||;Token.Generic.Emph|||i;Token.Generic.Error|||;Token.Generic.Heading|e7e9db||b;Token.Generic.Inserted|48b685||;Token.Generic.Output|||;Token.Generic.Prompt|776e71||b;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Subheading|5bc4bf||b;Token.Generic.Traceback|||;Token.Escape|||;Token.Name.Function.Magic|06b6ef||;Token.Name.Variable.Magic|ef6155||;Token.Literal.String.Affix|48b685||;Token.Literal.String.Delimiter|48b685||;Token.Literal.Number.Bin|f99b15||;Token.Punctuation.Marker|e7e9db||;Token.Comment.Hashbang|776e71||;Token.Comment.PreprocFile|776e71||`},
	`paraiso-light`:      {Background: `#e7e9db`, Tokens: `Token|||;Token.Text|2f1e2e||;Token.Text.Whitespace|2f1e2e||;Token.Error|ef6155||;Token.Other|||;Token.Comment|8d8687||;Token.Comment.Multiline|8d8687||;Token.Comment.Preproc|8d8687||;Token.Comment.Single|8d8687||;Token.Comment.Special|8d8687||;Token.Keyword|815ba4||;Token.Keyword.Constant|815ba4||;Token.Keyword.Declaration|815ba4||;Token.Keyword.Namespace|5bc4bf||;Token.Keyword.Pseudo|815ba4||;Token.Keyword.Reserved|815ba4||;Token.Keyword.Type|fec418||;Token.Operator|5bc4bf||;Token.Operator.Word|5bc4bf||;Token.Punctuation|2f1e2e||;Token.Name|2f1e2e||;Token.Name.Attribute|06b6ef||;Token.Name.Builtin|2f1e2e||;Token.Name.Builtin.Pseudo|2f1e2e||;Token.Name.Class|fec418||;Token.Name.Constant|ef6155||;Token.Name.Decorator|5bc4bf||;Token.Name.Entity|2f1e2e||;Token.Name.Exception|ef6155||;Token.Name.Function|06b6ef||;Token.Name.Property|2f1e2e||;Token.Name.Label|2f1e2e||;Token.Name.Namespace|fec418||;Token.Name.Other|06b6ef||;Token.Name.Tag|5bc4bf||;Token.Name.Variable|ef6155||;Token.Name.Variable.Class|ef6155||;Token.Name.Variable.Global|ef6155||;Token.Name.Variable.Instance|ef6155||;Token.Literal|f99b15||;Token.Literal.Number|f99b15||;Token.Literal.Number.Float|f99b15||;Token.Literal.Number.Hex|f99b15||;Token.Literal.Number.Integer|f99b15||;Token.Literal.Number.Integer.Long|f99b15||;Token.Literal.Number.Oct|f99b15||;Token.Literal.Date|48b685||;Token.Literal.String|48b685||;Token.Literal.String.Backtick|48b685||;Token.Literal.String.Char|2f1e2e||;Token.Literal.String.Doc|8d8687||;Token.Literal.String.Double|48b685||;Token.Literal.String.Escape|f99b15||;Token.Literal.String.Heredoc|48b685||;Token.Literal.String.Interpol|f99b15||;Token.Literal.String.Other|48b685||;Token.Literal.String.Regex|48b685||;Token.Literal.String.Single|48b685||;Token.Literal.String.Symbol|48b685||;Token.Generic|||;Token.Generic.Deleted|ef6155||;Token.Generic.Emph|||i;Token.Generic.Error|||;Token.Generic.Heading|2f1e2e||b;Token.Generic.Inserted|48b685||;Token.Generic.Output|||;Token.Generic.Prompt|8d8687||b;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Subheading|5bc4bf||b;Token.Generic.Traceback|||;Token.Escape|||;Token.Name.Function.Magic|06b6ef||;Token.Name.Variable.Magic|ef6155||;Token.Literal.String.Affix|48b685||;Token.Literal.String.Delimiter|48b685||;Token.Literal.Number.Bin|f99b15||;Token.Punctuation.Marker|2f1e2e||;Token.Comment.Hashbang|8d8687||;Token.Comment.PreprocFile|8d8687||`},
	`pastie`:             {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|888888||;Token.Comment.Preproc|cc0000||b;Token.Comment.Special|cc0000|fff0f0|b;Token.Literal|||;Token.Literal.String|dd2200|fff0f0|;Token.Literal.String.Regex|008800|fff0ff|;Token.Literal.String.Other|22bb22|f0fff0|;Token.Literal.String.Symbol|aa6600|fff0f0|;Token.Literal.String.Interpol|3333bb|fff0f0|;Token.Literal.String.Escape|0044dd|fff0f0|;Token.Operator|||;Token.Operator.Word|008800||;Token.Keyword|008800||b;Token.Keyword.Pseudo|008800||;Token.Keyword.Type|888888||b;Token.Name|||;Token.Name.Class|bb0066||b;Token.Name.Exception|bb0066||b;Token.Name.Function|0066bb||b;Token.Name.Property|336699||b;Token.Name.Namespace|bb0066||b;Token.Name.Builtin|003388||;Token.Name.Variable|336699||;Token.Name.Variable.Class|336699||;Token.Name.Variable.Instance|3333bb||;Token.Name.Variable.Global|dd7700||;Token.Name.Constant|003366||b;Token.Name.Tag|bb0066||b;Token.Name.Attribute|336699||;Token.Name.Decorator|555555||;Token.Name.Label|336699||i;Token.Literal.Number|0000DD||b;Token.Generic|||;Token.Generic.Heading|333333||;Token.Generic.Subheading|666666||;Token.Generic.Deleted|000000|ffdddd|;Token.Generic.Inserted|000000|ddffdd|;Token.Generic.Error|aa0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|555555||;Token.Generic.Output|888888||;Token.Generic.Traceback|aa0000||;Token.Error|a61717|e3d2d2|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|008800||b;Token.Keyword.Declaration|008800||b;Token.Keyword.Namespace|008800||b;Token.Keyword.Reserved|008800||b;Token.Name.Builtin.Pseudo|003388||;Token.Name.Entity|||;Token.Name.Function.Magic|0066bb||b;Token.Name.Other|||;Token.Name.Variable.Magic|336699||;Token.Literal.Date|||;Token.Literal.String.Affix|dd2200|fff0f0|;Token.Literal.String.Backtick|dd2200|fff0f0|;Token.Literal.String.Char|dd2200|fff0f0|;Token.Literal.String.Delimiter|dd2200|fff0f0|;Token.Literal.String.Doc|dd2200|fff0f0|;Token.Literal.String.Double|dd2200|fff0f0|;Token.Literal.String.Heredoc|dd2200|fff0f0|;Token.Literal.String.Single|dd2200|fff0f0|;Token.Literal.Number.Bin|0000DD||b;Token.Literal.Number.Float|0000DD||b;Token.Literal.Number.Hex|0000DD||b;Token.Literal.Number.Integer|0000DD||b;Token.Literal.Number.Integer.Long|0000DD||b;Token.Literal.Number.Oct|0000DD||b;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|888888||;Token.Comment.Multiline|888888||;Token.Comment.PreprocFile|888888||;Token.Comment.Single|888888||`},
	`perldoc`:            {Background: `#eeeedd`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|228B22||;Token.Comment.Preproc|1e889b||;Token.Comment.Special|8B008B||b;Token.Literal|||;Token.Literal.String|CD5555||;Token.Literal.String.Heredoc|1c7e71||i;Token.Literal.String.Regex|1c7e71||;Token.Literal.String.Other|cb6c20||;Token.Literal.Number|B452CD||;Token.Operator|||;Token.Operator.Word|8B008B||;Token.Keyword|8B008B||b;Token.Keyword.Type|00688B||b;Token.Name|||;Token.Name.Class|008b45||b;Token.Name.Exception|008b45||b;Token.Name.Function|008b45||;Token.Name.Namespace|008b45||u;Token.Name.Variable|00688B||;Token.Name.Constant|00688B||;Token.Name.Decorator|707a7c||;Token.Name.Tag|8B008B||b;Token.Name.Attribute|658b00||;Token.Name.Builtin|658b00||;Token.Generic|||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|aa0000||;Token.Generic.Inserted|00aa00||;Token.Generic.Error|aa0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|555555||;Token.Generic.Output|888888||;Token.Generic.Traceback|aa0000||;Token.Error|a61717|e3d2d2|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|8B008B||b;Token.Keyword.Declaration|8B008B||b;Token.Keyword.Namespace|8B008B||b;Token.Keyword.Pseudo|8B008B||b;Token.Keyword.Reserved|8B008B||b;Token.Name.Builtin.Pseudo|658b00||;Token.Name.Entity|||;Token.Name.Function.Magic|008b45||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Variable.Class|00688B||;Token.Name.Variable.Global|00688B||;Token.Name.Variable.Instance|00688B||;Token.Name.Variable.Magic|00688B||;Token.Literal.Date|||;Token.Literal.String.Affix|CD5555||;Token.Literal.String.Backtick|CD5555||;Token.Literal.String.Char|CD5555||;Token.Literal.String.Delimiter|CD5555||;Token.Literal.String.Doc|CD5555||;Token.Literal.String.Double|CD5555||;Token.Literal.String.Escape|CD5555||;Token.Literal.String.Interpol|CD5555||;Token.Literal.String.Single|CD5555||;Token.Literal.String.Symbol|CD5555||;Token.Literal.Number.Bin|B452CD||;Token.Literal.Number.Float|B452CD||;Token.Literal.Number.Hex|B452CD||;Token.Literal.Number.Integer|B452CD||;Token.Literal.Number.Integer.Long|B452CD||;Token.Literal.Number.Oct|B452CD||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|228B22||;Token.Comment.Multiline|228B22||;Token.Comment.PreprocFile|228B22||;Token.Comment.Single|228B22||`},
	`rainbow_dash`:       {Background: synColorWhite, Tokens: `Token|||;Token.Comment|0080ff||i;Token.Comment.Preproc|0080ff||;Token.Comment.Special|0080ff||bi;Token.Error|ffffff|cc0000|;Token.Generic|||;Token.Generic.Deleted||ffcccc|;Token.Generic.Emph|||i;Token.Generic.Error|ff0000||;Token.Generic.Heading|2c5dcd||b;Token.Generic.Inserted||ccffcc|;Token.Generic.Output|aaaaaa||;Token.Generic.Prompt|2c5dcd||b;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Subheading|2c5dcd||b;Token.Generic.Traceback|c5060b||;Token.Keyword|2c5dcd||b;Token.Keyword.Pseudo|2c5dcd||;Token.Keyword.Type|5918bb||b;Token.Name|||;Token.Name.Attribute|2c5dcd||i;Token.Name.Builtin|5918bb||b;Token.Name.Class|||u;Token.Name.Constant|318495||;Token.Name.Decorator|ff8000||b;Token.Name.Entity|5918bb||b;Token.Name.Exception|5918bb||b;Token.Name.Function|ff8000||b;Token.Name.Tag|2c5dcd||b;Token.Literal|||;Token.Literal.Number|5918bb||b;Token.Operator|2c5dcd||;Token.Operator.Word|2c5dcd||b;Token.Literal.String|00cc66||;Token.Literal.String.Doc|00cc66||i;Token.Literal.String.Escape|c5060b||b;Token.Literal.String.Other|318495||;Token.Literal.String.Symbol|c5060b||b;Token.Text|4d4d4d||;Token.Text.Whitespace|cbcbcb||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|2c5dcd||b;Token.Keyword.Declaration|2c5dcd||b;Token.Keyword.Namespace|2c5dcd||b;Token.Keyword.Reserved|2c5dcd||b;Token.Name.Builtin.Pseudo|5918bb||b;Token.Name.Function.Magic|ff8000||b;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|00cc66||;Token.Literal.String.Backtick|00cc66||;Token.Literal.String.Char|00cc66||;Token.Literal.String.Delimiter|00cc66||;Token.Literal.String.Double|00cc66||;Token.Literal.String.Heredoc|00cc66||;Token.Literal.String.Interpol|00cc66||;Token.Literal.String.Regex|00cc66||;Token.Literal.String.Single|00cc66||;Token.Literal.Number.Bin|5918bb||b;Token.Literal.Number.Float|5918bb||b;Token.Literal.Number.Hex|5918bb||b;Token.Literal.Number.Integer|5918bb||b;Token.Literal.Number.Integer.Long|5918bb||b;Token.Literal.Number.Oct|5918bb||b;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|0080ff||i;Token.Comment.Multiline|0080ff||i;Token.Comment.PreprocFile|0080ff||i;Token.Comment.Single|0080ff||i`},
	`rrt`:                {Background: `#000000`, Tokens: `Token|dddddd||;Token.Comment|00ff00||;Token.Generic|dddddd||;Token.Generic.Emph|ffffff||;Token.Generic.Heading|ffff00||;Token.Generic.Subheading|ffff00||;Token.Generic.Strong|ffffff||;Token.Name|dddddd||;Token.Name.Entity|eedd82||;Token.Name.Function|ffff00||;Token.Name.Variable|eedd82||;Token.Name.Tag|7fffd4||;Token.Name.Constant|7fffd4||;Token.Keyword|ff0000||;Token.Operator|dddddd||;Token.Operator.Word|ff0000||;Token.Comment.Preproc|e5e5e5||;Token.Literal|dddddd||;Token.Literal.String|87ceeb||;Token.Keyword.Type|ee82ee||;Token.Literal.Number|ff00ff||;Token.Text|dddddd||;Token.Text.Whitespace|dddddd||;Token.Escape|dddddd||;Token.Error|dddddd||;Token.Other|dddddd||;Token.Keyword.Constant|ff0000||;Token.Keyword.Declaration|ff0000||;Token.Keyword.Namespace|ff0000||;Token.Keyword.Pseudo|ff0000||;Token.Keyword.Reserved|ff0000||;Token.Name.Attribute|dddddd||;Token.Name.Builtin|dddddd||;Token.Name.Builtin.Pseudo|dddddd||;Token.Name.Class|dddddd||;Token.Name.Decorator|dddddd||;Token.Name.Exception|dddddd||;Token.Name.Function.Magic|ffff00||;Token.Name.Property|dddddd||;Token.Name.Label|dddddd||;Token.Name.Namespace|dddddd||;Token.Name.Other|dddddd||;Token.Name.Variable.Class|eedd82||;Token.Name.Variable.Global|eedd82||;Token.Name.Variable.Instance|eedd82||;Token.Name.Variable.Magic|eedd82||;Token.Literal.Date|dddddd||;Token.Literal.String.Affix|87ceeb||;Token.Literal.String.Backtick|87ceeb||;Token.Literal.String.Char|87ceeb||;Token.Literal.String.Delimiter|87ceeb||;Token.Literal.String.Doc|87ceeb||;Token.Literal.String.Double|87ceeb||;Token.Literal.String.Escape|87ceeb||;Token.Literal.String.Heredoc|87ceeb||;Token.Literal.String.Interpol|87ceeb||;Token.Literal.String.Other|87ceeb||;Token.Literal.String.Regex|87ceeb||;Token.Literal.String.Single|87ceeb||;Token.Literal.String.Symbol|87ceeb||;Token.Literal.Number.Bin|ff00ff||;Token.Literal.Number.Float|ff00ff||;Token.Literal.Number.Hex|ff00ff||;Token.Literal.Number.Integer|ff00ff||;Token.Literal.Number.Integer.Long|ff00ff||;Token.Literal.Number.Oct|ff00ff||;Token.Punctuation|dddddd||;Token.Punctuation.Marker|dddddd||;Token.Comment.Hashbang|00ff00||;Token.Comment.Multiline|00ff00||;Token.Comment.PreprocFile|00ff00||;Token.Comment.Single|00ff00||;Token.Comment.Special|00ff00||;Token.Generic.Deleted|dddddd||;Token.Generic.Error|dddddd||;Token.Generic.Inserted|dddddd||;Token.Generic.Output|dddddd||;Token.Generic.Prompt|dddddd||;Token.Generic.EmphStrong|dddddd||;Token.Generic.Traceback|dddddd||`},
	`sas`:                {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|008800||i;Token.Literal|||;Token.Literal.String|800080||;Token.Literal.Number|2c8553||b;Token.Other||ffffe0|;Token.Keyword|2c2cff||;Token.Keyword.Reserved|353580||b;Token.Keyword.Constant|2c2cff||b;Token.Name|||;Token.Name.Builtin|2c2cff||;Token.Name.Function|||bi;Token.Name.Variable|2c2cff||b;Token.Generic|2c2cff||;Token.Generic.Emph|008800||;Token.Generic.Error|d30202||;Token.Error|a61717|e3d2d2|;Token.Escape|||;Token.Keyword.Declaration|2c2cff||;Token.Keyword.Namespace|2c2cff||;Token.Keyword.Pseudo|2c2cff||;Token.Keyword.Type|2c2cff||;Token.Name.Attribute|||;Token.Name.Builtin.Pseudo|2c2cff||;Token.Name.Class|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function.Magic|||bi;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable.Class|2c2cff||b;Token.Name.Variable.Global|2c2cff||b;Token.Name.Variable.Instance|2c2cff||b;Token.Name.Variable.Magic|2c2cff||b;Token.Literal.Date|||;Token.Literal.String.Affix|800080||;Token.Literal.String.Backtick|800080||;Token.Literal.String.Char|800080||;Token.Literal.String.Delimiter|800080||;Token.Literal.String.Doc|800080||;Token.Literal.String.Double|800080||;Token.Literal.String.Escape|800080||;Token.Literal.String.Heredoc|800080||;Token.Literal.String.Interpol|800080||;Token.Literal.String.Other|800080||;Token.Literal.String.Regex|800080||;Token.Literal.String.Single|800080||;Token.Literal.String.Symbol|800080||;Token.Literal.Number.Bin|2c8553||b;Token.Literal.Number.Float|2c8553||b;Token.Literal.Number.Hex|2c8553||b;Token.Literal.Number.Integer|2c8553||b;Token.Literal.Number.Integer.Long|2c8553||b;Token.Literal.Number.Oct|2c8553||b;Token.Operator|||;Token.Operator.Word|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|008800||i;Token.Comment.Multiline|008800||i;Token.Comment.Preproc|008800||i;Token.Comment.PreprocFile|008800||i;Token.Comment.Single|008800||i;Token.Comment.Special|008800||i;Token.Generic.Deleted|2c2cff||;Token.Generic.Heading|2c2cff||;Token.Generic.Inserted|2c2cff||;Token.Generic.Output|2c2cff||;Token.Generic.Prompt|2c2cff||;Token.Generic.Strong|2c2cff||;Token.Generic.Subheading|2c2cff||;Token.Generic.EmphStrong|2c2cff||;Token.Generic.Traceback|2c2cff||`},
	`solarized-dark`:     {Background: `#002b36`, Tokens: `Token|839496||;Token.Comment|586e75||i;Token.Comment.Hashbang|586e75||i;Token.Comment.Multiline|586e75||i;Token.Comment.Preproc|d33682||;Token.Comment.PreprocFile|586e75||;Token.Keyword|859900||;Token.Keyword.Constant|2aa198||;Token.Keyword.Declaration|2aa198||;Token.Keyword.Namespace|cb4b16||;Token.Keyword.Type|b58900||;Token.Operator|586e75||;Token.Operator.Word|859900||;Token.Name|839496||;Token.Name.Builtin|268bd2||;Token.Name.Builtin.Pseudo|268bd2||;Token.Name.Class|268bd2||;Token.Name.Constant|268bd2||;Token.Name.Decorator|268bd2||;Token.Name.Entity|268bd2||;Token.Name.Exception|268bd2||;Token.Name.Function|268bd2||;Token.Name.Function.Magic|268bd2||;Token.Name.Label|268bd2||;Token.Name.Namespace|268bd2||;Token.Name.Tag|268bd2||;Token.Name.Variable|268bd2||;Token.Name.Variable.Global|268bd2||;Token.Name.Variable.Magic|268bd2||;Token.Literal|839496||;Token.Literal.String|2aa198||;Token.Literal.String.Doc|586e75||;Token.Literal.String.Regex|cb4b16||;Token.Literal.Number|2aa198||;Token.Generic|839496||;Token.Generic.Deleted|dc322f||;Token.Generic.Emph|839496||i;Token.Generic.Error|dc322f||;Token.Generic.Heading|839496||b;Token.Generic.Subheading|839496||u;Token.Generic.Inserted|859900||;Token.Generic.Output|839496||;Token.Generic.Prompt|268bd2||b;Token.Generic.Strong|839496||b;Token.Generic.EmphStrong|839496||bi;Token.Generic.Traceback|268bd2||;Token.Error|839496|dc322f|;Token.Text|839496||;Token.Text.Whitespace|839496||;Token.Escape|839496||;Token.Other|839496||;Token.Keyword.Pseudo|859900||;Token.Keyword.Reserved|859900||;Token.Name.Attribute|839496||;Token.Name.Property|839496||;Token.Name.Other|839496||;Token.Name.Variable.Class|268bd2||;Token.Name.Variable.Instance|268bd2||;Token.Literal.Date|839496||;Token.Literal.String.Affix|2aa198||;Token.Literal.String.Backtick|2aa198||;Token.Literal.String.Char|2aa198||;Token.Literal.String.Delimiter|2aa198||;Token.Literal.String.Double|2aa198||;Token.Literal.String.Escape|2aa198||;Token.Literal.String.Heredoc|2aa198||;Token.Literal.String.Interpol|2aa198||;Token.Literal.String.Other|2aa198||;Token.Literal.String.Single|2aa198||;Token.Literal.String.Symbol|2aa198||;Token.Literal.Number.Bin|2aa198||;Token.Literal.Number.Float|2aa198||;Token.Literal.Number.Hex|2aa198||;Token.Literal.Number.Integer|2aa198||;Token.Literal.Number.Integer.Long|2aa198||;Token.Literal.Number.Oct|2aa198||;Token.Punctuation|839496||;Token.Punctuation.Marker|839496||;Token.Comment.Single|586e75||i;Token.Comment.Special|586e75||i`},
	`solarized-light`:    {Background: `#fdf6e3`, Tokens: `Token|657b83||;Token.Comment|93a1a1||i;Token.Comment.Hashbang|93a1a1||i;Token.Comment.Multiline|93a1a1||i;Token.Comment.Preproc|d33682||;Token.Comment.PreprocFile|93a1a1||;Token.Keyword|859900||;Token.Keyword.Constant|2aa198||;Token.Keyword.Declaration|2aa198||;Token.Keyword.Namespace|cb4b16||;Token.Keyword.Type|b58900||;Token.Operator|93a1a1||;Token.Operator.Word|859900||;Token.Name|657b83||;Token.Name.Builtin|268bd2||;Token.Name.Builtin.Pseudo|268bd2||;Token.Name.Class|268bd2||;Token.Name.Constant|268bd2||;Token.Name.Decorator|268bd2||;Token.Name.Entity|268bd2||;Token.Name.Exception|268bd2||;Token.Name.Function|268bd2||;Token.Name.Function.Magic|268bd2||;Token.Name.Label|268bd2||;Token.Name.Namespace|268bd2||;Token.Name.Tag|268bd2||;Token.Name.Variable|268bd2||;Token.Name.Variable.Global|268bd2||;Token.Name.Variable.Magic|268bd2||;Token.Literal|657b83||;Token.Literal.String|2aa198||;Token.Literal.String.Doc|93a1a1||;Token.Literal.String.Regex|cb4b16||;Token.Literal.Number|2aa198||;Token.Generic|657b83||;Token.Generic.Deleted|dc322f||;Token.Generic.Emph|657b83||i;Token.Generic.Error|dc322f||;Token.Generic.Heading|657b83||b;Token.Generic.Subheading|657b83||u;Token.Generic.Inserted|859900||;Token.Generic.Output|657b83||;Token.Generic.Prompt|268bd2||b;Token.Generic.Strong|657b83||b;Token.Generic.EmphStrong|657b83||bi;Token.Generic.Traceback|268bd2||;Token.Error|657b83|dc322f|;Token.Text|657b83||;Token.Text.Whitespace|657b83||;Token.Escape|657b83||;Token.Other|657b83||;Token.Keyword.Pseudo|859900||;Token.Keyword.Reserved|859900||;Token.Name.Attribute|657b83||;Token.Name.Property|657b83||;Token.Name.Other|657b83||;Token.Name.Variable.Class|268bd2||;Token.Name.Variable.Instance|268bd2||;Token.Literal.Date|657b83||;Token.Literal.String.Affix|2aa198||;Token.Literal.String.Backtick|2aa198||;Token.Literal.String.Char|2aa198||;Token.Literal.String.Delimiter|2aa198||;Token.Literal.String.Double|2aa198||;Token.Literal.String.Escape|2aa198||;Token.Literal.String.Heredoc|2aa198||;Token.Literal.String.Interpol|2aa198||;Token.Literal.String.Other|2aa198||;Token.Literal.String.Single|2aa198||;Token.Literal.String.Symbol|2aa198||;Token.Literal.Number.Bin|2aa198||;Token.Literal.Number.Float|2aa198||;Token.Literal.Number.Hex|2aa198||;Token.Literal.Number.Integer|2aa198||;Token.Literal.Number.Integer.Long|2aa198||;Token.Literal.Number.Oct|2aa198||;Token.Punctuation|657b83||;Token.Punctuation.Marker|657b83||;Token.Comment.Single|93a1a1||i;Token.Comment.Special|93a1a1||i`},
	`staroffice`:         {Background: synColorWhite, Tokens: `Token|000080||;Token.Comment|696969||;Token.Error|800000||;Token.Literal|EE0000||;Token.Name|008000||;Token.Text|000080||;Token.Text.Whitespace|000080||;Token.Escape|000080||;Token.Other|000080||;Token.Keyword|000080||;Token.Keyword.Constant|000080||;Token.Keyword.Declaration|000080||;Token.Keyword.Namespace|000080||;Token.Keyword.Pseudo|000080||;Token.Keyword.Reserved|000080||;Token.Keyword.Type|000080||;Token.Name.Attribute|008000||;Token.Name.Builtin|008000||;Token.Name.Builtin.Pseudo|008000||;Token.Name.Class|008000||;Token.Name.Constant|008000||;Token.Name.Decorator|008000||;Token.Name.Entity|008000||;Token.Name.Exception|008000||;Token.Name.Function|008000||;Token.Name.Function.Magic|008000||;Token.Name.Property|008000||;Token.Name.Label|008000||;Token.Name.Namespace|008000||;Token.Name.Other|008000||;Token.Name.Tag|008000||;Token.Name.Variable|008000||;Token.Name.Variable.Class|008000||;Token.Name.Variable.Global|008000||;Token.Name.Variable.Instance|008000||;Token.Name.Variable.Magic|008000||;Token.Literal.Date|EE0000||;Token.Literal.String|EE0000||;Token.Literal.String.Affix|EE0000||;Token.Literal.String.Backtick|EE0000||;Token.Literal.String.Char|EE0000||;Token.Literal.String.Delimiter|EE0000||;Token.Literal.String.Doc|EE0000||;Token.Literal.String.Double|EE0000||;Token.Literal.String.Escape|EE0000||;Token.Literal.String.Heredoc|EE0000||;Token.Literal.String.Interpol|EE0000||;Token.Literal.String.Other|EE0000||;Token.Literal.String.Regex|EE0000||;Token.Literal.String.Single|EE0000||;Token.Literal.String.Symbol|EE0000||;Token.Literal.Number|EE0000||;Token.Literal.Number.Bin|EE0000||;Token.Literal.Number.Float|EE0000||;Token.Literal.Number.Hex|EE0000||;Token.Literal.Number.Integer|EE0000||;Token.Literal.Number.Integer.Long|EE0000||;Token.Literal.Number.Oct|EE0000||;Token.Operator|000080||;Token.Operator.Word|000080||;Token.Punctuation|000080||;Token.Punctuation.Marker|000080||;Token.Comment.Hashbang|696969||;Token.Comment.Multiline|696969||;Token.Comment.Preproc|696969||;Token.Comment.PreprocFile|696969||;Token.Comment.Single|696969||;Token.Comment.Special|696969||;Token.Generic|000080||;Token.Generic.Deleted|000080||;Token.Generic.Emph|000080||;Token.Generic.Error|000080||;Token.Generic.Heading|000080||;Token.Generic.Inserted|000080||;Token.Generic.Output|000080||;Token.Generic.Prompt|000080||;Token.Generic.Strong|000080||;Token.Generic.Subheading|000080||;Token.Generic.EmphStrong|000080||;Token.Generic.Traceback|000080||`},
	`stata-dark`:         {Background: `#232629`, Tokens: `Token|cccccc||;Token.Text|cccccc||;Token.Text.Whitespace|bbbbbb||;Token.Error|a61717|e3d2d2|;Token.Literal|cccccc||;Token.Literal.String|51cc99||;Token.Literal.Number|4FB8CC||;Token.Operator|cccccc||;Token.Name|cccccc||;Token.Name.Function|6a6aff||;Token.Name.Other|e2828e||;Token.Keyword|7686bb||b;Token.Keyword.Constant|7686bb||b;Token.Comment|777777||i;Token.Name.Variable|7AB4DB||b;Token.Name.Variable.Global|BE646C||b;Token.Generic|cccccc||;Token.Generic.Prompt|ffffff||;Token.Escape|cccccc||;Token.Other|cccccc||;Token.Keyword.Declaration|7686bb||b;Token.Keyword.Namespace|7686bb||b;Token.Keyword.Pseudo|7686bb||b;Token.Keyword.Reserved|7686bb||b;Token.Keyword.Type|7686bb||b;Token.Name.Attribute|cccccc||;Token.Name.Builtin|cccccc||;Token.Name.Builtin.Pseudo|cccccc||;Token.Name.Class|cccccc||;Token.Name.Constant|cccccc||;Token.Name.Decorator|cccccc||;Token.Name.Entity|cccccc||;Token.Name.Exception|cccccc||;Token.Name.Function.Magic|6a6aff||;Token.Name.Property|cccccc||;Token.Name.Label|cccccc||;Token.Name.Namespace|cccccc||;Token.Name.Tag|cccccc||;Token.Name.Variable.Class|7AB4DB||b;Token.Name.Variable.Instance|7AB4DB||b;Token.Name.Variable.Magic|7AB4DB||b;Token.Literal.Date|cccccc||;Token.Literal.String.Affix|51cc99||;Token.Literal.String.Backtick|51cc99||;Token.Literal.String.Char|51cc99||;Token.Literal.String.Delimiter|51cc99||;Token.Literal.String.Doc|51cc99||;Token.Literal.String.Double|51cc99||;Token.Literal.String.Escape|51cc99||;Token.Literal.String.Heredoc|51cc99||;Token.Literal.String.Interpol|51cc99||;Token.Literal.String.Other|51cc99||;Token.Literal.String.Regex|51cc99||;Token.Literal.String.Single|51cc99||;Token.Literal.String.Symbol|51cc99||;Token.Literal.Number.Bin|4FB8CC||;Token.Literal.Number.Float|4FB8CC||;Token.Literal.Number.Hex|4FB8CC||;Token.Literal.Number.Integer|4FB8CC||;Token.Literal.Number.Integer.Long|4FB8CC||;Token.Literal.Number.Oct|4FB8CC||;Token.Operator.Word|cccccc||;Token.Punctuation|cccccc||;Token.Punctuation.Marker|cccccc||;Token.Comment.Hashbang|777777||i;Token.Comment.Multiline|777777||i;Token.Comment.Preproc|777777||i;Token.Comment.PreprocFile|777777||i;Token.Comment.Single|777777||i;Token.Comment.Special|777777||i;Token.Generic.Deleted|cccccc||;Token.Generic.Emph|cccccc||;Token.Generic.Error|cccccc||;Token.Generic.Heading|cccccc||;Token.Generic.Inserted|cccccc||;Token.Generic.Output|cccccc||;Token.Generic.Strong|cccccc||;Token.Generic.Subheading|cccccc||;Token.Generic.EmphStrong|cccccc||;Token.Generic.Traceback|cccccc||`},
	`stata-light`:        {Background: synColorWhite, Tokens: `Token|||;Token.Text|111111||;Token.Text.Whitespace|bbbbbb||;Token.Error|a61717|e3d2d2|;Token.Literal|||;Token.Literal.String|7a2424||;Token.Literal.Number|2c2cff||;Token.Operator|||;Token.Name|||;Token.Name.Function|2c2cff||;Token.Name.Other|be646c||;Token.Keyword|353580||b;Token.Keyword.Constant|353580||b;Token.Comment|008800||i;Token.Name.Variable|35baba||b;Token.Name.Variable.Global|b5565e||b;Token.Escape|||;Token.Other|||;Token.Keyword.Declaration|353580||b;Token.Keyword.Namespace|353580||b;Token.Keyword.Pseudo|353580||b;Token.Keyword.Reserved|353580||b;Token.Keyword.Type|353580||b;Token.Name.Attribute|||;Token.Name.Builtin|||;Token.Name.Builtin.Pseudo|||;Token.Name.Class|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function.Magic|2c2cff||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Tag|||;Token.Name.Variable.Class|35baba||b;Token.Name.Variable.Instance|35baba||b;Token.Name.Variable.Magic|35baba||b;Token.Literal.Date|||;Token.Literal.String.Affix|7a2424||;Token.Literal.String.Backtick|7a2424||;Token.Literal.String.Char|7a2424||;Token.Literal.String.Delimiter|7a2424||;Token.Literal.String.Doc|7a2424||;Token.Literal.String.Double|7a2424||;Token.Literal.String.Escape|7a2424||;Token.Literal.String.Heredoc|7a2424||;Token.Literal.String.Interpol|7a2424||;Token.Literal.String.Other|7a2424||;Token.Literal.String.Regex|7a2424||;Token.Literal.String.Single|7a2424||;Token.Literal.String.Symbol|7a2424||;Token.Literal.Number.Bin|2c2cff||;Token.Literal.Number.Float|2c2cff||;Token.Literal.Number.Hex|2c2cff||;Token.Literal.Number.Integer|2c2cff||;Token.Literal.Number.Integer.Long|2c2cff||;Token.Literal.Number.Oct|2c2cff||;Token.Operator.Word|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|008800||i;Token.Comment.Multiline|008800||i;Token.Comment.Preproc|008800||i;Token.Comment.PreprocFile|008800||i;Token.Comment.Single|008800||i;Token.Comment.Special|008800||i;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`tango`:              {Background: `#f8f8f8`, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|f8f8f8||;Token.Error|a40000||;Token.Other|000000||;Token.Comment|8f5902||i;Token.Comment.Multiline|8f5902||i;Token.Comment.Preproc|8f5902||i;Token.Comment.Single|8f5902||i;Token.Comment.Special|8f5902||i;Token.Keyword|204a87||b;Token.Keyword.Constant|204a87||b;Token.Keyword.Declaration|204a87||b;Token.Keyword.Namespace|204a87||b;Token.Keyword.Pseudo|204a87||b;Token.Keyword.Reserved|204a87||b;Token.Keyword.Type|204a87||b;Token.Operator|ce5c00||b;Token.Operator.Word|204a87||b;Token.Punctuation|000000||b;Token.Name|000000||;Token.Name.Attribute|c4a000||;Token.Name.Builtin|204a87||;Token.Name.Builtin.Pseudo|3465a4||;Token.Name.Class|000000||;Token.Name.Constant|000000||;Token.Name.Decorator|5c35cc||b;Token.Name.Entity|ce5c00||;Token.Name.Exception|cc0000||b;Token.Name.Function|000000||;Token.Name.Property|000000||;Token.Name.Label|f57900||;Token.Name.Namespace|000000||;Token.Name.Other|000000||;Token.Name.Tag|204a87||b;Token.Name.Variable|000000||;Token.Name.Variable.Class|000000||;Token.Name.Variable.Global|000000||;Token.Name.Variable.Instance|000000||;Token.Literal|000000||;Token.Literal.Number|0000cf||b;Token.Literal.Number.Float|0000cf||b;Token.Literal.Number.Hex|0000cf||b;Token.Literal.Number.Integer|0000cf||b;Token.Literal.Number.Integer.Long|0000cf||b;Token.Literal.Number.Oct|0000cf||b;Token.Literal.Date|000000||;Token.Literal.String|4e9a06||;Token.Literal.String.Backtick|4e9a06||;Token.Literal.String.Char|4e9a06||;Token.Literal.String.Doc|8f5902||i;Token.Literal.String.Double|4e9a06||;Token.Literal.String.Escape|4e9a06||;Token.Literal.String.Heredoc|4e9a06||;Token.Literal.String.Interpol|4e9a06||;Token.Literal.String.Other|4e9a06||;Token.Literal.String.Regex|4e9a06||;Token.Literal.String.Single|4e9a06||;Token.Literal.String.Symbol|4e9a06||;Token.Generic|000000||;Token.Generic.Deleted|a40000||;Token.Generic.Emph|000000||i;Token.Generic.Error|ef2929||;Token.Generic.Heading|000080||b;Token.Generic.Inserted|00A000||;Token.Generic.Output|000000||i;Token.Generic.Prompt|8f5902||;Token.Generic.Strong|000000||b;Token.Generic.EmphStrong|000000||bi;Token.Generic.Subheading|800080||b;Token.Generic.Traceback|a40000||b;Token.Escape|||;Token.Name.Function.Magic|000000||;Token.Name.Variable.Magic|000000||;Token.Literal.String.Affix|4e9a06||;Token.Literal.String.Delimiter|4e9a06||;Token.Literal.Number.Bin|0000cf||b;Token.Punctuation.Marker|000000||b;Token.Comment.Hashbang|8f5902||i;Token.Comment.PreprocFile|8f5902||i`},
	`trac`:               {Background: synColorWhite, Tokens: `Token|||;Token.Text|||;Token.Text.Whitespace|bbbbbb||;Token.Comment|999988||i;Token.Comment.Preproc|999999||b;Token.Comment.Special|999999||bi;Token.Operator|||b;Token.Literal|||;Token.Literal.String|bb8844||;Token.Literal.String.Regex|808000||;Token.Literal.Number|009999||;Token.Keyword|||b;Token.Keyword.Type|445588||b;Token.Name|||;Token.Name.Builtin|999999||;Token.Name.Function|990000||b;Token.Name.Class|445588||b;Token.Name.Exception|990000||b;Token.Name.Namespace|555555||;Token.Name.Variable|008080||;Token.Name.Constant|008080||;Token.Name.Tag|000080||;Token.Name.Attribute|008080||;Token.Name.Entity|800080||;Token.Generic|||;Token.Generic.Heading|999999||;Token.Generic.Subheading|aaaaaa||;Token.Generic.Deleted|000000|ffdddd|;Token.Generic.Inserted|000000|ddffdd|;Token.Generic.Error|aa0000||;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|555555||;Token.Generic.Output|888888||;Token.Generic.Traceback|aa0000||;Token.Error|a61717|e3d2d2|;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|||b;Token.Keyword.Declaration|||b;Token.Keyword.Namespace|||b;Token.Keyword.Pseudo|||b;Token.Keyword.Reserved|||b;Token.Name.Builtin.Pseudo|999999||;Token.Name.Decorator|||;Token.Name.Function.Magic|990000||b;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Other|||;Token.Name.Variable.Class|008080||;Token.Name.Variable.Global|008080||;Token.Name.Variable.Instance|008080||;Token.Name.Variable.Magic|008080||;Token.Literal.Date|||;Token.Literal.String.Affix|bb8844||;Token.Literal.String.Backtick|bb8844||;Token.Literal.String.Char|bb8844||;Token.Literal.String.Delimiter|bb8844||;Token.Literal.String.Doc|bb8844||;Token.Literal.String.Double|bb8844||;Token.Literal.String.Escape|bb8844||;Token.Literal.String.Heredoc|bb8844||;Token.Literal.String.Interpol|bb8844||;Token.Literal.String.Other|bb8844||;Token.Literal.String.Single|bb8844||;Token.Literal.String.Symbol|bb8844||;Token.Literal.Number.Bin|009999||;Token.Literal.Number.Float|009999||;Token.Literal.Number.Hex|009999||;Token.Literal.Number.Integer|009999||;Token.Literal.Number.Integer.Long|009999||;Token.Literal.Number.Oct|009999||;Token.Operator.Word|||b;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|999988||i;Token.Comment.Multiline|999988||i;Token.Comment.PreprocFile|999988||i;Token.Comment.Single|999988||i`},
	`vim`:                {Background: `#000000`, Tokens: `Token|cccccc||;Token.Text|cccccc||;Token.Text.Whitespace|cccccc||;Token.Comment|000080||;Token.Comment.Preproc|000080||;Token.Comment.Special|cd0000||b;Token.Keyword|cdcd00||;Token.Keyword.Declaration|00cd00||;Token.Keyword.Namespace|cd00cd||;Token.Keyword.Pseudo|cdcd00||;Token.Keyword.Type|00cd00||;Token.Operator|3399cc||;Token.Operator.Word|cdcd00||;Token.Name|cccccc||;Token.Name.Class|00cdcd||;Token.Name.Builtin|cd00cd||;Token.Name.Exception|666699||b;Token.Name.Variable|00cdcd||;Token.Literal|cccccc||;Token.Literal.String|cd0000||;Token.Literal.Number|cd00cd||;Token.Generic|cccccc||;Token.Generic.Heading|000080||b;Token.Generic.Subheading|800080||b;Token.Generic.Deleted|cd0000||;Token.Generic.Inserted|00cd00||;Token.Generic.Error|FF0000||;Token.Generic.Emph|cccccc||i;Token.Generic.Strong|cccccc||b;Token.Generic.EmphStrong|cccccc||bi;Token.Generic.Prompt|000080||b;Token.Generic.Output|888888||;Token.Generic.Traceback|0044DD||;Token.Error|cccccc||;Token.Escape|cccccc||;Token.Other|cccccc||;Token.Keyword.Constant|cdcd00||;Token.Keyword.Reserved|cdcd00||;Token.Name.Attribute|cccccc||;Token.Name.Builtin.Pseudo|cd00cd||;Token.Name.Constant|cccccc||;Token.Name.Decorator|cccccc||;Token.Name.Entity|cccccc||;Token.Name.Function|cccccc||;Token.Name.Function.Magic|cccccc||;Token.Name.Property|cccccc||;Token.Name.Label|cccccc||;Token.Name.Namespace|cccccc||;Token.Name.Other|cccccc||;Token.Name.Tag|cccccc||;Token.Name.Variable.Class|00cdcd||;Token.Name.Variable.Global|00cdcd||;Token.Name.Variable.Instance|00cdcd||;Token.Name.Variable.Magic|00cdcd||;Token.Literal.Date|cccccc||;Token.Literal.String.Affix|cd0000||;Token.Literal.String.Backtick|cd0000||;Token.Literal.String.Char|cd0000||;Token.Literal.String.Delimiter|cd0000||;Token.Literal.String.Doc|cd0000||;Token.Literal.String.Double|cd0000||;Token.Literal.String.Escape|cd0000||;Token.Literal.String.Heredoc|cd0000||;Token.Literal.String.Interpol|cd0000||;Token.Literal.String.Other|cd0000||;Token.Literal.String.Regex|cd0000||;Token.Literal.String.Single|cd0000||;Token.Literal.String.Symbol|cd0000||;Token.Literal.Number.Bin|cd00cd||;Token.Literal.Number.Float|cd00cd||;Token.Literal.Number.Hex|cd00cd||;Token.Literal.Number.Integer|cd00cd||;Token.Literal.Number.Integer.Long|cd00cd||;Token.Literal.Number.Oct|cd00cd||;Token.Punctuation|cccccc||;Token.Punctuation.Marker|cccccc||;Token.Comment.Hashbang|000080||;Token.Comment.Multiline|000080||;Token.Comment.PreprocFile|000080||;Token.Comment.Single|000080||`},
	`vs`:                 {Background: synColorWhite, Tokens: `Token|||;Token.Comment|008000||;Token.Comment.Preproc|0000ff||;Token.Keyword|0000ff||;Token.Operator|||;Token.Operator.Word|0000ff||;Token.Keyword.Type|2b91af||;Token.Name|||;Token.Name.Class|2b91af||;Token.Literal|||;Token.Literal.String|a31515||;Token.Generic|||;Token.Generic.Heading|||b;Token.Generic.Subheading|||b;Token.Generic.Emph|||i;Token.Generic.Strong|||b;Token.Generic.EmphStrong|||bi;Token.Generic.Prompt|||b;Token.Error|||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|0000ff||;Token.Keyword.Declaration|0000ff||;Token.Keyword.Namespace|0000ff||;Token.Keyword.Pseudo|0000ff||;Token.Keyword.Reserved|0000ff||;Token.Name.Attribute|||;Token.Name.Builtin|||;Token.Name.Builtin.Pseudo|||;Token.Name.Constant|||;Token.Name.Decorator|||;Token.Name.Entity|||;Token.Name.Exception|||;Token.Name.Function|||;Token.Name.Function.Magic|||;Token.Name.Property|||;Token.Name.Label|||;Token.Name.Namespace|||;Token.Name.Other|||;Token.Name.Tag|||;Token.Name.Variable|||;Token.Name.Variable.Class|||;Token.Name.Variable.Global|||;Token.Name.Variable.Instance|||;Token.Name.Variable.Magic|||;Token.Literal.Date|||;Token.Literal.String.Affix|a31515||;Token.Literal.String.Backtick|a31515||;Token.Literal.String.Char|a31515||;Token.Literal.String.Delimiter|a31515||;Token.Literal.String.Doc|a31515||;Token.Literal.String.Double|a31515||;Token.Literal.String.Escape|a31515||;Token.Literal.String.Heredoc|a31515||;Token.Literal.String.Interpol|a31515||;Token.Literal.String.Other|a31515||;Token.Literal.String.Regex|a31515||;Token.Literal.String.Single|a31515||;Token.Literal.String.Symbol|a31515||;Token.Literal.Number|||;Token.Literal.Number.Bin|||;Token.Literal.Number.Float|||;Token.Literal.Number.Hex|||;Token.Literal.Number.Integer|||;Token.Literal.Number.Integer.Long|||;Token.Literal.Number.Oct|||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|008000||;Token.Comment.Multiline|008000||;Token.Comment.PreprocFile|008000||;Token.Comment.Single|008000||;Token.Comment.Special|008000||;Token.Generic.Deleted|||;Token.Generic.Error|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Traceback|||`},
	`xcode`:              {Background: synColorWhite, Tokens: `Token|||;Token.Comment|177500||;Token.Comment.Preproc|633820||;Token.Literal|1C01CE||;Token.Literal.String|C41A16||;Token.Literal.String.Char|2300CE||;Token.Operator|000000||;Token.Keyword|A90D91||;Token.Name|000000||;Token.Name.Attribute|836C28||;Token.Name.Class|3F6E75||;Token.Name.Function|000000||;Token.Name.Builtin|A90D91||;Token.Name.Builtin.Pseudo|5B269A||;Token.Name.Variable|000000||;Token.Name.Tag|000000||;Token.Name.Decorator|000000||;Token.Name.Label|000000||;Token.Literal.Number|1C01CE||;Token.Error|000000||;Token.Text|||;Token.Text.Whitespace|||;Token.Escape|||;Token.Other|||;Token.Keyword.Constant|A90D91||;Token.Keyword.Declaration|A90D91||;Token.Keyword.Namespace|A90D91||;Token.Keyword.Pseudo|A90D91||;Token.Keyword.Reserved|A90D91||;Token.Keyword.Type|A90D91||;Token.Name.Constant|000000||;Token.Name.Entity|000000||;Token.Name.Exception|000000||;Token.Name.Function.Magic|000000||;Token.Name.Property|000000||;Token.Name.Namespace|000000||;Token.Name.Other|000000||;Token.Name.Variable.Class|000000||;Token.Name.Variable.Global|000000||;Token.Name.Variable.Instance|000000||;Token.Name.Variable.Magic|000000||;Token.Literal.Date|1C01CE||;Token.Literal.String.Affix|C41A16||;Token.Literal.String.Backtick|C41A16||;Token.Literal.String.Delimiter|C41A16||;Token.Literal.String.Doc|C41A16||;Token.Literal.String.Double|C41A16||;Token.Literal.String.Escape|C41A16||;Token.Literal.String.Heredoc|C41A16||;Token.Literal.String.Interpol|C41A16||;Token.Literal.String.Other|C41A16||;Token.Literal.String.Regex|C41A16||;Token.Literal.String.Single|C41A16||;Token.Literal.String.Symbol|C41A16||;Token.Literal.Number.Bin|1C01CE||;Token.Literal.Number.Float|1C01CE||;Token.Literal.Number.Hex|1C01CE||;Token.Literal.Number.Integer|1C01CE||;Token.Literal.Number.Integer.Long|1C01CE||;Token.Literal.Number.Oct|1C01CE||;Token.Operator.Word|000000||;Token.Punctuation|||;Token.Punctuation.Marker|||;Token.Comment.Hashbang|177500||;Token.Comment.Multiline|177500||;Token.Comment.PreprocFile|177500||;Token.Comment.Single|177500||;Token.Comment.Special|177500||;Token.Generic|||;Token.Generic.Deleted|||;Token.Generic.Emph|||;Token.Generic.Error|||;Token.Generic.Heading|||;Token.Generic.Inserted|||;Token.Generic.Output|||;Token.Generic.Prompt|||;Token.Generic.Strong|||;Token.Generic.Subheading|||;Token.Generic.EmphStrong|||;Token.Generic.Traceback|||`},
	`zenburn`:            {Background: `#3f3f3f`, Tokens: `Token|dcdccc||;Token.Error|e37170||b;Token.Keyword|efdcbc||;Token.Keyword.Type|dfdfbf||b;Token.Keyword.Constant|dca3a3||;Token.Keyword.Declaration|f0dfaf||;Token.Keyword.Namespace|f0dfaf||;Token.Name|dcdccc||;Token.Name.Tag|e89393||b;Token.Name.Entity|cfbfaf||;Token.Name.Constant|dca3a3||;Token.Name.Class|efef8f||;Token.Name.Function|efef8f||;Token.Name.Builtin|efef8f||;Token.Name.Builtin.Pseudo|dcdccc||;Token.Name.Attribute|efef8f||;Token.Name.Exception|c3bf9f||b;Token.Literal|9fafaf||;Token.Literal.String|cc9393||;Token.Literal.String.Doc|7f9f7f||;Token.Literal.String.Interpol|dca3a3||b;Token.Literal.Number|8cd0d3||;Token.Literal.Number.Float|c0bed1||;Token.Operator|f0efd0||;Token.Punctuation|f0efd0||;Token.Comment|7f9f7f||i;Token.Comment.Preproc|dfaf8f||bi;Token.Comment.PreprocFile|cc9393||i;Token.Comment.Special|dfdfdf||bi;Token.Generic|ecbcbc||b;Token.Generic.Emph|ffffff||b;Token.Generic.Output|5b605e||b;Token.Generic.Heading|efefef||b;Token.Generic.Deleted|c3bf9f|313c36|b;Token.Generic.Inserted|709080|313c36|b;Token.Generic.Traceback|80d4aa|2f2f2f|b;Token.Generic.Subheading|efefef||b;Token.Text|dcdccc||;Token.Text.Whitespace|dcdccc||;Token.Escape|dcdccc||;Token.Other|dcdccc||;Token.Keyword.Pseudo|efdcbc||;Token.Keyword.Reserved|efdcbc||;Token.Name.Decorator|dcdccc||;Token.Name.Function.Magic|efef8f||;Token.Name.Property|dcdccc||;Token.Name.Label|dcdccc||;Token.Name.Namespace|dcdccc||;Token.Name.Other|dcdccc||;Token.Name.Variable|dcdccc||;Token.Name.Variable.Class|dcdccc||;Token.Name.Variable.Global|dcdccc||;Token.Name.Variable.Instance|dcdccc||;Token.Name.Variable.Magic|dcdccc||;Token.Literal.Date|9fafaf||;Token.Literal.String.Affix|cc9393||;Token.Literal.String.Backtick|cc9393||;Token.Literal.String.Char|cc9393||;Token.Literal.String.Delimiter|cc9393||;Token.Literal.String.Double|cc9393||;Token.Literal.String.Escape|cc9393||;Token.Literal.String.Heredoc|cc9393||;Token.Literal.String.Other|cc9393||;Token.Literal.String.Regex|cc9393||;Token.Literal.String.Single|cc9393||;Token.Literal.String.Symbol|cc9393||;Token.Literal.Number.Bin|8cd0d3||;Token.Literal.Number.Hex|8cd0d3||;Token.Literal.Number.Integer|8cd0d3||;Token.Literal.Number.Integer.Long|8cd0d3||;Token.Literal.Number.Oct|8cd0d3||;Token.Operator.Word|f0efd0||;Token.Punctuation.Marker|f0efd0||;Token.Comment.Hashbang|7f9f7f||i;Token.Comment.Multiline|7f9f7f||i;Token.Comment.Single|7f9f7f||i;Token.Generic.Error|ecbcbc||b;Token.Generic.Prompt|ecbcbc||b;Token.Generic.Strong|ecbcbc||b;Token.Generic.EmphStrong|ecbcbc||b`},
}

type syntaxGuessLexerInfo struct {
	ClassName      string
	Alias          string
	Priority       float64
	Filenames      []string
	AliasFilenames []string
}

var syntaxGuessLexers = []syntaxGuessLexerInfo{
	{ClassName: `ABAPLexer`, Alias: `abap`, Filenames: []string{`*.abap`, `*.ABAP`}},
	{ClassName: `AMDGPULexer`, Alias: `amdgpu`, Filenames: []string{`*.isa`}},
	{ClassName: `APLLexer`, Alias: `apl`, Filenames: []string{`*.apl`, `*.aplf`, `*.aplo`, `*.apln`, `*.aplc`, `*.apli`, `*.dyalog`}},
	{ClassName: `AbnfLexer`, Alias: `abnf`, Filenames: []string{`*.abnf`}},
	{ClassName: `ActionScript3Lexer`, Alias: `actionscript3`, Filenames: []string{`*.as`}},
	{ClassName: `ActionScriptLexer`, Alias: `actionscript`, Filenames: []string{`*.as`}},
	{ClassName: `AdaLexer`, Alias: `ada`, Filenames: []string{`*.adb`, `*.ads`, `*.ada`}},
	{ClassName: `AdlLexer`, Alias: `adl`, Filenames: []string{`*.adl`, `*.adls`, `*.adlf`, `*.adlx`}},
	{ClassName: `AgdaLexer`, Alias: `agda`, Filenames: []string{`*.agda`}},
	{ClassName: `AheuiLexer`, Alias: `aheui`, Filenames: []string{`*.aheui`}},
	{ClassName: `AlloyLexer`, Alias: `alloy`, Filenames: []string{`*.als`}},
	{ClassName: `AmbientTalkLexer`, Alias: synAliasAmbientTalk, Filenames: []string{`*.at`}},
	{ClassName: `AmplLexer`, Alias: `ampl`, Filenames: []string{`*.run`}},
	{ClassName: `Angular2HtmlLexer`, Alias: `html+ng2`, Filenames: []string{`*.ng2`}},
	{ClassName: `AntlrActionScriptLexer`, Alias: `antlr-actionscript`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrCSharpLexer`, Alias: `antlr-csharp`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrCppLexer`, Alias: `antlr-cpp`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrJavaLexer`, Alias: `antlr-java`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrObjectiveCLexer`, Alias: `antlr-objc`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrPerlLexer`, Alias: `antlr-perl`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrPythonLexer`, Alias: `antlr-python`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `AntlrRubyLexer`, Alias: `antlr-ruby`, Filenames: []string{`*.G`, `*.g`}},
	{ClassName: `ApacheConfLexer`, Alias: synAliasApacheConf, Filenames: []string{`.htaccess`, `apache.conf`, `apache2.conf`}},
	{ClassName: `AppleScriptLexer`, Alias: `applescript`, Filenames: []string{`*.applescript`}},
	{ClassName: `ArduinoLexer`, Alias: `arduino`, Priority: 0.1, Filenames: []string{`*.ino`}},
	{ClassName: `ArrowLexer`, Alias: `arrow`, Filenames: []string{`*.arw`}},
	{ClassName: `ArturoLexer`, Alias: `arturo`, Filenames: []string{`*.art`}},
	{ClassName: `AscLexer`, Alias: `asc`, Filenames: []string{`*.asc`, `*.pem`, `id_dsa`, `id_ecdsa`, `id_ecdsa_sk`, `id_ed25519`, `id_ed25519_sk`, `id_rsa`}},
	{ClassName: `Asn1Lexer`, Alias: `asn1`, Filenames: []string{`*.asn1`}},
	{ClassName: `AspectJLexer`, Alias: `aspectj`, Filenames: []string{`*.aj`}},
	{ClassName: `AsymptoteLexer`, Alias: `asymptote`, Filenames: []string{`*.asy`}},
	{ClassName: `AugeasLexer`, Alias: `augeas`, Filenames: []string{`*.aug`}},
	{ClassName: `AutoItLexer`, Alias: `autoit`, Filenames: []string{`*.au3`}},
	{ClassName: `AutohotkeyLexer`, Alias: `autohotkey`, Filenames: []string{`*.ahk`, `*.ahkl`}},
	{ClassName: `AwkLexer`, Alias: `awk`, Filenames: []string{`*.awk`}},
	{ClassName: `BBCBasicLexer`, Alias: `bbcbasic`, Filenames: []string{`*.bbc`}},
	{ClassName: `BCLexer`, Alias: `bc`, Filenames: []string{`*.bc`}},
	{ClassName: `BQNLexer`, Alias: `bqn`, Filenames: []string{`*.bqn`}},
	{ClassName: `BSTLexer`, Alias: `bst`, Filenames: []string{`*.bst`}},
	{ClassName: `BareLexer`, Alias: `bare`, Filenames: []string{`*.bare`}},
	{ClassName: `BashLexer`, Alias: synAliasBash, Filenames: []string{`*.sh`, `*.ksh`, `*.bash`, `*.ebuild`, `*.eclass`, `*.exheres-0`, `*.exlib`, `*.zsh`, `.bashrc`, `bashrc`, `.bash_*`, `bash_*`, `zshrc`, `.zshrc`, `.kshrc`, `kshrc`, `PKGBUILD`}},
	{ClassName: `BashSessionLexer`, Alias: `console`, Filenames: []string{`*.sh-session`, `*.shell-session`}},
	{ClassName: `BatchLexer`, Alias: synAliasBatch, Filenames: []string{`*.bat`, `*.cmd`}},
	{ClassName: `BddLexer`, Alias: `bdd`, Filenames: []string{`*.feature`}},
	{ClassName: `BefungeLexer`, Alias: `befunge`, Filenames: []string{`*.befunge`}},
	{ClassName: `BerryLexer`, Alias: `berry`, Filenames: []string{`*.be`}},
	{ClassName: `BibTeXLexer`, Alias: `bibtex`, Filenames: []string{`*.bib`}},
	{ClassName: `BitBakeLexer`, Alias: `bitbake`, Filenames: []string{`*.bbclass`, `*.bbappend`}},
	{ClassName: `BlitzBasicLexer`, Alias: synAliasBlitzBasic, Filenames: []string{`*.bb`, `*.decls`}},
	{ClassName: `BlitzMaxLexer`, Alias: `blitzmax`, Filenames: []string{`*.bmx`}},
	{ClassName: `BlueprintLexer`, Alias: `blueprint`, Filenames: []string{`*.blp`}},
	{ClassName: `BnfLexer`, Alias: `bnf`, Filenames: []string{`*.bnf`}},
	{ClassName: `BoaLexer`, Alias: `boa`, Filenames: []string{`*.boa`}},
	{ClassName: `BooLexer`, Alias: `boo`, Filenames: []string{`*.boo`}},
	{ClassName: `BoogieLexer`, Alias: `boogie`, Filenames: []string{`*.bpl`}},
	{ClassName: `BrainfuckLexer`, Alias: `brainfuck`, Filenames: []string{`*.bf`, `*.b`}},
	{ClassName: `BugsLexer`, Alias: synAliasBugs, Filenames: []string{`*.bug`}},
	{ClassName: `CAmkESLexer`, Alias: `camkes`, Filenames: []string{`*.camkes`, `*.idl4`}},
	{ClassName: `CELLexer`, Alias: `cel`, Filenames: []string{`*.cel`}},
	{ClassName: `CLexer`, Alias: `c`, Priority: 0.1, Filenames: []string{`*.c`, `*.h`, `*.idc`, `*.x[bp]m`}},
	{ClassName: `CMakeLexer`, Alias: `cmake`, Filenames: []string{`*.cmake`, `CMakeLists.txt`}},
	{ClassName: `CObjdumpLexer`, Alias: `c-objdump`, Filenames: []string{`*.c-objdump`}},
	{ClassName: `CPSALexer`, Alias: `cpsa`, Filenames: []string{`*.cpsa`}},
	{ClassName: `CSSUL4Lexer`, Alias: `css+ul4`, Filenames: []string{`*.cssul4`}},
	{ClassName: `CSharpAspxLexer`, Alias: `aspx-cs`, Filenames: []string{`*.aspx`, `*.asax`, `*.ascx`, `*.ashx`, `*.asmx`, `*.axd`}},
	{ClassName: `CSharpLexer`, Alias: synAliasCSharp, Filenames: []string{`*.cs`}},
	{ClassName: `Ca65Lexer`, Alias: `ca65`, Filenames: []string{`*.s`}},
	{ClassName: `CaddyfileLexer`, Alias: `caddyfile`, Filenames: []string{`Caddyfile`}},
	{ClassName: `CadlLexer`, Alias: `cadl`, Filenames: []string{`*.cadl`}},
	{ClassName: `CapDLLexer`, Alias: `capdl`, Filenames: []string{`*.cdl`}},
	{ClassName: `CapnProtoLexer`, Alias: `capnp`, Filenames: []string{`*.capnp`}},
	{ClassName: `CarbonLexer`, Alias: `carbon`, Filenames: []string{`*.carbon`}},
	{ClassName: `CbmBasicV2Lexer`, Alias: `cbmbas`, Filenames: []string{`*.bas`}},
	{ClassName: `CddlLexer`, Alias: `cddl`, Filenames: []string{`*.cddl`}},
	{ClassName: `CeylonLexer`, Alias: `ceylon`, Filenames: []string{`*.ceylon`}},
	{ClassName: `Cfengine3Lexer`, Alias: `cfengine3`, Filenames: []string{`*.cf`}},
	{ClassName: `ChaiscriptLexer`, Alias: `chaiscript`, Filenames: []string{`*.chai`}},
	{ClassName: `ChapelLexer`, Alias: `chapel`, Filenames: []string{`*.chpl`}},
	{ClassName: `CharmciLexer`, Alias: `charmci`, Priority: 0.1, Filenames: []string{`*.ci`}},
	{ClassName: `CheetahLexer`, Alias: `cheetah`, Filenames: []string{`*.tmpl`, `*.spt`}},
	{ClassName: `CirruLexer`, Alias: `cirru`, Filenames: []string{`*.cirru`}},
	{ClassName: `ClayLexer`, Alias: `clay`, Filenames: []string{`*.clay`}},
	{ClassName: `CleanLexer`, Alias: `clean`, Filenames: []string{`*.icl`, `*.dcl`}},
	{ClassName: `ClojureLexer`, Alias: `clojure`, Filenames: []string{`*.clj`, `*.cljc`}},
	{ClassName: `ClojureScriptLexer`, Alias: `clojurescript`, Filenames: []string{`*.cljs`}},
	{ClassName: `CobolFreeformatLexer`, Alias: `cobolfree`, Filenames: []string{`*.cbl`, `*.CBL`}},
	{ClassName: `CobolLexer`, Alias: `cobol`, Filenames: []string{`*.cob`, `*.COB`, `*.cpy`, `*.CPY`}},
	{ClassName: `CodeQLLexer`, Alias: `codeql`, Filenames: []string{`*.ql`, `*.qll`}},
	{ClassName: `CoffeeScriptLexer`, Alias: synAliasCoffeeScript, Filenames: []string{`*.coffee`}},
	{ClassName: `ColdfusionCFCLexer`, Alias: `cfc`, Filenames: []string{`*.cfc`}},
	{ClassName: `ColdfusionHtmlLexer`, Alias: `cfm`, Filenames: []string{`*.cfm`, `*.cfml`}},
	{ClassName: `Comal80Lexer`, Alias: `comal`, Filenames: []string{`*.cml`, `*.comal`}},
	{ClassName: `CommonLispLexer`, Alias: synAliasCommonLisp, Filenames: []string{`*.cl`, `*.lisp`}},
	{ClassName: `ComponentPascalLexer`, Alias: `componentpascal`, Filenames: []string{`*.cp`, `*.cps`}},
	{ClassName: `CplintLexer`, Alias: `cplint`, Filenames: []string{`*.ecl`, `*.prolog`, `*.pro`, `*.pl`, `*.P`, `*.lpad`, `*.cpl`}},
	{ClassName: `CppLexer`, Alias: `cpp`, Priority: 0.1, Filenames: []string{`*.cpp`, `*.hpp`, `*.c++`, `*.h++`, `*.cc`, `*.hh`, `*.cxx`, `*.hxx`, `*.C`, `*.H`, `*.cp`, `*.CPP`, `*.tpp`, `*.cppm`, `*.ixx`, `*.mxx`, `*.ipp`}},
	{ClassName: `CppObjdumpLexer`, Alias: synAliasCPPObjdump, Filenames: []string{`*.cpp-objdump`, `*.c++-objdump`, `*.cxx-objdump`}},
	{ClassName: `CrmshLexer`, Alias: `crmsh`, Filenames: []string{`*.crmsh`, `*.pcmk`}},
	{ClassName: `CrocLexer`, Alias: `croc`, Filenames: []string{`*.croc`}},
	{ClassName: `CryptolLexer`, Alias: `cryptol`, Filenames: []string{`*.cry`}},
	{ClassName: `CrystalLexer`, Alias: `cr`, Filenames: []string{`*.cr`}},
	{ClassName: `CsoundDocumentLexer`, Alias: `csound-document`, Filenames: []string{`*.csd`}},
	{ClassName: `CsoundOrchestraLexer`, Alias: `csound`, Filenames: []string{`*.orc`, `*.udo`}},
	{ClassName: `CsoundScoreLexer`, Alias: `csound-score`, Filenames: []string{`*.sco`}},
	{ClassName: `CssDjangoLexer`, Alias: synAliasCSSDjango, Filenames: []string{`*.css.j2`, `*.css.jinja2`}, AliasFilenames: []string{synGlobCSS}},
	{ClassName: `CssErbLexer`, Alias: synAliasCSSRuby, AliasFilenames: []string{synGlobCSS}},
	{ClassName: `CssGenshiLexer`, Alias: synAliasCSSGenshiText, AliasFilenames: []string{synGlobCSS}},
	{ClassName: `CssLexer`, Alias: `css`, Filenames: []string{synGlobCSS}},
	{ClassName: `CssPhpLexer`, Alias: `css+php`, AliasFilenames: []string{synGlobCSS}},
	{ClassName: `CssSmartyLexer`, Alias: `css+smarty`, AliasFilenames: []string{synGlobCSS, synGlobTPL}},
	{ClassName: `CudaLexer`, Alias: `cuda`, Priority: 0.1, Filenames: []string{`*.cu`, `*.cuh`}},
	{ClassName: `CypherLexer`, Alias: `cypher`, Filenames: []string{`*.cyp`, `*.cypher`}},
	{ClassName: `CythonLexer`, Alias: synAliasCython, Filenames: []string{`*.pyx`, `*.pxd`, `*.pxi`}},
	{ClassName: `DLexer`, Alias: `d`, Filenames: []string{`*.d`, `*.di`}},
	{ClassName: `DObjdumpLexer`, Alias: `d-objdump`, Filenames: []string{`*.d-objdump`}},
	{ClassName: `DarcsPatchLexer`, Alias: `dpatch`, Filenames: []string{`*.dpatch`, `*.darcspatch`}},
	{ClassName: `DartLexer`, Alias: `dart`, Filenames: []string{`*.dart`}},
	{ClassName: `Dasm16Lexer`, Alias: `dasm16`, Filenames: []string{`*.dasm16`, `*.dasm`}},
	{ClassName: `DaxLexer`, Alias: `dax`, Filenames: []string{`*.dax`}},
	{ClassName: `DebianControlLexer`, Alias: `debcontrol`, Filenames: []string{`control`}},
	{ClassName: `DebianSourcesLexer`, Alias: `debian.sources`, Filenames: []string{`*.sources`}},
	{ClassName: `DelphiLexer`, Alias: synAliasDelphi, Filenames: []string{`*.pas`, `*.dpr`}},
	{ClassName: `DesktopLexer`, Alias: `desktop`, Filenames: []string{`*.desktop`}},
	{ClassName: `DevicetreeLexer`, Alias: `devicetree`, Filenames: []string{`*.dts`, `*.dtsi`}},
	{ClassName: `DgLexer`, Alias: `dg`, Filenames: []string{`*.dg`}},
	{ClassName: `DiffLexer`, Alias: synAliasDiff, Filenames: []string{`*.diff`, `*.patch`}},
	{ClassName: `DnsZoneLexer`, Alias: `zone`, Filenames: []string{`*.zone`}},
	{ClassName: `DockerLexer`, Alias: synAliasDocker, Filenames: []string{`Dockerfile`, `*.docker`}},
	{ClassName: `DtdLexer`, Alias: `dtd`, Filenames: []string{`*.dtd`}},
	{ClassName: `DuelLexer`, Alias: synAliasDuel, Filenames: []string{`*.duel`, `*.jbst`}},
	{ClassName: `DylanConsoleLexer`, Alias: `dylan-console`, Filenames: []string{`*.dylan-console`}},
	{ClassName: `DylanLexer`, Alias: `dylan`, Filenames: []string{`*.dylan`, `*.dyl`, `*.intr`}},
	{ClassName: `DylanLidLexer`, Alias: `dylan-lid`, Filenames: []string{`*.lid`, `*.hdp`}},
	{ClassName: `ECLLexer`, Alias: `ecl`, Filenames: []string{`*.ecl`}},
	{ClassName: `ECLexer`, Alias: `ec`, Priority: 0.1, Filenames: []string{`*.ec`, `*.eh`}},
	{ClassName: `EarlGreyLexer`, Alias: synAliasEarlGrey, Filenames: []string{`*.eg`}},
	{ClassName: `EasytrieveLexer`, Alias: `easytrieve`, Filenames: []string{`*.ezt`, `*.mac`}},
	{ClassName: `EbnfLexer`, Alias: `ebnf`, Filenames: []string{`*.ebnf`}},
	{ClassName: `EiffelLexer`, Alias: `eiffel`, Filenames: []string{`*.e`}},
	{ClassName: `ElixirLexer`, Alias: synAliasElixir, Filenames: []string{`*.ex`, `*.eex`, `*.exs`, `*.leex`}},
	{ClassName: `ElmLexer`, Alias: `elm`, Filenames: []string{`*.elm`}},
	{ClassName: `ElpiLexer`, Alias: `elpi`, Filenames: []string{`*.elpi`}},
	{ClassName: `EmacsLispLexer`, Alias: synAliasEmacsLisp, Filenames: []string{`*.el`}},
	{ClassName: `EmailLexer`, Alias: `email`, Filenames: []string{`*.eml`}},
	{ClassName: `ErlangLexer`, Alias: `erlang`, Filenames: []string{`*.erl`, `*.hrl`, `*.es`, `*.escript`}},
	{ClassName: `ErlangShellLexer`, Alias: `erl`, Filenames: []string{`*.erl-sh`}},
	{ClassName: `EvoqueHtmlLexer`, Alias: `html+evoque`, AliasFilenames: []string{synGlobHTML}},
	{ClassName: `EvoqueLexer`, Alias: `evoque`, Filenames: []string{`*.evoque`}},
	{ClassName: `EvoqueXmlLexer`, Alias: `xml+evoque`, AliasFilenames: []string{synGlobXML}},
	{ClassName: `ExeclineLexer`, Alias: `execline`, Filenames: []string{`*.exec`}},
	{ClassName: `EzhilLexer`, Alias: `ezhil`, Filenames: []string{`*.n`}},
	{ClassName: `FSharpLexer`, Alias: `fsharp`, Filenames: []string{`*.fs`, `*.fsi`, `*.fsx`}},
	{ClassName: `FStarLexer`, Alias: `fstar`, Filenames: []string{`*.fst`, `*.fsti`}},
	{ClassName: `FactorLexer`, Alias: `factor`, Filenames: []string{`*.factor`}},
	{ClassName: `FancyLexer`, Alias: `fancy`, Filenames: []string{`*.fy`, `*.fancypack`}},
	{ClassName: `FantomLexer`, Alias: `fan`, Filenames: []string{`*.fan`}},
	{ClassName: `FelixLexer`, Alias: `felix`, Filenames: []string{`*.flx`, `*.flxh`}},
	{ClassName: `FennelLexer`, Alias: `fennel`, Filenames: []string{`*.fnl`, `*.fnlm`}},
	{ClassName: `FiftLexer`, Alias: `fift`, Filenames: []string{`*.fif`}},
	{ClassName: `FishShellLexer`, Alias: `fish`, Filenames: []string{`*.fish`, `*.load`}},
	{ClassName: `FloScriptLexer`, Alias: `floscript`, Filenames: []string{`*.flo`}},
	{ClassName: `ForthLexer`, Alias: `forth`, Filenames: []string{`*.frt`, `*.fs`}},
	{ClassName: `FortranFixedLexer`, Alias: `fortranfixed`, Filenames: []string{`*.f`, `*.F`}},
	{ClassName: `FortranLexer`, Alias: `fortran`, Filenames: []string{`*.f03`, `*.f90`, `*.F03`, `*.F90`}},
	{ClassName: `FoxProLexer`, Alias: synAliasFoxPro, Filenames: []string{`*.PRG`, `*.prg`}},
	{ClassName: `FreeFemLexer`, Alias: `freefem`, Priority: 0.1, Filenames: []string{`*.edp`}},
	{ClassName: `FuncLexer`, Alias: `func`, Filenames: []string{`*.fc`, `*.func`}},
	{ClassName: `FutharkLexer`, Alias: `futhark`, Filenames: []string{`*.fut`}},
	{ClassName: `GAPConsoleLexer`, Alias: `gap-console`, Filenames: []string{`*.tst`}},
	{ClassName: `GAPLexer`, Alias: `gap`, Filenames: []string{`*.g`, `*.gd`, `*.gi`, `*.gap`}},
	{ClassName: `GDScriptLexer`, Alias: `gdscript`, Filenames: []string{`*.gd`}},
	{ClassName: `GLShaderLexer`, Alias: `glsl`, Filenames: []string{`*.vert`, `*.frag`, `*.geo`}},
	{ClassName: `GSQLLexer`, Alias: `gsql`, Filenames: []string{`*.gsql`}},
	{ClassName: `GasLexer`, Alias: `gas`, Filenames: []string{`*.s`, `*.S`}},
	{ClassName: `GcodeLexer`, Alias: `gcode`, Filenames: []string{`*.gcode`}},
	{ClassName: `GenshiLexer`, Alias: synAliasGenshi, Filenames: []string{`*.kid`}, AliasFilenames: []string{synGlobXML}},
	{ClassName: `GettextLexer`, Alias: `pot`, Filenames: []string{`*.pot`, `*.po`}},
	{ClassName: `GherkinLexer`, Alias: `gherkin`, Filenames: []string{`*.feature`}},
	{ClassName: `GleamLexer`, Alias: `gleam`, Filenames: []string{`*.gleam`}},
	{ClassName: `GnuplotLexer`, Alias: `gnuplot`, Filenames: []string{`*.plot`, `*.plt`}},
	{ClassName: `GoLexer`, Alias: `go`, Filenames: []string{`*.go`}},
	{ClassName: `GoloLexer`, Alias: `golo`, Filenames: []string{`*.golo`}},
	{ClassName: `GoodDataCLLexer`, Alias: `gooddata-cl`, Filenames: []string{`*.gdc`}},
	{ClassName: `GoogleSqlLexer`, Alias: `googlesql`, Filenames: []string{`*.googlesql`, `*.googlesql.sql`}},
	{ClassName: `GosuLexer`, Alias: `gosu`, Filenames: []string{`*.gs`, `*.gsx`, `*.gsp`, `*.vark`}},
	{ClassName: `GosuTemplateLexer`, Alias: `gst`, Filenames: []string{`*.gst`}},
	{ClassName: `GraphQLLexer`, Alias: `graphql`, Filenames: []string{`*.graphql`}},
	{ClassName: `GraphvizLexer`, Alias: `graphviz`, Filenames: []string{`*.gv`, `*.dot`}},
	{ClassName: `GroffLexer`, Alias: synAliasGroff, Filenames: []string{`*.[1-9]`, `*.man`, `*.1p`, `*.3pm`}},
	{ClassName: `GroovyLexer`, Alias: `groovy`, Filenames: []string{`*.groovy`, `*.gradle`}},
	{ClassName: `HLSLShaderLexer`, Alias: `hlsl`, Filenames: []string{`*.hlsl`, `*.hlsli`}},
	{ClassName: `HTMLUL4Lexer`, Alias: `html+ul4`, Filenames: []string{`*.htmlul4`}},
	{ClassName: `HamlLexer`, Alias: `haml`, Filenames: []string{`*.haml`}},
	{ClassName: `HandlebarsHtmlLexer`, Alias: `html+handlebars`, Filenames: []string{`*.handlebars`, `*.hbs`}},
	{ClassName: `HareLexer`, Alias: `hare`, Filenames: []string{`*.ha`}},
	{ClassName: `HaskellLexer`, Alias: `haskell`, Filenames: []string{`*.hs`}},
	{ClassName: `HaxeLexer`, Alias: synAliasHaxe, Filenames: []string{`*.hx`, `*.hxsl`}},
	{ClassName: `HsailLexer`, Alias: `hsail`, Filenames: []string{`*.hsail`}},
	{ClassName: `HspecLexer`, Alias: `hspec`, Filenames: []string{`*Spec.hs`}},
	{ClassName: `HtmlDjangoLexer`, Alias: synAliasHTMLDjango, Filenames: []string{`*.html.j2`, `*.htm.j2`, `*.xhtml.j2`, `*.html.jinja2`, `*.htm.jinja2`, `*.xhtml.jinja2`}, AliasFilenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML}},
	{ClassName: `HtmlGenshiLexer`, Alias: synAliasHTMLGenshi, AliasFilenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML}},
	{ClassName: `HtmlLexer`, Alias: synAliasHTML, Filenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML, synGlobXSLT}},
	{ClassName: `HtmlPhpLexer`, Alias: `html+php`, Filenames: []string{`*.phtml`}, AliasFilenames: []string{`*.php`, synGlobHTML, synGlobHTM, synGlobXHTML, `*.php[345]`}},
	{ClassName: `HtmlSmartyLexer`, Alias: `html+smarty`, AliasFilenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML, synGlobTPL}},
	{ClassName: `HxmlLexer`, Alias: `haxeml`, Filenames: []string{`*.hxml`}},
	{ClassName: `HyLexer`, Alias: `hylang`, Filenames: []string{`*.hy`}},
	{ClassName: `HybrisLexer`, Alias: `hybris`, Filenames: []string{`*.hyb`}},
	{ClassName: `IDLLexer`, Alias: `idl`, Filenames: []string{`*.pro`}},
	{ClassName: `IconLexer`, Alias: `icon`, Filenames: []string{`*.icon`, `*.ICON`}},
	{ClassName: `IdrisLexer`, Alias: `idris`, Filenames: []string{`*.idr`}},
	{ClassName: `IgorLexer`, Alias: synAliasIgor, Filenames: []string{`*.ipf`}},
	{ClassName: `Inform6Lexer`, Alias: `inform6`, Filenames: []string{`*.inf`}},
	{ClassName: `Inform6TemplateLexer`, Alias: `i6t`, Filenames: []string{`*.i6t`}},
	{ClassName: `Inform7Lexer`, Alias: `inform7`, Filenames: []string{`*.ni`, `*.i7x`}},
	{ClassName: `IniLexer`, Alias: `ini`, Filenames: []string{`*.ini`, `*.cfg`, `*.inf`, `.editorconfig`}},
	{ClassName: `IoLexer`, Alias: `io`, Filenames: []string{`*.io`}},
	{ClassName: `IokeLexer`, Alias: `ioke`, Filenames: []string{`*.ik`}},
	{ClassName: `IrcLogsLexer`, Alias: `irc`, Filenames: []string{`*.weechatlog`}},
	{ClassName: `IsabelleLexer`, Alias: `isabelle`, Filenames: []string{`*.thy`}},
	{ClassName: `JLexer`, Alias: `j`, Filenames: []string{`*.ijs`}},
	{ClassName: `JMESPathLexer`, Alias: `jmespath`, Filenames: []string{`*.jp`}},
	{ClassName: `JSLTLexer`, Alias: `jslt`, Filenames: []string{`*.jslt`}},
	{ClassName: `JagsLexer`, Alias: `jags`, Filenames: []string{`*.jag`, `*.bug`}},
	{ClassName: `JanetLexer`, Alias: `janet`, Filenames: []string{`*.janet`, `*.jdn`}},
	{ClassName: `JasminLexer`, Alias: `jasmin`, Filenames: []string{`*.j`}},
	{ClassName: `JavaLexer`, Alias: synAliasJava, Filenames: []string{`*.java`}},
	{ClassName: `JavascriptDjangoLexer`, Alias: synAliasJavaScriptDjango, Filenames: []string{`*.js.j2`, `*.js.jinja2`}, AliasFilenames: []string{synGlobJS}},
	{ClassName: `JavascriptErbLexer`, Alias: synAliasJavaScriptRuby, AliasFilenames: []string{synGlobJS}},
	{ClassName: `JavascriptGenshiLexer`, Alias: synAliasJSGenshiText, AliasFilenames: []string{synGlobJS}},
	{ClassName: `JavascriptLexer`, Alias: synAliasJavaScript, Filenames: []string{synGlobJS, `*.jsm`, `*.mjs`, `*.cjs`}},
	{ClassName: `JavascriptPhpLexer`, Alias: synAliasJavaScriptPHP, AliasFilenames: []string{synGlobJS}},
	{ClassName: `JavascriptSmartyLexer`, Alias: synAliasJavaScriptSmarty, AliasFilenames: []string{synGlobJS, synGlobTPL}},
	{ClassName: `JavascriptUL4Lexer`, Alias: `js+ul4`, Filenames: []string{`*.jsul4`}},
	{ClassName: `JclLexer`, Alias: `jcl`, Filenames: []string{`*.jcl`}},
	{ClassName: `JsgfLexer`, Alias: `jsgf`, Filenames: []string{`*.jsgf`}},
	{ClassName: `Json5Lexer`, Alias: `json5`, Filenames: []string{`*.json5`}},
	{ClassName: `JsonLdLexer`, Alias: `jsonld`, Filenames: []string{`*.jsonld`}},
	{ClassName: `JsonLexer`, Alias: synAliasJSON, Filenames: []string{`*.json`, `*.jsonl`, `*.ndjson`, `Pipfile.lock`, `*.module`, `*.xc`}},
	{ClassName: `JsonnetLexer`, Alias: `jsonnet`, Filenames: []string{`*.jsonnet`, `*.libsonnet`}},
	{ClassName: `JspLexer`, Alias: `jsp`, Filenames: []string{`*.jsp`}},
	{ClassName: `JsxLexer`, Alias: `jsx`, Filenames: []string{`*.jsx`, `*.react`}},
	{ClassName: `JuliaLexer`, Alias: `julia`, Filenames: []string{`*.jl`}},
	{ClassName: `JuttleLexer`, Alias: `juttle`, Filenames: []string{`*.juttle`}},
	{ClassName: `KLexer`, Alias: `k`, Filenames: []string{`*.k`}},
	{ClassName: `KalLexer`, Alias: `kal`, Filenames: []string{`*.kal`}},
	{ClassName: `KconfigLexer`, Alias: synAliasKConfig, Filenames: []string{`Kconfig*`, `*Config.in*`, `external.in*`, `standard-modules.in`}},
	{ClassName: `KernelLogLexer`, Alias: `kmsg`, Filenames: []string{`*.kmsg`, `*.dmesg`}},
	{ClassName: `KokaLexer`, Alias: `koka`, Filenames: []string{`*.kk`, `*.kki`}},
	{ClassName: `KotlinLexer`, Alias: `kotlin`, Filenames: []string{`*.kt`, `*.kts`}},
	{ClassName: `KuinLexer`, Alias: `kuin`, Filenames: []string{`*.kn`}},
	{ClassName: `KustoLexer`, Alias: `kql`, Filenames: []string{`*.kql`, `*.kusto`, `.csl`}},
	{ClassName: `LSLLexer`, Alias: `lsl`, Filenames: []string{`*.lsl`}},
	{ClassName: `LassoCssLexer`, Alias: `css+lasso`, AliasFilenames: []string{synGlobCSS}},
	{ClassName: `LassoHtmlLexer`, Alias: `html+lasso`, AliasFilenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML, `*.lasso`, `*.lasso[89]`, `*.incl`, synGlobInc, `*.las`}},
	{ClassName: `LassoJavascriptLexer`, Alias: synAliasJavaScriptLasso, AliasFilenames: []string{synGlobJS}},
	{ClassName: `LassoLexer`, Alias: synAliasLasso, Filenames: []string{`*.lasso`, `*.lasso[89]`}, AliasFilenames: []string{`*.incl`, synGlobInc, `*.las`}},
	{ClassName: `LassoXmlLexer`, Alias: `xml+lasso`, AliasFilenames: []string{synGlobXML, `*.lasso`, `*.lasso[89]`, `*.incl`, synGlobInc, `*.las`}},
	{ClassName: `LdaprcLexer`, Alias: `ldapconf`, Filenames: []string{`.ldaprc`, `ldaprc`, `ldap.conf`}},
	{ClassName: `LdifLexer`, Alias: `ldif`, Filenames: []string{`*.ldif`}},
	{ClassName: `Lean3Lexer`, Alias: `lean`, Filenames: []string{`*.lean`}},
	{ClassName: `Lean4Lexer`, Alias: `lean4`, Filenames: []string{`*.lean`}},
	{ClassName: `LessCssLexer`, Alias: `less`, Filenames: []string{`*.less`}},
	{ClassName: `LighttpdConfLexer`, Alias: `lighttpd`, Filenames: []string{`lighttpd.conf`}},
	{ClassName: `LilyPondLexer`, Alias: `lilypond`, Filenames: []string{`*.ly`}},
	{ClassName: `LimboLexer`, Alias: `limbo`, Filenames: []string{`*.b`}},
	{ClassName: `LiquidLexer`, Alias: `liquid`, Filenames: []string{`*.liquid`}},
	{ClassName: `LiterateAgdaLexer`, Alias: `literate-agda`, Filenames: []string{`*.lagda`}},
	{ClassName: `LiterateCryptolLexer`, Alias: synAliasLiterateCryptol, Filenames: []string{`*.lcry`}},
	{ClassName: `LiterateHaskellLexer`, Alias: synAliasLiterateHaskell, Filenames: []string{`*.lhs`}},
	{ClassName: `LiterateIdrisLexer`, Alias: synAliasLiterateIdris, Filenames: []string{`*.lidr`}},
	{ClassName: `LiveScriptLexer`, Alias: `livescript`, Filenames: []string{`*.ls`}},
	{ClassName: `LlvmLexer`, Alias: `llvm`, Filenames: []string{`*.ll`}},
	{ClassName: `LlvmMirLexer`, Alias: `llvm-mir`, Filenames: []string{`*.mir`}},
	{ClassName: `LogosLexer`, Alias: `logos`, Priority: 0.25, Filenames: []string{`*.x`, `*.xi`, `*.xm`, `*.xmi`}},
	{ClassName: `LogtalkLexer`, Alias: `logtalk`, Filenames: []string{`*.lgt`, `*.logtalk`}},
	{ClassName: `LuaLexer`, Alias: `lua`, Filenames: []string{`*.lua`, `*.wlua`}},
	{ClassName: `LuauLexer`, Alias: `luau`, Filenames: []string{`*.luau`}},
	{ClassName: `MCFunctionLexer`, Alias: `mcfunction`, Filenames: []string{`*.mcfunction`}},
	{ClassName: `MCSchemaLexer`, Alias: `mcschema`, Filenames: []string{`*.mcschema`}},
	{ClassName: `MIPSLexer`, Alias: `mips`, Filenames: []string{`*.mips`, `*.MIPS`}},
	{ClassName: `MOOCodeLexer`, Alias: `moocode`, Filenames: []string{`*.moo`}},
	{ClassName: `Macaulay2Lexer`, Alias: `macaulay2`, Filenames: []string{`*.m2`}},
	{ClassName: `MakefileLexer`, Alias: synAliasMake, Filenames: []string{`*.mak`, `*.mk`, `Makefile`, `makefile`, `Makefile.*`, `GNUmakefile`}},
	{ClassName: `MakoLexer`, Alias: `mako`, Filenames: []string{`*.mao`}},
	{ClassName: `MapleLexer`, Alias: `maple`, Filenames: []string{`*.mpl`, `*.mi`, `*.mm`}},
	{ClassName: `MaqlLexer`, Alias: `maql`, Filenames: []string{`*.maql`}},
	{ClassName: `MarkdownLexer`, Alias: synAliasMarkdown, Filenames: []string{`*.md`, `*.markdown`}},
	{ClassName: `MaskLexer`, Alias: `mask`, Filenames: []string{`*.mask`}},
	{ClassName: `MasonLexer`, Alias: `mason`, Filenames: []string{`*.m`, `*.mhtml`, `*.mc`, `*.mi`, `autohandler`, `dhandler`}},
	{ClassName: `MathematicaLexer`, Alias: synAliasMathematica, Filenames: []string{`*.nb`, `*.cdf`, `*.nbp`, `*.ma`, `*.wl`, `*.wls`}},
	{ClassName: `MatlabLexer`, Alias: `matlab`, Filenames: []string{`*.m`}},
	{ClassName: `MaximaLexer`, Alias: `maxima`, Filenames: []string{`*.mac`, `*.max`}},
	{ClassName: `MesonLexer`, Alias: `meson`, Filenames: []string{`meson.build`, `meson.options`, `meson_options.txt`}},
	{ClassName: `MiniScriptLexer`, Alias: `miniscript`, Filenames: []string{`*.ms`}},
	{ClassName: `ModelicaLexer`, Alias: `modelica`, Filenames: []string{`*.mo`}},
	{ClassName: `Modula2Lexer`, Alias: `modula2`, Filenames: []string{`*.def`, `*.mod`}},
	{ClassName: `MojoLexer`, Alias: `mojo`, Filenames: []string{`*.mojo`, `*.🔥`}},
	{ClassName: `MonkeyLexer`, Alias: `monkey`, Filenames: []string{`*.monkey`}},
	{ClassName: `MonteLexer`, Alias: `monte`, Filenames: []string{`*.mt`}},
	{ClassName: `MoonScriptLexer`, Alias: `moonscript`, Filenames: []string{`*.moon`}},
	{ClassName: `MoselLexer`, Alias: `mosel`, Filenames: []string{`*.mos`}},
	{ClassName: `MozPreprocCssLexer`, Alias: `css+mozpreproc`, Filenames: []string{`*.css.in`}},
	{ClassName: `MozPreprocJavascriptLexer`, Alias: `javascript+mozpreproc`, Filenames: []string{`*.js.in`}},
	{ClassName: `MozPreprocXulLexer`, Alias: `xul+mozpreproc`, Filenames: []string{`*.xul.in`}},
	{ClassName: `MqlLexer`, Alias: `mql`, Priority: 0.1, Filenames: []string{`*.mq4`, `*.mq5`, `*.mqh`}},
	{ClassName: `MscgenLexer`, Alias: `mscgen`, Filenames: []string{`*.msc`}},
	{ClassName: `MuPADLexer`, Alias: `mupad`, Filenames: []string{`*.mu`}},
	{ClassName: `MxmlLexer`, Alias: `mxml`, Filenames: []string{`*.mxml`}},
	{ClassName: `MyghtyLexer`, Alias: `myghty`, Filenames: []string{`*.myt`, `autodelegate`}},
	{ClassName: `NCLLexer`, Alias: `ncl`, Filenames: []string{`*.ncl`}},
	{ClassName: `NSISLexer`, Alias: synAliasNSIS, Filenames: []string{`*.nsi`, `*.nsh`}},
	{ClassName: `NasmLexer`, Alias: `nasm`, Priority: 1.0, Filenames: []string{`*.asm`, `*.ASM`, `*.nasm`}},
	{ClassName: `NasmObjdumpLexer`, Alias: `objdump-nasm`, Filenames: []string{`*.objdump-intel`}},
	{ClassName: `NemerleLexer`, Alias: `nemerle`, Filenames: []string{`*.n`}},
	{ClassName: `NesCLexer`, Alias: `nesc`, Priority: 0.1, Filenames: []string{`*.nc`}},
	{ClassName: `NestedTextLexer`, Alias: `nestedtext`, Filenames: []string{`*.nt`}},
	{ClassName: `NewLispLexer`, Alias: `newlisp`, Filenames: []string{`*.lsp`, `*.nl`, `*.kif`}},
	{ClassName: `NewspeakLexer`, Alias: `newspeak`, Filenames: []string{`*.ns2`}},
	{ClassName: `NginxConfLexer`, Alias: `nginx`, Filenames: []string{`nginx.conf`}},
	{ClassName: `NimrodLexer`, Alias: `nimrod`, Filenames: []string{`*.nim`, `*.nimrod`}},
	{ClassName: `NitLexer`, Alias: `nit`, Filenames: []string{`*.nit`}},
	{ClassName: `NixLexer`, Alias: `nixos`, Filenames: []string{`*.nix`}},
	{ClassName: `NuSMVLexer`, Alias: `nusmv`, Filenames: []string{`*.smv`}},
	{ClassName: `NumbaIRLexer`, Alias: `numba_ir`, Filenames: []string{`*.numba_ir`}},
	{ClassName: `ObjdumpLexer`, Alias: `objdump`, Filenames: []string{`*.objdump`}},
	{ClassName: `ObjectiveCLexer`, Alias: synAliasObjectiveC, Priority: 0.05, Filenames: []string{`*.m`, `*.h`}},
	{ClassName: `ObjectiveCppLexer`, Alias: synAliasObjectiveCPlusPlus, Priority: 0.05, Filenames: []string{`*.mm`, `*.hh`}},
	{ClassName: `ObjectiveJLexer`, Alias: synAliasObjectiveJ, Filenames: []string{`*.j`}},
	{ClassName: `OcamlLexer`, Alias: `ocaml`, Filenames: []string{`*.ml`, `*.mli`, `*.mll`, `*.mly`}},
	{ClassName: `OctaveLexer`, Alias: `octave`, Filenames: []string{`*.m`}},
	{ClassName: `OdinLexer`, Alias: `odin`, Filenames: []string{`*.odin`}},
	{ClassName: `OmgIdlLexer`, Alias: `omg-idl`, Priority: 0.1, Filenames: []string{`*.idl`, `*.pidl`}},
	{ClassName: `OocLexer`, Alias: `ooc`, Filenames: []string{`*.ooc`}},
	{ClassName: `OpaLexer`, Alias: `opa`, Filenames: []string{`*.opa`}},
	{ClassName: `OpenEdgeLexer`, Alias: synAliasOpenEdge, Filenames: []string{`*.p`, `*.cls`}},
	{ClassName: `OpenScadLexer`, Alias: `openscad`, Filenames: []string{`*.scad`}},
	{ClassName: `OrgLexer`, Alias: `org`, Filenames: []string{`*.org`}},
	{ClassName: `PacmanConfLexer`, Alias: `pacmanconf`, Filenames: []string{`pacman.conf`}},
	{ClassName: `PanLexer`, Alias: `pan`, Filenames: []string{`*.pan`}},
	{ClassName: `ParaSailLexer`, Alias: `parasail`, Filenames: []string{`*.psi`, `*.psl`}},
	{ClassName: `PawnLexer`, Alias: `pawn`, Filenames: []string{`*.p`, `*.pwn`, synGlobInc}},
	{ClassName: `PddlLexer`, Alias: `pddl`, Filenames: []string{`*.pddl`}},
	{ClassName: `PegLexer`, Alias: `peg`, Filenames: []string{`*.peg`}},
	{ClassName: `Perl6Lexer`, Alias: synAliasPerl6, Filenames: []string{`*.pl`, `*.pm`, `*.nqp`, `*.p6`, `*.6pl`, `*.p6l`, `*.pl6`, `*.6pm`, `*.p6m`, `*.pm6`, `*.t`, `*.raku`, `*.rakumod`, `*.rakutest`, `*.rakudoc`}},
	{ClassName: `PerlLexer`, Alias: synAliasPerl, Filenames: []string{`*.pl`, `*.pm`, `*.t`, `*.perl`}},
	{ClassName: `PhixLexer`, Alias: `phix`, Filenames: []string{`*.exw`}},
	{ClassName: `PhpLexer`, Alias: `php`, Filenames: []string{`*.php`, `*.php[345]`, synGlobInc}},
	{ClassName: `PigLexer`, Alias: `pig`, Filenames: []string{`*.pig`}},
	{ClassName: `PikeLexer`, Alias: `pike`, Priority: 0.1, Filenames: []string{`*.pike`, `*.pmod`}},
	{ClassName: `PkgConfigLexer`, Alias: `pkgconfig`, Filenames: []string{`*.pc`}},
	{ClassName: `PointlessLexer`, Alias: `pointless`, Filenames: []string{`*.ptls`}},
	{ClassName: `PonyLexer`, Alias: `pony`, Filenames: []string{`*.pony`}},
	{ClassName: `PortugolLexer`, Alias: `portugol`, Filenames: []string{`*.alg`, `*.portugol`}},
	{ClassName: `PostScriptLexer`, Alias: `postscript`, Filenames: []string{`*.ps`, `*.eps`}},
	{ClassName: `PostgresExplainLexer`, Alias: `postgres-explain`, Filenames: []string{`*.explain`}},
	{ClassName: `PovrayLexer`, Alias: `pov`, Filenames: []string{`*.pov`, synGlobInc}},
	{ClassName: `PowerShellLexer`, Alias: synAliasPowerShell, Filenames: []string{`*.ps1`, `*.psm1`}},
	{ClassName: `PraatLexer`, Alias: `praat`, Filenames: []string{`*.praat`, `*.proc`, `*.psc`}},
	{ClassName: `ProcfileLexer`, Alias: `procfile`, Filenames: []string{`Procfile`}},
	{ClassName: `PrologLexer`, Alias: `prolog`, Filenames: []string{`*.ecl`, `*.prolog`, `*.pro`, `*.pl`}},
	{ClassName: `PromQLLexer`, Alias: `promql`, Filenames: []string{`*.promql`}},
	{ClassName: `PromelaLexer`, Alias: `promela`, Priority: 0.1, Filenames: []string{`*.pml`, `*.prom`, `*.prm`, `*.promela`, `*.pr`, `*.pm`}},
	{ClassName: `PropertiesLexer`, Alias: `properties`, Filenames: []string{`*.properties`}},
	{ClassName: `ProtoBufLexer`, Alias: `protobuf`, Filenames: []string{`*.proto`}},
	{ClassName: `PrqlLexer`, Alias: `prql`, Filenames: []string{`*.prql`}},
	{ClassName: `PtxLexer`, Alias: `ptx`, Filenames: []string{`*.ptx`}},
	{ClassName: `PugLexer`, Alias: `pug`, Filenames: []string{`*.pug`, `*.jade`}},
	{ClassName: `PuppetLexer`, Alias: `puppet`, Filenames: []string{`*.pp`}},
	{ClassName: `PureScriptLexer`, Alias: `purescript`, Filenames: []string{`*.purs`}},
	{ClassName: `PyPyLogLexer`, Alias: `pypylog`, Filenames: []string{`*.pypylog`}},
	{ClassName: `Python2TracebackLexer`, Alias: `py2tb`, Filenames: []string{`*.py2tb`}},
	{ClassName: `PythonLexer`, Alias: synAliasPython, Filenames: []string{`*.py`, `*.pyw`, `*.pyi`, `*.jy`, `*.sage`, `*.sc`, `SConstruct`, `SConscript`, `*.bzl`, `BUCK`, `BUILD`, `BUILD.bazel`, `WORKSPACE`, `*.tac`, `*.pye`}},
	{ClassName: `PythonTracebackLexer`, Alias: `pytb`, Filenames: []string{`*.pytb`, `*.py3tb`}},
	{ClassName: `PythonUL4Lexer`, Alias: `py+ul4`, Filenames: []string{`*.pyul4`}},
	{ClassName: `QBasicLexer`, Alias: `qbasic`, Filenames: []string{`*.BAS`, `*.bas`}},
	{ClassName: `QLexer`, Alias: `q`, Filenames: []string{`*.q`}},
	{ClassName: `QVToLexer`, Alias: `qvto`, Filenames: []string{`*.qvto`}},
	{ClassName: `QlikLexer`, Alias: synAliasQlik, Filenames: []string{`*.qvs`, `*.qvw`}},
	{ClassName: `QmlLexer`, Alias: `qml`, Filenames: []string{`*.qml`, `*.qbs`}},
	{ClassName: `RConsoleLexer`, Alias: `rconsole`, Filenames: []string{`*.Rout`}},
	{ClassName: `RNCCompactLexer`, Alias: `rng-compact`, Filenames: []string{`*.rnc`}},
	{ClassName: `RPMSpecLexer`, Alias: `spec`, Filenames: []string{`*.spec`}},
	{ClassName: `RacketLexer`, Alias: `racket`, Filenames: []string{`*.rkt`, `*.rktd`, `*.rktl`}},
	{ClassName: `RagelCLexer`, Alias: `ragel-c`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelCppLexer`, Alias: `ragel-cpp`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelDLexer`, Alias: `ragel-d`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelEmbeddedLexer`, Alias: `ragel-em`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelJavaLexer`, Alias: `ragel-java`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelObjectiveCLexer`, Alias: `ragel-objc`, Filenames: []string{synGlobRL}},
	{ClassName: `RagelRubyLexer`, Alias: `ragel-ruby`, Filenames: []string{synGlobRL}},
	{ClassName: `RdLexer`, Alias: `rd`, Filenames: []string{`*.Rd`}},
	{ClassName: `ReasonLexer`, Alias: `reasonml`, Filenames: []string{`*.re`, `*.rei`}},
	{ClassName: `RebolLexer`, Alias: `rebol`, Filenames: []string{`*.r`, `*.r3`, `*.reb`}},
	{ClassName: `RedLexer`, Alias: `red`, Filenames: []string{`*.red`, `*.reds`}},
	{ClassName: `RedcodeLexer`, Alias: `redcode`, Filenames: []string{`*.cw`}},
	{ClassName: `RegeditLexer`, Alias: `registry`, Filenames: []string{`*.reg`}},
	{ClassName: `RegoLexer`, Alias: `rego`, Filenames: []string{`*.rego`}},
	{ClassName: `RellLexer`, Alias: `rell`, Filenames: []string{`*.rell`}},
	{ClassName: `RexxLexer`, Alias: `rexx`, Filenames: []string{`*.rexx`, `*.rex`, `*.rx`, `*.arexx`}},
	{ClassName: `RhtmlLexer`, Alias: synAliasRHTML, Filenames: []string{`*.rhtml`}, AliasFilenames: []string{synGlobHTML, synGlobHTM, synGlobXHTML}},
	{ClassName: `RideLexer`, Alias: `ride`, Filenames: []string{`*.ride`}},
	{ClassName: `RitaLexer`, Alias: `rita`, Filenames: []string{`*.rita`}},
	{ClassName: `RoboconfGraphLexer`, Alias: `roboconf-graph`, Filenames: []string{`*.graph`}},
	{ClassName: `RoboconfInstancesLexer`, Alias: `roboconf-instances`, Filenames: []string{`*.instances`}},
	{ClassName: `RobotFrameworkLexer`, Alias: `robotframework`, Filenames: []string{`*.robot`, `*.resource`}},
	{ClassName: `RocqLexer`, Alias: `coq`, Filenames: []string{`*.v`}},
	{ClassName: `RqlLexer`, Alias: `rql`, Filenames: []string{`*.rql`}},
	{ClassName: `RslLexer`, Alias: `rsl`, Filenames: []string{`*.rsl`}},
	{ClassName: `RstLexer`, Alias: synAliasReStructuredText, Filenames: []string{`*.rst`, `*.rest`}},
	{ClassName: `RtsLexer`, Alias: `trafficscript`, Filenames: []string{`*.rts`}},
	{ClassName: `RubyLexer`, Alias: synAliasRuby, Filenames: []string{`*.rb`, `*.rbw`, `Rakefile`, `*.rake`, `*.gemspec`, `*.rbx`, `*.duby`, `Gemfile`, `Vagrantfile`}},
	{ClassName: `RustLexer`, Alias: synAliasRust, Filenames: []string{`*.rs`, `*.rs.in`}},
	{ClassName: `SASLexer`, Alias: `sas`, Filenames: []string{`*.SAS`, `*.sas`}},
	{ClassName: `SLexer`, Alias: synAliasSPlus, Filenames: []string{`*.S`, `*.R`, `.Rhistory`, `.Rprofile`, `.Renviron`}},
	{ClassName: `SMLLexer`, Alias: `sml`, Filenames: []string{`*.sml`, `*.sig`, `*.fun`}},
	{ClassName: `SNBTLexer`, Alias: `snbt`, Filenames: []string{`*.snbt`}},
	{ClassName: `SarlLexer`, Alias: `sarl`, Filenames: []string{`*.sarl`}},
	{ClassName: `SassLexer`, Alias: `sass`, Filenames: []string{`*.sass`}},
	{ClassName: `SaviLexer`, Alias: `savi`, Filenames: []string{`*.savi`}},
	{ClassName: `ScalaLexer`, Alias: `scala`, Filenames: []string{`*.scala`}},
	{ClassName: `ScamlLexer`, Alias: `scaml`, Filenames: []string{`*.scaml`}},
	{ClassName: `ScdocLexer`, Alias: `scdoc`, Filenames: []string{`*.scd`, `*.scdoc`}},
	{ClassName: `SchemeLexer`, Alias: `scheme`, Filenames: []string{`*.scm`, `*.ss`}},
	{ClassName: `ScilabLexer`, Alias: `scilab`, Filenames: []string{`*.sci`, `*.sce`, `*.tst`}},
	{ClassName: `ScssLexer`, Alias: `scss`, Filenames: []string{`*.scss`}},
	{ClassName: `SedLexer`, Alias: `sed`, Filenames: []string{`*.sed`, `*.[gs]sed`}},
	{ClassName: `ShExCLexer`, Alias: `shexc`, Filenames: []string{`*.shex`}},
	{ClassName: `ShenLexer`, Alias: `shen`, Filenames: []string{`*.shen`}},
	{ClassName: `SieveLexer`, Alias: `sieve`, Filenames: []string{`*.siv`, `*.sieve`}},
	{ClassName: `SilverLexer`, Alias: `silver`, Filenames: []string{`*.sil`, `*.vpr`}},
	{ClassName: `SingularityLexer`, Alias: `singularity`, Filenames: []string{`*.def`, `Singularity`}},
	{ClassName: `SlashLexer`, Alias: `slash`, Filenames: []string{`*.sla`}},
	{ClassName: `SlimLexer`, Alias: `slim`, Filenames: []string{`*.slim`}},
	{ClassName: `SlurmBashLexer`, Alias: `slurm`, Filenames: []string{`*.sl`}},
	{ClassName: `SmaliLexer`, Alias: `smali`, Filenames: []string{`*.smali`}},
	{ClassName: `SmalltalkLexer`, Alias: synAliasSmallTalk, Filenames: []string{`*.st`}},
	{ClassName: `SmartGameFormatLexer`, Alias: `sgf`, Filenames: []string{`*.sgf`}},
	{ClassName: `SmartyLexer`, Alias: `smarty`, Filenames: []string{synGlobTPL}},
	{ClassName: `SmithyLexer`, Alias: `smithy`, Filenames: []string{`*.smithy`}},
	{ClassName: `SnobolLexer`, Alias: `snobol`, Filenames: []string{`*.snobol`}},
	{ClassName: `SnowballLexer`, Alias: `snowball`, Filenames: []string{`*.sbl`}},
	{ClassName: `SolidityLexer`, Alias: `solidity`, Filenames: []string{`*.sol`}},
	{ClassName: `SoongLexer`, Alias: synAliasAndroidBP, Filenames: []string{`Android.bp`}},
	{ClassName: `SophiaLexer`, Alias: `sophia`, Filenames: []string{`*.aes`}},
	{ClassName: `SourcePawnLexer`, Alias: `sp`, Filenames: []string{`*.sp`}},
	{ClassName: `SourcesListLexer`, Alias: synAliasDebSources, Filenames: []string{`sources.list`}},
	{ClassName: `SparqlLexer`, Alias: `sparql`, Filenames: []string{`*.rq`, `*.sparql`}},
	{ClassName: `SpiceLexer`, Alias: `spice`, Filenames: []string{`*.spice`}},
	{ClassName: `SqlJinjaLexer`, Alias: `sql+jinja`, Filenames: []string{`*.sql`, `*.sql.j2`, `*.sql.jinja2`}},
	{ClassName: `SqlLexer`, Alias: `sql`, Filenames: []string{`*.sql`}},
	{ClassName: `SqliteConsoleLexer`, Alias: `sqlite3`, Filenames: []string{`*.sqlite3-console`}},
	{ClassName: `SquidConfLexer`, Alias: synAliasSquidConf, Filenames: []string{`squid.conf`}},
	{ClassName: `SrcinfoLexer`, Alias: `srcinfo`, Filenames: []string{`.SRCINFO`}},
	{ClassName: `SspLexer`, Alias: `ssp`, Filenames: []string{`*.ssp`}},
	{ClassName: `StanLexer`, Alias: `stan`, Filenames: []string{`*.stan`}},
	{ClassName: `StataLexer`, Alias: `stata`, Filenames: []string{`*.do`, `*.ado`}},
	{ClassName: `SuperColliderLexer`, Alias: `supercollider`, Filenames: []string{`*.sc`, `*.scd`}},
	{ClassName: `SwiftLexer`, Alias: `swift`, Filenames: []string{`*.swift`}},
	{ClassName: `SwigLexer`, Alias: `swig`, Priority: 0.04, Filenames: []string{`*.swg`, `*.i`}},
	{ClassName: `SystemVerilogLexer`, Alias: `systemverilog`, Filenames: []string{`*.sv`, `*.svh`}},
	{ClassName: `SystemdLexer`, Alias: `systemd`, Filenames: []string{`*.service`, `*.socket`, `*.device`, `*.mount`, `*.automount`, `*.swap`, `*.target`, `*.path`, `*.timer`, `*.slice`, `*.scope`}},
	{ClassName: `TAPLexer`, Alias: `tap`, Filenames: []string{`*.tap`}},
	{ClassName: `TNTLexer`, Alias: `tnt`, Filenames: []string{`*.tnt`}},
	{ClassName: `TOMLLexer`, Alias: synAliasTOML, Filenames: []string{`*.toml`, `Pipfile`, `poetry.lock`}},
	{ClassName: `TableGenLexer`, Alias: `tablegen`, Filenames: []string{`*.td`}},
	{ClassName: `TactLexer`, Alias: `tact`, Filenames: []string{`*.tact`}},
	{ClassName: `Tads3Lexer`, Alias: `tads3`, Filenames: []string{`*.t`}},
	{ClassName: `TalLexer`, Alias: `tal`, Filenames: []string{`*.tal`}},
	{ClassName: `TasmLexer`, Alias: `tasm`, Filenames: []string{`*.asm`, `*.ASM`, `*.tasm`}},
	{ClassName: `TclLexer`, Alias: `tcl`, Filenames: []string{`*.tcl`, `*.rvt`}},
	{ClassName: `TcshLexer`, Alias: `tcsh`, Filenames: []string{`*.tcsh`, `*.csh`}},
	{ClassName: `TeaTemplateLexer`, Alias: `tea`, Filenames: []string{`*.tea`}},
	{ClassName: `TealLexer`, Alias: `teal`, Filenames: []string{`*.teal`}},
	{ClassName: `TeraTermLexer`, Alias: synAliasTeraTermMacro, Filenames: []string{`*.ttl`}},
	{ClassName: `TermcapLexer`, Alias: `termcap`, Filenames: []string{`termcap`, `termcap.src`}},
	{ClassName: `TerminfoLexer`, Alias: `terminfo`, Filenames: []string{`terminfo`, `terminfo.src`}},
	{ClassName: `TerraformLexer`, Alias: synAliasTerraform, Filenames: []string{`*.tf`, `*.hcl`}},
	{ClassName: `TexLexer`, Alias: `tex`, Filenames: []string{`*.tex`, `*.aux`, `*.toc`}},
	{ClassName: `TextLexer`, Alias: synAliasText, Priority: 0.01, Filenames: []string{`*.txt`}},
	{ClassName: `ThingsDBLexer`, Alias: `ti`, Filenames: []string{`*.ti`}},
	{ClassName: `ThriftLexer`, Alias: `thrift`, Filenames: []string{`*.thrift`}},
	{ClassName: `TiddlyWiki5Lexer`, Alias: `tid`, Filenames: []string{`*.tid`}},
	{ClassName: `TlbLexer`, Alias: `tlb`, Filenames: []string{`*.tlb`}},
	{ClassName: `TodotxtLexer`, Alias: `todotxt`, Filenames: []string{`todo.txt`, `*.todotxt`}},
	{ClassName: `TransactSqlLexer`, Alias: synAliasTSQL, Filenames: []string{`*.sql`}},
	{ClassName: `TreetopLexer`, Alias: `treetop`, Filenames: []string{`*.treetop`, `*.tt`}},
	{ClassName: `TsxLexer`, Alias: `tsx`, Priority: 0.5, Filenames: []string{`*.tsx`}},
	{ClassName: `TurtleLexer`, Alias: `turtle`, Filenames: []string{`*.ttl`}},
	{ClassName: `TwigHtmlLexer`, Alias: `html+twig`, Filenames: []string{`*.twig`}},
	{ClassName: `TypeScriptLexer`, Alias: synAliasTypeScript, Priority: 0.5, Filenames: []string{`*.ts`}},
	{ClassName: `TypoScriptLexer`, Alias: `typoscript`, Filenames: []string{`*.typoscript`}},
	{ClassName: `TypstLexer`, Alias: `typst`, Filenames: []string{`*.typ`}},
	{ClassName: `UL4Lexer`, Alias: `ul4`, Filenames: []string{`*.ul4`}},
	{ClassName: `UcodeLexer`, Alias: `ucode`, Filenames: []string{`*.u`, `*.u1`, `*.u2`}},
	{ClassName: `UniconLexer`, Alias: `unicon`, Filenames: []string{`*.icn`}},
	{ClassName: `UrbiscriptLexer`, Alias: `urbiscript`, Filenames: []string{`*.u`}},
	{ClassName: `UsdLexer`, Alias: `usd`, Filenames: []string{`*.usd`, `*.usda`}},
	{ClassName: `VBScriptLexer`, Alias: `vbscript`, Filenames: []string{`*.vbs`, `*.VBS`}},
	{ClassName: `VCLLexer`, Alias: `vcl`, Filenames: []string{`*.vcl`}},
	{ClassName: `VGLLexer`, Alias: `vgl`, Filenames: []string{`*.rpf`}},
	{ClassName: `ValaLexer`, Alias: `vala`, Filenames: []string{`*.vala`, `*.vapi`}},
	{ClassName: `VbNetAspxLexer`, Alias: `aspx-vb`, Filenames: []string{`*.aspx`, `*.asax`, `*.ascx`, `*.ashx`, `*.asmx`, `*.axd`}},
	{ClassName: `VbNetLexer`, Alias: synAliasVBNet, Filenames: []string{`*.vb`, `*.bas`}},
	{ClassName: `VelocityHtmlLexer`, Alias: `html+velocity`, AliasFilenames: []string{synGlobHTML, `*.fhtml`}},
	{ClassName: `VelocityLexer`, Alias: `velocity`, Filenames: []string{`*.vm`, `*.fhtml`}},
	{ClassName: `VelocityXmlLexer`, Alias: `xml+velocity`, AliasFilenames: []string{synGlobXML, `*.vm`}},
	{ClassName: `VerifpalLexer`, Alias: `verifpal`, Filenames: []string{`*.vp`}},
	{ClassName: `VerilogLexer`, Alias: `verilog`, Filenames: []string{`*.v`}},
	{ClassName: `VhdlLexer`, Alias: `vhdl`, Filenames: []string{`*.vhdl`, `*.vhd`}},
	{ClassName: `VimLexer`, Alias: `vim`, Filenames: []string{`*.vim`, `.vimrc`, `.exrc`, `.gvimrc`, `_vimrc`, `_exrc`, `_gvimrc`, `vimrc`, `gvimrc`}},
	{ClassName: `VisualPrologGrammarLexer`, Alias: `visualprologgrammar`, Filenames: []string{`*.vipgrm`}},
	{ClassName: `VisualPrologLexer`, Alias: `visualprolog`, Filenames: []string{`*.pro`, `*.cl`, `*.i`, `*.pack`, `*.ph`}},
	{ClassName: `VueLexer`, Alias: `vue`, Filenames: []string{`*.vue`}},
	{ClassName: `VyperLexer`, Alias: `vyper`, Filenames: []string{`*.vy`}},
	{ClassName: `WDiffLexer`, Alias: `wdiff`, Filenames: []string{`*.wdiff`}},
	{ClassName: `WatLexer`, Alias: `wast`, Filenames: []string{`*.wat`, `*.wast`}},
	{ClassName: `WebIDLLexer`, Alias: `webidl`, Filenames: []string{`*.webidl`}},
	{ClassName: `WgslLexer`, Alias: `wgsl`, Filenames: []string{`*.wgsl`}},
	{ClassName: `WhileyLexer`, Alias: `whiley`, Filenames: []string{`*.whiley`}},
	{ClassName: `WoWTocLexer`, Alias: `wowtoc`, Filenames: []string{`*.toc`}},
	{ClassName: `WrenLexer`, Alias: `wren`, Filenames: []string{`*.wren`}},
	{ClassName: `X10Lexer`, Alias: `x10`, Filenames: []string{`*.x10`}},
	{ClassName: `XMLUL4Lexer`, Alias: `xml+ul4`, Filenames: []string{`*.xmlul4`}},
	{ClassName: `XQueryLexer`, Alias: synAliasXQuery, Filenames: []string{`*.xqy`, `*.xquery`, `*.xq`, `*.xql`, `*.xqm`}},
	{ClassName: `XmlDjangoLexer`, Alias: synAliasXMLDjango, Filenames: []string{`*.xml.j2`, `*.xml.jinja2`}, AliasFilenames: []string{synGlobXML}},
	{ClassName: `XmlErbLexer`, Alias: synAliasXMLRuby, AliasFilenames: []string{synGlobXML}},
	{ClassName: `XmlLexer`, Alias: `xml`, Filenames: []string{synGlobXML, `*.xsl`, `*.rss`, synGlobXSLT, `*.xsd`, `*.wsdl`, `*.wsf`, `*.xbrl`, `*.pom`, `*.svg`}},
	{ClassName: `XmlPhpLexer`, Alias: `xml+php`, AliasFilenames: []string{synGlobXML, `*.php`, `*.php[345]`}},
	{ClassName: `XmlSmartyLexer`, Alias: `xml+smarty`, AliasFilenames: []string{synGlobXML, synGlobTPL}},
	{ClassName: `XorgLexer`, Alias: `xorg.conf`, Filenames: []string{`xorg.conf`}},
	{ClassName: `XppLexer`, Alias: `xpp`, Filenames: []string{`*.xpp`}},
	{ClassName: `XsltLexer`, Alias: `xslt`, Filenames: []string{`*.xsl`, synGlobXSLT, `*.xpl`}},
	{ClassName: `XtendLexer`, Alias: `xtend`, Filenames: []string{`*.xtend`}},
	{ClassName: `XtlangLexer`, Alias: `extempore`, Filenames: []string{`*.xtm`}},
	{ClassName: `YamlJinjaLexer`, Alias: synAliasYAMLJinja, Filenames: []string{`*.sls`, `*.yaml.j2`, `*.yml.j2`, `*.yaml.jinja2`, `*.yml.jinja2`}},
	{ClassName: `YamlLexer`, Alias: `yaml`, Filenames: []string{`*.yaml`, `*.yml`}},
	{ClassName: `YangLexer`, Alias: `yang`, Filenames: []string{`*.yang`}},
	{ClassName: `YaraLexer`, Alias: `yara`, Filenames: []string{`*.yar`}},
	{ClassName: `ZeekLexer`, Alias: `zeek`, Filenames: []string{`*.zeek`, `*.bro`}},
	{ClassName: `ZephirLexer`, Alias: `zephir`, Filenames: []string{`*.zep`}},
	{ClassName: `ZigLexer`, Alias: `zig`, Filenames: []string{`*.zig`}},
	{ClassName: `apdlexer`, Alias: `ansys`, Filenames: []string{`*.ans`}},
}

//nolint:gosec // G101 false positive: Pygments lexer alias table, not credentials.
var syntaxGuessAliases = map[string]string{
	`abap`:                     `abap`,
	`abl`:                      synAliasOpenEdge,
	`abnf`:                     `abnf`,
	`aconf`:                    synAliasApacheConf,
	`actionscript`:             `actionscript`,
	`actionscript3`:            `actionscript3`,
	`ada`:                      `ada`,
	`ada2005`:                  `ada`,
	`ada95`:                    `ada`,
	`adl`:                      `adl`,
	`agda`:                     `agda`,
	`aheui`:                    `aheui`,
	`ahk`:                      `autohotkey`,
	`alloy`:                    `alloy`,
	synAliasAmbientTalk:        synAliasAmbientTalk,
	`ambienttalk/2`:            synAliasAmbientTalk,
	`amdgpu`:                   `amdgpu`,
	`ampl`:                     `ampl`,
	synAliasAndroidBP:          synAliasAndroidBP,
	`ansys`:                    `ansys`,
	`antlr`:                    `antlr`,
	`antlr-actionscript`:       `antlr-actionscript`,
	`antlr-as`:                 `antlr-actionscript`,
	`antlr-c#`:                 `antlr-csharp`,
	`antlr-cpp`:                `antlr-cpp`,
	`antlr-csharp`:             `antlr-csharp`,
	`antlr-java`:               `antlr-java`,
	`antlr-objc`:               `antlr-objc`,
	`antlr-perl`:               `antlr-perl`,
	`antlr-python`:             `antlr-python`,
	`antlr-rb`:                 `antlr-ruby`,
	`antlr-ruby`:               `antlr-ruby`,
	`apache`:                   synAliasApacheConf,
	synAliasApacheConf:         synAliasApacheConf,
	`apdl`:                     `ansys`,
	`apl`:                      `apl`,
	`applescript`:              `applescript`,
	`arduino`:                  `arduino`,
	`arexx`:                    `rexx`,
	`arrow`:                    `arrow`,
	`art`:                      `arturo`,
	`arturo`:                   `arturo`,
	`as`:                       `actionscript`,
	`as3`:                      `actionscript3`,
	`asc`:                      `asc`,
	`asm`:                      `gas`,
	`asn1`:                     `asn1`,
	`aspectj`:                  `aspectj`,
	`aspx-cs`:                  `aspx-cs`,
	`aspx-vb`:                  `aspx-vb`,
	`asy`:                      `asymptote`,
	`asymptote`:                `asymptote`,
	`at`:                       synAliasAmbientTalk,
	`augeas`:                   `augeas`,
	`autohotkey`:               `autohotkey`,
	`autoit`:                   `autoit`,
	`awk`:                      `awk`,
	`b3d`:                      synAliasBlitzBasic,
	`bare`:                     `bare`,
	`basemake`:                 `basemake`,
	synAliasBash:               synAliasBash,
	`basic`:                    `qbasic`,
	`bat`:                      synAliasBatch,
	synAliasBatch:              synAliasBatch,
	`bazel`:                    synAliasPython,
	`bbcbasic`:                 `bbcbasic`,
	`bbcode`:                   `bbcode`,
	`bc`:                       `bc`,
	`bdd`:                      `bdd`,
	`be`:                       `berry`,
	`befunge`:                  `befunge`,
	`berry`:                    `berry`,
	`bf`:                       `brainfuck`,
	`bib`:                      `bibtex`,
	`bibtex`:                   `bibtex`,
	`bitbake`:                  `bitbake`,
	synAliasBlitzBasic:         synAliasBlitzBasic,
	`blitzmax`:                 `blitzmax`,
	`blueprint`:                `blueprint`,
	`bmax`:                     `blitzmax`,
	`bnf`:                      `bnf`,
	`boa`:                      `boa`,
	`boo`:                      `boo`,
	`boogie`:                   `boogie`,
	`bp`:                       synAliasAndroidBP,
	`bplus`:                    synAliasBlitzBasic,
	`bqn`:                      `bqn`,
	`brainfuck`:                `brainfuck`,
	`bro`:                      `zeek`,
	`bsdmake`:                  synAliasMake,
	`bst`:                      `bst`,
	`bst-pybtex`:               `bst`,
	synAliasBugs:               synAliasBugs,
	`c`:                        `c`,
	`c#`:                       synAliasCSharp,
	`c++`:                      `cpp`,
	`c++-objdumb`:              synAliasCPPObjdump,
	`c-objdump`:                `c-objdump`,
	`ca65`:                     `ca65`,
	`caddy`:                    `caddyfile`,
	`caddyfile`:                `caddyfile`,
	`cadl`:                     `cadl`,
	`camkes`:                   `camkes`,
	`capdl`:                    `capdl`,
	`capnp`:                    `capnp`,
	`carbon`:                   `carbon`,
	`cbmbas`:                   `cbmbas`,
	`cddl`:                     `cddl`,
	`cel`:                      `cel`,
	`ceylon`:                   `ceylon`,
	`cf3`:                      `cfengine3`,
	`cfc`:                      `cfc`,
	`cfengine3`:                `cfengine3`,
	`cfg`:                      `ini`,
	`cfm`:                      `cfm`,
	`cfs`:                      `cfs`,
	`chai`:                     `chaiscript`,
	`chaiscript`:               `chaiscript`,
	`chapel`:                   `chapel`,
	`charmci`:                  `charmci`,
	`cheetah`:                  `cheetah`,
	`chpl`:                     `chapel`,
	`cirru`:                    `cirru`,
	`cl`:                       synAliasCommonLisp,
	`clay`:                     `clay`,
	`clean`:                    `clean`,
	`clipper`:                  synAliasFoxPro,
	`clj`:                      `clojure`,
	`cljs`:                     `clojurescript`,
	`clojure`:                  `clojure`,
	`clojurescript`:            `clojurescript`,
	`cmake`:                    `cmake`,
	`cobol`:                    `cobol`,
	`cobolfree`:                `cobolfree`,
	`codeql`:                   `codeql`,
	`coffee`:                   synAliasCoffeeScript,
	`coffee-script`:            synAliasCoffeeScript,
	synAliasCoffeeScript:       synAliasCoffeeScript,
	`comal`:                    `comal`,
	`comal80`:                  `comal`,
	synAliasCommonLisp:         synAliasCommonLisp,
	`componentpascal`:          `componentpascal`,
	`console`:                  `console`,
	`control`:                  `debcontrol`,
	`coq`:                      `coq`,
	`cp`:                       `componentpascal`,
	`cplint`:                   `cplint`,
	`cpp`:                      `cpp`,
	synAliasCPPObjdump:         synAliasCPPObjdump,
	`cpsa`:                     `cpsa`,
	`cr`:                       `cr`,
	`crmsh`:                    `crmsh`,
	`croc`:                     `croc`,
	`cry`:                      `cryptol`,
	`cryptol`:                  `cryptol`,
	`crystal`:                  `cr`,
	`cs`:                       synAliasCSharp,
	`csh`:                      `tcsh`,
	synAliasCSharp:             synAliasCSharp,
	`csound`:                   `csound`,
	`csound-csd`:               `csound-document`,
	`csound-document`:          `csound-document`,
	`csound-orc`:               `csound`,
	`csound-sco`:               `csound-score`,
	`csound-score`:             `csound-score`,
	`css`:                      `css`,
	synAliasCSSDjango:          synAliasCSSDjango,
	`css+erb`:                  synAliasCSSRuby,
	`css+genshi`:               synAliasCSSGenshiText,
	synAliasCSSGenshiText:      synAliasCSSGenshiText,
	`css+jinja`:                synAliasCSSDjango,
	`css+lasso`:                `css+lasso`,
	`css+mako`:                 `css+mako`,
	`css+mozpreproc`:           `css+mozpreproc`,
	`css+myghty`:               `css+myghty`,
	`css+php`:                  `css+php`,
	synAliasCSSRuby:            synAliasCSSRuby,
	`css+smarty`:               `css+smarty`,
	`css+ul4`:                  `css+ul4`,
	`cu`:                       `cuda`,
	`cucumber`:                 `gherkin`,
	`cuda`:                     `cuda`,
	`cxx-objdump`:              synAliasCPPObjdump,
	`cypher`:                   `cypher`,
	synAliasCython:             synAliasCython,
	`d`:                        `d`,
	`d-objdump`:                `d-objdump`,
	`dart`:                     `dart`,
	`dasm16`:                   `dasm16`,
	`dax`:                      `dax`,
	`debcontrol`:               `debcontrol`,
	`debian.sources`:           `debian.sources`,
	synAliasDebSources:         synAliasDebSources,
	synAliasDelphi:             synAliasDelphi,
	`desktop`:                  `desktop`,
	`devicetree`:               `devicetree`,
	`dg`:                       `dg`,
	synAliasDiff:               synAliasDiff,
	`django`:                   `django`,
	`dmesg`:                    `kmsg`,
	`do`:                       `stata`,
	synAliasDocker:             synAliasDocker,
	`dockerfile`:               synAliasDocker,
	`dosbatch`:                 synAliasBatch,
	`doscon`:                   `doscon`,
	`dosini`:                   `ini`,
	`dot`:                      `graphviz`,
	`dpatch`:                   `dpatch`,
	`dtd`:                      `dtd`,
	`dts`:                      `devicetree`,
	`duby`:                     synAliasRuby,
	synAliasDuel:               synAliasDuel,
	`dylan`:                    `dylan`,
	`dylan-console`:            `dylan-console`,
	`dylan-lid`:                `dylan-lid`,
	`dylan-repl`:               `dylan-console`,
	synAliasEarlGrey:           synAliasEarlGrey,
	`earlgrey`:                 synAliasEarlGrey,
	`easytrieve`:               `easytrieve`,
	`ebnf`:                     `ebnf`,
	`ec`:                       `ec`,
	`ecl`:                      `ecl`,
	`eg`:                       synAliasEarlGrey,
	`eiffel`:                   `eiffel`,
	`elisp`:                    synAliasEmacsLisp,
	synAliasElixir:             synAliasElixir,
	`elm`:                      `elm`,
	`elpi`:                     `elpi`,
	`emacs`:                    synAliasEmacsLisp,
	synAliasEmacsLisp:          synAliasEmacsLisp,
	`email`:                    `email`,
	`eml`:                      `email`,
	`erb`:                      `erb`,
	`erl`:                      `erl`,
	`erlang`:                   `erlang`,
	`evoque`:                   `evoque`,
	`ex`:                       synAliasElixir,
	`execline`:                 `execline`,
	`exs`:                      synAliasElixir,
	`extempore`:                `extempore`,
	`ezhil`:                    `ezhil`,
	`f#`:                       `fsharp`,
	`f90`:                      `fortran`,
	`factor`:                   `factor`,
	`fan`:                      `fan`,
	`fancy`:                    `fancy`,
	`fc`:                       `func`,
	`felix`:                    `felix`,
	`fennel`:                   `fennel`,
	`fif`:                      `fift`,
	`fift`:                     `fift`,
	`fish`:                     `fish`,
	`fishshell`:                `fish`,
	`flatline`:                 `flatline`,
	`flo`:                      `floscript`,
	`floscript`:                `floscript`,
	`flx`:                      `felix`,
	`fnl`:                      `fennel`,
	`forth`:                    `forth`,
	`fortran`:                  `fortran`,
	`fortranfixed`:             `fortranfixed`,
	synAliasFoxPro:             synAliasFoxPro,
	`freefem`:                  `freefem`,
	`fsharp`:                   `fsharp`,
	`fstar`:                    `fstar`,
	`func`:                     `func`,
	`futhark`:                  `futhark`,
	`fy`:                       `fancy`,
	`gap`:                      `gap`,
	`gap-console`:              `gap-console`,
	`gap-repl`:                 `gap-console`,
	`gas`:                      `gas`,
	`gawk`:                     `awk`,
	`gcode`:                    `gcode`,
	`gd`:                       `gdscript`,
	`gdscript`:                 `gdscript`,
	synAliasGenshi:             synAliasGenshi,
	`genshitext`:               `genshitext`,
	`gherkin`:                  `gherkin`,
	`gleam`:                    `gleam`,
	`glsl`:                     `glsl`,
	`gnuplot`:                  `gnuplot`,
	`go`:                       `go`,
	`golang`:                   `go`,
	`golo`:                     `golo`,
	`gooddata-cl`:              `gooddata-cl`,
	`googlesql`:                `googlesql`,
	`gosu`:                     `gosu`,
	`graphql`:                  `graphql`,
	`graphviz`:                 `graphviz`,
	synAliasGroff:              synAliasGroff,
	`groovy`:                   `groovy`,
	`gsed`:                     `sed`,
	`gsql`:                     `gsql`,
	`gst`:                      `gst`,
	`haml`:                     `haml`,
	`handlebars`:               `handlebars`,
	`hare`:                     `hare`,
	`haskell`:                  `haskell`,
	synAliasHaxe:               synAliasHaxe,
	`haxeml`:                   `haxeml`,
	`hcl`:                      synAliasTerraform,
	`hexdump`:                  `hexdump`,
	`hlsl`:                     `hlsl`,
	`hs`:                       `haskell`,
	`hsa`:                      `hsail`,
	`hsail`:                    `hsail`,
	`hspec`:                    `hspec`,
	synAliasHTML:               synAliasHTML,
	`html+cheetah`:             `html+cheetah`,
	synAliasHTMLDjango:         synAliasHTMLDjango,
	`html+erb`:                 synAliasRHTML,
	`html+evoque`:              `html+evoque`,
	synAliasHTMLGenshi:         synAliasHTMLGenshi,
	`html+handlebars`:          `html+handlebars`,
	`html+jinja`:               synAliasHTMLDjango,
	`html+kid`:                 synAliasHTMLGenshi,
	`html+lasso`:               `html+lasso`,
	`html+mako`:                `html+mako`,
	`html+myghty`:              `html+myghty`,
	`html+ng2`:                 `html+ng2`,
	`html+php`:                 `html+php`,
	`html+ruby`:                synAliasRHTML,
	`html+smarty`:              `html+smarty`,
	`html+spitfire`:            `html+cheetah`,
	`html+twig`:                `html+twig`,
	`html+ul4`:                 `html+ul4`,
	`html+velocity`:            `html+velocity`,
	`htmlcheetah`:              `html+cheetah`,
	`htmldjango`:               synAliasHTMLDjango,
	`http`:                     `http`,
	`hx`:                       synAliasHaxe,
	`hxml`:                     `haxeml`,
	`hxsl`:                     synAliasHaxe,
	`hy`:                       `hylang`,
	`hybris`:                   `hybris`,
	`hylang`:                   `hylang`,
	`i6`:                       `inform6`,
	`i6t`:                      `i6t`,
	`i7`:                       `inform7`,
	`icon`:                     `icon`,
	`idl`:                      `idl`,
	`idl4`:                     `camkes`,
	`idr`:                      `idris`,
	`idris`:                    `idris`,
	`iex`:                      `iex`,
	synAliasIgor:               synAliasIgor,
	`igorpro`:                  synAliasIgor,
	`ik`:                       `ioke`,
	`inform6`:                  `inform6`,
	`inform7`:                  `inform7`,
	`ini`:                      `ini`,
	`io`:                       `io`,
	`ioke`:                     `ioke`,
	`irb`:                      `rbcon`,
	`irc`:                      `irc`,
	`isabelle`:                 `isabelle`,
	`j`:                        `j`,
	`jade`:                     `pug`,
	`jags`:                     `jags`,
	`janet`:                    `janet`,
	`jasmin`:                   `jasmin`,
	`jasminxt`:                 `jasmin`,
	synAliasJava:               synAliasJava,
	synAliasJavaScript:         synAliasJavaScript,
	synAliasJavaScriptCheetah:  synAliasJavaScriptCheetah,
	synAliasJavaScriptDjango:   synAliasJavaScriptDjango,
	`javascript+erb`:           synAliasJavaScriptRuby,
	`javascript+genshi`:        synAliasJSGenshiText,
	`javascript+genshitext`:    synAliasJSGenshiText,
	`javascript+jinja`:         synAliasJavaScriptDjango,
	synAliasJavaScriptLasso:    synAliasJavaScriptLasso,
	`javascript+mako`:          `javascript+mako`,
	`javascript+mozpreproc`:    `javascript+mozpreproc`,
	`javascript+myghty`:        `javascript+myghty`,
	synAliasJavaScriptPHP:      synAliasJavaScriptPHP,
	synAliasJavaScriptRuby:     synAliasJavaScriptRuby,
	synAliasJavaScriptSmarty:   synAliasJavaScriptSmarty,
	`javascript+spitfire`:      synAliasJavaScriptCheetah,
	`jbst`:                     synAliasDuel,
	`jcl`:                      `jcl`,
	`jinja`:                    `django`,
	`jl`:                       `julia`,
	`jlcon`:                    `jlcon`,
	`jmespath`:                 `jmespath`,
	`jp`:                       `jmespath`,
	`jproperties`:              `properties`,
	`js`:                       synAliasJavaScript,
	`js+cheetah`:               synAliasJavaScriptCheetah,
	`js+django`:                synAliasJavaScriptDjango,
	`js+erb`:                   synAliasJavaScriptRuby,
	`js+genshi`:                synAliasJSGenshiText,
	synAliasJSGenshiText:       synAliasJSGenshiText,
	`js+jinja`:                 synAliasJavaScriptDjango,
	`js+lasso`:                 synAliasJavaScriptLasso,
	`js+mako`:                  `javascript+mako`,
	`js+myghty`:                `javascript+myghty`,
	`js+php`:                   synAliasJavaScriptPHP,
	`js+ruby`:                  synAliasJavaScriptRuby,
	`js+smarty`:                synAliasJavaScriptSmarty,
	`js+spitfire`:              synAliasJavaScriptCheetah,
	`js+ul4`:                   `js+ul4`,
	`jsgf`:                     `jsgf`,
	`jslt`:                     `jslt`,
	synAliasJSON:               synAliasJSON,
	`json-ld`:                  `jsonld`,
	`json-object`:              synAliasJSON,
	`json5`:                    `json5`,
	`jsonld`:                   `jsonld`,
	`jsonml+bst`:               synAliasDuel,
	`jsonnet`:                  `jsonnet`,
	`jsp`:                      `jsp`,
	`jsx`:                      `jsx`,
	`julia`:                    `julia`,
	`julia-repl`:               `jlcon`,
	`juttle`:                   `juttle`,
	`k`:                        `k`,
	`kal`:                      `kal`,
	synAliasKConfig:            synAliasKConfig,
	`kernel-config`:            synAliasKConfig,
	`kid`:                      synAliasGenshi,
	`kmsg`:                     `kmsg`,
	`koka`:                     `koka`,
	`kotlin`:                   `kotlin`,
	`kql`:                      `kql`,
	`ksh`:                      synAliasBash,
	`kuin`:                     `kuin`,
	`kusto`:                    `kql`,
	`lagda`:                    `literate-agda`,
	synAliasLasso:              synAliasLasso,
	`lassoscript`:              synAliasLasso,
	`latex`:                    `tex`,
	`lcry`:                     synAliasLiterateCryptol,
	`lcryptol`:                 synAliasLiterateCryptol,
	`ldapconf`:                 `ldapconf`,
	`ldaprc`:                   `ldapconf`,
	`ldif`:                     `ldif`,
	`lean`:                     `lean`,
	`lean3`:                    `lean`,
	`lean4`:                    `lean4`,
	`less`:                     `less`,
	`lhaskell`:                 synAliasLiterateHaskell,
	`lhs`:                      synAliasLiterateHaskell,
	`lid`:                      `dylan-lid`,
	`lidr`:                     synAliasLiterateIdris,
	`lidris`:                   synAliasLiterateIdris,
	`lighttpd`:                 `lighttpd`,
	`lighty`:                   `lighttpd`,
	`lilypond`:                 `lilypond`,
	`limbo`:                    `limbo`,
	`linux-config`:             synAliasKConfig,
	`linuxconfig`:              `unixconfig`,
	`liquid`:                   `liquid`,
	`lisp`:                     synAliasCommonLisp,
	`literate-agda`:            `literate-agda`,
	synAliasLiterateCryptol:    synAliasLiterateCryptol,
	synAliasLiterateHaskell:    synAliasLiterateHaskell,
	synAliasLiterateIdris:      synAliasLiterateIdris,
	`live-script`:              `livescript`,
	`livescript`:               `livescript`,
	`llvm`:                     `llvm`,
	`llvm-mir`:                 `llvm-mir`,
	`llvm-mir-body`:            `llvm-mir-body`,
	`lobas`:                    synAliasVBNet,
	`logos`:                    `logos`,
	`logtalk`:                  `logtalk`,
	`lsl`:                      `lsl`,
	`lua`:                      `lua`,
	`luau`:                     `luau`,
	`m2`:                       `modula2`,
	`macaulay2`:                `macaulay2`,
	`macsyma`:                  `maxima`,
	synAliasMake:               synAliasMake,
	`makefile`:                 synAliasMake,
	`mako`:                     `mako`,
	`man`:                      synAliasGroff,
	`maple`:                    `maple`,
	`maql`:                     `maql`,
	synAliasMarkdown:           synAliasMarkdown,
	`mask`:                     `mask`,
	`mason`:                    `mason`,
	synAliasMathematica:        synAliasMathematica,
	`matlab`:                   `matlab`,
	`matlabsession`:            `matlabsession`,
	`mawk`:                     `awk`,
	`maxima`:                   `maxima`,
	`mcf`:                      `mcfunction`,
	`mcfunction`:               `mcfunction`,
	`mcschema`:                 `mcschema`,
	`md`:                       synAliasMarkdown,
	`mediawiki`:                `wikitext`,
	`menuconfig`:               synAliasKConfig,
	`meson`:                    `meson`,
	`meson.build`:              `meson`,
	`mf`:                       synAliasMake,
	`mime`:                     `mime`,
	`minid`:                    `minid`,
	`miniscript`:               `miniscript`,
	`mips`:                     `mips`,
	`mma`:                      synAliasMathematica,
	`modelica`:                 `modelica`,
	`modula2`:                  `modula2`,
	`moin`:                     `trac-wiki`,
	`mojo`:                     `mojo`,
	`monkey`:                   `monkey`,
	`monte`:                    `monte`,
	`moo`:                      `moocode`,
	`moocode`:                  `moocode`,
	`moon`:                     `moonscript`,
	`moonscript`:               `moonscript`,
	`mosel`:                    `mosel`,
	`mozhashpreproc`:           `mozhashpreproc`,
	`mozpercentpreproc`:        `mozpercentpreproc`,
	`mq4`:                      `mql`,
	`mq5`:                      `mql`,
	`mql`:                      `mql`,
	`mql4`:                     `mql`,
	`mql5`:                     `mql`,
	`ms`:                       `miniscript`,
	`msc`:                      `mscgen`,
	`mscgen`:                   `mscgen`,
	`mupad`:                    `mupad`,
	`mxml`:                     `mxml`,
	`myghty`:                   `myghty`,
	`mysql`:                    `mysql`,
	`nasm`:                     `nasm`,
	`nawk`:                     `awk`,
	`nb`:                       synAliasMathematica,
	`ncl`:                      `ncl`,
	`nemerle`:                  `nemerle`,
	`nesc`:                     `nesc`,
	`nestedtext`:               `nestedtext`,
	`newlisp`:                  `newlisp`,
	`newspeak`:                 `newspeak`,
	`ng2`:                      `ng2`,
	`nginx`:                    `nginx`,
	`nim`:                      `nimrod`,
	`nimrod`:                   `nimrod`,
	`nit`:                      `nit`,
	`nix`:                      `nixos`,
	`nixos`:                    `nixos`,
	`nodejsrepl`:               `nodejsrepl`,
	`notmuch`:                  `notmuch`,
	`nroff`:                    synAliasGroff,
	`nsh`:                      synAliasNSIS,
	`nsi`:                      synAliasNSIS,
	synAliasNSIS:               synAliasNSIS,
	`nt`:                       `nestedtext`,
	`numba_ir`:                 `numba_ir`,
	`numbair`:                  `numba_ir`,
	`numpy`:                    `numpy`,
	`nusmv`:                    `nusmv`,
	`obj-c`:                    synAliasObjectiveC,
	`obj-c++`:                  synAliasObjectiveCPlusPlus,
	`obj-j`:                    synAliasObjectiveJ,
	`objc`:                     synAliasObjectiveC,
	`objc++`:                   synAliasObjectiveCPlusPlus,
	`objdump`:                  `objdump`,
	`objdump-nasm`:             `objdump-nasm`,
	synAliasObjectiveC:         synAliasObjectiveC,
	synAliasObjectiveCPlusPlus: synAliasObjectiveCPlusPlus,
	synAliasObjectiveJ:         synAliasObjectiveJ,
	`objectivec`:               synAliasObjectiveC,
	`objectivec++`:             synAliasObjectiveCPlusPlus,
	`objectivej`:               synAliasObjectiveJ,
	`objectpascal`:             synAliasDelphi,
	`objj`:                     synAliasObjectiveJ,
	`ocaml`:                    `ocaml`,
	`octave`:                   `octave`,
	`odin`:                     `odin`,
	`omg-idl`:                  `omg-idl`,
	`oobas`:                    synAliasVBNet,
	`ooc`:                      `ooc`,
	`opa`:                      `opa`,
	`openbugs`:                 synAliasBugs,
	synAliasOpenEdge:           synAliasOpenEdge,
	`openrc`:                   synAliasBash,
	`openscad`:                 `openscad`,
	`org`:                      `org`,
	`org-mode`:                 `org`,
	`orgmode`:                  `org`,
	`output`:                   `output`,
	`pacmanconf`:               `pacmanconf`,
	`pan`:                      `pan`,
	`parasail`:                 `parasail`,
	`pas`:                      synAliasDelphi,
	`pascal`:                   synAliasDelphi,
	`pawn`:                     `pawn`,
	`pcmk`:                     `crmsh`,
	`pddl`:                     `pddl`,
	`peg`:                      `peg`,
	`pem`:                      `asc`,
	synAliasPerl:               synAliasPerl,
	synAliasPerl6:              synAliasPerl6,
	`phix`:                     `phix`,
	`php`:                      `php`,
	`php3`:                     `php`,
	`php4`:                     `php`,
	`php5`:                     `php`,
	`pig`:                      `pig`,
	`pike`:                     `pike`,
	`pkgconfig`:                `pkgconfig`,
	`pl`:                       synAliasPerl,
	`pl6`:                      synAliasPerl6,
	`plpgsql`:                  `plpgsql`,
	`po`:                       `pot`,
	`pointless`:                `pointless`,
	`pony`:                     `pony`,
	`portugol`:                 `portugol`,
	`posh`:                     synAliasPowerShell,
	`postgres`:                 `postgresql`,
	`postgres-console`:         `psql`,
	`postgres-explain`:         `postgres-explain`,
	`postgresql`:               `postgresql`,
	`postgresql-console`:       `psql`,
	`postscr`:                  `postscript`,
	`postscript`:               `postscript`,
	`pot`:                      `pot`,
	`pov`:                      `pov`,
	synAliasPowerShell:         synAliasPowerShell,
	`praat`:                    `praat`,
	`procfile`:                 `procfile`,
	`progress`:                 synAliasOpenEdge,
	`prolog`:                   `prolog`,
	`promela`:                  `promela`,
	`promql`:                   `promql`,
	`properties`:               `properties`,
	`proto`:                    `protobuf`,
	`protobuf`:                 `protobuf`,
	`prql`:                     `prql`,
	`ps1`:                      synAliasPowerShell,
	`ps1con`:                   `pwsh-session`,
	`psm1`:                     synAliasPowerShell,
	`psql`:                     `psql`,
	`psysh`:                    `psysh`,
	`ptx`:                      `ptx`,
	`pug`:                      `pug`,
	`puppet`:                   `puppet`,
	`purescript`:               `purescript`,
	`purs`:                     `purescript`,
	`pwsh`:                     synAliasPowerShell,
	`pwsh-session`:             `pwsh-session`,
	`py`:                       synAliasPython,
	`py+ul4`:                   `py+ul4`,
	`py2`:                      `python2`,
	`py2tb`:                    `py2tb`,
	`py3`:                      synAliasPython,
	`py3tb`:                    `pytb`,
	`pycon`:                    `pycon`,
	`pyi`:                      synAliasPython,
	`pypy`:                     `pypylog`,
	`pypylog`:                  `pypylog`,
	`pyrex`:                    synAliasCython,
	`pytb`:                     `pytb`,
	synAliasPython:             synAliasPython,
	`python-console`:           `pycon`,
	`python2`:                  `python2`,
	`python3`:                  synAliasPython,
	`pyx`:                      synAliasCython,
	`q`:                        `q`,
	`qbasic`:                   `qbasic`,
	`qbs`:                      `qml`,
	`ql`:                       `codeql`,
	synAliasQlik:               synAliasQlik,
	`qlikscript`:               synAliasQlik,
	`qliksense`:                synAliasQlik,
	`qlikview`:                 synAliasQlik,
	`qml`:                      `qml`,
	`qvt`:                      `qvto`,
	`qvto`:                     `qvto`,
	`r`:                        synAliasSPlus,
	`racket`:                   `racket`,
	`ragel`:                    `ragel`,
	`ragel-c`:                  `ragel-c`,
	`ragel-cpp`:                `ragel-cpp`,
	`ragel-d`:                  `ragel-d`,
	`ragel-em`:                 `ragel-em`,
	`ragel-java`:               `ragel-java`,
	`ragel-objc`:               `ragel-objc`,
	`ragel-rb`:                 `ragel-ruby`,
	`ragel-ruby`:               `ragel-ruby`,
	`raku`:                     synAliasPerl6,
	`rb`:                       synAliasRuby,
	`rbcon`:                    `rbcon`,
	`rconsole`:                 `rconsole`,
	`rd`:                       `rd`,
	`react`:                    `jsx`,
	`reason`:                   `reasonml`,
	`reasonml`:                 `reasonml`,
	`rebol`:                    `rebol`,
	`red`:                      `red`,
	`red/system`:               `red`,
	`redcode`:                  `redcode`,
	`registry`:                 `registry`,
	`rego`:                     `rego`,
	`rell`:                     `rell`,
	`resource`:                 `resourcebundle`,
	`resourcebundle`:           `resourcebundle`,
	`rest`:                     synAliasReStructuredText,
	synAliasReStructuredText:   synAliasReStructuredText,
	`rexx`:                     `rexx`,
	synAliasRHTML:              synAliasRHTML,
	`ride`:                     `ride`,
	`rita`:                     `rita`,
	`rkt`:                      `racket`,
	`rnc`:                      `rng-compact`,
	`rng-compact`:              `rng-compact`,
	`roboconf-graph`:           `roboconf-graph`,
	`roboconf-instances`:       `roboconf-instances`,
	`robotframework`:           `robotframework`,
	`rocq`:                     `coq`,
	`rocq-prover`:              `coq`,
	`rout`:                     `rconsole`,
	`rql`:                      `rql`,
	`rs`:                       synAliasRust,
	`rsl`:                      `rsl`,
	`rst`:                      synAliasReStructuredText,
	`rts`:                      `trafficscript`,
	synAliasRuby:               synAliasRuby,
	synAliasRust:               synAliasRust,
	`s`:                        synAliasSPlus,
	`sage`:                     synAliasPython,
	`salt`:                     synAliasYAMLJinja,
	`sarl`:                     `sarl`,
	`sas`:                      `sas`,
	`sass`:                     `sass`,
	`savi`:                     `savi`,
	`sbatch`:                   `slurm`,
	`sc`:                       `supercollider`,
	`scala`:                    `scala`,
	`scaml`:                    `scaml`,
	`scd`:                      `scdoc`,
	`scdoc`:                    `scdoc`,
	`scheme`:                   `scheme`,
	`scilab`:                   `scilab`,
	`scm`:                      `scheme`,
	`scss`:                     `scss`,
	`sed`:                      `sed`,
	`sgf`:                      `sgf`,
	`sh`:                       synAliasBash,
	`shell`:                    synAliasBash,
	`shell-session`:            `console`,
	`shen`:                     `shen`,
	`shex`:                     `shexc`,
	`shexc`:                    `shexc`,
	`sieve`:                    `sieve`,
	`silver`:                   `silver`,
	`singularity`:              `singularity`,
	`slash`:                    `slash`,
	`slim`:                     `slim`,
	`sls`:                      synAliasYAMLJinja,
	`slurm`:                    `slurm`,
	`smali`:                    `smali`,
	synAliasSmallTalk:          synAliasSmallTalk,
	`smarty`:                   `smarty`,
	`smithy`:                   `smithy`,
	`sml`:                      `sml`,
	`snbt`:                     `snbt`,
	`snobol`:                   `snobol`,
	`snowball`:                 `snowball`,
	`sobas`:                    synAliasVBNet,
	`solidity`:                 `solidity`,
	`soong`:                    synAliasAndroidBP,
	`sophia`:                   `sophia`,
	`sources.list`:             synAliasDebSources,
	`sourceslist`:              synAliasDebSources,
	`sp`:                       `sp`,
	`sparql`:                   `sparql`,
	`spec`:                     `spec`,
	`spice`:                    `spice`,
	`spicelang`:                `spice`,
	`spitfire`:                 `cheetah`,
	synAliasSPlus:              synAliasSPlus,
	`sql`:                      `sql`,
	`sql+jinja`:                `sql+jinja`,
	`sqlite3`:                  `sqlite3`,
	`squeak`:                   synAliasSmallTalk,
	`squid`:                    synAliasSquidConf,
	`squid.conf`:               synAliasSquidConf,
	synAliasSquidConf:          synAliasSquidConf,
	`srcinfo`:                  `srcinfo`,
	`ssed`:                     `sed`,
	`ssp`:                      `ssp`,
	`st`:                       synAliasSmallTalk,
	`stan`:                     `stan`,
	`starlark`:                 synAliasPython,
	`stata`:                    `stata`,
	`supercollider`:            `supercollider`,
	`sv`:                       `systemverilog`,
	`swift`:                    `swift`,
	`swig`:                     `swig`,
	`systemd`:                  `systemd`,
	`systemverilog`:            `systemverilog`,
	`t-sql`:                    synAliasTSQL,
	`tablegen`:                 `tablegen`,
	`tact`:                     `tact`,
	`tads3`:                    `tads3`,
	`tal`:                      `tal`,
	`tap`:                      `tap`,
	`tasm`:                     `tasm`,
	`tcl`:                      `tcl`,
	`tcsh`:                     `tcsh`,
	`tcshcon`:                  `tcshcon`,
	`td`:                       `tablegen`,
	`tea`:                      `tea`,
	`teal`:                     `teal`,
	`teraterm`:                 synAliasTeraTermMacro,
	synAliasTeraTermMacro:      synAliasTeraTermMacro,
	`termcap`:                  `termcap`,
	`terminfo`:                 `terminfo`,
	synAliasTerraform:          synAliasTerraform,
	`tex`:                      `tex`,
	synAliasText:               synAliasText,
	`tf`:                       synAliasTerraform,
	`thingsdb`:                 `ti`,
	`thrift`:                   `thrift`,
	`ti`:                       `ti`,
	`tid`:                      `tid`,
	`tlb`:                      `tlb`,
	`tls`:                      `tls`,
	`tnt`:                      `tnt`,
	`todotxt`:                  `todotxt`,
	synAliasTOML:               synAliasTOML,
	`trac-wiki`:                `trac-wiki`,
	`trafficscript`:            `trafficscript`,
	`treetop`:                  `treetop`,
	`ts`:                       synAliasTypeScript,
	synAliasTSQL:               synAliasTSQL,
	`tsx`:                      `tsx`,
	`ttl`:                      synAliasTeraTermMacro,
	`turtle`:                   `turtle`,
	`twig`:                     `twig`,
	synAliasTypeScript:         synAliasTypeScript,
	`typoscript`:               `typoscript`,
	`typoscriptcssdata`:        `typoscriptcssdata`,
	`typoscripthtmldata`:       `typoscripthtmldata`,
	`typst`:                    `typst`,
	`ucode`:                    `ucode`,
	`udiff`:                    synAliasDiff,
	`ul4`:                      `ul4`,
	`unicon`:                   `unicon`,
	`unixconfig`:               `unixconfig`,
	`urbiscript`:               `urbiscript`,
	`urlencoded`:               `urlencoded`,
	`usd`:                      `usd`,
	`usda`:                     `usd`,
	`uxntal`:                   `tal`,
	`v`:                        `verilog`,
	`vala`:                     `vala`,
	`vapi`:                     `vala`,
	synAliasVBNet:              synAliasVBNet,
	`vbnet`:                    synAliasVBNet,
	`vbscript`:                 `vbscript`,
	`vcl`:                      `vcl`,
	`vclsnippet`:               `vclsnippets`,
	`vclsnippets`:              `vclsnippets`,
	`vctreestatus`:             `vctreestatus`,
	`velocity`:                 `velocity`,
	`verifpal`:                 `verifpal`,
	`verilog`:                  `verilog`,
	`vfp`:                      synAliasFoxPro,
	`vgl`:                      `vgl`,
	`vhdl`:                     `vhdl`,
	`vim`:                      `vim`,
	`visual-basic`:             synAliasVBNet,
	`visualbasic`:              synAliasVBNet,
	`visualprolog`:             `visualprolog`,
	`visualprologgrammar`:      `visualprologgrammar`,
	`vue`:                      `vue`,
	`vyper`:                    `vyper`,
	`wast`:                     `wast`,
	`wat`:                      `wast`,
	`wdiff`:                    `wdiff`,
	`webidl`:                   `webidl`,
	`wgsl`:                     `wgsl`,
	`whiley`:                   `whiley`,
	`wikitext`:                 `wikitext`,
	`winbatch`:                 synAliasBatch,
	`winbugs`:                  synAliasBugs,
	`wl`:                       synAliasMathematica,
	`wolfram`:                  synAliasMathematica,
	`wowtoc`:                   `wowtoc`,
	`wren`:                     `wren`,
	`x++`:                      `xpp`,
	`x10`:                      `x10`,
	`xbase`:                    synAliasFoxPro,
	`xml`:                      `xml`,
	`xml+cheetah`:              `xml+cheetah`,
	synAliasXMLDjango:          synAliasXMLDjango,
	`xml+erb`:                  synAliasXMLRuby,
	`xml+evoque`:               `xml+evoque`,
	`xml+genshi`:               synAliasGenshi,
	`xml+jinja`:                synAliasXMLDjango,
	`xml+kid`:                  synAliasGenshi,
	`xml+lasso`:                `xml+lasso`,
	`xml+mako`:                 `xml+mako`,
	`xml+myghty`:               `xml+myghty`,
	`xml+php`:                  `xml+php`,
	synAliasXMLRuby:            synAliasXMLRuby,
	`xml+smarty`:               `xml+smarty`,
	`xml+spitfire`:             `xml+cheetah`,
	`xml+ul4`:                  `xml+ul4`,
	`xml+velocity`:             `xml+velocity`,
	`xorg.conf`:                `xorg.conf`,
	`xpp`:                      `xpp`,
	`xq`:                       synAliasXQuery,
	`xql`:                      synAliasXQuery,
	`xqm`:                      synAliasXQuery,
	synAliasXQuery:             synAliasXQuery,
	`xqy`:                      synAliasXQuery,
	`xslt`:                     `xslt`,
	`xten`:                     `x10`,
	`xtend`:                    `xtend`,
	`xul+mozpreproc`:           `xul+mozpreproc`,
	`yaml`:                     `yaml`,
	synAliasYAMLJinja:          synAliasYAMLJinja,
	`yang`:                     `yang`,
	`yar`:                      `yara`,
	`yara`:                     `yara`,
	`yml`:                      `yaml`,
	`zeek`:                     `zeek`,
	`zephir`:                   `zephir`,
	`zetasql`:                  `googlesql`,
	`zig`:                      `zig`,
	`zone`:                     `zone`,
	`zsh`:                      synAliasBash,
	`🔥`:                        `mojo`,
}
