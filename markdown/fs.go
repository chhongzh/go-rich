package markdown

import (
	"bytes"
	"fmt"
	"io/fs"
	"unicode/utf8"
)

// utf8BOM is the UTF-8 byte order mark stripped by readFSText.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// MarkdownFromFS reads path from fsys and returns a Markdown renderable for
// its contents. The file must be valid UTF-8; a leading UTF-8 byte order mark
// is removed. Markdown options are passed to [NewMarkdown].
func MarkdownFromFS(fsys fs.FS, path string, opts ...MarkdownOption) (*Markdown, error) { //nolint:revive // exported name mirrors rich.markdown.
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
		return "", fmt.Errorf("rich: read %q: %w", path, err)
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	if !utf8.Valid(data) {
		return "", fmt.Errorf("rich: read %q: invalid UTF-8", path)
	}
	return string(data), nil
}
