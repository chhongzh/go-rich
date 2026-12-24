package rich

// Port of rich/status.py.
//
// Status displays a status renderable with an animated spinner, backed by a
// [Live] display.

// Status displays a status indicator with a spinner animation. It mirrors
// rich.status.Status.
//
// Use [Console.Status] or [NewStatus] to construct one, then [Status.Start] and
// [Status.Stop] (or [Status.Enter] and [Status.Exit]) around the work.
type Status struct {
	// Status is the renderable displayed next to the spinner.
	Status RenderableType
	// SpinnerStyle is the style of the spinner animation (default
	// "status.spinner").
	SpinnerStyle StyleType
	// Speed is the speed factor for the spinner animation (default 1.0).
	Speed float64

	spinner *Spinner
	live    *Live
}

// StatusOption configures a [Status] created with [NewStatus] or
// [Console.Status].
type StatusOption func(*statusOptions)

type statusOptions struct {
	console          *Console
	spinner          string
	spinnerStyle     StyleType
	speed            float64
	refreshPerSecond float64
}

// WithStatusConsole sets the console used by the status.
func WithStatusConsole(console *Console) StatusOption {
	return func(options *statusOptions) { options.console = console }
}

// WithStatusSpinner sets the name of the spinner animation (default "dots").
func WithStatusSpinner(spinner string) StatusOption {
	return func(options *statusOptions) { options.spinner = spinner }
}

// WithStatusSpinnerStyle sets the style of the spinner (default
// "status.spinner").
func WithStatusSpinnerStyle(style StyleType) StatusOption {
	return func(options *statusOptions) { options.spinnerStyle = style }
}

// WithStatusSpeed sets the speed factor of the spinner (default 1.0).
func WithStatusSpeed(speed float64) StatusOption {
	return func(options *statusOptions) { options.speed = speed }
}

// WithStatusRefreshPerSecond sets the refresh rate of the status animation
// (default 12.5).
func WithStatusRefreshPerSecond(refreshPerSecond float64) StatusOption {
	return func(options *statusOptions) { options.refreshPerSecond = refreshPerSecond }
}

// NewStatus creates a Status with an optional spinner and console. It mirrors
// rich.status.Status.__init__.
func NewStatus(status RenderableType, opts ...StatusOption) *Status {
	options := statusOptions{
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
	s.spinner = NewSpinner(
		options.spinner,
		WithSpinnerText(status),
		WithSpinnerStyle(s.SpinnerStyle),
		WithSpinnerSpeed(s.Speed),
	)
	s.live = NewLive(
		s.spinner,
		WithLiveConsole(options.console),
		WithLiveRefreshPerSecond(options.refreshPerSecond),
		WithLiveTransient(true),
	)
	return s
}

// Status returns a Status renderable for this console, mirroring
// Console.status. Use [Status.Start] and [Status.Stop] around the work.
func (c *Console) Status(status RenderableType, opts ...StatusOption) *Status {
	all := make([]StatusOption, 0, len(opts)+1)
	all = append(all, opts...)
	// Console.status always binds the status to this console.
	all = append(all, WithStatusConsole(c))
	return NewStatus(status, all...)
}

// Renderable returns the spinner used by the status (Python's renderable
// property).
func (s *Status) Renderable() RenderableType {
	return s.spinner
}

// Console returns the console used by the status.
func (s *Status) Console() *Console {
	if s.live == nil {
		return nil
	}
	return s.live.Console
}

// StatusUpdateOption configures [Status.Update].
type StatusUpdateOption func(*statusUpdateOptions)

type statusUpdateOptions struct {
	spinner      *string
	spinnerStyle StyleType
	speed        *float64
}

// WithStatusUpdateSpinner replaces the spinner animation.
func WithStatusUpdateSpinner(spinner string) StatusUpdateOption {
	return func(options *statusUpdateOptions) {
		value := spinner
		options.spinner = &value
	}
}

// WithStatusUpdateSpinnerStyle replaces the spinner style.
func WithStatusUpdateSpinnerStyle(style StyleType) StatusUpdateOption {
	return func(options *statusUpdateOptions) { options.spinnerStyle = style }
}

// WithStatusUpdateSpeed replaces the spinner speed.
func WithStatusUpdateSpeed(speed float64) StatusUpdateOption {
	return func(options *statusUpdateOptions) {
		value := speed
		options.speed = &value
	}
}

// Update changes the status text and optionally the spinner, mirroring
// Status.update. A nil status leaves the current text unchanged.
func (s *Status) Update(status RenderableType, opts ...StatusUpdateOption) {
	var options statusUpdateOptions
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
		s.spinner = NewSpinner(
			*options.spinner,
			WithSpinnerText(s.Status),
			WithSpinnerStyle(s.SpinnerStyle),
			WithSpinnerSpeed(s.Speed),
		)
		if s.live != nil {
			s.live.Update(s.spinner, true)
		}
		return
	}
	if s.spinner != nil {
		s.spinner.Update(
			WithSpinnerUpdateText(s.Status),
			WithSpinnerUpdateStyle(s.SpinnerStyle),
			WithSpinnerUpdateSpeed(s.Speed),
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
func (s *Status) Render(console *Console, options ConsoleOptions) []Segment {
	if s.spinner == nil {
		return nil
	}
	return s.spinner.Render(console, options)
}

// Measure implements [Measurable] for the status.
func (s *Status) Measure(console *Console, options ConsoleOptions) Measurement {
	if s.spinner == nil {
		return Measurement{}
	}
	return s.spinner.Measure(console, options)
}

var (
	_ Renderable = (*Status)(nil)
	_ Measurable = (*Status)(nil)
)
