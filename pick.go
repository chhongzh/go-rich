package rich

// Port of rich/_pick.py.

// PickBool returns the first non-nil boolean, or false when every value is
// nil. It mirrors rich._pick.pick_bool, which is used to resolve tri-state
// settings: an explicit true or false takes precedence over the default
// supplied by the console.
//
// Calling PickBool with no values panics, mirroring the assertion in the
// Python implementation ("1 or more values required").
func PickBool(values ...*bool) bool {
	if len(values) == 0 {
		panic("rich: pick_bool requires 1 or more values")
	}
	for _, value := range values {
		if value != nil {
			return *value
		}
	}
	return false
}
