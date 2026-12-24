package console

import (
	"bytes"
	"errors"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	stylepkg "github.com/chhongzh/go-rich/style"
	"github.com/chhongzh/go-rich/winconsole"
)

// consoleTestWriter records output and can report an encoding and terminal
// status. It is designed to be compared byte for byte.
type consoleTestWriter struct {
	buffer   bytes.Buffer
	encoding string
	terminal *bool
	flushed  int
}

func (w *consoleTestWriter) Write(p []byte) (int, error) {
	return w.buffer.Write(p)
}

func (w *consoleTestWriter) String() string {
	return w.buffer.String()
}

func (w *consoleTestWriter) Encoding() string {
	return w.encoding
}

func (w *consoleTestWriter) IsTerminal() bool {
	return w.terminal != nil && *w.terminal
}

func (w *consoleTestWriter) Flush() error {
	w.flushed++
	return nil
}

// consoleTestErrorWriter always fails when written to.
type consoleTestErrorWriter struct{}

func (consoleTestErrorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

// consoleTestConsole builds a console writing to w with a fixed, deterministic
// configuration: truecolor, no environment variables and no legacy Windows
// quirks. Individual tests override the settings through opts.
func consoleTestConsole(w io.Writer, opts ...ConsoleOption) *Console {
	base := make([]ConsoleOption, 0, 4+len(opts))
	base = append(base,
		WithFile(w),
		WithColorSystem("truecolor"),
		WithEnviron(map[string]string{}),
		WithLegacyWindows(false),
	)
	return NewConsole(append(base, opts...)...)
}

// consoleTestPanic runs fn and returns the recovered panic value, or nil when
// fn did not panic.
func consoleTestPanic(fn func()) (recovered any) {
	defer func() {
		recovered = recover()
	}()
	fn()
	return nil
}

// consoleTestRenderable records how the console renders and measures it.
type consoleTestRenderable struct {
	renderCalls int
	measureCall int
	console     *Console
	options     geometry.ConsoleOptions
	segments    []core.Segment
	measurement core.Measurement
}

func (r *consoleTestRenderable) Render(console *Console, options geometry.ConsoleOptions) []core.Segment {
	r.renderCalls++
	r.console = console
	r.options = options
	return r.segments
}

func (r *consoleTestRenderable) Measure(console *Console, options geometry.ConsoleOptions) core.Measurement {
	r.measureCall++
	return r.measurement
}

// consoleTestMeasurable implements Measurable but not Renderable.
type consoleTestMeasurable struct{}

func (consoleTestMeasurable) Measure(console *Console, options geometry.ConsoleOptions) core.Measurement {
	return core.Measurement{Minimum: 1, Maximum: 2}
}

func TestNewConsoleDefaults(t *testing.T) {
	console := NewConsole(
		WithFile(&bytes.Buffer{}),
		WithEnviron(map[string]string{}),
		WithLegacyWindows(false),
	)

	if console.TabSize != 8 {
		t.Errorf("TabSize = %d, want 8", console.TabSize)
	}
	if !console.Markup {
		t.Error("Markup = false, want true")
	}
	if !console.Emoji {
		t.Error("Emoji = false, want true")
	}
	if !console.Highlight {
		t.Error("Highlight = false, want true")
	}
	if !console.SafeBox {
		t.Error("SafeBox = false, want true")
	}
	if console.SoftWrap || console.Record || console.Quiet || console.Stderr || console.NoColor {
		t.Errorf("unexpected boolean defaults: SoftWrap=%v Record=%v Quiet=%v Stderr=%v NoColor=%v",
			console.SoftWrap, console.Record, console.Quiet, console.Stderr, console.NoColor)
	}
	if console.Style != nil {
		t.Errorf("Style = %#v, want nil", console.Style)
	}
	if console.EmojiVariant != "" {
		t.Errorf("EmojiVariant = %q, want empty", console.EmojiVariant)
	}
	if _, ok := console.Highlighter.(*core.ReprHighlighter); !ok {
		t.Errorf("Highlighter = %T, want *ReprHighlighter", console.Highlighter)
	}
	if console.File == nil {
		t.Error("File = nil, want configured buffer")
	}

	// A buffer is not a terminal, so auto detection selects no color and a
	// default size of 80x25.
	if console.IsTerminal() {
		t.Error("IsTerminal = true for a bytes.Buffer, want false")
	}
	if got := console.ColorSystem(); got != color.ColorSystemNone {
		t.Errorf("ColorSystem = %v, want %v", got, color.ColorSystemNone)
	}
	if got := console.ColorSystemName(); got != "" {
		t.Errorf("ColorSystemName = %q, want empty", got)
	}
	if console.LegacyWindows() {
		t.Error("LegacyWindows = true, want false")
	}
	if console.IsInteractive() {
		t.Error("IsInteractive = true for a non terminal, want false")
	}
	if console.IsJupyter() {
		t.Error("IsJupyter = true, want false")
	}
	if got := console.Encoding(); got != "utf-8" {
		t.Errorf("Encoding = %q, want utf-8", got)
	}
	if got := console.Size(); got != (geometry.Size{Width: 80, Height: 25}) {
		t.Errorf("Size = %+v, want {80 25}", got)
	}
	if got := console.Width(); got != 80 {
		t.Errorf("Width = %d, want 80", got)
	}
	if got := console.Height(); got != 25 {
		t.Errorf("Height = %d, want 25", got)
	}

	options := console.Options()
	if options.Size != (geometry.Size{Width: 80, Height: 25}) {
		t.Errorf("Options().Size = %+v, want {80 25}", options.Size)
	}
	if options.MaxHeight != 25 {
		t.Errorf("Options().MaxHeight = %d, want 25", options.MaxHeight)
	}
	if options.MinWidth != 1 {
		t.Errorf("Options().MinWidth = %d, want 1", options.MinWidth)
	}
	if options.MaxWidth != 80 {
		t.Errorf("Options().MaxWidth = %d, want 80", options.MaxWidth)
	}
	if options.Encoding != "utf-8" {
		t.Errorf("Options().Encoding = %q, want utf-8", options.Encoding)
	}
	if options.IsTerminal {
		t.Error("Options().IsTerminal = true, want false")
	}
	if options.LegacyWindows {
		t.Error("Options().LegacyWindows = true, want false")
	}
	if options.Justify != nil || options.Overflow != nil || options.NoWrap != nil ||
		options.Highlight != nil || options.Markup != nil || options.Height != nil {
		t.Errorf("Options() has unexpected tri-state overrides: %+v", options)
	}
}

func TestNewConsoleOptions(t *testing.T) {
	t.Run("width height size", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithWidth(42))
		if got := console.Width(); got != 42 {
			t.Errorf("Width = %d, want 42", got)
		}
		if got := console.Height(); got != 25 {
			t.Errorf("Height = %d, want 25", got)
		}
		console = consoleTestConsole(&bytes.Buffer{}, WithWidth(42), WithHeight(10))
		if got := console.Size(); got != (geometry.Size{Width: 42, Height: 10}) {
			t.Errorf("Size = %+v, want {42 10}", got)
		}
		console = consoleTestConsole(&bytes.Buffer{}, WithSize(33, 12))
		if got := console.Size(); got != (geometry.Size{Width: 33, Height: 12}) {
			t.Errorf("Size = %+v, want {33 12}", got)
		}
	})

	t.Run("simple fields", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{},
			WithTabSize(4),
			WithMarkup(false),
			WithHighlight(false),
			WithEmoji(false),
			WithEmojiVariant("text"),
			WithNoColor(true),
			WithQuiet(true),
			WithSoftWrap(true),
			WithRecord(true),
			WithSafeBox(false),
			WithStyle("red"),
			WithForceInteractive(true),
		)
		if console.TabSize != 4 {
			t.Errorf("TabSize = %d, want 4", console.TabSize)
		}
		if console.Markup || console.Highlight || console.Emoji {
			t.Errorf("Markup=%v Highlight=%v Emoji=%v, want all false", console.Markup, console.Highlight, console.Emoji)
		}
		if console.EmojiVariant != "text" {
			t.Errorf("EmojiVariant = %q, want text", console.EmojiVariant)
		}
		if !console.NoColor || !console.Quiet || !console.SoftWrap || !console.Record || console.SafeBox {
			t.Errorf("NoColor=%v Quiet=%v SoftWrap=%v Record=%v SafeBox=%v",
				console.NoColor, console.Quiet, console.SoftWrap, console.Record, console.SafeBox)
		}
		if console.Style != "red" {
			t.Errorf("Style = %#v, want red", console.Style)
		}
		if !console.IsInteractive() {
			t.Error("IsInteractive = false, want true")
		}
	})

	t.Run("highlighter", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithHighlighter(nil))
		if console.Highlighter != nil {
			t.Errorf("Highlighter = %#v, want nil", console.Highlighter)
		}
		var buffer bytes.Buffer
		console = consoleTestConsole(&buffer, WithHighlighter(core.HighlighterFunc(func(text *core.Text) {
			text.Stylize("bold", 0, text.Len())
		})))
		console.Print("ab")
		if got, want := buffer.String(), "\x1b[1mab\x1b[0m\n"; got != want {
			t.Errorf("custom highlighter output = %q, want %q", got, want)
		}
	})

	t.Run("theme", func(t *testing.T) {
		theme := stylepkg.NewTheme(map[string]string{"warning": "bold red"}, false)
		console := consoleTestConsole(&bytes.Buffer{}, WithTheme(theme))
		if got, want := console.GetStyle("warning"), stylepkg.MustParseStyle("bold red"); !got.Equal(want) {
			t.Errorf("GetStyle(warning) = %v, want %v", got, want)
		}
	})

	t.Run("environ", func(t *testing.T) {
		environ := map[string]string{"COLUMNS": "100", "LINES": "30"}
		console := consoleTestConsole(&bytes.Buffer{}, WithEnviron(environ))
		if got := console.Size(); got != (geometry.Size{Width: 100, Height: 30}) {
			t.Errorf("Size = %+v, want {100 30}", got)
		}
	})

	t.Run("stderr", func(t *testing.T) {
		console := NewConsole(WithStderr(true), WithEnviron(map[string]string{}), WithLegacyWindows(false))
		if !console.Stderr {
			t.Error("Stderr = false, want true")
		}
		if console.outputFile() != os.Stderr {
			t.Errorf("outputFile() = %T, want os.Stderr", console.outputFile())
		}
	})

	t.Run("jupyter", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithForceJupyter(true))
		if !console.IsJupyter() {
			t.Error("IsJupyter = false, want true")
		}
		if console.IsTerminal() {
			t.Error("IsTerminal = true for jupyter console, want false")
		}
		if got := console.ColorSystem(); got != color.ColorSystemTruecolor {
			t.Errorf("ColorSystem = %v, want truecolor", got)
		}
	})

	t.Run("force terminal", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(true))
		if !console.IsTerminal() {
			t.Error("IsTerminal = false with WithForceTerminal(true)")
		}
		console = consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(false))
		if console.IsTerminal() {
			t.Error("IsTerminal = true with WithForceTerminal(false)")
		}
	})
}

func TestConsoleNoColorFromEnvironment(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := NewConsole(WithFile(buffer), WithColorSystem("truecolor"),
		WithEnviron(map[string]string{"NO_COLOR": "1"}), WithLegacyWindows(false))
	if !console.NoColor {
		t.Error("NoColor = false with NO_COLOR set, want true")
	}

	console = NewConsole(WithFile(buffer), WithColorSystem("truecolor"),
		WithEnviron(map[string]string{"NO_COLOR": ""}), WithLegacyWindows(false))
	if console.NoColor {
		t.Error("NoColor = true with empty NO_COLOR, want false")
	}

	// An explicit option wins over the environment.
	console = NewConsole(WithFile(buffer), WithColorSystem("truecolor"),
		WithEnviron(map[string]string{"NO_COLOR": "1"}), WithNoColor(false), WithLegacyWindows(false))
	if console.NoColor {
		t.Error("NoColor = true with WithNoColor(false), want false")
	}
}

func TestConsoleNoColorStripsColors(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer,
		WithForceTerminal(true),
		WithNoColor(true),
		WithEnviron(map[string]string{}),
		WithLegacyWindows(false),
	)
	console.Print("[bold magenta on red]FOO")
	// Bold is kept, colors are removed.
	if got, want := buffer.String(), "\x1b[1mFOO\x1b[0m\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestConsoleColorSystemOption(t *testing.T) {
	eightBit := color.ColorSystemEightBit
	tests := []struct {
		name     string
		option   ConsoleOption
		want     color.ColorSystem
		wantName string
	}{
		{"nil", WithColorSystem(nil), color.ColorSystemNone, ""},
		{"nil pointer", WithColorSystem((*color.ColorSystem)(nil)), color.ColorSystemNone, ""},
		{"none", WithColorSystem("none"), color.ColorSystemNone, ""},
		{"standard", WithColorSystem("standard"), color.ColorSystemStandard, "standard"},
		{"256", WithColorSystem("256"), color.ColorSystemEightBit, "256"},
		{"truecolor", WithColorSystem("truecolor"), color.ColorSystemTruecolor, "truecolor"},
		{"windows", WithColorSystem("windows"), color.ColorSystemWindows, "windows"},
		{"enum standard", WithColorSystem(color.ColorSystemStandard), color.ColorSystemStandard, "standard"},
		{"enum eight bit", WithColorSystem(color.ColorSystemEightBit), color.ColorSystemEightBit, "256"},
		{"enum truecolor", WithColorSystem(color.ColorSystemTruecolor), color.ColorSystemTruecolor, "truecolor"},
		{"enum windows", WithColorSystem(color.ColorSystemWindows), color.ColorSystemWindows, "windows"},
		{"enum pointer", WithColorSystem(&eightBit), color.ColorSystemEightBit, "256"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := consoleTestConsole(&bytes.Buffer{}, tt.option)
			if got := console.ColorSystem(); got != tt.want {
				t.Errorf("ColorSystem = %v, want %v", got, tt.want)
			}
			if got := console.ColorSystemName(); got != tt.wantName {
				t.Errorf("ColorSystemName = %q, want %q", got, tt.wantName)
			}
		})
	}

	// "auto" resets to environment detection, which for a buffer gives none.
	if got := consoleTestConsole(&bytes.Buffer{}, WithColorSystem("auto")).ColorSystem(); got != color.ColorSystemNone {
		t.Errorf("auto ColorSystem = %v, want none", got)
	}
	if got := consoleTestConsole(&bytes.Buffer{}, WithColorSystem(color.ColorSystemAuto)).ColorSystem(); got != color.ColorSystemNone {
		t.Errorf("ColorSystemAuto ColorSystem = %v, want none", got)
	}
}

func TestConsoleColorSystemOptionInvalid(t *testing.T) {
	for name, option := range map[string]ConsoleOption{
		"unknown name": WithColorSystem("bogus"),
		"bad number":   WithColorSystem(color.ColorSystem(99)),
		"bad type":     WithColorSystem(3.14),
	} {
		value := consoleTestPanic(func() { NewConsole(option) })
		if value == nil {
			t.Errorf("%s: expected panic", name)
		}
	}
	for _, name := range []string{"bogus", "TRUE", ""} {
		if value := consoleTestPanic(func() { ParseColorSystem(name) }); value == nil {
			t.Errorf("ParseColorSystem(%q): expected panic", name)
		}
	}
	tests := map[string]color.ColorSystem{
		"auto":      color.ColorSystemAuto,
		"none":      color.ColorSystemNone,
		"standard":  color.ColorSystemStandard,
		"256":       color.ColorSystemEightBit,
		"truecolor": color.ColorSystemTruecolor,
		"windows":   color.ColorSystemWindows,
	}
	for name, want := range tests {
		if got := ParseColorSystem(name); got != want {
			t.Errorf("ParseColorSystem(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestConsoleColorSystemDetection(t *testing.T) {
	// A non-terminal buffer never has colors.
	console := NewConsole(WithFile(&bytes.Buffer{}), WithEnviron(map[string]string{}), WithLegacyWindows(false))
	if got := console.ColorSystem(); got != color.ColorSystemNone {
		t.Errorf("non-terminal ColorSystem = %v, want none", got)
	}

	// Forced terminal with an empty environment: 16 color ANSI on unix,
	// 256 colors on Windows (Python's GetConsoleMode fails on a pipe).
	console = NewConsole(WithFile(&bytes.Buffer{}), WithForceTerminal(true),
		WithEnviron(map[string]string{}), WithLegacyWindows(false))
	want := color.ColorSystemStandard
	if runtime.GOOS == "windows" {
		want = color.ColorSystemEightBit
	}
	if got := console.ColorSystem(); got != want {
		t.Errorf("forced terminal ColorSystem = %v, want %v", got, want)
	}

	// A dumb terminal has no colors and an 80x25 size.
	console = NewConsole(WithFile(&bytes.Buffer{}), WithForceTerminal(true),
		WithEnviron(map[string]string{"TERM": "dumb"}), WithLegacyWindows(false))
	if got := console.ColorSystem(); got != color.ColorSystemNone {
		t.Errorf("dumb terminal ColorSystem = %v, want none", got)
	}
	if !console.IsDumbTerminal() {
		t.Error("IsDumbTerminal = false with TERM=dumb, want true")
	}
	if got := console.Size(); got != (geometry.Size{Width: 80, Height: 25}) {
		t.Errorf("dumb terminal Size = %+v, want {80 25}", got)
	}

	if runtime.GOOS == "windows" {
		// Legacy Windows selects the Windows color system.
		console = NewConsole(WithFile(&bytes.Buffer{}), WithForceTerminal(true),
			WithEnviron(map[string]string{}), WithLegacyWindows(true))
		if got := console.ColorSystem(); got != color.ColorSystemWindows {
			t.Errorf("legacy windows ColorSystem = %v, want windows", got)
		}
		return
	}

	tests := []struct {
		name string
		env  map[string]string
		want color.ColorSystem
	}{
		{"empty environment", map[string]string{}, color.ColorSystemStandard},
		{"xterm 16color", map[string]string{"TERM": "xterm-16color"}, color.ColorSystemStandard},
		{"xterm 256color", map[string]string{"TERM": "xterm-256color"}, color.ColorSystemEightBit},
		{"xterm kitty", map[string]string{"TERM": "xterm-kitty"}, color.ColorSystemEightBit},
		{"bare 256color", map[string]string{"TERM": "256color"}, color.ColorSystemEightBit},
		{"plain xterm", map[string]string{"TERM": "xterm"}, color.ColorSystemStandard},
		{"colorterm truecolor", map[string]string{"COLORTERM": "truecolor", "TERM": "xterm-16color"}, color.ColorSystemTruecolor},
		{"colorterm 24bit", map[string]string{"COLORTERM": "24bit"}, color.ColorSystemTruecolor},
		{"colorterm trimmed and lowercased", map[string]string{"COLORTERM": " TrueColor ", "TERM": "xterm"}, color.ColorSystemTruecolor},
		{"term trimmed and lowercased", map[string]string{"TERM": " XTERM-KITTY "}, color.ColorSystemEightBit},
		{"colorterm ignored for dumb", map[string]string{"COLORTERM": "truecolor", "TERM": "dumb"}, color.ColorSystemNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := NewConsole(WithFile(&bytes.Buffer{}), WithForceTerminal(true),
				WithEnviron(tt.env), WithLegacyWindows(false))
			if got := console.ColorSystem(); got != tt.want {
				t.Errorf("ColorSystem = %v, want %v", got, tt.want)
			}
			if got := console.DetectColorSystem(); got != tt.want {
				t.Errorf("DetectColorSystem() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConsoleIsTerminal(t *testing.T) {
	tests := []struct {
		name    string
		options []ConsoleOption
		want    bool
	}{
		{"buffer", nil, false},
		{"force true", []ConsoleOption{WithForceTerminal(true)}, true},
		{"force false", []ConsoleOption{WithForceTerminal(false)}, false},
		{"force false beats env", []ConsoleOption{WithForceTerminal(false), WithEnviron(map[string]string{"TTY_COMPATIBLE": "1"})}, false},
		{"force true beats env", []ConsoleOption{WithForceTerminal(true), WithEnviron(map[string]string{"TTY_COMPATIBLE": "0"})}, true},
		{"tty compatible 1", []ConsoleOption{WithEnviron(map[string]string{"TTY_COMPATIBLE": "1"})}, true},
		{"tty compatible 0", []ConsoleOption{WithEnviron(map[string]string{"TTY_COMPATIBLE": "0"})}, false},
		{"force color empty", []ConsoleOption{WithEnviron(map[string]string{"FORCE_COLOR": ""})}, false},
		{"force color set", []ConsoleOption{WithEnviron(map[string]string{"FORCE_COLOR": "1"})}, true},
		{"force color zero", []ConsoleOption{WithEnviron(map[string]string{"FORCE_COLOR": "0"})}, true},
		{"tty compatible beats force color", []ConsoleOption{WithEnviron(map[string]string{"TTY_COMPATIBLE": "0", "FORCE_COLOR": "1"})}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := consoleTestConsole(&bytes.Buffer{}, tt.options...)
			if got := console.IsTerminal(); got != tt.want {
				t.Errorf("IsTerminal = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("writer with IsTerminal", func(t *testing.T) {
		terminal := true
		writer := &consoleTestWriter{terminal: &terminal}
		// Use NewConsole without an explicit color system/force terminal so
		// the writer's own report is consulted.
		console := NewConsole(WithFile(writer), WithEnviron(map[string]string{}), WithLegacyWindows(false))
		if !console.IsTerminal() {
			t.Error("IsTerminal = false for a writer reporting IsTerminal() == true")
		}
		terminal = false
		if console.IsTerminal() {
			t.Error("IsTerminal = true for a writer reporting IsTerminal() == false")
		}
	})

	t.Run("non terminal os file", func(t *testing.T) {
		file, err := os.CreateTemp(t.TempDir(), "console")
		if err != nil {
			t.Fatalf("CreateTemp: %v", err)
		}
		defer file.Close()
		console := NewConsole(WithFile(file), WithEnviron(map[string]string{}), WithLegacyWindows(false))
		if console.IsTerminal() {
			t.Error("IsTerminal = true for a regular file")
		}
	})
}

func TestConsoleIsInteractive(t *testing.T) {
	tests := []struct {
		name    string
		options []ConsoleOption
		want    bool
	}{
		{"non terminal", nil, false},
		{"forced terminal", []ConsoleOption{WithForceTerminal(true)}, true},
		{"dumb terminal", []ConsoleOption{WithForceTerminal(true), WithEnviron(map[string]string{"TERM": "dumb"})}, false},
		{"unknown terminal", []ConsoleOption{WithForceTerminal(true), WithEnviron(map[string]string{"TERM": "UNKNOWN"})}, false},
		{"force interactive on", []ConsoleOption{WithForceInteractive(true)}, true},
		{"force interactive off", []ConsoleOption{WithForceTerminal(true), WithForceInteractive(false)}, false},
		{"tty interactive 1", []ConsoleOption{WithEnviron(map[string]string{"TTY_INTERACTIVE": "1"})}, true},
		{"tty interactive 0", []ConsoleOption{WithForceTerminal(true), WithEnviron(map[string]string{"TTY_INTERACTIVE": "0"})}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := consoleTestConsole(&bytes.Buffer{}, tt.options...)
			if got := console.IsInteractive(); got != tt.want {
				t.Errorf("IsInteractive = %v, want %v", got, tt.want)
			}
		})
	}

	// IsDumbTerminal requires a terminal.
	console := consoleTestConsole(&bytes.Buffer{}, WithEnviron(map[string]string{"TERM": "dumb"}))
	if console.IsDumbTerminal() {
		t.Error("IsDumbTerminal = true for a non terminal")
	}
}

func TestConsoleEncoding(t *testing.T) {
	tests := []struct {
		name     string
		encoding string
		want     string
	}{
		{"default", "", "utf-8"},
		{"utf8 upper", "UTF-8", "utf-8"},
		{"latin1", "latin-1", "latin-1"},
		{"mixed case", "Utf-16", "utf-16"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &consoleTestWriter{encoding: tt.encoding}
			console := consoleTestConsole(writer)
			if got := console.Encoding(); got != tt.want {
				t.Errorf("Encoding = %q, want %q", got, tt.want)
			}
			if got := console.Options().Encoding; got != tt.want {
				t.Errorf("Options().Encoding = %q, want %q", got, tt.want)
			}
		})
	}

	// A writer without an Encoding method defaults to utf-8.
	if got := consoleTestConsole(&bytes.Buffer{}).Encoding(); got != "utf-8" {
		t.Errorf("Encoding = %q, want utf-8", got)
	}
}

func TestConsoleSize(t *testing.T) {
	tests := []struct {
		name    string
		options []ConsoleOption
		want    geometry.Size
	}{
		{"default", nil, geometry.Size{Width: 80, Height: 25}},
		{"explicit width and height", []ConsoleOption{WithWidth(99), WithHeight(101)}, geometry.Size{Width: 99, Height: 101}},
		{"explicit legacy windows", []ConsoleOption{WithWidth(99), WithHeight(101), WithLegacyWindows(true)}, geometry.Size{Width: 98, Height: 101}},
		{"width only", []ConsoleOption{WithWidth(40)}, geometry.Size{Width: 40, Height: 25}},
		{"width only legacy", []ConsoleOption{WithWidth(40), WithLegacyWindows(true)}, geometry.Size{Width: 40, Height: 25}},
		{"height only", []ConsoleOption{WithHeight(30)}, geometry.Size{Width: 80, Height: 30}},
		{"columns", []ConsoleOption{WithEnviron(map[string]string{"COLUMNS": "314"})}, geometry.Size{Width: 314, Height: 25}},
		{"lines", []ConsoleOption{WithEnviron(map[string]string{"LINES": "220"})}, geometry.Size{Width: 80, Height: 220}},
		{"columns and lines", []ConsoleOption{WithEnviron(map[string]string{"COLUMNS": "314", "LINES": "220"})}, geometry.Size{Width: 314, Height: 220}},
		{"width beats columns", []ConsoleOption{WithWidth(40), WithEnviron(map[string]string{"COLUMNS": "314"})}, geometry.Size{Width: 40, Height: 25}},
		{"height beats lines", []ConsoleOption{WithHeight(40), WithEnviron(map[string]string{"LINES": "220"})}, geometry.Size{Width: 80, Height: 40}},
		{"broken columns", []ConsoleOption{WithEnviron(map[string]string{"COLUMNS": "broken"})}, geometry.Size{Width: 80, Height: 25}},
		{"broken lines", []ConsoleOption{WithEnviron(map[string]string{"LINES": "broken"})}, geometry.Size{Width: 80, Height: 25}},
		{"columns with legacy windows", []ConsoleOption{WithLegacyWindows(true), WithEnviron(map[string]string{"COLUMNS": "314"})}, geometry.Size{Width: 313, Height: 25}},
		// Mirrors Python's Console.__init__ + size behaviour: COLUMNS is
		// adjusted by legacy_windows at init time and again when both
		// dimensions are set.
		{"columns and lines with legacy windows", []ConsoleOption{WithLegacyWindows(true), WithEnviron(map[string]string{"COLUMNS": "314", "LINES": "220"})}, geometry.Size{Width: 312, Height: 220}},
		{"dumb terminal ignores columns", []ConsoleOption{WithForceTerminal(true), WithLegacyWindows(false), WithEnviron(map[string]string{"TERM": "dumb", "COLUMNS": "100"})}, geometry.Size{Width: 80, Height: 25}},
		{"leading zeros in columns", []ConsoleOption{WithEnviron(map[string]string{"COLUMNS": "0042"})}, geometry.Size{Width: 42, Height: 25}},
		// Python treats COLUMNS=0 as an explicit width of 0.
		{"zero columns gives zero width", []ConsoleOption{WithEnviron(map[string]string{"COLUMNS": "0"})}, geometry.Size{Width: 0, Height: 25}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := consoleTestConsole(&bytes.Buffer{}, tt.options...)
			if got := console.Size(); got != tt.want {
				t.Errorf("Size = %+v, want %+v", got, tt.want)
			}
			if got := console.Width(); got != tt.want.Width {
				t.Errorf("Width = %d, want %d", got, tt.want.Width)
			}
			if got := console.Height(); got != tt.want.Height {
				t.Errorf("Height = %d, want %d", got, tt.want.Height)
			}
		})
	}
}

func TestConsoleSizeSetters(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{}, WithWidth(80), WithHeight(25))
	if got := console.Size(); got != (geometry.Size{Width: 80, Height: 25}) {
		t.Fatalf("Size = %+v, want {80 25}", got)
	}
	console.SetSize(10, 20)
	if got := console.Size(); got != (geometry.Size{Width: 10, Height: 20}) {
		t.Errorf("Size after SetSize = %+v, want {10 20}", got)
	}
	console.SetWidth(5)
	if got := console.Size(); got != (geometry.Size{Width: 5, Height: 20}) {
		t.Errorf("Size after SetWidth = %+v, want {5 20}", got)
	}
	console.SetHeight(10)
	if got := console.Size(); got != (geometry.Size{Width: 5, Height: 10}) {
		t.Errorf("Size after SetHeight = %+v, want {5 10}", got)
	}

	// Setting the size on a console without explicit size also pins it.
	console = consoleTestConsole(&bytes.Buffer{})
	console.SetWidth(60)
	if got := console.Width(); got != 60 {
		t.Errorf("Width after SetWidth = %d, want 60", got)
	}
	if got := console.Height(); got != 25 {
		t.Errorf("Height = %d, want 25", got)
	}
}

func TestConsoleGetStyle(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})
	parsed := stylepkg.MustParseStyle("bold red on black")
	stylePointer := &parsed

	tests := []struct {
		name     string
		style    geometry.StyleType
		defaults []stylepkg.Style
		want     stylepkg.Style
	}{
		{"theme name", "repr.brace", nil, stylepkg.NewStyle(stylepkg.WithBold(true))},
		{"theme color name", "red", nil, stylepkg.NewStyle(stylepkg.WithColor("red"))},
		{"definition", "bold blue", nil, stylepkg.NewStyle(stylepkg.WithBold(true), stylepkg.WithColor("blue"))},
		{"definition with link", "link https://example.org", nil, stylepkg.NewStyle(stylepkg.WithLink("https://example.org"))},
		{"none", "none", nil, stylepkg.NullStyle()},
		{"empty", "", nil, stylepkg.NullStyle()},
		{"style value", parsed, nil, parsed},
		{"style pointer", stylePointer, nil, parsed},
		{"nil uses default", nil, []stylepkg.Style{stylepkg.NewStyle(stylepkg.WithItalic(true))}, stylepkg.NewStyle(stylepkg.WithItalic(true))},
		{"nil without default", nil, nil, stylepkg.NullStyle()},
		{"pointer nil uses default", (*stylepkg.Style)(nil), []stylepkg.Style{stylepkg.NewStyle(stylepkg.WithUnderline(true))}, stylepkg.NewStyle(stylepkg.WithUnderline(true))},
		{"invalid uses default", "nosuchstyle", []stylepkg.Style{stylepkg.NewStyle(stylepkg.WithColor("red"))}, stylepkg.NewStyle(stylepkg.WithColor("red"))},
		{"unparseable uses default", "foo bar", []stylepkg.Style{stylepkg.NewStyle(stylepkg.WithColor("green"))}, stylepkg.NewStyle(stylepkg.WithColor("green"))},
		{"integer uses default", 42, []stylepkg.Style{stylepkg.NewStyle(stylepkg.WithStrike(true))}, stylepkg.NewStyle(stylepkg.WithStrike(true))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := console.GetStyle(tt.style, tt.defaults...)
			if !got.Equal(tt.want) {
				t.Errorf("GetStyle(%#v) = %v, want %v", tt.style, got, tt.want)
			}
		})
	}
}

func TestConsoleGetStyleErrors(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})

	tests := []struct {
		style geometry.StyleType
		want  string
	}{
		{"nosuchstyle", "Failed to get style 'nosuchstyle'; unable to parse 'nosuchstyle' as color; 'nosuchstyle' is not a valid color"},
		{"foo bar", "Failed to get style 'foo bar'; unable to parse 'foo' as color; 'foo' is not a valid color"},
	}
	for _, tt := range tests {
		value := consoleTestPanic(func() { console.GetStyle(tt.style) })
		if value == nil {
			t.Errorf("GetStyle(%q): expected panic", tt.style)
			continue
		}
		missing, ok := value.(*core.MissingStyle)
		if !ok {
			t.Errorf("GetStyle(%q): panic value = %T, want *MissingStyle", tt.style, value)
			continue
		}
		if missing.Error() != tt.want {
			t.Errorf("GetStyle(%q) message = %q, want %q", tt.style, missing.Error(), tt.want)
		}
	}

	// An unsupported type without a default is a MissingStyle too.
	value := consoleTestPanic(func() { console.GetStyle(42) })
	if value == nil {
		t.Fatal("GetStyle(42): expected panic")
	}
	if _, ok := value.(*core.MissingStyle); !ok {
		t.Errorf("GetStyle(42): panic value = %T, want *MissingStyle", value)
	}
}

func TestConsoleGetStyleThemeAndLinks(t *testing.T) {
	theme := stylepkg.NewTheme(map[string]stylepkg.Style{
		"linked":   stylepkg.NewStyle(stylepkg.WithLink("https://example.org")),
		"override": stylepkg.NewStyle(stylepkg.WithColor("red")),
	}, false)
	console := consoleTestConsole(&bytes.Buffer{}, WithTheme(theme))

	// Styles with links are copied from the theme so the link id is fresh.
	first := console.GetStyle("linked")
	second := console.GetStyle("linked")
	if first.Link == nil || *first.Link != "https://example.org" {
		t.Fatalf("linked style = %v, want link https://example.org", first)
	}
	if first.Link == second.Link {
		t.Error("linked style was not copied from the theme")
	}
	// Styles without links are returned directly.
	a := console.GetStyle("override")
	b := console.GetStyle("override")
	if !a.Equal(b) {
		t.Errorf("theme override styles differ: %v vs %v", a, b)
	}

	// PushTheme overrides, PopTheme restores.
	defaultConsole := consoleTestConsole(&bytes.Buffer{})
	if !defaultConsole.GetStyle("repr.brace").Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Fatal("default repr.brace is not bold")
	}
	defaultConsole.PushTheme(stylepkg.NewTheme(map[string]string{"repr.brace": "italic"}, false))
	if got := defaultConsole.GetStyle("repr.brace"); !got.Equal(stylepkg.NewStyle(stylepkg.WithItalic(true))) {
		t.Errorf("pushed theme repr.brace = %v, want italic", got)
	}
	if err := defaultConsole.PopTheme(); err != nil {
		t.Fatalf("PopTheme: %v", err)
	}
	if got := defaultConsole.GetStyle("repr.brace"); !got.Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Errorf("restored repr.brace = %v, want bold", got)
	}
	if err := defaultConsole.PopTheme(); err == nil {
		t.Error("PopTheme on base theme: expected error")
	} else {
		var stackError *stylepkg.ThemeStackError
		if !errors.As(err, &stackError) {
			t.Errorf("PopTheme error = %T, want *ThemeStackError", err)
		}
	}
	if got := defaultConsole.GetStyle("nosuchstyle", stylepkg.NewStyle(stylepkg.WithUnderline(true))); !got.Equal(stylepkg.NewStyle(stylepkg.WithUnderline(true))) {
		t.Errorf("GetStyle with default after PopTheme = %v, want underline", got)
	}

	// Pushed styles inherit by default.
	defaultConsole.PushTheme(stylepkg.NewTheme(map[string]string{"custom": "green"}))
	if got := defaultConsole.GetStyle("custom"); !got.Equal(stylepkg.NewStyle(stylepkg.WithColor("green"))) {
		t.Errorf("GetStyle(custom) = %v, want green", got)
	}
	if got := defaultConsole.GetStyle("repr.brace"); !got.Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Errorf("inherited repr.brace = %v, want bold", got)
	}
	if err := defaultConsole.PopTheme(); err != nil {
		t.Fatalf("PopTheme: %v", err)
	}

	// A nil console resolves against the default styles.
	var nilConsole *Console
	if got := nilConsole.GetStyle("repr.brace"); !got.Equal(stylepkg.NewStyle(stylepkg.WithBold(true))) {
		t.Errorf("nil console GetStyle(repr.brace) = %v, want bold", got)
	}
	if got := nilConsole.GetStyle("bold red"); !got.Equal(stylepkg.MustParseStyle("bold red")) {
		t.Errorf("nil console GetStyle(bold red) = %v, want bold red", got)
	}
}

func TestConsoleRenderStr(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})

	t.Run("plain string", func(t *testing.T) {
		text := console.RenderStr("hello", core.WithRenderStrHighlight(false))
		if got := text.Plain(); got != "hello" {
			t.Errorf("Plain = %q, want hello", got)
		}
		if got := text.Style(); got != "" {
			t.Errorf("Style = %#v, want empty", got)
		}
		if got := text.End(); got != "\n" {
			t.Errorf("End = %q, want newline", got)
		}
	})

	t.Run("markup", func(t *testing.T) {
		text := console.RenderStr("[bold]Hello[/] [red]world[/]", core.WithRenderStrHighlight(false))
		if got := text.Plain(); got != "Hello world" {
			t.Errorf("Plain = %q, want Hello world", got)
		}
		spans := text.Spans()
		if len(spans) != 2 {
			t.Fatalf("spans = %v, want 2 spans", spans)
		}
		if spans[0].Start != 0 || spans[0].End != 5 || spans[0].Style != "bold" {
			t.Errorf("span[0] = %+v, want [0,5) bold", spans[0])
		}
		if spans[1].Start != 6 || spans[1].End != 11 || spans[1].Style != "red" {
			t.Errorf("span[1] = %+v, want [6,11) red", spans[1])
		}
	})

	t.Run("markup disabled", func(t *testing.T) {
		text := console.RenderStr("[bold]Hello[/]", core.WithRenderStrMarkup(false), core.WithRenderStrHighlight(false))
		if got := text.Plain(); got != "[bold]Hello[/]" {
			t.Errorf("Plain = %q, want literal markup", got)
		}
		if len(text.Spans()) != 0 {
			t.Errorf("Spans = %v, want none", text.Spans())
		}
	})

	t.Run("highlight defaults on", func(t *testing.T) {
		text := console.RenderStr("'foo'")
		spans := text.Spans()
		if len(spans) != 1 {
			t.Fatalf("spans = %v, want one repr span", spans)
		}
		if spans[0].Start != 0 || spans[0].End != 5 || spans[0].Style != "repr.str" {
			t.Errorf("span = %+v, want [0,5) repr.str", spans[0])
		}
	})

	t.Run("highlight disabled", func(t *testing.T) {
		text := console.RenderStr("'foo'", core.WithRenderStrHighlight(false))
		if len(text.Spans()) != 0 {
			t.Errorf("Spans = %v, want none", text.Spans())
		}
	})

	t.Run("style dropped when highlighting", func(t *testing.T) {
		// Mirrors Python: the highlighted text is rebuilt from the plain
		// string, so the base style is lost when highlighting is enabled.
		text := console.RenderStr("foo", core.WithRenderStrStyle("bold"))
		if got := text.Style(); got != "" {
			t.Errorf("Style = %#v, want empty (dropped by highlighting)", got)
		}
		text = console.RenderStr("foo", core.WithRenderStrStyle("bold"), core.WithRenderStrHighlight(false))
		if got := text.Style(); got != "bold" {
			t.Errorf("Style = %#v, want bold", got)
		}
	})

	t.Run("markup keeps style when not highlighted", func(t *testing.T) {
		text := console.RenderStr("[bold]hi[/]", core.WithRenderStrStyle("red"), core.WithRenderStrHighlight(false))
		if got := text.Style(); got != "red" {
			t.Errorf("Style = %#v, want red", got)
		}
	})

	t.Run("justify and overflow", func(t *testing.T) {
		text := console.RenderStr("hello", core.WithRenderStrHighlight(false),
			core.WithRenderStrJustify(geometry.JustifyCenter), core.WithRenderStrOverflow(geometry.OverflowEllipsis))
		if justify := text.Justify(); justify == nil || *justify != geometry.JustifyCenter {
			t.Errorf("Justify = %v, want center", justify)
		}
		if overflow := text.Overflow(); overflow == nil || *overflow != geometry.OverflowEllipsis {
			t.Errorf("Overflow = %v, want ellipsis", overflow)
		}
	})

	t.Run("emoji", func(t *testing.T) {
		text := console.RenderStr(":smile:", core.WithRenderStrHighlight(false))
		if got := text.Plain(); got != "😄" {
			t.Errorf("Plain = %q, want 😄", got)
		}
		text = console.RenderStr(":smile:", core.WithRenderStrHighlight(false), core.WithRenderStrEmoji(false))
		if got := text.Plain(); got != ":smile:" {
			t.Errorf("Plain = %q, want literal :smile:", got)
		}
	})

	t.Run("custom highlighter", func(t *testing.T) {
		highlighter := core.HighlighterFunc(func(text *core.Text) {
			text.Stylize("underline", 0, 1)
		})
		text := console.RenderStr("ab", core.WithRenderStrHighlighter(highlighter))
		spans := text.Spans()
		if len(spans) != 1 || spans[0].Start != 0 || spans[0].End != 1 {
			t.Errorf("spans = %v, want one span [0,1)", spans)
		}
	})

	t.Run("markup error", func(t *testing.T) {
		// Unclosed tags are closed implicitly, as in Python rich.
		text := console.RenderStr("[bold]oops", core.WithRenderStrHighlight(false))
		if got := text.Plain(); got != "oops" {
			t.Errorf("Plain = %q, want oops", got)
		}
		// Unmatched closing tags are markup errors.
		for _, markup := range []string{"[/]", "hello[/bold]", "[bold]a[/italic]"} {
			value := consoleTestPanic(func() { console.RenderStr(markup) })
			if value == nil {
				t.Errorf("RenderStr(%q): expected panic for malformed markup", markup)
				continue
			}
			if _, ok := value.(*core.MarkupError); !ok {
				t.Errorf("RenderStr(%q): panic value = %T, want *MarkupError", markup, value)
			}
		}
	})
}

func TestConsoleRender(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		segments := console.Render("hello", nil)
		if got, want := console.renderBuffer(segments), "hello\n"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
	})

	t.Run("markup string", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		segments := console.Render("[bold]hi[/]", nil)
		if got, want := console.renderBuffer(segments), "\x1b[1mhi\x1b[0m\n"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
	})

	t.Run("text", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		text := core.NewText("foo", core.WithTextStyle("bold"))
		segments := console.Render(text, nil)
		if got, want := console.renderBuffer(segments), "\x1b[1mfoo\x1b[0m\n"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
		// A Text value (not pointer) renders too.
		segments = console.Render(*text, nil)
		if got, want := console.renderBuffer(segments), "\x1b[1mfoo\x1b[0m\n"; got != want {
			t.Errorf("rendered value = %q, want %q", got, want)
		}
	})

	t.Run("typed nil", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		if segments := console.Render(nil, nil); len(segments) != 0 {
			t.Errorf("Render(nil) = %v, want none", segments)
		}
		var nilText *core.Text
		if segments := console.Render(nilText, nil); len(segments) != 0 {
			t.Errorf("Render(nil *Text) = %v, want none", segments)
		}
		var nilSegment *core.Segment
		if segments := console.Render(nilSegment, nil); len(segments) != 0 {
			t.Errorf("Render(nil *Segment) = %v, want none", segments)
		}
	})

	t.Run("segment", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		style := stylepkg.MustParseStyle("bold")
		segment := core.Segment{Text: "x", Style: &style}
		segments := console.Render(segment, nil)
		if len(segments) != 1 || !segments[0].Equal(segment) {
			t.Errorf("Render(Segment) = %v, want [%v]", segments, segment)
		}
		segments = console.Render(&segment, nil)
		if len(segments) != 1 || !segments[0].Equal(segment) {
			t.Errorf("Render(*Segment) = %v, want [%v]", segments, segment)
		}
	})

	t.Run("renderable", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		style := stylepkg.MustParseStyle("red")
		renderable := &consoleTestRenderable{segments: []core.Segment{{Text: "renderable", Style: &style}}}
		segments := console.Render(renderable, nil)
		if renderable.renderCalls != 1 {
			t.Errorf("render calls = %d, want 1", renderable.renderCalls)
		}
		if renderable.console != console {
			t.Error("renderable did not receive the console")
		}
		if renderable.options.MaxWidth != 80 {
			t.Errorf("options.MaxWidth = %d, want 80", renderable.options.MaxWidth)
		}
		if got, want := console.renderBuffer(segments), "\x1b[31mrenderable\x1b[0m"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
	})

	t.Run("segments renderable", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		segments := console.Render(core.Segments{Segments: []core.Segment{{Text: "a"}, {Text: "b"}}}, nil)
		if got, want := console.renderBuffer(segments), "ab"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
		segments = console.Render(core.SegmentLines{Lines: [][]core.Segment{{{Text: "a"}}, {{Text: "b"}}}}, nil)
		if got, want := console.renderBuffer(segments), "ab"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
	})

	t.Run("options", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		options := geometry.ConsoleOptions{MaxWidth: 5, MinWidth: 5, Size: geometry.Size{Width: 5, Height: 25}}
		segments := console.Render("hello world", &options)
		if got, want := console.renderBuffer(segments), "hello\nworld\n"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}

		options = geometry.ConsoleOptions{MaxWidth: 0, Size: geometry.Size{Width: 80, Height: 25}}
		if segments := console.Render("hello", &options); len(segments) != 0 {
			t.Errorf("Render with width 0 = %v, want none", segments)
		}
	})

	t.Run("markup option", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		markup := false
		highlight := false
		options := geometry.ConsoleOptions{MaxWidth: 80, Markup: &markup, Highlight: &highlight}
		segments := console.Render("[bold]x[/]", &options)
		if got, want := console.renderBuffer(segments), "[bold]x[/]\n"; got != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
	})

	t.Run("not renderable", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		for name, renderable := range map[string]geometry.RenderableType{
			"int":            42,
			"measurable":     consoleTestMeasurable{},
			"slice":          []string{"a"},
			"struct":         struct{}{},
			"typed nil text": (*core.Text)(nil),
		} {
			if name == "typed nil text" {
				continue
			}
			value := consoleTestPanic(func() { console.Render(renderable, nil) })
			if value == nil {
				t.Errorf("%s: expected panic", name)
				continue
			}
			if _, ok := value.(*core.NotRenderableError); !ok {
				t.Errorf("%s: panic value = %T, want *NotRenderableError", name, value)
			}
		}
	})

	t.Run("markup error", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{})
		value := consoleTestPanic(func() { console.Render("[bold]x[/italic]", nil) })
		if _, ok := value.(*core.MarkupError); !ok {
			t.Errorf("panic value = %T, want *MarkupError", value)
		}
	})
}

func TestConsoleRenderLines(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})

	checkLines := func(t *testing.T, got [][]core.Segment, want [][]core.Segment) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("lines = %d, want %d (%v)", len(got), len(want), got)
		}
		for index := range want {
			if len(got[index]) != len(want[index]) {
				t.Fatalf("line %d = %v, want %v", index, got[index], want[index])
			}
			for segmentIndex := range want[index] {
				if !got[index][segmentIndex].Equal(want[index][segmentIndex]) {
					t.Errorf("line %d segment %d = %v, want %v", index, segmentIndex, got[index][segmentIndex], want[index][segmentIndex])
				}
			}
		}
	}

	options := console.Options().WithWidth(5)
	checkLines(t, console.RenderLines("hello world", &options), [][]core.Segment{
		{{Text: "hello"}},
		{{Text: "world"}},
	})

	// Padding is enabled by default.
	options = console.Options().WithWidth(10)
	checkLines(t, console.RenderLines("hello", &options), [][]core.Segment{
		{{Text: "hello"}, {Text: "     "}},
	})

	// Padding can be disabled.
	checkLines(t, console.RenderLines("hello", &options, core.WithRenderLinesPad(false)), [][]core.Segment{
		{{Text: "hello"}},
	})

	// new_lines appends a newline segment to each line.
	options = console.Options().WithWidth(4)
	checkLines(t, console.RenderLines("hello", &options, core.WithRenderLinesNewLines(true)), [][]core.Segment{
		{{Text: "hell"}, {Text: "\n"}},
		{{Text: "o"}, {Text: "   "}, {Text: "\n"}},
	})

	// A style is applied to the rendered segments and to padding.
	bold := stylepkg.MustParseStyle("bold")
	options = console.Options().WithWidth(8)
	checkLines(t, console.RenderLines("hello", &options, core.WithRenderLinesStyle(bold)), [][]core.Segment{
		{{Text: "hello", Style: &bold}, {Text: "   ", Style: &bold}},
	})
	checkLines(t, console.RenderLines("hello", &options, core.WithRenderLinesStyle("bold")), [][]core.Segment{
		{{Text: "hello", Style: &bold}, {Text: "   ", Style: &bold}},
	})
	// A null style is ignored.
	checkLines(t, console.RenderLines("hello", &options, core.WithRenderLinesStyle(stylepkg.NullStyle())), [][]core.Segment{
		{{Text: "hello"}, {Text: "   "}},
	})

	// Height limits the number of lines and pads short output with blanks.
	heightOptions := func(height int, width int) *geometry.ConsoleOptions {
		opts := console.Options().WithWidth(width).WithHeight(consoleTestIntPtr(height))
		return &opts
	}

	// render_lines("hello", width=4, height=2) -> [[hell], [o + 3 spaces]]
	checkLines(t, console.RenderLines("hello", heightOptions(2, 4)), [][]core.Segment{
		{{Text: "hell"}},
		{{Text: "o"}, {Text: "   "}},
	})
	// With new_lines the padded blank lines end with a newline.
	checkLines(t, console.RenderLines("hello", heightOptions(2, 4), core.WithRenderLinesNewLines(true)), [][]core.Segment{
		{{Text: "hell"}, {Text: "\n"}},
		{{Text: "o"}, {Text: "   "}, {Text: "\n"}},
	})
	// A height greater than the content pads with blank lines.
	checkLines(t, console.RenderLines("hello", heightOptions(3, 10)), [][]core.Segment{
		{{Text: "hello"}, {Text: "     "}},
		{{Text: "          "}},
		{{Text: "          "}},
	})
	// Padded blank lines use the style.
	checkLines(t, console.RenderLines("hello", heightOptions(2, 10), core.WithRenderLinesStyle(bold)), [][]core.Segment{
		{{Text: "hello", Style: &bold}, {Text: "     ", Style: &bold}},
		{{Text: "          ", Style: &bold}},
	})
	// A height smaller than the content crops it.
	checkLines(t, console.RenderLines("hello world", heightOptions(1, 5)), [][]core.Segment{
		{{Text: "hello"}},
	})
	// A height of zero produces no lines.
	if got := console.RenderLines("hello", heightOptions(0, 4)); len(got) != 0 {
		t.Errorf("RenderLines with height 0 = %v, want none", got)
	}

	// nil options uses the console defaults (width 80, no height).
	lines := console.RenderLines("hello", nil)
	if len(lines) != 1 || core.GetLineLength(lines[0]) != 80 {
		t.Errorf("RenderLines(nil options) = %d lines, width %d; want 1 line of width 80", len(lines), core.GetLineLength(lines[0]))
	}

	// An empty string renders as an empty segment followed by padding.
	emptyOptions := console.Options().WithWidth(8)
	checkLines(t, console.RenderLines("", &emptyOptions), [][]core.Segment{
		{{Text: ""}, {Text: "        "}},
	})

	// A custom renderable goes through the console protocol.
	renderable := &consoleTestRenderable{segments: []core.Segment{{Text: "raw"}}}
	checkLines(t, console.RenderLines(renderable, &options), [][]core.Segment{
		{{Text: "raw"}, {Text: "     "}},
	})
	if renderable.renderCalls != 1 {
		t.Errorf("render calls = %d, want 1", renderable.renderCalls)
	}
}

// consoleTestIntPtr returns a pointer to value, for ConsoleOptions.WithHeight.
func consoleTestIntPtr(value int) *int {
	return &value
}

func TestConsoleMeasure(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{}, WithWidth(80))

	if got := console.Measure("hello world", nil); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("Measure(hello world) = %+v, want {5 11}", got)
	}

	options := console.Options().WithWidth(4)
	if got := console.Measure("hello world", &options); got != (core.Measurement{Minimum: 4, Maximum: 4}) {
		t.Errorf("Measure(hello world, width 4) = %+v, want {4 4}", got)
	}

	if got := console.Measure(core.NewText("hello world"), nil); got != (core.Measurement{Minimum: 5, Maximum: 11}) {
		t.Errorf("Measure(Text) = %+v, want {5 11}", got)
	}

	renderable := &consoleTestRenderable{measurement: core.Measurement{Minimum: 3, Maximum: 7}}
	if got := console.Measure(renderable, nil); got != (core.Measurement{Minimum: 3, Maximum: 7}) {
		t.Errorf("Measure(renderable) = %+v, want {3 7}", got)
	}
	if renderable.measureCall != 1 {
		t.Errorf("measure calls = %d, want 1", renderable.measureCall)
	}

	if got := console.Measure(core.Segment{Text: "x"}, nil); got != (core.Measurement{Minimum: 0, Maximum: 80}) {
		t.Errorf("Measure(Segment) = %+v, want {0 80}", got)
	}

	// The console width caps the measurement.
	narrow := consoleTestConsole(&bytes.Buffer{}, WithWidth(3))
	if got := narrow.Measure("hello world", nil); got != (core.Measurement{Minimum: 3, Maximum: 3}) {
		t.Errorf("Measure with width 3 = %+v, want {3 3}", got)
	}
}

func TestConsolePrint(t *testing.T) {
	tests := []struct {
		name    string
		options []ConsoleOption
		objects []any
		want    string
	}{
		{"single string", nil, []any{"foo"}, "foo\n"},
		{"multiple strings", nil, []any{"foo", "bar"}, "foo bar\n"},
		{"no objects", nil, nil, "\n"},
		{"empty string", nil, []any{""}, "\n"},
		{"bold text", nil, []any{core.NewText("foo", core.WithTextStyle("bold"))}, "\x1b[1mfoo\x1b[0m\n"},
		{"multiple text and strings", nil, []any{
			core.NewText("foo", core.WithTextStyle("bold")), core.NewText("bar"), "baz",
		}, "\x1b[1mfoo\x1b[0m bar baz\n"},
		{"text value", nil, []any{*core.NewText("foo", core.WithTextStyle("bold"))}, "\x1b[1mfoo\x1b[0m\n"},
		{"markup", nil, []any{"[bold]Hello[/]"}, "\x1b[1mHello\x1b[0m\n"},
		{"markup and highlight", nil, []any{"'[bold]foo[/bold]'"}, "\x1b[32m'\x1b[0m\x1b[1;32mfoo\x1b[0m\x1b[32m'\x1b[0m\n"},
		{"highlight repr string", nil, []any{"'foo'"}, "\x1b[32m'foo'\x1b[0m\n"},
		{"values", nil, []any{"a", 5, nil, true}, "a \x1b[1;36m5\x1b[0m \x1b[3;35mNone\x1b[0m \x1b[3;92mTrue\x1b[0m\n"},
		{"float value", nil, []any{1.5}, "\x1b[1;36m1.5\x1b[0m\n"},
		{"emoji default", nil, []any{"emoji :smile: done"}, "emoji 😄 done\n"},
		{"emoji disabled", []ConsoleOption{WithEmoji(false), WithHighlight(false)}, []any{":smile:"}, ":smile:\n"},
		{"emoji variant", []ConsoleOption{WithEmojiVariant("text"), WithHighlight(false)}, []any{":warning:"}, "⚠\ufe0e\n"},
		{"markup disabled", []ConsoleOption{WithMarkup(false), WithHighlight(false)}, []any{"[bold]x[/]"}, "[bold]x[/]\n"},
		{"highlight disabled", []ConsoleOption{WithHighlight(false)}, []any{"'foo'"}, "'foo'\n"},
		{"nil highlighter", []ConsoleOption{WithHighlighter(nil)}, []any{"'foo'"}, "'foo'\n"},
		{"console style", []ConsoleOption{WithStyle("red")}, []any{"foo"}, "\x1b[31mfoo\x1b[0m\n"},
		{"no color system", []ConsoleOption{WithColorSystem(nil)}, []any{"hi"}, "hi\n"},
		{"no color system with style", []ConsoleOption{WithColorSystem(nil), WithStyle("bold")}, []any{"hi"}, "hi\n"},
		{"quiet", []ConsoleOption{WithQuiet(true)}, []any{"hello"}, ""},
		{"soft wrap console option", []ConsoleOption{WithWidth(10), WithSoftWrap(true)}, []any{"foo bar baz egg"}, "foo bar baz egg\n"},
		{"terminals style kept", []ConsoleOption{WithHighlight(false)}, []any{core.NewText("abc", core.WithTextStyle("bold"))}, "\x1b[1mabc\x1b[0m\n"},
		{"text with newline", []ConsoleOption{WithHighlight(false)}, []any{core.NewText("a\nb")}, "a\nb\n"},
		{"text end is ignored", []ConsoleOption{WithHighlight(false)}, []any{core.NewText("a"), core.NewText("b")}, "a b\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			console := consoleTestConsole(buffer, tt.options...)
			console.Print(tt.objects...)
			if got := buffer.String(); got != tt.want {
				t.Errorf("Print(%v) = %q, want %q", tt.objects, got, tt.want)
			}
		})
	}
}

func TestConsolePrintln(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer)
	console.Println("hello", "world")
	if got, want := buffer.String(), "hello world\n"; got != want {
		t.Errorf("Println = %q, want %q", got, want)
	}
}

func TestConsolePrintSegmentAndRenderable(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer)
	style := stylepkg.MustParseStyle("bold")
	console.Print(core.Segment{Text: "segment", Style: &style})
	if got, want := buffer.String(), "\x1b[1msegment\x1b[0m"; got != want {
		t.Errorf("Print(Segment) = %q, want %q", got, want)
	}

	renderable := &consoleTestRenderable{segments: []core.Segment{{Text: "custom"}}}
	buffer.Reset()
	console.Print(renderable)
	if got, want := buffer.String(), "custom"; got != want {
		t.Errorf("Print(Renderable) = %q, want %q", got, want)
	}
	if renderable.renderCalls != 1 {
		t.Errorf("render calls = %d, want 1", renderable.renderCalls)
	}
	if renderable.options.MaxWidth != 80 {
		t.Errorf("options.MaxWidth = %d, want 80", renderable.options.MaxWidth)
	}

	// Text before and after a renderable is joined separately.
	buffer.Reset()
	renderable = &consoleTestRenderable{segments: []core.Segment{{Text: "R"}}}
	console.Print("before", renderable, "after")
	if got, want := buffer.String(), "before\nRafter\n"; got != want {
		t.Errorf("Print(mixed) = %q, want %q", got, want)
	}
}

func TestConsolePrintOptions(t *testing.T) {
	tests := []struct {
		name    string
		options []ConsoleOption
		objects []any
		opts    []core.PrintOption
		want    string
	}{
		{"empty with end", nil, nil, []core.PrintOption{core.WithPrintEnd("!")}, "!"},
		{"end", nil, []any{"foo"}, []core.PrintOption{core.WithPrintEnd("")}, "foo"},
		{"sep and end", nil, []any{"hello", "world"}, []core.PrintOption{core.WithPrintSep("-"), core.WithPrintEnd("!")}, "hello-world!"},
		{"empty sep", []ConsoleOption{WithHighlight(false)}, []any{"1", "2"}, []core.PrintOption{core.WithPrintSep("")}, "12\n"},
		{"style", nil, []any{"foo"}, []core.PrintOption{core.WithPrintStyle("bold")}, "\x1b[1mfoo\x1b[0m\n"},
		{"style multiple", nil, []any{"a", "b"}, []core.PrintOption{core.WithPrintStyle("red")}, "\x1b[31ma b\x1b[0m\n"},
		{"style multiple objects", nil, []any{"a", "b"}, []core.PrintOption{core.WithPrintStyle("bold"), core.WithPrintSep(", ")}, "\x1b[1ma, b\x1b[0m\n"},
		{"style multiline", nil, []any{"a\nb"}, []core.PrintOption{core.WithPrintStyle("bold")}, "\x1b[1ma\x1b[0m\n\x1b[1mb\x1b[0m\n"},
		{"no wrap", []ConsoleOption{WithWidth(10)}, []any{"foo bar baz egg"}, []core.PrintOption{core.WithPrintNoWrap(true)}, "foo bar ba\n"},
		{"soft wrap", []ConsoleOption{WithWidth(10)}, []any{"foo bar baz egg"}, []core.PrintOption{core.WithPrintSoftWrap(true)}, "foo bar baz egg\n"},
		{"overflow ellipsis", []ConsoleOption{WithWidth(8)}, []any{"hello world"}, []core.PrintOption{core.WithPrintNoWrap(true), core.WithPrintOverflow(geometry.OverflowEllipsis)}, "hello w…\n"},
		{"width argument", []ConsoleOption{WithWidth(80)}, []any{"hello"}, []core.PrintOption{core.WithPrintWidth(3)}, "hel\nlo\n"},
		{"width clamped to console", []ConsoleOption{WithWidth(5), WithHighlight(false)}, []any{"1234567890"}, []core.PrintOption{core.WithPrintWidth(20)}, "12345\n67890\n"},
		{"width zero", []ConsoleOption{WithWidth(80)}, []any{"Hello"}, []core.PrintOption{core.WithPrintWidth(0)}, ""},
		{"justify center", nil, []any{"hello"}, []core.PrintOption{core.WithPrintJustify(geometry.JustifyCenter), core.WithPrintWidth(11)}, "   hello   \n"},
		{"justify right", nil, []any{"hello"}, []core.PrintOption{core.WithPrintJustify(geometry.JustifyRight), core.WithPrintWidth(11)}, "      hello\n"},
		{"new line start single", []ConsoleOption{WithWidth(80), WithHeight(25)}, []any{"Foo"}, []core.PrintOption{core.WithPrintNewLineStart(true)}, "Foo\n"},
		{"new line start multi", []ConsoleOption{WithWidth(80), WithHeight(25)}, []any{"Foo\nbar\n"}, []core.PrintOption{core.WithPrintNewLineStart(true)}, "\nFoo\nbar\n\n"},
		{"markup override", []ConsoleOption{WithHighlight(false)}, []any{"[bold]x[/]"}, []core.PrintOption{core.WithPrintMarkup(false)}, "[bold]x[/]\n"},
		{"highlight override", []ConsoleOption{WithHighlight(false)}, []any{"'foo'"}, []core.PrintOption{core.WithPrintHighlight(true)}, "\x1b[32m'foo'\x1b[0m\n"},
		{"highlight off override", nil, []any{"'foo'"}, []core.PrintOption{core.WithPrintHighlight(false)}, "'foo'\n"},
		{"emoji override", []ConsoleOption{WithHighlight(false)}, []any{":smile:"}, []core.PrintOption{core.WithPrintEmoji(false)}, ":smile:\n"},
		{"crop wraps long lines", []ConsoleOption{WithWidth(5), WithHighlight(false)}, []any{"1234567890"}, nil, "12345\n67890\n"},
		{"crop disabled", []ConsoleOption{WithWidth(5)}, []any{"abcdef"}, []core.PrintOption{core.WithPrintNoWrap(true), core.WithPrintOverflow(geometry.OverflowIgnore), core.WithPrintCrop(false)}, "abcdef\n"},
		{"crop enabled cuts wide content", []ConsoleOption{WithWidth(5)}, []any{"abcdef"}, []core.PrintOption{core.WithPrintNoWrap(true), core.WithPrintOverflow(geometry.OverflowIgnore), core.WithPrintCrop(true)}, "abcde\n"},
		{"height does not limit print", []ConsoleOption{WithWidth(10), WithHighlight(false)}, []any{"a\nb\nc\nd"}, []core.PrintOption{core.WithPrintHeight(2)}, "a\nb\nc\nd\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			console := consoleTestConsole(buffer, tt.options...)
			console.PrintWith(tt.objects, tt.opts...)
			if got := buffer.String(); got != tt.want {
				t.Errorf("PrintWith(%v) = %q, want %q", tt.objects, got, tt.want)
			}
		})
	}
}

// TestConsolePrintHeightOption checks that the height keyword reaches the
// options passed to renderables (Print itself does not limit output lines).
func TestConsolePrintHeightOption(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{}, WithWidth(10), WithHeight(5))
	renderable := &consoleTestRenderable{segments: []core.Segment{{Text: "raw"}}}
	console.PrintWith([]any{renderable}, core.WithPrintHeight(2))
	if renderable.options.Height == nil || *renderable.options.Height != 2 {
		t.Errorf("options.Height = %v, want 2", renderable.options.Height)
	}
	if renderable.options.MaxHeight != 2 {
		t.Errorf("options.MaxHeight = %d, want 2", renderable.options.MaxHeight)
	}
}

func TestConsolePrintColorSystems(t *testing.T) {
	// Explicit color systems produce ANSI output even when the file is not a
	// terminal, as in Python rich. Colors are downgraded to the target
	// system.
	tests := []struct {
		system color.ColorSystem
		style  string
		want   string
	}{
		{color.ColorSystemTruecolor, "color(196)", "\x1b[38;5;196mhi\x1b[0m\n"},
		{color.ColorSystemTruecolor, "#ff0000", "\x1b[38;2;255;0;0mhi\x1b[0m\n"},
		{color.ColorSystemTruecolor, "red", "\x1b[31mhi\x1b[0m\n"},
		{color.ColorSystemEightBit, "color(196)", "\x1b[38;5;196mhi\x1b[0m\n"},
		{color.ColorSystemEightBit, "#ff0000", "\x1b[38;5;196mhi\x1b[0m\n"},
		{color.ColorSystemEightBit, "red", "\x1b[31mhi\x1b[0m\n"},
		{color.ColorSystemStandard, "color(196)", "\x1b[31mhi\x1b[0m\n"},
		{color.ColorSystemStandard, "#ff0000", "\x1b[31mhi\x1b[0m\n"},
		{color.ColorSystemStandard, "red", "\x1b[31mhi\x1b[0m\n"},
		{color.ColorSystemNone, "bold", "hi\n"},
	}
	for _, tt := range tests {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer, WithColorSystem(tt.system))
		console.PrintWith([]any{"hi"}, core.WithPrintStyle(tt.style))
		if got := buffer.String(); got != tt.want {
			t.Errorf("color system %v style %q = %q, want %q", tt.system, tt.style, got, tt.want)
		}
	}
}

func TestConsolePrintMarkupErrorAndMissingStyle(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer)
	value := consoleTestPanic(func() { console.Print("[bold]unclosed[/italic]") })
	if _, ok := value.(*core.MarkupError); !ok {
		t.Errorf("Print(malformed markup) panic = %T, want *MarkupError", value)
	}
	// The buffer context is unwound even when rendering panics.
	if console.bufferIndex != 0 {
		t.Errorf("bufferIndex = %d after panic, want 0", console.bufferIndex)
	}

	value = consoleTestPanic(func() { console.PrintWith([]any{"x"}, core.WithPrintStyle("nosuchstyle")) })
	if _, ok := value.(*core.MissingStyle); !ok {
		t.Errorf("Print(invalid style) panic = %T, want *MissingStyle", value)
	}
	if console.bufferIndex != 0 {
		t.Errorf("bufferIndex = %d after style panic, want 0", console.bufferIndex)
	}

	value = consoleTestPanic(func() { console.Render(42, nil) })
	if _, ok := value.(*core.NotRenderableError); !ok {
		t.Errorf("Render(42) panic = %T, want *NotRenderableError", value)
	}
}

func TestConsolePrintWritesZeroWidth(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer, WithWidth(80))
	console.PrintWith([]any{"Hello"}, core.WithPrintWidth(0))
	if got := buffer.String(); got != "" {
		t.Errorf("Print with width 0 = %q, want empty", got)
	}
}

func TestConsolePrintNewLineStartAcrossPrints(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer, WithWidth(80), WithHeight(25))
	console.PrintWith([]any{"Foo"}, core.WithPrintNewLineStart(true))
	console.PrintWith([]any{"Foo\nbar\n"}, core.WithPrintNewLineStart(true))
	if got, want := buffer.String(), "Foo\n\nFoo\nbar\n\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestConsolePrintWriterErrorAndFlush(t *testing.T) {
	// Write errors are ignored (best effort); the console keeps working.
	console := consoleTestConsole(consoleTestErrorWriter{})
	console.Print("hello")

	writer := &consoleTestWriter{}
	console = consoleTestConsole(writer)
	console.Print("hello")
	if got, want := writer.String(), "hello\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
	if writer.flushed != 1 {
		t.Errorf("flushed = %d, want 1", writer.flushed)
	}
}

func TestConsoleStyleAppliedToRenderables(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer, WithStyle(stylepkg.MustParseStyle("red")))
	// The renderable supplies its own newline, as in Python: Print does not
	// add one on behalf of a custom renderable.
	renderable := &consoleTestRenderable{segments: []core.Segment{{Text: "raw"}}}
	console.Print(renderable)
	if got, want := buffer.String(), "\x1b[31mraw\x1b[0m"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

type consoleTestStringer struct{}

func (consoleTestStringer) String() string { return "stringer" }

type consoleTestInt int

type consoleTestUint uint

type consoleTestFloat float64

func TestConsoleString(t *testing.T) {
	var nilPointer *int
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{"nil", nil, "None"},
		{"string", "hello", "hello"},
		{"true", true, "True"},
		{"false", false, "False"},
		{"int", 42, "42"},
		{"negative int", -7, "-7"},
		{"named int", consoleTestInt(3), "3"},
		{"uint", consoleTestUint(9), "9"},
		{"float64", 1.5, "1.5"},
		{"float whole", 2.0, "2.0"},
		{"named float", consoleTestFloat(0.5), "0.5"},
		{"stringer", consoleTestStringer{}, "stringer"},
		{"error", errors.New("boom"), "boom"},
		{"nil pointer", nilPointer, "None"},
		{"slice", []int{1, 2}, "[1 2]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := core.ToString(tt.value); got != tt.want {
				t.Errorf("consoleString(%#v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestConsoleEnvInt(t *testing.T) {
	tests := []struct {
		value string
		want  int
		ok    bool
	}{
		{"", 0, false},
		{"12", 12, true},
		{"007", 7, true},
		{"0", 0, true},
		{"-1", 0, false},
		{" 12", 0, false},
		{"12 ", 0, false},
		{"1a", 0, false},
		{"broken", 0, false},
	}
	for _, tt := range tests {
		got, ok := consoleParseEnvInt(tt.value)
		if got != tt.want || ok != tt.ok {
			t.Errorf("consoleParseEnvInt(%q) = (%d, %v), want (%d, %v)", tt.value, got, ok, tt.want, tt.ok)
		}
	}
}

func TestConsoleBoolHelpers(t *testing.T) {
	trueValue := true
	falseValue := false
	if !consoleBoolOr(&trueValue, false) {
		t.Error("consoleBoolOr(true, false) = false")
	}
	if consoleBoolOr(&falseValue, true) {
		t.Error("consoleBoolOr(false, true) = true")
	}
	if !consoleBoolOr(nil, true) {
		t.Error("consoleBoolOr(nil, true) = false")
	}
	if consoleBoolInt(true) != 1 || consoleBoolInt(false) != 0 {
		t.Error("consoleBoolInt mismatch")
	}
	if pointer := core.ConsoleBoolPtr(true); pointer == nil || !*pointer {
		t.Error("consoleBoolPtr(true) mismatch")
	}
	if pointer := core.ConsoleIntPtr(5); pointer == nil || *pointer != 5 {
		t.Error("consoleIntPtr(5) mismatch")
	}
}

func TestConsoleCapture(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer)

	console.BeginCapture()
	console.Print("hello")
	captured := console.EndCapture()
	if captured != "hello\n" {
		t.Errorf("captured = %q, want %q", captured, "hello\n")
	}
	if buffer.Len() != 0 {
		t.Errorf("file output = %q, want empty during capture", buffer.String())
	}

	// Capture helper.
	captured = console.Capture(func() {
		console.Print("world")
	})
	if captured != "world\n" {
		t.Errorf("Capture = %q, want %q", captured, "world\n")
	}

	// Printing after the capture writes to the file again.
	console.Print("done")
	if got := buffer.String(); got != "done\n" {
		t.Errorf("output after capture = %q, want %q", got, "done\n")
	}

	// Nested captures share the console buffer, exactly like Python rich:
	// the inner EndCapture renders and clears everything buffered so far, so
	// the outer capture only sees the output that follows.
	outer := console.Capture(func() {
		console.Print("a")
		inner := console.Capture(func() {
			console.Print("b")
		})
		if inner != "a\nb\n" {
			t.Errorf("inner capture = %q, want %q", inner, "a\nb\n")
		}
		console.Print("c")
	})
	if outer != "c\n" {
		t.Errorf("outer capture = %q, want %q", outer, "c\n")
	}
	if buffer.String() != "done\n" {
		t.Errorf("file output = %q, want done\\n", buffer.String())
	}
}

func TestConsoleCaptureWithQuiet(t *testing.T) {
	// Mirrors Python rich: a quiet console discards the buffer when each
	// Print exits its buffer context, even inside a capture, so nothing is
	// captured and nothing is written.
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer, WithQuiet(true))
	captured := console.Capture(func() { console.Print("hidden") })
	if captured != "" {
		t.Errorf("captured = %q, want empty", captured)
	}
	if buffer.Len() != 0 {
		t.Errorf("file output = %q, want empty", buffer.String())
	}
}

func TestConsoleCapturePanic(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})
	value := consoleTestPanic(func() {
		console.Capture(func() {
			console.Print("partial")
			panic("boom")
		})
	})
	if value != "boom" {
		t.Errorf("recovered = %v, want boom", value)
	}
	if console.bufferIndex != 0 {
		t.Errorf("bufferIndex = %d after panic, want 0", console.bufferIndex)
	}
	// The console still works after the panic.
	buffer := &bytes.Buffer{}
	console = consoleTestConsole(buffer)
	console.Print("ok")
	if buffer.String() != "ok\n" {
		t.Errorf("output after recovery = %q, want ok\\n", buffer.String())
	}
}

func TestConsoleRecord(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{}, WithRecord(true))
	console.Print("one")
	console.Print("two")
	if len(console.recordBuffer) == 0 {
		t.Fatal("recordBuffer is empty, want recorded segments")
	}
	var text strings.Builder
	for _, segment := range console.recordBuffer {
		text.WriteString(segment.Text)
	}
	if got, want := text.String(), "one\ntwo\n"; got != want {
		t.Errorf("recorded = %q, want %q", got, want)
	}
}

func TestConsoleControl(t *testing.T) {
	t.Run("show cursor", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer, WithForceTerminal(true))
		if !console.ShowCursor(false) {
			t.Error("ShowCursor(false) = false, want true")
		}
		console.Print("foo")
		if !console.ShowCursor(true) {
			t.Error("ShowCursor(true) = false, want true")
		}
		if got, want := buffer.String(), "\x1b[?25lfoo\n\x1b[?25h"; got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})

	t.Run("show cursor default shows", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer, WithForceTerminal(true))
		console.ShowCursor()
		if got, want := buffer.String(), "\x1b[?25h"; got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})

	t.Run("show cursor no terminal", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer)
		if console.ShowCursor(false) {
			t.Error("ShowCursor on non-terminal = true, want false")
		}
		if buffer.Len() != 0 {
			t.Errorf("output = %q, want empty", buffer.String())
		}
	})

	t.Run("clear", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer, WithForceTerminal(true))
		console.Clear()
		console.Clear(false)
		if got, want := buffer.String(), "\033[2J\033[H"+"\033[2J"; got != want {
			t.Errorf("clear output = %q, want %q", got, want)
		}
	})

	t.Run("clear no terminal", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer)
		console.Clear()
		console.Clear(false)
		if got := buffer.String(); got != "" {
			t.Errorf("clear output = %q, want empty", got)
		}
	})

	t.Run("control segments", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		console := consoleTestConsole(buffer, WithForceTerminal(true))
		console.Control(core.ControlClear())
		console.Print("BAR")
		if got, want := buffer.String(), "\x1b[2JBAR\n"; got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
		// Nil controls are ignored.
		console.Control(nil)
	})

	t.Run("bell", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(true))
		if got := console.Capture(func() { console.Bell() }); got != "\x07" {
			t.Errorf("bell capture = %q, want %q", got, "\a")
		}
	})

	t.Run("bell no terminal", func(t *testing.T) {
		// A control segment is only rendered on a terminal.
		console := consoleTestConsole(&bytes.Buffer{})
		if got := console.Capture(func() { console.Bell() }); got != "" {
			t.Errorf("bell capture on non-terminal = %q, want empty", got)
		}
	})

	t.Run("window title", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(true))
		captured := console.Capture(func() {
			if !console.SetWindowTitle("hello") {
				t.Error("SetWindowTitle = false, want true")
			}
		})
		if got, want := captured, "\x1b]0;hello\x07"; got != want {
			t.Errorf("title capture = %q, want %q", got, want)
		}
		if consoleTestConsole(&bytes.Buffer{}).SetWindowTitle("hello") {
			t.Error("SetWindowTitle on non-terminal = true, want false")
		}
	})

	t.Run("alt screen", func(t *testing.T) {
		console := consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(true))
		if console.IsAltScreen() {
			t.Error("IsAltScreen = true initially, want false")
		}
		buffer := &bytes.Buffer{}
		altConsole := consoleTestConsole(buffer, WithForceTerminal(true))
		if !altConsole.SetAltScreen(true) {
			t.Error("SetAltScreen(true) = false, want true")
		}
		if !altConsole.IsAltScreen() {
			t.Error("IsAltScreen = false after SetAltScreen(true)")
		}
		if !altConsole.SetAltScreen(false) {
			t.Error("SetAltScreen(false) = false, want true")
		}
		if altConsole.IsAltScreen() {
			t.Error("IsAltScreen = true after SetAltScreen(false)")
		}
		if got, want := buffer.String(), "\x1b[?1049h\x1b[H\x1b[?1049l"; got != want {
			t.Errorf("alt screen output = %q, want %q", got, want)
		}
		if consoleTestConsole(&bytes.Buffer{}).SetAltScreen(true) {
			t.Error("SetAltScreen on non-terminal = true, want false")
		}
		if consoleTestConsole(&bytes.Buffer{}, WithForceTerminal(true), WithLegacyWindows(true)).SetAltScreen(true) {
			t.Error("SetAltScreen on legacy windows = true, want false")
		}
	})
}

func TestConsoleErrorTypes(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		value string
	}{
		{"ConsoleError", &core.ConsoleError{Message: "console"}, "console"},
		{"StyleError", &core.StyleError{Message: "style"}, "style"},
		{"MissingStyle", &core.MissingStyle{Message: "missing"}, "missing"},
		{"NotRenderableError", &core.NotRenderableError{Message: "not renderable"}, "not renderable"},
		{"LiveError", &core.LiveError{Message: "live"}, "live"},
		{"NoAltScreen", &core.NoAltScreen{Message: "alt screen"}, "alt screen"},
		{"CaptureError", &core.CaptureError{Message: "capture"}, "capture"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.value {
				t.Errorf("Error() = %q, want %q", got, tt.value)
			}
		})
	}

	// All error types work with errors.As on their concrete types.
	var consoleError *core.ConsoleError
	if !errors.As(error(&core.ConsoleError{Message: "x"}), &consoleError) {
		t.Error("errors.As ConsoleError failed")
	}
	var missing *core.MissingStyle
	if !errors.As(error(&core.MissingStyle{Message: "x"}), &missing) {
		t.Error("errors.As MissingStyle failed")
	}
	var notRenderable *core.NotRenderableError
	if !errors.As(error(&core.NotRenderableError{Message: "x"}), &notRenderable) {
		t.Error("errors.As NotRenderableError failed")
	}
}

func TestPickBool(t *testing.T) {
	trueValue := true
	falseValue := false
	tests := []struct {
		name   string
		values []*bool
		want   bool
	}{
		{"all nil", []*bool{nil, nil}, false},
		{"single true", []*bool{&trueValue}, true},
		{"single false", []*bool{&falseValue}, false},
		{"first non nil wins", []*bool{nil, &trueValue, &falseValue}, true},
		{"explicit false beats later true", []*bool{nil, &falseValue, &trueValue}, false},
		{"nil then true", []*bool{nil, nil, &trueValue}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := core.PickBool(tt.values...); got != tt.want {
				t.Errorf("PickBool(%v) = %v, want %v", tt.values, got, tt.want)
			}
		})
	}

	if value := consoleTestPanic(func() { core.PickBool() }); value == nil {
		t.Error("PickBool(): expected panic")
	}
}

func TestConsoleImplementsInterfaces(t *testing.T) {
	var _ core.Renderable = consoleNewLine{}
	console := consoleTestConsole(&bytes.Buffer{})
	var _ interface {
		Render(*Console, geometry.ConsoleOptions) []core.Segment
	} = (*consoleTestRenderable)(nil)
	var _ interface {
		Measure(*Console, geometry.ConsoleOptions) core.Measurement
	} = (*consoleTestRenderable)(nil)
	if console == nil {
		t.Fatal("console is nil")
	}
}

func TestConsoleDefaultOutputFile(t *testing.T) {
	console := NewConsole(WithEnviron(map[string]string{}))
	if console.outputFile() != os.Stdout {
		t.Errorf("outputFile() = %T, want os.Stdout", console.outputFile())
	}
}

func TestConsoleLegacyWindowsDetection(t *testing.T) {
	console := NewConsole(WithFile(&bytes.Buffer{}), WithEnviron(map[string]string{}))
	want := winconsole.IsLegacyWindows()
	if got := console.LegacyWindows(); got != want {
		t.Errorf("LegacyWindows = %v, want %v", got, want)
	}
	if got := DetectLegacyWindows(); got != want {
		t.Errorf("DetectLegacyWindows = %v, want %v", got, want)
	}
	if runtime.GOOS != "windows" && console.LegacyWindows() {
		t.Error("LegacyWindows = true on a non Windows platform")
	}
}

func TestConsoleIsConsoleFile(t *testing.T) {
	if core.ConsoleIsConsoleFile(&bytes.Buffer{}) {
		t.Error("consoleIsConsoleFile(bytes.Buffer) = true, want false")
	}
	file, err := os.CreateTemp(t.TempDir(), "console")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	if core.ConsoleIsConsoleFile(file) {
		t.Error("consoleIsConsoleFile(regular file) = true, want false")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// A closed file fails Stat and is not a console.
	if core.ConsoleIsConsoleFile(file) {
		t.Error("consoleIsConsoleFile(closed file) = true, want false")
	}
	if core.ConsoleIsConsoleFile(nil) {
		t.Error("consoleIsConsoleFile(nil) = true, want false")
	}
}

func TestConsoleReadsProcessEnvironment(t *testing.T) {
	t.Setenv("COLUMNS", "123")
	t.Setenv("LINES", "45")
	console := NewConsole(WithFile(&bytes.Buffer{}), WithLegacyWindows(false))
	if got := console.Size(); got != (geometry.Size{Width: 123, Height: 45}) {
		t.Errorf("Size = %+v, want {123 45}", got)
	}
}

func TestConsolePrintTypedNil(t *testing.T) {
	tests := []struct {
		name   string
		object any
	}{
		{"nil text pointer", (*core.Text)(nil)},
		{"nil segment pointer", (*core.Segment)(nil)},
		{"nil interface", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			console := consoleTestConsole(buffer, WithHighlight(false))
			console.Print(tt.object)
			if got, want := buffer.String(), "None\n"; got != want {
				t.Errorf("Print(%#v) = %q, want %q", tt.object, got, want)
			}
		})
	}
}

func TestConsoleRenderLinesStyleEdgeCases(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})
	bold := stylepkg.MustParseStyle("bold")
	options := console.Options().WithWidth(5)

	lines := console.RenderLines("hi", &options, core.WithRenderLinesStyle(&bold))
	if len(lines) != 1 || len(lines[0]) != 2 {
		t.Fatalf("lines = %v, want one padded line", lines)
	}
	if lines[0][0].Style == nil || !lines[0][0].Style.Equal(bold) {
		t.Errorf("segment style = %v, want bold", lines[0][0].Style)
	}

	// A null pointer style is ignored.
	var nilStyle *stylepkg.Style
	lines = console.RenderLines("hi", &options, core.WithRenderLinesStyle(nilStyle))
	if lines[0][0].Style != nil {
		t.Errorf("segment style = %v, want nil", lines[0][0].Style)
	}

	// An empty definition resolves to the null style and is ignored.
	lines = console.RenderLines("hi", &options, core.WithRenderLinesStyle(""))
	if lines[0][0].Style != nil {
		t.Errorf("segment style = %v, want nil", lines[0][0].Style)
	}

	// An invalid style panics with MissingStyle, as GetStyle does.
	value := consoleTestPanic(func() {
		console.RenderLines("hi", &options, core.WithRenderLinesStyle("nosuchstyle"))
	})
	if _, ok := value.(*core.MissingStyle); !ok {
		t.Errorf("panic value = %T, want *MissingStyle", value)
	}

	// A negative height renders nothing.
	negative := -1
	negativeOptions := console.Options().WithWidth(5)
	negativeOptions.Height = &negative
	if got := console.RenderLines("hello", &negativeOptions); len(got) != 0 {
		t.Errorf("RenderLines with negative height = %v, want none", got)
	}
}

func TestConsoleControlDumbTerminal(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer, WithForceTerminal(true), WithEnviron(map[string]string{"TERM": "dumb"}))
	console.Control(core.ControlBell())
	if got := buffer.String(); got != "" {
		t.Errorf("control output on dumb terminal = %q, want empty", got)
	}
}

func TestConsoleControlSegmentNotWrittenOffTerminal(t *testing.T) {
	buffer := &bytes.Buffer{}
	console := consoleTestConsole(buffer)
	console.Control(core.ControlClear())
	if got := buffer.String(); got != "" {
		t.Errorf("control output on non-terminal = %q, want empty", got)
	}
}

func TestConsoleAppendBufferEmpty(t *testing.T) {
	console := consoleTestConsole(&bytes.Buffer{})
	console.appendBuffer()
	if len(console.buffer) != 0 {
		t.Errorf("buffer = %v, want empty", console.buffer)
	}
}

func TestConsoleEnvIntOverflow(t *testing.T) {
	if _, ok := consoleParseEnvInt("99999999999999999999999999"); ok {
		t.Error("consoleParseEnvInt(overflow) = true, want false")
	}
}

func TestConsoleStringNilInterfaces(t *testing.T) {
	var nilError *consoleTestError
	var nilStringer *consoleTestStringerPointer
	if got := core.ToString(nilError); got != "None" {
		t.Errorf("consoleString(nil *error) = %q, want None", got)
	}
	if got := core.ToString(nilStringer); got != "None" {
		t.Errorf("consoleString(nil *Stringer) = %q, want None", got)
	}
}

// consoleTestError is an error type used to exercise nil pointer handling.
type consoleTestError struct{}

func (e *consoleTestError) Error() string { return "error" }

// consoleTestStringerPointer is a Stringer used to exercise nil pointer
// handling.
type consoleTestStringerPointer struct{}

func (s *consoleTestStringerPointer) String() string { return "stringer" }

func TestConsoleErrorNilReceivers(t *testing.T) {
	if (*core.ConsoleError)(nil).Error() != "" {
		t.Error("nil ConsoleError.Error() != empty")
	}
	if (*core.StyleError)(nil).Error() != "" {
		t.Error("nil StyleError.Error() != empty")
	}
	if (*core.MissingStyle)(nil).Error() != "" {
		t.Error("nil MissingStyle.Error() != empty")
	}
	if (*core.NotRenderableError)(nil).Error() != "" {
		t.Error("nil NotRenderableError.Error() != empty")
	}
	if (*core.LiveError)(nil).Error() != "" {
		t.Error("nil LiveError.Error() != empty")
	}
	if (*core.NoAltScreen)(nil).Error() != "" {
		t.Error("nil NoAltScreen.Error() != empty")
	}
	if (*core.CaptureError)(nil).Error() != "" {
		t.Error("nil CaptureError.Error() != empty")
	}
}
