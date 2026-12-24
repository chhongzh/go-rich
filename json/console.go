package json

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/chhongzh/go-rich/style"
)

// consoleJSONObject is an ordered JSON object, used so that re-encoding a JSON
// string preserves the key order the way Python's dict does.
type consoleJSONObject struct {
	keys   []string
	values map[string]any
}

// consoleJSONKeyString converts a map key to a JSON object key the way Python
// does: strings are used as is, ints/floats use their string form and bools
// and nil become "true", "false" and "null".
func consoleJSONKeyString(key reflect.Value) (string, bool) {
	if key.Kind() == reflect.Interface {
		if key.IsNil() {
			return "null", true
		}
		return consoleJSONKeyString(key.Elem())
	}
	switch key.Kind() {
	case reflect.String:
		return key.String(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(key.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return style.StylePyFloatRepr(key.Float()), true
	case reflect.Bool:
		if key.Bool() {
			return "true", true
		}
		return "false", true
	case reflect.Interface, reflect.Pointer:
		if key.IsNil() {
			return "null", true
		}
	}
	return "", false
}

// sortStrings sorts a slice of strings in place.
func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// consoleJSONEncodeString encodes a JSON string, mirroring Python's json
// encoder for the ensure_ascii option.
func consoleJSONEncodeString(text string, ensureASCII bool) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, character := range text {
		switch character {
		case '"':
			builder.WriteString(`\"`)
		case '\\':
			builder.WriteString(`\\`)
		case '\b':
			builder.WriteString(`\b`)
		case '\f':
			builder.WriteString(`\f`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if character < 0x20 || (ensureASCII && character >= 0x7f) {
				if character <= 0xFFFF {
					fmt.Fprintf(&builder, `\u%04x`, character)
				} else {
					high, low := utf16.EncodeRune(character)
					fmt.Fprintf(&builder, `\u%04x\u%04x`, high, low)
				}
			} else {
				builder.WriteRune(character)
			}
		}
	}
	builder.WriteByte('"')
	return builder.String()
}
