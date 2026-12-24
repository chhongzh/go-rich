package rich

// Port of rich/live.py.
//
// Live renders an auto-updating live display of any renderable. It installs
// itself as a Console render hook so that every print refreshes the live
// region, and optionally runs a background goroutine which calls Refresh at a
// fixed rate.
//
// Deliberate differences / limitations:
//   - Python redirects sys.stdout / sys.stderr to FileProxy instances while
//     the display is live. Go's os.Stdout cannot be replaced, so the redirect
//     options are accepted and tracked for API compatibility but do not
//     rewrite the process's standard streams.
//   - The Jupyter widget integration (ipywidgets.Output) is not available;
//     Refresh prints the renderable through the console instead.

import (
	"sync"
	"time"
)

// liveRefreshThread is a goroutine that calls refresh() at regular intervals.
// It mirrors rich.live._RefreshThread.
type liveRefreshThread struct {
	live             *Live
	refreshPerSecond float64
	done             chan struct{}
	stopOnce         sync.Once
	wg               sync.WaitGroup
}

// newLiveRefreshThread creates a refresh thread for live.
func newLiveRefreshThread(live *Live, refreshPerSecond float64) *liveRefreshThread {
	return &liveRefreshThread{
		live:             live,
		refreshPerSecond: refreshPerSecond,
		done:             make(chan struct{}),
	}
}

// start launches the refresh goroutine.
func (t *liveRefreshThread) start() {
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		t.run()
	}()
}

// stop signals the goroutine to exit and waits for it to finish.
func (t *liveRefreshThread) stop() {
	t.stopOnce.Do(func() {
		close(t.done)
	})
	t.wg.Wait()
}

// run calls live.Refresh at the configured rate until stopped.
func (t *liveRefreshThread) run() {
	interval := time.Duration(float64(time.Second) / t.refreshPerSecond)
	if interval <= 0 {
		interval = time.Nanosecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-t.done:
			return
		case <-ticker.C:
			select {
			case <-t.done:
				return
			default:
			}
			t.live.Refresh()
		}
	}
}

// Live renders an auto-updating live display of any given renderable. It
// mirrors rich.live.Live.
//
//	renderable (RenderableType, optional): The renderable to live display. Defaults to displaying nothing.
//	console (Console, optional): Optional Console instance. Defaults to an internal Console instance writing to stdout.
//	screen (bool, optional): Enable alternate screen mode. Defaults to false.
//	auto_refresh (bool, optional): Enable auto refresh. If disabled, you will need to call Refresh() or Update() with refresh. Defaults to true.
//	refresh_per_second (float, optional): Number of times per second to refresh the live display. Defaults to 4.
//	transient (bool, optional): Clear the renderable on exit (has no effect when screen=true). Defaults to false.
//	redirect_stdout (bool, optional): Enable redirection of stdout, so print may be used. Defaults to true.
//	redirect_stderr (bool, optional): Enable redirection of stderr. Defaults to true.
//	vertical_overflow (VerticalOverflowMethod, optional): How to handle renderable when it is too tall for the console. Defaults to "ellipsis".
//	get_renderable (func() RenderableType, optional): Optional callable to get renderable. Defaults to nil.
type Live struct {
	// Console is the console the live display writes to.
	Console *Console
	// AutoRefresh enables the background refresh goroutine.
	AutoRefresh bool
	// Transient clears the renderable on exit (has no effect when Screen is true).
	Transient bool
	// RefreshPerSecond is the number of times per second the display refreshes.
	RefreshPerSecond float64
	// VerticalOverflow is how to handle renderables taller than the console.
	VerticalOverflow VerticalOverflowMethod

	mu             sync.Mutex
	renderable     RenderableType
	screen         bool
	altScreen      bool
	redirectStdout bool
	redirectStderr bool
	restoreStdout  any
	restoreStderr  any
	ipyWidget      any
	started        bool
	refreshThread  *liveRefreshThread
	getRenderable  func() RenderableType
	liveRender     *LiveRender
	nested         bool
}

// LiveOption configures a [Live] created with [NewLive].
type LiveOption func(*liveOptions)

// liveOptions carries the arguments of the Live constructor.
type liveOptions struct {
	console          *Console
	screen           bool
	autoRefresh      bool
	refreshPerSecond float64
	transient        bool
	redirectStdout   bool
	redirectStderr   bool
	verticalOverflow VerticalOverflowMethod
	getRenderable    func() RenderableType
}

// WithLiveConsole sets the console the live display writes to (Python's
// console argument). Defaults to the global console.
func WithLiveConsole(console *Console) LiveOption {
	return func(options *liveOptions) { options.console = console }
}

// WithLiveScreen enables alternate screen mode (Python's screen argument).
func WithLiveScreen(screen bool) LiveOption {
	return func(options *liveOptions) { options.screen = screen }
}

// WithLiveAutoRefresh enables or disables automatic refresh (Python's
// auto_refresh argument, default true).
func WithLiveAutoRefresh(autoRefresh bool) LiveOption {
	return func(options *liveOptions) { options.autoRefresh = autoRefresh }
}

// WithLiveRefreshPerSecond sets the refresh rate (Python's refresh_per_second
// argument, default 4).
func WithLiveRefreshPerSecond(refreshPerSecond float64) LiveOption {
	return func(options *liveOptions) { options.refreshPerSecond = refreshPerSecond }
}

// WithLiveTransient clears the renderable on exit (Python's transient
// argument, default false).
func WithLiveTransient(transient bool) LiveOption {
	return func(options *liveOptions) { options.transient = transient }
}

// WithLiveRedirectStdout enables or disables stdout redirection (Python's
// redirect_stdout argument, default true).
func WithLiveRedirectStdout(redirect bool) LiveOption {
	return func(options *liveOptions) { options.redirectStdout = redirect }
}

// WithLiveRedirectStderr enables or disables stderr redirection (Python's
// redirect_stderr argument, default true).
func WithLiveRedirectStderr(redirect bool) LiveOption {
	return func(options *liveOptions) { options.redirectStderr = redirect }
}

// WithLiveVerticalOverflow sets how renderables taller than the console are
// handled (Python's vertical_overflow argument, default "ellipsis").
func WithLiveVerticalOverflow(verticalOverflow VerticalOverflowMethod) LiveOption {
	return func(options *liveOptions) { options.verticalOverflow = verticalOverflow }
}

// WithLiveGetRenderable sets a callable which returns the renderable to
// display (Python's get_renderable argument).
func WithLiveGetRenderable(getRenderable func() RenderableType) LiveOption {
	return func(options *liveOptions) { options.getRenderable = getRenderable }
}

// NewLive creates a Live display for renderable. It mirrors rich.live.Live.
// It panics if refresh_per_second is not greater than zero, mirroring the
// assertion in Python.
func NewLive(renderable RenderableType, opts ...LiveOption) *Live {
	options := liveOptions{
		autoRefresh:      true,
		refreshPerSecond: 4,
		redirectStdout:   true,
		redirectStderr:   true,
		verticalOverflow: VerticalOverflowEllipsis,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if options.refreshPerSecond <= 0 {
		panic("refresh_per_second must be > 0")
	}
	console := options.console
	if console == nil {
		console = GetConsole()
	}
	live := &Live{
		Console:          console,
		AutoRefresh:      options.autoRefresh,
		Transient:        options.screen || options.transient,
		RefreshPerSecond: options.refreshPerSecond,
		VerticalOverflow: options.verticalOverflow,
		renderable:       renderable,
		screen:           options.screen,
		redirectStdout:   options.redirectStdout,
		redirectStderr:   options.redirectStderr,
		getRenderable:    options.getRenderable,
	}
	live.liveRender = NewLiveRender(live.getRenderableLocked(), WithLiveRenderVerticalOverflow(options.verticalOverflow))
	return live
}

// IsStarted reports whether the live display has been started. It mirrors
// Live.is_started.
func (l *Live) IsStarted() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.started
}

// isNested reports whether this live display was nested inside another.
func (l *Live) isNested() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.nested
}

// isAltScreen reports whether alternate screen mode is active.
func (l *Live) isAltScreen() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.altScreen
}

// GetRenderable returns the renderable to display. It mirrors
// Live.get_renderable.
func (l *Live) GetRenderable() RenderableType {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.getRenderableLocked()
}

// getRenderableLocked implements get_renderable; l.mu must be held.
func (l *Live) getRenderableLocked() RenderableType {
	var renderable RenderableType
	if l.getRenderable != nil {
		renderable = l.getRenderable()
	} else {
		renderable = l.renderable
	}
	return liveRenderableOrEmpty(renderable)
}

// liveRenderableOrEmpty implements Python's `renderable or ""`: nil, empty
// strings and empty Text objects become "".
func liveRenderableOrEmpty(renderable RenderableType) RenderableType {
	switch value := renderable.(type) {
	case nil:
		return ""
	case string:
		if value == "" {
			return ""
		}
		return value
	case Text:
		if value.Len() == 0 {
			return ""
		}
		return value
	case *Text:
		if value == nil || value.Len() == 0 {
			return ""
		}
		return value
	}
	return renderable
}

// consoleLiveStack returns a copy of the console's live stack.
func (l *Live) consoleLiveStack() []any {
	c := l.Console
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]any(nil), c.liveStack...)
}

// Renderable returns the renderable that is being displayed. It mirrors
// Live.renderable.
func (l *Live) Renderable() RenderableType {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.renderableValueLocked()
}

// renderableValueLocked implements the renderable property; l.mu must be held.
func (l *Live) renderableValueLocked() RenderableType {
	liveStack := l.consoleLiveStack()
	var renderable RenderableType
	if len(liveStack) > 0 && liveStack[0] == any(l) {
		// The first Live instance will render everything in the Live stack
		renderables := make([]RenderableType, 0, len(liveStack))
		for _, item := range liveStack {
			if live, ok := item.(*Live); ok && live != nil {
				if live == l {
					// Avoid re-locking l.mu (Python's RLock allows this).
					renderables = append(renderables, l.getRenderableLocked())
				} else {
					renderables = append(renderables, live.GetRenderable())
				}
			}
		}
		renderable = NewGroup(renderables...)
	} else {
		renderable = l.getRenderableLocked()
	}
	if l.altScreen {
		return NewScreen(renderable)
	}
	return renderable
}

// Start starts live rendering display. refresh optionally refreshes the
// display immediately. It mirrors Live.start.
func (l *Live) Start(refresh ...bool) {
	doRefresh := len(refresh) > 0 && refresh[0]

	l.mu.Lock()
	if l.started {
		l.mu.Unlock()
		return
	}
	l.started = true
	screen := l.screen
	l.mu.Unlock()

	if !l.Console.SetLive(l) {
		l.mu.Lock()
		l.nested = true
		l.mu.Unlock()
		return
	}

	if screen {
		altScreen := l.Console.SetAltScreen(true)
		l.mu.Lock()
		l.altScreen = altScreen
		l.mu.Unlock()
	}
	l.Console.ShowCursor(false)
	l.enableRedirectIO()
	l.Console.PushRenderHook(l)
	if doRefresh {
		// If refresh fails, stop the display before re-panicking so that the
		// terminal is left in a usable state (Python stops and re-raises).
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					l.Stop()
					panic(recovered)
				}
			}()
			l.Refresh()
		}()
	}
	if l.AutoRefresh {
		l.mu.Lock()
		if l.refreshThread == nil {
			l.refreshThread = newLiveRefreshThread(l, l.RefreshPerSecond)
			l.refreshThread.start()
		}
		l.mu.Unlock()
	}
}

// Stop stops live rendering display. It mirrors Live.stop.
func (l *Live) Stop() {
	l.mu.Lock()
	if !l.started {
		l.mu.Unlock()
		return
	}
	l.started = false
	l.Console.ClearLive()
	if l.nested {
		transient := l.Transient
		l.mu.Unlock()
		if !transient {
			l.Console.Print(l.Renderable())
		}
		return
	}
	var thread *liveRefreshThread
	if l.AutoRefresh && l.refreshThread != nil {
		thread = l.refreshThread
		l.refreshThread = nil
	}
	l.VerticalOverflow = VerticalOverflowVisible
	l.mu.Unlock()

	if thread != nil {
		thread.stop()
	}

	l.Console.EnterBuffer()
	func() {
		defer func() {
			l.disableRedirectIO()
			l.Console.PopRenderHook()
			if !l.isAltScreen() && l.Console.IsTerminal() && l.liveRender.LastRenderHeight() != 0 {
				l.Console.Line()
			}
			l.Console.ShowCursor(true)
			if l.isAltScreen() {
				l.Console.SetAltScreen(false)
			}
			if l.Transient && !l.isAltScreen() {
				l.Console.Control(l.liveRender.RestoreCursor())
			}
			l.Console.ExitBuffer()
		}()
		if !l.isAltScreen() && !l.Console.IsJupyter() {
			l.Refresh()
		}
	}()
}

// Enter starts the live display (refreshing when a renderable was given) and
// returns the Live, mirroring Live.__enter__.
func (l *Live) Enter() *Live {
	l.mu.Lock()
	hasRenderable := l.renderable != nil
	l.mu.Unlock()
	l.Start(hasRenderable)
	return l
}

// Exit stops the live display, mirroring Live.__exit__.
func (l *Live) Exit() {
	l.Stop()
}

// enableRedirectIO mirrors Live._enable_redirect_io. Go's os.Stdout and
// os.Stderr cannot be replaced with a proxy, so this only records the
// redirected state for API compatibility.
func (l *Live) enableRedirectIO() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.Console.IsTerminal() && !l.Console.IsJupyter() {
		return
	}
	if l.redirectStdout && l.restoreStdout == nil {
		l.restoreStdout = "stdout"
	}
	if l.redirectStderr && l.restoreStderr == nil {
		l.restoreStderr = "stderr"
	}
}

// disableRedirectIO mirrors Live._disable_redirect_io.
func (l *Live) disableRedirectIO() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.restoreStdout = nil
	l.restoreStderr = nil
}

// Update updates the renderable that is being displayed. Strings are rendered
// with markup (Python's console.render_str). refresh optionally refreshes the
// display. It mirrors Live.update.
func (l *Live) Update(renderable RenderableType, refresh ...bool) {
	if text, ok := renderable.(string); ok {
		renderable = l.Console.RenderStr(text)
	}
	l.mu.Lock()
	l.renderable = renderable
	l.mu.Unlock()
	if len(refresh) > 0 && refresh[0] {
		l.Refresh()
	}
}

// Refresh updates the display of the Live Render. It mirrors Live.refresh.
func (l *Live) Refresh() {
	l.mu.Lock()
	l.liveRender.SetRenderable(l.renderableValueLocked())
	if l.nested {
		liveStack := l.consoleLiveStack()
		l.mu.Unlock()
		if len(liveStack) > 0 {
			if top, ok := liveStack[0].(*Live); ok && top != nil && top != l {
				top.Refresh()
			}
		}
		return
	}
	isJupyter := l.Console.IsJupyter()
	isTerminal := l.Console.IsTerminal()
	isDumbTerminal := l.Console.IsDumbTerminal()
	started := l.started
	transient := l.Transient
	liveRenderable := l.liveRender.Renderable
	l.mu.Unlock()

	if isJupyter {
		// The ipywidgets Output integration is not available in Go; print the
		// renderable through the console instead.
		l.Console.Print(liveRenderable)
	} else if isTerminal && !isDumbTerminal {
		l.Console.EnterBuffer()
		l.Console.Print(NewControl())
		l.Console.ExitBuffer()
	} else if !started && !transient {
		// If it is finished allow files or dumb-terminals to see final result
		l.Console.EnterBuffer()
		l.Console.Print(NewControl())
		l.Console.ExitBuffer()
	}
}

// ProcessRenderables processes renderables to restore the cursor and display
// the live render. It implements [RenderHook] and mirrors
// Live.process_renderables.
func (l *Live) ProcessRenderables(renderables []RenderableType) []RenderableType {
	l.mu.Lock()
	l.liveRender.VerticalOverflow = l.VerticalOverflow
	altScreen := l.altScreen
	started := l.started
	transient := l.Transient
	l.mu.Unlock()

	if l.Console.IsInteractive() {
		var reset RenderableType
		if altScreen {
			reset = ControlHome()
		} else {
			reset = l.liveRender.PositionCursor()
		}
		result := make([]RenderableType, 0, len(renderables)+2)
		result = append(result, reset)
		result = append(result, renderables...)
		result = append(result, l.liveRender)
		return result
	}
	if !started && !transient {
		// If it is finished render the final output for files or dumb_terminals
		result := make([]RenderableType, 0, len(renderables)+1)
		result = append(result, renderables...)
		result = append(result, l.liveRender)
		return result
	}
	return renderables
}

// Compile-time interface check.
var _ RenderHook = (*Live)(nil)
