package console

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	"github.com/chhongzh/go-rich/table"
)

// LogRender renders log records in a grid of columns. It mirrors
// rich._log_render.LogRender.
//
//	show_time (bool, optional): Show a column for the time. Defaults to true.
//	show_level (bool, optional): Show a column for the level. Defaults to false.
//	show_path (bool, optional): Show a column for the caller path. Defaults to true.
//	time_format (string | func(time.Time) *Text, optional): Format for the time. Defaults to "[%x %X]".
//	omit_repeated_times (bool, optional): Omit repetition of the same time. Defaults to true.
//	level_width (int, optional): Width of the level column, or nil to fit contents. Defaults to 8.
type LogRender struct {
	// ShowTime shows a column for the time.
	ShowTime bool
	// ShowLevel shows a column for the level.
	ShowLevel bool
	// ShowPath shows a column for the caller path.
	ShowPath bool
	// TimeFormat is the time format: a strftime-style format string or a
	// func(time.Time) *Text (Python's time_format).
	TimeFormat any
	// OmitRepeatedTimes omits repetition of the same time.
	OmitRepeatedTimes bool
	// LevelWidth is the width of the level column, or nil to fit contents.
	LevelWidth *int

	mu       sync.Mutex
	lastTime *core.Text
}

// LogRenderOption configures a [LogRender] created with [NewLogRender].
type LogRenderOption func(*LogRender)

// WithLogRenderShowTime sets whether the time column is shown (Python's
// show_time argument, default true).
func WithLogRenderShowTime(show bool) LogRenderOption {
	return func(logRender *LogRender) { logRender.ShowTime = show }
}

// WithLogRenderShowLevel sets whether the level column is shown (Python's
// show_level argument, default false).
func WithLogRenderShowLevel(show bool) LogRenderOption {
	return func(logRender *LogRender) { logRender.ShowLevel = show }
}

// WithLogRenderShowPath sets whether the path column is shown (Python's
// show_path argument, default true).
func WithLogRenderShowPath(show bool) LogRenderOption {
	return func(logRender *LogRender) { logRender.ShowPath = show }
}

// WithLogRenderTimeFormat sets the time format: a strftime-style format
// string or a func(time.Time) *Text (Python's time_format argument).
func WithLogRenderTimeFormat(format any) LogRenderOption {
	return func(logRender *LogRender) { logRender.TimeFormat = format }
}

// WithLogRenderOmitRepeatedTimes sets whether repeated times are omitted
// (Python's omit_repeated_times argument, default true).
func WithLogRenderOmitRepeatedTimes(omit bool) LogRenderOption {
	return func(logRender *LogRender) { logRender.OmitRepeatedTimes = omit }
}

// WithLogRenderLevelWidth sets the width of the level column (Python's
// level_width argument, default 8). Pass nil to fit the contents.
func WithLogRenderLevelWidth(width *int) LogRenderOption {
	return func(logRender *LogRender) { logRender.LevelWidth = width }
}

// NewLogRender creates a LogRender with the Python defaults.
func NewLogRender(opts ...LogRenderOption) *LogRender {
	levelWidth := 8
	logRender := &LogRender{
		ShowTime:          true,
		ShowLevel:         false,
		ShowPath:          true,
		TimeFormat:        "[%x %X]",
		OmitRepeatedTimes: true,
		LevelWidth:        &levelWidth,
	}
	for _, option := range opts {
		if option != nil {
			option(logRender)
		}
	}
	return logRender
}

// LogRenderCallOption configures a single [LogRender.Render] call. It stands
// in for the keyword arguments of Python's LogRender.__call__.
type LogRenderCallOption func(*LogRenderCallOptions)

type LogRenderCallOptions struct {
	logTime    time.Time
	hasTime    bool
	timeFormat any
	hasFormat  bool
	level      geometry.RenderableType
	path       string
	lineNo     int
	linkPath   *string
}

// WithLogRenderCallTime sets the log time (Python's log_time argument).
func WithLogRenderCallTime(logTime time.Time) LogRenderCallOption {
	return func(options *LogRenderCallOptions) {
		options.logTime = logTime
		options.hasTime = true
	}
}

// WithLogRenderCallTimeFormat overrides the time format for this call
// (Python's time_format argument).
func WithLogRenderCallTimeFormat(format any) LogRenderCallOption {
	return func(options *LogRenderCallOptions) {
		options.timeFormat = format
		options.hasFormat = true
	}
}

// WithLogRenderCallLevel sets the level renderable (Python's level argument).
func WithLogRenderCallLevel(level geometry.RenderableType) LogRenderCallOption {
	return func(options *LogRenderCallOptions) { options.level = level }
}

// WithLogRenderCallPath sets the caller path (Python's path argument).
func WithLogRenderCallPath(path string) LogRenderCallOption {
	return func(options *LogRenderCallOptions) { options.path = path }
}

// WithLogRenderCallLineNo sets the caller line number (Python's line_no
// argument).
func WithLogRenderCallLineNo(lineNo int) LogRenderCallOption {
	return func(options *LogRenderCallOptions) { options.lineNo = lineNo }
}

// WithLogRenderCallLinkPath sets the path used for file links (Python's
// link_path argument).
func WithLogRenderCallLinkPath(linkPath string) LogRenderCallOption {
	return func(options *LogRenderCallOptions) {
		value := linkPath
		options.linkPath = &value
	}
}

// Render builds the table for a log record. It mirrors LogRender.__call__.
func (l *LogRender) Render(console *Console, renderables []geometry.RenderableType, opts ...LogRenderCallOption) *table.Table {
	options := LogRenderCallOptions{}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}

	output := table.NewTableGrid(table.WithTablePadding([2]int{0, 1}))
	output.Expand = true
	if l.ShowTime {
		output.AddColumn("", table.WithColumnStyle("log.time"))
	}
	if l.ShowLevel {
		if l.LevelWidth != nil {
			output.AddColumn("", table.WithColumnStyle("log.level"), table.WithColumnWidth(*l.LevelWidth))
		} else {
			output.AddColumn("", table.WithColumnStyle("log.level"))
		}
	}
	output.AddColumn("", table.WithColumnRatio(1), table.WithColumnStyle("log.message"), table.WithColumnOverflow(geometry.OverflowFold))
	if l.ShowPath && options.path != "" {
		output.AddColumn("", table.WithColumnStyle("log.path"))
	}

	row := make([]geometry.RenderableType, 0, 5)
	if l.ShowTime {
		logTime := options.logTime
		if !options.hasTime {
			logTime = console.GetDatetime()
		}
		timeFormat := l.TimeFormat
		if options.hasFormat {
			timeFormat = options.timeFormat
		}
		var display *core.Text
		switch format := timeFormat.(type) {
		case func(time.Time) *core.Text:
			display = format(logTime)
		case func(time.Time) core.Text:
			value := format(logTime)
			display = &value
		case string:
			display = core.NewText(ConsoleStrftime(logTime, format))
		default:
			display = core.NewText(ConsoleStrftime(logTime, "[%x %X]"))
		}
		if display == nil {
			display = core.NewText("")
		}
		l.mu.Lock()
		repeated := l.lastTime != nil && display.Equal(l.lastTime)
		if repeated && l.OmitRepeatedTimes {
			l.mu.Unlock()
			row = append(row, core.NewText(strings.Repeat(" ", display.Len())))
		} else {
			l.lastTime = display
			l.mu.Unlock()
			row = append(row, display)
		}
	}
	if l.ShowLevel {
		row = append(row, options.level)
	}

	row = append(row, core.NewRenderables(renderables...))
	if l.ShowPath && options.path != "" {
		pathText := core.NewText("")
		if options.linkPath != nil {
			pathText.Append(options.path, "link file://"+*options.linkPath)
		} else {
			pathText.Append(options.path)
		}
		if options.lineNo != 0 {
			pathText.Append(":")
			if options.linkPath != nil {
				pathText.Append(fmt.Sprintf("%d", options.lineNo), fmt.Sprintf("link file://%s#%d", *options.linkPath, options.lineNo))
			} else {
				pathText.Append(fmt.Sprintf("%d", options.lineNo))
			}
		}
		row = append(row, pathText)
	}

	output.AddRow(row...)
	return output
}

// Compile-time check that LogRender is usable as a function value.
var _ = (*LogRender).Render
