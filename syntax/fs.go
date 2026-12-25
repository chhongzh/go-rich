package syntax

import (
	"fmt"
	"io/fs"
)

// SyntaxFromFS reads path from fsys and returns a Syntax renderable for its
// contents. When no lexer is given with [WithSyntaxLexer], it is detected from
// path and content as in [SyntaxFromPath]. Line endings are normalized to
// "\n"; [WithSyntaxEncoding] selects the source encoding (UTF-8 by default).
func SyntaxFromFS(fsys fs.FS, path string, opts ...SyntaxOption) (*Syntax, error) { //nolint:revive // exported name mirrors rich.syntax.
	if fsys == nil {
		return nil, fmt.Errorf("rich: SyntaxFromFS(%q): nil fs.FS", path)
	}
	options := DefaultSyntaxOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("rich: SyntaxFromFS(%q): %w", path, err)
	}
	return SyntaxFromBytes(path, data, options)
}
