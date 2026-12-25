package richtest

import (
	"reflect"
	"testing"

	fieldspkg "github.com/chhongzh/go-rich/fields"
	progresspkg "github.com/chhongzh/go-rich/progress"
	"github.com/chhongzh/go-rich/traceback"
)

type fieldsEmbeddedBase struct {
	BaseName string
	Shared   string
}

type fieldsEmbeddedOther struct {
	Shared string
	Other  int
}

type FieldsEmbeddedNamed struct {
	Inner int
}

type FieldsCustomInt int

type fieldsEmbeddedCustom struct {
	FieldsCustomInt
	Value string
}

type fieldsSample struct {
	Name       string
	ID         string
	URL        string
	RichTag    string         `rich:"rich_explicit"`
	JSONTag    string         `json:"json_explicit,omitempty"`
	BothTags   string         `rich:"rich_wins" json:"json_loses"`
	RichNoNam  string         `rich:",omitempty"`
	SkipRich   string         `rich:"-"`
	SkipJSON   string         `json:"-"`
	SkipBoth   string         `rich:"-" json:"json_skipped"`
	Optional   string         `rich:"optional,omitempty"`
	Counter    int            `rich:"counter,omitempty"`
	Enabled    bool           `rich:"enabled,omitempty"`
	Items      []int          `rich:"items,omitempty"`
	Meta       map[string]int `rich:"meta,omitempty"`
	Ptr        *int           `rich:"ptr,omitempty"`
	Any        any            `rich:"any,omitempty"`
	unexported string
	EmptyName  string `rich:""`
	EmptyJSON  string `json:",omitempty"`
}

type fieldsWithEmbedded struct {
	fieldsEmbeddedBase
	*fieldsEmbeddedOther
	Name string
	// Shadow overrides the embedded Shared field.
	Shared string
}

type fieldsWithNilEmbedded struct {
	fieldsEmbeddedBase
	*fieldsEmbeddedOther
	Name string
}

type fieldsWithEmbeddedNamed struct {
	FieldsEmbeddedNamed `rich:"named_inner"`
	Top                 int
}

type fieldsWithCustomEmbedded struct {
	fieldsEmbeddedCustom
	Extra string
}

type fieldsEmbeddedUnexported struct {
	Inner string
}

type fieldsWithUnexportedPtrEmbed struct {
	*fieldsEmbeddedUnexported
	Top int
}

// fieldsSelfEmbed embeds a pointer to its own type, which lets a value form an
// embedded pointer cycle.
type fieldsSelfEmbed struct {
	*fieldsSelfEmbed
	Name string
}

type fieldsWithUnicode struct {
	Ångström string
	Éclair   string
}

func TestFieldsOfStruct(t *testing.T) {
	zero := 0
	nonzero := 7
	cyclic := &fieldsSelfEmbed{Name: "cycle"}
	cyclic.fieldsSelfEmbed = cyclic
	tests := []struct {
		name  string
		input any
		want  map[string]any
	}{
		{
			name:  "defaults_lower_first_rune",
			input: struct{ Name, ID, URL string }{Name: "rich", ID: "42", URL: "https://example.com"},
			want:  map[string]any{"name": "rich", "iD": "42", "uRL": "https://example.com"},
		},
		{
			name:  "unicode_first_rune",
			input: fieldsWithUnicode{Ångström: "island", Éclair: "pastry"},
			want:  map[string]any{"ångström": "island", "éclair": "pastry"},
		},
		{
			name:  "tags_and_defaults",
			input: fieldsSample{Name: "n", ID: "i", RichTag: "r", JSONTag: "j", BothTags: "b", SkipRich: "x", SkipJSON: "y", SkipBoth: "z", unexported: "hidden", EmptyName: "e"},
			// json:"json_explicit,omitempty" drops the empty JSONTag; rich:"" with
			// no name falls back to the Go field name; unexported and "-" skipped.
			want: map[string]any{
				"name":          "n",
				"iD":            "i",
				"rich_explicit": "r",
				"json_explicit": "j",
				"rich_wins":     "b",
				"emptyName":     "e",
				"uRL":           "",
			},
		},
		{
			name: "json_tag_used_when_rich_absent",
			input: struct {
				Value string `json:"value_name"`
			}{Value: "v"},
			want: map[string]any{"value_name": "v"},
		},
		{
			name:  "omitempty_full",
			input: fieldsSample{Optional: "set", Counter: 3, Enabled: true, Items: []int{1}, Meta: map[string]int{"a": 1}, Ptr: &nonzero, Any: 5},
			want: map[string]any{
				"name":          "",
				"iD":            "",
				"uRL":           "",
				"rich_explicit": "",
				"rich_wins":     "",
				"optional":      "set",
				"counter":       3,
				"enabled":       true,
				"items":         []int{1},
				"meta":          map[string]int{"a": 1},
				"ptr":           &nonzero,
				"any":           5,
				"emptyName":     "",
			},
		},
		{
			name:  "omitempty_zero_pointer_but_zero_interface_kept",
			input: fieldsSample{Ptr: &zero, Any: 0.0},
			want: map[string]any{
				"name":          "",
				"iD":            "",
				"uRL":           "",
				"rich_explicit": "",
				"rich_wins":     "",
				"ptr":           &zero,
				"any":           0.0,
				"emptyName":     "",
			},
		},
		{
			name:  "pointer_to_struct",
			input: &struct{ Name string }{Name: "rich"},
			want:  map[string]any{"name": "rich"},
		},
		{
			name:  "embedded_flattened_with_precedence",
			input: fieldsWithEmbedded{fieldsEmbeddedBase: fieldsEmbeddedBase{BaseName: "base", Shared: "inner"}, fieldsEmbeddedOther: &fieldsEmbeddedOther{Shared: "other", Other: 2}, Name: "outer", Shared: "outer"},
			want:  map[string]any{"baseName": "base", "shared": "outer", "other": 2, "name": "outer"},
		},
		{
			name:  "embedded_nil_pointer_skipped",
			input: fieldsWithNilEmbedded{fieldsEmbeddedBase: fieldsEmbeddedBase{BaseName: "base", Shared: "inner"}, Name: "outer"},
			want:  map[string]any{"baseName": "base", "shared": "inner", "name": "outer"},
		},
		{
			name:  "embedded_explicit_tag_not_flattened",
			input: fieldsWithEmbeddedNamed{FieldsEmbeddedNamed: FieldsEmbeddedNamed{Inner: 4}, Top: 1},
			want:  map[string]any{"named_inner": FieldsEmbeddedNamed{Inner: 4}, "top": 1},
		},
		{
			name:  "embedded_pointer_with_explicit_tag",
			input: &fieldsWithEmbeddedNamed{FieldsEmbeddedNamed: FieldsEmbeddedNamed{Inner: 4}, Top: 1},
			want:  map[string]any{"named_inner": FieldsEmbeddedNamed{Inner: 4}, "top": 1},
		},
		{
			name:  "embedded_non_struct",
			input: fieldsWithCustomEmbedded{fieldsEmbeddedCustom: fieldsEmbeddedCustom{FieldsCustomInt: 3, Value: "v"}, Extra: "e"},
			want:  map[string]any{"fieldsCustomInt": FieldsCustomInt(3), "value": "v", "extra": "e"},
		},
		{
			name:  "embedded_unexported_pointer_flattened",
			input: &fieldsWithUnexportedPtrEmbed{fieldsEmbeddedUnexported: &fieldsEmbeddedUnexported{Inner: "x"}, Top: 2},
			want:  map[string]any{"inner": "x", "top": 2},
		},
		{
			name:  "embedded_pointer_cycle_not_followed",
			input: cyclic,
			want:  map[string]any{"name": "cycle"},
		},
		{
			name:  "empty_struct",
			input: struct{}{},
			want:  map[string]any{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := fieldspkg.FieldsOf(test.input)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("FieldsOf(%#v) = %#v, want %#v", test.input, got, test.want)
			}
			// Conversion must be deterministic.
			if again := fieldspkg.FieldsOf(test.input); !reflect.DeepEqual(again, got) {
				t.Fatalf("FieldsOf is not deterministic: first %#v, second %#v", got, again)
			}
		})
	}
}

func TestFieldsOfNilAndUnsupported(t *testing.T) {
	var nilStruct *FieldsEmbeddedNamed
	var nilAny any
	var selfInterface any
	selfInterface = &selfInterface
	tests := []struct {
		name  string
		input any
	}{
		{"nil_interface", nil},
		{"typed_nil_pointer", nilStruct},
		{"typed_nil_interface", nilAny},
		{"non_struct_integer", 42},
		{"non_struct_string", "text"},
		{"non_struct_slice", []int{1, 2}},
		{"nil_map", map[string]any(nil)},
		{"non_string_key_map", map[int]string{1: "one"}},
		{"self_referential_interface", selfInterface},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := fieldspkg.FieldsOf(test.input)
			if got == nil {
				t.Fatal("FieldsOf returned nil map, want non-nil empty map")
			}
			if len(got) != 0 {
				t.Fatalf("FieldsOf(%#v) = %#v, want empty map", test.input, got)
			}
		})
	}
}

func TestFieldsOfMapPassthrough(t *testing.T) {
	t.Run("any_map", func(t *testing.T) {
		input := map[string]any{"name": "rich", "count": 3}
		got := fieldspkg.FieldsOf(input)
		if !reflect.DeepEqual(got, input) {
			t.Fatalf("FieldsOf(map) = %#v, want %#v", got, input)
		}
		got["name"] = "changed"
		if input["name"] != "rich" {
			t.Fatal("FieldsOf result aliases the input map")
		}
	})
	t.Run("typed_map", func(t *testing.T) {
		input := map[string]string{"filename": "a.txt"}
		got := fieldspkg.FieldsOf(input)
		want := map[string]any{"filename": "a.txt"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("FieldsOf(map[string]string) = %#v, want %#v", got, want)
		}
	})
}

func TestFieldsOfWithTaskOptions(t *testing.T) {
	progress := progresspkg.NewProgress(nil, progresspkg.WithProgressAutoRefresh(false))
	taskID := progress.AddTask(
		"",
		progresspkg.WithAddTaskFields(fieldspkg.FieldsOf(struct {
			Action string
			Name   string
		}{Action: "installing", Name: "one"})),
	)
	tasks := progress.Tasks()
	if len(tasks) != 1 || tasks[0].ID != taskID {
		t.Fatalf("Tasks() = %v, want single task %d", tasks, taskID)
	}
	want := map[string]any{"action": "installing", "name": "one"}
	if !reflect.DeepEqual(tasks[0].Fields, want) {
		t.Fatalf("task.Fields = %#v, want %#v", tasks[0].Fields, want)
	}
}

func TestFieldsOfGenericInference(t *testing.T) {
	type point struct {
		X int
		Y int
	}
	got := fieldspkg.FieldsOf(point{X: 1, Y: 2})
	want := map[string]any{"x": 1, "y": 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FieldsOf(point) = %#v, want %#v", got, want)
	}
	var nilPoint *point
	if fields := fieldspkg.FieldsOf(nilPoint); fields == nil || len(fields) != 0 {
		t.Fatalf("FieldsOf(nil point) = %#v, want empty non-nil map", fields)
	}
	if fields := fieldspkg.FieldsOf[any](nil); fields == nil || len(fields) != 0 {
		t.Fatalf("FieldsOf[any](nil) = %#v, want empty non-nil map", fields)
	}
	// Passing a typed map still copies entries into map[string]any.
	typedMap := map[string]int{"count": 3}
	if got, want := fieldspkg.FieldsOf(typedMap), map[string]any{"count": 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FieldsOf(map[string]int) = %#v, want %#v", got, want)
	}
}

func TestProgressAddTaskOf(t *testing.T) {
	type appFields struct {
		Name string
	}
	type stepFields struct {
		Action string
		Name   string
	}
	progress := progresspkg.NewProgress(nil, progresspkg.WithProgressAutoRefresh(false))
	appTask := progress.AddTaskOf("Installing", appFields{Name: "one"}, progresspkg.WithAddTaskTotalValue(4))
	stepTask := progress.AddTaskOf("", stepFields{Action: "installing", Name: "one"})
	mapTask := progress.AddTaskOf("", map[string]any{"k": "v"})
	overrideTask := progress.AddTaskOf("overridden", appFields{Name: "two"},
		progresspkg.WithAddTaskFields(map[string]any{"name": "old", "stale": true}),
	)

	tasks := progress.Tasks()
	if len(tasks) != 4 {
		t.Fatalf("got %d tasks, want 4", len(tasks))
	}
	wantFields := []map[string]any{
		{"name": "one"},
		{"action": "installing", "name": "one"},
		{"k": "v"},
		{"name": "two"},
	}
	wantIDs := []progresspkg.TaskID{appTask, stepTask, mapTask, overrideTask}
	for index, task := range tasks {
		if task.ID != wantIDs[index] {
			t.Fatalf("task %d ID = %d, want %d", index, task.ID, wantIDs[index])
		}
		if !reflect.DeepEqual(task.Fields, wantFields[index]) {
			t.Fatalf("task %d Fields = %#v, want %#v", index, task.Fields, wantFields[index])
		}
	}
	if appTask != 0 || tasks[0].Total == nil || *tasks[0].Total != 4 {
		t.Fatalf("app task total = %v, want 4", tasks[0].Total)
	}
	if tasks[0].Description != "Installing" || tasks[3].Description != "overridden" {
		t.Fatalf("descriptions = %q, %q", tasks[0].Description, tasks[3].Description)
	}
}

func TestFrameWithLocals(t *testing.T) {
	type locals struct {
		Number  int
		Divisor int
		Result  string `rich:"result,omitempty"`
	}
	frame := traceback.Frame{Filename: "x.go", Lineno: 3, Name: "f"}.WithLocals(locals{Number: 4, Divisor: 2})
	if frame.Filename != "x.go" || frame.Lineno != 3 || frame.Name != "f" {
		t.Fatalf("WithLocals changed frame identity: %+v", frame)
	}
	want := map[string]any{"number": 4, "divisor": 2}
	if !reflect.DeepEqual(frame.Locals, want) {
		t.Fatalf("Locals = %#v, want %#v", frame.Locals, want)
	}
	// Map values pass through and the original frame is untouched.
	original := traceback.Frame{Filename: "y.go"}
	updated := original.WithLocals(map[string]any{"k": 1})
	if original.Locals != nil {
		t.Fatal("WithLocals mutated the receiver")
	}
	if !reflect.DeepEqual(updated.Locals, map[string]any{"k": 1}) {
		t.Fatalf("updated Locals = %#v, want map[k:1]", updated.Locals)
	}
}

func TestProgressUpdateOf(t *testing.T) {
	type stepFields struct {
		Action string
		Name   string
	}
	progress := progresspkg.NewProgress(nil, progresspkg.WithProgressAutoRefresh(false))
	taskID := progress.AddTask("task", progresspkg.WithAddTaskFields(map[string]any{
		"action": "old",
		"name":   "old",
		"keep":   true,
	}))
	// Map fields are merged into the existing task fields.
	progress.UpdateOf(taskID, map[string]any{"action": "new"})
	fields := progress.Tasks()[0].Fields
	want := map[string]any{"action": "new", "name": "old", "keep": true}
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("Fields after map UpdateOf = %#v, want %#v", fields, want)
	}
	// Struct fields are converted with FieldsOf and merged too; the typed
	// fields win over a WithUpdateFields option in the same call.
	progress.UpdateOf(taskID, stepFields{Action: "installing", Name: "one"},
		progresspkg.WithUpdateFields(map[string]any{"name": "ignored"}),
	)
	fields = progress.Tasks()[0].Fields
	want = map[string]any{"action": "installing", "name": "one", "keep": true}
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("Fields after struct UpdateOf = %#v, want %#v", fields, want)
	}
	// Other update options still apply alongside UpdateOf.
	progress.UpdateOf(taskID, stepFields{Action: "done", Name: "one"}, progresspkg.WithUpdateAdvance(2))
	task := progress.Tasks()[0]
	if task.Completed != 2 {
		t.Fatalf("Completed = %v, want 2", task.Completed)
	}
	if task.Fields["action"] != "done" {
		t.Fatalf("action = %v, want done", task.Fields["action"])
	}
}
