package rich

// log/slog integration.
//
// SlogHandler renders log/slog records through a rich Console. The time,
// level, message (optionally markup, highlighter and keyword highlighted),
// structured attributes and caller source location are laid out by [LogRender]
// and styled with the console theme. Attributes are rendered as "key=value"
// pairs after the message, with groups flattened to dotted keys and values
// styled by kind.
//
// This replaces the Python logging.RichHandler port: Python's logging module
// (Logger, Handler, LogRecord, Formatters and numeric level numbers) has no
// Go counterpart. Use log/slog directly:
//
//	logger := rich.NewSlogLogger(rich.NewConsole(),
//		rich.WithSlogLevel(slog.LevelDebug),
//		rich.WithSlogTimeFormat(time.TimeOnly),
//	)
//	logger.Info("request", "method", "GET", "path", "/index.html", "status", 200)
//
// The handler is immutable and safe for concurrent use: WithAttrs and
// WithGroup return new handlers sharing the console, and a Console is itself
// safe for concurrent printing.

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// SlogLevelCritical is the log/slog level rendered as CRITICAL with the
// "logging.level.critical" style. log/slog's standard levels are DEBUG (-4),
// INFO (0), WARN (4) and ERROR (8); SlogLevelCritical is four levels above
// ERROR, matching the relative position of Python logging's CRITICAL level.
const SlogLevelCritical slog.Level = slog.LevelError + 4

// slogLevelWidth is the width the level column is padded to, so messages line
// up across levels.
const slogLevelWidth = 8

// slogDefaultKeywords are the words highlighted in log messages by default,
// matching the keywords of rich's Python logging handler.
var slogDefaultKeywords = []string{
	"GET",
	"POST",
	"HEAD",
	"PUT",
	"DELETE",
	"OPTIONS",
	"TRACE",
	"PATCH",
}

// SlogHandlerOption configures a [SlogHandler] created with [NewSlogHandler].
type SlogHandlerOption func(*slogHandlerOptions)

type slogHandlerOptions struct {
	level             slog.Leveler
	showTime          bool
	showLevel         bool
	showSource        bool
	timeFormat        string
	omitRepeatedTimes bool
	markup            bool
	highlighter       Highlighter
	highlighterSet    bool
	keywords          []string
}

// WithSlogLevel sets the minimum level the handler accepts. It accepts any
// [slog.Leveler]: a constant such as slog.LevelWarn or a *slog.LevelVar that
// can be adjusted at runtime. The default is slog.LevelInfo. A nil leveler
// restores the default.
func WithSlogLevel(level slog.Leveler) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.level = level }
}

// WithSlogShowTime shows or hides the time column (default true).
func WithSlogShowTime(show bool) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.showTime = show }
}

// WithSlogShowLevel shows or hides the level column (default true).
func WithSlogShowLevel(show bool) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.showLevel = show }
}

// WithSlogShowSource shows or hides the caller source path and line number
// (default true). The source is taken from the record's program counter, which
// log/slog fills in for every record.
func WithSlogShowSource(show bool) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.showSource = show }
}

// WithSlogTimeFormat sets the layout used to format record times, in the
// format of [time.Time.Format] (for example time.TimeOnly or
// "2006-01-02 15:04:05.000"). The default is time.TimeOnly ("15:04:05").
func WithSlogTimeFormat(layout string) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.timeFormat = layout }
}

// WithSlogOmitRepeatedTimes omits the time column for a record when it is
// identical to the previously rendered time, leaving blank space instead
// (default true). Disable it to print the time on every line.
func WithSlogOmitRepeatedTimes(omit bool) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.omitRepeatedTimes = omit }
}

// WithSlogMarkup parses record messages as console markup (default false).
// Messages that fail to parse are rendered as plain text.
func WithSlogMarkup(markup bool) SlogHandlerOption {
	return func(options *slogHandlerOptions) { options.markup = markup }
}

// WithSlogHighlighter sets the highlighter applied to record messages. The
// default is [NewReprHighlighter]. Passing nil disables highlighting.
func WithSlogHighlighter(highlighter Highlighter) SlogHandlerOption {
	return func(options *slogHandlerOptions) {
		options.highlighter = highlighter
		options.highlighterSet = true
	}
}

// WithSlogKeywords sets the words highlighted in record messages with the
// "logging.keyword" style. Calling WithSlogKeywords with no arguments disables
// keyword highlighting; when the option is not used, HTTP method names are
// highlighted.
func WithSlogKeywords(keywords ...string) SlogHandlerOption {
	return func(options *slogHandlerOptions) {
		options.keywords = append([]string{}, keywords...)
	}
}

// slogBoundAttr is an attribute bound with [SlogHandler.WithAttrs] together
// with the group prefix that was active when it was added.
type slogBoundAttr struct {
	prefix string
	attr   slog.Attr
}

// SlogHandler is a [log/slog.Handler] that renders records with a rich
// [Console]. Construct one with [NewSlogHandler] and pass it to [slog.New]:
//
//	logger := slog.New(rich.NewSlogHandler(console, rich.WithSlogLevel(slog.LevelDebug)))
//
// A SlogHandler is immutable: WithAttrs and WithGroup clone it, so derived
// loggers can be used concurrently with the logger they came from.
type SlogHandler struct {
	console     *Console
	level       slog.Leveler
	showSource  bool
	timeFormat  string
	markup      bool
	highlighter Highlighter
	keywords    []string
	logRender   *LogRender

	attrs []slogBoundAttr
	group string
}

var _ slog.Handler = (*SlogHandler)(nil)

// NewSlogHandler creates a SlogHandler that renders records through console.
// When console is nil the default console ([GetConsole]) is used.
func NewSlogHandler(console *Console, opts ...SlogHandlerOption) *SlogHandler {
	options := slogHandlerOptions{
		level:             slog.LevelInfo,
		showTime:          true,
		showLevel:         true,
		showSource:        true,
		timeFormat:        time.TimeOnly,
		omitRepeatedTimes: true,
	}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	level := options.level
	if level == nil {
		level = slog.LevelInfo
	}
	if console == nil {
		console = GetConsole()
	}
	highlighter := Highlighter(NewReprHighlighter())
	if options.highlighterSet {
		highlighter = options.highlighter
	}
	keywords := slogDefaultKeywords
	if options.keywords != nil {
		keywords = append([]string(nil), options.keywords...)
	}
	timeFormat := options.timeFormat
	if timeFormat == "" {
		timeFormat = time.TimeOnly
	}
	handler := &SlogHandler{
		console:     console,
		level:       level,
		showSource:  options.showSource,
		timeFormat:  timeFormat,
		markup:      options.markup,
		highlighter: highlighter,
		keywords:    keywords,
	}
	handler.logRender = NewLogRender(
		WithLogRenderShowTime(options.showTime),
		WithLogRenderShowLevel(options.showLevel),
		WithLogRenderShowPath(options.showSource),
		WithLogRenderTimeFormat(func(at time.Time) *Text {
			return NewText(at.Format(timeFormat))
		}),
		WithLogRenderOmitRepeatedTimes(options.omitRepeatedTimes),
		WithLogRenderLevelWidth(nil),
	)
	return handler
}

// NewSlogLogger returns a [*slog.Logger] that writes to a new [SlogHandler]
// for console.
func NewSlogLogger(console *Console, opts ...SlogHandlerOption) *slog.Logger {
	return slog.New(NewSlogHandler(console, opts...))
}

// Enabled reports whether the handler renders records at the given level.
func (h *SlogHandler) Enabled(_ context.Context, level slog.Level) bool {
	if h == nil {
		return false
	}
	if h.level == nil {
		return level >= slog.LevelInfo
	}
	return level >= h.level.Level()
}

// Handle renders the record and prints it to the handler's console.
func (h *SlogHandler) Handle(ctx context.Context, record slog.Record) (err error) {
	if h == nil || !h.Enabled(ctx, record.Level) {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("rich: slog handler: %v", recovered)
		}
	}()

	message := h.renderMessage(record.Message)
	for _, bound := range h.attrs {
		appendSlogAttr(message, bound.prefix, bound.attr)
	}
	record.Attrs(func(attr slog.Attr) bool {
		appendSlogAttr(message, h.group, attr)
		return true
	})

	callOptions := make([]LogRenderCallOption, 0, 4)
	if !record.Time.IsZero() {
		callOptions = append(callOptions, WithLogRenderCallTime(record.Time))
	}
	callOptions = append(callOptions, WithLogRenderCallLevel(
		TextStyled(slogLevelLabel(record.Level), slogLevelStyleName(record.Level)),
	))
	if h.showSource && record.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		if frame.File != "" {
			callOptions = append(callOptions,
				WithLogRenderCallPath(filepath.Base(frame.File)),
				WithLogRenderCallLineNo(frame.Line),
			)
		}
	}
	row := h.logRender.Render(h.console, []RenderableType{message}, callOptions...)
	h.console.Print(row)
	return nil
}

// WithAttrs returns a new handler that renders attrs on every record. The
// receiver is left unchanged.
func (h *SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if h == nil {
		return nil
	}
	if len(attrs) == 0 {
		return h
	}
	clone := *h
	clone.attrs = make([]slogBoundAttr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(clone.attrs, h.attrs)
	for _, attr := range attrs {
		clone.attrs = append(clone.attrs, slogBoundAttr{prefix: h.group, attr: attr})
	}
	return &clone
}

// WithGroup returns a new handler that qualifies subsequent attribute keys
// with name. An empty name returns the receiver unchanged.
func (h *SlogHandler) WithGroup(name string) slog.Handler {
	if h == nil {
		return nil
	}
	if name == "" {
		return h
	}
	clone := *h
	if clone.group == "" {
		clone.group = name
	} else {
		clone.group += "." + name
	}
	return &clone
}

// renderMessage turns a record message into a styled Text, applying markup,
// the highlighter and keyword highlighting.
func (h *SlogHandler) renderMessage(message string) *Text {
	var text *Text
	if h.markup {
		if parsed, err := TextFromMarkup(message); err == nil {
			text = parsed
		}
	}
	if text == nil {
		text = NewText(message)
	}
	if h.highlighter != nil {
		if highlighted, err := Highlight(h.highlighter, text); err == nil {
			text = highlighted
		}
	}
	if len(h.keywords) > 0 {
		text.HighlightWords(h.keywords, "logging.keyword")
	}
	return text
}

// slogLevelLabel returns the display label of a level, padded to the level
// column width.
func slogLevelLabel(level slog.Level) string {
	name := level.String()
	if level == SlogLevelCritical {
		name = "CRITICAL"
	}
	if length := utf8.RuneCountInString(name); length < slogLevelWidth {
		name += strings.Repeat(" ", slogLevelWidth-length)
	}
	return name
}

// slogLevelStyleName returns the default style name for a level.
func slogLevelStyleName(level slog.Level) string {
	switch {
	case level >= SlogLevelCritical:
		return "logging.level.critical"
	case level >= slog.LevelError:
		return "logging.level.error"
	case level >= slog.LevelWarn:
		return "logging.level.warning"
	case level >= slog.LevelInfo:
		return "logging.level.info"
	default:
		return "logging.level.debug"
	}
}

// appendSlogAttr appends one attribute to text as a styled "key=value" pair.
// Group values are flattened with dotted keys; attributes with an empty key
// are ignored unless they are groups, whose members are inlined.
func appendSlogAttr(text *Text, prefix string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()
	key := attr.Key
	if key == "" {
		if attr.Value.Kind() == slog.KindGroup {
			for _, member := range attr.Value.Group() {
				appendSlogAttr(text, prefix, member)
			}
		}
		return
	}
	if prefix != "" {
		key = prefix + "." + key
	}
	if attr.Value.Kind() == slog.KindGroup {
		for _, member := range attr.Value.Group() {
			appendSlogAttr(text, key, member)
		}
		return
	}
	if text.Len() > 0 {
		text.Append(" ")
	}
	text.Append(key, "repr.attrib_name")
	text.Append("=", "repr.attrib_equal")
	text.Append(slogValueText(attr.Value), slogValueStyle(attr.Value))
}

// slogValueText formats a resolved attribute value for display.
func slogValueText(value slog.Value) string {
	switch value.Kind() {
	case slog.KindString:
		text := value.String()
		if slogNeedsQuoting(text) {
			return strconv.Quote(text)
		}
		return text
	case slog.KindInt64:
		return strconv.FormatInt(value.Int64(), 10)
	case slog.KindUint64:
		return strconv.FormatUint(value.Uint64(), 10)
	case slog.KindFloat64:
		return strconv.FormatFloat(value.Float64(), 'g', -1, 64)
	case slog.KindBool:
		return strconv.FormatBool(value.Bool())
	case slog.KindDuration:
		return value.Duration().String()
	case slog.KindTime:
		return value.Time().Format(time.RFC3339Nano)
	default:
		return value.String()
	}
}

// slogNeedsQuoting reports whether a string attribute value must be quoted to
// stay unambiguous in "key=value" output, following the rules of slog's text
// handler.
func slogNeedsQuoting(text string) bool {
	if text == "" {
		return true
	}
	for _, r := range text {
		if r <= ' ' || r == '"' || r == '=' || r == utf8.RuneError || !unicode.IsPrint(r) {
			return true
		}
	}
	return false
}

// slogValueStyle returns the theme style used to render an attribute value,
// or nil for no styling.
func slogValueStyle(value slog.Value) StyleType {
	switch value.Kind() {
	case slog.KindString:
		return "repr.str"
	case slog.KindInt64, slog.KindUint64, slog.KindFloat64, slog.KindDuration:
		return "repr.number"
	case slog.KindBool:
		if value.Bool() {
			return "repr.bool_true"
		}
		return "repr.bool_false"
	case slog.KindTime:
		return "log.time"
	case slog.KindAny:
		switch value.Any().(type) {
		case nil:
			return "repr.none"
		case error:
			return "repr.error"
		case fmt.Stringer:
			return "repr.str"
		}
	}
	return nil
}
