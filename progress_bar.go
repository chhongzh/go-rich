package rich

// Port of rich/progress_bar.py.
//
// ProgressBar renders a progress bar (or a pulsing animation when the total is
// unknown). It is used by rich.progress.

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// PulseSize is the number of characters before the 'pulse' animation repeats.
// It mirrors PULSE_SIZE in rich.progress_bar.
const PulseSize = 20

// ProgressBar renders a (progress) bar. It is used by rich.progress. It
// mirrors rich.progress_bar.ProgressBar.
//
//	total (float, optional): Number of steps in the bar. Defaults to 100. Set to nil to render a pulsing animation.
//	completed (float, optional): Number of steps completed. Defaults to 0.
//	width (int, optional): Width of the bar, or nil for maximum width. Defaults to nil.
//	pulse (bool, optional): Enable pulse effect. Defaults to false. Will pulse if a nil total was passed.
//	style (StyleType, optional): Style for the bar background. Defaults to "bar.back".
//	complete_style (StyleType, optional): Style for the completed bar. Defaults to "bar.complete".
//	finished_style (StyleType, optional): Style for a finished bar. Defaults to "bar.finished".
//	pulse_style (StyleType, optional): Style for pulsing bars. Defaults to "bar.pulse".
//	animation_time (float | nil, optional): Time in seconds to use for animation, or nil to use system time.
type ProgressBar struct {
	// Total is the number of steps in the bar, or nil to render a pulsing
	// animation.
	Total *float64
	// Completed is the number of steps completed.
	Completed float64
	// Width is the width of the bar, or nil for maximum width.
	Width *int
	// Pulse enables the pulse effect.
	Pulse bool
	// Style is the style for the bar background.
	Style StyleType
	// CompleteStyle is the style for the completed bar.
	CompleteStyle StyleType
	// FinishedStyle is the style for a finished bar.
	FinishedStyle StyleType
	// PulseStyle is the style for pulsing bars.
	PulseStyle StyleType
	// AnimationTime is the time in seconds to use for animation, or nil to use
	// the system time.
	AnimationTime *float64

	pulseMu       sync.Mutex
	pulseCache    map[progressBarPulseKey][]Segment
	pulseCacheOrd []progressBarPulseKey
}

// progressBarPulseKey is the lru_cache key of _get_pulse_segments.
type progressBarPulseKey struct {
	foreStyle   string
	backStyle   string
	colorSystem ColorSystem
	noColor     bool
	ascii       bool
}

// ProgressBarOption configures a [ProgressBar] created with
// [NewProgressBar].
type ProgressBarOption func(*ProgressBar)

// WithProgressBarTotal sets the total number of steps (Python's total
// keyword argument). Pass nil for a pulsing animation.
func WithProgressBarTotal(total *float64) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.Total = total
	}
}

// WithProgressBarTotalValue sets the total to a numeric value.
func WithProgressBarTotalValue(total float64) ProgressBarOption {
	return func(bar *ProgressBar) {
		value := total
		bar.Total = &value
	}
}

// WithProgressBarCompleted sets the number of steps completed (Python's
// completed keyword argument).
func WithProgressBarCompleted(completed float64) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.Completed = completed
	}
}

// WithProgressBarWidth sets the width of the bar (Python's width keyword
// argument). Pass nil for maximum width.
func WithProgressBarWidth(width *int) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.Width = width
	}
}

// WithProgressBarWidthValue sets the width to a numeric value.
func WithProgressBarWidthValue(width int) ProgressBarOption {
	return func(bar *ProgressBar) {
		value := width
		bar.Width = &value
	}
}

// WithProgressBarPulse enables or disables the pulse effect.
func WithProgressBarPulse(pulse bool) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.Pulse = pulse
	}
}

// WithProgressBarStyle sets the style for the bar background.
func WithProgressBarStyle(style StyleType) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.Style = style
	}
}

// WithProgressBarCompleteStyle sets the style for the completed bar.
func WithProgressBarCompleteStyle(style StyleType) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.CompleteStyle = style
	}
}

// WithProgressBarFinishedStyle sets the style for a finished bar.
func WithProgressBarFinishedStyle(style StyleType) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.FinishedStyle = style
	}
}

// WithProgressBarPulseStyle sets the style for pulsing bars.
func WithProgressBarPulseStyle(style StyleType) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.PulseStyle = style
	}
}

// WithProgressBarAnimationTime sets the time in seconds used for the pulse
// animation (Python's animation_time keyword argument). Pass nil to use the
// system time.
func WithProgressBarAnimationTime(animationTime *float64) ProgressBarOption {
	return func(bar *ProgressBar) {
		bar.AnimationTime = animationTime
	}
}

// NewProgressBar creates a ProgressBar with the Python defaults: total 100,
// completed 0, no width, no pulse, and the "bar.*" styles. It mirrors
// rich.progress_bar.ProgressBar().
func NewProgressBar(opts ...ProgressBarOption) *ProgressBar {
	total := 100.0
	bar := &ProgressBar{
		Total:         &total,
		Completed:     0,
		Style:         "bar.back",
		CompleteStyle: "bar.complete",
		FinishedStyle: "bar.finished",
		PulseStyle:    "bar.pulse",
	}
	for _, option := range opts {
		if option != nil {
			option(bar)
		}
	}
	return bar
}

// Repr returns the Python repr of the bar, e.g. "<Bar 0 of 100.0>".
func (b *ProgressBar) Repr() string {
	total := "None"
	if b.Total != nil {
		total = progressBarFloatRepr(*b.Total)
	}
	return fmt.Sprintf("<Bar %s of %s>", progressBarFloatRepr(b.Completed), total)
}

// String implements fmt.Stringer with the same representation as
// [ProgressBar.Repr].
func (b *ProgressBar) String() string {
	return b.Repr()
}

// progressBarFloatRepr formats a float the way Python's repr() does.
func progressBarFloatRepr(value float64) string {
	if math.IsInf(value, 1) {
		return "inf"
	}
	if math.IsInf(value, -1) {
		return "-inf"
	}
	if math.IsNaN(value) {
		return "nan"
	}
	if value == math.Trunc(value) && math.Abs(value) < 1e16 {
		return fmt.Sprintf("%.1f", value)
	}
	return fmt.Sprintf("%v", value)
}

// PercentageCompleted calculates the percentage complete, or nil if the total
// is unknown. It mirrors ProgressBar.percentage_completed.
func (b *ProgressBar) PercentageCompleted() *float64 {
	if b.Total == nil {
		return nil
	}
	total := *b.Total
	var completed float64
	if total != 0 {
		completed = (b.Completed / total) * 100.0
	} else if b.Completed > 0 {
		// Python raises ZeroDivisionError here; treat as fully complete for
		// robustness instead of crashing.
		completed = 100.0
	}
	completed = min(100, max(0.0, completed))
	return &completed
}

// getPulseSegments returns a list of segments to render a pulse animation,
// one segment per character. It mirrors ProgressBar._get_pulse_segments.
func (b *ProgressBar) getPulseSegments(foreStyle, backStyle Style, colorSystem ColorSystem, noColor bool, ascii bool) []Segment {
	key := progressBarPulseKey{
		foreStyle:   foreStyle.String(),
		backStyle:   backStyle.String(),
		colorSystem: colorSystem,
		noColor:     noColor,
		ascii:       ascii,
	}
	b.pulseMu.Lock()
	if cached, ok := b.pulseCache[key]; ok {
		b.pulseMu.Unlock()
		return cached
	}
	b.pulseMu.Unlock()

	segments := b.buildPulseSegments(foreStyle, backStyle, colorSystem, noColor, ascii)

	b.pulseMu.Lock()
	if b.pulseCache == nil {
		b.pulseCache = make(map[progressBarPulseKey][]Segment)
	}
	if len(b.pulseCacheOrd) >= 16 {
		delete(b.pulseCache, b.pulseCacheOrd[0])
		b.pulseCacheOrd = b.pulseCacheOrd[1:]
	}
	b.pulseCache[key] = segments
	b.pulseCacheOrd = append(b.pulseCacheOrd, key)
	b.pulseMu.Unlock()
	return segments
}

// buildPulseSegments computes the pulse segments without caching.
func (b *ProgressBar) buildPulseSegments(foreStyle, backStyle Style, colorSystem ColorSystem, noColor bool, ascii bool) []Segment {
	bar := "━"
	if ascii {
		bar = "-"
	}
	segments := make([]Segment, 0, PulseSize)
	if (colorSystem != ColorSystemStandard && colorSystem != ColorSystemEightBit && colorSystem != ColorSystemTruecolor) || noColor {
		fore := foreStyle
		for index := 0; index < PulseSize/2; index++ {
			segments = append(segments, Segment{Text: bar, Style: &fore})
		}
		backChar := bar
		if noColor {
			backChar = " "
		}
		back := backStyle
		for index := 0; index < PulseSize-(PulseSize/2); index++ {
			segments = append(segments, Segment{Text: backChar, Style: &back})
		}
		return segments
	}

	foreColor := ColorTriplet{255, 0, 255}
	if foreStyle.Color != nil {
		foreColor = foreStyle.Color.GetTruecolor(nil)
	}
	backColor := ColorTriplet{0, 0, 0}
	if backStyle.Color != nil {
		backColor = backStyle.Color.GetTruecolor(nil)
	}

	for index := 0; index < PulseSize; index++ {
		position := float64(index) / PulseSize
		fade := 0.5 + math.Cos(position*math.Pi*2)/2.0
		color := BlendRGB(foreColor, backColor, fade)
		style := NewStyle(WithColor(ColorFromTriplet(color)))
		segments = append(segments, Segment{Text: bar, Style: &style})
	}
	return segments
}

// Update updates progress with new values. total is optional; when omitted
// (or nil) the total is unchanged, matching Python's `total=None` default.
// It mirrors ProgressBar.update.
func (b *ProgressBar) Update(completed float64, total ...*float64) {
	b.Completed = completed
	if len(total) > 0 && total[0] != nil {
		b.Total = total[0]
	}
}

// renderPulse renders the pulse animation to width characters. It mirrors
// ProgressBar._render_pulse.
func (b *ProgressBar) renderPulse(console *Console, width int, ascii bool) []Segment {
	foreStyle := console.GetStyle(b.PulseStyle, NewStyle(WithColor("white")))
	backStyle := console.GetStyle(b.Style, NewStyle(WithColor("black")))

	pulseSegments := b.getPulseSegments(foreStyle, backStyle, console.ColorSystem(), console.NoColor, ascii)
	segmentCount := len(pulseSegments)
	currentTime := 0.0
	if b.AnimationTime != nil {
		currentTime = *b.AnimationTime
	} else if console != nil && console.GetTime != nil {
		// Python uses time.monotonic(); the console clock defaults to
		// monotonic seconds since the process started.
		currentTime = console.GetTime()
	} else {
		currentTime = time.Since(consoleProcessStart).Seconds()
	}
	if segmentCount == 0 {
		return nil
	}
	repeat := width/segmentCount + 2
	segments := make([]Segment, 0, repeat*segmentCount)
	for index := 0; index < repeat; index++ {
		segments = append(segments, pulseSegments...)
	}
	offset := (int(-currentTime*15)%segmentCount + segmentCount) % segmentCount
	end := offset + width
	if offset > len(segments) {
		offset = len(segments)
	}
	if end > len(segments) {
		end = len(segments)
	}
	return append([]Segment(nil), segments[offset:end]...)
}

// Render implements [Renderable]. It mirrors ProgressBar.__rich_console__.
func (b *ProgressBar) Render(console *Console, options ConsoleOptions) []Segment {
	width := options.MaxWidth
	if b.Width != nil && *b.Width != 0 {
		width = *b.Width
	}
	if width > options.MaxWidth {
		width = options.MaxWidth
	}
	if width < 0 {
		width = 0
	}
	ascii := options.LegacyWindows || options.AsciiOnly()
	shouldPulse := b.Pulse || b.Total == nil
	if shouldPulse {
		return b.renderPulse(console, width, ascii)
	}

	total := *b.Total
	completed := min(total, max(0, b.Completed))

	bar := "━"
	halfBarRight := "╸"
	halfBarLeft := "╺"
	if ascii {
		bar = "-"
		halfBarRight = " "
		halfBarLeft = " "
	}
	completeHalves := width * 2
	if total != 0 {
		completeHalves = int(float64(width) * 2 * completed / total)
	}
	barCount := completeHalves / 2
	halfBarCount := completeHalves % 2
	style := console.GetStyle(b.Style)
	isFinished := b.Completed >= total
	completeStyleName := b.CompleteStyle
	if isFinished {
		completeStyleName = b.FinishedStyle
	}
	completeStyle := console.GetStyle(completeStyleName)

	segments := make([]Segment, 0, 4)
	if barCount != 0 {
		segments = append(segments, Segment{Text: strings.Repeat(bar, barCount), Style: &completeStyle})
	}
	if halfBarCount != 0 {
		segments = append(segments, Segment{Text: strings.Repeat(halfBarRight, halfBarCount), Style: &completeStyle})
	}

	if !console.NoColor {
		remainingBars := width - barCount - halfBarCount
		if remainingBars != 0 && console.ColorSystem() != ColorSystemNone {
			if halfBarCount == 0 && barCount != 0 {
				segments = append(segments, Segment{Text: halfBarLeft, Style: &style})
				remainingBars--
			}
			if remainingBars != 0 {
				segments = append(segments, Segment{Text: strings.Repeat(bar, remainingBars), Style: &style})
			}
		}
	}
	return segments
}

// Measure implements [Measurable]. It mirrors ProgressBar.__rich_measure__.
func (b *ProgressBar) Measure(console *Console, options ConsoleOptions) Measurement {
	if b.Width != nil {
		return Measurement{Minimum: *b.Width, Maximum: *b.Width}
	}
	return Measurement{Minimum: 4, Maximum: options.MaxWidth}
}

// Compile-time interface checks.
var (
	_ Renderable = (*ProgressBar)(nil)
	_ Measurable = (*ProgressBar)(nil)
)
