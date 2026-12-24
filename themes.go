package rich

// Port of rich/themes.py.
//
// Upstream rich 15.1.0 only ships a single built-in theme, DEFAULT, built from
// DEFAULT_STYLES. Older documentation sometimes mentions extra themes such as
// EIGHTIES or DARK, but they do not exist in the authoritative source, so they
// are intentionally not invented here.

// DefaultTheme is the default theme, built from [DefaultStyles]. It mirrors
// rich.themes.DEFAULT.
var DefaultTheme = NewTheme(DefaultStyles)

// DEFAULT is an alias for [DefaultTheme], matching the Python module level
// name rich.themes.DEFAULT.
var DEFAULT = DefaultTheme

// Themes maps the names of built-in themes on to their themes. Upstream rich
// 15.1.0 only defines "default"; the map exists as the Go counterpart of the
// THEMES mapping some callers expect.
var Themes = map[string]*Theme{
	"default": DefaultTheme,
}
