package progress

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/core"
	fieldspkg "github.com/chhongzh/go-rich/fields"
	"github.com/chhongzh/go-rich/filesize"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/live"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/spinner"
	tablepkg "github.com/chhongzh/go-rich/table"
)

// TaskID is the identifier of a progress task. It mirrors rich.progress.TaskID.
type TaskID int

// ProgressSample is a sample of progress for a given time. It mirrors
// rich.progress.ProgressSample.
//
//nolint:revive // Exported name is part of the public API.
type ProgressSample struct {
	// Timestamp is the timestamp of the sample, in seconds.
	Timestamp float64
	// Completed is the number of steps completed at the sample.
	Completed float64
}

// Task contains information regarding a progress task. It mirrors
// rich.progress.Task. The fields should be considered read-only outside of
// the Progress class.
type Task struct {
	// ID is the task ID associated with this task.
	ID TaskID
	// Description is the description of the task.
	Description string
	// Total is the total number of steps in this task, or nil if unknown.
	Total *float64
	// Completed is the number of steps completed.
	Completed float64
	// FinishedTime is the time the task finished, or nil.
	FinishedTime *float64
	// Visible indicates if this task is visible in the progress display.
	Visible bool
	// Fields holds arbitrary fields passed in via Progress.Update.
	Fields map[string]any
	// StartTime is the time this task was started, or nil if not started.
	StartTime *float64
	// StopTime is the time this task was stopped, or nil if not stopped.
	StopTime *float64
	// FinishedSpeed is the last speed for a finished task.
	FinishedSpeed *float64

	getTime  func() float64
	progress []ProgressSample
	mu       *sync.Mutex
}

// TaskOption configures a [Task] created with [NewTask].
type TaskOption func(*Task)

// WithTaskFinishedTime sets the finished time.
func WithTaskFinishedTime(finishedTime *float64) TaskOption {
	return func(task *Task) { task.FinishedTime = finishedTime }
}

// WithTaskVisible sets the visibility of the task (default true).
func WithTaskVisible(visible bool) TaskOption {
	return func(task *Task) { task.Visible = visible }
}

// WithTaskFields sets the arbitrary task fields.
func WithTaskFields(fields map[string]any) TaskOption {
	return func(task *Task) {
		if fields == nil {
			task.Fields = map[string]any{}
		} else {
			task.Fields = fields
		}
	}
}

// WithTaskFinishedSpeed sets the finished speed.
func WithTaskFinishedSpeed(speed *float64) TaskOption {
	return func(task *Task) { task.FinishedSpeed = speed }
}

// NewTask creates a Task. It mirrors the rich.progress.Task dataclass
// constructor: Task(id, description, total, completed, _get_time).
func NewTask(id TaskID, description string, total *float64, completed float64, getTime func() float64, opts ...TaskOption) *Task {
	task := &Task{
		ID:          id,
		Description: description,
		Total:       total,
		Completed:   completed,
		Visible:     true,
		Fields:      map[string]any{},
		getTime:     getTime,
		mu:          &sync.Mutex{},
	}
	if task.getTime == nil {
		task.getTime = func() float64 {
			return float64(time.Now().UnixNano()) / 1e9
		}
	}
	for _, option := range opts {
		if option != nil {
			option(task)
		}
	}
	return task
}

// lockTask locks the task mutex (shared with the owning Progress when the
// task was created by Progress.AddTask).
func (t *Task) lockTask() {
	if t.mu != nil {
		t.mu.Lock()
	}
}

// unlockTask unlocks the task mutex.
func (t *Task) unlockTask() {
	if t.mu != nil {
		t.mu.Unlock()
	}
}

// GetTime returns the current time, in seconds. It mirrors Task.get_time.
func (t *Task) GetTime() float64 {
	if t.getTime == nil {
		return float64(time.Now().UnixNano()) / 1e9
	}
	return t.getTime()
}

// Started reports whether the task has started. It mirrors Task.started.
func (t *Task) Started() bool {
	t.lockTask()
	defer t.unlockTask()
	return t.startTimeLocked() != nil
}

// startTimeLocked returns the start time; the task lock must be held.
func (t *Task) startTimeLocked() *float64 {
	return t.StartTime
}

// Remaining returns the number of steps remaining, or nil if no total was
// set. It mirrors Task.remaining.
func (t *Task) Remaining() *float64 {
	t.lockTask()
	defer t.unlockTask()
	return t.remainingLocked()
}

// remainingLocked implements Remaining; the task lock must be held.
func (t *Task) remainingLocked() *float64 {
	if t.Total == nil {
		return nil
	}
	remaining := *t.Total - t.Completed
	return &remaining
}

// Elapsed returns the time elapsed since the task was started, or nil if the
// task hasn't started. It mirrors Task.elapsed.
func (t *Task) Elapsed() *float64 {
	t.lockTask()
	defer t.unlockTask()
	return t.elapsedLocked()
}

// elapsedLocked implements Elapsed; the task lock must be held.
func (t *Task) elapsedLocked() *float64 {
	if t.StartTime == nil {
		return nil
	}
	if t.StopTime != nil {
		elapsed := *t.StopTime - *t.StartTime
		return &elapsed
	}
	elapsed := t.GetTime() - *t.StartTime
	return &elapsed
}

// Finished reports whether the task has finished. It mirrors Task.finished.
func (t *Task) Finished() bool {
	t.lockTask()
	defer t.unlockTask()
	return t.FinishedTime != nil
}

// finishedLocked implements Finished; the task lock must be held.
func (t *Task) finishedLocked() bool {
	return t.FinishedTime != nil
}

// Percentage returns the progress of the task as a percentage. If a nil
// total was set, it returns 0. It mirrors Task.percentage.
func (t *Task) Percentage() float64 {
	t.lockTask()
	defer t.unlockTask()
	return t.percentageLocked()
}

// percentageLocked implements Percentage; the task lock must be held.
func (t *Task) percentageLocked() float64 {
	if t.Total == nil || *t.Total == 0 {
		return 0.0
	}
	completed := (t.Completed / *t.Total) * 100.0
	return min(100.0, max(0.0, completed))
}

// Speed returns the estimated speed in steps per second, or nil. It mirrors
// Task.speed.
func (t *Task) Speed() *float64 {
	t.lockTask()
	defer t.unlockTask()
	return t.speedLocked()
}

// speedLocked implements Speed; the task lock must be held.
func (t *Task) speedLocked() *float64 {
	if t.StartTime == nil {
		return nil
	}
	if len(t.progress) == 0 {
		return nil
	}
	totalTime := t.progress[len(t.progress)-1].Timestamp - t.progress[0].Timestamp
	if totalTime == 0 {
		return nil
	}
	totalCompleted := 0.0
	for _, sample := range t.progress[1:] {
		totalCompleted += sample.Completed
	}
	speed := totalCompleted / totalTime
	return &speed
}

// TimeRemaining returns the estimated time to completion, or nil if no data.
// It mirrors Task.time_remaining.
func (t *Task) TimeRemaining() *float64 {
	t.lockTask()
	defer t.unlockTask()
	return t.timeRemainingLocked()
}

// timeRemainingLocked implements TimeRemaining; the task lock must be held.
func (t *Task) timeRemainingLocked() *float64 {
	if t.FinishedTime != nil {
		zero := 0.0
		return &zero
	}
	speed := t.speedLocked()
	if speed == nil || *speed == 0 {
		return nil
	}
	remaining := t.remainingLocked()
	if remaining == nil {
		return nil
	}
	estimate := math.Ceil(*remaining / *speed)
	return &estimate
}

// Reset resets progress, mirroring Task._reset.
func (t *Task) Reset() {
	t.lockTask()
	defer t.unlockTask()
	t.resetLocked()
}

// resetLocked implements Reset; the task lock must be held.
func (t *Task) resetLocked() {
	t.progress = nil
	t.FinishedTime = nil
	t.FinishedSpeed = nil
}

// appendSampleLocked appends a progress sample, trimming samples older than
// the speed estimate period and keeping at most 1000 samples. When
// onlyPositive is true the sample is appended only if updateCompleted is
// greater than zero (mirroring Progress.update); otherwise it is always
// appended (mirroring Progress.advance).
func (t *Task) appendSampleLocked(currentTime, updateCompleted, speedEstimatePeriod float64, onlyPositive bool) {
	oldSampleTime := currentTime - speedEstimatePeriod
	progress := t.progress
	start := 0
	for start < len(progress) && progress[start].Timestamp < oldSampleTime {
		start++
	}
	if start > 0 {
		progress = append([]ProgressSample(nil), progress[start:]...)
	}
	if onlyPositive && updateCompleted <= 0 {
		t.progress = progress
		return
	}
	progress = append(progress, ProgressSample{Timestamp: currentTime, Completed: updateCompleted})
	if len(progress) > 1000 {
		progress = progress[len(progress)-1000:]
	}
	t.progress = progress
}

// taskFieldValue is a resolved task attribute for formatTaskText.
type taskFieldValue struct {
	kind int // 0 nil, 1 string, 2 bool, 3 int, 4 float, 5 map
	s    string
	b    bool
	i    int64
	f    float64
	m    map[string]any
}

func taskFieldNil() taskFieldValue { return taskFieldValue{} }

func taskFieldFromFloatPtr(value *float64) taskFieldValue {
	if value == nil {
		return taskFieldNil()
	}
	return taskFieldValue{kind: 4, f: *value}
}

func taskFieldFromAny(value any) taskFieldValue {
	switch v := value.(type) {
	case nil:
		return taskFieldNil()
	case string:
		return taskFieldValue{kind: 1, s: v}
	case bool:
		return taskFieldValue{kind: 2, b: v}
	case int:
		return taskFieldValue{kind: 3, i: int64(v)}
	case int64:
		return taskFieldValue{kind: 3, i: v}
	case float64:
		return taskFieldValue{kind: 4, f: v}
	case map[string]any:
		return taskFieldValue{kind: 5, m: v}
	default:
		return taskFieldValue{kind: 1, s: core.ToString(value)}
	}
}

// formatTaskText formats a TextColumn format string with the task, mirroring
// Python's `text_format.format(task=task)`. Supported fields are task
// attributes (for example "{task.description}",
// "{task.percentage:>3.0f}", "{task.fields[key]}").
func formatTaskText(format string, task *Task) string {
	var builder strings.Builder
	for index := 0; index < len(format); {
		character := format[index]
		switch character {
		case '{':
			if index+1 < len(format) && format[index+1] == '{' {
				builder.WriteByte('{')
				index += 2
				continue
			}
			end := strings.IndexByte(format[index:], '}')
			if end < 0 {
				builder.WriteString(format[index:])
				return builder.String()
			}
			field := format[index+1 : index+end]
			index += end + 1
			builder.WriteString(evalTaskFormatField(field, task))
		case '}':
			if index+1 < len(format) && format[index+1] == '}' {
				builder.WriteByte('}')
				index += 2
				continue
			}
			builder.WriteByte('}')
			index++
		default:
			builder.WriteByte(character)
			index++
		}
	}
	return builder.String()
}

// evalTaskFormatField evaluates one replacement field such as
// "task.percentage:>3.0f".
func evalTaskFormatField(field string, task *Task) string {
	// Split the field name from the conversion and format spec.
	namePart := field
	spec := ""
	conversion := byte(0)
	depth := 0
	for index := 0; index < len(field); index++ {
		switch field[index] {
		case '[':
			depth++
		case ']':
			depth--
		case '!':
			if depth == 0 && conversion == 0 && index+1 < len(field) {
				namePart = field[:index]
				conversion = field[index+1]
				rest := field[index+2:]
				if colon := strings.IndexByte(rest, ':'); colon >= 0 {
					spec = rest[colon+1:]
				}
				index = len(field)
			}
		case ':':
			if depth == 0 {
				namePart = field[:index]
				spec = field[index+1:]
				index = len(field)
			}
		}
	}
	value := resolveTaskField(namePart, task)
	switch conversion {
	case 'r':
		value = taskFieldValue{kind: 1, s: taskFieldRepr(value)}
	case 's':
		value = taskFieldValue{kind: 1, s: taskFieldString(value)}
	}
	return formatTaskFieldValue(value, spec)
}

// resolveTaskField resolves an attribute/index chain against a task.
func resolveTaskField(name string, task *Task) taskFieldValue {
	// Find the end of the base name.
	index := 0
	for index < len(name) && name[index] != '.' && name[index] != '[' {
		index++
	}
	base := name[:index]
	if base != "task" {
		if base == "" {
			return taskFieldNil()
		}
		return taskFieldNil()
	}
	value := taskFieldValue{kind: 0}
	haveValue := false
	for index < len(name) {
		switch name[index] {
		case '.':
			index++
			start := index
			for index < len(name) && name[index] != '.' && name[index] != '[' {
				index++
			}
			attr := name[start:index]
			value = taskAttribute(task, attr)
			haveValue = true
		case '[':
			end := strings.IndexByte(name[index:], ']')
			if end < 0 {
				return taskFieldNil()
			}
			key := name[index+1 : index+end]
			index += end + 1
			switch value.kind {
			case 5:
				raw, ok := value.m[key]
				if !ok {
					panic(fmt.Errorf("progress: unknown task field %s", color.ColorPyRepr(key)))
				}
				value = taskFieldFromAny(raw)
			case 1:
				// String index.
				number, err := strconv.Atoi(key)
				if err != nil {
					panic(fmt.Errorf("progress: unknown task field %s", color.ColorPyRepr(key)))
				}
				runes := []rune(value.s)
				if number < 0 {
					number += len(runes)
				}
				if number < 0 || number >= len(runes) {
					panic(fmt.Errorf("progress: task field string index out of range"))
				}
				value = taskFieldValue{kind: 1, s: string(runes[number])}
			default:
				panic(fmt.Errorf("progress: unknown task field %s", color.ColorPyRepr(key)))
			}
			haveValue = true
		default:
			index++
		}
	}
	if !haveValue {
		// "{task}" formats the task itself; use its repr.
		return taskFieldValue{kind: 1, s: task.Repr()}
	}
	return value
}

// taskAttribute returns the task attribute named attr.
func taskAttribute(task *Task, attr string) taskFieldValue {
	switch attr {
	case "id":
		return taskFieldValue{kind: 3, i: int64(task.ID)}
	case "description":
		return taskFieldValue{kind: 1, s: task.Description}
	case "total":
		return taskFieldFromFloatPtr(task.Total)
	case "completed":
		return taskFieldValue{kind: 4, f: task.Completed}
	case "finished_time":
		return taskFieldFromFloatPtr(task.FinishedTime)
	case "visible":
		return taskFieldValue{kind: 2, b: task.Visible}
	case "fields":
		fields := task.Fields
		if fields == nil {
			fields = map[string]any{}
		}
		return taskFieldValue{kind: 5, m: fields}
	case "start_time":
		return taskFieldFromFloatPtr(task.StartTime)
	case "stop_time":
		return taskFieldFromFloatPtr(task.StopTime)
	case "finished_speed":
		return taskFieldFromFloatPtr(task.FinishedSpeed)
	case "started":
		return taskFieldValue{kind: 2, b: task.Started()}
	case "finished":
		return taskFieldValue{kind: 2, b: task.Finished()}
	case "percentage":
		return taskFieldValue{kind: 4, f: task.Percentage()}
	case "remaining":
		return taskFieldFromFloatPtr(task.Remaining())
	case "elapsed":
		return taskFieldFromFloatPtr(task.Elapsed())
	case "speed":
		return taskFieldFromFloatPtr(task.Speed())
	case "time_remaining":
		return taskFieldFromFloatPtr(task.TimeRemaining())
	}
	panic(fmt.Errorf("progress: unknown task attribute %s", color.ColorPyRepr(attr)))
}

// taskFieldString returns the plain string of a field value.
func taskFieldString(value taskFieldValue) string {
	switch value.kind {
	case 0:
		return "None"
	case 1:
		return value.s
	case 2:
		if value.b {
			return "True"
		}
		return "False"
	case 3:
		return strconv.FormatInt(value.i, 10)
	case 4:
		return pretty.PrettyPyFloatRepr(value.f)
	case 5:
		return fmt.Sprint(value.m)
	}
	return ""
}

// taskFieldRepr returns the Python repr of a field value.
func taskFieldRepr(value taskFieldValue) string {
	switch value.kind {
	case 0:
		return "None"
	case 1:
		return color.ColorPyRepr(value.s)
	case 2, 3, 4:
		return taskFieldString(value)
	}
	return taskFieldString(value)
}

// taskFormatSpec holds a parsed Python format specification.
type taskFormatSpec struct {
	fill       byte
	align      byte
	sign       byte
	zeroPad    bool
	width      int
	grouping   bool
	precision  int
	conversion byte
}

// parseTaskFormatSpec parses
// [[fill]align][sign][#][0][width][,][.precision][type].
func parseTaskFormatSpec(spec string) taskFormatSpec {
	parsed := taskFormatSpec{fill: ' ', precision: -1}
	rest := spec
	if len(rest) >= 2 && strings.IndexByte("<>^=", rest[1]) >= 0 {
		parsed.fill = rest[0]
		parsed.align = rest[1]
		rest = rest[2:]
	} else if len(rest) >= 1 && strings.IndexByte("<>^=", rest[0]) >= 0 {
		parsed.align = rest[0]
		rest = rest[1:]
	}
	if len(rest) > 0 && strings.IndexByte("+- ", rest[0]) >= 0 {
		parsed.sign = rest[0]
		rest = rest[1:]
	}
	if len(rest) > 0 && rest[0] == '#' {
		rest = rest[1:]
	}
	if len(rest) > 0 && rest[0] == '0' {
		parsed.zeroPad = true
		rest = rest[1:]
	}
	parsed.width, rest = taskFormatReadInt(rest)
	if len(rest) > 0 && rest[0] == ',' {
		parsed.grouping = true
		rest = rest[1:]
	}
	if len(rest) > 0 && rest[0] == '.' {
		rest = rest[1:]
		parsed.precision, rest = taskFormatReadInt(rest)
	}
	if len(rest) > 0 {
		parsed.conversion = rest[0]
	}
	return parsed
}

// taskFormatReadInt reads a decimal integer prefix from s.
func taskFormatReadInt(s string) (int, string) {
	value := 0
	for len(s) > 0 && s[0] >= '0' && s[0] <= '9' {
		value = value*10 + int(s[0]-'0')
		s = s[1:]
	}
	return value, s
}

// taskFormatDigits returns the precision, or Python's default of 6.
func taskFormatDigits(precision int) int {
	if precision >= 0 {
		return precision
	}
	return 6
}

// formatTaskFieldValue formats a field value with a Python format spec.
func formatTaskFieldValue(value taskFieldValue, spec string) string {
	if spec == "" {
		return taskFieldString(value)
	}
	format := parseTaskFormatSpec(spec)
	numeric := value.kind == 3 || value.kind == 4 || (value.kind == 2 && format.conversion != 0)
	formatted := formatTaskConversion(value, format)
	if format.sign == '+' && numeric && !strings.HasPrefix(formatted, "-") {
		formatted = "+" + formatted
	} else if format.sign == ' ' && numeric && !strings.HasPrefix(formatted, "-") {
		formatted = " " + formatted
	}
	return taskFormatPad(formatted, format, numeric)
}

// formatTaskConversion formats value according to the conversion type.
func formatTaskConversion(value taskFieldValue, spec taskFormatSpec) string {
	switch spec.conversion {
	case 'f', 'F':
		formatted := formatTaskFloat(taskFieldFloat(value), taskFormatDigits(spec.precision), spec.grouping)
		if spec.conversion == 'F' {
			return strings.ToUpper(formatted)
		}
		return formatted
	case 'e', 'E':
		formatted := strconv.FormatFloat(taskFieldFloat(value), 'e', taskFormatDigits(spec.precision), 64)
		if spec.conversion == 'E' {
			return strings.ToUpper(formatted)
		}
		return formatted
	case 'g', 'G':
		formatted := strconv.FormatFloat(taskFieldFloat(value), 'g', taskFormatDigits(spec.precision), 64)
		if spec.conversion == 'G' {
			return strings.ToUpper(formatted)
		}
		return formatted
	case '%':
		return formatTaskFloat(taskFieldFloat(value)*100, taskFormatDigits(spec.precision), spec.grouping) + "%"
	case 'd':
		return taskFieldIntString(value, 10, spec.grouping)
	case 'b':
		return strconv.FormatInt(taskFieldInt(value), 2)
	case 'o':
		return strconv.FormatInt(taskFieldInt(value), 8)
	case 'x':
		return strconv.FormatInt(taskFieldInt(value), 16)
	case 'X':
		return strings.ToUpper(strconv.FormatInt(taskFieldInt(value), 16))
	case 's':
		return formatTaskStringConversion(value, spec.precision)
	case 0:
		if value.kind == 3 || value.kind == 4 {
			formatted := taskFieldString(value)
			if spec.grouping {
				formatted = formatTaskGrouping(formatted)
			}
			return formatted
		}
		return formatTaskStringConversion(value, spec.precision)
	default:
		return taskFieldString(value)
	}
}

// formatTaskStringConversion formats value as a string, truncating to
// precision when given.
func formatTaskStringConversion(value taskFieldValue, precision int) string {
	formatted := taskFieldString(value)
	if precision >= 0 {
		runes := []rune(formatted)
		if len(runes) > precision {
			formatted = string(runes[:precision])
		}
	}
	return formatted
}

// taskFormatPad pads a formatted value to the requested width.
func taskFormatPad(formatted string, spec taskFormatSpec, numeric bool) string {
	if spec.width <= 0 {
		return formatted
	}
	length := len([]rune(formatted))
	if length >= spec.width {
		return formatted
	}
	padCount := spec.width - length
	align := spec.align
	if align == 0 {
		if numeric {
			align = '>'
		} else {
			align = '<'
		}
	}
	fill := spec.fill
	if spec.zeroPad && numeric && (align == '>' || align == '=') {
		fill = '0'
	}
	switch align {
	case '<':
		return formatted + strings.Repeat(string(fill), padCount)
	case '^':
		left := padCount / 2
		right := padCount - left
		return strings.Repeat(string(fill), left) + formatted + strings.Repeat(string(fill), right)
	case '=':
		// Sign-aware padding.
		if strings.HasPrefix(formatted, "-") || strings.HasPrefix(formatted, "+") || strings.HasPrefix(formatted, " ") {
			return formatted[:1] + strings.Repeat(string(fill), padCount) + formatted[1:]
		}
		return strings.Repeat(string(fill), padCount) + formatted
	default:
		return strings.Repeat(string(fill), padCount) + formatted
	}
}

// taskFieldFloat converts a field value to a float.
func taskFieldFloat(value taskFieldValue) float64 {
	switch value.kind {
	case 3:
		return float64(value.i)
	case 4:
		return value.f
	case 2:
		if value.b {
			return 1
		}
		return 0
	}
	return 0
}

// taskFieldInt converts a field value to an int.
func taskFieldInt(value taskFieldValue) int64 {
	switch value.kind {
	case 3:
		return value.i
	case 4:
		return int64(value.f)
	case 2:
		if value.b {
			return 1
		}
		return 0
	}
	return 0
}

// taskFieldIntString formats an int field value in the given base with
// optional thousands grouping.
func taskFieldIntString(value taskFieldValue, base int, grouping bool) string {
	text := strconv.FormatInt(taskFieldInt(value), base)
	if grouping {
		text = formatTaskGrouping(text)
	}
	return text
}

// formatTaskFloat formats a float with the given precision and optional
// thousands grouping, mirroring Python's `f"{value:,.{precision}f}"`.
func formatTaskFloat(value float64, precision int, grouping bool) string {
	text := strconv.FormatFloat(value, 'f', precision, 64)
	if grouping {
		text = formatTaskGrouping(text)
	}
	return text
}

// formatTaskGrouping inserts commas between groups of three digits in the
// integer part of text.
func formatTaskGrouping(text string) string {
	sign := ""
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		sign = text[:1]
		text = text[1:]
	}
	intPart := text
	rest := ""
	if index := strings.IndexAny(text, ".eE"); index >= 0 {
		intPart = text[:index]
		rest = text[index:]
	}
	if len(intPart) <= 3 {
		return sign + intPart + rest
	}
	var builder strings.Builder
	first := len(intPart) % 3
	if first == 0 {
		first = 3
	}
	builder.WriteString(intPart[:first])
	for index := first; index < len(intPart); index += 3 {
		builder.WriteByte(',')
		builder.WriteString(intPart[index : index+3])
	}
	return sign + builder.String() + rest
}

// Repr returns the Python dataclass repr of the task.
func (t *Task) Repr() string {
	total := "None"
	if t.Total != nil {
		total = pretty.PrettyPyFloatRepr(*t.Total)
	}
	return fmt.Sprintf("Task(id=%d, description=%s, total=%s, completed=%s)", t.ID, color.ColorPyRepr(t.Description), total, pretty.PrettyPyFloatRepr(t.Completed))
}

// ProgressColumn is a widget used in a progress display. It mirrors
// rich.progress.ProgressColumn.
//
//nolint:revive // Exported name is part of the public API.
type ProgressColumn interface {
	// Render returns a renderable for the given task.
	Render(task *Task) geometry.RenderableType
	// GetTableColumn returns the table column used to build the tasks table.
	GetTableColumn() *tablepkg.Column
}

// AsProgressColumn converts a column argument accepted by Python's Progress
// constructor into a ProgressColumn. A string becomes a TextColumn (mirroring
// Python's string column shorthand); a ProgressColumn is returned unchanged.
func AsProgressColumn(column any) ProgressColumn {
	switch value := column.(type) {
	case ProgressColumn:
		return value
	case string:
		// Python's Progress accepts strings as shorthand for a TextColumn
		// with a no-wrap table column; string columns bypass the
		// ProgressColumn cache (they call TextColumn.format directly).
		column := NewTextColumn(value)
		column.isStringShorthand = true
		column.TableColumn = tablepkg.NewColumn("", tablepkg.WithColumnNoWrap(true))
		return column
	case nil:
		return nil
	default:
		panic(fmt.Errorf("unsupported progress column type %T", column))
	}
}

// AsProgressColumns converts a list of columns accepted by Python's Progress
// constructor into ProgressColumns.
func AsProgressColumns(columns ...any) []ProgressColumn {
	result := make([]ProgressColumn, 0, len(columns))
	for _, column := range columns {
		if converted := AsProgressColumn(column); converted != nil {
			result = append(result, converted)
		}
	}
	return result
}

// progressColumnCacheEntry is a cached column render.
type progressColumnCacheEntry struct {
	timestamp  float64
	renderable geometry.RenderableType
}

// ProgressColumnBase provides the shared behaviour of progress columns: the
// table column and the renderable cache controlled by MaxRefresh. It mirrors
// the concrete methods of rich.progress.ProgressColumn.
//
//nolint:revive // Exported name is part of the public API.
type ProgressColumnBase struct {
	// TableColumn is the table column used to build the tasks table, or nil
	// for a default column.
	TableColumn *tablepkg.Column
	// MaxRefresh is the minimum time in seconds between renders, or 0 for no
	// caching. It mirrors the max_refresh attribute (default none).
	MaxRefresh float64

	renderableCache map[TaskID]progressColumnCacheEntry
}

// NewProgressColumnBase creates a ProgressColumnBase with an optional table
// column.
func NewProgressColumnBase(tableColumn *tablepkg.Column) ProgressColumnBase {
	return ProgressColumnBase{TableColumn: tableColumn}
}

// GetTableColumn returns a table column, used to build the tasks table. It
// mirrors ProgressColumn.get_table_column.
func (b *ProgressColumnBase) GetTableColumn() *tablepkg.Column {
	if b.TableColumn != nil {
		return b.TableColumn
	}
	return tablepkg.NewColumn("")
}

// Call renders a column for the task, applying the MaxRefresh cache. It
// mirrors ProgressColumn.__call__. Custom columns may call it from Render.
func (b *ProgressColumnBase) Call(task *Task, render func(*Task) geometry.RenderableType) geometry.RenderableType {
	currentTime := task.GetTime()
	if task.Completed == 0 {
		if entry, ok := b.renderableCache[task.ID]; ok {
			if entry.timestamp+b.MaxRefresh > currentTime {
				return entry.renderable
			}
		}
	}
	renderable := render(task)
	if b.renderableCache == nil {
		b.renderableCache = make(map[TaskID]progressColumnCacheEntry)
	}
	b.renderableCache[task.ID] = progressColumnCacheEntry{timestamp: currentTime, renderable: renderable}
	return renderable
}

// ProgressColumnFunc adapts a function to the ProgressColumn interface.
//
//nolint:revive // Exported name is part of the public API.
type ProgressColumnFunc func(task *Task) geometry.RenderableType

// Render calls the function.
func (f ProgressColumnFunc) Render(task *Task) geometry.RenderableType {
	return f(task)
}

// GetTableColumn returns the default table column.
func (f ProgressColumnFunc) GetTableColumn() *tablepkg.Column {
	return tablepkg.NewColumn("")
}

// RenderableColumn is a column that inserts an arbitrary renderable. It
// mirrors rich.progress.RenderableColumn.
type RenderableColumn struct {
	ProgressColumnBase
	// Renderable is the renderable to insert.
	Renderable geometry.RenderableType
}

// RenderableColumnOption configures a [RenderableColumn].
type RenderableColumnOption func(*RenderableColumn)

// WithRenderableColumnTableColumn sets the table column.
func WithRenderableColumnTableColumn(column *tablepkg.Column) RenderableColumnOption {
	return func(c *RenderableColumn) { c.TableColumn = column }
}

// NewRenderableColumn creates a RenderableColumn. It mirrors
// RenderableColumn(renderable="", *, table_column=None).
func NewRenderableColumn(renderable geometry.RenderableType, opts ...RenderableColumnOption) *RenderableColumn {
	column := &RenderableColumn{Renderable: renderable}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	return column
}

// Render returns the configured renderable.
func (c *RenderableColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(*Task) geometry.RenderableType { return c.Renderable })
}

// SpinnerColumn is a column with a 'spinner' animation. It mirrors
// rich.progress.SpinnerColumn.
type SpinnerColumn struct {
	ProgressColumnBase
	// Spinner is the spinner animation.
	Spinner *spinner.Spinner
	// FinishedText is the text used when the task is finished.
	FinishedText geometry.RenderableType
}

// SpinnerColumnOption configures a [SpinnerColumn] created with
// [NewSpinnerColumn] or updated with [SpinnerColumn.SetSpinner].
type SpinnerColumnOption func(*SpinnerColumnOptions)

type SpinnerColumnOptions struct {
	spinnerName    string
	spinnerNameSet bool
	style          geometry.StyleType
	styleSet       bool
	speed          float64
	speedSet       bool
	finishedText   geometry.RenderableType
	tableColumn    *tablepkg.Column
	tableColumnSet bool
}

// WithSpinnerColumnName sets the name of the spinner animation (default
// "dots").
func WithSpinnerColumnName(spinnerName string) SpinnerColumnOption {
	return func(options *SpinnerColumnOptions) {
		options.spinnerName = spinnerName
		options.spinnerNameSet = true
	}
}

// WithSpinnerColumnStyle sets the style of the spinner (default
// "progress.spinner"). Pass nil for no style.
func WithSpinnerColumnStyle(style geometry.StyleType) SpinnerColumnOption {
	return func(options *SpinnerColumnOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithSpinnerColumnSpeed sets the speed factor of the spinner (default 1.0).
func WithSpinnerColumnSpeed(speed float64) SpinnerColumnOption {
	return func(options *SpinnerColumnOptions) {
		options.speed = speed
		options.speedSet = true
	}
}

// WithSpinnerColumnFinishedText sets the text used when the task is finished
// (default " ").
func WithSpinnerColumnFinishedText(text geometry.RenderableType) SpinnerColumnOption {
	return func(options *SpinnerColumnOptions) { options.finishedText = text }
}

// WithSpinnerColumnTableColumn sets the table column.
func WithSpinnerColumnTableColumn(column *tablepkg.Column) SpinnerColumnOption {
	return func(options *SpinnerColumnOptions) {
		options.tableColumn = column
		options.tableColumnSet = true
	}
}

// spinnerColumnFinishedText converts finished_text to a renderable, parsing
// strings as markup like the Python constructor.
func spinnerColumnFinishedText(text geometry.RenderableType) geometry.RenderableType {
	if value, ok := text.(string); ok {
		parsed, err := core.TextFromMarkup(value)
		if err != nil {
			panic(err)
		}
		return parsed
	}
	return text
}

// NewSpinnerColumn creates a SpinnerColumn. It mirrors
// SpinnerColumn(spinner_name="dots", style="progress.spinner", speed=1.0,
// finished_text=" ", table_column=None).
func NewSpinnerColumn(opts ...SpinnerColumnOption) *SpinnerColumn {
	options := SpinnerColumnOptions{
		spinnerName:  "dots",
		style:        "progress.spinner",
		speed:        1.0,
		finishedText: " ",
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	column := &SpinnerColumn{}
	if options.tableColumnSet {
		column.TableColumn = options.tableColumn
	}
	column.Spinner = spinner.NewSpinner(
		options.spinnerName,
		spinner.WithSpinnerStyle(options.style),
		spinner.WithSpinnerSpeed(options.speed),
	)
	column.FinishedText = spinnerColumnFinishedText(options.finishedText)
	return column
}

// SetSpinner sets a new spinner. It mirrors SpinnerColumn.set_spinner.
func (c *SpinnerColumn) SetSpinner(spinnerName string, opts ...SpinnerColumnOption) {
	options := SpinnerColumnOptions{style: "progress.spinner", speed: 1.0}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	style := options.style
	if !options.styleSet {
		style = "progress.spinner"
	}
	speed := options.speed
	if !options.speedSet {
		speed = 1.0
	}
	c.Spinner = spinner.NewSpinner(spinnerName, spinner.WithSpinnerStyle(style), spinner.WithSpinnerSpeed(speed))
}

// Render returns the spinner renderable, or the finished text when the task
// is finished.
func (c *SpinnerColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		if task.Finished() {
			return c.FinishedText
		}
		return c.Spinner.RenderAt(task.GetTime())
	})
}

// TextColumn is a column containing text. It mirrors rich.progress.TextColumn.
type TextColumn struct {
	ProgressColumnBase
	// TextFormat is the format string applied with the task.
	TextFormat string
	// Style is the style of the text.
	Style geometry.StyleType
	// Justify is the justification of the text.
	Justify geometry.JustifyMethod
	// Markup enables markup in the formatted text.
	Markup bool
	// Highlighter optionally highlights the text.
	Highlighter core.Highlighter

	isStringShorthand bool
}

// TextColumnOption configures a [TextColumn] created with [NewTextColumn].
type TextColumnOption func(*TextColumnOptions)

type TextColumnOptions struct {
	style          geometry.StyleType
	styleSet       bool
	justify        geometry.JustifyMethod
	markup         bool
	highlighter    core.Highlighter
	tableColumn    *tablepkg.Column
	tableColumnSet bool
}

// WithTextColumnStyle sets the style of the text (default "none").
func WithTextColumnStyle(style geometry.StyleType) TextColumnOption {
	return func(options *TextColumnOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithTextColumnJustify sets the justification of the text (default "left").
func WithTextColumnJustify(justify geometry.JustifyMethod) TextColumnOption {
	return func(options *TextColumnOptions) { options.justify = justify }
}

// WithTextColumnMarkup enables or disables markup (default true).
func WithTextColumnMarkup(markup bool) TextColumnOption {
	return func(options *TextColumnOptions) { options.markup = markup }
}

// WithTextColumnHighlighter sets the highlighter applied to the text.
func WithTextColumnHighlighter(highlighter core.Highlighter) TextColumnOption {
	return func(options *TextColumnOptions) { options.highlighter = highlighter }
}

// WithTextColumnTableColumn sets the table column.
func WithTextColumnTableColumn(column *tablepkg.Column) TextColumnOption {
	return func(options *TextColumnOptions) {
		options.tableColumn = column
		options.tableColumnSet = true
	}
}

// NewTextColumn creates a TextColumn. It mirrors TextColumn(text_format,
// style="none", justify="left", markup=true, highlighter=None,
// table_column=None).
func NewTextColumn(textFormat string, opts ...TextColumnOption) *TextColumn {
	options := TextColumnOptions{
		style:   "none",
		justify: geometry.JustifyLeft,
		markup:  true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	column := &TextColumn{
		TextFormat:  textFormat,
		Style:       options.style,
		Justify:     options.justify,
		Markup:      options.markup,
		Highlighter: options.highlighter,
	}
	if options.tableColumnSet {
		column.TableColumn = options.tableColumn
	}
	return column
}

// renderFormattedText formats the text format with the task and applies
// markup and highlighting.
func (c *TextColumn) renderFormattedText(task *Task) geometry.RenderableType {
	text := formatTaskText(c.TextFormat, task)
	return renderTextColumnText(text, c.Style, c.Justify, c.Markup, c.Highlighter)
}

// renderTextColumnText applies markup and highlighting to formatted text.
func renderTextColumnText(text string, style geometry.StyleType, justify geometry.JustifyMethod, markup bool, highlighter core.Highlighter) *core.Text {
	var result *core.Text
	if markup {
		parsed, err := core.TextFromMarkup(text, core.WithTextStyle(style), core.WithTextJustify(justify))
		if err != nil {
			panic(err)
		}
		result = parsed
	} else {
		result = core.NewText(text, core.WithTextStyle(style), core.WithTextJustify(justify))
	}
	if highlighter != nil {
		if highlighted, err := core.Highlight(highlighter, result); err == nil {
			result = highlighted
		}
	}
	return result
}

// Render returns the formatted text for the task.
func (c *TextColumn) Render(task *Task) geometry.RenderableType {
	if c.isStringShorthand {
		return c.renderFormattedText(task)
	}
	return c.Call(task, c.renderFormattedText)
}

// BarColumn renders a visual progress bar. It mirrors
// rich.progress.BarColumn.
type BarColumn struct {
	ProgressColumnBase
	// BarWidth is the width of the bar, or nil for full width.
	BarWidth *int
	// Style is the style for the bar background.
	Style geometry.StyleType
	// CompleteStyle is the style for the completed bar.
	CompleteStyle geometry.StyleType
	// FinishedStyle is the style for a finished bar.
	FinishedStyle geometry.StyleType
	// PulseStyle is the style for pulsing bars.
	PulseStyle geometry.StyleType
}

// BarColumnOption configures a [BarColumn] created with [NewBarColumn].
type BarColumnOption func(*BarColumnOptions)

type BarColumnOptions struct {
	barWidth       *int
	barWidthSet    bool
	style          geometry.StyleType
	styleSet       bool
	completeStyle  geometry.StyleType
	completeSet    bool
	finishedStyle  geometry.StyleType
	finishedSet    bool
	pulseStyle     geometry.StyleType
	pulseSet       bool
	tableColumn    *tablepkg.Column
	tableColumnSet bool
}

// WithBarColumnWidth sets the width of the bar (default 40). Pass nil for full
// width.
func WithBarColumnWidth(width *int) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.barWidth = width
		options.barWidthSet = true
	}
}

// WithBarColumnWidthValue sets the width of the bar to a numeric value.
func WithBarColumnWidthValue(width int) BarColumnOption {
	return func(options *BarColumnOptions) {
		value := width
		options.barWidth = &value
		options.barWidthSet = true
	}
}

// WithBarColumnStyle sets the style for the bar background (default
// "bar.back").
func WithBarColumnStyle(style geometry.StyleType) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithBarColumnCompleteStyle sets the style for the completed bar (default
// "bar.complete").
func WithBarColumnCompleteStyle(style geometry.StyleType) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.completeStyle = style
		options.completeSet = true
	}
}

// WithBarColumnFinishedStyle sets the style for a finished bar (default
// "bar.finished").
func WithBarColumnFinishedStyle(style geometry.StyleType) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.finishedStyle = style
		options.finishedSet = true
	}
}

// WithBarColumnPulseStyle sets the style for pulsing bars (default
// "bar.pulse").
func WithBarColumnPulseStyle(style geometry.StyleType) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.pulseStyle = style
		options.pulseSet = true
	}
}

// WithBarColumnTableColumn sets the table column.
func WithBarColumnTableColumn(column *tablepkg.Column) BarColumnOption {
	return func(options *BarColumnOptions) {
		options.tableColumn = column
		options.tableColumnSet = true
	}
}

// NewBarColumn creates a BarColumn. It mirrors BarColumn(bar_width=40,
// style="bar.back", complete_style="bar.complete",
// finished_style="bar.finished", pulse_style="bar.pulse",
// table_column=None).
func NewBarColumn(opts ...BarColumnOption) *BarColumn {
	width := 40
	options := BarColumnOptions{
		barWidth:      &width,
		style:         "bar.back",
		completeStyle: "bar.complete",
		finishedStyle: "bar.finished",
		pulseStyle:    "bar.pulse",
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	column := &BarColumn{
		BarWidth:      options.barWidth,
		Style:         options.style,
		CompleteStyle: options.completeStyle,
		FinishedStyle: options.finishedStyle,
		PulseStyle:    options.pulseStyle,
	}
	if options.tableColumnSet {
		column.TableColumn = options.tableColumn
	}
	return column
}

// Render gets a progress bar widget for a task. It mirrors BarColumn.render.
func (c *BarColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		var total *float64
		if task.Total != nil {
			value := max(0.0, *task.Total)
			total = &value
		}
		var width *int
		if c.BarWidth != nil {
			value := max(1, *c.BarWidth)
			width = &value
		}
		animationTime := task.GetTime()
		return NewProgressBar(
			WithProgressBarTotal(total),
			WithProgressBarCompleted(max(0.0, task.Completed)),
			WithProgressBarWidth(width),
			WithProgressBarPulse(!task.Started()),
			WithProgressBarAnimationTime(&animationTime),
			WithProgressBarStyle(c.Style),
			WithProgressBarCompleteStyle(c.CompleteStyle),
			WithProgressBarFinishedStyle(c.FinishedStyle),
			WithProgressBarPulseStyle(c.PulseStyle),
		)
	})
}

// TimeElapsedColumn renders time elapsed. It mirrors
// rich.progress.TimeElapsedColumn.
type TimeElapsedColumn struct {
	ProgressColumnBase
}

// NewTimeElapsedColumn creates a TimeElapsedColumn.
func NewTimeElapsedColumn(opts ...ProgressColumnBaseOption) *TimeElapsedColumn {
	column := &TimeElapsedColumn{}
	applyProgressColumnBaseOptions(&column.ProgressColumnBase, opts)
	return column
}

// ProgressColumnBaseOption configures the base of a progress column.
//
//nolint:revive // Exported name is part of the public API.
type ProgressColumnBaseOption func(*ProgressColumnBase)

// WithProgressColumnTableColumn sets the table column of a progress column.
func WithProgressColumnTableColumn(column *tablepkg.Column) ProgressColumnBaseOption {
	return func(base *ProgressColumnBase) { base.TableColumn = column }
}

// WithProgressColumnMaxRefresh sets the max refresh interval of a progress
// column.
func WithProgressColumnMaxRefresh(maxRefresh float64) ProgressColumnBaseOption {
	return func(base *ProgressColumnBase) { base.MaxRefresh = maxRefresh }
}

// applyProgressColumnBaseOptions applies base options.
func applyProgressColumnBaseOptions(base *ProgressColumnBase, opts []ProgressColumnBaseOption) {
	for _, option := range opts {
		if option != nil {
			option(base)
		}
	}
}

// Render shows the time elapsed. It mirrors TimeElapsedColumn.render.
func (c *TimeElapsedColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		var elapsed *float64
		if task.Finished() {
			elapsed = task.FinishedTime
		} else {
			elapsed = task.Elapsed()
		}
		if elapsed == nil {
			return core.NewText("-:--:--", core.WithTextStyle("progress.elapsed"))
		}
		seconds := max(0, int(*elapsed))
		return core.NewText(formatTimedelta(seconds), core.WithTextStyle("progress.elapsed"))
	})
}

// formatTimedelta formats a number of seconds like Python's str(timedelta).
func formatTimedelta(seconds int) string {
	days := seconds / 86400
	rest := seconds % 86400
	hours := rest / 3600
	minutes := (rest % 3600) / 60
	secs := rest % 60
	clock := fmt.Sprintf("%d:%02d:%02d", hours, minutes, secs)
	if days > 0 {
		unit := "days"
		if days == 1 {
			unit = "day"
		}
		return fmt.Sprintf("%d %s, %s", days, unit, clock)
	}
	return clock
}

// TaskProgressColumn shows task progress as a percentage. It mirrors
// rich.progress.TaskProgressColumn.
type TaskProgressColumn struct {
	TextColumn
	// TextFormatNoPercentage is the format used when the total is unknown.
	TextFormatNoPercentage string
	// ShowSpeed shows the speed if the total is unknown.
	ShowSpeed bool
}

// TaskProgressColumnOption configures a [TaskProgressColumn] created with
// [NewTaskProgressColumn].
type TaskProgressColumnOption func(*TaskProgressColumnOptions)

type TaskProgressColumnOptions struct {
	textFormat             string
	textFormatSet          bool
	textFormatNoPercentage string
	style                  geometry.StyleType
	styleSet               bool
	justify                geometry.JustifyMethod
	markup                 bool
	highlighter            core.Highlighter
	tableColumn            *tablepkg.Column
	tableColumnSet         bool
	showSpeed              bool
}

// WithTaskProgressColumnTextFormat sets the percentage format (default
// "[progress.percentage]{task.percentage:>3.0f}%").
func WithTaskProgressColumnTextFormat(format string) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) {
		options.textFormat = format
		options.textFormatSet = true
	}
}

// WithTaskProgressColumnTextFormatNoPercentage sets the format used when the
// total is unknown (default "").
func WithTaskProgressColumnTextFormatNoPercentage(format string) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) { options.textFormatNoPercentage = format }
}

// WithTaskProgressColumnStyle sets the style of the output (default "none").
func WithTaskProgressColumnStyle(style geometry.StyleType) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) {
		options.style = style
		options.styleSet = true
	}
}

// WithTaskProgressColumnJustify sets the justification (default "left").
func WithTaskProgressColumnJustify(justify geometry.JustifyMethod) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) { options.justify = justify }
}

// WithTaskProgressColumnMarkup enables or disables markup (default true).
func WithTaskProgressColumnMarkup(markup bool) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) { options.markup = markup }
}

// WithTaskProgressColumnHighlighter sets the highlighter.
func WithTaskProgressColumnHighlighter(highlighter core.Highlighter) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) { options.highlighter = highlighter }
}

// WithTaskProgressColumnTableColumn sets the table column.
func WithTaskProgressColumnTableColumn(column *tablepkg.Column) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) {
		options.tableColumn = column
		options.tableColumnSet = true
	}
}

// WithTaskProgressColumnShowSpeed shows the speed when the total is unknown
// (default false).
func WithTaskProgressColumnShowSpeed(show bool) TaskProgressColumnOption {
	return func(options *TaskProgressColumnOptions) { options.showSpeed = show }
}

// NewTaskProgressColumn creates a TaskProgressColumn. It mirrors
// TaskProgressColumn(text_format="[progress.percentage]{task.percentage:>3.0f}%",
// text_format_no_percentage="", style="none", justify="left", markup=true,
// highlighter=None, table_column=None, show_speed=false).
func NewTaskProgressColumn(opts ...TaskProgressColumnOption) *TaskProgressColumn {
	options := TaskProgressColumnOptions{
		textFormat: "[progress.percentage]{task.percentage:>3.0f}%",
		style:      "none",
		justify:    geometry.JustifyLeft,
		markup:     true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	column := &TaskProgressColumn{
		TextColumn: TextColumn{
			TextFormat:  options.textFormat,
			Style:       options.style,
			Justify:     options.justify,
			Markup:      options.markup,
			Highlighter: options.highlighter,
		},
		TextFormatNoPercentage: options.textFormatNoPercentage,
		ShowSpeed:              options.showSpeed,
	}
	if options.tableColumnSet {
		column.TableColumn = options.tableColumn
	}
	return column
}

// TaskProgressColumnRenderSpeed renders the speed in iterations per second. It
// mirrors TaskProgressColumn.render_speed.
func (TaskProgressColumn) RenderSpeed(speed *float64) *core.Text {
	if speed == nil {
		return core.NewText("", core.WithTextStyle("progress.percentage"))
	}
	unit, suffix := filesize.PickUnitAndSuffix(int(*speed), []string{"", "×10³", "×10⁶", "×10⁹", "×10¹²"}, 1000)
	dataSpeed := *speed / float64(unit)
	return core.NewText(fmt.Sprintf("%.1f%s it/s", dataSpeed, suffix), core.WithTextStyle("progress.percentage"))
}

// Render renders the percentage (or the speed when the total is unknown). It
// mirrors TaskProgressColumn.render.
func (c *TaskProgressColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		if task.Total == nil && c.ShowSpeed {
			speed := task.Speed()
			if task.FinishedSpeed != nil && *task.FinishedSpeed != 0 {
				speed = task.FinishedSpeed
			}
			return c.RenderSpeed(speed)
		}
		textFormat := c.TextFormat
		if task.Total == nil {
			textFormat = c.TextFormatNoPercentage
		}
		text := formatTaskText(textFormat, task)
		return renderTextColumnText(text, c.Style, c.Justify, c.Markup, c.Highlighter)
	})
}

// TimeRemainingColumn renders estimated time remaining. It mirrors
// rich.progress.TimeRemainingColumn.
type TimeRemainingColumn struct {
	ProgressColumnBase
	// Compact renders MM:SS when time remaining is less than an hour.
	Compact bool
	// ElapsedWhenFinished renders time elapsed when the task is finished.
	ElapsedWhenFinished bool
}

// TimeRemainingColumnOption configures a [TimeRemainingColumn].
type TimeRemainingColumnOption func(*TimeRemainingColumn)

// WithTimeRemainingColumnCompact sets compact rendering (default false).
func WithTimeRemainingColumnCompact(compact bool) TimeRemainingColumnOption {
	return func(column *TimeRemainingColumn) { column.Compact = compact }
}

// WithTimeRemainingColumnElapsedWhenFinished renders the elapsed time when
// finished (default false).
func WithTimeRemainingColumnElapsedWhenFinished(elapsed bool) TimeRemainingColumnOption {
	return func(column *TimeRemainingColumn) { column.ElapsedWhenFinished = elapsed }
}

// WithTimeRemainingColumnTableColumn sets the table column.
func WithTimeRemainingColumnTableColumn(column *tablepkg.Column) TimeRemainingColumnOption {
	return func(remaining *TimeRemainingColumn) { remaining.TableColumn = column }
}

// NewTimeRemainingColumn creates a TimeRemainingColumn. It mirrors
// TimeRemainingColumn(compact=False, elapsed_when_finished=False,
// table_column=None). The column refreshes at most twice a second
// (max_refresh = 0.5).
func NewTimeRemainingColumn(opts ...TimeRemainingColumnOption) *TimeRemainingColumn {
	column := &TimeRemainingColumn{ProgressColumnBase: ProgressColumnBase{MaxRefresh: 0.5}}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	return column
}

// Render shows the time remaining. It mirrors TimeRemainingColumn.render.
func (c *TimeRemainingColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		var taskTime *float64
		style := "progress.remaining"
		if c.ElapsedWhenFinished && task.Finished() {
			taskTime = task.FinishedTime
			style = "progress.elapsed"
		} else {
			taskTime = task.TimeRemaining()
		}
		if task.Total == nil {
			return core.NewText("", core.WithTextStyle(style))
		}
		if taskTime == nil {
			if c.Compact {
				return core.NewText("--:--", core.WithTextStyle(style))
			}
			return core.NewText("-:--:--", core.WithTextStyle(style))
		}
		totalSeconds := int(*taskTime)
		minutes := totalSeconds / 60
		seconds := totalSeconds % 60
		hours := minutes / 60
		minutes %= 60
		var formatted string
		if c.Compact && hours == 0 {
			formatted = fmt.Sprintf("%02d:%02d", minutes, seconds)
		} else {
			formatted = fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
		}
		return core.NewText(formatted, core.WithTextStyle(style))
	})
}

// FileSizeColumn renders completed filesize. It mirrors
// rich.progress.FileSizeColumn.
type FileSizeColumn struct {
	ProgressColumnBase
}

// NewFileSizeColumn creates a FileSizeColumn.
func NewFileSizeColumn(opts ...ProgressColumnBaseOption) *FileSizeColumn {
	column := &FileSizeColumn{}
	applyProgressColumnBaseOptions(&column.ProgressColumnBase, opts)
	return column
}

// Render shows data completed.
func (c *FileSizeColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		return core.NewText(filesize.Decimal(int(task.Completed)), core.WithTextStyle("progress.filesize"))
	})
}

// TotalFileSizeColumn renders total filesize. It mirrors
// rich.progress.TotalFileSizeColumn.
type TotalFileSizeColumn struct {
	ProgressColumnBase
}

// NewTotalFileSizeColumn creates a TotalFileSizeColumn.
func NewTotalFileSizeColumn(opts ...ProgressColumnBaseOption) *TotalFileSizeColumn {
	column := &TotalFileSizeColumn{}
	applyProgressColumnBaseOptions(&column.ProgressColumnBase, opts)
	return column
}

// Render shows the total data size.
func (c *TotalFileSizeColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		dataSize := ""
		if task.Total != nil {
			dataSize = filesize.Decimal(int(*task.Total))
		}
		return core.NewText(dataSize, core.WithTextStyle("progress.filesize.total"))
	})
}

// MofNCompleteColumn renders completed count/total, e.g. "  10/1000". It
// mirrors rich.progress.MofNCompleteColumn.
type MofNCompleteColumn struct {
	ProgressColumnBase
	// Separator separates completed and total values (default "/").
	Separator string
}

// MofNCompleteColumnOption configures a [MofNCompleteColumn].
type MofNCompleteColumnOption func(*MofNCompleteColumn)

// WithMofNCompleteColumnSeparator sets the separator (default "/").
func WithMofNCompleteColumnSeparator(separator string) MofNCompleteColumnOption {
	return func(column *MofNCompleteColumn) { column.Separator = separator }
}

// WithMofNCompleteColumnTableColumn sets the table column.
func WithMofNCompleteColumnTableColumn(column *tablepkg.Column) MofNCompleteColumnOption {
	return func(mofN *MofNCompleteColumn) { mofN.TableColumn = column }
}

// NewMofNCompleteColumn creates a MofNCompleteColumn. It mirrors
// MofNCompleteColumn(separator="/", table_column=None).
func NewMofNCompleteColumn(opts ...MofNCompleteColumnOption) *MofNCompleteColumn {
	column := &MofNCompleteColumn{Separator: "/"}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	return column
}

// Render shows completed/total.
func (c *MofNCompleteColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		completed := int(task.Completed)
		total := "?"
		if task.Total != nil {
			total = strconv.Itoa(int(*task.Total))
		}
		totalWidth := len([]rune(total))
		return core.NewText(fmt.Sprintf("%*d%s%s", totalWidth, completed, c.Separator, total), core.WithTextStyle("progress.download"))
	})
}

// DownloadColumn renders file size downloaded and total, e.g.
// "0.5/2.3 GB". It mirrors rich.progress.DownloadColumn.
type DownloadColumn struct {
	ProgressColumnBase
	// BinaryUnits uses binary units (KiB, MiB, ...) instead of decimal.
	BinaryUnits bool
}

// DownloadColumnOption configures a [DownloadColumn].
type DownloadColumnOption func(*DownloadColumn)

// WithDownloadColumnBinaryUnits enables binary units (default false).
func WithDownloadColumnBinaryUnits(binary bool) DownloadColumnOption {
	return func(column *DownloadColumn) { column.BinaryUnits = binary }
}

// WithDownloadColumnTableColumn sets the table column.
func WithDownloadColumnTableColumn(column *tablepkg.Column) DownloadColumnOption {
	return func(download *DownloadColumn) { download.TableColumn = column }
}

// NewDownloadColumn creates a DownloadColumn. It mirrors
// DownloadColumn(binary_units=False, table_column=None).
func NewDownloadColumn(opts ...DownloadColumnOption) *DownloadColumn {
	column := &DownloadColumn{}
	for _, option := range opts {
		if option != nil {
			option(column)
		}
	}
	return column
}

// Render calculates the common unit for completed and total.
func (c *DownloadColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		completed := int(task.Completed)
		base := completed
		if task.Total != nil {
			base = int(*task.Total)
		}
		var unit int
		var suffix string
		if c.BinaryUnits {
			unit, suffix = filesize.PickUnitAndSuffix(base, []string{"bytes", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB"}, 1024)
		} else {
			unit, suffix = filesize.PickUnitAndSuffix(base, []string{"bytes", "kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}, 1000)
		}
		precision := 1
		if unit == 1 {
			precision = 0
		}
		completedRatio := float64(completed) / float64(unit)
		completedStr := formatTaskFloat(completedRatio, precision, true)
		totalStr := "?"
		if task.Total != nil {
			total := int(*task.Total)
			totalRatio := float64(total) / float64(unit)
			totalStr = formatTaskFloat(totalRatio, precision, true)
		}
		return core.NewText(fmt.Sprintf("%s/%s %s", completedStr, totalStr, suffix), core.WithTextStyle("progress.download"))
	})
}

// TransferSpeedColumn renders human readable transfer speed. It mirrors
// rich.progress.TransferSpeedColumn.
type TransferSpeedColumn struct {
	ProgressColumnBase
}

// NewTransferSpeedColumn creates a TransferSpeedColumn.
func NewTransferSpeedColumn(opts ...ProgressColumnBaseOption) *TransferSpeedColumn {
	column := &TransferSpeedColumn{}
	applyProgressColumnBaseOptions(&column.ProgressColumnBase, opts)
	return column
}

// Render shows data transfer speed.
func (c *TransferSpeedColumn) Render(task *Task) geometry.RenderableType {
	return c.Call(task, func(task *Task) geometry.RenderableType {
		speed := task.Speed()
		if task.FinishedSpeed != nil && *task.FinishedSpeed != 0 {
			speed = task.FinishedSpeed
		}
		if speed == nil {
			return core.NewText("?", core.WithTextStyle("progress.data.speed"))
		}
		dataSpeed := filesize.Decimal(int(*speed))
		return core.NewText(fmt.Sprintf("%s/s", dataSpeed), core.WithTextStyle("progress.data.speed"))
	})
}

// ProgressOption configures a [Progress] created with [NewProgress].
//
//nolint:revive // Exported name is part of the public API.
type ProgressOption func(*ProgressOptions)

// ProgressOptions holds the options of a [Progress].
//
//nolint:revive // Exported name is part of the public API.
type ProgressOptions struct {
	console             *consolepkg.Console
	autoRefresh         bool
	refreshPerSecond    float64
	speedEstimatePeriod float64
	transient           bool
	redirectStdout      bool
	redirectStderr      bool
	getTime             func() float64
	disable             bool
	expand              bool
}

// WithProgressConsole sets the console to write to (Python's console
// argument). Defaults to the global console.
func WithProgressConsole(console *consolepkg.Console) ProgressOption {
	return func(options *ProgressOptions) { options.console = console }
}

// WithProgressAutoRefresh enables or disables automatic refresh (Python's
// auto_refresh argument, default true).
func WithProgressAutoRefresh(autoRefresh bool) ProgressOption {
	return func(options *ProgressOptions) { options.autoRefresh = autoRefresh }
}

// WithProgressRefreshPerSecond sets the refresh rate (Python's
// refresh_per_second argument, default 10).
func WithProgressRefreshPerSecond(refreshPerSecond float64) ProgressOption {
	return func(options *ProgressOptions) { options.refreshPerSecond = refreshPerSecond }
}

// WithProgressSpeedEstimatePeriod sets the period in seconds used to
// calculate the speed estimate (Python's speed_estimate_period argument,
// default 30).
func WithProgressSpeedEstimatePeriod(period float64) ProgressOption {
	return func(options *ProgressOptions) { options.speedEstimatePeriod = period }
}

// WithProgressTransient clears the progress on exit (Python's transient
// argument, default false).
func WithProgressTransient(transient bool) ProgressOption {
	return func(options *ProgressOptions) { options.transient = transient }
}

// WithProgressRedirectStdout enables or disables stdout redirection (Python's
// redirect_stdout argument, default true).
func WithProgressRedirectStdout(redirect bool) ProgressOption {
	return func(options *ProgressOptions) { options.redirectStdout = redirect }
}

// WithProgressRedirectStderr enables or disables stderr redirection (Python's
// redirect_stderr argument, default true).
func WithProgressRedirectStderr(redirect bool) ProgressOption {
	return func(options *ProgressOptions) { options.redirectStderr = redirect }
}

// WithProgressGetTime sets the function returning the current time in
// seconds (Python's get_time argument). Defaults to the console clock.
func WithProgressGetTime(getTime func() float64) ProgressOption {
	return func(options *ProgressOptions) { options.getTime = getTime }
}

// WithProgressDisable disables the progress display (Python's disable
// argument, default false).
func WithProgressDisable(disable bool) ProgressOption {
	return func(options *ProgressOptions) { options.disable = disable }
}

// WithProgressExpand expands the tasks table to fit the width (Python's
// expand argument, default false).
func WithProgressExpand(expand bool) ProgressOption {
	return func(options *ProgressOptions) { options.expand = expand }
}

// Progress renders an auto-updating progress bar (or bars). It mirrors
// rich.progress.Progress.
//
//	columns ([]ProgressColumn): columns to render. An empty slice selects the default columns.
//	console (Console, optional): Console instance. Defaults to the global console.
//	auto_refresh (bool, optional): Enable auto refresh. Defaults to true.
//	refresh_per_second (float, optional): Refreshes per second. Defaults to 10.
//	speed_estimate_period (float, optional): Period used to estimate speed. Defaults to 30.
//	transient (bool, optional): Clear the progress on exit. Defaults to false.
//	redirect_stdout (bool, optional): Enable stdout redirection. Defaults to true.
//	redirect_stderr (bool, optional): Enable stderr redirection. Defaults to true.
//	get_time (func() float64, optional): Clock. Defaults to Console.GetTime.
//	disable (bool, optional): Disable progress display. Defaults to false.
//	expand (bool, optional): Expand the tasks table. Defaults to false.
type Progress struct {
	// Columns are the columns rendered for each task.
	Columns []ProgressColumn
	// SpeedEstimatePeriod is the period in seconds used to estimate speed.
	SpeedEstimatePeriod float64
	// Disable disables the progress display.
	Disable bool
	// Expand expands the tasks table to fit the width.
	Expand bool
	// Live is the live display used to render the progress.
	Live *live.Live
	// GetTime returns the current time in seconds.
	GetTime func() float64

	mu        sync.Mutex
	tasks     map[TaskID]*Task
	taskOrder []TaskID
	taskIndex TaskID
}

// NewProgress creates a Progress. It mirrors rich.progress.Progress(*columns,
// console=None, auto_refresh=True, refresh_per_second=10,
// speed_estimate_period=30.0, transient=False, redirect_stdout=True,
// redirect_stderr=True, get_time=None, disable=False, expand=False).
// It panics if refresh_per_second is not greater than zero.
func NewProgress(columns []ProgressColumn, opts ...ProgressOption) *Progress {
	options := ProgressOptions{
		autoRefresh:         true,
		refreshPerSecond:    10,
		speedEstimatePeriod: 30.0,
		redirectStdout:      true,
		redirectStderr:      true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	if options.refreshPerSecond <= 0 {
		panic("refresh_per_second must be > 0")
	}
	if len(columns) == 0 {
		columns = ProgressDefaultColumns()
	}
	console := options.console
	if console == nil {
		console = consolepkg.GetConsole()
	}
	progress := &Progress{
		Columns:             append([]ProgressColumn(nil), columns...),
		SpeedEstimatePeriod: options.speedEstimatePeriod,
		Disable:             options.disable,
		Expand:              options.expand,
		tasks:               map[TaskID]*Task{},
	}
	progress.Live = live.NewLive(
		nil,
		live.WithLiveConsole(console),
		live.WithLiveAutoRefresh(options.autoRefresh),
		live.WithLiveRefreshPerSecond(options.refreshPerSecond),
		live.WithLiveTransient(options.transient),
		live.WithLiveRedirectStdout(options.redirectStdout),
		live.WithLiveRedirectStderr(options.redirectStderr),
		live.WithLiveGetRenderable(progress.getRenderable),
	)
	switch {
	case options.getTime != nil:
		progress.GetTime = options.getTime
	case console.GetTime != nil:
		progress.GetTime = console.GetTime
	default:
		progress.GetTime = func() float64 {
			return float64(time.Now().UnixNano()) / 1e9
		}
	}
	return progress
}

// ProgressDefaultColumns returns the default columns used for a new Progress
// instance: TextColumn, BarColumn, TaskProgressColumn and
// TimeRemainingColumn. It mirrors Progress.get_default_columns.
//
//nolint:revive // Exported name is part of the public API.
func ProgressDefaultColumns() []ProgressColumn {
	return []ProgressColumn{
		NewTextColumn("[progress.description]{task.description}"),
		NewBarColumn(),
		NewTaskProgressColumn(),
		NewTimeRemainingColumn(),
	}
}

// Console returns the console used by the progress display. It mirrors
// Progress.console.
func (p *Progress) Console() *consolepkg.Console {
	return consolepkg.ConsoleFrom(p.Live.Console)
}

// Tasks returns a list of Task instances. It mirrors Progress.tasks.
func (p *Progress) Tasks() []*Task {
	p.mu.Lock()
	defer p.mu.Unlock()
	tasks := make([]*Task, 0, len(p.taskOrder))
	for _, id := range p.taskOrder {
		if task, ok := p.tasks[id]; ok {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// TaskIDs returns a list of task IDs. It mirrors Progress.task_ids.
func (p *Progress) TaskIDs() []TaskID {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]TaskID(nil), p.taskOrder...)
}

// Finished reports whether all tasks have been completed. It mirrors
// Progress.finished.
func (p *Progress) Finished() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.tasks) == 0 {
		return true
	}
	for _, task := range p.tasks {
		if !task.finishedLocked() {
			return false
		}
	}
	return true
}

// Start starts the progress display. It mirrors Progress.start.
func (p *Progress) Start() {
	if !p.Disable {
		p.Live.Start(true)
	}
}

// Stop stops the progress display. It mirrors Progress.stop.
func (p *Progress) Stop() {
	if !p.Disable {
		p.Live.Stop()
		if !p.Console().IsInteractive() && !p.Console().IsJupyter() {
			p.Console().Print()
		}
	}
}

// Enter starts the progress display and returns the Progress, mirroring
// Progress.__enter__.
func (p *Progress) Enter() *Progress {
	p.Start()
	return p
}

// Exit stops the progress display, mirroring Progress.__exit__.
func (p *Progress) Exit() {
	p.Stop()
}

// TrackOption configures Progress.Track and the package-level Track
// function.
type TrackOption func(*TrackOptions)

type TrackOptions struct {
	description      string
	descriptionSet   bool
	total            *float64
	completed        int
	taskID           *TaskID
	updatePeriod     float64
	autoRefresh      bool
	console          *consolepkg.Console
	transient        bool
	getTime          func() float64
	refreshPerSecond float64
	style            geometry.StyleType
	completeStyle    geometry.StyleType
	finishedStyle    geometry.StyleType
	pulseStyle       geometry.StyleType
	disable          bool
	showSpeed        bool
}

// WithTrackDescription sets the description of the task (default
// "Working..." for the module-level Track).
func WithTrackDescription(description string) TrackOption {
	return func(options *TrackOptions) {
		options.description = description
		options.descriptionSet = true
	}
}

// WithTrackTotal sets the total number of steps.
func WithTrackTotal(total *float64) TrackOption {
	return func(options *TrackOptions) { options.total = total }
}

// WithTrackCompleted sets the number of steps completed so far.
func WithTrackCompleted(completed int) TrackOption {
	return func(options *TrackOptions) { options.completed = completed }
}

// WithTrackTaskID sets the task to track.
func WithTrackTaskID(taskID TaskID) TrackOption {
	return func(options *TrackOptions) {
		value := taskID
		options.taskID = &value
	}
}

// WithTrackUpdatePeriod sets the minimum time in seconds between updates
// (default 0.1).
func WithTrackUpdatePeriod(period float64) TrackOption {
	return func(options *TrackOptions) { options.updatePeriod = period }
}

// WithTrackAutoRefresh enables or disables automatic refresh (default true).
func WithTrackAutoRefresh(autoRefresh bool) TrackOption {
	return func(options *TrackOptions) { options.autoRefresh = autoRefresh }
}

// WithTrackConsole sets the console for the module-level Track function.
func WithTrackConsole(console *consolepkg.Console) TrackOption {
	return func(options *TrackOptions) { options.console = console }
}

// WithTrackTransient clears the progress on exit (default false).
func WithTrackTransient(transient bool) TrackOption {
	return func(options *TrackOptions) { options.transient = transient }
}

// WithTrackGetTime sets the clock used by the module-level Track function.
func WithTrackGetTime(getTime func() float64) TrackOption {
	return func(options *TrackOptions) { options.getTime = getTime }
}

// WithTrackRefreshPerSecond sets the refresh rate (default 10).
func WithTrackRefreshPerSecond(refreshPerSecond float64) TrackOption {
	return func(options *TrackOptions) { options.refreshPerSecond = refreshPerSecond }
}

// WithTrackStyle sets the style for the bar background (default "bar.back").
func WithTrackStyle(style geometry.StyleType) TrackOption {
	return func(options *TrackOptions) { options.style = style }
}

// WithTrackCompleteStyle sets the style for the completed bar (default
// "bar.complete").
func WithTrackCompleteStyle(style geometry.StyleType) TrackOption {
	return func(options *TrackOptions) { options.completeStyle = style }
}

// WithTrackFinishedStyle sets the style for a finished bar (default
// "bar.finished").
func WithTrackFinishedStyle(style geometry.StyleType) TrackOption {
	return func(options *TrackOptions) { options.finishedStyle = style }
}

// WithTrackPulseStyle sets the style for pulsing bars (default "bar.pulse").
func WithTrackPulseStyle(style geometry.StyleType) TrackOption {
	return func(options *TrackOptions) { options.pulseStyle = style }
}

// WithTrackDisable disables display of progress (default false).
func WithTrackDisable(disable bool) TrackOption {
	return func(options *TrackOptions) { options.disable = disable }
}

// WithTrackShowSpeed shows the speed if the total is unknown (default true).
func WithTrackShowSpeed(show bool) TrackOption {
	return func(options *TrackOptions) { options.showSpeed = show }
}

// resolveTrackOptions applies track options over the defaults.
func resolveTrackOptions(opts []TrackOption) TrackOptions {
	options := TrackOptions{
		description:      "Working...",
		updatePeriod:     0.1,
		autoRefresh:      true,
		refreshPerSecond: 10,
		style:            "bar.back",
		completeStyle:    "bar.complete",
		finishedStyle:    "bar.finished",
		pulseStyle:       "bar.pulse",
		showSpeed:        true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return options
}

// trackThread is a goroutine to periodically update progress. It mirrors
// rich.progress._TrackThread.
type trackThread struct {
	progress     *Progress
	taskID       TaskID
	updatePeriod float64
	done         chan struct{}
	stopOnce     sync.Once
	wg           sync.WaitGroup
	mu           sync.Mutex
	completed    int
}

// newTrackThread creates a trackThread.
func newTrackThread(progress *Progress, taskID TaskID, updatePeriod float64) *trackThread {
	return &trackThread{
		progress:     progress,
		taskID:       taskID,
		updatePeriod: updatePeriod,
		done:         make(chan struct{}),
	}
}

// Increment adds to the completed count.
func (t *trackThread) Increment(delta int) {
	t.mu.Lock()
	t.completed += delta
	t.mu.Unlock()
}

// Completed returns the current completed count.
func (t *trackThread) Completed() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.completed
}

// start launches the tracking goroutine.
func (t *trackThread) start() {
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		t.run()
	}()
}

// stop signals the goroutine to stop and waits for it, mirroring
// _TrackThread.__exit__.
func (t *trackThread) stop() {
	t.stopOnce.Do(func() { close(t.done) })
	t.wg.Wait()
}

// run periodically advances the task while the live display is started.
func (t *trackThread) run() {
	lastCompleted := 0
	period := t.updatePeriod
	if period <= 0 {
		period = 0.001
	}
	timer := time.NewTimer(time.Duration(period * float64(time.Second)))
	defer timer.Stop()
	for {
		select {
		case <-t.done:
			goto finish
		case <-timer.C:
		}
		if !t.progress.Live.IsStarted() {
			break
		}
		completed := t.Completed()
		if lastCompleted != completed {
			t.progress.Advance(t.taskID, float64(completed-lastCompleted))
			lastCompleted = completed
		}
		timer.Reset(time.Duration(period * float64(time.Second)))
	}
finish:
	t.progress.Update(t.taskID, WithUpdateCompleted(float64(t.Completed())), WithUpdateRefresh(true))
}

// progressTrackSequence tracks iteration over a typed sequence.
func progressTrackSequence[T any](p *Progress, sequence []T, options TrackOptions) iter.Seq[T] {
	return func(yield func(T) bool) {
		total := options.total
		if total == nil {
			if len(sequence) > 0 {
				value := float64(len(sequence))
				total = &value
			}
		}
		var taskID TaskID
		if options.taskID == nil {
			description := options.description
			if !options.descriptionSet && description == "" {
				description = "Working..."
			}
			taskID = p.AddTask(description, WithAddTaskTotal(total), WithAddTaskCompleted(options.completed))
		} else {
			taskID = *options.taskID
			p.Update(taskID, WithUpdateTotalPtr(total), WithUpdateCompleted(float64(options.completed)))
		}

		if p.Live.AutoRefresh {
			thread := newTrackThread(p, taskID, options.updatePeriod)
			thread.start()
			defer thread.stop()
			for _, value := range sequence {
				if !yield(value) {
					return
				}
				thread.Increment(1)
			}
			return
		}
		for _, value := range sequence {
			if !yield(value) {
				return
			}
			p.Advance(taskID, 1)
			p.Refresh()
		}
	}
}

// Track tracks progress by iterating over a sequence. It mirrors
// Progress.track: the returned iterator yields each value, advancing the task
// after each iteration.
func (p *Progress) Track(sequence []any, opts ...TrackOption) iter.Seq[any] {
	options := resolveTrackOptions(opts)
	return progressTrackSequence(p, sequence, options)
}

// ProgressTrack tracks a typed sequence with a Progress. It is the generic
// counterpart of Progress.Track.
//
//nolint:revive // Exported name is part of the public API.
func ProgressTrack[T any](p *Progress, sequence []T, opts ...TrackOption) iter.Seq[T] {
	options := resolveTrackOptions(opts)
	return progressTrackSequence(p, sequence, options)
}

// Track tracks progress by iterating over a sequence, creating a temporary
// Progress with the default columns. It mirrors the module-level
// rich.progress.track function.
func Track[T any](sequence []T, opts ...TrackOption) iter.Seq[T] {
	options := resolveTrackOptions(opts)
	return func(yield func(T) bool) {
		var columns []ProgressColumn
		if options.description != "" {
			columns = append(columns, NewTextColumn("[progress.description]{task.description}"))
		}
		columns = append(columns,
			NewBarColumn(
				WithBarColumnStyle(options.style),
				WithBarColumnCompleteStyle(options.completeStyle),
				WithBarColumnFinishedStyle(options.finishedStyle),
				WithBarColumnPulseStyle(options.pulseStyle),
			),
			NewTaskProgressColumn(WithTaskProgressColumnShowSpeed(options.showSpeed)),
			NewTimeRemainingColumn(WithTimeRemainingColumnElapsedWhenFinished(true)),
		)
		refreshPerSecond := options.refreshPerSecond
		if refreshPerSecond == 0 {
			refreshPerSecond = 10
		}
		progress := NewProgress(columns,
			WithProgressAutoRefresh(options.autoRefresh),
			WithProgressConsole(options.console),
			WithProgressTransient(options.transient),
			WithProgressGetTime(options.getTime),
			WithProgressRefreshPerSecond(refreshPerSecond),
			WithProgressDisable(options.disable),
		)
		progress.Enter()
		defer progress.Exit()
		options.descriptionSet = true
		progressTrackSequence(progress, sequence, options)(yield)
	}
}

// WrapFileOption configures [Progress.WrapFile], [Progress.Open] and the
// package-level WrapFile/Open functions.
type WrapFileOption func(*WrapFileOptions)

type WrapFileOptions struct {
	total            *int64
	totalSet         bool
	taskID           *TaskID
	description      string
	descriptionSet   bool
	closeHandle      bool
	closeHandleSet   bool
	mode             string
	buffering        int
	bufferingSet     bool
	autoRefresh      bool
	console          *consolepkg.Console
	transient        bool
	getTime          func() float64
	refreshPerSecond float64
	style            geometry.StyleType
	completeStyle    geometry.StyleType
	finishedStyle    geometry.StyleType
	pulseStyle       geometry.StyleType
	disable          bool
}

// WithReadTotal sets the total number of bytes to read.
func WithReadTotal(total int64) WrapFileOption {
	return func(options *WrapFileOptions) {
		value := total
		options.total = &value
		options.totalSet = true
	}
}

// WithReadTaskID sets the task to track.
func WithReadTaskID(taskID TaskID) WrapFileOption {
	return func(options *WrapFileOptions) {
		value := taskID
		options.taskID = &value
	}
}

// WithReadDescription sets the description of the task (default
// "Reading...").
func WithReadDescription(description string) WrapFileOption {
	return func(options *WrapFileOptions) {
		options.description = description
		options.descriptionSet = true
	}
}

// WithReadCloseHandle controls whether the wrapped handle is closed by
// Close (Python's close_handle).
func WithReadCloseHandle(closeHandle bool) WrapFileOption {
	return func(options *WrapFileOptions) {
		options.closeHandle = closeHandle
		options.closeHandleSet = true
	}
}

// WithReadMode sets the file mode for Open: "r", "rt" or "rb".
func WithReadMode(mode string) WrapFileOption {
	return func(options *WrapFileOptions) { options.mode = mode }
}

// WithReadBuffering sets the buffering strategy for Open, mirroring the
// buffering argument of io.open.
func WithReadBuffering(buffering int) WrapFileOption {
	return func(options *WrapFileOptions) {
		options.buffering = buffering
		options.bufferingSet = true
	}
}

// WithReadAutoRefresh enables or disables automatic refresh (default true).
func WithReadAutoRefresh(autoRefresh bool) WrapFileOption {
	return func(options *WrapFileOptions) { options.autoRefresh = autoRefresh }
}

// WithReadConsole sets the console for the package-level functions.
func WithReadConsole(console *consolepkg.Console) WrapFileOption {
	return func(options *WrapFileOptions) { options.console = console }
}

// WithReadTransient clears the progress on exit (default false).
func WithReadTransient(transient bool) WrapFileOption {
	return func(options *WrapFileOptions) { options.transient = transient }
}

// WithReadGetTime sets the clock for the package-level functions.
func WithReadGetTime(getTime func() float64) WrapFileOption {
	return func(options *WrapFileOptions) { options.getTime = getTime }
}

// WithReadRefreshPerSecond sets the refresh rate (default 10).
func WithReadRefreshPerSecond(refreshPerSecond float64) WrapFileOption {
	return func(options *WrapFileOptions) { options.refreshPerSecond = refreshPerSecond }
}

// WithReadStyle sets the style for the bar background.
func WithReadStyle(style geometry.StyleType) WrapFileOption {
	return func(options *WrapFileOptions) { options.style = style }
}

// WithReadCompleteStyle sets the style for the completed bar.
func WithReadCompleteStyle(style geometry.StyleType) WrapFileOption {
	return func(options *WrapFileOptions) { options.completeStyle = style }
}

// WithReadFinishedStyle sets the style for a finished bar.
func WithReadFinishedStyle(style geometry.StyleType) WrapFileOption {
	return func(options *WrapFileOptions) { options.finishedStyle = style }
}

// WithReadPulseStyle sets the style for pulsing bars.
func WithReadPulseStyle(style geometry.StyleType) WrapFileOption {
	return func(options *WrapFileOptions) { options.pulseStyle = style }
}

// WithReadDisable disables the progress display.
func WithReadDisable(disable bool) WrapFileOption {
	return func(options *WrapFileOptions) { options.disable = disable }
}

// resolveWrapFileOptions applies options over the defaults.
func resolveWrapFileOptions(opts []WrapFileOption) WrapFileOptions {
	options := WrapFileOptions{
		description:      "Reading...",
		mode:             "r",
		buffering:        -1,
		autoRefresh:      true,
		refreshPerSecond: 10,
		style:            "bar.back",
		completeStyle:    "bar.complete",
		finishedStyle:    "bar.finished",
		pulseStyle:       "bar.pulse",
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return options
}

// ProgressReader is a reader that tracks progress while it's being read from.
// It mirrors rich.progress._Reader.
//
//nolint:revive // Exported name is part of the public API.
type ProgressReader struct {
	// Reader is the underlying reader.
	Reader io.Reader
	// Progress is the progress display updated as data is read.
	Progress *Progress
	// Task is the task advanced as data is read.
	Task TaskID
	// CloseHandle closes the underlying reader when Close is called.
	CloseHandle bool
	// Mode is the file mode (Python's mode attribute).
	Mode string
	// Name is the file name (Python's name attribute).
	Name string

	closer io.Closer
	buffer *bufio.Reader
	closed bool
}

// Read reads up to len(p) bytes and advances the task by the number of bytes
// read. It mirrors _Reader.read.
func (r *ProgressReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.Progress.Advance(r.Task, float64(n))
	return n, err //nolint:wrapcheck // Preserves io.EOF for io.ReadAll and other callers.
}

// readString advances the task and returns the string read.
func (r *ProgressReader) bufferReader() *bufio.Reader {
	if r.buffer == nil {
		r.buffer = bufio.NewReader(r.Reader)
	}
	return r.buffer
}

// ReadLine reads until a newline, advancing the task by the bytes read. It
// mirrors _Reader.readline.
func (r *ProgressReader) ReadLine() (string, error) {
	line, err := r.bufferReader().ReadString('\n')
	r.Progress.Advance(r.Task, float64(len(line)))
	if err == io.EOF && line != "" {
		return line, nil
	}
	return line, err //nolint:wrapcheck // Preserves io.EOF from bufio.Reader.
}

// ReadString reads until the first occurrence of delim, advancing the task by
// the bytes read. It mirrors _Reader.readline for a custom delimiter.
func (r *ProgressReader) ReadString(delim byte) (string, error) {
	text, err := r.bufferReader().ReadString(delim)
	r.Progress.Advance(r.Task, float64(len(text)))
	if err == io.EOF && text != "" {
		return text, nil
	}
	return text, err //nolint:wrapcheck // Preserves io.EOF from bufio.Reader.
}

// Closed reports whether the reader has been closed.
func (r *ProgressReader) Closed() bool { return r.closed }

// Close closes the underlying handle when CloseHandle is true. It mirrors
// _Reader.close.
func (r *ProgressReader) Close() error {
	var err error
	if r.CloseHandle {
		if closer, ok := r.Reader.(io.Closer); ok {
			err = closer.Close()
		} else if r.closer != nil {
			err = r.closer.Close()
		}
	}
	r.closed = true
	return err //nolint:wrapcheck // Preserves the underlying Close error.
}

// Seek seeks the underlying reader and updates the task's completed count to
// the new position. It mirrors _Reader.seek.
func (r *ProgressReader) Seek(offset int64, whence int) (int64, error) {
	seeker, ok := r.Reader.(io.Seeker)
	if !ok {
		return 0, fmt.Errorf("underlying reader is not seekable")
	}
	pos, err := seeker.Seek(offset, whence)
	if err == nil {
		r.Progress.Update(r.Task, WithUpdateCompleted(float64(pos)))
	}
	return pos, err //nolint:wrapcheck // Preserves the underlying Seek error.
}

// Tell returns the current offset of the underlying seeker. It mirrors
// _Reader.tell.
func (r *ProgressReader) Tell() (int64, error) {
	seeker, ok := r.Reader.(io.Seeker)
	if !ok {
		return 0, fmt.Errorf("underlying reader is not seekable")
	}
	return seeker.Seek(0, io.SeekCurrent) //nolint:wrapcheck // Preserves the underlying Seek error.
}

// IsAtty reports whether the underlying reader is a terminal.
func (r *ProgressReader) IsAtty() bool {
	if isatty, ok := r.Reader.(interface{ Isatty() bool }); ok {
		return isatty.Isatty()
	}
	if isatty, ok := r.Reader.(interface{ IsAtty() bool }); ok {
		return isatty.IsAtty()
	}
	return false
}

// WrapFile tracks progress reading from a reader. It mirrors
// Progress.wrap_file. total may be nil when the task already has a total.
// It returns an error if no total can be determined.
func (p *Progress) WrapFile(file io.Reader, total *int64, opts ...WrapFileOption) (*ProgressReader, error) {
	options := resolveWrapFileOptions(opts)
	if options.totalSet && options.total != nil {
		total = options.total
	}
	var totalBytes *float64
	if total != nil {
		value := float64(*total)
		totalBytes = &value
	} else if options.taskID != nil {
		p.mu.Lock()
		if task, ok := p.tasks[*options.taskID]; ok {
			totalBytes = task.Total
		}
		p.mu.Unlock()
	}
	if totalBytes == nil {
		return nil, fmt.Errorf("unable to get the total number of bytes, please specify 'total'")
	}
	var taskID TaskID
	if options.taskID == nil {
		taskID = p.AddTask(options.description, WithAddTaskTotal(totalBytes))
	} else {
		taskID = *options.taskID
		p.Update(taskID, WithUpdateTotal(*totalBytes))
	}
	closeHandle := false
	if options.closeHandleSet {
		closeHandle = options.closeHandle
	}
	return &ProgressReader{
		Reader:      file,
		Progress:    p,
		Task:        taskID,
		CloseHandle: closeHandle,
	}, nil
}

// normalizeReadMode normalizes a Python open mode by sorting its characters,
// mirroring rich.progress.Progress.open.
func normalizeReadMode(mode string) (string, bool) {
	runes := []rune(mode)
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
	normalized := string(runes)
	switch normalized {
	case "br", "rt", "r":
		return normalized, true
	}
	return normalized, false
}

// Open tracks progress while reading from a file. It mirrors
// Progress.open; mode must be "r", "rt" or "rb". The returned reader also
// provides ReadLine and ReadString for text mode.
func (p *Progress) Open(path string, opts ...WrapFileOption) (*ProgressReader, error) {
	options := resolveWrapFileOptions(opts)
	mode := options.mode
	normalized, ok := normalizeReadMode(mode)
	if !ok {
		return nil, fmt.Errorf("invalid mode %s", color.ColorPyRepr(mode))
	}
	buffering := options.buffering
	if normalized == "br" && buffering == 1 {
		// Python warns that line buffering isn't supported in binary mode and
		// uses the default buffer size.
		buffering = -1
	} else if normalized == "rt" || normalized == "r" {
		if buffering == 0 {
			return nil, fmt.Errorf("can't have unbuffered text I/O")
		}
		if buffering == 1 {
			buffering = -1
		}
	}
	_ = buffering

	var totalBytes float64
	if options.totalSet && options.total != nil {
		totalBytes = float64(*options.total)
	} else {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", path, err)
		}
		totalBytes = float64(info.Size())
	}

	var taskID TaskID
	if options.taskID == nil {
		taskID = p.AddTask(options.description, WithAddTaskTotal(&totalBytes))
	} else {
		taskID = *options.taskID
		p.Update(taskID, WithUpdateTotal(totalBytes))
	}

	handle, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return &ProgressReader{
		Reader:      handle,
		Progress:    p,
		Task:        taskID,
		CloseHandle: true,
		Mode:        mode,
		Name:        path,
		closer:      handle,
	}, nil
}

// ReadContext holds a Progress and reader started around a read, mirroring
// the context manager returned by rich.progress.open and wrap_file.
type ReadContext struct {
	// Progress is the progress display.
	Progress *Progress
	// Reader is the progress reader.
	Reader *ProgressReader
}

// Enter starts the progress display and returns the reader, mirroring
// _ReadContext.__enter__.
func (c *ReadContext) Enter() *ProgressReader {
	c.Progress.Start()
	return c.Reader
}

// Exit stops the progress display and closes the reader, mirroring
// _ReadContext.__exit__.
func (c *ReadContext) Exit() {
	c.Progress.Stop()
	_ = c.Reader.Close()
}

// Close stops the progress display and closes the reader.
func (c *ReadContext) Close() {
	c.Exit()
}

// newReadProgress creates the Progress used by the package-level WrapFile and
// Open functions, mirroring their column setup.
func newReadProgress(options WrapFileOptions) *Progress {
	var columns []ProgressColumn
	if options.description != "" {
		columns = append(columns, NewTextColumn("[progress.description]{task.description}"))
	}
	columns = append(columns,
		NewBarColumn(
			WithBarColumnStyle(options.style),
			WithBarColumnCompleteStyle(options.completeStyle),
			WithBarColumnFinishedStyle(options.finishedStyle),
			WithBarColumnPulseStyle(options.pulseStyle),
		),
		NewDownloadColumn(),
		NewTimeRemainingColumn(),
	)
	refreshPerSecond := options.refreshPerSecond
	if refreshPerSecond == 0 {
		refreshPerSecond = 10
	}
	return NewProgress(columns,
		WithProgressAutoRefresh(options.autoRefresh),
		WithProgressConsole(options.console),
		WithProgressTransient(options.transient),
		WithProgressGetTime(options.getTime),
		WithProgressRefreshPerSecond(refreshPerSecond),
		WithProgressDisable(options.disable),
	)
}

// WrapFile reads bytes from a reader while tracking progress, creating a
// Progress with the default download columns. It mirrors the module-level
// rich.progress.wrap_file. Use [ReadContext.Enter] and [ReadContext.Close]
// around the read.
func WrapFile(file io.Reader, total int64, opts ...WrapFileOption) (*ReadContext, error) {
	options := resolveWrapFileOptions(opts)
	progress := newReadProgress(options)
	totalValue := total
	reader, err := progress.WrapFile(file, &totalValue, append(opts, WithReadCloseHandle(false))...)
	if err != nil {
		return nil, err
	}
	return &ReadContext{Progress: progress, Reader: reader}, nil
}

// Open reads from a file while tracking progress, creating a Progress with
// the default download columns. It mirrors the module-level
// rich.progress.open. Use [ReadContext.Enter] and [ReadContext.Close] around
// the read.
func Open(path string, opts ...WrapFileOption) (*ReadContext, error) {
	options := resolveWrapFileOptions(opts)
	progress := newReadProgress(options)
	reader, err := progress.Open(path, opts...)
	if err != nil {
		return nil, err
	}
	return &ReadContext{Progress: progress, Reader: reader}, nil
}

// StartTask starts a task (used when calculating elapsed time). It mirrors
// Progress.start_task.
func (p *Progress) StartTask(taskID TaskID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	task := p.tasks[taskID]
	if task == nil {
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	if task.StartTime == nil {
		current := p.GetTime()
		task.StartTime = &current
	}
}

// StopTask stops a task, freezing the elapsed time. It mirrors
// Progress.stop_task.
func (p *Progress) StopTask(taskID TaskID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	task := p.tasks[taskID]
	if task == nil {
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	currentTime := p.GetTime()
	if task.StartTime == nil {
		start := currentTime
		task.StartTime = &start
	}
	stop := currentTime
	task.StopTime = &stop
}

// ProgressUpdateOption configures [Progress.Update].
//
//nolint:revive // Exported name is part of the public API.
type ProgressUpdateOption func(*ProgressUpdateOptions)

// ProgressUpdateOptions holds the options of [Progress.Update].
//
//nolint:revive // Exported name is part of the public API.
type ProgressUpdateOptions struct {
	total       *float64
	completed   *float64
	advance     *float64
	description *string
	visible     *bool
	refresh     bool
	fields      map[string]any
}

// WithUpdateTotal updates the task total (Python's total keyword argument).
func WithUpdateTotal(total float64) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		value := total
		options.total = &value
	}
}

// WithUpdateTotalPtr updates the task total from a pointer (nil leaves the
// total unchanged).
func WithUpdateTotalPtr(total *float64) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		if total != nil {
			value := *total
			options.total = &value
		}
	}
}

// WithUpdateCompleted updates the completed count (Python's completed
// keyword argument).
func WithUpdateCompleted(completed float64) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		value := completed
		options.completed = &value
	}
}

// WithUpdateAdvance adds to the completed count (Python's advance keyword
// argument).
func WithUpdateAdvance(advance float64) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		value := advance
		options.advance = &value
	}
}

// WithUpdateDescription changes the task description (Python's description
// keyword argument).
func WithUpdateDescription(description string) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		value := description
		options.description = &value
	}
}

// WithUpdateVisible sets the visible flag (Python's visible keyword
// argument).
func WithUpdateVisible(visible bool) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) {
		value := visible
		options.visible = &value
	}
}

// WithUpdateRefresh forces a refresh of progress information (Python's
// refresh keyword argument).
func WithUpdateRefresh(refresh bool) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) { options.refresh = refresh }
}

// WithUpdateFields updates arbitrary task fields (Python's **fields).
func WithUpdateFields(fields map[string]any) ProgressUpdateOption {
	return func(options *ProgressUpdateOptions) { options.fields = fields }
}

// Update updates information associated with a task. It mirrors
// Progress.update.
func (p *Progress) Update(taskID TaskID, opts ...ProgressUpdateOption) {
	options := ProgressUpdateOptions{}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	p.mu.Lock()
	task := p.tasks[taskID]
	if task == nil {
		p.mu.Unlock()
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	completedStart := task.Completed

	if options.total != nil && (task.Total == nil || *options.total != *task.Total) {
		total := *options.total
		task.Total = &total
		task.resetLocked()
	}
	if options.advance != nil {
		task.Completed += *options.advance
	}
	if options.completed != nil {
		task.Completed = *options.completed
	}
	if options.description != nil {
		task.Description = *options.description
	}
	if options.visible != nil {
		task.Visible = *options.visible
	}
	if len(options.fields) > 0 {
		if task.Fields == nil {
			task.Fields = map[string]any{}
		}
		for key, value := range options.fields {
			task.Fields[key] = value
		}
	}
	updateCompleted := task.Completed - completedStart

	currentTime := p.GetTime()
	task.appendSampleLocked(currentTime, updateCompleted, p.SpeedEstimatePeriod, true)
	if task.Total != nil && task.Completed >= *task.Total && task.FinishedTime == nil {
		task.FinishedTime = task.elapsedLocked()
	}
	p.mu.Unlock()

	if options.refresh {
		p.Refresh()
	}
}

// UpdateOf updates a task with fields converted from a typed struct or string
// keyed map by [FieldsOf]. It is shorthand for Update with
// [WithUpdateFields]:
//
//	progress.UpdateOf(taskID, stepFields{Name: name, Action: action})
//
// A [WithUpdateFields] option in opts is overridden by fields.
func (p *Progress) UpdateOf[T any](taskID TaskID, fields T, opts ...ProgressUpdateOption) {
	combined := make([]ProgressUpdateOption, 0, len(opts)+1)
	combined = append(combined, opts...)
	combined = append(combined, WithUpdateFields(fieldspkg.FieldsOf(fields)))
	p.Update(taskID, combined...)
}

// ProgressResetOption configures [Progress.Reset].
//
//nolint:revive // Exported name is part of the public API.
type ProgressResetOption func(*ProgressResetOptions)

// ProgressResetOptions holds the options of [Progress.Reset].
//
//nolint:revive // Exported name is part of the public API.
type ProgressResetOptions struct {
	start       bool
	total       *float64
	completed   int
	visible     *bool
	description *string
	fields      map[string]any
}

// WithResetStart starts the task after resetting (Python's start argument,
// default true).
func WithResetStart(start bool) ProgressResetOption {
	return func(options *ProgressResetOptions) { options.start = start }
}

// WithResetTotal sets a new total (Python's total argument).
func WithResetTotal(total float64) ProgressResetOption {
	return func(options *ProgressResetOptions) {
		value := total
		options.total = &value
	}
}

// WithResetCompleted sets the completed count (Python's completed argument,
// default 0).
func WithResetCompleted(completed int) ProgressResetOption {
	return func(options *ProgressResetOptions) { options.completed = completed }
}

// WithResetVisible sets the visible flag (Python's visible argument).
func WithResetVisible(visible bool) ProgressResetOption {
	return func(options *ProgressResetOptions) {
		value := visible
		options.visible = &value
	}
}

// WithResetDescription changes the task description (Python's description
// argument).
func WithResetDescription(description string) ProgressResetOption {
	return func(options *ProgressResetOptions) {
		value := description
		options.description = &value
	}
}

// WithResetFields replaces the task fields (Python's **fields).
func WithResetFields(fields map[string]any) ProgressResetOption {
	return func(options *ProgressResetOptions) { options.fields = fields }
}

// Reset resets a task so completed is 0 and the clock is reset. It mirrors
// Progress.reset.
func (p *Progress) Reset(taskID TaskID, opts ...ProgressResetOption) {
	options := ProgressResetOptions{start: true}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	currentTime := p.GetTime()
	p.mu.Lock()
	task := p.tasks[taskID]
	if task == nil {
		p.mu.Unlock()
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	task.resetLocked()
	if options.start {
		start := currentTime
		task.StartTime = &start
	} else {
		task.StartTime = nil
	}
	if options.total != nil {
		total := *options.total
		task.Total = &total
	}
	task.Completed = float64(options.completed)
	if options.visible != nil {
		task.Visible = *options.visible
	}
	if len(options.fields) > 0 {
		task.Fields = options.fields
	}
	if options.description != nil {
		task.Description = *options.description
	}
	task.FinishedTime = nil
	p.mu.Unlock()
	p.Refresh()
}

// Advance advances a task by a number of steps (default 1). It mirrors
// Progress.advance.
func (p *Progress) Advance(taskID TaskID, advance ...float64) {
	step := 1.0
	if len(advance) > 0 {
		step = advance[0]
	}
	currentTime := p.GetTime()
	p.mu.Lock()
	task := p.tasks[taskID]
	if task == nil {
		p.mu.Unlock()
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	completedStart := task.Completed
	task.Completed += step
	updateCompleted := task.Completed - completedStart
	task.appendSampleLocked(currentTime, updateCompleted, p.SpeedEstimatePeriod, false)
	if task.Total != nil && task.Completed >= *task.Total && task.FinishedTime == nil {
		task.FinishedTime = task.elapsedLocked()
		task.FinishedSpeed = task.speedLocked()
	}
	p.mu.Unlock()
}

// Refresh refreshes the progress information. It mirrors Progress.refresh.
func (p *Progress) Refresh() {
	if !p.Disable && p.Live.IsStarted() {
		p.Live.Refresh()
	}
}

// GetRenderable returns a renderable for the progress display. It mirrors
// Progress.get_renderable.
func (p *Progress) GetRenderable() geometry.RenderableType {
	return core.NewGroup(p.GetRenderables()...)
}

// getRenderable is the callback passed to Live.
func (p *Progress) getRenderable() geometry.RenderableType {
	return p.GetRenderable()
}

// GetRenderables returns a list of renderables for the progress display. It
// mirrors Progress.get_renderables.
func (p *Progress) GetRenderables() []geometry.RenderableType {
	return []geometry.RenderableType{p.MakeTasksTable(p.Tasks())}
}

// MakeTasksTable returns a table to render the Progress display. It mirrors
// Progress.make_tasks_table.
func (p *Progress) MakeTasksTable(tasks []*Task) *tablepkg.Table {
	args := make([]any, 0, len(p.Columns)+2)
	for _, column := range p.Columns {
		copied := column.GetTableColumn().Copy()
		args = append(args, copied)
	}
	args = append(args, tablepkg.WithTablePadding([2]int{0, 1}), tablepkg.WithTableExpand(p.Expand))
	table := tablepkg.NewTableGrid(args...)
	for _, task := range tasks {
		if task.Visible {
			row := make([]geometry.RenderableType, 0, len(p.Columns))
			for _, column := range p.Columns {
				row = append(row, column.Render(task))
			}
			table.AddRow(row...)
		}
	}
	return table
}

// Render implements [core.Renderable], mirroring Progress.__rich__.
func (p *Progress) Render(console core.Console, options geometry.ConsoleOptions) []core.Segment {
	if console == nil {
		console = consolepkg.GetConsole()
	}
	renderable := p.GetRenderable()
	return console.Render(renderable, &options)
}

// AddTaskOption configures [Progress.AddTask].
type AddTaskOption func(*AddTaskOptions)

type AddTaskOptions struct {
	start     bool
	startSet  bool
	total     *float64
	totalSet  bool
	completed int
	visible   bool
	fields    map[string]any
}

// WithAddTaskStart starts the task immediately (Python's start argument,
// default true).
func WithAddTaskStart(start bool) AddTaskOption {
	return func(options *AddTaskOptions) {
		options.start = start
		options.startSet = true
	}
}

// WithAddTaskTotal sets the total number of steps (Python's total argument,
// default 100). Pass nil to render a pulsing animation.
func WithAddTaskTotal(total *float64) AddTaskOption {
	return func(options *AddTaskOptions) {
		options.total = total
		options.totalSet = true
	}
}

// WithAddTaskTotalValue sets the total number of steps to a numeric value.
func WithAddTaskTotalValue(total float64) AddTaskOption {
	return func(options *AddTaskOptions) {
		value := total
		options.total = &value
		options.totalSet = true
	}
}

// WithAddTaskCompleted sets the number of steps completed (Python's
// completed argument, default 0).
func WithAddTaskCompleted(completed int) AddTaskOption {
	return func(options *AddTaskOptions) { options.completed = completed }
}

// WithAddTaskVisible sets the visibility of the task (Python's visible
// argument, default true).
func WithAddTaskVisible(visible bool) AddTaskOption {
	return func(options *AddTaskOptions) { options.visible = visible }
}

// WithAddTaskFields sets arbitrary fields (Python's **fields).
func WithAddTaskFields(fields map[string]any) AddTaskOption {
	return func(options *AddTaskOptions) { options.fields = fields }
}

// AddTask adds a new 'task' to the progress display and returns its ID. It
// mirrors Progress.add_task.
func (p *Progress) AddTask(description string, opts ...AddTaskOption) TaskID {
	total := 100.0
	options := AddTaskOptions{
		start:   true,
		total:   &total,
		visible: true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	p.mu.Lock()
	fields := options.fields
	if fields == nil {
		fields = map[string]any{}
	}
	task := NewTask(p.taskIndex, description, options.total, float64(options.completed), p.GetTime,
		WithTaskVisible(options.visible),
		WithTaskFields(fields),
	)
	task.mu = &p.mu
	p.tasks[p.taskIndex] = task
	p.taskOrder = append(p.taskOrder, p.taskIndex)
	if options.start {
		current := p.GetTime()
		task.StartTime = &current
	}
	newTaskIndex := p.taskIndex
	p.taskIndex++
	p.mu.Unlock()
	p.Refresh()
	return newTaskIndex
}

// AddTaskOf adds a task whose fields are converted from a typed struct or
// string keyed map by [FieldsOf]. It is shorthand for AddTask with
// [WithAddTaskFields]:
//
//	id := progress.AddTaskOf("Installing", appFields{Name: "one"}, WithAddTaskTotalValue(4))
//
// A [WithAddTaskFields] option in opts is overridden by fields.
func (p *Progress) AddTaskOf[T any](description string, fields T, opts ...AddTaskOption) TaskID {
	combined := make([]AddTaskOption, 0, len(opts)+1)
	combined = append(combined, opts...)
	combined = append(combined, WithAddTaskFields(fieldspkg.FieldsOf(fields)))
	return p.AddTask(description, combined...)
}

// RemoveTask deletes a task if it exists. It mirrors Progress.remove_task.
func (p *Progress) RemoveTask(taskID TaskID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.tasks[taskID]; !ok {
		panic(fmt.Errorf("progress: unknown task id %d", int(taskID)))
	}
	delete(p.tasks, taskID)
	for index, id := range p.taskOrder {
		if id == taskID {
			p.taskOrder = append(p.taskOrder[:index], p.taskOrder[index+1:]...)
			break
		}
	}
}

// Compile-time interface checks.
var (
	_ core.Renderable = (*Progress)(nil)
	_ ProgressColumn  = (*RenderableColumn)(nil)
	_ ProgressColumn  = (*SpinnerColumn)(nil)
	_ ProgressColumn  = (*TextColumn)(nil)
	_ ProgressColumn  = (*BarColumn)(nil)
	_ ProgressColumn  = (*TimeElapsedColumn)(nil)
	_ ProgressColumn  = (*TaskProgressColumn)(nil)
	_ ProgressColumn  = (*TimeRemainingColumn)(nil)
	_ ProgressColumn  = (*FileSizeColumn)(nil)
	_ ProgressColumn  = (*TotalFileSizeColumn)(nil)
	_ ProgressColumn  = (*MofNCompleteColumn)(nil)
	_ ProgressColumn  = (*DownloadColumn)(nil)
	_ ProgressColumn  = (*TransferSpeedColumn)(nil)
	_ ProgressColumn  = ProgressColumnFunc(nil)
)
