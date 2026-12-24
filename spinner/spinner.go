package spinner

import (
	"fmt"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// Spinner renders an animated spinner frame with optional text.
//
// It mirrors rich.spinner.Spinner. Use [NewSpinner] to construct one; an
// unknown spinner name panics with an error (Python raises KeyError).
type Spinner struct {
	// Name is the name of the spinner in [SPINNERS].
	Name string
	// Text is the renderable displayed to the right of the spinner. Strings
	// are parsed as markup when the spinner is constructed or updated.
	Text geometry.RenderableType
	// Frames is the sequence of animation frames (a copy of the table entry).
	Frames []string
	// Interval is the time in milliseconds between frames.
	Interval float64
	// StartTime is the time the spinner was first rendered (seconds), or nil
	// before the first render.
	StartTime *float64
	// Style is the style of the spinner animation.
	Style geometry.StyleType
	// Speed is the animation speed factor.
	Speed float64
	// FrameNoOffset is the accumulated frame offset used when the speed is
	// changed (Python's frame_no_offset).
	FrameNoOffset float64

	updateSpeed float64
}

// SpinnerOption configures a [Spinner] created with [NewSpinner].
//
//nolint:revive // Exported name is part of the public API.
type SpinnerOption func(*SpinnerOptions)

// SpinnerOptions holds the options of a [Spinner].
//
//nolint:revive // Exported name is part of the public API.
type SpinnerOptions struct {
	text  geometry.RenderableType
	style geometry.StyleType
	speed float64
}

// WithSpinnerText sets the renderable displayed to the right of the spinner
// (Python's text argument, default "").
func WithSpinnerText(text geometry.RenderableType) SpinnerOption {
	return func(options *SpinnerOptions) { options.text = text }
}

// WithSpinnerStyle sets the style of the spinner animation (Python's style
// argument, default nil).
func WithSpinnerStyle(style geometry.StyleType) SpinnerOption {
	return func(options *SpinnerOptions) { options.style = style }
}

// WithSpinnerSpeed sets the speed factor for the animation (Python's speed
// argument, default 1.0).
func WithSpinnerSpeed(speed float64) SpinnerOption {
	return func(options *SpinnerOptions) { options.speed = speed }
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
	options := SpinnerOptions{speed: 1.0}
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
func spinnerTextValue(text geometry.RenderableType) geometry.RenderableType {
	if value, ok := text.(string); ok {
		parsed, err := core.TextFromMarkup(value)
		if err != nil {
			panic(err)
		}
		return parsed
	}
	return text
}

// spinnerTextTruthy reports whether the spinner text is truthy in the Python
// sense (Python's `if not self.text`).
func spinnerTextTruthy(text geometry.RenderableType) bool {
	switch value := text.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case *core.Text:
		return value != nil && value.Bool()
	case core.Text:
		return value.Bool()
	default:
		return true
	}
}

// Render implements [Renderable]. It renders the spinner at the console's
// current time (Python's __rich_console__).
func (s *Spinner) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil {
		console = core.GetConsole()
	}
	now := console.GetTimeNow()
	return console.Render(s.RenderAt(now), &options)
}

// Measure implements [Measurable]. It measures the spinner rendered at time 0,
// mirroring Spinner.__rich_measure__.
func (s *Spinner) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	if console == nil {
		console = core.GetConsole()
	}
	return core.Measurement{}.Get(console, options, s.RenderAt(0))
}

// RenderAt returns the renderable for the spinner at the given time (in
// seconds). It mirrors Spinner.render: the result is a [*Text] for the frame
// alone or frame plus text, or a grid-like renderable for non-text
// renderables.
func (s *Spinner) RenderAt(time float64) geometry.RenderableType {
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
	if !core.TextStyleTruthy(style) {
		style = ""
	}
	frame := core.NewText(frameText, core.WithTextStyle(style))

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
	case string, core.Text, *core.Text:
		return core.TextAssemble([]any{frame, " ", value})
	default:
		table := tablepkg.NewTableGrid(tablepkg.WithTablePadding(1))
		table.AddRow(frame, value)
		return table
	}
}

// SpinnerUpdateOption configures [Spinner.Update].
//
//nolint:revive // Exported name is part of the public API.
type SpinnerUpdateOption func(*SpinnerUpdateOptions)

// SpinnerUpdateOptions holds the options of [Spinner.Update].
//
//nolint:revive // Exported name is part of the public API.
type SpinnerUpdateOptions struct {
	text  geometry.RenderableType
	style geometry.StyleType
	speed float64
}

// WithSpinnerUpdateText sets the spinner text. Falsy values (nil, "", an empty
// Text) leave the text unchanged, mirroring Spinner.update.
func WithSpinnerUpdateText(text geometry.RenderableType) SpinnerUpdateOption {
	return func(options *SpinnerUpdateOptions) { options.text = text }
}

// WithSpinnerUpdateStyle sets the spinner style. Falsy values leave the style
// unchanged, mirroring Spinner.update.
func WithSpinnerUpdateStyle(style geometry.StyleType) SpinnerUpdateOption {
	return func(options *SpinnerUpdateOptions) { options.style = style }
}

// WithSpinnerUpdateSpeed sets the animation speed. A zero speed leaves the
// speed unchanged, mirroring Spinner.update.
func WithSpinnerUpdateSpeed(speed float64) SpinnerUpdateOption {
	return func(options *SpinnerUpdateOptions) { options.speed = speed }
}

// Update changes attributes of a spinner after it has been created. It mirrors
// Spinner.update; only truthy values are applied.
func (s *Spinner) Update(opts ...SpinnerUpdateOption) {
	var options SpinnerUpdateOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if spinnerTextTruthy(options.text) {
		s.Text = spinnerTextValue(options.text)
	}
	if core.TextStyleTruthy(options.style) {
		s.Style = options.style
	}
	if options.speed != 0 {
		s.updateSpeed = options.speed
	}
}

var (
	_ core.Renderable = (*Spinner)(nil)
	_ core.Measurable = (*Spinner)(nil)
)
