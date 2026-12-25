package style

// DefaultStyles is the default mapping of style names on to styles, used by
// [Console] and [Theme].
//
// It is a faithful port of rich.default_styles.DEFAULT_STYLES (154 entries).
// The keys and their order match the Python source; styles are created with
// the same colors and tri-state attributes.
var DefaultStyles = mergeDefaultStyles(
	defaultStyleChunk1(),
	defaultStyleChunk2(),
	defaultStyleChunk3(),
	defaultStyleChunk4(),
)

func mergeDefaultStyles(parts ...map[string]Style) map[string]Style {
	merged := make(map[string]Style, 154)
	for _, part := range parts {
		for key, value := range part {
			merged[key] = value
		}
	}
	return merged
}

func defaultStyleChunk1() map[string]Style {
	return map[string]Style{
		"none":                 {},
		"reset":                NewStyle(WithColor("default"), WithBgcolor("default"), WithBold(false), WithDim(false), WithItalic(false), WithUnderline(false), WithBlink(false), WithBlink2(false), WithReverse(false), WithConceal(false), WithStrike(false)),
		"dim":                  NewStyle(WithDim(true)),
		"bright":               NewStyle(WithDim(false)),
		styleAttrBold:          NewStyle(WithBold(true)),
		"strong":               NewStyle(WithBold(true)),
		"code":                 NewStyle(WithBold(true), WithReverse(true)),
		styleAttrItalic:        NewStyle(WithItalic(true)),
		"emphasize":            NewStyle(WithItalic(true)),
		styleAttrUnderline:     NewStyle(WithUnderline(true)),
		"blink":                NewStyle(WithBlink(true)),
		"blink2":               NewStyle(WithBlink2(true)),
		styleAttrReverse:       NewStyle(WithReverse(true)),
		styleAttrStrike:        NewStyle(WithStrike(true)),
		"black":                NewStyle(WithColor("black")),
		"red":                  NewStyle(WithColor("red")),
		"green":                NewStyle(WithColor("green")),
		"yellow":               NewStyle(WithColor("yellow")),
		"magenta":              NewStyle(WithColor("magenta")),
		"cyan":                 NewStyle(WithColor("cyan")),
		"white":                NewStyle(WithColor("white")),
		"inspect.attr":         NewStyle(WithColor("yellow"), WithItalic(true)),
		"inspect.attr.dunder":  NewStyle(WithColor("yellow"), WithDim(true), WithItalic(true)),
		"inspect.callable":     NewStyle(WithColor("red"), WithBold(true)),
		"inspect.async_def":    NewStyle(WithColor("bright_cyan"), WithItalic(true)),
		"inspect.def":          NewStyle(WithColor("bright_cyan"), WithItalic(true)),
		"inspect.class":        NewStyle(WithColor("bright_cyan"), WithItalic(true)),
		"inspect.error":        NewStyle(WithColor("red"), WithBold(true)),
		"inspect.equals":       {},
		"inspect.help":         NewStyle(WithColor("cyan")),
		"inspect.doc":          NewStyle(WithDim(true)),
		"inspect.value.border": NewStyle(WithColor("green")),
		"live.ellipsis":        NewStyle(WithColor("red"), WithBold(true)),
		"layout.tree.row":      NewStyle(WithColor("red"), WithDim(false)),
		"layout.tree.column":   NewStyle(WithColor("blue"), WithDim(false)),
		"logging.keyword":      NewStyle(WithColor("yellow"), WithBold(true)),
		"logging.level.notset": NewStyle(WithDim(true)),
		"logging.level.debug":  NewStyle(WithColor("green")),
		"logging.level.info":   NewStyle(WithColor("blue")),
	}
}

func defaultStyleChunk2() map[string]Style {
	return map[string]Style{
		"logging.level.warning":  NewStyle(WithColor("yellow")),
		"logging.level.error":    NewStyle(WithColor("red"), WithBold(true)),
		"logging.level.critical": NewStyle(WithColor("red"), WithBold(true), WithReverse(true)),
		"log.level":              {},
		"log.time":               NewStyle(WithColor("cyan"), WithDim(true)),
		"log.message":            {},
		"log.path":               NewStyle(WithDim(true)),
		"repr.ellipsis":          NewStyle(WithColor("yellow")),
		"repr.indent":            NewStyle(WithColor("green"), WithDim(true)),
		"repr.error":             NewStyle(WithColor("red"), WithBold(true)),
		"repr.str":               NewStyle(WithColor("green"), WithBold(false), WithItalic(false)),
		"repr.brace":             NewStyle(WithBold(true)),
		"repr.comma":             NewStyle(WithBold(true)),
		"repr.ipv4":              NewStyle(WithColor("bright_green"), WithBold(true)),
		"repr.ipv6":              NewStyle(WithColor("bright_green"), WithBold(true)),
		"repr.eui48":             NewStyle(WithColor("bright_green"), WithBold(true)),
		"repr.eui64":             NewStyle(WithColor("bright_green"), WithBold(true)),
		"repr.tag_start":         NewStyle(WithBold(true)),
		"repr.tag_name":          NewStyle(WithColor("bright_magenta"), WithBold(true)),
		"repr.tag_contents":      NewStyle(WithColor("default")),
		"repr.tag_end":           NewStyle(WithBold(true)),
		"repr.attrib_name":       NewStyle(WithColor("yellow"), WithItalic(false)),
		"repr.attrib_equal":      NewStyle(WithBold(true)),
		"repr.attrib_value":      NewStyle(WithColor("magenta"), WithItalic(false)),
		"repr.number":            NewStyle(WithColor("cyan"), WithBold(true), WithItalic(false)),
		"repr.number_complex":    NewStyle(WithColor("cyan"), WithBold(true), WithItalic(false)),
		"repr.bool_true":         NewStyle(WithColor("bright_green"), WithItalic(true)),
		"repr.bool_false":        NewStyle(WithColor("bright_red"), WithItalic(true)),
		"repr.none":              NewStyle(WithColor("magenta"), WithItalic(true)),
		"repr.url":               NewStyle(WithColor("bright_blue"), WithBold(false), WithItalic(false), WithUnderline(true)),
		"repr.uuid":              NewStyle(WithColor("bright_yellow"), WithBold(false)),
		"repr.call":              NewStyle(WithColor("magenta"), WithBold(true)),
		"repr.path":              NewStyle(WithColor("magenta")),
		"repr.filename":          NewStyle(WithColor("bright_magenta")),
		"rule.line":              NewStyle(WithColor("bright_green")),
		"rule.text":              {},
		"json.brace":             NewStyle(WithBold(true)),
		"json.bool_true":         NewStyle(WithColor("bright_green"), WithItalic(true)),
		"json.bool_false":        NewStyle(WithColor("bright_red"), WithItalic(true)),
	}
}

func defaultStyleChunk3() map[string]Style {
	return map[string]Style{
		"json.null":                     NewStyle(WithColor("magenta"), WithItalic(true)),
		"json.number":                   NewStyle(WithColor("cyan"), WithBold(true), WithItalic(false)),
		"json.str":                      NewStyle(WithColor("green"), WithBold(false), WithItalic(false)),
		"json.key":                      NewStyle(WithColor("blue"), WithBold(true)),
		"prompt":                        {},
		"prompt.choices":                NewStyle(WithColor("magenta"), WithBold(true)),
		"prompt.default":                NewStyle(WithColor("cyan"), WithBold(true)),
		"prompt.invalid":                NewStyle(WithColor("red")),
		"prompt.invalid.choice":         NewStyle(WithColor("red")),
		"pretty":                        {},
		"scope.border":                  NewStyle(WithColor("blue")),
		"scope.key":                     NewStyle(WithColor("yellow"), WithItalic(true)),
		"scope.key.special":             NewStyle(WithColor("yellow"), WithDim(true), WithItalic(true)),
		"scope.equals":                  NewStyle(WithColor("red")),
		"table.header":                  NewStyle(WithBold(true)),
		"table.footer":                  NewStyle(WithBold(true)),
		"table.cell":                    {},
		"table.title":                   NewStyle(WithItalic(true)),
		"table.caption":                 NewStyle(WithDim(true), WithItalic(true)),
		"traceback.error":               NewStyle(WithColor("red"), WithItalic(true)),
		"traceback.border.syntax_error": NewStyle(WithColor("bright_red")),
		"traceback.border":              NewStyle(WithColor("red")),
		"traceback.text":                {},
		"traceback.title":               NewStyle(WithColor("red"), WithBold(true)),
		"traceback.exc_type":            NewStyle(WithColor("bright_red"), WithBold(true)),
		"traceback.exc_value":           {},
		"traceback.offset":              NewStyle(WithColor("bright_red"), WithBold(true)),
		"traceback.error_range":         NewStyle(WithBold(true), WithUnderline(true)),
		"traceback.note":                NewStyle(WithColor("green"), WithBold(true)),
		"traceback.group.border":        NewStyle(WithColor("magenta")),
		"bar.back":                      NewStyle(WithColor("grey23")),
		"bar.complete":                  NewStyle(WithColor("rgb(249,38,114)")),
		"bar.finished":                  NewStyle(WithColor("rgb(114,156,31)")),
		"bar.pulse":                     NewStyle(WithColor("rgb(249,38,114)")),
		"progress.description":          {},
		"progress.filesize":             NewStyle(WithColor("green")),
		"progress.filesize.total":       NewStyle(WithColor("green")),
		"progress.download":             NewStyle(WithColor("green")),
		"progress.elapsed":              NewStyle(WithColor("yellow")),
	}
}

func defaultStyleChunk4() map[string]Style {
	return map[string]Style{
		"progress.percentage":   NewStyle(WithColor("magenta")),
		"progress.remaining":    NewStyle(WithColor("cyan")),
		"progress.data.speed":   NewStyle(WithColor("red")),
		"progress.spinner":      NewStyle(WithColor("green")),
		"status.spinner":        NewStyle(WithColor("green")),
		"tree":                  {},
		"tree.line":             {},
		"markdown.paragraph":    {},
		"markdown.text":         {},
		"markdown.em":           NewStyle(WithItalic(true)),
		"markdown.emph":         NewStyle(WithItalic(true)),
		"markdown.strong":       NewStyle(WithBold(true)),
		"markdown.code":         NewStyle(WithColor("cyan"), WithBgcolor("black"), WithBold(true)),
		"markdown.code_block":   NewStyle(WithColor("cyan"), WithBgcolor("black")),
		"markdown.block_quote":  NewStyle(WithColor("magenta")),
		"markdown.list":         NewStyle(WithColor("cyan")),
		"markdown.item":         {},
		"markdown.item.bullet":  NewStyle(WithBold(true)),
		"markdown.item.number":  NewStyle(WithColor("cyan")),
		"markdown.hr":           NewStyle(WithDim(true)),
		"markdown.h1.border":    {},
		"markdown.h1":           NewStyle(WithBold(true), WithUnderline(true)),
		"markdown.h2":           NewStyle(WithColor("magenta"), WithUnderline(true)),
		"markdown.h3":           NewStyle(WithColor("magenta"), WithBold(true)),
		"markdown.h4":           NewStyle(WithColor("magenta"), WithItalic(true)),
		"markdown.h5":           NewStyle(WithItalic(true)),
		"markdown.h6":           NewStyle(WithDim(true)),
		"markdown.h7":           NewStyle(WithDim(true), WithItalic(true)),
		"markdown.link":         NewStyle(WithColor("bright_blue")),
		"markdown.link_url":     NewStyle(WithColor("blue"), WithUnderline(true)),
		"markdown.s":            NewStyle(WithStrike(true)),
		"markdown.table.border": NewStyle(WithColor("cyan")),
		"markdown.table.header": NewStyle(WithColor("cyan"), WithBold(false)),
		"markdown.kbd":          NewStyle(WithColor("bright_yellow"), WithBold(true)),
		"iso8601.date":          NewStyle(WithColor("blue")),
		"iso8601.time":          NewStyle(WithColor("magenta")),
		"iso8601.timezone":      NewStyle(WithColor("yellow")),
	}
}

// DEFAULT_STYLES is an alias for [DefaultStyles], matching the Python
// constant name.
var DEFAULT_STYLES = DefaultStyles //nolint:revive // Python-compatible constant name
