package rich

// Port of rich/jupyter.py.
//
// Python's JupyterMixin adds a _repr_mimebundle_ method to renderables so
// they display as HTML in Jupyter notebooks; JupyterRenderable is a small
// shim carrying the html and plain text; display() renders segments to
// Jupyter via IPython.display.display.
//
// Go has no multiple inheritance or IPython integration. JupyterMixin is
// provided as a zero-sized helper struct whose ReprMimeBundle method renders
// a given renderable with the global console, and Display delegates to the
// package variable JupyterDisplayFunc so applications can plug in their own
// notebook front-end.

import (
	"fmt"
	"strings"
)

// JupyterHTMLFormat is the HTML template used to wrap Jupyter output. It
// mirrors rich.jupyter.JUPYTER_HTML_FORMAT; "{code}" is replaced with the
// escaped, styled output.
const JupyterHTMLFormat = `<pre style="white-space:pre;overflow-x:auto;line-height:normal;font-family:Menlo,'DejaVu Sans Mono',consolas,'Courier New',monospace">{code}</pre>` + "\n"

// JupyterRenderable is a shim to write html to a Jupyter notebook. It mirrors
// rich.jupyter.JupyterRenderable.
type JupyterRenderable struct {
	// HTML is the rendered HTML representation.
	HTML string
	// Text is the plain text representation.
	Text string
}

// NewJupyterRenderable creates a JupyterRenderable with the given html and
// plain text.
func NewJupyterRenderable(html, text string) *JupyterRenderable {
	return &JupyterRenderable{HTML: html, Text: text}
}

// ReprMimeBundle returns the MIME bundle for the renderable, mirroring
// JupyterRenderable._repr_mimebundle_. include and exclude filter the MIME
// types (e.g. "text/plain", "text/html") as in Python.
func (r JupyterRenderable) ReprMimeBundle(include, exclude []string) map[string]string {
	data := map[string]string{
		"text/plain": r.Text,
		"text/html":  r.HTML,
	}
	return jupyterFilterMimeBundle(data, include, exclude)
}

// JupyterMixin adds Jupyter notebook support to a Rich renderable. It mirrors
// rich.jupyter.JupyterMixin.
//
// Go renderables cannot inherit the Python mixin's _repr_mimebundle_ method;
// instead a renderable can embed JupyterMixin and expose:
//
//	func (p *Panel) ReprMimeBundle(include, exclude []string) map[string]string {
//		return p.JupyterMixin.ReprMimeBundle(p, include, exclude)
//	}
type JupyterMixin struct{}

// ReprMimeBundle renders renderable with the global console and returns the
// MIME bundle {"text/plain": text, "text/html": html}, mirroring
// JupyterMixin._repr_mimebundle_.
func (JupyterMixin) ReprMimeBundle(renderable RenderableType, include, exclude []string) map[string]string {
	return RenderMimeBundle(GetConsole(), renderable, include, exclude)
}

// RenderMimeBundle renders renderable with console and returns the Jupyter
// MIME bundle. A nil console selects the global console. It is the Go
// equivalent of JupyterMixin._repr_mimebundle_.
func RenderMimeBundle(console *Console, renderable RenderableType, include, exclude []string) map[string]string {
	if console == nil {
		console = GetConsole()
	}
	options := console.Options()
	segments := console.Render(renderable, &options)
	html := RenderSegmentsHTML(segments)
	text := console.renderBuffer(segments)
	data := map[string]string{
		"text/plain": text,
		"text/html":  html,
	}
	return jupyterFilterMimeBundle(data, include, exclude)
}

// jupyterFilterMimeBundle applies the include and exclude filters used by
// Python's _repr_mimebundle_ implementations.
func jupyterFilterMimeBundle(data map[string]string, include, exclude []string) map[string]string {
	if len(include) == 0 && len(exclude) == 0 {
		return data
	}
	included := make(map[string]bool, len(include))
	for _, mimeType := range include {
		included[mimeType] = true
	}
	excluded := make(map[string]bool, len(exclude))
	for _, mimeType := range exclude {
		excluded[mimeType] = true
	}
	filtered := make(map[string]string, len(data))
	for mimeType, value := range data {
		if len(include) > 0 && !included[mimeType] {
			continue
		}
		if len(exclude) > 0 && excluded[mimeType] {
			continue
		}
		filtered[mimeType] = value
	}
	return filtered
}

// RenderSegmentsHTML renders segments as the HTML fragment used by Jupyter,
// mirroring rich.jupyter._render_segments. Control segments are skipped,
// text is HTML-escaped, styles are converted to CSS rules via
// Style.GetHTMLStyle and links are wrapped in anchor tags.
func RenderSegmentsHTML(segments []Segment) string {
	var fragments strings.Builder
	theme := DefaultTerminalTheme
	for _, segment := range Simplify(segments) {
		if len(segment.Control) > 0 {
			continue
		}
		text := jupyterEscapeHTML(segment.Text)
		if segment.Style != nil && !segment.Style.IsNull() {
			rule := segment.Style.GetHTMLStyle(theme)
			if rule != "" {
				text = `<span style="` + rule + `">` + text + `</span>`
			}
			if styleLinkTruthy(segment.Style.Link) {
				text = `<a href="` + *segment.Style.Link + `" target="_blank">` + text + `</a>`
			}
		}
		fragments.WriteString(text)
	}
	code := fragments.String()
	return strings.Replace(JupyterHTMLFormat, "{code}", code, 1)
}

// jupyterEscapeHTML escapes &, < and > as Python's _render_segments does.
func jupyterEscapeHTML(text string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return replacer.Replace(text)
}

// JupyterDisplayFunc is called by [Display] with the rendered Jupyter
// representation. It stands in for IPython.display.display; when nil,
// [Display] does nothing, matching Python's behaviour when IPython is not
// installed.
var JupyterDisplayFunc func(renderable *JupyterRenderable)

// Display renders segments to Jupyter, mirroring rich.jupyter.display. It
// creates a [JupyterRenderable] from the segments and text and passes it to
// [JupyterDisplayFunc].
func Display(segments []Segment, text string) {
	if JupyterDisplayFunc == nil {
		return
	}
	html := RenderSegmentsHTML(segments)
	JupyterDisplayFunc(&JupyterRenderable{HTML: html, Text: text})
}

// JupyterPrint is the Go counterpart of rich.jupyter.print, a proxy for
// Console.print using the global console. Package-level [Print] provides the
// same behaviour under the name used by rich/__init__.py.
func JupyterPrint(args ...any) {
	GetConsole().Print(args...)
}

// JupyterPrintWith is the keyword-argument counterpart of [JupyterPrint].
func JupyterPrintWith(args []any, opts ...PrintOption) {
	GetConsole().PrintWith(args, opts...)
}

// jupyterString describes a JupyterRenderable for debugging.
func (r JupyterRenderable) String() string {
	return fmt.Sprintf("JupyterRenderable(html=%q, text=%q)", r.HTML, r.Text)
}
