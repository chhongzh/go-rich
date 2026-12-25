package extension

import (
	"testing"
)

func TestLoadIPythonExtension(t *testing.T) {
	// Must not panic.
	LoadIPythonExtension(nil)
}
