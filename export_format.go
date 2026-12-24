package rich

// Port of rich/_export_format.py.
//
// The Python module contains two format strings used by Console.export_html
// and Console.export_svg. They are Python str.format templates: literal
// braces are doubled ("{{" and "}}") and the placeholders are named fields
// such as {code} or {unique_id}. This file defines the same templates as Go
// constants together with [formatExportTemplate], a faithful implementation
// of the subset of Python's str.format used by them.

import (
	"fmt"
	"strconv"
	"strings"
)

// ConsoleHTMLFormat is the default template used by [Console.ExportHTML].
//
// It mirrors rich.console.CONSOLE_HTML_FORMAT (imported from
// rich._export_format). It is a Python str.format template: use
// [FormatExportTemplate] (or pass it as the code format of ExportHTML) to
// substitute the {code}, {stylesheet}, {foreground} and {background} fields.
const ConsoleHTMLFormat = `<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<style>
{stylesheet}
body {{
    color: {foreground};
    background-color: {background};
}}
</style>
</head>
<body>
    <pre style="font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace"><code style="font-family:inherit">{code}</code></pre>
</body>
</html>
`

// ConsoleSVGFormat is the default template used by [Console.ExportSVG].
//
// It mirrors rich.console.CONSOLE_SVG_FORMAT (imported from
// rich._export_format). The fields injected by ExportSVG are: unique_id,
// char_width, char_height, line_height, terminal_width, terminal_height,
// width, height, terminal_x, terminal_y, styles, chrome, backgrounds, matrix
// and lines.
const ConsoleSVGFormat = `<svg class="rich-terminal" viewBox="0 0 {width} {height}" xmlns="http://www.w3.org/2000/svg">
    <!-- Generated with Rich https://www.textualize.io -->
    <style>

    @font-face {{
        font-family: "Fira Code";
        src: local("FiraCode-Regular"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Regular.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Regular.woff") format("woff");
        font-style: normal;
        font-weight: 400;
    }}
    @font-face {{
        font-family: "Fira Code";
        src: local("FiraCode-Bold"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff2/FiraCode-Bold.woff2") format("woff2"),
                url("https://cdnjs.cloudflare.com/ajax/libs/firacode/6.2.0/woff/FiraCode-Bold.woff") format("woff");
        font-style: bold;
        font-weight: 700;
    }}

    .{unique_id}-matrix {{
        font-family: Fira Code, monospace;
        font-size: {char_height}px;
        line-height: {line_height}px;
        font-variant-east-asian: full-width;
    }}

    .{unique_id}-title {{
        font-size: 18px;
        font-weight: bold;
        font-family: arial;
    }}

    {styles}
    </style>

    <defs>
    <clipPath id="{unique_id}-clip-terminal">
      <rect x="0" y="0" width="{terminal_width}" height="{terminal_height}" />
    </clipPath>
    {lines}
    </defs>

    {chrome}
    <g transform="translate({terminal_x}, {terminal_y})" clip-path="url(#{unique_id}-clip-terminal)">
    {backgrounds}
    <g class="{unique_id}-matrix">
    {matrix}
    </g>
    </g>
</svg>
`

// Names used by the SVG exporter. They mirror the private module constants of
// rich._export_format (_SVG_FONT_FAMILY and _SVG_CLASSES_PREFIX).
const (
	svgFontFamily    = "Rich Fira Code"
	svgClassesPrefix = "rich-svg"
)

// FormatExportTemplate renders a Python str.format template with named
// fields, mirroring the subset of str.format used by the export formats.
//
// The syntax follows Python's: "{{" and "}}" are literal braces, and
// "{name}" is replaced by the value of args[name] converted the way Python's
// str() would convert it (floats keep a trailing ".0", booleans are
// "True"/"False"). It panics on malformed templates or missing fields, like
// the ValueError and KeyError raised by Python.
func FormatExportTemplate(template string, args map[string]any) string {
	return formatExportTemplate(template, args)
}

// formatExportTemplate implements FormatExportTemplate.
func formatExportTemplate(template string, args map[string]any) string {
	var builder strings.Builder
	builder.Grow(len(template))
	for index := 0; index < len(template); index++ {
		character := template[index]
		switch character {
		case '{':
			if index+1 < len(template) && template[index+1] == '{' {
				builder.WriteByte('{')
				index++
				continue
			}
			end := strings.IndexByte(template[index+1:], '}')
			if end < 0 {
				panic(&exportTemplateError{message: "Single '{' encountered in format string"})
			}
			field := template[index+1 : index+1+end]
			builder.WriteString(formatExportField(field, args))
			index += end + 1
		case '}':
			if index+1 < len(template) && template[index+1] == '}' {
				builder.WriteByte('}')
				index++
				continue
			}
			panic(&exportTemplateError{message: "Single '}' encountered in format string"})
		default:
			builder.WriteByte(character)
		}
	}
	return builder.String()
}

// exportTemplateError is raised (as a panic) for invalid format templates. It
// mirrors Python's ValueError for str.format.
type exportTemplateError struct {
	message string
}

func (e *exportTemplateError) Error() string { return e.message }

// formatExportField resolves a single "{field}" replacement field. Named
// fields without nested braces are supported, along with the !s/!r/!a
// conversions and the common string alignment/precision format specs used by
// export templates.
func formatExportField(field string, args map[string]any) string {
	name := field
	conversion := byte(0)
	spec := ""
	if index := strings.IndexAny(field, ":!"); index >= 0 {
		name = field[:index]
		rest := field[index:]
		if rest[0] == '!' {
			if len(rest) < 2 {
				panic(&exportTemplateError{message: "expected conversion after '!'"})
			}
			conversion = rest[1]
			rest = rest[2:]
		}
		if strings.HasPrefix(rest, ":") {
			spec = rest[1:]
		} else if rest != "" {
			panic(&exportTemplateError{message: "expected ':' after conversion specifier"})
		}
	}
	if name == "" {
		panic(&exportTemplateError{message: "empty replacement field"})
	}
	if strings.ContainsAny(name, ".[") {
		panic(&exportTemplateError{message: "attribute and item access are not supported in export templates: " + field})
	}
	value, ok := args[name]
	if !ok {
		panic(&exportTemplateError{message: "KeyError: '" + name + "'"})
	}
	text := exportTemplateString(value)
	switch conversion {
	case 0, 's':
		// str() conversion (the default for format fields).
	case 'r':
		text = exportTemplateRepr(value)
	case 'a':
		text = exportTemplateRepr(value)
	default:
		panic(&exportTemplateError{message: fmt.Sprintf("Unknown conversion specifier %c", conversion)})
	}
	if spec != "" {
		text = applyExportFormatSpec(text, value, spec)
	}
	return text
}

// exportTemplateString converts a value to a string the way Python's str()
// does for the types passed to the export templates.
func exportTemplateString(value any) string {
	switch typed := value.(type) {
	case nil:
		return "None"
	case string:
		return typed
	case bool:
		if typed {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return stylePyFloatRepr(typed)
	case float32:
		return stylePyFloatRepr(float64(typed))
	default:
		return fmt.Sprint(value)
	}
}

// exportTemplateRepr returns the repr() of a value for the "!r" conversion.
func exportTemplateRepr(value any) string {
	if text, ok := value.(string); ok {
		return colorPyRepr(text)
	}
	return exportTemplateString(value)
}

// applyExportFormatSpec applies the commonly used string format
// specifications ([fill]align[width][.precision]) to text. Numeric format
// types are passed through unchanged.
func applyExportFormatSpec(text string, value any, spec string) string {
	_, isString := value.(string)
	if !isString {
		// Numeric and other format specs are not used by the export
		// templates; keep the default conversion instead of guessing.
		if spec == "" {
			return text
		}
		return text
	}
	fill := byte(' ')
	align := byte(0)
	rest := spec
	if len(rest) >= 2 && (rest[1] == '<' || rest[1] == '>' || rest[1] == '^') {
		fill = rest[0]
		align = rest[1]
		rest = rest[2:]
	} else if len(rest) >= 1 && (rest[0] == '<' || rest[0] == '>' || rest[0] == '^') {
		align = rest[0]
		rest = rest[1:]
	}
	width := 0
	for len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
		width = width*10 + int(rest[0]-'0')
		rest = rest[1:]
	}
	precision := -1
	if strings.HasPrefix(rest, ".") {
		rest = rest[1:]
		precision = 0
		for len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
			precision = precision*10 + int(rest[0]-'0')
			rest = rest[1:]
		}
	}
	if precision >= 0 {
		runes := []rune(text)
		if len(runes) > precision {
			text = string(runes[:precision])
		}
	}
	if rest != "" && rest != "s" {
		panic(&exportTemplateError{message: "unsupported format specifier: " + spec})
	}
	if width > len([]rune(text)) {
		padding := width - len([]rune(text))
		switch align {
		case '<':
			text = text + strings.Repeat(string(fill), padding)
		case '>':
			text = strings.Repeat(string(fill), padding) + text
		case '^':
			left := padding / 2
			right := padding - left
			text = strings.Repeat(string(fill), left) + text + strings.Repeat(string(fill), right)
		default:
			if isString {
				text = text + strings.Repeat(string(fill), padding)
			}
		}
	}
	return text
}

// Compile-time guard that the template error implements error.
var _ error = (*exportTemplateError)(nil)
