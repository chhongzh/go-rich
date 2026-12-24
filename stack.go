package rich

// Port of rich/_stack.py.
//
// Python's Stack is a small shim over the builtin list with a `top` property
// and a `push` method. The Go port is a generic stack with the same
// operations (Push, Top, Pop) plus a few list-like conveniences.

// Stack is a last-in, first-out stack of values. It mirrors rich._stack.Stack.
//
// The zero value is an empty stack ready for use.
type Stack[T any] struct {
	items []T
}

// NewStack creates a Stack containing the given items, with the last item on
// top. Without arguments it returns an empty stack.
func NewStack[T any](items ...T) *Stack[T] {
	return &Stack[T]{items: append([]T(nil), items...)}
}

// Push pushes an item on to the stack (appends in list nomenclature). It
// mirrors Stack.push.
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Top returns the item on top of the stack without removing it. It mirrors
// the Stack.top property, which indexes the last item of the list and raises
// IndexError when the stack is empty; this port panics with the same
// condition.
func (s *Stack[T]) Top() T {
	if len(s.items) == 0 {
		panic("rich: top of empty stack")
	}
	return s.items[len(s.items)-1]
}

// Peek is an alias for [Stack.Top].
func (s *Stack[T]) Peek() T {
	return s.Top()
}

// Pop removes and returns the item on top of the stack. It mirrors list.pop
// (with no index), which raises IndexError when the stack is empty; this port
// panics with the same condition.
func (s *Stack[T]) Pop() T {
	if len(s.items) == 0 {
		panic("rich: pop from empty stack")
	}
	index := len(s.items) - 1
	item := s.items[index]
	var zero T
	s.items[index] = zero
	s.items = s.items[:index]
	return item
}

// PopOK removes and returns the item on top of the stack and reports whether
// an item was available. It is a Go-idiomatic alternative to [Stack.Pop].
func (s *Stack[T]) PopOK() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.Pop(), true
}

// Clear removes all items from the stack.
func (s *Stack[T]) Clear() {
	s.items = s.items[:0]
}

// Len returns the number of items on the stack.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// Size is an alias for [Stack.Len].
func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Empty reports whether the stack contains no items.
func (s *Stack[T]) Empty() bool {
	return len(s.items) == 0
}

// Items returns a copy of the stack's items from bottom to top, like list(stack)
// in Python.
func (s *Stack[T]) Items() []T {
	return append([]T(nil), s.items...)
}

// Get returns the item at index, supporting negative indices like Python list
// indexing. It panics when index is out of range.
func (s *Stack[T]) Get(index int) T {
	if index < 0 {
		index += len(s.items)
	}
	if index < 0 || index >= len(s.items) {
		panic("rich: stack index out of range")
	}
	return s.items[index]
}
