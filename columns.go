package rich

// Port of rich/columns.py.

// Columns displays renderables in neat columns. It mirrors rich.columns.Columns.
type Columns struct {
	// Renderables are the renderables to display (strings are rendered with
	// console markup/highlighting like Console.render_str).
	Renderables []RenderableType
	// Width is the desired width of the columns, or nil to auto detect.
	Width *int
	// Padding is the padding around cells.
	Padding PaddingDimensions
	// Expand expands the columns to the full available width.
	Expand bool
	// Equal arranges the renderables in to equally sized columns.
	Equal bool
	// ColumnFirst aligns items from top to bottom rather than left to right.
	ColumnFirst bool
	// RightToLeft starts columns from the right hand side.
	RightToLeft bool
	// Align is the alignment of each item ("left", "right" or "center"), or
	// the empty string for the default.
	Align AlignMethod
	// Title is an optional title for the columns.
	Title RenderableType
}

// ColumnsOption configures a [Columns] created with [NewColumns].
type ColumnsOption func(*Columns)

// WithColumnsWidth sets the desired width of the columns.
func WithColumnsWidth(width int) ColumnsOption {
	return func(columns *Columns) { columns.Width = &width }
}

// WithColumnsPadding sets the padding around cells.
func WithColumnsPadding(padding PaddingDimensions) ColumnsOption {
	return func(columns *Columns) { columns.Padding = padding }
}

// WithColumnsExpand sets whether the columns expand to the full width.
func WithColumnsExpand(expand bool) ColumnsOption {
	return func(columns *Columns) { columns.Expand = expand }
}

// WithColumnsEqual sets whether the renderables are arranged in equally sized
// columns.
func WithColumnsEqual(equal bool) ColumnsOption {
	return func(columns *Columns) { columns.Equal = equal }
}

// WithColumnsColumnFirst sets whether items are aligned from top to bottom.
func WithColumnsColumnFirst(columnFirst bool) ColumnsOption {
	return func(columns *Columns) { columns.ColumnFirst = columnFirst }
}

// WithColumnsRightToLeft sets whether columns start from the right hand side.
func WithColumnsRightToLeft(rightToLeft bool) ColumnsOption {
	return func(columns *Columns) { columns.RightToLeft = rightToLeft }
}

// WithColumnsAlign sets the alignment of each item: "left", "right" or
// "center".
func WithColumnsAlign(align AlignMethod) ColumnsOption {
	return func(columns *Columns) { columns.Align = align }
}

// WithColumnsTitle sets the optional title for the columns.
func WithColumnsTitle(title RenderableType) ColumnsOption {
	return func(columns *Columns) { columns.Title = title }
}

// NewColumns creates a Columns renderable. The defaults mirror Python:
// padding (0, 1), expand=false, equal=false, column_first=false,
// right_to_left=false, no align and no title.
func NewColumns(renderables []RenderableType, opts ...ColumnsOption) *Columns {
	columns := &Columns{
		Renderables: append([]RenderableType{}, renderables...),
		Padding:     [2]int{0, 1},
	}
	for _, option := range opts {
		if option != nil {
			option(columns)
		}
	}
	return columns
}

// AddRenderable adds a renderable to the columns. It mirrors
// Columns.add_renderable.
func (c *Columns) AddRenderable(renderable RenderableType) {
	c.Renderables = append(c.Renderables, renderable)
}

// columnsWidthRenderable is a renderable paired with its measured maximum
// width, mirroring the (width, renderable) tuples yielded by
// Columns.iter_renderables.
type columnsWidthRenderable struct {
	width      int
	renderable RenderableType
}

// columnsIterRenderables mirrors the iter_renderables generator inside
// Columns.__rich_console__. It returns the (width, renderable) pairs in the
// order they should be laid out, padded with blank cells to a multiple of
// columnCount.
func (c Columns) columnsIterRenderables(renderables []RenderableType, renderableWidths []int, columnCount int) []columnsWidthRenderable {
	itemCount := len(renderables)
	result := make([]columnsWidthRenderable, 0, itemCount+columnCount)
	if c.ColumnFirst {
		columnLengths := make([]int, columnCount)
		for index := range columnLengths {
			columnLengths[index] = itemCount / columnCount
		}
		for colNo := 0; colNo < itemCount%columnCount; colNo++ {
			columnLengths[colNo]++
		}
		rowCount := (itemCount + columnCount - 1) / columnCount
		cells := make([][]int, rowCount)
		for rowIndex := range cells {
			cells[rowIndex] = make([]int, columnCount)
			for colIndex := range cells[rowIndex] {
				cells[rowIndex][colIndex] = -1
			}
		}
		row, col := 0, 0
		for index := 0; index < itemCount; index++ {
			cells[row][col] = index
			columnLengths[col]--
			if columnLengths[col] != 0 {
				row++
			} else {
				col++
				row = 0
			}
		}
	outer:
		for _, cellRow := range cells {
			for _, index := range cellRow {
				if index == -1 {
					break outer
				}
				result = append(result, columnsWidthRenderable{renderableWidths[index], renderables[index]})
			}
		}
	} else {
		for index := range renderables {
			result = append(result, columnsWidthRenderable{renderableWidths[index], renderables[index]})
		}
	}
	// Pad odd elements with spaces.
	if itemCount%columnCount != 0 {
		for count := 0; count < columnCount-(itemCount%columnCount); count++ {
			result = append(result, columnsWidthRenderable{0, nil})
		}
	}
	return result
}

// Render implements [Renderable] and mirrors Columns.__rich_console__.
func (c Columns) Render(console *Console, options ConsoleOptions) []Segment {
	renderables := make([]RenderableType, 0, len(c.Renderables))
	for _, renderable := range c.Renderables {
		if text, ok := renderable.(string); ok {
			renderables = append(renderables, console.RenderStr(text))
		} else {
			renderables = append(renderables, renderable)
		}
	}
	if len(renderables) == 0 {
		return nil
	}
	_, right, _, left := UnpackPadding(c.Padding)
	widthPadding := max(left, right)
	maxWidth := options.MaxWidth
	widths := make(map[int]int)
	columnCount := len(renderables)

	renderableWidths := make([]int, len(renderables))
	for index, renderable := range renderables {
		renderableWidths[index] = Measurement{}.Get(console, options, renderable).Maximum
	}
	if c.Equal {
		largest := 0
		for index, width := range renderableWidths {
			if index == 0 || width > largest {
				largest = width
			}
		}
		for index := range renderableWidths {
			renderableWidths[index] = largest
		}
	}

	table := NewTableGrid(
		WithTablePadding(c.Padding),
		WithTableCollapsePadding(true),
		WithTablePadEdge(false),
	)
	table.Expand = c.Expand
	table.Title = c.Title

	if c.Width != nil {
		columnCount = pyFloorDivInt(maxWidth, *c.Width+widthPadding)
		for index := 0; index < columnCount; index++ {
			table.AddColumn("", WithColumnWidth(*c.Width))
		}
	} else {
		for columnCount > 1 {
			widths = make(map[int]int)
			columnNo := 0
			reduced := false
			for _, item := range c.columnsIterRenderables(renderables, renderableWidths, columnCount) {
				current, ok := widths[columnNo]
				if !ok || item.width > current {
					widths[columnNo] = item.width
				}
				totalWidth := 0
				for _, width := range widths {
					totalWidth += width
				}
				totalWidth += widthPadding * (len(widths) - 1)
				if totalWidth > maxWidth {
					columnCount = len(widths) - 1
					reduced = true
					break
				}
				columnNo = (columnNo + 1) % columnCount
			}
			if !reduced {
				break
			}
		}
	}

	items := c.columnsIterRenderables(renderables, renderableWidths, columnCount)
	rowRenderables := make([]RenderableType, len(items))
	for index, item := range items {
		rowRenderables[index] = item.renderable
	}
	if c.Equal {
		for index, renderable := range rowRenderables {
			if renderable != nil {
				rowRenderables[index] = NewConstrain(renderable, renderableWidths[0])
			}
		}
	}
	if c.Align != "" {
		for index, renderable := range rowRenderables {
			if renderable != nil {
				rowRenderables[index] = NewAlign(renderable, c.Align)
			}
		}
	}
	for start := 0; start < len(rowRenderables); start += columnCount {
		end := min(start+columnCount, len(rowRenderables))
		row := append([]RenderableType{}, rowRenderables[start:end]...)
		if c.RightToLeft {
			for leftIndex, rightIndex := 0, len(row)-1; leftIndex < rightIndex; leftIndex, rightIndex = leftIndex+1, rightIndex-1 {
				row[leftIndex], row[rightIndex] = row[rightIndex], row[leftIndex]
			}
		}
		table.AddRow(row...)
	}
	return table.Render(console, options)
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (c Columns) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), c, include, exclude)
}

var _ Renderable = Columns{}
