package geometry

// ConsoleOptionsOption configures a copy of [ConsoleOptions] created by
// [ConsoleOptions.Update]. It stands in for the keyword arguments of Python's
// ConsoleOptions.update.
type ConsoleOptionsOption func(*ConsoleOptions)

// WithOptionsWidth sets both the minimum and maximum width, clamped to zero
// (Python's update(width=...)).
func WithOptionsWidth(width int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		if width < 0 {
			width = 0
		}
		options.MinWidth = width
		options.MaxWidth = width
	}
}

// WithOptionsMinWidth sets the minimum width (Python's update(min_width=...)).
func WithOptionsMinWidth(minWidth int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.MinWidth = minWidth
	}
}

// WithOptionsMaxWidth sets the maximum width (Python's update(max_width=...)).
func WithOptionsMaxWidth(maxWidth int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.MaxWidth = maxWidth
	}
}

// WithOptionsJustify sets the justify override (Python's update(justify=...)).
func WithOptionsJustify(justify *JustifyMethod) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Justify = justify
	}
}

// WithOptionsOverflow sets the overflow override (Python's update(overflow=...)).
func WithOptionsOverflow(overflow *OverflowMethod) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Overflow = overflow
	}
}

// WithOptionsNoWrap sets the no_wrap override (Python's update(no_wrap=...)).
func WithOptionsNoWrap(noWrap *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.NoWrap = noWrap
	}
}

// WithOptionsHighlight sets the highlight override (Python's
// update(highlight=...)).
func WithOptionsHighlight(highlight *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Highlight = highlight
	}
}

// WithOptionsMarkup sets the markup override (Python's update(markup=...)).
func WithOptionsMarkup(markup *bool) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		options.Markup = markup
	}
}

// WithOptionsHeight sets the height override (Python's update(height=...)). A
// nil height clears the height while leaving MaxHeight unchanged, exactly
// like Python.
func WithOptionsHeight(height *int) ConsoleOptionsOption {
	return func(options *ConsoleOptions) {
		if height != nil {
			options.MaxHeight = *height
			clamped := *height
			if clamped < 0 {
				clamped = 0
			}
			options.Height = &clamped
		} else {
			options.Height = nil
		}
	}
}

// Update returns a copy of the options with the given values changed. It
// mirrors ConsoleOptions.update.
func (o ConsoleOptions) Update(opts ...ConsoleOptionsOption) ConsoleOptions {
	updated := o.Copy()
	for _, option := range opts {
		if option != nil {
			option(&updated)
		}
	}
	return updated
}

// UpdateWidth returns a copy with min_width and max_width set to width
// (clamped to zero). It mirrors ConsoleOptions.update_width.
func (o ConsoleOptions) UpdateWidth(width int) ConsoleOptions {
	return o.WithWidth(width)
}

// UpdateHeight returns a copy with max_height and height set to height. It
// mirrors ConsoleOptions.update_height.
func (o ConsoleOptions) UpdateHeight(height int) ConsoleOptions {
	updated := o.Copy()
	updated.MaxHeight = height
	h := height
	updated.Height = &h
	return updated
}

// ResetHeight returns a copy of the options with height set to nil. It
// mirrors ConsoleOptions.reset_height.
func (o ConsoleOptions) ResetHeight() ConsoleOptions {
	updated := o.Copy()
	updated.Height = nil
	return updated
}

// UpdateDimensions returns a copy with width and height updated. It mirrors
// ConsoleOptions.update_dimensions.
func (o ConsoleOptions) UpdateDimensions(width, height int) ConsoleOptions {
	updated := o.Copy()
	if width < 0 {
		width = 0
	}
	updated.MinWidth = width
	updated.MaxWidth = width
	h := height
	updated.Height = &h
	updated.MaxHeight = height
	return updated
}
