package core

import (
	"fmt"

	"github.com/chhongzh/go-rich/cells"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/internal/py"
)

// Renderables is a list of renderables which renders its contents to the
// console. It mirrors rich.containers.Renderables.
type Renderables struct {
	renderables []geometry.RenderableType
}

// NewRenderables creates a Renderables list containing the given renderables.
func NewRenderables(renderables ...geometry.RenderableType) *Renderables {
	return &Renderables{renderables: append([]geometry.RenderableType{}, renderables...)}
}

// Append adds a renderable to the list.
func (r *Renderables) Append(renderable geometry.RenderableType) {
	r.renderables = append(r.renderables, renderable)
}

// All returns the underlying slice of renderables.
func (r *Renderables) All() []geometry.RenderableType {
	return r.renderables
}

// Len returns the number of renderables.
func (r *Renderables) Len() int {
	return len(r.renderables)
}

// Render renders each renderable in turn. It mirrors Renderables.__rich_console__,
// which yields the contained renderables so that the console renders each one
// with the same options.
func (r *Renderables) Render(console Console, options geometry.ConsoleOptions) []Segment {
	segments := make([]Segment, 0, len(r.renderables))
	for _, renderable := range r.renderables {
		segments = append(segments, renderContainerItem(console, options, renderable)...)
	}
	return segments
}

// Measure returns the maximum minimum and maximum widths of the contained
// renderables. An empty Renderables measures as (1, 1). It mirrors
// Renderables.__rich_measure__.
func (r *Renderables) Measure(console Console, options geometry.ConsoleOptions) Measurement {
	if len(r.renderables) == 0 {
		return Measurement{Minimum: 1, Maximum: 1}
	}
	minimum := 0
	maximum := 0
	for index, renderable := range r.renderables {
		dimension := Measurement{}.Get(console, options, renderable)
		if index == 0 || dimension.Minimum > minimum {
			minimum = dimension.Minimum
		}
		if index == 0 || dimension.Maximum > maximum {
			maximum = dimension.Maximum
		}
	}
	return Measurement{Minimum: minimum, Maximum: maximum}
}

// renderContainerItem renders one item yielded by a container to the console.
// With a console the item goes through [Console.Render], matching the way
// Python's console consumes renderables yielded by __rich_console__. Without a
// console it falls back to the closest direct rendering.
func renderContainerItem(console Console, options geometry.ConsoleOptions, renderable geometry.RenderableType) []Segment {
	if console != nil {
		return console.Render(renderable, &options)
	}
	switch value := renderable.(type) {
	case nil:
		return nil
	case Renderable:
		return value.Render(nil, options)
	case Segment:
		return []Segment{value}
	case *Segment:
		if value == nil {
			return nil
		}
		return []Segment{*value}
	case string:
		return NewText(value).Render(nil, options)
	default:
		if segments, ok := renderLegacyRenderable(console, options, renderable); ok {
			return segments
		}
		panic(fmt.Sprintf("rich: unable to render %T", renderable))
	}
}

// Lines is a list of [Text] instances which can render and justify to the
// console. It mirrors rich.containers.Lines.
type Lines struct {
	lines []*Text
}

// NewLines creates a Lines container holding the given lines.
func NewLines(lines ...*Text) *Lines {
	return &Lines{lines: append([]*Text{}, lines...)}
}

// All returns the underlying slice of lines. The returned slice shares its
// backing array with the Lines container, mirroring Python's `_lines` list.
func (l *Lines) All() []*Text {
	return l.lines
}

// Len returns the number of lines. It mirrors Lines.__len__.
func (l *Lines) Len() int {
	return len(l.lines)
}

// Repr returns the Python repr of the container, e.g. "Lines([...])".
func (l *Lines) Repr() string {
	var builder []byte
	builder = append(builder, "Lines(["...)
	for index, line := range l.lines {
		if index > 0 {
			builder = append(builder, ", "...)
		}
		builder = append(builder, line.Repr()...)
	}
	builder = append(builder, "])"...)
	return string(builder)
}

// GetItem returns the line at index. Negative indexes count from the end, as
// in Python. An out-of-range index panics, mirroring IndexError.
func (l *Lines) GetItem(index int) *Text {
	if index < 0 {
		index += len(l.lines)
	}
	if index < 0 || index >= len(l.lines) {
		panic("rich: Lines index out of range")
	}
	return l.lines[index]
}

// SetItem replaces the line at index and returns the container for chaining.
// Negative indexes count from the end. It mirrors Lines.__setitem__.
func (l *Lines) SetItem(index int, value *Text) *Lines {
	if index < 0 {
		index += len(l.lines)
	}
	if index < 0 || index >= len(l.lines) {
		panic("rich: Lines assignment index out of range")
	}
	l.lines[index] = value
	return l
}

// Slice returns the lines between start and stop using Python slice semantics
// (negative indexes are supported). It mirrors Lines.__getitem__ with a slice.
func (l *Lines) Slice(start, stop int) []*Text {
	from, to := textSliceIndices(len(l.lines), start, stop)
	if to <= from {
		return []*Text{}
	}
	result := make([]*Text, to-from)
	copy(result, l.lines[from:to])
	return result
}

// Append adds a line to the container. It mirrors Lines.append.
func (l *Lines) Append(line *Text) {
	l.lines = append(l.lines, line)
}

// Extend appends all the given lines to the container. It mirrors Lines.extend.
func (l *Lines) Extend(lines []*Text) {
	l.lines = append(l.lines, lines...)
}

// Pop removes and returns the line at index (the last line by default).
// Negative indexes count from the end. It mirrors Lines.pop.
func (l *Lines) Pop(index ...int) *Text {
	position := -1
	if len(index) > 0 {
		position = index[0]
	}
	if position < 0 {
		position += len(l.lines)
	}
	if position < 0 || position >= len(l.lines) {
		panic("rich: pop index out of range")
	}
	line := l.lines[position]
	l.lines = append(l.lines[:position], l.lines[position+1:]...)
	return line
}

// Render renders each line to the console. It mirrors Lines.__rich_console__,
// which yields the contained Text objects.
func (l *Lines) Render(console Console, options geometry.ConsoleOptions) []Segment {
	segments := make([]Segment, 0, len(l.lines))
	for _, line := range l.lines {
		segments = append(segments, renderContainerItem(console, options, line)...)
	}
	return segments
}

// JustifyOptions configures [Lines.Justify]. The zero value selects the Python
// defaults: justify "left" and overflow "fold".
type JustifyOptions struct {
	// Justify is one of "left", "center", "full" or "right". An empty value
	// means "left".
	Justify geometry.JustifyMethod
	// Overflow is one of "crop", "fold", "ellipsis" or "ignore". An empty
	// value means "fold".
	Overflow geometry.OverflowMethod
}

// Justify justifies and overflows the lines to a given width. It mirrors
// Lines.justify.
func (l *Lines) Justify(console Console, width int, options ...JustifyOptions) {
	justify := geometry.JustifyLeft
	overflow := geometry.OverflowFold
	if len(options) > 0 {
		if options[0].Justify != "" {
			justify = options[0].Justify
		}
		if options[0].Overflow != "" {
			overflow = options[0].Overflow
		}
	}

	switch justify {
	case geometry.JustifyDefault:
		// No justification is applied, matching the Python implementation.
	case geometry.JustifyLeft:
		for _, line := range l.lines {
			line.Truncate(width, TruncateOptions{Overflow: overflow, Pad: true})
		}
	case geometry.JustifyCenter:
		for _, line := range l.lines {
			line.RStrip()
			line.Truncate(width, TruncateOptions{Overflow: overflow})
			line.PadLeft(py.FloorDivInt(width-cells.CellLen(line.Plain()), 2))
			line.PadRight(width - cells.CellLen(line.Plain()))
		}
	case geometry.JustifyRight:
		for _, line := range l.lines {
			line.RStrip()
			line.Truncate(width, TruncateOptions{Overflow: overflow})
			line.PadLeft(width - cells.CellLen(line.Plain()))
		}
	case geometry.JustifyFull:
		for lineIndex, line := range l.lines {
			if lineIndex == len(l.lines)-1 {
				break
			}
			words := line.Split(" ").All()
			wordsSize := 0
			for _, word := range words {
				wordsSize += cells.CellLen(word.Plain())
			}
			numSpaces := len(words) - 1
			spaces := make([]int, max(0, numSpaces))
			for index := range spaces {
				spaces[index] = 1
			}
			index := 0
			if len(spaces) > 0 {
				for wordsSize+numSpaces < width {
					spaces[len(spaces)-index-1]++
					numSpaces++
					index = (index + 1) % len(spaces)
				}
			}
			tokens := make([]*Text, 0, len(words)+len(spaces))
			for wordIndex, word := range words {
				tokens = append(tokens, word)
				if wordIndex < len(spaces) {
					nextWord := words[wordIndex+1]
					style := word.GetStyleAtOffset(console, -1)
					nextStyle := nextWord.GetStyleAtOffset(console, 0)
					var spaceStyle geometry.StyleType
					if style.Equal(nextStyle) {
						spaceStyle = style
					} else {
						spaceStyle = line.Style()
					}
					tokens = append(tokens, NewText(TextPyRepeat(" ", spaces[wordIndex]), WithTextStyle(spaceStyle)))
				}
			}
			l.lines[lineIndex] = NewText("").Join(tokens...)
		}
	}
}

var (
	_ Renderable = (*Renderables)(nil)
	_ Measurable = (*Renderables)(nil)
	_ Renderable = (*Lines)(nil)
)
