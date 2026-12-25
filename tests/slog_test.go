package richtest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	colorpkg "github.com/chhongzh/go-rich/color"
	consolepkg "github.com/chhongzh/go-rich/console"
	slogpkg "github.com/chhongzh/go-rich/slog"
)

// slogTestTime is the fixed record time used by most slog handler tests. It is
// in time.Local so formatted output is deterministic in any time zone.
func slogTestTime() time.Time {
	return time.Date(2024, 1, 2, 3, 4, 5, 123000000, time.Local)
}

func slogTestRecord(level slog.Level, message string, attrs ...slog.Attr) slog.Record {
	record := slog.NewRecord(slogTestTime(), level, message, 0)
	record.AddAttrs(attrs...)
	return record
}

// slogTestRender runs one record through a handler and returns the rendered
// output without trailing padding or the final newline.
func slogTestRender(width int, color any, handlerOpts []slogpkg.SlogHandlerOption, record slog.Record) string {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(width), consolepkg.WithColorSystem(color))
	if err := slogpkg.NewSlogHandler(console, handlerOpts...).Handle(context.Background(), record); err != nil {
		panic(err)
	}
	return strings.TrimRight(buffer.String(), " \n")
}

// slogPlainOptions disables everything except the message and its attributes,
// so attribute formatting can be asserted exactly.
var slogPlainOptions = []slogpkg.SlogHandlerOption{
	slogpkg.WithSlogShowTime(false),
	slogpkg.WithSlogShowLevel(false),
	slogpkg.WithSlogShowSource(false),
	slogpkg.WithSlogHighlighter(nil),
	slogpkg.WithSlogKeywords(),
}

type slogTestStringer struct{ text string }

func (s slogTestStringer) String() string { return s.text }

type slogTestValuer struct{ value slog.Value }

func (v slogTestValuer) LogValue() slog.Value { return v.value }

type slogPanicWriter struct{}

func (slogPanicWriter) Write([]byte) (int, error) { panic("write failed") }

func TestSlogHandlerEnabled(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		opts  []slogpkg.SlogHandlerOption
		level slog.Level
		want  bool
	}{
		{"default_debug", nil, slog.LevelDebug, false},
		{"default_info", nil, slog.LevelInfo, true},
		{"default_warn", nil, slog.LevelWarn, true},
		{"default_error", nil, slog.LevelError, true},
		{"debug_allows_debug", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelDebug)}, slog.LevelDebug, true},
		{"debug_allows_below_debug", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelDebug)}, slog.LevelDebug - 1, false},
		{"warn_rejects_info", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelWarn)}, slog.LevelInfo, false},
		{"warn_allows_warn", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelWarn)}, slog.LevelWarn, true},
		{"error_rejects_warn", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelError)}, slog.LevelWarn, false},
		{"error_allows_error", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slog.LevelError)}, slog.LevelError, true},
		{"critical_allows_critical", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slogpkg.SlogLevelCritical)}, slogpkg.SlogLevelCritical, true},
		{"critical_rejects_error", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(slogpkg.SlogLevelCritical)}, slog.LevelError, false},
		{"nil_leveler_uses_default", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(nil)}, slog.LevelInfo, true},
		{"nil_leveler_rejects_debug", []slogpkg.SlogHandlerOption{slogpkg.WithSlogLevel(nil)}, slog.LevelDebug, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			console, _ := liveProgressTestConsole()
			handler := slogpkg.NewSlogHandler(console, test.opts...)
			if got := handler.Enabled(ctx, test.level); got != test.want {
				t.Fatalf("Enabled(%v) = %v, want %v", test.level, got, test.want)
			}
		})
	}

	t.Run("dynamic_level_var", func(t *testing.T) {
		console, buffer := liveProgressTestConsole(consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
		var level slog.LevelVar
		level.Set(slog.LevelDebug)
		handler := slogpkg.NewSlogHandler(console, slogpkg.WithSlogLevel(&level), slogpkg.WithSlogShowTime(false), slogpkg.WithSlogShowSource(false))
		logger := slog.New(handler)
		logger.Debug("first")
		if !strings.Contains(buffer.String(), "first") {
			t.Fatalf("debug not logged while level is DEBUG: %q", buffer.String())
		}
		buffer.Reset()
		level.Set(slog.LevelError)
		logger.Info("second")
		if buffer.Len() != 0 {
			t.Fatalf("info logged after level raised to ERROR: %q", buffer.String())
		}
		logger.Error("third")
		if !strings.Contains(buffer.String(), "third") {
			t.Fatalf("error not logged at ERROR level: %q", buffer.String())
		}
	})

	t.Run("nil_receiver", func(t *testing.T) {
		var handler *slogpkg.SlogHandler
		if handler.Enabled(ctx, slog.LevelInfo) {
			t.Fatal("nil handler should not be enabled")
		}
		if err := handler.Handle(ctx, slogTestRecord(slog.LevelError, "x")); err != nil {
			t.Fatalf("nil handler Handle error: %v", err)
		}
		if handler.WithAttrs([]slog.Attr{slog.Int("k", 1)}) != nil {
			t.Fatal("nil handler WithAttrs should return nil")
		}
		if handler.WithGroup("g") != nil {
			t.Fatal("nil handler WithGroup should return nil")
		}
	})
}

func TestSlogHandlerAttrs(t *testing.T) {
	at := time.Date(2024, 1, 2, 3, 4, 5, 123000000, time.UTC)
	tests := []struct {
		name    string
		message string
		attrs   []slog.Attr
		want    string
	}{
		{"no_attrs", "msg", nil, "msg"},
		{"string", "msg", []slog.Attr{slog.String("name", "rich")}, "msg name=rich"},
		{"string_with_space_quoted", "msg", []slog.Attr{slog.String("name", "hello world")}, `msg name="hello world"`},
		{"string_with_equals_quoted", "msg", []slog.Attr{slog.String("expr", "a=b")}, `msg expr="a=b"`},
		{"string_empty_quoted", "msg", []slog.Attr{slog.String("name", "")}, `msg name=""`},
		{"string_newline_quoted", "msg", []slog.Attr{slog.String("note", "a\nb")}, `msg note="a\nb"`},
		{"int", "msg", []slog.Attr{slog.Int("count", 3)}, "msg count=3"},
		{"int64", "msg", []slog.Attr{slog.Int64("count", 3000000000)}, "msg count=3000000000"},
		{"uint64", "msg", []slog.Attr{slog.Uint64("count", 7)}, "msg count=7"},
		{"float", "msg", []slog.Attr{slog.Float64("ratio", 3.5)}, "msg ratio=3.5"},
		{"bool_true", "msg", []slog.Attr{slog.Bool("ok", true)}, "msg ok=true"},
		{"bool_false", "msg", []slog.Attr{slog.Bool("ok", false)}, "msg ok=false"},
		{"duration", "msg", []slog.Attr{slog.Duration("elapsed", 1500*time.Millisecond)}, "msg elapsed=1.5s"},
		{"time", "msg", []slog.Attr{slog.Time("at", at)}, "msg at=2024-01-02T03:04:05.123Z"},
		{"error_any", "msg", []slog.Attr{slog.Any("err", errors.New("boom"))}, "msg err=boom"},
		{"stringer_any", "msg", []slog.Attr{slog.Any("item", slogTestStringer{text: "widget"})}, "msg item=widget"},
		{"nil_any", "msg", []slog.Attr{slog.Any("v", nil)}, "msg v=<nil>"},
		{"struct_any", "msg", []slog.Attr{slog.Any("v", struct{ X int }{2})}, "msg v={2}"},
		{"log_valuer_resolved", "msg", []slog.Attr{slog.Any("v", slogTestValuer{value: slog.IntValue(5)})}, "msg v=5"},
		{"group", "msg", []slog.Attr{slog.Group("req", slog.String("method", "GET"), slog.Int("status", 200))}, "msg req.method=GET req.status=200"},
		{"nested_group", "msg", []slog.Attr{slog.Group("a", slog.Group("b", slog.Int("c", 1)))}, "msg a.b.c=1"},
		{"empty_group_inlined", "msg", []slog.Attr{slog.Group("", slog.Int("x", 1))}, "msg x=1"},
		{"empty_key_ignored", "msg", []slog.Attr{{}, slog.Int("x", 1)}, "msg x=1"},
		{"empty_group_members_ignored", "msg", []slog.Attr{slog.Group("empty")}, "msg"},
		{"multiple", "msg", []slog.Attr{slog.Int("a", 1), slog.String("b", "two"), slog.Bool("c", true)}, "msg a=1 b=two c=true"},
		{"empty_message_with_attr", "", []slog.Attr{slog.String("k", "v")}, "k=v"},
		{"empty_message_only", "", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := slogTestRender(200, colorpkg.ColorSystemNone, slogPlainOptions, slogTestRecord(slog.LevelInfo, test.message, test.attrs...))
			if got != test.want {
				t.Fatalf("rendered = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSlogHandlerStyledLevels(t *testing.T) {
	opts := []slogpkg.SlogHandlerOption{
		slogpkg.WithSlogLevel(slog.LevelDebug - 8),
		slogpkg.WithSlogShowTime(false),
		slogpkg.WithSlogShowSource(false),
		slogpkg.WithSlogHighlighter(nil),
		slogpkg.WithSlogKeywords(),
	}
	tests := []struct {
		name  string
		level slog.Level
		want  string
	}{
		{"debug", slog.LevelDebug, "\x1b[32mDEBUG   \x1b[0m hello"},
		{"info", slog.LevelInfo, "\x1b[34mINFO    \x1b[0m hello"},
		{"warn", slog.LevelWarn, "\x1b[33mWARN    \x1b[0m hello"},
		{"error", slog.LevelError, "\x1b[1;31mERROR   \x1b[0m hello"},
		{"critical", slogpkg.SlogLevelCritical, "\x1b[1;7;31mCRITICAL\x1b[0m hello"},
		{"custom_below_debug", slog.LevelDebug - 4, "\x1b[32mDEBUG-4 \x1b[0m hello"},
		{"custom_info_offset", slog.LevelInfo + 2, "\x1b[34mINFO+2  \x1b[0m hello"},
		{"custom_warn_offset", slog.LevelWarn + 1, "\x1b[33mWARN+1  \x1b[0m hello"},
		{"custom_error_offset", slog.LevelError + 1, "\x1b[1;31mERROR+1 \x1b[0m hello"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := slogTestRender(80, "truecolor", opts, slogTestRecord(test.level, "hello"))
			if got != test.want {
				t.Fatalf("rendered = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSlogHandlerStyledAttrsAndTime(t *testing.T) {
	at := time.Date(2024, 1, 2, 3, 4, 5, 123000000, time.UTC)
	record := slogTestRecord(slog.LevelInfo, "hi",
		slog.String("name", "rich"),
		slog.Int("n", 3),
		slog.Bool("ok", true),
		slog.Bool("no", false),
		slog.Duration("d", 1500*time.Millisecond),
		slog.Any("err", errors.New("boom")),
		slog.Any("none", nil),
		slog.Time("at", at),
	)
	got := slogTestRender(240, "truecolor", slogPlainOptions, record)
	want := "hi " +
		"\x1b[33mname\x1b[0m\x1b[1m=\x1b[0m\x1b[32mrich\x1b[0m " +
		"\x1b[33mn\x1b[0m\x1b[1m=\x1b[0m\x1b[1;36m3\x1b[0m " +
		"\x1b[33mok\x1b[0m\x1b[1m=\x1b[0m\x1b[3;92mtrue\x1b[0m " +
		"\x1b[33mno\x1b[0m\x1b[1m=\x1b[0m\x1b[3;91mfalse\x1b[0m " +
		"\x1b[33md\x1b[0m\x1b[1m=\x1b[0m\x1b[1;36m1.5s\x1b[0m " +
		"\x1b[33merr\x1b[0m\x1b[1m=\x1b[0m\x1b[1;31mboom\x1b[0m " +
		"\x1b[33mnone\x1b[0m\x1b[1m=\x1b[0m\x1b[3;35m<nil>\x1b[0m " +
		"\x1b[33mat\x1b[0m\x1b[1m=\x1b[0m\x1b[2;36m2024-01-02T03:04:05.123Z\x1b[0m"
	if got != want {
		t.Fatalf("styled attrs:\ngot:\n%q\nwant:\n%q", got, want)
	}

	t.Run("time_style", func(t *testing.T) {
		opts := []slogpkg.SlogHandlerOption{
			slogpkg.WithSlogShowLevel(false),
			slogpkg.WithSlogShowSource(false),
			slogpkg.WithSlogHighlighter(nil),
			slogpkg.WithSlogKeywords(),
		}
		out := slogTestRender(100, "truecolor", opts, slogTestRecord(slog.LevelInfo, "hello"))
		if !strings.HasPrefix(out, "\x1b[2;36m03:04:05\x1b[0m") || !strings.HasSuffix(out, "hello") {
			t.Fatalf("time-styled output = %q, want dim cyan time prefix and hello message", out)
		}
	})
}

func TestSlogHandlerMarkupHighlightKeywords(t *testing.T) {
	optsWith := func(extra ...slogpkg.SlogHandlerOption) []slogpkg.SlogHandlerOption {
		base := make([]slogpkg.SlogHandlerOption, 0, 3+len(extra))
		base = append(base,
			slogpkg.WithSlogShowTime(false),
			slogpkg.WithSlogShowLevel(false),
			slogpkg.WithSlogShowSource(false),
		)
		return append(base, extra...)
	}
	tests := []struct {
		name    string
		opts    []slogpkg.SlogHandlerOption
		message string
		want    string
	}{
		{
			name:    "default_highlighter",
			opts:    optsWith(slogpkg.WithSlogKeywords()),
			message: "value 123",
			want:    "value \x1b[1;36m123\x1b[0m",
		},
		{
			name:    "highlighter_nil_disables",
			opts:    optsWith(slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords()),
			message: "value 123",
			want:    "value 123",
		},
		{
			name:    "markup_enabled",
			opts:    optsWith(slogpkg.WithSlogMarkup(true), slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords()),
			message: "[bold]hello[/bold]",
			want:    "\x1b[1mhello\x1b[0m",
		},
		{
			name:    "markup_invalid_falls_back_to_plain",
			opts:    optsWith(slogpkg.WithSlogMarkup(true), slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords()),
			message: "[/bold]oops",
			want:    "[/bold]oops",
		},
		{
			name:    "markup_disabled_keeps_tags",
			opts:    optsWith(slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords()),
			message: "[bold]hello[/bold]",
			want:    "[bold]hello[/bold]",
		},
		{
			name:    "default_keywords",
			opts:    optsWith(slogpkg.WithSlogHighlighter(nil)),
			message: "GET /x POST",
			want:    "\x1b[1;33mGET\x1b[0m /x \x1b[1;33mPOST\x1b[0m",
		},
		{
			name:    "custom_keywords",
			opts:    optsWith(slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords("POST", "PUT")),
			message: "GET POST",
			want:    "GET \x1b[1;33mPOST\x1b[0m",
		},
		{
			name:    "no_keywords",
			opts:    optsWith(slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords()),
			message: "GET POST",
			want:    "GET POST",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := slogTestRender(120, "truecolor", test.opts, slogTestRecord(slog.LevelInfo, test.message))
			if got != test.want {
				t.Fatalf("rendered = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSlogHandlerTimeAndSource(t *testing.T) {
	plain := []slogpkg.SlogHandlerOption{
		slogpkg.WithSlogShowLevel(false),
		slogpkg.WithSlogShowSource(false),
		slogpkg.WithSlogHighlighter(nil),
		slogpkg.WithSlogKeywords(),
	}
	t.Run("default_time_format", func(t *testing.T) {
		got := slogTestRender(100, colorpkg.ColorSystemNone, plain, slogTestRecord(slog.LevelInfo, "hello"))
		if got != "03:04:05 hello" {
			t.Fatalf("rendered = %q, want 03:04:05 hello", got)
		}
	})
	t.Run("custom_time_format", func(t *testing.T) {
		opts := append([]slogpkg.SlogHandlerOption{slogpkg.WithSlogTimeFormat("2006-01-02 15:04:05.000")}, plain...)
		got := slogTestRender(100, colorpkg.ColorSystemNone, opts, slogTestRecord(slog.LevelInfo, "hello"))
		if got != "2024-01-02 03:04:05.123 hello" {
			t.Fatalf("rendered = %q, want custom Go layout", got)
		}
	})
	t.Run("empty_time_format_uses_default", func(t *testing.T) {
		opts := append([]slogpkg.SlogHandlerOption{slogpkg.WithSlogTimeFormat("")}, plain...)
		got := slogTestRender(100, colorpkg.ColorSystemNone, opts, slogTestRecord(slog.LevelInfo, "hello"))
		if got != "03:04:05 hello" {
			t.Fatalf("rendered = %q, want default time format", got)
		}
	})
	t.Run("show_time_false", func(t *testing.T) {
		opts := append([]slogpkg.SlogHandlerOption{slogpkg.WithSlogShowTime(false)}, plain...)
		got := slogTestRender(100, colorpkg.ColorSystemNone, opts, slogTestRecord(slog.LevelInfo, "hello"))
		if got != "hello" {
			t.Fatalf("rendered = %q, want hello", got)
		}
	})
	t.Run("show_level_false", func(t *testing.T) {
		opts := []slogpkg.SlogHandlerOption{
			slogpkg.WithSlogShowTime(false),
			slogpkg.WithSlogShowLevel(false),
			slogpkg.WithSlogShowSource(false),
			slogpkg.WithSlogHighlighter(nil),
			slogpkg.WithSlogKeywords(),
		}
		got := slogTestRender(100, colorpkg.ColorSystemNone, opts, slogTestRecord(slog.LevelError, "hello"))
		if got != "hello" {
			t.Fatalf("rendered = %q, want hello without level", got)
		}
	})

	// Source location from the record's program counter.
	pc, pcLine := slogTestPC()
	sourceRecord := slog.NewRecord(slogTestTime(), slog.LevelInfo, "direct", pc)
	sourceOpts := []slogpkg.SlogHandlerOption{
		slogpkg.WithSlogShowTime(false),
		slogpkg.WithSlogShowLevel(false),
		slogpkg.WithSlogHighlighter(nil),
		slogpkg.WithSlogKeywords(),
	}
	got := slogTestRender(120, colorpkg.ColorSystemNone, sourceOpts, sourceRecord)
	wantSuffix := fmt.Sprintf("slog_test.go:%d", pcLine)
	if !strings.HasSuffix(got, wantSuffix) {
		t.Fatalf("direct source output = %q, want suffix %q", got, wantSuffix)
	}

	// Source location captured by log/slog itself.
	t.Run("show_source_false", func(t *testing.T) {
		opts := append([]slogpkg.SlogHandlerOption{slogpkg.WithSlogShowSource(false)}, sourceOpts...)
		got := slogTestRender(120, colorpkg.ColorSystemNone, opts, sourceRecord)
		if strings.Contains(got, "slog_test.go") {
			t.Fatalf("source should be hidden: %q", got)
		}
	})

	// A logger call records its own caller line.
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(120), consolepkg.WithColorSystem(nil))
	logger := slog.New(slogpkg.NewSlogHandler(console,
		slogpkg.WithSlogShowTime(false),
		slogpkg.WithSlogShowLevel(false),
		slogpkg.WithSlogHighlighter(nil),
		slogpkg.WithSlogKeywords(),
	))
	_, _, callLine, _ := runtime.Caller(0)
	logger.Info("from logger")
	if out := buffer.String(); !strings.Contains(out, fmt.Sprintf("slog_test.go:%d", callLine+1)) {
		t.Fatalf("logger source output = %q, want slog_test.go:%d", out, callLine+1)
	}
}

// slogTestPC returns the program counter and source line of its caller.
func slogTestPC() (uintptr, int) {
	pcs := make([]uintptr, 1)
	if runtime.Callers(2, pcs) == 0 {
		return 0, 0
	}
	frame, _ := runtime.CallersFrames(pcs[:1]).Next()
	return pcs[0], frame.Line
}

func TestSlogHandlerWithAttrsAndGroup(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(160), consolepkg.WithColorSystem(nil))
	base := slogpkg.NewSlogHandler(console, slogPlainOptions...)
	trimmed := func() string {
		value := strings.TrimRight(buffer.String(), " \n")
		buffer.Reset()
		return value
	}

	// Attributes added before a group are not nested under it.
	logger := slog.New(base)
	derived := logger.With("base", "v", slog.Int("n", 1)).WithGroup("grp")
	derived.Warn("msg", "k", 2, slog.Group("inner", "a", "b"))
	if got, want := trimmed(), "msg base=v n=1 grp.k=2 grp.inner.a=b"; got != want {
		t.Fatalf("grouped attrs = %q, want %q", got, want)
	}

	// Groups can be nested and interleaved with WithAttrs.
	nested := logger.WithGroup("g").With("a", 1).WithGroup("h").With("b", 2)
	nested.Info("msg", "c", 3)
	if got, want := trimmed(), "msg g.a=1 g.h.b=2 g.h.c=3"; got != want {
		t.Fatalf("nested groups = %q, want %q", got, want)
	}

	// A group supplied through WithAttrs is flattened under the active group.
	logger.WithGroup("outer").With(slog.Group("inner", slog.String("x", "y"))).Info("msg")
	if got, want := trimmed(), "msg outer.inner.x=y"; got != want {
		t.Fatalf("group attr from WithAttrs = %q, want %q", got, want)
	}

	// An empty group name is a no-op.
	if base.WithGroup("") != base {
		t.Fatal("WithGroup(\"\") should return the receiver")
	}
	if base.WithAttrs(nil) != base {
		t.Fatal("WithAttrs(nil) should return the receiver")
	}
	if base.WithAttrs([]slog.Attr{}) != base {
		t.Fatal("WithAttrs(empty) should return the receiver")
	}
	logger.WithGroup("").Info("msg", "k", 1)
	if got, want := trimmed(), "msg k=1"; got != want {
		t.Fatalf("empty group = %q, want %q", got, want)
	}

	// The original handlers are unchanged by derived handlers.
	child := base.WithAttrs([]slog.Attr{slog.String("scope", "child")})
	child.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "child msg"))
	if got, want := trimmed(), "child msg scope=child"; got != want {
		t.Fatalf("child output = %q, want %q", got, want)
	}
	base.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "base msg"))
	if got, want := trimmed(), "base msg"; got != want {
		t.Fatalf("base output after child = %q, want %q", got, want)
	}
	grouped := base.WithGroup("g")
	grouped.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "grouped msg", slog.Int("n", 1)))
	if got, want := trimmed(), "grouped msg g.n=1"; got != want {
		t.Fatalf("grouped output = %q, want %q", got, want)
	}
	base.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "base msg", slog.Int("n", 1)))
	if got, want := trimmed(), "base msg n=1"; got != want {
		t.Fatalf("base output after group = %q, want %q", got, want)
	}

	// WithAttrs copies the caller's slice; later edits do not leak in.
	attrs := []slog.Attr{slog.String("a", "1")}
	snapshot := base.WithAttrs(attrs)
	attrs[0] = slog.String("a", "changed")
	snapshot.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "snap"))
	if got, want := trimmed(), "snap a=1"; got != want {
		t.Fatalf("snapshot output = %q, want %q", got, want)
	}

	// Derived handlers do not affect each other.
	siblingA := snapshot.WithAttrs([]slog.Attr{slog.String("b", "a")})
	siblingB := snapshot.WithAttrs([]slog.Attr{slog.String("b", "b")})
	siblingA.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "a"))
	if got, want := trimmed(), "a a=1 b=a"; got != want {
		t.Fatalf("sibling A output = %q, want %q", got, want)
	}
	siblingB.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "b"))
	if got, want := trimmed(), "b a=1 b=b"; got != want {
		t.Fatalf("sibling B output = %q, want %q", got, want)
	}
}

func TestSlogHandlerRepeatedTimes(t *testing.T) {
	t0 := time.Date(2024, 1, 2, 3, 4, 5, 0, time.Local)
	t1 := time.Date(2024, 1, 2, 3, 4, 5, 900000000, time.Local) // same displayed second
	t2 := time.Date(2024, 1, 2, 3, 4, 6, 0, time.Local)         // next second

	t.Run("omits_repeated_time_by_default", func(t *testing.T) {
		console, buffer := liveProgressTestConsole(consolepkg.WithWidth(120), consolepkg.WithColorSystem(nil))
		handler := slogpkg.NewSlogHandler(console, slogpkg.WithSlogShowSource(false), slogpkg.WithSlogHighlighter(nil), slogpkg.WithSlogKeywords())
		for _, at := range []time.Time{t0, t1, t2} {
			_ = handler.Handle(context.Background(), slog.NewRecord(at, slog.LevelInfo, "m", 0))
		}
		lines := strings.Split(strings.TrimRight(buffer.String(), " \n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("got %d lines, want 3: %q", len(lines), buffer.String())
		}
		if !strings.Contains(lines[0], "03:04:05") {
			t.Fatalf("first line = %q, want time", lines[0])
		}
		if strings.Contains(lines[1], "03:04:05") {
			t.Fatalf("second line = %q, repeated time should be blank", lines[1])
		}
		if !strings.Contains(lines[1], "INFO") {
			t.Fatalf("second line = %q, want level", lines[1])
		}
		if !strings.Contains(lines[2], "03:04:06") {
			t.Fatalf("third line = %q, want new time", lines[2])
		}
	})
	t.Run("keeps_repeated_time_when_disabled", func(t *testing.T) {
		console, buffer := liveProgressTestConsole(consolepkg.WithWidth(120), consolepkg.WithColorSystem(nil))
		handler := slogpkg.NewSlogHandler(console,
			slogpkg.WithSlogOmitRepeatedTimes(false),
			slogpkg.WithSlogShowSource(false),
			slogpkg.WithSlogHighlighter(nil),
			slogpkg.WithSlogKeywords(),
		)
		for _, at := range []time.Time{t0, t1, t2} {
			_ = handler.Handle(context.Background(), slog.NewRecord(at, slog.LevelInfo, "m", 0))
		}
		lines := strings.Split(strings.TrimRight(buffer.String(), " \n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("got %d lines, want 3: %q", len(lines), buffer.String())
		}
		if !strings.Contains(lines[1], "03:04:05") {
			t.Fatalf("second line = %q, want repeated time", lines[1])
		}
		if !strings.Contains(lines[2], "03:04:06") {
			t.Fatalf("third line = %q, want new time", lines[2])
		}
	})
}

func TestSlogHandlerWithLogger(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(160), consolepkg.WithColorSystem(nil))
	logger := slogpkg.NewSlogLogger(console,
		slogpkg.WithSlogShowTime(false),
		slogpkg.WithSlogShowLevel(false),
		slogpkg.WithSlogShowSource(false),
		slogpkg.WithSlogHighlighter(nil),
		slogpkg.WithSlogKeywords(),
	)
	if logger == nil {
		t.Fatal("NewSlogLogger returned nil")
	}
	logger.Info("hello", "count", 3)
	got := strings.TrimRight(buffer.String(), " \n")
	if want := "hello count=3"; got != want {
		t.Fatalf("logger output = %q, want %q", got, want)
	}
	buffer.Reset()
	// LogAttrs passes typed attributes and supports groups.
	logger.LogAttrs(context.Background(), slog.LevelWarn, "attrs", slog.Int("n", 1), slog.Group("g", slog.String("s", "v")))
	got = strings.TrimRight(buffer.String(), " \n")
	if want := "attrs n=1 g.s=v"; got != want {
		t.Fatalf("LogAttrs output = %q, want %q", got, want)
	}
}

func TestSlogHandlerConcurrent(t *testing.T) {
	console, buffer := liveProgressTestConsole(consolepkg.WithWidth(140), consolepkg.WithColorSystem(nil))
	handler := slogpkg.NewSlogHandler(console, slogPlainOptions...)
	logger := slog.New(handler)
	const workers, perWorker = 8, 25
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			derived := logger.With("worker", worker)
			for index := 0; index < perWorker; index++ {
				derived.Info("tick", "i", index)
			}
		}(worker)
	}
	wg.Wait()
	lines := strings.Split(strings.TrimRight(buffer.String(), " \n"), "\n")
	if len(lines) != workers*perWorker {
		t.Fatalf("got %d lines, want %d", len(lines), workers*perWorker)
	}
	for _, line := range lines {
		if !strings.Contains(line, "tick worker=") || !strings.Contains(line, " i=") {
			t.Fatalf("malformed line %q", line)
		}
	}
	for worker := 0; worker < workers; worker++ {
		marker := fmt.Sprintf("worker=%d ", worker)
		if count := strings.Count(buffer.String(), marker); count != perWorker {
			t.Fatalf("worker=%d appeared %d times, want %d", worker, count, perWorker)
		}
	}
}

func TestSlogHandlerPanicRecovery(t *testing.T) {
	console := consolepkg.NewConsole(consolepkg.WithFile(slogPanicWriter{}), consolepkg.WithWidth(80), consolepkg.WithColorSystem(nil))
	handler := slogpkg.NewSlogHandler(console, slogpkg.WithSlogShowTime(false), slogpkg.WithSlogShowSource(false))
	err := handler.Handle(context.Background(), slogTestRecord(slog.LevelInfo, "boom"))
	if err == nil || !strings.Contains(err.Error(), "rich: slog handler") {
		t.Fatalf("Handle error = %v, want recovered render error", err)
	}
}

func TestSlogHandlerNilConsole(t *testing.T) {
	handler := slogpkg.NewSlogHandler(nil)
	if handler == nil {
		t.Fatal("NewSlogHandler(nil) returned nil")
	}
	if !handler.Enabled(context.Background(), slog.LevelInfo) {
		t.Fatal("default handler should be enabled at INFO")
	}
	if handler.Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("default handler should not be enabled at DEBUG")
	}
}
