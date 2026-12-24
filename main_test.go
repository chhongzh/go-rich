package rich

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/json"
	"github.com/chhongzh/go-rich/pretty"
)

func TestGetFileno(t *testing.T) {
	type withFileno struct{ fd int }

	if got := GetFileno(nil); got != nil {
		t.Fatalf("GetFileno(nil) = %v, want nil", *got)
	}
	if got := GetFileno(struct{}{}); got != nil {
		t.Fatalf("GetFileno(struct{}{}) = %v, want nil", *got)
	}
	// A type whose Fileno panics maps to nil.
	if got := GetFileno(panickingFileno{}); got != nil {
		t.Fatalf("GetFileno(panickingFileno) = %v, want nil", *got)
	}
	// Values with an Fd method (such as *os.File) are supported.
	file, err := os.CreateTemp(t.TempDir(), "fileno")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fd := GetFileno(file)
	if fd == nil || *fd != int(file.Fd()) {
		t.Fatalf("GetFileno(*os.File) = %v, want %d", fd, file.Fd())
	}
}

type panickingFileno struct{}

func (panickingFileno) Fileno() int { panic("boom") }

func TestHLSHelpers(t *testing.T) {
	// s == 0 gives grey.
	r, g, b := hlsToRGB(0.5, 0.25, 0.0)
	if r != 0.25 || g != 0.25 || b != 0.25 {
		t.Fatalf("hlsToRGB grey = %v %v %v, want 0.25", r, g, b)
	}
	// Red: h=0, l=0.5, s=1.
	r, g, b = hlsToRGB(0.0, 0.5, 1.0)
	if !approx(r, 1) || !approx(g, 0) || !approx(b, 0) {
		t.Fatalf("hlsToRGB red = %v %v %v", r, g, b)
	}
	// Green: h=1/3.
	r, g, b = hlsToRGB(1.0/3.0, 0.5, 1.0)
	if !approx(r, 0) || !approx(g, 1) || !approx(b, 0) {
		t.Fatalf("hlsToRGB green = %v %v %v", r, g, b)
	}
	// Light lightness branch (l > 0.5) and negative hue wrap.
	if v := hlsV(0.2, 0.8, -0.1); v < 0 || v > 1 {
		t.Fatalf("hlsV negative hue = %v", v)
	}
}

func approx(a, b float64) bool {
	d := a - b
	return d < 1e-9 && d > -1e-9
}

func TestColorBox(t *testing.T) {
	box := ColorBox{}
	opts := geometry.ConsoleOptions{Size: geometry.Size{Width: 10, Height: 5}, MaxWidth: 10, MaxHeight: 5}
	segments := box.Render(nil, opts)
	if len(segments) != 5*(10+1) {
		t.Fatalf("len(segments) = %d, want %d", len(segments), 5*(10+1))
	}
	for i, segment := range segments {
		if (i+1)%(10+1) == 0 {
			if !segment.IsControl() && segment.Text != "\n" {
				t.Fatalf("segment %d = %q, want line break", i, segment.Text)
			}
			continue
		}
		if segment.Text != "▄" || segment.Style == nil || segment.Style.Color == nil || segment.Style.Bgcolor == nil {
			t.Fatalf("segment %d = %+v, want styled ▄", i, segment)
		}
	}
	measurement := box.Measure(nil, opts)
	if measurement.Minimum != 1 || measurement.Maximum != 10 {
		t.Fatalf("Measure = %+v, want {1, 10}", measurement)
	}
}

func TestMakeTestCardMatchesPythonOracle(t *testing.T) {
	expected, err := os.ReadFile(filepath.Join("testdata", "main_card_plain.txt"))
	if err != nil {
		t.Fatal(err)
	}
	buffer := &bytes.Buffer{}
	console := consolepkg.NewConsole(
		consolepkg.WithFile(buffer),
		consolepkg.WithWidth(80),
		consolepkg.WithColorSystem(color.ColorSystemNone),
		consolepkg.WithForceTerminal(false),
		consolepkg.WithEnviron(map[string]string{}),
	)
	console.Print(MakeTestCard())
	got := buffer.String()
	want := string(expected)
	if strings.Contains(want, "\r\n") {
		want = strings.ReplaceAll(want, "\r\n", "\n")
	}
	if got != want {
		gotLines := strings.Split(got, "\n")
		wantLines := strings.Split(want, "\n")
		for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
			var g, w string
			if i < len(gotLines) {
				g = gotLines[i]
			}
			if i < len(wantLines) {
				w = wantLines[i]
			}
			if g != w {
				t.Fatalf("line %d differs:\n got: %q\nwant: %q", i+1, g, w)
			}
		}
		t.Fatalf("output differs (lengths %d vs %d)", len(got), len(want))
	}
}

func TestRoundAndFormat(t *testing.T) {
	if v := roundOne(12.345); v != 12.3 {
		t.Fatalf("roundOne(12.345) = %v", v)
	}
	if got := formatFloat(12.0); got != "12.0" {
		t.Fatalf("formatFloat(12.0) = %q", got)
	}
	if got := formatFloat(12.3); got != "12.3" {
		t.Fatalf("formatFloat(12.3) = %q", got)
	}
}

func TestLoadIPythonExtension(t *testing.T) {
	// Must not panic.
	LoadIPythonExtension(nil)
}

func TestOrderedMap(t *testing.T) {
	m := pretty.NewOrderedMap[string, int]().Set("b", 2).Set("a", 1).Set("b", 3)
	if m.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", m.Len())
	}
	if m.Empty() {
		t.Fatal("Empty() = true for a populated map")
	}
	if value, ok := m.Get("b"); !ok || value != 3 {
		t.Fatalf("Get(b) = %v, %v, want 3, true", value, ok)
	}
	if _, ok := m.Get("missing"); ok {
		t.Fatal("Get(missing) should not be found")
	}

	// All, Keys and Values iterate in insertion order.
	var keys []string
	var values []int
	for key, value := range m.All() {
		keys = append(keys, key)
		values = append(values, value)
	}
	if !slices.Equal(keys, []string{"b", "a"}) || !slices.Equal(values, []int{3, 1}) {
		t.Fatalf("All() = %v %v, want [b a] [3 1]", keys, values)
	}
	keys = nil
	for key := range m.Keys() {
		keys = append(keys, key)
	}
	if !slices.Equal(keys, []string{"b", "a"}) {
		t.Fatalf("Keys() = %v, want [b a]", keys)
	}
	values = nil
	for value := range m.Values() {
		values = append(values, value)
	}
	if !slices.Equal(values, []int{3, 1}) {
		t.Fatalf("Values() = %v, want [3 1]", values)
	}
	// Breaking out of the loop stops iteration.
	visited := 0
	for range m.All() {
		visited++
		break
	}
	if visited != 1 {
		t.Fatalf("All() visited %d entries before break, want 1", visited)
	}

	// Delete keeps the order of the remaining keys and the index in sync.
	if !m.Delete("b") || m.Delete("b") {
		t.Fatal("Delete(b) should report true exactly once")
	}
	if m.Len() != 1 {
		t.Fatalf("Len() after Delete = %d, want 1", m.Len())
	}
	if value, ok := m.Get("a"); !ok || value != 1 {
		t.Fatalf("Get(a) after Delete = %v, %v, want 1, true", value, ok)
	}
	m.Set("c", 4)
	keys = keys[:0]
	for key := range m.Keys() {
		keys = append(keys, key)
	}
	if !slices.Equal(keys, []string{"a", "c"}) {
		t.Fatalf("Keys() after Delete/Set = %v, want [a c]", keys)
	}
	m.Clear()
	if !m.Empty() || m.Len() != 0 {
		t.Fatal("Clear() did not empty the map")
	}

	// The zero value is ready to use.
	var zero pretty.OrderedMap[string, int]
	if !zero.Empty() {
		t.Fatal("zero OrderedMap should be empty")
	}
	zero.Set("x", 7)
	if value, ok := zero.Get("x"); !ok || value != 7 {
		t.Fatalf("zero-value Get(x) = %v, %v, want 7, true", value, ok)
	}

	// A nil map is empty for readers and a no-op for writers.
	var nilMap *pretty.OrderedMap[string, int]
	nilMap.Set("x", 1)
	if nilMap.Len() != 0 {
		t.Fatal("nil OrderedMap Len() should be 0")
	}
	if _, ok := nilMap.Get("x"); ok {
		t.Fatal("nil OrderedMap Get should fail")
	}
	if nilMap.Delete("x") {
		t.Fatal("nil OrderedMap Delete should report false")
	}
	for range nilMap.All() {
		t.Fatal("nil OrderedMap All should yield nothing")
	}
	for range nilMap.Keys() {
		t.Fatal("nil OrderedMap Keys should yield nothing")
	}
	for range nilMap.Values() {
		t.Fatal("nil OrderedMap Values should yield nothing")
	}

	// Pretty renders entries in insertion order.
	prettyData := pretty.NewOrderedMap[string, any]().Set("b", 2).Set("a", 1)
	if !pretty.IsExpandable(prettyData) || pretty.IsExpandable(nilMap) {
		t.Fatal("IsExpandable should be true for a populated OrderedMap and false for a nil one")
	}
	console := consolepkg.NewConsole(consolepkg.WithWidth(40), consolepkg.WithColorSystem(color.ColorSystemNone), consolepkg.WithEnviron(map[string]string{}))
	buffer := &bytes.Buffer{}
	console.SetFile(buffer)
	console.Print(pretty.NewPretty(prettyData, pretty.WithPrettyExpandAll(true)))
	got := buffer.String()
	if !strings.Contains(got, "'b': 2,\n    'a': 1") {
		t.Fatalf("Pretty(OrderedMap) = %q, want insertion order", got)
	}
	// Non-string keys keep their insertion order too.
	intKeys := pretty.NewOrderedMap[int, string]().Set(2, "b").Set(1, "a")
	buffer.Reset()
	console.Print(pretty.NewPretty(intKeys, pretty.WithPrettyExpandAll(true)))
	if got := buffer.String(); !strings.Contains(got, "2: 'b',\n    1: 'a'") {
		t.Fatalf("Pretty(OrderedMap[int]) = %q, want insertion order", got)
	}
	// Cycles are detected instead of recursing forever.
	cyclic := pretty.NewOrderedMap[string, any]()
	cyclic.Set("self", cyclic)
	buffer.Reset()
	console.Print(pretty.NewPretty(cyclic, pretty.WithPrettyExpandAll(true)))
	if got := buffer.String(); !strings.Contains(got, "'self': ...") {
		t.Fatalf("Pretty(cyclic OrderedMap) = %q, want cycle marker", got)
	}
	empty := pretty.NewOrderedMap[string, any]()
	buffer.Reset()
	console.Print(pretty.NewPretty(empty))
	if !strings.Contains(buffer.String(), "{}") {
		t.Fatal("empty OrderedMap should render {}")
	}
	var nilOrdered *pretty.OrderedMap[string, any]
	buffer.Reset()
	console.Print(pretty.NewPretty(nilOrdered))
	if !strings.Contains(buffer.String(), "None") {
		t.Fatal("nil OrderedMap should render None")
	}

	// JSON encodes entries in insertion order, ignoring sort_keys=false.
	jsonData := pretty.NewOrderedMap[string, any]().Set("zeta", 1).Set("alpha", 2).Set("mid", []any{true, nil})
	buffer.Reset()
	console.Print(json.NewJSONFromData(jsonData))
	wantJSON := "{\n  \"zeta\": 1,\n  \"alpha\": 2,\n  \"mid\": [\n    true,\n    null\n  ]\n}\n"
	if got := buffer.String(); got != wantJSON {
		t.Fatalf("JSON(OrderedMap) = %q, want %q", got, wantJSON)
	}
	// Sort keys still sorts ordered maps when requested.
	buffer.Reset()
	console.Print(json.NewJSONFromData(jsonData, json.WithJSONSortKeys(true)))
	if got := buffer.String(); !strings.Contains(got, "\"alpha\": 2,\n  \"mid\": [") {
		t.Fatalf("JSON(OrderedMap, sort_keys) = %q, want sorted keys", got)
	}
	// A nil OrderedMap encodes as null.
	var nilJSON *pretty.OrderedMap[string, any]
	buffer.Reset()
	console.Print(json.NewJSONFromData(nilJSON))
	if got := buffer.String(); got != "null\n" {
		t.Fatalf("JSON(nil OrderedMap) = %q, want null", got)
	}
	// Circular ordered maps are rejected by the JSON encoder.
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("NewJSONFromData(cyclic) should panic")
		}
		if _, ok := recovered.(*json.JSONEncodeError); !ok {
			t.Fatalf("NewJSONFromData(cyclic) panic = %T, want *JSONEncodeError", recovered)
		}
	}()
	json.NewJSONFromData(cyclic)
}
