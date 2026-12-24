package rich

// Port of rich/_inspect.py.
//
// Inspect is a renderable which displays information about an object: its
// signature, documentation, value and attributes/methods. Python uses the
// inspect module to introspect objects; Go has no runtime docstrings or
// parameter names, so the port uses reflection and documents where it
// approximates Python:
//
//   - types are represented by reflect.Type values ("classes"), functions and
//     methods by func values;
//   - signatures are formatted from reflect.Type (types only, no parameter
//     names or defaults);
//   - documentation is obtained from values implementing [Documented] (an
//     optional Doc() string method), since Go does not retain doc comments at
//     runtime;
//   - attributes are exported struct fields, exported methods and, for maps
//     with string keys, map entries; values may implement [Inspectable] to
//     provide dynamic attributes (the counterpart of __dir__/__getattr__).
//
// The output is rendered with the package's [Panel], [Table], [Pretty] and
// [Group] renderables, mirroring rich.panel, rich.table, rich.pretty and
// rich.console.Group.

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"sort"
	"strings"
)

// Documented may be implemented by Go values to provide documentation for
// [Inspector] and [Inspect]. It is the Go counterpart of a Python docstring.
type Documented interface {
	// Doc returns the documentation for the value.
	Doc() string
}

// Inspectable may be implemented by Go values to provide dynamic attributes
// to [Inspector]. It is the Go counterpart of __dir__ / __getattr__.
type Inspectable interface {
	// InspectAttributes returns the attributes of the value. The returned map
	// is merged with the attributes discovered via reflection.
	InspectAttributes() map[string]any
}

// ---------------------------------------------------------------------------
// Inspector
// ---------------------------------------------------------------------------

// Inspector is a renderable which displays information about an object. It
// mirrors rich._inspect.Inspect.
//
// The type is named Inspector in Go because the package level [Inspect]
// function mirrors rich.inspect (they would collide under the same name).
type Inspector struct {
	// Highlighter is applied to titles, signatures, docs and values.
	Highlighter Highlighter
	// Obj is the object to inspect.
	Obj any
	// Title is the panel title (string, *Text or nil to derive it from Obj).
	Title any
	// Help shows full documentation rather than just the first paragraph.
	Help bool
	// Methods enables inspection of callable attributes.
	Methods bool
	// Docs renders documentation.
	Docs bool
	// Private shows private attributes (names beginning with a single
	// underscore).
	Private bool
	// Dunder shows attributes beginning with a double underscore.
	Dunder bool
	// Sort sorts attributes alphabetically, with callables at the top and
	// leading/trailing underscores ignored.
	Sort bool
	// Value pretty prints the value of non-callable objects.
	Value bool
}

// InspectRenderable is an alias for [Inspector].
type InspectRenderable = Inspector

// InspectOption configures [NewInspector] and [Inspect].
type InspectOption func(*inspectConfig)

type inspectConfig struct {
	title       any
	help        bool
	methods     bool
	docs        bool
	private     bool
	dunder      bool
	sort        bool
	all         bool
	value       bool
	highlighter Highlighter
	console     *Console
}

// WithInspectTitle sets the title displayed over the inspect result
// (Python's title argument).
func WithInspectTitle(title any) InspectOption {
	return func(config *inspectConfig) { config.title = title }
}

// WithInspectHelp shows full help text rather than just the first paragraph.
func WithInspectHelp(help bool) InspectOption {
	return func(config *inspectConfig) { config.help = help }
}

// WithInspectMethods enables inspection of callables.
func WithInspectMethods(methods bool) InspectOption {
	return func(config *inspectConfig) { config.methods = methods }
}

// WithInspectDocs enables rendering of documentation.
func WithInspectDocs(docs bool) InspectOption {
	return func(config *inspectConfig) { config.docs = docs }
}

// WithInspectPrivate shows private attributes (beginning with an underscore).
func WithInspectPrivate(private bool) InspectOption {
	return func(config *inspectConfig) { config.private = private }
}

// WithInspectDunder shows attributes beginning with a double underscore.
func WithInspectDunder(dunder bool) InspectOption {
	return func(config *inspectConfig) { config.dunder = dunder }
}

// WithInspectSort enables or disables sorting of attributes.
func WithInspectSort(sortAttributes bool) InspectOption {
	return func(config *inspectConfig) { config.sort = sortAttributes }
}

// WithInspectAll shows all attributes (enables methods, private and dunder).
func WithInspectAll(all bool) InspectOption {
	return func(config *inspectConfig) { config.all = all }
}

// WithInspectValue enables or disables pretty printing the object's value.
func WithInspectValue(value bool) InspectOption {
	return func(config *inspectConfig) { config.value = value }
}

// WithInspectHighlighter sets the highlighter used by the inspector.
func WithInspectHighlighter(highlighter Highlighter) InspectOption {
	return func(config *inspectConfig) { config.highlighter = highlighter }
}

// WithInspectConsole selects the console used by [Inspect].
func WithInspectConsole(console *Console) InspectOption {
	return func(config *inspectConfig) { config.console = console }
}

// NewInspector creates an Inspector for obj. Like rich._inspect.Inspect its
// `all` argument defaults to true (so methods, private and dunder attributes
// are shown by default); the package-level [Inspect] function defaults `all`
// to false, matching rich.inspect.
func NewInspector(obj any, opts ...InspectOption) *Inspector {
	config := inspectConfig{
		docs:  true,
		sort:  true,
		all:   true,
		value: true,
	}
	for _, option := range opts {
		if option != nil {
			option(&config)
		}
	}
	return buildInspector(obj, &config)
}

// inspectTitleTruthy reports whether a title value is truthy in Python's
// sense (nil, an empty string or an empty Text are falsy).
func inspectTitleTruthy(title any) bool {
	switch value := title.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case *Text:
		return value != nil && value.Len() > 0
	case Text:
		return value.Len() > 0
	}
	return true
}

// buildInspector finalises the configuration and constructs an Inspector.
func buildInspector(obj any, config *inspectConfig) *Inspector {
	highlighter := config.highlighter
	if highlighter == nil {
		highlighter = NewReprHighlighter()
	}
	methods := config.methods
	private := config.private
	dunder := config.dunder
	if config.all {
		methods = true
		private = true
		dunder = true
	}
	docs := config.docs || config.help
	private = private || dunder
	title := config.title
	if !inspectTitleTruthy(title) {
		title = inspectorMakeTitle(obj, highlighter)
	}
	return &Inspector{
		Highlighter: highlighter,
		Obj:         obj,
		Title:       title,
		Help:        config.help,
		Methods:     methods,
		Docs:        docs,
		Private:     private,
		Dunder:      dunder,
		Sort:        config.sort,
		Value:       config.value,
	}
}

// Inspect inspects an object and prints the result using the global console
// (or the console given with [WithInspectConsole]). It mirrors rich.inspect.
//
// Unlike [NewInspector], `all` defaults to false, so only public, non-callable
// attributes are shown unless requested with [WithInspectMethods],
// [WithInspectPrivate], [WithInspectDunder] or [WithInspectAll].
func Inspect(obj any, opts ...InspectOption) {
	config := inspectConfig{
		docs:  true,
		sort:  true,
		value: true,
	}
	for _, option := range opts {
		if option != nil {
			option(&config)
		}
	}
	// Special case for inspect(inspect), mirroring rich.inspect.
	if inspectIsInspectFunction(obj) {
		config.help = true
		config.methods = true
		config.docs = true
	}
	console := config.console
	if console == nil {
		console = GetConsole()
	}
	console.Print(buildInspector(obj, &config))
}

// inspectIsInspectFunction reports whether obj is the package-level Inspect
// function itself (Python's `obj is inspect`).
func inspectIsInspectFunction(obj any) bool {
	if obj == nil {
		return false
	}
	value := reflect.ValueOf(obj)
	if value.Kind() != reflect.Func {
		return false
	}
	return value.Pointer() == reflect.ValueOf(Inspect).Pointer()
}

// inspectorHighlighter returns the inspector's highlighter, defaulting to a
// ReprHighlighter.
func (i *Inspector) inspectorHighlighter() Highlighter {
	if i.Highlighter == nil {
		return NewReprHighlighter()
	}
	return i.Highlighter
}

// highlightText applies the inspector's highlighter to text.
func (i *Inspector) highlightText(text *Text) *Text {
	highlighter := i.inspectorHighlighter()
	highlighter.Highlight(text)
	return text
}

// highlightString highlights a string and returns the resulting Text.
func (i *Inspector) highlightString(text string) *Text {
	result := NewText(text)
	return i.highlightText(result)
}

// inspectorTypeTitle returns the Python-style title for a Go type. Pointer
// types are shown as their element type, since Go pointers play the role of
// references to instances of the type.
func inspectorTypeTitle(t reflect.Type) string {
	if t == nil {
		return "<class 'NoneType'>"
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return fmt.Sprintf("<class '%s'>", t.String())
}

// inspectorFuncName returns the fully qualified name of a function value.
func inspectorFuncName(value any) string {
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Func && !rv.IsNil() {
		if fn := runtime.FuncForPC(rv.Pointer()); fn != nil {
			return fn.Name()
		}
	}
	return ""
}

// inspectorMakeTitle creates the default title for obj, mirroring
// Inspect._make_title. Classes (reflect.Type) and callables (functions) show
// their own name; other values show their type.
func inspectorMakeTitle(obj any, highlighter Highlighter) *Text {
	var titleStr string
	switch value := obj.(type) {
	case nil:
		titleStr = "<class 'NoneType'>"
	case reflect.Type:
		titleStr = fmt.Sprintf("<class '%s'>", value.String())
	default:
		rv := reflect.ValueOf(obj)
		if rv.Kind() == reflect.Func {
			name := inspectorFuncName(obj)
			if name == "" {
				name = rv.Type().String()
			}
			titleStr = fmt.Sprintf("<function %s>", name)
		} else {
			titleStr = inspectorTypeTitle(rv.Type())
		}
	}
	text := NewText(titleStr)
	if highlighter != nil {
		highlighter.Highlight(text)
	}
	return text
}

// inspectSignature returns the signature string for a callable or class,
// including the trailing ":" used by Python's _get_signature. The second
// result is false when obj has no signature (Python's TypeError case).
func inspectSignature(obj any) (string, bool) {
	if obj == nil {
		return "", false
	}
	if _, ok := obj.(reflect.Type); ok {
		return "():", true
	}
	rv := reflect.ValueOf(obj)
	if rv.Kind() != reflect.Func {
		return "", false
	}
	signature := strings.TrimPrefix(rv.Type().String(), "func")
	return signature + ":", true
}

// getSignature returns the formatted signature Text for a callable, or nil
// when no signature is available. It mirrors Inspect._get_signature.
func (i *Inspector) getSignature(name string, obj any) *Text {
	signature, ok := inspectSignature(obj)
	if !ok {
		return nil
	}
	signatureText := i.highlightString(signature)

	prefix := "def"
	qualname := name
	if typeValue, isType := obj.(reflect.Type); isType {
		prefix = "class"
		if qualname == "" {
			if typeValue.Name() != "" {
				qualname = typeValue.Name()
			} else {
				qualname = typeValue.String()
			}
		}
	} else if qualname == "" {
		qualname = inspectorFuncName(obj)
	}

	prefixStyle := "inspect." + strings.ReplaceAll(prefix, " ", "_")
	return TextAssemble([]any{
		TextPart{Text: prefix + " ", Style: prefixStyle},
		TextPart{Text: qualname, Style: "inspect.callable"},
		signatureText,
	})
}

// formattedDoc returns the formatted documentation of obj, mirroring
// Inspect._get_formatted_doc. It returns ok=false when obj has no
// documentation (Python's None).
func (i *Inspector) formattedDoc(obj any) (string, bool) {
	documented, ok := obj.(Documented)
	if !ok || documented == nil {
		return "", false
	}
	docs := inspectCleanDoc(documented.Doc())
	docs = strings.TrimSpace(docs)
	if !i.Help {
		docs = inspectFirstParagraph(docs)
	}
	return EscapeControlCodes(docs), true
}

// inspectFirstParagraph returns the first paragraph of a docstring.
func inspectFirstParagraph(doc string) string {
	paragraph, _, _ := strings.Cut(doc, "\n\n")
	return paragraph
}

// inspectCleanDoc cleans up indentation in a docstring like
// inspect.cleandoc: tabs are expanded, the common leading whitespace of lines
// after the first is removed and leading/trailing blank lines are stripped.
func inspectCleanDoc(doc string) string {
	doc = strings.ReplaceAll(doc, "\t", "        ")
	lines := strings.Split(doc, "\n")
	// Find minimum indent of non-blank lines after the first.
	margin := math.MaxInt
	for index := 1; index < len(lines); index++ {
		line := lines[index]
		trimmed := strings.TrimLeft(line, " ")
		if trimmed == "" {
			continue
		}
		indent := len(line) - len(trimmed)
		if indent < margin {
			margin = indent
		}
	}
	if margin == math.MaxInt {
		margin = 0
	}
	for index := 1; index < len(lines); index++ {
		if len(lines[index]) >= margin {
			lines[index] = lines[index][margin:]
		} else {
			lines[index] = strings.TrimLeft(lines[index], " ")
		}
	}
	// Strip leading and trailing blank lines.
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// inspectTypeName returns a Python-like fully qualified name for a Go type.
func inspectTypeName(t reflect.Type) string {
	if t == nil {
		return "builtins.NoneType"
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.PkgPath() == "" {
		return "builtins." + t.String()
	}
	if t.Name() != "" {
		return t.PkgPath() + "." + t.Name()
	}
	return t.String()
}

// inspectIsCallable reports whether value is callable in the Go sense:
// functions and types (reflect.Type values) are callable.
func inspectIsCallable(value any) bool {
	if value == nil {
		return false
	}
	if _, ok := value.(reflect.Type); ok {
		return true
	}
	return reflect.ValueOf(value).Kind() == reflect.Func
}

// inspectAttr is an attribute discovered for an Inspector.
type inspectAttr struct {
	name     string
	value    any
	err      error
	callable bool
}

// inspectSafeCall runs fn and converts a panic into an error, mirroring the
// exception capture of Inspect._render's safe_getattr.
func inspectSafeCall(fn func() (any, error)) (value any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if recoveredErr, ok := recovered.(error); ok {
				err = recoveredErr
			} else {
				err = fmt.Errorf("%v", recovered)
			}
			value = nil
		}
	}()
	return fn()
}

// inspectCollectAttributes returns the attributes of obj, sorted when sort is
// true.
func inspectCollectAttributes(obj any, sortAttributes bool) []inspectAttr {
	attrs := make(map[string]inspectAttr)
	add := func(name string, value any, err error) {
		attrs[name] = inspectAttr{name: name, value: value, err: err, callable: err == nil && inspectIsCallable(value)}
	}

	if obj != nil {
		if inspectable, ok := obj.(Inspectable); ok {
			for name, value := range inspectable.InspectAttributes() {
				add(name, value, nil)
			}
		}
		var target reflect.Type
		if typeValue, ok := obj.(reflect.Type); ok {
			target = typeValue
			if target.Kind() == reflect.Pointer {
				target = target.Elem()
			}
			inspectCollectTypeAttributes(target, reflect.Value{}, add)
		} else {
			rv := reflect.ValueOf(obj)
			if rv.IsValid() {
				target = rv.Type()
				switch rv.Kind() {
				case reflect.Struct:
					inspectCollectStructFields(rv, add)
					inspectCollectMethods(rv, add)
				case reflect.Pointer:
					if rv.Type().Elem().Kind() == reflect.Struct {
						if rv.IsNil() {
							for index := 0; index < rv.Type().Elem().NumField(); index++ {
								field := rv.Type().Elem().Field(index)
								if field.PkgPath == "" {
									add(field.Name, nil, fmt.Errorf("invalid memory address or nil pointer dereference"))
								}
							}
						} else {
							inspectCollectStructFields(rv.Elem(), add)
						}
					}
					inspectCollectMethods(rv, add)
				case reflect.Map:
					if rv.Type().Key().Kind() == reflect.String {
						iter := rv.MapRange()
						for iter.Next() {
							add(iter.Key().String(), iter.Value().Interface(), nil)
						}
					}
					inspectCollectMethods(rv, add)
				default:
					inspectCollectMethods(rv, add)
				}
			}
		}
	}

	result := make([]inspectAttr, 0, len(attrs))
	for _, attr := range attrs {
		result = append(result, attr)
	}
	if sortAttributes {
		sort.SliceStable(result, func(a, b int) bool {
			left, right := result[a], result[b]
			if left.callable != right.callable {
				return !left.callable
			}
			return strings.ToLower(strings.Trim(left.name, "_")) < strings.ToLower(strings.Trim(right.name, "_"))
		})
	} else {
		sort.SliceStable(result, func(a, b int) bool { return result[a].name < result[b].name })
	}
	return result
}

// inspectCollectTypeAttributes adds the fields and methods of a type.
func inspectCollectTypeAttributes(t reflect.Type, receiver reflect.Value, add func(string, any, error)) {
	if t.Kind() == reflect.Struct {
		for index := 0; index < t.NumField(); index++ {
			field := t.Field(index)
			if field.PkgPath != "" {
				continue
			}
			if receiver.IsValid() && receiver.Kind() == reflect.Struct {
				add(field.Name, receiver.Field(index).Interface(), nil)
			} else {
				add(field.Name, reflect.Zero(field.Type).Interface(), nil)
			}
		}
	}
	if t.Kind() == reflect.Interface {
		for index := 0; index < t.NumMethod(); index++ {
			method := t.Method(index)
			add(method.Name, reflect.Zero(method.Type).Interface(), nil)
		}
		return
	}
	ptrType := t
	if t.Kind() != reflect.Pointer {
		ptrType = reflect.PointerTo(t)
	}
	for index := 0; index < ptrType.NumMethod(); index++ {
		method := ptrType.Method(index)
		var value any
		var err error
		if receiver.IsValid() && receiver.CanInterface() {
			value, err = inspectSafeCall(func() (any, error) {
				ptr := reflect.New(t)
				if t.Kind() == reflect.Pointer {
					ptr = reflect.New(t.Elem())
					ptr.Elem().Set(receiver)
				} else {
					ptr.Elem().Set(receiver)
				}
				return ptr.Method(index).Interface(), nil
			})
		} else {
			// No receiver: create a zero value of the type to obtain the
			// method value.
			value, err = inspectSafeCall(func() (any, error) {
				return reflect.New(t).Method(index).Interface(), nil
			})
		}
		add(method.Name, value, err)
	}
}

// inspectCollectStructFields adds the exported fields of a struct value.
func inspectCollectStructFields(rv reflect.Value, add func(string, any, error)) {
	t := rv.Type()
	for index := 0; index < t.NumField(); index++ {
		field := t.Field(index)
		if field.PkgPath != "" {
			continue
		}
		value, err := inspectSafeCall(func() (any, error) {
			return rv.Field(index).Interface(), nil
		})
		add(field.Name, value, err)
	}
}

// inspectCollectMethods adds the exported methods of a value (including
// pointer-receiver methods when a copy can be made).
func inspectCollectMethods(rv reflect.Value, add func(string, any, error)) {
	t := rv.Type()
	var methodReceiver reflect.Value
	if rv.Kind() == reflect.Pointer {
		methodReceiver = rv
	} else if rv.CanInterface() {
		ptr := reflect.New(t)
		ptr.Elem().Set(rv)
		methodReceiver = ptr
	} else {
		return
	}
	for index := 0; index < methodReceiver.NumMethod(); index++ {
		method := methodReceiver.Type().Method(index)
		value, err := inspectSafeCall(func() (any, error) {
			return methodReceiver.Method(index).Interface(), nil
		})
		add(method.Name, value, err)
	}
}

// render builds the renderables that make up the inspector output, mirroring
// Inspect._render.
func (i *Inspector) render() []RenderableType {
	obj := i.Obj
	renderables := make([]RenderableType, 0)

	attrs := inspectCollectAttributes(obj, false)
	totalItems := len(attrs)
	filtered := make([]inspectAttr, 0, len(attrs))
	for _, attr := range attrs {
		if !i.Dunder && strings.HasPrefix(attr.name, "__") {
			continue
		}
		if !i.Private && strings.HasPrefix(attr.name, "_") {
			continue
		}
		filtered = append(filtered, attr)
	}
	notShownCount := totalItems - len(filtered)
	if i.Sort {
		sort.SliceStable(filtered, func(a, b int) bool {
			left, right := filtered[a], filtered[b]
			if left.callable != right.callable {
				return !left.callable
			}
			return strings.ToLower(strings.Trim(left.name, "_")) < strings.ToLower(strings.Trim(right.name, "_"))
		})
	}

	grid := NewTableGrid(WithTablePadding([2]int{0, 1}))
	grid.AddColumn("", WithColumnJustify(JustifyRight))

	if inspectIsCallable(obj) {
		if signature := i.getSignature("", obj); signature != nil {
			renderables = append(renderables, signature, "")
		}
	}

	if i.Docs {
		if doc, ok := i.formattedDoc(obj); ok {
			docText := NewText(doc, WithTextStyle("inspect.help"))
			renderables = append(renderables, i.highlightText(docText), "")
		}
	}

	if i.Value && !inspectIsClass(obj) && !inspectIsCallable(obj) {
		valuePanel := NewPanel(
			NewPretty(obj,
				WithPrettyIndentGuides(true),
				WithPrettyMaxLength(10),
				WithPrettyMaxString(60),
			),
			WithPanelBorderStyle("inspect.value.border"),
		)
		renderables = append(renderables, valuePanel, "")
	}

	for _, attr := range filtered {
		keyStyle := "inspect.attr"
		if strings.HasPrefix(attr.name, "__") {
			keyStyle = "inspect.attr.dunder"
		}
		keyText := TextAssemble([]any{
			TextPart{Text: attr.name, Style: keyStyle},
			TextPart{Text: " =", Style: "inspect.equals"},
		})
		if attr.err != nil {
			warning := keyText.Copy()
			warning.Stylize("inspect.error")
			grid.AddRow(warning, i.highlightString(inspectErrorRepr(attr.err)))
			continue
		}
		if attr.callable {
			if !i.Methods {
				continue
			}
			signatureText := i.getSignature(attr.name, attr.value)
			if signatureText == nil {
				grid.AddRow(keyText, NewPretty(attr.value, WithPrettyHighlighter(i.inspectorHighlighter())))
			} else {
				if i.Docs {
					if docs, ok := i.formattedDoc(attr.value); ok {
						if strings.Contains(docs, "\n") {
							signatureText.Append("\n")
						} else {
							signatureText.Append(" ")
						}
						doc := i.highlightString(docs)
						doc.Stylize("inspect.doc")
						signatureText.Append(doc)
					}
				}
				grid.AddRow(keyText, signatureText)
			}
		} else {
			grid.AddRow(keyText, NewPretty(attr.value, WithPrettyHighlighter(i.inspectorHighlighter())))
		}
	}

	if grid.RowCount() > 0 {
		renderables = append(renderables, grid)
	} else if notShownCount > 0 {
		message := fmt.Sprintf(
			"[b cyan]%d[/][i] attribute(s) not shown.[/i] Run [b][magenta]inspect[/]([not b]inspect[/])[/b] for options.",
			notShownCount,
		)
		text, err := TextFromMarkup(message)
		if err != nil {
			text = NewText(message)
		}
		renderables = append(renderables, text)
	}
	return renderables
}

// inspectErrorRepr formats an error for display, approximating Python's
// repr(exception).
func inspectErrorRepr(err error) string {
	if repr, ok := err.(interface{ Repr() string }); ok {
		return repr.Repr()
	}
	return fmt.Sprintf("%s(%s)", inspectTypeName(reflect.TypeOf(err)), colorPyRepr(err.Error()))
}

// inspectIsClass reports whether obj represents a class: a reflect.Type value.
func inspectIsClass(obj any) bool {
	_, ok := obj.(reflect.Type)
	return ok
}

// inspectorPanel wraps the rendered inspector contents in the fitted panel
// used by Inspect.__rich__: a rounded border with the "scope.border" style
// and a (0, 1) padding.
func (i *Inspector) inspectorPanel() *Panel {
	return NewPanelFit(
		NewGroup(i.render()...),
		WithPanelTitle(i.Title),
		WithPanelBorderStyle("scope.border"),
		WithPanelPadding([2]int{0, 1}),
	)
}

// Render implements [Renderable]. It mirrors Inspect.__rich__: the contents
// are wrapped in a fitted panel with the "scope.border" border style and a
// (0, 1) padding.
func (i *Inspector) Render(console *Console, options ConsoleOptions) []Segment {
	return i.inspectorPanel().Render(console, options)
}

// Measure implements [Measurable] using the panel measurement.
func (i *Inspector) Measure(console *Console, options ConsoleOptions) Measurement {
	return i.inspectorPanel().Measure(console, options)
}

// ReprMimeBundle implements Jupyter support for the inspector, mirroring
// JupyterMixin._repr_mimebundle_.
func (i *Inspector) ReprMimeBundle(include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), i, include, exclude)
}

// ---------------------------------------------------------------------------
// Type helpers (get_object_types_mro etc.)
// ---------------------------------------------------------------------------

// GetObjectTypesMRO returns the type hierarchy of obj: the type itself
// followed by the types of its embedded struct fields, depth first. Python
// returns the method resolution order of the class; Go has no inheritance or
// MRO, so embedded structs are used as the closest equivalent and no
// builtins.object sentinel is appended.
//
// If obj is a reflect.Type it is used directly; otherwise the dynamic type of
// obj is used.
func GetObjectTypesMRO(obj any) []reflect.Type {
	var t reflect.Type
	if obj == nil {
		return nil
	}
	if typeValue, ok := obj.(reflect.Type); ok {
		t = typeValue
	} else {
		t = reflect.TypeOf(obj)
	}
	result := make([]reflect.Type, 0)
	seen := make(map[reflect.Type]bool)
	var visit func(reflect.Type)
	visit = func(typ reflect.Type) {
		for typ != nil && typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ == nil || seen[typ] {
			return
		}
		seen[typ] = true
		result = append(result, typ)
		if typ.Kind() == reflect.Struct {
			for index := 0; index < typ.NumField(); index++ {
				field := typ.Field(index)
				if field.Anonymous {
					visit(field.Type)
				}
			}
		}
	}
	visit(t)
	return result
}

// GetObjectTypesMROAsStrings returns the type hierarchy of obj as fully
// qualified names, mirroring get_object_types_mro_as_strings. Go builtin
// types are prefixed with "builtins." like Python's builtins.
func GetObjectTypesMROAsStrings(obj any) []string {
	types := GetObjectTypesMRO(obj)
	result := make([]string, len(types))
	for index, typ := range types {
		result[index] = inspectTypeName(typ)
	}
	return result
}

// IsObjectOneOfTypes reports whether obj's type hierarchy contains any of the
// given fully qualified type names, mirroring is_object_one_of_types.
func IsObjectOneOfTypes(obj any, fullyQualifiedTypeNames []string) bool {
	for _, typeName := range GetObjectTypesMROAsStrings(obj) {
		for _, candidate := range fullyQualifiedTypeNames {
			if typeName == candidate {
				return true
			}
		}
	}
	return false
}

// Compile-time checks.
var (
	_ Renderable = (*Inspector)(nil)
	_ Measurable = (*Inspector)(nil)
)
