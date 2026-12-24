package table

import (
	"fmt"
	"reflect"
	"strings"

	boxpkg "github.com/chhongzh/go-rich/box"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/jupyter"
	paddingpkg "github.com/chhongzh/go-rich/padding"
	"github.com/chhongzh/go-rich/pretty"
	ratiopkg "github.com/chhongzh/go-rich/ratio"
	stylepkg "github.com/chhongzh/go-rich/style"
)

// Column defines a column within a [Table]. It mirrors rich.table.Column.
type Column struct {
	// Header is the renderable for the header (typically a string).
	Header geometry.RenderableType
	// Footer is the renderable for the footer (typically a string).
	Footer geometry.RenderableType
	// HeaderStyle is the style of the header.
	HeaderStyle geometry.StyleType
	// FooterStyle is the style of the footer.
	FooterStyle geometry.StyleType
	// Style is the style of the column cells.
	Style geometry.StyleType
	// Justify is how to justify text within the column: "left", "center",
	// "right" or "full" (default "left").
	Justify geometry.JustifyMethod
	// Vertical is the vertical alignment of content: "top", "middle" or
	// "bottom" (default "top").
	Vertical geometry.VerticalAlignMethod
	// Overflow is the overflow method (default "ellipsis").
	Overflow geometry.OverflowMethod
	// Width is the width of the column, or nil to auto calculate it.
	Width *int
	// MinWidth is the minimum width of the column, or nil for no minimum.
	MinWidth *int
	// MaxWidth is the maximum width of the column, or nil for no maximum.
	MaxWidth *int
	// Ratio is the flexible ratio used when the table expands, or nil for a
	// content-sized column.
	Ratio *int
	// NoWrap prevents wrapping of text within the column.
	NoWrap bool
	// Highlight applies the console highlighter to column cells.
	Highlight bool
	// Index is the column's index within the table (Python's _index).
	Index int

	// cells holds one renderable per row (not including header or footer).
	cells []geometry.RenderableType
}

// NewColumn creates a Column with the Python dataclass defaults: justify
// "left", vertical "top" and overflow "ellipsis".
func NewColumn(header geometry.RenderableType, opts ...ColumnOption) *Column {
	if header == nil {
		header = ""
	}
	column := &Column{
		Header:   header,
		Footer:   "",
		Justify:  geometry.JustifyLeft,
		Vertical: geometry.VerticalAlignTop,
		Overflow: geometry.OverflowEllipsis,
	}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	return column
}

// ColumnOption configures a [Column] created with [NewColumn] or
// [Table.AddColumn].
type ColumnOption func(*Column)

// WithColumnFooter sets the column footer renderable.
func WithColumnFooter(footer geometry.RenderableType) ColumnOption {
	return func(column *Column) { column.Footer = footer }
}

// WithColumnHeaderStyle sets the style of the column header.
func WithColumnHeaderStyle(style geometry.StyleType) ColumnOption {
	return func(column *Column) { column.HeaderStyle = style }
}

// WithColumnFooterStyle sets the style of the column footer.
func WithColumnFooterStyle(style geometry.StyleType) ColumnOption {
	return func(column *Column) { column.FooterStyle = style }
}

// WithColumnStyle sets the style of the column cells.
func WithColumnStyle(style geometry.StyleType) ColumnOption {
	return func(column *Column) { column.Style = style }
}

// WithColumnJustify sets the horizontal justification of the column.
func WithColumnJustify(justify geometry.JustifyMethod) ColumnOption {
	return func(column *Column) { column.Justify = justify }
}

// WithColumnVertical sets the vertical alignment of the column.
func WithColumnVertical(vertical geometry.VerticalAlignMethod) ColumnOption {
	return func(column *Column) { column.Vertical = vertical }
}

// WithColumnOverflow sets the overflow method of the column.
func WithColumnOverflow(overflow geometry.OverflowMethod) ColumnOption {
	return func(column *Column) { column.Overflow = overflow }
}

// WithColumnWidth sets a fixed width for the column.
func WithColumnWidth(width int) ColumnOption {
	return func(column *Column) { column.Width = &width }
}

// WithColumnMinWidth sets the minimum width of the column.
func WithColumnMinWidth(width int) ColumnOption {
	return func(column *Column) { column.MinWidth = &width }
}

// WithColumnMaxWidth sets the maximum width of the column.
func WithColumnMaxWidth(width int) ColumnOption {
	return func(column *Column) { column.MaxWidth = &width }
}

// WithColumnRatio sets the flexible ratio of the column (used when the table
// expands).
func WithColumnRatio(ratio int) ColumnOption {
	return func(column *Column) { column.Ratio = &ratio }
}

// WithColumnNoWrap disables wrapping of text within the column.
func WithColumnNoWrap(noWrap bool) ColumnOption {
	return func(column *Column) { column.NoWrap = noWrap }
}

// WithColumnHighlight enables or disables highlighting of the column cells.
func WithColumnHighlight(highlight bool) ColumnOption {
	return func(column *Column) { column.Highlight = highlight }
}

// Copy returns a copy of the column with no cells, mirroring Column.copy.
func (c Column) Copy() Column {
	copied := c
	copied.cells = []geometry.RenderableType{}
	return copied
}

// Cells returns all cells in the column, not including the header. It mirrors
// the Column.cells property.
func (c *Column) Cells() []geometry.RenderableType {
	return c.cells
}

// Flexible reports whether the column has a flexible ratio. It mirrors
// Column.flexible.
func (c *Column) Flexible() bool {
	return c.Ratio != nil
}

// columnJustify returns the column's justify method, defaulting to left.
func columnJustify(column *Column) geometry.JustifyMethod {
	if column.Justify == "" {
		return geometry.JustifyLeft
	}
	return column.Justify
}

// columnVertical returns the column's vertical alignment, defaulting to top.
func columnVertical(column *Column) geometry.VerticalAlignMethod {
	if column.Vertical == "" {
		return geometry.VerticalAlignTop
	}
	return column.Vertical
}

// columnOverflow returns the column's overflow method, defaulting to ellipsis.
func columnOverflow(column *Column) geometry.OverflowMethod {
	if column.Overflow == "" {
		return geometry.OverflowEllipsis
	}
	return column.Overflow
}

// Row describes a row of a table. It mirrors rich.table.Row.
type Row struct {
	// Style is the style applied to the row (nil for none).
	Style geometry.StyleType
	// EndSection indicates the end of a section, forcing a line beneath the
	// row.
	EndSection bool
}

// RowOption configures a row added with [Table.AddRowWith].
type RowOption func(*RowOptions)

type RowOptions struct {
	style      geometry.StyleType
	endSection bool
}

// WithRowStyle sets the style applied to the whole row.
func WithRowStyle(style geometry.StyleType) RowOption {
	return func(options *RowOptions) { options.style = style }
}

// WithRowEndSection ends the section after this row (forcing a line beneath
// it).
func WithRowEndSection(endSection bool) RowOption {
	return func(options *RowOptions) { options.endSection = endSection }
}

// tableCell is a single cell of a table with its style and vertical
// alignment. It mirrors rich.table._Cell.
type tableCell struct {
	style      stylepkg.Style
	renderable geometry.RenderableType
	vertical   geometry.VerticalAlignMethod
}

// Table is a console renderable to draw a table. It mirrors rich.table.Table.
type Table struct {
	// Columns are the table columns.
	Columns []*Column
	// Rows are the table rows.
	Rows []Row
	// Title is the title rendered at the top of the table, or nil.
	Title geometry.RenderableType
	// Caption is the caption rendered below the table, or nil.
	Caption geometry.RenderableType
	// Width is the width in characters of the table, or nil to fit contents.
	Width *int
	// MinWidth is the minimum width of the table, or nil for no minimum.
	MinWidth *int
	// Box is the box used to draw edges, or nil for no box lines.
	Box *boxpkg.Box
	// SafeBox disables box characters that don't display on legacy Windows
	// terminals; nil uses the console setting.
	SafeBox *bool
	// Padding is the cell padding in CSS order (top, right, bottom, left). It
	// accepts the shapes of [PaddingDimensions]; the default is [2]int{0, 1}.
	Padding paddingpkg.PaddingDimensions
	// CollapsePadding collapses padding around cells.
	CollapsePadding bool
	// PadEdge pads the edge cells.
	PadEdge bool
	// Expand expands the table to fit the available space. Setting Width also
	// implies expansion, as in Python's expand property.
	Expand bool
	// ShowHeader shows the header row.
	ShowHeader bool
	// ShowFooter shows the footer row.
	ShowFooter bool
	// ShowEdge draws a box around the outside of the table.
	ShowEdge bool
	// ShowLines draws lines between every row.
	ShowLines bool
	// Leading is the number of blank lines between rows (precludes
	// ShowLines).
	Leading int
	// Style is the default style for the table.
	Style geometry.StyleType
	// RowStyles are optional row styles which alternate when more than one is
	// given.
	RowStyles []geometry.StyleType
	// HeaderStyle is the style of the header.
	HeaderStyle geometry.StyleType
	// FooterStyle is the style of the footer.
	FooterStyle geometry.StyleType
	// BorderStyle is the style of the border.
	BorderStyle geometry.StyleType
	// TitleStyle is the style of the title.
	TitleStyle geometry.StyleType
	// CaptionStyle is the style of the caption.
	CaptionStyle geometry.StyleType
	// TitleJustify is the justification of the title (default "center").
	TitleJustify geometry.JustifyMethod
	// CaptionJustify is the justification of the caption (default "center").
	CaptionJustify geometry.JustifyMethod
	// Highlight highlights cell contents (if str).
	Highlight bool
}

// TableOption configures a [Table] created with [NewTable] or
// [NewTableGrid]. Options may be passed alongside headers in the constructor.
//
//nolint:revive // Exported name is part of the public API.
type TableOption func(*Table)

// WithTableTitle sets the table title.
func WithTableTitle(title geometry.RenderableType) TableOption {
	return func(table *Table) { table.Title = title }
}

// WithTableCaption sets the table caption.
func WithTableCaption(caption geometry.RenderableType) TableOption {
	return func(table *Table) { table.Caption = caption }
}

// WithTableWidth sets a fixed table width.
func WithTableWidth(width int) TableOption {
	return func(table *Table) { table.Width = &width }
}

// WithTableMinWidth sets the minimum table width.
func WithTableMinWidth(minWidth int) TableOption {
	return func(table *Table) { table.MinWidth = &minWidth }
}

// WithTableBox sets the box used to draw edges. It accepts a Box, a *Box or
// nil (no box lines).
func WithTableBox(box any) TableOption {
	return func(table *Table) {
		switch value := box.(type) {
		case nil:
			table.Box = nil
		case boxpkg.Box:
			copied := value
			table.Box = &copied
		case *boxpkg.Box:
			if value == nil {
				table.Box = nil
			} else {
				copied := *value
				table.Box = &copied
			}
		default:
			panic(fmt.Sprintf("rich: table box must be a Box, *Box or nil, got %T", box))
		}
	}
}

// WithTableNoBox removes the box lines (Python's box=None).
func WithTableNoBox() TableOption {
	return func(table *Table) { table.Box = nil }
}

// WithTableSafeBox sets whether box characters that don't display on legacy
// Windows terminals are substituted.
func WithTableSafeBox(safeBox bool) TableOption {
	return func(table *Table) { table.SafeBox = &safeBox }
}

// WithTablePadding sets the cell padding.
func WithTablePadding(padding paddingpkg.PaddingDimensions) TableOption {
	return func(table *Table) { table.Padding = padding }
}

// WithTableCollapsePadding enables or disables collapsing of padding around
// cells.
func WithTableCollapsePadding(collapsePadding bool) TableOption {
	return func(table *Table) { table.CollapsePadding = collapsePadding }
}

// WithTablePadEdge enables or disables padding of edge cells.
func WithTablePadEdge(padEdge bool) TableOption {
	return func(table *Table) { table.PadEdge = padEdge }
}

// WithTableExpand sets whether the table expands to fit the available space.
func WithTableExpand(expand bool) TableOption {
	return func(table *Table) { table.Expand = expand }
}

// WithTableShowHeader sets whether the header row is shown.
func WithTableShowHeader(showHeader bool) TableOption {
	return func(table *Table) { table.ShowHeader = showHeader }
}

// WithTableShowFooter sets whether the footer row is shown.
func WithTableShowFooter(showFooter bool) TableOption {
	return func(table *Table) { table.ShowFooter = showFooter }
}

// WithTableShowEdge sets whether a box is drawn around the outside of the
// table.
func WithTableShowEdge(showEdge bool) TableOption {
	return func(table *Table) { table.ShowEdge = showEdge }
}

// WithTableShowLines sets whether lines are drawn between every row.
func WithTableShowLines(showLines bool) TableOption {
	return func(table *Table) { table.ShowLines = showLines }
}

// WithTableLeading sets the number of blank lines between rows.
func WithTableLeading(leading int) TableOption {
	return func(table *Table) { table.Leading = leading }
}

// WithTableStyle sets the default style for the table.
func WithTableStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.Style = style }
}

// WithTableRowStyles sets the alternating row styles.
func WithTableRowStyles(styles ...geometry.StyleType) TableOption {
	return func(table *Table) { table.RowStyles = append([]geometry.StyleType(nil), styles...) }
}

// WithTableHeaderStyle sets the style of the header.
func WithTableHeaderStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.HeaderStyle = style }
}

// WithTableFooterStyle sets the style of the footer.
func WithTableFooterStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.FooterStyle = style }
}

// WithTableBorderStyle sets the style of the border.
func WithTableBorderStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.BorderStyle = style }
}

// WithTableTitleStyle sets the style of the title.
func WithTableTitleStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.TitleStyle = style }
}

// WithTableCaptionStyle sets the style of the caption.
func WithTableCaptionStyle(style geometry.StyleType) TableOption {
	return func(table *Table) { table.CaptionStyle = style }
}

// WithTableTitleJustify sets the justification of the title.
func WithTableTitleJustify(justify geometry.JustifyMethod) TableOption {
	return func(table *Table) { table.TitleJustify = justify }
}

// WithTableCaptionJustify sets the justification of the caption.
func WithTableCaptionJustify(justify geometry.JustifyMethod) TableOption {
	return func(table *Table) { table.CaptionJustify = justify }
}

// WithTableHighlight enables or disables highlighting of cell contents.
func WithTableHighlight(highlight bool) TableOption {
	return func(table *Table) { table.Highlight = highlight }
}

// newDefaultTable creates a Table with the Python defaults.
func newDefaultTable() *Table {
	box := boxpkg.HEAVY_HEAD
	return &Table{
		Columns:        []*Column{},
		Rows:           []Row{},
		Box:            &box,
		Padding:        [2]int{0, 1},
		PadEdge:        true,
		ShowHeader:     true,
		ShowEdge:       true,
		Style:          "none",
		HeaderStyle:    "table.header",
		FooterStyle:    "table.footer",
		TitleJustify:   geometry.JustifyCenter,
		CaptionJustify: geometry.JustifyCenter,
	}
}

// NewTable creates a Table. Arguments may be headers (strings, Column values
// or *Column pointers) and/or [TableOption] values, mirroring Python's
// Table(*headers, title=..., ...).
func NewTable(args ...any) *Table {
	table := newDefaultTable()
	table.applyArgs(args)
	return table
}

// NewTableGrid creates a table with no lines, headers or footer. It mirrors
// the Table.grid classmethod: box=None, padding=0, collapse_padding=true,
// pad_edge=false, expand=false. Arguments may be headers and/or options.
func NewTableGrid(args ...any) *Table {
	table := &Table{
		Columns:         []*Column{},
		Rows:            []Row{},
		Box:             nil,
		Padding:         [2]int{0, 0},
		CollapsePadding: true,
		PadEdge:         false,
		Expand:          false,
		ShowHeader:      false,
		ShowFooter:      false,
		ShowEdge:        false,
		Style:           "none",
		HeaderStyle:     "table.header",
		FooterStyle:     "table.footer",
		TitleJustify:    geometry.JustifyCenter,
		CaptionJustify:  geometry.JustifyCenter,
	}
	table.applyArgs(args)
	return table
}

// applyArgs applies headers and options passed to NewTable / NewTableGrid.
func (t *Table) applyArgs(args []any) {
	for _, arg := range args {
		switch value := arg.(type) {
		case TableOption:
			if value != nil {
				value(t)
			}
		case string:
			t.AddColumn(value)
		case Column:
			copied := value
			copied.Index = len(t.Columns)
			t.Columns = append(t.Columns, &copied)
		case *Column:
			if value == nil {
				continue
			}
			value.Index = len(t.Columns)
			t.Columns = append(t.Columns, value)
		case nil:
			panic("rich: table header can not be nil; a string, Column or TableOption is required")
		default:
			panic(fmt.Sprintf(
				"rich: table header must be a string, Column or TableOption, not %T", arg,
			))
		}
	}
}

// expandEnabled reports whether the table expands to the available width.
// It mirrors the Table.expand property: a non-nil width implies expand.
func (t *Table) ExpandEnabled() bool {
	return t.Expand || t.Width != nil
}

// ExtraWidth returns the extra width to add to cell content. It mirrors
// Table._extra_width.
func (t *Table) ExtraWidth() int {
	width := 0
	if t.Box != nil && t.ShowEdge {
		width += 2
	}
	if t.Box != nil {
		width += len(t.Columns) - 1
	}
	return width
}

// RowCount returns the current number of rows. It mirrors Table.row_count.
func (t *Table) RowCount() int {
	return len(t.Rows)
}

// PaddingDims returns the padding unpacked as top, right, bottom, left. It is
// the Go counterpart of the Table.padding property.
func (t *Table) PaddingDims() (top, right, bottom, left int) {
	return paddingpkg.UnpackPadding(t.Padding)
}

// SetPadding sets the cell padding from any [PaddingDimensions] value.
func (t *Table) SetPadding(padding paddingpkg.PaddingDimensions) {
	t.Padding = padding
}

// GetRowStyle returns the style for the row at index, combining the
// alternating RowStyles with the row's own style. It mirrors
// Table.get_row_style.
func (t *Table) GetRowStyle(console core.Console, index int) stylepkg.Style {
	style := stylepkg.NullStyle()
	if len(t.RowStyles) > 0 {
		rowStyle := console.GetStyle(t.RowStyles[index%len(t.RowStyles)])
		style = style.Add(&rowStyle)
	}
	rowStyle := t.Rows[index].Style
	if rowStyle != nil {
		resolved := console.GetStyle(rowStyle)
		style = style.Add(&resolved)
	}
	return style
}

// AddColumn adds a column to the table and returns it. It mirrors
// Table.add_column. The header defaults to "" in Python; pass "" for a blank
// header. Unset options use the Python defaults (justify left, vertical top,
// overflow ellipsis, highlight inherited from the table).
func (t *Table) AddColumn(header geometry.RenderableType, opts ...ColumnOption) *Column {
	if header == nil {
		header = ""
	}
	column := &Column{
		Index:       len(t.Columns),
		Header:      header,
		Footer:      "",
		HeaderStyle: "",
		Highlight:   t.Highlight,
		FooterStyle: "",
		Style:       "",
		Justify:     geometry.JustifyLeft,
		Vertical:    geometry.VerticalAlignTop,
		Overflow:    geometry.OverflowEllipsis,
	}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	t.Columns = append(t.Columns, column)
	return column
}

// AddRow adds a row of renderables. A nil cell is rendered as a blank cell.
// It panics with a *[NotRenderableError] when a cell is not renderable,
// mirroring Python's NotRenderableError.
func (t *Table) AddRow(cells ...geometry.RenderableType) {
	t.AddRowWith(cells)
}

// AddRowWith adds a row of renderables with row options (style and
// end_section). It mirrors Table.add_row with its keyword arguments.
func (t *Table) AddRowWith(cells []geometry.RenderableType, opts ...RowOption) {
	options := RowOptions{}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	cellRenderables := append([]geometry.RenderableType(nil), cells...)
	if len(cellRenderables) < len(t.Columns) {
		for len(cellRenderables) < len(t.Columns) {
			cellRenderables = append(cellRenderables, nil)
		}
	}
	for index, renderable := range cellRenderables {
		if index == len(t.Columns) {
			column := &Column{Index: index, Highlight: t.Highlight}
			for range t.Rows {
				column.cells = append(column.cells, core.NewText(""))
			}
			t.Columns = append(t.Columns, column)
		}
		column := t.Columns[index]
		switch {
		case renderable == nil:
			column.cells = append(column.cells, "")
		case core.IsRenderable(renderable):
			column.cells = append(column.cells, renderable)
		default:
			panic(&core.NotRenderableError{Message: fmt.Sprintf(
				"unable to render %s; a string or other renderable object is required",
				pretty.PrettyTypeName(renderable),
			)})
		}
	}
	t.Rows = append(t.Rows, Row{Style: options.style, EndSection: options.endSection})
}

// AddSection adds a new section (draws a line after the current row). It
// mirrors Table.add_section and is a no-op when there are no rows.
func (t *Table) AddSection() {
	if len(t.Rows) > 0 {
		t.Rows[len(t.Rows)-1].EndSection = true
	}
}

// Measure implements [Measurable] and mirrors Table.__rich_measure__.
func (t *Table) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	maxWidth := options.MaxWidth
	if t.Width != nil {
		maxWidth = *t.Width
	}
	if maxWidth < 0 {
		return core.Measurement{Minimum: 0, Maximum: 0}
	}
	extraWidth := t.ExtraWidth()
	widths := t.calculateColumnWidths(console, options.UpdateWidth(maxWidth-extraWidth))
	maxWidth = sumInts(widths)

	measurements := make([]core.Measurement, len(t.Columns))
	for index, column := range t.Columns {
		measurements[index] = t.measureColumn(console, options.UpdateWidth(maxWidth), column)
	}
	minimumWidth := 0
	maximumWidth := 0
	for _, measurement := range measurements {
		minimumWidth += measurement.Minimum
		maximumWidth += measurement.Maximum
	}
	minimumWidth += extraWidth
	if t.Width == nil {
		maximumWidth += extraWidth
	} else {
		maximumWidth = *t.Width
	}
	measurement := core.Measurement{Minimum: minimumWidth, Maximum: maximumWidth}
	return measurement.Clamp(t.MinWidth, nil)
}

// Render implements [Renderable] and mirrors Table.__rich_console__.
func (t *Table) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if len(t.Columns) == 0 {
		return []core.Segment{{Text: "\n"}}
	}
	maxWidth := options.MaxWidth
	if t.Width != nil {
		maxWidth = *t.Width
	}
	extraWidth := t.ExtraWidth()
	widths := t.calculateColumnWidths(console, options.UpdateWidth(maxWidth-extraWidth))
	tableWidth := sumInts(widths) + extraWidth

	highlight := t.Highlight
	renderOptions := options.Update(
		geometry.WithOptionsWidth(tableWidth),
		geometry.WithOptionsHighlight(&highlight),
		geometry.WithOptionsHeight(nil),
	)

	segments := make([]core.Segment, 0)
	if core.Truthy(t.Title) {
		style, _ := stylepkg.PickFirst(t.TitleStyle, "table.title")
		justify := t.TitleJustify
		if justify == "" {
			justify = geometry.JustifyCenter
		}
		segments = append(segments, tableRenderAnnotation(console, t.Title, style, justify, renderOptions)...)
	}
	segments = append(segments, t.renderTable(console, renderOptions, widths)...)
	if core.Truthy(t.Caption) {
		style, _ := stylepkg.PickFirst(t.CaptionStyle, "table.caption")
		justify := t.CaptionJustify
		if justify == "" {
			justify = geometry.JustifyCenter
		}
		segments = append(segments, tableRenderAnnotation(console, t.Caption, style, justify, renderOptions)...)
	}
	return segments
}

// tableRenderAnnotation renders a table title or caption. It mirrors the
// render_annotation helper in Table.__rich_console__.
func tableRenderAnnotation(console core.Console, text geometry.RenderableType, style geometry.StyleType, justify geometry.JustifyMethod, renderOptions geometry.ConsoleOptions) []core.Segment {
	var renderText geometry.RenderableType
	if value, ok := text.(string); ok {
		renderText = console.RenderStr(value, core.WithRenderStrStyle(style), core.WithRenderStrHighlight(false))
	} else {
		renderText = text
	}
	annotationOptions := renderOptions.Update(geometry.WithOptionsJustify(&justify))
	return console.Render(renderText, &annotationOptions)
}

// calculateColumnWidths calculates the widths of each column, including
// padding, not including borders. It mirrors Table._calculate_column_widths.
func (t *Table) calculateColumnWidths(console core.Console, options geometry.ConsoleOptions) []int {
	maxWidth := options.MaxWidth
	columns := t.Columns
	widthRanges := make([]core.Measurement, len(columns))
	for index, column := range columns {
		widthRanges[index] = t.measureColumn(console, options, column)
	}
	widths := make([]int, len(columns))
	for index, widthRange := range widthRanges {
		if widthRange.Maximum != 0 {
			widths[index] = widthRange.Maximum
		} else {
			widths[index] = 1
		}
	}

	extraWidth := t.ExtraWidth()
	if t.ExpandEnabled() {
		t.expandColumnWidths(widths, widthRanges, maxWidth)
	}
	tableWidth := sumInts(widths)

	if tableWidth > maxWidth {
		wrapable := make([]bool, len(columns))
		for index, column := range columns {
			wrapable[index] = column.Width == nil && !column.NoWrap
		}
		widths = tableCollapseWidths(widths, wrapable, maxWidth)
		tableWidth = sumInts(widths)
		// last resort, reduce columns evenly
		if tableWidth > maxWidth {
			widths = tableReduceColumns(widths, maxWidth)
			tableWidth = sumInts(widths)
		}
		for index, column := range columns {
			widthRanges[index] = t.measureColumn(console, options.UpdateWidth(widths[index]), column)
		}
		for index, widthRange := range widthRanges {
			if widthRange.Maximum != 0 {
				widths[index] = widthRange.Maximum
			} else {
				widths[index] = 0
			}
		}
	}

	shouldPad := (tableWidth < maxWidth && t.ExpandEnabled()) ||
		(t.MinWidth != nil && tableWidth < (*t.MinWidth-extraWidth))
	if shouldPad {
		padTo := maxWidth
		if t.MinWidth != nil {
			if candidate := *t.MinWidth - extraWidth; candidate < padTo {
				padTo = candidate
			}
		}
		padWidths := ratiopkg.RatioDistribute(padTo-tableWidth, widths)
		for index := range widths {
			widths[index] += padWidths[index]
		}
	}
	return widths
}

// expandColumnWidths distributes extra width to flexible columns.
func (t *Table) expandColumnWidths(widths []int, widthRanges []core.Measurement, maxWidth int) {
	columns := t.Columns
	ratios := make([]int, 0, len(columns))
	for _, column := range columns {
		if column.Flexible() {
			ratio := 0
			if column.Ratio != nil {
				ratio = *column.Ratio
			}
			ratios = append(ratios, ratio)
		}
	}
	if !tableAnyNonZero(ratios) {
		return
	}
	fixedWidths := make([]int, len(columns))
	for index, column := range columns {
		if !column.Flexible() {
			fixedWidths[index] = widthRanges[index].Maximum
		}
	}
	flexMinimum := make([]int, 0, len(ratios))
	for _, column := range columns {
		if column.Flexible() {
			minimum := 1
			if column.Width != nil && *column.Width != 0 {
				minimum = *column.Width
			}
			flexMinimum = append(flexMinimum, minimum+t.getPaddingWidth(column.Index))
		}
	}
	flexibleWidth := maxWidth - sumInts(fixedWidths)
	flexWidths := ratiopkg.RatioDistribute(flexibleWidth, ratios, flexMinimum)
	flexIndex := 0
	for index, column := range columns {
		if column.Flexible() {
			widths[index] = fixedWidths[index] + flexWidths[flexIndex]
			flexIndex++
		}
	}
}

// tableAnyNonZero reports whether values contains a non-zero element.
func tableAnyNonZero(values []int) bool {
	for _, value := range values {
		if value != 0 {
			return true
		}
	}
	return false
}

// tableReduceColumns reduces column widths evenly so that they fit maxWidth.
func tableReduceColumns(widths []int, maxWidth int) []int {
	excessWidth := sumInts(widths) - maxWidth
	ones := make([]int, len(widths))
	for index := range ones {
		ones[index] = 1
	}
	return ratiopkg.RatioReduce(excessWidth, ones, widths, widths)
}

// tableCollapseWidths reduces widths so that the total is under maxWidth. It
// mirrors Table._collapse_widths.
func tableCollapseWidths(widths []int, wrapable []bool, maxWidth int) []int {
	widths = append([]int(nil), widths...)
	totalWidth := sumInts(widths)
	excessWidth := totalWidth - maxWidth
	anyWrapable := false
	for _, allowWrap := range wrapable {
		if allowWrap {
			anyWrapable = true
			break
		}
	}
	if anyWrapable {
		for totalWidth != 0 && excessWidth > 0 {
			maxColumn := 0
			found := false
			for index, width := range widths {
				if wrapable[index] && (!found || width > maxColumn) {
					maxColumn = width
					found = true
				}
			}
			secondMaxColumn := 0
			for index, width := range widths {
				if wrapable[index] && width != maxColumn && width > secondMaxColumn {
					secondMaxColumn = width
				}
			}
			columnDifference := maxColumn - secondMaxColumn
			ratios := make([]int, len(widths))
			anyRatios := false
			for index, width := range widths {
				if width == maxColumn && wrapable[index] {
					ratios[index] = 1
					anyRatios = true
				}
			}
			if !anyRatios || columnDifference == 0 {
				break
			}
			maxReduce := make([]int, len(widths))
			for index := range maxReduce {
				if excessWidth < columnDifference {
					maxReduce[index] = excessWidth
				} else {
					maxReduce[index] = columnDifference
				}
			}
			widths = ratiopkg.RatioReduce(excessWidth, ratios, maxReduce, widths)
			totalWidth = sumInts(widths)
			excessWidth = totalWidth - maxWidth
		}
	}
	return widths
}

// getPaddingWidth returns the extra width from padding for a column. It
// mirrors Table._get_padding_width.
func (t *Table) getPaddingWidth(columnIndex int) int {
	_, padRight, _, padLeft := paddingpkg.UnpackPadding(t.Padding)
	if t.CollapsePadding {
		padLeft = 0
		padRight = tableAbs(padLeft - padRight)
	}
	if !t.PadEdge {
		if columnIndex == 0 {
			padLeft = 0
		}
		if columnIndex == len(t.Columns)-1 {
			padRight = 0
		}
	}
	return padLeft + padRight
}

// tableAbs returns the absolute value of value.
func tableAbs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// measureColumn gets the minimum and maximum width of the column. It mirrors
// Table._measure_column.
func (t *Table) measureColumn(console core.Console, options geometry.ConsoleOptions, column *Column) core.Measurement {
	maxWidth := options.MaxWidth
	if maxWidth < 1 {
		return core.Measurement{Minimum: 0, Maximum: 0}
	}
	paddingWidth := t.getPaddingWidth(column.Index)
	if column.Width != nil {
		width := *column.Width + paddingWidth
		return core.Measurement{Minimum: width, Maximum: width}.WithMaximum(maxWidth)
	}
	minWidths := make([]int, 0)
	maxWidths := make([]int, 0)
	for _, cell := range t.getCells(console, column.Index, column) {
		measurement := core.Measurement{}.Get(console, options, cell.renderable)
		minWidths = append(minWidths, measurement.Minimum)
		maxWidths = append(maxWidths, measurement.Maximum)
	}
	minimum := 1
	if len(minWidths) > 0 {
		minimum = tableMaxInts(minWidths)
	}
	maximum := maxWidth
	if len(maxWidths) > 0 {
		maximum = tableMaxInts(maxWidths)
	}
	measurement := core.Measurement{Minimum: minimum, Maximum: maximum}.WithMaximum(maxWidth)
	var minWidth, maxWidthLimit *int
	if column.MinWidth != nil {
		value := *column.MinWidth + paddingWidth
		minWidth = &value
	}
	if column.MaxWidth != nil {
		value := *column.MaxWidth + paddingWidth
		maxWidthLimit = &value
	}
	return measurement.Clamp(minWidth, maxWidthLimit)
}

// getCells returns all the cells of a column with padding and optional header
// and footer. It mirrors Table._get_cells.
func (t *Table) getCells(console core.Console, columnIndex int, column *Column) []tableCell {
	collapsePadding := t.CollapsePadding
	padEdge := t.PadEdge
	top, right, bottom, left := paddingpkg.UnpackPadding(t.Padding)
	anyPadding := top != 0 || right != 0 || bottom != 0 || left != 0

	firstColumn := columnIndex == 0
	lastColumn := columnIndex == len(t.Columns)-1

	type paddingKey struct {
		firstRow bool
		lastRow  bool
	}
	paddingCache := make(map[paddingKey][4]int)
	getPadding := func(firstRow, lastRow bool) [4]int {
		key := paddingKey{firstRow: firstRow, lastRow: lastRow}
		if cached, ok := paddingCache[key]; ok {
			return cached
		}
		padTop, padRight, padBottom, padLeft := top, right, bottom, left
		if collapsePadding {
			if !firstColumn {
				padLeft = max(0, padLeft-padRight)
			}
			if !lastRow {
				padBottom = max(0, padTop-padBottom)
			}
		}
		if !padEdge {
			if firstColumn {
				padLeft = 0
			}
			if lastColumn {
				padRight = 0
			}
			if firstRow {
				padTop = 0
			}
			if lastRow {
				padBottom = 0
			}
		}
		result := [4]int{padTop, padRight, padBottom, padLeft}
		paddingCache[key] = result
		return result
	}

	type rawCell struct {
		style      stylepkg.Style
		renderable geometry.RenderableType
	}
	header := column.Header
	if header == nil {
		header = ""
	}
	footer := column.Footer
	if footer == nil {
		footer = ""
	}
	rawCells := make([]rawCell, 0)
	if t.ShowHeader {
		headerStyle := console.GetStyle(t.HeaderStyle)
		columnHeaderStyle := console.GetStyle(column.HeaderStyle)
		rawCells = append(rawCells, rawCell{style: headerStyle.Add(&columnHeaderStyle), renderable: header})
	}
	cellStyle := console.GetStyle(column.Style)
	for _, cell := range column.cells {
		rawCells = append(rawCells, rawCell{style: cellStyle, renderable: cell})
	}
	if t.ShowFooter {
		footerStyle := console.GetStyle(t.FooterStyle)
		columnFooterStyle := console.GetStyle(column.FooterStyle)
		rawCells = append(rawCells, rawCell{style: footerStyle.Add(&columnFooterStyle), renderable: footer})
	}

	cells := make([]tableCell, 0, len(rawCells))
	if anyPadding {
		for index, raw := range rawCells {
			first := index == 0
			last := index == len(rawCells)-1
			pad := getPadding(first, last)
			padded := paddingpkg.NewPadding(raw.renderable, [4]int{pad[0], pad[1], pad[2], pad[3]})
			vertical := tableCellVertical(raw.renderable)
			if vertical == "" {
				vertical = columnVertical(column)
			}
			cells = append(cells, tableCell{style: raw.style, renderable: padded, vertical: vertical})
		}
	} else {
		for _, raw := range rawCells {
			vertical := tableCellVertical(raw.renderable)
			if vertical == "" {
				vertical = columnVertical(column)
			}
			cells = append(cells, tableCell{style: raw.style, renderable: raw.renderable, vertical: vertical})
		}
	}
	return cells
}

// tableCellVertical returns the vertical alignment exposed by a cell
// renderable, mirroring Python's getattr(renderable, "vertical", None).
func tableCellVertical(renderable any) geometry.VerticalAlignMethod {
	if renderable == nil {
		return ""
	}
	if provider, ok := renderable.(interface {
		VerticalAlign() geometry.VerticalAlignMethod
	}); ok {
		if vertical := provider.VerticalAlign(); vertical != "" {
			return vertical
		}
	}
	rv := reflect.ValueOf(renderable)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Struct {
		field := rv.FieldByName("Vertical")
		if field.IsValid() && field.Kind() == reflect.String {
			return geometry.VerticalAlignMethod(field.String())
		}
	}
	return ""
}

// tableBoxSegments holds the left, right and divider segments of a box row.
type tableBoxSegments struct {
	left    core.Segment
	right   core.Segment
	divider core.Segment
}

// tableRenderContext holds the shared state used while rendering table rows.
type tableRenderContext struct {
	console     core.Console
	options     geometry.ConsoleOptions
	widths      []int
	columns     []*Column
	box         *boxpkg.Box
	boxSegments [3]tableBoxSegments
	borderStyle stylepkg.Style
	newLine     core.Segment
	showHeader  bool
	showFooter  bool
	showEdge    bool
	showLines   bool
	leading     int
}

// tableRowCells collects the cells of every column and groups them by row.
func (t *Table) tableRowCells(console core.Console) [][]tableCell {
	columnCells := make([][]tableCell, len(t.Columns))
	for index, column := range t.Columns {
		columnCells[index] = t.getCells(console, index, column)
	}
	// row_cells = list(zip(*_column_cells))
	rowCount := 0
	if len(columnCells) > 0 {
		rowCount = len(columnCells[0])
		for _, cells := range columnCells[1:] {
			if len(cells) < rowCount {
				rowCount = len(cells)
			}
		}
	}
	rowCells := make([][]tableCell, rowCount)
	for rowIndex := 0; rowIndex < rowCount; rowIndex++ {
		row := make([]tableCell, len(t.Columns))
		for columnIndex := range t.Columns {
			row[columnIndex] = columnCells[columnIndex][rowIndex]
		}
		rowCells[rowIndex] = row
	}
	return rowCells
}

// tableBox resolves the table border box for the current options.
func (t *Table) tableBox(console core.Console, options geometry.ConsoleOptions) *boxpkg.Box {
	if t.Box == nil {
		return nil
	}
	safeBox := console.SafeBoxEnabled()
	if t.SafeBox != nil {
		safeBox = *t.SafeBox
	}
	substituted := t.Box.Substitute(options, safeBox)
	if !t.ShowHeader {
		substituted = substituted.GetPlainHeadedBox()
	}
	return &substituted
}

// tableBoxRowSegments returns the styled box edges for head, mid and foot rows.
func tableBoxRowSegments(box *boxpkg.Box, borderStyle stylepkg.Style) [3]tableBoxSegments {
	if box == nil {
		return [3]tableBoxSegments{}
	}
	return [3]tableBoxSegments{
		{
			left:    core.Segment{Text: box.HeadLeft, Style: &borderStyle},
			right:   core.Segment{Text: box.HeadRight, Style: &borderStyle},
			divider: core.Segment{Text: box.HeadVertical, Style: &borderStyle},
		},
		{
			left:    core.Segment{Text: box.MidLeft, Style: &borderStyle},
			right:   core.Segment{Text: box.MidRight, Style: &borderStyle},
			divider: core.Segment{Text: box.MidVertical, Style: &borderStyle},
		},
		{
			left:    core.Segment{Text: box.FootLeft, Style: &borderStyle},
			right:   core.Segment{Text: box.FootRight, Style: &borderStyle},
			divider: core.Segment{Text: box.FootVertical, Style: &borderStyle},
		},
	}
}

// renderTable renders the rows and borders of the table. It mirrors
// Table._render.
func (t *Table) renderTable(console core.Console, options geometry.ConsoleOptions, widths []int) []core.Segment {
	segments := make([]core.Segment, 0)

	tableStyle := console.GetStyle(t.Style)
	borderStyleValue := console.GetStyle(t.BorderStyle)
	borderStyle := tableStyle.Add(&borderStyleValue)

	rowCells := t.tableRowCells(console)
	box := t.tableBox(console, options)
	newLine := core.Line()
	ctx := &tableRenderContext{
		console:     console,
		options:     options,
		widths:      widths,
		columns:     t.Columns,
		box:         box,
		boxSegments: tableBoxRowSegments(box, borderStyle),
		borderStyle: borderStyle,
		newLine:     newLine,
		showHeader:  t.ShowHeader,
		showFooter:  t.ShowFooter,
		showEdge:    t.ShowEdge,
		showLines:   t.ShowLines,
		leading:     t.Leading,
	}

	if box != nil && ctx.showEdge {
		segments = append(segments, core.Segment{Text: box.GetTop(widths), Style: &borderStyle})
		segments = append(segments, newLine)
	}
	for index, rowCell := range rowCells {
		segments = append(segments, t.renderTableRow(ctx, index, len(rowCells), rowCell)...)
	}
	if box != nil && ctx.showEdge {
		segments = append(segments, core.Segment{Text: box.GetBottom(widths), Style: &borderStyle})
		segments = append(segments, newLine)
	}
	return segments
}

// renderTableRow renders one row of the table, including its box elements.
func (t *Table) renderTableRow(ctx *tableRenderContext, index, rowCount int, rowCell []tableCell) []core.Segment {
	first := index == 0
	last := index == rowCount-1
	headerRow := first && ctx.showHeader
	footerRow := last && ctx.showFooter
	row := t.tableRowAt(ctx, index, headerRow, footerRow)
	rowStyle := t.tableRowStyle(ctx, index, headerRow, footerRow)
	cells, maxHeight := renderTableCells(ctx, rowCell, rowStyle)
	rowHeight := tableRowHeight(cells)
	alignTableCells(ctx, rowCell, cells, rowStyle, headerRow, footerRow, rowHeight, maxHeight)

	segments := make([]core.Segment, 0)
	if ctx.box == nil {
		return appendTableCells(segments, cells, ctx.newLine, maxHeight)
	}
	if last && ctx.showFooter {
		segments = append(segments, core.Segment{Text: ctx.box.GetRow(ctx.widths, boxpkg.BoxRowFoot, ctx.showEdge), Style: &ctx.borderStyle})
		segments = append(segments, ctx.newLine)
	}
	segments = appendBoxedTableCells(segments, ctx, cells, rowStyle, first, last, maxHeight)
	if first && ctx.showHeader {
		segments = append(segments, core.Segment{Text: ctx.box.GetRow(ctx.widths, boxpkg.BoxRowHead, ctx.showEdge), Style: &ctx.borderStyle})
		segments = append(segments, ctx.newLine)
	}
	return appendTableSectionDivider(segments, ctx, index, rowCount, row, headerRow)
}

// tableRowAt returns the data row for a rendered row, or nil for header and
// footer rows.
func (t *Table) tableRowAt(ctx *tableRenderContext, index int, headerRow, footerRow bool) *Row {
	if headerRow || footerRow {
		return nil
	}
	rowIndex := index
	if ctx.showHeader {
		rowIndex--
	}
	if rowIndex < 0 || rowIndex >= len(t.Rows) {
		return nil
	}
	return &t.Rows[rowIndex]
}

// tableRowStyle returns the style applied to the background of a row.
func (t *Table) tableRowStyle(ctx *tableRenderContext, index int, headerRow, footerRow bool) stylepkg.Style {
	if headerRow || footerRow {
		return stylepkg.NullStyle()
	}
	rowIndex := index
	if ctx.showHeader {
		rowIndex--
	}
	return t.GetRowStyle(ctx.console, rowIndex)
}

// renderTableCells renders the cells of one row and returns their lines and
// the maximum height.
func renderTableCells(ctx *tableRenderContext, rowCell []tableCell, rowStyle stylepkg.Style) ([][][]core.Segment, int) {
	maxHeight := 1
	cells := make([][][]core.Segment, len(ctx.widths))
	for cellIndex, width := range ctx.widths {
		cell := rowCell[cellIndex]
		column := ctx.columns[cellIndex]
		justify := columnJustify(column)
		noWrap := column.NoWrap
		overflow := columnOverflow(column)
		highlight := column.Highlight
		renderOptions := ctx.options.Update(
			geometry.WithOptionsWidth(width),
			geometry.WithOptionsJustify(&justify),
			geometry.WithOptionsNoWrap(&noWrap),
			geometry.WithOptionsOverflow(&overflow),
			geometry.WithOptionsHeight(nil),
			geometry.WithOptionsHighlight(&highlight),
		)
		lineStyle := cell.style.Add(&rowStyle)
		lines := ctx.console.RenderLines(cell.renderable, &renderOptions, core.WithRenderLinesStyle(lineStyle))
		if len(lines) > maxHeight {
			maxHeight = len(lines)
		}
		cells[cellIndex] = lines
	}
	return cells, maxHeight
}

// tableRowHeight returns the tallest rendered cell of a row.
func tableRowHeight(cells [][][]core.Segment) int {
	rowHeight := 0
	for _, cellLines := range cells {
		if len(cellLines) > rowHeight {
			rowHeight = len(cellLines)
		}
	}
	return rowHeight
}

// alignTableCells aligns each rendered cell vertically within the row.
func alignTableCells(ctx *tableRenderContext, rowCell []tableCell, cells [][][]core.Segment, rowStyle stylepkg.Style, headerRow, footerRow bool, rowHeight, maxHeight int) {
	for cellIndex, width := range ctx.widths {
		cell := rowCell[cellIndex]
		vertical := cell.vertical
		if headerRow {
			vertical = geometry.VerticalAlignBottom
		} else if footerRow {
			vertical = geometry.VerticalAlignTop
		}
		cellStyle := cell.style.Add(&rowStyle)
		var aligned [][]core.Segment
		switch vertical {
		case geometry.VerticalAlignMiddle:
			aligned = core.AlignMiddle(cells[cellIndex], width, rowHeight, &cellStyle)
		case geometry.VerticalAlignBottom:
			aligned = core.AlignBottom(cells[cellIndex], width, rowHeight, &cellStyle)
		default:
			aligned = core.AlignTop(cells[cellIndex], width, rowHeight, &cellStyle)
		}
		cells[cellIndex] = core.SetShape(aligned, width, core.WithSegmentHeight(maxHeight))
	}
}

// appendTableCells appends rows of rendered cells without box edges.
func appendTableCells(segments []core.Segment, cells [][][]core.Segment, newLine core.Segment, maxHeight int) []core.Segment {
	for lineNo := 0; lineNo < maxHeight; lineNo++ {
		for _, renderedCell := range cells {
			segments = append(segments, renderedCell[lineNo]...)
		}
		segments = append(segments, newLine)
	}
	return segments
}

// appendBoxedTableCells appends rows of rendered cells framed by box edges.
func appendBoxedTableCells(segments []core.Segment, ctx *tableRenderContext, cells [][][]core.Segment, rowStyle stylepkg.Style, first, last bool, maxHeight int) []core.Segment {
	left, right, divider := ctx.boxRowEdge(first, last)
	// If the column divider is whitespace also style it with the row background.
	if strings.TrimSpace(divider.Text) == "" {
		background := rowStyle.BackgroundStyle()
		dividerStyle := background.Add(divider.Style)
		divider = core.Segment{Text: divider.Text, Style: &dividerStyle}
	}
	for lineNo := 0; lineNo < maxHeight; lineNo++ {
		if ctx.showEdge {
			segments = append(segments, left)
		}
		for cellIndex, renderedCell := range cells {
			segments = append(segments, renderedCell[lineNo]...)
			if cellIndex != len(cells)-1 {
				segments = append(segments, divider)
			}
		}
		if ctx.showEdge {
			segments = append(segments, right)
		}
		segments = append(segments, ctx.newLine)
	}
	return segments
}

// boxRowEdge returns the left, right and divider segments of a box row.
func (ctx *tableRenderContext) boxRowEdge(first, last bool) (left, right, divider core.Segment) {
	tripleIndex := 1
	if first {
		tripleIndex = 0
	} else if last {
		tripleIndex = 2
	}
	triple := ctx.boxSegments[tripleIndex]
	return triple.left, triple.right, triple.divider
}

// appendTableSectionDivider appends the divider that follows a row section.
func appendTableSectionDivider(segments []core.Segment, ctx *tableRenderContext, index, rowCount int, row *Row, headerRow bool) []core.Segment {
	endSection := row != nil && row.EndSection
	if !ctx.showLines && ctx.leading == 0 && !endSection {
		return segments
	}
	last := index == rowCount-1
	if last || (ctx.showFooter && index >= rowCount-2) || (ctx.showHeader && headerRow) {
		return segments
	}
	if ctx.leading != 0 {
		segments = append(segments, core.Segment{
			Text:  strings.Repeat(ctx.box.GetRow(ctx.widths, boxpkg.BoxRowMid, ctx.showEdge), ctx.leading),
			Style: &ctx.borderStyle,
		})
	} else {
		segments = append(segments, core.Segment{
			Text:  ctx.box.GetRow(ctx.widths, boxpkg.BoxRowRow, ctx.showEdge),
			Style: &ctx.borderStyle,
		})
	}
	segments = append(segments, ctx.newLine)
	return segments
}

// sumInts returns the sum of the ints.
func sumInts(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

// tableMaxInts returns the largest int in a non-empty slice.
func tableMaxInts(values []int) int {
	maximum := values[0]
	for _, value := range values[1:] {
		if value > maximum {
			maximum = value
		}
	}
	return maximum
}

// ReprMimeBundle implements Jupyter support, mirroring
// JupyterMixin._repr_mimebundle_.
func (t *Table) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), t, include, exclude)
}

var (
	_ core.Renderable = (*Table)(nil)
	_ core.Measurable = (*Table)(nil)
)
