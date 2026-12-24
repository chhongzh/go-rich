package rich

// Port of rich/rule.py.

import (
	"fmt"
	"strings"
)

// Rule is a console renderable that draws a horizontal rule (line). It mirrors
// rich.rule.Rule.
type Rule struct {
	// Title is text rendered in the rule, either a string or a *Text. It may
	// be nil or empty for a rule without a title.
	Title RenderableType
	// Characters are the character(s) used to draw the line.
	Characters string
	// Style is the style of the rule.
	Style StyleType
	// End is the character written at the end of the rule.
	End string
	// Align is how to align the title: "left", "center" or "right".
	Align AlignMethod
}

// RuleOption configures a [Rule] created with [NewRule].
type RuleOption func(*Rule)

// WithRuleCharacters sets the character(s) used to draw the line.
func WithRuleCharacters(characters string) RuleOption {
	return func(rule *Rule) { rule.Characters = characters }
}

// WithRuleStyle sets the style of the rule.
func WithRuleStyle(style StyleType) RuleOption {
	return func(rule *Rule) { rule.Style = style }
}

// WithRuleEnd sets the character written at the end of the rule.
func WithRuleEnd(end string) RuleOption {
	return func(rule *Rule) { rule.End = end }
}

// WithRuleAlign sets how the title is aligned: "left", "center" or "right".
func WithRuleAlign(align AlignMethod) RuleOption {
	return func(rule *Rule) { rule.Align = align }
}

// NewRule creates a Rule. title may be a string, a *Text or nil for a rule
// without a title. The defaults are characters "─", style "rule.line", end
// "\n" and align "center".
//
// It panics with a *[ConsoleError] if characters has a cell width of less than
// one or align is invalid, mirroring the ValueError raised by Python.
func NewRule(title RenderableType, opts ...RuleOption) *Rule {
	rule := &Rule{
		Title:      title,
		Characters: "─",
		Style:      "rule.line",
		End:        "\n",
		Align:      AlignCenter,
	}
	for _, option := range opts {
		if option != nil {
			option(rule)
		}
	}
	if CellLen(rule.Characters) < 1 {
		panic(&ConsoleError{Message: "'characters' argument must have a cell width of at least 1"})
	}
	if rule.Align != AlignLeft && rule.Align != AlignCenter && rule.Align != AlignRight {
		panic(&ConsoleError{Message: fmt.Sprintf(
			`invalid value for align, expected "left", "center", "right" (not %s)`,
			colorPyRepr(string(rule.Align)),
		)})
	}
	return rule
}

// Repr returns the Python repr of the rule, e.g. "Rule('foo', '─')".
func (r Rule) Repr() string {
	return fmt.Sprintf("Rule(%s, %s)", layoutRenderableRepr(r.Title), colorPyRepr(r.Characters))
}

// ruleLine builds a rule without a title. It mirrors Rule._rule_line.
func (r Rule) ruleLine(charsLen, width int) *Text {
	ruleText := NewText(textPyRepeat(r.Characters, pyFloorDivInt(width, charsLen)+1), WithTextStyle(r.Style))
	ruleText.Truncate(width)
	ruleText.SetPlain(SetCellSize(ruleText.Plain(), width))
	return ruleText
}

// Render implements [Renderable] and mirrors Rule.__rich_console__.
func (r Rule) Render(console *Console, options ConsoleOptions) []Segment {
	width := options.MaxWidth

	characters := r.Characters
	if options.AsciiOnly() && !consoleIsASCII(characters) {
		characters = "-"
	}

	charsLen := CellLen(characters)
	if !consoleTruthy(r.Title) {
		return r.ruleLine(charsLen, width).Render(console, options)
	}

	var titleText *Text
	switch value := r.Title.(type) {
	case *Text:
		titleText = value
	case Text:
		copied := value
		titleText = &copied
	default:
		titleText = console.RenderStr(consoleString(r.Title), WithRenderStrStyle("rule.text"))
	}

	titleText.SetPlain(strings.ReplaceAll(titleText.Plain(), "\n", " "))
	titleText.ExpandTabs()

	requiredSpace := 2
	if r.Align == AlignCenter {
		requiredSpace = 4
	}
	truncateWidth := max(0, width-requiredSpace)
	if truncateWidth == 0 {
		return r.ruleLine(charsLen, width).Render(console, options)
	}

	ruleText := NewText("", WithTextEnd(r.End))
	switch r.Align {
	case AlignCenter:
		titleText.Truncate(truncateWidth, TruncateOptions{Overflow: OverflowEllipsis})
		sideWidth := pyFloorDivInt(width-CellLen(titleText.Plain()), 2)
		left := NewText(textPyRepeat(characters, sideWidth/charsLen+1))
		left.Truncate(sideWidth - 1)
		rightLength := width - CellLen(left.Plain()) - CellLen(titleText.Plain())
		right := NewText(textPyRepeat(characters, sideWidth/charsLen+1))
		right.Truncate(rightLength)
		ruleText.Append(left.Plain()+" ", r.Style)
		ruleText.Append(titleText)
		ruleText.Append(" "+right.Plain(), r.Style)
	case AlignLeft:
		titleText.Truncate(truncateWidth, TruncateOptions{Overflow: OverflowEllipsis})
		ruleText.Append(titleText)
		ruleText.Append(" ")
		ruleText.Append(textPyRepeat(characters, width-ruleText.CellLen()), r.Style)
	case AlignRight:
		titleText.Truncate(truncateWidth, TruncateOptions{Overflow: OverflowEllipsis})
		ruleText.Append(textPyRepeat(characters, width-titleText.CellLen()-1), r.Style)
		ruleText.Append(" ")
		ruleText.Append(titleText)
	}

	ruleText.SetPlain(SetCellSize(ruleText.Plain(), width))
	return ruleText.Render(console, options)
}

// Measure implements [Measurable] and mirrors Rule.__rich_measure__.
func (r Rule) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{Minimum: 1, Maximum: 1}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (r Rule) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), r, include, exclude)
}

var (
	_ Renderable = Rule{}
	_ Measurable = Rule{}
)
