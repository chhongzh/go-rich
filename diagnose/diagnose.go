package diagnose

import (
	"fmt"
	"os"
	"runtime"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/inspect"
	"github.com/chhongzh/go-rich/panel"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/winconsole"
)

// diagnoseEnvNames are the environment variables reported by rich.diagnose.
var diagnoseEnvNames = []string{
	"CLICOLOR",
	"COLORTERM",
	"COLUMNS",
	"JPY_PARENT_PID",
	"JUPYTER_COLUMNS",
	"JUPYTER_LINES",
	"LINES",
	"NO_COLOR",
	"TERM_PROGRAM",
	"TERM",
	"TTY_COMPATIBLE",
	"TTY_INTERACTIVE",
	"VSCODE_VERBOSE_LOGGING",
}

// Diagnose prints a report to the console with debugging information: an
// inspection of the console and of the Windows console features, a panel of
// environment variables and the platform name. It mirrors rich.diagnose.report.
//
// The console is optional; when omitted the global console is used.
func Diagnose(consoles ...core.Console) {
	console := core.GetConsole()
	if len(consoles) > 0 && consoles[0] != nil {
		console = consoles[0]
	}

	inspect.Inspect(console, inspect.WithInspectConsole(console))
	features := winconsole.GetWindowsConsoleFeatures()
	inspect.Inspect(features, inspect.WithInspectConsole(console))

	env := make(map[string]any, len(diagnoseEnvNames))
	for _, name := range diagnoseEnvNames {
		if value, ok := os.LookupEnv(name); ok {
			env[name] = value
		} else {
			env[name] = nil
		}
	}
	envPanel := panel.NewPanelFit(
		pretty.NewPretty(env),
		panel.WithPanelTitle("[b]Environment Variables"),
		panel.WithPanelBorderStyle("none"),
		panel.WithPanelPadding([2]int{0, 1}),
	)
	console.Print(envPanel)
	console.Print(fmt.Sprintf("platform=%q", DiagnosePlatformSystem()))
}

// Report is an alias for [Diagnose], matching the name of the Python function
// rich.diagnose.report.
func Report(consoles ...core.Console) {
	Diagnose(consoles...)
}

// DiagnosePlatformSystem returns the platform name in the format of Python's
// platform.system().
func DiagnosePlatformSystem() string { //nolint:revive // exported name is part of the established public API
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "darwin":
		return "Darwin"
	case "freebsd":
		return "FreeBSD"
	case "openbsd":
		return "OpenBSD"
	case "netbsd":
		return "NetBSD"
	case "android":
		return "Android"
	case "ios":
		return "iOS"
	case "js":
		return "Emscripten"
	case "plan9":
		return "Plan 9"
	}
	return runtime.GOOS
}
