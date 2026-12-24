package rich

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func exportTestConsole(opts ...ConsoleOption) (*Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []ConsoleOption{
		WithFile(buffer),
		WithColorSystem("truecolor"),
		WithEnviron(map[string]string{}),
		WithLegacyWindows(false),
	}
	return NewConsole(append(base, opts...)...), buffer
}

func TestConsoleExportSVGMatchesOracle(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(100))
	console.Print("[b red on blue reverse]foo[/] [blink][link=https://example.org]Click[/link]")
	svg := console.ExportSVG()
	want := exportSVGOracleSingle
	if svg != want {
		t.Fatalf("SVG differs:\ngot:  %q\nwant: %q", svg, want)
	}
}

func TestConsoleExportHTML(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(100))
	console.Print("[b]foo <script> 'test' [link=https://example.org]Click[/link]")
	html := console.ExportHTML()
	want := "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"UTF-8\">\n<style>\n.r1 {font-weight: bold}\n.r2 {color: #ff00ff; text-decoration-color: #ff00ff; font-weight: bold}\n.r3 {color: #008000; text-decoration-color: #008000; font-weight: bold}\nbody {\n    color: #000000;\n    background-color: #ffffff;\n}\n</style>\n</head>\n<body>\n    <pre style=\"font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace\"><code style=\"font-family:inherit\"><span class=\"r1\">foo &lt;</span><span class=\"r2\">script</span><span class=\"r1\">&gt; </span><span class=\"r3\">&#x27;test&#x27;</span><span class=\"r1\"> </span><a class=\"r1\" href=\"https://example.org\">Click</a>\n</code></pre>\n</body>\n</html>\n"
	if html != want {
		t.Fatalf("HTML differs:\ngot:  %q\nwant: %q", html, want)
	}
}

func TestConsoleExportText(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(100))
	console.Print("[b]foo")
	if got := console.ExportText(); got != "foo\n" {
		t.Fatalf("ExportText = %q, want foo\\n", got)
	}
}

func TestConsoleSaveText(t *testing.T) {
	dir := t.TempDir()
	console, _ := exportTestConsole(WithRecord(true), WithWidth(100))
	console.Print("foo")
	if err := console.SaveText(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "foo\n" {
		t.Fatalf("saved text = %q", data)
	}
	_ = strings.TrimSpace
}

func TestConsoleExportSVGMultiLineMatchesOracle(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[bold red]hello[/] world")
	console.Print("[dim italic underline strike on blue]xyz[/]")
	console.Print("[reverse]rev[/] [blink]bl[/] [link=https://example.org]link[/]")
	svg := console.ExportSVG()
	want := exportSVGOracleMulti
	if svg != want {
		t.Fatalf("SVG differs:\ngot:  %q\nwant: %q", svg, want)
	}
}

func TestConsoleExportSVGAutoUniqueID(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[bold red]hello[/] world")
	console.Print("[dim italic underline strike on blue]xyz[/]")
	console.Print("[reverse]rev[/] [blink]bl[/] [link=https://example.org]link[/]")
	svg := console.ExportSVG()
	if !strings.Contains(svg, "terminal-4244869806-clip-terminal") {
		t.Fatalf("auto unique id mismatch; svg head: %q", svg[:200])
	}
}

func TestConsoleLogStyled(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(80), WithLogTimeFormat("TIME"), WithLogPath(false))
	console.LogWith([]any{"foo"}, WithLogStyle("red"))
	want := "\x1b[2;36mTIME\x1b[0m\x1b[2;36m \x1b[0m\x1b[31mfoo                                                                        \x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Fatalf("log output:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestConsoleLogTimeCallable(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(40), WithColorSystem(nil), WithLogPath(false), WithLogTimeFormat(func(time.Time) *Text { return NewText("TIME") }))
	console.Log("foo")
	want := "TIME foo                                \n"
	if got := buffer.String(); got != want {
		t.Fatalf("log output:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestConsoleLogTable(t *testing.T) {
	cases := []struct {
		name  string
		opts  []ConsoleOption
		logs  [][]any
		lopts [][]LogOption
		want  string
	}{
		{"nopath40", []ConsoleOption{WithWidth(40), WithColorSystem(nil), WithLogTimeFormat("TIME"), WithLogPath(false)}, [][]any{{"foo"}}, nil, "TIME foo                                \n"},
		{"notime40", []ConsoleOption{WithWidth(40), WithColorSystem(nil), WithLogTime(false), WithLogPath(false)}, [][]any{{"foo"}}, nil, "foo                                     \n"},
		{"wrap40", []ConsoleOption{WithWidth(40), WithColorSystem(nil), WithLogTimeFormat("TIME"), WithLogPath(false)}, [][]any{{"a long message that will wrap across lines maybe", 42}}, nil, "TIME a long message that will wrap      \n     across lines maybe 42              \n"},
		{"empty40", []ConsoleOption{WithWidth(40), WithColorSystem(nil), WithLogTimeFormat("TIME"), WithLogPath(false)}, [][]any{{}}, nil, "TIME                                    \n"},
		{"repeat40", []ConsoleOption{WithWidth(40), WithColorSystem(nil), WithLogTimeFormat("TIME"), WithLogPath(false)}, [][]any{{"one"}, {"two"}}, nil, "TIME one                                \n     two                                \n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := exportTestConsole(tc.opts...)
			for index, objects := range tc.logs {
				if tc.lopts != nil && len(tc.lopts[index]) > 0 {
					console.LogWith(objects, tc.lopts[index]...)
				} else {
					console.Log(objects...)
				}
			}
			if got := buffer.String(); got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestConsoleLogPath(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(80), WithLogTimeFormat("TIME"))
	_, _, line, _ := runtime.Caller(0)
	console.Log("foo")
	got := buffer.String()
	t.Logf("log with path: %q", got)
	lineText := strconv.Itoa(line + 1)
	if !strings.Contains(got, "export_test.go") || !strings.Contains(got, lineText) {
		t.Fatalf("expected caller path and line %s in log output: %q", lineText, got)
	}
}

func TestConsolePrintJSON(t *testing.T) {
	console, buffer := exportTestConsole()
	console.PrintJSON(`[false, true, null, "foo"]`, WithPrintJSONIndent(4))
	want := "\x1b[1m[\x1b[0m\n    \x1b[3;91mfalse\x1b[0m,\n    \x1b[3;92mtrue\x1b[0m,\n    \x1b[3;35mnull\x1b[0m,\n    \x1b[32m\"foo\"\x1b[0m\n\x1b[1m]\x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Fatalf("print_json:\ngot  %q\nwant %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONIndent(4), WithPrintJSONData([]any{false, true, nil, "foo"}))
	if got := buffer.String(); got != want {
		t.Fatalf("print_json data:\ngot  %q\nwant %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{"foo": "💩"}))
	wantEmoji := "\x1b[1m{\x1b[0m\n  \x1b[1;34m\"foo\"\x1b[0m: \x1b[32m\"💩\"\x1b[0m\n\x1b[1m}\x1b[0m\n"
	if got := buffer.String(); got != wantEmoji {
		t.Fatalf("print_json emoji:\ngot  %q\nwant %q", got, wantEmoji)
	}
	buffer.Reset()
	console.PrintJSON(`{"name": "apple", "count": 1}`, WithPrintJSONIndent(nil))
	wantCompact := "\x1b[1m{\x1b[0m\x1b[1;34m\"name\"\x1b[0m: \x1b[32m\"apple\"\x1b[0m, \x1b[1;34m\"count\"\x1b[0m: \x1b[1;36m1\x1b[0m\x1b[1m}\x1b[0m\n"
	if got := buffer.String(); got != wantCompact {
		t.Fatalf("print_json compact:\ngot  %q\nwant %q", got, wantCompact)
	}
}

func TestConsoleRule(t *testing.T) {
	cases := []struct {
		name  string
		opts  []ConsoleOption
		title RenderableType
		ropts []ConsoleRuleOption
		want  string
	}{
		{"default", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, nil, nil, "────────────────────\n"},
		{"title", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, "Hello", nil, "────── Hello ───────\n"},
		{"left", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, "Hello", []ConsoleRuleOption{WithConsoleRuleAlign(AlignLeft)}, "Hello ──────────────\n"},
		{"right", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, "Hello", []ConsoleRuleOption{WithConsoleRuleAlign(AlignRight)}, "────────────── Hello\n"},
		{"chars", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, "Hi", []ConsoleRuleOption{WithConsoleRuleCharacters("-=")}, "-=-=-=-= Hi -=-=-=-=\n"},
		{"long", []ConsoleOption{WithWidth(20), WithColorSystem(nil)}, "A very long title indeed", nil, "─ A very long tit… ─\n"},
		{"w4", []ConsoleOption{WithWidth(4), WithColorSystem(nil)}, "Hello", nil, "────\n"},
		{"styled", []ConsoleOption{WithWidth(20)}, "Hello", nil, "\x1b[92m────── \x1b[0mHello\x1b[92m ───────\x1b[0m\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := exportTestConsole(tc.opts...)
			if tc.ropts == nil {
				console.Rule(tc.title)
			} else {
				console.RuleWith(tc.title, tc.ropts...)
			}
			if got := buffer.String(); got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestConsoleOut(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(10))
	captured := console.Capture(func() {
		console.OutWith([]any{"foo bar", "foo bar", "foo bar", "foo bar", "foo bar"}, WithOutSep("."), WithOutEnd("X"))
	})
	if want := "foo bar.foo bar.foo bar.foo bar.foo barX"; captured != want {
		t.Fatalf("out = %q, want %q", captured, want)
	}
}

func TestConsoleLine(t *testing.T) {
	console, _ := exportTestConsole()
	captured := console.Capture(func() {
		console.Line()
		console.Line(2)
	})
	if captured != "\n\n\n" {
		t.Fatalf("line = %q", captured)
	}
}

func TestConsoleScreen(t *testing.T) {
	console, _ := exportTestConsole(WithColorSystem(nil), WithForceTerminal(true), WithForceInteractive(true))
	captured := console.Capture(func() {
		ctx := console.Screen(true, nil)
		ctx.Enter()
		console.Print("Don't panic")
		ctx.Exit()
	})
	want := "\x1b[?1049h\x1b[H\x1b[?25lDon't panic\n\x1b[?1049l\x1b[?25h"
	if captured != want {
		t.Fatalf("screen = %q, want %q", captured, want)
	}
}

func TestScreenUpdate(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(20), WithHeight(4), WithForceTerminal(true))
	captured := console.Capture(func() {
		ctx := console.Screen(true, nil)
		ctx.Enter()
		ctx.Update([]RenderableType{"foo"}, WithScreenUpdateStyle("blue"))
		ctx.Update([]RenderableType{"bar"})
		ctx.Update(nil)
		ctx.Exit()
	})
	want := "\x1b[?1049h\x1b[H\x1b[?25l\x1b[34mfoo\x1b[0m\x1b[34m                 \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\x1b[34mbar\x1b[0m\x1b[34m                 \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\x1b[34mbar\x1b[0m\x1b[34m                 \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\n\x1b[34m                    \x1b[0m\x1b[?1049l\x1b[?25h"
	if captured != want {
		t.Fatalf("screen update:\ngot  %q\nwant %q", captured, want)
	}
}

func TestConsoleUpdateScreen(t *testing.T) {
	console, _ := exportTestConsole(WithForceTerminal(true), WithWidth(20), WithHeight(5))
	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("expected NoAltScreen panic")
			}
		}()
		console.UpdateScreen("foo")
	}()
	console.BeginCapture()
	ctx := console.Screen(true, nil)
	ctx.Enter()
	console.UpdateScreen("foo")
	region := NewRegion(2, 3, 8, 4)
	console.UpdateScreen("bar", WithUpdateScreenRegion(region))
	ctx.Exit()
	result := console.EndCapture()
	want := "\x1b[?1049h\x1b[H\x1b[?25l\x1b[1;1Hfoo                 \x1b[2;1H                    \x1b[3;1H                    \x1b[4;1H                    \x1b[5;1H                    \x1b[4;3Hbar     \x1b[5;3H        \x1b[6;3H        \x1b[7;3H        \x1b[?1049l\x1b[?25h"
	if result != want {
		t.Fatalf("update screen:\ngot  %q\nwant %q", result, want)
	}
}

func TestConsoleExportHTMLInlineStyles(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(100))
	console.Print("[b]foo [link=https://example.org]Click[/link]")
	html := console.ExportHTML(WithExportHTMLInlineStyles(true))
	want := "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"UTF-8\">\n<style>\n\nbody {\n    color: #000000;\n    background-color: #ffffff;\n}\n</style>\n</head>\n<body>\n    <pre style=\"font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace\"><code style=\"font-family:inherit\"><span style=\"font-weight: bold\">foo </span><span style=\"font-weight: bold\"><a href=\"https://example.org\">Click</a></span>\n</code></pre>\n</body>\n</html>\n"
	if html != want {
		t.Fatalf("inline html:\ngot  %q\nwant %q", html, want)
	}
}

func TestConsoleExportHTMLTheme(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[bold red]hello[/] world")
	html := console.ExportHTML(WithExportHTMLTheme(Monokai))
	want := "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"UTF-8\">\n<style>\n.r1 {color: #f4005f; text-decoration-color: #f4005f; font-weight: bold}\nbody {\n    color: #d9d9d9;\n    background-color: #0c0c0c;\n}\n</style>\n</head>\n<body>\n    <pre style=\"font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace\"><code style=\"font-family:inherit\"><span class=\"r1\">hello</span> world\n</code></pre>\n</body>\n</html>\n"
	if html != want {
		t.Fatalf("theme html:\ngot  %q\nwant %q", html, want)
	}
}

func TestConsoleExportTextStyles(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[bold red]hello[/] world")
	if got, want := console.ExportText(WithExportTextStyles(true)), "\x1b[1;31mhello\x1b[0m world\n"; got != want {
		t.Fatalf("styled text: got %q want %q", got, want)
	}
}

func TestConsoleExportSVGOptions(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("hello")
	svg := console.ExportSVG(WithExportSVGUniqueID("my-id"), WithExportSVGTitle("T"), WithExportSVGFontAspectRatio(0.5))
	if !strings.Contains(svg, `viewBox="0 0 218 74.4"`) {
		t.Fatalf("custom svg viewbox missing: %q", svg[:200])
	}
	if !strings.Contains(svg, `class="my-id-title"`) || !strings.Contains(svg, `>T</text>`) {
		t.Fatalf("custom title missing")
	}
	if !strings.Contains(svg, `.my-id-r1 { fill: #c5c8c6 }`) {
		t.Fatalf("style class missing")
	}
}

type testSegmentsRenderable struct{ segments []Segment }

func (r testSegmentsRenderable) Render(console *Console, options ConsoleOptions) []Segment {
	return r.segments
}

func TestConsolePrintJustifyRenderable(t *testing.T) {
	renderable := testSegmentsRenderable{segments: []Segment{{Text: "FOO"}}}
	cases := []struct {
		justify *JustifyMethod
		want    string
	}{
		{nil, "FOO"},
		{testJustifyPtr(JustifyLeft), "FOO       \n"},
		{testJustifyPtr(JustifyCenter), "   FOO    \n"},
		{testJustifyPtr(JustifyRight), "       FOO\n"},
	}
	for _, tc := range cases {
		console, buffer := exportTestConsole(WithWidth(10))
		if tc.justify == nil {
			console.Print(renderable)
		} else {
			console.PrintWith([]any{renderable}, WithPrintJustify(*tc.justify))
		}
		if got := buffer.String(); got != tc.want {
			t.Errorf("justify %v: got %q want %q", tc.justify, got, tc.want)
		}
	}
}

func testJustifyPtr(value JustifyMethod) *JustifyMethod { return &value }

func TestConsoleInput(t *testing.T) {
	console, buffer := exportTestConsole()
	result, err := console.Input("foo:", WithInputStream(strings.NewReader("bar\n")))
	if err != nil || result != "bar\n" {
		t.Fatalf("Input = %q, %v; want %q", result, err, "bar\n")
	}
	if buffer.String() != "foo:" {
		t.Fatalf("prompt output = %q", buffer.String())
	}
	result, err = console.Input("", WithInputStream(strings.NewReader("secret\n")), WithInputPassword(true))
	if err != nil || result != "secret" {
		t.Fatalf("password Input = %q, %v; want secret", result, err)
	}
}

func TestConsolePager(t *testing.T) {
	console, _ := exportTestConsole()
	var content string
	pager := PagerFunc(func(value string) { content = value })
	ctx := console.Pager(pager, false, false)
	ctx.Enter()
	console.Print("[bold]Hello World")
	ctx.Exit()
	if content != "Hello World\n" {
		t.Fatalf("pager content = %q", content)
	}
}

func TestConsoleUseTheme(t *testing.T) {
	console, buffer := exportTestConsole()
	theme := NewTheme(map[string]string{"custom": "red"}, false)
	ctx := console.UseTheme(theme)
	ctx.Enter()
	console.Print("[custom]hi[/]")
	ctx.Exit()
	if got, want := buffer.String(), "\x1b[31mhi\x1b[0m\n"; got != want {
		t.Fatalf("theme output = %q, want %q", got, want)
	}
	if _, ok := console.lookupThemeStyle("custom"); ok {
		t.Fatal("theme still active after Exit")
	}
}

type testRenderHook struct{ called *bool }

func (h testRenderHook) ProcessRenderables(renderables []RenderableType) []RenderableType {
	*h.called = true
	return renderables
}

func TestConsoleRenderHook(t *testing.T) {
	console, buffer := exportTestConsole()
	called := false
	console.PushRenderHook(testRenderHook{called: &called})
	console.Print("hello")
	if !called {
		t.Fatal("hook not called")
	}
	hook := console.PopRenderHook()
	if _, ok := hook.(testRenderHook); !ok {
		t.Fatalf("PopRenderHook = %T", hook)
	}
	if buffer.String() != "hello\n" {
		t.Fatalf("output = %q", buffer.String())
	}
}

func TestConsoleOptionsUpdate(t *testing.T) {
	options := ConsoleOptions{
		Size: Size{Width: 80, Height: 25}, MaxHeight: 25, LegacyWindows: false,
		MinWidth: 10, MaxWidth: 20, IsTerminal: false, Encoding: "utf-8",
	}
	updated := options.Update(WithOptionsWidth(15))
	if updated.MinWidth != 15 || updated.MaxWidth != 15 {
		t.Errorf("width update: %+v", updated)
	}
	justify := JustifyRight
	updated = options.Update(WithOptionsMinWidth(5), WithOptionsMaxWidth(15), WithOptionsJustify(&justify))
	if updated.MinWidth != 5 || updated.MaxWidth != 15 || updated.Justify == nil || *updated.Justify != JustifyRight {
		t.Errorf("update: %+v", updated)
	}
	copied := options.Update()
	if copied != options {
		t.Errorf("copy differs: %+v vs %+v", copied, options)
	}
	height := options.UpdateHeight(12)
	if height.Height == nil || *height.Height != 12 || height.MaxHeight != 12 || options.Height != nil {
		t.Errorf("update height: %+v", height)
	}
	dimensions := options.UpdateDimensions(30, 7)
	if dimensions.MinWidth != 30 || dimensions.MaxWidth != 30 || dimensions.Height == nil || *dimensions.Height != 7 || dimensions.MaxHeight != 7 {
		t.Errorf("update dimensions: %+v", dimensions)
	}
	reset := dimensions.ResetHeight()
	if reset.Height != nil || reset.MaxHeight != 7 {
		t.Errorf("reset height: %+v", reset)
	}
}

func TestGroupMeasure(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(42))
	group := NewGroup("one", "two", "three", "four")
	if got := group.Measure(console, console.Options()); got.Minimum != 5 || got.Maximum != 5 {
		t.Errorf("group measure = %+v, want 5", got)
	}
	group = NewGroupWithFit(false, "one", "two", "three", "four")
	if got := group.Measure(console, console.Options()); got.Minimum != 42 || got.Maximum != 42 {
		t.Errorf("group fit=false measure = %+v, want 42", got)
	}
}

func TestConsoleLogSepEnd(t *testing.T) {
	fixed := func() time.Time { return time.Date(2026, 1, 1, 9, 5, 7, 0, time.UTC) }
	console, buffer := exportTestConsole(WithWidth(40), WithColorSystem(nil), WithLogPath(false), WithLogTimeFormat("[%X]"), WithGetDatetime(fixed))
	console.LogWith([]any{"a", "b"}, WithLogSep("-"), WithLogEnd("!"))
	want := "[09:05:07] a-b                          \n"
	if got := buffer.String(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

const exportSVGOracleSingle = `<svg class="rich-terminal" viewBox="0 0 1238 74.4" xmlns="http://www.w3.org/2000/svg">
    <!-- Generated with Rich https://www.textualize.io -->
    <style>

    @font-face {
        font-family: "Fira Code";
        src: local("FiraCode-Regular"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Regular.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Regular.woff") format("woff");
        font-style: normal;
        font-weight: 400;
    }
    @font-face {
        font-family: "Fira Code";
        src: local("FiraCode-Bold"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Bold.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Bold.woff") format("woff");
        font-style: bold;
        font-weight: 700;
    }

    .terminal-3526644552-matrix {
        font-family: Fira Code, monospace;
        font-size: 20px;
        line-height: 24.4px;
        font-variant-east-asian: full-width;
    }

    .terminal-3526644552-title {
        font-size: 18px;
        font-weight: bold;
        font-family: arial;
    }

    .terminal-3526644552-r1 { fill: #608ab1;font-weight: bold }
.terminal-3526644552-r2 { fill: #c5c8c6 }
    </style>

    <defs>
    <clipPath id="terminal-3526644552-clip-terminal">
      <rect x="0" y="0" width="1219.0" height="23.4" />
    </clipPath>
    
    </defs>

    <rect fill="#292929" stroke="rgba(255,255,255,0.35)" stroke-width="1" x="1" y="1" width="1236" height="72.4" rx="8"/><text class="terminal-3526644552-title" fill="#c5c8c6" text-anchor="middle" x="618" y="27">Rich</text>
            <g transform="translate(26,22)">
            <circle cx="0" cy="0" r="7" fill="#ff5f57"/>
            <circle cx="22" cy="0" r="7" fill="#febc2e"/>
            <circle cx="44" cy="0" r="7" fill="#28c840"/>
            </g>
        
    <g transform="translate(9, 41)" clip-path="url(#terminal-3526644552-clip-terminal)">
    <rect fill="#cc555a" x="0" y="1.5" width="36.6" height="24.65" shape-rendering="crispEdges"/>
    <g class="terminal-3526644552-matrix">
    <text class="terminal-3526644552-r1" x="0" y="20" textLength="36.6" clip-path="url(#terminal-3526644552-line-0)">foo</text><text class="terminal-3526644552-r2" x="48.8" y="20" textLength="61" clip-path="url(#terminal-3526644552-line-0)">Click</text><text class="terminal-3526644552-r2" x="1220" y="20" textLength="12.2" clip-path="url(#terminal-3526644552-line-0)">
</text>
    </g>
    </g>
</svg>
`

const exportSVGOracleMulti = `<svg class="rich-terminal" viewBox="0 0 262 123.19999999999999" xmlns="http://www.w3.org/2000/svg">
    <!-- Generated with Rich https://www.textualize.io -->
    <style>

    @font-face {
        font-family: "Fira Code";
        src: local("FiraCode-Regular"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Regular.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Regular.woff") format("woff");
        font-style: normal;
        font-weight: 400;
    }
    @font-face {
        font-family: "Fira Code";
        src: local("FiraCode-Bold"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Bold.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Bold.woff") format("woff");
        font-style: bold;
        font-weight: 700;
    }

    .terminal-4244869806-matrix {
        font-family: Fira Code, monospace;
        font-size: 20px;
        line-height: 24.4px;
        font-variant-east-asian: full-width;
    }

    .terminal-4244869806-title {
        font-size: 18px;
        font-weight: bold;
        font-family: arial;
    }

    .terminal-4244869806-r1 { fill: #cc555a;font-weight: bold }
.terminal-4244869806-r2 { fill: #c5c8c6 }
.terminal-4244869806-r3 { fill: #9cafbd;font-style: italic;;text-decoration: underline;;text-decoration: line-through; }
.terminal-4244869806-r4 { fill: #292929 }
    </style>

    <defs>
    <clipPath id="terminal-4244869806-clip-terminal">
      <rect x="0" y="0" width="243.0" height="72.19999999999999" />
    </clipPath>
    <clipPath id="terminal-4244869806-line-0">
    <rect x="0" y="1.5" width="244" height="24.65"/>
            </clipPath>
<clipPath id="terminal-4244869806-line-1">
    <rect x="0" y="25.9" width="244" height="24.65"/>
            </clipPath>
    </defs>

    <rect fill="#292929" stroke="rgba(255,255,255,0.35)" stroke-width="1" x="1" y="1" width="260" height="121.2" rx="8"/><text class="terminal-4244869806-title" fill="#c5c8c6" text-anchor="middle" x="130" y="27">Rich</text>
            <g transform="translate(26,22)">
            <circle cx="0" cy="0" r="7" fill="#ff5f57"/>
            <circle cx="22" cy="0" r="7" fill="#febc2e"/>
            <circle cx="44" cy="0" r="7" fill="#28c840"/>
            </g>
        
    <g transform="translate(9, 41)" clip-path="url(#terminal-4244869806-clip-terminal)">
    <rect fill="#608ab1" x="0" y="25.9" width="36.6" height="24.65" shape-rendering="crispEdges"/><rect fill="#c5c8c6" x="0" y="50.3" width="36.6" height="24.65" shape-rendering="crispEdges"/>
    <g class="terminal-4244869806-matrix">
    <text class="terminal-4244869806-r1" x="0" y="20" textLength="61" clip-path="url(#terminal-4244869806-line-0)">hello</text><text class="terminal-4244869806-r2" x="61" y="20" textLength="73.2" clip-path="url(#terminal-4244869806-line-0)">&#160;world</text><text class="terminal-4244869806-r2" x="244" y="20" textLength="12.2" clip-path="url(#terminal-4244869806-line-0)">
</text><text class="terminal-4244869806-r3" x="0" y="44.4" textLength="36.6" clip-path="url(#terminal-4244869806-line-1)">xyz</text><text class="terminal-4244869806-r2" x="244" y="44.4" textLength="12.2" clip-path="url(#terminal-4244869806-line-1)">
</text><text class="terminal-4244869806-r4" x="0" y="68.8" textLength="36.6" clip-path="url(#terminal-4244869806-line-2)">rev</text><text class="terminal-4244869806-r2" x="48.8" y="68.8" textLength="24.4" clip-path="url(#terminal-4244869806-line-2)">bl</text><text class="terminal-4244869806-r2" x="85.4" y="68.8" textLength="48.8" clip-path="url(#terminal-4244869806-line-2)">link</text><text class="terminal-4244869806-r2" x="244" y="68.8" textLength="12.2" clip-path="url(#terminal-4244869806-line-2)">
</text>
    </g>
    </g>
</svg>
`

func TestFormatExportTemplate(t *testing.T) {
	cases := []struct {
		name     string
		template string
		args     map[string]any
		want     string
	}{
		{"plain", "hello world", nil, "hello world"},
		{"escaped braces", "{{x}} {x}", map[string]any{"x": "hi"}, "{x} hi"},
		{"types", "{n} {i64} {f} {b} {z} {none}", map[string]any{
			"n": 3, "i64": int64(4), "f": 2.0, "b": true, "z": false, "none": nil,
		}, "3 4 2.0 True False None"},
		{"conversions", "{s!s}|{s!r}|{s!a}", map[string]any{"s": "a'b"}, "a'b|\"a'b\"|\"a'b\""},
		{"right align", "{s:>6}", map[string]any{"s": "hi"}, "    hi"},
		{"left align", "{s:<6}", map[string]any{"s": "hi"}, "hi    "},
		{"center fill", "{s:*^7}", map[string]any{"s": "hi"}, "**hi***"},
		{"precision", "{s:.2}", map[string]any{"s": "abcdef"}, "ab"},
		{"align precision", "{s:<5.2}", map[string]any{"s": "abcdef"}, "ab   "},
		{"string type spec", "{s:>4s}", map[string]any{"s": "x"}, "   x"},
		{"numeric passthrough", "{n:>5}", map[string]any{"n": 3}, "3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatExportTemplate(tc.template, tc.args); got != tc.want {
				t.Fatalf("FormatExportTemplate(%q) = %q, want %q", tc.template, got, tc.want)
			}
		})
	}
}

func TestFormatExportTemplateErrors(t *testing.T) {
	cases := []struct {
		name     string
		template string
		args     map[string]any
	}{
		{"unclosed brace", "abc{", nil},
		{"single close brace", "abc}", nil},
		{"empty field", "{}", nil},
		{"missing key", "{missing}", map[string]any{}},
		{"attribute access", "{a.b}", map[string]any{"a": 1}},
		{"item access", "{a[0]}", map[string]any{"a": 1}},
		{"missing conversion", "{a!}", map[string]any{"a": 1}},
		{"unknown conversion", "{a!x}", map[string]any{"a": 1}},
		{"missing colon", "{a!r x}", map[string]any{"a": 1}},
		{"unsupported spec", "{a:x}", map[string]any{"a": "abc"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					t.Fatalf("FormatExportTemplate(%q) did not panic", tc.template)
				}
				if _, ok := recovered.(*exportTemplateError); !ok {
					t.Fatalf("panic = %T, want *exportTemplateError", recovered)
				}
			}()
			FormatExportTemplate(tc.template, tc.args)
		})
	}
}

func TestExportRequiresRecord(t *testing.T) {
	console, _ := exportTestConsole()
	for name, fn := range map[string]func(){
		"text": func() { _ = console.ExportText() },
		"html": func() { _ = console.ExportHTML() },
		"svg":  func() { _ = console.ExportSVG() },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				recovered := recover()
				errorValue, ok := recovered.(*ConsoleError)
				if !ok {
					t.Fatalf("panic = %T (%v), want *ConsoleError", recovered, recovered)
				}
				if errorValue.Error() != "To export console contents set record=True in the constructor or instance" {
					t.Fatalf("panic = %q", errorValue.Error())
				}
			}()
			fn()
		})
	}
}

func TestConsoleExportHTMLCodeFormatAndClear(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[red]x")
	format := "<<{{}}|{code}|{stylesheet}|{foreground}|{background}>>"
	html := console.ExportHTML(WithExportHTMLCodeFormat(format), WithExportHTMLClear(false))
	want := "<<{}|<span class=\"r1\">x</span>\n|.r1 {color: #800000; text-decoration-color: #800000}|#000000|#ffffff>>"
	if html != want {
		t.Fatalf("custom html = %q, want %q", html, want)
	}
	// clear=False keeps the recorded content available.
	if again := console.ExportHTML(WithExportHTMLCodeFormat(format), WithExportHTMLClear(false)); again != want {
		t.Fatalf("second export = %q, want %q", again, want)
	}
	// clear=True empties the record.
	console.ExportHTML(WithExportHTMLClear(true))
	if html := console.ExportHTML(WithExportHTMLCodeFormat("{code}")); html != "" {
		t.Fatalf("html after clear = %q, want empty", html)
	}
}

func TestConsoleSaveHTMLAndSVG(t *testing.T) {
	dir := t.TempDir()
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("hello")
	html := console.ExportHTML(WithExportHTMLClear(false))
	htmlPath := filepath.Join(dir, "a.html")
	if err := console.SaveHTML(htmlPath, WithExportHTMLClear(false)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != html {
		t.Fatalf("saved html differs")
	}
	svg := console.ExportSVG(WithExportSVGUniqueID("saved"), WithExportSVGClear(false))
	svgPath := filepath.Join(dir, "a.svg")
	if err := console.SaveSVG(svgPath, WithExportSVGUniqueID("saved"), WithExportSVGClear(false)); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(svgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != svg {
		t.Fatalf("saved svg differs")
	}
}

func TestConsoleExportSVGCodeFormatAndClear(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(10))
	console.Print("hello")
	format := "U={unique_id}|CW={char_width}|TW={terminal_width}|W={width}"
	svg := console.ExportSVG(WithExportSVGUniqueID("myid"), WithExportSVGCodeFormat(format), WithExportSVGClear(false))
	want := "U=myid|CW=12.2|TW=121.0|W=140"
	if svg != want {
		t.Fatalf("custom svg = %q, want %q", svg, want)
	}
	// clear=False keeps the content; clear=True clears it.
	if again := console.ExportSVG(WithExportSVGUniqueID("myid"), WithExportSVGCodeFormat(format), WithExportSVGClear(false)); again != want {
		t.Fatalf("second svg = %q", again)
	}
	console.ExportSVG(WithExportSVGUniqueID("myid"), WithExportSVGCodeFormat(format), WithExportSVGClear(true))
	if svg := console.ExportSVG(WithExportSVGUniqueID("myid")); strings.Contains(svg, ">hello</text>") {
		t.Fatalf("record not cleared")
	}
}

func TestConsoleExportTextClear(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("hello")
	if got := console.ExportText(WithExportTextClear(false)); got != "hello\n" {
		t.Fatalf("text = %q", got)
	}
	if got := console.ExportText(WithExportTextClear(false)); got != "hello\n" {
		t.Fatalf("second text = %q", got)
	}
	if got := console.ExportText(WithExportTextClear(true)); got != "hello\n" {
		t.Fatalf("third text = %q", got)
	}
	if got := console.ExportText(); got != "" {
		t.Fatalf("text after clear = %q", got)
	}
}

func TestConsoleOutMatchesPython(t *testing.T) {
	cases := []struct {
		name    string
		objects []any
		opts    []OutOption
		want    string
	}{
		{"defaults", []any{"123", "abc"}, []OutOption{WithOutSep(","), WithOutEnd("")}, "\x1b[1;36m123\x1b[0m,abc"},
		{"style", []any{"123", "abc"}, []OutOption{WithOutSep(","), WithOutEnd(""), WithOutStyle("red")}, "\x1b[1;36m123\x1b[0m\x1b[31m,abc\x1b[0m"},
		{"no highlight", []any{"123", "abc"}, []OutOption{WithOutSep(","), WithOutEnd(""), WithOutHighlight(false)}, "123,abc"},
		{"style no highlight", []any{"123", "abc"}, []OutOption{WithOutSep(","), WithOutEnd(""), WithOutStyle("red"), WithOutHighlight(false)}, "\x1b[31m123,abc\x1b[0m"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := exportTestConsole(WithWidth(20))
			console.OutWith(tc.objects, tc.opts...)
			if got := buffer.String(); got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestConsoleOutDefault(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(20))
	console.Out("hello")
	if got := buffer.String(); got != "hello\n" {
		t.Fatalf("Out = %q", got)
	}
}

func TestConsoleLogOptionsMatchPython(t *testing.T) {
	cases := []struct {
		name string
		opts []LogOption
		want string
	}{
		{"center", []LogOption{WithLogJustify(JustifyCenter)}, "T     hi 😄 123     \n"},
		{"right", []LogOption{WithLogJustify(JustifyRight)}, "T          hi 😄 123\n"},
		{"no markup", []LogOption{WithLogMarkup(false)}, "T [red]hi 😄 123    \n"},
		{"no emoji", []LogOption{WithLogEmoji(false)}, "T hi :smile: 123    \n"},
		{"no highlight", []LogOption{WithLogHighlight(false)}, "T hi 😄 123         \n"},
		{"style", []LogOption{WithLogStyle("red")}, "T hi 😄 123         \n"},
		{"stack offset", []LogOption{WithLogStackOffset(1)}, "T hi 😄 123         \n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := exportTestConsole(WithWidth(20), WithColorSystem(nil), WithLogPath(false), WithLogTimeFormat("T"))
			opts := append([]LogOption{}, tc.opts...)
			console.LogWith([]any{"[red]hi", ":smile:", "123"}, opts...)
			if got := buffer.String(); got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestConsoleInputPromptOptions(t *testing.T) {
	console, buffer := exportTestConsole()
	if _, err := console.Input("[red]x", WithInputMarkup(false), WithInputStream(strings.NewReader("a\n"))); err != nil {
		t.Fatal(err)
	}
	if buffer.String() != "\x1b[1m[\x1b[0mred\x1b[1m]\x1b[0mx" {
		t.Fatalf("prompt with markup disabled = %q", buffer.String())
	}
	buffer.Reset()
	if _, err := console.Input(":smile:", WithInputEmoji(false), WithInputStream(strings.NewReader("b\n"))); err != nil {
		t.Fatal(err)
	}
	if buffer.String() != ":smile:" {
		t.Fatalf("prompt with emoji disabled = %q", buffer.String())
	}
}

func TestConsoleUpdateScreenOptions(t *testing.T) {
	console, _ := exportTestConsole(WithForceTerminal(true), WithWidth(20), WithHeight(3))
	console.BeginCapture()
	ctx := console.Screen(true, nil)
	ctx.Enter()
	options := console.Options().UpdateWidth(4)
	console.UpdateScreen("foo", WithUpdateScreenOptions(options))
	ctx.Exit()
	result := console.EndCapture()
	if !strings.Contains(result, "\x1b[1;1Hfoo ") || !strings.Contains(result, "\x1b[3;1H    ") {
		t.Fatalf("update screen with options = %q", result)
	}
}

func TestConsoleSetFileAndBuffer(t *testing.T) {
	first := &bytes.Buffer{}
	second := &bytes.Buffer{}
	console := NewConsole(WithFile(first), WithColorSystem(nil), WithEnviron(map[string]string{}))
	console.SetFile(second)
	console.Print("hi")
	if first.Len() != 0 || second.String() != "hi\n" {
		t.Fatalf("SetFile output first=%q second=%q", first.String(), second.String())
	}

	buffer := &bytes.Buffer{}
	console = NewConsole(WithFile(buffer), WithColorSystem(nil), WithEnviron(map[string]string{}))
	console.EnterBuffer()
	console.Print("buffered")
	if buffer.Len() != 0 {
		t.Fatalf("buffer wrote before exit: %q", buffer.String())
	}
	console.ExitBuffer()
	if buffer.String() != "buffered\n" {
		t.Fatalf("buffer output = %q", buffer.String())
	}
}

func TestConsoleOnBrokenPipe(t *testing.T) {
	console, _ := exportTestConsole()
	console.OnBrokenPipe()
	if !console.Quiet {
		t.Fatal("OnBrokenPipe did not set Quiet")
	}
}

func TestConsoleNewLineAndScreenUpdateRender(t *testing.T) {
	console, buffer := exportTestConsole(WithColorSystem(nil))
	console.Print(NewNewLine())
	console.Print(NewNewLine(3))
	if got := buffer.String(); got != "\n\n\n\n" {
		t.Fatalf("NewLine output = %q", got)
	}
	buffer.Reset()
	console.Print(NewScreenUpdate([][]Segment{{{Text: "a"}}, {{Text: "b"}}}, 2, 3))
	if got, want := buffer.String(), "ab"; got != want {
		t.Fatalf("ScreenUpdate output without terminal = %q, want %q", got, want)
	}
	buffer.Reset()
	terminal, terminalBuffer := exportTestConsole(WithColorSystem(nil), WithForceTerminal(true))
	terminal.Print(NewScreenUpdate([][]Segment{{{Text: "a"}}, {{Text: "b"}}}, 2, 3))
	if got, want := terminalBuffer.String(), "\x1b[4;3Ha\x1b[5;3Hb"; got != want {
		t.Fatalf("ScreenUpdate output with terminal = %q, want %q", got, want)
	}
}

func TestConsoleCaptureHelper(t *testing.T) {
	console, _ := exportTestConsole()
	capture := NewCapture(console)
	if _, err := capture.Get(); err == nil {
		t.Fatal("Get before End should fail")
	} else if _, ok := err.(*CaptureError); !ok {
		t.Fatalf("Get error = %T", err)
	}
	capture.Begin()
	console.Print("captured")
	capture.End()
	result, err := capture.Get()
	if err != nil || result != "captured\n" {
		t.Fatalf("Get = %q, %v", result, err)
	}
}

func TestConsoleGroupRender(t *testing.T) {
	console, buffer := exportTestConsole(WithColorSystem(nil))
	group := NewGroup("one", NewNewLine(), "two")
	console.Print(group)
	if got, want := buffer.String(), "one\n\ntwo\n"; got != want {
		t.Fatalf("group output = %q, want %q", got, want)
	}
}

func TestConsoleHooksAndLive(t *testing.T) {
	console, _ := exportTestConsole()
	called := 0
	console.PushRenderHook(RenderHookFunc(func(renderables []RenderableType) []RenderableType {
		called++
		return renderables
	}))
	console.Print("hi")
	if called != 1 {
		t.Fatalf("RenderHookFunc called %d times", called)
	}
	if console.PopRenderHook() == nil {
		t.Fatal("PopRenderHook returned nil")
	}
	if console.PopRenderHook() != nil {
		t.Fatal("PopRenderHook on empty stack should return nil")
	}
	console.PushRenderHook(nil)
	if hook := console.PopRenderHook(); hook != nil {
		t.Fatalf("nil hook pushed: %T", hook)
	}

	if !console.SetLive("first") {
		t.Fatal("first SetLive should return true")
	}
	if console.SetLive("second") {
		t.Fatal("second SetLive should return false")
	}
	console.ClearLive()
	console.ClearLive()
	console.ClearLive()
	if !console.SetLive("third") {
		t.Fatal("SetLive after clearing should return true")
	}
}

func TestConsoleReprAndString(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(80), WithColorSystem("truecolor"))
	if got, want := console.Repr(), "<console width=80 ColorSystem.TRUECOLOR>"; got != want {
		t.Fatalf("Repr = %q, want %q", got, want)
	}
	if console.String() != console.Repr() {
		t.Fatalf("String = %q", console.String())
	}
	console2, _ := exportTestConsole(WithWidth(80), WithColorSystem(nil))
	if got, want := console2.Repr(), "<console width=80 None>"; got != want {
		t.Fatalf("Repr = %q, want %q", got, want)
	}
}

func TestConsoleLineValidationAndRuleValidation(t *testing.T) {
	console, _ := exportTestConsole()
	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("Line(-1) did not panic")
			}
		}()
		console.Line(-1)
	}()
	func() {
		defer func() {
			recovered, ok := recover().(*ConsoleError)
			if !ok || recovered.Error() != "'characters' argument must have a cell width of at least 1" {
				t.Fatalf("Rule characters panic = %v", recovered)
			}
		}()
		console.RuleWith("x", WithConsoleRuleCharacters(""))
	}()
	func() {
		defer func() {
			recovered, ok := recover().(*ConsoleError)
			if !ok || !strings.Contains(recovered.Error(), "invalid value for align") {
				t.Fatalf("Rule align panic = %v", recovered)
			}
		}()
		console.RuleWith("x", WithConsoleRuleAlign(AlignMethod("middle")))
	}()
}

func TestConsoleRuleExtraOptions(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(20), WithColorSystem(nil))
	console.RuleWith("Hi", WithConsoleRuleStyle("red"), WithConsoleRuleEnd("!"))
	// Like Python's Rule(title, end="!"), the end string overflows the
	// full-width rule line and is cropped.
	if got, want := buffer.String(), "──────── Hi ────────"; got != want {
		t.Fatalf("RuleWith style/end = %q, want %q", got, want)
	}
}

func TestConsoleInspect(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(60), WithColorSystem(nil))
	console.Inspect(map[string]any{"alpha": 1})
	if got := buffer.String(); !strings.Contains(got, "alpha") || !strings.Contains(got, "1") {
		t.Fatalf("Inspect output = %q", got)
	}
}

func TestConsolePrintJSONOptions(t *testing.T) {
	console, buffer := exportTestConsole()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{"emoji": "💩"}), WithPrintJSONEnsureASCII(true), WithPrintJSONHighlight(false))
	want := "{\n  \"emoji\": \"\\ud83d\\udca9\"\n}\n"
	if got := buffer.String(); got != want {
		t.Fatalf("ensure ascii = %q, want %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{"b": 2, "a": 1}), WithPrintJSONSortKeys(true), WithPrintJSONHighlight(false))
	want = "{\n  \"a\": 1,\n  \"b\": 2\n}\n"
	if got := buffer.String(); got != want {
		t.Fatalf("sort keys = %q, want %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{"v": complex(1, 2)}), WithPrintJSONHighlight(false), WithPrintJSONDefault(func(any) any { return "C" }))
	want = "{\n  \"v\": \"C\"\n}\n"
	if got := buffer.String(); got != want {
		t.Fatalf("default = %q, want %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData([]any{math.NaN(), math.Inf(1), math.Inf(-1)}), WithPrintJSONHighlight(false), WithPrintJSONIndent(nil))
	if got, want := buffer.String(), "[NaN, Infinity, -Infinity]\n"; got != want {
		t.Fatalf("nan = %q, want %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[int]string{2: "b", 1: "a"}), WithPrintJSONHighlight(false), WithPrintJSONIndent(nil))
	if got, want := buffer.String(), "{\"1\": \"a\", \"2\": \"b\"}\n"; got != want {
		t.Fatalf("int keys = %q, want %q", got, want)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData([]any{}), WithPrintJSONHighlight(false), WithPrintJSONIndent(4))
	if got := buffer.String(); got != "[]\n" {
		t.Fatalf("empty array = %q", got)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{}), WithPrintJSONHighlight(false), WithPrintJSONIndent(4))
	if got := buffer.String(); got != "{}\n" {
		t.Fatalf("empty object = %q", got)
	}
	buffer.Reset()
	console.PrintJSON(nil, WithPrintJSONData(map[string]any{"a": []any{1, 2}}), WithPrintJSONHighlight(false), WithPrintJSONIndent("  "))
	if got, want := buffer.String(), "{\n  \"a\": [\n    1,\n    2\n  ]\n}\n"; got != want {
		t.Fatalf("string indent = %q, want %q", got, want)
	}
}

func TestConsolePrintJSONErrors(t *testing.T) {
	console, _ := exportTestConsole()
	cases := []struct {
		name string
		fn   func()
		want string
	}{
		{"non string", func() { console.PrintJSON(42) }, "ConsoleError"},
		{"bad json", func() { console.PrintJSON("{invalid}") }, "JSONDecodeError"},
		{"extra data", func() { console.PrintJSON("1 2") }, "JSONDecodeError"},
		{"not compliant", func() {
			console.PrintJSON(nil, WithPrintJSONData(math.NaN()), WithPrintJSONAllowNaN(false))
		}, "JSONEncodeError"},
		{"circular", func() {
			cycle := map[string]any{}
			cycle["self"] = cycle
			console.PrintJSON(nil, WithPrintJSONData(cycle))
		}, "JSONEncodeError"},
		{"bad key", func() {
			console.PrintJSON(nil, WithPrintJSONData(map[struct{ X int }]any{{1}: 2}))
		}, "JSONEncodeError"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					t.Fatalf("%s did not panic", tc.name)
					return
				}
				var got string
				switch recovered.(type) {
				case *ConsoleError:
					got = "ConsoleError"
				case *JSONDecodeError:
					got = "JSONDecodeError"
				case *JSONEncodeError:
					got = "JSONEncodeError"
				default:
					t.Fatalf("%s panic = %T", tc.name, recovered)
				}
				if got != tc.want {
					t.Fatalf("%s panic = %s, want %s", tc.name, got, tc.want)
				}
			}()
			tc.fn()
		})
	}
}

func TestConsolePrintJSONSkipKeys(t *testing.T) {
	console, buffer := exportTestConsole()
	console.PrintJSON(nil, WithPrintJSONData(map[struct{ X int }]any{{1}: 2}), WithPrintJSONSkipKeys(true), WithPrintJSONHighlight(false), WithPrintJSONIndent(nil))
	if got := buffer.String(); got != "{}\n" {
		t.Fatalf("skip keys = %q", got)
	}
}

func TestConsolePrintJSONStructDefault(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	console, buffer := exportTestConsole()
	console.PrintJSON(nil, WithPrintJSONData(sample{Name: "a", Age: 2}), WithPrintJSONHighlight(false), WithPrintJSONSortKeys(true))
	want := "{\n  \"age\": 2,\n  \"name\": \"a\"\n}\n"
	if got := buffer.String(); got != want {
		t.Fatalf("struct json = %q, want %q", got, want)
	}
}

func TestConsoleStrftime(t *testing.T) {
	value := time.Date(2026, 3, 5, 14, 7, 9, 123456000, time.UTC)
	cases := map[string]string{
		"%Y-%m-%d %H:%M:%S": "2026-03-05 14:07:09",
		"%f":                "123456",
		"%j":                "064",
		"%a %A %b %B":       "Thu Thursday Mar March",
		"%I %p %y":          "02 PM 26",
		"%Z|%z":             "|",
		"%%":                "%",
		"%c":                "Thu Mar  5 14:07:09 2026",
		"%x":                "03/05/26",
		"%X":                "14:07:09",
		"%U %W %w %u":       "09 09 4 4",
		"%G-%V-%g":          "2026-10-26",
		"%C %D %F %R %T":    "20 03/05/26 2026-03-05 14:07 14:07:09",
		"%h %r":             "Mar 02:07:09 PM",
		"%e":                " 5",
		"%-d/%-m":           "5/3",
		"%n%t":              "\n\t",
		"unknown %Q":        "unknown %Q",
		"trailing %":        "trailing %",
	}
	for format, want := range cases {
		if got := consoleStrftime(value, format); got != want {
			t.Errorf("consoleStrftime(%q) = %q, want %q", format, got, want)
		}
	}
}

func TestConsoleJupyterDefaults(t *testing.T) {
	console := NewConsole(WithForceJupyter(true), WithEnviron(map[string]string{}), WithFile(&bytes.Buffer{}))
	if !console.IsJupyter() {
		t.Fatal("IsJupyter = false")
	}
	if size := console.Size(); size.Width != JupyterDefaultColumns || size.Height != JupyterDefaultLines {
		t.Fatalf("jupyter size = %+v", size)
	}
	console = NewConsole(WithForceJupyter(true), WithEnviron(map[string]string{"JUPYTER_COLUMNS": "90", "JUPYTER_LINES": "40"}), WithFile(&bytes.Buffer{}))
	if size := console.Size(); size.Width != 90 || size.Height != 40 {
		t.Fatalf("jupyter env size = %+v", size)
	}
}

func TestConsoleOptionsExtraOptions(t *testing.T) {
	options := ConsoleOptions{
		Size: Size{Width: 80, Height: 25}, MaxHeight: 25,
		MinWidth: 10, MaxWidth: 20, IsTerminal: false, Encoding: "utf-8",
	}
	markup := false
	updated := options.Update(WithOptionsMarkup(&markup))
	if updated.Markup == nil || *updated.Markup != false {
		t.Fatalf("markup option = %+v", updated.Markup)
	}
	height := 7
	updated = options.Update(WithOptionsHeight(&height))
	if updated.Height == nil || *updated.Height != 7 || updated.MaxHeight != 7 {
		t.Fatalf("height option = %+v max=%d", updated.Height, updated.MaxHeight)
	}
	updated = options.Update(WithOptionsMarkup(nil), WithOptionsHeight(nil), nil)
	if updated.Markup != options.Markup || updated.Height != options.Height {
		t.Fatalf("nil options changed values")
	}
}

func TestConsoleSetSizeAndDimensions(t *testing.T) {
	console, _ := exportTestConsole()
	console.SetWidth(30)
	if console.Width() != 30 {
		t.Fatalf("Width = %d", console.Width())
	}
	console.SetHeight(9)
	if console.Height() != 9 {
		t.Fatalf("Height = %d", console.Height())
	}
	console.SetSize(40, 12)
	if size := console.Size(); size.Width != 40 || size.Height != 12 {
		t.Fatalf("Size = %+v", size)
	}
	if stack := console.ThemeStack(); stack == nil {
		t.Fatal("ThemeStack returned nil")
	}
}

func TestConsoleOptionsMarkupField(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(20), WithColorSystem(nil))
	options := console.Options()
	markup := false
	options.Markup = &markup
	lines := console.RenderLines("[red]hi", &options)
	if got := segmentsText(lines); got != "[red]hi             " {
		t.Fatalf("render lines with options markup false = %q", got)
	}
	_ = buffer
}

func segmentsText(lines [][]Segment) string {
	var builder strings.Builder
	for _, line := range lines {
		for _, segment := range line {
			builder.WriteString(segment.Text)
		}
		builder.WriteByte('\n')
	}
	return strings.TrimSuffix(builder.String(), "\n")
}

type exportTestRepr struct{}

func (exportTestRepr) Repr() string { return "CUSTOM-REPR" }

type exportTestStringer struct{}

func (exportTestStringer) String() string { return "STRINGER" }

func TestConsoleExpandablePretty(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(80), WithColorSystem(nil), WithHighlight(false))
	value := 3
	sample := struct {
		Name string
		Age  int
	}{Name: "x", Age: 2}
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"slice", []any{1, "a"}, "[1, 'a']\n"},
		{"array", [2]int{1, 2}, "[1, 2]\n"},
		{"map", map[string]any{"a": 1}, "{'a': 1}\n"},
		{"map sorted", map[string]any{"b": 2, "a": 1}, "{'a': 1, 'b': 2}\n"},
		{"struct", sample, "struct { Name string; Age int }(Name='x', Age=2)\n"},
		{"pointer", &value, "3\n"},
		{"bytes", []byte("hi"), "b'hi'\n"},
		{"repr", exportTestRepr{}, "CUSTOM-REPR\n"},
		{"stringer", exportTestStringer{}, "STRINGER\n"},
		{"nil map", map[string]int(nil), "{}\n"},
		{"nil pointer", (*int)(nil), "None\n"},
		{"nil slice", []int(nil), "[]\n"},
		{"error", errors.New("boom"), "boom\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buffer.Reset()
			console.Print(tc.value)
			got := buffer.String()
			if got != tc.want {
				t.Fatalf("Print(%T) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestConsoleMeasureHelpers(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(80))
	options := console.Options()

	// A LogRender produces a table grid; measuring it reports the column widths.
	logRender := NewLogRender(WithLogRenderShowTime(false), WithLogRenderShowPath(false))
	row := logRender.Render(console, []RenderableType{NewText("x")})
	if got := row.Measure(console, options); got.Minimum != 1 || got.Maximum != 1 {
		t.Fatalf("log table measure = %+v", got)
	}
	rule := NewRule("Hello")
	if got := rule.Measure(console, options); got.Minimum != 1 || got.Maximum != 1 {
		t.Fatalf("rule measure = %+v", got)
	}
	align := NewAlign(NewText("hello"), AlignCenter)
	if got := align.Measure(console, options); got.Minimum != 5 || got.Maximum != 5 {
		t.Fatalf("align measure = %+v", got)
	}
	width := 4
	constrain := Constrain{Renderable: NewText("hello"), Width: &width}
	if got := constrain.Measure(console, options); got.Maximum > 4 {
		t.Fatalf("constrain measure = %+v", got)
	}
	if got := (Constrain{Renderable: NewText("hello")}).Measure(console, options); got.Maximum != 5 {
		t.Fatalf("constrain without width measure = %+v", got)
	}
}

func TestConsoleRuleASCII(t *testing.T) {
	if !consoleIsASCII("abc-") || consoleIsASCII("a─b") {
		t.Fatal("consoleIsASCII mismatch")
	}
	console, _ := exportTestConsole(WithWidth(20), WithColorSystem(nil))
	options := console.Options()
	options.Encoding = "ascii"
	rule := NewRule("Hi")
	segments := console.Render(rule, &options)
	var builder strings.Builder
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	if got, want := builder.String(), "-------- Hi --------\n"; got != want {
		t.Fatalf("ascii rule = %q, want %q", got, want)
	}
}

func TestConsoleJSONEncodingEdgeCases(t *testing.T) {
	cases := []struct {
		value any
		opts  []ConsolePrintJSONOption
		want  string
	}{
		{[]any{0, -3, 2.5, "a\"b\\c", "\b\f\n\r\t", "\x01"}, []ConsolePrintJSONOption{WithPrintJSONHighlight(false), WithPrintJSONIndent(nil)}, "[0, -3, 2.5, \"a\\\"b\\\\c\", \"\\b\\f\\n\\r\\t\", \"\\u0001\"]\n"},
		{map[any]string{true: "t", 1.5: "f", nil: "n"}, []ConsolePrintJSONOption{WithPrintJSONHighlight(false), WithPrintJSONIndent(nil)}, "{\"1.5\": \"f\", \"null\": \"n\", \"true\": \"t\"}\n"},
		{[]any{int8(1), int16(2), int32(3), int64(4), uint(5), uint8(6), uint16(7), uint32(8), uint64(9), float32(1.5)}, []ConsolePrintJSONOption{WithPrintJSONHighlight(false), WithPrintJSONIndent(nil)}, "[1, 2, 3, 4, 5, 6, 7, 8, 9, 1.5]\n"},
		{[]any{"é", "💩"}, []ConsolePrintJSONOption{WithPrintJSONHighlight(false), WithPrintJSONIndent(nil), WithPrintJSONEnsureASCII(true)}, "[\"\\u00e9\", \"\\ud83d\\udca9\"]\n"},
		{[]any{"é", "💩"}, []ConsolePrintJSONOption{WithPrintJSONHighlight(false), WithPrintJSONIndent(nil)}, "[\"é\", \"💩\"]\n"},
	}
	for index, tc := range cases {
		console, buffer := exportTestConsole()
		console.PrintJSON(nil, append([]ConsolePrintJSONOption{WithPrintJSONData(tc.value)}, tc.opts...)...)
		if got := buffer.String(); got != tc.want {
			t.Errorf("case %d: got %q, want %q", index, got, tc.want)
		}
	}
}

func TestConsoleLogNarrowTable(t *testing.T) {
	// A narrow log row with a long non-wrapping path forces the table column
	// widths to be collapsed and cropped. The expected output is the Python
	// oracle output for LogRender(show_time=True, show_path=True,
	// time_format="TIME").
	console, buffer := exportTestConsole(WithWidth(12), WithColorSystem(nil))
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	logRender := NewLogRender(
		WithLogRenderShowTime(true),
		WithLogRenderShowPath(true),
		WithLogRenderTimeFormat("TIME"),
	)
	row := logRender.Render(console, []RenderableType{NewText("message")},
		WithLogRenderCallTime(fixed),
		WithLogRenderCallPath("a-very-long-path-name.go"),
		WithLogRenderCallLineNo(123),
	)
	console.Print(row)
	want := "TIME m a-ve…\n     e      \n     s      \n     s      \n     a      \n     g      \n     e      \n"
	if got := buffer.String(); got != want {
		t.Fatalf("narrow log row = %q, want %q", got, want)
	}
}

func TestConsoleLogRowMeasure(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(40))
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	logRender := NewLogRender(WithLogRenderShowTime(false), WithLogRenderShowPath(false))
	row := logRender.Render(console, []RenderableType{NewText("x")}, WithLogRenderCallTime(fixed))
	if got := row.Measure(console, console.Options()); got.Minimum != 1 || got.Maximum != 1 {
		t.Fatalf("log row measure = %+v, want 1/1", got)
	}
}

func TestConsoleExportSVGTheme(t *testing.T) {
	console, _ := exportTestConsole(WithRecord(true), WithWidth(20))
	console.Print("[red]x")
	svg := console.ExportSVG(WithExportSVGTheme(Monokai), WithExportSVGUniqueID("themeid"))
	if !strings.Contains(svg, `fill: #f4005f`) {
		t.Fatalf("custom SVG theme red style missing: %s", svg)
	}
	if !strings.Contains(svg, `fill="#0c0c0c"`) {
		t.Fatalf("custom SVG theme background missing: %s", svg)
	}
	if got := svgStringify(int64(7)); got != "7" {
		t.Fatalf("svgStringify(int64) = %q", got)
	}
	if got := svgStringify(true); got != "True" {
		t.Fatalf("svgStringify(bool) = %q", got)
	}
	if got := svgStringify(float32(1.5)); got != "1.5" {
		t.Fatalf("svgStringify(float32) = %q", got)
	}
	if got := formatPythonG(121.0); got != "121" {
		t.Fatalf("formatPythonG(121.0) = %q", got)
	}
}

func TestConsoleJSONIndentVariants(t *testing.T) {
	value := map[string]any{"a": 1}
	if got := NewJSONFromData(value, WithJSONIndent(int64(2))).Text.Plain(); got != "{\n  \"a\": 1\n}" {
		t.Fatalf("int64 indent = %q", got)
	}
	if got := NewJSONFromData(value, WithJSONIndent(-1)).Text.Plain(); got != "{\n\"a\": 1\n}" {
		t.Fatalf("negative indent = %q", got)
	}
	if got := NewJSONFromData(value, WithJSONIndent(1.5)).Text.Plain(); got != "{\"a\": 1}" {
		t.Fatalf("unsupported indent = %q", got)
	}
}

func TestConsoleInputPromptTruthiness(t *testing.T) {
	cases := []struct {
		name   string
		prompt RenderableType
		want   string
	}{
		{"nil", nil, ""},
		{"empty string", "", ""},
		{"false", false, ""},
		{"empty text", NewText(""), ""},
		{"nil text", (*Text)(nil), ""},
		{"text", NewText("prompt"), "prompt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := exportTestConsole(WithColorSystem(nil))
			if _, err := console.Input(tc.prompt, WithInputStream(strings.NewReader("v\n"))); err != nil {
				t.Fatal(err)
			}
			if got := buffer.String(); got != tc.want {
				t.Fatalf("prompt output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConsoleUpdateScreenLinesRequiresAltScreen(t *testing.T) {
	console, _ := exportTestConsole()
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("UpdateScreenLines without alt screen did not panic")
		} else if _, ok := recovered.(*NoAltScreen); !ok {
			t.Fatalf("panic = %T", recovered)
		}
	}()
	console.UpdateScreenLines([][]Segment{}, 0, 0)
}

func TestConsoleRenderAlignVariants(t *testing.T) {
	console, _ := exportTestConsole(WithWidth(10), WithColorSystem(nil))
	align := NewAlign(NewText("x"), AlignCenter, WithAlignStyle("red"))
	segments := console.Render(align, nil)
	if len(segments) == 0 {
		t.Fatal("align render returned no segments")
	}
	align = NewAlign(NewText("x"), AlignLeft,
		WithAlignStyle(Style{}),
		WithAlignWidth(3),
		WithAlignHeight(2),
		WithAlignVertical(VerticalAlignMiddle),
	)
	segments = console.Render(align, nil)
	var plain strings.Builder
	for _, segment := range segments {
		plain.WriteString(segment.Text)
	}
	if !strings.Contains(plain.String(), "x") {
		t.Fatalf("align variants output = %q", plain.String())
	}
}

func TestConsoleDetectLegacyAlias(t *testing.T) {
	if detectLegacyWindows() != DetectLegacyWindows() {
		t.Fatal("detectLegacyWindows alias differs from DetectLegacyWindows")
	}
}

func TestConsoleStatus(t *testing.T) {
	console, buffer := exportTestConsole(WithColorSystem(nil), WithWidth(40))
	console.GetTime = func() float64 { return 0 }
	status := console.Status("working")
	if status.Console() != console {
		t.Fatal("status console mismatch")
	}
	if status.SpinnerStyle != "status.spinner" || status.Speed != 1.0 {
		t.Fatalf("status defaults = style %v speed %v", status.SpinnerStyle, status.Speed)
	}
	if status.Renderable() == nil {
		t.Fatal("Renderable() = nil")
	}
	console.Print(status)
	if got, want := buffer.String(), "⠋ working\n"; got != want {
		t.Fatalf("status render = %q, want %q", got, want)
	}
	buffer.Reset()
	status.Update("next")
	console.Print(status)
	if got, want := buffer.String(), "⠋ next\n"; got != want {
		t.Fatalf("updated status render = %q, want %q", got, want)
	}
	buffer.Reset()
	status.Update("other", WithStatusUpdateSpinner("line"), WithStatusUpdateSpinnerStyle("red"), WithStatusUpdateSpeed(2.0))
	if status.SpinnerStyle != "red" || status.Speed != 2.0 {
		t.Fatalf("updated status fields = %v %v", status.SpinnerStyle, status.Speed)
	}
	console.Print(status)
	if got := buffer.String(); !strings.Contains(got, "- other") {
		t.Fatalf("line spinner render = %q", got)
	}
	buffer.Reset()
	status.Update(nil)
	console.Print(status)
	if got := buffer.String(); !strings.Contains(got, "other") {
		t.Fatalf("nil status update changed text: %q", got)
	}
	if got := status.Measure(console, console.Options()).Maximum; got != 7 {
		t.Fatalf("status measure = %d, want 7", got)
	}
}

func TestConsoleStatusLifecycle(t *testing.T) {
	console, _ := exportTestConsole()
	status := console.Status("working")
	status.Start()
	status.Start() // idempotent
	if len(console.liveStack) != 1 {
		t.Fatalf("live stack length = %d, want 1", len(console.liveStack))
	}
	status.Stop()
	status.Stop()
	if len(console.liveStack) != 0 {
		t.Fatalf("live stack length = %d, want 0", len(console.liveStack))
	}
	if entered := status.Enter(); entered != status {
		t.Fatal("Enter returned a different status")
	}
	if len(console.liveStack) != 1 {
		t.Fatal("Enter did not register live status")
	}
	status.Exit()
	if len(console.liveStack) != 0 {
		t.Fatal("Exit did not clear live status")
	}
}

func TestConsoleStatusOptionsAndRenderables(t *testing.T) {
	console, buffer := exportTestConsole(WithColorSystem(nil), WithWidth(40), WithGetTime(func() float64 { return 0 }))
	status := NewStatus("x", WithStatusConsole(console), WithStatusSpinner("simpleDots"), WithStatusSpinnerStyle("blue"), WithStatusSpeed(3), WithStatusRefreshPerSecond(20))
	if status.SpinnerStyle != "blue" || status.Speed != 3 {
		t.Fatalf("status options = %v %v", status.SpinnerStyle, status.Speed)
	}
	if got, want := console.Capture(func() { console.Print(status) }), ".   x\n"; got != want {
		t.Fatalf("simpleDots status = %q, want %q", got, want)
	}
	textStatus := console.Status(NewText("from-text"))
	console.Print(textStatus)
	if got := buffer.String(); !strings.Contains(got, "⠋ from-text") {
		t.Fatalf("Text status render = %q", buffer.String())
	}
	renderableStatus := console.Status(NewLine{Count: 1})
	if out := console.Capture(func() { console.Print(renderableStatus) }); !strings.Contains(out, "⠋") {
		t.Fatalf("renderable status output = %q", out)
	}
	if got := renderableStatus.Measure(console, console.Options()).Maximum; got <= 1 {
		t.Fatalf("renderable status measure = %d", got)
	}
}

func TestConsoleStatusUnknownSpinner(t *testing.T) {
	for name, fn := range map[string]func(){
		"new": func() { NewStatus("x", WithStatusSpinner("does-not-exist")) },
		"update": func() {
			status := NewStatus("x", WithStatusConsole(NewConsole(WithFile(&bytes.Buffer{}))))
			status.Update("y", WithStatusUpdateSpinner("does-not-exist"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered == nil {
					t.Fatal("unknown spinner did not panic")
				}
			}()
			fn()
		})
	}
}

func TestConsoleStatusSpinnerFrameProgress(t *testing.T) {
	now := 0.0
	console, buffer := exportTestConsole(WithColorSystem(nil), WithWidth(40))
	console.GetTime = func() float64 { return now }
	status := console.Status("spin")
	console.Print(status)
	if got := buffer.String(); got != "⠋ spin\n" {
		t.Fatalf("first frame = %q", got)
	}
	buffer.Reset()
	now = 0.1 // dots interval is 80ms
	console.Print(status)
	if got := buffer.String(); got != "⠙ spin\n" {
		t.Fatalf("second frame = %q", got)
	}
}

func TestConsolePrintException(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(40), WithColorSystem(nil))
	func() {
		defer func() {
			recovered, ok := recover().(*ConsoleError)
			if !ok || recovered.Error() != "Value for 'trace' required if not called in except: block" {
				t.Fatalf("PrintException panic = %v", recovered)
			}
		}()
		console.PrintException()
	}()
	err := errors.New("boom")
	console.PrintException(
		WithPrintExceptionError(err),
		WithPrintExceptionWidth(30),
		WithPrintExceptionExtraLines(5),
		WithPrintExceptionTheme("monokai"),
		WithPrintExceptionWordWrap(true),
		WithPrintExceptionShowLocals(true),
		WithPrintExceptionSuppress("mod"),
		WithPrintExceptionMaxFrames(10),
	)
	if got := buffer.String(); !strings.Contains(got, "boom") {
		t.Fatalf("PrintException output = %q", got)
	}
}

func TestConsoleStatusStyledOracle(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(30))
	console.GetTime = func() float64 { return 0 }
	status := console.Status("working")
	console.Print(status)
	if got, want := buffer.String(), "\x1b[32m⠋\x1b[0m working\n"; got != want {
		t.Fatalf("styled status = %q, want %q", got, want)
	}
	buffer.Reset()
	status.Update("next", WithStatusUpdateSpinner("line"))
	console.Print(status)
	if got, want := buffer.String(), "\x1b[32m-\x1b[0m next\n"; got != want {
		t.Fatalf("updated styled status = %q, want %q", got, want)
	}
}

func TestConsoleLogWithCallerPath(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(100), WithLogTimeFormat("TIME"))
	_, _, line, _ := runtime.Caller(0)
	console.LogWith([]any{"foo"})
	got := buffer.String()
	lineText := strconv.Itoa(line + 1)
	if !strings.Contains(got, "export_test.go") || !strings.Contains(got, lineText) {
		t.Fatalf("LogWith caller path missing line %s: %q", lineText, got)
	}
}

func TestConsoleScreenOptionalArguments(t *testing.T) {
	console, _ := exportTestConsole(WithColorSystem(nil), WithForceTerminal(true), WithForceInteractive(true))
	for name, args := range map[string][]any{
		"none":           nil,
		"bool":           {false},
		"style":          {"blue"},
		"bool and nil":   {true, nil},
		"bool and style": {true, "blue"},
	} {
		t.Run(name, func(t *testing.T) {
			captured := console.Capture(func() {
				ctx := console.Screen(args...)
				ctx.Enter()
				console.Print("x")
				ctx.Exit()
			})
			if !strings.Contains(captured, "\x1b[?1049h") || !strings.Contains(captured, "\x1b[?1049l") {
				t.Fatalf("screen capture = %q", captured)
			}
		})
	}
	for name, args := range map[string][]any{
		"bad bool": {1, nil},
		"too many": {true, nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("Screen did not panic")
				}
			}()
			console.Screen(args...)
		})
	}
}

func TestConsolePagerOptionalArguments(t *testing.T) {
	console, _ := exportTestConsole()
	var content string
	pager := PagerFunc(func(value string) { content = value })
	ctx := console.Pager(pager, false, false)
	ctx.Enter()
	console.Print("x")
	ctx.Exit()
	if content != "x\n" {
		t.Fatalf("pager content = %q", content)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("Pager with bad pager did not panic")
			}
		}()
		console.Pager("not a pager")
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("Pager with bad styles did not panic")
			}
		}()
		console.Pager(pager, "no")
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("Pager with bad links did not panic")
			}
		}()
		console.Pager(pager, false, "no")
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("Pager with too many args did not panic")
			}
		}()
		console.Pager(pager, false, false, true)
	}()
}

func TestConsolePrintExceptionDirectError(t *testing.T) {
	console, buffer := exportTestConsole(WithWidth(80), WithColorSystem(nil))
	console.PrintException(errors.New("direct boom"))
	if got := buffer.String(); !strings.Contains(got, "direct boom") {
		t.Fatalf("PrintException(err) output = %q", got)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("PrintException with unsupported argument did not panic")
			}
		}()
		console.PrintException(42)
	}()
}

func TestConsoleTruthyNumericAndContainers(t *testing.T) {
	cases := map[string]bool{
		"nil": false, "": false, "x": true, "zero": false, "one": true,
		"slice empty": false, "slice": true, "map empty": false, "map": true,
	}
	values := map[string]any{
		"nil": nil, "": "", "x": "x", "zero": 0, "one": 1,
		"slice empty": []int{}, "slice": []int{1}, "map empty": map[string]int{}, "map": map[string]int{"a": 1},
	}
	for name, want := range cases {
		if got := consoleTruthy(values[name]); got != want {
			t.Errorf("consoleTruthy(%s) = %v, want %v", name, got, want)
		}
	}
}
