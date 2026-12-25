package richtest

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/chhongzh/go-rich/core"
	"github.com/chhongzh/go-rich/geometry"
	markdownpkg "github.com/chhongzh/go-rich/markdown"
	syntaxpkg "github.com/chhongzh/go-rich/syntax"
)

//go:embed testdata/main_card_plain.txt
var fsTestAssets embed.FS

func TestSyntaxFromFS(t *testing.T) {
	fsys := fstest.MapFS{
		"app.py":      {Data: []byte("x = 1\r\ny = 2\r\n")},
		"dir/main.go": {Data: []byte("package main\n\nfunc main() {}\n")},
		"latin1.py":   {Data: []byte("# caf\xe9\nx = 1\n")},
	}
	t.Run("detects_lexer_and_normalizes_newlines", func(t *testing.T) {
		syntax, err := syntaxpkg.SyntaxFromFS(fsys, "app.py")
		if err != nil {
			t.Fatalf("SyntaxFromFS(app.py) error: %v", err)
		}
		if got, want := syntax.Code, "x = 1\ny = 2\n"; got != want {
			t.Fatalf("Code = %q, want %q", got, want)
		}
		lexer := syntax.Lexer()
		if lexer == nil || lexer.LexerName() != "Python" {
			t.Fatalf("Lexer() = %v, want Python", lexer)
		}
	})
	t.Run("nested_path", func(t *testing.T) {
		syntax, err := syntaxpkg.SyntaxFromFS(fsys, "dir/main.go")
		if err != nil {
			t.Fatalf("SyntaxFromFS(dir/main.go) error: %v", err)
		}
		if !strings.Contains(syntax.Code, "func main()") {
			t.Fatalf("Code = %q, want Go source", syntax.Code)
		}
		if lexer := syntax.Lexer(); lexer == nil || lexer.LexerName() != "Go" {
			t.Fatalf("Lexer() = %v, want Go", lexer)
		}
	})
	t.Run("encoding_option", func(t *testing.T) {
		if _, err := syntaxpkg.SyntaxFromFS(fsys, "latin1.py"); err == nil {
			t.Fatal("SyntaxFromFS(latin1.py) without encoding should fail on invalid UTF-8")
		}
		syntax, err := syntaxpkg.SyntaxFromFS(fsys, "latin1.py", syntaxpkg.WithSyntaxEncoding("latin-1"), syntaxpkg.WithSyntaxLineNumbers(true))
		if err != nil {
			t.Fatalf("SyntaxFromFS(latin1.py, latin-1) error: %v", err)
		}
		if !strings.Contains(syntax.Code, "café") {
			t.Fatalf("Code = %q, want decoded latin-1", syntax.Code)
		}
		if !syntax.LineNumbers {
			t.Fatal("WithSyntaxLineNumbers option was not applied")
		}
	})
	t.Run("explicit_lexer", func(t *testing.T) {
		syntax, err := syntaxpkg.SyntaxFromFS(fsys, "app.py", syntaxpkg.WithSyntaxLexer("text"))
		if err != nil {
			t.Fatalf("SyntaxFromFS(app.py, text) error: %v", err)
		}
		if lexer := syntax.Lexer(); lexer == nil || lexer.LexerName() == "Python" {
			t.Fatalf("Lexer() = %v, want explicit text lexer", lexer)
		}
	})
	t.Run("missing_file", func(t *testing.T) {
		if _, err := syntaxpkg.SyntaxFromFS(fsys, "missing.py"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("SyntaxFromFS(missing.py) error = %v, want fs.ErrNotExist", err)
		}
	})
	t.Run("nil_fs", func(t *testing.T) {
		if _, err := syntaxpkg.SyntaxFromFS(nil, "app.py"); err == nil {
			t.Fatal("SyntaxFromFS(nil) should return an error")
		}
	})
}

func TestTextFromFS(t *testing.T) {
	fsys := fstest.MapFS{
		"notes.txt":  {Data: []byte("\xEF\xBB\xBFhello\nworld")},
		"empty.txt":  {Data: []byte{}},
		"bad.txt":    {Data: []byte{0x63, 0x61, 0x66, 0xE9}},
		"sub/x.json": {Data: []byte("{\"a\": 1}\n")},
	}
	t.Run("strips_bom", func(t *testing.T) {
		text, err := core.TextFromFS(fsys, "notes.txt")
		if err != nil {
			t.Fatalf("TextFromFS(notes.txt) error: %v", err)
		}
		if got, want := text.Plain(), "hello\nworld"; got != want {
			t.Fatalf("Plain() = %q, want %q", got, want)
		}
	})
	t.Run("options_applied", func(t *testing.T) {
		text, err := core.TextFromFS(fsys, "sub/x.json", core.WithTextJustify(geometry.JustifyCenter), core.WithTextStyle("bold"))
		if err != nil {
			t.Fatalf("TextFromFS(sub/x.json) error: %v", err)
		}
		if justify := text.Justify(); justify == nil || *justify != geometry.JustifyCenter {
			t.Fatalf("Justify() = %v, want JustifyCenter", justify)
		}
		if got, want := text.Plain(), "{\"a\": 1}\n"; got != want {
			t.Fatalf("Plain() = %q, want %q", got, want)
		}
	})
	t.Run("empty_file", func(t *testing.T) {
		text, err := core.TextFromFS(fsys, "empty.txt")
		if err != nil {
			t.Fatalf("TextFromFS(empty.txt) error: %v", err)
		}
		if text.Len() != 0 {
			t.Fatalf("Len() = %d, want 0", text.Len())
		}
	})
	t.Run("invalid_utf8", func(t *testing.T) {
		if _, err := core.TextFromFS(fsys, "bad.txt"); err == nil || !strings.Contains(err.Error(), "UTF-8") {
			t.Fatalf("TextFromFS(bad.txt) error = %v, want invalid UTF-8 error", err)
		}
	})
	t.Run("missing_file", func(t *testing.T) {
		if _, err := core.TextFromFS(fsys, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("TextFromFS(missing.txt) error = %v, want fs.ErrNotExist", err)
		}
	})
	t.Run("nil_fs", func(t *testing.T) {
		if _, err := core.TextFromFS(nil, "notes.txt"); err == nil {
			t.Fatal("TextFromFS(nil) should return an error")
		}
	})
}

func TestMarkdownFromFS(t *testing.T) {
	fsys := fstest.MapFS{
		"README.md": {Data: []byte("\xEF\xBB\xBF# Title\n\n- item\n")},
		"bad.md":    {Data: []byte{0xFF, 0xFE}},
	}
	t.Run("reads_markdown", func(t *testing.T) {
		markdown, err := markdownpkg.MarkdownFromFS(fsys, "README.md")
		if err != nil {
			t.Fatalf("MarkdownFromFS(README.md) error: %v", err)
		}
		if got, want := markdown.Markup, "# Title\n\n- item\n"; got != want {
			t.Fatalf("Markup = %q, want %q", got, want)
		}
		if len(markdown.Parsed) == 0 {
			t.Fatal("Parsed is empty, want markdown tokens")
		}
		if !markdown.Hyperlinks {
			t.Fatal("Hyperlinks should default to true")
		}
	})
	t.Run("options_applied", func(t *testing.T) {
		markdown, err := markdownpkg.MarkdownFromFS(fsys, "README.md",
			markdownpkg.WithMarkdownHyperlinks(false),
			markdownpkg.WithMarkdownCodeTheme("dracula"),
		)
		if err != nil {
			t.Fatalf("MarkdownFromFS(README.md) error: %v", err)
		}
		if markdown.Hyperlinks {
			t.Fatal("WithMarkdownHyperlinks(false) was not applied")
		}
		if markdown.CodeTheme != "dracula" {
			t.Fatalf("CodeTheme = %q, want dracula", markdown.CodeTheme)
		}
	})
	t.Run("invalid_utf8", func(t *testing.T) {
		if _, err := markdownpkg.MarkdownFromFS(fsys, "bad.md"); err == nil {
			t.Fatal("MarkdownFromFS(bad.md) should reject invalid UTF-8")
		}
	})
	t.Run("missing_file", func(t *testing.T) {
		if _, err := markdownpkg.MarkdownFromFS(fsys, "missing.md"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("MarkdownFromFS(missing.md) error = %v, want fs.ErrNotExist", err)
		}
	})
	t.Run("nil_fs", func(t *testing.T) {
		if _, err := markdownpkg.MarkdownFromFS(nil, "README.md"); err == nil {
			t.Fatal("MarkdownFromFS(nil) should return an error")
		}
	})
}

func TestFromFSEmbedFS(t *testing.T) {
	data, err := os.ReadFile("testdata/main_card_plain.txt")
	if err != nil {
		t.Fatalf("os.ReadFile(testdata/main_card_plain.txt) error: %v", err)
	}
	text, err := core.TextFromFS(fsTestAssets, "testdata/main_card_plain.txt")
	if err != nil {
		t.Fatalf("TextFromFS(embed.FS) error: %v", err)
	}
	if got, want := text.Plain(), string(data); got != want {
		t.Fatalf("Plain() differs from file contents (got %d bytes, want %d)", len(got), len(want))
	}
	// The embedded file also works with the other FromFS helpers.
	if _, err := markdownpkg.MarkdownFromFS(fsTestAssets, "testdata/main_card_plain.txt"); err != nil {
		t.Fatalf("MarkdownFromFS(embed.FS) error: %v", err)
	}
	if _, err := syntaxpkg.SyntaxFromFS(fsTestAssets, "testdata/main_card_plain.txt"); err != nil {
		t.Fatalf("SyntaxFromFS(embed.FS) error: %v", err)
	}
}

func TestFromFSOSDirFS(t *testing.T) {
	dir := t.TempDir()
	const contents = "# Hello\n\nFrom os.DirFS.\n"
	if err := os.WriteFile(dir+"/hello.md", []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}
	markdown, err := markdownpkg.MarkdownFromFS(os.DirFS(dir), "hello.md")
	if err != nil {
		t.Fatalf("MarkdownFromFS(os.DirFS) error: %v", err)
	}
	if markdown.Markup != contents {
		t.Fatalf("Markup = %q, want %q", markdown.Markup, contents)
	}
}
