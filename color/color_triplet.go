package color

import (
	"fmt"
)

// ColorTriplet is the red, green, and blue components of a color.
//
// It is the Go equivalent of rich.color_triplet.ColorTriplet.
type ColorTriplet struct { //nolint:revive // exported name is part of the established public API
	Red   uint8 // Red component in the 0 to 255 range.
	Green uint8 // Green component in the 0 to 255 range.
	Blue  uint8 // Blue component in the 0 to 255 range.
}

// Hex returns the color triplet in CSS style, e.g. "#ff0000".
//
// This matches the Python “ColorTriplet.hex“ property.
func (c ColorTriplet) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.Red, c.Green, c.Blue)
}

// RGB returns the color in RGB format, e.g. "rgb(100,23,255)".
//
// This matches the Python “ColorTriplet.rgb“ property.
func (c ColorTriplet) RGB() string {
	return fmt.Sprintf("rgb(%d,%d,%d)", c.Red, c.Green, c.Blue)
}

// Normalized converts the components into floats between 0 and 1.
//
// This matches the Python “ColorTriplet.normalized“ property.
func (c ColorTriplet) Normalized() (red, green, blue float64) {
	return float64(c.Red) / 255.0, float64(c.Green) / 255.0, float64(c.Blue) / 255.0
}

// Normalize is an alias for Normalized, kept for the shared project contract.
func (c ColorTriplet) Normalize() (red, green, blue float64) {
	return c.Normalized()
}

// Blend blends this color into other by crossFade (default 0.5).
//
// It is a convenience wrapper around BlendRGB.
func (c ColorTriplet) Blend(other ColorTriplet, crossFade ...float64) ColorTriplet {
	fade := 0.5
	if len(crossFade) > 0 {
		fade = crossFade[0]
	}
	return BlendRGB(c, other, fade)
}

// String returns the Python repr form of the triplet, e.g.
// "ColorTriplet(red=1, green=2, blue=3)".
func (c ColorTriplet) String() string {
	return fmt.Sprintf("ColorTriplet(red=%d, green=%d, blue=%d)", c.Red, c.Green, c.Blue)
}
