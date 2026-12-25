// Port of ref/rich/examples/group2.py
//
// Demonstrates the @group decorator, which collects yielded renderables into a
// Group. In Go the generator is a function returning the renderables.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richpanel "github.com/chhongzh/go-rich/panel"
)

// getPanels mirrors the @group decorated generator in group2.py.
func getPanels() []richgeometry.RenderableType {
	return []richgeometry.RenderableType{
		richpanel.NewPanel("Hello", richpanel.WithPanelStyle("on blue")),
		richpanel.NewPanel("World", richpanel.WithPanelStyle("on red")),
	}
}

func main() {
	richconsole.Print(richpanel.NewPanel(richcore.NewGroup(getPanels()...)))
}
