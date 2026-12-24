package console

import (
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	livepkg "github.com/chhongzh/go-rich/live"
	spinnerpkg "github.com/chhongzh/go-rich/spinner"
)

// Status displays a status indicator with a spinner animation. It mirrors
// rich.status.Status.
//
// Use [Console.Status] or [NewStatus] to construct one, then [Status.Start] and
// [Status.Stop] (or [Status.Enter] and [Status.Exit]) around the work.
type Status struct {
	// Status is the renderable displayed next to the spinner.
	Status geometry.RenderableType
	// SpinnerStyle is the style of the spinner animation (default
	// "status.spinner").
	SpinnerStyle geometry.StyleType
	// Speed is the speed factor for the spinner animation (default 1.0).
	Speed float64

	spinner *spinnerpkg.Spinner
	live    *livepkg.Live
}

// StatusOption configures a [Status] created with [NewStatus] or
// [Console.Status].
type StatusOption func(*StatusOptions)

type StatusOptions struct {
	console          *Console
	spinner          string
	spinnerStyle     geometry.StyleType
	speed            float64
	refreshPerSecond float64
}

// WithStatusConsole sets the console used by the status.
func WithStatusConsole(console *Console) StatusOption {
	return func(options *StatusOptions) { options.console = console }
}

// WithStatusSpinner sets the name of the spinner animation (default "dots").
func WithStatusSpinner(spinner string) StatusOption {
	return func(options *StatusOptions) { options.spinner = spinner }
}

// WithStatusSpinnerStyle sets the style of the spinner (default
// "status.spinner").
func WithStatusSpinnerStyle(style geometry.StyleType) StatusOption {
	return func(options *StatusOptions) { options.spinnerStyle = style }
}

// WithStatusSpeed sets the speed factor of the spinner (default 1.0).
func WithStatusSpeed(speed float64) StatusOption {
	return func(options *StatusOptions) { options.speed = speed }
}

// WithStatusRefreshPerSecond sets the refresh rate of the status animation
// (default 12.5).
func WithStatusRefreshPerSecond(refreshPerSecond float64) StatusOption {
	return func(options *StatusOptions) { options.refreshPerSecond = refreshPerSecond }
}

// NewStatus creates a Status with an optional spinner and console. It mirrors
// rich.status.Status.__init__.
func NewStatus(status geometry.RenderableType, opts ...StatusOption) *Status {
	options := StatusOptions{
		spinner:          "dots",
		spinnerStyle:     "status.spinner",
		speed:            1.0,
		refreshPerSecond: 12.5,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	s := &Status{
		Status:       status,
		SpinnerStyle: options.spinnerStyle,
		Speed:        options.speed,
	}
	s.spinner = spinnerpkg.NewSpinner(
		options.spinner,
		spinnerpkg.WithSpinnerText(status),
		spinnerpkg.WithSpinnerStyle(s.SpinnerStyle),
		spinnerpkg.WithSpinnerSpeed(s.Speed),
	)
	if options.console == nil {
		options.console = GetConsole()
	}
	s.live = livepkg.NewLive(
		s.spinner,
		livepkg.WithLiveConsole(options.console),
		livepkg.WithLiveRefreshPerSecond(options.refreshPerSecond),
		livepkg.WithLiveTransient(true),
	)
	return s
}

// Status returns a Status renderable for this console, mirroring
// Console.status. Use [Status.Start] and [Status.Stop] around the work.
func (c *Console) Status(status geometry.RenderableType, opts ...StatusOption) *Status {
	all := make([]StatusOption, 0, len(opts)+1)
	all = append(all, opts...)
	// Console.status always binds the status to this console.
	all = append(all, WithStatusConsole(c))
	return NewStatus(status, all...)
}

// Renderable returns the spinner used by the status (Python's renderable
// property).
func (s *Status) Renderable() geometry.RenderableType {
	return s.spinner
}

// Console returns the console used by the status.
func (s *Status) Console() *Console {
	if s.live == nil {
		return nil
	}
	return ConsoleFrom(s.live.Console)
}

// StatusUpdateOption configures [Status.Update].
type StatusUpdateOption func(*StatusUpdateOptions)

type StatusUpdateOptions struct {
	spinner      *string
	spinnerStyle geometry.StyleType
	speed        *float64
}

// WithStatusUpdateSpinner replaces the spinner animation.
func WithStatusUpdateSpinner(spinner string) StatusUpdateOption {
	return func(options *StatusUpdateOptions) {
		value := spinner
		options.spinner = &value
	}
}

// WithStatusUpdateSpinnerStyle replaces the spinner style.
func WithStatusUpdateSpinnerStyle(style geometry.StyleType) StatusUpdateOption {
	return func(options *StatusUpdateOptions) { options.spinnerStyle = style }
}

// WithStatusUpdateSpeed replaces the spinner speed.
func WithStatusUpdateSpeed(speed float64) StatusUpdateOption {
	return func(options *StatusUpdateOptions) {
		value := speed
		options.speed = &value
	}
}

// Update changes the status text and optionally the spinner, mirroring
// Status.update. A nil status leaves the current text unchanged.
func (s *Status) Update(status geometry.RenderableType, opts ...StatusUpdateOption) {
	var options StatusUpdateOptions
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if status != nil {
		s.Status = status
	}
	if options.spinnerStyle != nil {
		s.SpinnerStyle = options.spinnerStyle
	}
	if options.speed != nil {
		s.Speed = *options.speed
	}
	if options.spinner != nil {
		s.spinner = spinnerpkg.NewSpinner(
			*options.spinner,
			spinnerpkg.WithSpinnerText(s.Status),
			spinnerpkg.WithSpinnerStyle(s.SpinnerStyle),
			spinnerpkg.WithSpinnerSpeed(s.Speed),
		)
		if s.live != nil {
			s.live.Update(s.spinner, true)
		}
		return
	}
	if s.spinner != nil {
		s.spinner.Update(
			spinnerpkg.WithSpinnerUpdateText(s.Status),
			spinnerpkg.WithSpinnerUpdateStyle(s.SpinnerStyle),
			spinnerpkg.WithSpinnerUpdateSpeed(s.Speed),
		)
	}
}

// Start starts the status animation, mirroring Status.start.
func (s *Status) Start() {
	if s.live != nil {
		s.live.Start()
	}
}

// Stop stops the status animation, mirroring Status.stop.
func (s *Status) Stop() {
	if s.live != nil {
		s.live.Stop()
	}
}

// Enter starts the status and returns it, mirroring Status.__enter__.
func (s *Status) Enter() *Status {
	s.Start()
	return s
}

// Exit stops the status, mirroring Status.__exit__.
func (s *Status) Exit() {
	s.Stop()
}

// Render implements [Renderable], mirroring Status.__rich__.
func (s *Status) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if s.spinner == nil {
		return nil
	}
	return s.spinner.Render(console, options)
}

// Measure implements [Measurable] for the status.
func (s *Status) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	if s.spinner == nil {
		return core.Measurement{}
	}
	return s.spinner.Measure(console, options)
}

var (
	_ core.Renderable = (*Status)(nil)
	_ core.Measurable = (*Status)(nil)
)
