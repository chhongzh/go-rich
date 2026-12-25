package richtest

import (
	"bytes"
	"testing"
	"time"

	"github.com/chhongzh/go-rich/align"
	"github.com/chhongzh/go-rich/box"
	"github.com/chhongzh/go-rich/columns"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/filesize"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/json"
	layoutpkg "github.com/chhongzh/go-rich/layout"
	"github.com/chhongzh/go-rich/markdown"
	"github.com/chhongzh/go-rich/padding"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/progress"
	"github.com/chhongzh/go-rich/rule"
	"github.com/chhongzh/go-rich/spinner"
	"github.com/chhongzh/go-rich/syntax"
	tablepkg "github.com/chhongzh/go-rich/table"
	treepkg "github.com/chhongzh/go-rich/tree"
)

func renderablesOracleConsole(width int, opts ...consolepkg.ConsoleOption) (*consolepkg.Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := make([]consolepkg.ConsoleOption, 0, 7+len(opts))
	base = append(base,
		consolepkg.WithFile(buffer),
		consolepkg.WithForceTerminal(true),
		consolepkg.WithColorSystem("truecolor"),
		consolepkg.WithWidth(width),
		consolepkg.WithLegacyWindows(false),
		consolepkg.WithEnviron(map[string]string{}),
		consolepkg.WithHighlight(false),
	)
	return consolepkg.NewConsole(append(base, opts...)...), buffer
}

// renderablesOracleScenarios renders each scenario with the Go port and
// returns the captured output keyed by scenario name.
func renderablesOracleScenarios() map[string]string {
	out := map[string]string{}
	run := func(name string, width int, fn func(c *consolepkg.Console, b *bytes.Buffer), opts ...consolepkg.ConsoleOption) {
		c, b := renderablesOracleConsole(width, opts...)
		fn(c, b)
		out[name] = b.String()
	}

	// ---- core renderables ----
	run("table", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		t := tablepkg.NewTable(tablepkg.WithTableTitle("Stars"), tablepkg.WithTableCaption("A table"), tablepkg.WithTableBox(box.ROUNDED),
			tablepkg.WithTableTitleStyle("bold magenta"), tablepkg.WithTableBorderStyle("blue"))
		t.AddColumn("Name", tablepkg.WithColumnStyle("cyan"), tablepkg.WithColumnNoWrap(true))
		t.AddColumn("Age", tablepkg.WithColumnJustify(geometry.JustifyRight), tablepkg.WithColumnStyle("green"))
		t.AddRow("Alice", "30")
		t.AddRow("Bob", "7")
		c.Print(t)
	})

	run("panel", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(panel.NewPanel("Hello, [bold]World[/bold]!", panel.WithPanelTitle("Greeting"), panel.WithPanelSubtitle("sub"),
			panel.WithPanelBorderStyle("green"), panel.WithPanelExpand(false)))
	})

	run("tree", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		tree := treepkg.NewTree("[bold]root[/bold]")
		a := tree.Add("branch A")
		a.Add("leaf 1")
		a.Add("leaf 2")
		bb := tree.Add("branch B", treepkg.WithTreeStyle("dim"))
		bb.Add("leaf 3")
		c.Print(tree)
	})

	run("rule", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(rule.NewRule("Section", rule.WithRuleStyle("red"), rule.WithRuleAlign(geometry.AlignCenter)))
	})

	run("columns", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(columns.NewColumns([]geometry.RenderableType{"one", "two", "three", "four", "five", "six"},
			columns.WithColumnsWidth(30), columns.WithColumnsPadding([2]int{0, 2})))
	})

	run("align", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(align.NewAlign("Centered text", geometry.AlignCenter, align.WithAlignStyle("bold blue")))
	})

	run("padding", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(padding.NewPadding("Padded", [2]int{1, 2}, padding.WithPaddingStyle("on red")))
	})

	// ---- data renderables ----
	run("markdown", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(markdown.NewMarkdown("# Title\n\nSome **bold** and *italic* text with `code`.\n\n- item one\n- item two\n\n> quote\n\n```python\nx = 1\n```"))
	})

	run("syntax", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(syntax.NewSyntax("def add(a, b):\n    return a + b\n", "python", syntax.WithSyntaxTheme("monokai"), syntax.WithSyntaxLineNumbers(true)))
	})

	run("pretty", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(pretty.NewPretty([]any{1, 2, "three", []any{4, 5}, map[string]any{"only": true}}))
	})

	run("json", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(json.NewJSON(`{"name": "rich", "count": 3, "ok": true, "items": [1, 2]}`))
	})

	run("filesize", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(filesize.Decimal(1234567), filesize.Decimal(1000), filesize.Decimal(999))
	})

	// ---- progress / spinner ----
	run("progress_bar", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.PrintWith([]any{progress.NewProgressBar(progress.WithProgressBarTotalValue(100), progress.WithProgressBarCompleted(45), progress.WithProgressBarWidthValue(40))}, core.WithPrintEnd(""))
	})

	run("spinner", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(spinner.NewSpinner("dots", spinner.WithSpinnerText("Loading")))
	}, consolepkg.WithGetTime(func() float64 { return 0 }))

	// ---- layout / log ----
	run("layout", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		layout := layoutpkg.NewLayout(nil)
		layout.SplitColumn(
			layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("header"), layoutpkg.WithLayoutSize(3)),
			layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("main")),
			layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("footer"), layoutpkg.WithLayoutSize(1)),
		)
		layout.GetItem("main").SplitRow(
			layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("left"), layoutpkg.WithLayoutRatio(1)),
			layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("right"), layoutpkg.WithLayoutRatio(2)),
		)
		layout.GetItem("header").Update(panel.NewPanel("Header", panel.WithPanelStyle("bold")))
		layout.GetItem("left").Update("Left")
		layout.GetItem("right").Update("Right")
		layout.GetItem("footer").Update("Footer")
		c.Print(layout)
	})

	run("log_render", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		lr := consolepkg.NewLogRender(consolepkg.WithLogRenderShowTime(true), consolepkg.WithLogRenderShowLevel(true), consolepkg.WithLogRenderShowPath(true), consolepkg.WithLogRenderTimeFormat("TIME"))
		table := lr.Render(c, []geometry.RenderableType{core.NewText("hello"), core.NewText("world")},
			consolepkg.WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)),
			consolepkg.WithLogRenderCallLevel(core.NewText("INFO", core.WithTextStyle("bold green"))),
			consolepkg.WithLogRenderCallPath("foo.py"),
			consolepkg.WithLogRenderCallLineNo(42),
		)
		c.Print(table)
	})

	// ---- export / logging / rule ----
	run("export", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print("[bold red]Hello[/] [green]World[/]")
		out["export_text"] = c.ExportText(consolepkg.WithExportTextClear(false))
		out["export_html"] = c.ExportHTML(consolepkg.WithExportHTMLInlineStyles(false), consolepkg.WithExportHTMLClear(false))
		out["export_svg"] = c.ExportSVG(consolepkg.WithExportSVGTitle("Test"), consolepkg.WithExportSVGClear(false))
	}, consolepkg.WithRecord(true))

	run("console_log", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.LogWith([]any{"hello"}, consolepkg.WithLogStyle("red"))
		c.Log("[bold]world[/bold]")
	}, consolepkg.WithLogTimeFormat("TIME"), consolepkg.WithLogPath(false))

	run("console_rule", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.RuleWith("Hello", consolepkg.WithConsoleRuleStyle("green"))
	})

	// ---- extended scenarios ----
	run("table_expand", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		t := tablepkg.NewTable("A", "B", tablepkg.WithTableBox(box.HEAVY), tablepkg.WithTableExpand(true), tablepkg.WithTableShowLines(true),
			tablepkg.WithTableRowStyles("red", "on blue"), tablepkg.WithTableHeaderStyle("bold"))
		t.AddRow("1", "2")
		t.AddRow("3", "4")
		c.Print(t)
	})

	run("table_width", 50, func(c *consolepkg.Console, b *bytes.Buffer) {
		t := tablepkg.NewTable(tablepkg.WithTableWidth(20), tablepkg.WithTableTitle("T"), tablepkg.WithTableTitleJustify(geometry.JustifyLeft))
		t.AddColumn("Long header", tablepkg.WithColumnJustify(geometry.JustifyCenter), tablepkg.WithColumnOverflow(geometry.OverflowEllipsis), tablepkg.WithColumnMaxWidth(8))
		t.AddColumn("N", tablepkg.WithColumnJustify(geometry.JustifyRight))
		t.AddRow("a very long value here", "12")
		c.Print(t)
	})

	run("panel_expand", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(panel.NewPanel("Body text that wraps across the available width", panel.WithPanelTitle("L"),
			panel.WithPanelTitleAlign(geometry.AlignLeft), panel.WithPanelPadding([2]int{1, 2}), panel.WithPanelBorderStyle("red on white")))
	})

	run("panel_fit_align", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(panel.NewPanelFit("hi", panel.WithPanelTitle("R"), panel.WithPanelTitleAlign(geometry.AlignRight),
			panel.WithPanelSubtitle("s"), panel.WithPanelSubtitleAlign(geometry.AlignLeft), panel.WithPanelBorderStyle("blue")))
	})

	run("tree_hideroot", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		tree := treepkg.NewTree("root", treepkg.WithTreeHideRoot(true), treepkg.WithTreeGuideStyle("bold cyan"))
		a := tree.Add("one")
		a.Add("two")
		tree.Add("three")
		c.Print(tree)
	})

	run("rule_left", 30, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(rule.NewRule("Left", rule.WithRuleAlign(geometry.AlignLeft), rule.WithRuleStyle("yellow")))
		c.Print(rule.NewRule("Right", rule.WithRuleAlign(geometry.AlignRight), rule.WithRuleCharacters("=-")))
	})

	run("columns_expand", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(columns.NewColumns([]geometry.RenderableType{"a", "b", "c", "d", "e"},
			columns.WithColumnsExpand(true), columns.WithColumnsEqual(true), columns.WithColumnsPadding([2]int{0, 1}), columns.WithColumnsTitle("Cols")))
	})

	run("align_vertical", 20, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(align.NewAlign("mid", geometry.AlignCenter, align.WithAlignVertical(geometry.VerticalAlignMiddle), align.WithAlignStyle("on green"), align.WithAlignHeight(3)))
	})

	run("padding_indent", 30, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(padding.NewPaddingIndent("indented", 2))
	})

	run("markdown_rich", 60, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(markdown.NewMarkdown("# H1\n\n## H2\n\n1. first\n2. second\n\n---\n\n**bold** _em_ ~~strike~~\n"))
	})

	run("syntax_wrap", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(syntax.NewSyntax("def f(x):\n    return x * 2  # comment\n", "python",
			syntax.WithSyntaxTheme("monokai"), syntax.WithSyntaxLineNumbers(true), syntax.WithSyntaxWordWrap(true), syntax.WithSyntaxIndentGuides(true)))
	})

	run("pretty_expand", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(pretty.NewPretty([]any{1, []any{2, 3}, []any{4, 5}}, pretty.WithPrettyExpandAll(true)))
	})

	run("json_compact", 60, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(json.NewJSON(`{"a":[1,2],"b":{"c":null}}`, json.WithJSONIndent(nil)))
	})

	run("json_indent4", 60, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(json.NewJSON(`{"a":[1,2],"b":{"c":null}}`, json.WithJSONIndent(4)))
	})

	run("filesize_opts", 40, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(filesize.Decimal(1111, filesize.WithFilesizePrecision(2)), filesize.Decimal(30000, filesize.WithFilesizeSeparator("")), filesize.Decimal(-1000))
	})

	run("progress_pulse", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		bar := progress.NewProgressBar(progress.WithProgressBarTotal(nil), progress.WithProgressBarAnimationTime(ptrFloat(0.5)), progress.WithProgressBarWidthValue(30))
		c.PrintWith([]any{bar}, core.WithPrintEnd(""))
	}, consolepkg.WithGetTime(func() float64 { return 0.5 }))

	run("spinner_styled", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Print(spinner.NewSpinner("line", spinner.WithSpinnerText("work"), spinner.WithSpinnerStyle("bold red"), spinner.WithSpinnerSpeed(2.0)))
	}, consolepkg.WithGetTime(func() float64 { return 1.0 }))

	run("log_render_repeat", 60, func(c *consolepkg.Console, b *bytes.Buffer) {
		lr := consolepkg.NewLogRender(consolepkg.WithLogRenderShowTime(true), consolepkg.WithLogRenderShowLevel(false), consolepkg.WithLogRenderShowPath(false), consolepkg.WithLogRenderTimeFormat("%H:%M"))
		t1 := lr.Render(c, []geometry.RenderableType{core.NewText("first")}, consolepkg.WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)))
		c.Print(t1)
		t2 := lr.Render(c, []geometry.RenderableType{core.NewText("second")}, consolepkg.WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)))
		c.Print(t2)
	})

	run("log_render_timefn", 60, func(c *consolepkg.Console, b *bytes.Buffer) {
		lr := consolepkg.NewLogRender(consolepkg.WithLogRenderShowTime(true), consolepkg.WithLogRenderShowLevel(true), consolepkg.WithLogRenderShowPath(true),
			consolepkg.WithLogRenderTimeFormat(func(time.Time) *core.Text { return core.NewText("T") }))
		table := lr.Render(c, []geometry.RenderableType{core.NewText("msg")},
			consolepkg.WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)),
			consolepkg.WithLogRenderCallLevel(core.NewText("WARN", core.WithTextStyle("yellow"))),
			consolepkg.WithLogRenderCallPath("a/b.py"),
			consolepkg.WithLogRenderCallLineNo(7),
		)
		c.Print(table)
	})

	run("console_log_multi", 80, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.Log("a", "b", 42)
		c.LogWith([]any{"[red]x[/red]"}, consolepkg.WithLogStyle("bold"))
	}, consolepkg.WithLogTimeFormat("TIME"), consolepkg.WithLogPath(false))

	run("console_rule_left", 30, func(c *consolepkg.Console, b *bytes.Buffer) {
		c.RuleWith("Hi", consolepkg.WithConsoleRuleAlign(geometry.AlignLeft), consolepkg.WithConsoleRuleCharacters("+="), consolepkg.WithConsoleRuleStyle("bold magenta"))
	})

	return out
}

// TestRenderablesOracleMatchesPython compares the Go output of every scenario
// with the expected output captured from Python rich.
func TestRenderablesOracleMatchesPython(t *testing.T) {
	got := renderablesOracleScenarios()
	if len(got) != len(renderablesOracleExpected) {
		t.Fatalf("scenario count = %d, want %d", len(got), len(renderablesOracleExpected))
	}
	for name, want := range renderablesOracleExpected {
		t.Run(name, func(t *testing.T) {
			gotValue, ok := got[name]
			if !ok {
				t.Fatalf("missing scenario %q", name)
			}
			if gotValue != want {
				t.Fatalf("output differs:\ngot:  %q\nwant: %q", gotValue, want)
			}
		})
	}
}

// TestRenderablesOracleMeasureMatchesPython checks Measurement.Get for strings
// against Python's Console.measure, which parses markup and emoji before
// measuring (ConsoleOptions.markup defaults to true in Python).
func TestRenderablesOracleMeasureMatchesPython(t *testing.T) {
	console, _ := renderablesOracleConsole(80)
	cases := []struct {
		text string
		want core.Measurement
	}{
		{"[bold]foo[/bold]", core.Measurement{Minimum: 3, Maximum: 3}},
		{"hello [red]world[/red]", core.Measurement{Minimum: 5, Maximum: 11}},
		{":smile:", core.Measurement{Minimum: 2, Maximum: 2}},
		{`a\[b]c`, core.Measurement{Minimum: 5, Maximum: 5}},
		{"[bold]long text here[/bold]", core.Measurement{Minimum: 4, Maximum: 14}},
	}
	for _, tc := range cases {
		if got := console.Measure(tc.text, nil); got != tc.want {
			t.Errorf("Measure(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}

	noMarkup, _ := renderablesOracleConsole(80, consolepkg.WithMarkup(false), consolepkg.WithEmoji(false))
	if got := noMarkup.Measure("[bold]foo[/bold]", nil); got != (core.Measurement{Minimum: 16, Maximum: 16}) {
		t.Errorf("Measure with markup disabled = %v, want {16 16}", got)
	}
	if got := noMarkup.Measure(":smile:", nil); got != (core.Measurement{Minimum: 7, Maximum: 7}) {
		t.Errorf("Measure with emoji disabled = %v, want {7 7}", got)
	}
}

var renderablesOracleExpected = map[string]string{
	"align":             "\u001b[1;34m                                 \u001b[0m\u001b[1;34mCentered text\u001b[0m\u001b[1;34m                                  \u001b[0m\n",
	"align_vertical":    "\u001b[42m                    \u001b[0m\n\u001b[42m        \u001b[0m\u001b[42mmid\u001b[0m\u001b[42m         \u001b[0m\n\u001b[42m                    \u001b[0m\n",
	"columns":           "one                             two                           \nthree                           four                          \nfive                            six                           \n",
	"columns_expand":    "\u001b[3m                  Cols                  \u001b[0m\na        b        c        d        e   \n",
	"console_log":       "\u001b[2;36mTIME\u001b[0m\u001b[2;36m \u001b[0m\u001b[31mhello                                                                      \u001b[0m\n\u001b[2;36m    \u001b[0m\u001b[2;36m \u001b[0m\u001b[1mworld\u001b[0m                                                                      \n",
	"console_log_multi": "\u001b[2;36mTIME\u001b[0m\u001b[2;36m \u001b[0ma b 42                                                                     \n\u001b[2;36m    \u001b[0m\u001b[2;36m \u001b[0m\u001b[1;31mx\u001b[0m\u001b[1m                                                                          \u001b[0m\n",
	"console_rule":      "\u001b[32m──────────────────────────────────── \u001b[0mHello\u001b[32m ─────────────────────────────────────\u001b[0m\n",
	"console_rule_left": "Hi \u001b[1;35m+=+=+=+=+=+=+=+=+=+=+=+=+=+\u001b[0m\n",
	"export":            "\u001b[1;31mHello\u001b[0m \u001b[32mWorld\u001b[0m\n",
	"export_html":       "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"UTF-8\">\n<style>\n.r1 {color: #800000; text-decoration-color: #800000; font-weight: bold}\n.r2 {color: #008000; text-decoration-color: #008000}\nbody {\n    color: #000000;\n    background-color: #ffffff;\n}\n</style>\n</head>\n<body>\n    <pre style=\"font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace\"><code style=\"font-family:inherit\"><span class=\"r1\">Hello</span> <span class=\"r2\">World</span>\n</code></pre>\n</body>\n</html>\n",
	"export_svg":        "<svg class=\"rich-terminal\" viewBox=\"0 0 994 74.4\" xmlns=\"http://www.w3.org/2000/svg\">\n    <!-- Generated with Rich https://www.textualize.io -->\n    <style>\n\n    @font-face {\n        font-family: \"Fira Code\";\n        src: local(\"FiraCode-Regular\"),\n                url(\"https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Regular.woff2\") format(\"woff2\"),\n                url(\"https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Regular.woff\") format(\"woff\");\n        font-style: normal;\n        font-weight: 400;\n    }\n    @font-face {\n        font-family: \"Fira Code\";\n        src: local(\"FiraCode-Bold\"),\n                url(\"https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Bold.woff2\") format(\"woff2\"),\n                url(\"https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Bold.woff\") format(\"woff\");\n        font-style: bold;\n        font-weight: 700;\n    }\n\n    .terminal-956121282-matrix {\n        font-family: Fira Code, monospace;\n        font-size: 20px;\n        line-height: 24.4px;\n        font-variant-east-asian: full-width;\n    }\n\n    .terminal-956121282-title {\n        font-size: 18px;\n        font-weight: bold;\n        font-family: arial;\n    }\n\n    .terminal-956121282-r1 { fill: #cc555a;font-weight: bold }\n.terminal-956121282-r2 { fill: #c5c8c6 }\n.terminal-956121282-r3 { fill: #98a84b }\n    </style>\n\n    <defs>\n    <clipPath id=\"terminal-956121282-clip-terminal\">\n      <rect x=\"0\" y=\"0\" width=\"975.0\" height=\"23.4\" />\n    </clipPath>\n    \n    </defs>\n\n    <rect fill=\"#292929\" stroke=\"rgba(255,255,255,0.35)\" stroke-width=\"1\" x=\"1\" y=\"1\" width=\"992\" height=\"72.4\" rx=\"8\"/><text class=\"terminal-956121282-title\" fill=\"#c5c8c6\" text-anchor=\"middle\" x=\"496\" y=\"27\">Test</text>\n            <g transform=\"translate(26,22)\">\n            <circle cx=\"0\" cy=\"0\" r=\"7\" fill=\"#ff5f57\"/>\n            <circle cx=\"22\" cy=\"0\" r=\"7\" fill=\"#febc2e\"/>\n            <circle cx=\"44\" cy=\"0\" r=\"7\" fill=\"#28c840\"/>\n            </g>\n        \n    <g transform=\"translate(9, 41)\" clip-path=\"url(#terminal-956121282-clip-terminal)\">\n    \n    <g class=\"terminal-956121282-matrix\">\n    <text class=\"terminal-956121282-r1\" x=\"0\" y=\"20\" textLength=\"61\" clip-path=\"url(#terminal-956121282-line-0)\">Hello</text><text class=\"terminal-956121282-r3\" x=\"73.2\" y=\"20\" textLength=\"61\" clip-path=\"url(#terminal-956121282-line-0)\">World</text><text class=\"terminal-956121282-r2\" x=\"976\" y=\"20\" textLength=\"12.2\" clip-path=\"url(#terminal-956121282-line-0)\">\n</text>\n    </g>\n    </g>\n</svg>\n",
	"export_text":       "Hello World\n",
	"filesize":          "1.2 MB 1.0 kB 999 bytes\n",
	"filesize_opts":     "1.11 kB 30.0kB -1,000 bytes\n",
	"json":              "\u001b[1m{\u001b[0m\n  \u001b[1;34m\"name\"\u001b[0m: \u001b[32m\"rich\"\u001b[0m,\n  \u001b[1;34m\"count\"\u001b[0m: \u001b[1;36m3\u001b[0m,\n  \u001b[1;34m\"ok\"\u001b[0m: \u001b[3;92mtrue\u001b[0m,\n  \u001b[1;34m\"items\"\u001b[0m: \u001b[1m[\u001b[0m\n    \u001b[1;36m1\u001b[0m,\n    \u001b[1;36m2\u001b[0m\n  \u001b[1m]\u001b[0m\n\u001b[1m}\u001b[0m\n",
	"json_compact":      "\u001b[1m{\u001b[0m\u001b[1;34m\"a\"\u001b[0m: \u001b[1m[\u001b[0m\u001b[1;36m1\u001b[0m, \u001b[1;36m2\u001b[0m\u001b[1m]\u001b[0m, \u001b[1;34m\"b\"\u001b[0m: \u001b[1m{\u001b[0m\u001b[1;34m\"c\"\u001b[0m: \u001b[3;35mnull\u001b[0m\u001b[1m}\u001b[0m\u001b[1m}\u001b[0m\n",
	"json_indent4":      "\u001b[1m{\u001b[0m\n    \u001b[1;34m\"a\"\u001b[0m: \u001b[1m[\u001b[0m\n        \u001b[1;36m1\u001b[0m,\n        \u001b[1;36m2\u001b[0m\n    \u001b[1m]\u001b[0m,\n    \u001b[1;34m\"b\"\u001b[0m: \u001b[1m{\u001b[0m\n        \u001b[1;34m\"c\"\u001b[0m: \u001b[3;35mnull\u001b[0m\n    \u001b[1m}\u001b[0m\n\u001b[1m}\u001b[0m\n",
	"layout":            "\u001b[1m╭──────────────────────────────────────────────────────────────────────────────╮\u001b[0m\n\u001b[1m│\u001b[0m\u001b[1m \u001b[0m\u001b[1mHeader\u001b[0m\u001b[1m                                                                      \u001b[0m\u001b[1m \u001b[0m\u001b[1m│\u001b[0m\n\u001b[1m╰──────────────────────────────────────────────────────────────────────────────╯\u001b[0m\nLeft                      Right                                                 \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \n                                                                                \nFooter                                                                          \n",
	"log_render":        "\u001b[2;36mTIME\u001b[0m\u001b[2;36m \u001b[0m\u001b[1;32mINFO    \u001b[0m hello                                                    \u001b[2mfoo.py:42\u001b[0m\n\u001b[2;36m     \u001b[0m         world                                                    \u001b[2m         \u001b[0m\n",
	"log_render_repeat": "\u001b[2;36m03:04\u001b[0m\u001b[2;36m \u001b[0mfirst                                                 \n\u001b[2;36m     \u001b[0m\u001b[2;36m \u001b[0msecond                                                \n",
	"log_render_timefn": "\u001b[2;36mT\u001b[0m\u001b[2;36m \u001b[0m\u001b[33mWARN    \u001b[0m msg                                      \u001b[2ma/b.py:7\u001b[0m\n",
	"markdown":          "                                     \u001b[1;4mTitle\u001b[0m                                      \n\nSome \u001b[1mbold\u001b[0m and \u001b[3mitalic\u001b[0m text with \u001b[1;36;40mcode\u001b[0m.                                            \n\n\u001b[1m • \u001b[0mitem one                                                                     \n\u001b[1m • \u001b[0mitem two                                                                     \n\n\u001b[35m▌ \u001b[0m\u001b[35mquote\u001b[0m\u001b[35m                                                                       \u001b[0m\n\n\u001b[48;2;39;40;34m                                                                                \u001b[0m\n\u001b[48;2;39;40;34m \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34mx\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;255;70;137;48;2;39;40;34m=\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;174;129;255;48;2;39;40;34m1\u001b[0m\u001b[48;2;39;40;34m                                                                         \u001b[0m\u001b[48;2;39;40;34m \u001b[0m\n\u001b[48;2;39;40;34m                                                                                \u001b[0m\n",
	"markdown_rich":     "                             \u001b[1;4mH1\u001b[0m                             \n\n\u001b[4;35mH2\u001b[0m                                                          \n\n\u001b[36m 1 \u001b[0mfirst                                                    \n\u001b[36m 2 \u001b[0msecond                                                   \n\n\u001b[2m------------------------------------------------------------\u001b[0m\n\n\u001b[1mbold\u001b[0m \u001b[3mem\u001b[0m \u001b[9mstrike\u001b[0m                                              \n",
	"padding":           "\u001b[41m                                                                                \u001b[0m\n\u001b[41m  \u001b[0m\u001b[41mPadded\u001b[0m\u001b[41m                                                                      \u001b[0m\u001b[41m  \u001b[0m\n\u001b[41m                                                                                \u001b[0m\n",
	"padding_indent":    "  indented\n",
	"panel":             "\u001b[32m╭─\u001b[0m\u001b[32m─\u001b[0m\u001b[32m Greeting \u001b[0m\u001b[32m──\u001b[0m\u001b[32m─╮\u001b[0m\n\u001b[32m│\u001b[0m Hello, \u001b[1mWorld\u001b[0m! \u001b[32m│\u001b[0m\n\u001b[32m╰─\u001b[0m\u001b[32m────\u001b[0m\u001b[32m sub \u001b[0m\u001b[32m────\u001b[0m\u001b[32m─╯\u001b[0m\n",
	"panel_expand":      "\u001b[31;47m╭─\u001b[0m\u001b[31;47m L \u001b[0m\u001b[31;47m─────────────────────────────────\u001b[0m\u001b[31;47m─╮\u001b[0m\n\u001b[31;47m│\u001b[0m                                      \u001b[31;47m│\u001b[0m\n\u001b[31;47m│\u001b[0m  Body text that wraps across the     \u001b[31;47m│\u001b[0m\n\u001b[31;47m│\u001b[0m  available width                     \u001b[31;47m│\u001b[0m\n\u001b[31;47m│\u001b[0m                                      \u001b[31;47m│\u001b[0m\n\u001b[31;47m╰──────────────────────────────────────╯\u001b[0m\n",
	"panel_fit_align":   "\u001b[34m╭─\u001b[0m\u001b[34m R \u001b[0m\u001b[34m─╮\u001b[0m\n\u001b[34m│\u001b[0m hi  \u001b[34m│\u001b[0m\n\u001b[34m╰─\u001b[0m\u001b[34m s \u001b[0m\u001b[34m─╯\u001b[0m\n",
	"pretty":            "\u001b[1m[\u001b[0m\u001b[1;36m1\u001b[0m, \u001b[1;36m2\u001b[0m, \u001b[32m'three'\u001b[0m, \u001b[1m[\u001b[0m\u001b[1;36m4\u001b[0m, \u001b[1;36m5\u001b[0m\u001b[1m]\u001b[0m, \u001b[1m{\u001b[0m\u001b[32m'only'\u001b[0m: \u001b[3;92mTrue\u001b[0m\u001b[1m}\u001b[0m\u001b[1m]\u001b[0m\n",
	"pretty_expand":     "\u001b[1m[\u001b[0m\n    \u001b[1;36m1\u001b[0m,\n    \u001b[1m[\u001b[0m\n        \u001b[1;36m2\u001b[0m,\n        \u001b[1;36m3\u001b[0m\n    \u001b[1m]\u001b[0m,\n    \u001b[1m[\u001b[0m\n        \u001b[1;36m4\u001b[0m,\n        \u001b[1;36m5\u001b[0m\n    \u001b[1m]\u001b[0m\n\u001b[1m]\u001b[0m\n",
	"progress_bar":      "\u001b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━\u001b[0m\u001b[38;5;237m╺\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━\u001b[0m",
	"progress_pulse":    "\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\u001b[38;2;153;48;86m━\u001b[0m\u001b[38;2;123;51;77m━\u001b[0m\u001b[38;2;97;53;69m━\u001b[0m\u001b[38;2;76;56;63m━\u001b[0m\u001b[38;2;62;57;59m━\u001b[0m\u001b[38;2;58;58;58m━\u001b[0m\u001b[38;2;62;57;59m━\u001b[0m\u001b[38;2;76;56;63m━\u001b[0m\u001b[38;2;97;53;69m━\u001b[0m\u001b[38;2;123;51;77m━\u001b[0m\u001b[38;2;153;48;86m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;249;38;114m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\u001b[38;2;153;48;86m━\u001b[0m\u001b[38;2;123;51;77m━\u001b[0m\u001b[38;2;97;53;69m━\u001b[0m\u001b[38;2;76;56;63m━\u001b[0m\u001b[38;2;62;57;59m━\u001b[0m\u001b[38;2;58;58;58m━\u001b[0m\u001b[38;2;62;57;59m━\u001b[0m\u001b[38;2;76;56;63m━\u001b[0m",
	"rule":              "\u001b[31m─────────────────────────────────── \u001b[0mSection\u001b[31m ────────────────────────────────────\u001b[0m\n",
	"rule_left":         "Left \u001b[33m─────────────────────────\u001b[0m\n\u001b[92m=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-\u001b[0m\n",
	"spinner":           "⠋ Loading\n",
	"spinner_styled":    "\u001b[1;31m-\u001b[0m work\n",
	"syntax":            "\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m1 \u001b[0m\u001b[38;2;102;217;239;48;2;39;40;34mdef\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;166;226;46;48;2;39;40;34madd\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m(\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34ma\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m,\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34mb\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m)\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m:\u001b[0m\u001b[48;2;39;40;34m                                                              \u001b[0m\n\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m2 \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m    \u001b[0m\u001b[38;2;102;217;239;48;2;39;40;34mreturn\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34ma\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;255;70;137;48;2;39;40;34m+\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34mb\u001b[0m\u001b[48;2;39;40;34m                                                            \u001b[0m\n\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m3 \u001b[0m\u001b[48;2;39;40;34m                                                                            \u001b[0m\n",
	"syntax_wrap":       "\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m1 \u001b[0m\u001b[38;2;102;217;239;48;2;39;40;34mdef\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;166;226;46;48;2;39;40;34mf\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m(\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34mx\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m)\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m:\u001b[0m\u001b[48;2;39;40;34m                           \u001b[0m\n\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m2 \u001b[0m\u001b[2;38;2;149;144;119;48;2;39;40;34m│   \u001b[0m\u001b[38;2;102;217;239;48;2;39;40;34mreturn\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34mx\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;255;70;137;48;2;39;40;34m*\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m \u001b[0m\u001b[38;2;174;129;255;48;2;39;40;34m2\u001b[0m\u001b[38;2;248;248;242;48;2;39;40;34m  \u001b[0m\u001b[38;2;149;144;119;48;2;39;40;34m# comment\u001b[0m\u001b[48;2;39;40;34m         \u001b[0m\n\u001b[1;38;2;227;227;221;48;2;39;40;34m  \u001b[0m\u001b[38;2;101;102;96;48;2;39;40;34m3 \u001b[0m\u001b[48;2;39;40;34m                                    \u001b[0m\n",
	"table":             "\u001b[1;35m     Stars     \u001b[0m\n\u001b[34m╭───────┬─────╮\u001b[0m\n\u001b[34m│\u001b[0m\u001b[1m \u001b[0m\u001b[1mName \u001b[0m\u001b[1m \u001b[0m\u001b[34m│\u001b[0m\u001b[1m \u001b[0m\u001b[1mAge\u001b[0m\u001b[1m \u001b[0m\u001b[34m│\u001b[0m\n\u001b[34m├───────┼─────┤\u001b[0m\n\u001b[34m│\u001b[0m\u001b[36m \u001b[0m\u001b[36mAlice\u001b[0m\u001b[36m \u001b[0m\u001b[34m│\u001b[0m\u001b[32m \u001b[0m\u001b[32m 30\u001b[0m\u001b[32m \u001b[0m\u001b[34m│\u001b[0m\n\u001b[34m│\u001b[0m\u001b[36m \u001b[0m\u001b[36mBob  \u001b[0m\u001b[36m \u001b[0m\u001b[34m│\u001b[0m\u001b[32m \u001b[0m\u001b[32m  7\u001b[0m\u001b[32m \u001b[0m\u001b[34m│\u001b[0m\n\u001b[34m╰───────┴─────╯\u001b[0m\n\u001b[2;3m    A table    \u001b[0m\n",
	"table_expand":      "┏━━━━━━━━━━━━━━━━━━━┳━━━━━━━━━━━━━━━━━━┓\n┃\u001b[1m \u001b[0m\u001b[1mA                \u001b[0m\u001b[1m \u001b[0m┃\u001b[1m \u001b[0m\u001b[1mB               \u001b[0m\u001b[1m \u001b[0m┃\n┣━━━━━━━━━━━━━━━━━━━╋━━━━━━━━━━━━━━━━━━┫\n┃\u001b[31m \u001b[0m\u001b[31m1                \u001b[0m\u001b[31m \u001b[0m┃\u001b[31m \u001b[0m\u001b[31m2               \u001b[0m\u001b[31m \u001b[0m┃\n┣━━━━━━━━━━━━━━━━━━━╋━━━━━━━━━━━━━━━━━━┫\n┃\u001b[44m \u001b[0m\u001b[44m3                \u001b[0m\u001b[44m \u001b[0m┃\u001b[44m \u001b[0m\u001b[44m4               \u001b[0m\u001b[44m \u001b[0m┃\n┗━━━━━━━━━━━━━━━━━━━┻━━━━━━━━━━━━━━━━━━┛\n",
	"table_width":       "\u001b[3mT                   \u001b[0m\n┏━━━━━━━━━━━━━┳━━━━┓\n┃\u001b[1m \u001b[0m\u001b[1mLong header\u001b[0m\u001b[1m \u001b[0m┃\u001b[1m \u001b[0m\u001b[1m N\u001b[0m\u001b[1m \u001b[0m┃\n┡━━━━━━━━━━━━━╇━━━━┩\n│ a very long │ 12 │\n│ value here  │    │\n└─────────────┴────┘\n",
	"tree":              "\u001b[1mroot\u001b[0m\n├── branch A\n│   ├── leaf 1\n│   └── leaf 2\n└── \u001b[2mbranch B\u001b[0m\n    └── \u001b[2mleaf 3\u001b[0m\n",
	"tree_hideroot":     "one\n\u001b[36m┗━━ \u001b[0mtwo\nthree\n",
}
