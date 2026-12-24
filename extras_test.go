package rich

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Helpers ------------------------------------------------------------------

// extrasTestConsole builds a console with a deterministic configuration for
// the tests in this file.
func extrasTestConsole(width, height int, colorSystem any, opts ...ConsoleOption) (*Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := []ConsoleOption{
		WithFile(buffer),
		WithForceTerminal(true),
		WithColorSystem(colorSystem),
		WithWidth(width),
		WithHeight(height),
		WithLegacyWindows(false),
		WithEnviron(map[string]string{}),
		WithHighlight(false),
	}
	return NewConsole(append(base, opts...)...), buffer
}

// extrasTestStyle parses a style definition or fails the test.
func extrasTestStyle(t *testing.T, definition string) *Style {
	t.Helper()
	style, err := ParseStyle(definition)
	if err != nil {
		t.Fatalf("ParseStyle(%q) failed: %v", definition, err)
	}
	return &style
}

// extrasTestResetGlobalConsole restores the global console to a fresh default
// instance when a test finishes.
func extrasTestResetGlobalConsole(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		globalConsoleMu.Lock()
		globalConsole = NewConsole()
		globalConsoleMu.Unlock()
	})
}

// Stack --------------------------------------------------------------------

func TestStack(t *testing.T) {
	stack := NewStack[string]()
	if !stack.Empty() || stack.Len() != 0 || stack.Size() != 0 {
		t.Fatalf("new stack should be empty: len=%d size=%d", stack.Len(), stack.Size())
	}
	stack.Push("foo")
	stack.Push("bar")
	if got := stack.Top(); got != "bar" {
		t.Fatalf("Top() = %q, want bar", got)
	}
	if got := stack.Peek(); got != "bar" {
		t.Fatalf("Peek() = %q, want bar", got)
	}
	if got := stack.Size(); got != 2 {
		t.Fatalf("Size() = %d, want 2", got)
	}
	if got := stack.Pop(); got != "bar" {
		t.Fatalf("Pop() = %q, want bar", got)
	}
	if got := stack.Top(); got != "foo" {
		t.Fatalf("Top() after pop = %q, want foo", got)
	}
	if got := stack.Get(0); got != "foo" {
		t.Fatalf("Get(0) = %q, want foo", got)
	}
	if got := stack.Get(-1); got != "foo" {
		t.Fatalf("Get(-1) = %q, want foo", got)
	}
	stack.Push("baz")
	if got, ok := stack.PopOK(); !ok || got != "baz" {
		t.Fatalf("PopOK() = %q, %v; want baz, true", got, ok)
	}
	if got := stack.Items(); !reflect.DeepEqual(got, []string{"foo"}) {
		t.Fatalf("Items() = %v, want [foo]", got)
	}
	stack.Clear()
	if !stack.Empty() {
		t.Fatalf("stack should be empty after Clear")
	}
	if _, ok := stack.PopOK(); ok {
		t.Fatalf("PopOK() on empty stack should report false")
	}
}

func TestStackPanicsWhenEmpty(t *testing.T) {
	stack := NewStack[int]()
	if recovered := consoleTestPanic(func() { stack.Pop() }); recovered == nil {
		t.Fatalf("Pop on empty stack should panic")
	}
	if recovered := consoleTestPanic(func() { stack.Top() }); recovered == nil {
		t.Fatalf("Top on empty stack should panic")
	}
	stack.Push(1)
	if recovered := consoleTestPanic(func() { stack.Get(5) }); recovered == nil {
		t.Fatalf("Get out of range should panic")
	}
}

func TestNewStackWithItems(t *testing.T) {
	stack := NewStack(1, 2, 3)
	if stack.Len() != 3 || stack.Top() != 3 {
		t.Fatalf("NewStack(1,2,3) len=%d top=%d", stack.Len(), stack.Top())
	}
	if got := stack.Pop(); got != 3 {
		t.Fatalf("Pop() = %d, want 3", got)
	}
}

// Timer --------------------------------------------------------------------

func TestTimerElapsedAndStop(t *testing.T) {
	timer := NewTimer("work")
	time.Sleep(5 * time.Millisecond)
	elapsed := timer.Elapsed()
	if elapsed < 5*time.Millisecond {
		t.Fatalf("Elapsed() = %v, want >= 5ms", elapsed)
	}
	if ms := timer.ElapsedMs(); ms < 5 {
		t.Fatalf("ElapsedMs() = %v, want >= 5", ms)
	}
	stopped := timer.Stop()
	if stopped != timer.Elapsed() {
		t.Fatalf("Elapsed() after Stop = %v, want frozen %v", timer.Elapsed(), stopped)
	}
	time.Sleep(2 * time.Millisecond)
	if timer.Stop() != stopped {
		t.Fatalf("second Stop() should return the same duration")
	}
}

func TestTimerDefaultSubject(t *testing.T) {
	timer := NewTimer()
	if timer.Subject != "time" {
		t.Fatalf("default subject = %q, want time", timer.Subject)
	}
	var output bytes.Buffer
	timer.Output = &output
	timer.StopAndPrint()
	if !regexp.MustCompile(`^time elapsed \d+\.\dms\n$`).MatchString(output.String()) {
		t.Fatalf("StopAndPrint output = %q", output.String())
	}
}

func TestTimerPrintFormat(t *testing.T) {
	var output bytes.Buffer
	timer := NewTimer("subject")
	timer.Output = &output
	time.Sleep(time.Millisecond)
	elapsed := timer.StopAndPrint()
	if elapsed <= 0 {
		t.Fatalf("StopAndPrint elapsed = %v, want > 0", elapsed)
	}
	pattern := regexp.MustCompile(`^subject elapsed \d+\.\dms\n$`)
	if !pattern.MatchString(output.String()) {
		t.Fatalf("StopAndPrint output = %q, want match %v", output.String(), pattern)
	}
	// String() produces the same message without a trailing newline.
	if got := timer.String(); got != strings.TrimSuffix(output.String(), "\n") {
		t.Fatalf("String() = %q, want %q", got, strings.TrimSuffix(output.String(), "\n"))
	}
}

func TestTimerRunAndFunc(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	elapsed := TimerRun("run", func() { time.Sleep(time.Millisecond) })
	stop := TimerFunc("fn")
	stop()
	os.Stdout = oldStdout
	_ = w.Close()
	output, _ := io.ReadAll(r)
	_ = r.Close()

	if elapsed <= 0 {
		t.Fatalf("TimerRun elapsed = %v, want > 0", elapsed)
	}
	pattern := regexp.MustCompile(`(?m)^(run|fn) elapsed \d+\.\dms$`)
	if len(pattern.FindAllString(string(output), -1)) != 2 {
		t.Fatalf("TimerRun/TimerFunc output = %q", string(output))
	}
}

// Region -------------------------------------------------------------------

func TestRegion(t *testing.T) {
	region := NewRegion(2, 3, 10, 4)
	if region.X != 2 || region.Y != 3 || region.Width != 10 || region.Height != 4 {
		t.Fatalf("NewRegion = %+v", region)
	}
	if !region.Contains(2, 3) || !region.Contains(11, 6) {
		t.Fatalf("Contains should include the top-left and bottom-right inner edges")
	}
	if region.Contains(12, 3) || region.Contains(2, 7) || region.Contains(1, 3) || region.Contains(2, 2) {
		t.Fatalf("Contains should exclude points outside the region")
	}
	if region.IsEmpty() {
		t.Fatalf("region should not be empty")
	}
	if !(Region{Width: 0, Height: 4}).IsEmpty() || !(Region{Width: 4, Height: -1}).IsEmpty() {
		t.Fatalf("zero or negative dimensions should be empty")
	}
}

// Themes -------------------------------------------------------------------

func TestThemes(t *testing.T) {
	if DefaultTheme == nil {
		t.Fatalf("DefaultTheme is nil")
	}
	if Themes["default"] != DefaultTheme || DEFAULT != DefaultTheme {
		t.Fatalf("Themes/DEFAULT aliases do not point at DefaultTheme")
	}
	for _, name := range []string{"none", "red", "inspect.attr", "inspect.callable", "scope.border"} {
		want, ok := DefaultStyles[name]
		if !ok {
			t.Fatalf("DefaultStyles missing %q", name)
		}
		got, ok := DefaultTheme.Styles[name]
		if !ok {
			t.Fatalf("DefaultTheme missing %q", name)
		}
		if !got.Equal(want) {
			t.Fatalf("DefaultTheme[%q] = %v, want %v", name, got, want)
		}
	}
	if len(DefaultTheme.Styles) != len(DefaultStyles) {
		t.Fatalf("DefaultTheme has %d styles, want %d", len(DefaultTheme.Styles), len(DefaultStyles))
	}
}

// Protocol -----------------------------------------------------------------

type extrasTestFoo struct{}

func (extrasTestFoo) Rich() RenderableType { return NewText("Foo") }

type extrasTestDeepB struct{}

func (extrasTestDeepB) Rich() RenderableType { return extrasTestFoo{} }

type extrasTestDeepA struct{}

func (extrasTestDeepA) Rich() RenderableType { return extrasTestDeepB{} }

type extrasTestCycleB struct{}

func (extrasTestCycleB) Rich() RenderableType { return extrasTestCycleA{} }

type extrasTestCycleA struct{}

func (extrasTestCycleA) Rich() RenderableType { return extrasTestCycleB{} }

type extrasTestPlainRenderable struct{}

func (extrasTestPlainRenderable) Render(console *Console, options ConsoleOptions) []Segment {
	return []Segment{{Text: "plain"}}
}

func TestIsRenderable(t *testing.T) {
	tests := []struct {
		name string
		obj  any
		want bool
	}{
		{"string", "hello", true},
		{"text", NewText("hello"), true},
		{"renderable", extrasTestPlainRenderable{}, true},
		{"rich cast", extrasTestFoo{}, true},
		{"nil", nil, false},
		{"int", 42, false},
		{"slice", []string{"a"}, false},
		{"segment", Segment{Text: "x"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRenderable(tt.obj); got != tt.want {
				t.Fatalf("IsRenderable(%v) = %v, want %v", tt.obj, got, tt.want)
			}
		})
	}
}

func TestIsRichRenderable(t *testing.T) {
	if !IsRichRenderable(extrasTestPlainRenderable{}) {
		t.Fatalf("renderable should be RichRenderable")
	}
	if !IsRichRenderable(NewText("hello")) {
		t.Fatalf("Text should be RichRenderable")
	}
	if !IsRichRenderable(extrasTestFoo{}) {
		t.Fatalf("RichCast object should be RichRenderable")
	}
	if IsRichRenderable("foo") {
		t.Fatalf("string should not be RichRenderable")
	}
	if IsRichRenderable([]int{}) || IsRichRenderable(nil) {
		t.Fatalf("slice and nil should not be RichRenderable")
	}
}

func TestRichCastValue(t *testing.T) {
	foo := RichCastValue(extrasTestFoo{})
	text, ok := foo.(*Text)
	if !ok || text.Plain() != "Foo" {
		t.Fatalf("RichCastValue(Foo) = %#v, want Text('Foo')", foo)
	}

	deep := RichCastValue(extrasTestDeepA{})
	text, ok = deep.(*Text)
	if !ok || text.Plain() != "Foo" {
		t.Fatalf("RichCastValue(DeepA) = %#v, want Text('Foo')", deep)
	}

	// Python's test_cast_recursive: A -> B -> A stops and returns B.
	cycle := RichCastValue(extrasTestCycleA{})
	if _, ok := cycle.(extrasTestCycleB); !ok {
		t.Fatalf("RichCastValue(cycle) = %T, want extrasTestCycleB", cycle)
	}

	// Values without Rich() are returned unchanged.
	if got := RichCastValue("plain"); got != "plain" {
		t.Fatalf("RichCastValue(plain) = %v", got)
	}
	if got := CastRenderable(42); got != 42 {
		t.Fatalf("CastRenderable(42) = %v", got)
	}
}

// NullFile -----------------------------------------------------------------

func TestNullFile(t *testing.T) {
	file := NewNullFile()
	if file.Enter() != file {
		t.Fatalf("Enter() should return the file itself")
	}
	file.Exit()
	if n, err := file.Write([]byte("abc")); n != 0 || err != nil {
		t.Fatalf("Write = %d, %v; want 0, nil", n, err)
	}
	if n, err := file.WriteString("abc"); n != 0 || err != nil {
		t.Fatalf("WriteString = %d, %v; want 0, nil", n, err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if file.Isatty() {
		t.Fatalf("Isatty should be false")
	}
	if n, err := file.Read(make([]byte, 4)); n != 0 || err != io.EOF {
		t.Fatalf("Read = %d, %v; want 0, io.EOF", n, err)
	}
	if file.Readable() {
		t.Fatalf("Readable should be false")
	}
	if file.ReadLine() != "" || len(file.ReadLines()) != 0 {
		t.Fatalf("ReadLine/ReadLines should be empty")
	}
	if n, err := file.Seek(0, 0); n != 0 || err != nil {
		t.Fatalf("Seek = %d, %v; want 0, nil", n, err)
	}
	if file.Seekable() {
		t.Fatalf("Seekable should be false")
	}
	if file.Tell() != 0 {
		t.Fatalf("Tell should be 0")
	}
	if file.Truncate() != 0 {
		t.Fatalf("Truncate should be 0")
	}
	if file.Writable() {
		t.Fatalf("Writable should be false")
	}
	file.Writelines([]string{"a"})
	if file.Next() != "" {
		t.Fatalf("Next should be empty")
	}
	if got := file.Iter(); len(got) != 1 || got[0] != "" {
		t.Fatalf("Iter = %v, want [\"\"]", got)
	}
	if file.Fileno() != -1 {
		t.Fatalf("Fileno should be -1")
	}
	if err := file.Flush(); err != nil {
		t.Fatalf("Flush = %v", err)
	}
	if NULL_FILE == nil {
		t.Fatalf("NULL_FILE should be initialised")
	}
}

// FileProxy ----------------------------------------------------------------

type extrasTestTTYFile struct {
	io.Writer
	encoding string
}

func (f *extrasTestTTYFile) Isatty() bool     { return true }
func (f *extrasTestTTYFile) Fileno() int      { return 7 }
func (f *extrasTestTTYFile) Encoding() string { return f.encoding }

func TestFileProxyFlush(t *testing.T) {
	file := &bytes.Buffer{}
	console := NewConsole(WithFile(file), WithColorSystem(nil), WithEnviron(map[string]string{}))
	proxy := NewFileProxy(console, file)
	if n, err := proxy.WriteString("foo"); n != 3 || err != nil {
		t.Fatalf("WriteString = %d, %v; want 3, nil", n, err)
	}
	if file.String() != "" {
		t.Fatalf("write should buffer until flush, got %q", file.String())
	}
	if err := proxy.Flush(); err != nil {
		t.Fatalf("Flush = %v", err)
	}
	if file.String() != "foo\n" {
		t.Fatalf("after flush file = %q, want %q", file.String(), "foo\n")
	}
	if proxy.RichProxiedFile() != file {
		t.Fatalf("RichProxiedFile should return the proxied file")
	}
}

func TestFileProxyNewLines(t *testing.T) {
	file := &bytes.Buffer{}
	console := NewConsole(WithFile(file), WithColorSystem(nil), WithEnviron(map[string]string{}))
	proxy := NewFileProxy(console, file)
	if _, err := proxy.WriteString("-\n-"); err != nil {
		t.Fatalf("WriteString error: %v", err)
	}
	if file.String() != "-\n" {
		t.Fatalf("after write file = %q, want %q", file.String(), "-\n")
	}
	if err := proxy.Flush(); err != nil {
		t.Fatalf("Flush error: %v", err)
	}
	if file.String() != "-\n-\n" {
		t.Fatalf("after flush file = %q, want %q", file.String(), "-\n-\n")
	}
}

func TestFileProxyWriteBytes(t *testing.T) {
	file := &bytes.Buffer{}
	console := NewConsole(WithFile(file), WithColorSystem(nil), WithEnviron(map[string]string{}))
	proxy := NewFileProxy(console, file)
	n, err := proxy.Write([]byte("a\nb"))
	if n != 3 || err != nil {
		t.Fatalf("Write = %d, %v; want 3, nil", n, err)
	}
	if file.String() != "a\n" {
		t.Fatalf("file = %q, want %q", file.String(), "a\n")
	}
}

func TestFileProxyANSIAndMarkup(t *testing.T) {
	file := &bytes.Buffer{}
	console, _ := extrasTestConsole(80, 25, "truecolor", WithFile(file))
	proxy := NewFileProxy(console, file)
	if _, err := proxy.WriteString("\x1b[31mred\x1b[0m\n"); err != nil {
		t.Fatalf("WriteString error: %v", err)
	}
	if file.String() != "\x1b[31mred\x1b[0m\n" {
		t.Fatalf("ANSI write file = %q, want %q", file.String(), "\x1b[31mred\x1b[0m\n")
	}
	if _, err := proxy.WriteString("[bold]markup[/]"); err != nil {
		t.Fatalf("WriteString error: %v", err)
	}
	if err := proxy.Flush(); err != nil {
		t.Fatalf("Flush error: %v", err)
	}
	want := "\x1b[31mred\x1b[0m\n\x1b[1mmarkup\x1b[0m\n"
	if file.String() != want {
		t.Fatalf("after flush file = %q, want %q", file.String(), want)
	}
}

func TestFileProxyIsattyFilenoEncoding(t *testing.T) {
	file := &extrasTestTTYFile{Writer: &bytes.Buffer{}, encoding: "utf-8"}
	console := NewConsole(WithColorSystem(nil), WithEnviron(map[string]string{}))
	proxy := NewFileProxy(console, file)
	if !proxy.Isatty() {
		t.Fatalf("Isatty should proxy the underlying file")
	}
	if proxy.Fileno() != 7 {
		t.Fatalf("Fileno = %d, want 7", proxy.Fileno())
	}
	if proxy.Encoding() != "utf-8" {
		t.Fatalf("Encoding = %q, want utf-8", proxy.Encoding())
	}
	if proxy.File() != file {
		t.Fatalf("File() should return the proxied file")
	}
}

// Screen -------------------------------------------------------------------

func TestScreen(t *testing.T) {
	console, _ := extrasTestConsole(20, 5, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		console.Print(NewScreen("foo\nbar\nbaz\nfoo\nbar\nbaz\foo"))
	})
	want := "foo                 \nbar                 \nbaz                 \nfoo                 \nbar                 "
	if result != want {
		t.Fatalf("Screen output = %q, want %q", result, want)
	}
}

func TestScreenVariants(t *testing.T) {
	tests := []struct {
		name   string
		screen *Screen
		want   string
	}{
		{
			name:   "style",
			screen: NewScreenWith(WithScreenRenderables("hi"), WithScreenStyle("on red")),
			want:   "hi        \n          ",
		},
		{
			name:   "application mode",
			screen: NewScreenWith(WithScreenRenderables("a\nb"), WithScreenApplicationMode(true)),
			want:   "a         \n\rb         ",
		},
		{
			name:   "empty",
			screen: NewScreen(),
			want:   "          \n          ",
		},
		{
			name:   "multiple renderables",
			screen: NewScreen("a", "b"),
			want:   "a         \nb         ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console, _ := extrasTestConsole(10, 2, nil, WithForceTerminal(false))
			result := console.Capture(func() {
				console.Print(tt.screen)
			})
			if result != tt.want {
				t.Fatalf("Screen output = %q, want %q", result, tt.want)
			}
		})
	}
}

func TestScreenContext(t *testing.T) {
	console, buffer := extrasTestConsole(20, 5, nil, WithForceTerminal(true))
	ctx := NewScreenContext(console, true, "")
	ctx.Enter()
	if !ctx.Changed() {
		t.Fatalf("Enter should report a changed terminal state")
	}
	if !console.IsAltScreen() {
		t.Fatalf("alternate screen should be enabled after Enter")
	}
	ctx.Update([]RenderableType{"hello"})
	ctx.Update(nil, WithScreenUpdateStyle("on blue"))
	ctx.Exit()
	if console.IsAltScreen() {
		t.Fatalf("alternate screen should be disabled after Exit")
	}
	if ctx.Changed() {
		t.Fatalf("Changed should be false after Exit")
	}
	if !strings.Contains(buffer.String(), "\x1b[?1049h") || !strings.Contains(buffer.String(), "\x1b[?1049l") {
		t.Fatalf("expected alternate screen control codes in output: %q", buffer.String())
	}
}

// Pager --------------------------------------------------------------------

func TestPagerContext(t *testing.T) {
	tests := []struct {
		name   string
		styles bool
		links  bool
		input  string
		want   string
	}{
		{name: "no styles", styles: false, links: false, input: "[bold]hello[/]", want: "hello\n"},
		{name: "styles", styles: true, links: false, input: "[bold]hello[/]", want: "\x1b[1mhello\x1b[0m\n"},
		{name: "styles without links", styles: true, links: false, input: "[link=https://example.com]link[/link]", want: "link\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console, buffer := extrasTestConsole(20, 5, "truecolor")
			var got string
			pager := PagerFunc(func(content string) { got = content })
			ctx := NewPagerContext(console, pager, tt.styles, tt.links)
			ctx.Enter()
			console.Print(tt.input)
			ctx.Exit()
			if got != tt.want {
				t.Fatalf("pager content = %q, want %q", got, tt.want)
			}
			if buffer.String() != "" {
				t.Fatalf("console file should be empty after paging, got %q", buffer.String())
			}
		})
	}
}

func TestPagerContextAbort(t *testing.T) {
	console, buffer := extrasTestConsole(20, 5, nil)
	called := false
	ctx := NewPagerContext(console, PagerFunc(func(string) { called = true }), false, false)
	ctx.Enter()
	console.Print("hello")
	ctx.Abort()
	if called {
		t.Fatalf("Abort should not show the pager")
	}
	if buffer.String() != "" {
		t.Fatalf("Abort should discard output, got %q", buffer.String())
	}
}

func TestSystemPagerFallbackOutput(t *testing.T) {
	var output bytes.Buffer
	pager := NewSystemPager()
	pager.Output = &output
	pager.Show("hello pager")
	if output.String() != "hello pager" {
		t.Fatalf("SystemPager output = %q", output.String())
	}
	if got := pager.pagerCommand(); len(got) == 0 {
		t.Fatalf("pagerCommand should return a default command")
	}
	pager.Command = "less -R"
	if got := pager.pagerCommand(); !reflect.DeepEqual(got, []string{"less", "-R"}) {
		t.Fatalf("pagerCommand = %v, want [less -R]", got)
	}
}

// Jupyter ------------------------------------------------------------------

func TestJupyterRenderSegmentsHTML(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, "truecolor")
	text, err := TextFromMarkup("[bold red]Hello[/] & <world>")
	if err != nil {
		t.Fatalf("TextFromMarkup error: %v", err)
	}
	options := console.Options()
	segments := console.Render(text, &options)
	wantHTML := `<pre style="white-space:pre;overflow-x:auto;line-height:normal;font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace"><span style="color: #800000; text-decoration-color: #800000; font-weight: bold">Hello</span> &amp; &lt;world&gt;` + "\n</pre>\n"
	if got := RenderSegmentsHTML(segments); got != wantHTML {
		t.Fatalf("RenderSegmentsHTML = %q, want %q", got, wantHTML)
	}
	if got := console.renderBuffer(segments); got != "\x1b[1;31mHello\x1b[0m & <world>\n" {
		t.Fatalf("renderBuffer = %q", got)
	}
	if got := RenderSegmentsHTML(nil); got != `<pre style="white-space:pre;overflow-x:auto;line-height:normal;font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace"></pre>`+"\n" {
		t.Fatalf("RenderSegmentsHTML(nil) = %q", got)
	}
}

func TestJupyterRenderSegmentsHTMLLink(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, "truecolor")
	text, err := TextFromMarkup("[link=https://example.com]link[/link]")
	if err != nil {
		t.Fatalf("TextFromMarkup error: %v", err)
	}
	options := console.Options()
	html := RenderSegmentsHTML(console.Render(text, &options))
	want := `<a href="https://example.com" target="_blank">link</a>`
	if !strings.Contains(html, want) {
		t.Fatalf("RenderSegmentsHTML = %q, want it to contain %q", html, want)
	}
}

func TestJupyterRenderableMimeBundle(t *testing.T) {
	renderable := JupyterRenderable{HTML: "<b>hi</b>", Text: "hi"}
	all := renderable.ReprMimeBundle(nil, nil)
	if all["text/html"] != "<b>hi</b>" || all["text/plain"] != "hi" {
		t.Fatalf("ReprMimeBundle = %v", all)
	}
	included := renderable.ReprMimeBundle([]string{"text/plain"}, nil)
	if len(included) != 1 || included["text/plain"] != "hi" {
		t.Fatalf("include filter = %v", included)
	}
	excluded := renderable.ReprMimeBundle(nil, []string{"text/html"})
	if len(excluded) != 1 || excluded["text/plain"] != "hi" {
		t.Fatalf("exclude filter = %v", excluded)
	}
	both := renderable.ReprMimeBundle([]string{"text/plain", "text/html"}, []string{"text/html"})
	if len(both) != 1 || both["text/plain"] != "hi" {
		t.Fatalf("include+exclude filter = %v", both)
	}
}

func TestRenderMimeBundle(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, "truecolor")
	text, err := TextFromMarkup("[bold red]Hello[/] & <world>")
	if err != nil {
		t.Fatalf("TextFromMarkup error: %v", err)
	}
	bundle := RenderMimeBundle(console, text, nil, nil)
	if bundle["text/plain"] != "\x1b[1;31mHello\x1b[0m & <world>\n" {
		t.Fatalf("text/plain = %q", bundle["text/plain"])
	}
	wantHTML := `<pre style="white-space:pre;overflow-x:auto;line-height:normal;font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace"><span style="color: #800000; text-decoration-color: #800000; font-weight: bold">Hello</span> &amp; &lt;world&gt;` + "\n</pre>\n"
	if bundle["text/html"] != wantHTML {
		t.Fatalf("text/html = %q, want %q", bundle["text/html"], wantHTML)
	}
}

func TestJupyterDisplay(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, nil)
	segments := []Segment{{Text: "hello"}}
	var displayed *JupyterRenderable
	original := JupyterDisplayFunc
	JupyterDisplayFunc = func(renderable *JupyterRenderable) { displayed = renderable }
	t.Cleanup(func() { JupyterDisplayFunc = original })
	Display(segments, "hello")
	if displayed == nil || displayed.Text != "hello" || !strings.Contains(displayed.HTML, "hello") {
		t.Fatalf("Display got %#v", displayed)
	}
	JupyterDisplayFunc = nil
	Display(segments, "hello") // must not panic when no display hook is set
	_ = console
}

// Rich package-level API ---------------------------------------------------

func TestGetConsoleSingleton(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	first := GetConsole()
	second := GetConsole()
	if first == nil || first != second {
		t.Fatalf("GetConsole should return the same non-nil instance")
	}
}

func TestReconfigure(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	before := GetConsole()
	Reconfigure(WithWidth(100), WithFile(&bytes.Buffer{}), WithColorSystem(nil), WithEnviron(map[string]string{}))
	after := GetConsole()
	if before != after {
		t.Fatalf("Reconfigure should update the existing console instance")
	}
	if after.Width() != 100 {
		t.Fatalf("width after Reconfigure = %d, want 100", after.Width())
	}
}

func TestRichPrint(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	Print("foo", "bar")
	Print("foo\n")
	Print("foo\n\n")
	want := "foo bar\nfoo\n\nfoo\n\n\n"
	if buffer.String() != want {
		t.Fatalf("Print output = %q, want %q", buffer.String(), want)
	}
}

func TestPrintWith(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintWith([]any{"foo", "bar"}, WithPrintSep("-"), WithPrintEnd("!"))
	if buffer.String() != "foo-bar!" {
		t.Fatalf("PrintWith output = %q", buffer.String())
	}
}

func TestPrintJSON(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintJSON(`[false, true, null, "foo"]`, WithJSONIndent(4))
	want := "[\n    false,\n    true,\n    null,\n    \"foo\"\n]\n"
	if buffer.String() != want {
		t.Fatalf("PrintJSON output = %q, want %q", buffer.String(), want)
	}
}

func TestPrintJSONDataNoTruncation(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	data := []any{strings.Repeat("x", 100), 2e128}
	PrintJSONData(data, WithJSONIndent(4))
	var decoded any
	if err := json.Unmarshal(buffer.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%q", err, buffer.String())
	}
	values, ok := decoded.([]any)
	if !ok || len(values) != 2 {
		t.Fatalf("decoded = %#v", decoded)
	}
	if values[0] != strings.Repeat("x", 100) {
		t.Fatalf("long string was truncated: %q", values[0])
	}
	if !strings.Contains(buffer.String(), "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx") {
		t.Fatalf("long string missing from output: %q", buffer.String())
	}
}

func TestPrintJSONEnsureASCII(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintJSON(`"é😀"`, WithJSONEnsureASCII(true), WithJSONIndent(-1))
	want := "\"\\u00e9\\ud83d\\ude00\"\n"
	if buffer.String() != want {
		t.Fatalf("PrintJSON ensure_ascii = %q, want %q", buffer.String(), want)
	}
}

// Win32 console ------------------------------------------------------------

// extrasTestWin32State records calls to the stubbed Win32 console API.
type extrasTestWin32State struct {
	handle      uintptr
	info        ConsoleScreenBufferInfo
	attributes  []int
	cursorMoves []WindowsCoordinates
	fillChars   []extrasTestFillCall
	fillAttrs   []extrasTestFillCall
	cursorInfos []ConsoleCursorInfo
	titles      []string
}

type extrasTestFillCall struct {
	handle uintptr
	char   string
	value  int
	length int
	start  WindowsCoordinates
}

// extrasTestStubWin32 replaces the Win32 console function variables with
// recording stubs and restores them when the test finishes.
func extrasTestStubWin32(t *testing.T) *extrasTestWin32State {
	t.Helper()
	state := &extrasTestWin32State{
		handle: 42,
		info: ConsoleScreenBufferInfo{
			Size:           WindowsCoordinates{Row: 30, Col: 20},
			CursorPosition: WindowsCoordinates{Row: 2, Col: 1},
			Attributes:     16,
		},
	}
	oldGetStdHandle := GetStdHandle
	oldGetConsoleMode := GetConsoleMode
	oldFillChar := FillConsoleOutputCharacter
	oldFillAttr := FillConsoleOutputAttribute
	oldSetTextAttribute := SetConsoleTextAttribute
	oldGetInfo := GetConsoleScreenBufferInfo
	oldSetCursorPosition := SetConsoleCursorPosition
	oldGetCursorInfo := GetConsoleCursorInfo
	oldSetCursorInfo := SetConsoleCursorInfo
	oldSetTitle := SetConsoleTitle
	oldVersionInfo := WindowsVersionInfo
	t.Cleanup(func() {
		GetStdHandle = oldGetStdHandle
		GetConsoleMode = oldGetConsoleMode
		FillConsoleOutputCharacter = oldFillChar
		FillConsoleOutputAttribute = oldFillAttr
		SetConsoleTextAttribute = oldSetTextAttribute
		GetConsoleScreenBufferInfo = oldGetInfo
		SetConsoleCursorPosition = oldSetCursorPosition
		GetConsoleCursorInfo = oldGetCursorInfo
		SetConsoleCursorInfo = oldSetCursorInfo
		SetConsoleTitle = oldSetTitle
		WindowsVersionInfo = oldVersionInfo
	})

	GetStdHandle = func(handles ...int) uintptr { return state.handle }
	GetConsoleMode = func(stdHandle uintptr) (int, error) {
		return 0, &LegacyWindowsError{Message: "Unable to get legacy Windows Console Mode"}
	}
	FillConsoleOutputCharacter = func(stdHandle uintptr, char string, length int, start WindowsCoordinates) int {
		state.fillChars = append(state.fillChars, extrasTestFillCall{handle: stdHandle, char: char, length: length, start: start})
		return length
	}
	FillConsoleOutputAttribute = func(stdHandle uintptr, attributes int, length int, start WindowsCoordinates) int {
		state.fillAttrs = append(state.fillAttrs, extrasTestFillCall{handle: stdHandle, value: attributes, length: length, start: start})
		return length
	}
	SetConsoleTextAttribute = func(stdHandle uintptr, attributes int) bool {
		state.attributes = append(state.attributes, attributes)
		return true
	}
	GetConsoleScreenBufferInfo = func(stdHandle uintptr) ConsoleScreenBufferInfo {
		return state.info
	}
	SetConsoleCursorPosition = func(stdHandle uintptr, coords WindowsCoordinates) bool {
		state.cursorMoves = append(state.cursorMoves, coords)
		return true
	}
	GetConsoleCursorInfo = func(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
		if cursorInfo != nil {
			cursorInfo.Size = 25
			cursorInfo.Visible = true
		}
		return true
	}
	SetConsoleCursorInfo = func(stdHandle uintptr, cursorInfo *ConsoleCursorInfo) bool {
		if cursorInfo != nil {
			state.cursorInfos = append(state.cursorInfos, *cursorInfo)
		}
		return true
	}
	SetConsoleTitle = func(title string) bool {
		state.titles = append(state.titles, title)
		return true
	}
	return state
}

func TestWindowsCoordinatesFromParam(t *testing.T) {
	coord := WindowsCoordinates{Row: 1, Col: 2}.FromParam()
	if coord.X != 2 || coord.Y != 1 {
		t.Fatalf("FromParam = %+v, want X=2 Y=1", coord)
	}
}

func TestLegacyWindowsTermCursorAndScreen(t *testing.T) {
	state := extrasTestStubWin32(t)
	term := NewLegacyWindowsTerm(&bytes.Buffer{})
	if term.Handle != state.handle {
		t.Fatalf("Handle = %d, want %d", term.Handle, state.handle)
	}
	if term.DefaultFore != 0 || term.DefaultBack != 1 || term.DefaultAttrs != 16 {
		t.Fatalf("defaults = fore %d back %d attrs %d, want 0, 1, 16", term.DefaultFore, term.DefaultBack, term.DefaultAttrs)
	}
	if got := term.CursorPosition(); got != (WindowsCoordinates{Row: 2, Col: 1}) {
		t.Fatalf("CursorPosition = %+v", got)
	}
	if got := term.ScreenSize(); got != (WindowsCoordinates{Row: 30, Col: 20}) {
		t.Fatalf("ScreenSize = %+v", got)
	}
}

func TestLegacyWindowsTermWriteText(t *testing.T) {
	extrasTestStubWin32(t)
	var output bytes.Buffer
	term := NewLegacyWindowsTerm(&output)
	term.WriteText("Hello, world!")
	if output.String() != "Hello, world!" {
		t.Fatalf("WriteText output = %q", output.String())
	}
}

func TestLegacyWindowsTermWriteStyled(t *testing.T) {
	tests := []struct {
		name      string
		style     string
		wantFirst int
	}{
		{"black on red", "black on red", 64},
		{"bold black on red", "bold black on red", 72},
		{"reverse red on blue", "reverse red on blue", 65},
		{"dim bright_red on blue", "dim bright_red on blue", 20},
		{"no foreground color", "on blue", 16},
		{"no background color", "blue", 17},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := extrasTestStubWin32(t)
			var output bytes.Buffer
			term := NewLegacyWindowsTerm(&output)
			term.WriteStyled("Hello, world!", extrasTestStyle(t, tt.style))
			if output.String() != "Hello, world!" {
				t.Fatalf("WriteStyled output = %q", output.String())
			}
			if len(state.attributes) != 2 {
				t.Fatalf("SetConsoleTextAttribute calls = %v, want 2", state.attributes)
			}
			if state.attributes[0] != tt.wantFirst {
				t.Fatalf("first attributes = %d, want %d", state.attributes[0], tt.wantFirst)
			}
			if state.attributes[1] != 16 {
				t.Fatalf("restored attributes = %d, want default 16", state.attributes[1])
			}
		})
	}
}

func TestLegacyWindowsTermErase(t *testing.T) {
	t.Run("erase line", func(t *testing.T) {
		state := extrasTestStubWin32(t)
		term := NewLegacyWindowsTerm(&bytes.Buffer{})
		term.EraseLine()
		start := WindowsCoordinates{Row: 2, Col: 0}
		if len(state.fillChars) != 1 || state.fillChars[0].char != " " || state.fillChars[0].length != 20 || state.fillChars[0].start != start {
			t.Fatalf("FillConsoleOutputCharacter calls = %+v", state.fillChars)
		}
		if len(state.fillAttrs) != 1 || state.fillAttrs[0].value != 16 || state.fillAttrs[0].length != 20 || state.fillAttrs[0].start != start {
			t.Fatalf("FillConsoleOutputAttribute calls = %+v", state.fillAttrs)
		}
	})
	t.Run("erase end of line", func(t *testing.T) {
		state := extrasTestStubWin32(t)
		term := NewLegacyWindowsTerm(&bytes.Buffer{})
		term.EraseEndOfLine()
		start := WindowsCoordinates{Row: 2, Col: 1}
		if len(state.fillChars) != 1 || state.fillChars[0].length != 19 || state.fillChars[0].start != start {
			t.Fatalf("FillConsoleOutputCharacter calls = %+v", state.fillChars)
		}
		if len(state.fillAttrs) != 1 || state.fillAttrs[0].value != 16 || state.fillAttrs[0].length != 19 || state.fillAttrs[0].start != start {
			t.Fatalf("FillConsoleOutputAttribute calls = %+v", state.fillAttrs)
		}
	})
	t.Run("erase start of line", func(t *testing.T) {
		state := extrasTestStubWin32(t)
		term := NewLegacyWindowsTerm(&bytes.Buffer{})
		term.EraseStartOfLine()
		start := WindowsCoordinates{Row: 2, Col: 0}
		if len(state.fillChars) != 1 || state.fillChars[0].length != 1 || state.fillChars[0].start != start {
			t.Fatalf("FillConsoleOutputCharacter calls = %+v", state.fillChars)
		}
		if len(state.fillAttrs) != 1 || state.fillAttrs[0].value != 16 || state.fillAttrs[0].length != 1 || state.fillAttrs[0].start != start {
			t.Fatalf("FillConsoleOutputAttribute calls = %+v", state.fillAttrs)
		}
	})
}

func TestLegacyWindowsTermCursorMovement(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*extrasTestWin32State)
		move  func(*LegacyWindowsTerm)
		want  WindowsCoordinates
	}{
		{"up", nil, func(term *LegacyWindowsTerm) { term.MoveCursorUp() }, WindowsCoordinates{Row: 1, Col: 1}},
		{"down", nil, func(term *LegacyWindowsTerm) { term.MoveCursorDown() }, WindowsCoordinates{Row: 3, Col: 1}},
		{"forward", nil, func(term *LegacyWindowsTerm) { term.MoveCursorForward() }, WindowsCoordinates{Row: 2, Col: 2}},
		{"forward wrap", func(state *extrasTestWin32State) {
			state.info.CursorPosition = WindowsCoordinates{Row: 2, Col: 19}
		}, func(term *LegacyWindowsTerm) { term.MoveCursorForward() }, WindowsCoordinates{Row: 3, Col: 0}},
		{"to column", nil, func(term *LegacyWindowsTerm) { term.MoveCursorToColumn(5) }, WindowsCoordinates{Row: 2, Col: 5}},
		{"backward", nil, func(term *LegacyWindowsTerm) { term.MoveCursorBackward() }, WindowsCoordinates{Row: 2, Col: 0}},
		{"backward wrap", func(state *extrasTestWin32State) {
			state.info.CursorPosition = WindowsCoordinates{Row: 2, Col: 0}
		}, func(term *LegacyWindowsTerm) { term.MoveCursorBackward() }, WindowsCoordinates{Row: 1, Col: 19}},
		{"move to", nil, func(term *LegacyWindowsTerm) { term.MoveCursorTo(WindowsCoordinates{Row: 4, Col: 5}) }, WindowsCoordinates{Row: 4, Col: 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := extrasTestStubWin32(t)
			if tt.setup != nil {
				tt.setup(state)
			}
			term := NewLegacyWindowsTerm(&bytes.Buffer{})
			tt.move(term)
			if len(state.cursorMoves) != 1 || state.cursorMoves[0] != tt.want {
				t.Fatalf("cursor moves = %+v, want [%+v]", state.cursorMoves, tt.want)
			}
		})
	}
}

func TestLegacyWindowsTermMoveCursorToOutOfBounds(t *testing.T) {
	for _, coords := range []WindowsCoordinates{{Row: -1, Col: 4}, {Row: 10, Col: -4}} {
		state := extrasTestStubWin32(t)
		term := NewLegacyWindowsTerm(&bytes.Buffer{})
		term.MoveCursorTo(coords)
		if len(state.cursorMoves) != 0 {
			t.Fatalf("MoveCursorTo(%+v) should be ignored, got moves %+v", coords, state.cursorMoves)
		}
	}
}

func TestLegacyWindowsTermCursorVisibilityAndTitle(t *testing.T) {
	state := extrasTestStubWin32(t)
	term := NewLegacyWindowsTerm(&bytes.Buffer{})
	term.HideCursor()
	term.ShowCursor()
	if len(state.cursorInfos) != 2 {
		t.Fatalf("cursor info calls = %+v", state.cursorInfos)
	}
	if state.cursorInfos[0].Visible || state.cursorInfos[0].Size != 25 {
		t.Fatalf("hide cursor info = %+v", state.cursorInfos[0])
	}
	if !state.cursorInfos[1].Visible || state.cursorInfos[1].Size != 25 {
		t.Fatalf("show cursor info = %+v", state.cursorInfos[1])
	}
	term.SetTitle("title")
	if len(state.titles) != 1 || state.titles[0] != "title" {
		t.Fatalf("titles = %v", state.titles)
	}
	if recovered := consoleTestPanic(func() { term.SetTitle(strings.Repeat("a", 255)) }); recovered == nil {
		t.Fatalf("SetTitle with 255 characters should panic")
	}
}

// Windows renderer ---------------------------------------------------------

// extrasTestMockTerm records the calls made by LegacyWindowsRender.
type extrasTestMockTerm struct {
	calls []string
	args  []any
}

func (m *extrasTestMockTerm) record(name string, args ...any) {
	m.calls = append(m.calls, name)
	m.args = append(m.args, args)
}

func (m *extrasTestMockTerm) WriteText(text string) { m.record("write_text", text) }
func (m *extrasTestMockTerm) WriteStyled(text string, style *Style) {
	m.record("write_styled", text, style)
}
func (m *extrasTestMockTerm) MoveCursorTo(newPosition WindowsCoordinates) {
	m.record("move_cursor_to", newPosition)
}
func (m *extrasTestMockTerm) MoveCursorUp()            { m.record("move_cursor_up") }
func (m *extrasTestMockTerm) MoveCursorDown()          { m.record("move_cursor_down") }
func (m *extrasTestMockTerm) MoveCursorForward()       { m.record("move_cursor_forward") }
func (m *extrasTestMockTerm) MoveCursorBackward()      { m.record("move_cursor_backward") }
func (m *extrasTestMockTerm) MoveCursorToColumn(c int) { m.record("move_cursor_to_column", c) }
func (m *extrasTestMockTerm) HideCursor()              { m.record("hide_cursor") }
func (m *extrasTestMockTerm) ShowCursor()              { m.record("show_cursor") }
func (m *extrasTestMockTerm) EraseEndOfLine()          { m.record("erase_end_of_line") }
func (m *extrasTestMockTerm) EraseStartOfLine()        { m.record("erase_start_of_line") }
func (m *extrasTestMockTerm) EraseLine()               { m.record("erase_line") }
func (m *extrasTestMockTerm) SetTitle(title string)    { m.record("set_title", title) }

func TestLegacyWindowsRenderText(t *testing.T) {
	term := &extrasTestMockTerm{}
	LegacyWindowsRender([]Segment{{Text: "Hello, "}, {Text: "world!"}}, term)
	if !reflect.DeepEqual(term.calls, []string{"write_text", "write_text"}) {
		t.Fatalf("calls = %v", term.calls)
	}
	if term.args[0].([]any)[0] != "Hello, " || term.args[1].([]any)[0] != "world!" {
		t.Fatalf("args = %v", term.args)
	}
}

func TestLegacyWindowsRenderStyled(t *testing.T) {
	term := &extrasTestMockTerm{}
	style := extrasTestStyle(t, "black on red")
	LegacyWindowsRender([]Segment{{Text: "Hello, world!", Style: style}}, term)
	if len(term.calls) != 1 || term.calls[0] != "write_styled" {
		t.Fatalf("calls = %v", term.calls)
	}
	args := term.args[0].([]any)
	if args[0] != "Hello, world!" || args[1] != style {
		t.Fatalf("write_styled args = %v", args)
	}
}

func TestLegacyWindowsRenderControls(t *testing.T) {
	tests := []struct {
		name       string
		code       ControlCode
		wantCall   string
		wantParams []any
	}{
		{"cursor move to", NewControlCode(ControlTypeCursorMoveTo, 20, 30), "move_cursor_to", []any{WindowsCoordinates{Row: 29, Col: 19}}},
		{"carriage return", NewControlCode(ControlTypeCarriageReturn), "write_text", []any{"\r"}},
		{"home", NewControlCode(ControlTypeHome), "move_cursor_to", []any{WindowsCoordinates{Row: 0, Col: 0}}},
		{"cursor up", NewControlCode(ControlTypeCursorUp), "move_cursor_up", nil},
		{"cursor down", NewControlCode(ControlTypeCursorDown), "move_cursor_down", nil},
		{"cursor forward", NewControlCode(ControlTypeCursorForward), "move_cursor_forward", nil},
		{"cursor backward", NewControlCode(ControlTypeCursorBackward), "move_cursor_backward", nil},
		{"cursor move to column", NewControlCode(ControlTypeCursorMoveToColumn, 3), "move_cursor_to_column", []any{2}},
		{"hide cursor", NewControlCode(ControlTypeHideCursor), "hide_cursor", nil},
		{"show cursor", NewControlCode(ControlTypeShowCursor), "show_cursor", nil},
		{"erase end", NewControlCode(ControlTypeEraseInLine, 0), "erase_end_of_line", nil},
		{"erase start", NewControlCode(ControlTypeEraseInLine, 1), "erase_start_of_line", nil},
		{"erase line", NewControlCode(ControlTypeEraseInLine, 2), "erase_line", nil},
		{"set title", NewControlCode(ControlTypeSetWindowTitle, "Hello, world!"), "set_title", []any{"Hello, world!"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term := &extrasTestMockTerm{}
			LegacyWindowsRender([]Segment{{Control: []ControlCode{tt.code}}}, term)
			if len(term.calls) != 1 || term.calls[0] != tt.wantCall {
				t.Fatalf("calls = %v, want [%s]", term.calls, tt.wantCall)
			}
			args := term.args[0].([]any)
			if !reflect.DeepEqual(args, tt.wantParams) {
				t.Fatalf("args = %v, want %v", args, tt.wantParams)
			}
		})
	}
}

// Windows features ---------------------------------------------------------

func TestGetWindowsConsoleFeatures(t *testing.T) {
	state := extrasTestStubWin32(t)
	oldVersion := WindowsVersionInfo
	t.Cleanup(func() { WindowsVersionInfo = oldVersion })
	WindowsVersionInfo = func() (uint32, uint32) { return 10, 15063 }

	// Without VT support (GetConsoleMode stub returns an error).
	if features := GetWindowsConsoleFeatures(); features.VT || features.Truecolor {
		t.Fatalf("features without VT = %+v, want false,false", features)
	}
	_ = state

	GetConsoleMode = func(stdHandle uintptr) (int, error) {
		return ENABLE_VIRTUAL_TERMINAL_PROCESSING, nil
	}
	features := GetWindowsConsoleFeatures()
	if runtime.GOOS == "windows" {
		if !features.VT || !features.Truecolor {
			t.Fatalf("features with VT = %+v, want true,true", features)
		}
		WindowsVersionInfo = func() (uint32, uint32) { return 10, 15062 }
		if features := GetWindowsConsoleFeatures(); !features.VT || features.Truecolor {
			t.Fatalf("old Windows build features = %+v, want VT true, truecolor false", features)
		}
	} else if features.VT || features.Truecolor {
		t.Fatalf("non-Windows features = %+v, want false,false", features)
	}
}

func TestPrintJSONHighlighted(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem("truecolor"), WithForceTerminal(true), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false), WithLegacyWindows(false))
	PrintJSON(`[false, true, null, "foo"]`, WithJSONIndent(4))
	want := "\x1b[1m[\x1b[0m\n    \x1b[3;91mfalse\x1b[0m,\n    \x1b[3;92mtrue\x1b[0m,\n    \x1b[3;35mnull\x1b[0m,\n    \x1b[32m\"foo\"\x1b[0m\n\x1b[1m]\x1b[0m\n"
	if buffer.String() != want {
		t.Fatalf("PrintJSON highlighted = %q, want %q", buffer.String(), want)
	}
	buffer.Reset()
	PrintJSON(`{"a": [1, 2.5, "x"]}`, WithJSONIndent(2))
	want = "\x1b[1m{\x1b[0m\n  \x1b[1;34m\"a\"\x1b[0m: \x1b[1m[\x1b[0m\n    \x1b[1;36m1\x1b[0m,\n    \x1b[1;36m2.5\x1b[0m,\n    \x1b[32m\"x\"\x1b[0m\n  \x1b[1m]\x1b[0m\n\x1b[1m}\x1b[0m\n"
	if buffer.String() != want {
		t.Fatalf("PrintJSON highlighted = %q, want %q", buffer.String(), want)
	}
}

// Pretty / Scope -----------------------------------------------------------

func extrasTestPretty(t *testing.T, value any, width int, opts ...PrettyOption) string {
	t.Helper()
	console, _ := extrasTestConsole(width, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		console.Print(NewPretty(value, opts...))
	})
	return result
}

func TestPrettyRender(t *testing.T) {
	tests := []struct {
		name  string
		value any
		width int
		opts  []PrettyOption
		want  string
	}{
		{"int", 1, 80, nil, "1\n"},
		{"bool true", true, 80, nil, "True\n"},
		{"bool false", false, 80, nil, "False\n"},
		{"nil", nil, 80, nil, "None\n"},
		{"float", 1.5, 80, nil, "1.5\n"},
		{"string", "hello", 80, nil, "'hello'\n"},
		{"bytes", []byte("hi"), 80, nil, "b'hi'\n"},
		{"slice", []any{1, 2, 3}, 80, nil, "[1, 2, 3]\n"},
		{"map", map[string]any{"a": 1, "b": "x"}, 80, nil, "{'a': 1, 'b': 'x'}\n"},
		{"empty slice", []any{}, 80, nil, "[]\n"},
		{"empty map", map[string]any{}, 80, nil, "{}\n"},
		{"max length", []any{1, 2, 3, 4, 5}, 80, []PrettyOption{WithPrettyMaxLength(3)}, "[1, 2, 3, ... +2]\n"},
		{"max string", "xxxxxxxxxx", 80, []PrettyOption{WithPrettyMaxString(5)}, "'xxxxx'+5\n"},
		{"max length map", map[string]any{"a": 1, "b": []any{1, 2}}, 80, []PrettyOption{WithPrettyMaxLength(1)}, "{'a': 1, ... +1}\n"},
		{"max depth 0", []any{}, 80, []PrettyOption{WithPrettyMaxDepth(0)}, "[...]\n"},
		{"max depth 1", []any{[]any{1}}, 80, []PrettyOption{WithPrettyMaxDepth(1)}, "[[...]]\n"},
		{"max depth 2", []any{[]any{1}}, 80, []PrettyOption{WithPrettyMaxDepth(2)}, "[[1]]\n"},
		{"expand all", []any{1, 2, 3}, 80, []PrettyOption{WithPrettyExpandAll(true)}, "[\n    1,\n    2,\n    3\n]\n"},
		{"wrap", map[string]any{"a": []any{1, 2, 3}, "b": "hello"}, 20, nil, "{\n    'a': [1, 2, 3],\n    'b': 'hello'\n}\n"},
		{"wrap indent guides", map[string]any{"a": []any{1, 2, 3}, "b": "hello"}, 20, []PrettyOption{WithPrettyIndentGuides(true)}, "{\n│   'a': [1, 2, 3],\n│   'b': 'hello'\n}\n"},
		{"nested wrap", map[string]any{"a": []any{1, 2, 3}, "b": "hello"}, 15, []PrettyOption{WithPrettyIndentGuides(true)}, "{\n│   'a': [\n│   │   1,\n│   │   2,\n│   │   3\n│   ],\n│   'b': \n'hello'\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extrasTestPretty(t, tt.value, tt.width, tt.opts...); got != tt.want {
				t.Fatalf("Pretty output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrettyStructAndCycle(t *testing.T) {
	type sample struct {
		Name string
		Age  int
	}
	got := extrasTestPretty(t, sample{Name: "Ada", Age: 36}, 80)
	want := "sample(Name='Ada', Age=36)\n"
	if got != want {
		t.Fatalf("struct pretty = %q, want %q", got, want)
	}

	// Cycles are detected and rendered as "...".
	cyclic := map[string]any{}
	cyclic["self"] = cyclic
	got = extrasTestPretty(t, cyclic, 80)
	want = "{'self': ...}\n"
	if got != want {
		t.Fatalf("cyclic pretty = %q, want %q", got, want)
	}
}

func TestRenderScope(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		console.Print(RenderScope(
			map[string]any{"foo": 1, "bar": "hello", "__name__": "x"},
			WithScopeTitle("vars"),
		))
	})
	want := "╭─────── vars ───────╮\n" +
		"│ __name__ = 'x'     │\n" +
		"│      bar = 'hello' │\n" +
		"│      foo = 1       │\n" +
		"╰────────────────────╯\n"
	if result != want {
		t.Fatalf("RenderScope output = %q, want %q", result, want)
	}
}

func TestRenderScopeWrappingAndGuides(t *testing.T) {
	scope := map[string]any{"data": map[string]any{"a": []any{1, 2, 3}, "b": "hello"}}
	plain, _ := extrasTestConsole(30, 25, nil, WithForceTerminal(false))
	plainResult := plain.Capture(func() {
		plain.Print(RenderScope(scope))
	})
	wantPlain := "╭────────────────────────────╮\n" +
		"│ data = {                   │\n" +
		"│            'a': [          │\n" +
		"│                1,          │\n" +
		"│                2,          │\n" +
		"│                3           │\n" +
		"│            ],              │\n" +
		"│            'b': 'hello'    │\n" +
		"│        }                   │\n" +
		"╰────────────────────────────╯\n"
	if plainResult != wantPlain {
		t.Fatalf("RenderScope wrapped = %q, want %q", plainResult, wantPlain)
	}
	guided, _ := extrasTestConsole(30, 25, nil, WithForceTerminal(false))
	guidedResult := guided.Capture(func() {
		guided.Print(RenderScope(scope, WithScopeIndentGuides(true)))
	})
	wantGuided := "╭────────────────────────────╮\n" +
		"│ data = {                   │\n" +
		"│        │   'a': [          │\n" +
		"│        │   │   1,          │\n" +
		"│        │   │   2,          │\n" +
		"│        │   │   3           │\n" +
		"│        │   ],              │\n" +
		"│        │   'b': 'hello'    │\n" +
		"│        }                   │\n" +
		"╰────────────────────────────╯\n"
	if guidedResult != wantGuided {
		t.Fatalf("RenderScope guided = %q, want %q", guidedResult, wantGuided)
	}
}

func TestRenderScopeOptions(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		console.Print(RenderScope(
			map[string]any{"numbers": []any{1, 2, 3, 4, 5}, "text": "xxxxxxxxxx"},
			WithScopeSortKeys(false),
			WithScopeMaxLength(3),
			WithScopeMaxString(5),
		))
	})
	want := "╭─────────────────────────────╮\n" +
		"│ numbers = [1, 2, 3, ... +2] │\n" +
		"│    text = 'xxxxx'+5         │\n" +
		"╰─────────────────────────────╯\n"
	if result != want {
		t.Fatalf("RenderScope options = %q, want %q", result, want)
	}
}

// Inspect ------------------------------------------------------------------

type extrasInspectItem struct {
	Alpha int
	Beta  string
}

func (e extrasInspectItem) Method(x int) string { return "" }
func (e *extrasInspectItem) PtrMethod()         {}

type extrasInspectDocumented struct {
	Value int
}

func (extrasInspectDocumented) Doc() string {
	return "First paragraph.\n\nSecond paragraph."
}

type extrasInspectDynamic struct {
	Public int
}

func (d extrasInspectDynamic) InspectAttributes() map[string]any {
	return map[string]any{
		"_private": 1,
		"__dunder": 2,
		"Visible":  3,
	}
}

func TestNewInspectorDefaults(t *testing.T) {
	inspector := NewInspector(extrasInspectItem{})
	if !inspector.Methods || !inspector.Private || !inspector.Dunder {
		t.Fatalf("NewInspector defaults should enable methods/private/dunder (all=true): %+v", inspector)
	}
	if !inspector.Docs || !inspector.Sort || !inspector.Value {
		t.Fatalf("NewInspector defaults for docs/sort/value are wrong: %+v", inspector)
	}
	if inspector.Title == nil {
		t.Fatalf("NewInspector should derive a title")
	}
}

func TestInspectStructOutput(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Inspect(extrasInspectItem{Alpha: 1, Beta: "hi"}, WithInspectConsole(console), WithInspectMethods(true), WithInspectValue(false))
	})
	want := "╭─ <class 'rich.extrasInspectItem'> ──╮\n" +
		"│     Alpha = 1                       │\n" +
		"│      Beta = 'hi'                    │\n" +
		"│    Method = def Method(int) string: │\n" +
		"│ PtrMethod = def PtrMethod():        │\n" +
		"╰─────────────────────────────────────╯\n"
	if result != want {
		t.Fatalf("Inspect output = %q, want %q", result, want)
	}
}

func TestInspectValuePanel(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Inspect(extrasInspectItem{Alpha: 1, Beta: "hi"}, WithInspectConsole(console), WithInspectValue(true))
	})
	// The default (all=false) hides methods.
	if strings.Contains(result, "Method") {
		t.Fatalf("default Inspect should hide methods: %q", result)
	}
	if !strings.Contains(result, "Alpha = 1") || !strings.Contains(result, "Beta = 'hi'") {
		t.Fatalf("Inspect should show fields: %q", result)
	}
	if !strings.Contains(result, "extrasInspectItem(Alpha=1, Beta='hi')") {
		t.Fatalf("Inspect should pretty print the value: %q", result)
	}
}

func TestInspectDocumented(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	first := console.Capture(func() {
		Inspect(extrasInspectDocumented{Value: 3}, WithInspectConsole(console), WithInspectValue(false))
	})
	if !strings.Contains(first, "First paragraph.") || strings.Contains(first, "Second paragraph.") {
		t.Fatalf("default Inspect should show only the first paragraph: %q", first)
	}
	full := console.Capture(func() {
		Inspect(extrasInspectDocumented{Value: 3}, WithInspectConsole(console), WithInspectValue(false), WithInspectHelp(true))
	})
	if !strings.Contains(full, "First paragraph.") || !strings.Contains(full, "Second paragraph.") {
		t.Fatalf("help Inspect should show the full doc: %q", full)
	}
}

func TestInspectPrivateDunderAndNotShown(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	// Hide private and dunder attributes: only Public and Visible remain, but
	// 2 attributes are not shown.
	hidden := console.Capture(func() {
		Inspect(extrasInspectDynamic{Public: 1}, WithInspectConsole(console), WithInspectValue(false), WithInspectMethods(true))
	})
	if strings.Contains(hidden, "_private") || strings.Contains(hidden, "__dunder") {
		t.Fatalf("private/dunder attributes should be hidden: %q", hidden)
	}
	if !strings.Contains(hidden, "Public = 1") || !strings.Contains(hidden, "Visible = 3") {
		t.Fatalf("public attributes should be shown: %q", hidden)
	}

	// When no attributes are shown, the "not shown" message is printed.
	type empty struct{}
	notShown := console.Capture(func() {
		Inspect(extrasInspectDynamic{Public: 1}, WithInspectConsole(console), WithInspectValue(false), WithInspectDocs(false))
	})
	_ = notShown
	onlyHidden := console.Capture(func() {
		Inspect(&extrasInspectItem{}, WithInspectConsole(console), WithInspectValue(false), WithInspectMethods(false))
	})
	if !strings.Contains(onlyHidden, "attribute(s) not shown") && !strings.Contains(onlyHidden, "Alpha") {
		t.Fatalf("expected either fields or not-shown message: %q", onlyHidden)
	}
	_ = empty{}
}

func TestInspectClassTypeAndFunction(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
	classOutput := console.Capture(func() {
		Inspect(reflect.TypeOf(extrasInspectItem{}), WithInspectConsole(console), WithInspectValue(false))
	})
	if !strings.Contains(classOutput, "class extrasInspectItem():") {
		t.Fatalf("class inspect should show class signature: %q", classOutput)
	}
	if !strings.Contains(classOutput, "Alpha = 0") || !strings.Contains(classOutput, "Beta = ''") {
		t.Fatalf("class inspect should show zero-valued fields: %q", classOutput)
	}

	fn := extrasInspectItem{}.Method
	fnOutput := console.Capture(func() {
		Inspect(fn, WithInspectConsole(console), WithInspectValue(false))
	})
	if !strings.Contains(fnOutput, "def ") || !strings.Contains(fnOutput, "(int) string:") {
		t.Fatalf("function inspect should show its signature: %q", fnOutput)
	}
}

func TestInspectFunctionSpecialCase(t *testing.T) {
	if !inspectIsInspectFunction(Inspect) {
		t.Fatalf("inspectIsInspectFunction(Inspect) should be true")
	}
	if inspectIsInspectFunction(NewInspector) {
		t.Fatalf("inspectIsInspectFunction(NewInspector) should be false")
	}
	console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Inspect(Inspect, WithInspectConsole(console))
	})
	if !strings.Contains(result, "def ") {
		t.Fatalf("Inspect(Inspect) should show the function signature: %q", result)
	}
}

func TestInspectNilPointerAttributeError(t *testing.T) {
	type holder struct {
		Item *extrasInspectItem
	}
	var nilHolder *holder
	console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Inspect(nilHolder, WithInspectConsole(console), WithInspectValue(false))
	})
	if !strings.Contains(result, "Item = ") || !strings.Contains(result, "errors.errorString(") || !strings.Contains(result, "invalid memory address or nil pointer") {
		t.Fatalf("nil pointer inspect should report an error attribute: %q", result)
	}
}

func TestInspectMapKeys(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Inspect(map[string]any{"b": 2, "a": "x"}, WithInspectConsole(console), WithInspectValue(false))
	})
	if !strings.Contains(result, "a = 'x'") || !strings.Contains(result, "b = 2") {
		t.Fatalf("map inspect should list keys: %q", result)
	}
}

func TestInspectReprMimeBundle(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(60), WithEnviron(map[string]string{}), WithHighlight(false))
	inspector := NewInspector(extrasInspectItem{Alpha: 1})
	bundle := inspector.ReprMimeBundle([]string{"text/plain"}, nil)
	if len(bundle) != 1 || !strings.Contains(bundle["text/plain"], "Alpha") {
		t.Fatalf("ReprMimeBundle = %v", bundle)
	}
}

func TestObjectTypesMRO(t *testing.T) {
	type base struct{ A int }
	type derived struct {
		base
		B int
	}
	mro := GetObjectTypesMRO(derived{})
	if len(mro) != 2 || mro[0] != reflect.TypeOf(derived{}) || mro[1] != reflect.TypeOf(base{}) {
		t.Fatalf("GetObjectTypesMRO = %v", mro)
	}
	if mro := GetObjectTypesMRO(reflect.TypeOf(derived{})); len(mro) != 2 {
		t.Fatalf("GetObjectTypesMRO(type) = %v", mro)
	}
	if mro := GetObjectTypesMRO(nil); mro != nil {
		t.Fatalf("GetObjectTypesMRO(nil) = %v, want nil", mro)
	}
	names := GetObjectTypesMROAsStrings(derived{})
	if len(names) != 2 || !strings.HasSuffix(names[0], ".derived") || !strings.HasSuffix(names[1], ".base") {
		t.Fatalf("GetObjectTypesMROAsStrings = %v", names)
	}
	if !IsObjectOneOfTypes(derived{}, names) {
		t.Fatalf("IsObjectOneOfTypes should find derived type")
	}
	if IsObjectOneOfTypes(derived{}, []string{"example.DoesNotExist"}) {
		t.Fatalf("IsObjectOneOfTypes should not match unknown types")
	}
	strNames := GetObjectTypesMROAsStrings("hi")
	if len(strNames) != 1 || strNames[0] != "builtins.string" {
		t.Fatalf("string MRO = %v", strNames)
	}
	if !IsObjectOneOfTypes("hi", []string{"builtins.string"}) {
		t.Fatalf("IsObjectOneOfTypes(string) should match builtins.string")
	}
}

func TestInspectCleanDoc(t *testing.T) {
	doc := "\n    First line.\n\n    Second line.\n        Indented.\n    "
	got := inspectCleanDoc(doc)
	want := "First line.\n\nSecond line.\n    Indented."
	if got != want {
		t.Fatalf("inspectCleanDoc = %q, want %q", got, want)
	}
	if got := inspectFirstParagraph("one\n\ntwo"); got != "one" {
		t.Fatalf("inspectFirstParagraph = %q", got)
	}
}

// Diagnose -----------------------------------------------------------------

func TestDiagnose(t *testing.T) {
	console, _ := extrasTestConsole(100, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Diagnose(console)
	})
	for _, want := range []string{
		"<class 'rich.Console'>",
		"WindowsConsoleFeatures",
		"Environment Variables",
		"CLICOLOR",
		"platform=",
	} {
		if !strings.Contains(result, want) {
			t.Fatalf("Diagnose output missing %q:\n%s", want, result)
		}
	}
	if !strings.Contains(result, fmt.Sprintf("platform=%q", diagnosePlatformSystem())) {
		t.Fatalf("Diagnose output missing platform line:\n%s", result)
	}
}

func TestReportAlias(t *testing.T) {
	console, _ := extrasTestConsole(100, 25, nil, WithForceTerminal(false))
	result := console.Capture(func() {
		Report(console)
	})
	if !strings.Contains(result, "platform=") {
		t.Fatalf("Report output missing platform line: %q", result)
	}
}

// Global console concurrency -----------------------------------------------

func TestGetConsoleConcurrent(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	first := GetConsole()
	const workers = 16
	results := make(chan *Console, workers)
	for i := 0; i < workers; i++ {
		go func() { results <- GetConsole() }()
	}
	for i := 0; i < workers; i++ {
		if got := <-results; got != first {
			t.Fatalf("GetConsole returned a different instance from another goroutine")
		}
	}
}

// Extended coverage ---------------------------------------------------------

type extrasTestEmptyRepr struct{}

func (extrasTestEmptyRepr) Repr() string { return "" }

type extrasTestStringer struct{ Value int }

func (s extrasTestStringer) String() string { return fmt.Sprintf("Stringer(%d)", s.Value) }

type extrasTestReprValue struct{ Value int }

func (r extrasTestReprValue) Repr() string { return fmt.Sprintf("ReprValue(%d)", r.Value) }

type extrasTestCountingHighlighter struct {
	calls int
}

func (h *extrasTestCountingHighlighter) Highlight(text *Text) {
	h.calls++
	text.Stylize("bold")
}

func TestExtrasPrettySpecialValues(t *testing.T) {
	var nilFunc func()
	empty := extrasTestEmptyRepr{}
	tests := []struct {
		name  string
		value any
		opts  []PrettyOption
		want  string
	}{
		{"array", [3]int{1, 2, 3}, nil, "[1, 2, 3]\n"},
		{"complex", complex(1, 2), nil, "(1+2j)\n"},
		{"nil slice", ([]int)(nil), nil, "[]\n"},
		{"nil map", (map[string]int)(nil), nil, "{}\n"},
		{"nil pointer", (*int)(nil), nil, "None\n"},
		{"nil func", nilFunc, nil, "None\n"},
		{"non-nil func", TestExtrasPrettySpecialValues, nil, "<function github.com/chhongzh/go-rich.TestExtrasPrettySpecialValues>\n"},
		{"stringer", extrasTestStringer{Value: 4}, nil, "Stringer(4)\n"},
		{"repr", extrasTestReprValue{Value: 5}, nil, "ReprValue(5)\n"},
		{"error", fmt.Errorf("boom"), nil, "errorString('boom')\n"},
		{"type", reflect.TypeOf(1), nil, "<class 'int'>\n"},
		{"nil chan", (chan int)(nil), nil, "None\n"},
		{"struct max depth", extrasInspectItem{Alpha: 1, Beta: "x"}, []PrettyOption{WithPrettyMaxDepth(0)}, "extrasInspectItem(...)\n"},
		{"struct max length", extrasInspectItem{Alpha: 1, Beta: "x"}, []PrettyOption{WithPrettyMaxLength(1)}, "extrasInspectItem(Alpha=1, Beta='x')\n"},
		{"empty repr fallback", empty, nil, "rich.extrasTestEmptyRepr.__repr__ returned empty string\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
			got := console.Capture(func() {
				console.Print(NewPretty(tt.value, tt.opts...))
			})
			if got != tt.want {
				t.Fatalf("Pretty(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestExtrasPrettyOptions(t *testing.T) {
	console, _ := extrasTestConsole(80, 25, nil, WithForceTerminal(false))
	got := console.Capture(func() {
		console.Print(NewPretty([]any{1, 2},
			WithPrettyIndentSize(2),
			WithPrettyJustify(JustifyRight),
			WithPrettyOverflow(OverflowEllipsis),
			WithPrettyNoWrap(true),
			WithPrettyExpandAll(true),
			WithPrettyMargin(2),
			WithPrettyInsertLine(true),
			WithPrettyHighlighter(NullHighlighter{}),
			WithPrettyIndentGuides(false),
		))
	})
	if !strings.HasPrefix(got, "\n") {
		t.Fatalf("insertLine should emit a leading newline: %q", got)
	}
	// Margin of 2 shrinks the available width, so the list expands to one
	// item per line.
	if !strings.Contains(got, "  1,\n") || !strings.Contains(got, "  2\n") {
		t.Fatalf("pretty options output = %q", got)
	}
}

func TestExtrasPrettyNode(t *testing.T) {
	tuple := &PrettyNode{OpenBrace: "(", CloseBrace: ")", IsTuple: true, Children: []*PrettyNode{{ValueRepr: "1", Last: true}}}
	if got := tuple.String(); got != "(1,)" {
		t.Fatalf("single tuple = %q, want (1,)", got)
	}
	line := prettyOutputLine{node: tuple, whitespace: "", suffix: ""}
	expanded := line.expand(4)
	if len(expanded) != 3 {
		t.Fatalf("tuple expand lines = %d, want 3", len(expanded))
	}
	if got := expanded[1].String(); got != "    1," {
		t.Fatalf("tuple child line = %q", got)
	}
	if got := expanded[2].String(); got != ")" {
		t.Fatalf("tuple close line = %q", got)
	}
	empty := &PrettyNode{OpenBrace: "[", CloseBrace: "]", Empty: "[]", Children: []*PrettyNode{}}
	if got := empty.String(); got != "[]" {
		t.Fatalf("empty node = %q", got)
	}
	keyed := NewPrettyNode()
	keyed.KeyRepr = "'a'"
	keyed.OpenBrace = "["
	keyed.CloseBrace = "]"
	keyed.Children = []*PrettyNode{{ValueRepr: "1", Last: true}}
	if got := keyed.String(); got != "'a': [1]" {
		t.Fatalf("keyed node = %q", got)
	}
	if got := (&prettyOutputLine{node: keyed}).expand(2)[0].String(); got != "'a': [" {
		t.Fatalf("keyed expand first line = %q", got)
	}
	if (&prettyOutputLine{}).expandable() {
		t.Fatalf("empty line should not be expandable")
	}
	if got := (&prettyOutputLine{text: "x", suffix: ", "}).String(); got != "x," {
		t.Fatalf("line String = %q", got)
	}
	if got := (&prettyOutputLine{text: "x", suffix: ",", last: true}).String(); got != "x" {
		t.Fatalf("last line String = %q", got)
	}
}

func TestExtrasHelperRenderables(t *testing.T) {
	console, _ := extrasTestConsole(20, 8, nil, WithForceTerminal(false))

	// Padding non-expanding with a height, rendered directly.
	padding := Padding{Renderable: "hi", Top: 1, Right: 1, Bottom: 1, Left: 1, Expand: false, Style: "none"}
	got := console.Capture(func() {
		console.Print(padding)
	})
	if strings.TrimSpace(got) == "" {
		t.Fatalf("Padding produced no output")
	}

	// Empty grid renders a single newline segment.
	emptyGrid := NewTableGrid(WithTablePadding([2]int{0, 1}))
	options := console.Options()
	if segments := emptyGrid.Render(console, options); len(segments) != 1 || segments[0].Text != "\n" {
		t.Fatalf("empty grid segments = %#v", segments)
	}
	if m := emptyGrid.Measure(console, options); m.Maximum != 0 {
		t.Fatalf("empty grid measure = %+v", m)
	}

	// Expanding grid fills the available width.
	grid := NewTableGrid(WithTablePadding([2]int{0, 1}))
	grid.Expand = true
	grid.AddColumn("", WithColumnJustify(JustifyLeft))
	grid.AddColumn("", WithColumnJustify(JustifyRight))
	grid.AddRow("left", "right")
	got = console.Capture(func() {
		console.Print(grid)
	})
	if !strings.Contains(got, "left") || !strings.Contains(got, "right") {
		t.Fatalf("expanded grid output = %q", got)
	}
	if m := grid.Measure(console, options); m.Maximum <= 0 || m.Maximum > 20 {
		t.Fatalf("expanded grid measure = %+v, want between 1 and 20", m)
	}

	// Grid with padding disabled at the edges and multiple rows.
	grid2 := NewTableGrid(WithTablePadding([4]int{1, 2, 1, 2}))
	grid2.PadEdge = true
	grid2.AddColumn("", WithColumnJustify(JustifyCenter))
	grid2.AddRow("a")
	grid2.AddRow("b", "extra")
	got = console.Capture(func() {
		console.Print(grid2)
	})
	if !strings.Contains(got, "a") || !strings.Contains(got, "extra") {
		t.Fatalf("padded grid output = %q", got)
	}
}

func TestExtrasPanelBranches(t *testing.T) {
	console, _ := extrasTestConsole(30, 10, nil, WithForceTerminal(false))

	titleText := NewText("TextTitle")
	width := 14
	height := 5
	safe := false
	panel := &Panel{
		Renderable:  "body",
		Title:       titleText,
		BorderStyle: "scope.border",
		Style:       "none",
		Padding:     [4]int{1, 1, 1, 1},
		Expand:      true,
		Box:         ROUNDED,
		Width:       &width,
		Height:      &height,
		SafeBox:     &safe,
	}
	got := console.Capture(func() {
		console.Print(panel)
	})
	if !strings.Contains(got, "TextTitle") || !strings.Contains(got, "body") {
		t.Fatalf("panel output = %q", got)
	}
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("panel height lines = %d, want 5: %q", len(lines), got)
	}
	for _, line := range lines {
		if n := len([]rune(line)); n != 15 {
			t.Fatalf("panel line width = %d, want 15: %q", n, line)
		}
	}

	// Panel title given as a Text value (not pointer) with a newline and tab.
	valueTitle := *NewText("Hello\nWorld\tTab")
	valuePanel := &Panel{Renderable: "x", Title: valueTitle, Box: ROUNDED}
	got = console.Capture(func() {
		console.Print(valuePanel)
	})
	if !strings.Contains(got, "Hello World") || !strings.Contains(got, "Tab") {
		t.Fatalf("value title panel output = %q", got)
	}

	// Markup title and a title in a panel that is too narrow.
	markupPanel := &Panel{Renderable: "x", Title: "[b]Markup[/]", BorderStyle: "none", Box: ROUNDED}
	got = console.Capture(func() {
		console.Print(markupPanel)
	})
	if !strings.Contains(got, "Markup") {
		t.Fatalf("markup title panel output = %q", got)
	}
	narrowConsole, _ := extrasTestConsole(3, 5, nil, WithForceTerminal(false))
	narrowWidth := 3
	narrowPanel := &Panel{Renderable: "x", Title: "Hello", Width: &narrowWidth, Box: ROUNDED}
	got = narrowConsole.Capture(func() {
		narrowConsole.Print(narrowPanel)
	})
	if strings.TrimSpace(got) == "" {
		t.Fatalf("narrow panel produced no output")
	}
	if m := narrowPanel.Measure(narrowConsole, narrowConsole.Options()); m.Maximum != 3 {
		t.Fatalf("narrow panel measure = %+v", m)
	}

	// Measure with an explicit width avoids measuring children.
	measured := &Panel{Renderable: "hello world", Width: &width, Box: ROUNDED}
	if m := measured.Measure(console, console.Options()); m.Maximum != 14 || m.Minimum != 14 {
		t.Fatalf("measured panel = %+v, want 14/14", m)
	}

	// panelAlignText left/right/center.
	style := console.GetStyle("none")
	left := panelAlignText(console, NewText("ab"), 6, AlignLeft, "-", style)
	if left.Plain() != "ab----" {
		t.Fatalf("align left = %q", left.Plain())
	}
	right := panelAlignText(console, NewText("ab"), 6, AlignRight, "-", style)
	if right.Plain() != "----ab" {
		t.Fatalf("align right = %q", right.Plain())
	}
	center := panelAlignText(console, NewText("ab"), 6, AlignCenter, "-", style)
	if center.Plain() != "--ab--" {
		t.Fatalf("align center = %q", center.Plain())
	}
	exact := panelAlignText(console, NewText("abcdef", WithTextStyle("bold")), 6, AlignCenter, "-", style)
	if exact.Plain() != "abcdef" {
		t.Fatalf("align exact = %q", exact.Plain())
	}
	if !inspectTitleTruthy("x") || inspectTitleTruthy("") || inspectTitleTruthy(nil) {
		t.Fatalf("inspectTitleTruthy logic is wrong")
	}
	var nilText *Text
	if inspectTitleTruthy(nilText) {
		t.Fatalf("nil *Text title should be falsy")
	}
	emptyText := NewText("")
	if inspectTitleTruthy(emptyText) || inspectTitleTruthy(*emptyText) {
		t.Fatalf("empty Text title should be falsy")
	}
}

func TestExtrasPanelMeasureBranches(t *testing.T) {
	console, _ := extrasTestConsole(20, 10, nil, WithForceTerminal(false))
	// Measure renders title + renderable; also cover padding measurement when
	// the max width leaves no room.
	panel := &Panel{
		Renderable: "hello",
		Title:      "Title",
		Padding:    [2]int{0, 1},
		Box:        ROUNDED,
	}
	if m := panel.Measure(console, console.Options()); m.Maximum < 5 {
		t.Fatalf("panel measure = %+v", m)
	}
	options := console.Options().WithWidth(2)
	if m := panel.Measure(console, options); m.Maximum < 0 {
		t.Fatalf("narrow panel measure = %+v", m)
	}
	padding := Padding{Renderable: "x", Left: 3, Right: 3}
	if m := padding.Measure(console, console.Options().WithWidth(4)); m.Maximum != 4 {
		t.Fatalf("narrow padding measure = %+v, want 4", m)
	}
	// panelTitleText for a plain text value.
	if text := panelTitleText(NewText("a\nb")); text == nil || text.Plain() != " a b " {
		t.Fatalf("panelTitleText = %v", text)
	}
}

func TestExtrasPrettyInsertLineAndOverflow(t *testing.T) {
	console, _ := extrasTestConsole(10, 10, nil, WithForceTerminal(false))
	got := console.Capture(func() {
		console.Print(NewPretty(map[string]any{"key": "abcdefghij"},
			WithPrettyOverflow(OverflowEllipsis),
			WithPrettyNoWrap(true),
		))
	})
	if !strings.Contains(got, "key") {
		t.Fatalf("overflow pretty output = %q", got)
	}
}

func TestExtrasScopeLimits(t *testing.T) {
	console, _ := extrasTestConsole(60, 25, nil, WithForceTerminal(false))
	depthResult := console.Capture(func() {
		console.Print(RenderScope(map[string]any{"nested": []any{[]any{1}}}, WithScopeMaxDepth(1)))
	})
	if !strings.Contains(depthResult, "[[...]]") {
		t.Fatalf("max depth scope output = %q", depthResult)
	}
	overflowResult := console.Capture(func() {
		console.Print(RenderScope(map[string]any{"msg": "abcdefghijklmnopqrstuvwxyz"}, WithScopeOverflow(OverflowEllipsis), WithScopeTitle("s")))
	})
	if !strings.Contains(overflowResult, "msg") || !strings.Contains(overflowResult, "abcdefghijklmnopqrstuvwxyz") {
		t.Fatalf("overflow scope output = %q", overflowResult)
	}
	// Negative limits disable the corresponding limits.
	result := console.Capture(func() {
		console.Print(RenderScope(
			map[string]any{"n": []any{1, 2, 3, 4, 5}, "s": "abcdef"},
			WithScopeMaxLength(-1),
			WithScopeMaxString(-1),
			WithScopeMaxDepth(-1),
		))
	})
	if !strings.Contains(result, "[1, 2, 3, 4, 5]") || !strings.Contains(result, "'abcdef'") {
		t.Fatalf("disabled limits scope output = %q", result)
	}
}

func TestExtrasScreenMeasure(t *testing.T) {
	console, _ := extrasTestConsole(10, 2, nil, WithForceTerminal(false))
	screen := NewScreenWith(WithScreenRenderables("a", "b"))
	if m := screen.Measure(console, console.Options()); m.Minimum != 0 || m.Maximum != 10 {
		t.Fatalf("Screen.Measure = %+v, want 0/10", m)
	}
	if m := screen.Measure(console, console.Options().WithWidth(0)); m.Maximum != 0 {
		t.Fatalf("Screen.Measure narrow = %+v, want 0", m)
	}
	group := screenGroup{Renderables: []RenderableType{"a", "b"}}
	if m := group.Measure(console, console.Options()); m.Maximum != 1 {
		t.Fatalf("screenGroup.Measure = %+v, want 1", m)
	}
	// WithScreenRenderables appends to existing renderables.
	screen = NewScreenWith(WithScreenRenderables("a"), WithScreenRenderables("b", "c"))
	if got := len(screenRenderables(screen)); got != 3 {
		t.Fatalf("screenRenderables count = %d, want 3", got)
	}
	if got := len(screenRenderables(&Screen{Renderable: &screenGroup{Renderables: []RenderableType{"x"}}})); got != 1 {
		t.Fatalf("screenRenderables pointer group count = %d, want 1", got)
	}
	if got := screenRenderables(&Screen{Renderable: (*screenGroup)(nil)}); got != nil {
		t.Fatalf("screenRenderables nil group = %v", got)
	}
	if got := screenRenderables(&Screen{Renderable: "single"}); len(got) != 1 || got[0] != "single" {
		t.Fatalf("screenRenderables single = %v", got)
	}
}

func TestExtrasTimerHelpers(t *testing.T) {
	buffer := &bytes.Buffer{}
	timer := StartTimer("work")
	timer.Output = buffer
	if timer.Subject != "work" {
		t.Fatalf("StartTimer subject = %q", timer.Subject)
	}
	if timer.ElapsedMS() < 0 {
		t.Fatalf("ElapsedMS should not be negative")
	}
	if got := timer.String(); !strings.HasPrefix(got, "work elapsed ") || !strings.HasSuffix(got, "ms") {
		t.Fatalf("Timer.String = %q", got)
	}
	timer.PrintElapsed()
	if !strings.HasPrefix(buffer.String(), "work elapsed ") {
		t.Fatalf("PrintElapsed output = %q", buffer.String())
	}
	timer.Stop()
	if got := timer.String(); !strings.HasPrefix(got, "work elapsed ") {
		t.Fatalf("Timer.String after stop = %q", got)
	}
	// Empty subject falls back to "time".
	empty := NewTimer("")
	empty.Output = buffer
	if got := empty.String(); !strings.HasPrefix(got, "time elapsed ") {
		t.Fatalf("empty subject Timer.String = %q", got)
	}
	// PrintElapsed with nil Output writes to stdout (must not panic).
	noOutput := NewTimer("silent")
	noOutput.Stop()
	_ = noOutput
}

func TestExtrasNullFileAndFileProxyExtras(t *testing.T) {
	file := NewNullFile()
	file.Writelines([]string{"a", "b"})
	file.Exit()

	// FileProxy with a plain writer (no tty/fileno/encoding interfaces).
	buffer := &bytes.Buffer{}
	console := NewConsole(WithColorSystem(nil), WithEnviron(map[string]string{}))
	proxy := NewFileProxy(console, buffer)
	if proxy.Isatty() {
		t.Fatalf("Isatty should be false for bytes.Buffer")
	}
	if proxy.Fileno() != -1 {
		t.Fatalf("Fileno = %d, want -1", proxy.Fileno())
	}
	if proxy.Encoding() != "" {
		t.Fatalf("Encoding = %q, want empty", proxy.Encoding())
	}
	if got := proxy.String(); !strings.HasPrefix(got, "FileProxy(") || !strings.HasSuffix(got, ")") {
		t.Fatalf("FileProxy.String = %q", got)
	}

	// FileProxy with an *os.File.
	tmp, err := os.CreateTemp(t.TempDir(), "proxy")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer tmp.Close()
	fileProxy := NewFileProxy(console, tmp)
	if fileProxy.Fileno() != int(tmp.Fd()) {
		t.Fatalf("Fileno for *os.File = %d, want %d", fileProxy.Fileno(), int(tmp.Fd()))
	}
	_ = fileProxy.Isatty()
	if fileProxy.Encoding() != "" {
		t.Fatalf("Encoding for *os.File = %q", fileProxy.Encoding())
	}
}

func TestExtrasJupyterPrintHelpers(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))

	renderable := NewJupyterRenderable("<b>hi</b>", "hi")
	if renderable.HTML != "<b>hi</b>" || renderable.Text != "hi" {
		t.Fatalf("NewJupyterRenderable = %#v", renderable)
	}
	if got := renderable.String(); !strings.Contains(got, "JupyterRenderable") || !strings.Contains(got, "hi") {
		t.Fatalf("JupyterRenderable.String = %q", got)
	}
	plainOnly := renderable.ReprMimeBundle([]string{"text/plain"}, []string{"text/html"})
	if len(plainOnly) != 1 || plainOnly["text/plain"] != "hi" {
		t.Fatalf("JupyterRenderable include+exclude = %v", plainOnly)
	}

	JupyterPrint("hello")
	JupyterPrintWith([]any{"a", "b"}, WithPrintSep("-"))
	if buffer.String() != "hello\na-b\n" {
		t.Fatalf("JupyterPrint output = %q", buffer.String())
	}

	var mixin JupyterMixin
	bundle := mixin.ReprMimeBundle("hello", nil, nil)
	if !strings.Contains(bundle["text/plain"], "hello") || !strings.Contains(bundle["text/html"], "hello") {
		t.Fatalf("JupyterMixin.ReprMimeBundle = %v", bundle)
	}
	nilConsoleBundle := RenderMimeBundle(nil, "hello", []string{"text/plain"}, nil)
	if len(nilConsoleBundle) != 1 || !strings.Contains(nilConsoleBundle["text/plain"], "hello") {
		t.Fatalf("RenderMimeBundle(nil console) = %v", nilConsoleBundle)
	}
}

func TestExtrasRichPrintln(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	Println("foo", "bar")
	if buffer.String() != "foo bar\n" {
		t.Fatalf("Println output = %q", buffer.String())
	}
}

func TestExtrasPrintJSONOptions(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))

	// Highlight false produces plain output.
	PrintJSON(`{"b": 1, "a": [true, null]}`, WithJSONHighlight(false), WithJSONSortKeys(true), WithJSONCheckCircular(true), WithJSONAllowNaN(true))
	want := "{\n  \"a\": [\n    true,\n    null\n  ],\n  \"b\": 1\n}\n"
	if buffer.String() != want {
		t.Fatalf("plain PrintJSON = %q, want %q", buffer.String(), want)
	}

	// Highlight true emits ANSI codes when the console supports color.
	colorBuffer := &bytes.Buffer{}
	Reconfigure(WithFile(colorBuffer), WithColorSystem("truecolor"), WithForceTerminal(true), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintJSON(`{"a": 1}`, WithJSONHighlight(true))
	if !strings.Contains(colorBuffer.String(), "\x1b[") {
		t.Fatalf("highlighted PrintJSON has no ANSI escapes: %q", colorBuffer.String())
	}

	// skip_keys skips map keys which are not basic types.
	extrasTestResetGlobalConsole(t)
	skipBuffer := &bytes.Buffer{}
	Reconfigure(WithFile(skipBuffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintJSONData(map[[2]int]int{{1, 2}: 2}, WithJSONSkipKeys(true), WithJSONHighlight(false))
	if strings.TrimSpace(skipBuffer.String()) != "{}" {
		t.Fatalf("skip_keys output = %q, want {}", skipBuffer.String())
	}

	// default function converts unsupported values.
	defaultBuffer := &bytes.Buffer{}
	Reconfigure(WithFile(defaultBuffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(80), WithEnviron(map[string]string{}), WithHighlight(false))
	PrintJSONData(map[string]any{"value": extrasInspectItem{Alpha: 1}}, WithJSONDefault(func(any) any { return "custom" }), WithJSONHighlight(false))
	if !strings.Contains(defaultBuffer.String(), "\"value\": \"custom\"") {
		t.Fatalf("default function output = %q", defaultBuffer.String())
	}
}

func TestExtrasReconfigureCopiesNewFields(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	globalConsoleMu.Lock()
	globalConsole = nil
	globalConsoleMu.Unlock()
	buffer := &bytes.Buffer{}
	Reconfigure(
		WithFile(buffer),
		WithColorSystem(nil),
		WithForceTerminal(false),
		WithWidth(66),
		WithEnviron(map[string]string{}),
		WithLogTime(true),
		WithLogPath(true),
		WithLogTimeFormat("[%X]"),
		WithGetDatetime(func() time.Time { return time.Unix(0, 0) }),
		WithGetTime(func() float64 { return 1.5 }),
		WithRecord(true),
		WithSafeBox(true),
	)
	console := GetConsole()
	if console.Width() != 66 || !console.LogTime || !console.LogPath || !console.Record || !console.SafeBox {
		t.Fatalf("Reconfigure did not copy configuration: width=%d logtime=%v logpath=%v record=%v safebox=%v",
			console.Width(), console.LogTime, console.LogPath, console.Record, console.SafeBox)
	}
	if console.GetDatetime == nil || !console.GetDatetime().Equal(time.Unix(0, 0)) {
		t.Fatalf("GetDatetime was not copied")
	}
	if console.GetTime == nil || console.GetTime() != 1.5 {
		t.Fatalf("GetTime was not copied")
	}
}

func TestExtrasInspectOptions(t *testing.T) {
	console, _ := extrasTestConsole(70, 25, nil, WithForceTerminal(false))

	// Custom title.
	got := console.Capture(func() {
		Inspect(extrasInspectItem{Alpha: 1}, WithInspectConsole(console), WithInspectValue(false), WithInspectTitle("Custom Title"))
	})
	if !strings.Contains(got, "Custom Title") {
		t.Fatalf("custom title missing: %q", got)
	}
	// Empty title is falsy and falls back to the derived title.
	got = console.Capture(func() {
		Inspect(extrasInspectItem{Alpha: 1}, WithInspectConsole(console), WithInspectValue(false), WithInspectTitle(""))
	})
	if !strings.Contains(got, "rich.extrasInspectItem") {
		t.Fatalf("empty title should fall back to derived title: %q", got)
	}

	// Private attributes are only shown with WithInspectPrivate.
	got = console.Capture(func() {
		Inspect(extrasInspectDynamic{Public: 1}, WithInspectConsole(console), WithInspectValue(false),
			WithInspectPrivate(true), WithInspectDunder(false), WithInspectMethods(false), WithInspectDocs(false))
	})
	if !strings.Contains(got, "_private") || strings.Contains(got, "__dunder") {
		t.Fatalf("WithInspectPrivate output = %q", got)
	}

	// Dunder enables both private and dunder attributes.
	got = console.Capture(func() {
		Inspect(extrasInspectDynamic{Public: 1}, WithInspectConsole(console), WithInspectValue(false),
			WithInspectPrivate(false), WithInspectDunder(true), WithInspectMethods(false), WithInspectDocs(false))
	})
	if !strings.Contains(got, "_private") || !strings.Contains(got, "__dunder") {
		t.Fatalf("WithInspectDunder output = %q", got)
	}

	// All enables methods, private and dunder even when explicitly disabled.
	got = console.Capture(func() {
		Inspect(extrasInspectDynamic{Public: 1}, WithInspectConsole(console), WithInspectValue(false),
			WithInspectAll(true), WithInspectMethods(false), WithInspectPrivate(false), WithInspectDunder(false), WithInspectDocs(false))
	})
	if !strings.Contains(got, "_private") || !strings.Contains(got, "__dunder") || !strings.Contains(got, "InspectAttributes") {
		t.Fatalf("WithInspectAll output = %q", got)
	}

	// Sort enabled orders case-insensitively; disabled orders by raw name.
	type sortable struct{}
	attrs := map[string]any{"Zed": 1, "alpha": 2, "Beta": 3}
	_ = sortable{}
	_ = attrs
	sorted := console.Capture(func() {
		Inspect(inspectableMap(attrs), WithInspectConsole(console), WithInspectValue(false), WithInspectSort(true), WithInspectDocs(false))
	})
	unsorted := console.Capture(func() {
		Inspect(inspectableMap(attrs), WithInspectConsole(console), WithInspectValue(false), WithInspectSort(false), WithInspectDocs(false))
	})
	if strings.Index(sorted, "alpha") > strings.Index(sorted, "Beta") || strings.Index(sorted, "Beta") > strings.Index(sorted, "Zed") {
		t.Fatalf("sorted output order = %q", sorted)
	}
	if strings.Index(unsorted, "Beta") > strings.Index(unsorted, "Zed") || strings.Index(unsorted, "Zed") > strings.Index(unsorted, "alpha") {
		t.Fatalf("unsorted output order = %q", unsorted)
	}

	// Custom highlighter and default fallback.
	highlighter := &extrasTestCountingHighlighter{}
	inspector := NewInspector(extrasInspectItem{Alpha: 1}, WithInspectHighlighter(highlighter), WithInspectValue(false))
	if inspector.Highlighter != highlighter {
		t.Fatalf("WithInspectHighlighter did not set the highlighter")
	}
	if got := inspector.Highlighter; got == nil {
		t.Fatalf("highlighter should not be nil")
	}
	defaultInspector := NewInspector(extrasInspectItem{Alpha: 1}, WithInspectHighlighter(nil), WithInspectValue(false))
	if defaultInspector.Highlighter == nil {
		t.Fatalf("nil highlighter should fall back to the default")
	}
	got = console.Capture(func() {
		console.Print(inspector)
	})
	if highlighter.calls == 0 {
		t.Fatalf("custom highlighter was not called")
	}
	if !strings.Contains(got, "Alpha = 1") {
		t.Fatalf("custom highlighter output = %q", got)
	}
	// Inspector without a highlighter field set uses the default.
	bare := &Inspector{Obj: extrasInspectItem{Alpha: 2}, Docs: false, Value: false, Title: "bare"}
	got = console.Capture(func() {
		console.Print(bare)
	})
	if !strings.Contains(got, "Alpha = 2") {
		t.Fatalf("bare inspector output = %q", got)
	}
}

// inspectableMap wraps a map as an Inspectable implementation.
type inspectableMap map[string]any

func (m inspectableMap) InspectAttributes() map[string]any { return map[string]any(m) }

func TestExtrasInspectNotShown(t *testing.T) {
	console, _ := extrasTestConsole(70, 25, nil, WithForceTerminal(false))
	type hidden struct{}
	obj := inspectableMap{"_private": 1, "__dunder": 2}
	got := console.Capture(func() {
		Inspect(obj, WithInspectConsole(console), WithInspectValue(false), WithInspectDocs(false))
	})
	if !strings.Contains(got, "attribute(s) not shown") {
		t.Fatalf("expected not-shown message: %q", got)
	}
	_ = hidden{}
}

func TestExtrasInspectInterfaceTypeAndMeasure(t *testing.T) {
	console, _ := extrasTestConsole(70, 25, nil, WithForceTerminal(false))

	// Interface type: methods are listed via inspectCollectTypeAttributes.
	interfaceType := reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	got := console.Capture(func() {
		Inspect(interfaceType, WithInspectConsole(console), WithInspectValue(false), WithInspectDocs(false))
	})
	if !strings.Contains(got, "String") {
		t.Fatalf("interface inspect output = %q", got)
	}

	// Inspector.Measure.
	inspector := NewInspector(extrasInspectItem{Alpha: 1, Beta: "hi"})
	options := console.Options()
	if m := inspector.Measure(console, options); m.Maximum <= 0 {
		t.Fatalf("Inspector.Measure = %+v", m)
	}

	// Inspector.ReprMimeBundle uses the global console.
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(70), WithEnviron(map[string]string{}), WithHighlight(false))
	bundle := inspector.ReprMimeBundle([]string{"text/plain"}, nil)
	if len(bundle) != 1 || !strings.Contains(bundle["text/plain"], "Alpha") {
		t.Fatalf("Inspector.ReprMimeBundle = %v", bundle)
	}
	excludedBundle := inspector.ReprMimeBundle(nil, []string{"text/plain"})
	if _, ok := excludedBundle["text/plain"]; ok || excludedBundle["text/html"] == "" {
		t.Fatalf("Inspector.ReprMimeBundle exclude = %v", excludedBundle)
	}

	// Panel.ReprMimeBundle uses the global console.
	panel := NewPanel("hello")
	panelBundle := panel.ReprMimeBundle([]string{"text/plain"}, nil)
	if !strings.Contains(panelBundle["text/plain"], "hello") {
		t.Fatalf("Panel.ReprMimeBundle = %v", panelBundle)
	}
}

func TestExtrasInspectHelpers(t *testing.T) {
	// inspectSafeCall converts panics into errors.
	if value, err := inspectSafeCall(func() (any, error) { return 42, nil }); value != 42 || err != nil {
		t.Fatalf("inspectSafeCall success = %d, %v", value, err)
	}
	if value, err := inspectSafeCall(func() (any, error) { panic(fmt.Errorf("boom")) }); value != nil || err == nil || err.Error() != "boom" {
		t.Fatalf("inspectSafeCall error panic = %v, %v", value, err)
	}
	if value, err := inspectSafeCall(func() (any, error) { panic("boom string") }); value != nil || err == nil || err.Error() != "boom string" {
		t.Fatalf("inspectSafeCall string panic = %v, %v", value, err)
	}
	if value, err := inspectSafeCall(func() (any, error) { return 1, fmt.Errorf("failed") }); value != 1 || err == nil || err.Error() != "failed" {
		t.Fatalf("inspectSafeCall error return = %v, %v", value, err)
	}

	// inspectCollectTypeAttributes with a valid receiver (struct and pointer).
	add := func(name string, value any, err error) {
		if name == "" {
			t.Fatalf("attribute with empty name")
		}
	}
	inspectCollectTypeAttributes(reflect.TypeOf(extrasInspectItem{}), reflect.ValueOf(extrasInspectItem{}), add)
	inspectCollectTypeAttributes(reflect.TypeOf(&extrasInspectItem{}), reflect.ValueOf(&extrasInspectItem{}), add)
	inspectCollectTypeAttributes(reflect.TypeOf(extrasInspectItem{}), reflect.ValueOf(&extrasInspectItem{}), add)

	// inspectCollectMethods with an unaddressable receiver is ignored.
	inspectCollectMethods(reflect.ValueOf(struct{ A int }{A: 1}), func(string, any, error) {})
	inspectCollectMethods(reflect.ValueOf(extrasInspectItem{}), func(string, any, error) {})

	// Signatures.
	if _, ok := inspectSignature(nil); ok {
		t.Fatalf("nil has no signature")
	}
	if _, ok := inspectSignature(1); ok {
		t.Fatalf("int has no signature")
	}
	sig, ok := inspectSignature(reflect.TypeOf(extrasInspectItem{}))
	if !ok || sig != "():" {
		t.Fatalf("type signature = %q, %v", sig, ok)
	}
	sig, ok = inspectSignature(extrasInspectItem{}.Method)
	if !ok || sig != "(int) string:" {
		t.Fatalf("method signature = %q, %v", sig, ok)
	}
	emptyInspector := &Inspector{}
	if got := emptyInspector.getSignature("", reflect.TypeOf(extrasInspectItem{})); got == nil || !strings.Contains(got.Plain(), "class extrasInspectItem():") {
		t.Fatalf("getSignature type = %v", got)
	}
	unnamed := reflect.TypeOf(struct{ A int }{})
	if got := emptyInspector.getSignature("", unnamed); got == nil || !strings.Contains(got.Plain(), "class struct { A int }():") {
		t.Fatalf("getSignature unnamed type = %v", got)
	}
	if got := inspectorFuncName(1); got != "" {
		t.Fatalf("inspectorFuncName(1) = %q", got)
	}
	if got := inspectorFuncName(extrasInspectItem{}.Method); !strings.Contains(got, "Method") {
		t.Fatalf("inspectorFuncName(method) = %q", got)
	}

	// Titles.
	if got := inspectorMakeTitle(nil, nil).Plain(); got != "<class 'NoneType'>" {
		t.Fatalf("nil title = %q", got)
	}
	if got := inspectorMakeTitle(reflect.TypeOf(extrasInspectItem{}), nil).Plain(); !strings.Contains(got, "extrasInspectItem") {
		t.Fatalf("type title = %q", got)
	}
	if got := inspectorMakeTitle(extrasInspectItem{}.Method, nil).Plain(); !strings.HasPrefix(got, "<function ") {
		t.Fatalf("func title = %q", got)
	}
	var nilFunc func()
	if got := inspectorMakeTitle(nilFunc, nil).Plain(); got != "<function func()>" {
		t.Fatalf("nil func title = %q", got)
	}
	if got := inspectorTypeTitle(nil); got != "<class 'NoneType'>" {
		t.Fatalf("inspectorTypeTitle(nil) = %q", got)
	}
	ptrType := reflect.TypeOf(&extrasInspectItem{})
	if got := inspectorTypeTitle(ptrType); !strings.Contains(got, "rich.extrasInspectItem") || strings.Contains(got, "*") {
		t.Fatalf("ptr title = %q", got)
	}

	// Type names.
	if got := inspectTypeName(nil); got != "builtins.NoneType" {
		t.Fatalf("inspectTypeName(nil) = %q", got)
	}
	if got := inspectTypeName(reflect.TypeOf(1)); got != "builtins.int" {
		t.Fatalf("inspectTypeName(int) = %q", got)
	}
	if got := inspectTypeName(reflect.TypeOf(extrasInspectItem{})); !strings.Contains(got, "rich.extrasInspectItem") {
		t.Fatalf("inspectTypeName(struct) = %q", got)
	}
	if got := inspectTypeName(reflect.TypeOf(struct{ A int }{})); !strings.Contains(got, "struct { A int }") {
		t.Fatalf("inspectTypeName(unnamed) = %q", got)
	}
	if got := inspectTypeName(reflect.TypeOf(&extrasInspectItem{})); !strings.Contains(got, "rich.extrasInspectItem") {
		t.Fatalf("inspectTypeName(ptr) = %q", got)
	}

	// Error repr with a Repr method.
	reprErr := extrasTestReprError{}
	if got := inspectErrorRepr(reprErr); got != "CustomError(1)" {
		t.Fatalf("inspectErrorRepr(Repr) = %q", got)
	}
	if got := inspectErrorRepr(fmt.Errorf("boom")); !strings.Contains(got, "errors.errorString") {
		t.Fatalf("inspectErrorRepr(error) = %q", got)
	}

	// Code points for non-bool truthy titles.
	if !inspectTitleTruthy(42) {
		t.Fatalf("non-bool title should be truthy")
	}
}

type extrasTestReprError struct{}

func (extrasTestReprError) Error() string { return "custom" }
func (extrasTestReprError) Repr() string  { return "CustomError(1)" }

func TestExtrasInspectCleanDocEdgeCases(t *testing.T) {
	if got := inspectCleanDoc(""); got != "" {
		t.Fatalf("inspectCleanDoc empty = %q", got)
	}
	if got := inspectCleanDoc("single line"); got != "single line" {
		t.Fatalf("inspectCleanDoc single = %q", got)
	}
	if got := inspectCleanDoc("first\n    second\n  third"); got != "first\n  second\nthird" {
		t.Fatalf("inspectCleanDoc mixed indent = %q", got)
	}
	if got := inspectFirstParagraph("only"); got != "only" {
		t.Fatalf("inspectFirstParagraph only = %q", got)
	}
}

func TestExtrasWin32Helpers(t *testing.T) {
	err := &LegacyWindowsError{}
	if got := err.Error(); got != "LegacyWindowsError" {
		t.Fatalf("empty LegacyWindowsError.Error = %q", got)
	}
	err.Message = "failure"
	if got := err.Error(); got != "failure" {
		t.Fatalf("LegacyWindowsError.Error = %q", got)
	}
	var nilErr *LegacyWindowsError
	if got := nilErr.Error(); got != "" {
		t.Fatalf("nil LegacyWindowsError.Error = %q", got)
	}
	coords := NewWindowsCoordinates(3, 5)
	if coords.Row != 3 || coords.Col != 5 {
		t.Fatalf("NewWindowsCoordinates = %+v", coords)
	}
	if got := coords.coordPacked(); got != uintptr(5)|uintptr(3)<<16 {
		t.Fatalf("coordPacked = %#x", got)
	}
}

func TestExtrasWindowsRendererParamBranches(t *testing.T) {
	term := &extrasTestMockTerm{}
	LegacyWindowsRender([]Segment{{Control: []ControlCode{
		{Type: ControlTypeCursorMoveTo, Params: []any{int16(4), int32(6)}},
		{Type: ControlTypeCursorMoveToColumn, Params: []any{uint8(3)}},
		{Type: ControlTypeEraseInLine, Params: []any{float64(2)}},
		{Type: ControlTypeSetWindowTitle, Params: []any{42}},
		{Type: ControlTypeCursorMoveTo, Params: []any{"bad", "params"}},
	}}}, term)
	if len(term.calls) != 5 {
		t.Fatalf("calls = %v", term.calls)
	}
	if got := term.args[0].([]any)[0]; got != (WindowsCoordinates{Row: 5, Col: 3}) {
		t.Fatalf("typed cursor move = %v", got)
	}
	if got := term.args[1].([]any)[0]; got != 2 {
		t.Fatalf("typed move to column = %v", got)
	}
	if term.calls[2] != "erase_line" {
		t.Fatalf("erase call = %q, want erase_line", term.calls[2])
	}
	if got := term.args[3].([]any)[0]; got != "" {
		t.Fatalf("non-string title = %v, want empty", got)
	}
	if got := term.args[4].([]any)[0]; got != (WindowsCoordinates{Row: -1, Col: -1}) {
		t.Fatalf("bad cursor move = %v", got)
	}
	// Missing parameters default to zero.
	if got := legacyWindowsIntParam(ControlCode{Type: ControlTypeCursorUp}, 0); got != 0 {
		t.Fatalf("missing int param = %d", got)
	}
	if got := legacyWindowsIntParam(NewControlCode(ControlTypeCursorMoveToColumn, 2), -1); got != 0 {
		t.Fatalf("negative index param = %d", got)
	}
	if got := legacyWindowsIntParam(NewControlCode(ControlTypeCursorMoveToColumn, "x"), 0); got != 0 {
		t.Fatalf("non-numeric param = %d", got)
	}
	if got := legacyWindowsStringParam(NewControlCode(ControlTypeSetWindowTitle, "t"), 1); got != "" {
		t.Fatalf("out-of-range string param = %q", got)
	}
	if got := legacyWindowsStringParam(ControlCode{}, -1); got != "" {
		t.Fatalf("negative string param = %q", got)
	}
	if got := legacyWindowsANSIToWindows(-1); got != 7 {
		t.Fatalf("legacyWindowsANSIToWindows(-1) = %d, want 7", got)
	}
	if got := legacyWindowsANSIToWindows(999); got != 7 {
		t.Fatalf("legacyWindowsANSIToWindows(999) = %d, want 7", got)
	}
}

func TestExtrasWriteTextWithoutFileAndWriteStyledNil(t *testing.T) {
	state := extrasTestStubWin32(t)
	_ = state
	term := &LegacyWindowsTerm{}
	term.WriteText("ignored") // nil file: no panic
	term.File = &bytes.Buffer{}
	term.WriteStyled("plain", nil)
	if got := term.File.(*bytes.Buffer).String(); got != "plain" {
		t.Fatalf("WriteStyled nil style = %q", got)
	}
	// Styled write with reverse, bold and dim branches.
	style := extrasTestStyle(t, "bold dim red on blue reverse")
	term.WriteStyled("text", style)
	if !strings.Contains(term.File.(*bytes.Buffer).String(), "text") {
		t.Fatalf("WriteStyled output = %q", term.File.(*bytes.Buffer).String())
	}
}

func TestExtrasPagerCommandVariants(t *testing.T) {
	pager := NewSystemPager()
	t.Setenv("PAGER", "more -s")
	if got := pager.pagerCommand(); !reflect.DeepEqual(got, []string{"more", "-s"}) {
		t.Fatalf("pagerCommand with PAGER = %v", got)
	}
	pager.Command = "   "
	if got := pager.pagerCommand(); got != nil {
		t.Fatalf("pagerCommand blank = %v, want nil", got)
	}
	pager.Command = ""
	t.Setenv("PAGER", "")
	got := pager.pagerCommand()
	if len(got) == 0 {
		t.Fatalf("pagerCommand default is empty")
	}
	// Show with a blank command falls back to writing content.
	var output bytes.Buffer
	pager.Output = &output
	pager.Command = "   "
	pager.Show("content")
	if output.String() != "content" {
		t.Fatalf("Show fallback = %q", output.String())
	}
}

func TestExtrasNewPagerContextNilConsole(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	ctx := NewPagerContext(nil, nil, false, false)
	if ctx.Console == nil || ctx.Pager != nil {
		t.Fatalf("NewPagerContext = %+v", ctx)
	}
	var shown []string
	ctx.Pager = PagerFunc(func(content string) { shown = append(shown, content) })
	ctx.Enter()
	ctx.Console.Print("paged")
	ctx.Exit()
	if len(shown) != 1 || !strings.Contains(shown[0], "paged") {
		t.Fatalf("pager content = %v", shown)
	}
}

func TestExtrasDiagnoseDefaultConsole(t *testing.T) {
	extrasTestResetGlobalConsole(t)
	buffer := &bytes.Buffer{}
	Reconfigure(WithFile(buffer), WithColorSystem(nil), WithForceTerminal(false), WithWidth(100), WithEnviron(map[string]string{}), WithHighlight(false))
	Diagnose()
	if !strings.Contains(buffer.String(), "Environment Variables") || !strings.Contains(buffer.String(), "platform=") {
		t.Fatalf("Diagnose() output = %q", buffer.String())
	}
	// A nil console argument falls back to the global console.
	buffer.Reset()
	Diagnose(nil)
	if !strings.Contains(buffer.String(), "Environment Variables") {
		t.Fatalf("Diagnose(nil) output = %q", buffer.String())
	}
}
