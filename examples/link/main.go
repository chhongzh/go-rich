// Port of ref/rich/examples/link.py
//
// Demonstrates clickable links in terminal output.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
)

func main() {
	richconsole.Print("If your terminal supports links, the following text should be clickable:")
	richconsole.Print("[link=https://www.willmcgugan.com][i]Visit [red]my[/red][/i] [yellow]Blog[/]")
}
