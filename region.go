package rich

// Port of rich/region.py.
//
// Python's region.py defines Region as a NamedTuple with x, y, width and
// height fields. The Region struct itself is shared with the rest of the port
// and is declared in protocol.go; this file adds the Go constructor and small
// geometry helpers.

// NewRegion creates a Region with the given origin and size. It mirrors
// constructing rich.region.Region(x, y, width, height).
func NewRegion(x, y, width, height int) Region {
	return Region{X: x, Y: y, Width: width, Height: height}
}

// Contains reports whether the point (x, y) lies inside the region. The top
// and left edges are inclusive and the bottom and right edges are exclusive,
// which is the convention used by console.update_screen regions.
func (r Region) Contains(x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.Width && y < r.Y+r.Height
}

// IsEmpty reports whether the region has no area.
func (r Region) IsEmpty() bool {
	return r.Width <= 0 || r.Height <= 0
}
