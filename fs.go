package rich

// io/fs integration.
//
// The FromFS helpers load content from any [fs.FS], such as [os.DirFS], an
// embed.FS or a testing/fstest.MapFS, and pass it to the ordinary rich
// constructors:
//
//	assets := embed.FS{...}
//	code, err := rich.SyntaxFromFS(assets, "main.go")
//	readme, err := rich.MarkdownFromFS(assets, "README.md")
//	license, err := rich.TextFromFS(assets, "LICENSE")
//
// They are Go-native conveniences with no Python counterpart.

import (
	"bytes"
	"fmt"
	"io/fs"
	"unicode/utf8"
)

// utf8BOM is the UTF-8 byte order mark stripped by readFSText.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// SyntaxFromFS reads path from fsys and returns a Syntax renderable for its
// contents. When no lexer is given with [WithSyntaxLexer], it is detected from
// path and content as in [SyntaxFromPath]. Line endings are normalized to
// "\n"; [WithSyntaxEncoding] selects the source encoding (UTF-8 by default).
func SyntaxFromFS(fsys fs.FS, path string, opts ...SyntaxOption) (*Syntax, error) {
	if fsys == nil {
		return nil, fmt.Errorf("rich: SyntaxFromFS(%q): nil fs.FS", path)
	}
	options := defaultSyntaxOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, err
	}
	return syntaxFromBytes(path, data, options)
}

// TextFromFS reads path from fsys and returns its contents as a Text
// renderable. The file must be valid UTF-8; a leading UTF-8 byte order mark is
// removed. Text options are passed to [NewText].
func TextFromFS(fsys fs.FS, path string, opts ...TextOption) (*Text, error) {
	text, err := readFSText(fsys, path)
	if err != nil {
		return nil, err
	}
	return NewText(text, opts...), nil
}

// MarkdownFromFS reads path from fsys and returns a Markdown renderable for
// its contents. The file must be valid UTF-8; a leading UTF-8 byte order mark
// is removed. Markdown options are passed to [NewMarkdown].
func MarkdownFromFS(fsys fs.FS, path string, opts ...MarkdownOption) (*Markdown, error) {
	text, err := readFSText(fsys, path)
	if err != nil {
		return nil, err
	}
	return NewMarkdown(text, opts...), nil
}

// readFSText reads a UTF-8 text file from fsys, stripping a byte order mark.
func readFSText(fsys fs.FS, path string) (string, error) {
	if fsys == nil {
		return "", fmt.Errorf("rich: read %q: nil fs.FS", path)
	}
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return "", err
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	if !utf8.Valid(data) {
		return "", fmt.Errorf("rich: read %q: invalid UTF-8", path)
	}
	return string(data), nil
}
