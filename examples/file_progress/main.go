// Port of ref/rich/examples/file_progress.py
//
// Read a URL with wrap_file so that progress is displayed while the response
// is consumed line by line.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	richprogress "github.com/chhongzh/go-rich/progress"
)

const url = "https://www.textualize.io"

func main() {
	if code := run(); code != 0 {
		os.Exit(code)
	}
}

func run() int {
	durationFlag := flag.Duration("duration", 0, "maximum run time (0 = run until done or interrupted)")
	flag.Parse()

	duration := *durationFlag
	if duration == 0 && !flagWasSet("duration") && !isTerminal() {
		duration = 3 * time.Second
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, duration)
		defer cancel()
	}

	// Read a URL with an HTTP request (Python's urlopen).
	client := &http.Client{
		// Keep the Content-Length header intact (no transparent gzip).
		Transport: &http.Transport{DisableCompression: true},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	response, err := client.Do(request)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer response.Body.Close()

	// Get the size from the headers.
	size := response.ContentLength
	if size < 0 {
		if header := response.Header.Get("Content-Length"); header != "" {
			if _, scanErr := fmt.Sscan(header, &size); scanErr != nil {
				size = -1
			}
		}
	}
	if size < 0 {
		fmt.Fprintln(os.Stderr, "unable to get Content-Length from response headers")
		return 1
	}

	// Wrap the response so that it updates progress.
	readContext, err := richprogress.WrapFile(response.Body, size)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	reader := readContext.Enter()
	defer readContext.Close()

	for {
		line, readErr := reader.ReadLine()
		if line != "" {
			fmt.Print(line)
			if !sleepOrDone(ctx, 100*time.Millisecond) {
				break
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			if ctx.Err() == nil {
				fmt.Fprintln(os.Stderr, readErr)
			}
			break
		}
	}
	return 0
}

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// Character devices such as NUL (Windows) or /dev/null are seekable,
	// whereas terminals are not.
	if _, err := os.Stdout.Seek(0, io.SeekCurrent); err == nil {
		return false
	}
	return true
}

func flagWasSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
