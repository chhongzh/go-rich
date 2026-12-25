package richtest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/panel"
	promptpkg "github.com/chhongzh/go-rich/prompt"
	spinnerpkg "github.com/chhongzh/go-rich/spinner"
	"github.com/chhongzh/go-rich/style"
	syntaxpkg "github.com/chhongzh/go-rich/syntax"
	"github.com/chhongzh/go-rich/traceback"
)

// uiTestConsole returns a console writing to a buffer with no colour system,
// matching Python's Console(file=StringIO()).
func uiTestConsole(opts ...consolepkg.ConsoleOption) (*consolepkg.Console, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	base := make([]consolepkg.ConsoleOption, 0, 4+len(opts))
	base = append(base,
		consolepkg.WithFile(buffer),
		consolepkg.WithColorSystem(nil),
		consolepkg.WithEnviron(map[string]string{}),
		consolepkg.WithLegacyWindows(false),
	)
	return consolepkg.NewConsole(append(base, opts...)...), buffer
}

func TestPromptStr(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("what is your name", promptpkg.WithPromptConsole(console), promptpkg.WithPromptChoices("foo", "bar"))
	name, err := prompt.Ask(promptpkg.WithAskDefault("baz"), promptpkg.WithAskStream(strings.NewReader("egg\nfoo")))
	if err != nil {
		t.Fatal(err)
	}
	if name != "foo" {
		t.Fatalf("name = %q, want foo", name)
	}
	want := "what is your name [foo/bar] (baz): Please select one of the available options\nwhat is your name [foo/bar] (baz): "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptStrCaseInsensitive(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("what is your name",
		promptpkg.WithPromptConsole(console),
		promptpkg.WithPromptChoices("foo", "bar"),
		promptpkg.WithPromptCaseSensitive(false),
	)
	name, err := prompt.Ask(promptpkg.WithAskDefault("baz"), promptpkg.WithAskStream(strings.NewReader("egg\nFoO")))
	if err != nil {
		t.Fatal(err)
	}
	if name != "foo" {
		t.Fatalf("name = %q, want foo", name)
	}
	want := "what is your name [foo/bar] (baz): Please select one of the available options\nwhat is your name [foo/bar] (baz): "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptStrDefault(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("what is your name", promptpkg.WithPromptConsole(console))
	name, err := prompt.Ask(promptpkg.WithAskDefault("Will"), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if name != "Will" {
		t.Fatalf("name = %q, want Will", name)
	}
	if got, want := buffer.String(), "what is your name (Will): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptInt(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewIntPrompt("Enter a number", promptpkg.WithPromptConsole(console))
	number, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("foo\n100")))
	if err != nil {
		t.Fatal(err)
	}
	if number != 100 {
		t.Fatalf("number = %d, want 100", number)
	}
	want := "Enter a number: Please enter a valid integer number\nEnter a number: "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptIntDefault(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewIntPrompt("Count", promptpkg.WithPromptConsole(console))
	number, err := prompt.Ask(promptpkg.WithAskDefault(5), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if number != 5 {
		t.Fatalf("number = %d, want 5", number)
	}
	if got, want := buffer.String(), "Count (5): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}

	// A stream containing only a newline is not an empty response in Python:
	// the newline fails validation and the following EOF triggers the default.
	console, buffer = uiTestConsole()
	prompt = promptpkg.NewIntPrompt("Count", promptpkg.WithPromptConsole(console))
	number, err = prompt.Ask(promptpkg.WithAskDefault(5), promptpkg.WithAskStream(strings.NewReader("\n")))
	if err != nil {
		t.Fatal(err)
	}
	if number != 5 {
		t.Fatalf("number = %d, want 5", number)
	}
	if got, want := buffer.String(), "Count (5): Please enter a valid integer number\nCount (5): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptFloat(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewFloatPrompt("Temperature", promptpkg.WithPromptConsole(console))
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("cold\n1.5")))
	if err != nil {
		t.Fatal(err)
	}
	if value != 1.5 {
		t.Fatalf("value = %v, want 1.5", value)
	}
	want := "Temperature: Please enter a number\nTemperature: "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptFloatDefaultDisplay(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewFloatPrompt("Temperature", promptpkg.WithPromptConsole(console))
	value, err := prompt.Ask(promptpkg.WithAskDefault(2.5), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if value != 2.5 {
		t.Fatalf("value = %v, want 2.5", value)
	}
	if got, want := buffer.String(), "Temperature (2.5): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptConfirmNo(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewConfirm("continue", promptpkg.WithPromptConsole(console))
	answer, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("foo\nNO\nn")))
	if err != nil {
		t.Fatal(err)
	}
	if answer {
		t.Fatal("answer = true, want false")
	}
	want := "continue [y/n]: Please enter Y or N\ncontinue [y/n]: Please enter Y or N\ncontinue [y/n]: "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptConfirmYes(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewConfirm("continue", promptpkg.WithPromptConsole(console))
	answer, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("foo\nNO\ny")))
	if err != nil {
		t.Fatal(err)
	}
	if !answer {
		t.Fatal("answer = false, want true")
	}
	want := "continue [y/n]: Please enter Y or N\ncontinue [y/n]: Please enter Y or N\ncontinue [y/n]: "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptConfirmDefault(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewConfirm("continue", promptpkg.WithPromptConsole(console))
	answer, err := prompt.Ask(promptpkg.WithAskDefault(true), promptpkg.WithAskStream(strings.NewReader("foo\nNO\ny")))
	if err != nil {
		t.Fatal(err)
	}
	if !answer {
		t.Fatal("answer = false, want true")
	}
	want := "continue [y/n] (y): Please enter Y or N\ncontinue [y/n] (y): Please enter Y or N\ncontinue [y/n] (y): "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptConfirmDefaultNo(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewConfirm("continue", promptpkg.WithPromptConsole(console))
	answer, err := prompt.Ask(promptpkg.WithAskDefault(false), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if answer {
		t.Fatal("answer = true, want false")
	}
	if got, want := buffer.String(), "continue [y/n] (n): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptConfirmMarkupDisabled(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithMarkup(false))
	prompt := promptpkg.NewConfirm("continue", promptpkg.WithPromptConsole(console))
	answer, err := prompt.Ask(promptpkg.WithAskDefault(true), promptpkg.WithAskStream(strings.NewReader("foo\nNO\ny")))
	if err != nil {
		t.Fatal(err)
	}
	if !answer {
		t.Fatal("answer = false, want true")
	}
	want := "continue [y/n] (y): Please enter Y or N\ncontinue [y/n] (y): Please enter Y or N\ncontinue [y/n] (y): "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptChoicesHiddenAndDefaultHidden(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("Pick", promptpkg.WithPromptConsole(console), promptpkg.WithPromptChoices("a", "b"), promptpkg.WithPromptShowChoices(false))
	value, err := prompt.Ask(promptpkg.WithAskDefault("a"), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "a" {
		t.Fatalf("value = %q", value)
	}
	if got, want := buffer.String(), "Pick (a): "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}

	console, buffer = uiTestConsole()
	prompt = promptpkg.NewPrompt("Pick", promptpkg.WithPromptConsole(console), promptpkg.WithPromptShowDefault(false))
	value, err = prompt.Ask(promptpkg.WithAskDefault("zz"), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "zz" {
		t.Fatalf("value = %q", value)
	}
	if got, want := buffer.String(), "Pick: "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptChoicesCaseInsensitiveReturnsOriginal(t *testing.T) {
	console, _ := uiTestConsole()
	prompt := promptpkg.NewPrompt("Dog", promptpkg.WithPromptConsole(console), promptpkg.WithPromptChoices("Border Terrier", "Collie"), promptpkg.WithPromptCaseSensitive(false))
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("collie")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "Collie" {
		t.Fatalf("value = %q, want Collie", value)
	}
}

func TestPromptChoiceRequired(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("Fruit", promptpkg.WithPromptConsole(console), promptpkg.WithPromptChoices("apple", "pear"))
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("banana\npear")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "pear" {
		t.Fatalf("value = %q, want pear", value)
	}
	want := "Fruit [apple/pear]: Please select one of the available options\nFruit [apple/pear]: "
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptMarkupAndEmoji(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("[bold]Name[/bold] :smile:", promptpkg.WithPromptConsole(console))
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("Bob\n")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "Bob" {
		t.Fatalf("value = %q, want Bob", value)
	}
	if got, want := buffer.String(), "Name 😄: "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptPrePromptHook(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("Name", promptpkg.WithPromptConsole(console))
	prompt.PrePromptFunc = func() { console.Print("hello") }
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("Bob\n")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "Bob" {
		t.Fatalf("value = %q, want Bob", value)
	}
	if got, want := buffer.String(), "hello\nName: "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptCheckChoice(t *testing.T) {
	prompt := promptpkg.NewPromptBase("", promptpkg.WithPromptChoices("Foo", "bar"))
	if !prompt.CheckChoice("Foo") {
		t.Fatal("CheckChoice(Foo) = false")
	}
	if !prompt.CheckChoice("  Foo  ") {
		t.Fatal("CheckChoice should strip whitespace")
	}
	if prompt.CheckChoice("foo") {
		t.Fatal("CheckChoice should be case sensitive")
	}
	prompt.CaseSensitive = false
	if !prompt.CheckChoice("foo") {
		t.Fatal("CheckChoice case insensitive failed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("CheckChoice with nil choices did not panic")
		}
	}()
	promptpkg.NewPromptBase("").CheckChoice("x")
}

func TestPromptProcessResponseValidation(t *testing.T) {
	prompt := promptpkg.NewIntPrompt("n")
	if _, err := prompt.ProcessResponse("abc"); err == nil {
		t.Fatal("expected error for abc")
	} else {
		var invalid *promptpkg.InvalidResponse
		if !errors.As(err, &invalid) {
			t.Fatalf("error = %T, want *InvalidResponse", err)
		}
		if invalid.Message != "[prompt.invalid]Please enter a valid integer number" {
			t.Fatalf("message = %v", invalid.Message)
		}
	}
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"42", 42}, {" -7 ", -7}, {"+3", 3}, {"1_000", 1000},
	} {
		value, err := prompt.ProcessResponse(tc.in)
		if err != nil {
			t.Fatalf("ProcessResponse(%q) error: %v", tc.in, err)
		}
		if value != tc.want {
			t.Fatalf("ProcessResponse(%q) = %v, want %d", tc.in, value, tc.want)
		}
	}
}

func TestPromptProcessResponseFloat(t *testing.T) {
	prompt := promptpkg.NewFloatPrompt("f")
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"1.5", 1.5}, {"1e3", 1000}, {".5", 0.5}, {"5.", 5}, {"-2.25", -2.25},
	} {
		value, err := prompt.ProcessResponse(tc.in)
		if err != nil {
			t.Fatalf("ProcessResponse(%q) error: %v", tc.in, err)
		}
		if value != tc.want {
			t.Fatalf("ProcessResponse(%q) = %v, want %v", tc.in, value, tc.want)
		}
	}
	if _, err := prompt.ProcessResponse("abc"); err == nil {
		t.Fatal("expected error for abc")
	}
}

func TestInvalidResponseRenderAndError(t *testing.T) {
	console, _ := uiTestConsole()
	invalid := &promptpkg.InvalidResponse{Message: "[prompt.invalid]Please enter a valid value"}
	if invalid.Error() != "[prompt.invalid]Please enter a valid value" {
		t.Fatalf("Error() = %q", invalid.Error())
	}
	got := console.Capture(func() { console.Print(invalid) })
	if got != "Please enter a valid value\n" {
		t.Fatalf("rendered = %q", got)
	}
	textInvalid := &promptpkg.InvalidResponse{Message: core.NewText("custom")}
	if textInvalid.Error() != "custom" {
		t.Fatalf("text Error() = %q", textInvalid.Error())
	}
	if got := console.Capture(func() { console.Print(textInvalid) }); got != "custom\n" {
		t.Fatalf("text rendered = %q", got)
	}
}

func TestPromptCustomOnValidateError(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewIntPrompt("n", promptpkg.WithPromptConsole(console))
	calls := 0
	prompt.OnValidateErrorFunc = func(value string, err *promptpkg.InvalidResponse) {
		calls++
		console.Print("bad:" + value)
	}
	value, err := prompt.Ask(promptpkg.WithAskStream(strings.NewReader("x\n7")))
	if err != nil {
		t.Fatal(err)
	}
	if value != 7 || calls != 1 {
		t.Fatalf("value = %v calls = %d", value, calls)
	}
	// As in Python, the hook receives the raw response including its newline.
	if got, want := buffer.String(), "n: bad:x\n\nn: "; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPromptRenderAndMakePrompt(t *testing.T) {
	prompt := promptpkg.NewPrompt("Name", promptpkg.WithPromptChoices("a", "b"))
	text := prompt.MakePrompt(promptpkg.PromptNoDefault)
	if got, want := text.Plain(), "Name [a/b]: "; got != want {
		t.Fatalf("MakePrompt = %q, want %q", got, want)
	}
	if got := prompt.RenderDefault("x").Plain(); got != "(x)" {
		t.Fatalf("RenderDefault = %q", got)
	}
	console, _ := uiTestConsole()
	if got := console.Capture(func() { console.Print(prompt) }); got != "Name [a/b]: " {
		t.Fatalf("Render output = %q", got)
	}
}

func TestPromptRunNilDefault(t *testing.T) {
	console, _ := uiTestConsole()
	prompt := promptpkg.NewPrompt("Name", promptpkg.WithPromptConsole(console))
	value, err := prompt.Run(nil, strings.NewReader("Bob\n"))
	if err != nil {
		t.Fatal(err)
	}
	if value != "Bob" {
		t.Fatalf("value = %v", value)
	}
	// A nil default supplied via Ask is a real default; the typed string
	// prompt returns the zero value for it.
	value, err = prompt.Ask(promptpkg.WithAskDefault(nil), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if value != "" {
		t.Fatalf("value = %v, want empty string", value)
	}
	base, err := prompt.PromptBase.Ask(promptpkg.WithAskDefault(nil), promptpkg.WithAskStream(strings.NewReader("")))
	if err != nil {
		t.Fatal(err)
	}
	if base != nil {
		t.Fatalf("base value = %v, want nil", base)
	}
}

func TestPromptEOFError(t *testing.T) {
	console, _ := uiTestConsole()
	prompt := promptpkg.NewIntPrompt("n", promptpkg.WithPromptConsole(console))
	// Simulate a failing input stream.
	value, err := prompt.Ask(promptpkg.WithAskStream(errReader{}))
	if err == nil {
		t.Fatalf("expected error, got %v", value)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestPromptGetInputStreamPreservesLines(t *testing.T) {
	console, buffer := uiTestConsole()
	prompt := promptpkg.NewPrompt("", promptpkg.WithPromptConsole(console))
	first, err := prompt.GetInput(console, nil, false, strings.NewReader("one\ntwo\nthree\n"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := prompt.GetInput(console, nil, false, strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if first != "one\n" || second != "" {
		t.Fatalf("first=%q second=%q", first, second)
	}
	if buffer.Len() != 0 {
		t.Fatalf("unexpected output %q", buffer.String())
	}
	// A single stream read across multiple calls must not lose buffered data.
	stream := strings.NewReader("a\nb\nc")
	reader := io.Reader(stream)
	got := make([]string, 0, 3)
	for index := 0; index < 3; index++ {
		line, err := console.Input("", consolepkg.WithInputStream(reader))
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, line)
	}
	if strings.Join(got, "|") != "a\n|b\n|c" {
		t.Fatalf("lines = %q", got)
	}
}

func TestSpinnerOracle(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"dots", ""},
		{"dots", "working"},
		{"line", "hi"},
		{"simpleDots", "x"},
		{"earth", "x"},
	}
	want := map[string]string{
		"dots|":        "⠋\n",
		"dots|working": "⠋ working\n",
		"line|hi":      "- hi\n",
		"simpleDots|x": ".   x\n",
		"earth|x":      "🌍  x\n",
	}
	for _, tc := range cases {
		console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithGetTime(func() float64 { return 0 }))
		spinner := spinnerpkg.NewSpinner(tc.name, spinnerpkg.WithSpinnerText(tc.text))
		console.Print(spinner)
		key := tc.name + "|" + tc.text
		if got, ok := want[key]; ok {
			if buffer.String() != got {
				t.Fatalf("%s render = %q, want %q", key, buffer.String(), got)
			}
		}
	}
}

func TestSpinnerStyledOracle(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithColorSystem("truecolor"), consolepkg.WithGetTime(func() float64 { return 0 }))
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText("hi"), spinnerpkg.WithSpinnerStyle("red"), spinnerpkg.WithSpinnerSpeed(2))
	console.Print(spinner)
	want := "\x1b[31m⠋\x1b[0m hi\n"
	if got := buffer.String(); got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
}

func TestSpinnerFrameProgressAndSpeed(t *testing.T) {
	now := 0.0
	console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithGetTime(func() float64 { return now }))
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerSpeed(2.0))
	console.Print(spinner)
	if got := buffer.String(); got != "⠋\n" {
		t.Fatalf("t=0: %q", got)
	}
	buffer.Reset()
	now = 0.02
	console.Print(spinner)
	if got := buffer.String(); got != "⠋\n" {
		t.Fatalf("t=0.02: %q", got)
	}
	buffer.Reset()
	now = 0.04
	console.Print(spinner)
	if got := buffer.String(); got != "⠙\n" {
		t.Fatalf("t=0.04: %q", got)
	}
}

func TestSpinnerUpdate(t *testing.T) {
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText("a"))
	if got := spinner.RenderAt(0.0).(*core.Text).Plain(); got != "⠋ a" {
		t.Fatalf("initial = %q", got)
	}
	spinner.Update(spinnerpkg.WithSpinnerUpdateText("b"), spinnerpkg.WithSpinnerUpdateStyle("red"), spinnerpkg.WithSpinnerUpdateSpeed(3))
	if spinner.Speed != 1.0 {
		t.Fatalf("speed applied immediately = %v, want 1.0 until next render", spinner.Speed)
	}
	if got := spinner.RenderAt(0.0).(*core.Text).Plain(); got != "⠋ b" {
		t.Fatalf("after update = %q", got)
	}
	if spinner.Speed != 3.0 {
		t.Fatalf("speed = %v, want 3.0", spinner.Speed)
	}
	if got := spinner.RenderAt(0.1).(*core.Text).Plain(); got != "⠸ b" {
		t.Fatalf("after speed change = %q", got)
	}
	// Falsy updates are ignored.
	spinner.Update(spinnerpkg.WithSpinnerUpdateText(""), spinnerpkg.WithSpinnerUpdateSpeed(0))
	if got := spinner.RenderAt(0.1).(*core.Text).Plain(); got != "⠸ b" {
		t.Fatalf("falsy update changed spinner: %q", got)
	}
}

func TestSpinnerMeasure(t *testing.T) {
	console, _ := uiTestConsole(consolepkg.WithWidth(20))
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText("hi"), spinnerpkg.WithSpinnerStyle("red"), spinnerpkg.WithSpinnerSpeed(2))
	got := console.Measure(spinner, nil)
	if got.Minimum != 2 || got.Maximum != 4 {
		t.Fatalf("measure = %+v, want {2 4}", got)
	}
	empty := spinnerpkg.NewSpinner("dots")
	if got := console.Measure(empty, nil); got.Maximum != 1 {
		t.Fatalf("empty spinner measure = %+v", got)
	}
}

func TestSpinnerRenderableText(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(20), consolepkg.WithGetTime(func() float64 { return 0 }))
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText(panel.NewPanel("hi")))
	console.Print(spinner)
	want := "⠋ ╭────╮\n  │ hi │\n  ╰────╯\n"
	if got := buffer.String(); got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
	if got := console.Measure(spinner, nil); got.Minimum != 8 || got.Maximum != 8 {
		t.Fatalf("measure = %+v, want {8 8}", got)
	}
}

func TestSpinnerGridMultiline(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(20), consolepkg.WithGetTime(func() float64 { return 0 }))
	spinner := spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText(core.NewGroup(core.NewText("a\nbb"))))
	console.Print(spinner)
	want := "⠋ a \n  bb\n"
	if got := buffer.String(); got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
	console, buffer = uiTestConsole(consolepkg.WithWidth(20), consolepkg.WithGetTime(func() float64 { return 0 }))
	spinner = spinnerpkg.NewSpinner("dots", spinnerpkg.WithSpinnerText(core.NewGroup(core.NewText(""))))
	console.Print(spinner)
	if got, want := buffer.String(), "⠋  \n"; got != want {
		t.Fatalf("empty render = %q, want %q", got, want)
	}
}

func TestSpinnerUnknownNamePanics(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("unknown spinner did not panic")
		}
	}()
	spinnerpkg.NewSpinner("does-not-exist")
}

func TestSpinnerTableComplete(t *testing.T) {
	if len(spinnerpkg.SPINNERS) != 73 {
		t.Fatalf("SPINNERS has %d entries, want 73", len(spinnerpkg.SPINNERS))
	}
	checks := []struct {
		name     string
		interval float64
		frames   []string
	}{
		{"dots", 80, []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}},
		{"line", 130, []string{"-", "\\", "|", "/"}},
		{"simpleDots", 400, []string{".  ", ".. ", "...", "   "}},
		{"dots12", 80, []string{"⢀⠀", "⡀⠀", "⠄⠀"}},
		{"earth", 180, []string{"🌍 ", "🌎 ", "🌏 "}},
		{"bouncingBall", 80, []string{"( ●    )", "(  ●   )"}},
		{"aesthetic", 80, []string{"▰▱▱▱▱▱▱", "▰▰▱▱▱▱▱"}},
	}
	for _, check := range checks {
		def, ok := spinnerpkg.SPINNERS[check.name]
		if !ok {
			t.Fatalf("missing spinner %q", check.name)
		}
		if def.Interval != check.interval {
			t.Fatalf("%s interval = %v, want %v", check.name, def.Interval, check.interval)
		}
		if len(def.Frames) < len(check.frames) {
			t.Fatalf("%s has %d frames, want at least %d", check.name, len(def.Frames), len(check.frames))
		}
		for index, frame := range check.frames {
			if def.Frames[index] != frame {
				t.Fatalf("%s frame %d = %q, want %q", check.name, index, def.Frames[index], frame)
			}
		}
	}
	if len(spinnerpkg.SpinnerNames) != 73 {
		t.Fatalf("spinnerNames has %d entries", len(spinnerpkg.SpinnerNames))
	}
	for _, name := range spinnerpkg.SpinnerNames {
		spinner := spinnerpkg.NewSpinner(name)
		if len(spinner.Frames) != len(spinnerpkg.SPINNERS[name].Frames) {
			t.Fatalf("%s frames mismatch", name)
		}
		if got := spinner.RenderAt(0); got == nil {
			t.Fatalf("%s rendered nil", name)
		}
	}
}

func TestStatusRender(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithGetTime(func() float64 { return 0 }))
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
	status.Update("other", consolepkg.WithStatusUpdateSpinner("line"), consolepkg.WithStatusUpdateSpinnerStyle("red"), consolepkg.WithStatusUpdateSpeed(2.0))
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

func TestStatusStyledOracle(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(30), consolepkg.WithColorSystem("truecolor"), consolepkg.WithGetTime(func() float64 { return 0 }))
	status := console.Status("working")
	console.Print(status)
	if got, want := buffer.String(), "\x1b[32m⠋\x1b[0m working\n"; got != want {
		t.Fatalf("styled status = %q, want %q", got, want)
	}
	buffer.Reset()
	status.Update("next", consolepkg.WithStatusUpdateSpinner("line"))
	console.Print(status)
	if got, want := buffer.String(), "\x1b[32m-\x1b[0m next\n"; got != want {
		t.Fatalf("updated styled status = %q, want %q", got, want)
	}
}

func TestStatusOptionsAndRenderables(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithGetTime(func() float64 { return 0 }))
	status := consolepkg.NewStatus("x", consolepkg.WithStatusConsole(console), consolepkg.WithStatusSpinner("simpleDots"), consolepkg.WithStatusSpinnerStyle("blue"), consolepkg.WithStatusSpeed(3), consolepkg.WithStatusRefreshPerSecond(20))
	if status.SpinnerStyle != "blue" || status.Speed != 3 {
		t.Fatalf("status options = %v %v", status.SpinnerStyle, status.Speed)
	}
	if got, want := console.Capture(func() { console.Print(status) }), ".   x\n"; got != want {
		t.Fatalf("simpleDots status = %q, want %q", got, want)
	}
	textStatus := console.Status(core.NewText("from-text"))
	console.Print(textStatus)
	if got := buffer.String(); !strings.Contains(got, "⠋ from-text") {
		t.Fatalf("Text status render = %q", buffer.String())
	}
	renderableStatus := console.Status(consolepkg.NewLine{Count: 1})
	if out := console.Capture(func() { console.Print(renderableStatus) }); !strings.Contains(out, "⠋") {
		t.Fatalf("renderable status output = %q", out)
	}
	if got := renderableStatus.Measure(console, console.Options()).Maximum; got <= 1 {
		t.Fatalf("renderable status measure = %d", got)
	}
}

func TestStatusUnknownSpinnerPanics(t *testing.T) {
	for name, fn := range map[string]func(){
		"new": func() { consolepkg.NewStatus("x", consolepkg.WithStatusSpinner("does-not-exist")) },
		"update": func() {
			status := consolepkg.NewStatus("x", consolepkg.WithStatusConsole(consolepkg.NewConsole(consolepkg.WithFile(&bytes.Buffer{}))))
			status.Update("y", consolepkg.WithStatusUpdateSpinner("does-not-exist"))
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

func TestStatusLifecycle(t *testing.T) {
	console, _ := uiTestConsole()
	status := console.Status("working")
	status.Start()
	status.Start()
	if got := len(console.LiveStack()); got != 1 {
		t.Fatalf("live stack length = %d, want 1", got)
	}
	status.Stop()
	status.Stop()
	if got := len(console.LiveStack()); got != 0 {
		t.Fatalf("live stack length = %d, want 0", got)
	}
	if entered := status.Enter(); entered != status {
		t.Fatal("Enter returned a different status")
	}
	if len(console.LiveStack()) != 1 {
		t.Fatal("Enter did not register live status")
	}
	status.Exit()
	if len(console.LiveStack()) != 0 {
		t.Fatal("Exit did not clear live status")
	}
}

func TestStatusSpinnerFrameProgress(t *testing.T) {
	now := 0.0
	console, buffer := uiTestConsole(consolepkg.WithWidth(40))
	console.GetTime = func() float64 { return now }
	status := console.Status("spin")
	console.Print(status)
	if got, want := buffer.String(), "⠋ spin\n"; got != want {
		t.Fatalf("first frame = %q", got)
	}
	buffer.Reset()
	now = 0.1
	console.Print(status)
	if got, want := buffer.String(), "⠙ spin\n"; got != want {
		t.Fatalf("second frame = %q", got)
	}
}

func TestStatusUpdateEmptyStatusKeepsSpinnerText(t *testing.T) {
	console, buffer := uiTestConsole(consolepkg.WithWidth(40), consolepkg.WithGetTime(func() float64 { return 0 }))
	status := console.Status("working")
	status.Update("")
	console.Print(status)
	// Status.update("") updates the status attribute but Spinner.update ignores
	// a falsy text, mirroring Python.
	if got, want := buffer.String(), "⠋ working\n"; got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
	if status.Status != "" {
		t.Fatalf("Status = %v", status.Status)
	}
}

// tbRenderWith renders a Traceback on a console with the given width. When
// ansi is true the console is forced to emit standard 16-colour ANSI codes.
func tbRenderWith(t *testing.T, ansi bool, width int, tb *traceback.Traceback) string {
	t.Helper()
	opts := []consolepkg.ConsoleOption{consolepkg.WithWidth(width)}
	if ansi {
		opts = append(opts, consolepkg.WithForceTerminal(true), consolepkg.WithColorSystem("standard"))
	}
	console, buffer := uiTestConsole(opts...)
	console.Print(tb)
	return buffer.String()
}

// tracebackFixture writes lines to a temporary Go source file and returns its
// absolute path, so traceback rendering tests can show real source snippets
// without depending on files in the repository checkout.
func tracebackFixture(t *testing.T, lines ...string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "rch")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.go")
	if writeErr := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return absolute
}

// tracebackStack builds a Go stack dump with one frame at line 2 of path.
func tracebackStack(function, path string) []byte {
	return []byte(fmt.Sprintf("%s()\n\t%s:2 +0x10\n", function, path))
}

// tracebackNumberedFixture creates a fixture with five numbered comment lines.
func tracebackNumberedFixture(t *testing.T) string {
	t.Helper()
	lines := make([]string, 5)
	for index := range lines {
		lines[index] = fmt.Sprintf("// line %02d", index+1)
	}
	return tracebackFixture(t, lines...)
}

func TestTracebackGoNativeRendering(t *testing.T) {
	t.Run("source lines around the frame", func(t *testing.T) {
		lines := make([]string, 16)
		for index := range lines {
			lines[index] = fmt.Sprintf("// line %02d", index+1)
		}
		lines[9] = `assert values, "1 or more values required"`
		path := tracebackFixture(t, lines...)
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: boom",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 12, Name: "pick_bool"}},
		}, traceback.WithTracebackExtraLines(2), traceback.WithTracebackWidth(100))
		out := tbRenderWith(t, false, 100, tb)
		for _, want := range []string{
			"s.go:12 in pick_bool",
			"10 assert values", "11 // line 11", "❱ 12 // line 12", "13 // line 13", "14 // line 14",
			`assert values, "1 or more values required"`,
			"error: boom",
			"╭", "╰",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("rendered traceback missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("single extra line", func(t *testing.T) {
		path := tracebackNumberedFixture(t)
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: bad",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 2, Name: "rich.LoopFirst"}},
		}, traceback.WithTracebackExtraLines(1))
		out := tbRenderWith(t, false, 100, tb)
		for _, want := range []string{"s.go:2 in rich.LoopFirst", "1 // line 01", "❱ 2 // line 02", "3 // line 03", "error: bad"} {
			if !strings.Contains(out, want) {
				t.Errorf("rendered traceback missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("causes use go native wording", func(t *testing.T) {
		path := tracebackNumberedFixture(t)
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: final",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 3, Name: "rich.LoopFirst"}},
			Causes: []*traceback.Trace{{
				Message: "error: cause",
				Frames:  []traceback.Frame{{Filename: path, Lineno: 4, Name: "pick_bool"}},
			}},
		}, traceback.WithTracebackExtraLines(0))
		out := tbRenderWith(t, false, 100, tb)
		for _, want := range []string{"in rich.LoopFirst", "error: final", "caused by", "in pick_bool", "error: cause"} {
			if !strings.Contains(out, want) {
				t.Errorf("rendered traceback missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("max frames elides the middle", func(t *testing.T) {
		frames := make([]traceback.Frame, 10)
		for i := range frames {
			frames[i] = traceback.Frame{Filename: "missing.go", Lineno: 30, Name: fmt.Sprintf("f%d", i)}
		}
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: deep",
			Frames:  frames,
		}, traceback.WithTracebackMaxFrames(6), traceback.WithTracebackWidth(80), traceback.WithTracebackExtraLines(0))
		out := tbRenderWith(t, false, 80, tb)
		for _, want := range []string{"f0", "f9", "hidden", "error: deep"} {
			if !strings.Contains(out, want) {
				t.Errorf("elided traceback missing %q:\n%s", want, out)
			}
		}
		for _, omitted := range []string{"in f4", "in f5"} {
			if strings.Contains(out, omitted) {
				t.Errorf("elided traceback should omit %q:\n%s", omitted, out)
			}
		}
	})

	t.Run("message without frames", func(t *testing.T) {
		tb := traceback.NewTraceback(&traceback.Trace{Message: "error: plain"})
		out := tbRenderWith(t, false, 80, tb)
		if !strings.Contains(out, "error: plain") {
			t.Errorf("frameless output = %q", out)
		}
	})

	t.Run("word wrap", func(t *testing.T) {
		path := tracebackFixture(t,
			"func pick() {",
			`	"""Pick the first non-none`,
			"	bool or return the last value.",
			"}",
		)
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: wrapped",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 2, Name: "pick_bool"}},
		}, traceback.WithTracebackWidth(60), traceback.WithTracebackCodeWidth(30),
			traceback.WithTracebackWordWrap(true), traceback.WithTracebackExtraLines(0))
		out := tbRenderWith(t, false, 60, tb)
		for _, want := range []string{"pick_bool", "error: wrapped", "Pick the first", "non-none"} {
			if !strings.Contains(out, want) {
				t.Errorf("wrapped traceback missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("theme and ansi output", func(t *testing.T) {
		path := tracebackNumberedFixture(t)
		tb := traceback.NewTraceback(&traceback.Trace{
			Message: "error: bad",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 2, Name: "rich.LoopFirst"}},
		}, traceback.WithTracebackWidth(100), traceback.WithTracebackExtraLines(1), traceback.WithTracebackTheme("ansi_light"))
		plain := tbRenderWith(t, false, 100, tb)
		ansi := tbRenderWith(t, true, 100, tb)
		if strings.Contains(plain, "\x1b[") {
			t.Errorf("plain render contains ANSI escapes: %q", plain)
		}
		if !strings.Contains(ansi, "\x1b[") {
			t.Errorf("ansi render has no escapes: %q", ansi)
		}
		if !strings.Contains(plain, "s.go:2 in rich.LoopFirst") || !strings.Contains(ansi, "s.go:2") {
			t.Errorf("theme render missing frame header: %q / %q", plain, ansi)
		}
	})

	t.Run("suppressed frames hide source", func(t *testing.T) {
		path := tracebackFixture(t, "// before", "secret source marker", "// after")
		tbL := traceback.NewTraceback(&traceback.Trace{
			Message: "error: sup",
			Frames:  []traceback.Frame{{Filename: path, Lineno: 2, Name: "pick_bool"}},
		}, traceback.WithTracebackSuppress(filepath.Dir(path)), traceback.WithTracebackWidth(100), traceback.WithTracebackExtraLines(0))
		gotL := tbRenderWith(t, false, 100, tbL)
		for _, want := range []string{"pick_bool", "error: sup", "╭", "╰"} {
			if !strings.Contains(gotL, want) {
				t.Errorf("suppressed traceback missing %q:\n%s", want, gotL)
			}
		}
		if strings.Contains(gotL, "secret source marker") || strings.Contains(gotL, "❱") {
			t.Errorf("suppressed traceback should hide the source block: %q", gotL)
		}
	})

	t.Run("very long paths wrap the header", func(t *testing.T) {
		longPath := strings.Repeat("dir/", 20) + "file.go"
		tbM := traceback.NewTraceback(&traceback.Trace{
			Message: "error: narrow",
			Frames:  []traceback.Frame{{Filename: longPath, Lineno: 1, Name: "fn"}},
		}, traceback.WithTracebackWidth(-1), traceback.WithTracebackExtraLines(0))
		out := tbRenderWith(t, false, 50, tbM)
		if !strings.Contains(out, "fn") {
			t.Errorf("wrapped header output missing frame: %q", out)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "╭") && len([]rune(line)) != 50 {
				t.Errorf("panel width = %d, want 50: %q", len([]rune(line)), line)
			}
		}
	})
}

func TestTracebackDefaultsAndOptions(t *testing.T) {
	tb := traceback.NewTraceback(&traceback.Trace{})
	if tb.Width == nil || *tb.Width != 100 {
		t.Fatalf("default width = %v, want 100", tb.Width)
	}
	if tb.CodeWidth == nil || *tb.CodeWidth != 88 {
		t.Fatalf("default code width = %v, want 88", tb.CodeWidth)
	}
	if tb.ExtraLines != 3 || tb.WordWrap || !tb.IndentGuides {
		t.Fatalf("unexpected defaults: %+v", tb)
	}
	if tb.Theme == nil || tb.Theme.Name != "ansi_dark" {
		t.Fatalf("default theme = %+v", tb.Theme)
	}
	if tb.MaxFrames != 100 || len(tb.Suppress) != 0 {
		t.Fatalf("unexpected defaults: %+v", tb)
	}

	tb2 := traceback.NewTraceback(&traceback.Trace{},
		traceback.WithTracebackWidth(-1),
		traceback.WithTracebackCodeWidth(-1),
		traceback.WithTracebackExtraLines(5),
		traceback.WithTracebackTheme("ansi_light"),
		traceback.WithTracebackWordWrap(true),
		traceback.WithTracebackIndentGuides(false),
		traceback.WithTracebackSuppress("a", "./sub/../b"),
		traceback.WithTracebackMaxFrames(2),
	)
	if tb2.Width != nil || tb2.CodeWidth != nil {
		t.Fatalf("negative widths should be nil: %v %v", tb2.Width, tb2.CodeWidth)
	}
	if tb2.ExtraLines != 5 || tb2.Theme.Name != "ansi_light" || !tb2.WordWrap || tb2.IndentGuides {
		t.Fatalf("options not applied: %+v", tb2)
	}
	if len(tb2.Suppress) != 2 {
		t.Fatalf("suppress = %v, want 2 entries", tb2.Suppress)
	}
	if tb2.MaxFrames != 4 {
		t.Fatalf("max frames 2 should clamp to 4, got %d", tb2.MaxFrames)
	}
	if got := traceback.NewTraceback(&traceback.Trace{}, traceback.WithTracebackMaxFrames(0)).MaxFrames; got != 0 {
		t.Fatalf("max frames 0 = %d", got)
	}
	if got := traceback.NewTraceback(&traceback.Trace{}, traceback.WithTracebackMaxFrames(-5)).MaxFrames; got != 0 {
		t.Fatalf("negative max frames = %d", got)
	}
	if got := traceback.NewTraceback(&traceback.Trace{}, traceback.WithTracebackMaxFrames(10)).MaxFrames; got != 10 {
		t.Fatalf("max frames 10 = %d", got)
	}
	if got := traceback.NewTraceback(&traceback.Trace{}, traceback.WithTracebackWidth(0)).Width; got == nil || *got != 0 {
		t.Fatalf("width 0 = %v", got)
	}
	if got := traceback.NewTraceback(&traceback.Trace{}, traceback.WithTracebackTheme("monokai")).Theme; got == nil || got.Name != "ansi_dark" {
		t.Fatalf("unknown theme = %+v", got)
	}

	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("NewTraceback(nil) did not panic")
			}
		}()
		traceback.NewTraceback(nil)
	}()
}

func TestTracebackThemeAndTokenLookup(t *testing.T) {
	themes := map[string]string{
		"":           "ansi_dark",
		"ansi_dark":  "ansi_dark",
		"ansi_light": "ansi_light",
		"monokai":    "ansi_dark",
		"dracula":    "ansi_dark",
	}
	for name, want := range themes {
		theme := traceback.GetTracebackTheme(name)
		if theme == nil || theme.Name != want {
			t.Fatalf("GetTracebackTheme(%q) = %+v, want %q", name, theme, want)
		}
	}
	dark := traceback.GetTracebackTheme("ansi_dark")
	light := traceback.GetTracebackTheme("ansi_light")
	if !reflect.DeepEqual(dark.Styles, traceback.GetTracebackTheme("").Styles) {
		t.Fatal("empty theme name should return ansi_dark styles")
	}
	if !reflect.DeepEqual(dark.Styles, traceback.GetTracebackTheme("unknown-name").Styles) {
		t.Fatal("unknown theme should fall back to ansi_dark styles")
	}
	if reflect.DeepEqual(dark.Styles["Token.Keyword"], light.Styles["Token.Keyword"]) {
		t.Fatal("ansi_dark and ansi_light keyword styles should differ")
	}
	if dark.Styles["Token.Keyword"].Color == nil || dark.Styles["Token.Literal.String"].Color == nil {
		t.Fatal("expected colours in ansi_dark token styles")
	}

	lookupCases := []struct {
		token string
		key   string
	}{
		{"Token.Keyword", "Token.Keyword"},
		{"Token.Literal.String.Double", "Token.Literal.String"},
		{"Token.Literal.Number.Integer", "Token.Literal.Number"},
		{"Token.Comment.Single", "Token.Comment"},
		{"Token.Text.Whitespace", "Token.Text.Whitespace"},
		{"Token.Name.Function", "Token.Name.Function"},
	}
	for _, tc := range lookupCases {
		if got := dark.GetStyleForToken(tc.token); !reflect.DeepEqual(got, dark.Styles[tc.key]) {
			t.Fatalf("GetStyleForToken(%q) = %+v, want style for %q", tc.token, got, tc.key)
		}
	}
	if got := dark.GetStyleForToken("Token.Does.Not.Exist"); !reflect.DeepEqual(got, style.NullStyle()) {
		t.Fatalf("unknown token style = %+v, want null", got)
	}
	if got := dark.GetStyleForToken("Token"); !reflect.DeepEqual(got, style.NullStyle()) {
		t.Fatalf("Token style = %+v, want null", got)
	}
	if got := dark.GetBackgroundStyle(); !reflect.DeepEqual(got, style.NullStyle()) {
		t.Fatalf("background style = %+v, want null", got)
	}
	var nilTheme *traceback.TracebackTheme
	if got := nilTheme.GetStyleForToken("Token.Keyword"); !reflect.DeepEqual(got, style.NullStyle()) {
		t.Fatalf("nil theme token style = %+v, want null", got)
	}
	if got := nilTheme.GetBackgroundStyle(); !reflect.DeepEqual(got, style.NullStyle()) {
		t.Fatalf("nil theme background style = %+v, want null", got)
	}
}

func TestPathHighlighter(t *testing.T) {
	highlighter := traceback.NewPathHighlighter()
	text := highlighter.Apply(core.NewText("ref/rich/rich/_pick.py"))
	if text.Plain() != "ref/rich/rich/_pick.py" {
		t.Fatalf("plain = %q", text.Plain())
	}
	spans := text.Spans()
	if len(spans) != 2 {
		t.Fatalf("spans = %+v, want 2", spans)
	}
	dimEnd := len("ref/rich/rich/")
	if spans[0].Start != 0 || spans[0].End != dimEnd || spans[0].Style != "dim" {
		t.Fatalf("span 0 = %+v", spans[0])
	}
	if spans[1].Start != dimEnd || spans[1].End != len("ref/rich/rich/_pick.py") || spans[1].Style != "bold" {
		t.Fatalf("span 1 = %+v", spans[1])
	}

	// A path without a directory separator has no match: the pattern requires
	// a "/" before the highlighted file name.
	plain := highlighter.Apply(core.NewText("file.go"))
	if plainSpans := plain.Spans(); len(plainSpans) != 0 {
		t.Fatalf("plain path spans = %+v, want none", plainSpans)
	}
	if highlighter.Apply(nil) != nil {
		t.Fatal("Apply(nil) should return nil")
	}
	// The original text is not mutated.
	original := core.NewText("a/b")
	_ = highlighter.Apply(original)
	if len(original.Spans()) != 0 {
		t.Fatalf("Apply mutated original spans: %+v", original.Spans())
	}
}

func TestGuessLexer(t *testing.T) {
	cases := []struct {
		filename string
		code     string
		want     string
	}{
		{"foo.py", "", "python"},
		{"foo.pyw", "", "text"},
		{"foo.go", "", "go"},
		{"foo.txt", "def x():", "text"},
		{"foo.pxd", "", "cython"},
		{"foo.pyx", "", "cython"},
		{"foo.pxi", "", "pyrex"},
		{"script", "#!/usr/bin/env python3\nprint(1)\n", "python"},
		{"script", "#!/usr/bin/python\n", "python"},
		{"script", "#!/bin/sh\necho hi\n", "text"},
		{"script", "", "text"},
		{"script", "no newline #!/usr/bin/python", "text"},
		{"foo.PY", "", "text"},
	}
	for _, tc := range cases {
		if got := traceback.GuessLexer(tc.filename, tc.code); got != tc.want {
			t.Errorf("GuessLexer(%q, %q) = %q, want %q", tc.filename, tc.code, got, tc.want)
		}
	}
	tb := traceback.NewTraceback(&traceback.Trace{})
	if got := tb.GuessLexer("x.go", ""); got != "go" {
		t.Fatalf("guessLexer = %q", got)
	}
}

func TestTracebackSyntaxMeasure(t *testing.T) {
	console, _ := uiTestConsole(consolepkg.WithWidth(100))
	options := console.Options()
	codeWidth := 30
	cases := []struct {
		name   string
		syntax *traceback.TracebackSyntax
		want   core.Measurement
	}{
		{"line numbers", &traceback.TracebackSyntax{Code: "a\nbc\n", LineNumbers: true, StartLine: 1}, core.Measurement{Minimum: 3, Maximum: 6}},
		{"no line numbers", &traceback.TracebackSyntax{Code: "a\nbc\n"}, core.Measurement{Minimum: 0, Maximum: 2}},
		{"code width", &traceback.TracebackSyntax{Code: "a\n", LineNumbers: true, StartLine: 1, CodeWidth: &codeWidth}, core.Measurement{Minimum: 3, Maximum: 34}},
		{"empty code", &traceback.TracebackSyntax{LineNumbers: true, StartLine: 1}, core.Measurement{Minimum: 3, Maximum: 4}},
		{"empty code no numbers", &traceback.TracebackSyntax{}, core.Measurement{Minimum: 0, Maximum: 0}},
		{"crlf lines", &traceback.TracebackSyntax{Code: "abcd\r\nef\r\n", LineNumbers: true, StartLine: 1}, core.Measurement{Minimum: 3, Maximum: 8}},
	}
	for _, tc := range cases {
		got := core.Measurement{}.Get(console, options, tc.syntax)
		if got != tc.want {
			t.Errorf("%s: measure = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// uiCycleError is an error whose Unwrap method returns itself.
type uiCycleError struct {
	next *uiCycleError
}

func (e *uiCycleError) Error() string { return "cycle" }

func (e *uiCycleError) Unwrap() error { return e.next }

// uiPanicError panics when its message is requested.
type uiPanicError struct{}

func (uiPanicError) Error() string { panic("message failed") }

// uiStackTraceError supplies a Go stack trace through StackTrace() []byte, the
// protocol errors carrying a stack implement.
type uiStackTraceError struct {
	msg   string
	stack []byte
}

func (e *uiStackTraceError) Error() string { return e.msg }

func (e *uiStackTraceError) StackTrace() []byte { return e.stack }

// uiNewStackTraceError captures the current Go call stack as a []byte dump.
func uiNewStackTraceError(msg string) *uiStackTraceError {
	return &uiStackTraceError{msg: msg, stack: debug.Stack()}
}

// uiPanicStackError supplies a Go stack trace through PanicStack() []byte.
type uiPanicStackError struct {
	msg   string
	stack []byte
}

func (e uiPanicStackError) Error() string { return e.msg }

func (e uiPanicStackError) PanicStack() []byte { return e.stack }

func TestTracebackExtractErrorFrames(t *testing.T) {
	err := errors.New("boom")
	frames := []traceback.Frame{
		{Filename: "loop.go", Lineno: 29, Name: "rich.LoopFirst"},
		{Filename: "ref/rich/rich/_pick.py", Lineno: 12, Name: "pick_bool"},
		{Filename: "missing/file.go", Lineno: 5, Name: "anon"},
	}

	trace := traceback.ExtractError(err, traceback.WithExtractFrames(frames))
	if trace == nil {
		t.Fatal("ExtractError returned nil")
	}
	if !strings.Contains(trace.Message, "boom") {
		t.Fatalf("Message = %q, want it to contain boom", trace.Message)
	}
	if len(trace.Causes) != 0 {
		t.Fatalf("Causes = %d, want 0", len(trace.Causes))
	}
	if len(trace.Frames) != len(frames) {
		t.Fatalf("frames = %+v, want %d", trace.Frames, len(frames))
	}
	for index, frame := range trace.Frames {
		if frame.Name != frames[index].Name || frame.Lineno != frames[index].Lineno {
			t.Errorf("frame %d = %+v, want name %q lineno %d", index, frame, frames[index].Name, frames[index].Lineno)
		}
	}
	if filepath.Base(trace.Frames[0].Filename) != "loop.go" {
		t.Errorf("frame 0 filename = %q, want loop.go", trace.Frames[0].Filename)
	}
}

func TestTracebackExtractErrorFramesFromStack(t *testing.T) {
	err := uiNewStackTraceError("stacked error")
	trace := traceback.ExtractError(err)
	if trace == nil {
		t.Fatal("ExtractError returned nil")
	}
	if !strings.Contains(trace.Message, "stacked error") {
		t.Errorf("Message = %q", trace.Message)
	}
	found := false
	for _, frame := range trace.Frames {
		if strings.Contains(frame.Name, "uiNewStackTraceError") {
			found = true
			if frame.Lineno <= 0 || frame.Filename == "" {
				t.Errorf("stack frame incomplete: %+v", frame)
			}
		}
	}
	if !found {
		t.Fatalf("StackTrace() frames did not include uiNewStackTraceError: %v", richPanicFrameNames(trace.Frames))
	}

	// PanicStack() []byte is recognized as well.
	panicStackErr := uiPanicStackError{msg: "panic stack error", stack: []byte("main.foo()\n\tloop.go:29 +0x10\n")}
	trace = traceback.ExtractError(panicStackErr)
	if got, want := richPanicFrameNames(trace.Frames), []string{"main.foo"}; !reflect.DeepEqual(got, want) {
		t.Errorf("PanicStack frames = %v, want %v", got, want)
	}
	if !strings.Contains(trace.Message, "panic stack error") {
		t.Errorf("Message = %q", trace.Message)
	}
}

func TestTracebackExtractErrorChain(t *testing.T) {
	cause := errors.New("root")
	outer := fmt.Errorf("wrap: %w", cause)
	path := tracebackNumberedFixture(t)
	trace := traceback.ExtractError(outer, traceback.WithExtractFrames([]traceback.Frame{{Filename: path, Lineno: 3, Name: "fn"}}))
	if len(trace.Causes) != 1 {
		t.Fatalf("causes = %d, want 1", len(trace.Causes))
	}
	if !strings.Contains(trace.Message, "wrap: root") {
		t.Fatalf("outer message = %q", trace.Message)
	}
	if len(trace.Frames) != 1 {
		t.Fatalf("outer frames = %+v", trace.Frames)
	}
	causeTrace := trace.Causes[0]
	if !strings.Contains(causeTrace.Message, "root") {
		t.Fatalf("cause message = %q", causeTrace.Message)
	}
	if len(causeTrace.Frames) != 0 {
		t.Fatalf("cause frames = %+v, want none (only the first stack gets explicit frames)", causeTrace.Frames)
	}

	// Rendering the chain emits the cause message and Go-native separator.
	tb := traceback.NewTraceback(trace, traceback.WithTracebackWidth(80), traceback.WithTracebackExtraLines(0))
	out := tbRenderWith(t, false, 80, tb)
	for _, want := range []string{"root", "caused by", "wrap: root"} {
		if !strings.Contains(out, want) {
			t.Errorf("chain render missing %q:\n%s", want, out)
		}
	}
}

func TestTracebackExtractErrorJoin(t *testing.T) {
	joined := errors.Join(errors.New("left"), errors.New("right"))
	trace := traceback.ExtractError(joined)
	if trace == nil {
		t.Fatal("ExtractError returned nil")
	}
	if len(trace.Causes) != 2 {
		t.Fatalf("join causes = %d, want 2: %+v", len(trace.Causes), trace.Causes)
	}
	for index, want := range []string{"left", "right"} {
		if !strings.Contains(trace.Causes[index].Message, want) {
			t.Errorf("cause %d message = %q, want it to contain %q", index, trace.Causes[index].Message, want)
		}
	}
	if !strings.Contains(trace.Message, "left") || !strings.Contains(trace.Message, "right") {
		t.Errorf("join message = %q", trace.Message)
	}
}

func TestTracebackExtractErrorCycleAndPanics(t *testing.T) {
	cycleErr := &uiCycleError{}
	cycleErr.next = cycleErr
	trace := traceback.ExtractError(cycleErr, traceback.WithExtractFrames([]traceback.Frame{{Filename: "loop.go", Lineno: 29, Name: "fn"}}))
	if trace == nil || !strings.Contains(trace.Message, "cycle") {
		t.Fatalf("cycle trace = %+v", trace)
	}

	// An error whose Error method panics still extracts without panicking.
	trace = traceback.ExtractError(uiPanicError{})
	if trace == nil || trace.Message == "" {
		t.Fatalf("panic error trace = %+v", trace)
	}
}

func TestTracebackParseGoStack(t *testing.T) {
	stack := []byte("goroutine 7 [running]:\n" +
		"main.foo({0x1, 0x2})\n" +
		"\tC:/proj/main.go:10 +0x1d\n" +
		"main.(*T).Bar()\n" +
		"\tC:/proj/main.go:20 +0x30\n" +
		"created by main.main in goroutine 1\n" +
		"\tC:/proj/main.go:30 +0x40\n" +
		"\n")
	frames := traceback.ParseGoStack(stack)
	if len(frames) != 2 {
		t.Fatalf("parseGoStack frames = %+v, want 2", frames)
	}
	if frames[0].Name != "main.foo" || frames[0].Lineno != 10 || frames[0].Filename != "C:/proj/main.go" {
		t.Fatalf("frame 0 = %+v", frames[0])
	}
	if frames[1].Name != "main.(*T).Bar" || frames[1].Lineno != 20 {
		t.Fatalf("frame 1 = %+v", frames[1])
	}
	if got := traceback.ParseGoStack(nil); got != nil {
		t.Fatalf("parseGoStack(nil) = %+v", got)
	}
	if got := traceback.ParseGoStack([]byte("not a stack")); len(got) != 0 {
		t.Fatalf("parseGoStack(garbage) = %+v", got)
	}
	// Windows drive letter and +0x offsets are handled.
	winFrames := traceback.ParseGoStack([]byte("main.win()\n\tC:\\proj\\win.go:123 +0x9\n"))
	if len(winFrames) != 1 || winFrames[0].Filename != "C:\\proj\\win.go" || winFrames[0].Lineno != 123 || winFrames[0].Name != "main.win" {
		t.Fatalf("windows frames = %+v", winFrames)
	}
}

func TestTracebackExtractPanic(t *testing.T) {
	stack := []byte("goroutine 7 [running]:\n" +
		"main.foo()\n" +
		"\tC:/proj/main.go:10 +0x1d\n" +
		"main.bar()\n" +
		"\tC:/proj/main.go:20 +0x30\n" +
		"created by main.main in goroutine 1\n" +
		"\tC:/proj/main.go:30 +0x40\n")

	trace := traceback.ExtractPanic("boom", stack)
	if trace == nil {
		t.Fatal("ExtractPanic returned nil")
	}
	if !strings.Contains(trace.Message, "boom") {
		t.Fatalf("panic message = %q, want it to contain boom", trace.Message)
	}
	if len(trace.Causes) != 0 {
		t.Fatalf("panic causes = %d, want 0", len(trace.Causes))
	}
	if len(trace.Frames) != 2 {
		t.Fatalf("panic frames = %+v", trace.Frames)
	}
	if filepath.Base(trace.Frames[0].Filename) != "main.go" || trace.Frames[0].Lineno != 10 {
		t.Fatalf("panic frame 0 = %+v", trace.Frames[0])
	}
	if trace.Frames[0].Name != "main.foo" || trace.Frames[1].Name != "main.bar" {
		t.Fatalf("panic frame names = %+v", trace.Frames)
	}

	// Recovering an error keeps the Go unwrap chain and uses the panic frames
	// for the outermost trace.
	chainErr := fmt.Errorf("outer: %w", errors.New("wrapped"))
	trace = traceback.ExtractPanic(chainErr, stack)
	if len(trace.Causes) != 1 {
		t.Fatalf("error panic causes = %d, want 1", len(trace.Causes))
	}
	if !strings.Contains(trace.Message, "outer: wrapped") || !strings.Contains(trace.Causes[0].Message, "wrapped") {
		t.Fatalf("error panic messages = %q / %q", trace.Message, trace.Causes[0].Message)
	}
	if len(trace.Frames) != 2 || trace.Frames[0].Name != "main.foo" {
		t.Fatalf("error panic frames = %+v", trace.Frames)
	}

	// A panic value that is not an error still gets a readable message.
	trace = traceback.ExtractPanic(42, stack)
	if !strings.Contains(trace.Message, "42") {
		t.Fatalf("int panic message = %q", trace.Message)
	}
	trace = traceback.ExtractPanic(nil, stack)
	if trace == nil || trace.Message == "" {
		t.Fatalf("nil panic trace = %+v", trace)
	}

	// Explicit frames override the parsed stack.
	trace = traceback.ExtractPanic("boom", stack, traceback.WithExtractFrames([]traceback.Frame{{Filename: "loop.go", Lineno: 29, Name: "override"}}))
	if len(trace.Frames) != 1 || trace.Frames[0].Name != "override" {
		t.Fatalf("override frames = %+v", trace.Frames)
	}
}

func TestTracebackExtractPanicRealStack(t *testing.T) {
	var trace *traceback.Trace
	func() {
		defer func() {
			trace = traceback.ExtractPanic(recover(), debug.Stack())
		}()
		panic("kaboom")
	}()
	if trace == nil {
		t.Fatal("ExtractPanic returned nil")
	}
	if !strings.Contains(trace.Message, "kaboom") {
		t.Fatalf("panic message = %q", trace.Message)
	}
	if len(trace.Frames) == 0 {
		t.Fatal("expected frames from debug.Stack")
	}
	found := false
	for _, frame := range trace.Frames {
		if strings.Contains(frame.Name, "TestTracebackExtractPanicRealStack") {
			found = true
			if frame.Lineno <= 0 || frame.Filename == "" {
				t.Fatalf("test frame = %+v", frame)
			}
		}
		if strings.HasPrefix(frame.Name, "created by") {
			t.Fatalf("created-by line parsed as a frame: %+v", frame)
		}
	}
	if !found {
		t.Fatalf("decoded panic stack did not include the test function: %+v", trace.Frames)
	}
}

func TestTracebackFromPanicRender(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	stack := tracebackStack("main.foo", path)
	err := errors.New("panic bad")
	tb := traceback.TracebackFromPanic(err, stack, traceback.WithTracebackWidth(100), traceback.WithTracebackExtraLines(0))
	out := tbRenderWith(t, false, 100, tb)
	for _, want := range []string{
		"s.go:2 in main.foo",
		"First: index == 0,",
		"panic bad",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("panic render missing %q:\n%s", want, out)
		}
	}
}

func TestTracebackFromErrorChainRender(t *testing.T) {
	cause := errors.New("root cause")
	outer := fmt.Errorf("outer: %w", cause)
	tb := traceback.TracebackFromError(outer, traceback.WithTracebackWidth(80), traceback.WithTracebackExtraLines(0))
	out := tbRenderWith(t, false, 80, tb)
	for _, want := range []string{
		"root cause",
		"caused by",
		"outer: root cause",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("error render missing %q:\n%s", want, out)
		}
	}
}

func TestInstallTraceback(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	stack := tracebackStack("main.foo", path)

	console, buffer := uiTestConsole(consolepkg.WithWidth(80))
	handler := traceback.InstallTraceback(
		traceback.WithInstallConsole(console),
		traceback.WithInstallWidth(80),
		traceback.WithInstallExtraLines(0),
		traceback.WithInstallMaxFrames(4),
	)
	handler("boom", stack)
	out := buffer.String()
	for _, want := range []string{
		"s.go:2", "main.foo",
		"First: index == 0,",
		"boom",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("installed handler output missing %q:\n%s", want, out)
		}
	}

	// Every install option is accepted and forwarded.
	console2, buffer2 := uiTestConsole(consolepkg.WithWidth(70))
	handler2 := traceback.InstallTraceback(
		traceback.WithInstallConsole(console2),
		traceback.WithInstallWidth(70),
		traceback.WithInstallCodeWidth(40),
		traceback.WithInstallExtraLines(0),
		traceback.WithInstallTheme("ansi_light"),
		traceback.WithInstallWordWrap(true),
		traceback.WithInstallIndentGuides(false),
		traceback.WithInstallSuppress("does-not-match"),
		traceback.WithInstallMaxFrames(10),
	)
	handler2(errors.New("install error"), stack)
	out2 := buffer2.String()
	for _, want := range []string{"install error", "s.go:2", "main.foo", "First: index == 0,"} {
		if !strings.Contains(out2, want) {
			t.Errorf("inferred options output missing %q:\n%s", want, out2)
		}
	}
}

func TestConsolePrintErrorUsesTraceback(t *testing.T) {
	path := tracebackFixture(t, "// before", "\tFirst: index == 0,", "// after")
	loopStack := tracebackStack("main.foo", path)

	// An error carrying a Go stack renders its frames.
	console, buffer := uiTestConsole(consolepkg.WithWidth(80))
	err := uiNewStackTraceError("print boom")
	console.PrintError(err, consolepkg.WithPrintTracebackExtraLines(0), consolepkg.WithPrintTracebackWidth(80))
	out := buffer.String()
	for _, want := range []string{
		"ui_test.go",
		"uiNewStackTraceError",
		"print boom",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintError output missing %q:\n%s", want, out)
		}
	}

	// Explicit stack option and no-width (negative) rendering against a narrow
	// console.
	buffer.Reset()
	console.PrintError(
		errors.New("print boom"),
		consolepkg.WithPrintTracebackStack(loopStack),
		consolepkg.WithPrintTracebackWidth(-1),
		consolepkg.WithPrintTracebackExtraLines(0),
		consolepkg.WithPrintTracebackMaxFrames(10),
	)
	out = buffer.String()
	for _, want := range []string{"s.go:2", "main.foo", "print boom"} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintError with stack option output missing %q:\n%s", want, out)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "╭") && len([]rune(line)) != 80 {
			t.Errorf("panel width = %d, want 80: %q", len([]rune(line)), line)
		}
	}
}

func TestPromptErrorsAndHelpers(t *testing.T) {
	promptErr := &promptpkg.PromptError{Message: "bad prompt"}
	if promptErr.Error() != "bad prompt" {
		t.Fatalf("PromptError.Error() = %q", promptErr.Error())
	}
	var asError error = promptErr
	if asError.Error() != "bad prompt" {
		t.Fatalf("PromptError via error = %q", asError.Error())
	}

	textMsg := core.NewText("from text")
	valueMsg := core.NewText("by value")
	invalidCases := []struct {
		name     string
		message  any
		wantErr  string
		wantShow string
	}{
		{"string", "[bold]bad[/bold]", "[bold]bad[/bold]", "bad\n"},
		{"nil", nil, "", "\n"},
		{"text pointer", textMsg, "from text", "from text\n"},
		{"text value", *valueMsg, "by value", "by value\n"},
		{"number", 42, "42", "42\n"},
	}
	console, _ := uiTestConsole()
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			invalid := promptpkg.NewInvalidResponse(tc.message)
			if invalid.Error() != tc.wantErr {
				t.Fatalf("Error() = %q, want %q", invalid.Error(), tc.wantErr)
			}
			if got := console.Capture(func() { console.Print(invalid) }); got != tc.wantShow {
				t.Fatalf("rendered = %q, want %q", got, tc.wantShow)
			}
		})
	}
	// A nil *Text message is handled as empty.
	if got := (&promptpkg.InvalidResponse{Message: (*core.Text)(nil)}).Error(); got != "" {
		t.Fatalf("nil *Text Error() = %q", got)
	}

	// promptText conversion.
	if got := promptpkg.PromptText(nil); got == nil || got.Plain() != "" {
		t.Fatalf("promptText(nil) = %+v", got)
	}
	if got := promptpkg.PromptText("[red]x[/red]"); got.Plain() != "x" {
		t.Fatalf("promptText markup = %q", got.Plain())
	}
	if got := promptpkg.PromptText("plain"); got.Plain() != "plain" {
		t.Fatalf("promptText string = %q", got.Plain())
	}
	pointerText := core.NewText("pointer")
	if got := promptpkg.PromptText(pointerText); got != pointerText {
		t.Fatal("promptText(*Text) should return the same pointer")
	}
	valueText := core.NewText("value")
	converted := promptpkg.PromptText(*valueText)
	if converted == valueText || converted.Plain() != "value" {
		t.Fatalf("promptText(Text) = %+v", converted)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("promptText with unsupported type should panic")
			}
		}()
		promptpkg.PromptText(123)
	}()

	// promptDefaultString formatting mirrors Python str() for scalars.
	defaultCases := []struct {
		value any
		want  string
	}{
		{nil, "None"},
		{"text", "text"},
		{true, "True"},
		{false, "False"},
		{float64(1.5), "1.5"},
		{float32(2.25), "2.25"},
		{7, "7"},
	}
	for _, tc := range defaultCases {
		if got := promptpkg.PromptDefaultString(tc.value); got != tc.want {
			t.Errorf("promptDefaultString(%#v) = %q, want %q", tc.value, got, tc.want)
		}
	}

	// promptBoolResponse conversions.
	boolCases := []struct {
		input   string
		want    any
		wantErr bool
	}{
		{"true", true, false},
		{"TRUE", true, false},
		{"1", true, false},
		{"false", false, false},
		{"0", false, false},
		{"yes", nil, true},
	}
	for _, tc := range boolCases {
		got, err := promptpkg.PromptBoolResponse(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("promptBoolResponse(%q) did not error", tc.input)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("promptBoolResponse(%q) = %v, %v; want %v", tc.input, got, err, tc.want)
		}
	}

	// Password probes trim the trailing newline from injected input.
	passwordConsole, buffer := uiTestConsole()
	passwordPrompt := promptpkg.NewPrompt("secret", promptpkg.WithPromptConsole(passwordConsole), promptpkg.WithPromptPassword(true))
	if !passwordPrompt.Password {
		t.Fatal("WithPromptPassword did not set Password")
	}
	answer, err := passwordPrompt.Ask(promptpkg.WithAskStream(strings.NewReader("hunter2\n")))
	if err != nil {
		t.Fatal(err)
	}
	if answer != "hunter2" {
		t.Fatalf("password answer = %q", answer)
	}
	if got := buffer.String(); got != "secret: " {
		t.Fatalf("password prompt output = %q", got)
	}
}

func TestTracebackRenderableMeasures(t *testing.T) {
	console, _ := uiTestConsole(consolepkg.WithWidth(80))
	options := console.Options()
	segments := traceback.TracebackSegments{
		{Text: "abcd"},
		{Text: "\n"},
		{Text: "xy"},
	}
	if got := segments.Measure(console, options); got != (core.Measurement{Minimum: 4, Maximum: 4}) {
		t.Fatalf("segments measure = %+v", got)
	}
	narrow := options
	narrow.MaxWidth = 2
	if got := segments.Measure(console, narrow); got != (core.Measurement{Minimum: 2, Maximum: 2}) {
		t.Fatalf("narrow segments measure = %+v", got)
	}
	if got := (traceback.TracebackSegments{}).Measure(console, options); got != (core.Measurement{Minimum: 0, Maximum: 0}) {
		t.Fatalf("empty segments measure = %+v", got)
	}
}

func tracebackTokensText(tokens []traceback.TracebackToken) string {
	var builder strings.Builder
	for _, token := range tokens {
		builder.WriteString(token.Text)
	}
	return builder.String()
}

type tracebackTokenExpect struct {
	text string
	typ  string
}

func assertTracebackTokens(t *testing.T, lexer, code string, expects []tracebackTokenExpect) {
	t.Helper()
	tokens := traceback.TracebackTokenize(lexer, code)
	if got := tracebackTokensText(tokens); got != code {
		t.Fatalf("%s tokens do not reconstruct input:\n got %q\nwant %q", lexer, got, code)
	}
	for _, expect := range expects {
		found := false
		matched := false
		var actual []string
		for _, token := range tokens {
			if token.Text == expect.text {
				found = true
				actual = append(actual, token.Type)
				if token.Type == expect.typ {
					matched = true
					break
				}
			}
		}
		if !found {
			t.Errorf("%s tokens missing %q (token types: %v)", lexer, expect.text, tokens)
		} else if !matched {
			t.Errorf("%s token %q types = %v, want %q", lexer, expect.text, actual, expect.typ)
		}
	}
}

func TestTracebackTokenizePythonCoverage(t *testing.T) {
	assertTracebackTokens(t, "python", "#!/usr/bin/env python\n# comment\nx = 1\n", []tracebackTokenExpect{
		{"#!/usr/bin/env python", "Token.Comment.Hashbang"},
		{"# comment", "Token.Comment.Single"},
		{"x", "Token.Name"},
		{"=", "Token.Operator"},
		{"1", "Token.Literal.Number.Integer"},
	})
	assertTracebackTokens(t, "python", "def f():\n    \"\"\"Doc\n    string\"\"\"\n    return x\n", []tracebackTokenExpect{
		{"def", "Token.Keyword"},
		{"f", "Token.Name.Function"},
		{"\"\"\"Doc\n    string\"\"\"", "Token.Literal.String.Doc"},
		{"return", "Token.Keyword"},
	})
	assertTracebackTokens(t, "python", "r\"\"\"raw doc\"\"\"\n", []tracebackTokenExpect{
		{"r", "Token.Literal.String.Affix"},
		{"\"\"\"raw doc\"\"\"", "Token.Literal.String.Doc"},
	})
	assertTracebackTokens(t, "python", "def __init__(): pass\nclass Bar: pass\n", []tracebackTokenExpect{
		{"__init__", "Token.Name.Function.Magic"},
		{"pass", "Token.Keyword"},
		{"class", "Token.Keyword"},
		{"Bar", "Token.Name.Class"},
	})
	pyImports := "from .sub import pkg as alias\nimport os, sys as system\nfrom x import None as n\n"
	assertTracebackTokens(t, "python", pyImports, []tracebackTokenExpect{
		{"from", "Token.Keyword.Namespace"},
		{".", "Token.Name.Namespace"},
		{"sub", "Token.Name.Namespace"},
		{"import", "Token.Keyword.Namespace"},
		{"pkg", "Token.Name"},
		{"as", "Token.Keyword"},
		{"alias", "Token.Name"},
		{"os", "Token.Name.Namespace"},
		{",", "Token.Operator"},
		{"sys", "Token.Name.Namespace"},
		{"system", "Token.Name.Namespace"},
		{"None", "Token.Keyword.Constant"},
	})
	assertTracebackTokens(t, "python", "yield from xs\nyield x\n", []tracebackTokenExpect{
		{"yield from", "Token.Keyword"},
		{"xs", "Token.Name"},
		{"yield", "Token.Keyword"},
	})
	assertTracebackTokens(t, "python", "def _():\n    yield   from xs\n", []tracebackTokenExpect{
		{"_", "Token.Name.Function"},
		{"yield   from", "Token.Keyword"},
	})
	assertTracebackTokens(t, "python", "match x:\n    case _:\n        pass\n", []tracebackTokenExpect{
		{"match", "Token.Keyword"},
		{"case", "Token.Keyword"},
		{"_", "Token.Keyword"},
	})
	assertTracebackTokens(t, "python", "match = 1\ncase: int\nmatch if x:\n", []tracebackTokenExpect{
		{"match", "Token.Name"},
		{"case", "Token.Name"},
	})
	assertTracebackTokens(t, "python", "@dec.method\n@\n", []tracebackTokenExpect{
		{"@dec", "Token.Name.Decorator"},
		{".", "Token.Operator"},
		{"method", "Token.Name"},
		{"@", "Token.Operator"},
	})
	assertTracebackTokens(t, "python", "x = $ ` \n", []tracebackTokenExpect{
		{"$", "Token.Error"},
		{"`", "Token.Error"},
	})
	// A backslash at end of line is a line continuation.
	assertTracebackTokens(t, "python", "x = 1 + \\\n    2\n", []tracebackTokenExpect{
		{"\\\n", "Token.Text"},
	})
	// A lone backslash is plain text.
	assertTracebackTokens(t, "python", "x = \\ y\n", []tracebackTokenExpect{
		{"\\", "Token.Text"},
	})

	pyNumbers := "a = 0xDEAD_BEEF\nb = 0b1010_0101\nc = 0o755\nd = 1_000\ne = 1.5\nf = .5\ng = 1e10\nh = 1E-3\ni = 1e3j\nm = 1.2e+3j\nn = 2j\nk = 0xZZ\nl = 1_\n"
	assertTracebackTokens(t, "python", pyNumbers, []tracebackTokenExpect{
		{"0xDEAD_BEEF", "Token.Literal.Number.Hex"},
		{"0b1010_0101", "Token.Literal.Number.Bin"},
		{"0o755", "Token.Literal.Number.Oct"},
		{"1_000", "Token.Literal.Number.Integer"},
		{"1.5", "Token.Literal.Number.Float"},
		{".5", "Token.Literal.Number.Float"},
		{"1e10", "Token.Literal.Number.Float"},
		{"1E-3", "Token.Literal.Number.Float"},
		{"1e3j", "Token.Literal.Number.Float"},
		{"1.2e+3", "Token.Literal.Number.Float"},
		{"2", "Token.Literal.Number.Integer"},
		{"0", "Token.Literal.Number.Integer"},
	})
	// Pygments splits imaginary integer and dotted float literals: the "j"
	// suffix is only part of exponent-only floats.
	assertTracebackTokens(t, "python", "2j", []tracebackTokenExpect{
		{"2", "Token.Literal.Number.Integer"},
		{"j", "Token.Name"},
	})
	assertTracebackTokens(t, "python", "2J", []tracebackTokenExpect{
		{"2", "Token.Literal.Number.Integer"},
		{"J", "Token.Name"},
	})
	assertTracebackTokens(t, "python", "1.2j", []tracebackTokenExpect{
		{"1.2", "Token.Literal.Number.Float"},
		{"j", "Token.Name"},
	})
	assertTracebackTokens(t, "python", "1e3J", []tracebackTokenExpect{
		{"1e3", "Token.Literal.Number.Float"},
		{"J", "Token.Name"},
	})
	for _, snippet := range []string{
		"a = 0x\n", "a = 0b\n", "a = 0o\n", "a = 0x_\n", "a = 1.e5\n", "a = 1e+\n", "a = .e5\n",
	} {
		tokens := traceback.TracebackTokenize("python", snippet)
		if got := tracebackTokensText(tokens); got != snippet {
			t.Errorf("edge number %q reconstructed as %q", snippet, got)
		}
	}

	pyStrings := `a = "\a\b\f\n\r\t\v\'\"\\\x41\u1234\U0001F600\N{SNOWMAN}\101\q"
b = '\n'
c = r"\n"
d = f"hi {x!r:>3} {{lit}} } {"
e = rf"raw{x}"
f = b"bytes"
g = rb'raw'
h = F"upper{x}"
i = R'raw'
j = """multi
line"""
q = """line\
next"""
r = """a\"b"""
s = "%s {x} {{y}}"
t = 'short \x4 \u12 \U123 \N{ABC'
u = "abc
v = """unterminated
`
	assertTracebackTokens(t, "python", pyStrings, []tracebackTokenExpect{
		{"\\a", "Token.Literal.String.Escape"},
		{"\\x41", "Token.Literal.String.Escape"},
		{"\\u1234", "Token.Literal.String.Escape"},
		{"\\U0001F600", "Token.Literal.String.Escape"},
		{"\\N{SNOWMAN}", "Token.Literal.String.Escape"},
		{"\\101", "Token.Literal.String.Escape"},
		{"\\q", "Token.Literal.String.Escape"},
		{"\\n", "Token.Literal.String.Escape"},
		{"r", "Token.Literal.String.Affix"},
		{"rf", "Token.Literal.String.Affix"},
		{"rb", "Token.Literal.String.Affix"},
		{"F", "Token.Literal.String.Affix"},
		{"R", "Token.Literal.String.Affix"},
		{"{{", "Token.Literal.String.Escape"},
		{"}}", "Token.Literal.String.Escape"},
		{"{", "Token.Literal.String.Interpol"},
		{"}", "Token.Literal.String.Interpol"},
		{"\\\n", "Token.Literal.String.Escape"},
		{"%", "Token.Literal.String.Double"},
	})
	for _, snippet := range []string{
		"x = \"\"\"a\"\"\"\n",
		"x = r\"\"\"doc\\\"\"\"\n",
		"x = f\"{a + {b}}\"\n",
		"x = f\"{a\n",
		"x = 'unterminated\n",
		"x = b'' + rb\"x\" + br'x' + fr\"x\" + rt\"x\" + tr\"x\"\n",
		"x = u\"x\" + B\"x\" + t\"x\"\n",
		"x = f\"{{{{x}}}}\"\n",
		"def f():\nmatch _:\n    case 1:\n        pass\nx = match(1)\n",
	} {
		tokens := traceback.TracebackTokenize("python", snippet)
		if got := tracebackTokensText(tokens); got != snippet {
			t.Errorf("string edge %q reconstructed as %q", snippet, got)
		}
	}
}

func TestTracebackTokenizeGoCoverage(t *testing.T) {
	goSource := "package main\n" +
		"import \"fmt\"\n" +
		"// line comment\n" +
		"/* block\ncomment */\n" +
		"const (\n" +
		"\tA = 0x1F + 0b1010 + 0o755 + 0755 + 1_000 + 1.5 + .5 + 1e3 + 1E-3 + 2i + 2.5i + 0xZZ + 09\n" +
		"\tB = 1 << 3 >> 1 &^ 2\n" +
		")\n" +
		"var x = 1; x += 2; x++; x--; x <<= 1; x >>= 1\n" +
		"var s = \"str\\n\" + `raw\nstring` + 'a' + '\\n' + '\\x41' + '\\101' + '\\u1234' + '\\U0001F600' + '\\q' + 'ab' + ''\n" +
		"func main() {\n" +
		"\tprintln(len(\"x\"), true, false, nil, iota, int(1), string(65))\n" +
		"\t\\\n" +
		"\t@\n" +
		"}\n" +
		"...\n"
	assertTracebackTokens(t, "go", goSource, []tracebackTokenExpect{
		{"package", "Token.Keyword.Namespace"},
		{"main", "Token.Name.Other"},
		{"import", "Token.Keyword.Namespace"},
		{"\"fmt\"", "Token.Literal.String"},
		{"// line comment", "Token.Comment.Single"},
		{"/* block\ncomment */", "Token.Comment.Multiline"},
		{"const", "Token.Keyword.Declaration"},
		{"0x1F", "Token.Literal.Number.Hex"},
		{"0b1010", "Token.Literal.Number.Bin"},
		{"0o755", "Token.Literal.Number.Oct"},
		{"0755", "Token.Literal.Number.Oct"},
		{"1_000", "Token.Literal.Number.Integer"},
		{"1.5", "Token.Literal.Number.Float"},
		{".5", "Token.Literal.Number.Float"},
		{"1e3", "Token.Literal.Number.Float"},
		{"1E-3", "Token.Literal.Number.Float"},
		{"2i", "Token.Literal.Number"},
		{"2.5i", "Token.Literal.Number"},
		{"<<", "Token.Operator"},
		{"&^", "Token.Operator"},
		{"...", "Token.Punctuation"},
		{"`raw\nstring`", "Token.Literal.String"},
		{"'a'", "Token.Literal.String.Char"},
		{"'\\n'", "Token.Literal.String.Char"},
		{"'\\x41'", "Token.Literal.String.Char"},
		{"'\\101'", "Token.Literal.String.Char"},
		{"'\\u1234'", "Token.Literal.String.Char"},
		{"'\\U0001F600'", "Token.Literal.String.Char"},
		{"println", "Token.Name.Builtin"},
		{"len", "Token.Name.Builtin"},
		{"true", "Token.Keyword.Constant"},
		{"false", "Token.Keyword.Constant"},
		{"nil", "Token.Keyword.Constant"},
		{"iota", "Token.Keyword.Constant"},
		{"int", "Token.Keyword.Type"},
		{"string", "Token.Keyword.Type"},
		{"\\", "Token.Text"},
		{"@", "Token.Error"},
	})
	for _, snippet := range []string{
		"x = '\\q'\n", "x = 'ab'\n", "x = ''\n", "x = '\\x4'\n", "x = '\\u12'\n", "x = '\\U12'\n",
		"x = '\\\n", "x = '", "x = \"unterminated\n", "x = `unterminated\n", "x = 1.\n",
		"x = 0b\n", "x = 0o\n", "x = 0x\n", "x = 1e+\n", "x = .e\n", "x = 0_\n",
	} {
		tokens := traceback.TracebackTokenize("go", snippet)
		if got := tracebackTokensText(tokens); got != snippet {
			t.Errorf("go edge %q reconstructed as %q", snippet, got)
		}
	}
	// Lexer aliases and the plain-text fallback.
	if got := traceback.TracebackTokenize("golang", "x := 1\n"); len(got) == 0 || tracebackTokensText(got) != "x := 1\n" {
		t.Fatalf("golang alias tokens = %+v", got)
	}
	for _, alias := range []string{"py", "py3", "cython", "pyrex"} {
		tokens := traceback.TracebackTokenize(alias, "def f(): pass\n")
		if tracebackTokensText(tokens) != "def f(): pass\n" {
			t.Errorf("%s tokens = %+v", alias, tokens)
		}
	}
	plain := traceback.TracebackTokenize("text", "not code")
	if len(plain) != 1 || plain[0].Type != "Token.Text" || plain[0].Text != "not code" {
		t.Fatalf("text tokens = %+v", plain)
	}
	if tokens := traceback.TracebackTokenize("python", ""); len(tokens) != 0 {
		t.Fatalf("empty python tokens = %+v", tokens)
	}
}

func TestTracebackErrorHelpers(t *testing.T) {
	if filename, lineno := traceback.TracebackSplitFileLine("C:/proj/main.go:42"); filename != "C:/proj/main.go" || lineno != 42 {
		t.Fatalf("split file line = %q, %d", filename, lineno)
	}
	if filename, lineno := traceback.TracebackSplitFileLine("no-colon"); filename != "no-colon" || lineno != 0 {
		t.Fatalf("split file line no colon = %q, %d", filename, lineno)
	}
	if filename, lineno := traceback.TracebackSplitFileLine("file:abc"); filename != "file:abc" || lineno != 0 {
		t.Fatalf("split file line bad number = %q, %d", filename, lineno)
	}

	if traceback.TracebackFileExists("") {
		t.Fatal("empty filename should not exist")
	}
	if !traceback.TracebackFileExists("ui_test.go") {
		t.Fatal("ui_test.go should exist")
	}
	if traceback.TracebackFileExists("does-not-exist.ui") {
		t.Fatal("missing file should not exist")
	}

	ranges := traceback.TracebackIterSyntaxLines(syntaxpkg.SyntaxPosition{Line: 5, Column: 2}, syntaxpkg.SyntaxPosition{Line: 5, Column: 7})
	if len(ranges) != 1 || ranges[0] != (traceback.SyntaxLineColumns{Line: 5, Column1: 2, Column2: 7}) {
		t.Fatalf("same-line ranges = %+v", ranges)
	}
	ranges = traceback.TracebackIterSyntaxLines(syntaxpkg.SyntaxPosition{Line: 5, Column: 2}, syntaxpkg.SyntaxPosition{Line: 7, Column: 4})
	wantRanges := []traceback.SyntaxLineColumns{{Line: 5, Column1: 2, Column2: -1}, {Line: 6, Column1: 0, Column2: -1}, {Line: 7, Column1: 0, Column2: 4}}
	if !reflect.DeepEqual(ranges, wantRanges) {
		t.Fatalf("multi-line ranges = %+v, want %+v", ranges, wantRanges)
	}

	offsets := []int{0, 4, 7, 8}
	if got, ok := traceback.TracebackCodeIndex(offsets, syntaxpkg.SyntaxPosition{Line: 2, Column: 1}); !ok || got != 5 {
		t.Fatalf("code index = %d, %v", got, ok)
	}
	if got, ok := traceback.TracebackCodeIndex(offsets, syntaxpkg.SyntaxPosition{Line: 2, Column: 99}); !ok || got != 6 {
		t.Fatalf("clamped code index = %d, %v", got, ok)
	}
	if got, ok := traceback.TracebackCodeIndex(offsets, syntaxpkg.SyntaxPosition{Line: 2, Column: -3}); !ok || got != 4 {
		t.Fatalf("negative code index = %d, %v", got, ok)
	}
	if _, ok := traceback.TracebackCodeIndex(offsets, syntaxpkg.SyntaxPosition{Line: 0, Column: 0}); ok {
		t.Fatal("line 0 should be invalid")
	}
	if _, ok := traceback.TracebackCodeIndex(offsets, syntaxpkg.SyntaxPosition{Line: 9, Column: 0}); ok {
		t.Fatal("line out of bounds should be invalid")
	}

	tabCases := []struct {
		text string
		size int
		want string
	}{
		{"a\tb", 4, "a   b"},
		{"\t", 4, "    "},
		{"ab\tc", 4, "ab  c"},
		{"a\n\tb", 4, "a\n    b"},
		{"a\tb", 0, "a       b"},
		{"abc", 4, "abc"},
		{"a\r\tb", 4, "a\r    b"},
	}
	for _, tc := range tabCases {
		if got := traceback.TracebackExpandTabs(tc.text, tc.size); got != tc.want {
			t.Errorf("expandTabs(%q, %d) = %q, want %q", tc.text, tc.size, got, tc.want)
		}
	}
}

func TestTracebackReadLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	content := "one\r\ntwo\rthree\nfour"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, ok := traceback.TracebackReadLines(path)
	if !ok {
		t.Fatal("read lines failed")
	}
	want := []string{"one\n", "two\n", "three\n", "four"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	emptyPath := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	emptyLines, ok := traceback.TracebackReadLines(emptyPath)
	if !ok || len(emptyLines) != 0 {
		t.Fatalf("empty lines = %#v, %v", emptyLines, ok)
	}
	if _, ok := traceback.TracebackReadLines(filepath.Join(dir, "missing.txt")); ok {
		t.Fatal("missing file should fail")
	}
}

func TestTracebackSyntaxRenderEdgePaths(t *testing.T) {
	console, _ := uiTestConsole(consolepkg.WithWidth(50))
	options := console.Options()

	// Line range entirely past the end of the code renders nothing.
	empty := &traceback.TracebackSyntax{
		Code: "a\nb\n", Lexer: "text", LineNumbers: true, StartLine: 1,
		LineRange: &traceback.TracebackLineRange{Start: 10, End: 12},
	}
	if segments := empty.Render(console, options); len(segments) != 0 {
		t.Fatalf("out-of-range lines rendered %+v", segments)
	}

	// Line numbers disabled renders plain code.
	codeWidth := 20
	plain := &traceback.TracebackSyntax{Code: "abc\ndef\n", Lexer: "text", CodeWidth: &codeWidth}
	segments := plain.Render(console, options)
	var builder strings.Builder
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	if !strings.Contains(builder.String(), "abc") || !strings.Contains(builder.String(), "def") {
		t.Fatalf("no-line-numbers render = %q", builder.String())
	}

	// Legacy Windows uses "> " as the highlight pointer.
	legacyConsole, _ := uiTestConsole(consolepkg.WithWidth(50), consolepkg.WithLegacyWindows(true))
	legacyOptions := legacyConsole.Options()
	highlight := &traceback.TracebackSyntax{
		Code: "a\nb\n", Lexer: "text", LineNumbers: true, StartLine: 1,
		HighlightLines: map[int]bool{2: true},
	}
	segments = highlight.Render(legacyConsole, legacyOptions)
	builder.Reset()
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	rendered := builder.String()
	if !strings.Contains(rendered, "> ") || strings.Contains(rendered, "❱") {
		t.Fatalf("legacy windows render = %q", rendered)
	}

	// Word wrap and indent guides on a tabbed snippet.
	wrapWidth := 12
	tabbed := &traceback.TracebackSyntax{
		Code: "if x:\n\treturn y\n", Lexer: "python", LineNumbers: true, StartLine: 1,
		CodeWidth: &wrapWidth, TabSize: 4, WordWrap: true, IndentGuides: true,
		HighlightLines: map[int]bool{2: true},
	}
	segments = tabbed.Render(console, options)
	builder.Reset()
	for _, segment := range segments {
		builder.WriteString(segment.Text)
	}
	if got := builder.String(); !strings.Contains(got, "return") {
		t.Fatalf("tabbed render = %q", got)
	}

	// A stylized range outside the code is ignored without panicking.
	stylized := &traceback.TracebackSyntax{Code: "abc\n", Lexer: "text", LineNumbers: true, StartLine: 1}
	stylized.StylizeRange("bold", syntaxpkg.SyntaxPosition{Line: 1, Column: 0}, syntaxpkg.SyntaxPosition{Line: 1, Column: 2}, false)
	stylized.StylizeRange("bold", syntaxpkg.SyntaxPosition{Line: 99, Column: 0}, syntaxpkg.SyntaxPosition{Line: 99, Column: 2}, false)
	stylized.StylizeRange("bold", syntaxpkg.SyntaxPosition{Line: 1, Column: 1}, syntaxpkg.SyntaxPosition{Line: 1, Column: 1}, true)
	if segments := stylized.Render(console, options); len(segments) == 0 {
		t.Fatal("stylized render produced no segments")
	}
}

type uiValueError struct {
	parts []string
}

func (e uiValueError) Error() string { return strings.Join(e.parts, ",") }

func (e uiValueError) Unwrap() error { return e }

func TestTracebackNonComparableAndDuplicateErrors(t *testing.T) {
	// Non-comparable error values (structs containing a slice) that unwrap to
	// themselves are detected as cycles and do not loop.
	trace := traceback.ExtractError(uiValueError{parts: []string{"a", "b"}})
	if trace == nil {
		t.Fatal("ExtractError returned nil for self-unwrapping error")
	}
	if !strings.Contains(trace.Message, "a,b") {
		t.Fatalf("self-unwrapping message = %q", trace.Message)
	}

	// Duplicate errors inside errors.Join are rendered without looping or
	// duplicating identical causes.
	child := errors.New("duplicate")
	joined := errors.Join(child, child)
	trace = traceback.ExtractError(joined)
	if trace == nil {
		t.Fatal("ExtractError returned nil for joined errors")
	}
	if len(trace.Causes) < 1 || len(trace.Causes) > 2 {
		t.Fatalf("duplicate join causes = %d, want 1 or 2", len(trace.Causes))
	}
	for _, cause := range trace.Causes {
		if !strings.Contains(cause.Message, "duplicate") {
			t.Fatalf("duplicate join cause = %+v", cause)
		}
	}
}
