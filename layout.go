package rich

// Port of rich/layout.py.
//
// Layout divides a fixed height region in to rows or columns of sub-layouts.
// Layouts may be nested and named, and are rendered by dividing the console
// area according to each child's size, ratio and minimum size.

import (
	"fmt"
	"sort"
	"sync"
)

// LayoutRender is an individual layout render: the region a layout occupies
// and the rendered lines. It mirrors rich.layout.LayoutRender.
type LayoutRender struct {
	// Region is the region the layout occupies.
	Region Region
	// Render is the rendered lines of the layout.
	Render [][]Segment
}

// RegionMap maps each layout to its region. It mirrors rich.layout.RegionMap.
type RegionMap map[*Layout]Region

// RenderMap maps each layout to its render. It mirrors
// rich.layout.RenderMap.
type RenderMap map[*Layout]LayoutRender

// LayoutError is a layout related error. It mirrors rich.layout.LayoutError.
type LayoutError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *LayoutError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// NoSplitter is raised when a requested splitter does not exist. It mirrors
// rich.layout.NoSplitter.
type NoSplitter struct {
	LayoutError
}

// Unwrap returns the embedded LayoutError so errors.As can match it.
func (e *NoSplitter) Unwrap() error {
	if e == nil {
		return nil
	}
	return &e.LayoutError
}

// LayoutSplit is a child layout paired with the region allocated to it. It
// mirrors the (Layout, Region) tuples yielded by Splitter.divide.
type LayoutSplit struct {
	// Layout is the child layout.
	Layout *Layout
	// Region is the region allocated to the child.
	Region Region
}

// Splitter divides a region amongst several child layouts. It mirrors
// rich.layout.Splitter.
type Splitter interface {
	// Name returns the name of the splitter ("row" or "column").
	Name() string
	// GetTreeIcon returns the icon (markup) used in Layout.Tree.
	GetTreeIcon() string
	// Divide divides region amongst children.
	Divide(children []*Layout, region Region) []LayoutSplit
}

// RowSplitter splits a layout region in to rows (children side by side). It
// mirrors rich.layout.RowSplitter.
type RowSplitter struct{}

// Name returns "row".
func (RowSplitter) Name() string { return "row" }

// GetTreeIcon returns the icon used in Layout.Tree.
func (RowSplitter) GetTreeIcon() string { return "[layout.tree.row]⬌" }

// Divide divides region horizontally amongst children using ratio_resolve.
func (RowSplitter) Divide(children []*Layout, region Region) []LayoutSplit {
	renderWidths := layoutRatioResolve(region.Width, children)
	result := make([]LayoutSplit, 0, len(children))
	offset := 0
	for index, child := range children {
		width := 0
		if index < len(renderWidths) {
			width = renderWidths[index]
		}
		result = append(result, LayoutSplit{
			Layout: child,
			Region: Region{X: region.X + offset, Y: region.Y, Width: width, Height: region.Height},
		})
		offset += width
	}
	return result
}

// ColumnSplitter splits a layout region in to columns (children stacked). It
// mirrors rich.layout.ColumnSplitter.
type ColumnSplitter struct{}

// Name returns "column".
func (ColumnSplitter) Name() string { return "column" }

// GetTreeIcon returns the icon used in Layout.Tree.
func (ColumnSplitter) GetTreeIcon() string { return "[layout.tree.column]⬍" }

// Divide divides region vertically amongst children using ratio_resolve.
func (ColumnSplitter) Divide(children []*Layout, region Region) []LayoutSplit {
	renderHeights := layoutRatioResolve(region.Height, children)
	result := make([]LayoutSplit, 0, len(children))
	offset := 0
	for index, child := range children {
		height := 0
		if index < len(renderHeights) {
			height = renderHeights[index]
		}
		result = append(result, LayoutSplit{
			Layout: child,
			Region: Region{X: region.X, Y: region.Y + offset, Width: region.Width, Height: height},
		})
		offset += height
	}
	return result
}

// layoutRatioResolve resolves the sizes of children within total using the
// ratio algorithm from rich._ratio.
func layoutRatioResolve(total int, children []*Layout) []int {
	edges := make([]RatioEdge, len(children))
	for index, child := range children {
		edges[index] = RatioEdge{
			Size:        child.Size,
			Ratio:       child.Ratio,
			MinimumSize: child.MinimumSize,
		}
	}
	return RatioResolve(total, edges)
}

// LayoutSplitters maps splitter names to constructors. It mirrors
// Layout.splitters.
var LayoutSplitters = map[string]func() Splitter{
	"row":    func() Splitter { return RowSplitter{} },
	"column": func() Splitter { return ColumnSplitter{} },
}

// Layout is a renderable to divide a fixed height in to rows or columns. It
// mirrors rich.layout.Layout.
//
//	renderable (RenderableType, optional): Renderable content, or nil for placeholder.
//	name (string, optional): Optional identifier for Layout.
//	size (int, optional): Optional fixed size of layout.
//	minimum_size (int, optional): Minimum size of layout. Defaults to 1.
//	ratio (int, optional): Optional ratio for flexible layout. Defaults to 1.
//	visible (bool, optional): Visibility of layout. Defaults to true.
type Layout struct {
	// Size is the optional fixed size of the layout.
	Size *int
	// MinimumSize is the minimum size of the layout.
	MinimumSize int
	// Ratio is the ratio used for flexible layout.
	Ratio int
	// Name is the optional identifier for the layout.
	Name string
	// Visible reports whether the layout is visible.
	Visible bool
	// Splitter is the splitter used to divide the layout between its children.
	Splitter Splitter

	renderable RenderableType
	children   []*Layout
	renderMap  RenderMap
	mu         sync.Mutex
}

// LayoutOption configures a [Layout] created with [NewLayout].
type LayoutOption func(*Layout)

// WithLayoutName sets the optional identifier for the layout (Python's name
// argument).
func WithLayoutName(name string) LayoutOption {
	return func(layout *Layout) { layout.Name = name }
}

// WithLayoutSize sets the fixed size of the layout (Python's size argument).
func WithLayoutSize(size int) LayoutOption {
	return func(layout *Layout) {
		value := size
		layout.Size = &value
	}
}

// WithLayoutMinimumSize sets the minimum size of the layout (Python's
// minimum_size argument, default 1).
func WithLayoutMinimumSize(minimumSize int) LayoutOption {
	return func(layout *Layout) { layout.MinimumSize = minimumSize }
}

// WithLayoutRatio sets the ratio for flexible layout (Python's ratio
// argument, default 1).
func WithLayoutRatio(ratio int) LayoutOption {
	return func(layout *Layout) { layout.Ratio = ratio }
}

// WithLayoutVisible sets the visibility of the layout (Python's visible
// argument, default true).
func WithLayoutVisible(visible bool) LayoutOption {
	return func(layout *Layout) { layout.Visible = visible }
}

// NewLayout creates a Layout with an optional renderable. It mirrors
// rich.layout.Layout.
func NewLayout(renderable RenderableType, opts ...LayoutOption) *Layout {
	layout := &Layout{
		MinimumSize: 1,
		Ratio:       1,
		Visible:     true,
		Splitter:    ColumnSplitter{},
	}
	for _, option := range opts {
		if option != nil {
			option(layout)
		}
	}
	if layoutTruthy(renderable) {
		layout.renderable = renderable
	} else {
		layout.renderable = &layoutPlaceholder{layout: layout}
	}
	return layout
}

// layoutTruthy reports whether a renderable is truthy in the Python sense.
func layoutTruthy(renderable RenderableType) bool {
	switch value := renderable.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case Text:
		return value.Len() > 0
	case *Text:
		return value != nil && value.Len() > 0
	}
	return true
}

// RichRepr implements [RichReprProvider], mirroring Layout.__rich_repr__.
func (l *Layout) RichRepr() []RichReprArg {
	var name any
	if l.Name != "" {
		name = l.Name
	}
	var size any
	if l.Size != nil {
		size = *l.Size
	}
	return []RichReprArg{
		NewRichReprDefault("name", name, nil),
		NewRichReprDefault("size", size, nil),
		NewRichReprDefault("minimum_size", l.MinimumSize, 1),
		NewRichReprDefault("ratio", l.Ratio, 1),
	}
}

// Repr returns the Python repr of the layout, e.g. "Layout(name='root')". It
// mirrors the repr generated by the @rich_repr decorator.
func (l *Layout) Repr() string {
	return AutoRepr(l)
}

// String implements fmt.Stringer with the same representation as
// [Layout.Repr].
func (l *Layout) String() string {
	return l.Repr()
}

// Renderable returns the layout renderable: the layout itself when it has
// children, otherwise the renderable it was given. It mirrors
// Layout.renderable.
func (l *Layout) Renderable() RenderableType {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.children) > 0 {
		return l
	}
	return l.renderable
}

// Children returns the visible layout children. It mirrors Layout.children.
func (l *Layout) Children() []*Layout {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.visibleChildrenLocked()
}

// visibleChildrenLocked returns the visible children; l.mu must be held.
func (l *Layout) visibleChildrenLocked() []*Layout {
	visible := make([]*Layout, 0, len(l.children))
	for _, child := range l.children {
		if child.Visible {
			visible = append(visible, child)
		}
	}
	return visible
}

// Map returns a map of the last render. It mirrors Layout.map.
func (l *Layout) Map() RenderMap {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.renderMap
}

// Get returns a named layout, or nil if it doesn't exist. It mirrors
// Layout.get.
func (l *Layout) Get(name string) *Layout {
	if l.Name == name {
		return l
	}
	for _, child := range l.children {
		if named := child.Get(name); named != nil {
			return named
		}
	}
	return nil
}

// GetItem returns the named layout, panicking if it does not exist. It mirrors
// Layout.__getitem__ (which raises KeyError).
func (l *Layout) GetItem(name string) *Layout {
	layout := l.Get(name)
	if layout == nil {
		panic(fmt.Errorf("No layout with name %s", colorPyRepr(name)))
	}
	return layout
}

// layoutSummary renders the two-cell grid used by Layout.Tree: the splitter
// icon followed by one space and the pretty printed layout. It mirrors
// Table.grid(padding=(0, 1, 0, 0)) with the row (icon, text).
type layoutSummary struct {
	icon string
	text RenderableType
}

// Render implements [Renderable].
func (s layoutSummary) Render(console *Console, options ConsoleOptions) []Segment {
	iconLines := console.RenderLines(s.icon, &options, WithRenderLinesPad(false))
	textLines := console.RenderLines(s.text, &options, WithRenderLinesPad(false))

	iconWidth := 0
	for _, line := range iconLines {
		if width := GetLineLength(line); width > iconWidth {
			iconWidth = width
		}
	}
	textWidth := 0
	for _, line := range textLines {
		if width := GetLineLength(line); width > textWidth {
			textWidth = width
		}
	}
	height := max(len(iconLines), len(textLines))
	if height == 0 {
		height = 1
	}
	iconLines = AlignTop(iconLines, iconWidth, height, nil)
	iconLines = SetShape(iconLines, iconWidth, WithSegmentHeight(height))
	textLines = AlignTop(textLines, textWidth, height, nil)
	textLines = SetShape(textLines, textWidth, WithSegmentHeight(height))

	newLine := Line()
	segments := make([]Segment, 0)
	for row := 0; row < height; row++ {
		segments = append(segments, iconLines[row]...)
		segments = append(segments, Segment{Text: " "})
		segments = append(segments, textLines[row]...)
		if row < height-1 {
			segments = append(segments, newLine)
		}
	}
	return segments
}

// Measure implements [Measurable].
func (s layoutSummary) Measure(console *Console, options ConsoleOptions) Measurement {
	icon := Measurement{}.Get(console, options, console.RenderStr(s.icon))
	text := Measurement{}.Get(console, options, s.text)
	return Measurement{Minimum: icon.Minimum + 1 + text.Minimum, Maximum: icon.Maximum + 1 + text.Maximum}
}

// Tree returns a tree renderable to show the layout structure. It mirrors
// Layout.tree.
func (l *Layout) Tree() *Tree {
	summary := func(layout *Layout) RenderableType {
		var text RenderableType = NewPretty(layout)
		if !layout.Visible {
			text = NewStyled(NewPretty(layout), "dim")
		}
		return layoutSummary{icon: layout.Splitter.GetTreeIcon(), text: text}
	}
	tree := NewTree(
		summary(l),
		WithTreeGuideStyle(fmt.Sprintf("layout.tree.%s", l.Splitter.Name())),
		WithTreeHighlight(true),
	)
	var recurse func(tree *Tree, layout *Layout)
	recurse = func(tree *Tree, layout *Layout) {
		for _, child := range layout.children {
			recurse(
				tree.Add(
					summary(child),
					WithTreeGuideStyle(fmt.Sprintf("layout.tree.%s", child.Splitter.Name())),
				),
				child,
			)
		}
	}
	recurse(tree, l)
	return tree
}

// LayoutSplitOption configures [Layout.Split].
type LayoutSplitOption func(*layoutSplitOptions)

type layoutSplitOptions struct {
	splitter any
}

// WithLayoutSplitter sets the splitter used by [Layout.Split]. It accepts a
// [Splitter] or the name of a splitter ("row" or "column"). The default is
// "column".
func WithLayoutSplitter(splitter any) LayoutSplitOption {
	return func(options *layoutSplitOptions) { options.splitter = splitter }
}

// Split splits the layout in to multiple sub-layouts. Each layout may be a
// *Layout or any renderable (which is wrapped in a Layout). It mirrors
// Layout.split.
func (l *Layout) Split(layouts []any, opts ...LayoutSplitOption) {
	options := layoutSplitOptions{splitter: "column"}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	splitter, err := resolveLayoutSplitter(options.splitter)
	if err != nil {
		panic(err)
	}
	newLayouts := make([]*Layout, 0, len(layouts))
	for _, item := range layouts {
		newLayouts = append(newLayouts, layoutFromAny(item))
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Splitter = splitter
	l.children = newLayouts
}

// resolveLayoutSplitter resolves a Splitter or splitter name.
func resolveLayoutSplitter(splitter any) (Splitter, error) {
	if splitter == nil {
		return ColumnSplitter{}, nil
	}
	if value, ok := splitter.(Splitter); ok {
		return value, nil
	}
	if name, ok := splitter.(string); ok {
		if constructor, found := LayoutSplitters[name]; found {
			return constructor(), nil
		}
		return nil, &NoSplitter{LayoutError: LayoutError{Message: fmt.Sprintf("No splitter called %s", colorPyRepr(name))}}
	}
	return nil, &NoSplitter{LayoutError: LayoutError{Message: fmt.Sprintf("No splitter called %v", splitter)}}
}

// layoutFromAny returns item if it is a *Layout, otherwise wraps it in a new
// Layout.
func layoutFromAny(item any) *Layout {
	if layout, ok := item.(*Layout); ok {
		return layout
	}
	return NewLayout(item)
}

// AddSplit adds a new layout (or layouts) to an existing split. It mirrors
// Layout.add_split.
func (l *Layout) AddSplit(layouts ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, item := range layouts {
		l.children = append(l.children, layoutFromAny(item))
	}
}

// SplitRow splits the layout in to a row (layouts side by side). It mirrors
// Layout.split_row.
func (l *Layout) SplitRow(layouts ...any) {
	l.Split(layouts, WithLayoutSplitter("row"))
}

// SplitColumn splits the layout in to a column (layouts stacked on top of
// each other). It mirrors Layout.split_column.
func (l *Layout) SplitColumn(layouts ...any) {
	l.Split(layouts, WithLayoutSplitter("column"))
}

// Unsplit resets splits to the initial state. It mirrors Layout.unsplit.
func (l *Layout) Unsplit() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.children = nil
}

// Update updates the renderable. It mirrors Layout.update.
func (l *Layout) Update(renderable RenderableType) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.renderable = renderable
}

// RefreshScreen refreshes a sub-layout. It mirrors Layout.refresh_screen.
func (l *Layout) RefreshScreen(console *Console, layoutName string) {
	layout := l.GetItem(layoutName)
	l.mu.Lock()
	render, ok := l.renderMap[layout]
	l.mu.Unlock()
	if !ok {
		panic(fmt.Errorf("layout %s has not been rendered", layoutName))
	}
	region := render.Region
	options := console.Options().UpdateDimensions(region.Width, region.Height)
	lines := console.RenderLines(layout, &options)
	l.mu.Lock()
	if l.renderMap == nil {
		l.renderMap = make(RenderMap)
	}
	l.renderMap[layout] = LayoutRender{Region: region, Render: lines}
	l.mu.Unlock()
	console.UpdateScreenLines(lines, region.X, region.Y)
}

// layoutRegionEntry is a layout paired with its region, in render order.
type layoutRegionEntry struct {
	layout *Layout
	region Region
}

// makeRegionMap creates a list that maps layout on to Region, sorted by
// region. It mirrors Layout._make_region_map.
func (l *Layout) makeRegionMap(width, height int) []layoutRegionEntry {
	stack := []layoutRegionEntry{{layout: l, region: Region{X: 0, Y: 0, Width: width, Height: height}}}
	layoutRegions := make([]layoutRegionEntry, 0)
	for len(stack) > 0 {
		entry := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		layoutRegions = append(layoutRegions, entry)
		children := entry.layout.Children()
		if len(children) > 0 {
			for _, split := range entry.layout.Splitter.Divide(children, entry.region) {
				stack = append(stack, layoutRegionEntry{layout: split.Layout, region: split.Region})
			}
		}
	}
	sort.SliceStable(layoutRegions, func(i, j int) bool {
		return layoutRegionLess(layoutRegions[i].region, layoutRegions[j].region)
	})
	return layoutRegions
}

// layoutRegionLess compares regions like Python namedtuple ordering.
func layoutRegionLess(a, b Region) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	if a.Y != b.Y {
		return a.Y < b.Y
	}
	if a.Width != b.Width {
		return a.Width < b.Width
	}
	return a.Height < b.Height
}

// layoutRenderEntry is a layout render in render order.
type layoutRenderEntry struct {
	layout *Layout
	render LayoutRender
}

// renderEntries renders the sub-layouts and returns them in region order.
func (l *Layout) renderEntries(console *Console, options ConsoleOptions) []layoutRenderEntry {
	renderWidth := options.MaxWidth
	renderHeight := console.Height()
	if options.Height != nil {
		renderHeight = *options.Height
	}
	regionMap := l.makeRegionMap(renderWidth, renderHeight)
	entries := make([]layoutRenderEntry, 0)
	for _, entry := range regionMap {
		if len(entry.layout.Children()) > 0 {
			continue
		}
		region := entry.region
		childOptions := options.UpdateDimensions(region.Width, region.Height)
		lines := console.RenderLines(entry.layout.Renderable(), &childOptions)
		entries = append(entries, layoutRenderEntry{
			layout: entry.layout,
			render: LayoutRender{Region: region, Render: lines},
		})
	}
	return entries
}

// RenderMap renders the sub-layouts. It mirrors Layout.render and returns a
// map that maps Layout on to a LayoutRender (region and lines).
func (l *Layout) RenderMap(console *Console, options ConsoleOptions) RenderMap {
	entries := l.renderEntries(console, options)
	renderMap := make(RenderMap, len(entries))
	for _, entry := range entries {
		renderMap[entry.layout] = entry.render
	}
	return renderMap
}

// Render implements [Renderable]. It mirrors Layout.__rich_console__.
func (l *Layout) Render(console *Console, options ConsoleOptions) []Segment {
	width := options.MaxWidth
	if width == 0 {
		width = console.Width()
	}
	height := console.Height()
	if options.Height != nil && *options.Height != 0 {
		height = *options.Height
	}
	if height < 0 {
		height = 0
	}
	renderOptions := options.UpdateDimensions(width, height)
	entries := l.renderEntries(console, renderOptions)
	renderMap := make(RenderMap, len(entries))
	for _, entry := range entries {
		renderMap[entry.layout] = entry.render
	}
	l.mu.Lock()
	l.renderMap = renderMap
	l.mu.Unlock()

	layoutLines := make([][]Segment, height)
	for _, entry := range entries {
		region := entry.render.Region
		lines := entry.render.Render
		for row, line := range lines {
			targetRow := region.Y + row
			if row >= region.Height || targetRow < 0 || targetRow >= height {
				continue
			}
			layoutLines[targetRow] = append(layoutLines[targetRow], line...)
		}
	}

	newLine := Line()
	segments := make([]Segment, 0)
	for _, layoutRow := range layoutLines {
		segments = append(segments, layoutRow...)
		segments = append(segments, newLine)
	}
	return segments
}

// layoutPlaceholder is an internal renderable used as a Layout placeholder. It
// mirrors rich.layout._Placeholder.
type layoutPlaceholder struct {
	layout *Layout
	style  StyleType
}

// Render implements [Renderable], mirroring _Placeholder.__rich_console__.
func (p *layoutPlaceholder) Render(console *Console, options ConsoleOptions) []Segment {
	width := options.MaxWidth
	height := options.Size.Height
	if options.Height != nil && *options.Height != 0 {
		height = *options.Height
	}
	layout := p.layout
	var title string
	if layout.Name != "" {
		title = fmt.Sprintf("%s (%d x %d)", colorPyRepr(layout.Name), width, height)
	} else {
		title = fmt.Sprintf("(%d x %d)", width, height)
	}
	titleText := NewText(title)
	NewReprHighlighter().Highlight(titleText)
	panel := NewPanel(
		NewAlignCenter(NewPretty(layout), WithAlignVertical(VerticalAlignMiddle)),
		WithPanelStyle(p.style),
		WithPanelTitle(titleText),
		WithPanelBorderStyle("blue"),
		WithPanelHeight(height),
	)
	return console.Render(panel, &options)
}

// Measure implements [Measurable] for the placeholder.
func (p *layoutPlaceholder) Measure(console *Console, options ConsoleOptions) Measurement {
	return Measurement{Minimum: 0, Maximum: options.MaxWidth}
}

// Compile-time interface checks.
var (
	_ Renderable       = (*Layout)(nil)
	_ RichReprProvider = (*Layout)(nil)
	_ Splitter         = RowSplitter{}
	_ Splitter         = ColumnSplitter{}
	_ Renderable       = layoutSummary{}
	_ Measurable       = layoutSummary{}
	_ Renderable       = (*layoutPlaceholder)(nil)
	_ Measurable       = (*layoutPlaceholder)(nil)
	_ error            = (*LayoutError)(nil)
	_ error            = (*NoSplitter)(nil)
)
