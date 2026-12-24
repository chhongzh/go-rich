package console

import (
	"fmt"

	"github.com/chhongzh/go-rich/core"
)

// TryPrintException is the error-returning form of [Console.PrintException].
// It accepts the same arguments and renders the same traceback, but returns a
// *ConsoleError instead of panicking when no error or panic value is supplied
// or when an argument has an unsupported type.
func (c *Console) TryPrintException(args ...any) error {
	options := PrintExceptionOptions{
		width:      100,
		extraLines: 3,
		maxFrames:  100,
	}
	for _, arg := range args {
		switch value := arg.(type) {
		case nil:
		case error:
			options.err = value
		case PrintExceptionOption:
			if value != nil {
				value(&options)
			}
		default:
			return &core.ConsoleError{Message: fmt.Sprintf("rich: unsupported PrintException argument %T", arg)}
		}
	}
	if !options.hasPanic && options.err == nil {
		return &core.ConsoleError{Message: "Value for 'trace' required if not called in except: block"}
	}
	hooks := core.GetTracebackHooks()
	if hooks.PrintException == nil {
		return &core.ConsoleError{Message: "rich: traceback support is not registered (import github.com/chhongzh/go-rich/traceback)"}
	}
	return hooks.PrintException(c, core.PrintExceptionOptions{
		Err:        options.err,
		HasPanic:   options.hasPanic,
		PanicValue: options.panicValue,
		Stack:      options.stack,
		HasStack:   options.hasStack,
		Width:      options.width,
		ExtraLines: options.extraLines,
		Theme:      options.theme,
		WordWrap:   options.wordWrap,
		ShowLocals: options.showLocals,
		Suppress:   options.suppress,
		MaxFrames:  options.maxFrames,
	})
}
