package prompt

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
)

// PromptError is the base error for prompt related errors. It mirrors
// rich.prompt.PromptError.
type PromptError struct { //nolint:revive // exported name is part of the established public API
	Message string
}

// Error implements the error interface.
func (e *PromptError) Error() string { return e.Message }

// InvalidResponse indicates that a response was invalid. Raise (return) this
// within ProcessResponse to indicate an error and provide an error message. It
// mirrors rich.prompt.InvalidResponse.
//
// Message may be a string (which is parsed as markup when rendered) or a
// *[Text].
type InvalidResponse struct {
	// Message is the error message to display.
	Message any
}

// NewInvalidResponse creates an InvalidResponse with the given message.
func NewInvalidResponse(message any) *InvalidResponse {
	return &InvalidResponse{Message: message}
}

// Error returns the plain text of the error message.
func (e *InvalidResponse) Error() string {
	return promptMessageString(e.Message)
}

// Render implements [core.Renderable], mirroring InvalidResponse.__rich__.
// Strings are parsed as markup (console.print(error, markup=True) in Python).
func (e *InvalidResponse) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil {
		console = consolepkg.GetConsole()
	}
	highlight := consolepkg.GetConsole().Highlight
	if concrete := consolepkg.ConsoleFrom(console); concrete != nil {
		highlight = concrete.Highlight
	}
	message := e.Message
	if value, ok := message.(core.Text); ok {
		message = &value
	}
	text, ok := message.(*core.Text)
	if !ok {
		text = console.RenderStr(
			promptMessageString(message),
			core.WithRenderStrMarkup(true),
			core.WithRenderStrEmoji(true),
			core.WithRenderStrHighlight(highlight),
		)
	}
	return text.Render(console, options)
}

// promptMessageString converts an InvalidResponse message to plain text.
func promptMessageString(message any) string {
	switch value := message.(type) {
	case nil:
		return ""
	case string:
		return value
	case *core.Text:
		if value == nil {
			return ""
		}
		return value.Plain()
	case core.Text:
		return value.Plain()
	default:
		return fmt.Sprint(value)
	}
}

// promptNoDefault is the Go equivalent of Python's Ellipsis sentinel for a
// missing default value.
type promptNoDefaultType struct{}

var PromptNoDefault = promptNoDefaultType{}

// promptDefaultString formats a default value the way Python's str() would
// for the scalar types accepted by prompts.
func PromptDefaultString(value any) string { //nolint:revive // exported name is part of the established public API
	switch typed := value.(type) {
	case nil:
		return "None"
	case string:
		return typed
	case bool:
		if typed {
			return "True"
		}
		return "False"
	case float64:
		return promptFloatString(typed)
	case float32:
		return promptFloatString(float64(typed))
	default:
		return fmt.Sprint(value)
	}
}

// promptFloatString formats a float like Python's str().
func promptFloatString(value float64) string {
	if math.IsNaN(value) {
		return "nan"
	}
	if math.IsInf(value, 1) {
		return "inf"
	}
	if math.IsInf(value, -1) {
		return "-inf"
	}
	text := strconv.FormatFloat(value, 'g', -1, 64)
	if !strings.ContainsAny(text, ".eE") {
		text += ".0"
	}
	return text
}

// PromptOption configures a prompt created with [NewPromptBase], [NewPrompt],
// [NewIntPrompt], [NewFloatPrompt] or [NewConfirm]. It stands in for the
// keyword arguments of PromptBase.__init__.
type PromptOption func(*PromptOptions) //nolint:revive // exported name is part of the established public API

type PromptOptions struct { //nolint:revive // exported name is part of the established public API
	console       *consolepkg.Console
	password      bool
	choices       []string
	hasChoices    bool
	caseSensitive bool
	showDefault   bool
	showChoices   bool
}

// WithPromptConsole sets the console used by the prompt (default the global
// console).
func WithPromptConsole(console *consolepkg.Console) PromptOption {
	return func(options *PromptOptions) { options.console = console }
}

// WithPromptPassword enables password input (default false).
func WithPromptPassword(password bool) PromptOption {
	return func(options *PromptOptions) { options.password = password }
}

// WithPromptChoices sets the list of valid choices (default nil).
func WithPromptChoices(choices ...string) PromptOption {
	return func(options *PromptOptions) {
		options.choices = append([]string(nil), choices...)
		options.hasChoices = true
	}
}

// WithPromptCaseSensitive sets whether choice matching is case-sensitive
// (default true).
func WithPromptCaseSensitive(caseSensitive bool) PromptOption {
	return func(options *PromptOptions) { options.caseSensitive = caseSensitive }
}

// WithPromptShowDefault enables or disables showing the default in the prompt
// (default true).
func WithPromptShowDefault(showDefault bool) PromptOption {
	return func(options *PromptOptions) { options.showDefault = showDefault }
}

// WithPromptShowChoices enables or disables showing choices in the prompt
// (default true).
func WithPromptShowChoices(showChoices bool) PromptOption {
	return func(options *PromptOptions) { options.showChoices = showChoices }
}

// AskOption configures [PromptBase.Ask]. It stands in for the keyword
// arguments of PromptBase.__call__ (and PromptBase.ask).
type AskOption func(*AskOptions)

type AskOptions struct {
	hasDefault bool
	defaultVal any
	stream     io.Reader
}

// WithAskDefault sets the default value returned when the user enters an
// empty response (Python's default argument).
func WithAskDefault(value any) AskOption {
	return func(options *AskOptions) {
		options.hasDefault = true
		options.defaultVal = value
	}
}

// WithAskStream reads input from stream rather than standard input (Python's
// stream argument).
func WithAskStream(stream io.Reader) AskOption {
	return func(options *AskOptions) { options.stream = stream }
}

// PromptBase asks the user for input until a valid response is received. It
// mirrors rich.prompt.PromptBase.
type PromptBase struct { //nolint:revive // exported name is part of the established public API
	// Console is the console used to read and write the prompt.
	Console *consolepkg.Console
	// Prompt is the prompt text.
	Prompt *core.Text
	// Password enables password input.
	Password bool
	// Choices is the list of valid choices, or nil for any value.
	Choices []string
	// CaseSensitive controls choice matching.
	CaseSensitive bool
	// ShowDefault shows the default value in the prompt.
	ShowDefault bool
	// ShowChoices shows the choices in the prompt.
	ShowChoices bool

	// ResponseType converts a stripped response to the prompt's response
	// type. Returning an error triggers an InvalidResponse with
	// ValidateErrorMessage. It mirrors the response_type class attribute.
	ResponseType func(value string) (any, error)
	// ValidateErrorMessage is shown when the response cannot be converted.
	ValidateErrorMessage string
	// IllegalChoiceMessage is shown when the response is not a valid choice.
	IllegalChoiceMessage string
	// PromptSuffix is appended to the prompt (default ": ").
	PromptSuffix string

	// DefaultMatcher reports whether a default value should be displayed in
	// the prompt. It mirrors Python's isinstance(default, (str,
	// response_type)) check. A nil matcher only accepts strings.
	DefaultMatcher func(value any) bool
	// RenderDefaultFunc overrides RenderDefault when non-nil (used by
	// Confirm).
	RenderDefaultFunc func(defaultVal any) *core.Text
	// ProcessResponseFunc overrides ProcessResponse when non-nil (used by
	// Confirm).
	ProcessResponseFunc func(value string) (any, error)
	// PrePromptFunc is called before each prompt (Python's pre_prompt hook).
	PrePromptFunc func()
	// OnValidateErrorFunc overrides OnValidateError when non-nil.
	OnValidateErrorFunc func(value string, err *InvalidResponse)
}

// defaultValidateErrorMessage mirrors PromptBase.validate_error_message.
const defaultValidateErrorMessage = "[prompt.invalid]Please enter a valid value"

// defaultIllegalChoiceMessage mirrors PromptBase.illegal_choice_message.
const defaultIllegalChoiceMessage = "[prompt.invalid.choice]Please select one of the available options"

// promptStringResponse is the default response_type (str).
func promptStringResponse(value string) (any, error) { return value, nil }

// newPromptBase constructs a PromptBase with the given response type and
// validate error message.
func newPromptBase(prompt any, responseType func(string) (any, error), validateErrorMessage string, opts []PromptOption) *PromptBase {
	options := PromptOptions{
		caseSensitive: true,
		showDefault:   true,
		showChoices:   true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	console := options.console
	if console == nil {
		console = consolepkg.GetConsole()
	}
	base := &PromptBase{
		Console:              console,
		Prompt:               PromptText(prompt),
		Password:             options.password,
		CaseSensitive:        options.caseSensitive,
		ShowDefault:          options.showDefault,
		ShowChoices:          options.showChoices,
		ResponseType:         responseType,
		ValidateErrorMessage: validateErrorMessage,
		IllegalChoiceMessage: defaultIllegalChoiceMessage,
		PromptSuffix:         ": ",
	}
	if options.hasChoices {
		base.Choices = options.choices
	}
	return base
}

// promptText converts the prompt argument to a *Text, mirroring
// PromptBase.__init__: strings are parsed as markup with the "prompt" style.
func PromptText(prompt any) *core.Text { //nolint:revive // exported name is part of the established public API
	switch value := prompt.(type) {
	case nil:
		return core.NewText("", core.WithTextStyle("prompt"))
	case string:
		parsed, err := core.TextFromMarkup(value, core.WithTextStyle("prompt"))
		if err != nil {
			panic(err)
		}
		return parsed
	case *core.Text:
		if value == nil {
			return core.NewText("", core.WithTextStyle("prompt"))
		}
		return value
	case core.Text:
		copied := value
		return &copied
	default:
		panic(fmt.Sprintf("rich: unsupported prompt type %T", prompt))
	}
}

// NewPromptBase creates a prompt that returns the response as a string. It
// mirrors rich.prompt.PromptBase.
func NewPromptBase(prompt any, opts ...PromptOption) *PromptBase {
	return newPromptBase(prompt, promptStringResponse, defaultValidateErrorMessage, opts)
}

// Prompt is a prompt that returns a string. It mirrors rich.prompt.Prompt.
type Prompt struct {
	*PromptBase
}

// NewPrompt creates a string prompt. It mirrors rich.prompt.Prompt.
func NewPrompt(prompt any, opts ...PromptOption) *Prompt {
	return &Prompt{PromptBase: newPromptBase(prompt, promptStringResponse, defaultValidateErrorMessage, opts)}
}

// Ask runs the prompt loop and returns the response as a string.
func (p *Prompt) Ask(opts ...AskOption) (string, error) {
	value, err := p.PromptBase.Ask(opts...)
	if err != nil || value == nil {
		return "", err
	}
	result, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("rich: unexpected prompt response type %T", value)
	}
	return result, nil
}

// IntPrompt is a prompt that returns an integer. It mirrors
// rich.prompt.IntPrompt.
type IntPrompt struct {
	*PromptBase
}

// NewIntPrompt creates an integer prompt. It mirrors rich.prompt.IntPrompt.
func NewIntPrompt(prompt any, opts ...PromptOption) *IntPrompt {
	base := newPromptBase(prompt, promptIntResponse, "[prompt.invalid]Please enter a valid integer number", opts)
	base.DefaultMatcher = func(value any) bool {
		switch value.(type) {
		case string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		}
		return false
	}
	return &IntPrompt{PromptBase: base}
}

// Ask runs the prompt loop and returns the response as an int.
func (p *IntPrompt) Ask(opts ...AskOption) (int, error) {
	value, err := p.PromptBase.Ask(opts...)
	if err != nil || value == nil {
		return 0, err
	}
	result, ok := value.(int)
	if !ok {
		return 0, fmt.Errorf("rich: unexpected prompt response type %T", value)
	}
	return result, nil
}

// FloatPrompt is a prompt that returns a float. It mirrors
// rich.prompt.FloatPrompt.
type FloatPrompt struct {
	*PromptBase
}

// NewFloatPrompt creates a float prompt. It mirrors rich.prompt.FloatPrompt.
func NewFloatPrompt(prompt any, opts ...PromptOption) *FloatPrompt {
	base := newPromptBase(prompt, promptFloatResponse, "[prompt.invalid]Please enter a number", opts)
	base.DefaultMatcher = func(value any) bool {
		switch value.(type) {
		case string, float64, float32:
			return true
		}
		return false
	}
	return &FloatPrompt{PromptBase: base}
}

// Ask runs the prompt loop and returns the response as a float64.
func (p *FloatPrompt) Ask(opts ...AskOption) (float64, error) {
	value, err := p.PromptBase.Ask(opts...)
	if err != nil || value == nil {
		return 0, err
	}
	result, ok := value.(float64)
	if !ok {
		return 0, fmt.Errorf("rich: unexpected prompt response type %T", value)
	}
	return result, nil
}

// Confirm is a yes / no confirmation prompt. It mirrors rich.prompt.Confirm.
type Confirm struct {
	*PromptBase
}

// NewConfirm creates a confirmation prompt. It mirrors rich.prompt.Confirm.
func NewConfirm(prompt any, opts ...PromptOption) *Confirm {
	all := make([]PromptOption, 0, len(opts)+1)
	all = append(all, WithPromptChoices("y", "n"))
	all = append(all, opts...)
	base := newPromptBase(prompt, PromptBoolResponse, "[prompt.invalid]Please enter Y or N", all)
	base.DefaultMatcher = func(value any) bool {
		switch value.(type) {
		case string, bool:
			return true
		}
		return false
	}
	base.RenderDefaultFunc = func(defaultVal any) *core.Text {
		yes, no := "y", "n"
		if len(base.Choices) >= 2 {
			yes, no = base.Choices[0], base.Choices[1]
		}
		if core.Truthy(defaultVal) {
			return core.NewText("("+yes+")", core.WithTextStyle("prompt.default"))
		}
		return core.NewText("("+no+")", core.WithTextStyle("prompt.default"))
	}
	base.ProcessResponseFunc = func(value string) (any, error) {
		value = strings.ToLower(strings.TrimSpace(value))
		if !promptContains(base.Choices, value) {
			return nil, &InvalidResponse{Message: base.ValidateErrorMessage}
		}
		if len(base.Choices) == 0 {
			return false, nil
		}
		return value == base.Choices[0], nil
	}
	return &Confirm{PromptBase: base}
}

// Ask runs the prompt loop and returns the answer as a bool.
func (p *Confirm) Ask(opts ...AskOption) (bool, error) {
	value, err := p.PromptBase.Ask(opts...)
	if err != nil || value == nil {
		return false, err
	}
	result, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("rich: unexpected prompt response type %T", value)
	}
	return result, nil
}

// promptBoolResponse is unused as a response_type for Confirm (which overrides
// ProcessResponse) but kept for completeness.
func PromptBoolResponse(value string) (any, error) { //nolint:revive // exported name is part of the established public API
	switch strings.ToLower(value) {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	}
	return nil, errors.New("invalid bool")
}

// promptIntResponse converts a response to an int, mirroring Python's int().
func promptIntResponse(value string) (any, error) {
	cleaned, ok := promptNormalizeNumber(value, false)
	if !ok {
		return nil, errors.New("invalid int")
	}
	parsed, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("rich: invalid integer %q: %w", value, err)
	}
	return int(parsed), nil
}

// promptFloatResponse converts a response to a float64, mirroring Python's
// float().
func promptFloatResponse(value string) (any, error) {
	cleaned, ok := promptNormalizeNumber(value, true)
	if !ok {
		return nil, errors.New("invalid float")
	}
	parsed, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return nil, fmt.Errorf("rich: invalid float %q: %w", value, err)
	}
	return parsed, nil
}

// promptNormalizeNumber validates a numeric string the way Python's int() and
// float() accept it (underscores between digits) and removes the underscores.
func promptNormalizeNumber(value string, allowFloat bool) (string, bool) {
	if value == "" {
		return "", false
	}
	runes := []rune(value)
	isDigit := func(r rune) bool { return r >= '0' && r <= '9' }
	var builder strings.Builder
	for index, r := range runes {
		if r == '_' {
			if index == 0 || index == len(runes)-1 || !isDigit(runes[index-1]) || !isDigit(runes[index+1]) {
				return "", false
			}
			continue
		}
		if isDigit(r) || r == '+' || r == '-' {
			builder.WriteRune(r)
			continue
		}
		if allowFloat && (r == '.' || r == 'e' || r == 'E') {
			builder.WriteRune(r)
			continue
		}
		if allowFloat && (r == 'i' || r == 'I' || r == 'n' || r == 'N' || r == 'f' || r == 'F' || r == 'a' || r == 'A' || r == 't' || r == 'T' || r == 'y' || r == 'Y') {
			builder.WriteRune(r)
			continue
		}
		return "", false
	}
	cleaned := builder.String()
	if cleaned == "" {
		return "", false
	}
	return cleaned, true
}

// RenderDefault turns the supplied default in to a Text instance. It mirrors
// PromptBase.render_default.
func (p *PromptBase) RenderDefault(defaultVal any) *core.Text {
	if p.RenderDefaultFunc != nil {
		return p.RenderDefaultFunc(defaultVal)
	}
	return core.NewText("("+PromptDefaultString(defaultVal)+")", core.WithTextStyle("prompt.default"))
}

// promptMatchesDefault reports whether defaultVal should be shown in the
// prompt.
func (p *PromptBase) promptMatchesDefault(defaultVal any) bool {
	if p.DefaultMatcher != nil {
		return p.DefaultMatcher(defaultVal)
	}
	_, ok := defaultVal.(string)
	return ok
}

// MakePrompt makes the prompt text, including choices, default and suffix. It
// mirrors PromptBase.make_prompt.
//
// Pass promptNoDefault (or nil) when there is no default value. The
// [PromptBase.Ask] method handles the sentinel for you.
func (p *PromptBase) MakePrompt(defaultVal any) *core.Text {
	prompt := p.Prompt.Copy()
	prompt.SetEnd("")

	if p.ShowChoices && len(p.Choices) > 0 {
		choices := "[" + strings.Join(p.Choices, "/") + "]"
		prompt.Append(" ")
		prompt.Append(choices, "prompt.choices")
	}

	if defaultVal != PromptNoDefault && p.ShowDefault && p.promptMatchesDefault(defaultVal) {
		prompt.Append(" ")
		prompt.Append(p.RenderDefault(defaultVal))
	}

	prompt.Append(p.PromptSuffix)
	return prompt
}

// GetInput gets input from the user. It mirrors PromptBase.get_input.
func (p *PromptBase) GetInput(console *consolepkg.Console, prompt geometry.RenderableType, password bool, stream io.Reader) (string, error) {
	if console == nil {
		console = p.Console
	}
	if console == nil {
		console = consolepkg.GetConsole()
	}
	opts := []consolepkg.InputOption{consolepkg.WithInputPassword(password)}
	if stream != nil {
		opts = append(opts, consolepkg.WithInputStream(stream))
	}
	return console.Input(prompt, opts...)
}

// CheckChoice checks whether value is in the list of valid choices. It
// mirrors PromptBase.check_choice and panics if Choices is nil (Python's
// assertion).
func (p *PromptBase) CheckChoice(value string) bool {
	if p.Choices == nil {
		panic("rich: CheckChoice called with nil choices")
	}
	trimmed := strings.TrimSpace(value)
	if p.CaseSensitive {
		return promptContains(p.Choices, trimmed)
	}
	lowered := strings.ToLower(trimmed)
	for _, choice := range p.Choices {
		if strings.ToLower(choice) == lowered {
			return true
		}
	}
	return false
}

// ProcessResponse processes the response from the user, converting it to the
// prompt type. It returns an *[InvalidResponse] error when the value is
// invalid, mirroring PromptBase.process_response.
func (p *PromptBase) ProcessResponse(value string) (any, error) {
	if p.ProcessResponseFunc != nil {
		return p.ProcessResponseFunc(value)
	}
	value = strings.TrimSpace(value)
	returnValue, err := p.ResponseType(value)
	if err != nil {
		return nil, &InvalidResponse{Message: p.ValidateErrorMessage}
	}
	if p.Choices != nil {
		if !p.CheckChoice(value) {
			return nil, &InvalidResponse{Message: p.IllegalChoiceMessage}
		}
		if !p.CaseSensitive {
			// Return the original choice, not the lower case version.
			lowered := strings.ToLower(value)
			for _, choice := range p.Choices {
				if strings.ToLower(choice) == lowered {
					returnValue, _ = p.ResponseType(choice)
					break
				}
			}
		}
	}
	return returnValue, nil
}

// OnValidateError is called to handle a validation error. It mirrors
// PromptBase.on_validate_error: the error message is printed with markup.
func (p *PromptBase) OnValidateError(value string, err *InvalidResponse) {
	if p.OnValidateErrorFunc != nil {
		p.OnValidateErrorFunc(value, err)
		return
	}
	if p.Console != nil {
		p.Console.PrintWith([]any{err}, core.WithPrintMarkup(true))
	}
}

// PrePrompt is a hook to display something before the prompt. It mirrors
// PromptBase.pre_prompt.
func (p *PromptBase) PrePrompt() {
	if p.PrePromptFunc != nil {
		p.PrePromptFunc()
	}
}

// Ask runs the prompt loop with the given options. It mirrors
// PromptBase.__call__ (and PromptBase.ask, with constructor arguments passed
// to the constructor instead).
func (p *PromptBase) Ask(opts ...AskOption) (any, error) {
	var options AskOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	defaultVal := any(PromptNoDefault)
	if options.hasDefault {
		defaultVal = options.defaultVal
	}
	return p.run(defaultVal, options.stream)
}

// Run runs the prompt loop with an explicit default value and input stream. It
// mirrors PromptBase.__call__. Pass nil for stream to read from standard
// input; pass nil for defaultVal when there is no default (use [Ask] with
// [WithAskDefault] if nil is a meaningful default).
func (p *PromptBase) Run(defaultVal any, stream io.Reader) (any, error) {
	if defaultVal == nil {
		defaultVal = PromptNoDefault
	}
	return p.run(defaultVal, stream)
}

// run implements the prompt loop.
func (p *PromptBase) run(defaultVal any, stream io.Reader) (any, error) {
	for {
		p.PrePrompt()
		prompt := p.MakePrompt(defaultVal)
		value, err := p.GetInput(p.Console, prompt, p.Password, stream)
		if err != nil {
			return nil, err
		}
		if value == "" && defaultVal != PromptNoDefault {
			return defaultVal, nil
		}
		returnValue, err := p.ProcessResponse(value)
		if err != nil {
			var invalid *InvalidResponse
			if errors.As(err, &invalid) {
				p.OnValidateError(value, invalid)
				continue
			}
			return nil, err
		}
		return returnValue, nil
	}
}

// Render implements [core.Renderable] by rendering the prompt text (without a
// default). It is a Go convenience; Python's PromptBase is not itself a
// renderable.
func (p *PromptBase) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil && p.Console != nil {
		console = p.Console
	}
	if console == nil {
		console = consolepkg.GetConsole()
	}
	return p.MakePrompt(PromptNoDefault).Render(console, options)
}

// promptContains reports whether values contains target.
func promptContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

var (
	_ core.Renderable = (*InvalidResponse)(nil)
	_ core.Renderable = (*PromptBase)(nil)
	_ error           = (*PromptError)(nil)
	_ error           = (*InvalidResponse)(nil)
)
