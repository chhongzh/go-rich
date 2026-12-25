package richtest

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/align"
	boxpkg "github.com/chhongzh/go-rich/box"
	cellspkg "github.com/chhongzh/go-rich/cells"
	colorpkg "github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/filesize"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/json"
	"github.com/chhongzh/go-rich/pretty"
	tablepkg "github.com/chhongzh/go-rich/table"
	treepkg "github.com/chhongzh/go-rich/tree"
)

// dataTestConsole is a console with a captured buffer and a fixed,
// deterministic configuration.
type dataTestConsole struct {
	*consolepkg.Console
	buf *bytes.Buffer
}

// dataTestNewCon creates a console writing to a buffer with the given width
// and color system ("" or "none" disables color).
func dataTestNewCon(width int, color string) *dataTestConsole {
	var buf bytes.Buffer
	opts := []consolepkg.ConsoleOption{
		consolepkg.WithFile(&buf),
		consolepkg.WithWidth(width),
		consolepkg.WithForceTerminal(false),
		consolepkg.WithEnviron(map[string]string{}),
		consolepkg.WithLegacyWindows(false),
	}
	if color == "" {
		opts = append(opts, consolepkg.WithColorSystem("none"))
	} else {
		opts = append(opts, consolepkg.WithColorSystem(color))
	}
	return &dataTestConsole{Console: consolepkg.NewConsole(opts...), buf: &buf}
}

// String returns the captured output.
func (c *dataTestConsole) String() string { return c.buf.String() }

// dataTestRender prints obj to a fresh console and returns the output.
func dataTestRender(c *dataTestConsole, obj any, opts ...core.PrintOption) string {
	c.buf.Reset()
	c.PrintWith([]any{obj}, opts...)
	return c.buf.String()
}

// dataTestMeas measures obj with the console's default options.
func dataTestMeas(c *dataTestConsole, obj any) []int {
	m := c.Measure(obj, nil)
	return []int{m.Minimum, m.Maximum}
}

// iptr returns a pointer to v.
func iptr(v int) *int { return &v }

// dataTestASCIIWriter is a writer reporting an ascii encoding.
type dataTestASCIIWriter struct{ bytes.Buffer }

func (w *dataTestASCIIWriter) Encoding() string { return "ascii" }

func (w *dataTestASCIIWriter) IsTerminal() bool { return false }

func dataTestCopysignZero() float64 { return math.Copysign(0, -1) }

func dataTestInf() float64 { return math.Inf(1) }

// dataTestScenarios renders the scenarios shared with the Python oracle.
func dataTestScenarios() map[string]any {
	out := map[string]any{}
	// 1 basic
	c := dataTestNewCon(40, "")
	t := tablepkg.NewTable(tablepkg.WithTableTitle("test table"), tablepkg.WithTableCaption("table caption"))
	t.AddColumn("foo", tablepkg.WithColumnFooter(core.NewText("total")), tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnOverflow(geometry.OverflowEllipsis))
	t.AddColumn("bar", tablepkg.WithColumnJustify(geometry.JustifyCenter))
	t.AddColumn("baz", tablepkg.WithColumnJustify(geometry.JustifyRight))
	t.AddRow("Averlongwordgoeshere", "banana pancakes", nil)
	out["basic"] = dataTestRender(c, t)
	// 2 expand
	t.Expand = true
	out["expand"] = dataTestRender(c, t)
	// 3 width 25
	t.Expand = false
	t.Width = iptr(25)
	out["width25"] = dataTestRender(c, t)
	// 4 center
	out["width25_center"] = dataTestRender(c, t, core.WithPrintJustify(geometry.JustifyCenter))
	// 5 showlines
	t.Width = nil
	t.ShowLines = true
	t.ShowFooter = true
	t.RowStyles = []any{"red", "yellow"}
	t.AddRow("Coffee")
	t.AddRow("Coffee", "Chocolate", nil, "cinnamon")
	out["showlines"] = dataTestRender(c, t)
	// 6
	t.ShowLines = false
	t.ShowEdge = false
	t.Padding = 1
	out["noedge_pad1"] = dataTestRender(c, t)
	// 7
	t.ShowEdge = true
	t.Padding = [2]int{0, 1}
	t.Box = nil
	out["nobox"] = dataTestRender(c, t)
	// 8 grid
	{
		cc := dataTestNewCon(30, "")
		g := tablepkg.NewTableGrid()
		g.SetPadding([2]int{0, 1})
		g.AddColumn("")
		g.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyRight))
		g.AddColumn("")
		g.AddRow("a", "bb", "ccc")
		g.AddRow("dddd", "e", "ff")
		out["grid"] = dataTestRender(cc, g)
	}
	// 9 grid expand
	{
		cc := dataTestNewCon(30, "")
		g2 := tablepkg.NewTableGrid()
		g2.SetPadding([2]int{0, 2})
		g2.Expand = true
		g2.AddColumn("")
		g2.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyCenter))
		g2.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyRight))
		g2.AddRow("a", "bb", "ccc")
		g2.AddRow("dddd", "e", "ff")
		out["grid_expand"] = dataTestRender(cc, g2)
	}
	// 10 styled
	{
		cc := dataTestNewCon(40, "standard")
		ts := tablepkg.NewTable(tablepkg.WithTableTitle("Styled"), tablepkg.WithTableCaption("Cap"))
		ts.HeaderStyle = "bold magenta"
		ts.BorderStyle = "green"
		ts.TitleStyle = "bold red"
		ts.CaptionStyle = "cyan"
		ts.Style = "on black"
		ts.AddColumn("Name", tablepkg.WithColumnStyle("cyan"), tablepkg.WithColumnJustify(geometry.JustifyLeft))
		ts.AddColumn("Value", tablepkg.WithColumnStyle("green"), tablepkg.WithColumnJustify(geometry.JustifyRight), tablepkg.WithColumnHeaderStyle("bold yellow"), tablepkg.WithColumnFooterStyle("bold blue"), tablepkg.WithColumnFooter("F"))
		ts.AddRowWith([]any{"alpha", "1"}, tablepkg.WithRowStyle("on blue"))
		ts.AddRow("beta", "2")
		ts.ShowFooter = true
		out["styled"] = dataTestRender(cc, ts)
	}
	// 11 valign
	{
		cc := dataTestNewCon(30, "")
		tv := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableBox(boxpkg.SQUARE))
		tv.AddColumn("", tablepkg.WithColumnVertical(geometry.VerticalAlignMiddle))
		tv.AddColumn("", tablepkg.WithColumnVertical(geometry.VerticalAlignBottom))
		tv.AddRow("foo", "bar\nbar\nbar")
		out["valign"] = dataTestRender(cc, tv)
	}
	// 12 ratio
	{
		cc := dataTestNewCon(40, "")
		tr := tablepkg.NewTable(tablepkg.WithTableExpand(true))
		tr.AddColumn("a", tablepkg.WithColumnRatio(1))
		tr.AddColumn("b", tablepkg.WithColumnRatio(2))
		tr.AddColumn("c", tablepkg.WithColumnRatio(1))
		tr.AddRow("x", "y", "z")
		out["ratio"] = dataTestRender(cc, tr)
	}
	// 13 min_width
	{
		cc := dataTestNewCon(40, "")
		tm := tablepkg.NewTable("foo", tablepkg.WithTableMinWidth(20))
		tm.AddRow("bar")
		out["min_width"] = dataTestRender(cc, tm)
	}
	// 14 substitutions
	subst := []struct {
		name string
		box  *boxpkg.Box
	}{
		{"none", nil},
		{"heavy_head", &boxpkg.HEAVY_HEAD},
		{"square_double", &boxpkg.SQUARE_DOUBLE_HEAD},
		{"minimal_double", &boxpkg.MINIMAL_DOUBLE_HEAD},
		{"ascii_double", &boxpkg.ASCII_DOUBLE_HEAD},
	}
	for _, s := range subst {
		cc := dataTestNewCon(30, "")
		tt := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableBox(s.box))
		tt.AddColumn("")
		tt.AddColumn("")
		tt.AddRow("1", "2")
		tt.AddRow("3", "4")
		out["subst_"+s.name] = dataTestRender(cc, tt)
	}
	// 15 leading + section
	{
		cc := dataTestNewCon(30, "")
		tsec := tablepkg.NewTable("foo", tablepkg.WithTableLeading(1))
		tsec.AddRow("row1")
		tsec.AddRowWith([]any{"row2"}, tablepkg.WithRowEndSection(true))
		tsec.AddRow("row3")
		tsec.AddRow("row4")
		tsec.AddSection()
		tsec.AddRow("row5")
		out["leading_section"] = dataTestRender(cc, tsec)
	}
	// 16 highlight
	{
		cc := dataTestNewCon(30, "standard")
		th := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableHighlight(true))
		th.AddRow("1", "'FOO'")
		out["highlight"] = dataTestRender(cc, th)
	}
	// 17 multiline
	{
		cc := dataTestNewCon(30, "")
		tm2 := tablepkg.NewTable(tablepkg.WithTableShowHeader(false))
		tm2.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyCenter), tablepkg.WithColumnOverflow(geometry.OverflowCrop), tablepkg.WithColumnWidth(6))
		tm2.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyRight), tablepkg.WithColumnOverflow(geometry.OverflowFold), tablepkg.WithColumnWidth(8))
		tm2.AddColumn("", tablepkg.WithColumnJustify(geometry.JustifyFull), tablepkg.WithColumnWidth(9))
		tm2.AddRow("hello world", "one two three", "a b c d e f")
		out["multiline"] = dataTestRender(cc, tm2)
	}
	// 18 collapse
	{
		cc := dataTestNewCon(30, "")
		tc := tablepkg.NewTable(tablepkg.WithTablePadding([2]int{1, 2}), tablepkg.WithTableCollapsePadding(true), tablepkg.WithTablePadEdge(false))
		tc.AddColumn("A")
		tc.AddColumn("B")
		tc.AddRow("1", "2")
		tc.AddRow("3", "4")
		out["collapse"] = dataTestRender(cc, tc)
	}
	// 19 pad_edge false
	{
		cc := dataTestNewCon(30, "")
		tc2 := tablepkg.NewTable(tablepkg.WithTablePadding([2]int{1, 2}), tablepkg.WithTablePadEdge(false))
		tc2.AddColumn("A")
		tc2.AddColumn("B")
		tc2.AddRow("1", "2")
		tc2.AddRow("3", "4")
		out["padedge_false"] = dataTestRender(cc, tc2)
	}
	// 20 title justify
	{
		cc := dataTestNewCon(30, "")
		tj := tablepkg.NewTable("col", tablepkg.WithTableTitle("Title"), tablepkg.WithTableCaption("Caption"), tablepkg.WithTableTitleJustify(geometry.JustifyLeft), tablepkg.WithTableCaptionJustify(geometry.JustifyRight))
		tj.AddRow("val")
		out["title_justify"] = dataTestRender(cc, tj)
	}
	// 21 no columns
	{
		cc := dataTestNewCon(30, "")
		out["nocolumns"] = dataTestRender(cc, tablepkg.NewTable())
	}
	// 22 row styles
	{
		cc := dataTestNewCon(30, "")
		trow := tablepkg.NewTable("A", "B", tablepkg.WithTableRowStyles("dim", "red"))
		trow.AddRow("1", "2")
		trow.AddRow("3", "4")
		trow.AddRow("5", "6")
		out["row_styles"] = dataTestRender(cc, trow)
	}
	// measures
	{
		c60 := dataTestNewCon(60, "")
		t := tablepkg.NewTable(tablepkg.WithTableTitle("test table"), tablepkg.WithTableCaption("table caption"), tablepkg.WithTableExpand(false))
		t.AddColumn("foo", tablepkg.WithColumnFooter(core.NewText("total")), tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnOverflow(geometry.OverflowEllipsis))
		t.AddColumn("bar", tablepkg.WithColumnJustify(geometry.JustifyCenter))
		t.AddColumn("baz", tablepkg.WithColumnJustify(geometry.JustifyRight))
		t.AddRow("Averlongwordgoeshere", "banana pancakes", nil)
		out["meas_basic"] = dataTestMeas(c60, t)
		t.Expand = true
		out["meas_basic_expand"] = dataTestMeas(c60, t)
		t.Width = iptr(20)
		out["meas_width20"] = dataTestMeas(c60, t)
		t.Expand = false
		out["meas_width20_noexpand"] = dataTestMeas(c60, t)
		tm := tablepkg.NewTable("foo", tablepkg.WithTableMinWidth(30))
		tm.AddRow("bar")
		out["meas_min_width"] = dataTestMeas(dataTestNewCon(100, ""), tm)
		out["meas_width_neg"] = dataTestMeas(dataTestNewCon(100, ""), tablepkg.NewTable("test_header", tablepkg.WithTableWidth(-1)))
		out["meas_width_none_10"] = dataTestMeas(dataTestNewCon(100, ""), tablepkg.NewTable("test_header"))
	}
	// trees
	{
		tree := treepkg.NewTree("foo")
		tree.Add("bar")
		tree.Add("mushroom risotto")
		out["tree_measure"] = dataTestMeas(dataTestNewCon(80, ""), tree)
	}
	{
		cc := dataTestNewCon(20, "standard")
		tree := treepkg.NewTree("foo", treepkg.WithTreeHideRoot(true))
		tree.Add("bar", treepkg.WithTreeStyle("italic"))
		baz := tree.Add("baz", treepkg.WithTreeGuideStyle("bold red"), treepkg.WithTreeStyle("on blue"))
		baz.Add("1")
		baz.Add("2")
		tree.Add("egg")
		out["tree_hideroot"] = dataTestRender(cc, tree)
	}
	{
		cc := dataTestNewCon(20, "standard")
		tree := treepkg.NewTree("foo")
		tree.Add("bar", treepkg.WithTreeStyle("italic"))
		baz := tree.Add("baz", treepkg.WithTreeGuideStyle("bold red"), treepkg.WithTreeStyle("on blue"))
		baz.Add("1")
		baz.Add("2")
		tree.Add("egg")
		out["tree_styled"] = dataTestRender(cc, tree)
	}
	{
		cc := dataTestNewCon(20, "")
		tree := treepkg.NewTree("foo")
		n := tree.Add("bar")
		n.Add("baz")
		n.Add("qux")
		tree.Add("egg")
		out["tree_nested"] = dataTestRender(cc, tree)
	}
	{
		cc := dataTestNewCon(20, "")
		tree := treepkg.NewTree("foo")
		n := tree.Add("bar")
		n.Expanded = false
		n.Add("hidden")
		tree.Add("egg")
		out["tree_collapsed"] = dataTestRender(cc, tree)
	}
	// pretty
	type pk struct {
		name string
		obj  any
		opts []pretty.PrettyOption
	}
	prettyCases := []pk{
		{"list", []any{1, 2, 3}, nil},
		{"dict", map[string]any{"b": 2, "a": 1}, nil},
		{"nested", map[string]any{"foo": []any{1, 2, 3}, "bar": map[string]any{"egg": "baz", "words": []string{"Hello World", "Hello World", "Hello World", "Hello World"}}}, nil},
		{"nested_w40", map[string]any{"foo": []any{1, 2, 3}, "bar": map[string]any{"egg": "baz", "words": []string{"Hello World", "Hello World", "Hello World", "Hello World"}}}, []pretty.PrettyOption{pretty.WithPrettyMaxWidth(40)}},
		{"expand_all", []any{1, []any{2, 3}, map[string]any{"a": 4}}, []pretty.PrettyOption{pretty.WithPrettyExpandAll(true)}},
		{"max_length", []any{1, 2, 3, 4, 5, 6}, []pretty.PrettyOption{pretty.WithPrettyMaxLength(2)}},
		{"max_string", []any{"HelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHelloHello"}, []pretty.PrettyOption{pretty.WithPrettyMaxString(8)}},
		{"max_depth", map[string]any{"foo": map[string]any{"bar": map[string]any{"baz": 1}}}, []pretty.PrettyOption{pretty.WithPrettyMaxDepth(2)}},
		{"float", []any{0.9, 1.0, 1e16, 1e15, 100.123}, nil},
		{"bool_none", []any{true, false, nil}, nil},
		{"empty", []any{}, nil},
		{"empty_dict", map[string]any{}, nil},
		{"tuple", core.Tuple{1}, nil},
	}
	for _, pc := range prettyCases {
		out["pretty_"+pc.name] = pretty.PrettyRepr(pc.obj, pc.opts...)
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_render"] = dataTestRender(cc, pretty.NewPretty(map[string]any{"foo": []any{1, 2, 3}, "bar": "Hello World"}))
	}
	{
		cc := dataTestNewCon(80, "standard")
		out["pretty_render_color"] = dataTestRender(cc, pretty.NewPretty(map[string]any{"foo": []any{1, 2, 3}, "bar": "Hello World"}))
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_render_guides"] = dataTestRender(cc, pretty.NewPretty([]any{100, 200}, pretty.WithPrettyIndentGuides(true)), core.WithPrintWidth(8))
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_render_expandall"] = dataTestRender(cc, pretty.NewPretty([]any{1, []any{2, 3}}, pretty.WithPrettyExpandAll(true)))
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_render_maxdepth"] = dataTestRender(cc, pretty.NewPretty(map[string]any{"foo": map[string]any{"bar": true}}, pretty.WithPrettyMaxDepth(1)))
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_insert_line"] = dataTestRender(cc, pretty.NewPretty(core.Tuple{1}, pretty.WithPrettyInsertLine(true), pretty.WithPrettyExpandAll(true)))
	}
	{
		cc := dataTestNewCon(80, "")
		out["pretty_measure"] = dataTestMeas(cc, pretty.NewPretty([]string{"alpha", "beta", "delta", "gamma"}, pretty.WithPrettyExpandAll(true)))
	}
	// json
	jsonCases := []struct {
		name string
		text string
		opts []json.JSONOption
	}{
		{"basic", `{"name": "rich", "count": 3, "items": [1, 2, 3], "nested": {"a": true, "b": null}}`, nil},
		{"compact", `{"name": "rich", "count": 3}`, []json.JSONOption{json.WithJSONIndent(nil)}},
		{"indent4", `{"a": [1, 2]}`, []json.JSONOption{json.WithJSONIndent(4)}},
		{"sort", `{"b": 1, "a": 2}`, []json.JSONOption{json.WithJSONSortKeys(true)}},
		{"ensure_ascii", `{"café": "naïve"}`, []json.JSONOption{json.WithJSONEnsureASCII(true)}},
		{"unicode", `{"café": "naïve"}`, nil},
		{"no_highlight", `{"a": 1}`, []json.JSONOption{json.WithJSONHighlight(false)}},
		{"floats", `[1.0, 1e6, 1.5, -0.0, 123456789.0, 1e16]`, nil},
		{"indent_str", `{"a": [1, 2]}`, []json.JSONOption{json.WithJSONIndent("--")}},
		{"top_array", `[{"a": 1}, {"b": [true, false]}]`, nil},
	}
	for _, jc := range jsonCases {
		cc := dataTestNewCon(60, "")
		out["json_"+jc.name] = dataTestRender(cc, json.NewJSON(jc.text, jc.opts...))
	}
	{
		cc := dataTestNewCon(60, "standard")
		out["json_color"] = dataTestRender(cc, json.NewJSON(`{"name": "rich", "count": 3, "ok": true, "x": null, "arr": [1, 2]}`))
	}
	{
		cc := dataTestNewCon(60, "")
		out["json_from_data"] = dataTestRender(cc, json.NewJSONFromData(map[string]any{"date": "2021-01-01"}))
	}

	// ---- extra scenarios ----
	type Point struct {
		X     int    `rich:"x"`
		Y     int    `rich:"y"`
		Label string `rich:"label"`
	}
	out["pretty_dc"] = pretty.PrettyRepr(Point{1, 2, "p"})
	out["pretty_dc_15"] = pretty.PrettyRepr(Point{1, 2, "p"}, pretty.WithPrettyMaxWidth(15))
	nestedDepth := map[string]any{"a": map[string]any{"b": map[string]any{"c": []any{1, 2}}}}
	for d := 0; d < 5; d++ {
		out[fmt.Sprintf("pretty_depth_%d", d)] = pretty.PrettyRepr(nestedDepth, pretty.WithPrettyMaxDepth(d))
	}
	out["pretty_maxlen_dict"] = pretty.PrettyRepr(map[string]any{"a": 1, "b": 2, "c": 3}, pretty.WithPrettyMaxLength(2))
	out["pretty_maxlen_list"] = pretty.PrettyRepr([]any{1, 2, 3, 4}, pretty.WithPrettyMaxLength(2))
	out["pretty_maxstr_dict"] = pretty.PrettyRepr(map[string]any{"k": "xyz", "longkeyname": "abcdefghij"}, pretty.WithPrettyMaxString(4))
	out["pretty_expand_nested"] = pretty.PrettyRepr([]any{1, []any{2, 3}, map[string]any{"a": []any{4, 5}}}, pretty.WithPrettyExpandAll(true))
	out["pretty_expand_tuple"] = pretty.PrettyRepr(core.Tuple{1, core.Tuple{2}, core.Tuple{3, 4}}, pretty.WithPrettyExpandAll(true))
	out["pretty_empty_str"] = pretty.PrettyRepr("")
	out["pretty_escape"] = pretty.PrettyRepr([]any{"a\\nb", "tab\\there", "quo'te", `dou"ble`})
	out["pretty_unicode"] = pretty.PrettyRepr([]any{"café", "日本語"})
	out["pretty_bytes"] = pretty.PrettyRepr([]any{[]byte("abc"), []byte{0, 0xff}})
	out["pretty_big_float"] = pretty.PrettyRepr([]any{0.0001, 0.00001, 123456789.0, 1e100, 1.5e-10, dataTestCopysignZero(), dataTestInf()})
	{
		cc := dataTestNewCon(30, "")
		out["pretty_indent_guides"] = dataTestRender(cc, pretty.NewPretty(map[string]any{"bar": []any{100, 200, map[string]any{"x": "y"}}, "foo": 1}, pretty.WithPrettyIndentGuides(true)), core.WithPrintWidth(14))
	}
	{
		cc := dataTestNewCon(30, "")
		out["pretty_margin"] = dataTestRender(cc, pretty.NewPretty([]any{1, 2, 3}, pretty.WithPrettyMargin(10)), core.WithPrintWidth(10))
	}
	{
		cc := dataTestNewCon(20, "")
		out["pretty_justify"] = dataTestRender(cc, pretty.NewPretty([]any{1, 2, 3}, pretty.WithPrettyExpandAll(true)), core.WithPrintJustify(geometry.JustifyCenter))
	}
	{
		cc := dataTestNewCon(10, "")
		out["pretty_nowrap"] = dataTestRender(cc, pretty.NewPretty("hello world foo bar", pretty.WithPrettyNoWrap(true)))
	}
	{
		cc := dataTestNewCon(10, "")
		out["pretty_overflow"] = dataTestRender(cc, pretty.NewPretty("hello world foo bar", pretty.WithPrettyOverflow(geometry.OverflowEllipsis)))
	}
	{
		cc := dataTestNewCon(30, "")
		pretty.Pprint([]any{1, 2, 3, 4, 5}, pretty.WithPrettyConsole(cc.Console), pretty.WithPrettyMaxLength(2))
		out["pretty_pprint"] = cc.String()
	}

	// tables extra
	{
		t1 := tablepkg.NewTable("A", "B")
		t1.AddRow("1", "2")
		out["t_narrow"] = dataTestRender(dataTestNewCon(50, ""), t1)
		out["t_narrow_w20"] = dataTestRender(dataTestNewCon(20, ""), t1)
	}
	{
		tr := tablepkg.NewTable(tablepkg.WithTableExpand(true))
		tr.AddColumn("fixed", tablepkg.WithColumnWidth(5))
		tr.AddColumn("flex1", tablepkg.WithColumnRatio(1))
		tr.AddColumn("flex2", tablepkg.WithColumnRatio(3))
		tr.AddRow("abc", "x", "y")
		out["t_ratio_fixed"] = dataTestRender(dataTestNewCon(40, ""), tr)
	}
	{
		tn := tablepkg.NewTable("aaaa", "bbbb")
		tn.AddColumn("cccc", tablepkg.WithColumnNoWrap(true))
		tn.Columns[0].NoWrap = true
		tn.Columns[1].NoWrap = true
		tn.AddRow("11111111", "22222222", "33333333")
		out["t_nowrap"] = dataTestRender(dataTestNewCon(20, ""), tn)
	}
	{
		tmh := tablepkg.NewTable("H1\nline2", "H2", tablepkg.WithTableFooterStyle("italic"))
		tmh.AddColumn("H1\nline2", tablepkg.WithColumnFooter("F1\nf2"))
		tmh.AddColumn("H2", tablepkg.WithColumnFooter("F2"))
		tmh.AddRow("a", "b")
		tmh.ShowFooter = true
		out["t_multiline_header"] = dataTestRender(dataTestNewCon(30, ""), tmh)
	}
	{
		tsf := tablepkg.NewTable("A", "B", tablepkg.WithTableShowFooter(true), tablepkg.WithTableShowLines(true))
		tsf.AddColumn("A", tablepkg.WithColumnFooter("FA"))
		tsf.AddColumn("B", tablepkg.WithColumnFooter("FB"))
		tsf.AddRow("1", "2")
		tsf.AddRow("3", "4")
		out["t_showlines_footer"] = dataTestRender(dataTestNewCon(30, ""), tsf)
	}
	{
		tlf := tablepkg.NewTable("A", "B", tablepkg.WithTableShowFooter(true), tablepkg.WithTableLeading(1))
		tlf.AddColumn("A", tablepkg.WithColumnFooter("FA"))
		tlf.AddColumn("B", tablepkg.WithColumnFooter("FB"))
		tlf.AddRow("1", "2")
		tlf.AddRow("3", "4")
		out["t_leading_footer"] = dataTestRender(dataTestNewCon(30, ""), tlf)
	}
	{
		ttl := tablepkg.NewTable("Title", tablepkg.WithTableTitle("[red]My[/red] Table"), tablepkg.WithTableCaption("Cap [blue]tion[/blue]"))
		ttl.AddRow("v")
		out["t_markup_title"] = dataTestRender(dataTestNewCon(30, ""), ttl)
	}
	{
		tcol := tablepkg.NewTable(
			tablepkg.Column{Header: "One", Justify: geometry.JustifyRight},
			tablepkg.Column{Header: "Two", Style: "cyan"},
		)
		tcol.AddRow("1", "2")
		out["t_column_objs"] = dataTestRender(dataTestNewCon(30, ""), tcol)
	}
	{
		tmm := tablepkg.NewTable(tablepkg.WithTableShowHeader(false))
		tmm.AddColumn("", tablepkg.WithColumnMinWidth(8))
		tmm.AddColumn("", tablepkg.WithColumnMaxWidth(4))
		tmm.AddRow("a", "abcdefgh")
		out["t_minmax"] = dataTestRender(dataTestNewCon(30, ""), tmm)
	}
	{
		tw := tablepkg.NewTable(tablepkg.WithTableShowHeader(false))
		tw.AddColumn("", tablepkg.WithColumnWidth(5))
		tw.AddColumn("", tablepkg.WithColumnWidth(5))
		tw.AddRow("12345678", "abcdefgh")
		out["t_fixed_width"] = dataTestRender(dataTestNewCon(30, ""), tw)
	}
	{
		tcp := tablepkg.NewTable(tablepkg.WithTablePadding([2]int{1, 2}), tablepkg.WithTableCollapsePadding(true))
		tcp.AddColumn("A")
		tcp.AddColumn("B")
		tcp.AddRow("1", "2")
		tcp.AddRow("3", "4")
		out["t_collapse_padedge"] = dataTestRender(dataTestNewCon(30, ""), tcp)
	}
	{
		tp4 := tablepkg.NewTable(tablepkg.WithTablePadding([4]int{1, 2, 3, 4}))
		tp4.AddColumn("A")
		tp4.AddColumn("B")
		tp4.AddRow("1", "2")
		tp4.AddRow("3", "4")
		out["t_padding4"] = dataTestRender(dataTestNewCon(30, ""), tp4)
	}
	{
		tp1 := tablepkg.NewTable(tablepkg.WithTablePadding(1))
		tp1.AddColumn("A")
		tp1.AddColumn("B")
		tp1.AddRow("1", "2")
		tp1.AddRow("3", "4")
		out["t_padding1"] = dataTestRender(dataTestNewCon(30, ""), tp1)
	}
	{
		tst := tablepkg.NewTable("A", "B", tablepkg.WithTableStyle("on red"), tablepkg.WithTableBorderStyle("yellow"))
		tst.AddColumn("A", tablepkg.WithColumnStyle("bold"))
		tst.AddColumn("B")
		tst.AddRow("1", "2")
		tst.ShowEdge = false
		out["t_style_noedge"] = dataTestRender(dataTestNewCon(30, "standard"), tst)
	}
	{
		thl := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableHighlight(false))
		thl.AddRow("123", "'FOO'")
		out["t_no_highlight"] = dataTestRender(dataTestNewCon(30, "standard"), thl)
	}
	{
		tval := tablepkg.NewTable(tablepkg.WithTableBox(boxpkg.SQUARE))
		tval.AddColumn("top", tablepkg.WithColumnVertical(geometry.VerticalAlignTop))
		tval.AddColumn("middle", tablepkg.WithColumnVertical(geometry.VerticalAlignMiddle))
		tval.AddColumn("bottom", tablepkg.WithColumnVertical(geometry.VerticalAlignBottom))
		tval.AddRow("a", "b", "c")
		tval.AddRow("1\n2\n3", "1\n2\n3", "1\n2\n3")
		out["t_valign_rows"] = dataTestRender(dataTestNewCon(30, ""), tval)
	}
	{
		ttext := tablepkg.NewTable("A", "B")
		ttext.AddRow(core.NewText("hello", core.WithTextStyle("bold")), core.NewText("world", core.WithTextStyle("italic")))
		out["t_text_cells"] = dataTestRender(dataTestNewCon(30, "standard"), ttext)
	}
	{
		tallnw := tablepkg.NewTable(tablepkg.WithTableShowHeader(false))
		tallnw.AddColumn("", tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnWidth(5))
		tallnw.AddColumn("", tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnWidth(5))
		tallnw.AddRow("12345678", "abcdefgh")
		out["t_all_nowrap"] = dataTestRender(dataTestNewCon(12, ""), tallnw)
	}
	{
		tg := tablepkg.NewTableGrid(tablepkg.WithTablePadding([2]int{0, 1}), tablepkg.WithTableExpand(true))
		tg.AddColumn("", tablepkg.WithColumnRatio(1))
		tg.AddColumn("", tablepkg.WithColumnRatio(1))
		tg.AddRow("left", "right")
		out["t_grid_ratio"] = dataTestRender(dataTestNewCon(30, ""), tg)
	}
	{
		tminw := tablepkg.NewTable("foo", tablepkg.WithTableMinWidth(40))
		tminw.AddRow("bar")
		out["t_min_width_render"] = dataTestRender(dataTestNewCon(30, ""), tminw)
	}

	// trees extra
	{
		aw := &dataTestASCIIWriter{}
		ca := consolepkg.NewConsole(consolepkg.WithFile(aw), consolepkg.WithWidth(20), consolepkg.WithForceTerminal(false), consolepkg.WithColorSystem("none"), consolepkg.WithEnviron(map[string]string{}), consolepkg.WithLegacyWindows(false))
		tree := treepkg.NewTree("foo")
		tree.Add("bar")
		tree.Add("baz")
		ca.Print(tree)
		out["tree_ascii"] = aw.String()
	}
	{
		cc := dataTestNewCon(20, "standard")
		// legacy windows console
		var buf bytes.Buffer
		lw := consolepkg.NewConsole(consolepkg.WithFile(&buf), consolepkg.WithWidth(20), consolepkg.WithForceTerminal(true), consolepkg.WithLegacyWindows(true), consolepkg.WithColorSystem("standard"), consolepkg.WithEnviron(map[string]string{}))
		tree := treepkg.NewTree("foo")
		tree.Add("bar")
		baz := tree.Add("baz", treepkg.WithTreeGuideStyle("bold red"))
		baz.Add("1")
		lw.Print(tree)
		out["tree_legacy_win"] = buf.String()
		_ = cc
	}
	{
		tree := treepkg.NewTree("line1\nline2")
		tree.Add("a\nb")
		tree.Add("c")
		out["tree_multiline"] = dataTestRender(dataTestNewCon(20, ""), tree)
	}
	{
		tree := treepkg.NewTree("foo")
		n1 := tree.Add("a")
		n1.Add("a1")
		n1.Add("a2")
		n2 := tree.Add("b")
		n2.Add("b1")
		n3 := tree.Add("c")
		n3.Add("c1")
		tree.Add("d")
		out["tree_deep"] = dataTestRender(dataTestNewCon(20, ""), tree)
	}
	{
		tree := treepkg.NewTree("foo", treepkg.WithTreeExpanded(false))
		tree.Add("bar")
		out["tree_root_collapsed"] = dataTestRender(dataTestNewCon(20, ""), tree)
	}
	{
		tree := treepkg.NewTree("foo")
		n := tree.Add("bar")
		n.Add("baz")
		out["tree_measure_collapsed"] = dataTestMeas(dataTestNewCon(20, ""), tree)
		n.Expanded = false
		out["tree_measure_collapsed2"] = dataTestMeas(dataTestNewCon(20, ""), tree)
		tree2 := treepkg.NewTree("foo", treepkg.WithTreeHideRoot(true))
		tree2.Add("bar")
		tree2.Add("longer label")
		out["tree_measure_hideroot"] = dataTestMeas(dataTestNewCon(20, ""), tree2)
	}
	{
		tree := treepkg.NewTree("foo")
		tree.Add("bar", treepkg.WithTreeGuideStyle("bold red"))
		tree.Add("baz")
		out["tree_bold_guide"] = dataTestRender(dataTestNewCon(20, "standard"), tree)
	}
	{
		tree := treepkg.NewTree("foo")
		tree.Add("bar", treepkg.WithTreeGuideStyle("underline2"))
		tree.Add("baz")
		out["tree_underline2_guide"] = dataTestRender(dataTestNewCon(20, "standard"), tree)
	}

	return out
}

// dataTestOracleExpected holds outputs generated with the Python rich oracle
// (rich 15.1.0) for the scenarios in dataTestScenarios.
var dataTestOracleExpected = map[string]any{
	"basic":                   "               test table               \n┏━━━━━━━━━━━━━━━━━━━━━━┳━━━━━━━━━┳━━━━━┓\n┃ foo                  ┃   bar   ┃ baz ┃\n┡━━━━━━━━━━━━━━━━━━━━━━╇━━━━━━━━━╇━━━━━┩\n│ Averlongwordgoeshere │ banana  │     │\n│                      │ pancak… │     │\n└──────────────────────┴─────────┴─────┘\n             table caption              \n",
	"collapse":                "┏━━━┳━┓\n┃A  ┃B┃\n┡━━━╇━┩\n│   │ │\n│1  │2│\n│   │ │\n│3  │4│\n└───┴─┘\n",
	"expand":                  "               test table               \n┏━━━━━━━━━━━━━━━━━━━━━━┳━━━━━━━━━┳━━━━━┓\n┃ foo                  ┃   bar   ┃ baz ┃\n┡━━━━━━━━━━━━━━━━━━━━━━╇━━━━━━━━━╇━━━━━┩\n│ Averlongwordgoeshere │ banana  │     │\n│                      │ pancak… │     │\n└──────────────────────┴─────────┴─────┘\n             table caption              \n",
	"grid":                    "a    bb ccc\ndddd  e ff \n",
	"grid_expand":             "a                bb        ccc\ndddd             e          ff\n",
	"highlight":               "┌───┬───────┐\n│ \u001b[1;36m1\u001b[0m │ \u001b[32m'FOO'\u001b[0m │\n└───┴───────┘\n",
	"json_basic":              "{\n  \"name\": \"rich\",\n  \"count\": 3,\n  \"items\": [\n    1,\n    2,\n    3\n  ],\n  \"nested\": {\n    \"a\": true,\n    \"b\": null\n  }\n}\n",
	"json_color":              "\u001b[1m{\u001b[0m\n  \u001b[1;34m\"name\"\u001b[0m: \u001b[32m\"rich\"\u001b[0m,\n  \u001b[1;34m\"count\"\u001b[0m: \u001b[1;36m3\u001b[0m,\n  \u001b[1;34m\"ok\"\u001b[0m: \u001b[3;92mtrue\u001b[0m,\n  \u001b[1;34m\"x\"\u001b[0m: \u001b[3;35mnull\u001b[0m,\n  \u001b[1;34m\"arr\"\u001b[0m: \u001b[1m[\u001b[0m\n    \u001b[1;36m1\u001b[0m,\n    \u001b[1;36m2\u001b[0m\n  \u001b[1m]\u001b[0m\n\u001b[1m}\u001b[0m\n",
	"json_compact":            "{\"name\": \"rich\", \"count\": 3}\n",
	"json_ensure_ascii":       "{\n  \"caf\\u00e9\": \"na\\u00efve\"\n}\n",
	"json_floats":             "[\n  1.0,\n  1000000.0,\n  1.5,\n  -0.0,\n  123456789.0,\n  1e+16\n]\n",
	"json_from_data":          "{\n  \"date\": \"2021-01-01\"\n}\n",
	"json_indent4":            "{\n    \"a\": [\n        1,\n        2\n    ]\n}\n",
	"json_indent_str":         "{\n--\"a\": [\n----1,\n----2\n--]\n}\n",
	"json_no_highlight":       "{\n  \"a\": 1\n}\n",
	"json_sort":               "{\n  \"a\": 2,\n  \"b\": 1\n}\n",
	"json_top_array":          "[\n  {\n    \"a\": 1\n  },\n  {\n    \"b\": [\n      true,\n      false\n    ]\n  }\n]\n",
	"json_unicode":            "{\n  \"café\": \"naïve\"\n}\n",
	"leading_section":         "┏━━━━━━┓\n┃ foo  ┃\n┡━━━━━━┩\n│ row1 │\n│      │\n│ row2 │\n│      │\n│ row3 │\n│      │\n│ row4 │\n│      │\n│ row5 │\n└──────┘\n",
	"meas_basic":              []int{41, 48},
	"meas_basic_expand":       []int{41, 48},
	"meas_min_width":          []int{30, 30},
	"meas_width20":            []int{20, 20},
	"meas_width20_noexpand":   []int{20, 20},
	"meas_width_neg":          []int{0, 0},
	"meas_width_none_10":      []int{15, 15},
	"min_width":               "┏━━━━━━━━━━━━━━━━━━┓\n┃ foo              ┃\n┡━━━━━━━━━━━━━━━━━━┩\n│ bar              │\n└──────────────────┘\n",
	"multiline":               "┌───────┬─────────┬──────────┐\n│ hello │ one two │ a b c  d │\n│ world │   three │ e f      │\n└───────┴─────────┴──────────┘\n",
	"nobox":                   "               test table               \n foo                   bar   baz        \n Averlongwordgoeshere  ban…             \n                       pan…             \n Coffee                                 \n Coffee                Cho…       cinn… \n total                                  \n             table caption              \n",
	"nocolumns":               "\n",
	"noedge_pad1":             "               test table               \n                      ┃     ┃     ┃     \n foo                  ┃ bar ┃ baz ┃     \n                      ┃     ┃     ┃     \n━━━━━━━━━━━━━━━━━━━━━━╇━━━━━╇━━━━━╇━━━━━\n                      │     │     │     \n Averlongwordgoeshere │ ba… │     │     \n                      │ pa… │     │     \n                      │     │     │     \n                      │     │     │     \n Coffee               │     │     │     \n                      │     │     │     \n                      │     │     │     \n Coffee               │ Ch… │     │ ci… \n                      │     │     │     \n──────────────────────┼─────┼─────┼─────\n                      │     │     │     \n total                │     │     │     \n                      │     │     │     \n             table caption              \n",
	"padedge_false":           "┏━━━┳━━━┓\n┃A  ┃  B┃\n┃   ┃   ┃\n┡━━━╇━━━┩\n│   │   │\n│1  │  2│\n│   │   │\n│   │   │\n│3  │  4│\n└───┴───┘\n",
	"pretty_big_float":        "[0.0001, 1e-05, 123456789.0, 1e+100, 1.5e-10, -0.0, inf]",
	"pretty_bool_none":        "[True, False, None]",
	"pretty_bytes":            "[b'abc', b'\\x00\\xff']",
	"pretty_dc":               "Point(x=1, y=2, label='p')",
	"pretty_dc_15":            "Point(\n    x=1,\n    y=2,\n    label='p'\n)",
	"pretty_depth_0":          "{...}",
	"pretty_depth_1":          "{'a': {...}}",
	"pretty_depth_2":          "{'a': {'b': {...}}}",
	"pretty_depth_3":          "{'a': {'b': {'c': [...]}}}",
	"pretty_depth_4":          "{'a': {'b': {'c': [1, 2]}}}",
	"pretty_dict":             "{'a': 1, 'b': 2}",
	"pretty_empty":            "[]",
	"pretty_empty_dict":       "{}",
	"pretty_empty_str":        "''",
	"pretty_escape":           "['a\\\\nb', 'tab\\\\there', \"quo'te\", 'dou\"ble']",
	"pretty_expand_all":       "[\n    1,\n    [\n        2,\n        3\n    ],\n    {\n        'a': 4\n    }\n]",
	"pretty_expand_nested":    "[\n    1,\n    [\n        2,\n        3\n    ],\n    {\n        'a': [\n            4,\n            5\n        ]\n    }\n]",
	"pretty_expand_tuple":     "(\n    1,\n    (\n        2,\n    ),\n    (\n        3,\n        4\n    )\n)",
	"pretty_float":            "[0.9, 1.0, 1e+16, 1000000000000000.0, 100.123]",
	"pretty_indent_guides":    "{\n│   'bar': [\n│   │   100,\n│   │   200,\n│   │   {\n│   │   │   \n'x': 'y'\n│   │   }\n│   ],\n│   'foo': 1\n}\n",
	"pretty_insert_line":      "\n(\n    1,\n)\n",
	"pretty_justify":          "         [          \n           1,       \n           2,       \n           3        \n         ]          \n",
	"pretty_list":             "[1, 2, 3]",
	"pretty_margin":           "[\n    1,\n    2,\n    3\n]\n",
	"pretty_max_depth":        "{'foo': {'bar': {...}}}",
	"pretty_max_length":       "[1, 2, ... +4]",
	"pretty_max_string":       "['HelloHel'+92]",
	"pretty_maxlen_dict":      "{'a': 1, 'b': 2, ... +1}",
	"pretty_maxlen_list":      "[1, 2, ... +2]",
	"pretty_maxstr_dict":      "{'k': 'xyz', 'long'+7: 'abcd'+6}",
	"pretty_measure":          []int{12, 12},
	"pretty_nested":           "{\n    'bar': {\n        'egg': 'baz',\n        'words': ['Hello World', 'Hello World', 'Hello World', 'Hello World']\n    },\n    'foo': [1, 2, 3]\n}",
	"pretty_nested_w40":       "{\n    'bar': {\n        'egg': 'baz',\n        'words': [\n            'Hello World',\n            'Hello World',\n            'Hello World',\n            'Hello World'\n        ]\n    },\n    'foo': [1, 2, 3]\n}",
	"pretty_nowrap":           "'hello wor\n",
	"pretty_overflow":         "'hello \nworld foo \nbar'\n",
	"pretty_pprint":           "[1, 2, ... +3]\n",
	"pretty_render":           "{'bar': 'Hello World', 'foo': [1, 2, 3]}\n",
	"pretty_render_color":     "\u001b[1m{\u001b[0m\u001b[32m'bar'\u001b[0m: \u001b[32m'Hello World'\u001b[0m, \u001b[32m'foo'\u001b[0m: \u001b[1m[\u001b[0m\u001b[1;36m1\u001b[0m, \u001b[1;36m2\u001b[0m, \u001b[1;36m3\u001b[0m\u001b[1m]\u001b[0m\u001b[1m}\u001b[0m\n",
	"pretty_render_expandall": "[\n    1,\n    [\n        2,\n        3\n    ]\n]\n",
	"pretty_render_guides":    "[\n│   100,\n│   200\n]\n",
	"pretty_render_maxdepth":  "{'foo': {...}}\n",
	"pretty_tuple":            "(1,)",
	"pretty_unicode":          "['café', '日本語']",
	"ratio":                   "┏━━━━━━━━━┳━━━━━━━━━━━━━━━━━━┳━━━━━━━━━┓\n┃ a       ┃ b                ┃ c       ┃\n┡━━━━━━━━━╇━━━━━━━━━━━━━━━━━━╇━━━━━━━━━┩\n│ x       │ y                │ z       │\n└─────────┴──────────────────┴─────────┘\n",
	"row_styles":              "┏━━━┳━━━┓\n┃ A ┃ B ┃\n┡━━━╇━━━┩\n│ 1 │ 2 │\n│ 3 │ 4 │\n│ 5 │ 6 │\n└───┴───┘\n",
	"showlines":               "               test table               \n┏━━━━━━━━━━━━━━━━━━━━━━┳━━━━┳━━━━━┳━━━━┓\n┃ foo                  ┃ b… ┃ baz ┃    ┃\n┡━━━━━━━━━━━━━━━━━━━━━━╇━━━━╇━━━━━╇━━━━┩\n│ Averlongwordgoeshere │ b… │     │    │\n│                      │ p… │     │    │\n├──────────────────────┼────┼─────┼────┤\n│ Coffee               │    │     │    │\n├──────────────────────┼────┼─────┼────┤\n│ Coffee               │ C… │     │ c… │\n├──────────────────────┼────┼─────┼────┤\n│ total                │    │     │    │\n└──────────────────────┴────┴─────┴────┘\n             table caption              \n",
	"styled":                  "\u001b[1;31m     Styled      \u001b[0m\n\u001b[32;40m┏━━━━━━━┳━━━━━━━┓\u001b[0m\n\u001b[32;40m┃\u001b[0m\u001b[1;35m \u001b[0m\u001b[1;35mName \u001b[0m\u001b[1;35m \u001b[0m\u001b[32;40m┃\u001b[0m\u001b[1;33m \u001b[0m\u001b[1;33mValue\u001b[0m\u001b[1;33m \u001b[0m\u001b[32;40m┃\u001b[0m\n\u001b[32;40m┡━━━━━━━╇━━━━━━━┩\u001b[0m\n\u001b[32;40m│\u001b[0m\u001b[36;44m \u001b[0m\u001b[36;44malpha\u001b[0m\u001b[36;44m \u001b[0m\u001b[32;40m│\u001b[0m\u001b[32;44m \u001b[0m\u001b[32;44m    1\u001b[0m\u001b[32;44m \u001b[0m\u001b[32;40m│\u001b[0m\n\u001b[32;40m│\u001b[0m\u001b[36m \u001b[0m\u001b[36mbeta \u001b[0m\u001b[36m \u001b[0m\u001b[32;40m│\u001b[0m\u001b[32m \u001b[0m\u001b[32m    2\u001b[0m\u001b[32m \u001b[0m\u001b[32;40m│\u001b[0m\n\u001b[32;40m├───────┼───────┤\u001b[0m\n\u001b[32;40m│\u001b[0m\u001b[1m \u001b[0m\u001b[1m     \u001b[0m\u001b[1m \u001b[0m\u001b[32;40m│\u001b[0m\u001b[1;34m \u001b[0m\u001b[1;34m    F\u001b[0m\u001b[1;34m \u001b[0m\u001b[32;40m│\u001b[0m\n\u001b[32;40m└───────┴───────┘\u001b[0m\n\u001b[36m       Cap       \u001b[0m\n",
	"subst_ascii_double":      "+---+---+\n| 1 | 2 |\n| 3 | 4 |\n+---+---+\n",
	"subst_heavy_head":        "┌───┬───┐\n│ 1 │ 2 │\n│ 3 │ 4 │\n└───┴───┘\n",
	"subst_minimal_double":    "    ╷    \n  1 │ 2  \n  3 │ 4  \n    ╵    \n",
	"subst_none":              " 1  2 \n 3  4 \n",
	"subst_square_double":     "┌───┬───┐\n│ 1 │ 2 │\n│ 3 │ 4 │\n└───┴───┘\n",
	"t_all_nowrap":            "┌─────┬────┐\n│ 12… │ a… │\n└─────┴────┘\n",
	"t_collapse_padedge":      "┏━━━━━┳━━━┓\n┃     ┃   ┃\n┃  A  ┃B  ┃\n┡━━━━━╇━━━┩\n│     │   │\n│  1  │2  │\n│     │   │\n│  3  │4  │\n│     │   │\n└─────┴───┘\n",
	"t_column_objs":           "┏━━━━━┳━━━━━┓\n┃ One ┃ Two ┃\n┡━━━━━╇━━━━━┩\n│   1 │ 2   │\n└─────┴─────┘\n",
	"t_fixed_width":           "┌───────┬───────┐\n│ 1234… │ abcd… │\n└───────┴───────┘\n",
	"t_grid_ratio":            "left           right          \n",
	"t_leading_footer":        "┏━━━┳━━━┳━━━━┳━━━━┓\n┃ A ┃ B ┃ A  ┃ B  ┃\n┡━━━╇━━━╇━━━━╇━━━━┩\n│ 1 │ 2 │    │    │\n│   │   │    │    │\n│ 3 │ 4 │    │    │\n├───┼───┼────┼────┤\n│   │   │ FA │ FB │\n└───┴───┴────┴────┘\n",
	"t_markup_title":          "My Table \n┏━━━━━━━┓\n┃ Title ┃\n┡━━━━━━━┩\n│ v     │\n└───────┘\nCap tion \n",
	"t_min_width_render":      "┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓\n┃ foo                        ┃\n┡━━━━━━━━━━━━━━━━━━━━━━━━━━━━┩\n│ bar                        │\n└────────────────────────────┘\n",
	"t_minmax":                "┌──────────┬──────┐\n│ a        │ abc… │\n└──────────┴──────┘\n",
	"t_multiline_header":      "┏━━━━━━━┳━━━━┳━━━━━━━┳━━━━┓\n┃ H1    ┃    ┃ H1    ┃    ┃\n┃ line2 ┃ H2 ┃ line2 ┃ H2 ┃\n┡━━━━━━━╇━━━━╇━━━━━━━╇━━━━┩\n│ a     │ b  │       │    │\n├───────┼────┼───────┼────┤\n│       │    │ F1    │ F2 │\n│       │    │ f2    │    │\n└───────┴────┴───────┴────┘\n",
	"t_narrow":                "┏━━━┳━━━┓\n┃ A ┃ B ┃\n┡━━━╇━━━┩\n│ 1 │ 2 │\n└───┴───┘\n",
	"t_narrow_w20":            "┏━━━┳━━━┓\n┃ A ┃ B ┃\n┡━━━╇━━━┩\n│ 1 │ 2 │\n└───┴───┘\n",
	"t_no_highlight":          "┌─────┬───────┐\n│ 123 │ 'FOO' │\n└─────┴───────┘\n",
	"t_nowrap":                "┏━━━━━┳━━━━━━┳━━━━━┓\n┃ aa… ┃ bbbb ┃ cc… ┃\n┡━━━━━╇━━━━━━╇━━━━━┩\n│ 11… │ 222… │ 33… │\n└─────┴──────┴─────┘\n",
	"t_padding1":              "┏━━━┳━━━┓\n┃   ┃   ┃\n┃ A ┃ B ┃\n┃   ┃   ┃\n┡━━━╇━━━┩\n│   │   │\n│ 1 │ 2 │\n│   │   │\n│   │   │\n│ 3 │ 4 │\n│   │   │\n└───┴───┘\n",
	"t_padding4":              "┏━━━━━━━┳━━━━━━━┓\n┃       ┃       ┃\n┃    A  ┃    B  ┃\n┃       ┃       ┃\n┃       ┃       ┃\n┃       ┃       ┃\n┡━━━━━━━╇━━━━━━━┩\n│       │       │\n│    1  │    2  │\n│       │       │\n│       │       │\n│       │       │\n│       │       │\n│    3  │    4  │\n│       │       │\n│       │       │\n│       │       │\n└───────┴───────┘\n",
	"t_ratio_fixed":           "┏━━━━━━━┳━━━━━━━━┳━━━━━━━━━━━━━━━━━━━━━┓\n┃ fixed ┃ flex1  ┃ flex2               ┃\n┡━━━━━━━╇━━━━━━━━╇━━━━━━━━━━━━━━━━━━━━━┩\n│ abc   │ x      │ y                   │\n└───────┴────────┴─────────────────────┘\n",
	"t_showlines_footer":      "┏━━━┳━━━┳━━━━┳━━━━┓\n┃ A ┃ B ┃ A  ┃ B  ┃\n┡━━━╇━━━╇━━━━╇━━━━┩\n│ 1 │ 2 │    │    │\n├───┼───┼────┼────┤\n│ 3 │ 4 │    │    │\n├───┼───┼────┼────┤\n│   │   │ FA │ FB │\n└───┴───┴────┴────┘\n",
	"t_style_noedge":          "\u001b[1m \u001b[0m\u001b[1mA\u001b[0m\u001b[1m \u001b[0m\u001b[33;41m┃\u001b[0m\u001b[1m \u001b[0m\u001b[1mB\u001b[0m\u001b[1m \u001b[0m\u001b[33;41m┃\u001b[0m\u001b[1m \u001b[0m\u001b[1mA\u001b[0m\u001b[1m \u001b[0m\u001b[33;41m┃\u001b[0m\u001b[1m \u001b[0m\u001b[1mB\u001b[0m\u001b[1m \u001b[0m\n\u001b[33;41m━━━╇━━━╇━━━╇━━━\u001b[0m\n 1 \u001b[33;41m│\u001b[0m 2 \u001b[33;41m│\u001b[0m\u001b[1m \u001b[0m\u001b[1m \u001b[0m\u001b[1m \u001b[0m\u001b[33;41m│\u001b[0m   \n",
	"t_text_cells":            "┏━━━━━━━┳━━━━━━━┓\n┃\u001b[1m \u001b[0m\u001b[1mA    \u001b[0m\u001b[1m \u001b[0m┃\u001b[1m \u001b[0m\u001b[1mB    \u001b[0m\u001b[1m \u001b[0m┃\n┡━━━━━━━╇━━━━━━━┩\n│ \u001b[1mhello\u001b[0m │ \u001b[3mworld\u001b[0m │\n└───────┴───────┘\n",
	"t_valign_rows":           "┌─────┬────────┬────────┐\n│ top │ middle │ bottom │\n├─────┼────────┼────────┤\n│ a   │ b      │ c      │\n│ 1   │ 1      │ 1      │\n│ 2   │ 2      │ 2      │\n│ 3   │ 3      │ 3      │\n└─────┴────────┴────────┘\n",
	"title_justify":           "Title  \n┏━━━━━┓\n┃ col ┃\n┡━━━━━┩\n│ val │\n└─────┘\nCaption\n",
	"tree_ascii":              "foo\n+-- bar\n`-- baz\n",
	"tree_bold_guide":         "foo\n├── bar\n└── baz\n",
	"tree_collapsed":          "foo\n├── bar\n└── egg\n",
	"tree_deep":               "foo\n├── a\n│   ├── a1\n│   └── a2\n├── b\n│   └── b1\n├── c\n│   └── c1\n└── d\n",
	"tree_hideroot":           "\u001b[3mbar\u001b[0m\n\u001b[44mbaz\u001b[0m\n\u001b[31;44m┣━━ \u001b[0m\u001b[44m1\u001b[0m\n\u001b[31;44m┗━━ \u001b[0m\u001b[44m2\u001b[0m\negg\n",
	"tree_legacy_win":         "foo\n├── bar\n└── baz\n    \u001b[31m└── \u001b[0m1\n",
	"tree_measure":            []int{12, 20},
	"tree_measure_collapsed":  []int{11, 11},
	"tree_measure_collapsed2": []int{7, 7},
	"tree_measure_hideroot":   []int{10, 16},
	"tree_multiline":          "line1\nline2\n├── a\n│   b\n└── c\n",
	"tree_nested":             "foo\n├── bar\n│   ├── baz\n│   └── qux\n└── egg\n",
	"tree_root_collapsed":     "foo\n",
	"tree_styled":             "foo\n├── \u001b[3mbar\u001b[0m\n\u001b[44m├── \u001b[0m\u001b[44mbaz\u001b[0m\n\u001b[44m│   \u001b[0m\u001b[31;44m┣━━ \u001b[0m\u001b[44m1\u001b[0m\n\u001b[44m│   \u001b[0m\u001b[31;44m┗━━ \u001b[0m\u001b[44m2\u001b[0m\n└── egg\n",
	"tree_underline2_guide":   "foo\n├── bar\n└── baz\n",
	"valign":                  "┌─────┬─────┐\n│     │ bar │\n│ foo │ bar │\n│     │ bar │\n└─────┴─────┘\n",
	"width25":                 "       test table        \n┏━━━━━━━━━━━━━━━━━━━━━┳┳┓\n┃ foo                 ┃┃┃\n┡━━━━━━━━━━━━━━━━━━━━━╇╇┩\n│ Averlongwordgoeshe… │││\n└─────────────────────┴┴┘\n      table caption      \n",
	"width25_center":          "              test table                \n       ┏━━━━━━━━━━━━━━━━━━━━━┳┳┓        \n       ┃ foo                 ┃┃┃        \n       ┡━━━━━━━━━━━━━━━━━━━━━╇╇┩        \n       │ Averlongwordgoeshe… │││        \n       └─────────────────────┴┴┘        \n             table caption              \n",
}

func TestDataOracleScenarios(t *testing.T) {
	got := dataTestScenarios()
	if len(got) != len(dataTestOracleExpected) {
		t.Fatalf("scenario count = %d, want %d", len(got), len(dataTestOracleExpected))
	}
	for name, want := range dataTestOracleExpected {
		gotValue, ok := got[name]
		if !ok {
			t.Errorf("missing scenario %q", name)
			continue
		}
		if !reflect.DeepEqual(gotValue, want) {
			t.Errorf("scenario %q:\n got: %#v\nwant: %#v", name, gotValue, want)
		}
	}
}

func TestDecimal(t *testing.T) {
	tests := []struct {
		size int
		opts []filesize.FilesizeOption
		want string
	}{
		{0, nil, "0 bytes"},
		{1, nil, "1 byte"},
		{2, nil, "2 bytes"},
		{999, nil, "999 bytes"},
		{1000, nil, "1.0 kB"},
		{1500000, nil, "1.5 MB"},
		{0, []filesize.FilesizeOption{filesize.WithFilesizePrecision(2)}, "0 bytes"},
		{1111, []filesize.FilesizeOption{filesize.WithFilesizePrecision(0)}, "1 kB"},
		{1111, []filesize.FilesizeOption{filesize.WithFilesizePrecision(1)}, "1.1 kB"},
		{1111, []filesize.FilesizeOption{filesize.WithFilesizePrecision(2)}, "1.11 kB"},
		{1111, []filesize.FilesizeOption{filesize.WithFilesizeSeparator("")}, "1.1kB"},
		{30000, nil, "30.0 kB"},
		{30000, []filesize.FilesizeOption{filesize.WithFilesizePrecision(2), filesize.WithFilesizeSeparator("")}, "30.00kB"},
		{-1, nil, "-1 bytes"},
		{-1000, nil, "-1,000 bytes"},
		{123456789, nil, "123.5 MB"},
		{1234567, nil, "1.2 MB"},
		{1234567890123, nil, "1.2 TB"},
	}
	for _, tt := range tests {
		if got := filesize.Decimal(tt.size, tt.opts...); got != tt.want {
			t.Errorf("Decimal(%d) = %q, want %q", tt.size, got, tt.want)
		}
	}
	// Floats are accepted like in Python (the upstream test passes a float).
	if got := filesize.Decimal(1.5 * 1000 * 1000); got != "1.5 MB" {
		t.Errorf("Decimal(1.5e6) = %q, want %q", got, "1.5 MB")
	}
	if got := filesize.Decimal(int64(123456789), filesize.WithFilesizePrecision(2)); got != "123.46 MB" {
		t.Errorf("Decimal(int64) = %q", got)
	}
	if got := filesize.Decimal(uint64(1000)); got != "1.0 kB" {
		t.Errorf("Decimal(uint64) = %q", got)
	}
	if got := filesize.Decimal(float64(1234567.891), filesize.WithFilesizePrecision(2)); got != "1.23 MB" {
		t.Errorf("Decimal(float) = %q", got)
	}
}

func TestDecimalPanics(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("Decimal with negative precision did not panic")
		}
	}()
	filesize.Decimal(1111, filesize.WithFilesizePrecision(-1))
}

func TestPickUnitAndSuffix(t *testing.T) {
	units := []string{"bytes", "KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}
	tests := []struct {
		size     int
		suffixes []string
		base     int
		wantUnit int
		wantSuf  string
	}{
		{50, units, 1024, 1, "bytes"},
		{2048, units, 1024, 1024, "KB"},
		{0, []string{"bytes", "KB"}, 1024, 1, "bytes"},
		{1023, []string{"bytes", "KB"}, 1024, 1, "bytes"},
		{1024, []string{"bytes", "KB"}, 1024, 1024, "KB"},
		{1000 * 1000, units, 1000, 1000 * 1000, "MB"},
	}
	for _, tt := range tests {
		unit, suffix := filesize.PickUnitAndSuffix(tt.size, tt.suffixes, tt.base)
		if unit != tt.wantUnit || suffix != tt.wantSuf {
			t.Errorf("PickUnitAndSuffix(%d, %v, %d) = (%d, %q), want (%d, %q)",
				tt.size, tt.suffixes, tt.base, unit, suffix, tt.wantUnit, tt.wantSuf)
		}
	}
	if unit, suffix := filesize.PickUnitAndSuffix(1, nil, 1024); unit != 0 || suffix != "" {
		t.Errorf("PickUnitAndSuffix with no suffixes = (%d, %q)", unit, suffix)
	}
	// A large size with more suffixes than fit picks the last fitting unit
	// (1024**6 = 2**60) instead of overflowing.
	big := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	if unit, suffix := filesize.PickUnitAndSuffix(math.MaxInt64, big, 1024); unit != 1<<60 || suffix != "g" {
		t.Errorf("PickUnitAndSuffix large = (%d, %q), want (%d, %q)", unit, suffix, 1<<60, "g")
	}
	// A base of 1 never advances the unit.
	if unit, suffix := filesize.PickUnitAndSuffix(1000, []string{"a", "b", "c"}, 1); unit != 1 || suffix != "c" {
		t.Errorf("PickUnitAndSuffix(base=1) = (%d, %q)", unit, suffix)
	}
}

type dataTestRich struct {
	Name string
	Age  int
	Opt  string
}

func (r dataTestRich) RichRepr() []pretty.RichReprArg {
	return []pretty.RichReprArg{
		pretty.NewRichReprPositional(r.Name),
		pretty.NewRichReprNamed("age", r.Age),
		pretty.NewRichReprDefault("opt", r.Opt, "default"),
	}
}

type dataTestRichAngular struct {
	A int
	B string
}

func (r dataTestRichAngular) RichRepr() []pretty.RichReprArg {
	return []pretty.RichReprArg{pretty.NewRichReprNamed("a", r.A), pretty.NewRichReprNamed("b", r.B)}
}

func (r dataTestRichAngular) RichReprAngular() bool { return true }

type dataTestRichPanic struct{}

func (dataTestRichPanic) RichRepr() []pretty.RichReprArg { panic("boom") }

type dataTestRichStruct struct {
	X      int    `rich:"x"`
	Y      string `rich:"-"`
	hidden int
}

type dataTestReprBox struct {
	Name string
	Size int
}

func (b dataTestReprBox) Repr() string { return "ReprBox(" + colorpkg.ColorPyRepr(b.Name) + ")" }

type dataTestStringer struct{ N int }

func (s dataTestStringer) String() string { return "Stringer" }

func TestAutoRichRepr(t *testing.T) {
	args, err := pretty.AutoRichRepr(dataTestRich{"bob", 30, "x"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(args) != 3 || args[0].Value != "bob" || args[1].Key != "age" || args[2].Default != "default" {
		t.Fatalf("unexpected args: %+v", args)
	}
	// Struct fields with tags; unexported and `rich:"-"` fields are skipped.
	args, err = pretty.AutoRichRepr(&dataTestRichStruct{X: 1, Y: "no", hidden: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(args) != 1 || args[0].Key != "x" || args[0].Value != 1 {
		t.Fatalf("unexpected struct args: %+v", args)
	}
	if _, err := pretty.AutoRichRepr(nil); err == nil {
		t.Error("AutoRichRepr(nil) should fail")
	}
	var nilPtr *dataTestRichStruct
	if _, err := pretty.AutoRichRepr(nilPtr); err == nil {
		t.Error("AutoRichRepr(nil pointer) should fail")
	}
	if _, err := pretty.AutoRichRepr(42); err == nil {
		t.Error("AutoRichRepr(int) should fail")
	}
	// A panicking RichRepr is converted to a ReprError.
	if _, err := pretty.AutoRichRepr(dataTestRichPanic{}); err == nil {
		t.Error("AutoRichRepr(panic) should fail")
	} else if _, ok := errors.AsType[*pretty.ReprError](err); !ok {
		t.Errorf("error type = %T, want *ReprError", err)
	}
}

func TestAutoRepr(t *testing.T) {
	if got, want := pretty.AutoRepr(dataTestRich{"bob", 30, "default"}), "dataTestRich('bob', age=30)"; got != want {
		t.Errorf("AutoRepr = %q, want %q", got, want)
	}
	if got, want := pretty.AutoRepr(dataTestRich{"bob", 30, "x"}), "dataTestRich('bob', age=30, opt='x')"; got != want {
		t.Errorf("AutoRepr = %q, want %q", got, want)
	}
	if got, want := pretty.AutoRepr(dataTestRichAngular{1, "b"}), "<dataTestRichAngular a=1 b='b'>"; got != want {
		t.Errorf("AutoRepr angular = %q, want %q", got, want)
	}
	if got, want := pretty.AutoRepr(dataTestRichAngular{1, "b"}, pretty.WithReprAngular(false)), "dataTestRichAngular(a=1, b='b')"; got != want {
		t.Errorf("AutoRepr override angular = %q, want %q", got, want)
	}
	if got, want := pretty.AutoRepr(dataTestRichStruct{X: 1}, pretty.WithReprTypeName("Custom")), "Custom(x=1)"; got != want {
		t.Errorf("AutoRepr type name = %q, want %q", got, want)
	}
	if got, want := pretty.AutoRepr(dataTestRichAngular{}, pretty.WithReprTypeName("Empty")), "<Empty a=0 b=''>"; got != want {
		t.Errorf("AutoRepr empty angular = %q, want %q", got, want)
	}
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Error("AutoRepr on an unsupported value should panic")
		} else if _, ok := recovered.(*pretty.ReprError); !ok {
			t.Errorf("panic type = %T, want *ReprError", recovered)
		}
	}()
	pretty.AutoRepr(42)
}

func TestRepr(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{nil, "None"},
		{true, "True"},
		{false, "False"},
		{42, "42"},
		{int64(-7), "-7"},
		{uint8(9), "9"},
		{1.5, "1.5"},
		{"hi", "'hi'"},
		{[]any{1, "a", true, nil}, "[1, 'a', True, None]"},
		{map[string]int{"a": 1}, "{'a': 1}"},
		{dataTestReprBox{"a", 2}, "ReprBox('a')"},
		{dataTestStringer{1}, "Stringer"},
		{core.Tuple{1}, "(1,)"},
		{core.Bytes("ab"), "b'ab'"},
		{core.Ellipsis, "Ellipsis"},
	}
	for _, tt := range tests {
		if got := pretty.Repr(tt.value); got != tt.want {
			t.Errorf("Repr(%#v) = %q, want %q", tt.value, got, tt.want)
		}
	}
	if got := pretty.Repr(errors.New("boom")); !strings.HasSuffix(got, "('boom')") {
		t.Errorf("Repr(error) = %q", got)
	}
	if got := pretty.Repr(reflect.TypeOf(0)); got != "<class 'int'>" {
		t.Errorf("Repr(reflect.Type) = %q", got)
	}
}

type dataTestPoint struct {
	X     int    `rich:"x"`
	Y     int    `rich:"y"`
	Label string `rich:"label"`
	// hidden is read via reflection by pretty.Repr to verify unexported fields
	// are omitted, so the unused linter cannot see its use.
	hidden int //nolint:unused // read reflectively by pretty.Repr to verify unexported fields are omitted.
}

type dataTestCycle struct {
	Next *dataTestCycle
	Val  int
}

func TestPrettyReprGoValues(t *testing.T) {
	tests := []struct {
		name  string
		value any
		opts  []pretty.PrettyOption
		want  string
	}{
		{"nil", nil, nil, "None"},
		{"int", 5, nil, "5"},
		{"bool", true, nil, "True"},
		{"float", 1.0, nil, "1.0"},
		{"float_exp", 1e16, nil, "1e+16"},
		{"float_small", 0.00001, nil, "1e-05"},
		{"float_neg_zero", dataTestCopysignZero(), nil, "-0.0"},
		{"float_nan", math.NaN(), nil, "nan"},
		{"float_inf", dataTestInf(), nil, "inf"},
		{"string", "abc", nil, "'abc'"},
		{"bytes", []byte{0, 0xff}, nil, "b'\\x00\\xff'"},
		{"nil_bytes", []byte(nil), nil, "b''"},
		{"nil_slice", []int(nil), nil, "[]"},
		{"nil_map", map[string]int(nil), nil, "{}"},
		{"empty_slice", []int{}, nil, "[]"},
		{"empty_map", map[string]int{}, nil, "{}"},
		{"array", [3]int{1, 2, 3}, nil, "[1, 2, 3]"},
		{"slice", []string{"a", "b"}, nil, "['a', 'b']"},
		{"map", map[string]int{"b": 2, "a": 1}, nil, "{'a': 1, 'b': 2}"},
		{"struct", dataTestPoint{X: 1, Y: 2, Label: "p"}, nil, "dataTestPoint(x=1, y=2, label='p')"},
		{"struct_ptr", &dataTestPoint{X: 1, Y: 2, Label: "p"}, nil, "dataTestPoint(x=1, y=2, label='p')"},
		{"nil_ptr", (*dataTestPoint)(nil), nil, "None"},
		{"tuple", core.Tuple{1, 2}, nil, "(1, 2)"},
		{"tuple_one", core.Tuple{1}, nil, "(1,)"},
		{"set", core.Set{3, 1, 2}, nil, "{1, 2, 3}"},
		{"empty_set", core.Set{}, nil, "set()"},
		{"bytes_type", core.Bytes("hi"), nil, "b'hi'"},
		{"ellipsis", core.Ellipsis, nil, "Ellipsis"},
		{"type", reflect.TypeOf(0), nil, "<class 'int'>"},
		{"rich_repr", dataTestRich{"bob", 30, "default"}, nil, "dataTestRich('bob', age=30)"},
		{"rich_repr_full", dataTestRich{"bob", 30, "x"}, nil, "dataTestRich('bob', age=30, opt='x')"},
		{"rich_repr_angular", dataTestRichAngular{1, "b"}, nil, "<dataTestRichAngular a=1 b='b'>"},
		{"rich_repr_maxdepth", dataTestRichAngular{1, "b"}, []pretty.PrettyOption{pretty.WithPrettyMaxDepth(0)}, "<dataTestRichAngular...>"},
		{"rich_repr_panic_fallback", dataTestRichPanic{}, nil, "dataTestRichPanic()"},
		{"max_string", []string{"abcdef"}, []pretty.PrettyOption{pretty.WithPrettyMaxString(3)}, "['abc'+3]"},
		{"max_length", []int{1, 2, 3}, []pretty.PrettyOption{pretty.WithPrettyMaxLength(2)}, "[1, 2, ... +1]"},
		{"max_depth_list", []any{[]any{1}}, []pretty.PrettyOption{pretty.WithPrettyMaxDepth(1)}, "[[...]]"},
		{"expand_all", []any{1, []any{2}}, []pretty.PrettyOption{pretty.WithPrettyExpandAll(true)}, "[\n    1,\n    [\n        2\n    ]\n]"},
		{"indent_size", []any{1, []any{2}}, []pretty.PrettyOption{pretty.WithPrettyExpandAll(true), pretty.WithPrettyIndentSize(2)}, "[\n  1,\n  [\n    2\n  ]\n]"},
		{"width", []any{1, 2, 3}, []pretty.PrettyOption{pretty.WithPrettyMaxWidth(6)}, "[\n    1,\n    2,\n    3\n]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pretty.PrettyRepr(tt.value, tt.opts...); got != tt.want {
				t.Errorf("PrettyRepr = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrettyReprCycles(t *testing.T) {
	s := []any{1}
	s[0] = s
	if got := pretty.PrettyRepr(s); got != "[...]" {
		t.Errorf("slice cycle = %q", got)
	}
	m := map[string]any{}
	m["self"] = m
	if got := pretty.PrettyRepr(m); got != "{'self': ...}" {
		t.Errorf("map cycle = %q", got)
	}
	n := &dataTestCycle{Val: 1}
	n.Next = n
	if got := pretty.PrettyRepr(n); got != "dataTestCycle(Next=..., Val=1)" {
		t.Errorf("pointer cycle = %q", got)
	}
}

func TestPrettyErrorsAndStringers(t *testing.T) {
	if got := pretty.PrettyRepr(errors.New("boom")); !strings.HasSuffix(got, "('boom')") {
		t.Errorf("PrettyRepr(error) = %q", got)
	}
	if got := pretty.PrettyRepr(dataTestStringer{1}); got != "Stringer" {
		t.Errorf("PrettyRepr(Stringer) = %q", got)
	}
	if got := pretty.PrettyRepr(&dataTestStringer{1}); got != "Stringer" {
		t.Errorf("PrettyRepr(*Stringer) = %q", got)
	}
}

func TestIsExpandable(t *testing.T) {
	tests := []struct {
		value any
		want  bool
	}{
		{nil, false},
		{5, false},
		{"str", false},
		{[]byte{1}, false},
		{[]int{1}, true},
		{map[string]int{}, true},
		{[2]int{1, 2}, true},
		{dataTestPoint{}, true},
		{&dataTestPoint{}, true},
		{dataTestStringer{}, false},
		{&dataTestStringer{}, false},
		{dataTestReprBox{}, true},
		{dataTestRich{}, true},
		{dataTestRichAngular{}, true},
		{errors.New("x"), false},
		{reflect.TypeOf(0), false},
		{(*dataTestPoint)(nil), false},
	}
	for _, tt := range tests {
		if got := pretty.IsExpandable(tt.value); got != tt.want {
			t.Errorf("IsExpandable(%#v) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestPrettyNode(t *testing.T) {
	if got := pretty.PrettyRepr(&pretty.PrettyNode{KeyRepr: "abc"}); got != "abc: " {
		t.Errorf("PrettyRepr(KeyRepr) = %q", got)
	}
	node := &pretty.PrettyNode{
		OpenBrace:  "[",
		CloseBrace: "]",
		Children: []*pretty.PrettyNode{
			{ValueRepr: "1"},
			{ValueRepr: "2", Last: true},
		},
	}
	if got := node.String(); got != "[1, 2]" {
		t.Errorf("String() = %q", got)
	}
	if node.CheckLength(0, 5) || !node.CheckLength(0, 6) {
		t.Error("CheckLength did not match Python")
	}
	if got := node.Render(); got != "[1, 2]" {
		t.Errorf("Render() = %q", got)
	}
	if got := node.Render(pretty.WithPrettyMaxWidth(4), pretty.WithPrettyIndentSize(2)); got != "[\n  1,\n  2\n]" {
		t.Errorf("Render(expanded) = %q", got)
	}
	tuple := &pretty.PrettyNode{
		OpenBrace:  "(",
		CloseBrace: ")",
		IsTuple:    true,
		Children:   []*pretty.PrettyNode{{ValueRepr: "1", Last: true}},
	}
	if got := tuple.String(); got != "(1,)" {
		t.Errorf("tuple String() = %q", got)
	}
	if got := tuple.Render(pretty.WithPrettyExpandAll(true), pretty.WithPrettyIndentSize(2)); got != "(\n  1,\n)" {
		t.Errorf("tuple Render() = %q", got)
	}
	angular := &pretty.PrettyNode{
		OpenBrace:  "<Foo ",
		CloseBrace: ">",
		Separator:  " ",
		Children: []*pretty.PrettyNode{
			{ValueRepr: "1", Last: true},
			{KeyRepr: "a", ValueRepr: "2", KeySeparator: "=", Last: true},
		},
	}
	if got := angular.String(); got != "<Foo 1a=2>" {
		t.Errorf("angular String() = %q", got)
	}
	if got := angular.Render(pretty.WithPrettyMaxWidth(3), pretty.WithPrettyIndentSize(2)); got != "<Foo \n  1\n  a=2\n>" {
		t.Errorf("angular Render() = %q", got)
	}
	if tokens := pretty.NewPrettyNode().Tokens(); len(tokens) != 0 {
		t.Errorf("empty node tokens = %v", tokens)
	}
	if got := pretty.PrettyRepr(pretty.PrettyNode{ValueRepr: "x"}); got != "x" {
		t.Errorf("PrettyRepr(PrettyNode value) = %q", got)
	}
	// Traverse exposes the node tree.
	traversed := pretty.Traverse([]int{1, 2})
	if traversed.OpenBrace != "[" || len(traversed.Children) != 2 || !traversed.Children[1].Last {
		t.Errorf("Traverse = %+v", traversed)
	}
}

type dataTestEmptyRepr struct{}

func (dataTestEmptyRepr) Repr() string { return "" }

func TestPrettyRenderOptions(t *testing.T) {
	// Empty repr fallback.
	c := dataTestNewCon(80, "")
	got := dataTestRender(c, pretty.NewPretty(dataTestEmptyRepr{}))
	if !strings.Contains(got, "__repr__ returned empty string") {
		t.Errorf("empty repr output = %q", got)
	}
	// Insert line.
	c = dataTestNewCon(80, "")
	got = dataTestRender(c, pretty.NewPretty(core.Tuple{1}, pretty.WithPrettyInsertLine(true), pretty.WithPrettyExpandAll(true)))
	if got != "\n(\n    1,\n)\n" {
		t.Errorf("insert line output = %q", got)
	}
	// Highlighter override.
	c = dataTestNewCon(40, "standard")
	got = dataTestRender(c, pretty.NewPretty([]int{1}, pretty.WithPrettyHighlighter(core.NewNullHighlighter())))
	if strings.Contains(got, "\x1b[") {
		t.Errorf("null highlighter output contains ANSI: %q", got)
	}
	// Indent guides.
	c = dataTestNewCon(80, "")
	got = dataTestRender(c, pretty.NewPretty([]any{100, 200}, pretty.WithPrettyIndentGuides(true)), core.WithPrintWidth(8))
	if got != "[\n│   100,\n│   200\n]\n" {
		t.Errorf("indent guides output = %q", got)
	}
	// An explicit indent_size of 0 is honored (unlike the zero value default).
	c = dataTestNewCon(80, "")
	got = dataTestRender(c, pretty.NewPretty([]any{1, []any{2}}, pretty.WithPrettyExpandAll(true), pretty.WithPrettyIndentSize(0)))
	if got != "[\n1,\n[\n2\n]\n]\n" {
		t.Errorf("indent size 0 output = %q", got)
	}
	got = pretty.PrettyRepr([]any{1, []any{2}}, pretty.WithPrettyExpandAll(true), pretty.WithPrettyIndentSize(0))
	if got != "[\n1,\n[\n2\n]\n]" {
		t.Errorf("PrettyRepr indent size 0 = %q", got)
	}
	// A directly constructed Pretty uses the Python default indent size.
	direct := &pretty.Pretty{Object: []any{1, []any{2}}, ExpandAll: true}
	got = dataTestRender(c, direct)
	if got != "[\n    1,\n    [\n        2\n    ]\n]\n" {
		t.Errorf("direct Pretty output = %q", got)
	}
	// Measure.
	c = dataTestNewCon(80, "")
	m := pretty.NewPretty([]string{"alpha", "beta", "delta", "gamma"}, pretty.WithPrettyExpandAll(true)).Measure(c.Console, c.Options())
	if m.Minimum != 12 || m.Maximum != 12 {
		t.Errorf("Pretty.Measure = %+v", m)
	}
	m = pretty.NewPretty(dataTestEmptyRepr{}).Measure(c.Console, c.Options())
	if m.Minimum != 0 || m.Maximum != 0 {
		t.Errorf("Pretty.Measure(empty) = %+v", m)
	}
	// Justify is applied.
	c = dataTestNewCon(20, "")
	got = dataTestRender(c, pretty.NewPretty([]any{1, 2, 3}, pretty.WithPrettyExpandAll(true)), core.WithPrintJustify(geometry.JustifyCenter))
	want := "         [          \n           1,       \n           2,       \n           3        \n         ]          \n"
	if got != want {
		t.Errorf("justified output = %q, want %q", got, want)
	}
	// No wrap.
	c = dataTestNewCon(10, "")
	got = dataTestRender(c, pretty.NewPretty("hello world foo bar", pretty.WithPrettyNoWrap(true)))
	if got != "'hello wor\n" {
		t.Errorf("no_wrap output = %q", got)
	}
	// Overflow.
	c = dataTestNewCon(10, "")
	got = dataTestRender(c, pretty.NewPretty("hello world foo bar", pretty.WithPrettyOverflow(geometry.OverflowEllipsis)))
	if got != "'hello \nworld foo \nbar'\n" {
		t.Errorf("overflow output = %q", got)
	}
	// Margin forces earlier expansion.
	c = dataTestNewCon(30, "")
	got = dataTestRender(c, pretty.NewPretty([]any{1, 2, 3}, pretty.WithPrettyMargin(10)), core.WithPrintWidth(10))
	if got != "[\n    1,\n    2,\n    3\n]\n" {
		t.Errorf("margin output = %q", got)
	}
	// ReprMimeBundle.
	bundle := pretty.NewPretty(1).ReprMimeBundle(nil, nil)
	if !strings.Contains(bundle["text/plain"], "1") {
		t.Errorf("ReprMimeBundle = %v", bundle)
	}
}

func TestPprintAndInstall(t *testing.T) {
	c := dataTestNewCon(80, "")
	pretty.Pprint([]any{1, 2, 3, 4, 5}, pretty.WithPrettyConsole(c.Console), pretty.WithPrettyMaxLength(2))
	if got := c.String(); got != "[1, 2, ... +3]\n" {
		t.Errorf("Pprint output = %q", got)
	}
	c = dataTestNewCon(80, "")
	hook := pretty.Install(c.Console, pretty.WithPrettyMaxDepth(1))
	hook(nil)
	if got := c.String(); got != "" {
		t.Errorf("Install(nil) wrote %q", got)
	}
	hook(map[string]any{"foo": map[string]any{"bar": true}})
	if got := c.String(); got != "{'foo': {...}}\n" {
		t.Errorf("Install output = %q", got)
	}
	// Rich renderables are printed directly, while plain values are repr'd.
	c = dataTestNewCon(80, "")
	hook = pretty.Install(c.Console)
	table := tablepkg.NewTableGrid()
	table.AddColumn("")
	table.AddRow("direct")
	hook(table)
	if got := c.String(); got != "direct\n" {
		t.Errorf("Install(renderable) output = %q", got)
	}
	c = dataTestNewCon(80, "")
	hook = pretty.Install(c.Console)
	hook("text")
	if got := c.String(); got != "'text'\n" {
		t.Errorf("Install(string) output = %q", got)
	}
}

type dataTestDate struct{}

func TestJSONErrors(t *testing.T) {
	func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Error("NewJSON(invalid) did not panic")
				return
			}
			if _, ok := recovered.(*json.JSONDecodeError); !ok {
				t.Errorf("panic type = %T, want *JSONDecodeError", recovered)
			}
		}()
		json.NewJSON("{not json")
	}()

	func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Error("circular data did not panic")
				return
			}
			if _, ok := recovered.(*json.JSONEncodeError); !ok {
				t.Errorf("panic type = %T, want *JSONEncodeError", recovered)
			}
		}()
		s := []any{1}
		s[0] = s
		json.NewJSONFromData(s)
	}()

	func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Error("NaN with allow_nan=false did not panic")
				return
			}
			if err, ok := recovered.(*json.JSONEncodeError); !ok || err.Message != "Out of range float values are not JSON compliant" {
				t.Errorf("panic = %v", recovered)
			}
		}()
		json.NewJSONFromData([]any{math.NaN()}, json.WithJSONAllowNaN(false))
	}()
}

func TestJSONData(t *testing.T) {
	j := json.NewJSONFromData(map[string]any{"date": dataTestDate{}}, json.WithJSONDefault(func(value any) any {
		if _, ok := value.(dataTestDate); ok {
			return "2021-01-01"
		}
		return value
	}))
	if got := j.Text.Plain(); got != "{\n  \"date\": \"2021-01-01\"\n}" {
		t.Errorf("JSON default = %q", got)
	}
	j = json.NewJSONFromData([]any{math.NaN(), math.Inf(1), math.Inf(-1)})
	if got := j.Text.Plain(); got != "[\n  NaN,\n  Infinity,\n  -Infinity\n]" {
		t.Errorf("JSON nan = %q", got)
	}
	j = json.NewJSONFromData(map[any]any{1: "a", true: "b", nil: "c"})
	if got := j.Text.Plain(); got != "{\n  \"1\": \"a\",\n  \"null\": \"c\",\n  \"true\": \"b\"\n}" {
		t.Errorf("JSON keys = %q", got)
	}
	j = json.NewJSONFromData(map[any]any{"ok": 1, [2]int{1, 2}: 2}, json.WithJSONSkipKeys(true))
	if got := j.Text.Plain(); got != "{\n  \"ok\": 1\n}" {
		t.Errorf("JSON skip_keys = %q", got)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("unsupported map key did not panic")
			}
		}()
		json.NewJSONFromData(map[any]any{[2]int{1, 2}: 2})
	}()
	// Indent variants.
	if got := json.NewJSON(`{"a": [1, 2]}`, json.WithJSONIndent(nil)).Text.Plain(); got != `{"a": [1, 2]}` {
		t.Errorf("compact = %q", got)
	}
	if got := json.NewJSON(`{"a": [1, 2]}`, json.WithJSONIndent(0)).Text.Plain(); got != "{\n\"a\": [\n1,\n2\n]\n}" {
		t.Errorf("indent 0 = %q", got)
	}
	if got := json.NewJSON(`{"a": [1, 2]}`, json.WithJSONIndent("--")).Text.Plain(); got != "{\n--\"a\": [\n----1,\n----2\n--]\n}" {
		t.Errorf("indent string = %q", got)
	}
	// FromData with a struct falls back to encoding/json and then re-encodes.
	type payload struct {
		A int     `json:"a"`
		B float64 `json:"b"`
	}
	if got := json.NewJSONFromData(payload{A: 1, B: 1e6}).Text.Plain(); got != "{\n  \"a\": 1,\n  \"b\": 1000000\n}" {
		t.Errorf("struct data = %q", got)
	}
	// The text does not wrap and has no overflow set.
	j = json.NewJSON(`{"a": 1}`)
	if noWrap := j.Text.NoWrap(); noWrap == nil || !*noWrap {
		t.Error("JSON text should have no_wrap = true")
	}
	if overflow := j.Text.Overflow(); overflow != nil {
		t.Errorf("JSON text overflow = %v, want nil", *overflow)
	}
	// RichCast returns the text; Render renders it.
	if j.Rich() != j.Text {
		t.Error("JSON.Rich should return the text")
	}
	c := dataTestNewCon(40, "")
	if got := dataTestRender(c, j); got != "{\n  \"a\": 1\n}\n" {
		t.Errorf("JSON render = %q", got)
	}
	if segs := (json.JSON{}).Render(c.Console, c.Options()); len(segs) != 0 {
		t.Errorf("zero JSON render = %v", segs)
	}
	// Integer normalization from parsed JSON.
	if got := json.NewJSON(`{"a": -0, "b": 12345678901234567890}`).Text.Plain(); got != "{\n  \"a\": 0,\n  \"b\": 12345678901234567890\n}" {
		t.Errorf("integer normalization = %q", got)
	}
}

func TestTreeHelpers(t *testing.T) {
	tree := treepkg.NewTree("root")
	a := tree.AddLeaf("a")
	a.Add("a1")
	b := tree.Add("b")
	b.Expanded = false
	if !tree.IsExpanded() || !a.IsExpanded() || b.IsExpanded() {
		t.Error("unexpected initial expanded state")
	}
	b.Expand()
	if !b.IsExpanded() {
		t.Error("Expand did not set Expanded")
	}
	b.Collapse()
	if b.IsExpanded() {
		t.Error("Collapse did not clear Expanded")
	}
	b.Toggle()
	if !b.IsExpanded() {
		t.Error("Toggle did not flip Expanded")
	}
	tree.CollapseAll()
	if tree.IsExpanded() || a.IsExpanded() || b.IsExpanded() {
		t.Error("CollapseAll did not collapse the subtree")
	}
	tree.ExpandAll()
	if !tree.IsExpanded() || !a.IsExpanded() || !b.IsExpanded() {
		t.Error("ExpandAll did not expand the subtree")
	}
	if !tree.Remove(a) || tree.Remove(a) {
		t.Error("Remove returned unexpected result")
	}
	if len(tree.Children) != 1 || tree.Children[0] != b {
		t.Errorf("unexpected children after Remove: %v", tree.Children)
	}
	var alias = *tree
	if alias.Label != "root" {
		t.Errorf("TreeNode alias label = %v", alias.Label)
	}
	// Highlight inheritance.
	parent := treepkg.NewTree("p", treepkg.WithTreeHighlight(true))
	child := parent.Add("c")
	if child.Highlight {
		t.Error("child highlight should default to false")
	}
	inherited := parent.Add("c2", treepkg.WithTreeInheritHighlight())
	if !inherited.Highlight {
		t.Error("WithTreeInheritHighlight should inherit the parent's highlight")
	}
	explicit := parent.Add("c3", treepkg.WithTreeHighlight(false), treepkg.WithTreeInheritHighlight())
	if explicit.Highlight {
		t.Error("explicit WithTreeHighlight should win over inherit")
	}
	// ReprMimeBundle.
	if bundle := tree.ReprMimeBundle(nil, nil); !strings.Contains(bundle["text/plain"], "root") {
		t.Errorf("Tree.ReprMimeBundle = %v", bundle)
	}
}

func TestTreeMeasure(t *testing.T) {
	c := dataTestNewCon(80, "")
	tree := treepkg.NewTree("foo")
	tree.Add("bar")
	tree.Add("mushroom risotto")
	got := core.Measurement{}.Get(c.Console, c.Options(), tree)
	if got.Minimum != 12 || got.Maximum != 20 {
		t.Errorf("Tree measure = %+v, want {12 20}", got)
	}
}

func TestTableInitAppendColumn(t *testing.T) {
	headerNames := []string{"header1", "header2", "header3"}
	table := tablepkg.NewTable(headerNames[0], headerNames[1], headerNames[2])
	if len(table.Columns) != 3 {
		t.Fatalf("columns = %d", len(table.Columns))
	}
	for index, column := range table.Columns {
		if column.Header != headerNames[index] || column.Index != index {
			t.Errorf("column %d = %+v", index, column)
		}
		if column.Justify != geometry.JustifyLeft || column.Vertical != geometry.VerticalAlignTop || column.Overflow != geometry.OverflowEllipsis {
			t.Errorf("column %d defaults = %+v", index, column)
		}
		if column.Highlight {
			t.Errorf("column %d highlight should default to false", index)
		}
	}
	cols := []*tablepkg.Column{
		tablepkg.NewColumn("a"),
		tablepkg.NewColumn("b"),
		tablepkg.NewColumn("c"),
	}
	table = tablepkg.NewTable(cols[0], cols[1], cols[2])
	if len(table.Columns) != 3 || table.Columns[1] != cols[1] || cols[1].Index != 1 {
		t.Errorf("columns from pointers = %+v", table.Columns)
	}
	// Passing Column values copies them.
	value := tablepkg.Column{Header: "v"}
	table = tablepkg.NewTable(value)
	if len(table.Columns) != 1 || table.Columns[0].Header != "v" {
		t.Errorf("column from value = %+v", table.Columns)
	}
}

func TestTableNotRenderable(t *testing.T) {
	type dataTestFoo struct{}
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("AddRow with a non-renderable did not panic")
		}
		err, ok := recovered.(*core.NotRenderableError)
		if !ok {
			t.Fatalf("panic type = %T", recovered)
		}
		if err.Message != "unable to render dataTestFoo; a string or other renderable object is required" {
			t.Errorf("message = %q", err.Message)
		}
	}()
	table := tablepkg.NewTable()
	table.AddRow(dataTestFoo{})
}

func TestTableRowStyle(t *testing.T) {
	console := dataTestNewCon(80, "").Console
	table := tablepkg.NewTable()
	table.AddRow("foo")
	table.AddRowWith([]any{"bar"}, tablepkg.WithRowStyle("on red"))
	if style := table.GetRowStyle(console, 0); !style.IsNull() {
		t.Errorf("row 0 style = %v, want null", style)
	}
	if style := table.GetRowStyle(console, 1); !style.Equal(console.GetStyle("on red")) {
		t.Errorf("row 1 style = %v", style)
	}
	table.RowStyles = []any{"red", "yellow"}
	rowStyle := console.GetStyle("on red")
	if style := table.GetRowStyle(console, 0); !style.Equal(console.GetStyle("red")) {
		t.Errorf("alternating row 0 style = %v", style)
	}
	expected := console.GetStyle("yellow").Add(&rowStyle)
	if style := table.GetRowStyle(console, 1); !style.Equal(expected) {
		t.Errorf("alternating row 1 style = %v, want %v", style, expected)
	}
}

func TestTableColumnHelpers(t *testing.T) {
	table := tablepkg.NewTable()
	col := table.AddColumn("h", tablepkg.WithColumnFooter("f"), tablepkg.WithColumnWidth(5), tablepkg.WithColumnMinWidth(2), tablepkg.WithColumnMaxWidth(8), tablepkg.WithColumnRatio(3), tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnHighlight(true), tablepkg.WithColumnJustify(geometry.JustifyRight), tablepkg.WithColumnVertical(geometry.VerticalAlignBottom), tablepkg.WithColumnOverflow(geometry.OverflowCrop), tablepkg.WithColumnStyle("red"), tablepkg.WithColumnHeaderStyle("bold"), tablepkg.WithColumnFooterStyle("italic"))
	table.AddRow("cell")
	if col.Index != 0 || !col.Flexible() || *col.Ratio != 3 || *col.Width != 5 || *col.MinWidth != 2 || *col.MaxWidth != 8 {
		t.Errorf("column options not applied: %+v", col)
	}
	if len(col.Cells()) != 1 || col.Cells()[0] != "cell" {
		t.Errorf("Cells() = %v", col.Cells())
	}
	copied := col.Copy()
	if len(copied.Cells()) != 0 || copied.Header != "h" || copied.Index != 0 {
		t.Errorf("Copy() = %+v", copied)
	}
	plain := tablepkg.NewColumn("p")
	if plain.Flexible() || plain.Justify != geometry.JustifyLeft || plain.Vertical != geometry.VerticalAlignTop || plain.Overflow != geometry.OverflowEllipsis {
		t.Errorf("NewColumn defaults = %+v", plain)
	}
}

func TestTableAddRowExtraColumns(t *testing.T) {
	table := tablepkg.NewTable("A")
	table.AddRow("1")
	table.AddRow("2", "3", nil, "5")
	if len(table.Columns) != 4 || table.RowCount() != 2 {
		t.Fatalf("columns=%d rows=%d", len(table.Columns), table.RowCount())
	}
	if len(table.Columns[0].Cells()) != 2 {
		t.Errorf("column 0 cells = %v", table.Columns[0].Cells())
	}
	// Existing rows are padded with empty Text cells.
	for index := 1; index < 4; index++ {
		cells := table.Columns[index].Cells()
		if len(cells) != 2 {
			t.Fatalf("column %d cells = %v", index, cells)
		}
		if text, ok := cells[0].(*core.Text); !ok || text.Plain() != "" {
			t.Errorf("column %d row 0 padding = %#v", index, cells[0])
		}
	}
	if table.Columns[2].Cells()[1] != "" {
		t.Errorf("nil cell should become empty string, got %#v", table.Columns[2].Cells()[1])
	}
	if table.Columns[3].Cells()[1] != "5" {
		t.Errorf("cell = %#v", table.Columns[3].Cells()[1])
	}
	// New columns inherit the table highlight setting.
	highlighted := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableHighlight(true))
	highlighted.AddRow("1", "'FOO'")
	if !highlighted.Columns[0].Highlight || !highlighted.Columns[1].Highlight {
		t.Error("columns created by AddRow should inherit highlight")
	}
}

func TestTableMeasureEdgeCases(t *testing.T) {
	console := dataTestNewCon(100, "").Console
	table := tablepkg.NewTable("test_header")
	if got := table.Measure(console, console.Options().WithWidth(10)); got.Minimum != 10 || got.Maximum != 10 {
		t.Errorf("Measure(width=10) = %+v", got)
	}
	negative := tablepkg.NewTable("test_header", tablepkg.WithTableWidth(-1))
	if got := negative.Measure(console, console.Options()); got.Minimum != 0 || got.Maximum != 0 {
		t.Errorf("Measure(width=-1) = %+v", got)
	}
	// Table.expand is implied by width.
	table.Width = iptr(20)
	if !table.ExpandEnabled() {
		t.Error("width should imply expansion")
	}
	table.Width = nil
	table.Expand = true
	if !table.ExpandEnabled() {
		t.Error("Expand should enable expansion")
	}
	// Min width.
	minTable := tablepkg.NewTable("foo", tablepkg.WithTableMinWidth(30))
	minTable.AddRow("bar")
	if got := minTable.Measure(console, console.Options().WithWidth(100)); got.Minimum != 30 || got.Maximum != 30 {
		t.Errorf("min width measure = %+v", got)
	}
	c := dataTestNewCon(100, "")
	output := dataTestRender(c, minTable)
	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if cellspkg.CellLen(line) != 30 {
			t.Errorf("min width line = %q (len %d)", line, cellspkg.CellLen(line))
		}
	}
}

func TestTableNoColumns(t *testing.T) {
	c := dataTestNewCon(80, "")
	if got := dataTestRender(c, tablepkg.NewTable()); got != "\n" {
		t.Errorf("empty table output = %q", got)
	}
}

func TestTablePaddingAndGrid(t *testing.T) {
	// Regression test for padding between grid cells.
	c := dataTestNewCon(80, "")
	table := tablepkg.NewTableGrid(tablepkg.WithTablePadding([2]int{0, 1}))
	for i := 0; i < 3; i++ {
		table.AddColumn("", tablepkg.WithColumnWidth(3))
	}
	table.AddRow("aaa", "aaa", "aaa")
	if got := dataTestRender(c, table); got != "aaa aaa aaa\n" {
		t.Errorf("grid output = %q", got)
	}
	table.SetPadding(1)
	if top, right, bottom, left := table.PaddingDims(); top != 1 || right != 1 || bottom != 1 || left != 1 {
		t.Errorf("PaddingDims = %d,%d,%d,%d", top, right, bottom, left)
	}
	if table.ExtraWidth() != 0 {
		t.Errorf("grid ExtraWidth = %d", table.ExtraWidth())
	}
	// Box options accept values and pointers.
	if tbl := tablepkg.NewTable(tablepkg.WithTableBox(boxpkg.SQUARE)); tbl.Box == nil || tbl.Box.TopLeft != boxpkg.SQUARE.TopLeft {
		t.Error("WithTableBox(Box) did not set the box")
	}
	if tbl := tablepkg.NewTable(tablepkg.WithTableBox(&boxpkg.SQUARE)); tbl.Box == nil || tbl.Box.TopLeft != boxpkg.SQUARE.TopLeft {
		t.Error("WithTableBox(*Box) did not set the box")
	}
	if tbl := tablepkg.NewTable(tablepkg.WithTableNoBox()); tbl.Box != nil {
		t.Error("WithTableNoBox did not clear the box")
	}
	// Options passed to NewTable / NewTableGrid.
	tbl := tablepkg.NewTable("A", tablepkg.WithTableTitle("T"), tablepkg.WithTableCaption("C"), tablepkg.WithTableMinWidth(20), tablepkg.WithTableWidth(30), tablepkg.WithTableSafeBox(false), tablepkg.WithTableCollapsePadding(true), tablepkg.WithTablePadEdge(false), tablepkg.WithTableExpand(true), tablepkg.WithTableShowHeader(false), tablepkg.WithTableShowFooter(true), tablepkg.WithTableShowEdge(false), tablepkg.WithTableShowLines(true), tablepkg.WithTableLeading(2), tablepkg.WithTableStyle("red"), tablepkg.WithTableRowStyles("dim", "red"), tablepkg.WithTableHeaderStyle("bold"), tablepkg.WithTableFooterStyle("italic"), tablepkg.WithTableBorderStyle("blue"), tablepkg.WithTableTitleStyle("green"), tablepkg.WithTableCaptionStyle("cyan"), tablepkg.WithTableTitleJustify(geometry.JustifyLeft), tablepkg.WithTableCaptionJustify(geometry.JustifyRight), tablepkg.WithTableHighlight(true))
	if tbl.Title != "T" || tbl.Caption != "C" || *tbl.Width != 30 || *tbl.MinWidth != 20 || tbl.SafeBox == nil || *tbl.SafeBox || !tbl.CollapsePadding || tbl.PadEdge || !tbl.Expand || tbl.ShowHeader || !tbl.ShowFooter || tbl.ShowEdge || !tbl.ShowLines || tbl.Leading != 2 || tbl.Style != "red" || len(tbl.RowStyles) != 2 || tbl.HeaderStyle != "bold" || tbl.FooterStyle != "italic" || tbl.BorderStyle != "blue" || tbl.TitleStyle != "green" || tbl.CaptionStyle != "cyan" || tbl.TitleJustify != geometry.JustifyLeft || tbl.CaptionJustify != geometry.JustifyRight || !tbl.Highlight {
		t.Errorf("table options not applied: %+v", tbl)
	}
	grid := tablepkg.NewTableGrid("a", tablepkg.WithTableExpand(true))
	if grid.Box != nil || grid.ShowHeader || grid.ShowFooter || grid.ShowEdge || !grid.CollapsePadding || grid.PadEdge || !grid.Expand || len(grid.Columns) != 1 {
		t.Errorf("grid defaults = %+v", grid)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("WithTableBox with an invalid type did not panic")
			}
		}()
		tablepkg.NewTable(tablepkg.WithTableBox("bad"))
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("NewTable with an invalid header did not panic")
			}
		}()
		tablepkg.NewTable(42)
	}()
}

func TestTableVerticalCellProvider(t *testing.T) {
	// A cell exposing a Vertical field overrides the column alignment.
	c := dataTestNewCon(30, "")
	table := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableBox(boxpkg.SQUARE))
	table.AddColumn("", tablepkg.WithColumnVertical(geometry.VerticalAlignTop))
	table.AddColumn("")
	table.AddRow(align.Align{Renderable: "foo", Vertical: geometry.VerticalAlignBottom}, "a\nb\nc")
	want := "┌─────┬───┐\n│     │ a │\n│     │ b │\n│ foo │ c │\n└─────┴───┘\n"
	if got := dataTestRender(c, table); got != want {
		t.Errorf("vertical provider output = %q, want %q", got, want)
	}
}

func TestTableVerticalAlignTop(t *testing.T) {
	c := dataTestNewCon(80, "")
	makeTable := func(vertical geometry.VerticalAlignMethod) *tablepkg.Table {
		table := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableBox(boxpkg.SQUARE))
		table.AddColumn("", tablepkg.WithColumnVertical(vertical))
		table.AddRow("foo", "bar\nbar\nbar\nbar\nbar")
		return table
	}
	got := dataTestRender(c, makeTable(geometry.VerticalAlignTop))
	want := "┌─────┬─────┐\n│ foo │ bar │\n│     │ bar │\n│     │ bar │\n│     │ bar │\n│     │ bar │\n└─────┴─────┘\n"
	if got != want {
		t.Errorf("vertical top output = %q, want %q", got, want)
	}
	got = dataTestRender(c, makeTable(geometry.VerticalAlignMiddle))
	want = "┌─────┬─────┐\n│     │ bar │\n│     │ bar │\n│ foo │ bar │\n│     │ bar │\n│     │ bar │\n└─────┴─────┘\n"
	if got != want {
		t.Errorf("vertical middle output = %q, want %q", got, want)
	}
	got = dataTestRender(c, makeTable(geometry.VerticalAlignBottom))
	want = "┌─────┬─────┐\n│     │ bar │\n│     │ bar │\n│     │ bar │\n│     │ bar │\n│ foo │ bar │\n└─────┴─────┘\n"
	if got != want {
		t.Errorf("vertical bottom output = %q, want %q", got, want)
	}
}

func TestTableSection(t *testing.T) {
	c := dataTestNewCon(80, "")
	table := tablepkg.NewTable("foo")
	table.AddSection() // no-op
	table.AddRow("row1")
	table.AddRowWith([]any{"row2"}, tablepkg.WithRowEndSection(true))
	table.AddRow("row3")
	table.AddRow("row4")
	table.AddSection()
	table.AddRow("row5")
	table.AddSection() // no-op
	got := dataTestRender(c, table)
	want := "┏━━━━━━┓\n┃ foo  ┃\n┡━━━━━━┩\n│ row1 │\n│ row2 │\n├──────┤\n│ row3 │\n│ row4 │\n├──────┤\n│ row5 │\n└──────┘\n"
	if got != want {
		t.Errorf("section output = %q, want %q", got, want)
	}
}

func TestTableHighlightAddedByAddRow(t *testing.T) {
	c := dataTestNewCon(80, "standard")
	table := tablepkg.NewTable(tablepkg.WithTableShowHeader(false), tablepkg.WithTableHighlight(true))
	table.AddRow("1", "'FOO'")
	got := dataTestRender(c, table)
	want := "┌───┬───────┐\n│ \x1b[1;36m1\x1b[0m │ \x1b[32m'FOO'\x1b[0m │\n└───┴───────┘\n"
	if got != want {
		t.Errorf("highlight output = %q, want %q", got, want)
	}
}

func TestTableReprMimeBundle(t *testing.T) {
	table := tablepkg.NewTable("A")
	table.AddRow("1")
	bundle := table.ReprMimeBundle(nil, nil)
	if !strings.Contains(bundle["text/plain"], "A") {
		t.Errorf("ReprMimeBundle = %v", bundle)
	}
}

func TestTableColumnFillAndSection(t *testing.T) {
	// AddSection with no rows is a no-op.
	table := tablepkg.NewTable()
	table.AddSection()
	if table.RowCount() != 0 {
		t.Errorf("row count = %d", table.RowCount())
	}
	table.AddRow("row1")
	table.AddRowWith([]any{"row2"}, tablepkg.WithRowEndSection(true))
	table.AddSection()
	if !table.Rows[1].EndSection {
		t.Error("EndSection should be set")
	}
}

func dataTestFunc() {}

func TestPrettyLiteralReprs(t *testing.T) {
	tests := []struct {
		name  string
		value any
		opts  []pretty.PrettyOption
		want  string
	}{
		{"bytes_single_quote", []byte("a'b"), nil, `b"a'b"`},
		{"bytes_both_quotes", []byte("a'\"b"), nil, `b'a\'"b'`},
		{"bytes_escapes", []byte("a\\b\tc\nd\re"), nil, `b'a\\b\tc\nd\re'`},
		{"bytes_control", []byte{0x08, 0x7f, 0x80}, nil, `b'\x08\x7f\x80'`},
		{"bytes_max_string", []byte("abcdef"), []pretty.PrettyOption{pretty.WithPrettyMaxString(3)}, "b'abc'+3"},
		{"complex", complex(1, 2), nil, "(1+2j)"},
		{"complex_imag", complex(0, 2), nil, "2j"},
		{"complex_neg_imag", complex(1, -2), nil, "(1-2j)"},
		{"complex_zero_imag", complex(1, 0), nil, "(1+0j)"},
		{"nil_func", (func())(nil), nil, "None"},
		{"complex_key", map[complex128]int{complex(1, 2): 1}, nil, "{(1+2j): 1}"},
		{"bytes_key", map[core.Bytes]int{core.Bytes("k"): 1}, nil, "{b'k': 1}"},
		{"nil_key", map[any]int{nil: 1}, nil, "{None: 1}"},
		{"type_key", map[reflect.Type]int{reflect.TypeOf(0): 1}, nil, "{<class 'int'>: 1}"},
		{"array_key", map[[2]int]string{{1, 2}: "a"}, nil, "{[1, 2]: 'a'}"},
		{"bool_key", map[bool]int{true: 1, false: 2}, nil, "{False: 2, True: 1}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pretty.PrettyRepr(tt.value, tt.opts...); got != tt.want {
				t.Errorf("PrettyRepr = %q, want %q", got, tt.want)
			}
		})
	}
	// Functions are rendered as <function name>.
	if got := pretty.PrettyRepr(dataTestFunc); !strings.HasPrefix(got, "<function ") || !strings.HasSuffix(got, "dataTestFunc>") {
		t.Errorf("PrettyRepr(func) = %q", got)
	}
	// A Node passed to Pretty is rendered directly (as in Python's pretty_repr).
	c := dataTestNewCon(80, "")
	node := &pretty.PrettyNode{ValueRepr: "node-value"}
	if got := dataTestRender(c, pretty.NewPretty(node)); got != "node-value\n" {
		t.Errorf("Pretty(node) = %q", got)
	}
	// WithPrettyJustify is honored by NewPretty.
	c = dataTestNewCon(20, "")
	if got := dataTestRender(c, pretty.NewPretty("x", pretty.WithPrettyJustify(geometry.JustifyRight))); got != strings.Repeat(" ", 17)+"'x'\n" {
		t.Errorf("Pretty justify right = %q", got)
	}
}

func TestDecimalScalarTypes(t *testing.T) {
	tests := []struct {
		size any
		want string
	}{
		{int8(1), "1 byte"},
		{int16(2), "2 bytes"},
		{int32(1000), "1.0 kB"},
		{uint8(1), "1 byte"},
		{uint16(1000), "1.0 kB"},
		{uint32(1000000), "1.0 MB"},
		{float32(2.5), "2.5 bytes"},
		{1.5, "1.5 bytes"},
		{0.0, "0.0 bytes"},
		{1e6, "1.0 MB"},
		{nil, "0 bytes"},
	}
	for _, tt := range tests {
		if got := filesize.Decimal(tt.size); got != tt.want {
			t.Errorf("Decimal(%#v) = %q, want %q", tt.size, got, tt.want)
		}
	}
}

func TestJSONScalarTypes(t *testing.T) {
	j := json.NewJSONFromData([]any{
		int8(-1), int16(-2), int32(-3), int64(-4),
		uint(5), uint8(6), uint16(7), uint32(8), uint64(9),
		float32(1.5), float64(2.5),
	})
	want := "[\n  -1,\n  -2,\n  -3,\n  -4,\n  5,\n  6,\n  7,\n  8,\n  9,\n  1.5,\n  2.5\n]"
	if got := j.Text.Plain(); got != want {
		t.Errorf("scalar JSON = %q, want %q", got, want)
	}
	// Pointers, arrays, nil maps/slices and structs.
	value := 5
	cases := []struct {
		data any
		want string
	}{
		{(*int)(nil), "null"},
		{&value, "5"},
		{[2]int{1, 2}, "[\n  1,\n  2\n]"},
		{map[string]int(nil), "null"},
		{[]int(nil), "null"},
		{struct{ A int }{1}, "{\n  \"A\": 1\n}"},
		{int64(2), "2"},
	}
	for _, tt := range cases {
		if got := json.NewJSONFromData(tt.data).Text.Plain(); got != tt.want {
			t.Errorf("NewJSONFromData(%#v) = %q, want %q", tt.data, got, tt.want)
		}
	}
	// int64 and negative indent values.
	if got := json.NewJSON(`{"a": 1}`, json.WithJSONIndent(int64(2))).Text.Plain(); got != "{\n  \"a\": 1\n}" {
		t.Errorf("int64 indent = %q", got)
	}
	if got := json.NewJSON(`{"a": 1}`, json.WithJSONIndent(-1)).Text.Plain(); got != "{\n\"a\": 1\n}" {
		t.Errorf("negative indent = %q", got)
	}
	// Unsupported values panic with JSONEncodeError.
	func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Error("encoding a function did not panic")
				return
			}
			err, ok := recovered.(*json.JSONEncodeError)
			if !ok {
				t.Errorf("panic type = %T", recovered)
				return
			}
			if !strings.HasPrefix(err.Error(), "Object of type ") {
				t.Errorf("error = %q", err.Error())
			}
		}()
		json.NewJSONFromData(map[string]any{"f": func() {}})
	}()
}

func TestErrorStrings(t *testing.T) {
	if got := (&json.JSONDecodeError{Message: "bad json"}).Error(); got != "bad json" {
		t.Errorf("JSONDecodeError.Error = %q", got)
	}
	if got := (&json.JSONEncodeError{Message: "bad data"}).Error(); got != "bad data" {
		t.Errorf("JSONEncodeError.Error = %q", got)
	}
	if got := (&pretty.ReprError{Message: "bad repr"}).Error(); got != "bad repr" {
		t.Errorf("ReprError.Error = %q", got)
	}
	var nilDecode *json.JSONDecodeError
	if got := nilDecode.Error(); got != "" {
		t.Errorf("nil JSONDecodeError.Error = %q", got)
	}
	var nilEncode *json.JSONEncodeError
	if got := nilEncode.Error(); got != "" {
		t.Errorf("nil JSONEncodeError.Error = %q", got)
	}
}
