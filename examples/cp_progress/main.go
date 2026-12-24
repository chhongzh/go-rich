// Port of ref/rich/examples/cp_progress.py
//
// A very minimal `cp` clone that displays a progress bar.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/chhongzh/go-rich"
)

func main() {
	if len(os.Args) == 3 {
		if err := copyFile(os.Args[1], os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		fmt.Println("Copy a file with a progress bar.")
		fmt.Println("Usage:\n\tpython cp_progress.py SRC DST")
	}
}

func copyFile(srcPath, dstPath string) error {
	progress := rich.NewProgress(nil)
	progress.Enter()
	defer progress.Exit()

	desc := filepath.Base(srcPath)
	src, err := progress.Open(srcPath, rich.WithReadMode("rb"), rich.WithReadDescription(desc))
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath) //nolint:gosec // dstPath is supplied by the user on the command line, as in the Python example
	if err != nil {
		return err
	}
	defer dst.Close()

	// shutil.copyfileobj uses a 64 KiB buffer by default.
	buffer := make([]byte, 64*1024)
	if _, err := io.CopyBuffer(dst, src, buffer); err != nil {
		return err
	}
	return nil
}
