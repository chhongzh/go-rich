package json

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/pretty"
)

// JSONDecodeError is raised (as a panic) by [NewJSON] when the JSON text is
// invalid. It is the Go counterpart of json.JSONDecodeError.
type JSONDecodeError struct { //nolint:revive // established public API name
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
type JSONEncodeError struct { //nolint:revive // established public API name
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
	Text *core.Text
}

// JSONOption configures [NewJSON] and [NewJSONFromData]. It is an alias for
// [PrintJSONOption]: the keyword arguments of rich.json.JSON are the same as
// those of rich.print_json, so the existing WithJSONIndent, WithJSONHighlight,
// WithJSONSkipKeys, WithJSONEnsureASCII, WithJSONCheckCircular,
// WithJSONAllowNaN, WithJSONDefault and WithJSONSortKeys options are used.
type JSONOption = PrintJSONOption //nolint:revive // established public API name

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
	printOptions := DefaultPrintJSONOptions()
	for _, option := range opts {
		if option != nil {
			option(&printOptions)
		}
	}
	return jsonOptions{
		indent:        printOptions.Indent,
		highlight:     printOptions.Highlight,
		skipKeys:      printOptions.SkipKeys,
		ensureASCII:   printOptions.EnsureASCII,
		checkCircular: printOptions.CheckCircular,
		allowNaN:      printOptions.AllowNaN,
		defaultFn:     printOptions.DefaultFn,
		sortKeys:      printOptions.SortKeys,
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
func jsonHighlightedText(encoded string, highlight bool) *core.Text {
	var highlighter core.Highlighter = core.NewJSONHighlighter()
	if !highlight {
		highlighter = core.NewNullHighlighter()
	}
	text, err := core.Highlight(highlighter, encoded)
	if err != nil || text == nil {
		text = core.NewText(encoded)
	}
	noWrap := true
	text.SetNoWrap(&noWrap)
	text.SetOverflow(nil)
	return text
}

// Rich implements [RichCast], mirroring JSON.__rich__ which returns the text.
func (j JSON) Rich() geometry.RenderableType {
	if j.Text == nil {
		return nil
	}
	return j.Text
}

// Render implements [Renderable] by rendering the highlighted JSON text.
func (j JSON) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if j.Text == nil {
		return nil
	}
	return j.Text.Render(console, options)
}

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
			return nil, fmt.Errorf("Extra data") //nolint:staticcheck // mirrors Python's json.JSONDecodeError("Extra data").
		}
		return nil, fmt.Errorf("read trailing JSON token: %w", err)
	}
	return value, nil
}

// jsonParseValue parses one JSON value from decoder.
func jsonParseValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("read JSON token: %w", err)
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
				return nil, fmt.Errorf("read JSON object key: %w", err)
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
			return nil, fmt.Errorf("read JSON object end: %w", err)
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
			return nil, fmt.Errorf("read JSON array end: %w", err)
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
	return pretty.PrettyPyFloatRepr(value)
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
	case pretty.OrderedMapLike:
		s.writeOrderedMap(builder, typed, level)
	case []any:
		defer s.enterObject(reflect.ValueOf(typed).Pointer())()
		s.writeArray(builder, typed, level)
	default:
		s.writeReflect(builder, value, level)
	}
}

// enterObject records pointer on the circular reference stack and returns a
// function that removes it again. Non-checked values and zero pointers are
// not tracked.
func (s *jsonEncodeState) enterObject(pointer uintptr) func() {
	if !s.options.checkCircular || pointer == 0 {
		return func() {}
	}
	if s.stack[pointer] {
		panic(&JSONEncodeError{Message: "Circular reference detected"})
	}
	s.stack[pointer] = true
	return func() { delete(s.stack, pointer) }
}

// writeReflect handles pointers, maps, slices, arrays and structs.
func (s *jsonEncodeState) writeReflect(builder *strings.Builder, value any, level int) {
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
		defer s.enterObject(rv.Pointer())()
		s.write(builder, rv.Elem().Interface(), level)
	case reflect.Map:
		s.writeMap(builder, rv, level)
	case reflect.Slice:
		if rv.IsNil() {
			builder.WriteString("null")
			return
		}
		defer s.enterObject(rv.Pointer())()
		s.writeArray(builder, reflectItems(rv), level)
	case reflect.Array:
		s.writeArray(builder, reflectItems(rv), level)
	default:
		s.writeDefault(builder, value, level)
	}
}

// reflectItems returns the elements of a slice or array as a slice of any.
func reflectItems(rv reflect.Value) []any {
	items := make([]any, rv.Len())
	for index := 0; index < rv.Len(); index++ {
		items[index] = rv.Index(index).Interface()
	}
	return items
}

// writeMap writes a map value as a JSON object with sorted string keys.
func (s *jsonEncodeState) writeMap(builder *strings.Builder, rv reflect.Value, level int) {
	options := s.options
	if rv.IsNil() {
		builder.WriteString("null")
		return
	}
	defer s.enterObject(rv.Pointer())()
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
}

// writeDefault writes a value that is not handled by the other cases: the
// user provided default function is used when set, otherwise the value is
// encoded via encoding/json and re-encoded so the output matches Python.
func (s *jsonEncodeState) writeDefault(builder *strings.Builder, value any, level int) {
	if s.options.defaultFn != nil {
		converted := s.options.defaultFn(value)
		s.write(builder, converted, level)
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		panic(&JSONEncodeError{Message: fmt.Sprintf(
			"Object of type %s is not JSON serializable", pretty.PrettyTypeName(value),
		)})
	}
	parsed, err := jsonParseText(string(data))
	if err != nil {
		panic(&JSONEncodeError{Message: err.Error()})
	}
	s.write(builder, parsed, level)
}

// writeOrderedMap writes an [OrderedMap] as a JSON object in insertion order.
// A nil OrderedMap encodes as null.
func (s *jsonEncodeState) writeOrderedMap(builder *strings.Builder, ordered pretty.OrderedMapLike, level int) {
	options := s.options
	identity := ordered.OrderedIdentity()
	if identity == 0 {
		builder.WriteString("null")
		return
	}
	defer s.enterObject(identity)()
	keys := make([]string, 0)
	values := make(map[string]any)
	for key, value := range ordered.OrderedEntries() {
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
	_ error           = (*JSONDecodeError)(nil)
	_ error           = (*JSONEncodeError)(nil)
	_ core.Renderable = JSON{}
	_ core.RichCast   = JSON{}
)
