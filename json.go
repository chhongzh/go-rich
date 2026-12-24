package rich

// Port of rich/json.py.
//
// JSON is a renderable which pretty prints JSON. Python's implementation
// parses the JSON text with json.loads and re-encodes it with json.dumps
// (indent, ensure_ascii, sort_keys, ...), then applies the JSONHighlighter.
// This port reproduces Python's json.dumps output: two-space indentation
// (configurable with an int or string indent), Python's separators, Python
// float repr, ensure_ascii escaping, and NaN/Infinity handling.
//
// Go maps have no insertion order, so object keys from Go maps are emitted
// sorted. [OrderedMap] values are emitted in insertion order, and JSON text
// parsed by [NewJSON] preserves the original key order unless
// [WithJSONSortKeys] is enabled.

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
)

// JSONDecodeError is raised (as a panic) by [NewJSON] when the JSON text is
// invalid. It is the Go counterpart of json.JSONDecodeError.
type JSONDecodeError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *JSONDecodeError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// JSONEncodeError is raised (as a panic) when a value cannot be encoded as
// JSON. It is the Go counterpart of the TypeError raised by Python's
// json.dumps.
type JSONEncodeError struct {
	// Message is the human readable description of the problem.
	Message string
}

// Error implements the error interface.
func (e *JSONEncodeError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// JSON is a renderable which pretty prints JSON. It mirrors rich.json.JSON.
type JSON struct {
	// Text is the highlighted JSON text (Python's text attribute).
	Text *Text
}

// JSONOption configures [NewJSON] and [NewJSONFromData]. It is an alias for
// [PrintJSONOption]: the keyword arguments of rich.json.JSON are the same as
// those of rich.print_json, so the existing WithJSONIndent, WithJSONHighlight,
// WithJSONSkipKeys, WithJSONEnsureASCII, WithJSONCheckCircular,
// WithJSONAllowNaN, WithJSONDefault and WithJSONSortKeys options are used.
type JSONOption = PrintJSONOption

type jsonOptions struct {
	indent        any
	highlight     bool
	skipKeys      bool
	ensureASCII   bool
	checkCircular bool
	allowNaN      bool
	defaultFn     func(any) any
	sortKeys      bool
}

// resolveJSONOptions applies the options over the rich defaults: indent=2,
// highlight=true, check_circular=true, allow_nan=true.
func resolveJSONOptions(opts []JSONOption) jsonOptions {
	printOptions := defaultPrintJSONOptions()
	for _, option := range opts {
		if option != nil {
			option(&printOptions)
		}
	}
	return jsonOptions{
		indent:        printOptions.indent,
		highlight:     printOptions.highlight,
		skipKeys:      printOptions.skipKeys,
		ensureASCII:   printOptions.ensureASCII,
		checkCircular: printOptions.checkCircular,
		allowNaN:      printOptions.allowNaN,
		defaultFn:     printOptions.defaultFn,
		sortKeys:      printOptions.sortKeys,
	}
}

// NewJSON creates a JSON renderable from JSON-encoded text. It mirrors
// JSON.__init__: the text is parsed and re-encoded with the given options.
// Invalid JSON panics with a *[JSONDecodeError].
func NewJSON(jsonText string, opts ...JSONOption) *JSON {
	options := resolveJSONOptions(opts)
	parsed, err := jsonParseText(jsonText)
	if err != nil {
		panic(&JSONDecodeError{Message: err.Error()})
	}
	encoded := jsonDumps(parsed, &options)
	return &JSON{Text: jsonHighlightedText(encoded, options.highlight)}
}

// NewJSONFromData creates a JSON renderable from arbitrary data. It mirrors
// the JSON.from_data classmethod.
func NewJSONFromData(data any, opts ...JSONOption) *JSON {
	options := resolveJSONOptions(opts)
	encoded := jsonDumps(data, &options)
	return &JSON{Text: jsonHighlightedText(encoded, options.highlight)}
}

// jsonHighlightedText creates the highlighted, non-wrapping text for encoded
// JSON, mirroring the tail of JSON.__init__.
func jsonHighlightedText(encoded string, highlight bool) *Text {
	var highlighter Highlighter = NewJSONHighlighter()
	if !highlight {
		highlighter = NewNullHighlighter()
	}
	text, err := Highlight(highlighter, encoded)
	if err != nil || text == nil {
		text = NewText(encoded)
	}
	noWrap := true
	text.SetNoWrap(&noWrap)
	text.SetOverflow(nil)
	return text
}

// Rich implements [RichCast], mirroring JSON.__rich__ which returns the text.
func (j JSON) Rich() RenderableType {
	if j.Text == nil {
		return nil
	}
	return j.Text
}

// Render implements [Renderable] by rendering the highlighted JSON text.
func (j JSON) Render(console *Console, options ConsoleOptions) []Segment {
	if j.Text == nil {
		return nil
	}
	return j.Text.Render(console, options)
}

// ---------------------------------------------------------------------------
// JSON parsing and encoding
// ---------------------------------------------------------------------------

// jsonParseText parses JSON text, preserving object key order as Python dicts
// do and keeping numbers as json.Number so integers keep their exact value.
func jsonParseText(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	value, err := jsonParseValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("Extra data")
		}
		return nil, err
	}
	return value, nil
}

// jsonParseValue parses one JSON value from decoder.
func jsonParseValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delim, isDelim := token.(json.Delim)
	if !isDelim {
		return token, nil
	}
	switch delim {
	case '{':
		object := &consoleJSONObject{values: make(map[string]any)}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("JSON object key must be a string")
			}
			value, err := jsonParseValue(decoder)
			if err != nil {
				return nil, err
			}
			if _, exists := object.values[key]; !exists {
				object.keys = append(object.keys, key)
			}
			object.values[key] = value
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return object, nil
	case '[':
		array := make([]any, 0)
		for decoder.More() {
			value, err := jsonParseValue(decoder)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return array, nil
	}
	return nil, fmt.Errorf("unexpected JSON delimiter %v", delim)
}

// jsonEncodeState carries the state of a json.dumps call.
type jsonEncodeState struct {
	options *jsonOptions
	stack   map[uintptr]bool
}

// jsonDumps encodes a value as JSON, mirroring Python's json.dumps with the
// options of rich.json.JSON.
func jsonDumps(value any, options *jsonOptions) string {
	var builder strings.Builder
	state := &jsonEncodeState{options: options, stack: make(map[uintptr]bool)}
	state.write(&builder, value, 0)
	return builder.String()
}

// jsonNewline returns the newline and indentation for a nesting level.
func jsonNewline(options *jsonOptions, level int) string {
	switch indent := options.indent.(type) {
	case nil:
		return ""
	case int:
		if indent < 0 {
			indent = 0
		}
		return "\n" + strings.Repeat(" ", indent*level)
	case int64:
		if indent < 0 {
			indent = 0
		}
		return "\n" + strings.Repeat(" ", int(indent)*level)
	case string:
		return "\n" + strings.Repeat(indent, level)
	}
	return ""
}

// jsonWriteString writes a JSON string literal.
func jsonWriteString(builder *strings.Builder, text string, ensureASCII bool) {
	builder.WriteString(consoleJSONEncodeString(text, ensureASCII))
}

// jsonFloatString formats a float for JSON, mirroring Python's json encoder
// (which uses float.__repr__, with NaN and Infinity special cases).
func jsonFloatString(value float64, allowNaN bool) string {
	switch {
	case math.IsNaN(value):
		if !allowNaN {
			panic(&JSONEncodeError{Message: "Out of range float values are not JSON compliant"})
		}
		return "NaN"
	case math.IsInf(value, 1):
		if !allowNaN {
			panic(&JSONEncodeError{Message: "Out of range float values are not JSON compliant"})
		}
		return "Infinity"
	case math.IsInf(value, -1):
		if !allowNaN {
			panic(&JSONEncodeError{Message: "Out of range float values are not JSON compliant"})
		}
		return "-Infinity"
	}
	return prettyPyFloatRepr(value)
}

// write writes the JSON encoding of value to builder at the given nesting
// level.
func (s *jsonEncodeState) write(builder *strings.Builder, value any, level int) {
	options := s.options
	switch typed := value.(type) {
	case nil:
		builder.WriteString("null")
	case bool:
		if typed {
			builder.WriteString("true")
		} else {
			builder.WriteString("false")
		}
	case string:
		jsonWriteString(builder, typed, options.ensureASCII)
	case json.Number:
		raw := string(typed)
		if strings.ContainsAny(raw, ".eE") {
			if f, err := typed.Float64(); err == nil {
				builder.WriteString(jsonFloatString(f, options.allowNaN))
				return
			}
		}
		// Integers keep their exact value; normalize "-0" to "0" like Python.
		if integer, ok := new(big.Int).SetString(raw, 10); ok {
			builder.WriteString(integer.String())
			return
		}
		builder.WriteString(raw)
	case float64:
		builder.WriteString(jsonFloatString(typed, options.allowNaN))
	case float32:
		builder.WriteString(jsonFloatString(float64(typed), options.allowNaN))
	case int:
		builder.WriteString(strconv.Itoa(typed))
	case int8:
		builder.WriteString(strconv.FormatInt(int64(typed), 10))
	case int16:
		builder.WriteString(strconv.FormatInt(int64(typed), 10))
	case int32:
		builder.WriteString(strconv.FormatInt(int64(typed), 10))
	case int64:
		builder.WriteString(strconv.FormatInt(typed, 10))
	case uint:
		builder.WriteString(strconv.FormatUint(uint64(typed), 10))
	case uint8:
		builder.WriteString(strconv.FormatUint(uint64(typed), 10))
	case uint16:
		builder.WriteString(strconv.FormatUint(uint64(typed), 10))
	case uint32:
		builder.WriteString(strconv.FormatUint(uint64(typed), 10))
	case uint64:
		builder.WriteString(strconv.FormatUint(typed, 10))
	case *consoleJSONObject:
		if typed == nil {
			builder.WriteString("null")
			return
		}
		s.writeObject(builder, typed.keys, typed.values, level)
	case consoleJSONObject:
		s.writeObject(builder, typed.keys, typed.values, level)
	case orderedMap:
		s.writeOrderedMap(builder, typed, level)
	case []any:
		if options.checkCircular {
			if ptr := reflect.ValueOf(typed).Pointer(); ptr != 0 {
				if s.stack[ptr] {
					panic(&JSONEncodeError{Message: "Circular reference detected"})
				}
				s.stack[ptr] = true
				defer delete(s.stack, ptr)
			}
		}
		s.writeArray(builder, typed, level)
	default:
		s.writeReflect(builder, value, level)
	}
}

// writeReflect handles pointers, maps, slices, arrays and structs.
func (s *jsonEncodeState) writeReflect(builder *strings.Builder, value any, level int) {
	options := s.options
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		builder.WriteString("null")
		return
	}
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			builder.WriteString("null")
			return
		}
		pointer := rv.Pointer()
		if options.checkCircular && pointer != 0 {
			if s.stack[pointer] {
				panic(&JSONEncodeError{Message: "Circular reference detected"})
			}
			s.stack[pointer] = true
			defer delete(s.stack, pointer)
		}
		s.write(builder, rv.Elem().Interface(), level)
	case reflect.Map:
		if rv.IsNil() {
			builder.WriteString("null")
			return
		}
		if options.checkCircular {
			if pointer := rv.Pointer(); pointer != 0 {
				if s.stack[pointer] {
					panic(&JSONEncodeError{Message: "Circular reference detected"})
				}
				s.stack[pointer] = true
				defer delete(s.stack, pointer)
			}
		}
		keys := make([]string, 0, rv.Len())
		values := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			keyString, ok := consoleJSONKeyString(iter.Key())
			if !ok {
				if options.skipKeys {
					continue
				}
				panic(&JSONEncodeError{Message: fmt.Sprintf(
					"keys must be str, int, float, bool or None, not %s", iter.Key().Kind(),
				)})
			}
			if _, exists := values[keyString]; !exists {
				keys = append(keys, keyString)
			}
			values[keyString] = iter.Value().Interface()
		}
		sortStrings(keys)
		s.writeObject(builder, keys, values, level)
	case reflect.Slice:
		if rv.IsNil() {
			builder.WriteString("null")
			return
		}
		if options.checkCircular {
			if pointer := rv.Pointer(); pointer != 0 {
				if s.stack[pointer] {
					panic(&JSONEncodeError{Message: "Circular reference detected"})
				}
				s.stack[pointer] = true
				defer delete(s.stack, pointer)
			}
		}
		items := make([]any, rv.Len())
		for index := 0; index < rv.Len(); index++ {
			items[index] = rv.Index(index).Interface()
		}
		s.writeArray(builder, items, level)
	case reflect.Array:
		items := make([]any, rv.Len())
		for index := 0; index < rv.Len(); index++ {
			items[index] = rv.Index(index).Interface()
		}
		s.writeArray(builder, items, level)
	default:
		if options.defaultFn != nil {
			converted := options.defaultFn(value)
			s.write(builder, converted, level)
			return
		}
		// Fall back to encoding/json for structs and named types, then
		// re-encode the result so the output matches Python's formatting.
		data, err := json.Marshal(value)
		if err != nil {
			panic(&JSONEncodeError{Message: fmt.Sprintf(
				"Object of type %s is not JSON serializable", prettyTypeName(value),
			)})
		}
		parsed, err := jsonParseText(string(data))
		if err != nil {
			panic(&JSONEncodeError{Message: err.Error()})
		}
		s.write(builder, parsed, level)
	}
}

// writeOrderedMap writes an [OrderedMap] as a JSON object in insertion order.
// A nil OrderedMap encodes as null.
func (s *jsonEncodeState) writeOrderedMap(builder *strings.Builder, ordered orderedMap, level int) {
	options := s.options
	identity := ordered.orderedIdentity()
	if identity == 0 {
		builder.WriteString("null")
		return
	}
	if options.checkCircular {
		if s.stack[identity] {
			panic(&JSONEncodeError{Message: "Circular reference detected"})
		}
		s.stack[identity] = true
		defer delete(s.stack, identity)
	}
	keys := make([]string, 0)
	values := make(map[string]any)
	for key, value := range ordered.orderedEntries() {
		keyString, ok := "null", true
		if key != nil {
			keyString, ok = consoleJSONKeyString(reflect.ValueOf(key))
		}
		if !ok {
			if options.skipKeys {
				continue
			}
			kind := "nil"
			if keyType := reflect.TypeOf(key); keyType != nil {
				kind = keyType.Kind().String()
			}
			panic(&JSONEncodeError{Message: fmt.Sprintf(
				"keys must be str, int, float, bool or None, not %s", kind,
			)})
		}
		if _, exists := values[keyString]; !exists {
			keys = append(keys, keyString)
		}
		values[keyString] = value
	}
	s.writeObject(builder, keys, values, level)
}

// writeObject writes a JSON object with the given key order.
func (s *jsonEncodeState) writeObject(builder *strings.Builder, keys []string, values map[string]any, level int) {
	options := s.options
	if len(keys) == 0 {
		builder.WriteString("{}")
		return
	}
	orderedKeys := keys
	if options.sortKeys {
		orderedKeys = append([]string(nil), keys...)
		sortStrings(orderedKeys)
	}
	builder.WriteByte('{')
	for index, key := range orderedKeys {
		if index > 0 {
			if options.indent == nil {
				builder.WriteString(", ")
			} else {
				builder.WriteByte(',')
			}
		}
		if options.indent != nil {
			builder.WriteString(jsonNewline(options, level+1))
		}
		jsonWriteString(builder, key, options.ensureASCII)
		builder.WriteString(": ")
		s.write(builder, values[key], level+1)
	}
	if options.indent != nil {
		builder.WriteString(jsonNewline(options, level))
	}
	builder.WriteByte('}')
}

// writeArray writes a JSON array.
func (s *jsonEncodeState) writeArray(builder *strings.Builder, items []any, level int) {
	options := s.options
	if len(items) == 0 {
		builder.WriteString("[]")
		return
	}
	builder.WriteByte('[')
	for index, item := range items {
		if index > 0 {
			if options.indent == nil {
				builder.WriteString(", ")
			} else {
				builder.WriteByte(',')
			}
		}
		if options.indent != nil {
			builder.WriteString(jsonNewline(options, level+1))
		}
		s.write(builder, item, level+1)
	}
	if options.indent != nil {
		builder.WriteString(jsonNewline(options, level))
	}
	builder.WriteByte(']')
}

var (
	_ error      = (*JSONDecodeError)(nil)
	_ error      = (*JSONEncodeError)(nil)
	_ Renderable = JSON{}
	_ RichCast   = JSON{}
)
