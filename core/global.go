package core

import "sync"

var (
	consoleProviderMu sync.RWMutex
	consoleProvider   func() Console
)

// SetConsoleProvider registers the function which returns the global console.
// It is called by the console package's init function.
func SetConsoleProvider(provider func() Console) {
	consoleProviderMu.Lock()
	consoleProvider = provider
	consoleProviderMu.Unlock()
}

// GetConsole returns the global console instance used by renderables when no
// console is supplied explicitly. It mirrors rich.get_console.
func GetConsole() Console {
	consoleProviderMu.RLock()
	provider := consoleProvider
	consoleProviderMu.RUnlock()
	if provider == nil {
		panic("rich: global console provider is not registered (import github.com/chhongzh/go-rich/console)")
	}
	return provider()
}
