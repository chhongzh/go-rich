package console

import (
	"sync"
)

// globalConsole is the global console used by [Print] and friends. It is
// lazily created by [GetConsole] and protected by globalConsoleMu.
var (
	GlobalConsoleMu sync.Mutex
	GlobalConsole   *Console
)

// GetConsole returns the global Console instance used by the package-level
// functions when no console is supplied explicitly. It mirrors
// rich.get_console and is safe for concurrent use.
func GetConsole() *Console {
	GlobalConsoleMu.Lock()
	defer GlobalConsoleMu.Unlock()
	if GlobalConsole == nil {
		GlobalConsole = NewConsole()
	}
	return GlobalConsole
}

// Reconfigure replaces the configuration of the global console with a new
// Console created from the given options. It mirrors rich.reconfigure, which
// creates a replacement Console and copies its state on to the existing
// global instance so that references previously obtained from [GetConsole]
// observe the new configuration.
func Reconfigure(opts ...ConsoleOption) {
	replacement := NewConsole(opts...)
	GlobalConsoleMu.Lock()
	defer GlobalConsoleMu.Unlock()
	if GlobalConsole == nil {
		GlobalConsole = replacement
		return
	}
	GlobalConsole.reconfigureFrom(replacement)
}

// reconfigureFrom copies the state of other on to c, preserving only c's
// synchronization primitives. It is the Go equivalent of Python's
// `_console.__dict__ = new_console.__dict__`.
func (c *Console) reconfigureFrom(other *Console) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.File = other.File
	c.Stderr = other.Stderr
	c.Quiet = other.Quiet
	c.TabSize = other.TabSize
	c.SoftWrap = other.SoftWrap
	c.Record = other.Record
	c.Style = other.Style
	c.NoColor = other.NoColor
	c.Markup = other.Markup
	c.Emoji = other.Emoji
	c.EmojiVariant = other.EmojiVariant
	c.Highlight = other.Highlight
	c.Highlighter = other.Highlighter
	c.SafeBox = other.SafeBox
	c.LogTime = other.LogTime
	c.LogPath = other.LogPath
	c.LogTimeFormat = other.LogTimeFormat
	c.GetDatetime = other.GetDatetime
	c.GetTime = other.GetTime

	c.width = other.width
	c.height = other.height
	c.widthSet = other.widthSet
	c.heightSet = other.heightSet
	c.forceTerminal = other.forceTerminal
	c.legacyWindows = other.legacyWindows
	c.legacyWindowsSet = other.legacyWindowsSet
	c.colorSystem = other.colorSystem
	c.colorSystemSet = other.colorSystemSet
	c.noColorSet = other.noColorSet
	c.environ = other.environ
	c.forceInteractive = other.forceInteractive
	c.isJupyter = other.isJupyter

	// Runtime state (Python copies these through __dict__ as well).
	c.buffer = other.buffer
	c.bufferIndex = other.bufferIndex
	c.recordBuffer = other.recordBuffer
	c.altScreen = other.altScreen
	c.logRender = other.logRender
	c.renderHooks = other.renderHooks
	c.liveStack = other.liveStack

	c.themeMu.Lock()
	c.theme = other.theme
	c.themeStack = other.themeStack
	c.themeMu.Unlock()
}
