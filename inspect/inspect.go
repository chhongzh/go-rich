package inspect

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"slices"
	sortpkg "sort"
	"strings"

	"github.com/chhongzh/go-rich/color"
	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/jupyter"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/table"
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

// Inspector is a renderable which displays information about an object. It
// mirrors rich._inspect.Inspect.
//
// The type is named Inspector in Go because the package level [Inspect]
// function mirrors rich.inspect (they would collide under the same name).
type Inspector struct {
	// Highlighter is applied to titles, signatures, docs and values.
	Highlighter core.Highlighter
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
type InspectRenderable = Inspector //nolint:revive // established public API name

// InspectOption configures [NewInspector] and [Inspect].
type InspectOption func(*InspectConfig) //nolint:revive // established public API name

type InspectConfig struct { //nolint:revive // established public API name
	title       any
	help        bool
	methods     bool
	docs        bool
	private     bool
	dunder      bool
	sort        bool
	all         bool
	value       bool
	highlighter core.Highlighter
	console     core.Console
}

// WithInspectTitle sets the title displayed over the inspect result
// (Python's title argument).
func WithInspectTitle(title any) InspectOption {
	return func(config *InspectConfig) { config.title = title }
}

// WithInspectHelp shows full help text rather than just the first paragraph.
func WithInspectHelp(help bool) InspectOption {
	return func(config *InspectConfig) { config.help = help }
}

// WithInspectMethods enables inspection of callables.
func WithInspectMethods(methods bool) InspectOption {
	return func(config *InspectConfig) { config.methods = methods }
}

// WithInspectDocs enables rendering of documentation.
func WithInspectDocs(docs bool) InspectOption {
	return func(config *InspectConfig) { config.docs = docs }
}

// WithInspectPrivate shows private attributes (beginning with an underscore).
func WithInspectPrivate(private bool) InspectOption {
	return func(config *InspectConfig) { config.private = private }
}

// WithInspectDunder shows attributes beginning with a double underscore.
func WithInspectDunder(dunder bool) InspectOption {
	return func(config *InspectConfig) { config.dunder = dunder }
}

// WithInspectSort enables or disables sorting of attributes.
func WithInspectSort(sortAttributes bool) InspectOption {
	return func(config *InspectConfig) { config.sort = sortAttributes }
}

// WithInspectAll shows all attributes (enables methods, private and dunder).
func WithInspectAll(all bool) InspectOption {
	return func(config *InspectConfig) { config.all = all }
}

// WithInspectValue enables or disables pretty printing the object's value.
func WithInspectValue(value bool) InspectOption {
	return func(config *InspectConfig) { config.value = value }
}

// WithInspectHighlighter sets the highlighter used by the inspector.
func WithInspectHighlighter(highlighter core.Highlighter) InspectOption {
	return func(config *InspectConfig) { config.highlighter = highlighter }
}

// WithInspectConsole selects the console used by [Inspect].
func WithInspectConsole(console core.Console) InspectOption {
	return func(config *InspectConfig) { config.console = console }
}

// NewInspector creates an Inspector for obj. Like rich._inspect.Inspect its
// `all` argument defaults to true (so methods, private and dunder attributes
// are shown by default); the package-level [Inspect] function defaults `all`
// to false, matching rich.inspect.
func NewInspector(obj any, opts ...InspectOption) *Inspector {
	config := InspectConfig{
		docs:  true,
		sort:  true,
		all:   true,
		value: true,
	}
	applyInspectOptions(&config, opts)
	return buildInspector(obj, &config)
}

// applyInspectOptions applies each non-nil option to config.
func applyInspectOptions(config *InspectConfig, opts []InspectOption) {
	for _, option := range opts {
		if option != nil {
			option(config)
		}
	}
}

// inspectTitleTruthy reports whether a title value is truthy in Python's
// sense (nil, an empty string or an empty Text are falsy).
func InspectTitleTruthy(title any) bool { //nolint:revive // established public API name
	switch value := title.(type) {
	case nil:
		return false
	case string:
		return value != ""
	case *core.Text:
		return value != nil && value.Len() > 0
	case core.Text:
		return value.Len() > 0
	}
	return true
}

// buildInspector finalises the configuration and constructs an Inspector.
func buildInspector(obj any, config *InspectConfig) *Inspector {
	highlighter := config.highlighter
	if highlighter == nil {
		highlighter = core.NewReprHighlighter()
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
	if !InspectTitleTruthy(title) {
		title = InspectorMakeTitle(obj, highlighter)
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
	config := InspectConfig{
		docs:  true,
		sort:  true,
		value: true,
	}
	applyInspectOptions(&config, opts)
	// Special case for inspect(inspect), mirroring rich.inspect.
	if InspectIsInspectFunction(obj) {
		config.help = true
		config.methods = true
		config.docs = true
	}
	console := config.console
	if console == nil {
		console = core.GetConsole()
	}
	console.Print(buildInspector(obj, &config))
}

// inspectIsInspectFunction reports whether obj is the package-level Inspect
// function itself (Python's `obj is inspect`).
func InspectIsInspectFunction(obj any) bool { //nolint:revive // established public API name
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
func (i *Inspector) inspectorHighlighter() core.Highlighter {
	if i.Highlighter == nil {
		return core.NewReprHighlighter()
	}
	return i.Highlighter
}

// highlightText applies the inspector's highlighter to text.
func (i *Inspector) highlightText(text *core.Text) *core.Text {
	highlighter := i.inspectorHighlighter()
	highlighter.Highlight(text)
	return text
}

// highlightString highlights a string and returns the resulting Text.
func (i *Inspector) highlightString(text string) *core.Text {
	result := core.NewText(text)
	return i.highlightText(result)
}

// inspectorTypeTitle returns the Python-style title for a Go type. Pointer
// types are shown as their element type, since Go pointers play the role of
// references to instances of the type.
func InspectorTypeTitle(t reflect.Type) string {
	if t == nil {
		return "<class 'NoneType'>"
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return fmt.Sprintf("<class '%s'>", inspectDisplayTypeName(t))
}

// inspectDisplayTypeName returns the baseline single-package display name for
// a Go type, mapping subpackage types back to the public rich package.
func inspectDisplayTypeName(t reflect.Type) string {
	name := t.String()
	if path := t.PkgPath(); strings.HasPrefix(path, "github.com/chhongzh/go-rich/") {
		pkg := path[strings.LastIndex(path, "/")+1:]
		if strings.HasPrefix(name, pkg+".") {
			return "rich." + strings.TrimPrefix(name, pkg+".")
		}
	}
	return name
}

// inspectorFuncName returns the fully qualified name of a function value.
func InspectorFuncName(value any) string {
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
func InspectorMakeTitle(obj any, highlighter core.Highlighter) *core.Text {
	var titleStr string
	switch value := obj.(type) {
	case nil:
		titleStr = "<class 'NoneType'>"
	case reflect.Type:
		titleStr = fmt.Sprintf("<class '%s'>", inspectDisplayTypeName(value))
	default:
		rv := reflect.ValueOf(obj)
		if rv.Kind() == reflect.Func {
			name := InspectorFuncName(obj)
			if name == "" {
				name = rv.Type().String()
			}
			titleStr = fmt.Sprintf("<function %s>", name)
		} else {
			titleStr = InspectorTypeTitle(rv.Type())
		}
	}
	text := core.NewText(titleStr)
	if highlighter != nil {
		highlighter.Highlight(text)
	}
	return text
}

// inspectSignature returns the signature string for a callable or class,
// including the trailing ":" used by Python's _get_signature. The second
// result is false when obj has no signature (Python's TypeError case).
func InspectSignature(obj any) (string, bool) { //nolint:revive // established public API name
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
func (i *Inspector) GetSignature(name string, obj any) *core.Text {
	signature, ok := InspectSignature(obj)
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
		qualname = InspectorFuncName(obj)
	}

	prefixStyle := "inspect." + strings.ReplaceAll(prefix, " ", "_")
	return core.TextAssemble([]any{
		core.TextPart{Text: prefix + " ", Style: prefixStyle},
		core.TextPart{Text: qualname, Style: "inspect.callable"},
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
	docs := InspectCleanDoc(documented.Doc())
	docs = strings.TrimSpace(docs)
	if !i.Help {
		docs = InspectFirstParagraph(docs)
	}
	return core.EscapeControlCodes(docs), true
}

// inspectFirstParagraph returns the first paragraph of a docstring.
func InspectFirstParagraph(doc string) string { //nolint:revive // established public API name
	paragraph, _, _ := strings.Cut(doc, "\n\n")
	return paragraph
}

// inspectCleanDoc cleans up indentation in a docstring like
// inspect.cleandoc: tabs are expanded, the common leading whitespace of lines
// after the first is removed and leading/trailing blank lines are stripped.
func InspectCleanDoc(doc string) string { //nolint:revive // established public API name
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
func InspectTypeName(t reflect.Type) string { //nolint:revive // established public API name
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
func InspectSafeCall(fn func() (any, error)) (value any, err error) { //nolint:revive // established public API name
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
		if typeValue, ok := obj.(reflect.Type); ok {
			target := typeValue
			if target.Kind() == reflect.Pointer {
				target = target.Elem()
			}
			InspectCollectTypeAttributes(target, reflect.Value{}, add)
		} else if rv := reflect.ValueOf(obj); rv.IsValid() {
			inspectCollectReflectedAttributes(rv, add)
		}
	}

	result := make([]inspectAttr, 0, len(attrs))
	for _, attr := range attrs {
		result = append(result, attr)
	}
	inspectSortAttributes(result, sortAttributes)
	return result
}

// inspectCollectReflectedAttributes adds the attributes discovered from a
// reflection value.
func inspectCollectReflectedAttributes(rv reflect.Value, add func(string, any, error)) {
	switch rv.Kind() {
	case reflect.Struct:
		inspectCollectStructFields(rv, add)
	case reflect.Pointer:
		if rv.Type().Elem().Kind() == reflect.Struct {
			if rv.IsNil() {
				inspectCollectNilPointerFields(rv.Type().Elem(), add)
			} else {
				inspectCollectStructFields(rv.Elem(), add)
			}
		}
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			iter := rv.MapRange()
			for iter.Next() {
				add(iter.Key().String(), iter.Value().Interface(), nil)
			}
		}
	}
	InspectCollectMethods(rv, add)
}

// inspectCollectNilPointerFields adds the exported fields of a struct as
// failed attributes, as reading them from a nil pointer would panic.
func inspectCollectNilPointerFields(t reflect.Type, add func(string, any, error)) {
	for index := 0; index < t.NumField(); index++ {
		field := t.Field(index)
		if field.PkgPath == "" {
			add(field.Name, nil, fmt.Errorf("invalid memory address or nil pointer dereference"))
		}
	}
}

// inspectSortAttributes sorts attributes by name, or with callables first when
// sortAttributes is true.
func inspectSortAttributes(attrs []inspectAttr, sortAttributes bool) {
	if sortAttributes {
		inspectSortCallableFirst(attrs)
		return
	}
	sortpkg.SliceStable(attrs, func(a, b int) bool { return attrs[a].name < attrs[b].name })
}

// inspectSortCallableFirst sorts callables first, comparing lowercased names
// with leading and trailing underscores ignored.
func inspectSortCallableFirst(attrs []inspectAttr) {
	sortpkg.SliceStable(attrs, func(a, b int) bool {
		left, right := attrs[a], attrs[b]
		if left.callable != right.callable {
			return !left.callable
		}
		return strings.ToLower(strings.Trim(left.name, "_")) < strings.ToLower(strings.Trim(right.name, "_"))
	})
}

// inspectCollectTypeAttributes adds the fields and methods of a type.
func InspectCollectTypeAttributes(t reflect.Type, receiver reflect.Value, add func(string, any, error)) { //nolint:revive // established public API name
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
			value, err = InspectSafeCall(func() (any, error) {
				ptr := reflect.New(t)
				if t.Kind() == reflect.Pointer {
					ptr = reflect.New(t.Elem())
				}
				ptr.Elem().Set(receiver)
				return ptr.Method(index).Interface(), nil
			})
		} else {
			// No receiver: create a zero value of the type to obtain the
			// method value.
			value, err = InspectSafeCall(func() (any, error) {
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
		value, err := InspectSafeCall(func() (any, error) {
			return rv.Field(index).Interface(), nil
		})
		add(field.Name, value, err)
	}
}

// inspectCollectMethods adds the exported methods of a value (including
// pointer-receiver methods when a copy can be made).
func InspectCollectMethods(rv reflect.Value, add func(string, any, error)) { //nolint:revive // established public API name
	t := rv.Type()
	var methodReceiver reflect.Value
	switch {
	case rv.Kind() == reflect.Pointer:
		methodReceiver = rv
	case rv.CanInterface():
		ptr := reflect.New(t)
		ptr.Elem().Set(rv)
		methodReceiver = ptr
	default:
		return
	}
	for index := 0; index < methodReceiver.NumMethod(); index++ {
		method := methodReceiver.Type().Method(index)
		value, err := InspectSafeCall(func() (any, error) {
			return methodReceiver.Method(index).Interface(), nil
		})
		add(method.Name, value, err)
	}
}

// render builds the renderables that make up the inspector output, mirroring
// Inspect._render.
func (i *Inspector) render() []geometry.RenderableType {
	obj := i.Obj
	attrs := inspectCollectAttributes(obj, false)
	filtered := i.filterAttributes(attrs)
	notShownCount := len(attrs) - len(filtered)
	if i.Sort {
		inspectSortCallableFirst(filtered)
	}

	grid := table.NewTableGrid(table.WithTablePadding([2]int{0, 1}))
	grid.AddColumn("", table.WithColumnJustify(geometry.JustifyRight))

	renderables := make([]geometry.RenderableType, 0)
	renderables = append(renderables, i.renderSignature(obj)...)
	renderables = append(renderables, i.renderDocs(obj)...)
	renderables = append(renderables, i.renderValue(obj)...)
	i.renderAttributeRows(grid, filtered)

	if grid.RowCount() > 0 {
		renderables = append(renderables, grid)
	} else if notShownCount > 0 {
		renderables = append(renderables, inspectNotShownMessage(notShownCount))
	}
	return renderables
}

// filterAttributes applies the Dunder and Private visibility filters.
func (i *Inspector) filterAttributes(attrs []inspectAttr) []inspectAttr {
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
	return filtered
}

// renderSignature returns the formatted signature of a callable object.
func (i *Inspector) renderSignature(obj any) []geometry.RenderableType {
	if !inspectIsCallable(obj) {
		return nil
	}
	signature := i.GetSignature("", obj)
	if signature == nil {
		return nil
	}
	return []geometry.RenderableType{signature, ""}
}

// renderDocs returns the formatted documentation of obj.
func (i *Inspector) renderDocs(obj any) []geometry.RenderableType {
	if !i.Docs {
		return nil
	}
	doc, ok := i.formattedDoc(obj)
	if !ok {
		return nil
	}
	docText := core.NewText(doc, core.WithTextStyle("inspect.help"))
	return []geometry.RenderableType{i.highlightText(docText), ""}
}

// renderValue pretty prints the value of a non-callable object.
func (i *Inspector) renderValue(obj any) []geometry.RenderableType {
	if !i.Value || inspectIsClass(obj) || inspectIsCallable(obj) {
		return nil
	}
	valuePanel := panel.NewPanel(
		pretty.NewPretty(obj,
			pretty.WithPrettyIndentGuides(true),
			pretty.WithPrettyMaxLength(10),
			pretty.WithPrettyMaxString(60),
		),
		panel.WithPanelBorderStyle("inspect.value.border"),
	)
	return []geometry.RenderableType{valuePanel, ""}
}

// renderAttributeRows adds one row per visible attribute to grid.
func (i *Inspector) renderAttributeRows(grid *table.Table, attrs []inspectAttr) {
	for _, attr := range attrs {
		keyStyle := "inspect.attr"
		if strings.HasPrefix(attr.name, "__") {
			keyStyle = "inspect.attr.dunder"
		}
		keyText := core.TextAssemble([]any{
			core.TextPart{Text: attr.name, Style: keyStyle},
			core.TextPart{Text: " =", Style: "inspect.equals"},
		})
		if attr.err != nil {
			warning := keyText.Copy()
			warning.Stylize("inspect.error")
			grid.AddRow(warning, i.highlightString(InspectErrorRepr(attr.err)))
			continue
		}
		i.renderAttributeValue(grid, keyText, attr)
	}
}

// renderAttributeValue adds the value cell of a single attribute row.
func (i *Inspector) renderAttributeValue(grid *table.Table, keyText *core.Text, attr inspectAttr) {
	if !attr.callable {
		grid.AddRow(keyText, i.prettyValue(attr.value))
		return
	}
	if !i.Methods {
		return
	}
	signatureText := i.GetSignature(attr.name, attr.value)
	if signatureText == nil {
		grid.AddRow(keyText, i.prettyValue(attr.value))
		return
	}
	if i.Docs {
		i.appendSignatureDocs(signatureText, attr.value)
	}
	grid.AddRow(keyText, signatureText)
}

// prettyValue creates a Pretty renderable for value using the inspector's
// highlighter.
func (i *Inspector) prettyValue(value any) *pretty.Pretty {
	return pretty.NewPretty(value, pretty.WithPrettyHighlighter(i.inspectorHighlighter()))
}

// appendSignatureDocs appends the documentation of a callable to its
// signature.
func (i *Inspector) appendSignatureDocs(signatureText *core.Text, value any) {
	docs, ok := i.formattedDoc(value)
	if !ok {
		return
	}
	if strings.Contains(docs, "\n") {
		signatureText.Append("\n")
	} else {
		signatureText.Append(" ")
	}
	doc := i.highlightString(docs)
	doc.Stylize("inspect.doc")
	signatureText.Append(doc)
}

// inspectNotShownMessage returns the message shown when attributes were hidden.
func inspectNotShownMessage(notShownCount int) *core.Text {
	message := fmt.Sprintf(
		"[b cyan]%d[/][i] attribute(s) not shown.[/i] Run [b][magenta]inspect[/]([not b]inspect[/])[/b] for options.",
		notShownCount,
	)
	text, err := core.TextFromMarkup(message)
	if err != nil {
		text = core.NewText(message)
	}
	return text
}

// inspectErrorRepr formats an error for display, approximating Python's
// repr(exception).
func InspectErrorRepr(err error) string { //nolint:revive // established public API name
	if repr, ok := err.(interface{ Repr() string }); ok {
		return repr.Repr()
	}
	return fmt.Sprintf("%s(%s)", InspectTypeName(reflect.TypeOf(err)), color.ColorPyRepr(err.Error()))
}

// inspectIsClass reports whether obj represents a class: a reflect.Type value.
func inspectIsClass(obj any) bool {
	_, ok := obj.(reflect.Type)
	return ok
}

// inspectorPanel wraps the rendered inspector contents in the fitted panel
// used by Inspect.__rich__: a rounded border with the "scope.border" style
// and a (0, 1) padding.
func (i *Inspector) inspectorPanel() *panel.Panel {
	return panel.NewPanelFit(
		core.NewGroup(i.render()...),
		panel.WithPanelTitle(i.Title),
		panel.WithPanelBorderStyle("scope.border"),
		panel.WithPanelPadding([2]int{0, 1}),
	)
}

// Render implements [Renderable]. It mirrors Inspect.__rich__: the contents
// are wrapped in a fitted panel with the "scope.border" border style and a
// (0, 1) padding.
func (i *Inspector) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	return i.inspectorPanel().Render(console, options)
}

// Measure implements [Measurable] using the panel measurement.
func (i *Inspector) Measure(console core.Console, options geometry.ConsoleOptions) core.Measurement {
	return i.inspectorPanel().Measure(console, options)
}

// ReprMimeBundle implements Jupyter support for the inspector, mirroring
// JupyterMixin._repr_mimebundle_.
func (i *Inspector) ReprMimeBundle(include, exclude []string) map[string]string {
	return jupyter.RenderMimeBundle(core.GetConsole(), i, include, exclude)
}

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
		result[index] = InspectTypeName(typ)
	}
	return result
}

// IsObjectOneOfTypes reports whether obj's type hierarchy contains any of the
// given fully qualified type names, mirroring is_object_one_of_types.
func IsObjectOneOfTypes(obj any, fullyQualifiedTypeNames []string) bool {
	for _, typeName := range GetObjectTypesMROAsStrings(obj) {
		if slices.Contains(fullyQualifiedTypeNames, typeName) {
			return true
		}
	}
	return false
}

// Compile-time checks.
var (
	_ core.Renderable = (*Inspector)(nil)
	_ core.Measurable = (*Inspector)(nil)
)
