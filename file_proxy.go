package rich

// Port of rich/file_proxy.py.
//
// FileProxy wraps a file (for example os.Stdout) and redirects writes to a
// Console, so that ordinary print() calls become rich output (used by Live to
// redirect stdout/stderr). Text is buffered until a newline is seen; each
// complete line is decoded from ANSI escape codes and printed through the
// console.

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// FileProxy wraps a file and redirects writes to a console. It mirrors
// rich.file_proxy.FileProxy.
//
// Go has no dynamic attribute proxying (__getattr__); the commonly used file
// methods (Flush, Fileno, Isatty, Encoding) are implemented explicitly, and
// the wrapped file is available through [FileProxy.RichProxiedFile].
type FileProxy struct {
	console     *Console
	file        io.Writer
	buffer      []string
	ansiDecoder *AnsiDecoder
}

// NewFileProxy creates a FileProxy which writes to console instead of file.
func NewFileProxy(console *Console, file io.Writer) *FileProxy {
	return &FileProxy{
		console:     console,
		file:        file,
		ansiDecoder: NewAnsiDecoder(),
	}
}

// RichProxiedFile returns the proxied file. It mirrors the rich_proxied_file
// property.
func (p *FileProxy) RichProxiedFile() io.Writer {
	return p.file
}

// Write writes text to the proxy, mirroring Python's write(text). Complete
// lines (terminated by "\n") are decoded from ANSI and printed through the
// console; the trailing partial line is buffered until a newline or
// [FileProxy.Flush] is seen.
//
// Python's FileProxy.write returns the length of the unprocessed remainder
// (which is always 0). To satisfy Go's io.Writer contract this method instead
// returns len(data), nil.
func (p *FileProxy) Write(data []byte) (int, error) {
	if _, err := p.WriteString(string(data)); err != nil {
		return 0, err
	}
	return len(data), nil
}

// WriteString is the string version of [FileProxy.Write]. It returns
// len(text), nil on success.
func (p *FileProxy) WriteString(text string) (int, error) {
	written := len(text)
	lines := make([]string, 0, 1)
	for len(text) > 0 {
		line, rest, found := strings.Cut(text, "\n")
		if found {
			lines = append(lines, strings.Join(p.buffer, "")+line)
			p.buffer = p.buffer[:0]
		} else {
			p.buffer = append(p.buffer, line)
			break
		}
		text = rest
	}
	if len(lines) > 0 {
		console := p.console
		if console == nil {
			console = GetConsole()
		}
		// Python: with console: ... console.print(output)
		console.enterBuffer()
		func() {
			defer console.exitBuffer()
			decoded := make([]*Text, 0, len(lines))
			for _, line := range lines {
				decoded = append(decoded, p.ansiDecoder.DecodeLine(line))
			}
			output := NewText("\n").Join(decoded...)
			console.Print(output)
		}()
	}
	return written, nil
}

// Flush prints any buffered partial line through the console and clears the
// buffer. It mirrors FileProxy.flush.
//
// Note that, as in Python, buffered text is printed with Console.print (so
// markup is interpreted) rather than being decoded from ANSI.
func (p *FileProxy) Flush() error {
	output := strings.Join(p.buffer, "")
	if output != "" {
		console := p.console
		if console == nil {
			console = GetConsole()
		}
		console.Print(output)
	}
	p.buffer = p.buffer[:0]
	return nil
}

// Fileno returns the file descriptor of the proxied file, or -1 when the
// underlying file does not expose one. It mirrors FileProxy.fileno.
func (p *FileProxy) Fileno() int {
	if fileno, ok := p.file.(interface{ Fd() uintptr }); ok {
		return int(fileno.Fd())
	}
	if fileno, ok := p.file.(interface{ Fileno() int }); ok {
		return fileno.Fileno()
	}
	if file, ok := p.file.(*os.File); ok {
		return int(file.Fd())
	}
	return -1
}

// Isatty reports whether the proxied file is a terminal. It mirrors
// FileProxy.isatty.
func (p *FileProxy) Isatty() bool {
	if isatty, ok := p.file.(interface{ Isatty() bool }); ok {
		return isatty.Isatty()
	}
	if file, ok := p.file.(*os.File); ok {
		return consoleIsConsoleFile(file)
	}
	return false
}

// Encoding returns the encoding of the proxied file when it exposes one (for
// example an object with an Encoding() string method or an *os.File), or ""
// otherwise. It is the Go counterpart of the proxied `encoding` attribute.
func (p *FileProxy) Encoding() string {
	if encoding, ok := p.file.(interface{ Encoding() string }); ok {
		return encoding.Encoding()
	}
	return ""
}

// File returns the proxied file as an io.Writer. It is a convenience alias
// for [FileProxy.RichProxiedFile].
func (p *FileProxy) File() io.Writer {
	return p.file
}

// String describes the proxy like Python's default repr.
func (p *FileProxy) String() string {
	return fmt.Sprintf("FileProxy(%T)", p.file)
}

// Compile-time interface checks.
var (
	_ io.Writer       = (*FileProxy)(nil)
	_ io.StringWriter = (*FileProxy)(nil)
)
