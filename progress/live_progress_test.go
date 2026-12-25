package progress

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	barpkg "github.com/chhongzh/go-rich/bar"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	layoutpkg "github.com/chhongzh/go-rich/layout"
	livepkg "github.com/chhongzh/go-rich/live"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/screen"
	spinnerpkg "github.com/chhongzh/go-rich/spinner"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// liveProgressTestConsole creates a console mirroring the upstream tests:
// force_terminal=True, legacy_windows=False and an empty environment.
func liveProgressTestConsole(opts ...consolepkg.ConsoleOption) (*consolepkg.Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := make([]consolepkg.ConsoleOption, 0, 7+len(opts))
	base = append(base,
		consolepkg.WithForceTerminal(true),
		consolepkg.WithWidth(80),
		consolepkg.WithHeight(25),
		consolepkg.WithColorSystem("truecolor"),
		consolepkg.WithLegacyWindows(false),
		consolepkg.WithEnviron(map[string]string{}),
		consolepkg.WithFile(buffer),
	)
	return consolepkg.NewConsole(append(base, opts...)...), buffer
}

// liveProgressRenderConsole renders a renderable with Print(end="") and
// returns the produced string.
func liveProgressRenderConsole(console *consolepkg.Console, renderable geometry.RenderableType) string {
	buffer := &bytes.Buffer{}
	console.File = buffer
	console.PrintWith([]any{renderable}, core.WithPrintEnd(""))
	return buffer.String()
}

func TestBarRender(t *testing.T) {
	cases := []struct {
		name    string
		bar     *barpkg.Bar
		width   int
		options geometry.ConsoleOptions
		want    string
	}{
		{
			name:    "half",
			bar:     barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(20), barpkg.WithBarColor("red"), barpkg.WithBarBgcolor("blue")),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[31;44m██████████          \x1b[0m\n",
		},
		{
			name:    "middle",
			bar:     barpkg.NewBar(10, 2, 7, barpkg.WithBarWidth(20), barpkg.WithBarColor("red"), barpkg.WithBarBgcolor(nil)),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[31m    ██████████      \x1b[0m\n",
		},
		{
			name:    "empty range",
			bar:     barpkg.NewBar(10, 0, 0, barpkg.WithBarWidth(10), barpkg.WithBarColor("red"), barpkg.WithBarBgcolor(nil)),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[31m          \x1b[0m\n",
		},
		{
			name:    "begin after end",
			bar:     barpkg.NewBar(10, 7, 3, barpkg.WithBarWidth(10), barpkg.WithBarColor("red"), barpkg.WithBarBgcolor(nil)),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[31m          \x1b[0m\n",
		},
		{
			name:    "fractions",
			bar:     barpkg.NewBar(10, 0.5, 9.7, barpkg.WithBarWidth(10), barpkg.WithBarColor("green"), barpkg.WithBarBgcolor(nil)),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[32m▐████████▋\x1b[0m\n",
		},
		{
			name:    "default width",
			bar:     barpkg.NewBar(10, 0, 5),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "\x1b[39;49m████████████████████████████████████████                                        \x1b[0m\n",
		},
		{
			name:    "width capped by options",
			bar:     barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(20)),
			options: geometry.ConsoleOptions{MaxWidth: 10},
			want:    "\x1b[39;49m█████     \x1b[0m\n",
		},
		{
			name:    "no color system",
			bar:     barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(10), barpkg.WithBarColor("red")),
			options: geometry.ConsoleOptions{MaxWidth: 80},
			want:    "█████     \n",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			opts := []consolepkg.ConsoleOption{consolepkg.WithWidth(10)}
			if test.name == "no color system" {
				opts = append(opts, consolepkg.WithColorSystem(nil))
			}
			console, _ := liveProgressTestConsole(opts...)
			options := test.options
			segments := test.bar.Render(console, options)
			got := console.RenderBuffer(segments)
			if got != test.want {
				t.Fatalf("Render = %q, want %q", got, test.want)
			}
		})
	}
}

func TestBarMeasure(t *testing.T) {
	console, _ := liveProgressTestConsole()
	options := geometry.ConsoleOptions{MaxWidth: 80}
	if got := barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(10)).Measure(console, options); got != (core.Measurement{Minimum: 10, Maximum: 10}) {
		t.Fatalf("Measure with width = %+v", got)
	}
	if got := barpkg.NewBar(10, 0, 5).Measure(console, options); got != (core.Measurement{Minimum: 4, Maximum: 80}) {
		t.Fatalf("Measure without width = %+v", got)
	}
	if got := barpkg.NewBar(10, 0, 5).Repr(); got != "Bar(10, 0, 5)" {
		t.Fatalf("Repr = %q", got)
	}
	// begin is clamped to >= 0 and end to <= size.
	bar := barpkg.NewBar(10, -3, 12)
	if bar.Begin != 0 || bar.End != 10 {
		t.Fatalf("clamped begin/end = %v/%v", bar.Begin, bar.End)
	}
}

func TestProgressBarRender(t *testing.T) {
	width := 40
	cases := []struct {
		name      string
		completed float64
		want      string
	}{
		{
			name:      "zero",
			completed: 0,
			want:      "\x1b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\x1b[0m",
		},
		{
			name:      "twenty",
			completed: 20,
			want:      "\x1b[38;2;249;38;114m━━━━━━━━\x1b[0m\x1b[38;5;237m╺\x1b[0m\x1b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\x1b[0m",
		},
		{
			name:      "thirty three",
			completed: 33,
			want:      "\x1b[38;2;249;38;114m━━━━━━━━━━━━━\x1b[0m\x1b[38;5;237m╺\x1b[0m\x1b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━\x1b[0m",
		},
		{
			name:      "fifty",
			completed: 50,
			want:      "\x1b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━━━\x1b[0m\x1b[38;5;237m╺\x1b[0m\x1b[38;5;237m━━━━━━━━━━━━━━━━━━━\x1b[0m",
		},
		{
			name:      "finished",
			completed: 100,
			want:      "\x1b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\x1b[0m",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			console, _ := liveProgressTestConsole()
			bar := NewProgressBar(
				WithProgressBarTotalValue(100),
				WithProgressBarCompleted(test.completed),
				WithProgressBarWidthValue(width),
				WithProgressBarAnimationTime(ptrFloat(0)),
			)
			got := liveProgressRenderConsole(console, bar)
			if got != test.want {
				t.Fatalf("render = %q, want %q", got, test.want)
			}
		})
	}
}

func ptrFloat(value float64) *float64 { return &value }

func TestProgressBarAsciiAndNoColor(t *testing.T) {
	bar := NewProgressBar(
		WithProgressBarTotalValue(100),
		WithProgressBarCompleted(33),
		WithProgressBarWidthValue(40),
		WithProgressBarAnimationTime(ptrFloat(0)),
	)

	console, _ := liveProgressTestConsole(consolepkg.WithLegacyWindows(true))
	got := liveProgressRenderConsole(console, bar)
	want := "\x1b[38;2;249;38;114m-------------\x1b[0m\x1b[38;5;237m \x1b[0m\x1b[38;5;237m--------------------------\x1b[0m"
	if got != want {
		t.Fatalf("ascii render = %q, want %q", got, want)
	}

	console, _ = liveProgressTestConsole(consolepkg.WithColorSystem(nil))
	if got, want := liveProgressRenderConsole(console, bar), "━━━━━━━━━━━━━"; got != want {
		t.Fatalf("no color render = %q, want %q", got, want)
	}

	console, _ = liveProgressTestConsole()
	console.NoColor = true
	if got, want := liveProgressRenderConsole(console, bar), "━━━━━━━━━━━━━"; got != want {
		t.Fatalf("no_color render = %q, want %q", got, want)
	}
}

func TestProgressBarFullWidthAndUpdate(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20))
	bar := NewProgressBar(WithProgressBarCompleted(50), WithProgressBarAnimationTime(ptrFloat(0)))
	got := liveProgressRenderConsole(console, bar)
	want := "\x1b[38;2;249;38;114m━━━━━━━━━━\x1b[0m\x1b[38;5;237m╺\x1b[0m\x1b[38;5;237m━━━━━━━━━\x1b[0m"
	if got != want {
		t.Fatalf("full width render = %q, want %q", got, want)
	}

	bar.Update(75)
	if bar.Completed != 75 || bar.Total == nil || *bar.Total != 100 {
		t.Fatalf("Update did not keep total: %+v", bar)
	}
	bar.Update(10, ptrFloat(50))
	if bar.Total == nil || *bar.Total != 50 {
		t.Fatalf("Update total = %v", bar.Total)
	}
}

func TestProgressBarPulse(t *testing.T) {
	render := func(width int, opts ...consolepkg.ConsoleOption) string {
		console, _ := liveProgressTestConsole(append([]consolepkg.ConsoleOption{consolepkg.WithWidth(width)}, opts...)...)
		bar := NewProgressBar(
			WithProgressBarTotal(nil),
			WithProgressBarAnimationTime(ptrFloat(0)),
		)
		return liveProgressRenderConsole(console, bar)
	}

	if got, want := render(10), "\x1b[38;2;58;58;58m━\x1b[0m\x1b[38;2;62;57;59m━\x1b[0m\x1b[38;2;76;56;63m━\x1b[0m\x1b[38;2;97;53;69m━\x1b[0m\x1b[38;2;123;51;77m━\x1b[0m\x1b[38;2;153;48;86m━\x1b[0m\x1b[38;2;183;44;94m━\x1b[0m\x1b[38;2;209;42;102m━\x1b[0m\x1b[38;2;230;39;108m━\x1b[0m\x1b[38;2;244;38;112m━\x1b[0m"; got != want {
		t.Fatalf("pulse = %q, want %q", got, want)
	}

	// animation_time 0.5 advances the pulse by 13 segments.
	{
		console, _ := liveProgressTestConsole(consolepkg.WithWidth(10))
		bar := NewProgressBar(WithProgressBarTotal(nil), WithProgressBarAnimationTime(ptrFloat(0.5)))
		got := liveProgressRenderConsole(console, bar)
		want := "\x1b[38;2;209;42;102m━\x1b[0m\x1b[38;2;183;44;94m━\x1b[0m\x1b[38;2;153;48;86m━\x1b[0m\x1b[38;2;123;51;77m━\x1b[0m\x1b[38;2;97;53;69m━\x1b[0m\x1b[38;2;76;56;63m━\x1b[0m\x1b[38;2;62;57;59m━\x1b[0m\x1b[38;2;58;58;58m━\x1b[0m\x1b[38;2;62;57;59m━\x1b[0m\x1b[38;2;76;56;63m━\x1b[0m"
		if got != want {
			t.Fatalf("pulse 0.5 = %q, want %q", got, want)
		}
	}

	// ASCII pulse. The console is constructed without an explicit height so
	// that legacy_windows does not subtract one column from the width, as in
	// the Python oracle.
	{
		console := consolepkg.NewConsole(
			consolepkg.WithForceTerminal(true),
			consolepkg.WithWidth(10),
			consolepkg.WithColorSystem("truecolor"),
			consolepkg.WithLegacyWindows(true),
			consolepkg.WithEnviron(map[string]string{}),
		)
		bar := NewProgressBar(WithProgressBarTotal(nil), WithProgressBarAnimationTime(ptrFloat(0)))
		got := liveProgressRenderConsole(console, bar)
		want := "\x1b[38;2;58;58;58m-\x1b[0m\x1b[38;2;62;57;59m-\x1b[0m\x1b[38;2;76;56;63m-\x1b[0m\x1b[38;2;97;53;69m-\x1b[0m\x1b[38;2;123;51;77m-\x1b[0m\x1b[38;2;153;48;86m-\x1b[0m\x1b[38;2;183;44;94m-\x1b[0m\x1b[38;2;209;42;102m-\x1b[0m\x1b[38;2;230;39;108m-\x1b[0m\x1b[38;2;244;38;112m-\x1b[0m"
		if got != want {
			t.Fatalf("ascii pulse = %q, want %q", got, want)
		}
	}

	// Pulse with no color system uses the back style characters.
	if got, want := render(10, consolepkg.WithColorSystem(nil)), "━━━━━━━━━━"; got != want {
		t.Fatalf("no color pulse = %q, want %q", got, want)
	}

	// Pulse with the standard color system downgrades the blended colors.
	if got, want := render(10, consolepkg.WithColorSystem("standard")), "\x1b[90m━\x1b[0m\x1b[90m━\x1b[0m\x1b[90m━\x1b[0m\x1b[90m━\x1b[0m\x1b[90m━\x1b[0m\x1b[90m━\x1b[0m\x1b[35m━\x1b[0m\x1b[91m━\x1b[0m\x1b[91m━\x1b[0m\x1b[91m━\x1b[0m"; got != want {
		t.Fatalf("standard pulse = %q, want %q", got, want)
	}

	// no_color: the back half is drawn with spaces.
	{
		console, _ := liveProgressTestConsole(consolepkg.WithWidth(10))
		console.NoColor = true
		bar := NewProgressBar(WithProgressBarTotal(nil), WithProgressBarAnimationTime(ptrFloat(0)))
		got := liveProgressRenderConsole(console, bar)
		if want := "━━━━━━━━━━"; got != want {
			t.Fatalf("no_color pulse = %q, want %q", got, want)
		}
		bar.AnimationTime = ptrFloat(1.0)
		got = liveProgressRenderConsole(console, bar)
		if got != "━━━━━     " {
			t.Fatalf("no_color pulse at 1.0 = %q, want %q", got, "━━━━━     ")
		}
	}
}

func TestProgressBarMeasureAndRepr(t *testing.T) {
	console, _ := liveProgressTestConsole()
	options := geometry.ConsoleOptions{MaxWidth: 80}
	if got := NewProgressBar().Measure(console, options); got != (core.Measurement{Minimum: 4, Maximum: 80}) {
		t.Fatalf("Measure = %+v", got)
	}
	if got := NewProgressBar(WithProgressBarWidthValue(10)).Measure(console, options); got != (core.Measurement{Minimum: 10, Maximum: 10}) {
		t.Fatalf("Measure width = %+v", got)
	}
	if got := NewProgressBar(WithProgressBarCompleted(5)).Repr(); got != "<Bar 5.0 of 100.0>" {
		t.Fatalf("Repr = %q", got)
	}
	if got := NewProgressBar(WithProgressBarTotal(nil)).Repr(); got != "<Bar 0.0 of None>" {
		t.Fatalf("Repr nil total = %q", got)
	}
	if got := NewProgressBar(WithProgressBarCompleted(50)).PercentageCompleted(); got == nil || *got != 50 {
		t.Fatalf("PercentageCompleted = %v", got)
	}
	if got := NewProgressBar(WithProgressBarTotal(nil)).PercentageCompleted(); got != nil {
		t.Fatalf("PercentageCompleted nil total = %v", *got)
	}
	if got := NewProgressBar(WithProgressBarCompleted(150)).PercentageCompleted(); got == nil || *got != 100 {
		t.Fatalf("PercentageCompleted clamp high = %v", got)
	}
	if got := NewProgressBar(WithProgressBarCompleted(-5)).PercentageCompleted(); got == nil || *got != 0 {
		t.Fatalf("PercentageCompleted clamp low = %v", got)
	}
}

func TestLiveRender(t *testing.T) {
	liveRender := livepkg.NewLiveRender("my string")
	if liveRender.Renderable != "my string" {
		t.Fatalf("Renderable = %v", liveRender.Renderable)
	}
	if liveRender.LastRenderHeight() != 0 {
		t.Fatalf("LastRenderHeight = %d", liveRender.LastRenderHeight())
	}
	if got := liveRender.PositionCursor().String(); got != "" {
		t.Fatalf("position cursor (no shape) = %q", got)
	}
	if got := liveRender.RestoreCursor().String(); got != "" {
		t.Fatalf("restore cursor (no shape) = %q", got)
	}
	liveRender.SetShape(&geometry.Size{Width: 80, Height: 2})
	if got := liveRender.LastRenderHeight(); got != 2 {
		t.Fatalf("LastRenderHeight = %d", got)
	}
	if got, want := liveRender.PositionCursor().String(), "\r\x1b[2K\x1b[1A\x1b[2K"; got != want {
		t.Fatalf("position cursor = %q, want %q", got, want)
	}
	if got, want := liveRender.RestoreCursor().String(), "\r\x1b[1A\x1b[2K\x1b[1A\x1b[2K"; got != want {
		t.Fatalf("restore cursor = %q, want %q", got, want)
	}

	liveRender.SetRenderable("another string")
	if liveRender.Renderable != "another string" {
		t.Fatalf("SetRenderable = %v", liveRender.Renderable)
	}

	console, _ := liveProgressTestConsole()
	options := geometry.ConsoleOptions{
		Size:       geometry.Size{Width: 80, Height: 25},
		MaxHeight:  25,
		MinWidth:   10,
		MaxWidth:   20,
		IsTerminal: false,
		Encoding:   "utf-8",
	}
	liveRender = livepkg.NewLiveRender("my string")
	segments := liveRender.Render(console, options)
	if len(segments) != 1 || segments[0].Text != "my string" || segments[0].Style != nil {
		t.Fatalf("Render = %#v", segments)
	}
	liveRender.Style = "red"
	segments = liveRender.Render(console, options)
	if len(segments) != 1 || segments[0].Text != "my string" || segments[0].Style == nil || segments[0].Style.Color == nil {
		t.Fatalf("Render styled = %#v", segments)
	}
}

func TestLiveRenderVerticalOverflow(t *testing.T) {
	renderLines := func(overflow livepkg.VerticalOverflowMethod, height int, content string) string {
		console, _ := liveProgressTestConsole(consolepkg.WithHeight(height))
		options := console.Options()
		options.MaxWidth = 20
		options.MinWidth = 1
		options.Size = geometry.Size{Width: 20, Height: height}
		liveRender := livepkg.NewLiveRender(content, livepkg.WithLiveRenderVerticalOverflow(overflow))
		segments := liveRender.Render(console, options)
		got := console.RenderBuffer(segments)
		return got
	}

	content := "a\nb\nc\nd\ne\n"
	if got, want := renderLines(livepkg.VerticalOverflowCrop, 3, content), "a\nb\nc"; got != want {
		t.Fatalf("crop = %q, want %q", got, want)
	}
	if got, want := renderLines(livepkg.VerticalOverflowVisible, 3, content), "a\nb\nc\nd\ne\n"; got != want {
		t.Fatalf("visible = %q, want %q", got, want)
	}
	// Ellipsis centres "..." on the last line.
	got := renderLines(livepkg.VerticalOverflowEllipsis, 3, content)
	lines := strings.Split(got, "\n")
	if len(lines) != 3 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("ellipsis lines = %q", lines)
	}
	if want := "\x1b[1;31m        ...         \x1b[0m"; lines[2] != want {
		t.Fatalf("ellipsis last line = %q, want %q", lines[2], want)
	}
}

func TestLiveGrowingDisplay(t *testing.T) {
	// Mirrors rich/tests/test_live.py::test_growing_display.
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithHeight(80), consolepkg.WithColorSystem(nil))
	console.BeginCapture()
	live := livepkg.NewLive(nil, livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	live.Enter()
	display := ""
	for step := 0; step < 10; step++ {
		display += "Step " + lpItoa(step) + "\n"
		live.Update(display, true)
	}
	live.Exit()
	output := console.EndCapture()
	if !strings.HasPrefix(output, "\x1b[?25lStep 0\n") {
		t.Fatalf("output does not start as expected: %q", output)
	}
	if !strings.HasSuffix(output, "Step 0\nStep 1\nStep 2\nStep 3\nStep 4\nStep 5\nStep 6\nStep 7\nStep 8\nStep 9\n\n\x1b[?25h") {
		t.Fatalf("output does not end as expected: %q", output)
	}
	if got := strings.Count(output, "\x1b[1A"); got != 55 {
		t.Fatalf("cursor up count = %d, want 55", got)
	}
}

func TestLiveState(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithHeight(80), consolepkg.WithColorSystem(nil))
	live := livepkg.NewLive("", livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	live.Enter()
	if !live.IsStarted() {
		t.Fatal("live should be started")
	}
	live.Start()
	if !live.IsStarted() {
		t.Fatal("live should remain started")
	}
	if got := live.GetRenderable(); got != "" {
		t.Fatalf("GetRenderable = %#v", got)
	}
	live.Stop()
	if live.IsStarted() {
		t.Fatal("live should be stopped")
	}
	live.Exit()
	if live.IsStarted() {
		t.Fatal("live should still be stopped")
	}
}

func TestLiveFileConsole(t *testing.T) {
	// Mirrors test_growing_display_file_console: non-terminal consoles only
	// see the final render.
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithHeight(80), consolepkg.WithColorSystem(nil), consolepkg.WithForceTerminal(false), consolepkg.WithForceInteractive(false))
	console.BeginCapture()
	live := livepkg.NewLive(nil, livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	live.Enter()
	display := ""
	for step := 0; step < 10; step++ {
		display += "Step " + lpItoa(step) + "\n"
		live.Update(display, true)
	}
	live.Exit()
	output := console.EndCapture()
	want := "Step 0\nStep 1\nStep 2\nStep 3\nStep 4\nStep 5\nStep 6\nStep 7\nStep 8\nStep 9\n"
	if output != want {
		t.Fatalf("file console output = %q, want %q", output, want)
	}
}

func TestLiveTransientAndOverflow(t *testing.T) {
	render := func(opts ...livepkg.LiveOption) string {
		console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithHeight(5), consolepkg.WithColorSystem(nil))
		console.BeginCapture()
		live := livepkg.NewLive(nil, append([]livepkg.LiveOption{livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false)}, opts...)...)
		live.Enter()
		display := ""
		for step := 0; step < 10; step++ {
			display += "Step " + lpItoa(step) + "\n"
			live.Update(display, true)
		}
		live.Exit()
		return console.EndCapture()
	}

	// Ellipsis overflow caps the display to 5 lines.
	got := render(livepkg.WithLiveVerticalOverflow(livepkg.VerticalOverflowEllipsis))
	if !strings.Contains(got, "Step 0\nStep 1\nStep 2\nStep 3\n                            ...                             ") {
		t.Fatalf("ellipsis output missing ellipsis line: %q", got)
	}
	// Final render (on exit) is visible even with ellipsis.
	if !strings.HasSuffix(got, "Step 0\nStep 1\nStep 2\nStep 3\nStep 4\nStep 5\nStep 6\nStep 7\nStep 8\nStep 9\n\n\x1b[?25h") {
		t.Fatalf("ellipsis final render: %q", got)
	}

	crop := render(livepkg.WithLiveVerticalOverflow(livepkg.VerticalOverflowCrop))
	if !strings.Contains(crop, "Step 0\nStep 1\nStep 2\nStep 3\nStep 4\r") {
		t.Fatalf("crop output: %q", crop)
	}
	visible := render(livepkg.WithLiveVerticalOverflow(livepkg.VerticalOverflowVisible))
	if !strings.Contains(visible, "Step 0\nStep 1\nStep 2\nStep 3\nStep 4\nStep 5\nStep 6\nStep 7\nStep 8\nStep 9\n\r\x1b[2K") {
		t.Fatalf("visible output: %q", visible)
	}
	transient := render(livepkg.WithLiveTransient(true))
	if !strings.HasSuffix(transient, "\x1b[?25h\r\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K") {
		t.Fatalf("transient suffix: %q", transient)
	}
}

func TestLiveScreen(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20), consolepkg.WithHeight(5), consolepkg.WithColorSystem(nil))
	console.BeginCapture()
	live := livepkg.NewLive(core.NewText("foo"), livepkg.WithLiveConsole(console), livepkg.WithLiveScreen(true), livepkg.WithLiveAutoRefresh(false))
	live.Enter()
	live.Refresh()
	live.Exit()
	result := console.EndCapture()
	want := "\x1b[?1049h\x1b[H\x1b[?25l\x1b[Hfoo                 \n                    \n                    \n                    \n                    \x1b[Hfoo                 \n                    \n                    \n                    \n                    \x1b[?25h\x1b[?1049l"
	if result != want {
		t.Fatalf("screen output = %q, want %q", result, want)
	}
}

func TestLiveEmpty(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20), consolepkg.WithHeight(5), consolepkg.WithColorSystem(nil))
	console.BeginCapture()
	live := livepkg.NewLive(core.NewGroup(), livepkg.WithLiveConsole(console), livepkg.WithLiveTransient(true))
	live.Enter()
	live.Exit()
	result := console.EndCapture()
	if strings.Contains(result, "\n") {
		t.Fatalf("unexpected newline in %q", result)
	}
	if want := "\x1b[?25l\r\x1b[2K\x1b[?25h\r"; result != want {
		t.Fatalf("empty output = %q, want %q", result, want)
	}
}

func TestLiveRefreshPerSecondValidation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for refresh_per_second <= 0")
		}
	}()
	livepkg.NewLive("", livepkg.WithLiveRefreshPerSecond(0))
}

func TestLiveAutoRefresh(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20), consolepkg.WithHeight(5), consolepkg.WithColorSystem(nil))
	console.BeginCapture()
	live := livepkg.NewLive(core.NewText("foo"), livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(true), livepkg.WithLiveRefreshPerSecond(50))
	live.Enter()
	time.Sleep(60 * time.Millisecond)
	live.Exit()
	result := console.EndCapture()
	if !strings.Contains(result, "foo") {
		t.Fatalf("auto refresh output = %q", result)
	}
}

// itoa is a tiny helper to avoid importing strconv in many test functions.
func lpItoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 8)
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

func TestLayoutRender(t *testing.T) {
	layout := layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("root"))
	layout.SplitColumn(layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("top")), layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("bottom")))
	layout.GetItem("top").Update(panel.NewPanel("foo"))
	layout.GetItem("bottom").SplitRow(layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("left")), layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("right")))
	layout.GetItem("left").Update("foobar")

	if layout.GetItem("root").Name != "root" || layout.GetItem("left").Name != "left" {
		t.Fatal("GetItem did not return the expected layouts")
	}
	if layout.Get("missing") != nil {
		t.Fatal("Get(missing) should be nil")
	}

	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	console.PrintWith([]any{layout}, core.WithPrintHeight(10))
	got := buffer.String()
	want := "╭──────────────────────────────────────────────────────────╮\n" +
		"│ foo                                                      │\n" +
		"│                                                          │\n" +
		"│                                                          │\n" +
		"╰──────────────────────────────────────────────────────────╯\n" +
		"foobar                        ╭───── 'right' (30 x 5) ─────╮\n" +
		"                              │                            │\n" +
		"                              │    Layout(name='right')    │\n" +
		"                              │                            │\n" +
		"                              ╰────────────────────────────╯\n"
	if got != want {
		t.Fatalf("layout render:\ngot:\n%q\nwant:\n%q", got, want)
	}

	if len(layout.Map()) != 3 {
		t.Fatalf("render map has %d entries, want 3", len(layout.Map()))
	}
}

func TestLayoutTree(t *testing.T) {
	layout := layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("root"))
	layout.Split([]any{layoutpkg.NewLayout("foo", layoutpkg.WithLayoutSize(2)), layoutpkg.NewLayout("bar", layoutpkg.WithLayoutName("bar"))})
	layout.GetItem("bar").SplitRow(layoutpkg.NewLayout(nil), layoutpkg.NewLayout(nil))

	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	console.PrintWith([]any{layout.Tree()}, core.WithPrintHeight(10))
	got := buffer.String()
	want := "⬍ Layout(name='root')\n" +
		"├── ⬍ Layout(size=2)\n" +
		"└── ⬌ Layout(name='bar')\n" +
		"    ├── ⬍ Layout()\n" +
		"    └── ⬍ Layout()\n"
	if got != want {
		t.Fatalf("layout tree:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestLayoutOperations(t *testing.T) {
	// test_no_layout
	layout := layoutpkg.NewLayout(nil)
	func() {
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Fatal("expected NoSplitter panic")
			}
			if _, ok := recovered.(*layoutpkg.NoSplitter); !ok {
				t.Fatalf("panic = %T, want *NoSplitter", recovered)
			}
			if err := recovered.(error); err.Error() != "No splitter called 'nope'" {
				t.Fatalf("panic message = %q", err.Error())
			}
		}()
		layout.Split([]any{layoutpkg.NewLayout(nil), layoutpkg.NewLayout(nil)}, layoutpkg.WithLayoutSplitter("nope"))
	}()

	// test_add_split
	layout = layoutpkg.NewLayout(nil)
	layout.Split([]any{layoutpkg.NewLayout(nil), layoutpkg.NewLayout(nil)})
	if len(layout.Children()) != 2 {
		t.Fatalf("children = %d", len(layout.Children()))
	}
	layout.AddSplit(layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("foo")))
	if len(layout.Children()) != 3 || layout.Children()[2].Name != "foo" {
		t.Fatalf("children after add_split = %d", len(layout.Children()))
	}

	// test_unsplit
	layout.Unsplit()
	if len(layout.Children()) != 0 {
		t.Fatalf("children after unsplit = %d", len(layout.Children()))
	}

	// invisible children are excluded
	layout.SplitColumn(layoutpkg.NewLayout("a", layoutpkg.WithLayoutName("a")), layoutpkg.NewLayout("b", layoutpkg.WithLayoutName("b"), layoutpkg.WithLayoutVisible(false)))
	if len(layout.Children()) != 1 {
		t.Fatalf("visible children = %d", len(layout.Children()))
	}
	if layout.Get("b") == nil {
		t.Fatal("Get should find invisible layouts")
	}

	// GetItem panics for missing names
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for missing layout")
			}
		}()
		_ = layout.GetItem("missing")
	}()
}

func TestLayoutRepr(t *testing.T) {
	cases := []struct {
		layout *layoutpkg.Layout
		want   string
	}{
		{layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("root")), "Layout(name='root')"},
		{layoutpkg.NewLayout(nil, layoutpkg.WithLayoutSize(2)), "Layout(size=2)"},
		{layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("bar")), "Layout(name='bar')"},
		{layoutpkg.NewLayout(nil), "Layout()"},
		{layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("x"), layoutpkg.WithLayoutSize(3), layoutpkg.WithLayoutMinimumSize(2), layoutpkg.WithLayoutRatio(4)), "Layout(name='x', size=3, minimum_size=2, ratio=4)"},
	}
	for _, test := range cases {
		if got := test.layout.Repr(); got != test.want {
			t.Fatalf("Repr = %q, want %q", got, test.want)
		}
	}
}

func TestLayoutSplitters(t *testing.T) {
	row := layoutpkg.RowSplitter{}
	col := layoutpkg.ColumnSplitter{}
	if row.Name() != "row" || row.GetTreeIcon() != "[layout.tree.row]⬌" {
		t.Fatalf("row splitter = %q %q", row.Name(), row.GetTreeIcon())
	}
	if col.Name() != "column" || col.GetTreeIcon() != "[layout.tree.column]⬍" {
		t.Fatalf("column splitter = %q %q", col.Name(), col.GetTreeIcon())
	}
	children := []*layoutpkg.Layout{
		layoutpkg.NewLayout(nil, layoutpkg.WithLayoutSize(2)),
		layoutpkg.NewLayout(nil),
		layoutpkg.NewLayout(nil, layoutpkg.WithLayoutRatio(2)),
	}
	splits := row.Divide(children, geometry.Region{X: 0, Y: 0, Width: 20, Height: 5})
	if len(splits) != 3 {
		t.Fatalf("splits = %d", len(splits))
	}
	if splits[0].Region != (geometry.Region{X: 0, Y: 0, Width: 2, Height: 5}) {
		t.Fatalf("split 0 = %+v", splits[0].Region)
	}
	if splits[1].Region.X != 2 || splits[2].Region.X != 2+splits[1].Region.Width {
		t.Fatalf("split offsets = %+v", splits)
	}
	if splits[0].Region.Width+splits[1].Region.Width+splits[2].Region.Width != 20 {
		t.Fatalf("widths do not sum to 20: %+v", splits)
	}
	vertical := col.Divide(children, geometry.Region{X: 1, Y: 0, Width: 20, Height: 10})
	if vertical[0].Region.Y != 0 || vertical[0].Region.Height != 2 || vertical[1].Region.Y != 2 {
		t.Fatalf("vertical splits = %+v", vertical)
	}
}

func TestLogRender(t *testing.T) {
	fixed := time.Unix(1700000000, 0).Local()
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem("truecolor"))
	lr := consolepkg.NewLogRender(consolepkg.WithLogRenderShowLevel(true))
	render := func(renderables []geometry.RenderableType, opts ...consolepkg.LogRenderCallOption) {
		table := lr.Render(console, renderables, opts...)
		console.Print(table)
	}
	render([]geometry.RenderableType{"hello"},
		consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]"),
		consolepkg.WithLogRenderCallLevel(core.NewText("INFO")), consolepkg.WithLogRenderCallPath("file.py"), consolepkg.WithLogRenderCallLineNo(10))
	render([]geometry.RenderableType{"world"},
		consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]"),
		consolepkg.WithLogRenderCallLevel(core.NewText("WARN")), consolepkg.WithLogRenderCallPath("other.py"), consolepkg.WithLogRenderCallLineNo(7))
	render([]geometry.RenderableType{"third"},
		consolepkg.WithLogRenderCallTime(fixed.Add(time.Second)), consolepkg.WithLogRenderCallTimeFormat("[TIME]"),
		consolepkg.WithLogRenderCallLevel(core.NewText("ERROR")), consolepkg.WithLogRenderCallPath("file.py"), consolepkg.WithLogRenderCallLineNo(1))
	want := "\x1b[2;36m[TIME]\x1b[0m\x1b[2;36m \x1b[0mINFO     hello                                                 \x1b[2mfile.py:10\x1b[0m\n" +
		"\x1b[2;36m      \x1b[0m\x1b[2;36m \x1b[0mWARN     world                                                 \x1b[2mother.py:7\x1b[0m\n" +
		"\x1b[2;36m      \x1b[0m\x1b[2;36m \x1b[0mERROR    third                                                  \x1b[2mfile.py:1\x1b[0m\n"
	if got := buffer.String(); got != want {
		t.Fatalf("LogRender output:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestLogRenderOptions(t *testing.T) {
	fixed := time.Unix(1700000000, 0).Local()

	// repeated times are omitted
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr := consolepkg.NewLogRender()
	console.Print(lr.Render(console, []geometry.RenderableType{"hello"}, consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]")))
	console.Print(lr.Render(console, []geometry.RenderableType{"hello2"}, consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]")))
	want := "[TIME] hello                                                                    \n" +
		"       hello2                                                                   \n"
	if got := buffer.String(); got != want {
		t.Fatalf("repeated:\ngot:\n%q\nwant:\n%q", got, want)
	}

	// omit_repeated_times false
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr = consolepkg.NewLogRender(consolepkg.WithLogRenderOmitRepeatedTimes(false))
	console.Print(lr.Render(console, []geometry.RenderableType{"a"}, consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]")))
	console.Print(lr.Render(console, []geometry.RenderableType{"b"}, consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[TIME]")))
	want = "[TIME] a                                                                        \n" +
		"[TIME] b                                                                        \n"
	if got := buffer.String(); got != want {
		t.Fatalf("omit false:\ngot:\n%q\nwant:\n%q", got, want)
	}

	// no time or path
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr = consolepkg.NewLogRender(consolepkg.WithLogRenderShowTime(false), consolepkg.WithLogRenderShowPath(false))
	console.Print(lr.Render(console, []geometry.RenderableType{"hello"}))
	want = "hello                                                                           \n"
	if got := buffer.String(); got != want {
		t.Fatalf("no time/path:\ngot:\n%q\nwant:\n%q", got, want)
	}

	// callable time format
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr = consolepkg.NewLogRender(consolepkg.WithLogRenderTimeFormat(func(dt time.Time) *core.Text {
		return core.NewText("TIME:" + consolepkg.Strftime(dt, "%H:%M"))
	}))
	console.Print(lr.Render(console, []geometry.RenderableType{"x"}, consolepkg.WithLogRenderCallTime(fixed)))
	want = "TIME:03:04 x                                                                    \n"
	if got := buffer.String(); got != want {
		// Local time zone may shift the hour; compare only the prefix format.
		if !strings.HasPrefix(got, "TIME:") || !strings.HasSuffix(got, " x                                                                    \n") {
			t.Fatalf("callable time format:\ngot:\n%q", got)
		}
	}

	// level width
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	width := 12
	lr = consolepkg.NewLogRender(consolepkg.WithLogRenderShowLevel(true), consolepkg.WithLogRenderLevelWidth(&width))
	console.Print(lr.Render(console, []geometry.RenderableType{"x"}, consolepkg.WithLogRenderCallTime(fixed), consolepkg.WithLogRenderCallTimeFormat("[T]"), consolepkg.WithLogRenderCallLevel("INFO")))
	want = "[T] INFO         x                                                              \n"
	if got := buffer.String(); got != want {
		t.Fatalf("level width:\ngot:\n%q\nwant:\n%q", got, want)
	}

	// path with line number
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr = consolepkg.NewLogRender(consolepkg.WithLogRenderShowTime(false))
	console.Print(lr.Render(console, []geometry.RenderableType{"x"}, consolepkg.WithLogRenderCallPath("a/b.py"), consolepkg.WithLogRenderCallLineNo(3)))
	want = "x                                                                       a/b.py:3\n"
	if got := buffer.String(); got != want {
		t.Fatalf("path:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

// progressMockClock mirrors the upstream MockClock helper: each call returns
// the current time and, when auto is true, advances it by one second.
type progressMockClock struct {
	now  float64
	auto bool
}

func newProgressMockClock(now float64, auto bool) *progressMockClock {
	return &progressMockClock{now: now, auto: auto}
}

func (c *progressMockClock) Now() float64 {
	value := c.now
	if c.auto {
		c.now += 1
	}
	return value
}

func (c *progressMockClock) Tick(advance float64) { c.now += advance }

func progressFixedTime(value float64) func() float64 {
	return func() float64 { return value }
}

func progressTextPlain(t *testing.T, renderable geometry.RenderableType) string {
	t.Helper()
	text, ok := renderable.(*core.Text)
	if !ok {
		t.Fatalf("expected *Text, got %T", renderable)
	}
	return text.Plain()
}

func TestProgressBarColumn(t *testing.T) {
	column := NewBarColumn(WithBarColumnWidthValue(100))
	task := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	bar, ok := column.Render(task).(*ProgressBar)
	if !ok {
		t.Fatalf("expected *ProgressBar, got %T", column.Render(task))
	}
	if bar.Completed != 20 {
		t.Fatalf("bar.Completed = %v, want 20", bar.Completed)
	}
	if bar.Total == nil || *bar.Total != 100 {
		t.Fatalf("bar.Total = %v, want 100", bar.Total)
	}
	if bar.Width == nil || *bar.Width != 100 {
		t.Fatalf("bar.Width = %v, want 100", bar.Width)
	}
	// Default width is 40.
	defaultColumn := NewBarColumn()
	if defaultColumn.BarWidth == nil || *defaultColumn.BarWidth != 40 {
		t.Fatalf("default bar width = %v, want 40", defaultColumn.BarWidth)
	}
	// A task that has not started shows a pulsing bar.
	notStarted := NewTask(2, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	notStarted.StartTime = nil
	if rose := column.Render(notStarted).(*ProgressBar); !rose.Pulse {
		t.Fatalf("expected pulse for a task that has not started")
	}
	started := NewTask(3, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	startTime := 0.0
	started.StartTime = &startTime
	if rose := column.Render(started).(*ProgressBar); rose.Pulse {
		t.Fatalf("unexpected pulse for a started task")
	}
	// Unknown total produces no total.
	noTotal := NewTask(4, "test", nil, 20, progressFixedTime(1.0))
	if rose := column.Render(noTotal).(*ProgressBar); rose.Total != nil {
		t.Fatalf("bar.Total = %v, want nil", *rose.Total)
	}
	// A bar width of zero clamps to 1.
	zero := NewBarColumn(WithBarColumnWidthValue(0))
	if rose := zero.Render(task).(*ProgressBar); rose.Width == nil || *rose.Width != 1 {
		t.Fatalf("bar.Width = %v, want 1", rose.Width)
	}
	// Negative completed and total clamp to zero.
	neg := NewBarColumn()
	negative := NewTask(5, "test", ptrFloat(-5), -3, progressFixedTime(1.0))
	if rose := neg.Render(negative).(*ProgressBar); rose.Total == nil || *rose.Total != 0 || rose.Completed != 0 {
		t.Fatalf("negative bar total=%v completed=%v, want 0/0", rose.Total, rose.Completed)
	}
}

func TestProgressTextColumn(t *testing.T) {
	task := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	column := NewTextColumn("[b]foo", WithTextColumnHighlighter(core.NullHighlighter{}))
	if got := progressTextPlain(t, column.Render(task)); got != "foo" {
		t.Fatalf("text = %q, want %q", got, "foo")
	}
	noMarkup := NewTextColumn("[b]bar", WithTextColumnMarkup(false))
	if got := progressTextPlain(t, noMarkup.Render(task)); got != "[b]bar" {
		t.Fatalf("text = %q, want %q", got, "[b]bar")
	}
	// Table column defaults to a plain Column; string columns are no-wrap.
	if column.TableColumn != nil {
		t.Fatalf("expected default nil table column")
	}
	if column.GetTableColumn().NoWrap {
		t.Fatalf("default table column should not be no-wrap")
	}
	if strCol := AsProgressColumn("str"); strCol.GetTableColumn() == nil || !strCol.GetTableColumn().NoWrap {
		t.Fatalf("string column should have a no-wrap table column")
	}
	// Markup with style and justify.
	styled := NewTextColumn("[red]hi", WithTextColumnStyle("bold"), WithTextColumnJustify(geometry.JustifyCenter))
	text := styled.Render(task).(*core.Text)
	if text.Plain() != "hi" {
		t.Fatalf("plain = %q, want hi", text.Plain())
	}
	if len(text.Spans()) == 0 {
		t.Fatalf("expected styled spans")
	}
	// Format string render.
	formatted := NewTextColumn("{task.description} {task.completed:.0f}/{task.total:.0f}")
	if got := progressTextPlain(t, formatted.Render(task)); got != "test 20/100" {
		t.Fatalf("formatted = %q, want %q", got, "test 20/100")
	}
	// Table column override.
	customColumn := tablepkg.NewColumn("", tablepkg.WithColumnRatio(2))
	overridden := NewTextColumn("{task.description}", WithTextColumnTableColumn(customColumn))
	if overridden.TableColumn != customColumn {
		t.Fatalf("expected overridden table column")
	}
}

func TestProgressTimeElapsedColumn(t *testing.T) {
	column := NewTimeElapsedColumn()
	task := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	if got := progressTextPlain(t, column.Render(task)); got != "-:--:--" {
		t.Fatalf("elapsed = %q, want %q", got, "-:--:--")
	}
	now := 10.0
	running := NewTask(1, "test", ptrFloat(100), 20, func() float64 { return now })
	running.StartTime = ptrFloat(4.2)
	if got := progressTextPlain(t, column.Render(running)); got != "0:00:05" {
		t.Fatalf("elapsed = %q, want %q", got, "0:00:05")
	}
	// Stopped tasks use stop_time - start_time.
	running.StopTime = ptrFloat(9.5)
	if got := progressTextPlain(t, column.Render(running)); got != "0:00:05" {
		t.Fatalf("elapsed = %q, want %q", got, "0:00:05")
	}
	// Finished tasks render the finished time.
	finished := NewTask(2, "test", ptrFloat(100), 100, progressFixedTime(1.0))
	finished.StartTime = ptrFloat(0)
	finished.StopTime = ptrFloat(90061.5)
	finished.FinishedTime = ptrFloat(90061.5)
	if got := progressTextPlain(t, column.Render(finished)); got != "1 day, 1:01:01" {
		t.Fatalf("elapsed = %q, want %q", got, "1 day, 1:01:01")
	}
	// Multi-day durations.
	twoDays := NewTask(3, "test", ptrFloat(100), 100, progressFixedTime(1.0))
	twoDays.FinishedTime = ptrFloat(172800)
	if got := formatTimedelta(172800); got != "2 days, 0:00:00" {
		t.Fatalf("formatTimedelta = %q", got)
	}
	// Negative elapsed clamps to zero.
	negative := NewTask(4, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	negative.StartTime = ptrFloat(5)
	negative.StopTime = ptrFloat(1)
	if got := progressTextPlain(t, column.Render(negative)); got != "0:00:00" {
		t.Fatalf("elapsed = %q, want 0:00:00", got)
	}
}

// progressTaskWithRemaining builds a task whose estimated time remaining is
// exactly taskTime seconds: speed 1 step per second with total 100.
func progressTaskWithRemaining(taskTime float64) *Task {
	task := NewTask(1, "test", ptrFloat(100), 100-taskTime, progressFixedTime(2.0))
	task.StartTime = ptrFloat(0)
	task.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 1, Completed: 1}}
	return task
}

func TestProgressTimeRemainingColumn(t *testing.T) {
	column := NewTimeRemainingColumn()
	if column.MaxRefresh != 0.5 {
		t.Fatalf("max refresh = %v, want 0.5", column.MaxRefresh)
	}
	task := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	if got := progressTextPlain(t, column.Render(task)); got != "-:--:--" {
		t.Fatalf("remaining = %q, want -:--:--", got)
	}
	// 80 remaining at 4/3 steps per second = 60 seconds.
	withEstimate := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	withEstimate.StartTime = ptrFloat(0)
	withEstimate.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 3, Completed: 4}}
	if got := progressTextPlain(t, column.Render(withEstimate)); got != "0:01:00" {
		t.Fatalf("remaining = %q, want 0:01:00", got)
	}
	// Time remaining rounds up.
	fractional := progressTaskWithRemaining(71.2)
	if got := progressTextPlain(t, column.Render(fractional)); got != "0:01:12" {
		t.Fatalf("remaining = %q, want 0:01:12", got)
	}
	// Unknown total renders empty text.
	noTotal := NewTask(2, "test", nil, 20, progressFixedTime(1.0))
	noTotal.StartTime = ptrFloat(0)
	if got := progressTextPlain(t, column.Render(noTotal)); got != "" {
		t.Fatalf("remaining = %q, want empty", got)
	}
	// Hours are included when not compact.
	hours := progressTaskWithRemaining(4210)
	if got := progressTextPlain(t, column.Render(hours)); got != "1:10:10" {
		t.Fatalf("remaining = %q, want 1:10:10", got)
	}

	compact := NewTimeRemainingColumn(WithTimeRemainingColumnCompact(true))
	compactCases := []struct {
		name     string
		taskTime *float64
		want     string
	}{
		{"nil", nil, "--:--"},
		{"zero", ptrFloat(0), "00:00"},
		{"59", ptrFloat(59), "00:59"},
		{"71", ptrFloat(71), "01:11"},
		{"4210", ptrFloat(4210), "1:10:10"},
	}
	for _, test := range compactCases {
		var compactTask *Task
		switch {
		case test.taskTime == nil:
			compactTask = NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
		case *test.taskTime == 0:
			compactTask = NewTask(1, "test", ptrFloat(100), 100, progressFixedTime(1.0))
			compactTask.FinishedTime = ptrFloat(0)
		default:
			compactTask = progressTaskWithRemaining(*test.taskTime)
		}
		if got := progressTextPlain(t, compact.Render(compactTask)); got != test.want {
			t.Fatalf("compact %s: remaining = %q, want %q", test.name, got, test.want)
		}
	}

	elapsedWhenFinished := NewTimeRemainingColumn(WithTimeRemainingColumnElapsedWhenFinished(true))
	finished := NewTask(1, "test", ptrFloat(100), 100, progressFixedTime(1.0))
	finished.FinishedTime = ptrFloat(71)
	if got := progressTextPlain(t, elapsedWhenFinished.Render(finished)); got != "0:01:11" {
		t.Fatalf("elapsed when finished = %q, want 0:01:11", got)
	}
	compactElapsed := NewTimeRemainingColumn(
		WithTimeRemainingColumnCompact(true),
		WithTimeRemainingColumnElapsedWhenFinished(true),
	)
	if got := progressTextPlain(t, compactElapsed.Render(finished)); got != "01:11" {
		t.Fatalf("compact elapsed when finished = %q, want 01:11", got)
	}
	// Finished task with unknown total still renders empty.
	finishedNoTotal := NewTask(2, "test", nil, 100, progressFixedTime(1.0))
	finishedNoTotal.FinishedTime = ptrFloat(71)
	if got := progressTextPlain(t, elapsedWhenFinished.Render(finishedNoTotal)); got != "" {
		t.Fatalf("elapsed when finished (no total) = %q, want empty", got)
	}
	// Table column override.
	customColumn := tablepkg.NewColumn("", tablepkg.WithColumnWidth(5))
	overridden := NewTimeRemainingColumn(WithTimeRemainingColumnTableColumn(customColumn))
	if overridden.TableColumn != customColumn {
		t.Fatalf("expected overridden table column")
	}
}

func TestProgressRenderableColumn(t *testing.T) {
	column := NewRenderableColumn("foo")
	task := NewTask(1, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	if got := column.Render(task); got != "foo" {
		t.Fatalf("renderable = %#v, want foo", got)
	}
	// The renderable is cached while the task has not completed.
	renderable := core.NewText("bar")
	cached := NewRenderableColumn(renderable, WithRenderableColumnTableColumn(tablepkg.NewColumn("")))
	if got := cached.Render(task); got != renderable {
		t.Fatalf("renderable = %#v", got)
	}
}

func TestProgressSpinnerColumn(t *testing.T) {
	now := 1.0
	getTime := func() float64 { return now }
	column := NewSpinnerColumn()
	column.SetSpinner("dots2")
	task := NewTask(1, "test", ptrFloat(100), 20, getTime)
	result := column.Render(task)
	if got := progressTextPlain(t, result); got != "⣾" {
		t.Fatalf("spinner = %q, want ⣾", got)
	}
	now += 1.0
	column.Spinner.Update(spinnerpkg.WithSpinnerUpdateSpeed(0.5))
	result = column.Render(task)
	if got := progressTextPlain(t, result); got != "⡿" {
		t.Fatalf("spinner = %q, want ⡿", got)
	}
	// Finished tasks render the finished text.
	finished := NewTask(2, "test", ptrFloat(100), 100, getTime)
	finished.FinishedTime = ptrFloat(4)
	if got := progressTextPlain(t, column.Render(finished)); got != " " {
		t.Fatalf("finished spinner = %q, want space", got)
	}
	// Finished text may be markup.
	added := NewSpinnerColumn(WithSpinnerColumnFinishedText("[green]done"))
	if got := progressTextPlain(t, added.Render(finished)); got != "done" {
		t.Fatalf("finished spinner = %q, want done", got)
	}
	// A custom spinner name and table column.
	custom := NewSpinnerColumn(
		WithSpinnerColumnName("line"),
		WithSpinnerColumnTableColumn(tablepkg.NewColumn("")),
	)
	if custom.Spinner == nil || custom.TableColumn == nil {
		t.Fatalf("expected custom spinner and table column")
	}
}

func TestProgressSimpleColumns(t *testing.T) {
	// DownloadColumn uses decimal units by default.
	decimalDownload := NewDownloadColumn()
	decimalTask := NewTask(1, "test", ptrFloat(1000), 500, progressFixedTime(1.0))
	if got := progressTextPlain(t, decimalDownload.Render(decimalTask)); got != "0.5/1.0 kB" {
		t.Fatalf("download = %q", got)
	}
	// DownloadColumn binary units.
	binaryDownload := NewDownloadColumn(WithDownloadColumnBinaryUnits(true))
	binaryTask := NewTask(1, "test", ptrFloat(1024), 512, progressFixedTime(1.0))
	if got := progressTextPlain(t, binaryDownload.Render(binaryTask)); got != "0.5/1.0 KiB" {
		t.Fatalf("binary download = %q", got)
	}
	// Unknown total renders "?".
	noTotal := NewTask(2, "test", nil, 500, progressFixedTime(1.0))
	if got := progressTextPlain(t, decimalDownload.Render(noTotal)); got != "500/? bytes" {
		t.Fatalf("download no total = %q", got)
	}
	// Byte precision is 0.
	bytesTask := NewTask(3, "test", ptrFloat(10), 5, progressFixedTime(1.0))
	if got := progressTextPlain(t, decimalDownload.Render(bytesTask)); got != "5/10 bytes" {
		t.Fatalf("download bytes = %q", got)
	}

	fileSize := NewFileSizeColumn()
	if got := progressTextPlain(t, fileSize.Render(decimalTask)); got != "500 bytes" {
		t.Fatalf("file size = %q", got)
	}
	fileSizeTask := NewTask(4, "test", ptrFloat(1500), 1500, progressFixedTime(1.0))
	if got := progressTextPlain(t, fileSize.Render(fileSizeTask)); got != "1.5 kB" {
		t.Fatalf("file size = %q", got)
	}
	totalFileSize := NewTotalFileSizeColumn()
	if got := progressTextPlain(t, totalFileSize.Render(fileSizeTask)); got != "1.5 kB" {
		t.Fatalf("total file size = %q", got)
	}
	if got := progressTextPlain(t, totalFileSize.Render(noTotal)); got != "" {
		t.Fatalf("total file size no total = %q, want empty", got)
	}

	mofN := NewMofNCompleteColumn()
	mofNTask := NewTask(5, "test", ptrFloat(1000), 10, progressFixedTime(1.0))
	if got := progressTextPlain(t, mofN.Render(mofNTask)); got != "  10/1000" {
		t.Fatalf("mofn = %q", got)
	}
	if got := progressTextPlain(t, mofN.Render(noTotal)); got != "500/?" {
		t.Fatalf("mofn no total = %q", got)
	}
	mofNSeparator := NewMofNCompleteColumn(WithMofNCompleteColumnSeparator(" of "))
	if got := progressTextPlain(t, mofNSeparator.Render(mofNTask)); got != "  10 of 1000" {
		t.Fatalf("mofn separator = %q", got)
	}

	speed := NewTransferSpeedColumn()
	if got := progressTextPlain(t, speed.Render(NewTask(6, "test", ptrFloat(100), 0, progressFixedTime(1.0)))); got != "?" {
		t.Fatalf("transfer speed = %q, want ?", got)
	}
	speedTask := NewTask(7, "test", ptrFloat(100), 10, progressFixedTime(1.0))
	speedTask.StartTime = ptrFloat(0)
	speedTask.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 1, Completed: 1500}}
	if got := progressTextPlain(t, speed.Render(speedTask)); got != "1.5 kB/s" {
		t.Fatalf("transfer speed = %q", got)
	}
	// finished_speed takes precedence once set.
	speedTask.FinishedSpeed = ptrFloat(2000)
	if got := progressTextPlain(t, speed.Render(speedTask)); got != "2.0 kB/s" {
		t.Fatalf("finished transfer speed = %q", got)
	}
	// A zero finished speed falls back to the estimated speed.
	speedTask.FinishedSpeed = ptrFloat(0)
	if got := progressTextPlain(t, speed.Render(speedTask)); got != "1.5 kB/s" {
		t.Fatalf("zero finished speed = %q", got)
	}

	// TaskProgressColumn.render_speed.
	taskProgress := NewTaskProgressColumn()
	speedCases := []struct {
		speed *float64
		want  string
	}{
		{nil, ""},
		{ptrFloat(5), "5.0 it/s"},
		{ptrFloat(5000), "5.0×10³ it/s"},
		{ptrFloat(8888888), "8.9×10⁶ it/s"},
	}
	for _, test := range speedCases {
		if got := taskProgress.RenderSpeed(test.speed).Plain(); got != test.want {
			t.Fatalf("render speed %v = %q, want %q", test.speed, got, test.want)
		}
	}
	// TaskProgressColumn percentage rendering.
	progressTask := NewTask(8, "test", ptrFloat(100), 20, progressFixedTime(1.0))
	if got := progressTextPlain(t, taskProgress.Render(progressTask)); got != " 20%" {
		t.Fatalf("task progress = %q, want %q", got, " 20%")
	}
	// TaskProgressColumn with unknown total and show_speed.
	showSpeed := NewTaskProgressColumn(WithTaskProgressColumnShowSpeed(true))
	unknownSpeed := NewTask(9, "test", nil, 10, progressFixedTime(1.0))
	unknownSpeed.StartTime = ptrFloat(0)
	unknownSpeed.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 1, Completed: 5}}
	if got := progressTextPlain(t, showSpeed.Render(unknownSpeed)); got != "5.0 it/s" {
		t.Fatalf("task progress speed = %q", got)
	}
	unknownSpeed.FinishedSpeed = ptrFloat(1000)
	if got := progressTextPlain(t, showSpeed.Render(unknownSpeed)); got != "1.0×10³ it/s" {
		t.Fatalf("task progress finished speed = %q", got)
	}
	// Without show_speed an unknown total renders text_format_no_percentage.
	noPercent := NewTaskProgressColumn(WithTaskProgressColumnTextFormatNoPercentage("--"))
	if got := progressTextPlain(t, noPercent.Render(noTotal)); got != "--" {
		t.Fatalf("no percentage = %q, want --", got)
	}
	if got := progressTextPlain(t, taskProgress.Render(noTotal)); got != "" {
		t.Fatalf("default no percentage = %q, want empty", got)
	}
}

func TestProgressTask(t *testing.T) {
	// Fresh task properties.
	task := NewTask(TaskID(1), "foo", ptrFloat(100), 0, progressFixedTime(1))
	if task.Elapsed() != nil || task.Finished() || task.Percentage() != 0.0 || task.Speed() != nil || task.TimeRemaining() != nil {
		t.Fatalf("fresh task properties unexpected: elapsed=%v finished=%v pct=%v speed=%v remaining=%v",
			task.Elapsed(), task.Finished(), task.Percentage(), task.Speed(), task.TimeRemaining())
	}
	if task.Started() {
		t.Fatalf("fresh task should not be started")
	}
	if task.Remaining() == nil || *task.Remaining() != 100 {
		t.Fatalf("remaining = %v, want 100", task.Remaining())
	}

	// Start / elapsed semantics.
	currentTime := 1.0
	clock := func() float64 { return currentTime }
	task = NewTask(TaskID(1), "foo", ptrFloat(100), 0, clock)
	start := currentTime
	task.StartTime = &start
	if !task.Started() || task.Elapsed() == nil || *task.Elapsed() != 0 {
		t.Fatalf("started task elapsed = %v, want 0", task.Elapsed())
	}
	currentTime += 1
	if got := *task.Elapsed(); got != 1 {
		t.Fatalf("elapsed = %v, want 1", got)
	}
	currentTime += 1
	stop := currentTime
	task.StopTime = &stop
	currentTime += 1
	if got := *task.Elapsed(); got != 2 {
		t.Fatalf("stopped elapsed = %v, want 2", got)
	}

	// Zero total and nil total percentages are zero.
	zeroTotal := NewTask(TaskID(1), "foo", ptrFloat(0), 0, progressFixedTime(1))
	if zeroTotal.Percentage() != 0 {
		t.Fatalf("zero total percentage = %v", zeroTotal.Percentage())
	}
	nilTotal := NewTask(TaskID(2), "foo", nil, 50, progressFixedTime(1))
	if nilTotal.Percentage() != 0 || nilTotal.Remaining() != nil {
		t.Fatalf("nil total percentage/remaining unexpected")
	}

	// Percentage clamping.
	over := NewTask(TaskID(3), "foo", ptrFloat(100), 150, progressFixedTime(1))
	if over.Percentage() != 100 {
		t.Fatalf("clamped percentage = %v, want 100", over.Percentage())
	}
	under := NewTask(TaskID(4), "foo", ptrFloat(100), -10, progressFixedTime(1))
	if under.Percentage() != 0 {
		t.Fatalf("clamped percentage = %v, want 0", under.Percentage())
	}

	// Speed and time remaining.
	speedTask := NewTask(TaskID(5), "foo", ptrFloat(10), 4, progressFixedTime(5))
	speedTask.StartTime = ptrFloat(0)
	speedTask.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 2, Completed: 4}}
	if speed := speedTask.Speed(); speed == nil || *speed != 2 {
		t.Fatalf("speed = %v, want 2", speed)
	}
	if remaining := speedTask.TimeRemaining(); remaining == nil || *remaining != 3 {
		t.Fatalf("time remaining = %v, want 3", remaining)
	}
	// Single sample and zero elapsed have no speed.
	single := NewTask(TaskID(6), "foo", ptrFloat(10), 4, progressFixedTime(5))
	single.StartTime = ptrFloat(0)
	single.progress = []ProgressSample{{Timestamp: 1, Completed: 4}}
	if single.Speed() != nil {
		t.Fatalf("single sample speed = %v, want nil", *single.Speed())
	}
	sameTime := NewTask(TaskID(7), "foo", ptrFloat(10), 4, progressFixedTime(5))
	sameTime.StartTime = ptrFloat(0)
	sameTime.progress = []ProgressSample{{Timestamp: 1, Completed: 1}, {Timestamp: 1, Completed: 4}}
	if sameTime.Speed() != nil {
		t.Fatalf("same time speed = %v, want nil", *sameTime.Speed())
	}
	// Not started tasks have no speed.
	notStarted := NewTask(TaskID(8), "foo", ptrFloat(10), 4, progressFixedTime(5))
	notStarted.progress = []ProgressSample{{Timestamp: 0, Completed: 1}, {Timestamp: 2, Completed: 4}}
	if notStarted.Speed() != nil {
		t.Fatalf("not started speed = %v, want nil", *notStarted.Speed())
	}
	// Finished tasks have zero time remaining.
	finished := NewTask(TaskID(9), "foo", ptrFloat(10), 10, progressFixedTime(5))
	finished.StartTime = ptrFloat(0)
	finished.FinishedTime = ptrFloat(3)
	if remaining := finished.TimeRemaining(); remaining == nil || *remaining != 0 {
		t.Fatalf("finished time remaining = %v, want 0", remaining)
	}
	// Unknown total has no time remaining.
	unknown := NewTask(TaskID(10), "foo", nil, 4, progressFixedTime(5))
	unknown.StartTime = ptrFloat(0)
	unknown.progress = []ProgressSample{{Timestamp: 0, Completed: 0}, {Timestamp: 2, Completed: 4}}
	if unknown.TimeRemaining() != nil {
		t.Fatalf("unknown total time remaining = %v, want nil", *unknown.TimeRemaining())
	}
	// Task options.
	custom := NewTask(TaskID(11), "desc", ptrFloat(5), 1, progressFixedTime(1),
		WithTaskVisible(false),
		WithTaskFields(map[string]any{"a": 1}),
		WithTaskFinishedTime(ptrFloat(2)),
		WithTaskFinishedSpeed(ptrFloat(3)),
	)
	if custom.Visible || custom.Fields["a"] != 1 || *custom.FinishedTime != 2 || *custom.FinishedSpeed != 3 {
		t.Fatalf("task options not applied: %+v", custom)
	}
	// Reset clears progress and finished state.
	custom.Reset()
	if custom.Finished() || custom.FinishedSpeed != nil || len(custom.progress) != 0 {
		t.Fatalf("reset did not clear task state")
	}
	// Repr.
	repr := NewTask(TaskID(1), "foo", ptrFloat(100), 20, progressFixedTime(1)).Repr()
	if !strings.HasPrefix(repr, "Task(id=1, description='foo', total=100.0, completed=20.0)") {
		t.Fatalf("repr = %q", repr)
	}
}

func progressMakeProgress(t *testing.T) (*Progress, *bytes.Buffer) {
	t.Helper()
	clock := newProgressMockClock(0.0, true)
	console, buffer := liveProgressTestConsole()
	progress := NewProgress(nil,
		WithProgressConsole(console),
		WithProgressGetTime(clock.Now),
		WithProgressAutoRefresh(false),
	)
	progress.AddTask("foo")
	progress.AddTask("bar", WithAddTaskTotalValue(30))
	progress.Advance(1, 16)
	progress.AddTask("baz", WithAddTaskVisible(false))
	progress.AddTask("egg")
	progress.RemoveTask(3)
	progress.AddTask("foo2", WithAddTaskCompleted(50), WithAddTaskStart(false))
	progress.StopTask(4)
	progress.StartTask(4)
	progress.Update(4,
		WithUpdateTotal(200),
		WithUpdateAdvance(50),
		WithUpdateCompleted(200),
		WithUpdateVisible(true),
		WithUpdateRefresh(true),
	)
	progress.StopTask(4)
	return progress, buffer
}

func TestProgressTaskIDsAndFinished(t *testing.T) {
	progress, _ := progressMakeProgress(t)
	ids := progress.TaskIDs()
	want := []TaskID{0, 1, 2, 4}
	if len(ids) != len(want) {
		t.Fatalf("task IDs = %v, want %v", ids, want)
	}
	for index := range want {
		if ids[index] != want[index] {
			t.Fatalf("task IDs = %v, want %v", ids, want)
		}
	}
	if len(progress.Tasks()) != 4 {
		t.Fatalf("tasks = %d, want 4", len(progress.Tasks()))
	}
	if progress.Finished() {
		t.Fatalf("progress should not be finished")
	}
	// Completed tasks report finished progress.
	allDone := NewProgress(nil, WithProgressAutoRefresh(false))
	taskID := allDone.AddTask("bar", WithAddTaskTotalValue(10))
	allDone.Update(taskID, WithUpdateCompleted(10))
	if !allDone.Finished() {
		t.Fatalf("expected finished progress")
	}
	// External task values from make_progress.
	tasks := progress.Tasks()
	if tasks[0].Completed != 0 || tasks[1].Completed != 16 || tasks[2].Visible {
		t.Fatalf("unexpected task state")
	}
	if tasks[3].Completed != 200 || !tasks[3].Visible || tasks[3].Description != "foo2" {
		t.Fatalf("unexpected foo2 task: %+v", tasks[3])
	}
	if tasks[3].Total == nil || *tasks[3].Total != 200 {
		t.Fatalf("foo2 total = %v, want 200", tasks[3].Total)
	}
}

func TestProgressRender(t *testing.T) {
	progress, buffer := progressMakeProgress(t)
	progress.Start()
	progress.Enter()
	progress.Exit()
	progress.Stop()
	want := "\u001b[?25lfoo  \u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m  0%\u001b[0m \u001b[36m-:--:--\u001b[0m\nbar  \u001b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━━━━\u001b[0m\u001b[38;5;237m╺\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m 53%\u001b[0m \u001b[36m-:--:--\u001b[0m\nfoo2 \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[36m0:00:00\u001b[0m\r\u001b[2K\u001b[1A\u001b[2K\u001b[1A\u001b[2Kfoo  \u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m  0%\u001b[0m \u001b[36m-:--:--\u001b[0m\nbar  \u001b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━━━━\u001b[0m\u001b[38;5;237m╺\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m 53%\u001b[0m \u001b[36m-:--:--\u001b[0m\nfoo2 \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[36m0:00:00\u001b[0m\n\u001b[?25h"
	if got := buffer.String(); got != want {
		t.Fatalf("render mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestProgressExpandBar(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(10))
	progress := NewProgress([]ProgressColumn{NewBarColumn(WithBarColumnWidth(nil))},
		WithProgressConsole(console),
		WithProgressGetTime(progressFixedTime(1.0)),
		WithProgressAutoRefresh(false),
	)
	progress.AddTask("foo")
	progress.Enter()
	progress.Exit()
	want := "\u001b[?25l\u001b[38;5;237m━━━━━━━━━━\u001b[0m\r\u001b[2K\u001b[38;5;237m━━━━━━━━━━\u001b[0m\n\u001b[?25h"
	if got := buffer.String(); got != want {
		t.Fatalf("expand bar mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestProgressPulsingBar(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(10))
	progress := NewProgress([]ProgressColumn{NewBarColumn(WithBarColumnWidth(nil))},
		WithProgressConsole(console),
		WithProgressGetTime(progressFixedTime(1.0)),
		WithProgressAutoRefresh(false),
	)
	progress.AddTask("foo", WithAddTaskTotal(nil))
	progress.Enter()
	progress.Exit()
	want := "\u001b[?25l\u001b[38;2;153;48;86m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;249;38;114m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\r\u001b[2K\u001b[38;2;153;48;86m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;249;38;114m━\u001b[0m\u001b[38;2;244;38;112m━\u001b[0m\u001b[38;2;230;39;108m━\u001b[0m\u001b[38;2;209;42;102m━\u001b[0m\u001b[38;2;183;44;94m━\u001b[0m\n\u001b[?25h"
	if got := buffer.String(); got != want {
		t.Fatalf("pulsing bar mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestProgressTrack(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60))
	clock := newProgressMockClock(0.0, true)
	test := []string{"foo", "bar", "baz"}
	var got []string
	for value := range Track(test,
		WithTrackDescription("test"),
		WithTrackConsole(console),
		WithTrackAutoRefresh(false),
		WithTrackGetTime(clock.Now),
	) {
		got = append(got, value)
	}
	if strings.Join(got, ",") != "foo,bar,baz" {
		t.Fatalf("tracked values = %v", got)
	}
	want := "\u001b[?25l\r\u001b[2Ktest \u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m  0%\u001b[0m \u001b[36m-:--:--\u001b[0m\r\u001b[2Ktest \u001b[38;2;249;38;114m━━━━━━━━━━━━━\u001b[0m\u001b[38;5;237m╺\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m 33%\u001b[0m \u001b[36m-:--:--\u001b[0m\r\u001b[2Ktest \u001b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m\u001b[38;2;249;38;114m╸\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━\u001b[0m \u001b[35m 67%\u001b[0m \u001b[36m0:00:06\u001b[0m\r\u001b[2Ktest \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[33m0:00:19\u001b[0m\r\u001b[2Ktest \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[33m0:00:19\u001b[0m\n\u001b[?25h"
	if output := buffer.String(); output != want {
		t.Fatalf("track output mismatch\ngot:  %q\nwant: %q", output, want)
	}
	// Disabled track produces no output.
	apiConsole, apiBuffer := liveProgressTestConsole(consolepkg.WithWidth(60))
	values := 0
	for range Track([]int{1, 2, 3}, WithTrackConsole(apiConsole), WithTrackAutoRefresh(false), WithTrackGetTime(clock.Now), WithTrackDisable(true)) {
		values++
	}
	if values != 3 {
		t.Fatalf("tracked %d values, want 3", values)
	}
	if apiBuffer.Len() != 0 {
		t.Fatalf("disabled track produced output: %q", apiBuffer.String())
	}
}

func TestProgressTrackMethod(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60))
	clock := newProgressMockClock(0.0, true)
	progress := NewProgress(nil,
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
		WithProgressGetTime(clock.Now),
	)
	test := []any{"foo", "bar", "baz"}
	var got []string
	progress.Enter()
	for value := range progress.Track(test, WithTrackDescription("test")) {
		got = append(got, value.(string))
	}
	progress.Exit()
	if strings.Join(got, ",") != "foo,bar,baz" {
		t.Fatalf("tracked values = %v", got)
	}
	want := "\u001b[?25l\r\u001b[2Ktest \u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m  0%\u001b[0m \u001b[36m-:--:--\u001b[0m\r\u001b[2Ktest \u001b[38;2;249;38;114m━━━━━━━━━━━━━\u001b[0m\u001b[38;5;237m╺\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m 33%\u001b[0m \u001b[36m-:--:--\u001b[0m\r\u001b[2Ktest \u001b[38;2;249;38;114m━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m\u001b[38;2;249;38;114m╸\u001b[0m\u001b[38;5;237m━━━━━━━━━━━━━\u001b[0m \u001b[35m 67%\u001b[0m \u001b[36m0:00:06\u001b[0m\r\u001b[2Ktest \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[36m0:00:00\u001b[0m\r\u001b[2Ktest \u001b[38;2;114;156;31m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\u001b[0m \u001b[35m100%\u001b[0m \u001b[36m0:00:00\u001b[0m\n\u001b[?25h"
	if output := buffer.String(); output != want {
		t.Fatalf("progress track output mismatch\ngot:  %q\nwant: %q", output, want)
	}
	// Tracking an existing task uses its own total and description.
	existingConsole, _ := liveProgressTestConsole(consolepkg.WithWidth(60))
	existing := NewProgress(nil, WithProgressConsole(existingConsole), WithProgressAutoRefresh(false), WithProgressGetTime(clock.Now))
	taskID := existing.AddTask("custom", WithAddTaskTotalValue(5))
	existing.Enter()
	count := 0
	for range ProgressTrack(existing, []int{1, 2, 3}, WithTrackTaskID(taskID), WithTrackDescription("ignored")) {
		count++
	}
	existing.Exit()
	if count != 3 {
		t.Fatalf("tracked %d values, want 3", count)
	}
	task := existing.Tasks()[0]
	// As in Python, tracking an existing task updates its total from the
	// sequence length.
	if task.Completed != 3 || task.Description != "custom" || task.Total == nil || *task.Total != 3 {
		t.Fatalf("existing task state = %+v", task)
	}
	// Auto refresh tracking uses the track thread.
	threadConsole, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	threadProgress := NewProgress(nil, WithProgressConsole(threadConsole), WithProgressAutoRefresh(true), WithProgressGetTime(progressFixedTime(0)))
	threadTask := threadProgress.AddTask("threaded", WithAddTaskTotalValue(3))
	threadProgress.Enter()
	seen := 0
	for range ProgressTrack(threadProgress, []int{1, 2, 3}, WithTrackTaskID(threadTask), WithTrackUpdatePeriod(0.005)) {
		seen++
		time.Sleep(20 * time.Millisecond)
	}
	threadProgress.Exit()
	if seen != 3 {
		t.Fatalf("tracked %d values, want 3", seen)
	}
	if task := threadProgress.Tasks()[0]; task.Completed < 3 {
		t.Fatalf("auto-refresh task completed = %v, want >= 3", task.Completed)
	}
}

func TestProgressColumnsRender(t *testing.T) {
	clock := newProgressMockClock(0.0, true)
	console, buffer := liveProgressTestConsole(
		consolepkg.WithWidth(80),
		consolepkg.WithLogTimeFormat("[TIME]"),
		consolepkg.WithLogPath(false),
	)
	progress := NewProgress(AsProgressColumns(
		"test",
		NewTextColumn("{task.description}"),
		NewBarColumn(WithBarColumnWidth(nil)),
		NewTimeRemainingColumn(),
		NewTimeElapsedColumn(),
		NewFileSizeColumn(),
		NewTotalFileSizeColumn(),
		NewDownloadColumn(),
		NewTransferSpeedColumn(),
		NewMofNCompleteColumn(),
		NewMofNCompleteColumn(WithMofNCompleteColumnSeparator(" of ")),
	),
		WithProgressTransient(true),
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
		WithProgressGetTime(clock.Now),
	)
	task1 := progress.AddTask("foo", WithAddTaskTotalValue(10))
	task2 := progress.AddTask("bar", WithAddTaskTotalValue(7))
	progress.Enter()
	for n := 0; n < 4; n++ {
		progress.Advance(task1, 3)
		progress.Advance(task2, 4)
	}
	console.Print("foo")
	console.Log("hello")
	console.Print("world")
	progress.Refresh()
	progress.Exit()
	want := "\u001b[?25ltest foo \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:07\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m10 bytes\u001b[0m \u001b[32m0/10 bytes\u001b[0m \u001b[31m?\u001b[0m \u001b[32m 0/10\u001b[0m \u001b[32m 0 of 10\u001b[0m\ntest bar \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:18\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m7 bytes \u001b[0m \u001b[32m0/7 bytes \u001b[0m \u001b[31m?\u001b[0m \u001b[32m0/7  \u001b[0m \u001b[32m0 of 7  \u001b[0m\r\u001b[2K\u001b[1A\u001b[2Kfoo\ntest foo \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:07\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m10 bytes\u001b[0m \u001b[32m0/10 bytes\u001b[0m \u001b[31m?\u001b[0m \u001b[32m 0/10\u001b[0m \u001b[32m 0 of 10\u001b[0m\ntest bar \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:18\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m7 bytes \u001b[0m \u001b[32m0/7 bytes \u001b[0m \u001b[31m?\u001b[0m \u001b[32m0/7  \u001b[0m \u001b[32m0 of 7  \u001b[0m\r\u001b[2K\u001b[1A\u001b[2K\u001b[2;36m[TIME]\u001b[0m\u001b[2;36m \u001b[0mhello                                                                    \ntest foo \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:07\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m10 bytes\u001b[0m \u001b[32m0/10 bytes\u001b[0m \u001b[31m?\u001b[0m \u001b[32m 0/10\u001b[0m \u001b[32m 0 of 10\u001b[0m\ntest bar \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:18\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m7 bytes \u001b[0m \u001b[32m0/7 bytes \u001b[0m \u001b[31m?\u001b[0m \u001b[32m0/7  \u001b[0m \u001b[32m0 of 7  \u001b[0m\r\u001b[2K\u001b[1A\u001b[2Kworld\ntest foo \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:07\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m10 bytes\u001b[0m \u001b[32m0/10 bytes\u001b[0m \u001b[31m?\u001b[0m \u001b[32m 0/10\u001b[0m \u001b[32m 0 of 10\u001b[0m\ntest bar \u001b[38;5;237m━━━━━━━━━━\u001b[0m \u001b[36m-:--:--\u001b[0m \u001b[33m0:00:18\u001b[0m \u001b[32m0 bytes\u001b[0m \u001b[32m7 bytes \u001b[0m \u001b[32m0/7 bytes \u001b[0m \u001b[31m?\u001b[0m \u001b[32m0/7  \u001b[0m \u001b[32m0 of 7  \u001b[0m\r\u001b[2K\u001b[1A\u001b[2Ktest foo \u001b[38;2;114;156;31m━━━━━━━\u001b[0m \u001b[36m0:00:00\u001b[0m \u001b[33m0:00:34\u001b[0m \u001b[32m12     \u001b[0m \u001b[32m10     \u001b[0m \u001b[32m12/10   \u001b[0m \u001b[31m1      \u001b[0m \u001b[32m12/10\u001b[0m \u001b[32m12 of 10\u001b[0m\n                                 \u001b[32mbytes  \u001b[0m \u001b[32mbytes  \u001b[0m \u001b[32mbytes   \u001b[0m \u001b[31mbyte/s \u001b[0m               \ntest bar \u001b[38;2;114;156;31m━━━━━━━\u001b[0m \u001b[36m0:00:00\u001b[0m \u001b[33m0:00:29\u001b[0m \u001b[32m16     \u001b[0m \u001b[32m7 bytes\u001b[0m \u001b[32m16/7    \u001b[0m \u001b[31m2      \u001b[0m \u001b[32m16/7 \u001b[0m \u001b[32m16 of 7 \u001b[0m\n                                 \u001b[32mbytes  \u001b[0m         \u001b[32mbytes   \u001b[0m \u001b[31mbytes/s\u001b[0m               \r\u001b[2K\u001b[1A\u001b[2K\u001b[1A\u001b[2K\u001b[1A\u001b[2Ktest foo \u001b[38;2;114;156;31m━━━━━━━\u001b[0m \u001b[36m0:00:00\u001b[0m \u001b[33m0:00:34\u001b[0m \u001b[32m12     \u001b[0m \u001b[32m10     \u001b[0m \u001b[32m12/10   \u001b[0m \u001b[31m1      \u001b[0m \u001b[32m12/10\u001b[0m \u001b[32m12 of 10\u001b[0m\n                                 \u001b[32mbytes  \u001b[0m \u001b[32mbytes  \u001b[0m \u001b[32mbytes   \u001b[0m \u001b[31mbyte/s \u001b[0m               \ntest bar \u001b[38;2;114;156;31m━━━━━━━\u001b[0m \u001b[36m0:00:00\u001b[0m \u001b[33m0:00:29\u001b[0m \u001b[32m16     \u001b[0m \u001b[32m7 bytes\u001b[0m \u001b[32m16/7    \u001b[0m \u001b[31m2      \u001b[0m \u001b[32m16/7 \u001b[0m \u001b[32m16 of 7 \u001b[0m\n                                 \u001b[32mbytes  \u001b[0m         \u001b[32mbytes   \u001b[0m \u001b[31mbytes/s\u001b[0m               \n\u001b[?25h\r\u001b[1A\u001b[2K\u001b[1A\u001b[2K\u001b[1A\u001b[2K\u001b[1A\u001b[2K"
	if got := buffer.String(); got != want {
		t.Fatalf("columns render mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestProgressMaxRefresh(t *testing.T) {
	clock := newProgressMockClock(0.0, true)
	console, _ := liveProgressTestConsole(consolepkg.WithColorSystem(nil))
	column := NewTextColumn("{task.description}")
	column.MaxRefresh = 3
	progress := NewProgress([]ProgressColumn{column},
		WithProgressGetTime(clock.Now),
		WithProgressAutoRefresh(false),
		WithProgressConsole(console),
	)
	console.BeginCapture()
	progress.Enter()
	taskID := progress.AddTask("start")
	for tick := 0; tick < 6; tick++ {
		progress.Update(taskID, WithUpdateDescription(fmt.Sprintf("tick %d", tick)))
		progress.Refresh()
	}
	progress.Exit()
	result := console.EndCapture()
	want := "\u001b[?25l\r\u001b[2Kstart\r\u001b[2Kstart\r\u001b[2Ktick 1\r\u001b[2Ktick 1\r\u001b[2Ktick 3\r\u001b[2Ktick 3\r\u001b[2Ktick 5\r\u001b[2Ktick 5\n\u001b[?25h"
	if result != want {
		t.Fatalf("max refresh mismatch\ngot:  %q\nwant: %q", result, want)
	}
}

func TestProgressReset(t *testing.T) {
	progress := NewProgress(nil, WithProgressAutoRefresh(false))
	taskID := progress.AddTask("foo")
	progress.Advance(taskID, 1)
	progress.Advance(taskID, 1)
	progress.Advance(taskID, 1)
	progress.Advance(taskID, 7)
	task := progress.Tasks()[0]
	if task.Completed != 10 {
		t.Fatalf("completed = %v, want 10", task.Completed)
	}
	progress.Reset(taskID,
		WithResetTotal(200),
		WithResetCompleted(20),
		WithResetVisible(false),
		WithResetDescription("bar"),
		WithResetFields(map[string]any{"example": "egg"}),
	)
	if task.Total == nil || *task.Total != 200 {
		t.Fatalf("total = %v, want 200", task.Total)
	}
	if task.Completed != 20 {
		t.Fatalf("completed = %v, want 20", task.Completed)
	}
	if task.Visible {
		t.Fatalf("expected task to be hidden")
	}
	if task.Description != "bar" {
		t.Fatalf("description = %q", task.Description)
	}
	if task.Fields["example"] != "egg" || len(task.Fields) != 1 {
		t.Fatalf("fields = %v", task.Fields)
	}
	if len(task.progress) != 0 {
		t.Fatalf("expected empty progress samples")
	}
	if task.StartTime == nil {
		t.Fatalf("reset with default start should set start_time")
	}
	// Reset with start=false clears start_time.
	progress.Reset(taskID, WithResetStart(false))
	if progress.Tasks()[0].StartTime != nil {
		t.Fatalf("reset with start=false should clear start_time")
	}
}

func TestProgressCreateAndDefaults(t *testing.T) {
	progress := NewProgress(nil, WithProgressAutoRefresh(false))
	if !progress.Finished() {
		t.Fatalf("empty progress should be finished")
	}
	if len(progress.Tasks()) != 0 || len(progress.TaskIDs()) != 0 {
		t.Fatalf("empty progress should have no tasks")
	}
	columns := progress.Columns
	if len(columns) != 4 {
		t.Fatalf("default columns = %d, want 4", len(columns))
	}
	if _, ok := columns[0].(*TextColumn); !ok {
		t.Fatalf("column 0 = %T, want *TextColumn", columns[0])
	}
	if _, ok := columns[1].(*BarColumn); !ok {
		t.Fatalf("column 1 = %T, want *BarColumn", columns[1])
	}
	if _, ok := columns[2].(*TaskProgressColumn); !ok {
		t.Fatalf("column 2 = %T, want *TaskProgressColumn", columns[2])
	}
	if _, ok := columns[3].(*TimeRemainingColumn); !ok {
		t.Fatalf("column 3 = %T, want *TimeRemainingColumn", columns[3])
	}
	defaultColumns := ProgressDefaultColumns()
	if len(defaultColumns) != 4 {
		t.Fatalf("ProgressDefaultColumns = %d, want 4", len(defaultColumns))
	}
	// Mixed custom columns, including string shorthand.
	custom := NewProgress(AsProgressColumns(
		NewSpinnerColumn(),
		defaultColumns[0],
		defaultColumns[1],
		defaultColumns[2],
		defaultColumns[3],
		"Elapsed:",
		NewTimeElapsedColumn(),
	), WithProgressAutoRefresh(false))
	wantTypes := []string{"*progress.SpinnerColumn", "*progress.TextColumn", "*progress.BarColumn", "*progress.TaskProgressColumn", "*progress.TimeRemainingColumn", "*progress.TextColumn", "*progress.TimeElapsedColumn"}
	if len(custom.Columns) != len(wantTypes) {
		t.Fatalf("custom columns = %d, want %d", len(custom.Columns), len(wantTypes))
	}
	for index, column := range custom.Columns {
		gotType := fmt.Sprintf("%T", column)
		if gotType != wantTypes[index] {
			t.Fatalf("column %d = %s, want %s", index, gotType, wantTypes[index])
		}
	}
	// Invalid refresh rate panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic for refresh_per_second <= 0")
			}
		}()
		NewProgress(nil, WithProgressRefreshPerSecond(0))
	}()
	// Console accessor.
	console, _ := liveProgressTestConsole()
	withConsole := NewProgress(nil, WithProgressConsole(console), WithProgressAutoRefresh(false))
	if withConsole.Console() != console {
		t.Fatalf("Console() did not return the configured console")
	}
	// Options stored.
	configured := NewProgress(nil,
		WithProgressAutoRefresh(false),
		WithProgressSpeedEstimatePeriod(12.5),
		WithProgressExpand(true),
		WithProgressDisable(true),
		WithProgressTransient(true),
	)
	if configured.SpeedEstimatePeriod != 12.5 || !configured.Expand || !configured.Disable || !configured.Live.Transient {
		t.Fatalf("options not applied: %+v", configured)
	}
}

func TestProgressDisabled(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60))
	progress := NewProgress(nil, WithProgressConsole(console), WithProgressDisable(true))
	values := []any{"foo", "bar", "baz"}
	var got []string
	progress.Enter()
	if progress.Live.IsStarted() {
		t.Fatalf("live should not be started when progress is disabled")
	}
	for value := range progress.Track(values, WithTrackDescription("test")) {
		got = append(got, value.(string))
	}
	progress.Exit()
	if strings.Join(got, ",") != "foo,bar,baz" {
		t.Fatalf("tracked values = %v", got)
	}
	if buffer.Len() != 0 {
		t.Fatalf("disabled progress produced output: %q", buffer.String())
	}
	// Non-interactive disabled progress is also silent.
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithForceInteractive(false), consolepkg.WithForceTerminal(false))
	progress = NewProgress(nil, WithProgressConsole(console), WithProgressDisable(true))
	progress.Enter()
	for range progress.Track([]any{"foo", "bar", "baz"}, WithTrackDescription("test")) {
	}
	progress.Exit()
	if buffer.Len() != 0 {
		t.Fatalf("disabled non-interactive progress produced output: %q", buffer.String())
	}
}

func TestProgressEnabledStartsLive(t *testing.T) {
	console, _ := liveProgressTestConsole()
	progress := NewProgress(nil, WithProgressAutoRefresh(false), WithProgressConsole(console))
	progress.Enter()
	started := progress.Live.IsStarted()
	progress.Exit()
	if !started {
		t.Fatalf("live should be started when progress is enabled")
	}
	if progress.Live.IsStarted() {
		t.Fatalf("live should be stopped after exit")
	}
}

func TestProgressUpdate(t *testing.T) {
	clock := newProgressMockClock(10.0, true)
	progress := NewProgress(nil, WithProgressAutoRefresh(false), WithProgressGetTime(clock.Now))
	taskID := progress.AddTask("foo", WithAddTaskTotalValue(10), WithAddTaskCompleted(2))
	task := progress.Tasks()[0]
	if task.Completed != 2 || !task.Started() {
		t.Fatalf("initial task state: completed=%v started=%v", task.Completed, task.Started())
	}
	// Samples are appended only for positive updates.
	progress.Update(taskID, WithUpdateCompleted(2))
	if len(task.progress) != 0 {
		t.Fatalf("zero-progress update appended a sample: %v", task.progress)
	}
	progress.Update(taskID, WithUpdateAdvance(3))
	if task.Completed != 5 || len(task.progress) != 1 {
		t.Fatalf("advance update: completed=%v samples=%d", task.Completed, len(task.progress))
	}
	// Changing total resets the task progress.
	progress.Update(taskID, WithUpdateTotal(20))
	if task.Total == nil || *task.Total != 20 || len(task.progress) != 0 {
		t.Fatalf("total update did not reset: total=%v samples=%d", task.Total, len(task.progress))
	}
	// Updating to the same total does not reset.
	progress.Update(taskID, WithUpdateAdvance(1))
	progress.Update(taskID, WithUpdateTotal(20))
	if len(task.progress) != 1 {
		t.Fatalf("same total reset samples: %d", len(task.progress))
	}
	// Completing the task sets finished time and finished speed.
	progress.Update(taskID, WithUpdateAdvance(30))
	if !task.Finished() || task.FinishedTime == nil || task.FinishedSpeed != nil {
		t.Fatalf("update should set finished_time only: finished=%v time=%v speed=%v", task.Finished(), task.FinishedTime, task.FinishedSpeed)
	}
	// Description, visibility and fields.
	progress.Update(taskID,
		WithUpdateDescription("new"),
		WithUpdateVisible(false),
		WithUpdateFields(map[string]any{"k": "v"}),
	)
	if task.Description != "new" || task.Visible || task.Fields["k"] != "v" {
		t.Fatalf("update options not applied: %+v", task)
	}
	// Unknown task panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic for unknown task ID")
			}
		}()
		progress.Update(99, WithUpdateAdvance(1))
	}()
	// Remove unknown task panics; remove known task removes it.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic for removing unknown task ID")
			}
		}()
		progress.RemoveTask(99)
	}()
	progress.RemoveTask(taskID)
	if len(progress.Tasks()) != 0 || len(progress.TaskIDs()) != 0 {
		t.Fatalf("task not removed")
	}
	// Start/stop task manage start and stop times.
	progress = NewProgress(nil, WithProgressAutoRefresh(false), WithProgressGetTime(clock.Now))
	taskID = progress.AddTask("bar", WithAddTaskStart(false))
	if progress.Tasks()[0].StartTime != nil {
		t.Fatalf("start=false should leave start_time nil")
	}
	progress.StartTask(taskID)
	if progress.Tasks()[0].StartTime == nil {
		t.Fatalf("start_task did not set start_time")
	}
	firstStart := *progress.Tasks()[0].StartTime
	progress.StartTask(taskID)
	if *progress.Tasks()[0].StartTime != firstStart {
		t.Fatalf("start_task changed an existing start_time")
	}
	progress.StopTask(taskID)
	if progress.Tasks()[0].StopTime == nil {
		t.Fatalf("stop_task did not set stop_time")
	}
	// Stopping a task that never started sets start_time too.
	neverStarted := progress.AddTask("baz", WithAddTaskStart(false))
	progress.StopTask(neverStarted)
	if progress.Tasks()[1].StartTime == nil {
		t.Fatalf("stop_task should set start_time")
	}
	// Unknown task IDs panic for start/stop/advance/reset.
	for _, fn := range []func(){
		func() { progress.StartTask(99) },
		func() { progress.StopTask(99) },
		func() { progress.Advance(99) },
		func() { progress.Reset(99) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic for unknown task ID")
				}
			}()
			fn()
		}()
	}
}

func TestProgressAdvance(t *testing.T) {
	clock := newProgressMockClock(0.0, true)
	progress := NewProgress(nil, WithProgressAutoRefresh(false), WithProgressGetTime(clock.Now), WithProgressSpeedEstimatePeriod(2.0))
	taskID := progress.AddTask("foo", WithAddTaskTotalValue(5))
	task := progress.Tasks()[0]
	progress.Advance(taskID, 1)
	progress.Advance(taskID, 2)
	if task.Completed != 3 {
		t.Fatalf("completed = %v, want 3", task.Completed)
	}
	// Default advance is 1.
	progress.Advance(taskID)
	if task.Completed != 4 {
		t.Fatalf("completed = %v, want 4", task.Completed)
	}
	// Samples older than the speed estimate period are trimmed.
	clock.Tick(10)
	progress.Advance(taskID, 0)
	if len(task.progress) != 1 {
		t.Fatalf("old samples not trimmed: %d", len(task.progress))
	}
	// Completing sets finished time and speed.
	progress.Advance(taskID, 1)
	if !task.Finished() || task.FinishedTime == nil || task.FinishedSpeed == nil {
		t.Fatalf("advance completion did not set finished state")
	}
	// Samples are capped at 1000.
	progress = NewProgress(nil, WithProgressAutoRefresh(false), WithProgressGetTime(progressFixedTime(0)))
	taskID = progress.AddTask("bar", WithAddTaskTotalValue(10000))
	for index := 0; index < 1100; index++ {
		progress.Advance(taskID, 1)
	}
	if got := len(progress.Tasks()[0].progress); got != 1000 {
		t.Fatalf("samples = %d, want 1000", got)
	}
}

func TestProgressRenderable(t *testing.T) {
	clock := newProgressMockClock(0.0, true)
	console, _ := liveProgressTestConsole(consolepkg.WithColorSystem(nil))
	progress := NewProgress([]ProgressColumn{NewTextColumn("{task.description}")},
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
		WithProgressGetTime(clock.Now),
		WithProgressExpand(true),
	)
	progress.AddTask("hello", WithAddTaskTotalValue(10))
	output := liveProgressRenderConsole(console, progress)
	if !strings.Contains(output, "hello") {
		t.Fatalf("progress render output missing description: %q", output)
	}
	// GetRenderable / GetRenderables.
	renderables := progress.GetRenderables()
	if len(renderables) != 1 {
		t.Fatalf("GetRenderables = %d, want 1", len(renderables))
	}
	if _, ok := renderables[0].(*tablepkg.Table); !ok {
		t.Fatalf("GetRenderables[0] = %T, want *Table", renderables[0])
	}
	if _, ok := progress.GetRenderable().(*core.Group); !ok {
		t.Fatalf("GetRenderable = %T, want *Group", progress.GetRenderable())
	}
	// Refresh while not started is a no-op.
	progress.Refresh()
	if progress.Live.IsStarted() {
		t.Fatalf("refresh should not start live")
	}
}

func TestProgressFormatTaskText(t *testing.T) {
	task := NewTask(TaskID(1), "test", ptrFloat(200), 100, progressFixedTime(1.0))
	task.Fields["key"] = "value"
	task.Fields["num"] = 42
	cases := []struct {
		format string
		want   string
	}{
		{"{task.description}", "test"},
		{"{task.completed}/{task.total:.0f}", "100.0/200"},
		{"{task.percentage:>3.0f}%", " 50%"},
		{"{task.percentage:>3.1f}%", "50.0%"},
		{"{task.fields[key]}", "value"},
		{"{task.fields[num]:04d}", "0042"},
		{"{{literal}}", "{literal}"},
		{"{task.completed:,.1f}", "100.0"},
		{"{task.completed:05d}", "00100"},
		{"{task.total:g}", "200"},
		{"{task.id:03d}", "001"},
		{"{task.total!s}", "200.0"},
		{"{task.total!r}", "200.0"},
		{"{task.fields[key]!r}", "'value'"},
		{"{task.total:>8.1f}", "   200.0"},
		{"{task.total:^8.1f}", " 200.0  "},
		{"{task.total:<8.1f}", "200.0   "},
		{"{task.total:08.1f}", "000200.0"},
		{"{task.total:.2e}", "2.00e+02"},
		{"{task.percentage:.0f}%", "50%"},
		{"{task.visible!s}", "True"},
		{"{task.started!s}", "False"},
		{"{task.finished!s}", "False"},
		{"{task.remaining:.0f}", "100"},
		{"plain", "plain"},
	}
	for _, test := range cases {
		if got := formatTaskText(test.format, task); got != test.want {
			t.Fatalf("formatTaskText(%q) = %q, want %q", test.format, got, test.want)
		}
	}
	// Missing field panics with an unknown field error.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic for missing field")
			}
		}()
		formatTaskText("{task.fields[nope]}", task)
	}()
	// Unknown attribute panics with an unknown attribute error.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic for unknown attribute")
			}
		}()
		formatTaskText("{task.nope}", task)
	}()
	// Fields may be accessed without a format spec.
	task.Total = nil
	if got := formatTaskText("{task.total}", task); got != "None" {
		t.Fatalf("nil total = %q, want None", got)
	}
	if got := formatTaskText("{task.time_remaining}", task); got != "None" {
		t.Fatalf("nil time remaining = %q, want None", got)
	}
	// Task formatted directly uses its repr.
	if got := formatTaskText("{task}", task); !strings.HasPrefix(got, "Task(id=1") {
		t.Fatalf("task format = %q", got)
	}
}

func TestProgressTrackThread(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	progress := NewProgress(nil, WithProgressConsole(console), WithProgressAutoRefresh(false))
	taskID := progress.AddTask("foo")
	thread := newTrackThread(progress, taskID, 0.1)
	if thread.Completed() != 0 {
		t.Fatalf("initial completed = %d, want 0", thread.Completed())
	}
	// When live is not started the thread performs a final update on exit.
	thread.Increment(1)
	thread.start()
	deadline := time.Now().Add(2 * time.Second)
	for {
		progress.mu.Lock()
		completed := progress.tasks[taskID].Completed
		progress.mu.Unlock()
		if completed >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("track thread did not update progress")
		}
		time.Sleep(10 * time.Millisecond)
	}
	thread.Increment(1)
	thread.stop()
	progress.mu.Lock()
	final := progress.tasks[taskID].Completed
	progress.mu.Unlock()
	// The thread already exited (live was not started) so its final update
	// recorded the value at the time it stopped.
	if final != 1 {
		t.Fatalf("final completed = %v, want 1", final)
	}
	// While live is started the thread advances the task periodically.
	progress.Enter()
	defer progress.Exit()
	thread2 := newTrackThread(progress, taskID, 0.01)
	thread2.start()
	thread2.Increment(1)
	deadline = time.Now().Add(2 * time.Second)
	for {
		progress.mu.Lock()
		completed := progress.tasks[taskID].Completed
		progress.mu.Unlock()
		if completed >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("track thread did not advance started progress")
		}
		time.Sleep(5 * time.Millisecond)
	}
	thread2.Increment(1)
	thread2.stop()
	progress.mu.Lock()
	final = progress.tasks[taskID].Completed
	progress.mu.Unlock()
	if final != 2 {
		t.Fatalf("started final completed = %v, want 2", final)
	}
}

func TestProgressOpenAndWrapFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")
	content := "Hello, World!"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	// Module-level Open (text mode by default).
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60))
	ctx, err := Open(path, WithReadConsole(console), WithReadAutoRefresh(false))
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	reader := ctx.Enter()
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll error: %v", err)
	}
	if string(data) != content {
		t.Fatalf("content = %q, want %q", string(data), content)
	}
	if reader.Name != path {
		t.Fatalf("reader.Name = %q, want %q", reader.Name, path)
	}
	if reader.Mode != "r" {
		t.Fatalf("reader.Mode = %q, want r", reader.Mode)
	}
	ctx.Close()
	if !reader.Closed() {
		t.Fatalf("reader should be closed")
	}
	if task := ctx.Progress.Tasks()[0]; task.Completed != float64(len(content)) || task.Total == nil || *task.Total != float64(len(content)) {
		t.Fatalf("task = completed %v total %v", task.Completed, task.Total)
	}

	// Module-level Open in binary mode, with an explicit total and description.
	ctx, err = Open(path,
		WithReadMode("rb"),
		WithReadTotal(5),
		WithReadDescription("load"),
		WithReadConsole(console),
		WithReadAutoRefresh(false),
	)
	if err != nil {
		t.Fatalf("Open rb error: %v", err)
	}
	reader = ctx.Enter()
	if reader.Mode != "rb" {
		t.Fatalf("reader.Mode = %q, want rb", reader.Mode)
	}
	buf := make([]byte, 5)
	if code, readErr := reader.Read(buf); readErr != nil || code != 5 || string(buf) != "Hello" {
		t.Fatalf("Read = %d, %v, %q", code, readErr, string(buf))
	}
	if task := ctx.Progress.Tasks()[0]; task.Completed != 5 || task.Description != "load" || *task.Total != 5 {
		t.Fatalf("task after partial read: %+v", task)
	}
	ctx.Close()

	// Invalid mode and unbuffered text mode report errors.
	if _, openErr := Open(path, WithReadMode("x")); openErr == nil || !strings.Contains(openErr.Error(), "invalid mode 'x'") {
		t.Fatalf("invalid mode error = %v", openErr)
	}
	if _, openErr := Open(path, WithReadMode("r"), WithReadBuffering(0), WithReadConsole(console)); openErr == nil || !strings.Contains(openErr.Error(), "unbuffered text I/O") {
		t.Fatalf("unbuffered error = %v", openErr)
	}

	// Method-level Open.
	progress := NewProgress([]ProgressColumn{NewTextColumn("{task.description}")},
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
	)
	fileReader, err := progress.Open(path, WithReadMode("rb"), WithReadDescription("read"))
	if err != nil {
		t.Fatalf("progress.Open error: %v", err)
	}
	if fileReader.Mode != "rb" || fileReader.Name != path {
		t.Fatalf("unexpected reader metadata: %q %q", fileReader.Mode, fileReader.Name)
	}
	progress.Enter()
	data, err = io.ReadAll(fileReader)
	if err != nil || string(data) != content {
		t.Fatalf("method Open read = %q, %v", string(data), err)
	}
	if closeErr := fileReader.Close(); closeErr != nil {
		t.Fatalf("close error: %v", closeErr)
	}
	progress.Exit()
	if task := progress.Tasks()[0]; task.Completed != float64(len(content)) {
		t.Fatalf("method open task completed = %v", task.Completed)
	}

	// WrapFile: close_handle is false, so the original handle stays open.
	tracking := &lpTrackingReader{Reader: strings.NewReader(content)}
	ctx, err = WrapFile(tracking, int64(len(content)), WithReadConsole(console), WithReadAutoRefresh(false))
	if err != nil {
		t.Fatalf("WrapFile error: %v", err)
	}
	reader = ctx.Enter()
	data, err = io.ReadAll(reader)
	if err != nil || string(data) != content {
		t.Fatalf("wrap_file read = %q, %v", string(data), err)
	}
	ctx.Close()
	if !reader.Closed() {
		t.Fatalf("wrapped reader should be closed")
	}
	if tracking.closed {
		t.Fatalf("wrap_file should not close the underlying handle")
	}

	// Method WrapFile recovers total from the task and can close the handle.
	progress = NewProgress([]ProgressColumn{NewTextColumn("{task.description}")},
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
	)
	taskID := progress.AddTask("Reading", WithAddTaskTotalValue(float64(len(content))))
	handle := &lpTrackingReader{Reader: strings.NewReader(content)}
	wrapped, err := progress.WrapFile(handle, nil, WithReadTaskID(taskID), WithReadCloseHandle(true))
	if err != nil {
		t.Fatalf("progress.WrapFile error: %v", err)
	}
	if code, readErr := wrapped.Read(make([]byte, 5)); readErr != nil || code != 5 {
		t.Fatalf("wrapped read = %d, %v", code, readErr)
	}
	if task := progress.Tasks()[0]; task.Completed != 5 || task.Description != "Reading" {
		t.Fatalf("wrapped task = %+v", task)
	}
	if closeErr := wrapped.Close(); closeErr != nil {
		t.Fatalf("wrapped close error: %v", closeErr)
	}
	if !handle.closed {
		t.Fatalf("close_handle should close the underlying handle")
	}
	if !wrapped.Closed() {
		t.Fatalf("wrapped reader should report closed")
	}
	// WrapFile without a total errors.
	if _, wrapErr := progress.WrapFile(strings.NewReader("x"), nil); wrapErr == nil || !strings.Contains(wrapErr.Error(), "unable to get the total number of bytes") {
		t.Fatalf("missing total error = %v", wrapErr)
	}

	// ReadLine / ReadString / Tell / Seek.
	progress = NewProgress(nil, WithProgressConsole(console), WithProgressAutoRefresh(false))
	lineReader, err := progress.WrapFile(strings.NewReader("ab\ncd"), ptrInt64(5))
	if err != nil {
		t.Fatalf("WrapFile lines error: %v", err)
	}
	line, err := lineReader.ReadLine()
	if err != nil || line != "ab\n" {
		t.Fatalf("ReadLine = %q, %v", line, err)
	}
	if task := progress.Tasks()[0]; task.Completed != 3 {
		t.Fatalf("completed after line = %v, want 3", task.Completed)
	}
	line, err = lineReader.ReadLine()
	if err != nil || line != "cd" {
		t.Fatalf("ReadLine = %q, %v", line, err)
	}
	if _, readErr := lineReader.ReadLine(); !errors.Is(readErr, io.EOF) {
		t.Fatalf("ReadLine at EOF err = %v, want EOF", readErr)
	}

	seekPath := filepath.Join(dir, "seek.txt")
	if writeErr := os.WriteFile(seekPath, []byte("0123456789"), 0o644); writeErr != nil {
		t.Fatalf("write seek file: %v", writeErr)
	}
	seekReader, err := progress.Open(seekPath, WithReadMode("rb"))
	if err != nil {
		t.Fatalf("Open seek error: %v", err)
	}
	pos, err := seekReader.Seek(4, io.SeekStart)
	if err != nil || pos != 4 {
		t.Fatalf("Seek = %d, %v", pos, err)
	}
	if task := progress.Tasks()[1]; task.Completed != 4 {
		t.Fatalf("completed after seek = %v, want 4", task.Completed)
	}
	tell, err := seekReader.Tell()
	if err != nil || tell != 4 {
		t.Fatalf("Tell = %d, %v", tell, err)
	}
	rest, err := io.ReadAll(seekReader)
	if err != nil || string(rest) != "456789" {
		t.Fatalf("read after seek = %q, %v", string(rest), err)
	}
	if task := progress.Tasks()[1]; task.Completed != 10 {
		t.Fatalf("completed after read = %v, want 10", task.Completed)
	}
	if seekReader.IsAtty() {
		t.Fatalf("file reader should not be a tty")
	}
	seekReader.Close()
}

func ptrInt64(value int64) *int64 { return &value }

type lpTrackingReader struct {
	io.Reader
	closed bool
}

func (r *lpTrackingReader) Close() error {
	r.closed = true
	return nil
}

func ptrInt(value int) *int { return &value }

func TestLiveCoverage(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(40), consolepkg.WithHeight(10), consolepkg.WithColorSystem(nil))
	live := livepkg.NewLive("initial",
		livepkg.WithLiveConsole(console),
		livepkg.WithLiveScreen(false),
		livepkg.WithLiveAutoRefresh(false),
		livepkg.WithLiveRefreshPerSecond(5),
		livepkg.WithLiveTransient(false),
		livepkg.WithLiveRedirectStdout(true),
		livepkg.WithLiveRedirectStderr(true),
		livepkg.WithLiveVerticalOverflow(livepkg.VerticalOverflowVisible),
		livepkg.WithLiveGetRenderable(func() geometry.RenderableType { return "dynamic" }),
	)
	if live.IsStarted() {
		t.Fatalf("live should not start before Start")
	}
	if got := live.GetRenderable(); got != "dynamic" {
		t.Fatalf("GetRenderable = %v", got)
	}
	if got := live.Renderable(); got != "dynamic" {
		t.Fatalf("Renderable = %v", got)
	}
	if live.IsNested() || live.IsAltScreen() {
		t.Fatalf("fresh live should not be nested or alt screen")
	}
	entered := live.Enter()
	if entered != live || !live.IsStarted() {
		t.Fatalf("Enter did not start live")
	}
	if len(live.ConsoleLiveStack()) != 1 {
		t.Fatalf("live stack = %v", live.ConsoleLiveStack())
	}
	live.Update("updated", true)
	if got := live.GetRenderable(); got != "dynamic" {
		t.Fatalf("get_renderable should override Update: %v", got)
	}
	if !live.AutoRefresh == false || live.RefreshPerSecond != 5 || live.Transient {
		t.Fatalf("live options: %+v", live)
	}
	live.Exit()
	if live.IsStarted() {
		t.Fatalf("live should be stopped after Exit")
	}

	// Nested live displays.
	outer := livepkg.NewLive("outer", livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	outer.Enter()
	inner := livepkg.NewLive("inner", livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	inner.Start()
	if !inner.IsNested() {
		t.Fatalf("inner live should be nested")
	}
	if len(outer.ConsoleLiveStack()) != 2 {
		t.Fatalf("live stack = %d, want 2", len(outer.ConsoleLiveStack()))
	}
	outerRenderable := outer.Renderable()
	if _, ok := outerRenderable.(*core.Group); !ok {
		t.Fatalf("outer Renderable = %T, want *Group", outerRenderable)
	}
	inner.Refresh()
	inner.Update("inner2", true)
	inner.Stop()
	if inner.IsStarted() {
		t.Fatalf("inner should be stopped")
	}
	outer.Exit()

	// Alt screen mode.
	screenConsole, _ := liveProgressTestConsole(consolepkg.WithWidth(40), consolepkg.WithHeight(10), consolepkg.WithColorSystem(nil))
	screenLive := livepkg.NewLive("screen", livepkg.WithLiveConsole(screenConsole), livepkg.WithLiveScreen(true), livepkg.WithLiveAutoRefresh(false))
	if !screenLive.Transient {
		t.Fatalf("screen mode should imply transient")
	}
	screenLive.Enter()
	if !screenLive.IsAltScreen() {
		t.Fatalf("alt screen should be active")
	}
	if _, ok := screenLive.Renderable().(*screen.Screen); !ok {
		t.Fatalf("alt screen Renderable = %T, want *Screen", screenLive.Renderable())
	}
	screenLive.Exit()
	if screenLive.IsStarted() || screenConsole.IsAltScreen() {
		t.Fatalf("alt screen should be stopped")
	}

	// Plain Update with refresh and string markup.
	updateLive := livepkg.NewLive("start", livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	updateLive.Update("[bold]hi[/bold]")
	if got := updateLive.Renderable(); got != "start" {
		// Without get_renderable, renderable should be the rendered Text.
		if text, ok := got.(*core.Text); !ok || text.Plain() != "hi" {
			t.Fatalf("Update renderable = %#v", got)
		}
	}
	updateLive.Update("plain")
	if got := updateLive.Renderable(); got != "plain" {
		if text, ok := got.(*core.Text); !ok || text.Plain() != "plain" {
			t.Fatalf("Update renderable = %#v", got)
		}
	}

	// Empty renderable normalisation.
	empty := livepkg.NewLive("", livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false))
	if got := empty.GetRenderable(); got != "" {
		t.Fatalf("empty renderable = %#v", got)
	}
	if got := livepkg.NewLive(core.Text{}, livepkg.WithLiveConsole(console), livepkg.WithLiveAutoRefresh(false)).GetRenderable(); got != "" {
		t.Fatalf("empty Text renderable = %#v", got)
	}
	_ = buffer
}

func TestLiveRenderCoverage(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20), consolepkg.WithHeight(5), consolepkg.WithColorSystem(nil))
	lr := livepkg.NewLiveRender("hello", livepkg.WithLiveRenderStyle("bold"), livepkg.WithLiveRenderVerticalOverflow(livepkg.VerticalOverflowCrop))
	if lr.Style != "bold" || lr.VerticalOverflow != livepkg.VerticalOverflowCrop {
		t.Fatalf("live render options: %+v", lr)
	}
	if lr.LastRenderHeight() != 0 {
		t.Fatalf("initial last render height = %d", lr.LastRenderHeight())
	}
	if _, ok := lr.Shape(); ok {
		t.Fatalf("initial shape should be unset")
	}
	if cursor := lr.PositionCursor(); cursor == nil {
		t.Fatalf("PositionCursor returned nil")
	}
	if cursor := lr.RestoreCursor(); cursor == nil {
		t.Fatalf("RestoreCursor returned nil")
	}
	options := console.Options()
	_ = lr.Render(console, options)
	shape, ok := lr.Shape()
	if !ok || shape.Height != 1 || lr.LastRenderHeight() != 1 {
		t.Fatalf("shape after render = %+v, %v", shape, ok)
	}
	// Position/restore cursor with a multi-line shape.
	lr.SetShape(&geometry.Size{Width: 5, Height: 3})
	if lr.LastRenderHeight() != 3 {
		t.Fatalf("last render height = %d, want 3", lr.LastRenderHeight())
	}
	if cursor := lr.PositionCursor(); cursor == nil {
		t.Fatalf("PositionCursor with shape returned nil")
	}
	if cursor := lr.RestoreCursor(); cursor == nil {
		t.Fatalf("RestoreCursor with shape returned nil")
	}
	lr.SetRenderable("replaced")
	if lr.Renderable != "replaced" {
		t.Fatalf("SetRenderable failed")
	}
	lr.SetShape(nil)
	if _, ok := lr.Shape(); ok {
		t.Fatalf("shape should be unset after SetShape(nil)")
	}
	// Visible overflow leaves lines untouched.
	visible := livepkg.NewLiveRender(core.NewText("a\nb\nc"), livepkg.WithLiveRenderVerticalOverflow(livepkg.VerticalOverflowVisible))
	smallOptions := console.Options().UpdateDimensions(20, 2)
	lines := visible.Render(console, smallOptions)
	if len(lines) != 3 {
		t.Fatalf("visible overflow lines = %d, want 3", len(lines))
	}
}

func TestLayoutCoverage(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(20), consolepkg.WithHeight(4), consolepkg.WithColorSystem(nil))
	options := console.Options()

	// Placeholder rendering and measure.
	placeholderLayout := layoutpkg.NewLayout(nil, layoutpkg.WithLayoutName("ph"))
	placeholder := placeholderLayout.Renderable()
	if _, ok := placeholder.(*layoutpkg.LayoutPlaceholder); !ok {
		t.Fatalf("placeholder layout renderable = %T", placeholder)
	}
	output := liveProgressRenderConsole(console, placeholderLayout)
	if !strings.Contains(output, "ph") || !strings.Contains(output, "x") {
		t.Fatalf("placeholder output = %q", output)
	}
	measurement := core.Measurement{}.Get(console, options, placeholder)
	if measurement.Minimum != 0 || measurement.Maximum != options.MaxWidth {
		t.Fatalf("placeholder measurement = %+v", measurement)
	}
	// Unnamed placeholder title.
	unnamed := liveProgressRenderConsole(console, layoutpkg.NewLayout(nil))
	if !strings.Contains(unnamed, "x") {
		t.Fatalf("unnamed placeholder output = %q", unnamed)
	}
	// Non-nil renderable.
	content := layoutpkg.NewLayout("content")
	if content.Renderable() != "content" {
		t.Fatalf("Renderable = %#v", content.Renderable())
	}
	content.Update("changed")
	if content.Renderable() != "changed" {
		t.Fatalf("Update did not change renderable")
	}

	// Options and accessors.
	root := layoutpkg.NewLayout(nil,
		layoutpkg.WithLayoutName("root"),
		layoutpkg.WithLayoutSize(10),
		layoutpkg.WithLayoutMinimumSize(2),
		layoutpkg.WithLayoutRatio(3),
		layoutpkg.WithLayoutVisible(true),
	)
	if root.Name != "root" || root.Size == nil || *root.Size != 10 || root.MinimumSize != 2 || root.Ratio != 3 || !root.Visible {
		t.Fatalf("layout options not applied: %+v", root)
	}
	if got := root.Repr(); !strings.HasPrefix(got, "Layout(name='root'") {
		t.Fatalf("Repr = %q", got)
	}
	if got := root.String(); got != root.Repr() {
		t.Fatalf("String = %q", got)
	}
	reprArgs := root.RichRepr()
	if len(reprArgs) != 4 {
		t.Fatalf("RichRepr args = %d, want 4", len(reprArgs))
	}

	// Split / get / map / render map.
	row := layoutpkg.NewLayout("row", layoutpkg.WithLayoutName("row"))
	row.Split([]any{
		layoutpkg.NewLayout("aa", layoutpkg.WithLayoutName("a")),
		layoutpkg.NewLayout("b", layoutpkg.WithLayoutName("b"), layoutpkg.WithLayoutVisible(false)),
		layoutpkg.NewLayout("c", layoutpkg.WithLayoutName("c")),
	}, layoutpkg.WithLayoutSplitter(layoutpkg.RowSplitter{}))
	if len(row.Children()) != 2 {
		t.Fatalf("visible children = %d, want 2", len(row.Children()))
	}
	if row.Get("row") != row || row.Get("a") == nil || row.Get("b") == nil || row.Get("missing") != nil {
		t.Fatalf("Get lookups unexpected")
	}
	if row.GetItem("a") == nil || row.GetItem("a").Name != "a" {
		t.Fatalf("GetItem failed")
	}
	if row.Map() != nil {
		t.Fatalf("Map should be nil before rendering")
	}
	renderMap := row.RenderMap(console, options)
	if len(renderMap) != 2 {
		t.Fatalf("RenderMap entries = %d, want 2", len(renderMap))
	}
	for layout, render := range renderMap {
		if layout == nil || render.Region.Width <= 0 || render.Region.Height <= 0 {
			t.Fatalf("invalid render map entry: %v %+v", layout, render)
		}
	}
	rowOut := liveProgressRenderConsole(console, row)
	if !strings.Contains(rowOut, "aa") || !strings.Contains(rowOut, "c") {
		t.Fatalf("row render = %q", rowOut)
	}
	if row.Map() == nil {
		t.Fatalf("Map should be populated after rendering")
	}
	if _, exists := row.Map()[row.Get("a")]; !exists {
		t.Fatalf("Map missing child a")
	}

	// RefreshScreen updates a sub-layout (requires the alternate screen).
	console.SetAltScreen(true)
	row.RefreshScreen(console, "a")
	console.SetAltScreen(false)
	// Unknown name panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for unknown layout name")
			}
		}()
		row.RefreshScreen(console, "missing")
	}()
	// Layout that has not been rendered panics.
	fresh := layoutpkg.NewLayout("x", layoutpkg.WithLayoutName("fresh"))
	fresh.SplitRow(layoutpkg.NewLayout("y", layoutpkg.WithLayoutName("y")))
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for unrendered layout")
			}
		}()
		fresh.RefreshScreen(console, "y")
	}()

	// AddSplit / SplitColumn / Unsplit.
	root.AddSplit(layoutpkg.NewLayout("one", layoutpkg.WithLayoutName("one")))
	if len(root.Children()) != 1 {
		t.Fatalf("AddSplit children = %d", len(root.Children()))
	}
	root.SplitColumn(layoutpkg.NewLayout("two", layoutpkg.WithLayoutName("two")))
	if len(root.Children()) != 1 || root.Children()[0].Name != "two" {
		t.Fatalf("SplitColumn should replace children")
	}
	root.Unsplit()
	if len(root.Children()) != 0 {
		t.Fatalf("Unsplit children = %d", len(root.Children()))
	}
	root.Unsplit() // no children is a no-op

	// NoSplitter unwrap.
	noSplitter := &layoutpkg.NoSplitter{LayoutError: layoutpkg.LayoutError{Message: "nope"}}
	if noSplitter.Unwrap() == nil || noSplitter.Unwrap().Error() != "nope" {
		t.Fatalf("NoSplitter.Unwrap = %v", noSplitter.Unwrap())
	}
	var nilNoSplitter *layoutpkg.NoSplitter
	if nilNoSplitter.Unwrap() != nil {
		t.Fatalf("nil NoSplitter.Unwrap should be nil")
	}
	if layoutpkg.LayoutSplitters["row"]().Name() != "row" || layoutpkg.LayoutSplitters["column"]().Name() != "column" {
		t.Fatalf("LayoutSplitters constructors unexpected")
	}
}

func TestProgressOptionsCoverage(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	clock := newProgressMockClock(0.0, false)
	progress := NewProgress(nil,
		WithProgressConsole(console),
		WithProgressAutoRefresh(false),
		WithProgressRefreshPerSecond(5),
		WithProgressSpeedEstimatePeriod(10),
		WithProgressTransient(true),
		WithProgressRedirectStdout(false),
		WithProgressRedirectStderr(false),
		WithProgressGetTime(clock.Now),
		WithProgressDisable(false),
		WithProgressExpand(true),
	)
	if progress.Console() != console || !progress.Expand || progress.Disable || progress.SpeedEstimatePeriod != 10 {
		t.Fatalf("progress options not applied")
	}
	if !progress.Live.Transient || progress.Live.RefreshPerSecond != 5 || progress.Live.AutoRefresh {
		t.Fatalf("live options not applied: %+v", progress.Live)
	}

	// Fields in add_task.
	taskID := progress.AddTask("task", WithAddTaskFields(map[string]any{"x": 1}), WithAddTaskTotalValue(10))
	task := progress.Tasks()[0]
	if task.Fields["x"] != 1 || task.ID != taskID {
		t.Fatalf("add_task fields not applied: %+v", task)
	}
	// WithUpdateTotal and WithUpdateTotalPtr.
	progress.Update(taskID, WithUpdateTotal(20), WithUpdateTotalPtr(nil), WithUpdateAdvance(1))
	if task.Total == nil || *task.Total != 20 || task.Completed != 1 {
		t.Fatalf("update total = %v, completed = %v", task.Total, task.Completed)
	}
	progress.Update(taskID, WithUpdateTotalPtr(ptrFloat(30)))
	if task.Total == nil || *task.Total != 30 {
		t.Fatalf("update total ptr = %v", task.Total)
	}
	progress.RemoveTask(taskID)

	// Spinner column options and SetSpinner options.
	spinner := NewSpinnerColumn(
		WithSpinnerColumnName("line"),
		WithSpinnerColumnStyle("red"),
		WithSpinnerColumnSpeed(2.0),
		WithSpinnerColumnFinishedText("done"),
		WithSpinnerColumnTableColumn(tablepkg.NewColumn("")),
	)
	if spinner.Spinner == nil || spinner.TableColumn == nil || progressTextPlain(t, spinner.FinishedText) != "done" {
		t.Fatalf("spinner column options not applied")
	}
	spinner.SetSpinner("dots", WithSpinnerColumnStyle("blue"), WithSpinnerColumnSpeed(0.5))
	if spinner.Spinner == nil {
		t.Fatalf("SetSpinner did not set spinner")
	}
	spinner.SetSpinner("dots2")

	// TextColumn options.
	textCol := NewTextColumn("{task.description}",
		WithTextColumnStyle("bold"),
		WithTextColumnJustify(geometry.JustifyRight),
		WithTextColumnMarkup(true),
		WithTextColumnHighlighter(core.NewReprHighlighter()),
		WithTextColumnTableColumn(tablepkg.NewColumn("")),
	)
	if textCol.TableColumn == nil || textCol.Style != "bold" {
		t.Fatalf("text column options not applied")
	}

	// BarColumn options.
	barCol := NewBarColumn(
		WithBarColumnWidthValue(20),
		WithBarColumnStyle("red"),
		WithBarColumnCompleteStyle("green"),
		WithBarColumnFinishedStyle("blue"),
		WithBarColumnPulseStyle("yellow"),
		WithBarColumnTableColumn(tablepkg.NewColumn("")),
	)
	if barCol.BarWidth == nil || *barCol.BarWidth != 20 || barCol.TableColumn == nil {
		t.Fatalf("bar column options not applied")
	}
	barColVal := NewBarColumn(WithBarColumnWidth(ptrInt(7)))
	if barColVal.BarWidth == nil || *barColVal.BarWidth != 7 {
		t.Fatalf("bar column width pointer not applied")
	}

	// TaskProgressColumn options.
	taskProgress := NewTaskProgressColumn(
		WithTaskProgressColumnTextFormat("{task.percentage:.0f}%"),
		WithTaskProgressColumnTextFormatNoPercentage("n/a"),
		WithTaskProgressColumnStyle("bold"),
		WithTaskProgressColumnJustify(geometry.JustifyCenter),
		WithTaskProgressColumnMarkup(false),
		WithTaskProgressColumnHighlighter(core.NewReprHighlighter()),
		WithTaskProgressColumnTableColumn(tablepkg.NewColumn("")),
		WithTaskProgressColumnShowSpeed(true),
	)
	if taskProgress.TableColumn == nil || !taskProgress.ShowSpeed || taskProgress.TextFormatNoPercentage != "n/a" {
		t.Fatalf("task progress column options not applied")
	}
	sampleTask := NewTask(1, "t", ptrFloat(100), 25, progressFixedTime(1))
	if got := progressTextPlain(t, taskProgress.Render(sampleTask)); got != "25%" {
		t.Fatalf("custom task progress = %q", got)
	}
	// TaskProgressColumn rendered as TextColumn through Progress column table.
	if taskProgress.TableColumn == nil {
		t.Fatalf("expected table column")
	}

	// Base column and function columns.
	base := NewProgressColumnBase(tablepkg.NewColumn(""))
	if base.GetTableColumn() == nil {
		t.Fatalf("NewProgressColumnBase table column nil")
	}
	if emptyBase := (ProgressColumnBase{}); emptyBase.GetTableColumn() == nil {
		t.Fatalf("default GetTableColumn nil")
	}
	funcCol := ProgressColumnFunc(func(task *Task) geometry.RenderableType { return core.NewText("fn:" + task.Description) })
	if got := progressTextPlain(t, funcCol.Render(sampleTask)); got != "fn:t" {
		t.Fatalf("ProgressColumnFunc render = %q", got)
	}
	if funcCol.GetTableColumn() == nil {
		t.Fatalf("ProgressColumnFunc table column nil")
	}
	cached := NewRenderableColumn("r", WithRenderableColumnTableColumn(tablepkg.NewColumn("")))
	if cached.TableColumn == nil {
		t.Fatalf("RenderableColumn table column nil")
	}

	// Time / filesize columns with custom table columns.
	if c := NewTimeElapsedColumn(WithProgressColumnTableColumn(tablepkg.NewColumn("")), WithProgressColumnMaxRefresh(1)); c.MaxRefresh != 1 || c.TableColumn == nil {
		t.Fatalf("time elapsed column options not applied")
	}
	if c := NewFileSizeColumn(WithProgressColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("file size table column nil")
	}
	if c := NewTotalFileSizeColumn(WithProgressColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("total file size table column nil")
	}
	if c := NewTransferSpeedColumn(WithProgressColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("transfer speed table column nil")
	}
	if c := NewMofNCompleteColumn(WithMofNCompleteColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("mofn table column nil")
	}
	if c := NewDownloadColumn(WithDownloadColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("download table column nil")
	}
	if c := NewTimeRemainingColumn(WithTimeRemainingColumnTableColumn(tablepkg.NewColumn(""))); c.TableColumn == nil {
		t.Fatalf("time remaining table column nil")
	}

	// AsProgressColumns.
	cols := AsProgressColumns(
		"str",
		NewTextColumn("{task.description}"),
		nil,
		NewTimeElapsedColumn(),
	)
	if len(cols) != 3 {
		t.Fatalf("AsProgressColumns = %d, want 3", len(cols))
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for unsupported column type")
			}
		}()
		AsProgressColumn(42)
	}()

	// Track options via module Track.
	var tracked []string
	for value := range Track([]string{"a", "b"},
		WithTrackDescription("custom"),
		WithTrackTotal(ptrFloat(10)),
		WithTrackCompleted(2),
		WithTrackUpdatePeriod(0.005),
		WithTrackAutoRefresh(false),
		WithTrackConsole(console),
		WithTrackTransient(true),
		WithTrackGetTime(progressFixedTime(0)),
		WithTrackRefreshPerSecond(5),
		WithTrackStyle("red"),
		WithTrackCompleteStyle("green"),
		WithTrackFinishedStyle("blue"),
		WithTrackPulseStyle("yellow"),
		WithTrackDisable(false),
		WithTrackShowSpeed(false),
	) {
		tracked = append(tracked, value)
	}
	if strings.Join(tracked, ",") != "a,b" {
		t.Fatalf("tracked = %v", tracked)
	}
	// Empty description omits the description column.
	emptyDescCount := 0
	for range Track([]int{1}, WithTrackConsole(console), WithTrackAutoRefresh(false), WithTrackGetTime(progressFixedTime(0)), WithTrackDescription("")) {
		emptyDescCount++
	}
	if emptyDescCount != 1 {
		t.Fatalf("tracked %d values with empty description", emptyDescCount)
	}

	// Module WrapFile with all options and disabled output.
	ctx, err := WrapFile(strings.NewReader("abc"), 3,
		WithReadConsole(console),
		WithReadAutoRefresh(false),
		WithReadTransient(true),
		WithReadGetTime(progressFixedTime(0)),
		WithReadRefreshPerSecond(5),
		WithReadStyle("red"),
		WithReadCompleteStyle("green"),
		WithReadFinishedStyle("blue"),
		WithReadPulseStyle("yellow"),
		WithReadDisable(false),
	)
	if err != nil {
		t.Fatalf("WrapFile options error: %v", err)
	}
	reader := ctx.Enter()
	data, err := io.ReadAll(reader)
	if err != nil || string(data) != "abc" {
		t.Fatalf("wrap file read = %q, %v", string(data), err)
	}
	ctx.Close()

	// Module Open with empty description omits the text column.
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	if writeErr := os.WriteFile(path, []byte("hi"), 0o644); writeErr != nil {
		t.Fatalf("write file: %v", writeErr)
	}
	ctx, err = Open(path, WithReadDescription(""), WithReadConsole(console), WithReadAutoRefresh(false))
	if err != nil {
		t.Fatalf("Open empty description error: %v", err)
	}
	reader = ctx.Enter()
	if _, err := io.ReadAll(reader); err != nil {
		t.Fatalf("read error: %v", err)
	}
	ctx.Close()

	// Console get_time fallback.
	clockConsole, _ := liveProgressTestConsole(consolepkg.WithGetTime(progressFixedTime(3.5)))
	defaultClockProgress := NewProgress(nil, WithProgressConsole(clockConsole), WithProgressAutoRefresh(false))
	if got := defaultClockProgress.GetTime(); got != 3.5 {
		t.Fatalf("default GetTime = %v, want 3.5", got)
	}
	_ = buffer
}

func TestProgressReaderCoverage(t *testing.T) {
	console, _ := liveProgressTestConsole(consolepkg.WithWidth(60), consolepkg.WithColorSystem(nil))
	progress := NewProgress(nil, WithProgressConsole(console), WithProgressAutoRefresh(false))

	// ReadString with custom delimiter.
	reader, err := progress.WrapFile(strings.NewReader("a|b|c"), ptrInt64(5))
	if err != nil {
		t.Fatalf("WrapFile error: %v", err)
	}
	first, err := reader.ReadString('|')
	if err != nil || first != "a|" {
		t.Fatalf("ReadString = %q, %v", first, err)
	}
	second, err := reader.ReadString('|')
	if err != nil || second != "b|" {
		t.Fatalf("ReadString = %q, %v", second, err)
	}
	last, err := reader.ReadString('|')
	if err != nil || last != "c" {
		t.Fatalf("ReadString last = %q, %v", last, err)
	}
	if _, readErr := reader.ReadString('|'); !errors.Is(readErr, io.EOF) {
		t.Fatalf("ReadString EOF err = %v", readErr)
	}
	if task := progress.Tasks()[0]; task.Completed != 5 {
		t.Fatalf("completed = %v, want 5", task.Completed)
	}

	// Non-seekable, non-closer, non-tty reader.
	ns := &lpNonSeekReader{Reader: strings.NewReader("hello")}
	reader, err = progress.WrapFile(ns, ptrInt64(5), WithReadTotal(5))
	if err != nil {
		t.Fatalf("WrapFile ns error: %v", err)
	}
	if _, seekErr := reader.Seek(0, io.SeekStart); seekErr == nil {
		t.Fatalf("Seek on non-seekable reader should fail")
	}
	if _, tellErr := reader.Tell(); tellErr == nil {
		t.Fatalf("Tell on non-seekable reader should fail")
	}
	if reader.IsAtty() {
		t.Fatalf("non-seekable reader should not be a tty")
	}
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatalf("close non-closer error: %v", closeErr)
	}
	// Tty-capable reader.
	tty := &lpTtyReader{Reader: strings.NewReader("x")}
	ttyReader, err := progress.WrapFile(tty, ptrInt64(1))
	if err != nil {
		t.Fatalf("WrapFile tty error: %v", err)
	}
	if !ttyReader.IsAtty() {
		t.Fatalf("expected tty reader")
	}
	ttyReader.Close()

	// ReadLine at EOF returns empty and EOF.
	lineReader, err := progress.WrapFile(strings.NewReader(""), ptrInt64(0))
	if err != nil {
		t.Fatalf("WrapFile empty error: %v", err)
	}
	if line, readErr := lineReader.ReadLine(); !errors.Is(readErr, io.EOF) || line != "" {
		t.Fatalf("ReadLine empty = %q, %v", line, readErr)
	}

	// Method Open mode variants and buffering.
	dir := t.TempDir()
	path := filepath.Join(dir, "modes.txt")
	if writeErr := os.WriteFile(path, []byte("data"), 0o644); writeErr != nil {
		t.Fatalf("write modes file: %v", writeErr)
	}
	textReader, err := progress.Open(path, WithReadMode("rt"), WithReadBuffering(1), WithReadDescription("text"))
	if err != nil {
		t.Fatalf("Open rt error: %v", err)
	}
	if textReader.Mode != "rt" {
		t.Fatalf("mode = %q, want rt", textReader.Mode)
	}
	if data, readErr := io.ReadAll(textReader); readErr != nil || string(data) != "data" {
		t.Fatalf("rt read = %q, %v", string(data), readErr)
	}
	textReader.Close()
	binReader, err := progress.Open(path, WithReadMode("br"), WithReadBuffering(1), WithReadTotal(4))
	if err != nil {
		t.Fatalf("Open br error: %v", err)
	}
	if binReader.Mode != "br" {
		t.Fatalf("mode = %q, want br", binReader.Mode)
	}
	binReader.Close()
	if _, openErr := progress.Open(filepath.Join(dir, "missing.txt")); openErr == nil {
		t.Fatalf("Open missing file should fail")
	}

	// Task total recovery with an existing task and no explicit total.
	taskID := progress.AddTask("existing", WithAddTaskTotalValue(4))
	existingReader, err := progress.WrapFile(strings.NewReader("abcd"), nil, WithReadTaskID(taskID))
	if err != nil {
		t.Fatalf("WrapFile task total error: %v", err)
	}
	if _, err := io.ReadAll(existingReader); err != nil {
		t.Fatalf("read existing = %v", err)
	}
	for _, task := range progress.Tasks() {
		if task.ID == taskID && task.Completed != 4 {
			t.Fatalf("existing task completed = %v, want 4", task.Completed)
		}
	}
}

type lpNonSeekReader struct {
	io.Reader
}

type lpTtyReader struct {
	io.Reader
}

func (lpTtyReader) IsAtty() bool { return true }

func TestAssignedExtrasCoverage(t *testing.T) {
	// LogRender link path and value-returning time callable.
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	lr := consolepkg.NewLogRender(consolepkg.WithLogRenderTimeFormat(func(time.Time) core.Text { return *core.NewText("T") }))
	console.Print(lr.Render(console, []geometry.RenderableType{"hello"},
		consolepkg.WithLogRenderCallTime(time.Unix(1700000000, 0)),
		consolepkg.WithLogRenderCallPath("a.py"),
		consolepkg.WithLogRenderCallLineNo(3),
		consolepkg.WithLogRenderCallLinkPath("/tmp/a.py"),
	))
	if got := buffer.String(); !strings.Contains(got, "hello") || !strings.Contains(got, "a.py:3") {
		t.Fatalf("LogRender link output = %q", got)
	}
	// Default time (from the console) and default format when the time format
	// is not a supported type.
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	console.Print(consolepkg.NewLogRender().Render(console, []geometry.RenderableType{"hello"}))
	if got := buffer.String(); !strings.Contains(got, "hello") {
		t.Fatalf("LogRender default time output = %q", got)
	}
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	console.Print(consolepkg.NewLogRender(consolepkg.WithLogRenderTimeFormat(123)).Render(console, []geometry.RenderableType{"hello"}, consolepkg.WithLogRenderCallTime(time.Unix(1700000000, 0))))
	if got := buffer.String(); !strings.Contains(got, "hello") {
		t.Fatalf("LogRender invalid format output = %q", got)
	}
	// Time callable returning nil renders empty time.
	console, buffer = liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	console.Print(consolepkg.NewLogRender(consolepkg.WithLogRenderTimeFormat(func(time.Time) *core.Text { return nil })).Render(console, []geometry.RenderableType{"hello"}, consolepkg.WithLogRenderCallTime(time.Unix(1700000000, 0))))
	if got := buffer.String(); !strings.Contains(got, "hello") {
		t.Fatalf("LogRender nil time output = %q", got)
	}

	// Bar repr, string, defaults and width clamping.
	bar := barpkg.NewBar(10, 2, 5)
	if bar.Repr() != "Bar(10, 2, 5)" || bar.String() != bar.Repr() {
		t.Fatalf("Bar repr = %q", bar.Repr())
	}
	if bar.Begin != 2 || bar.End != 5 || bar.Width != nil {
		t.Fatalf("Bar defaults = %+v", bar)
	}
	clamped := barpkg.NewBar(-1, -5, 20)
	if clamped.Begin != 0 || clamped.End != -1 {
		t.Fatalf("Bar clamping = %+v", clamped)
	}
	smallConsole, _ := liveProgressTestConsole(consolepkg.WithWidth(5), consolepkg.WithColorSystem(nil))
	if out := liveProgressRenderConsole(smallConsole, barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(20))); out == "" {
		t.Fatalf("clamped bar output empty")
	}
	if out := liveProgressRenderConsole(smallConsole, barpkg.NewBar(10, 0, 5, barpkg.WithBarWidth(-2))); out == "" {
		t.Fatalf("negative width bar output empty")
	}
	fractional := barpkg.NewBar(10, 1.5, 5.25, barpkg.WithBarColor("red"), barpkg.WithBarBgcolor("blue"))
	if fractional.Repr() != "Bar(10, 1.5, 5.25)" {
		t.Fatalf("fractional repr = %q", fractional.Repr())
	}
	if out := liveProgressRenderConsole(smallConsole, fractional); out == "" {
		t.Fatalf("fractional bar output empty")
	}

	// ProgressBar repr, string and percentage.
	pb := NewProgressBar()
	if pb.Repr() != "<Bar 0.0 of 100.0>" || pb.String() != pb.Repr() {
		t.Fatalf("ProgressBar repr = %q", pb.Repr())
	}
	if got := pb.PercentageCompleted(); got == nil || *got != 0 {
		t.Fatalf("initial percentage = %v", got)
	}
	pb.Update(50)
	if got := pb.PercentageCompleted(); got == nil || *got != 50 {
		t.Fatalf("percentage = %v", got)
	}
	pb.Update(60, ptrFloat(50))
	if got := pb.PercentageCompleted(); got == nil || *got != 100 {
		t.Fatalf("clamped percentage = %v", got)
	}
	pb.Update(70, nil)
	if pb.Completed != 70 || *pb.Total != 50 {
		t.Fatalf("Update nil total = %+v", pb)
	}
	if NewProgressBar(WithProgressBarTotalValue(math.Inf(1))).Repr() != "<Bar 0.0 of inf>" {
		t.Fatalf("inf repr = %q", NewProgressBar(WithProgressBarTotalValue(math.Inf(1))).Repr())
	}
	if NewProgressBar(WithProgressBarTotalValue(math.Inf(-1))).Repr() != "<Bar 0.0 of -inf>" {
		t.Fatalf("-inf repr = %q", NewProgressBar(WithProgressBarTotalValue(math.Inf(-1))).Repr())
	}
	if NewProgressBar(WithProgressBarTotalValue(math.NaN())).Repr() != "<Bar 0.0 of nan>" {
		t.Fatalf("nan repr = %q", NewProgressBar(WithProgressBarTotalValue(math.NaN())).Repr())
	}
	if NewProgressBar(WithProgressBarTotal(nil)).PercentageCompleted() != nil {
		t.Fatalf("nil total percentage should be nil")
	}
	zero := NewProgressBar(WithProgressBarTotalValue(0))
	if got := zero.PercentageCompleted(); got == nil || *got != 0 {
		t.Fatalf("zero total percentage = %v", got)
	}
	zero.Update(1)
	if got := zero.PercentageCompleted(); got == nil || *got != 100 {
		t.Fatalf("zero total completed percentage = %v", got)
	}
	if got := NewProgressBar(WithProgressBarTotalValue(10), WithProgressBarCompleted(5)).PercentageCompleted(); got == nil || *got != 50 {
		t.Fatalf("half percentage = %v", got)
	}
	if got := NewProgressBar(WithProgressBarTotalValue(10), WithProgressBarCompleted(-2)).PercentageCompleted(); got == nil || *got != 0 {
		t.Fatalf("negative percentage = %v", got)
	}

	// Pulse cache eviction: more than 16 distinct style keys.
	pulseConsole, _ := liveProgressTestConsole(consolepkg.WithWidth(10), consolepkg.WithColorSystem("truecolor"))
	animationTime := 0.0
	for _, fore := range []string{"red", "green", "blue", "yellow", "cyan", "magenta"} {
		for _, back := range []string{"black", "white", "default"} {
			pulseBar := NewProgressBar(
				WithProgressBarTotalValue(10),
				WithProgressBarWidthValue(10),
				WithProgressBarPulse(true),
				WithProgressBarAnimationTime(&animationTime),
				WithProgressBarPulseStyle(fore),
				WithProgressBarStyle(back),
			)
			if out := liveProgressRenderConsole(pulseConsole, pulseBar); out == "" {
				t.Fatalf("pulse output empty for %s/%s", fore, back)
			}
		}
	}
}
