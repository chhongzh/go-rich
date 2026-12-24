package tree

import (
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/jupyter"
	stylepkg "github.com/chhongzh/go-rich/style"
	"github.com/chhongzh/go-rich/styled"
)

// Tree guide lines used when the console encoding is not UTF-8. They mirror
// Tree.ASCII_GUIDES in rich.tree: blank, vertical, fork and end guides.
var TreeASCIIGuides = [4]string{"    ", "|   ", "+-- ", "`-- "}

// TreeGuides are the Unicode guide lines used by [Tree]. The first row is
// the default, the second is used for bold guide styles and the third for
// doubly underlined guide styles. They mirror Tree.TREE_GUIDES in rich.tree.
var TreeGuides = [3][4]string{
	{"    ", "│   ", "├── ", "└── "},
	{"    ", "┃   ", "┣━━ ", "┗━━ "},
	{"    ", "║   ", "╠══ ", "╚══ "},
}

// Tree is a renderable for a tree structure. It mirrors rich.tree.Tree.
//
// TreeNode is an alias for Tree.
type Tree struct {
	// Label is the renderable or string for the tree label.
	Label geometry.RenderableType
	// Style is the style of this tree (default "tree").
	Style geometry.StyleType
	// GuideStyle is the style of the guide lines (default "tree.line").
	GuideStyle geometry.StyleType
	// Children are the child trees.
	Children []*Tree
	// Expanded controls whether children are displayed (default true).
	Expanded bool
	// Highlight enables highlighting of string labels (default false).
	Highlight bool
	// HideRoot hides the root node (default false).
	HideRoot bool
}

// TreeNode is an alias for [Tree]. Upstream rich has no separate node type.
//
//nolint:revive // Exported name is part of the public API.
type TreeNode = Tree

// TreeOption configures a [Tree] created with [NewTree] or [Tree.Add].
//
//nolint:revive // Exported name is part of the public API.
type TreeOption func(*TreeOptions)

// TreeOptions holds the options of a [Tree].
//
//nolint:revive // Exported name is part of the public API.
type TreeOptions struct {
	style            geometry.StyleType
	styleSet         bool
	guideStyle       geometry.StyleType
	guideStyleSet    bool
	expanded         bool
	expandedSet      bool
	highlight        bool
	highlightSet     bool
	inheritHighlight bool
	hideRoot         bool
}

// WithTreeStyle sets the tree style (Python's style argument).
func WithTreeStyle(style geometry.StyleType) TreeOption {
	return func(options *TreeOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithTreeGuideStyle sets the guide line style (Python's guide_style
// argument).
func WithTreeGuideStyle(style geometry.StyleType) TreeOption {
	return func(options *TreeOptions) {
		options.guideStyle = style
		options.guideStyleSet = true
	}
}

// WithTreeExpanded controls whether children are displayed (Python's expanded
// argument, default true).
func WithTreeExpanded(expanded bool) TreeOption {
	return func(options *TreeOptions) {
		options.expanded = expanded
		options.expandedSet = true
	}
}

// WithTreeHighlight enables highlighting of string labels (Python's
// highlight argument, default false).
func WithTreeHighlight(highlight bool) TreeOption {
	return func(options *TreeOptions) {
		options.highlight = highlight
		options.highlightSet = true
	}
}

// WithTreeInheritHighlight makes a child added with [Tree.Add] inherit its
// parent's highlight setting, mirroring Python's highlight=None.
func WithTreeInheritHighlight() TreeOption {
	return func(options *TreeOptions) { options.inheritHighlight = true }
}

// WithTreeHideRoot hides the root node (Python's hide_root argument, default
// false).
func WithTreeHideRoot(hideRoot bool) TreeOption {
	return func(options *TreeOptions) { options.hideRoot = hideRoot }
}

// NewTree creates a Tree with the given label. It mirrors Tree.__init__: the
// defaults are style "tree", guide_style "tree.line", expanded true,
// highlight false and hide_root false.
func NewTree(label geometry.RenderableType, opts ...TreeOption) *Tree {
	options := TreeOptions{
		style:      "tree",
		guideStyle: "tree.line",
		expanded:   true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return &Tree{
		Label:      label,
		Style:      options.style,
		GuideStyle: options.guideStyle,
		Expanded:   options.expanded,
		Highlight:  options.highlight,
		HideRoot:   options.hideRoot,
	}
}

// Add adds a child tree and returns it so it may be further modified. It
// mirrors Tree.add.
//
// By default the child inherits the parent's style and guide style, starts
// expanded, and has highlight disabled (Python's highlight default is False;
// use [WithTreeInheritHighlight] to inherit the parent's setting).
func (t *Tree) Add(label geometry.RenderableType, opts ...TreeOption) *Tree {
	options := TreeOptions{
		style:      t.Style,
		guideStyle: t.GuideStyle,
		expanded:   true,
		highlight:  false,
		hideRoot:   false,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	highlight := options.highlight
	if options.inheritHighlight && !options.highlightSet {
		highlight = t.Highlight
	}
	node := &Tree{
		Label:      label,
		Style:      options.style,
		GuideStyle: options.guideStyle,
		Expanded:   options.expanded,
		Highlight:  highlight,
	}
	t.Children = append(t.Children, node)
	return node
}

// AddLeaf adds a child tree without children and returns it. It is a Go
// convenience equivalent to Add.
func (t *Tree) AddLeaf(label geometry.RenderableType, opts ...TreeOption) *Tree {
	return t.Add(label, opts...)
}

// Expand marks the tree as expanded.
func (t *Tree) Expand() { t.Expanded = true }

// Collapse marks the tree as collapsed.
func (t *Tree) Collapse() { t.Expanded = false }

// Toggle flips the expanded state of the tree.
func (t *Tree) Toggle() { t.Expanded = !t.Expanded }

// IsExpanded reports whether the tree is expanded.
func (t *Tree) IsExpanded() bool { return t.Expanded }

// ExpandAll marks this tree and all of its descendants as expanded.
func (t *Tree) ExpandAll() {
	t.Expanded = true
	for _, child := range t.Children {
		child.ExpandAll()
	}
}

// CollapseAll marks this tree and all of its descendants as collapsed.
func (t *Tree) CollapseAll() {
	t.Expanded = false
	for _, child := range t.Children {
		child.CollapseAll()
	}
}

// Remove removes the first occurrence of child from this tree's children,
// reporting whether it was found.
func (t *Tree) Remove(child *Tree) bool {
	for index, candidate := range t.Children {
		if candidate == child {
			t.Children = append(t.Children[:index], t.Children[index+1:]...)
			return true
		}
	}
	return false
}

// treeIterator iterates over a slice of child trees, reporting whether each
// node is the last in the slice (Python's loop_last).
type treeIterator struct {
	nodes []*Tree
	index int
}

// next returns the next node, whether it is the last one, and whether a node
// was available.
func (it *treeIterator) next() (last bool, node *Tree, ok bool) {
	if it.index >= len(it.nodes) {
		return false, nil, false
	}
	node = it.nodes[it.index]
	last = it.index == len(it.nodes)-1
	it.index++
	return last, node, true
}

// treeStyleOrNull returns the style, or the null style when it is nil or
// null. It mirrors Python's `style or Style.null()`.
func treeStyleOrNull(style *stylepkg.Style) stylepkg.Style {
	if style == nil || style.IsNull() {
		return stylepkg.NullStyle()
	}
	return *style
}

// tree guide indices (Python's SPACE, CONTINUE, FORK, END).
const (
	treeSpace = iota
	treeContinue
	treeFork
	treeEnd
)

// treeGuideSegment returns the guide line segment for index in the given style.
func treeGuideSegment(index int, style stylepkg.Style, options geometry.ConsoleOptions) core.Segment {
	var line string
	if options.AsciiOnly() {
		line = TreeASCIIGuides[index]
	} else {
		guide := 0
		if stylepkg.StyleBoolTrue(style.Bold) {
			guide = 1
		} else if stylepkg.StyleBoolTrue(style.Underline2) {
			guide = 2
		}
		if options.LegacyWindows {
			guide = 0
		}
		line = TreeGuides[guide][index]
	}
	styleCopy := style
	return core.Segment{Text: line, Style: &styleCopy}
}

// treeRenderPrefix returns a copy of levels from start and its total width.
func treeRenderPrefix(levels []core.Segment, start int) ([]core.Segment, int) {
	if start >= len(levels) {
		return nil, 0
	}
	prefix := append([]core.Segment(nil), levels[start:]...)
	prefixWidth := 0
	for _, level := range prefix {
		prefixWidth += level.CellLength()
	}
	return prefix, prefixWidth
}

// appendTreeLabelLines appends the rendered label lines, each preceded by the
// guide prefix.
func appendTreeLabelLines(segments []core.Segment, renderableLines [][]core.Segment, prefix []core.Segment, style stylepkg.Style, last bool, newLine core.Segment, options geometry.ConsoleOptions, removeGuideStyles stylepkg.Style) []core.Segment {
	for first, line := range renderableLines {
		if len(prefix) > 0 {
			backgroundStyle := style.BackgroundStyle()
			segments = append(segments, core.ApplyStyle(prefix, &backgroundStyle, &removeGuideStyles)...)
		}
		segments = append(segments, line...)
		segments = append(segments, newLine)
		if first == 0 && len(prefix) > 0 {
			guideIndex := treeContinue
			if last {
				guideIndex = treeSpace
			}
			prefix[len(prefix)-1] = treeGuideSegment(guideIndex, treeStyleOrNull(prefix[len(prefix)-1].Style), options)
		}
	}
	return segments
}

// treeStartLevel returns the first guide level shown for the node labels.
func (t *Tree) treeStartLevel() int {
	if t.HideRoot {
		return 2
	}
	return 1
}

// Render implements [Renderable] and mirrors Tree.__rich_console__.
func (t *Tree) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	segments := make([]core.Segment, 0)
	stack := make([]*treeIterator, 0)
	push := func(it *treeIterator) { stack = append(stack, it) }
	pop := func() *treeIterator {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return it
	}
	newLine := core.Line()

	nullStyle := stylepkg.NullStyle()
	guideStyle := console.GetStyle(t.GuideStyle, stylepkg.NullStyle())
	if guideStyle.IsNull() {
		guideStyle = nullStyle
	}

	levels := []core.Segment{treeGuideSegment(treeContinue, guideStyle, options)}
	push(&treeIterator{nodes: []*Tree{t}})

	guideStyleStack := stylepkg.NewStyleStack(console.GetStyle(t.GuideStyle))
	styleStack := stylepkg.NewStyleStack(console.GetStyle(t.Style))
	removeGuideStyles := stylepkg.NewStyle(stylepkg.WithBold(false), stylepkg.WithUnderline2(false))

	depth := 0
	for len(stack) > 0 {
		stackNode := pop()
		last, node, ok := stackNode.next()
		if !ok {
			levels = levels[:len(levels)-1]
			if len(levels) > 0 {
				guideStyle = treeStyleOrNull(levels[len(levels)-1].Style)
				levels[len(levels)-1] = treeGuideSegment(treeFork, guideStyle, options)
				_, _ = guideStyleStack.Pop()
				_, _ = styleStack.Pop()
			}
			continue
		}
		push(stackNode)
		if last {
			levels[len(levels)-1] = treeGuideSegment(treeEnd, treeStyleOrNull(levels[len(levels)-1].Style), options)
		}

		nodeGuideStyle := console.GetStyle(node.GuideStyle)
		guideStyle = guideStyleStack.Current().Add(&nodeGuideStyle)
		nodeStyle := console.GetStyle(node.Style)
		style := styleStack.Current().Add(&nodeStyle)

		// Python's list slicing copies, so mutating prefix below must not
		// change levels.
		prefix, prefixWidth := treeRenderPrefix(levels, t.treeStartLevel())

		highlight := t.Highlight
		renderOptions := options.Update(
			geometry.WithOptionsWidth(options.MaxWidth-prefixWidth),
			geometry.WithOptionsHighlight(&highlight),
			geometry.WithOptionsHeight(nil),
		)
		renderableLines := console.RenderLines(
			styled.NewStyled(node.Label, style),
			&renderOptions,
			core.WithRenderLinesPad(options.Justify != nil),
		)

		if depth != 0 || !t.HideRoot {
			segments = appendTreeLabelLines(segments, renderableLines, prefix, style, last, newLine, options, removeGuideStyles)
		}

		if node.Expanded && len(node.Children) > 0 {
			guideIndex := treeContinue
			if last {
				guideIndex = treeSpace
			}
			levels[len(levels)-1] = treeGuideSegment(guideIndex, treeStyleOrNull(levels[len(levels)-1].Style), options)
			childGuide := treeFork
			if len(node.Children) == 1 {
				childGuide = treeEnd
			}
			levels = append(levels, treeGuideSegment(childGuide, guideStyle, options))
			styleStack.Push(console.GetStyle(node.Style))
			guideStyleStack.Push(console.GetStyle(node.GuideStyle))
			push(&treeIterator{nodes: node.Children})
			depth++
		}
	}
	return segments
}

// Measure implements [Measurable] and mirrors Tree.__rich_measure__.
func (t *Tree) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	stack := []*treeIterator{{nodes: []*Tree{t}}}
	minimum := 0
	maximum := 0
	level := 0
	for len(stack) > 0 {
		iterTree := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		_, tree, ok := iterTree.next()
		if !ok {
			level--
			continue
		}
		stack = append(stack, iterTree)
		measurement := core.Measurement{}.Get(console, options, tree.Label)
		indent := level * 4
		if measurement.Minimum+indent > minimum {
			minimum = measurement.Minimum + indent
		}
		if measurement.Maximum+indent > maximum {
			maximum = measurement.Maximum + indent
		}
		if tree.Expanded && len(tree.Children) > 0 {
			stack = append(stack, &treeIterator{nodes: tree.Children})
			level++
		}
	}
	return core.Measurement{Minimum: minimum, Maximum: maximum}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (t *Tree) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), t, include, exclude)
}

var (
	_ core.Renderable = (*Tree)(nil)
	_ core.Measurable = (*Tree)(nil)
)
