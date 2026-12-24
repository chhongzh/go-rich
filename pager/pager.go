package pager

import (
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/chhongzh/go-rich/core"
)

// Pager is the interface for a pager. It mirrors rich.pager.Pager.
type Pager interface {
	// Show shows content in the pager.
	Show(content string)
}

// PagerFunc adapts a function to the [Pager] interface.
type PagerFunc func(content string) //nolint:revive // established public API name

// Show calls f(content).
func (f PagerFunc) Show(content string) {
	if f != nil {
		f(content)
	}
}

// SystemPager uses the pager installed on the system. It mirrors
// rich.pager.SystemPager (which delegates to Python's pydoc.pager).
type SystemPager struct {
	// Command overrides the pager command line. When empty, the PAGER
	// environment variable is used, falling back to "less" on Unix-like
	// systems and "more" on Windows.
	Command string
	// Output receives content when stdout is not a terminal or the pager
	// can not be started. When nil, os.Stdout is used.
	Output io.Writer
	// Environ overrides os.Environ for the pager process when non-nil.
	Environ []string
}

// NewSystemPager creates a SystemPager.
func NewSystemPager() *SystemPager {
	return &SystemPager{}
}

// pagerCommand returns the pager command name and arguments.
func (p *SystemPager) PagerCommand() []string {
	command := p.Command
	if command == "" {
		command = os.Getenv("PAGER")
	}
	if command == "" {
		if runtime.GOOS == "windows" {
			command = "more"
		} else {
			command = "less"
		}
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return nil
	}
	return fields
}

// Show pages content using the system pager, mirroring SystemPager.show and
// pydoc.pager. When stdout is not a terminal (or a custom Output writer is
// configured), content is written directly instead. Errors starting the
// pager fall back to writing content directly.
func (p *SystemPager) Show(content string) {
	output := p.Output
	if output == nil {
		output = os.Stdout
	}
	if p.Output != nil || !core.ConsoleIsConsoleFile(os.Stdout) {
		_, _ = io.WriteString(output, content)
		return
	}
	command := p.PagerCommand()
	if len(command) == 0 {
		_, _ = io.WriteString(output, content)
		return
	}
	cmd := exec.CommandContext(context.Background(), command[0], command[1:]...)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if p.Environ != nil {
		cmd.Env = p.Environ
	} else if base := strings.ToLower(command[0]); base == "less" || strings.HasSuffix(base, "/less") || strings.HasSuffix(base, `\less`) {
		// Match pydoc: make less quit if content fits on one screen and
		// pass through control characters such as ANSI codes.
		cmd.Env = append(os.Environ(), "LESS=FRX")
	}
	if err := cmd.Run(); err != nil {
		_, _ = io.WriteString(output, content)
	}
}

// PagerContext is a helper that collects console output and shows it in a
// pager when finished. It mirrors rich.console.PagerContext.
//
// In Python it is a context manager created by Console.pager(); in Go use
// [NewPagerContext], [PagerContext.Enter] and [PagerContext.Exit] (typically
// with defer):
//
//	ctx := rich.NewPagerContext(console, nil, false, false)
//	ctx.Enter()
//	defer ctx.Exit()
//	console.Print("lots of output")
type PagerContext struct { //nolint:revive // established public API name
	// Console is the console whose buffered output is paged.
	Console core.Console
	// Pager is the pager used to display content. When nil, a SystemPager is
	// used.
	Pager Pager
	// Styles keeps styles in the paged output. When false, styles are
	// stripped.
	Styles bool
	// Links keeps hyperlinks in the paged output when Styles is true. When
	// false, links are stripped.
	Links bool
}

// NewPagerContext creates a PagerContext for console. A nil pager selects a
// SystemPager.
func NewPagerContext(console core.Console, pager Pager, styles, links bool) *PagerContext {
	if console == nil {
		console = core.GetConsole()
	}
	return &PagerContext{Console: console, Pager: pager, Styles: styles, Links: links}
}

// Enter starts buffering console output. It mirrors PagerContext.__enter__.
func (p *PagerContext) Enter() *PagerContext {
	p.Console.BeginBuffer()
	return p
}

// Exit stops buffering, renders the buffered output (stripping styles and
// links as configured) and shows it in the pager. It mirrors the normal exit
// path of PagerContext.__exit__.
func (p *PagerContext) Exit() {
	console := p.Console
	buffer := console.TakeBuffer()
	segments := buffer
	if !p.Styles {
		segments = core.StripStyles(segments)
	} else if !p.Links {
		segments = core.StripLinks(segments)
	}
	content := console.RenderBuffer(segments)

	pager := p.Pager
	if pager == nil {
		pager = NewSystemPager()
	}
	pager.Show(content)
	console.EndBuffer()
}

// Abort stops buffering and discards the buffered output without showing the
// pager. It mirrors PagerContext.__exit__ when an exception occurred.
func (p *PagerContext) Abort() {
	console := p.Console
	console.ClearBuffer()
	console.EndBuffer()
}

// Compile-time checks.
var (
	_ Pager = (*SystemPager)(nil)
	_ Pager = PagerFunc(nil)
)
