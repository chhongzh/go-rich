package rich

// Port of rich/spinner.py.
//
// A Spinner is a renderable that displays an animation frame from the
// [SPINNERS] table, optionally followed by a text or renderable.

import "fmt"

// Spinner renders an animated spinner frame with optional text.
//
// It mirrors rich.spinner.Spinner. Use [NewSpinner] to construct one; an
// unknown spinner name panics with an error (Python raises KeyError).
type Spinner struct {
	// Name is the name of the spinner in [SPINNERS].
	Name string
	// Text is the renderable displayed to the right of the spinner. Strings
	// are parsed as markup when the spinner is constructed or updated.
	Text RenderableType
	// Frames is the sequence of animation frames (a copy of the table entry).
	Frames []string
	// Interval is the time in milliseconds between frames.
	Interval float64
	// StartTime is the time the spinner was first rendered (seconds), or nil
	// before the first render.
	StartTime *float64
	// Style is the style of the spinner animation.
	Style StyleType
	// Speed is the animation speed factor.
	Speed float64
	// FrameNoOffset is the accumulated frame offset used when the speed is
	// changed (Python's frame_no_offset).
	FrameNoOffset float64

	updateSpeed float64
}

// SpinnerOption configures a [Spinner] created with [NewSpinner].
type SpinnerOption func(*spinnerOptions)

type spinnerOptions struct {
	text  RenderableType
	style StyleType
	speed float64
}

// WithSpinnerText sets the renderable displayed to the right of the spinner
// (Python's text argument, default "").
func WithSpinnerText(text RenderableType) SpinnerOption {
	return func(options *spinnerOptions) { options.text = text }
}

// WithSpinnerStyle sets the style of the spinner animation (Python's style
// argument, default nil).
func WithSpinnerStyle(style StyleType) SpinnerOption {
	return func(options *spinnerOptions) { options.style = style }
}

// WithSpinnerSpeed sets the speed factor for the animation (Python's speed
// argument, default 1.0).
func WithSpinnerSpeed(speed float64) SpinnerOption {
	return func(options *spinnerOptions) { options.speed = speed }
}

// NewSpinner creates a spinner from the named animation.
//
// The name must be a key of [SPINNERS]; an unknown name panics, mirroring the
// KeyError raised by rich.spinner.Spinner.
func NewSpinner(name string, opts ...SpinnerOption) *Spinner {
	definition, ok := SPINNERS[name]
	if !ok {
		panic(fmt.Errorf("no spinner called %q", name))
	}
	options := spinnerOptions{speed: 1.0}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return &Spinner{
		Name:     name,
		Text:     spinnerTextValue(options.text),
		Frames:   append([]string(nil), definition.Frames...),
		Interval: definition.Interval,
		Style:    options.style,
		Speed:    options.speed,
	}
}

// spinnerTextValue mirrors Spinner.__init__'s conversion of a string text to
// markup via Text.from_markup.
func spinnerTextValue(text RenderableType) RenderableType {
	if value, ok := text.(string); ok {
		parsed, err := TextFromMarkup(value)
		if err != nil {
			panic(err)
		}
		return parsed
	}
	return text
}

// spinnerTextTruthy reports whether the spinner text is truthy in the Python
// sense (Python's `if not self.text`).
func spinnerTextTruthy(text RenderableType) bool {
	switch value := text.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case *Text:
		return value != nil && value.Bool()
	case Text:
		return value.Bool()
	default:
		return true
	}
}

// Render implements [Renderable]. It renders the spinner at the console's
// current time (Python's __rich_console__).
func (s *Spinner) Render(console *Console, options ConsoleOptions) []Segment {
	if console == nil {
		console = GetConsole()
	}
	now := 0.0
	if console.GetTime != nil {
		now = console.GetTime()
	}
	return console.Render(s.RenderAt(now), &options)
}

// Measure implements [Measurable]. It measures the spinner rendered at time 0,
// mirroring Spinner.__rich_measure__.
func (s *Spinner) Measure(console *Console, options ConsoleOptions) Measurement {
	if console == nil {
		console = GetConsole()
	}
	return Measurement{}.Get(console, options, s.RenderAt(0))
}

// RenderAt returns the renderable for the spinner at the given time (in
// seconds). It mirrors Spinner.render: the result is a [*Text] for the frame
// alone or frame plus text, or a grid-like renderable for non-text
// renderables.
func (s *Spinner) RenderAt(time float64) RenderableType {
	if s.StartTime == nil {
		start := time
		s.StartTime = &start
	}
	frameNo := ((time-*s.StartTime)*s.Speed)/(s.Interval/1000.0) + s.FrameNoOffset

	frameText := ""
	if len(s.Frames) > 0 {
		index := int(frameNo) % len(s.Frames)
		if index < 0 {
			index += len(s.Frames)
		}
		frameText = s.Frames[index]
	}
	style := s.Style
	if !textStyleTruthy(style) {
		style = ""
	}
	frame := NewText(frameText, WithTextStyle(style))

	if s.updateSpeed != 0 {
		s.FrameNoOffset = frameNo
		start := time
		s.StartTime = &start
		s.Speed = s.updateSpeed
		s.updateSpeed = 0
	}

	if !spinnerTextTruthy(s.Text) {
		return frame
	}
	switch value := s.Text.(type) {
	case string, Text, *Text:
		return TextAssemble([]any{frame, " ", value})
	default:
		table := NewTableGrid(WithTablePadding(1))
		table.AddRow(frame, value)
		return table
	}
}

// SpinnerUpdateOption configures [Spinner.Update].
type SpinnerUpdateOption func(*spinnerUpdateOptions)

type spinnerUpdateOptions struct {
	text  RenderableType
	style StyleType
	speed float64
}

// WithSpinnerUpdateText sets the spinner text. Falsy values (nil, "", an empty
// Text) leave the text unchanged, mirroring Spinner.update.
func WithSpinnerUpdateText(text RenderableType) SpinnerUpdateOption {
	return func(options *spinnerUpdateOptions) { options.text = text }
}

// WithSpinnerUpdateStyle sets the spinner style. Falsy values leave the style
// unchanged, mirroring Spinner.update.
func WithSpinnerUpdateStyle(style StyleType) SpinnerUpdateOption {
	return func(options *spinnerUpdateOptions) { options.style = style }
}

// WithSpinnerUpdateSpeed sets the animation speed. A zero speed leaves the
// speed unchanged, mirroring Spinner.update.
func WithSpinnerUpdateSpeed(speed float64) SpinnerUpdateOption {
	return func(options *spinnerUpdateOptions) { options.speed = speed }
}

// Update changes attributes of a spinner after it has been created. It mirrors
// Spinner.update; only truthy values are applied.
func (s *Spinner) Update(opts ...SpinnerUpdateOption) {
	var options spinnerUpdateOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if spinnerTextTruthy(options.text) {
		s.Text = spinnerTextValue(options.text)
	}
	if textStyleTruthy(options.style) {
		s.Style = options.style
	}
	if options.speed != 0 {
		s.updateSpeed = options.speed
	}
}

var (
	_ Renderable = (*Spinner)(nil)
	_ Measurable = (*Spinner)(nil)
)
