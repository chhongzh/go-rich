// Port of ref/rich/examples/group.py
//
// Demonstrates rendering a group of renderables inside a panel.
package main

import rich "github.com/chhongzh/go-rich"

func main() {
	panelGroup := rich.NewGroup(
		rich.NewPanel("Hello", rich.WithPanelStyle("on blue")),
		rich.NewPanel("World", rich.WithPanelStyle("on red")),
	)
	rich.Print(rich.NewPanel(panelGroup))
}
