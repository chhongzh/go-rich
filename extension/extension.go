// Package extension provides the IPython extension hook, mirroring
// rich._extension.
package extension

import (
	"github.com/chhongzh/go-rich/console"
	"github.com/chhongzh/go-rich/pretty"
	"github.com/chhongzh/go-rich/traceback"
)

// LoadIPythonExtension is the Go counterpart of
// rich._extension.load_ipython_extension. It installs the pretty printer and
// the traceback hook on the default console.
func LoadIPythonExtension(ip any) {
	// The parameter is accepted for API compatibility with IPython; it is not
	// used by the Python implementation either.
	_ = ip
	pretty.Install(console.GetConsole())
	traceback.InstallTraceback()
}
