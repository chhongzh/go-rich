package scope

import (
	"sort"
	"strings"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/table"
)

// ScopeOption configures [RenderScope], standing in for the keyword
// arguments of rich.scope.render_scope.
type ScopeOption func(*ScopeConfig) //nolint:revive // exported name is part of the established public API

type ScopeConfig struct { //nolint:revive // exported name is part of the established public API
	title        any
	sortKeys     bool
	indentGuides bool
	maxLength    *int
	maxString    *int
	maxDepth     *int
	overflow     *geometry.OverflowMethod
}

func defaultScopeConfig() ScopeConfig {
	return ScopeConfig{sortKeys: true}
}

// WithScopeTitle sets an optional title for the scope panel (Python's title).
func WithScopeTitle(title any) ScopeOption {
	return func(config *ScopeConfig) { config.title = title }
}

// WithScopeSortKeys enables or disables sorting of items. Sorting is enabled
// by default and places special variables (names beginning with "__") first,
// then sorts alphabetically. When disabled, Go map keys are still sorted
// alphabetically because Go map iteration order is unspecified.
func WithScopeSortKeys(sortKeys bool) ScopeOption {
	return func(config *ScopeConfig) { config.sortKeys = sortKeys }
}

// WithScopeIndentGuides enables indentation guides in pretty-printed values.
func WithScopeIndentGuides(indentGuides bool) ScopeOption {
	return func(config *ScopeConfig) { config.indentGuides = indentGuides }
}

// WithScopeMaxLength sets the maximum length of containers before
// abbreviating. A negative value disables the limit (Python's None).
func WithScopeMaxLength(maxLength int) ScopeOption {
	return func(config *ScopeConfig) { config.maxLength = scopeLimit(maxLength) }
}

// WithScopeMaxString sets the maximum length of strings before truncating. A
// negative value disables the limit (Python's None).
func WithScopeMaxString(maxString int) ScopeOption {
	return func(config *ScopeConfig) { config.maxString = scopeLimit(maxString) }
}

// WithScopeMaxDepth sets the maximum depth of nested data structures. A
// negative value disables the limit (Python's None).
func WithScopeMaxDepth(maxDepth int) ScopeOption {
	return func(config *ScopeConfig) { config.maxDepth = scopeLimit(maxDepth) }
}

// WithScopeOverflow sets how overflowing values are handled (Python's
// overflow argument).
func WithScopeOverflow(overflow geometry.OverflowMethod) ScopeOption {
	return func(config *ScopeConfig) {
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
func RenderScope(scope map[string]any, opts ...ScopeOption) core.Renderable {
	config := defaultScopeConfig()
	for _, option := range opts {
		if option != nil {
			option(&config)
		}
	}

	highlighter := core.NewReprHighlighter()
	itemsTable := table.NewTableGrid(table.WithTablePadding([2]int{0, 1}))
	itemsTable.AddColumn("", table.WithColumnJustify(geometry.JustifyRight))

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
		keyText := core.TextAssemble([]any{
			core.TextPart{Text: key, Style: keyStyle},
			core.TextPart{Text: " =", Style: "scope.equals"},
		})
		prettyOptions := []pretty.PrettyOption{
			pretty.WithPrettyHighlighter(highlighter),
			pretty.WithPrettyMaxLengthPtr(config.maxLength),
			pretty.WithPrettyMaxStringPtr(config.maxString),
			pretty.WithPrettyMaxDepthPtr(config.maxDepth),
		}
		if config.indentGuides {
			prettyOptions = append(prettyOptions, pretty.WithPrettyIndentGuides(true))
		}
		if config.overflow != nil {
			prettyOptions = append(prettyOptions, pretty.WithPrettyOverflow(*config.overflow))
		}
		itemsTable.AddRow(keyText, pretty.NewPretty(value, prettyOptions...))
	}

	return panel.NewPanelFit(
		itemsTable,
		panel.WithPanelTitle(config.title),
		panel.WithPanelBorderStyle("scope.border"),
		panel.WithPanelPadding([2]int{0, 1}),
	)
}
