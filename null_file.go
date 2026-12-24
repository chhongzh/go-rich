package rich

// Port of rich/_null_file.py.
//
// NullFile is a file-like object that discards writes and returns empty
// reads. Python rich uses it when stdout is None (for example in pythonw on
// Windows). In Go it satisfies the standard io interfaces so it can be used
// wherever an io.Writer or io.Reader is expected.

import "io"

// NullFile is a null file: writes are discarded and reads return nothing. It
// mirrors rich._null_file.NullFile.
//
// Unlike Go's io.Discard, [NullFile.Write] returns 0 rather than len(p), which
// mirrors the Python implementation. The type is stateless; the zero value is
// ready to use.
type NullFile struct{}

// NewNullFile returns a new NullFile.
func NewNullFile() *NullFile {
	return &NullFile{}
}

// NULL_FILE is the shared NullFile instance, mirroring rich._null_file.NULL_FILE.
var NULL_FILE = NewNullFile()

// Close does nothing and returns nil.
func (NullFile) Close() error { return nil }

// Isatty always returns false.
func (NullFile) Isatty() bool { return false }

// Read returns 0, io.EOF (Python's read() returns "").
func (NullFile) Read(p []byte) (int, error) { return 0, io.EOF }

// Readable returns false.
func (NullFile) Readable() bool { return false }

// ReadLine returns "" (Python's readline(limit=1)).
func (NullFile) ReadLine(limit ...int) string { return "" }

// ReadLines returns an empty slice (Python's readlines(hint=1)).
func (NullFile) ReadLines(hint ...int) []string { return []string{} }

// Seek does nothing and returns 0, nil.
func (NullFile) Seek(offset int64, whence int) (int64, error) { return 0, nil }

// Seekable returns false.
func (NullFile) Seekable() bool { return false }

// Tell returns 0.
func (NullFile) Tell() int64 { return 0 }

// Truncate does nothing and returns 0.
func (NullFile) Truncate(size ...int64) int64 { return 0 }

// Writable returns false.
func (NullFile) Writable() bool { return false }

// Writelines discards all lines.
func (NullFile) Writelines(lines []string) {}

// Next returns "" (Python's __next__).
func (NullFile) Next() string { return "" }

// Iter returns the sequence Python's __iter__ produces: a single empty string.
func (NullFile) Iter() []string { return []string{""} }

// Enter returns the file itself (Python's __enter__).
func (n *NullFile) Enter() *NullFile { return n }

// Exit does nothing (Python's __exit__).
func (NullFile) Exit() {}

// Write discards p and returns 0, nil, matching Python's NullFile.write(text)
// which returns 0.
func (NullFile) Write(p []byte) (int, error) { return 0, nil }

// WriteString discards s and returns 0, nil.
func (NullFile) WriteString(s string) (int, error) { return 0, nil }

// Flush does nothing.
func (NullFile) Flush() error { return nil }

// Fileno returns -1.
func (NullFile) Fileno() int { return -1 }

// Compile-time interface checks.
var (
	_ io.Writer       = NullFile{}
	_ io.StringWriter = NullFile{}
	_ io.Reader       = NullFile{}
	_ io.Closer       = NullFile{}
	_ io.Seeker       = NullFile{}
)
