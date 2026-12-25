// Port of ref/rich/examples/downloader.py
//
// A rudimentary URL downloader (like wget or curl) to demonstrate Rich
// progress bars.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	richgeometry "github.com/chhongzh/go-rich/geometry"
	richprogress "github.com/chhongzh/go-rich/progress"
)

var progress = richprogress.NewProgress(richprogress.AsProgressColumns(
	richprogress.NewTextColumn("[bold blue]{task.fields[filename]}", richprogress.WithTextColumnJustify(richgeometry.JustifyRight)),
	richprogress.NewBarColumn(richprogress.WithBarColumnWidth(nil)),
	"[progress.percentage]{task.percentage:>3.1f}%",
	"•",
	richprogress.NewDownloadColumn(),
	"•",
	richprogress.NewTransferSpeedColumn(),
	"•",
	richprogress.NewTimeRemainingColumn(),
))

// copyURL copies data from a url to a local file, updating the progress task.
func copyURL(ctx context.Context, client *http.Client, taskID richprogress.TaskID, url, path string) {
	console := progress.Console()
	console.Log("Requesting " + url)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		if ctx.Err() == nil {
			console.Log("Error requesting " + url + ": " + err.Error())
		}
		return
	}
	response, err := client.Do(request)
	if err != nil {
		if ctx.Err() == nil {
			console.Log("Error requesting " + url + ": " + err.Error())
		}
		return
	}
	defer response.Body.Close()

	// This will break if the response doesn't contain content length.
	if response.ContentLength >= 0 {
		progress.Update(taskID, richprogress.WithUpdateTotal(float64(response.ContentLength)))
	}

	destFile, err := os.Create(path)
	if err != nil {
		console.Log("Error creating " + path + ": " + err.Error())
		return
	}
	defer destFile.Close()

	progress.StartTask(taskID)
	buffer := make([]byte, 32768)
	for {
		n, readErr := response.Body.Read(buffer)
		if n > 0 {
			if _, writeErr := destFile.Write(buffer[:n]); writeErr != nil {
				if ctx.Err() == nil {
					console.Log("Error writing " + path + ": " + writeErr.Error())
				}
				return
			}
			progress.Update(taskID, richprogress.WithUpdateAdvance(float64(n)))
			if ctx.Err() != nil {
				return
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			if ctx.Err() == nil {
				console.Log("Error reading " + url + ": " + readErr.Error())
			}
			return
		}
	}
	console.Log("Downloaded " + path)
}

// downloadFields holds the template fields for a download task
// ({task.fields[filename]}). Typed fields make key typos compile-time errors.
type downloadFields struct {
	Filename string
}

// download downloads multiple files to the given directory.
func download(ctx context.Context, urls []string, destDir string) {
	progress.Enter()
	defer progress.Exit()

	client := &http.Client{}
	semaphore := make(chan struct{}, 4)
	var wg sync.WaitGroup

	for _, url := range urls {
		filename := urlFilename(url)
		destPath := joinPath(destDir, filename)
		taskID := progress.AddTaskOf(
			"download",
			downloadFields{Filename: filename},
			richprogress.WithAddTaskStart(false),
		)
		wg.Add(1)
		go func(taskID richprogress.TaskID, url, destPath string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			copyURL(ctx, client, taskID, url, destPath)
		}(taskID, url, destPath)
	}
	wg.Wait()
}

// joinPath joins a directory and filename like Python's os.path.join, keeping
// a trailing separator in destDir (e.g. "./" + "file" -> "./file").
func joinPath(destDir, filename string) string {
	if destDir == "" {
		return filename
	}
	if strings.HasSuffix(destDir, "/") || strings.HasSuffix(destDir, "\\") {
		return destDir + filename
	}
	return destDir + string(os.PathSeparator) + filename
}

// urlFilename returns url.split("/")[-1].
func urlFilename(url string) string {
	if index := strings.LastIndex(url, "/"); index >= 0 {
		return url[index+1:]
	}
	return url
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

func main() {
	durationFlag := flag.Duration("duration", 0, "maximum run time (0 = run until done or interrupted)")
	flag.Parse()

	urls := flag.Args()
	if len(urls) > 0 {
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
		download(ctx, urls, "./")
	} else {
		fmt.Println("Usage:\n\tpython downloader.py URL1 URL2 URL3 (etc)")
	}
}
