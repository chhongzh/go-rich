package rich

// Port of rich/scope.py.
//
// render_scope renders Python variables in a given scope as a fitted panel
// containing a two-column table of "name =" and pretty-printed values. The Go
// port takes a map[string]any (Go has no locals() dictionary) and returns a
// [Renderable].

import (
	"sort"
	"strings"
)

// ScopeOption configures [RenderScope], standing in for the keyword
// arguments of rich.scope.render_scope.
type ScopeOption func(*scopeConfig)

type scopeConfig struct {
	title        any
	sortKeys     bool
	indentGuides bool
	maxLength    *int
	maxString    *int
	maxDepth     *int
	overflow     *OverflowMethod
}

func defaultScopeConfig() scopeConfig {
	return scopeConfig{sortKeys: true}
}

// WithScopeTitle sets an optional title for the scope panel (Python's title).
func WithScopeTitle(title any) ScopeOption {
	return func(config *scopeConfig) { config.title = title }
}

// WithScopeSortKeys enables or disables sorting of items. Sorting is enabled
// by default and places special variables (names beginning with "__") first,
// then sorts alphabetically. When disabled, Go map keys are still sorted
// alphabetically because Go map iteration order is unspecified.
func WithScopeSortKeys(sortKeys bool) ScopeOption {
	return func(config *scopeConfig) { config.sortKeys = sortKeys }
}

// WithScopeIndentGuides enables indentation guides in pretty-printed values.
func WithScopeIndentGuides(indentGuides bool) ScopeOption {
	return func(config *scopeConfig) { config.indentGuides = indentGuides }
}

// WithScopeMaxLength sets the maximum length of containers before
// abbreviating. A negative value disables the limit (Python's None).
func WithScopeMaxLength(maxLength int) ScopeOption {
	return func(config *scopeConfig) { config.maxLength = scopeLimit(maxLength) }
}

// WithScopeMaxString sets the maximum length of strings before truncating. A
// negative value disables the limit (Python's None).
func WithScopeMaxString(maxString int) ScopeOption {
	return func(config *scopeConfig) { config.maxString = scopeLimit(maxString) }
}

// WithScopeMaxDepth sets the maximum depth of nested data structures. A
// negative value disables the limit (Python's None).
func WithScopeMaxDepth(maxDepth int) ScopeOption {
	return func(config *scopeConfig) { config.maxDepth = scopeLimit(maxDepth) }
}

// WithScopeOverflow sets how overflowing values are handled (Python's
// overflow argument).
func WithScopeOverflow(overflow OverflowMethod) ScopeOption {
	return func(config *scopeConfig) {
		value := overflow
		config.overflow = &value
	}
}

// scopeLimit converts an option value into an optional limit; negative values
// mean "no limit".
func scopeLimit(value int) *int {
	if value < 0 {
		return nil
	}
	return &value
}

// RenderScope renders the variables in scope as a panel containing a table of
// names and pretty-printed values. It mirrors rich.scope.render_scope.
//
// The returned value is a [Renderable] (a fitted panel with the
// "scope.border" border style and a (0, 1) padding).
func RenderScope(scope map[string]any, opts ...ScopeOption) Renderable {
	config := defaultScopeConfig()
	for _, option := range opts {
		if option != nil {
			option(&config)
		}
	}

	highlighter := NewReprHighlighter()
	itemsTable := NewTableGrid(WithTablePadding([2]int{0, 1}))
	itemsTable.AddColumn("", WithColumnJustify(JustifyRight))

	keys := make([]string, 0, len(scope))
	for key := range scope {
		keys = append(keys, key)
	}
	if config.sortKeys {
		// Sort special variables first, then alphabetically.
		sort.SliceStable(keys, func(a, b int) bool {
			left, right := keys[a], keys[b]
			leftSpecial := strings.HasPrefix(left, "__")
			rightSpecial := strings.HasPrefix(right, "__")
			if leftSpecial != rightSpecial {
				return leftSpecial
			}
			return strings.ToLower(left) < strings.ToLower(right)
		})
	} else {
		sort.Strings(keys)
	}

	for _, key := range keys {
		value := scope[key]
		keyStyle := "scope.key"
		if strings.HasPrefix(key, "__") {
			keyStyle = "scope.key.special"
		}
		keyText := TextAssemble([]any{
			TextPart{Text: key, Style: keyStyle},
			TextPart{Text: " =", Style: "scope.equals"},
		})
		prettyOptions := []PrettyOption{
			WithPrettyHighlighter(highlighter),
			withPrettyMaxLengthPtr(config.maxLength),
			withPrettyMaxStringPtr(config.maxString),
			withPrettyMaxDepthPtr(config.maxDepth),
		}
		if config.indentGuides {
			prettyOptions = append(prettyOptions, WithPrettyIndentGuides(true))
		}
		if config.overflow != nil {
			prettyOptions = append(prettyOptions, WithPrettyOverflow(*config.overflow))
		}
		itemsTable.AddRow(keyText, NewPretty(value, prettyOptions...))
	}

	return NewPanelFit(
		itemsTable,
		WithPanelTitle(config.title),
		WithPanelBorderStyle("scope.border"),
		WithPanelPadding([2]int{0, 1}),
	)
}
