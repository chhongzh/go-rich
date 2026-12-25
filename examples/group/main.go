// Port of ref/rich/examples/group.py
//
// Demonstrates rendering a group of renderables inside a panel.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richpanel "github.com/chhongzh/go-rich/panel"
)

func main() {
	panelGroup := richcore.NewGroup(
		richpanel.NewPanel("Hello", richpanel.WithPanelStyle("on blue")),
		richpanel.NewPanel("World", richpanel.WithPanelStyle("on red")),
	)
	richconsole.Print(richpanel.NewPanel(panelGroup))
}
