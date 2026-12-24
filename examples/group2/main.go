// Port of ref/rich/examples/group2.py
//
// Demonstrates the @group decorator, which collects yielded renderables into a
// Group. In Go the generator is a function returning the renderables.
package main

import rich "github.com/chhongzh/go-rich"

// getPanels mirrors the @group decorated generator in group2.py.
func getPanels() []rich.RenderableType {
	return []rich.RenderableType{
		rich.NewPanel("Hello", rich.WithPanelStyle("on blue")),
		rich.NewPanel("World", rich.WithPanelStyle("on red")),
	}
}

func main() {
	rich.Print(rich.NewPanel(rich.NewGroup(getPanels()...)))
}
