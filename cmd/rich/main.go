package main

import (
	"bytes"
	"fmt"
	"math"
	"time"

	"github.com/chhongzh/go-rich/box"
	colorpkg "github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/markdown"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/pretty"
	stylepkg "github.com/chhongzh/go-rich/style"
	"github.com/chhongzh/go-rich/syntax"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// ColorBox renders a horizontal colour gradient demonstration. It mirrors
// rich.__main__.ColorBox.
type ColorBox struct{}

// Render implements Renderable.
func (ColorBox) Render(_ core.Console, options geometry.ConsoleOptions) []core.Segment {
	segments := make([]core.Segment, 0, options.MaxWidth*5+5)
	for y := 0; y < 5; y++ {
		for x := 0; x < options.MaxWidth; x++ {
			h := float64(x) / float64(options.MaxWidth)
			l := 0.1 + (float64(y)/5.0)*0.7
			r1, g1, b1 := hlsToRGB(h, l, 1.0)
			r2, g2, b2 := hlsToRGB(h, l+0.7/10.0, 1.0)
			bgcolor := colorpkg.ColorFromRGB(r1*255, g1*255, b1*255)
			color := colorpkg.ColorFromRGB(r2*255, g2*255, b2*255)
			style := stylepkg.NewStyle(stylepkg.WithColor(color), stylepkg.WithBgcolor(bgcolor))
			segments = append(segments, core.Segment{Text: "▄", Style: &style})
		}
		segments = append(segments, core.SegmentLine())
	}
	return segments
}

// Measure implements Measurable.
func (ColorBox) Measure(_ core.Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 1, Maximum: options.MaxWidth}
}

// hlsToRGB converts an HLS colour (all components in [0, 1]) to RGB, mirroring
// Python's colorsys.hls_to_rgb.
func hlsToRGB(h, l, s float64) (float64, float64, float64) {
	if s == 0.0 {
		return l, l, l
	}
	var m2 float64
	if l <= 0.5 {
		m2 = l * (1.0 + s)
	} else {
		m2 = l + s - (l * s)
	}
	m1 := 2.0*l - m2
	return hlsV(m1, m2, h+1.0/3.0), hlsV(m1, m2, h), hlsV(m1, m2, h-1.0/3.0)
}

// hlsV is Python's colorsys._v helper.
func hlsV(m1, m2, hue float64) float64 {
	hue = math.Mod(hue, 1.0)
	if hue < 0 {
		hue += 1.0
	}
	switch {
	case hue < 1.0/6.0:
		return m1 + (m2-m1)*hue*6.0
	case hue < 0.5:
		return m2
	case hue < 2.0/3.0:
		return m1 + (m2-m1)*(2.0/3.0-hue)*6.0
	default:
		return m1
	}
}

// MakeTestCard returns a renderable that demonstrates a number of rich
// features. It mirrors rich.__main__.make_test_card.
func MakeTestCard() *tablepkg.Table {
	table := tablepkg.NewTableGrid(tablepkg.WithTablePadding(1), tablepkg.WithTablePadEdge(true))
	table.Title = "Rich features"
	table.AddColumn("Feature", tablepkg.WithColumnNoWrap(true), tablepkg.WithColumnJustify(geometry.JustifyCenter), tablepkg.WithColumnStyle("bold red"))
	table.AddColumn("Demonstration")

	colorTable := tablepkg.NewTable(
		tablepkg.WithTableNoBox(),
		tablepkg.WithTableExpand(false),
		tablepkg.WithTableShowHeader(false),
		tablepkg.WithTableShowEdge(false),
		tablepkg.WithTablePadEdge(false),
	)
	colorTable.AddRow(
		"✓ [bold green]4-bit color[/]\n"+
			"✓ [bold blue]8-bit color[/]\n"+
			"✓ [bold magenta]Truecolor (16.7 million)[/]\n"+
			"✓ [bold yellow]Dumb terminals[/]\n"+
			"✓ [bold cyan]Automatic color conversion",
		ColorBox{},
	)
	table.AddRow("Colors", colorTable)

	table.AddRow(
		"Styles",
		"All ansi styles: [bold]bold[/], [dim]dim[/], [italic]italic[/italic], [underline]underline[/], [strike]strikethrough[/], [reverse]reverse[/], and even [blink]blink[/].",
	)

	lorem := "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Quisque in metus sed sapien ultricies pretium a at justo. Maecenas luctus velit et auctor maximus."
	loremTable := tablepkg.NewTableGrid(tablepkg.WithTablePadding(1), tablepkg.WithTableCollapsePadding(true))
	loremTable.PadEdge = false
	loremTable.AddRow(
		core.NewText(lorem, core.WithTextJustify(geometry.JustifyLeft), core.WithTextStyle("green")),
		core.NewText(lorem, core.WithTextJustify(geometry.JustifyCenter), core.WithTextStyle("yellow")),
		core.NewText(lorem, core.WithTextJustify(geometry.JustifyRight), core.WithTextStyle("blue")),
		core.NewText(lorem, core.WithTextJustify(geometry.JustifyFull), core.WithTextStyle("red")),
	)
	markupText, err := core.TextFromMarkup("Word wrap text. Justify [green]left[/], [yellow]center[/], [blue]right[/] or [red]full[/].\n")
	if err != nil {
		markupText = core.NewText("Word wrap text. Justify left, center, right or full.\n")
	}
	table.AddRow("Text", core.NewGroup(markupText, loremTable))

	comparison := func(renderable1, renderable2 geometry.RenderableType) *tablepkg.Table {
		comparisonTable := tablepkg.NewTable(
			tablepkg.WithTableShowHeader(false),
			tablepkg.WithTablePadEdge(false),
			tablepkg.WithTableNoBox(),
			tablepkg.WithTableExpand(true),
		)
		comparisonTable.AddColumn("1", tablepkg.WithColumnRatio(1))
		comparisonTable.AddColumn("2", tablepkg.WithColumnRatio(1))
		comparisonTable.AddRow(renderable1, renderable2)
		return comparisonTable
	}

	table.AddRow(
		"Asian\nlanguage\nsupport",
		":flag_for_china:  该库支持中文，日文和韩文文本！\n:flag_for_japan:  ライブラリは中国語、日本語、韓国語のテキストをサポートしています\n:flag_for_south_korea:  이 라이브러리는 중국어, 일본어 및 한국어 텍스트를 지원합니다",
	)

	markupExample := "[bold magenta]Rich[/] supports a simple [i]bbcode[/i]-like [b]markup[/b] for [yellow]color[/], [underline]style[/], and emoji! " +
		":+1: :apple: :ant: :bear: :baguette_bread: :bus: "
	table.AddRow("Markup", markupExample)

	exampleTable := tablepkg.NewTable(
		tablepkg.WithTableShowEdge(false),
		tablepkg.WithTableShowHeader(true),
		tablepkg.WithTableExpand(false),
		tablepkg.WithTableRowStyles("none", "dim"),
		tablepkg.WithTableBox(box.SIMPLE),
	)
	exampleTable.AddColumn("[green]Date", tablepkg.WithColumnStyle("green"), tablepkg.WithColumnNoWrap(true))
	exampleTable.AddColumn("[blue]Title", tablepkg.WithColumnStyle("blue"))
	exampleTable.AddColumn(
		"[cyan]Production Budget",
		tablepkg.WithColumnStyle("cyan"),
		tablepkg.WithColumnJustify(geometry.JustifyRight),
		tablepkg.WithColumnNoWrap(true),
	)
	exampleTable.AddColumn(
		"[magenta]Box Office",
		tablepkg.WithColumnStyle("magenta"),
		tablepkg.WithColumnJustify(geometry.JustifyRight),
		tablepkg.WithColumnNoWrap(true),
	)
	exampleTable.AddRow(
		"Dec 20, 2019",
		"Star Wars: The Rise of Skywalker",
		"$275,000,000",
		"$375,126,118",
	)
	exampleTable.AddRow(
		"May 25, 2018",
		"[b]Solo[/]: A Star Wars Story",
		"$275,000,000",
		"$393,151,347",
	)
	exampleTable.AddRow(
		"Dec 15, 2017",
		"Star Wars Ep. VIII: The Last Jedi",
		"$262,000,000",
		"[bold]$1,332,539,889[/bold]",
	)
	exampleTable.AddRow(
		"May 19, 1999",
		"Star Wars Ep. [b]I[/b]: [i]The phantom Menace",
		"$115,000,000",
		"$1,027,044,677",
	)

	table.AddRow("Tables", exampleTable)

	code := "def iter_last(values: Iterable[T]) -> Iterable[Tuple[bool, T]]:\n" +
		"    \"\"\"Iterate and generate a tuple with a flag for last value.\"\"\"\n" +
		"    iter_values = iter(values)\n" +
		"    try:\n" +
		"        previous_value = next(iter_values)\n" +
		"    except StopIteration:\n" +
		"        return\n" +
		"    for value in iter_values:\n" +
		"        yield False, previous_value\n" +
		"        previous_value = value\n" +
		"    yield True, previous_value"

	prettyData := pretty.NewOrderedMap[string, any]().
		Set("foo", []any{
			3.1427,
			core.Tuple{"Paul Atreides", "Vladimir Harkonnen", "Thufir Hawat"},
		}).
		Set("atomic", core.Tuple{false, true, nil})
	table.AddRow(
		"Syntax\nhighlighting\n&\npretty\nprinting",
		comparison(
			syntax.NewSyntax(code, "python3", syntax.WithSyntaxLineNumbers(true), syntax.WithSyntaxIndentGuides(true)),
			pretty.NewPretty(prettyData, pretty.WithPrettyIndentGuides(true)),
		),
	)

	markdownExample := "# Markdown\n\n" +
		"Supports much of the *markdown* __syntax__!\n\n" +
		"- Headers\n" +
		"- Basic formatting: **bold**, *italic*, `code`\n" +
		"- Block quotes\n" +
		"- Lists, and more...\n    "
	table.AddRow(
		"Markdown", comparison("[cyan]"+markdownExample, markdown.NewMarkdown(markdownExample)),
	)

	table.AddRow(
		"+more!",
		"Progress bars, columns, styled logging handler, tracebacks, etc...",
	)
	return table
}

// roundOne rounds value to one decimal place like Python's round(value, 1).
func roundOne(value float64) float64 {
	return math.Round(value*10) / 10
}

// RunMain runs the `python -m rich` demonstration, mirroring the __main__
// block of rich/__main__.py.
func RunMain() {
	console := consolepkg.NewConsole(
		consolepkg.WithFile(&bytes.Buffer{}),
		consolepkg.WithForceTerminal(true),
	)
	testCard := MakeTestCard()

	// Print once to warm cache
	start := time.Now()
	console.Print(testCard)
	preCacheTaken := roundOne(float64(time.Since(start).Microseconds()) / 1000.0)

	console.SetFile(&bytes.Buffer{})

	start = time.Now()
	console.Print(testCard)
	taken := roundOne(float64(time.Since(start).Microseconds()) / 1000.0)

	c := consolepkg.NewConsole(consolepkg.WithRecord(true))
	c.Print(testCard)

	console = consolepkg.NewConsole()
	console.Print(fmt.Sprintf("[dim]rendered in [not dim]%sms[/] (cold cache)", formatFloat(preCacheTaken)))
	console.Print(fmt.Sprintf("[dim]rendered in [not dim]%sms[/] (warm cache)", formatFloat(taken)))
	console.Print()
	console.Print(
		panel.NewPanel(
			"[b magenta]Hope you enjoy using Rich![/]\n\n"+
				"Consider sponsoring to ensure this project is maintained.\n\n"+
				"[cyan]https://github.com/sponsors/willmcgugan[/cyan]",
			panel.WithPanelBorderStyle("green"),
			panel.WithPanelTitle("Help ensure Rich is maintained"),
			panel.WithPanelPadding([]int{1, 2}),
		),
	)
}

// formatFloat formats a rounded float the way Python's str(round(x, 1)) does.
func formatFloat(value float64) string {
	if value == math.Trunc(value) {
		return fmt.Sprintf("%.0f.0", value)
	}
	return fmt.Sprintf("%v", value)
}

// main runs the demonstration, mirroring `python -m rich`.
func main() {
	RunMain()
}
