package richtest

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/exportformat"
	"github.com/chhongzh/go-rich/filesize"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/json"
	layoutpkg "github.com/chhongzh/go-rich/layout"
	pagerpkg "github.com/chhongzh/go-rich/pager"
	spinnerpkg "github.com/chhongzh/go-rich/spinner"
)

func edgeConsole(width int, opts ...consolepkg.ConsoleOption) (*consolepkg.Console, *bytes.Buffer) {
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

// TestEdgeLayoutTreeMeasure checks Layout.Tree measurement against Python:
//
//	layout = Layout(name="root")
//	layout.split_row(Layout("foo"), Layout("bar", visible=False))
//	console.measure(layout.tree)  # Measurement(minimum=21, maximum=21)
func TestEdgeLayoutTreeMeasure(t *testing.T) {
	layout := layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("root"))
	layout.SplitRow(layoutpkg.NewLayout("foo"), layoutpkg.NewLayout("bar", layoutpkg.WithLayoutVisible(false)))
	console, _ := edgeConsole(60)
	got := console.Measure(layout.Tree(), nil)
	if got != (core.Measurement{Minimum: 21, Maximum: 21}) {
		t.Fatalf("Measure(Layout.Tree()) = %v, want {21 21}", got)
	}
}

func TestEdgeLayoutErrorsAndTruthiness(t *testing.T) {
	var nilError *layoutpkg.LayoutError
	if got := nilError.Error(); got != "" {
		t.Errorf("nil LayoutError.Error() = %q, want empty", got)
	}
	layoutError := &layoutpkg.LayoutError{Message: "boom"}
	if got := layoutError.Error(); got != "boom" {
		t.Errorf("LayoutError.Error() = %q", got)
	}
	noSplitter := &layoutpkg.NoSplitter{LayoutError: *layoutError}
	if got := noSplitter.Error(); got != "boom" {
		t.Errorf("NoSplitter.Error() = %q", got)
	}
	if unwrapped, ok := errors.AsType[*layoutpkg.LayoutError](noSplitter.Unwrap()); !ok || unwrapped.Message != "boom" {
		t.Errorf("NoSplitter.Unwrap() = %#v", noSplitter.Unwrap())
	}

	// Falsy renderables become placeholders; truthy ones are kept.
	if _, ok := layoutpkg.NewLayout("").Renderable().(*layoutpkg.LayoutPlaceholder); !ok {
		t.Errorf("NewLayout(\"\").Renderable() = %T, want *layoutPlaceholder", layoutpkg.NewLayout("").Renderable())
	}
	if _, ok := layoutpkg.NewLayout(core.NewText("")).Renderable().(*layoutpkg.LayoutPlaceholder); !ok {
		t.Errorf("NewLayout(NewText(\"\")) should use a placeholder")
	}
	if _, ok := layoutpkg.NewLayout(core.NewText("x")).Renderable().(*layoutpkg.LayoutPlaceholder); ok {
		t.Errorf("NewLayout(NewText(\"x\")) should keep the text")
	}
	if got, ok := layoutpkg.NewLayout("x").Renderable().(string); !ok || got != "x" {
		t.Errorf("NewLayout(\"x\").Renderable() = %#v", layoutpkg.NewLayout("x").Renderable())
	}

	// AddSplit accepts both layouts and plain renderables.
	parent := layoutpkg.NewLayout(nil)
	parent.AddSplit(layoutpkg.NewLayout("a"), "b")
	if children := parent.Children(); len(children) != 2 {
		t.Fatalf("AddSplit children = %d, want 2", len(children))
	} else if got, ok := children[1].Renderable().(string); !ok || got != "b" {
		t.Errorf("AddSplit wrapped renderable = %#v", children[1].Renderable())
	}
}

func TestEdgeJSONZeroValue(t *testing.T) {
	var zero json.JSON
	if zero.Rich() != nil {
		t.Errorf("zero JSON.Rich() = %#v, want nil", zero.Rich())
	}
	console, _ := edgeConsole(40)
	if segments := zero.Render(console, console.Options()); segments != nil {
		t.Errorf("zero JSON.Render() = %#v, want nil", segments)
	}
	parsed := json.NewJSON(`{"a": 1}`)
	if rich := parsed.Rich(); rich == nil {
		t.Fatal("JSON.Rich() = nil, want the highlighted text")
	} else if text, ok := rich.(*core.Text); !ok || text.Plain() != "{\n  \"a\": 1\n}" {
		t.Errorf("JSON.Rich() = %#v", rich)
	}
}

func TestEdgeSpinnerEmptyTextAndMeasure(t *testing.T) {
	cases := []struct {
		name string
		text geometry.RenderableType
		want string
	}{
		{"nil", nil, "⠋\n"},
		{"empty_string", "", "⠋\n"},
		{"empty_text", core.NewText(""), "⠋\n"},
		{"text", "hi", "⠋ hi\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := edgeConsole(40, consolepkg.WithGetTime(func() float64 { return 0 }))
			console.Print(spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText(tc.text)))
			if got := buffer.String(); got != tc.want {
				t.Fatalf("spinner = %q, want %q", got, tc.want)
			}
		})
	}

	console, _ := edgeConsole(40)
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText("hi"))
	if got := spinner.Measure(console, console.Options()); got.Maximum != 4 || got.Minimum < 1 {
		t.Errorf("Spinner.Measure = %v", got)
	}
	// A nil console falls back to the global console.
	if got := spinner.Measure(nil, console.Options()); got.Maximum != 4 {
		t.Errorf("Spinner.Measure(nil) = %v, want maximum 4", got)
	}
	if segments := spinner.Render(nil, console.Options()); len(segments) == 0 {
		t.Errorf("Spinner.Render(nil) returned no segments")
	}
}

func TestEdgeNullFileAndEllipsis(t *testing.T) {
	file := consolepkg.NullFile{}
	file.Writelines([]string{"a", "b"})
	file.Exit()
	if got := file.Iter(); len(got) != 1 || got[0] != "" {
		t.Errorf("NullFile.Iter() = %#v", got)
	}
	if got := file.Next(); got != "" {
		t.Errorf("NullFile.Next() = %q", got)
	}
	if file.Enter() == nil {
		t.Errorf("NullFile.Enter() returned nil")
	}
	if got := core.Ellipsis.String(); got != "Ellipsis" {
		t.Errorf("Ellipsis.String() = %q, want Ellipsis", got)
	}
}

func TestEdgeExportTemplateErrors(t *testing.T) {
	cases := []struct {
		template string
		want     string
	}{
		{"{", "Single '{' encountered in format string"},
		{"}", "Single '}' encountered in format string"},
		{"{}", "empty replacement field"},
		{"{missing}", "unknown export template field \"missing\""},
		{"{a!}", "expected conversion after '!'"},
		{"{a!sx}", "expected ':' after conversion specifier"},
		{"{a.b}", "attribute and item access are not supported in export templates: a.b"},
	}
	for _, tc := range cases {
		func() {
			defer func() {
				recovered := recover()
				err, ok := recovered.(*exportformat.ExportTemplateError)
				if !ok {
					t.Fatalf("FormatExportTemplate(%q) panic = %T, want *exportTemplateError", tc.template, recovered)
				}
				if err.Error() != tc.want {
					t.Errorf("FormatExportTemplate(%q) error = %q, want %q", tc.template, err.Error(), tc.want)
				}
			}()
			exportformat.FormatExportTemplate(tc.template, map[string]any{"a": 1})
		}()
	}
}

func TestEdgeSystemPagerFallback(t *testing.T) {
	var buffer bytes.Buffer
	pager := pagerpkg.NewSystemPager()
	pager.Output = &buffer
	pager.Show("paged content\n")
	if got := buffer.String(); got != "paged content\n" {
		t.Fatalf("SystemPager.Show = %q", got)
	}

	// A command with arguments is parsed into fields.
	pager.Command = "less -R"
	if got := strings.Join(pager.PagerCommand(), " "); got != "less -R" {
		t.Fatalf("pagerCommand = %q", got)
	}
	pager.Command = "   "
	if got := pager.PagerCommand(); got != nil {
		t.Fatalf("pagerCommand for blank command = %#v, want nil", got)
	}
}

func TestEdgeFilesizeNumericKinds(t *testing.T) {
	cases := []struct {
		size any
		want string
	}{
		{uint64(1500000), "1.5 MB"},
		{uint64(999), "999 bytes"},
		{12.5, "12.5 bytes"},
		{0.5, "0.5 bytes"},
		{999.9, "999.9 bytes"},
		{float64(1000000), "1.0 MB"},
		{uint64(1234567890), "1.2 GB"},
	}
	for _, tc := range cases {
		if got := filesize.Decimal(tc.size); got != tc.want {
			t.Errorf("Decimal(%#v) = %q, want %q", tc.size, got, tc.want)
		}
	}
}

type edgeNilConsoleRenderable struct{}

func (edgeNilConsoleRenderable) Render(core.Console, geometry.ConsoleOptions) []core.Segment {
	return []core.Segment{{Text: "R"}}
}

func TestEdgeContainersRenderWithoutConsole(t *testing.T) {
	options := geometry.ConsoleOptions{MaxWidth: 40, Size: geometry.Size{Width: 40, Height: 25}}
	segment := core.Segment{Text: "S"}
	renderables := core.NewRenderables(
		nil,
		edgeNilConsoleRenderable{},
		segment,
		&segment,
		"plain",
	)
	got := renderables.Render(nil, options)
	var text strings.Builder
	for _, item := range got {
		text.WriteString(item.Text)
	}
	if text.String() != "RSSplain\n" {
		t.Fatalf("Renderables.Render(nil) = %q, want RSSplain\n", text.String())
	}

	lines := core.NewLines(core.NewText("one"), core.NewText("two"))
	var lineText strings.Builder
	for _, item := range lines.Render(nil, options) {
		lineText.WriteString(item.Text)
	}
	if lineText.String() != "one\ntwo\n" {
		t.Fatalf("Lines.Render(nil) = %q, want one\ntwo\n", lineText.String())
	}

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("renderContainerItem with an int did not panic")
		}
	}()
	core.NewRenderables(42).Render(nil, options)
}
