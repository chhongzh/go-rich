// Port of ref/rich/examples/highlighter.py
//
// This example demonstrates a simple text highlighter.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richstyle "github.com/chhongzh/go-rich/style"
)

// EmailHighlighter applies a style to anything that looks like an email.
type EmailHighlighter struct {
	*richcore.RegexHighlighter
}

// NewEmailHighlighter mirrors the EmailHighlighter class in highlighter.py.
func NewEmailHighlighter() *EmailHighlighter {
	return &EmailHighlighter{
		RegexHighlighter: richcore.NewRegexHighlighter(
			[]string{`(?P<email>[\w-]+@([\w-]+\.)+[\w-]+)`},
			"example.",
		),
	}
}

func main() {
	theme := richstyle.NewTheme(map[string]string{"example.email": "bold magenta"})
	console := richconsole.NewConsole(
		richconsole.WithHighlighter(NewEmailHighlighter()),
		richconsole.WithTheme(theme),
	)

	console.Print("Send funds to money@example.org")
}
