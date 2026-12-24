// Port of ref/rich/examples/link.py
//
// Demonstrates clickable links in terminal output.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	rich.Print("If your terminal supports links, the following text should be clickable:")
	rich.Print("[link=https://www.willmcgugan.com][i]Visit [red]my[/red][/i] [yellow]Blog[/]")
}
