package style

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/color"
)

// Theme is a container for style information, used by [Console].
//
// Styles maps style names (for example "warning" or "markdown.h1") on to
// [Style] values. It mirrors rich.theme.Theme.
type Theme struct {
	// Styles is the mapping of style names on to styles.
	Styles map[string]Style
}

// NewTheme creates a Theme.
//
// styles may be nil, a map[string]Style, a map[string]string (style
// definitions), a map[string]any holding Style or string values, a
// map[string]*Style, or a [Theme] / *[Theme]. String definitions are parsed
// with [ParseStyle]; an invalid definition panics with a *[StyleSyntaxError],
// mirroring the exception raised by Python's Theme constructor.
//
// inherit controls whether the default styles from [DefaultStyles] are
// included. It defaults to true (like Python's inherit=True); pass false to
// start from an empty theme.
func NewTheme(styles any, inherit ...bool) *Theme {
	useInherit := true
	if len(inherit) > 0 {
		useInherit = inherit[0]
	}
	theme := &Theme{Styles: make(map[string]Style)}
	if useInherit {
		for name, style := range DefaultStyles {
			theme.Styles[name] = style
		}
	}
	if styles != nil {
		theme.mergeStyles(styles)
	}
	return theme
}

// mergeStyles adds styles from any supported mapping type to the theme.
func (t *Theme) mergeStyles(styles any) {
	switch typed := styles.(type) {
	case Theme:
		t.applyStyleMap(typed.Styles)
	case *Theme:
		if typed != nil {
			t.applyStyleMap(typed.Styles)
		}
	case map[string]Style:
		t.applyStyleMap(typed)
	case map[string]*Style:
		for _, name := range styleSortedKeys(typed) {
			style := typed[name]
			if style == nil {
				panic(fmt.Errorf("rich: theme style %q is nil", name))
			}
			t.Styles[name] = *style
		}
	case map[string]string:
		for _, name := range styleSortedKeys(typed) {
			parsed, err := ParseStyle(typed[name])
			if err != nil {
				panic(err)
			}
			t.Styles[name] = parsed
		}
	case map[string]any:
		for _, name := range styleSortedKeys(typed) {
			t.Styles[name] = styleFromThemeValue(typed[name])
		}
	default:
		panic(fmt.Sprintf("rich: unsupported styles type %T", styles))
	}
}

func (t *Theme) applyStyleMap(styles map[string]Style) {
	for name, style := range styles {
		t.Styles[name] = style
	}
}

func styleFromThemeValue(value any) Style {
	switch typed := value.(type) {
	case Style:
		return typed
	case *Style:
		if typed == nil {
			panic("rich: theme style is nil")
		}
		return *typed
	case string:
		parsed, err := ParseStyle(typed)
		if err != nil {
			panic(err)
		}
		return parsed
	default:
		panic(fmt.Sprintf("rich: expected Style or string for theme style, got %T", value))
	}
}

func styleSortedKeys[M ~map[string]V, V any](m M) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Config returns the contents of a config file for this theme, in the format
// understood by [ThemeFromFile] and [ThemeRead]:
//
//	[styles]
//	bar.back = grey23
//	...
//
// Styles are sorted by name, like Python's Theme.config.
func (t *Theme) Config() string {
	names := styleSortedKeys(t.Styles)
	var builder strings.Builder
	builder.WriteString("[styles]\n")
	for index, name := range names {
		if index > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(name)
		builder.WriteString(" = ")
		builder.WriteString(t.Styles[name].String())
	}
	return builder.String()
}

// ThemeConfigError reports a problem found while reading a theme configuration
// file. Kind names the configparser exception that Python would raise, for
// example "NoSectionError", "DuplicateOptionError" or
// "InterpolationSyntaxError".
type ThemeConfigError struct {
	Kind    string
	Message string
}

// Error implements the error interface.
func (e *ThemeConfigError) Error() string {
	return e.Message
}

// ThemeFromFile loads a theme from a text-mode INI configuration reader.
//
// source names the file in error messages (Python's source argument; empty
// means "<???>"). inherit defaults to true, matching Python's inherit=True.
//
// The parser mirrors Python's configparser defaults used by rich: full-line
// comments starting with "#" or ";", "=" and ":" delimiters, multi-line
// values, case-insensitive (lower-cased) option names, strict duplicate
// detection, a [DEFAULT] section whose values are inherited by all sections,
// and basic "%(name)s" interpolation with "%%" escaping.
func ThemeFromFile(configFile io.Reader, source string, inherit ...bool) (*Theme, error) {
	if configFile == nil {
		return nil, fmt.Errorf("rich: nil theme config reader")
	}
	data, err := io.ReadAll(configFile)
	if err != nil {
		return nil, err //nolint:wrapcheck // error is surfaced verbatim to callers
	}
	definitions, err := themeParseConfig(string(data), source)
	if err != nil {
		return nil, err
	}
	parsed := make(map[string]Style, len(definitions))
	for _, name := range styleSortedKeys(definitions) {
		style, err := ParseStyle(definitions[name])
		if err != nil {
			return nil, err
		}
		parsed[name] = style
	}
	return NewTheme(parsed, inherit...), nil
}

// ThemeRead reads a theme from a config file path. inherit defaults to true.
func ThemeRead(path string, inherit ...bool) (*Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("rich: read theme file %q: %w", path, err)
	}
	return ThemeFromFile(strings.NewReader(string(data)), path, inherit...)
}

// ThemeFromString parses a theme from an INI config string. It is a
// convenience wrapper around [ThemeFromFile].
func ThemeFromString(config string, inherit ...bool) (*Theme, error) {
	return ThemeFromFile(strings.NewReader(config), "<string>", inherit...)
}

// themeParseConfig parses an INI theme config and returns the interpolated
// raw style definitions from the "styles" section.
func themeParseConfig(data string, source string) (map[string]string, error) {
	sourceName := source
	if sourceName == "" {
		sourceName = "<???>"
	}
	sections := make(map[string]map[string][]string)
	defaults := make(map[string][]string)
	var currentSection map[string][]string
	var currentSectionName string
	currentOption := ""
	indentLevel := 0

	lines := strings.Split(data, "\n")
	for index, rawLine := range lines {
		lineNo := index + 1
		line := strings.TrimSuffix(rawLine, "\r")
		stripped := strings.TrimSpace(line)
		if stripped == "" {
			// Empty lines inside multi-line values are preserved by
			// configparser, but style definitions treat whitespace as a token
			// separator, so skipping them has no observable effect.
			continue
		}
		if strings.HasPrefix(stripped, "#") || strings.HasPrefix(stripped, ";") {
			continue
		}
		leading := 0
		for _, r := range line {
			if !unicode.IsSpace(r) {
				break
			}
			leading += utf8.RuneLen(r)
		}
		if currentSection != nil && currentOption != "" && leading > indentLevel {
			currentSection[currentOption] = append(currentSection[currentOption], stripped)
			continue
		}
		indentLevel = leading

		// Section header: configparser matches "[header]" at the start of the
		// stripped line (trailing content after "]" is ignored).
		if strings.HasPrefix(stripped, "[") {
			end := strings.IndexByte(stripped, ']')
			if end > 1 {
				name := stripped[1:end]
				if name == "DEFAULT" {
					currentSection = defaults
					currentSectionName = name
					currentOption = ""
					continue
				}
				if _, exists := sections[name]; exists {
					return nil, &ThemeConfigError{
						Kind:    "DuplicateSectionError",
						Message: fmt.Sprintf("While reading from %s [line %2d]: section %s already exists", color.ColorPyRepr(sourceName), lineNo, color.ColorPyRepr(name)),
					}
				}
				section := make(map[string][]string)
				sections[name] = section
				currentSection = section
				currentSectionName = name
				currentOption = ""
				continue
			}
		}

		if currentSection == nil {
			return nil, &ThemeConfigError{
				Kind: "MissingSectionHeaderError",
				Message: fmt.Sprintf("File contains no section headers.\nfile: %s, line: %d\n%s",
					color.ColorPyRepr(sourceName), lineNo, line),
			}
		}

		delimiter := strings.IndexAny(stripped, "=:")
		if delimiter < 0 {
			return nil, &ThemeConfigError{
				Kind: "ParsingError",
				Message: fmt.Sprintf("Source contains parsing errors: %s\n\t[line %2d]: %s",
					color.ColorPyRepr(sourceName), lineNo, color.ColorPyRepr(line)),
			}
		}
		option := strings.ToLower(strings.TrimSpace(stripped[:delimiter]))
		if option == "" {
			return nil, &ThemeConfigError{
				Kind: "ParsingError",
				Message: fmt.Sprintf("Source contains parsing errors: %s\n\t[line %2d]: %s",
					color.ColorPyRepr(sourceName), lineNo, color.ColorPyRepr(line)),
			}
		}
		if _, exists := currentSection[option]; exists {
			return nil, &ThemeConfigError{
				Kind:    "DuplicateOptionError",
				Message: fmt.Sprintf("While reading from %s [line %2d]: option %s in section %s already exists", color.ColorPyRepr(sourceName), lineNo, color.ColorPyRepr(option), color.ColorPyRepr(currentSectionName)),
			}
		}
		value := strings.TrimSpace(stripped[delimiter+1:])
		currentSection[option] = []string{value}
		currentOption = option
	}

	stylesSection, ok := sections["styles"]
	if !ok {
		return nil, &ThemeConfigError{
			Kind:    "NoSectionError",
			Message: "No section: 'styles'",
		}
	}

	// Unify DEFAULT values with the styles section for interpolation lookups.
	// Like configparser.items("styles"), values from [DEFAULT] are included
	// and overridden by the styles section.
	unified := make(map[string]string, len(defaults)+len(stylesSection))
	for name, values := range defaults {
		unified[name] = strings.Join(values, "\n")
	}
	for name, values := range stylesSection {
		unified[name] = strings.Join(values, "\n")
	}

	result := make(map[string]string, len(unified))
	for name, raw := range unified {
		resolved, err := ThemeInterpolate(raw, unified, 0)
		if err != nil {
			return nil, err
		}
		result[name] = resolved
	}
	return result, nil
}

// themeMaxInterpolationDepth matches configparser.BasicInterpolation.
const ThemeMaxInterpolationDepth = 10

func ThemeInterpolate(value string, mapping map[string]string, depth int) (string, error) {
	if depth > ThemeMaxInterpolationDepth {
		return "", &ThemeConfigError{
			Kind:    "InterpolationDepthError",
			Message: "Recursion limit exceeded in value substitution",
		}
	}
	var builder strings.Builder
	rest := value
	for {
		percent := strings.IndexByte(rest, '%')
		if percent < 0 {
			builder.WriteString(rest)
			return builder.String(), nil
		}
		builder.WriteString(rest[:percent])
		rest = rest[percent:]
		next := byte(0)
		if len(rest) > 1 {
			next = rest[1]
		}
		switch next {
		case '%':
			builder.WriteByte('%')
			rest = rest[2:]
		case '(':
			closeIndex := strings.IndexByte(rest, ')')
			if closeIndex <= 2 || closeIndex+1 >= len(rest) || rest[closeIndex+1] != 's' {
				return "", &ThemeConfigError{
					Kind:    "InterpolationSyntaxError",
					Message: fmt.Sprintf("bad interpolation variable reference %s", color.ColorPyRepr(rest)),
				}
			}
			key := strings.ToLower(rest[2:closeIndex])
			rest = rest[closeIndex+2:]
			replacement, found := mapping[key]
			if !found {
				return "", &ThemeConfigError{
					Kind:    "InterpolationMissingOptionError",
					Message: fmt.Sprintf("Bad value substitution: key %s is not found", color.ColorPyRepr(key)),
				}
			}
			if strings.Contains(replacement, "%") {
				resolved, err := ThemeInterpolate(replacement, mapping, depth+1)
				if err != nil {
					return "", err
				}
				builder.WriteString(resolved)
			} else {
				builder.WriteString(replacement)
			}
		default:
			return "", &ThemeConfigError{
				Kind:    "InterpolationSyntaxError",
				Message: fmt.Sprintf("'%%' must be followed by '%%' or '(', found: %s", color.ColorPyRepr(rest)),
			}
		}
	}
}

// ThemeStackError is raised when a theme stack operation is invalid, such as
// popping the base theme. It mirrors rich.theme.ThemeStackError.
type ThemeStackError struct {
	Message string
}

// Error implements the error interface.
func (e *ThemeStackError) Error() string {
	return e.Message
}

// ThemeStack is a stack of themes, used by [Console] to support nested themes.
//
// Each entry is a complete style mapping. Pushing a theme merges it over the
// current mapping (when inherit is true) or replaces it entirely. It mirrors
// rich.theme.ThemeStack.
type ThemeStack struct {
	entries []map[string]Style
}

// NewThemeStack creates a ThemeStack with theme on the bottom of the stack.
func NewThemeStack(theme *Theme) *ThemeStack {
	var styles map[string]Style
	if theme != nil {
		styles = theme.Styles
	}
	return &ThemeStack{entries: []map[string]Style{styles}}
}

// PushTheme pushes a theme on the top of the stack. When inherit is true (the
// default), styles from the current top of the stack are inherited and
// overridden by the new theme; otherwise the new theme's styles stand alone.
func (s *ThemeStack) PushTheme(theme *Theme, inherit ...bool) {
	useInherit := true
	if len(inherit) > 0 {
		useInherit = inherit[0]
	}
	var themeStyles map[string]Style
	if theme != nil {
		themeStyles = theme.Styles
	}
	styles := make(map[string]Style, len(themeStyles))
	if useInherit && len(s.entries) > 0 {
		for name, style := range s.entries[len(s.entries)-1] {
			styles[name] = style
		}
	}
	for name, style := range themeStyles {
		styles[name] = style
	}
	s.entries = append(s.entries, styles)
}

// PopTheme pops (and discards) the top-most theme. It returns a
// *ThemeStackError when only the base theme remains ("Unable to pop base
// theme"), like Python.
func (s *ThemeStack) PopTheme() error {
	if len(s.entries) <= 1 {
		return &ThemeStackError{Message: "Unable to pop base theme"}
	}
	s.entries = s.entries[:len(s.entries)-1]
	return nil
}

// Get looks up a style name in the theme at the top of the stack. The boolean
// result is false when no style with that name exists (Python's dict.get
// returning None).
func (s *ThemeStack) Get(name string) (Style, bool) {
	if len(s.entries) == 0 {
		return Style{}, false
	}
	style, ok := s.entries[len(s.entries)-1][name]
	return style, ok
}

// Lookup looks up a style name in the top theme, returning nil when the style
// does not exist.
func (s *ThemeStack) Lookup(name string) *Style {
	style, ok := s.Get(name)
	if !ok {
		return nil
	}
	return &style
}

// Current returns the style mapping at the top of the stack.
func (s *ThemeStack) Current() map[string]Style {
	if len(s.entries) == 0 {
		return nil
	}
	return s.entries[len(s.entries)-1]
}

// Depth returns the number of themes on the stack.
func (s *ThemeStack) Depth() int {
	return len(s.entries)
}
