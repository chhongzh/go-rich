package rich

// Oracle tests comparing Go output with Python rich (ref/rich).
//
// Every expected value in renderablesOracleExpected was captured by running the
// equivalent scenario with Python rich (ref/rich) configured like
// renderablesOracleConsole:
//
//	Console(file=io.StringIO(), force_terminal=True, color_system="truecolor",
//	        width=..., legacy_windows=False, _environ={}, highlight=False)
//
// The Python generator lives in the workflow scratch directory; the scenarios
// below mirror it one-to-one. Time-dependent renderables use a fixed clock.

import (
	"bytes"
	"testing"
	"time"
)

func renderablesOracleConsole(width int, opts ...ConsoleOption) (*Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []ConsoleOption{
		WithFile(buffer),
		WithForceTerminal(true),
		WithColorSystem("truecolor"),
		WithWidth(width),
		WithLegacyWindows(false),
		WithEnviron(map[string]string{}),
		WithHighlight(false),
	}
	return NewConsole(append(base, opts...)...), buffer
}

// renderablesOracleScenarios renders each scenario with the Go port and
// returns the captured output keyed by scenario name.
func renderablesOracleScenarios() map[string]string {
	out := map[string]string{}
	run := func(name string, width int, fn func(c *Console, b *bytes.Buffer), opts ...ConsoleOption) {
		c, b := renderablesOracleConsole(width, opts...)
		fn(c, b)
		out[name] = b.String()
	}

	// ---- core renderables ----
	run("table", 80, func(c *Console, b *bytes.Buffer) {
		t := NewTable(WithTableTitle("Stars"), WithTableCaption("A table"), WithTableBox(ROUNDED),
			WithTableTitleStyle("bold magenta"), WithTableBorderStyle("blue"))
		t.AddColumn("Name", WithColumnStyle("cyan"), WithColumnNoWrap(true))
		t.AddColumn("Age", WithColumnJustify(JustifyRight), WithColumnStyle("green"))
		t.AddRow("Alice", "30")
		t.AddRow("Bob", "7")
		c.Print(t)
	})

	run("panel", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPanel("Hello, [bold]World[/bold]!", WithPanelTitle("Greeting"), WithPanelSubtitle("sub"),
			WithPanelBorderStyle("green"), WithPanelExpand(false)))
	})

	run("tree", 80, func(c *Console, b *bytes.Buffer) {
		tree := NewTree("[bold]root[/bold]")
		a := tree.Add("branch A")
		a.Add("leaf 1")
		a.Add("leaf 2")
		bb := tree.Add("branch B", WithTreeStyle("dim"))
		bb.Add("leaf 3")
		c.Print(tree)
	})

	run("rule", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewRule("Section", WithRuleStyle("red"), WithRuleAlign(AlignCenter)))
	})

	run("columns", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewColumns([]RenderableType{"one", "two", "three", "four", "five", "six"},
			WithColumnsWidth(30), WithColumnsPadding([2]int{0, 2})))
	})

	run("align", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewAlign("Centered text", AlignCenter, WithAlignStyle("bold blue")))
	})

	run("padding", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPadding("Padded", [2]int{1, 2}, WithPaddingStyle("on red")))
	})

	// ---- data renderables ----
	run("markdown", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewMarkdown("# Title\n\nSome **bold** and *italic* text with `code`.\n\n- item one\n- item two\n\n> quote\n\n```python\nx = 1\n```"))
	})

	run("syntax", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewSyntax("def add(a, b):\n    return a + b\n", "python", WithSyntaxTheme("monokai"), WithSyntaxLineNumbers(true)))
	})

	run("pretty", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPretty([]any{1, 2, "three", []any{4, 5}, map[string]any{"only": true}}))
	})

	run("json", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewJSON(`{"name": "rich", "count": 3, "ok": true, "items": [1, 2]}`))
	})

	run("filesize", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(Decimal(1234567), Decimal(1000), Decimal(999))
	})

	// ---- progress / spinner ----
	run("progress_bar", 80, func(c *Console, b *bytes.Buffer) {
		c.PrintWith([]any{NewProgressBar(WithProgressBarTotalValue(100), WithProgressBarCompleted(45), WithProgressBarWidthValue(40))}, WithPrintEnd(""))
	})

	run("spinner", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewSpinner("dots", WithSpinnerText("Loading")))
	}, WithGetTime(func() float64 { return 0 }))

	// ---- layout / log ----
	run("layout", 80, func(c *Console, b *bytes.Buffer) {
		layout := NewLayout(nil)
		layout.SplitColumn(
			NewLayout(nil, WithLayoutName("header"), WithLayoutSize(3)),
			NewLayout(nil, WithLayoutName("main")),
			NewLayout(nil, WithLayoutName("footer"), WithLayoutSize(1)),
		)
		layout.GetItem("main").SplitRow(
			NewLayout(nil, WithLayoutName("left"), WithLayoutRatio(1)),
			NewLayout(nil, WithLayoutName("right"), WithLayoutRatio(2)),
		)
		layout.GetItem("header").Update(NewPanel("Header", WithPanelStyle("bold")))
		layout.GetItem("left").Update("Left")
		layout.GetItem("right").Update("Right")
		layout.GetItem("footer").Update("Footer")
		c.Print(layout)
	})

	run("log_render", 80, func(c *Console, b *bytes.Buffer) {
		lr := NewLogRender(WithLogRenderShowTime(true), WithLogRenderShowLevel(true), WithLogRenderShowPath(true), WithLogRenderTimeFormat("TIME"))
		table := lr.Render(c, []RenderableType{NewText("hello"), NewText("world")},
			WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)),
			WithLogRenderCallLevel(NewText("INFO", WithTextStyle("bold green"))),
			WithLogRenderCallPath("foo.py"),
			WithLogRenderCallLineNo(42),
		)
		c.Print(table)
	})

	// ---- export / logging / rule ----
	run("export", 80, func(c *Console, b *bytes.Buffer) {
		c.Print("[bold red]Hello[/] [green]World[/]")
		out["export_text"] = c.ExportText(WithExportTextClear(false))
		out["export_html"] = c.ExportHTML(WithExportHTMLInlineStyles(false), WithExportHTMLClear(false))
		out["export_svg"] = c.ExportSVG(WithExportSVGTitle("Test"), WithExportSVGClear(false))
	}, WithRecord(true))

	run("console_log", 80, func(c *Console, b *bytes.Buffer) {
		c.LogWith([]any{"hello"}, WithLogStyle("red"))
		c.Log("[bold]world[/bold]")
	}, WithLogTimeFormat("TIME"), WithLogPath(false))

	run("console_rule", 80, func(c *Console, b *bytes.Buffer) {
		c.RuleWith("Hello", WithConsoleRuleStyle("green"))
	})

	// ---- extended scenarios ----
	run("table_expand", 40, func(c *Console, b *bytes.Buffer) {
		t := NewTable("A", "B", WithTableBox(HEAVY), WithTableExpand(true), WithTableShowLines(true),
			WithTableRowStyles("red", "on blue"), WithTableHeaderStyle("bold"))
		t.AddRow("1", "2")
		t.AddRow("3", "4")
		c.Print(t)
	})

	run("table_width", 50, func(c *Console, b *bytes.Buffer) {
		t := NewTable(WithTableWidth(20), WithTableTitle("T"), WithTableTitleJustify(JustifyLeft))
		t.AddColumn("Long header", WithColumnJustify(JustifyCenter), WithColumnOverflow(OverflowEllipsis), WithColumnMaxWidth(8))
		t.AddColumn("N", WithColumnJustify(JustifyRight))
		t.AddRow("a very long value here", "12")
		c.Print(t)
	})

	run("panel_expand", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPanel("Body text that wraps across the available width", WithPanelTitle("L"),
			WithPanelTitleAlign(AlignLeft), WithPanelPadding([2]int{1, 2}), WithPanelBorderStyle("red on white")))
	})

	run("panel_fit_align", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPanelFit("hi", WithPanelTitle("R"), WithPanelTitleAlign(AlignRight),
			WithPanelSubtitle("s"), WithPanelSubtitleAlign(AlignLeft), WithPanelBorderStyle("blue")))
	})

	run("tree_hideroot", 40, func(c *Console, b *bytes.Buffer) {
		tree := NewTree("root", WithTreeHideRoot(true), WithTreeGuideStyle("bold cyan"))
		a := tree.Add("one")
		a.Add("two")
		tree.Add("three")
		c.Print(tree)
	})

	run("rule_left", 30, func(c *Console, b *bytes.Buffer) {
		c.Print(NewRule("Left", WithRuleAlign(AlignLeft), WithRuleStyle("yellow")))
		c.Print(NewRule("Right", WithRuleAlign(AlignRight), WithRuleCharacters("=-")))
	})

	run("columns_expand", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(NewColumns([]RenderableType{"a", "b", "c", "d", "e"},
			WithColumnsExpand(true), WithColumnsEqual(true), WithColumnsPadding([2]int{0, 1}), WithColumnsTitle("Cols")))
	})

	run("align_vertical", 20, func(c *Console, b *bytes.Buffer) {
		c.Print(NewAlign("mid", AlignCenter, WithAlignVertical(VerticalAlignMiddle), WithAlignStyle("on green"), WithAlignHeight(3)))
	})

	run("padding_indent", 30, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPaddingIndent("indented", 2))
	})

	run("markdown_rich", 60, func(c *Console, b *bytes.Buffer) {
		c.Print(NewMarkdown("# H1\n\n## H2\n\n1. first\n2. second\n\n---\n\n**bold** _em_ ~~strike~~\n"))
	})

	run("syntax_wrap", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(NewSyntax("def f(x):\n    return x * 2  # comment\n", "python",
			WithSyntaxTheme("monokai"), WithSyntaxLineNumbers(true), WithSyntaxWordWrap(true), WithSyntaxIndentGuides(true)))
	})

	run("pretty_expand", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(NewPretty([]any{1, []any{2, 3}, []any{4, 5}}, WithPrettyExpandAll(true)))
	})

	run("json_compact", 60, func(c *Console, b *bytes.Buffer) {
		c.Print(NewJSON(`{"a":[1,2],"b":{"c":null}}`, WithJSONIndent(nil)))
	})

	run("json_indent4", 60, func(c *Console, b *bytes.Buffer) {
		c.Print(NewJSON(`{"a":[1,2],"b":{"c":null}}`, WithJSONIndent(4)))
	})

	run("filesize_opts", 40, func(c *Console, b *bytes.Buffer) {
		c.Print(Decimal(1111, WithFilesizePrecision(2)), Decimal(30000, WithFilesizeSeparator("")), Decimal(-1000))
	})

	run("progress_pulse", 80, func(c *Console, b *bytes.Buffer) {
		bar := NewProgressBar(WithProgressBarTotal(nil), WithProgressBarAnimationTime(ptrFloat(0.5)), WithProgressBarWidthValue(30))
		c.PrintWith([]any{bar}, WithPrintEnd(""))
	}, WithGetTime(func() float64 { return 0.5 }))

	run("spinner_styled", 80, func(c *Console, b *bytes.Buffer) {
		c.Print(NewSpinner("line", WithSpinnerText("work"), WithSpinnerStyle("bold red"), WithSpinnerSpeed(2.0)))
	}, WithGetTime(func() float64 { return 1.0 }))

	run("log_render_repeat", 60, func(c *Console, b *bytes.Buffer) {
		lr := NewLogRender(WithLogRenderShowTime(true), WithLogRenderShowLevel(false), WithLogRenderShowPath(false), WithLogRenderTimeFormat("%H:%M"))
		t1 := lr.Render(c, []RenderableType{NewText("first")}, WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)))
		c.Print(t1)
		t2 := lr.Render(c, []RenderableType{NewText("second")}, WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)))
		c.Print(t2)
	})

	run("log_render_timefn", 60, func(c *Console, b *bytes.Buffer) {
		lr := NewLogRender(WithLogRenderShowTime(true), WithLogRenderShowLevel(true), WithLogRenderShowPath(true),
			WithLogRenderTimeFormat(func(time.Time) *Text { return NewText("T") }))
		table := lr.Render(c, []RenderableType{NewText("msg")},
			WithLogRenderCallTime(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)),
			WithLogRenderCallLevel(NewText("WARN", WithTextStyle("yellow"))),
			WithLogRenderCallPath("a/b.py"),
			WithLogRenderCallLineNo(7),
		)
		c.Print(table)
	})

	run("console_log_multi", 80, func(c *Console, b *bytes.Buffer) {
		c.Log("a", "b", 42)
		c.LogWith([]any{"[red]x[/red]"}, WithLogStyle("bold"))
	}, WithLogTimeFormat("TIME"), WithLogPath(false))

	run("console_rule_left", 30, func(c *Console, b *bytes.Buffer) {
		c.RuleWith("Hi", WithConsoleRuleAlign(AlignLeft), WithConsoleRuleCharacters("+="), WithConsoleRuleStyle("bold magenta"))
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
		want Measurement
	}{
		{"[bold]foo[/bold]", Measurement{3, 3}},
		{"hello [red]world[/red]", Measurement{5, 11}},
		{":smile:", Measurement{2, 2}},
		{`a\[b]c`, Measurement{5, 5}},
		{"[bold]long text here[/bold]", Measurement{4, 14}},
	}
	for _, tc := range cases {
		if got := console.Measure(tc.text, nil); got != tc.want {
			t.Errorf("Measure(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}

	noMarkup, _ := renderablesOracleConsole(80, WithMarkup(false), WithEmoji(false))
	if got := noMarkup.Measure("[bold]foo[/bold]", nil); got != (Measurement{16, 16}) {
		t.Errorf("Measure with markup disabled = %v, want {16 16}", got)
	}
	if got := noMarkup.Measure(":smile:", nil); got != (Measurement{7, 7}) {
		t.Errorf("Measure with emoji disabled = %v, want {7 7}", got)
	}
}

// Code generated from the Python rich oracle (ref/rich). DO NOT EDIT MANUALLY.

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
