// Port of ref/rich/examples/listdir.py
//
// A very simple `ls` clone.
//
// If your terminal supports hyperlinks you should be able to launch files by
// clicking the filename (usually with cmd / ctrl).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	richcolumns "github.com/chhongzh/go-rich/columns"
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: python listdir.py DIRECTORY")
		return
	}
	rootPath := os.Args[1]

	entries, err := os.ReadDir(rootPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	filenames := make([]string, 0, len(entries))
	for _, entry := range entries {
		filename := entry.Name()
		if strings.HasPrefix(filename, ".") {
			continue
		}
		filenames = append(filenames, filename)
	}
	sort.SliceStable(filenames, func(i, j int) bool {
		return strings.ToLower(filenames[i]) < strings.ToLower(filenames[j])
	})

	filenameText := make([]richgeometry.RenderableType, 0, len(filenames))
	for _, filename := range filenames {
		filenameText = append(filenameText, makeFilenameText(rootPath, filename))
	}
	columns := richcolumns.NewColumns(
		filenameText,
		richcolumns.WithColumnsEqual(true),
		richcolumns.WithColumnsColumnFirst(true),
	)
	richconsole.Print(columns)
}

func makeFilenameText(rootPath, filename string) *richcore.Text {
	path, err := filepath.Abs(filepath.Join(rootPath, filename))
	if err != nil {
		path = filepath.Join(rootPath, filename)
	}
	style := "default"
	if info, err := os.Stat(path); err == nil && info.IsDir() { //nolint:gosec // path is derived from the directory the user asked to list
		style = "bold blue"
	}
	text := richcore.NewText(filename, richcore.WithTextStyle(style))
	text.Stylize("link file://" + path)
	text.HighlightRegex(`\..*?$`, "bold")
	return text
}
