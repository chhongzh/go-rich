package rich

// Port of rich/tree.py.
//
// Tree is a renderable for a tree structure: a root label and child trees
// drawn with guide lines. The upstream Python module (rich 15.1.0) only
// defines the Tree class; the extra node-style helpers on Tree (AddLeaf,
// Expand, Collapse, Toggle, IsExpanded, ExpandAll, CollapseAll, Remove) and
// the TreeNode alias are Go convenience extensions for callers used to
// mutable tree nodes, and do not change rendering behavior.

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
	Label RenderableType
	// Style is the style of this tree (default "tree").
	Style StyleType
	// GuideStyle is the style of the guide lines (default "tree.line").
	GuideStyle StyleType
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
type TreeNode = Tree

// TreeOption configures a [Tree] created with [NewTree] or [Tree.Add].
type TreeOption func(*treeOptions)

type treeOptions struct {
	style            StyleType
	styleSet         bool
	guideStyle       StyleType
	guideStyleSet    bool
	expanded         bool
	expandedSet      bool
	highlight        bool
	highlightSet     bool
	inheritHighlight bool
	hideRoot         bool
}

// WithTreeStyle sets the tree style (Python's style argument).
func WithTreeStyle(style StyleType) TreeOption {
	return func(options *treeOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithTreeGuideStyle sets the guide line style (Python's guide_style
// argument).
func WithTreeGuideStyle(style StyleType) TreeOption {
	return func(options *treeOptions) {
		options.guideStyle = style
		options.guideStyleSet = true
	}
}

// WithTreeExpanded controls whether children are displayed (Python's expanded
// argument, default true).
func WithTreeExpanded(expanded bool) TreeOption {
	return func(options *treeOptions) {
		options.expanded = expanded
		options.expandedSet = true
	}
}

// WithTreeHighlight enables highlighting of string labels (Python's
// highlight argument, default false).
func WithTreeHighlight(highlight bool) TreeOption {
	return func(options *treeOptions) {
		options.highlight = highlight
		options.highlightSet = true
	}
}

// WithTreeInheritHighlight makes a child added with [Tree.Add] inherit its
// parent's highlight setting, mirroring Python's highlight=None.
func WithTreeInheritHighlight() TreeOption {
	return func(options *treeOptions) { options.inheritHighlight = true }
}

// WithTreeHideRoot hides the root node (Python's hide_root argument, default
// false).
func WithTreeHideRoot(hideRoot bool) TreeOption {
	return func(options *treeOptions) { options.hideRoot = hideRoot }
}

// NewTree creates a Tree with the given label. It mirrors Tree.__init__: the
// defaults are style "tree", guide_style "tree.line", expanded true,
// highlight false and hide_root false.
func NewTree(label RenderableType, opts ...TreeOption) *Tree {
	options := treeOptions{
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
func (t *Tree) Add(label RenderableType, opts ...TreeOption) *Tree {
	options := treeOptions{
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
func (t *Tree) AddLeaf(label RenderableType, opts ...TreeOption) *Tree {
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
func treeStyleOrNull(style *Style) Style {
	if style == nil || style.IsNull() {
		return NullStyle()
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

// Render implements [Renderable] and mirrors Tree.__rich_console__.
func (t *Tree) Render(console *Console, options ConsoleOptions) []Segment {
	segments := make([]Segment, 0)
	stack := make([]*treeIterator, 0)
	push := func(it *treeIterator) { stack = append(stack, it) }
	pop := func() *treeIterator {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return it
	}
	newLine := Line()

	nullStyle := NullStyle()
	guideStyle := console.GetStyle(t.GuideStyle, NullStyle())
	if guideStyle.IsNull() {
		guideStyle = nullStyle
	}

	makeGuide := func(index int, style Style) Segment {
		var line string
		if options.AsciiOnly() {
			line = TreeASCIIGuides[index]
		} else {
			guide := 0
			if styleBoolTrue(style.Bold) {
				guide = 1
			} else if styleBoolTrue(style.Underline2) {
				guide = 2
			}
			if options.LegacyWindows {
				guide = 0
			}
			line = TreeGuides[guide][index]
		}
		styleCopy := style
		return Segment{Text: line, Style: &styleCopy}
	}

	levels := []Segment{makeGuide(treeContinue, guideStyle)}
	push(&treeIterator{nodes: []*Tree{t}})

	guideStyleStack := NewStyleStack(console.GetStyle(t.GuideStyle))
	styleStack := NewStyleStack(console.GetStyle(t.Style))
	removeGuideStyles := NewStyle(WithBold(false), WithUnderline2(false))

	depth := 0
	for len(stack) > 0 {
		stackNode := pop()
		last, node, ok := stackNode.next()
		if !ok {
			levels = levels[:len(levels)-1]
			if len(levels) > 0 {
				guideStyle = treeStyleOrNull(levels[len(levels)-1].Style)
				levels[len(levels)-1] = makeGuide(treeFork, guideStyle)
				_, _ = guideStyleStack.Pop()
				_, _ = styleStack.Pop()
			}
			continue
		}
		push(stackNode)
		if last {
			levels[len(levels)-1] = makeGuide(treeEnd, treeStyleOrNull(levels[len(levels)-1].Style))
		}

		nodeGuideStyle := console.GetStyle(node.GuideStyle)
		guideStyle = guideStyleStack.Current().Add(&nodeGuideStyle)
		nodeStyle := console.GetStyle(node.Style)
		style := styleStack.Current().Add(&nodeStyle)

		start := 1
		if t.HideRoot {
			start = 2
		}
		// Python's list slicing copies, so mutating prefix below must not
		// change levels.
		var prefix []Segment
		if start < len(levels) {
			prefix = append([]Segment(nil), levels[start:]...)
		}
		prefixWidth := 0
		for _, level := range prefix {
			prefixWidth += level.CellLength()
		}

		highlight := t.Highlight
		renderOptions := options.Update(
			WithOptionsWidth(options.MaxWidth-prefixWidth),
			WithOptionsHighlight(&highlight),
			WithOptionsHeight(nil),
		)
		pad := options.Justify != nil
		renderableLines := console.RenderLines(
			NewStyled(node.Label, style),
			&renderOptions,
			WithRenderLinesPad(pad),
		)

		if !(depth == 0 && t.HideRoot) {
			for first, line := range renderableLines {
				if len(prefix) > 0 {
					backgroundStyle := style.BackgroundStyle()
					segments = append(segments, ApplyStyle(prefix, &backgroundStyle, &removeGuideStyles)...)
				}
				segments = append(segments, line...)
				segments = append(segments, newLine)
				if first == 0 && len(prefix) > 0 {
					guideIndex := treeContinue
					if last {
						guideIndex = treeSpace
					}
					prefix[len(prefix)-1] = makeGuide(guideIndex, treeStyleOrNull(prefix[len(prefix)-1].Style))
				}
			}
		}

		if node.Expanded && len(node.Children) > 0 {
			guideIndex := treeContinue
			if last {
				guideIndex = treeSpace
			}
			levels[len(levels)-1] = makeGuide(guideIndex, treeStyleOrNull(levels[len(levels)-1].Style))
			childGuide := treeFork
			if len(node.Children) == 1 {
				childGuide = treeEnd
			}
			levels = append(levels, makeGuide(childGuide, guideStyle))
			styleStack.Push(console.GetStyle(node.Style))
			guideStyleStack.Push(console.GetStyle(node.GuideStyle))
			push(&treeIterator{nodes: node.Children})
			depth++
		}
	}
	return segments
}

// Measure implements [Measurable] and mirrors Tree.__rich_measure__.
func (t *Tree) Measure(console *Console, options ConsoleOptions) Measurement {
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
		measurement := Measurement{}.Get(console, options, tree.Label)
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
	return Measurement{Minimum: minimum, Maximum: maximum}
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (t *Tree) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), t, include, exclude)
}

var (
	_ Renderable = (*Tree)(nil)
	_ Measurable = (*Tree)(nil)
)
