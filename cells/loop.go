package cells

// LoopItem is a single iteration produced by LoopFirst, LoopLast and
// LoopFirstLast.
type LoopItem[T any] struct {
	// First is true for the first value when produced by LoopFirst or
	// LoopFirstLast.
	First bool
	// Last is true for the last value when produced by LoopLast or
	// LoopFirstLast.
	Last bool
	// Index is the zero-based position of the value in the input.
	Index int
	// Value is the value from the input.
	Value T
}

// LoopFirst iterates over values and flags the first value.
func LoopFirst[T any](values []T) []LoopItem[T] {
	items := make([]LoopItem[T], len(values))
	for index, value := range values {
		items[index] = LoopItem[T]{
			First: index == 0,
			Index: index,
			Value: value,
		}
	}
	return items
}

// LoopLast iterates over values and flags the last value.
func LoopLast[T any](values []T) []LoopItem[T] {
	items := make([]LoopItem[T], len(values))
	last := len(values) - 1
	for index, value := range values {
		items[index] = LoopItem[T]{
			Last:  index == last,
			Index: index,
			Value: value,
		}
	}
	return items
}

// LoopFirstLast iterates over values and flags both the first and last values.
func LoopFirstLast[T any](values []T) []LoopItem[T] {
	items := make([]LoopItem[T], len(values))
	last := len(values) - 1
	for index, value := range values {
		items[index] = LoopItem[T]{
			First: index == 0,
			Last:  index == last,
			Index: index,
			Value: value,
		}
	}
	return items
}
