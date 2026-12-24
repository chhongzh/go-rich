package rich

// Edge-case and coverage tests for the console/renderables integration.
// Expected values that come from Python rich were captured from ref/rich.

import (
	"bytes"
	"strings"
	"testing"
)

func edgeConsole(width int, opts ...ConsoleOption) (*Console, *bytes.Buffer) {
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

// TestEdgeLayoutTreeMeasure checks Layout.Tree measurement against Python:
//
//	layout = Layout(name="root")
//	layout.split_row(Layout("foo"), Layout("bar", visible=False))
//	console.measure(layout.tree)  # Measurement(minimum=21, maximum=21)
func TestEdgeLayoutTreeMeasure(t *testing.T) {
	layout := NewLayout(nil, WithLayoutName("root"))
	layout.SplitRow(NewLayout("foo"), NewLayout("bar", WithLayoutVisible(false)))
	console, _ := edgeConsole(60)
	got := console.Measure(layout.Tree(), nil)
	if got != (Measurement{Minimum: 21, Maximum: 21}) {
		t.Fatalf("Measure(Layout.Tree()) = %v, want {21 21}", got)
	}
}

func TestEdgeLayoutErrorsAndTruthiness(t *testing.T) {
	var nilError *LayoutError
	if got := nilError.Error(); got != "" {
		t.Errorf("nil LayoutError.Error() = %q, want empty", got)
	}
	layoutError := &LayoutError{Message: "boom"}
	if got := layoutError.Error(); got != "boom" {
		t.Errorf("LayoutError.Error() = %q", got)
	}
	noSplitter := &NoSplitter{LayoutError: *layoutError}
	if got := noSplitter.Error(); got != "boom" {
		t.Errorf("NoSplitter.Error() = %q", got)
	}
	if unwrapped, ok := noSplitter.Unwrap().(*LayoutError); !ok || unwrapped.Message != "boom" {
		t.Errorf("NoSplitter.Unwrap() = %#v", noSplitter.Unwrap())
	}

	// Falsy renderables become placeholders; truthy ones are kept.
	if _, ok := NewLayout("").Renderable().(*layoutPlaceholder); !ok {
		t.Errorf("NewLayout(\"\").Renderable() = %T, want *layoutPlaceholder", NewLayout("").Renderable())
	}
	if _, ok := NewLayout(NewText("")).Renderable().(*layoutPlaceholder); !ok {
		t.Errorf("NewLayout(NewText(\"\")) should use a placeholder")
	}
	if _, ok := NewLayout(NewText("x")).Renderable().(*layoutPlaceholder); ok {
		t.Errorf("NewLayout(NewText(\"x\")) should keep the text")
	}
	if got, ok := NewLayout("x").Renderable().(string); !ok || got != "x" {
		t.Errorf("NewLayout(\"x\").Renderable() = %#v", NewLayout("x").Renderable())
	}

	// AddSplit accepts both layouts and plain renderables.
	parent := NewLayout(nil)
	parent.AddSplit(NewLayout("a"), "b")
	if children := parent.Children(); len(children) != 2 {
		t.Fatalf("AddSplit children = %d, want 2", len(children))
	} else if got, ok := children[1].Renderable().(string); !ok || got != "b" {
		t.Errorf("AddSplit wrapped renderable = %#v", children[1].Renderable())
	}
}

func TestEdgeJSONZeroValue(t *testing.T) {
	var zero JSON
	if zero.Rich() != nil {
		t.Errorf("zero JSON.Rich() = %#v, want nil", zero.Rich())
	}
	console, _ := edgeConsole(40)
	if segments := zero.Render(console, console.Options()); segments != nil {
		t.Errorf("zero JSON.Render() = %#v, want nil", segments)
	}
	parsed := NewJSON(`{"a": 1}`)
	if rich := parsed.Rich(); rich == nil {
		t.Fatal("JSON.Rich() = nil, want the highlighted text")
	} else if text, ok := rich.(*Text); !ok || text.Plain() != "{\n  \"a\": 1\n}" {
		t.Errorf("JSON.Rich() = %#v", rich)
	}
}

func TestEdgeSpinnerEmptyTextAndMeasure(t *testing.T) {
	cases := []struct {
		name string
		text RenderableType
		want string
	}{
		{"nil", nil, "⠋\n"},
		{"empty_string", "", "⠋\n"},
		{"empty_text", NewText(""), "⠋\n"},
		{"text", "hi", "⠋ hi\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			console, buffer := edgeConsole(40, WithGetTime(func() float64 { return 0 }))
			console.Print(NewSpinner("dots", WithSpinnerText(tc.text)))
			if got := buffer.String(); got != tc.want {
				t.Fatalf("spinner = %q, want %q", got, tc.want)
			}
		})
	}

	console, _ := edgeConsole(40)
	spinner := NewSpinner("dots", WithSpinnerText("hi"))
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
	file := NullFile{}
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
	if got := Ellipsis.String(); got != "Ellipsis" {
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
		{"{missing}", "KeyError: 'missing'"},
		{"{a!}", "expected conversion after '!'"},
		{"{a!sx}", "expected ':' after conversion specifier"},
		{"{a.b}", "attribute and item access are not supported in export templates: a.b"},
	}
	for _, tc := range cases {
		func() {
			defer func() {
				recovered := recover()
				err, ok := recovered.(*exportTemplateError)
				if !ok {
					t.Fatalf("FormatExportTemplate(%q) panic = %T, want *exportTemplateError", tc.template, recovered)
				}
				if err.Error() != tc.want {
					t.Errorf("FormatExportTemplate(%q) error = %q, want %q", tc.template, err.Error(), tc.want)
				}
			}()
			FormatExportTemplate(tc.template, map[string]any{"a": 1})
		}()
	}
}

func TestEdgeSystemPagerFallback(t *testing.T) {
	var buffer bytes.Buffer
	pager := NewSystemPager()
	pager.Output = &buffer
	pager.Show("paged content\n")
	if got := buffer.String(); got != "paged content\n" {
		t.Fatalf("SystemPager.Show = %q", got)
	}

	// A command with arguments is parsed into fields.
	pager.Command = "less -R"
	if got := strings.Join(pager.pagerCommand(), " "); got != "less -R" {
		t.Fatalf("pagerCommand = %q", got)
	}
	pager.Command = "   "
	if got := pager.pagerCommand(); got != nil {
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
		if got := Decimal(tc.size); got != tc.want {
			t.Errorf("Decimal(%#v) = %q, want %q", tc.size, got, tc.want)
		}
	}
}

type edgeNilConsoleRenderable struct{}

func (edgeNilConsoleRenderable) Render(*Console, ConsoleOptions) []Segment {
	return []Segment{{Text: "R"}}
}

func TestEdgeContainersRenderWithoutConsole(t *testing.T) {
	options := ConsoleOptions{MaxWidth: 40, Size: Size{Width: 40, Height: 25}}
	segment := Segment{Text: "S"}
	renderables := NewRenderables(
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

	lines := NewLines(NewText("one"), NewText("two"))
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
	NewRenderables(42).Render(nil, options)
}
