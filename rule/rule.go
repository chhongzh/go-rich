package rule

import (
	"fmt"
	"strings"

	alignpkg "github.com/chhongzh/go-rich/align"
	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/jupyter"
)

// Rule is a console renderable that draws a horizontal rule (line). It mirrors
// rich.rule.Rule.
type Rule struct {
	// Title is text rendered in the rule, either a string or a *Text. It may
	// be nil or empty for a rule without a title.
	Title geometry.RenderableType
	// Characters are the character(s) used to draw the line.
	Characters string
	// Style is the style of the rule.
	Style geometry.StyleType
	// End is the character written at the end of the rule.
	End string
	// Align is how to align the title: "left", "center" or "right".
	Align geometry.AlignMethod
}

// RuleOption configures a [Rule] created with [NewRule].
type RuleOption func(*Rule) //nolint:revive // exported name is part of the established public API

// WithRuleCharacters sets the character(s) used to draw the line.
func WithRuleCharacters(characters string) RuleOption {
	return func(rule *Rule) { rule.Characters = characters }
}

// WithRuleStyle sets the style of the rule.
func WithRuleStyle(style geometry.StyleType) RuleOption {
	return func(rule *Rule) { rule.Style = style }
}

// WithRuleEnd sets the character written at the end of the rule.
func WithRuleEnd(end string) RuleOption {
	return func(rule *Rule) { rule.End = end }
}

// WithRuleAlign sets how the title is aligned: "left", "center" or "right".
func WithRuleAlign(align geometry.AlignMethod) RuleOption {
	return func(rule *Rule) { rule.Align = align }
}

// NewRule creates a Rule. title may be a string, a *Text or nil for a rule
// without a title. The defaults are characters "─", style "rule.line", end
// "\n" and align "center".
//
// It panics with a *[ConsoleError] if characters has a cell width of less than
// one or align is invalid, mirroring the ValueError raised by Python.
func NewRule(title geometry.RenderableType, opts ...RuleOption) *Rule {
	rule := &Rule{
		Title:      title,
		Characters: "─",
		Style:      "rule.line",
		End:        "\n",
		Align:      geometry.AlignCenter,
	}
	for _, option := range opts {
		if option != nil {
			option(rule)
		}
	}
	if cells.CellLen(rule.Characters) < 1 {
		panic(&core.ConsoleError{Message: "'characters' argument must have a cell width of at least 1"})
	}
	if rule.Align != geometry.AlignLeft && rule.Align != geometry.AlignCenter && rule.Align != geometry.AlignRight {
		panic(&core.ConsoleError{Message: fmt.Sprintf(
			`invalid value for align, expected "left", "center", "right" (not %s)`,
			color.ColorPyRepr(string(rule.Align)),
		)})
	}
	return rule
}

// Repr returns the Python repr of the rule, e.g. "Rule('foo', '─')".
func (r Rule) Repr() string {
	return fmt.Sprintf("Rule(%s, %s)", alignpkg.LayoutRenderableRepr(r.Title), color.ColorPyRepr(r.Characters))
}

// ruleLine builds a rule without a title. It mirrors Rule._rule_line.
func (r Rule) ruleLine(charsLen, width int) *core.Text {
	ruleText := core.NewText(core.TextPyRepeat(r.Characters, py.FloorDivInt(width, charsLen)+1), core.WithTextStyle(r.Style))
	ruleText.Truncate(width)
	ruleText.SetPlain(cells.SetCellSize(ruleText.Plain(), width))
	return ruleText
}

// Render implements [Renderable] and mirrors Rule.__rich_console__.
func (r Rule) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	width := options.MaxWidth

	characters := r.Characters
	if options.AsciiOnly() && !core.ConsoleIsASCII(characters) {
		characters = "-"
	}

	charsLen := cells.CellLen(characters)
	if !core.Truthy(r.Title) {
		return r.ruleLine(charsLen, width).Render(console, options)
	}

	var titleText *core.Text
	switch value := r.Title.(type) {
	case *core.Text:
		titleText = value
	case core.Text:
		copied := value
		titleText = &copied
	default:
		titleText = console.RenderStr(core.ToString(r.Title), core.WithRenderStrStyle("rule.text"))
	}

	titleText.SetPlain(strings.ReplaceAll(titleText.Plain(), "\n", " "))
	titleText.ExpandTabs()

	requiredSpace := 2
	if r.Align == geometry.AlignCenter {
		requiredSpace = 4
	}
	truncateWidth := max(0, width-requiredSpace)
	if truncateWidth == 0 {
		return r.ruleLine(charsLen, width).Render(console, options)
	}

	ruleText := core.NewText("", core.WithTextEnd(r.End))
	switch r.Align {
	case geometry.AlignCenter:
		titleText.Truncate(truncateWidth, core.TruncateOptions{Overflow: geometry.OverflowEllipsis})
		sideWidth := py.FloorDivInt(width-cells.CellLen(titleText.Plain()), 2)
		left := core.NewText(core.TextPyRepeat(characters, sideWidth/charsLen+1))
		left.Truncate(sideWidth - 1)
		rightLength := width - cells.CellLen(left.Plain()) - cells.CellLen(titleText.Plain())
		right := core.NewText(core.TextPyRepeat(characters, sideWidth/charsLen+1))
		right.Truncate(rightLength)
		ruleText.Append(left.Plain()+" ", r.Style)
		ruleText.Append(titleText)
		ruleText.Append(" "+right.Plain(), r.Style)
	case geometry.AlignLeft:
		titleText.Truncate(truncateWidth, core.TruncateOptions{Overflow: geometry.OverflowEllipsis})
		ruleText.Append(titleText)
		ruleText.Append(" ")
		ruleText.Append(core.TextPyRepeat(characters, width-ruleText.CellLen()), r.Style)
	case geometry.AlignRight:
		titleText.Truncate(truncateWidth, core.TruncateOptions{Overflow: geometry.OverflowEllipsis})
		ruleText.Append(core.TextPyRepeat(characters, width-titleText.CellLen()-1), r.Style)
		ruleText.Append(" ")
		ruleText.Append(titleText)
	}

	ruleText.SetPlain(cells.SetCellSize(ruleText.Plain(), width))
	return ruleText.Render(console, options)
}

// Measure implements [Measurable] and mirrors Rule.__rich_measure__.
func (r Rule) Measure(_ core.Console, _ geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 1, Maximum: 1}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (r Rule) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), r, include, exclude)
}

var (
	_ core.Renderable = Rule{}
	_ core.Measurable = Rule{}
)
