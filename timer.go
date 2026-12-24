package rich

// Port of rich/_timer.py.
//
// Python provides a `timer(subject="time")` context manager which prints the
// elapsed time in milliseconds when the context exits (it is only used in
// debugging). Go has no context-manager syntax, so the same behaviour is
// provided by a [Timer] value which is started by [NewTimer] and stopped with
// [Timer.StopAndPrint], plus the convenience function [TimerRun].

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Timer measures elapsed time and can print it in the format used by Python's
// rich._timer.timer context manager.
//
// Create one with [NewTimer]; the clock starts immediately.
type Timer struct {
	// Subject is the label printed before "elapsed". It defaults to "time".
	Subject string
	// Output is where the elapsed time is printed. When nil, os.Stdout is
	// used (matching Python's builtin print).
	Output io.Writer

	mu      sync.Mutex
	start   time.Time
	elapsed time.Duration
	stopped bool
}

// NewTimer starts a new timer with the given subject (default "time"). It is
// the Go equivalent of entering Python's timer(subject) context manager.
func NewTimer(subject ...string) *Timer {
	name := "time"
	if len(subject) > 0 {
		name = subject[0]
	}
	return &Timer{Subject: name, start: time.Now()}
}

// StartTimer is an alias for [NewTimer].
func StartTimer(subject ...string) *Timer {
	return NewTimer(subject...)
}

// Stop stops the timer (freezing the elapsed time) and returns the elapsed
// duration. Calling Stop more than once returns the same duration.
func (t *Timer) Stop() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.stopped {
		t.elapsed = time.Since(t.start)
		t.stopped = true
	}
	return t.elapsed
}

// Elapsed returns the time elapsed since the timer started, or the frozen
// elapsed time if the timer has been stopped.
func (t *Timer) Elapsed() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopped {
		return t.elapsed
	}
	return time.Since(t.start)
}

// ElapsedMs returns the elapsed time in milliseconds as a float64, matching
// Python's `elapsed * 1000`.
func (t *Timer) ElapsedMs() float64 {
	return float64(t.Elapsed()) / float64(time.Millisecond)
}

// ElapsedMS is an alias for [Timer.ElapsedMs].
func (t *Timer) ElapsedMS() float64 {
	return t.ElapsedMs()
}

// String returns the same message that [Timer.StopAndPrint] prints, without
// stopping or printing the timer.
func (t *Timer) String() string {
	subject := t.Subject
	if subject == "" {
		subject = "time"
	}
	return fmt.Sprintf("%s elapsed %.1fms", subject, t.ElapsedMs())
}

// PrintElapsed prints the elapsed time to [Timer.Output] (or os.Stdout) in
// the format "{subject} elapsed {ms:.1f}ms" without stopping the timer.
func (t *Timer) PrintElapsed() {
	output := t.Output
	if output == nil {
		output = os.Stdout
	}
	fmt.Fprintln(output, t.String())
}

// StopAndPrint stops the timer, prints the elapsed time in the format
// "{subject} elapsed {ms:.1f}ms" and returns the elapsed duration. It is the
// Go equivalent of leaving Python's timer() context manager.
func (t *Timer) StopAndPrint() time.Duration {
	elapsed := t.Stop()
	subject := t.Subject
	if subject == "" {
		subject = "time"
	}
	output := t.Output
	if output == nil {
		output = os.Stdout
	}
	fmt.Fprintf(output, "%s elapsed %.1fms\n", subject, float64(elapsed)/float64(time.Millisecond))
	return elapsed
}

// TimerRun runs fn and prints the elapsed time exactly like Python's
// `with timer(subject): fn()` block. It returns the elapsed duration.
func TimerRun(subject string, fn func()) time.Duration {
	timer := NewTimer(subject)
	defer func() {
		// Print even if fn panics, mirroring the context manager's __exit__.
		timer.StopAndPrint()
	}()
	fn()
	return timer.Stop()
}

// TimerFunc returns a function which, when called, stops the timer started
// now, prints the elapsed time and returns the elapsed duration. It is a
// closure-based alternative to [NewTimer] / [Timer.StopAndPrint].
func TimerFunc(subject ...string) func() time.Duration {
	timer := NewTimer(subject...)
	return func() time.Duration {
		return timer.StopAndPrint()
	}
}
