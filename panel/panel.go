package panel

import (
	"fmt"
	"strings"

	boxpkg "github.com/chhongzh/go-rich/box"
	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/jupyter"
	paddingpkg "github.com/chhongzh/go-rich/padding"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// Panel is a console renderable that draws a border around its contents. It
// mirrors rich.panel.Panel.
type Panel struct {
	// Renderable is the renderable to display inside the panel.
	Renderable geometry.RenderableType
	// Box defines the look of the border.
	Box boxpkg.Box
	// Title is an optional title displayed in the panel header: a string
	// (parsed as console markup), a *Text, or nil.
	Title geometry.RenderableType
	// TitleAlign is the alignment of the title: "left", "center" or "right".
	TitleAlign geometry.AlignMethod
	// Subtitle is an optional subtitle displayed in the panel footer.
	Subtitle geometry.RenderableType
	// SubtitleAlign is the alignment of the subtitle.
	SubtitleAlign geometry.AlignMethod
	// SafeBox disables box characters that don't display on legacy Windows
	// terminals. A nil SafeBox uses the console's SafeBox setting.
	SafeBox *bool
	// Expand stretches the panel to fill the console width when true;
	// otherwise the panel is sized to fit its contents.
	Expand bool
	// Style is the style of the panel (border and contents).
	Style geometry.StyleType
	// BorderStyle is the style of the border.
	BorderStyle geometry.StyleType
	// Width is an optional width of the panel, or nil to auto-detect.
	Width *int
	// Height is an optional height of the panel, or nil to auto-detect.
	Height *int
	// Padding is the padding around the content.
	Padding paddingpkg.PaddingDimensions
	// Highlight enables automatic highlighting of a string panel title.
	Highlight bool
}

// PanelOption configures a [Panel] created with [NewPanel] or [NewPanelFit].
type PanelOption func(*Panel) //nolint:revive // established public API name

// WithPanelBox sets the box used to draw the border.
func WithPanelBox(box boxpkg.Box) PanelOption {
	return func(panel *Panel) { panel.Box = box }
}

// WithPanelTitle sets the title displayed in the panel header.
func WithPanelTitle(title geometry.RenderableType) PanelOption {
	return func(panel *Panel) { panel.Title = title }
}

// WithPanelTitleAlign sets the alignment of the title.
func WithPanelTitleAlign(align geometry.AlignMethod) PanelOption {
	return func(panel *Panel) { panel.TitleAlign = align }
}

// WithPanelSubtitle sets the subtitle displayed in the panel footer.
func WithPanelSubtitle(subtitle geometry.RenderableType) PanelOption {
	return func(panel *Panel) { panel.Subtitle = subtitle }
}

// WithPanelSubtitleAlign sets the alignment of the subtitle.
func WithPanelSubtitleAlign(align geometry.AlignMethod) PanelOption {
	return func(panel *Panel) { panel.SubtitleAlign = align }
}

// WithPanelSafeBox sets whether box characters that don't display on legacy
// Windows terminals are substituted.
func WithPanelSafeBox(safeBox bool) PanelOption {
	return func(panel *Panel) { panel.SafeBox = &safeBox }
}

// WithPanelExpand sets whether the panel stretches to fill the console width.
func WithPanelExpand(expand bool) PanelOption {
	return func(panel *Panel) { panel.Expand = expand }
}

// WithPanelStyle sets the style of the panel (border and contents).
func WithPanelStyle(style geometry.StyleType) PanelOption {
	return func(panel *Panel) { panel.Style = style }
}

// WithPanelBorderStyle sets the style of the border.
func WithPanelBorderStyle(borderStyle geometry.StyleType) PanelOption {
	return func(panel *Panel) { panel.BorderStyle = borderStyle }
}

// WithPanelWidth sets the width of the panel.
func WithPanelWidth(width int) PanelOption {
	return func(panel *Panel) { panel.Width = &width }
}

// WithPanelHeight sets the height of the panel.
func WithPanelHeight(height int) PanelOption {
	return func(panel *Panel) { panel.Height = &height }
}

// WithPanelPadding sets the padding around the panel content.
func WithPanelPadding(padding paddingpkg.PaddingDimensions) PanelOption {
	return func(panel *Panel) { panel.Padding = padding }
}

// WithPanelHighlight enables or disables automatic highlighting of a string
// panel title.
func WithPanelHighlight(highlight bool) PanelOption {
	return func(panel *Panel) { panel.Highlight = highlight }
}

// NewPanel creates a Panel around renderable. The defaults mirror Python's
// Panel: a rounded box, no title or subtitle, centered title and subtitle,
// expand=true, style "none", border_style "none", padding (0, 1) and no
// highlighting.
func NewPanel(renderable geometry.RenderableType, opts ...PanelOption) *Panel {
	panel := &Panel{
		Renderable:    renderable,
		Box:           boxpkg.ROUNDED,
		TitleAlign:    geometry.AlignCenter,
		SubtitleAlign: geometry.AlignCenter,
		Expand:        true,
		Style:         "none",
		BorderStyle:   "none",
		Padding:       [2]int{0, 1},
	}
	for _, option := range opts {
		if option != nil {
			option(panel)
		}
	}
	return panel
}

// NewPanelFit creates a Panel that is sized to fit its contents (expand is
// false). It mirrors the Panel.fit classmethod.
func NewPanelFit(renderable geometry.RenderableType, opts ...PanelOption) *Panel {
	panel := NewPanel(renderable, opts...)
	panel.Expand = false
	return panel
}

// panelTitleText prepares a panel title or subtitle like Panel._title: strings
// are parsed as markup, Text values are copied, newlines become spaces, text is
// not wrapped, tabs are expanded and the text is padded by one space on each
// side. It returns nil for a falsy title.
func PanelTitleText(title geometry.RenderableType) *core.Text { //nolint:revive // established public API name
	if !core.Truthy(title) {
		return nil
	}
	var titleText *core.Text
	switch value := title.(type) {
	case string:
		parsed, err := core.TextFromMarkup(value)
		if err != nil {
			panic(err)
		}
		titleText = parsed
	case *core.Text:
		titleText = value.Copy()
	case core.Text:
		titleText = value.Copy()
	default:
		panic(fmt.Sprintf("rich: panel title must be a string or *Text, got %T", title))
	}
	titleText.SetEnd("")
	titleText.SetPlain(strings.ReplaceAll(titleText.Plain(), "\n", " "))
	noWrap := true
	titleText.SetNoWrap(&noWrap)
	titleText.ExpandTabs()
	titleText.Pad(1)
	return titleText
}

// panelAlignText aligns a title or subtitle within width, filling the excess
// space with the given border character. It mirrors the align_text helper
// inside Panel.__rich_console__.
func PanelAlignText(console core.Console, text *core.Text, width int, align geometry.AlignMethod, character string, style stylepkg.Style) *core.Text { //nolint:revive // established public API name
	aligned := text.Copy()
	aligned.Truncate(width)
	excessSpace := width - cells.CellLen(aligned.Plain())
	if core.TextStyleTruthy(aligned.Style()) {
		aligned.Stylize(console.GetStyle(aligned.Style()))
	}
	if excessSpace != 0 {
		noWrap := true
		switch align {
		case geometry.AlignLeft:
			return core.TextAssemble([]any{
				aligned,
				core.TextPart{Text: core.TextPyRepeat(character, excessSpace), Style: style},
			}, core.WithTextNoWrap(noWrap), core.WithTextEnd(""))
		case geometry.AlignCenter:
			left := py.FloorDivInt(excessSpace, 2)
			return core.TextAssemble([]any{
				core.TextPart{Text: core.TextPyRepeat(character, left), Style: style},
				aligned,
				core.TextPart{Text: core.TextPyRepeat(character, excessSpace-left), Style: style},
			}, core.WithTextNoWrap(noWrap), core.WithTextEnd(""))
		default:
			return core.TextAssemble([]any{
				core.TextPart{Text: core.TextPyRepeat(character, excessSpace), Style: style},
				aligned,
			}, core.WithTextNoWrap(noWrap), core.WithTextEnd(""))
		}
	}
	return aligned
}

// Render implements [Renderable] and mirrors Panel.__rich_console__.
func (p Panel) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	padTop, padRight, padBottom, padLeft := paddingpkg.UnpackPadding(p.Padding)
	renderable := p.Renderable
	if padTop != 0 || padRight != 0 || padBottom != 0 || padLeft != 0 {
		renderable = paddingpkg.NewPadding(p.Renderable, [4]int{padTop, padRight, padBottom, padLeft})
	}
	style := console.GetStyle(p.Style)
	borderBase := console.GetStyle(p.BorderStyle)
	borderStyle := style.Add(&borderBase)
	width := options.MaxWidth
	if p.Width != nil && *p.Width < width {
		width = *p.Width
	}

	safeBox := console.SafeBoxEnabled()
	if p.SafeBox != nil {
		safeBox = *p.SafeBox
	}
	box := p.Box.Substitute(options, safeBox)

	titleText := PanelTitleText(p.Title)
	if titleText != nil {
		titleText.StylizeBefore(borderStyle)
	}

	var childWidth int
	if p.Expand {
		childWidth = width - 2
	} else {
		measureOptions := options.UpdateWidth(width - 2)
		childWidth = console.Measure(renderable, &measureOptions).Maximum
	}
	var childHeight *int
	if p.Height != nil && *p.Height != 0 {
		childHeight = p.Height
	} else if options.Height != nil && *options.Height != 0 {
		childHeight = options.Height
	}
	if childHeight != nil {
		height := *childHeight - 2
		childHeight = &height
	}
	if titleText != nil {
		childWidth = min(options.MaxWidth-2, max(childWidth, titleText.CellLen()+2))
	}
	width = childWidth + 2

	highlight := p.Highlight
	childOptions := options.Update(
		geometry.WithOptionsWidth(childWidth),
		geometry.WithOptionsHeight(childHeight),
		geometry.WithOptionsHighlight(&highlight),
	)
	lines := console.RenderLines(renderable, &childOptions, core.WithRenderLinesStyle(style))

	border := borderStyle
	lineStart := core.Segment{Text: box.MidLeft, Style: &border}
	lineEnd := core.Segment{Text: box.MidRight, Style: &border}
	newLine := core.Line()
	segments := make([]core.Segment, 0, len(lines)*3+8)

	if titleText == nil || width <= 4 {
		segments = append(segments, core.Segment{Text: box.GetTop([]int{width - 2}), Style: &border})
	} else {
		titleText = PanelAlignText(console, titleText, width-4, p.TitleAlign, box.Top, borderStyle)
		segments = append(segments, core.Segment{Text: box.TopLeft + box.Top, Style: &border})
		titleOptions := childOptions.UpdateWidth(width - 4)
		segments = append(segments, console.Render(titleText, &titleOptions)...)
		segments = append(segments, core.Segment{Text: box.Top + box.TopRight, Style: &border})
	}
	segments = append(segments, newLine)
	for _, line := range lines {
		segments = append(segments, lineStart)
		segments = append(segments, line...)
		segments = append(segments, lineEnd)
		segments = append(segments, newLine)
	}

	subtitleText := PanelTitleText(p.Subtitle)
	if subtitleText != nil {
		subtitleText.StylizeBefore(borderStyle)
	}
	if subtitleText == nil || width <= 4 {
		segments = append(segments, core.Segment{Text: box.GetBottom([]int{width - 2}), Style: &border})
	} else {
		subtitleText = PanelAlignText(console, subtitleText, width-4, p.SubtitleAlign, box.Bottom, borderStyle)
		segments = append(segments, core.Segment{Text: box.BottomLeft + box.Bottom, Style: &border})
		subtitleOptions := childOptions.UpdateWidth(width - 4)
		segments = append(segments, console.Render(subtitleText, &subtitleOptions)...)
		segments = append(segments, core.Segment{Text: box.Bottom + box.BottomRight, Style: &border})
	}
	segments = append(segments, newLine)
	return segments
}

// Measure implements [Measurable] and mirrors Panel.__rich_measure__.
func (p Panel) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	title := PanelTitleText(p.Title)
	_, right, _, left := paddingpkg.UnpackPadding(p.Padding)
	paddingWidth := left + right
	renderables := []geometry.RenderableType{p.Renderable}
	if title != nil {
		renderables = append(renderables, title)
	}
	var width int
	if p.Width == nil {
		measureOptions := options.UpdateWidth(options.MaxWidth - paddingWidth - 2)
		width = core.MeasureRenderables(console, measureOptions, renderables...).Maximum + paddingWidth + 2
	} else {
		width = *p.Width
	}
	return core.Measurement{Minimum: width, Maximum: width}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (p Panel) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), p, include, exclude)
}

var (
	_ core.Renderable = Panel{}
	_ core.Measurable = Panel{}
)
