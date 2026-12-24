package rich

// Port of rich/_fileno.py.

import "io"

// filenoLike is implemented by file-like values that expose a Fileno method.
type filenoLike interface {
	Fileno() int
}

// GetFileno gets the file descriptor from a file-like value, accounting for
// poorly implemented file-like objects. It mirrors rich._fileno.get_fileno.
//
// A nil result corresponds to Python's None (the value has no fileno, or
// calling it failed).
func GetFileno(fileLike any) (fileno *int) {
	if fileLike == nil {
		return nil
	}
	defer func() {
		// Python catches any exception raised by a poorly implemented
		// fileno() and returns None.
		if recover() != nil {
			fileno = nil
		}
	}()
	switch value := fileLike.(type) {
	case filenoLike:
		result := value.Fileno()
		return &result
	case interface{ Fd() uintptr }:
		result := int(value.Fd())
		return &result
	case *io.PipeWriter:
		// An *io.PipeWriter has no file descriptor; treat as unavailable.
		return nil
	}
	return nil
}
