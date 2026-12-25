package console

import (
	"os"
	"testing"
)

func TestGetFileno(t *testing.T) {
	if got := GetFileno(nil); got != nil {
		t.Fatalf("GetFileno(nil) = %v, want nil", *got)
	}
	if got := GetFileno(struct{}{}); got != nil {
		t.Fatalf("GetFileno(struct{}{}) = %v, want nil", *got)
	}
	// A type whose Fileno panics maps to nil.
	if got := GetFileno(panickingFileno{}); got != nil {
		t.Fatalf("GetFileno(panickingFileno) = %v, want nil", *got)
	}
	// Values with an Fd method (such as *os.File) are supported.
	file, err := os.CreateTemp(t.TempDir(), "fileno")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fd := GetFileno(file)
	if fd == nil || *fd != int(file.Fd()) {
		t.Fatalf("GetFileno(*os.File) = %v, want %d", fd, file.Fd())
	}
}

type panickingFileno struct{}

func (panickingFileno) Fileno() int { panic("boom") }
