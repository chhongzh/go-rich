package rich

// Struct-to-map field helpers.
//
// Several rich APIs take a map[string]any keyed by conventional string names:
// progress task fields (see [WithAddTaskFields], [WithUpdateFields]) and
// traceback frame locals (see [Frame.Locals]). String-keyed map literals are
// easy to mistype and give no completion or compile-time checking. [FieldsOf]
// converts a Go struct (or pointer to struct) into the equivalent
// map[string]any so callers can declare typed structs instead.

import (
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FieldsOf converts value into a map[string]any suitable for APIs that expect
// string-keyed fields, such as [WithAddTaskFields], [WithUpdateFields] and
// [Frame.Locals]. The type parameter documents the concrete type being
// converted and lets callers pass typed structs without an any conversion;
// [Progress.AddTaskOf] and [Progress.UpdateOf] do that conversion for you.
//
// When value is a struct or a pointer to a struct, each exported field becomes
// one entry:
//
//   - The key comes from the field's `rich` struct tag, then its `json` struct
//     tag, otherwise the Go field name with its first rune lower-cased
//     ("Name" becomes "name", "ID" becomes "iD").
//   - Only the name part of a tag is used; options are comma-separated. The
//     "omitempty" option omits the field when its value is empty: nil for
//     pointers and interfaces, length zero for strings, slices and maps,
//     false for booleans, zero for numbers, and the zero value for structs.
//   - A tag of "-" (including "-," with options) skips the field. Unexported
//     fields are always skipped, though an embedded unexported struct type
//     still contributes its exported fields.
//   - Embedded struct fields (and pointers to structs) are flattened into the
//     outer map, unless the embedded field has an explicit tag name. Fields
//     declared directly on the outer struct take precedence over flattened
//     fields; if two embedded structs define the same key, the later one wins.
//     A nil embedded pointer is skipped, and a cycle formed by embedded
//     struct pointers is not followed.
//
// When value is a map with string keys (for example map[string]any), its
// entries are copied unchanged, so typed methods such as
// [Progress.AddTaskOf] accept map fields as well. A nil map, a nil interface,
// a nil pointer, or any other kind of value yields an empty non-nil map. The
// result never aliases value. Cyclic pointer/interface indirection does not
// recurse forever; it yields the fields found so far. Because T is inferred
// from value, pass a type argument for an untyped nil: FieldsOf[any](nil).
func FieldsOf[T any](value T) map[string]any {
	fields := make(map[string]any)
	var converted any = value
	if converted == nil {
		return fields
	}
	rv := reflect.ValueOf(converted)
	for depth := 0; rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface; depth++ {
		if depth >= fieldsOfMaxIndirection || rv.IsNil() {
			return fields
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return fields
		}
		iter := rv.MapRange()
		for iter.Next() {
			fields[iter.Key().String()] = iter.Value().Interface()
		}
	case reflect.Struct:
		fieldsOfStruct(rv, fields, make(map[uintptr]bool))
	}
	return fields
}

// fieldsOfMaxIndirection bounds pointer/interface unwrapping so a cyclic value
// such as a pointer to an interface that holds itself cannot loop forever.
const fieldsOfMaxIndirection = 100

// fieldsOfStruct adds the exported fields of the struct rv to out. Embedded
// structs are flattened first so direct fields override them. active holds the
// addresses of embedded struct pointers currently being flattened, which stops
// recursion on cyclic embedded pointers.
func fieldsOfStruct(rv reflect.Value, out map[string]any, active map[uintptr]bool) {
	structType := rv.Type()
	flattened := make([]bool, structType.NumField())
	for i := 0; i < structType.NumField(); i++ {
		embedded, pointer, ok := embeddedStructValue(rv, i)
		if !ok {
			continue
		}
		flattened[i] = true
		if pointer == 0 {
			fieldsOfStruct(embedded, out, active)
			continue
		}
		if active[pointer] {
			continue
		}
		active[pointer] = true
		fieldsOfStruct(embedded, out, active)
		delete(active, pointer)
	}
	for i := 0; i < structType.NumField(); i++ {
		if flattened[i] {
			continue
		}
		structField := structType.Field(i)
		fieldValue := rv.Field(i)
		if !fieldValue.CanInterface() {
			continue
		}
		key, omitEmpty, skip, _ := fieldTag(structField)
		if skip {
			continue
		}
		if omitEmpty && isEmptyFieldValue(fieldValue) {
			continue
		}
		out[key] = fieldValue.Interface()
	}
}

// embeddedStructValue reports whether field i of rv is an embedded struct (or
// pointer to struct) that should be flattened, and returns its struct value.
// pointer is the embedded pointer's address, or 0 for a value field. Embedded
// fields with an explicit tag name are not flattened. Unexported embedded
// struct types are flattened too: their exported fields are readable.
func embeddedStructValue(rv reflect.Value, i int) (value reflect.Value, pointer uintptr, ok bool) {
	structField := rv.Type().Field(i)
	if !structField.Anonymous {
		return reflect.Value{}, 0, false
	}
	_, _, skip, explicit := fieldTag(structField)
	if skip || explicit {
		return reflect.Value{}, 0, false
	}
	fieldType := structField.Type
	if fieldType.Kind() == reflect.Pointer {
		fieldType = fieldType.Elem()
	}
	if fieldType.Kind() != reflect.Struct {
		return reflect.Value{}, 0, false
	}
	fieldValue := rv.Field(i)
	if fieldValue.Kind() == reflect.Pointer {
		if fieldValue.IsNil() {
			return reflect.Value{}, 0, false
		}
		return fieldValue.Elem(), fieldValue.Pointer(), true
	}
	return fieldValue, 0, true
}

// fieldTag resolves the map key and options for a struct field. key is the
// tag name, or the lower-cased Go field name when no tag name is given.
// explicit reports whether the name came from a struct tag.
func fieldTag(structField reflect.StructField) (key string, omitEmpty, skip, explicit bool) {
	for _, tag := range []string{structField.Tag.Get("rich"), structField.Tag.Get("json")} {
		if tag == "" {
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if name == "-" {
			return "", false, true, false
		}
		for _, option := range strings.Split(options, ",") {
			if option == "omitempty" {
				omitEmpty = true
			}
		}
		if name != "" {
			return name, omitEmpty, false, true
		}
	}
	return lowerFirstRune(structField.Name), omitEmpty, false, false
}

// lowerFirstRune lower-cases the first rune of name, leaving the rest intact.
func lowerFirstRune(name string) string {
	if name == "" {
		return name
	}
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToLower(first)) + name[size:]
}

// isEmptyFieldValue reports whether an omitempty field should be omitted.
// Interfaces and pointers are omitted only when nil, so an interface holding a
// zero value (such as float64(0)) is still included.
func isEmptyFieldValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Func, reflect.Chan:
		return value.IsNil()
	case reflect.String, reflect.Slice, reflect.Map:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return value.Float() == 0
	default:
		return value.IsZero()
	}
}
