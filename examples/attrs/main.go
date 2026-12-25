// Port of ref/rich/examples/attrs.py
//
// Python's attrs classes are represented as Go structs whose fields carry
// `rich` tags (the equivalent of attr.define field names). Rich's pretty
// printer and repr render them like attrs instances.
package main

import (
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richpretty "github.com/chhongzh/go-rich/pretty"
	richtable "github.com/chhongzh/go-rich/table"
)

// Point3D mirrors the attrs Point3D class. Fields are `any` so integer and
// float values keep the same representation as the Python literals (20 rather
// than 20.0).
type Point3D struct {
	X any `rich:"x"`
	Y any `rich:"y"`
	Z any `rich:"z"`
}

// Triangle mirrors the attrs Triangle class.
type Triangle struct {
	Point1 Point3D `rich:"point1"`
	Point2 Point3D `rich:"point2"`
	Point3 Point3D `rich:"point3"`
}

// Model mirrors the attrs Model class.
type Model struct {
	Name      string     `rich:"name"`
	Triangles []Triangle `rich:"triangles"`
}

func main() {
	model := Model{
		Name: "Alien#1",
		Triangles: []Triangle{
			{
				Point1: Point3D{X: 20, Y: 50, Z: 0},
				Point2: Point3D{X: 50, Y: 15, Z: -45.34},
				Point3: Point3D{X: 3.1426, Y: 83.2323, Z: -16},
			},
		},
	}

	console := richconsole.NewConsole()

	withoutRich, err := richcore.TextFromMarkup("attrs *without* Rich")
	if err != nil {
		panic(err)
	}
	table := richtable.NewTable(
		"attrs *with* Rich",
		richtable.NewColumn(withoutRich),
	)

	table.AddRow(richpretty.NewPretty(model), richpretty.Repr(model))
	console.Print(table)
}
