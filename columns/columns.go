package columns

import (
	"slices"

	alignpkg "github.com/chhongzh/go-rich/align"
	"github.com/chhongzh/go-rich/constrain"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
	"github.com/chhongzh/go-rich/jupyter"
	paddingpkg "github.com/chhongzh/go-rich/padding"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// Columns displays renderables in neat columns. It mirrors rich.columns.Columns.
type Columns struct {
	// Renderables are the renderables to display (strings are rendered with
	// console markup/highlighting like Console.render_str).
	Renderables []geometry.RenderableType
	// Width is the desired width of the columns, or nil to auto detect.
	Width *int
	// Padding is the padding around cells.
	Padding paddingpkg.PaddingDimensions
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
	Align geometry.AlignMethod
	// Title is an optional title for the columns.
	Title geometry.RenderableType
}

// ColumnsOption configures a [Columns] created with [NewColumns].
type ColumnsOption func(*Columns) //nolint:revive // established public API name

// WithColumnsWidth sets the desired width of the columns.
func WithColumnsWidth(width int) ColumnsOption {
	return func(columns *Columns) { columns.Width = &width }
}

// WithColumnsPadding sets the padding around cells.
func WithColumnsPadding(padding paddingpkg.PaddingDimensions) ColumnsOption {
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
func WithColumnsAlign(align geometry.AlignMethod) ColumnsOption {
	return func(columns *Columns) { columns.Align = align }
}

// WithColumnsTitle sets the optional title for the columns.
func WithColumnsTitle(title geometry.RenderableType) ColumnsOption {
	return func(columns *Columns) { columns.Title = title }
}

// NewColumns creates a Columns renderable. The defaults mirror Python:
// padding (0, 1), expand=false, equal=false, column_first=false,
// right_to_left=false, no align and no title.
func NewColumns(renderables []geometry.RenderableType, opts ...ColumnsOption) *Columns {
	columns := &Columns{
		Renderables: append([]geometry.RenderableType{}, renderables...),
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
func (c *Columns) AddRenderable(renderable geometry.RenderableType) {
	c.Renderables = append(c.Renderables, renderable)
}

// columnsWidthRenderable is a renderable paired with its measured maximum
// width, mirroring the (width, renderable) tuples yielded by
// Columns.iter_renderables.
type columnsWidthRenderable struct {
	width      int
	renderable geometry.RenderableType
}

// columnsIterRenderables mirrors the iter_renderables generator inside
// Columns.__rich_console__. It returns the (width, renderable) pairs in the
// order they should be laid out, padded with blank cells to a multiple of
// columnCount.
func (c Columns) columnsIterRenderables(renderables []geometry.RenderableType, renderableWidths []int, columnCount int) []columnsWidthRenderable {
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
func (c Columns) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	renderables := make([]geometry.RenderableType, 0, len(c.Renderables))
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
	_, right, _, left := paddingpkg.UnpackPadding(c.Padding)
	widthPadding := max(left, right)
	maxWidth := options.MaxWidth

	renderableWidths := columnsMeasureRenderables(console, options, renderables)
	if c.Equal {
		renderableWidths = columnsEqualizeWidths(renderableWidths)
	}

	table := tablepkg.NewTableGrid(
		tablepkg.WithTablePadding(c.Padding),
		tablepkg.WithTableCollapsePadding(true),
		tablepkg.WithTablePadEdge(false),
	)
	table.Expand = c.Expand
	table.Title = c.Title

	columnCount := len(renderables)
	if c.Width != nil {
		columnCount = py.FloorDivInt(maxWidth, *c.Width+widthPadding)
		for index := 0; index < columnCount; index++ {
			table.AddColumn("", tablepkg.WithColumnWidth(*c.Width))
		}
	} else {
		columnCount = c.fitColumnCount(renderables, renderableWidths, columnCount, maxWidth, widthPadding)
	}

	items := c.columnsIterRenderables(renderables, renderableWidths, columnCount)
	rowRenderables := make([]geometry.RenderableType, len(items))
	for index, item := range items {
		rowRenderables[index] = item.renderable
	}
	rowRenderables = c.wrapRowRenderables(rowRenderables, renderableWidths)
	for start := 0; start < len(rowRenderables); start += columnCount {
		end := min(start+columnCount, len(rowRenderables))
		row := append([]geometry.RenderableType{}, rowRenderables[start:end]...)
		if c.RightToLeft {
			slices.Reverse(row)
		}
		table.AddRow(row...)
	}
	return table.Render(console, options)
}

// columnsMeasureRenderables measures the maximum width of each renderable.
func columnsMeasureRenderables(console core.Console, options geometry.ConsoleOptions, renderables []geometry.RenderableType) []int {
	widths := make([]int, len(renderables))
	for index, renderable := range renderables {
		widths[index] = core.Measurement{}.Get(console, options, renderable).Maximum
	}
	return widths
}

// columnsEqualizeWidths replaces every width with the largest one.
func columnsEqualizeWidths(widths []int) []int {
	largest := 0
	for index, width := range widths {
		if index == 0 || width > largest {
			largest = width
		}
	}
	for index := range widths {
		widths[index] = largest
	}
	return widths
}

// fitColumnCount reduces the number of columns until the columns fit within
// maxWidth. It mirrors the loop in Columns.__rich_console__ used when no
// fixed width is configured.
func (c Columns) fitColumnCount(renderables []geometry.RenderableType, renderableWidths []int, columnCount, maxWidth, widthPadding int) int {
	for columnCount > 1 {
		widths := make(map[int]int)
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
	return columnCount
}

// wrapRowRenderables applies the equal-width constraint and alignment wrappers
// to the row renderables.
func (c Columns) wrapRowRenderables(rowRenderables []geometry.RenderableType, widths []int) []geometry.RenderableType {
	if c.Equal {
		for index, renderable := range rowRenderables {
			if renderable != nil {
				rowRenderables[index] = constrain.NewConstrain(renderable, widths[0])
			}
		}
	}
	if c.Align != "" {
		for index, renderable := range rowRenderables {
			if renderable != nil {
				rowRenderables[index] = alignpkg.NewAlign(renderable, c.Align)
			}
		}
	}
	return rowRenderables
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (c Columns) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), c, include, exclude)
}

var _ core.Renderable = Columns{}
