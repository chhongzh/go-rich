// Port of ref/rich/examples/tree.py
//
// Demonstrates how to display a tree of files / directories with the Tree renderable.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richfilesize "github.com/chhongzh/go-rich/filesize"
	richtree "github.com/chhongzh/go-rich/tree"
)

// walkDirectory recursively builds a Tree with directory contents.
func walkDirectory(directory string, tree *richtree.Tree) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		panic(err)
	}
	type pathInfo struct {
		path  string
		name  string
		isDir bool
		isReg bool
	}
	paths := make([]pathInfo, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())
		// pathlib's is_file() / is_dir() follow symbolic links.
		info, statErr := os.Stat(path) //nolint:gosec // path is derived from walking the user-supplied directory
		isDir := statErr == nil && info.IsDir()
		isFile := statErr == nil && info.Mode().IsRegular()
		paths = append(paths, pathInfo{path: path, name: entry.Name(), isDir: isDir, isReg: isFile})
	}
	// Sort dirs first then by filename (case-insensitive).
	sort.SliceStable(paths, func(i, j int) bool {
		if paths[i].isReg != paths[j].isReg {
			return !paths[i].isReg
		}
		return strings.ToLower(paths[i].name) < strings.ToLower(paths[j].name)
	})
	for _, path := range paths {
		// Remove hidden files.
		if strings.HasPrefix(path.name, ".") {
			continue
		}
		if path.isDir {
			style := ""
			if strings.HasPrefix(path.name, "__") {
				style = "dim"
			}
			branch := tree.Add(
				fmt.Sprintf("[bold magenta]:open_file_folder: [link file://%s]%s", path.path, richcore.EscapeMarkup(path.name)),
				richtree.WithTreeStyle(style),
				richtree.WithTreeGuideStyle(style),
			)
			walkDirectory(path.path, branch)
		} else {
			textFilename := richcore.NewText(path.name, richcore.WithTextStyle("green"))
			textFilename.HighlightRegex(`\..*$`, "bold red")
			textFilename.Stylize("link file://" + path.path)
			var fileSize int64
			if info, err := os.Stat(path.path); err == nil {
				fileSize = info.Size()
			}
			textFilename.Append(fmt.Sprintf(" (%s)", richfilesize.Decimal(fileSize)), "blue")
			icon := "📄 "
			if filepath.Ext(path.name) == ".py" {
				icon = "🐍 "
			}
			label, err := richcore.NewText(icon).Add(textFilename)
			if err != nil {
				panic(err)
			}
			tree.Add(label)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		richconsole.Print("[b]Usage:[/] python tree.py <DIRECTORY>")
		return
	}
	directory, err := filepath.Abs(os.Args[1])
	if err != nil {
		panic(err)
	}
	tree := richtree.NewTree(
		fmt.Sprintf(":open_file_folder: [link file://%s]%s", directory, directory),
		richtree.WithTreeGuideStyle("bold bright_blue"),
	)
	walkDirectory(directory, tree)
	richconsole.Print(tree)
}
