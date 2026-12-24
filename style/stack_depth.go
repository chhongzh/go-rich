package style

// Depth returns the number of styles on the stack.
func (s *StyleStack) Depth() int {
	return len(s.stack)
}

// PopRaw pops and returns the top-most style without enforcing a minimum stack
// depth. It reports false when the stack is empty. Unlike Pop it does not
// return an error when popping the last remaining style.
func (s *StyleStack) PopRaw() (Style, bool) {
	if len(s.stack) == 0 {
		return NullStyle(), false
	}
	popped := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	return popped, true
}
