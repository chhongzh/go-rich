package rich

import (
	"bytes"
	"fmt"
	"io/fs"
	"unicode/utf8"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/markdown"
	"github.com/chhongzh/go-rich/syntax"
)

// utf8BOM is the UTF-8 byte order mark stripped by readFSText.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// SyntaxFromFS reads path from fsys and returns a Syntax renderable for its
// contents. When no lexer is given with [WithSyntaxLexer], it is detected from
// path and content as in [SyntaxFromPath]. Line endings are normalized to
// "\n"; [WithSyntaxEncoding] selects the source encoding (UTF-8 by default).
func SyntaxFromFS(fsys fs.FS, path string, opts ...syntax.SyntaxOption) (*syntax.Syntax, error) {
	if fsys == nil {
		return nil, fmt.Errorf("rich: SyntaxFromFS(%q): nil fs.FS", path)
	}
	options := syntax.DefaultSyntaxOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("rich: SyntaxFromFS(%q): %w", path, err)
	}
	return syntax.SyntaxFromBytes(path, data, options)
}

// TextFromFS reads path from fsys and returns its contents as a Text
// renderable. The file must be valid UTF-8; a leading UTF-8 byte order mark is
// removed. Text options are passed to [NewText].
func TextFromFS(fsys fs.FS, path string, opts ...core.TextOption) (*core.Text, error) {
	text, err := readFSText(fsys, path)
	if err != nil {
		return nil, err
	}
	return core.NewText(text, opts...), nil
}

// MarkdownFromFS reads path from fsys and returns a Markdown renderable for
// its contents. The file must be valid UTF-8; a leading UTF-8 byte order mark
// is removed. Markdown options are passed to [NewMarkdown].
func MarkdownFromFS(fsys fs.FS, path string, opts ...markdown.MarkdownOption) (*markdown.Markdown, error) {
	text, err := readFSText(fsys, path)
	if err != nil {
		return nil, err
	}
	return markdown.NewMarkdown(text, opts...), nil
}

// readFSText reads a UTF-8 text file from fsys, stripping a byte order mark.
func readFSText(fsys fs.FS, path string) (string, error) {
	if fsys == nil {
		return "", fmt.Errorf("rich: read %q: nil fs.FS", path)
	}
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return "", fmt.Errorf("rich: read %q: %w", path, err)
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	if !utf8.Valid(data) {
		return "", fmt.Errorf("rich: read %q: invalid UTF-8", path)
	}
	return string(data), nil
}
