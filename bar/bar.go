package bar

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// BeginBlockElements are the left-aligned block characters for 1/8 to 8/8 of
// a cell. It mirrors BEGIN_BLOCK_ELEMENTS in rich.bar.
var BeginBlockElements = []string{"█", "█", "█", "▐", "▐", "▐", "▕", "▕"}

// EndBlockElements are the right-aligned block characters for 1/8 to 8/8 of a
// cell. It mirrors END_BLOCK_ELEMENTS in rich.bar.
var EndBlockElements = []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// FullBlock is the character used to fill complete cells. It mirrors
// FULL_BLOCK in rich.bar.
const FullBlock = "█"

// Bar renders a solid block bar. It mirrors rich.bar.Bar.
//
//	size (float): Value for the end of the bar.
//	begin (float): Begin point (between 0 and size, inclusive).
//	end (float): End point (between 0 and size, inclusive).
//	width (int, optional): Width of the bar, or nil for maximum width.
//	color (Color | str, optional): Color of the bar. Defaults to "default".
//	bgcolor (Color | str, optional): Color of the bar background. Defaults to "default".
type Bar struct {
	// Size is the value for the end of the bar.
	Size float64
	// Begin is the begin point, clamped to be >= 0.
	Begin float64
	// End is the end point, clamped to be <= Size.
	End float64
	// Width is the width of the bar, or nil for maximum width.
	Width *int
	// Style is the style applied to the bar (foreground color, background
	// color).
	Style stylepkg.Style
}

// BarOption configures a [Bar] created with [NewBar].
type BarOption func(*Bar) //nolint:revive // exported name is part of the established public API

// WithBarWidth sets the width of the bar (Python's width keyword argument).
func WithBarWidth(width int) BarOption {
	return func(bar *Bar) {
		value := width
		bar.Width = &value
	}
}

// WithBarColor sets the foreground color of the bar. It accepts the same
// values as [WithColor]: a [Color], *Color or color definition string.
func WithBarColor(color any) BarOption {
	return func(bar *Bar) {
		bar.Style.Color = stylepkg.StyleCoerceOptionalColor(color)
	}
}

// WithBarBgcolor sets the background color of the bar. It accepts the same
// values as [WithColor]: a [Color], *Color or color definition string.
func WithBarBgcolor(bgcolor any) BarOption {
	return func(bar *Bar) {
		bar.Style.Bgcolor = stylepkg.StyleCoerceOptionalColor(bgcolor)
	}
}

// NewBar creates a Bar with the given size, begin and end points. It mirrors
// rich.bar.Bar(size, begin, end, *, width=None, color="default",
// bgcolor="default").
func NewBar(size, begin, end float64, opts ...BarOption) *Bar {
	bar := &Bar{
		Size:  size,
		Begin: max(begin, 0),
		End:   min(end, size),
		Style: stylepkg.StyleFromColor("default", "default"),
	}
	for _, option := range opts {
		if option != nil {
			option(bar)
		}
	}
	return bar
}

// Repr returns the Python repr of the bar, e.g. "Bar(10, 1, 5)".
func (b Bar) Repr() string {
	return "Bar(" + barFormatFloat(b.Size) + ", " + barFormatFloat(b.Begin) + ", " + barFormatFloat(b.End) + ")"
}

// String implements fmt.Stringer with the same representation as [Bar.Repr].
func (b Bar) String() string {
	return b.Repr()
}

// barFormatFloat formats a float the way Python's repr() does for the common
// whole-number cases.
func barFormatFloat(value float64) string {
	if value == float64(int64(value)) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'g', -1, 64)
}

// Render implements [Renderable]. It mirrors Bar.__rich_console__.
func (b *Bar) Render(_ core.Console, options geometry.ConsoleOptions) []core.Segment {
	width := options.MaxWidth
	if b.Width != nil {
		width = *b.Width
	}
	if width > options.MaxWidth {
		width = options.MaxWidth
	}
	if width < 0 {
		width = 0
	}

	style := b.Style
	if b.Begin >= b.End {
		return []core.Segment{
			{Text: strings.Repeat(" ", width), Style: &style},
			core.Line(),
		}
	}

	prefixCompleteEights := int(float64(width) * 8 * b.Begin / b.Size)
	prefixBarCount := prefixCompleteEights / 8
	prefixEightsCount := prefixCompleteEights % 8

	bodyCompleteEights := int(float64(width) * 8 * b.End / b.Size)
	bodyBarCount := bodyCompleteEights / 8
	bodyEightsCount := bodyCompleteEights % 8

	// When start and end fall into the same cell, we ideally should render
	// a symbol that's "center-aligned", but there is no good symbol in
	// Unicode. In this case, we fall back to right-aligned block symbol for
	// simplicity.
	prefix := strings.Repeat(" ", prefixBarCount)
	if prefixEightsCount != 0 {
		prefix += BeginBlockElements[prefixEightsCount]
	}

	body := strings.Repeat(FullBlock, bodyBarCount)
	if bodyEightsCount != 0 {
		body += EndBlockElements[bodyEightsCount]
	}

	suffixCount := width - utf8.RuneCountInString(body)
	if suffixCount < 0 {
		suffixCount = 0
	}
	suffix := strings.Repeat(" ", suffixCount)

	// prefix and body consist of single-cell characters, so byte offsets and
	// character offsets are identical.
	prefixRunes := []rune(prefix)
	bodyRunes := []rune(body)
	start := len(prefixRunes)
	if start > len(bodyRunes) {
		start = len(bodyRunes)
	}
	text := prefix + string(bodyRunes[start:]) + suffix

	return []core.Segment{
		{Text: text, Style: &style},
		core.Line(),
	}
}

// Measure implements [Measurable]. It mirrors Bar.__rich_measure__.
func (b *Bar) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	if b.Width != nil {
		return core.Measurement{Minimum: *b.Width, Maximum: *b.Width}
	}
	return core.Measurement{Minimum: 4, Maximum: options.MaxWidth}
}

// Compile-time interface checks.
var (
	_ core.Renderable = (*Bar)(nil)
	_ core.Measurable = (*Bar)(nil)
)
